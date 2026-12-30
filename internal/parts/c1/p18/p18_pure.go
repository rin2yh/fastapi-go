//go:build !arm64 && !amd64

package p18

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p17"
	"unsafe"
)

func Fn947(m *base.Module, l0 int32) int32 {
	a := m.M
	var sh, b, si, fX, sj, sk, sl, fY, fZ, d0, ev, f0, f1, f2, f3, f4 int32
	var f5, ew, sm, sn, so, sp, ex, f6, ey, f7, sq, f8, ez, sr, f9, ss int32
	var ga, gb, gc, gd, ge, gf, gg, eA, af, cI, gh, gi, eB, st, su, bV int32
	var d1, bl, sv, sw, gj, gk, sx, gl, gm, eC, cJ, sy, sz, eD, d2, eE int32
	var eF, d3, d4, eG, eH, d5, eI, sA, sB, gn, gp, d6, sC, d7, gq, gr int32
	var sD, gs, gt, eJ, d8, gu, sE, gv, gw, eK, eL, gx, gy, gz, gA, gB int32
	var eM, eN, eO, sF, sG, sH, gC, sI, gD, sJ, gE, sK, gF, sL, cK, cL int32
	var gG, gH, gI, gJ, gK, sM, gL, sN, sO, sP, gM, cM, gN, gO, gP, gQ int32
	var sQ, sR, gR, sS, sT, eP, sU, gS, sV, sW, sX, eQ, sY, sZ, s0, s1 int32
	var eR, s2, s3, gT, s4, s5, s6, s7, s8, s9, ta, tb, tc, td, d9, te int32
	var tf, bW, gU, tg, th, ti, gV, gW, ea, tj, tk, bX, gX, tl, tm, tn int32
	var gY, gZ, g0, to, g1, tp, bm, g2, tq, g3, bY, g4, tr, ts, tt, g5 int32
	var g6, g7, g8, tu, g9, eS, bn, ha, tv, hb, bZ, hc, tw, tx, ty, hd int32
	var he, hf, hg, eT, tz, tA, tB, ay, hh, hi, eb, hj, b0, hk, tC, tD int32
	var tE, hl, hm, b1, hn, tF, tG, tH, ho, hp, hq, hr, hs, tI, ht, tJ int32
	var bo, hu, tK, hv, b2, hw, tL, tM, tN, hx, hy, hz, hA, hB, tO, ec int32
	var tP, bp, hC, tQ, hD, b3, hE, tR, tS, tT, hF, hG, hH, hI, bq, tU int32
	var tV, tW, tX, tY, tZ, b4, b5, t0, t1, t2, t3, t4, eU, hJ, b6, t5 int32
	var t6, t7, hK, hL, hM, hN, hO, eV, t8, t9, ua, az, hP, hQ, ed, hR int32
	var b7, hS, ub, uc, ud, hT, hU, b8, hV, ue, uf, ug, hW, hX, hY, hZ int32
	var h0, uh, ee, ui, br, h1, uj, h2, b9, h3, uk, ul, um, h4, h5, h6 int32
	var h7, ef, un, uo, up, uq, ai, eW, h8, h9, ca, ia, cb, ib, ur, us int32
	var ut, ic, id, cc, ie, uu, uv, uw, ig, ih, cd, ii, ux, uy, uz, ij int32
	var ik, il, im, ce, uA, uB, uC, uD, uE, uF, O, cN, in, io, ip, iq int32
	var aA, ir, cf, is, uG, uH, uI, it, iu, cg, iv, uJ, uK, uL, iw, ix int32
	var ch, iy, uM, uN, uO, iz, iA, ci, iB, uP, uQ, uR, iC, iD, cj, iE int32
	var uS, uT, uU, iF, iG, iH, iI, iJ, uV, iK, uW, bs, iL, uX, iM, ck int32
	var iN, uY, uZ, u0, iO, iP, iQ, iR, iS, u1, iT, u2, bt, iU, u3, iV int32
	var cl, iW, u4, u5, u6, iX, iY, iZ, i0, i1, u7, i2, u8, bu, i3, u9 int32
	var i4, cm, i5, va, vb, vc, i6, i7, i8, i9, ja, vd, jb, ve, bv, jc int32
	var vf, vg, cn, jd, je, vh, vi, vj, jf, jg, jh, ji, jj, vk, jk, vl int32
	var bw, jl, vm, jm, co, jn, vn, vo, vp, jo, jp, jq, jr, js, vq, jt int32
	var vr, bx, ju, vs, jv, cp, jw, vt, vu, vv, jx, jy, jz, jA, jB, vw int32
	var jC, vx, by, jD, vy, vz, cq, jE, jF, vA, vB, vC, jG, jH, jI, jJ int32
	var jK, vD, jL, vE, bz, jM, vF, jN, cr, jO, vG, vH, vI, jP, jQ, jR int32
	var jS, jT, vJ, jU, vK, bA, jV, vL, jW, cs, jX, vM, vN, vO, jY, jZ int32
	var j0, j1, j2, vP, j3, vQ, bB, j4, vR, j5, ct, j6, vS, vT, vU, j7 int32
	var j8, j9, ka, kb, vV, kc, vW, bC, kd, vX, ke, cu, kf, vY, vZ, v0 int32
	var kg, kh, ki, kj, kk, v1, cv, v2, bD, kl, v3, km, cw, kn, v4, v5 int32
	var v6, ko, kp, kq, kr, v7, v8, cx, ks, kt, v9, wa, wb, ku, kv, wc int32
	var wd, cy, kw, kx, we, wf, wg, ky, kz, aa, kA, cO, kB, wh, wi, wj int32
	var kC, kD, wk, wl, wm, kE, kF, wn, wo, wp, eX, kG, wq, wr, ws, cP int32
	var wt, wu, wv, ww, aJ, wx, wy, eY, kH, cQ, eZ, kI, wz, wA, wB, kJ int32
	var kK, wC, wD, cz, V, kL, kM, kN, eg, Q, kO, kP, kQ, ab, kR, kS int32
	var kT, wE, W, wF, wG, kU, kV, ap, e0, kW, wH, wI, wJ, kX, wK, wL int32
	var wM, cR, wN, wO, wP, wQ, aK, wR, cS, wS, wT, wU, kY, wV, wW, kZ int32
	var k0, k1, k2, wX, wY, bE, wZ, k3, w0, w1, w2, k4, k5, k6, k7, k8 int32
	var k9, la, lb, H, k, lc, N, w3, w4, w5, w6, ld, w7, w8, w9, xa int32
	var le, xb, xc, xd, xe, lf, xf, xg, xh, xi, lg, xj, xk, xl, xm, lh int32
	var xn, xo, xp, xq, li, xr, xs, xt, xu, lj, xv, xw, xx, xy, lk, xz int32
	var xA, xB, xC, ll, xD, xE, xF, xG, lm, xH, xI, xJ, xK, ln, xL, xM int32
	var xN, xO, lo, xP, xQ, xR, xS, lp, xT, xU, xV, xW, lq, xX, xY, xZ int32
	var x0, lr, x1, x2, x3, x4, ls, x5, x6, x7, x8, lt, x9, ya, yb, yc int32
	var lu, yd, ye, yf, yg, lv, yh, yi, yj, yk, lw, yl, ym, yn, yo, lx int32
	var ly, yp, yq, yr, lz, lA, aq, lB, e1, lC, ys, yt, yu, e2, lD, yv int32
	var yw, yx, cT, yy, yz, yA, yB, a4, yC, cU, lE, lF, yD, yE, yF, lG int32
	var lH, lI, e3, yG, lJ, yH, c, ar, lK, lL, lM, yI, yJ, yK, lN, lO int32
	var yL, yM, yN, lP, lQ, yO, yP, yQ, lR, lS, yR, yS, yT, yU, yV, yW int32
	var lT, yX, yY, lU, lV, lW, lX, yZ, y0, lY, lZ, l1, y1, y2, l2, l3 int32
	var y3, y4, y5, l4, y6, y7, y8, y9, l5, e4, cV, aL, e5, l6, za, zb int32
	var zc, cW, zd, ze, zf, zg, bF, zh, cX, e6, zi, zj, bG, l7, l8, zk int32
	var zl, zm, l9, zn, zo, ma, mb, mc, md, eh, a5, me, mf, zp, zq, zr int32
	var cY, zs, zt, zu, zv, bH, zw, cZ, e7, zx, zy, bI, mg, mh, zz, zA int32
	var zB, mi, zC, zD, mj, mk, ml, mm, aM, e8, mn, mo, zE, zF, zG, c0 int32
	var zH, zI, zJ, zK, bJ, zL, c1, e9, zM, zN, bK, mp, mq, mr, zO, zP int32
	var zQ, ms, zR, zS, mt, mu, mv, mw, c2, aN, fa, mx, zT, zU, zV, c3 int32
	var zW, zX, zY, zZ, bL, z0, c4, fb, z1, z2, bM, my, mz, z3, z4, z5 int32
	var mA, z6, z7, mB, mC, mD, mE, fc, aO, fd, mF, z8, z9, Aa, c5, Ab int32
	var Ac, Ad, Ae, aP, Af, c6, Ag, Ah, Ai, mG, Aj, Ak, mH, mI, mJ, mK int32
	var aQ, fe, mL, mM, Al, Am, An, c7, Ao, Ap, Aq, Ar, aR, As, c8, At int32
	var Au, Av, mN, Aw, Ax, mO, mP, mQ, mR, bN, P, mS, mT, Ay, Az, AA int32
	var mU, mV, AB, AC, AD, mW, mX, AE, AF, AG, mY, mZ, AH, AI, AJ, ff int32
	var m0, AK, AL, AM, c9, AN, AO, AP, AQ, ag, AR, ei, AS, AT, m1, m2 int32
	var m3, AU, AV, da, AW, AX, AY, m4, AZ, A0, m5, m6, m7, m8, A, m9 int32
	var R, na, A1, A2, A3, nb, A4, A5, A6, A7, nc, A8, A9, Ba, Bb, nd int32
	var Bc, Bd, Be, Bf, ne, Bg, Bh, Bi, Bj, nf, Bk, Bl, Bm, Bn, fg, Bo int32
	var Bp, Bq, Br, G, ng, nh, Bs, Bt, Bu, ni, nj, Bv, Bw, Bx, nk, nl int32
	var By, Bz, BA, nm, nn, BB, BC, BD, no, np, BE, BF, BG, nq, nr, BH int32
	var BI, BJ, ns, nt, BK, BL, BM, nu, nv, BN, BO, BP, nw, BQ, BR, BS int32
	var db, BT, BU, BV, BW, aB, BX, nx, ny, nz, nA, nB, nC, BY, BZ, B0 int32
	var nD, B1, B2, nE, nF, nG, nH, fh, ac, nI, B3, B4, B5, B6, nJ, B7 int32
	var B8, B9, Ca, nK, Cb, Cc, Cd, Ce, nL, Cf, Cg, Ch, Ci, nM, Cj, Ck int32
	var Cl, Cm, fi, Cn, Co, Cp, Cq, X, nN, nO, Cr, Cs, Ct, nP, nQ, Cu int32
	var Cv, Cw, nR, nS, Cx, Cy, Cz, nT, nU, CA, CB, CC, nV, nW, CD, CE int32
	var CF, nX, nY, CG, CH, CI, nZ, n0, CJ, CK, CL, fj, n1, CM, CN, CO int32
	var dc, CP, CQ, CR, CS, aC, CT, n2, n3, n4, n5, n6, n7, CU, CV, CW int32
	var n8, CX, CY, n9, oa, ob, oc, aS, fk, od, oe, CZ, C0, C1, dd, C2 int32
	var C3, C4, C5, aT, C6, de, C7, C8, C9, of, Da, Db, og, oh, oi, oj int32
	var ok, Dc, Dd, ol, De, aU, Df, om, Dg, Dh, df, fl, cA, on, oo, op int32
	var oq, Di, Dj, Dk, or, os, ot, ou, ov, ow, aj, ox, ej, oy, Dl, Dm int32
	var Dn, oz, oA, Do, Dp, Dq, fm, oB, Dr, Ds, Dt, dg, Du, Dv, Dw, Dx int32
	var a6, Dy, dh, oC, oD, Dz, DA, DB, oE, oF, as, oG, fn, oH, DC, DD int32
	var DE, fo, oI, DF, DG, DH, di, DI, DJ, DK, DL, a7, DM, dj, oJ, oK int32
	var DN, DO, DP, oL, oM, ak, oN, ek, DQ, DR, DS, DT, fp, DU, DV, DW int32
	var DX, ah, oO, oP, DY, DZ, D0, oQ, oR, D1, D2, D3, oS, oT, D4, D5 int32
	var D6, oU, oV, D7, D8, D9, oW, oX, Ea, Eb, Ec, fq, oY, Ed, Ee, Ef int32
	var dk, Eg, Eh, Ei, Ej, aV, Ek, oZ, o0, o1, o2, o3, o4, o5, o6, El int32
	var Em, En, o7, o8, ad, fr, bO, Eo, Ep, Eq, Er, Y, o9, pa, Es, Et int32
	var Eu, pb, pc, Ev, Ew, Ex, pd, pe, Ey, Ez, EA, fs, pf, EB, EC, ED int32
	var dl, EE, EF, EG, EH, aW, EI, pg, ph, pi, pj, pk, pl, pm, pn, EJ int32
	var EK, EL, po, pp, at, pq, ft, pr, EM, EN, EO, fu, ps, EP, EQ, ER int32
	var dm, ES, ET, EU, EV, a8, EW, dn, pt, pu, EX, EY, EZ, pv, pw, aD int32
	var px, py, E0, E1, E2, pz, pA, E3, E4, E5, fv, pB, E6, E7, E8, do int32
	var E9, Fa, Fb, Fc, a9, Fd, dp, pC, pD, Fe, Ff, Fg, pE, pF, al, pG int32
	var el, pH, Fh, Fi, Fj, pI, pJ, Fk, Fl, Fm, fw, pK, Fn, Fo, Fp, dq int32
	var Fq, Fr, Fs, Ft, ba, Fu, dr, pL, pM, Fv, Fw, Fx, pN, pO, aX, pP int32
	var pQ, Fy, Fz, FA, fx, pR, FB, FC, FD, ds, FE, FF, FG, FH, bb, FI int32
	var dt, pS, pT, FJ, FK, FL, pU, pV, au, pW, fy, pX, FM, FN, FO, fz int32
	var pY, FP, FQ, FR, du, FS, FT, FU, FV, bc, FW, dv, pZ, p0, FX, FY int32
	var FZ, p1, p2, ae, fA, p3, F0, F1, F2, F3, Z, p4, dw, p5, F4, F5 int32
	var F6, p6, p7, F7, F8, F9, p8, p9, Ga, Gb, Gc, fB, qa, Gd, Ge, Gf int32
	var dx, Gg, Gh, Gi, Gj, aY, Gk, qb, qc, qd, qe, qf, qg, qh, qi, Gl int32
	var Gm, Gn, qj, qk, av, ql, fC, qm, Go, Gp, Gq, fD, qn, Gr, Gs, Gt int32
	var dy, Gu, Gv, Gw, Gx, bd, Gy, dz, qo, qp, Gz, GA, GB, qq, qr, GC int32
	var GD, aZ, em, aw, qs, qt, GE, GF, GG, qu, GH, GI, GJ, dA, GK, GL int32
	var GM, GN, bP, GO, dB, qv, cB, qw, qx, qy, qz, dC, qA, GP, GQ, GR int32
	var qB, qC, GS, GT, GU, be, fE, GV, GW, cC, GX, cD, qD, qE, cE, qF int32
	var qG, qH, qI, fF, qJ, GY, GZ, G4, qK, qL, Ha, Hb, cF, Hc, cG, qM int32
	var qN, qO, qP, Hd, He, Hf, qQ, qR, ax, qS, fG, qT, Hg, Hh, Hi, fH int32
	var qU, Hj, Hk, Hl, dD, Hm, Hn, Ho, Hp, bf, Hq, dE, qV, qW, Hr, Hs int32
	var Ht, qX, qY, a0, qZ, q0, Hu, Hv, Hw, fI, q1, Hx, Hy, Hz, dF, HA int32
	var HB, HC, HD, bg, HE, dG, q2, q3, HF, HG, HH, q4, q5, am, q6, en int32
	var q7, HI, HJ, HK, q8, q9, HL, HM, HN, fJ, ra, HO, HP, HQ, dH, HR int32
	var HS, HT, HU, a1, HV, HW, fK, rb, dI, rc, rd, HX, HY, HZ, re, rf int32
	var aE, rg, rh, H0, H1, H2, ri, rj, H3, H4, H5, fL, rk, H6, H7, H8 int32
	var dJ, H9, Ia, Ib, Ic, bh, Id, dK, rl, rm, Ie, If, Ig, rn, ro, an int32
	var rp, eo, rq, Ih, Ii, Ij, rr, rs, Ik, Il, Im, fM, rt, In, Io, Ip int32
	var dL, Iq, Ir, Is, It, bi, Iu, dM, ru, rv, Iv, Iw, Ix, rw, rx, aF int32
	var ry, rz, Iy, Iz, IA, rA, rB, IB, IC, ID, fN, rC, IE, IF, IG, dN int32
	var IH, II, IJ, IK, bj, IL, dO, rD, rE, IM, IN, IO, rF, rG, ao, rH int32
	var ep, rI, IP, IQ, IR, rJ, rK, IS, IT, IU, fO, rL, IV, IW, IX, dP int32
	var IY, IZ, I0, I1, bk, I2, dQ, rM, rN, I3, I4, I5, rO, rP, cH, rQ int32
	var rR, I6, I7, I8, rS, rT, w, x, y, z, eq, er, fP, fQ, es, bQ int32
	var aG, aH, aI, rU, a2, bR, dR, B, C, D, rV, dS, rW, rX, E, F int32
	var S, T, U, rY, l, s, t, u, v, rZ, r0, fR, n, o, p, q int32
	var r, r1, r2, dT, dU, dV, dW, g, h, i, j, r3, r4, dX, dY, dZ int32
	var I, J, K, L, r5, r6, bS, bT, bU, et, r7, r8, r9, I9, Ja, Jb int32
	var fS, fT, sa, sb, d, e, f, Jc, sc, Jd, Je, fU, sd, eu, Jf, se int32
	var sf, Jg, Jh, Ji, Jj, a3, Jk, Jl, sg, fV, fW int32
	var Jm, Jn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sq, wx, wR, wZ, yC, zh, zw, zL, z0, Af, As, AR, BX, CT, C6, Df
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Dy, DM, Ek, EI, EW, Fd, Fu, FI, FW, Gk, Gy, GO, Hq, HE, HV, Id
	_, _, _ = Iu, IL, I2
	sh = m.G0
	b = sh - 256
	m.G0 = b
	si = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[0])))
	if fX == 0 {
		goto cm
	}
	if fX != l0 {
		goto cn
	}
	fV = 0
	fW = b
ab:
	m.G0 = fW + 256
	return fV
cm:
	fY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fY {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fY + 1
co:
	fZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[0]))) = l0
	d0 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[1]))) = d0
	ev = 0
	if d0 != 0 {
		goto cp
	}
	d = b
	e = ev
	f = 1
a:
	Jc = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[0])))
	if sc == 0 {
		goto cq
	}
	Jd = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[1])))
	if e^1|base.B2i32(Je == 0) != 0 {
		eu = sc
		goto cr
	}
	fU = m.G1
	Fn969(m, fU+85138, f, fU+4316)
	a = m.M
	sd = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[0])))
	if sd == 0 {
		a3 = d
		goto m
	}
	eu = sd
cr:
	Jf = m.G1
	*(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[0]))) = 0
	se = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < se {
		a3 = d
		goto m
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = sf
	if sf != 0 {
		a3 = d
		goto m
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	a3 = d
m:
	Jk = m.G1
	Jl = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[0])))
	if Jl != 0 {
		goto cs
	}
	sg = -1
ct:
	fV = sg
	fW = a3
	goto ab
cn:
	sj = m.G1
	sk = m.G6
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	m.Env.PyErr_SetString(m, sl, sj+94555)
	a = m.M
	fV = -1
	fW = b
	goto ab
cp:
	f0 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < f0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = f0 + 1
cu:
	f1 = m.G1
	f2 = m.Env.PyImport_AddModuleRef(m, f1+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[2]))) = f2
	if f2 == 0 {
		d = b
		e = ev
		f = 1
		goto a
	}
	f3 = m.G1
	f4 = m.Env.PyImport_AddModuleRef(m, f3+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[3]))) = f4
	if f4 == 0 {
		d = b
		e = ev
		f = 1
		goto a
	}
	f5 = 0
	ew = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[0])))
	sn = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[2])))
	so = m.Env.PyObject_SetAttrString(m, sm, ew+76223, sn)
	a = m.M
	if !(f5 <= so) {
		d = b
		e = f5
		f = 1
		goto a
	}
	sp = m.G7
	ex = *(*int32)(unsafe.Add(a, uint32(sp)))
	if ex&-65536 == 51314688 {
		goto cv
	}
	f6 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ex) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ex)>>(uint(f6)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ey = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ey + 85143
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ey + 49329
	f7 = b + 48
	sq = m.Env.PyOS_snprintf(m, f7, int32(200), ey+66380, b+f6)
	a = m.M
	f8 = 1
	ez = 0
	sr = m.Env.PyErr_WarnEx(m, ez, f7, f8)
	a = m.M
	if sr < ez {
		d = b
		e = ez
		f = f8
		goto a
	}
cv:
	f9 = 0
	ss = m.G1
	ga = m.Env.PyTuple_New(m, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[4]))) = ga
	if ga == 0 {
		d = b
		e = f9
		f = 1
		goto a
	}
	gb = 0
	gc = m.G1
	gd = m.Env.PyBytes_FromStringAndSize(m, gc+95378, gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[5]))) = gd
	if gd == 0 {
		d = b
		e = gb
		f = 1
		goto a
	}
	ge = 0
	gf = m.G1
	gg = m.Env.PyUnicode_FromStringAndSize(m, gf+95378, ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[6]))) = gg
	if gg == 0 {
		d = b
		e = ge
		f = 1
		goto a
	}
	eA = 0
	af = m.Env.PyBytes_FromStringAndSize(m, eA, int32(7103))
	a = m.M
	if af == eA {
		d = b
		e = eA
		f = 1
		goto a
	}
	cI = af + 16
	gh = 0
	gi = gh
	eB = gh
cw:
	st = m.G1
	su = int32(*(*uint8)(unsafe.Add(a, uint32(st+120560+eB))))
	bV = gi
	d1 = su | 65280
	bl = eB + 1
cx:
	if d1&1 == 0 {
		goto cy
	}
	sv = m.G1
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(sv+120560+bl))))
	*(*uint8)(unsafe.Add(a, uint32(cI+bV))) = uint8(sw)
	gj = 1
	d3 = bV + gj
	d4 = bl + gj
cz:
	if 7103 <= uint32(d3) {
		goto cA
	}
	if d1&512 == 0 {
		gi = d3
		eB = d4
		goto cw
	}
	bV = d3
	d1 = int32(uint32(d1) >> 1)
	bl = d4
	goto cx
cA:
	if d4 != 4813 {
		goto cB
	}
	eG = 0
	eH = eG
	d5 = eG
	eI = eG
cC:
	sA = m.G1
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(sA+119072+d5))))
	gn = sB & 127
	gp = 0
	d6 = m.Env.PyUnicode_DecodeUTF8(m, cI+eH, gn, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d6
	if d6 == gp {
		d7 = d6
		goto ac
	}
	if uint32(eI) < 34 {
		d7 = d6
		goto ac
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	sC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d7 = sC
ac:
	if d7 != 0 {
		goto cD
	}
	gq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gq {
		goto ad
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gr
	if gr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ad:
	d = b
	e = 0
	f = 1
	goto a
cy:
	gk = bl + 2
	sx = m.G1
	gl = sx + 120560 + bl
	gm = int32(*(*int8)(unsafe.Add(a, uint32(gl))))
	eC = gm & 255
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(gl+1))))
	if gm <= -1 {
		goto cE
	}
	eD = gk
	d2 = cJ
	eE = eC
ae:
	eF = d2 + 3
	if eF == 0 {
		goto cF
	}
	base.MemoryCopy(m, cI+bV, cI+(bV-(eE+d2))+-3, eF)
cF:
	d3 = eF + bV
	d4 = eD
	goto cz
cE:
	if !(base.I32_extend8_s(cJ) < 0) {
		eD = gk
		d2 = cJ & 31
		eE = cJ<<2&384 + eC
		goto ae
	}
	sy = m.G1
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(sy+120560+bl+2))))
	eD = bl + 3
	d2 = sz
	eE = cJ<<7&16256 + eC
	goto ae
cB:
	I9 = m.G1
	Ja = m.G6
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja)))
	m.Env.PyErr_SetString(m, Jb, I9+64509)
	a = m.M
	fS = 1
	fT = 0
	sa = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < sa {
		d = b
		e = fT
		f = fS
		goto a
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = sb
	if sb != 0 {
		d = b
		e = fT
		f = fS
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	d = b
	e = fT
	f = fS
	goto a
cG:
	eJ = gs
	d8 = -136
cH:
	gu = m.G1
	sE = int32(*(*uint16)(unsafe.Add(a, uint32(gu+120416+d8+136))))
	gv = sE & 511
	gw = m.Env.PyBytes_FromStringAndSize(m, cI+eJ, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gu+819892+d8+1812))) = gw
	if gw != 0 {
		goto cI
	}
	eK = 1
	eL = 0
	gx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gx {
		d = b
		e = eL
		f = eK
		goto a
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gy
	if gy != 0 {
		d = b
		e = eL
		f = eK
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	d = b
	e = eL
	f = eK
	goto a
cD:
	sD = m.G1
	*(*int32)(unsafe.Add(a, uint32(sD+819892+d5+344))) = d7
	gs = eH + gn
	gt = eI + 1
	if gt != 333 {
		eH = gs
		d5 = d5 + 4
		eI = gt
		goto cC
	}
	goto cG
cJ:
	gA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gA {
		goto af
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gB
	if gB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
af:
	eM = 344
cK:
	eN = 1
	eO = 0
	sF = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(sF+819892+eM)))
	sH = m.Env.PyObject_Hash(m, sG)
	a = m.M
	if sH == -1 {
		d = b
		e = eO
		f = eN
		goto a
	}
	gC = eM + 4
	if gC != 1812 {
		eM = gC
		goto cK
	}
	sI = m.G1
	gD = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[7]))) = gD
	if gD == 0 {
		d = b
		e = eO
		f = eN
		goto a
	}
	sJ = m.G1
	gE = m.Env.PyLong_FromLong(m, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[8]))) = gE
	if gE == 0 {
		d = b
		e = eO
		f = eN
		goto a
	}
	sK = m.Env.PyErr_Occurred(m)
	a = m.M
	if sK != 0 {
		goto j
	}
	gF = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if gF == 0 {
		goto r
	}
	sL = m.G1
	cK = m.Env.PyUnicode_FromStringAndSize(m, sL+82819, int32(9))
	a = m.M
	if cK == 0 {
		goto r
	}
	cL = m.Env.PyObject_GetItem(m, gF, cK)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gG {
		goto ag
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = gH
	if gH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ag:
	if cL == 0 {
		goto r
	}
	gI = m.Env.PyObject_IsTrue(m, cL)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gJ {
		goto ah
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gK
	if gK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ah:
	if gI == -1 {
		goto r
	}
	sM = m.G1
	*(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[9]))) = gI
cL:
	sP = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = sP
	gM = 1
	cM = m.Env.PyTuple_Pack(m, gM, b)
	a = m.M
	if cM == 0 {
		goto cM
	}
	gN = m.G1
	gO = Fn948(m, 0, gN+644160, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[10]))) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gP {
		gR = gO
		goto cN
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = gQ
	if gQ != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
cO:
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[10])))
	gR = sR
cN:
	if gR != 0 {
		goto ai
	}
cM:
	sS = m.Env.PyErr_Occurred(m)
	a = m.M
	if sS == 0 {
		goto ai
	}
	d = b
	e = gM
	f = 1
	goto a
cI:
	gz = d8 + 4
	if gz != 0 {
		eJ = eJ + gv
		d8 = gz
		goto cH
	}
	goto cJ
j:
	r9 = 1
	d = b
	e = r9
	f = r9
	goto a
r:
	gL = 1
	sN = m.G1
	*(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[9]))) = gL
	sO = m.Env.PyErr_Occurred(m)
	a = m.M
	if sO == 0 {
		goto cL
	}
	d = b
	e = gL
	f = 1
	goto a
ai:
	sT = m.Env.PyErr_Occurred(m)
	a = m.M
	if sT != 0 {
		goto j
	}
	eP = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[10])))
	gS = Fn948(m, sU, eP+644248, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[11]))) = gS
	if gS != 0 {
		goto cP
	}
	sV = m.Env.PyErr_Occurred(m)
	a = m.M
	if sV != 0 {
		goto j
	}
cP:
	sW = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[12])))
	if sX == 0 {
		goto cQ
	}
	eQ = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[0])))
	sZ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[13])))
	s0 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[14])))
	s1 = m.Env.PyObject_SetAttr(m, sY, sZ, s0)
	a = m.M
	if s1 < 0 {
		goto j
	}
cQ:
	eR = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if eR == 0 {
		goto j
	}
	s2 = m.G1
	s3 = m.Env.PyDict_GetItemString(m, eR, s2+85143)
	a = m.M
	if s3 != 0 {
		goto cR
	}
	gT = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[0])))
	s5 = m.Env.PyDict_SetItemString(m, eR, gT+85143, s4)
	a = m.M
	if s5 < 0 {
		goto j
	}
cR:
	s6 = Fn949(m)
	a = m.M
	if s6 < 0 {
		goto j
	}
	s7 = Fn950(m)
	a = m.M
	if s7 < 0 {
		goto j
	}
	s8 = Fn951(m)
	a = m.M
	if s8 < 0 {
		goto j
	}
	s9 = Fn952(m)
	a = m.M
	if s9 < 0 {
		goto j
	}
	ta = Fn953(m)
	a = m.M
	if ta < 0 {
		goto j
	}
	tb = Fn954(m)
	a = m.M
	if tb < 0 {
		goto j
	}
	tc = Fn955(m)
	a = m.M
	if tc < 0 {
		goto j
	}
	td = Fn956(m)
	a = m.M
	if td < 0 {
		goto j
	}
	d9 = 0
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[15])))
	bW = Fn957(m, tf, d9, d9)
	a = m.M
	if bW == d9 {
		goto j
	}
	gU = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[1])))
	th = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[15])))
	ti = m.Env.PyDict_SetItem(m, tg, th, bW)
	a = m.M
	if 0 <= ti {
		goto cS
	}
	S = bW
	T = 1
	U = d9
i:
	rY = 0
	l = S
	s = T
	t = U
	u = rY
	v = rY
c:
	rZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < rZ {
		goto aj
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = r0
	if r0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aj:
	fR = 0
	if u == fR {
		dT = s
		dU = t
		dV = v
		dW = fR
		goto v
	}
	n = s
	o = t
	p = u
	q = v
	r = fR
d:
	r1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < r1 {
		dT = n
		dU = o
		dV = q
		dW = r
		goto v
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = r2
	if r2 != 0 {
		dT = n
		dU = o
		dV = q
		dW = r
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	dT = n
	dU = o
	dV = q
	dW = r
v:
	if dV == 0 {
		dX = dT
		dY = dU
		dZ = dW
		goto w
	}
	g = dT
	h = dU
	i = dV
	j = dW
b:
	r3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r3 {
		dX = g
		dY = h
		dZ = j
		goto w
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = r4
	if r4 != 0 {
		dX = g
		dY = h
		dZ = j
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	dX = g
	dY = h
	dZ = j
w:
	if dY == 0 {
		bS = b
		bT = dX
		bU = dZ
		goto x
	}
	I = b
	J = dX
	K = dY
	L = dZ
h:
	r5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < r5 {
		bS = I
		bT = J
		bU = L
		goto x
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = r6
	if r6 != 0 {
		bS = I
		bT = J
		bU = L
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	bS = I
	bT = J
	bU = L
x:
	et = 1
	if bU == 0 {
		d = bS
		e = et
		f = bT
		goto a
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < r7 {
		d = bS
		e = et
		f = bT
		goto a
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = r8
	if r8 != 0 {
		d = bS
		e = et
		f = bT
		goto a
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	d = bS
	e = et
	f = bT
	goto a
cS:
	gV = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gV {
		goto ak
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gW
	if gW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ak:
	ea = 0
	tj = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[16])))
	bX = Fn957(m, tk, ea, ea)
	a = m.M
	if bX == 0 {
		d = b
		e = 1
		f = 2
		goto a
	}
	gX = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[1])))
	tm = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[16])))
	tn = m.Env.PyDict_SetItem(m, tl, tm, bX)
	a = m.M
	if !(0 <= tn) {
		S = bX
		T = 2
		U = ea
		goto i
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gY {
		goto al
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gZ
	if gZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
al:
	g0 = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = to
	g1 = 1
	tp = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[18])))
	bm = Fn957(m, tp, b+48, g1)
	a = m.M
	if bm == 0 {
		d = b
		e = g1
		f = 3
		goto a
	}
	g2 = 3
	tq = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[17])))
	bY = Fn958(m, bm, g3)
	a = m.M
	if bY == 0 {
		S = bm
		T = g2
		U = ea
		goto i
	}
	g4 = 0
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[1])))
	tt = m.Env.PyDict_SetItem(m, ts, g3, bY)
	a = m.M
	if tt < g4 {
		w = bm
		x = g2
		y = g4
		z = bY
		goto e
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < g5 {
		goto am
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = g6
	if g6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
am:
	g7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g7 {
		goto an
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g8
	if g8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
an:
	tu = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g9
	eS = 1
	bn = Fn957(m, g9, b+48, eS)
	a = m.M
	if bn != 0 {
		goto cT
	}
	d = b
	e = eS
	f = 4
	goto a
g:
	S = E
	T = F
	U = 0
	goto i
ao:
	n = 114
	o = 0
	p = c
	q = rW
	r = rX
	goto d
p:
	rW = ar
	rX = dS
	goto ao
f:
	rV = 0
	n = B
	o = rV
	p = C
	q = D
	r = rV
	goto d
q:
	B = dR
	C = c
	D = 0
	goto f
ap:
	n = eh
	o = a5
	p = c
	q = me
	r = 0
	goto d
n:
	n = fh
	o = ac
	p = c
	q = bR
	r = 0
	goto d
l:
	n = fh
	o = ac
	p = c
	q = X
	r = a2
	goto d
k:
	rU = 0
	n = aG
	o = rU
	p = aH
	q = rU
	r = aI
	goto d
o:
	n = ek
	o = 0
	p = ak
	q = ah
	r = bQ
	goto d
s:
	g = 384
	h = 0
	i = aD
	j = es
	goto b
y:
	g = 409
	h = 0
	i = aX
	j = fQ
	goto b
z:
	g = 492
	h = 0
	i = a0
	j = fP
	goto b
t:
	g = 509
	h = 0
	i = aE
	j = er
	goto b
u:
	g = 541
	h = 0
	i = aF
	j = eq
	goto b
e:
	l = w
	s = x
	t = y
	u = z
	v = 0
	goto c
cT:
	ha = 4
	tv = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[19])))
	bZ = Fn958(m, bn, hb)
	a = m.M
	if bZ == 0 {
		E = bn
		F = ha
		goto g
	}
	hc = 0
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[1])))
	ty = m.Env.PyDict_SetItem(m, tx, hb, bZ)
	a = m.M
	if ty < hc {
		w = bn
		x = ha
		y = hc
		z = bZ
		goto e
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hd {
		goto aq
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = he
	if he != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aq:
	hf = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hf {
		goto ar
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hg
	if hg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ar:
	eT = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tz
	tA = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tA
	tB = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[22])))
	ay = Fn957(m, tB, b+48, 2)
	a = m.M
	if ay == 0 {
		d = b
		e = eS
		f = 5
		goto a
	}
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[21])))
	eb = 5
	hj = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[20])))
	b0 = Fn958(m, ay, hj)
	a = m.M
	if b0 == 0 {
		E = ay
		F = eb
		goto g
	}
	hk = 0
	tC = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[1])))
	tE = m.Env.PyDict_SetItem(m, tD, hj, b0)
	a = m.M
	if tE < hk {
		w = ay
		x = eb
		y = hk
		z = b0
		goto e
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hl {
		goto as
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hm
	if hm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
as:
	b1 = Fn958(m, ay, hi)
	a = m.M
	if b1 == 0 {
		E = ay
		F = eb
		goto g
	}
	hn = 0
	tF = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[1])))
	tH = m.Env.PyDict_SetItem(m, tG, hi, b1)
	a = m.M
	if tH < hn {
		w = ay
		x = eb
		y = hn
		z = b1
		goto e
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ho {
		goto at
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hp
	if hp != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
at:
	hq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hq {
		goto au
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hr
	if hr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
au:
	hs = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tI
	ht = 1
	tJ = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[24])))
	bo = Fn957(m, tJ, b+48, ht)
	a = m.M
	if bo == 0 {
		d = b
		e = ht
		f = 6
		goto a
	}
	hu = 6
	tK = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[23])))
	b2 = Fn958(m, bo, hv)
	a = m.M
	if b2 == 0 {
		E = bo
		F = hu
		goto g
	}
	hw = 0
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[1])))
	tN = m.Env.PyDict_SetItem(m, tM, hv, b2)
	a = m.M
	if tN < hw {
		w = bo
		x = hu
		y = hw
		z = b2
		goto e
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hx {
		goto av
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hy
	if hy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
av:
	hz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hz {
		goto aw
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hA
	if hA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aw:
	hB = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tO
	ec = 1
	tP = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[26])))
	bp = Fn957(m, tP, b+48, ec)
	a = m.M
	if bp == 0 {
		d = b
		e = ec
		f = 7
		goto a
	}
	hC = 7
	tQ = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[25])))
	b3 = Fn958(m, bp, hD)
	a = m.M
	if b3 == 0 {
		E = bp
		F = hC
		goto g
	}
	hE = 0
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[1])))
	tT = m.Env.PyDict_SetItem(m, tS, hD, b3)
	a = m.M
	if tT < hE {
		w = bp
		x = hC
		y = hE
		z = b3
		goto e
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hF {
		goto ax
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hG
	if hG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ax:
	hH = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hH {
		goto ay
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hI
	if hI != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ay:
	bq = m.G1
	Jm = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Jm
	tU = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tU
	tV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = tV
	tW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tW
	tX = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tX
	tY = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tY
	tZ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[33])))
	b4 = Fn957(m, tZ, b+48, 7)
	a = m.M
	if b4 == 0 {
		d = b
		e = ec
		f = 8
		goto a
	}
	b5 = m.G1
	Jn = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Jn
	t0 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t0
	t1 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t1
	t2 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t2
	t3 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t3
	t4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t4
	eU = 0
cU:
	hJ = *(*int32)(unsafe.Add(a, uint32(b+48+eU)))
	b6 = Fn958(m, b4, hJ)
	a = m.M
	if b6 == 0 {
		goto az
	}
	t5 = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[1])))
	t7 = m.Env.PyDict_SetItem(m, t6, hJ, b6)
	a = m.M
	if t7 < 0 {
		goto az
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hK {
		goto aA
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = hL
	if hL != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aA:
	hM = eU + 4
	if hM != 28 {
		eU = hM
		goto cU
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hN {
		goto aB
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hO
	if hO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aB:
	eV = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t8
	t9 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t9
	ua = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[36])))
	az = Fn957(m, ua, b+48, 2)
	a = m.M
	if az != 0 {
		goto cV
	}
	d = b
	e = ec
	f = 18
	goto a
az:
	w = b4
	x = 8
	y = 0
	z = b6
	goto e
cV:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[35])))
	ed = 18
	hR = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[34])))
	b7 = Fn958(m, az, hR)
	a = m.M
	if b7 == 0 {
		E = az
		F = ed
		goto g
	}
	hS = 0
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[1])))
	ud = m.Env.PyDict_SetItem(m, uc, hR, b7)
	a = m.M
	if ud < hS {
		w = az
		x = ed
		y = hS
		z = b7
		goto e
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hT {
		goto aC
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hU
	if hU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aC:
	b8 = Fn958(m, az, hQ)
	a = m.M
	if b8 == 0 {
		E = az
		F = ed
		goto g
	}
	hV = 0
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[1])))
	ug = m.Env.PyDict_SetItem(m, uf, hQ, b8)
	a = m.M
	if ug < hV {
		w = az
		x = ed
		y = hV
		z = b8
		goto e
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hW {
		goto aD
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hX
	if hX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aD:
	hY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hY {
		goto aE
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hZ
	if hZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aE:
	h0 = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uh
	ee = 1
	ui = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[38])))
	br = Fn957(m, ui, b+48, ee)
	a = m.M
	if br == 0 {
		d = b
		e = ee
		f = 19
		goto a
	}
	h1 = 19
	uj = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[37])))
	b9 = Fn958(m, br, h2)
	a = m.M
	if b9 == 0 {
		E = br
		F = h1
		goto g
	}
	h3 = 0
	uk = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[1])))
	um = m.Env.PyDict_SetItem(m, ul, h2, b9)
	a = m.M
	if um < h3 {
		w = br
		x = h1
		y = h3
		z = b9
		goto e
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < h4 {
		goto aF
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = h5
	if h5 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aF:
	h6 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h6 {
		goto aG
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = h7
	if h7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aG:
	ef = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = un
	uo = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uo
	up = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = up
	uq = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[42])))
	ai = Fn957(m, uq, b+48, 3)
	a = m.M
	if ai == 0 {
		d = b
		e = ee
		f = 20
		goto a
	}
	eW = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[41])))
	h9 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[40])))
	ca = 20
	ia = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[39])))
	cb = Fn958(m, ai, ia)
	a = m.M
	if cb == 0 {
		E = ai
		F = ca
		goto g
	}
	ib = 0
	ur = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[1])))
	ut = m.Env.PyDict_SetItem(m, us, ia, cb)
	a = m.M
	if ut < ib {
		w = ai
		x = ca
		y = ib
		z = cb
		goto e
	}
	ic = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ic {
		goto aH
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = id
	if id != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aH:
	cc = Fn958(m, ai, h9)
	a = m.M
	if cc == 0 {
		E = ai
		F = ca
		goto g
	}
	ie = 0
	uu = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[1])))
	uw = m.Env.PyDict_SetItem(m, uv, h9, cc)
	a = m.M
	if uw < ie {
		w = ai
		x = ca
		y = ie
		z = cc
		goto e
	}
	ig = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ig {
		goto aI
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ih
	if ih != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aI:
	cd = Fn958(m, ai, h8)
	a = m.M
	if cd == 0 {
		E = ai
		F = ca
		goto g
	}
	ii = 0
	ux = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[1])))
	uz = m.Env.PyDict_SetItem(m, uy, h8, cd)
	a = m.M
	if uz < ii {
		w = ai
		x = ca
		y = ii
		z = cd
		goto e
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ij {
		goto aJ
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ik
	if ik != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aJ:
	il = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < il {
		goto aK
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = im
	if im != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aK:
	ce = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uA
	uB = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uB
	uC = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uC
	uD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = uD
	uE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uE
	uF = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[48])))
	O = Fn957(m, uF, b+48, 5)
	a = m.M
	if O == 0 {
		d = b
		e = ee
		f = 21
		goto a
	}
	cN = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[47])))
	io = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[46])))
	ip = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[45])))
	iq = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[44])))
	aA = 21
	ir = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[43])))
	cf = Fn958(m, O, ir)
	a = m.M
	if cf == 0 {
		E = O
		F = aA
		goto g
	}
	is = 0
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[1])))
	uI = m.Env.PyDict_SetItem(m, uH, ir, cf)
	a = m.M
	if uI < is {
		w = O
		x = aA
		y = is
		z = cf
		goto e
	}
	it = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < it {
		goto aL
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iu
	if iu != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aL:
	cg = Fn958(m, O, iq)
	a = m.M
	if cg == 0 {
		E = O
		F = aA
		goto g
	}
	iv = 0
	uJ = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[1])))
	uL = m.Env.PyDict_SetItem(m, uK, iq, cg)
	a = m.M
	if uL < iv {
		w = O
		x = aA
		y = iv
		z = cg
		goto e
	}
	iw = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iw {
		goto aM
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ix
	if ix != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aM:
	ch = Fn958(m, O, ip)
	a = m.M
	if ch == 0 {
		E = O
		F = aA
		goto g
	}
	iy = 0
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[1])))
	uO = m.Env.PyDict_SetItem(m, uN, ip, ch)
	a = m.M
	if uO < iy {
		w = O
		x = aA
		y = iy
		z = ch
		goto e
	}
	iz = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iz {
		goto aN
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iA
	if iA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aN:
	ci = Fn958(m, O, io)
	a = m.M
	if ci == 0 {
		E = O
		F = aA
		goto g
	}
	iB = 0
	uP = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[1])))
	uR = m.Env.PyDict_SetItem(m, uQ, io, ci)
	a = m.M
	if uR < iB {
		w = O
		x = aA
		y = iB
		z = ci
		goto e
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iC {
		goto aO
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iD
	if iD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aO:
	cj = Fn958(m, O, in)
	a = m.M
	if cj == 0 {
		E = O
		F = aA
		goto g
	}
	iE = 0
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[1])))
	uU = m.Env.PyDict_SetItem(m, uT, in, cj)
	a = m.M
	if !(iE <= uU) {
		l = O
		s = aA
		t = 0
		u = cj
		v = iE
		goto c
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iF {
		goto aP
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iG
	if iG != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aP:
	iH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iH {
		goto aQ
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iI
	if iI != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aQ:
	iJ = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uV
	iK = 1
	uW = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[48])))
	bs = Fn957(m, uW, b+48, iK)
	a = m.M
	if bs == 0 {
		d = b
		e = iK
		f = 22
		goto a
	}
	iL = 22
	uX = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[49])))
	ck = Fn958(m, bs, iM)
	a = m.M
	if ck == 0 {
		E = bs
		F = iL
		goto g
	}
	iN = 0
	uY = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[1])))
	u0 = m.Env.PyDict_SetItem(m, uZ, iM, ck)
	a = m.M
	if !(iN <= u0) {
		l = bs
		s = iL
		t = 0
		u = ck
		v = iN
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iO {
		goto aR
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iP
	if iP != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aR:
	iQ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iQ {
		goto aS
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = iR
	if iR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aS:
	iS = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u1
	iT = 1
	u2 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[48])))
	bt = Fn957(m, u2, b+48, iT)
	a = m.M
	if bt == 0 {
		d = b
		e = iT
		f = 23
		goto a
	}
	iU = 23
	u3 = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[50])))
	cl = Fn958(m, bt, iV)
	a = m.M
	if cl == 0 {
		E = bt
		F = iU
		goto g
	}
	iW = 0
	u4 = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[1])))
	u6 = m.Env.PyDict_SetItem(m, u5, iV, cl)
	a = m.M
	if !(iW <= u6) {
		l = bt
		s = iU
		t = 0
		u = cl
		v = iW
		goto c
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iX {
		goto aT
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iY
	if iY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aT:
	iZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iZ {
		goto aU
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = i0
	if i0 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aU:
	i1 = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u7
	i2 = 1
	u8 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[48])))
	bu = Fn957(m, u8, b+48, i2)
	a = m.M
	if bu == 0 {
		d = b
		e = i2
		f = 24
		goto a
	}
	i3 = 24
	u9 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[51])))
	cm = Fn958(m, bu, i4)
	a = m.M
	if cm == 0 {
		E = bu
		F = i3
		goto g
	}
	i5 = 0
	va = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[1])))
	vc = m.Env.PyDict_SetItem(m, vb, i4, cm)
	a = m.M
	if !(i5 <= vc) {
		l = bu
		s = i3
		t = 0
		u = cm
		v = i5
		goto c
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < i6 {
		goto aV
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = i7
	if i7 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aV:
	i8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < i8 {
		goto aW
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = i9
	if i9 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aW:
	ja = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vd
	jb = 1
	ve = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[53])))
	bv = Fn957(m, ve, b+48, jb)
	a = m.M
	if bv == 0 {
		d = b
		e = jb
		f = 25
		goto a
	}
	jc = 25
	vf = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[52])))
	cn = Fn958(m, bv, vg)
	a = m.M
	if cn == 0 {
		E = bv
		F = jc
		goto g
	}
	jd = 0
	je = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[1])))
	vi = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[54])))
	vj = m.Env.PyDict_SetItem(m, vh, vi, cn)
	a = m.M
	if !(jd <= vj) {
		l = bv
		s = jc
		t = 0
		u = cn
		v = jd
		goto c
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jf {
		goto aX
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jg
	if jg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aX:
	jh = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jh {
		goto aY
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ji
	if ji != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aY:
	jj = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vk
	jk = 1
	vl = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[56])))
	bw = Fn957(m, vl, b+48, jk)
	a = m.M
	if bw == 0 {
		d = b
		e = jk
		f = 26
		goto a
	}
	jl = 26
	vm = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[55])))
	co = Fn958(m, bw, jm)
	a = m.M
	if co == 0 {
		E = bw
		F = jl
		goto g
	}
	jn = 0
	vn = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[1])))
	vp = m.Env.PyDict_SetItem(m, vo, jm, co)
	a = m.M
	if !(jn <= vp) {
		l = bw
		s = jl
		t = 0
		u = co
		v = jn
		goto c
	}
	jo = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jo {
		goto aZ
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jp
	if jp != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aZ:
	jq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jq {
		goto a0
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = jr
	if jr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a0:
	js = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vq
	jt = 1
	vr = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[58])))
	bx = Fn957(m, vr, b+48, jt)
	a = m.M
	if bx == 0 {
		d = b
		e = jt
		f = 29
		goto a
	}
	ju = 29
	vs = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[57])))
	cp = Fn958(m, bx, jv)
	a = m.M
	if cp == 0 {
		E = bx
		F = ju
		goto g
	}
	jw = 0
	vt = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[1])))
	vv = m.Env.PyDict_SetItem(m, vu, jv, cp)
	a = m.M
	if !(jw <= vv) {
		l = bx
		s = ju
		t = 0
		u = cp
		v = jw
		goto c
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jx {
		goto a1
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jy
	if jy != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
a1:
	jz = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jz {
		goto a2
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jA
	if jA != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a2:
	jB = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vw
	jC = 1
	vx = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[60])))
	by = Fn957(m, vx, b+48, jC)
	a = m.M
	if by == 0 {
		d = b
		e = jC
		f = 30
		goto a
	}
	jD = 30
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[59])))
	cq = Fn958(m, by, vz)
	a = m.M
	if cq == 0 {
		E = by
		F = jD
		goto g
	}
	jE = 0
	jF = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[1])))
	vB = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[61])))
	vC = m.Env.PyDict_SetItem(m, vA, vB, cq)
	a = m.M
	if !(jE <= vC) {
		l = by
		s = jD
		t = 0
		u = cq
		v = jE
		goto c
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jG {
		goto a3
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jH
	if jH != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
a3:
	jI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jI {
		goto a4
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = jJ
	if jJ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
a4:
	jK = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vD
	jL = 1
	vE = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[60])))
	bz = Fn957(m, vE, b+48, jL)
	a = m.M
	if bz == 0 {
		d = b
		e = jL
		f = 31
		goto a
	}
	jM = 31
	vF = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[62])))
	cr = Fn958(m, bz, jN)
	a = m.M
	if cr == 0 {
		E = bz
		F = jM
		goto g
	}
	jO = 0
	vG = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[1])))
	vI = m.Env.PyDict_SetItem(m, vH, jN, cr)
	a = m.M
	if !(jO <= vI) {
		l = bz
		s = jM
		t = 0
		u = cr
		v = jO
		goto c
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jP {
		goto a5
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jQ
	if jQ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
a5:
	jR = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jR {
		goto a6
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = jS
	if jS != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
a6:
	jT = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vJ
	jU = 1
	vK = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[64])))
	bA = Fn957(m, vK, b+48, jU)
	a = m.M
	if bA == 0 {
		d = b
		e = jU
		f = 32
		goto a
	}
	jV = 32
	vL = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[63])))
	cs = Fn958(m, bA, jW)
	a = m.M
	if cs == 0 {
		E = bA
		F = jV
		goto g
	}
	jX = 0
	vM = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[1])))
	vO = m.Env.PyDict_SetItem(m, vN, jW, cs)
	a = m.M
	if !(jX <= vO) {
		l = bA
		s = jV
		t = 0
		u = cs
		v = jX
		goto c
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jY {
		goto a7
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jZ
	if jZ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
a7:
	j0 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < j0 {
		goto a8
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = j1
	if j1 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a8:
	j2 = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vP
	j3 = 1
	vQ = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[64])))
	bB = Fn957(m, vQ, b+48, j3)
	a = m.M
	if bB == 0 {
		d = b
		e = j3
		f = 33
		goto a
	}
	j4 = 33
	vR = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[65])))
	ct = Fn958(m, bB, j5)
	a = m.M
	if ct == 0 {
		E = bB
		F = j4
		goto g
	}
	j6 = 0
	vS = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[1])))
	vU = m.Env.PyDict_SetItem(m, vT, j5, ct)
	a = m.M
	if !(j6 <= vU) {
		l = bB
		s = j4
		t = 0
		u = ct
		v = j6
		goto c
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < j7 {
		goto a9
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = j8
	if j8 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
a9:
	j9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < j9 {
		goto ba
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ka
	if ka != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ba:
	kb = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vV
	kc = 1
	vW = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[64])))
	bC = Fn957(m, vW, b+48, kc)
	a = m.M
	if bC == 0 {
		d = b
		e = kc
		f = 34
		goto a
	}
	kd = 34
	vX = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[66])))
	cu = Fn958(m, bC, ke)
	a = m.M
	if cu == 0 {
		E = bC
		F = kd
		goto g
	}
	kf = 0
	vY = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[1])))
	v0 = m.Env.PyDict_SetItem(m, vZ, ke, cu)
	a = m.M
	if !(kf <= v0) {
		l = bC
		s = kd
		t = 0
		u = cu
		v = kf
		goto c
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kg {
		goto bb
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kh
	if kh != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bb:
	ki = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ki {
		goto bc
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = kj
	if kj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bc:
	kk = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v1
	cv = 1
	v2 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[68])))
	bD = Fn957(m, v2, b+48, cv)
	a = m.M
	if bD == 0 {
		d = b
		e = cv
		f = 35
		goto a
	}
	kl = 35
	v3 = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[67])))
	cw = Fn958(m, bD, km)
	a = m.M
	if cw == 0 {
		E = bD
		F = kl
		goto g
	}
	kn = 0
	v4 = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[1])))
	v6 = m.Env.PyDict_SetItem(m, v5, km, cw)
	a = m.M
	if !(kn <= v6) {
		l = bD
		s = kl
		t = 0
		u = cw
		v = kn
		goto c
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ko {
		goto bd
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kp
	if kp != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bd:
	kq = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kq {
		goto be
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = kr
	if kr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
be:
	v7 = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[65])))
	cx = Fn959(m, v8)
	a = m.M
	if cx == 0 {
		d = b
		e = cv
		f = 39
		goto a
	}
	ks = 0
	kt = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[1])))
	wa = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[69])))
	wb = m.Env.PyDict_SetItem(m, v9, wa, cx)
	a = m.M
	if !(ks <= wb) {
		S = cx
		T = 39
		U = ks
		goto i
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ku {
		goto bf
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kv
	if kv != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bf:
	wc = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[65])))
	cy = Fn959(m, wd)
	a = m.M
	if cy == 0 {
		d = b
		e = cv
		f = 40
		goto a
	}
	kw = 0
	kx = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[1])))
	wf = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[70])))
	wg = m.Env.PyDict_SetItem(m, we, wf, cy)
	a = m.M
	if !(kw <= wg) {
		S = cy
		T = 40
		U = kw
		goto i
	}
	ky = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ky {
		goto bg
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kz
	if kz != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bg:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		d = b
		e = cv
		f = 43
		goto a
	}
	kA = 0
	cO = 43
	kB = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[71])))
	wi = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[72])))
	wj = m.Env.PyDict_SetItem(m, aa, wh, wi)
	a = m.M
	if wj < kA {
		S = aa
		T = cO
		U = kA
		goto i
	}
	kC = 0
	kD = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[73])))
	wl = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[74])))
	wm = m.Env.PyDict_SetItem(m, aa, wk, wl)
	a = m.M
	if wm < kC {
		S = aa
		T = cO
		U = kC
		goto i
	}
	kE = 0
	kF = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[75])))
	wo = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[74])))
	wp = m.Env.PyDict_SetItem(m, aa, wn, wo)
	a = m.M
	if wp < kE {
		S = aa
		T = cO
		U = kE
		goto i
	}
	eX = 0
	kG = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[76])))
	wr = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[72])))
	ws = m.Env.PyDict_SetItem(m, aa, wq, wr)
	a = m.M
	if ws < eX {
		S = aa
		T = cO
		U = eX
		goto i
	}
	cP = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[77])))
	wu = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[78])))
	wv = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[1])))
	ww = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[79])))
	aJ = Fn960(m, cP+643648, wt, wu, wv, ww)
	a = m.M
	if aJ == 0 {
		S = aa
		T = cO
		U = eX
		goto i
	}
	wx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	wy = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+64)) = eY
	kH = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < kH {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = kH + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = aa
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cQ + 1
	if cQ == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cQ
	if cQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
A:
	eZ = 0
	kI = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[1])))
	wA = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[77])))
	wB = m.Env.PyDict_SetItem(m, wz, wA, aJ)
	a = m.M
	if !(eZ <= wB) {
		B = 43
		C = aJ
		D = eZ
		goto f
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kJ {
		goto bh
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kK
	if kK != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bh:
	wC = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[61])))
	cz = Fn959(m, wD)
	a = m.M
	if cz == 0 {
		d = b
		e = cv
		f = 57
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cz
	V = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if V == 0 {
		B = 57
		C = cz
		D = eZ
		goto f
	}
	kL = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < kL {
		goto bi
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kM
	if kM != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bi:
	kN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kN {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = kN + 1
cX:
	eg = 57
	Q = Fn961(m, V)
	a = m.M
	if Q == 0 {
		kO = 0
		l = V
		s = eg
		t = kO
		u = V
		v = kO
		goto c
	}
	kP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kP {
		goto bj
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kQ
	if kQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bj:
	ab = Fn962(m, Q)
	a = m.M
	if ab == 0 {
		kR = 0
		l = V
		s = eg
		t = kR
		u = kR
		v = Q
		goto c
	}
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[59])))
	wE = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[78])))
	W = Fn963(m, ab, Q, kT, kT, wE)
	a = m.M
	if W == 0 {
		l = V
		s = eg
		t = 0
		u = ab
		v = Q
		goto c
	}
	if Q == V {
		goto cY
	}
	wF = m.G1
	wG = m.Env.PyDict_SetItemString(m, W, wF+76538, V)
	a = m.M
	if wG < 0 {
		l = V
		s = eg
		t = W
		u = ab
		v = Q
		goto c
	}
cY:
	kU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kU {
		goto bk
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kV
	if kV != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bk:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		n = 60
		o = W
		p = ab
		q = Q
		r = 0
		goto d
	}
	e0 = 60
	kW = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[81])))
	wI = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[63])))
	wJ = m.Env.PyDict_SetItem(m, ap, wH, wI)
	a = m.M
	if wJ < 0 {
		l = ap
		s = e0
		t = W
		u = ab
		v = Q
		goto c
	}
	kX = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[76])))
	wL = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[62])))
	wM = m.Env.PyDict_SetItem(m, ap, wK, wL)
	a = m.M
	if wM < 0 {
		l = ap
		s = e0
		t = W
		u = ab
		v = Q
		goto c
	}
	cR = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[82])))
	wO = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[78])))
	wP = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[1])))
	wQ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[83])))
	aK = Fn960(m, cR+643664, wN, wO, wP, wQ)
	a = m.M
	if aK == 0 {
		l = ap
		s = e0
		t = W
		u = ab
		v = Q
		goto c
	}
	wR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = ap
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cS + 1
	if cS == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cS
	if cS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	wS = *(*int32)(unsafe.Add(a, uint32(W)+4))
	wT = m.G9
	wU = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[84])))
	if wS != wT {
		goto cZ
	}
	wV = m.Env.PyDict_SetItem(m, W, kY, aK)
	a = m.M
	kZ = wV
c0:
	if 0 <= kZ {
		goto c1
	}
	n = 60
	o = W
	p = ab
	q = Q
	r = aK
	goto d
cZ:
	wW = m.Env.PyObject_SetItem(m, W, kY, aK)
	a = m.M
	kZ = wW
	goto c0
c1:
	k0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < k0 {
		goto bl
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = k1
	if k1 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bl:
	k2 = 57
	wX = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[59])))
	bE = Fn964(m, ab, wY, Q, W)
	a = m.M
	if bE == 0 {
		n = k2
		o = W
		p = ab
		q = Q
		r = 0
		goto d
	}
	wZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	k3 = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[1])))
	w1 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[59])))
	w2 = m.Env.PyDict_SetItem(m, w0, w1, bE)
	a = m.M
	if w2 < 0 {
		n = k2
		o = W
		p = ab
		q = Q
		r = bE
		goto d
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < k4 {
		goto bm
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = k5
	if k5 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bm:
	k6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < k6 {
		goto bn
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = k7
	if k7 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bn:
	k8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < k8 {
		goto bo
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = k9
	if k9 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bo:
	la = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < la {
		goto bp
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lb
	if lb != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bp:
	H = 1
	k = m.Env.X_PyDict_NewPresized(m, int32(21))
	a = m.M
	if k == 0 {
		d = b
		e = H
		f = 75
		goto a
	}
	lc = 0
	N = 75
	w3 = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[85])))
	w5 = m.G50
	w6 = m.Env.PyDict_SetItem(m, k, w4, w5)
	a = m.M
	if !(lc <= w6) {
		g = N
		h = 0
		i = k
		j = lc
		goto b
	}
	ld = 0
	w7 = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[86])))
	w9 = m.G5
	xa = m.Env.PyDict_SetItem(m, k, w8, w9)
	a = m.M
	if !(ld <= xa) {
		g = N
		h = 0
		i = k
		j = ld
		goto b
	}
	le = 0
	xb = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[87])))
	xd = m.G5
	xe = m.Env.PyDict_SetItem(m, k, xc, xd)
	a = m.M
	if !(le <= xe) {
		g = N
		h = 0
		i = k
		j = le
		goto b
	}
	lf = 0
	xf = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[88])))
	xh = m.G5
	xi = m.Env.PyDict_SetItem(m, k, xg, xh)
	a = m.M
	if !(lf <= xi) {
		g = N
		h = 0
		i = k
		j = lf
		goto b
	}
	lg = 0
	xj = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[89])))
	xl = m.G5
	xm = m.Env.PyDict_SetItem(m, k, xk, xl)
	a = m.M
	if !(lg <= xm) {
		g = N
		h = 0
		i = k
		j = lg
		goto b
	}
	lh = 0
	xn = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[90])))
	xp = m.G5
	xq = m.Env.PyDict_SetItem(m, k, xo, xp)
	a = m.M
	if !(lh <= xq) {
		g = N
		h = 0
		i = k
		j = lh
		goto b
	}
	li = 0
	xr = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[91])))
	xt = m.G5
	xu = m.Env.PyDict_SetItem(m, k, xs, xt)
	a = m.M
	if !(li <= xu) {
		g = N
		h = 0
		i = k
		j = li
		goto b
	}
	lj = 0
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[92])))
	xx = m.G5
	xy = m.Env.PyDict_SetItem(m, k, xw, xx)
	a = m.M
	if !(lj <= xy) {
		g = N
		h = 0
		i = k
		j = lj
		goto b
	}
	lk = 0
	xz = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[93])))
	xB = m.G5
	xC = m.Env.PyDict_SetItem(m, k, xA, xB)
	a = m.M
	if !(lk <= xC) {
		g = N
		h = 0
		i = k
		j = lk
		goto b
	}
	ll = 0
	xD = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[94])))
	xF = m.G5
	xG = m.Env.PyDict_SetItem(m, k, xE, xF)
	a = m.M
	if !(ll <= xG) {
		g = N
		h = 0
		i = k
		j = ll
		goto b
	}
	lm = 0
	xH = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[95])))
	xJ = m.G5
	xK = m.Env.PyDict_SetItem(m, k, xI, xJ)
	a = m.M
	if !(lm <= xK) {
		g = N
		h = 0
		i = k
		j = lm
		goto b
	}
	ln = 0
	xL = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[96])))
	xN = m.G5
	xO = m.Env.PyDict_SetItem(m, k, xM, xN)
	a = m.M
	if !(ln <= xO) {
		g = N
		h = 0
		i = k
		j = ln
		goto b
	}
	lo = 0
	xP = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[97])))
	xR = m.G5
	xS = m.Env.PyDict_SetItem(m, k, xQ, xR)
	a = m.M
	if !(lo <= xS) {
		g = N
		h = 0
		i = k
		j = lo
		goto b
	}
	lp = 0
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[98])))
	xV = m.G5
	xW = m.Env.PyDict_SetItem(m, k, xU, xV)
	a = m.M
	if !(lp <= xW) {
		g = N
		h = 0
		i = k
		j = lp
		goto b
	}
	lq = 0
	xX = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[99])))
	xZ = m.G5
	x0 = m.Env.PyDict_SetItem(m, k, xY, xZ)
	a = m.M
	if !(lq <= x0) {
		g = N
		h = 0
		i = k
		j = lq
		goto b
	}
	lr = 0
	x1 = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[100])))
	x3 = m.G5
	x4 = m.Env.PyDict_SetItem(m, k, x2, x3)
	a = m.M
	if !(lr <= x4) {
		g = N
		h = 0
		i = k
		j = lr
		goto b
	}
	ls = 0
	x5 = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[101])))
	x7 = m.G5
	x8 = m.Env.PyDict_SetItem(m, k, x6, x7)
	a = m.M
	if !(ls <= x8) {
		g = N
		h = 0
		i = k
		j = ls
		goto b
	}
	lt = 0
	x9 = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[102])))
	yb = m.G12
	yc = m.Env.PyDict_SetItem(m, k, ya, yb)
	a = m.M
	if !(lt <= yc) {
		g = N
		h = 0
		i = k
		j = lt
		goto b
	}
	lu = 0
	yd = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[103])))
	yf = m.G5
	yg = m.Env.PyDict_SetItem(m, k, ye, yf)
	a = m.M
	if !(lu <= yg) {
		g = N
		h = 0
		i = k
		j = lu
		goto b
	}
	lv = 0
	yh = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[104])))
	yj = m.G5
	yk = m.Env.PyDict_SetItem(m, k, yi, yj)
	a = m.M
	if !(lv <= yk) {
		g = N
		h = 0
		i = k
		j = lv
		goto b
	}
	lw = 0
	yl = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[105])))
	yn = m.G5
	yo = m.Env.PyDict_SetItem(m, k, ym, yn)
	a = m.M
	if !(lw <= yo) {
		g = N
		h = 0
		i = k
		j = lw
		goto b
	}
	lx = 0
	ly = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[1])))
	yq = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[106])))
	yr = m.Env.PyDict_SetItem(m, yp, yq, k)
	a = m.M
	if !(lx <= yr) {
		g = 74
		h = 0
		i = k
		j = lx
		goto b
	}
	lz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lz {
		goto bq
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lA
	if lA != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bq:
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		d = b
		e = H
		f = 100
		goto a
	}
	lB = 0
	e1 = 100
	lC = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[107])))
	yt = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[57])))
	yu = m.Env.PyDict_SetItem(m, aq, ys, yt)
	a = m.M
	if !(lB <= yu) {
		g = e1
		h = 0
		i = aq
		j = lB
		goto b
	}
	e2 = 0
	lD = m.G1
	yv = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[76])))
	yw = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[108])))
	yx = m.Env.PyDict_SetItem(m, aq, yv, yw)
	a = m.M
	if !(e2 <= yx) {
		g = e1
		h = 0
		i = aq
		j = e2
		goto b
	}
	cT = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[109])))
	yz = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[78])))
	yA = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[1])))
	yB = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[110])))
	a4 = Fn960(m, cT+643680, yy, yz, yA, yB)
	a = m.M
	if a4 == 0 {
		g = e1
		h = 0
		i = aq
		j = e2
		goto b
	}
	yC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+76)) = aq
	cU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cU {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cU + 1
	if cU == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cU
	if cU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
C:
	lE = 0
	lF = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[1])))
	yE = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[109])))
	yF = m.Env.PyDict_SetItem(m, yD, yE, a4)
	a = m.M
	if !(lE <= yF) {
		B = 100
		C = a4
		D = lE
		goto f
	}
	lG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lG {
		goto br
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lH
	if lH != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
br:
	lI = 0
	e3 = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[4])))
	lJ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[111])))
	yH = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[78])))
	c = Fn963(m, lI, yG, lJ, lJ, yH)
	a = m.M
	if c == 0 {
		d = b
		e = H
		f = 114
		goto a
	}
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		lK = 0
		n = 114
		o = lK
		p = c
		q = lI
		r = lK
		goto d
	}
	lL = 0
	lM = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[107])))
	yJ = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[57])))
	yK = m.Env.PyDict_SetItem(m, ar, yI, yJ)
	a = m.M
	if yK < lL {
		dS = lL
		goto p
	}
	lN = 0
	lO = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[112])))
	yM = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[113])))
	yN = m.Env.PyDict_SetItem(m, ar, yL, yM)
	a = m.M
	if yN < lN {
		dS = lN
		goto p
	}
	lP = 0
	lQ = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[114])))
	yP = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[115])))
	yQ = m.Env.PyDict_SetItem(m, ar, yO, yP)
	a = m.M
	if yQ < lP {
		dS = lP
		goto p
	}
	lR = 0
	lS = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[116])))
	yS = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[117])))
	yT = m.Env.PyDict_SetItem(m, ar, yR, yS)
	a = m.M
	if yT < lR {
		dS = lR
		goto p
	}
	yU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yV = m.G9
	yW = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[118])))
	if yU != yV {
		goto c2
	}
	yX = m.Env.PyDict_SetItem(m, c, lT, ar)
	a = m.M
	lU = yX
c3:
	lV = 0
	if lU < lV {
		dS = lV
		goto p
	}
	lW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < lW {
		goto bs
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = lX
	if lX != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bs:
	yZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y0 = m.G9
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[119])))
	l1 = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[114])))
	if yZ != y0 {
		goto c4
	}
	y1 = m.Env.PyDict_SetItem(m, c, l1, lZ)
	a = m.M
	l2 = y1
c5:
	l3 = 0
	if l3 <= l2 {
		goto c6
	}
	B = 117
	C = c
	D = l3
	goto f
c2:
	yY = m.Env.PyObject_SetItem(m, c, lT, ar)
	a = m.M
	lU = yY
	goto c3
c4:
	y2 = m.Env.PyObject_SetItem(m, c, l1, lZ)
	a = m.M
	l2 = y2
	goto c5
c6:
	y3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y4 = m.G9
	y5 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[116])))
	if y3 != y4 {
		goto c7
	}
	y6 = m.G5
	y7 = m.Env.PyDict_SetItem(m, c, l4, y6)
	a = m.M
	l5 = y7
c8:
	e4 = 0
	if e4 <= l5 {
		goto c9
	}
	B = 118
	C = c
	D = e4
	goto f
c7:
	y8 = m.G5
	y9 = m.Env.PyObject_SetItem(m, c, l4, y8)
	a = m.M
	l5 = y9
	goto c8
c9:
	cV = 120
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL == 0 {
		B = cV
		C = c
		D = e4
		goto f
	}
	e5 = 0
	l6 = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[76])))
	zb = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[113])))
	zc = m.Env.PyDict_SetItem(m, aL, za, zb)
	a = m.M
	if !(e5 <= zc) {
		n = cV
		o = 0
		p = c
		q = e5
		r = aL
		goto d
	}
	cW = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[120])))
	ze = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[78])))
	zf = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[1])))
	zg = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[121])))
	bF = Fn960(m, cW+643696, zd, ze, zf, zg)
	a = m.M
	if bF == 0 {
		n = cV
		o = 0
		p = c
		q = e5
		r = aL
		goto d
	}
	zh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+76)) = aL
	cX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cX {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cX + 1
	if cX == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cX
	if cX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
D:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e6
	zi = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF
	bG = Fn965(m, zj, b+52, -2147483647, e6)
	a = m.M
	l7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < l7 {
		goto bt
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = l8
	if l8 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bt:
	if bG == 0 {
		B = cV
		C = c
		D = e6
		goto f
	}
	zk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zl = m.G9
	zm = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[87])))
	if zk != zl {
		goto da
	}
	zn = m.Env.PyDict_SetItem(m, c, l9, bG)
	a = m.M
	ma = zn
db:
	mb = 0
	if mb <= ma {
		goto dc
	}
	n = cV
	o = 0
	p = c
	q = bG
	r = mb
	goto d
da:
	zo = m.Env.PyObject_SetItem(m, c, l9, bG)
	a = m.M
	ma = zo
	goto db
dc:
	mc = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < mc {
		goto bu
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = md
	if md != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bu:
	eh = 125
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 == 0 {
		dR = eh
		goto q
	}
	me = 0
	mf = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[76])))
	zq = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[123])))
	zr = m.Env.PyDict_SetItem(m, a5, zp, zq)
	a = m.M
	if zr < me {
		goto ap
	}
	cY = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[124])))
	zt = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[78])))
	zu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[1])))
	zv = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[125])))
	bH = Fn960(m, cY+643712, zs, zt, zu, zv)
	a = m.M
	if bH == 0 {
		goto ap
	}
	zw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+76)) = a5
	cZ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cZ {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cZ + 1
	if cZ == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cZ
	if cZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e7
	zx = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
	bI = Fn965(m, zy, b+52, -2147483647, e7)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < mg {
		goto bv
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = mh
	if mh != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bv:
	if bI == 0 {
		B = eh
		C = c
		D = e7
		goto f
	}
	zz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zA = m.G9
	zB = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[89])))
	if zz != zA {
		goto dd
	}
	zC = m.Env.PyDict_SetItem(m, c, mi, bI)
	a = m.M
	mj = zC
de:
	mk = 0
	if mk <= mj {
		goto df
	}
	n = eh
	o = 0
	p = c
	q = bI
	r = mk
	goto d
dd:
	zD = m.Env.PyObject_SetItem(m, c, mi, bI)
	a = m.M
	mj = zD
	goto de
df:
	ml = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ml {
		goto bw
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = mm
	if mm != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bw:
	aM = m.Env.PyDict_New(m)
	a = m.M
	if aM == 0 {
		B = 132
		C = c
		D = 0
		goto f
	}
	e8 = 0
	mn = 132
	mo = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[76])))
	zF = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[123])))
	zG = m.Env.PyDict_SetItem(m, aM, zE, zF)
	a = m.M
	if zG < e8 {
		w = aM
		x = mn
		y = e8
		z = c
		goto e
	}
	c0 = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[126])))
	zI = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[78])))
	zJ = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[1])))
	zK = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[127])))
	bJ = Fn960(m, c0+643728, zH, zI, zJ, zK)
	a = m.M
	if bJ == 0 {
		w = aM
		x = mn
		y = e8
		z = c
		goto e
	}
	zL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+76)) = aM
	c1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = c1 + 1
	if c1 == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = c1
	if c1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
F:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e9
	zM = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bJ
	bK = Fn965(m, zN, b+52, -2147483647, e9)
	a = m.M
	mp = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < mp {
		goto bx
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = mq
	if mq != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bx:
	mr = 132
	if bK == 0 {
		B = mr
		C = c
		D = e9
		goto f
	}
	zO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zP = m.G9
	zQ = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[90])))
	if zO != zP {
		goto dg
	}
	zR = m.Env.PyDict_SetItem(m, c, ms, bK)
	a = m.M
	mt = zR
dh:
	mu = 0
	if mu <= mt {
		goto di
	}
	n = mr
	o = 0
	p = c
	q = bK
	r = mu
	goto d
dg:
	zS = m.Env.PyObject_SetItem(m, c, ms, bK)
	a = m.M
	mt = zS
	goto dh
di:
	mv = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < mv {
		goto by
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = mw
	if mw != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
by:
	c2 = 137
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		dR = c2
		goto q
	}
	fa = 0
	mx = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[76])))
	zU = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[72])))
	zV = m.Env.PyDict_SetItem(m, aN, zT, zU)
	a = m.M
	if !(fa <= zV) {
		n = c2
		o = 0
		p = c
		q = fa
		r = aN
		goto d
	}
	c3 = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[128])))
	zX = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[78])))
	zY = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[1])))
	zZ = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[129])))
	bL = Fn960(m, c3+643744, zW, zX, zY, zZ)
	a = m.M
	if bL == 0 {
		n = c2
		o = 0
		p = c
		q = fa
		r = aN
		goto d
	}
	z0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+76)) = aN
	c4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < c4 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = c4 + 1
	if c4 == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = c4
	if c4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
G:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fb
	z1 = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bL
	bM = Fn965(m, z2, b+52, -2147483647, fb)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < my {
		goto bz
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = mz
	if mz != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bz:
	if bM == 0 {
		B = c2
		C = c
		D = fb
		goto f
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z4 = m.G9
	z5 = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[85])))
	if z3 != z4 {
		goto dj
	}
	z6 = m.Env.PyDict_SetItem(m, c, mA, bM)
	a = m.M
	mB = z6
dk:
	mC = 0
	if mC <= mB {
		goto dl
	}
	n = c2
	o = 0
	p = c
	q = bM
	r = mC
	goto d
dj:
	z7 = m.Env.PyObject_SetItem(m, c, mA, bM)
	a = m.M
	mB = z7
	goto dk
dl:
	mD = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < mD {
		goto bA
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = mE
	if mE != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bA:
	fc = 141
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		dR = fc
		goto q
	}
	fd = 0
	mF = m.G1
	z8 = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[76])))
	z9 = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[130])))
	Aa = m.Env.PyDict_SetItem(m, aO, z8, z9)
	a = m.M
	if !(fd <= Aa) {
		n = fc
		o = 0
		p = c
		q = aO
		r = fd
		goto d
	}
	c5 = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[131])))
	Ac = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[78])))
	Ad = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[1])))
	Ae = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[132])))
	aP = Fn960(m, c5+643760, Ab, Ac, Ad, Ae)
	a = m.M
	if aP == 0 {
		n = fc
		o = 0
		p = c
		q = aO
		r = fd
		goto d
	}
	Af = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = aO
	c6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c6 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c6 + 1
	if c6 == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c6
	if c6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
H:
	Ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ah = m.G9
	Ai = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[133])))
	if Ag != Ah {
		goto dm
	}
	Aj = m.Env.PyDict_SetItem(m, c, mG, aP)
	a = m.M
	mH = Aj
dn:
	mI = 0
	if mI <= mH {
		goto do
	}
	w = aP
	x = 141
	y = mI
	z = c
	goto e
dm:
	Ak = m.Env.PyObject_SetItem(m, c, mG, aP)
	a = m.M
	mH = Ak
	goto dn
do:
	mJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < mJ {
		goto bB
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mK
	if mK != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bB:
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ == 0 {
		B = 168
		C = c
		D = 0
		goto f
	}
	fe = 0
	mL = 168
	mM = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[76])))
	Am = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[72])))
	An = m.Env.PyDict_SetItem(m, aQ, Al, Am)
	a = m.M
	if An < fe {
		w = aQ
		x = mL
		y = fe
		z = c
		goto e
	}
	c7 = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[134])))
	Ap = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[78])))
	Aq = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[1])))
	Ar = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[135])))
	aR = Fn960(m, c7+643776, Ao, Ap, Aq, Ar)
	a = m.M
	if aR == 0 {
		w = aQ
		x = mL
		y = fe
		z = c
		goto e
	}
	As = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+76)) = aQ
	c8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c8 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c8 + 1
	if c8 == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c8
	if c8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
I:
	At = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Au = m.G9
	Av = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[136])))
	if At != Au {
		goto dp
	}
	Aw = m.Env.PyDict_SetItem(m, c, mN, aR)
	a = m.M
	mO = Aw
dq:
	mP = 0
	if mP <= mO {
		goto dr
	}
	n = 168
	o = mP
	p = c
	q = aR
	r = 0
	goto d
dp:
	Ax = m.Env.PyObject_SetItem(m, c, mN, aR)
	a = m.M
	mO = Ax
	goto dq
dr:
	mQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mQ {
		goto bC
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mR
	if mR != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bC:
	bN = 173
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		dR = bN
		goto q
	}
	mS = 0
	mT = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[71])))
	Az = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[72])))
	AA = m.Env.PyDict_SetItem(m, P, Ay, Az)
	a = m.M
	if !(mS <= AA) {
		n = bN
		o = 0
		p = c
		q = P
		r = mS
		goto d
	}
	mU = 0
	mV = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[137])))
	AC = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[108])))
	AD = m.Env.PyDict_SetItem(m, P, AB, AC)
	a = m.M
	if !(mU <= AD) {
		n = bN
		o = 0
		p = c
		q = P
		r = mU
		goto d
	}
	mW = 0
	mX = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[138])))
	AF = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[139])))
	AG = m.Env.PyDict_SetItem(m, P, AE, AF)
	a = m.M
	if !(mW <= AG) {
		n = bN
		o = 0
		p = c
		q = P
		r = mW
		goto d
	}
	mY = 0
	mZ = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[140])))
	AI = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[141])))
	AJ = m.Env.PyDict_SetItem(m, P, AH, AI)
	a = m.M
	if !(mY <= AJ) {
		n = bN
		o = 0
		p = c
		q = P
		r = mY
		goto d
	}
	ff = 0
	m0 = m.G1
	AK = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[76])))
	AL = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[142])))
	AM = m.Env.PyDict_SetItem(m, P, AK, AL)
	a = m.M
	if !(ff <= AM) {
		n = bN
		o = 0
		p = c
		q = P
		r = ff
		goto d
	}
	c9 = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[143])))
	AO = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[78])))
	AP = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[1])))
	AQ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[144])))
	ag = Fn960(m, c9+643792, AN, AO, AP, AQ)
	a = m.M
	if ag == 0 {
		n = bN
		o = 0
		p = c
		q = P
		r = ff
		goto d
	}
	AR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	ei = 0
	AS = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[145])))
	m1 = m.Env.PyObject_CallObject(m, AT, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = m1
	m2 = 173
	if m1 == ei {
		l = ag
		s = m2
		t = ei
		u = c
		v = P
		goto c
	}
	m3 = m.Env.PyDict_New(m)
	a = m.M
	if m3 == 0 {
		l = ag
		s = 176
		t = ei
		u = c
		v = P
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = P
	AU = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(AU)+8)) = m3
	AV = m.G2
	*(*int32)(unsafe.Add(a, uint32(ag)+72)) = AV + 389
	da = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < da {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = da + 1
	if da == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = da
	if da != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
J:
	AW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AX = m.G9
	AY = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[146])))
	if AW != AX {
		goto ds
	}
	AZ = m.Env.PyDict_SetItem(m, c, m4, ag)
	a = m.M
	m5 = AZ
dt:
	m6 = 0
	if m6 <= m5 {
		goto du
	}
	l = ag
	s = m2
	t = 0
	u = c
	v = m6
	goto c
ds:
	A0 = m.Env.PyObject_SetItem(m, c, m4, ag)
	a = m.M
	m5 = A0
	goto dt
du:
	m7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < m7 {
		goto bD
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = m8
	if m8 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bD:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		B = 193
		C = c
		D = 0
		goto f
	}
	m9 = 0
	R = 193
	na = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[114])))
	A2 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[147])))
	A3 = m.Env.PyDict_SetItem(m, A, A1, A2)
	a = m.M
	if A3 < m9 {
		w = A
		x = R
		y = m9
		z = c
		goto e
	}
	nb = 0
	A4 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[148])))
	A6 = m.G5
	A7 = m.Env.PyDict_SetItem(m, A, A5, A6)
	a = m.M
	if A7 < nb {
		w = A
		x = R
		y = nb
		z = c
		goto e
	}
	nc = 0
	A8 = m.G1
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[95])))
	Ba = m.G5
	Bb = m.Env.PyDict_SetItem(m, A, A9, Ba)
	a = m.M
	if Bb < nc {
		w = A
		x = R
		y = nc
		z = c
		goto e
	}
	nd = 0
	Bc = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[149])))
	Be = m.G12
	Bf = m.Env.PyDict_SetItem(m, A, Bd, Be)
	a = m.M
	if Bf < nd {
		w = A
		x = R
		y = nd
		z = c
		goto e
	}
	ne = 0
	Bg = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[150])))
	Bi = m.G11
	Bj = m.Env.PyDict_SetItem(m, A, Bh, Bi)
	a = m.M
	if Bj < ne {
		w = A
		x = R
		y = ne
		z = c
		goto e
	}
	nf = 0
	Bk = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[151])))
	Bm = m.G11
	Bn = m.Env.PyDict_SetItem(m, A, Bl, Bm)
	a = m.M
	if Bn < nf {
		w = A
		x = R
		y = nf
		z = c
		goto e
	}
	fg = 0
	Bo = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[152])))
	Bq = m.G11
	Br = m.Env.PyDict_SetItem(m, A, Bp, Bq)
	a = m.M
	if Br < fg {
		w = A
		x = R
		y = fg
		z = c
		goto e
	}
	G = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if G == 0 {
		w = A
		x = R
		y = fg
		z = c
		goto e
	}
	ng = 0
	nh = m.G1
	Bs = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[71])))
	Bt = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[72])))
	Bu = m.Env.PyDict_SetItem(m, G, Bs, Bt)
	a = m.M
	if Bu < ng {
		l = A
		s = R
		t = ng
		u = c
		v = G
		goto c
	}
	ni = 0
	nj = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[114])))
	Bw = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[153])))
	Bx = m.Env.PyDict_SetItem(m, G, Bv, Bw)
	a = m.M
	if Bx < ni {
		l = A
		s = R
		t = ni
		u = c
		v = G
		goto c
	}
	nk = 0
	nl = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[148])))
	Bz = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[154])))
	BA = m.Env.PyDict_SetItem(m, G, By, Bz)
	a = m.M
	if BA < nk {
		l = A
		s = R
		t = nk
		u = c
		v = G
		goto c
	}
	nm = 0
	nn = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[95])))
	BC = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[154])))
	BD = m.Env.PyDict_SetItem(m, G, BB, BC)
	a = m.M
	if BD < nm {
		l = A
		s = R
		t = nm
		u = c
		v = G
		goto c
	}
	no = 0
	np = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[149])))
	BF = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[141])))
	BG = m.Env.PyDict_SetItem(m, G, BE, BF)
	a = m.M
	if BG < no {
		l = A
		s = R
		t = no
		u = c
		v = G
		goto c
	}
	nq = 0
	nr = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[150])))
	BI = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[141])))
	BJ = m.Env.PyDict_SetItem(m, G, BH, BI)
	a = m.M
	if BJ < nq {
		l = A
		s = R
		t = nq
		u = c
		v = G
		goto c
	}
	ns = 0
	nt = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[151])))
	BL = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[141])))
	BM = m.Env.PyDict_SetItem(m, G, BK, BL)
	a = m.M
	if BM < ns {
		l = A
		s = R
		t = ns
		u = c
		v = G
		goto c
	}
	nu = 0
	nv = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[152])))
	BO = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[141])))
	BP = m.Env.PyDict_SetItem(m, G, BN, BO)
	a = m.M
	if BP < nu {
		l = A
		s = R
		t = nu
		u = c
		v = G
		goto c
	}
	nw = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[76])))
	BR = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[72])))
	BS = m.Env.PyDict_SetItem(m, G, BQ, BR)
	a = m.M
	if !(0 <= BS) {
		l = A
		s = R
		t = 0
		u = c
		v = G
		goto c
	}
	db = m.G1
	BT = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[155])))
	BU = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[78])))
	BV = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[1])))
	BW = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[156])))
	aB = Fn960(m, db+643808, BT, BU, BV, BW)
	a = m.M
	if aB == 0 {
		l = A
		s = R
		t = 0
		u = c
		v = G
		goto c
	}
	BX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+68)) = A
	nx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nx {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = nx + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = G
	ny = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ny {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ny + 1
dw:
	nz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nz {
		goto bE
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = nA
	if nA != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bE:
	nB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nB {
		goto bF
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = nC
	if nC != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bF:
	BY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BZ = m.G9
	B0 = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[157])))
	if BY != BZ {
		goto dx
	}
	B1 = m.Env.PyDict_SetItem(m, c, nD, aB)
	a = m.M
	nE = B1
dy:
	nF = 0
	if nF <= nE {
		goto dz
	}
	n = 193
	o = aB
	p = c
	q = nF
	r = 0
	goto d
dx:
	B2 = m.Env.PyObject_SetItem(m, c, nD, aB)
	a = m.M
	nE = B2
	goto dy
dz:
	nG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < nG {
		goto bG
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = nH
	if nH != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bG:
	fh = 218
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		dR = fh
		goto q
	}
	nI = 0
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[148])))
	B5 = m.G5
	B6 = m.Env.PyDict_SetItem(m, ac, B4, B5)
	a = m.M
	if B6 < nI {
		bR = nI
		goto n
	}
	nJ = 0
	B7 = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[95])))
	B9 = m.G5
	Ca = m.Env.PyDict_SetItem(m, ac, B8, B9)
	a = m.M
	if Ca < nJ {
		bR = nJ
		goto n
	}
	nK = 0
	Cb = m.G1
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[149])))
	Cd = m.G12
	Ce = m.Env.PyDict_SetItem(m, ac, Cc, Cd)
	a = m.M
	if Ce < nK {
		bR = nK
		goto n
	}
	nL = 0
	Cf = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[150])))
	Ch = m.G11
	Ci = m.Env.PyDict_SetItem(m, ac, Cg, Ch)
	a = m.M
	if Ci < nL {
		bR = nL
		goto n
	}
	nM = 0
	Cj = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[151])))
	Cl = m.G11
	Cm = m.Env.PyDict_SetItem(m, ac, Ck, Cl)
	a = m.M
	if Cm < nM {
		bR = nM
		goto n
	}
	fi = 0
	Cn = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[152])))
	Cp = m.G11
	Cq = m.Env.PyDict_SetItem(m, ac, Co, Cp)
	a = m.M
	if Cq < fi {
		bR = fi
		goto n
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		bR = fi
		goto n
	}
	nN = 0
	nO = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[71])))
	Cs = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[72])))
	Ct = m.Env.PyDict_SetItem(m, X, Cr, Cs)
	a = m.M
	if Ct < nN {
		a2 = nN
		goto l
	}
	nP = 0
	nQ = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[148])))
	Cv = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[154])))
	Cw = m.Env.PyDict_SetItem(m, X, Cu, Cv)
	a = m.M
	if Cw < nP {
		a2 = nP
		goto l
	}
	nR = 0
	nS = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[95])))
	Cy = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[154])))
	Cz = m.Env.PyDict_SetItem(m, X, Cx, Cy)
	a = m.M
	if Cz < nR {
		a2 = nR
		goto l
	}
	nT = 0
	nU = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[149])))
	CB = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[141])))
	CC = m.Env.PyDict_SetItem(m, X, CA, CB)
	a = m.M
	if CC < nT {
		a2 = nT
		goto l
	}
	nV = 0
	nW = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[150])))
	CE = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[141])))
	CF = m.Env.PyDict_SetItem(m, X, CD, CE)
	a = m.M
	if CF < nV {
		a2 = nV
		goto l
	}
	nX = 0
	nY = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[151])))
	CH = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[141])))
	CI = m.Env.PyDict_SetItem(m, X, CG, CH)
	a = m.M
	if CI < nX {
		a2 = nX
		goto l
	}
	nZ = 0
	n0 = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[152])))
	CK = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[141])))
	CL = m.Env.PyDict_SetItem(m, X, CJ, CK)
	a = m.M
	if CL < nZ {
		a2 = nZ
		goto l
	}
	fj = 0
	n1 = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[76])))
	CN = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[158])))
	CO = m.Env.PyDict_SetItem(m, X, CM, CN)
	a = m.M
	if CO < fj {
		a2 = fj
		goto l
	}
	dc = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[159])))
	CQ = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[78])))
	CR = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[1])))
	CS = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[160])))
	aC = Fn960(m, dc+643824, CP, CQ, CR, CS)
	a = m.M
	if aC == 0 {
		a2 = fj
		goto l
	}
	CT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+68)) = ac
	n2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < n2 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = n2 + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(aC)+76)) = X
	n3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < n3 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = n3 + 1
dB:
	n4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < n4 {
		goto bH
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = n5
	if n5 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bH:
	n6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < n6 {
		goto bI
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = n7
	if n7 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bI:
	CU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CV = m.G9
	CW = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[161])))
	if CU != CV {
		goto dC
	}
	CX = m.Env.PyDict_SetItem(m, c, n8, aC)
	a = m.M
	n9 = CX
dD:
	oa = 0
	if oa <= n9 {
		goto dE
	}
	w = aC
	x = 218
	y = oa
	z = c
	goto e
dC:
	CY = m.Env.PyObject_SetItem(m, c, n8, aC)
	a = m.M
	n9 = CY
	goto dD
dE:
	ob = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ob {
		goto bJ
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = oc
	if oc != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bJ:
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS == 0 {
		B = 244
		C = c
		D = 0
		goto f
	}
	fk = 0
	od = 244
	oe = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[76])))
	C0 = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[162])))
	C1 = m.Env.PyDict_SetItem(m, aS, CZ, C0)
	a = m.M
	if C1 < fk {
		w = aS
		x = od
		y = fk
		z = c
		goto e
	}
	dd = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[163])))
	C3 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[78])))
	C4 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[1])))
	C5 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[164])))
	aT = Fn960(m, dd+643840, C2, C3, C4, C5)
	a = m.M
	if aT == 0 {
		w = aS
		x = od
		y = fk
		z = c
		goto e
	}
	C6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = aS
	de = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < de {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = de + 1
	if de == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = de
	if de != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
K:
	C7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C8 = m.G9
	C9 = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[165])))
	if C7 != C8 {
		goto dF
	}
	Da = m.Env.PyDict_SetItem(m, c, of, aT)
	a = m.M
	og = Da
dG:
	oh = 0
	if oh <= og {
		goto dH
	}
	n = 244
	o = oh
	p = c
	q = aT
	r = 0
	goto d
dF:
	Db = m.Env.PyObject_SetItem(m, c, of, aT)
	a = m.M
	og = Db
	goto dG
dH:
	oi = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < oi {
		goto bK
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = oj
	if oj != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bK:
	ok = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[4])))
	Dd = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[111])))
	ol = 0
	De = m.G8
	aU = Fn964(m, De, Dd, Dc, c)
	a = m.M
	if aU == 0 {
		rW = 0
		rX = ol
		goto ao
	}
	Df = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	om = 113
	Dg = m.G1
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[20])))
	df = Fn959(m, Dh)
	a = m.M
	if df == 0 {
		n = om
		o = 0
		p = c
		q = aU
		r = ol
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fl
	cA = Fn965(m, df, b+52, -2147483647, fl)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < on {
		goto bL
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = oo
	if oo != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bL:
	if cA == 0 {
		n = om
		o = 0
		p = c
		q = aU
		r = fl
		goto d
	}
	op = 0
	oq = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[1])))
	Dj = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[111])))
	Dk = m.Env.PyDict_SetItem(m, Di, Dj, cA)
	a = m.M
	if !(op <= Dk) {
		l = cA
		s = 114
		t = op
		u = c
		v = aU
		goto c
	}
	or = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < or {
		goto bM
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = os
	if os != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
bM:
	ot = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ot {
		goto bN
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ou
	if ou != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bN:
	ov = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ov {
		goto bO
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ow
	if ow != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bO:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		d = b
		e = H
		f = 250
		goto a
	}
	ox = 0
	ej = 250
	oy = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[166])))
	Dm = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[72])))
	Dn = m.Env.PyDict_SetItem(m, aj, Dl, Dm)
	a = m.M
	if Dn < ox {
		B = ej
		C = aj
		D = ox
		goto f
	}
	oz = 0
	oA = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[167])))
	Dp = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[168])))
	Dq = m.Env.PyDict_SetItem(m, aj, Do, Dp)
	a = m.M
	if Dq < oz {
		B = ej
		C = aj
		D = oz
		goto f
	}
	fm = 0
	oB = m.G1
	Dr = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[76])))
	Ds = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[141])))
	Dt = m.Env.PyDict_SetItem(m, aj, Dr, Ds)
	a = m.M
	if Dt < fm {
		aG = ej
		aH = aj
		aI = fm
		goto k
	}
	dg = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[169])))
	Dv = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[78])))
	Dw = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[1])))
	Dx = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[170])))
	a6 = Fn960(m, dg+643856, Du, Dv, Dw, Dx)
	a = m.M
	if a6 == 0 {
		aG = ej
		aH = aj
		aI = fm
		goto k
	}
	Dy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+76)) = aj
	dh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dh {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dh + 1
	if dh == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dh
	if dh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
L:
	oC = 0
	oD = m.G1
	Dz = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[1])))
	DA = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[169])))
	DB = m.Env.PyDict_SetItem(m, Dz, DA, a6)
	a = m.M
	if !(oC <= DB) {
		g = 250
		h = 0
		i = a6
		j = oC
		goto b
	}
	oE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < oE {
		goto bP
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = oF
	if oF != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bP:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		d = b
		e = H
		f = 271
		goto a
	}
	oG = 0
	fn = 271
	oH = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[171])))
	DD = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[111])))
	DE = m.Env.PyDict_SetItem(m, as, DC, DD)
	a = m.M
	if !(oG <= DE) {
		g = fn
		h = 0
		i = as
		j = oG
		goto b
	}
	fo = 0
	oI = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[76])))
	DG = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[141])))
	DH = m.Env.PyDict_SetItem(m, as, DF, DG)
	a = m.M
	if !(fo <= DH) {
		g = fn
		h = 0
		i = as
		j = fo
		goto b
	}
	di = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[172])))
	DJ = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[78])))
	DK = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[1])))
	DL = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[173])))
	a7 = Fn960(m, di+643872, DI, DJ, DK, DL)
	a = m.M
	if a7 == 0 {
		g = fn
		h = 0
		i = as
		j = fo
		goto b
	}
	DM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+76)) = as
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dj + 1
	if dj == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dj
	if dj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
M:
	oJ = 0
	oK = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[1])))
	DO = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[172])))
	DP = m.Env.PyDict_SetItem(m, DN, DO, a7)
	a = m.M
	if !(oJ <= DP) {
		B = 271
		C = a7
		D = oJ
		goto f
	}
	oL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < oL {
		goto bQ
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = oM
	if oM != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bQ:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		d = b
		e = H
		f = 281
		goto a
	}
	oN = 0
	ek = 281
	DQ = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[174])))
	DS = m.G12
	DT = m.Env.PyDict_SetItem(m, ak, DR, DS)
	a = m.M
	if DT < oN {
		B = ek
		C = ak
		D = oN
		goto f
	}
	fp = 0
	DU = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[175])))
	DW = m.G5
	DX = m.Env.PyDict_SetItem(m, ak, DV, DW)
	a = m.M
	if DX < fp {
		B = ek
		C = ak
		D = fp
		goto f
	}
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		B = ek
		C = ak
		D = fp
		goto f
	}
	oO = 0
	oP = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[171])))
	DZ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[111])))
	D0 = m.Env.PyDict_SetItem(m, ah, DY, DZ)
	a = m.M
	if D0 < oO {
		bQ = oO
		goto o
	}
	oQ = 0
	oR = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[176])))
	D2 = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[40])))
	D3 = m.Env.PyDict_SetItem(m, ah, D1, D2)
	a = m.M
	if D3 < oQ {
		bQ = oQ
		goto o
	}
	oS = 0
	oT = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[177])))
	D5 = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[178])))
	D6 = m.Env.PyDict_SetItem(m, ah, D4, D5)
	a = m.M
	if D6 < oS {
		bQ = oS
		goto o
	}
	oU = 0
	oV = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[174])))
	D8 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[141])))
	D9 = m.Env.PyDict_SetItem(m, ah, D7, D8)
	a = m.M
	if D9 < oU {
		bQ = oU
		goto o
	}
	oW = 0
	oX = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[175])))
	Eb = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[123])))
	Ec = m.Env.PyDict_SetItem(m, ah, Ea, Eb)
	a = m.M
	if Ec < oW {
		bQ = oW
		goto o
	}
	fq = 0
	oY = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[76])))
	Ee = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[108])))
	Ef = m.Env.PyDict_SetItem(m, ah, Ed, Ee)
	a = m.M
	if Ef < fq {
		bQ = fq
		goto o
	}
	dk = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[179])))
	Eh = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[78])))
	Ei = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[1])))
	Ej = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[180])))
	aV = Fn960(m, dk+643888, Eg, Eh, Ei, Ej)
	a = m.M
	if aV == 0 {
		bQ = fq
		goto o
	}
	Ek = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+68)) = ak
	oZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < oZ {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = oZ + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = ah
	o0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < o0 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = o0 + 1
dJ:
	o1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < o1 {
		goto bR
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = o2
	if o2 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bR:
	o3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < o3 {
		goto bS
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = o4
	if o4 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bS:
	o5 = 0
	o6 = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[1])))
	Em = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[179])))
	En = m.Env.PyDict_SetItem(m, El, Em, aV)
	a = m.M
	if !(o5 <= En) {
		S = aV
		T = 281
		U = o5
		goto i
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < o7 {
		goto bT
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = o8
	if o8 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bT:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		d = b
		e = H
		f = 312
		goto a
	}
	fr = 0
	bO = 312
	Eo = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[174])))
	Eq = m.G12
	Er = m.Env.PyDict_SetItem(m, ad, Ep, Eq)
	a = m.M
	if Er < fr {
		S = ad
		T = bO
		U = fr
		goto i
	}
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		S = ad
		T = bO
		U = fr
		goto i
	}
	o9 = 0
	pa = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[181])))
	Et = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[182])))
	Eu = m.Env.PyDict_SetItem(m, Y, Es, Et)
	a = m.M
	if !(o9 <= Eu) {
		l = ad
		s = bO
		t = o9
		u = 0
		v = Y
		goto c
	}
	pb = 0
	pc = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[176])))
	Ew = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[40])))
	Ex = m.Env.PyDict_SetItem(m, Y, Ev, Ew)
	a = m.M
	if !(pb <= Ex) {
		l = ad
		s = bO
		t = pb
		u = 0
		v = Y
		goto c
	}
	pd = 0
	pe = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[174])))
	Ez = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[141])))
	EA = m.Env.PyDict_SetItem(m, Y, Ey, Ez)
	a = m.M
	if !(pd <= EA) {
		l = ad
		s = bO
		t = pd
		u = 0
		v = Y
		goto c
	}
	fs = 0
	pf = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[76])))
	EC = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[183])))
	ED = m.Env.PyDict_SetItem(m, Y, EB, EC)
	a = m.M
	if !(fs <= ED) {
		l = ad
		s = bO
		t = fs
		u = 0
		v = Y
		goto c
	}
	dl = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[184])))
	EF = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[78])))
	EG = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[1])))
	EH = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[185])))
	aW = Fn960(m, dl+643904, EE, EF, EG, EH)
	a = m.M
	if aW == 0 {
		l = ad
		s = bO
		t = fs
		u = 0
		v = Y
		goto c
	}
	EI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+68)) = ad
	pg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < pg {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = pg + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = Y
	ph = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ph {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ph + 1
dL:
	pi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < pi {
		goto bU
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = pj
	if pj != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bU:
	pk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < pk {
		goto bV
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = pl
	if pl != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bV:
	pm = 0
	pn = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[1])))
	EK = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[184])))
	EL = m.Env.PyDict_SetItem(m, EJ, EK, aW)
	a = m.M
	if !(pm <= EL) {
		B = 312
		C = aW
		D = pm
		goto f
	}
	po = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < po {
		goto bW
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = pp
	if pp != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bW:
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		d = b
		e = H
		f = 376
		goto a
	}
	pq = 0
	ft = 376
	pr = m.G1
	EM = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[171])))
	EN = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[111])))
	EO = m.Env.PyDict_SetItem(m, at, EM, EN)
	a = m.M
	if EO < pq {
		B = ft
		C = at
		D = pq
		goto f
	}
	fu = 0
	ps = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[76])))
	EQ = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[141])))
	ER = m.Env.PyDict_SetItem(m, at, EP, EQ)
	a = m.M
	if ER < fu {
		aG = ft
		aH = at
		aI = fu
		goto k
	}
	dm = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[186])))
	ET = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[78])))
	EU = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[1])))
	EV = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[187])))
	a8 = Fn960(m, dm+643920, ES, ET, EU, EV)
	a = m.M
	if a8 == 0 {
		aG = ft
		aH = at
		aI = fu
		goto k
	}
	EW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+76)) = at
	dn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dn {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dn + 1
	if dn == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dn
	if dn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
N:
	pt = 0
	pu = m.G1
	EX = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[1])))
	EY = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[186])))
	EZ = m.Env.PyDict_SetItem(m, EX, EY, a8)
	a = m.M
	if !(pt <= EZ) {
		g = 376
		h = 0
		i = a8
		j = pt
		goto b
	}
	pv = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < pv {
		goto bX
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pw
	if pw != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bX:
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		d = b
		e = H
		f = 384
		goto a
	}
	px = 0
	py = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[107])))
	E1 = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[57])))
	E2 = m.Env.PyDict_SetItem(m, aD, E0, E1)
	a = m.M
	if E2 < px {
		es = px
		goto s
	}
	pz = 0
	pA = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[166])))
	E4 = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[72])))
	E5 = m.Env.PyDict_SetItem(m, aD, E3, E4)
	a = m.M
	if E5 < pz {
		es = pz
		goto s
	}
	fv = 0
	pB = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[76])))
	E7 = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[57])))
	E8 = m.Env.PyDict_SetItem(m, aD, E6, E7)
	a = m.M
	if E8 < fv {
		es = fv
		goto s
	}
	do = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[188])))
	Fa = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[78])))
	Fb = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[1])))
	Fc = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[189])))
	a9 = Fn960(m, do+643936, E9, Fa, Fb, Fc)
	a = m.M
	if a9 == 0 {
		es = fv
		goto s
	}
	Fd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+76)) = aD
	dp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dp {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dp + 1
	if dp == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
O:
	pC = 0
	pD = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[1])))
	Ff = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[188])))
	Fg = m.Env.PyDict_SetItem(m, Fe, Ff, a9)
	a = m.M
	if !(pC <= Fg) {
		B = 384
		C = a9
		D = pC
		goto f
	}
	pE = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pE {
		goto bY
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pF
	if pF != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bY:
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		d = b
		e = H
		f = 396
		goto a
	}
	pG = 0
	el = 396
	pH = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[171])))
	Fi = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[111])))
	Fj = m.Env.PyDict_SetItem(m, al, Fh, Fi)
	a = m.M
	if Fj < pG {
		B = el
		C = al
		D = pG
		goto f
	}
	pI = 0
	pJ = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[71])))
	Fl = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[72])))
	Fm = m.Env.PyDict_SetItem(m, al, Fk, Fl)
	a = m.M
	if Fm < pI {
		B = el
		C = al
		D = pI
		goto f
	}
	fw = 0
	pK = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[76])))
	Fo = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[190])))
	Fp = m.Env.PyDict_SetItem(m, al, Fn, Fo)
	a = m.M
	if Fp < fw {
		aG = el
		aH = al
		aI = fw
		goto k
	}
	dq = m.G1
	Fq = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[191])))
	Fr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[78])))
	Fs = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[1])))
	Ft = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[192])))
	ba = Fn960(m, dq+643952, Fq, Fr, Fs, Ft)
	a = m.M
	if ba == 0 {
		aG = el
		aH = al
		aI = fw
		goto k
	}
	Fu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+76)) = al
	dr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dr {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dr + 1
	if dr == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dr
	if dr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	pL = 0
	pM = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[1])))
	Fw = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[191])))
	Fx = m.Env.PyDict_SetItem(m, Fv, Fw, ba)
	a = m.M
	if !(pL <= Fx) {
		g = 396
		h = 0
		i = ba
		j = pL
		goto b
	}
	pN = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < pN {
		goto bZ
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = pO
	if pO != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bZ:
	aX = m.Env.PyDict_New(m)
	a = m.M
	if aX == 0 {
		d = b
		e = H
		f = 409
		goto a
	}
	pP = 0
	pQ = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[138])))
	Fz = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[139])))
	FA = m.Env.PyDict_SetItem(m, aX, Fy, Fz)
	a = m.M
	if FA < pP {
		fQ = pP
		goto y
	}
	fx = 0
	pR = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[76])))
	FC = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[108])))
	FD = m.Env.PyDict_SetItem(m, aX, FB, FC)
	a = m.M
	if FD < fx {
		fQ = fx
		goto y
	}
	ds = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[193])))
	FF = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[78])))
	FG = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1])))
	FH = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[194])))
	bb = Fn960(m, ds+643968, FE, FF, FG, FH)
	a = m.M
	if bb == 0 {
		fQ = fx
		goto y
	}
	FI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+76)) = aX
	dt = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dt {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dt + 1
	if dt == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dt
	if dt != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Q:
	pS = 0
	pT = m.G1
	FJ = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[1])))
	FK = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[193])))
	FL = m.Env.PyDict_SetItem(m, FJ, FK, bb)
	a = m.M
	if !(pS <= FL) {
		B = 409
		C = bb
		D = pS
		goto f
	}
	pU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < pU {
		goto b0
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = pV
	if pV != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
b0:
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		d = b
		e = H
		f = 417
		goto a
	}
	pW = 0
	fy = 417
	pX = m.G1
	FM = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[81])))
	FN = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[62])))
	FO = m.Env.PyDict_SetItem(m, au, FM, FN)
	a = m.M
	if FO < pW {
		B = fy
		C = au
		D = pW
		goto f
	}
	fz = 0
	pY = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[76])))
	FQ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[130])))
	FR = m.Env.PyDict_SetItem(m, au, FP, FQ)
	a = m.M
	if FR < fz {
		aG = fy
		aH = au
		aI = fz
		goto k
	}
	du = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[195])))
	FT = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[78])))
	FU = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[1])))
	FV = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[196])))
	bc = Fn960(m, du+643984, FS, FT, FU, FV)
	a = m.M
	if bc == 0 {
		aG = fy
		aH = au
		aI = fz
		goto k
	}
	FW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+76)) = au
	dv = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dv {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dv + 1
	if dv == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dv
	if dv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
R:
	pZ = 0
	p0 = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[1])))
	FY = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[195])))
	FZ = m.Env.PyDict_SetItem(m, FX, FY, bc)
	a = m.M
	if !(pZ <= FZ) {
		g = 417
		h = 0
		i = bc
		j = pZ
		goto b
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < p1 {
		goto b1
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = p2
	if p2 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
b1:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		d = b
		e = H
		f = 433
		goto a
	}
	fA = 0
	p3 = 433
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[116])))
	F2 = m.G5
	F3 = m.Env.PyDict_SetItem(m, ae, F1, F2)
	a = m.M
	if !(fA <= F3) {
		g = p3
		h = 0
		i = ae
		j = fA
		goto b
	}
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		g = p3
		h = 0
		i = ae
		j = fA
		goto b
	}
	p4 = 0
	dw = 433
	p5 = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[181])))
	F5 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[182])))
	F6 = m.Env.PyDict_SetItem(m, Z, F4, F5)
	a = m.M
	if !(p4 <= F6) {
		n = dw
		o = 0
		p = Z
		q = ae
		r = p4
		goto d
	}
	p6 = 0
	p7 = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[197])))
	F8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[113])))
	F9 = m.Env.PyDict_SetItem(m, Z, F7, F8)
	a = m.M
	if !(p6 <= F9) {
		n = dw
		o = 0
		p = Z
		q = ae
		r = p6
		goto d
	}
	p8 = 0
	p9 = m.G1
	Ga = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[116])))
	Gb = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[117])))
	Gc = m.Env.PyDict_SetItem(m, Z, Ga, Gb)
	a = m.M
	if !(p8 <= Gc) {
		n = dw
		o = 0
		p = Z
		q = ae
		r = p8
		goto d
	}
	fB = 0
	qa = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[76])))
	Ge = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[198])))
	Gf = m.Env.PyDict_SetItem(m, Z, Gd, Ge)
	a = m.M
	if !(fB <= Gf) {
		n = dw
		o = 0
		p = Z
		q = ae
		r = fB
		goto d
	}
	dx = m.G1
	Gg = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[199])))
	Gh = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[78])))
	Gi = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[1])))
	Gj = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[200])))
	aY = Fn960(m, dx+644000, Gg, Gh, Gi, Gj)
	a = m.M
	if aY == 0 {
		n = dw
		o = 0
		p = Z
		q = ae
		r = fB
		goto d
	}
	Gk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+68)) = ae
	qb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < qb {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = qb + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = Z
	qc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < qc {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = qc + 1
dN:
	qd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < qd {
		goto b2
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = qe
	if qe != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
b2:
	qf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < qf {
		goto b3
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = qg
	if qg != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
b3:
	qh = 0
	qi = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[1])))
	Gm = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[199])))
	Gn = m.Env.PyDict_SetItem(m, Gl, Gm, aY)
	a = m.M
	if !(qh <= Gn) {
		S = aY
		T = 433
		U = qh
		goto i
	}
	qj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < qj {
		goto b4
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = qk
	if qk != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
b4:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		d = b
		e = H
		f = 458
		goto a
	}
	ql = 0
	fC = 458
	qm = m.G1
	Go = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[201])))
	Gp = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[198])))
	Gq = m.Env.PyDict_SetItem(m, av, Go, Gp)
	a = m.M
	if Gq < ql {
		S = av
		T = fC
		U = ql
		goto i
	}
	fD = 0
	qn = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[76])))
	Gs = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[202])))
	Gt = m.Env.PyDict_SetItem(m, av, Gr, Gs)
	a = m.M
	if Gt < fD {
		S = av
		T = fC
		U = fD
		goto i
	}
	dy = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[203])))
	Gv = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[78])))
	Gw = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[1])))
	Gx = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[204])))
	bd = Fn960(m, dy+644016, Gu, Gv, Gw, Gx)
	a = m.M
	if bd == 0 {
		S = av
		T = fC
		U = fD
		goto i
	}
	Gy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = av
	dz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dz {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dz + 1
	if dz == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dz
	if dz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
S:
	qo = 0
	qp = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[1])))
	GA = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[203])))
	GB = m.Env.PyDict_SetItem(m, Gz, GA, bd)
	a = m.M
	if !(qo <= GB) {
		B = 458
		C = bd
		D = qo
		goto f
	}
	qq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < qq {
		goto b5
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = qr
	if qr != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
b5:
	GC = m.G1
	GD = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[25])))
	aZ = Fn959(m, GD)
	a = m.M
	if aZ == 0 {
		d = b
		e = H
		f = 476
		goto a
	}
	em = 476
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		qs = 0
		g = em
		h = qs
		i = aZ
		j = qs
		goto b
	}
	qt = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[201])))
	GF = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[198])))
	GG = m.Env.PyDict_SetItem(m, aw, GE, GF)
	a = m.M
	if !(0 <= GG) {
		g = em
		h = 0
		i = aZ
		j = aw
		goto b
	}
	qu = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[76])))
	GI = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[202])))
	GJ = m.Env.PyDict_SetItem(m, aw, GH, GI)
	a = m.M
	if !(0 <= GJ) {
		g = em
		h = 0
		i = aZ
		j = aw
		goto b
	}
	dA = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[205])))
	GL = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[78])))
	GM = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[1])))
	GN = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[206])))
	bP = Fn960(m, dA+644032, GK, GL, GM, GN)
	a = m.M
	if bP == 0 {
		g = em
		h = 0
		i = aZ
		j = aw
		goto b
	}
	GO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+76)) = aw
	dB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dB {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dB + 1
	if dB == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dB
	if dB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
T:
	qv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qv
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	cB = Fn965(m, aZ, b+52, -2147483647, qv)
	a = m.M
	qw = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < qw {
		goto b6
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = qx
	if qx != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
b6:
	qy = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < qy {
		goto b7
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = qz
	if qz != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
b7:
	if cB == 0 {
		d = b
		e = H
		f = 476
		goto a
	}
	dC = 0
	qA = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[1])))
	GQ = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[205])))
	GR = m.Env.PyDict_SetItem(m, GP, GQ, cB)
	a = m.M
	if !(dC <= GR) {
		aG = 476
		aH = cB
		aI = dC
		goto k
	}
	qB = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qB {
		goto b8
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = qC
	if qC != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
b8:
	GS = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[43])))
	GU = m.G8
	be = Fn967(m, GU, GT)
	a = m.M
	if be == 0 {
		d = b
		e = H
		f = 484
		goto a
	}
	fE = 484
	GV = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[23])))
	cC = Fn959(m, GW)
	a = m.M
	if cC == 0 {
		aG = fE
		aH = be
		aI = dC
		goto k
	}
	GX = m.G8
	cD = Fn967(m, GX, cC)
	a = m.M
	if cD == 0 {
		n = fE
		o = 0
		p = be
		q = cC
		r = dC
		goto d
	}
	qD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < qD {
		goto b9
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = qE
	if qE != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
b9:
	cE = Fn968(m, be, cD)
	a = m.M
	if cE == 0 {
		n = fE
		o = cD
		p = be
		q = 0
		r = dC
		goto d
	}
	qF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < qF {
		goto ca
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = qG
	if qG != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ca:
	qH = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < qH {
		goto cb
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = qI
	if qI != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cb:
	fF = 0
	qJ = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[1])))
	GZ = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[207])))
	G4 = m.Env.PyDict_SetItem(m, GY, GZ, cE)
	a = m.M
	if !(fF <= G4) {
		g = 484
		h = 0
		i = cE
		j = fF
		goto b
	}
	qK = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < qK {
		goto cc
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = qL
	if qL != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cc:
	Ha = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[207])))
	cF = Fn959(m, Hb)
	a = m.M
	if cF == 0 {
		d = b
		e = H
		f = 485
		goto a
	}
	Hc = m.G47
	cG = Fn967(m, Hc, cF)
	a = m.M
	if cG == 0 {
		g = 485
		h = 0
		i = cF
		j = fF
		goto b
	}
	qM = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < qM {
		goto cd
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = qN
	if qN != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cd:
	qO = 0
	qP = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[1])))
	He = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[208])))
	Hf = m.Env.PyDict_SetItem(m, Hd, He, cG)
	a = m.M
	if !(qO <= Hf) {
		I = b
		J = 485
		K = cG
		L = qO
		goto h
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < qQ {
		goto ce
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = qR
	if qR != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
ce:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		d = b
		e = H
		f = 488
		goto a
	}
	qS = 0
	fG = 488
	qT = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[112])))
	Hh = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[113])))
	Hi = m.Env.PyDict_SetItem(m, ax, Hg, Hh)
	a = m.M
	if !(qS <= Hi) {
		I = b
		J = fG
		K = ax
		L = qS
		goto h
	}
	fH = 0
	qU = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[76])))
	Hk = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[113])))
	Hl = m.Env.PyDict_SetItem(m, ax, Hj, Hk)
	a = m.M
	if !(fH <= Hl) {
		I = b
		J = fG
		K = ax
		L = fH
		goto h
	}
	dD = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[209])))
	Hn = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[78])))
	Ho = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[1])))
	Hp = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[210])))
	bf = Fn960(m, dD+644048, Hm, Hn, Ho, Hp)
	a = m.M
	if bf == 0 {
		I = b
		J = fG
		K = ax
		L = fH
		goto h
	}
	Hq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+76)) = ax
	dE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dE {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dE + 1
	if dE == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dE
	if dE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
U:
	qV = 0
	qW = m.G1
	Hr = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[1])))
	Hs = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[209])))
	Ht = m.Env.PyDict_SetItem(m, Hr, Hs, bf)
	a = m.M
	if !(qV <= Ht) {
		g = 488
		h = 0
		i = bf
		j = qV
		goto b
	}
	qX = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < qX {
		goto cf
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = qY
	if qY != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cf:
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		d = b
		e = H
		f = 492
		goto a
	}
	qZ = 0
	q0 = m.G1
	Hu = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[211])))
	Hv = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[208])))
	Hw = m.Env.PyDict_SetItem(m, a0, Hu, Hv)
	a = m.M
	if Hw < qZ {
		fP = qZ
		goto z
	}
	fI = 0
	q1 = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[76])))
	Hy = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[212])))
	Hz = m.Env.PyDict_SetItem(m, a0, Hx, Hy)
	a = m.M
	if Hz < fI {
		fP = fI
		goto z
	}
	dF = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[213])))
	HB = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[78])))
	HC = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[1])))
	HD = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[214])))
	bg = Fn960(m, dF+644064, HA, HB, HC, HD)
	a = m.M
	if bg == 0 {
		fP = fI
		goto z
	}
	HE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+76)) = a0
	dG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dG {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dG + 1
	if dG == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dG
	if dG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
V:
	q2 = 0
	q3 = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[1])))
	HG = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[213])))
	HH = m.Env.PyDict_SetItem(m, HF, HG, bg)
	a = m.M
	if !(q2 <= HH) {
		I = b
		J = 492
		K = bg
		L = q2
		goto h
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < q4 {
		goto cg
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = q5
	if q5 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cg:
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		d = b
		e = H
		f = 500
		goto a
	}
	q6 = 0
	en = 500
	q7 = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[201])))
	HJ = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[215])))
	HK = m.Env.PyDict_SetItem(m, am, HI, HJ)
	a = m.M
	if !(q6 <= HK) {
		I = b
		J = en
		K = am
		L = q6
		goto h
	}
	q8 = 0
	q9 = m.G1
	HL = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[167])))
	HM = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[216])))
	HN = m.Env.PyDict_SetItem(m, am, HL, HM)
	a = m.M
	if !(q8 <= HN) {
		I = b
		J = en
		K = am
		L = q8
		goto h
	}
	fJ = 0
	ra = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[76])))
	HP = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[208])))
	HQ = m.Env.PyDict_SetItem(m, am, HO, HP)
	a = m.M
	if !(fJ <= HQ) {
		I = b
		J = en
		K = am
		L = fJ
		goto h
	}
	dH = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[217])))
	HS = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[78])))
	HT = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[1])))
	HU = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[218])))
	a1 = Fn960(m, dH+644080, HR, HS, HT, HU)
	a = m.M
	if a1 == 0 {
		I = b
		J = en
		K = am
		L = fJ
		goto h
	}
	HV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	HW = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(a1)+64)) = fK
	rb = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < rb {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = rb + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(a1)+76)) = am
	dI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dI {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dI + 1
	if dI == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dI
	if dI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
W:
	rc = 0
	rd = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[1])))
	HY = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[217])))
	HZ = m.Env.PyDict_SetItem(m, HX, HY, a1)
	a = m.M
	if !(rc <= HZ) {
		g = 500
		h = 0
		i = a1
		j = rc
		goto b
	}
	re = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < re {
		goto ch
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = rf
	if rf != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ch:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		d = b
		e = H
		f = 509
		goto a
	}
	rg = 0
	rh = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[166])))
	H1 = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[72])))
	H2 = m.Env.PyDict_SetItem(m, aE, H0, H1)
	a = m.M
	if H2 < rg {
		er = rg
		goto t
	}
	ri = 0
	rj = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[167])))
	H4 = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[208])))
	H5 = m.Env.PyDict_SetItem(m, aE, H3, H4)
	a = m.M
	if H5 < ri {
		er = ri
		goto t
	}
	fL = 0
	rk = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[76])))
	H7 = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[208])))
	H8 = m.Env.PyDict_SetItem(m, aE, H6, H7)
	a = m.M
	if H8 < fL {
		er = fL
		goto t
	}
	dJ = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[220])))
	Ia = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[78])))
	Ib = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[1])))
	Ic = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[221])))
	bh = Fn960(m, dJ+644096, H9, Ia, Ib, Ic)
	a = m.M
	if bh == 0 {
		er = fL
		goto t
	}
	Id = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+76)) = aE
	dK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dK {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dK + 1
	if dK == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dK
	if dK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
X:
	rl = 0
	rm = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[1])))
	If = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[220])))
	Ig = m.Env.PyDict_SetItem(m, Ie, If, bh)
	a = m.M
	if !(rl <= Ig) {
		I = b
		J = 509
		K = bh
		L = rl
		goto h
	}
	rn = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < rn {
		goto ci
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ro
	if ro != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ci:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		d = b
		e = H
		f = 525
		goto a
	}
	rp = 0
	eo = 525
	rq = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[171])))
	Ii = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[111])))
	Ij = m.Env.PyDict_SetItem(m, an, Ih, Ii)
	a = m.M
	if !(rp <= Ij) {
		I = b
		J = eo
		K = an
		L = rp
		goto h
	}
	rr = 0
	rs = m.G1
	Ik = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[167])))
	Il = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[208])))
	Im = m.Env.PyDict_SetItem(m, an, Ik, Il)
	a = m.M
	if !(rr <= Im) {
		I = b
		J = eo
		K = an
		L = rr
		goto h
	}
	fM = 0
	rt = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[76])))
	Io = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[208])))
	Ip = m.Env.PyDict_SetItem(m, an, In, Io)
	a = m.M
	if !(fM <= Ip) {
		I = b
		J = eo
		K = an
		L = fM
		goto h
	}
	dL = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[222])))
	Ir = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[78])))
	Is = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[1])))
	It = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[223])))
	bi = Fn960(m, dL+644112, Iq, Ir, Is, It)
	a = m.M
	if bi == 0 {
		I = b
		J = eo
		K = an
		L = fM
		goto h
	}
	Iu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+76)) = an
	dM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dM {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dM + 1
	if dM == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dM
	if dM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Y:
	ru = 0
	rv = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[1])))
	Iw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[222])))
	Ix = m.Env.PyDict_SetItem(m, Iv, Iw, bi)
	a = m.M
	if !(ru <= Ix) {
		g = 525
		h = 0
		i = bi
		j = ru
		goto b
	}
	rw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < rw {
		goto cj
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = rx
	if rx != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cj:
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		d = b
		e = H
		f = 541
		goto a
	}
	ry = 0
	rz = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[181])))
	Iz = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[182])))
	IA = m.Env.PyDict_SetItem(m, aF, Iy, Iz)
	a = m.M
	if IA < ry {
		eq = ry
		goto u
	}
	rA = 0
	rB = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[167])))
	IC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[208])))
	ID = m.Env.PyDict_SetItem(m, aF, IB, IC)
	a = m.M
	if ID < rA {
		eq = rA
		goto u
	}
	fN = 0
	rC = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[76])))
	IF = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[208])))
	IG = m.Env.PyDict_SetItem(m, aF, IE, IF)
	a = m.M
	if IG < fN {
		eq = fN
		goto u
	}
	dN = m.G1
	IH = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[224])))
	II = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[78])))
	IJ = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[1])))
	IK = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[225])))
	bj = Fn960(m, dN+644128, IH, II, IJ, IK)
	a = m.M
	if bj == 0 {
		eq = fN
		goto u
	}
	IL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+76)) = aF
	dO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dO {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO + 1
	if dO == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO
	if dO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Z:
	rD = 0
	rE = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[1])))
	IN = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[224])))
	IO = m.Env.PyDict_SetItem(m, IM, IN, bj)
	a = m.M
	if !(rD <= IO) {
		I = b
		J = 541
		K = bj
		L = rD
		goto h
	}
	rF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < rF {
		goto ck
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = rG
	if rG != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ck:
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao == 0 {
		d = b
		e = H
		f = 549
		goto a
	}
	rH = 0
	ep = 549
	rI = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[226])))
	IQ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[190])))
	IR = m.Env.PyDict_SetItem(m, ao, IP, IQ)
	a = m.M
	if !(rH <= IR) {
		I = b
		J = ep
		K = ao
		L = rH
		goto h
	}
	rJ = 0
	rK = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[227])))
	IT = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[228])))
	IU = m.Env.PyDict_SetItem(m, ao, IS, IT)
	a = m.M
	if !(rJ <= IU) {
		I = b
		J = ep
		K = ao
		L = rJ
		goto h
	}
	fO = 0
	rL = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[76])))
	IW = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[229])))
	IX = m.Env.PyDict_SetItem(m, ao, IV, IW)
	a = m.M
	if !(fO <= IX) {
		I = b
		J = ep
		K = ao
		L = fO
		goto h
	}
	dP = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[230])))
	IZ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[78])))
	I0 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[1])))
	I1 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[231])))
	bk = Fn960(m, dP+644144, IY, IZ, I0, I1)
	a = m.M
	if bk == 0 {
		I = b
		J = ep
		K = ao
		L = fO
		goto h
	}
	I2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+76)) = ao
	dQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dQ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dQ + 1
	if dQ == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dQ
	if dQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	rM = 0
	rN = m.G1
	I3 = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[1])))
	I4 = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[230])))
	I5 = m.Env.PyDict_SetItem(m, I3, I4, bk)
	a = m.M
	if !(rM <= I5) {
		g = 549
		h = 0
		i = bk
		j = rM
		goto b
	}
	rO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < rO {
		goto cl
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = rP
	if rP != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cl:
	cH = m.Env.PyDict_New(m)
	a = m.M
	if cH == 0 {
		goto j
	}
	rQ = 0
	rR = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[1])))
	I7 = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[232])))
	I8 = m.Env.PyDict_SetItem(m, I6, I7, cH)
	a = m.M
	if !(rQ <= I8) {
		g = 1
		h = 0
		i = cH
		j = rQ
		goto b
	}
	rS = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < rS {
		a3 = b
		goto m
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = rT
	if rT != 0 {
		a3 = b
		goto m
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	a3 = b
	goto m
cq:
	Jg = m.Env.PyErr_Occurred(m)
	a = m.M
	if Jg != 0 {
		a3 = d
		goto m
	}
	Jh = m.G1
	Ji = m.G3
	Jj = *(*int32)(unsafe.Add(a, uint32(Ji)))
	m.Env.PyErr_SetString(m, Jj, Jh+85138)
	a = m.M
	a3 = d
	goto m
cs:
	sg = 0
	goto ct
}
func Fn5094(m *base.Module, l0 int32) int32 {
	a := m.M
	var d5, rU, b, rV, gu, rW, rX, rY, gv, gw, d6, eL, gx, gy, gz, gA int32
	var gB, gC, eM, rZ, r0, r1, r2, eN, gD, eO, gE, r3, gF, eP, r4, gG int32
	var r5, gH, gI, gJ, gK, gL, gM, gN, eQ, H, cE, gO, gP, eR, r6, r7 int32
	var bz, d7, aM, r8, r9, gQ, gR, sa, gS, gT, eS, cF, sb, sc, eT, d8 int32
	var eU, eV, d9, ea, eW, eX, eb, eY, sd, gU, gV, ec, se, ed, gW, gX int32
	var sf, gY, gZ, eZ, ee, g0, sg, g1, g2, e0, e1, g3, g4, g5, g6, g7 int32
	var e2, g8, sh, si, sj, g9, cG, sk, ha, e3, sl, hb, sm, hc, sn, so int32
	var hd, cH, he, hf, hg, hh, sp, sq, hi, sr, ss, e4, st, hj, su, sv int32
	var sw, e5, sx, sy, sz, sA, e6, sB, sC, hk, sD, sE, sF, sG, sH, sI int32
	var sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, I int32
	var sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, ta, cI, bA, e7 int32
	var hl, tb, tc, td, hm, hn, ho, te, tf, aj, hp, tg, hq, bB, hr, th int32
	var ti, tj, hs, ht, hu, hv, hw, tk, tl, ak, hx, tm, hy, bC, hz, tn int32
	var to, tp, hA, hB, hC, hD, hE, tq, tr, al, hF, ts, hG, bD, hH, tt int32
	var tu, tv, hI, hJ, hK, hL, hM, tw, tx, am, hN, ty, hO, bE, hP, tz int32
	var tA, tB, hQ, hR, hS, hT, cJ, tC, tD, tE, tF, A, cK, hU, hV, hW int32
	var hX, V, hY, bF, hZ, tG, tH, tI, h0, h1, bG, h2, tJ, tK, tL, h3 int32
	var h4, bH, h5, tM, tN, tO, h6, h7, bI, h8, tP, tQ, tR, h9, ia, bJ int32
	var ib, tS, tT, tU, ic, id, ie, ig, ih, tV, tW, an, ii, tX, ij, bK int32
	var ik, tY, tZ, t0, il, im, in, io, e8, t1, t2, t3, t4, e9, t5, t6 int32
	var t7, t8, cL, cM, t9, ua, ub, uc, J, ud, ue, uf, ip, iq, ir, ug int32
	var uh, is, ui, uj, uk, it, ul, um, iu, iv, un, uo, up, iw, ix, cN int32
	var cO, uq, ur, us, ut, K, uu, uv, uw, iy, iz, iA, ux, uy, iB, uz int32
	var uA, uB, iC, uC, uD, iD, iE, uE, uF, uG, iF, iG, fa, cP, uH, uI int32
	var uJ, uK, aN, uL, iH, uM, uN, uO, iI, iJ, fb, cQ, uP, uQ, uR, uS int32
	var aO, uT, iK, uU, uV, uW, iL, iM, fc, cR, uX, uY, uZ, u0, aP, u1 int32
	var iN, u2, u3, u4, iO, iP, fd, cS, u5, u6, u7, u8, aQ, u9, iQ, va int32
	var vb, vc, iR, iS, fe, cT, vd, ve, vf, vg, aR, vh, iT, vi, vj, vk int32
	var iU, iV, ff, cU, vl, vm, vn, vo, aS, vp, iW, vq, vr, vs, iX, iY int32
	var fg, cV, vt, vu, vv, vw, aT, vx, iZ, vy, vz, vA, i0, i1, fh, cW int32
	var vB, vC, vD, vE, aU, vF, i2, vG, vH, vI, i3, i4, fi, cX, vJ, vK int32
	var vL, vM, aV, vN, i5, vO, vP, vQ, i6, i7, fj, cY, vR, vS, vT, vU int32
	var aW, vV, i8, vW, vX, vY, i9, ja, fk, cZ, vZ, v0, v1, v2, aX, v3 int32
	var jb, v4, v5, v6, jc, jd, fl, c0, v7, v8, v9, wa, aY, wb, je, wc int32
	var wd, we, jf, jg, t, aZ, c1, wf, wg, bL, wh, wi, W, jh, ji, wj int32
	var wk, bM, wl, wm, ao, jj, jk, jl, wn, wo, bN, wp, wq, bO, jm, jn int32
	var bP, jo, jp, jq, jr, js, jt, ju, wr, ws, wt, jv, jw, ef, wu, wv int32
	var bQ, ww, wx, X, jx, jy, jz, wy, wz, bR, wA, wB, ap, jA, jB, jC int32
	var wC, wD, bS, wE, wF, bT, jD, jE, bU, jF, jG, jH, jI, jJ, jK, jL int32
	var wG, wH, wI, jM, jN, c2, wJ, wK, bV, wL, wM, Y, jO, jP, wN, wO int32
	var bW, wP, wQ, aq, jQ, jR, jS, wR, wS, bX, wT, wU, bY, jT, jU, bZ int32
	var jV, jW, jX, jY, jZ, j0, j1, wV, wW, wX, j2, j3, c3, wY, wZ, b0 int32
	var w0, w1, Z, j4, j5, w2, w3, b1, w4, w5, ar, j6, j7, j8, w6, w7 int32
	var b2, w8, w9, b3, j9, ka, b4, kb, kc, kd, ke, kf, kg, kh, xa, xb int32
	var xc, ki, kj, xd, b5, kk, kl, km, kn, xe, xf, xg, ko, kp, fm, c4 int32
	var xh, xi, xj, xk, a0, xl, kq, xm, xn, xo, kr, ks, fn, c5, xp, xq int32
	var xr, xs, a1, xt, kt, xu, xv, xw, ku, kv, b6, kw, xx, fo, xy, b7 int32
	var xz, kx, b8, xA, xB, xC, fp, xD, xE, xF, eg, ky, kz, kA, xG, xH int32
	var xI, kB, kC, kD, kE, xJ, fq, xK, xL, kF, xM, xN, c6, xO, xP, b9 int32
	var kG, kH, kI, kJ, xQ, xR, xS, kK, kL, eh, c7, xT, xU, xV, xW, R int32
	var xX, xY, xZ, kM, kN, fr, x0, x1, kO, x2, x3, kP, kQ, x4, x5, x6 int32
	var kR, kS, ei, x7, kT, x8, x9, o, ya, yb, yc, kU, yd, ye, yf, yg int32
	var kV, kW, yh, yi, kX, kY, kZ, yj, yk, k0, k1, fs, ej, c8, yl, ym int32
	var yn, yo, a2, yp, a3, k2, k3, yq, yr, ys, k4, yt, yu, k5, k6, k7 int32
	var k8, k9, ft, c9, yv, yw, yx, yy, a4, yz, la, yA, yB, yC, lb, lc int32
	var ld, ek, da, yD, yE, yF, yG, as, yH, yI, yJ, yK, le, yL, yM, lf int32
	var lg, lh, li, lj, el, db, yN, yO, yP, yQ, at, yR, yS, yT, yU, lk int32
	var yV, yW, ll, lm, ln, lo, lp, yX, yY, lq, yZ, a5, y0, lr, ls, y1 int32
	var y2, y3, lt, lu, lv, lw, lx, y4, y5, dc, ca, ly, lz, lA, lB, y6 int32
	var y7, y8, lC, lD, fu, dd, y9, za, zb, zc, a6, zd, lE, ze, zf, zg int32
	var lF, lG, fv, de, zh, zi, zj, zk, a7, zl, lH, zm, zn, zo, lI, lJ int32
	var fw, df, zp, zq, zr, zs, a8, zt, lK, zu, zv, zw, lL, lM, em, zx int32
	var lN, zy, zz, h, zA, zB, lO, lP, lQ, zC, zD, lR, fx, lS, zE, zF int32
	var cb, lT, zG, zH, zI, lU, lV, dg, en, zJ, zK, dh, cc, lW, lX, zL int32
	var zM, di, a9, lY, lZ, l1, l2, zN, zO, zP, l3, zQ, zR, l4, l5, l6 int32
	var l7, l8, eo, dj, zS, zT, zU, zV, au, zW, zX, zY, zZ, l9, z0, z1 int32
	var ma, mb, mc, md, me, ep, dk, z2, z3, z4, z5, aa, z6, z7, fy, mf int32
	var z8, z9, Aa, mg, Ab, Ac, mh, mi, mj, mk, ml, eq, dl, Ad, Ae, Af int32
	var Ag, av, Ah, Ai, Aj, Ak, mm, Al, Am, mn, mo, mp, mq, mr, er, dm int32
	var An, Ao, Ap, Aq, aw, Ar, As, At, Au, ms, Av, Aw, mt, mu, mv, mw int32
	var fz, fA, Ax, Ay, cd, ba, mx, my, Az, AA, AB, mz, AC, AD, mA, mB int32
	var mC, mD, mE, AE, AF, mF, AG, bb, AH, mG, mH, AI, AJ, AK, mI, mJ int32
	var mK, mL, ce, es, AL, AM, AN, fB, AO, ax, fC, mM, mN, mO, cf, AP int32
	var AQ, AR, mP, mQ, cg, AS, AT, AU, mR, mS, ch, AV, AW, AX, mT, mU int32
	var mV, mW, AY, fD, AZ, A0, A1, A2, A3, ci, A4, A5, A6, et, mX, mY int32
	var mZ, A7, A8, A9, m0, eu, Ba, m1, Bb, Bc, n, m2, Bd, Be, cj, m3 int32
	var Bf, Bg, Bh, m4, m5, m6, Bi, Bj, bc, Bk, Bl, Bm, m7, Bn, Bo, m8 int32
	var m9, na, nb, nc, ev, dn, Bp, Bq, Br, Bs, ay, Bt, Bu, Bv, Bw, nd int32
	var Bx, By, ne, nf, ng, nh, ni, ew, do, Bz, BA, BB, BC, ab, BD, BE int32
	var fE, nj, BF, BG, BH, nk, BI, BJ, nl, nm, nn, no, fF, ex, dp, BK int32
	var BL, BM, BN, ck, BO, np, BP, BQ, bd, nq, nr, BR, BS, BT, ns, BU int32
	var BV, nt, nu, nv, nw, fG, fH, BW, BX, cl, be, nx, ny, BY, BZ, B0 int32
	var nz, B1, B2, nA, nB, nC, nD, nE, B3, B4, nF, B5, bf, B6, nG, nH int32
	var B7, B8, B9, nI, nJ, nK, nL, fI, dq, Ca, Cb, Cc, Cd, bg, Ce, nM int32
	var Cf, Cg, Ch, nN, nO, fJ, dr, Ci, Cj, Ck, Cl, bh, Cm, nP, Cn, Co int32
	var Cp, nQ, nR, Cq, Cr, cm, nS, Cs, Ct, cn, nT, nU, nV, nW, Cu, Cv int32
	var Cw, nX, nY, ey, ds, Cx, Cy, Cz, CA, B, CB, CC, CD, nZ, CE, CF int32
	var co, n0, n1, n2, n3, CG, n4, cp, n5, n6, CH, CI, n7, CJ, CK, fK int32
	var CL, n8, CM, CN, CO, n9, CP, CQ, CR, CS, oa, CT, CU, ob, oc, CV int32
	var CW, CX, od, oe, dt, of, CY, CZ, C0, C1, az, C2, C3, fL, og, oh int32
	var oi, C4, C5, C6, oj, ok, fM, du, C7, C8, C9, Da, bi, Db, ol, Dc int32
	var Dd, De, om, on, cq, oo, Df, fN, Dg, cr, Dh, op, cs, Di, Dj, Dk int32
	var fO, Dl, Dm, Dn, ez, oq, or, os, Do, Dp, Dq, ot, ou, ov, ow, Dr int32
	var fP, Ds, Dt, fQ, dv, Du, Dv, Dw, Dx, bj, Dy, ox, Dz, DA, DB, oy int32
	var oz, fR, dw, DC, DD, DE, DF, bk, DG, oA, DH, DI, DJ, oB, oC, dx int32
	var oD, DK, DL, DM, DN, aA, DO, DP, fS, oE, oF, oG, DQ, DR, DS, oH int32
	var oI, fT, dy, DT, DU, DV, DW, bl, DX, oJ, DY, DZ, D0, oK, oL, fU int32
	var dz, D1, D2, D3, D4, bm, D5, oM, D6, D7, D8, oN, oO, fV, dA, D9 int32
	var Ea, Eb, Ec, bn, Ed, oP, Ee, Ef, Eg, oQ, oR, oS, eA, Eh, oT, Ei int32
	var Ej, p, dB, oU, Ek, El, Em, En, aB, Eo, Ep, Eq, Er, oV, Es, Et int32
	var oW, oX, oY, oZ, fW, dC, Eu, Ev, Ew, Ex, ac, Ey, Ez, fX, o0, EA int32
	var EB, EC, o1, ED, EE, o2, o3, o4, o5, fY, dD, EF, EG, EH, EI, ad int32
	var EJ, EK, fZ, o6, EL, EM, EN, o7, EO, EP, o8, o9, pa, pb, pc, eB int32
	var dE, EQ, ER, ES, ET, ct, EU, pd, EV, EW, bo, pe, pf, EX, EY, EZ int32
	var pg, E0, E1, ph, pi, pj, pk, f0, dF, E2, E3, E4, E5, aC, E6, E7 int32
	var E8, E9, pl, Fa, Fb, pm, pn, po, pp, pq, Fc, Fd, Fe, bp, Ff, pr int32
	var ps, Fg, Fh, Fi, pt, pu, pv, pw, f1, f2, Fj, px, Fk, l, dG, py int32
	var Fl, Fm, Fn, Fo, aD, Fp, Fq, Fr, Fs, pz, Ft, Fu, pA, pB, pC, pD int32
	var f3, dH, Fv, Fw, Fx, Fy, aE, Fz, FA, FB, FC, pE, FD, FE, pF, pG int32
	var pH, pI, f4, dI, FF, FG, FH, FI, aF, FJ, FK, FL, FM, pJ, FN, FO int32
	var pK, pL, pM, pN, f5, dJ, FP, FQ, FR, FS, aG, FT, FU, FV, FW, pO int32
	var FX, FY, pP, pQ, pR, pS, pT, eC, dK, FZ, F0, F1, F2, cu, F3, pU int32
	var F4, F5, bq, pV, pW, F6, F7, F8, pX, F9, Ga, pY, pZ, p0, p1, p2 int32
	var eD, dL, Gb, Gc, Gd, Ge, cv, Gf, p3, Gg, Gh, br, p4, p5, Gi, Gj int32
	var Gk, p6, Gl, Gm, p7, p8, p9, qa, qb, Gn, Go, Gp, bs, Gq, qc, qd int32
	var Gr, Gs, Gt, qe, qf, qg, qh, Gu, Gv, cw, qi, qj, Gw, Gx, Gy, qk int32
	var ql, f6, f7, Gz, qm, GA, q, dM, qn, GB, GC, GD, GE, aH, GF, GG int32
	var GH, GI, qo, GJ, GK, qp, qq, qr, qs, f8, dN, GL, GM, GN, GO, aI int32
	var GP, GQ, GR, GS, qt, GT, GU, qu, qv, qw, qx, f9, dO, GV, GW, GX int32
	var GY, ae, GZ, G4, ga, qy, Ha, Hb, Hc, qz, Hd, He, qA, qB, qC, qD int32
	var Hf, Hg, cx, bt, qE, qF, qG, Hh, Hi, Hj, qH, Hk, Hl, qI, qJ, qK int32
	var qL, qM, Hm, Hn, Ho, bu, Hp, qN, qO, Hq, Hr, Hs, qP, qQ, qR, qS int32
	var gb, dP, Ht, Hu, Hv, Hw, bv, Hx, qT, Hy, Hz, HA, qU, qV, HB, HC int32
	var cy, HD, HE, dQ, gc, cz, qW, qX, qY, qZ, q0, q1, HF, HG, HH, q2 int32
	var q3, q4, q5, gd, HI, q6, HJ, HK, q7, ge, cA, q8, HL, HM, cB, HN int32
	var q9, cC, HO, HP, HQ, gf, HR, HS, HT, eE, ra, rb, rc, HU, HV, HW int32
	var rd, re, rf, rg, HX, gg, HY, HZ, cD, rh, ri, H0, H1, H2, rj, rk int32
	var H3, H4, H5, H6, H7, H8, H9, Ia, Ib, c, rl, rm, rn, ro, rp, rq int32
	var rr, rs, af, ag, ah, ai, rt, L, N, O, gh, gi, gj, ru, aJ, aK int32
	var aL, rv, P, Q, rw, S, T, U, d, e, f, g, rx, eF, dR, eG int32
	var eH, eI, eJ, ry, rz, dS, dT, dU, dV, dW, rA, rB, dX, dY, dZ, d0 int32
	var d1, C, D, E, z, F, G, rC, rD, gk, gl, gm, gn, gp, u, v int32
	var w, x, y, rE, rF, d2, bw, d3, d4, rG, rH, i, j, k, rI, rJ int32
	var bx, by, rK, rL, rM, Ic, Id, Ie, gq, gr, rN, rO, r, s, If, rP int32
	var Ig, Ih, gs, rQ, eK, Ii, rR, rS, Ij, Ik, Il, Im, In, Io, rT, gt int32
	var Ip, Iq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = r3, ud, uu, uL, uT, u1, u9, vh, vp, vx, vF, vN, vV, v3, wb, xl
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xt, xX, yp, yz, yH, yR, y0, zd, zl, zt, zW, z6, Ah, Ar, AH, Bt
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = BD, BO, B6, Ce, Cm, CB, C2, Db, Dy, DG, DO, DX, D5, Ed, Eo, Ey
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = EJ, EU, E6, Ff, Fp, Fz, FJ, FT, F3, Gf, Gq, GF, GP, GZ, Hp, Hx
	d5 = 0
	rU = m.G0
	b = rU - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d5
	rV = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[233])))
	if gu == d5 {
		goto cu
	}
	if gu == l0 {
		gt = d5
		goto x
	}
	rW = m.G1
	rX = m.G6
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	m.Env.PyErr_SetString(m, rY, rW+89822)
	a = m.M
	gt = -1
x:
	m.G0 = b + 272
	return gt
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	gv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gv {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gv + 1
cv:
	gw = m.G1
	*(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[233]))) = l0
	d6 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[234]))) = d6
	eL = 0
	if d6 != 0 {
		goto cw
	}
	r = eL
	s = 1
d:
	If = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[233])))
	if rP == 0 {
		goto cx
	}
	Ig = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[234])))
	if r^1|base.B2i32(Ih == 0) != 0 {
		eK = rP
		goto cy
	}
	gs = m.G1
	Fn5134(m, gs+18677, s, gs+2003)
	a = m.M
	rQ = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[233])))
	if rQ == 0 {
		goto l
	}
	eK = rQ
cy:
	Ii = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[233]))) = 0
	rR = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < rR {
		goto l
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = rS
	if rS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
l:
	In = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[233])))
	if Io != 0 {
		goto cz
	}
	rT = -1
cA:
	gt = rT
	goto x
cw:
	gx = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < gx {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = gx + 1
cB:
	gy = m.G1
	gz = m.Env.PyImport_AddModuleRef(m, gy+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[235]))) = gz
	if gz == 0 {
		r = eL
		s = 1
		goto d
	}
	gA = m.G1
	gB = m.Env.PyImport_AddModuleRef(m, gA+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[236]))) = gB
	if gB == 0 {
		r = eL
		s = 1
		goto d
	}
	gC = 0
	eM = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[233])))
	r0 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[235])))
	r1 = m.Env.PyObject_SetAttrString(m, rZ, eM+76223, r0)
	a = m.M
	if !(gC <= r1) {
		r = gC
		s = 1
		goto d
	}
	r2 = m.G7
	eN = *(*int32)(unsafe.Add(a, uint32(r2)))
	if eN&-65536 == 51314688 {
		goto cC
	}
	gD = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(eN) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(eN)>>(uint(gD)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	eO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eO + 18682
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eO + 49329
	gE = b + 64
	r3 = m.Env.PyOS_snprintf(m, gE, int32(200), eO+66380, b+gD)
	a = m.M
	gF = 1
	eP = 0
	r4 = m.Env.PyErr_WarnEx(m, eP, gE, gF)
	a = m.M
	if r4 < eP {
		r = eP
		s = gF
		goto d
	}
cC:
	gG = 0
	r5 = m.G1
	gH = m.Env.PyTuple_New(m, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[237]))) = gH
	if gH == 0 {
		r = gG
		s = 1
		goto d
	}
	gI = 0
	gJ = m.G1
	gK = m.Env.PyBytes_FromStringAndSize(m, gJ+95378, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[238]))) = gK
	if gK == 0 {
		r = gI
		s = 1
		goto d
	}
	gL = 0
	gM = m.G1
	gN = m.Env.PyUnicode_FromStringAndSize(m, gM+95378, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[239]))) = gN
	if gN == 0 {
		r = gL
		s = 1
		goto d
	}
	eQ = 0
	H = m.Env.PyBytes_FromStringAndSize(m, eQ, int32(11873))
	a = m.M
	if H == eQ {
		r = eQ
		s = 1
		goto d
	}
	cE = H + 16
	gO = 0
	gP = gO
	eR = gO
cD:
	r6 = m.G1
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(r6+255984+eR))))
	bz = gP
	d7 = r7 | 65280
	aM = eR + 1
cE:
	if d7&1 == 0 {
		goto cF
	}
	r8 = m.G1
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(r8+255984+aM))))
	*(*uint8)(unsafe.Add(a, uint32(cE+bz))) = uint8(r9)
	gQ = 1
	d9 = bz + gQ
	ea = aM + gQ
cG:
	if 11873 <= uint32(d9) {
		goto cH
	}
	if d7&512 == 0 {
		gP = d9
		eR = ea
		goto cD
	}
	bz = d9
	d7 = int32(uint32(d7) >> 1)
	aM = ea
	goto cE
cH:
	if ea != 7475 {
		goto cI
	}
	eW = 0
	eX = eW
	eb = eW
	eY = eW
cJ:
	sd = m.G1
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(sd+254016+eb))))
	gV = 0
	ec = m.Env.PyUnicode_DecodeUTF8(m, cE+eX, gU, gV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ec
	if ec == gV {
		ed = ec
		goto y
	}
	if uint32(eY) < 61 {
		ed = ec
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	se = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ed = se
y:
	if ed != 0 {
		goto cK
	}
	gW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gW {
		goto z
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gX
	if gX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	r = 0
	s = 1
	goto d
cF:
	gR = aM + 2
	sa = m.G1
	gS = sa + 255984 + aM
	gT = int32(*(*int8)(unsafe.Add(a, uint32(gS))))
	eS = gT & 255
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(gS+1))))
	if gT <= -1 {
		goto cL
	}
	eT = gR
	d8 = cF
	eU = eS
A:
	eV = d8 + 3
	if eV == 0 {
		goto cM
	}
	base.MemoryCopy(m, cE+bz, cE+(bz-(eU+d8))+-3, eV)
cM:
	d9 = eV + bz
	ea = eT
	goto cG
cL:
	if !(base.I32_extend8_s(cF) < 0) {
		eT = gR
		d8 = cF & 31
		eU = cF<<2&384 + eS
		goto A
	}
	sb = m.G1
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(sb+255984+aM+2))))
	eT = aM + 3
	d8 = sc
	eU = cF<<7&16256 + eS
	goto A
cI:
	Ic = m.G1
	Id = m.G6
	Ie = *(*int32)(unsafe.Add(a, uint32(Id)))
	m.Env.PyErr_SetString(m, Ie, Ic+64509)
	a = m.M
	gq = 1
	gr = 0
	rN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < rN {
		r = gr
		s = gq
		goto d
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = rO
	if rO != 0 {
		r = gr
		s = gq
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	r = gr
	s = gq
	goto d
cN:
	eZ = gY
	ee = -276
cO:
	g0 = m.G1
	sg = int32(*(*uint16)(unsafe.Add(a, uint32(g0+255696+ee+276))))
	g1 = sg & 511
	g2 = m.Env.PyBytes_FromStringAndSize(m, cE+eZ, g1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g0+855796+ee+2560))) = g2
	if g2 != 0 {
		goto cP
	}
	e0 = 1
	e1 = 0
	g3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g3 {
		r = e1
		s = e0
		goto d
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g4
	if g4 != 0 {
		r = e1
		s = e0
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	r = e1
	s = e0
	goto d
cK:
	sf = m.G1
	*(*int32)(unsafe.Add(a, uint32(sf+855796+eb+616))) = ed
	gY = eX + gU
	gZ = eY + 1
	if gZ != 417 {
		eX = gY
		eb = eb + 4
		eY = gZ
		goto cJ
	}
	goto cN
cQ:
	g6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g6 {
		goto B
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g7
	if g7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	e2 = 616
cR:
	g8 = 1
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh+855796+e2)))
	sj = m.Env.PyObject_Hash(m, si)
	a = m.M
	if sj == -1 {
		goto cS
	}
	g9 = e2 + 4
	if g9 == 2560 {
		goto cT
	}
	e2 = g9
	goto cR
cP:
	g5 = ee + 4
	if g5 != 0 {
		eZ = eZ + g1
		ee = g5
		goto cO
	}
	goto cQ
cT:
	cG = 0
	sk = m.G1
	ha = m.Env.PyLong_FromLong(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[240]))) = ha
	if ha == cG {
		r = cG
		s = g8
		goto d
	}
	e3 = 1
	sl = m.G1
	hb = m.Env.PyLong_FromLong(m, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[241]))) = hb
	if hb == 0 {
		r = cG
		s = e3
		goto d
	}
	sm = m.G1
	hc = m.Env.PyLong_FromLong(m, int32(128))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[242]))) = hc
	if hc == 0 {
		r = cG
		s = e3
		goto d
	}
	sn = m.Env.PyErr_Occurred(m)
	a = m.M
	if sn != 0 {
		goto e
	}
	so = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = so
	hd = 1
	cH = m.Env.PyTuple_Pack(m, hd, b)
	a = m.M
	if cH == 0 {
		goto cU
	}
	he = m.G1
	hf = Fn5095(m, 0, he+711792, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[243]))) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < hg {
		hi = hf
		goto cV
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = hh
	if hh != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cW:
	sp = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[243])))
	hi = sq
cV:
	if hi != 0 {
		goto C
	}
cU:
	sr = m.Env.PyErr_Occurred(m)
	a = m.M
	if sr == 0 {
		goto C
	}
	r = hd
	s = 1
	goto d
cS:
	r = 0
	s = g8
	goto d
e:
	rM = 1
	r = rM
	s = rM
	goto d
C:
	ss = m.Env.PyErr_Occurred(m)
	a = m.M
	if ss != 0 {
		goto e
	}
	e4 = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[243])))
	hj = Fn5095(m, st, e4+711880, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[244]))) = hj
	if hj != 0 {
		goto cX
	}
	su = m.Env.PyErr_Occurred(m)
	a = m.M
	if su != 0 {
		goto e
	}
cX:
	sv = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[245])))
	if sw == 0 {
		goto cY
	}
	e5 = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[233])))
	sy = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[246])))
	sz = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[247])))
	sA = m.Env.PyObject_SetAttr(m, sx, sy, sz)
	a = m.M
	if sA < 0 {
		goto e
	}
cY:
	e6 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if e6 == 0 {
		goto e
	}
	sB = m.G1
	sC = m.Env.PyDict_GetItemString(m, e6, sB+18682)
	a = m.M
	if sC != 0 {
		goto cZ
	}
	hk = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[233])))
	sE = m.Env.PyDict_SetItemString(m, e6, hk+18682, sD)
	a = m.M
	if sE < 0 {
		goto e
	}
cZ:
	sF = Fn5096(m)
	a = m.M
	if sF < 0 {
		goto e
	}
	sG = Fn5097(m)
	a = m.M
	if sG < 0 {
		goto e
	}
	sH = Fn5098(m)
	a = m.M
	if sH < 0 {
		goto e
	}
	sI = Fn5099(m)
	a = m.M
	if sI < 0 {
		goto e
	}
	sJ = Fn5100(m)
	a = m.M
	if sJ < 0 {
		goto e
	}
	sK = Fn5101(m)
	a = m.M
	if sK < 0 {
		goto e
	}
	sL = Fn5102(m)
	a = m.M
	if sL < 0 {
		goto e
	}
	sM = Fn5103(m)
	a = m.M
	if sM < 0 {
		goto e
	}
	sN = Fn5104(m)
	a = m.M
	if sN < 0 {
		goto e
	}
	sO = Fn5105(m)
	a = m.M
	if sO < 0 {
		goto e
	}
	sP = Fn5106(m)
	a = m.M
	if sP < 0 {
		goto e
	}
	sQ = Fn5107(m)
	a = m.M
	if sQ < 0 {
		goto e
	}
	sR = Fn5108(m)
	a = m.M
	if sR < 0 {
		goto e
	}
	sS = Fn5109(m)
	a = m.M
	if sS < 0 {
		goto e
	}
	sT = Fn5110(m)
	a = m.M
	if sT < 0 {
		goto e
	}
	sU = Fn5111(m)
	a = m.M
	if sU < 0 {
		goto e
	}
	sV = Fn5112(m)
	a = m.M
	if sV < 0 {
		goto e
	}
	sW = Fn5113(m)
	a = m.M
	if sW < 0 {
		goto e
	}
	sX = Fn5114(m)
	a = m.M
	if sX < 0 {
		goto e
	}
	I = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sY
	sZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sZ
	Ip = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Ip
	s0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s0
	s1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s1
	s2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s2
	s3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s3
	s4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s4
	s5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s5
	s6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s6
	s7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s7
	s8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s8
	s9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s9
	ta = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ta
	cI = 1
	bA = Fn5115(m, b+64, 15)
	a = m.M
	if bA == 0 {
		r = cI
		s = 12
		goto d
	}
	e7 = 0
	hl = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[234])))
	tc = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[262])))
	td = m.Env.PyDict_SetItem(m, tb, tc, bA)
	a = m.M
	if e7 <= td {
		goto c0
	}
	d = 12
	e = bA
	f = e7
	g = 0
b:
	rx = 0
	eF = d
	dR = e
	eG = f
	eH = g
	eI = rx
	eJ = rx
D:
	ry = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < ry {
		goto E
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = rz
	if rz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
E:
	if eG == 0 {
		dX = eF
		dY = eH
		dZ = eI
		d0 = eJ
		goto o
	}
	dS = eF
	dT = eG
	dU = eH
	dV = eI
	dW = eJ
F:
	rA = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < rA {
		dX = dS
		dY = dU
		dZ = dV
		d0 = dW
		goto o
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = rB
	if rB != 0 {
		dX = dS
		dY = dU
		dZ = dV
		d0 = dW
		goto o
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	dX = dS
	dY = dU
	dZ = dV
	d0 = dW
o:
	d1 = 0
	if dY == d1 {
		gk = dX
		gl = d1
		gm = d1
		gn = dZ
		gp = d0
		goto c1
	}
	C = dX
	D = d1
	E = d1
	z = dY
	F = dZ
	G = d0
g:
	rC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < rC {
		goto G
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = rD
	if rD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	gk = C
	gl = E
	gm = D
	gn = F
	gp = G
c1:
	if gn == 0 {
		d2 = gk
		bw = gl
		d3 = gm
		d4 = gp
		goto p
	}
	u = gk
	v = gl
	w = gm
	x = gn
	y = gp
f:
	rE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < rE {
		d2 = u
		bw = v
		d3 = w
		d4 = y
		goto p
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = rF
	if rF != 0 {
		d2 = u
		bw = v
		d3 = w
		d4 = y
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	d2 = u
	bw = v
	d3 = w
	d4 = y
p:
	if bw == 0 {
		goto q
	}
	rG = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < rG {
		goto q
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = rH
	if rH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
q:
	if d4 == 0 {
		bx = d2
		by = d3
		goto r
	}
	i = d2
	j = d3
	k = d4
c:
	rI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < rI {
		bx = i
		by = j
		goto r
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = rJ
	if rJ != 0 {
		bx = i
		by = j
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bx = i
	by = j
r:
	if by == 0 {
		r = cI
		s = bx
		goto d
	}
	rK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < rK {
		r = cI
		s = bx
		goto d
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = rL
	if rL != 0 {
		r = cI
		s = bx
		goto d
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	r = cI
	s = bx
	goto d
c0:
	hm = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hm {
		goto H
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hn
	if hn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
H:
	ho = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = te
	tf = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[264])))
	aj = Fn5116(m, tf, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	if aj != 0 {
		goto c2
	}
	c = 17
a:
	r = 1
	s = c
	goto d
j:
	d = S
	e = T
	f = U
	g = 0
	goto b
h:
	rw = 0
	d = P
	e = Q
	f = rw
	g = rw
	goto b
m:
	rv = 0
	C = aJ
	D = aK
	E = rv
	z = t
	F = aL
	G = rv
	goto g
s:
	ru = 0
	C = gh
	D = ru
	E = gi
	z = t
	F = gj
	G = ru
	goto g
i:
	d = L
	e = N
	f = 0
	g = O
	goto b
k:
	rt = 0
	eF = af
	dR = ag
	eG = rt
	eH = ah
	eI = ai
	eJ = rt
	goto D
I:
	eF = ro
	dR = rp
	eG = rq
	eH = rr
	eI = 0
	eJ = rs
	goto D
J:
	ro = rl
	rp = n
	rq = 0
	rr = rm
	rs = rn
	goto I
c2:
	hp = 17
	tg = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[263])))
	bB = Fn5117(m, aj, hq)
	a = m.M
	if bB == 0 {
		S = hp
		T = aj
		U = e7
		goto j
	}
	hr = 0
	th = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[234])))
	tj = m.Env.PyDict_SetItem(m, ti, hq, bB)
	a = m.M
	if !(hr <= tj) {
		d = hp
		e = aj
		f = bB
		g = hr
		goto b
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hs {
		goto K
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ht
	if ht != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
K:
	hu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hu {
		goto L
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hv
	if hv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
L:
	hw = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tk
	tl = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[266])))
	ak = Fn5116(m, tl, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	if ak == 0 {
		c = 18
		goto a
	}
	hx = 18
	tm = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[265])))
	bC = Fn5117(m, ak, hy)
	a = m.M
	if bC == 0 {
		P = hx
		Q = ak
		goto h
	}
	hz = 0
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[234])))
	tp = m.Env.PyDict_SetItem(m, to, hy, bC)
	a = m.M
	if tp < hz {
		d = hx
		e = ak
		f = bC
		g = hz
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hA {
		goto M
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hB
	if hB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
M:
	hC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hC {
		goto N
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hD
	if hD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
N:
	hE = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tq
	tr = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[268])))
	al = Fn5116(m, tr, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	if al == 0 {
		c = 20
		goto a
	}
	hF = 20
	ts = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[267])))
	bD = Fn5117(m, al, hG)
	a = m.M
	if bD == 0 {
		P = hF
		Q = al
		goto h
	}
	hH = 0
	tt = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[234])))
	tv = m.Env.PyDict_SetItem(m, tu, hG, bD)
	a = m.M
	if tv < hH {
		d = hF
		e = al
		f = bD
		g = hH
		goto b
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hI {
		goto O
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hJ
	if hJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
O:
	hK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hK {
		goto P
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hL
	if hL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	hM = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tw
	tx = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[270])))
	am = Fn5116(m, tx, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	if am == 0 {
		c = 21
		goto a
	}
	hN = 21
	ty = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[269])))
	bE = Fn5117(m, am, hO)
	a = m.M
	if bE == 0 {
		P = hN
		Q = am
		goto h
	}
	hP = 0
	tz = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[234])))
	tB = m.Env.PyDict_SetItem(m, tA, hO, bE)
	a = m.M
	if tB < hP {
		d = hN
		e = am
		f = bE
		g = hP
		goto b
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hQ {
		goto Q
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hR
	if hR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
Q:
	hS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hS {
		goto R
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hT
	if hT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
R:
	cJ = m.G1
	Iq = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Iq
	tC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tC
	tD = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = tD
	tE = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tE
	tF = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[275])))
	A = Fn5116(m, tF, b+64, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	if A == 0 {
		c = 22
		goto a
	}
	cK = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[274])))
	hV = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[273])))
	hW = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[272])))
	hX = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[276])))
	V = 22
	hY = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[271])))
	bF = Fn5117(m, A, hY)
	a = m.M
	if bF == 0 {
		P = V
		Q = A
		goto h
	}
	hZ = 0
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[234])))
	tI = m.Env.PyDict_SetItem(m, tH, hY, bF)
	a = m.M
	if tI < hZ {
		d = V
		e = A
		f = bF
		g = hZ
		goto b
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < h0 {
		goto S
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = h1
	if h1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
S:
	bG = Fn5117(m, A, hX)
	a = m.M
	if bG == 0 {
		P = V
		Q = A
		goto h
	}
	h2 = 0
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[234])))
	tL = m.Env.PyDict_SetItem(m, tK, hX, bG)
	a = m.M
	if tL < h2 {
		d = V
		e = A
		f = bG
		g = h2
		goto b
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < h3 {
		goto T
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = h4
	if h4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
T:
	bH = Fn5117(m, A, hW)
	a = m.M
	if bH == 0 {
		P = V
		Q = A
		goto h
	}
	h5 = 0
	tM = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[234])))
	tO = m.Env.PyDict_SetItem(m, tN, hW, bH)
	a = m.M
	if tO < h5 {
		d = V
		e = A
		f = bH
		g = h5
		goto b
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < h6 {
		goto U
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = h7
	if h7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
U:
	bI = Fn5117(m, A, hV)
	a = m.M
	if bI == 0 {
		P = V
		Q = A
		goto h
	}
	h8 = 0
	tP = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[234])))
	tR = m.Env.PyDict_SetItem(m, tQ, hV, bI)
	a = m.M
	if tR < h8 {
		d = V
		e = A
		f = bI
		g = h8
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < h9 {
		goto V
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ia
	if ia != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
V:
	bJ = Fn5117(m, A, hU)
	a = m.M
	if bJ == 0 {
		P = V
		Q = A
		goto h
	}
	ib = 0
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[234])))
	tU = m.Env.PyDict_SetItem(m, tT, hU, bJ)
	a = m.M
	if tU < ib {
		d = V
		e = A
		f = bJ
		g = ib
		goto b
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ic {
		goto W
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = id
	if id != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
W:
	ie = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ie {
		goto X
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ig
	if ig != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	ih = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tV
	tW = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[278])))
	an = Fn5116(m, tW, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	if an == 0 {
		c = 23
		goto a
	}
	ii = 23
	tX = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[277])))
	bK = Fn5117(m, an, ij)
	a = m.M
	if bK == 0 {
		P = ii
		Q = an
		goto h
	}
	ik = 0
	tY = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[234])))
	t0 = m.Env.PyDict_SetItem(m, tZ, ij, bK)
	a = m.M
	if t0 < ik {
		d = ii
		e = an
		f = bK
		g = ik
		goto b
	}
	il = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < il {
		goto Y
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = im
	if im != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
Y:
	in = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < in {
		goto Z
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = io
	if io != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Z:
	e8 = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[234])))
	t2 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[250])))
	t3 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[279])))
	t4 = m.Env.PyDict_SetItem(m, t1, t2, t3)
	a = m.M
	if !(0 <= t4) {
		c = 32
		goto a
	}
	e9 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[234])))
	t6 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[280])))
	t7 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[281])))
	t8 = m.Env.PyDict_SetItem(m, t5, t6, t7)
	a = m.M
	if !(0 <= t8) {
		c = 34
		goto a
	}
	cL = 0
	cM = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[248])))
	ua = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[282])))
	ub = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[234])))
	uc = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[283])))
	J = Fn5118(m, cM+710880, cL, t9, cL, ua, ub, uc)
	a = m.M
	if J == 0 {
		c = 35
		goto a
	}
	ud = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[284])))
	ip = 0
	iq = m.Env.PyObject_CallObject(m, uf, ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = iq
	ir = 35
	if iq == ip {
		S = ir
		T = J
		U = cL
		goto j
	}
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[250])))
	is = Fn5119(m, uh)
	a = m.M
	if is == 0 {
		d = 37
		e = J
		f = cL
		g = 0
		goto b
	}
	ui = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(ui)+8)) = is
	uj = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[280])))
	it = Fn5119(m, uk)
	a = m.M
	if it == 0 {
		d = 38
		e = J
		f = cL
		g = 0
		goto b
	}
	ul = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(ul)+12)) = it
	um = m.G2
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = um + 2724
	iu = 0
	iv = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[234])))
	uo = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[248])))
	up = m.Env.PyDict_SetItem(m, un, uo, J)
	a = m.M
	if up < iu {
		S = ir
		T = J
		U = iu
		goto j
	}
	iw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iw {
		goto aa
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ix
	if ix != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aa:
	cN = 0
	cO = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[249])))
	ur = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[282])))
	us = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[234])))
	ut = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[285])))
	K = Fn5118(m, cO+710896, cN, uq, cN, ur, us, ut)
	a = m.M
	if K == 0 {
		c = 65
		goto a
	}
	uu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[284])))
	iy = 0
	iz = m.Env.PyObject_CallObject(m, uw, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = iz
	iA = 65
	if iz == iy {
		S = iA
		T = K
		U = cN
		goto j
	}
	ux = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[250])))
	iB = Fn5119(m, uy)
	a = m.M
	if iB == 0 {
		d = 66
		e = K
		f = cN
		g = 0
		goto b
	}
	uz = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(uz)+8)) = iB
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[280])))
	iC = Fn5119(m, uB)
	a = m.M
	if iC == 0 {
		d = 67
		e = K
		f = cN
		g = 0
		goto b
	}
	uC = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(uC)+12)) = iC
	uD = m.G2
	*(*int32)(unsafe.Add(a, uint32(K)+72)) = uD + 2725
	iD = 0
	iE = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[234])))
	uF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[249])))
	uG = m.Env.PyDict_SetItem(m, uE, uF, K)
	a = m.M
	if uG < iD {
		S = iA
		T = K
		U = iD
		goto j
	}
	iF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iF {
		goto ab
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iG
	if iG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	fa = 0
	cP = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[286])))
	uI = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[282])))
	uJ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[234])))
	uK = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[287])))
	aN = Fn5118(m, cP+710912, fa, uH, fa, uI, uJ, uK)
	a = m.M
	if aN == 0 {
		c = 89
		goto a
	}
	uL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	iH = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[234])))
	uN = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[286])))
	uO = m.Env.PyDict_SetItem(m, uM, uN, aN)
	a = m.M
	if !(0 <= uO) {
		d = 89
		e = aN
		f = fa
		g = 0
		goto b
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iI {
		goto ac
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iJ
	if iJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ac:
	fb = 0
	cQ = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[288])))
	uQ = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[282])))
	uR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[234])))
	uS = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[289])))
	aO = Fn5118(m, cQ+710928, fb, uP, fb, uQ, uR, uS)
	a = m.M
	if aO == 0 {
		c = 96
		goto a
	}
	uT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	iK = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[234])))
	uV = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[288])))
	uW = m.Env.PyDict_SetItem(m, uU, uV, aO)
	a = m.M
	if !(0 <= uW) {
		d = 96
		e = aO
		f = fb
		g = 0
		goto b
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iL {
		goto ad
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iM
	if iM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ad:
	fc = 0
	cR = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[290])))
	uY = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[282])))
	uZ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[234])))
	u0 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[291])))
	aP = Fn5118(m, cR+710944, fc, uX, fc, uY, uZ, u0)
	a = m.M
	if aP == 0 {
		c = 103
		goto a
	}
	u1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	iN = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[234])))
	u3 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[290])))
	u4 = m.Env.PyDict_SetItem(m, u2, u3, aP)
	a = m.M
	if !(0 <= u4) {
		d = 103
		e = aP
		f = fc
		g = 0
		goto b
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iO {
		goto ae
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iP
	if iP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ae:
	fd = 0
	cS = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[292])))
	u6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[282])))
	u7 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[234])))
	u8 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[293])))
	aQ = Fn5118(m, cS+710960, fd, u5, fd, u6, u7, u8)
	a = m.M
	if aQ == 0 {
		c = 110
		goto a
	}
	u9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	iQ = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[234])))
	vb = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[292])))
	vc = m.Env.PyDict_SetItem(m, va, vb, aQ)
	a = m.M
	if !(0 <= vc) {
		d = 110
		e = aQ
		f = fd
		g = 0
		goto b
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iR {
		goto af
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iS
	if iS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
af:
	fe = 0
	cT = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[294])))
	ve = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[282])))
	vf = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[234])))
	vg = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[295])))
	aR = Fn5118(m, cT+710976, fe, vd, fe, ve, vf, vg)
	a = m.M
	if aR == 0 {
		c = 117
		goto a
	}
	vh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	iT = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[234])))
	vj = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[294])))
	vk = m.Env.PyDict_SetItem(m, vi, vj, aR)
	a = m.M
	if !(0 <= vk) {
		d = 117
		e = aR
		f = fe
		g = 0
		goto b
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iU {
		goto ag
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iV
	if iV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ag:
	ff = 0
	cU = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[296])))
	vm = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[282])))
	vn = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[234])))
	vo = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[297])))
	aS = Fn5118(m, cU+710992, ff, vl, ff, vm, vn, vo)
	a = m.M
	if aS == 0 {
		c = 124
		goto a
	}
	vp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	iW = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[234])))
	vr = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[296])))
	vs = m.Env.PyDict_SetItem(m, vq, vr, aS)
	a = m.M
	if !(0 <= vs) {
		d = 124
		e = aS
		f = ff
		g = 0
		goto b
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iX {
		goto ah
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iY
	if iY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ah:
	fg = 0
	cV = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[298])))
	vu = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[282])))
	vv = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[234])))
	vw = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[299])))
	aT = Fn5118(m, cV+711008, fg, vt, fg, vu, vv, vw)
	a = m.M
	if aT == 0 {
		c = 131
		goto a
	}
	vx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	iZ = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[234])))
	vz = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[298])))
	vA = m.Env.PyDict_SetItem(m, vy, vz, aT)
	a = m.M
	if !(0 <= vA) {
		d = 131
		e = aT
		f = fg
		g = 0
		goto b
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < i0 {
		goto ai
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = i1
	if i1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ai:
	fh = 0
	cW = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[300])))
	vC = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[282])))
	vD = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[234])))
	vE = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[301])))
	aU = Fn5118(m, cW+711024, fh, vB, fh, vC, vD, vE)
	a = m.M
	if aU == 0 {
		c = 138
		goto a
	}
	vF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	i2 = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[234])))
	vH = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[300])))
	vI = m.Env.PyDict_SetItem(m, vG, vH, aU)
	a = m.M
	if !(0 <= vI) {
		d = 138
		e = aU
		f = fh
		g = 0
		goto b
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < i3 {
		goto aj
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = i4
	if i4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aj:
	fi = 0
	cX = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[302])))
	vK = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[282])))
	vL = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[234])))
	vM = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[303])))
	aV = Fn5118(m, cX+711040, fi, vJ, fi, vK, vL, vM)
	a = m.M
	if aV == 0 {
		c = 145
		goto a
	}
	vN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	i5 = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[234])))
	vP = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[302])))
	vQ = m.Env.PyDict_SetItem(m, vO, vP, aV)
	a = m.M
	if !(0 <= vQ) {
		d = 145
		e = aV
		f = fi
		g = 0
		goto b
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < i6 {
		goto ak
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = i7
	if i7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ak:
	fj = 0
	cY = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[304])))
	vS = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[282])))
	vT = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[234])))
	vU = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[305])))
	aW = Fn5118(m, cY+711056, fj, vR, fj, vS, vT, vU)
	a = m.M
	if aW == 0 {
		c = 152
		goto a
	}
	vV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	i8 = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[234])))
	vX = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[304])))
	vY = m.Env.PyDict_SetItem(m, vW, vX, aW)
	a = m.M
	if !(0 <= vY) {
		d = 152
		e = aW
		f = fj
		g = 0
		goto b
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i9 {
		goto al
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ja
	if ja != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
al:
	fk = 0
	cZ = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[306])))
	v0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[282])))
	v1 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[234])))
	v2 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[307])))
	aX = Fn5118(m, cZ+711072, fk, vZ, fk, v0, v1, v2)
	a = m.M
	if aX == 0 {
		c = 159
		goto a
	}
	v3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	jb = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[234])))
	v5 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[306])))
	v6 = m.Env.PyDict_SetItem(m, v4, v5, aX)
	a = m.M
	if !(0 <= v6) {
		d = 159
		e = aX
		f = fk
		g = 0
		goto b
	}
	jc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jc {
		goto am
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jd
	if jd != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
am:
	fl = 0
	c0 = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[308])))
	v8 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[282])))
	v9 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[234])))
	wa = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[309])))
	aY = Fn5118(m, c0+711088, fl, v7, fl, v8, v9, wa)
	a = m.M
	if aY == 0 {
		c = 166
		goto a
	}
	wb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	je = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[234])))
	wd = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[308])))
	we = m.Env.PyDict_SetItem(m, wc, wd, aY)
	a = m.M
	if !(0 <= we) {
		d = 166
		e = aY
		f = fl
		g = 0
		goto b
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jf {
		goto an
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jg
	if jg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
an:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		c = 174
		goto a
	}
	aZ = 174
	c1 = 0
	wf = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[286])))
	bL = Fn5119(m, wg)
	a = m.M
	if bL == 0 {
		aJ = aZ
		aK = c1
		aL = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	wh = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wi
	W = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if W == 0 {
		aJ = aZ
		aK = c1
		aL = bL
		goto m
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jh {
		goto ao
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ji
	if ji != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ao:
	wj = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[288])))
	bM = Fn5119(m, wk)
	a = m.M
	if bM != 0 {
		goto c3
	}
	jj = 0
c4:
	C = 175
	D = c1
	E = W
	z = t
	F = jj
	G = 0
	goto g
c5:
	jk = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jk {
		goto ap
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jl
	if jl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ap:
	wn = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[290])))
	bN = Fn5119(m, wo)
	a = m.M
	if bN != 0 {
		goto c6
	}
	C = 176
	D = c1
	E = W
	z = t
	F = 0
	G = ao
	goto g
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	wl = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wm
	ao = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if ao != 0 {
		goto c5
	}
	jj = bM
	goto c4
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	wp = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wq
	bO = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if bO == 0 {
		C = 176
		D = c1
		E = W
		z = t
		F = bN
		G = ao
		goto g
	}
	jm = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < jm {
		goto aq
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = jn
	if jn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	bP = Fn5115(m, b+64, 3)
	a = m.M
	if bP == 0 {
		C = aZ
		D = bO
		E = W
		z = t
		F = 0
		G = ao
		goto g
	}
	jo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jo {
		goto ar
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jp
	if jp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ar:
	jq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jq {
		goto as
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jr
	if jr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
as:
	js = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < js {
		goto at
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = jt
	if jt != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
at:
	ju = 0
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[313])))
	wt = m.Env.PyDict_SetItem(m, t, ws, bP)
	a = m.M
	if wt < ju {
		aJ = aZ
		aK = ju
		aL = bP
		goto m
	}
	jv = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jv {
		goto au
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = jw
	if jw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
au:
	ef = 0
	wu = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[292])))
	bQ = Fn5119(m, wv)
	a = m.M
	if bQ != 0 {
		goto c7
	}
	jx = 0
c8:
	gh = 177
	gi = ef
	gj = jx
	goto s
c9:
	jy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jy {
		goto av
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jz
	if jz != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
av:
	wy = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[294])))
	bR = Fn5119(m, wz)
	a = m.M
	if bR != 0 {
		goto da
	}
	jA = 0
db:
	C = 178
	D = X
	E = ef
	z = t
	F = jA
	G = 0
	goto g
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	ww = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wx
	X = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if X != 0 {
		goto c9
	}
	jx = bQ
	goto c8
dc:
	jB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < jB {
		goto aw
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = jC
	if jC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aw:
	wC = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[296])))
	bS = Fn5119(m, wD)
	a = m.M
	if bS != 0 {
		goto dd
	}
	C = 179
	D = X
	E = ef
	z = t
	F = 0
	G = ap
	goto g
da:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	wA = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wB
	ap = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if ap != 0 {
		goto dc
	}
	jA = bR
	goto db
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	wE = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wF
	bT = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if bT == 0 {
		C = 179
		D = X
		E = ef
		z = t
		F = bS
		G = ap
		goto g
	}
	jD = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jD {
		goto ax
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = jE
	if jE != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	bU = Fn5115(m, b+64, 3)
	a = m.M
	if bU == 0 {
		C = 177
		D = X
		E = bT
		z = t
		F = 0
		G = ap
		goto g
	}
	jF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jF {
		goto ay
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jG
	if jG != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ay:
	jH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jH {
		goto az
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jI
	if jI != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
az:
	jJ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jJ {
		goto aA
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jK
	if jK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aA:
	jL = 0
	wG = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[311])))
	wI = m.Env.PyDict_SetItem(m, t, wH, bU)
	a = m.M
	if wI < jL {
		aJ = aZ
		aK = jL
		aL = bU
		goto m
	}
	jM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < jM {
		goto aB
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = jN
	if jN != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aB:
	c2 = 0
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[298])))
	bV = Fn5119(m, wK)
	a = m.M
	if bV == 0 {
		aJ = 180
		aK = c2
		aL = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	wL = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wM
	Y = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if Y == 0 {
		aJ = 180
		aK = c2
		aL = bV
		goto m
	}
	jO = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < jO {
		goto aC
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = jP
	if jP != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aC:
	wN = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[300])))
	bW = Fn5119(m, wO)
	a = m.M
	if bW != 0 {
		goto de
	}
	jQ = 0
df:
	C = 181
	D = c2
	E = Y
	z = t
	F = jQ
	G = 0
	goto g
dg:
	jR = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < jR {
		goto aD
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = jS
	if jS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aD:
	wR = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[302])))
	bX = Fn5119(m, wS)
	a = m.M
	if bX != 0 {
		goto dh
	}
	C = 182
	D = c2
	E = Y
	z = t
	F = 0
	G = aq
	goto g
de:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wQ
	aq = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if aq != 0 {
		goto dg
	}
	jQ = bW
	goto df
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	wT = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wU
	bY = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if bY == 0 {
		C = 182
		D = c2
		E = Y
		z = t
		F = bX
		G = aq
		goto g
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jT {
		goto aE
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jU
	if jU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	bZ = Fn5115(m, b+64, 3)
	a = m.M
	if bZ == 0 {
		C = 180
		D = bY
		E = Y
		z = t
		F = 0
		G = aq
		goto g
	}
	jV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jV {
		goto aF
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jW
	if jW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aF:
	jX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jX {
		goto aG
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jY
	if jY != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aG:
	jZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jZ {
		goto aH
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = j0
	if j0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aH:
	j1 = 0
	wV = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[310])))
	wX = m.Env.PyDict_SetItem(m, t, wW, bZ)
	a = m.M
	if wX < j1 {
		aJ = aZ
		aK = j1
		aL = bZ
		goto m
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < j2 {
		goto aI
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = j3
	if j3 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aI:
	c3 = 0
	wY = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[304])))
	b0 = Fn5119(m, wZ)
	a = m.M
	if b0 == 0 {
		gh = 183
		gi = c3
		gj = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	w0 = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w1
	Z = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if Z == 0 {
		gh = 183
		gi = c3
		gj = b0
		goto s
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < j4 {
		goto aJ
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = j5
	if j5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aJ:
	w2 = m.G1
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[306])))
	b1 = Fn5119(m, w3)
	a = m.M
	if b1 != 0 {
		goto di
	}
	j6 = 0
dj:
	C = 184
	D = Z
	E = c3
	z = t
	F = j6
	G = 0
	goto g
dk:
	j7 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < j7 {
		goto aK
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = j8
	if j8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aK:
	w6 = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[308])))
	b2 = Fn5119(m, w7)
	a = m.M
	if b2 != 0 {
		goto dl
	}
	C = 185
	D = Z
	E = c3
	z = t
	F = 0
	G = ar
	goto g
di:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	w4 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w5
	ar = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if ar != 0 {
		goto dk
	}
	j6 = b1
	goto dj
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	w8 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w9
	b3 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if b3 == 0 {
		C = 185
		D = Z
		E = c3
		z = t
		F = b2
		G = ar
		goto g
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < j9 {
		goto aL
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = ka
	if ka != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	b4 = Fn5115(m, b+64, 3)
	a = m.M
	if b4 == 0 {
		C = 183
		D = Z
		E = b3
		z = t
		F = 0
		G = ar
		goto g
	}
	kb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kb {
		goto aM
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kc
	if kc != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aM:
	kd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kd {
		goto aN
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ke
	if ke != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aN:
	kf = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < kf {
		goto aO
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = kg
	if kg != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aO:
	kh = 0
	xa = m.G1
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[312])))
	xc = m.Env.PyDict_SetItem(m, t, xb, b4)
	a = m.M
	if xc < kh {
		aJ = aZ
		aK = kh
		aL = b4
		goto m
	}
	ki = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ki {
		goto aP
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = kj
	if kj != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	xd = m.G32
	b5 = Fn5122(m, xd, b+68, -2147483647)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kk {
		goto aQ
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kl
	if kl != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aQ:
	if b5 == 0 {
		c = 173
		goto a
	}
	km = 0
	kn = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[234])))
	xf = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[314])))
	xg = m.Env.PyDict_SetItem(m, xe, xf, b5)
	a = m.M
	if !(km <= xg) {
		d = 173
		e = b5
		f = km
		g = 0
		goto b
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ko {
		goto aR
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = kp
	if kp != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aR:
	fm = 0
	c4 = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[251])))
	xi = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[282])))
	xj = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[234])))
	xk = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[315])))
	a0 = Fn5118(m, c4+711104, fm, xh, fm, xi, xj, xk)
	a = m.M
	if a0 == 0 {
		c = 188
		goto a
	}
	xl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	kq = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[234])))
	xn = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[251])))
	xo = m.Env.PyDict_SetItem(m, xm, xn, a0)
	a = m.M
	if !(0 <= xo) {
		d = 188
		e = a0
		f = fm
		g = 0
		goto b
	}
	kr = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kr {
		goto aS
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ks
	if ks != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aS:
	fn = 0
	c5 = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[253])))
	xq = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[282])))
	xr = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[234])))
	xs = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[316])))
	a1 = Fn5118(m, c5+711120, fn, xp, fn, xq, xr, xs)
	a = m.M
	if a1 == 0 {
		c = 206
		goto a
	}
	xt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	kt = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[234])))
	xv = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[253])))
	xw = m.Env.PyDict_SetItem(m, xu, xv, a1)
	a = m.M
	if !(0 <= xw) {
		d = 206
		e = a1
		f = fn
		g = 0
		goto b
	}
	ku = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ku {
		goto aT
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kv
	if kv != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aT:
	b6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5123(m, b6, b+60, b+56, b+52)
	a = m.M
	kw = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xx
	fo = 0
	xy = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[317])))
	b7 = Fn5116(m, xy, b+64, 1)
	a = m.M
	if b7 == fo {
		fp = fo
		goto aU
	}
	xz = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[253])))
	b8 = Fn5117(m, b7, kx)
	a = m.M
	if b8 == 0 {
		fp = fo
		goto aU
	}
	xA = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[234])))
	xC = m.Env.PyDict_SetItem(m, xB, kx, b8)
	a = m.M
	if 0 <= xC {
		goto dm
	}
	fp = b8
aU:
	Fn5093(m, b7)
	a = m.M
	Fn5093(m, fp)
	a = m.M
	xD = m.G3
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	xF = Fn5124(m, b6, xE)
	a = m.M
	if xF == 0 {
		goto dn
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b6)+88))
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b6)+88)) = ky
	if eg == ky {
		goto t
	}
	kz = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < kz {
		goto t
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = kA
	if kA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
t:
	xG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	xH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5125(m, b6, xG, xH, xI)
	a = m.M
do:
	kF = 235
	xM = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[318])))
	c6 = Fn5119(m, xN)
	a = m.M
	if c6 == 0 {
		c = kF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	xO = m.G1
	xP = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xP
	b9 = Fn5122(m, c6, b+68, -2147483647)
	a = m.M
	kG = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kG {
		goto aV
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = kH
	if kH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aV:
	if b9 == 0 {
		c = kF
		goto a
	}
	kI = 0
	kJ = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[234])))
	xR = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[319])))
	xS = m.Env.PyDict_SetItem(m, xQ, xR, b9)
	a = m.M
	if kI <= xS {
		goto dp
	}
	d = 235
	e = b9
	f = kI
	g = 0
	goto b
aW:
	c = 1198
	goto a
dq:
	H9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ia = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ib = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5125(m, cA, H9, Ia, Ib)
	a = m.M
	c = 1206
	goto a
dr:
	H6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	H7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5125(m, cq, H6, H7, H8)
	a = m.M
	c = 738
	goto a
ds:
	H3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5125(m, ce, H3, H4, H5)
	a = m.M
	c = 438
	goto a
aX:
	m0 = 0
	eu = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[237])))
	m1 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[257])))
	Bb = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[282])))
	Bc = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[320])))
	n = Fn5127(m, m0, Ba, m1, m1, Bb, Bc)
	a = m.M
	if n != 0 {
		goto dt
	}
	c = 443
	goto a
n:
	Fn5093(m, ax)
	a = m.M
	Fn5093(m, ci)
	a = m.M
	A4 = m.G3
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	A6 = Fn5124(m, ce, A5)
	a = m.M
	if A6 == 0 {
		goto ds
	}
	et = *(*int32)(unsafe.Add(a, uint32(ce)+88))
	mX = 0
	*(*int32)(unsafe.Add(a, uint32(ce)+88)) = mX
	if et == mX {
		goto u
	}
	mY = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < mY {
		goto u
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = mZ
	if mZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
u:
	A7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	A8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5125(m, ce, A7, A8, A9)
	a = m.M
	goto aX
aY:
	ci = 0
	goto n
dn:
	A1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	A2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5125(m, b6, A1, A2, A3)
	a = m.M
	c = 226
	goto a
dm:
	kB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kB {
		goto aZ
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kC
	if kC != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aZ:
	kD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kD {
		goto a0
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = kE
	if kE != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
a0:
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5093(m, xJ)
	a = m.M
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fq
	xK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5093(m, xK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fq
	xL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5093(m, xL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fq
	goto do
dp:
	kK = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < kK {
		goto a1
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = kL
	if kL != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
a1:
	eh = 0
	c7 = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[255])))
	xU = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[282])))
	xV = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[234])))
	xW = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[321])))
	R = Fn5118(m, c7+711136, eh, xT, eh, xU, xV, xW)
	a = m.M
	if R == 0 {
		c = 237
		goto a
	}
	xX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	xY = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[322])))
	kM = 0
	kN = m.Env.PyObject_CallObject(m, xZ, kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = kN
	fr = 237
	if kN == kM {
		S = fr
		T = R
		U = eh
		goto j
	}
	x0 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[319])))
	kO = Fn5119(m, x1)
	a = m.M
	if kO == 0 {
		S = fr
		T = R
		U = eh
		goto j
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(R)+56))
	*(*int32)(unsafe.Add(a, uint32(x2)+8)) = kO
	x3 = m.G2
	*(*int32)(unsafe.Add(a, uint32(R)+72)) = x3 + 2726
	kP = 0
	kQ = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[234])))
	x5 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[255])))
	x6 = m.Env.PyDict_SetItem(m, x4, x5, R)
	a = m.M
	if x6 < kP {
		S = fr
		T = R
		U = kP
		goto j
	}
	kR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kR {
		goto a2
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kS
	if kS != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a2:
	ei = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[237])))
	kT = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[323])))
	x8 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[282])))
	x9 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[324])))
	o = Fn5127(m, 0, x7, kT, kT, x8, x9)
	a = m.M
	if o == 0 {
		c = 273
		goto a
	}
	ya = *(*int32)(unsafe.Add(a, uint32(o)+4))
	yb = m.G9
	yc = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[325])))
	if ya != yb {
		goto du
	}
	yd = m.G5
	ye = m.Env.PyDict_SetItem(m, o, kU, yd)
	a = m.M
	kV = ye
dv:
	kW = 0
	if kW <= kV {
		goto dw
	}
	d = 278
	e = o
	f = kW
	g = 0
	goto b
du:
	yf = m.G5
	yg = m.Env.PyObject_SetItem(m, o, kU, yf)
	a = m.M
	kV = yg
	goto dv
dw:
	yh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	yi = m.G9
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[237])))
	kZ = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[326])))
	if yh != yi {
		goto dx
	}
	yj = m.Env.PyDict_SetItem(m, o, kZ, kY)
	a = m.M
	k0 = yj
dy:
	k1 = 0
	if k1 <= k0 {
		goto dz
	}
	d = 279
	e = o
	f = k1
	g = 0
	goto b
dx:
	yk = m.Env.PyObject_SetItem(m, o, kZ, kY)
	a = m.M
	k0 = yk
	goto dy
dz:
	fs = 281
	ej = 0
	c8 = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[327])))
	ym = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[282])))
	yn = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[234])))
	yo = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[328])))
	a2 = Fn5118(m, c8+711152, 2, yl, ej, ym, yn, yo)
	a = m.M
	if a2 == ej {
		L = fs
		N = o
		O = ej
		goto i
	}
	yp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	a3 = Fn5128(m, a2)
	a = m.M
	if a3 == 0 {
		d = fs
		e = o
		f = a2
		g = ej
		goto b
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < k2 {
		goto a3
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = k3
	if k3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a3:
	yq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	yr = m.G9
	ys = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[329])))
	if yq != yr {
		goto dA
	}
	yt = m.Env.PyDict_SetItem(m, o, k4, a3)
	a = m.M
	k5 = yt
dB:
	k6 = 0
	if k6 <= k5 {
		goto dC
	}
	d = fs
	e = o
	f = k6
	g = a3
	goto b
dA:
	yu = m.Env.PyObject_SetItem(m, o, k4, a3)
	a = m.M
	k5 = yu
	goto dB
dC:
	k7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < k7 {
		goto a4
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = k8
	if k8 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a4:
	k9 = 284
	ft = 0
	c9 = m.G1
	yv = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[330])))
	yw = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[282])))
	yx = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[234])))
	yy = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[331])))
	a4 = Fn5118(m, c9+711168, 1, yv, ft, yw, yx, yy)
	a = m.M
	if a4 == ft {
		S = k9
		T = o
		U = ft
		goto j
	}
	yz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	la = 0
	yA = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[332])))
	yC = Fn5129(m, o, yB, a4)
	a = m.M
	if yC < la {
		d = k9
		e = o
		f = la
		g = a4
		goto b
	}
	lb = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lb {
		goto a5
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lc
	if lc != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a5:
	ld = 289
	ek = 0
	da = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[333])))
	yE = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[282])))
	yF = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[234])))
	yG = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[334])))
	as = Fn5118(m, da+711184, ek, yD, ek, yE, yF, yG)
	a = m.M
	if as == ek {
		S = ld
		T = o
		U = ek
		goto j
	}
	yH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	yI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	yJ = m.G9
	yK = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[335])))
	if yI != yJ {
		goto dD
	}
	yL = m.Env.PyDict_SetItem(m, o, le, as)
	a = m.M
	lf = yL
dE:
	lg = 0
	if lf < lg {
		d = ld
		e = o
		f = lg
		g = as
		goto b
	}
	lh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lh {
		goto a6
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = li
	if li != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a6:
	lj = 292
	el = 0
	db = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[336])))
	yO = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[282])))
	yP = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[234])))
	yQ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[337])))
	at = Fn5118(m, db+711200, el, yN, el, yO, yP, yQ)
	a = m.M
	if at == el {
		S = lj
		T = o
		U = el
		goto j
	}
	yR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	yS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	yT = m.G9
	yU = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[338])))
	if yS != yT {
		goto dF
	}
	yV = m.Env.PyDict_SetItem(m, o, lk, at)
	a = m.M
	ll = yV
dG:
	lm = 0
	if ll < lm {
		d = lj
		e = o
		f = lm
		g = at
		goto b
	}
	ln = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ln {
		goto a7
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = lo
	if lo != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a7:
	lp = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[237])))
	yY = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[323])))
	lq = 273
	yZ = m.G8
	a5 = Fn5130(m, yZ, yY, yX, o)
	a = m.M
	if a5 == 0 {
		P = lq
		Q = o
		goto h
	}
	y0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	lr = 0
	ls = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[234])))
	y2 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[323])))
	y3 = m.Env.PyDict_SetItem(m, y1, y2, a5)
	a = m.M
	if y3 < lr {
		d = lq
		e = o
		f = lr
		g = a5
		goto b
	}
	lt = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < lt {
		goto a8
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = lu
	if lu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a8:
	lv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lv {
		goto a9
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lw
	if lw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a9:
	lx = 295
	y4 = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[323])))
	dc = Fn5119(m, y5)
	a = m.M
	if dc == 0 {
		c = lx
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ca = Fn5122(m, dc, b+68, -2147483648)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ly {
		goto ba
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = lz
	if lz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
ba:
	if ca == 0 {
		c = lx
		goto a
	}
	lA = 0
	lB = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[234])))
	y7 = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[261])))
	y8 = m.Env.PyDict_SetItem(m, y6, y7, ca)
	a = m.M
	if lA <= y8 {
		goto dH
	}
	d = 295
	e = ca
	f = lA
	g = 0
	goto b
dD:
	yM = m.Env.PyObject_SetItem(m, o, le, as)
	a = m.M
	lf = yM
	goto dE
dF:
	yW = m.Env.PyObject_SetItem(m, o, lk, at)
	a = m.M
	ll = yW
	goto dG
dH:
	lC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < lC {
		goto bb
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = lD
	if lD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bb:
	fu = 0
	dd = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[339])))
	za = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[282])))
	zb = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[234])))
	zc = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[340])))
	a6 = Fn5118(m, dd+711216, fu, y9, fu, za, zb, zc)
	a = m.M
	if a6 == 0 {
		c = 297
		goto a
	}
	zd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	lE = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[234])))
	zf = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[339])))
	zg = m.Env.PyDict_SetItem(m, ze, zf, a6)
	a = m.M
	if !(0 <= zg) {
		d = 297
		e = a6
		f = fu
		g = 0
		goto b
	}
	lF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lF {
		goto bc
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lG
	if lG != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bc:
	fv = 0
	de = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[341])))
	zi = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[282])))
	zj = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[234])))
	zk = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[342])))
	a7 = Fn5118(m, de+711232, fv, zh, fv, zi, zj, zk)
	a = m.M
	if a7 == 0 {
		c = 313
		goto a
	}
	zl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	lH = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[234])))
	zn = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[341])))
	zo = m.Env.PyDict_SetItem(m, zm, zn, a7)
	a = m.M
	if !(0 <= zo) {
		d = 313
		e = a7
		f = fv
		g = 0
		goto b
	}
	lI = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lI {
		goto bd
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lJ
	if lJ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bd:
	fw = 0
	df = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[343])))
	zq = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[282])))
	zr = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[234])))
	zs = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[344])))
	a8 = Fn5118(m, df+711248, fw, zp, fw, zq, zr, zs)
	a = m.M
	if a8 == 0 {
		c = 359
		goto a
	}
	zt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	lK = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[234])))
	zv = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[343])))
	zw = m.Env.PyDict_SetItem(m, zu, zv, a8)
	a = m.M
	if !(0 <= zw) {
		d = 359
		e = a8
		f = fw
		g = 0
		goto b
	}
	lL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < lL {
		goto be
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = lM
	if lM != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
be:
	em = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[237])))
	lN = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[256])))
	zy = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[282])))
	zz = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[345])))
	h = Fn5127(m, 0, zx, lN, lN, zy, zz)
	a = m.M
	if h == 0 {
		c = 369
		goto a
	}
	zA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zB = m.G9
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[346])))
	lQ = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[326])))
	if zA != zB {
		goto dI
	}
	zC = m.Env.PyDict_SetItem(m, h, lQ, lP)
	a = m.M
	lR = zC
dJ:
	fx = 0
	if fx <= lR {
		goto dK
	}
	d = 374
	e = h
	f = fx
	g = 0
	goto b
dI:
	zD = m.Env.PyObject_SetItem(m, h, lQ, lP)
	a = m.M
	lR = zD
	goto dJ
dK:
	lS = 377
	zE = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[341])))
	cb = Fn5119(m, zF)
	a = m.M
	if cb == 0 {
		S = lS
		T = h
		U = fx
		goto j
	}
	lT = 0
	zG = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[332])))
	zI = Fn5129(m, h, zH, cb)
	a = m.M
	if !(lT <= zI) {
		d = lS
		e = h
		f = cb
		g = lT
		goto b
	}
	lU = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < lU {
		goto bf
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = lV
	if lV != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bf:
	dg = 378
	en = 0
	zJ = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[269])))
	dh = Fn5119(m, zK)
	a = m.M
	if dh == en {
		L = dg
		N = h
		O = en
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cc = Fn5122(m, dh, b+68, -2147483648)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < lW {
		goto bg
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = lX
	if lX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bg:
	if cc == 0 {
		L = dg
		N = h
		O = en
		goto i
	}
	zL = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[343])))
	di = Fn5119(m, zM)
	a = m.M
	if di == 0 {
		af = dg
		ag = h
		ah = en
		ai = cc
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = di
	a9 = Fn5122(m, cc, b+68, -2147483647)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lY {
		goto bh
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = lZ
	if lZ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
bh:
	l1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < l1 {
		goto bi
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = l2
	if l2 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bi:
	if a9 == 0 {
		P = dg
		Q = h
		goto h
	}
	zN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zO = m.G9
	zP = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[335])))
	if zN != zO {
		goto dL
	}
	zQ = m.Env.PyDict_SetItem(m, h, l3, a9)
	a = m.M
	l4 = zQ
dM:
	l5 = 0
	if l5 <= l4 {
		goto dN
	}
	d = dg
	e = h
	f = a9
	g = l5
	goto b
dL:
	zR = m.Env.PyObject_SetItem(m, h, l3, a9)
	a = m.M
	l4 = zR
	goto dM
dN:
	l6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < l6 {
		goto bj
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = l7
	if l7 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bj:
	l8 = 380
	eo = 0
	dj = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[347])))
	zT = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[282])))
	zU = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[234])))
	zV = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[348])))
	au = Fn5118(m, dj+711264, eo, zS, eo, zT, zU, zV)
	a = m.M
	if au == eo {
		L = l8
		N = h
		O = eo
		goto i
	}
	zW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	zX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zY = m.G9
	zZ = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[349])))
	if zX != zY {
		goto dO
	}
	z0 = m.Env.PyDict_SetItem(m, h, l9, au)
	a = m.M
	ma = z0
dP:
	mb = 0
	if mb <= ma {
		goto dQ
	}
	d = l8
	e = h
	f = au
	g = mb
	goto b
dO:
	z1 = m.Env.PyObject_SetItem(m, h, l9, au)
	a = m.M
	ma = z1
	goto dP
dQ:
	mc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mc {
		goto bk
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = md
	if md != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bk:
	me = 395
	ep = 0
	dk = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[350])))
	z3 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[282])))
	z4 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[234])))
	z5 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[351])))
	aa = Fn5118(m, dk+711280, ep, z2, ep, z3, z4, z5)
	a = m.M
	if aa == ep {
		L = me
		N = h
		O = ep
		goto i
	}
	z6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	z7 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = fy
	mf = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < mf {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = mf + 1
dR:
	z8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z9 = m.G9
	Aa = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[353])))
	if z8 != z9 {
		goto dS
	}
	Ab = m.Env.PyDict_SetItem(m, h, mg, aa)
	a = m.M
	mh = Ab
dT:
	mi = 0
	if mi <= mh {
		goto dU
	}
	d = me
	e = h
	f = aa
	g = mi
	goto b
dS:
	Ac = m.Env.PyObject_SetItem(m, h, mg, aa)
	a = m.M
	mh = Ac
	goto dT
dU:
	mj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < mj {
		goto bl
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = mk
	if mk != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bl:
	ml = 400
	eq = 0
	dl = m.G1
	Ad = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[354])))
	Ae = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[282])))
	Af = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[234])))
	Ag = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[355])))
	av = Fn5118(m, dl+711296, eq, Ad, eq, Ae, Af, Ag)
	a = m.M
	if av == eq {
		L = ml
		N = h
		O = eq
		goto i
	}
	Ah = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	Ai = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Aj = m.G9
	Ak = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[338])))
	if Ai != Aj {
		goto dV
	}
	Al = m.Env.PyDict_SetItem(m, h, mm, av)
	a = m.M
	mn = Al
dW:
	mo = 0
	if mo <= mn {
		goto dX
	}
	d = ml
	e = h
	f = av
	g = mo
	goto b
dV:
	Am = m.Env.PyObject_SetItem(m, h, mm, av)
	a = m.M
	mn = Am
	goto dW
dX:
	mp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < mp {
		goto bm
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = mq
	if mq != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bm:
	mr = 404
	er = 0
	dm = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[356])))
	Ao = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[282])))
	Ap = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[234])))
	Aq = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[357])))
	aw = Fn5118(m, dm+711312, er, An, er, Ao, Ap, Aq)
	a = m.M
	if aw == er {
		L = mr
		N = h
		O = er
		goto i
	}
	Ar = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	As = *(*int32)(unsafe.Add(a, uint32(h)+4))
	At = m.G9
	Au = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[358])))
	if As != At {
		goto dY
	}
	Av = m.Env.PyDict_SetItem(m, h, ms, aw)
	a = m.M
	mt = Av
dZ:
	mu = 0
	if mu <= mt {
		goto d0
	}
	d = mr
	e = h
	f = aw
	g = mu
	goto b
dY:
	Aw = m.Env.PyObject_SetItem(m, h, ms, aw)
	a = m.M
	mt = Aw
	goto dZ
d0:
	mv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < mv {
		goto bn
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = mw
	if mw != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bn:
	fz = 434
	fA = 0
	Ax = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[276])))
	cd = Fn5119(m, Ay)
	a = m.M
	if cd == fA {
		L = fz
		N = h
		O = fA
		goto i
	}
	ba = Fn5128(m, cd)
	a = m.M
	if ba == 0 {
		d = fz
		e = h
		f = cd
		g = fA
		goto b
	}
	mx = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < mx {
		goto bo
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = my
	if my != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bo:
	Az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	AA = m.G9
	AB = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[359])))
	if Az != AA {
		goto d1
	}
	AC = m.Env.PyDict_SetItem(m, h, mz, ba)
	a = m.M
	mA = AC
d2:
	mB = 0
	if mA < mB {
		af = fz
		ag = h
		ah = mB
		ai = ba
		goto k
	}
	mC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < mC {
		goto bp
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = mD
	if mD != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bp:
	mE = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[237])))
	AF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[256])))
	mF = 369
	AG = m.G8
	bb = Fn5130(m, AG, AF, AE, h)
	a = m.M
	if bb == 0 {
		P = mF
		Q = h
		goto h
	}
	AH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	mG = 0
	mH = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[234])))
	AJ = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[256])))
	AK = m.Env.PyDict_SetItem(m, AI, AJ, bb)
	a = m.M
	if AK < mG {
		af = mF
		ag = h
		ah = mG
		ai = bb
		goto k
	}
	mI = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < mI {
		goto bq
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = mJ
	if mJ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bq:
	mK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mK {
		goto br
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = mL
	if mL != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
br:
	ce = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5123(m, ce, b+52, b+56, b+60)
	a = m.M
	es = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = AL
	AM = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = AM
	AN = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = AN
	fB = 0
	AO = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[317])))
	ax = Fn5116(m, AO, b+64, 3)
	a = m.M
	if ax == fB {
		ci = fB
		goto n
	}
	fC = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[323])))
	mN = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[261])))
	mO = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[256])))
	cf = Fn5117(m, ax, mO)
	a = m.M
	if cf == 0 {
		ci = fB
		goto n
	}
	AP = m.G1
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[234])))
	AR = m.Env.PyDict_SetItem(m, AQ, mO, cf)
	a = m.M
	if 0 <= AR {
		goto d3
	}
	ci = cf
	goto n
d1:
	AD = m.Env.PyObject_SetItem(m, h, mz, ba)
	a = m.M
	mA = AD
	goto d2
d3:
	mP = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mP {
		goto bs
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = mQ
	if mQ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bs:
	cg = Fn5117(m, ax, mN)
	a = m.M
	if cg == 0 {
		goto aY
	}
	AS = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[234])))
	AU = m.Env.PyDict_SetItem(m, AT, mN, cg)
	a = m.M
	if AU < 0 {
		ci = cg
		goto n
	}
	mR = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < mR {
		goto bt
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = mS
	if mS != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bt:
	ch = Fn5117(m, ax, mM)
	a = m.M
	if ch == 0 {
		goto aY
	}
	AV = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[234])))
	AX = m.Env.PyDict_SetItem(m, AW, mM, ch)
	a = m.M
	if AX < 0 {
		ci = ch
		goto n
	}
	mT = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < mT {
		goto bu
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = mU
	if mU != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bu:
	mV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mV {
		goto bv
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mW
	if mW != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bv:
	AY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5093(m, AY)
	a = m.M
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fD
	AZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5093(m, AZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fD
	A0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5093(m, A0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fD
	goto aX
dt:
	m2 = 450
	Bd = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[341])))
	cj = Fn5119(m, Be)
	a = m.M
	if cj == 0 {
		L = m2
		N = n
		O = m0
		goto i
	}
	m3 = 0
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[332])))
	Bh = Fn5129(m, n, Bg, cj)
	a = m.M
	if Bh < m3 {
		af = m2
		ag = n
		ah = m3
		ai = cj
		goto k
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < m4 {
		goto bw
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = m5
	if m5 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bw:
	m6 = 451
	Bi = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[343])))
	bc = Fn5119(m, Bj)
	a = m.M
	if bc == 0 {
		P = m6
		Q = n
		goto h
	}
	Bk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Bl = m.G9
	Bm = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[335])))
	if Bk != Bl {
		goto d4
	}
	Bn = m.Env.PyDict_SetItem(m, n, m7, bc)
	a = m.M
	m8 = Bn
d5:
	m9 = 0
	if m8 < m9 {
		af = m6
		ag = n
		ah = m9
		ai = bc
		goto k
	}
	na = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < na {
		goto bx
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nb
	if nb != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bx:
	nc = 453
	ev = 0
	dn = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[360])))
	Bq = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[282])))
	Br = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[234])))
	Bs = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[361])))
	ay = Fn5118(m, dn+711328, ev, Bp, ev, Bq, Br, Bs)
	a = m.M
	if ay == ev {
		L = nc
		N = n
		O = ev
		goto i
	}
	Bt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	Bu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Bv = m.G9
	Bw = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[362])))
	if Bu != Bv {
		goto d6
	}
	Bx = m.Env.PyDict_SetItem(m, n, nd, ay)
	a = m.M
	ne = Bx
d7:
	nf = 0
	if ne < nf {
		af = nc
		ag = n
		ah = nf
		ai = ay
		goto k
	}
	ng = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ng {
		goto by
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = nh
	if nh != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
by:
	ni = 472
	ew = 0
	do = m.G1
	Bz = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[363])))
	BA = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[282])))
	BB = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[234])))
	BC = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[364])))
	ab = Fn5118(m, do+711344, ew, Bz, ew, BA, BB, BC)
	a = m.M
	if ab == ew {
		L = ni
		N = n
		O = ew
		goto i
	}
	BD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	BE = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = fE
	nj = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < nj {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = nj + 1
d8:
	BF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	BG = m.G9
	BH = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[353])))
	if BF != BG {
		goto d9
	}
	BI = m.Env.PyDict_SetItem(m, n, nk, ab)
	a = m.M
	nl = BI
ea:
	nm = 0
	if nl < nm {
		af = ni
		ag = n
		ah = nm
		ai = ab
		goto k
	}
	nn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nn {
		goto bz
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = no
	if no != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bz:
	fF = 491
	ex = 0
	dp = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[365])))
	BL = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[282])))
	BM = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[234])))
	BN = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[366])))
	ck = Fn5118(m, dp+711360, ex, BK, ex, BL, BM, BN)
	a = m.M
	if ck == ex {
		L = fF
		N = n
		O = ex
		goto i
	}
	BO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	np = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = np
	BP = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[367])))
	bd = Fn5122(m, BQ, b+68, -2147483647)
	a = m.M
	nq = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < nq {
		goto bA
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = nr
	if nr != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bA:
	if bd == 0 {
		L = fF
		N = n
		O = np
		goto i
	}
	BR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	BS = m.G9
	BT = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[368])))
	if BR != BS {
		goto eb
	}
	BU = m.Env.PyDict_SetItem(m, n, ns, bd)
	a = m.M
	nt = BU
ec:
	nu = 0
	if nt < nu {
		af = fF
		ag = n
		ah = nu
		ai = bd
		goto k
	}
	nv = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < nv {
		goto bB
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = nw
	if nw != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bB:
	fG = 495
	fH = 0
	BW = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[276])))
	cl = Fn5119(m, BX)
	a = m.M
	if cl == fH {
		L = fG
		N = n
		O = fH
		goto i
	}
	be = Fn5128(m, cl)
	a = m.M
	if be == 0 {
		af = fG
		ag = n
		ah = fH
		ai = cl
		goto k
	}
	nx = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < nx {
		goto bC
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ny
	if ny != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bC:
	BY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	BZ = m.G9
	B0 = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[359])))
	if BY != BZ {
		goto ed
	}
	B1 = m.Env.PyDict_SetItem(m, n, nz, be)
	a = m.M
	nA = B1
ee:
	nB = 0
	if nA < nB {
		rl = fG
		rm = nB
		rn = be
		goto J
	}
	nC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < nC {
		goto bD
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = nD
	if nD != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bD:
	nE = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[237])))
	B4 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[257])))
	nF = 443
	B5 = m.G8
	bf = Fn5130(m, B5, B4, B3, n)
	a = m.M
	if bf == 0 {
		P = nF
		Q = n
		goto h
	}
	B6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	nG = 0
	nH = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[234])))
	B8 = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[257])))
	B9 = m.Env.PyDict_SetItem(m, B7, B8, bf)
	a = m.M
	if B9 < nG {
		rl = nF
		rm = nG
		rn = bf
		goto J
	}
	nI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < nI {
		goto bE
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = nJ
	if nJ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bE:
	nK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < nK {
		goto bF
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = nL
	if nL != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bF:
	fI = 0
	dq = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[369])))
	Cb = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[282])))
	Cc = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[234])))
	Cd = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[370])))
	bg = Fn5118(m, dq+711376, fI, Ca, fI, Cb, Cc, Cd)
	a = m.M
	if bg != 0 {
		goto ef
	}
	c = 500
	goto a
d4:
	Bo = m.Env.PyObject_SetItem(m, n, m7, bc)
	a = m.M
	m8 = Bo
	goto d5
d6:
	By = m.Env.PyObject_SetItem(m, n, nd, ay)
	a = m.M
	ne = By
	goto d7
d9:
	BJ = m.Env.PyObject_SetItem(m, n, nk, ab)
	a = m.M
	nl = BJ
	goto ea
eb:
	BV = m.Env.PyObject_SetItem(m, n, ns, bd)
	a = m.M
	nt = BV
	goto ec
ed:
	B2 = m.Env.PyObject_SetItem(m, n, nz, be)
	a = m.M
	nA = B2
	goto ee
ef:
	Ce = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	nM = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[234])))
	Cg = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[369])))
	Ch = m.Env.PyDict_SetItem(m, Cf, Cg, bg)
	a = m.M
	if !(0 <= Ch) {
		d = 500
		e = bg
		f = fI
		g = 0
		goto b
	}
	nN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < nN {
		goto bG
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = nO
	if nO != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bG:
	fJ = 0
	dr = m.G1
	Ci = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[371])))
	Cj = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[282])))
	Ck = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[234])))
	Cl = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[372])))
	bh = Fn5118(m, dr+711392, fJ, Ci, fJ, Cj, Ck, Cl)
	a = m.M
	if bh == 0 {
		c = 505
		goto a
	}
	Cm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	nP = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[234])))
	Co = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[371])))
	Cp = m.Env.PyDict_SetItem(m, Cn, Co, bh)
	a = m.M
	if !(0 <= Cp) {
		d = 505
		e = bh
		f = fJ
		g = 0
		goto b
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < nQ {
		goto bH
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = nR
	if nR != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bH:
	Cq = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[265])))
	cm = Fn5119(m, Cr)
	a = m.M
	if cm == 0 {
		c = 520
		goto a
	}
	nS = 0
	Cs = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[373])))
	cn = Fn5131(m, cm, Ct, nS)
	a = m.M
	if cn == 0 {
		d = 520
		e = cm
		f = nS
		g = 0
		goto b
	}
	nT = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < nT {
		goto bI
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = nU
	if nU != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bI:
	nV = 0
	nW = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[234])))
	Cv = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[374])))
	Cw = m.Env.PyDict_SetItem(m, Cu, Cv, cn)
	a = m.M
	if !(nV <= Cw) {
		i = 520
		j = nV
		k = cn
		goto c
	}
	nX = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < nX {
		goto bJ
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = nY
	if nY != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bJ:
	ey = 0
	ds = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[375])))
	Cy = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[282])))
	Cz = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[234])))
	CA = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[376])))
	B = Fn5118(m, ds+711408, ey, Cx, ey, Cy, Cz, CA)
	a = m.M
	if B == 0 {
		c = 522
		goto a
	}
	CB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	CC = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[377])))
	nZ = m.Env.PyObject_CallObject(m, CD, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = nZ
	if nZ == 0 {
		i = 522
		j = ey
		k = B
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	CE = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[378])))
	co = Fn5122(m, CF, b+68, -2147483648)
	a = m.M
	if co == 0 {
		i = 523
		j = ey
		k = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = co
	n0 = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if n0 == 0 {
		n1 = 0
		ro = 523
		rp = co
		rq = n1
		rr = n1
		rs = B
		goto I
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < n2 {
		goto bK
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = n3
	if n3 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bK:
	CG = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(CG)+8)) = n0
	n4 = 0
	cp = m.Env.PySet_New(m, n4)
	a = m.M
	if cp == 0 {
		i = 524
		j = n4
		k = B
		goto c
	}
	n5 = 0
	n6 = 524
	CH = m.G34
	CI = m.Env.PySet_Add(m, cp, CH)
	a = m.M
	if !(n5 <= CI) {
		u = n6
		v = n5
		w = 0
		x = cp
		y = B
		goto f
	}
	n7 = 0
	CJ = m.G20
	CK = m.Env.PySet_Add(m, cp, CJ)
	a = m.M
	if !(n7 <= CK) {
		u = n6
		v = n7
		w = 0
		x = cp
		y = B
		goto f
	}
	fK = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(fK)+12)) = cp
	CL = m.G31
	n8 = *(*int32)(unsafe.Add(a, uint32(CL)))
	if 1073741823 < n8 {
		goto eg
	}
	CM = m.G31
	*(*int32)(unsafe.Add(a, uint32(CM))) = n8 + 1
eg:
	CN = m.G31
	*(*int32)(unsafe.Add(a, uint32(fK)+16)) = CN
	CO = m.G8
	n9 = *(*int32)(unsafe.Add(a, uint32(CO)))
	if 1073741823 < n9 {
		goto eh
	}
	CP = m.G8
	*(*int32)(unsafe.Add(a, uint32(CP))) = n9 + 1
eh:
	CQ = m.G8
	*(*int32)(unsafe.Add(a, uint32(fK)+20)) = CQ
	CR = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[379])))
	oa = Fn5132(m, CS)
	a = m.M
	if oa == 0 {
		i = 525
		j = 0
		k = B
		goto c
	}
	CT = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(CT)+24)) = oa
	CU = m.G2
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = CU + 2727
	ob = 0
	oc = m.G1
	CV = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[234])))
	CW = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[375])))
	CX = m.Env.PyDict_SetItem(m, CV, CW, B)
	a = m.M
	if !(ob <= CX) {
		i = 522
		j = ob
		k = B
		goto c
	}
	od = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < od {
		goto bL
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = oe
	if oe != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bL:
	dt = m.G1
	of = 0
	CY = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[254])))
	CZ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[282])))
	C0 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[234])))
	C1 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[380])))
	az = Fn5118(m, dt+711424, of, CY, of, CZ, C0, C1)
	a = m.M
	if az == 0 {
		c = 555
		goto a
	}
	C2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	C3 = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(az)+64)) = fL
	og = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < og {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = og + 1
ei:
	oh = 0
	oi = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[234])))
	C5 = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[254])))
	C6 = m.Env.PyDict_SetItem(m, C4, C5, az)
	a = m.M
	if !(oh <= C6) {
		i = 555
		j = oh
		k = az
		goto c
	}
	oj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < oj {
		goto bM
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ok
	if ok != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bM:
	fM = 0
	du = m.G1
	C7 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[382])))
	C8 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[282])))
	C9 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[234])))
	Da = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[383])))
	bi = Fn5118(m, du+711440, fM, C7, fM, C8, C9, Da)
	a = m.M
	if bi == 0 {
		c = 604
		goto a
	}
	Db = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	ol = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[234])))
	Dd = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[382])))
	De = m.Env.PyDict_SetItem(m, Dc, Dd, bi)
	a = m.M
	if !(0 <= De) {
		i = 604
		j = fM
		k = bi
		goto c
	}
	om = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < om {
		goto bN
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = on
	if on != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bN:
	cq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5123(m, cq, b+60, b+56, b+52)
	a = m.M
	oo = m.G1
	Df = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Df
	fN = 0
	Dg = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[317])))
	cr = Fn5116(m, Dg, b+64, 1)
	a = m.M
	if cr == fN {
		fO = fN
		goto bO
	}
	Dh = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[382])))
	cs = Fn5117(m, cr, op)
	a = m.M
	if cs == 0 {
		fO = fN
		goto bO
	}
	Di = m.G1
	Dj = *(*int32)(unsafe.Add(a, uint32(Di)+uint32(_consts[234])))
	Dk = m.Env.PyDict_SetItem(m, Dj, op, cs)
	a = m.M
	if 0 <= Dk {
		goto ej
	}
	fO = cs
bO:
	Fn5093(m, fO)
	a = m.M
	Fn5093(m, cr)
	a = m.M
	Dl = m.G3
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)))
	Dn = Fn5124(m, cq, Dm)
	a = m.M
	if Dn == 0 {
		goto dr
	}
	ez = *(*int32)(unsafe.Add(a, uint32(cq)+88))
	oq = 0
	*(*int32)(unsafe.Add(a, uint32(cq)+88)) = oq
	if ez == oq {
		goto v
	}
	or = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < or {
		goto v
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = os
	if os != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
v:
	Do = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Dp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Dq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5125(m, cq, Do, Dp, Dq)
	a = m.M
ek:
	fQ = 0
	dv = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[252])))
	Dv = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[282])))
	Dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[234])))
	Dx = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[384])))
	bj = Fn5118(m, dv+711456, fQ, Du, fQ, Dv, Dw, Dx)
	a = m.M
	if bj != 0 {
		goto el
	}
	c = 747
	goto a
ej:
	ot = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ot {
		goto bP
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ou
	if ou != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bP:
	ov = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ov {
		goto bQ
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ow
	if ow != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bQ:
	Dr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5093(m, Dr)
	a = m.M
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fP
	Ds = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5093(m, Ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fP
	Dt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5093(m, Dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fP
	goto ek
el:
	Dy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	ox = m.G1
	Dz = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[234])))
	DA = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[252])))
	DB = m.Env.PyDict_SetItem(m, Dz, DA, bj)
	a = m.M
	if !(0 <= DB) {
		i = 747
		j = fQ
		k = bj
		goto c
	}
	oy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < oy {
		goto bR
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = oz
	if oz != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bR:
	fR = 0
	dw = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[385])))
	DD = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[282])))
	DE = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[234])))
	DF = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[386])))
	bk = Fn5118(m, dw+711472, fR, DC, fR, DD, DE, DF)
	a = m.M
	if bk == 0 {
		c = 756
		goto a
	}
	DG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	oA = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[234])))
	DI = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[385])))
	DJ = m.Env.PyDict_SetItem(m, DH, DI, bk)
	a = m.M
	if !(0 <= DJ) {
		i = 756
		j = fR
		k = bk
		goto c
	}
	oB = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < oB {
		goto bS
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = oC
	if oC != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bS:
	dx = m.G1
	oD = 0
	DK = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[387])))
	DL = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[282])))
	DM = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[234])))
	DN = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[388])))
	aA = Fn5118(m, dx+711488, oD, DK, oD, DL, DM, DN)
	a = m.M
	if aA == 0 {
		c = 783
		goto a
	}
	DO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	DP = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = fS
	oE = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < oE {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = oE + 1
em:
	oF = 0
	oG = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[234])))
	DR = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[387])))
	DS = m.Env.PyDict_SetItem(m, DQ, DR, aA)
	a = m.M
	if !(oF <= DS) {
		i = 783
		j = oF
		k = aA
		goto c
	}
	oH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < oH {
		goto bT
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = oI
	if oI != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bT:
	fT = 0
	dy = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[389])))
	DU = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[282])))
	DV = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[234])))
	DW = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[390])))
	bl = Fn5118(m, dy+711504, fT, DT, fT, DU, DV, DW)
	a = m.M
	if bl == 0 {
		c = 828
		goto a
	}
	DX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	oJ = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[234])))
	DZ = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[389])))
	D0 = m.Env.PyDict_SetItem(m, DY, DZ, bl)
	a = m.M
	if !(0 <= D0) {
		i = 828
		j = fT
		k = bl
		goto c
	}
	oK = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oK {
		goto bU
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = oL
	if oL != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bU:
	fU = 0
	dz = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[391])))
	D2 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[282])))
	D3 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[234])))
	D4 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[392])))
	bm = Fn5118(m, dz+711520, fU, D1, fU, D2, D3, D4)
	a = m.M
	if bm == 0 {
		c = 870
		goto a
	}
	D5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	oM = m.G1
	D6 = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[234])))
	D7 = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[391])))
	D8 = m.Env.PyDict_SetItem(m, D6, D7, bm)
	a = m.M
	if !(0 <= D8) {
		i = 870
		j = fU
		k = bm
		goto c
	}
	oN = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oN {
		goto bV
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = oO
	if oO != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bV:
	fV = 0
	dA = m.G1
	D9 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[258])))
	Ea = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[282])))
	Eb = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[234])))
	Ec = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[393])))
	bn = Fn5118(m, dA+711536, fV, D9, fV, Ea, Eb, Ec)
	a = m.M
	if bn == 0 {
		c = 896
		goto a
	}
	Ed = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	oP = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[234])))
	Ef = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[258])))
	Eg = m.Env.PyDict_SetItem(m, Ee, Ef, bn)
	a = m.M
	if !(0 <= Eg) {
		i = 896
		j = fV
		k = bn
		goto c
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < oQ {
		goto bW
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = oR
	if oR != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bW:
	oS = 0
	eA = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[237])))
	oT = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[259])))
	Ei = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[282])))
	Ej = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[394])))
	p = Fn5127(m, oS, Eh, oT, oT, Ei, Ej)
	a = m.M
	if p == 0 {
		c = 1016
		goto a
	}
	dB = m.G1
	oU = 0
	Ek = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[395])))
	El = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[282])))
	Em = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[234])))
	En = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[396])))
	aB = Fn5118(m, dB+711552, oU, Ek, oU, El, Em, En)
	a = m.M
	if aB == 0 {
		i = 1023
		j = oS
		k = p
		goto c
	}
	Eo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	Ep = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Eq = m.G9
	Er = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[397])))
	if Ep != Eq {
		goto en
	}
	Es = m.Env.PyDict_SetItem(m, p, oV, aB)
	a = m.M
	oW = Es
eo:
	oX = 0
	if oX <= oW {
		goto ep
	}
	u = 1023
	v = oX
	w = 0
	x = aB
	y = p
	goto f
en:
	Et = m.Env.PyObject_SetItem(m, p, oV, aB)
	a = m.M
	oW = Et
	goto eo
ep:
	oY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < oY {
		goto bX
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = oZ
	if oZ != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bX:
	fW = 0
	dC = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[398])))
	Ev = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[282])))
	Ew = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[234])))
	Ex = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[399])))
	ac = Fn5118(m, dC+711568, fW, Eu, fW, Ev, Ew, Ex)
	a = m.M
	if ac == 0 {
		i = 1030
		j = fW
		k = p
		goto c
	}
	Ey = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	Ez = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = fX
	o0 = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < o0 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = o0 + 1
eq:
	EA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	EB = m.G9
	EC = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[400])))
	if EA != EB {
		goto er
	}
	ED = m.Env.PyDict_SetItem(m, p, o1, ac)
	a = m.M
	o2 = ED
es:
	o3 = 0
	if o3 <= o2 {
		goto et
	}
	u = 1030
	v = o3
	w = 0
	x = ac
	y = p
	goto f
er:
	EE = m.Env.PyObject_SetItem(m, p, o1, ac)
	a = m.M
	o2 = EE
	goto es
et:
	o4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < o4 {
		goto bY
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = o5
	if o5 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bY:
	fY = 0
	dD = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[401])))
	EG = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[282])))
	EH = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[234])))
	EI = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[402])))
	ad = Fn5118(m, dD+711584, fY, EF, fY, EG, EH, EI)
	a = m.M
	if ad == 0 {
		i = 1037
		j = fY
		k = p
		goto c
	}
	EJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	EK = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = fZ
	o6 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < o6 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = o6 + 1
eu:
	EL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	EM = m.G9
	EN = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[353])))
	if EL != EM {
		goto ev
	}
	EO = m.Env.PyDict_SetItem(m, p, o7, ad)
	a = m.M
	o8 = EO
ew:
	o9 = 0
	if o9 <= o8 {
		goto ex
	}
	u = 1037
	v = o9
	w = 0
	x = ad
	y = p
	goto f
ev:
	EP = m.Env.PyObject_SetItem(m, p, o7, ad)
	a = m.M
	o8 = EP
	goto ew
ex:
	pa = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < pa {
		goto bZ
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = pb
	if pb != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bZ:
	pc = 1040
	eB = 0
	dE = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[403])))
	ER = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[282])))
	ES = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[234])))
	ET = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[404])))
	ct = Fn5118(m, dE+711600, eB, EQ, eB, ER, ES, ET)
	a = m.M
	if ct == eB {
		i = pc
		j = eB
		k = p
		goto c
	}
	EU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ct
	pd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pd
	EV = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[367])))
	bo = Fn5122(m, EW, b+68, -2147483647)
	a = m.M
	pe = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < pe {
		goto b0
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = pf
	if pf != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
b0:
	if bo == 0 {
		i = pc
		j = pd
		k = p
		goto c
	}
	EX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	EY = m.G9
	EZ = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[368])))
	if EX != EY {
		goto ey
	}
	E0 = m.Env.PyDict_SetItem(m, p, pg, bo)
	a = m.M
	ph = E0
ez:
	pi = 0
	if pi <= ph {
		goto eA
	}
	u = 1040
	v = pi
	w = 0
	x = bo
	y = p
	goto f
ey:
	E1 = m.Env.PyObject_SetItem(m, p, pg, bo)
	a = m.M
	ph = E1
	goto ez
eA:
	pj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < pj {
		goto b1
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = pk
	if pk != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
b1:
	f0 = 0
	dF = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[405])))
	E3 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[282])))
	E4 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[234])))
	E5 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[406])))
	aC = Fn5118(m, dF+711616, f0, E2, f0, E3, E4, E5)
	a = m.M
	if aC == 0 {
		i = 1044
		j = f0
		k = p
		goto c
	}
	E6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	E7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E8 = m.G9
	E9 = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[335])))
	if E7 != E8 {
		goto eB
	}
	Fa = m.Env.PyDict_SetItem(m, p, pl, aC)
	a = m.M
	pm = Fa
eC:
	pn = 0
	if pn <= pm {
		goto eD
	}
	u = 1044
	v = pn
	w = 0
	x = aC
	y = p
	goto f
eB:
	Fb = m.Env.PyObject_SetItem(m, p, pl, aC)
	a = m.M
	pm = Fb
	goto eC
eD:
	po = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < po {
		goto b2
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = pp
	if pp != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b2:
	pq = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[237])))
	Fd = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[259])))
	Fe = m.G8
	bp = Fn5130(m, Fe, Fd, Fc, p)
	a = m.M
	if bp == 0 {
		i = 1016
		j = 0
		k = p
		goto c
	}
	Ff = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	pr = 0
	ps = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[234])))
	Fh = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[259])))
	Fi = m.Env.PyDict_SetItem(m, Fg, Fh, bp)
	a = m.M
	if !(pr <= Fi) {
		u = 1016
		v = pr
		w = 0
		x = bp
		y = p
		goto f
	}
	pt = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < pt {
		goto b3
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = pu
	if pu != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
b3:
	pv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < pv {
		goto b4
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = pw
	if pw != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
b4:
	f1 = 0
	f2 = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[237])))
	px = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[407])))
	Fk = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[282])))
	l = Fn5127(m, f1, Fj, px, px, Fk, f1)
	a = m.M
	if l == 0 {
		c = 1054
		goto a
	}
	dG = m.G1
	py = 0
	Fl = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[408])))
	Fm = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[282])))
	Fn = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[234])))
	Fo = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[409])))
	aD = Fn5118(m, dG+711632, py, Fl, py, Fm, Fn, Fo)
	a = m.M
	if aD == 0 {
		i = 1055
		j = f1
		k = l
		goto c
	}
	Fp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	Fq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fr = m.G9
	Fs = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[397])))
	if Fq != Fr {
		goto eE
	}
	Ft = m.Env.PyDict_SetItem(m, l, pz, aD)
	a = m.M
	pA = Ft
eF:
	pB = 0
	if pB <= pA {
		goto eG
	}
	u = 1055
	v = pB
	w = 0
	x = aD
	y = l
	goto f
eE:
	Fu = m.Env.PyObject_SetItem(m, l, pz, aD)
	a = m.M
	pA = Fu
	goto eF
eG:
	pC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < pC {
		goto b5
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = pD
	if pD != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b5:
	f3 = 0
	dH = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[410])))
	Fw = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[282])))
	Fx = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[234])))
	Fy = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[411])))
	aE = Fn5118(m, dH+711648, f3, Fv, f3, Fw, Fx, Fy)
	a = m.M
	if aE == 0 {
		i = 1077
		j = f3
		k = l
		goto c
	}
	Fz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	FA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	FB = m.G9
	FC = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[335])))
	if FA != FB {
		goto eH
	}
	FD = m.Env.PyDict_SetItem(m, l, pE, aE)
	a = m.M
	pF = FD
eI:
	pG = 0
	if pG <= pF {
		goto eJ
	}
	u = 1077
	v = pG
	w = 0
	x = aE
	y = l
	goto f
eH:
	FE = m.Env.PyObject_SetItem(m, l, pE, aE)
	a = m.M
	pF = FE
	goto eI
eJ:
	pH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < pH {
		goto b6
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = pI
	if pI != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
b6:
	f4 = 0
	dI = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[412])))
	FG = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[282])))
	FH = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[234])))
	FI = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[413])))
	aF = Fn5118(m, dI+711664, f4, FF, f4, FG, FH, FI)
	a = m.M
	if aF == 0 {
		i = 1090
		j = f4
		k = l
		goto c
	}
	FJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	FK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	FL = m.G9
	FM = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(FM)+uint32(_consts[349])))
	if FK != FL {
		goto eK
	}
	FN = m.Env.PyDict_SetItem(m, l, pJ, aF)
	a = m.M
	pK = FN
eL:
	pL = 0
	if pL <= pK {
		goto eM
	}
	u = 1090
	v = pL
	w = 0
	x = aF
	y = l
	goto f
eK:
	FO = m.Env.PyObject_SetItem(m, l, pJ, aF)
	a = m.M
	pK = FO
	goto eL
eM:
	pM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < pM {
		goto b7
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = pN
	if pN != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
b7:
	f5 = 0
	dJ = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[414])))
	FQ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[282])))
	FR = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[234])))
	FS = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[415])))
	aG = Fn5118(m, dJ+711680, f5, FP, f5, FQ, FR, FS)
	a = m.M
	if aG == 0 {
		i = 1114
		j = f5
		k = l
		goto c
	}
	FT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	FU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	FV = m.G9
	FW = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[416])))
	if FU != FV {
		goto eN
	}
	FX = m.Env.PyDict_SetItem(m, l, pO, aG)
	a = m.M
	pP = FX
eO:
	pQ = 0
	if pQ <= pP {
		goto eP
	}
	u = 1114
	v = pQ
	w = 0
	x = aG
	y = l
	goto f
eN:
	FY = m.Env.PyObject_SetItem(m, l, pO, aG)
	a = m.M
	pP = FY
	goto eO
eP:
	pR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < pR {
		goto b8
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = pS
	if pS != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
b8:
	pT = 1122
	eC = 0
	dK = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[417])))
	F0 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[282])))
	F1 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[234])))
	F2 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[418])))
	cu = Fn5118(m, dK+711696, eC, FZ, eC, F0, F1, F2)
	a = m.M
	if cu == eC {
		i = pT
		j = eC
		k = l
		goto c
	}
	F3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	pU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pU
	F4 = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[367])))
	bq = Fn5122(m, F5, b+68, -2147483647)
	a = m.M
	pV = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < pV {
		goto b9
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = pW
	if pW != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
b9:
	if bq == 0 {
		i = pT
		j = pU
		k = l
		goto c
	}
	F6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F7 = m.G9
	F8 = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[419])))
	if F6 != F7 {
		goto eQ
	}
	F9 = m.Env.PyDict_SetItem(m, l, pX, bq)
	a = m.M
	pY = F9
eR:
	pZ = 0
	if pZ <= pY {
		goto eS
	}
	u = 1122
	v = pZ
	w = 0
	x = bq
	y = l
	goto f
eQ:
	Ga = m.Env.PyObject_SetItem(m, l, pX, bq)
	a = m.M
	pY = Ga
	goto eR
eS:
	p0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < p0 {
		goto ca
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = p1
	if p1 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ca:
	p2 = 1126
	eD = 0
	dL = m.G1
	Gb = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[420])))
	Gc = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[282])))
	Gd = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[234])))
	Ge = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[421])))
	cv = Fn5118(m, dL+711712, eD, Gb, eD, Gc, Gd, Ge)
	a = m.M
	if cv == eD {
		i = p2
		j = eD
		k = l
		goto c
	}
	Gf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
	p3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p3
	Gg = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[367])))
	br = Fn5122(m, Gh, b+68, -2147483647)
	a = m.M
	p4 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < p4 {
		goto cb
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = p5
	if p5 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
cb:
	if br == 0 {
		i = p2
		j = p3
		k = l
		goto c
	}
	Gi = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Gj = m.G9
	Gk = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[400])))
	if Gi != Gj {
		goto eT
	}
	Gl = m.Env.PyDict_SetItem(m, l, p6, br)
	a = m.M
	p7 = Gl
eU:
	p8 = 0
	if p8 <= p7 {
		goto eV
	}
	u = 1126
	v = p8
	w = 0
	x = br
	y = l
	goto f
eT:
	Gm = m.Env.PyObject_SetItem(m, l, p6, br)
	a = m.M
	p7 = Gm
	goto eU
eV:
	p9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < p9 {
		goto cc
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = qa
	if qa != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cc:
	qb = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[237])))
	Go = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[407])))
	Gp = m.G8
	bs = Fn5130(m, Gp, Go, Gn, l)
	a = m.M
	if bs == 0 {
		i = 1054
		j = 0
		k = l
		goto c
	}
	Gq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	qc = 0
	qd = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[234])))
	Gs = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[407])))
	Gt = m.Env.PyDict_SetItem(m, Gr, Gs, bs)
	a = m.M
	if !(qc <= Gt) {
		u = 1054
		v = qc
		w = 0
		x = bs
		y = l
		goto f
	}
	qe = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < qe {
		goto cd
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = qf
	if qf != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cd:
	qg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < qg {
		goto ce
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = qh
	if qh != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ce:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	Gu = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[378])))
	cw = Fn5122(m, Gv, b+68, -2147483648)
	a = m.M
	if cw == 0 {
		c = 1135
		goto a
	}
	qi = 0
	qj = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[234])))
	Gx = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[422])))
	Gy = m.Env.PyDict_SetItem(m, Gw, Gx, cw)
	a = m.M
	if !(qi <= Gy) {
		i = 1135
		j = qi
		k = cw
		goto c
	}
	qk = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < qk {
		goto cf
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = ql
	if ql != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cf:
	f6 = 0
	f7 = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[237])))
	qm = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[260])))
	GA = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[282])))
	q = Fn5127(m, f6, Gz, qm, qm, GA, f6)
	a = m.M
	if q == 0 {
		c = 1137
		goto a
	}
	dM = m.G1
	qn = 0
	GB = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[423])))
	GC = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[282])))
	GD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[234])))
	GE = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[424])))
	aH = Fn5118(m, dM+711728, qn, GB, qn, GC, GD, GE)
	a = m.M
	if aH == 0 {
		i = 1138
		j = f6
		k = q
		goto c
	}
	GF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	GG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	GH = m.G9
	GI = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[397])))
	if GG != GH {
		goto eW
	}
	GJ = m.Env.PyDict_SetItem(m, q, qo, aH)
	a = m.M
	qp = GJ
eX:
	qq = 0
	if qq <= qp {
		goto eY
	}
	u = 1138
	v = qq
	w = 0
	x = aH
	y = q
	goto f
eW:
	GK = m.Env.PyObject_SetItem(m, q, qo, aH)
	a = m.M
	qp = GK
	goto eX
eY:
	qr = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < qr {
		goto cg
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = qs
	if qs != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cg:
	f8 = 0
	dN = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[425])))
	GM = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[282])))
	GN = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[234])))
	GO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[426])))
	aI = Fn5118(m, dN+711744, f8, GL, f8, GM, GN, GO)
	a = m.M
	if aI == 0 {
		i = 1144
		j = f8
		k = q
		goto c
	}
	GP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	GQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	GR = m.G9
	GS = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[427])))
	if GQ != GR {
		goto eZ
	}
	GT = m.Env.PyDict_SetItem(m, q, qt, aI)
	a = m.M
	qu = GT
e0:
	qv = 0
	if qv <= qu {
		goto e1
	}
	u = 1144
	v = qv
	w = 0
	x = aI
	y = q
	goto f
eZ:
	GU = m.Env.PyObject_SetItem(m, q, qt, aI)
	a = m.M
	qu = GU
	goto e0
e1:
	qw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < qw {
		goto ch
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = qx
	if qx != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ch:
	f9 = 0
	dO = m.G1
	GV = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[428])))
	GW = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[282])))
	GX = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[234])))
	GY = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[429])))
	ae = Fn5118(m, dO+711760, f9, GV, f9, GW, GX, GY)
	a = m.M
	if ae == 0 {
		i = 1153
		j = f9
		k = q
		goto c
	}
	GZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	G4 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = ga
	qy = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < qy {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = qy + 1
e2:
	Ha = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Hb = m.G9
	Hc = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[353])))
	if Ha != Hb {
		goto e3
	}
	Hd = m.Env.PyDict_SetItem(m, q, qz, ae)
	a = m.M
	qA = Hd
e4:
	qB = 0
	if qB <= qA {
		goto e5
	}
	u = 1153
	v = qB
	w = 0
	x = ae
	y = q
	goto f
e3:
	He = m.Env.PyObject_SetItem(m, q, qz, ae)
	a = m.M
	qA = He
	goto e4
e5:
	qC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < qC {
		goto ci
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = qD
	if qD != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ci:
	Hf = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(Hf)+uint32(_consts[276])))
	cx = Fn5119(m, Hg)
	a = m.M
	if cx == 0 {
		i = 1180
		j = 0
		k = q
		goto c
	}
	bt = Fn5128(m, cx)
	a = m.M
	if bt == 0 {
		qE = 0
		u = 1180
		v = qE
		w = qE
		x = cx
		y = q
		goto f
	}
	qF = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < qF {
		goto cj
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = qG
	if qG != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cj:
	Hh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Hi = m.G9
	Hj = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[359])))
	if Hh != Hi {
		goto e6
	}
	Hk = m.Env.PyDict_SetItem(m, q, qH, bt)
	a = m.M
	qI = Hk
e7:
	qJ = 0
	if qJ <= qI {
		goto e8
	}
	dS = 1180
	dT = bt
	dU = 0
	dV = qJ
	dW = q
	goto F
e6:
	Hl = m.Env.PyObject_SetItem(m, q, qH, bt)
	a = m.M
	qI = Hl
	goto e7
e8:
	qK = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < qK {
		goto ck
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = qL
	if qL != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ck:
	qM = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[237])))
	Hn = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[260])))
	Ho = m.G8
	bu = Fn5130(m, Ho, Hn, Hm, q)
	a = m.M
	if bu == 0 {
		i = 1137
		j = 0
		k = q
		goto c
	}
	Hp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	qN = 0
	qO = m.G1
	Hq = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[234])))
	Hr = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[260])))
	Hs = m.Env.PyDict_SetItem(m, Hq, Hr, bu)
	a = m.M
	if !(qN <= Hs) {
		dS = 1137
		dT = bu
		dU = 0
		dV = qN
		dW = q
		goto F
	}
	qP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < qP {
		goto cl
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = qQ
	if qQ != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cl:
	qR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < qR {
		goto cm
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = qS
	if qS != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cm:
	gb = 0
	dP = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[430])))
	Hu = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[282])))
	Hv = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[234])))
	Hw = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[431])))
	bv = Fn5118(m, dP+711776, gb, Ht, gb, Hu, Hv, Hw)
	a = m.M
	if bv == 0 {
		c = 1182
		goto a
	}
	Hx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	qT = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[234])))
	Hz = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[430])))
	HA = m.Env.PyDict_SetItem(m, Hy, Hz, bv)
	a = m.M
	if !(0 <= HA) {
		i = 1182
		j = gb
		k = bv
		goto c
	}
	qU = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < qU {
		goto cn
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = qV
	if qV != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cn:
	HB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[430])))
	cy = Fn5119(m, HC)
	a = m.M
	if cy == 0 {
		goto aW
	}
	HD = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[255])))
	dQ = Fn5119(m, HE)
	a = m.M
	if dQ == 0 {
		gc = 0
		u = 1198
		v = gc
		w = gc
		x = cy
		y = gc
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dQ
	cz = Fn5122(m, cy, b+68, -2147483647)
	a = m.M
	qW = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < qW {
		goto co
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = qX
	if qX != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
co:
	qY = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < qY {
		goto cp
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = qZ
	if qZ != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cp:
	if cz == 0 {
		goto aW
	}
	q0 = 0
	q1 = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[234])))
	HG = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[255])))
	HH = m.Env.PyDict_SetItem(m, HF, HG, cz)
	a = m.M
	if !(q0 <= HH) {
		i = 1198
		j = q0
		k = cz
		goto c
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < q2 {
		goto cq
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = q3
	if q3 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cq:
	q4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[430])))
	gd = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[233])))
	HI = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	q6 = *(*int32)(unsafe.Add(a, uint32(HI)+76))
	if q6 == 0 {
		goto e9
	}
	HJ = m.T0[q6].(func(*base.Module, int32, int32, int32) int32)(m, gd, q5, 0)
	a = m.M
	q7 = HJ
fa:
	ge = 0
	if ge <= q7 {
		goto fb
	}
	c = 1199
	goto a
e9:
	HK = m.Env.PyObject_SetAttr(m, gd, q5, int32(0))
	a = m.M
	q7 = HK
	goto fa
fb:
	cA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5123(m, cA, b+52, b+56, b+60)
	a = m.M
	q8 = m.G1
	HL = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = HL
	HM = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[317])))
	cB = Fn5116(m, HM, b+64, 1)
	a = m.M
	if cB == 0 {
		gf = ge
		goto cr
	}
	HN = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[255])))
	cC = Fn5117(m, cB, q9)
	a = m.M
	if cC == 0 {
		gf = ge
		goto cr
	}
	HO = m.G1
	HP = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[234])))
	HQ = m.Env.PyDict_SetItem(m, HP, q9, cC)
	a = m.M
	if 0 <= HQ {
		goto fc
	}
	gf = cC
cr:
	Fn5093(m, gf)
	a = m.M
	Fn5093(m, cB)
	a = m.M
	HR = m.G3
	HS = *(*int32)(unsafe.Add(a, uint32(HR)))
	HT = Fn5124(m, cA, HS)
	a = m.M
	if HT == 0 {
		goto dq
	}
	eE = *(*int32)(unsafe.Add(a, uint32(cA)+88))
	ra = 0
	*(*int32)(unsafe.Add(a, uint32(cA)+88)) = ra
	if eE == ra {
		goto w
	}
	rb = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < rb {
		goto w
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = rc
	if rc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
w:
	HU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	HW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5125(m, cA, HU, HV, HW)
	a = m.M
fd:
	cD = m.Env.PyDict_New(m)
	a = m.M
	if cD == 0 {
		goto e
	}
	rh = 0
	ri = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[234])))
	H1 = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[432])))
	H2 = m.Env.PyDict_SetItem(m, H0, H1, cD)
	a = m.M
	if rh <= H2 {
		goto fe
	}
	i = 1
	j = rh
	k = cD
	goto c
fc:
	rd = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < rd {
		goto cs
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = re
	if re != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cs:
	rf = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < rf {
		goto ct
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = rg
	if rg != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
ct:
	HX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5093(m, HX)
	a = m.M
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gg
	HY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5093(m, HY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gg
	HZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5093(m, HZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gg
	goto fd
fe:
	rj = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < rj {
		goto l
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = rk
	if rk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	goto l
cx:
	Ij = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ij != 0 {
		goto l
	}
	Ik = m.G1
	Il = m.G3
	Im = *(*int32)(unsafe.Add(a, uint32(Il)))
	m.Env.PyErr_SetString(m, Im, Ik+18677)
	a = m.M
	goto l
cz:
	rT = 0
	goto cA
}
func Fn9797(m *base.Module, l0 int32) int32 {
	a := m.M
	var ht, e, hu, c0, hv, hw, hx, c1, c2, bv, cb, c3, c4, c5, c6, c7 int32
	var c8, cc, hy, hz, hA, hB, cd, c9, ce, da, hC, db, cf, hD, dc, hE int32
	var dd, de, df, dg, dh, di, dj, cg, z, aP, dk, dl, ch, hF, hG, aC int32
	var bw, ak, hH, hI, dm, dn, hJ, do, dp, ci, aQ, hK, hL, cj, bx, ck int32
	var cl, by, bz, cm, cn, bA, co, hM, dq, dr, bB, hN, bC, ds, dt, hO int32
	var du, dv, cp, bD, dw, hP, dx, dy, cq, cr, dz, dA, dB, dC, dD, cs int32
	var hQ, hR, hS, dE, hT, hU, dF, aR, dG, dH, dI, dJ, hV, hW, dK, hX int32
	var hY, hZ, h0, ct, h1, h2, h3, h4, cu, h5, h6, dL, h7, h8, h9, ia int32
	var dM, ib, dN, ic, aD, id, cv, ie, ig, ih, N, dO, dP, bE, dQ, aE int32
	var dR, ii, ij, ik, dS, dT, aF, dU, il, im, in, dV, dW, dX, dY, dZ int32
	var io, ip, al, d0, iq, d1, aG, d2, ir, is, it, d3, d4, d5, d6, iu int32
	var iv, iw, aH, aI, d7, d8, v, bF, d9, ea, eb, bG, c, aJ, ec, ed int32
	var d, aK, ee, ef, eg, ix, b, bH, eh, iy, iz, ei, ej, A, ek, el int32
	var bI, em, iA, iB, iC, en, eo, iD, iE, iF, cw, ep, iG, iH, iI, aS int32
	var iJ, iK, iL, iM, Q, iN, aT, iO, iP, iQ, eq, iR, iS, er, es, et int32
	var eu, bJ, E, ev, ew, iT, iU, iV, cx, ex, iW, iX, iY, aU, iZ, i0 int32
	var i1, i2, R, i3, aV, i4, i5, i6, ey, i7, i8, ez, eA, eB, eC, B int32
	var eD, eE, bK, eF, i9, ja, jb, eG, eH, jc, jd, je, cy, eI, jf, jg int32
	var jh, aW, ji, jj, jk, jl, O, jm, jn, cz, eJ, aX, jo, jp, jq, eK int32
	var jr, js, eL, eM, eN, eO, aY, C, eP, eQ, jt, ju, jv, eR, eS, jw int32
	var jx, jy, cA, eT, jz, jA, jB, aZ, jC, jD, jE, jF, S, jG, a0, jH int32
	var jI, jJ, eU, jK, jL, eV, eW, eX, eY, T, eZ, cB, e0, e1, jM, jN int32
	var jO, a1, jP, jQ, jR, jS, U, jT, a2, jU, jV, jW, e2, jX, jY, e3 int32
	var e4, e5, e6, cC, V, cD, e7, jZ, j0, j1, a3, j2, j3, j4, j5, W int32
	var j6, a4, j7, j8, j9, e8, ka, kb, e9, fa, fb, fc, D, fd, fe, bL int32
	var ff, kc, kd, ke, fg, fh, kf, kg, kh, cE, fi, ki, kj, kk, a5, kl int32
	var km, kn, ko, X, kp, a6, kq, kr, ks, fj, kt, ku, fk, fl, fm, fn int32
	var bM, F, fo, fp, kv, kw, kx, cF, fq, ky, kz, kA, a7, kB, kC, kD int32
	var kE, Y, kF, a8, kG, kH, kI, fr, kJ, kK, fs, ft, fu, fv, kL, kM int32
	var am, fw, kN, fx, fy, kO, kP, kQ, fz, fA, fB, fC, fD, fE, fF, fG int32
	var kR, kS, aL, w, a9, fH, fI, fJ, cG, x, cH, fK, fL, fM, y, fN int32
	var cI, fO, kT, kU, u, fP, kV, kW, fQ, fR, cJ, an, kX, kY, Z, G int32
	var fS, fT, kZ, k0, k1, cK, fU, k2, k3, k4, ba, k5, k6, k7, k8, ao int32
	var k9, bb, ap, fV, fW, fX, fY, la, lb, lc, fZ, ld, le, f0, f1, f2 int32
	var f3, f4, bc, lf, lg, aq, f5, aj, f6, f7, lh, li, lj, bd, lk, ll int32
	var lm, ln, ar, lo, be, as, f8, f9, ga, gb, lp, lq, lr, gc, ls, lt int32
	var gd, ge, gf, gg, cL, at, lu, lv, aa, H, gh, gi, lw, lx, ly, cM int32
	var gj, lz, lA, lB, bf, lC, lD, lE, lF, au, lG, bg, av, gk, gl, gm int32
	var gn, lH, lI, lJ, gp, lK, lL, gq, gr, gs, gt, gu, lM, lN, aw, lO int32
	var gv, gw, lP, lQ, lR, gx, gy, gz, gA, gB, gC, gD, gE, lS, lT, aM int32
	var gF, gG, lU, lV, lW, gH, gI, aN, gJ, gK, lX, lY, lZ, gL, gM, gN int32
	var gO, gP, cN, gQ, gR, gS, gT, bN, cO, gU, gV, gW, I, J, K, L int32
	var gX, bO, gY, h, i, j, k, l, n, gZ, o, p, q, r, s, t int32
	var cP, cQ, cR, cS, cT, bh, cU, cV, g0, g1, g2, aO, ab, ac, ad, P int32
	var ae, af, ag, ah, ai, g3, g4, bP, bQ, bR, bS, bT, bU, bV, bW, g5 int32
	var g6, bi, bj, bk, bl, bm, bn, bo, bX, bY, bZ, b0, b1, b2, b3, g7 int32
	var g8, bp, bq, br, bs, bt, bu, b4, b5, b6, b7, b8, b9, g9, ha, ax int32
	var ay, az, aA, aB, hb, hc, hd, he, hf, hg, hh, hi, hj, l1, l2, l3 int32
	var cW, cX, hk, hl, hm, hn, f, g, l4, ho, l5, l6, cY, hp, ca, l7 int32
	var hq, hr, l8, l9, ma, mb, mc, md, hs, cZ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = hC, iN, i3, jm, jG, jT, j6, kp, kF, kN, k9, lo, lG, lO
	ht = m.G0
	e = ht - 256
	m.G0 = e
	hu = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[433])))
	if c0 == 0 {
		goto aD
	}
	if c0 != l0 {
		goto aE
	}
	cZ = 0
D:
	m.G0 = e + 256
	return cZ
aD:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c1 + 1
aF:
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[433]))) = l0
	bv = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[434]))) = bv
	cb = 0
	if bv != 0 {
		goto aG
	}
	f = cb
	g = 1
a:
	l4 = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[433])))
	if ho == 0 {
		goto aH
	}
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[434])))
	if f^1|base.B2i32(l6 == 0) != 0 {
		ca = ho
		goto aI
	}
	cY = m.G1
	Fn9813(m, cY+6485, g, cY+1071)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[433])))
	if hp == 0 {
		goto e
	}
	ca = hp
aI:
	l7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[433]))) = 0
	hq = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hq {
		goto e
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hr
	if hr != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
e:
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[433])))
	if md != 0 {
		goto aJ
	}
	hs = -1
aK:
	cZ = hs
	goto D
aE:
	hv = m.G1
	hw = m.G6
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	m.Env.PyErr_SetString(m, hx, hv+87511)
	a = m.M
	cZ = -1
	goto D
aG:
	c3 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < c3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = c3 + 1
aL:
	c4 = m.G1
	c5 = m.Env.PyImport_AddModuleRef(m, c4+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[435]))) = c5
	if c5 == 0 {
		f = cb
		g = 1
		goto a
	}
	c6 = m.G1
	c7 = m.Env.PyImport_AddModuleRef(m, c6+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[436]))) = c7
	if c7 == 0 {
		f = cb
		g = 1
		goto a
	}
	c8 = 0
	cc = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[433])))
	hz = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[435])))
	hA = m.Env.PyObject_SetAttrString(m, hy, cc+76223, hz)
	a = m.M
	if !(c8 <= hA) {
		f = c8
		g = 1
		goto a
	}
	hB = m.G7
	cd = *(*int32)(unsafe.Add(a, uint32(hB)))
	if cd&-65536 == 51314688 {
		goto aM
	}
	c9 = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(cd) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(cd)>>(uint(c9)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ce + 6490
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ce + 49329
	da = e + 48
	hC = m.Env.PyOS_snprintf(m, da, int32(200), ce+66380, e+c9)
	a = m.M
	db = 1
	cf = 0
	hD = m.Env.PyErr_WarnEx(m, cf, da, db)
	a = m.M
	if hD < cf {
		f = cf
		g = db
		goto a
	}
aM:
	dc = 0
	hE = m.G1
	dd = m.Env.PyTuple_New(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[437]))) = dd
	if dd == 0 {
		f = dc
		g = 1
		goto a
	}
	de = 0
	df = m.G1
	dg = m.Env.PyBytes_FromStringAndSize(m, df+95378, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[438]))) = dg
	if dg == 0 {
		f = de
		g = 1
		goto a
	}
	dh = 0
	di = m.G1
	dj = m.Env.PyUnicode_FromStringAndSize(m, di+95378, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[439]))) = dj
	if dj == 0 {
		f = dh
		g = 1
		goto a
	}
	cg = 0
	z = m.Env.PyBytes_FromStringAndSize(m, cg, int32(1074))
	a = m.M
	if z == cg {
		f = cg
		g = 1
		goto a
	}
	aP = z + 16
	dk = 0
	dl = dk
	ch = dk
aN:
	hF = m.G1
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(hF+539424+ch))))
	aC = dl
	bw = hG | 65280
	ak = ch + 1
aO:
	if bw&1 == 0 {
		goto aP
	}
	hH = m.G1
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH+539424+ak))))
	*(*uint8)(unsafe.Add(a, uint32(aP+aC))) = uint8(hI)
	dm = 1
	by = aC + dm
	bz = ak + dm
aQ:
	if 1074 <= uint32(by) {
		goto aR
	}
	if bw&512 == 0 {
		dl = by
		ch = bz
		goto aN
	}
	aC = by
	bw = int32(uint32(bw) >> 1)
	ak = bz
	goto aO
aR:
	if bz != 760 {
		goto aS
	}
	cm = 0
	cn = cm
	bA = cm
	co = cm
aT:
	hM = m.G1
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(hM+539104+bA))))
	dr = 0
	bB = m.Env.PyUnicode_DecodeUTF8(m, aP+cn, dq, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bB
	if bB == dr {
		bC = bB
		goto E
	}
	if uint32(co) < 6 {
		bC = bB
		goto E
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bC = hN
E:
	if bC != 0 {
		goto aU
	}
	ds = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ds {
		goto m
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dt
	if dt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	f = 0
	g = 1
	goto a
aP:
	dn = ak + 2
	hJ = m.G1
	do = hJ + 539424 + ak
	dp = int32(*(*int8)(unsafe.Add(a, uint32(do))))
	ci = dp & 255
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(do+1))))
	if dp <= -1 {
		goto aV
	}
	cj = dn
	bx = aQ
	ck = ci
F:
	cl = bx + 3
	if cl == 0 {
		goto aW
	}
	base.MemoryCopy(m, aP+aC, aP+(aC-(ck+bx))+-3, cl)
aW:
	by = cl + aC
	bz = cj
	goto aQ
aV:
	if !(base.I32_extend8_s(aQ) < 0) {
		cj = dn
		bx = aQ & 31
		ck = aQ<<2&384 + ci
		goto F
	}
	hK = m.G1
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(hK+539424+ak+2))))
	cj = ak + 3
	bx = hL
	ck = aQ<<7&16256 + ci
	goto F
G:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	f = hm
	g = hn
	goto a
aS:
	l1 = m.G1
	l2 = m.G6
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.Env.PyErr_SetString(m, l3, l1+64509)
	a = m.M
	cW = 0
	cX = 1
	hk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hk {
		f = cW
		g = cX
		goto a
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hl
	if hl != 0 {
		f = cW
		g = cX
		goto a
	}
	hm = cW
	hn = cX
	goto G
aX:
	cp = du
	bD = -44
aY:
	dw = m.G1
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(dw+539376+bD+44))))
	dx = hP & 31
	dy = m.Env.PyBytes_FromStringAndSize(m, aP+cp, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dw+920772+bD+448))) = dy
	if dy != 0 {
		goto aZ
	}
	cq = 0
	cr = 1
	dz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dz {
		f = cq
		g = cr
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dA
	if dA == 0 {
		hm = cq
		hn = cr
		goto G
	}
	f = cq
	g = cr
	goto a
aU:
	hO = m.G1
	*(*int32)(unsafe.Add(a, uint32(hO+920772+bA+132))) = bC
	du = cn + dq
	dv = co + 1
	if dv != 68 {
		cn = du
		bA = bA + 4
		co = dv
		goto aT
	}
	goto aX
a0:
	dC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dC {
		goto H
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dD
	if dD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	cs = 132
a1:
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ+920772+cs)))
	hS = m.Env.PyObject_Hash(m, hR)
	a = m.M
	if hS == -1 {
		goto m
	}
	dE = cs + 4
	if dE != 448 {
		cs = dE
		goto a1
	}
	hT = m.Env.PyErr_Occurred(m)
	a = m.M
	if hT != 0 {
		goto f
	}
	hU = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = hU
	dF = 1
	aR = m.Env.PyTuple_Pack(m, dF, e)
	a = m.M
	if aR == 0 {
		goto a2
	}
	dG = m.G1
	dH = Fn9798(m, 0, dG+782080, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[440]))) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dI {
		dK = dH
		goto a3
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dJ
	if dJ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a4:
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[440])))
	dK = hW
a3:
	if dK != 0 {
		goto I
	}
a2:
	hX = m.Env.PyErr_Occurred(m)
	a = m.M
	if hX == 0 {
		goto I
	}
	f = 1
	g = dF
	goto a
aZ:
	dB = bD + 4
	if dB != 0 {
		cp = cp + dx
		bD = dB
		goto aY
	}
	goto a0
f:
	hj = 1
	f = hj
	g = hj
	goto a
I:
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY != 0 {
		goto f
	}
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[441])))
	if h0 == 0 {
		goto a5
	}
	ct = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[433])))
	h2 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[442])))
	h3 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[443])))
	h4 = m.Env.PyObject_SetAttr(m, h1, h2, h3)
	a = m.M
	if h4 < 0 {
		goto f
	}
a5:
	cu = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cu == 0 {
		goto f
	}
	h5 = m.G1
	h6 = m.Env.PyDict_GetItemString(m, cu, h5+6490)
	a = m.M
	if h6 != 0 {
		goto a6
	}
	dL = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[433])))
	h8 = m.Env.PyDict_SetItemString(m, cu, dL+6490, h7)
	a = m.M
	if h8 < 0 {
		goto f
	}
a6:
	h9 = Fn9799(m)
	a = m.M
	if h9 < 0 {
		goto f
	}
	ia = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ia
	dM = 1
	ib = m.G1
	dN = m.Env.PyTuple_FromArray(m, e+48, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[444]))) = dN
	if dN == 0 {
		f = 1
		g = dM
		goto a
	}
	ic = Fn9800(m)
	a = m.M
	if ic < 0 {
		goto f
	}
	aD = 1
	id = Fn9801(m)
	a = m.M
	if !(0 <= id) {
		f = aD
		g = 1
		goto a
	}
	cv = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[447])))
	N = Fn9802(m, ih, e+48, 2)
	a = m.M
	if N == 0 {
		f = aD
		g = 6
		goto a
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[446])))
	bE = 6
	dQ = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[445])))
	aE = Fn9803(m, N, dQ)
	a = m.M
	if aE == 0 {
		cU = bE
		cV = N
		goto n
	}
	dR = 0
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[434])))
	ik = m.Env.PyDict_SetItem(m, ij, dQ, aE)
	a = m.M
	if ik < dR {
		cQ = bE
		cR = aE
		cS = N
		cT = dR
		goto o
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dS {
		goto J
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dT
	if dT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
J:
	aF = Fn9803(m, N, dP)
	a = m.M
	if aF == 0 {
		cU = bE
		cV = N
		goto n
	}
	dU = 0
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[434])))
	in = m.Env.PyDict_SetItem(m, im, dP, aF)
	a = m.M
	if in < dU {
		cQ = bE
		cR = aF
		cS = N
		cT = dU
		goto o
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dV {
		goto K
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dW
	if dW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
K:
	dX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dX {
		goto L
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dY
	if dY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	dZ = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[449])))
	al = Fn9802(m, ip, e+48, 1)
	a = m.M
	if al != 0 {
		goto a7
	}
	f = 1
	g = 7
	goto a
h:
	if aA == 0 {
		goto p
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hb {
		goto p
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hc
	if hc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
p:
	if ay == 0 {
		goto q
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hd {
		goto q
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = he
	if he != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
q:
	if aB == 0 {
		goto r
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hf {
		goto r
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hg
	if hg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
r:
	if az == 0 {
		f = aD
		g = ax
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hh {
		f = aD
		g = ax
		goto a
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hi
	if hi != 0 {
		f = aD
		g = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	f = aD
	g = ax
	goto a
M:
	g9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < g9 {
		ax = b4
		ay = b5
		az = b7
		aA = b8
		aB = b9
		goto h
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = ha
	if ha != 0 {
		ax = b4
		ay = b5
		az = b7
		aA = b8
		aB = b9
		goto h
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	ax = b4
	ay = b5
	az = b7
	aA = b8
	aB = b9
	goto h
i:
	if br == 0 {
		ax = bp
		ay = bq
		az = bs
		aA = bt
		aB = bu
		goto h
	}
	b4 = bp
	b5 = bq
	b6 = br
	b7 = bs
	b8 = bt
	b9 = bu
	goto M
N:
	g7 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < g7 {
		bp = bX
		bq = bY
		br = bZ
		bs = b0
		bt = b2
		bu = b3
		goto i
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = g8
	if g8 != 0 {
		bp = bX
		bq = bY
		br = bZ
		bs = b0
		bt = b2
		bu = b3
		goto i
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	bp = bX
	bq = bY
	br = bZ
	bs = b0
	bt = b2
	bu = b3
	goto i
j:
	if bm == 0 {
		bp = bi
		bq = bj
		br = bk
		bs = bl
		bt = bn
		bu = bo
		goto i
	}
	bX = bi
	bY = bj
	bZ = bk
	b0 = bl
	b1 = bm
	b2 = bn
	b3 = bo
	goto N
O:
	g5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < g5 {
		bi = bP
		bj = bR
		bk = bS
		bl = bT
		bm = bU
		bn = bV
		bo = bW
		goto j
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = g6
	if g6 != 0 {
		bi = bP
		bj = bR
		bk = bS
		bl = bT
		bm = bU
		bn = bV
		bo = bW
		goto j
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	bi = bP
	bj = bR
	bk = bS
	bl = bT
	bm = bU
	bn = bV
	bo = bW
	goto j
g:
	g3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g3 {
		goto P
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g4
	if g4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	if ac == 0 {
		bi = ab
		bj = ad
		bk = ae
		bl = af
		bm = ag
		bn = ah
		bo = ai
		goto j
	}
	bP = ab
	bQ = ac
	bR = ad
	bS = ae
	bT = af
	bU = ag
	bV = ah
	bW = ai
	goto O
Q:
	aO = 0
	ab = g0
	ac = aO
	ad = aO
	P = g1
	ae = aO
	af = g2
	ag = aO
	ah = aO
	ai = aO
	goto g
n:
	g0 = cU
	g1 = cV
	g2 = 0
	goto Q
o:
	bh = 0
	ab = cQ
	ac = cR
	ad = bh
	P = cS
	ae = bh
	af = cT
	ag = bh
	ah = bh
	ai = bh
	goto g
a7:
	d0 = 7
	iq = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[448])))
	aG = Fn9803(m, al, d1)
	a = m.M
	if aG == 0 {
		cU = d0
		cV = al
		goto n
	}
	d2 = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[434])))
	it = m.Env.PyDict_SetItem(m, is, d1, aG)
	a = m.M
	if it < d2 {
		cQ = d0
		cR = aG
		cS = al
		cT = d2
		goto o
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d3 {
		goto R
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d4
	if d4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
R:
	d5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d5 {
		goto S
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d6
	if d6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
S:
	iu = m.G20
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = iu
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = iw
	aH = m.Env.PyTuple_FromArray(m, e+48, int32(2))
	a = m.M
	if aH == 0 {
		f = 1
		g = 10
		goto a
	}
	aI = Fn9804(m, aH)
	a = m.M
	if aI == 0 {
		g0 = 10
		g1 = aH
		g2 = 0
		goto Q
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d7 {
		goto T
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d8
	if d8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aI
	v = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if v != 0 {
		goto a8
	}
	bF = 0
	h = 10
	i = aI
	j = bF
	k = bF
	l = bF
	n = bF
b:
	gZ = 0
	bP = h
	bQ = i
	bR = j
	bS = k
	bT = gZ
	bU = l
	bV = n
	bW = gZ
	goto O
c:
	cP = 0
	ab = o
	ac = p
	ad = cP
	P = q
	ae = r
	af = s
	ag = t
	ah = cP
	ai = cP
	goto g
a8:
	d9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d9 {
		goto U
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ea
	if ea != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
U:
	eb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eb {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eb + 1
a9:
	bG = 10
	c = Fn9805(m, v)
	a = m.M
	if c == 0 {
		aJ = 0
		ab = bG
		ac = v
		ad = aJ
		P = v
		ae = aJ
		af = aJ
		ag = aJ
		ah = aJ
		ai = aJ
		goto g
	}
	ec = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ec {
		goto V
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ed
	if ed != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	d = Fn9806(m, c)
	a = m.M
	if d == 0 {
		aK = 0
		ab = bG
		ac = aK
		ad = aK
		P = v
		ae = aK
		af = aK
		ag = c
		ah = aK
		ai = aK
		goto g
	}
	ee = 0
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[451])))
	ix = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[452])))
	b = Fn9807(m, d, c, eg, eg, ix, ee)
	a = m.M
	if b == 0 {
		bH = 0
		ab = bG
		ac = d
		ad = bH
		P = v
		ae = bH
		af = ee
		ag = c
		ah = bH
		ai = bH
		goto g
	}
	if c == v {
		goto ba
	}
	eh = 0
	iy = m.G1
	iz = m.Env.PyDict_SetItemString(m, b, iy+76538, v)
	a = m.M
	if iz < eh {
		o = bG
		p = d
		q = v
		r = b
		s = eh
		t = c
		goto c
	}
ba:
	ei = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ei {
		goto W
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ej
	if ej != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		ek = 0
		h = 11
		i = d
		j = ek
		k = b
		l = c
		n = ek
		goto b
	}
	el = 0
	bI = 11
	em = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[453])))
	iB = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[454])))
	iC = m.Env.PyDict_SetItem(m, A, iA, iB)
	a = m.M
	if iC < el {
		o = bI
		p = d
		q = A
		r = b
		s = el
		t = c
		goto c
	}
	en = 0
	eo = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[455])))
	iE = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[456])))
	iF = m.Env.PyDict_SetItem(m, A, iD, iE)
	a = m.M
	if iF < en {
		o = bI
		p = d
		q = A
		r = b
		s = en
		t = c
		goto c
	}
	cw = 0
	ep = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[457])))
	iH = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[458])))
	iI = m.Env.PyDict_SetItem(m, A, iG, iH)
	a = m.M
	if iI < cw {
		o = bI
		p = d
		q = A
		r = b
		s = cw
		t = c
		goto c
	}
	aS = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[459])))
	iK = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[452])))
	iL = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[434])))
	iM = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[460])))
	Q = Fn9808(m, aS+781904, iJ, iK, iL, iM)
	a = m.M
	if Q == 0 {
		o = bI
		p = d
		q = A
		r = b
		s = cw
		t = c
		goto c
	}
	iN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = A
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aT + 1
	if aT == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iP = m.G9
	iQ = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[461])))
	if iO != iP {
		goto bb
	}
	iR = m.Env.PyDict_SetItem(m, b, eq, Q)
	a = m.M
	er = iR
bc:
	es = 0
	if es <= er {
		goto bd
	}
	h = 11
	i = d
	j = es
	k = b
	l = c
	n = Q
	goto b
bb:
	iS = m.Env.PyObject_SetItem(m, b, eq, Q)
	a = m.M
	er = iS
	goto bc
bd:
	et = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < et {
		goto X
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eu
	if eu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	bJ = 14
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		bO = bJ
		goto k
	}
	ev = 0
	ew = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[453])))
	iU = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[454])))
	iV = m.Env.PyDict_SetItem(m, E, iT, iU)
	a = m.M
	if iV < ev {
		h = bJ
		i = d
		j = ev
		k = b
		l = c
		n = E
		goto b
	}
	cx = 0
	ex = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[457])))
	iX = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[458])))
	iY = m.Env.PyDict_SetItem(m, E, iW, iX)
	a = m.M
	if iY < cx {
		h = bJ
		i = d
		j = cx
		k = b
		l = c
		n = E
		goto b
	}
	aU = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[462])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[452])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[434])))
	i2 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[463])))
	R = Fn9808(m, aU+781920, iZ, i0, i1, i2)
	a = m.M
	if R == 0 {
		h = bJ
		i = d
		j = cx
		k = b
		l = c
		n = E
		goto b
	}
	i3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = E
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aV + 1
	if aV == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aV
	if aV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i5 = m.G9
	i6 = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[464])))
	if i4 != i5 {
		goto be
	}
	i7 = m.Env.PyDict_SetItem(m, b, ey, R)
	a = m.M
	ez = i7
bf:
	eA = 0
	if eA <= ez {
		goto bg
	}
	o = 14
	p = d
	q = R
	r = b
	s = eA
	t = c
	goto c
k:
	gY = 0
	h = bO
	i = d
	j = gY
	k = b
	l = c
	n = gY
	goto b
be:
	i8 = m.Env.PyObject_SetItem(m, b, ey, R)
	a = m.M
	ez = i8
	goto bf
bg:
	eB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eB {
		goto Y
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eC
	if eC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		eD = 0
		h = 17
		i = d
		j = eD
		k = b
		l = c
		n = eD
		goto b
	}
	eE = 0
	bK = 17
	eF = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[453])))
	ja = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[454])))
	jb = m.Env.PyDict_SetItem(m, B, i9, ja)
	a = m.M
	if jb < eE {
		o = bK
		p = d
		q = B
		r = b
		s = eE
		t = c
		goto c
	}
	eG = 0
	eH = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[465])))
	jd = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[456])))
	je = m.Env.PyDict_SetItem(m, B, jc, jd)
	a = m.M
	if je < eG {
		o = bK
		p = d
		q = B
		r = b
		s = eG
		t = c
		goto c
	}
	cy = 0
	eI = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[457])))
	jg = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[456])))
	jh = m.Env.PyDict_SetItem(m, B, jf, jg)
	a = m.M
	if jh < cy {
		o = bK
		p = d
		q = B
		r = b
		s = cy
		t = c
		goto c
	}
	aW = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[466])))
	jj = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[452])))
	jk = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[434])))
	jl = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[467])))
	O = Fn9808(m, aW+781936, ji, jj, jk, jl)
	a = m.M
	if O == 0 {
		o = bK
		p = d
		q = B
		r = b
		s = cy
		t = c
		goto c
	}
	jm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	jn = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(O)+64)) = cz
	eJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eJ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = eJ + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = B
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aX + 1
	if aX == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jp = m.G9
	jq = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[468])))
	if jo != jp {
		goto bi
	}
	jr = m.Env.PyDict_SetItem(m, b, eK, O)
	a = m.M
	eL = jr
bj:
	eM = 0
	if eM <= eL {
		goto bk
	}
	h = 17
	i = d
	j = eM
	k = b
	l = c
	n = O
	goto b
bi:
	js = m.Env.PyObject_SetItem(m, b, eK, O)
	a = m.M
	eL = js
	goto bj
bk:
	eN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eN {
		goto Z
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eO
	if eO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Z:
	aY = 20
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		bO = aY
		goto k
	}
	eP = 0
	eQ = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[453])))
	ju = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[454])))
	jv = m.Env.PyDict_SetItem(m, C, jt, ju)
	a = m.M
	if jv < eP {
		h = aY
		i = d
		j = eP
		k = b
		l = c
		n = C
		goto b
	}
	eR = 0
	eS = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[469])))
	jx = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[456])))
	jy = m.Env.PyDict_SetItem(m, C, jw, jx)
	a = m.M
	if jy < eR {
		h = aY
		i = d
		j = eR
		k = b
		l = c
		n = C
		goto b
	}
	cA = 0
	eT = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[457])))
	jA = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[456])))
	jB = m.Env.PyDict_SetItem(m, C, jz, jA)
	a = m.M
	if jB < cA {
		h = aY
		i = d
		j = cA
		k = b
		l = c
		n = C
		goto b
	}
	aZ = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[470])))
	jD = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[452])))
	jE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[434])))
	jF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[471])))
	S = Fn9808(m, aZ+781952, jC, jD, jE, jF)
	a = m.M
	if S == 0 {
		h = aY
		i = d
		j = cA
		k = b
		l = c
		n = C
		goto b
	}
	jG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = C
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a0 + 1
	if a0 == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	jH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jI = m.G9
	jJ = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[472])))
	if jH != jI {
		goto bl
	}
	jK = m.Env.PyDict_SetItem(m, b, eU, S)
	a = m.M
	eV = jK
bm:
	eW = 0
	if eW <= eV {
		goto bn
	}
	o = 20
	p = d
	q = S
	r = b
	s = eW
	t = c
	goto c
bl:
	jL = m.Env.PyObject_SetItem(m, b, eU, S)
	a = m.M
	eV = jL
	goto bm
bn:
	eX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eX {
		goto aa
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eY
	if eY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		eZ = 0
		h = 23
		i = d
		j = eZ
		k = b
		l = c
		n = eZ
		goto b
	}
	cB = 0
	e0 = 23
	e1 = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[457])))
	jN = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[473])))
	jO = m.Env.PyDict_SetItem(m, T, jM, jN)
	a = m.M
	if jO < cB {
		o = e0
		p = d
		q = T
		r = b
		s = cB
		t = c
		goto c
	}
	a1 = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[474])))
	jQ = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[452])))
	jR = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[434])))
	jS = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[475])))
	U = Fn9808(m, a1+781968, jP, jQ, jR, jS)
	a = m.M
	if U == 0 {
		o = e0
		p = d
		q = T
		r = b
		s = cB
		t = c
		goto c
	}
	jT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = T
	a2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a2 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a2 + 1
	if a2 == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a2
	if a2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jV = m.G9
	jW = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[476])))
	if jU != jV {
		goto bo
	}
	jX = m.Env.PyDict_SetItem(m, b, e2, U)
	a = m.M
	e3 = jX
bp:
	e4 = 0
	if e4 <= e3 {
		goto bq
	}
	h = 23
	i = d
	j = e4
	k = b
	l = c
	n = U
	goto b
bo:
	jY = m.Env.PyObject_SetItem(m, b, e2, U)
	a = m.M
	e3 = jY
	goto bp
bq:
	e5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e5 {
		goto ab
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e6
	if e6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ab:
	cC = 26
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		bO = cC
		goto k
	}
	cD = 0
	e7 = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[457])))
	j0 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[458])))
	j1 = m.Env.PyDict_SetItem(m, V, jZ, j0)
	a = m.M
	if j1 < cD {
		h = cC
		i = d
		j = cD
		k = b
		l = c
		n = V
		goto b
	}
	a3 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[477])))
	j3 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[452])))
	j4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[434])))
	j5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[478])))
	W = Fn9808(m, a3+781984, j2, j3, j4, j5)
	a = m.M
	if W == 0 {
		h = cC
		i = d
		j = cD
		k = b
		l = c
		n = V
		goto b
	}
	j6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = V
	a4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a4 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a4 + 1
	if a4 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j8 = m.G9
	j9 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[479])))
	if j7 != j8 {
		goto br
	}
	ka = m.Env.PyDict_SetItem(m, b, e8, W)
	a = m.M
	e9 = ka
bs:
	fa = 0
	if fa <= e9 {
		goto bt
	}
	o = 26
	p = d
	q = W
	r = b
	s = fa
	t = c
	goto c
br:
	kb = m.Env.PyObject_SetItem(m, b, e8, W)
	a = m.M
	e9 = kb
	goto bs
bt:
	fb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fb {
		goto ac
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fc
	if fc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ac:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		fd = 0
		h = 29
		i = d
		j = fd
		k = b
		l = c
		n = fd
		goto b
	}
	fe = 0
	bL = 29
	ff = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[469])))
	kd = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[456])))
	ke = m.Env.PyDict_SetItem(m, D, kc, kd)
	a = m.M
	if ke < fe {
		o = bL
		p = d
		q = D
		r = b
		s = fe
		t = c
		goto c
	}
	fg = 0
	fh = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[480])))
	kg = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[456])))
	kh = m.Env.PyDict_SetItem(m, D, kf, kg)
	a = m.M
	if kh < fg {
		o = bL
		p = d
		q = D
		r = b
		s = fg
		t = c
		goto c
	}
	cE = 0
	fi = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[457])))
	kj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[458])))
	kk = m.Env.PyDict_SetItem(m, D, ki, kj)
	a = m.M
	if kk < cE {
		o = bL
		p = d
		q = D
		r = b
		s = cE
		t = c
		goto c
	}
	a5 = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[481])))
	km = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[452])))
	kn = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[434])))
	ko = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[482])))
	X = Fn9808(m, a5+782000, kl, km, kn, ko)
	a = m.M
	if X == 0 {
		o = bL
		p = d
		q = D
		r = b
		s = cE
		t = c
		goto c
	}
	kp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = D
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a6 + 1
	if a6 == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	kq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kr = m.G9
	ks = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[483])))
	if kq != kr {
		goto bu
	}
	kt = m.Env.PyDict_SetItem(m, b, fj, X)
	a = m.M
	fk = kt
bv:
	fl = 0
	if fl <= fk {
		goto bw
	}
	h = 29
	i = d
	j = fl
	k = b
	l = c
	n = X
	goto b
bu:
	ku = m.Env.PyObject_SetItem(m, b, fj, X)
	a = m.M
	fk = ku
	goto bv
bw:
	fm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fm {
		goto ad
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fn
	if fn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ad:
	bM = 32
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		bO = bM
		goto k
	}
	fo = 0
	fp = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[484])))
	kw = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[456])))
	kx = m.Env.PyDict_SetItem(m, F, kv, kw)
	a = m.M
	if kx < fo {
		h = bM
		i = d
		j = fo
		k = b
		l = c
		n = F
		goto b
	}
	cF = 0
	fq = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[457])))
	kz = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[451])))
	kA = m.Env.PyDict_SetItem(m, F, ky, kz)
	a = m.M
	if kA < cF {
		h = bM
		i = d
		j = cF
		k = b
		l = c
		n = F
		goto b
	}
	a7 = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[485])))
	kC = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[452])))
	kD = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[434])))
	kE = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[486])))
	Y = Fn9808(m, a7+782016, kB, kC, kD, kE)
	a = m.M
	if Y == 0 {
		h = bM
		i = d
		j = cF
		k = b
		l = c
		n = F
		goto b
	}
	kF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = F
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a8 + 1
	if a8 == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	kG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kH = m.G9
	kI = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[487])))
	if kG != kH {
		goto bx
	}
	kJ = m.Env.PyDict_SetItem(m, b, fr, Y)
	a = m.M
	fs = kJ
by:
	ft = 0
	if ft <= fs {
		goto bz
	}
	o = 32
	p = d
	q = Y
	r = b
	s = ft
	t = c
	goto c
bx:
	kK = m.Env.PyObject_SetItem(m, b, fr, Y)
	a = m.M
	fs = kK
	goto by
bz:
	fu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fu {
		goto ae
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fv
	if fv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ae:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[451])))
	am = Fn9809(m, d, kM, c, b)
	a = m.M
	if am == 0 {
		fw = 0
		h = 10
		i = d
		j = fw
		k = b
		l = c
		n = fw
		goto b
	}
	kN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	fx = 0
	fy = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[434])))
	kP = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[451])))
	kQ = m.Env.PyDict_SetItem(m, kO, kP, am)
	a = m.M
	if !(fx <= kQ) {
		o = 10
		p = d
		q = am
		r = b
		s = fx
		t = c
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fz {
		goto af
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fA
	if fA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
af:
	fB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fB {
		goto ag
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fC
	if fC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ag:
	fD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fD {
		goto ah
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fE
	if fE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	fF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fF {
		goto ai
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fG
	if fG != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[445])))
	aL = Fn9810(m, kS)
	a = m.M
	if aL == 0 {
		f = 1
		g = 36
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aL
	w = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if w == 0 {
		a9 = 0
		bX = 36
		bY = a9
		bZ = a9
		b0 = a9
		b1 = aL
		b2 = a9
		b3 = a9
		goto N
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fH {
		goto aj
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fI
	if fI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aj:
	fJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fJ {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fJ + 1
bA:
	cG = 36
	x = Fn9805(m, w)
	a = m.M
	if x == 0 {
		cH = 0
		h = cG
		i = w
		j = cH
		k = cH
		l = w
		n = cH
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fK {
		goto ak
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fL
	if fL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	fM = 0
	y = Fn9806(m, x)
	a = m.M
	if y == 0 {
		fN = 0
		h = cG
		i = w
		j = fN
		k = x
		l = fN
		n = fM
		goto b
	}
	cI = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[488])))
	kT = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[452])))
	kU = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[489])))
	u = Fn9807(m, y, x, fO, fO, kT, kU)
	a = m.M
	if u == 0 {
		h = cG
		i = w
		j = 0
		k = x
		l = y
		n = fM
		goto b
	}
	if x == w {
		goto bB
	}
	fP = 0
	kV = m.G1
	kW = m.Env.PyDict_SetItemString(m, u, kV+76538, w)
	a = m.M
	if !(fP <= kW) {
		o = 36
		p = w
		q = u
		r = x
		s = fP
		t = y
		goto c
	}
bB:
	fQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fQ {
		goto al
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fR
	if fR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	cJ = 0
	an = 43
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[446])))
	Z = Fn9810(m, kY)
	a = m.M
	if Z == cJ {
		gU = an
		gV = cJ
		goto am
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	if G != 0 {
		goto bC
	}
	I = an
	J = Z
	K = cJ
	L = 0
d:
	gX = 0
	ab = I
	ac = gX
	ad = J
	P = u
	ae = x
	af = K
	ag = y
	ah = gX
	ai = L
	goto g
am:
	gW = 0
	I = gU
	J = gW
	K = gV
	L = gW
	goto d
bC:
	fS = 0
	fT = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[490])))
	k0 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[451])))
	k1 = m.Env.PyDict_SetItem(m, G, kZ, k0)
	a = m.M
	if k1 < fS {
		I = an
		J = Z
		K = fS
		L = G
		goto d
	}
	cK = 0
	fU = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[457])))
	k3 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[491])))
	k4 = m.Env.PyDict_SetItem(m, G, k2, k3)
	a = m.M
	if k4 < cK {
		I = an
		J = Z
		K = cK
		L = G
		goto d
	}
	ba = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[492])))
	k6 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[452])))
	k7 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[434])))
	k8 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[493])))
	ao = Fn9808(m, ba+782032, k5, k6, k7, k8)
	a = m.M
	if ao == 0 {
		I = an
		J = Z
		K = cK
		L = G
		goto d
	}
	k9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = G
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bb + 1
	if bb == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ao
	ap = Fn9811(m, Z, e+52, -2147483647)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fV {
		goto an
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fW
	if fW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
an:
	fX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fX {
		goto ao
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fY
	if fY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ao:
	if ap == 0 {
		bN = an
		goto l
	}
	la = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lb = m.G9
	lc = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[494])))
	if la != lb {
		goto bD
	}
	ld = m.Env.PyDict_SetItem(m, u, fZ, ap)
	a = m.M
	f0 = ld
bE:
	f1 = 0
	if f0 < f1 {
		o = an
		p = ap
		q = u
		r = x
		s = f1
		t = y
		goto c
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f2 {
		goto ap
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f3
	if f3 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ap:
	f4 = 0
	bc = 52
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[446])))
	aq = Fn9810(m, lg)
	a = m.M
	if aq != 0 {
		goto bF
	}
	f5 = 0
	I = bc
	J = f5
	K = f5
	L = f4
	goto d
l:
	cO = 0
	I = bN
	J = cO
	K = cO
	L = cO
	goto d
bD:
	le = m.Env.PyObject_SetItem(m, u, fZ, ap)
	a = m.M
	f0 = le
	goto bE
bF:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		gR = bc
		gS = aq
		gT = f4
		goto aq
	}
	f6 = 0
	f7 = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[457])))
	li = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[451])))
	lj = m.Env.PyDict_SetItem(m, aj, lh, li)
	a = m.M
	if lj < f6 {
		goto ar
	}
	bd = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[495])))
	ll = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[452])))
	lm = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[434])))
	ln = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[496])))
	ar = Fn9808(m, bd+782048, lk, ll, lm, ln)
	a = m.M
	if ar == 0 {
		goto ar
	}
	lo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = aj
	be = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < be {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = be + 1
	if be == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ar
	as = Fn9811(m, aq, e+52, -2147483647)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f8 {
		goto as
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = f9
	if f9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
as:
	ga = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ga {
		goto at
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gb
	if gb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
at:
	if as == 0 {
		bN = bc
		goto l
	}
	lp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lq = m.G9
	lr = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[497])))
	if lp != lq {
		goto bG
	}
	ls = m.Env.PyDict_SetItem(m, u, gc, as)
	a = m.M
	gd = ls
bH:
	ge = 0
	if gd < ge {
		o = bc
		p = as
		q = u
		r = x
		s = ge
		t = y
		goto c
	}
	gf = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gf {
		goto au
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gg
	if gg != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
au:
	cL = 0
	at = 56
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[446])))
	aa = Fn9810(m, lv)
	a = m.M
	if aa == cL {
		gU = at
		gV = cL
		goto am
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		gR = at
		gS = cL
		gT = aa
		goto aq
	}
	gh = 0
	gi = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[498])))
	lx = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[491])))
	ly = m.Env.PyDict_SetItem(m, H, lw, lx)
	a = m.M
	if ly < gh {
		I = at
		J = H
		K = gh
		L = aa
		goto d
	}
	cM = 0
	gj = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[457])))
	lA = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[458])))
	lB = m.Env.PyDict_SetItem(m, H, lz, lA)
	a = m.M
	if lB < cM {
		I = at
		J = H
		K = cM
		L = aa
		goto d
	}
	bf = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[499])))
	lD = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[452])))
	lE = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[434])))
	lF = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[500])))
	au = Fn9808(m, bf+782064, lC, lD, lE, lF)
	a = m.M
	if au == 0 {
		I = at
		J = H
		K = cM
		L = aa
		goto d
	}
	lG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = H
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bg + 1
	if bg == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = au
	av = Fn9811(m, aa, e+52, -2147483647)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gk {
		goto av
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gl
	if gl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
av:
	gm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gm {
		goto aw
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gn
	if gn != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aw:
	if av == 0 {
		bN = at
		goto l
	}
	lH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lI = m.G9
	lJ = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[501])))
	if lH != lI {
		goto bI
	}
	lK = m.Env.PyDict_SetItem(m, u, gp, av)
	a = m.M
	gq = lK
bJ:
	gr = 0
	if gq < gr {
		o = at
		p = av
		q = u
		r = x
		s = gr
		t = y
		goto c
	}
	gs = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gs {
		goto ax
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gt
	if gt != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ax:
	gu = 36
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[488])))
	aw = Fn9809(m, y, lN, x, u)
	a = m.M
	if aw == 0 {
		bN = gu
		goto l
	}
	lO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	gv = 0
	gw = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[434])))
	lQ = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[488])))
	lR = m.Env.PyDict_SetItem(m, lP, lQ, aw)
	a = m.M
	if lR < gv {
		o = gu
		p = aw
		q = u
		r = x
		s = gv
		t = y
		goto c
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gx {
		goto ay
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gy
	if gy != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ay:
	gz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gz {
		goto az
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gA
	if gA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
az:
	gB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gB {
		goto aA
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gC
	if gC != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	gD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gD {
		goto aB
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gE
	if gE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lT
	aM = Fn9812(m, e+48, 1)
	a = m.M
	if aM != 0 {
		goto bK
	}
	f = 1
	g = 65
	goto a
aq:
	I = gR
	J = 0
	K = gS
	L = gT
	goto d
ar:
	gQ = 0
	ab = bc
	ac = gQ
	ad = gQ
	P = u
	ae = x
	af = aq
	ag = y
	ah = aj
	ai = f6
	goto g
bG:
	lt = m.Env.PyObject_SetItem(m, u, gc, as)
	a = m.M
	gd = lt
	goto bH
bI:
	lL = m.Env.PyObject_SetItem(m, u, gp, av)
	a = m.M
	gq = lL
	goto bJ
bK:
	gF = 0
	gG = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[434])))
	lV = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[502])))
	lW = m.Env.PyDict_SetItem(m, lU, lV, aM)
	a = m.M
	if gF <= lW {
		goto bL
	}
	gN = 65
	gO = aM
	gP = gF
bM:
	cN = 0
	b4 = gN
	b5 = cN
	b6 = gO
	b7 = cN
	b8 = gP
	b9 = cN
	goto M
bL:
	gH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gH {
		goto aC
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gI
	if gI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aC:
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		goto f
	}
	gJ = 0
	gK = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[434])))
	lY = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[503])))
	lZ = m.Env.PyDict_SetItem(m, lX, lY, aN)
	a = m.M
	if !(gJ <= lZ) {
		gN = 1
		gO = aN
		gP = gJ
		goto bM
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gL {
		goto e
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gM
	if gM != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto e
aH:
	l8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l8 != 0 {
		goto e
	}
	l9 = m.G1
	ma = m.G3
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	m.Env.PyErr_SetString(m, mb, l9+6485)
	a = m.M
	goto e
aJ:
	hs = 0
	goto aK
}
