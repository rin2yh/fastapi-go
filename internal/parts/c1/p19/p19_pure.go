//go:build !arm64 && !amd64

package p19

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p18"
	"unsafe"
)

func Fn1354(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, yz, b, jP, jQ, jR, yA, fW, yB, cj, jS, jT, yC, yD, yE, jU int32
	var fX, dR, yF, yG, fY, fZ, jV, jW, f0, f1, f2, jX, jY, dS, dT, jZ int32
	var yH, yI, c, dU, j0, j1, f3, j2, j3, j4, f4, ck, yJ, yK, yL, yM int32
	var j5, j6, j7, cl, bw, j8, j9, yN, f5, yO, cm, ka, kb, yP, yQ, yR int32
	var f6, f7, kc, kd, ke, kf, kg, kh, f8, ki, kj, kk, kl, yS, f9, yT int32
	var cn, km, kn, yU, yV, yW, ga, gb, ko, dV, yX, yY, bx, gc, kp, kq int32
	var gd, ge, gf, kr, ks, dW, aG, dX, yZ, y0, kt, ku, dY, gg, kv, kw int32
	var kx, co, ao, ky, y1, y2, kz, kA, gh, kB, y3, kC, dZ, kD, kE, cp int32
	var y4, y5, y6, y7, gi, kF, kG, y8, y9, za, gj, kH, cq, kI, cr, gk int32
	var kJ, K, gl, kK, kL, gm, zb, gn, gp, cs, kM, kN, kO, gq, zc, kP int32
	var kQ, zd, ze, zf, kR, zg, zh, d0, kS, kT, kU, kV, kW, kX, kY, kZ int32
	var Y, ct, k0, U, k1, k2, zi, zj, k3, d1, k4, zk, k5, zl, zm, zn int32
	var gr, d2, k6, k7, g, f, zo, zp, zq, zr, k8, k9, la, d3, o, lb int32
	var zs, lc, gs, ld, zt, zu, zv, cu, gt, le, lf, zw, lg, zx, zy, zz int32
	var zA, zB, lh, zC, li, zD, cv, lj, zE, lk, zF, aH, by, ll, lm, ln int32
	var lo, zG, gu, zH, cw, lp, lq, zI, zJ, zK, lr, gv, ls, zL, gw, zM int32
	var cx, lt, lu, zN, zO, zP, lv, gx, d4, zQ, lw, zR, lx, zS, zT, ly int32
	var gy, zU, zV, zW, zX, lz, gz, gA, ap, gB, lA, lB, lC, zY, zZ, lD int32
	var d5, lE, z0, lF, z1, z2, z3, lG, d6, lH, lI, lJ, lK, gC, lL, lM int32
	var lN, z4, z5, z6, z7, z8, z9, Aa, l, lO, lP, L, aI, Ab, gD, a4 int32
	var Ac, lQ, gE, lR, gF, lS, Ad, a5, E, N, lT, lU, Ae, gG, Af, cy int32
	var lV, lW, Ag, Ah, Ai, lX, gH, lY, d7, Aj, Ak, gI, gJ, lZ, l1, gK int32
	var gL, gM, l2, l3, d8, d9, Al, Am, n, ea, l4, l5, l6, gN, l7, l8 int32
	var l9, ma, An, Ao, mb, mc, gO, md, Ap, me, gP, mf, mg, cz, Aq, Ar int32
	var As, At, mh, mi, Au, Av, Aw, gQ, mj, gR, mk, ml, O, mm, mn, gS int32
	var Ax, gT, gU, mo, mp, mq, mr, ms, Ay, mt, mu, Az, AA, AB, mv, AC int32
	var AD, mw, mx, my, mz, mA, mB, mC, cA, mD, eb, mE, mF, ec, mG, mH int32
	var mI, mJ, mK, mL, mM, mN, mO, Z, ed, mP, mQ, aq, mR, ee, mS, mT int32
	var mU, ef, mV, mW, mX, eg, mY, mZ, m0, m1, m2, eh, cB, bz, m3, ei int32
	var m4, p, m5, AE, gV, AF, cC, m6, m7, AG, AH, AI, m8, gW, a6, AJ int32
	var m9, AK, na, AL, AM, q, nb, nc, AN, AO, AP, AQ, nd, AR, ne, gX int32
	var nf, gY, gZ, ng, nh, g0, ni, AS, cD, nj, g1, g2, nk, AT, nl, g3 int32
	var bA, AU, AV, AW, ej, g4, nm, g5, nn, AX, no, g6, np, AY, nq, cE int32
	var g7, AZ, ek, nr, ns, nt, bB, el, A0, A1, em, nu, nv, nw, nx, ny int32
	var nz, en, nA, a7, A2, g8, a8, A3, nB, g9, nC, ha, nD, A4, nE, nF int32
	var nG, A5, hb, A6, cF, nH, nI, A7, A8, A9, nJ, ar, Ba, Bb, eo, hc int32
	var nK, nL, nM, nN, cG, nO, nP, nQ, Bc, ep, nR, nS, eq, nT, nU, bC int32
	var B, nV, Bd, Be, nW, nX, hd, nY, Bf, nZ, er, n0, n1, cH, Bg, Bh int32
	var Bi, Bj, he, n2, n3, Bk, Bl, Bm, es, n4, cI, n5, cJ, cK, n6, P int32
	var n7, n8, hf, Bn, hg, bD, cL, n9, oa, ob, Bo, oc, od, Bp, Bq, Br int32
	var Bs, Bt, oe, of, og, oh, oi, oj, ok, ol, om, as, at, cM, on, oo int32
	var op, oq, or, os, Bu, ot, Bv, ou, Bw, Bx, a9, et, ov, By, hh, Bz int32
	var cN, ow, ox, BA, BB, BC, oy, hi, ba, BD, oz, BE, oA, BF, BG, aa int32
	var oB, oC, oD, BH, BI, bE, cO, oE, oF, hj, hk, oG, oH, aJ, bb, eu int32
	var ev, BJ, BK, bF, oI, oJ, oK, oL, ew, BL, oM, oN, oO, oP, cP, BM int32
	var BN, BO, ex, oQ, oR, oS, ey, oT, oU, oV, ez, oW, oX, oY, eA, oZ int32
	var o0, o1, o2, o3, o4, o5, bG, V, au, Q, W, eB, o6, o7, o8, eC int32
	var o9, pa, pb, pc, eD, pd, pe, pf, eE, pg, ph, aK, hl, pi, bH, pj int32
	var bI, pk, av, r, pl, BP, hm, BQ, cQ, pm, pn, BR, BS, BT, po, aw int32
	var BU, pp, BV, pq, BW, BX, s, pr, ps, BY, BZ, B0, B1, pt, B2, pu int32
	var hn, pv, ho, hp, pw, px, hq, py, B3, cR, pz, hr, hs, pA, B4, pB int32
	var ht, bJ, B5, B6, B7, eF, hu, pC, hv, pD, B8, pE, hw, pF, B9, pG int32
	var cS, hx, Ca, eG, pH, pI, pJ, Cb, Cc, eH, pK, pL, pM, pN, pO, pP int32
	var bK, eI, Cd, hy, Ce, cT, pQ, pR, Cf, Cg, Ch, pS, ax, Ci, pT, Cj int32
	var pU, Ck, Cl, ab, hz, pV, pW, Cm, bc, pX, Cn, Co, hA, aL, pY, pZ int32
	var p0, Cp, Cq, p1, Cr, Cs, Ct, Cu, Cv, Cw, eJ, hB, p2, p3, p4, p5 int32
	var cU, bL, p6, p7, bM, p8, p9, qa, qb, qc, qd, hC, hD, qe, qf, hE int32
	var hF, ac, ad, ae, qg, eK, Cx, eL, eM, qh, qi, qj, qk, ql, qm, qn int32
	var bN, bO, bP, bQ, bR, qo, eN, qp, qq, qr, qs, qt, qu, qv, qw, qx int32
	var cV, cW, d, e, Cy, Cz, qy, eO, qz, CA, qA, CB, CC, CD, hG, eP int32
	var qB, qC, CE, CF, CG, qD, CH, qE, qF, qG, eQ, t, qH, qI, CI, qJ int32
	var CJ, CK, CL, CM, cX, hH, qK, qL, CN, qM, CO, CP, CQ, CR, CS, qN int32
	var CT, qO, CU, cY, qP, CV, qQ, cZ, qR, qS, CW, qT, CX, qU, CY, CZ int32
	var hI, bd, qV, qW, C0, hJ, C1, c0, qX, qY, C2, C3, C4, qZ, hK, be int32
	var C5, q0, C6, q1, C7, C8, af, q2, q3, C9, Da, hL, bS, q4, q5, hM int32
	var hN, q6, q7, bf, eR, eS, Db, Dc, Dd, De, eT, q8, q9, ra, rb, rc int32
	var rd, bT, ag, Df, Dg, re, eU, rf, Dh, rg, Di, Dj, Dk, hO, eV, rh int32
	var ri, rj, rk, hP, rl, rm, rn, Dl, ro, rp, rq, Dm, hQ, Dn, c1, rr int32
	var rs, Do, Dp, Dq, rt, hR, bg, Dr, ru, Ds, rv, Dt, Du, rw, rx, Dv int32
	var Dw, Dx, Dy, ry, hS, rz, rA, rB, rC, Dz, DA, c2, rD, eW, rE, DB int32
	var rF, DC, DD, DE, rG, eX, rH, rI, hT, rJ, rK, hU, rL, rM, rN, DF int32
	var DG, DH, DI, DJ, DK, DL, u, rO, rP, bh, DM, hV, bi, DN, rQ, hW int32
	var rR, hX, rS, DO, eY, eZ, e0, rT, rU, DP, hY, DQ, c3, rV, rW, DR int32
	var DS, DT, hZ, aM, DU, DV, e1, e2, rX, rY, rZ, r0, c4, bU, r1, r2 int32
	var DW, r3, r4, e3, r5, r6, ay, r7, DX, DY, r8, r9, e4, sa, DZ, sb int32
	var h0, sc, sd, c5, D0, D1, D2, D3, h1, se, sf, D4, D5, D6, c6, sg int32
	var h2, sh, c7, h3, si, sj, h4, sk, sl, h5, sm, D7, h6, az, D8, sn int32
	var so, h7, sp, sq, D9, sr, ss, Ea, Eb, Ec, Ed, Ee, Ef, h8, st, su int32
	var sv, sw, sx, sy, sz, sA, c8, c9, sB, sC, Eg, sD, sE, ah, Eh, C int32
	var Ei, Ej, Ek, El, Em, En, Eo, da, h9, sF, db, sG, sH, ia, Ep, Eq int32
	var dc, Er, sI, Es, sJ, Et, Eu, bj, ib, sK, sL, sM, Ev, Ew, sN, sO int32
	var e5, Ex, ic, bk, dd, Ey, aN, Ez, EA, id, bV, sP, sQ, ie, ig, sR int32
	var sS, e6, bl, e7, EB, v, EC, e8, sT, sU, sV, sW, ED, EE, sX, sY int32
	var e9, sZ, EF, s0, ih, s1, s2, de, EG, EH, EI, EJ, ii, s3, s4, EK int32
	var EL, EM, df, s5, ij, s6, dg, s7, R, s8, s9, ik, EN, il, aO, ta int32
	var tb, tc, td, te, EO, tf, tg, EP, EQ, ER, th, ES, ET, ti, tj, tk int32
	var tl, tm, tn, to, tp, dh, di, tq, tr, EU, ts, tt, fa, EV, EW, EX int32
	var fb, dj, dk, dl, EY, aP, fc, tu, bW, tv, bX, tw, dm, fd, EZ, E0 int32
	var aQ, tx, E1, ty, E2, tz, E3, E4, bm, tA, tB, tC, E5, tD, tE, fe int32
	var E6, im, bY, E7, aR, E8, E9, dn, do, tF, tG, in, io, tH, tI, bn int32
	var ff, dp, fg, w, tJ, tK, fh, tL, Fa, Fb, tM, tN, ip, tO, Fc, tP int32
	var iq, tQ, tR, dq, Fd, Fe, Ff, Fg, ir, tS, tT, Fh, Fi, Fj, fi, tU int32
	var is, tV, it, tW, tX, S, tY, tZ, iu, Fk, iv, bo, t0, t1, t2, t3 int32
	var iw, Fl, Fm, Fn, t4, t5, bZ, t6, t7, ix, t8, t9, ua, Fo, ub, Fp int32
	var uc, Fq, Fr, bp, fj, ud, Fs, Ft, aS, Fu, ue, Fv, uf, Fw, Fx, ai int32
	var ug, uh, Fy, Fz, fk, iy, ui, uj, uk, ul, dr, iz, um, un, FA, FB int32
	var b0, uo, up, fl, FC, uq, ur, us, ut, bq, FD, FE, FF, FG, FH, FI int32
	var FJ, FK, FL, uu, uv, FM, FN, FO, fm, uw, b1, iA, iB, fn, iC, iD int32
	var iE, fo, FP, FQ, FR, ds, iF, ux, b2, uy, b3, uz, dt, fp, iG, uA int32
	var FS, FT, aT, FU, uB, FV, uC, FW, FX, b4, uD, uE, FY, uF, uG, du int32
	var iH, FZ, aU, F0, uH, F1, uI, F2, F3, X, uJ, uK, F4, fq, uL, iI int32
	var F5, F6, aV, uM, uN, F7, F8, uO, F9, Ga, Gb, Gc, Gd, Ge, iJ, iK int32
	var uP, uQ, uR, uS, dv, uT, iL, uU, dw, uV, uW, uX, uY, uZ, u0, u1 int32
	var u2, u3, u4, u5, u6, u7, b5, b6, b7, b8, Gf, Gg, Gh, u8, u9, va int32
	var vb, vc, vd, ve, vf, vg, Gi, Gj, Gk, vh, vi, Gl, iM, Gm, Gn, D int32
	var aW, iN, Go, Gp, Gq, Gr, Gs, vj, vk, vl, fr, x, vm, Gt, vn, vo int32
	var Gu, Gv, Gw, dx, iO, vp, vq, Gx, vr, Gy, Gz, GA, GB, GC, vs, GD int32
	var vt, GE, dy, vu, vv, GF, vw, GG, b9, fs, vx, vy, vz, vA, vB, vC int32
	var GH, GI, GJ, GK, GL, iP, GM, GN, iQ, vD, vE, vF, GO, vG, GP, vH int32
	var GQ, GR, iR, dz, ft, GS, GT, aX, GU, vI, GV, vJ, GW, GX, iS, vK int32
	var vL, vM, iT, GY, GZ, ca, iU, vN, vO, iV, iW, iX, vP, vQ, fu, dA int32
	var fv, G2, G3, G4, cb, iY, vR, vS, fw, G6, G7, iZ, vT, vU, vV, vW int32
	var F, G9, Ha, cc, i0, i1, Hb, Hc, vX, vY, vZ, v0, Hd, He, i2, v1 int32
	var v2, Hf, Hg, Hh, Hi, v3, v4, v5, dB, v6, i3, Hj, Hk, cd, v7, Hl int32
	var v8, i4, v9, wa, wb, wc, i5, Hm, Hn, dC, aA, Ho, Hp, i6, i7, wd int32
	var we, i8, i9, ja, wf, wg, fx, fy, Hq, Hr, y, Hs, fz, jb, wh, wi int32
	var wj, wk, Ht, Hu, wl, wm, jc, wn, Hv, wo, jd, wp, wq, dD, Hw, Hx int32
	var Hy, Hz, je, wr, ws, HA, HB, HC, jf, wt, jg, wu, wv, T, ww, wx int32
	var jh, HD, ji, jj, wy, wz, wA, wB, jk, HE, wC, wD, HF, HG, HH, wE int32
	var HI, HJ, wF, wG, wH, wI, wJ, wK, wL, dE, jl, wM, wN, wO, wP, wQ int32
	var wR, HK, ce, jm, fA, wS, wT, HL, jn, br, bs, aB, aC, wU, wV, wW int32
	var wX, bt, bu, dF, dG, dH, wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7 int32
	var jo, w8, fB, z, w9, HM, xa, xb, HN, HO, HP, dI, jp, xc, xd, HQ int32
	var xe, HR, HS, HT, HU, HV, xf, HW, xg, HX, dJ, xh, xi, HY, xj, HZ int32
	var cf, fC, xk, xl, jq, H0, H1, jr, js, jt, H2, H3, cg, ju, xm, xn int32
	var xo, H4, xp, xq, jv, xr, xs, xt, H5, H6, H7, H8, H9, Ia, Ib, jw int32
	var xu, xv, aY, fD, xw, xx, Ic, fE, xy, jx, fF, Id, xz, Ie, xA, If int32
	var Ig, aj, jy, fG, fH, fI, jz, xB, xC, Ih, ch, xD, Ii, Ij, xE, xF int32
	var xG, Ik, fJ, jA, xH, Il, Im, xI, In, Io, Ip, Iq, Ir, Is, fK, fL int32
	var xJ, xK, xL, xM, xN, ci, xO, xP, It, Iu, xQ, xR, jB, xS, xT, jC int32
	var xU, xV, jD, xW, jE, jF, xX, xY, G, H, I, J, xZ, x0, h, i int32
	var j, k, x1, jG, jH, jI, jJ, jK, jL, fM, jM, aD, aE, aF, jN, aZ int32
	var a0, ak, a1, bv, al, am, an, fN, x2, x3, fO, x4, x5, fP, x6, x7 int32
	var fQ, x8, x9, fR, ya, yb, yc, yd, fS, ye, yf, fT, yg, yh, yi, yj int32
	var fU, yk, yl, fV, ym, yn, yo, yp, yq, yr, ys, jO, dK, dL, dM, dN int32
	var dO, yt, yu, dP, dQ, a2, a3, yv, yw, yx, yy int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = y7, za, zf, z8, At, Aw, AB, A1, Bj, Bm, Br, Cc, Cu, DJ, D3, D6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ec, EJ, EM, ER, Fg, Fj, FO, Gc, GL, Hz, HC, HH, H9, Iq
	A = 0
	yz = m.G0
	b = yz - 512
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = A
	jP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jP {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jP + 1
ed:
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jQ
	jR = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[0])))
	fW = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[1])))
	yB = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	cj = m.Env.X_PyDict_GetItem_KnownHash(m, yA, fW, yB)
	a = m.M
	if cj == jQ {
		goto ee
	}
	jS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jS {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = jS + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cj
	dR = cj
eg:
	yF = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	yG = m.G32
	if yF == yG {
		goto eh
	}
	dS = b + 508
	dT = -2147483648
U:
	jZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = jZ
	yH = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = yH
	yI = *(*int32)(unsafe.Add(a, uint32(b)+492))
	c = Fn1001(m, yI, dS, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = c
	dU = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if dU == jZ {
		goto V
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < j0 {
		goto V
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = j1
	if j1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	j2 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < j2 {
		goto bp
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = j3
	if j3 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
bp:
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = j4
	if c != 0 {
		goto ei
	}
	f4 = j4
bq:
	ck = 0
	aZ = l0
	a0 = ck
	ak = f4
	a1 = ck
	bv = 2115
	al = ck
	am = ck
	an = ck
j:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+500))
	if fN == 0 {
		goto W
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < x2 {
		goto W
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = x3
	if x3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
W:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if fO == 0 {
		goto X
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < x4 {
		goto X
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = x5
	if x5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
X:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if fP == 0 {
		goto Y
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < x6 {
		goto Y
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = x7
	if x7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
Y:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if fQ == 0 {
		goto Z
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < x8 {
		goto Z
	}
	x9 = x8 + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = x9
	if x9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
Z:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if fR == 0 {
		goto aa
	}
	ya = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < ya {
		goto aa
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = yb
	if yb != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
aa:
	if an == 0 {
		goto ab
	}
	yc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < yc {
		goto ab
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = yd
	if yd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ab:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if fS == 0 {
		goto ac
	}
	ye = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < ye {
		goto ac
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = yf
	if yf != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
ac:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if fT == 0 {
		goto ad
	}
	yg = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < yg {
		goto ad
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = yh
	if yh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
ad:
	if am == 0 {
		goto ae
	}
	yi = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < yi {
		goto ae
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = yj
	if yj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ae:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if fU == 0 {
		goto af
	}
	yk = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < yk {
		goto af
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = yl
	if yl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
af:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if fV == 0 {
		goto ag
	}
	ym = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < ym {
		goto ag
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = yn
	if yn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
ag:
	if al == 0 {
		goto ah
	}
	yo = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < yo {
		goto ah
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = yp
	if yp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ah:
	if ak == 0 {
		goto ai
	}
	yq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < yq {
		goto ai
	}
	yr = yq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = yr
	if yr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ai:
	ys = m.G1
	Fn1009(m, ys+67761, bv, ys+2354)
	a = m.M
	jO = 0
	if a0 == jO {
		dP = jO
		dQ = b
		a2 = aZ
		a3 = a1
		goto y
	}
	dK = jO
	dL = b
	dM = aZ
	dN = a0
	dO = a1
br:
	yt = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < yt {
		dP = dK
		dQ = dL
		a2 = dM
		a3 = dO
		goto y
	}
	yu = yt + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = yu
	if yu != 0 {
		dP = dK
		dQ = dL
		a2 = dM
		a3 = dO
		goto y
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	dP = dK
	dQ = dL
	a2 = dM
	a3 = dO
y:
	if a3 == 0 {
		goto aj
	}
	yv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < yv {
		goto aj
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = yw
	if yw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aj:
	if a2 == 0 {
		goto ak
	}
	yx = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < yx {
		goto ak
	}
	yy = yx + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = yy
	if yy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ak:
	m.G0 = dQ + 512
	return dP
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 0
	yJ = m.G33
	if l0 == yJ {
		goto bs
	}
	yK = m.G34
	if l0 == yK {
		goto bs
	}
	yL = m.G5
	if l0 != yL {
		goto ej
	}
bs:
	yM = m.G33
	j7 = base.B2i32(l0 == yM)
ek:
	if j7 != 0 {
		goto el
	}
	g = l0
	f = 0
k:
	zo = m.G33
	if g == zo {
		goto bt
	}
	zp = m.G34
	if g == zp {
		goto bt
	}
	zq = m.G5
	if g != zq {
		goto em
	}
bt:
	zr = m.G33
	la = base.B2i32(g == zr)
en:
	if la == 0 {
		goto eo
	}
	d3 = 0
	o = Fn1176(m, g, d3, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = o
	lb = 2119
	if o == d3 {
		G = g
		H = f
		I = lb
		J = d3
		goto b
	}
	zs = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[2])))
	if o != lc {
		goto ep
	}
	aH = o
	by = 1
o:
	ll = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ll {
		goto bu
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lm
	if lm != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	if by != 0 {
		goto eq
	}
eo:
	ln = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ln
	lo = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[0])))
	gu = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[3])))
	zH = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	cw = m.Env.X_PyDict_GetItem_KnownHash(m, zG, gu, zH)
	a = m.M
	if cw == ln {
		goto er
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lp {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = lp + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = cw
	fF = cw
et:
	Id = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[4])))
	Ie = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	xA = *(*int32)(unsafe.Add(a, uint32(Ie)+72))
	if xA == 0 {
		goto eu
	}
	If = m.T0[xA].(func(*base.Module, int32, int32) int32)(m, fF, xz)
	a = m.M
	aj = If
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = aj
	jy = 2120
	if aj != 0 {
		goto ew
	}
	fG = g
	fH = f
	fI = jy
al:
	h = fG
	i = 0
	j = fH
	k = fI
a:
	x1 = 0
	jG = h
	jH = i
	jI = j
	jJ = k
	jK = x1
	jL = x1
bv:
	aZ = jG
	a0 = c
	ak = jH
	a1 = jI
	bv = jJ
	al = jK
	am = jL
	an = 0
	goto j
ee:
	jT = m.Env.PyErr_Occurred(m)
	a = m.M
	if jT == 0 {
		goto bw
	}
	yC = m.G8
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	yE = m.Env.PyErr_GivenExceptionMatches(m, jT, yD)
	a = m.M
	if yE != 0 {
		goto ex
	}
	jU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = jU
	f4 = jU
	goto bq
bw:
	fX = Fn1012(m, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fX
	if fX != 0 {
		dR = fX
		goto eg
	}
	f4 = 0
	goto bq
ex:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bw
eh:
	fY = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < jV {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = jV + 1
ey:
	jW = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < jW {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = jW + 1
ez:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fZ
	f1 = 1
	f2 = b + 504
	jX = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < jX {
		dS = f2
		dT = f1
		goto U
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = jY
	if jY != 0 {
		dS = f2
		dT = f1
		goto U
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
	dS = f2
	dT = f1
	goto U
d:
	jN = 0
	aZ = l0
	a0 = c
	ak = aD
	a1 = jN
	bv = aE
	al = aF
	am = jN
	an = jN
	goto j
ej:
	j5 = 0
	j6 = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if j5 <= j6 {
		j7 = j6
		goto ek
	}
	aD = j5
	aE = 2116
	aF = 0
	goto d
am:
	aD = 0
	aE = j8
	aF = jM
	goto d
z:
	aD = fM
	aE = co
	aF = 0
	goto d
bx:
	h = Y
	i = x0
	j = U
	k = 2118
	goto a
el:
	cl = 0
	bw = Fn1176(m, l0, cl, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bw
	j8 = 2116
	if bw == cl {
		jM = cl
		goto am
	}
	j9 = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[0])))
	f5 = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[5])))
	yO = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, yN, f5, yO)
	a = m.M
	if cm == 0 {
		goto eA
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ka {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ka + 1
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cm
	kc = cm
eC:
	kd = 0
	ke = m.Env.PySequence_Contains(m, kc, bw)
	a = m.M
	if ke < kd {
		jM = kd
		goto am
	}
	kf = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kf {
		goto by
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kg
	if kg != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
by:
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = kh
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	ki = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < ki {
		goto bz
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = kj
	if kj != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	if ke == 1 {
		goto eD
	}
	g = l0
	f = kh
	goto k
eA:
	kb = m.Env.PyErr_Occurred(m)
	a = m.M
	if kb == 0 {
		goto bA
	}
	yP = m.G8
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	yR = m.Env.PyErr_GivenExceptionMatches(m, kb, yQ)
	a = m.M
	if yR != 0 {
		goto eE
	}
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f6
	aD = f6
	aE = j8
	aF = f6
	goto d
bA:
	f7 = Fn1012(m, f5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f7
	if f7 == 0 {
		jM = cl
		goto am
	}
	kc = f7
	goto eC
eE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bA
eD:
	kk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = kk
	kl = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[0])))
	f9 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[6])))
	yT = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, yS, f9, yT)
	a = m.M
	if cn == kk {
		goto eF
	}
	km = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < km {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = km + 1
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = cn
	dV = cn
eH:
	yX = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	yY = m.G32
	if yX == yY {
		goto eI
	}
	dW = b + 508
	aG = 0
	dX = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = aG
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+496))
	y0 = Fn1001(m, yZ, dW, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = y0
	if aG == 0 {
		goto ao
	}
	kt = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kt {
		goto ao
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ku
	if ku != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ao:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dY
	gg = *(*int32)(unsafe.Add(a, uint32(b)+496))
	kv = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < kv {
		goto bB
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = kw
	if kw != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
bB:
	kx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kx
	co = 2117
	ao = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if ao == kx {
		fM = dY
		goto z
	}
	ky = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	y1 = m.G16
	if ky == y1 {
		goto eJ
	}
	y2 = m.G22
	if ky != y2 {
		goto eK
	}
	kz = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if kz != 2 {
		cp = kz
		goto bC
	}
	kA = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < kB {
		kC = kA
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = kB + 1
	y3 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	kC = y3
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gh
	dZ = *(*int32)(unsafe.Add(a, uint32(kC)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < kD {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = kD + 1
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dZ
	cr = dZ
bD:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+492))
	kJ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if kJ <= 1073741823 {
		goto eN
	}
	Y = cr
	ct = b + 492
A:
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(ct))) = k0
	U = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k1 {
		goto bE
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k2
	if k2 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 0
	zi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zj = m.G22
	if zi != zj {
		goto eO
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k3 <= d1 {
		goto bF
	}
	if d1 <= k3>>1 {
		goto bF
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < k4 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = k4 + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d1 + 1
	zk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(zk+d1<<2))) = U
	g = Y
	f = U
	goto k
eF:
	kn = m.Env.PyErr_Occurred(m)
	a = m.M
	if kn == 0 {
		goto bG
	}
	yU = m.G8
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	yW = m.Env.PyErr_GivenExceptionMatches(m, kn, yV)
	a = m.M
	if yW != 0 {
		goto eQ
	}
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ga
	aD = ga
	aE = 2117
	aF = ga
	goto d
bG:
	gb = Fn1012(m, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gb
	if gb != 0 {
		dV = gb
		goto eH
	}
	ko = 0
	aD = ko
	aE = 2117
	aF = ko
	goto d
eQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bG
eI:
	bx = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bx
	gc = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	kp = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < kp {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = kp + 1
eR:
	kq = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < kq {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = kq + 1
eS:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gc
	ge = 2
	gf = b + 504
	kr = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < kr {
		dW = gf
		aG = bx
		dX = ge
		goto an
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = ks
	if ks != 0 {
		dW = gf
		aG = bx
		dX = ge
		goto an
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
	dW = gf
	aG = bx
	dX = ge
	goto an
bH:
	m.Env.X_Py_Dealloc(m, kZ)
	a = m.M
	Y = kX
	ct = kY
	goto A
eN:
	kV = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = kV
	kW = b + 492
	if kV != 0 {
		Y = cr
		ct = kW
		goto A
	}
	kX = cr
	kY = kW
	kZ = gk
	goto bH
eK:
	K = m.Env.PyObject_GetIter(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = K
	if K == 0 {
		fM = dY
		goto z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+492))
	kK = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < kK {
		goto bI
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = kL
	if kL != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
bI:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gm
	zb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(zb)+112))
	gp = m.T0[gn].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gp
	if gp == gm {
		kM = gm
		goto eT
	}
	cs = m.T0[gn].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cs
	if cs != 0 {
		goto eU
	}
	kM = 1
eT:
	kN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kN {
		goto bJ
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kO
	if kO != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bJ:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gq
	zc = Fn1263(m)
	a = m.M
	if zc != 0 {
		fM = gq
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = kM
	kP = m.G1
	if gp != 0 {
		goto eV
	}
	kQ = 26280
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = kP + kQ
	zd = m.G39
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	zf = m.Env.PyErr_Format(m, ze, kP+49410, b+432)
	a = m.M
	aD = gq
	aE = co
	aF = 0
	goto d
eX:
	gj = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gj
	kH = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < kH {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = kH + 1
eY:
	cq = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cq
	kI = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kI {
		cr = cq
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = kI + 1
	cr = cq
	goto bD
bC:
	if cp < 3 {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 2
	y4 = m.G1
	y5 = m.G39
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	y7 = m.Env.PyErr_Format(m, y6, y4+98481, b+400)
	a = m.M
	aD = dY
	aE = co
	aF = 0
	goto d
eJ:
	kE = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if kE == 2 {
		goto eX
	}
	cp = kE
	goto bC
eZ:
	gi = 0
	if cp < gi {
		fM = gi
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cp
	kF = m.G1
	if cp == 1 {
		goto e0
	}
	kG = 26280
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kF + kG
	y8 = m.G39
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	za = m.Env.PyErr_Format(m, y9, kF+49410, b+416)
	a = m.M
	aD = gi
	aE = co
	aF = 0
	goto d
e0:
	kG = 99017
	goto e1
eU:
	kR = 0
	zg = m.T0[gn].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	zh = Fn1266(m, zg, 2)
	a = m.M
	if kR <= zh {
		goto e2
	}
	d0 = 0
	aZ = l0
	a0 = c
	ak = d0
	a1 = kR
	bv = co
	al = d0
	am = d0
	an = d0
	goto j
eV:
	kQ = 99017
	goto eW
e2:
	kS = *(*int32)(unsafe.Add(a, uint32(K)))
	if !(kS <= 1073741823) {
		Y = cs
		ct = b + 488
		goto A
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kT
	kU = b + 488
	if kT == 0 {
		kX = cs
		kY = kU
		kZ = K
		goto bH
	}
	Y = cs
	ct = kU
	goto A
eO:
	zm = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = c
	gr = 0
	d2 = m.Env.PyObject_VectorcallMethod(m, zn, b+504, int32(-2147483646), gr)
	a = m.M
	if d2 == gr {
		x0 = gr
		goto bx
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < k6 {
		g = Y
		f = U
		goto k
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = k7
	if k7 != 0 {
		g = Y
		f = U
		goto k
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
	g = Y
	f = U
	goto k
bF:
	k5 = 0
	zl = m.Env.PyList_Append(m, c, U)
	a = m.M
	if k5 <= zl {
		g = Y
		f = U
		goto k
	}
	x0 = k5
	goto bx
em:
	k8 = 0
	k9 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if k8 <= k9 {
		la = k9
		goto en
	}
	h = g
	i = k8
	j = f
	k = 2119
	goto a
b:
	xZ = 0
	jG = G
	jH = xZ
	jI = H
	jJ = I
	jK = J
	jL = xZ
	goto bv
ew:
	jz = *(*int32)(unsafe.Add(a, uint32(b)+496))
	xB = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < xB {
		goto bK
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = xC
	if xC != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 0
	Ih = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[8])))
	xD = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < xD {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = xD + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = g
	Ii = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ch
	xE = m.Env.PyObject_VectorcallMethod(m, Ij, b+504, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = xE
	xF = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < xF {
		fJ = xE
		goto e4
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = xG
	if xG != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
e5:
	Ik = *(*int32)(unsafe.Add(a, uint32(b)+496))
	fJ = Ik
e4:
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = jA
	if fJ != 0 {
		goto e6
	}
	h = g
	i = jA
	j = f
	k = 2121
	goto a
eq:
	ls = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[0])))
	gw = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[10])))
	zM = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	cx = m.Env.X_PyDict_GetItem_KnownHash(m, zL, gw, zM)
	a = m.M
	if cx == 0 {
		goto e7
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lt {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = lt + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cx
	d4 = cx
e9:
	zQ = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[11])))
	zR = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(zR)+64))
	if lx == 0 {
		goto fa
	}
	zS = m.G1
	zT = m.Env.Py_EnterRecursiveCall(m, zS+12836)
	a = m.M
	if zT != 0 {
		goto ap
	}
	ly = 0
	gy = m.T0[lx].(func(*base.Module, int32, int32, int32) int32)(m, d4, lw, ly)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gy == ly {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gy
	ap = gy
fc:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+492))
	lA = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < lA {
		goto bL
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = lB
	if lB != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
bL:
	lC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = lC
	zY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zZ = m.G22
	if zY != zZ {
		goto fd
	}
	lD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lD <= d5 {
		goto bM
	}
	if d5 <= lD>>1 {
		goto bM
	}
	lE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lE {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = lE + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d5 + 1
	z0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(z0+d5<<2))) = ap
B:
	lJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lJ {
		goto bN
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lK
	if lK != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bN:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gC
	lL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+56))
	if lM == gC {
		goto ff
	}
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+4))
	if lN != 0 {
		goto fg
	}
ff:
	z4 = *(*int32)(unsafe.Add(a, uint32(lL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z4
	z5 = m.G1
	z6 = m.G26
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)))
	z8 = m.Env.PyErr_Format(m, z7, z5+62991, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	h = g
	i = gC
	j = f
	k = 2123
	goto a
ep:
	gs = 0
	ld = m.G5
	if o == ld {
		aH = ld
		by = gs
		goto o
	}
	zt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	zu = m.G15
	if zt != zu {
		goto fh
	}
	zv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if zv != 1 {
		aH = o
		by = gs
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, uint32(o)+16))
	gt = cu & 32
	le = int32(uint32(cu)>>2) & 7
	if le == 1 {
		goto fi
	}
	if le != 2 {
		goto fj
	}
	if gt == 0 {
		goto fk
	}
	if cu&64 != 0 {
		goto fl
	}
	lf = 28
fm:
	zw = int32(*(*uint16)(unsafe.Add(a, uint32(o+lf))))
	cv = zw
C:
	if cv != 60 {
		aH = o
		by = gs
		goto o
	}
	aH = o
	by = 1
	goto o
fh:
	lj = 0
	zE = m.Env.PyObject_RichCompare(m, o, lc, int32(3))
	a = m.M
	lk = Fn1191(m, zE)
	a = m.M
	if lk < lj {
		G = g
		H = f
		I = lb
		J = lj
		goto b
	}
	zF = *(*int32)(unsafe.Add(a, uint32(b)+492))
	aH = zF
	by = base.B2i32(lk == 0)
	goto o
fj:
	if gt == 0 {
		goto fn
	}
	if cu&64 != 0 {
		goto fo
	}
	lh = 28
fp:
	li = o + lh
fq:
	zD = *(*int32)(unsafe.Add(a, uint32(li)))
	cv = zD
	goto C
fk:
	zA = *(*int32)(unsafe.Add(a, uint32(o)+28))
	zB = int32(*(*uint16)(unsafe.Add(a, uint32(zA))))
	cv = zB
	goto C
fi:
	if gt == 0 {
		goto fr
	}
	if cu&64 != 0 {
		goto fs
	}
	lg = 28
ft:
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(o+lg))))
	cv = zx
	goto C
fl:
	lf = 20
	goto fm
fr:
	zy = *(*int32)(unsafe.Add(a, uint32(o)+28))
	zz = int32(*(*uint8)(unsafe.Add(a, uint32(zy))))
	cv = zz
	goto C
fs:
	lg = 20
	goto ft
fn:
	zC = *(*int32)(unsafe.Add(a, uint32(o)+28))
	li = zC
	goto fq
fo:
	lh = 20
	goto fp
er:
	lq = m.Env.PyErr_Occurred(m)
	a = m.M
	if lq == 0 {
		goto bO
	}
	zI = m.G8
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	zK = m.Env.PyErr_GivenExceptionMatches(m, lq, zJ)
	a = m.M
	if zK != 0 {
		goto fu
	}
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lr
	h = g
	i = lr
	j = f
	k = 2120
	goto a
bO:
	gv = Fn1012(m, gu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gv
	if gv != 0 {
		fF = gv
		goto et
	}
	h = g
	i = 0
	j = f
	k = 2120
	goto a
fu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bO
e7:
	lu = m.Env.PyErr_Occurred(m)
	a = m.M
	if lu == 0 {
		goto bP
	}
	zN = m.G8
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	zP = m.Env.PyErr_GivenExceptionMatches(m, lu, zO)
	a = m.M
	if zP != 0 {
		goto fv
	}
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = lv
	h = g
	i = lv
	j = f
	k = 2122
	goto a
bP:
	gx = Fn1012(m, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gx
	if gx != 0 {
		d4 = gx
		goto e9
	}
	h = g
	i = 0
	j = f
	k = 2122
	goto a
fv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bP
aq:
	h = g
	i = jx
	j = f
	k = 2122
	goto a
fa:
	gz = 0
	gA = m.Env.PyObject_Call(m, d4, lw, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gA
	if gA == gz {
		jx = gz
		goto aq
	}
	ap = gA
	goto fc
ap:
	lz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = lz
	h = g
	i = lz
	j = f
	k = 2122
	goto a
fb:
	zU = m.Env.PyErr_Occurred(m)
	a = m.M
	if zU != 0 {
		goto ap
	}
	zV = m.G1
	zW = m.G28
	zX = *(*int32)(unsafe.Add(a, uint32(zW)))
	m.Env.PyErr_SetString(m, zX, zV+47128)
	a = m.M
	goto ap
fd:
	z2 = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = c
	lG = 0
	d6 = m.Env.PyObject_VectorcallMethod(m, z3, b+504, int32(-2147483646), lG)
	a = m.M
	if d6 == lG {
		jx = lC
		goto aq
	}
	lH = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < lH {
		goto B
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = lI
	if lI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	goto B
bM:
	lF = 0
	z1 = m.Env.PyList_Append(m, c, ap)
	a = m.M
	if z1 < lF {
		jx = lF
		goto aq
	}
	goto B
fg:
	z9 = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[12])))
	l = m.T0[lN].(func(*base.Module, int32, int32) int32)(m, g, Aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = l
	if l == 0 {
		h = g
		i = 0
		j = f
		k = 2123
		goto a
	}
	lO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lO {
		goto bQ
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lP
	if lP != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bQ:
	L = b + 508
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	aI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Ab = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	gD = Ab
fw:
	a4 = *(*int32)(unsafe.Add(a, uint32(gD)))
	if a4 == 0 {
		goto fx
	}
	Ac = m.G5
	if a4 != Ac {
		goto fy
	}
fx:
	lQ = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	if lQ != 0 {
		gD = lQ
		goto fw
	}
	gE = 0
	a5 = gE
	E = gE
	N = gE
fz:
	lT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = lT
	lU = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[0])))
	gG = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[13])))
	Af = *(*int32)(unsafe.Add(a, uint32(gG)+12))
	cy = m.Env.X_PyDict_GetItem_KnownHash(m, Ae, gG, Af)
	a = m.M
	if cy == lT {
		goto fA
	}
	lV = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < lV {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = lV + 1
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = cy
	d7 = cy
fC:
	Aj = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	Ak = m.G32
	if Aj != Ak {
		d8 = -2147483647
		d9 = L
		goto ar
	}
	gI = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	lZ = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < lZ {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(gI))) = lZ + 1
fD:
	l1 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < l1 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = l1 + 1
fE:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gJ
	gL = 2
	gM = b + 504
	l2 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < l2 {
		d8 = gL
		d9 = gM
		goto ar
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = l3
	if l3 != 0 {
		d8 = gL
		d9 = gM
		goto ar
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
	d8 = gL
	d9 = gM
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = l
	Al = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = Al
	Am = *(*int32)(unsafe.Add(a, uint32(b)+496))
	n = Fn1001(m, Am, d9, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = n
	ea = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if ea == 0 {
		goto as
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < l4 {
		goto as
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = l5
	if l5 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
as:
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = l6
	gN = *(*int32)(unsafe.Add(a, uint32(b)+496))
	l7 = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < l7 {
		goto bR
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = l8
	if l8 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
bR:
	l9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = l9
	if n == l9 {
		Z = l6
		goto g
	}
	ma = *(*int32)(unsafe.Add(a, uint32(n)+4))
	An = m.G16
	if ma == An {
		goto fF
	}
	Ao = m.G22
	if ma != Ao {
		goto fG
	}
	mb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if mb != 2 {
		cz = mb
		goto bS
	}
	mc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(mc)))
	md = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < md {
		me = mc
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(gO))) = md + 1
	Ap = *(*int32)(unsafe.Add(a, uint32(n)+12))
	me = Ap
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(me)+4))
	mf = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < mf {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = mf + 1
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gP
bT:
	ml = *(*int32)(unsafe.Add(a, uint32(n)))
	if ml <= 1073741823 {
		goto fJ
	}
	cA = b + 488
D:
	mD = 0
	*(*int32)(unsafe.Add(a, uint32(cA))) = mD
	eb = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if f == mD {
		goto at
	}
	mE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mE {
		goto at
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mF
	if mF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(b)+492))
	mG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mG {
		goto bU
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mH
	if mH != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bU:
	mI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = mI
	if E == mI {
		goto au
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mJ {
		goto au
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mK
	if mK != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
au:
	if a5 == 0 {
		goto av
	}
	mL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < mL {
		goto av
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = mM
	if mM != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
av:
	if N == 0 {
		cV = ec
		cW = eb
		goto E
	}
	mN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < mN {
		cV = ec
		cW = eb
		goto E
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = mO
	if mO != 0 {
		d = ec
		e = eb
		goto bV
	}
	qw = ec
	qx = eb
fK:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	cV = qw
	cW = qx
E:
	d = cV
	e = cW
bV:
	Cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cz = m.G22
	if Cy != Cz {
		goto fL
	}
	qy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qy <= eO {
		goto bW
	}
	if eO <= qy>>1 {
		goto bW
	}
	qz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < qz {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = qz + 1
fM:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eO + 1
	CA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(CA+eO<<2))) = e
F:
	CE = m.G5
	CF = m.G34
	CG = m.G33
	qD = base.B2i32(d == CG) | (base.B2i32(d == CF) | base.B2i32(d == CE))
	if qD != 1 {
		goto fN
	}
	CH = m.G33
	qG = base.B2i32(d == CH)
fO:
	if qG == 0 {
		goto fP
	}
	eQ = 0
	t = Fn1176(m, d, eQ, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = t
	qH = 2138
	if t == eQ {
		G = d
		H = e
		I = qH
		J = eQ
		goto b
	}
	qI = 0
	CI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(CI)+uint32(_consts[14])))
	if t == qJ {
		cZ = qI
		goto G
	}
	CJ = m.G5
	if t != CJ {
		goto fQ
	}
	cZ = 1
G:
	qR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < qR {
		goto bX
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = qS
	if qS != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bX:
	if cZ == 0 {
		goto fR
	}
fP:
	CW = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[15])))
	CX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qU = *(*int32)(unsafe.Add(a, uint32(CX)+72))
	if qU == 0 {
		goto fS
	}
	CY = m.T0[qU].(func(*base.Module, int32, int32) int32)(m, c, qT)
	a = m.M
	hI = CY
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hI
	bd = 2139
	if hI == 0 {
		fG = d
		fH = e
		fI = bd
		goto al
	}
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = qV
	qW = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[0])))
	hJ = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[3])))
	C1 = *(*int32)(unsafe.Add(a, uint32(hJ)+12))
	c0 = m.Env.X_PyDict_GetItem_KnownHash(m, C0, hJ, C1)
	a = m.M
	if c0 == qV {
		goto fU
	}
	qX = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < qX {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = qX + 1
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = c0
	be = c0
fW:
	C5 = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[16])))
	C6 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	q1 = *(*int32)(unsafe.Add(a, uint32(C6)+72))
	if q1 == 0 {
		goto fX
	}
	C7 = m.T0[q1].(func(*base.Module, int32, int32) int32)(m, be, q0)
	a = m.M
	af = C7
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = af
	if af == 0 {
		fG = d
		fH = e
		fI = bd
		goto al
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < q2 {
		goto bY
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = q3
	if q3 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 0
	C9 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	Da = m.G32
	if C9 == Da {
		goto fZ
	}
	bf = af
	eR = -2147483647
	eS = L
aw:
	Db = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = Db
	Dc = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = Dd
	De = Fn1001(m, bf, eS, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = De
	eT = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if eT == 0 {
		goto ax
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < q8 {
		goto ax
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = q9
	if q9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
ax:
	ra = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ra
	rb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < rb {
		goto bZ
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = rc
	if rc != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bZ:
	rd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = rd
	bT = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if bT == rd {
		G = d
		H = e
		I = bd
		J = ra
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+488))
	Df = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Dg = m.G22
	if Df != Dg {
		goto f0
	}
	re = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if re <= eU {
		goto b0
	}
	if eU <= re>>1 {
		goto b0
	}
	rf = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < rf {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = rf + 1
f1:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = eU + 1
	Dh = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(Dh+eU<<2))) = bT
H:
	rj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < rj {
		goto b1
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = rk
	if rk != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(b)+492))
	rl = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < rl {
		goto b2
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = rm
	if rm != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
b2:
	rn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = rn
	if qD == rn {
		goto f2
	}
	Dl = m.G33
	w8 = base.B2i32(d == Dl)
f3:
	if w8 == 0 {
		aY = d
		goto ay
	}
	fB = 0
	z = Fn1176(m, d, fB, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = z
	w9 = 2144
	if z == fB {
		G = d
		H = e
		I = w9
		J = fB
		goto b
	}
	HM = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[18])))
	if z != xa {
		goto f4
	}
	cf = z
	fC = 1
az:
	xk = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < xk {
		goto b3
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = xl
	if xl != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
b3:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = jq
	if fC == jq {
		aY = d
		goto ay
	}
	H0 = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[10])))
	jr = Fn998(m, H1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = jr
	js = 2145
	if jr == 0 {
		G = d
		H = e
		I = js
		J = jq
		goto b
	}
	jt = 0
	H2 = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[19])))
	cg = Fn1008(m, jr, H3, jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cg
	if cg == jt {
		G = d
		H = e
		I = js
		J = jt
		goto b
	}
	ju = *(*int32)(unsafe.Add(a, uint32(b)+492))
	xm = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < xm {
		goto b4
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = xn
	if xn != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
b4:
	xo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = xo
	H4 = Fn1254(m, c, cg)
	a = m.M
	if H4 == -1 {
		G = d
		H = e
		I = js
		J = xo
		goto b
	}
	xp = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < xp {
		goto b5
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = xq
	if xq != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
b5:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = jv
	xr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	xs = *(*int32)(unsafe.Add(a, uint32(xr)+56))
	if xs == jv {
		goto f5
	}
	xt = *(*int32)(unsafe.Add(a, uint32(xs)+4))
	if xt != 0 {
		goto f6
	}
f5:
	H5 = *(*int32)(unsafe.Add(a, uint32(xr)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H5
	H6 = m.G1
	H7 = m.G26
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)))
	H9 = m.Env.PyErr_Format(m, H8, H6+62991, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	h = d
	i = jv
	j = e
	k = 2146
	goto a
fy:
	lR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lR {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = lR + 1
f7:
	gF = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < lS {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(gF))) = lS + 1
f8:
	Ad = m.Env.PyException_GetTraceback(m, a4)
	a = m.M
	a5 = a4
	E = gF
	N = Ad
	goto fz
l:
	mR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = mR
	ee = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if ee == mR {
		goto aA
	}
	mS = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < mS {
		goto aA
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = mT
	if mT != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
aA:
	mU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = mU
	ef = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if ef == mU {
		goto aB
	}
	mV = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < mV {
		goto aB
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = mW
	if mW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
aB:
	mX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mX
	eg = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if eg == mX {
		goto aC
	}
	mY = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < mY {
		goto aC
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = mZ
	if mZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
aC:
	m0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = m0
	if aq == m0 {
		goto aD
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < m1 {
		goto aD
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = m2
	if m2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aD:
	eh = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+88)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = eh
	if eh == cB {
		p = cB
		goto aE
	}
	bz = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bz
	m3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < m3 {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = m3 + 1
f9:
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ei
	if ei == 0 {
		p = bz
		goto aE
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < m4 {
		p = bz
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = m4 + 1
	p = bz
aE:
	m5 = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[0])))
	gV = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[3])))
	AF = *(*int32)(unsafe.Add(a, uint32(gV)+12))
	cC = m.Env.X_PyDict_GetItem_KnownHash(m, AE, gV, AF)
	a = m.M
	if cC == 0 {
		goto ga
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < m6 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = m6 + 1
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cC
	a6 = cC
gc:
	AJ = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[4])))
	AK = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	na = *(*int32)(unsafe.Add(a, uint32(AK)+72))
	if na == 0 {
		goto gd
	}
	AL = m.T0[na].(func(*base.Module, int32, int32) int32)(m, a6, m9)
	a = m.M
	q = AL
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = q
	if q == 0 {
		goto b6
	}
	nb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < nb {
		goto b7
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = nc
	if nc != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 0
	if p == q {
		ek = 1
		goto aF
	}
	AN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	AO = *(*int32)(unsafe.Add(a, uint32(AN)+84))
	if -1 < AO {
		goto aG
	}
	AP = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if AP&64 == 0 {
		goto aG
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(AQ)+84))
	if -1 < nd {
		goto b8
	}
	AR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if AR&64 == 0 {
		goto b8
	}
	ne = 1
	if p == q {
		cD = ne
		goto p
	}
	gX = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if gX == 0 {
		goto gf
	}
	nf = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	if 1 <= nf {
		goto gg
	}
	nj = 0
gh:
	ek = nj
aF:
	nr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nr {
		goto b9
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ns
	if ns != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
b9:
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = nt
	bB = *(*int32)(unsafe.Add(a, uint32(b)+496))
	el = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if el == nt {
		goto ca
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(el)+20))
	if A0 == bB {
		goto ca
	}
	A1 = m.Env.PyException_SetTraceback(m, el, bB)
	a = m.M
ca:
	em = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	*(*int32)(unsafe.Add(a, uint32(aI)+88)) = el
	if em == 0 {
		goto aH
	}
	nu = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < nu {
		goto aH
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = nv
	if nv != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
aH:
	if p == 0 {
		goto aI
	}
	nw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nw {
		goto aI
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = nx
	if nx != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aI:
	if bB == 0 {
		goto aJ
	}
	ny = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ny {
		goto aJ
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = nz
	if nz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aJ:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = en
	if ek != 0 {
		goto gi
	}
	bN = f
	bO = 2126
	bP = en
	bQ = 0
	bR = l
q:
	qo = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	eN = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = a5
	if eN == 0 {
		goto aK
	}
	qp = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < qp {
		goto aK
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = qq
	if qq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
aK:
	if E == 0 {
		goto aL
	}
	qr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < qr {
		goto aL
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = qs
	if qs != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aL:
	qt = 0
	if N == qt {
		goto aM
	}
	qu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < qu {
		goto aM
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = qv
	if qv != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aM:
	aZ = bR
	a0 = c
	ak = qt
	a1 = bN
	bv = bO
	al = 0
	am = bP
	an = bQ
	goto j
g:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+500))
	if ed == 0 {
		aq = Z
		goto l
	}
	mP = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < mP {
		aq = Z
		goto l
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = mQ
	if mQ != 0 {
		aq = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
	aq = Z
	goto l
fA:
	lW = m.Env.PyErr_Occurred(m)
	a = m.M
	if lW == 0 {
		goto cb
	}
	Ag = m.G8
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)))
	Ai = m.Env.PyErr_GivenExceptionMatches(m, lW, Ah)
	a = m.M
	if Ai != 0 {
		goto gj
	}
	lX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lX
	Z = lX
	goto g
cb:
	gH = Fn1012(m, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gH
	lY = 0
	if gH == lY {
		Z = lY
		goto g
	}
	d7 = gH
	goto fC
gj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cb
cc:
	m.Env.X_Py_Dealloc(m, mB)
	a = m.M
	cA = mC
	goto D
fJ:
	mz = ml + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mz
	mA = b + 488
	if mz != 0 {
		cA = mA
		goto D
	}
	mB = n
	mC = mA
	goto cc
fG:
	O = m.Env.PyObject_GetIter(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = O
	if O != 0 {
		goto gk
	}
	aq = n
	goto l
gl:
	gQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gQ
	mj = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < mj {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = mj + 1
gm:
	gR = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gR
	mk = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < mk {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = mk + 1
	goto bT
bS:
	if cz < 3 {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 2
	Aq = m.G1
	Ar = m.G39
	As = *(*int32)(unsafe.Add(a, uint32(Ar)))
	At = m.Env.PyErr_Format(m, As, Aq+98481, b+352)
	a = m.M
	Z = n
	goto g
fF:
	mg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if mg == 2 {
		goto gl
	}
	cz = mg
	goto bS
gn:
	if cz < 0 {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = cz
	mh = m.G1
	if cz == 1 {
		goto gq
	}
	mi = 26280
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = mh + mi
	Au = m.G39
	Av = *(*int32)(unsafe.Add(a, uint32(Au)))
	Aw = m.Env.PyErr_Format(m, Av, mh+49410, b+368)
	a = m.M
gp:
	Z = n
	goto g
gq:
	mi = 99017
	goto gr
gk:
	mm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mm {
		goto cd
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mn
	if mn != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cd:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gS
	Ax = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(Ax)+112))
	gU = m.T0[gT].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gU
	if gU == gS {
		mp = gS
		goto gs
	}
	mo = m.T0[gT].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = mo
	if mo != 0 {
		goto gt
	}
	mp = 1
gs:
	mq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mq {
		goto ce
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mr
	if mr != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ce:
	ms = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ms
	Ay = Fn1263(m)
	a = m.M
	if Ay != 0 {
		aq = ms
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = mp
	mt = m.G1
	if gU != 0 {
		goto gu
	}
	mu = 26280
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = mt + mu
	Az = m.G39
	AA = *(*int32)(unsafe.Add(a, uint32(Az)))
	AB = m.Env.PyErr_Format(m, AA, mt+49410, b+384)
	a = m.M
	Z = 0
	goto g
gt:
	mv = 0
	AC = m.T0[gT].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	AD = Fn1266(m, AC, 2)
	a = m.M
	if AD < mv {
		Z = mv
		goto g
	}
	mw = *(*int32)(unsafe.Add(a, uint32(O)))
	if mw <= 1073741823 {
		goto gw
	}
	cA = b + 500
	goto D
gu:
	mu = 99017
	goto gv
gw:
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mx
	my = b + 500
	if mx == 0 {
		mB = O
		mC = my
		goto cc
	}
	cA = my
	goto D
cf:
	bN = f
	bO = 2127
	bP = qn
	bQ = 0
	bR = l
	goto q
b6:
	qn = 0
	goto cf
ga:
	m7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m7 == 0 {
		goto cg
	}
	AG = m.G8
	AH = *(*int32)(unsafe.Add(a, uint32(AG)))
	AI = m.Env.PyErr_GivenExceptionMatches(m, m7, AH)
	a = m.M
	if AI != 0 {
		goto gx
	}
	m8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = m8
	qn = m8
	goto cf
cg:
	gW = Fn1012(m, gV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gW
	if gW == 0 {
		goto b6
	}
	a6 = gW
	goto gc
gx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cg
gd:
	AM = m.Env.PyObject_GetAttr(m, a6, m9)
	a = m.M
	q = AM
	goto ge
aG:
	AZ = m.Env.PyErr_GivenExceptionMatches(m, p, q)
	a = m.M
	ek = AZ
	goto aF
b8:
	if nd&67108864 == 0 {
		goto aG
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 1 <= g1 {
		goto gy
	}
	g7 = 0
ch:
	ek = g7
	goto aF
p:
	nj = cD
	goto gh
gf:
	g0 = p
gz:
	if g0 == 0 {
		goto gA
	}
	ni = *(*int32)(unsafe.Add(a, uint32(g0)+128))
	if ni != q {
		g0 = ni
		goto gz
	}
	cD = ne
	goto p
gg:
	gY = gX + 16
	gZ = nf + -1
gB:
	ng = *(*int32)(unsafe.Add(a, uint32(gY)))
	nh = base.B2i32(ng == q)
	if ng == q {
		cD = nh
		goto p
	}
	if gZ != 0 {
		gY = gY + 4
		gZ = gZ + -1
		goto gB
	}
	cD = nh
	goto p
gA:
	AS = m.G30
	cD = base.B2i32(q == AS)
	goto p
gy:
	g2 = q + 16
	nk = g1
gC:
	AT = *(*int32)(unsafe.Add(a, uint32(g2)))
	if p == AT {
		goto gD
	}
	nl = nk + -1
	if nl != 0 {
		g2 = g2 + 4
		nk = nl
		goto gC
	}
	g3 = 0
gE:
	bA = *(*int32)(unsafe.Add(a, uint32(q+16+g3<<2)))
	AU = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	AV = *(*int32)(unsafe.Add(a, uint32(AU)+84))
	if -1 < AV {
		goto r
	}
	AW = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+87)))
	if AW&64 == 0 {
		goto r
	}
	ej = 1
	if p == bA {
		cE = ej
		goto s
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if g4 == 0 {
		goto gF
	}
	nm = *(*int32)(unsafe.Add(a, uint32(g4)+8))
	if nm < 1 {
		goto r
	}
	g5 = g4 + 16
	nn = nm
gG:
	AX = *(*int32)(unsafe.Add(a, uint32(g5)))
	if AX == bA {
		cE = ej
		goto s
	}
	no = nn + -1
	if no == 0 {
		goto r
	}
	g5 = g5 + 4
	nn = no
	goto gG
gD:
	g7 = 1
	goto ch
s:
	g7 = cE
	goto ch
gH:
	cE = 0
	goto s
r:
	nq = g3 + 1
	if nq != g1 {
		g3 = nq
		goto gE
	}
	goto gH
gF:
	g6 = p
gI:
	if g6 == 0 {
		goto gJ
	}
	np = *(*int32)(unsafe.Add(a, uint32(g6)+128))
	if np != bA {
		g6 = np
		goto gI
	}
	cE = ej
	goto s
gJ:
	AY = m.G30
	if bA == AY {
		cE = ej
		goto s
	}
	goto r
gi:
	nA = m.G1
	Fn1009(m, nA+67761, 2126, nA+2354)
	a = m.M
	Fn1169(m, aI, b+496, b+492, b+488)
	a = m.M
	a7 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	A2 = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	g8 = A2
gK:
	a8 = *(*int32)(unsafe.Add(a, uint32(g8)))
	if a8 == 0 {
		goto gL
	}
	A3 = m.G5
	if a8 != A3 {
		goto gM
	}
gL:
	nB = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	if nB != 0 {
		g8 = nB
		goto gK
	}
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = g9
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = g9
	nE = g9
gN:
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = nF
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = nE
	nG = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[0])))
	hb = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[20])))
	A6 = *(*int32)(unsafe.Add(a, uint32(hb)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, A5, hb, A6)
	a = m.M
	if cF == nF {
		goto gO
	}
	nH = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < nH {
		ar = cF
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = nH + 1
	ar = cF
ci:
	Ba = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	Bb = m.G32
	if Ba == Bb {
		goto gP
	}
	cG = ar
	nO = 0
	nP = -2147483647
	nQ = L
gQ:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = nO
	Bc = Fn1001(m, cG, nQ, nP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = Bc
	ep = *(*int32)(unsafe.Add(a, uint32(b)+500))
	if ep == 0 {
		goto aN
	}
	nR = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < nR {
		goto aN
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = nS
	if nS != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
aN:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eq
	nT = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < nT {
		goto cj
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = nU
	if nU != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cj:
	bC = 2130
	B = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if B == 0 {
		V = f
		au = bC
		Q = l
		W = eq
		goto f
	}
	nV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Bd = m.G16
	if nV == Bd {
		goto gR
	}
	Be = m.G22
	if nV != Be {
		goto gS
	}
	nW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if nW != 2 {
		cH = nW
		goto ck
	}
	nX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(nX)))
	nY = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < nY {
		nZ = nX
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = nY + 1
	Bf = *(*int32)(unsafe.Add(a, uint32(B)+12))
	nZ = Bf
gT:
	er = *(*int32)(unsafe.Add(a, uint32(nZ)+4))
	n0 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < n0 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = n0 + 1
gU:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = er
	cJ = er
	cK = hd
cl:
	n6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if n6 <= 1073741823 {
		goto gV
	}
	as = cJ
	at = cK
	cM = b + 484
I:
	on = 0
	*(*int32)(unsafe.Add(a, uint32(cM))) = on
	if f == on {
		goto aO
	}
	oo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < oo {
		goto aO
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = op
	if op != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aO:
	oq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < oq {
		goto cm
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = or
	if or != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
cm:
	os = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = os
	Bu = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[15])))
	Bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ou = *(*int32)(unsafe.Add(a, uint32(Bv)+72))
	if ou == os {
		goto gW
	}
	Bw = m.T0[ou].(func(*base.Module, int32, int32) int32)(m, c, ot)
	a = m.M
	a9 = Bw
gX:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = a9
	et = 0
	if a9 == et {
		bG = et
		goto m
	}
	ov = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[0])))
	hh = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[3])))
	Bz = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, By, hh, Bz)
	a = m.M
	if cN == 0 {
		goto gY
	}
	ow = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ow {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = ow + 1
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cN
	ba = cN
g0:
	BD = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[21])))
	BE = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	oA = *(*int32)(unsafe.Add(a, uint32(BE)+72))
	if oA == 0 {
		goto g1
	}
	BF = m.T0[oA].(func(*base.Module, int32, int32) int32)(m, ba, oz)
	a = m.M
	aa = BF
g2:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aa
	if aa == 0 {
		bG = et
		goto m
	}
	oB = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < oB {
		goto cn
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = oC
	if oC != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
cn:
	oD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = oD
	BH = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	BI = m.G32
	if BH == BI {
		goto g3
	}
	aJ = oD
	bb = aa
	eu = L
	ev = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = aJ
	BJ = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = BK
	bF = Fn1001(m, bb, eu, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bF
	if aJ == 0 {
		goto aQ
	}
	oI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < oI {
		goto aQ
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = oJ
	if oJ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aQ:
	oK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < oK {
		goto co
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = oL
	if oL != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
co:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ew
	if bF == ew {
		bG = ew
		goto m
	}
	BL = Fn1254(m, a9, bF)
	a = m.M
	if BL == -1 {
		bG = ew
		goto m
	}
	oM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < oM {
		goto cp
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = oN
	if oN != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	oO = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < oO {
		goto cq
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = oP
	if oP != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cq:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cP
	BM = *(*int32)(unsafe.Add(a, uint32(b)+480))
	Fn975(m, BM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cP
	BN = *(*int32)(unsafe.Add(a, uint32(b)+476))
	Fn975(m, BN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = cP
	BO = *(*int32)(unsafe.Add(a, uint32(b)+472))
	Fn975(m, BO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cP
	ex = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if ex == cP {
		goto aR
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < oQ {
		goto aR
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = oR
	if oR != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
aR:
	oS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = oS
	ey = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if ey == oS {
		goto aS
	}
	oT = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < oT {
		goto aS
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = oU
	if oU != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
aS:
	oV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = oV
	ez = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if ez == oV {
		goto aT
	}
	oW = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < oW {
		goto aT
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = oX
	if oX != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
aT:
	oY = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	eA = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = a5
	oZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = oZ
	if eA == oZ {
		goto aU
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < o0 {
		goto aU
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = o1
	if o1 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
aU:
	if E == 0 {
		goto aV
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < o2 {
		goto aV
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = o3
	if o3 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aV:
	if N == 0 {
		cV = as
		cW = at
		goto E
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < o4 {
		cV = as
		cW = at
		goto E
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = o5
	if o5 == 0 {
		qw = as
		qx = at
		goto fK
	}
	d = as
	e = at
	goto bV
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = a8
	nC = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < nC {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = nC + 1
g4:
	ha = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ha
	nD = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < nD {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = nD + 1
g5:
	A4 = m.Env.PyException_GetTraceback(m, a8)
	a = m.M
	nE = A4
	goto gN
f:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+500))
	if eB == 0 {
		goto aW
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < o6 {
		goto aW
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = o7
	if o7 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
aW:
	o8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = o8
	eC = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if eC == o8 {
		goto aX
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < o9 {
		goto aX
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = pa
	if pa != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
aX:
	if W == 0 {
		goto aY
	}
	pb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < pb {
		goto aY
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = pc
	if pc != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aY:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if eD == 0 {
		goto aZ
	}
	pd = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < pd {
		goto aZ
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = pe
	if pe != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
aZ:
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = pf
	eE = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if eE == pf {
		goto a0
	}
	pg = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < pg {
		goto a0
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = ph
	if ph != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
a0:
	aK = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+88)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = aK
	if aK != 0 {
		goto g6
	}
	pi = 0
	av = pi
	r = pi
a1:
	pl = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[0])))
	hm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[3])))
	BQ = *(*int32)(unsafe.Add(a, uint32(hm)+12))
	cQ = m.Env.X_PyDict_GetItem_KnownHash(m, BP, hm, BQ)
	a = m.M
	if cQ == 0 {
		goto g7
	}
	pm = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < pm {
		aw = cQ
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = pm + 1
	aw = cQ
cr:
	BU = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[4])))
	BV = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	pq = *(*int32)(unsafe.Add(a, uint32(BV)+72))
	if pq == 0 {
		goto g8
	}
	BW = m.T0[pq].(func(*base.Module, int32, int32) int32)(m, aw, pp)
	a = m.M
	s = BW
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = s
	if s != 0 {
		goto ha
	}
	ac = 2133
	ad = 0
	ae = aw
n:
	qg = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	eK = *(*int32)(unsafe.Add(a, uint32(qg)))
	Cx = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(qg))) = Cx
	eL = *(*int32)(unsafe.Add(a, uint32(b)+472))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if eK == 0 {
		goto a2
	}
	qh = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < qh {
		goto a2
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = qi
	if qi != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
a2:
	if eM == 0 {
		goto a3
	}
	qj = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < qj {
		goto a3
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = qk
	if qk != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
a3:
	if eL == 0 {
		bN = V
		bO = ac
		bP = ad
		bQ = ae
		bR = Q
		goto q
	}
	ql = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < ql {
		bN = V
		bO = ac
		bP = ad
		bQ = ae
		bR = Q
		goto q
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = qm
	if qm != 0 {
		bN = V
		bO = ac
		bP = ad
		bQ = ae
		bR = Q
		goto q
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
	bN = V
	bO = ac
	bP = ad
	bQ = ae
	bR = Q
	goto q
cs:
	V = f
	au = 2130
	Q = l
	W = 0
	goto f
gO:
	nI = m.Env.PyErr_Occurred(m)
	a = m.M
	if nI == 0 {
		goto hb
	}
	A7 = m.G8
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	A9 = m.Env.PyErr_GivenExceptionMatches(m, nI, A8)
	a = m.M
	if A9 == 0 {
		goto cs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hb:
	nJ = Fn1012(m, hb)
	a = m.M
	if nJ == 0 {
		goto cs
	}
	ar = nJ
	goto ci
gP:
	eo = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eo
	hc = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	nK = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < nK {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = nK + 1
hc:
	nL = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < nL {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = nL + 1
hd:
	nM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < nM {
		goto ct
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = nN
	if nN != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ct:
	cG = hc
	nO = eo
	nP = 2
	nQ = b + 504
	goto gQ
a4:
	V = f
	au = bC
	Q = l
	W = bD
	goto f
cu:
	m.Env.X_Py_Dealloc(m, om)
	a = m.M
	as = oj
	at = ok
	cM = ol
	goto I
gV:
	oh = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = oh
	oi = b + 484
	if oh != 0 {
		as = cJ
		at = cK
		cM = oi
		goto I
	}
	oj = cJ
	ok = cK
	ol = oi
	om = B
	goto cu
gS:
	P = m.Env.PyObject_GetIter(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = P
	if P == 0 {
		V = f
		au = bC
		Q = l
		W = eq
		goto f
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < n7 {
		goto cv
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = n8
	if n8 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cv:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hf
	Bn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(Bn)+112))
	bD = m.T0[hg].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if bD == hf {
		n9 = hf
		goto he
	}
	cL = m.T0[hg].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cL
	if cL != 0 {
		goto hf
	}
	n9 = 1
he:
	oa = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < oa {
		goto cw
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ob
	if ob != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 0
	Bo = Fn1263(m)
	a = m.M
	if Bo != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = n9
	oc = m.G1
	if bD != 0 {
		goto hg
	}
	od = 26280
hh:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = oc + od
	Bp = m.G39
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)))
	Br = m.Env.PyErr_Format(m, Bq, oc+49410, b+336)
	a = m.M
	goto a4
hi:
	es = *(*int32)(unsafe.Add(a, uint32(B)+16))
	n4 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < n4 {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = n4 + 1
hj:
	cI = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cI
	n5 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < n5 {
		cJ = cI
		cK = es
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = n5 + 1
	cJ = cI
	cK = es
	goto cl
ck:
	if cH < 3 {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 2
	Bg = m.G1
	Bh = m.G39
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh)))
	Bj = m.Env.PyErr_Format(m, Bi, Bg+98481, b+304)
	a = m.M
	V = f
	au = bC
	Q = l
	W = eq
	goto f
gR:
	n1 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if n1 == 2 {
		goto hi
	}
	cH = n1
	goto ck
hk:
	he = 0
	if cH < he {
		V = f
		au = bC
		Q = l
		W = he
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cH
	n2 = m.G1
	if cH == 1 {
		goto hl
	}
	n3 = 26280
hm:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n2 + n3
	Bk = m.G39
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	Bm = m.Env.PyErr_Format(m, Bl, n2+49410, b+320)
	a = m.M
	V = f
	au = bC
	Q = l
	W = he
	goto f
hl:
	n3 = 99017
	goto hm
hf:
	Bs = m.T0[hg].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	Bt = Fn1266(m, Bs, 2)
	a = m.M
	if Bt < 0 {
		goto a4
	}
	oe = *(*int32)(unsafe.Add(a, uint32(P)))
	if oe <= 1073741823 {
		goto hn
	}
	as = cL
	at = bD
	cM = b + 468
	goto I
hg:
	od = 99017
	goto hh
hn:
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = of
	og = b + 468
	if of == 0 {
		oj = cL
		ok = bD
		ol = og
		om = P
		goto cu
	}
	as = cL
	at = bD
	cM = og
	goto I
gW:
	Bx = m.Env.PyObject_GetAttr(m, c, ot)
	a = m.M
	a9 = Bx
	goto gX
m:
	V = at
	au = 2131
	Q = as
	W = bG
	goto f
gY:
	ox = m.Env.PyErr_Occurred(m)
	a = m.M
	if ox == 0 {
		goto cx
	}
	BA = m.G8
	BB = *(*int32)(unsafe.Add(a, uint32(BA)))
	BC = m.Env.PyErr_GivenExceptionMatches(m, ox, BB)
	a = m.M
	if BC != 0 {
		goto ho
	}
	oy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = oy
	bG = oy
	goto m
cx:
	hi = Fn1012(m, hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hi
	if hi == 0 {
		bG = et
		goto m
	}
	ba = hi
	goto g0
ho:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cx
g1:
	BG = m.Env.PyObject_GetAttr(m, ba, oz)
	a = m.M
	aa = BG
	goto g2
g3:
	bE = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	oE = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < oE {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = oE + 1
hp:
	oF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < oF {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = oF + 1
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bE
	hj = 2
	hk = b + 504
	oG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < oG {
		aJ = cO
		bb = bE
		eu = hk
		ev = hj
		goto aP
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = oH
	if oH != 0 {
		aJ = cO
		bb = bE
		eu = hk
		ev = hj
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	aJ = cO
	bb = bE
	eu = hk
	ev = hj
	goto aP
g6:
	bH = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bH
	pj = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < pj {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = pj + 1
hr:
	bI = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bI
	if bI == 0 {
		av = 0
		r = bH
		goto a1
	}
	pk = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < pk {
		av = bI
		r = bH
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = pk + 1
	av = bI
	r = bH
	goto a1
a5:
	ac = hE
	ad = hF
	ae = 0
	goto n
cy:
	hE = 2133
	hF = 0
	goto a5
g7:
	pn = m.Env.PyErr_Occurred(m)
	a = m.M
	if pn == 0 {
		goto hs
	}
	BR = m.G8
	BS = *(*int32)(unsafe.Add(a, uint32(BR)))
	BT = m.Env.PyErr_GivenExceptionMatches(m, pn, BS)
	a = m.M
	if BT == 0 {
		goto cy
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hs:
	po = Fn1012(m, hm)
	a = m.M
	if po == 0 {
		goto cy
	}
	aw = po
	goto cr
g8:
	BX = m.Env.PyObject_GetAttr(m, aw, pp)
	a = m.M
	s = BX
	goto g9
ha:
	pr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < pr {
		goto cz
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ps
	if ps != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cz:
	if r == s {
		eG = 1
		goto a6
	}
	BY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)+84))
	if -1 < BZ {
		goto a7
	}
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if B0&64 == 0 {
		goto a7
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(B1)+84))
	if -1 < pt {
		goto cA
	}
	B2 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if B2&64 == 0 {
		goto cA
	}
	pu = 1
	if r == s {
		cR = pu
		goto t
	}
	hn = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if hn == 0 {
		goto ht
	}
	pv = *(*int32)(unsafe.Add(a, uint32(hn)+8))
	if 1 <= pv {
		goto hu
	}
	pz = 0
hv:
	eG = pz
a6:
	pH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < pH {
		goto cB
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = pI
	if pI != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cB:
	pJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = pJ
	if aK == pJ {
		goto cC
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if Cb == av {
		goto cC
	}
	Cc = m.Env.PyException_SetTraceback(m, aK, av)
	a = m.M
cC:
	eH = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	*(*int32)(unsafe.Add(a, uint32(a7)+88)) = aK
	if eH == 0 {
		goto a8
	}
	pK = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < pK {
		goto a8
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = pL
	if pL != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
a8:
	if r == 0 {
		goto a9
	}
	pM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pM {
		goto a9
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = pN
	if pN != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a9:
	if av == 0 {
		goto ba
	}
	pO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < pO {
		goto ba
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = pP
	if pP != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ba:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bK
	if eG != 0 {
		goto hw
	}
	ac = au
	ad = 0
	ae = bK
	goto n
a7:
	Ca = m.Env.PyErr_GivenExceptionMatches(m, r, s)
	a = m.M
	eG = Ca
	goto a6
cA:
	if pt&67108864 == 0 {
		goto a7
	}
	hr = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if 1 <= hr {
		goto hx
	}
	hx = 0
cD:
	eG = hx
	goto a6
t:
	pz = cR
	goto hv
ht:
	hq = r
hy:
	if hq == 0 {
		goto hz
	}
	py = *(*int32)(unsafe.Add(a, uint32(hq)+128))
	if py != s {
		hq = py
		goto hy
	}
	cR = pu
	goto t
hu:
	ho = hn + 16
	hp = pv + -1
hA:
	pw = *(*int32)(unsafe.Add(a, uint32(ho)))
	px = base.B2i32(pw == s)
	if pw == s {
		cR = px
		goto t
	}
	if hp != 0 {
		ho = ho + 4
		hp = hp + -1
		goto hA
	}
	cR = px
	goto t
hz:
	B3 = m.G30
	cR = base.B2i32(s == B3)
	goto t
hx:
	hs = s + 16
	pA = hr
hB:
	B4 = *(*int32)(unsafe.Add(a, uint32(hs)))
	if r == B4 {
		goto hC
	}
	pB = pA + -1
	if pB != 0 {
		hs = hs + 4
		pA = pB
		goto hB
	}
	ht = 0
hD:
	bJ = *(*int32)(unsafe.Add(a, uint32(s+16+ht<<2)))
	B5 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)+84))
	if -1 < B6 {
		goto u
	}
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+87)))
	if B7&64 == 0 {
		goto u
	}
	eF = 1
	if r == bJ {
		cS = eF
		goto v
	}
	hu = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if hu == 0 {
		goto hE
	}
	pC = *(*int32)(unsafe.Add(a, uint32(hu)+8))
	if pC < 1 {
		goto u
	}
	hv = hu + 16
	pD = pC
hF:
	B8 = *(*int32)(unsafe.Add(a, uint32(hv)))
	if B8 == bJ {
		cS = eF
		goto v
	}
	pE = pD + -1
	if pE == 0 {
		goto u
	}
	hv = hv + 4
	pD = pE
	goto hF
hC:
	hx = 1
	goto cD
v:
	hx = cS
	goto cD
hG:
	cS = 0
	goto v
u:
	pG = ht + 1
	if pG != hr {
		ht = pG
		goto hD
	}
	goto hG
hE:
	hw = r
hH:
	if hw == 0 {
		goto hI
	}
	pF = *(*int32)(unsafe.Add(a, uint32(hw)+128))
	if pF != bJ {
		hw = pF
		goto hH
	}
	cS = eF
	goto v
hI:
	B9 = m.G30
	if bJ == B9 {
		cS = eF
		goto v
	}
	goto u
hw:
	eI = m.G1
	Fn1009(m, eI+67761, au, eI+2354)
	a = m.M
	Fn1169(m, a7, b+464, b+484, b+500)
	a = m.M
	Cd = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[0])))
	hy = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[3])))
	Ce = *(*int32)(unsafe.Add(a, uint32(hy)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, Cd, hy, Ce)
	a = m.M
	if cT == 0 {
		goto hJ
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < pQ {
		ax = cT
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = pQ + 1
	ax = cT
cE:
	Ci = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[4])))
	Cj = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	pU = *(*int32)(unsafe.Add(a, uint32(Cj)+72))
	if pU == 0 {
		goto hK
	}
	Ck = m.T0[pU].(func(*base.Module, int32, int32) int32)(m, ax, pT)
	a = m.M
	ab = Ck
hL:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ab
	hz = 2134
	if ab == 0 {
		ac = hz
		ad = ax
		ae = bK
		goto n
	}
	pV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < pV {
		goto cF
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = pW
	if pW != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
cF:
	Cm = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bc
	pX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pX {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = pX + 1
hM:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = Q
	Cn = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bc
	hA = 0
	aL = m.Env.PyObject_VectorcallMethod(m, Co, b+504, int32(-2147483646), hA)
	a = m.M
	pY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pY {
		goto cG
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = pZ
	if pZ != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 0
	if aL != 0 {
		goto hN
	}
	ac = 2136
	ad = 0
	ae = hA
	goto n
cH:
	ac = 2134
	ad = 0
	ae = bK
	goto n
hJ:
	pR = m.Env.PyErr_Occurred(m)
	a = m.M
	if pR == 0 {
		goto hO
	}
	Cf = m.G8
	Cg = *(*int32)(unsafe.Add(a, uint32(Cf)))
	Ch = m.Env.PyErr_GivenExceptionMatches(m, pR, Cg)
	a = m.M
	if Ch == 0 {
		goto cH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hO:
	pS = Fn1012(m, hy)
	a = m.M
	if pS == 0 {
		goto cH
	}
	ax = pS
	goto cE
hK:
	Cl = m.Env.PyObject_GetAttr(m, ax, pT)
	a = m.M
	ab = Cl
	goto hL
hN:
	p0 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	Cp = m.G15
	if p0 == Cp {
		goto hP
	}
	Cq = m.G5
	if aL != Cq {
		p1 = m.G1
		Cr = *(*int32)(unsafe.Add(a, uint32(p0)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = p1 + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = Cr
		Cs = m.G26
		Ct = *(*int32)(unsafe.Add(a, uint32(Cs)))
		Cu = m.Env.PyErr_Format(m, Ct, p1+26051, b+32)
		a = m.M
		ac = 2136
		ad = aL
		ae = hA
		goto n
	}
hP:
	Cv = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	Cw = m.G32
	if Cv == Cw {
		goto hQ
	}
	cU = ab
	bL = 0
	p6 = -2147483647
	p7 = L
hR:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bL
	bM = Fn1001(m, cU, p7, p6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bM
	if bL == 0 {
		goto bb
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < p8 {
		goto bb
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = p9
	if p9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bb:
	qa = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < qa {
		goto cI
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = qb
	if qb != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cI:
	qc = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < qc {
		goto cJ
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = qd
	if qd != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
cJ:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = hC
	if bM == hC {
		hE = hz
		hF = hC
		goto a5
	}
	hD = 0
	Fn1044(m, bM, hD, hD)
	a = m.M
	qe = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < qe {
		goto cK
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = qf
	if qf != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 0
	hE = hz
	hF = hD
	goto a5
hQ:
	eJ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	p2 = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < p2 {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = p2 + 1
hS:
	p3 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < p3 {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = p3 + 1
hT:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = eJ
	p4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < p4 {
		goto cL
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = p5
	if p5 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cL:
	cU = eJ
	bL = hB
	p6 = 2
	p7 = b + 504
	goto hR
cM:
	h = d
	i = xy
	j = e
	k = 2137
	goto a
fL:
	CC = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = c
	hG = 0
	eP = m.Env.PyObject_VectorcallMethod(m, CD, b+504, int32(-2147483646), hG)
	a = m.M
	if eP == hG {
		xy = hG
		goto cM
	}
	qB = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < qB {
		goto F
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = qC
	if qC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
	goto F
bW:
	qA = 0
	CB = m.Env.PyList_Append(m, c, e)
	a = m.M
	if qA <= CB {
		goto F
	}
	xy = qA
	goto cM
fN:
	qE = 0
	qF = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if qE <= qF {
		qG = qF
		goto fO
	}
	h = d
	i = qE
	j = e
	k = 2138
	goto a
fR:
	rq = m.G1
	Dm = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[0])))
	hQ = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[10])))
	Dn = *(*int32)(unsafe.Add(a, uint32(hQ)+12))
	c1 = m.Env.X_PyDict_GetItem_KnownHash(m, Dm, hQ, Dn)
	a = m.M
	if c1 == 0 {
		goto hU
	}
	rr = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < rr {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = rr + 1
hV:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = c1
	bg = c1
hW:
	Dr = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[24])))
	Ds = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	rv = *(*int32)(unsafe.Add(a, uint32(Ds)+64))
	if rv == 0 {
		goto hX
	}
	Dt = m.G1
	Du = m.Env.Py_EnterRecursiveCall(m, Dt+12836)
	a = m.M
	if Du != 0 {
		goto bc
	}
	rw = 0
	rx = m.T0[rv].(func(*base.Module, int32, int32, int32) int32)(m, bg, ru, rw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if rx == rw {
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = rx
hZ:
	rA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < rA {
		goto cN
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = rB
	if rB != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cN:
	rC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = rC
	Dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DA = m.G22
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if Dz != DA {
		goto h0
	}
	rD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if rD <= eW {
		goto cO
	}
	if eW <= rD>>1 {
		goto cO
	}
	rE = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < rE {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = rE + 1
h1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eW + 1
	DB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(DB+eW<<2))) = c2
J:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+492))
	rJ = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < rJ {
		goto cP
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = rK
	if rK != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
cP:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hU
	rL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+56))
	if rM == hU {
		goto h2
	}
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+4))
	if rN != 0 {
		goto h3
	}
h2:
	DF = *(*int32)(unsafe.Add(a, uint32(rL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = DF
	DG = m.G1
	DH = m.G26
	DI = *(*int32)(unsafe.Add(a, uint32(DH)))
	DJ = m.Env.PyErr_Format(m, DI, DG+62991, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	h = d
	i = hU
	j = e
	k = 2149
	goto a
fQ:
	CK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	CL = m.G15
	if CK != CL {
		goto h4
	}
	CM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if CM != 1 {
		goto h5
	}
	cX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	hH = cX & 32
	qK = int32(uint32(cX)>>2) & 7
	if qK == 1 {
		goto h6
	}
	if qK != 2 {
		goto h7
	}
	if hH == 0 {
		goto h8
	}
	if cX&64 != 0 {
		goto h9
	}
	qL = 28
ia:
	CN = int32(*(*uint16)(unsafe.Add(a, uint32(t+qL))))
	cY = CN
K:
	if cY == 64 {
		cZ = qI
		goto G
	}
h5:
	cZ = 1
	goto G
h4:
	qP = 0
	CV = m.Env.PyObject_RichCompare(m, t, qJ, int32(3))
	a = m.M
	qQ = Fn1191(m, CV)
	a = m.M
	if qQ < qP {
		G = d
		H = e
		I = qH
		J = qP
		goto b
	}
	cZ = qQ
	goto G
h7:
	if hH == 0 {
		goto ib
	}
	if cX&64 != 0 {
		goto ic
	}
	qN = 28
id:
	qO = t + qN
ie:
	CU = *(*int32)(unsafe.Add(a, uint32(qO)))
	cY = CU
	goto K
h8:
	CR = *(*int32)(unsafe.Add(a, uint32(t)+28))
	CS = int32(*(*uint16)(unsafe.Add(a, uint32(CR))))
	cY = CS
	goto K
h6:
	if hH == 0 {
		goto ig
	}
	if cX&64 != 0 {
		goto ih
	}
	qM = 28
ii:
	CO = int32(*(*uint8)(unsafe.Add(a, uint32(t+qM))))
	cY = CO
	goto K
h9:
	qL = 20
	goto ia
ig:
	CP = *(*int32)(unsafe.Add(a, uint32(t)+28))
	CQ = int32(*(*uint8)(unsafe.Add(a, uint32(CP))))
	cY = CQ
	goto K
ih:
	qM = 20
	goto ii
ib:
	CT = *(*int32)(unsafe.Add(a, uint32(t)+28))
	qO = CT
	goto ie
ic:
	qN = 20
	goto id
fS:
	CZ = m.Env.PyObject_GetAttr(m, c, qT)
	a = m.M
	hI = CZ
	goto fT
fU:
	qY = m.Env.PyErr_Occurred(m)
	a = m.M
	if qY == 0 {
		goto cQ
	}
	C2 = m.G8
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)))
	C4 = m.Env.PyErr_GivenExceptionMatches(m, qY, C3)
	a = m.M
	if C4 != 0 {
		goto ij
	}
	qZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = qZ
	h = d
	i = qZ
	j = e
	k = bd
	goto a
cQ:
	hK = Fn1012(m, hJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hK
	if hK == 0 {
		fG = d
		fH = e
		fI = bd
		goto al
	}
	be = hK
	goto fW
ij:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cQ
fX:
	C8 = m.Env.PyObject_GetAttr(m, be, q0)
	a = m.M
	af = C8
	goto fY
fZ:
	hL = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hL
	bS = *(*int32)(unsafe.Add(a, uint32(af)+8))
	q4 = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < q4 {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = q4 + 1
ik:
	q5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < q5 {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = q5 + 1
il:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bS
	hM = 2
	hN = b + 504
	q6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < q6 {
		bf = bS
		eR = hM
		eS = hN
		goto aw
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = q7
	if q7 != 0 {
		bf = bS
		eR = hM
		eS = hN
		goto aw
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	bf = bS
	eR = hM
	eS = hN
	goto aw
f0:
	Dj = m.G1
	Dk = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ag
	hO = 0
	eV = m.Env.PyObject_VectorcallMethod(m, Dk, b+504, int32(-2147483646), hO)
	a = m.M
	if eV == hO {
		G = d
		H = e
		I = bd
		J = hO
		goto b
	}
	rh = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < rh {
		goto H
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = ri
	if ri != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
	goto H
b0:
	rg = 0
	Di = m.Env.PyList_Append(m, ag, bT)
	a = m.M
	if Di < rg {
		G = d
		H = e
		I = bd
		J = rg
		goto b
	}
	goto H
f2:
	ro = 0
	rp = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ro <= rp {
		w8 = rp
		goto f3
	}
	h = d
	i = ro
	j = e
	k = 2144
	goto a
hU:
	rs = m.Env.PyErr_Occurred(m)
	a = m.M
	if rs == 0 {
		goto cR
	}
	Do = m.G8
	Dp = *(*int32)(unsafe.Add(a, uint32(Do)))
	Dq = m.Env.PyErr_GivenExceptionMatches(m, rs, Dp)
	a = m.M
	if Dq != 0 {
		goto im
	}
	rt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = rt
	h = d
	i = rt
	j = e
	k = 2148
	goto a
cR:
	hR = Fn1012(m, hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hR
	if hR != 0 {
		bg = hR
		goto hW
	}
	h = d
	i = 0
	j = e
	k = 2148
	goto a
im:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cR
bd:
	h = d
	i = jo
	j = e
	k = 2148
	goto a
hX:
	hS = 0
	rz = m.Env.PyObject_Call(m, bg, ru, hS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = rz
	if rz == hS {
		jo = hS
		goto bd
	}
	goto hZ
bc:
	ry = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ry
	h = d
	i = ry
	j = e
	k = 2148
	goto a
hY:
	Dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dv != 0 {
		goto bc
	}
	Dw = m.G1
	Dx = m.G28
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)))
	m.Env.PyErr_SetString(m, Dy, Dw+47128)
	a = m.M
	goto bc
h0:
	DD = m.G1
	DE = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = c
	rG = 0
	eX = m.Env.PyObject_VectorcallMethod(m, DE, b+504, int32(-2147483646), rG)
	a = m.M
	if eX == rG {
		jo = rC
		goto bd
	}
	rH = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < rH {
		goto J
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = rI
	if rI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	goto J
cO:
	rF = 0
	DC = m.Env.PyList_Append(m, c, c2)
	a = m.M
	if DC < rF {
		jo = rF
		goto bd
	}
	goto J
h3:
	DK = m.G1
	DL = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[12])))
	u = m.T0[rN].(func(*base.Module, int32, int32) int32)(m, d, DL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = u
	if u == 0 {
		h = d
		i = 0
		j = e
		k = 2149
		goto a
	}
	rO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < rO {
		goto cS
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = rP
	if rP != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	bh = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	DM = *(*int32)(unsafe.Add(a, uint32(bh)+92))
	hV = DM
in:
	bi = *(*int32)(unsafe.Add(a, uint32(hV)))
	if bi == 0 {
		goto io
	}
	DN = m.G5
	if bi != DN {
		goto ip
	}
io:
	rQ = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	if rQ != 0 {
		hV = rQ
		goto in
	}
	hW = 0
	eY = hW
	eZ = hW
	e0 = hW
iq:
	rT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = rT
	rU = m.G1
	DP = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[0])))
	hY = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[13])))
	DQ = *(*int32)(unsafe.Add(a, uint32(hY)+12))
	c3 = m.Env.X_PyDict_GetItem_KnownHash(m, DP, hY, DQ)
	a = m.M
	if c3 == rT {
		goto ir
	}
	rV = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < rV {
		goto is
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = rV + 1
is:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = c3
	aM = c3
it:
	DU = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	DV = m.G32
	if DU == DV {
		goto iu
	}
	c4 = aM
	bU = 0
	r1 = -2147483647
	r2 = L
iv:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bU
	DW = Fn1001(m, c4, r2, r1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = DW
	if bU == 0 {
		goto be
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < r3 {
		goto be
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = r4
	if r4 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
be:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = e3
	r5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < r5 {
		goto cT
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = r6
	if r6 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
cT:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if ay == 0 {
		ah = e3
		goto c
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	DX = m.G16
	if r7 == DX {
		goto iw
	}
	DY = m.G22
	if r7 != DY {
		goto ix
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if r8 != 2 {
		c5 = r8
		goto cU
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(r9)))
	sa = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < sa {
		sb = r9
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = sa + 1
	DZ = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	sb = DZ
iy:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = e4
	h0 = *(*int32)(unsafe.Add(a, uint32(sb)+4))
	sc = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < sc {
		goto iz
	}
	*(*int32)(unsafe.Add(a, uint32(h0))) = sc + 1
iz:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = h0
	c7 = e4
cV:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	si = *(*int32)(unsafe.Add(a, uint32(h3)))
	if si <= 1073741823 {
		goto iA
	}
	c8 = b + 492
	c9 = c7
L:
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	sB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < sB {
		goto cW
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = sC
	if sC != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	Eg = *(*int32)(unsafe.Add(a, uint32(b)+488))
	sD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < sD {
		goto cX
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = sE
	if sE != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	Fn975(m, e0)
	a = m.M
	Fn975(m, eY)
	a = m.M
	Fn975(m, eZ)
	a = m.M
	D = Eg
	aW = c9
iB:
	iN = 0
	Go = Fn1254(m, c, aW)
	a = m.M
	if Go != -1 {
		goto iC
	}
	dF = iN
	dG = 2165
	dH = 0
M:
	wY = 0
	aZ = D
	a0 = c
	ak = dF
	a1 = aW
	bv = dG
	al = dH
	am = wY
	an = wY
	goto j
ip:
	rR = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < rR {
		goto iD
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = rR + 1
iD:
	hX = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	rS = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < rS {
		goto iE
	}
	*(*int32)(unsafe.Add(a, uint32(hX))) = rS + 1
iE:
	DO = m.Env.PyException_GetTraceback(m, bi)
	a = m.M
	eY = bi
	eZ = DO
	e0 = hX
	goto iq
cY:
	Fn1268(m, bh, e0, eY, eZ)
	a = m.M
	jG = w2
	jH = w3
	jI = w4
	jJ = w5
	jK = w6
	jL = w7
	goto bv
cZ:
	w2 = u
	w3 = wZ
	w4 = e
	w5 = w0
	w6 = w1
	w7 = 0
	goto cY
c0:
	wZ = 0
	w0 = 2153
	w1 = C
	goto cZ
c:
	Eh = *(*int32)(unsafe.Add(a, uint32(b)+500))
	Fn975(m, Eh)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = C
	Fn975(m, ah)
	a = m.M
	Fn975(m, C)
	a = m.M
	Ei = *(*int32)(unsafe.Add(a, uint32(b)+496))
	Fn975(m, Ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = C
	Ej = *(*int32)(unsafe.Add(a, uint32(b)+468))
	Fn975(m, Ej)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = C
	Ek = *(*int32)(unsafe.Add(a, uint32(b)+464))
	Fn975(m, Ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = C
	Fn975(m, C)
	a = m.M
	El = *(*int32)(unsafe.Add(a, uint32(b)+460))
	Fn975(m, El)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = C
	Em = *(*int32)(unsafe.Add(a, uint32(b)+456))
	Fn975(m, Em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = C
	En = *(*int32)(unsafe.Add(a, uint32(b)+492))
	Fn975(m, En)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = C
	Eo = *(*int32)(unsafe.Add(a, uint32(b)+488))
	Fn975(m, Eo)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(bh)+88))
	*(*int32)(unsafe.Add(a, uint32(bh)+88)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = da
	if da == C {
		ia = C
		goto c1
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(da)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = h9
	sF = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < sF {
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = sF + 1
iF:
	db = *(*int32)(unsafe.Add(a, uint32(da)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = db
	sG = 0
	if db == sG {
		ia = sG
		goto c1
	}
	sH = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < sH {
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = sH + 1
iG:
	ia = db
c1:
	Ep = m.G1
	Eq = *(*int32)(unsafe.Add(a, uint32(Ep)+uint32(_consts[3])))
	dc = Fn998(m, Eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dc
	if dc == 0 {
		goto c0
	}
	Er = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[4])))
	Es = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(Es)+72))
	if sJ == 0 {
		goto iH
	}
	Et = m.T0[sJ].(func(*base.Module, int32, int32) int32)(m, dc, sI)
	a = m.M
	bj = Et
iI:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bj
	if bj == 0 {
		goto c0
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b)+496))
	sK = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < sK {
		goto c2
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = sL
	if sL != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
c2:
	sM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = sM
	Ev = *(*int32)(unsafe.Add(a, uint32(b)+492))
	Ew = Fn1033(m, Ev, bj)
	a = m.M
	sN = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < sN {
		goto c3
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = sO
	if sO != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
c3:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = e5
	Ex = *(*int32)(unsafe.Add(a, uint32(b)+492))
	Fn1034(m, bh, Ex, da, ia)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = e5
	if Ew != 0 {
		goto iJ
	}
	wZ = sM
	w0 = 2152
	w1 = 0
	goto cZ
ir:
	rW = m.Env.PyErr_Occurred(m)
	a = m.M
	if rW == 0 {
		goto c4
	}
	DR = m.G8
	DS = *(*int32)(unsafe.Add(a, uint32(DR)))
	DT = m.Env.PyErr_GivenExceptionMatches(m, rW, DS)
	a = m.M
	if DT != 0 {
		goto iK
	}
	ah = 0
	goto c
c4:
	hZ = Fn1012(m, hY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hZ
	if hZ != 0 {
		aM = hZ
		goto it
	}
	ah = 0
	goto c
iK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c4
iu:
	e1 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	rX = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < rX {
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = rX + 1
iL:
	rY = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < rY {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = rY + 1
iM:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = e2
	rZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < rZ {
		goto c5
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = r0
	if r0 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
c5:
	c4 = e2
	bU = e1
	r1 = 2
	r2 = b + 504
	goto iv
c6:
	m.Env.X_Py_Dealloc(m, sz)
	a = m.M
	c8 = sy
	c9 = sA
	goto L
iA:
	sw = si + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = sw
	sx = b + 492
	if sw != 0 {
		c8 = sx
		c9 = c7
		goto L
	}
	sy = sx
	sz = h3
	sA = c7
	goto c6
ix:
	sj = m.Env.PyObject_GetIter(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = sj
	if sj == 0 {
		ah = e3
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	sk = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < sk {
		goto c7
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = sl
	if sl != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
c7:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = h5
	sm = *(*int32)(unsafe.Add(a, uint32(b)+496))
	D7 = *(*int32)(unsafe.Add(a, uint32(sm)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(D7)+112))
	az = m.T0[h6].(func(*base.Module, int32) int32)(m, sm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = az
	if az == h5 {
		so = h5
		goto iN
	}
	D8 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	sn = m.T0[h6].(func(*base.Module, int32) int32)(m, D8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = sn
	if sn != 0 {
		goto iO
	}
	so = 1
iN:
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	sp = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < sp {
		goto c8
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = sq
	if sq != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 0
	D9 = Fn1263(m)
	a = m.M
	if D9 != 0 {
		ah = az
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = so
	sr = m.G1
	if az != 0 {
		goto iP
	}
	ss = 26280
iQ:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = sr + ss
	Ea = m.G39
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)))
	Ec = m.Env.PyErr_Format(m, Eb, sr+49410, b+288)
	a = m.M
	ah = az
	goto c
iR:
	c6 = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = c6
	sg = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < sg {
		goto iS
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = sg + 1
iS:
	h2 = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = h2
	sh = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < sh {
		c7 = c6
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(h2))) = sh + 1
	c7 = c6
	goto cV
cU:
	if c5 < 3 {
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 2
	D0 = m.G1
	D1 = m.G39
	D2 = *(*int32)(unsafe.Add(a, uint32(D1)))
	D3 = m.Env.PyErr_Format(m, D2, D0+98481, b+256)
	a = m.M
	ah = e3
	goto c
iw:
	sd = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if sd == 2 {
		goto iR
	}
	c5 = sd
	goto cU
iT:
	h1 = 0
	if c5 < h1 {
		ah = h1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c5
	se = m.G1
	if c5 == 1 {
		goto iU
	}
	sf = 26280
iV:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = se + sf
	D4 = m.G39
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)))
	D6 = m.Env.PyErr_Format(m, D5, se+49410, b+272)
	a = m.M
	ah = h1
	goto c
iU:
	sf = 99017
	goto iV
iO:
	Ed = *(*int32)(unsafe.Add(a, uint32(b)+496))
	Ee = m.T0[h6].(func(*base.Module, int32) int32)(m, Ed)
	a = m.M
	Ef = Fn1266(m, Ee, 2)
	a = m.M
	if Ef < 0 {
		ah = az
		goto c
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	st = *(*int32)(unsafe.Add(a, uint32(h8)))
	if st <= 1073741823 {
		goto iW
	}
	c8 = b + 496
	c9 = az
	goto L
iP:
	ss = 99017
	goto iQ
iW:
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = su
	sv = b + 496
	if su == 0 {
		sy = sv
		sz = h8
		sA = az
		goto c6
	}
	c8 = sv
	c9 = az
	goto L
iH:
	Eu = m.Env.PyObject_GetAttr(m, dc, sI)
	a = m.M
	bj = Eu
	goto iI
iJ:
	ic = m.G1
	Fn1009(m, ic+67761, 2152, ic+2354)
	a = m.M
	Fn1169(m, bh, b+484, b+488, b+492)
	a = m.M
	bk = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1272(m, bk, b+472, b+476, b+480)
	a = m.M
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dd
	Ey = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[25])))
	aN = Fn998(m, Ey)
	a = m.M
	if aN == dd {
		dj = dd
		dk = dd
		dl = dd
		goto N
	}
	Ez = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	EA = m.G32
	if Ez == EA {
		goto iX
	}
	e6 = -2147483647
	bl = aN
	e7 = L
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = u
	EB = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = EB
	v = Fn1001(m, bl, e7, e6)
	a = m.M
	EC = *(*int32)(unsafe.Add(a, uint32(b)+496))
	Fn975(m, EC)
	a = m.M
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = e8
	sT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < sT {
		goto c9
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = sU
	if sU != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
c9:
	if v != 0 {
		goto iY
	}
	sV = 0
	dj = sV
	dk = sV
	dl = e8
N:
	Fn975(m, dj)
	a = m.M
	EY = *(*int32)(unsafe.Add(a, uint32(b)+496))
	Fn975(m, EY)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = aP
	Fn975(m, dk)
	a = m.M
	Fn975(m, dl)
	a = m.M
	Fn975(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aP
	Fn975(m, aP)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(bk)+88))
	*(*int32)(unsafe.Add(a, uint32(bk)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fc
	if fc != 0 {
		goto iZ
	}
	tu = 0
	dm = tu
	fd = tu
bg:
	EZ = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[3])))
	aQ = Fn998(m, E0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = aQ
	tx = 0
	if aQ == tx {
		goto da
	}
	E1 = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[4])))
	E2 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	tz = *(*int32)(unsafe.Add(a, uint32(E2)+72))
	if tz == 0 {
		goto i0
	}
	E3 = m.T0[tz].(func(*base.Module, int32, int32) int32)(m, aQ, ty)
	a = m.M
	bm = E3
i1:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bm
	if bm == 0 {
		goto da
	}
	tA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < tA {
		goto db
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = tB
	if tB != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
db:
	tC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = tC
	E5 = Fn1033(m, dm, bm)
	a = m.M
	tD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < tD {
		goto dc
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = tE
	if tE != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
dc:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fe
	E6 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	Fn1034(m, bk, dm, E6, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fe
	if E5 != 0 {
		goto i2
	}
	u8 = tC
	u9 = 2155
	va = 0
i3:
	vb = u
	vc = u8
	vd = e
	ve = u9
	vf = va
	vg = 0
i4:
	Gi = *(*int32)(unsafe.Add(a, uint32(b)+472))
	Gj = *(*int32)(unsafe.Add(a, uint32(b)+476))
	Gk = *(*int32)(unsafe.Add(a, uint32(b)+480))
	Fn1268(m, bk, Gi, Gj, Gk)
	a = m.M
	w2 = vb
	w3 = vc
	w4 = vd
	w5 = ve
	w6 = vf
	w7 = vg
	goto cY
dd:
	Gl = *(*int32)(unsafe.Add(a, uint32(b)+484))
	Fn975(m, Gl)
	a = m.M
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = iM
	Gm = *(*int32)(unsafe.Add(a, uint32(b)+488))
	Fn975(m, Gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = iM
	Gn = *(*int32)(unsafe.Add(a, uint32(b)+492))
	Fn975(m, Gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = iM
	Fn1268(m, bh, e0, eY, eZ)
	a = m.M
	D = vh
	aW = vi
	goto iB
iX:
	id = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = id
	bV = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	sP = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < sP {
		goto i5
	}
	*(*int32)(unsafe.Add(a, uint32(id))) = sP + 1
i5:
	sQ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < sQ {
		goto i6
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = sQ + 1
i6:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bV
	ie = 2
	ig = b + 504
	sR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < sR {
		e6 = ie
		bl = bV
		e7 = ig
		goto bf
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = sS
	if sS != 0 {
		e6 = ie
		bl = bV
		e7 = ig
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	e6 = ie
	bl = bV
	e7 = ig
	goto bf
iY:
	sW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ED = m.G16
	if sW == ED {
		goto i7
	}
	EE = m.G22
	if sW != EE {
		goto i8
	}
	sX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if sX != 2 {
		de = sX
		goto de
	}
	sY = *(*int32)(unsafe.Add(a, uint32(v)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(sY)))
	sZ = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < sZ {
		s0 = sY
		goto i9
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = sZ + 1
	EF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	s0 = EF
i9:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = e9
	ih = *(*int32)(unsafe.Add(a, uint32(s0)+4))
	s1 = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < s1 {
		goto ja
	}
	*(*int32)(unsafe.Add(a, uint32(ih))) = s1 + 1
ja:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ih
	dg = e9
df:
	s7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if s7 <= 1073741823 {
		goto jb
	}
	dh = b + 500
	di = dg
O:
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	tq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < tq {
		goto dg
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = tr
	if tr != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 0
	EU = *(*int32)(unsafe.Add(a, uint32(b)+496))
	ts = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ts {
		goto dh
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = tt
	if tt != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
dh:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fa
	EV = *(*int32)(unsafe.Add(a, uint32(b)+472))
	Fn975(m, EV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = fa
	EW = *(*int32)(unsafe.Add(a, uint32(b)+476))
	Fn975(m, EW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = fa
	EX = *(*int32)(unsafe.Add(a, uint32(b)+480))
	Fn975(m, EX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fa
	vh = EU
	vi = di
	goto dd
P:
	dj = v
	dk = 0
	dl = fb
	goto N
di:
	m.Env.X_Py_Dealloc(m, tn)
	a = m.M
	dh = to
	di = tp
	goto O
jb:
	tl = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = tl
	tm = b + 500
	if tl != 0 {
		dh = tm
		di = dg
		goto O
	}
	tn = v
	to = tm
	tp = dg
	goto di
i8:
	R = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if R == 0 {
		fb = e8
		goto P
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < s8 {
		goto dj
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = s9
	if s9 != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
dj:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ik
	EN = *(*int32)(unsafe.Add(a, uint32(R)+4))
	il = *(*int32)(unsafe.Add(a, uint32(EN)+112))
	aO = m.T0[il].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aO
	if aO == ik {
		tb = ik
		goto jc
	}
	ta = m.T0[il].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ta
	if ta != 0 {
		goto jd
	}
	tb = 1
jc:
	tc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < tc {
		goto dk
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = td
	if td != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
dk:
	te = 0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = te
	EO = Fn1263(m)
	a = m.M
	if EO != 0 {
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = tb
	tf = m.G1
	if aO != 0 {
		goto jf
	}
	tg = 26280
jg:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = tf + tg
	EP = m.G39
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)))
	ER = m.Env.PyErr_Format(m, EQ, tf+49410, b+240)
	a = m.M
je:
	dj = 0
	dk = te
	dl = aO
	goto N
jh:
	df = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = df
	s5 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < s5 {
		goto ji
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = s5 + 1
ji:
	ij = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ij
	s6 = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < s6 {
		dg = df
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = s6 + 1
	dg = df
	goto df
de:
	if de < 3 {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	EG = m.G1
	EH = m.G39
	EI = *(*int32)(unsafe.Add(a, uint32(EH)))
	EJ = m.Env.PyErr_Format(m, EI, EG+98481, b+208)
	a = m.M
	fb = e8
	goto P
i7:
	s2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if s2 == 2 {
		goto jh
	}
	de = s2
	goto de
jj:
	ii = 0
	if de < ii {
		fb = ii
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = de
	s3 = m.G1
	if de == 1 {
		goto jk
	}
	s4 = 26280
jl:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = s3 + s4
	EK = m.G39
	EL = *(*int32)(unsafe.Add(a, uint32(EK)))
	EM = m.Env.PyErr_Format(m, EL, s3+49410, b+224)
	a = m.M
	fb = ii
	goto P
jk:
	s4 = 99017
	goto jl
jd:
	th = 0
	ES = m.T0[il].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	ET = Fn1266(m, ES, 2)
	a = m.M
	if ET < th {
		dj = th
		dk = R
		dl = aO
		goto N
	}
	ti = *(*int32)(unsafe.Add(a, uint32(R)))
	if ti <= 1073741823 {
		goto jm
	}
	dh = b + 468
	di = aO
	goto O
jf:
	tg = 99017
	goto jg
jm:
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = tj
	tk = b + 468
	if tj == 0 {
		tn = R
		to = tk
		tp = aO
		goto di
	}
	dh = tk
	di = aO
	goto O
iZ:
	bW = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bW
	tv = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < tv {
		goto jn
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = tv + 1
jn:
	bX = *(*int32)(unsafe.Add(a, uint32(fc)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bX
	if bX == 0 {
		dm = bW
		fd = 0
		goto bg
	}
	tw = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < tw {
		dm = bW
		fd = bX
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = tw + 1
	dm = bW
	fd = bX
	goto bg
da:
	u8 = 0
	u9 = 2156
	va = tx
	goto i3
i0:
	E4 = m.Env.PyObject_GetAttr(m, aQ, ty)
	a = m.M
	bm = E4
	goto i1
i2:
	im = m.G1
	Fn1009(m, im+67761, 2155, im+2354)
	a = m.M
	Fn1169(m, bk, b+464, b+496, b+500)
	a = m.M
	bY = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1272(m, bY, b+452, b+448, b+444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 0
	E7 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[26])))
	aR = Fn998(m, E7)
	a = m.M
	if aR != 0 {
		goto jo
	}
	b1 = 0
w:
	iA = b1
	iB = 0
dl:
	fn = u
	iC = e
	iD = iA
	iE = iB
	fo = 2158
dm:
	Fn975(m, iE)
	a = m.M
	FP = *(*int32)(unsafe.Add(a, uint32(b)+468))
	Fn975(m, FP)
	a = m.M
	Fn975(m, iD)
	a = m.M
	FQ = *(*int32)(unsafe.Add(a, uint32(b)+460))
	Fn975(m, FQ)
	a = m.M
	FR = *(*int32)(unsafe.Add(a, uint32(b)+456))
	Fn975(m, FR)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(bY)+88))
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(bY)+88)) = iF
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iF
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = iF
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ds
	if ds != 0 {
		goto jp
	}
	ux = 0
	dt = ux
	fp = ux
bh:
	iG = 0
	uA = 2161
	FS = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[3])))
	aT = Fn998(m, FT)
	a = m.M
	if aT == iG {
		u3 = iG
		u4 = uA
		goto dn
	}
	FU = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[4])))
	FV = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(FV)+72))
	if uC == 0 {
		goto jq
	}
	FW = m.T0[uC].(func(*base.Module, int32, int32) int32)(m, aT, uB)
	a = m.M
	b4 = FW
jr:
	if b4 != 0 {
		goto js
	}
	b5 = iG
	b6 = uA
	b7 = 0
	b8 = aT
x:
	Gf = *(*int32)(unsafe.Add(a, uint32(b)+452))
	Gg = *(*int32)(unsafe.Add(a, uint32(b)+448))
	Gh = *(*int32)(unsafe.Add(a, uint32(b)+444))
	Fn1268(m, bY, Gf, Gg, Gh)
	a = m.M
	vb = fn
	vc = b5
	vd = iC
	ve = b6
	vf = b7
	vg = b8
	goto i4
jo:
	E8 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	E9 = m.G32
	if E8 == E9 {
		goto jt
	}
	bn = aR
	ff = -2147483647
	dp = 0
	fg = L
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dp
	w = Fn1001(m, bn, fg, ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = w
	Fn975(m, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 0
	tJ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < tJ {
		goto do
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = tK
	if tK != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
do:
	fh = 0
	if w == fh {
		b1 = fh
		goto w
	}
	tL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Fa = m.G16
	if tL == Fa {
		goto ju
	}
	Fb = m.G22
	if tL != Fb {
		goto jv
	}
	tM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if tM != 2 {
		dq = tM
		goto dp
	}
	tN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ip = *(*int32)(unsafe.Add(a, uint32(tN)))
	tO = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < tO {
		tP = tN
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(ip))) = tO + 1
	Fc = *(*int32)(unsafe.Add(a, uint32(w)+12))
	tP = Fc
jw:
	iq = *(*int32)(unsafe.Add(a, uint32(tP)+4))
	tQ = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < tQ {
		goto jx
	}
	*(*int32)(unsafe.Add(a, uint32(iq))) = tQ + 1
jx:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iq
	it = ip
dq:
	tW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < tW {
		goto dr
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = tX
	if tX != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	bZ = it
bj:
	t6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t6 {
		goto ds
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t7
	if t7 != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ds:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+468))
	t8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < t8 {
		goto dt
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = t9
	if t9 != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
dt:
	ua = 0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ua
	Fo = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[15])))
	Fp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uc = *(*int32)(unsafe.Add(a, uint32(Fp)+72))
	if uc == ua {
		goto jy
	}
	Fq = m.T0[uc].(func(*base.Module, int32, int32) int32)(m, c, ub)
	a = m.M
	bp = Fq
jz:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bp
	fj = 0
	ud = 2159
	if bp == fj {
		fm = fj
		goto Q
	}
	Fs = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[3])))
	aS = Fn998(m, Ft)
	a = m.M
	if aS == 0 {
		fm = fj
		goto Q
	}
	Fu = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[21])))
	Fv = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	uf = *(*int32)(unsafe.Add(a, uint32(Fv)+72))
	if uf == 0 {
		goto jA
	}
	Fw = m.T0[uf].(func(*base.Module, int32, int32) int32)(m, aS, ue)
	a = m.M
	ai = Fw
jB:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ai
	if ai != 0 {
		goto jC
	}
	fn = ix
	iC = bZ
	iD = fj
	iE = aS
	fo = ud
	goto dm
jt:
	dn = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	do = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	tF = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < tF {
		goto jD
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = tF + 1
jD:
	tG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < tG {
		goto jE
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = tG + 1
jE:
	in = 2
	io = b + 504
	tH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < tH {
		bn = dn
		ff = in
		dp = do
		fg = io
		goto bi
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = tI
	if tI != 0 {
		bn = dn
		ff = in
		dp = do
		fg = io
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	bn = dn
	ff = in
	dp = do
	fg = io
	goto bi
du:
	iA = bo
	iB = uw
	goto dl
Q:
	fn = ix
	iC = bZ
	iD = fm
	iE = 0
	fo = ud
	goto dm
jF:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = t1
	uu = m.G1
	if bo != 0 {
		goto jG
	}
	uv = 26280
jH:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = uu + uv
	FM = m.G39
	FN = *(*int32)(unsafe.Add(a, uint32(FM)))
	FO = m.Env.PyErr_Format(m, FN, uu+49410, b+192)
	a = m.M
	iA = bo
	iB = iw
	goto dl
jv:
	S = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if S == 0 {
		b1 = fh
		goto w
	}
	tY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < tY {
		goto dv
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = tZ
	if tZ != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
dv:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = iu
	Fk = *(*int32)(unsafe.Add(a, uint32(S)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(Fk)+112))
	bo = m.T0[iv].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if bo == iu {
		t1 = iu
		goto jI
	}
	t0 = m.T0[iv].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = t0
	if t0 != 0 {
		goto jJ
	}
	t1 = 1
jI:
	t2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < t2 {
		goto dw
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = t3
	if t3 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
dw:
	iw = 0
	Fl = Fn1263(m)
	a = m.M
	if Fl == iw {
		goto jF
	}
	uw = iw
	goto du
jK:
	fi = *(*int32)(unsafe.Add(a, uint32(w)+16))
	tU = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < tU {
		goto jL
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = tU + 1
jL:
	is = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = is
	tV = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < tV {
		it = fi
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(is))) = tV + 1
	it = fi
	goto dq
dp:
	if dq < 3 {
		goto jM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	Fd = m.G1
	Fe = m.G39
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)))
	Fg = m.Env.PyErr_Format(m, Ff, Fd+98481, b+160)
	a = m.M
	b1 = fh
	goto w
ju:
	tR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if tR == 2 {
		goto jK
	}
	dq = tR
	goto dp
jM:
	ir = 0
	if dq < ir {
		b1 = ir
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dq
	tS = m.G1
	if dq == 1 {
		goto jN
	}
	tT = 26280
jO:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = tS + tT
	Fh = m.G39
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)))
	Fj = m.Env.PyErr_Format(m, Fi, tS+49410, b+176)
	a = m.M
	b1 = ir
	goto w
jN:
	tT = 99017
	goto jO
jJ:
	Fm = m.T0[iv].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	Fn = Fn1266(m, Fm, 2)
	a = m.M
	if Fn < 0 {
		uw = S
		goto du
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < t4 {
		bZ = bo
		goto bj
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = t5
	if t5 != 0 {
		bZ = bo
		goto bj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	bZ = bo
	goto bj
jy:
	Fr = m.Env.PyObject_GetAttr(m, c, ub)
	a = m.M
	bp = Fr
	goto jz
jA:
	Fx = m.Env.PyObject_GetAttr(m, aS, ue)
	a = m.M
	ai = Fx
	goto jB
jC:
	ug = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ug {
		goto dx
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = uh
	if uh != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
dx:
	Fy = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	Fz = m.G32
	if Fy == Fz {
		goto jP
	}
	dr = ai
	iz = 0
	um = -2147483647
	un = L
jQ:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = iz
	FA = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = FB
	b0 = Fn1001(m, dr, un, um)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = b0
	Fn975(m, iz)
	a = m.M
	uo = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < uo {
		goto dy
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = up
	if up != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
dy:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fl
	if b0 == fl {
		fm = fl
		goto Q
	}
	FC = Fn1254(m, bp, b0)
	a = m.M
	if FC == -1 {
		fm = fl
		goto Q
	}
	uq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < uq {
		goto dz
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ur
	if ur != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	us = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < us {
		goto dA
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ut
	if ut != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
dA:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bq
	FD = *(*int32)(unsafe.Add(a, uint32(b)+452))
	Fn975(m, FD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = bq
	FE = *(*int32)(unsafe.Add(a, uint32(b)+448))
	Fn975(m, FE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bq
	FF = *(*int32)(unsafe.Add(a, uint32(b)+444))
	Fn975(m, FF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = bq
	FG = *(*int32)(unsafe.Add(a, uint32(b)+464))
	Fn975(m, FG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bq
	FH = *(*int32)(unsafe.Add(a, uint32(b)+496))
	Fn975(m, FH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bq
	FI = *(*int32)(unsafe.Add(a, uint32(b)+500))
	Fn975(m, FI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bq
	FJ = *(*int32)(unsafe.Add(a, uint32(b)+472))
	FK = *(*int32)(unsafe.Add(a, uint32(b)+476))
	FL = *(*int32)(unsafe.Add(a, uint32(b)+480))
	Fn1268(m, bk, FJ, FK, FL)
	a = m.M
	vh = ix
	vi = bZ
	goto dd
jP:
	fk = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ui = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < ui {
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(iy))) = ui + 1
jR:
	uj = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < uj {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = uj + 1
jS:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fk
	uk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < uk {
		goto dB
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ul
	if ul != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dB:
	dr = fk
	iz = iy
	um = 2
	un = b + 504
	goto jQ
jG:
	uv = 99017
	goto jH
jp:
	b2 = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = b2
	uy = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < uy {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = uy + 1
jT:
	b3 = *(*int32)(unsafe.Add(a, uint32(ds)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = b3
	if b3 == 0 {
		dt = b2
		fp = 0
		goto bh
	}
	uz = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < uz {
		dt = b2
		fp = b3
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = uz + 1
	dt = b2
	fp = b3
	goto bh
dC:
	u7 = 0
	b5 = u7
	b6 = u6
	b7 = u7
	b8 = du
	goto x
dn:
	u5 = 0
	b5 = u3
	b6 = u4
	b7 = u5
	b8 = u5
	goto x
jq:
	FX = m.Env.PyObject_GetAttr(m, aT, uB)
	a = m.M
	b4 = FX
	goto jr
js:
	uD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < uD {
		goto dD
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = uE
	if uE != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
dD:
	FY = Fn1033(m, dt, b4)
	a = m.M
	uF = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < uF {
		goto dE
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = uG
	if uG != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
dE:
	Fn1034(m, bY, dt, ds, fp)
	a = m.M
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = du
	if FY == 0 {
		u6 = fo
		goto dC
	}
	iH = m.G1
	Fn1009(m, iH+67761, fo, iH+2354)
	a = m.M
	Fn1169(m, bY, b+456, b+460, b+468)
	a = m.M
	FZ = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[3])))
	aU = Fn998(m, FZ)
	a = m.M
	if aU == 0 {
		u6 = 2162
		goto dC
	}
	F0 = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[4])))
	F1 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	uI = *(*int32)(unsafe.Add(a, uint32(F1)+72))
	if uI == 0 {
		goto jU
	}
	F2 = m.T0[uI].(func(*base.Module, int32, int32) int32)(m, aU, uH)
	a = m.M
	X = F2
jV:
	if X != 0 {
		goto jW
	}
	b5 = 0
	b6 = 2162
	b7 = aU
	b8 = du
	goto x
jU:
	F3 = m.Env.PyObject_GetAttr(m, aU, uH)
	a = m.M
	X = F3
	goto jV
jW:
	uJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < uJ {
		goto dF
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = uK
	if uK != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
dF:
	F4 = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[28])))
	uL = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < uL {
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = uL + 1
jX:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fq
	iI = 0
	F5 = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[9])))
	aV = m.Env.PyObject_VectorcallMethod(m, F6, b+504, int32(-2147483646), iI)
	a = m.M
	Fn975(m, fq)
	a = m.M
	uM = 2164
	if aV == 0 {
		b5 = X
		b6 = uM
		b7 = 0
		b8 = iI
		goto x
	}
	uN = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	F7 = m.G15
	if uN == F7 {
		goto jY
	}
	F8 = m.G5
	if aV != F8 {
		uO = m.G1
		F9 = *(*int32)(unsafe.Add(a, uint32(uN)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = uO + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = F9
		Ga = m.G26
		Gb = *(*int32)(unsafe.Add(a, uint32(Ga)))
		Gc = m.Env.PyErr_Format(m, Gb, uO+26051, b+80)
		a = m.M
		b5 = X
		b6 = uM
		b7 = aV
		b8 = iI
		goto x
	}
jY:
	Gd = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Ge = m.G32
	if Gd == Ge {
		goto jZ
	}
	dv = X
	uT = -2147483647
	iL = 0
	uU = L
j0:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = iL
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = aV
	dw = Fn1001(m, dv, uU, uT)
	a = m.M
	Fn975(m, iL)
	a = m.M
	uV = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < uV {
		goto dG
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = uW
	if uW != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
dG:
	uX = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < uX {
		goto dH
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = uY
	if uY != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
dH:
	uZ = 0
	if dw == uZ {
		goto bk
	}
	u0 = 0
	Fn1044(m, dw, u0, u0)
	a = m.M
	u1 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < u1 {
		goto bk
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = u2
	if u2 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bk:
	u3 = uZ
	u4 = 2162
	goto dn
jZ:
	iJ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(X)+12))
	uP = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < uP {
		goto j1
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = uP + 1
j1:
	uQ = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < uQ {
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(iJ))) = uQ + 1
j2:
	uR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < uR {
		goto dI
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = uS
	if uS != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
dI:
	dv = iJ
	uT = 2
	iL = iK
	uU = b + 504
	goto j0
iC:
	Gp = m.G33
	if D == Gp {
		goto dJ
	}
	Gq = m.G34
	if D == Gq {
		goto dJ
	}
	Gr = m.G5
	if D != Gr {
		goto j3
	}
dJ:
	Gs = m.G33
	vl = base.B2i32(D == Gs)
j4:
	if vl == 0 {
		goto dK
	}
	fr = 0
	x = Fn1176(m, D, fr, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = x
	vm = 2166
	if x == fr {
		bt = vm
		bu = fr
		goto h
	}
	Gt = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(Gt)+uint32(_consts[18])))
	if x != vn {
		goto j5
	}
	b9 = x
	fs = 1
bl:
	vx = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < vx {
		goto dL
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = vy
	if vy != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
dL:
	vz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = vz
	if fs == vz {
		goto dK
	}
	vA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	vB = *(*int32)(unsafe.Add(a, uint32(vA)+56))
	if vB == 0 {
		goto j6
	}
	vC = *(*int32)(unsafe.Add(a, uint32(vB)+4))
	if vC != 0 {
		goto j7
	}
j6:
	GH = *(*int32)(unsafe.Add(a, uint32(vA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = GH
	GI = m.G1
	GJ = m.G26
	GK = *(*int32)(unsafe.Add(a, uint32(GJ)))
	GL = m.Env.PyErr_Format(m, GK, GI+62991, b+144)
	a = m.M
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = iP
	dF = iP
	dG = 2167
	dH = iP
	goto M
h:
	dF = 0
	dG = bt
	dH = bu
	goto M
j3:
	vj = 0
	vk = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if vj <= vk {
		vl = vk
		goto j4
	}
	bt = 2166
	bu = vj
	goto h
dM:
	G9 = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(G9)+uint32(_consts[10])))
	cc = Fn998(m, Ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cc
	i0 = 2171
	if cc == 0 {
		aB = iN
		aC = i0
		goto e
	}
	i1 = 0
	Hb = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[19])))
	vX = Fn1008(m, cc, Hc, i1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = vX
	if vX == i1 {
		br = i0
		bs = i1
		goto i
	}
	vY = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < vY {
		goto dN
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = vZ
	if vZ != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
dN:
	v0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = v0
	Hd = *(*int32)(unsafe.Add(a, uint32(b)+492))
	He = Fn1254(m, c, Hd)
	a = m.M
	if He == -1 {
		br = i0
		bs = v0
		goto i
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	v1 = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < v1 {
		goto dO
	}
	v2 = v1 + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = v2
	if v2 != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	Hf = m.G33
	if F == Hf {
		goto dP
	}
	Hg = m.G34
	if F == Hg {
		goto dP
	}
	Hh = m.G5
	if F != Hh {
		goto j8
	}
dP:
	Hi = m.G33
	v5 = base.B2i32(F == Hi)
j9:
	if v5 == 0 {
		goto dQ
	}
	dB = 0
	v6 = Fn1176(m, F, dB, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = v6
	i3 = 2172
	if v6 == dB {
		br = i3
		bs = dB
		goto i
	}
	Hj = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[5])))
	cd = Fn998(m, Hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cd
	if cd == 0 {
		br = i3
		bs = dB
		goto i
	}
	v7 = 0
	Hl = *(*int32)(unsafe.Add(a, uint32(b)+492))
	v8 = m.Env.PySequence_Contains(m, cd, Hl)
	a = m.M
	if v8 < v7 {
		br = i3
		bs = v7
		goto i
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	v9 = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < v9 {
		goto dR
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = wa
	if wa != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	wb = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < wb {
		goto dS
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = wc
	if wc != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	if v8 != 1 {
		goto dQ
	}
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = i5
	Hm = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[6])))
	dC = Fn998(m, Hn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dC
	aA = 2173
	if dC == i5 {
		br = aA
		bs = i5
		goto i
	}
	Ho = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	Hp = m.G32
	if Ho != Hp {
		fx = -2147483647
		fy = L
		goto bm
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	wd = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < wd {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(i6))) = wd + 1
ka:
	we = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < we {
		goto kb
	}
	*(*int32)(unsafe.Add(a, uint32(i7))) = we + 1
kb:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = i7
	i9 = 2
	ja = b + 504
	wf = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < wf {
		fx = i9
		fy = ja
		goto bm
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = wg
	if wg != 0 {
		fx = i9
		fy = ja
		goto bm
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
	fx = i9
	fy = ja
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = F
	Hq = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = Hq
	Hr = *(*int32)(unsafe.Add(a, uint32(b)+496))
	y = Fn1001(m, Hr, fy, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = y
	Hs = *(*int32)(unsafe.Add(a, uint32(b)+492))
	Fn975(m, Hs)
	a = m.M
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fz
	jb = *(*int32)(unsafe.Add(a, uint32(b)+496))
	wh = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < wh {
		goto dT
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = wi
	if wi != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
dT:
	wj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = wj
	if y == wj {
		aB = fz
		aC = aA
		goto e
	}
	wk = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Ht = m.G16
	if wk == Ht {
		goto kc
	}
	Hu = m.G22
	if wk != Hu {
		goto kd
	}
	wl = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if wl != 2 {
		dD = wl
		goto dU
	}
	wm = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(wm)))
	wn = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < wn {
		wo = wm
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = wn + 1
	Hv = *(*int32)(unsafe.Add(a, uint32(y)+12))
	wo = Hv
ke:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(wo)+4))
	wp = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < wp {
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(jd))) = wp + 1
kf:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = jd
dV:
	wv = *(*int32)(unsafe.Add(a, uint32(y)))
	if wv <= 1073741823 {
		goto kg
	}
	dE = b + 488
R:
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	jl = *(*int32)(unsafe.Add(a, uint32(b)+496))
	wM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < wM {
		goto dW
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = wN
	if wN != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 0
	wO = *(*int32)(unsafe.Add(a, uint32(b)+492))
	wP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < wP {
		goto dX
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = wQ
	if wQ != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
dX:
	wR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = wR
	HK = Fn1254(m, c, jl)
	a = m.M
	if HK != -1 {
		ce = wO
		jm = jl
		goto dY
	}
	h = wO
	i = wR
	j = jl
	k = 2174
	goto a
dK:
	GO = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[15])))
	GP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vH = *(*int32)(unsafe.Add(a, uint32(GP)+72))
	if vH == 0 {
		goto kh
	}
	GQ = m.T0[vH].(func(*base.Module, int32, int32) int32)(m, c, vG)
	a = m.M
	iR = GQ
ki:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = iR
	dz = 2169
	if iR != 0 {
		goto kj
	}
	dF = iN
	dG = dz
	dH = 0
	goto M
j5:
	vo = m.G5
	if x == vo {
		b9 = vo
		fs = 0
		goto bl
	}
	Gu = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Gv = m.G15
	if Gu != Gv {
		goto kk
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if Gw != 1 {
		goto kl
	}
	dx = *(*int32)(unsafe.Add(a, uint32(x)+16))
	iO = dx & 32
	vp = int32(uint32(dx)>>2) & 7
	if vp == 1 {
		goto km
	}
	if vp != 2 {
		goto kn
	}
	if iO == 0 {
		goto ko
	}
	if dx&64 != 0 {
		goto kp
	}
	vq = 28
kq:
	Gx = int32(*(*uint16)(unsafe.Add(a, uint32(x+vq))))
	dy = Gx
S:
	if dy == 62 {
		vu = 2
		goto kr
	}
kl:
	vu = 3
kr:
	b9 = x
	fs = base.B2i32(2 == vu)
	goto bl
kk:
	vv = 0
	GF = m.Env.PyObject_RichCompare(m, x, vn, int32(2))
	a = m.M
	vw = Fn1191(m, GF)
	a = m.M
	if vw < vv {
		bt = vm
		bu = vv
		goto h
	}
	GG = *(*int32)(unsafe.Add(a, uint32(b)+492))
	b9 = GG
	fs = vw
	goto bl
kn:
	if iO == 0 {
		goto ks
	}
	if dx&64 != 0 {
		goto kt
	}
	vs = 28
ku:
	vt = x + vs
kv:
	GE = *(*int32)(unsafe.Add(a, uint32(vt)))
	dy = GE
	goto S
ko:
	GB = *(*int32)(unsafe.Add(a, uint32(x)+28))
	GC = int32(*(*uint16)(unsafe.Add(a, uint32(GB))))
	dy = GC
	goto S
km:
	if iO == 0 {
		goto kw
	}
	if dx&64 != 0 {
		goto kx
	}
	vr = 28
ky:
	Gy = int32(*(*uint8)(unsafe.Add(a, uint32(x+vr))))
	dy = Gy
	goto S
kp:
	vq = 20
	goto kq
kw:
	Gz = *(*int32)(unsafe.Add(a, uint32(x)+28))
	GA = int32(*(*uint8)(unsafe.Add(a, uint32(Gz))))
	dy = GA
	goto S
kx:
	vr = 20
	goto ky
ks:
	GD = *(*int32)(unsafe.Add(a, uint32(x)+28))
	vt = GD
	goto kv
kt:
	vs = 20
	goto ku
j7:
	GM = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[12])))
	iQ = m.T0[vC].(func(*base.Module, int32, int32) int32)(m, D, GN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = iQ
	if iQ == 0 {
		vD = 0
		dF = vD
		dG = 2167
		dH = vD
		goto M
	}
	vE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < vE {
		goto dZ
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = vF
	if vF != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	F = iQ
	goto dM
kh:
	GR = m.Env.PyObject_GetAttr(m, c, vG)
	a = m.M
	iR = GR
	goto ki
kj:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ft
	GS = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[3])))
	aX = Fn998(m, GT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = aX
	if aX == ft {
		bt = dz
		bu = ft
		goto h
	}
	GU = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[16])))
	GV = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	vJ = *(*int32)(unsafe.Add(a, uint32(GV)+72))
	if vJ == 0 {
		goto kz
	}
	GW = m.T0[vJ].(func(*base.Module, int32, int32) int32)(m, aX, vI)
	a = m.M
	iS = GW
kA:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iS
	if iS == 0 {
		bt = dz
		bu = ft
		goto h
	}
	vK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < vK {
		goto d0
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = vL
	if vL != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
d0:
	vM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = vM
	iT = *(*int32)(unsafe.Add(a, uint32(b)+496))
	GY = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	GZ = m.G32
	if GY != GZ {
		fu = -2147483647
		dA = vM
		fv = L
		goto bn
	}
	ca = *(*int32)(unsafe.Add(a, uint32(iT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ca
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+8))
	vN = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < vN {
		goto kB
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = vN + 1
kB:
	vO = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < vO {
		goto kC
	}
	*(*int32)(unsafe.Add(a, uint32(iU))) = vO + 1
kC:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iU
	iW = 2
	iX = b + 504
	vP = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < vP {
		fu = iW
		dA = ca
		fv = iX
		goto bn
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = vQ
	if vQ != 0 {
		fu = iW
		dA = ca
		fv = iX
		goto bn
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
	fu = iW
	dA = ca
	fv = iX
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dA
	G2 = m.G1
	G3 = *(*int32)(unsafe.Add(a, uint32(G2)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = G3
	G4 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	cb = Fn1001(m, G4, fv, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cb
	Fn975(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(b)+496))
	vR = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < vR {
		goto d1
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = vS
	if vS != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
d1:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fw
	if cb == fw {
		bt = dz
		bu = fw
		goto h
	}
	G6 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	G7 = Fn1254(m, G6, cb)
	a = m.M
	if G7 == -1 {
		bt = dz
		bu = fw
		goto h
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+492))
	vT = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < vT {
		goto d2
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = vU
	if vU != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	vV = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < vV {
		goto d3
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = vW
	if vW != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
d3:
	F = D
	goto dM
kz:
	GX = m.Env.PyObject_GetAttr(m, aX, vI)
	a = m.M
	iS = GX
	goto kA
d4:
	wX = 0
	aZ = F
	a0 = c
	ak = wU
	a1 = aW
	bv = wV
	al = wW
	am = wX
	an = wX
	goto j
e:
	wU = aB
	wV = aC
	wW = 0
	goto d4
i:
	wU = 0
	wV = br
	wW = bs
	goto d4
j8:
	v3 = 0
	v4 = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if v3 <= v4 {
		v5 = v4
		goto j9
	}
	aB = v3
	aC = 2172
	goto e
dY:
	fA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fA
	if fA != 0 {
		goto kD
	}
	h = ce
	i = 0
	j = jm
	k = 2175
	goto a
dQ:
	ce = F
	jm = aW
	goto dY
d5:
	m.Env.X_Py_Dealloc(m, wK)
	a = m.M
	dE = wL
	goto R
kg:
	wI = wv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = wI
	wJ = b + 488
	if wI != 0 {
		dE = wJ
		goto R
	}
	wK = y
	wL = wJ
	goto d5
kd:
	T = m.Env.PyObject_GetIter(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = T
	if T == 0 {
		aB = fz
		aC = aA
		goto e
	}
	ww = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ww {
		goto d6
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = wx
	if wx != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
d6:
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = jh
	HD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(HD)+112))
	jj = m.T0[ji].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jj
	if jj == jh {
		wz = jh
		goto kE
	}
	wy = m.T0[ji].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = wy
	if wy != 0 {
		goto kF
	}
	wz = 1
kE:
	wA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < wA {
		goto d7
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = wB
	if wB != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
d7:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = jk
	HE = Fn1263(m)
	a = m.M
	if HE != 0 {
		aB = jk
		aC = aA
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = wz
	wC = m.G1
	if jj != 0 {
		goto kG
	}
	wD = 26280
kH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = wC + wD
	HF = m.G39
	HG = *(*int32)(unsafe.Add(a, uint32(HF)))
	HH = m.Env.PyErr_Format(m, HG, wC+49410, b+128)
	a = m.M
	aB = jk
	aC = aA
	goto e
kI:
	jf = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jf
	wt = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < wt {
		goto kJ
	}
	*(*int32)(unsafe.Add(a, uint32(jf))) = wt + 1
kJ:
	jg = *(*int32)(unsafe.Add(a, uint32(y)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = jg
	wu = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < wu {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(jg))) = wu + 1
	goto dV
dU:
	if dD < 3 {
		goto kK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	Hw = m.G1
	Hx = m.G39
	Hy = *(*int32)(unsafe.Add(a, uint32(Hx)))
	Hz = m.Env.PyErr_Format(m, Hy, Hw+98481, b+96)
	a = m.M
	aB = fz
	aC = aA
	goto e
kc:
	wq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if wq == 2 {
		goto kI
	}
	dD = wq
	goto dU
kK:
	je = 0
	if dD < je {
		aB = je
		aC = aA
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dD
	wr = m.G1
	if dD == 1 {
		goto kL
	}
	ws = 26280
kM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = wr + ws
	HA = m.G39
	HB = *(*int32)(unsafe.Add(a, uint32(HA)))
	HC = m.Env.PyErr_Format(m, HB, wr+49410, b+112)
	a = m.M
	aB = je
	aC = aA
	goto e
kL:
	ws = 99017
	goto kM
kF:
	wE = 0
	HI = m.T0[ji].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	HJ = Fn1266(m, HI, 2)
	a = m.M
	if HJ < wE {
		br = aA
		bs = wE
		goto i
	}
	wF = *(*int32)(unsafe.Add(a, uint32(T)))
	if wF <= 1073741823 {
		goto kN
	}
	dE = b + 484
	goto R
kG:
	wD = 99017
	goto kH
kN:
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = wG
	wH = b + 484
	if wG == 0 {
		wK = T
		wL = wH
		goto d5
	}
	dE = wH
	goto R
kD:
	wS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < wS {
		goto kO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = wS + 1
kO:
	*(*int32)(unsafe.Add(a, uint32(fA)+16)) = c
	wT = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < wT {
		jn = fA
		goto kP
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = wT + 1
	HL = *(*int32)(unsafe.Add(a, uint32(b)+488))
	jn = HL
kP:
	*(*int32)(unsafe.Add(a, uint32(jn)+20)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	dK = jn
	dL = b
	dM = ce
	dN = c
	dO = jm
	goto br
ay:
	fD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fD
	if fD != 0 {
		goto kQ
	}
	h = aY
	i = 0
	j = e
	k = 2147
	goto a
f4:
	xb = m.G5
	if z == xb {
		cf = xb
		fC = 0
		goto az
	}
	HN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	HO = m.G15
	if HN != HO {
		goto kR
	}
	HP = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if HP != 1 {
		goto kS
	}
	dI = *(*int32)(unsafe.Add(a, uint32(z)+16))
	jp = dI & 32
	xc = int32(uint32(dI)>>2) & 7
	if xc == 1 {
		goto kT
	}
	if xc != 2 {
		goto kU
	}
	if jp == 0 {
		goto kV
	}
	if dI&64 != 0 {
		goto kW
	}
	xd = 28
kX:
	HQ = int32(*(*uint16)(unsafe.Add(a, uint32(z+xd))))
	dJ = HQ
T:
	if dJ == 62 {
		xh = 2
		goto kY
	}
kS:
	xh = 3
kY:
	cf = z
	fC = base.B2i32(2 == xh)
	goto az
kR:
	xi = 0
	HY = m.Env.PyObject_RichCompare(m, z, xa, int32(2))
	a = m.M
	xj = Fn1191(m, HY)
	a = m.M
	if xj < xi {
		G = d
		H = e
		I = w9
		J = xi
		goto b
	}
	HZ = *(*int32)(unsafe.Add(a, uint32(b)+492))
	cf = HZ
	fC = xj
	goto az
kU:
	if jp == 0 {
		goto kZ
	}
	if dI&64 != 0 {
		goto k0
	}
	xf = 28
k1:
	xg = z + xf
k2:
	HX = *(*int32)(unsafe.Add(a, uint32(xg)))
	dJ = HX
	goto T
kV:
	HU = *(*int32)(unsafe.Add(a, uint32(z)+28))
	HV = int32(*(*uint16)(unsafe.Add(a, uint32(HU))))
	dJ = HV
	goto T
kT:
	if jp == 0 {
		goto k3
	}
	if dI&64 != 0 {
		goto k4
	}
	xe = 28
k5:
	HR = int32(*(*uint8)(unsafe.Add(a, uint32(z+xe))))
	dJ = HR
	goto T
kW:
	xd = 20
	goto kX
k3:
	HS = *(*int32)(unsafe.Add(a, uint32(z)+28))
	HT = int32(*(*uint8)(unsafe.Add(a, uint32(HS))))
	dJ = HT
	goto T
k4:
	xe = 20
	goto k5
kZ:
	HW = *(*int32)(unsafe.Add(a, uint32(z)+28))
	xg = HW
	goto k2
k0:
	xf = 20
	goto k1
f6:
	Ia = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[12])))
	jw = m.T0[xt].(func(*base.Module, int32, int32) int32)(m, d, Ib)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = jw
	if jw == 0 {
		h = d
		i = 0
		j = e
		k = 2146
		goto a
	}
	xu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < xu {
		goto d8
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = xv
	if xv != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d8:
	aY = jw
	goto ay
kQ:
	xw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < xw {
		goto k6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = xw + 1
k6:
	*(*int32)(unsafe.Add(a, uint32(fD)+16)) = c
	xx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < xx {
		fE = fD
		goto k7
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = xx + 1
	Ic = *(*int32)(unsafe.Add(a, uint32(b)+488))
	fE = Ic
k7:
	*(*int32)(unsafe.Add(a, uint32(fE)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	if c != 0 {
		dK = fE
		dL = b
		dM = aY
		dN = c
		dO = e
		goto br
	}
	dP = fE
	dQ = b
	a2 = aY
	a3 = e
	goto y
eu:
	Ig = m.Env.PyObject_GetAttr(m, fF, xz)
	a = m.M
	aj = Ig
	goto ev
e6:
	xH = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	Il = m.G15
	if xH == Il {
		goto k8
	}
	Im = m.G5
	if fJ != Im {
		xI = m.G1
		In = *(*int32)(unsafe.Add(a, uint32(xH)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = xI + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = In
		Io = m.G26
		Ip = *(*int32)(unsafe.Add(a, uint32(Io)))
		Iq = m.Env.PyErr_Format(m, Ip, xI+26051, b)
		a = m.M
		h = g
		i = jA
		j = f
		k = 2121
		goto a
	}
k8:
	Ir = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	Is = m.G32
	if Ir == Is {
		goto k9
	}
	xN = aj
	ci = 0
	xO = b + 508
	xP = -2147483647
la:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ci
	It = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = It
	Iu = Fn1001(m, xN, xO, xP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = Iu
	if ci == 0 {
		goto bo
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < xQ {
		goto bo
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = xR
	if xR != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 0
	jB = *(*int32)(unsafe.Add(a, uint32(b)+496))
	xS = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < xS {
		goto d9
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = xT
	if xT != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 0
	jC = *(*int32)(unsafe.Add(a, uint32(b)+488))
	xU = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < xU {
		goto ea
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = xV
	if xV != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
ea:
	jD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = jD
	xW = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if xW == jD {
		G = g
		H = f
		I = jy
		J = jD
		goto b
	}
	jE = 0
	Fn1044(m, xW, jE, jE)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(b)+492))
	xX = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < xX {
		goto eb
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = xY
	if xY != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	h = g
	i = jE
	j = f
	k = jy
	goto a
k9:
	fK = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	xJ = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < xJ {
		goto lb
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = xJ + 1
lb:
	xK = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < xK {
		goto lc
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = xK + 1
lc:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fL
	xL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < xL {
		goto ec
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = xM
	if xM != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ec:
	xN = fL
	ci = fK
	xO = b + 504
	xP = 2
	goto la
}
func Fn4188(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn4189(m, l0, a, 1)
	return b
}
func Fn7895(m *base.Module, l0 int32) int32 {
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
	var GY, ae, GZ, G4, ga, qy, G8, G9, Ha, qz, Hb, Hc, qA, qB, qC, qD int32
	var Hd, He, cx, bt, qE, qF, qG, Hf, Hg, Hh, qH, Hi, Hj, qI, qJ, qK int32
	var qL, qM, Hk, Hl, Hm, bu, Hn, qN, qO, Ho, Hp, Hq, qP, qQ, qR, qS int32
	var gb, dP, Hr, Hs, Ht, Hu, bv, Hv, qT, Hw, Hx, Hy, qU, qV, Hz, HA int32
	var cy, HB, HC, dQ, gc, cz, qW, qX, qY, qZ, q0, q1, HD, HE, HF, q2 int32
	var q3, q4, q5, gd, HG, q6, HH, HI, q7, ge, cA, q8, HJ, HK, cB, HL int32
	var q9, cC, HM, HN, HO, gf, HP, HQ, HR, eE, ra, rb, rc, HS, HT, HU int32
	var rd, re, rf, rg, HV, gg, HW, HX, cD, rh, ri, HY, HZ, H0, rj, rk int32
	var H1, H2, H3, H4, H5, H6, H7, H8, H9, c, rl, rm, rn, ro, rp, rq int32
	var rr, rs, af, ag, ah, ai, rt, L, N, O, gh, gi, gj, ru, aJ, aK int32
	var aL, rv, P, Q, rw, S, T, U, d, e, f, g, rx, eF, dR, eG int32
	var eH, eI, eJ, ry, rz, dS, dT, dU, dV, dW, rA, rB, dX, dY, dZ, d0 int32
	var d1, C, D, E, z, F, G, rC, rD, gk, gl, gm, gn, gp, u, v int32
	var w, x, y, rE, rF, d2, bw, d3, d4, rG, rH, i, j, k, rI, rJ int32
	var bx, by, rK, rL, rM, Ia, Ib, Ic, gq, gr, rN, rO, r, s, Id, rP int32
	var Ie, If, gs, rQ, eK, Ig, rR, rS, Ih, Ii, Ij, Ik, Il, Im, rT, gt int32
	var In, Io int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = r3, ud, uu, uL, uT, u1, u9, vh, vp, vx, vF, vN, vV, v3, wb, xl
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xt, xX, yp, yz, yH, yR, y0, zd, zl, zt, zW, z6, Ah, Ar, AH, Bt
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = BD, BO, B6, Ce, Cm, CB, C2, Db, Dy, DG, DO, DX, D5, Ed, Eo, Ey
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = EJ, EU, E6, Ff, Fp, Fz, FJ, FT, F3, Gf, Gq, GF, GP, GZ, Hn, Hv
	d5 = 0
	rU = m.G0
	b = rU - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d5
	rV = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[30])))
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
	m.Env.PyErr_SetString(m, rY, rW+93570)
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
	*(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[30]))) = l0
	d6 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[31]))) = d6
	eL = 0
	if d6 != 0 {
		goto cw
	}
	r = eL
	s = 1
d:
	Id = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[30])))
	if rP == 0 {
		goto cx
	}
	Ie = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[31])))
	if r^1|base.B2i32(If == 0) != 0 {
		eK = rP
		goto cy
	}
	gs = m.G1
	Fn7935(m, gs+19749, s, gs+1860)
	a = m.M
	rQ = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[30])))
	if rQ == 0 {
		goto l
	}
	eK = rQ
cy:
	Ig = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[30]))) = 0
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
	Il = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[30])))
	if Im != 0 {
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
	gz = m.Env.PyImport_AddModuleRef(m, gy+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[32]))) = gz
	if gz == 0 {
		r = eL
		s = 1
		goto d
	}
	gA = m.G1
	gB = m.Env.PyImport_AddModuleRef(m, gA+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[33]))) = gB
	if gB == 0 {
		r = eL
		s = 1
		goto d
	}
	gC = 0
	eM = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[30])))
	r0 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[32])))
	r1 = m.Env.PyObject_SetAttrString(m, rZ, eM+79331, r0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eO + 19754
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eO + 50919
	gE = b + 64
	r3 = m.Env.PyOS_snprintf(m, gE, int32(200), eO+70480, b+gD)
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
	*(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[34]))) = gH
	if gH == 0 {
		r = gG
		s = 1
		goto d
	}
	gI = 0
	gJ = m.G1
	gK = m.Env.PyBytes_FromStringAndSize(m, gJ+99017, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[35]))) = gK
	if gK == 0 {
		r = gI
		s = 1
		goto d
	}
	gL = 0
	gM = m.G1
	gN = m.Env.PyUnicode_FromStringAndSize(m, gM+99017, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[36]))) = gN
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
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(r6+415072+eR))))
	bz = gP
	d7 = r7 | 65280
	aM = eR + 1
cE:
	if d7&1 == 0 {
		goto cF
	}
	r8 = m.G1
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(r8+415072+aM))))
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
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(sd+413104+eb))))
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
	gS = sa + 415072 + aM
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
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(sb+415072+aM+2))))
	eT = aM + 3
	d8 = sc
	eU = cF<<7&16256 + eS
	goto A
cI:
	Ia = m.G1
	Ib = m.G6
	Ic = *(*int32)(unsafe.Add(a, uint32(Ib)))
	m.Env.PyErr_SetString(m, Ic, Ia+69012)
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
	sg = int32(*(*uint16)(unsafe.Add(a, uint32(g0+414784+ee+276))))
	g1 = sg & 511
	g2 = m.Env.PyBytes_FromStringAndSize(m, cE+eZ, g1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g0+944148+ee+2560))) = g2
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
	*(*int32)(unsafe.Add(a, uint32(sf+944148+eb+616))) = ed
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
	si = *(*int32)(unsafe.Add(a, uint32(sh+944148+e2)))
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
	*(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[37]))) = ha
	if ha == cG {
		r = cG
		s = g8
		goto d
	}
	e3 = 1
	sl = m.G1
	hb = m.Env.PyLong_FromLong(m, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[38]))) = hb
	if hb == 0 {
		r = cG
		s = e3
		goto d
	}
	sm = m.G1
	hc = m.Env.PyLong_FromLong(m, int32(128))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[39]))) = hc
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
	so = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = so
	hd = 1
	cH = m.Env.PyTuple_Pack(m, hd, b)
	a = m.M
	if cH == 0 {
		goto cU
	}
	he = m.G1
	hf = Fn7896(m, 0, he+810864, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[40]))) = hf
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
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[40])))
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
	st = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[40])))
	hj = Fn7896(m, st, e4+810952, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[41]))) = hj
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
	sw = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[42])))
	if sw == 0 {
		goto cY
	}
	e5 = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[30])))
	sy = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[43])))
	sz = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[44])))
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
	sC = m.Env.PyDict_GetItemString(m, e6, sB+19754)
	a = m.M
	if sC != 0 {
		goto cZ
	}
	hk = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[30])))
	sE = m.Env.PyDict_SetItemString(m, e6, hk+19754, sD)
	a = m.M
	if sE < 0 {
		goto e
	}
cZ:
	sF = Fn7897(m)
	a = m.M
	if sF < 0 {
		goto e
	}
	sG = Fn7898(m)
	a = m.M
	if sG < 0 {
		goto e
	}
	sH = Fn7899(m)
	a = m.M
	if sH < 0 {
		goto e
	}
	sI = Fn7900(m)
	a = m.M
	if sI < 0 {
		goto e
	}
	sJ = Fn7901(m)
	a = m.M
	if sJ < 0 {
		goto e
	}
	sK = Fn7902(m)
	a = m.M
	if sK < 0 {
		goto e
	}
	sL = Fn7903(m)
	a = m.M
	if sL < 0 {
		goto e
	}
	sM = Fn7904(m)
	a = m.M
	if sM < 0 {
		goto e
	}
	sN = Fn7905(m)
	a = m.M
	if sN < 0 {
		goto e
	}
	sO = Fn7906(m)
	a = m.M
	if sO < 0 {
		goto e
	}
	sP = Fn7907(m)
	a = m.M
	if sP < 0 {
		goto e
	}
	sQ = Fn7908(m)
	a = m.M
	if sQ < 0 {
		goto e
	}
	sR = Fn7909(m)
	a = m.M
	if sR < 0 {
		goto e
	}
	sS = Fn7910(m)
	a = m.M
	if sS < 0 {
		goto e
	}
	sT = Fn7911(m)
	a = m.M
	if sT < 0 {
		goto e
	}
	sU = Fn7912(m)
	a = m.M
	if sU < 0 {
		goto e
	}
	sV = Fn7913(m)
	a = m.M
	if sV < 0 {
		goto e
	}
	sW = Fn7914(m)
	a = m.M
	if sW < 0 {
		goto e
	}
	sX = Fn7915(m)
	a = m.M
	if sX < 0 {
		goto e
	}
	I = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sY
	sZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sZ
	In = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = In
	s0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s0
	s1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s1
	s2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s2
	s3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s3
	s4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s4
	s5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s5
	s6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s6
	s7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s7
	s8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s8
	s9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s9
	ta = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ta
	cI = 1
	bA = Fn7916(m, b+64, 15)
	a = m.M
	if bA == 0 {
		r = cI
		s = 12
		goto d
	}
	e7 = 0
	hl = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[31])))
	tc = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[59])))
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
	te = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = te
	tf = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[61])))
	aj = Fn7917(m, tf, b+64, 1)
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
	hq = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[60])))
	bB = Fn7918(m, aj, hq)
	a = m.M
	if bB == 0 {
		S = hp
		T = aj
		U = e7
		goto j
	}
	hr = 0
	th = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[31])))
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
	tk = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tk
	tl = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[63])))
	ak = Fn7917(m, tl, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	if ak == 0 {
		c = 18
		goto a
	}
	hx = 18
	tm = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[62])))
	bC = Fn7918(m, ak, hy)
	a = m.M
	if bC == 0 {
		P = hx
		Q = ak
		goto h
	}
	hz = 0
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[31])))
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
	tq = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tq
	tr = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[65])))
	al = Fn7917(m, tr, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	if al == 0 {
		c = 20
		goto a
	}
	hF = 20
	ts = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[64])))
	bD = Fn7918(m, al, hG)
	a = m.M
	if bD == 0 {
		P = hF
		Q = al
		goto h
	}
	hH = 0
	tt = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[31])))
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
	tw = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tw
	tx = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[67])))
	am = Fn7917(m, tx, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	if am == 0 {
		c = 21
		goto a
	}
	hN = 21
	ty = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[66])))
	bE = Fn7918(m, am, hO)
	a = m.M
	if bE == 0 {
		P = hN
		Q = am
		goto h
	}
	hP = 0
	tz = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[31])))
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
	Io = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Io
	tC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tC
	tD = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = tD
	tE = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tE
	tF = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[72])))
	A = Fn7917(m, tF, b+64, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	if A == 0 {
		c = 22
		goto a
	}
	cK = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[71])))
	hV = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[70])))
	hW = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[69])))
	hX = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[73])))
	V = 22
	hY = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[68])))
	bF = Fn7918(m, A, hY)
	a = m.M
	if bF == 0 {
		P = V
		Q = A
		goto h
	}
	hZ = 0
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[31])))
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
	bG = Fn7918(m, A, hX)
	a = m.M
	if bG == 0 {
		P = V
		Q = A
		goto h
	}
	h2 = 0
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[31])))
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
	bH = Fn7918(m, A, hW)
	a = m.M
	if bH == 0 {
		P = V
		Q = A
		goto h
	}
	h5 = 0
	tM = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[31])))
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
	bI = Fn7918(m, A, hV)
	a = m.M
	if bI == 0 {
		P = V
		Q = A
		goto h
	}
	h8 = 0
	tP = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[31])))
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
	bJ = Fn7918(m, A, hU)
	a = m.M
	if bJ == 0 {
		P = V
		Q = A
		goto h
	}
	ib = 0
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[31])))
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
	tV = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tV
	tW = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[75])))
	an = Fn7917(m, tW, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	if an == 0 {
		c = 23
		goto a
	}
	ii = 23
	tX = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[74])))
	bK = Fn7918(m, an, ij)
	a = m.M
	if bK == 0 {
		P = ii
		Q = an
		goto h
	}
	ik = 0
	tY = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[31])))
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
	t1 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[31])))
	t2 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[47])))
	t3 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[76])))
	t4 = m.Env.PyDict_SetItem(m, t1, t2, t3)
	a = m.M
	if !(0 <= t4) {
		c = 32
		goto a
	}
	e9 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[31])))
	t6 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[77])))
	t7 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[78])))
	t8 = m.Env.PyDict_SetItem(m, t5, t6, t7)
	a = m.M
	if !(0 <= t8) {
		c = 34
		goto a
	}
	cL = 0
	cM = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[45])))
	ua = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[79])))
	ub = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[31])))
	uc = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[80])))
	J = Fn7919(m, cM+809952, cL, t9, cL, ua, ub, uc)
	a = m.M
	if J == 0 {
		c = 35
		goto a
	}
	ud = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[81])))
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
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[47])))
	is = Fn7920(m, uh)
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
	uk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[77])))
	it = Fn7920(m, uk)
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
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = um + 4255
	iu = 0
	iv = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[31])))
	uo = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[45])))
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
	uq = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[46])))
	ur = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[79])))
	us = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[31])))
	ut = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[82])))
	K = Fn7919(m, cO+809968, cN, uq, cN, ur, us, ut)
	a = m.M
	if K == 0 {
		c = 65
		goto a
	}
	uu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[81])))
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
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[47])))
	iB = Fn7920(m, uy)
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
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[77])))
	iC = Fn7920(m, uB)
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
	*(*int32)(unsafe.Add(a, uint32(K)+72)) = uD + 4256
	iD = 0
	iE = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[31])))
	uF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[46])))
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
	uH = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[83])))
	uI = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[79])))
	uJ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[31])))
	uK = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[84])))
	aN = Fn7919(m, cP+809984, fa, uH, fa, uI, uJ, uK)
	a = m.M
	if aN == 0 {
		c = 89
		goto a
	}
	uL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	iH = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[31])))
	uN = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[83])))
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
	uP = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[85])))
	uQ = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[79])))
	uR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[31])))
	uS = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[86])))
	aO = Fn7919(m, cQ+810000, fb, uP, fb, uQ, uR, uS)
	a = m.M
	if aO == 0 {
		c = 96
		goto a
	}
	uT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	iK = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[31])))
	uV = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[85])))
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
	uX = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[87])))
	uY = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[79])))
	uZ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[31])))
	u0 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[88])))
	aP = Fn7919(m, cR+810016, fc, uX, fc, uY, uZ, u0)
	a = m.M
	if aP == 0 {
		c = 103
		goto a
	}
	u1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	iN = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[31])))
	u3 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[87])))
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
	u5 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[89])))
	u6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[79])))
	u7 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[31])))
	u8 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[90])))
	aQ = Fn7919(m, cS+810032, fd, u5, fd, u6, u7, u8)
	a = m.M
	if aQ == 0 {
		c = 110
		goto a
	}
	u9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	iQ = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[31])))
	vb = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[89])))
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
	vd = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[91])))
	ve = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[79])))
	vf = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[31])))
	vg = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[92])))
	aR = Fn7919(m, cT+810048, fe, vd, fe, ve, vf, vg)
	a = m.M
	if aR == 0 {
		c = 117
		goto a
	}
	vh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	iT = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[31])))
	vj = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[91])))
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
	vl = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[93])))
	vm = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[79])))
	vn = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[31])))
	vo = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[94])))
	aS = Fn7919(m, cU+810064, ff, vl, ff, vm, vn, vo)
	a = m.M
	if aS == 0 {
		c = 124
		goto a
	}
	vp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	iW = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[31])))
	vr = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[93])))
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
	vt = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[95])))
	vu = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[79])))
	vv = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[31])))
	vw = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[96])))
	aT = Fn7919(m, cV+810080, fg, vt, fg, vu, vv, vw)
	a = m.M
	if aT == 0 {
		c = 131
		goto a
	}
	vx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	iZ = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[31])))
	vz = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[95])))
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
	vB = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[97])))
	vC = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[79])))
	vD = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[31])))
	vE = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[98])))
	aU = Fn7919(m, cW+810096, fh, vB, fh, vC, vD, vE)
	a = m.M
	if aU == 0 {
		c = 138
		goto a
	}
	vF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	i2 = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[31])))
	vH = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[97])))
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
	vJ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[99])))
	vK = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[79])))
	vL = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[31])))
	vM = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[100])))
	aV = Fn7919(m, cX+810112, fi, vJ, fi, vK, vL, vM)
	a = m.M
	if aV == 0 {
		c = 145
		goto a
	}
	vN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	i5 = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[31])))
	vP = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[99])))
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
	vR = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[101])))
	vS = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[79])))
	vT = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[31])))
	vU = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[102])))
	aW = Fn7919(m, cY+810128, fj, vR, fj, vS, vT, vU)
	a = m.M
	if aW == 0 {
		c = 152
		goto a
	}
	vV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	i8 = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[31])))
	vX = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[101])))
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
	vZ = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[103])))
	v0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[79])))
	v1 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[31])))
	v2 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[104])))
	aX = Fn7919(m, cZ+810144, fk, vZ, fk, v0, v1, v2)
	a = m.M
	if aX == 0 {
		c = 159
		goto a
	}
	v3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	jb = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[31])))
	v5 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[103])))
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
	v7 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[105])))
	v8 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[79])))
	v9 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[31])))
	wa = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[106])))
	aY = Fn7919(m, c0+810160, fl, v7, fl, v8, v9, wa)
	a = m.M
	if aY == 0 {
		c = 166
		goto a
	}
	wb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	je = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[31])))
	wd = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[105])))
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
	wg = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[83])))
	bL = Fn7920(m, wg)
	a = m.M
	if bL == 0 {
		aJ = aZ
		aK = c1
		aL = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	wh = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[107])))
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
	wk = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[85])))
	bM = Fn7920(m, wk)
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
	wo = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[87])))
	bN = Fn7920(m, wo)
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
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[108])))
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
	wq = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[109])))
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
	bP = Fn7916(m, b+64, 3)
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
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[110])))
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
	wv = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[89])))
	bQ = Fn7920(m, wv)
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
	wz = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[91])))
	bR = Fn7920(m, wz)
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
	wx = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[109])))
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
	wD = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[93])))
	bS = Fn7920(m, wD)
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
	wB = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[110])))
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
	wF = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[107])))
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
	bU = Fn7916(m, b+64, 3)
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
	wH = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[108])))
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
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[95])))
	bV = Fn7920(m, wK)
	a = m.M
	if bV == 0 {
		aJ = 180
		aK = c2
		aL = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	wL = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[110])))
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
	wO = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[97])))
	bW = Fn7920(m, wO)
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
	wS = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[99])))
	bX = Fn7920(m, wS)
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
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[109])))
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
	wU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[108])))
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
	bZ = Fn7916(m, b+64, 3)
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
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[107])))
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
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[101])))
	b0 = Fn7920(m, wZ)
	a = m.M
	if b0 == 0 {
		gh = 183
		gi = c3
		gj = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	w0 = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[108])))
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
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[103])))
	b1 = Fn7920(m, w3)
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
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[105])))
	b2 = Fn7920(m, w7)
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
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[107])))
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
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[110])))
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
	b4 = Fn7916(m, b+64, 3)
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
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[109])))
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
	xd = m.G18
	b5 = Fn7923(m, xd, b+68, -2147483647)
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
	xe = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[31])))
	xf = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[111])))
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
	xh = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[48])))
	xi = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[79])))
	xj = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[31])))
	xk = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[112])))
	a0 = Fn7919(m, c4+810176, fm, xh, fm, xi, xj, xk)
	a = m.M
	if a0 == 0 {
		c = 188
		goto a
	}
	xl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	kq = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[31])))
	xn = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[48])))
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
	xp = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[50])))
	xq = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[79])))
	xr = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[31])))
	xs = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[113])))
	a1 = Fn7919(m, c5+810192, fn, xp, fn, xq, xr, xs)
	a = m.M
	if a1 == 0 {
		c = 206
		goto a
	}
	xt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	kt = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[31])))
	xv = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[50])))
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
	Fn7924(m, b6, b+60, b+56, b+52)
	a = m.M
	kw = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xx
	fo = 0
	xy = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[114])))
	b7 = Fn7917(m, xy, b+64, 1)
	a = m.M
	if b7 == fo {
		fp = fo
		goto aU
	}
	xz = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[50])))
	b8 = Fn7918(m, b7, kx)
	a = m.M
	if b8 == 0 {
		fp = fo
		goto aU
	}
	xA = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[31])))
	xC = m.Env.PyDict_SetItem(m, xB, kx, b8)
	a = m.M
	if 0 <= xC {
		goto dm
	}
	fp = b8
aU:
	Fn7894(m, b7)
	a = m.M
	Fn7894(m, fp)
	a = m.M
	xD = m.G3
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	xF = Fn7925(m, b6, xE)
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
	Fn7926(m, b6, xG, xH, xI)
	a = m.M
do:
	kF = 235
	xM = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[115])))
	c6 = Fn7920(m, xN)
	a = m.M
	if c6 == 0 {
		c = kF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	xO = m.G1
	xP = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xP
	b9 = Fn7923(m, c6, b+68, -2147483647)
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
	xQ = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[31])))
	xR = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[116])))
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
	H7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	H8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn7926(m, cA, H7, H8, H9)
	a = m.M
	c = 1206
	goto a
dr:
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	H5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn7926(m, cq, H4, H5, H6)
	a = m.M
	c = 738
	goto a
ds:
	H1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	H2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn7926(m, ce, H1, H2, H3)
	a = m.M
	c = 438
	goto a
aX:
	m0 = 0
	eu = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[34])))
	m1 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[54])))
	Bb = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[79])))
	Bc = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[117])))
	n = Fn7928(m, m0, Ba, m1, m1, Bb, Bc)
	a = m.M
	if n != 0 {
		goto dt
	}
	c = 443
	goto a
n:
	Fn7894(m, ax)
	a = m.M
	Fn7894(m, ci)
	a = m.M
	A4 = m.G3
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	A6 = Fn7925(m, ce, A5)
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
	Fn7926(m, ce, A7, A8, A9)
	a = m.M
	goto aX
aY:
	ci = 0
	goto n
dn:
	A1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	A2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn7926(m, b6, A1, A2, A3)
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
	Fn7894(m, xJ)
	a = m.M
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fq
	xK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn7894(m, xK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fq
	xL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn7894(m, xL)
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
	xT = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[52])))
	xU = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[79])))
	xV = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[31])))
	xW = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[118])))
	R = Fn7919(m, c7+810208, eh, xT, eh, xU, xV, xW)
	a = m.M
	if R == 0 {
		c = 237
		goto a
	}
	xX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	xY = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[119])))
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
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[116])))
	kO = Fn7920(m, x1)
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
	*(*int32)(unsafe.Add(a, uint32(R)+72)) = x3 + 4257
	kP = 0
	kQ = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[31])))
	x5 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[52])))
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
	x7 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[34])))
	kT = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[120])))
	x8 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[79])))
	x9 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[121])))
	o = Fn7928(m, 0, x7, kT, kT, x8, x9)
	a = m.M
	if o == 0 {
		c = 273
		goto a
	}
	ya = *(*int32)(unsafe.Add(a, uint32(o)+4))
	yb = m.G23
	yc = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[122])))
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
	yi = m.G23
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[34])))
	kZ = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[123])))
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
	yl = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[124])))
	ym = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[79])))
	yn = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[31])))
	yo = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[125])))
	a2 = Fn7919(m, c8+810224, 2, yl, ej, ym, yn, yo)
	a = m.M
	if a2 == ej {
		L = fs
		N = o
		O = ej
		goto i
	}
	yp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	a3 = Fn7929(m, a2)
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
	yr = m.G23
	ys = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[126])))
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
	yv = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[127])))
	yw = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[79])))
	yx = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[31])))
	yy = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[128])))
	a4 = Fn7919(m, c9+810240, 1, yv, ft, yw, yx, yy)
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
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[129])))
	yC = Fn7930(m, o, yB, a4)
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
	yD = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[130])))
	yE = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[79])))
	yF = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[31])))
	yG = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[131])))
	as = Fn7919(m, da+810256, ek, yD, ek, yE, yF, yG)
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
	yJ = m.G23
	yK = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[132])))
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
	yN = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[133])))
	yO = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[79])))
	yP = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[31])))
	yQ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[134])))
	at = Fn7919(m, db+810272, el, yN, el, yO, yP, yQ)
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
	yT = m.G23
	yU = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[135])))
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
	yX = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[34])))
	yY = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[120])))
	lq = 273
	yZ = m.G10
	a5 = Fn7931(m, yZ, yY, yX, o)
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
	y1 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[31])))
	y2 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[120])))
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
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[120])))
	dc = Fn7920(m, y5)
	a = m.M
	if dc == 0 {
		c = lx
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ca = Fn7923(m, dc, b+68, -2147483648)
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
	y6 = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[31])))
	y7 = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[58])))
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
	y9 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[136])))
	za = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[79])))
	zb = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[31])))
	zc = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[137])))
	a6 = Fn7919(m, dd+810288, fu, y9, fu, za, zb, zc)
	a = m.M
	if a6 == 0 {
		c = 297
		goto a
	}
	zd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	lE = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[31])))
	zf = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[136])))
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
	zh = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[138])))
	zi = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[79])))
	zj = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[31])))
	zk = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[139])))
	a7 = Fn7919(m, de+810304, fv, zh, fv, zi, zj, zk)
	a = m.M
	if a7 == 0 {
		c = 313
		goto a
	}
	zl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	lH = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[31])))
	zn = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[138])))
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
	zp = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[140])))
	zq = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[79])))
	zr = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[31])))
	zs = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[141])))
	a8 = Fn7919(m, df+810320, fw, zp, fw, zq, zr, zs)
	a = m.M
	if a8 == 0 {
		c = 359
		goto a
	}
	zt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	lK = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[31])))
	zv = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[140])))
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
	zx = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[34])))
	lN = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[53])))
	zy = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[79])))
	zz = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[142])))
	h = Fn7928(m, 0, zx, lN, lN, zy, zz)
	a = m.M
	if h == 0 {
		c = 369
		goto a
	}
	zA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zB = m.G23
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[143])))
	lQ = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[123])))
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
	zF = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[138])))
	cb = Fn7920(m, zF)
	a = m.M
	if cb == 0 {
		S = lS
		T = h
		U = fx
		goto j
	}
	lT = 0
	zG = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[129])))
	zI = Fn7930(m, h, zH, cb)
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
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[66])))
	dh = Fn7920(m, zK)
	a = m.M
	if dh == en {
		L = dg
		N = h
		O = en
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cc = Fn7923(m, dh, b+68, -2147483648)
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
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[140])))
	di = Fn7920(m, zM)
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
	a9 = Fn7923(m, cc, b+68, -2147483647)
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
	zO = m.G23
	zP = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[132])))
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
	zS = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[144])))
	zT = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[79])))
	zU = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[31])))
	zV = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[145])))
	au = Fn7919(m, dj+810336, eo, zS, eo, zT, zU, zV)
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
	zY = m.G23
	zZ = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[146])))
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
	z2 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[147])))
	z3 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[79])))
	z4 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[31])))
	z5 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[148])))
	aa = Fn7919(m, dk+810352, ep, z2, ep, z3, z4, z5)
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
	fy = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = fy
	mf = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < mf {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = mf + 1
dR:
	z8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z9 = m.G23
	Aa = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[150])))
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
	Ad = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[151])))
	Ae = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[79])))
	Af = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[31])))
	Ag = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[152])))
	av = Fn7919(m, dl+810368, eq, Ad, eq, Ae, Af, Ag)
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
	Aj = m.G23
	Ak = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[135])))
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
	An = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[153])))
	Ao = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[79])))
	Ap = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[31])))
	Aq = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[154])))
	aw = Fn7919(m, dm+810384, er, An, er, Ao, Ap, Aq)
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
	At = m.G23
	Au = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[155])))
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
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[73])))
	cd = Fn7920(m, Ay)
	a = m.M
	if cd == fA {
		L = fz
		N = h
		O = fA
		goto i
	}
	ba = Fn7929(m, cd)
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
	AA = m.G23
	AB = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[156])))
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
	AE = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[34])))
	AF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[53])))
	mF = 369
	AG = m.G10
	bb = Fn7931(m, AG, AF, AE, h)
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
	AI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[31])))
	AJ = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[53])))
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
	Fn7924(m, ce, b+52, b+56, b+60)
	a = m.M
	es = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = AL
	AM = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = AM
	AN = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = AN
	fB = 0
	AO = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[114])))
	ax = Fn7917(m, AO, b+64, 3)
	a = m.M
	if ax == fB {
		ci = fB
		goto n
	}
	fC = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[120])))
	mN = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[58])))
	mO = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[53])))
	cf = Fn7918(m, ax, mO)
	a = m.M
	if cf == 0 {
		ci = fB
		goto n
	}
	AP = m.G1
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[31])))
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
	cg = Fn7918(m, ax, mN)
	a = m.M
	if cg == 0 {
		goto aY
	}
	AS = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[31])))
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
	ch = Fn7918(m, ax, mM)
	a = m.M
	if ch == 0 {
		goto aY
	}
	AV = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[31])))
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
	Fn7894(m, AY)
	a = m.M
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fD
	AZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn7894(m, AZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fD
	A0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn7894(m, A0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fD
	goto aX
dt:
	m2 = 450
	Bd = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[138])))
	cj = Fn7920(m, Be)
	a = m.M
	if cj == 0 {
		L = m2
		N = n
		O = m0
		goto i
	}
	m3 = 0
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[129])))
	Bh = Fn7930(m, n, Bg, cj)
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
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[140])))
	bc = Fn7920(m, Bj)
	a = m.M
	if bc == 0 {
		P = m6
		Q = n
		goto h
	}
	Bk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Bl = m.G23
	Bm = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[132])))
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
	Bp = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[157])))
	Bq = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[79])))
	Br = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[31])))
	Bs = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[158])))
	ay = Fn7919(m, dn+810400, ev, Bp, ev, Bq, Br, Bs)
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
	Bv = m.G23
	Bw = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[159])))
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
	Bz = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[160])))
	BA = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[79])))
	BB = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[31])))
	BC = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[161])))
	ab = Fn7919(m, do+810416, ew, Bz, ew, BA, BB, BC)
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
	fE = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = fE
	nj = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < nj {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = nj + 1
d8:
	BF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	BG = m.G23
	BH = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[150])))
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
	BK = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[162])))
	BL = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[79])))
	BM = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[31])))
	BN = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[163])))
	ck = Fn7919(m, dp+810432, ex, BK, ex, BL, BM, BN)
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
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[164])))
	bd = Fn7923(m, BQ, b+68, -2147483647)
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
	BS = m.G23
	BT = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[165])))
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
	BX = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[73])))
	cl = Fn7920(m, BX)
	a = m.M
	if cl == fH {
		L = fG
		N = n
		O = fH
		goto i
	}
	be = Fn7929(m, cl)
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
	BZ = m.G23
	B0 = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[156])))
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
	B3 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[34])))
	B4 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[54])))
	nF = 443
	B5 = m.G10
	bf = Fn7931(m, B5, B4, B3, n)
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
	B7 = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[31])))
	B8 = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[54])))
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
	Ca = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[166])))
	Cb = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[79])))
	Cc = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[31])))
	Cd = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[167])))
	bg = Fn7919(m, dq+810448, fI, Ca, fI, Cb, Cc, Cd)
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
	Cf = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[31])))
	Cg = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[166])))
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
	Ci = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[168])))
	Cj = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[79])))
	Ck = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[31])))
	Cl = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[169])))
	bh = Fn7919(m, dr+810464, fJ, Ci, fJ, Cj, Ck, Cl)
	a = m.M
	if bh == 0 {
		c = 505
		goto a
	}
	Cm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	nP = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[31])))
	Co = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[168])))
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
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[62])))
	cm = Fn7920(m, Cr)
	a = m.M
	if cm == 0 {
		c = 520
		goto a
	}
	nS = 0
	Cs = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[170])))
	cn = Fn7932(m, cm, Ct, nS)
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
	Cu = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[31])))
	Cv = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[171])))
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
	Cx = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[172])))
	Cy = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[79])))
	Cz = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[31])))
	CA = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[173])))
	B = Fn7919(m, ds+810480, ey, Cx, ey, Cy, Cz, CA)
	a = m.M
	if B == 0 {
		c = 522
		goto a
	}
	CB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	CC = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[174])))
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
	CF = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[175])))
	co = Fn7923(m, CF, b+68, -2147483648)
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
	CH = m.G11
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
	CJ = m.G15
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
	CL = m.G16
	n8 = *(*int32)(unsafe.Add(a, uint32(CL)))
	if 1073741823 < n8 {
		goto eg
	}
	CM = m.G16
	*(*int32)(unsafe.Add(a, uint32(CM))) = n8 + 1
eg:
	CN = m.G16
	*(*int32)(unsafe.Add(a, uint32(fK)+16)) = CN
	CO = m.G10
	n9 = *(*int32)(unsafe.Add(a, uint32(CO)))
	if 1073741823 < n9 {
		goto eh
	}
	CP = m.G10
	*(*int32)(unsafe.Add(a, uint32(CP))) = n9 + 1
eh:
	CQ = m.G10
	*(*int32)(unsafe.Add(a, uint32(fK)+20)) = CQ
	CR = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[176])))
	oa = Fn7933(m, CS)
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
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = CU + 4258
	ob = 0
	oc = m.G1
	CV = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[31])))
	CW = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[172])))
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
	CY = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[51])))
	CZ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[79])))
	C0 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[31])))
	C1 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[177])))
	az = Fn7919(m, dt+810496, of, CY, of, CZ, C0, C1)
	a = m.M
	if az == 0 {
		c = 555
		goto a
	}
	C2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	C3 = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(az)+64)) = fL
	og = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < og {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = og + 1
ei:
	oh = 0
	oi = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[31])))
	C5 = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[51])))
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
	C7 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[179])))
	C8 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[79])))
	C9 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[31])))
	Da = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[180])))
	bi = Fn7919(m, du+810512, fM, C7, fM, C8, C9, Da)
	a = m.M
	if bi == 0 {
		c = 604
		goto a
	}
	Db = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	ol = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[31])))
	Dd = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[179])))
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
	Fn7924(m, cq, b+60, b+56, b+52)
	a = m.M
	oo = m.G1
	Df = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Df
	fN = 0
	Dg = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[114])))
	cr = Fn7917(m, Dg, b+64, 1)
	a = m.M
	if cr == fN {
		fO = fN
		goto bO
	}
	Dh = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[179])))
	cs = Fn7918(m, cr, op)
	a = m.M
	if cs == 0 {
		fO = fN
		goto bO
	}
	Di = m.G1
	Dj = *(*int32)(unsafe.Add(a, uint32(Di)+uint32(_consts[31])))
	Dk = m.Env.PyDict_SetItem(m, Dj, op, cs)
	a = m.M
	if 0 <= Dk {
		goto ej
	}
	fO = cs
bO:
	Fn7894(m, fO)
	a = m.M
	Fn7894(m, cr)
	a = m.M
	Dl = m.G3
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)))
	Dn = Fn7925(m, cq, Dm)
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
	Fn7926(m, cq, Do, Dp, Dq)
	a = m.M
ek:
	fQ = 0
	dv = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[49])))
	Dv = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[79])))
	Dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[31])))
	Dx = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[181])))
	bj = Fn7919(m, dv+810528, fQ, Du, fQ, Dv, Dw, Dx)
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
	Fn7894(m, Dr)
	a = m.M
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fP
	Ds = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn7894(m, Ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fP
	Dt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn7894(m, Dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fP
	goto ek
el:
	Dy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	ox = m.G1
	Dz = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[31])))
	DA = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[49])))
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
	DC = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[182])))
	DD = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[79])))
	DE = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[31])))
	DF = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[183])))
	bk = Fn7919(m, dw+810544, fR, DC, fR, DD, DE, DF)
	a = m.M
	if bk == 0 {
		c = 756
		goto a
	}
	DG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	oA = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[31])))
	DI = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[182])))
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
	DK = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[184])))
	DL = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[79])))
	DM = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[31])))
	DN = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[185])))
	aA = Fn7919(m, dx+810560, oD, DK, oD, DL, DM, DN)
	a = m.M
	if aA == 0 {
		c = 783
		goto a
	}
	DO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	DP = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = fS
	oE = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < oE {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = oE + 1
em:
	oF = 0
	oG = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[31])))
	DR = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[184])))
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
	DT = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[186])))
	DU = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[79])))
	DV = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[31])))
	DW = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[187])))
	bl = Fn7919(m, dy+810576, fT, DT, fT, DU, DV, DW)
	a = m.M
	if bl == 0 {
		c = 828
		goto a
	}
	DX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	oJ = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[31])))
	DZ = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[186])))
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
	D1 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[188])))
	D2 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[79])))
	D3 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[31])))
	D4 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[189])))
	bm = Fn7919(m, dz+810592, fU, D1, fU, D2, D3, D4)
	a = m.M
	if bm == 0 {
		c = 870
		goto a
	}
	D5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	oM = m.G1
	D6 = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[31])))
	D7 = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[188])))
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
	D9 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[55])))
	Ea = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[79])))
	Eb = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[31])))
	Ec = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[190])))
	bn = Fn7919(m, dA+810608, fV, D9, fV, Ea, Eb, Ec)
	a = m.M
	if bn == 0 {
		c = 896
		goto a
	}
	Ed = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	oP = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[31])))
	Ef = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[55])))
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
	Eh = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[34])))
	oT = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[56])))
	Ei = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[79])))
	Ej = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[191])))
	p = Fn7928(m, oS, Eh, oT, oT, Ei, Ej)
	a = m.M
	if p == 0 {
		c = 1016
		goto a
	}
	dB = m.G1
	oU = 0
	Ek = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[192])))
	El = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[79])))
	Em = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[31])))
	En = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[193])))
	aB = Fn7919(m, dB+810624, oU, Ek, oU, El, Em, En)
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
	Eq = m.G23
	Er = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[194])))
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
	Eu = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[195])))
	Ev = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[79])))
	Ew = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[31])))
	Ex = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[196])))
	ac = Fn7919(m, dC+810640, fW, Eu, fW, Ev, Ew, Ex)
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
	fX = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = fX
	o0 = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < o0 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = o0 + 1
eq:
	EA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	EB = m.G23
	EC = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[197])))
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
	EF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[198])))
	EG = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[79])))
	EH = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[31])))
	EI = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[199])))
	ad = Fn7919(m, dD+810656, fY, EF, fY, EG, EH, EI)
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
	fZ = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = fZ
	o6 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < o6 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = o6 + 1
eu:
	EL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	EM = m.G23
	EN = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[150])))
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
	EQ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[200])))
	ER = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[79])))
	ES = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[31])))
	ET = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[201])))
	ct = Fn7919(m, dE+810672, eB, EQ, eB, ER, ES, ET)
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
	EW = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[164])))
	bo = Fn7923(m, EW, b+68, -2147483647)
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
	EY = m.G23
	EZ = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[165])))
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
	E2 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[202])))
	E3 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[79])))
	E4 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[31])))
	E5 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[203])))
	aC = Fn7919(m, dF+810688, f0, E2, f0, E3, E4, E5)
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
	E8 = m.G23
	E9 = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[132])))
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
	Fc = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[34])))
	Fd = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[56])))
	Fe = m.G10
	bp = Fn7931(m, Fe, Fd, Fc, p)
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
	Fg = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[31])))
	Fh = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[56])))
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
	Fj = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[34])))
	px = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[204])))
	Fk = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[79])))
	l = Fn7928(m, f1, Fj, px, px, Fk, f1)
	a = m.M
	if l == 0 {
		c = 1054
		goto a
	}
	dG = m.G1
	py = 0
	Fl = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[205])))
	Fm = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[79])))
	Fn = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[31])))
	Fo = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[206])))
	aD = Fn7919(m, dG+810704, py, Fl, py, Fm, Fn, Fo)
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
	Fr = m.G23
	Fs = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[194])))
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
	Fv = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[207])))
	Fw = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[79])))
	Fx = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[31])))
	Fy = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[208])))
	aE = Fn7919(m, dH+810720, f3, Fv, f3, Fw, Fx, Fy)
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
	FB = m.G23
	FC = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[132])))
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
	FF = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[209])))
	FG = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[79])))
	FH = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[31])))
	FI = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[210])))
	aF = Fn7919(m, dI+810736, f4, FF, f4, FG, FH, FI)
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
	FL = m.G23
	FM = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(FM)+uint32(_consts[146])))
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
	FP = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[211])))
	FQ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[79])))
	FR = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[31])))
	FS = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[212])))
	aG = Fn7919(m, dJ+810752, f5, FP, f5, FQ, FR, FS)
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
	FV = m.G23
	FW = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[213])))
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
	FZ = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[214])))
	F0 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[79])))
	F1 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[31])))
	F2 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[215])))
	cu = Fn7919(m, dK+810768, eC, FZ, eC, F0, F1, F2)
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
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[164])))
	bq = Fn7923(m, F5, b+68, -2147483647)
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
	F7 = m.G23
	F8 = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[216])))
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
	Gb = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[217])))
	Gc = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[79])))
	Gd = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[31])))
	Ge = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[218])))
	cv = Fn7919(m, dL+810784, eD, Gb, eD, Gc, Gd, Ge)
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
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[164])))
	br = Fn7923(m, Gh, b+68, -2147483647)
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
	Gj = m.G23
	Gk = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[197])))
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
	Gn = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[34])))
	Go = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[204])))
	Gp = m.G10
	bs = Fn7931(m, Gp, Go, Gn, l)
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
	Gr = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[31])))
	Gs = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[204])))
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
	Gv = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[175])))
	cw = Fn7923(m, Gv, b+68, -2147483648)
	a = m.M
	if cw == 0 {
		c = 1135
		goto a
	}
	qi = 0
	qj = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[31])))
	Gx = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[219])))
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
	Gz = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[34])))
	qm = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[57])))
	GA = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[79])))
	q = Fn7928(m, f6, Gz, qm, qm, GA, f6)
	a = m.M
	if q == 0 {
		c = 1137
		goto a
	}
	dM = m.G1
	qn = 0
	GB = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[220])))
	GC = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[79])))
	GD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[31])))
	GE = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[221])))
	aH = Fn7919(m, dM+810800, qn, GB, qn, GC, GD, GE)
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
	GH = m.G23
	GI = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[194])))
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
	GL = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[222])))
	GM = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[79])))
	GN = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[31])))
	GO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[223])))
	aI = Fn7919(m, dN+810816, f8, GL, f8, GM, GN, GO)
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
	GR = m.G23
	GS = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[224])))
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
	GV = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[225])))
	GW = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[79])))
	GX = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[31])))
	GY = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[226])))
	ae = Fn7919(m, dO+810832, f9, GV, f9, GW, GX, GY)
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
	ga = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = ga
	qy = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < qy {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = qy + 1
e2:
	G8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	G9 = m.G23
	Ha = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[150])))
	if G8 != G9 {
		goto e3
	}
	Hb = m.Env.PyDict_SetItem(m, q, qz, ae)
	a = m.M
	qA = Hb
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
	Hc = m.Env.PyObject_SetItem(m, q, qz, ae)
	a = m.M
	qA = Hc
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
	Hd = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[73])))
	cx = Fn7920(m, He)
	a = m.M
	if cx == 0 {
		i = 1180
		j = 0
		k = q
		goto c
	}
	bt = Fn7929(m, cx)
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
	Hf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Hg = m.G23
	Hh = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[156])))
	if Hf != Hg {
		goto e6
	}
	Hi = m.Env.PyDict_SetItem(m, q, qH, bt)
	a = m.M
	qI = Hi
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
	Hj = m.Env.PyObject_SetItem(m, q, qH, bt)
	a = m.M
	qI = Hj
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
	Hk = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[34])))
	Hl = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[57])))
	Hm = m.G10
	bu = Fn7931(m, Hm, Hl, Hk, q)
	a = m.M
	if bu == 0 {
		i = 1137
		j = 0
		k = q
		goto c
	}
	Hn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	qN = 0
	qO = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[31])))
	Hp = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[57])))
	Hq = m.Env.PyDict_SetItem(m, Ho, Hp, bu)
	a = m.M
	if !(qN <= Hq) {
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
	Hr = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[227])))
	Hs = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[79])))
	Ht = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[31])))
	Hu = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[228])))
	bv = Fn7919(m, dP+810848, gb, Hr, gb, Hs, Ht, Hu)
	a = m.M
	if bv == 0 {
		c = 1182
		goto a
	}
	Hv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	qT = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[31])))
	Hx = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[227])))
	Hy = m.Env.PyDict_SetItem(m, Hw, Hx, bv)
	a = m.M
	if !(0 <= Hy) {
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
	Hz = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(Hz)+uint32(_consts[227])))
	cy = Fn7920(m, HA)
	a = m.M
	if cy == 0 {
		goto aW
	}
	HB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[52])))
	dQ = Fn7920(m, HC)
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
	cz = Fn7923(m, cy, b+68, -2147483647)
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
	HD = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[31])))
	HE = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[52])))
	HF = m.Env.PyDict_SetItem(m, HD, HE, cz)
	a = m.M
	if !(q0 <= HF) {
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
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[227])))
	gd = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[30])))
	HG = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	q6 = *(*int32)(unsafe.Add(a, uint32(HG)+76))
	if q6 == 0 {
		goto e9
	}
	HH = m.T0[q6].(func(*base.Module, int32, int32, int32) int32)(m, gd, q5, 0)
	a = m.M
	q7 = HH
fa:
	ge = 0
	if ge <= q7 {
		goto fb
	}
	c = 1199
	goto a
e9:
	HI = m.Env.PyObject_SetAttr(m, gd, q5, int32(0))
	a = m.M
	q7 = HI
	goto fa
fb:
	cA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn7924(m, cA, b+52, b+56, b+60)
	a = m.M
	q8 = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = HJ
	HK = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[114])))
	cB = Fn7917(m, HK, b+64, 1)
	a = m.M
	if cB == 0 {
		gf = ge
		goto cr
	}
	HL = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[52])))
	cC = Fn7918(m, cB, q9)
	a = m.M
	if cC == 0 {
		gf = ge
		goto cr
	}
	HM = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[31])))
	HO = m.Env.PyDict_SetItem(m, HN, q9, cC)
	a = m.M
	if 0 <= HO {
		goto fc
	}
	gf = cC
cr:
	Fn7894(m, gf)
	a = m.M
	Fn7894(m, cB)
	a = m.M
	HP = m.G3
	HQ = *(*int32)(unsafe.Add(a, uint32(HP)))
	HR = Fn7925(m, cA, HQ)
	a = m.M
	if HR == 0 {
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
	HS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	HU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn7926(m, cA, HS, HT, HU)
	a = m.M
fd:
	cD = m.Env.PyDict_New(m)
	a = m.M
	if cD == 0 {
		goto e
	}
	rh = 0
	ri = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[31])))
	HZ = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[229])))
	H0 = m.Env.PyDict_SetItem(m, HY, HZ, cD)
	a = m.M
	if rh <= H0 {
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
	HV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn7894(m, HV)
	a = m.M
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gg
	HW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn7894(m, HW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gg
	HX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn7894(m, HX)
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
	Ih = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ih != 0 {
		goto l
	}
	Ii = m.G1
	Ij = m.G3
	Ik = *(*int32)(unsafe.Add(a, uint32(Ij)))
	m.Env.PyErr_SetString(m, Ik, Ii+19749)
	a = m.M
	goto l
cz:
	rT = 0
	goto cA
}
func Fn12246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fT, b, cb, fU, aH, cc, a9, cd, ba, ce, fV, fW, bb, cf, bc, cg int32
	var aI, fX, fY, fZ, f0, f1, ch, bd, be, ci, f2, cj, ck, bf, T, U int32
	var f3, f4, f5, f6, cl, bg, c, cm, cn, aJ, co, f7, cp, cq, al, f8 int32
	var f9, cr, cs, ct, cu, cv, cw, d, cx, cy, cz, ga, bh, gb, am, cA int32
	var cB, gc, gd, ge, cC, bi, cD, t, gf, aK, gg, gh, gi, gj, gk, cE int32
	var cF, cG, cH, an, bj, cI, gl, gm, gn, gp, gq, cJ, cK, cL, bk, cM int32
	var bl, V, cN, gr, cO, cP, cQ, bm, gs, gt, z, bn, gu, cR, gv, cS int32
	var gw, gx, u, cT, cU, bo, gy, gz, gA, gB, cV, bp, cW, cX, bq, cY int32
	var cZ, c0, c1, gC, aL, gD, gE, br, bs, c2, c3, c4, c5, ao, bt, c6 int32
	var c7, gF, gG, gH, gI, bu, c8, c9, bv, da, db, aM, dc, dd, bw, de int32
	var df, j, dg, gJ, gK, gL, bx, gM, dh, aN, di, by, gN, gO, W, bz int32
	var dj, dk, dl, dm, ap, i, dn, gP, gQ, do, dp, dq, gR, aO, bA, dr int32
	var aP, ds, gS, gT, X, dt, du, dv, k, dw, gU, dx, gV, gW, gX, gY int32
	var gZ, g0, A, dy, dz, dA, bB, bC, Y, Z, aa, g1, g2, g3, e, dB int32
	var aQ, g4, g5, g6, g7, dC, dD, dE, dF, dG, dH, g8, g9, B, ha, dI int32
	var hb, dJ, hc, hd, v, dK, dL, he, hf, aR, bD, dM, dN, dO, dP, aq int32
	var dQ, dR, dS, hg, hh, hi, hj, dT, dU, aS, dV, dW, hk, hl, hm, hn int32
	var C, ho, dX, hp, dY, hq, hr, w, dZ, d0, d1, hs, ht, ar, as, d2 int32
	var d3, bE, bF, d4, d5, aT, N, at, aU, hu, hv, hw, d6, d7, d8, hx int32
	var au, d9, ea, eb, hy, hz, D, hA, hB, bG, bH, ec, ed, ee, ef, eg int32
	var av, bI, eh, l, ei, ej, hC, hD, hE, hF, ek, el, em, en, eo, hG int32
	var hH, ep, eq, bJ, hI, bK, er, es, et, E, hJ, hK, F, hL, hM, bL int32
	var bM, eu, ev, ew, ex, aw, bN, ey, ez, hN, bO, eA, eB, hO, bP, eC int32
	var eD, eE, eF, bQ, bR, eG, hP, hQ, n, hR, hS, hT, hU, eH, eI, eJ int32
	var eK, eL, bS, eM, hV, hW, G, hX, hY, bT, bU, eN, eO, eP, eQ, eR int32
	var ax, bV, eS, aV, eT, eU, eV, eW, eX, hZ, h0, H, bW, h1, eY, h2 int32
	var eZ, h3, h4, x, e0, e1, e2, h5, h6, bX, bY, e3, e4, e5, e6, e7 int32
	var ay, bZ, e8, h7, h8, h9, aW, e9, fa, b0, fb, fc, b1, ia, ib, I int32
	var ic, id, b2, b3, fd, fe, ff, fg, az, fh, b4, fi, o, fj, fk, b5 int32
	var ie, ig, ih, ii, fl, fm, fn, fo, fp, ij, ik, fq, fr, fs, ft, fu int32
	var aA, aB, O, P, Q, ab, b6, f, g, h, p, q, r, s, fv, fw int32
	var fx, fy, fz, fA, ac, ad, aC, ae, aD, aE, af, R, il, im, fB, in int32
	var aX, b7, aY, aZ, a0, a1, b8, fC, ag, ah, ai, J, K, fD, fE, fF int32
	var fG, aj, S, ak, io, a2, b9, ca, a3, fH, L, y, fI, fJ, a4, fK int32
	var fL, a5, fM, fN, aF, a6, ip, iq, ir, a7, fO, fP, a8, fQ, fR, fS int32
	var aG int32
	var is int64
	_, _, _, _ = fZ, f8, gX, ir
	fT = m.G0
	b = fT - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cb = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fU
	is = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = is
	if l3 == 0 {
		goto B
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto i
	}
	if aH == 0 {
		goto B
	}
	cc = l1 + l2<<2
	switch l2 {
	case 0:
		goto aF
	case 1:
		goto C
	case 2:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI + 53929
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI + 26280
	fX = m.G26
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_Format(m, fY, aI+98397, b+16)
	a = m.M
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a8 == 0 {
		goto p
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fQ {
		goto p
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fR
	if fR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
p:
	fS = m.G1
	Fn12152(m, fS+53904, 41, fS+3385)
	a = m.M
	aG = 0
k:
	m.G0 = b + 128
	return aG
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a7 == 0 {
		goto j
	}
	fO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fO {
		goto j
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fP
	if fP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6 + 53929
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6 + 26280
	ip = m.G26
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_Format(m, iq, a6+98397, b+48)
	a = m.M
	goto i
aI:
	aF = T + 2
	goto e
aJ:
	aF = T + 3
	goto e
l:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	cn = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[232])))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[233])))
	if co < 1 {
		goto D
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if f7 != 12 {
		goto D
	}
	cp = m.G1
	cq = co + -1
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[233]))) = cq
	al = *(*int32)(unsafe.Add(a, uint32(cp+1006036+cq<<2)+808))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(al))) = 0
	f8 = m.Env.PyObject_Init(m, al, aJ)
	a = m.M
	m.Env.PyObject_GC_Track(m, al)
	a = m.M
	d = al
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg
	cx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cx {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cx + 1
aL:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cy + 1
aM:
	cz = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[234])))
	bh = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[235])))
	gb = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, ga, bh, gb)
	a = m.M
	if am == 0 {
		goto aN
	}
	cA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cA {
		t = am
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cA + 1
	t = am
E:
	gf = m.Env.PyObject_IsInstance(m, c, t)
	a = m.M
	if gf != 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gg = m.G13
	if aK == gg {
		goto q
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+87)))
	if gh&1 != 0 {
		goto q
	}
	gi = m.G12
	if aK != gi {
		goto aO
	}
	cE = 0
aP:
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		goto F
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cH
	if cE == cH {
		goto G
	}
	an = d + 8
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(bj)+84))
	if cI&268435456 != 0 {
		goto r
	}
	gl = m.G25
	if bj == gl {
		goto r
	}
	if cI&134217728 != 0 {
		goto r
	}
	gm = m.G25
	gn = m.Env.PyType_IsSubtype(m, bj, gm)
	a = m.M
	if gn == 0 {
		goto aQ
	}
r:
	gp = *(*int32)(unsafe.Add(a, uint32(an)))
	gq = m.G5
	if gp != gq {
		goto aR
	}
	j = c
H:
	dg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gJ = m.G25
	if dg == gJ {
		goto aS
	}
	gK = m.G25
	gL = m.Env.PyType_IsSubtype(m, dg, gK)
	a = m.M
	if gL == 0 {
		goto aT
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	gM = m.G17
	dh = Fn12145(m, gM, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	if dh != 0 {
		by = dh
		goto s
	}
	aN = 0
	ac = d
	ad = j
	aC = bx
	ae = aN
	aD = 65
	aE = aN
	af = aN
	R = aN
m:
	il = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn12133(m, il)
	a = m.M
	Fn12133(m, aE)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn12133(m, im)
	a = m.M
	Fn12133(m, aC)
	a = m.M
	fB = m.G1
	Fn12152(m, fB+53904, aD, fB+3385)
	a = m.M
	if R != 0 {
		goto aU
	}
	ag = ac
	ah = ad
	ai = 0
	J = ae
	K = af
n:
	if K == 0 {
		goto t
	}
	fD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fD {
		goto t
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fE
	if fE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	if J == 0 {
		goto u
	}
	fF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fF {
		goto u
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fG
	if fG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if ah == 0 {
		L = ag
		y = ai
		goto f
	}
	aj = ag
	S = ah
	ak = ai
g:
	io = *(*int32)(unsafe.Add(a, uint32(S)))
	a2 = aj
	b9 = io
	ca = S
	a3 = ak
aV:
	if 1073741823 < b9 {
		L = a2
		y = a3
		goto f
	}
	fH = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = fH
	if fH != 0 {
		L = a2
		y = a3
		goto f
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	L = a2
	y = a3
f:
	fI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fI {
		goto I
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fJ
	if fJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a4 == 0 {
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fK {
		goto v
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fL
	if fL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a5 == 0 {
		aG = y
		goto k
	}
	fM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fM {
		aG = y
		goto k
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fN
	if fN != 0 {
		aG = y
		goto k
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	aG = y
	goto k
J:
	ch = (2 - l2) & 3
	if ch == 0 {
		bf = l2
		goto aW
	}
	bd = l2
	be = b + 72 + l2<<2
	ci = ch
aX:
	f2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if f2 == 0 {
		aF = bd
		goto e
	}
	cj = bd + 1
	ck = ci + -1
	if ck != 0 {
		bd = cj
		be = be + 4
		ci = ck
		goto aX
	}
	bf = cj
aW:
	if uint32(l2+1) < 3 {
		goto l
	}
	T = bf
	U = b + 72 + bf<<2
aY:
	f3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if f3 == 0 {
		aF = T
		goto e
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if f4 != 0 {
		goto aZ
	}
	aF = T + 1
	goto e
aF:
	f0 = m.G1
	f1 = Fn12239(m, l3, cc, b+80, b+72, l2, aH, f0+53929)
	a = m.M
	if f1 < 0 {
		goto i
	}
	goto J
B:
	if l2 != 2 {
		goto aH
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cf {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cf + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cg {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cg + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	goto l
C:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ce {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ce + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	fV = m.G1
	fW = Fn12239(m, l3, cc, b+80, b+72, l2, aH, fV+53929)
	a = m.M
	if fW < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto J
aG:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cd {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cd + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	goto C
aZ:
	f5 = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if f5 == 0 {
		goto aI
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if f6 == 0 {
		goto aJ
	}
	cl = T + 4
	if cl != 2 {
		T = cl
		U = U + 16
		goto aY
	}
	goto l
K:
	if 1073741823 < b7 {
		ag = aX
		ah = aY
		ai = aZ
		J = a0
		K = a1
		goto n
	}
	fC = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = fC
	if fC != 0 {
		ag = aX
		ah = aY
		ai = aZ
		J = a0
		K = a1
		goto n
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	ag = aX
	ah = aY
	ai = aZ
	J = a0
	K = a1
	goto n
L:
	fA = 0
	ac = fv
	ad = c
	aC = fw
	ae = fx
	aD = fy
	aE = fz
	af = fA
	R = fA
	goto m
b:
	fv = p
	fw = q
	fx = 0
	fy = r
	fz = s
	goto L
a:
	p = f
	q = g
	r = h
	s = 0
	goto b
D:
	f9 = *(*int32)(unsafe.Add(a, uint32(aJ)+152))
	cr = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, aJ, 0)
	a = m.M
	if cr != 0 {
		d = cr
		goto aK
	}
	cs = 0
	ct = 41
	cu = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < cv {
		f = cu
		g = cs
		h = ct
		goto a
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv + 1
	p = cw
	q = cs
	r = ct
	s = 0
	goto b
aN:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto M
	}
	gc = m.G8
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, cB, gd)
	a = m.M
	if ge != 0 {
		goto a4
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cC
	cD = cC
a5:
	p = d
	q = cD
	r = 55
	s = 0
	goto b
M:
	bi = Fn12155(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bi
	if bi != 0 {
		t = bi
		goto E
	}
	cD = 0
	goto a5
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	a2 = d
	b9 = b6
	ca = c
	a3 = c
	goto aV
aQ:
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[236])))
	W = Fn12144(m, gO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	bz = 0
	dj = 66
	if W == bz {
		f = d
		g = bz
		h = dj
		goto a
	}
	dk = m.Env.PyObject_IsInstance(m, c, W)
	a = m.M
	if dk == -1 {
		f = d
		g = bz
		h = dj
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dl {
		goto O
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dm
	if dm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
O:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	if dk == ap {
		goto a6
	}
	i = Fn12249(m, d, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	dn = 67
	if i == 0 {
		ab = dn
		goto d
	}
	gP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gQ = m.G16
	if gP != gQ {
		goto a7
	}
	do = *(*int32)(unsafe.Add(a, uint32(i)))
	if do <= 1073741823 {
		goto a8
	}
	aP = i
w:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aj = d
	S = c
	ak = aP
	goto g
aR:
	bk = m.Env.PyObject_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	cM = 0
	bl = 58
	if bk == -1 {
		f = d
		g = cM
		h = bl
		goto a
	}
	V = m.Env.PyLong_FromSsize_t(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	if V == 0 {
		f = d
		g = cM
		h = bl
		goto a
	}
	cN = 0
	gr = *(*int32)(unsafe.Add(a, uint32(an)))
	cO = Fn12247(m, V, gr)
	a = m.M
	if cO < cN {
		f = d
		g = cN
		h = bl
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cP {
		goto P
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cQ
	if cQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
P:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	if cO != 0 {
		goto a9
	}
	j = c
	goto H
G:
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if cL <= 1073741823 {
		goto ba
	}
	L = d
	y = c
	goto f
q:
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cJ {
		goto Q
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cK
	if cK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto G
aO:
	gj = m.G12
	gk = m.Env.PyType_IsSubtype(m, aK, gj)
	a = m.M
	cE = base.B2i32(gk == 0)
	goto aP
ba:
	b6 = cL + 1
	goto N
a9:
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[237])))
	z = Fn12144(m, gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	bn = 59
	if z == 0 {
		f = d
		g = bm
		h = bn
		goto a
	}
	gu = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[238])))
	gv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if cS == 0 {
		goto bb
	}
	gw = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, z, cR)
	a = m.M
	u = gw
bc:
	if u == 0 {
		f = d
		g = bm
		h = bn
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cT {
		goto R
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cU
	if cU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(bo)+84))
	gz = m.G25
	if bo == gz {
		goto S
	}
	if gy&134217728 != 0 {
		goto S
	}
	gA = m.G25
	gB = m.Env.PyType_IsSubtype(m, bo, gA)
	a = m.M
	if gB == 0 {
		goto bd
	}
S:
	cV = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[239])))
	cW = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741824 <= cW {
		aL = bp
		goto T
	}
	cZ = bp
	c0 = cW
	c1 = cV + 1006252
be:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c0 + 1
	gC = *(*int32)(unsafe.Add(a, uint32(c1)))
	aL = gC
T:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	gD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gE = m.G32
	if gD == gE {
		goto bf
	}
	ao = u
	bt = 0
	c6 = b + 80 | 4
	c7 = -2147483645
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gH
	gI = Fn12145(m, ao, c6, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gI
	Fn12133(m, bt)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < c8 {
		goto U
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = c9
	if c9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
U:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	da = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < da {
		goto V
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = db
	if db != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
V:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aM == 0 {
		f = d
		g = bv
		h = bn
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dc {
		goto W
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dd
	if dd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
W:
	bw = Fn12248(m, c, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	if bw != 0 {
		goto bh
	}
	p = d
	q = bv
	r = 64
	s = 0
	goto b
bb:
	gx = m.Env.PyObject_GetAttr(m, z, cR)
	a = m.M
	u = gx
	goto bc
bd:
	cX = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[241])))
	cY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cY {
		aL = bq
		goto T
	}
	cZ = bq
	c0 = cY
	c1 = cX + 1006416
	goto be
bf:
	br = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c2 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = c2 + 1
bi:
	c3 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c3 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = c3 + 1
bj:
	c4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c4 {
		goto X
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c5
	if c5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	ao = br
	bt = bs
	c6 = b + 80
	c7 = 4
	goto bg
bh:
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		goto Y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = df
	if df != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	j = bw
	goto H
s:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aj = d
	S = j
	ak = by
	goto g
aT:
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < di {
		by = j
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = di + 1
	by = j
	goto s
d:
	p = d
	q = 0
	r = ab
	s = ap
	goto b
a6:
	ds = 68
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[242])))
	X = Fn12144(m, gT)
	a = m.M
	if X == 0 {
		ab = ds
		goto d
	}
	dt = m.Env.PyObject_IsInstance(m, c, X)
	a = m.M
	if dt == -1 {
		p = d
		q = X
		r = ds
		s = ap
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < du {
		goto Z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dv
	if dv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Z:
	if dt == 0 {
		goto bk
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto bl
	}
	p = d
	q = 0
	r = 69
	s = ap
	goto b
aa:
	if 1073741823 < bA {
		aP = aO
		goto w
	}
	dr = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dr
	if dr != 0 {
		aP = aO
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aP = aO
	goto w
a7:
	dq = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if dq == 0 {
		ab = dn
		goto d
	}
	gR = *(*int32)(unsafe.Add(a, uint32(i)))
	aO = dq
	bA = gR
	goto aa
a8:
	dp = do + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dp
	aO = i
	bA = dp
	goto aa
c:
	ac = d
	ad = c
	aC = A
	ae = aQ
	aD = P
	aE = Q
	af = O
	R = k
	goto m
h:
	O = aA
	P = aB
	Q = 0
	goto c
ab:
	O = e
	P = 79
	Q = Y
	goto c
x:
	aA = e
	aB = 84
	goto h
bk:
	eG = 90
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[243])))
	n = Fn12144(m, hQ)
	a = m.M
	if n == 0 {
		ab = eG
		goto d
	}
	hR = m.G33
	if n == hR {
		goto ac
	}
	hS = m.G34
	if n == hS {
		goto ac
	}
	hT = m.G5
	if n != hT {
		goto bm
	}
ac:
	hU = m.G33
	eJ = base.B2i32(n == hU)
bn:
	eK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eK {
		goto ad
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eL
	if eL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	if eJ == 0 {
		goto o
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bS
	eM = 91
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[244])))
	G = Fn12144(m, hW)
	a = m.M
	if G == bS {
		f = d
		g = bS
		h = eM
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hY = m.G32
	if hX == hY {
		goto bo
	}
	eR = b + 84
	ax = G
	bV = 0
	eS = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	aV = Fn12145(m, ax, eR, eS)
	a = m.M
	Fn12133(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	eT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eT {
		goto ae
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eU
	if eU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ae:
	if aV != 0 {
		goto bq
	}
	eV = 0
	p = d
	q = eV
	r = eM
	s = eV
	goto b
bl:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dw
	gU = m.G5
	if c != gU {
		goto br
	}
	dx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dx + 19215
	gV = m.G4
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, dx+98657, b)
	a = m.M
	gY = m.G5
	dz = gY
	dA = 70
bs:
	bB = 0
	ac = d
	ad = dz
	aC = bB
	ae = bB
	aD = dA
	aE = dw
	af = bB
	R = k
	goto m
bt:
	bC = b + 84
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	Z = Y
	aa = Y
af:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g3 = Fn12251(m, A, g1, b+120, b+124, b+116, g2)
	a = m.M
	switch g3 + 1 {
	case 0:
		ac = d
		ad = c
		aC = A
		ae = Z
		aD = dy
		aE = Y
		af = aa
		R = k
		goto m
	case 1:
		goto bu
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn12133(m, aa)
	a = m.M
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn12133(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dB
	g4 = m.G33
	if e == g4 {
		goto ag
	}
	g5 = m.G34
	if e == g5 {
		goto ag
	}
	g6 = m.G5
	if e != g6 {
		goto bv
	}
ag:
	g7 = m.G33
	dH = base.B2i32(e == g7)
bw:
	if dH != 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[237])))
	B = Fn12144(m, g9)
	a = m.M
	if B != 0 {
		goto by
	}
	aA = e
	aB = 72
	goto h
br:
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[245])))
	A = Fn12250(m, c, g0, b+112, b+108)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	dy = 70
	if A != 0 {
		goto bt
	}
	dz = c
	dA = dy
	goto bs
bu:
	dD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dD {
		goto ah
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dE
	if dE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ah:
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if dF <= 1073741823 {
		goto bz
	}
	ag = d
	ah = c
	ai = k
	J = Z
	K = aa
	goto n
bv:
	dC = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= dC {
		dH = dC
		goto bw
	}
	aA = e
	aB = 71
	goto h
bz:
	dG = dF + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dG
	aX = d
	b7 = dG
	aY = c
	aZ = k
	a0 = Z
	a1 = aa
	b8 = k
	goto K
y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Z = aQ
	aa = bR
	goto af
z:
	bR = bQ
	goto y
ai:
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
	bQ = eE
	goto z
bx:
	hk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(hk)+87)))
	if hl&16 != 0 {
		E = e
		goto aj
	}
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[237])))
	C = Fn12144(m, hn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	if C == 0 {
		goto ab
	}
	ho = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[238])))
	hp = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if dY == 0 {
		goto bA
	}
	hq = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, C, dX)
	a = m.M
	w = hq
bB:
	if w == 0 {
		goto ab
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dZ {
		goto ak
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d0
	if d0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d1
	hs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ht = m.G32
	if hs == ht {
		goto bC
	}
	aT = -2147483645
	N = w
	at = d1
	aU = b + 80 | 4
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hv
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	hw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hw
	d6 = Fn12145(m, N, aU, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d6
	Fn12133(m, at)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d7 {
		au = d6
		goto bD
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d8
	if d8 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bE:
	hx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	au = hx
bD:
	if au != 0 {
		goto bF
	}
	O = e
	P = 79
	Q = 0
	goto c
by:
	ha = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[238])))
	hb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hb)+72))
	if dJ == 0 {
		goto bG
	}
	hc = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, B, dI)
	a = m.M
	v = hc
bH:
	if v != 0 {
		goto bI
	}
	O = e
	P = 72
	Q = B
	goto c
bG:
	hd = m.Env.PyObject_GetAttr(m, B, dI)
	a = m.M
	v = hd
	goto bH
bI:
	dK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dK {
		goto al
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dL
	if dL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
al:
	he = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hf = m.G32
	if he == hf {
		goto bJ
	}
	aq = v
	dQ = 0
	dR = -2147483646
	dS = bC
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hh
	hi = Fn12145(m, aq, dS, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn12133(m, hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dT {
		goto am
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dU
	if dU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
am:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aS != 0 {
		goto bL
	}
	O = e
	P = 72
	Q = 0
	goto c
bJ:
	aR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	bD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dM {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dM + 1
bM:
	dN = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dN {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dN + 1
bN:
	dO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dO {
		goto an
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dP
	if dP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	aq = bD
	dQ = aR
	dR = 3
	dS = b + 80
	goto bK
bL:
	dV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dV {
		bQ = e
		goto z
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dW
	if dW == 0 {
		eE = e
		eF = aS
		goto ai
	}
	bR = e
	goto y
aj:
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[248])))
	F = Fn12144(m, hK)
	a = m.M
	if F != 0 {
		goto bO
	}
	O = E
	P = 88
	Q = Y
	goto c
bA:
	hr = m.Env.PyObject_GetAttr(m, C, dX)
	a = m.M
	w = hr
	goto bB
bC:
	ar = *(*int32)(unsafe.Add(a, uint32(w)+8))
	as = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d2 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = d2 + 1
bP:
	d3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d3 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = d3 + 1
bQ:
	bE = 4
	bF = b + 80
	d4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d4 {
		aT = bE
		N = ar
		at = as
		aU = bF
		goto A
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d5
	if d5 != 0 {
		aT = bE
		N = ar
		at = as
		aU = bF
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	aT = bE
	N = ar
	at = as
	aU = bF
	goto A
bF:
	d9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d9 {
		goto ao
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ea
	if ea != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eb
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[249])))
	D = Fn12144(m, hz)
	a = m.M
	if D == eb {
		goto x
	}
	hA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hB = m.G32
	if hA == hB {
		goto bR
	}
	eg = -2147483647
	av = D
	bI = 0
	eh = bC
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	l = Fn12145(m, av, eh, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	Fn12133(m, bI)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ei {
		goto ap
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ej
	if ej != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ap:
	if l == 0 {
		goto x
	}
	hC = m.G33
	if l == hC {
		goto aq
	}
	hD = m.G34
	if l == hD {
		goto aq
	}
	hE = m.G5
	if l != hE {
		goto bT
	}
aq:
	hF = m.G33
	el = base.B2i32(l == hF)
bU:
	em = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < em {
		goto ar
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = en
	if en != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eo
	if el == eo {
		Z = aQ
		aa = e
		goto af
	}
	hG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hH = m.G15
	if hG != hH {
		goto bV
	}
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ep {
		et = e
		goto bW
	}
	eq = ep + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = eq
	bK = eq
	er = e
bX:
	if 1073741823 < bK {
		goto as
	}
	es = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = es
	if es != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	et = er
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	E = et
	goto aj
bR:
	bG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ec {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ec + 1
bY:
	ed = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ed {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ed + 1
bZ:
	ee = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ee {
		goto at
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ef
	if ef != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	eg = 2
	av = bG
	bI = bH
	eh = b + 80
	goto bS
bT:
	ek = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if ek < 0 {
		goto x
	}
	el = ek
	goto bU
bV:
	bJ = m.Env.PyObject_Str(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
	if bJ == 0 {
		aA = e
		aB = 85
		goto h
	}
	hI = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = hI
	er = bJ
	goto bX
bO:
	hL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hM = m.G32
	if hL == hM {
		goto b0
	}
	aw = F
	bN = 0
	ey = -2147483646
	ez = bC
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	hN = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hN
	bO = Fn12145(m, aw, ez, ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	Fn12133(m, bN)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eA {
		goto au
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eB
	if eB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
au:
	if bO != 0 {
		goto b2
	}
	O = E
	P = 88
	Q = 0
	goto c
b0:
	bL = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eu {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eu + 1
b3:
	ev = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ev {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ev + 1
b4:
	ew = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ew {
		goto av
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ex
	if ex != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
av:
	aw = bL
	bN = bM
	ey = 3
	ez = b + 80
	goto b1
b2:
	hO = m.Env.PyDict_SetItem(m, k, E, bO)
	a = m.M
	if !(0 <= hO) {
		aA = E
		aB = 88
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eC = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eC {
		bQ = E
		goto z
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = eD
	if eD != 0 {
		bR = E
		goto y
	}
	eE = E
	eF = bP
	goto ai
bm:
	eH = 0
	eI = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if eH <= eI {
		eJ = eI
		goto bn
	}
	fv = d
	fw = n
	fx = eH
	fy = eG
	fz = 0
	goto L
o:
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[237])))
	H = Fn12144(m, h0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	bW = 92
	if H == 0 {
		ab = bW
		goto d
	}
	h1 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[238])))
	h2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if eZ == 0 {
		goto b5
	}
	h3 = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, H, eY)
	a = m.M
	x = h3
b6:
	if x == 0 {
		ab = bW
		goto d
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e0 {
		goto aw
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e1
	if e1 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aw:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e2
	h5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h6 = m.G32
	if h5 == h6 {
		goto b7
	}
	e7 = b + 84
	ay = x
	bZ = e2
	e8 = -2147483646
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h7
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h9
	aW = Fn12145(m, ay, e7, e8)
	a = m.M
	Fn12133(m, bZ)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e9 {
		goto ax
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fa
	if fa != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ax:
	b0 = 0
	if aW == b0 {
		f = d
		g = b0
		h = bW
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fb {
		goto ay
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fc
	if fc != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ay:
	b1 = 97
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[249])))
	I = Fn12144(m, ib)
	a = m.M
	if I == 0 {
		f = d
		g = b0
		h = b1
		goto a
	}
	ic = *(*int32)(unsafe.Add(a, uint32(I)+4))
	id = m.G32
	if ic == id {
		goto b9
	}
	az = I
	fh = b + 84
	b4 = 0
	fi = -2147483647
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	o = Fn12145(m, az, fh, fi)
	a = m.M
	Fn12133(m, b4)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fj {
		goto az
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fk
	if fk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
az:
	b5 = 0
	if o == b5 {
		f = d
		g = b5
		h = b1
		goto a
	}
	ie = m.G33
	if o == ie {
		goto aA
	}
	ig = m.G34
	if o == ig {
		goto aA
	}
	ih = m.G5
	if o != ih {
		goto cb
	}
aA:
	ii = m.G33
	fn = base.B2i32(o == ii)
cc:
	fo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fo {
		goto aB
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fp
	if fp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	if fn == 0 {
		goto cd
	}
	ij = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ik = m.G15
	if ij != ik {
		goto ce
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)))
	if fq <= 1073741823 {
		goto cf
	}
	L = d
	y = c
	goto f
bo:
	bT = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eN {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = eN + 1
cg:
	eO = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eO {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eO + 1
ch:
	eP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eP {
		goto aC
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eQ
	if eQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aC:
	eR = b + 80
	ax = bT
	bV = bU
	eS = 2
	goto bp
bq:
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eW {
		goto o
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eX
	if eX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto o
b5:
	h4 = m.Env.PyObject_GetAttr(m, H, eY)
	a = m.M
	x = h4
	goto b6
b7:
	bX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < e3 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = e3 + 1
ci:
	e4 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < e4 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = e4 + 1
cj:
	e5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e5 {
		goto aD
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e6
	if e6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aD:
	e7 = b + 80
	ay = bX
	bZ = bY
	e8 = 3
	goto b8
b9:
	b2 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fd {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fd + 1
ck:
	fe = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fe {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fe + 1
cl:
	ff = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ff {
		goto aE
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fg
	if fg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aE:
	az = b2
	fh = b + 80
	b4 = b3
	fi = 2
	goto ca
cb:
	fl = 0
	fm = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if fl <= fm {
		fn = fm
		goto cc
	}
	p = d
	q = o
	r = b1
	s = fl
	goto b
cd:
	fs = m.G5
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < ft {
		aj = d
		S = c
		ak = fs
		goto g
	}
	fu = m.G5
	*(*int32)(unsafe.Add(a, uint32(fu))) = ft + 1
	aj = d
	S = c
	ak = fu
	goto g
ce:
	fr = m.Env.PyObject_Str(m, c)
	a = m.M
	if fr != 0 {
		aj = d
		S = c
		ak = fr
		goto g
	}
	p = d
	q = b5
	r = 98
	s = 0
	goto b
cf:
	b6 = fq + 1
	goto N
aU:
	in = *(*int32)(unsafe.Add(a, uint32(R)))
	aX = ac
	b7 = in
	aY = ad
	aZ = 0
	a0 = ae
	a1 = af
	b8 = R
	goto K
}
