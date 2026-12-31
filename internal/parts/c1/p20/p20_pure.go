//go:build !arm64 && !amd64

package p20

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p19"
	"unsafe"
)

func Fn1126(m *base.Module, l0 int32) int32 {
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
	var F, G8, G9, cc, i0, i1, Ha, Hb, vX, vY, vZ, v0, Hc, Hd, i2, v1 int32
	var v2, He, Hf, Hg, Hh, v3, v4, v5, dB, v6, i3, Hi, Hj, cd, v7, Hk int32
	var v8, i4, v9, wa, wb, wc, i5, Hl, Hm, dC, aA, Hn, Ho, i6, i7, wd int32
	var we, i8, i9, ja, wf, wg, fx, fy, Hp, Hq, y, Hr, fz, jb, wh, wi int32
	var wj, wk, Hs, Ht, wl, wm, jc, wn, Hu, wo, jd, wp, wq, dD, Hv, Hw int32
	var Hx, Hy, je, wr, ws, Hz, HA, HB, jf, wt, jg, wu, wv, T, ww, wx int32
	var jh, HC, ji, jj, wy, wz, wA, wB, jk, HD, wC, wD, HE, HF, HG, wE int32
	var HH, HI, wF, wG, wH, wI, wJ, wK, wL, dE, jl, wM, wN, wO, wP, wQ int32
	var wR, HJ, ce, jm, fA, wS, wT, HK, jn, br, bs, aB, aC, wU, wV, wW int32
	var wX, bt, bu, dF, dG, dH, wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7 int32
	var jo, w8, fB, z, w9, HL, xa, xb, HM, HN, HO, dI, jp, xc, xd, HP int32
	var xe, HQ, HR, HS, HT, HU, xf, HV, xg, HW, dJ, xh, xi, HX, xj, HY int32
	var cf, fC, xk, xl, jq, HZ, H0, jr, js, jt, H1, H2, cg, ju, xm, xn int32
	var xo, H3, xp, xq, jv, xr, xs, xt, H4, H5, H6, H7, H8, H9, Ia, jw int32
	var xu, xv, aY, fD, xw, xx, Ib, fE, xy, jx, fF, Ic, xz, Id, xA, Ie int32
	var If, aj, jy, fG, fH, fI, jz, xB, xC, Ig, ch, xD, Ih, Ii, xE, xF int32
	var xG, Ij, fJ, jA, xH, Ik, Il, xI, Im, In, Io, Ip, Iq, Ir, fK, fL int32
	var xJ, xK, xL, xM, xN, ci, xO, xP, Is, It, xQ, xR, jB, xS, xT, jC int32
	var xU, xV, jD, xW, jE, jF, xX, xY, G, H, I, J, xZ, x0, h, i int32
	var j, k, x1, jG, jH, jI, jJ, jK, jL, fM, jM, aD, aE, aF, jN, aZ int32
	var a0, ak, a1, bv, al, am, an, fN, x2, x3, fO, x4, x5, fP, x6, x7 int32
	var fQ, x8, x9, fR, ya, yb, yc, yd, fS, ye, yf, fT, yg, yh, yi, yj int32
	var fU, yk, yl, fV, ym, yn, yo, yp, yq, yr, ys, jO, dK, dL, dM, dN int32
	var dO, yt, yu, dP, dQ, a2, a3, yv, yw, yx, yy int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = y7, za, zf, z8, At, Aw, AB, A1, Bj, Bm, Br, Cc, Cu, DJ, D3, D6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ec, EJ, EM, ER, Fg, Fj, FO, Gc, GL, Hy, HB, HG, H8, Ip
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
	c = Fn772(m, yI, dS, dT)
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
	Fn780(m, ys+76256, bv, ys+2244)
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
	yJ = m.G26
	if l0 == yJ {
		goto bs
	}
	yK = m.G14
	if l0 == yK {
		goto bs
	}
	yL = m.G5
	if l0 != yL {
		goto ej
	}
bs:
	yM = m.G26
	j7 = base.B2i32(l0 == yM)
ek:
	if j7 != 0 {
		goto el
	}
	g = l0
	f = 0
k:
	zo = m.G26
	if g == zo {
		goto bt
	}
	zp = m.G14
	if g == zp {
		goto bt
	}
	zq = m.G5
	if g != zq {
		goto em
	}
bt:
	zr = m.G26
	la = base.B2i32(g == zr)
en:
	if la == 0 {
		goto eo
	}
	d3 = 0
	o = Fn948(m, g, d3, d3)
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
	Ic = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[4])))
	Id = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	xA = *(*int32)(unsafe.Add(a, uint32(Id)+72))
	if xA == 0 {
		goto eu
	}
	Ie = m.T0[xA].(func(*base.Module, int32, int32) int32)(m, fF, xz)
	a = m.M
	aj = Ie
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
	yC = m.G20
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
	fX = Fn783(m, fW)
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
	bw = Fn948(m, l0, cl, cl)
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
	yP = m.G20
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
	f7 = Fn783(m, f5)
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
	y0 = Fn772(m, yZ, dW, dX)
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
	y1 = m.G13
	if ky == y1 {
		goto eJ
	}
	y2 = m.G11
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
	zj = m.G11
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
	yU = m.G20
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
	gb = Fn783(m, f9)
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
	zc = Fn1035(m)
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
	kQ = 29040
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = kP + kQ
	zd = m.G34
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	zf = m.Env.PyErr_Format(m, ze, kP+55460, b+432)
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
	y5 = m.G34
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	y7 = m.Env.PyErr_Format(m, y6, y4+106415, b+400)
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
	kG = 29040
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kF + kG
	y8 = m.G34
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	za = m.Env.PyErr_Format(m, y9, kF+55460, b+416)
	a = m.M
	aD = gi
	aE = co
	aF = 0
	goto d
e0:
	kG = 106951
	goto e1
eU:
	kR = 0
	zg = m.T0[gn].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	zh = Fn1038(m, zg, 2)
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
	kQ = 106951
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
	Ig = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[8])))
	xD = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < xD {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = xD + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = g
	Ih = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ch
	xE = m.Env.PyObject_VectorcallMethod(m, Ii, b+504, int32(-2147483646), int32(0))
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
	Ij = *(*int32)(unsafe.Add(a, uint32(b)+496))
	fJ = Ij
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
	zT = m.Env.Py_EnterRecursiveCall(m, zS+14034)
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
	zZ = m.G11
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
	z6 = m.G16
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)))
	z8 = m.Env.PyErr_Format(m, z7, z5+71358, b+16)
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
	zu = m.G33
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
	lk = Fn963(m, zE)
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
	zI = m.G20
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
	gv = Fn783(m, gu)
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
	zN = m.G20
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
	gx = Fn783(m, gw)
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
	zW = m.G24
	zX = *(*int32)(unsafe.Add(a, uint32(zW)))
	m.Env.PyErr_SetString(m, zX, zV+53150)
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
	n = Fn772(m, Am, d9, d8)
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
	An = m.G13
	if ma == An {
		goto fF
	}
	Ao = m.G11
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
	Cz = m.G11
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
	CF = m.G14
	CG = m.G26
	qD = base.B2i32(d == CG) | (base.B2i32(d == CF) | base.B2i32(d == CE))
	if qD != 1 {
		goto fN
	}
	CH = m.G26
	qG = base.B2i32(d == CH)
fO:
	if qG == 0 {
		goto fP
	}
	eQ = 0
	t = Fn948(m, d, eQ, eQ)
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
	De = Fn772(m, bf, eS, eR)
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
	Dg = m.G11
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
	Dl = m.G26
	w8 = base.B2i32(d == Dl)
f3:
	if w8 == 0 {
		aY = d
		goto ay
	}
	fB = 0
	z = Fn948(m, d, fB, fB)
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
	HL = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[18])))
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
	HZ = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[10])))
	jr = Fn769(m, H0)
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
	H1 = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[19])))
	cg = Fn779(m, jr, H2, jt)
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
	H3 = Fn1026(m, c, cg)
	a = m.M
	if H3 == -1 {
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
	H4 = *(*int32)(unsafe.Add(a, uint32(xr)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H4
	H5 = m.G1
	H6 = m.G16
	H7 = *(*int32)(unsafe.Add(a, uint32(H6)))
	H8 = m.Env.PyErr_Format(m, H7, H5+71358, b+48)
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
	Ag = m.G20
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
	gH = Fn783(m, gG)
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
	Ar = m.G34
	As = *(*int32)(unsafe.Add(a, uint32(Ar)))
	At = m.Env.PyErr_Format(m, As, Aq+106415, b+352)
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
	mi = 29040
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = mh + mi
	Au = m.G34
	Av = *(*int32)(unsafe.Add(a, uint32(Au)))
	Aw = m.Env.PyErr_Format(m, Av, mh+55460, b+368)
	a = m.M
gp:
	Z = n
	goto g
gq:
	mi = 106951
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
	Ay = Fn1035(m)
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
	mu = 29040
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = mt + mu
	Az = m.G34
	AA = *(*int32)(unsafe.Add(a, uint32(Az)))
	AB = m.Env.PyErr_Format(m, AA, mt+55460, b+384)
	a = m.M
	Z = 0
	goto g
gt:
	mv = 0
	AC = m.T0[gT].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	AD = Fn1038(m, AC, 2)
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
	mu = 106951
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
	AG = m.G20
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
	gW = Fn783(m, gV)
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
	AS = m.G23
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
	AY = m.G23
	if bA == AY {
		cE = ej
		goto s
	}
	goto r
gi:
	nA = m.G1
	Fn780(m, nA+76256, 2126, nA+2244)
	a = m.M
	Fn941(m, aI, b+496, b+492, b+488)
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
	Bc = Fn772(m, cG, nQ, nP)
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
	Bd = m.G13
	if nV == Bd {
		goto gR
	}
	Be = m.G11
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
	bF = Fn772(m, bb, eu, ev)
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
	BL = Fn1026(m, a9, bF)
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
	Fn746(m, BM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cP
	BN = *(*int32)(unsafe.Add(a, uint32(b)+476))
	Fn746(m, BN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = cP
	BO = *(*int32)(unsafe.Add(a, uint32(b)+472))
	Fn746(m, BO)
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
	A7 = m.G20
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	A9 = m.Env.PyErr_GivenExceptionMatches(m, nI, A8)
	a = m.M
	if A9 == 0 {
		goto cs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hb:
	nJ = Fn783(m, hb)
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
	Bo = Fn1035(m)
	a = m.M
	if Bo != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = n9
	oc = m.G1
	if bD != 0 {
		goto hg
	}
	od = 29040
hh:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = oc + od
	Bp = m.G34
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)))
	Br = m.Env.PyErr_Format(m, Bq, oc+55460, b+336)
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
	Bh = m.G34
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh)))
	Bj = m.Env.PyErr_Format(m, Bi, Bg+106415, b+304)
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
	n3 = 29040
hm:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n2 + n3
	Bk = m.G34
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	Bm = m.Env.PyErr_Format(m, Bl, n2+55460, b+320)
	a = m.M
	V = f
	au = bC
	Q = l
	W = he
	goto f
hl:
	n3 = 106951
	goto hm
hf:
	Bs = m.T0[hg].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	Bt = Fn1038(m, Bs, 2)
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
	od = 106951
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
	BA = m.G20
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
	hi = Fn783(m, hh)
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
	BR = m.G20
	BS = *(*int32)(unsafe.Add(a, uint32(BR)))
	BT = m.Env.PyErr_GivenExceptionMatches(m, pn, BS)
	a = m.M
	if BT == 0 {
		goto cy
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hs:
	po = Fn783(m, hm)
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
	B3 = m.G23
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
	B9 = m.G23
	if bJ == B9 {
		cS = eF
		goto v
	}
	goto u
hw:
	eI = m.G1
	Fn780(m, eI+76256, au, eI+2244)
	a = m.M
	Fn941(m, a7, b+464, b+484, b+500)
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
	Cf = m.G20
	Cg = *(*int32)(unsafe.Add(a, uint32(Cf)))
	Ch = m.Env.PyErr_GivenExceptionMatches(m, pR, Cg)
	a = m.M
	if Ch == 0 {
		goto cH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hO:
	pS = Fn783(m, hy)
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
	Cp = m.G33
	if p0 == Cp {
		goto hP
	}
	Cq = m.G5
	if aL != Cq {
		p1 = m.G1
		Cr = *(*int32)(unsafe.Add(a, uint32(p0)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = p1 + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = Cr
		Cs = m.G16
		Ct = *(*int32)(unsafe.Add(a, uint32(Cs)))
		Cu = m.Env.PyErr_Format(m, Ct, p1+28805, b+32)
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
	bM = Fn772(m, cU, p7, p6)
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
	Fn815(m, bM, hD, hD)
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
	Du = m.Env.Py_EnterRecursiveCall(m, Dt+14034)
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
	DA = m.G11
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
	DH = m.G16
	DI = *(*int32)(unsafe.Add(a, uint32(DH)))
	DJ = m.Env.PyErr_Format(m, DI, DG+71358, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	h = d
	i = hU
	j = e
	k = 2149
	goto a
fQ:
	CK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	CL = m.G33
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
	qQ = Fn963(m, CV)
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
	C2 = m.G20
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
	hK = Fn783(m, hJ)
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
	Do = m.G20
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
	hR = Fn783(m, hQ)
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
	Dx = m.G24
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)))
	m.Env.PyErr_SetString(m, Dy, Dw+53150)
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
	DW = Fn772(m, c4, r2, r1)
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
	DX = m.G13
	if r7 == DX {
		goto iw
	}
	DY = m.G11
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
	Fn746(m, e0)
	a = m.M
	Fn746(m, eY)
	a = m.M
	Fn746(m, eZ)
	a = m.M
	D = Eg
	aW = c9
iB:
	iN = 0
	Go = Fn1026(m, c, aW)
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
	Fn1040(m, bh, e0, eY, eZ)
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
	Fn746(m, Eh)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = C
	Fn746(m, ah)
	a = m.M
	Fn746(m, C)
	a = m.M
	Ei = *(*int32)(unsafe.Add(a, uint32(b)+496))
	Fn746(m, Ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = C
	Ej = *(*int32)(unsafe.Add(a, uint32(b)+468))
	Fn746(m, Ej)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = C
	Ek = *(*int32)(unsafe.Add(a, uint32(b)+464))
	Fn746(m, Ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = C
	Fn746(m, C)
	a = m.M
	El = *(*int32)(unsafe.Add(a, uint32(b)+460))
	Fn746(m, El)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = C
	Em = *(*int32)(unsafe.Add(a, uint32(b)+456))
	Fn746(m, Em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = C
	En = *(*int32)(unsafe.Add(a, uint32(b)+492))
	Fn746(m, En)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = C
	Eo = *(*int32)(unsafe.Add(a, uint32(b)+488))
	Fn746(m, Eo)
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
	dc = Fn769(m, Eq)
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
	Ew = Fn804(m, Ev, bj)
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
	Fn805(m, bh, Ex, da, ia)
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
	DR = m.G20
	DS = *(*int32)(unsafe.Add(a, uint32(DR)))
	DT = m.Env.PyErr_GivenExceptionMatches(m, rW, DS)
	a = m.M
	if DT != 0 {
		goto iK
	}
	ah = 0
	goto c
c4:
	hZ = Fn783(m, hY)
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
	D9 = Fn1035(m)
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
	ss = 29040
iQ:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = sr + ss
	Ea = m.G34
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)))
	Ec = m.Env.PyErr_Format(m, Eb, sr+55460, b+288)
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
	D1 = m.G34
	D2 = *(*int32)(unsafe.Add(a, uint32(D1)))
	D3 = m.Env.PyErr_Format(m, D2, D0+106415, b+256)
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
	sf = 29040
iV:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = se + sf
	D4 = m.G34
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)))
	D6 = m.Env.PyErr_Format(m, D5, se+55460, b+272)
	a = m.M
	ah = h1
	goto c
iU:
	sf = 106951
	goto iV
iO:
	Ed = *(*int32)(unsafe.Add(a, uint32(b)+496))
	Ee = m.T0[h6].(func(*base.Module, int32) int32)(m, Ed)
	a = m.M
	Ef = Fn1038(m, Ee, 2)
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
	ss = 106951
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
	Fn780(m, ic+76256, 2152, ic+2244)
	a = m.M
	Fn941(m, bh, b+484, b+488, b+492)
	a = m.M
	bk = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1044(m, bk, b+472, b+476, b+480)
	a = m.M
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dd
	Ey = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[25])))
	aN = Fn769(m, Ey)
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
	v = Fn772(m, bl, e7, e6)
	a = m.M
	EC = *(*int32)(unsafe.Add(a, uint32(b)+496))
	Fn746(m, EC)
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
	Fn746(m, dj)
	a = m.M
	EY = *(*int32)(unsafe.Add(a, uint32(b)+496))
	Fn746(m, EY)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = aP
	Fn746(m, dk)
	a = m.M
	Fn746(m, dl)
	a = m.M
	Fn746(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aP
	Fn746(m, aP)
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
	aQ = Fn769(m, E0)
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
	E5 = Fn804(m, dm, bm)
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
	Fn805(m, bk, dm, E6, fd)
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
	Fn1040(m, bk, Gi, Gj, Gk)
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
	Fn746(m, Gl)
	a = m.M
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = iM
	Gm = *(*int32)(unsafe.Add(a, uint32(b)+488))
	Fn746(m, Gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = iM
	Gn = *(*int32)(unsafe.Add(a, uint32(b)+492))
	Fn746(m, Gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = iM
	Fn1040(m, bh, e0, eY, eZ)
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
	ED = m.G13
	if sW == ED {
		goto i7
	}
	EE = m.G11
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
	Fn746(m, EV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = fa
	EW = *(*int32)(unsafe.Add(a, uint32(b)+476))
	Fn746(m, EW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = fa
	EX = *(*int32)(unsafe.Add(a, uint32(b)+480))
	Fn746(m, EX)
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
	EO = Fn1035(m)
	a = m.M
	if EO != 0 {
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = tb
	tf = m.G1
	if aO != 0 {
		goto jf
	}
	tg = 29040
jg:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = tf + tg
	EP = m.G34
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)))
	ER = m.Env.PyErr_Format(m, EQ, tf+55460, b+240)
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
	EH = m.G34
	EI = *(*int32)(unsafe.Add(a, uint32(EH)))
	EJ = m.Env.PyErr_Format(m, EI, EG+106415, b+208)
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
	s4 = 29040
jl:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = s3 + s4
	EK = m.G34
	EL = *(*int32)(unsafe.Add(a, uint32(EK)))
	EM = m.Env.PyErr_Format(m, EL, s3+55460, b+224)
	a = m.M
	fb = ii
	goto P
jk:
	s4 = 106951
	goto jl
jd:
	th = 0
	ES = m.T0[il].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	ET = Fn1038(m, ES, 2)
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
	tg = 106951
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
	Fn780(m, im+76256, 2155, im+2244)
	a = m.M
	Fn941(m, bk, b+464, b+496, b+500)
	a = m.M
	bY = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1044(m, bY, b+452, b+448, b+444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 0
	E7 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[26])))
	aR = Fn769(m, E7)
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
	Fn746(m, iE)
	a = m.M
	FP = *(*int32)(unsafe.Add(a, uint32(b)+468))
	Fn746(m, FP)
	a = m.M
	Fn746(m, iD)
	a = m.M
	FQ = *(*int32)(unsafe.Add(a, uint32(b)+460))
	Fn746(m, FQ)
	a = m.M
	FR = *(*int32)(unsafe.Add(a, uint32(b)+456))
	Fn746(m, FR)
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
	aT = Fn769(m, FT)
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
	Fn1040(m, bY, Gf, Gg, Gh)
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
	w = Fn772(m, bn, fg, ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = w
	Fn746(m, dp)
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
	Fa = m.G13
	if tL == Fa {
		goto ju
	}
	Fb = m.G11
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
	aS = Fn769(m, Ft)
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
	uv = 29040
jH:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = uu + uv
	FM = m.G34
	FN = *(*int32)(unsafe.Add(a, uint32(FM)))
	FO = m.Env.PyErr_Format(m, FN, uu+55460, b+192)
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
	Fl = Fn1035(m)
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
	Fe = m.G34
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)))
	Fg = m.Env.PyErr_Format(m, Ff, Fd+106415, b+160)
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
	tT = 29040
jO:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = tS + tT
	Fh = m.G34
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)))
	Fj = m.Env.PyErr_Format(m, Fi, tS+55460, b+176)
	a = m.M
	b1 = ir
	goto w
jN:
	tT = 106951
	goto jO
jJ:
	Fm = m.T0[iv].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	Fn = Fn1038(m, Fm, 2)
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
	b0 = Fn772(m, dr, un, um)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = b0
	Fn746(m, iz)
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
	FC = Fn1026(m, bp, b0)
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
	Fn746(m, FD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = bq
	FE = *(*int32)(unsafe.Add(a, uint32(b)+448))
	Fn746(m, FE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bq
	FF = *(*int32)(unsafe.Add(a, uint32(b)+444))
	Fn746(m, FF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = bq
	FG = *(*int32)(unsafe.Add(a, uint32(b)+464))
	Fn746(m, FG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bq
	FH = *(*int32)(unsafe.Add(a, uint32(b)+496))
	Fn746(m, FH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bq
	FI = *(*int32)(unsafe.Add(a, uint32(b)+500))
	Fn746(m, FI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bq
	FJ = *(*int32)(unsafe.Add(a, uint32(b)+472))
	FK = *(*int32)(unsafe.Add(a, uint32(b)+476))
	FL = *(*int32)(unsafe.Add(a, uint32(b)+480))
	Fn1040(m, bk, FJ, FK, FL)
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
	uv = 106951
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
	FY = Fn804(m, dt, b4)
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
	Fn805(m, bY, dt, ds, fp)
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
	Fn780(m, iH+76256, fo, iH+2244)
	a = m.M
	Fn941(m, bY, b+456, b+460, b+468)
	a = m.M
	FZ = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[3])))
	aU = Fn769(m, FZ)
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
	Fn746(m, fq)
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
	F7 = m.G33
	if uN == F7 {
		goto jY
	}
	F8 = m.G5
	if aV != F8 {
		uO = m.G1
		F9 = *(*int32)(unsafe.Add(a, uint32(uN)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = uO + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = F9
		Ga = m.G16
		Gb = *(*int32)(unsafe.Add(a, uint32(Ga)))
		Gc = m.Env.PyErr_Format(m, Gb, uO+28805, b+80)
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
	dw = Fn772(m, dv, uU, uT)
	a = m.M
	Fn746(m, iL)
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
	Fn815(m, dw, u0, u0)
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
	Gp = m.G26
	if D == Gp {
		goto dJ
	}
	Gq = m.G14
	if D == Gq {
		goto dJ
	}
	Gr = m.G5
	if D != Gr {
		goto j3
	}
dJ:
	Gs = m.G26
	vl = base.B2i32(D == Gs)
j4:
	if vl == 0 {
		goto dK
	}
	fr = 0
	x = Fn948(m, D, fr, fr)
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
	GJ = m.G16
	GK = *(*int32)(unsafe.Add(a, uint32(GJ)))
	GL = m.Env.PyErr_Format(m, GK, GI+71358, b+144)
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
	G8 = m.G1
	G9 = *(*int32)(unsafe.Add(a, uint32(G8)+uint32(_consts[10])))
	cc = Fn769(m, G9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cc
	i0 = 2171
	if cc == 0 {
		aB = iN
		aC = i0
		goto e
	}
	i1 = 0
	Ha = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[19])))
	vX = Fn779(m, cc, Hb, i1)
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
	Hc = *(*int32)(unsafe.Add(a, uint32(b)+492))
	Hd = Fn1026(m, c, Hc)
	a = m.M
	if Hd == -1 {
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
	He = m.G26
	if F == He {
		goto dP
	}
	Hf = m.G14
	if F == Hf {
		goto dP
	}
	Hg = m.G5
	if F != Hg {
		goto j8
	}
dP:
	Hh = m.G26
	v5 = base.B2i32(F == Hh)
j9:
	if v5 == 0 {
		goto dQ
	}
	dB = 0
	v6 = Fn948(m, F, dB, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = v6
	i3 = 2172
	if v6 == dB {
		br = i3
		bs = dB
		goto i
	}
	Hi = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[5])))
	cd = Fn769(m, Hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cd
	if cd == 0 {
		br = i3
		bs = dB
		goto i
	}
	v7 = 0
	Hk = *(*int32)(unsafe.Add(a, uint32(b)+492))
	v8 = m.Env.PySequence_Contains(m, cd, Hk)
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
	Hl = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[6])))
	dC = Fn769(m, Hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dC
	aA = 2173
	if dC == i5 {
		br = aA
		bs = i5
		goto i
	}
	Hn = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	Ho = m.G32
	if Hn != Ho {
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
	Hp = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = Hp
	Hq = *(*int32)(unsafe.Add(a, uint32(b)+496))
	y = Fn772(m, Hq, fy, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = y
	Hr = *(*int32)(unsafe.Add(a, uint32(b)+492))
	Fn746(m, Hr)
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
	Hs = m.G13
	if wk == Hs {
		goto kc
	}
	Ht = m.G11
	if wk != Ht {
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
	Hu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	wo = Hu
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
	HJ = Fn1026(m, c, jl)
	a = m.M
	if HJ != -1 {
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
	Gv = m.G33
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
	vw = Fn963(m, GF)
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
	aX = Fn769(m, GT)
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
	cb = Fn772(m, G4, fv, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cb
	Fn746(m, dA)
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
	G7 = Fn1026(m, G6, cb)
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
	HC = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(HC)+112))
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
	HD = Fn1035(m)
	a = m.M
	if HD != 0 {
		aB = jk
		aC = aA
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = wz
	wC = m.G1
	if jj != 0 {
		goto kG
	}
	wD = 29040
kH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = wC + wD
	HE = m.G34
	HF = *(*int32)(unsafe.Add(a, uint32(HE)))
	HG = m.Env.PyErr_Format(m, HF, wC+55460, b+128)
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
	Hv = m.G1
	Hw = m.G34
	Hx = *(*int32)(unsafe.Add(a, uint32(Hw)))
	Hy = m.Env.PyErr_Format(m, Hx, Hv+106415, b+96)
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
	ws = 29040
kM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = wr + ws
	Hz = m.G34
	HA = *(*int32)(unsafe.Add(a, uint32(Hz)))
	HB = m.Env.PyErr_Format(m, HA, wr+55460, b+112)
	a = m.M
	aB = je
	aC = aA
	goto e
kL:
	ws = 106951
	goto kM
kF:
	wE = 0
	HH = m.T0[ji].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	HI = Fn1038(m, HH, 2)
	a = m.M
	if HI < wE {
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
	wD = 106951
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
	HK = *(*int32)(unsafe.Add(a, uint32(b)+488))
	jn = HK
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
	HM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	HN = m.G33
	if HM != HN {
		goto kR
	}
	HO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if HO != 1 {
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
	HP = int32(*(*uint16)(unsafe.Add(a, uint32(z+xd))))
	dJ = HP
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
	HX = m.Env.PyObject_RichCompare(m, z, xa, int32(2))
	a = m.M
	xj = Fn963(m, HX)
	a = m.M
	if xj < xi {
		G = d
		H = e
		I = w9
		J = xi
		goto b
	}
	HY = *(*int32)(unsafe.Add(a, uint32(b)+492))
	cf = HY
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
	HW = *(*int32)(unsafe.Add(a, uint32(xg)))
	dJ = HW
	goto T
kV:
	HT = *(*int32)(unsafe.Add(a, uint32(z)+28))
	HU = int32(*(*uint16)(unsafe.Add(a, uint32(HT))))
	dJ = HU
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
	HQ = int32(*(*uint8)(unsafe.Add(a, uint32(z+xe))))
	dJ = HQ
	goto T
kW:
	xd = 20
	goto kX
k3:
	HR = *(*int32)(unsafe.Add(a, uint32(z)+28))
	HS = int32(*(*uint8)(unsafe.Add(a, uint32(HR))))
	dJ = HS
	goto T
k4:
	xe = 20
	goto k5
kZ:
	HV = *(*int32)(unsafe.Add(a, uint32(z)+28))
	xg = HV
	goto k2
k0:
	xf = 20
	goto k1
f6:
	H9 = m.G1
	Ia = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[12])))
	jw = m.T0[xt].(func(*base.Module, int32, int32) int32)(m, d, Ia)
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
	Ib = *(*int32)(unsafe.Add(a, uint32(b)+488))
	fE = Ib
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
	If = m.Env.PyObject_GetAttr(m, fF, xz)
	a = m.M
	aj = If
	goto ev
e6:
	xH = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	Ik = m.G33
	if xH == Ik {
		goto k8
	}
	Il = m.G5
	if fJ != Il {
		xI = m.G1
		Im = *(*int32)(unsafe.Add(a, uint32(xH)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = xI + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = Im
		In = m.G16
		Io = *(*int32)(unsafe.Add(a, uint32(In)))
		Ip = m.Env.PyErr_Format(m, Io, xI+28805, b)
		a = m.M
		h = g
		i = jA
		j = f
		k = 2121
		goto a
	}
k8:
	Iq = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	Ir = m.G32
	if Iq == Ir {
		goto k9
	}
	xN = aj
	ci = 0
	xO = b + 508
	xP = -2147483647
la:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ci
	Is = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = Is
	It = Fn772(m, xN, xO, xP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = It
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
	Fn815(m, xW, jE, jE)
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
func Fn4986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Ix, b, og, cV, oh, Iy, Iz, t, oi, IA, ie, IB, IC, oj, ID, ka int32
	var IE, fq, ok, ol, IF, IG, IH, II, IJ, om, ak, on, IK, kb, IL, fr int32
	var oo, op, IM, IN, IO, IP, IQ, oq, bd, IR, IS, kc, kd, or, os, ot int32
	var ou, ov, fs, ow, eD, ox, al, oy, oz, oA, oB, IT, ig, IU, IV, IW int32
	var IX, oC, oD, oE, W, oF, oG, oH, IY, oI, IZ, oJ, I0, I1, ke, I2 int32
	var oK, oL, i, oM, I3, kf, I4, ft, oN, oO, I5, I6, I7, I8, I9, oP int32
	var be, Ja, oQ, Jb, oR, Jc, Jd, bf, oS, oT, oU, Je, oV, Jf, oW, Jg int32
	var Jh, eE, oX, am, oY, oZ, o0, o1, o2, o3, o4, c, o5, Ji, kg, Jj int32
	var fu, o6, o7, Jk, Jl, Jm, Jn, Jo, o8, bg, Jp, Jq, kh, ki, o9, pa int32
	var pb, pc, pd, fv, pe, eF, pf, C, pg, ph, pi, pj, Jr, kj, pk, Js int32
	var Jt, pl, pm, ih, pn, Ju, po, kk, pp, pq, fw, Jv, Jw, Jx, Jy, Jz int32
	var kl, pr, JA, ps, pt, JB, JC, JD, JE, ii, pu, km, pv, pw, kn, px int32
	var fx, fy, py, pz, JF, Q, pA, pB, JG, ko, cW, fz, pC, JH, JI, pD int32
	var an, pE, pF, pG, pH, pI, e, d, pJ, JJ, kp, JK, fA, pK, pL, JL int32
	var JM, JN, JO, JP, pM, cX, pN, pO, pP, pQ, JQ, pR, JR, kq, JS, fB int32
	var pS, pT, JT, JU, JV, JW, JX, pU, bh, JY, JZ, kr, ks, pV, pW, pX int32
	var pY, eG, pZ, p0, cY, J0, cZ, p1, l, p2, p3, p4, p5, p6, p7, p8 int32
	var p9, qa, ij, qb, J1, qc, J2, qd, J3, J4, J5, J6, qe, J7, qf, J8 int32
	var J9, bL, Ka, Kb, Kc, qg, Kd, eH, qh, qi, Ke, qj, qk, ql, qm, Kf int32
	var qn, Kg, qo, Kh, Ki, bM, Kj, Kk, Kl, Km, eI, qp, qq, Kn, qr, qs int32
	var qt, qu, Ko, qv, Kp, qw, Kq, Kr, bi, Ks, Kt, qx, Ku, qy, Kv, Kw int32
	var I, qz, kt, Kx, ku, kv, kw, kx, ky, qA, qB, kz, Ky, qC, qD, Kz int32
	var KA, KB, KC, KD, KE, KF, KG, KH, KI, KJ, ik, KK, KL, il, kA, qE int32
	var X, KM, im, KN, KO, KP, KQ, KR, qF, bN, kB, KS, KT, KU, qG, qH int32
	var KV, KW, KX, qI, qJ, qK, qL, fC, qM, qN, qO, qP, fD, KY, KZ, qQ int32
	var K0, kC, qR, K1, K2, qS, K3, kD, K4, fE, qT, qU, K5, K6, K7, K8 int32
	var K9, qV, bj, La, qW, Lb, qX, Lc, Ld, bk, Le, qY, qZ, Lf, q0, Lg int32
	var q1, Lh, Li, eJ, Lj, q2, q3, q4, q5, Lk, Ll, Lm, Ln, kE, Lo, Lp int32
	var Lq, Lr, q6, Ls, q7, Lt, Lu, q8, q9, ra, Lv, Lw, Lx, c0, Ly, rb int32
	var Lz, rc, LA, LB, rd, re, LC, rf, LD, rg, rh, LE, kF, LF, fF, ri int32
	var rj, LG, LH, LI, LJ, LK, rk, bl, LL, rl, LM, rm, LN, LO, c1, LP int32
	var K, rn, ro, rp, LQ, rq, rr, rs, rt, ru, rv, rw, in, rx, ry, rz int32
	var rA, q, o, rB, LR, kG, LS, fG, rC, rD, LT, LU, LV, rE, bm, LW int32
	var rF, LX, rG, LY, LZ, c2, rH, rI, kH, rJ, rK, rL, L0, L2, L5, L8 int32
	var kI, rM, io, Ma, Mb, Mc, rN, eK, Md, Me, fH, rO, rP, fI, Mf, Mg int32
	var kJ, rQ, rR, Mh, Mi, ip, Mj, Mk, kK, rS, Ml, Mm, Mn, rT, eL, Mo int32
	var Mp, Mq, fJ, rU, rV, fK, Mr, Ms, rW, Mt, kL, rX, Mu, Mv, rY, rZ int32
	var r0, r1, Mw, kM, Mx, fL, r2, r3, My, Mz, MA, r4, c3, r5, r6, r7 int32
	var MB, MC, MD, ME, kN, r8, iq, MF, MG, MH, r9, eM, MI, MJ, fM, sa int32
	var sb, fN, MK, ML, kO, sc, sd, se, sf, sg, MM, MN, eN, sh, Y, si int32
	var sj, MO, sk, MP, sl, MQ, MR, sm, sn, so, sp, eO, sq, kP, bO, F int32
	var MS, sr, MT, kQ, MU, fO, ss, st, MV, MW, MX, su, bn, MY, MZ, kR int32
	var kS, sv, sw, sx, sy, fP, sz, eP, sA, sB, kT, sC, sD, sE, sF, sG int32
	var sH, M0, sI, M1, kU, M2, fQ, sJ, sK, M3, M4, M5, M6, M7, sL, D int32
	var sM, M8, kV, M9, fR, sN, sO, Na, Nb, Nc, Nd, Ne, sP, bo, sQ, Nf int32
	var kW, Ng, fS, sR, sS, Nh, Ni, Nj, Nk, Nl, sT, bP, sU, Nm, kX, Nn int32
	var fT, sV, sW, No, Np, Nq, Nr, Ns, sX, c4, sY, Nt, kY, Nu, fU, sZ int32
	var s0, Nv, Nw, Nx, Ny, Nz, s1, eQ, s2, NA, kZ, NB, fV, s3, s4, NC int32
	var ND, NE, NF, NG, s5, fW, s6, NH, k0, NI, fX, s7, s8, NJ, NK, NL int32
	var NM, NN, s9, ir, NO, Z, bQ, NP, NQ, k1, k2, ta, tb, tc, td, fY int32
	var te, tf, eR, tg, ao, th, ti, tj, tk, tl, tm, NR, NS, NT, NU, NV int32
	var tn, to, NW, eS, tp, tq, tr, NX, NY, k3, NZ, k4, N0, is, N1, N2 int32
	var ts, N3, N4, N5, tt, eT, N6, N7, N8, fZ, aa, tu, tv, f0, N9, Oa int32
	var tw, Ob, k5, tx, Oc, Od, ty, Oe, Of, Og, bR, Oh, tz, Oi, tA, Oj int32
	var Ok, bp, Ol, tB, tC, tD, Om, tE, On, tF, Oo, Op, eU, Oq, c5, tG int32
	var tH, tI, tJ, tK, Or, Os, Ot, tL, B, Ou, Ov, Ow, bS, Ox, tM, Oy int32
	var tN, Oz, OA, bq, OB, tO, tP, OC, OD, k6, k7, tQ, tR, tS, tT, eV int32
	var tU, it, tV, OE, c6, tW, iu, tX, tY, tZ, t0, t1, t2, t3, OF, OG int32
	var t4, OH, t5, OI, OJ, OK, t6, bT, OL, OM, k8, k9, t7, t8, t9, ua int32
	var f1, ub, uc, la, ap, ud, ue, ON, iv, OO, OP, OQ, OR, uf, ug, OS int32
	var uh, ui, uj, OT, OU, OV, uk, bU, OW, OX, lb, lc, ul, um, un, uo int32
	var f2, up, uq, ld, aq, ur, us, OY, ut, OZ, O0, O1, O2, uu, uv, O3 int32
	var uw, ux, uy, O4, O5, O6, bV, O7, uz, O8, uA, O9, Pa, br, Pb, uB int32
	var uC, Pc, Pd, le, lf, uD, uE, uF, uG, iw, uH, eW, uI, Pe, c7, uJ int32
	var ix, uK, uL, uM, uN, uO, uP, uQ, Pf, Pg, uR, Ph, uS, Pi, Pj, Pk int32
	var bW, Pl, Pm, lg, lh, uT, uU, uV, uW, uX, iy, eX, uY, Pn, c8, uZ int32
	var ar, u0, u1, u2, u3, u4, u5, u6, Po, Pp, Pq, Pr, u7, u8, Ps, ab int32
	var u9, va, vb, vc, vd, li, ve, vf, vg, vh, vi, vj, vk, vl, vm, vn int32
	var vo, vp, vq, Pt, Pu, G, Pv, Pw, vr, Px, vs, Py, Pz, bs, PA, vt int32
	var vu, PB, PC, lj, lk, vv, vw, vx, vy, vz, eY, vA, iz, PD, c9, vB int32
	var iA, vC, vD, vE, vF, vG, PE, vH, PF, vI, PG, PH, vJ, PI, vK, PJ int32
	var PK, bt, PL, vL, vM, PM, PN, ll, lm, vN, vO, vP, vQ, vR, iB, vS int32
	var eZ, PO, da, vT, iC, vU, vV, vW, vX, vY, PP, vZ, PQ, v0, iD, PR int32
	var u, PS, PT, PU, bX, PV, PW, ln, lo, v1, v2, v3, v4, f3, v5, v6 int32
	var lp, e0, v7, v8, PX, PY, PZ, P0, f4, R, v9, wa, wb, wc, P1, P2 int32
	var wd, P3, we, P4, P5, bY, P6, wf, P7, P8, P9, bZ, iE, Qa, Qb, lq int32
	var lr, wg, wh, wi, wj, wk, iF, e1, wl, Qc, db, wm, bu, wn, wo, wp int32
	var wq, wr, ws, wt, as, Qd, wu, wv, Qe, ww, Qf, wx, Qg, Qh, wy, wz int32
	var Qi, Qj, Qk, wA, Ql, wB, Qm, Qn, Qo, Qp, wC, wD, wE, wF, wG, wH int32
	var wI, iG, wJ, wK, wL, wM, f5, ls, wN, f6, f7, f8, bv, wO, wP, wQ int32
	var wR, wS, lt, wT, wU, e2, dc, dd, de, wV, wW, wX, wY, wZ, w0, lu int32
	var w1, w2, lv, w3, w4, df, w5, w6, w7, w8, f9, lw, w9, xa, xb, xc int32
	var xd, xe, xf, xg, xh, xi, xj, xk, xl, lx, ly, g, p, r, s, Qq int32
	var xm, Qr, lz, iH, Qs, Qt, Qu, Qv, Qw, b0, lA, Qx, xn, Qy, xo, Qz int32
	var QA, dg, QB, xp, xq, xr, QC, xs, xt, QD, xu, QE, xv, QF, QG, bw int32
	var QH, QI, xw, QJ, xx, QK, QL, J, QM, xy, xz, xA, lB, QN, xB, xC int32
	var QO, QP, QQ, QR, QS, QT, QU, QV, QW, QX, QY, iI, QZ, Q0, lC, iJ int32
	var xD, ac, Q1, iK, Q2, Q3, Q4, Q5, Q6, xE, b1, xF, Q7, Q8, xG, xH int32
	var Q9, Ra, Rb, xI, xJ, xK, xL, ga, dh, xM, xN, xO, xP, gb, Rc, Rd int32
	var xQ, Re, lD, xR, Rf, Rg, Rh, Ri, Rj, b2, Rk, xS, Rl, xT, Rm, Rn int32
	var di, Ro, xU, xV, xW, Rp, xX, xY, xZ, Rq, Rr, x0, gc, x1, x2, Rs int32
	var Rt, Ru, Rv, b3, Rw, x3, Rx, x4, Ry, Rz, bx, RA, x5, x6, RB, x7 int32
	var RC, x8, RD, RE, b4, RF, x9, ya, RG, yb, RH, yc, RI, RJ, yd, ye int32
	var RK, yf, yg, yh, yi, RL, lE, RM, gd, yj, yk, RN, RO, RP, RQ, RR int32
	var yl, by, RS, ym, RT, yn, RU, RV, dj, RW, yo, yp, yq, RX, yr, ys int32
	var RY, RZ, R0, yt, b5, R1, R2, lF, lG, yu, yv, yw, yx, ge, lH, yy int32
	var yz, yA, iL, yB, yC, R3, lI, yD, yE, R4, R5, R6, bz, R7, yF, R8 int32
	var yG, R9, Sa, e3, Sb, Sc, Sd, lJ, lK, yH, yI, yJ, yK, gf, yL, lL int32
	var yM, at, yN, yO, yP, yQ, Se, lM, Sf, Sg, Sh, Si, yR, yS, Sj, yT int32
	var yU, yV, yW, yX, yY, yZ, y0, y1, lN, y2, y3, y4, Sk, Sl, Sm, y5 int32
	var bA, Sn, y6, So, y7, Sp, Sq, e4, Sr, bB, Ss, St, lO, lP, y8, y9 int32
	var za, zb, gg, zc, lQ, zd, dk, ze, zf, zg, zh, Su, Sv, zi, Sw, zj int32
	var Sx, Sy, zk, zl, Sz, zm, zn, zo, zp, e5, zq, zr, SA, zs, SB, zt int32
	var SC, SD, h, SE, lR, SF, SG, SH, b6, SI, zu, SJ, zv, SK, SL, dl int32
	var SM, zw, zx, zy, SN, zz, zA, SO, SP, SQ, e6, zB, SR, zC, zD, SS int32
	var zE, ST, zF, SU, SV, dm, SW, SX, au, zG, zH, SY, lS, SZ, gh, S0 int32
	var S1, S2, zI, S3, S4, ad, zJ, zK, S5, S6, S7, S8, zL, zM, S9, zN int32
	var zO, zP, zQ, zR, zS, zT, zU, zV, zW, zX, zY, zZ, gi, z0, z1, z2 int32
	var Ta, Tb, Tc, av, Td, Te, Tf, e7, z3, Tg, z4, Th, z5, Ti, Tj, e8 int32
	var Tk, gj, Tl, Tm, lT, lU, z6, z7, z8, z9, Aa, gk, lV, Ab, S, Ac int32
	var Ad, Ae, Af, Ag, Ah, Tn, Ai, To, Tp, Aj, Ak, Al, Tq, Am, An, iM int32
	var iN, iO, iP, iQ, Tr, Ao, Ts, Tt, iR, lW, iS, iT, Ap, iU, E, gl int32
	var dn, bC, Tu, Tv, Aq, Tw, lX, Ar, lY, As, At, lZ, l4, Au, Av, Tx int32
	var Ty, Tz, TA, Aw, Ax, Ay, aw, Az, AA, AB, TB, TC, TD, TE, AC, b7 int32
	var TF, TG, gm, gn, AD, AE, l5, l6, AF, AG, do, gp, iV, iW, b8, AH int32
	var AI, TH, l7, l8, AJ, AK, TI, AL, TJ, AM, TK, TL, AN, TM, AO, AP int32
	var AQ, AR, f, j, TN, AS, TO, AT, TP, TQ, ae, TR, TS, TT, TU, TV int32
	var AU, TW, AV, AW, AX, TX, TY, AY, ax, TZ, T1, T2, T3, AZ, T4, A0 int32
	var A1, A2, T5, A3, T6, A4, T7, T8, dp, T9, Ua, Ub, Uc, iX, A5, A6 int32
	var Ud, A7, Ue, A8, Uf, Ug, H, Uh, Ui, Uj, Uk, Ul, A9, Um, Ba, dq int32
	var Bb, Bc, k, Un, Bd, Uo, Be, Up, Uq, Bf, Ur, Us, Ut, Uu, bD, Uv int32
	var Bg, Uw, Bh, Ux, Uy, dr, Uz, UA, UB, l9, ma, Bi, Bj, Bk, Bl, e9 int32
	var iY, Bm, Bn, UC, ds, Bo, n, Bp, Bq, Br, Bs, Bt, Bu, mb, Bv, Bw int32
	var Bx, UD, UE, By, UF, Bz, UG, UH, UI, BA, UJ, UK, b9, UL, UM, mc int32
	var md, BB, BC, BD, BE, iZ, BF, BG, fa, UN, dt, BH, ay, BI, BJ, BK int32
	var BL, BM, BN, BO, BP, UO, UP, UQ, UR, BQ, BR, US, UT, ca, UU, BS int32
	var UV, BT, UW, UX, du, BU, BV, BW, BX, BY, UY, UZ, BZ, U0, U1, cb int32
	var U2, U3, me, mf, B0, B1, B2, B3, gq, mg, B4, B5, az, B6, B7, U4 int32
	var U5, U6, U7, B8, B9, Ca, Cb, Cc, U8, U9, aA, Va, Cd, Vb, Ce, Vc int32
	var Vd, bE, Ve, Cf, Vf, Cg, Vg, Vh, fb, Ch, Ci, Vi, Vj, mh, mi, Cj int32
	var Ck, Cl, Cm, mj, gr, Cn, Co, aB, Cp, Cq, Cr, Cs, Vk, Vl, Vm, Vn int32
	var Ct, Cu, Cv, Cw, Cx, Vo, Vp, aC, Vq, Cy, Vr, Cz, Vs, Vt, bF, Vu int32
	var CA, Vv, CB, Vw, Vx, fc, CC, CD, Vy, Vz, mk, ml, CE, CF, CG, CH int32
	var gs, CI, mm, CJ, fd, CK, CL, CM, CN, CO, CP, VA, VB, VC, CQ, i0 int32
	var VD, VE, VF, CR, cc, CS, VG, VH, VI, CT, gt, CU, CV, VJ, VK, CW int32
	var mn, CX, CY, CZ, C0, C1, C2, C3, C4, mo, mp, mq, mr, gu, C5, C6 int32
	var C7, VL, VM, VN, VO, C8, C9, Da, Db, Dc, Dd, De, i1, i2, i3, i4 int32
	var i5, i6, Df, Dg, Dh, Di, Dj, fe, ms, mt, mu, mv, mw, mx, my, mz int32
	var mA, mB, mC, mD, mE, Dk, Dl, Dm, Dn, Do, gv, mF, mG, mH, mI, mJ int32
	var mK, mL, mM, mN, mO, mP, Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, bG, bH int32
	var bI, Dx, v, w, x, y, z, A, Dy, Dz, DA, DB, dv, dw, dx, dy int32
	var DC, DD, DE, DF, DG, DH, DI, mQ, mR, mS, mT, mU, i7, i8, i9, DJ int32
	var DK, DL, DM, af, T, ag, ah, ai, aj, VP, VQ, cd, VR, VS, mV, mW int32
	var DN, DO, DP, DQ, ff, DR, DS, ja, VT, dz, DT, DU, DV, DW, DX, DY int32
	var DZ, D0, D1, D2, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, jb int32
	var jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr int32
	var js, jt, D3, dA, D4, dB, D5, dC, D6, dD, D7, dE, D8, D9, Ea, Eb int32
	var Ec, Ed, Ee, Ef, Eg, Eh, Ei, Ej, Ek, El, Em, En, Eo, Ep, Eq, Er int32
	var Es, Et, Eu, Ev, Ew, Ex, Ey, Ez, EA, EB, EC, ED, EE, EF, EG, EH int32
	var EI, EJ, EK, EL, EM, EN, EO, EP, EQ, ER, ES, ET, EU, EV, EW, EX int32
	var EY, EZ, E0, E1, E2, E3, E4, E5, E6, E7, E8, E9, Fa, Fb, Fc, Fd int32
	var Fe, Ff, Fg, Fh, Fi, Fj, Fk, Fl, Fm, Fn, Fo, Fp, Fq, Fr, Fs, Ft int32
	var Fu, Fv, Fw, U, m8, gw, gx, gy, Fx, Fy, Fz, FA, FB, FC, ju, jv int32
	var jw, jx, fg, fh, fi, FD, FE, m9, FF, FG, FH, bJ, FI, fj, fk, fl int32
	var fm, fn, V, FJ, FK, aD, gz, gA, gB, gC, gD, aE, na, nb, nc, nd int32
	var ne, fo, FL, L, N, O, P, gE, gF, gG, gH, gI, FM, FN, FO, FP int32
	var FQ, FR, jy, FS, FT, nf, ng, nh, FU, FV, FW, FX, gJ, FY, FZ, F0 int32
	var VU, VV, F1, F2, VW, VX, VY, VZ, ni, ce, F3, F4, F5, F6, F7, F8 int32
	var F9, Ga, Gb, Gc, Gd, Ge, Gf, nj, nk, nl, nm, nn, no, np, nq, nr int32
	var ns, nt, nu, nv, nw, nx, jz, gK, jA, Gg, Gh, Gi, Gj, Gk, Gl, Gm int32
	var Gn, Go, Gp, Gq, Gr, Gs, Gt, Gu, Gv, Gw, Gx, Gy, Gz, GA, GB, GC int32
	var GD, GE, GF, GG, GH, GI, GJ, GK, GL, GM, GN, GO, GP, GQ, GR, GS int32
	var GT, GU, GV, GW, GX, GY, GZ, G2, G3, ny, nz, nA, nB, nC, nD, nE int32
	var nF, nG, nH, nI, nJ, nK, nL, nM, nN, G4, G6, G7, G8, G9, Ha, Hb int32
	var Hc, Hd, He, Hf, Hg, Hh, Hi, Hj, Hk, Hl, dF, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, nO, Hm, Hn int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, Ho, Hp, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, bK, nP, nQ, nR int32
	var nS, nT, nU, nV, nW, g5, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6 int32
	var n7, n8, n9, oa, ob, Hq, Hr, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, Hs, Ht, ht, eh, ei, hu, ej, hv, hw, ek, hx int32
	var hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, Hu, Hv, Hw int32
	var Hx, Hy, Hz, HA, HB, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL int32
	var jM, jN, jO, jP, jQ, jR, jS, HC, HD, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, el, em, en, eo, ep, eq int32
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, HE, HF, jT, jU, jV int32
	var jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, HG, HH, HI int32
	var HJ, cT, HK, HL, HM, HN, oc, od, oe, of, cU, HO, aY, hL, hM, fp int32
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, HP, HQ, HR, HS, HT, HU, HV, HW int32
	var HX, HY, HZ, H0, H1, H2, H3, H4, hX, hY, hZ, h0, j9, h1, h2, h3 int32
	var h4, h5, h6, h7, h8, h9, ia, ib, H5, H6, H7, H8, H9, Ia, Ib, Ic int32
	var Id, Ie, If, Ig, Ih, Ii, Ij, Ik, Il, Im, In, Io, Ip, Iq, Ir, Is int32
	var It, Iu, eC, ic, id, Iv, Iw int32
	_, _, _, _ = Jy, JD, S3, VY
	Ix = m.G0
	b = Ix - 80
	m.G0 = b
	og = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < og {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = og + 1
fb:
	cV = m.Env.PySequence_Contains(m, l3, l0)
	a = m.M
	if -1 < cV {
		goto fc
	}
	oh = m.G1
	Fn4659(m, oh+52013, 519, oh+1823)
	a = m.M
	eC = l1
	ic = b
	id = 0
z:
	Iv = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < Iv {
		goto aG
	}
	Iw = Iv + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = Iw
	if Iw != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
aG:
	m.G0 = ic + 80
	return id
fc:
	Iy = m.G14
	Iz = m.G26
	if cV == 1 {
		goto fd
	}
	t = Iy
fe:
	oi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < oi {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = oi + 1
ff:
	IA = m.G5
	ie = *(*int32)(unsafe.Add(a, uint32(IA)))
	if 1073741823 < ie {
		goto aH
	}
	IB = m.G5
	*(*int32)(unsafe.Add(a, uint32(IB))) = ie + 1
	if ie == 1073741823 {
		goto aH
	}
	IC = m.G5
	*(*int32)(unsafe.Add(a, uint32(IC))) = ie + 2
aH:
	oj = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[30])))
	ka = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[31])))
	IE = *(*int32)(unsafe.Add(a, uint32(ka)+12))
	fq = m.Env.X_PyDict_GetItem_KnownHash(m, ID, ka, IE)
	a = m.M
	if fq == 0 {
		goto fg
	}
	ok = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < ok {
		ak = fq
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = ok + 1
	ak = fq
aI:
	on = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[30])))
	kb = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[32])))
	IL = *(*int32)(unsafe.Add(a, uint32(kb)+12))
	fr = m.Env.X_PyDict_GetItem_KnownHash(m, IK, kb, IL)
	a = m.M
	if fr == 0 {
		goto fh
	}
	oo = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < oo {
		bd = fr
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = oo + 1
	bd = fr
aJ:
	IR = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	IS = m.G32
	if IR == IS {
		goto fi
	}
	ov = b + 52
	fs = bd
	ow = -2147483647
	eD = 0
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eD
	ox = 0
	al = Fn4655(m, fs, ov, ow, ox)
	a = m.M
	if eD == ox {
		goto P
	}
	oy = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < oy {
		goto P
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = oz
	if oz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
P:
	oA = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < oA {
		goto aK
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = oB
	if oB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
aK:
	IT = m.G5
	ig = 0
	if al == ig {
		HM = IT
		HN = ig
		goto aL
	}
	IU = m.G26
	if al == IU {
		goto aM
	}
	IV = m.G14
	if al == IV {
		goto aM
	}
	IW = m.G5
	if al != IW {
		goto fk
	}
aM:
	IX = m.G26
	oF = base.B2i32(al == IX)
fl:
	oG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oG {
		goto aN
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = oH
	if oH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aN:
	if oF == 0 {
		i = l1
		goto aO
	}
	IY = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[33])))
	IZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oJ = *(*int32)(unsafe.Add(a, uint32(IZ)+72))
	if oJ == 0 {
		goto fm
	}
	I0 = m.T0[oJ].(func(*base.Module, int32, int32) int32)(m, l1, oI)
	a = m.M
	ke = I0
fn:
	I2 = m.G5
	if ke != 0 {
		goto fo
	}
	oc = l1
	od = I2
	oe = 525
	of = ig
aP:
	cU = 0
	hL = oc
	hM = cU
	fp = od
	hN = oe
	hO = cU
	hP = of
	hQ = cU
	hR = cU
	hS = cU
	hT = cU
	hU = cU
	hV = cU
	hW = ak
A:
	aZ = hL
	a0 = hM
	a1 = fp
	a2 = fp
	a3 = hN
	a4 = hO
	a5 = hP
	a6 = hQ
	a7 = hR
	a8 = hS
	a9 = hT
	ba = hU
	bb = hV
	bc = hW
c:
	HP = m.G1
	Fn4659(m, HP+52013, a3, HP+1823)
	a = m.M
	HQ = aZ
	HR = b
	HS = a0
	HT = t
	HU = a1
	HV = a2
	HW = a4
	HX = a5
	HY = a6
	HZ = a7
	H0 = a8
	H1 = a9
	H2 = ba
	H3 = bb
	H4 = bc
fp:
	hX = HQ
	hY = HR
	hZ = HS
	h0 = 0
	j9 = HT
	h1 = HU
	h2 = HV
	h3 = HW
	h4 = HX
	h5 = HY
	h6 = HZ
	h7 = H0
	h8 = H1
	h9 = H2
	ia = H3
	ib = H4
fq:
	H5 = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < H5 {
		goto aQ
	}
	H6 = H5 + -1
	*(*int32)(unsafe.Add(a, uint32(j9))) = H6
	if H6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j9)
	a = m.M
aQ:
	if h1 == 0 {
		goto Q
	}
	H7 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < H7 {
		goto Q
	}
	H8 = H7 + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = H8
	if H8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
Q:
	if h2 == 0 {
		goto R
	}
	H9 = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < H9 {
		goto R
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = Ia
	if Ia != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
R:
	if ib == 0 {
		goto S
	}
	Ib = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < Ib {
		goto S
	}
	Ic = Ib + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = Ic
	if Ic != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
S:
	if hZ == 0 {
		goto T
	}
	Id = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < Id {
		goto T
	}
	Ie = Id + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = Ie
	if Ie != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
T:
	if ia == 0 {
		goto U
	}
	If = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < If {
		goto U
	}
	Ig = If + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = Ig
	if Ig != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
U:
	if h9 == 0 {
		goto V
	}
	Ih = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < Ih {
		goto V
	}
	Ii = Ih + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = Ii
	if Ii != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
V:
	if h8 == 0 {
		goto W
	}
	Ij = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < Ij {
		goto W
	}
	Ik = Ij + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = Ik
	if Ik != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
W:
	if h3 == 0 {
		goto X
	}
	Il = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < Il {
		goto X
	}
	Im = Il + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = Im
	if Im != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
X:
	if h7 == 0 {
		goto Y
	}
	In = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < In {
		goto Y
	}
	Io = In + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = Io
	if Io != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
Y:
	if h6 == 0 {
		goto Z
	}
	Ip = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < Ip {
		goto Z
	}
	Iq = Ip + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = Iq
	if Iq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
Z:
	if h5 == 0 {
		goto aa
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < Ir {
		goto aa
	}
	Is = Ir + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = Is
	if Is != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
aa:
	if h4 == 0 {
		eC = hX
		ic = hY
		id = h0
		goto z
	}
	It = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < It {
		eC = hX
		ic = hY
		id = h0
		goto z
	}
	Iu = It + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = Iu
	if Iu != 0 {
		eC = hX
		ic = hY
		id = h0
		goto z
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
	eC = hX
	ic = hY
	id = h0
	goto z
fd:
	t = Iz
	goto fe
aR:
	aY = 0
	hL = l1
	hM = aY
	fp = HO
	hN = 522
	hO = aY
	hP = aY
	hQ = aY
	hR = aY
	hS = aY
	hT = aY
	hU = aY
	hV = aY
	hW = aY
	goto A
fg:
	ol = m.Env.PyErr_Occurred(m)
	a = m.M
	if ol == 0 {
		goto fr
	}
	IF = m.G20
	IG = *(*int32)(unsafe.Add(a, uint32(IF)))
	IH = m.G5
	II = m.Env.PyErr_GivenExceptionMatches(m, ol, IG)
	a = m.M
	if II == 0 {
		HO = IH
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fr:
	IJ = m.G5
	om = Fn4666(m, ka)
	a = m.M
	if om == 0 {
		HO = IJ
		goto aR
	}
	ak = om
	goto aI
aL:
	oc = l1
	od = HM
	oe = 523
	of = HN
	goto aP
aS:
	HM = HL
	HN = 0
	goto aL
fh:
	op = m.Env.PyErr_Occurred(m)
	a = m.M
	if op == 0 {
		goto fs
	}
	IM = m.G20
	IN = *(*int32)(unsafe.Add(a, uint32(IM)))
	IO = m.G5
	IP = m.Env.PyErr_GivenExceptionMatches(m, op, IN)
	a = m.M
	if IP == 0 {
		HL = IO
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fs:
	IQ = m.G5
	oq = Fn4666(m, kb)
	a = m.M
	if oq == 0 {
		HL = IQ
		goto aS
	}
	bd = oq
	goto aJ
fi:
	kc = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	kd = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	or = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < or {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(kd))) = or + 1
ft:
	os = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < os {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(kc))) = os + 1
fu:
	ot = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ot {
		goto aT
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ou
	if ou != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aT:
	ov = b + 48
	fs = kc
	ow = 2
	eD = kd
	goto fj
aU:
	oc = i
	od = HK
	oe = 526
	of = ig
	goto aP
aV:
	cT = 0
	hL = i
	hM = cT
	fp = HI
	hN = 528
	hO = cT
	hP = HJ
	hQ = cT
	hR = cT
	hS = cT
	hT = cT
	hU = cT
	hV = cT
	hW = c
	goto A
aW:
	HI = HH
	HJ = 0
	goto aV
B:
	HG = m.G1
	Fn4659(m, HG+52013, j1, HG+1823)
	a = m.M
	HQ = jT
	HR = jU
	HS = jV
	HT = jW
	HU = jX
	HV = jY
	HW = jZ
	HX = j0
	HY = j2
	HZ = j3
	H0 = j4
	H1 = j5
	H2 = j6
	H3 = j7
	H4 = j8
	goto fp
s:
	HE = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < HE {
		jT = el
		jU = em
		jV = en
		jW = eo
		jX = ep
		jY = eq
		jZ = er
		j0 = es
		j1 = eu
		j2 = ev
		j3 = ew
		j4 = ex
		j5 = ey
		j6 = ez
		j7 = eA
		j8 = eB
		goto B
	}
	HF = HE + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = HF
	if HF != 0 {
		jT = el
		jU = em
		jV = en
		jW = eo
		jX = ep
		jY = eq
		jZ = er
		j0 = es
		j1 = eu
		j2 = ev
		j3 = ew
		j4 = ex
		j5 = ey
		j6 = ez
		j7 = eA
		j8 = eB
		goto B
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
	jT = el
	jU = em
	jV = en
	jW = eo
	jX = ep
	jY = eq
	jZ = er
	j0 = es
	j1 = eu
	j2 = ev
	j3 = ew
	j4 = ex
	j5 = ey
	j6 = ez
	j7 = eA
	j8 = eB
	goto B
i:
	if cK == 0 {
		jT = cC
		jU = cD
		jV = cE
		jW = cF
		jX = cG
		jY = cH
		jZ = cI
		j0 = cJ
		j1 = cL
		j2 = cM
		j3 = cN
		j4 = cO
		j5 = cP
		j6 = cQ
		j7 = cR
		j8 = cS
		goto B
	}
	el = cC
	em = cD
	en = cE
	eo = cF
	ep = cG
	eq = cH
	er = cI
	es = cJ
	et = cK
	eu = cL
	ev = cM
	ew = cN
	ex = cO
	ey = cP
	ez = cQ
	eA = cR
	eB = cS
	goto s
aX:
	HC = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < HC {
		cC = jB
		cD = jC
		cE = jD
		cF = jE
		cG = jF
		cH = jG
		cI = jH
		cJ = jI
		cK = jJ
		cL = jK
		cM = jM
		cN = jN
		cO = jO
		cP = jP
		cQ = jQ
		cR = jR
		cS = jS
		goto i
	}
	HD = HC + -1
	*(*int32)(unsafe.Add(a, uint32(jL))) = HD
	if HD != 0 {
		cC = jB
		cD = jC
		cE = jD
		cF = jE
		cG = jF
		cH = jG
		cI = jH
		cJ = jI
		cK = jJ
		cL = jK
		cM = jM
		cN = jN
		cO = jO
		cP = jP
		cQ = jQ
		cR = jR
		cS = jS
		goto i
	}
	m.Env.X_Py_Dealloc(m, jL)
	a = m.M
	cC = jB
	cD = jC
	cE = jD
	cF = jE
	cG = jF
	cH = jG
	cI = jH
	cJ = jI
	cK = jJ
	cL = jK
	cM = jM
	cN = jN
	cO = jO
	cP = jP
	cQ = jQ
	cR = jR
	cS = jS
	goto i
C:
	if ek == 0 {
		goto ab
	}
	Hu = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < Hu {
		goto ab
	}
	Hv = Hu + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = Hv
	if Hv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
ab:
	if ei == 0 {
		goto ac
	}
	Hw = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < Hw {
		goto ac
	}
	Hx = Hw + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = Hx
	if Hx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
ac:
	if eh == 0 {
		goto ad
	}
	Hy = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < Hy {
		goto ad
	}
	Hz = Hy + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = Hz
	if Hz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
ad:
	if ej == 0 {
		goto ae
	}
	HA = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < HA {
		goto ae
	}
	HB = HA + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = HB
	if HB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
ae:
	if hD == 0 {
		cC = ht
		cD = hu
		cE = hv
		cF = hw
		cG = hx
		cH = hy
		cI = hz
		cJ = hA
		cK = hB
		cL = hC
		cM = hE
		cN = hF
		cO = hG
		cP = hH
		cQ = hI
		cR = hJ
		cS = hK
		goto i
	}
	jB = ht
	jC = hu
	jD = hv
	jE = hw
	jF = hx
	jG = hy
	jH = hz
	jI = hA
	jJ = hB
	jK = hC
	jL = hD
	jM = hE
	jN = hF
	jO = hG
	jP = hH
	jQ = hI
	jR = hJ
	jS = hK
	goto aX
n:
	Hs = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < Hs {
		ht = cf
		eh = cg
		ei = ch
		hu = ci
		ej = cj
		hv = ck
		hw = cm
		ek = cn
		hx = co
		hy = cp
		hz = cq
		hA = cr
		hB = cs
		hC = ct
		hD = cu
		hE = cv
		hF = cw
		hG = cx
		hH = cy
		hI = cz
		hJ = cA
		hK = cB
		goto C
	}
	Ht = Hs + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = Ht
	if Ht != 0 {
		ht = cf
		eh = cg
		ei = ch
		hu = ci
		ej = cj
		hv = ck
		hw = cm
		ek = cn
		hx = co
		hy = cp
		hz = cq
		hA = cr
		hB = cs
		hC = ct
		hD = cu
		hE = cv
		hF = cw
		hG = cx
		hH = cy
		hI = cz
		hJ = cA
		hK = cB
		goto C
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	ht = cf
	eh = cg
	ei = ch
	hu = ci
	ej = cj
	hv = ck
	hw = cm
	ek = cn
	hx = co
	hy = cp
	hz = cq
	hA = cr
	hB = cs
	hC = ct
	hD = cu
	hE = cv
	hF = cw
	hG = cx
	hH = cy
	hI = cz
	hJ = cA
	hK = cB
	goto C
D:
	if hc == 0 {
		ht = g6
		eh = g7
		ei = g8
		hu = g9
		ej = ha
		hv = hb
		hw = hd
		ek = he
		hx = hf
		hy = hg
		hz = hh
		hA = hi
		hB = hj
		hC = hk
		hD = hl
		hE = hm
		hF = hn
		hG = ho
		hH = hp
		hI = hq
		hJ = hr
		hK = hs
		goto C
	}
	cf = g6
	cg = g7
	ch = g8
	ci = g9
	cj = ha
	ck = hb
	cl = hc
	cm = hd
	cn = he
	co = hf
	cp = hg
	cq = hh
	cr = hi
	cs = hj
	ct = hk
	cu = hl
	cv = hm
	cw = hn
	cx = ho
	cy = hp
	cz = hq
	cA = hr
	cB = hs
	goto n
af:
	Hq = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < Hq {
		goto aY
	}
	Hr = Hq + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = Hr
	if Hr != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
aY:
	g6 = nP
	g7 = oa
	g8 = n9
	g9 = nQ
	ha = ob
	hb = nR
	hc = nS
	hd = nT
	he = nU
	hf = nV
	hg = nW
	hh = nX
	hi = nY
	hj = nZ
	hk = n0
	hl = n1
	hm = n2
	hn = n3
	ho = n4
	hp = n5
	hq = n6
	hr = n7
	hs = n8
	goto D
E:
	bK = 0
	if gS == bK {
		g6 = gL
		g7 = bK
		g8 = bK
		g9 = gM
		ha = bK
		hb = gN
		hc = gO
		hd = gP
		he = bK
		hf = gQ
		hg = gR
		hh = gT
		hi = gU
		hj = gV
		hk = gW
		hl = gX
		hm = gY
		hn = gZ
		ho = g0
		hp = g1
		hq = g2
		hr = g3
		hs = g4
		goto D
	}
	nP = gL
	nQ = gM
	nR = gN
	nS = gO
	nT = gP
	nU = bK
	nV = gQ
	nW = gR
	g5 = gS
	nX = gT
	nY = gU
	nZ = gV
	n0 = gW
	n1 = gX
	n2 = gY
	n3 = gZ
	n4 = g0
	n5 = g1
	n6 = g2
	n7 = g3
	n8 = g4
	n9 = bK
	oa = bK
	ob = bK
	goto af
g:
	Ho = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Ho {
		gL = aF
		gM = b
		gN = aG
		gO = aH
		gP = t
		gQ = aJ
		gR = aK
		gS = aL
		gT = aM
		gU = aN
		gV = aO
		gW = aP
		gX = aQ
		gY = aR
		gZ = aS
		g0 = aT
		g1 = aU
		g2 = aV
		g3 = aW
		g4 = aX
		goto E
	}
	Hp = Ho + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = Hp
	if Hp != 0 {
		gL = aF
		gM = b
		gN = aG
		gO = aH
		gP = t
		gQ = aJ
		gR = aK
		gS = aL
		gT = aM
		gU = aN
		gV = aO
		gW = aP
		gX = aQ
		gY = aR
		gZ = aS
		g0 = aT
		g1 = aU
		g2 = aV
		g3 = aW
		g4 = aX
		goto E
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	gL = aF
	gM = b
	gN = aG
	gO = aH
	gP = t
	gQ = aJ
	gR = aK
	gS = aL
	gT = aM
	gU = aN
	gV = aO
	gW = aP
	gX = aQ
	gY = aR
	gZ = aS
	g0 = aT
	g1 = aU
	g2 = aV
	g3 = aW
	g4 = aX
	goto E
o:
	if d1 == 0 {
		gL = dY
		gM = b
		gN = dZ
		gO = d0
		gP = t
		gQ = d2
		gR = d3
		gS = d4
		gT = d5
		gU = d6
		gV = d7
		gW = d8
		gX = d9
		gY = ea
		gZ = eb
		g0 = ec
		g1 = ed
		g2 = ee
		g3 = ef
		g4 = eg
		goto E
	}
	aF = dY
	aG = dZ
	aH = d0
	aI = d1
	aJ = d2
	aK = d3
	aL = d4
	aM = d5
	aN = d6
	aO = d7
	aP = d8
	aQ = d9
	aR = ea
	aS = eb
	aT = ec
	aU = ed
	aV = ee
	aW = ef
	aX = eg
	goto g
t:
	nO = 0
	Hm = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < Hm {
		dY = dF
		dZ = dH
		d0 = dI
		d1 = dJ
		d2 = dK
		d3 = dL
		d4 = nO
		d5 = dM
		d6 = dN
		d7 = dO
		d8 = dP
		d9 = dQ
		ea = dR
		eb = dS
		ec = dT
		ed = dU
		ee = dV
		ef = dW
		eg = dX
		goto o
	}
	Hn = Hm + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = Hn
	if Hn != 0 {
		dY = dF
		dZ = dH
		d0 = dI
		d1 = dJ
		d2 = dK
		d3 = dL
		d4 = nO
		d5 = dM
		d6 = dN
		d7 = dO
		d8 = dP
		d9 = dQ
		ea = dR
		eb = dS
		ec = dT
		ed = dU
		ee = dV
		ef = dW
		eg = dX
		goto o
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	dY = dF
	dZ = dH
	d0 = dI
	d1 = dJ
	d2 = dK
	d3 = dL
	d4 = nO
	d5 = dM
	d6 = dN
	d7 = dO
	d8 = dP
	d9 = dQ
	ea = dR
	eb = dS
	ec = dT
	ed = dU
	ee = dV
	ef = dW
	eg = dX
	goto o
aZ:
	Hl = 0
	dF = i
	dG = G4
	dH = G6
	dI = G7
	dJ = G8
	dK = G9
	dL = Ha
	dM = Hb
	dN = Hc
	dO = Hl
	dP = Hd
	dQ = Hl
	dR = He
	dS = Hf
	dT = Hg
	dU = Hh
	dV = Hi
	dW = Hj
	dX = Hk
	goto t
ag:
	G4 = nz
	G6 = nA
	G7 = 0
	G8 = nB
	G9 = nC
	Ha = nD
	Hb = nE
	Hc = nF
	Hd = nG
	He = nH
	Hf = nI
	Hg = nJ
	Hh = nK
	Hi = nL
	Hj = nM
	Hk = nN
	goto aZ
a0:
	ny = 0
	nz = GQ
	nA = GR
	nB = ny
	nC = GS
	nD = GT
	nE = GU
	nF = ny
	nG = GV
	nH = ny
	nI = GW
	nJ = GX
	nK = GY
	nL = GZ
	nM = G2
	nN = G3
	goto ag
a1:
	GQ = GF
	GR = GG
	GS = GH
	GT = GI
	GU = GJ
	GV = GK
	GW = 0
	GX = GL
	GY = GM
	GZ = GN
	G2 = GO
	G3 = GP
	goto a0
a2:
	GE = 0
	GF = Gv
	GG = Gw
	GH = Gx
	GI = Gy
	GJ = GE
	GK = Gz
	GL = GE
	GM = GA
	GN = GB
	GO = GC
	GP = GD
	goto a1
a3:
	Gv = Gn
	Gw = Go
	Gx = Gp
	Gy = Gq
	Gz = Gr
	GA = 0
	GB = Gs
	GC = Gt
	GD = Gu
	goto a2
a4:
	Gm = 0
	Gn = Gg
	Go = Gh
	Gp = Gi
	Gq = Gj
	Gr = Gk
	Gs = Gm
	Gt = Gm
	Gu = Gl
	goto a3
F:
	Gg = C
	Gh = jz
	Gi = gK
	Gj = gK
	Gk = jA
	Gl = c
	goto a4
ah:
	nx = 0
	dY = i
	dZ = nj
	d0 = nx
	d1 = nk
	d2 = nl
	d3 = nm
	d4 = nn
	d5 = no
	d6 = np
	d7 = nx
	d8 = nq
	d9 = nx
	ea = nr
	eb = ns
	ec = nt
	ed = nu
	ee = nv
	ef = nw
	eg = c
	goto o
a5:
	nj = F3
	nk = F4
	nl = F5
	nm = F6
	nn = 0
	no = F7
	np = F8
	nq = F9
	nr = Ga
	ns = Gb
	nt = Gc
	nu = Gd
	nv = Ge
	nw = Gf
	goto ah
a6:
	FZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < FZ {
		goto a7
	}
	F0 = FZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = F0
	if F0 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a7:
	VU = m.G5
	VV = Fn4931(m)
	a = m.M
	if VV != 0 {
		ni = VU
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = FY
	F1 = m.G1
	if cW != 0 {
		goto fw
	}
	F2 = 29040
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F1 + F2
	VW = m.G34
	VX = *(*int32)(unsafe.Add(a, uint32(VW)))
	VY = m.Env.PyErr_Format(m, VX, F1+55460, b+32)
	a = m.M
	VZ = m.G5
	ni = VZ
fv:
	ce = 0
	F3 = 0
	F4 = cW
	F5 = ni
	F6 = ni
	F7 = ce
	F8 = ce
	F9 = 528
	Ga = ce
	Gb = ce
	Gc = ce
	Gd = ce
	Ge = ce
	Gf = ce
	goto a5
a8:
	gJ = 0
	hL = i
	hM = d
	fp = FU
	hN = FV
	hO = gJ
	hP = FW
	hQ = FX
	hR = gJ
	hS = gJ
	hT = gJ
	hU = gJ
	hV = e
	hW = c
	goto A
ai:
	FU = nf
	FV = ng
	FW = nh
	FX = 0
	goto a8
a9:
	nf = FT
	ng = 530
	nh = kj
	goto ai
ba:
	nf = FS
	ng = 532
	nh = 0
	goto ai
bb:
	jy = 0
	aZ = i
	a0 = d
	a1 = FM
	a2 = FN
	a3 = FO
	a4 = jy
	a5 = FP
	a6 = FQ
	a7 = FR
	a8 = jy
	a9 = jy
	ba = jy
	bb = e
	bc = c
	goto c
u:
	FM = gE
	FN = gF
	FO = gG
	FP = gH
	FQ = gI
	FR = 0
	goto bb
b:
	gE = L
	gF = N
	gG = O
	gH = P
	gI = 0
	goto u
bc:
	L = l
	N = FL
	O = 536
	P = 0
	goto b
aj:
	fo = 0
	nz = na
	nA = d
	nB = nb
	nC = l
	nD = nc
	nE = fo
	nF = fo
	nG = nd
	nH = fo
	nI = fo
	nJ = fo
	nK = fo
	nL = ne
	nM = e
	nN = c
	goto ag
v:
	aE = 0
	aF = i
	aG = d
	aH = aE
	aI = gz
	aJ = gA
	aK = gB
	aL = aE
	aM = aE
	aN = aE
	aO = gC
	aP = gD
	aQ = aE
	aR = aE
	aS = aE
	aT = aE
	aU = aE
	aV = aE
	aW = e
	aX = c
	goto g
bd:
	aD = 0
	dF = i
	dG = X
	dH = d
	dI = aD
	dJ = aD
	dK = l
	dL = FK
	dM = aD
	dN = aD
	dO = aD
	dP = 538
	dQ = aD
	dR = aD
	dS = aD
	dT = aD
	dU = aD
	dV = kt
	dW = e
	dX = c
	goto t
be:
	L = l
	N = FJ
	O = 540
	P = 0
	goto b
p:
	V = 0
	cf = i
	cg = V
	ch = V
	ci = b
	cj = V
	ck = d
	cl = fj
	cm = t
	cn = V
	co = fk
	cp = fl
	cq = V
	cr = V
	cs = fm
	ct = fn
	cu = V
	cv = V
	cw = V
	cx = V
	cy = V
	cz = V
	cA = e
	cB = c
	goto n
bf:
	nf = FI
	ng = 545
	nh = 0
	goto ai
bg:
	bJ = 0
	aF = i
	aG = d
	aH = bJ
	aI = FE
	aJ = m9
	aK = m9
	aL = bJ
	aM = bJ
	aN = bJ
	aO = FF
	aP = FG
	aQ = FH
	aR = bJ
	aS = bJ
	aT = bJ
	aU = bJ
	aV = bJ
	aW = e
	aX = c
	goto g
bh:
	L = q
	N = o
	O = 548
	P = 0
	goto b
q:
	FD = 0
	FM = q
	FN = fg
	FO = fh
	FP = FD
	FQ = FD
	FR = fi
	goto bb
G:
	gE = q
	gF = jv
	gG = jw
	gH = 0
	gI = jx
	goto u
bi:
	ju = 0
	aZ = i
	a0 = d
	a1 = F
	a2 = Fy
	a3 = Fz
	a4 = ju
	a5 = FA
	a6 = FB
	a7 = FC
	a8 = ju
	a9 = ju
	ba = ju
	bb = e
	bc = c
	goto c
w:
	Fx = 0
	Fy = gw
	Fz = gx
	FA = Fx
	FB = gy
	FC = Fx
	goto bi
ak:
	gw = bO
	gx = 570
	gy = 0
	goto w
al:
	gw = m8
	gx = 575
	gy = 0
	goto w
bj:
	U = 0
	cf = i
	cg = U
	ch = U
	ci = b
	cj = U
	ck = d
	cl = D
	cm = t
	cn = U
	co = F
	cp = Fw
	cq = U
	cr = U
	cs = kH
	ct = 578
	cu = U
	cv = U
	cw = U
	cx = U
	cy = U
	cz = U
	cA = e
	cB = c
	goto n
bk:
	Fv = 0
	nP = i
	nQ = b
	nR = Fc
	nS = Fd
	nT = t
	nU = Fe
	nV = Ff
	nW = Fg
	g5 = Fh
	nX = Fi
	nY = Fj
	nZ = Fv
	n0 = Fk
	n1 = Fv
	n2 = Fl
	n3 = Fm
	n4 = Fn
	n5 = Fo
	n6 = Fp
	n7 = Fq
	n8 = Fr
	n9 = Fs
	oa = Ft
	ob = Fu
	goto af
bl:
	Fc = EU
	Fd = EV
	Fe = EW
	Ff = EX
	Fg = EY
	Fh = EZ
	Fi = E0
	Fj = E1
	Fk = E2
	Fl = E3
	Fm = E4
	Fn = E5
	Fo = E6
	Fp = E7
	Fq = E8
	Fr = E9
	Fs = Fa
	Ft = Fb
	Fu = 0
	goto bk
bm:
	EU = ED
	EV = EE
	EW = EF
	EX = EG
	EY = EH
	EZ = EI
	E0 = EJ
	E1 = EK
	E2 = EL
	E3 = EM
	E4 = EN
	E5 = EO
	E6 = EP
	E7 = EQ
	E8 = ER
	E9 = ES
	Fa = ET
	Fb = 0
	goto bl
bn:
	ED = En
	EE = Eo
	EF = Ep
	EG = Eq
	EH = Er
	EI = Es
	EJ = Et
	EK = Eu
	EL = Ev
	EM = Ew
	EN = Ex
	EO = Ey
	EP = Ez
	EQ = EA
	ER = EB
	ES = EC
	ET = 0
	goto bm
bo:
	En = D8
	Eo = D9
	Ep = 0
	Eq = Ea
	Er = Eb
	Es = Ec
	Et = Ed
	Eu = Ee
	Ev = Ef
	Ew = Eg
	Ex = Eh
	Ey = Ei
	Ez = Ej
	EA = Ek
	EB = El
	EC = Em
	goto bn
bp:
	dE = 0
	D8 = d
	D9 = D
	Ea = F
	Eb = D7
	Ec = bo
	Ed = dE
	Ee = dE
	Ef = 579
	Eg = dE
	Eh = dE
	Ei = dE
	Ej = dE
	Ek = dE
	El = e
	Em = c
	goto bo
bq:
	dD = 0
	En = d
	Eo = D
	Ep = bP
	Eq = F
	Er = D6
	Es = bo
	Et = dD
	Eu = dD
	Ev = 580
	Ew = dD
	Ex = dD
	Ey = dD
	Ez = dD
	EA = dD
	EB = e
	EC = c
	goto bn
br:
	dC = 0
	ED = d
	EE = D
	EF = bP
	EG = F
	EH = D5
	EI = bo
	EJ = dC
	EK = dC
	EL = 581
	EM = dC
	EN = dC
	EO = dC
	EP = dC
	EQ = dC
	ER = e
	ES = c
	ET = c4
	goto bm
bs:
	dB = 0
	EU = d
	EV = D
	EW = bP
	EX = F
	EY = D4
	EZ = bo
	E0 = dB
	E1 = dB
	E2 = 582
	E3 = dB
	E4 = dB
	E5 = dB
	E6 = dB
	E7 = dB
	E8 = e
	E9 = c
	Fa = c4
	Fb = eQ
	goto bl
bt:
	dA = 0
	Fc = d
	Fd = D
	Fe = bP
	Ff = F
	Fg = D3
	Fh = bo
	Fi = dA
	Fj = dA
	Fk = 583
	Fl = dA
	Fm = dA
	Fn = dA
	Fo = dA
	Fp = dA
	Fq = e
	Fr = c
	Fs = c4
	Ft = eQ
	Fu = fW
	goto bk
fy:
	hX = i
	hY = b
	hZ = d
	h0 = DU
	j9 = t
	h1 = af
	h2 = p
	h3 = T
	h4 = ag
	h5 = ah
	h6 = ai
	h7 = aj
	h8 = r
	h9 = s
	ia = e
	ib = c
	goto fq
am:
	jt = 0
	if jc == jt {
		dY = jb
		dZ = jd
		d0 = jt
		d1 = je
		d2 = jf
		d3 = jg
		d4 = jt
		d5 = jh
		d6 = ji
		d7 = jj
		d8 = jk
		d9 = jl
		ea = jm
		eb = jn
		ec = jo
		ed = jp
		ee = jq
		ef = jr
		eg = js
		goto o
	}
	dF = jb
	dG = jc
	dH = jd
	dI = jt
	dJ = je
	dK = jf
	dL = jg
	dM = jh
	dN = ji
	dO = jj
	dP = jk
	dQ = jl
	dR = jm
	dS = jn
	dT = jo
	dU = jp
	dV = jq
	dW = jr
	dX = js
	goto t
fk:
	oC = 0
	oD = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	oE = m.G5
	if oC <= oD {
		oF = oD
		goto fl
	}
	W = 0
	jb = l1
	jc = al
	jd = W
	je = W
	jf = oE
	jg = oE
	jh = W
	ji = W
	jj = oC
	jk = 523
	jl = W
	jm = W
	jn = W
	jo = W
	jp = W
	jq = W
	jr = W
	js = ak
	goto am
aO:
	oM = m.G1
	I3 = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[30])))
	kf = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[34])))
	I4 = *(*int32)(unsafe.Add(a, uint32(kf)+12))
	ft = m.Env.X_PyDict_GetItem_KnownHash(m, I3, kf, I4)
	a = m.M
	if ft == 0 {
		goto fz
	}
	oN = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < oN {
		be = ft
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = oN + 1
	be = ft
bu:
	Ja = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[35])))
	Jb = *(*int32)(unsafe.Add(a, uint32(be)+4))
	oR = *(*int32)(unsafe.Add(a, uint32(Jb)+72))
	if oR == 0 {
		goto fA
	}
	Jc = m.T0[oR].(func(*base.Module, int32, int32) int32)(m, be, oQ)
	a = m.M
	bf = Jc
fB:
	oS = m.G5
	if bf != 0 {
		goto fC
	}
	Gg = be
	Gh = 0
	Gi = oS
	Gj = oS
	Gk = 526
	Gl = ak
	goto a4
fm:
	I1 = m.Env.PyObject_GetAttr(m, l1, oI)
	a = m.M
	ke = I1
	goto fn
fo:
	oK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < oK {
		goto bv
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = oL
	if oL != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bv:
	i = ke
	goto aO
fz:
	oO = m.Env.PyErr_Occurred(m)
	a = m.M
	if oO == 0 {
		goto fD
	}
	I5 = m.G20
	I6 = *(*int32)(unsafe.Add(a, uint32(I5)))
	I7 = m.G5
	I8 = m.Env.PyErr_GivenExceptionMatches(m, oO, I6)
	a = m.M
	if I8 == 0 {
		HK = I7
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fD:
	I9 = m.G5
	oP = Fn4666(m, kf)
	a = m.M
	if oP == 0 {
		HK = I9
		goto aU
	}
	be = oP
	goto bu
fA:
	Jd = m.Env.PyObject_GetAttr(m, be, oQ)
	a = m.M
	bf = Jd
	goto fB
fC:
	oT = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < oT {
		goto bw
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = oU
	if oU != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bw:
	Je = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[36])))
	Jf = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	oW = *(*int32)(unsafe.Add(a, uint32(Jf)+72))
	if oW == 0 {
		goto fE
	}
	Jg = m.T0[oW].(func(*base.Module, int32, int32) int32)(m, bf, oV)
	a = m.M
	eE = Jg
fF:
	oX = m.G5
	if eE != 0 {
		goto fG
	}
	am = 0
	D8 = am
	D9 = am
	Ea = oX
	Eb = oX
	Ec = bf
	Ed = am
	Ee = am
	Ef = 526
	Eg = am
	Eh = am
	Ei = am
	Ej = am
	Ek = am
	El = am
	Em = ak
	goto bo
fE:
	Jh = m.Env.PyObject_GetAttr(m, bf, oV)
	a = m.M
	eE = Jh
	goto fF
fG:
	oY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < oY {
		goto bx
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = oZ
	if oZ != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bx:
	o0 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < o0 {
		goto by
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = o1
	if o1 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
by:
	if i != eE {
		goto fH
	}
	c = ak
an:
	o5 = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[30])))
	kg = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[37])))
	Jj = *(*int32)(unsafe.Add(a, uint32(kg)+12))
	fu = m.Env.X_PyDict_GetItem_KnownHash(m, Ji, kg, Jj)
	a = m.M
	if fu == 0 {
		goto fI
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < o6 {
		bg = fu
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = o6 + 1
	bg = fu
bz:
	Jp = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Jq = m.G32
	if Jp == Jq {
		goto fJ
	}
	pd = b + 52
	fv = bg
	pe = -2147483647
	eF = 0
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eF
	pf = 0
	C = Fn4655(m, fv, pd, pe, pf)
	a = m.M
	if eF == pf {
		goto ao
	}
	pg = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < pg {
		goto ao
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = ph
	if ph != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
ao:
	pi = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < pi {
		goto bA
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = pj
	if pj != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
bA:
	Jr = m.G5
	kj = 0
	if C == kj {
		HI = Jr
		HJ = kj
		goto aV
	}
	pk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Js = m.G13
	if pk == Js {
		goto fL
	}
	Jt = m.G11
	if pk != Jt {
		goto fM
	}
	pl = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if pl != 2 {
		fw = pl
		goto bB
	}
	pm = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(pm)))
	pn = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < pn {
		po = pm
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(ih))) = pn + 1
	Ju = *(*int32)(unsafe.Add(a, uint32(C)+12))
	po = Ju
fN:
	kk = *(*int32)(unsafe.Add(a, uint32(po)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(kk)))
	if pp <= 1073741823 {
		pw = pp
		kn = kk
		px = ih
		goto bC
	}
	fx = kk
	fy = ih
bD:
	py = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < py {
		e = fx
		d = fy
		goto H
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = pz
	if pz == 0 {
		pG = C
		pH = fx
		pI = fy
		goto bE
	}
	e = fx
	d = fy
H:
	pJ = m.G1
	JJ = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[30])))
	kp = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[38])))
	JK = *(*int32)(unsafe.Add(a, uint32(kp)+12))
	fA = m.Env.X_PyDict_GetItem_KnownHash(m, JJ, kp, JK)
	a = m.M
	if fA == 0 {
		goto fO
	}
	pK = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < pK {
		cX = fA
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = pK + 1
	cX = fA
bF:
	pN = m.Env.PyObject_IsInstance(m, e, cX)
	a = m.M
	pO = m.G5
	if pN != -1 {
		goto fP
	}
	ku = cX
	kv = pO
	kw = pO
	kx = 530
	ky = 0
bG:
	Gn = ku
	Go = d
	Gp = kv
	Gq = kw
	Gr = kx
	Gs = ky
	Gt = e
	Gu = c
	goto a3
fH:
	o2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < o2 {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = o2 + 1
fQ:
	o3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < o3 {
		c = i
		goto an
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = o4
	if o4 != 0 {
		c = i
		goto an
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	c = i
	goto an
fI:
	o7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o7 == 0 {
		goto fR
	}
	Jk = m.G20
	Jl = *(*int32)(unsafe.Add(a, uint32(Jk)))
	Jm = m.G5
	Jn = m.Env.PyErr_GivenExceptionMatches(m, o7, Jl)
	a = m.M
	if Jn == 0 {
		HH = Jm
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fR:
	Jo = m.G5
	o8 = Fn4666(m, kg)
	a = m.M
	if o8 == 0 {
		HH = Jo
		goto aW
	}
	bg = o8
	goto bz
fJ:
	kh = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	ki = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	o9 = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < o9 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(ki))) = o9 + 1
fS:
	pa = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < pa {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(kh))) = pa + 1
fT:
	pb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < pb {
		goto bH
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = pc
	if pc != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bH:
	pd = b + 48
	fv = kh
	pe = 2
	eF = ki
	goto fK
bE:
	m.Env.X_Py_Dealloc(m, pG)
	a = m.M
	e = pH
	d = pI
	goto H
fM:
	JF = m.G5
	Q = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if Q != 0 {
		goto fU
	}
	jz = 0
	gK = JF
	jA = 528
	goto F
bC:
	*(*int32)(unsafe.Add(a, uint32(kn))) = pw + 1
	fx = kn
	fy = px
	goto bD
fV:
	ii = *(*int32)(unsafe.Add(a, uint32(C)+16))
	pu = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < pu {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(ii))) = pu + 1
fW:
	km = *(*int32)(unsafe.Add(a, uint32(C)+20))
	pv = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741824 <= pv {
		fx = km
		fy = ii
		goto bD
	}
	pw = pv
	kn = km
	px = ii
	goto bC
bB:
	if fw < 3 {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	Jv = m.G1
	Jw = m.G34
	Jx = *(*int32)(unsafe.Add(a, uint32(Jw)))
	Jy = m.Env.PyErr_Format(m, Jx, Jv+106415, b)
	a = m.M
	Jz = m.G5
	jz = 0
	gK = Jz
	jA = 528
	goto F
fL:
	pq = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if pq == 2 {
		goto fV
	}
	fw = pq
	goto bB
fX:
	kl = 0
	pr = 528
	JA = m.G5
	if fw < kl {
		jz = kl
		gK = JA
		jA = pr
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fw
	ps = m.G1
	if fw == 1 {
		goto fY
	}
	pt = 29040
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ps + pt
	JB = m.G34
	JC = *(*int32)(unsafe.Add(a, uint32(JB)))
	JD = m.Env.PyErr_Format(m, JC, ps+55460, b+16)
	a = m.M
	JE = m.G5
	jz = kl
	gK = JE
	jA = pr
	goto F
fY:
	pt = 106951
	goto fZ
fU:
	pA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < pA {
		goto bI
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = pB
	if pB != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bI:
	JG = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(JG)+112))
	cW = m.T0[ko].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if cW == 0 {
		FY = 0
		goto a6
	}
	fz = m.T0[ko].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if fz == 0 {
		FY = 1
		goto a6
	}
	pC = 0
	JH = m.T0[ko].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	JI = Fn4934(m, JH, 2)
	a = m.M
	pD = m.G5
	if !(pC <= JI) {
		an = 0
		aF = i
		aG = an
		aH = Q
		aI = cW
		aJ = pD
		aK = pD
		aL = fz
		aM = an
		aN = an
		aO = pC
		aP = 528
		aQ = an
		aR = an
		aS = an
		aT = an
		aU = an
		aV = an
		aW = an
		aX = c
		goto g
	}
	pE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < pE {
		e = fz
		d = cW
		goto H
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = pF
	if pF != 0 {
		e = fz
		d = cW
		goto H
	}
	pG = Q
	pH = fz
	pI = cW
	goto bE
fO:
	pL = m.Env.PyErr_Occurred(m)
	a = m.M
	if pL == 0 {
		goto f0
	}
	JL = m.G20
	JM = *(*int32)(unsafe.Add(a, uint32(JL)))
	JN = m.G5
	JO = m.Env.PyErr_GivenExceptionMatches(m, pL, JM)
	a = m.M
	if JO == 0 {
		FT = JN
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f0:
	JP = m.G5
	pM = Fn4666(m, kp)
	a = m.M
	if pM == 0 {
		FT = JP
		goto a9
	}
	cX = pM
	goto bF
ap:
	jb = i
	jc = mX
	jd = d
	je = mY
	jf = mZ
	jg = p
	jh = m0
	ji = m1
	jj = m2
	jk = m3
	jl = m4
	jm = m5
	jn = m6
	jo = m7
	jp = r
	jq = s
	jr = e
	js = c
	goto am
d:
	VP = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(VP)+uint32(_consts[39])))
	cd = Fn4654(m, VQ)
	a = m.M
	if cd != 0 {
		goto f1
	}
	aZ = i
	a0 = d
	a1 = af
	a2 = p
	a3 = 674
	a4 = T
	a5 = ag
	a6 = ah
	a7 = ai
	a8 = aj
	a9 = r
	ba = s
	bb = e
	bc = c
	goto c
bJ:
	GF = DJ
	GG = d
	GH = g
	GI = p
	GJ = DK
	GK = DL
	GL = DM
	GM = r
	GN = s
	GO = e
	GP = c
	goto a1
I:
	DJ = i7
	DK = i8
	DL = i9
	DM = 0
	goto bJ
aq:
	mU = 0
	el = i
	em = b
	en = d
	eo = t
	ep = g
	eq = p
	er = mQ
	es = mU
	et = mR
	eu = mS
	ev = mU
	ew = mT
	ex = mU
	ey = r
	ez = s
	eA = e
	eB = c
	goto s
bK:
	mQ = DI
	mR = ac
	mS = 624
	mT = xy
	goto aq
bL:
	aZ = i
	a0 = d
	a1 = g
	a2 = p
	a3 = DD
	a4 = DE
	a5 = DF
	a6 = DG
	a7 = DH
	a8 = 0
	a9 = r
	ba = s
	bb = e
	bc = c
	goto c
j:
	DC = 0
	DD = dw
	DE = dx
	DF = DC
	DG = DC
	DH = dy
	goto bL
bM:
	dv = 0
	aF = i
	aG = d
	aH = dv
	aI = Dy
	aJ = g
	aK = p
	aL = dv
	aM = Dz
	aN = dv
	aO = dv
	aP = DA
	aQ = DB
	aR = dv
	aS = dv
	aT = dv
	aU = r
	aV = s
	aW = e
	aX = c
	goto g
a:
	aZ = i
	a0 = d
	a1 = v
	a2 = p
	a3 = w
	a4 = x
	a5 = y
	a6 = z
	a7 = A
	a8 = c
	a9 = r
	ba = s
	bb = e
	bc = c
	goto c
e:
	Dx = 0
	v = g
	w = bG
	x = bH
	y = Dx
	z = Dx
	A = bI
	goto a
bN:
	bG = 632
	bH = Dw
	bI = 0
	goto e
bO:
	GQ = Dt
	GR = d
	GS = g
	GT = p
	GU = Du
	GV = Dv
	GW = 0
	GX = c
	GY = r
	GZ = s
	G2 = e
	G3 = c
	goto a0
bP:
	bG = Dr
	bH = Ds
	bI = 0
	goto e
bQ:
	bG = 634
	bH = Dp
	bI = Dq
	goto e
ar:
	aF = i
	aG = d
	aH = mF
	aI = mG
	aJ = mH
	aK = p
	aL = mI
	aM = mJ
	aN = mK
	aO = mL
	aP = mM
	aQ = mN
	aR = mO
	aS = mP
	aT = c
	aU = r
	aV = s
	aW = e
	aX = c
	goto g
bR:
	gv = 0
	mF = gv
	mG = Dl
	mH = g
	mI = gv
	mJ = Dm
	mK = gv
	mL = gv
	mM = Dn
	mN = Do
	mO = gv
	mP = h
	goto ar
bS:
	bG = 644
	bH = Dk
	bI = h
	goto e
as:
	cf = i
	cg = ms
	ch = mt
	ci = b
	cj = mu
	ck = d
	cl = mv
	cm = t
	cn = mw
	co = mx
	cp = p
	cq = my
	cr = mz
	cs = mA
	ct = mB
	cu = mC
	cv = mD
	cw = mE
	cx = c
	cy = r
	cz = s
	cA = e
	cB = c
	goto n
bT:
	fe = 0
	ms = fe
	mt = fe
	mu = fe
	mv = Df
	mw = fe
	mx = g
	my = Dg
	mz = fe
	mA = Dh
	mB = Di
	mC = Dj
	mD = fe
	mE = h
	goto as
J:
	el = i
	em = b
	en = d
	eo = t
	ep = i1
	eq = p
	er = i2
	es = i3
	et = i4
	eu = i5
	ev = i6
	ew = h
	ex = c
	ey = r
	ez = s
	eA = e
	eB = c
	goto s
bU:
	i1 = Da
	i2 = Db
	i3 = 0
	i4 = Dc
	i5 = Dd
	i6 = De
	goto J
h:
	TN = m.G1
	AS = *(*int32)(unsafe.Add(a, uint32(TN)+uint32(_consts[40])))
	TO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	AT = *(*int32)(unsafe.Add(a, uint32(TO)+72))
	if AT == 0 {
		goto f2
	}
	TP = m.T0[AT].(func(*base.Module, int32, int32) int32)(m, f, AS)
	a = m.M
	ae = TP
f3:
	TR = m.G5
	if ae == 0 {
		C9 = TR
		goto bV
	}
	TS = m.G26
	if ae == TS {
		goto bW
	}
	TT = m.G14
	if ae == TT {
		goto bW
	}
	TU = m.G5
	if ae != TU {
		goto f4
	}
bW:
	TV = m.G26
	AV = base.B2i32(ae == TV)
f5:
	AW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < AW {
		goto bX
	}
	AX = AW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = AX
	if AX != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bX:
	if AV != 0 {
		goto bY
	}
	TX = m.G1
	TY = *(*int32)(unsafe.Add(a, uint32(TX)+uint32(_consts[41])))
	AY = m.G5
	ax = Fn4958(m, f, TY, AY)
	a = m.M
	if ax == 0 {
		C9 = AY
		goto bV
	}
	TZ = m.G26
	if ax == TZ {
		goto bZ
	}
	T1 = m.G14
	if ax == T1 {
		goto bZ
	}
	T2 = m.G5
	if ax != T2 {
		goto f6
	}
bZ:
	T3 = m.G26
	A0 = base.B2i32(ax == T3)
f7:
	A1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < A1 {
		goto b0
	}
	A2 = A1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = A2
	if A2 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
b0:
	if A0 == 0 {
		goto bY
	}
	T5 = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(T5)+uint32(_consts[42])))
	T6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A4 = *(*int32)(unsafe.Add(a, uint32(T6)+72))
	if A4 == 0 {
		goto f8
	}
	T7 = m.T0[A4].(func(*base.Module, int32, int32) int32)(m, l0, A3)
	a = m.M
	dp = T7
f9:
	T9 = m.G5
	if dp != 0 {
		goto ga
	}
	v = f
	w = 652
	x = T9
	y = 0
	z = j
	A = h
	goto a
K:
	dn = iU
	bC = 0
gb:
	if gl != 0 {
		goto gc
	}
	Tu = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Tv = m.G11
	Aq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if Tu != Tv {
		goto gd
	}
	if Aq <= dn {
		goto L
	}
	Tw = *(*int32)(unsafe.Add(a, uint32(E)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(Tw+dn<<2)))
	Ar = *(*int32)(unsafe.Add(a, uint32(lX)))
	if Ar < 1073741824 {
		At = Ar
		lZ = lX
		goto b1
	}
	l4 = lX
b2:
	Ay = dn + 1
	aw = l4
ge:
	if bC == 0 {
		goto at
	}
	Az = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < Az {
		goto at
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = AA
	if AA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
at:
	AB = m.Env.PySequence_Contains(m, l3, aw)
	a = m.M
	TB = m.G5
	if 0 <= AB {
		goto gf
	}
	l7 = TB
	l8 = 645
b3:
	i1 = g
	i2 = l7
	i3 = 0
	i4 = E
	i5 = l8
	i6 = aw
	goto J
b4:
	if 1073741823 < lW {
		iU = iR
		E = iS
		gl = iT
		goto K
	}
	Ap = lW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = Ap
	if Ap != 0 {
		iU = iR
		E = iS
		gl = iT
		goto K
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	iU = iR
	E = iS
	gl = iT
	goto K
gg:
	Tr = *(*int32)(unsafe.Add(a, uint32(iM)+4))
	Ao = *(*int32)(unsafe.Add(a, uint32(Tr)+112))
	Ts = m.G5
	if Ao != 0 {
		goto gh
	}
	Df = S
	Dg = Ts
	Dh = iM
	Di = An
	Dj = Am
	goto bT
M:
	Df = iN
	Dg = iO
	Dh = 0
	Di = iP
	Dj = iQ
	goto bT
b5:
	z1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < z1 {
		goto b6
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = z2
	if z2 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
b6:
	if z0 != 0 {
		goto gi
	}
	f = g
	j = 0
	goto h
b7:
	gi = 0
	g6 = i
	g7 = gi
	g8 = gi
	g9 = b
	ha = gi
	hb = d
	hc = zO
	hd = t
	he = zP
	hf = zQ
	hg = zR
	hh = zS
	hi = zT
	hj = gi
	hk = zU
	hl = gi
	hm = zV
	hn = zW
	ho = zX
	hp = zY
	hq = zZ
	hr = e
	hs = c
	goto D
x:
	SA = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[43])))
	SB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	zt = *(*int32)(unsafe.Add(a, uint32(SB)+72))
	if zt == 0 {
		goto gj
	}
	SC = m.T0[zt].(func(*base.Module, int32, int32) int32)(m, g, zs)
	a = m.M
	h = SC
gk:
	SE = m.G5
	if h != 0 {
		goto gl
	}
	lR = 0
	v = g
	w = 638
	x = SE
	y = lR
	z = lR
	A = lR
	goto a
gm:
	zq = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < zq {
		goto x
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = zr
	if zr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	goto x
b8:
	e5 = 0
	mF = e5
	mG = zm
	mH = g
	mI = e5
	mJ = zn
	mK = e5
	mL = e5
	mM = zo
	mN = zp
	mO = e5
	mP = e5
	goto ar
b9:
	y3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < y3 {
		goto ca
	}
	y4 = y3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = y4
	if y4 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ca:
	if y2 == 0 {
		goto x
	}
	Sk = m.G1
	Sl = *(*int32)(unsafe.Add(a, uint32(Sk)+uint32(_consts[44])))
	Sm = m.G5
	y5 = 635
	bA = Fn4654(m, Sl)
	a = m.M
	if bA == 0 {
		bG = y5
		bH = Sm
		bI = lM
		goto e
	}
	Sn = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(Sn)+uint32(_consts[45])))
	So = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y7 = *(*int32)(unsafe.Add(a, uint32(So)+72))
	if y7 == 0 {
		goto gn
	}
	Sp = m.T0[y7].(func(*base.Module, int32, int32) int32)(m, g, y6)
	a = m.M
	e4 = Sp
gp:
	Sr = m.G5
	if e4 != 0 {
		goto gq
	}
	bB = 0
	ms = bB
	mt = bB
	mu = bB
	mv = bA
	mw = bB
	mx = g
	my = Sr
	mz = bB
	mA = bB
	mB = 636
	mC = bB
	mD = bB
	mE = bB
	goto as
cb:
	lN = 0
	nj = d
	nk = yT
	nl = yU
	nm = yV
	nn = yW
	no = yX
	np = lN
	nq = yY
	nr = lN
	ns = lN
	nt = yZ
	nu = y0
	nv = y1
	nw = e
	goto ah
N:
	Qq = m.G5
	xm = *(*int32)(unsafe.Add(a, uint32(Qq)))
	if 1073741823 < xm {
		goto gr
	}
	Qr = m.G5
	*(*int32)(unsafe.Add(a, uint32(Qr))) = xm + 1
gr:
	lz = m.G5
	if g != lz {
		goto gs
	}
	iH = 0
	af = lz
	T = lz
	ag = iH
	ah = iH
	ai = iH
	aj = iH
	goto d
au:
	g = F
	p = lx
	r = ly
	s = 0
	goto N
cc:
	xl = 0
	Fy = xk
	Fz = 587
	FA = xl
	FB = xl
	FC = ts
	goto bi
cd:
	xj = 0
	FU = xi
	FV = 591
	FW = xj
	FX = xj
	goto a8
ce:
	el = i
	em = b
	en = d
	eo = t
	ep = lw
	eq = lw
	er = w9
	es = xa
	et = xb
	eu = xc
	ev = xd
	ew = xe
	ex = xf
	ey = xg
	ez = xh
	eA = e
	eB = c
	goto s
cf:
	f9 = 0
	lw = w5
	w9 = f9
	xa = f9
	xb = w6
	xc = w7
	xd = w8
	xe = f9
	xf = f9
	xg = f9
	xh = B
	goto ce
cg:
	df = 0
	jb = i
	jc = w1
	jd = d
	je = w2
	jf = lv
	jg = lv
	jh = df
	ji = df
	jj = w3
	jk = w4
	jl = df
	jm = df
	jn = df
	jo = df
	jp = df
	jq = B
	jr = e
	js = c
	goto am
ch:
	lu = 0
	hL = i
	hM = d
	fp = wW
	hN = wX
	hO = lu
	hP = wY
	hQ = wZ
	hR = w0
	hS = lu
	hT = lu
	hU = B
	hV = e
	hW = c
	goto A
k:
	wV = 0
	wW = dc
	wX = dd
	wY = wV
	wZ = de
	w0 = wV
	goto ch
ci:
	e2 = 0
	zO = wS
	zP = e2
	zQ = lt
	zR = lt
	zS = e2
	zT = e2
	zU = wT
	zV = e2
	zW = e2
	zX = e2
	zY = wU
	zZ = B
	goto b7
cj:
	wR = 0
	wW = wP
	wX = wQ
	wY = wR
	wZ = wR
	w0 = ut
	goto ch
y:
	bv = 0
	wO = m.G5
	dY = i
	dZ = d
	d0 = bv
	d1 = f6
	d2 = wO
	d3 = wO
	d4 = bv
	d5 = bv
	d6 = bv
	d7 = f7
	d8 = f8
	d9 = bv
	ea = bv
	eb = bv
	ec = bv
	ed = bv
	ee = B
	ef = e
	eg = c
	goto o
ck:
	Gv = G
	Gw = d
	Gx = ls
	Gy = ls
	Gz = wN
	GA = 0
	GB = B
	GC = e
	GD = c
	goto a2
f:
	PS = m.G1
	PT = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[46])))
	PU = m.G5
	bX = Fn4654(m, PT)
	a = m.M
	if bX == 0 {
		wJ = PU
		goto cl
	}
	PV = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	PW = m.G32
	if PV == PW {
		goto gt
	}
	f3 = bX
	v5 = -2147483647
	v6 = b + 52
	lp = 0
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lp
	e0 = Fn4655(m, f3, v6, v5, 0)
	a = m.M
	Fn4616(m, lp)
	a = m.M
	v7 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < v7 {
		goto cm
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = v8
	if v8 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
cm:
	PX = m.G5
	if e0 == 0 {
		wJ = PX
		goto cl
	}
	PY = m.G1
	PZ = *(*int32)(unsafe.Add(a, uint32(PY)+uint32(_consts[47])))
	P0 = m.G5
	f4 = Fn4654(m, PZ)
	a = m.M
	if f4 != 0 {
		goto gv
	}
	R = 0
	cf = i
	cg = R
	ch = R
	ci = b
	cj = R
	ck = d
	cl = e0
	cm = t
	cn = R
	co = u
	cp = P0
	cq = R
	cr = R
	cs = R
	ct = 605
	cu = R
	cv = R
	cw = R
	cx = R
	cy = R
	cz = B
	cA = e
	cB = c
	goto n
O:
	PR = m.G5
	m.Env.X_Py_Dealloc(m, PR)
	a = m.M
	u = iD
	goto f
cn:
	vp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < vp {
		goto co
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = vq
	if vq != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
co:
	Pt = m.G1
	Pu = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[48])))
	G = Fn4654(m, Pu)
	a = m.M
	if vo != 0 {
		goto gw
	}
	Pv = m.G5
	if G != 0 {
		goto gx
	}
	dc = Pv
	dd = 602
	de = 0
	goto k
cp:
	cf = i
	cg = u9
	ch = va
	ci = b
	cj = vb
	ck = d
	cl = vc
	cm = t
	cn = vd
	co = li
	cp = li
	cq = ve
	cr = vf
	cs = vg
	ct = vh
	cu = vi
	cv = vj
	cw = vk
	cx = vl
	cy = vm
	cz = vn
	cA = e
	cB = c
	goto n
l:
	rB = m.G1
	LR = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[30])))
	kG = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[48])))
	LS = *(*int32)(unsafe.Add(a, uint32(kG)+12))
	fG = m.Env.X_PyDict_GetItem_KnownHash(m, LR, kG, LS)
	a = m.M
	if fG == 0 {
		goto gy
	}
	rC = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < rC {
		bm = fG
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = rC + 1
	bm = fG
cq:
	LW = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[49])))
	LX = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	rG = *(*int32)(unsafe.Add(a, uint32(LX)+72))
	if rG == 0 {
		goto gz
	}
	LY = m.T0[rG].(func(*base.Module, int32, int32) int32)(m, bm, rF)
	a = m.M
	c2 = LY
gA:
	if c2 != 0 {
		goto gB
	}
	gz = bm
	gA = q
	gB = o
	gC = 0
	gD = 548
	goto v
cr:
	m.Env.X_Py_Dealloc(m, ry)
	a = m.M
	q = rz
	o = rA
	goto l
gC:
	LE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(LE)+uint32(_consts[48])))
	LF = *(*int32)(unsafe.Add(a, uint32(kF)+12))
	fF = m.Env.X_PyDict_GetItem_KnownHash(m, pR, kF, LF)
	a = m.M
	if fF == 0 {
		goto gD
	}
	ri = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < ri {
		bl = fF
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = ri + 1
	bl = fF
cs:
	LL = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(LL)+uint32(_consts[49])))
	LM = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	rm = *(*int32)(unsafe.Add(a, uint32(LM)+72))
	if rm == 0 {
		goto gE
	}
	LN = m.T0[rm].(func(*base.Module, int32, int32) int32)(m, bl, rl)
	a = m.M
	c1 = LN
gF:
	LP = m.G5
	if c1 != 0 {
		goto gG
	}
	K = 0
	u9 = K
	va = K
	vb = K
	vc = bl
	vd = K
	li = LP
	ve = K
	vf = K
	vg = K
	vh = 545
	vi = K
	vj = K
	vk = K
	vl = K
	vm = K
	vn = K
	goto cp
av:
	qS = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[30])))
	kD = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[34])))
	K4 = *(*int32)(unsafe.Add(a, uint32(kD)+12))
	fE = m.Env.X_PyDict_GetItem_KnownHash(m, K3, kD, K4)
	a = m.M
	if fE == 0 {
		goto gH
	}
	qT = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < qT {
		bj = fE
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = qT + 1
	bj = fE
ct:
	La = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(La)+uint32(_consts[35])))
	Lb = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	qX = *(*int32)(unsafe.Add(a, uint32(Lb)+72))
	if qX == 0 {
		goto gI
	}
	Lc = m.T0[qX].(func(*base.Module, int32, int32) int32)(m, bj, qW)
	a = m.M
	bk = Lc
gJ:
	Le = m.G5
	if bk != 0 {
		goto gK
	}
	fj = bj
	fk = l
	fl = Le
	fm = 0
	fn = 540
	goto p
gL:
	qA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < qA {
		goto cu
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = qB
	if qB != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cu:
	kz = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Ky = m.G33
	if kz != Ky {
		goto gM
	}
	qC = *(*int32)(unsafe.Add(a, uint32(I)))
	if qC <= 1073741823 {
		goto gN
	}
	X = I
aw:
	KM = m.G1
	im = m.Env.PyObject_Repr(m, l0)
	a = m.M
	KN = *(*int32)(unsafe.Add(a, uint32(KM)+uint32(_consts[50])))
	KO = m.G5
	if im == 0 {
		FK = KO
		goto bd
	}
	KP = *(*int32)(unsafe.Add(a, uint32(im)+4))
	KQ = m.G33
	if KP == KQ {
		bN = im
		goto gO
	}
	KR = m.G5
	qF = Fn4979(m, im, KN)
	a = m.M
	if qF == 0 {
		FK = KR
		goto bd
	}
	bN = qF
gO:
	kB = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = KS
	KT = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KT
	KU = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = KU
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bN
	qG = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	qH = *(*int32)(unsafe.Add(a, uint32(X)+16))
	KV = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	KW = *(*int32)(unsafe.Add(a, uint32(X)+8))
	KX = m.G5
	qI = 25
	qJ = 31
	qK = 2
	qL = 7
	fC = Fn4980(m, b+48, 5, KW+KV+91, qG<<(uint(qI)%32)>>(uint(qJ)%32)+int32(uint32(qG)>>(uint(qK)%32))&qL|(qH<<(uint(qI)%32)>>(uint(qJ)%32)+int32(uint32(qH)>>(uint(qK)%32))&qL))
	a = m.M
	if fC == 0 {
		na = X
		nb = bN
		nc = KX
		nd = qz
		ne = kt
		goto aj
	}
	qM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < qM {
		goto cv
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = qN
	if qN != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
cv:
	qO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < qO {
		goto cw
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = qP
	if qP != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
cw:
	fD = 0
	KY = m.G12
	KZ = *(*int32)(unsafe.Add(a, uint32(KY)))
	Fn4693(m, KZ, fC, fD, fD)
	a = m.M
	qQ = *(*int32)(unsafe.Add(a, uint32(fC)))
	K0 = m.G5
	kC = 536
	if 1073741823 < qQ {
		L = l
		N = K0
		O = kC
		P = fD
		goto b
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = qR
	K1 = m.G5
	if qR != 0 {
		L = l
		N = K1
		O = kC
		P = fD
		goto b
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
	K2 = m.G5
	L = l
	N = K2
	O = kC
	P = fD
	goto b
fP:
	pP = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < pP {
		goto cx
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = pQ
	if pQ != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
cx:
	JQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[30])))
	if pN == 0 {
		goto gC
	}
	JR = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[54])))
	JS = *(*int32)(unsafe.Add(a, uint32(kq)+12))
	fB = m.Env.X_PyDict_GetItem_KnownHash(m, pR, kq, JS)
	a = m.M
	if fB == 0 {
		goto gP
	}
	pS = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < pS {
		bh = fB
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = pS + 1
	bh = fB
cy:
	JY = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	JZ = m.G32
	if JY == JZ {
		goto gQ
	}
	eG = bh
	pZ = -2147483648
	p0 = b + 52
	cY = 0
gR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cY
	J0 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(J0)+uint32(_consts[55])))
	if cZ == 0 {
		p9 = eG
		qa = cY
		goto gS
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < p1 {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = p1 + 1
gT:
	l = m.Env.PyObject_Vectorcall(m, eG, p0, pZ, cZ)
	a = m.M
	if cY == 0 {
		goto ax
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < p2 {
		goto ax
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = p3
	if p3 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
ax:
	p4 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < p4 {
		goto cz
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = p5
	if p5 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
cz:
	p6 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < p6 {
		goto cA
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = p7
	if p7 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
cA:
	if l != 0 {
		goto gU
	}
	p8 = 0
	p9 = p8
	qa = p8
gS:
	ij = 0
	qb = m.G5
	yT = p9
	yU = qb
	yV = qb
	yW = qa
	yX = ij
	yY = 532
	yZ = ij
	y0 = ij
	y1 = ij
	goto cb
gP:
	pT = m.Env.PyErr_Occurred(m)
	a = m.M
	if pT == 0 {
		goto gV
	}
	JT = m.G20
	JU = *(*int32)(unsafe.Add(a, uint32(JT)))
	JV = m.G5
	JW = m.Env.PyErr_GivenExceptionMatches(m, pT, JU)
	a = m.M
	if JW == 0 {
		FS = JV
		goto ba
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gV:
	JX = m.G5
	pU = Fn4666(m, kq)
	a = m.M
	if pU == 0 {
		FS = JX
		goto ba
	}
	bh = pU
	goto cy
gQ:
	kr = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	ks = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	pV = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < pV {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(ks))) = pV + 1
gW:
	pW = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < pW {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(kr))) = pW + 1
gX:
	pX = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < pX {
		goto cB
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = pY
	if pY != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cB:
	eG = kr
	pZ = 1
	p0 = b + 48
	cY = ks
	goto gR
gU:
	J1 = m.G5
	qc = *(*int32)(unsafe.Add(a, uint32(J1)))
	if 1073741823 < qc {
		goto cC
	}
	J2 = m.G5
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(J2))) = qd
	if qd != 0 {
		goto cC
	}
	J3 = m.G5
	m.Env.X_Py_Dealloc(m, J3)
	a = m.M
cC:
	J4 = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(J4)+uint32(_consts[56])))
	if J5 == 0 {
		goto av
	}
	J6 = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[57])))
	J7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qf = *(*int32)(unsafe.Add(a, uint32(J7)+72))
	if qf == 0 {
		goto gY
	}
	J8 = m.T0[qf].(func(*base.Module, int32, int32) int32)(m, l, qe)
	a = m.M
	bL = J8
gZ:
	Ka = m.G5
	if bL == 0 {
		FL = Ka
		goto bc
	}
	Kb = m.G1
	Kc = *(*int32)(unsafe.Add(a, uint32(Kb)+uint32(_consts[58])))
	qg = 536
	Kd = m.G5
	eH = Fn4654(m, Kc)
	a = m.M
	if eH != 0 {
		goto g0
	}
	ku = bL
	kv = l
	kw = Kd
	kx = qg
	ky = 0
	goto bG
gY:
	J9 = m.Env.PyObject_GetAttr(m, l, qe)
	a = m.M
	bL = J9
	goto gZ
g0:
	qh = 0
	qi = Fn4941(m, bL, eH)
	a = m.M
	Ke = m.G5
	if qi < qh {
		na = bL
		nb = eH
		nc = Ke
		nd = qg
		ne = qh
		goto aj
	}
	qj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < qj {
		goto cD
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = qk
	if qk != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cD:
	ql = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < ql {
		goto cE
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = qm
	if qm != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
cE:
	if qi != 0 {
		goto av
	}
	Kf = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(Kf)+uint32(_consts[57])))
	Kg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qo = *(*int32)(unsafe.Add(a, uint32(Kg)+72))
	if qo == 0 {
		goto g1
	}
	Kh = m.T0[qo].(func(*base.Module, int32, int32) int32)(m, l, qn)
	a = m.M
	bM = Kh
g2:
	Kj = m.G5
	if bM == 0 {
		FL = Kj
		goto bc
	}
	Kk = m.G1
	Kl = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[59])))
	Km = m.G5
	eI = Fn4654(m, Kl)
	a = m.M
	if eI != 0 {
		goto g3
	}
	gz = bM
	gA = l
	gB = Km
	gC = 0
	gD = 536
	goto v
g1:
	Ki = m.Env.PyObject_GetAttr(m, l, qn)
	a = m.M
	bM = Ki
	goto g2
g3:
	qp = 0
	qq = Fn4941(m, bM, eI)
	a = m.M
	Kn = m.G5
	if !(qp <= qq) {
		na = eI
		nb = bM
		nc = Kn
		nd = 536
		ne = qp
		goto aj
	}
	qr = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < qr {
		goto cF
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = qs
	if qs != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cF:
	qt = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < qt {
		goto cG
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = qu
	if qu != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
cG:
	if qq != 0 {
		goto av
	}
	Ko = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(Ko)+uint32(_consts[60])))
	Kp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qw = *(*int32)(unsafe.Add(a, uint32(Kp)+72))
	if qw == 0 {
		goto g4
	}
	Kq = m.T0[qw].(func(*base.Module, int32, int32) int32)(m, l, qv)
	a = m.M
	bi = Kq
g5:
	Ks = m.G5
	if bi != 0 {
		goto g6
	}
	L = l
	N = Ks
	O = 537
	P = 0
	goto b
g4:
	Kr = m.Env.PyObject_GetAttr(m, l, qv)
	a = m.M
	bi = Kr
	goto g5
g6:
	Kt = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(Kt)+uint32(_consts[61])))
	Ku = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	qy = *(*int32)(unsafe.Add(a, uint32(Ku)+72))
	if qy == 0 {
		goto g7
	}
	Kv = m.T0[qy].(func(*base.Module, int32, int32) int32)(m, bi, qx)
	a = m.M
	I = Kv
g8:
	qz = 537
	kt = 0
	Kx = m.G5
	if I != 0 {
		goto gL
	}
	ku = bi
	kv = l
	kw = Kx
	kx = qz
	ky = kt
	goto bG
g7:
	Kw = m.Env.PyObject_GetAttr(m, bi, qx)
	a = m.M
	I = Kw
	goto g8
cH:
	if 1073741823 < kA {
		X = il
		goto aw
	}
	qE = kA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = qE
	if qE != 0 {
		X = il
		goto aw
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	X = il
	goto aw
gM:
	Kz = m.G27
	if kz != Kz {
		goto g9
	}
	KA = m.G27
	KB = *(*int32)(unsafe.Add(a, uint32(KA)+44))
	KC = m.T0[KB].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	ik = KC
cI:
	KK = m.G5
	if ik != 0 {
		goto ha
	}
	gz = I
	gA = l
	gB = KK
	gC = 0
	gD = 537
	goto v
gN:
	qD = qC + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = qD
	il = I
	kA = qD
	goto cH
g9:
	KD = m.G25
	if kz == KD {
		KE = m.G25
		KF = *(*int32)(unsafe.Add(a, uint32(KE)+44))
		KG = m.T0[KF].(func(*base.Module, int32) int32)(m, I)
		a = m.M
		ik = KG
		goto cI
	}
	KH = m.G1
	KI = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[50])))
	KJ = m.Env.PyObject_Format(m, I, KI)
	a = m.M
	ik = KJ
	goto cI
ha:
	KL = *(*int32)(unsafe.Add(a, uint32(I)))
	il = ik
	kA = KL
	goto cH
gH:
	qU = m.Env.PyErr_Occurred(m)
	a = m.M
	if qU == 0 {
		goto hb
	}
	K5 = m.G20
	K6 = *(*int32)(unsafe.Add(a, uint32(K5)))
	K7 = m.G5
	K8 = m.Env.PyErr_GivenExceptionMatches(m, qU, K6)
	a = m.M
	if K8 == 0 {
		FJ = K7
		goto be
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hb:
	K9 = m.G5
	qV = Fn4666(m, kD)
	a = m.M
	if qV == 0 {
		FJ = K9
		goto be
	}
	bj = qV
	goto ct
gI:
	Ld = m.Env.PyObject_GetAttr(m, bj, qW)
	a = m.M
	bk = Ld
	goto gJ
gK:
	qY = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < qY {
		goto cJ
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = qZ
	if qZ != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cJ:
	Lf = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[36])))
	Lg = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	q1 = *(*int32)(unsafe.Add(a, uint32(Lg)+72))
	if q1 == 0 {
		goto hc
	}
	Lh = m.T0[q1].(func(*base.Module, int32, int32) int32)(m, bk, q0)
	a = m.M
	eJ = Lh
hd:
	Lj = m.G5
	if eJ != 0 {
		goto he
	}
	gz = bk
	gA = l
	gB = Lj
	gC = 0
	gD = 540
	goto v
hc:
	Li = m.Env.PyObject_GetAttr(m, bk, q0)
	a = m.M
	eJ = Li
	goto hd
he:
	q2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < q2 {
		goto cK
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = q3
	if q3 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cK:
	q4 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < q4 {
		goto cL
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = q5
	if q5 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
cL:
	if l2 == eJ {
		goto hf
	}
	Lk = m.G1
	Ll = *(*int32)(unsafe.Add(a, uint32(Lk)+uint32(_consts[56])))
	if Ll == 0 {
		goto cM
	}
	if cV != 1 {
		goto cM
	}
	Lm = m.G1
	Ln = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[62])))
	kE = 0
	Lo = m.G12
	Lp = *(*int32)(unsafe.Add(a, uint32(Lo)))
	Fn4693(m, Lp, Ln, kE, kE)
	a = m.M
	Lq = m.G5
	L = l
	N = Lq
	O = 541
	P = kE
	goto b
hf:
	Lv = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[59])))
	Lx = m.G5
	c0 = Fn4654(m, Lw)
	a = m.M
	if c0 != 0 {
		goto hg
	}
	L = l
	N = Lx
	O = 544
	P = 0
	goto b
cM:
	Lr = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[57])))
	Ls = *(*int32)(unsafe.Add(a, uint32(l)+4))
	q7 = *(*int32)(unsafe.Add(a, uint32(Ls)+76))
	if q7 == 0 {
		goto hh
	}
	Lt = m.T0[q7].(func(*base.Module, int32, int32, int32) int32)(m, l, q6, l2)
	a = m.M
	q8 = Lt
hi:
	q9 = 0
	ra = m.G5
	if q9 <= q8 {
		q = l
		o = ra
		goto l
	}
	L = l
	N = ra
	O = 542
	P = q9
	goto b
hh:
	Lu = m.Env.PyObject_SetAttr(m, l, q6, l2)
	a = m.M
	q8 = Lu
	goto hi
hg:
	Ly = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(Ly)+uint32(_consts[57])))
	Lz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(Lz)+76))
	if rc == 0 {
		goto hj
	}
	LA = m.T0[rc].(func(*base.Module, int32, int32, int32) int32)(m, l, rb, c0)
	a = m.M
	rd = LA
hk:
	re = 0
	LC = m.G5
	if re <= rd {
		goto hl
	}
	fj = c0
	fk = l
	fl = LC
	fm = re
	fn = 544
	goto p
hj:
	LB = m.Env.PyObject_SetAttr(m, l, rb, c0)
	a = m.M
	rd = LB
	goto hk
hl:
	rf = *(*int32)(unsafe.Add(a, uint32(c0)))
	LD = m.G5
	if 1073741823 < rf {
		q = l
		o = LD
		goto l
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = rg
	rh = m.G5
	if rg == 0 {
		ry = c0
		rz = l
		rA = rh
		goto cr
	}
	q = l
	o = rh
	goto l
gD:
	rj = m.Env.PyErr_Occurred(m)
	a = m.M
	if rj == 0 {
		goto hm
	}
	LG = m.G20
	LH = *(*int32)(unsafe.Add(a, uint32(LG)))
	LI = m.G5
	LJ = m.Env.PyErr_GivenExceptionMatches(m, rj, LH)
	a = m.M
	if LJ == 0 {
		FI = LI
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hm:
	LK = m.G5
	rk = Fn4666(m, kF)
	a = m.M
	if rk == 0 {
		FI = LK
		goto bf
	}
	bl = rk
	goto cs
gE:
	LO = m.Env.PyObject_GetAttr(m, bl, rl)
	a = m.M
	c1 = LO
	goto gF
gG:
	rn = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < rn {
		goto cN
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ro
	if ro != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cN:
	rp = m.Env.PyObject_IsInstance(m, e, c1)
	a = m.M
	LQ = m.G5
	if rp == -1 {
		rq = 0
		FE = c1
		m9 = LQ
		FF = rq
		FG = 545
		FH = rq
		goto bg
	}
	rr = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < rr {
		goto cO
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = rs
	if rs != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
cO:
	rt = m.G5
	if rp == 0 {
		q = rt
		o = rt
		goto l
	}
	ru = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ru {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ru + 1
hn:
	rv = m.G5
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	if 1073741823 < rw {
		q = rv
		o = e
		goto l
	}
	in = m.G5
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = rx
	if rx != 0 {
		q = in
		o = e
		goto l
	}
	ry = in
	rz = in
	rA = e
	goto cr
gy:
	rD = m.Env.PyErr_Occurred(m)
	a = m.M
	if rD == 0 {
		goto ho
	}
	LT = m.G20
	LU = *(*int32)(unsafe.Add(a, uint32(LT)))
	LV = m.Env.PyErr_GivenExceptionMatches(m, rD, LU)
	a = m.M
	if LV == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ho:
	rE = Fn4666(m, kG)
	a = m.M
	if rE == 0 {
		goto bh
	}
	bm = rE
	goto cq
gz:
	LZ = m.Env.PyObject_GetAttr(m, bm, rF)
	a = m.M
	c2 = LZ
	goto gA
gB:
	rH = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < rH {
		goto cP
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = rI
	if rI != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cP:
	kH = 0
	rJ = m.Env.PyObject_IsInstance(m, l2, c2)
	a = m.M
	if rJ == -1 {
		fj = c2
		fk = q
		fl = o
		fm = kH
		fn = 548
		goto p
	}
	rK = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < rK {
		goto cQ
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = rL
	if rL != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
cQ:
	if rJ == 0 {
		goto hp
	}
	L0 = m.G1
	L2 = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[56])))
	if L2 == 0 {
		goto cR
	}
	L5 = m.G5
	if o == L5 {
		goto hq
	}
	L8 = m.G1
	kI = 0
	rM = 551
	io = m.Env.PyObject_Repr(m, l0)
	a = m.M
	if io == kI {
		fg = o
		fh = rM
		fi = kI
		goto q
	}
	Ma = *(*int32)(unsafe.Add(a, uint32(L8)+uint32(_consts[50])))
	Mb = *(*int32)(unsafe.Add(a, uint32(io)+4))
	Mc = m.G33
	if Mb == Mc {
		eK = io
		goto hr
	}
	rN = Fn4979(m, io, Ma)
	a = m.M
	if rN == 0 {
		fg = o
		fh = rM
		fi = kI
		goto q
	}
	eK = rN
hr:
	Md = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(Md)+uint32(_consts[63])))
	fH = m.Env.PyUnicode_Concat(m, Me, eK)
	a = m.M
	if fH != 0 {
		goto hs
	}
	fj = eK
	fk = q
	fl = o
	fm = 0
	fn = 550
	goto p
ay:
	MS = m.G5
	if bO == MS {
		goto cS
	}
	sr = m.G1
	MT = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[30])))
	kQ = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[64])))
	MU = *(*int32)(unsafe.Add(a, uint32(kQ)+12))
	fO = m.Env.X_PyDict_GetItem_KnownHash(m, MT, kQ, MU)
	a = m.M
	if fO == 0 {
		goto ht
	}
	ss = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < ss {
		bn = fO
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = ss + 1
	bn = fO
cT:
	MY = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	MZ = m.G32
	if MY == MZ {
		goto hu
	}
	fP = bn
	sz = -2147483646
	eP = 0
	sA = b + 52
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eP
	sB = 0
	kT = Fn4655(m, fP, sA, sz, sB)
	a = m.M
	if eP == sB {
		goto az
	}
	sC = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < sC {
		goto az
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = sD
	if sD != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
az:
	sE = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < sE {
		goto cU
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = sF
	if sF != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
cU:
	if kT == 0 {
		goto ak
	}
	sG = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < sG {
		goto cV
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = sH
	if sH != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cV:
	M0 = m.G5
	if kT == M0 {
		goto cS
	}
	lx = kT
	ly = 0
	goto au
aA:
	bO = kP
	F = q
	goto ay
cW:
	kP = l2
	goto aA
hp:
	r1 = m.G1
	Mw = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[30])))
	kM = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[38])))
	Mx = *(*int32)(unsafe.Add(a, uint32(kM)+12))
	fL = m.Env.X_PyDict_GetItem_KnownHash(m, Mw, kM, Mx)
	a = m.M
	if fL == 0 {
		goto hw
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < r2 {
		c3 = fL
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = r2 + 1
	c3 = fL
cX:
	r5 = m.Env.PyObject_IsInstance(m, l2, c3)
	a = m.M
	if r5 != -1 {
		goto hx
	}
	fj = c3
	fk = q
	fl = o
	fm = kH
	fn = 559
	goto p
cR:
	rY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < rY {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = rY + 1
hy:
	rZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < rZ {
		goto cW
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = r0
	if r0 != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	kP = l2
	goto aA
hq:
	Mh = m.G5
	if q == Mh {
		goto cR
	}
	Mi = m.G1
	ip = m.Env.PyObject_Repr(m, l0)
	a = m.M
	Mj = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[50])))
	Mk = m.G5
	kK = 0
	rS = 555
	if ip == kK {
		fg = Mk
		fh = rS
		fi = kK
		goto q
	}
	Ml = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	Mm = m.G33
	if Ml == Mm {
		eL = ip
		goto hz
	}
	Mn = m.G5
	rT = Fn4979(m, ip, Mj)
	a = m.M
	if rT == 0 {
		fg = Mn
		fh = rS
		fi = kK
		goto q
	}
	eL = rT
hz:
	Mo = m.G1
	Mp = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[65])))
	Mq = m.G5
	fJ = m.Env.PyUnicode_Concat(m, Mp, eL)
	a = m.M
	if fJ != 0 {
		goto hA
	}
	gz = eL
	gA = q
	gB = Mq
	gC = 0
	gD = 554
	goto v
hs:
	rO = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < rO {
		goto cY
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = rP
	if rP != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
cY:
	fI = 0
	Mf = m.G12
	Mg = *(*int32)(unsafe.Add(a, uint32(Mf)))
	Fn4693(m, Mg, fH, fI, fI)
	a = m.M
	kJ = 549
	rQ = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < rQ {
		L = q
		N = o
		O = kJ
		P = fI
		goto b
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = rR
	if rR != 0 {
		L = q
		N = o
		O = kJ
		P = fI
		goto b
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
	L = q
	N = o
	O = kJ
	P = fI
	goto b
hA:
	rU = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < rU {
		goto cZ
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = rV
	if rV != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
cZ:
	fK = 0
	Mr = m.G12
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)))
	Fn4693(m, Ms, fJ, fK, fK)
	a = m.M
	rW = *(*int32)(unsafe.Add(a, uint32(fJ)))
	Mt = m.G5
	kL = 553
	if 1073741823 < rW {
		jv = Mt
		jw = kL
		jx = fK
		goto G
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = rX
	Mu = m.G5
	if rX != 0 {
		jv = Mu
		jw = kL
		jx = fK
		goto G
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
	Mv = m.G5
	gE = q
	gF = Mv
	gG = kL
	gH = 0
	gI = fK
	goto u
c0:
	sq = 0
	gE = q
	gF = o
	gG = 559
	gH = sq
	gI = sq
	goto u
hw:
	r3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if r3 == 0 {
		goto hB
	}
	My = m.G20
	Mz = *(*int32)(unsafe.Add(a, uint32(My)))
	MA = m.Env.PyErr_GivenExceptionMatches(m, r3, Mz)
	a = m.M
	if MA == 0 {
		goto c0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hB:
	r4 = Fn4666(m, kM)
	a = m.M
	if r4 == 0 {
		goto c0
	}
	c3 = r4
	goto cX
hx:
	r6 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < r6 {
		goto c1
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = r7
	if r7 != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
c1:
	if r5 == 0 {
		kP = o
		goto aA
	}
	MB = m.G1
	MC = *(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[56])))
	if MC == 0 {
		goto c2
	}
	MD = m.G5
	if q == MD {
		goto c2
	}
	ME = m.G1
	kN = 0
	r8 = 562
	iq = m.Env.PyObject_Repr(m, l0)
	a = m.M
	if iq == kN {
		fg = o
		fh = r8
		fi = kN
		goto q
	}
	MF = *(*int32)(unsafe.Add(a, uint32(ME)+uint32(_consts[50])))
	MG = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	MH = m.G33
	if MG == MH {
		eM = iq
		goto hC
	}
	r9 = Fn4979(m, iq, MF)
	a = m.M
	if r9 == 0 {
		fg = o
		fh = r8
		fi = kN
		goto q
	}
	eM = r9
hC:
	MI = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[66])))
	fM = m.Env.PyUnicode_Concat(m, MJ, eM)
	a = m.M
	if fM != 0 {
		goto hD
	}
	fj = eM
	fk = q
	fl = o
	fm = 0
	fn = 561
	goto p
c2:
	se = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < se {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = se + 1
hE:
	sf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < sf {
		goto c3
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = sg
	if sg != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c3:
	MM = m.G1
	MN = *(*int32)(unsafe.Add(a, uint32(MM)+uint32(_consts[38])))
	eN = Fn4654(m, MN)
	a = m.M
	if eN != 0 {
		goto hF
	}
	so = 565
	sp = 0
hG:
	eO = 0
	aZ = i
	a0 = d
	a1 = l2
	a2 = o
	a3 = so
	a4 = eO
	a5 = eO
	a6 = sp
	a7 = eO
	a8 = eO
	a9 = eO
	ba = eO
	bb = e
	bc = c
	goto c
hD:
	sa = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < sa {
		goto c4
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = sb
	if sb != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
c4:
	fN = 0
	MK = m.G12
	ML = *(*int32)(unsafe.Add(a, uint32(MK)))
	Fn4693(m, ML, fM, fN, fN)
	a = m.M
	kO = 560
	sc = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < sc {
		jv = o
		jw = kO
		jx = fN
		goto G
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = sd
	if sd != 0 {
		jv = o
		jw = kO
		jx = fN
		goto G
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
	gE = q
	gF = o
	gG = kO
	gH = 0
	gI = fN
	goto u
hF:
	sh = m.Env.PyObject_IsInstance(m, l2, eN)
	a = m.M
	if sh == -1 {
		Y = 0
		aF = i
		aG = d
		aH = Y
		aI = eN
		aJ = l2
		aK = o
		aL = Y
		aM = Y
		aN = Y
		aO = Y
		aP = 565
		aQ = Y
		aR = Y
		aS = Y
		aT = Y
		aU = Y
		aV = Y
		aW = e
		aX = c
		goto g
	}
	si = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < si {
		goto c5
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = sj
	if sj != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
c5:
	if sh == 0 {
		bO = o
		F = l2
		goto ay
	}
	MO = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(MO)+uint32(_consts[45])))
	MP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	sl = *(*int32)(unsafe.Add(a, uint32(MP)+76))
	if sl == 0 {
		goto hH
	}
	MQ = m.T0[sl].(func(*base.Module, int32, int32, int32) int32)(m, l2, sk, d)
	a = m.M
	sm = MQ
hI:
	sn = 0
	if sm < sn {
		goto hJ
	}
	bO = o
	F = l2
	goto ay
hH:
	MR = m.Env.PyObject_SetAttr(m, l2, sk, d)
	a = m.M
	sm = MR
	goto hI
hJ:
	so = 566
	sp = sn
	goto hG
cS:
	sI = m.G1
	M1 = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[30])))
	kU = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[67])))
	M2 = *(*int32)(unsafe.Add(a, uint32(kU)+12))
	fQ = m.Env.X_PyDict_GetItem_KnownHash(m, M1, kU, M2)
	a = m.M
	if fQ == 0 {
		goto hK
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < sJ {
		D = fQ
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = sJ + 1
	D = fQ
c6:
	sM = m.G1
	M8 = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[30])))
	kV = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[68])))
	M9 = *(*int32)(unsafe.Add(a, uint32(kV)+12))
	fR = m.Env.X_PyDict_GetItem_KnownHash(m, M8, kV, M9)
	a = m.M
	if fR == 0 {
		goto hL
	}
	sN = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < sN {
		bo = fR
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = sN + 1
	bo = fR
c7:
	sQ = m.G1
	Nf = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[30])))
	kW = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[69])))
	Ng = *(*int32)(unsafe.Add(a, uint32(kW)+12))
	fS = m.Env.X_PyDict_GetItem_KnownHash(m, Nf, kW, Ng)
	a = m.M
	if fS == 0 {
		goto hM
	}
	sR = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < sR {
		bP = fS
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = sR + 1
	bP = fS
c8:
	sU = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[30])))
	kX = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[70])))
	Nn = *(*int32)(unsafe.Add(a, uint32(kX)+12))
	fT = m.Env.X_PyDict_GetItem_KnownHash(m, Nm, kX, Nn)
	a = m.M
	if fT == 0 {
		goto hN
	}
	sV = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < sV {
		c4 = fT
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = sV + 1
	c4 = fT
c9:
	sY = m.G1
	Nt = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[30])))
	kY = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[71])))
	Nu = *(*int32)(unsafe.Add(a, uint32(kY)+12))
	fU = m.Env.X_PyDict_GetItem_KnownHash(m, Nt, kY, Nu)
	a = m.M
	if fU == 0 {
		goto hO
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < sZ {
		eQ = fU
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = sZ + 1
	eQ = fU
da:
	s2 = m.G1
	NA = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[30])))
	kZ = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[72])))
	NB = *(*int32)(unsafe.Add(a, uint32(kZ)+12))
	fV = m.Env.X_PyDict_GetItem_KnownHash(m, NA, kZ, NB)
	a = m.M
	if fV == 0 {
		goto hP
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < s3 {
		fW = fV
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = s3 + 1
	fW = fV
db:
	s6 = m.G1
	NH = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[30])))
	k0 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[73])))
	NI = *(*int32)(unsafe.Add(a, uint32(k0)+12))
	fX = m.Env.X_PyDict_GetItem_KnownHash(m, NH, k0, NI)
	a = m.M
	if fX == 0 {
		goto hQ
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < s7 {
		ir = fX
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = s7 + 1
	ir = fX
dc:
	NO = m.G5
	Z = m.Env.PyTuple_New(m, int32(6))
	a = m.M
	if Z != 0 {
		goto hR
	}
	bQ = 0
	nP = i
	nQ = b
	nR = d
	nS = D
	nT = t
	nU = bP
	nV = F
	nW = NO
	g5 = bo
	nX = bQ
	nY = bQ
	nZ = bQ
	n0 = 578
	n1 = ir
	n2 = bQ
	n3 = bQ
	n4 = bQ
	n5 = bQ
	n6 = bQ
	n7 = e
	n8 = c
	n9 = c4
	oa = eQ
	ob = fW
	goto af
ht:
	st = m.Env.PyErr_Occurred(m)
	a = m.M
	if st == 0 {
		goto hS
	}
	MV = m.G20
	MW = *(*int32)(unsafe.Add(a, uint32(MV)))
	MX = m.Env.PyErr_GivenExceptionMatches(m, st, MW)
	a = m.M
	if MX == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hS:
	su = Fn4666(m, kQ)
	a = m.M
	if su == 0 {
		goto ak
	}
	bn = su
	goto cT
hu:
	kR = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	kS = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	sv = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < sv {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(kS))) = sv + 1
hT:
	sw = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < sw {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(kR))) = sw + 1
hU:
	sx = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < sx {
		goto dd
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = sy
	if sy != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
dd:
	fP = kR
	sz = 3
	eP = kS
	sA = b + 48
	goto hv
hK:
	sK = m.Env.PyErr_Occurred(m)
	a = m.M
	if sK == 0 {
		goto hV
	}
	M3 = m.G20
	M4 = *(*int32)(unsafe.Add(a, uint32(M3)))
	M5 = m.G5
	M6 = m.Env.PyErr_GivenExceptionMatches(m, sK, M4)
	a = m.M
	if M6 == 0 {
		m8 = M5
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hV:
	M7 = m.G5
	sL = Fn4666(m, kU)
	a = m.M
	if sL == 0 {
		m8 = M7
		goto al
	}
	D = sL
	goto c6
hL:
	sO = m.Env.PyErr_Occurred(m)
	a = m.M
	if sO == 0 {
		goto hW
	}
	Na = m.G20
	Nb = *(*int32)(unsafe.Add(a, uint32(Na)))
	Nc = m.G5
	Nd = m.Env.PyErr_GivenExceptionMatches(m, sO, Nb)
	a = m.M
	if Nd == 0 {
		Fw = Nc
		goto bj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hW:
	Ne = m.G5
	sP = Fn4666(m, kV)
	a = m.M
	if sP == 0 {
		Fw = Ne
		goto bj
	}
	bo = sP
	goto c7
hM:
	sS = m.Env.PyErr_Occurred(m)
	a = m.M
	if sS == 0 {
		goto hX
	}
	Nh = m.G20
	Ni = *(*int32)(unsafe.Add(a, uint32(Nh)))
	Nj = m.G5
	Nk = m.Env.PyErr_GivenExceptionMatches(m, sS, Ni)
	a = m.M
	if Nk == 0 {
		D7 = Nj
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hX:
	Nl = m.G5
	sT = Fn4666(m, kW)
	a = m.M
	if sT == 0 {
		D7 = Nl
		goto bp
	}
	bP = sT
	goto c8
hN:
	sW = m.Env.PyErr_Occurred(m)
	a = m.M
	if sW == 0 {
		goto hY
	}
	No = m.G20
	Np = *(*int32)(unsafe.Add(a, uint32(No)))
	Nq = m.G5
	Nr = m.Env.PyErr_GivenExceptionMatches(m, sW, Np)
	a = m.M
	if Nr == 0 {
		D6 = Nq
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hY:
	Ns = m.G5
	sX = Fn4666(m, kX)
	a = m.M
	if sX == 0 {
		D6 = Ns
		goto bq
	}
	c4 = sX
	goto c9
hO:
	s0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s0 == 0 {
		goto hZ
	}
	Nv = m.G20
	Nw = *(*int32)(unsafe.Add(a, uint32(Nv)))
	Nx = m.G5
	Ny = m.Env.PyErr_GivenExceptionMatches(m, s0, Nw)
	a = m.M
	if Ny == 0 {
		D5 = Nx
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hZ:
	Nz = m.G5
	s1 = Fn4666(m, kY)
	a = m.M
	if s1 == 0 {
		D5 = Nz
		goto br
	}
	eQ = s1
	goto da
hP:
	s4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s4 == 0 {
		goto h0
	}
	NC = m.G20
	ND = *(*int32)(unsafe.Add(a, uint32(NC)))
	NE = m.G5
	NF = m.Env.PyErr_GivenExceptionMatches(m, s4, ND)
	a = m.M
	if NF == 0 {
		D4 = NE
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
h0:
	NG = m.G5
	s5 = Fn4666(m, kZ)
	a = m.M
	if s5 == 0 {
		D4 = NG
		goto bs
	}
	fW = s5
	goto db
hQ:
	s8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s8 == 0 {
		goto h1
	}
	NJ = m.G20
	NK = *(*int32)(unsafe.Add(a, uint32(NJ)))
	NL = m.G5
	NM = m.Env.PyErr_GivenExceptionMatches(m, s8, NK)
	a = m.M
	if NM == 0 {
		D3 = NL
		goto bt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
h1:
	NN = m.G5
	s9 = Fn4666(m, k0)
	a = m.M
	if s9 == 0 {
		D3 = NN
		goto bt
	}
	ir = s9
	goto dc
hR:
	*(*int32)(unsafe.Add(a, uint32(Z)+36)) = ir
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = fW
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = eQ
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = c4
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = bP
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bo
	NP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	NQ = m.G32
	if NP == NQ {
		goto h2
	}
	fY = D
	te = b + 52
	tf = -2147483646
	eR = 0
h3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eR
	tg = 0
	ao = Fn4655(m, fY, te, tf, tg)
	a = m.M
	if eR == tg {
		goto aB
	}
	th = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < th {
		goto aB
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = ti
	if ti != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
aB:
	tj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < tj {
		goto de
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = tk
	if tk != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
de:
	tl = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < tl {
		goto df
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = tm
	if tm != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
df:
	NR = m.G5
	if ao == 0 {
		m8 = NR
		goto al
	}
	NS = m.G26
	if ao == NS {
		goto dg
	}
	NT = m.G14
	if ao == NT {
		goto dg
	}
	NU = m.G5
	if ao != NU {
		goto h4
	}
dg:
	NV = m.G26
	tp = base.B2i32(ao == NV)
h5:
	tq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < tq {
		goto dh
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = tr
	if tr != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
dh:
	if tp == 0 {
		goto h6
	}
	NX = m.G1
	NY = *(*int32)(unsafe.Add(a, uint32(NX)+uint32(_consts[56])))
	k3 = 0
	NZ = m.G5
	if NY == k3 {
		lx = NZ
		ly = k3
		goto au
	}
	k4 = m.G5
	if F == k4 {
		g = k4
		p = k4
		r = k3
		s = 0
		goto N
	}
	N0 = m.G1
	is = m.Env.PyObject_Repr(m, d)
	a = m.M
	N1 = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[50])))
	N2 = m.G5
	ts = 0
	if is == ts {
		xk = N2
		goto cc
	}
	N3 = *(*int32)(unsafe.Add(a, uint32(is)+4))
	N4 = m.G33
	if N3 == N4 {
		eT = is
		goto h7
	}
	N5 = m.G5
	tt = Fn4979(m, is, N1)
	a = m.M
	if tt == 0 {
		xk = N5
		goto cc
	}
	eT = tt
h7:
	N6 = m.G1
	N7 = *(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[74])))
	N8 = m.G5
	fZ = m.Env.PyUnicode_Concat(m, N7, eT)
	a = m.M
	if fZ != 0 {
		goto h8
	}
	aa = 0
	aF = i
	aG = d
	aH = aa
	aI = eT
	aJ = F
	aK = N8
	aL = aa
	aM = aa
	aN = aa
	aO = aa
	aP = 587
	aQ = aa
	aR = aa
	aS = aa
	aT = aa
	aU = aa
	aV = aa
	aW = e
	aX = c
	goto g
h2:
	k1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	k2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ta = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < ta {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(k2))) = ta + 1
h9:
	tb = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < tb {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(k1))) = tb + 1
ia:
	tc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < tc {
		goto di
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = td
	if td != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
di:
	fY = k1
	te = b + 48
	tf = 3
	eR = k2
	goto h3
h4:
	tn = 0
	to = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	NW = m.G5
	if tn <= to {
		tp = to
		goto h5
	}
	eS = 0
	F3 = d
	F4 = ao
	F5 = F
	F6 = NW
	F7 = eS
	F8 = eS
	F9 = 575
	Ga = eS
	Gb = eS
	Gc = eS
	Gd = eS
	Ge = tn
	Gf = e
	goto a5
h6:
	ty = m.G5
	if F == ty {
		goto ib
	}
	lx = ty
	ly = 0
	goto au
h8:
	tu = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < tu {
		goto dj
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = tv
	if tv != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
dj:
	f0 = 0
	N9 = m.G12
	Oa = *(*int32)(unsafe.Add(a, uint32(N9)))
	Fn4693(m, Oa, fZ, f0, f0)
	a = m.M
	tw = *(*int32)(unsafe.Add(a, uint32(fZ)))
	Ob = m.G5
	k5 = 586
	if 1073741823 < tw {
		gw = Ob
		gx = k5
		gy = f0
		goto w
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = tx
	Oc = m.G5
	if tx != 0 {
		gw = Oc
		gx = k5
		gy = f0
		goto w
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
	Od = m.G5
	gw = Od
	gx = k5
	gy = f0
	goto w
ib:
	Oe = m.G1
	Of = *(*int32)(unsafe.Add(a, uint32(Oe)+uint32(_consts[34])))
	Og = m.G5
	bR = Fn4654(m, Of)
	a = m.M
	if bR == 0 {
		xi = Og
		goto cd
	}
	Oh = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[35])))
	Oi = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	tA = *(*int32)(unsafe.Add(a, uint32(Oi)+72))
	if tA == 0 {
		goto ic
	}
	Oj = m.T0[tA].(func(*base.Module, int32, int32) int32)(m, bR, tz)
	a = m.M
	bp = Oj
id:
	Ol = m.G5
	if bp != 0 {
		goto ie
	}
	tB = 0
	FE = bR
	m9 = Ol
	FF = tB
	FG = 591
	FH = tB
	goto bg
ic:
	Ok = m.Env.PyObject_GetAttr(m, bR, tz)
	a = m.M
	bp = Ok
	goto id
ie:
	tC = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < tC {
		goto dk
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = tD
	if tD != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
dk:
	Om = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(Om)+uint32(_consts[36])))
	On = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	tF = *(*int32)(unsafe.Add(a, uint32(On)+72))
	if tF == 0 {
		goto ig
	}
	Oo = m.T0[tF].(func(*base.Module, int32, int32) int32)(m, bp, tE)
	a = m.M
	eU = Oo
ih:
	Oq = m.G5
	if eU != 0 {
		goto ii
	}
	c5 = 0
	lw = Oq
	w9 = c5
	xa = c5
	xb = bp
	xc = 591
	xd = c5
	xe = c5
	xf = c5
	xg = c5
	xh = c5
	goto ce
ig:
	Op = m.Env.PyObject_GetAttr(m, bp, tE)
	a = m.M
	eU = Op
	goto ih
ii:
	tG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < tG {
		goto dl
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = tH
	if tH != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
dl:
	tI = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < tI {
		goto dm
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = tJ
	if tJ != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
dm:
	if l2 == eU {
		goto ij
	}
	tK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < tK {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = tK + 1
ik:
	B = l2
il:
	if cV != 1 {
		goto im
	}
	Ou = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(Ou)+uint32(_consts[48])))
	Ow = m.G5
	bS = Fn4654(m, Ov)
	a = m.M
	if bS != 0 {
		goto in
	}
	dc = Ow
	dd = 596
	de = 0
	goto k
ij:
	Or = m.G1
	Os = *(*int32)(unsafe.Add(a, uint32(Or)+uint32(_consts[59])))
	Ot = m.G5
	tL = Fn4654(m, Os)
	a = m.M
	if tL == 0 {
		xi = Ot
		goto cd
	}
	B = tL
	goto il
im:
	OI = m.G1
	OJ = *(*int32)(unsafe.Add(a, uint32(OI)+uint32(_consts[75])))
	OK = m.G5
	t6 = 597
	bT = Fn4654(m, OJ)
	a = m.M
	if bT != 0 {
		goto io
	}
	dc = OK
	dd = t6
	de = 0
	goto k
in:
	Ox = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(Ox)+uint32(_consts[76])))
	Oy = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	tN = *(*int32)(unsafe.Add(a, uint32(Oy)+72))
	if tN == 0 {
		goto ip
	}
	Oz = m.T0[tN].(func(*base.Module, int32, int32) int32)(m, bS, tM)
	a = m.M
	bq = Oz
iq:
	OB = m.G5
	if bq != 0 {
		goto ir
	}
	w5 = OB
	w6 = bS
	w7 = 596
	w8 = 0
	goto cf
ip:
	OA = m.Env.PyObject_GetAttr(m, bS, tM)
	a = m.M
	bq = OA
	goto iq
ir:
	tO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tO {
		goto dn
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = tP
	if tP != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
dn:
	OC = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	OD = m.G32
	if OC == OD {
		goto is
	}
	eV = bq
	tU = -2147483648
	it = 0
	tV = b + 52
it:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = it
	OE = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(OE)+uint32(_consts[77])))
	if c6 == 0 {
		t2 = eV
		t3 = it
		goto iu
	}
	tW = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < tW {
		goto iv
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = tW + 1
iv:
	iu = m.Env.PyObject_Vectorcall(m, eV, tV, tU, c6)
	a = m.M
	Fn4616(m, it)
	a = m.M
	tX = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < tX {
		goto do
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = tY
	if tY != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
do:
	tZ = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < tZ {
		goto dp
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = t0
	if t0 != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
dp:
	if iu != 0 {
		goto iw
	}
	t1 = 0
	t2 = t1
	t3 = t1
iu:
	OF = m.G5
	w1 = t2
	w2 = t3
	lv = OF
	w3 = 0
	w4 = 596
	goto cg
is:
	k6 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	k7 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	tQ = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < tQ {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(k7))) = tQ + 1
ix:
	tR = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < tR {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(k6))) = tR + 1
iy:
	tS = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < tS {
		goto dq
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = tT
	if tT != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
dq:
	eV = k6
	tU = 1
	it = k7
	tV = b + 48
	goto it
iw:
	OG = m.G5
	t4 = *(*int32)(unsafe.Add(a, uint32(OG)))
	if 1073741823 < t4 {
		u = iu
		goto f
	}
	OH = m.G5
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(OH))) = t5
	if t5 == 0 {
		iD = iu
		goto O
	}
	u = iu
	goto f
io:
	OL = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	OM = m.G32
	if OL == OM {
		goto iz
	}
	f1 = bT
	ub = b + 52
	uc = -2147483647
	la = 0
iA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = la
	ap = Fn4655(m, f1, ub, uc, 0)
	a = m.M
	Fn4616(m, la)
	a = m.M
	ud = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < ud {
		goto dr
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = ue
	if ue != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
dr:
	ON = m.G5
	iv = 0
	if ap == iv {
		dc = ON
		dd = t6
		de = iv
		goto k
	}
	OO = m.G26
	if ap == OO {
		goto ds
	}
	OP = m.G14
	if ap == OP {
		goto ds
	}
	OQ = m.G5
	if ap != OQ {
		goto iB
	}
ds:
	OR = m.G26
	uh = base.B2i32(ap == OR)
iC:
	ui = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ui {
		goto dt
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = uj
	if uj != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
dt:
	if uh != 0 {
		goto iD
	}
	OT = m.G1
	OU = *(*int32)(unsafe.Add(a, uint32(OT)+uint32(_consts[78])))
	OV = m.G5
	uk = 599
	bU = Fn4654(m, OU)
	a = m.M
	if bU == 0 {
		dc = OV
		dd = uk
		de = iv
		goto k
	}
	OW = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	OX = m.G32
	if OW == OX {
		goto iE
	}
	f2 = bU
	up = b + 52
	uq = -2147483647
	ld = 0
iF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ld
	aq = Fn4655(m, f2, up, uq, 0)
	a = m.M
	Fn4616(m, ld)
	a = m.M
	ur = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < ur {
		goto du
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = us
	if us != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
du:
	OY = m.G5
	ut = 0
	if aq == ut {
		wP = OY
		wQ = uk
		goto cj
	}
	OZ = m.G26
	if aq == OZ {
		goto dv
	}
	O0 = m.G14
	if aq == O0 {
		goto dv
	}
	O1 = m.G5
	if aq != O1 {
		goto iG
	}
dv:
	O2 = m.G26
	uw = base.B2i32(aq == O2)
iH:
	ux = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ux {
		goto dw
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = uy
	if uy != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
dw:
	if uw == 0 {
		goto iI
	}
iD:
	O4 = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(O4)+uint32(_consts[48])))
	O6 = m.G5
	bV = Fn4654(m, O5)
	a = m.M
	if bV != 0 {
		goto iJ
	}
	dc = O6
	dd = 600
	de = iv
	goto k
iz:
	k8 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	k9 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	t7 = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < t7 {
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(k9))) = t7 + 1
iK:
	t8 = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < t8 {
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(k8))) = t8 + 1
iL:
	t9 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < t9 {
		goto dx
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ua
	if ua != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
dx:
	f1 = k8
	ub = b + 48
	uc = 2
	la = k9
	goto iA
iB:
	uf = 0
	ug = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	OS = m.G5
	if uf <= ug {
		uh = ug
		goto iC
	}
	wS = ap
	lt = OS
	wT = 597
	wU = uf
	goto ci
iI:
	Pi = m.G1
	Pj = *(*int32)(unsafe.Add(a, uint32(Pi)+uint32(_consts[79])))
	Pk = m.G5
	bW = Fn4654(m, Pj)
	a = m.M
	if bW != 0 {
		goto iM
	}
	wP = Pk
	wQ = 601
	goto cj
iE:
	lb = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	lc = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	ul = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < ul {
		goto iN
	}
	*(*int32)(unsafe.Add(a, uint32(lc))) = ul + 1
iN:
	um = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < um {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(lb))) = um + 1
iO:
	un = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < un {
		goto dy
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = uo
	if uo != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
dy:
	f2 = lb
	up = b + 48
	uq = 2
	ld = lc
	goto iF
iG:
	uu = 0
	uv = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	O3 = m.G5
	if uu <= uv {
		uw = uv
		goto iH
	}
	wS = aq
	lt = O3
	wT = 599
	wU = uu
	goto ci
iJ:
	O7 = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(O7)+uint32(_consts[80])))
	O8 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	uA = *(*int32)(unsafe.Add(a, uint32(O8)+72))
	if uA == 0 {
		goto iP
	}
	O9 = m.T0[uA].(func(*base.Module, int32, int32) int32)(m, bV, uz)
	a = m.M
	br = O9
iQ:
	Pb = m.G5
	if br != 0 {
		goto iR
	}
	w5 = Pb
	w6 = bV
	w7 = 600
	w8 = 0
	goto cf
iP:
	Pa = m.Env.PyObject_GetAttr(m, bV, uz)
	a = m.M
	br = Pa
	goto iQ
iR:
	uB = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < uB {
		goto dz
	}
	uC = uB + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = uC
	if uC != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
dz:
	Pc = *(*int32)(unsafe.Add(a, uint32(br)+4))
	Pd = m.G32
	if Pc == Pd {
		goto iS
	}
	iw = 0
	uH = -2147483648
	eW = br
	uI = b + 52
iT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iw
	Pe = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(Pe)+uint32(_consts[81])))
	if c7 == 0 {
		uP = iw
		uQ = eW
		goto iU
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < uJ {
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = uJ + 1
iV:
	ix = m.Env.PyObject_Vectorcall(m, eW, uI, uH, c7)
	a = m.M
	Fn4616(m, iw)
	a = m.M
	uK = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < uK {
		goto dA
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = uL
	if uL != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
dA:
	uM = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < uM {
		goto dB
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = uN
	if uN != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
dB:
	if ix != 0 {
		goto iW
	}
	uO = 0
	uP = uO
	uQ = uO
iU:
	Pf = m.G5
	w1 = uP
	w2 = uQ
	lv = Pf
	w3 = 0
	w4 = 600
	goto cg
iS:
	le = *(*int32)(unsafe.Add(a, uint32(br)+8))
	lf = *(*int32)(unsafe.Add(a, uint32(br)+12))
	uD = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < uD {
		goto iX
	}
	*(*int32)(unsafe.Add(a, uint32(lf))) = uD + 1
iX:
	uE = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < uE {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(le))) = uE + 1
iY:
	uF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < uF {
		goto dC
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = uG
	if uG != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
dC:
	iw = lf
	uH = 1
	eW = le
	uI = b + 48
	goto iT
iW:
	Pg = m.G5
	uR = *(*int32)(unsafe.Add(a, uint32(Pg)))
	if 1073741823 < uR {
		u = ix
		goto f
	}
	Ph = m.G5
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(Ph))) = uS
	if uS == 0 {
		iD = ix
		goto O
	}
	u = ix
	goto f
iM:
	Pl = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	Pm = m.G32
	if Pl == Pm {
		goto iZ
	}
	uX = -2147483648
	iy = 0
	eX = bW
	uY = b + 52
i0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iy
	Pn = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(Pn)+uint32(_consts[77])))
	if c8 != 0 {
		goto i1
	}
	u5 = iy
	u6 = eX
i2:
	f6 = u5
	f7 = u6
	f8 = 601
	goto y
iZ:
	lg = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	lh = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	uT = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < uT {
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(lh))) = uT + 1
i3:
	uU = *(*int32)(unsafe.Add(a, uint32(lg)))
	if 1073741823 < uU {
		goto i4
	}
	*(*int32)(unsafe.Add(a, uint32(lg))) = uU + 1
i4:
	uV = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < uV {
		goto dD
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = uW
	if uW != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
dD:
	uX = 1
	iy = lh
	eX = lg
	uY = b + 48
	goto i0
i5:
	Po = m.G26
	if ar == Po {
		goto dE
	}
	Pp = m.G14
	if ar == Pp {
		goto dE
	}
	Pq = m.G5
	if ar != Pq {
		goto i6
	}
dE:
	Pr = m.G26
	vo = base.B2i32(ar == Pr)
	goto cn
i1:
	uZ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < uZ {
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = uZ + 1
i7:
	ar = m.Env.PyObject_Vectorcall(m, eX, uY, uX, c8)
	a = m.M
	Fn4616(m, iy)
	a = m.M
	u0 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < u0 {
		goto dF
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = u1
	if u1 != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
dF:
	u2 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < u2 {
		goto dG
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = u3
	if u3 != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
dG:
	if ar != 0 {
		goto i5
	}
	u4 = 0
	u5 = u4
	u6 = u4
	goto i2
i6:
	u7 = 0
	u8 = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	Ps = m.G5
	if u7 <= u8 {
		vo = u8
		goto cn
	}
	ab = 0
	u9 = ab
	va = ab
	vb = ab
	vc = ar
	vd = ab
	li = Ps
	ve = ab
	vf = ab
	vg = ab
	vh = 601
	vi = u7
	vj = ab
	vk = ab
	vl = ab
	vm = ab
	vn = B
	goto cp
gw:
	PG = m.G5
	if G != 0 {
		goto i8
	}
	dc = PG
	dd = 604
	de = 0
	goto k
gx:
	Pw = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(Pw)+uint32(_consts[82])))
	Px = *(*int32)(unsafe.Add(a, uint32(G)+4))
	vs = *(*int32)(unsafe.Add(a, uint32(Px)+72))
	if vs == 0 {
		goto i9
	}
	Py = m.T0[vs].(func(*base.Module, int32, int32) int32)(m, G, vr)
	a = m.M
	bs = Py
ja:
	PA = m.G5
	if bs != 0 {
		goto jb
	}
	ls = PA
	wN = 602
	goto ck
i9:
	Pz = m.Env.PyObject_GetAttr(m, G, vr)
	a = m.M
	bs = Pz
	goto ja
jb:
	vt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < vt {
		goto dH
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = vu
	if vu != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
dH:
	PB = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	PC = m.G32
	if PB == PC {
		goto jc
	}
	vz = -2147483648
	eY = bs
	vA = b + 52
	iz = 0
jd:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iz
	PD = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(PD)+uint32(_consts[81])))
	if c9 != 0 {
		goto je
	}
	f6 = eY
	f7 = iz
	f8 = 602
	goto y
jc:
	lj = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	lk = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	vv = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < vv {
		goto jf
	}
	*(*int32)(unsafe.Add(a, uint32(lk))) = vv + 1
jf:
	vw = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < vw {
		goto jg
	}
	*(*int32)(unsafe.Add(a, uint32(lj))) = vw + 1
jg:
	vx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < vx {
		goto dI
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = vy
	if vy != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
dI:
	vz = 1
	eY = lj
	vA = b + 48
	iz = lk
	goto jd
je:
	vB = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < vB {
		goto jh
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = vB + 1
jh:
	iA = m.Env.PyObject_Vectorcall(m, eY, vA, vz, c9)
	a = m.M
	Fn4616(m, iz)
	a = m.M
	vC = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < vC {
		goto dJ
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = vD
	if vD != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
dJ:
	vE = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < vE {
		goto dK
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = vF
	if vF != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
dK:
	if iA == 0 {
		vG = 0
		f6 = vG
		f7 = vG
		f8 = 602
		goto y
	}
	PE = m.G5
	vH = *(*int32)(unsafe.Add(a, uint32(PE)))
	if 1073741823 < vH {
		u = iA
		goto f
	}
	PF = m.G5
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(PF))) = vI
	if vI == 0 {
		iD = iA
		goto O
	}
	u = iA
	goto f
i8:
	PH = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[83])))
	PI = *(*int32)(unsafe.Add(a, uint32(G)+4))
	vK = *(*int32)(unsafe.Add(a, uint32(PI)+72))
	if vK == 0 {
		goto ji
	}
	PJ = m.T0[vK].(func(*base.Module, int32, int32) int32)(m, G, vJ)
	a = m.M
	bt = PJ
jj:
	PL = m.G5
	if bt != 0 {
		goto jk
	}
	ls = PL
	wN = 604
	goto ck
ji:
	PK = m.Env.PyObject_GetAttr(m, G, vJ)
	a = m.M
	bt = PK
	goto jj
jk:
	vL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < vL {
		goto dL
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = vM
	if vM != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
dL:
	PM = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	PN = m.G32
	if PM == PN {
		goto jl
	}
	vR = -2147483648
	iB = 0
	vS = b + 52
	eZ = bt
jm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iB
	PO = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(PO)+uint32(_consts[81])))
	if da != 0 {
		goto jn
	}
	f6 = iB
	f7 = eZ
	f8 = 604
	goto y
jl:
	ll = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	lm = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	vN = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < vN {
		goto jo
	}
	*(*int32)(unsafe.Add(a, uint32(lm))) = vN + 1
jo:
	vO = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < vO {
		goto jp
	}
	*(*int32)(unsafe.Add(a, uint32(ll))) = vO + 1
jp:
	vP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < vP {
		goto dM
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = vQ
	if vQ != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
dM:
	vR = 1
	iB = lm
	vS = b + 48
	eZ = ll
	goto jm
jn:
	vT = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < vT {
		goto jq
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = vT + 1
jq:
	iC = m.Env.PyObject_Vectorcall(m, eZ, vS, vR, da)
	a = m.M
	Fn4616(m, iB)
	a = m.M
	vU = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < vU {
		goto dN
	}
	vV = vU + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = vV
	if vV != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
dN:
	vW = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < vW {
		goto dO
	}
	vX = vW + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = vX
	if vX != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
dO:
	if iC == 0 {
		vY = 0
		f6 = vY
		f7 = vY
		f8 = 604
		goto y
	}
	PP = m.G5
	vZ = *(*int32)(unsafe.Add(a, uint32(PP)))
	if 1073741823 < vZ {
		u = iC
		goto f
	}
	PQ = m.G5
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(PQ))) = v0
	if v0 != 0 {
		u = iC
		goto f
	}
	iD = iC
	goto O
dP:
	f5 = 0
	aZ = i
	a0 = d
	a1 = u
	a2 = wK
	a3 = wL
	a4 = f5
	a5 = f5
	a6 = wM
	a7 = f5
	a8 = f5
	a9 = f5
	ba = B
	bb = e
	bc = c
	goto c
cl:
	wK = wJ
	wL = 605
	wM = 0
	goto dP
gt:
	ln = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	lo = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	v1 = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < v1 {
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(lo))) = v1 + 1
jr:
	v2 = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < v2 {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(ln))) = v2 + 1
js:
	v3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < v3 {
		goto dQ
	}
	v4 = v3 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = v4
	if v4 != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
dQ:
	f3 = ln
	v5 = 2
	v6 = b + 48
	lp = lo
	goto gu
gv:
	v9 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < v9 {
		goto dR
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = wa
	if wa != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
dR:
	wb = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < wb {
		goto dS
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = wc
	if wc != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
dS:
	P1 = m.G5
	if e0 != f4 {
		g = u
		p = P1
		r = 0
		s = B
		goto N
	}
	P2 = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(P2)+uint32(_consts[57])))
	P3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	we = *(*int32)(unsafe.Add(a, uint32(P3)+72))
	if we == 0 {
		goto jt
	}
	P4 = m.T0[we].(func(*base.Module, int32, int32) int32)(m, u, wd)
	a = m.M
	bY = P4
ju:
	P6 = m.G5
	wf = 0
	if bY != 0 {
		goto jv
	}
	wK = P6
	wL = 606
	wM = wf
	goto dP
jt:
	P5 = m.Env.PyObject_GetAttr(m, u, wd)
	a = m.M
	bY = P5
	goto ju
jv:
	P7 = m.G1
	P8 = *(*int32)(unsafe.Add(a, uint32(P7)+uint32(_consts[54])))
	P9 = m.G5
	bZ = Fn4654(m, P8)
	a = m.M
	if bZ == 0 {
		iE = 0
		aZ = i
		a0 = d
		a1 = u
		a2 = P9
		a3 = 607
		a4 = iE
		a5 = iE
		a6 = wf
		a7 = iE
		a8 = iE
		a9 = bY
		ba = B
		bb = e
		bc = c
		goto c
	}
	Qa = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	Qb = m.G32
	if Qa == Qb {
		goto jw
	}
	wk = b + 52
	iF = 0
	e1 = bZ
	wl = -2147483648
jx:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iF
	Qc = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(Qc)+uint32(_consts[55])))
	if db != 0 {
		goto jy
	}
	ws = iF
	wt = e1
jz:
	as = 0
	Qd = m.G5
	g6 = i
	g7 = as
	g8 = as
	g9 = b
	ha = as
	hb = d
	hc = ws
	hd = t
	he = as
	hf = u
	hg = Qd
	hh = as
	hi = as
	hj = wt
	hk = 607
	hl = as
	hm = as
	hn = as
	ho = as
	hp = bY
	hq = B
	hr = e
	hs = c
	goto D
jw:
	lq = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	wg = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < wg {
		goto jA
	}
	*(*int32)(unsafe.Add(a, uint32(lr))) = wg + 1
jA:
	wh = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < wh {
		goto jB
	}
	*(*int32)(unsafe.Add(a, uint32(lq))) = wh + 1
jB:
	wi = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < wi {
		goto dT
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = wj
	if wj != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dT:
	wk = b + 48
	iF = lr
	e1 = lq
	wl = 1
	goto jx
jC:
	wu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < wu {
		goto dU
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = wv
	if wv != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
dU:
	Qe = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(Qe)+uint32(_consts[57])))
	Qf = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	wx = *(*int32)(unsafe.Add(a, uint32(Qf)+76))
	if wx == 0 {
		goto jD
	}
	Qg = m.T0[wx].(func(*base.Module, int32, int32, int32) int32)(m, bu, ww, bY)
	a = m.M
	wy = Qg
jE:
	wz = 0
	Qi = m.G5
	if wz <= wy {
		goto jF
	}
	wG = Qi
	wH = 611
	wI = wz
jG:
	iG = 0
	aZ = i
	a0 = d
	a1 = bu
	a2 = wG
	a3 = wH
	a4 = iG
	a5 = iG
	a6 = wI
	a7 = iG
	a8 = iG
	a9 = bY
	ba = B
	bb = e
	bc = c
	goto c
jy:
	wm = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < wm {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = wm + 1
jH:
	bu = m.Env.PyObject_Vectorcall(m, e1, wk, wl, db)
	a = m.M
	Fn4616(m, iF)
	a = m.M
	wn = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < wn {
		goto dV
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = wo
	if wo != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
dV:
	wp = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < wp {
		goto dW
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = wq
	if wq != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
dW:
	if bu != 0 {
		goto jC
	}
	wr = 0
	ws = wr
	wt = wr
	goto jz
jD:
	Qh = m.Env.PyObject_SetAttr(m, bu, ww, bY)
	a = m.M
	wy = Qh
	goto jE
jF:
	Qj = m.G5
	if cV != 1 {
		wF = Qj
		goto jI
	}
	Qk = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(Qk)+uint32(_consts[84])))
	Ql = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	wB = *(*int32)(unsafe.Add(a, uint32(Ql)+76))
	if wB == 0 {
		goto jJ
	}
	Qm = m.G5
	Qn = m.T0[wB].(func(*base.Module, int32, int32, int32) int32)(m, bu, wA, Qm)
	a = m.M
	wC = Qn
jK:
	wD = 0
	wE = m.G5
	if wC < wD {
		goto jL
	}
	wF = wE
jI:
	g = bu
	p = wF
	r = bY
	s = B
	goto N
jL:
	wG = wE
	wH = 615
	wI = wD
	goto jG
jJ:
	Qo = m.G5
	Qp = m.Env.PyObject_SetAttr(m, bu, wA, Qo)
	a = m.M
	wC = Qp
	goto jK
gs:
	if cV != 1 {
		goto jM
	}
	Qs = m.G1
	Qt = *(*int32)(unsafe.Add(a, uint32(Qs)+uint32(_consts[56])))
	if Qt == 0 {
		goto m
	}
	Qu = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(Qu)+uint32(_consts[48])))
	Qw = m.G5
	b0 = Fn4654(m, Qv)
	a = m.M
	if b0 != 0 {
		goto jN
	}
	lA = 0
	DD = 622
	DE = Qw
	DF = lA
	DG = lA
	DH = lA
	goto bL
m:
	yh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < yh {
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = yh + 1
jO:
	yi = m.G1
	RL = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[30])))
	lE = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[48])))
	RM = *(*int32)(unsafe.Add(a, uint32(lE)+12))
	gd = m.Env.X_PyDict_GetItem_KnownHash(m, RL, lE, RM)
	a = m.M
	if gd == 0 {
		goto jP
	}
	yj = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < yj {
		by = gd
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = yj + 1
	by = gd
dX:
	RS = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(RS)+uint32(_consts[85])))
	RT = *(*int32)(unsafe.Add(a, uint32(by)+4))
	yn = *(*int32)(unsafe.Add(a, uint32(RT)+72))
	if yn == 0 {
		goto jQ
	}
	RU = m.T0[yn].(func(*base.Module, int32, int32) int32)(m, by, ym)
	a = m.M
	dj = RU
jR:
	RW = m.G5
	if dj != 0 {
		goto jS
	}
	Dt = by
	Du = RW
	Dv = 632
	goto bO
jM:
	Rh = m.G1
	Ri = *(*int32)(unsafe.Add(a, uint32(Rh)+uint32(_consts[48])))
	Rj = m.G5
	b2 = Fn4654(m, Ri)
	a = m.M
	if b2 != 0 {
		goto jT
	}
	dw = 627
	dx = Rj
	dy = 0
	goto j
jN:
	Qx = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(Qx)+uint32(_consts[76])))
	Qy = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	xo = *(*int32)(unsafe.Add(a, uint32(Qy)+72))
	if xo == 0 {
		goto jU
	}
	Qz = m.T0[xo].(func(*base.Module, int32, int32) int32)(m, b0, xn)
	a = m.M
	dg = Qz
jV:
	QB = m.G5
	if dg != 0 {
		goto jW
	}
	i7 = b0
	i8 = QB
	i9 = 622
	goto I
jU:
	QA = m.Env.PyObject_GetAttr(m, b0, xn)
	a = m.M
	dg = QA
	goto jV
jW:
	xp = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < xp {
		goto dY
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = xq
	if xq != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
dY:
	xr = m.Env.PyObject_IsInstance(m, g, dg)
	a = m.M
	QC = m.G5
	if xr == -1 {
		mQ = QC
		mR = dg
		mS = 622
		mT = 0
		goto aq
	}
	xs = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < xs {
		goto dZ
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = xt
	if xt != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
dZ:
	if xr != 0 {
		goto m
	}
	QD = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(QD)+uint32(_consts[60])))
	QE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	xv = *(*int32)(unsafe.Add(a, uint32(QE)+72))
	if xv == 0 {
		goto jX
	}
	QF = m.T0[xv].(func(*base.Module, int32, int32) int32)(m, g, xu)
	a = m.M
	bw = QF
jY:
	QH = m.G5
	if bw != 0 {
		goto jZ
	}
	dw = 623
	dx = QH
	dy = 0
	goto j
jX:
	QG = m.Env.PyObject_GetAttr(m, g, xu)
	a = m.M
	bw = QG
	goto jY
jZ:
	QI = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(QI)+uint32(_consts[61])))
	QJ = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	xx = *(*int32)(unsafe.Add(a, uint32(QJ)+72))
	if xx == 0 {
		goto j0
	}
	QK = m.T0[xx].(func(*base.Module, int32, int32) int32)(m, bw, xw)
	a = m.M
	J = QK
j1:
	QM = m.G5
	xy = 0
	if J != 0 {
		goto j2
	}
	mQ = QM
	mR = bw
	mS = 623
	mT = xy
	goto aq
j0:
	QL = m.Env.PyObject_GetAttr(m, bw, xw)
	a = m.M
	J = QL
	goto j1
j2:
	xz = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < xz {
		goto d0
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = xA
	if xA != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
d0:
	lB = *(*int32)(unsafe.Add(a, uint32(J)+4))
	QN = m.G33
	if lB != QN {
		goto j3
	}
	xB = *(*int32)(unsafe.Add(a, uint32(J)))
	if xB <= 1073741823 {
		goto j4
	}
	ac = J
aC:
	Q1 = m.G1
	iK = m.Env.PyObject_Repr(m, l0)
	a = m.M
	Q2 = *(*int32)(unsafe.Add(a, uint32(Q1)+uint32(_consts[50])))
	Q3 = m.G5
	if iK == 0 {
		DI = Q3
		goto bK
	}
	Q4 = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	Q5 = m.G33
	if Q4 == Q5 {
		b1 = iK
		goto j5
	}
	Q6 = m.G5
	xE = Fn4979(m, iK, Q2)
	a = m.M
	if xE == 0 {
		DI = Q6
		goto bK
	}
	b1 = xE
j5:
	xF = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q7
	Q8 = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	xG = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b1
	xH = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	Q9 = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	Ra = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	Rb = m.G5
	xI = 25
	xJ = 31
	xK = 2
	xL = 7
	ga = Fn4980(m, b+48, 4, Ra+Q9+29, xH<<(uint(xI)%32)>>(uint(xJ)%32)+int32(uint32(xH)>>(uint(xK)%32))&xL|(xG<<(uint(xI)%32)>>(uint(xJ)%32)+int32(uint32(xG)>>(uint(xK)%32))&xL))
	a = m.M
	if ga != 0 {
		goto j6
	}
	dh = 0
	dF = i
	dG = b1
	dH = d
	dI = dh
	dJ = dh
	dK = g
	dL = p
	dM = Rb
	dN = dh
	dO = ac
	dP = 623
	dQ = dh
	dR = dh
	dS = dh
	dT = dh
	dU = r
	dV = s
	dW = e
	dX = c
	goto t
d1:
	if 1073741823 < lC {
		ac = iJ
		goto aC
	}
	xD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = xD
	if xD != 0 {
		ac = iJ
		goto aC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	ac = iJ
	goto aC
j3:
	QO = m.G27
	if lB != QO {
		goto j7
	}
	QP = m.G27
	QQ = *(*int32)(unsafe.Add(a, uint32(QP)+44))
	QR = m.T0[QQ].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	iI = QR
d2:
	QZ = m.G5
	if iI != 0 {
		goto j8
	}
	i7 = J
	i8 = QZ
	i9 = 623
	goto I
j4:
	xC = xB + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = xC
	lC = xC
	iJ = J
	goto d1
j7:
	QS = m.G25
	if lB == QS {
		QT = m.G25
		QU = *(*int32)(unsafe.Add(a, uint32(QT)+44))
		QV = m.T0[QU].(func(*base.Module, int32) int32)(m, J)
		a = m.M
		iI = QV
		goto d2
	}
	QW = m.G1
	QX = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[50])))
	QY = m.Env.PyObject_Format(m, J, QX)
	a = m.M
	iI = QY
	goto d2
j8:
	Q0 = *(*int32)(unsafe.Add(a, uint32(J)))
	lC = Q0
	iJ = iI
	goto d1
j6:
	xM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < xM {
		goto d3
	}
	xN = xM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = xN
	if xN != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
d3:
	xO = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < xO {
		goto d4
	}
	xP = xO + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = xP
	if xP != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
d4:
	gb = 0
	Rc = m.G12
	Rd = *(*int32)(unsafe.Add(a, uint32(Rc)))
	Fn4693(m, Rd, ga, gb, gb)
	a = m.M
	xQ = *(*int32)(unsafe.Add(a, uint32(ga)))
	Re = m.G5
	lD = 622
	if 1073741823 < xQ {
		dw = lD
		dx = Re
		dy = gb
		goto j
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = xR
	Rf = m.G5
	if xR != 0 {
		dw = lD
		dx = Rf
		dy = gb
		goto j
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
	Rg = m.G5
	dw = lD
	dx = Rg
	dy = gb
	goto j
jT:
	Rk = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(Rk)+uint32(_consts[88])))
	Rl = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	xT = *(*int32)(unsafe.Add(a, uint32(Rl)+72))
	if xT == 0 {
		goto j9
	}
	Rm = m.T0[xT].(func(*base.Module, int32, int32) int32)(m, b2, xS)
	a = m.M
	di = Rm
ka:
	Ro = m.G5
	if di != 0 {
		goto kb
	}
	Dy = b2
	Dz = Ro
	DA = 627
	DB = 0
	goto bM
j9:
	Rn = m.Env.PyObject_GetAttr(m, b2, xS)
	a = m.M
	di = Rn
	goto ka
kb:
	xU = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < xU {
		goto d5
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = xV
	if xV != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
d5:
	xW = m.Env.PyObject_IsInstance(m, g, di)
	a = m.M
	Rp = m.G5
	if xW == -1 {
		i7 = di
		i8 = Rp
		i9 = 627
		goto I
	}
	xX = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < xX {
		goto d6
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = xY
	if xY != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
d6:
	if xW == 0 {
		goto m
	}
	xZ = 0
	Rq = m.G1
	Rr = *(*int32)(unsafe.Add(a, uint32(Rq)+uint32(_consts[89])))
	x0 = m.G5
	gc = Fn4958(m, g, Rr, x0)
	a = m.M
	if gc == 0 {
		dw = 628
		dx = x0
		dy = xZ
		goto j
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < x1 {
		goto d7
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = x2
	if x2 != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
d7:
	Rs = m.G5
	if gc != Rs {
		goto m
	}
	Rt = m.G1
	Ru = *(*int32)(unsafe.Add(a, uint32(Rt)+uint32(_consts[48])))
	Rv = m.G5
	b3 = Fn4654(m, Ru)
	a = m.M
	if b3 == 0 {
		dw = 630
		dx = Rv
		dy = xZ
		goto j
	}
	Rw = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(Rw)+uint32(_consts[90])))
	Rx = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	x4 = *(*int32)(unsafe.Add(a, uint32(Rx)+72))
	if x4 == 0 {
		goto kc
	}
	Ry = m.T0[x4].(func(*base.Module, int32, int32) int32)(m, b3, x3)
	a = m.M
	bx = Ry
kd:
	RA = m.G5
	if bx != 0 {
		goto ke
	}
	i7 = b3
	i8 = RA
	i9 = 630
	goto I
kc:
	Rz = m.Env.PyObject_GetAttr(m, b3, x3)
	a = m.M
	bx = Rz
	goto kd
ke:
	x5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < x5 {
		goto d8
	}
	x6 = x5 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = x6
	if x6 != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
d8:
	RB = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[91])))
	RC = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	x8 = *(*int32)(unsafe.Add(a, uint32(RC)+72))
	if x8 == 0 {
		goto kf
	}
	RD = m.T0[x8].(func(*base.Module, int32, int32) int32)(m, bx, x7)
	a = m.M
	b4 = RD
kg:
	RF = m.G5
	if b4 != 0 {
		goto kh
	}
	Dy = bx
	Dz = RF
	DA = 630
	DB = 0
	goto bM
kf:
	RE = m.Env.PyObject_GetAttr(m, bx, x7)
	a = m.M
	b4 = RE
	goto kg
kh:
	x9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < x9 {
		goto d9
	}
	ya = x9 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ya
	if ya != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
d9:
	RG = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(RG)+uint32(_consts[89])))
	RH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	yc = *(*int32)(unsafe.Add(a, uint32(RH)+76))
	if yc == 0 {
		goto ki
	}
	RI = m.T0[yc].(func(*base.Module, int32, int32, int32) int32)(m, g, yb, b4)
	a = m.M
	yd = RI
kj:
	ye = 0
	RK = m.G5
	if ye <= yd {
		goto kk
	}
	DJ = b4
	DK = RK
	DL = 630
	DM = ye
	goto bJ
ki:
	RJ = m.Env.PyObject_SetAttr(m, g, yb, b4)
	a = m.M
	yd = RJ
	goto kj
kk:
	yf = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < yf {
		goto m
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = yg
	if yg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto m
jP:
	yk = m.Env.PyErr_Occurred(m)
	a = m.M
	if yk == 0 {
		goto kl
	}
	RN = m.G20
	RO = *(*int32)(unsafe.Add(a, uint32(RN)))
	RP = m.G5
	RQ = m.Env.PyErr_GivenExceptionMatches(m, yk, RO)
	a = m.M
	if RQ == 0 {
		Dw = RP
		goto bN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kl:
	RR = m.G5
	yl = Fn4666(m, lE)
	a = m.M
	if yl == 0 {
		Dw = RR
		goto bN
	}
	by = yl
	goto dX
jQ:
	RV = m.Env.PyObject_GetAttr(m, by, ym)
	a = m.M
	dj = RV
	goto jR
jS:
	yo = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < yo {
		goto ea
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = yp
	if yp != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ea:
	yq = m.Env.PyObject_IsInstance(m, g, dj)
	a = m.M
	RX = m.G5
	if yq == -1 {
		zm = dj
		zn = RX
		zo = 632
		zp = 0
		goto b8
	}
	yr = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < yr {
		goto eb
	}
	ys = yr + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = ys
	if ys != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
eb:
	if yq == 0 {
		goto x
	}
	RY = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(RY)+uint32(_consts[92])))
	R0 = m.G5
	yt = 633
	b5 = Fn4654(m, RZ)
	a = m.M
	if b5 == 0 {
		Dr = yt
		Ds = R0
		goto bP
	}
	R1 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	R2 = m.G32
	if R1 == R2 {
		goto km
	}
	ge = b5
	lH = 0
	yy = b + 52
	yz = -2147483648
kn:
	yA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lH
	iL = Fn4655(m, ge, yy, yz, yA)
	a = m.M
	Fn4616(m, lH)
	a = m.M
	yB = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < yB {
		goto ec
	}
	yC = yB + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = yC
	if yC != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
ec:
	R3 = m.G5
	lI = 0
	if iL == lI {
		bG = yt
		bH = R3
		bI = lI
		goto e
	}
	yD = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < yD {
		goto ed
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = yE
	if yE != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
ed:
	R4 = m.G1
	R5 = *(*int32)(unsafe.Add(a, uint32(R4)+uint32(_consts[93])))
	R6 = m.G5
	bz = Fn4654(m, R5)
	a = m.M
	if bz == 0 {
		Dp = R6
		Dq = lI
		goto bQ
	}
	R7 = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(R7)+uint32(_consts[45])))
	R8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	yG = *(*int32)(unsafe.Add(a, uint32(R8)+72))
	if yG == 0 {
		goto ko
	}
	R9 = m.T0[yG].(func(*base.Module, int32, int32) int32)(m, g, yF)
	a = m.M
	e3 = R9
kp:
	Sb = m.G5
	if e3 != 0 {
		goto kq
	}
	Dt = bz
	Du = Sb
	Dv = 634
	goto bO
km:
	lF = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	lG = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	yu = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < yu {
		goto kr
	}
	*(*int32)(unsafe.Add(a, uint32(lG))) = yu + 1
kr:
	yv = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < yv {
		goto ks
	}
	*(*int32)(unsafe.Add(a, uint32(lF))) = yv + 1
ks:
	yw = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < yw {
		goto ee
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = yx
	if yx != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ee:
	ge = lF
	lH = lG
	yy = b + 48
	yz = 1
	goto kn
ko:
	Sa = m.Env.PyObject_GetAttr(m, g, yF)
	a = m.M
	e3 = Sa
	goto kp
kq:
	Sc = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	Sd = m.G32
	if Sc == Sd {
		goto kt
	}
	gf = bz
	yL = b + 52
	lL = 0
	yM = -2147483647
ku:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e3
	at = Fn4655(m, gf, yL, yM, 0)
	a = m.M
	Fn4616(m, lL)
	a = m.M
	yN = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < yN {
		goto ef
	}
	yO = yN + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = yO
	if yO != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
ef:
	yP = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < yP {
		goto eg
	}
	yQ = yP + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = yQ
	if yQ != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
eg:
	Se = m.G5
	lM = 0
	if at == lM {
		Dp = Se
		Dq = lM
		goto bQ
	}
	Sf = m.G26
	if at == Sf {
		goto eh
	}
	Sg = m.G14
	if at == Sg {
		goto eh
	}
	Sh = m.G5
	if at != Sh {
		goto kv
	}
eh:
	Si = m.G26
	y2 = base.B2i32(at == Si)
	goto b9
kt:
	lJ = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	lK = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	yH = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < yH {
		goto kw
	}
	*(*int32)(unsafe.Add(a, uint32(lK))) = yH + 1
kw:
	yI = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < yI {
		goto kx
	}
	*(*int32)(unsafe.Add(a, uint32(lJ))) = yI + 1
kx:
	yJ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < yJ {
		goto ei
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = yK
	if yK != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ei:
	gf = lJ
	yL = b + 48
	lL = lK
	yM = 2
	goto ku
kv:
	yR = 0
	yS = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	Sj = m.G5
	if yR <= yS {
		y2 = yS
		goto b9
	}
	yT = at
	yU = g
	yV = p
	yW = yR
	yX = Sj
	yY = 634
	yZ = c
	y0 = r
	y1 = s
	goto cb
gn:
	Sq = m.Env.PyObject_GetAttr(m, g, y6)
	a = m.M
	e4 = Sq
	goto gp
gq:
	Ss = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	St = m.G32
	if Ss == St {
		goto ky
	}
	gg = bA
	zc = b + 52
	lQ = 0
	zd = -2147483647
kz:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e4
	dk = Fn4655(m, gg, zc, zd, 0)
	a = m.M
	Fn4616(m, lQ)
	a = m.M
	ze = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < ze {
		goto ej
	}
	zf = ze + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = zf
	if zf != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
ej:
	zg = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < zg {
		goto ek
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = zh
	if zh != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
ek:
	Su = m.G5
	if dk == 0 {
		Dr = y5
		Ds = Su
		goto bP
	}
	Sv = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(Sv)+uint32(_consts[45])))
	Sw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	zj = *(*int32)(unsafe.Add(a, uint32(Sw)+76))
	if zj == 0 {
		goto kA
	}
	Sx = m.T0[zj].(func(*base.Module, int32, int32, int32) int32)(m, g, zi, dk)
	a = m.M
	zk = Sx
kB:
	zl = 0
	Sz = m.G5
	if zl <= zk {
		goto gm
	}
	zm = dk
	zn = Sz
	zo = 635
	zp = zl
	goto b8
ky:
	lO = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	lP = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	y8 = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < y8 {
		goto kC
	}
	*(*int32)(unsafe.Add(a, uint32(lP))) = y8 + 1
kC:
	y9 = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < y9 {
		goto kD
	}
	*(*int32)(unsafe.Add(a, uint32(lO))) = y9 + 1
kD:
	za = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < za {
		goto el
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = zb
	if zb != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
el:
	gg = lO
	zc = b + 48
	lQ = lP
	zd = 2
	goto kz
kA:
	Sy = m.Env.PyObject_SetAttr(m, g, zi, dk)
	a = m.M
	zk = Sy
	goto kB
gj:
	SD = m.Env.PyObject_GetAttr(m, g, zs)
	a = m.M
	h = SD
	goto gk
gl:
	SF = m.G1
	SG = *(*int32)(unsafe.Add(a, uint32(SF)+uint32(_consts[48])))
	SH = m.G5
	b6 = Fn4654(m, SG)
	a = m.M
	if b6 == 0 {
		bG = 640
		bH = SH
		bI = h
		goto e
	}
	SI = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(SI)+uint32(_consts[76])))
	SJ = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	zv = *(*int32)(unsafe.Add(a, uint32(SJ)+72))
	if zv == 0 {
		goto kE
	}
	SK = m.T0[zv].(func(*base.Module, int32, int32) int32)(m, b6, zu)
	a = m.M
	dl = SK
kF:
	SM = m.G5
	if dl != 0 {
		goto kG
	}
	Dl = b6
	Dm = SM
	Dn = 640
	Do = 0
	goto bR
kE:
	SL = m.Env.PyObject_GetAttr(m, b6, zu)
	a = m.M
	dl = SL
	goto kF
kG:
	zw = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < zw {
		goto em
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = zx
	if zx != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
em:
	zy = m.Env.PyObject_IsInstance(m, g, dl)
	a = m.M
	SN = m.G5
	if zy == -1 {
		iN = dl
		iO = SN
		iP = 640
		iQ = 0
		goto M
	}
	zz = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < zz {
		goto en
	}
	zA = zz + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = zA
	if zA != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
en:
	if zy == 0 {
		f = g
		j = 0
		goto h
	}
	SO = m.G1
	SP = *(*int32)(unsafe.Add(a, uint32(SO)+uint32(_consts[94])))
	SQ = m.G5
	e6 = Fn4654(m, SP)
	a = m.M
	if e6 == 0 {
		bG = 641
		bH = SQ
		bI = h
		goto e
	}
	zB = m.Env.PyObject_IsInstance(m, h, e6)
	a = m.M
	SR = m.G5
	if zB == -1 {
		iN = e6
		iO = SR
		iP = 641
		iQ = 0
		goto M
	}
	zC = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < zC {
		goto eo
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = zD
	if zD != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
eo:
	if zB == 0 {
		f = g
		j = 0
		goto h
	}
	SS = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(SS)+uint32(_consts[95])))
	ST = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zF = *(*int32)(unsafe.Add(a, uint32(ST)+72))
	if zF == 0 {
		goto kH
	}
	SU = m.T0[zF].(func(*base.Module, int32, int32) int32)(m, h, zE)
	a = m.M
	dm = SU
kI:
	SW = m.G5
	if dm != 0 {
		goto kJ
	}
	bG = 642
	bH = SW
	bI = h
	goto e
kH:
	SV = m.Env.PyObject_GetAttr(m, h, zE)
	a = m.M
	dm = SV
	goto kI
kJ:
	SX = m.G5
	au = Fn4987(m, dm)
	a = m.M
	if au == 0 {
		iN = dm
		iO = SX
		iP = 642
		iQ = 0
		goto M
	}
	zG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < zG {
		goto ep
	}
	zH = zG + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = zH
	if zH != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
ep:
	SY = m.G5
	lS = 0
	SZ = m.G0
	gh = SZ - 16
	m.G0 = gh
	S0 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+60)))
	S1 = 1
	*(*uint8)(unsafe.Add(a, uint32(au)+60)) = uint8(S1)
	*(*int32)(unsafe.Add(a, uint32(gh)+12)) = lS
	if S0 == lS {
		goto kK
	}
	Fn4676(m, au)
	a = m.M
	ad = lS
kL:
	m.G0 = gh + 16
	if ad == 0 {
		Dl = au
		Dm = SY
		Dn = 642
		Do = 0
		goto bR
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < zJ {
		goto eq
	}
	zK = zJ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = zK
	if zK != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
eq:
	S5 = m.G26
	if ad == S5 {
		goto er
	}
	S6 = m.G14
	if ad == S6 {
		goto er
	}
	S7 = m.G5
	if ad != S7 {
		goto kM
	}
er:
	S8 = m.G26
	z0 = base.B2i32(ad == S8)
	goto b5
kK:
	S2 = m.G5
	zI = 0
	S3 = Fn4679(m, au, S2, gh+12, zI)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(au)+60)) = uint8(zI)
	S4 = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	ad = S4
	goto kL
kM:
	zL = 0
	zM = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	S9 = m.G5
	if zL <= zM {
		z0 = zM
		goto b5
	}
	zN = 0
	zO = ad
	zP = zL
	zQ = g
	zR = p
	zS = S9
	zT = zN
	zU = 642
	zV = zN
	zW = h
	zX = c
	zY = r
	zZ = s
	goto b7
gi:
	Ta = m.G1
	Tb = *(*int32)(unsafe.Add(a, uint32(Ta)+uint32(_consts[96])))
	Tc = m.G5
	av = Fn4654(m, Tb)
	a = m.M
	if av == 0 {
		Dk = Tc
		goto bS
	}
	Td = m.G5
	Te = m.G33
	Tf = m.G11
	e7 = Fn4975(m, Tf, Te)
	a = m.M
	if e7 == 0 {
		z3 = 0
		i1 = g
		i2 = Td
		i3 = z3
		i4 = av
		i5 = 644
		i6 = z3
		goto J
	}
	Tg = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(Tg)+uint32(_consts[95])))
	Th = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z5 = *(*int32)(unsafe.Add(a, uint32(Th)+72))
	if z5 == 0 {
		goto kN
	}
	Ti = m.T0[z5].(func(*base.Module, int32, int32) int32)(m, h, z4)
	a = m.M
	e8 = Ti
kO:
	Tk = m.G5
	if e8 != 0 {
		goto kP
	}
	gj = 0
	dF = i
	dG = e7
	dH = d
	dI = gj
	dJ = gj
	dK = g
	dL = p
	dM = Tk
	dN = gj
	dO = av
	dP = 644
	dQ = gj
	dR = gj
	dS = h
	dT = c
	dU = r
	dV = s
	dW = e
	dX = c
	goto t
kN:
	Tj = m.Env.PyObject_GetAttr(m, h, z4)
	a = m.M
	e8 = Tj
	goto kO
kP:
	Tl = *(*int32)(unsafe.Add(a, uint32(av)+4))
	Tm = m.G32
	if Tl == Tm {
		goto kQ
	}
	Aa = b + 52
	gk = av
	lV = 0
	Ab = -2147483646
kR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e7
	S = Fn4655(m, gk, Aa, Ab, 0)
	a = m.M
	Fn4616(m, lV)
	a = m.M
	Ac = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < Ac {
		goto es
	}
	Ad = Ac + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = Ad
	if Ad != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
es:
	Ae = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < Ae {
		goto et
	}
	Af = Ae + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = Af
	if Af != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
et:
	Ag = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < Ag {
		goto eu
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = Ah
	if Ah != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
eu:
	Tn = m.G5
	if S == 0 {
		Dk = Tn
		goto bS
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(S)+4))
	To = m.G11
	if Ai == To {
		goto kS
	}
	Tp = m.G13
	if Ai != Tp {
		goto kT
	}
kS:
	Aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if Aj <= 1073741823 {
		goto kU
	}
	iU = 0
	E = S
	gl = 0
	goto K
kQ:
	lT = *(*int32)(unsafe.Add(a, uint32(av)+8))
	lU = *(*int32)(unsafe.Add(a, uint32(av)+12))
	z6 = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < z6 {
		goto kV
	}
	*(*int32)(unsafe.Add(a, uint32(lU))) = z6 + 1
kV:
	z7 = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < z7 {
		goto kW
	}
	*(*int32)(unsafe.Add(a, uint32(lT))) = z7 + 1
kW:
	z8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < z8 {
		goto ev
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = z9
	if z9 != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ev:
	Aa = b + 48
	gk = lT
	lV = lU
	Ab = 3
	goto kR
kT:
	Tq = m.G5
	Am = 0
	An = 644
	iM = m.Env.PyObject_GetIter(m, S)
	a = m.M
	if iM != 0 {
		goto gg
	}
	iN = S
	iO = Tq
	iP = An
	iQ = Am
	goto M
kU:
	Ak = Aj + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = Ak
	Al = 0
	iR = Al
	lW = Ak
	iS = S
	iT = Al
	goto b4
gh:
	Tt = *(*int32)(unsafe.Add(a, uint32(S)))
	iR = -1
	lW = Tt
	iS = iM
	iT = Ao
	goto b4
ew:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	f = AQ
	j = AR
	goto h
kX:
	AJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < AJ {
		goto ex
	}
	AK = AJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = AK
	if AK != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ex:
	TI = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(TI)+uint32(_consts[43])))
	TJ = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	AM = *(*int32)(unsafe.Add(a, uint32(TJ)+76))
	if AM == 0 {
		goto kY
	}
	TK = m.T0[AM].(func(*base.Module, int32, int32, int32) int32)(m, b8, AL, aw)
	a = m.M
	AN = TK
kZ:
	TM = m.G5
	if 0 <= AN {
		goto k0
	}
	el = i
	em = b
	en = d
	eo = t
	ep = b8
	eq = p
	er = TM
	es = 0
	et = E
	eu = 649
	ev = aw
	ew = h
	ex = c
	ey = r
	ez = s
	eA = e
	eB = c
	goto s
k1:
	TC = m.G1
	TD = *(*int32)(unsafe.Add(a, uint32(TC)+uint32(_consts[97])))
	TE = m.G5
	AC = 648
	b7 = Fn4654(m, TD)
	a = m.M
	if b7 == 0 {
		l7 = TE
		l8 = AC
		goto b3
	}
	TF = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	TG = m.G32
	if TF == TG {
		goto k2
	}
	do = b7
	gp = 0
	iV = -2147483647
	iW = b + 52
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gp
	b8 = Fn4655(m, do, iW, iV, 0)
	a = m.M
	Fn4616(m, gp)
	a = m.M
	AH = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < AH {
		goto ey
	}
	AI = AH + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = AI
	if AI != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ey:
	TH = m.G5
	if b8 != 0 {
		goto kX
	}
	l7 = TH
	l8 = AC
	goto b3
L:
	Aw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Aw {
		f = g
		j = bC
		goto h
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = Ax
	if Ax == 0 {
		AQ = g
		AR = bC
		goto ew
	}
	f = g
	j = bC
	goto h
gc:
	Au = m.T0[gl].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if Au != 0 {
		Ay = dn
		aw = Au
		goto ge
	}
	Av = m.Env.PyErr_Occurred(m)
	a = m.M
	if Av == 0 {
		goto L
	}
	Tx = m.G15
	Ty = *(*int32)(unsafe.Add(a, uint32(Tx)))
	Tz = m.G5
	TA = Fn4694(m, Av, Ty)
	a = m.M
	if TA != 0 {
		goto k3
	}
	Da = g
	Db = Tz
	Dc = E
	Dd = 644
	De = bC
	goto bU
b1:
	*(*int32)(unsafe.Add(a, uint32(lZ))) = At + 1
	l4 = lZ
	goto b2
gd:
	if Aq <= dn {
		goto L
	}
	lY = *(*int32)(unsafe.Add(a, uint32(E+16+dn<<2)))
	As = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < As {
		l4 = lY
		goto b2
	}
	At = As
	lZ = lY
	goto b1
k3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
gf:
	if AB != 1 {
		dn = Ay
		bC = aw
		goto gb
	}
	goto k1
k2:
	gm = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	AD = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < AD {
		goto k4
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = AD + 1
k4:
	AE = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < AE {
		goto k5
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = AE + 1
k5:
	l5 = 2
	l6 = b + 48
	AF = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < AF {
		do = gm
		gp = gn
		iV = l5
		iW = l6
		goto aD
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = AG
	if AG != 0 {
		do = gm
		gp = gn
		iV = l5
		iW = l6
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	do = gm
	gp = gn
	iV = l5
	iW = l6
	goto aD
kY:
	TL = m.Env.PyObject_SetAttr(m, b8, AL, aw)
	a = m.M
	AN = TL
	goto kZ
k0:
	AO = *(*int32)(unsafe.Add(a, uint32(E)))
	if !(AO <= 1073741823) {
		f = b8
		j = aw
		goto h
	}
	AP = AO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = AP
	if AP != 0 {
		f = b8
		j = aw
		goto h
	}
	AQ = b8
	AR = aw
	goto ew
f2:
	TQ = m.Env.PyObject_GetAttr(m, f, AS)
	a = m.M
	ae = TQ
	goto f3
bV:
	v = f
	w = 651
	x = C9
	y = 0
	z = j
	A = h
	goto a
f4:
	AU = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	TW = m.G5
	if 0 <= AU {
		AV = AU
		goto f5
	}
	cC = i
	cD = b
	cE = d
	cF = t
	cG = f
	cH = p
	cI = TW
	cJ = 0
	cK = ae
	cL = 651
	cM = j
	cN = h
	cO = c
	cP = r
	cQ = s
	cR = e
	cS = c
	goto i
r:
	Un = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(Un)+uint32(_consts[40])))
	Uo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Be = *(*int32)(unsafe.Add(a, uint32(Uo)+76))
	if Be == 0 {
		goto k6
	}
	Up = m.T0[Be].(func(*base.Module, int32, int32, int32) int32)(m, f, Bd, k)
	a = m.M
	Bf = Up
k7:
	Ur = m.G5
	if 0 <= Bf {
		goto k8
	}
	v = f
	w = 655
	x = Ur
	y = k
	z = j
	A = h
	goto a
bY:
	Ud = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(Ud)+uint32(_consts[40])))
	Ue = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A8 = *(*int32)(unsafe.Add(a, uint32(Ue)+72))
	if A8 == 0 {
		goto k9
	}
	Uf = m.T0[A8].(func(*base.Module, int32, int32) int32)(m, f, A7)
	a = m.M
	H = Uf
la:
	Uh = m.G5
	if H != 0 {
		goto lb
	}
	v = f
	w = 654
	x = Uh
	y = 0
	z = j
	A = h
	goto a
f6:
	AZ = m.Env.PyObject_IsTrue(m, ax)
	a = m.M
	T4 = m.G5
	if 0 <= AZ {
		A0 = AZ
		goto f7
	}
	cC = i
	cD = b
	cE = d
	cF = t
	cG = f
	cH = p
	cI = T4
	cJ = 0
	cK = ax
	cL = 651
	cM = j
	cN = h
	cO = c
	cP = r
	cQ = s
	cR = e
	cS = c
	goto i
f8:
	T8 = m.Env.PyObject_GetAttr(m, l0, A3)
	a = m.M
	dp = T8
	goto f9
ga:
	Ua = m.G1
	Ub = *(*int32)(unsafe.Add(a, uint32(Ua)+uint32(_consts[98])))
	Uc = m.G5
	iX = Fn4697(m, dp, Ub, 0)
	a = m.M
	if iX == 0 {
		Da = f
		Db = Uc
		Dc = dp
		Dd = 652
		De = j
		goto bU
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if !(A5 <= 1073741823) {
		k = iX
		goto r
	}
	A6 = A5 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = A6
	if A6 != 0 {
		k = iX
		goto r
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	k = iX
	goto r
k9:
	Ug = m.Env.PyObject_GetAttr(m, f, A7)
	a = m.M
	H = Ug
	goto la
lb:
	Ui = m.G26
	if H == Ui {
		goto ez
	}
	Uj = m.G14
	if H == Uj {
		goto ez
	}
	Uk = m.G5
	if H != Uk {
		goto lc
	}
ez:
	Ul = m.G26
	Ba = base.B2i32(H == Ul)
ld:
	dq = *(*int32)(unsafe.Add(a, uint32(H)))
	if Ba != 0 {
		goto le
	}
	if 1073741823 < dq {
		goto eA
	}
	Bb = dq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = Bb
	if Bb != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
eA:
	Bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Bc {
		k = l0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Bc + 1
	k = l0
	goto r
lc:
	A9 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	Um = m.G5
	if 0 <= A9 {
		Ba = A9
		goto ld
	}
	cC = i
	cD = b
	cE = d
	cF = t
	cG = f
	cH = p
	cI = Um
	cJ = 0
	cK = H
	cL = 654
	cM = j
	cN = h
	cO = c
	cP = r
	cQ = s
	cR = e
	cS = c
	goto i
le:
	if 1073741823 < dq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dq + 1
	if dq == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dq
	if dq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aE:
	k = H
	goto r
k6:
	Uq = m.Env.PyObject_SetAttr(m, f, Bd, k)
	a = m.M
	Bf = Uq
	goto k7
k8:
	Us = m.G1
	Ut = *(*int32)(unsafe.Add(a, uint32(Us)+uint32(_consts[99])))
	Uu = m.G5
	bD = Fn4654(m, Ut)
	a = m.M
	if bD == 0 {
		v = f
		w = 656
		x = Uu
		y = k
		z = j
		A = h
		goto a
	}
	Uv = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Uv)+uint32(_consts[57])))
	Uw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Bh = *(*int32)(unsafe.Add(a, uint32(Uw)+72))
	if Bh == 0 {
		goto lf
	}
	Ux = m.T0[Bh].(func(*base.Module, int32, int32) int32)(m, f, Bg)
	a = m.M
	dr = Ux
lg:
	Uz = m.G5
	if dr != 0 {
		goto lh
	}
	nz = bD
	nA = d
	nB = 0
	nC = f
	nD = p
	nE = Uz
	nF = k
	nG = 659
	nH = j
	nI = h
	nJ = c
	nK = r
	nL = s
	nM = e
	nN = c
	goto ag
lf:
	Uy = m.Env.PyObject_GetAttr(m, f, Bg)
	a = m.M
	dr = Uy
	goto lg
lh:
	UA = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	UB = m.G32
	if UA == UB {
		goto li
	}
	e9 = bD
	iY = 0
	Bm = b + 48 | 4
	Bn = -2147483648
lj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iY
	UC = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(UC)+uint32(_consts[100])))
	if ds != 0 {
		goto lk
	}
	Bv = e9
	Bw = iY
	Bx = dr
ll:
	UD = m.G5
	mX = Bv
	mY = 0
	mZ = f
	m0 = UD
	m1 = k
	m2 = Bw
	m3 = 656
	m4 = Bx
	m5 = j
	m6 = h
	m7 = c
	goto ap
li:
	l9 = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	ma = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	Bi = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < Bi {
		goto lm
	}
	*(*int32)(unsafe.Add(a, uint32(ma))) = Bi + 1
lm:
	Bj = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < Bj {
		goto ln
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = Bj + 1
ln:
	Bk = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < Bk {
		goto eB
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = Bl
	if Bl != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
eB:
	e9 = l9
	iY = ma
	Bm = b + 48
	Bn = 1
	goto lj
lo:
	UE = m.G5
	By = *(*int32)(unsafe.Add(a, uint32(UE)))
	if 1073741823 < By {
		goto eC
	}
	UF = m.G5
	Bz = By + -1
	*(*int32)(unsafe.Add(a, uint32(UF))) = Bz
	if Bz != 0 {
		goto eC
	}
	UG = m.G5
	m.Env.X_Py_Dealloc(m, UG)
	a = m.M
eC:
	if cV != 1 {
		goto lp
	}
	UH = m.G1
	UI = *(*int32)(unsafe.Add(a, uint32(UH)+uint32(_consts[56])))
	if UI != 0 {
		goto lq
	}
	af = f
	T = n
	ag = k
	ah = j
	ai = h
	aj = c
	goto d
lk:
	Bo = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < Bo {
		goto lr
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = Bo + 1
lr:
	n = m.Env.PyObject_Vectorcall(m, e9, Bm, Bn, ds)
	a = m.M
	Fn4616(m, iY)
	a = m.M
	Bp = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < Bp {
		goto eD
	}
	Bq = Bp + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = Bq
	if Bq != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
eD:
	Br = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < Br {
		goto eE
	}
	Bs = Br + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = Bs
	if Bs != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
eE:
	Bt = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < Bt {
		goto eF
	}
	Bu = Bt + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = Bu
	if Bu != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
eF:
	if n != 0 {
		goto lo
	}
	mb = 0
	Bv = mb
	Bw = mb
	Bx = mb
	goto ll
eG:
	C6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < C6 {
		goto eH
	}
	C7 = C6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = C7
	if C7 != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
eH:
	if C5 == 0 {
		goto ls
	}
	af = f
	T = n
	ag = k
	ah = j
	ai = h
	aj = c
	goto d
aF:
	gu = 0
	ms = gu
	mt = gu
	mu = gu
	mv = mp
	mw = gu
	mx = f
	my = n
	mz = k
	mA = gu
	mB = mq
	mC = mr
	mD = j
	mE = h
	goto as
lp:
	US = m.G1
	UT = *(*int32)(unsafe.Add(a, uint32(US)+uint32(_consts[48])))
	ca = Fn4654(m, UT)
	a = m.M
	if ca != 0 {
		goto lt
	}
	v = f
	w = 667
	x = n
	y = k
	z = j
	A = h
	goto a
lq:
	BA = 664
	UJ = m.G1
	UK = *(*int32)(unsafe.Add(a, uint32(UJ)+uint32(_consts[101])))
	b9 = Fn4654(m, UK)
	a = m.M
	if b9 == 0 {
		v = f
		w = BA
		x = n
		y = k
		z = j
		A = h
		goto a
	}
	UL = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	UM = m.G32
	if UL == UM {
		goto lu
	}
	iZ = 0
	BF = -2147483648
	BG = b + 52
	fa = b9
lv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iZ
	UN = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(UN)+uint32(_consts[102])))
	if dt == 0 {
		BN = iZ
		BO = fa
		goto lw
	}
	BH = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < BH {
		goto lx
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = BH + 1
lx:
	ay = m.Env.PyObject_Vectorcall(m, fa, BG, BF, dt)
	a = m.M
	Fn4616(m, iZ)
	a = m.M
	BI = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < BI {
		goto eI
	}
	BJ = BI + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = BJ
	if BJ != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
eI:
	BK = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < BK {
		goto eJ
	}
	BL = BK + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = BL
	if BL != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
eJ:
	if ay != 0 {
		goto ly
	}
	BM = 0
	BN = BM
	BO = BM
lw:
	BP = 0
	mX = BN
	mY = BO
	mZ = f
	m0 = n
	m1 = k
	m2 = BP
	m3 = 664
	m4 = BP
	m5 = j
	m6 = h
	m7 = c
	goto ap
lu:
	mc = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	md = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	BB = *(*int32)(unsafe.Add(a, uint32(md)))
	if 1073741823 < BB {
		goto lz
	}
	*(*int32)(unsafe.Add(a, uint32(md))) = BB + 1
lz:
	BC = *(*int32)(unsafe.Add(a, uint32(mc)))
	if 1073741823 < BC {
		goto lA
	}
	*(*int32)(unsafe.Add(a, uint32(mc))) = BC + 1
lA:
	BD = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < BD {
		goto eK
	}
	BE = BD + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = BE
	if BE != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
eK:
	iZ = md
	BF = 1
	BG = b + 48
	fa = mc
	goto lv
ly:
	UO = m.G26
	if ay == UO {
		goto eL
	}
	UP = m.G14
	if ay == UP {
		goto eL
	}
	UQ = m.G5
	if ay != UQ {
		goto lB
	}
eL:
	UR = m.G26
	C5 = base.B2i32(ay == UR)
	goto eG
lB:
	BQ = 0
	BR = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if BQ <= BR {
		C5 = BR
		goto eG
	}
	mp = ay
	mq = 664
	mr = BQ
	goto aF
lt:
	UU = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(UU)+uint32(_consts[83])))
	UV = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	BT = *(*int32)(unsafe.Add(a, uint32(UV)+72))
	if BT == 0 {
		goto lC
	}
	UW = m.T0[BT].(func(*base.Module, int32, int32) int32)(m, ca, BS)
	a = m.M
	du = UW
lD:
	if du != 0 {
		goto lE
	}
	mp = ca
	mq = 667
	mr = 0
	goto aF
lC:
	UX = m.Env.PyObject_GetAttr(m, ca, BS)
	a = m.M
	du = UX
	goto lD
lE:
	BU = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < BU {
		goto eM
	}
	BV = BU + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = BV
	if BV != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
eM:
	BW = m.Env.PyObject_IsInstance(m, f, du)
	a = m.M
	if BW != -1 {
		goto lF
	}
	C2 = du
	C3 = 667
	C4 = 0
lG:
	mo = 0
	mF = mo
	mG = C2
	mH = f
	mI = mo
	mJ = n
	mK = k
	mL = mo
	mM = C3
	mN = C4
	mO = j
	mP = h
	goto ar
lF:
	BX = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < BX {
		goto eN
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = BY
	if BY != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
eN:
	UY = m.G1
	if BW == 0 {
		af = f
		T = n
		ag = k
		ah = j
		ai = h
		aj = c
		goto d
	}
	UZ = *(*int32)(unsafe.Add(a, uint32(UY)+uint32(_consts[56])))
	if UZ == 0 {
		af = f
		T = n
		ag = k
		ah = j
		ai = h
		aj = c
		goto d
	}
	BZ = 669
	U0 = m.G1
	U1 = *(*int32)(unsafe.Add(a, uint32(U0)+uint32(_consts[101])))
	cb = Fn4654(m, U1)
	a = m.M
	if cb == 0 {
		v = f
		w = BZ
		x = n
		y = k
		z = j
		A = h
		goto a
	}
	U2 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	U3 = m.G32
	if U2 == U3 {
		goto lH
	}
	gq = cb
	mg = 0
	B4 = b + 52
	B5 = -2147483647
lI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mg
	az = Fn4655(m, gq, B4, B5, 0)
	a = m.M
	Fn4616(m, mg)
	a = m.M
	B6 = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < B6 {
		goto eO
	}
	B7 = B6 + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = B7
	if B7 != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
eO:
	if az == 0 {
		v = f
		w = BZ
		x = n
		y = k
		z = j
		A = h
		goto a
	}
	U4 = m.G26
	if az == U4 {
		goto eP
	}
	U5 = m.G14
	if az == U5 {
		goto eP
	}
	U6 = m.G5
	if az != U6 {
		goto lJ
	}
eP:
	U7 = m.G26
	Ca = base.B2i32(az == U7)
lK:
	Cb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < Cb {
		goto eQ
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = Cc
	if Cc != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
eQ:
	if Ca == 0 {
		goto lL
	}
	af = f
	T = n
	ag = k
	ah = j
	ai = h
	aj = c
	goto d
lH:
	me = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	mf = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	B0 = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < B0 {
		goto lM
	}
	*(*int32)(unsafe.Add(a, uint32(mf))) = B0 + 1
lM:
	B1 = *(*int32)(unsafe.Add(a, uint32(me)))
	if 1073741823 < B1 {
		goto lN
	}
	*(*int32)(unsafe.Add(a, uint32(me))) = B1 + 1
lN:
	B2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < B2 {
		goto eR
	}
	B3 = B2 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = B3
	if B3 != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
eR:
	gq = me
	mg = mf
	B4 = b + 48
	B5 = 2
	goto lI
eS:
	nj = d
	nk = CZ
	nl = f
	nm = p
	nn = C0
	no = n
	np = k
	nq = C1
	nr = j
	ns = h
	nt = c
	nu = r
	nv = s
	nw = e
	goto ah
lJ:
	B8 = 0
	B9 = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	if B8 <= B9 {
		Ca = B9
		goto lK
	}
	CZ = az
	C0 = B8
	C1 = 669
	goto eS
lL:
	U8 = m.G1
	U9 = *(*int32)(unsafe.Add(a, uint32(U8)+uint32(_consts[103])))
	aA = Fn4654(m, U9)
	a = m.M
	if aA == 0 {
		goto eT
	}
	Va = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(Va)+uint32(_consts[104])))
	Vb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Ce = *(*int32)(unsafe.Add(a, uint32(Vb)+72))
	if Ce == 0 {
		goto lO
	}
	Vc = m.T0[Ce].(func(*base.Module, int32, int32) int32)(m, n, Cd)
	a = m.M
	bE = Vc
lP:
	if bE != 0 {
		goto lQ
	}
	mp = aA
	mq = 670
	mr = 0
	goto aF
eT:
	v = f
	w = 670
	x = n
	y = k
	z = j
	A = h
	goto a
lO:
	Vd = m.Env.PyObject_GetAttr(m, n, Cd)
	a = m.M
	bE = Vd
	goto lP
lQ:
	Ve = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(Ve)+uint32(_consts[45])))
	Vf = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	Cg = *(*int32)(unsafe.Add(a, uint32(Vf)+72))
	if Cg == 0 {
		goto lR
	}
	Vg = m.T0[Cg].(func(*base.Module, int32, int32) int32)(m, bE, Cf)
	a = m.M
	fb = Vg
lS:
	if fb != 0 {
		goto lT
	}
	G4 = bE
	G6 = d
	G7 = aA
	G8 = 0
	G9 = f
	Ha = p
	Hb = n
	Hc = k
	Hd = 670
	He = j
	Hf = h
	Hg = c
	Hh = r
	Hi = s
	Hj = e
	Hk = c
	goto aZ
lR:
	Vh = m.Env.PyObject_GetAttr(m, bE, Cf)
	a = m.M
	fb = Vh
	goto lS
lT:
	Ch = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Ch {
		goto eU
	}
	Ci = Ch + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = Ci
	if Ci != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
eU:
	Vi = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	Vj = m.G32
	if Vi == Vj {
		goto lU
	}
	mj = 0
	gr = aA
	Cn = b + 52
	Co = -2147483647
lV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fb
	aB = Fn4655(m, gr, Cn, Co, 0)
	a = m.M
	Fn4616(m, mj)
	a = m.M
	Cp = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < Cp {
		goto eV
	}
	Cq = Cp + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = Cq
	if Cq != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
eV:
	Cr = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < Cr {
		goto eW
	}
	Cs = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = Cs
	if Cs != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
eW:
	if aB == 0 {
		goto eT
	}
	Vk = m.G26
	if aB == Vk {
		goto eX
	}
	Vl = m.G14
	if aB == Vl {
		goto eX
	}
	Vm = m.G5
	if aB != Vm {
		goto lW
	}
eX:
	Vn = m.G26
	Cv = base.B2i32(aB == Vn)
lX:
	Cw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < Cw {
		goto eY
	}
	Cx = Cw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = Cx
	if Cx != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
eY:
	if Cv == 0 {
		goto lY
	}
	af = f
	T = n
	ag = k
	ah = j
	ai = h
	aj = c
	goto d
lU:
	mh = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	mi = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	Cj = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < Cj {
		goto lZ
	}
	*(*int32)(unsafe.Add(a, uint32(mi))) = Cj + 1
lZ:
	Ck = *(*int32)(unsafe.Add(a, uint32(mh)))
	if 1073741823 < Ck {
		goto l0
	}
	*(*int32)(unsafe.Add(a, uint32(mh))) = Ck + 1
l0:
	Cl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < Cl {
		goto eZ
	}
	Cm = Cl + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = Cm
	if Cm != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
eZ:
	mj = mi
	gr = mh
	Cn = b + 48
	Co = 2
	goto lV
lW:
	Ct = 0
	Cu = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	if Ct <= Cu {
		Cv = Cu
		goto lX
	}
	CZ = aB
	C0 = Ct
	C1 = 670
	goto eS
lY:
	Vo = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[105])))
	aC = Fn4654(m, Vp)
	a = m.M
	if aC == 0 {
		goto e0
	}
	Vq = m.G1
	Cy = *(*int32)(unsafe.Add(a, uint32(Vq)+uint32(_consts[104])))
	Vr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Cz = *(*int32)(unsafe.Add(a, uint32(Vr)+72))
	if Cz == 0 {
		goto l1
	}
	Vs = m.T0[Cz].(func(*base.Module, int32, int32) int32)(m, n, Cy)
	a = m.M
	bF = Vs
l2:
	if bF != 0 {
		goto l3
	}
	i1 = f
	i2 = n
	i3 = k
	i4 = aC
	i5 = 671
	i6 = j
	goto J
e0:
	v = f
	w = 671
	x = n
	y = k
	z = j
	A = h
	goto a
l1:
	Vt = m.Env.PyObject_GetAttr(m, n, Cy)
	a = m.M
	bF = Vt
	goto l2
l3:
	Vu = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(Vu)+uint32(_consts[45])))
	Vv = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	CB = *(*int32)(unsafe.Add(a, uint32(Vv)+72))
	if CB == 0 {
		goto l4
	}
	Vw = m.T0[CB].(func(*base.Module, int32, int32) int32)(m, bF, CA)
	a = m.M
	fc = Vw
l5:
	if fc != 0 {
		goto l6
	}
	jB = i
	jC = b
	jD = d
	jE = t
	jF = f
	jG = p
	jH = n
	jI = k
	jJ = aC
	jK = 671
	jL = bF
	jM = j
	jN = h
	jO = c
	jP = r
	jQ = s
	jR = e
	jS = c
	goto aX
l4:
	Vx = m.Env.PyObject_GetAttr(m, bF, CA)
	a = m.M
	fc = Vx
	goto l5
l6:
	CC = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < CC {
		goto e1
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = CD
	if CD != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
e1:
	Vy = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	Vz = m.G32
	if Vy == Vz {
		goto l7
	}
	gs = aC
	CI = b + 52
	mm = 0
	CJ = -2147483647
l8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fc
	fd = Fn4655(m, gs, CI, CJ, 0)
	a = m.M
	Fn4616(m, mm)
	a = m.M
	CK = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < CK {
		goto e2
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = CL
	if CL != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
e2:
	CM = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < CM {
		goto e3
	}
	CN = CM + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = CN
	if CN != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
e3:
	if fd == 0 {
		goto e0
	}
	CO = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < CO {
		goto e4
	}
	CP = CO + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = CP
	if CP != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	VA = m.G5
	if fd == VA {
		goto e5
	}
	af = f
	T = n
	ag = k
	ah = j
	ai = h
	aj = c
	goto d
l7:
	mk = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	ml = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	CE = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < CE {
		goto l9
	}
	*(*int32)(unsafe.Add(a, uint32(ml))) = CE + 1
l9:
	CF = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < CF {
		goto ma
	}
	*(*int32)(unsafe.Add(a, uint32(mk))) = CF + 1
ma:
	CG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < CG {
		goto e6
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = CH
	if CH != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
e6:
	gs = mk
	CI = b + 48
	mm = ml
	CJ = 2
	goto l8
e5:
	VC = m.G1
	CQ = 672
	i0 = m.Env.PyObject_Repr(m, l0)
	a = m.M
	if i0 == 0 {
		v = f
		w = CQ
		x = n
		y = k
		z = j
		A = h
		goto a
	}
	VD = *(*int32)(unsafe.Add(a, uint32(VC)+uint32(_consts[50])))
	VE = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	VF = m.G33
	if VE == VF {
		cc = i0
		goto mb
	}
	CR = Fn4979(m, i0, VD)
	a = m.M
	if CR == 0 {
		v = f
		w = CQ
		x = n
		y = k
		z = j
		A = h
		goto a
	}
	cc = CR
mb:
	CS = m.G1
	VG = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = VG
	VH = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = VH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc
	VI = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	CT = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	gt = Fn4980(m, b+48, 3, VI+51, CT<<25>>31+int32(uint32(CT)>>2)&7)
	a = m.M
	if gt != 0 {
		goto mc
	}
	C2 = cc
	C3 = 672
	C4 = 0
	goto lG
e4:
	VB = m.G5
	if fd == VB {
		goto e5
	}
	af = f
	T = n
	ag = k
	ah = j
	ai = h
	aj = c
	goto d
mc:
	CU = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < CU {
		goto e7
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = CV
	if CV != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
e7:
	VJ = m.G12
	VK = *(*int32)(unsafe.Add(a, uint32(VJ)))
	CW = 0
	Fn4693(m, VK, gt, CW, CW)
	a = m.M
	mn = 668
	CX = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < CX {
		v = f
		w = mn
		x = n
		y = k
		z = j
		A = h
		goto a
	}
	CY = CX + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = CY
	if CY != 0 {
		v = f
		w = mn
		x = n
		y = k
		z = j
		A = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
	v = f
	w = mn
	x = n
	y = k
	z = j
	A = h
	goto a
ls:
	VL = m.G1
	VM = *(*int32)(unsafe.Add(a, uint32(VL)+uint32(_consts[108])))
	VN = m.G12
	VO = *(*int32)(unsafe.Add(a, uint32(VN)))
	C8 = 0
	Fn4693(m, VO, VM, C8, C8)
	a = m.M
	v = f
	w = BA
	x = n
	y = k
	z = j
	A = h
	goto a
f1:
	VR = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	VS = m.G32
	if VR == VS {
		goto md
	}
	ff = cd
	DR = -2147483648
	DS = b + 48 | 4
	ja = 0
me:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ja
	VT = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(VT)+uint32(_consts[109])))
	if dz == 0 {
		D0 = ff
		D1 = ja
		goto mf
	}
	DT = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < DT {
		goto mg
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = DT + 1
mg:
	DU = m.Env.PyObject_Vectorcall(m, ff, DS, DR, dz)
	a = m.M
	Fn4616(m, ja)
	a = m.M
	DV = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < DV {
		goto e8
	}
	DW = DV + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = DW
	if DW != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
e8:
	DX = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < DX {
		goto e9
	}
	DY = DX + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = DY
	if DY != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
e9:
	if DU != 0 {
		goto fy
	}
	DZ = 0
	D0 = DZ
	D1 = DZ
mf:
	D2 = 0
	mX = D0
	mY = D1
	mZ = af
	m0 = T
	m1 = ag
	m2 = D2
	m3 = 674
	m4 = D2
	m5 = ah
	m6 = ai
	m7 = aj
	goto ap
md:
	mV = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	mW = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	DN = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < DN {
		goto mh
	}
	*(*int32)(unsafe.Add(a, uint32(mW))) = DN + 1
mh:
	DO = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < DO {
		goto mi
	}
	*(*int32)(unsafe.Add(a, uint32(mV))) = DO + 1
mi:
	DP = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < DP {
		goto fa
	}
	DQ = DP + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = DQ
	if DQ != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
fa:
	ff = mV
	DR = 1
	DS = b + 48
	ja = mW
	goto me
fw:
	F2 = 106951
	goto fx
}
func Fn5844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, b, ao, bR, aa, ap, bS, bT, c, aq, ar, as, bU, bV, bW, bX int32
	var bY, at, au, ab, bZ, b0, b1, b2, av, b3, ac, b4, x, aw, ax, b5 int32
	var b6, b7, ay, j, b8, az, b9, aA, ca, cb, e, y, ad, aB, aC, aD int32
	var cc, ae, cd, z, aE, aF, ce, cf, cg, aG, f, ch, ci, af, ag, aH int32
	var aI, aJ, aK, k, aL, g, aM, ah, cj, ck, n, aN, I, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, cl, aY, cm, aZ, cn, co, d, cp, cq int32
	var cr, cs, a0, a1, a2, a3, ct, J, cu, a4, cv, cw, ai, cx, a5, cy int32
	var cz, o, a6, cA, aj, cB, A, a7, a8, cC, cD, cE, a9, h, cF, ba int32
	var cG, bb, cH, cI, p, cJ, cK, ak, al, bc, bd, be, bf, w, bg, q int32
	var bh, cL, r, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, am, bt int32
	var bu, K, bv, L, bw, bx, s, l, t, u, v, by, bz, N, cM, cN int32
	var cO, bA, O, P, Q, R, bB, bC, B, C, D, S, T, U, bD, bE int32
	var V, E, bF, an, F, G, bG, bH, W, bI, i, X, bJ, bK, Y, bL int32
	var bM, Z, bN, bO, bP, H int32
	var cP int64
	_, _, _ = bY, b2, cO
	bQ = m.G0
	b = bQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ao = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	cP = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	if l3 == 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto o
	}
	if l2 != 0 {
		goto p
	}
	ap = 0
	bS = m.G1
	bT = Fn5817(m, l3, l1+l2<<2, b+64, b+56, ap, aa, bS+76234)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bT < ap {
		goto K
	}
	if c != 0 {
		goto L
	}
	ar = b + 64
M:
	as = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ar)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as + 76234
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV
	bW = m.G16
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, as+96443, b+48)
	a = m.M
K:
	if c == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bN {
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bO
	if bO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
h:
	bP = m.G1
	Fn5720(m, bP+76212, 258, bP+1906)
	a = m.M
	H = 0
d:
	m.G0 = b + 80
	return H
a:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		H = i
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bL {
		H = i
		goto d
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bM
	if bM != 0 {
		H = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	H = i
	goto d
e:
	bI = m.G1
	Fn5720(m, bI+76212, W, bI+1906)
	a = m.M
	i = 0
	goto a
q:
	W = 261
	goto e
j:
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		i = F
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		i = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = F
	goto a
f:
	bF = m.G1
	Fn5720(m, bF+76212, V, bF+1906)
	a = m.M
	an = 0
	if E == an {
		i = an
		goto a
	}
	F = an
	G = E
	goto j
r:
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bD {
		V = T
		E = U
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bE
	if bE != 0 {
		V = T
		E = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	V = T
	E = U
	goto f
g:
	if B == 0 {
		V = C
		E = D
		goto f
	}
	S = B
	T = C
	U = D
	goto r
s:
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		B = O
		C = Q
		D = R
		goto g
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		B = O
		C = Q
		D = R
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = O
	C = Q
	D = R
	goto g
t:
	bA = 0
	O = bA
	P = e
	Q = 264
	R = bA
	goto s
p:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N + 76234
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N + 29040
	cM = m.G16
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, N+106331, b+16)
	a = m.M
	goto b
N:
	av = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[113])))
	ac = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[114])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b3, ac, b4)
	a = m.M
	if x == 0 {
		goto O
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		j = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aw + 1
	j = x
u:
	b8 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[115])))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aA == 0 {
		goto P
	}
	ca = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, j, az)
	a = m.M
	e = ca
Q:
	y = 261
	if e != 0 {
		goto R
	}
	ad = 0
	s = ad
	l = j
	t = ad
	u = y
	v = ad
c:
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto v
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if t == 0 {
		B = s
		C = u
		D = v
		goto g
	}
	O = s
	P = t
	Q = u
	R = v
	goto s
o:
	if l2 != 0 {
		goto p
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 76234
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, ab+96443, b)
	a = m.M
	goto b
L:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq != 0 {
		goto N
	}
	ar = b + 64 | 4
	goto M
O:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto S
	}
	b5 = m.G20
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, ax, b6)
	a = m.M
	if b7 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ay = Fn5723(m, ac)
	a = m.M
	if ay == 0 {
		goto q
	}
	j = ay
	goto u
P:
	cb = m.Env.PyObject_GetAttr(m, j, az)
	a = m.M
	e = cb
	goto Q
R:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aD = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[113])))
	ae = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[116])))
	cd = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cc, ae, cd)
	a = m.M
	if z == 0 {
		goto T
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		f = z
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aE + 1
	f = z
x:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = m.G32
	if ch == ci {
		goto U
	}
	k = e
	aL = b + 64 | 4
	g = 0
	aM = -2147483648
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	ah = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ck
	n = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[119])))
	if n == 0 {
		goto W
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aN + 1
X:
	I = m.Env.PyObject_Vectorcall(m, k, aL, aM, n)
	a = m.M
	if g == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto A
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if I != 0 {
		goto Y
	}
	K = 261
l:
	bv = m.G1
	Fn5720(m, bv+76212, K, bv+1906)
	a = m.M
	i = 0
	goto a
T:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto Z
	}
	ce = m.G20
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aF, cf)
	a = m.M
	if cg == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aG = Fn5723(m, ae)
	a = m.M
	if aG == 0 {
		goto t
	}
	f = aG
	goto x
U:
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aI + 1
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	k = af
	aL = b + 64
	g = ag
	aM = 1
	goto V
ac:
	s = w
	l = p
	t = q
	u = 270
	v = o
	goto c
W:
	L = 0
	if g != 0 {
		goto ad
	}
	s = 0
	l = f
	t = k
	u = y
	v = L
	goto c
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	cl = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[120])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aZ == 0 {
		goto ae
	}
	cn = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	d = cn
af:
	if d != 0 {
		goto ag
	}
	W = 267
	goto e
ae:
	co = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	d = co
	goto af
ag:
	cp = m.G26
	if d == cp {
		goto D
	}
	cq = m.G14
	if d == cq {
		goto D
	}
	cr = m.G5
	if d != cr {
		goto ah
	}
D:
	cs = m.G26
	a1 = base.B2i32(d == cs)
ai:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if a1 == 0 {
		goto aj
	}
	cu = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[120])))
	if J == 0 {
		goto ak
	}
	cv = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	ai = cv
al:
	if ai != 0 {
		i = ai
		goto a
	}
	W = 268
	goto e
am:
	am = 267
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		K = am
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		K = am
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = am
	goto l
ah:
	a0 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if a0 < 0 {
		goto am
	}
	a1 = a0
	goto ai
aj:
	cx = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[121])))
	if J == 0 {
		goto an
	}
	cy = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	o = cy
ao:
	if o != 0 {
		goto ap
	}
	W = 269
	goto e
ak:
	cw = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	ai = cw
	goto al
an:
	cz = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	o = cz
	goto ao
ap:
	a6 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[113])))
	aj = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[122])))
	cB = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cA, aj, cB)
	a = m.M
	if A == 0 {
		goto aq
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a7 {
		h = A
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a7 + 1
	h = A
F:
	cF = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[123])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bb == 0 {
		goto ar
	}
	cH = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	p = cH
as:
	if p != 0 {
		goto at
	}
	S = h
	T = 270
	U = o
	goto r
m:
	bs = m.G1
	Fn5720(m, bs+76212, 270, bs+1906)
	a = m.M
	F = 0
	G = o
	goto j
aq:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto au
	}
	cC = m.G20
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, a8, cD)
	a = m.M
	if cE == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a9 = Fn5723(m, aj)
	a = m.M
	if a9 == 0 {
		goto m
	}
	h = a9
	goto F
ar:
	cI = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	p = cI
	goto as
at:
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cK = m.G32
	if cJ == cK {
		goto av
	}
	w = h
	bg = b + 64 | 4
	q = 0
	bh = -2147483648
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	cL = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[124])))
	if r == 0 {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bi + 1
ax:
	bj = m.Env.PyObject_Vectorcall(m, w, bg, bh, r)
	a = m.M
	if q == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if bj != 0 {
		F = bj
		G = o
		goto j
	}
	goto m
av:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bc {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bc + 1
ay:
	bd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bd {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bd + 1
az:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	w = ak
	bg = b + 64
	q = al
	bh = 1
	goto aw
ad:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(bw <= 1073741823) {
		s = 0
		l = f
		t = k
		u = y
		v = L
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		s = 0
		l = f
		t = k
		u = y
		v = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = 0
	l = f
	t = k
	u = y
	v = L
	goto c
}
