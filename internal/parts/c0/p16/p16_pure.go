//go:build !arm64 && !amd64

package p16

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p15"
	"unsafe"
)

func Fn259(m *base.Module, l0 int32) int32 {
	Fn253(m, l0)
	return 0
}
func Fn4673(m *base.Module, l0 int32) int32 {
	a := m.M
	var er, sr, b, ss, gF, st, su, sv, gG, gH, es, e0, gI, gJ, gK, gL int32
	var gM, gN, e1, sw, sx, sy, sz, e2, gO, e3, gP, sA, gQ, e4, sB, gR int32
	var sC, gS, gT, gU, gV, gW, gX, gY, e5, F, cW, gZ, g0, e6, sD, sE int32
	var bW, et, bj, sF, sG, g1, g2, sH, g3, g4, e7, cX, sI, sJ, e8, eu int32
	var e9, fa, ev, ew, fb, fc, ex, fd, sK, sL, g5, g6, ey, sM, ez, g7 int32
	var g8, sN, g9, ha, fe, eA, hb, sO, hc, hd, ff, fg, he, hf, hg, hh int32
	var hi, fh, hj, sP, sQ, sR, hk, eB, sS, hl, hm, sT, hn, ho, sU, cY int32
	var cZ, hp, hq, hr, hs, ht, sV, hu, sW, sX, sY, hv, c0, hw, hx, hy int32
	var hz, sZ, s0, fi, s1, s2, s3, hA, hB, hC, hD, hE, hF, hG, s4, s5 int32
	var s6, s7, fj, s8, hH, s9, ta, tb, fk, tc, td, te, tf, fl, tg, th int32
	var hI, ti, tj, tk, tl, tm, tn, to, tp, tq, tr, ts, tt, tu, tv, tw int32
	var tx, ty, tz, tA, tB, z, tC, fm, tD, tE, tF, tG, c1, tH, tI, bk int32
	var hJ, tJ, tK, tL, hK, hL, c2, tM, tN, bl, hM, tO, tP, tQ, hN, hO int32
	var c3, tR, tS, bm, hP, tT, tU, tV, hQ, hR, c4, tW, tX, bn, hS, tY int32
	var tZ, t0, hT, hU, c5, t1, t2, bo, hV, t3, t4, t5, hW, hX, c6, t6 int32
	var t7, bp, hY, t8, t9, ua, hZ, h0, c7, ub, uc, bq, h1, ud, ue, uf int32
	var h2, h3, c8, ug, uh, br, h4, ui, uj, uk, h5, h6, h7, ul, fn, um int32
	var aq, h8, un, h9, bX, ia, uo, up, uq, ib, ic, id, ie, fo, ur, us int32
	var ig, ut, ar, ih, uu, ii, bY, ij, uv, uw, ux, ik, il, im, in, fp int32
	var uy, uz, io, uA, as, ip, uB, iq, bZ, ir, uC, uD, uE, is, it, iu int32
	var iv, fq, uF, uG, iw, uH, at, ix, uI, iy, b0, iz, uJ, uK, uL, iA int32
	var iB, iC, iD, fr, uM, uN, iE, uO, au, iF, uP, iG, b1, iH, uQ, uR int32
	var uS, iI, iJ, iK, iL, fs, uT, uU, iM, uV, av, iN, uW, iO, b2, iP int32
	var uX, uY, uZ, iQ, iR, iS, iT, ft, u0, u1, iU, u2, aw, iV, u3, iW int32
	var b3, iX, u4, u5, u6, iY, iZ, i0, i1, fu, u7, u8, i2, u9, ax, i3 int32
	var va, i4, b4, i5, vb, vc, vd, i6, i7, i8, i9, ve, vf, ay, vg, ja int32
	var vh, jb, vi, vj, b5, jc, jd, je, vk, vl, az, jf, jg, vm, jh, vn int32
	var ji, vo, vp, bs, jj, jk, jl, jm, vq, vr, vs, jn, jo, c9, jp, vt int32
	var vu, vv, vw, aA, vx, vy, fv, jq, jr, js, vz, vA, vB, jt, ju, da int32
	var jv, vC, vD, vE, vF, aB, vG, vH, fw, jw, fx, jx, vI, vJ, vK, jy int32
	var jz, vL, vM, aC, vN, jA, vO, jB, vP, vQ, bt, jC, jD, jE, fy, C int32
	var jF, jG, jH, g, jI, jJ, p, db, fz, jK, vR, vS, c, jL, jM, jN int32
	var jO, jP, jQ, vT, vU, jR, jS, jT, q, jU, vV, vW, vX, jV, vY, vZ int32
	var v0, v1, jW, fA, D, jX, v2, v3, v4, v5, jY, v6, v7, v8, v9, jZ int32
	var wa, wb, wc, wd, j0, we, wf, wg, wh, fB, dc, wi, wj, wk, wl, T int32
	var wm, wn, dd, wo, wp, wq, j1, wr, ws, j2, j3, j4, j5, fC, de, wt int32
	var wu, wv, ww, X, wx, wy, wz, wA, wB, j6, wC, wD, j7, j8, j9, ka int32
	var kb, wE, wF, b6, bu, kc, kd, wG, wH, wI, ke, wJ, wK, kf, kg, kh int32
	var ki, fD, df, wL, wM, wN, wO, aD, wP, wQ, wR, wS, kj, wT, wU, kk int32
	var kl, km, kn, fE, dg, wV, wW, wX, wY, aE, wZ, w0, w1, w2, ko, w3 int32
	var w4, kp, kq, kr, ks, fF, dh, w5, w6, w7, w8, aF, w9, xa, xb, xc int32
	var kt, xd, xe, ku, kv, kw, kx, fG, di, xf, xg, xh, xi, aG, xj, xk int32
	var xl, xm, ky, xn, xo, kz, kA, kB, kC, fH, dj, xp, xq, xr, xs, aH int32
	var xt, xu, xv, xw, kD, xx, xy, kE, kF, kG, kH, fI, dk, xz, xA, xB int32
	var xC, aI, xD, xE, xF, xG, kI, xH, xI, kJ, kK, kL, kM, fJ, dl, xJ int32
	var xK, xL, xM, aJ, xN, xO, xP, xQ, kN, xR, xS, kO, kP, kQ, kR, Y int32
	var kS, kT, xT, xU, xV, xW, fK, dm, xX, xY, xZ, x0, Z, x1, dn, x2 int32
	var x3, x4, kU, x5, x6, kV, kW, kX, kY, I, kZ, k0, x7, x8, x9, ya int32
	var k1, yb, yc, yd, ye, fL, do, yf, yg, yh, yi, aa, yj, dp, yk, yl int32
	var ym, k2, yn, yo, k3, k4, k5, k6, fM, dq, yp, yq, yr, ys, ab, yt int32
	var yu, fN, k7, yv, yw, yx, k8, yy, yz, k9, la, lb, lc, fO, dr, yA int32
	var yB, yC, yD, aK, yE, yF, yG, yH, ld, yI, yJ, le, lf, lg, lh, fP int32
	var ds, yK, yL, yM, yN, aL, yO, yP, yQ, yR, li, yS, yT, lj, lk, ll int32
	var lm, fQ, dt, yU, yV, yW, yX, aM, yY, yZ, y0, y1, ln, y2, y3, lo int32
	var lp, lq, lr, fR, du, y4, y5, y6, y7, ac, y8, y9, fS, ls, za, zb int32
	var zc, lt, zd, ze, lu, lv, lw, lx, fT, dv, zf, zg, zh, zi, ad, zj int32
	var zk, zl, zm, zn, ly, zo, zp, lz, lA, lB, lC, fU, dw, zq, zr, zs int32
	var zt, aN, zu, zv, zw, zx, lD, zy, zz, lE, lF, lG, lH, zA, zB, aO int32
	var lI, zC, lJ, lK, lL, lM, zD, zE, zF, lN, lO, lP, lQ, lR, lS, lT int32
	var lU, zG, zH, b7, lV, lW, zI, zJ, zK, lX, lY, b8, b9, zL, zM, ca int32
	var lZ, zN, zO, zP, l1, l2, l3, eC, zQ, zR, aP, zS, l4, zT, l5, zU int32
	var zV, ae, l6, l7, l8, l9, zW, zX, zY, ma, mb, zZ, z0, z1, mc, md int32
	var z2, fV, z3, z4, z5, z6, z7, cb, cc, cd, z8, z9, Aa, af, eD, me int32
	var mf, mg, Ab, Ac, Ad, eE, dx, Ae, Af, Ag, Ah, bv, Ai, mh, Aj, Ak int32
	var Al, mi, mj, Am, An, aQ, Ao, mk, Ap, ml, Aq, Ar, ag, mm, mn, As int32
	var mo, At, mp, Au, Av, bw, eF, mq, mr, fW, ms, Aw, Ax, Ay, mt, mu int32
	var Az, AA, aR, AB, mv, AC, mw, AD, AE, ah, mx, my, AF, mz, AG, mA int32
	var AH, AI, bx, eG, mB, mC, fX, mD, AJ, AK, AL, mE, mF, AM, AN, aS int32
	var AO, mG, AP, mH, AQ, AR, ai, mI, mJ, AS, mK, AT, mL, AU, AV, by int32
	var eH, mM, mN, mO, mP, AW, AX, AY, mQ, mR, fY, dy, AZ, A0, A1, A2 int32
	var G, A3, A4, A5, mS, mT, fZ, A6, A7, mU, A8, A9, mV, mW, Ba, Bb int32
	var Bc, mX, mY, f0, dz, Bd, Be, Bf, Bg, bz, Bh, mZ, Bi, Bj, Bk, m0 int32
	var m1, m2, dA, Bl, Bm, Bn, Bo, bA, Bp, m3, Bq, Br, Bs, m4, m5, m6 int32
	var dB, Bt, Bu, Bv, Bw, bB, Bx, m7, By, Bz, BA, m8, m9, na, dC, BB int32
	var BC, BD, BE, bC, BF, nb, BG, BH, BI, nc, nd, ne, eI, BJ, nf, BK int32
	var BL, r, ng, dD, f1, BM, BN, BO, BP, aT, BQ, BR, BS, BT, nh, BU int32
	var BV, ni, nj, nk, nl, nm, eJ, dE, BW, BX, BY, BZ, aU, B0, B1, B2 int32
	var B3, nn, B4, B5, no, np, nq, nr, ns, eK, dF, B6, B7, B8, B9, aV int32
	var Ca, Cb, Cc, Cd, nt, Ce, Cf, nu, nv, nw, nx, ny, f2, dG, Cg, Ch int32
	var Ci, Cj, aW, Ck, Cl, Cm, Cn, nz, Co, Cp, nA, nB, nC, nD, nE, eL int32
	var dH, Cq, Cr, Cs, Ct, aX, Cu, Cv, Cw, Cx, nF, Cy, Cz, nG, nH, nI int32
	var nJ, nK, eM, dI, CA, CB, CC, CD, aY, CE, CF, CG, CH, nL, CI, CJ int32
	var nM, nN, nO, nP, nQ, eN, dJ, CK, CL, CM, CN, aZ, CO, CP, CQ, CR int32
	var nR, CS, CT, nS, nT, nU, nV, nW, f3, dK, CU, CV, CW, CX, aj, CY int32
	var CZ, f4, nX, C0, C1, C2, nY, C3, C4, nZ, n0, n1, n2, n3, C5, C6 int32
	var n4, C7, bD, C8, n5, n6, C9, Da, Db, n7, n8, n9, oa, ak, ob, oc int32
	var Dc, Dd, De, Df, eO, dL, Dg, Dh, Di, Dj, a0, Dk, dM, od, oe, Dl int32
	var Dm, Dn, of, og, Do, Dp, a1, Dq, oh, Dr, oi, Ds, Dt, bE, oj, ok int32
	var f5, dN, Du, Dv, Dw, Dx, ce, Dy, ol, cf, om, on, oo, op, oq, or int32
	var Dz, DA, DB, os, ot, dO, DC, DD, DE, DF, a2, DG, DH, f6, ou, ov int32
	var ow, DI, DJ, DK, ox, oy, a3, oz, DL, DM, DN, DO, eP, dP, DP, DQ int32
	var DR, DS, a4, DT, dQ, f7, oA, DU, DV, DW, oB, oC, DX, DY, a5, DZ int32
	var oD, D0, oE, D1, D2, bF, oF, oG, oH, oI, A, f8, oJ, oK, oL, E int32
	var oM, oN, oO, H, oP, f9, oQ, D3, D4, B, oR, oS, D5, D6, oT, oU int32
	var oV, ga, J, oW, gb, dR, D7, D8, D9, Ea, al, Eb, Ec, Ed, Ee, Ef int32
	var oX, Eg, Eh, oY, oZ, o0, gc, dS, Ei, Ej, Ek, El, am, Em, En, gd int32
	var o1, Eo, Ep, Eq, o2, Er, Es, o3, o4, o5, Et, Eu, a6, o6, o7, o8 int32
	var Ev, o9, pa, pb, pc, Ew, Ex, Ey, ge, gf, gg, pd, pe, pf, pg, ph int32
	var pi, pj, pk, gh, dT, Ez, EA, EB, EC, bG, ED, pl, EE, EF, EG, gi int32
	var gj, gk, pm, pn, po, a7, pp, EH, EI, EJ, EK, eQ, dU, EL, EM, EN int32
	var EO, a8, EP, dV, pq, pr, EQ, ER, ES, ps, pt, gl, dW, ET, EU, EV int32
	var EW, bH, EX, pu, EY, EZ, E0, pv, pw, gm, dX, E1, E2, E3, E4, bI int32
	var E5, px, E6, E7, E8, py, pz, gn, dY, E9, Fa, Fb, Fc, bJ, Fd, pA int32
	var Fe, Ff, Fg, pB, pC, Fh, Fi, cg, Fj, Fk, dZ, pD, ch, pE, pF, pG int32
	var pH, pI, pJ, Fl, Fm, Fn, pK, pL, Fo, Fp, a9, Fq, pM, Fr, pN, Fs int32
	var Ft, ci, pO, pP, pQ, cj, pR, pS, pT, pU, Fu, Fv, Fw, pV, pW, pX int32
	var ck, pY, Fx, Fy, Fz, pZ, p0, cl, p1, p2, FA, FB, FC, p3, p4, gp int32
	var d0, FD, FE, FF, FG, bK, FH, p5, FI, FJ, FK, p6, p7, gq, d1, FL int32
	var FM, FN, FO, bL, FP, p8, FQ, FR, FS, p9, qa, gr, d2, FT, FU, FV int32
	var FW, bM, FX, qb, FY, FZ, F0, qc, qd, gs, d3, F1, F2, F3, F4, bN int32
	var F5, qe, F6, F7, F8, qf, qg, gt, d4, F9, Ga, Gb, Gc, bO, Gd, qh int32
	var Ge, Gf, Gg, qi, qj, gu, d5, Gh, Gi, Gj, Gk, bP, Gl, qk, Gm, Gn int32
	var Go, ql, qm, gv, d6, Gp, Gq, Gr, Gs, bQ, Gt, qn, Gu, Gv, Gw, qo int32
	var qp, Gx, Gy, cm, qq, qr, Gz, GA, GB, qs, qt, GC, GD, cn, qu, qv int32
	var GE, GF, GG, qw, qx, GH, GI, co, qy, qz, GJ, GK, GL, qA, qB, GM int32
	var GN, cp, qC, qD, GO, GP, GQ, qE, qF, GR, GS, cq, qG, qH, GT, GU int32
	var GV, qI, qJ, GW, GX, cr, qK, qL, GY, GZ, G4, qM, qN, Ha, Hb, cs int32
	var qO, qP, Hc, Hd, He, qQ, qR, Hf, Hg, ct, qS, qT, Hh, Hi, Hj, qU int32
	var qV, Hk, Hl, cu, qW, qX, Hm, Hn, Ho, qY, qZ, cv, U, Hp, Hq, Hr int32
	var Hs, Ht, Hu, Hv, Hw, Hx, d7, Hy, cw, an, Hz, HA, HB, HC, HD, HE int32
	var HF, HG, HH, gw, q0, bR, HI, HJ, HK, q1, q2, q3, q4, q5, q6, HL int32
	var HM, cx, q7, HN, HO, HP, q8, q9, ra, HQ, HR, cy, rb, HS, HT, HU int32
	var rc, rd, re, HV, HW, cz, rf, HX, HY, HZ, rg, rh, ri, H0, H1, cA int32
	var rj, H2, H3, H4, rk, rl, rm, H5, H6, cB, rn, H7, H8, H9, ro, rp int32
	var rq, Ia, Ib, cC, rr, Ic, Id, Ie, rs, rt, ru, If, Ig, cD, rv, Ih int32
	var Ii, Ij, rw, rx, ry, Ik, Il, cE, rz, Im, In, Io, rA, rB, rC, Ip int32
	var Iq, cF, rD, Ir, Is, It, rE, rF, Iu, gx, Iv, Iw, gy, Ix, Iy, Iz int32
	var eR, rG, rH, rI, IA, IB, IC, cG, rJ, rK, ID, IE, IF, rL, rM, ao int32
	var K, L, IG, IH, II, eS, rN, rO, rP, gz, d8, d9, ea, rQ, rR, rS int32
	var rT, rU, rV, rW, w, x, y, rX, rY, rZ, r0, r1, r2, r3, r4, V int32
	var W, r5, ba, bb, bc, s, t, u, v, cH, cI, cJ, cK, cL, r6, i int32
	var h, j, k, l, n, o, r7, r8, eT, eU, eV, eW, eX, eY, N, O int32
	var P, Q, R, S, r9, sa, eb, ec, ed, ee, ef, cM, cN, cO, cP, cQ int32
	var sb, sc, eg, eh, ei, ej, ek, el, bd, be, bf, bg, bh, bi, sd, se int32
	var em, en, eo, ep, eq, cR, cS, cT, cU, cV, sf, sg, bS, bT, bU, bV int32
	var sh, si, sj, IJ, IK, IL, gA, gB, sk, sl, e, d, f, IM, sm, IN int32
	var IO, gC, sn, eZ, IP, so, sp, IQ, IR, IS, IT, ap, IU, IV, sq, gD int32
	var gE int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sA, vx, vG, wm, wn, wx, wy, wP, wZ, w9, xj, xt, xD, xN, x1, yj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yt, yE, yO, yY, y8, zj, zk, zu, zC, Ai, A3, Bh, Bp, Bx, BF, BQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = B0, Ca, Ck, Cu, CE, CO, CY, C8, Dk, Dy, DG, DT, Eb, Ec, Em, Ev
	_, _, _, _, _, _, _, _, _, _, _, _ = ED, EP, EX, E5, Fd, FH, FP, FX, F5, Gd, Gl, Gt
	er = 0
	sr = m.G0
	b = sr - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = er
	ss = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[0])))
	if gF == er {
		goto cC
	}
	if gF == l0 {
		gD = b
		gE = er
		goto G
	}
	st = m.G1
	su = m.G6
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	m.Env.PyErr_SetString(m, sv, st+95198)
	a = m.M
	gD = b
	gE = -1
G:
	m.G0 = gD + 272
	return gE
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	gG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gG {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gG + 1
cD:
	gH = m.G1
	*(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[0]))) = l0
	es = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[1]))) = es
	e0 = 0
	if es != 0 {
		goto cE
	}
	e = e0
	d = b
	f = 1
a:
	IM = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[0])))
	if sm == 0 {
		goto cF
	}
	IN = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[1])))
	if e^1|base.B2i32(IO == 0) != 0 {
		eZ = sm
		goto cG
	}
	gC = m.G1
	Fn4709(m, gC+21689, f, gC+1425)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[0])))
	if sn == 0 {
		ap = d
		goto i
	}
	eZ = sn
cG:
	IP = m.G1
	*(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[0]))) = 0
	so = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < so {
		ap = d
		goto i
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = sp
	if sp != 0 {
		ap = d
		goto i
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
	ap = d
i:
	IU = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[0])))
	if IV != 0 {
		goto cH
	}
	sq = -1
cI:
	gD = ap
	gE = sq
	goto G
cE:
	gI = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < gI {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = gI + 1
cJ:
	gJ = m.G1
	gK = m.Env.PyImport_AddModuleRef(m, gJ+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[2]))) = gK
	if gK == 0 {
		e = e0
		d = b
		f = 1
		goto a
	}
	gL = m.G1
	gM = m.Env.PyImport_AddModuleRef(m, gL+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[3]))) = gM
	if gM == 0 {
		e = e0
		d = b
		f = 1
		goto a
	}
	gN = 0
	e1 = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[0])))
	sx = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[2])))
	sy = m.Env.PyObject_SetAttrString(m, sw, e1+83040, sx)
	a = m.M
	if !(gN <= sy) {
		e = gN
		d = b
		f = 1
		goto a
	}
	sz = m.G7
	e2 = *(*int32)(unsafe.Add(a, uint32(sz)))
	if e2&-65536 == 51314688 {
		goto cK
	}
	gO = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(e2) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(e2)>>(uint(gO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	e3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e3 + 21694
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e3 + 50801
	gP = b + 64
	sA = m.Env.PyOS_snprintf(m, gP, int32(200), e3+74492, b+gO)
	a = m.M
	gQ = 1
	e4 = 0
	sB = m.Env.PyErr_WarnEx(m, e4, gP, gQ)
	a = m.M
	if sB < e4 {
		e = e4
		d = b
		f = gQ
		goto a
	}
cK:
	gR = 0
	sC = m.G1
	gS = m.Env.PyTuple_New(m, gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[4]))) = gS
	if gS == 0 {
		e = gR
		d = b
		f = 1
		goto a
	}
	gT = 0
	gU = m.G1
	gV = m.Env.PyBytes_FromStringAndSize(m, gU+98896, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[5]))) = gV
	if gV == 0 {
		e = gT
		d = b
		f = 1
		goto a
	}
	gW = 0
	gX = m.G1
	gY = m.Env.PyUnicode_FromStringAndSize(m, gX+98896, gW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[6]))) = gY
	if gY == 0 {
		e = gW
		d = b
		f = 1
		goto a
	}
	e5 = 0
	F = m.Env.PyBytes_FromStringAndSize(m, e5, int32(8976))
	a = m.M
	if F == e5 {
		e = e5
		d = b
		f = 1
		goto a
	}
	cW = F + 16
	gZ = 0
	g0 = gZ
	e6 = gZ
cL:
	sD = m.G1
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(sD+360016+e6))))
	bW = g0
	et = sE | 65280
	bj = e6 + 1
cM:
	if et&1 == 0 {
		goto cN
	}
	sF = m.G1
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(sF+360016+bj))))
	*(*uint8)(unsafe.Add(a, uint32(cW+bW))) = uint8(sG)
	g1 = 1
	ev = bW + g1
	ew = bj + g1
cO:
	if 8976 <= uint32(ev) {
		goto cP
	}
	if et&512 == 0 {
		g0 = ev
		e6 = ew
		goto cL
	}
	bW = ev
	et = int32(uint32(et) >> 1)
	bj = ew
	goto cM
cP:
	if ew != 5865 {
		goto cQ
	}
	fb = 0
	fc = fb
	ex = fb
	fd = fb
cR:
	sK = m.G1
	sL = int32(*(*uint16)(unsafe.Add(a, uint32(sK+358384+ex))))
	g5 = sL & 511
	g6 = 0
	ey = m.Env.PyUnicode_DecodeUTF8(m, cW+fc, g5, g6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ey
	if ey == g6 {
		ez = ey
		goto H
	}
	if uint32(fd) < 43 {
		ez = ey
		goto H
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	sM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ez = sM
H:
	if ez != 0 {
		goto cS
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g7 {
		goto I
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g8
	if g8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	e = 0
	d = b
	f = 1
	goto a
cN:
	g2 = bj + 2
	sH = m.G1
	g3 = sH + 360016 + bj
	g4 = int32(*(*int8)(unsafe.Add(a, uint32(g3))))
	e7 = g4 & 255
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(g3+1))))
	if g4 <= -1 {
		goto cT
	}
	e8 = g2
	eu = cX
	e9 = e7
J:
	fa = eu + 3
	if fa == 0 {
		goto cU
	}
	base.MemoryCopy(m, cW+bW, cW+(bW-(e9+eu))+-3, fa)
cU:
	ev = fa + bW
	ew = e8
	goto cO
cT:
	if !(base.I32_extend8_s(cX) < 0) {
		e8 = g2
		eu = cX & 31
		e9 = cX<<2&384 + e7
		goto J
	}
	sI = m.G1
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(sI+360016+bj+2))))
	e8 = bj + 3
	eu = sJ
	e9 = cX<<7&16256 + e7
	goto J
cQ:
	IJ = m.G1
	IK = m.G6
	IL = *(*int32)(unsafe.Add(a, uint32(IK)))
	m.Env.PyErr_SetString(m, IL, IJ+73750)
	a = m.M
	gA = 0
	gB = 1
	sk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < sk {
		e = gA
		d = b
		f = gB
		goto a
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = sl
	if sl != 0 {
		e = gA
		d = b
		f = gB
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = gA
	d = b
	f = gB
	goto a
cV:
	fe = g9
	eA = -220
cW:
	hb = m.G1
	sO = int32(*(*uint16)(unsafe.Add(a, uint32(hb+359792+eA+220))))
	hc = sO & 1023
	hd = m.Env.PyBytes_FromStringAndSize(m, cW+fe, hc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hb+810052+eA+2108))) = hd
	if hd != 0 {
		goto cX
	}
	ff = 0
	fg = 1
	he = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < he {
		e = ff
		d = b
		f = fg
		goto a
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hf
	if hf != 0 {
		e = ff
		d = b
		f = fg
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = ff
	d = b
	f = fg
	goto a
cS:
	sN = m.G1
	*(*int32)(unsafe.Add(a, uint32(sN+810052+ex+480))) = ez
	g9 = fc + g5
	ha = fd + 1
	if ha != 352 {
		fc = g9
		ex = ex + 4
		fd = ha
		goto cR
	}
	goto cV
cY:
	hh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hh {
		goto K
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hi
	if hi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	fh = 480
cZ:
	hj = 1
	sP = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(sP+810052+fh)))
	sR = m.Env.PyObject_Hash(m, sQ)
	a = m.M
	if sR == -1 {
		goto c0
	}
	hk = fh + 4
	if hk != 2108 {
		fh = hk
		goto cZ
	}
	eB = 0
	sS = m.G1
	hl = m.Env.PyLong_FromLong(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[7]))) = hl
	if hl == eB {
		e = eB
		d = b
		f = hj
		goto a
	}
	hm = 1
	sT = m.G1
	hn = m.Env.PyLong_FromLong(m, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[8]))) = hn
	if hn == 0 {
		e = eB
		d = b
		f = hm
		goto a
	}
	ho = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ho == 0 {
		goto o
	}
	sU = m.G1
	cY = m.Env.PyUnicode_FromStringAndSize(m, sU+89535, int32(9))
	a = m.M
	if cY == 0 {
		goto o
	}
	cZ = m.Env.PyObject_GetItem(m, ho, cY)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hp {
		goto L
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = hq
	if hq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
L:
	if cZ == 0 {
		goto o
	}
	hr = m.Env.PyObject_IsTrue(m, cZ)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hs {
		goto M
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ht
	if ht != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
M:
	if hr == -1 {
		goto o
	}
	sV = m.G1
	*(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[9]))) = hr
c1:
	sY = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = sY
	hv = 1
	c0 = m.Env.PyTuple_Pack(m, hv, b)
	a = m.M
	if c0 == 0 {
		goto c2
	}
	hw = m.G1
	hx = Fn4674(m, 0, hw+687872, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[10]))) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hy {
		fi = hx
		goto c3
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = hz
	if hz != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
c4:
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[10])))
	fi = s0
c3:
	if fi != 0 {
		hA = fi
		goto N
	}
c2:
	s1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s1 == 0 {
		goto c5
	}
	e = 1
	d = b
	f = hv
	goto a
cX:
	hg = eA + 4
	if hg != 0 {
		fe = fe + hc
		eA = hg
		goto cW
	}
	goto cY
c0:
	e = 0
	d = b
	f = hj
	goto a
o:
	hu = 1
	sW = m.G1
	*(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[9]))) = hu
	sX = m.Env.PyErr_Occurred(m)
	a = m.M
	if sX == 0 {
		goto c1
	}
	e = 1
	d = b
	f = hu
	goto a
N:
	hB = m.G1
	hC = 0
	hD = Fn4674(m, hA, hB+687960, hC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[11]))) = hD
	if hD == hC {
		goto c6
	}
	hE = m.G1
	hF = 0
	hG = Fn4674(m, hF, hE+687980, hF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[12]))) = hG
	if hG != 0 {
		goto c7
	}
c6:
	s4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s4 != 0 {
		goto e
	}
c7:
	s5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s5 != 0 {
		goto e
	}
	s6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s6 != 0 {
		goto e
	}
	s7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s7 != 0 {
		goto e
	}
	fj = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[10])))
	hH = Fn4674(m, s8, fj+688544, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[13]))) = hH
	if hH != 0 {
		goto c8
	}
	s9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s9 != 0 {
		goto e
	}
c8:
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[14])))
	if tb == 0 {
		goto c9
	}
	fk = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[0])))
	td = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[15])))
	te = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[16])))
	tf = m.Env.PyObject_SetAttr(m, tc, td, te)
	a = m.M
	if tf < 0 {
		goto e
	}
c9:
	fl = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if fl == 0 {
		goto e
	}
	tg = m.G1
	th = m.Env.PyDict_GetItemString(m, fl, tg+21694)
	a = m.M
	if th != 0 {
		goto da
	}
	hI = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[0])))
	tj = m.Env.PyDict_SetItemString(m, fl, hI+21694, ti)
	a = m.M
	if tj < 0 {
		goto e
	}
da:
	tk = Fn4675(m)
	a = m.M
	if tk < 0 {
		goto e
	}
	tl = Fn4676(m)
	a = m.M
	if tl < 0 {
		goto e
	}
	tm = Fn4677(m)
	a = m.M
	if tm < 0 {
		goto e
	}
	tn = Fn4678(m)
	a = m.M
	if tn < 0 {
		goto e
	}
	to = Fn4679(m)
	a = m.M
	if to < 0 {
		goto e
	}
	tp = Fn4680(m)
	a = m.M
	if tp < 0 {
		goto e
	}
	tq = Fn4681(m)
	a = m.M
	if tq < 0 {
		goto e
	}
	tr = Fn4682(m)
	a = m.M
	if tr < 0 {
		goto e
	}
	ts = Fn4683(m)
	a = m.M
	if ts < 0 {
		goto e
	}
	tt = Fn4684(m)
	a = m.M
	if tt < 0 {
		goto e
	}
	tu = Fn4685(m)
	a = m.M
	if tu < 0 {
		goto e
	}
	tv = Fn4686(m)
	a = m.M
	if tv < 0 {
		goto e
	}
	tw = Fn4687(m)
	a = m.M
	if tw < 0 {
		goto e
	}
	tx = Fn4688(m)
	a = m.M
	if tx < 0 {
		goto e
	}
	ty = Fn4689(m)
	a = m.M
	if ty < 0 {
		goto e
	}
	tz = Fn4690(m)
	a = m.M
	if tz < 0 {
		goto e
	}
	tA = Fn4691(m)
	a = m.M
	if tA < 0 {
		goto e
	}
	tB = Fn4692(m)
	a = m.M
	if tB < 0 {
		goto e
	}
	z = 1
	tC = Fn4693(m)
	a = m.M
	if 0 <= tC {
		goto db
	}
	e = z
	d = b
	f = 1
	goto a
c5:
	s2 = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[10])))
	hA = s3
	goto N
e:
	sj = 1
	e = sj
	d = b
	f = sj
	goto a
db:
	fm = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[1])))
	tE = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[17])))
	tF = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[18])))
	tG = m.Env.PyDict_SetItem(m, tD, tE, tF)
	a = m.M
	if !(0 <= tG) {
		e = z
		d = b
		f = 3
		goto a
	}
	c1 = 0
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[19])))
	bk = Fn4694(m, tI, c1, c1, c1, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk
	if bk == 0 {
		e = z
		d = b
		f = 13
		goto a
	}
	hJ = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[1])))
	tK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[20])))
	tL = m.Env.PyDict_SetItem(m, tJ, tK, bk)
	a = m.M
	if 0 <= tL {
		goto dc
	}
	s = 13
	t = bk
	u = c1
	v = 0
c:
	cH = s
	cI = t
	cJ = u
	cK = v
	cL = 0
l:
	r6 = 0
	i = cH
	h = cI
	j = r6
	k = cJ
	l = cK
	n = cL
	o = r6
b:
	r7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r7 {
		goto O
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = r8
	if r8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	eT = i
	eU = k
	eV = n
	eW = l
	eX = o
	eY = j
P:
	if eU == 0 {
		eb = eT
		ec = eV
		ed = eW
		ee = eX
		ef = eY
		goto q
	}
	N = eT
	O = eU
	P = eV
	Q = eW
	R = eX
	S = eY
j:
	r9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < r9 {
		eb = N
		ec = P
		ed = Q
		ee = R
		ef = S
		goto q
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = sa
	if sa != 0 {
		eb = N
		ec = P
		ed = Q
		ee = R
		ef = S
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	eb = N
	ec = P
	ed = Q
	ee = R
	ef = S
q:
	if ef == 0 {
		eg = z
		eh = b
		ei = eb
		ej = ec
		ek = ed
		el = ee
		goto r
	}
	cM = eb
	cN = ec
	cO = ed
	cP = ee
	cQ = ef
s:
	sb = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < sb {
		eg = z
		eh = b
		ei = cM
		ej = cN
		ek = cO
		el = cP
		goto r
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = sc
	if sc != 0 {
		eg = z
		eh = b
		ei = cM
		ej = cN
		ek = cO
		el = cP
		goto r
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	eg = z
	eh = b
	ei = cM
	ej = cN
	ek = cO
	el = cP
r:
	if el == 0 {
		em = eg
		en = eh
		eo = ei
		ep = ej
		eq = ek
		goto t
	}
	bd = eg
	be = eh
	bf = ei
	bg = ej
	bh = ek
	bi = el
m:
	sd = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < sd {
		em = bd
		en = be
		eo = bf
		ep = bg
		eq = bh
		goto t
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = se
	if se != 0 {
		em = bd
		en = be
		eo = bf
		ep = bg
		eq = bh
		goto t
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	em = bd
	en = be
	eo = bf
	ep = bg
	eq = bh
t:
	if ep == 0 {
		bS = em
		bT = en
		bU = eo
		bV = eq
		goto u
	}
	cR = em
	cS = en
	cT = eo
	cU = ep
	cV = eq
v:
	sf = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < sf {
		bS = cR
		bT = cS
		bU = cT
		bV = cV
		goto u
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = sg
	if sg != 0 {
		bS = cR
		bT = cS
		bU = cT
		bV = cV
		goto u
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	bS = cR
	bT = cS
	bU = cT
	bV = cV
u:
	if bV == 0 {
		e = bS
		d = bT
		f = bU
		goto a
	}
	sh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < sh {
		e = bS
		d = bT
		f = bU
		goto a
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = si
	if si != 0 {
		e = bS
		d = bT
		f = bU
		goto a
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	e = bS
	d = bT
	f = bU
	goto a
dc:
	hK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hK {
		goto Q
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hL
	if hL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
Q:
	c2 = 0
	tM = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[21])))
	bl = Fn4694(m, tN, c2, c2, c2, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	if bl == 0 {
		e = z
		d = b
		f = 14
		goto a
	}
	hM = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[1])))
	tP = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[21])))
	tQ = m.Env.PyDict_SetItem(m, tO, tP, bl)
	a = m.M
	if !(0 <= tQ) {
		s = 14
		t = bl
		u = c2
		v = 0
		goto c
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hN {
		goto R
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hO
	if hO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
R:
	c3 = 0
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[22])))
	bm = Fn4694(m, tS, c3, c3, c3, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bm
	if bm == 0 {
		e = z
		d = b
		f = 15
		goto a
	}
	hP = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[1])))
	tU = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[22])))
	tV = m.Env.PyDict_SetItem(m, tT, tU, bm)
	a = m.M
	if !(0 <= tV) {
		s = 15
		t = bm
		u = c3
		v = 0
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hQ {
		goto S
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hR
	if hR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
S:
	c4 = 0
	tW = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[23])))
	bn = Fn4694(m, tX, c4, c4, c4, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bn
	if bn == 0 {
		e = z
		d = b
		f = 16
		goto a
	}
	hS = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[1])))
	tZ = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[23])))
	t0 = m.Env.PyDict_SetItem(m, tY, tZ, bn)
	a = m.M
	if !(0 <= t0) {
		s = 16
		t = bn
		u = c4
		v = 0
		goto c
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hT {
		goto T
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hU
	if hU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
T:
	c5 = 0
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[24])))
	bo = Fn4694(m, t2, c5, c5, c5, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	if bo == 0 {
		e = z
		d = b
		f = 17
		goto a
	}
	hV = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[1])))
	t4 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[24])))
	t5 = m.Env.PyDict_SetItem(m, t3, t4, bo)
	a = m.M
	if !(0 <= t5) {
		s = 17
		t = bo
		u = c5
		v = 0
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hW {
		goto U
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hX
	if hX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
U:
	c6 = 0
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[25])))
	bp = Fn4694(m, t7, c6, c6, c6, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	if bp == 0 {
		e = z
		d = b
		f = 18
		goto a
	}
	hY = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[1])))
	t9 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[25])))
	ua = m.Env.PyDict_SetItem(m, t8, t9, bp)
	a = m.M
	if !(0 <= ua) {
		s = 18
		t = bp
		u = c6
		v = 0
		goto c
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hZ {
		goto V
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = h0
	if h0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
V:
	c7 = 0
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[26])))
	bq = Fn4694(m, uc, c7, c7, c7, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	if bq == 0 {
		e = z
		d = b
		f = 19
		goto a
	}
	h1 = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[1])))
	ue = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[26])))
	uf = m.Env.PyDict_SetItem(m, ud, ue, bq)
	a = m.M
	if !(0 <= uf) {
		s = 19
		t = bq
		u = c7
		v = 0
		goto c
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < h2 {
		goto W
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = h3
	if h3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
W:
	c8 = 0
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[27])))
	br = Fn4694(m, uh, c8, c8, c8, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	if br == 0 {
		e = z
		d = b
		f = 20
		goto a
	}
	h4 = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[1])))
	uj = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[27])))
	uk = m.Env.PyDict_SetItem(m, ui, uj, br)
	a = m.M
	if !(0 <= uk) {
		s = 20
		t = br
		u = c8
		v = 0
		goto c
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h5 {
		goto X
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = h6
	if h6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
X:
	h7 = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ul
	fn = 0
	um = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[26])))
	aq = Fn4694(m, um, b+64, 1, fn, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	if aq == 0 {
		e = 1
		d = b
		f = 21
		goto a
	}
	h8 = 21
	un = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[28])))
	bX = Fn4695(m, aq, h9)
	a = m.M
	if bX == 0 {
		ba = h8
		bb = aq
		bc = fn
		goto k
	}
	ia = 0
	uo = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[1])))
	uq = m.Env.PyDict_SetItem(m, up, h9, bX)
	a = m.M
	if ia <= uq {
		goto dd
	}
	s = h8
	t = aq
	u = bX
	v = ia
	goto c
k:
	s = ba
	t = bb
	u = bc
	v = 0
	goto c
dd:
	ib = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ib {
		goto Y
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ic
	if ic != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
Y:
	id = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < id {
		goto Z
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ie
	if ie != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Z:
	fo = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ur
	us = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[30])))
	ig = 1
	ut = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[31])))
	ar = Fn4694(m, us, b+64, ig, ut, ig)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	if ar == 0 {
		e = 1
		d = b
		f = 23
		goto a
	}
	ih = 23
	uu = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[29])))
	bY = Fn4695(m, ar, ii)
	a = m.M
	if bY == 0 {
		V = ih
		W = ar
		goto g
	}
	ij = 0
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[1])))
	ux = m.Env.PyDict_SetItem(m, uw, ii, bY)
	a = m.M
	if ux < ij {
		s = ih
		t = ar
		u = bY
		v = ij
		goto c
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ik {
		goto aa
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = il
	if il != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aa:
	im = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < im {
		goto ab
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = in
	if in != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	fp = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uy
	uz = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[30])))
	io = 1
	uA = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[31])))
	as = Fn4694(m, uz, b+64, io, uA, io)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	if as != 0 {
		goto de
	}
	e = 1
	d = b
	f = 24
	goto a
g:
	r5 = 0
	s = V
	t = W
	u = r5
	v = r5
	goto c
de:
	ip = 24
	uB = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[32])))
	bZ = Fn4695(m, as, iq)
	a = m.M
	if bZ == 0 {
		V = ip
		W = as
		goto g
	}
	ir = 0
	uC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[1])))
	uE = m.Env.PyDict_SetItem(m, uD, iq, bZ)
	a = m.M
	if uE < ir {
		s = ip
		t = as
		u = bZ
		v = ir
		goto c
	}
	is = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < is {
		goto ac
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = it
	if it != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ac:
	iu = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iu {
		goto ad
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iv
	if iv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	fq = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uF
	uG = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[30])))
	iw = 1
	uH = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[31])))
	at = Fn4694(m, uG, b+64, iw, uH, iw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	if at == 0 {
		e = 1
		d = b
		f = 25
		goto a
	}
	ix = 25
	uI = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[33])))
	b0 = Fn4695(m, at, iy)
	a = m.M
	if b0 == 0 {
		V = ix
		W = at
		goto g
	}
	iz = 0
	uJ = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[1])))
	uL = m.Env.PyDict_SetItem(m, uK, iy, b0)
	a = m.M
	if uL < iz {
		s = ix
		t = at
		u = b0
		v = iz
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iA {
		goto ae
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iB
	if iB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ae:
	iC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iC {
		goto af
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iD
	if iD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
af:
	fr = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uM
	uN = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[30])))
	iE = 1
	uO = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[31])))
	au = Fn4694(m, uN, b+64, iE, uO, iE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	if au == 0 {
		e = 1
		d = b
		f = 26
		goto a
	}
	iF = 26
	uP = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[34])))
	b1 = Fn4695(m, au, iG)
	a = m.M
	if b1 == 0 {
		V = iF
		W = au
		goto g
	}
	iH = 0
	uQ = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[1])))
	uS = m.Env.PyDict_SetItem(m, uR, iG, b1)
	a = m.M
	if uS < iH {
		s = iF
		t = au
		u = b1
		v = iH
		goto c
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iI {
		goto ag
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iJ
	if iJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ag:
	iK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iK {
		goto ah
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iL
	if iL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ah:
	fs = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uT
	uU = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[30])))
	iM = 1
	uV = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[31])))
	av = Fn4694(m, uU, b+64, iM, uV, iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	if av == 0 {
		e = 1
		d = b
		f = 27
		goto a
	}
	iN = 27
	uW = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[35])))
	b2 = Fn4695(m, av, iO)
	a = m.M
	if b2 == 0 {
		V = iN
		W = av
		goto g
	}
	iP = 0
	uX = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[1])))
	uZ = m.Env.PyDict_SetItem(m, uY, iO, b2)
	a = m.M
	if uZ < iP {
		s = iN
		t = av
		u = b2
		v = iP
		goto c
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iQ {
		goto ai
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iR
	if iR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ai:
	iS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iS {
		goto aj
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iT
	if iT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aj:
	ft = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u0
	u1 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[30])))
	iU = 1
	u2 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[31])))
	aw = Fn4694(m, u1, b+64, iU, u2, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	if aw == 0 {
		e = 1
		d = b
		f = 28
		goto a
	}
	iV = 28
	u3 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[36])))
	b3 = Fn4695(m, aw, iW)
	a = m.M
	if b3 == 0 {
		V = iV
		W = aw
		goto g
	}
	iX = 0
	u4 = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[1])))
	u6 = m.Env.PyDict_SetItem(m, u5, iW, b3)
	a = m.M
	if u6 < iX {
		s = iV
		t = aw
		u = b3
		v = iX
		goto c
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iY {
		goto ak
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iZ
	if iZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ak:
	i0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < i0 {
		goto al
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = i1
	if i1 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
al:
	fu = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u7
	u8 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[30])))
	i2 = 1
	u9 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[31])))
	ax = Fn4694(m, u8, b+64, i2, u9, i2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	if ax == 0 {
		e = 1
		d = b
		f = 29
		goto a
	}
	i3 = 29
	va = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[37])))
	b4 = Fn4695(m, ax, i4)
	a = m.M
	if b4 == 0 {
		V = i3
		W = ax
		goto g
	}
	i5 = 0
	vb = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[1])))
	vd = m.Env.PyDict_SetItem(m, vc, i4, b4)
	a = m.M
	if vd < i5 {
		s = i3
		t = ax
		u = b4
		v = i5
		goto c
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i6 {
		goto am
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = i7
	if i7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
am:
	i8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < i8 {
		goto an
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = i9
	if i9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
an:
	ve = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[24])))
	ay = Fn4696(m, vf)
	a = m.M
	if ay == 0 {
		goto ao
	}
	vg = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[38])))
	vh = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(vh)+72))
	if jb == 0 {
		goto df
	}
	vi = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, ay, ja)
	a = m.M
	b5 = vi
dg:
	if b5 != 0 {
		goto dh
	}
	gi = 34
	gj = 0
	gk = ay
ap:
	pm = 0
	cM = gi
	cN = pm
	cO = gj
	cP = pm
	cQ = gk
	goto s
ao:
	e = 1
	d = b
	f = 34
	goto a
df:
	vj = m.Env.PyObject_GetAttr(m, ay, ja)
	a = m.M
	b5 = vj
	goto dg
aq:
	s = r2
	t = r3
	u = 0
	v = r4
	goto c
ar:
	r1 = 0
	N = rX
	O = rY
	P = r1
	Q = r1
	R = rZ
	S = r0
	goto j
d:
	rX = w
	rY = x
	rZ = 0
	r0 = y
	goto ar
as:
	s = 409
	t = rV
	u = rW
	v = 0
	goto c
at:
	s = 410
	t = rT
	u = rU
	v = 0
	goto c
au:
	s = 411
	t = rR
	u = rS
	v = 0
	goto c
n:
	rQ = 0
	cH = d8
	cI = d9
	cJ = rQ
	cK = rQ
	cL = ea
	goto l
av:
	e = 1
	d = b
	f = 698
	goto a
aw:
	gz = 0
	N = 730
	O = a3
	P = gz
	Q = gz
	R = gz
	S = rP
	goto j
di:
	pn = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < pn {
		goto ax
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = po
	if po != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ax:
	a7 = m.Env.PyDict_New(m)
	a = m.M
	if a7 != 0 {
		goto dj
	}
	e = 1
	d = b
	f = 796
	goto a
dh:
	jc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jc {
		goto ay
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jd
	if jd != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ay:
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = je
	vk = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vl
	az = Fn4697(m, b5, b+68, -2147483647, je)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jf {
		goto az
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jg
	if jg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
az:
	if az == 0 {
		goto ao
	}
	vm = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[39])))
	vn = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(vn)+72))
	if ji == 0 {
		goto dk
	}
	vo = m.T0[ji].(func(*base.Module, int32, int32) int32)(m, az, jh)
	a = m.M
	bs = vo
dl:
	if bs != 0 {
		goto dm
	}
	V = 34
	W = az
	goto g
dk:
	vp = m.Env.PyObject_GetAttr(m, az, jh)
	a = m.M
	bs = vp
	goto dl
dm:
	jj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jj {
		goto aA
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jk
	if jk != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aA:
	jl = 0
	jm = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[1])))
	vr = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[40])))
	vs = m.Env.PyDict_SetItem(m, vq, vr, bs)
	a = m.M
	if !(jl <= vs) {
		bd = z
		be = b
		bf = 34
		bg = jl
		bh = 0
		bi = bs
		goto m
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jn {
		goto aB
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jo
	if jo != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aB:
	c9 = m.G1
	jp = 0
	vt = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[41])))
	vu = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[42])))
	vv = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[1])))
	vw = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[43])))
	aA = Fn4698(m, c9+687040, jp, vt, jp, vu, vv, vw)
	a = m.M
	if aA == 0 {
		e = 1
		d = b
		f = 37
		goto a
	}
	vx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	vy = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = fv
	jq = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < jq {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = jq + 1
dn:
	jr = 0
	js = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[1])))
	vA = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[41])))
	vB = m.Env.PyDict_SetItem(m, vz, vA, aA)
	a = m.M
	if !(jr <= vB) {
		bd = z
		be = b
		bf = 37
		bg = jr
		bh = 0
		bi = aA
		goto m
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jt {
		goto aC
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ju
	if ju != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aC:
	da = m.G1
	jv = 0
	vC = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[45])))
	vD = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[42])))
	vE = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[1])))
	vF = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[46])))
	aB = Fn4698(m, da+687056, jv, vC, jv, vD, vE, vF)
	a = m.M
	if aB == 0 {
		e = 1
		d = b
		f = 44
		goto a
	}
	vG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	vH = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(aB)+64)) = fw
	jw = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < jw {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = jw + 1
do:
	fx = 0
	jx = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[1])))
	vJ = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[45])))
	vK = m.Env.PyDict_SetItem(m, vI, vJ, aB)
	a = m.M
	if !(fx <= vK) {
		bd = z
		be = b
		bf = 44
		bg = fx
		bh = 0
		bi = aB
		goto m
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jy {
		goto aD
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jz
	if jz != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aD:
	vL = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[35])))
	aC = Fn4696(m, vM)
	a = m.M
	if aC == 0 {
		e = 1
		d = b
		f = 56
		goto a
	}
	vN = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[47])))
	vO = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(vO)+72))
	if jB == 0 {
		goto dp
	}
	vP = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, aC, jA)
	a = m.M
	bt = vP
dq:
	if bt != 0 {
		goto dr
	}
	bd = z
	be = b
	bf = 56
	bg = fx
	bh = 0
	bi = aC
	goto m
dp:
	vQ = m.Env.PyObject_GetAttr(m, aC, jA)
	a = m.M
	bt = vQ
	goto dq
dr:
	jC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jC {
		goto aE
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jD
	if jD != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	jE = 56
	fy = 0
	C = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if C == fy {
		r2 = jE
		r3 = bt
		r4 = fy
		goto aq
	}
	jF = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jF {
		goto aF
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jG
	if jG != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aF:
	jH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jH {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = jH + 1
ds:
	g = Fn4699(m, C)
	a = m.M
	if g != 0 {
		goto dt
	}
	jL = jE
	jM = C
	jN = 0
	jO = fy
du:
	jP = 0
	i = jL
	h = jM
	j = jP
	k = jN
	l = jO
	n = jP
	o = C
	goto b
dv:
	if g == C {
		goto aG
	}
	jQ = 0
	vT = m.G1
	vU = m.Env.PyDict_SetItemString(m, c, vT+83216, C)
	a = m.M
	if jQ <= vU {
		goto aG
	}
	i = db
	h = p
	j = c
	k = g
	l = jQ
	n = 0
	o = C
	goto b
dt:
	jI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jI {
		goto aH
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jJ
	if jJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aH:
	p = Fn4700(m, g)
	a = m.M
	if p == 0 {
		rX = 56
		rY = g
		rZ = C
		r0 = 0
		goto ar
	}
	db = 56
	fz = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[48])))
	vR = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[42])))
	vS = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[49])))
	c = Fn4701(m, p, g, jK, jK, vR, vS)
	a = m.M
	if c != 0 {
		goto dv
	}
	jL = db
	jM = p
	jN = g
	jO = 0
	goto du
aG:
	jR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jR {
		goto aI
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jS
	if jS != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aI:
	jT = 0
	q = m.Env.PyList_New(m, jT)
	a = m.M
	if q == 0 {
		jU = 0
		i = db
		h = p
		j = c
		k = g
		l = jT
		n = jU
		o = jU
		goto b
	}
	vV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vW = m.G9
	vX = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[50])))
	if vV != vW {
		goto dw
	}
	vY = m.G31
	vZ = m.Env.PyDict_SetItem(m, c, jV, vY)
	a = m.M
	jW = vZ
dx:
	fA = 0
	if fA <= jW {
		goto dy
	}
	i = 82
	h = p
	j = c
	k = g
	l = fA
	n = 0
	o = q
	goto b
dw:
	v0 = m.G31
	v1 = m.Env.PyObject_SetItem(m, c, jV, v0)
	a = m.M
	jW = v1
	goto dx
dy:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		i = 84
		h = p
		j = c
		k = g
		l = fA
		n = 0
		o = q
		goto b
	}
	jX = 0
	v2 = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[51])))
	v4 = m.G5
	v5 = m.Env.PyDict_SetItem(m, D, v3, v4)
	a = m.M
	if !(jX <= v5) {
		i = 84
		h = p
		j = c
		k = g
		l = jX
		n = D
		o = q
		goto b
	}
	jY = 0
	v6 = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[52])))
	v8 = m.G5
	v9 = m.Env.PyDict_SetItem(m, D, v7, v8)
	a = m.M
	if !(jY <= v9) {
		i = 84
		h = p
		j = c
		k = g
		l = jY
		n = D
		o = q
		goto b
	}
	jZ = 0
	wa = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[53])))
	wc = m.G5
	wd = m.Env.PyDict_SetItem(m, D, wb, wc)
	a = m.M
	if !(jZ <= wd) {
		i = 84
		h = p
		j = c
		k = g
		l = jZ
		n = D
		o = q
		goto b
	}
	j0 = 0
	we = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[54])))
	wg = m.G30
	wh = m.Env.PyDict_SetItem(m, D, wf, wg)
	a = m.M
	if !(j0 <= wh) {
		i = 84
		h = p
		j = c
		k = g
		l = j0
		n = D
		o = q
		goto b
	}
	fB = 0
	dc = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[55])))
	wj = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[42])))
	wk = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[1])))
	wl = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[56])))
	T = Fn4698(m, dc+687072, fB, wi, fB, wj, wk, wl)
	a = m.M
	if T == 0 {
		i = 84
		h = p
		j = c
		k = g
		l = fB
		n = D
		o = q
		goto b
	}
	wm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	wn = m.Env.PyList_Append(m, q, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+68)) = D
	dd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dd {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dd + 1
	if dd == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dd
	if dd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	wo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wp = m.G9
	wq = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[57])))
	if wo != wp {
		goto dz
	}
	wr = m.Env.PyDict_SetItem(m, c, j1, T)
	a = m.M
	j2 = wr
dA:
	j3 = 0
	if j3 <= j2 {
		goto dB
	}
	i = 84
	h = p
	j = c
	k = g
	l = T
	n = j3
	o = q
	goto b
dz:
	ws = m.Env.PyObject_SetItem(m, c, j1, T)
	a = m.M
	j2 = ws
	goto dA
dB:
	j4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < j4 {
		goto aJ
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = j5
	if j5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	fC = 0
	de = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[58])))
	wu = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[42])))
	wv = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[1])))
	ww = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[59])))
	X = Fn4698(m, de+687088, fC, wt, fC, wu, wv, ww)
	a = m.M
	if X == 0 {
		i = 124
		h = p
		j = c
		k = g
		l = fC
		n = 0
		o = q
		goto b
	}
	wx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	wy = m.Env.PyList_Append(m, q, X)
	a = m.M
	wz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wA = m.G9
	wB = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[60])))
	if wz != wA {
		goto dC
	}
	wC = m.Env.PyDict_SetItem(m, c, j6, X)
	a = m.M
	j7 = wC
dD:
	j8 = 0
	if j8 <= j7 {
		goto dE
	}
	i = 124
	h = p
	j = c
	k = g
	l = X
	n = j8
	o = q
	goto b
dC:
	wD = m.Env.PyObject_SetItem(m, c, j6, X)
	a = m.M
	j7 = wD
	goto dD
dE:
	j9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < j9 {
		goto aK
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ka
	if ka != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aK:
	kb = 0
	wE = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[28])))
	b6 = Fn4696(m, wF)
	a = m.M
	if b6 == 0 {
		i = 135
		h = p
		j = c
		k = g
		l = 0
		n = kb
		o = q
		goto b
	}
	bu = Fn4702(m, b6)
	a = m.M
	if bu == 0 {
		i = 135
		h = p
		j = c
		k = g
		l = b6
		n = kb
		o = q
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < kc {
		goto aL
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = kd
	if kd != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aL:
	wG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wH = m.G9
	wI = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[61])))
	if wG != wH {
		goto dF
	}
	wJ = m.Env.PyDict_SetItem(m, c, ke, bu)
	a = m.M
	kf = wJ
dG:
	kg = 0
	if kg <= kf {
		goto dH
	}
	i = 135
	h = p
	j = c
	k = g
	l = kg
	n = bu
	o = q
	goto b
dF:
	wK = m.Env.PyObject_SetItem(m, c, ke, bu)
	a = m.M
	kf = wK
	goto dG
dH:
	kh = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kh {
		goto aM
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ki
	if ki != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aM:
	fD = 0
	df = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[62])))
	wM = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[42])))
	wN = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[1])))
	wO = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[63])))
	aD = Fn4698(m, df+687104, fD, wL, fD, wM, wN, wO)
	a = m.M
	if aD == 0 {
		i = 137
		h = p
		j = c
		k = g
		l = fD
		n = 0
		o = q
		goto b
	}
	wP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	wQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wR = m.G9
	wS = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[64])))
	if wQ != wR {
		goto dI
	}
	wT = m.Env.PyDict_SetItem(m, c, kj, aD)
	a = m.M
	kk = wT
dJ:
	kl = 0
	if kl <= kk {
		goto dK
	}
	i = 137
	h = p
	j = c
	k = g
	l = kl
	n = aD
	o = q
	goto b
dI:
	wU = m.Env.PyObject_SetItem(m, c, kj, aD)
	a = m.M
	kk = wU
	goto dJ
dK:
	km = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < km {
		goto aN
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kn
	if kn != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aN:
	fE = 0
	dg = m.G1
	wV = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[65])))
	wW = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[42])))
	wX = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[1])))
	wY = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[66])))
	aE = Fn4698(m, dg+687120, fE, wV, fE, wW, wX, wY)
	a = m.M
	if aE == 0 {
		i = 140
		h = p
		j = c
		k = g
		l = fE
		n = 0
		o = q
		goto b
	}
	wZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	w0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w1 = m.G9
	w2 = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[67])))
	if w0 != w1 {
		goto dL
	}
	w3 = m.Env.PyDict_SetItem(m, c, ko, aE)
	a = m.M
	kp = w3
dM:
	kq = 0
	if kq <= kp {
		goto dN
	}
	i = 140
	h = p
	j = c
	k = g
	l = kq
	n = aE
	o = q
	goto b
dL:
	w4 = m.Env.PyObject_SetItem(m, c, ko, aE)
	a = m.M
	kp = w4
	goto dM
dN:
	kr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kr {
		goto aO
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ks
	if ks != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aO:
	fF = 0
	dh = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[68])))
	w6 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[42])))
	w7 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[1])))
	w8 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[69])))
	aF = Fn4698(m, dh+687136, fF, w5, fF, w6, w7, w8)
	a = m.M
	if aF == 0 {
		i = 143
		h = p
		j = c
		k = g
		l = fF
		n = 0
		o = q
		goto b
	}
	w9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	xa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xb = m.G9
	xc = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[70])))
	if xa != xb {
		goto dO
	}
	xd = m.Env.PyDict_SetItem(m, c, kt, aF)
	a = m.M
	ku = xd
dP:
	kv = 0
	if kv <= ku {
		goto dQ
	}
	i = 143
	h = p
	j = c
	k = g
	l = kv
	n = aF
	o = q
	goto b
dO:
	xe = m.Env.PyObject_SetItem(m, c, kt, aF)
	a = m.M
	ku = xe
	goto dP
dQ:
	kw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kw {
		goto aP
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kx
	if kx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aP:
	fG = 0
	di = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[71])))
	xg = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[42])))
	xh = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[1])))
	xi = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[72])))
	aG = Fn4698(m, di+687152, fG, xf, fG, xg, xh, xi)
	a = m.M
	if aG == 0 {
		i = 146
		h = p
		j = c
		k = g
		l = fG
		n = 0
		o = q
		goto b
	}
	xj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	xk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xl = m.G9
	xm = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[73])))
	if xk != xl {
		goto dR
	}
	xn = m.Env.PyDict_SetItem(m, c, ky, aG)
	a = m.M
	kz = xn
dS:
	kA = 0
	if kA <= kz {
		goto dT
	}
	i = 146
	h = p
	j = c
	k = g
	l = kA
	n = aG
	o = q
	goto b
dR:
	xo = m.Env.PyObject_SetItem(m, c, ky, aG)
	a = m.M
	kz = xo
	goto dS
dT:
	kB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kB {
		goto aQ
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kC
	if kC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aQ:
	fH = 0
	dj = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[74])))
	xq = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[42])))
	xr = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[1])))
	xs = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[75])))
	aH = Fn4698(m, dj+687168, fH, xp, fH, xq, xr, xs)
	a = m.M
	if aH == 0 {
		i = 149
		h = p
		j = c
		k = g
		l = fH
		n = 0
		o = q
		goto b
	}
	xt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	xu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xv = m.G9
	xw = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[76])))
	if xu != xv {
		goto dU
	}
	xx = m.Env.PyDict_SetItem(m, c, kD, aH)
	a = m.M
	kE = xx
dV:
	kF = 0
	if kF <= kE {
		goto dW
	}
	i = 149
	h = p
	j = c
	k = g
	l = kF
	n = aH
	o = q
	goto b
dU:
	xy = m.Env.PyObject_SetItem(m, c, kD, aH)
	a = m.M
	kE = xy
	goto dV
dW:
	kG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kG {
		goto aR
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kH
	if kH != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aR:
	fI = 0
	dk = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[77])))
	xA = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[42])))
	xB = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[1])))
	xC = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[78])))
	aI = Fn4698(m, dk+687184, fI, xz, fI, xA, xB, xC)
	a = m.M
	if aI == 0 {
		i = 152
		h = p
		j = c
		k = g
		l = fI
		n = 0
		o = q
		goto b
	}
	xD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	xE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xF = m.G9
	xG = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[79])))
	if xE != xF {
		goto dX
	}
	xH = m.Env.PyDict_SetItem(m, c, kI, aI)
	a = m.M
	kJ = xH
dY:
	kK = 0
	if kK <= kJ {
		goto dZ
	}
	i = 152
	h = p
	j = c
	k = g
	l = kK
	n = aI
	o = q
	goto b
dX:
	xI = m.Env.PyObject_SetItem(m, c, kI, aI)
	a = m.M
	kJ = xI
	goto dY
dZ:
	kL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kL {
		goto aS
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kM
	if kM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aS:
	fJ = 0
	dl = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[80])))
	xK = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[42])))
	xL = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[1])))
	xM = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[81])))
	aJ = Fn4698(m, dl+687200, fJ, xJ, fJ, xK, xL, xM)
	a = m.M
	if aJ == 0 {
		i = 155
		h = p
		j = c
		k = g
		l = fJ
		n = 0
		o = q
		goto b
	}
	xN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	xO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xP = m.G9
	xQ = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[82])))
	if xO != xP {
		goto d0
	}
	xR = m.Env.PyDict_SetItem(m, c, kN, aJ)
	a = m.M
	kO = xR
d1:
	kP = 0
	if kP <= kO {
		goto d2
	}
	i = 155
	h = p
	j = c
	k = g
	l = kP
	n = aJ
	o = q
	goto b
d0:
	xS = m.Env.PyObject_SetItem(m, c, kN, aJ)
	a = m.M
	kO = xS
	goto d1
d2:
	kQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kQ {
		goto aT
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kR
	if kR != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aT:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		kS = 0
		i = 158
		h = p
		j = c
		k = g
		l = kS
		n = kS
		o = q
		goto b
	}
	kT = 0
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[83])))
	xV = m.G5
	xW = m.Env.PyDict_SetItem(m, Y, xU, xV)
	a = m.M
	if !(kT <= xW) {
		i = 158
		h = p
		j = c
		k = g
		l = kT
		n = Y
		o = q
		goto b
	}
	fK = 0
	dm = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[84])))
	xY = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[42])))
	xZ = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[1])))
	x0 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[85])))
	Z = Fn4698(m, dm+687216, fK, xX, fK, xY, xZ, x0)
	a = m.M
	if Z == 0 {
		i = 158
		h = p
		j = c
		k = g
		l = fK
		n = Y
		o = q
		goto b
	}
	x1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+68)) = Y
	dn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dn {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dn + 1
	if dn == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dn
	if dn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
x:
	x2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x3 = m.G9
	x4 = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[86])))
	if x2 != x3 {
		goto d3
	}
	x5 = m.Env.PyDict_SetItem(m, c, kU, Z)
	a = m.M
	kV = x5
d4:
	kW = 0
	if kW <= kV {
		goto d5
	}
	i = 158
	h = p
	j = c
	k = g
	l = Z
	n = kW
	o = q
	goto b
d3:
	x6 = m.Env.PyObject_SetItem(m, c, kU, Z)
	a = m.M
	kV = x6
	goto d4
d5:
	kX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kX {
		goto aU
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kY
	if kY != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aU:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		kZ = 0
		i = 181
		h = p
		j = c
		k = g
		l = kZ
		n = kZ
		o = q
		goto b
	}
	k0 = 0
	x7 = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[83])))
	x9 = m.G5
	ya = m.Env.PyDict_SetItem(m, I, x8, x9)
	a = m.M
	if !(k0 <= ya) {
		i = 181
		h = p
		j = c
		k = g
		l = I
		n = k0
		o = q
		goto b
	}
	k1 = 0
	yb = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[87])))
	yd = m.G5
	ye = m.Env.PyDict_SetItem(m, I, yc, yd)
	a = m.M
	if !(k1 <= ye) {
		i = 181
		h = p
		j = c
		k = g
		l = I
		n = k1
		o = q
		goto b
	}
	fL = 0
	do = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[88])))
	yg = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[42])))
	yh = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[1])))
	yi = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[89])))
	aa = Fn4698(m, do+687232, fL, yf, fL, yg, yh, yi)
	a = m.M
	if aa == 0 {
		i = 181
		h = p
		j = c
		k = g
		l = I
		n = fL
		o = q
		goto b
	}
	yj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+68)) = I
	dp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dp {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dp + 1
	if dp == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dp
	if dp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	yk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yl = m.G9
	ym = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[90])))
	if yk != yl {
		goto d6
	}
	yn = m.Env.PyDict_SetItem(m, c, k2, aa)
	a = m.M
	k3 = yn
d7:
	k4 = 0
	if k4 <= k3 {
		goto d8
	}
	i = 181
	h = p
	j = c
	k = g
	l = k4
	n = aa
	o = q
	goto b
d6:
	yo = m.Env.PyObject_SetItem(m, c, k2, aa)
	a = m.M
	k3 = yo
	goto d7
d8:
	k5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < k5 {
		goto aV
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = k6
	if k6 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aV:
	fM = 0
	dq = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[91])))
	yq = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[42])))
	yr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[1])))
	ys = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[92])))
	ab = Fn4698(m, dq+687248, fM, yp, fM, yq, yr, ys)
	a = m.M
	if ab == 0 {
		i = 192
		h = p
		j = c
		k = g
		l = fM
		n = 0
		o = q
		goto b
	}
	yt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	yu = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = fN
	k7 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < k7 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = k7 + 1
d9:
	yv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yw = m.G9
	yx = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[93])))
	if yv != yw {
		goto ea
	}
	yy = m.Env.PyDict_SetItem(m, c, k8, ab)
	a = m.M
	k9 = yy
eb:
	la = 0
	if la <= k9 {
		goto ec
	}
	i = 192
	h = p
	j = c
	k = g
	l = la
	n = ab
	o = q
	goto b
ea:
	yz = m.Env.PyObject_SetItem(m, c, k8, ab)
	a = m.M
	k9 = yz
	goto eb
ec:
	lb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lb {
		goto aW
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lc
	if lc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aW:
	fO = 0
	dr = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[94])))
	yB = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[42])))
	yC = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[1])))
	yD = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[95])))
	aK = Fn4698(m, dr+687264, fO, yA, fO, yB, yC, yD)
	a = m.M
	if aK == 0 {
		i = 234
		h = p
		j = c
		k = g
		l = fO
		n = 0
		o = q
		goto b
	}
	yE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	yF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yG = m.G9
	yH = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[96])))
	if yF != yG {
		goto ed
	}
	yI = m.Env.PyDict_SetItem(m, c, ld, aK)
	a = m.M
	le = yI
ee:
	lf = 0
	if lf <= le {
		goto ef
	}
	i = 234
	h = p
	j = c
	k = g
	l = lf
	n = aK
	o = q
	goto b
ed:
	yJ = m.Env.PyObject_SetItem(m, c, ld, aK)
	a = m.M
	le = yJ
	goto ee
ef:
	lg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lg {
		goto aX
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = lh
	if lh != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aX:
	fP = 0
	ds = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[97])))
	yL = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[42])))
	yM = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1])))
	yN = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[98])))
	aL = Fn4698(m, ds+687280, fP, yK, fP, yL, yM, yN)
	a = m.M
	if aL == 0 {
		i = 242
		h = p
		j = c
		k = g
		l = fP
		n = 0
		o = q
		goto b
	}
	yO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	yP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yQ = m.G9
	yR = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[99])))
	if yP != yQ {
		goto eg
	}
	yS = m.Env.PyDict_SetItem(m, c, li, aL)
	a = m.M
	lj = yS
eh:
	lk = 0
	if lk <= lj {
		goto ei
	}
	i = 242
	h = p
	j = c
	k = g
	l = lk
	n = aL
	o = q
	goto b
eg:
	yT = m.Env.PyObject_SetItem(m, c, li, aL)
	a = m.M
	lj = yT
	goto eh
ei:
	ll = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ll {
		goto aY
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = lm
	if lm != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aY:
	fQ = 0
	dt = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[100])))
	yV = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[42])))
	yW = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[1])))
	yX = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[101])))
	aM = Fn4698(m, dt+687296, fQ, yU, fQ, yV, yW, yX)
	a = m.M
	if aM == 0 {
		i = 256
		h = p
		j = c
		k = g
		l = fQ
		n = 0
		o = q
		goto b
	}
	yY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	yZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y0 = m.G9
	y1 = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[102])))
	if yZ != y0 {
		goto ej
	}
	y2 = m.Env.PyDict_SetItem(m, c, ln, aM)
	a = m.M
	lo = y2
ek:
	lp = 0
	if lp <= lo {
		goto el
	}
	i = 256
	h = p
	j = c
	k = g
	l = lp
	n = aM
	o = q
	goto b
ej:
	y3 = m.Env.PyObject_SetItem(m, c, ln, aM)
	a = m.M
	lo = y3
	goto ek
el:
	lq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lq {
		goto aZ
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = lr
	if lr != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aZ:
	fR = 0
	du = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[103])))
	y5 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[42])))
	y6 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[1])))
	y7 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[104])))
	ac = Fn4698(m, du+687312, fR, y4, fR, y5, y6, y7)
	a = m.M
	if ac == 0 {
		i = 275
		h = p
		j = c
		k = g
		l = fR
		n = 0
		o = q
		goto b
	}
	y8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	y9 = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = fS
	ls = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < ls {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = ls + 1
em:
	za = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zb = m.G9
	zc = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[105])))
	if za != zb {
		goto en
	}
	zd = m.Env.PyDict_SetItem(m, c, lt, ac)
	a = m.M
	lu = zd
eo:
	lv = 0
	if lv <= lu {
		goto ep
	}
	i = 275
	h = p
	j = c
	k = g
	l = lv
	n = ac
	o = q
	goto b
en:
	ze = m.Env.PyObject_SetItem(m, c, lt, ac)
	a = m.M
	lu = ze
	goto eo
ep:
	lw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < lw {
		goto a0
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = lx
	if lx != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a0:
	fT = 0
	dv = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[106])))
	zg = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[42])))
	zh = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[1])))
	zi = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[107])))
	ad = Fn4698(m, dv+687328, fT, zf, fT, zg, zh, zi)
	a = m.M
	if ad == 0 {
		i = 292
		h = p
		j = c
		k = g
		l = fT
		n = 0
		o = q
		goto b
	}
	zj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	zk = m.Env.PyList_Append(m, q, ad)
	a = m.M
	zl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zm = m.G9
	zn = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[108])))
	if zl != zm {
		goto eq
	}
	zo = m.Env.PyDict_SetItem(m, c, ly, ad)
	a = m.M
	lz = zo
er:
	lA = 0
	if lA <= lz {
		goto es
	}
	i = 292
	h = p
	j = c
	k = g
	l = lA
	n = ad
	o = q
	goto b
eq:
	zp = m.Env.PyObject_SetItem(m, c, ly, ad)
	a = m.M
	lz = zp
	goto er
es:
	lB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lB {
		goto a1
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lC
	if lC != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a1:
	fU = 0
	dw = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[109])))
	zr = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[42])))
	zs = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[1])))
	zt = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[110])))
	aN = Fn4698(m, dw+687344, fU, zq, fU, zr, zs, zt)
	a = m.M
	if aN == 0 {
		i = 368
		h = p
		j = c
		k = g
		l = fU
		n = 0
		o = q
		goto b
	}
	zu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	zv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zw = m.G9
	zx = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[111])))
	if zv != zw {
		goto et
	}
	zy = m.Env.PyDict_SetItem(m, c, lD, aN)
	a = m.M
	lE = zy
eu:
	lF = 0
	if lF <= lE {
		goto ev
	}
	i = 368
	h = p
	j = c
	k = g
	l = lF
	n = aN
	o = q
	goto b
et:
	zz = m.Env.PyObject_SetItem(m, c, lD, aN)
	a = m.M
	lE = zz
	goto eu
ev:
	lG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lG {
		goto a2
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lH
	if lH != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a2:
	zA = m.G1
	zB = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[48])))
	aO = Fn4703(m, p, zB, g, c)
	a = m.M
	if aO == 0 {
		lI = 0
		i = db
		h = p
		j = c
		k = g
		l = lI
		n = lI
		o = q
		goto b
	}
	zC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	Fn4704(m, q, aO)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lJ {
		goto a3
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lK
	if lK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a3:
	lL = 0
	lM = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[1])))
	zE = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[48])))
	zF = m.Env.PyDict_SetItem(m, zD, zE, aO)
	a = m.M
	if !(lL <= zF) {
		i = db
		h = p
		j = c
		k = g
		l = lL
		n = aO
		o = 0
		goto b
	}
	lN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lN {
		goto a4
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lO
	if lO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a4:
	lP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lP {
		goto a5
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lQ
	if lQ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a5:
	lR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lR {
		goto a6
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = lS
	if lS != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a6:
	lT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lT {
		goto a7
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lU
	if lU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a7:
	zG = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[48])))
	b7 = Fn4696(m, zH)
	a = m.M
	if b7 == 0 {
		e = 1
		d = b
		f = 386
		goto a
	}
	lV = 0
	lW = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[1])))
	zJ = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[112])))
	zK = m.Env.PyDict_SetItem(m, zI, zJ, b7)
	a = m.M
	if !(lV <= zK) {
		w = 386
		x = b7
		y = lV
		goto d
	}
	lX = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lX {
		goto a8
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = lY
	if lY != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
a8:
	b8 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4705(m, b8, b+60, b+56, b+52)
	a = m.M
	b9 = 0
	zL = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[113])))
	ca = Fn4694(m, zM, b9, b9, b9, b9)
	a = m.M
	if ca == b9 {
		goto a9
	}
	lZ = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[1])))
	zO = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[113])))
	zP = m.Env.PyDict_SetItem(m, zN, zO, ca)
	a = m.M
	if zP < 0 {
		goto a9
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < l1 {
		goto ba
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = l2
	if l2 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ba:
	l3 = 0
	eC = 395
	zQ = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[113])))
	aP = Fn4696(m, zR)
	a = m.M
	if aP != 0 {
		goto ew
	}
	cb = eC
	cc = l3
	cd = 0
p:
	z8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Aa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4707(m, b8, z8, z9, Aa)
	a = m.M
	af = 0
	if cc == af {
		eT = cb
		eU = cd
		eV = af
		eW = af
		eX = af
		eY = af
		goto P
	}
	i = cb
	h = cc
	j = af
	k = cd
	l = af
	n = af
	o = af
	goto b
bb:
	eE = 0
	dx = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[114])))
	Af = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[42])))
	Ag = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[1])))
	Ah = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[115])))
	bv = Fn4698(m, dx+687360, eE, Ae, eE, Af, Ag, Ah)
	a = m.M
	if bv != 0 {
		goto ex
	}
	e = 1
	d = b
	f = 398
	goto a
ey:
	eD = *(*int32)(unsafe.Add(a, uint32(b8)+88))
	me = 0
	*(*int32)(unsafe.Add(a, uint32(b8)+88)) = me
	if eD == me {
		goto z
	}
	mf = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < mf {
		goto z
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = mg
	if mg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
z:
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4707(m, b8, Ab, Ac, Ad)
	a = m.M
	goto bb
a9:
	Fn4672(m, ca)
	a = m.M
	z5 = m.G3
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)))
	z7 = Fn4706(m, b8, z6)
	a = m.M
	if z7 != 0 {
		goto ey
	}
	cb = 390
	cc = 0
	cd = b9
	goto p
ew:
	zS = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[48])))
	zT = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	l5 = *(*int32)(unsafe.Add(a, uint32(zT)+72))
	if l5 == 0 {
		goto ez
	}
	zU = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, aP, l4)
	a = m.M
	ae = zU
eA:
	if ae == 0 {
		cb = eC
		cc = l3
		cd = aP
		goto p
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < l6 {
		goto bc
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = l7
	if l7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bc:
	l8 = 0
	l9 = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[1])))
	zX = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[48])))
	zY = m.Env.PyDict_SetItem(m, zW, zX, ae)
	a = m.M
	if l8 <= zY {
		goto eB
	}
	cb = eC
	cc = ae
	cd = l8
	goto p
ez:
	zV = m.Env.PyObject_GetAttr(m, aP, l4)
	a = m.M
	ae = zV
	goto eA
eB:
	ma = 0
	mb = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[1])))
	z0 = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[116])))
	z1 = m.Env.PyDict_SetItem(m, zZ, z0, ae)
	a = m.M
	if !(ma <= z1) {
		cb = eC
		cc = ae
		cd = ma
		goto p
	}
	mc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < mc {
		goto bd
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = md
	if md != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bd:
	z2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4672(m, z2)
	a = m.M
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fV
	z3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4672(m, z3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fV
	z4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4672(m, z4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fV
	goto bb
ex:
	Ai = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	mh = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[1])))
	Ak = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[114])))
	Al = m.Env.PyDict_SetItem(m, Aj, Ak, bv)
	a = m.M
	if !(0 <= Al) {
		s = 398
		t = bv
		u = eE
		v = 0
		goto c
	}
	mi = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mi {
		goto be
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mj
	if mj != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
be:
	Am = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[20])))
	aQ = Fn4696(m, An)
	a = m.M
	if aQ == 0 {
		e = 1
		d = b
		f = 409
		goto a
	}
	Ao = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[35])))
	Ap = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(Ap)+72))
	if ml == 0 {
		goto eC
	}
	Aq = m.T0[ml].(func(*base.Module, int32, int32) int32)(m, aQ, mk)
	a = m.M
	ag = Aq
eD:
	if ag == 0 {
		rV = aQ
		rW = eE
		goto as
	}
	mm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mm {
		goto bf
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mn
	if mn != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bf:
	As = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[117])))
	At = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(At)+72))
	if mp == 0 {
		goto eE
	}
	Au = m.T0[mp].(func(*base.Module, int32, int32) int32)(m, ag, mo)
	a = m.M
	bw = Au
eF:
	if bw != 0 {
		goto eG
	}
	eF = 0
	N = 409
	O = ag
	P = eF
	Q = eF
	R = eF
	S = eF
	goto j
eC:
	Ar = m.Env.PyObject_GetAttr(m, aQ, mk)
	a = m.M
	ag = Ar
	goto eD
eE:
	Av = m.Env.PyObject_GetAttr(m, ag, mo)
	a = m.M
	bw = Av
	goto eF
eG:
	mq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mq {
		goto bg
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mr
	if mr != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bg:
	fW = 0
	ms = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[1])))
	Ax = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[117])))
	Ay = m.Env.PyDict_SetItem(m, Aw, Ax, bw)
	a = m.M
	if Ay < fW {
		rV = bw
		rW = fW
		goto as
	}
	mt = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mt {
		goto bh
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = mu
	if mu != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bh:
	Az = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[20])))
	aR = Fn4696(m, AA)
	a = m.M
	if aR == 0 {
		e = 1
		d = b
		f = 410
		goto a
	}
	AB = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[35])))
	AC = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(AC)+72))
	if mw == 0 {
		goto eH
	}
	AD = m.T0[mw].(func(*base.Module, int32, int32) int32)(m, aR, mv)
	a = m.M
	ah = AD
eI:
	if ah == 0 {
		rT = aR
		rU = fW
		goto at
	}
	mx = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mx {
		goto bi
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = my
	if my != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bi:
	AF = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[118])))
	AG = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(AG)+72))
	if mA == 0 {
		goto eJ
	}
	AH = m.T0[mA].(func(*base.Module, int32, int32) int32)(m, ah, mz)
	a = m.M
	bx = AH
eK:
	if bx != 0 {
		goto eL
	}
	eG = 0
	N = 410
	O = ah
	P = eG
	Q = eG
	R = eG
	S = eG
	goto j
eH:
	AE = m.Env.PyObject_GetAttr(m, aR, mv)
	a = m.M
	ah = AE
	goto eI
eJ:
	AI = m.Env.PyObject_GetAttr(m, ah, mz)
	a = m.M
	bx = AI
	goto eK
eL:
	mB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mB {
		goto bj
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mC
	if mC != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bj:
	fX = 0
	mD = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[1])))
	AK = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[118])))
	AL = m.Env.PyDict_SetItem(m, AJ, AK, bx)
	a = m.M
	if AL < fX {
		rT = bx
		rU = fX
		goto at
	}
	mE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mE {
		goto bk
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = mF
	if mF != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bk:
	AM = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[20])))
	aS = Fn4696(m, AN)
	a = m.M
	if aS == 0 {
		e = 1
		d = b
		f = 411
		goto a
	}
	AO = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[35])))
	AP = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(AP)+72))
	if mH == 0 {
		goto eM
	}
	AQ = m.T0[mH].(func(*base.Module, int32, int32) int32)(m, aS, mG)
	a = m.M
	ai = AQ
eN:
	if ai == 0 {
		rR = aS
		rS = fX
		goto au
	}
	mI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mI {
		goto bl
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mJ
	if mJ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bl:
	AS = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[119])))
	AT = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(AT)+72))
	if mL == 0 {
		goto eO
	}
	AU = m.T0[mL].(func(*base.Module, int32, int32) int32)(m, ai, mK)
	a = m.M
	by = AU
eP:
	if by != 0 {
		goto eQ
	}
	eH = 0
	N = 411
	O = ai
	P = eH
	Q = eH
	R = eH
	S = eH
	goto j
eM:
	AR = m.Env.PyObject_GetAttr(m, aS, mG)
	a = m.M
	ai = AR
	goto eN
eO:
	AV = m.Env.PyObject_GetAttr(m, ai, mK)
	a = m.M
	by = AV
	goto eP
eQ:
	mM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < mM {
		goto bm
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = mN
	if mN != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bm:
	mO = 0
	mP = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[1])))
	AX = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[119])))
	AY = m.Env.PyDict_SetItem(m, AW, AX, by)
	a = m.M
	if AY < mO {
		rR = by
		rS = mO
		goto au
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < mQ {
		goto bn
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = mR
	if mR != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bn:
	fY = 0
	dy = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[120])))
	A0 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[42])))
	A1 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[1])))
	A2 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[121])))
	G = Fn4698(m, dy+687376, 8, AZ, fY, A0, A1, A2)
	a = m.M
	if G == 0 {
		e = 1
		d = b
		f = 414
		goto a
	}
	A3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	A4 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[122])))
	mS = 0
	mT = m.Env.PyObject_CallObject(m, A5, mS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = mT
	fZ = 414
	if mT == mS {
		ba = fZ
		bb = G
		bc = fY
		goto k
	}
	A6 = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[119])))
	mU = Fn4696(m, A7)
	a = m.M
	if mU == 0 {
		ba = fZ
		bb = G
		bc = fY
		goto k
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(G)+56))
	*(*int32)(unsafe.Add(a, uint32(A8)+8)) = mU
	A9 = m.G2
	*(*int32)(unsafe.Add(a, uint32(G)+72)) = A9 + 2658
	mV = 0
	mW = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[1])))
	Bb = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[120])))
	Bc = m.Env.PyDict_SetItem(m, Ba, Bb, G)
	a = m.M
	if Bc < mV {
		ba = fZ
		bb = G
		bc = mV
		goto k
	}
	mX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mX {
		goto bo
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mY
	if mY != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bo:
	f0 = 0
	dz = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[123])))
	Be = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[42])))
	Bf = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[1])))
	Bg = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[124])))
	bz = Fn4698(m, dz+687392, f0, Bd, f0, Be, Bf, Bg)
	a = m.M
	if bz == 0 {
		e = 1
		d = b
		f = 444
		goto a
	}
	Bh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	mZ = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[1])))
	Bj = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[123])))
	Bk = m.Env.PyDict_SetItem(m, Bi, Bj, bz)
	a = m.M
	if !(0 <= Bk) {
		s = 444
		t = bz
		u = f0
		v = 0
		goto c
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < m0 {
		goto bp
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = m1
	if m1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bp:
	m2 = 0
	dA = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[125])))
	Bm = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[42])))
	Bn = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[1])))
	Bo = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[126])))
	bA = Fn4698(m, dA+687408, 8, Bl, m2, Bm, Bn, Bo)
	a = m.M
	if bA == 0 {
		e = 1
		d = b
		f = 449
		goto a
	}
	Bp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	m3 = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[1])))
	Br = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[125])))
	Bs = m.Env.PyDict_SetItem(m, Bq, Br, bA)
	a = m.M
	if !(0 <= Bs) {
		s = 449
		t = bA
		u = m2
		v = 0
		goto c
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < m4 {
		goto bq
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = m5
	if m5 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bq:
	m6 = 0
	dB = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[127])))
	Bu = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[42])))
	Bv = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[1])))
	Bw = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[128])))
	bB = Fn4698(m, dB+687424, 8, Bt, m6, Bu, Bv, Bw)
	a = m.M
	if bB == 0 {
		e = 1
		d = b
		f = 497
		goto a
	}
	Bx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	m7 = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[1])))
	Bz = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[127])))
	BA = m.Env.PyDict_SetItem(m, By, Bz, bB)
	a = m.M
	if !(0 <= BA) {
		s = 497
		t = bB
		u = m6
		v = 0
		goto c
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < m8 {
		goto br
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = m9
	if m9 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
br:
	na = 0
	dC = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[129])))
	BC = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[42])))
	BD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[1])))
	BE = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[130])))
	bC = Fn4698(m, dC+687440, 8, BB, na, BC, BD, BE)
	a = m.M
	if bC == 0 {
		e = 1
		d = b
		f = 545
		goto a
	}
	BF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	nb = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[1])))
	BH = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[129])))
	BI = m.Env.PyDict_SetItem(m, BG, BH, bC)
	a = m.M
	if !(0 <= BI) {
		s = 545
		t = bC
		u = na
		v = 0
		goto c
	}
	nc = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < nc {
		goto bs
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = nd
	if nd != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bs:
	ne = 0
	eI = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[4])))
	nf = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[131])))
	BK = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[42])))
	BL = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[132])))
	r = Fn4701(m, ne, BJ, nf, nf, BK, BL)
	a = m.M
	if r == 0 {
		e = 1
		d = b
		f = 567
		goto a
	}
	ng = 574
	dD = m.G1
	f1 = 0
	BM = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[133])))
	BN = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[42])))
	BO = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[1])))
	BP = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[134])))
	aT = Fn4698(m, dD+687456, f1, BM, f1, BN, BO, BP)
	a = m.M
	if aT == f1 {
		ba = ng
		bb = r
		bc = ne
		goto k
	}
	BQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	BR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	BS = m.G9
	BT = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[57])))
	if BR != BS {
		goto eR
	}
	BU = m.Env.PyDict_SetItem(m, r, nh, aT)
	a = m.M
	ni = BU
eS:
	nj = 0
	if nj <= ni {
		goto eT
	}
	s = ng
	t = r
	u = aT
	v = nj
	goto c
eR:
	BV = m.Env.PyObject_SetItem(m, r, nh, aT)
	a = m.M
	ni = BV
	goto eS
eT:
	nk = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nk {
		goto bt
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = nl
	if nl != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bt:
	nm = 591
	eJ = 0
	dE = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[135])))
	BX = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[42])))
	BY = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[1])))
	BZ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[136])))
	aU = Fn4698(m, dE+687472, eJ, BW, eJ, BX, BY, BZ)
	a = m.M
	if aU == eJ {
		ba = nm
		bb = r
		bc = eJ
		goto k
	}
	B0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	B1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	B2 = m.G9
	B3 = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[137])))
	if B1 != B2 {
		goto eU
	}
	B4 = m.Env.PyDict_SetItem(m, r, nn, aU)
	a = m.M
	no = B4
eV:
	np = 0
	if np <= no {
		goto eW
	}
	s = nm
	t = r
	u = aU
	v = np
	goto c
eU:
	B5 = m.Env.PyObject_SetItem(m, r, nn, aU)
	a = m.M
	no = B5
	goto eV
eW:
	nq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nq {
		goto bu
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = nr
	if nr != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bu:
	ns = 594
	eK = 0
	dF = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[138])))
	B7 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[42])))
	B8 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[1])))
	B9 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[139])))
	aV = Fn4698(m, dF+687488, eK, B6, eK, B7, B8, B9)
	a = m.M
	if aV == eK {
		ba = ns
		bb = r
		bc = eK
		goto k
	}
	Ca = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	Cb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Cc = m.G9
	Cd = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[140])))
	if Cb != Cc {
		goto eX
	}
	Ce = m.Env.PyDict_SetItem(m, r, nt, aV)
	a = m.M
	nu = Ce
eY:
	nv = 0
	if nv <= nu {
		goto eZ
	}
	s = ns
	t = r
	u = aV
	v = nv
	goto c
eX:
	Cf = m.Env.PyObject_SetItem(m, r, nt, aV)
	a = m.M
	nu = Cf
	goto eY
eZ:
	nw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nw {
		goto bv
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nx
	if nx != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bv:
	ny = 597
	f2 = 0
	dG = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[141])))
	Ch = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[42])))
	Ci = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[1])))
	Cj = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[142])))
	aW = Fn4698(m, dG+687504, 8, Cg, f2, Ch, Ci, Cj)
	a = m.M
	if aW == f2 {
		ba = ny
		bb = r
		bc = f2
		goto k
	}
	Ck = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	Cl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Cm = m.G9
	Cn = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[143])))
	if Cl != Cm {
		goto e0
	}
	Co = m.Env.PyDict_SetItem(m, r, nz, aW)
	a = m.M
	nA = Co
e1:
	nB = 0
	if nB <= nA {
		goto e2
	}
	s = ny
	t = r
	u = aW
	v = nB
	goto c
e0:
	Cp = m.Env.PyObject_SetItem(m, r, nz, aW)
	a = m.M
	nA = Cp
	goto e1
e2:
	nC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nC {
		goto bw
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nD
	if nD != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bw:
	nE = 604
	eL = 0
	dH = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[144])))
	Cr = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[42])))
	Cs = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[1])))
	Ct = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[145])))
	aX = Fn4698(m, dH+687520, eL, Cq, eL, Cr, Cs, Ct)
	a = m.M
	if aX == eL {
		r2 = nE
		r3 = r
		r4 = eL
		goto aq
	}
	Cu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	Cv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Cw = m.G9
	Cx = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[39])))
	if Cv != Cw {
		goto e3
	}
	Cy = m.Env.PyDict_SetItem(m, r, nF, aX)
	a = m.M
	nG = Cy
e4:
	nH = 0
	if nH <= nG {
		goto e5
	}
	s = nE
	t = r
	u = aX
	v = nH
	goto c
e3:
	Cz = m.Env.PyObject_SetItem(m, r, nF, aX)
	a = m.M
	nG = Cz
	goto e4
e5:
	nI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nI {
		goto bx
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nJ
	if nJ != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bx:
	nK = 611
	eM = 0
	dI = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[146])))
	CB = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[42])))
	CC = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[1])))
	CD = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[147])))
	aY = Fn4698(m, dI+687536, eM, CA, eM, CB, CC, CD)
	a = m.M
	if aY == eM {
		d8 = nK
		d9 = r
		ea = eM
		goto n
	}
	CE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	CF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	CG = m.G9
	CH = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[148])))
	if CF != CG {
		goto e6
	}
	CI = m.Env.PyDict_SetItem(m, r, nL, aY)
	a = m.M
	nM = CI
e7:
	nN = 0
	if nN <= nM {
		goto e8
	}
	cH = nK
	cI = r
	cJ = aY
	cK = 0
	cL = nN
	goto l
e6:
	CJ = m.Env.PyObject_SetItem(m, r, nL, aY)
	a = m.M
	nM = CJ
	goto e7
e8:
	nO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < nO {
		goto by
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = nP
	if nP != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
by:
	nQ = 618
	eN = 0
	dJ = m.G1
	CK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[149])))
	CL = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[42])))
	CM = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[1])))
	CN = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[150])))
	aZ = Fn4698(m, dJ+687552, eN, CK, eN, CL, CM, CN)
	a = m.M
	if aZ == eN {
		d8 = nQ
		d9 = r
		ea = eN
		goto n
	}
	CO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	CP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	CQ = m.G9
	CR = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[151])))
	if CP != CQ {
		goto e9
	}
	CS = m.Env.PyDict_SetItem(m, r, nR, aZ)
	a = m.M
	nS = CS
fa:
	nT = 0
	if nT <= nS {
		goto fb
	}
	cH = nQ
	cI = r
	cJ = aZ
	cK = 0
	cL = nT
	goto l
e9:
	CT = m.Env.PyObject_SetItem(m, r, nR, aZ)
	a = m.M
	nS = CT
	goto fa
fb:
	nU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < nU {
		goto bz
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = nV
	if nV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bz:
	nW = 627
	f3 = 0
	dK = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[152])))
	CV = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[42])))
	CW = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[1])))
	CX = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[153])))
	aj = Fn4698(m, dK+687568, 8, CU, f3, CV, CW, CX)
	a = m.M
	if aj == f3 {
		d8 = nW
		d9 = r
		ea = f3
		goto n
	}
	CY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	CZ = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(aj)+64)) = f4
	nX = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < nX {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = nX + 1
fc:
	C0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	C1 = m.G9
	C2 = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[155])))
	if C0 != C1 {
		goto fd
	}
	C3 = m.Env.PyDict_SetItem(m, r, nY, aj)
	a = m.M
	nZ = C3
fe:
	n0 = 0
	if n0 <= nZ {
		goto ff
	}
	cH = nW
	cI = r
	cJ = aj
	cK = 0
	cL = n0
	goto l
fd:
	C4 = m.Env.PyObject_SetItem(m, r, nY, aj)
	a = m.M
	nZ = C4
	goto fe
ff:
	n1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < n1 {
		goto bA
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = n2
	if n2 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bA:
	n3 = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[4])))
	C6 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[131])))
	n4 = 567
	C7 = m.G8
	bD = Fn4703(m, C7, C6, C5, r)
	a = m.M
	if bD == 0 {
		V = n4
		W = r
		goto g
	}
	C8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	n5 = 0
	n6 = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[1])))
	Da = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[131])))
	Db = m.Env.PyDict_SetItem(m, C9, Da, bD)
	a = m.M
	if !(n5 <= Db) {
		cH = n4
		cI = r
		cJ = bD
		cK = 0
		cL = n5
		goto l
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < n7 {
		goto bB
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = n8
	if n8 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bB:
	n9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < n9 {
		goto bC
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = oa
	if oa != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bC:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		e = 1
		d = b
		f = 642
		goto a
	}
	ob = 0
	oc = 642
	Dc = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[156])))
	De = m.G5
	Df = m.Env.PyDict_SetItem(m, ak, Dd, De)
	a = m.M
	if Df < ob {
		d8 = oc
		d9 = ak
		ea = ob
		goto n
	}
	eO = 0
	dL = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[157])))
	Dh = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[42])))
	Di = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[1])))
	Dj = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[158])))
	a0 = Fn4698(m, dL+687584, eO, Dg, eO, Dh, Di, Dj)
	a = m.M
	if a0 == eO {
		d8 = oc
		d9 = ak
		ea = eO
		goto n
	}
	Dk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+68)) = ak
	dM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dM {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dM + 1
	if dM == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dM
	if dM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
A:
	od = 0
	oe = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[1])))
	Dm = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[157])))
	Dn = m.Env.PyDict_SetItem(m, Dl, Dm, a0)
	a = m.M
	if !(od <= Dn) {
		w = 642
		x = a0
		y = od
		goto d
	}
	of = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < of {
		goto bD
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = og
	if og != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bD:
	Do = m.G1
	Dp = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[26])))
	a1 = Fn4696(m, Dp)
	a = m.M
	if a1 == 0 {
		goto av
	}
	Dq = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[159])))
	Dr = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	oi = *(*int32)(unsafe.Add(a, uint32(Dr)+72))
	if oi == 0 {
		goto fg
	}
	Ds = m.T0[oi].(func(*base.Module, int32, int32) int32)(m, a1, oh)
	a = m.M
	bE = Ds
fh:
	if bE != 0 {
		goto fi
	}
	gi = 698
	gj = 0
	gk = a1
	goto ap
fg:
	Dt = m.Env.PyObject_GetAttr(m, a1, oh)
	a = m.M
	bE = Dt
	goto fh
fi:
	oj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < oj {
		goto bE
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ok
	if ok != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bE:
	f5 = 0
	dN = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[160])))
	Dv = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[42])))
	Dw = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[1])))
	Dx = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[161])))
	ce = Fn4698(m, dN+687600, f5, Du, f5, Dv, Dw, Dx)
	a = m.M
	if ce == 0 {
		cR = z
		cS = b
		cT = 698
		cU = bE
		cV = f5
		goto v
	}
	Dy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ce
	ol = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ol
	cf = Fn4697(m, bE, b+68, -2147483647, ol)
	a = m.M
	om = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < om {
		goto bF
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = on
	if on != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bF:
	oo = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < oo {
		goto bG
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = op
	if op != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bG:
	if cf == 0 {
		goto av
	}
	oq = 0
	or = m.G1
	Dz = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[1])))
	DA = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[160])))
	DB = m.Env.PyDict_SetItem(m, Dz, DA, cf)
	a = m.M
	if !(oq <= DB) {
		w = 698
		x = cf
		y = oq
		goto d
	}
	os = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < os {
		goto bH
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ot
	if ot != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bH:
	dO = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[162])))
	DD = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[42])))
	DE = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[1])))
	DF = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[163])))
	a2 = Fn4698(m, dO+687616, 8, DC, 0, DD, DE, DF)
	a = m.M
	if a2 == 0 {
		e = 1
		d = b
		f = 710
		goto a
	}
	DG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	DH = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(a2)+64)) = f6
	ou = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < ou {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = ou + 1
fj:
	ov = 0
	ow = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[1])))
	DJ = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[162])))
	DK = m.Env.PyDict_SetItem(m, DI, DJ, a2)
	a = m.M
	if !(ov <= DK) {
		w = 710
		x = a2
		y = ov
		goto d
	}
	ox = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ox {
		goto bI
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = oy
	if oy != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bI:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		e = 1
		d = b
		f = 730
		goto a
	}
	oz = 0
	DL = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(DL)+uint32(_consts[51])))
	DN = m.G5
	DO = m.Env.PyDict_SetItem(m, a3, DM, DN)
	a = m.M
	if DO < oz {
		rP = oz
		goto aw
	}
	eP = 0
	dP = m.G1
	DP = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[164])))
	DQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[42])))
	DR = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[1])))
	DS = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[165])))
	a4 = Fn4698(m, dP+687632, eP, DP, eP, DQ, DR, DS)
	a = m.M
	if a4 == eP {
		rP = eP
		goto aw
	}
	DT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+68)) = a3
	dQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dQ {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dQ + 1
	if dQ == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dQ
	if dQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
B:
	f7 = 0
	oA = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[1])))
	DV = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[164])))
	DW = m.Env.PyDict_SetItem(m, DU, DV, a4)
	a = m.M
	if !(f7 <= DW) {
		cR = z
		cS = b
		cT = 730
		cU = a4
		cV = f7
		goto v
	}
	oB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < oB {
		goto bJ
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = oC
	if oC != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bJ:
	DX = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(DX)+uint32(_consts[35])))
	a5 = Fn4696(m, DY)
	a = m.M
	if a5 == 0 {
		e = 1
		d = b
		f = 762
		goto a
	}
	DZ = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[166])))
	D0 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	oE = *(*int32)(unsafe.Add(a, uint32(D0)+72))
	if oE == 0 {
		goto fk
	}
	D1 = m.T0[oE].(func(*base.Module, int32, int32) int32)(m, a5, oD)
	a = m.M
	bF = D1
fl:
	if bF != 0 {
		goto fm
	}
	cR = z
	cS = b
	cT = 762
	cU = a5
	cV = f7
	goto v
fk:
	D2 = m.Env.PyObject_GetAttr(m, a5, oD)
	a = m.M
	bF = D2
	goto fl
fm:
	oF = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < oF {
		goto bK
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = oG
	if oG != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	oH = 762
	oI = 0
	A = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if A == 0 {
		f8 = 0
		N = oH
		O = bF
		P = f8
		Q = f8
		R = oI
		S = f8
		goto j
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < oJ {
		goto bL
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = oK
	if oK != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bL:
	oL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oL {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = oL + 1
fn:
	E = Fn4699(m, A)
	a = m.M
	if E == 0 {
		oM = 0
		N = oH
		O = A
		P = A
		Q = oM
		R = oI
		S = oM
		goto j
	}
	oN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oN {
		goto bM
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = oO
	if oO != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bM:
	H = Fn4700(m, E)
	a = m.M
	if H == 0 {
		oP = 0
		cM = 762
		cN = A
		cO = oP
		cP = oP
		cQ = E
		goto s
	}
	f9 = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[167])))
	D3 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[42])))
	D4 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[168])))
	B = Fn4701(m, H, E, oQ, oQ, D3, D4)
	a = m.M
	if B == 0 {
		oR = 0
		N = 762
		O = H
		P = A
		Q = oR
		R = oR
		S = E
		goto j
	}
	if E == A {
		goto bN
	}
	oS = 0
	D5 = m.G1
	D6 = m.Env.PyDict_SetItemString(m, B, D5+83216, A)
	a = m.M
	if oS <= D6 {
		goto bN
	}
	o6 = 762
	o7 = oS
	o8 = A
fo:
	i = o6
	h = B
	j = E
	k = H
	l = o7
	n = o8
	o = 0
	goto b
fp:
	pd = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pd {
		goto bO
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pe
	if pe != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bO:
	pf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < pf {
		goto bP
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = pg
	if pg != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bP:
	ph = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ph {
		goto bQ
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = pi
	if pi != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bQ:
	pj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pj {
		goto bR
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pk
	if pk != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bR:
	gh = 0
	dT = m.G1
	Ez = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[169])))
	EA = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[42])))
	EB = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[1])))
	EC = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[170])))
	bG = Fn4698(m, dT+687680, gh, Ez, gh, EA, EB, EC)
	a = m.M
	if bG != 0 {
		goto fq
	}
	e = 1
	d = b
	f = 791
	goto a
C:
	i = ge
	h = B
	j = E
	k = H
	l = 0
	n = gf
	o = gg
	goto b
fr:
	Ev = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	Fn4704(m, J, a6)
	a = m.M
	o9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < o9 {
		goto bS
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pa
	if pa != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bS:
	pb = 0
	pc = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[1])))
	Ex = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[167])))
	Ey = m.Env.PyDict_SetItem(m, Ew, Ex, a6)
	a = m.M
	if pb <= Ey {
		goto fp
	}
	ge = ga
	gf = pb
	gg = a6
	goto C
bN:
	oT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oT {
		goto bT
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = oU
	if oU != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bT:
	oV = 0
	ga = 762
	J = m.Env.PyList_New(m, oV)
	a = m.M
	if J == 0 {
		oW = 0
		i = ga
		h = B
		j = E
		k = H
		l = oW
		n = oW
		o = oV
		goto b
	}
	gb = 0
	dR = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[171])))
	D8 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[42])))
	D9 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[1])))
	Ea = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[172])))
	al = Fn4698(m, dR+687648, gb, D7, gb, D8, D9, Ea)
	a = m.M
	if al == 0 {
		ge = 770
		gf = J
		gg = gb
		goto C
	}
	Eb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	Ec = m.Env.PyList_Append(m, J, al)
	a = m.M
	Ed = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Ee = m.G9
	Ef = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[57])))
	if Ed != Ee {
		goto fs
	}
	Eg = m.Env.PyDict_SetItem(m, B, oX, al)
	a = m.M
	oY = Eg
ft:
	if 0 <= oY {
		goto fu
	}
	i = 770
	h = B
	j = E
	k = H
	l = 0
	n = J
	o = al
	goto b
fs:
	Eh = m.Env.PyObject_SetItem(m, B, oX, al)
	a = m.M
	oY = Eh
	goto ft
fu:
	oZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oZ {
		goto bU
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = o0
	if o0 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bU:
	gc = 0
	dS = m.G1
	Ei = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[173])))
	Ej = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[42])))
	Ek = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[1])))
	El = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[174])))
	am = Fn4698(m, dS+687664, gc, Ei, gc, Ej, Ek, El)
	a = m.M
	if am == 0 {
		ge = 776
		gf = J
		gg = gc
		goto C
	}
	Em = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	En = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = gd
	o1 = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < o1 {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = o1 + 1
fv:
	Eo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Ep = m.G9
	Eq = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[93])))
	if Eo != Ep {
		goto fw
	}
	Er = m.Env.PyDict_SetItem(m, B, o2, am)
	a = m.M
	o3 = Er
fx:
	if 0 <= o3 {
		goto fy
	}
	i = 776
	h = B
	j = E
	k = H
	l = 0
	n = J
	o = am
	goto b
fw:
	Es = m.Env.PyObject_SetItem(m, B, o2, am)
	a = m.M
	o3 = Es
	goto fx
fy:
	o4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < o4 {
		goto bV
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = o5
	if o5 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bV:
	Et = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[167])))
	a6 = Fn4703(m, H, Eu, E, B)
	a = m.M
	if a6 != 0 {
		goto fr
	}
	o6 = ga
	o7 = 0
	o8 = J
	goto fo
fq:
	ED = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	pl = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[1])))
	EF = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[169])))
	EG = m.Env.PyDict_SetItem(m, EE, EF, bG)
	a = m.M
	if 0 <= EG {
		goto di
	}
	gi = 791
	gj = gh
	gk = bG
	goto ap
dj:
	pp = 0
	EH = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[175])))
	EJ = m.G30
	EK = m.Env.PyDict_SetItem(m, a7, EI, EJ)
	a = m.M
	if EK < pp {
		rN = pp
		goto bW
	}
	eQ = 0
	dU = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[176])))
	EM = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[42])))
	EN = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[1])))
	EO = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[177])))
	a8 = Fn4698(m, dU+687696, eQ, EL, eQ, EM, EN, EO)
	a = m.M
	if a8 == eQ {
		rN = eQ
		goto bW
	}
	EP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+68)) = a7
	dV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dV {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dV + 1
	if dV == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dV
	if dV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
D:
	pq = 0
	pr = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[1])))
	ER = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[176])))
	ES = m.Env.PyDict_SetItem(m, EQ, ER, a8)
	a = m.M
	if pq <= ES {
		goto fz
	}
	w = 796
	x = a8
	y = pq
	goto d
bW:
	rO = 0
	cM = 796
	cN = rN
	cO = rO
	cP = rO
	cQ = a7
	goto s
fz:
	ps = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ps {
		goto bX
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pt
	if pt != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bX:
	gl = 0
	dW = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[178])))
	EU = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[42])))
	EV = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[1])))
	EW = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[179])))
	bH = Fn4698(m, dW+687712, gl, ET, gl, EU, EV, EW)
	a = m.M
	if bH == 0 {
		e = 1
		d = b
		f = 942
		goto a
	}
	EX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	pu = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[1])))
	EZ = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[178])))
	E0 = m.Env.PyDict_SetItem(m, EY, EZ, bH)
	a = m.M
	if !(0 <= E0) {
		w = 942
		x = bH
		y = gl
		goto d
	}
	pv = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < pv {
		goto bY
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = pw
	if pw != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bY:
	gm = 0
	dX = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[180])))
	E2 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[42])))
	E3 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[1])))
	E4 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[181])))
	bI = Fn4698(m, dX+687728, gm, E1, gm, E2, E3, E4)
	a = m.M
	if bI == 0 {
		e = 1
		d = b
		f = 1019
		goto a
	}
	E5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	px = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[1])))
	E7 = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[180])))
	E8 = m.Env.PyDict_SetItem(m, E6, E7, bI)
	a = m.M
	if !(0 <= E8) {
		w = 1019
		x = bI
		y = gm
		goto d
	}
	py = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < py {
		goto bZ
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = pz
	if pz != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bZ:
	gn = 0
	dY = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[182])))
	Fa = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[42])))
	Fb = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[1])))
	Fc = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[183])))
	bJ = Fn4698(m, dY+687744, gn, E9, gn, Fa, Fb, Fc)
	a = m.M
	if bJ == 0 {
		e = 1
		d = b
		f = 1042
		goto a
	}
	Fd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	pA = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[1])))
	Ff = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[182])))
	Fg = m.Env.PyDict_SetItem(m, Fe, Ff, bJ)
	a = m.M
	if !(0 <= Fg) {
		w = 1042
		x = bJ
		y = gn
		goto d
	}
	pB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < pB {
		goto b0
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = pC
	if pC != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
b0:
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[182])))
	cg = Fn4696(m, Fi)
	a = m.M
	if cg == 0 {
		goto b1
	}
	Fj = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[48])))
	dZ = Fn4696(m, Fk)
	a = m.M
	if dZ != 0 {
		goto fA
	}
	V = 1069
	W = cg
	goto g
b1:
	e = 1
	d = b
	f = 1069
	goto a
fA:
	pD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dZ
	ch = Fn4697(m, cg, b+68, -2147483647, pD)
	a = m.M
	pE = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < pE {
		goto b2
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = pF
	if pF != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
b2:
	pG = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < pG {
		goto b3
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = pH
	if pH != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
b3:
	if ch == 0 {
		goto b1
	}
	pI = 0
	pJ = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[1])))
	Fm = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[184])))
	Fn = m.Env.PyDict_SetItem(m, Fl, Fm, ch)
	a = m.M
	if !(pI <= Fn) {
		w = 1069
		x = ch
		y = pI
		goto d
	}
	pK = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < pK {
		goto b4
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = pL
	if pL != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
b4:
	Fo = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[27])))
	a9 = Fn4696(m, Fp)
	a = m.M
	if a9 == 0 {
		goto b5
	}
	Fq = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[185])))
	Fr = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(Fr)+72))
	if pN == 0 {
		goto fB
	}
	Fs = m.T0[pN].(func(*base.Module, int32, int32) int32)(m, a9, pM)
	a = m.M
	ci = Fs
fC:
	if ci != 0 {
		goto fD
	}
	pO = 0
	bd = z
	be = b
	bf = 1075
	bg = pO
	bh = pO
	bi = a9
	goto m
b5:
	e = 1
	d = b
	f = 1075
	goto a
fB:
	Ft = m.Env.PyObject_GetAttr(m, a9, pM)
	a = m.M
	ci = Ft
	goto fC
fD:
	pP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pP {
		goto b6
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pQ
	if pQ != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
b6:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cj = Fn4697(m, ci, b+68, -2147483648, 0)
	a = m.M
	pR = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < pR {
		goto b7
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = pS
	if pS != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
b7:
	if cj == 0 {
		goto b5
	}
	pT = 0
	pU = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[1])))
	Fv = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[186])))
	Fw = m.Env.PyDict_SetItem(m, Fu, Fv, cj)
	a = m.M
	if !(pT <= Fw) {
		w = 1075
		x = cj
		y = pT
		goto d
	}
	pV = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < pV {
		goto b8
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = pW
	if pW != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
b8:
	pX = 0
	ck = m.Env.PySet_New(m, pX)
	a = m.M
	if ck == 0 {
		e = 1
		d = b
		f = 1076
		goto a
	}
	pY = m.G1
	Fx = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[1])))
	Fy = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[187])))
	Fz = m.Env.PyDict_SetItem(m, Fx, Fy, ck)
	a = m.M
	if !(0 <= Fz) {
		w = 1076
		x = ck
		y = pX
		goto d
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < pZ {
		goto b9
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = p0
	if p0 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
b9:
	cl = m.Env.PyDict_New(m)
	a = m.M
	if cl == 0 {
		e = 1
		d = b
		f = 1080
		goto a
	}
	p1 = 0
	p2 = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[1])))
	FB = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[188])))
	FC = m.Env.PyDict_SetItem(m, FA, FB, cl)
	a = m.M
	if !(p1 <= FC) {
		w = 1080
		x = cl
		y = p1
		goto d
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < p3 {
		goto ca
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = p4
	if p4 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ca:
	gp = 0
	d0 = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[189])))
	FE = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[42])))
	FF = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[1])))
	FG = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[190])))
	bK = Fn4698(m, d0+687760, gp, FD, gp, FE, FF, FG)
	a = m.M
	if bK == 0 {
		e = 1
		d = b
		f = 1083
		goto a
	}
	FH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	p5 = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[1])))
	FJ = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[189])))
	FK = m.Env.PyDict_SetItem(m, FI, FJ, bK)
	a = m.M
	if !(0 <= FK) {
		w = 1083
		x = bK
		y = gp
		goto d
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < p6 {
		goto cb
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = p7
	if p7 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cb:
	gq = 0
	d1 = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[191])))
	FM = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[42])))
	FN = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[1])))
	FO = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[192])))
	bL = Fn4698(m, d1+687776, gq, FL, gq, FM, FN, FO)
	a = m.M
	if bL == 0 {
		e = 1
		d = b
		f = 1088
		goto a
	}
	FP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	p8 = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[1])))
	FR = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[191])))
	FS = m.Env.PyDict_SetItem(m, FQ, FR, bL)
	a = m.M
	if !(0 <= FS) {
		w = 1088
		x = bL
		y = gq
		goto d
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < p9 {
		goto cc
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = qa
	if qa != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cc:
	gr = 0
	d2 = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[193])))
	FU = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[42])))
	FV = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[1])))
	FW = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[194])))
	bM = Fn4698(m, d2+687792, gr, FT, gr, FU, FV, FW)
	a = m.M
	if bM == 0 {
		e = 1
		d = b
		f = 1093
		goto a
	}
	FX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	qb = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[1])))
	FZ = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[193])))
	F0 = m.Env.PyDict_SetItem(m, FY, FZ, bM)
	a = m.M
	if !(0 <= F0) {
		w = 1093
		x = bM
		y = gr
		goto d
	}
	qc = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < qc {
		goto cd
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = qd
	if qd != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cd:
	gs = 0
	d3 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[195])))
	F2 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[42])))
	F3 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[1])))
	F4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[196])))
	bN = Fn4698(m, d3+687808, gs, F1, gs, F2, F3, F4)
	a = m.M
	if bN == 0 {
		e = 1
		d = b
		f = 1101
		goto a
	}
	F5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	qe = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[1])))
	F7 = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[195])))
	F8 = m.Env.PyDict_SetItem(m, F6, F7, bN)
	a = m.M
	if !(0 <= F8) {
		w = 1101
		x = bN
		y = gs
		goto d
	}
	qf = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < qf {
		goto ce
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = qg
	if qg != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ce:
	gt = 0
	d4 = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[197])))
	Ga = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[42])))
	Gb = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[1])))
	Gc = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[198])))
	bO = Fn4698(m, d4+687824, gt, F9, gt, Ga, Gb, Gc)
	a = m.M
	if bO == 0 {
		e = 1
		d = b
		f = 1109
		goto a
	}
	Gd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	qh = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[1])))
	Gf = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[197])))
	Gg = m.Env.PyDict_SetItem(m, Ge, Gf, bO)
	a = m.M
	if !(0 <= Gg) {
		w = 1109
		x = bO
		y = gt
		goto d
	}
	qi = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < qi {
		goto cf
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = qj
	if qj != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cf:
	gu = 0
	d5 = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[199])))
	Gi = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[42])))
	Gj = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[1])))
	Gk = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[200])))
	bP = Fn4698(m, d5+687840, gu, Gh, gu, Gi, Gj, Gk)
	a = m.M
	if bP == 0 {
		e = 1
		d = b
		f = 1118
		goto a
	}
	Gl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	qk = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[1])))
	Gn = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[199])))
	Go = m.Env.PyDict_SetItem(m, Gm, Gn, bP)
	a = m.M
	if !(0 <= Go) {
		w = 1118
		x = bP
		y = gu
		goto d
	}
	ql = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ql {
		goto cg
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = qm
	if qm != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cg:
	gv = 0
	d6 = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[201])))
	Gq = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[42])))
	Gr = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[1])))
	Gs = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[202])))
	bQ = Fn4698(m, d6+687856, gv, Gp, gv, Gq, Gr, Gs)
	a = m.M
	if bQ == 0 {
		e = 1
		d = b
		f = 1123
		goto a
	}
	Gt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	qn = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[1])))
	Gv = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[201])))
	Gw = m.Env.PyDict_SetItem(m, Gu, Gv, bQ)
	a = m.M
	if !(0 <= Gw) {
		w = 1123
		x = bQ
		y = gv
		goto d
	}
	qo = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < qo {
		goto ch
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qp
	if qp != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ch:
	Gx = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[41])))
	cm = Fn4696(m, Gy)
	a = m.M
	if cm == 0 {
		e = 1
		d = b
		f = 1128
		goto a
	}
	qq = 0
	qr = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[1])))
	GA = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[203])))
	GB = m.Env.PyDict_SetItem(m, Gz, GA, cm)
	a = m.M
	if !(qq <= GB) {
		w = 1128
		x = cm
		y = qq
		goto d
	}
	qs = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < qs {
		goto ci
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = qt
	if qt != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ci:
	GC = m.G1
	GD = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[189])))
	cn = Fn4696(m, GD)
	a = m.M
	if cn == 0 {
		e = 1
		d = b
		f = 1129
		goto a
	}
	qu = 0
	qv = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[1])))
	GF = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[204])))
	GG = m.Env.PyDict_SetItem(m, GE, GF, cn)
	a = m.M
	if !(qu <= GG) {
		w = 1129
		x = cn
		y = qu
		goto d
	}
	qw = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < qw {
		goto cj
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = qx
	if qx != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cj:
	GH = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[191])))
	co = Fn4696(m, GI)
	a = m.M
	if co == 0 {
		e = 1
		d = b
		f = 1130
		goto a
	}
	qy = 0
	qz = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[1])))
	GK = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[205])))
	GL = m.Env.PyDict_SetItem(m, GJ, GK, co)
	a = m.M
	if !(qy <= GL) {
		w = 1130
		x = co
		y = qy
		goto d
	}
	qA = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < qA {
		goto ck
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = qB
	if qB != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
ck:
	GM = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[199])))
	cp = Fn4696(m, GN)
	a = m.M
	if cp == 0 {
		e = 1
		d = b
		f = 1131
		goto a
	}
	qC = 0
	qD = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[1])))
	GP = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[206])))
	GQ = m.Env.PyDict_SetItem(m, GO, GP, cp)
	a = m.M
	if !(qC <= GQ) {
		w = 1131
		x = cp
		y = qC
		goto d
	}
	qE = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < qE {
		goto cl
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = qF
	if qF != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cl:
	GR = m.G1
	GS = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[201])))
	cq = Fn4696(m, GS)
	a = m.M
	if cq == 0 {
		e = 1
		d = b
		f = 1132
		goto a
	}
	qG = 0
	qH = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[1])))
	GU = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[207])))
	GV = m.Env.PyDict_SetItem(m, GT, GU, cq)
	a = m.M
	if !(qG <= GV) {
		w = 1132
		x = cq
		y = qG
		goto d
	}
	qI = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < qI {
		goto cm
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = qJ
	if qJ != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cm:
	GW = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[193])))
	cr = Fn4696(m, GX)
	a = m.M
	if cr == 0 {
		e = 1
		d = b
		f = 1133
		goto a
	}
	qK = 0
	qL = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[1])))
	GZ = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[208])))
	G4 = m.Env.PyDict_SetItem(m, GY, GZ, cr)
	a = m.M
	if !(qK <= G4) {
		w = 1133
		x = cr
		y = qK
		goto d
	}
	qM = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < qM {
		goto cn
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = qN
	if qN != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
cn:
	Ha = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[195])))
	cs = Fn4696(m, Hb)
	a = m.M
	if cs == 0 {
		e = 1
		d = b
		f = 1134
		goto a
	}
	qO = 0
	qP = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[1])))
	Hd = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[209])))
	He = m.Env.PyDict_SetItem(m, Hc, Hd, cs)
	a = m.M
	if !(qO <= He) {
		w = 1134
		x = cs
		y = qO
		goto d
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < qQ {
		goto co
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = qR
	if qR != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
co:
	Hf = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(Hf)+uint32(_consts[197])))
	ct = Fn4696(m, Hg)
	a = m.M
	if ct == 0 {
		e = 1
		d = b
		f = 1135
		goto a
	}
	qS = 0
	qT = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[1])))
	Hi = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[210])))
	Hj = m.Env.PyDict_SetItem(m, Hh, Hi, ct)
	a = m.M
	if !(qS <= Hj) {
		w = 1135
		x = ct
		y = qS
		goto d
	}
	qU = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < qU {
		goto cp
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = qV
	if qV != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cp:
	Hk = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[45])))
	cu = Fn4696(m, Hl)
	a = m.M
	if cu == 0 {
		e = 1
		d = b
		f = 1136
		goto a
	}
	qW = 0
	qX = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[1])))
	Hn = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[211])))
	Ho = m.Env.PyDict_SetItem(m, Hm, Hn, cu)
	a = m.M
	if !(qW <= Ho) {
		w = 1136
		x = cu
		y = qW
		goto d
	}
	qY = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < qY {
		goto cq
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = qZ
	if qZ != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cq:
	cv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4705(m, cv, b+52, b+56, b+60)
	a = m.M
	U = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Hp
	Hq = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Hq
	Hr = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Hr
	Hs = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Hs
	Ht = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ht
	Hu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Hu
	Hv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Hv
	Hw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Hw
	Hx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Hx
	d7 = 0
	Hy = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[113])))
	cw = Fn4694(m, Hy, b+64, 9, d7, d7)
	a = m.M
	if cw == d7 {
		gy = d7
		goto E
	}
	an = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Hz
	HA = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = HA
	HB = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = HB
	HC = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = HC
	HD = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = HD
	HE = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = HE
	HF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = HF
	HG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = HG
	HH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = HH
	gw = 0
fE:
	q0 = *(*int32)(unsafe.Add(a, uint32(b+64+gw)))
	bR = Fn4695(m, cw, q0)
	a = m.M
	if bR == 0 {
		gy = bR
		goto E
	}
	HI = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[1])))
	HK = m.Env.PyDict_SetItem(m, HJ, q0, bR)
	a = m.M
	if HK < 0 {
		gy = bR
		goto E
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < q1 {
		goto cr
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = q2
	if q2 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cr:
	q3 = gw + 4
	if q3 != 36 {
		gw = q3
		goto fE
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < q4 {
		goto cs
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = q5
	if q5 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cs:
	q6 = 1146
	HL = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[41])))
	cx = Fn4696(m, HM)
	a = m.M
	if cx == 0 {
		ao = q6
		goto h
	}
	q7 = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[1])))
	HO = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[212])))
	HP = m.Env.PyDict_SetItem(m, HN, HO, cx)
	a = m.M
	if HP < 0 {
		K = q6
		L = cx
		goto f
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < q8 {
		goto ct
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = q9
	if q9 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ct:
	ra = 1147
	HQ = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(HQ)+uint32(_consts[189])))
	cy = Fn4696(m, HR)
	a = m.M
	if cy == 0 {
		ao = ra
		goto h
	}
	rb = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[1])))
	HT = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[213])))
	HU = m.Env.PyDict_SetItem(m, HS, HT, cy)
	a = m.M
	if HU < 0 {
		K = ra
		L = cy
		goto f
	}
	rc = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < rc {
		goto cu
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = rd
	if rd != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cu:
	re = 1148
	HV = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[191])))
	cz = Fn4696(m, HW)
	a = m.M
	if cz == 0 {
		ao = re
		goto h
	}
	rf = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[1])))
	HY = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[214])))
	HZ = m.Env.PyDict_SetItem(m, HX, HY, cz)
	a = m.M
	if HZ < 0 {
		K = re
		L = cz
		goto f
	}
	rg = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < rg {
		goto cv
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = rh
	if rh != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cv:
	ri = 1149
	H0 = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[199])))
	cA = Fn4696(m, H1)
	a = m.M
	if cA == 0 {
		ao = ri
		goto h
	}
	rj = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[1])))
	H3 = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[215])))
	H4 = m.Env.PyDict_SetItem(m, H2, H3, cA)
	a = m.M
	if H4 < 0 {
		K = ri
		L = cA
		goto f
	}
	rk = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < rk {
		goto cw
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = rl
	if rl != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cw:
	rm = 1150
	H5 = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[201])))
	cB = Fn4696(m, H6)
	a = m.M
	if cB == 0 {
		ao = rm
		goto h
	}
	rn = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[1])))
	H8 = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[216])))
	H9 = m.Env.PyDict_SetItem(m, H7, H8, cB)
	a = m.M
	if H9 < 0 {
		K = rm
		L = cB
		goto f
	}
	ro = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ro {
		goto cx
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = rp
	if rp != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cx:
	rq = 1151
	Ia = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[193])))
	cC = Fn4696(m, Ib)
	a = m.M
	if cC == 0 {
		ao = rq
		goto h
	}
	rr = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[1])))
	Id = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[217])))
	Ie = m.Env.PyDict_SetItem(m, Ic, Id, cC)
	a = m.M
	if Ie < 0 {
		K = rq
		L = cC
		goto f
	}
	rs = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < rs {
		goto cy
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = rt
	if rt != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cy:
	ru = 1152
	If = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[195])))
	cD = Fn4696(m, Ig)
	a = m.M
	if cD == 0 {
		ao = ru
		goto h
	}
	rv = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[1])))
	Ii = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[218])))
	Ij = m.Env.PyDict_SetItem(m, Ih, Ii, cD)
	a = m.M
	if Ij < 0 {
		K = ru
		L = cD
		goto f
	}
	rw = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < rw {
		goto cz
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = rx
	if rx != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cz:
	ry = 1153
	Ik = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[197])))
	cE = Fn4696(m, Il)
	a = m.M
	if cE == 0 {
		ao = ry
		goto h
	}
	rz = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[1])))
	In = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[219])))
	Io = m.Env.PyDict_SetItem(m, Im, In, cE)
	a = m.M
	if Io < 0 {
		K = ry
		L = cE
		goto f
	}
	rA = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < rA {
		goto cA
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = rB
	if rB != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cA:
	rC = 1154
	Ip = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[45])))
	cF = Fn4696(m, Iq)
	a = m.M
	if cF == 0 {
		ao = rC
		goto h
	}
	rD = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[1])))
	Is = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[220])))
	It = m.Env.PyDict_SetItem(m, Ir, Is, cF)
	a = m.M
	if It < 0 {
		K = rC
		L = cF
		goto f
	}
	rE = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < rE {
		goto cB
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = rF
	if rF != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cB:
	Iu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4672(m, Iu)
	a = m.M
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gx
	Iv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4672(m, Iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gx
	Iw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4672(m, Iw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gx
fF:
	cG = m.Env.PyDict_New(m)
	a = m.M
	if cG == 0 {
		goto e
	}
	rJ = 0
	rK = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[1])))
	IE = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[221])))
	IF = m.Env.PyDict_SetItem(m, ID, IE, cG)
	a = m.M
	if rJ <= IF {
		goto fG
	}
	w = 1
	x = cG
	y = rJ
	goto d
f:
	IG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	IH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	II = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4707(m, cv, IG, IH, II)
	a = m.M
	eS = 0
	eT = K
	eU = L
	eV = eS
	eW = eS
	eX = eS
	eY = eS
	goto P
h:
	K = ao
	L = 0
	goto f
E:
	Fn4672(m, cw)
	a = m.M
	Fn4672(m, gy)
	a = m.M
	Ix = m.G3
	Iy = *(*int32)(unsafe.Add(a, uint32(Ix)))
	Iz = Fn4706(m, cv, Iy)
	a = m.M
	if Iz == 0 {
		K = 1139
		L = d7
		goto f
	}
	eR = *(*int32)(unsafe.Add(a, uint32(cv)+88))
	rG = 0
	*(*int32)(unsafe.Add(a, uint32(cv)+88)) = rG
	if eR == rG {
		goto F
	}
	rH = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < rH {
		goto F
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = rI
	if rI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
F:
	IA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	IB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	IC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4707(m, cv, IA, IB, IC)
	a = m.M
	goto fF
fG:
	rL = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < rL {
		ap = b
		goto i
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = rM
	if rM != 0 {
		ap = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	ap = b
	goto i
cF:
	IQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if IQ != 0 {
		ap = d
		goto i
	}
	IR = m.G1
	IS = m.G3
	IT = *(*int32)(unsafe.Add(a, uint32(IS)))
	m.Env.PyErr_SetString(m, IT, IR+21689)
	a = m.M
	ap = d
	goto i
cH:
	sq = 0
	goto cI
}
func Fn7204(m *base.Module, l0 int32) int32 {
	a := m.M
	var j9, i, ka, dx, kb, kc, kd, dy, dz, bO, cC, dA, dB, dC, dD, dE int32
	var dF, cD, ke, kf, kg, kh, cE, dG, cF, dH, ki, dI, cG, kj, dJ, kk int32
	var dK, dL, dM, dN, dO, dP, dQ, cH, L, ba, dR, dS, cI, kl, km, aZ int32
	var bP, aK, kn, ko, dT, dU, kp, dV, dW, cJ, bb, kq, kr, cK, bQ, cL int32
	var cM, bR, bS, cN, cO, bT, cP, ks, kt, dX, dY, bU, ku, bV, dZ, d0 int32
	var kv, d1, d2, cQ, bW, d3, kw, d4, d5, cR, cS, d6, d7, d8, d9, ea int32
	var cT, eb, ec, kx, ky, kz, ed, kA, ee, kB, kC, ef, bc, eg, eh, ei int32
	var ej, kD, kE, ek, kF, kG, kH, kI, cU, kJ, kK, kL, kM, cV, kN, kO int32
	var el, kP, kQ, kR, kS, kT, kU, aL, kV, kW, kX, em, a0, en, eo, kY int32
	var kZ, k0, ep, eq, bX, k1, k2, a1, er, k3, k4, k5, es, et, eu, k6 int32
	var k7, aM, ev, k8, ew, a2, cW, cX, cY, cZ, c0, k9, la, lb, ex, ey int32
	var ez, eA, eB, lc, ld, n, eC, bY, N, eD, eE, eF, eG, X, eH, eI int32
	var eJ, le, ah, eK, lf, lg, eL, eM, lh, li, aN, lj, eN, eO, lk, ll int32
	var lm, eP, eQ, eR, eS, eT, eU, eV, eW, ln, lo, a3, eX, eY, lp, lq int32
	var lr, eZ, e0, bZ, ls, lt, lu, lv, a4, e1, e2, lw, lx, ly, e3, e4 int32
	var b0, e5, lz, lA, aO, lB, c1, e6, lC, lD, lE, e7, e8, lF, lG, ap int32
	var lH, e9, lI, fa, lJ, lK, s, fb, fc, b1, bd, lL, lM, aq, lN, fd int32
	var lO, fe, lP, lQ, O, ff, fg, lR, lS, ar, lT, fh, lU, fi, lV, lW int32
	var R, fj, fk, c2, lX, lY, as, fl, lZ, fm, l1, fn, l2, l3, p, fo int32
	var fp, l4, l5, at, l6, fq, l7, fr, l8, l9, t, b2, b3, fs, ft, ma int32
	var mb, au, mc, fu, md, fv, me, mf, E, fw, fx, fy, mg, mh, av, mi int32
	var fz, mj, fA, mk, ml, P, fB, fC, c3, fD, d, mm, fE, fF, fG, mn int32
	var mo, fH, mp, mq, fI, mr, ms, fJ, mt, mu, fK, mv, mw, fL, mx, my int32
	var fM, mz, mA, fN, mB, mC, fO, mD, mE, fP, mF, mG, fQ, mH, mI, fR int32
	var mJ, mK, fS, mL, mM, mN, fT, mO, fU, fV, fW, mP, fX, fY, fZ, f0 int32
	var mQ, f1, f2, f3, mR, f4, f5, f6, mS, f7, f8, f9, mT, ga, gb, gc int32
	var mU, mV, mW, mX, mY, gd, ge, gf, mZ, c4, b4, gg, aw, gh, m0, m1 int32
	var m2, gi, gj, k, be, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, gk int32
	var gl, gm, nd, c5, b5, gn, ax, gp, gq, ne, nf, ng, gr, gs, bf, nh int32
	var ni, nj, nk, ay, nl, nm, c6, gt, b6, gu, nn, no, np, gv, gw, nq int32
	var nr, az, ns, gx, nt, gy, nu, nv, j, gz, gA, nw, nx, aA, ny, gB int32
	var nz, gC, nA, nB, l, gD, gE, nC, nD, aB, nE, gF, nF, gG, nG, nH int32
	var o, gH, gI, nI, nJ, aC, nK, gJ, nL, gK, nM, nN, q, gL, gM, nO int32
	var nP, aD, nQ, gN, nR, gO, nS, nT, u, gP, gQ, b7, b8, nU, nV, aE int32
	var gR, nW, gS, nX, gT, nY, nZ, F, gU, gV, n0, n1, aF, n2, gW, n3 int32
	var gX, n4, n5, Q, gY, gZ, bg, g0, e, n6, g1, g2, g3, n7, g4, g5 int32
	var g6, n8, g7, g8, g9, n9, oa, ha, ob, oc, hb, od, oe, hc, of, og int32
	var hd, oh, oi, he, oj, ok, hf, ol, hg, hh, hi, om, on, hj, oo, op int32
	var hk, oq, hl, hm, hn, ho, or, hp, hq, hr, os, hs, ht, hu, ot, ou int32
	var ov, ow, ox, hv, hw, hx, oy, c7, b9, hy, aG, hz, hA, oz, oA, oB int32
	var hB, hC, aH, hD, hE, hF, oC, oD, oE, hG, hH, oF, oG, oH, hI, hJ int32
	var bh, oI, oJ, oK, oL, S, oM, ca, oN, oO, hK, c8, oP, oQ, hL, oR int32
	var oS, c9, hM, oT, oU, oV, hN, hO, oW, oX, aP, hP, oY, oZ, a5, hQ int32
	var o0, o1, hR, hS, hT, hU, bi, o2, o3, o4, o5, T, o6, cb, o7, o8 int32
	var hV, da, o9, pa, hW, pb, pc, db, hX, pd, pe, pf, hY, hZ, pg, ph int32
	var aQ, h0, pi, pj, a6, h1, pk, pl, h2, h3, h4, h5, bj, pm, pn, po int32
	var pp, U, pq, cc, pr, ps, h6, dc, pt, pu, h7, pv, pw, dd, h8, px int32
	var py, pz, h9, ia, pA, pB, aR, ib, pC, pD, a7, ic, pE, pF, id, ie int32
	var ig, ih, bk, pG, pH, pI, pJ, V, pK, cd, pL, pM, ii, de, pN, pO int32
	var ij, pP, pQ, df, ik, pR, pS, pT, il, im, pU, pV, aS, in, pW, pX int32
	var a8, io, pY, pZ, ip, iq, ir, is, bl, p0, p1, p2, p3, aT, p4, bm int32
	var it, p5, p6, p7, iu, iv, iw, p8, p9, ai, dg, qa, qb, aI, qc, qd int32
	var aJ, qe, ix, qf, iy, qg, qh, aU, iz, iA, iB, qi, iC, iD, iE, iF int32
	var iG, iH, iI, iJ, dh, qj, iK, qk, ql, iL, bn, qm, qn, qo, qp, aV int32
	var qq, iM, iN, qr, qs, qt, iO, iP, bo, qu, qv, qw, qx, W, qy, ce int32
	var qz, qA, iQ, iR, qB, qC, iS, qD, qE, iT, iU, qF, qG, qH, iV, iW int32
	var iX, iY, di, qI, iZ, qJ, qK, i0, i1, i2, i3, dj, qL, i4, qM, qN int32
	var i5, bp, qO, qP, qQ, qR, aW, qS, i6, i7, qT, qU, qV, i8, i9, a9 int32
	var ja, jb, qW, qX, qY, jc, jd, f, g, h, je, cf, dk, aX, jf, jg int32
	var jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, dl, dm, dn, do int32
	var v, dp, dq, dr, jt, ju, jv, jw, jx, jy, jz, jA, G, H, I, J int32
	var K, ds, bq, br, bs, cg, aj, ak, al, am, an, ao, jB, jC, jD, jE int32
	var jF, jG, jH, jI, r, w, x, y, z, A, B, C, D, jJ, jK, ch int32
	var ci, cj, ck, cl, cm, cn, co, jL, jM, bt, bu, bv, bw, bx, by, bz int32
	var Y, Z, aa, ab, ac, ad, ae, jN, jO, bA, bB, bC, aY, bD, bE, jP int32
	var jQ, cp, cq, cr, cs, ct, jR, jS, bF, bG, bH, bI, cu, cv, cw, cx int32
	var jT, jU, bJ, bK, bL, cy, cz, cA, jV, jW, bM, bN, af, ag, jX, jY int32
	var jZ, qZ, q0, q1, dt, du, j0, j1, j2, j3, b, c, q2, j4, q3, q4 int32
	var dv, j5, cB, q5, j6, j7, q6, q7, q8, q9, ra, rb, j8, dw int32
	_, _, _, _, _, _, _, _, _, _, _, _ = ki, lj, lB, nl, oM, o6, pq, pK, p4, qq, qy, qS
	j9 = m.G0
	i = j9 - 256
	m.G0 = i
	ka = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[222])))
	if dx == 0 {
		goto a4
	}
	if dx != l0 {
		goto a5
	}
	dw = 0
x:
	m.G0 = i + 256
	return dw
a4:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dy {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dy + 1
a6:
	dz = m.G1
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[222]))) = l0
	bO = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[223]))) = bO
	cC = 0
	if bO != 0 {
		goto a7
	}
	b = cC
	c = 1
a:
	q2 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[222])))
	if j4 == 0 {
		goto a8
	}
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[223])))
	if b^1|base.B2i32(q4 == 0) != 0 {
		cB = j4
		goto a9
	}
	dv = m.G1
	Fn7225(m, dv+731, c, dv+772)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[222])))
	if j5 == 0 {
		goto g
	}
	cB = j5
a9:
	q5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[222]))) = 0
	j6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < j6 {
		goto g
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = j7
	if j7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
g:
	ra = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[222])))
	if rb != 0 {
		goto ba
	}
	j8 = -1
bb:
	dw = j8
	goto x
a5:
	kb = m.G1
	kc = m.G6
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	m.Env.PyErr_SetString(m, kd, kb+93066)
	a = m.M
	dw = -1
	goto x
a7:
	dA = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dA {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dA + 1
bc:
	dB = m.G1
	dC = m.Env.PyImport_AddModuleRef(m, dB+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[224]))) = dC
	if dC == 0 {
		b = cC
		c = 1
		goto a
	}
	dD = m.G1
	dE = m.Env.PyImport_AddModuleRef(m, dD+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[225]))) = dE
	if dE == 0 {
		b = cC
		c = 1
		goto a
	}
	dF = 0
	cD = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[222])))
	kf = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[224])))
	kg = m.Env.PyObject_SetAttrString(m, ke, cD+83040, kf)
	a = m.M
	if !(dF <= kg) {
		b = dF
		c = 1
		goto a
	}
	kh = m.G7
	cE = *(*int32)(unsafe.Add(a, uint32(kh)))
	if cE&-65536 == 51314688 {
		goto bd
	}
	dG = 16
	*(*int32)(unsafe.Add(a, uint32(i+32))) = int32(uint32(cE) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+36))) = int32(uint32(cE)>>(uint(dG)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 64424509443
	cF = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = cF + 736
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = cF + 50801
	dH = i + 48
	ki = m.Env.PyOS_snprintf(m, dH, int32(200), cF+74492, i+dG)
	a = m.M
	dI = 1
	cG = 0
	kj = m.Env.PyErr_WarnEx(m, cG, dH, dI)
	a = m.M
	if kj < cG {
		b = cG
		c = dI
		goto a
	}
bd:
	dJ = 0
	kk = m.G1
	dK = m.Env.PyTuple_New(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[226]))) = dK
	if dK == 0 {
		b = dJ
		c = 1
		goto a
	}
	dL = 0
	dM = m.G1
	dN = m.Env.PyBytes_FromStringAndSize(m, dM+98896, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[227]))) = dN
	if dN == 0 {
		b = dL
		c = 1
		goto a
	}
	dO = 0
	dP = m.G1
	dQ = m.Env.PyUnicode_FromStringAndSize(m, dP+98896, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[228]))) = dQ
	if dQ == 0 {
		b = dO
		c = 1
		goto a
	}
	cH = 0
	L = m.Env.PyBytes_FromStringAndSize(m, cH, int32(2211))
	a = m.M
	if L == cH {
		b = cH
		c = 1
		goto a
	}
	ba = L + 16
	dR = 0
	dS = dR
	cI = dR
be:
	kl = m.G1
	km = int32(*(*uint8)(unsafe.Add(a, uint32(kl+460304+cI))))
	aZ = dS
	bP = km | 65280
	aK = cI + 1
bf:
	if bP&1 == 0 {
		goto bg
	}
	kn = m.G1
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(kn+460304+aK))))
	*(*uint8)(unsafe.Add(a, uint32(ba+aZ))) = uint8(ko)
	dT = 1
	bR = aZ + dT
	bS = aK + dT
bh:
	if 2211 <= uint32(bR) {
		goto bi
	}
	if bP&512 == 0 {
		dS = bR
		cI = bS
		goto be
	}
	aZ = bR
	bP = int32(uint32(bP) >> 1)
	aK = bS
	goto bf
bi:
	if bS != 1686 {
		goto bj
	}
	cN = 0
	cO = cN
	bT = cN
	cP = cN
bk:
	ks = m.G1
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(ks+459856+bT))))
	dX = kt & 63
	dY = 0
	bU = m.Env.PyUnicode_DecodeUTF8(m, ba+cO, dX, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = bU
	if bU == dY {
		bV = bU
		goto y
	}
	if uint32(cP) < 11 {
		bV = bU
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, i+48)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(i)+48))
	bV = ku
y:
	if bV != 0 {
		goto bl
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dZ {
		goto z
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d0
	if d0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
z:
	b = 0
	c = 1
	goto a
bg:
	dU = aK + 2
	kp = m.G1
	dV = kp + 460304 + aK
	dW = int32(*(*int8)(unsafe.Add(a, uint32(dV))))
	cJ = dW & 255
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(dV+1))))
	if dW <= -1 {
		goto bm
	}
	cK = dU
	bQ = bb
	cL = cJ
A:
	cM = bQ + 3
	if cM == 0 {
		goto bn
	}
	base.MemoryCopy(m, ba+aZ, ba+(aZ-(cL+bQ))+-3, cM)
bn:
	bR = cM + aZ
	bS = cK
	goto bh
bm:
	if !(base.I32_extend8_s(bb) < 0) {
		cK = dU
		bQ = bb & 31
		cL = bb<<2&384 + cJ
		goto A
	}
	kq = m.G1
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(kq+460304+aK+2))))
	cK = aK + 3
	bQ = kr
	cL = bb<<7&16256 + cJ
	goto A
B:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	b = j2
	c = j3
	goto a
bj:
	qZ = m.G1
	q0 = m.G6
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	m.Env.PyErr_SetString(m, q1, qZ+73750)
	a = m.M
	dt = 0
	du = 1
	j0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < j0 {
		b = dt
		c = du
		goto a
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = j1
	if j1 != 0 {
		b = dt
		c = du
		goto a
	}
	j2 = dt
	j3 = du
	goto B
bo:
	cQ = d1
	bW = -40
bp:
	d3 = m.G1
	kw = int32(*(*uint16)(unsafe.Add(a, uint32(d3+460256+bW+40))))
	d4 = kw & 511
	d5 = m.Env.PyBytes_FromStringAndSize(m, ba+cQ, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3+829652+bW+580))) = d5
	if d5 != 0 {
		goto bq
	}
	cR = 0
	cS = 1
	d6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d6 {
		b = cR
		c = cS
		goto a
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d7
	if d7 == 0 {
		j2 = cR
		j3 = cS
		goto B
	}
	b = cR
	c = cS
	goto a
bl:
	kv = m.G1
	*(*int32)(unsafe.Add(a, uint32(kv+829652+bT+140))) = bV
	d1 = cO + dX
	d2 = cP + 1
	if d2 != 100 {
		cO = d1
		bT = bT + 4
		cP = d2
		goto bk
	}
	goto bo
br:
	d9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d9 {
		goto C
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ea
	if ea != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	cT = 140
bs:
	eb = 0
	ec = 1
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx+829652+cT)))
	kz = m.Env.PyObject_Hash(m, ky)
	a = m.M
	if kz == -1 {
		b = eb
		c = ec
		goto a
	}
	ed = cT + 4
	if ed != 580 {
		cT = ed
		goto bs
	}
	kA = m.G1
	ee = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[229]))) = ee
	if ee == 0 {
		b = eb
		c = ec
		goto a
	}
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB != 0 {
		goto f
	}
	kC = m.G8
	*(*int32)(unsafe.Add(a, uint32(i))) = kC
	ef = 1
	bc = m.Env.PyTuple_Pack(m, ef, i)
	a = m.M
	if bc == 0 {
		goto bt
	}
	eg = m.G1
	eh = Fn7205(m, 0, eg+728160, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[230]))) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ei {
		ek = eh
		goto bu
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ej
	if ej != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bv:
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[230])))
	ek = kE
bu:
	if ek != 0 {
		goto D
	}
bt:
	kF = m.Env.PyErr_Occurred(m)
	a = m.M
	if kF == 0 {
		goto D
	}
	b = 1
	c = ef
	goto a
bq:
	d8 = bW + 4
	if d8 != 0 {
		cQ = cQ + d4
		bW = d8
		goto bp
	}
	goto br
f:
	jZ = 1
	b = jZ
	c = jZ
	goto a
D:
	kG = m.Env.PyErr_Occurred(m)
	a = m.M
	if kG != 0 {
		goto f
	}
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[231])))
	if kI == 0 {
		goto bw
	}
	cU = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[222])))
	kK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[232])))
	kL = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[233])))
	kM = m.Env.PyObject_SetAttr(m, kJ, kK, kL)
	a = m.M
	if kM < 0 {
		goto f
	}
bw:
	cV = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cV == 0 {
		goto f
	}
	kN = m.G1
	kO = m.Env.PyDict_GetItemString(m, cV, kN+736)
	a = m.M
	if kO != 0 {
		goto bx
	}
	el = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[222])))
	kQ = m.Env.PyDict_SetItemString(m, cV, el+736, kP)
	a = m.M
	if kQ < 0 {
		goto f
	}
bx:
	kR = Fn7206(m)
	a = m.M
	if kR < 0 {
		goto f
	}
	kS = Fn7207(m)
	a = m.M
	if kS < 0 {
		goto f
	}
	kT = Fn7208(m)
	a = m.M
	if kT < 0 {
		goto f
	}
	kU = Fn7209(m)
	a = m.M
	if kU < 0 {
		goto f
	}
	aL = 1
	kV = Fn7210(m)
	a = m.M
	if !(0 <= kV) {
		b = aL
		c = 1
		goto a
	}
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[234])))
	em = 0
	a0 = Fn7211(m, kX, em, em)
	a = m.M
	if a0 == 0 {
		b = aL
		c = 52
		goto a
	}
	en = 0
	eo = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[223])))
	kZ = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[234])))
	k0 = m.Env.PyDict_SetItem(m, kY, kZ, a0)
	a = m.M
	if en <= k0 {
		goto by
	}
	cW = a0
	cX = 52
	cY = en
E:
	cZ = 0
	aj = cW
	ak = cX
	al = cY
	am = cZ
	an = cZ
	ao = cZ
h:
	jB = aj
	jC = ak
	jD = 0
	jE = al
	jF = am
	jG = an
	jH = ao
bz:
	jI = 0
	r = jB
	w = jC
	x = jD
	y = jE
	z = jI
	A = jF
	B = jG
	C = jH
	D = jI
d:
	jJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jJ {
		goto F
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jK
	if jK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	if y == 0 {
		bt = w
		bu = x
		bv = z
		bw = A
		bx = B
		by = C
		bz = D
		goto m
	}
	ch = w
	ci = x
	cj = y
	ck = z
	cl = A
	cm = B
	cn = C
	co = D
bA:
	jL = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jL {
		bt = ch
		bu = ci
		bv = ck
		bw = cl
		bx = cm
		by = cn
		bz = co
		goto m
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jM
	if jM != 0 {
		bt = ch
		bu = ci
		bv = ck
		bw = cl
		bx = cm
		by = cn
		bz = co
		goto m
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	bt = ch
	bu = ci
	bv = ck
	bw = cl
	bx = cm
	by = cn
	bz = co
m:
	if bw == 0 {
		bA = bt
		bB = bu
		bC = bv
		aY = bx
		bD = by
		bE = bz
		goto n
	}
	Y = bt
	Z = bu
	aa = bv
	ab = bw
	ac = bx
	ad = by
	ae = bz
i:
	jN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jN {
		bA = Y
		bB = Z
		bC = aa
		aY = ac
		bD = ad
		bE = ae
		goto n
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jO
	if jO != 0 {
		bA = Y
		bB = Z
		bC = aa
		aY = ac
		bD = ad
		bE = ae
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	bA = Y
	bB = Z
	bC = aa
	aY = ac
	bD = ad
	bE = ae
n:
	if aY == 0 {
		goto o
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jP {
		goto o
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jQ
	if jQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
o:
	if bD == 0 {
		bF = bA
		bG = bB
		bH = bC
		bI = bE
		goto p
	}
	cp = bA
	cq = bB
	cr = bC
	cs = bD
	ct = bE
bB:
	jR = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jR {
		bF = cp
		bG = cq
		bH = cr
		bI = ct
		goto p
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jS
	if jS != 0 {
		bF = cp
		bG = cq
		bH = cr
		bI = ct
		goto p
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	bF = cp
	bG = cq
	bH = cr
	bI = ct
p:
	if bG == 0 {
		bJ = bF
		bK = bH
		bL = bI
		goto q
	}
	cu = bF
	cv = bG
	cw = bH
	cx = bI
bC:
	jT = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jT {
		bJ = cu
		bK = cw
		bL = cx
		goto q
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jU
	if jU != 0 {
		bJ = cu
		bK = cw
		bL = cx
		goto q
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	bJ = cu
	bK = cw
	bL = cx
q:
	if bL == 0 {
		bM = bJ
		bN = bK
		goto r
	}
	cy = bJ
	cz = bK
	cA = bL
bD:
	jV = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jV {
		bM = cy
		bN = cz
		goto r
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = jW
	if jW != 0 {
		bM = cy
		bN = cz
		goto r
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	bM = cy
	bN = cz
r:
	if bN == 0 {
		b = aL
		c = bM
		goto a
	}
	af = bM
	ag = bN
j:
	jX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jX {
		b = aL
		c = af
		goto a
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jY
	if jY != 0 {
		b = aL
		c = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	b = aL
	c = af
	goto a
bE:
	c0 = 0
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[223])))
	lb = m.Env.PyDict_SetItem(m, la, ew, a2)
	a = m.M
	if c0 <= lb {
		goto bF
	}
	ex = 0
	aj = aM
	ak = ev
	al = a2
	am = ex
	an = c0
	ao = ex
	goto h
by:
	ep = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ep {
		goto G
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eq
	if eq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
G:
	bX = 0
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[235])))
	a1 = Fn7211(m, k2, bX, bX)
	a = m.M
	if a1 == 0 {
		b = aL
		c = 53
		goto a
	}
	er = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[223])))
	k4 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[235])))
	k5 = m.Env.PyDict_SetItem(m, k3, k4, a1)
	a = m.M
	if !(0 <= k5) {
		cW = a1
		cX = 53
		cY = bX
		goto E
	}
	es = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < es {
		goto H
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = et
	if et != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
H:
	eu = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[237])))
	aM = Fn7211(m, k7, i+48, 1)
	a = m.M
	if aM == 0 {
		b = 1
		c = 54
		goto a
	}
	ev = 54
	k8 = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[236])))
	a2 = Fn7212(m, aM, ew)
	a = m.M
	if a2 != 0 {
		goto bE
	}
	cW = aM
	cX = ev
	cY = bX
	goto E
bF:
	ey = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ey {
		goto I
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ez
	if ez != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
I:
	eA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eA {
		goto J
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eB
	if eB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
J:
	lc = m.G11
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ld
	n = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if n == 0 {
		b = 1
		c = 56
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eC {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = eC + 1
bG:
	bY = 56
	N = Fn7213(m, n)
	a = m.M
	if N == 0 {
		eD = 0
		aj = n
		ak = bY
		al = n
		am = eD
		an = c0
		ao = eD
		goto h
	}
	eE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eE {
		goto K
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eF
	if eF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	eG = 0
	X = Fn7214(m, N)
	a = m.M
	if X == 0 {
		eH = 0
		aj = n
		ak = bY
		al = eH
		am = N
		an = eH
		ao = eG
		goto h
	}
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[238])))
	le = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[239])))
	ah = Fn7215(m, X, N, eJ, eJ, le)
	a = m.M
	if ah == 0 {
		aj = n
		ak = bY
		al = X
		am = N
		an = 0
		ao = eG
		goto h
	}
	if N == n {
		goto bH
	}
	eK = 0
	lf = m.G1
	lg = m.Env.PyDict_SetItemString(m, ah, lf+83216, n)
	a = m.M
	if lg < eK {
		aj = n
		ak = bY
		al = X
		am = N
		an = ah
		ao = eK
		goto h
	}
bH:
	eL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eL {
		goto L
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eM
	if eM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[238])))
	aN = Fn7216(m, X, li, N, ah)
	a = m.M
	if aN != 0 {
		goto bI
	}
	G = 56
	H = X
	I = N
	J = ah
	K = 0
e:
	ds = 0
	ch = G
	ci = ds
	cj = H
	ck = ds
	cl = I
	cm = J
	cn = K
	co = ds
	goto bA
l:
	cg = 0
	Y = bq
	Z = cg
	aa = br
	ab = bs
	ac = cg
	ad = cg
	ae = cg
	goto i
bI:
	lj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	eN = 0
	eO = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[223])))
	ll = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[238])))
	lm = m.Env.PyDict_SetItem(m, lk, ll, aN)
	a = m.M
	if !(eN <= lm) {
		aj = aN
		ak = 56
		al = X
		am = N
		an = ah
		ao = eN
		goto h
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eP {
		goto M
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eQ
	if eQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
M:
	eR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eR {
		goto N
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eS
	if eS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
N:
	eT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eT {
		goto O
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eU
	if eU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	eV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eV {
		goto P
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eW
	if eW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[238])))
	a3 = Fn7217(m, lo)
	a = m.M
	if a3 == 0 {
		b = 1
		c = 58
		goto a
	}
	eX = 0
	eY = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[223])))
	lq = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[240])))
	lr = m.Env.PyDict_SetItem(m, lp, lq, a3)
	a = m.M
	if !(eX <= lr) {
		bq = 58
		br = eX
		bs = a3
		goto l
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eZ {
		goto Q
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e0
	if e0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
Q:
	bZ = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = lv
	a4 = Fn7218(m, i+48, 4)
	a = m.M
	if a4 == 0 {
		b = 1
		c = 60
		goto a
	}
	e1 = 0
	e2 = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[223])))
	lx = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[243])))
	ly = m.Env.PyDict_SetItem(m, lw, lx, a4)
	a = m.M
	if !(e1 <= ly) {
		bq = 60
		br = e1
		bs = a4
		goto l
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e3 {
		goto R
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = e4
	if e4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
R:
	b0 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[239])))
	lz = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[223])))
	lA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[244])))
	aO = Fn7219(m, b0+728000, e5, e5, lz, lA)
	a = m.M
	if aO == 0 {
		b = 1
		c = 62
		goto a
	}
	lB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	c1 = 0
	e6 = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[223])))
	lD = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[239])))
	lE = m.Env.PyDict_SetItem(m, lC, lD, aO)
	a = m.M
	if !(c1 <= lE) {
		bq = 62
		br = c1
		bs = aO
		goto l
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e7 {
		goto S
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e8
	if e8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
S:
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[234])))
	ap = Fn7217(m, lG)
	a = m.M
	if ap == 0 {
		b = 1
		c = 103
		goto a
	}
	lH = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[245])))
	lI = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(lI)+72))
	if fa == 0 {
		goto bJ
	}
	lJ = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, ap, e9)
	a = m.M
	s = lJ
bK:
	if s != 0 {
		goto bL
	}
	bq = 103
	br = c1
	bs = ap
	goto l
bJ:
	lK = m.Env.PyObject_GetAttr(m, ap, e9)
	a = m.M
	s = lK
	goto bK
bL:
	fb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fb {
		goto T
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fc
	if fc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
T:
	b1 = 105
	bd = 0
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[234])))
	aq = Fn7217(m, lM)
	a = m.M
	if aq == bd {
		jx = b1
		jy = s
		jz = bd
		goto U
	}
	lN = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[246])))
	lO = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(lO)+72))
	if fe == 0 {
		goto bM
	}
	lP = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, aq, fd)
	a = m.M
	O = lP
bN:
	if O == 0 {
		jt = b1
		ju = s
		jv = aq
		jw = bd
		goto V
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ff {
		goto W
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fg
	if fg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
W:
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[234])))
	ar = Fn7217(m, lS)
	a = m.M
	if ar != 0 {
		goto bO
	}
	G = b1
	H = s
	I = 0
	J = O
	K = bd
	goto e
U:
	jA = 0
	G = jx
	H = jy
	I = jA
	J = jA
	K = jz
	goto e
bM:
	lQ = m.Env.PyObject_GetAttr(m, aq, fd)
	a = m.M
	O = lQ
	goto bN
V:
	G = jt
	H = ju
	I = jv
	J = 0
	K = jw
	goto e
bO:
	lT = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[247])))
	lU = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(lU)+72))
	if fi == 0 {
		goto bP
	}
	lV = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, ar, fh)
	a = m.M
	R = lV
bQ:
	if R == 0 {
		G = b1
		H = s
		I = ar
		J = O
		K = bd
		goto e
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fj {
		goto X
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fk
	if fk != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
X:
	c2 = 0
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[234])))
	as = Fn7217(m, lY)
	a = m.M
	if as != 0 {
		goto bR
	}
	fl = 0
	b2 = fl
	b3 = fl
s:
	dp = 0
	dq = b2
	dr = b3
Y:
	r = R
	w = 106
	x = dp
	y = s
	z = c2
	A = dq
	B = O
	C = dr
	D = 0
	goto d
bP:
	lW = m.Env.PyObject_GetAttr(m, ar, fh)
	a = m.M
	R = lW
	goto bQ
bS:
	fs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fs {
		goto Z
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ft
	if ft != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Z:
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[234])))
	au = Fn7217(m, mb)
	a = m.M
	if au != 0 {
		goto bT
	}
	dp = t
	dq = 0
	dr = p
	goto Y
bR:
	lZ = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[248])))
	l1 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if fn == 0 {
		goto bU
	}
	l2 = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, as, fm)
	a = m.M
	p = l2
bV:
	if p != 0 {
		goto bW
	}
	b2 = as
	b3 = 0
	goto s
bU:
	l3 = m.Env.PyObject_GetAttr(m, as, fm)
	a = m.M
	p = l3
	goto bV
bW:
	fo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fo {
		goto aa
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fp
	if fp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aa:
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[234])))
	at = Fn7217(m, l5)
	a = m.M
	if at == 0 {
		b2 = 0
		b3 = p
		goto s
	}
	l6 = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[249])))
	l7 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if fr == 0 {
		goto bX
	}
	l8 = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, at, fq)
	a = m.M
	t = l8
bY:
	if t != 0 {
		goto bS
	}
	b2 = at
	b3 = p
	goto s
bX:
	l9 = m.Env.PyObject_GetAttr(m, at, fq)
	a = m.M
	t = l9
	goto bY
bT:
	mc = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[250])))
	md = *(*int32)(unsafe.Add(a, uint32(au)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if fv == 0 {
		goto bZ
	}
	me = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, au, fu)
	a = m.M
	E = me
b0:
	if E == 0 {
		dp = t
		dq = au
		dr = p
		goto Y
	}
	fw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fw {
		goto ab
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fx
	if fx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ab:
	fy = 107
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[235])))
	av = Fn7217(m, mh)
	a = m.M
	if av != 0 {
		goto b1
	}
	r = R
	w = fy
	x = t
	y = s
	z = c2
	A = 0
	B = O
	C = p
	D = E
	goto d
bZ:
	mf = m.Env.PyObject_GetAttr(m, au, fu)
	a = m.M
	E = mf
	goto b0
b1:
	mi = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[251])))
	mj = *(*int32)(unsafe.Add(a, uint32(av)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(mj)+72))
	if fA == 0 {
		goto b2
	}
	mk = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, av, fz)
	a = m.M
	P = mk
b3:
	if P == 0 {
		r = R
		w = fy
		x = t
		y = s
		z = c2
		A = av
		B = O
		C = p
		D = E
		goto d
	}
	fB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fB {
		goto ac
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fC
	if fC != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ac:
	c3 = 103
	fD = 0
	d = m.Env.PySet_New(m, fD)
	a = m.M
	if d != 0 {
		goto b4
	}
	r = R
	w = c3
	x = t
	y = s
	z = P
	A = fD
	B = O
	C = p
	D = E
	goto d
b2:
	ml = m.Env.PyObject_GetAttr(m, av, fz)
	a = m.M
	P = ml
	goto b3
b4:
	mm = m.Env.PySet_Add(m, d, s)
	a = m.M
	if mm < 0 {
		v = s
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fE {
		goto ad
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fF
	if fF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	fG = 0
	mn = m.G36
	mo = m.Env.PySet_Add(m, d, mn)
	a = m.M
	if mo < fG {
		v = fG
		goto c
	}
	fH = 0
	mp = m.G35
	mq = m.Env.PySet_Add(m, d, mp)
	a = m.M
	if mq < fH {
		v = fH
		goto c
	}
	fI = 0
	mr = m.G59
	ms = m.Env.PySet_Add(m, d, mr)
	a = m.M
	if ms < fI {
		v = fI
		goto c
	}
	fJ = 0
	mt = m.G52
	mu = m.Env.PySet_Add(m, d, mt)
	a = m.M
	if mu < fJ {
		v = fJ
		goto c
	}
	fK = 0
	mv = m.G17
	mw = m.Env.PySet_Add(m, d, mv)
	a = m.M
	if mw < fK {
		v = fK
		goto c
	}
	fL = 0
	mx = m.G21
	my = m.Env.PySet_Add(m, d, mx)
	a = m.M
	if my < fL {
		v = fL
		goto c
	}
	fM = 0
	mz = m.G37
	mA = m.Env.PySet_Add(m, d, mz)
	a = m.M
	if mA < fM {
		v = fM
		goto c
	}
	fN = 0
	mB = m.G28
	mC = m.Env.PySet_Add(m, d, mB)
	a = m.M
	if mC < fN {
		v = fN
		goto c
	}
	fO = 0
	mD = m.G62
	mE = m.Env.PySet_Add(m, d, mD)
	a = m.M
	if mE < fO {
		v = fO
		goto c
	}
	fP = 0
	mF = m.G8
	mG = m.Env.PySet_Add(m, d, mF)
	a = m.M
	if mG < fP {
		v = fP
		goto c
	}
	fQ = 0
	mH = m.G53
	mI = m.Env.PySet_Add(m, d, mH)
	a = m.M
	if mI < fQ {
		v = fQ
		goto c
	}
	fR = 0
	mJ = m.G60
	mK = m.Env.PySet_Add(m, d, mJ)
	a = m.M
	if mK < fR {
		v = fR
		goto c
	}
	fS = 0
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[252])))
	mN = m.Env.PySet_Add(m, d, mM)
	a = m.M
	if mN < fS {
		v = fS
		goto c
	}
	fT = 0
	mO = m.Env.PySet_Add(m, d, O)
	a = m.M
	if mO < fT {
		v = fT
		goto c
	}
	fU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fU {
		goto ae
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fV
	if fV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	fW = 0
	mP = m.Env.PySet_Add(m, d, R)
	a = m.M
	if fW <= mP {
		goto b5
	}
	r = R
	w = c3
	x = t
	y = fW
	z = P
	A = d
	B = 0
	C = p
	D = E
	goto d
c:
	r = R
	w = c3
	x = t
	y = v
	z = P
	A = d
	B = O
	C = p
	D = E
	goto d
b5:
	fX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fX {
		goto af
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fY
	if fY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
af:
	fZ = 0
	f0 = 103
	mQ = m.Env.PySet_Add(m, d, p)
	a = m.M
	if !(fZ <= mQ) {
		Y = f0
		Z = t
		aa = P
		ab = d
		ac = fZ
		ad = p
		ae = E
		goto i
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f1 {
		goto ag
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f2
	if f2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	f3 = 0
	mR = m.Env.PySet_Add(m, d, t)
	a = m.M
	if f3 <= mR {
		goto b6
	}
	dl = t
	dm = P
	dn = f3
	do = E
ah:
	Y = f0
	Z = dl
	aa = dm
	ab = d
	ac = 0
	ad = dn
	ae = do
	goto i
b6:
	f4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f4 {
		goto ai
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f5
	if f5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ai:
	f6 = 0
	mS = m.Env.PySet_Add(m, d, E)
	a = m.M
	if !(f6 <= mS) {
		dl = f6
		dm = P
		dn = 0
		do = E
		goto ah
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f7 {
		goto aj
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f8
	if f8 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aj:
	f9 = 0
	mT = m.Env.PySet_Add(m, d, P)
	a = m.M
	if f9 <= mT {
		goto b7
	}
	jq = P
	jr = f9
b8:
	js = 0
	dl = js
	dm = jq
	dn = js
	do = jr
	goto ah
b7:
	ga = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ga {
		goto ak
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gb
	if gb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	gc = 0
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[253])))
	mW = m.Env.PySet_Add(m, d, mV)
	a = m.M
	if mW < gc {
		goto al
	}
	mX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mY = m.G62
	if mX != mY {
		goto b9
	}
	gd = *(*int32)(unsafe.Add(a, uint32(d)))
	if gd <= 1073741823 {
		goto ca
	}
	aw = d
t:
	gh = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[223])))
	m1 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[254])))
	m2 = m.Env.PyDict_SetItem(m, m0, m1, aw)
	a = m.M
	if 0 <= m2 {
		goto cb
	}
	af = 103
	ag = aw
	goto j
al:
	jq = 0
	jr = gc
	goto b8
am:
	if 1073741823 < c4 {
		aw = b4
		goto t
	}
	gg = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gg
	if gg != 0 {
		aw = b4
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aw = b4
	goto t
b9:
	gf = m.Env.PyFrozenSet_New(m, d)
	a = m.M
	if gf == 0 {
		goto al
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(d)))
	c4 = mZ
	b4 = gf
	goto am
ca:
	ge = gd + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ge
	c4 = ge
	b4 = d
	goto am
cb:
	gi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gi {
		goto an
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gj
	if gj != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
an:
	k = m.Env.PySet_New(m, int32(0))
	a = m.M
	if k == 0 {
		b = 1
		c = 108
		goto a
	}
	be = 108
	m3 = m.G20
	m4 = m.Env.PySet_Add(m, k, m3)
	a = m.M
	if m4 < 0 {
		af = be
		ag = k
		goto j
	}
	m5 = m.G9
	m6 = m.Env.PySet_Add(m, k, m5)
	a = m.M
	if m6 < 0 {
		af = be
		ag = k
		goto j
	}
	m7 = m.G56
	m8 = m.Env.PySet_Add(m, k, m7)
	a = m.M
	if m8 < 0 {
		af = be
		ag = k
		goto j
	}
	m9 = m.G38
	na = m.Env.PySet_Add(m, k, m9)
	a = m.M
	if na < 0 {
		af = be
		ag = k
		goto j
	}
	nb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nc = m.G62
	if nb != nc {
		goto cc
	}
	gk = *(*int32)(unsafe.Add(a, uint32(k)))
	if gk <= 1073741823 {
		goto cd
	}
	ax = k
u:
	gp = 0
	gq = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[223])))
	nf = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[255])))
	ng = m.Env.PyDict_SetItem(m, ne, nf, ax)
	a = m.M
	if gp <= ng {
		goto ce
	}
	bq = 108
	br = gp
	bs = ax
	goto l
ao:
	if 1073741823 < c5 {
		ax = b5
		goto u
	}
	gn = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gn
	if gn != 0 {
		ax = b5
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ax = b5
	goto u
cc:
	gm = m.Env.PyFrozenSet_New(m, k)
	a = m.M
	if gm == 0 {
		af = be
		ag = k
		goto j
	}
	nd = *(*int32)(unsafe.Add(a, uint32(k)))
	c5 = nd
	b5 = gm
	goto ao
cd:
	gl = gk + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = gl
	c5 = gl
	b5 = k
	goto ao
ce:
	gr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gr {
		goto ap
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gs
	if gs != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ap:
	bf = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[241])))
	ni = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[239])))
	nj = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[223])))
	nk = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[256])))
	ay = Fn7219(m, bf+728016, nh, ni, nj, nk)
	a = m.M
	if ay == 0 {
		b = 1
		c = 110
		goto a
	}
	nl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	nm = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(ay)+64)) = c6
	gt = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < gt {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = gt + 1
cf:
	b6 = 0
	gu = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[223])))
	no = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[241])))
	np = m.Env.PyDict_SetItem(m, nn, no, ay)
	a = m.M
	if b6 <= np {
		goto cg
	}
	jg = 110
	jh = ay
ch:
	ji = jg
	jj = 0
	jk = jh
ci:
	jl = ji
	jm = jj
	jn = jk
	jo = 0
cj:
	jp = 0
	Y = jl
	Z = jp
	aa = jm
	ab = jn
	ac = b6
	ad = jp
	ae = jo
	goto i
cg:
	gv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gv {
		goto aq
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gw
	if gw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aq:
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[234])))
	az = Fn7217(m, nr)
	a = m.M
	if az == 0 {
		b = 1
		c = 164
		goto a
	}
	ns = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[245])))
	nt = *(*int32)(unsafe.Add(a, uint32(az)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(nt)+72))
	if gy == 0 {
		goto ck
	}
	nu = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, az, gx)
	a = m.M
	j = nu
cl:
	if j != 0 {
		goto cm
	}
	jg = 164
	jh = az
	goto ch
ck:
	nv = m.Env.PyObject_GetAttr(m, az, gx)
	a = m.M
	j = nv
	goto cl
cm:
	gz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gz {
		goto ar
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gA
	if gA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ar:
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[234])))
	aA = Fn7217(m, nx)
	a = m.M
	if aA == 0 {
		af = 164
		ag = j
		goto j
	}
	ny = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[247])))
	nz = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(nz)+72))
	if gC == 0 {
		goto cn
	}
	nA = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, aA, gB)
	a = m.M
	l = nA
co:
	if l != 0 {
		goto cp
	}
	ji = 164
	jj = j
	jk = aA
	goto ci
cn:
	nB = m.Env.PyObject_GetAttr(m, aA, gB)
	a = m.M
	l = nB
	goto co
cp:
	gD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gD {
		goto as
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gE
	if gE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
as:
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[234])))
	aB = Fn7217(m, nD)
	a = m.M
	if aB == 0 {
		cy = 164
		cz = j
		cA = l
		goto bD
	}
	nE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[248])))
	nF = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(nF)+72))
	if gG == 0 {
		goto cq
	}
	nG = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, aB, gF)
	a = m.M
	o = nG
cr:
	if o != 0 {
		goto cs
	}
	jl = 164
	jm = j
	jn = aB
	jo = l
	goto cj
cq:
	nH = m.Env.PyObject_GetAttr(m, aB, gF)
	a = m.M
	o = nH
	goto cr
cs:
	gH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gH {
		goto at
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gI
	if gI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
at:
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[234])))
	aC = Fn7217(m, nJ)
	a = m.M
	if aC == 0 {
		cu = 165
		cv = o
		cw = j
		cx = l
		goto bC
	}
	nK = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[250])))
	nL = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(nL)+72))
	if gK == 0 {
		goto ct
	}
	nM = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, aC, gJ)
	a = m.M
	q = nM
cu:
	if q != 0 {
		goto cv
	}
	Y = 165
	Z = o
	aa = j
	ab = aC
	ac = b6
	ad = 0
	ae = l
	goto i
ct:
	nN = m.Env.PyObject_GetAttr(m, aC, gJ)
	a = m.M
	q = nN
	goto cu
cv:
	gL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gL {
		goto au
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gM
	if gM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
au:
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[234])))
	aD = Fn7217(m, nP)
	a = m.M
	if aD == 0 {
		cp = 166
		cq = o
		cr = j
		cs = q
		ct = l
		goto bB
	}
	nQ = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[246])))
	nR = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(nR)+72))
	if gO == 0 {
		goto cw
	}
	nS = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, aD, gN)
	a = m.M
	u = nS
cx:
	if u != 0 {
		goto cy
	}
	Y = 166
	Z = o
	aa = j
	ab = aD
	ac = b6
	ad = q
	ae = l
	goto i
cw:
	nT = m.Env.PyObject_GetAttr(m, aD, gN)
	a = m.M
	u = nT
	goto cx
cy:
	gP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gP {
		goto av
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gQ
	if gQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
av:
	b7 = 166
	b8 = 0
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[234])))
	aE = Fn7217(m, nV)
	a = m.M
	if aE == 0 {
		gR = 0
		r = u
		w = b7
		x = o
		y = b8
		z = j
		A = gR
		B = gR
		C = q
		D = l
		goto d
	}
	nW = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[249])))
	nX = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(nX)+72))
	if gT == 0 {
		goto cz
	}
	nY = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, aE, gS)
	a = m.M
	F = nY
cA:
	if F != 0 {
		goto cB
	}
	r = u
	w = b7
	x = o
	y = b8
	z = j
	A = aE
	B = 0
	C = q
	D = l
	goto d
cz:
	nZ = m.Env.PyObject_GetAttr(m, aE, gS)
	a = m.M
	F = nZ
	goto cA
cB:
	gU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gU {
		goto aw
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gV
	if gV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aw:
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[235])))
	aF = Fn7217(m, n1)
	a = m.M
	if aF == 0 {
		r = u
		w = b7
		x = o
		y = b8
		z = j
		A = 0
		B = F
		C = q
		D = l
		goto d
	}
	n2 = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[251])))
	n3 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(n3)+72))
	if gX == 0 {
		goto cC
	}
	n4 = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, aF, gW)
	a = m.M
	Q = n4
cD:
	if Q == 0 {
		r = u
		w = b7
		x = o
		y = b8
		z = j
		A = aF
		B = F
		C = q
		D = l
		goto d
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gY {
		goto ax
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gZ
	if gZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ax:
	bg = 164
	g0 = 0
	e = m.Env.PySet_New(m, g0)
	a = m.M
	if e != 0 {
		goto cE
	}
	r = u
	w = bg
	x = o
	y = Q
	z = j
	A = g0
	B = F
	C = q
	D = l
	goto d
cC:
	n5 = m.Env.PyObject_GetAttr(m, aF, gW)
	a = m.M
	Q = n5
	goto cD
cE:
	n6 = m.Env.PySet_Add(m, e, j)
	a = m.M
	if n6 < 0 {
		jf = j
		goto ay
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g1 {
		goto az
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g2
	if g2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
az:
	g3 = 0
	n7 = m.Env.PySet_Add(m, e, l)
	a = m.M
	if n7 < g3 {
		jf = g3
		goto ay
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g4 {
		goto aA
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g5
	if g5 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aA:
	g6 = 0
	n8 = m.Env.PySet_Add(m, e, o)
	a = m.M
	if g6 <= n8 {
		goto cF
	}
	r = u
	w = bg
	x = o
	y = Q
	z = 0
	A = e
	B = F
	C = q
	D = g6
	goto d
ay:
	r = u
	w = bg
	x = o
	y = Q
	z = jf
	A = e
	B = F
	C = q
	D = l
	goto d
cF:
	g7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g7 {
		goto aB
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g8
	if g8 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	g9 = 0
	n9 = m.G36
	oa = m.Env.PySet_Add(m, e, n9)
	a = m.M
	if oa < g9 {
		aX = g9
		goto k
	}
	ha = 0
	ob = m.G35
	oc = m.Env.PySet_Add(m, e, ob)
	a = m.M
	if oc < ha {
		aX = ha
		goto k
	}
	hb = 0
	od = m.G59
	oe = m.Env.PySet_Add(m, e, od)
	a = m.M
	if oe < hb {
		aX = hb
		goto k
	}
	hc = 0
	of = m.G52
	og = m.Env.PySet_Add(m, e, of)
	a = m.M
	if og < hc {
		aX = hc
		goto k
	}
	hd = 0
	oh = m.G37
	oi = m.Env.PySet_Add(m, e, oh)
	a = m.M
	if oi < hd {
		aX = hd
		goto k
	}
	he = 0
	oj = m.G17
	ok = m.Env.PySet_Add(m, e, oj)
	a = m.M
	if ok < he {
		aX = he
		goto k
	}
	hf = 0
	ol = m.Env.PySet_Add(m, e, q)
	a = m.M
	if ol < hf {
		aX = hf
		goto k
	}
	hg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hg {
		goto aC
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hh
	if hh != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aC:
	hi = 0
	om = m.G8
	on = m.Env.PySet_Add(m, e, om)
	a = m.M
	if on < hi {
		dk = hi
		goto v
	}
	hj = 0
	oo = m.G53
	op = m.Env.PySet_Add(m, e, oo)
	a = m.M
	if op < hj {
		dk = hj
		goto v
	}
	hk = 0
	oq = m.Env.PySet_Add(m, e, u)
	a = m.M
	if oq < hk {
		dk = hk
		goto v
	}
	hl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hl {
		goto aD
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hm
	if hm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aD:
	hn = 0
	ho = 164
	or = m.Env.PySet_Add(m, e, F)
	a = m.M
	if hn <= or {
		goto cG
	}
	G = ho
	H = Q
	I = e
	J = F
	K = hn
	goto e
k:
	jB = u
	jC = bg
	jD = aX
	jE = Q
	jF = e
	jG = F
	jH = q
	goto bz
v:
	aj = u
	ak = bg
	al = Q
	am = e
	an = F
	ao = dk
	goto h
cG:
	hp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hp {
		goto aE
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hq
	if hq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aE:
	hr = 0
	os = m.Env.PySet_Add(m, e, Q)
	a = m.M
	if !(hr <= os) {
		G = ho
		H = Q
		I = e
		J = hr
		K = 0
		goto e
	}
	hs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hs {
		goto aF
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ht
	if ht != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aF:
	hu = 0
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[252])))
	ov = m.Env.PySet_Add(m, e, ou)
	a = m.M
	if ov < hu {
		goto aG
	}
	ow = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ox = m.G62
	if ow != ox {
		goto cH
	}
	hv = *(*int32)(unsafe.Add(a, uint32(e)))
	if hv <= 1073741823 {
		goto cI
	}
	aG = e
w:
	hz = 0
	hA = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[223])))
	oA = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[258])))
	oB = m.Env.PyDict_SetItem(m, oz, oA, aG)
	a = m.M
	if hz <= oB {
		goto cJ
	}
	f = 164
	g = aG
	h = hz
b:
	je = 0
	G = f
	H = g
	I = h
	J = je
	K = je
	goto e
aG:
	cf = 0
	Y = 164
	Z = cf
	aa = hu
	ab = e
	ac = cf
	ad = cf
	ae = cf
	goto i
aH:
	if 1073741823 < c7 {
		aG = b9
		goto w
	}
	hy = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hy
	if hy != 0 {
		aG = b9
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aG = b9
	goto w
cH:
	hx = m.Env.PyFrozenSet_New(m, e)
	a = m.M
	if hx == 0 {
		goto aG
	}
	oy = *(*int32)(unsafe.Add(a, uint32(e)))
	c7 = oy
	b9 = hx
	goto aH
cI:
	hw = hv + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = hw
	c7 = hw
	b9 = e
	goto aH
cJ:
	hB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hB {
		goto aI
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hC
	if hC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aI:
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH == 0 {
		b = 1
		c = 168
		goto a
	}
	hD = 0
	hE = 168
	hF = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[223])))
	oD = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[259])))
	oE = m.Env.PyDict_SetItem(m, oC, oD, aH)
	a = m.M
	if oE < hD {
		f = hE
		g = aH
		h = hD
		goto b
	}
	hG = 0
	hH = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[223])))
	oG = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[260])))
	oH = m.Env.PyDict_SetItem(m, oF, oG, aH)
	a = m.M
	if oH < hG {
		f = hE
		g = aH
		h = hG
		goto b
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hI {
		goto aJ
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hJ
	if hJ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aJ:
	bh = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[261])))
	oJ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[239])))
	oK = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[223])))
	oL = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[262])))
	S = Fn7219(m, bh+728032, oI, oJ, oK, oL)
	a = m.M
	if S == 0 {
		b = 1
		c = 171
		goto a
	}
	oM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	ca = 0
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[263])))
	hK = m.Env.PyObject_CallObject(m, oO, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = hK
	c8 = 171
	if hK == ca {
		f = c8
		g = S
		h = ca
		goto b
	}
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[241])))
	hL = Fn7217(m, oQ)
	a = m.M
	if hL == 0 {
		f = c8
		g = S
		h = ca
		goto b
	}
	oR = *(*int32)(unsafe.Add(a, uint32(S)+56))
	*(*int32)(unsafe.Add(a, uint32(oR)+8)) = hL
	oS = m.G2
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = oS + 4134
	c9 = 0
	hM = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[223])))
	oU = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[261])))
	oV = m.Env.PyDict_SetItem(m, oT, oU, S)
	a = m.M
	if oV < c9 {
		f = c8
		g = S
		h = c9
		goto b
	}
	hN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hN {
		goto aK
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hO
	if hO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aK:
	oW = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[261])))
	aP = Fn7217(m, oX)
	a = m.M
	if aP == 0 {
		b = 1
		c = 178
		goto a
	}
	hP = 178
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[260])))
	a5 = Fn7217(m, oZ)
	a = m.M
	if a5 == 0 {
		f = hP
		g = aP
		h = c9
		goto b
	}
	hQ = 0
	o0 = m.G20
	o1 = m.Env.PyObject_SetItem(m, a5, o0, aP)
	a = m.M
	if !(hQ <= o1) {
		G = hP
		H = aP
		I = a5
		J = hQ
		K = 0
		goto e
	}
	hR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hR {
		goto aL
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hS
	if hS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aL:
	hT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hT {
		goto aM
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hU
	if hU != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aM:
	bi = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[264])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[239])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[223])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[265])))
	T = Fn7219(m, bi+728048, o2, o3, o4, o5)
	a = m.M
	if T == 0 {
		b = 1
		c = 180
		goto a
	}
	o6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	cb = 0
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[263])))
	hV = m.Env.PyObject_CallObject(m, o8, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = hV
	da = 180
	if hV == cb {
		f = da
		g = T
		h = cb
		goto b
	}
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[241])))
	hW = Fn7217(m, pa)
	a = m.M
	if hW == 0 {
		f = da
		g = T
		h = cb
		goto b
	}
	pb = *(*int32)(unsafe.Add(a, uint32(T)+56))
	*(*int32)(unsafe.Add(a, uint32(pb)+8)) = hW
	pc = m.G2
	*(*int32)(unsafe.Add(a, uint32(T)+72)) = pc + 4135
	db = 0
	hX = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[223])))
	pe = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[264])))
	pf = m.Env.PyDict_SetItem(m, pd, pe, T)
	a = m.M
	if pf < db {
		f = da
		g = T
		h = db
		goto b
	}
	hY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hY {
		goto aN
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hZ
	if hZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aN:
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[264])))
	aQ = Fn7217(m, ph)
	a = m.M
	if aQ == 0 {
		b = 1
		c = 195
		goto a
	}
	h0 = 195
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[260])))
	a6 = Fn7217(m, pj)
	a = m.M
	if a6 == 0 {
		f = h0
		g = aQ
		h = db
		goto b
	}
	h1 = 0
	pk = m.G21
	pl = m.Env.PyObject_SetItem(m, a6, pk, aQ)
	a = m.M
	if !(h1 <= pl) {
		G = h0
		H = aQ
		I = a6
		J = h1
		K = 0
		goto e
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < h2 {
		goto aO
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = h3
	if h3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aO:
	h4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < h4 {
		goto aP
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h5
	if h5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aP:
	bj = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[266])))
	pn = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[239])))
	po = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[223])))
	pp = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[267])))
	U = Fn7219(m, bj+728064, pm, pn, po, pp)
	a = m.M
	if U == 0 {
		b = 1
		c = 197
		goto a
	}
	pq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	cc = 0
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[263])))
	h6 = m.Env.PyObject_CallObject(m, ps, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = h6
	dc = 197
	if h6 == cc {
		f = dc
		g = U
		h = cc
		goto b
	}
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[241])))
	h7 = Fn7217(m, pu)
	a = m.M
	if h7 == 0 {
		f = dc
		g = U
		h = cc
		goto b
	}
	pv = *(*int32)(unsafe.Add(a, uint32(U)+56))
	*(*int32)(unsafe.Add(a, uint32(pv)+8)) = h7
	pw = m.G2
	*(*int32)(unsafe.Add(a, uint32(U)+72)) = pw + 4136
	dd = 0
	h8 = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[223])))
	py = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[266])))
	pz = m.Env.PyDict_SetItem(m, px, py, U)
	a = m.M
	if pz < dd {
		f = dc
		g = U
		h = dd
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < h9 {
		goto aQ
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ia
	if ia != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aQ:
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[266])))
	aR = Fn7217(m, pB)
	a = m.M
	if aR == 0 {
		b = 1
		c = 203
		goto a
	}
	ib = 203
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[260])))
	a7 = Fn7217(m, pD)
	a = m.M
	if a7 == 0 {
		f = ib
		g = aR
		h = dd
		goto b
	}
	ic = 0
	pE = m.G9
	pF = m.Env.PyObject_SetItem(m, a7, pE, aR)
	a = m.M
	if !(ic <= pF) {
		G = ib
		H = aR
		I = a7
		J = ic
		K = 0
		goto e
	}
	id = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < id {
		goto aR
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ie
	if ie != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aR:
	ig = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ig {
		goto aS
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ih
	if ih != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aS:
	bk = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[268])))
	pH = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[239])))
	pI = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[223])))
	pJ = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[269])))
	V = Fn7219(m, bk+728080, pG, pH, pI, pJ)
	a = m.M
	if V == 0 {
		b = 1
		c = 205
		goto a
	}
	pK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	cd = 0
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[263])))
	ii = m.Env.PyObject_CallObject(m, pM, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = ii
	de = 205
	if ii == cd {
		f = de
		g = V
		h = cd
		goto b
	}
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[241])))
	ij = Fn7217(m, pO)
	a = m.M
	if ij == 0 {
		f = de
		g = V
		h = cd
		goto b
	}
	pP = *(*int32)(unsafe.Add(a, uint32(V)+56))
	*(*int32)(unsafe.Add(a, uint32(pP)+8)) = ij
	pQ = m.G2
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = pQ + 4137
	df = 0
	ik = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[223])))
	pS = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[268])))
	pT = m.Env.PyDict_SetItem(m, pR, pS, V)
	a = m.M
	if pT < df {
		f = de
		g = V
		h = df
		goto b
	}
	il = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < il {
		goto aT
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = im
	if im != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aT:
	pU = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[268])))
	aS = Fn7217(m, pV)
	a = m.M
	if aS == 0 {
		b = 1
		c = 218
		goto a
	}
	in = 218
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[260])))
	a8 = Fn7217(m, pX)
	a = m.M
	if a8 == 0 {
		f = in
		g = aS
		h = df
		goto b
	}
	io = 0
	pY = m.G28
	pZ = m.Env.PyObject_SetItem(m, a8, pY, aS)
	a = m.M
	if !(io <= pZ) {
		G = in
		H = aS
		I = a8
		J = io
		K = 0
		goto e
	}
	ip = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ip {
		goto aU
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iq
	if iq != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aU:
	ir = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ir {
		goto aV
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = is
	if is != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aV:
	bl = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[270])))
	p1 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[239])))
	p2 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[223])))
	p3 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[271])))
	aT = Fn7219(m, bl+728096, p0, p1, p2, p3)
	a = m.M
	if aT == 0 {
		b = 1
		c = 220
		goto a
	}
	p4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	bm = 0
	it = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[223])))
	p6 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[270])))
	p7 = m.Env.PyDict_SetItem(m, p5, p6, aT)
	a = m.M
	if !(bm <= p7) {
		iu = 0
		G = 220
		H = aT
		I = iu
		J = iu
		K = bm
		goto e
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iv {
		goto aW
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iw
	if iw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aW:
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[270])))
	ai = Fn7217(m, p9)
	a = m.M
	if ai == 0 {
		b = 1
		c = 222
		goto a
	}
	dg = 222
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[260])))
	aI = Fn7217(m, qb)
	a = m.M
	if aI == 0 {
		jx = dg
		jy = ai
		jz = bm
		goto U
	}
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[234])))
	aJ = Fn7217(m, qd)
	a = m.M
	if aJ == 0 {
		jt = dg
		ju = ai
		jv = aI
		jw = bm
		goto V
	}
	qe = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[272])))
	qf = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(qf)+72))
	if iy == 0 {
		goto cK
	}
	qg = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, aJ, ix)
	a = m.M
	aU = qg
cL:
	if aU == 0 {
		G = dg
		H = ai
		I = aI
		J = aJ
		K = bm
		goto e
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iz {
		goto aX
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iA
	if iA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aX:
	iB = 0
	qi = m.Env.PyObject_SetItem(m, aI, aU, ai)
	a = m.M
	if iB <= qi {
		goto cM
	}
	aj = aU
	ak = 222
	al = ai
	am = aI
	an = iB
	ao = 0
	goto h
cK:
	qh = m.Env.PyObject_GetAttr(m, aJ, ix)
	a = m.M
	aU = qh
	goto cL
cM:
	iC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iC {
		goto aY
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iD
	if iD != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aY:
	iE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iE {
		goto aZ
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iF
	if iF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aZ:
	iG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iG {
		goto a0
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iH
	if iH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a0:
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[260])))
	dh = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[222])))
	qj = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(qj)+76))
	if iK == 0 {
		goto cN
	}
	qk = m.T0[iK].(func(*base.Module, int32, int32, int32) int32)(m, dh, iJ, 0)
	a = m.M
	iL = qk
cO:
	if 0 <= iL {
		goto cP
	}
	b = 1
	c = 224
	goto a
cN:
	ql = m.Env.PyObject_SetAttr(m, dh, iJ, int32(0))
	a = m.M
	iL = ql
	goto cO
cP:
	bn = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[273])))
	qn = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[239])))
	qo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[223])))
	qp = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[274])))
	aV = Fn7219(m, bn+728112, qm, qn, qo, qp)
	a = m.M
	if aV == 0 {
		b = 1
		c = 226
		goto a
	}
	qq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	iM = 0
	iN = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[223])))
	qs = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[273])))
	qt = m.Env.PyDict_SetItem(m, qr, qs, aV)
	a = m.M
	if !(iM <= qt) {
		f = 226
		g = aV
		h = iM
		goto b
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iO {
		goto a1
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iP
	if iP != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a1:
	bo = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[275])))
	qv = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[239])))
	qw = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[223])))
	qx = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[276])))
	W = Fn7219(m, bo+728128, qu, qv, qw, qx)
	a = m.M
	if W == 0 {
		b = 1
		c = 242
		goto a
	}
	qy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	ce = 0
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[263])))
	iQ = m.Env.PyObject_CallObject(m, qA, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+56)) = iQ
	iR = 242
	if iQ == ce {
		f = iR
		g = W
		h = ce
		goto b
	}
	qB = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[241])))
	iS = Fn7217(m, qC)
	a = m.M
	if iS == 0 {
		f = 244
		g = W
		h = ce
		goto b
	}
	qD = *(*int32)(unsafe.Add(a, uint32(W)+56))
	*(*int32)(unsafe.Add(a, uint32(qD)+8)) = iS
	qE = m.G2
	*(*int32)(unsafe.Add(a, uint32(W)+72)) = qE + 4138
	iT = 0
	iU = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[223])))
	qG = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[275])))
	qH = m.Env.PyDict_SetItem(m, qF, qG, W)
	a = m.M
	if qH < iT {
		f = iR
		g = W
		h = iT
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iV {
		goto a2
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iW
	if iW != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a2:
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[234])))
	di = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[222])))
	qI = *(*int32)(unsafe.Add(a, uint32(di)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(qI)+76))
	if iZ == 0 {
		goto cQ
	}
	qJ = m.T0[iZ].(func(*base.Module, int32, int32, int32) int32)(m, di, iY, 0)
	a = m.M
	i0 = qJ
cR:
	i1 = 287
	if 0 <= i0 {
		goto cS
	}
	b = 1
	c = i1
	goto a
cQ:
	qK = m.Env.PyObject_SetAttr(m, di, iY, int32(0))
	a = m.M
	i0 = qK
	goto cR
cS:
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[235])))
	dj = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[222])))
	qL = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(qL)+76))
	if i4 == 0 {
		goto cT
	}
	qM = m.T0[i4].(func(*base.Module, int32, int32, int32) int32)(m, dj, i3, 0)
	a = m.M
	i5 = qM
cU:
	if 0 <= i5 {
		goto cV
	}
	b = 1
	c = i1
	goto a
cT:
	qN = m.Env.PyObject_SetAttr(m, dj, i3, int32(0))
	a = m.M
	i5 = qN
	goto cU
cV:
	bp = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[242])))
	qP = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[239])))
	qQ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[223])))
	qR = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[277])))
	aW = Fn7219(m, bp+728144, qO, qP, qQ, qR)
	a = m.M
	if aW == 0 {
		b = 1
		c = 290
		goto a
	}
	qS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	i6 = 0
	i7 = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[223])))
	qU = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[242])))
	qV = m.Env.PyDict_SetItem(m, qT, qU, aW)
	a = m.M
	if !(i6 <= qV) {
		f = 290
		g = aW
		h = i6
		goto b
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i8 {
		goto a3
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = i9
	if i9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a3:
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		goto f
	}
	ja = 0
	jb = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[223])))
	qX = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[278])))
	qY = m.Env.PyDict_SetItem(m, qW, qX, a9)
	a = m.M
	if !(ja <= qY) {
		f = 1
		g = a9
		h = ja
		goto b
	}
	jc = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jc {
		goto g
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jd
	if jd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto g
a8:
	q6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q6 != 0 {
		goto g
	}
	q7 = m.G1
	q8 = m.G3
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	m.Env.PyErr_SetString(m, q9, q7+731)
	a = m.M
	goto g
ba:
	j8 = 0
	goto bb
}
func Fn9748(m *base.Module, l0 int32) int32 {
	a := m.M
	var p0, v, p1, eF, p2, p3, p4, eG, eH, dm, dH, eI, eJ, eK, eL, eM int32
	var eN, dI, p5, p6, p7, p8, dJ, eO, dK, eP, p9, eQ, dL, qa, eR, qb int32
	var eS, eT, eU, eV, eW, eX, eY, dM, I, b1, eZ, e0, dN, qc, qd, bB int32
	var dn, bf, qe, qf, e1, e2, qg, e3, e4, dO, b2, qh, qi, dP, do, dQ int32
	var dR, dp, dq, dS, dT, dr, dU, qj, qk, e5, e6, ds, ql, dt, e7, e8 int32
	var qm, e9, fa, dV, du, fb, qn, fc, fd, dW, dX, fe, ff, fg, fh, fi int32
	var dY, dZ, qo, qp, qq, fj, L, qr, fk, qs, fl, R, qt, fm, qu, fn int32
	var qv, fo, qw, fp, qx, fq, qy, fr, qz, fs, qA, ft, qB, qC, fu, b3 int32
	var fv, fw, fx, fy, qD, qE, d0, qF, qG, qH, fz, fA, fB, qI, qJ, qK int32
	var qL, d1, qM, qN, qO, qP, d2, qQ, qR, fC, qS, qT, qU, qV, qW, qX int32
	var qY, qZ, q0, q1, N, q2, fD, q3, q4, bC, fE, fF, q5, q6, q7, fG int32
	var fH, d3, q8, q9, bD, fI, ra, rb, rc, fJ, fK, d4, rd, re, bE, fL int32
	var rf, rg, rh, fM, fN, dv, ri, rj, bF, fO, rk, rl, rm, fP, fQ, d5 int32
	var rn, ro, rp, O, fR, fS, dw, fT, bG, fU, rq, rr, rs, fV, fW, bH int32
	var fX, rt, ru, rv, fY, fZ, f0, f1, f2, rw, rx, bg, f3, ry, f4, bI int32
	var f5, rz, rA, rB, f6, f7, f8, f9, ga, rC, rD, bh, gb, rE, gc, bJ int32
	var gd, rF, rG, rH, ge, gf, gg, gh, gi, rI, rJ, bi, gj, rK, gk, bK int32
	var gl, rL, rM, rN, gm, gn, gp, gq, gr, rO, rP, bj, gs, rQ, rR, bL int32
	var gt, gu, rS, rT, rU, gv, gw, gx, gy, gz, rV, rW, bk, gA, rX, gB int32
	var bM, gC, rY, rZ, r0, gD, gE, gF, gG, r1, r2, at, r3, gH, r4, gI int32
	var r5, r6, bl, gJ, gK, gL, gM, r7, r8, r9, gN, gO, d6, sa, sb, sc int32
	var sd, se, sf, au, sg, gP, sh, gQ, si, sj, bN, gR, gS, sk, sl, bO int32
	var gT, gU, gV, gW, sm, sn, so, gX, gY, b4, sp, sq, sr, ss, bm, st int32
	var gZ, g0, su, sv, sw, g1, g2, b5, sx, sy, sz, sA, av, sB, sC, d7 int32
	var g3, g4, g5, sD, sE, sF, g6, g7, b6, sG, sH, sI, sJ, bn, sK, g8 int32
	var g9, sL, sM, sN, ha, hb, b7, sO, sP, sQ, sR, bo, sS, hc, hd, sT int32
	var sU, sV, he, hf, b8, sW, sX, sY, sZ, bp, s0, hg, hh, s1, s2, s3 int32
	var hi, hj, hk, dx, s4, hl, s5, s6, b, dy, b9, s7, s8, s9, ta, J int32
	var tb, dz, tc, td, hm, te, tf, hn, tg, th, ti, tj, tk, ho, tl, tm int32
	var hp, hq, hr, hs, ht, ca, tn, to, tp, tq, aw, tr, ts, tt, tu, hu int32
	var tv, tw, hv, hw, hx, hy, hz, cb, tx, ty, tz, tA, S, tB, tC, d8 int32
	var hA, tD, tE, tF, hB, tG, tH, hC, hD, hE, hF, hG, cc, tI, tJ, tK int32
	var tL, ax, tM, tN, tO, tP, hH, tQ, tR, hI, hJ, hK, hL, hM, cd, tS int32
	var tT, tU, tV, T, tW, tX, d9, hN, tY, tZ, t0, hO, t1, t2, hP, hQ int32
	var hR, hS, hT, ce, t3, t4, t5, t6, ay, t7, t8, t9, ua, hU, ub, uc int32
	var hV, hW, hX, hY, hZ, cf, ud, ue, uf, ug, az, uh, ui, uj, uk, h0 int32
	var ul, um, h1, h2, h3, h4, h5, cg, un, uo, up, uq, aA, ur, us, ut int32
	var uu, h6, uv, uw, h7, h8, h9, ia, ib, ch, ux, uy, uz, uA, aB, uB int32
	var uC, uD, uE, ic, uF, uG, id, ie, ig, ih, ii, ci, uH, uI, uJ, uK int32
	var U, uL, uM, ea, ij, uN, uO, uP, ik, uQ, uR, il, im, in, io, ip int32
	var cj, uS, uT, uU, uV, V, uW, uX, eb, iq, uY, uZ, u0, ir, u1, u2 int32
	var is, it, iu, iv, iw, ck, u3, u4, u5, u6, aC, u7, u8, u9, va, ix int32
	var vb, vc, iy, iz, iA, iB, iC, cl, vd, ve, vf, vg, aD, vh, vi, vj int32
	var vk, iD, vl, vm, iE, iF, iG, iH, iI, cm, vn, vo, vp, vq, aE, vr int32
	var vs, vt, vu, iJ, vv, vw, iK, iL, iM, iN, iO, cn, vx, vy, vz, vA int32
	var aF, vB, vC, vD, vE, iP, vF, vG, iQ, iR, iS, iT, iU, co, vH, vI int32
	var vJ, vK, aG, vL, vM, vN, vO, iV, vP, vQ, iW, iX, iY, iZ, i0, cp int32
	var vR, vS, vT, vU, aH, vV, vW, vX, vY, i1, vZ, v0, i2, i3, i4, i5 int32
	var i6, cq, v1, v2, v3, v4, aI, v5, v6, v7, v8, i7, v9, wa, i8, i9 int32
	var ja, jb, jc, cr, wb, wc, wd, we, aJ, wf, wg, wh, wi, jd, wj, wk int32
	var je, jf, jg, jh, ji, cs, wl, wm, wn, wo, aK, wp, wq, wr, ws, jj int32
	var wt, wu, jk, jl, jm, jn, jo, ct, wv, ww, wx, wy, aL, wz, wA, wB int32
	var wC, jp, wD, wE, jq, jr, js, jt, ju, cu, wF, wG, wH, wI, aM, wJ int32
	var wK, wL, wM, jv, wN, wO, jw, jx, jy, jz, jA, cv, wP, wQ, wR, wS int32
	var W, wT, wU, ec, jB, wV, wW, wX, jC, wY, wZ, jD, jE, jF, jG, jH int32
	var cw, w0, w1, w2, w3, aN, w4, w5, w6, w7, jI, w8, w9, jJ, jK, jL int32
	var jM, jN, cx, xa, xb, xc, xd, aO, xe, xf, xg, xh, jO, xi, xj, jP int32
	var jQ, jR, jS, jT, cy, xk, xl, xm, xn, X, xo, xp, ed, jU, xq, xr int32
	var xs, jV, xt, xu, jW, jX, jY, jZ, j0, cz, xv, xw, xx, xy, aP, xz int32
	var xA, xB, xC, j1, xD, xE, j2, j3, j4, j5, j6, cA, xF, xG, xH, xI int32
	var aQ, xJ, xK, xL, xM, j7, xN, xO, j8, j9, ka, kb, kc, cB, xP, xQ int32
	var xR, xS, aR, xT, xU, xV, xW, kd, xX, xY, ke, kf, kg, kh, ki, cC int32
	var xZ, x0, x1, x2, aS, x3, x4, x5, x6, kj, x7, x8, kk, kl, km, kn int32
	var ko, cD, x9, ya, yb, yc, aT, yd, ye, yf, yg, kp, yh, yi, kq, kr int32
	var ks, kt, ku, cE, yj, yk, yl, ym, aU, yn, yo, yp, yq, kv, yr, ys int32
	var kw, kx, ky, kz, kA, cF, yt, yu, yv, yw, aV, yx, yy, yz, yA, kB int32
	var yB, yC, kC, kD, kE, kF, kG, cG, yD, yE, yF, yG, aW, yH, yI, yJ int32
	var yK, kH, yL, yM, kI, kJ, kK, kL, kM, cH, yN, yO, yP, yQ, Y, yR int32
	var yS, ee, kN, yT, yU, yV, kO, yW, yX, kP, kQ, kR, kS, kT, cI, yY int32
	var yZ, y0, y1, Z, y2, y3, ef, kU, y4, y5, y6, kV, y7, y8, kW, kX int32
	var kY, kZ, k0, cJ, y9, za, zb, zc, aa, zd, ze, eg, k1, zf, zg, zh int32
	var k2, zi, zj, k3, k4, k5, k6, k7, cK, zk, zl, zm, zn, ab, zo, zp int32
	var eh, k8, zq, zr, zs, k9, zt, zu, la, lb, lc, ld, le, cL, zv, zw int32
	var zx, zy, ac, zz, zA, ei, lf, zB, zC, zD, lg, zE, zF, lh, li, lj int32
	var lk, ll, cM, zG, zH, zI, zJ, ad, zK, zL, ej, lm, zM, zN, zO, ln int32
	var zP, zQ, lo, lp, lq, lr, ls, cN, zR, zS, zT, zU, ae, zV, zW, ek int32
	var lt, zX, zY, zZ, lu, z0, z1, lv, lw, lx, ly, lz, cO, z2, z3, z4 int32
	var z5, aX, z6, z7, z8, z9, lA, Aa, Ab, lB, lC, lD, lE, lF, cP, Ac int32
	var Ad, Ae, Af, af, Ag, Ah, el, lG, Ai, Aj, Ak, lH, Al, Am, lI, lJ int32
	var lK, lL, lM, cQ, An, Ao, Ap, Aq, ag, Ar, As, em, lN, At, Au, Av int32
	var lO, Aw, Ax, lP, lQ, lR, lS, lT, cR, Ay, Az, AA, AB, aY, AC, AD int32
	var AE, AF, lU, AG, AH, lV, lW, lX, lY, lZ, AI, l1, en, AJ, bq, AK int32
	var AL, br, AM, AN, AO, l2, AP, AQ, l3, l4, l5, l6, l7, l8, l9, AR int32
	var AS, ma, AT, bs, AU, mb, mc, AV, AW, AX, md, me, mf, mg, AY, AZ int32
	var bP, mh, eo, z, mi, mj, mk, n, ml, mm, bQ, u, mn, mo, mp, mq int32
	var A0, c, mr, ms, mt, mu, mv, mw, mx, A1, A2, my, mz, dA, d, cS int32
	var A3, A4, A5, A6, P, A7, A8, A9, ep, mA, Ba, Bb, Bc, mB, Bd, Be int32
	var mC, mD, mE, mF, cT, Bf, Bg, Bh, Bi, Q, Bj, Bk, Bl, eq, mG, Bm int32
	var Bn, Bo, mH, Bp, Bq, mI, mJ, mK, mL, cU, Br, Bs, Bt, Bu, aZ, Bv int32
	var Bw, Bx, By, mM, Bz, BA, mN, mO, mP, mQ, cV, BB, BC, BD, BE, a0 int32
	var BF, BG, BH, BI, mR, BJ, BK, mS, mT, mU, mV, cW, BL, BM, BN, BO int32
	var a1, BP, BQ, BR, BS, mW, BT, BU, mX, mY, mZ, m0, cX, BV, BW, BX int32
	var BY, ah, BZ, B0, er, m1, B1, B2, B3, m2, B4, B5, m3, m4, m5, m6 int32
	var m7, C, m8, B6, B7, B8, m9, B9, Ca, Cb, na, Cc, Cd, Ce, nb, Cf int32
	var Cg, Ch, Ci, Cj, Ck, nc, Cl, Cm, nd, ne, nf, ng, cY, Cn, Co, Cp int32
	var Cq, a2, Cr, Cs, Ct, Cu, nh, Cv, Cw, ni, nj, nk, nl, cZ, Cx, Cy int32
	var Cz, CA, a3, CB, CC, CD, CE, nm, CF, CG, nn, no, np, nq, ai, es int32
	var CH, CI, CJ, CK, c0, CL, CM, CN, CO, aj, CP, c1, CQ, CR, CS, nr int32
	var CT, CU, ns, nt, nu, nv, ak, et, CV, CW, CX, CY, c2, CZ, C0, C1 int32
	var C2, al, C3, c3, C4, C5, C6, nw, C7, C8, nx, ny, nz, nA, c4, C9 int32
	var Da, Db, Dc, a4, Dd, De, Df, Dg, nB, Dh, Di, nC, nD, nE, nF, c5 int32
	var Dj, Dk, Dl, Dm, am, Dn, Do, eu, nG, Dp, Dq, Dr, nH, Ds, Dt, nI int32
	var nJ, nK, nL, c6, Du, Dv, Dw, Dx, an, Dy, Dz, ev, nM, DA, DB, DC int32
	var nN, DD, DE, nO, nP, nQ, nR, c7, DF, DG, DH, DI, ao, DJ, DK, ew int32
	var nS, DL, DM, DN, nT, DO, DP, nU, nV, nW, nX, ap, ex, DQ, DR, DS int32
	var DT, c8, DU, DV, DW, DX, aq, DY, c9, DZ, D0, D1, nY, D2, D3, nZ int32
	var n0, n1, n2, da, D4, D5, D6, D7, a5, D8, D9, Ea, Eb, n3, Ec, Ed int32
	var n4, n5, n6, n7, db, Ee, Ef, Eg, Eh, a6, Ei, Ej, Ek, El, n8, Em int32
	var En, n9, oa, ob, oc, dc, Eo, Ep, Eq, Er, a7, Es, Et, Eu, Ev, od int32
	var Ew, Ex, oe, of, og, oh, dd, Ey, Ez, EA, EB, a8, EC, ED, EE, EF int32
	var oi, EG, EH, oj, ok, ol, om, de, EI, EJ, EK, EL, a9, EM, EN, EO int32
	var EP, on, EQ, ER, oo, op, oq, or, ES, ET, ba, EU, os, ot, ou, ov int32
	var EV, EW, EX, ow, ox, oy, oz, oA, oB, oC, oD, EY, EZ, bR, ey, oE int32
	var A, oF, oG, oH, B, oI, oJ, K, oK, df, oL, oM, E0, D, oN, oO int32
	var E1, E2, oP, oQ, ez, ar, oR, dg, E3, E4, E5, E6, as, E7, E8, E9 int32
	var Fa, Fb, oS, Fc, Fd, oT, oU, oV, oW, Fe, Ff, bb, oX, oY, oZ, o0 int32
	var o1, o2, Fg, o3, o4, o5, o6, Fh, Fi, Fj, o7, o8, o9, pa, pb, pc int32
	var pd, pe, bS, pf, pg, Fk, Fl, Fm, ph, pi, pj, pk, pl, pm, w, x int32
	var y, pn, po, pp, eA, g, h, i, j, pq, k, pr, E, F, G, H int32
	var ps, bT, bU, bt, bu, bv, bw, pt, pu, pv, pw, px, py, bc, bd, be int32
	var pz, pA, pB, pC, pD, pE, pF, o, l, p, q, r, s, t, pG, pH int32
	var bV, bW, bX, bY, bZ, b0, pI, pJ, dh, di, dj, dk, dl, dB, dC, dD int32
	var dE, dF, pK, pL, bx, by, bz, bA, pM, pN, pO, pP, pQ, pR, pS, Fn int32
	var Fo, Fp, eB, eC, pT, pU, e, f, Fq, pV, Fr, Fs, eD, pW, dG, Ft int32
	var pX, pY, Fu, Fv, Fw, Fx, Fy, Fz, pZ, eE int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = p9, st, sB, sK, sS, s0, tb, tr, tB, tM, tW, t7, uh, ur, uB, uL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = uW, u7, vh, vr, vB, vL, vV, v5, wf, wp, wz, wJ, wT, w4, xe, xo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xz, xJ, xT, x3, yd, yn, yx, yH, yR, y2, zd, zo, zz, zK, zV, z6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ag, Ar, AC, AU, A7, A8, Bj, Bk, Bv, BF, BP, BZ, Cr, CB, CP, C3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = Dd, Dn, Dy, DJ, DY, D8, Ei, Es, EC, EM, EU, E7, E8, Fg
	p0 = m.G0
	v = p0 - 256
	m.G0 = v
	p1 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[279])))
	if eF == 0 {
		goto bG
	}
	if eF != l0 {
		goto bH
	}
	eE = 0
t:
	m.G0 = v + 256
	return eE
bG:
	eG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eG {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eG + 1
bI:
	eH = m.G1
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[279]))) = l0
	dm = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[280]))) = dm
	dH = 0
	if dm != 0 {
		goto bJ
	}
	e = dH
	f = 1
a:
	Fq = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[279])))
	if pV == 0 {
		goto bK
	}
	Fr = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[280])))
	if e^1|base.B2i32(Fs == 0) != 0 {
		dG = pV
		goto bL
	}
	eD = m.G1
	Fn9771(m, eD+67766, f, eD+2156)
	a = m.M
	pW = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[279])))
	if pW == 0 {
		goto h
	}
	dG = pW
bL:
	Ft = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[279]))) = 0
	pX = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < pX {
		goto h
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = pY
	if pY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
h:
	Fy = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[279])))
	if Fz != 0 {
		goto bM
	}
	pZ = -1
bN:
	eE = pZ
	goto t
bH:
	p2 = m.G1
	p3 = m.G6
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	m.Env.PyErr_SetString(m, p4, p2+97648)
	a = m.M
	eE = -1
	goto t
bJ:
	eI = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < eI {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = eI + 1
bO:
	eJ = m.G1
	eK = m.Env.PyImport_AddModuleRef(m, eJ+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[281]))) = eK
	if eK == 0 {
		e = dH
		f = 1
		goto a
	}
	eL = m.G1
	eM = m.Env.PyImport_AddModuleRef(m, eL+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[282]))) = eM
	if eM == 0 {
		e = dH
		f = 1
		goto a
	}
	eN = 0
	dI = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[279])))
	p6 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[281])))
	p7 = m.Env.PyObject_SetAttrString(m, p5, dI+83040, p6)
	a = m.M
	if !(eN <= p7) {
		e = eN
		f = 1
		goto a
	}
	p8 = m.G7
	dJ = *(*int32)(unsafe.Add(a, uint32(p8)))
	if dJ&-65536 == 51314688 {
		goto bP
	}
	eO = 16
	*(*int32)(unsafe.Add(a, uint32(v+32))) = int32(uint32(dJ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(v+36))) = int32(uint32(dJ)>>(uint(eO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 64424509443
	dK = m.G1
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = dK + 67771
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = dK + 50801
	eP = v + 48
	p9 = m.Env.PyOS_snprintf(m, eP, int32(200), dK+74492, v+eO)
	a = m.M
	eQ = 1
	dL = 0
	qa = m.Env.PyErr_WarnEx(m, dL, eP, eQ)
	a = m.M
	if qa < dL {
		e = dL
		f = eQ
		goto a
	}
bP:
	eR = 0
	qb = m.G1
	eS = m.Env.PyTuple_New(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[283]))) = eS
	if eS == 0 {
		e = eR
		f = 1
		goto a
	}
	eT = 0
	eU = m.G1
	eV = m.Env.PyBytes_FromStringAndSize(m, eU+98896, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[284]))) = eV
	if eV == 0 {
		e = eT
		f = 1
		goto a
	}
	eW = 0
	eX = m.G1
	eY = m.Env.PyUnicode_FromStringAndSize(m, eX+98896, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[285]))) = eY
	if eY == 0 {
		e = eW
		f = 1
		goto a
	}
	dM = 0
	I = m.Env.PyBytes_FromStringAndSize(m, dM, int32(10129))
	a = m.M
	if I == dM {
		e = dM
		f = 1
		goto a
	}
	b1 = I + 16
	eZ = 0
	e0 = eZ
	dN = eZ
bQ:
	qc = m.G1
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(qc+590032+dN))))
	bB = e0
	dn = qd | 65280
	bf = dN + 1
bR:
	if dn&1 == 0 {
		goto bS
	}
	qe = m.G1
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(qe+590032+bf))))
	*(*uint8)(unsafe.Add(a, uint32(b1+bB))) = uint8(qf)
	e1 = 1
	dp = bB + e1
	dq = bf + e1
bT:
	if 10129 <= uint32(dp) {
		goto bU
	}
	if dn&512 == 0 {
		e0 = dp
		dN = dq
		goto bQ
	}
	bB = dp
	dn = int32(uint32(dn) >> 1)
	bf = dq
	goto bR
bU:
	if dq != 6805 {
		goto bV
	}
	dS = 0
	dT = dS
	dr = dS
	dU = dS
bW:
	qj = m.G1
	qk = int32(*(*uint16)(unsafe.Add(a, uint32(qj+588160+dr))))
	e5 = qk & 1023
	e6 = 0
	ds = m.Env.PyUnicode_DecodeUTF8(m, b1+dT, e5, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = ds
	if ds == e6 {
		dt = ds
		goto u
	}
	if uint32(dU) < 46 {
		dt = ds
		goto u
	}
	m.Env.PyUnicode_InternInPlace(m, v+48)
	a = m.M
	ql = *(*int32)(unsafe.Add(a, uint32(v)+48))
	dt = ql
u:
	if dt != 0 {
		goto bX
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e7 {
		goto v
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e8
	if e8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	e = 0
	f = 1
	goto a
bS:
	e2 = bf + 2
	qg = m.G1
	e3 = qg + 590032 + bf
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(e3))))
	dO = e4 & 255
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e3+1))))
	if e4 <= -1 {
		goto bY
	}
	dP = e2
	do = b2
	dQ = dO
w:
	dR = do + 3
	if dR == 0 {
		goto bZ
	}
	base.MemoryCopy(m, b1+bB, b1+(bB-(dQ+do))+-3, dR)
bZ:
	dp = dR + bB
	dq = dP
	goto bT
bY:
	if !(base.I32_extend8_s(b2) < 0) {
		dP = e2
		do = b2 & 31
		dQ = b2<<2&384 + dO
		goto w
	}
	qh = m.G1
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(qh+590032+bf+2))))
	dP = bf + 3
	do = qi
	dQ = b2<<7&16256 + dO
	goto w
bV:
	Fn = m.G1
	Fo = m.G6
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)))
	m.Env.PyErr_SetString(m, Fp, Fn+73750)
	a = m.M
	eB = 0
	eC = 1
	pT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < pT {
		e = eB
		f = eC
		goto a
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = pU
	if pU != 0 {
		e = eB
		f = eC
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = eB
	f = eC
	goto a
b0:
	dV = e9
	du = -288
b1:
	fb = m.G1
	qn = int32(*(*uint16)(unsafe.Add(a, uint32(fb+589744+du+288))))
	fc = qn & 511
	fd = m.Env.PyBytes_FromStringAndSize(m, b1+dV, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb+852516+du+2436))) = fd
	if fd != 0 {
		goto b2
	}
	dW = 0
	dX = 1
	fe = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fe {
		e = dW
		f = dX
		goto a
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ff
	if ff != 0 {
		e = dW
		f = dX
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = dW
	f = dX
	goto a
bX:
	qm = m.G1
	*(*int32)(unsafe.Add(a, uint32(qm+852516+dr+572))) = dt
	e9 = dT + e5
	fa = dU + 1
	if fa != 394 {
		dT = e9
		dr = dr + 4
		dU = fa
		goto bW
	}
	goto b0
b3:
	fh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fh {
		goto x
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fi
	if fi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	dY = 572
b4:
	dZ = 1
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo+852516+dY)))
	qq = m.Env.PyObject_Hash(m, qp)
	a = m.M
	if qq == -1 {
		goto b5
	}
	fj = dY + 4
	if fj != 2436 {
		dY = fj
		goto b4
	}
	L = 0
	qr = m.G1
	fk = m.Env.PyLong_FromLong(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[286]))) = fk
	if fk == L {
		e = L
		f = dZ
		goto a
	}
	qs = m.G1
	fl = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[287]))) = fl
	if fl == 0 {
		e = L
		f = dZ
		goto a
	}
	R = 1
	qt = m.G1
	fm = m.Env.PyLong_FromLong(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[288]))) = fm
	if fm == 0 {
		e = L
		f = R
		goto a
	}
	qu = m.G1
	fn = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[289]))) = fn
	if fn == 0 {
		e = L
		f = R
		goto a
	}
	qv = m.G1
	fo = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[290]))) = fo
	if fo == 0 {
		e = L
		f = R
		goto a
	}
	qw = m.G1
	fp = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[291]))) = fp
	if fp == 0 {
		e = L
		f = R
		goto a
	}
	qx = m.G1
	fq = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[292]))) = fq
	if fq == 0 {
		e = L
		f = R
		goto a
	}
	qy = m.G1
	fr = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[293]))) = fr
	if fr == 0 {
		e = L
		f = R
		goto a
	}
	qz = m.G1
	fs = m.Env.PyLong_FromLong(m, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[294]))) = fs
	if fs == 0 {
		e = L
		f = R
		goto a
	}
	qA = m.G1
	ft = m.Env.PyLong_FromLong(m, int32(63))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[295]))) = ft
	if ft == 0 {
		e = L
		f = R
		goto a
	}
	qB = m.Env.PyErr_Occurred(m)
	a = m.M
	if qB != 0 {
		goto f
	}
	qC = m.G8
	*(*int32)(unsafe.Add(a, uint32(v))) = qC
	fu = 1
	b3 = m.Env.PyTuple_Pack(m, fu, v)
	a = m.M
	if b3 == 0 {
		goto b6
	}
	fv = m.G1
	fw = Fn9749(m, 0, fv+765168, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[296]))) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fx {
		d0 = fw
		goto b7
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fy
	if fy != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
b8:
	qD = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[296])))
	d0 = qE
b7:
	if d0 != 0 {
		fz = d0
		goto y
	}
b6:
	qF = m.Env.PyErr_Occurred(m)
	a = m.M
	if qF == 0 {
		goto b9
	}
	e = 1
	f = fu
	goto a
b2:
	fg = du + 4
	if fg != 0 {
		dV = dV + fc
		du = fg
		goto b1
	}
	goto b3
f:
	pS = 1
	e = pS
	f = pS
	goto a
l:
	if bA == 0 {
		goto o
	}
	pM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < pM {
		goto o
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = pN
	if pN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
o:
	if bz == 0 {
		goto p
	}
	pO = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pO {
		goto p
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = pP
	if pP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
p:
	if by == 0 {
		e = N
		f = bx
		goto a
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < pQ {
		e = N
		f = bx
		goto a
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pR
	if pR != 0 {
		e = N
		f = bx
		goto a
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	e = N
	f = bx
	goto a
z:
	pK = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < pK {
		bx = dB
		by = dC
		bz = dD
		bA = dF
		goto l
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = pL
	if pL != 0 {
		bx = dB
		by = dC
		bz = dD
		bA = dF
		goto l
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	bx = dB
	by = dC
	bz = dD
	bA = dF
	goto l
m:
	if dk == 0 {
		bx = dh
		by = di
		bz = dj
		bA = dl
		goto l
	}
	dB = dh
	dC = di
	dD = dj
	dE = dk
	dF = dl
	goto z
n:
	pI = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < pI {
		dh = bV
		di = bW
		dj = bX
		dk = bZ
		dl = b0
		goto m
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = pJ
	if pJ != 0 {
		dh = bV
		di = bW
		dj = bX
		dk = bZ
		dl = b0
		goto m
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	dh = bV
	di = bW
	dj = bX
	dk = bZ
	dl = b0
	goto m
d:
	pG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < pG {
		goto A
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = pH
	if pH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	if r == 0 {
		dh = o
		di = p
		dj = q
		dk = s
		dl = t
		goto m
	}
	bV = o
	bW = p
	bX = q
	bY = r
	bZ = s
	b0 = t
	goto n
B:
	pF = 0
	o = pA
	l = pB
	p = pC
	q = pD
	r = pF
	s = pF
	t = pE
	goto d
i:
	pz = 0
	pA = bc
	pB = bd
	pC = be
	pD = pz
	pE = pz
	goto B
C:
	py = 0
	o = pt
	l = pu
	p = pv
	q = pw
	r = px
	s = py
	t = py
	goto d
j:
	pt = bt
	pu = bu
	pv = bv
	pw = 0
	px = bw
	goto C
k:
	bc = bT
	bd = bU
	be = 0
	goto i
D:
	e = 1
	f = 26
	goto a
g:
	ps = 0
	bV = E
	bW = ps
	bX = ps
	bY = F
	bZ = G
	b0 = H
	goto n
b:
	pr = 0
	E = k
	F = b
	G = pr
	H = pr
	goto g
c:
	pq = 0
	bV = g
	bW = pq
	bX = h
	bY = i
	bZ = pq
	b0 = j
	goto n
E:
	eA = 0
	bV = pn
	bW = eA
	bX = po
	bY = pp
	bZ = eA
	b0 = eA
	goto n
e:
	o = w
	l = n
	p = x
	q = 0
	r = u
	s = c
	t = y
	goto d
b5:
	e = 0
	f = dZ
	goto a
y:
	fA = m.G1
	fB = Fn9749(m, fz, fA+765256, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[297]))) = fB
	if fB != 0 {
		goto ca
	}
	qI = m.Env.PyErr_Occurred(m)
	a = m.M
	if qI != 0 {
		goto f
	}
ca:
	qJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if qJ != 0 {
		goto f
	}
	qK = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[298])))
	if qL == 0 {
		goto cb
	}
	d1 = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[279])))
	qN = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[299])))
	qO = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[300])))
	qP = m.Env.PyObject_SetAttr(m, qM, qN, qO)
	a = m.M
	if qP < 0 {
		goto f
	}
cb:
	d2 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if d2 == 0 {
		goto f
	}
	qQ = m.G1
	qR = m.Env.PyDict_GetItemString(m, d2, qQ+67771)
	a = m.M
	if qR != 0 {
		goto cc
	}
	fC = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[279])))
	qT = m.Env.PyDict_SetItemString(m, d2, fC+67771, qS)
	a = m.M
	if qT < 0 {
		goto f
	}
cc:
	qU = Fn9750(m)
	a = m.M
	if qU < 0 {
		goto f
	}
	qV = Fn9751(m)
	a = m.M
	if qV < 0 {
		goto f
	}
	qW = Fn9752(m)
	a = m.M
	if qW < 0 {
		goto f
	}
	qX = Fn9753(m)
	a = m.M
	if qX < 0 {
		goto f
	}
	qY = Fn9754(m)
	a = m.M
	if qY < 0 {
		goto f
	}
	qZ = Fn9755(m)
	a = m.M
	if qZ < 0 {
		goto f
	}
	q0 = Fn9756(m)
	a = m.M
	if q0 < 0 {
		goto f
	}
	q1 = Fn9757(m)
	a = m.M
	if q1 < 0 {
		goto f
	}
	N = 1
	q2 = Fn9758(m)
	a = m.M
	if 0 <= q2 {
		goto cd
	}
	e = N
	f = 1
	goto a
b9:
	qG = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[296])))
	fz = qH
	goto y
cd:
	fD = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = q3
	q4 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = q4
	bC = Fn9759(m, v+48, 2)
	a = m.M
	if bC == 0 {
		e = N
		f = 7
		goto a
	}
	fE = 0
	fF = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[280])))
	q6 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[303])))
	q7 = m.Env.PyDict_SetItem(m, q5, q6, bC)
	a = m.M
	if !(fE <= q7) {
		bc = 7
		bd = bC
		be = fE
		goto i
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fG {
		goto F
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fH
	if fH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
F:
	d3 = 0
	q8 = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[304])))
	bD = Fn9760(m, q9, d3, d3)
	a = m.M
	if bD == 0 {
		e = N
		f = 9
		goto a
	}
	fI = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[280])))
	rb = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[304])))
	rc = m.Env.PyDict_SetItem(m, ra, rb, bD)
	a = m.M
	if !(0 <= rc) {
		bc = 9
		bd = bD
		be = d3
		goto i
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fJ {
		goto G
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fK
	if fK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
G:
	d4 = 0
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[305])))
	bE = Fn9760(m, re, d4, d4)
	a = m.M
	if bE == 0 {
		e = N
		f = 10
		goto a
	}
	fL = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[280])))
	rg = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[305])))
	rh = m.Env.PyDict_SetItem(m, rf, rg, bE)
	a = m.M
	if !(0 <= rh) {
		bc = 10
		bd = bE
		be = d4
		goto i
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fM {
		goto H
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fN
	if fN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
H:
	dv = 0
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[306])))
	bF = Fn9760(m, rj, dv, dv)
	a = m.M
	if bF == 0 {
		e = N
		f = 11
		goto a
	}
	fO = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[280])))
	rl = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[306])))
	rm = m.Env.PyDict_SetItem(m, rk, rl, bF)
	a = m.M
	if !(0 <= rm) {
		bc = 11
		bd = bF
		be = dv
		goto i
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fP {
		goto I
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = fQ
	if fQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
I:
	d5 = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rn
	ro = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = ro
	rp = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[309])))
	O = Fn9760(m, rp, v+48, 2)
	a = m.M
	if O == 0 {
		e = N
		f = 12
		goto a
	}
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[308])))
	dw = 12
	fT = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[307])))
	bG = Fn9761(m, O, fT)
	a = m.M
	if bG == 0 {
		bc = dw
		bd = O
		be = dv
		goto i
	}
	fU = 0
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[280])))
	rs = m.Env.PyDict_SetItem(m, rr, fT, bG)
	a = m.M
	if rs < fU {
		bt = dw
		bu = O
		bv = fU
		bw = bG
		goto j
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fV {
		goto J
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = fW
	if fW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
J:
	bH = Fn9761(m, O, fS)
	a = m.M
	if bH == 0 {
		bT = dw
		bU = O
		goto k
	}
	fX = 0
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[280])))
	rv = m.Env.PyDict_SetItem(m, ru, fS, bH)
	a = m.M
	if rv < fX {
		bt = dw
		bu = O
		bv = fX
		bw = bH
		goto j
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fY {
		goto K
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fZ
	if fZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
K:
	f0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f0 {
		goto L
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f1
	if f1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
L:
	f2 = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rw
	rx = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[311])))
	bg = Fn9760(m, rx, v+48, 1)
	a = m.M
	if bg == 0 {
		e = 1
		f = 15
		goto a
	}
	f3 = 15
	ry = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[310])))
	bI = Fn9761(m, bg, f4)
	a = m.M
	if bI == 0 {
		bT = f3
		bU = bg
		goto k
	}
	f5 = 0
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[280])))
	rB = m.Env.PyDict_SetItem(m, rA, f4, bI)
	a = m.M
	if rB < f5 {
		bt = f3
		bu = bg
		bv = f5
		bw = bI
		goto j
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < f6 {
		goto M
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = f7
	if f7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
M:
	f8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f8 {
		goto N
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = f9
	if f9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
N:
	ga = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rC
	rD = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[311])))
	bh = Fn9760(m, rD, v+48, 1)
	a = m.M
	if bh == 0 {
		e = 1
		f = 16
		goto a
	}
	gb = 16
	rE = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[312])))
	bJ = Fn9761(m, bh, gc)
	a = m.M
	if bJ == 0 {
		bT = gb
		bU = bh
		goto k
	}
	gd = 0
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[280])))
	rH = m.Env.PyDict_SetItem(m, rG, gc, bJ)
	a = m.M
	if rH < gd {
		bt = gb
		bu = bh
		bv = gd
		bw = bJ
		goto j
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ge {
		goto O
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gf
	if gf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
O:
	gg = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gg {
		goto P
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gh
	if gh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
P:
	gi = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rI
	rJ = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[314])))
	bi = Fn9760(m, rJ, v+48, 1)
	a = m.M
	if bi == 0 {
		e = 1
		f = 17
		goto a
	}
	gj = 17
	rK = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[313])))
	bK = Fn9761(m, bi, gk)
	a = m.M
	if bK == 0 {
		bT = gj
		bU = bi
		goto k
	}
	gl = 0
	rL = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[280])))
	rN = m.Env.PyDict_SetItem(m, rM, gk, bK)
	a = m.M
	if rN < gl {
		bt = gj
		bu = bi
		bv = gl
		bw = bK
		goto j
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gm {
		goto Q
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gn
	if gn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
Q:
	gp = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gp {
		goto R
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gq
	if gq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
R:
	gr = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rO
	rP = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[311])))
	bj = Fn9760(m, rP, v+48, 1)
	a = m.M
	if bj == 0 {
		e = 1
		f = 18
		goto a
	}
	gs = 18
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[315])))
	bL = Fn9761(m, bj, rR)
	a = m.M
	if bL == 0 {
		bT = gs
		bU = bj
		goto k
	}
	gt = 0
	gu = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[280])))
	rT = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[316])))
	rU = m.Env.PyDict_SetItem(m, rS, rT, bL)
	a = m.M
	if rU < gt {
		bt = gs
		bu = bj
		bv = gt
		bw = bL
		goto j
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gv {
		goto S
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gw
	if gw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
S:
	gx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gx {
		goto T
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gy
	if gy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
T:
	gz = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = rV
	rW = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[318])))
	bk = Fn9760(m, rW, v+48, 1)
	a = m.M
	if bk == 0 {
		e = 1
		f = 19
		goto a
	}
	gA = 19
	rX = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[317])))
	bM = Fn9761(m, bk, gB)
	a = m.M
	if bM == 0 {
		bT = gA
		bU = bk
		goto k
	}
	gC = 0
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[280])))
	r0 = m.Env.PyDict_SetItem(m, rZ, gB, bM)
	a = m.M
	if r0 < gC {
		bt = gA
		bu = bk
		bv = gC
		bw = bM
		goto j
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gD {
		goto U
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gE
	if gE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
U:
	gF = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gF {
		goto V
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gG
	if gG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
V:
	r1 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[316])))
	at = Fn9762(m, r2)
	a = m.M
	if at == 0 {
		e = 1
		f = 20
		goto a
	}
	r3 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[319])))
	r4 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(r4)+72))
	if gI == 0 {
		goto ce
	}
	r5 = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, at, gH)
	a = m.M
	bl = r5
cf:
	if bl != 0 {
		goto cg
	}
	bc = 20
	bd = at
	be = 0
	goto i
ce:
	r6 = m.Env.PyObject_GetAttr(m, at, gH)
	a = m.M
	bl = r6
	goto cf
cg:
	gJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gJ {
		goto W
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gK
	if gK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
W:
	gL = 0
	gM = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[280])))
	r8 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[319])))
	r9 = m.Env.PyDict_SetItem(m, r7, r8, bl)
	a = m.M
	if !(gL <= r9) {
		E = 20
		F = bl
		G = gL
		H = 0
		goto g
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gN {
		goto X
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gO
	if gO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
X:
	d6 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[280])))
	sb = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[320])))
	sc = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[321])))
	sd = m.Env.PyDict_SetItem(m, sa, sb, sc)
	a = m.M
	if !(0 <= sd) {
		e = 1
		f = 22
		goto a
	}
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[305])))
	au = Fn9762(m, sf)
	a = m.M
	if au == 0 {
		goto D
	}
	sg = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[322])))
	sh = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(sh)+72))
	if gQ == 0 {
		goto ch
	}
	si = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, au, gP)
	a = m.M
	bN = si
ci:
	if bN != 0 {
		goto cj
	}
	ph = 26
	pi = 0
	pj = au
ck:
	pk = 0
	dB = ph
	dC = pi
	dD = pk
	dE = pj
	dF = pk
	goto z
ch:
	sj = m.Env.PyObject_GetAttr(m, au, gP)
	a = m.M
	bN = sj
	goto ci
cl:
	pl = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < pl {
		goto h
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = pm
	if pm != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto h
cj:
	gR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gR {
		goto Y
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gS
	if gS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = 0
	sk = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = sl
	bO = Fn9763(m, bN, v+52, -2147483647)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gT {
		goto Z
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gU
	if gU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
Z:
	if bO == 0 {
		goto D
	}
	gV = 0
	gW = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[280])))
	sn = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[324])))
	so = m.Env.PyDict_SetItem(m, sm, sn, bO)
	a = m.M
	if !(gV <= so) {
		E = 26
		F = bO
		G = gV
		H = 0
		goto g
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gX {
		goto aa
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gY
	if gY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aa:
	b4 = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[325])))
	sq = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[326])))
	sr = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[280])))
	ss = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[327])))
	bm = Fn9764(m, b4+764032, sp, sq, sr, ss)
	a = m.M
	if bm == 0 {
		e = 1
		f = 29
		goto a
	}
	st = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	gZ = 0
	g0 = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[280])))
	sv = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[325])))
	sw = m.Env.PyDict_SetItem(m, su, sv, bm)
	a = m.M
	if !(gZ <= sw) {
		E = 29
		F = bm
		G = gZ
		H = 0
		goto g
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g1 {
		goto ab
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g2
	if g2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ab:
	b5 = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[328])))
	sy = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[326])))
	sz = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[280])))
	sA = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[329])))
	av = Fn9764(m, b5+764048, sx, sy, sz, sA)
	a = m.M
	if av == 0 {
		e = 1
		f = 39
		goto a
	}
	sB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	sC = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(av)+64)) = d7
	g3 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < g3 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = g3 + 1
cm:
	g4 = 0
	g5 = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[280])))
	sE = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[328])))
	sF = m.Env.PyDict_SetItem(m, sD, sE, av)
	a = m.M
	if !(g4 <= sF) {
		E = 39
		F = av
		G = g4
		H = 0
		goto g
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < g6 {
		goto ac
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = g7
	if g7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ac:
	b6 = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[331])))
	sH = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[326])))
	sI = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[280])))
	sJ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[332])))
	bn = Fn9764(m, b6+764064, sG, sH, sI, sJ)
	a = m.M
	if bn == 0 {
		e = 1
		f = 73
		goto a
	}
	sK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	g8 = 0
	g9 = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[280])))
	sM = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[331])))
	sN = m.Env.PyDict_SetItem(m, sL, sM, bn)
	a = m.M
	if !(g8 <= sN) {
		E = 73
		F = bn
		G = g8
		H = 0
		goto g
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ha {
		goto ad
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hb
	if hb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ad:
	b7 = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[333])))
	sP = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[326])))
	sQ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[280])))
	sR = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[334])))
	bo = Fn9764(m, b7+764080, sO, sP, sQ, sR)
	a = m.M
	if bo == 0 {
		e = 1
		f = 99
		goto a
	}
	sS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	hc = 0
	hd = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[280])))
	sU = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[333])))
	sV = m.Env.PyDict_SetItem(m, sT, sU, bo)
	a = m.M
	if !(hc <= sV) {
		E = 99
		F = bo
		G = hc
		H = 0
		goto g
	}
	he = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < he {
		goto ae
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hf
	if hf != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ae:
	b8 = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[335])))
	sX = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[326])))
	sY = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[280])))
	sZ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[336])))
	bp = Fn9764(m, b8+764096, sW, sX, sY, sZ)
	a = m.M
	if bp == 0 {
		e = 1
		f = 110
		goto a
	}
	s0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	hg = 0
	hh = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[280])))
	s2 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[335])))
	s3 = m.Env.PyDict_SetItem(m, s1, s2, bp)
	a = m.M
	if !(hg <= s3) {
		E = 110
		F = bp
		G = hg
		H = 0
		goto g
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hi {
		goto af
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hj
	if hj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
af:
	hk = 0
	dx = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[283])))
	hl = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[301])))
	s5 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[326])))
	s6 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[337])))
	b = Fn9765(m, hk, s4, hl, hl, s5, s6)
	a = m.M
	if b == 0 {
		e = 1
		f = 141
		goto a
	}
	dy = 156
	b9 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[338])))
	s8 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[326])))
	s9 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[280])))
	ta = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[339])))
	J = Fn9764(m, b9+764112, s7, s8, s9, ta)
	a = m.M
	if J == 0 {
		E = dy
		F = b
		G = hk
		H = 0
		goto g
	}
	tb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	dz = 0
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[340])))
	hm = m.Env.PyObject_CallObject(m, td, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = hm
	if hm == dz {
		E = dy
		F = b
		G = dz
		H = J
		goto g
	}
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[313])))
	hn = Fn9762(m, tf)
	a = m.M
	if hn == 0 {
		E = dy
		F = b
		G = dz
		H = J
		goto g
	}
	tg = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(tg)+8)) = hn
	th = m.G2
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = th + 5513
	ti = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tj = m.G9
	tk = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[341])))
	if ti != tj {
		goto cn
	}
	tl = m.Env.PyDict_SetItem(m, b, ho, J)
	a = m.M
	hp = tl
co:
	hq = 0
	if hp < hq {
		E = dy
		F = b
		G = hq
		H = J
		goto g
	}
	hr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hr {
		goto ag
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hs
	if hs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	ht = 168
	ca = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[342])))
	to = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[326])))
	tp = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[280])))
	tq = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[343])))
	aw = Fn9764(m, ca+764128, tn, to, tp, tq)
	a = m.M
	if aw == 0 {
		k = ht
		goto b
	}
	tr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	ts = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tt = m.G9
	tu = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[344])))
	if ts != tt {
		goto cp
	}
	tv = m.Env.PyDict_SetItem(m, b, hu, aw)
	a = m.M
	hv = tv
cq:
	hw = 0
	if hv < hw {
		E = ht
		F = b
		G = hw
		H = aw
		goto g
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hx {
		goto ah
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hy
	if hy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ah:
	hz = 173
	cb = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[345])))
	ty = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[326])))
	tz = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[280])))
	tA = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[346])))
	S = Fn9764(m, cb+764144, tx, ty, tz, tA)
	a = m.M
	if S == 0 {
		k = hz
		goto b
	}
	tB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	tC = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = d8
	hA = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < hA {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = hA + 1
cr:
	tD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tE = m.G9
	tF = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[348])))
	if tD != tE {
		goto cs
	}
	tG = m.Env.PyDict_SetItem(m, b, hB, S)
	a = m.M
	hC = tG
ct:
	hD = 0
	if hC < hD {
		E = hz
		F = b
		G = hD
		H = S
		goto g
	}
	hE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hE {
		goto ai
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hF
	if hF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	hG = 197
	cc = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[349])))
	tJ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[326])))
	tK = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[280])))
	tL = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[350])))
	ax = Fn9764(m, cc+764160, tI, tJ, tK, tL)
	a = m.M
	if ax == 0 {
		k = hG
		goto b
	}
	tM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	tN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tO = m.G9
	tP = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[351])))
	if tN != tO {
		goto cu
	}
	tQ = m.Env.PyDict_SetItem(m, b, hH, ax)
	a = m.M
	hI = tQ
cv:
	hJ = 0
	if hI < hJ {
		g = hG
		h = hJ
		i = b
		j = ax
		goto c
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hK {
		goto aj
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hL
	if hL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aj:
	hM = 202
	cd = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[352])))
	tT = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[326])))
	tU = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[280])))
	tV = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[353])))
	T = Fn9764(m, cd+764176, tS, tT, tU, tV)
	a = m.M
	if T == 0 {
		k = hM
		goto b
	}
	tW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	tX = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = d9
	hN = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < hN {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = hN + 1
cw:
	tY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tZ = m.G9
	t0 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[355])))
	if tY != tZ {
		goto cx
	}
	t1 = m.Env.PyDict_SetItem(m, b, hO, T)
	a = m.M
	hP = t1
cy:
	hQ = 0
	if hP < hQ {
		g = hM
		h = hQ
		i = b
		j = T
		goto c
	}
	hR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hR {
		goto ak
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hS
	if hS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ak:
	hT = 217
	ce = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[356])))
	t4 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[326])))
	t5 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[280])))
	t6 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[357])))
	ay = Fn9764(m, ce+764192, t3, t4, t5, t6)
	a = m.M
	if ay == 0 {
		k = hT
		goto b
	}
	t7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t9 = m.G9
	ua = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[358])))
	if t8 != t9 {
		goto cz
	}
	ub = m.Env.PyDict_SetItem(m, b, hU, ay)
	a = m.M
	hV = ub
cA:
	hW = 0
	if hV < hW {
		g = hT
		h = hW
		i = b
		j = ay
		goto c
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hX {
		goto al
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hY
	if hY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
al:
	hZ = 224
	cf = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[359])))
	ue = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[326])))
	uf = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[280])))
	ug = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[360])))
	az = Fn9764(m, cf+764208, ud, ue, uf, ug)
	a = m.M
	if az == 0 {
		k = hZ
		goto b
	}
	uh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	ui = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uj = m.G9
	uk = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[361])))
	if ui != uj {
		goto cB
	}
	ul = m.Env.PyDict_SetItem(m, b, h0, az)
	a = m.M
	h1 = ul
cC:
	h2 = 0
	if h1 < h2 {
		g = hZ
		h = h2
		i = b
		j = az
		goto c
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h3 {
		goto am
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h4
	if h4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
am:
	h5 = 227
	cg = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[362])))
	uo = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[326])))
	up = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[280])))
	uq = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[363])))
	aA = Fn9764(m, cg+764224, un, uo, up, uq)
	a = m.M
	if aA == 0 {
		k = h5
		goto b
	}
	ur = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	us = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ut = m.G9
	uu = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[364])))
	if us != ut {
		goto cD
	}
	uv = m.Env.PyDict_SetItem(m, b, h6, aA)
	a = m.M
	h7 = uv
cE:
	h8 = 0
	if h7 < h8 {
		g = h5
		h = h8
		i = b
		j = aA
		goto c
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h9 {
		goto an
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ia
	if ia != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
an:
	ib = 233
	ch = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[365])))
	uy = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[326])))
	uz = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[280])))
	uA = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[366])))
	aB = Fn9764(m, ch+764240, ux, uy, uz, uA)
	a = m.M
	if aB == 0 {
		k = ib
		goto b
	}
	uB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	uC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uD = m.G9
	uE = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[367])))
	if uC != uD {
		goto cF
	}
	uF = m.Env.PyDict_SetItem(m, b, ic, aB)
	a = m.M
	id = uF
cG:
	ie = 0
	if id < ie {
		g = ib
		h = ie
		i = b
		j = aB
		goto c
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ig {
		goto ao
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ih
	if ih != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ao:
	ii = 249
	ci = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[368])))
	uI = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[326])))
	uJ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[280])))
	uK = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[369])))
	U = Fn9764(m, ci+764256, uH, uI, uJ, uK)
	a = m.M
	if U == 0 {
		k = ii
		goto b
	}
	uL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	uM = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = ea
	ij = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < ij {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = ij + 1
cH:
	uN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uO = m.G9
	uP = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[371])))
	if uN != uO {
		goto cI
	}
	uQ = m.Env.PyDict_SetItem(m, b, ik, U)
	a = m.M
	il = uQ
cJ:
	im = 0
	if il < im {
		g = ii
		h = im
		i = b
		j = U
		goto c
	}
	in = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < in {
		goto ap
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = io
	if io != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ap:
	ip = 343
	cj = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[372])))
	uT = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[326])))
	uU = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[280])))
	uV = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[373])))
	V = Fn9764(m, cj+764272, uS, uT, uU, uV)
	a = m.M
	if V == 0 {
		k = ip
		goto b
	}
	uW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	uX = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(V)+64)) = eb
	iq = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < iq {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = iq + 1
cK:
	uY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uZ = m.G9
	u0 = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[375])))
	if uY != uZ {
		goto cL
	}
	u1 = m.Env.PyDict_SetItem(m, b, ir, V)
	a = m.M
	is = u1
cM:
	it = 0
	if is < it {
		g = ip
		h = it
		i = b
		j = V
		goto c
	}
	iu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iu {
		goto aq
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iv
	if iv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aq:
	iw = 363
	ck = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[376])))
	u4 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[326])))
	u5 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[280])))
	u6 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[377])))
	aC = Fn9764(m, ck+764288, u3, u4, u5, u6)
	a = m.M
	if aC == 0 {
		k = iw
		goto b
	}
	u7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u9 = m.G9
	va = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[378])))
	if u8 != u9 {
		goto cN
	}
	vb = m.Env.PyDict_SetItem(m, b, ix, aC)
	a = m.M
	iy = vb
cO:
	iz = 0
	if iy < iz {
		g = iw
		h = iz
		i = b
		j = aC
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iA {
		goto ar
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iB
	if iB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ar:
	iC = 410
	cl = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[379])))
	ve = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[326])))
	vf = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[280])))
	vg = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[380])))
	aD = Fn9764(m, cl+764304, vd, ve, vf, vg)
	a = m.M
	if aD == 0 {
		k = iC
		goto b
	}
	vh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	vi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vj = m.G9
	vk = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[381])))
	if vi != vj {
		goto cP
	}
	vl = m.Env.PyDict_SetItem(m, b, iD, aD)
	a = m.M
	iE = vl
cQ:
	iF = 0
	if iE < iF {
		g = iC
		h = iF
		i = b
		j = aD
		goto c
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iG {
		goto as
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iH
	if iH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
as:
	iI = 418
	cm = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[382])))
	vo = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[326])))
	vp = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[280])))
	vq = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[383])))
	aE = Fn9764(m, cm+764320, vn, vo, vp, vq)
	a = m.M
	if aE == 0 {
		k = iI
		goto b
	}
	vr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	vs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vt = m.G9
	vu = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[384])))
	if vs != vt {
		goto cR
	}
	vv = m.Env.PyDict_SetItem(m, b, iJ, aE)
	a = m.M
	iK = vv
cS:
	iL = 0
	if iK < iL {
		g = iI
		h = iL
		i = b
		j = aE
		goto c
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iM {
		goto at
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iN
	if iN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
at:
	iO = 422
	cn = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[385])))
	vy = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[326])))
	vz = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[280])))
	vA = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[386])))
	aF = Fn9764(m, cn+764336, vx, vy, vz, vA)
	a = m.M
	if aF == 0 {
		k = iO
		goto b
	}
	vB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	vC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vD = m.G9
	vE = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[387])))
	if vC != vD {
		goto cT
	}
	vF = m.Env.PyDict_SetItem(m, b, iP, aF)
	a = m.M
	iQ = vF
cU:
	iR = 0
	if iQ < iR {
		g = iO
		h = iR
		i = b
		j = aF
		goto c
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iS {
		goto au
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iT
	if iT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
au:
	iU = 433
	co = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[388])))
	vI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[326])))
	vJ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[280])))
	vK = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[389])))
	aG = Fn9764(m, co+764352, vH, vI, vJ, vK)
	a = m.M
	if aG == 0 {
		k = iU
		goto b
	}
	vL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	vM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vN = m.G9
	vO = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[390])))
	if vM != vN {
		goto cV
	}
	vP = m.Env.PyDict_SetItem(m, b, iV, aG)
	a = m.M
	iW = vP
cW:
	iX = 0
	if iW < iX {
		g = iU
		h = iX
		i = b
		j = aG
		goto c
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iY {
		goto av
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iZ
	if iZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
av:
	i0 = 451
	cp = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[391])))
	vS = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[326])))
	vT = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[280])))
	vU = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[392])))
	aH = Fn9764(m, cp+764368, vR, vS, vT, vU)
	a = m.M
	if aH == 0 {
		k = i0
		goto b
	}
	vV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	vW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vX = m.G9
	vY = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[393])))
	if vW != vX {
		goto cX
	}
	vZ = m.Env.PyDict_SetItem(m, b, i1, aH)
	a = m.M
	i2 = vZ
cY:
	i3 = 0
	if i2 < i3 {
		g = i0
		h = i3
		i = b
		j = aH
		goto c
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < i4 {
		goto aw
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = i5
	if i5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aw:
	i6 = 463
	cq = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[394])))
	v2 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[326])))
	v3 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[280])))
	v4 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[395])))
	aI = Fn9764(m, cq+764384, v1, v2, v3, v4)
	a = m.M
	if aI == 0 {
		k = i6
		goto b
	}
	v5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	v6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v7 = m.G9
	v8 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[396])))
	if v6 != v7 {
		goto cZ
	}
	v9 = m.Env.PyDict_SetItem(m, b, i7, aI)
	a = m.M
	i8 = v9
c0:
	i9 = 0
	if i8 < i9 {
		g = i6
		h = i9
		i = b
		j = aI
		goto c
	}
	ja = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ja {
		goto ax
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jb
	if jb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ax:
	jc = 470
	cr = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[397])))
	wc = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[326])))
	wd = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[280])))
	we = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[398])))
	aJ = Fn9764(m, cr+764400, wb, wc, wd, we)
	a = m.M
	if aJ == 0 {
		k = jc
		goto b
	}
	wf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	wg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wh = m.G9
	wi = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[399])))
	if wg != wh {
		goto c1
	}
	wj = m.Env.PyDict_SetItem(m, b, jd, aJ)
	a = m.M
	je = wj
c2:
	jf = 0
	if je < jf {
		g = jc
		h = jf
		i = b
		j = aJ
		goto c
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jg {
		goto ay
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jh
	if jh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ay:
	ji = 474
	cs = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[400])))
	wm = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[326])))
	wn = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[280])))
	wo = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[401])))
	aK = Fn9764(m, cs+764416, wl, wm, wn, wo)
	a = m.M
	if aK == 0 {
		k = ji
		goto b
	}
	wp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	wq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wr = m.G9
	ws = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[402])))
	if wq != wr {
		goto c3
	}
	wt = m.Env.PyDict_SetItem(m, b, jj, aK)
	a = m.M
	jk = wt
c4:
	jl = 0
	if jk < jl {
		g = ji
		h = jl
		i = b
		j = aK
		goto c
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jm {
		goto az
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jn
	if jn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
az:
	jo = 484
	ct = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[403])))
	ww = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[326])))
	wx = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[280])))
	wy = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[404])))
	aL = Fn9764(m, ct+764432, wv, ww, wx, wy)
	a = m.M
	if aL == 0 {
		k = jo
		goto b
	}
	wz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	wA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wB = m.G9
	wC = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[405])))
	if wA != wB {
		goto c5
	}
	wD = m.Env.PyDict_SetItem(m, b, jp, aL)
	a = m.M
	jq = wD
c6:
	jr = 0
	if jq < jr {
		g = jo
		h = jr
		i = b
		j = aL
		goto c
	}
	js = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < js {
		goto aA
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jt
	if jt != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aA:
	ju = 495
	cu = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[406])))
	wG = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[326])))
	wH = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[280])))
	wI = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[407])))
	aM = Fn9764(m, cu+764448, wF, wG, wH, wI)
	a = m.M
	if aM == 0 {
		k = ju
		goto b
	}
	wJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	wK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wL = m.G9
	wM = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[408])))
	if wK != wL {
		goto c7
	}
	wN = m.Env.PyDict_SetItem(m, b, jv, aM)
	a = m.M
	jw = wN
c8:
	jx = 0
	if jw < jx {
		g = ju
		h = jx
		i = b
		j = aM
		goto c
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jy {
		goto aB
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jz
	if jz != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aB:
	jA = 506
	cv = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[409])))
	wQ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[326])))
	wR = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[280])))
	wS = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[410])))
	W = Fn9764(m, cv+764464, wP, wQ, wR, wS)
	a = m.M
	if W == 0 {
		k = jA
		goto b
	}
	wT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	wU = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(W)+64)) = ec
	jB = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < jB {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = jB + 1
c9:
	wV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wW = m.G9
	wX = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[411])))
	if wV != wW {
		goto da
	}
	wY = m.Env.PyDict_SetItem(m, b, jC, W)
	a = m.M
	jD = wY
db:
	jE = 0
	if jD < jE {
		g = jA
		h = jE
		i = b
		j = W
		goto c
	}
	jF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jF {
		goto aC
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jG
	if jG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aC:
	jH = 523
	cw = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[412])))
	w1 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[326])))
	w2 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[280])))
	w3 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[413])))
	aN = Fn9764(m, cw+764480, w0, w1, w2, w3)
	a = m.M
	if aN == 0 {
		k = jH
		goto b
	}
	w4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w6 = m.G9
	w7 = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[414])))
	if w5 != w6 {
		goto dc
	}
	w8 = m.Env.PyDict_SetItem(m, b, jI, aN)
	a = m.M
	jJ = w8
dd:
	jK = 0
	if jJ < jK {
		g = jH
		h = jK
		i = b
		j = aN
		goto c
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jL {
		goto aD
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jM
	if jM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aD:
	jN = 530
	cx = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[415])))
	xb = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[326])))
	xc = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[280])))
	xd = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[416])))
	aO = Fn9764(m, cx+764496, xa, xb, xc, xd)
	a = m.M
	if aO == 0 {
		k = jN
		goto b
	}
	xe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	xf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xg = m.G9
	xh = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[417])))
	if xf != xg {
		goto de
	}
	xi = m.Env.PyDict_SetItem(m, b, jO, aO)
	a = m.M
	jP = xi
df:
	jQ = 0
	if jP < jQ {
		g = jN
		h = jQ
		i = b
		j = aO
		goto c
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jR {
		goto aE
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jS
	if jS != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aE:
	jT = 541
	cy = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[418])))
	xl = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[326])))
	xm = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[280])))
	xn = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[419])))
	X = Fn9764(m, cy+764512, xk, xl, xm, xn)
	a = m.M
	if X == 0 {
		k = jT
		goto b
	}
	xo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	xp = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = ed
	jU = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < jU {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = jU + 1
dg:
	xq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xr = m.G9
	xs = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[420])))
	if xq != xr {
		goto dh
	}
	xt = m.Env.PyDict_SetItem(m, b, jV, X)
	a = m.M
	jW = xt
di:
	jX = 0
	if jW < jX {
		g = jT
		h = jX
		i = b
		j = X
		goto c
	}
	jY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jY {
		goto aF
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jZ
	if jZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aF:
	j0 = 559
	cz = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[421])))
	xw = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[326])))
	xx = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[280])))
	xy = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[422])))
	aP = Fn9764(m, cz+764528, xv, xw, xx, xy)
	a = m.M
	if aP == 0 {
		k = j0
		goto b
	}
	xz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	xA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xB = m.G9
	xC = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[423])))
	if xA != xB {
		goto dj
	}
	xD = m.Env.PyDict_SetItem(m, b, j1, aP)
	a = m.M
	j2 = xD
dk:
	j3 = 0
	if j2 < j3 {
		g = j0
		h = j3
		i = b
		j = aP
		goto c
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < j4 {
		goto aG
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = j5
	if j5 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aG:
	j6 = 589
	cA = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[424])))
	xG = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[326])))
	xH = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[280])))
	xI = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[425])))
	aQ = Fn9764(m, cA+764544, xF, xG, xH, xI)
	a = m.M
	if aQ == 0 {
		k = j6
		goto b
	}
	xJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	xK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xL = m.G9
	xM = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[426])))
	if xK != xL {
		goto dl
	}
	xN = m.Env.PyDict_SetItem(m, b, j7, aQ)
	a = m.M
	j8 = xN
dm:
	j9 = 0
	if j8 < j9 {
		g = j6
		h = j9
		i = b
		j = aQ
		goto c
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ka {
		goto aH
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kb
	if kb != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aH:
	kc = 608
	cB = m.G1
	xP = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[427])))
	xQ = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[326])))
	xR = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[280])))
	xS = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[428])))
	aR = Fn9764(m, cB+764560, xP, xQ, xR, xS)
	a = m.M
	if aR == 0 {
		k = kc
		goto b
	}
	xT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	xU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xV = m.G9
	xW = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[429])))
	if xU != xV {
		goto dn
	}
	xX = m.Env.PyDict_SetItem(m, b, kd, aR)
	a = m.M
	ke = xX
do:
	kf = 0
	if ke < kf {
		g = kc
		h = kf
		i = b
		j = aR
		goto c
	}
	kg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kg {
		goto aI
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kh
	if kh != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aI:
	ki = 632
	cC = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[430])))
	x0 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[326])))
	x1 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[280])))
	x2 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[431])))
	aS = Fn9764(m, cC+764576, xZ, x0, x1, x2)
	a = m.M
	if aS == 0 {
		k = ki
		goto b
	}
	x3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	x4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x5 = m.G9
	x6 = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[432])))
	if x4 != x5 {
		goto dp
	}
	x7 = m.Env.PyDict_SetItem(m, b, kj, aS)
	a = m.M
	kk = x7
dq:
	kl = 0
	if kk < kl {
		g = ki
		h = kl
		i = b
		j = aS
		goto c
	}
	km = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < km {
		goto aJ
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kn
	if kn != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aJ:
	ko = 641
	cD = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[433])))
	ya = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[326])))
	yb = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[280])))
	yc = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[434])))
	aT = Fn9764(m, cD+764592, x9, ya, yb, yc)
	a = m.M
	if aT == 0 {
		k = ko
		goto b
	}
	yd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	ye = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yf = m.G9
	yg = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[435])))
	if ye != yf {
		goto dr
	}
	yh = m.Env.PyDict_SetItem(m, b, kp, aT)
	a = m.M
	kq = yh
ds:
	kr = 0
	if kq < kr {
		g = ko
		h = kr
		i = b
		j = aT
		goto c
	}
	ks = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ks {
		goto aK
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kt
	if kt != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aK:
	ku = 650
	cE = m.G1
	yj = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[436])))
	yk = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[326])))
	yl = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[280])))
	ym = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[437])))
	aU = Fn9764(m, cE+764608, yj, yk, yl, ym)
	a = m.M
	if aU == 0 {
		k = ku
		goto b
	}
	yn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	yo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yp = m.G9
	yq = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[438])))
	if yo != yp {
		goto dt
	}
	yr = m.Env.PyDict_SetItem(m, b, kv, aU)
	a = m.M
	kw = yr
du:
	kx = 0
	if kw < kx {
		g = ku
		h = kx
		i = b
		j = aU
		goto c
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ky {
		goto aL
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kz
	if kz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aL:
	kA = 659
	cF = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[439])))
	yu = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[326])))
	yv = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[280])))
	yw = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[440])))
	aV = Fn9764(m, cF+764624, yt, yu, yv, yw)
	a = m.M
	if aV == 0 {
		k = kA
		goto b
	}
	yx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	yy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yz = m.G9
	yA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[441])))
	if yy != yz {
		goto dv
	}
	yB = m.Env.PyDict_SetItem(m, b, kB, aV)
	a = m.M
	kC = yB
dw:
	kD = 0
	if kC < kD {
		g = kA
		h = kD
		i = b
		j = aV
		goto c
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kE {
		goto aM
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kF
	if kF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aM:
	kG = 668
	cG = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[442])))
	yE = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[326])))
	yF = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[280])))
	yG = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[443])))
	aW = Fn9764(m, cG+764640, yD, yE, yF, yG)
	a = m.M
	if aW == 0 {
		k = kG
		goto b
	}
	yH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	yI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yJ = m.G9
	yK = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[444])))
	if yI != yJ {
		goto dx
	}
	yL = m.Env.PyDict_SetItem(m, b, kH, aW)
	a = m.M
	kI = yL
dy:
	kJ = 0
	if kI < kJ {
		g = kG
		h = kJ
		i = b
		j = aW
		goto c
	}
	kK = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kK {
		goto aN
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kL
	if kL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aN:
	kM = 689
	cH = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[445])))
	yO = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[326])))
	yP = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[280])))
	yQ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[446])))
	Y = Fn9764(m, cH+764656, yN, yO, yP, yQ)
	a = m.M
	if Y == 0 {
		k = kM
		goto b
	}
	yR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	yS = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = ee
	kN = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < kN {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = kN + 1
dz:
	yT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yU = m.G9
	yV = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[448])))
	if yT != yU {
		goto dA
	}
	yW = m.Env.PyDict_SetItem(m, b, kO, Y)
	a = m.M
	kP = yW
dB:
	kQ = 0
	if kP < kQ {
		g = kM
		h = kQ
		i = b
		j = Y
		goto c
	}
	kR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kR {
		goto aO
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kS
	if kS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aO:
	kT = 711
	cI = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[449])))
	yZ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[326])))
	y0 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[280])))
	y1 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[450])))
	Z = Fn9764(m, cI+764672, yY, yZ, y0, y1)
	a = m.M
	if Z == 0 {
		k = kT
		goto b
	}
	y2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	y3 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = ef
	kU = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < kU {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = kU + 1
dC:
	y4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y5 = m.G9
	y6 = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[451])))
	if y4 != y5 {
		goto dD
	}
	y7 = m.Env.PyDict_SetItem(m, b, kV, Z)
	a = m.M
	kW = y7
dE:
	kX = 0
	if kW < kX {
		g = kT
		h = kX
		i = b
		j = Z
		goto c
	}
	kY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kY {
		goto aP
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kZ
	if kZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aP:
	k0 = 745
	cJ = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[452])))
	za = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[326])))
	zb = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[280])))
	zc = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[453])))
	aa = Fn9764(m, cJ+764688, y9, za, zb, zc)
	a = m.M
	if aa == 0 {
		k = k0
		goto b
	}
	zd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	ze = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = eg
	k1 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < k1 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = k1 + 1
dF:
	zf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zg = m.G9
	zh = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[455])))
	if zf != zg {
		goto dG
	}
	zi = m.Env.PyDict_SetItem(m, b, k2, aa)
	a = m.M
	k3 = zi
dH:
	k4 = 0
	if k3 < k4 {
		g = k0
		h = k4
		i = b
		j = aa
		goto c
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < k5 {
		goto aQ
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = k6
	if k6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aQ:
	k7 = 796
	cK = m.G1
	zk = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[456])))
	zl = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[326])))
	zm = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[280])))
	zn = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[457])))
	ab = Fn9764(m, cK+764704, zk, zl, zm, zn)
	a = m.M
	if ab == 0 {
		k = k7
		goto b
	}
	zo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	zp = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = eh
	k8 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < k8 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = k8 + 1
dI:
	zq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zr = m.G9
	zs = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[459])))
	if zq != zr {
		goto dJ
	}
	zt = m.Env.PyDict_SetItem(m, b, k9, ab)
	a = m.M
	la = zt
dK:
	lb = 0
	if la < lb {
		g = k7
		h = lb
		i = b
		j = ab
		goto c
	}
	lc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lc {
		goto aR
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ld
	if ld != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aR:
	le = 818
	cL = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[460])))
	zw = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[326])))
	zx = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[280])))
	zy = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[461])))
	ac = Fn9764(m, cL+764720, zv, zw, zx, zy)
	a = m.M
	if ac == 0 {
		k = le
		goto b
	}
	zz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	zA = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = ei
	lf = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < lf {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = lf + 1
dL:
	zB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zC = m.G9
	zD = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[463])))
	if zB != zC {
		goto dM
	}
	zE = m.Env.PyDict_SetItem(m, b, lg, ac)
	a = m.M
	lh = zE
dN:
	li = 0
	if lh < li {
		g = le
		h = li
		i = b
		j = ac
		goto c
	}
	lj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < lj {
		goto aS
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = lk
	if lk != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aS:
	ll = 850
	cM = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[464])))
	zH = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[326])))
	zI = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[280])))
	zJ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[465])))
	ad = Fn9764(m, cM+764736, zG, zH, zI, zJ)
	a = m.M
	if ad == 0 {
		k = ll
		goto b
	}
	zK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	zL = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = ej
	lm = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < lm {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = lm + 1
dO:
	zM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zN = m.G9
	zO = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[466])))
	if zM != zN {
		goto dP
	}
	zP = m.Env.PyDict_SetItem(m, b, ln, ad)
	a = m.M
	lo = zP
dQ:
	lp = 0
	if lo < lp {
		g = ll
		h = lp
		i = b
		j = ad
		goto c
	}
	lq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lq {
		goto aT
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lr
	if lr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aT:
	ls = 866
	cN = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[467])))
	zS = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[326])))
	zT = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[280])))
	zU = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[468])))
	ae = Fn9764(m, cN+764752, zR, zS, zT, zU)
	a = m.M
	if ae == 0 {
		k = ls
		goto b
	}
	zV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	zW = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = ek
	lt = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < lt {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = lt + 1
dR:
	zX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zY = m.G9
	zZ = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[469])))
	if zX != zY {
		goto dS
	}
	z0 = m.Env.PyDict_SetItem(m, b, lu, ae)
	a = m.M
	lv = z0
dT:
	lw = 0
	if lv < lw {
		g = ls
		h = lw
		i = b
		j = ae
		goto c
	}
	lx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < lx {
		goto aU
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ly
	if ly != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aU:
	lz = 879
	cO = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[470])))
	z3 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[326])))
	z4 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[280])))
	z5 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[471])))
	aX = Fn9764(m, cO+764768, z2, z3, z4, z5)
	a = m.M
	if aX == 0 {
		k = lz
		goto b
	}
	z6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	z7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z8 = m.G9
	z9 = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[472])))
	if z7 != z8 {
		goto dU
	}
	Aa = m.Env.PyDict_SetItem(m, b, lA, aX)
	a = m.M
	lB = Aa
dV:
	lC = 0
	if lB < lC {
		g = lz
		h = lC
		i = b
		j = aX
		goto c
	}
	lD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < lD {
		goto aV
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = lE
	if lE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aV:
	lF = 925
	cP = m.G1
	Ac = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[473])))
	Ad = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[326])))
	Ae = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[280])))
	Af = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[474])))
	af = Fn9764(m, cP+764784, Ac, Ad, Ae, Af)
	a = m.M
	if af == 0 {
		k = lF
		goto b
	}
	Ag = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	Ah = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = el
	lG = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < lG {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = lG + 1
dW:
	Ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Aj = m.G9
	Ak = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[475])))
	if Ai != Aj {
		goto dX
	}
	Al = m.Env.PyDict_SetItem(m, b, lH, af)
	a = m.M
	lI = Al
dY:
	lJ = 0
	if lI < lJ {
		g = lF
		h = lJ
		i = b
		j = af
		goto c
	}
	lK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < lK {
		goto aW
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = lL
	if lL != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aW:
	lM = 955
	cQ = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[476])))
	Ao = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[326])))
	Ap = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[280])))
	Aq = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[477])))
	ag = Fn9764(m, cQ+764800, An, Ao, Ap, Aq)
	a = m.M
	if ag == 0 {
		k = lM
		goto b
	}
	Ar = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	As = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = em
	lN = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < lN {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = lN + 1
dZ:
	At = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Au = m.G9
	Av = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[478])))
	if At != Au {
		goto d0
	}
	Aw = m.Env.PyDict_SetItem(m, b, lO, ag)
	a = m.M
	lP = Aw
d1:
	lQ = 0
	if lP < lQ {
		g = lM
		h = lQ
		i = b
		j = ag
		goto c
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < lR {
		goto aX
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = lS
	if lS != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aX:
	lT = 973
	cR = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[479])))
	Az = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[326])))
	AA = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[280])))
	AB = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[480])))
	aY = Fn9764(m, cR+764816, Ay, Az, AA, AB)
	a = m.M
	if aY == 0 {
		k = lT
		goto b
	}
	AC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	AD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	AE = m.G9
	AF = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[481])))
	if AD != AE {
		goto d2
	}
	AG = m.Env.PyDict_SetItem(m, b, lU, aY)
	a = m.M
	lV = AG
d3:
	lW = 0
	if lV < lW {
		g = lT
		h = lW
		i = b
		j = aY
		goto c
	}
	lX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lX {
		goto aY
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lY
	if lY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aY:
	lZ = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = AI
	l1 = 986
	en = 0
	AJ = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[483])))
	bq = Fn9760(m, AJ, v+48, 1)
	a = m.M
	if bq == en {
		pn = l1
		po = en
		pp = b
		goto E
	}
	AK = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[482])))
	br = Fn9761(m, bq, AL)
	a = m.M
	if br == 0 {
		g = l1
		h = en
		i = b
		j = bq
		goto c
	}
	AM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	AN = m.G9
	AO = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[482])))
	if AM != AN {
		goto d4
	}
	AP = m.Env.PyDict_SetItem(m, b, l2, br)
	a = m.M
	l3 = AP
d5:
	l4 = 0
	if l4 <= l3 {
		goto d6
	}
	mr = 986
	ms = br
	mt = l4
	mu = b
	mv = bq
d7:
	mw = 0
	o = mr
	l = ms
	p = mt
	q = mw
	r = mu
	s = mw
	t = mv
	goto d
cn:
	tm = m.Env.PyObject_SetItem(m, b, ho, J)
	a = m.M
	hp = tm
	goto co
cp:
	tw = m.Env.PyObject_SetItem(m, b, hu, aw)
	a = m.M
	hv = tw
	goto cq
cs:
	tH = m.Env.PyObject_SetItem(m, b, hB, S)
	a = m.M
	hC = tH
	goto ct
cu:
	tR = m.Env.PyObject_SetItem(m, b, hH, ax)
	a = m.M
	hI = tR
	goto cv
cx:
	t2 = m.Env.PyObject_SetItem(m, b, hO, T)
	a = m.M
	hP = t2
	goto cy
cz:
	uc = m.Env.PyObject_SetItem(m, b, hU, ay)
	a = m.M
	hV = uc
	goto cA
cB:
	um = m.Env.PyObject_SetItem(m, b, h0, az)
	a = m.M
	h1 = um
	goto cC
cD:
	uw = m.Env.PyObject_SetItem(m, b, h6, aA)
	a = m.M
	h7 = uw
	goto cE
cF:
	uG = m.Env.PyObject_SetItem(m, b, ic, aB)
	a = m.M
	id = uG
	goto cG
cI:
	uR = m.Env.PyObject_SetItem(m, b, ik, U)
	a = m.M
	il = uR
	goto cJ
cL:
	u2 = m.Env.PyObject_SetItem(m, b, ir, V)
	a = m.M
	is = u2
	goto cM
cN:
	vc = m.Env.PyObject_SetItem(m, b, ix, aC)
	a = m.M
	iy = vc
	goto cO
cP:
	vm = m.Env.PyObject_SetItem(m, b, iD, aD)
	a = m.M
	iE = vm
	goto cQ
cR:
	vw = m.Env.PyObject_SetItem(m, b, iJ, aE)
	a = m.M
	iK = vw
	goto cS
cT:
	vG = m.Env.PyObject_SetItem(m, b, iP, aF)
	a = m.M
	iQ = vG
	goto cU
cV:
	vQ = m.Env.PyObject_SetItem(m, b, iV, aG)
	a = m.M
	iW = vQ
	goto cW
cX:
	v0 = m.Env.PyObject_SetItem(m, b, i1, aH)
	a = m.M
	i2 = v0
	goto cY
cZ:
	wa = m.Env.PyObject_SetItem(m, b, i7, aI)
	a = m.M
	i8 = wa
	goto c0
c1:
	wk = m.Env.PyObject_SetItem(m, b, jd, aJ)
	a = m.M
	je = wk
	goto c2
c3:
	wu = m.Env.PyObject_SetItem(m, b, jj, aK)
	a = m.M
	jk = wu
	goto c4
c5:
	wE = m.Env.PyObject_SetItem(m, b, jp, aL)
	a = m.M
	jq = wE
	goto c6
c7:
	wO = m.Env.PyObject_SetItem(m, b, jv, aM)
	a = m.M
	jw = wO
	goto c8
da:
	wZ = m.Env.PyObject_SetItem(m, b, jC, W)
	a = m.M
	jD = wZ
	goto db
dc:
	w9 = m.Env.PyObject_SetItem(m, b, jI, aN)
	a = m.M
	jJ = w9
	goto dd
de:
	xj = m.Env.PyObject_SetItem(m, b, jO, aO)
	a = m.M
	jP = xj
	goto df
dh:
	xu = m.Env.PyObject_SetItem(m, b, jV, X)
	a = m.M
	jW = xu
	goto di
dj:
	xE = m.Env.PyObject_SetItem(m, b, j1, aP)
	a = m.M
	j2 = xE
	goto dk
dl:
	xO = m.Env.PyObject_SetItem(m, b, j7, aQ)
	a = m.M
	j8 = xO
	goto dm
dn:
	xY = m.Env.PyObject_SetItem(m, b, kd, aR)
	a = m.M
	ke = xY
	goto do
dp:
	x8 = m.Env.PyObject_SetItem(m, b, kj, aS)
	a = m.M
	kk = x8
	goto dq
dr:
	yi = m.Env.PyObject_SetItem(m, b, kp, aT)
	a = m.M
	kq = yi
	goto ds
dt:
	ys = m.Env.PyObject_SetItem(m, b, kv, aU)
	a = m.M
	kw = ys
	goto du
dv:
	yC = m.Env.PyObject_SetItem(m, b, kB, aV)
	a = m.M
	kC = yC
	goto dw
dx:
	yM = m.Env.PyObject_SetItem(m, b, kH, aW)
	a = m.M
	kI = yM
	goto dy
dA:
	yX = m.Env.PyObject_SetItem(m, b, kO, Y)
	a = m.M
	kP = yX
	goto dB
dD:
	y8 = m.Env.PyObject_SetItem(m, b, kV, Z)
	a = m.M
	kW = y8
	goto dE
dG:
	zj = m.Env.PyObject_SetItem(m, b, k2, aa)
	a = m.M
	k3 = zj
	goto dH
dJ:
	zu = m.Env.PyObject_SetItem(m, b, k9, ab)
	a = m.M
	la = zu
	goto dK
dM:
	zF = m.Env.PyObject_SetItem(m, b, lg, ac)
	a = m.M
	lh = zF
	goto dN
dP:
	zQ = m.Env.PyObject_SetItem(m, b, ln, ad)
	a = m.M
	lo = zQ
	goto dQ
dS:
	z1 = m.Env.PyObject_SetItem(m, b, lu, ae)
	a = m.M
	lv = z1
	goto dT
dU:
	Ab = m.Env.PyObject_SetItem(m, b, lA, aX)
	a = m.M
	lB = Ab
	goto dV
dX:
	Am = m.Env.PyObject_SetItem(m, b, lH, af)
	a = m.M
	lI = Am
	goto dY
d0:
	Ax = m.Env.PyObject_SetItem(m, b, lO, ag)
	a = m.M
	lP = Ax
	goto d1
d2:
	AH = m.Env.PyObject_SetItem(m, b, lU, aY)
	a = m.M
	lV = AH
	goto d3
d4:
	AQ = m.Env.PyObject_SetItem(m, b, l2, br)
	a = m.M
	l3 = AQ
	goto d5
d8:
	if n == z {
		goto d9
	}
	mx = 0
	A1 = m.G1
	A2 = m.Env.PyDict_SetItemString(m, c, A1+83216, z)
	a = m.M
	if A2 < mx {
		w = bQ
		x = mx
		y = z
		goto e
	}
d9:
	my = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < my {
		goto aZ
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mz
	if mz != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aZ:
	dA = 0
	d = m.Env.PyList_New(m, dA)
	a = m.M
	if d == dA {
		oX = bQ
		oY = n
		oZ = dA
		o0 = u
		o1 = c
		goto a0
	}
	cS = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[484])))
	A4 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[326])))
	A5 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[280])))
	A6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[485])))
	P = Fn9764(m, cS+764832, A3, A4, A5, A6)
	a = m.M
	if P != 0 {
		goto ea
	}
	w = 991
	x = dA
	y = d
	goto e
d6:
	l5 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < l5 {
		goto a1
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = l6
	if l6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a1:
	l7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < l7 {
		goto a2
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = l8
	if l8 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a2:
	l9 = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[283])))
	AS = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[301])))
	ma = 141
	AT = m.G8
	bs = Fn9767(m, AT, AS, AR, b)
	a = m.M
	if bs == 0 {
		k = ma
		goto b
	}
	AU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	mb = 0
	mc = m.G1
	AV = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[280])))
	AW = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[301])))
	AX = m.Env.PyDict_SetItem(m, AV, AW, bs)
	a = m.M
	if AX < mb {
		g = ma
		h = mb
		i = b
		j = bs
		goto c
	}
	md = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < md {
		goto a3
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = me
	if me != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a3:
	mf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mf {
		goto a4
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = mg
	if mg != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a4:
	AY = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[301])))
	bP = Fn9762(m, AZ)
	a = m.M
	if bP == 0 {
		e = 1
		f = 989
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = bP
	mh = 989
	eo = 0
	z = m.Env.PyTuple_FromArray(m, v+48, int32(1))
	a = m.M
	if z == eo {
		pn = mh
		po = eo
		pp = bP
		goto E
	}
	mi = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mi {
		goto a5
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = mj
	if mj != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
a5:
	mk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mk {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = mk + 1
eb:
	n = Fn9768(m, z)
	a = m.M
	if n == 0 {
		g = mh
		h = eo
		i = z
		j = z
		goto c
	}
	ml = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ml {
		goto a6
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mm
	if mm != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a6:
	bQ = 989
	u = Fn9769(m, n)
	a = m.M
	if u == 0 {
		mn = 0
		pA = bQ
		pB = n
		pC = mn
		pD = mn
		pE = z
		goto B
	}
	mo = 0
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[486])))
	A0 = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[326])))
	c = Fn9765(m, u, n, mq, mq, A0, mo)
	a = m.M
	if c != 0 {
		goto d8
	}
	mr = bQ
	ms = n
	mt = mo
	mu = u
	mv = z
	goto d7
ec:
	Fg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	Fn9770(m, ar, bb)
	a = m.M
	o3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < o3 {
		goto a7
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = o4
	if o4 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a7:
	o5 = 0
	o6 = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[280])))
	Fi = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[302])))
	Fj = m.Env.PyDict_SetItem(m, Fh, Fi, bb)
	a = m.M
	if o5 <= Fj {
		goto ed
	}
	o = df
	l = K
	p = D
	q = o5
	r = 0
	s = B
	t = bb
	goto d
a0:
	o2 = 0
	o = oX
	l = oY
	p = oZ
	q = o2
	r = o0
	s = o1
	t = o2
	goto d
ea:
	A7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	A8 = m.Env.PyList_Append(m, d, P)
	a = m.M
	A9 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = ep
	mA = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < mA {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = mA + 1
ee:
	Ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bb = m.G9
	Bc = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[341])))
	if Ba != Bb {
		goto ef
	}
	Bd = m.Env.PyDict_SetItem(m, c, mB, P)
	a = m.M
	mC = Bd
eg:
	mD = 0
	if mD <= mC {
		goto eh
	}
	o = 991
	l = n
	p = mD
	q = P
	r = u
	s = c
	t = d
	goto d
ef:
	Be = m.Env.PyObject_SetItem(m, c, mB, P)
	a = m.M
	mC = Be
	goto eg
eh:
	mE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mE {
		goto a8
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mF
	if mF != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a8:
	cT = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[487])))
	Bg = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[326])))
	Bh = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[280])))
	Bi = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[488])))
	Q = Fn9764(m, cT+764848, Bf, Bg, Bh, Bi)
	a = m.M
	if Q == 0 {
		w = 998
		x = 0
		y = d
		goto e
	}
	Bj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	Bk = m.Env.PyList_Append(m, d, Q)
	a = m.M
	Bl = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = eq
	mG = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < mG {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = mG + 1
ei:
	Bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bn = m.G9
	Bo = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[348])))
	if Bm != Bn {
		goto ej
	}
	Bp = m.Env.PyDict_SetItem(m, c, mH, Q)
	a = m.M
	mI = Bp
ek:
	mJ = 0
	if mJ <= mI {
		goto el
	}
	o = 998
	l = n
	p = mJ
	q = Q
	r = u
	s = c
	t = d
	goto d
ej:
	Bq = m.Env.PyObject_SetItem(m, c, mH, Q)
	a = m.M
	mI = Bq
	goto ek
el:
	mK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mK {
		goto a9
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = mL
	if mL != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a9:
	cU = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[490])))
	Bs = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[326])))
	Bt = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[280])))
	Bu = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[491])))
	aZ = Fn9764(m, cU+764864, Br, Bs, Bt, Bu)
	a = m.M
	if aZ == 0 {
		w = 1014
		x = 0
		y = d
		goto e
	}
	Bv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	Bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bx = m.G9
	By = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[344])))
	if Bw != Bx {
		goto em
	}
	Bz = m.Env.PyDict_SetItem(m, c, mM, aZ)
	a = m.M
	mN = Bz
en:
	mO = 0
	if mO <= mN {
		goto eo
	}
	o = 1014
	l = n
	p = mO
	q = aZ
	r = u
	s = c
	t = d
	goto d
em:
	BA = m.Env.PyObject_SetItem(m, c, mM, aZ)
	a = m.M
	mN = BA
	goto en
eo:
	mP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mP {
		goto ba
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mQ
	if mQ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ba:
	cV = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[492])))
	BC = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[326])))
	BD = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[280])))
	BE = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[493])))
	a0 = Fn9764(m, cV+764880, BB, BC, BD, BE)
	a = m.M
	if a0 == 0 {
		w = 1017
		x = 0
		y = d
		goto e
	}
	BF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	BG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BH = m.G9
	BI = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[494])))
	if BG != BH {
		goto ep
	}
	BJ = m.Env.PyDict_SetItem(m, c, mR, a0)
	a = m.M
	mS = BJ
eq:
	mT = 0
	if mT <= mS {
		goto er
	}
	o = 1017
	l = n
	p = mT
	q = a0
	r = u
	s = c
	t = d
	goto d
ep:
	BK = m.Env.PyObject_SetItem(m, c, mR, a0)
	a = m.M
	mS = BK
	goto eq
er:
	mU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mU {
		goto bb
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mV
	if mV != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bb:
	cW = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[495])))
	BM = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[326])))
	BN = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[280])))
	BO = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[496])))
	a1 = Fn9764(m, cW+764896, BL, BM, BN, BO)
	a = m.M
	if a1 == 0 {
		w = 1021
		x = 0
		y = d
		goto e
	}
	BP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	BQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BR = m.G9
	BS = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[497])))
	if BQ != BR {
		goto es
	}
	BT = m.Env.PyDict_SetItem(m, c, mW, a1)
	a = m.M
	mX = BT
et:
	mY = 0
	if mY <= mX {
		goto eu
	}
	o = 1021
	l = n
	p = mY
	q = a1
	r = u
	s = c
	t = d
	goto d
es:
	BU = m.Env.PyObject_SetItem(m, c, mW, a1)
	a = m.M
	mX = BU
	goto et
eu:
	mZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < mZ {
		goto bc
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = m0
	if m0 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bc:
	cX = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[498])))
	BW = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[326])))
	BX = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[280])))
	BY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[499])))
	ah = Fn9764(m, cX+764912, BV, BW, BX, BY)
	a = m.M
	if ah == 0 {
		w = 1050
		x = 0
		y = d
		goto e
	}
	BZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	B0 = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(ah)+64)) = er
	m1 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < m1 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = m1 + 1
ev:
	B1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B2 = m.G9
	B3 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[501])))
	if B1 != B2 {
		goto ew
	}
	B4 = m.Env.PyDict_SetItem(m, c, m2, ah)
	a = m.M
	m3 = B4
ex:
	m4 = 0
	if m4 <= m3 {
		goto ey
	}
	o = 1050
	l = n
	p = m4
	q = ah
	r = u
	s = c
	t = d
	goto d
ew:
	B5 = m.Env.PyObject_SetItem(m, c, m2, ah)
	a = m.M
	m3 = B5
	goto ex
ey:
	m5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < m5 {
		goto bd
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = m6
	if m6 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bd:
	m7 = 0
	C = m.Env.PySet_New(m, m7)
	a = m.M
	if C == 0 {
		w = 1070
		x = m7
		y = d
		goto e
	}
	m8 = 0
	B6 = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[502])))
	B8 = m.Env.PySet_Add(m, C, B7)
	a = m.M
	if !(m8 <= B8) {
		o = 1070
		l = n
		p = m8
		q = C
		r = u
		s = c
		t = d
		goto d
	}
	m9 = 0
	B9 = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[503])))
	Cb = m.Env.PySet_Add(m, C, Ca)
	a = m.M
	if !(m9 <= Cb) {
		o = 1070
		l = n
		p = m9
		q = C
		r = u
		s = c
		t = d
		goto d
	}
	na = 0
	Cc = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[504])))
	Ce = m.Env.PySet_Add(m, C, Cd)
	a = m.M
	if !(na <= Ce) {
		o = 1070
		l = n
		p = na
		q = C
		r = u
		s = c
		t = d
		goto d
	}
	nb = 0
	Cf = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[505])))
	Ch = m.Env.PySet_Add(m, C, Cg)
	a = m.M
	if !(nb <= Ch) {
		o = 1070
		l = n
		p = nb
		q = C
		r = u
		s = c
		t = d
		goto d
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cj = m.G9
	Ck = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[506])))
	if Ci != Cj {
		goto ez
	}
	Cl = m.Env.PyDict_SetItem(m, c, nc, C)
	a = m.M
	nd = Cl
eA:
	ne = 0
	if ne <= nd {
		goto eB
	}
	o = 1070
	l = n
	p = ne
	q = C
	r = u
	s = c
	t = d
	goto d
ez:
	Cm = m.Env.PyObject_SetItem(m, c, nc, C)
	a = m.M
	nd = Cm
	goto eA
eB:
	nf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < nf {
		goto be
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ng
	if ng != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
be:
	cY = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[507])))
	Co = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[326])))
	Cp = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[280])))
	Cq = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[508])))
	a2 = Fn9764(m, cY+764928, Cn, Co, Cp, Cq)
	a = m.M
	if a2 == 0 {
		w = 1074
		x = 0
		y = d
		goto e
	}
	Cr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	Cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ct = m.G9
	Cu = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[509])))
	if Cs != Ct {
		goto eC
	}
	Cv = m.Env.PyDict_SetItem(m, c, nh, a2)
	a = m.M
	ni = Cv
eD:
	nj = 0
	if nj <= ni {
		goto eE
	}
	o = 1074
	l = n
	p = nj
	q = a2
	r = u
	s = c
	t = d
	goto d
eC:
	Cw = m.Env.PyObject_SetItem(m, c, nh, a2)
	a = m.M
	ni = Cw
	goto eD
eE:
	nk = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < nk {
		goto bf
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = nl
	if nl != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bf:
	cZ = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[510])))
	Cy = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[326])))
	Cz = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[280])))
	CA = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[511])))
	a3 = Fn9764(m, cZ+764944, Cx, Cy, Cz, CA)
	a = m.M
	if a3 == 0 {
		w = 1129
		x = 0
		y = d
		goto e
	}
	CB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	CC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CD = m.G9
	CE = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[512])))
	if CC != CD {
		goto eF
	}
	CF = m.Env.PyDict_SetItem(m, c, nm, a3)
	a = m.M
	nn = CF
eG:
	no = 0
	if no <= nn {
		goto eH
	}
	o = 1129
	l = n
	p = no
	q = a3
	r = u
	s = c
	t = d
	goto d
eF:
	CG = m.Env.PyObject_SetItem(m, c, nm, a3)
	a = m.M
	nn = CG
	goto eG
eH:
	np = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < np {
		goto bg
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = nq
	if nq != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bg:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		w = 1137
		x = 0
		y = d
		goto e
	}
	es = 0
	CH = m.G1
	CI = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[513])))
	CJ = m.G5
	CK = m.Env.PyDict_SetItem(m, ai, CI, CJ)
	a = m.M
	if !(es <= CK) {
		o = 1137
		l = n
		p = es
		q = ai
		r = u
		s = c
		t = d
		goto d
	}
	c0 = m.G1
	CL = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[514])))
	CM = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[326])))
	CN = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[280])))
	CO = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[515])))
	aj = Fn9764(m, c0+764960, CL, CM, CN, CO)
	a = m.M
	if aj == 0 {
		o = 1137
		l = n
		p = es
		q = ai
		r = u
		s = c
		t = d
		goto d
	}
	CP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+68)) = ai
	c1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = c1 + 1
	if c1 == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = c1
	if c1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	CQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CR = m.G9
	CS = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[516])))
	if CQ != CR {
		goto eI
	}
	CT = m.Env.PyDict_SetItem(m, c, nr, aj)
	a = m.M
	ns = CT
eJ:
	nt = 0
	if nt <= ns {
		goto eK
	}
	o = 1137
	l = n
	p = aj
	q = nt
	r = u
	s = c
	t = d
	goto d
eI:
	CU = m.Env.PyObject_SetItem(m, c, nr, aj)
	a = m.M
	ns = CU
	goto eJ
eK:
	nu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < nu {
		goto bh
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = nv
	if nv != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bh:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		w = 1142
		x = 0
		y = d
		goto e
	}
	et = 0
	CV = m.G1
	CW = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[513])))
	CX = m.G5
	CY = m.Env.PyDict_SetItem(m, ak, CW, CX)
	a = m.M
	if !(et <= CY) {
		o = 1142
		l = n
		p = ak
		q = et
		r = u
		s = c
		t = d
		goto d
	}
	c2 = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[517])))
	C0 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[326])))
	C1 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[280])))
	C2 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[518])))
	al = Fn9764(m, c2+764976, CZ, C0, C1, C2)
	a = m.M
	if al == 0 {
		o = 1142
		l = n
		p = ak
		q = et
		r = u
		s = c
		t = d
		goto d
	}
	C3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+68)) = ak
	c3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c3 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3 + 1
	if c3 == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3
	if c3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	C4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C5 = m.G9
	C6 = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[519])))
	if C4 != C5 {
		goto eL
	}
	C7 = m.Env.PyDict_SetItem(m, c, nw, al)
	a = m.M
	nx = C7
eM:
	ny = 0
	if ny <= nx {
		goto eN
	}
	o = 1142
	l = n
	p = ny
	q = al
	r = u
	s = c
	t = d
	goto d
eL:
	C8 = m.Env.PyObject_SetItem(m, c, nw, al)
	a = m.M
	nx = C8
	goto eM
eN:
	nz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < nz {
		goto bi
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = nA
	if nA != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bi:
	c4 = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[520])))
	Da = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[326])))
	Db = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[280])))
	Dc = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[521])))
	a4 = Fn9764(m, c4+764992, C9, Da, Db, Dc)
	a = m.M
	if a4 == 0 {
		w = 1147
		x = 0
		y = d
		goto e
	}
	Dd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	De = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Df = m.G9
	Dg = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[522])))
	if De != Df {
		goto eO
	}
	Dh = m.Env.PyDict_SetItem(m, c, nB, a4)
	a = m.M
	nC = Dh
eP:
	nD = 0
	if nD <= nC {
		goto eQ
	}
	o = 1147
	l = n
	p = nD
	q = a4
	r = u
	s = c
	t = d
	goto d
eO:
	Di = m.Env.PyObject_SetItem(m, c, nB, a4)
	a = m.M
	nC = Di
	goto eP
eQ:
	nE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < nE {
		goto bj
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = nF
	if nF != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bj:
	c5 = m.G1
	Dj = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[523])))
	Dk = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[326])))
	Dl = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[280])))
	Dm = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[524])))
	am = Fn9764(m, c5+765008, Dj, Dk, Dl, Dm)
	a = m.M
	if am == 0 {
		w = 1174
		x = 0
		y = d
		goto e
	}
	Dn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	Do = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = eu
	nG = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < nG {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = nG + 1
eR:
	Dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Dq = m.G9
	Dr = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[525])))
	if Dp != Dq {
		goto eS
	}
	Ds = m.Env.PyDict_SetItem(m, c, nH, am)
	a = m.M
	nI = Ds
eT:
	nJ = 0
	if nJ <= nI {
		goto eU
	}
	o = 1174
	l = n
	p = nJ
	q = am
	r = u
	s = c
	t = d
	goto d
eS:
	Dt = m.Env.PyObject_SetItem(m, c, nH, am)
	a = m.M
	nI = Dt
	goto eT
eU:
	nK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < nK {
		goto bk
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = nL
	if nL != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bk:
	c6 = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[526])))
	Dv = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[326])))
	Dw = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[280])))
	Dx = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[527])))
	an = Fn9764(m, c6+765024, Du, Dv, Dw, Dx)
	a = m.M
	if an == 0 {
		w = 1177
		x = 0
		y = d
		goto e
	}
	Dy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	Dz = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = ev
	nM = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < nM {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = nM + 1
eV:
	DA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DB = m.G9
	DC = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[528])))
	if DA != DB {
		goto eW
	}
	DD = m.Env.PyDict_SetItem(m, c, nN, an)
	a = m.M
	nO = DD
eX:
	nP = 0
	if nP <= nO {
		goto eY
	}
	o = 1177
	l = n
	p = nP
	q = an
	r = u
	s = c
	t = d
	goto d
eW:
	DE = m.Env.PyObject_SetItem(m, c, nN, an)
	a = m.M
	nO = DE
	goto eX
eY:
	nQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < nQ {
		goto bl
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = nR
	if nR != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bl:
	c7 = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[529])))
	DG = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[326])))
	DH = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[280])))
	DI = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[530])))
	ao = Fn9764(m, c7+765040, DF, DG, DH, DI)
	a = m.M
	if ao == 0 {
		w = 1180
		x = 0
		y = d
		goto e
	}
	DJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	DK = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = ew
	nS = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < nS {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = nS + 1
eZ:
	DL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DM = m.G9
	DN = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(DN)+uint32(_consts[531])))
	if DL != DM {
		goto e0
	}
	DO = m.Env.PyDict_SetItem(m, c, nT, ao)
	a = m.M
	nU = DO
e1:
	nV = 0
	if nV <= nU {
		goto e2
	}
	o = 1180
	l = n
	p = nV
	q = ao
	r = u
	s = c
	t = d
	goto d
e0:
	DP = m.Env.PyObject_SetItem(m, c, nT, ao)
	a = m.M
	nU = DP
	goto e1
e2:
	nW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < nW {
		goto bm
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = nX
	if nX != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bm:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		w = 1183
		x = 0
		y = d
		goto e
	}
	ex = 0
	DQ = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[532])))
	DS = m.G5
	DT = m.Env.PyDict_SetItem(m, ap, DR, DS)
	a = m.M
	if !(ex <= DT) {
		o = 1183
		l = n
		p = ex
		q = ap
		r = u
		s = c
		t = d
		goto d
	}
	c8 = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[533])))
	DV = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[326])))
	DW = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[280])))
	DX = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[534])))
	aq = Fn9764(m, c8+765056, DU, DV, DW, DX)
	a = m.M
	if aq == 0 {
		o = 1183
		l = n
		p = ex
		q = ap
		r = u
		s = c
		t = d
		goto d
	}
	DY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+68)) = ap
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c9 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9 + 1
	if c9 == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	DZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D0 = m.G9
	D1 = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[535])))
	if DZ != D0 {
		goto e3
	}
	D2 = m.Env.PyDict_SetItem(m, c, nY, aq)
	a = m.M
	nZ = D2
e4:
	n0 = 0
	if n0 <= nZ {
		goto e5
	}
	o = 1183
	l = n
	p = aq
	q = n0
	r = u
	s = c
	t = d
	goto d
e3:
	D3 = m.Env.PyObject_SetItem(m, c, nY, aq)
	a = m.M
	nZ = D3
	goto e4
e5:
	n1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < n1 {
		goto bn
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = n2
	if n2 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bn:
	da = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[536])))
	D5 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[326])))
	D6 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[280])))
	D7 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[537])))
	a5 = Fn9764(m, da+765072, D4, D5, D6, D7)
	a = m.M
	if a5 == 0 {
		w = 1193
		x = 0
		y = d
		goto e
	}
	D8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	D9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ea = m.G9
	Eb = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[538])))
	if D9 != Ea {
		goto e6
	}
	Ec = m.Env.PyDict_SetItem(m, c, n3, a5)
	a = m.M
	n4 = Ec
e7:
	n5 = 0
	if n5 <= n4 {
		goto e8
	}
	o = 1193
	l = n
	p = a5
	q = n5
	r = u
	s = c
	t = d
	goto d
e6:
	Ed = m.Env.PyObject_SetItem(m, c, n3, a5)
	a = m.M
	n4 = Ed
	goto e7
e8:
	n6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < n6 {
		goto bo
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = n7
	if n7 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bo:
	db = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[539])))
	Ef = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[326])))
	Eg = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[280])))
	Eh = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[540])))
	a6 = Fn9764(m, db+765088, Ee, Ef, Eg, Eh)
	a = m.M
	if a6 == 0 {
		w = 1196
		x = 0
		y = d
		goto e
	}
	Ei = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	Ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ek = m.G9
	El = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[541])))
	if Ej != Ek {
		goto e9
	}
	Em = m.Env.PyDict_SetItem(m, c, n8, a6)
	a = m.M
	n9 = Em
fa:
	oa = 0
	if oa <= n9 {
		goto fb
	}
	o = 1196
	l = n
	p = a6
	q = oa
	r = u
	s = c
	t = d
	goto d
e9:
	En = m.Env.PyObject_SetItem(m, c, n8, a6)
	a = m.M
	n9 = En
	goto fa
fb:
	ob = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ob {
		goto bp
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = oc
	if oc != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bp:
	dc = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[542])))
	Ep = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[326])))
	Eq = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[280])))
	Er = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[543])))
	a7 = Fn9764(m, dc+765104, Eo, Ep, Eq, Er)
	a = m.M
	if a7 == 0 {
		w = 1199
		x = 0
		y = d
		goto e
	}
	Es = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	Et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Eu = m.G9
	Ev = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(Ev)+uint32(_consts[544])))
	if Et != Eu {
		goto fc
	}
	Ew = m.Env.PyDict_SetItem(m, c, od, a7)
	a = m.M
	oe = Ew
fd:
	of = 0
	if of <= oe {
		goto fe
	}
	o = 1199
	l = n
	p = a7
	q = of
	r = u
	s = c
	t = d
	goto d
fc:
	Ex = m.Env.PyObject_SetItem(m, c, od, a7)
	a = m.M
	oe = Ex
	goto fd
fe:
	og = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < og {
		goto bq
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = oh
	if oh != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bq:
	dd = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[545])))
	Ez = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[326])))
	EA = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[280])))
	EB = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[546])))
	a8 = Fn9764(m, dd+765120, Ey, Ez, EA, EB)
	a = m.M
	if a8 == 0 {
		w = 1202
		x = 0
		y = d
		goto e
	}
	EC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	ED = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EE = m.G9
	EF = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[547])))
	if ED != EE {
		goto ff
	}
	EG = m.Env.PyDict_SetItem(m, c, oi, a8)
	a = m.M
	oj = EG
fg:
	ok = 0
	if ok <= oj {
		goto fh
	}
	o = 1202
	l = n
	p = a8
	q = ok
	r = u
	s = c
	t = d
	goto d
ff:
	EH = m.Env.PyObject_SetItem(m, c, oi, a8)
	a = m.M
	oj = EH
	goto fg
fh:
	ol = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ol {
		goto br
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = om
	if om != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
br:
	de = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[548])))
	EJ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[326])))
	EK = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[280])))
	EL = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[549])))
	a9 = Fn9764(m, de+765136, EI, EJ, EK, EL)
	a = m.M
	if a9 == 0 {
		w = 1206
		x = 0
		y = d
		goto e
	}
	EM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	EN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EO = m.G9
	EP = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[550])))
	if EN != EO {
		goto fi
	}
	EQ = m.Env.PyDict_SetItem(m, c, on, a9)
	a = m.M
	oo = EQ
fj:
	op = 0
	if op <= oo {
		goto fk
	}
	o = 1206
	l = n
	p = a9
	q = op
	r = u
	s = c
	t = d
	goto d
fi:
	ER = m.Env.PyObject_SetItem(m, c, on, a9)
	a = m.M
	oo = ER
	goto fj
fk:
	oq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < oq {
		goto bs
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = or
	if or != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bs:
	ES = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[486])))
	ba = Fn9767(m, u, ET, n, c)
	a = m.M
	if ba == 0 {
		w = bQ
		x = 0
		y = d
		goto e
	}
	EU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	Fn9770(m, d, ba)
	a = m.M
	os = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < os {
		goto bt
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ot
	if ot != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bt:
	ou = 0
	ov = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[280])))
	EW = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[486])))
	EX = m.Env.PyDict_SetItem(m, EV, EW, ba)
	a = m.M
	if !(ou <= EX) {
		o = bQ
		l = n
		p = ba
		q = ou
		r = u
		s = c
		t = 0
		goto d
	}
	ow = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ow {
		goto bu
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ox
	if ox != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bu:
	oy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oy {
		goto bv
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oz
	if oz != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bv:
	oA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < oA {
		goto bw
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = oB
	if oB != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bw:
	oC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < oC {
		goto bx
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = oD
	if oD != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bx:
	EY = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)+uint32(_consts[486])))
	bR = Fn9762(m, EZ)
	a = m.M
	if bR == 0 {
		e = 1
		f = 1212
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = bR
	ey = 0
	oE = 1212
	A = m.Env.PyTuple_FromArray(m, v+48, int32(1))
	a = m.M
	if A == ey {
		bc = oE
		bd = bR
		be = ey
		goto i
	}
	oF = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < oF {
		goto by
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = oG
	if oG != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
by:
	oH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oH {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = oH + 1
fl:
	B = Fn9768(m, A)
	a = m.M
	if B == 0 {
		pt = oE
		pu = A
		pv = ey
		pw = 0
		px = A
		goto C
	}
	oI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oI {
		goto bz
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = oJ
	if oJ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bz:
	K = Fn9769(m, B)
	a = m.M
	if K == 0 {
		E = 1212
		F = A
		G = B
		H = 0
		goto g
	}
	oK = 0
	df = 1212
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[302])))
	E0 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[326])))
	D = Fn9765(m, K, B, oM, oM, E0, oK)
	a = m.M
	if D == 0 {
		oN = 0
		o = df
		l = K
		p = oN
		q = oK
		r = A
		s = B
		t = oN
		goto d
	}
	if B == A {
		goto fm
	}
	oO = 0
	E1 = m.G1
	E2 = m.Env.PyDict_SetItemString(m, D, E1+83216, A)
	a = m.M
	if !(oO <= E2) {
		o = df
		l = K
		p = D
		q = oO
		r = A
		s = B
		t = 0
		goto d
	}
fm:
	oP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oP {
		goto bA
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = oQ
	if oQ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bA:
	ez = 0
	ar = m.Env.PyList_New(m, ez)
	a = m.M
	if ar == 0 {
		oR = 0
		o = df
		l = K
		p = D
		q = ez
		r = oR
		s = B
		t = oR
		goto d
	}
	dg = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[551])))
	E4 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[326])))
	E5 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[280])))
	E6 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[552])))
	as = Fn9764(m, dg+765152, E3, E4, E5, E6)
	a = m.M
	if as == 0 {
		o = 1214
		l = K
		p = D
		q = ez
		r = ar
		s = B
		t = 0
		goto d
	}
	E7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	E8 = m.Env.PyList_Append(m, ar, as)
	a = m.M
	E9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fa = m.G9
	Fb = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[519])))
	if E9 != Fa {
		goto fn
	}
	Fc = m.Env.PyDict_SetItem(m, D, oS, as)
	a = m.M
	oT = Fc
fo:
	oU = 0
	if oU <= oT {
		goto fp
	}
	o = 1214
	l = K
	p = D
	q = oU
	r = ar
	s = B
	t = as
	goto d
fn:
	Fd = m.Env.PyObject_SetItem(m, D, oS, as)
	a = m.M
	oT = Fd
	goto fo
fp:
	oV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < oV {
		goto bB
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = oW
	if oW != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bB:
	Fe = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[302])))
	bb = Fn9767(m, K, Ff, B, D)
	a = m.M
	if bb != 0 {
		goto ec
	}
	oX = df
	oY = K
	oZ = D
	o0 = ar
	o1 = B
	goto a0
ed:
	o7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < o7 {
		goto bC
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = o8
	if o8 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bC:
	o9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < o9 {
		goto bD
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = pa
	if pa != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bD:
	pb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pb {
		goto bE
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pc
	if pc != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bE:
	pd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < pd {
		goto bF
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = pe
	if pe != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bF:
	bS = m.Env.PyDict_New(m)
	a = m.M
	if bS == 0 {
		goto f
	}
	pf = 0
	pg = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[280])))
	Fl = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[553])))
	Fm = m.Env.PyDict_SetItem(m, Fk, Fl, bS)
	a = m.M
	if pf <= Fm {
		goto cl
	}
	ph = 1
	pi = pf
	pj = bS
	goto ck
bK:
	Fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fu != 0 {
		goto h
	}
	Fv = m.G1
	Fw = m.G3
	Fx = *(*int32)(unsafe.Add(a, uint32(Fw)))
	m.Env.PyErr_SetString(m, Fx, Fv+67766)
	a = m.M
	goto h
bM:
	pZ = 0
	goto bN
}
