//go:build !arm64 && !amd64

package p17

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p16"
	"unsafe"
)

func Fn984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn4370(m *base.Module, l0 int32) int32 {
	a := m.M
	var uO, b, uP, hC, uQ, uR, uS, hD, hE, fd, fQ, hF, hG, hH, hI, hJ int32
	var hK, fR, uT, uU, uV, uW, fS, hL, fT, hM, uX, hN, fU, uY, hO, uZ int32
	var hP, hQ, hR, hS, hT, hU, hV, fV, X, dG, hW, hX, fW, u0, u1, cJ int32
	var fe, bH, u2, u3, hY, hZ, u4, h0, h1, fX, dH, u5, u6, fY, ff, fZ int32
	var f0, fg, fh, f1, f2, fi, f3, u7, u8, h2, h3, fj, u9, fk, h4, h5 int32
	var va, h6, h7, f4, fl, h8, vb, h9, ia, f5, f6, ib, ic, id, ie, ig int32
	var f7, fm, fn, vc, vd, ve, ih, vf, ii, vg, ij, vh, ik, vi, il, dI int32
	var im, in, io, ip, vj, vk, f8, vl, vm, vn, iq, ir, is, it, iu, iv int32
	var iw, vo, vp, f9, vq, ix, vr, vs, vt, vu, vv, ga, vw, vx, vy, vz int32
	var gb, vA, vB, iy, vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM, vN int32
	var bI, dJ, vO, vP, cK, iz, vQ, vR, vS, iA, iB, dK, vT, vU, cL, iC int32
	var vV, vW, vX, iD, iE, gc, vY, vZ, gd, v0, aE, iF, iG, fo, iH, cM int32
	var iI, v1, v2, v3, iJ, iK, cN, iL, v4, v5, v6, iM, iN, iO, iP, iQ int32
	var v7, ge, v8, bJ, iR, v9, iS, cO, iT, wa, wb, wc, iU, iV, iW, iX int32
	var gf, wd, we, gg, wf, aF, iY, iZ, fp, i0, cP, i1, wg, wh, wi, i2 int32
	var i3, cQ, i4, wj, wk, wl, i5, i6, i7, i8, i9, wm, gh, wn, bK, ja int32
	var wo, jb, cR, jc, wp, wq, wr, jd, je, jf, jg, jh, ws, gi, wt, bL int32
	var ji, wu, jj, cS, jk, wv, ww, wx, jl, jm, jn, jo, fq, wy, wz, wA int32
	var gj, wB, Y, gk, jp, jq, cT, jr, cU, js, wC, wD, wE, jt, ju, cV int32
	var jv, wF, wG, wH, jw, jx, cW, jy, wI, wJ, wK, jz, jA, jB, jC, fr int32
	var wL, wM, wN, jD, wO, aG, jE, jF, fs, jG, cX, jH, wP, wQ, wR, jI int32
	var jJ, cY, jK, wS, wT, wU, jL, jM, jN, jO, gl, wV, wW, aH, jP, jQ int32
	var ft, jR, cZ, jS, wX, wY, wZ, jT, jU, c0, jV, w0, w1, w2, jW, jX int32
	var jY, jZ, fu, w3, w4, w5, Z, gm, j0, j1, c1, j2, c2, j3, w6, w7 int32
	var w8, j4, j5, c3, j6, w9, xa, xb, j7, j8, c4, j9, xc, xd, xe, ka int32
	var kb, kc, kd, xf, xg, bi, xh, ke, xi, kf, xj, xk, bM, kg, kh, gn int32
	var xl, xm, xn, ki, kj, kk, kl, km, xo, gp, xp, bN, xq, kn, c5, ko int32
	var xr, xs, xt, kp, kq, kr, ks, kt, xu, gq, xv, bO, xw, ku, c6, kv int32
	var xx, xy, xz, kw, kx, ky, kz, kA, xA, xB, bj, xC, kB, xD, kC, xE int32
	var xF, bP, kD, kE, kF, kG, xG, xH, xI, kH, kI, kJ, fv, xJ, xK, xL int32
	var gr, xM, aa, gs, kK, kL, c7, kM, c8, kN, xN, xO, xP, kO, kP, c9 int32
	var kQ, xQ, xR, xS, kR, kS, da, kT, xT, xU, xV, kU, kV, kW, kX, fw int32
	var xW, xX, xY, gt, xZ, ab, gu, kY, kZ, db, k0, dc, k1, x0, x1, x2 int32
	var k2, k3, dd, k4, x3, x4, x5, k5, k6, de, k7, x6, x7, x8, k8, k9 int32
	var la, lb, lc, ld, x9, ya, dL, yb, yc, df, le, lf, lg, lh, yd, ye int32
	var yf, li, lj, yg, yh, dg, gv, yi, lk, yj, bQ, ll, dh, lm, ln, lo int32
	var lp, lq, fx, lr, ls, yk, yl, ym, lt, lu, yn, yo, bR, yp, yq, di int32
	var gw, yr, lv, ys, bS, lw, dj, lx, ly, lz, lA, lB, lC, lD, lE, lF int32
	var lG, lH, lI, yt, yu, yv, lJ, lK, lL, yw, yx, dM, yy, yz, dk, lM int32
	var lN, gx, lO, yA, yB, yC, lP, lQ, yD, yE, dl, yF, yG, dm, lR, lS int32
	var y, lT, lU, lV, lW, fy, x, gy, lX, lY, K, gz, lZ, l1, yH, z int32
	var l2, yI, yJ, l3, l4, al, l5, l6, gA, l7, yK, yL, yM, l8, l9, yN int32
	var yO, yP, dN, ma, yQ, yR, yS, yT, aI, yU, yV, gB, mb, dO, yW, yX int32
	var yY, mc, yZ, y0, md, me, mf, mg, y1, y2, bT, mh, y3, mi, mj, y4 int32
	var y5, y6, mk, ml, mm, mn, mo, mp, mq, mr, ms, y7, y8, dP, dn, mt int32
	var mu, mv, mw, y9, za, zb, mx, my, fz, zc, mz, zd, ze, d, zf, zg int32
	var mA, mB, mC, zh, zi, mD, gC, L, mE, fA, mF, zj, zk, zl, mG, mH int32
	var zm, zn, zo, mI, zp, zq, zr, dQ, zs, zt, zu, zv, T, zw, gD, zx int32
	var zy, mJ, zz, zA, bk, zB, mK, zC, mL, zD, zE, gE, mM, mN, zF, zG int32
	var dR, mO, zH, zI, zJ, mP, mQ, fB, am, mR, zK, zL, zM, mS, zN, zO int32
	var zP, dS, mT, zQ, zR, zS, zT, aJ, zU, zV, gF, mU, dT, zW, zX, zY int32
	var mV, zZ, z0, mW, mX, mY, mZ, aS, m0, m1, m2, z1, z2, z3, gG, dU int32
	var z4, z5, z6, z7, bU, z8, dV, m3, z9, Aa, bV, m4, m5, Ab, Ac, Ad int32
	var m6, Ae, Af, m7, m8, m9, na, Ag, Ah, nb, Ai, Aj, nc, bl, Ak, nd int32
	var Al, ne, Am, An, aK, nf, ng, fC, an, nh, ni, Ao, Ap, Aq, nj, nk int32
	var Ar, As, At, gH, dW, Au, Av, Aw, Ax, bW, Ay, dX, bX, nl, nm, nn int32
	var no, Az, AA, AB, np, AC, AD, nq, nr, ns, nt, gI, bm, nu, nv, AE int32
	var AF, AG, gJ, dY, AH, AI, AJ, AK, bY, AL, dZ, nw, AM, AN, bZ, nx int32
	var ny, AO, AP, AQ, nz, AR, AS, nA, nB, nC, nD, aT, nE, nF, nG, AT int32
	var AU, AV, gK, d0, AW, AX, AY, AZ, b0, A0, d1, nH, A1, A2, b1, nI int32
	var nJ, A3, A4, A5, nK, A6, A7, nL, nM, nN, nO, aU, nP, nQ, nR, A8 int32
	var A9, Ba, gL, d2, Bb, Bc, Bd, Be, b2, Bf, d3, nS, Bg, Bh, b3, nT int32
	var nU, Bi, Bj, Bk, nV, Bl, Bm, nW, nX, nY, nZ, Bn, Bo, n0, Bp, Bq int32
	var n1, bn, Br, n2, Bs, n3, Bt, Bu, bo, n4, n5, n6, n7, aV, n8, n9 int32
	var Bv, Bw, Bx, oa, ob, By, Bz, BA, gM, d4, BB, BC, BD, BE, b4, BF int32
	var d5, b5, oc, od, oe, of, BG, BH, BI, og, BJ, BK, oh, oi, oj, ok int32
	var aW, ol, om, on, BL, BM, BN, gN, d6, BO, BP, BQ, BR, aX, BS, d7 int32
	var BT, BU, BV, oo, BW, BX, op, oq, or, os, N, ot, d8, ou, BY, BZ int32
	var B0, ov, ow, B1, B2, B3, ox, oy, B4, B5, B6, oz, oA, B7, B8, B9 int32
	var oB, d9, Ca, Cb, Cc, Cd, aY, Ce, ea, Cf, Cg, Ch, oC, Ci, Cj, oD int32
	var oE, oF, oG, oH, Ck, Cl, Cm, b6, Cn, oI, oJ, Co, Cp, Cq, oK, oL int32
	var oM, oN, Cr, Cs, b7, oO, ao, gO, oP, oQ, Ct, Cu, Cv, oR, oS, Cw int32
	var Cx, Cy, oT, oU, Cz, CA, CB, oV, oW, CC, CD, CE, gP, eb, CF, CG int32
	var CH, CI, bp, CJ, CK, gQ, oX, ec, do, oY, oZ, o0, o1, o2, o3, CL int32
	var CM, CN, o4, o5, CO, CP, bq, gR, ae, o6, o7, CQ, CR, CS, o8, o9 int32
	var CT, CU, CV, pa, pb, CW, CX, CY, pc, pd, CZ, C0, C1, pe, ed, C2 int32
	var C3, C4, C5, br, fD, C6, C7, gS, pf, ee, dp, pg, ph, pi, pj, pk int32
	var pl, C8, C9, Da, pm, pn, ac, po, fE, pp, Db, Dc, Dd, pq, pr, De int32
	var Df, Dg, ps, pt, Dh, Di, Dj, gT, ef, Dk, Dl, Dm, Dn, aZ, Do, Dp int32
	var gU, pu, eg, pv, pw, Dq, Dr, Ds, px, py, ad, pz, fF, pA, Dt, Du int32
	var Dv, pB, pC, Dw, Dx, Dy, pD, pE, Dz, DA, DB, gV, eh, DC, DD, DE int32
	var DF, a0, DG, DH, gW, pF, ei, pG, pH, DI, DJ, DK, pI, pJ, a1, pK int32
	var pL, pM, DL, DM, DN, gX, ej, DO, DP, DQ, DR, bs, DS, ek, pN, pO int32
	var DT, DU, DV, pP, pQ, a2, pR, pS, pT, DW, DX, DY, gY, el, DZ, D0 int32
	var D1, D2, bt, D3, em, gZ, pU, D4, D5, D6, pV, pW, D7, D8, a3, D9 int32
	var Ea, b8, g0, pX, Eb, Ec, dq, dr, pY, pZ, p0, p1, ds, p2, p3, p4 int32
	var p5, A, p6, p7, p8, p9, g1, e, qa, qb, qc, g2, f, g3, qd, Ed int32
	var Ee, c, qe, Ef, Eg, qf, qg, dt, ap, qh, qi, Eh, Ei, Ej, qj, qk int32
	var Ek, El, Em, En, Eo, Ep, ql, Eq, Er, qm, qn, qo, qp, Es, Et, du int32
	var B, qq, qr, qs, v, qt, qu, qv, w, fG, Eu, Ev, Ew, Ex, i, Ey int32
	var Ez, qw, qx, EA, EB, en, b9, qy, qz, EC, ED, EE, qA, EF, EG, qB int32
	var qC, qD, qE, EH, EI, eo, ca, qF, qG, EJ, EK, EL, qH, EM, EN, qI int32
	var qJ, qK, qL, EO, EP, ep, cb, qM, qN, EQ, ER, ES, qO, ET, EU, qP int32
	var qQ, qR, qS, EV, EW, eq, cc, qT, qU, EX, EY, EZ, qV, E0, E1, qW int32
	var qX, qY, qZ, E2, E3, er, cd, q0, q1, E4, E5, E6, q2, E7, E8, q3 int32
	var q4, q5, E9, Fa, bu, Fb, Fc, Fd, Fe, q6, Ff, Fg, q7, q8, q9, ra int32
	var rb, rc, rd, re, rf, Fh, Fi, rg, rh, ri, Fj, Fk, rj, g4, aq, rk int32
	var rl, Fl, Fm, Fn, rm, rn, Fo, Fp, Fq, ro, rp, Fr, Fs, Ft, rq, rr int32
	var Fu, Fv, Fw, g5, es, Fx, Fy, Fz, FA, aL, FB, FC, g6, rs, et, FD int32
	var FE, FF, rt, FG, FH, ru, rv, rw, rx, bv, ry, rz, FI, FJ, FK, eu int32
	var FL, FM, FN, FO, a4, FP, ev, FQ, FR, FS, rA, FT, FU, rB, rC, rD int32
	var rE, rF, bw, rG, rH, FV, FW, FX, g7, ew, FY, FZ, F0, F1, a5, F2 int32
	var ex, F3, F4, F5, rI, F6, F7, rJ, rK, rL, rM, bx, rN, rO, F8, F9 int32
	var Ga, g8, ey, Gb, Gc, Gd, Ge, ce, Gf, ez, rP, Gg, Gh, cf, rQ, rR int32
	var Gi, Gj, Gk, rS, Gl, Gm, rT, rU, rV, rW, by, rX, rY, Gn, Go, Gp int32
	var g9, eA, Gq, Gr, Gs, Gt, cg, Gu, eB, rZ, Gv, Gw, ch, r0, r1, Gx int32
	var Gy, Gz, r2, GA, GB, r3, r4, r5, r6, bz, r7, r8, GC, GD, GE, ha int32
	var eC, GF, GG, GH, GI, ci, GJ, eD, r9, GK, GL, cj, sa, sb, GM, GN int32
	var GO, sc, GP, GQ, sd, se, sf, sg, bA, sh, si, GR, GS, GT, hb, eE int32
	var GU, GV, GW, GX, ck, GY, eF, sj, GZ, G4, cl, sk, sl, G5, Ha, Hb int32
	var sm, Hc, Hd, sn, so, sp, sq, bB, sr, ss, He, Hf, Hg, hc, eG, Hh int32
	var Hi, Hj, Hk, cm, Hl, eH, st, Hm, Hn, cn, su, sv, Ho, Hp, Hq, sw int32
	var Hr, Hs, sx, sy, sz, sA, bC, sB, sC, Ht, Hu, Hv, hd, eI, Hw, Hx int32
	var Hy, Hz, co, HA, eJ, sD, HB, HC, cp, sE, sF, HD, HE, HF, sG, HG int32
	var HH, sH, sI, sJ, sK, bD, sL, sM, HI, HJ, HK, eK, HL, HM, HN, HO int32
	var a6, HP, eL, HQ, HR, HS, sN, HT, HU, sO, sP, sQ, sR, sS, bE, sT int32
	var sU, HV, HW, HX, he, eM, HY, HZ, H0, H1, a7, H2, eN, H3, H4, H5 int32
	var sV, H6, H7, sW, sX, sY, sZ, bF, s0, s1, H8, H9, Ia, hf, eO, Ib int32
	var Ic, Id, Ie, a8, If, eP, Ig, Ih, Ii, s2, Ij, Ik, s3, s4, s5, s6 int32
	var s7, s8, Il, Im, bG, hg, In, Io, Ip, eQ, s9, dv, ta, tb, tc, td int32
	var Iq, Ir, Is, te, tf, tg, th, ti, tj, tk, tl, tm, tn, dw, to, tp int32
	var It, Iu, Iv, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB, a9 int32
	var ba, bb, tC, eR, dx, dy, dz, tD, tE, tF, tG, tH, tI, tJ, tK, tL int32
	var hh, fH, fI, eS, hi, tM, fJ, fK, fL, tN, cq, cr, cs, ct, ar, as int32
	var at, au, av, tO, tP, tQ, tR, tS, O, P, Q, R, S, hj, hk, hl int32
	var hm, tT, tU, s, t, u, tV, aM, aN, aO, tW, fM, fN, fO, tX, tY int32
	var tZ, t0, t1, t2, hn, af, ag, ah, ai, aj, ak, t3, ho, hp, hq, hr int32
	var hs, t4, t5, t6, ht, aw, ax, ay, az, aP, aQ, aR, aA, aB, aC, aD int32
	var t7, C, D, hu, hv, hw, hx, t8, t9, ua, ub, uc, ud, ue, uf, ug int32
	var uh, ui, uj, U, V, W, uk, ul, um, un, uo, E, F, G, H, I int32
	var J, up, j, k, l, n, o, p, q, r, uq, ur, eT, eU, eV, eW int32
	var eX, eY, eZ, cu, cv, cw, cx, cy, cz, cA, us, ut, dA, dB, dC, dD int32
	var dE, dF, bc, bd, be, bf, bg, bh, uu, uv, e0, e1, e2, e3, e4, cB int32
	var cC, cD, cE, cF, uw, ux, e5, e6, e7, e8, e9, fa, fb, fc, uy, uz int32
	var cG, cH, cI, uA, uB, uC, uD, uE, Iw, Ix, Iy, hy, hz, uF, uG, uH int32
	var uI, g, h, Iz, uJ, IA, IB, hA, uK, fP, IC, uL, uM, ID, IE, IF int32
	var IG, IH, II, uN, hB int32
	var IJ, IK int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = uX, yU, y3, zw, zU, z8, Ay, AL, A0, Bf, BF, BS, Ce, Cn, CJ, C6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Do, DG, DS, D3, Fb, FB, FP, F2, Gf, Gu, GJ, GY, Hl, HA, HP, H2
	_, _ = If, In
	uO = m.G0
	b = uO - 256
	m.G0 = b
	uP = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[0])))
	if hC == 0 {
		goto dk
	}
	if hC != l0 {
		goto dl
	}
	hB = 0
ap:
	m.G0 = b + 256
	return hB
dk:
	hD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hD {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hD + 1
dm:
	hE = m.G1
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[0]))) = l0
	fd = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[1]))) = fd
	fQ = 0
	if fd != 0 {
		goto dn
	}
	g = fQ
	h = 1
a:
	Iz = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(Iz)+uint32(_consts[0])))
	if uJ == 0 {
		goto do
	}
	IA = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[1])))
	if g^1|base.B2i32(IB == 0) != 0 {
		fP = uJ
		goto dp
	}
	hA = m.G1
	Fn4395(m, hA+26528, h, hA+1687)
	a = m.M
	uK = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[0])))
	if uK == 0 {
		goto o
	}
	fP = uK
dp:
	IC = m.G1
	*(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[0]))) = 0
	uL = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < uL {
		goto o
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = uM
	if uM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
o:
	IH = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[0])))
	if II != 0 {
		goto dq
	}
	uN = -1
dr:
	hB = uN
	goto ap
dl:
	uQ = m.G1
	uR = m.G6
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	m.Env.PyErr_SetString(m, uS, uQ+121333)
	a = m.M
	hB = -1
	goto ap
dn:
	hF = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < hF {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = hF + 1
ds:
	hG = m.G1
	hH = m.Env.PyImport_AddModuleRef(m, hG+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[2]))) = hH
	if hH == 0 {
		g = fQ
		h = 1
		goto a
	}
	hI = m.G1
	hJ = m.Env.PyImport_AddModuleRef(m, hI+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[3]))) = hJ
	if hJ == 0 {
		g = fQ
		h = 1
		goto a
	}
	hK = 0
	fR = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[0])))
	uU = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[2])))
	uV = m.Env.PyObject_SetAttrString(m, uT, fR+106005, uU)
	a = m.M
	if !(hK <= uV) {
		g = hK
		h = 1
		goto a
	}
	uW = m.G7
	fS = *(*int32)(unsafe.Add(a, uint32(uW)))
	if fS&-65536 == 51314688 {
		goto dt
	}
	hL = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(fS) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(fS)>>(uint(hL)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	fT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fT + 26533
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fT + 61814
	hM = b + 48
	uX = m.Env.PyOS_snprintf(m, hM, int32(200), fT+92658, b+hL)
	a = m.M
	hN = 1
	fU = 0
	uY = m.Env.PyErr_WarnEx(m, fU, hM, hN)
	a = m.M
	if uY < fU {
		g = fU
		h = hN
		goto a
	}
dt:
	hO = 0
	uZ = m.G1
	hP = m.Env.PyTuple_New(m, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[4]))) = hP
	if hP == 0 {
		g = hO
		h = 1
		goto a
	}
	hQ = 0
	hR = m.G1
	hS = m.Env.PyBytes_FromStringAndSize(m, hR+125401, hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[5]))) = hS
	if hS == 0 {
		g = hQ
		h = 1
		goto a
	}
	hT = 0
	hU = m.G1
	hV = m.Env.PyUnicode_FromStringAndSize(m, hU+125401, hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[6]))) = hV
	if hV == 0 {
		g = hT
		h = 1
		goto a
	}
	fV = 0
	X = m.Env.PyBytes_FromStringAndSize(m, fV, int32(4297))
	a = m.M
	if X == fV {
		g = fV
		h = 1
		goto a
	}
	dG = X + 16
	hW = 0
	hX = hW
	fW = hW
du:
	u0 = m.G1
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(u0+343248+fW))))
	cJ = hX
	fe = u1 | 65280
	bH = fW + 1
dv:
	if fe&1 == 0 {
		goto dw
	}
	u2 = m.G1
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(u2+343248+bH))))
	*(*uint8)(unsafe.Add(a, uint32(dG+cJ))) = uint8(u3)
	hY = 1
	fg = cJ + hY
	fh = bH + hY
dx:
	if 4297 <= uint32(fg) {
		goto dy
	}
	if fe&512 == 0 {
		hX = fg
		fW = fh
		goto du
	}
	cJ = fg
	fe = int32(uint32(fe) >> 1)
	bH = fh
	goto dv
dy:
	if fh != 2647 {
		goto dz
	}
	f1 = 0
	f2 = f1
	fi = f1
	f3 = f1
dA:
	u7 = m.G1
	u8 = int32(*(*uint16)(unsafe.Add(a, uint32(u7+342320+fi))))
	h2 = u8 & 511
	h3 = 0
	fj = m.Env.PyUnicode_DecodeUTF8(m, dG+f2, h2, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fj
	if fj == h3 {
		fk = fj
		goto aq
	}
	if uint32(f3) < 33 {
		fk = fj
		goto aq
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fk = u9
aq:
	if fk != 0 {
		goto dB
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < h4 {
		goto ar
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = h5
	if h5 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ar:
	g = 0
	h = 1
	goto a
dw:
	hZ = bH + 2
	u4 = m.G1
	h0 = u4 + 343248 + bH
	h1 = int32(*(*int8)(unsafe.Add(a, uint32(h0))))
	fX = h1 & 255
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(h0+1))))
	if h1 <= -1 {
		goto dC
	}
	fY = hZ
	ff = dH
	fZ = fX
as:
	f0 = ff + 3
	if f0 == 0 {
		goto dD
	}
	base.MemoryCopy(m, dG+cJ, dG+(cJ-(fZ+ff))+-3, f0)
dD:
	fg = f0 + cJ
	fh = fY
	goto dx
dC:
	if !(base.I32_extend8_s(dH) < 0) {
		fY = hZ
		ff = dH & 31
		fZ = dH<<2&384 + fX
		goto as
	}
	u5 = m.G1
	u6 = int32(*(*uint8)(unsafe.Add(a, uint32(u5+343248+bH+2))))
	fY = bH + 3
	ff = u6
	fZ = dH<<7&16256 + fX
	goto as
at:
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	g = uH
	h = uI
	goto a
dz:
	Iw = m.G1
	Ix = m.G6
	Iy = *(*int32)(unsafe.Add(a, uint32(Ix)))
	m.Env.PyErr_SetString(m, Iy, Iw+90949)
	a = m.M
	hy = 1
	hz = 0
	uF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < uF {
		g = hz
		h = hy
		goto a
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = uG
	if uG != 0 {
		g = hz
		h = hy
		goto a
	}
	uH = hz
	uI = hy
	goto at
dE:
	f4 = h6
	fl = -116
dF:
	h8 = m.G1
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(h8+343120+fl+116))))
	h9 = vb & 127
	ia = m.Env.PyBytes_FromStringAndSize(m, dG+f4, h9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h8+948964+fl+1204))) = ia
	if ia != 0 {
		goto dG
	}
	f5 = 1
	f6 = 0
	ib = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ib {
		g = f6
		h = f5
		goto a
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ic
	if ic == 0 {
		uH = f6
		uI = f5
		goto at
	}
	g = f6
	h = f5
	goto a
dB:
	va = m.G1
	*(*int32)(unsafe.Add(a, uint32(va+948964+fi+300))) = fk
	h6 = f2 + h2
	h7 = f3 + 1
	if h7 != 197 {
		f2 = h6
		fi = fi + 4
		f3 = h7
		goto dA
	}
	goto dE
dH:
	ie = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ie {
		goto au
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ig
	if ig != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
au:
	f7 = 300
dI:
	fm = 1
	fn = 0
	vc = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(vc+948964+f7)))
	ve = m.Env.PyObject_Hash(m, vd)
	a = m.M
	if ve == -1 {
		g = fn
		h = fm
		goto a
	}
	ih = f7 + 4
	if ih != 1204 {
		f7 = ih
		goto dI
	}
	vf = m.G1
	ii = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[7]))) = ii
	if ii == 0 {
		g = fn
		h = fm
		goto a
	}
	vg = m.G1
	ij = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[8]))) = ij
	if ij == 0 {
		g = fn
		h = fm
		goto a
	}
	vh = m.G1
	ik = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[9]))) = ik
	if ik == 0 {
		g = fn
		h = fm
		goto a
	}
	vi = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = vi
	il = 1
	dI = m.Env.PyTuple_Pack(m, il, b)
	a = m.M
	if dI == 0 {
		goto dJ
	}
	im = m.G1
	in = Fn4371(m, 0, im+733472, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[10]))) = in
	io = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < io {
		f8 = in
		goto dK
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = ip
	if ip != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
dL:
	vj = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[10])))
	f8 = vk
dK:
	if f8 != 0 {
		iq = f8
		goto av
	}
dJ:
	vl = m.Env.PyErr_Occurred(m)
	a = m.M
	if vl == 0 {
		goto dM
	}
	g = il
	h = 1
	goto a
dG:
	id = fl + 4
	if id != 0 {
		f4 = f4 + h9
		fl = id
		goto dF
	}
	goto dH
av:
	ir = m.G1
	is = 0
	it = Fn4371(m, iq, ir+733560, is)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[11]))) = it
	if it == is {
		goto dN
	}
	iu = m.G1
	iv = 0
	iw = Fn4371(m, iv, iu+733580, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[12]))) = iw
	if iw != 0 {
		goto dO
	}
dN:
	vo = m.Env.PyErr_Occurred(m)
	a = m.M
	if vo != 0 {
		goto d
	}
dO:
	vp = m.Env.PyErr_Occurred(m)
	a = m.M
	if vp != 0 {
		goto d
	}
	f9 = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[10])))
	ix = Fn4371(m, vq, f9+734160, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[13]))) = ix
	if ix != 0 {
		goto dP
	}
	vr = m.Env.PyErr_Occurred(m)
	a = m.M
	if vr != 0 {
		goto d
	}
dP:
	vs = m.Env.PyErr_Occurred(m)
	a = m.M
	if vs != 0 {
		goto d
	}
	vt = m.Env.PyErr_Occurred(m)
	a = m.M
	if vt != 0 {
		goto d
	}
	vu = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[14])))
	if vv == 0 {
		goto dQ
	}
	ga = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[0])))
	vx = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[15])))
	vy = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[16])))
	vz = m.Env.PyObject_SetAttr(m, vw, vx, vy)
	a = m.M
	if vz < 0 {
		goto d
	}
dQ:
	gb = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if gb == 0 {
		goto d
	}
	vA = m.G1
	vB = m.Env.PyDict_GetItemString(m, gb, vA+26533)
	a = m.M
	if vB != 0 {
		goto dR
	}
	iy = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[0])))
	vD = m.Env.PyDict_SetItemString(m, gb, iy+26533, vC)
	a = m.M
	if vD < 0 {
		goto d
	}
dR:
	vE = Fn4372(m)
	a = m.M
	if vE < 0 {
		goto d
	}
	vF = Fn4373(m)
	a = m.M
	if vF < 0 {
		goto d
	}
	vG = Fn4374(m)
	a = m.M
	if vG < 0 {
		goto d
	}
	vH = Fn4375(m)
	a = m.M
	if vH < 0 {
		goto d
	}
	vI = Fn4376(m)
	a = m.M
	if vI < 0 {
		goto d
	}
	vJ = Fn4377(m)
	a = m.M
	if vJ < 0 {
		goto d
	}
	vK = Fn4378(m)
	a = m.M
	if vK < 0 {
		goto d
	}
	vL = Fn4379(m)
	a = m.M
	if vL < 0 {
		goto d
	}
	vM = Fn4380(m)
	a = m.M
	if vM < 0 {
		goto d
	}
	vN = Fn4381(m)
	a = m.M
	if vN < 0 {
		goto d
	}
	bI = 1
	dJ = 0
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[17])))
	cK = Fn4382(m, vP, dJ, dJ, dJ, dJ)
	a = m.M
	if cK != 0 {
		goto dS
	}
	g = bI
	h = 3
	goto a
dM:
	vm = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[10])))
	iq = vn
	goto av
d:
	uE = 1
	g = uE
	h = uE
	goto a
dS:
	iz = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[1])))
	vR = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[17])))
	vS = m.Env.PyDict_SetItem(m, vQ, vR, cK)
	a = m.M
	if 0 <= vS {
		goto dT
	}
	U = cK
	V = 3
	W = dJ
h:
	uk = U
	ul = V
	um = W
	un = 0
dU:
	uo = 0
	E = uk
	F = ul
	G = um
	H = uo
	I = uo
	J = un
f:
	up = 0
	j = E
	k = F
	l = up
	n = G
	o = H
	p = up
	q = I
	r = J
c:
	uq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < uq {
		eT = k
		eU = l
		eV = n
		eW = o
		eX = p
		eY = q
		eZ = r
		goto D
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ur
	if ur != 0 {
		eT = k
		eU = l
		eV = n
		eW = o
		eX = p
		eY = q
		eZ = r
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	eT = k
	eU = l
	eV = n
	eW = o
	eX = p
	eY = q
	eZ = r
D:
	if eX == 0 {
		dA = eT
		dB = eU
		dC = eV
		dD = eW
		dE = eY
		dF = eZ
		goto x
	}
	cu = eT
	cv = eU
	cw = eV
	cx = eW
	cy = eX
	cz = eY
	cA = eZ
y:
	us = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < us {
		dA = cu
		dB = cv
		dC = cw
		dD = cx
		dE = cz
		dF = cA
		goto x
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ut
	if ut != 0 {
		dA = cu
		dB = cv
		dC = cw
		dD = cx
		dE = cz
		dF = cA
		goto x
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	dA = cu
	dB = cv
	dC = cw
	dD = cx
	dE = cz
	dF = cA
x:
	if dB == 0 {
		e0 = dA
		e1 = dC
		e2 = dD
		e3 = dE
		e4 = dF
		goto E
	}
	bc = dA
	bd = dB
	be = dC
	bf = dD
	bg = dE
	bh = dF
r:
	uu = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < uu {
		e0 = bc
		e1 = be
		e2 = bf
		e3 = bg
		e4 = bh
		goto E
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = uv
	if uv != 0 {
		e0 = bc
		e1 = be
		e2 = bf
		e3 = bg
		e4 = bh
		goto E
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	e0 = bc
	e1 = be
	e2 = bf
	e3 = bg
	e4 = bh
E:
	if e2 == 0 {
		e5 = e0
		e6 = e1
		e7 = e3
		e8 = e4
		goto F
	}
	cB = e0
	cC = e1
	cD = e2
	cE = e3
	cF = e4
z:
	uw = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < uw {
		e5 = cB
		e6 = cC
		e7 = cE
		e8 = cF
		goto F
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = ux
	if ux != 0 {
		e5 = cB
		e6 = cC
		e7 = cE
		e8 = cF
		goto F
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	e5 = cB
	e6 = cC
	e7 = cE
	e8 = cF
F:
	if e7 == 0 {
		cG = e5
		cH = e6
		cI = e8
		goto G
	}
	e9 = e5
	fa = e6
	fb = e7
	fc = e8
aw:
	uy = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < uy {
		cG = e9
		cH = fa
		cI = fc
		goto G
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = uz
	if uz != 0 {
		cG = e9
		cH = fa
		cI = fc
		goto G
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
	cG = e9
	cH = fa
	cI = fc
G:
	if cI == 0 {
		goto H
	}
	uA = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < uA {
		goto H
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = uB
	if uB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
H:
	if cH == 0 {
		g = bI
		h = cG
		goto a
	}
	uC = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < uC {
		g = bI
		h = cG
		goto a
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = uD
	if uD != 0 {
		g = bI
		h = cG
		goto a
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	g = bI
	h = cG
	goto a
dT:
	iA = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < iA {
		goto ax
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = iB
	if iB != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ax:
	dK = 0
	vT = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[18])))
	cL = Fn4382(m, vU, dK, dK, dK, dK)
	a = m.M
	if cL == 0 {
		g = bI
		h = 4
		goto a
	}
	iC = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[1])))
	vW = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[18])))
	vX = m.Env.PyDict_SetItem(m, vV, vW, cL)
	a = m.M
	if !(0 <= vX) {
		U = cL
		V = 4
		W = dK
		goto h
	}
	iD = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < iD {
		goto ay
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = iE
	if iE != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ay:
	gc = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vY
	vZ = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vZ
	gd = 0
	v0 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[21])))
	aE = Fn4382(m, v0, b+48, 2, gd, gd)
	a = m.M
	if aE == 0 {
		g = bI
		h = 5
		goto a
	}
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[20])))
	fo = 5
	iH = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[19])))
	cM = Fn4383(m, aE, iH)
	a = m.M
	if cM == 0 {
		U = aE
		V = fo
		W = gd
		goto h
	}
	iI = 0
	v1 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[1])))
	v3 = m.Env.PyDict_SetItem(m, v2, iH, cM)
	a = m.M
	if v3 < iI {
		hu = aE
		hv = fo
		hw = iI
		hx = cM
		goto I
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < iJ {
		goto az
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = iK
	if iK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
az:
	cN = Fn4383(m, aE, iG)
	a = m.M
	if cN == 0 {
		C = aE
		D = fo
		goto e
	}
	iL = 0
	v4 = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[1])))
	v6 = m.Env.PyDict_SetItem(m, v5, iG, cN)
	a = m.M
	if v6 < iL {
		aA = aE
		aB = fo
		aC = cN
		aD = iL
		goto j
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < iM {
		goto aA
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = iN
	if iN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aA:
	iO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iO {
		goto aB
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iP
	if iP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aB:
	iQ = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v7
	ge = 0
	v8 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[23])))
	bJ = Fn4382(m, v8, b+48, 1, ge, ge)
	a = m.M
	if bJ != 0 {
		goto dV
	}
	g = 1
	h = 9
	goto a
aC:
	uj = 0
	j = ud
	k = ue
	l = uj
	n = uf
	o = uj
	p = ug
	q = uh
	r = ui
	goto c
aD:
	ud = t8
	ue = t9
	uf = ua
	ug = ub
	uh = 0
	ui = uc
	goto aC
I:
	t8 = hu
	t9 = hv
	ua = hw
	ub = hx
	uc = 0
	goto aD
e:
	U = C
	V = D
	W = 0
	goto h
j:
	t7 = 0
	ud = aA
	ue = aB
	uf = t7
	ug = aC
	uh = aD
	ui = t7
	goto aC
dV:
	iR = 9
	v9 = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[22])))
	cO = Fn4383(m, bJ, iS)
	a = m.M
	if cO == 0 {
		U = bJ
		V = iR
		W = ge
		goto h
	}
	iT = 0
	wa = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[1])))
	wc = m.Env.PyDict_SetItem(m, wb, iS, cO)
	a = m.M
	if wc < iT {
		aA = bJ
		aB = iR
		aC = cO
		aD = iT
		goto j
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < iU {
		goto aE
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = iV
	if iV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aE:
	iW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < iW {
		goto aF
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = iX
	if iX != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aF:
	gf = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wd
	we = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = we
	gg = 0
	wf = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[26])))
	aF = Fn4382(m, wf, b+48, 2, gg, gg)
	a = m.M
	if aF == 0 {
		g = 1
		h = 10
		goto a
	}
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[25])))
	fp = 10
	i0 = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[24])))
	cP = Fn4383(m, aF, i0)
	a = m.M
	if cP == 0 {
		aP = aF
		aQ = fp
		aR = gg
		goto l
	}
	i1 = 0
	wg = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[1])))
	wi = m.Env.PyDict_SetItem(m, wh, i0, cP)
	a = m.M
	if wi < i1 {
		aw = aF
		ax = fp
		ay = cP
		az = i1
		goto k
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < i2 {
		goto aG
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = i3
	if i3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aG:
	cQ = Fn4383(m, aF, iZ)
	a = m.M
	if cQ == 0 {
		C = aF
		D = fp
		goto e
	}
	i4 = 0
	wj = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[1])))
	wl = m.Env.PyDict_SetItem(m, wk, iZ, cQ)
	a = m.M
	if wl < i4 {
		aA = aF
		aB = fp
		aC = cQ
		aD = i4
		goto j
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < i5 {
		goto aH
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = i6
	if i6 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
aH:
	i7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < i7 {
		goto aI
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = i8
	if i8 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aI:
	i9 = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wm
	gh = 0
	wn = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[28])))
	bK = Fn4382(m, wn, b+48, 1, gh, gh)
	a = m.M
	if bK != 0 {
		goto dW
	}
	g = 1
	h = 11
	goto a
l:
	uk = aP
	ul = aQ
	um = 0
	un = aR
	goto dU
k:
	t8 = aw
	t9 = ax
	ua = 0
	ub = ay
	uc = az
	goto aD
dW:
	ja = 11
	wo = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[27])))
	cR = Fn4383(m, bK, jb)
	a = m.M
	if cR == 0 {
		aP = bK
		aQ = ja
		aR = gh
		goto l
	}
	jc = 0
	wp = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[1])))
	wr = m.Env.PyDict_SetItem(m, wq, jb, cR)
	a = m.M
	if wr < jc {
		aA = bK
		aB = ja
		aC = cR
		aD = jc
		goto j
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < jd {
		goto aJ
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = je
	if je != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
aJ:
	jf = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jf {
		goto aK
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = jg
	if jg != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aK:
	jh = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ws
	gi = 0
	wt = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[30])))
	bL = Fn4382(m, wt, b+48, 1, gi, gi)
	a = m.M
	if bL == 0 {
		g = 1
		h = 12
		goto a
	}
	ji = 12
	wu = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[29])))
	cS = Fn4383(m, bL, jj)
	a = m.M
	if cS == 0 {
		aP = bL
		aQ = ji
		aR = gi
		goto l
	}
	jk = 0
	wv = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[1])))
	wx = m.Env.PyDict_SetItem(m, ww, jj, cS)
	a = m.M
	if wx < jk {
		aA = bL
		aB = ji
		aC = cS
		aD = jk
		goto j
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < jl {
		goto aL
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = jm
	if jm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
aL:
	jn = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jn {
		goto aM
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jo
	if jo != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aM:
	fq = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wy
	wz = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wz
	wA = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wA
	gj = 0
	wB = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[34])))
	Y = Fn4382(m, wB, b+48, 3, gj, gj)
	a = m.M
	if Y == 0 {
		g = 1
		h = 13
		goto a
	}
	gk = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[33])))
	jq = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[32])))
	cT = 13
	jr = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[31])))
	cU = Fn4383(m, Y, jr)
	a = m.M
	if cU == 0 {
		aP = Y
		aQ = cT
		aR = gj
		goto l
	}
	js = 0
	wC = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[1])))
	wE = m.Env.PyDict_SetItem(m, wD, jr, cU)
	a = m.M
	if wE < js {
		aw = Y
		ax = cT
		ay = cU
		az = js
		goto k
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < jt {
		goto aN
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = ju
	if ju != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aN:
	cV = Fn4383(m, Y, jq)
	a = m.M
	if cV == 0 {
		C = Y
		D = cT
		goto e
	}
	jv = 0
	wF = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[1])))
	wH = m.Env.PyDict_SetItem(m, wG, jq, cV)
	a = m.M
	if wH < jv {
		aw = Y
		ax = cT
		ay = cV
		az = jv
		goto k
	}
	jw = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < jw {
		goto aO
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = jx
	if jx != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aO:
	cW = Fn4383(m, Y, jp)
	a = m.M
	if cW == 0 {
		C = Y
		D = cT
		goto e
	}
	jy = 0
	wI = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[1])))
	wK = m.Env.PyDict_SetItem(m, wJ, jp, cW)
	a = m.M
	if wK < jy {
		aA = Y
		aB = cT
		aC = cW
		aD = jy
		goto j
	}
	jz = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < jz {
		goto aP
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = jA
	if jA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aP:
	jB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jB {
		goto aQ
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jC
	if jC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aQ:
	fr = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wL
	wM = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wM
	wN = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[37])))
	jD = 2
	wO = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[38])))
	aG = Fn4382(m, wN, b+48, jD, wO, jD)
	a = m.M
	if aG == 0 {
		g = 1
		h = 15
		goto a
	}
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[36])))
	fs = 15
	jG = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[35])))
	cX = Fn4383(m, aG, jG)
	a = m.M
	if cX == 0 {
		C = aG
		D = fs
		goto e
	}
	jH = 0
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[1])))
	wR = m.Env.PyDict_SetItem(m, wQ, jG, cX)
	a = m.M
	if wR < jH {
		aw = aG
		ax = fs
		ay = cX
		az = jH
		goto k
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < jI {
		goto aR
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = jJ
	if jJ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aR:
	cY = Fn4383(m, aG, jF)
	a = m.M
	if cY == 0 {
		C = aG
		D = fs
		goto e
	}
	jK = 0
	wS = m.G1
	wT = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[1])))
	wU = m.Env.PyDict_SetItem(m, wT, jF, cY)
	a = m.M
	if wU < jK {
		aA = aG
		aB = fs
		aC = cY
		aD = jK
		goto j
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < jL {
		goto aS
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = jM
	if jM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aS:
	jN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jN {
		goto aT
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jO
	if jO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aT:
	gl = m.G1
	IJ = *(*int64)(unsafe.Add(a, uint32(gl)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = IJ
	wV = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[40])))
	wW = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[41])))
	aH = Fn4382(m, wV, b+48, 2, wW, 1)
	a = m.M
	if aH == 0 {
		g = 1
		h = 16
		goto a
	}
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[42])))
	ft = 16
	jR = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[39])))
	cZ = Fn4383(m, aH, jR)
	a = m.M
	if cZ == 0 {
		C = aH
		D = ft
		goto e
	}
	jS = 0
	wX = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[1])))
	wZ = m.Env.PyDict_SetItem(m, wY, jR, cZ)
	a = m.M
	if wZ < jS {
		aw = aH
		ax = ft
		ay = cZ
		az = jS
		goto k
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < jT {
		goto aU
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = jU
	if jU != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
aU:
	c0 = Fn4383(m, aH, jQ)
	a = m.M
	if c0 == 0 {
		C = aH
		D = ft
		goto e
	}
	jV = 0
	w0 = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[1])))
	w2 = m.Env.PyDict_SetItem(m, w1, jQ, c0)
	a = m.M
	if w2 < jV {
		aA = aH
		aB = ft
		aC = c0
		aD = jV
		goto j
	}
	jW = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < jW {
		goto aV
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = jX
	if jX != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aV:
	jY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jY {
		goto aW
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jZ
	if jZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aW:
	fu = m.G1
	IK = *(*int64)(unsafe.Add(a, uint32(fu)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = IK
	w3 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w3
	w4 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[45])))
	w5 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[46])))
	Z = Fn4382(m, w4, b+48, 3, w5, 1)
	a = m.M
	if Z == 0 {
		g = 1
		h = 17
		goto a
	}
	gm = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[44])))
	j1 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[47])))
	c1 = 17
	j2 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[43])))
	c2 = Fn4383(m, Z, j2)
	a = m.M
	if c2 == 0 {
		C = Z
		D = c1
		goto e
	}
	j3 = 0
	w6 = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[1])))
	w8 = m.Env.PyDict_SetItem(m, w7, j2, c2)
	a = m.M
	if w8 < j3 {
		aw = Z
		ax = c1
		ay = c2
		az = j3
		goto k
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < j4 {
		goto aX
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = j5
	if j5 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aX:
	c3 = Fn4383(m, Z, j1)
	a = m.M
	if c3 == 0 {
		C = Z
		D = c1
		goto e
	}
	j6 = 0
	w9 = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[1])))
	xb = m.Env.PyDict_SetItem(m, xa, j1, c3)
	a = m.M
	if xb < j6 {
		aw = Z
		ax = c1
		ay = c3
		az = j6
		goto k
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < j7 {
		goto aY
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = j8
	if j8 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aY:
	c4 = Fn4383(m, Z, j0)
	a = m.M
	if c4 == 0 {
		C = Z
		D = c1
		goto e
	}
	j9 = 0
	xc = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[1])))
	xe = m.Env.PyDict_SetItem(m, xd, j0, c4)
	a = m.M
	if xe < j9 {
		aA = Z
		aB = c1
		aC = c4
		aD = j9
		goto j
	}
	ka = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ka {
		goto aZ
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = kb
	if kb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
aZ:
	kc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kc {
		goto a0
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kd
	if kd != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a0:
	xf = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[18])))
	bi = Fn4384(m, xg)
	a = m.M
	if bi == 0 {
		g = 1
		h = 19
		goto a
	}
	xh = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[48])))
	xi = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(xi)+72))
	if kf == 0 {
		goto dX
	}
	xj = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, bi, ke)
	a = m.M
	bM = xj
dY:
	if bM != 0 {
		goto dZ
	}
	U = bi
	V = 19
	W = 0
	goto h
dX:
	xk = m.Env.PyObject_GetAttr(m, bi, ke)
	a = m.M
	bM = xk
	goto dY
dZ:
	kg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kg {
		goto a1
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kh
	if kh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a1:
	gn = 0
	xl = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[49])))
	xn = m.Env.PyObject_RichCompare(m, bM, xm, int32(5))
	a = m.M
	ki = Fn4385(m, xn)
	a = m.M
	if gn <= ki {
		goto d0
	}
	kj = 0
	ar = 19
	as = gn
	at = kj
	au = bM
	av = kj
m:
	tO = 0
	cu = ar
	cv = as
	cw = tO
	cx = at
	cy = au
	cz = av
	cA = tO
	goto y
a2:
	ht = 0
	E = t4
	F = t5
	G = ht
	H = t6
	I = ht
	J = ht
	goto f
J:
	E = ho
	F = hp
	G = 0
	H = hq
	I = hr
	J = hs
	goto f
i:
	t3 = 0
	j = af
	k = ag
	l = ah
	n = t3
	o = ai
	p = t3
	q = aj
	r = ak
	goto c
a3:
	hn = 0
	j = tY
	k = tZ
	l = t0
	n = hn
	o = t1
	p = hn
	q = t2
	r = hn
	goto c
A:
	tX = 0
	bc = fM
	bd = fN
	be = tX
	bf = d
	bg = fO
	bh = tX
	goto r
n:
	tW = 0
	bc = aM
	bd = aN
	be = aO
	bf = d
	bg = tW
	bh = tW
	goto r
a4:
	aM = fA
	aN = L
	aO = 0
	goto n
b:
	tV = 0
	cB = s
	cC = tV
	cD = t
	cE = u
	cF = tV
	goto z
a5:
	s = tU
	t = d
	u = 0
	goto b
K:
	tT = 0
	E = hj
	F = hk
	G = tT
	H = hl
	I = tT
	J = hm
	goto f
g:
	E = O
	F = P
	G = Q
	H = R
	I = S
	J = 0
	goto f
a6:
	O = tQ
	P = tR
	Q = 0
	R = d
	S = tS
	goto g
a7:
	s = 79
	t = d
	u = 0
	goto b
a8:
	cB = gI
	cC = 0
	cD = d
	cE = tP
	cF = bm
	goto z
d0:
	kk = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < kk {
		goto a9
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = kl
	if kl != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
a9:
	if ki == 0 {
		goto d1
	}
	km = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xo
	gp = 0
	xp = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[34])))
	bN = Fn4382(m, xp, b+48, 1, gp, gp)
	a = m.M
	if bN != 0 {
		goto d2
	}
	g = 1
	h = 20
	goto a
q:
	ar = cq
	as = cr
	at = cs
	au = ct
	av = 0
	goto m
ba:
	s = 111
	t = d
	u = 0
	goto b
B:
	tN = 0
	ar = fJ
	as = tN
	at = fK
	au = fL
	av = tN
	goto m
t:
	xA = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[18])))
	bj = Fn4384(m, xB)
	a = m.M
	if bj != 0 {
		goto d3
	}
	g = 1
	h = 24
	goto a
bb:
	m.Env.X_Py_Dealloc(m, kA)
	a = m.M
	goto t
d1:
	kt = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xu
	gq = 0
	xv = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[51])))
	bO = Fn4382(m, xv, b+48, 1, gq, gq)
	a = m.M
	if bO != 0 {
		goto d4
	}
	g = 1
	h = 22
	goto a
d2:
	xq = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[50])))
	c5 = Fn4383(m, bN, kn)
	a = m.M
	if c5 == 0 {
		fJ = 20
		fK = gp
		fL = bN
		goto B
	}
	ko = 0
	xr = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[1])))
	xt = m.Env.PyDict_SetItem(m, xs, kn, c5)
	a = m.M
	if !(ko <= xt) {
		hu = c5
		hv = 20
		hw = ko
		hx = bN
		goto I
	}
	kp = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < kp {
		goto bc
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = kq
	if kq != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
bc:
	kr = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < kr {
		goto t
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ks
	if ks == 0 {
		kA = bN
		goto bb
	}
	goto t
d4:
	xw = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[50])))
	c6 = Fn4383(m, bO, ku)
	a = m.M
	if c6 == 0 {
		fJ = 22
		fK = gq
		fL = bO
		goto B
	}
	kv = 0
	xx = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[1])))
	xz = m.Env.PyDict_SetItem(m, xy, ku, c6)
	a = m.M
	if !(kv <= xz) {
		hu = c6
		hv = 22
		hw = kv
		hx = bO
		goto I
	}
	kw = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kw {
		goto bd
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = kx
	if kx != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bd:
	ky = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ky {
		goto t
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kz
	if kz != 0 {
		goto t
	}
	kA = bO
	goto bb
d3:
	xC = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[48])))
	xD = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(xD)+72))
	if kC == 0 {
		goto d5
	}
	xE = m.T0[kC].(func(*base.Module, int32, int32) int32)(m, bj, kB)
	a = m.M
	bP = xE
d6:
	if bP != 0 {
		goto d7
	}
	kD = 0
	ar = 24
	as = gn
	at = kD
	au = bj
	av = kD
	goto m
d5:
	xF = m.Env.PyObject_GetAttr(m, bj, kB)
	a = m.M
	bP = xF
	goto d6
d7:
	kE = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < kE {
		goto be
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = kF
	if kF != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
be:
	kG = 0
	xG = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[52])))
	xI = m.Env.PyObject_RichCompare(m, bP, xH, int32(5))
	a = m.M
	kH = Fn4385(m, xI)
	a = m.M
	if !(kG <= kH) {
		U = bP
		V = 24
		W = kG
		goto h
	}
	kI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kI {
		goto bf
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = kJ
	if kJ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bf:
	if kH == 0 {
		goto d8
	}
	fv = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xJ
	xK = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xK
	xL = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xL
	gr = 0
	xM = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[34])))
	aa = Fn4382(m, xM, b+48, 3, gr, gr)
	a = m.M
	if aa != 0 {
		goto d9
	}
	g = 1
	h = 25
	goto a
u:
	ld = 29
	x9 = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[50])))
	dL = Fn4384(m, ya)
	a = m.M
	if dL != 0 {
		goto ea
	}
	g = 1
	h = ld
	goto a
bg:
	m.Env.X_Py_Dealloc(m, lc)
	a = m.M
	goto u
d8:
	fw = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xW
	xX = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xX
	xY = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xY
	gt = 0
	xZ = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[51])))
	ab = Fn4382(m, xZ, b+48, 3, gt, gt)
	a = m.M
	if ab != 0 {
		goto eb
	}
	g = 1
	h = 27
	goto a
d9:
	gs = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[55])))
	kL = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[54])))
	c7 = 25
	kM = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[53])))
	c8 = Fn4383(m, aa, kM)
	a = m.M
	if c8 == 0 {
		aP = aa
		aQ = c7
		aR = gr
		goto l
	}
	kN = 0
	xN = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[1])))
	xP = m.Env.PyDict_SetItem(m, xO, kM, c8)
	a = m.M
	if xP < kN {
		aw = aa
		ax = c7
		ay = c8
		az = kN
		goto k
	}
	kO = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kO {
		goto bh
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = kP
	if kP != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bh:
	c9 = Fn4383(m, aa, kL)
	a = m.M
	if c9 == 0 {
		C = aa
		D = c7
		goto e
	}
	kQ = 0
	xQ = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[1])))
	xS = m.Env.PyDict_SetItem(m, xR, kL, c9)
	a = m.M
	if xS < kQ {
		aw = aa
		ax = c7
		ay = c9
		az = kQ
		goto k
	}
	kR = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < kR {
		goto bi
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = kS
	if kS != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bi:
	da = Fn4383(m, aa, kK)
	a = m.M
	if da == 0 {
		C = aa
		D = c7
		goto e
	}
	kT = 0
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[1])))
	xV = m.Env.PyDict_SetItem(m, xU, kK, da)
	a = m.M
	if xV < kT {
		aA = aa
		aB = c7
		aC = da
		aD = kT
		goto j
	}
	kU = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < kU {
		goto bj
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = kV
	if kV != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bj:
	kW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kW {
		goto u
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kX
	if kX == 0 {
		lc = aa
		goto bg
	}
	goto u
eb:
	gu = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[55])))
	kZ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[54])))
	db = 27
	k0 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[53])))
	dc = Fn4383(m, ab, k0)
	a = m.M
	if dc == 0 {
		aP = ab
		aQ = db
		aR = gt
		goto l
	}
	k1 = 0
	x0 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[1])))
	x2 = m.Env.PyDict_SetItem(m, x1, k0, dc)
	a = m.M
	if x2 < k1 {
		aw = ab
		ax = db
		ay = dc
		az = k1
		goto k
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < k2 {
		goto bk
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = k3
	if k3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bk:
	dd = Fn4383(m, ab, kZ)
	a = m.M
	if dd == 0 {
		C = ab
		D = db
		goto e
	}
	k4 = 0
	x3 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[1])))
	x5 = m.Env.PyDict_SetItem(m, x4, kZ, dd)
	a = m.M
	if x5 < k4 {
		aw = ab
		ax = db
		ay = dd
		az = k4
		goto k
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < k5 {
		goto bl
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = k6
	if k6 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bl:
	de = Fn4383(m, ab, kY)
	a = m.M
	if de == 0 {
		C = ab
		D = db
		goto e
	}
	k7 = 0
	x6 = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[1])))
	x8 = m.Env.PyDict_SetItem(m, x7, kY, de)
	a = m.M
	if x8 < k7 {
		aA = ab
		aB = db
		aC = de
		aD = k7
		goto j
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < k8 {
		goto bm
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = k9
	if k9 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bm:
	la = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < la {
		goto u
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lb
	if lb != 0 {
		goto u
	}
	lc = ab
	goto bg
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	yb = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yc
	df = Fn4386(m, dL, b+52, -2147483647)
	a = m.M
	le = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < le {
		goto bn
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = lf
	if lf != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
bn:
	if df == 0 {
		g = 1
		h = ld
		goto a
	}
	lg = 0
	lh = m.G1
	yd = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[1])))
	ye = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[56])))
	yf = m.Env.PyDict_SetItem(m, yd, ye, df)
	a = m.M
	if !(lg <= yf) {
		U = df
		V = 29
		W = lg
		goto h
	}
	li = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < li {
		goto bo
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = lj
	if lj != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bo:
	yg = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[50])))
	dg = Fn4384(m, yh)
	a = m.M
	if dg == 0 {
		g = 1
		h = 30
		goto a
	}
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gv
	yi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yi
	lk = m.G1
	yj = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yj
	bQ = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[58])))
	if bQ == gv {
		lq = dg
		goto ec
	}
	ll = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ll {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ll + 1
ed:
	dh = m.Env.PyObject_Vectorcall(m, dg, b+52, int32(-2147483647), bQ)
	a = m.M
	lm = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < lm {
		goto bp
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ln
	if ln != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bp:
	lo = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < lo {
		goto bq
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = lp
	if lp != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bq:
	if dh != 0 {
		goto ee
	}
	lq = 0
ec:
	fx = 0
	eT = 30
	eU = fx
	eV = gv
	eW = fx
	eX = lq
	eY = fx
	eZ = fx
	goto D
ee:
	lr = 0
	ls = m.G1
	yk = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[1])))
	yl = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[57])))
	ym = m.Env.PyDict_SetItem(m, yk, yl, dh)
	a = m.M
	if !(lr <= ym) {
		U = dh
		V = 30
		W = lr
		goto h
	}
	lt = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < lt {
		goto br
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = lu
	if lu != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
br:
	yn = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[50])))
	bR = Fn4384(m, yo)
	a = m.M
	if bR == 0 {
		g = 1
		h = 31
		goto a
	}
	yp = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[53])))
	di = Fn4384(m, yq)
	a = m.M
	if di == 0 {
		s = 31
		t = bR
		u = 0
		goto b
	}
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gw
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = di
	yr = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yr
	lv = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ys
	bS = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[60])))
	if bS == gw {
		lE = di
		lF = bR
		goto ef
	}
	lw = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < lw {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = lw + 1
eg:
	dj = m.Env.PyObject_Vectorcall(m, bR, b+48|4, int32(-2147483647), bS)
	a = m.M
	lx = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lx {
		goto bs
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = ly
	if ly != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
bs:
	lz = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < lz {
		goto bt
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = lA
	if lA != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bt:
	lB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < lB {
		goto bu
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = lC
	if lC != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bu:
	if dj != 0 {
		goto eh
	}
	lD = 0
	lE = lD
	lF = lD
ef:
	lG = 0
	dA = 31
	dB = lE
	dC = lG
	dD = lF
	dE = gw
	dF = lG
	goto x
eh:
	lH = 0
	lI = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[1])))
	yu = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[59])))
	yv = m.Env.PyDict_SetItem(m, yt, yu, dj)
	a = m.M
	if !(lH <= yv) {
		U = dj
		V = 31
		W = lH
		goto h
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lJ {
		goto bv
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = lK
	if lK != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bv:
	lL = 32
	yw = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[55])))
	dM = Fn4384(m, yx)
	a = m.M
	if dM == 0 {
		g = 1
		h = lL
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	yy = m.G1
	yz = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yz
	dk = Fn4386(m, dM, b+52, -2147483647)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < lM {
		goto bw
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = lN
	if lN != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
bw:
	if dk == 0 {
		g = 1
		h = lL
		goto a
	}
	gx = 0
	lO = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[1])))
	yB = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[61])))
	yC = m.Env.PyDict_SetItem(m, yA, yB, dk)
	a = m.M
	if !(gx <= yC) {
		U = dk
		V = 32
		W = gx
		goto h
	}
	lP = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < lP {
		goto bx
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = lQ
	if lQ != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bx:
	yD = m.G1
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[36])))
	dl = Fn4384(m, yE)
	a = m.M
	if dl == 0 {
		g = 1
		h = 35
		goto a
	}
	yF = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[62])))
	dm = Fn4387(m, dl, yG)
	a = m.M
	if dm == 0 {
		U = dl
		V = 35
		W = gx
		goto h
	}
	lR = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < lR {
		goto by
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = lS
	if lS != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dm
	y = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if y == 0 {
		lT = 0
		e9 = 35
		fa = lT
		fb = dm
		fc = lT
		goto aw
	}
	lU = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < lU {
		goto bz
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = lV
	if lV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bz:
	lW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < lW {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = lW + 1
ei:
	fy = 35
	x = Fn4388(m, y)
	a = m.M
	if x == 0 {
		gy = 0
		E = y
		F = fy
		G = gy
		H = gy
		I = y
		J = gy
		goto f
	}
	lX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < lX {
		goto bA
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lY
	if lY != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bA:
	K = Fn4389(m, x)
	a = m.M
	if K == 0 {
		t4 = y
		t5 = fy
		t6 = x
		goto a2
	}
	gz = 0
	lZ = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[63])))
	yH = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[64])))
	z = Fn4390(m, K, x, l1, l1, yH, gz)
	a = m.M
	if z == gz {
		ho = y
		hp = fy
		hq = x
		hr = K
		hs = gz
		goto J
	}
	if x == y {
		goto ej
	}
	l2 = 0
	yI = m.G1
	yJ = m.Env.PyDict_SetItemString(m, z, yI+106098, y)
	a = m.M
	if yJ < l2 {
		af = y
		ag = fy
		ah = z
		ai = x
		aj = K
		ak = l2
		goto i
	}
ej:
	l3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < l3 {
		goto bB
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = l4
	if l4 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bB:
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		l5 = 0
		bc = 36
		bd = z
		be = l5
		bf = x
		bg = K
		bh = l5
		goto r
	}
	l6 = 0
	gA = 36
	l7 = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[65])))
	yL = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[66])))
	yM = m.Env.PyDict_SetItem(m, al, yK, yL)
	a = m.M
	if yM < l6 {
		af = al
		ag = gA
		ah = z
		ai = x
		aj = K
		ak = l6
		goto i
	}
	l8 = 0
	l9 = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[67])))
	yO = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[68])))
	yP = m.Env.PyDict_SetItem(m, al, yN, yO)
	a = m.M
	if yP < l8 {
		af = al
		ag = gA
		ah = z
		ai = x
		aj = K
		ak = l8
		goto i
	}
	dN = m.G1
	ma = 0
	yQ = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[69])))
	yR = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[64])))
	yS = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[1])))
	yT = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[70])))
	aI = Fn4391(m, dN+733008, ma, yQ, yR, yS, yT)
	a = m.M
	if aI == ma {
		tY = al
		tZ = gA
		t0 = z
		t1 = x
		t2 = K
		goto a3
	}
	yU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	yV = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(aI)+64)) = gB
	mb = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < mb {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = mb + 1
ek:
	*(*int32)(unsafe.Add(a, uint32(aI)+76)) = al
	dO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dO {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dO + 1
	if dO == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dO
	if dO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	yW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	yX = m.G9
	yY = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[72])))
	if yW != yX {
		goto el
	}
	yZ = m.Env.PyDict_SetItem(m, z, mc, aI)
	a = m.M
	md = yZ
em:
	me = 0
	if me <= md {
		goto en
	}
	cu = 36
	cv = z
	cw = 0
	cx = x
	cy = aI
	cz = K
	cA = me
	goto y
el:
	y0 = m.Env.PyObject_SetItem(m, z, mc, aI)
	a = m.M
	md = y0
	goto em
en:
	mf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < mf {
		goto bC
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = mg
	if mg != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bC:
	y1 = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[63])))
	bT = Fn4392(m, K, y2, x, z)
	a = m.M
	if bT == 0 {
		mh = 0
		bc = 35
		bd = z
		be = mh
		bf = x
		bg = K
		bh = mh
		goto r
	}
	y3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	mi = 0
	mj = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[1])))
	y5 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[63])))
	y6 = m.Env.PyDict_SetItem(m, y4, y5, bT)
	a = m.M
	if !(mi <= y6) {
		cu = 35
		cv = z
		cw = 0
		cx = x
		cy = bT
		cz = K
		cA = mi
		goto y
	}
	mk = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < mk {
		goto bD
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ml
	if ml != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bD:
	mm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mm {
		goto bE
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mn
	if mn != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bE:
	mo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < mo {
		goto bF
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = mp
	if mp != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bF:
	mq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < mq {
		goto bG
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mr
	if mr != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bG:
	ms = 40
	y7 = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[63])))
	dP = Fn4384(m, y8)
	a = m.M
	if dP == 0 {
		g = 1
		h = ms
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	dn = Fn4386(m, dP, b+52, -2147483648)
	a = m.M
	mt = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < mt {
		goto bH
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = mu
	if mu != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
bH:
	if dn == 0 {
		g = 1
		h = ms
		goto a
	}
	mv = 0
	mw = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[1])))
	za = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[73])))
	zb = m.Env.PyDict_SetItem(m, y9, za, dn)
	a = m.M
	if !(mv <= zb) {
		s = 40
		t = dn
		u = mv
		goto b
	}
	mx = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < mx {
		goto bI
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = my
	if my != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
bI:
	fz = m.G1
	zc = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[4])))
	mz = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[74])))
	zd = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[64])))
	ze = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[75])))
	d = Fn4390(m, 0, zc, mz, mz, zd, ze)
	a = m.M
	if d == 0 {
		g = 1
		h = 43
		goto a
	}
	zf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	zg = m.G9
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[76])))
	mC = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[77])))
	if zf != zg {
		goto eo
	}
	zh = m.Env.PyDict_SetItem(m, d, mC, mB)
	a = m.M
	mD = zh
ep:
	gC = 0
	if gC <= mD {
		goto eq
	}
	s = 53
	t = d
	u = gC
	goto b
eo:
	zi = m.Env.PyObject_SetItem(m, d, mC, mB)
	a = m.M
	mD = zi
	goto ep
eq:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		s = 55
		t = d
		u = gC
		goto b
	}
	mE = 0
	fA = 55
	mF = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[78])))
	zk = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[79])))
	zl = m.Env.PyDict_SetItem(m, L, zj, zk)
	a = m.M
	if zl < mE {
		fM = fA
		fN = L
		fO = mE
		goto A
	}
	mG = 0
	mH = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[80])))
	zn = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[81])))
	zo = m.Env.PyDict_SetItem(m, L, zm, zn)
	a = m.M
	if zo < mG {
		fM = fA
		fN = L
		fO = mG
		goto A
	}
	mI = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[67])))
	zq = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[74])))
	zr = m.Env.PyDict_SetItem(m, L, zp, zq)
	a = m.M
	if zr < 0 {
		goto a4
	}
	dQ = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[82])))
	zt = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[64])))
	zu = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[1])))
	zv = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[83])))
	T = Fn4391(m, dQ+733024, 1, zs, zt, zu, zv)
	a = m.M
	if T == 0 {
		goto a4
	}
	zw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	gD = 0
	zx = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[84])))
	mJ = m.Env.PyObject_CallObject(m, zy, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = mJ
	if mJ == 0 {
		bc = fA
		bd = L
		be = gD
		bf = d
		bg = T
		bh = 0
		goto r
	}
	zz = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[17])))
	bk = Fn4384(m, zA)
	a = m.M
	if bk == 0 {
		bc = 56
		bd = L
		be = gD
		bf = d
		bg = T
		bh = 0
		goto r
	}
	zB = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[85])))
	zC = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(zC)+72))
	if mL == 0 {
		goto er
	}
	zD = m.T0[mL].(func(*base.Module, int32, int32) int32)(m, bk, mK)
	a = m.M
	gE = zD
es:
	if gE != 0 {
		goto et
	}
	ar = 56
	as = L
	at = d
	au = bk
	av = T
	goto m
er:
	zE = m.Env.PyObject_GetAttr(m, bk, mK)
	a = m.M
	gE = zE
	goto es
et:
	mM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mM {
		goto bJ
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = mN
	if mN != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = L
	zF = *(*int32)(unsafe.Add(a, uint32(T)+56))
	*(*int32)(unsafe.Add(a, uint32(zF)+8)) = gE
	zG = m.G2
	*(*int32)(unsafe.Add(a, uint32(T)+72)) = zG + 2700
	dR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dR {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dR + 1
	if dR == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dR
	if dR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	mO = 0
	zH = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[86])))
	zJ = Fn4394(m, d, zI, T)
	a = m.M
	if !(mO <= zJ) {
		cB = 55
		cC = 0
		cD = d
		cE = T
		cF = mO
		goto z
	}
	mP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < mP {
		goto bK
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = mQ
	if mQ != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bK:
	fB = 60
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		tU = fB
		goto a5
	}
	mR = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[87])))
	zL = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[88])))
	zM = m.Env.PyDict_SetItem(m, am, zK, zL)
	a = m.M
	if zM < 0 {
		s = fB
		t = d
		u = am
		goto b
	}
	mS = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[67])))
	zO = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[68])))
	zP = m.Env.PyDict_SetItem(m, am, zN, zO)
	a = m.M
	if zP < 0 {
		s = fB
		t = d
		u = am
		goto b
	}
	dS = m.G1
	mT = 0
	zQ = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[89])))
	zR = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[64])))
	zS = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[1])))
	zT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[90])))
	aJ = Fn4391(m, dS+733040, mT, zQ, zR, zS, zT)
	a = m.M
	if aJ == mT {
		s = fB
		t = d
		u = am
		goto b
	}
	zU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	zV = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+64)) = gF
	mU = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < mU {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(gF))) = mU + 1
eu:
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = am
	dT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dT {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dT + 1
	if dT == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dT
	if dT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
N:
	zW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	zX = m.G9
	zY = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[91])))
	if zW != zX {
		goto ev
	}
	zZ = m.Env.PyDict_SetItem(m, d, mV, aJ)
	a = m.M
	mW = zZ
ew:
	mX = 0
	if mX <= mW {
		goto ex
	}
	aM = 60
	aN = aJ
	aO = mX
	goto n
ev:
	z0 = m.Env.PyObject_SetItem(m, d, mV, aJ)
	a = m.M
	mW = z0
	goto ew
ex:
	mY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mY {
		goto bL
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mZ
	if mZ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bL:
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS == 0 {
		s = 69
		t = d
		u = 0
		goto b
	}
	m0 = 0
	m1 = 69
	m2 = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[67])))
	z2 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[79])))
	z3 = m.Env.PyDict_SetItem(m, aS, z1, z2)
	a = m.M
	if z3 < m0 {
		hj = aS
		hk = m1
		hl = d
		hm = m0
		goto K
	}
	gG = 0
	dU = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[92])))
	z5 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[64])))
	z6 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[1])))
	z7 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[93])))
	bU = Fn4391(m, dU+733056, gG, z4, z5, z6, z7)
	a = m.M
	if bU == gG {
		tQ = aS
		tR = m1
		tS = gG
		goto a6
	}
	z8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+76)) = aS
	dV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dV {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dV + 1
	if dV == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dV
	if dV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
O:
	m3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m3
	z9 = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU
	bV = Fn4386(m, Aa, b+52, -2147483647)
	a = m.M
	m4 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < m4 {
		goto bM
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = m5
	if m5 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bM:
	if bV == 0 {
		s = 69
		t = d
		u = m3
		goto b
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ac = m.G9
	Ad = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[78])))
	if Ab != Ac {
		goto ey
	}
	Ae = m.Env.PyDict_SetItem(m, d, m6, bV)
	a = m.M
	m7 = Ae
ez:
	m8 = 0
	if m8 <= m7 {
		goto eA
	}
	aM = 69
	aN = bV
	aO = m8
	goto n
ey:
	Af = m.Env.PyObject_SetItem(m, d, m6, bV)
	a = m.M
	m7 = Af
	goto ez
eA:
	m9 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < m9 {
		goto bN
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = na
	if na != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bN:
	Ag = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[78])))
	nb = m.Env.PyObject_GetItem(m, d, Ah)
	a = m.M
	if nb != 0 {
		bl = nb
		goto eB
	}
	Ai = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[78])))
	nc = Fn4384(m, Aj)
	a = m.M
	if nc == 0 {
		goto a7
	}
	bl = nc
eB:
	Ak = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[95])))
	Al = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	ne = *(*int32)(unsafe.Add(a, uint32(Al)+72))
	if ne == 0 {
		goto eC
	}
	Am = m.T0[ne].(func(*base.Module, int32, int32) int32)(m, bl, nd)
	a = m.M
	aK = Am
eD:
	if aK != 0 {
		goto eE
	}
	s = 79
	t = d
	u = bl
	goto b
eC:
	An = m.Env.PyObject_GetAttr(m, bl, nd)
	a = m.M
	aK = An
	goto eD
eE:
	nf = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < nf {
		goto bO
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ng
	if ng != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bO:
	fC = 79
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		t4 = aK
		t5 = fC
		t6 = d
		goto a2
	}
	nh = 0
	ni = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[65])))
	Ap = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[79])))
	Aq = m.Env.PyDict_SetItem(m, an, Ao, Ap)
	a = m.M
	if Aq < nh {
		ho = aK
		hp = fC
		hq = d
		hr = an
		hs = nh
		goto J
	}
	nj = 0
	nk = m.G1
	Ar = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[67])))
	As = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[68])))
	At = m.Env.PyDict_SetItem(m, an, Ar, As)
	a = m.M
	if At < nj {
		ho = aK
		hp = fC
		hq = d
		hr = an
		hs = nj
		goto J
	}
	gH = 0
	dW = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[92])))
	Av = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[64])))
	Aw = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[1])))
	Ax = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[96])))
	bW = Fn4391(m, dW+733072, gH, Au, Av, Aw, Ax)
	a = m.M
	if bW == gH {
		tY = aK
		tZ = fC
		t0 = gH
		t1 = d
		t2 = an
		goto a3
	}
	Ay = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+76)) = an
	dX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dX {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dX + 1
	if dX == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dX
	if dX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW
	bX = Fn4386(m, aK, b+52, -2147483647)
	a = m.M
	nl = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < nl {
		goto bP
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = nm
	if nm != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bP:
	nn = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < nn {
		goto bQ
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = no
	if no != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bQ:
	if bX == 0 {
		goto a7
	}
	Az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	AA = m.G9
	AB = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[78])))
	if Az != AA {
		goto eF
	}
	AC = m.Env.PyDict_SetItem(m, d, np, bX)
	a = m.M
	nq = AC
eG:
	nr = 0
	if nr <= nq {
		goto eH
	}
	aM = 79
	aN = bX
	aO = nr
	goto n
eF:
	AD = m.Env.PyObject_SetItem(m, d, np, bX)
	a = m.M
	nq = AD
	goto eG
eH:
	ns = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ns {
		goto bR
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = nt
	if nt != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bR:
	gI = 83
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		tU = gI
		goto a5
	}
	nu = 0
	nv = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[67])))
	AF = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[81])))
	AG = m.Env.PyDict_SetItem(m, bm, AE, AF)
	a = m.M
	if AG < nu {
		tP = nu
		goto a8
	}
	gJ = 0
	dY = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[97])))
	AI = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[64])))
	AJ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[1])))
	AK = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[98])))
	bY = Fn4391(m, dY+733088, gJ, AH, AI, AJ, AK)
	a = m.M
	if bY == gJ {
		tP = gJ
		goto a8
	}
	AL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+76)) = bm
	dZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dZ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dZ + 1
	if dZ == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dZ
	if dZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
Q:
	nw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nw
	AM = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bY
	bZ = Fn4386(m, AN, b+52, -2147483647)
	a = m.M
	nx = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < nx {
		goto bS
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ny
	if ny != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bS:
	if bZ == 0 {
		s = gI
		t = d
		u = nw
		goto b
	}
	AO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	AP = m.G9
	AQ = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[99])))
	if AO != AP {
		goto eI
	}
	AR = m.Env.PyDict_SetItem(m, d, nz, bZ)
	a = m.M
	nA = AR
eJ:
	nB = 0
	if nB <= nA {
		goto eK
	}
	aM = 83
	aN = bZ
	aO = nB
	goto n
eI:
	AS = m.Env.PyObject_SetItem(m, d, nz, bZ)
	a = m.M
	nA = AS
	goto eJ
eK:
	nC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < nC {
		goto bT
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = nD
	if nD != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bT:
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		s = 88
		t = d
		u = 0
		goto b
	}
	nE = 0
	nF = 88
	nG = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[67])))
	AU = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[81])))
	AV = m.Env.PyDict_SetItem(m, aT, AT, AU)
	a = m.M
	if AV < nE {
		hj = aT
		hk = nF
		hl = d
		hm = nE
		goto K
	}
	gK = 0
	d0 = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[100])))
	AX = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[64])))
	AY = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[1])))
	AZ = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[101])))
	b0 = Fn4391(m, d0+733104, gK, AW, AX, AY, AZ)
	a = m.M
	if b0 == gK {
		tQ = aT
		tR = nF
		tS = gK
		goto a6
	}
	A0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+76)) = aT
	d1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d1 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = d1 + 1
	if d1 == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = d1
	if d1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
R:
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nH
	A1 = m.G1
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b0
	b1 = Fn4386(m, A2, b+52, -2147483647)
	a = m.M
	nI = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < nI {
		goto bU
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = nJ
	if nJ != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bU:
	if b1 == 0 {
		s = 88
		t = d
		u = nH
		goto b
	}
	A3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A4 = m.G9
	A5 = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[102])))
	if A3 != A4 {
		goto eL
	}
	A6 = m.Env.PyDict_SetItem(m, d, nK, b1)
	a = m.M
	nL = A6
eM:
	nM = 0
	if nM <= nL {
		goto eN
	}
	aM = 88
	aN = b1
	aO = nM
	goto n
eL:
	A7 = m.Env.PyObject_SetItem(m, d, nK, b1)
	a = m.M
	nL = A7
	goto eM
eN:
	nN = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < nN {
		goto bV
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = nO
	if nO != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bV:
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU == 0 {
		s = 101
		t = d
		u = 0
		goto b
	}
	nP = 0
	nQ = 101
	nR = m.G1
	A8 = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[67])))
	A9 = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[81])))
	Ba = m.Env.PyDict_SetItem(m, aU, A8, A9)
	a = m.M
	if Ba < nP {
		cq = nQ
		cr = nP
		cs = d
		ct = aU
		goto q
	}
	gL = 0
	d2 = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[103])))
	Bc = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[64])))
	Bd = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[1])))
	Be = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[104])))
	b2 = Fn4391(m, d2+733120, gL, Bb, Bc, Bd, Be)
	a = m.M
	if b2 == gL {
		cq = nQ
		cr = gL
		cs = d
		ct = aU
		goto q
	}
	Bf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+76)) = aU
	d3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d3 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = d3 + 1
	if d3 == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = d3
	if d3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
S:
	nS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nS
	Bg = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b2
	b3 = Fn4386(m, Bh, b+52, -2147483647)
	a = m.M
	nT = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < nT {
		goto bW
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = nU
	if nU != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bW:
	if b3 == 0 {
		s = 101
		t = d
		u = nS
		goto b
	}
	Bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Bj = m.G9
	Bk = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[80])))
	if Bi != Bj {
		goto eO
	}
	Bl = m.Env.PyDict_SetItem(m, d, nV, b3)
	a = m.M
	nW = Bl
eP:
	nX = 0
	if nX <= nW {
		goto eQ
	}
	aM = 101
	aN = b3
	aO = nX
	goto n
eO:
	Bm = m.Env.PyObject_SetItem(m, d, nV, b3)
	a = m.M
	nW = Bm
	goto eP
eQ:
	nY = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < nY {
		goto bX
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = nZ
	if nZ != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bX:
	Bn = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[80])))
	n0 = m.Env.PyObject_GetItem(m, d, Bo)
	a = m.M
	if n0 != 0 {
		bn = n0
		goto eR
	}
	Bp = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[80])))
	n1 = Fn4384(m, Bq)
	a = m.M
	if n1 == 0 {
		goto ba
	}
	bn = n1
eR:
	Br = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[95])))
	Bs = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	n3 = *(*int32)(unsafe.Add(a, uint32(Bs)+72))
	if n3 == 0 {
		goto eS
	}
	Bt = m.T0[n3].(func(*base.Module, int32, int32) int32)(m, bn, n2)
	a = m.M
	bo = Bt
eT:
	if bo != 0 {
		goto eU
	}
	n4 = 0
	cB = 111
	cC = n4
	cD = d
	cE = n4
	cF = bn
	goto z
eS:
	Bu = m.Env.PyObject_GetAttr(m, bn, n2)
	a = m.M
	bo = Bu
	goto eT
eU:
	n5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < n5 {
		goto bY
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = n6
	if n6 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bY:
	n7 = 111
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		fJ = n7
		fK = d
		fL = bo
		goto B
	}
	n8 = 0
	n9 = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[65])))
	Bw = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[81])))
	Bx = m.Env.PyDict_SetItem(m, aV, Bv, Bw)
	a = m.M
	if Bx < n8 {
		hi = n8
		goto T
	}
	oa = 0
	ob = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[67])))
	Bz = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[68])))
	BA = m.Env.PyDict_SetItem(m, aV, By, Bz)
	a = m.M
	if BA < oa {
		hi = oa
		goto T
	}
	gM = 0
	d4 = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[103])))
	BC = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[64])))
	BD = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[1])))
	BE = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[105])))
	b4 = Fn4391(m, d4+733136, gM, BB, BC, BD, BE)
	a = m.M
	if b4 == gM {
		hi = gM
		goto T
	}
	BF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+76)) = aV
	d5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d5 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = d5 + 1
	if d5 == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = d5
	if d5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
	b5 = Fn4386(m, bo, b+52, -2147483647)
	a = m.M
	oc = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < oc {
		goto bZ
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = od
	if od != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bZ:
	oe = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < oe {
		goto b0
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = of
	if of != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
b0:
	if b5 == 0 {
		goto ba
	}
	BG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	BH = m.G9
	BI = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[80])))
	if BG != BH {
		goto eV
	}
	BJ = m.Env.PyDict_SetItem(m, d, og, b5)
	a = m.M
	oh = BJ
eW:
	oi = 0
	if oi <= oh {
		goto eX
	}
	aM = 111
	aN = b5
	aO = oi
	goto n
T:
	tM = 0
	cu = n7
	cv = hi
	cw = tM
	cx = d
	cy = bo
	cz = tM
	cA = aV
	goto y
eV:
	BK = m.Env.PyObject_SetItem(m, d, og, b5)
	a = m.M
	oh = BK
	goto eW
eX:
	oj = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < oj {
		goto b1
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ok
	if ok != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
b1:
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		s = 115
		t = d
		u = 0
		goto b
	}
	ol = 0
	om = 115
	on = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[67])))
	BM = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[54])))
	BN = m.Env.PyDict_SetItem(m, aW, BL, BM)
	a = m.M
	if BN < ol {
		fM = om
		fN = aW
		fO = ol
		goto A
	}
	gN = 0
	d6 = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[106])))
	BP = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[64])))
	BQ = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[1])))
	BR = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[107])))
	aX = Fn4391(m, d6+733152, gN, BO, BP, BQ, BR)
	a = m.M
	if aX == gN {
		fM = om
		fN = aW
		fO = gN
		goto A
	}
	BS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+76)) = aW
	d7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d7 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = d7 + 1
	if d7 == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = d7
	if d7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
V:
	BT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	BU = m.G9
	BV = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[108])))
	if BT != BU {
		goto eY
	}
	BW = m.Env.PyDict_SetItem(m, d, oo, aX)
	a = m.M
	op = BW
eZ:
	oq = 0
	if oq <= op {
		goto e0
	}
	ar = 115
	as = oq
	at = d
	au = aX
	av = 0
	goto m
eY:
	BX = m.Env.PyObject_SetItem(m, d, oo, aX)
	a = m.M
	op = BX
	goto eZ
e0:
	or = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < or {
		goto b2
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = os
	if os != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
b2:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		s = 118
		t = d
		u = 0
		goto b
	}
	ot = 0
	d8 = 118
	ou = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[109])))
	BZ = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[110])))
	B0 = m.Env.PyDict_SetItem(m, N, BY, BZ)
	a = m.M
	if B0 < ot {
		cq = d8
		cr = ot
		cs = d
		ct = N
		goto q
	}
	ov = 0
	ow = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[111])))
	B2 = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[112])))
	B3 = m.Env.PyDict_SetItem(m, N, B1, B2)
	a = m.M
	if B3 < ov {
		cq = d8
		cr = ov
		cs = d
		ct = N
		goto q
	}
	ox = 0
	oy = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[113])))
	B5 = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[114])))
	B6 = m.Env.PyDict_SetItem(m, N, B4, B5)
	a = m.M
	if B6 < ox {
		cq = d8
		cr = ox
		cs = d
		ct = N
		goto q
	}
	oz = 0
	oA = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[67])))
	B8 = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[81])))
	B9 = m.Env.PyDict_SetItem(m, N, B7, B8)
	a = m.M
	if B9 < oz {
		cq = d8
		cr = oz
		cs = d
		ct = N
		goto q
	}
	oB = 0
	d9 = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[115])))
	Cb = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[64])))
	Cc = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[1])))
	Cd = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[116])))
	aY = Fn4391(m, d9+733168, oB, Ca, Cb, Cc, Cd)
	a = m.M
	if aY == 0 {
		ar = d8
		as = 0
		at = d
		au = N
		av = oB
		goto m
	}
	Ce = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = N
	ea = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ea {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ea + 1
	if ea == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ea
	if ea != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	Cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Cg = m.G9
	Ch = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[117])))
	if Cf != Cg {
		goto e1
	}
	Ci = m.Env.PyDict_SetItem(m, d, oC, aY)
	a = m.M
	oD = Ci
e2:
	oE = 0
	if oE <= oD {
		goto e3
	}
	aM = 118
	aN = aY
	aO = oE
	goto n
e1:
	Cj = m.Env.PyObject_SetItem(m, d, oC, aY)
	a = m.M
	oD = Cj
	goto e2
e3:
	oF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < oF {
		goto b3
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = oG
	if oG != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
b3:
	oH = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[4])))
	Cl = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[74])))
	Cm = m.G8
	b6 = Fn4392(m, Cm, Cl, Ck, d)
	a = m.M
	if b6 == 0 {
		s = 43
		t = d
		u = 0
		goto b
	}
	Cn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	oI = 0
	oJ = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[1])))
	Cp = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[74])))
	Cq = m.Env.PyDict_SetItem(m, Co, Cp, b6)
	a = m.M
	if !(oI <= Cq) {
		aM = 43
		aN = b6
		aO = oI
		goto n
	}
	oK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < oK {
		goto b4
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = oL
	if oL != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
b4:
	oM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < oM {
		goto b5
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = oN
	if oN != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b5:
	Cr = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[22])))
	b7 = Fn4384(m, Cs)
	a = m.M
	if b7 == 0 {
		goto b6
	}
	oO = 127
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao != 0 {
		goto e4
	}
	gO = 0
	ar = oO
	as = gO
	at = gO
	au = b7
	av = gO
	goto m
b6:
	g = 1
	h = 127
	goto a
e4:
	oP = 0
	oQ = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[78])))
	Cu = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[118])))
	Cv = m.Env.PyDict_SetItem(m, ao, Ct, Cu)
	a = m.M
	if Cv < oP {
		eS = oP
		goto v
	}
	oR = 0
	oS = m.G1
	Cw = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[80])))
	Cx = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[81])))
	Cy = m.Env.PyDict_SetItem(m, ao, Cw, Cx)
	a = m.M
	if Cy < oR {
		eS = oR
		goto v
	}
	oT = 0
	oU = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[87])))
	CA = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[88])))
	CB = m.Env.PyDict_SetItem(m, ao, Cz, CA)
	a = m.M
	if CB < oT {
		eS = oT
		goto v
	}
	oV = 0
	oW = m.G1
	CC = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[67])))
	CD = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[119])))
	CE = m.Env.PyDict_SetItem(m, ao, CC, CD)
	a = m.M
	if CE < oV {
		eS = oV
		goto v
	}
	gP = 0
	eb = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[120])))
	CG = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[64])))
	CH = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[1])))
	CI = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[121])))
	bp = Fn4391(m, eb+733184, gP, CF, CG, CH, CI)
	a = m.M
	if bp == gP {
		eS = gP
		goto v
	}
	CJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	CK = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(bp)+64)) = gQ
	oX = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < oX {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = oX + 1
e5:
	*(*int32)(unsafe.Add(a, uint32(bp)+76)) = ao
	ec = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ec {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ec + 1
	if ec == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ec
	if ec != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bp
	do = Fn4386(m, b7, b+52, -2147483647)
	a = m.M
	oY = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < oY {
		goto b7
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = oZ
	if oZ != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
b7:
	o0 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < o0 {
		goto b8
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = o1
	if o1 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
b8:
	if do == 0 {
		goto b6
	}
	o2 = 0
	o3 = m.G1
	CL = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[1])))
	CM = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[120])))
	CN = m.Env.PyDict_SetItem(m, CL, CM, do)
	a = m.M
	if o2 <= CN {
		goto e6
	}
	s = 127
	t = do
	u = o2
	goto b
v:
	ar = oO
	as = eS
	at = 0
	au = b7
	av = ao
	goto m
e6:
	o4 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < o4 {
		goto b9
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = o5
	if o5 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
b9:
	CO = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[22])))
	bq = Fn4384(m, CP)
	a = m.M
	if bq == 0 {
		goto ca
	}
	gR = 158
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		C = bq
		D = gR
		goto e
	}
	o6 = 0
	o7 = m.G1
	CQ = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[123])))
	CR = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[118])))
	CS = m.Env.PyDict_SetItem(m, ae, CQ, CR)
	a = m.M
	if CS < o6 {
		fH = o6
		goto C
	}
	o8 = 0
	o9 = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[80])))
	CU = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[81])))
	CV = m.Env.PyDict_SetItem(m, ae, CT, CU)
	a = m.M
	if CV < o8 {
		fH = o8
		goto C
	}
	pa = 0
	pb = m.G1
	CW = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[87])))
	CX = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[88])))
	CY = m.Env.PyDict_SetItem(m, ae, CW, CX)
	a = m.M
	if CY < pa {
		fH = pa
		goto C
	}
	pc = 0
	pd = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[67])))
	C0 = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[119])))
	C1 = m.Env.PyDict_SetItem(m, ae, CZ, C0)
	a = m.M
	if C1 < pc {
		fH = pc
		goto C
	}
	pe = 0
	ed = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[124])))
	C3 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[64])))
	C4 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[1])))
	C5 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[125])))
	br = Fn4391(m, ed+733200, pe, C2, C3, C4, C5)
	a = m.M
	if br != 0 {
		goto e7
	}
	fD = 0
	j = bq
	k = gR
	l = ae
	n = fD
	o = fD
	p = fD
	q = pe
	r = fD
	goto c
ca:
	g = 1
	h = 158
	goto a
C:
	fI = 0
	j = bq
	k = gR
	l = ae
	n = fI
	o = fI
	p = fI
	q = fI
	r = fH
	goto c
e7:
	C6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	C7 = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(br)+64)) = gS
	pf = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < pf {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(gS))) = pf + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(br)+76)) = ae
	ee = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ee {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ee + 1
	if ee == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ee
	if ee != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = br
	dp = Fn4386(m, bq, b+52, -2147483647)
	a = m.M
	pg = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < pg {
		goto cb
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ph
	if ph != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cb:
	pi = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < pi {
		goto cc
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = pj
	if pj != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cc:
	if dp == 0 {
		goto ca
	}
	pk = 0
	pl = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[1])))
	C9 = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[124])))
	Da = m.Env.PyDict_SetItem(m, C8, C9, dp)
	a = m.M
	if !(pk <= Da) {
		s = 158
		t = dp
		u = pk
		goto b
	}
	pm = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < pm {
		goto cd
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = pn
	if pn != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
cd:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		g = 1
		h = 182
		goto a
	}
	po = 0
	fE = 182
	pp = m.G1
	Db = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[78])))
	Dc = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[118])))
	Dd = m.Env.PyDict_SetItem(m, ac, Db, Dc)
	a = m.M
	if Dd < po {
		s = fE
		t = ac
		u = po
		goto b
	}
	pq = 0
	pr = m.G1
	De = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[80])))
	Df = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[81])))
	Dg = m.Env.PyDict_SetItem(m, ac, De, Df)
	a = m.M
	if Dg < pq {
		s = fE
		t = ac
		u = pq
		goto b
	}
	ps = 0
	pt = m.G1
	Dh = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[67])))
	Di = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[74])))
	Dj = m.Env.PyDict_SetItem(m, ac, Dh, Di)
	a = m.M
	if Dj < ps {
		s = fE
		t = ac
		u = ps
		goto b
	}
	gT = 0
	ef = m.G1
	Dk = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[126])))
	Dl = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[64])))
	Dm = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[1])))
	Dn = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[127])))
	aZ = Fn4391(m, ef+733216, gT, Dk, Dl, Dm, Dn)
	a = m.M
	if aZ == gT {
		s = fE
		t = ac
		u = gT
		goto b
	}
	Do = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	Dp = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(aZ)+64)) = gU
	pu = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < pu {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(gU))) = pu + 1
e9:
	*(*int32)(unsafe.Add(a, uint32(aZ)+76)) = ac
	eg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eg {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eg + 1
	if eg == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eg
	if eg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Z:
	pv = 0
	pw = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[1])))
	Dr = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[126])))
	Ds = m.Env.PyDict_SetItem(m, Dq, Dr, aZ)
	a = m.M
	if !(pv <= Ds) {
		U = aZ
		V = 182
		W = pv
		goto h
	}
	px = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < px {
		goto ce
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = py
	if py != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ce:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		g = 1
		h = 201
		goto a
	}
	pz = 0
	fF = 201
	pA = m.G1
	Dt = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[123])))
	Du = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[118])))
	Dv = m.Env.PyDict_SetItem(m, ad, Dt, Du)
	a = m.M
	if Dv < pz {
		aP = ad
		aQ = fF
		aR = pz
		goto l
	}
	pB = 0
	pC = m.G1
	Dw = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[80])))
	Dx = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[81])))
	Dy = m.Env.PyDict_SetItem(m, ad, Dw, Dx)
	a = m.M
	if Dy < pB {
		aP = ad
		aQ = fF
		aR = pB
		goto l
	}
	pD = 0
	pE = m.G1
	Dz = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[67])))
	DA = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[74])))
	DB = m.Env.PyDict_SetItem(m, ad, Dz, DA)
	a = m.M
	if DB < pD {
		aP = ad
		aQ = fF
		aR = pD
		goto l
	}
	gV = 0
	eh = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[129])))
	DD = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[64])))
	DE = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	DF = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[130])))
	a0 = Fn4391(m, eh+733232, gV, DC, DD, DE, DF)
	a = m.M
	if a0 == gV {
		tJ = ad
		tK = fF
		tL = gV
		goto cf
	}
	DG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	DH = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(a0)+64)) = gW
	pF = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < pF {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(gW))) = pF + 1
fa:
	*(*int32)(unsafe.Add(a, uint32(a0)+76)) = ad
	ei = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ei {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ei + 1
	if ei == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ei
	if ei != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aa:
	pG = 0
	pH = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[1])))
	DJ = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[129])))
	DK = m.Env.PyDict_SetItem(m, DI, DJ, a0)
	a = m.M
	if pG <= DK {
		goto fb
	}
	s = 201
	t = a0
	u = pG
	goto b
cf:
	hh = 0
	E = tJ
	F = tK
	G = hh
	H = hh
	I = tL
	J = hh
	goto f
fb:
	pI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < pI {
		goto cg
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = pJ
	if pJ != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cg:
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 == 0 {
		g = 1
		h = 222
		goto a
	}
	pK = 0
	pL = 222
	pM = m.G1
	DL = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[67])))
	DM = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[79])))
	DN = m.Env.PyDict_SetItem(m, a1, DL, DM)
	a = m.M
	if DN < pK {
		s = pL
		t = a1
		u = pK
		goto b
	}
	gX = 0
	ej = m.G1
	DO = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[131])))
	DP = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[64])))
	DQ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[1])))
	DR = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[132])))
	bs = Fn4391(m, ej+733248, gX, DO, DP, DQ, DR)
	a = m.M
	if bs == gX {
		s = pL
		t = a1
		u = gX
		goto b
	}
	DS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+76)) = a1
	ek = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ek {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ek + 1
	if ek == 1073741823 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ek
	if ek != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ab:
	pN = 0
	pO = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[1])))
	DU = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[131])))
	DV = m.Env.PyDict_SetItem(m, DT, DU, bs)
	a = m.M
	if !(pN <= DV) {
		U = bs
		V = 222
		W = pN
		goto h
	}
	pP = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < pP {
		goto ch
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = pQ
	if pQ != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ch:
	a2 = m.Env.PyDict_New(m)
	a = m.M
	if a2 == 0 {
		g = 1
		h = 238
		goto a
	}
	pR = 0
	pS = 238
	pT = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[67])))
	DX = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[35])))
	DY = m.Env.PyDict_SetItem(m, a2, DW, DX)
	a = m.M
	if DY < pR {
		aP = a2
		aQ = pS
		aR = pR
		goto l
	}
	gY = 0
	el = m.G1
	DZ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[133])))
	D0 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[64])))
	D1 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[1])))
	D2 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[134])))
	bt = Fn4391(m, el+733264, gY, DZ, D0, D1, D2)
	a = m.M
	if bt == gY {
		tJ = a2
		tK = pS
		tL = gY
		goto cf
	}
	D3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+76)) = a2
	em = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < em {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = em + 1
	if em == 1073741823 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = em
	if em != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ac:
	gZ = 0
	pU = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[1])))
	D5 = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[133])))
	D6 = m.Env.PyDict_SetItem(m, D4, D5, bt)
	a = m.M
	if !(gZ <= D6) {
		s = 238
		t = bt
		u = gZ
		goto b
	}
	pV = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < pV {
		goto ci
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = pW
	if pW != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ci:
	D7 = m.G1
	D8 = *(*int32)(unsafe.Add(a, uint32(D7)+uint32(_consts[32])))
	a3 = Fn4384(m, D8)
	a = m.M
	if a3 == 0 {
		g = 1
		h = 251
		goto a
	}
	D9 = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[57])))
	b8 = Fn4384(m, Ea)
	a = m.M
	if b8 == 0 {
		s = 251
		t = a3
		u = gZ
		goto b
	}
	g0 = 0
	pX = 251
	Eb = m.G1
	Ec = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[59])))
	dq = Fn4384(m, Ec)
	a = m.M
	if dq == g0 {
		hj = b8
		hk = pX
		hl = a3
		hm = g0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b8
	dr = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if dr == 0 {
		E = b8
		F = pX
		G = 0
		H = a3
		I = dq
		J = g0
		goto f
	}
	pY = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < pY {
		goto cj
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = pZ
	if pZ != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cj:
	p0 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < p0 {
		goto ck
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = p1
	if p1 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
ck:
	ds = Fn4387(m, a3, dr)
	a = m.M
	if ds == 0 {
		fJ = 251
		fK = a3
		fL = dr
		goto B
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < p2 {
		goto cl
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = p3
	if p3 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cl:
	p4 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < p4 {
		goto cm
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = p5
	if p5 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ds
	A = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if A == 0 {
		p6 = 0
		e9 = 251
		fa = p6
		fb = ds
		fc = p6
		goto aw
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < p7 {
		goto cn
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = p8
	if p8 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
cn:
	p9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < p9 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = p9 + 1
fc:
	g1 = 251
	e = Fn4388(m, A)
	a = m.M
	if e == 0 {
		qa = 0
		ar = g1
		as = qa
		at = qa
		au = A
		av = A
		goto m
	}
	qb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < qb {
		goto co
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = qc
	if qc != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
co:
	g2 = 0
	f = Fn4389(m, e)
	a = m.M
	if f == g2 {
		cq = g1
		cr = g2
		cs = e
		ct = A
		goto q
	}
	g3 = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[135])))
	Ed = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[64])))
	Ee = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[136])))
	c = Fn4390(m, f, e, qd, qd, Ed, Ee)
	a = m.M
	if c == 0 {
		ar = g1
		as = g2
		at = e
		au = A
		av = f
		goto m
	}
	if e == A {
		goto cp
	}
	qe = 0
	Ef = m.G1
	Eg = m.Env.PyDict_SetItemString(m, c, Ef+106098, A)
	a = m.M
	if qe <= Eg {
		goto cp
	}
	tF = 251
	tG = qe
	tH = A
fd:
	tI = 0
	j = c
	k = tF
	l = tI
	n = tG
	o = e
	p = tH
	q = f
	r = tI
	goto c
cp:
	qf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < qf {
		goto cq
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = qg
	if qg != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cq:
	dt = 251
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		tE = dt
		goto fe
	}
	qh = 0
	qi = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[137])))
	Ei = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[57])))
	Ej = m.Env.PyDict_SetItem(m, ap, Eh, Ei)
	a = m.M
	if Ej < qh {
		dx = dt
		dy = ap
		dz = qh
		goto s
	}
	qj = 0
	qk = m.G1
	Ek = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[138])))
	El = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[59])))
	Em = m.Env.PyDict_SetItem(m, ap, Ek, El)
	a = m.M
	if Em < qj {
		dx = dt
		dy = ap
		dz = qj
		goto s
	}
	En = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Eo = m.G9
	Ep = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(Ep)+uint32(_consts[139])))
	if En != Eo {
		goto ff
	}
	Eq = m.Env.PyDict_SetItem(m, c, ql, ap)
	a = m.M
	qm = Eq
fg:
	qn = 0
	if qm < qn {
		dx = dt
		dy = ap
		dz = qn
		goto s
	}
	qo = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < qo {
		goto cr
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = qp
	if qp != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cr:
	Es = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(Es)+uint32(_consts[24])))
	du = Fn4384(m, Et)
	a = m.M
	if du != 0 {
		goto fh
	}
	tE = 261
fe:
	O = c
	P = tE
	Q = 0
	R = e
	S = f
	goto g
s:
	tD = 0
	j = c
	k = dx
	l = tD
	n = tD
	o = e
	p = dy
	q = f
	r = dz
	goto c
ff:
	Er = m.Env.PyObject_SetItem(m, c, ql, ap)
	a = m.M
	qm = Er
	goto fg
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = du
	B = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if B == 0 {
		tF = 261
		tG = 0
		tH = du
		goto fd
	}
	qq = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < qq {
		goto cs
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = qr
	if qr != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
cs:
	qs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < qs {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = qs + 1
fi:
	v = Fn4388(m, B)
	a = m.M
	if v == 0 {
		qt = 0
		j = c
		k = 261
		l = B
		n = qt
		o = e
		p = B
		q = f
		r = qt
		goto c
	}
	qu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < qu {
		goto ct
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = qv
	if qv != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ct:
	w = Fn4389(m, v)
	a = m.M
	if w == 0 {
		af = c
		ag = 261
		ah = B
		ai = e
		aj = f
		ak = v
		goto i
	}
	fG = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[140])))
	Ev = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[141])))
	Ew = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[64])))
	Ex = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[142])))
	i = Fn4390(m, w, v, Eu, Ev, Ew, Ex)
	a = m.M
	if i == 0 {
		j = c
		k = 261
		l = B
		n = 0
		o = e
		p = w
		q = f
		r = v
		goto c
	}
	if v == B {
		goto fj
	}
	Ey = m.G1
	Ez = m.Env.PyDict_SetItemString(m, i, Ey+106098, B)
	a = m.M
	if !(0 <= Ez) {
		j = c
		k = 261
		l = B
		n = i
		o = e
		p = w
		q = f
		r = v
		goto c
	}
fj:
	qw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < qw {
		goto cu
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = qx
	if qx != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cu:
	EA = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[25])))
	en = Fn4384(m, EB)
	a = m.M
	if en == 0 {
		goto cv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	b9 = Fn4386(m, en, b+52, -2147483648)
	a = m.M
	qy = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < qy {
		goto cw
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = qz
	if qz != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
cw:
	if b9 == 0 {
		goto cv
	}
	EC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ED = m.G9
	EE = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[143])))
	if EC != ED {
		goto fk
	}
	EF = m.Env.PyDict_SetItem(m, i, qA, b9)
	a = m.M
	qB = EF
fl:
	if 0 <= qB {
		goto fm
	}
	j = c
	k = 282
	l = b9
	n = i
	o = e
	p = w
	q = f
	r = v
	goto c
cv:
	j = c
	k = 282
	l = 0
	n = i
	o = e
	p = w
	q = f
	r = v
	goto c
fk:
	EG = m.Env.PyObject_SetItem(m, i, qA, b9)
	a = m.M
	qB = EG
	goto fl
fm:
	qC = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < qC {
		goto cx
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = qD
	if qD != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cx:
	qE = 0
	EH = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[25])))
	eo = Fn4384(m, EI)
	a = m.M
	if eo == 0 {
		j = c
		k = 283
		l = qE
		n = i
		o = e
		p = w
		q = f
		r = v
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ca = Fn4386(m, eo, b+52, -2147483648)
	a = m.M
	qF = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < qF {
		goto cy
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = qG
	if qG != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
cy:
	if ca == 0 {
		j = c
		k = 283
		l = qE
		n = i
		o = e
		p = w
		q = f
		r = v
		goto c
	}
	EJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	EK = m.G9
	EL = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[144])))
	if EJ != EK {
		goto fn
	}
	EM = m.Env.PyDict_SetItem(m, i, qH, ca)
	a = m.M
	qI = EM
fo:
	if 0 <= qI {
		goto fp
	}
	j = c
	k = 283
	l = ca
	n = i
	o = e
	p = w
	q = f
	r = v
	goto c
fn:
	EN = m.Env.PyObject_SetItem(m, i, qH, ca)
	a = m.M
	qI = EN
	goto fo
fp:
	qJ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < qJ {
		goto cz
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = qK
	if qK != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
cz:
	qL = 0
	EO = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(EO)+uint32(_consts[25])))
	ep = Fn4384(m, EP)
	a = m.M
	if ep == 0 {
		j = c
		k = 284
		l = qL
		n = i
		o = e
		p = w
		q = f
		r = v
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	cb = Fn4386(m, ep, b+52, -2147483648)
	a = m.M
	qM = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < qM {
		goto cA
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = qN
	if qN != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
cA:
	if cb == 0 {
		j = c
		k = 284
		l = qL
		n = i
		o = e
		p = w
		q = f
		r = v
		goto c
	}
	EQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ER = m.G9
	ES = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[145])))
	if EQ != ER {
		goto fq
	}
	ET = m.Env.PyDict_SetItem(m, i, qO, cb)
	a = m.M
	qP = ET
fr:
	if 0 <= qP {
		goto fs
	}
	j = c
	k = 284
	l = cb
	n = i
	o = e
	p = w
	q = f
	r = v
	goto c
fq:
	EU = m.Env.PyObject_SetItem(m, i, qO, cb)
	a = m.M
	qP = EU
	goto fr
fs:
	qQ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < qQ {
		goto cB
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = qR
	if qR != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
cB:
	qS = 0
	EV = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[25])))
	eq = Fn4384(m, EW)
	a = m.M
	if eq == 0 {
		j = c
		k = 285
		l = qS
		n = i
		o = e
		p = w
		q = f
		r = v
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	cc = Fn4386(m, eq, b+52, -2147483648)
	a = m.M
	qT = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < qT {
		goto cC
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = qU
	if qU != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
cC:
	if cc == 0 {
		j = c
		k = 285
		l = qS
		n = i
		o = e
		p = w
		q = f
		r = v
		goto c
	}
	EX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	EY = m.G9
	EZ = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[146])))
	if EX != EY {
		goto ft
	}
	E0 = m.Env.PyDict_SetItem(m, i, qV, cc)
	a = m.M
	qW = E0
fu:
	if 0 <= qW {
		goto fv
	}
	j = c
	k = 285
	l = cc
	n = i
	o = e
	p = w
	q = f
	r = v
	goto c
ft:
	E1 = m.Env.PyObject_SetItem(m, i, qV, cc)
	a = m.M
	qW = E1
	goto fu
fv:
	qX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < qX {
		goto cD
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = qY
	if qY != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
cD:
	qZ = 0
	E2 = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)+uint32(_consts[25])))
	er = Fn4384(m, E3)
	a = m.M
	if er == 0 {
		j = c
		k = 286
		l = qZ
		n = i
		o = e
		p = w
		q = f
		r = v
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	cd = Fn4386(m, er, b+52, -2147483648)
	a = m.M
	q0 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < q0 {
		goto cE
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = q1
	if q1 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
cE:
	if cd == 0 {
		j = c
		k = 286
		l = qZ
		n = i
		o = e
		p = w
		q = f
		r = v
		goto c
	}
	E4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	E5 = m.G9
	E6 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[147])))
	if E4 != E5 {
		goto fw
	}
	E7 = m.Env.PyDict_SetItem(m, i, q2, cd)
	a = m.M
	q3 = E7
fx:
	if 0 <= q3 {
		goto fy
	}
	j = c
	k = 286
	l = cd
	n = i
	o = e
	p = w
	q = f
	r = v
	goto c
fw:
	E8 = m.Env.PyObject_SetItem(m, i, q2, cd)
	a = m.M
	q3 = E8
	goto fx
fy:
	q4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < q4 {
		goto cF
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = q5
	if q5 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
cF:
	E9 = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[140])))
	bu = Fn4392(m, w, Fa, v, i)
	a = m.M
	if bu == 0 {
		j = c
		k = 261
		l = 0
		n = i
		o = e
		p = w
		q = f
		r = v
		goto c
	}
	Fb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	Fc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fd = m.G9
	Fe = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[140])))
	if Fc != Fd {
		goto fz
	}
	Ff = m.Env.PyDict_SetItem(m, c, q6, bu)
	a = m.M
	q7 = Ff
fA:
	if 0 <= q7 {
		goto fB
	}
	j = c
	k = 261
	l = bu
	n = i
	o = e
	p = w
	q = f
	r = v
	goto c
fz:
	Fg = m.Env.PyObject_SetItem(m, c, q6, bu)
	a = m.M
	q7 = Fg
	goto fA
fB:
	q8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < q8 {
		goto cG
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = q9
	if q9 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cG:
	ra = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ra {
		goto cH
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = rb
	if rb != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cH:
	rc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < rc {
		goto cI
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = rd
	if rd != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cI:
	re = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < re {
		goto cJ
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = rf
	if rf != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
cJ:
	Fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fi = m.G9
	rg = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[148])))
	ri = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[77])))
	if Fh != Fi {
		goto fC
	}
	Fj = m.Env.PyDict_SetItem(m, c, ri, rh)
	a = m.M
	rj = Fj
fD:
	g4 = 0
	if g4 <= rj {
		goto fE
	}
	O = c
	P = 288
	Q = g4
	R = e
	S = f
	goto g
fC:
	Fk = m.Env.PyObject_SetItem(m, c, ri, rh)
	a = m.M
	rj = Fk
	goto fD
fE:
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		O = c
		P = 302
		Q = g4
		R = e
		S = f
		goto g
	}
	rk = 0
	rl = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[149])))
	Fm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[150])))
	Fn = m.Env.PyDict_SetItem(m, aq, Fl, Fm)
	a = m.M
	if Fn < rk {
		eR = rk
		goto w
	}
	rm = 0
	rn = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[151])))
	Fp = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[66])))
	Fq = m.Env.PyDict_SetItem(m, aq, Fo, Fp)
	a = m.M
	if Fq < rm {
		eR = rm
		goto w
	}
	ro = 0
	rp = m.G1
	Fr = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[152])))
	Fs = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[153])))
	Ft = m.Env.PyDict_SetItem(m, aq, Fr, Fs)
	a = m.M
	if Ft < ro {
		eR = ro
		goto w
	}
	rq = 0
	rr = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[67])))
	Fv = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[68])))
	Fw = m.Env.PyDict_SetItem(m, aq, Fu, Fv)
	a = m.M
	if Fw < rq {
		eR = rq
		goto w
	}
	g5 = 0
	es = m.G1
	Fx = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[154])))
	Fy = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[64])))
	Fz = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[1])))
	FA = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[155])))
	aL = Fn4391(m, es+733280, g5, Fx, Fy, Fz, FA)
	a = m.M
	if aL == g5 {
		eR = g5
		goto w
	}
	FB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	FC = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(aL)+64)) = g6
	rs = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < rs {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(g6))) = rs + 1
fF:
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = aq
	et = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < et {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = et + 1
	if et == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = et
	if et != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ad:
	FD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	FE = m.G9
	FF = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[156])))
	if FD != FE {
		goto fG
	}
	FG = m.Env.PyDict_SetItem(m, c, rt, aL)
	a = m.M
	ru = FG
fH:
	rv = 0
	if rv <= ru {
		goto fI
	}
	a9 = 302
	ba = rv
	bb = aL
p:
	tC = 0
	j = c
	k = a9
	l = ba
	n = tC
	o = e
	p = bb
	q = f
	r = tC
	goto c
w:
	af = c
	ag = 302
	ah = eR
	ai = e
	aj = f
	ak = aq
	goto i
fG:
	FH = m.Env.PyObject_SetItem(m, c, rt, aL)
	a = m.M
	ru = FH
	goto fH
fI:
	rw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < rw {
		goto cK
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = rx
	if rx != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cK:
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv == 0 {
		O = c
		P = 322
		Q = 0
		R = e
		S = f
		goto g
	}
	ry = 0
	rz = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[67])))
	FJ = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[68])))
	FK = m.Env.PyDict_SetItem(m, bv, FI, FJ)
	a = m.M
	if FK < ry {
		goto cL
	}
	eu = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[157])))
	FM = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[64])))
	FN = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[1])))
	FO = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[158])))
	a4 = Fn4391(m, eu+733296, 8, FL, FM, FN, FO)
	a = m.M
	if a4 == 0 {
		goto cL
	}
	FP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+76)) = bv
	ev = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ev {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ev + 1
	if ev == 1073741823 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ev
	if ev != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ae:
	FQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	FR = m.G9
	FS = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[159])))
	if FQ != FR {
		goto fJ
	}
	FT = m.Env.PyDict_SetItem(m, c, rA, a4)
	a = m.M
	rB = FT
fK:
	rC = 0
	if rC <= rB {
		goto fL
	}
	rD = 0
	j = c
	k = 322
	l = rC
	n = rD
	o = e
	p = rD
	q = f
	r = a4
	goto c
cL:
	dx = 322
	dy = bv
	dz = ry
	goto s
fJ:
	FU = m.Env.PyObject_SetItem(m, c, rA, a4)
	a = m.M
	rB = FU
	goto fK
fL:
	rE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < rE {
		goto cM
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = rF
	if rF != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cM:
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		O = c
		P = 337
		Q = 0
		R = e
		S = f
		goto g
	}
	rG = 0
	rH = m.G1
	FV = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[67])))
	FW = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[68])))
	FX = m.Env.PyDict_SetItem(m, bw, FV, FW)
	a = m.M
	if FX < rG {
		tB = rG
		goto cN
	}
	g7 = 0
	ew = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[160])))
	FZ = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[64])))
	F0 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[1])))
	F1 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[161])))
	a5 = Fn4391(m, ew+733312, g7, FY, FZ, F0, F1)
	a = m.M
	if a5 == g7 {
		tB = g7
		goto cN
	}
	F2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+76)) = bw
	ex = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ex {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ex + 1
	if ex == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ex
	if ex != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
af:
	F3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F4 = m.G9
	F5 = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[91])))
	if F3 != F4 {
		goto fM
	}
	F6 = m.Env.PyDict_SetItem(m, c, rI, a5)
	a = m.M
	rJ = F6
fN:
	rK = 0
	if rK <= rJ {
		goto fO
	}
	a9 = 337
	ba = rK
	bb = a5
	goto p
cN:
	af = c
	ag = 337
	ah = tB
	ai = e
	aj = f
	ak = bw
	goto i
fM:
	F7 = m.Env.PyObject_SetItem(m, c, rI, a5)
	a = m.M
	rJ = F7
	goto fN
fO:
	rL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < rL {
		goto cO
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = rM
	if rM != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cO:
	bx = m.Env.PyDict_New(m)
	a = m.M
	if bx == 0 {
		O = c
		P = 350
		Q = 0
		R = e
		S = f
		goto g
	}
	rN = 0
	rO = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[67])))
	F9 = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[150])))
	Ga = m.Env.PyDict_SetItem(m, bx, F8, F9)
	a = m.M
	if Ga < rN {
		tA = rN
		goto cP
	}
	g8 = 0
	ey = m.G1
	Gb = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[162])))
	Gc = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[64])))
	Gd = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[1])))
	Ge = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[163])))
	ce = Fn4391(m, ey+733328, g8, Gb, Gc, Gd, Ge)
	a = m.M
	if ce == g8 {
		tA = g8
		goto cP
	}
	Gf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+76)) = bx
	ez = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ez {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ez + 1
	if ez == 1073741823 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ez
	if ez != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ag:
	rP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rP
	Gg = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ce
	cf = Fn4386(m, Gh, b+52, -2147483647)
	a = m.M
	rQ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < rQ {
		goto cQ
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = rR
	if rR != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
cQ:
	if cf != 0 {
		goto fP
	}
	E = c
	F = 350
	G = 0
	H = e
	I = f
	J = rP
	goto f
cP:
	E = c
	F = 350
	G = bx
	H = e
	I = f
	J = tA
	goto f
fP:
	Gi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Gj = m.G9
	Gk = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[149])))
	if Gi != Gj {
		goto fQ
	}
	Gl = m.Env.PyDict_SetItem(m, c, rS, cf)
	a = m.M
	rT = Gl
fR:
	rU = 0
	if rU <= rT {
		goto fS
	}
	a9 = 350
	ba = rU
	bb = cf
	goto p
fQ:
	Gm = m.Env.PyObject_SetItem(m, c, rS, cf)
	a = m.M
	rT = Gm
	goto fR
fS:
	rV = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < rV {
		goto cR
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = rW
	if rW != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
cR:
	by = m.Env.PyDict_New(m)
	a = m.M
	if by == 0 {
		O = c
		P = 358
		Q = 0
		R = e
		S = f
		goto g
	}
	rX = 0
	rY = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[67])))
	Go = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[164])))
	Gp = m.Env.PyDict_SetItem(m, by, Gn, Go)
	a = m.M
	if Gp < rX {
		tz = rX
		goto cS
	}
	g9 = 0
	eA = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[165])))
	Gr = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[64])))
	Gs = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[1])))
	Gt = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[166])))
	cg = Fn4391(m, eA+733344, g9, Gq, Gr, Gs, Gt)
	a = m.M
	if cg == g9 {
		tz = g9
		goto cS
	}
	Gu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+76)) = by
	eB = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = eB + 1
	if eB == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = eB
	if eB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ah:
	rZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rZ
	Gv = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg
	ch = Fn4386(m, Gw, b+52, -2147483647)
	a = m.M
	r0 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < r0 {
		goto cT
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = r1
	if r1 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
cT:
	if ch != 0 {
		goto fT
	}
	E = c
	F = 358
	G = 0
	H = e
	I = f
	J = rZ
	goto f
cS:
	af = c
	ag = 358
	ah = tz
	ai = e
	aj = f
	ak = by
	goto i
fT:
	Gx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Gy = m.G9
	Gz = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[167])))
	if Gx != Gy {
		goto fU
	}
	GA = m.Env.PyDict_SetItem(m, c, r2, ch)
	a = m.M
	r3 = GA
fV:
	r4 = 0
	if r4 <= r3 {
		goto fW
	}
	a9 = 358
	ba = r4
	bb = ch
	goto p
fU:
	GB = m.Env.PyObject_SetItem(m, c, r2, ch)
	a = m.M
	r3 = GB
	goto fV
fW:
	r5 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < r5 {
		goto cU
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = r6
	if r6 != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cU:
	bz = m.Env.PyDict_New(m)
	a = m.M
	if bz == 0 {
		O = c
		P = 384
		Q = 0
		R = e
		S = f
		goto g
	}
	r7 = 0
	r8 = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[67])))
	GD = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[168])))
	GE = m.Env.PyDict_SetItem(m, bz, GC, GD)
	a = m.M
	if GE < r7 {
		ty = r7
		goto cV
	}
	ha = 0
	eC = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[169])))
	GG = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[64])))
	GH = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[1])))
	GI = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[170])))
	ci = Fn4391(m, eC+733360, ha, GF, GG, GH, GI)
	a = m.M
	if ci == ha {
		ty = ha
		goto cV
	}
	GJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+76)) = bz
	eD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = eD + 1
	if eD == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = eD
	if eD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ai:
	r9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r9
	GK = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ci
	cj = Fn4386(m, GL, b+52, -2147483647)
	a = m.M
	sa = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < sa {
		goto cW
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = sb
	if sb != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
cW:
	if cj != 0 {
		goto fX
	}
	E = c
	F = 384
	G = 0
	H = e
	I = f
	J = r9
	goto f
cV:
	af = c
	ag = 384
	ah = bz
	ai = e
	aj = f
	ak = ty
	goto i
fX:
	GM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	GN = m.G9
	GO = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[151])))
	if GM != GN {
		goto fY
	}
	GP = m.Env.PyDict_SetItem(m, c, sc, cj)
	a = m.M
	sd = GP
fZ:
	se = 0
	if se <= sd {
		goto f0
	}
	a9 = 384
	ba = se
	bb = cj
	goto p
fY:
	GQ = m.Env.PyObject_SetItem(m, c, sc, cj)
	a = m.M
	sd = GQ
	goto fZ
f0:
	sf = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < sf {
		goto cX
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = sg
	if sg != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
cX:
	bA = m.Env.PyDict_New(m)
	a = m.M
	if bA == 0 {
		O = c
		P = 389
		Q = 0
		R = e
		S = f
		goto g
	}
	sh = 0
	si = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[67])))
	GS = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[112])))
	GT = m.Env.PyDict_SetItem(m, bA, GR, GS)
	a = m.M
	if GT < sh {
		tx = sh
		goto cY
	}
	hb = 0
	eE = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[171])))
	GV = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[64])))
	GW = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[1])))
	GX = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[172])))
	ck = Fn4391(m, eE+733376, hb, GU, GV, GW, GX)
	a = m.M
	if ck == hb {
		tx = hb
		goto cY
	}
	GY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+76)) = bA
	eF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eF {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eF + 1
	if eF == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eF
	if eF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aj:
	sj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sj
	GZ = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck
	cl = Fn4386(m, G4, b+52, -2147483647)
	a = m.M
	sk = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < sk {
		goto cZ
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = sl
	if sl != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
cZ:
	if cl != 0 {
		goto f1
	}
	E = c
	F = 389
	G = 0
	H = e
	I = f
	J = sj
	goto f
cY:
	E = c
	F = 389
	G = bA
	H = e
	I = f
	J = tx
	goto f
f1:
	G5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ha = m.G9
	Hb = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[173])))
	if G5 != Ha {
		goto f2
	}
	Hc = m.Env.PyDict_SetItem(m, c, sm, cl)
	a = m.M
	sn = Hc
f3:
	so = 0
	if so <= sn {
		goto f4
	}
	a9 = 389
	ba = so
	bb = cl
	goto p
f2:
	Hd = m.Env.PyObject_SetItem(m, c, sm, cl)
	a = m.M
	sn = Hd
	goto f3
f4:
	sp = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < sp {
		goto c0
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = sq
	if sq != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
c0:
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		O = c
		P = 410
		Q = 0
		R = e
		S = f
		goto g
	}
	sr = 0
	ss = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[67])))
	Hf = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[57])))
	Hg = m.Env.PyDict_SetItem(m, bB, He, Hf)
	a = m.M
	if Hg < sr {
		tw = sr
		goto c1
	}
	hc = 0
	eG = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[174])))
	Hi = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[64])))
	Hj = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[1])))
	Hk = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[175])))
	cm = Fn4391(m, eG+733392, hc, Hh, Hi, Hj, Hk)
	a = m.M
	if cm == hc {
		tw = hc
		goto c1
	}
	Hl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+76)) = bB
	eH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eH {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eH + 1
	if eH == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eH
	if eH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ak:
	st = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = st
	Hm = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cm
	cn = Fn4386(m, Hn, b+52, -2147483647)
	a = m.M
	su = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < su {
		goto c2
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = sv
	if sv != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
c2:
	if cn != 0 {
		goto f5
	}
	E = c
	F = 410
	G = 0
	H = e
	I = f
	J = st
	goto f
c1:
	af = c
	ag = 410
	ah = tw
	ai = e
	aj = f
	ak = bB
	goto i
f5:
	Ho = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Hp = m.G9
	Hq = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[176])))
	if Ho != Hp {
		goto f6
	}
	Hr = m.Env.PyDict_SetItem(m, c, sw, cn)
	a = m.M
	sx = Hr
f7:
	sy = 0
	if sy <= sx {
		goto f8
	}
	a9 = 410
	ba = sy
	bb = cn
	goto p
f6:
	Hs = m.Env.PyObject_SetItem(m, c, sw, cn)
	a = m.M
	sx = Hs
	goto f7
f8:
	sz = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < sz {
		goto c3
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = sA
	if sA != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
c3:
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		O = c
		P = 432
		Q = 0
		R = e
		S = f
		goto g
	}
	sB = 0
	sC = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[67])))
	Hu = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[59])))
	Hv = m.Env.PyDict_SetItem(m, bC, Ht, Hu)
	a = m.M
	if Hv < sB {
		tv = sB
		goto c4
	}
	hd = 0
	eI = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[177])))
	Hx = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[64])))
	Hy = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[1])))
	Hz = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[178])))
	co = Fn4391(m, eI+733408, hd, Hw, Hx, Hy, Hz)
	a = m.M
	if co == hd {
		tv = hd
		goto c4
	}
	HA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+76)) = bC
	eJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eJ + 1
	if eJ == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eJ
	if eJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
al:
	sD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sD
	HB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co
	cp = Fn4386(m, HC, b+52, -2147483647)
	a = m.M
	sE = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < sE {
		goto c5
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = sF
	if sF != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
c5:
	if cp != 0 {
		goto f9
	}
	E = c
	F = 432
	G = 0
	H = e
	I = f
	J = sD
	goto f
c4:
	af = c
	ag = 432
	ah = bC
	ai = e
	aj = f
	ak = tv
	goto i
f9:
	HD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	HE = m.G9
	HF = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[179])))
	if HD != HE {
		goto ga
	}
	HG = m.Env.PyDict_SetItem(m, c, sG, cp)
	a = m.M
	sH = HG
gb:
	sI = 0
	if sI <= sH {
		goto gc
	}
	a9 = 432
	ba = sI
	bb = cp
	goto p
ga:
	HH = m.Env.PyObject_SetItem(m, c, sG, cp)
	a = m.M
	sH = HH
	goto gb
gc:
	sJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < sJ {
		goto c6
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = sK
	if sK != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
c6:
	bD = m.Env.PyDict_New(m)
	a = m.M
	if bD == 0 {
		O = c
		P = 447
		Q = 0
		R = e
		S = f
		goto g
	}
	sL = 0
	sM = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[67])))
	HJ = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[68])))
	HK = m.Env.PyDict_SetItem(m, bD, HI, HJ)
	a = m.M
	if HK < sL {
		goto c7
	}
	eK = m.G1
	HL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[180])))
	HM = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[64])))
	HN = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[1])))
	HO = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[181])))
	a6 = Fn4391(m, eK+733424, 8, HL, HM, HN, HO)
	a = m.M
	if a6 == 0 {
		goto c7
	}
	HP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+76)) = bD
	eL = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eL {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eL + 1
	if eL == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eL
	if eL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
am:
	HQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	HR = m.G9
	HS = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[182])))
	if HQ != HR {
		goto gd
	}
	HT = m.Env.PyDict_SetItem(m, c, sN, a6)
	a = m.M
	sO = HT
ge:
	sP = 0
	if sP <= sO {
		goto gf
	}
	sQ = 0
	j = c
	k = 447
	l = sP
	n = sQ
	o = e
	p = sQ
	q = f
	r = a6
	goto c
c7:
	dx = 447
	dy = bD
	dz = sL
	goto s
gd:
	HU = m.Env.PyObject_SetItem(m, c, sN, a6)
	a = m.M
	sO = HU
	goto ge
gf:
	sR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < sR {
		goto c8
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = sS
	if sS != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
c8:
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		O = c
		P = 456
		Q = 0
		R = e
		S = f
		goto g
	}
	sT = 0
	sU = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[67])))
	HW = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[183])))
	HX = m.Env.PyDict_SetItem(m, bE, HV, HW)
	a = m.M
	if HX < sT {
		tu = sT
		goto c9
	}
	he = 0
	eM = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[184])))
	HZ = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[64])))
	H0 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[1])))
	H1 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[185])))
	a7 = Fn4391(m, eM+733440, he, HY, HZ, H0, H1)
	a = m.M
	if a7 == he {
		tu = he
		goto c9
	}
	H2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+76)) = bE
	eN = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eN + 1
	if eN == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eN
	if eN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
an:
	H3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H4 = m.G9
	H5 = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[186])))
	if H3 != H4 {
		goto gg
	}
	H6 = m.Env.PyDict_SetItem(m, c, sV, a7)
	a = m.M
	sW = H6
gh:
	sX = 0
	if sX <= sW {
		goto gi
	}
	a9 = 456
	ba = sX
	bb = a7
	goto p
c9:
	af = c
	ag = 456
	ah = tu
	ai = e
	aj = f
	ak = bE
	goto i
gg:
	H7 = m.Env.PyObject_SetItem(m, c, sV, a7)
	a = m.M
	sW = H7
	goto gh
gi:
	sY = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < sY {
		goto da
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = sZ
	if sZ != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
da:
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		O = c
		P = 460
		Q = 0
		R = e
		S = f
		goto g
	}
	s0 = 0
	s1 = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[67])))
	H9 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[168])))
	Ia = m.Env.PyDict_SetItem(m, bF, H8, H9)
	a = m.M
	if Ia < s0 {
		tt = s0
		goto db
	}
	hf = 0
	eO = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[187])))
	Ic = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[64])))
	Id = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[1])))
	Ie = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[188])))
	a8 = Fn4391(m, eO+733456, hf, Ib, Ic, Id, Ie)
	a = m.M
	if a8 == hf {
		tt = hf
		goto db
	}
	If = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+76)) = bF
	eP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eP + 1
	if eP == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eP
	if eP != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ao:
	Ig = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ih = m.G9
	Ii = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[189])))
	if Ig != Ih {
		goto gj
	}
	Ij = m.Env.PyDict_SetItem(m, c, s2, a8)
	a = m.M
	s3 = Ij
gk:
	s4 = 0
	if s4 <= s3 {
		goto gl
	}
	s5 = 0
	j = c
	k = 460
	l = s4
	n = s5
	o = e
	p = s5
	q = f
	r = a8
	goto c
db:
	dx = 460
	dy = bF
	dz = tt
	goto s
gj:
	Ik = m.Env.PyObject_SetItem(m, c, s2, a8)
	a = m.M
	s3 = Ik
	goto gk
gl:
	s6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < s6 {
		goto dc
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = s7
	if s7 != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
dc:
	s8 = 0
	Il = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[135])))
	bG = Fn4392(m, f, Im, e, c)
	a = m.M
	if bG == 0 {
		hg = 0
		j = c
		k = dt
		l = s8
		n = hg
		o = e
		p = hg
		q = f
		r = hg
		goto c
	}
	In = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	Io = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[33])))
	eQ = Fn4384(m, Ip)
	a = m.M
	if eQ == 0 {
		ts = s8
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bG
	s9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s9
	dv = Fn4386(m, eQ, b+52, -2147483647)
	a = m.M
	ta = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < ta {
		goto de
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = tb
	if tb != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
de:
	if dv == 0 {
		ts = s9
		goto dd
	}
	tc = 0
	td = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[1])))
	Ir = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[135])))
	Is = m.Env.PyDict_SetItem(m, Iq, Ir, dv)
	a = m.M
	if tc <= Is {
		goto gm
	}
	j = c
	k = dt
	l = tc
	n = 0
	o = e
	p = dv
	q = f
	r = bG
	goto c
dd:
	af = c
	ag = 250
	ah = ts
	ai = e
	aj = f
	ak = bG
	goto i
gm:
	te = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < te {
		goto df
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = tf
	if tf != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
df:
	tg = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < tg {
		goto dg
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = th
	if th != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
dg:
	ti = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ti {
		goto dh
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = tj
	if tj != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
dh:
	tk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < tk {
		goto di
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = tl
	if tl != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
di:
	tm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < tm {
		goto dj
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = tn
	if tn != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
dj:
	dw = m.Env.PyDict_New(m)
	a = m.M
	if dw == 0 {
		goto d
	}
	to = 0
	tp = m.G1
	It = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[1])))
	Iu = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[190])))
	Iv = m.Env.PyDict_SetItem(m, It, Iu, dw)
	a = m.M
	if !(to <= Iv) {
		s = 1
		t = dw
		u = to
		goto b
	}
	tq = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < tq {
		goto o
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = tr
	if tr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	goto o
do:
	ID = m.Env.PyErr_Occurred(m)
	a = m.M
	if ID != 0 {
		goto o
	}
	IE = m.G1
	IF = m.G3
	IG = *(*int32)(unsafe.Add(a, uint32(IF)))
	m.Env.PyErr_SetString(m, IG, IE+26528)
	a = m.M
	goto o
dq:
	uN = 0
	goto dr
}
func Fn11347(m *base.Module, l0 int32) int32 {
	a := m.M
	var ao, sz, b, sA, gw, sB, sC, sD, gx, gy, cn, I, gz, gA, gB, gC int32
	var gD, gE, c3, sE, sF, sG, sH, c4, gF, c5, gG, sI, c6, sJ, gH, c7 int32
	var sK, gI, c8, gJ, gK, c9, gL, gM, da, r, aW, gN, gO, db, sL, sM int32
	var aH, co, ap, sN, sO, gP, gQ, sP, gR, gS, dc, aX, sQ, sR, dd, cp int32
	var de, df, cq, cr, dg, dh, cs, di, sS, sT, gT, gU, ct, sU, cu, gV int32
	var gW, sV, gX, gY, dj, cv, gZ, sW, g0, g1, g2, g3, g4, g5, g6, g7 int32
	var dk, dl, sX, sY, sZ, g8, s0, g9, dm, s1, ha, aY, s2, hb, s3, hc int32
	var s4, hd, s5, he, aZ, s6, s7, hf, a0, hg, hh, hi, hj, s8, s9, hk int32
	var ta, tb, hl, tc, a1, a2, hm, hn, ho, hp, hq, td, hr, te, tf, tg int32
	var th, hs, dn, ti, tj, tk, tl, ht, do, tm, tn, hu, hv, to, tp, hw int32
	var tq, hx, tr, hy, ts, hz, tt, hA, tu, hB, J, tv, a3, tw, tx, cw int32
	var hC, hD, hE, ty, tz, tA, dp, hF, hG, aI, tB, tC, cx, hH, hI, hJ int32
	var tD, tE, tF, dq, hK, hL, aJ, tG, tH, cy, hM, hN, hO, tI, tJ, tK int32
	var dr, hP, hQ, aK, a4, tL, tM, ds, hR, tN, tO, tP, dt, hS, hT, du int32
	var tQ, tR, tS, tT, tU, tV, tW, cz, tX, tY, tZ, t0, hU, t1, t2, t3 int32
	var t4, dv, t5, t6, t7, t8, t9, dw, ua, a5, ub, uc, aq, dx, hV, ud int32
	var hW, aL, dy, ue, uf, ug, hX, hY, dz, hZ, h0, dA, uh, a6, ui, uj int32
	var ar, dB, uk, h1, aM, dC, ul, um, un, h2, h3, dD, h4, h5, dE, uo int32
	var a7, up, uq, as, dF, ur, h6, aN, dG, us, ut, uu, h7, h8, dH, h9 int32
	var ia, dI, uv, a8, uw, ux, at, dJ, uy, ib, aO, dK, uz, uA, uB, ic int32
	var id, dL, ie, ig, dM, uC, K, uD, uE, au, dN, uF, ih, aP, ii, uG int32
	var uH, uI, ij, ik, cA, il, im, uJ, uK, aQ, in, io, uL, uM, uN, L int32
	var dO, uO, ip, uP, iq, uQ, uR, av, ir, is, uS, uT, N, uU, it, uV int32
	var iu, uW, uX, dP, iv, iw, uY, aR, ix, iy, iz, iA, iB, dQ, iC, iD int32
	var dR, iE, uZ, u0, u1, iF, iG, u2, u3, O, u4, iH, u5, iI, u6, u7 int32
	var dS, iJ, iK, u8, dT, u, iL, iM, dU, iN, iO, iP, u9, iQ, x, iR int32
	var dV, iS, iT, iU, dW, y, cB, iV, iW, va, l, iX, vb, vc, iY, iZ int32
	var vd, ve, vf, cC, vg, vh, i0, i1, vi, vj, vk, cD, vl, vm, i2, i3 int32
	var vn, vo, vp, cE, vq, vr, i4, i5, vs, vt, vu, cF, vv, vw, i6, i7 int32
	var vx, vy, vz, cG, vA, vB, i8, dX, vC, vD, vE, aw, vF, i9, ja, vG int32
	var vH, vI, jb, jc, jd, je, dY, jf, jg, jh, ji, jj, vJ, vK, P, vL int32
	var jk, vM, jl, vN, vO, dZ, jm, jn, vP, d0, v, jo, jp, d1, jq, jr int32
	var js, vQ, jt, ju, o, d2, jv, jw, jx, d3, jy, jz, vR, n, s, cH int32
	var jA, vS, vT, jB, jC, vU, vV, vW, cI, vX, vY, jD, jE, vZ, v0, v1 int32
	var cJ, v2, v3, jF, jG, v4, v5, v6, cK, v7, v8, jH, jI, v9, wa, wb int32
	var cL, wc, wd, jJ, d4, we, wf, wg, ax, wh, jK, jL, wi, wj, wk, jM int32
	var jN, jO, jP, d5, jQ, jR, jS, jT, jU, jV, a9, wl, wm, wn, wo, ay int32
	var wp, jW, jX, wq, wr, ws, jY, jZ, j0, j1, ba, wt, wu, wv, ww, az int32
	var wx, j2, j3, wy, wz, wA, j4, j5, wB, wC, Q, wD, j6, wE, j7, wF int32
	var wG, d6, j8, j9, d7, ka, d8, wH, wI, R, wJ, kb, wK, kc, wL, wM int32
	var aA, kd, ke, wN, p, d9, kf, kg, kh, ki, kj, kk, kl, km, wO, ea int32
	var i, bb, kn, ko, wP, kp, wQ, h, wR, kq, wS, wT, kr, ks, wU, wV int32
	var wW, kt, wX, wY, wZ, w0, ku, cM, w1, w2, S, w3, kv, w4, kw, w5 int32
	var w6, A, kx, ky, w7, kz, w8, kA, w9, xa, T, kB, kC, xb, xc, xd int32
	var kD, xe, xf, kE, kF, kG, kH, kI, bc, xg, xh, xi, xj, U, xk, xl int32
	var xm, xn, kJ, xo, xp, kK, kL, kM, kN, kO, bd, xq, xr, xs, xt, B int32
	var xu, xv, eb, kP, xw, xx, xy, kQ, xz, xA, kR, kS, kT, kU, be, xB int32
	var xC, xD, xE, V, kV, xF, xG, xH, xI, kW, xJ, xK, kX, kY, kZ, k0 int32
	var bf, xL, xM, xN, xO, W, k1, xP, xQ, xR, xS, k2, xT, xU, k3, k4 int32
	var k5, k6, bg, xV, xW, xX, xY, X, k7, xZ, x0, x1, x2, k8, x3, x4 int32
	var k9, la, lb, lc, bh, x5, x6, x7, x8, Y, ld, x9, ya, yb, yc, le int32
	var yd, ye, lf, lg, lh, li, bi, yf, yg, yh, yi, t, lj, yj, ec, yk int32
	var yl, lk, ym, yn, ll, yo, yp, yq, yr, ys, lm, yt, yu, ln, lo, lp int32
	var lq, bj, yv, yw, yx, yy, Z, lr, yz, yA, yB, yC, ls, yD, yE, lt int32
	var lu, lv, lw, bk, yF, yG, yH, yI, aa, lx, yJ, yK, yL, yM, ly, yN int32
	var yO, lz, lA, lB, lC, bl, yP, yQ, yR, yS, ab, lD, yT, yU, yV, yW int32
	var lE, yX, yY, lF, lG, lH, lI, bm, yZ, y0, y1, y2, C, lJ, y3, y4 int32
	var ed, lK, y5, y6, y7, lL, y8, y9, lM, lN, lO, lP, bn, za, zb, zc int32
	var zd, ac, lQ, ze, zf, zg, zh, lR, zi, zj, lS, lT, lU, lV, bo, zk int32
	var zl, zm, zn, ad, lW, zo, zp, zq, zr, lX, zs, zt, lY, lZ, l1, l2 int32
	var bp, zu, zv, zw, zx, D, l3, zy, zz, ee, l4, zA, zB, zC, l5, zD int32
	var zE, l6, l7, l8, l9, bq, zF, zG, zH, zI, ae, ma, zJ, zK, zL, zM int32
	var mb, zN, zO, mc, md, me, mf, br, zP, zQ, zR, zS, af, mg, zT, zU int32
	var zV, zW, mh, zX, zY, mi, mj, mk, ml, mm, bs, zZ, z0, z1, z2, aS int32
	var z3, z4, z5, aB, mn, mo, mp, z6, z7, z8, mq, z9, Aa, mr, ms, mt int32
	var mu, bt, Ab, Ac, Ad, Ae, ag, mv, Af, Ag, Ah, Ai, mw, Aj, Ak, mx int32
	var my, mz, mA, bu, Al, Am, An, Ao, ah, mB, Ap, Aq, Ar, As, mC, At int32
	var Au, mD, mE, mF, mG, bv, Av, Aw, Ax, Ay, ai, mH, Az, AA, AB, AC int32
	var mI, AD, AE, mJ, mK, mL, mM, bw, AF, AG, AH, AI, aj, mN, AJ, q int32
	var AK, AL, AM, mO, AN, AO, mP, mQ, mR, mS, bx, AP, AQ, AR, AS, ak int32
	var mT, AT, AU, AV, AW, mU, AX, AY, mV, mW, mX, mY, by, AZ, A0, A1 int32
	var A2, al, mZ, A3, A4, A5, A6, m0, A7, A8, m1, m2, m3, m4, bz, A9 int32
	var Ba, Bb, Bc, am, m5, Bd, Be, Bf, Bg, m6, Bh, Bi, m7, m8, m9, na int32
	var Bj, cN, Bk, Bl, aC, Bm, nb, nc, Bn, Bo, Bp, nd, ne, nf, ng, nh int32
	var ni, ef, nj, nk, nl, Bq, Br, bA, cO, cP, Bs, nm, Bt, nn, Bu, Bv int32
	var aD, eg, no, np, nq, nr, ns, nt, nu, aE, nv, bB, an, cQ, eh, nw int32
	var nx, ei, ny, nz, Bw, c, ej, nA, Bx, By, Bz, cR, nB, nC, BA, BB int32
	var nD, nE, nF, BC, BD, nG, nH, BE, BF, BG, nI, BH, BI, BJ, BK, nJ int32
	var nK, BL, BM, BN, nL, BO, BP, BQ, BR, nM, nN, BS, BT, BU, nO, BV int32
	var BW, BX, BY, nP, nQ, nR, bC, BZ, B0, B1, B2, ek, B3, B4, B5, el int32
	var nS, B6, B7, B8, nT, nU, B9, Ca, nV, nW, em, nX, nY, en, bD, Cb int32
	var Cc, Cd, Ce, eo, Cf, Cg, Ch, Ci, nZ, n0, Cj, Ck, n1, n2, ep, n3 int32
	var n4, eq, bE, Cl, Cm, Cn, Co, er, Cp, Cq, Cr, es, n5, Cs, Ct, Cu int32
	var n6, n7, Cv, Cw, n8, n9, et, oa, ob, eu, bF, Cx, Cy, Cz, CA, ev int32
	var CB, CC, CD, CE, oc, od, CF, CG, oe, of, ew, og, oh, ex, bG, CH int32
	var CI, CJ, CK, ey, CL, CM, CN, CO, oi, oj, CP, CQ, ok, ol, ez, om int32
	var on, eA, bH, CR, CS, CT, CU, eB, CV, CW, CX, CY, oo, op, CZ, C0 int32
	var oq, or, eC, os, ot, eD, bI, C1, C2, C3, C4, eE, C5, C6, C7, C8 int32
	var ou, ov, C9, Da, ow, ox, eF, oy, oz, eG, bJ, Db, Dc, Dd, De, eH int32
	var Df, Dg, Dh, Di, oA, oB, Dj, Dk, oC, oD, eI, oE, oF, eJ, bK, Dl int32
	var Dm, Dn, Do, eK, Dp, Dq, Dr, Ds, oG, oH, Dt, Du, oI, oJ, eL, oK int32
	var oL, eM, bL, Dv, Dw, Dx, Dy, eN, Dz, DA, DB, DC, oM, oN, DD, DE int32
	var oO, oP, eO, oQ, oR, eP, bM, DF, DG, DH, DI, eQ, DJ, DK, DL, eR int32
	var oS, DM, DN, DO, oT, oU, DP, DQ, oV, oW, eS, oX, oY, eT, bN, DR int32
	var DS, DT, DU, eU, DV, DW, DX, DY, oZ, o0, DZ, D0, o1, o2, eV, o3 int32
	var o4, eW, bO, D1, D2, D3, D4, eX, D5, D6, D7, D8, o5, o6, D9, Ea int32
	var o7, o8, eY, o9, pa, eZ, bP, Eb, Ec, Ed, Ee, e0, Ef, Eg, Eh, Ei int32
	var pb, pc, Ej, Ek, pd, pe, e1, pf, pg, e2, bQ, El, Em, En, Eo, e3 int32
	var Ep, Eq, Er, Es, ph, pi, Et, Eu, pj, pk, e4, pl, pm, e5, bR, Ev int32
	var Ew, Ex, Ey, e6, Ez, EA, EB, EC, pn, po, ED, EE, pp, pq, e7, pr int32
	var ps, e8, bS, EF, EG, EH, EI, e9, EJ, EK, EL, EM, pt, pu, EN, EO int32
	var pv, pw, fa, px, py, fb, bT, EP, EQ, ER, ES, fc, ET, EU, EV, EW int32
	var pz, pA, EX, EY, pB, pC, fd, pD, pE, fe, bU, EZ, E0, E1, E2, ff int32
	var E3, E4, E5, E6, pF, pG, E7, E8, pH, pI, fg, pJ, pK, fh, bV, E9 int32
	var Fa, Fb, Fc, fi, Fd, Fe, Ff, Fg, pL, pM, Fh, Fi, pN, pO, fj, pP int32
	var pQ, fk, bW, Fj, Fk, Fl, Fm, fl, Fn, Fo, Fp, Fq, pR, pS, Fr, Fs int32
	var pT, pU, fm, pV, pW, fn, bX, Ft, Fu, Fv, Fw, fo, Fx, Fy, Fz, FA int32
	var pX, pY, FB, FC, pZ, p0, fp, p1, p2, fq, bY, FD, FE, FF, FG, fr int32
	var FH, FI, FJ, FK, p3, p4, FL, FM, p5, p6, fs, p7, p8, ft, bZ, FN int32
	var FO, FP, FQ, fu, FR, FS, FT, FU, p9, qa, FV, FW, qb, qc, fv, qd int32
	var qe, fw, b0, FX, FY, FZ, F0, fx, F1, F2, F3, F4, qf, qg, F5, F6 int32
	var qh, qi, fy, qj, qk, fz, b1, F7, F8, F9, Ga, fA, Gb, Gc, Gd, Ge int32
	var ql, qm, Gf, Gg, qn, qo, fB, qp, qq, fC, b2, Gh, Gi, Gj, Gk, fD int32
	var Gl, Gm, Gn, Go, qr, qs, Gp, Gq, qt, qu, fE, qv, qw, fF, b3, Gr int32
	var Gs, Gt, Gu, fG, Gv, Gw, Gx, Gy, qx, qy, Gz, GA, qz, qA, fH, qB int32
	var qC, fI, b4, GB, GC, GD, GE, fJ, GF, GG, GH, GI, qD, qE, GJ, GK int32
	var qF, qG, fK, qH, qI, fL, b5, GL, GM, GN, GO, fM, GP, GQ, GR, GS int32
	var qJ, qK, GT, GU, qL, qM, fN, qN, qO, fO, b6, GV, GW, GX, GY, fP int32
	var GZ, G4, Ha, Hb, qP, qQ, Hc, Hd, qR, qS, fQ, qT, qU, fR, b7, He int32
	var Hf, Hg, Hh, fS, Hi, Hj, Hk, fT, qV, Hl, Hm, Hn, qW, qX, Ho, Hp int32
	var qY, qZ, fU, q0, q1, fV, b8, Hq, Hr, Hs, Ht, fW, Hu, Hv, Hw, Hx int32
	var q2, q3, Hy, Hz, q4, q5, fX, q6, q7, fY, b9, HA, HB, HC, HD, fZ int32
	var HE, HF, HG, HH, q8, q9, HI, HJ, ra, rb, f0, rc, rd, f1, ca, HK int32
	var HL, HM, HN, f2, HO, HP, HQ, HR, re, rf, HS, HT, rg, rh, f3, ri int32
	var rj, f4, cb, HU, HV, HW, HX, f5, HY, HZ, H0, f6, rk, H1, H2, H3 int32
	var rl, rm, H4, H5, rn, ro, f7, rp, rq, f8, cc, H6, H7, H8, H9, f9 int32
	var Ia, Ib, Ic, Id, rr, rs, Ie, If, rt, ru, ga, rv, rw, gb, cd, Ig int32
	var Ih, Ii, Ij, gc, Ik, Il, Im, In, rx, ry, Io, Ip, rz, rA, gd, rB int32
	var rC, ge, ce, Iq, Ir, Is, It, gf, Iu, Iv, Iw, Ix, rD, rE, Iy, Iz int32
	var rF, rG, gg, rH, rI, gh, cf, IA, IB, IC, ID, gi, IE, IF, IG, gj int32
	var rJ, IH, II, IJ, rK, rL, IK, IL, rM, rN, gk, rO, rP, rQ, IM, cS int32
	var IN, cg, gl, IO, rR, rS, IP, IQ, IR, IS, gm, rT, rU, rV, rW, rX int32
	var rY, rZ, r0, r1, aT, r2, r3, IT, IU, IV, r4, r5, j, k, r6, r7 int32
	var r8, r9, aU, aV, sa, w, ch, ci, sb, sc, IW, IX, IY, sd, se, sf int32
	var sg, sh, si, E, F, G, sj, d, e, f, g, cT, sk, sl, cj, ck int32
	var cl, cm, IZ, gn, gp, gq, gr, gs, cU, cV, cW, cX, cY, sm, sn, aF int32
	var z, cZ, c0, aG, c1, so, sp, sq, sr, ss, st, I0, su, I1, I2, gt int32
	var sv, c2, I3, sw, sx, I4, I5, I6, I7, H, I8, I9, sy, gu, gv int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sI, vF, wh, wp, wx, xk, xu, xF, xP, xZ, x9, yj, yz, yJ, yT, y3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ze, zo, zy, zJ, zT, z3, Af, Ap, Az, AJ, AT, A3, Bd, Bm, B3, Cf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Cp, CB, CL, CV, C5, Df, Dp, Dz, DJ, DV, D5, Ef, Ep, Ez, EJ, ET
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = E3, Fd, Fn, Fx, FH, FR, F1, Gb, Gl, Gv, GF, GP, GZ, Hi, Hu, HE
	_, _, _, _, _, _, _ = HO, HY, Ia, Ik, Iu, IE, IO
	ao = 0
	sz = m.G0
	b = sz - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	sA = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[191])))
	if gw == ao {
		goto bP
	}
	if gw == l0 {
		gu = b
		gv = ao
		goto r
	}
	sB = m.G1
	sC = m.G6
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	m.Env.PyErr_SetString(m, sD, sB+122730)
	a = m.M
	gu = b
	gv = -1
r:
	m.G0 = gu + 272
	return gv
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	gx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gx {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gx + 1
bQ:
	gy = m.G1
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[191]))) = l0
	cn = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[192]))) = cn
	I = 1
	if cn == 0 {
		E = I
		goto d
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gz {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = gz + 1
bR:
	gA = m.G1
	gB = m.Env.PyImport_AddModuleRef(m, gA+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[193]))) = gB
	if gB == 0 {
		E = I
		goto d
	}
	gC = m.G1
	gD = m.Env.PyImport_AddModuleRef(m, gC+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[194]))) = gD
	if gD == 0 {
		E = I
		goto d
	}
	gE = 0
	c3 = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[191])))
	sF = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[193])))
	sG = m.Env.PyObject_SetAttrString(m, sE, c3+106005, sF)
	a = m.M
	if sG < gE {
		F = gE
		G = I
		goto e
	}
	sH = m.G7
	c4 = *(*int32)(unsafe.Add(a, uint32(sH)))
	if c4&-65536 == 51314688 {
		goto s
	}
	gF = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(c4) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(c4)>>(uint(gF)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	c5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c5 + 45844
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c5 + 61814
	gG = b + 64
	sI = m.Env.PyOS_snprintf(m, gG, int32(200), c5+92658, b+gF)
	a = m.M
	c6 = 0
	sJ = m.Env.PyErr_WarnEx(m, c6, gG, int32(1))
	a = m.M
	if c6 <= sJ {
		goto s
	}
	gH = 0
	d = c6
	e = 1
	f = gH
	g = gH
a:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cT == 0 {
		goto m
	}
	sk = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < sk {
		goto m
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = sl
	if sl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
m:
	cj = d
	ck = e
	cl = g
	cm = f
i:
	IZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gn = cj
	gp = ck
	gq = IZ
	gr = cl
	gs = cm
bS:
	if gq == 0 {
		aF = gn
		z = b
		cZ = gp
		c0 = gr
		aG = gs
		goto n
	}
	cU = gn
	cV = gp
	cW = gq
	cX = gr
	cY = gs
bT:
	sm = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < sm {
		aF = cU
		z = b
		cZ = cV
		c0 = cX
		aG = cY
		goto n
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = sn
	if sn != 0 {
		aF = cU
		z = b
		cZ = cV
		c0 = cX
		aG = cY
		goto n
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	aF = cU
	z = b
	cZ = cV
	c0 = cX
	aG = cY
n:
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+40))
	if c1 == 0 {
		goto o
	}
	so = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < so {
		goto o
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = sp
	if sp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
o:
	if aG == 0 {
		goto p
	}
	sq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < sq {
		goto p
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = sr
	if sr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
p:
	if aF == 0 {
		goto q
	}
	ss = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ss {
		goto q
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = st
	if st != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	I0 = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[191])))
	if su == 0 {
		goto bU
	}
	I1 = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[192])))
	if c0^1|base.B2i32(I2 == 0) != 0 {
		c2 = su
		goto bV
	}
	gt = m.G1
	Fn11358(m, gt+45839, cZ, gt+2301)
	a = m.M
	sv = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[191])))
	if sv == 0 {
		H = z
		goto f
	}
	c2 = sv
bV:
	I3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[191]))) = 0
	sw = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < sw {
		H = z
		goto f
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = sx
	if sx != 0 {
		H = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	H = z
f:
	I8 = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[191])))
	if I9 != 0 {
		goto bW
	}
	sy = -1
bX:
	gu = H
	gv = sy
	goto r
e:
	sj = 0
	d = F
	e = G
	f = sj
	g = sj
	goto a
d:
	F = 0
	G = E
	goto e
s:
	c7 = 0
	sK = m.G1
	gI = m.Env.PyTuple_New(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[195]))) = gI
	if gI == c7 {
		F = c7
		G = I
		goto e
	}
	c8 = 0
	gJ = m.G1
	gK = m.Env.PyBytes_FromStringAndSize(m, gJ+125401, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[196]))) = gK
	if gK == c8 {
		F = c8
		G = I
		goto e
	}
	c9 = 0
	gL = m.G1
	gM = m.Env.PyUnicode_FromStringAndSize(m, gL+125401, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[197]))) = gM
	if gM == c9 {
		F = c9
		G = I
		goto e
	}
	da = 0
	r = m.Env.PyBytes_FromStringAndSize(m, da, int32(10532))
	a = m.M
	if r == da {
		F = da
		G = I
		goto e
	}
	aW = r + 16
	gN = 0
	gO = gN
	db = gN
bY:
	sL = m.G1
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(sL+530176+db))))
	aH = gO
	co = sM | 65280
	ap = db + 1
bZ:
	if co&1 == 0 {
		goto b0
	}
	sN = m.G1
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(sN+530176+ap))))
	*(*uint8)(unsafe.Add(a, uint32(aW+aH))) = uint8(sO)
	gP = 1
	cq = aH + gP
	cr = ap + gP
b1:
	if 10532 <= uint32(cq) {
		goto b2
	}
	if co&512 == 0 {
		gO = cq
		db = cr
		goto bY
	}
	aH = cq
	co = int32(uint32(co) >> 1)
	ap = cr
	goto bZ
b2:
	if cr != 5800 {
		goto b3
	}
	dg = 0
	dh = dg
	cs = dg
	di = dg
b4:
	sS = m.G1
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(sS+528480+cs))))
	gT = sT & 63
	gU = 0
	ct = m.Env.PyUnicode_DecodeUTF8(m, aW+dh, gT, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	if ct == gU {
		cu = ct
		goto t
	}
	if uint32(di) < 36 {
		cu = ct
		goto t
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	sU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cu = sU
t:
	if cu != 0 {
		goto b5
	}
	gV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gV {
		goto u
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gW
	if gW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	F = 0
	G = 1
	goto e
b0:
	gQ = ap + 2
	sP = m.G1
	gR = sP + 530176 + ap
	gS = int32(*(*int8)(unsafe.Add(a, uint32(gR))))
	dc = gS & 255
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(gR+1))))
	if gS <= -1 {
		goto b6
	}
	dd = gQ
	cp = aX
	de = dc
v:
	df = cp + 3
	if df == 0 {
		goto b7
	}
	base.MemoryCopy(m, aW+aH, aW+(aH-(de+cp))+-3, df)
b7:
	cq = df + aH
	cr = dd
	goto b1
b6:
	if !(base.I32_extend8_s(aX) < 0) {
		dd = gQ
		cp = aX & 31
		de = aX<<2&384 + dc
		goto v
	}
	sQ = m.G1
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(sQ+530176+ap+2))))
	dd = ap + 3
	cp = sR
	de = aX<<7&16256 + dc
	goto v
w:
	si = 0
	d = sh
	e = sd
	f = si
	g = si
	goto a
x:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	F = 0
	G = sg
	goto e
b3:
	IW = m.G1
	IX = m.G6
	IY = *(*int32)(unsafe.Add(a, uint32(IX)))
	m.Env.PyErr_SetString(m, IY, IW+90949)
	a = m.M
	sd = 1
	se = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < se {
		sh = 0
		goto w
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = sf
	if sf != 0 {
		sh = 0
		goto w
	}
	sg = sd
	goto x
b8:
	dj = gX
	cv = -272
b9:
	gZ = m.G1
	sW = int32(*(*uint16)(unsafe.Add(a, uint32(gZ+529904+cv+272))))
	g0 = sW & 511
	g1 = m.Env.PyBytes_FromStringAndSize(m, aW+dj, g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gZ+999092+cv+2084))) = g1
	if g1 != 0 {
		goto ca
	}
	g2 = 1
	g3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g3 {
		sb = 0
		goto y
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g4
	if g4 != 0 {
		sb = 0
		goto y
	}
	sg = g2
	goto x
b5:
	sV = m.G1
	*(*int32)(unsafe.Add(a, uint32(sV+999092+cs+396))) = cu
	gX = dh + gT
	gY = di + 1
	if gY != 354 {
		dh = gX
		cs = cs + 4
		di = gY
		goto b4
	}
	goto b8
y:
	sc = 0
	d = sc
	e = g2
	f = sb
	g = sc
	goto a
cb:
	g6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g6 {
		goto z
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g7
	if g7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	dk = 396
cc:
	dl = 1
	sX = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(sX+999092+dk)))
	sZ = m.Env.PyObject_Hash(m, sY)
	a = m.M
	if sZ == -1 {
		E = dl
		goto d
	}
	g8 = dk + 4
	if g8 != 2084 {
		dk = g8
		goto cc
	}
	s0 = m.G1
	g9 = m.Env.PyFloat_FromDouble(m, float64(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[198]))) = g9
	if g9 == 0 {
		E = dl
		goto d
	}
	dm = 0
	s1 = m.G1
	ha = m.Env.PyLong_FromLong(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[199]))) = ha
	if ha == dm {
		F = dm
		G = dl
		goto e
	}
	aY = 1
	s2 = m.G1
	hb = m.Env.PyLong_FromLong(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[200]))) = hb
	if hb == 0 {
		E = aY
		goto d
	}
	s3 = m.G1
	hc = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[201]))) = hc
	if hc == 0 {
		E = aY
		goto d
	}
	s4 = m.G1
	hd = m.Env.PyLong_FromLong(m, int32(1024))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[202]))) = hd
	if hd == 0 {
		E = aY
		goto d
	}
	s5 = m.G1
	he = m.Env.PyLong_FromLong(m, int32(262144))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[203]))) = he
	if he == 0 {
		E = aY
		goto d
	}
	aZ = 0
	s6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s6 != 0 {
		w = aZ
		goto c
	}
	s7 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = s7
	hf = 1
	a0 = m.Env.PyTuple_Pack(m, hf, b)
	a = m.M
	if a0 == 0 {
		goto cd
	}
	hg = m.G1
	hh = Fn11348(m, 0, hg+861040, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[204]))) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hi {
		hk = hh
		goto ce
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hj
	if hj != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cf:
	s8 = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[204])))
	hk = s9
ce:
	if hk != 0 {
		goto cg
	}
cd:
	ta = m.Env.PyErr_Occurred(m)
	a = m.M
	if ta != 0 {
		ch = aZ
		ci = hf
		goto h
	}
cg:
	tb = m.Env.PyErr_Occurred(m)
	a = m.M
	if tb != 0 {
		w = aZ
		goto c
	}
	hl = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if hl == 0 {
		goto j
	}
	tc = m.G1
	a1 = m.Env.PyUnicode_FromStringAndSize(m, tc+114226, int32(9))
	a = m.M
	if a1 == 0 {
		goto j
	}
	a2 = m.Env.PyObject_GetItem(m, hl, a1)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hm {
		goto A
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hn
	if hn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
A:
	if a2 == 0 {
		goto j
	}
	ho = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hp {
		goto B
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hq
	if hq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if ho == -1 {
		goto j
	}
	td = m.G1
	*(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[205]))) = ho
ch:
	tg = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[206])))
	if th == 0 {
		goto C
	}
	hs = 0
	dn = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[191])))
	tj = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[207])))
	tk = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[208])))
	tl = m.Env.PyObject_SetAttr(m, ti, tj, tk)
	a = m.M
	if hs <= tl {
		goto C
	}
	ht = 1
	d = 0
	e = ht
	f = hs
	g = ht
	goto a
ca:
	g5 = cv + 4
	if g5 != 0 {
		dj = dj + g0
		cv = g5
		goto b9
	}
	goto cb
h:
	d = ch
	e = ci
	f = 0
	g = 1
	goto a
c:
	ch = w
	ci = 1
	goto h
j:
	hr = 1
	te = m.G1
	*(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[205]))) = hr
	tf = m.Env.PyErr_Occurred(m)
	a = m.M
	if tf != 0 {
		ch = aZ
		ci = hr
		goto h
	}
	goto ch
C:
	do = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if do == 0 {
		w = aZ
		goto c
	}
	tm = m.G1
	tn = m.Env.PyDict_GetItemString(m, do, tm+45844)
	a = m.M
	if tn != 0 {
		goto ci
	}
	hu = 0
	hv = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[191])))
	tp = m.Env.PyDict_SetItemString(m, do, hv+45844, to)
	a = m.M
	if tp < hu {
		w = hu
		goto c
	}
ci:
	hw = 0
	tq = Fn11349(m)
	a = m.M
	if tq < hw {
		w = hw
		goto c
	}
	hx = 0
	tr = Fn11350(m)
	a = m.M
	if tr < hx {
		w = hx
		goto c
	}
	hy = 0
	ts = Fn11351(m)
	a = m.M
	if ts < hy {
		w = hy
		goto c
	}
	hz = 0
	tt = Fn11352(m)
	a = m.M
	if tt < hz {
		w = hz
		goto c
	}
	hA = 0
	tu = Fn11353(m)
	a = m.M
	if tu < hA {
		w = hA
		goto c
	}
	hB = 0
	J = 1
	tv = Fn11354(m)
	a = m.M
	if !(hB <= tv) {
		d = hB
		e = 1
		f = 0
		g = J
		goto a
	}
	a3 = 0
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[209])))
	cw = Fn11355(m, tx, a3, a3, a3, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cw
	hC = 5
	if cw == 0 {
		d = a3
		e = hC
		f = 0
		g = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cw
	hD = 0
	hE = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[192])))
	tz = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[209])))
	tA = m.Env.PyDict_SetItem(m, ty, tz, cw)
	a = m.M
	if !(hD <= tA) {
		d = 0
		e = hC
		f = hD
		g = J
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hF = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < hF {
		goto D
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = hG
	if hG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
D:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	tB = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[210])))
	cx = Fn11355(m, tC, aI, aI, aI, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cx
	hH = 6
	if cx == 0 {
		d = aI
		e = hH
		f = 0
		g = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cx
	hI = 0
	hJ = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[192])))
	tE = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[210])))
	tF = m.Env.PyDict_SetItem(m, tD, tE, cx)
	a = m.M
	if !(hI <= tF) {
		d = 0
		e = hH
		f = hI
		g = J
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hK = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < hK {
		goto E
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = hL
	if hL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
E:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[211])))
	cy = Fn11355(m, tH, aJ, aJ, aJ, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cy
	hM = 7
	if cy == 0 {
		d = aJ
		e = hM
		f = 0
		g = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cy
	hN = 0
	hO = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[192])))
	tJ = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[211])))
	tK = m.Env.PyDict_SetItem(m, tI, tJ, cy)
	a = m.M
	if !(hN <= tK) {
		d = 0
		e = hM
		f = hN
		g = J
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hP = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < hP {
		goto F
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = hQ
	if hQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
F:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	a4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11356(m, a4, b+60, b+52, b+48)
	a = m.M
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[212])))
	ds = Fn11355(m, tM, aK, aK, aK, aK)
	a = m.M
	if ds == aK {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ds
	hR = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[192])))
	tO = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[212])))
	tP = m.Env.PyDict_SetItem(m, tN, tO, ds)
	a = m.M
	if tP < 0 {
		goto G
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hS = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < hS {
		goto H
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = hT
	if hT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
H:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = du
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11346(m, tQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = du
	tR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11346(m, tR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = du
	tS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11346(m, tS)
	a = m.M
cj:
	dw = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ua
	a5 = 1
	ub = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[214])))
	uc = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[215])))
	aq = Fn11355(m, ub, b+64, a5, uc, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	dx = 13
	hV = 0
	if aq != 0 {
		goto ck
	}
	d = hV
	e = dx
	f = 0
	g = a5
	goto a
g:
	sa = 0
	d = sa
	e = aU
	f = sa
	g = aV
	goto a
G:
	tT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11346(m, tT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	tU = m.G3
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	tW = Fn11357(m, a4, tV)
	a = m.M
	if tW != 0 {
		goto cl
	}
	hU = 9
cm:
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11360(m, a4, t1, t2, t3)
	a = m.M
	aU = hU
	aV = J
	goto g
cn:
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11346(m, t4)
	a = m.M
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dv
	t5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11346(m, t5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dv
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11346(m, t6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dv
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11360(m, a4, t7, t8, t9)
	a = m.M
	goto cj
cl:
	cz = m.G1
	Fn11358(m, cz+45844, 9, cz+2301)
	a = m.M
	Fn11359(m, a4, b+56, b+44, b+40)
	a = m.M
	tX = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[192])))
	tY = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[212])))
	tZ = m.G5
	t0 = m.Env.PyDict_SetItem(m, tX, tY, tZ)
	a = m.M
	if 0 <= t0 {
		goto cn
	}
	hU = 11
	goto cm
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	ud = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[213])))
	aL = Fn11361(m, aq, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	if aL == 0 {
		d = hV
		e = dx
		f = 0
		g = a5
		goto a
	}
	dy = 0
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[192])))
	ug = m.Env.PyDict_SetItem(m, uf, hW, aL)
	a = m.M
	if ug < dy {
		d = dy
		e = dx
		f = dy
		g = a5
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hX {
		goto I
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hY
	if hY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
I:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dz
	hZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hZ {
		goto J
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = h0
	if h0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dA = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uh
	a6 = 1
	ui = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[214])))
	uj = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[215])))
	ar = Fn11355(m, ui, b+64, a6, uj, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	dB = 14
	if ar == 0 {
		d = dz
		e = dB
		f = 0
		g = a6
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	uk = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[216])))
	aM = Fn11361(m, ar, h1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM
	if aM == 0 {
		d = dz
		e = dB
		f = 0
		g = a6
		goto a
	}
	dC = 0
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[192])))
	un = m.Env.PyDict_SetItem(m, um, h1, aM)
	a = m.M
	if un < dC {
		d = dC
		e = dB
		f = dC
		g = a6
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < h2 {
		goto K
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = h3
	if h3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dD
	h4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h4 {
		goto L
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = h5
	if h5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dE = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uo
	a7 = 1
	up = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[214])))
	uq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[215])))
	as = Fn11355(m, up, b+64, a7, uq, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	dF = 15
	if as == 0 {
		d = dD
		e = dF
		f = 0
		g = a7
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	ur = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[217])))
	aN = Fn11361(m, as, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN
	if aN == 0 {
		d = dD
		e = dF
		f = 0
		g = a7
		goto a
	}
	dG = 0
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[192])))
	uu = m.Env.PyDict_SetItem(m, ut, h6, aN)
	a = m.M
	if uu < dG {
		d = dG
		e = dF
		f = dG
		g = a7
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < h7 {
		goto M
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = h8
	if h8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
M:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dH
	h9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h9 {
		goto N
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ia
	if ia != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dI = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uv
	a8 = 1
	uw = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[214])))
	ux = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[215])))
	at = Fn11355(m, uw, b+64, a8, ux, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	dJ = 16
	if at == 0 {
		d = dH
		e = dJ
		f = 0
		g = a8
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	uy = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[218])))
	aO = Fn11361(m, at, ib)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO
	if aO == 0 {
		d = dH
		e = dJ
		f = 0
		g = a8
		goto a
	}
	dK = 0
	uz = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[192])))
	uB = m.Env.PyDict_SetItem(m, uA, ib, aO)
	a = m.M
	if uB < dK {
		d = dK
		e = dJ
		f = dK
		g = a8
		goto a
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ic {
		goto O
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = id
	if id != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
O:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dL
	ie = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ie {
		goto P
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ig
	if ig != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dM = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uC
	K = 1
	uD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[220])))
	uE = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[221])))
	au = Fn11355(m, uD, b+64, K, uE, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	dN = 17
	if au == 0 {
		d = dL
		e = dN
		f = 0
		g = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	uF = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[219])))
	aP = Fn11361(m, au, ih)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP
	if aP == 0 {
		d = dL
		e = dN
		f = 0
		g = K
		goto a
	}
	ii = 0
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[192])))
	uI = m.Env.PyDict_SetItem(m, uH, ih, aP)
	a = m.M
	if !(ii <= uI) {
		d = 0
		e = dN
		f = ii
		g = K
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ij {
		goto Q
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ik
	if ik != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Q:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cA
	il = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < il {
		goto R
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = im
	if im != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
R:
	uJ = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[212])))
	aQ = Fn11362(m, uK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aQ
	if aQ == 0 {
		ch = 0
		ci = 19
		goto h
	}
	in = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < in {
		goto S
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = io
	if io != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
S:
	uL = m.G5
	if aQ == uL {
		goto k
	}
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[212])))
	L = Fn11362(m, uN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	dO = 20
	if L != 0 {
		goto co
	}
	d = cA
	e = dO
	f = 0
	g = K
	goto a
T:
	cj = r7
	ck = r8
	cl = 1
	cm = r9
	goto i
U:
	r7 = 0
	r8 = 82
	r9 = r6
	goto T
cp:
	Bs = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[222])))
	Bt = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	nn = *(*int32)(unsafe.Add(a, uint32(Bt)+72))
	if nn == 0 {
		goto cq
	}
	Bu = m.T0[nn].(func(*base.Module, int32, int32) int32)(m, bA, nm)
	a = m.M
	aD = Bu
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aD
	if aD != 0 {
		goto cs
	}
	aU = 263
	aV = 1
	goto g
l:
	cj = 0
	ck = cO
	cl = 1
	cm = cP
	goto i
k:
	u2 = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[210])))
	O = Fn11362(m, u3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	if O != 0 {
		goto ct
	}
	ch = 0
	ci = 23
	goto h
co:
	uO = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[223])))
	uP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(uP)+72))
	if iq == 0 {
		goto cu
	}
	uQ = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, L, ip)
	a = m.M
	av = uQ
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	if av != 0 {
		goto cw
	}
	d = cA
	e = dO
	f = 0
	g = K
	goto a
cu:
	uR = m.Env.PyObject_GetAttr(m, L, ip)
	a = m.M
	av = uR
	goto cv
cw:
	ir = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ir {
		goto V
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = is
	if is != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[212])))
	N = Fn11362(m, uT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	if N == 0 {
		d = cA
		e = dO
		f = 0
		g = K
		goto a
	}
	uU = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[224])))
	uV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(uV)+72))
	if iu == 0 {
		goto cx
	}
	uW = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, N, it)
	a = m.M
	dP = uW
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dP
	if dP != 0 {
		goto cz
	}
	cO = 20
	cP = 0
	goto l
cx:
	uX = m.Env.PyObject_GetAttr(m, N, it)
	a = m.M
	dP = uX
	goto cy
cz:
	iv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iv {
		goto W
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iw
	if iw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	uY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = uY
	aR = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	ix = 1
	iy = 20
	if aR == 0 {
		aU = iy
		aV = ix
		goto g
	}
	iz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iz {
		goto X
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iA
	if iA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
X:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iB
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iC = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < iC {
		goto Y
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = iD
	if iD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
Y:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dR
	iE = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[192])))
	u0 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[225])))
	u1 = m.Env.PyDict_SetItem(m, uZ, u0, aR)
	a = m.M
	if u1 < dR {
		d = iB
		e = iy
		f = dR
		g = ix
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iF {
		goto k
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iG
	if iG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto k
ct:
	u4 = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[226])))
	u5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(u5)+72))
	if iI == 0 {
		goto cA
	}
	u6 = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, O, iH)
	a = m.M
	dS = u6
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dS
	if dS != 0 {
		goto cC
	}
	cO = 23
	cP = 0
	goto l
cA:
	u7 = m.Env.PyObject_GetAttr(m, O, iH)
	a = m.M
	dS = u7
	goto cB
cC:
	iJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iJ {
		goto Z
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iK
	if iK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Z:
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u8
	dT = 1
	u = m.Env.PyTuple_FromArray(m, b+64, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	iL = 23
	iM = 0
	if u == 0 {
		d = iM
		e = iL
		f = 0
		g = dT
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iN = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < iN {
		goto aa
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = iO
	if iO != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	iP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iP {
		iQ = u
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = iP + 1
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iQ = u9
cD:
	x = Fn11363(m, iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	iR = 0
	if x == iR {
		d = iM
		e = iL
		f = iR
		g = dT
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iS = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < iS {
		goto ab
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = iT
	if iT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
ab:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iU
	dW = Fn11364(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dW
	if dW == 0 {
		cU = iU
		cV = 23
		cW = x
		cX = 1
		cY = 0
		goto bT
	}
	y = 1
	cB = 23
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[227])))
	va = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[228])))
	l = Fn11365(m, dW, x, iW, iW, va)
	a = m.M
	if l == 0 {
		aU = cB
		aV = y
		goto g
	}
	if x == u {
		goto cE
	}
	iX = 0
	vb = m.G1
	vc = m.Env.PyDict_SetItemString(m, l, vb+106098, u)
	a = m.M
	if vc < iX {
		d = iX
		e = cB
		f = l
		g = y
		goto a
	}
cE:
	iY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iY {
		goto ac
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iZ
	if iZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	vd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ve = m.G9
	vf = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[229])))
	if vd != ve {
		goto cF
	}
	vg = m.Env.PyDict_SetItem(m, l, cC, cC)
	a = m.M
	i0 = vg
cG:
	i1 = 0
	if i1 <= i0 {
		goto cH
	}
	d = i1
	e = 24
	f = l
	g = y
	goto a
cF:
	vh = m.Env.PyObject_SetItem(m, l, cC, cC)
	a = m.M
	i0 = vh
	goto cG
cH:
	vi = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vj = m.G9
	vk = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[230])))
	if vi != vj {
		goto cI
	}
	vl = m.Env.PyDict_SetItem(m, l, cD, cD)
	a = m.M
	i2 = vl
cJ:
	i3 = 0
	if i3 <= i2 {
		goto cK
	}
	d = i3
	e = 25
	f = l
	g = y
	goto a
cI:
	vm = m.Env.PyObject_SetItem(m, l, cD, cD)
	a = m.M
	i2 = vm
	goto cJ
cK:
	vn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vo = m.G9
	vp = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[231])))
	if vn != vo {
		goto cL
	}
	vq = m.Env.PyDict_SetItem(m, l, cE, cE)
	a = m.M
	i4 = vq
cM:
	i5 = 0
	if i5 <= i4 {
		goto cN
	}
	d = i5
	e = 26
	f = l
	g = y
	goto a
cL:
	vr = m.Env.PyObject_SetItem(m, l, cE, cE)
	a = m.M
	i4 = vr
	goto cM
cN:
	vs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vt = m.G9
	vu = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[232])))
	if vs != vt {
		goto cO
	}
	vv = m.Env.PyDict_SetItem(m, l, cF, cF)
	a = m.M
	i6 = vv
cP:
	i7 = 0
	if i7 <= i6 {
		goto cQ
	}
	d = i7
	e = 27
	f = l
	g = y
	goto a
cO:
	vw = m.Env.PyObject_SetItem(m, l, cF, cF)
	a = m.M
	i6 = vw
	goto cP
cQ:
	vx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vy = m.G9
	vz = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[233])))
	if vx != vy {
		goto cR
	}
	vA = m.Env.PyDict_SetItem(m, l, cG, cG)
	a = m.M
	i8 = vA
cS:
	dX = 0
	if dX <= i8 {
		goto cT
	}
	d = dX
	e = 28
	f = l
	g = y
	goto a
cR:
	vB = m.Env.PyObject_SetItem(m, l, cG, cG)
	a = m.M
	i8 = vB
	goto cS
cT:
	vC = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vE = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[227])))
	aw = Fn11366(m, vD, vE, x, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	if aw == 0 {
		d = dX
		e = cB
		f = l
		g = y
		goto a
	}
	vF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	i9 = 0
	ja = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[192])))
	vH = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[227])))
	vI = m.Env.PyDict_SetItem(m, vG, vH, aw)
	a = m.M
	if vI < i9 {
		d = i9
		e = cB
		f = l
		g = y
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jb {
		goto ad
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jc
	if jc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	jd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jd {
		goto ae
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = je
	if je != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jf = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < jf {
		goto af
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = jg
	if jg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
af:
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ji {
		goto ag
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jj
	if jj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ag:
	vJ = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[210])))
	P = Fn11362(m, vK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	if P == 0 {
		d = jh
		e = 31
		f = 0
		g = y
		goto a
	}
	vL = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[226])))
	vM = *(*int32)(unsafe.Add(a, uint32(P)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(vM)+72))
	if jl == 0 {
		goto cU
	}
	vN = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, P, jk)
	a = m.M
	dZ = vN
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dZ
	if dZ != 0 {
		goto cW
	}
	cO = 31
	cP = 0
	goto l
cU:
	vO = m.Env.PyObject_GetAttr(m, P, jk)
	a = m.M
	dZ = vO
	goto cV
cW:
	jm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jm {
		goto ah
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jn
	if jn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	vP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = vP
	d0 = 1
	v = m.Env.PyTuple_FromArray(m, b+64, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	jo = 31
	jp = 0
	if v == 0 {
		d = jp
		e = jo
		f = 0
		g = d0
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jq = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jq {
		goto ai
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = jr
	if jr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	js = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < js {
		jt = v
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = js + 1
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jt = vQ
cX:
	ju = 0
	o = Fn11363(m, jt)
	a = m.M
	if o == ju {
		d = jp
		e = jo
		f = ju
		g = d0
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jv = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < jv {
		goto aj
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = jw
	if jw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
aj:
	jx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jx
	d3 = Fn11364(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d3
	if d3 == 0 {
		r7 = jx
		r8 = 31
		r9 = o
		goto T
	}
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[234])))
	vR = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[228])))
	n = Fn11365(m, d3, o, jz, jz, vR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	s = 1
	cH = 31
	if n == 0 {
		d = 0
		e = cH
		f = o
		g = s
		goto a
	}
	if o == v {
		goto cY
	}
	jA = 0
	vS = m.G1
	vT = m.Env.PyDict_SetItemString(m, n, vS+106098, v)
	a = m.M
	if !(jA <= vT) {
		d = jA
		e = cH
		f = o
		g = s
		goto a
	}
cY:
	jB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jB {
		goto ak
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jC
	if jC != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	vU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vV = m.G9
	vW = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[235])))
	if vU != vV {
		goto cZ
	}
	vX = m.Env.PyDict_SetItem(m, n, cI, cI)
	a = m.M
	jD = vX
c0:
	jE = 0
	if jE <= jD {
		goto c1
	}
	d = jE
	e = 41
	f = o
	g = s
	goto a
cZ:
	vY = m.Env.PyObject_SetItem(m, n, cI, cI)
	a = m.M
	jD = vY
	goto c0
c1:
	vZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v0 = m.G9
	v1 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[236])))
	if vZ != v0 {
		goto c2
	}
	v2 = m.Env.PyDict_SetItem(m, n, cJ, cJ)
	a = m.M
	jF = v2
c3:
	jG = 0
	if jG <= jF {
		goto c4
	}
	d = jG
	e = 42
	f = o
	g = s
	goto a
c2:
	v3 = m.Env.PyObject_SetItem(m, n, cJ, cJ)
	a = m.M
	jF = v3
	goto c3
c4:
	v4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v5 = m.G9
	v6 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[237])))
	if v4 != v5 {
		goto c5
	}
	v7 = m.Env.PyDict_SetItem(m, n, cK, cK)
	a = m.M
	jH = v7
c6:
	jI = 0
	if jI <= jH {
		goto c7
	}
	d = jI
	e = 43
	f = o
	g = s
	goto a
c5:
	v8 = m.Env.PyObject_SetItem(m, n, cK, cK)
	a = m.M
	jH = v8
	goto c6
c7:
	v9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	wa = m.G9
	wb = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[238])))
	if v9 != wa {
		goto c8
	}
	wc = m.Env.PyDict_SetItem(m, n, cL, cL)
	a = m.M
	jJ = wc
c9:
	d4 = 0
	if d4 <= jJ {
		goto da
	}
	d = d4
	e = 44
	f = o
	g = s
	goto a
c8:
	wd = m.Env.PyObject_SetItem(m, n, cL, cL)
	a = m.M
	jJ = wd
	goto c9
da:
	we = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wg = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[234])))
	ax = Fn11366(m, wf, wg, o, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax
	if ax == 0 {
		d = d4
		e = cH
		f = o
		g = s
		goto a
	}
	wh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	jK = 0
	jL = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[192])))
	wj = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[234])))
	wk = m.Env.PyDict_SetItem(m, wi, wj, ax)
	a = m.M
	if !(jK <= wk) {
		d = jK
		e = cH
		f = o
		g = s
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jM {
		goto al
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jN
	if jN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	jO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jO {
		goto am
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jP
	if jP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jQ = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < jQ {
		goto an
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = jR
	if jR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
an:
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jT {
		goto ao
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jU
	if jU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	jV = 47
	a9 = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[239])))
	wm = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[228])))
	wn = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[192])))
	wo = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[240])))
	ay = Fn11367(m, a9+859984, wl, 0, wm, wn, wo)
	a = m.M
	if ay == 0 {
		d = jS
		e = jV
		f = 0
		g = s
		goto a
	}
	wp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	jW = 0
	jX = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[192])))
	wr = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[239])))
	ws = m.Env.PyDict_SetItem(m, wq, wr, ay)
	a = m.M
	if ws < jW {
		d = jW
		e = jV
		f = ay
		g = s
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jY {
		goto ap
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jZ
	if jZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ap:
	j0 = 61
	j1 = 0
	ba = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[241])))
	wu = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[228])))
	wv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[192])))
	ww = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[242])))
	az = Fn11367(m, ba+860000, wt, j1, wu, wv, ww)
	a = m.M
	if az == 0 {
		d = j1
		e = j0
		f = 0
		g = s
		goto a
	}
	wx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	j2 = 0
	j3 = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[192])))
	wz = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[241])))
	wA = m.Env.PyDict_SetItem(m, wy, wz, az)
	a = m.M
	if wA < j2 {
		d = j2
		e = j0
		f = az
		g = s
		goto a
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < j4 {
		goto aq
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = j5
	if j5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aq:
	wB = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[218])))
	Q = Fn11362(m, wC)
	a = m.M
	if Q == 0 {
		aU = 82
		aV = s
		goto g
	}
	wD = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[243])))
	wE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(wE)+72))
	if j7 == 0 {
		goto db
	}
	wF = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, Q, j6)
	a = m.M
	d6 = wF
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d6
	if d6 == 0 {
		r6 = Q
		goto U
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < j8 {
		goto ar
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = j9
	if j9 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ar:
	d7 = 1
	ka = 83
	d8 = 0
	wH = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[218])))
	R = Fn11362(m, wI)
	a = m.M
	if R != 0 {
		goto dd
	}
	d = d8
	e = ka
	f = 0
	g = d7
	goto a
db:
	wG = m.Env.PyObject_GetAttr(m, Q, j6)
	a = m.M
	d6 = wG
	goto dc
dd:
	wJ = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[244])))
	wK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(wK)+72))
	if kc == 0 {
		goto de
	}
	wL = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, R, kb)
	a = m.M
	aA = wL
df:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	if aA == 0 {
		d = d8
		e = ka
		f = R
		g = d7
		goto a
	}
	kd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kd {
		goto as
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ke
	if ke != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	wN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wN
	p = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if p != 0 {
		goto dg
	}
	d = d8
	e = 82
	f = 0
	g = d7
	goto a
de:
	wM = m.Env.PyObject_GetAttr(m, R, kb)
	a = m.M
	aA = wM
	goto df
dg:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kf = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < kf {
		goto at
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = kg
	if kg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	kh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kh {
		goto au
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ki
	if ki != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	kj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kj {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = kj + 1
dh:
	kk = Fn11363(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kk
	if kk == 0 {
		r6 = p
		goto U
	}
	kl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kl {
		goto av
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = km
	if km != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
av:
	wO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ea = Fn11364(m, wO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ea
	i = 1
	bb = 82
	kn = 0
	if ea == 0 {
		d = kn
		e = bb
		f = p
		g = i
		goto a
	}
	ko = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[245])))
	wQ = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[228])))
	h = Fn11365(m, ea, wP, kp, kp, wQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	if h == 0 {
		d = kn
		e = bb
		f = p
		g = i
		goto a
	}
	wR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if wR == p {
		goto di
	}
	kq = 0
	wS = m.G1
	wT = m.Env.PyDict_SetItemString(m, h, wS+106098, p)
	a = m.M
	if !(kq <= wT) {
		d = kq
		e = bb
		f = p
		g = i
		goto a
	}
di:
	kr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kr {
		goto aw
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ks
	if ks != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aw:
	wU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wV = m.G9
	wW = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[246])))
	if wU != wV {
		goto dj
	}
	wX = m.G31
	wY = m.Env.PyDict_SetItem(m, h, kt, wX)
	a = m.M
	ku = wY
dk:
	cM = 0
	if cM <= ku {
		goto dl
	}
	d = 0
	e = 85
	f = cM
	g = i
	goto a
dj:
	wZ = m.G31
	w0 = m.Env.PyObject_SetItem(m, h, kt, wZ)
	a = m.M
	ku = w0
	goto dk
dl:
	w1 = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[213])))
	S = Fn11362(m, w2)
	a = m.M
	if S == 0 {
		d = 0
		e = 86
		f = cM
		g = i
		goto a
	}
	w3 = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[247])))
	w4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(w4)+72))
	if kw == 0 {
		goto dm
	}
	w5 = m.T0[kw].(func(*base.Module, int32, int32) int32)(m, S, kv)
	a = m.M
	A = w5
dn:
	if A != 0 {
		goto do
	}
	d = 0
	e = 86
	f = S
	g = i
	goto a
dm:
	w6 = m.Env.PyObject_GetAttr(m, S, kv)
	a = m.M
	A = w6
	goto dn
do:
	kx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kx {
		goto ax
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ky
	if ky != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ax:
	w7 = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[248])))
	w8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(w8)+72))
	if kA == 0 {
		goto dp
	}
	w9 = m.T0[kA].(func(*base.Module, int32, int32) int32)(m, A, kz)
	a = m.M
	T = w9
dq:
	if T != 0 {
		goto dr
	}
	d = A
	e = 86
	f = cM
	g = i
	goto a
dp:
	xa = m.Env.PyObject_GetAttr(m, A, kz)
	a = m.M
	T = xa
	goto dq
dr:
	kB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kB {
		goto ay
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kC
	if kC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	xb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xc = m.G9
	xd = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[249])))
	if xb != xc {
		goto ds
	}
	xe = m.Env.PyDict_SetItem(m, h, kD, T)
	a = m.M
	kE = xe
dt:
	kF = 0
	if kF <= kE {
		goto du
	}
	d = kF
	e = 86
	f = T
	g = i
	goto a
ds:
	xf = m.Env.PyObject_SetItem(m, h, kD, T)
	a = m.M
	kE = xf
	goto dt
du:
	kG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kG {
		goto az
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kH
	if kH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
az:
	kI = 0
	bc = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[250])))
	xh = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[228])))
	xi = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[192])))
	xj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[251])))
	U = Fn11367(m, bc+860016, xg, kI, xh, xi, xj)
	a = m.M
	if U == 0 {
		d = kI
		e = 88
		f = 0
		g = i
		goto a
	}
	xk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	xl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xm = m.G9
	xn = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[252])))
	if xl != xm {
		goto dv
	}
	xo = m.Env.PyDict_SetItem(m, h, kJ, U)
	a = m.M
	kK = xo
dw:
	kL = 0
	if kL <= kK {
		goto dx
	}
	d = kL
	e = 88
	f = U
	g = i
	goto a
dv:
	xp = m.Env.PyObject_SetItem(m, h, kJ, U)
	a = m.M
	kK = xp
	goto dw
dx:
	kM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kM {
		goto aA
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kN
	if kN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aA:
	kO = 0
	bd = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[253])))
	xr = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[228])))
	xs = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[192])))
	xt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[254])))
	B = Fn11367(m, bd+860032, xq, kO, xr, xs, xt)
	a = m.M
	if B == 0 {
		d = kO
		e = 93
		f = 0
		g = i
		goto a
	}
	xu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	xv = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = eb
	kP = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < kP {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = kP + 1
dy:
	xw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xx = m.G9
	xy = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[256])))
	if xw != xx {
		goto dz
	}
	xz = m.Env.PyDict_SetItem(m, h, kQ, B)
	a = m.M
	kR = xz
dA:
	kS = 0
	if kS <= kR {
		goto dB
	}
	d = kS
	e = 93
	f = B
	g = i
	goto a
dz:
	xA = m.Env.PyObject_SetItem(m, h, kQ, B)
	a = m.M
	kR = xA
	goto dA
dB:
	kT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kT {
		goto aB
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kU
	if kU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aB:
	be = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[257])))
	xC = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[228])))
	xD = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[192])))
	xE = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[258])))
	V = Fn11367(m, be+860048, xB, 0, xC, xD, xE)
	a = m.M
	if V == 0 {
		kV = 0
		d = kV
		e = 97
		f = kV
		g = i
		goto a
	}
	xF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	xG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xH = m.G9
	xI = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[259])))
	if xG != xH {
		goto dC
	}
	xJ = m.Env.PyDict_SetItem(m, h, kW, V)
	a = m.M
	kX = xJ
dD:
	kY = 0
	if kY <= kX {
		goto dE
	}
	d = kY
	e = 97
	f = V
	g = i
	goto a
dC:
	xK = m.Env.PyObject_SetItem(m, h, kW, V)
	a = m.M
	kX = xK
	goto dD
dE:
	kZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kZ {
		goto aC
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = k0
	if k0 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aC:
	bf = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[260])))
	xM = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[228])))
	xN = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[192])))
	xO = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[261])))
	W = Fn11367(m, bf+860064, xL, 0, xM, xN, xO)
	a = m.M
	if W == 0 {
		k1 = 0
		d = k1
		e = 100
		f = k1
		g = i
		goto a
	}
	xP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	xQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xR = m.G9
	xS = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[262])))
	if xQ != xR {
		goto dF
	}
	xT = m.Env.PyDict_SetItem(m, h, k2, W)
	a = m.M
	k3 = xT
dG:
	k4 = 0
	if k4 <= k3 {
		goto dH
	}
	d = k4
	e = 100
	f = W
	g = i
	goto a
dF:
	xU = m.Env.PyObject_SetItem(m, h, k2, W)
	a = m.M
	k3 = xU
	goto dG
dH:
	k5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < k5 {
		goto aD
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = k6
	if k6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aD:
	bg = m.G1
	xV = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[263])))
	xW = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[228])))
	xX = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[192])))
	xY = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[264])))
	X = Fn11367(m, bg+860080, xV, 0, xW, xX, xY)
	a = m.M
	if X == 0 {
		k7 = 0
		d = k7
		e = 103
		f = k7
		g = i
		goto a
	}
	xZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	x0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x1 = m.G9
	x2 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[265])))
	if x0 != x1 {
		goto dI
	}
	x3 = m.Env.PyDict_SetItem(m, h, k8, X)
	a = m.M
	k9 = x3
dJ:
	la = 0
	if la <= k9 {
		goto dK
	}
	d = la
	e = 103
	f = X
	g = i
	goto a
dI:
	x4 = m.Env.PyObject_SetItem(m, h, k8, X)
	a = m.M
	k9 = x4
	goto dJ
dK:
	lb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lb {
		goto aE
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lc
	if lc != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aE:
	bh = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[266])))
	x6 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[228])))
	x7 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[192])))
	x8 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[267])))
	Y = Fn11367(m, bh+860096, x5, 0, x6, x7, x8)
	a = m.M
	if Y == 0 {
		ld = 0
		d = ld
		e = 106
		f = ld
		g = i
		goto a
	}
	x9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	ya = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yb = m.G9
	yc = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[268])))
	if ya != yb {
		goto dL
	}
	yd = m.Env.PyDict_SetItem(m, h, le, Y)
	a = m.M
	lf = yd
dM:
	lg = 0
	if lg <= lf {
		goto dN
	}
	d = lg
	e = 106
	f = Y
	g = i
	goto a
dL:
	ye = m.Env.PyObject_SetItem(m, h, le, Y)
	a = m.M
	lf = ye
	goto dM
dN:
	lh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lh {
		goto aF
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = li
	if li != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aF:
	bi = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[269])))
	yg = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[228])))
	yh = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[192])))
	yi = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[270])))
	t = Fn11367(m, bi+860112, yf, 0, yg, yh, yi)
	a = m.M
	if t == 0 {
		lj = 0
		d = lj
		e = 120
		f = lj
		g = i
		goto a
	}
	yj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	ec = 0
	yk = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[271])))
	lk = m.Env.PyObject_CallObject(m, yl, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = lk
	if lk == 0 {
		d = ec
		e = 120
		f = t
		g = i
		goto a
	}
	ym = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[211])))
	ll = Fn11362(m, yn)
	a = m.M
	if ll == 0 {
		d = ec
		e = 120
		f = t
		g = i
		goto a
	}
	yo = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(yo)+8)) = ll
	yp = m.G2
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = yp + 7046
	yq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yr = m.G9
	ys = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[272])))
	if yq != yr {
		goto dO
	}
	yt = m.Env.PyDict_SetItem(m, h, lm, t)
	a = m.M
	ln = yt
dP:
	lo = 0
	if lo <= ln {
		goto dQ
	}
	d = lo
	e = 120
	f = t
	g = i
	goto a
dO:
	yu = m.Env.PyObject_SetItem(m, h, lm, t)
	a = m.M
	ln = yu
	goto dP
dQ:
	lp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < lp {
		goto aG
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = lq
	if lq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aG:
	bj = m.G1
	yv = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[273])))
	yw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[228])))
	yx = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[192])))
	yy = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[274])))
	Z = Fn11367(m, bj+860128, yv, 0, yw, yx, yy)
	a = m.M
	if Z == 0 {
		lr = 0
		d = lr
		e = 127
		f = lr
		g = i
		goto a
	}
	yz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	yA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yB = m.G9
	yC = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[275])))
	if yA != yB {
		goto dR
	}
	yD = m.Env.PyDict_SetItem(m, h, ls, Z)
	a = m.M
	lt = yD
dS:
	lu = 0
	if lu <= lt {
		goto dT
	}
	d = lu
	e = 127
	f = Z
	g = i
	goto a
dR:
	yE = m.Env.PyObject_SetItem(m, h, ls, Z)
	a = m.M
	lt = yE
	goto dS
dT:
	lv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lv {
		goto aH
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = lw
	if lw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aH:
	bk = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[276])))
	yG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[228])))
	yH = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[192])))
	yI = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[277])))
	aa = Fn11367(m, bk+860144, yF, 0, yG, yH, yI)
	a = m.M
	if aa == 0 {
		lx = 0
		d = lx
		e = 130
		f = lx
		g = i
		goto a
	}
	yJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	yK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yL = m.G9
	yM = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[278])))
	if yK != yL {
		goto dU
	}
	yN = m.Env.PyDict_SetItem(m, h, ly, aa)
	a = m.M
	lz = yN
dV:
	lA = 0
	if lA <= lz {
		goto dW
	}
	d = lA
	e = 130
	f = aa
	g = i
	goto a
dU:
	yO = m.Env.PyObject_SetItem(m, h, ly, aa)
	a = m.M
	lz = yO
	goto dV
dW:
	lB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lB {
		goto aI
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lC
	if lC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aI:
	bl = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[279])))
	yQ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[228])))
	yR = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[192])))
	yS = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[280])))
	ab = Fn11367(m, bl+860160, yP, 0, yQ, yR, yS)
	a = m.M
	if ab == 0 {
		lD = 0
		d = lD
		e = 138
		f = lD
		g = i
		goto a
	}
	yT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	yU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yV = m.G9
	yW = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[281])))
	if yU != yV {
		goto dX
	}
	yX = m.Env.PyDict_SetItem(m, h, lE, ab)
	a = m.M
	lF = yX
dY:
	lG = 0
	if lG <= lF {
		goto dZ
	}
	d = lG
	e = 138
	f = ab
	g = i
	goto a
dX:
	yY = m.Env.PyObject_SetItem(m, h, lE, ab)
	a = m.M
	lF = yY
	goto dY
dZ:
	lH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lH {
		goto aJ
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lI
	if lI != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aJ:
	bm = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[282])))
	y0 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[228])))
	y1 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[192])))
	y2 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[283])))
	C = Fn11367(m, bm+860176, yZ, 0, y0, y1, y2)
	a = m.M
	if C == 0 {
		lJ = 0
		d = lJ
		e = 146
		f = lJ
		g = i
		goto a
	}
	y3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	y4 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = ed
	lK = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < lK {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = lK + 1
d0:
	y5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y6 = m.G9
	y7 = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[285])))
	if y5 != y6 {
		goto d1
	}
	y8 = m.Env.PyDict_SetItem(m, h, lL, C)
	a = m.M
	lM = y8
d2:
	lN = 0
	if lN <= lM {
		goto d3
	}
	d = lN
	e = 146
	f = C
	g = i
	goto a
d1:
	y9 = m.Env.PyObject_SetItem(m, h, lL, C)
	a = m.M
	lM = y9
	goto d2
d3:
	lO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lO {
		goto aK
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lP
	if lP != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	bn = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[286])))
	zb = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[228])))
	zc = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[192])))
	zd = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[287])))
	ac = Fn11367(m, bn+860192, za, 0, zb, zc, zd)
	a = m.M
	if ac == 0 {
		lQ = 0
		d = lQ
		e = 168
		f = lQ
		g = i
		goto a
	}
	ze = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	zf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zg = m.G9
	zh = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[288])))
	if zf != zg {
		goto d4
	}
	zi = m.Env.PyDict_SetItem(m, h, lR, ac)
	a = m.M
	lS = zi
d5:
	lT = 0
	if lT <= lS {
		goto d6
	}
	d = lT
	e = 168
	f = ac
	g = i
	goto a
d4:
	zj = m.Env.PyObject_SetItem(m, h, lR, ac)
	a = m.M
	lS = zj
	goto d5
d6:
	lU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < lU {
		goto aL
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = lV
	if lV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	bo = m.G1
	zk = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[289])))
	zl = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[228])))
	zm = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[192])))
	zn = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[290])))
	ad = Fn11367(m, bo+860208, zk, 0, zl, zm, zn)
	a = m.M
	if ad == 0 {
		lW = 0
		d = lW
		e = 172
		f = lW
		g = i
		goto a
	}
	zo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	zp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zq = m.G9
	zr = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[291])))
	if zp != zq {
		goto d7
	}
	zs = m.Env.PyDict_SetItem(m, h, lX, ad)
	a = m.M
	lY = zs
d8:
	lZ = 0
	if lZ <= lY {
		goto d9
	}
	d = lZ
	e = 172
	f = ad
	g = i
	goto a
d7:
	zt = m.Env.PyObject_SetItem(m, h, lX, ad)
	a = m.M
	lY = zt
	goto d8
d9:
	l1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < l1 {
		goto aM
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = l2
	if l2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aM:
	bp = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[292])))
	zv = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[228])))
	zw = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[192])))
	zx = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[293])))
	D = Fn11367(m, bp+860224, zu, 0, zv, zw, zx)
	a = m.M
	if D == 0 {
		l3 = 0
		d = l3
		e = 176
		f = l3
		g = i
		goto a
	}
	zy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	zz = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = ee
	l4 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < l4 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = l4 + 1
ea:
	zA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zB = m.G9
	zC = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[294])))
	if zA != zB {
		goto eb
	}
	zD = m.Env.PyDict_SetItem(m, h, l5, D)
	a = m.M
	l6 = zD
ec:
	l7 = 0
	if l7 <= l6 {
		goto ed
	}
	d = l7
	e = 176
	f = D
	g = i
	goto a
eb:
	zE = m.Env.PyObject_SetItem(m, h, l5, D)
	a = m.M
	l6 = zE
	goto ec
ed:
	l8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < l8 {
		goto aN
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = l9
	if l9 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aN:
	bq = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[295])))
	zG = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[228])))
	zH = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[192])))
	zI = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[296])))
	ae = Fn11367(m, bq+860240, zF, 0, zG, zH, zI)
	a = m.M
	if ae == 0 {
		ma = 0
		d = ma
		e = 198
		f = ma
		g = i
		goto a
	}
	zJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	zK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zL = m.G9
	zM = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[297])))
	if zK != zL {
		goto ee
	}
	zN = m.Env.PyDict_SetItem(m, h, mb, ae)
	a = m.M
	mc = zN
ef:
	md = 0
	if md <= mc {
		goto eg
	}
	d = md
	e = 198
	f = ae
	g = i
	goto a
ee:
	zO = m.Env.PyObject_SetItem(m, h, mb, ae)
	a = m.M
	mc = zO
	goto ef
eg:
	me = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < me {
		goto aO
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = mf
	if mf != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aO:
	br = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[298])))
	zQ = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[228])))
	zR = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[192])))
	zS = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[299])))
	af = Fn11367(m, br+860256, zP, 0, zQ, zR, zS)
	a = m.M
	if af == 0 {
		mg = 0
		d = mg
		e = 202
		f = mg
		g = i
		goto a
	}
	zT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	zU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zV = m.G9
	zW = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[300])))
	if zU != zV {
		goto eh
	}
	zX = m.Env.PyDict_SetItem(m, h, mh, af)
	a = m.M
	mi = zX
ei:
	mj = 0
	if mj <= mi {
		goto ej
	}
	d = mj
	e = 202
	f = af
	g = i
	goto a
eh:
	zY = m.Env.PyObject_SetItem(m, h, mh, af)
	a = m.M
	mi = zY
	goto ei
ej:
	mk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mk {
		goto aP
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ml
	if ml != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aP:
	mm = 0
	bs = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[301])))
	z0 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[228])))
	z1 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[192])))
	z2 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[302])))
	aS = Fn11367(m, bs+860272, zZ, mm, z0, z1, z2)
	a = m.M
	if aS == 0 {
		d = 0
		e = 206
		f = mm
		g = i
		goto a
	}
	z3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	z4 = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[303])))
	aB = Fn11369(m, z5, b+68, -2147483647)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mn {
		goto aQ
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mo
	if mo != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aQ:
	if aB == 0 {
		mp = 0
		d = mp
		e = 206
		f = mp
		g = i
		goto a
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z7 = m.G9
	z8 = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[304])))
	if z6 != z7 {
		goto ek
	}
	z9 = m.Env.PyDict_SetItem(m, h, mq, aB)
	a = m.M
	mr = z9
el:
	ms = 0
	if ms <= mr {
		goto em
	}
	d = ms
	e = 206
	f = aB
	g = i
	goto a
ek:
	Aa = m.Env.PyObject_SetItem(m, h, mq, aB)
	a = m.M
	mr = Aa
	goto el
em:
	mt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mt {
		goto aR
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mu
	if mu != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aR:
	bt = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[305])))
	Ac = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[228])))
	Ad = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[192])))
	Ae = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[306])))
	ag = Fn11367(m, bt+860288, Ab, 0, Ac, Ad, Ae)
	a = m.M
	if ag == 0 {
		mv = 0
		d = mv
		e = 211
		f = mv
		g = i
		goto a
	}
	Af = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	Ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Ah = m.G9
	Ai = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[307])))
	if Ag != Ah {
		goto en
	}
	Aj = m.Env.PyDict_SetItem(m, h, mw, ag)
	a = m.M
	mx = Aj
eo:
	my = 0
	if my <= mx {
		goto ep
	}
	d = my
	e = 211
	f = ag
	g = i
	goto a
en:
	Ak = m.Env.PyObject_SetItem(m, h, mw, ag)
	a = m.M
	mx = Ak
	goto eo
ep:
	mz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mz {
		goto aS
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mA
	if mA != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aS:
	bu = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[308])))
	Am = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[228])))
	An = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[192])))
	Ao = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[309])))
	ah = Fn11367(m, bu+860304, Al, 0, Am, An, Ao)
	a = m.M
	if ah == 0 {
		mB = 0
		d = mB
		e = 224
		f = mB
		g = i
		goto a
	}
	Ap = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	Aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Ar = m.G9
	As = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[310])))
	if Aq != Ar {
		goto eq
	}
	At = m.Env.PyDict_SetItem(m, h, mC, ah)
	a = m.M
	mD = At
er:
	mE = 0
	if mE <= mD {
		goto es
	}
	d = mE
	e = 224
	f = ah
	g = i
	goto a
eq:
	Au = m.Env.PyObject_SetItem(m, h, mC, ah)
	a = m.M
	mD = Au
	goto er
es:
	mF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mF {
		goto aT
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mG
	if mG != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aT:
	bv = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[311])))
	Aw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[228])))
	Ax = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[192])))
	Ay = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[312])))
	ai = Fn11367(m, bv+860320, Av, 0, Aw, Ax, Ay)
	a = m.M
	if ai == 0 {
		mH = 0
		d = mH
		e = 232
		f = mH
		g = i
		goto a
	}
	Az = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	AA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	AB = m.G9
	AC = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[313])))
	if AA != AB {
		goto et
	}
	AD = m.Env.PyDict_SetItem(m, h, mI, ai)
	a = m.M
	mJ = AD
eu:
	mK = 0
	if mK <= mJ {
		goto ev
	}
	d = mK
	e = 232
	f = ai
	g = i
	goto a
et:
	AE = m.Env.PyObject_SetItem(m, h, mI, ai)
	a = m.M
	mJ = AE
	goto eu
ev:
	mL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < mL {
		goto aU
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = mM
	if mM != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aU:
	bw = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[314])))
	AG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[228])))
	AH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[192])))
	AI = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[315])))
	aj = Fn11367(m, bw+860336, AF, 0, AG, AH, AI)
	a = m.M
	if aj == 0 {
		mN = 0
		d = mN
		e = 239
		f = mN
		g = i
		goto a
	}
	AJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	AK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	AL = m.G9
	AM = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[316])))
	if AK != AL {
		goto ew
	}
	AN = m.Env.PyDict_SetItem(m, q, mO, aj)
	a = m.M
	mP = AN
ex:
	mQ = 0
	if mQ <= mP {
		goto ey
	}
	d = mQ
	e = 239
	f = aj
	g = i
	goto a
ew:
	AO = m.Env.PyObject_SetItem(m, q, mO, aj)
	a = m.M
	mP = AO
	goto ex
ey:
	mR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < mR {
		goto aV
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = mS
	if mS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aV:
	bx = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[317])))
	AQ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[228])))
	AR = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[192])))
	AS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[318])))
	ak = Fn11367(m, bx+860352, AP, 0, AQ, AR, AS)
	a = m.M
	if ak == 0 {
		mT = 0
		d = mT
		e = 243
		f = mT
		g = i
		goto a
	}
	AT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	AU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	AV = m.G9
	AW = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[319])))
	if AU != AV {
		goto ez
	}
	AX = m.Env.PyDict_SetItem(m, q, mU, ak)
	a = m.M
	mV = AX
eA:
	mW = 0
	if mW <= mV {
		goto eB
	}
	d = mW
	e = 243
	f = ak
	g = i
	goto a
ez:
	AY = m.Env.PyObject_SetItem(m, q, mU, ak)
	a = m.M
	mV = AY
	goto eA
eB:
	mX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < mX {
		goto aW
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = mY
	if mY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aW:
	by = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[320])))
	A0 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[228])))
	A1 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[192])))
	A2 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[321])))
	al = Fn11367(m, by+860368, AZ, 0, A0, A1, A2)
	a = m.M
	if al == 0 {
		mZ = 0
		d = mZ
		e = 252
		f = mZ
		g = i
		goto a
	}
	A3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	A4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	A5 = m.G9
	A6 = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[322])))
	if A4 != A5 {
		goto eC
	}
	A7 = m.Env.PyDict_SetItem(m, q, m0, al)
	a = m.M
	m1 = A7
eD:
	m2 = 0
	if m2 <= m1 {
		goto eE
	}
	d = m2
	e = 252
	f = al
	g = i
	goto a
eC:
	A8 = m.Env.PyObject_SetItem(m, q, m0, al)
	a = m.M
	m1 = A8
	goto eD
eE:
	m3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < m3 {
		goto aX
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = m4
	if m4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aX:
	bz = m.G1
	A9 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[323])))
	Ba = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[228])))
	Bb = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[192])))
	Bc = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[324])))
	am = Fn11367(m, bz+860384, A9, 0, Ba, Bb, Bc)
	a = m.M
	if am == 0 {
		m5 = 0
		d = m5
		e = 257
		f = m5
		g = i
		goto a
	}
	Bd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	Be = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Bf = m.G9
	Bg = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[325])))
	if Be != Bf {
		goto eF
	}
	Bh = m.Env.PyDict_SetItem(m, q, m6, am)
	a = m.M
	m7 = Bh
eG:
	m8 = 0
	if m8 <= m7 {
		goto eH
	}
	d = m8
	e = 257
	f = am
	g = i
	goto a
eF:
	Bi = m.Env.PyObject_SetItem(m, q, m6, am)
	a = m.M
	m7 = Bi
	goto eG
eH:
	m9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < m9 {
		goto aY
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = na
	if na != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aY:
	Bj = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[245])))
	Bl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aC = Fn11366(m, cN, Bk, Bl, q)
	a = m.M
	if aC == 0 {
		aU = bb
		aV = i
		goto g
	}
	Bm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	nb = 0
	nc = m.G1
	Bn = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[192])))
	Bo = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[245])))
	Bp = m.Env.PyDict_SetItem(m, Bn, Bo, aC)
	a = m.M
	if Bp < nb {
		d = nb
		e = bb
		f = aC
		g = i
		goto a
	}
	nd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nd {
		goto aZ
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ne
	if ne != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aZ:
	nf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nf {
		goto a0
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ng
	if ng != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	nh = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < nh {
		goto a1
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = ni
	if ni != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nj = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < nj {
		goto a2
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = nk
	if nk != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
a2:
	nl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nl
	Bq = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[217])))
	bA = Fn11362(m, Br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bA
	if bA != 0 {
		goto cp
	}
	cO = 263
	cP = nl
	goto l
cq:
	Bv = m.Env.PyObject_GetAttr(m, bA, nm)
	a = m.M
	aD = Bv
	goto cr
cs:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	no = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < no {
		goto a3
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = np
	if np != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
a3:
	nq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	nr = 1
	ns = m.Env.PyTuple_FromArray(m, b+64, nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ns
	if ns == 0 {
		cj = 0
		ck = 263
		cl = nr
		cm = nq
		goto i
	}
	nt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nt {
		goto a4
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = nu
	if nu != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a4:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	nv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < nv {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = nv + 1
eI:
	bB = Fn11363(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bB
	an = 1
	cQ = 263
	eh = 0
	if bB == 0 {
		d = eh
		e = cQ
		f = 0
		g = an
		goto a
	}
	nw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < nw {
		goto a5
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = nx
	if nx != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a5:
	ei = Fn11364(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ei
	if ei == 0 {
		d = eh
		e = cQ
		f = 0
		g = an
		goto a
	}
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[326])))
	Bw = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[228])))
	c = Fn11365(m, ei, bB, nz, nz, Bw)
	a = m.M
	if c == 0 {
		d = eh
		e = cQ
		f = 0
		g = an
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bB == ej {
		cR = ej
		goto eJ
	}
	nA = 0
	Bx = m.G1
	By = m.Env.PyDict_SetItemString(m, c, Bx+106098, ej)
	a = m.M
	if By < nA {
		d = nA
		e = cQ
		f = c
		g = an
		goto a
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cR = Bz
eJ:
	nB = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < nB {
		goto a6
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = nC
	if nC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	BA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BB = m.G9
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[203])))
	nF = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[327])))
	if BA != BB {
		goto eK
	}
	BC = m.Env.PyDict_SetItem(m, c, nF, nE)
	a = m.M
	nG = BC
eL:
	nH = 0
	if nH <= nG {
		goto eM
	}
	d = nH
	e = 264
	f = c
	g = an
	goto a
eK:
	BD = m.Env.PyObject_SetItem(m, c, nF, nE)
	a = m.M
	nG = BD
	goto eL
eM:
	BE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BF = m.G9
	BG = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[328])))
	if BE != BF {
		goto eN
	}
	BH = m.G5
	BI = m.Env.PyDict_SetItem(m, c, nI, BH)
	a = m.M
	nJ = BI
eO:
	nK = 0
	if nK <= nJ {
		goto eP
	}
	d = nK
	e = 266
	f = c
	g = an
	goto a
eN:
	BJ = m.G5
	BK = m.Env.PyObject_SetItem(m, c, nI, BJ)
	a = m.M
	nJ = BK
	goto eO
eP:
	BL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BM = m.G9
	BN = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[329])))
	if BL != BM {
		goto eQ
	}
	BO = m.G5
	BP = m.Env.PyDict_SetItem(m, c, nL, BO)
	a = m.M
	nM = BP
eR:
	nN = 0
	if nN <= nM {
		goto eS
	}
	d = nN
	e = 267
	f = c
	g = an
	goto a
eQ:
	BQ = m.G5
	BR = m.Env.PyObject_SetItem(m, c, nL, BQ)
	a = m.M
	nM = BR
	goto eR
eS:
	BS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BT = m.G9
	BU = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[330])))
	if BS != BT {
		goto eT
	}
	BV = m.G5
	BW = m.Env.PyDict_SetItem(m, c, nO, BV)
	a = m.M
	nP = BW
eU:
	nQ = 0
	if nQ <= nP {
		goto eV
	}
	d = nQ
	e = 268
	f = c
	g = an
	goto a
eT:
	BX = m.G5
	BY = m.Env.PyObject_SetItem(m, c, nO, BX)
	a = m.M
	nP = BY
	goto eU
eV:
	nR = 0
	bC = m.G1
	BZ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[331])))
	B0 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[228])))
	B1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[192])))
	B2 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[332])))
	ek = Fn11367(m, bC+860400, BZ, nR, B0, B1, B2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ek
	if ek != 0 {
		goto eW
	}
	j = nR
	k = 270
b:
	cj = j
	ck = k
	cl = 1
	cm = c
	goto i
eW:
	B3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ek)
	a = m.M
	B4 = m.G1
	B5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	el = *(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(B5)+64)) = el
	nS = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < nS {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = nS + 1
eX:
	B6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B7 = m.G9
	B8 = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[252])))
	nU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B6 != B7 {
		goto eY
	}
	B9 = m.Env.PyDict_SetItem(m, c, nT, nU)
	a = m.M
	nV = B9
eZ:
	nW = 0
	if nW <= nV {
		goto e0
	}
	d = nW
	e = 270
	f = c
	g = 1
	goto a
eY:
	Ca = m.Env.PyObject_SetItem(m, c, nT, nU)
	a = m.M
	nV = Ca
	goto eZ
e0:
	em = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nX = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < nX {
		goto a7
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = nY
	if nY != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
a7:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = en
	bD = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[334])))
	Cc = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[228])))
	Cd = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[192])))
	Ce = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[335])))
	eo = Fn11367(m, bD+860416, Cb, en, Cc, Cd, Ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eo
	if eo == 0 {
		j = en
		k = 353
		goto b
	}
	Cf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eo)
	a = m.M
	Cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ch = m.G9
	Ci = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[336])))
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Cg != Ch {
		goto e1
	}
	Cj = m.Env.PyDict_SetItem(m, c, nZ, n0)
	a = m.M
	n1 = Cj
e2:
	n2 = 0
	if n2 <= n1 {
		goto e3
	}
	d = n2
	e = 353
	f = c
	g = 1
	goto a
e1:
	Ck = m.Env.PyObject_SetItem(m, c, nZ, n0)
	a = m.M
	n1 = Ck
	goto e2
e3:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n3 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < n3 {
		goto a8
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = n4
	if n4 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
a8:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eq
	bE = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[337])))
	Cm = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[228])))
	Cn = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[192])))
	Co = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[338])))
	er = Fn11367(m, bE+860432, Cl, eq, Cm, Cn, Co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	if er == 0 {
		j = eq
		k = 364
		goto b
	}
	Cp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, er)
	a = m.M
	Cq = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	es = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(Cr)+64)) = es
	n5 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < n5 {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = n5 + 1
e4:
	Cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ct = m.G9
	Cu = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[339])))
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Cs != Ct {
		goto e5
	}
	Cv = m.Env.PyDict_SetItem(m, c, n6, n7)
	a = m.M
	n8 = Cv
e6:
	n9 = 0
	if n9 <= n8 {
		goto e7
	}
	d = n9
	e = 364
	f = c
	g = 1
	goto a
e5:
	Cw = m.Env.PyObject_SetItem(m, c, n6, n7)
	a = m.M
	n8 = Cw
	goto e6
e7:
	et = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oa = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < oa {
		goto a9
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = ob
	if ob != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
a9:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eu
	bF = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[340])))
	Cy = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[228])))
	Cz = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[192])))
	CA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[341])))
	ev = Fn11367(m, bF+860448, Cx, eu, Cy, Cz, CA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ev
	if ev == 0 {
		j = eu
		k = 374
		goto b
	}
	CB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ev)
	a = m.M
	CC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CD = m.G9
	CE = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[342])))
	od = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if CC != CD {
		goto e8
	}
	CF = m.Env.PyDict_SetItem(m, c, oc, od)
	a = m.M
	oe = CF
e9:
	of = 0
	if of <= oe {
		goto fa
	}
	d = of
	e = 374
	f = c
	g = 1
	goto a
e8:
	CG = m.Env.PyObject_SetItem(m, c, oc, od)
	a = m.M
	oe = CG
	goto e9
fa:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+56))
	og = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < og {
		goto ba
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = oh
	if oh != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
ba:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ex
	bG = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[343])))
	CI = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[228])))
	CJ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[192])))
	CK = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[344])))
	ey = Fn11367(m, bG+860464, CH, ex, CI, CJ, CK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ey
	if ey == 0 {
		j = ex
		k = 382
		goto b
	}
	CL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ey)
	a = m.M
	CM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CN = m.G9
	CO = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[345])))
	oj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if CM != CN {
		goto fb
	}
	CP = m.Env.PyDict_SetItem(m, c, oi, oj)
	a = m.M
	ok = CP
fc:
	ol = 0
	if ol <= ok {
		goto fd
	}
	d = ol
	e = 382
	f = c
	g = 1
	goto a
fb:
	CQ = m.Env.PyObject_SetItem(m, c, oi, oj)
	a = m.M
	ok = CQ
	goto fc
fd:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+56))
	om = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < om {
		goto bb
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = on
	if on != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
bb:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eA
	bH = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[346])))
	CS = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[228])))
	CT = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[192])))
	CU = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[347])))
	eB = Fn11367(m, bH+860480, CR, eA, CS, CT, CU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eB
	if eB == 0 {
		j = eA
		k = 385
		goto b
	}
	CV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eB)
	a = m.M
	CW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CX = m.G9
	CY = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[348])))
	op = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if CW != CX {
		goto fe
	}
	CZ = m.Env.PyDict_SetItem(m, c, oo, op)
	a = m.M
	oq = CZ
ff:
	or = 0
	if or <= oq {
		goto fg
	}
	d = or
	e = 385
	f = c
	g = 1
	goto a
fe:
	C0 = m.Env.PyObject_SetItem(m, c, oo, op)
	a = m.M
	oq = C0
	goto ff
fg:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	os = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < os {
		goto bc
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = ot
	if ot != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bc:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eD
	bI = m.G1
	C1 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[349])))
	C2 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[228])))
	C3 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[192])))
	C4 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[350])))
	eE = Fn11367(m, bI+860496, C1, eD, C2, C3, C4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eE
	if eE == 0 {
		j = eD
		k = 393
		goto b
	}
	C5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eE)
	a = m.M
	C6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C7 = m.G9
	C8 = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[351])))
	ov = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C6 != C7 {
		goto fh
	}
	C9 = m.Env.PyDict_SetItem(m, c, ou, ov)
	a = m.M
	ow = C9
fi:
	ox = 0
	if ox <= ow {
		goto fj
	}
	d = ox
	e = 393
	f = c
	g = 1
	goto a
fh:
	Da = m.Env.PyObject_SetItem(m, c, ou, ov)
	a = m.M
	ow = Da
	goto fi
fj:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oy = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < oy {
		goto bd
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = oz
	if oz != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bd:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eG
	bJ = m.G1
	Db = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[352])))
	Dc = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[228])))
	Dd = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[192])))
	De = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[353])))
	eH = Fn11367(m, bJ+860512, Db, eG, Dc, Dd, De)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eH
	if eH == 0 {
		j = eG
		k = 429
		goto b
	}
	Df = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eH)
	a = m.M
	Dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Dh = m.G9
	Di = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(Di)+uint32(_consts[354])))
	oB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Dg != Dh {
		goto fk
	}
	Dj = m.Env.PyDict_SetItem(m, c, oA, oB)
	a = m.M
	oC = Dj
fl:
	oD = 0
	if oD <= oC {
		goto fm
	}
	d = oD
	e = 429
	f = c
	g = 1
	goto a
fk:
	Dk = m.Env.PyObject_SetItem(m, c, oA, oB)
	a = m.M
	oC = Dk
	goto fl
fm:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oE = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < oE {
		goto be
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = oF
	if oF != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
be:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eJ
	bK = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[355])))
	Dm = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[228])))
	Dn = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[192])))
	Do = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[356])))
	eK = Fn11367(m, bK+860528, Dl, eJ, Dm, Dn, Do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eK
	if eK == 0 {
		j = eJ
		k = 438
		goto b
	}
	Dp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eK)
	a = m.M
	Dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Dr = m.G9
	Ds = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[357])))
	oH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Dq != Dr {
		goto fn
	}
	Dt = m.Env.PyDict_SetItem(m, c, oG, oH)
	a = m.M
	oI = Dt
fo:
	oJ = 0
	if oJ <= oI {
		goto fp
	}
	d = oJ
	e = 438
	f = c
	g = 1
	goto a
fn:
	Du = m.Env.PyObject_SetItem(m, c, oG, oH)
	a = m.M
	oI = Du
	goto fo
fp:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oK = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < oK {
		goto bf
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = oL
	if oL != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
bf:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eM
	bL = m.G1
	Dv = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[358])))
	Dw = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[228])))
	Dx = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[192])))
	Dy = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[359])))
	eN = Fn11367(m, bL+860544, Dv, eM, Dw, Dx, Dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eN
	if eN == 0 {
		j = eM
		k = 453
		goto b
	}
	Dz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eN)
	a = m.M
	DA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DB = m.G9
	DC = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[360])))
	oN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if DA != DB {
		goto fq
	}
	DD = m.Env.PyDict_SetItem(m, c, oM, oN)
	a = m.M
	oO = DD
fr:
	oP = 0
	if oP <= oO {
		goto fs
	}
	d = oP
	e = 453
	f = c
	g = 1
	goto a
fq:
	DE = m.Env.PyObject_SetItem(m, c, oM, oN)
	a = m.M
	oO = DE
	goto fr
fs:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oQ = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < oQ {
		goto bg
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = oR
	if oR != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bg:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eP
	bM = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[361])))
	DG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[228])))
	DH = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[192])))
	DI = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[362])))
	eQ = Fn11367(m, bM+860560, DF, eP, DG, DH, DI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eQ
	if eQ == 0 {
		j = eP
		k = 488
		goto b
	}
	DJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eQ)
	a = m.M
	DK = m.G1
	DL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eR = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(DL)+64)) = eR
	oS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < oS {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = oS + 1
ft:
	DM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DN = m.G9
	DO = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[363])))
	oU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if DM != DN {
		goto fu
	}
	DP = m.Env.PyDict_SetItem(m, c, oT, oU)
	a = m.M
	oV = DP
fv:
	oW = 0
	if oW <= oV {
		goto fw
	}
	d = oW
	e = 488
	f = c
	g = 1
	goto a
fu:
	DQ = m.Env.PyObject_SetItem(m, c, oT, oU)
	a = m.M
	oV = DQ
	goto fv
fw:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oX = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < oX {
		goto bh
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = oY
	if oY != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
bh:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eT
	bN = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[364])))
	DS = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[228])))
	DT = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[192])))
	DU = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[365])))
	eU = Fn11367(m, bN+860576, DR, eT, DS, DT, DU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eU
	if eU == 0 {
		j = eT
		k = 496
		goto b
	}
	DV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eU)
	a = m.M
	DW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DX = m.G9
	DY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[366])))
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if DW != DX {
		goto fx
	}
	DZ = m.Env.PyDict_SetItem(m, c, oZ, o0)
	a = m.M
	o1 = DZ
fy:
	o2 = 0
	if o2 <= o1 {
		goto fz
	}
	d = o2
	e = 496
	f = c
	g = 1
	goto a
fx:
	D0 = m.Env.PyObject_SetItem(m, c, oZ, o0)
	a = m.M
	o1 = D0
	goto fy
fz:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o3 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < o3 {
		goto bi
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = o4
	if o4 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bi:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eW
	bO = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[367])))
	D2 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[228])))
	D3 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[192])))
	D4 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[368])))
	eX = Fn11367(m, bO+860592, D1, eW, D2, D3, D4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eX
	if eX == 0 {
		j = eW
		k = 536
		goto b
	}
	D5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eX)
	a = m.M
	D6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D7 = m.G9
	D8 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[369])))
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D6 != D7 {
		goto fA
	}
	D9 = m.Env.PyDict_SetItem(m, c, o5, o6)
	a = m.M
	o7 = D9
fB:
	o8 = 0
	if o8 <= o7 {
		goto fC
	}
	d = o8
	e = 536
	f = c
	g = 1
	goto a
fA:
	Ea = m.Env.PyObject_SetItem(m, c, o5, o6)
	a = m.M
	o7 = Ea
	goto fB
fC:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o9 = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < o9 {
		goto bj
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = pa
	if pa != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
bj:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eZ
	bP = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[370])))
	Ec = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[228])))
	Ed = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[192])))
	Ee = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[371])))
	e0 = Fn11367(m, bP+860608, Eb, eZ, Ec, Ed, Ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e0
	if e0 == 0 {
		j = eZ
		k = 552
		goto b
	}
	Ef = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e0)
	a = m.M
	Eg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Eh = m.G9
	Ei = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[372])))
	pc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Eg != Eh {
		goto fD
	}
	Ej = m.Env.PyDict_SetItem(m, c, pb, pc)
	a = m.M
	pd = Ej
fE:
	pe = 0
	if pe <= pd {
		goto fF
	}
	d = pe
	e = 552
	f = c
	g = 1
	goto a
fD:
	Ek = m.Env.PyObject_SetItem(m, c, pb, pc)
	a = m.M
	pd = Ek
	goto fE
fF:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pf = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < pf {
		goto bk
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = pg
	if pg != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
bk:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e2
	bQ = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[373])))
	Em = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[228])))
	En = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[192])))
	Eo = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[374])))
	e3 = Fn11367(m, bQ+860624, El, e2, Em, En, Eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e3
	if e3 == 0 {
		j = e2
		k = 561
		goto b
	}
	Ep = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e3)
	a = m.M
	Eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Er = m.G9
	Es = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(Es)+uint32(_consts[375])))
	pi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Eq != Er {
		goto fG
	}
	Et = m.Env.PyDict_SetItem(m, c, ph, pi)
	a = m.M
	pj = Et
fH:
	pk = 0
	if pk <= pj {
		goto fI
	}
	d = pk
	e = 561
	f = c
	g = 1
	goto a
fG:
	Eu = m.Env.PyObject_SetItem(m, c, ph, pi)
	a = m.M
	pj = Eu
	goto fH
fI:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pl = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < pl {
		goto bl
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = pm
	if pm != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
bl:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e5
	bR = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[376])))
	Ew = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[228])))
	Ex = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[192])))
	Ey = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[377])))
	e6 = Fn11367(m, bR+860640, Ev, e5, Ew, Ex, Ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e6
	if e6 == 0 {
		j = e5
		k = 571
		goto b
	}
	Ez = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e6)
	a = m.M
	EA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EB = m.G9
	EC = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[378])))
	po = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if EA != EB {
		goto fJ
	}
	ED = m.Env.PyDict_SetItem(m, c, pn, po)
	a = m.M
	pp = ED
fK:
	pq = 0
	if pq <= pp {
		goto fL
	}
	d = pq
	e = 571
	f = c
	g = 1
	goto a
fJ:
	EE = m.Env.PyObject_SetItem(m, c, pn, po)
	a = m.M
	pp = EE
	goto fK
fL:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pr = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < pr {
		goto bm
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = ps
	if ps != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
bm:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e8
	bS = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[379])))
	EG = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[228])))
	EH = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[192])))
	EI = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[380])))
	e9 = Fn11367(m, bS+860656, EF, e8, EG, EH, EI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e9
	if e9 == 0 {
		j = e8
		k = 612
		goto b
	}
	EJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e9)
	a = m.M
	EK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EL = m.G9
	EM = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[381])))
	pu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if EK != EL {
		goto fM
	}
	EN = m.Env.PyDict_SetItem(m, c, pt, pu)
	a = m.M
	pv = EN
fN:
	pw = 0
	if pw <= pv {
		goto fO
	}
	d = pw
	e = 612
	f = c
	g = 1
	goto a
fM:
	EO = m.Env.PyObject_SetItem(m, c, pt, pu)
	a = m.M
	pv = EO
	goto fN
fO:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	px = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < px {
		goto bn
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = py
	if py != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
bn:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fb
	bT = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[382])))
	EQ = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[228])))
	ER = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[192])))
	ES = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[383])))
	fc = Fn11367(m, bT+860672, EP, fb, EQ, ER, ES)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fc
	if fc == 0 {
		j = fb
		k = 633
		goto b
	}
	ET = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fc)
	a = m.M
	EU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EV = m.G9
	EW = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(EW)+uint32(_consts[384])))
	pA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if EU != EV {
		goto fP
	}
	EX = m.Env.PyDict_SetItem(m, c, pz, pA)
	a = m.M
	pB = EX
fQ:
	pC = 0
	if pC <= pB {
		goto fR
	}
	d = pC
	e = 633
	f = c
	g = 1
	goto a
fP:
	EY = m.Env.PyObject_SetItem(m, c, pz, pA)
	a = m.M
	pB = EY
	goto fQ
fR:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pD = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < pD {
		goto bo
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = pE
	if pE != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
bo:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fe
	bU = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[385])))
	E0 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[228])))
	E1 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[192])))
	E2 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[386])))
	ff = Fn11367(m, bU+860688, EZ, fe, E0, E1, E2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ff
	if ff == 0 {
		j = fe
		k = 643
		goto b
	}
	E3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ff)
	a = m.M
	E4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E5 = m.G9
	E6 = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[387])))
	pG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E4 != E5 {
		goto fS
	}
	E7 = m.Env.PyDict_SetItem(m, c, pF, pG)
	a = m.M
	pH = E7
fT:
	pI = 0
	if pI <= pH {
		goto fU
	}
	d = pI
	e = 643
	f = c
	g = 1
	goto a
fS:
	E8 = m.Env.PyObject_SetItem(m, c, pF, pG)
	a = m.M
	pH = E8
	goto fT
fU:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pJ = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < pJ {
		goto bp
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = pK
	if pK != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
bp:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fh
	bV = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[388])))
	Fa = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[228])))
	Fb = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[192])))
	Fc = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[389])))
	fi = Fn11367(m, bV+860704, E9, fh, Fa, Fb, Fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fi
	if fi == 0 {
		j = fh
		k = 648
		goto b
	}
	Fd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fi)
	a = m.M
	Fe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ff = m.G9
	Fg = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[390])))
	pM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Fe != Ff {
		goto fV
	}
	Fh = m.Env.PyDict_SetItem(m, c, pL, pM)
	a = m.M
	pN = Fh
fW:
	pO = 0
	if pO <= pN {
		goto fX
	}
	d = pO
	e = 648
	f = c
	g = 1
	goto a
fV:
	Fi = m.Env.PyObject_SetItem(m, c, pL, pM)
	a = m.M
	pN = Fi
	goto fW
fX:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pP = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < pP {
		goto bq
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = pQ
	if pQ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
bq:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fk
	bW = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[391])))
	Fk = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[228])))
	Fl = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[192])))
	Fm = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[392])))
	fl = Fn11367(m, bW+860720, Fj, fk, Fk, Fl, Fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fl
	if fl == 0 {
		j = fk
		k = 661
		goto b
	}
	Fn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fl)
	a = m.M
	Fo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fp = m.G9
	Fq = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[393])))
	pS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Fo != Fp {
		goto fY
	}
	Fr = m.Env.PyDict_SetItem(m, c, pR, pS)
	a = m.M
	pT = Fr
fZ:
	pU = 0
	if pU <= pT {
		goto f0
	}
	d = pU
	e = 661
	f = c
	g = 1
	goto a
fY:
	Fs = m.Env.PyObject_SetItem(m, c, pR, pS)
	a = m.M
	pT = Fs
	goto fZ
f0:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pV = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < pV {
		goto br
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = pW
	if pW != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
br:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fn
	bX = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[394])))
	Fu = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[228])))
	Fv = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[192])))
	Fw = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[395])))
	fo = Fn11367(m, bX+860736, Ft, fn, Fu, Fv, Fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fo
	if fo == 0 {
		j = fn
		k = 679
		goto b
	}
	Fx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
	a = m.M
	Fy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fz = m.G9
	FA = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[396])))
	pY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Fy != Fz {
		goto f1
	}
	FB = m.Env.PyDict_SetItem(m, c, pX, pY)
	a = m.M
	pZ = FB
f2:
	p0 = 0
	if p0 <= pZ {
		goto f3
	}
	d = p0
	e = 679
	f = c
	g = 1
	goto a
f1:
	FC = m.Env.PyObject_SetItem(m, c, pX, pY)
	a = m.M
	pZ = FC
	goto f2
f3:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p1 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < p1 {
		goto bs
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = p2
	if p2 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
bs:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fq
	bY = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[397])))
	FE = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[228])))
	FF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[192])))
	FG = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[398])))
	fr = Fn11367(m, bY+860752, FD, fq, FE, FF, FG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fr
	if fr == 0 {
		j = fq
		k = 686
		goto b
	}
	FH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fr)
	a = m.M
	FI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	FJ = m.G9
	FK = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(FK)+uint32(_consts[399])))
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if FI != FJ {
		goto f4
	}
	FL = m.Env.PyDict_SetItem(m, c, p3, p4)
	a = m.M
	p5 = FL
f5:
	p6 = 0
	if p6 <= p5 {
		goto f6
	}
	d = p6
	e = 686
	f = c
	g = 1
	goto a
f4:
	FM = m.Env.PyObject_SetItem(m, c, p3, p4)
	a = m.M
	p5 = FM
	goto f5
f6:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p7 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < p7 {
		goto bt
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = p8
	if p8 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
bt:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ft
	bZ = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[400])))
	FO = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[228])))
	FP = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[192])))
	FQ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[401])))
	fu = Fn11367(m, bZ+860768, FN, ft, FO, FP, FQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fu
	if fu == 0 {
		j = ft
		k = 710
		goto b
	}
	FR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fu)
	a = m.M
	FS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	FT = m.G9
	FU = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[402])))
	qa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if FS != FT {
		goto f7
	}
	FV = m.Env.PyDict_SetItem(m, c, p9, qa)
	a = m.M
	qb = FV
f8:
	qc = 0
	if qc <= qb {
		goto f9
	}
	d = qc
	e = 710
	f = c
	g = 1
	goto a
f7:
	FW = m.Env.PyObject_SetItem(m, c, p9, qa)
	a = m.M
	qb = FW
	goto f8
f9:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qd = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < qd {
		goto bu
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = qe
	if qe != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
bu:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fw
	b0 = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[403])))
	FY = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[228])))
	FZ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[192])))
	F0 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[404])))
	fx = Fn11367(m, b0+860784, FX, fw, FY, FZ, F0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fx
	if fx == 0 {
		j = fw
		k = 726
		goto b
	}
	F1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fx)
	a = m.M
	F2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F3 = m.G9
	F4 = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[405])))
	qg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F2 != F3 {
		goto ga
	}
	F5 = m.Env.PyDict_SetItem(m, c, qf, qg)
	a = m.M
	qh = F5
gb:
	qi = 0
	if qi <= qh {
		goto gc
	}
	d = qi
	e = 726
	f = c
	g = 1
	goto a
ga:
	F6 = m.Env.PyObject_SetItem(m, c, qf, qg)
	a = m.M
	qh = F6
	goto gb
gc:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qj = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < qj {
		goto bv
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = qk
	if qk != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
bv:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fz
	b1 = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[406])))
	F8 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[228])))
	F9 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[192])))
	Ga = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[407])))
	fA = Fn11367(m, b1+860800, F7, fz, F8, F9, Ga)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fA
	if fA == 0 {
		j = fz
		k = 735
		goto b
	}
	Gb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fA)
	a = m.M
	Gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Gd = m.G9
	Ge = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[408])))
	qm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Gc != Gd {
		goto gd
	}
	Gf = m.Env.PyDict_SetItem(m, c, ql, qm)
	a = m.M
	qn = Gf
ge:
	qo = 0
	if qo <= qn {
		goto gf
	}
	d = qo
	e = 735
	f = c
	g = 1
	goto a
gd:
	Gg = m.Env.PyObject_SetItem(m, c, ql, qm)
	a = m.M
	qn = Gg
	goto ge
gf:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qp = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < qp {
		goto bw
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = qq
	if qq != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
bw:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fC
	b2 = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[409])))
	Gi = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[228])))
	Gj = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[192])))
	Gk = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[410])))
	fD = Fn11367(m, b2+860816, Gh, fC, Gi, Gj, Gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fD
	if fD == 0 {
		j = fC
		k = 757
		goto b
	}
	Gl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fD)
	a = m.M
	Gm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Gn = m.G9
	Go = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[411])))
	qs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Gm != Gn {
		goto gg
	}
	Gp = m.Env.PyDict_SetItem(m, c, qr, qs)
	a = m.M
	qt = Gp
gh:
	qu = 0
	if qu <= qt {
		goto gi
	}
	d = qu
	e = 757
	f = c
	g = 1
	goto a
gg:
	Gq = m.Env.PyObject_SetItem(m, c, qr, qs)
	a = m.M
	qt = Gq
	goto gh
gi:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qv = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < qv {
		goto bx
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = qw
	if qw != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
bx:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fF
	b3 = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[412])))
	Gs = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[228])))
	Gt = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[192])))
	Gu = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[413])))
	fG = Fn11367(m, b3+860832, Gr, fF, Gs, Gt, Gu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fG
	if fG == 0 {
		j = fF
		k = 786
		goto b
	}
	Gv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fG)
	a = m.M
	Gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Gx = m.G9
	Gy = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[414])))
	qy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Gw != Gx {
		goto gj
	}
	Gz = m.Env.PyDict_SetItem(m, c, qx, qy)
	a = m.M
	qz = Gz
gk:
	qA = 0
	if qA <= qz {
		goto gl
	}
	d = qA
	e = 786
	f = c
	g = 1
	goto a
gj:
	GA = m.Env.PyObject_SetItem(m, c, qx, qy)
	a = m.M
	qz = GA
	goto gk
gl:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qB = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < qB {
		goto by
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = qC
	if qC != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
by:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fI
	b4 = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[415])))
	GC = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[228])))
	GD = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[192])))
	GE = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[416])))
	fJ = Fn11367(m, b4+860848, GB, fI, GC, GD, GE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fJ
	if fJ == 0 {
		j = fI
		k = 816
		goto b
	}
	GF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fJ)
	a = m.M
	GG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	GH = m.G9
	GI = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[417])))
	qE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if GG != GH {
		goto gm
	}
	GJ = m.Env.PyDict_SetItem(m, c, qD, qE)
	a = m.M
	qF = GJ
gn:
	qG = 0
	if qG <= qF {
		goto gp
	}
	d = qG
	e = 816
	f = c
	g = 1
	goto a
gm:
	GK = m.Env.PyObject_SetItem(m, c, qD, qE)
	a = m.M
	qF = GK
	goto gn
gp:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qH = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < qH {
		goto bz
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = qI
	if qI != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
bz:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fL
	b5 = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[418])))
	GM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[228])))
	GN = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[192])))
	GO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[419])))
	fM = Fn11367(m, b5+860864, GL, fL, GM, GN, GO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fM
	if fM == 0 {
		j = fL
		k = 831
		goto b
	}
	GP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fM)
	a = m.M
	GQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	GR = m.G9
	GS = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[420])))
	qK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if GQ != GR {
		goto gq
	}
	GT = m.Env.PyDict_SetItem(m, c, qJ, qK)
	a = m.M
	qL = GT
gr:
	qM = 0
	if qM <= qL {
		goto gs
	}
	d = qM
	e = 831
	f = c
	g = 1
	goto a
gq:
	GU = m.Env.PyObject_SetItem(m, c, qJ, qK)
	a = m.M
	qL = GU
	goto gr
gs:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qN = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < qN {
		goto bA
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = qO
	if qO != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
bA:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fO
	b6 = m.G1
	GV = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[421])))
	GW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[228])))
	GX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[192])))
	GY = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[422])))
	fP = Fn11367(m, b6+860880, GV, fO, GW, GX, GY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fP
	if fP == 0 {
		j = fO
		k = 860
		goto b
	}
	GZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fP)
	a = m.M
	G4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ha = m.G9
	Hb = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[423])))
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G4 != Ha {
		goto gt
	}
	Hc = m.Env.PyDict_SetItem(m, c, qP, qQ)
	a = m.M
	qR = Hc
gu:
	qS = 0
	if qS <= qR {
		goto gv
	}
	d = qS
	e = 860
	f = c
	g = 1
	goto a
gt:
	Hd = m.Env.PyObject_SetItem(m, c, qP, qQ)
	a = m.M
	qR = Hd
	goto gu
gv:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qT = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < qT {
		goto bB
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = qU
	if qU != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
bB:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fR
	b7 = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[424])))
	Hf = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[228])))
	Hg = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[192])))
	Hh = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[425])))
	fS = Fn11367(m, b7+860896, He, fR, Hf, Hg, Hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fS
	if fS == 0 {
		j = fR
		k = 863
		goto b
	}
	Hi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fS)
	a = m.M
	Hj = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fT = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(Hk)+64)) = fT
	qV = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < qV {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = qV + 1
gw:
	Hl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Hm = m.G9
	Hn = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(Hn)+uint32(_consts[426])))
	qX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Hl != Hm {
		goto gx
	}
	Ho = m.Env.PyDict_SetItem(m, c, qW, qX)
	a = m.M
	qY = Ho
gy:
	qZ = 0
	if qZ <= qY {
		goto gz
	}
	d = qZ
	e = 863
	f = c
	g = 1
	goto a
gx:
	Hp = m.Env.PyObject_SetItem(m, c, qW, qX)
	a = m.M
	qY = Hp
	goto gy
gz:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q0 = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < q0 {
		goto bC
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = q1
	if q1 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
bC:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fV
	b8 = m.G1
	Hq = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[427])))
	Hr = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[228])))
	Hs = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[192])))
	Ht = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[428])))
	fW = Fn11367(m, b8+860912, Hq, fV, Hr, Hs, Ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fW
	if fW == 0 {
		j = fV
		k = 871
		goto b
	}
	Hu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fW)
	a = m.M
	Hv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Hw = m.G9
	Hx = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[429])))
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Hv != Hw {
		goto gA
	}
	Hy = m.Env.PyDict_SetItem(m, c, q2, q3)
	a = m.M
	q4 = Hy
gB:
	q5 = 0
	if q5 <= q4 {
		goto gC
	}
	d = q5
	e = 871
	f = c
	g = 1
	goto a
gA:
	Hz = m.Env.PyObject_SetItem(m, c, q2, q3)
	a = m.M
	q4 = Hz
	goto gB
gC:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q6 = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < q6 {
		goto bD
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = q7
	if q7 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
bD:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fY
	b9 = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[430])))
	HB = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[228])))
	HC = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[192])))
	HD = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[431])))
	fZ = Fn11367(m, b9+860928, HA, fY, HB, HC, HD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fZ
	if fZ == 0 {
		j = fY
		k = 874
		goto b
	}
	HE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fZ)
	a = m.M
	HF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	HG = m.G9
	HH = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[432])))
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if HF != HG {
		goto gD
	}
	HI = m.Env.PyDict_SetItem(m, c, q8, q9)
	a = m.M
	ra = HI
gE:
	rb = 0
	if rb <= ra {
		goto gF
	}
	d = rb
	e = 874
	f = c
	g = 1
	goto a
gD:
	HJ = m.Env.PyObject_SetItem(m, c, q8, q9)
	a = m.M
	ra = HJ
	goto gE
gF:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rc = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < rc {
		goto bE
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = rd
	if rd != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
bE:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f1
	ca = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[433])))
	HL = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[228])))
	HM = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[192])))
	HN = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[434])))
	f2 = Fn11367(m, ca+860944, HK, f1, HL, HM, HN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f2
	if f2 == 0 {
		j = f1
		k = 889
		goto b
	}
	HO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f2)
	a = m.M
	HP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	HQ = m.G9
	HR = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[435])))
	rf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if HP != HQ {
		goto gG
	}
	HS = m.Env.PyDict_SetItem(m, c, re, rf)
	a = m.M
	rg = HS
gH:
	rh = 0
	if rh <= rg {
		goto gI
	}
	d = rh
	e = 889
	f = c
	g = 1
	goto a
gG:
	HT = m.Env.PyObject_SetItem(m, c, re, rf)
	a = m.M
	rg = HT
	goto gH
gI:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ri = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < ri {
		goto bF
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = rj
	if rj != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
bF:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f4
	cb = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[436])))
	HV = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[228])))
	HW = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[192])))
	HX = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[437])))
	f5 = Fn11367(m, cb+860960, HU, f4, HV, HW, HX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f5
	if f5 == 0 {
		j = f4
		k = 898
		goto b
	}
	HY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f5)
	a = m.M
	HZ = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f6 = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(H0)+64)) = f6
	rk = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < rk {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = rk + 1
gJ:
	H1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H2 = m.G9
	H3 = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[438])))
	rm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H1 != H2 {
		goto gK
	}
	H4 = m.Env.PyDict_SetItem(m, c, rl, rm)
	a = m.M
	rn = H4
gL:
	ro = 0
	if ro <= rn {
		goto gM
	}
	d = ro
	e = 898
	f = c
	g = 1
	goto a
gK:
	H5 = m.Env.PyObject_SetItem(m, c, rl, rm)
	a = m.M
	rn = H5
	goto gL
gM:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rp = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < rp {
		goto bG
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = rq
	if rq != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
bG:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f8
	cc = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[439])))
	H7 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[228])))
	H8 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[192])))
	H9 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[440])))
	f9 = Fn11367(m, cc+860976, H6, f8, H7, H8, H9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f9
	if f9 == 0 {
		j = f8
		k = 904
		goto b
	}
	Ia = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f9)
	a = m.M
	Ib = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ic = m.G9
	Id = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[441])))
	rs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Ib != Ic {
		goto gN
	}
	Ie = m.Env.PyDict_SetItem(m, c, rr, rs)
	a = m.M
	rt = Ie
gO:
	ru = 0
	if ru <= rt {
		goto gP
	}
	d = ru
	e = 904
	f = c
	g = 1
	goto a
gN:
	If = m.Env.PyObject_SetItem(m, c, rr, rs)
	a = m.M
	rt = If
	goto gO
gP:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rv = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < rv {
		goto bH
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = rw
	if rw != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
bH:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gb
	cd = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[442])))
	Ih = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[228])))
	Ii = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[192])))
	Ij = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[443])))
	gc = Fn11367(m, cd+860992, Ig, gb, Ih, Ii, Ij)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gc
	if gc == 0 {
		j = gb
		k = 909
		goto b
	}
	Ik = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gc)
	a = m.M
	Il = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Im = m.G9
	In = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[444])))
	ry = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Il != Im {
		goto gQ
	}
	Io = m.Env.PyDict_SetItem(m, c, rx, ry)
	a = m.M
	rz = Io
gR:
	rA = 0
	if rA <= rz {
		goto gS
	}
	d = rA
	e = 909
	f = c
	g = 1
	goto a
gQ:
	Ip = m.Env.PyObject_SetItem(m, c, rx, ry)
	a = m.M
	rz = Ip
	goto gR
gS:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rB = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < rB {
		goto bI
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = rC
	if rC != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
bI:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ge
	ce = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[445])))
	Ir = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[228])))
	Is = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[192])))
	It = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[446])))
	gf = Fn11367(m, ce+861008, Iq, ge, Ir, Is, It)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gf
	if gf == 0 {
		j = ge
		k = 916
		goto b
	}
	Iu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gf)
	a = m.M
	Iv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Iw = m.G9
	Ix = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[447])))
	rE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Iv != Iw {
		goto gT
	}
	Iy = m.Env.PyDict_SetItem(m, c, rD, rE)
	a = m.M
	rF = Iy
gU:
	rG = 0
	if rG <= rF {
		goto gV
	}
	d = rG
	e = 916
	f = c
	g = 1
	goto a
gT:
	Iz = m.Env.PyObject_SetItem(m, c, rD, rE)
	a = m.M
	rF = Iz
	goto gU
gV:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rH = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < rH {
		goto bJ
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = rI
	if rI != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
bJ:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gh
	cf = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[448])))
	IB = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[228])))
	IC = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[192])))
	ID = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[449])))
	gi = Fn11367(m, cf+861024, IA, gh, IB, IC, ID)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gi
	if gi == 0 {
		j = gh
		k = 924
		goto b
	}
	IE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gi)
	a = m.M
	IF = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gj = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(IG)+64)) = gj
	rJ = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < rJ {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = rJ + 1
gW:
	IH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	II = m.G9
	IJ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[451])))
	rL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if IH != II {
		goto gX
	}
	IK = m.Env.PyDict_SetItem(m, c, rK, rL)
	a = m.M
	rM = IK
gY:
	rN = 0
	if rN <= rM {
		goto gZ
	}
	d = rN
	e = 924
	f = c
	g = 1
	goto a
gX:
	IL = m.Env.PyObject_SetItem(m, c, rK, rL)
	a = m.M
	rM = IL
	goto gY
gZ:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rO = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < rO {
		goto bK
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = rP
	if rP != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
bK:
	rQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rQ
	IM = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	IN = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[326])))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gl = Fn11366(m, cS, IN, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gl
	if gl == 0 {
		gn = rQ
		gp = 263
		gq = cg
		gr = 1
		gs = c
		goto bS
	}
	IO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gl)
	a = m.M
	rR = 0
	rS = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[192])))
	IQ = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[326])))
	IR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	IS = m.Env.PyDict_SetItem(m, IP, IQ, IR)
	a = m.M
	if !(rR <= IS) {
		d = rR
		e = 263
		f = c
		g = 1
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rT = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < rT {
		goto bL
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = rU
	if rU != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	rV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rV {
		goto bM
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = rW
	if rW != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bM:
	rX = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < rX {
		goto bN
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = rY
	if rY != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bN:
	rZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rZ
	r0 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < r0 {
		goto bO
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = r1
	if r1 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bO:
	aT = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT
	if aT == 0 {
		w = rZ
		goto c
	}
	r2 = 0
	r3 = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[192])))
	IU = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[452])))
	IV = m.Env.PyDict_SetItem(m, IT, IU, aT)
	a = m.M
	if IV < r2 {
		w = r2
		goto c
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < r4 {
		H = b
		goto f
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = r5
	if r5 != 0 {
		H = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	H = b
	goto f
bU:
	I4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if I4 != 0 {
		H = z
		goto f
	}
	I5 = m.G1
	I6 = m.G3
	I7 = *(*int32)(unsafe.Add(a, uint32(I6)))
	m.Env.PyErr_SetString(m, I7, I5+45839)
	a = m.M
	H = z
	goto f
bW:
	sy = 0
	goto bX
}
func Fn12867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, fX, b, c, fY, fZ, bm, bY, f0, f1, f2, f3, f4, bZ, f5, f6 int32
	var f7, al, f8, f9, am, ga, gb, gc, gd, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, ge, aO, gf, gg, gh, gi, L, aP, N, b8, b9, gj, aQ, gk, gl int32
	var gm, gn, O, aR, P, ca, cb, gp, gq, aS, gr, gs, gt, gu, Q, aT int32
	var R, cc, cd, gv, gw, aU, gx, gy, gz, gA, S, aV, T, ce, cf, gB int32
	var gC, an, gD, aW, gE, gF, gG, gH, U, aX, V, cg, ch, ci, gI, bn int32
	var gJ, ao, cj, ck, gK, gL, gM, cl, bo, gN, W, gO, gP, gQ, gR, X int32
	var cm, aY, cn, co, cp, gS, cq, gT, cr, gU, gV, x, bp, bq, cs, gW int32
	var br, gX, ap, ct, cu, gY, gZ, g0, bs, cv, y, g1, cw, g2, cx, g3 int32
	var g4, z, cy, cz, bt, cA, cB, cC, cD, cE, g5, cF, bu, g6, cG, g7 int32
	var g8, A, cH, g9, bv, ha, aq, cI, cJ, hb, hc, hd, cK, bw, cL, B int32
	var he, cM, hf, cN, hg, hh, C, cO, cP, cQ, aZ, cR, cS, cT, cU, cV int32
	var cW, cX, hi, hj, ar, hk, hl, hm, bx, Y, cY, hn, ho, hp, cZ, as int32
	var c0, c1, c2, c3, at, hq, hr, au, c4, c5, av, hs, ht, Z, c6, c7 int32
	var a0, aa, c8, c9, aw, a1, da, D, hu, db, hv, dc, hw, hx, q, dd int32
	var de, hy, hz, by, bz, df, dg, dh, di, ax, ab, dj, dk, hA, dl, hB int32
	var dm, dn, do, dp, dq, bA, dr, ds, dt, du, hC, bB, hD, ay, dv, dw int32
	var hE, hF, hG, dx, r, hH, dy, hI, dz, hJ, hK, p, v, dA, dB, dC int32
	var hL, bC, hM, az, dD, dE, hN, hO, hP, dF, s, hQ, dG, hR, dH, hS int32
	var hT, t, dI, dJ, dK, hU, bD, hV, aA, dL, dM, hW, hX, hY, dN, u int32
	var hZ, dO, h0, dP, h1, h2, E, dQ, dR, h3, h4, a2, bE, dS, dT, dU int32
	var dV, ac, aB, dW, dX, h5, h6, dY, bF, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, bG, bH, d8, d9, h7, bI, F, h8, ea, bJ, eb, bK, ec, h9 int32
	var ad, ae, af, G, ed, ia, ib, ic, aC, ee, ef, eg, eh, H, ei, id int32
	var ie, ig, ih, ag, ej, ek, el, em, en, eo, ep, bL, eq, er, aD, aE int32
	var aF, es, et, eu, ev, ew, ex, a3, ey, ez, a4, I, a5, J, a6, eA int32
	var eB, eC, ah, eD, eE, ii, ij, a7, eF, eG, eH, eI, eJ, ai, a8, a9 int32
	var ik, il, ba, eK, eL, eM, eN, eO, eP, bM, aG, eQ, bb, eR, eS, eT int32
	var eU, aH, eV, eW, K, eX, im, in, io, ip, iq, ir, is, w, eY, it int32
	var iu, aj, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, bc, e9, fa, fb int32
	var g, fc, iv, iw, fd, fe, aI, ff, ix, fg, bN, fh, fi, aJ, iy, iz int32
	var iA, iB, bO, fj, fk, fl, iC, iD, iE, aK, fm, bP, fn, bQ, fo, fp int32
	var aL, aM, fq, fr, l, bd, fs, ft, bR, iF, bS, be, bT, fu, fv, fw int32
	var bU, iG, fx, fy, iH, iI, iJ, fz, iK, iL, fA, fB, bf, bg, fC, aN int32
	var bV, fD, iM, fE, bW, fF, iN, fG, bX, bh, fH, fI, fJ, h, j, n int32
	var o, d, e, f, bi, fK, fL, fM, fN, i, k, bj, fO, fP, fQ, fR int32
	var bk, fS, fT, iO, fU, bl, iP, fV, fW int32
	_, _, _, _ = il, iB, iE, iJ
	ak = 0
	fX = m.G0
	b = fX - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fY {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	default:
		fV = b
		fW = ak
	}
aN:
	m.G0 = fV + 96
	return fW
i:
	iP = *(*int32)(unsafe.Add(a, uint32(bl)+92))
	fV = bl
	fW = iP
	goto aN
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn12713(m, l0)
	a = m.M
	bl = b
	goto i
c:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bj == 0 {
		goto k
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fO {
		goto k
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fP
	if fP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
k:
	if i == 0 {
		goto l
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fQ {
		goto l
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fR
	if fR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bk == 0 {
		goto m
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fS {
		goto m
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fT
	if fT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
m:
	iO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if iO == 0 {
		goto j
	}
	fU = m.G1
	Fn12859(m)
	a = m.M
	Fn12702(m, fU+51078, k, fU+903)
	a = m.M
	goto j
a:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bi == 0 {
		goto n
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fK {
		goto n
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fL
	if fL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
n:
	if d == 0 {
		i = e
		k = f
		goto c
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fM {
		i = e
		k = f
		goto c
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fN
	if fN != 0 {
		i = e
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = e
	k = f
	goto c
d:
	d = 0
	e = n
	f = o
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	i = h
	k = j
	goto c
D:
	d = 0
	e = fJ
	f = 249
	goto a
E:
	fJ = 0
	goto D
F:
	fI = 0
	d = fI
	e = fI
	f = 250
	goto a
f:
	fH = 0
	d = fH
	e = fH
	f = bh
	goto a
o:
	d = 0
	e = bX
	f = 267
	goto a
p:
	fc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iv = m.G21
	if fc == iv {
		goto aO
	}
	iw = m.G20
	if fc != iw {
		goto aP
	}
	fd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fd != 2 {
		aJ = fd
		goto G
	}
	fe = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ff {
		fg = fe
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ff + 1
	ix = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fg = ix
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	bN = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(bN)))
	if fh <= 1073741823 {
		bQ = bN
		fo = aI
		fp = fh
		goto H
	}
	aL = bN
	aM = aI
I:
	fq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fq {
		bf = aL
		bg = aM
		goto q
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fr
	if fr != 0 {
		bf = aL
		bg = aM
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bf = aL
	bg = aM
q:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bf
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fC
	aN = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	if aN != 0 {
		goto aR
	}
	d = 0
	e = fC
	f = 271
	goto a
e:
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eX {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eX + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	im = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = im
	in = *(*int32)(unsafe.Add(a, uint32(c)+16))
	io = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ip
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = in
	ir = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ir
	is = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	if w == 0 {
		e4 = K
		goto aT
	}
	eY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eY {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eY + 1
aU:
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[454])))
	aj = m.Env.PyObject_VectorcallMethod(m, iu, b+48, int32(-2147483643), w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	eZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eZ {
		goto J
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e0
	if e0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	e1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e1 {
		goto K
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e2
	if e2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e3
	if aj != 0 {
		goto aV
	}
	e4 = e3
aT:
	d = 0
	e = e4
	f = 267
	goto a
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a6 == 0 {
		goto r
	}
	eA = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eA {
		goto r
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eB
	if eB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
r:
	eC = m.G1
	Fn12702(m, eC+51035, a4, eC+903)
	a = m.M
	Fn12840(m, l1, b+88, b+84, b+80)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eD {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eD + 1
aW:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eE
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	a7 = m.Env.PyObject_VectorcallMethod(m, ij, b+48, int32(-2147483647), eE)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eF {
		goto L
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eG
	if eG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
L:
	if a7 != 0 {
		goto aX
	}
	aG = 255
aY:
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = a5
	if bb == 0 {
		goto s
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eR {
		goto s
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eS
	if eS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
s:
	if I == 0 {
		goto t
	}
	eT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eT {
		goto t
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eU
	if eU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	aH = 0
	if J == aH {
		n = aH
		o = aG
		goto d
	}
	eV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eV {
		n = aH
		o = aG
		goto d
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eW
	if eW != 0 {
		n = aH
		o = aG
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = 0
	e = aH
	f = aG
	goto a
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a3 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ey {
		goto u
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ez
	if ez != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bl = b
	goto i
M:
	if aD == 0 {
		goto v
	}
	es = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < es {
		goto v
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = et
	if et != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
v:
	if aE == 0 {
		goto w
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eu {
		goto w
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ev
	if ev != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	if aF == 0 {
		goto e
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ew {
		goto e
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ex
	if ex != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto e
N:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b6 == 0 {
		goto a0
	}
	ge = m.G5
	if b7 != ge {
		goto O
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gg
	gh = m.G25
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	L = Fn12691(m, gi, b+52, -2147483647, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	aP = 232
	if L == aO {
		i = aO
		k = aP
		goto c
	}
	N = 0
	Fn12692(m, L, N, N, N)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b8 {
		h = N
		j = aP
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	if b9 != 0 {
		h = N
		j = aP
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	h = N
	j = aP
	goto b
aM:
	if l2 != 0 {
		goto a1
	}
	bX = 0
	goto o
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	if l2 != 0 {
		aD = b3
		aE = b2
		aF = b4
		goto M
	}
	a4 = 253
	I = b3
	a5 = b2
	J = b4
	goto g
aK:
	fZ = m.G5
	if l2 == fZ {
		goto a2
	}
	bm = 0
	bY = 223
	if l2 == bm {
		n = bm
		o = bY
		goto d
	}
	f0 = m.G1
	f1 = m.G10
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	m.Env.PyErr_SetString(m, f2, f0+79133)
	a = m.M
	n = bm
	o = bY
	goto d
a2:
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[457])))
	if f4 == 0 {
		goto P
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f5 = m.G5
	if bZ == f5 {
		goto P
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(f6)+87)))
	if f7&16 == 0 {
		al = 0
		f8 = m.G23
		f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
		Fn12692(m, f9, al, al, al)
		a = m.M
		d = al
		e = al
		f = 229
		goto a
	}
P:
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ga = m.G31
	if am == ga {
		goto Q
	}
	gb = m.G30
	if am == gb {
		goto Q
	}
	gc = m.G5
	if am != gc {
		goto a3
	}
Q:
	gd = m.G31
	b6 = base.B2i32(am == gd)
	goto N
a3:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	if b0 <= b1 {
		b6 = b1
		goto N
	}
	d = 0
	e = b0
	f = 230
	goto a
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l2
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b5 {
		g = l2
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b5 + 1
	g = l2
	goto p
O:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gC = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if gB == gC {
		goto a4
	}
	gD = m.G5
	if an == gD {
		goto a5
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gF
	gG = m.G25
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	U = Fn12691(m, gH, b+52, -2147483647, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	aX = 246
	if U == aW {
		i = aW
		k = aX
		goto c
	}
	V = 0
	Fn12692(m, U, V, V, V)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cg {
		h = V
		j = aX
		goto b
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ch
	if ch != 0 {
		h = V
		j = aX
		goto b
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	h = V
	j = aX
	goto b
a0:
	gj = m.G5
	if b7 == gj {
		goto a6
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gl
	gm = m.G25
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	O = Fn12691(m, gn, b+52, -2147483647, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	aR = 236
	if O == aQ {
		i = aQ
		k = aR
		goto c
	}
	P = 0
	Fn12692(m, O, P, P, P)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ca {
		h = P
		j = aR
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cb
	if cb != 0 {
		h = P
		j = aR
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = P
	j = aR
	goto b
a6:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gq = m.G5
	if gp == gq {
		goto a7
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gs
	gt = m.G25
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	Q = Fn12691(m, gu, b+52, -2147483647, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	aT = 238
	if Q == aS {
		i = aS
		k = aT
		goto c
	}
	R = 0
	Fn12692(m, Q, R, R, R)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cc {
		h = R
		j = aT
		goto b
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cd
	if cd != 0 {
		h = R
		j = aT
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	h = R
	j = aT
	goto b
a7:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gw = m.G5
	if gv == gw {
		goto O
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gy
	gz = m.G25
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	S = Fn12691(m, gA, b+52, -2147483647, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	aV = 241
	if S == aU {
		i = aU
		k = aV
		goto c
	}
	T = 0
	Fn12692(m, S, T, T, T)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		h = T
		j = aV
		goto b
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		h = T
		j = aV
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	h = T
	j = aV
	goto b
R:
	hu = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[462])))
	hv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dc == 0 {
		goto a8
	}
	hw = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, D, db)
	a = m.M
	q = hw
a9:
	if q == 0 {
		goto E
	}
	dd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dd {
		goto S
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = de
	if de != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	hy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hz = m.G43
	if hy == hz {
		goto ba
	}
	ax = q
	ab = 0
	dj = b + 52
	dk = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	hA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hA
	dl = 0
	hB = Fn12691(m, ax, dj, dk, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hB
	if ab == dl {
		goto x
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dm {
		goto x
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dn
	if dn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	do = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < do {
		goto T
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dp
	if dp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
T:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dq != 0 {
		goto bc
	}
	i = 0
	k = 249
	goto c
a4:
	gN = m.G5
	if an != gN {
		goto bd
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gP
	gQ = m.G25
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	X = Fn12691(m, gR, b+52, -2147483647, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Fn12674(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	cm = 260
	if X == W {
		n = W
		o = cm
		goto d
	}
	aY = 0
	Fn12692(m, X, aY, aY, aY)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cn {
		goto U
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = co
	if co != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cp
	d = cp
	e = aY
	f = cm
	goto a
a5:
	ci = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[464])))
	bn = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[465])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bn, gJ)
	a = m.M
	if ao == 0 {
		goto be
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cj + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	D = ao
	goto R
be:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto V
	}
	gK = m.G11
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, ck, gL)
	a = m.M
	if gM != 0 {
		goto bg
	}
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cl
	fJ = cl
	goto D
V:
	bo = Fn12705(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	if bo != 0 {
		D = bo
		goto R
	}
	goto E
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
bd:
	gS = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[466])))
	gT = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if cr == 0 {
		goto bh
	}
	gU = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, an, cq)
	a = m.M
	x = gU
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	bp = 0
	bq = 261
	if x == bp {
		n = bp
		o = bq
		goto d
	}
	cs = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[464])))
	br = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[467])))
	gX = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gW, br, gX)
	a = m.M
	if ap == 0 {
		goto bj
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ct {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ct + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	y = ap
bl:
	g1 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[468])))
	g2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if cx == 0 {
		goto bm
	}
	g3 = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, y, cw)
	a = m.M
	z = g3
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	if z != 0 {
		goto bo
	}
	i = 0
	k = 261
	goto c
bh:
	gV = m.Env.PyObject_GetAttr(m, an, cq)
	a = m.M
	x = gV
	goto bi
W:
	d = 0
	e = da
	f = 264
	goto a
X:
	da = 0
	goto W
h:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	d = 0
	e = aw
	f = a1
	goto a
bj:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto Y
	}
	gY = m.G11
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_GivenExceptionMatches(m, cu, gZ)
	a = m.M
	if g0 != 0 {
		goto bp
	}
	aw = 0
	a1 = bq
	goto h
Y:
	bs = Fn12705(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	cv = 0
	if bs == cv {
		d = cv
		e = bp
		f = bq
		goto a
	}
	y = bs
	goto bl
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
bm:
	g4 = m.Env.PyObject_GetAttr(m, y, cw)
	a = m.M
	z = g4
	goto bn
bo:
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cy {
		goto Z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cz
	if cz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	cA = Fn12868(m, x, z)
	a = m.M
	if !(bt <= cA) {
		d = 0
		e = bt
		f = 261
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto aa
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cD {
		goto ab
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cE
	if cE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	if cA != 0 {
		goto ac
	}
	g5 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[469])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g6 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if cG == 0 {
		goto bq
	}
	g7 = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, bu, cF)
	a = m.M
	A = g7
br:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	if A != 0 {
		goto bs
	}
	i = 0
	k = 262
	goto c
ad:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[470])))
	au = m.Env.PyUnicode_Concat(m, hr, at)
	a = m.M
	if au == 0 {
		goto X
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c4 {
		goto ae
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c5
	if c5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ae:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	hs = m.G25
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	Z = Fn12691(m, ht, b+52, -2147483647, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	c6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c6 {
		goto af
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c7
	if c7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
af:
	a0 = 263
	if Z == 0 {
		n = av
		o = a0
		goto d
	}
	aa = 0
	Fn12692(m, Z, aa, aa, aa)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c8 {
		aw = aa
		a1 = a0
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c9
	if c9 != 0 {
		aw = aa
		a1 = a0
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	aw = aa
	a1 = a0
	goto h
bt:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cY {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cY + 1
bu:
	hn = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hn
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	cZ = 0
	as = m.Env.PyObject_VectorcallMethod(m, hp, b+48, int32(-2147483646), cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	c0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c0 {
		goto ag
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c1
	if c1 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	if as != 0 {
		goto bv
	}
	d = 0
	e = cZ
	f = 265
	goto a
ac:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cX
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = m.Env.PyObject_Repr(m, hj)
	a = m.M
	if ar != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	da = cX
	goto W
bq:
	g8 = m.Env.PyObject_GetAttr(m, bu, cF)
	a = m.M
	A = g8
	goto br
bs:
	cH = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[464])))
	bv = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[467])))
	ha = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bv, ha)
	a = m.M
	if aq == 0 {
		goto bx
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cI {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cI + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	B = aq
bz:
	he = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[472])))
	hf = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(hf)+72))
	if cN == 0 {
		goto bA
	}
	hg = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, B, cM)
	a = m.M
	C = hg
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	cO = 262
	if C == 0 {
		bh = cO
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cP {
		goto ah
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cQ
	if cQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	cR = Fn12868(m, A, C)
	a = m.M
	if cR < aZ {
		d = aZ
		e = aZ
		f = cO
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cS {
		goto ai
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cT
	if cT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cU {
		goto aj
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cV
	if cV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cW
	if cR == cW {
		goto bt
	}
	goto ac
bx:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto ak
	}
	hb = m.G11
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, cJ, hc)
	a = m.M
	if hd != 0 {
		goto bC
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cK
	cL = cK
bD:
	d = 0
	e = cL
	f = 262
	goto a
ak:
	bw = Fn12705(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	if bw != 0 {
		B = bw
		goto bz
	}
	cL = 0
	goto bD
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bA:
	hh = m.Env.PyObject_GetAttr(m, B, cM)
	a = m.M
	C = hh
	goto bB
bw:
	hk = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[473])))
	hl = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	hm = m.G17
	if hl == hm {
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
		at = ar
		goto ad
	}
	bx = Fn12835(m, ar, hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	if bx != 0 {
		at = bx
		goto ad
	}
	goto X
bv:
	c2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c2 {
		goto al
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c3
	if c3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto e
a8:
	hx = m.Env.PyObject_GetAttr(m, D, db)
	a = m.M
	q = hx
	goto a9
ba:
	by = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < df {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = df + 1
bE:
	dg = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dg {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dg + 1
bF:
	dh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dh {
		goto am
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = di
	if di != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	ax = by
	ab = bz
	dj = b + 48
	dk = 2
	goto bb
bc:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dr {
		goto an
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ds
	if ds != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
an:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dt
	du = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[464])))
	bB = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[467])))
	hD = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hC, bB, hD)
	a = m.M
	if ay == dt {
		goto bG
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dv {
		r = ay
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dv + 1
	r = ay
ao:
	hH = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[467])))
	hI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if dz == 0 {
		goto bH
	}
	hJ = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, r, dy)
	a = m.M
	p = hJ
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	v = 250
	if p != 0 {
		goto bJ
	}
	d = r
	e = 0
	f = v
	goto a
bG:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bK
	}
	hE = m.G11
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, dw, hF)
	a = m.M
	if hG == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dx = Fn12705(m, bB)
	a = m.M
	if dx == 0 {
		goto F
	}
	r = dx
	goto ao
bH:
	hK = m.Env.PyObject_GetAttr(m, r, dy)
	a = m.M
	p = hK
	goto bI
bJ:
	dA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dA {
		goto ap
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dB
	if dB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	dC = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[464])))
	bC = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[467])))
	hM = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, hL, bC, hM)
	a = m.M
	if az == 0 {
		goto bL
	}
	dD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dD {
		s = az
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dD + 1
	s = az
aq:
	hQ = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[468])))
	hR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(hR)+72))
	if dH == 0 {
		goto bM
	}
	hS = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, s, dG)
	a = m.M
	t = hS
bN:
	if t != 0 {
		goto bO
	}
	d = s
	e = 0
	f = v
	goto a
bL:
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto bP
	}
	hN = m.G11
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, dE, hO)
	a = m.M
	if hP == 0 {
		bh = v
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dF = Fn12705(m, bC)
	a = m.M
	if dF == 0 {
		bh = v
		goto f
	}
	s = dF
	goto aq
bM:
	hT = m.Env.PyObject_GetAttr(m, s, dG)
	a = m.M
	t = hT
	goto bN
bO:
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dI {
		goto ar
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dJ
	if dJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ar:
	dK = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[464])))
	bD = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[467])))
	hV = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hU, bD, hV)
	a = m.M
	if aA == 0 {
		goto bQ
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dL {
		u = aA
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dL + 1
	u = aA
as:
	hZ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[472])))
	h0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dP == 0 {
		goto bR
	}
	h1 = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, u, dO)
	a = m.M
	E = h1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	if E == 0 {
		d = u
		e = t
		f = v
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dQ {
		goto at
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dR
	if dR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	h3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h4 = m.G43
	if h3 == h4 {
		goto bT
	}
	ac = 0
	aB = p
	dW = b + 48 | 4
	dX = -2147483645
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h6
	dY = 0
	bF = Fn12691(m, aB, dW, dX, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bF
	if ac == dY {
		goto y
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dZ {
		goto y
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d0
	if d0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	d1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d1 {
		goto au
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d2
	if d2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
au:
	d3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d3 {
		goto av
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d4
	if d4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
av:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d6 {
		goto aw
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d7
	if d7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aw:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	if bF == bG {
		d = bG
		e = d5
		f = v
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bF
	d8 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < d8 {
		goto ax
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = d9
	if d9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ax:
	h7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bI = h7
bV:
	F = *(*int32)(unsafe.Add(a, uint32(bI)))
	if F == 0 {
		goto bW
	}
	h8 = m.G5
	if F != h8 {
		goto bX
	}
bW:
	ea = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if ea != 0 {
		bI = ea
		goto bV
	}
	bJ = 0
	ad = bJ
	ae = bJ
	af = bJ
bY:
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	ed = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ed {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ed + 1
bZ:
	ia = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ia
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	aC = m.Env.PyObject_VectorcallMethod(m, ic, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	ee = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ee {
		goto ay
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ef
	if ef != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ay:
	if aC != 0 {
		goto b0
	}
	a4 = 252
	I = ad
	a5 = ae
	J = af
	goto g
bQ:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto b1
	}
	hW = m.G11
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, dM, hX)
	a = m.M
	if hY == 0 {
		n = t
		o = v
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	dN = Fn12705(m, bD)
	a = m.M
	if dN == 0 {
		n = t
		o = v
		goto d
	}
	u = dN
	goto as
bR:
	h2 = m.Env.PyObject_GetAttr(m, u, dO)
	a = m.M
	E = h2
	goto bS
bT:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dS {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dS + 1
b2:
	dT = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dT {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dT + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	dU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dU {
		goto az
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dV
	if dV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	ac = bE
	aB = a2
	dW = b + 48
	dX = 4
	goto bU
bX:
	eb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eb {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eb + 1
b4:
	bK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ec {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ec + 1
b5:
	h9 = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	ad = bK
	ae = F
	af = h9
	goto bY
b0:
	eg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eg {
		goto aA
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eh
	if eh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aA:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	ei = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ei {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ei + 1
b6:
	id = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ie
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	ag = m.Env.PyObject_VectorcallMethod(m, ih, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	ej = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ej {
		goto aB
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ek
	if ek != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aB:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = el
	em = 253
	if ag == el {
		a4 = em
		I = ad
		a5 = ae
		J = af
		goto g
	}
	en = Fn12858(m, l0, ag, b+92)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eo {
		goto aC
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ep
	if ep != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if en == 1 {
		goto aZ
	}
	if en != 0 {
		a4 = em
		I = ad
		a5 = ae
		J = af
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eq {
		goto aD
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = er
	if er != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aD = ad
	aE = ae
	aF = af
	goto M
aX:
	eH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eH {
		goto aE
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eI
	if eI != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aE:
	eJ = m.Env.PyThreadState_Get(m)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a9 == 0 {
		goto aF
	}
	ik = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	if ik == ai {
		goto aF
	}
	il = m.Env.PyException_SetTraceback(m, a9, ai)
	a = m.M
aF:
	ba = *(*int32)(unsafe.Add(a, uint32(eJ)+88))
	*(*int32)(unsafe.Add(a, uint32(eJ)+88)) = a9
	if ba == 0 {
		goto z
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eK {
		goto z
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eL
	if eL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
z:
	if a8 == 0 {
		goto A
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eM {
		goto A
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eN
	if eN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
A:
	if ai == 0 {
		goto B
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eO {
		goto B
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eP
	if eP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	aG = 256
	goto aY
aV:
	e5 = Fn12858(m, l0, aj, b+92)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aG:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e8
	if e5 == 1 {
		goto b7
	}
	if e5 != 0 {
		bX = e8
		goto o
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	g = fb
	goto p
b7:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bc == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e9 {
		goto C
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fa
	if fa != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bl = b
	goto i
aP:
	l = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	bd = 267
	if l == 0 {
		bh = bd
		goto f
	}
	fs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fs {
		goto aH
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ft
	if ft != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aH:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bR
	iF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(iF)+112))
	be = m.T0[bS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	if be == bR {
		fu = bR
		goto b8
	}
	bT = m.T0[bS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if bT != 0 {
		goto b9
	}
	fu = 1
b8:
	fv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fv {
		goto aI
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fw
	if fw != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aI:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	iG = Fn12861(m)
	a = m.M
	if iG != 0 {
		n = bU
		o = bd
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fu
	fx = m.G1
	if be != 0 {
		goto ca
	}
	fy = 30796
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fx + fy
	iH = m.G25
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.Env.PyErr_Format(m, iI, fx+60307, b+32)
	a = m.M
	d = 0
	e = bU
	f = bd
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fp + 1
	aL = bQ
	aM = fo
	goto I
cc:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	fm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fm {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fm + 1
cd:
	bP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fn = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741824 <= fn {
		aL = bP
		aM = aK
		goto I
	}
	bQ = bP
	fo = aK
	fp = fn
	goto H
G:
	if aJ < 3 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	iy = m.G1
	iz = m.G25
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, iy+124907, b)
	a = m.M
	bX = 0
	goto o
aO:
	fi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fi == 2 {
		goto cc
	}
	aJ = fi
	goto G
ce:
	bO = 0
	fj = 267
	if aJ < bO {
		n = bO
		o = fj
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	fk = m.G1
	if aJ == 1 {
		goto cf
	}
	fl = 30796
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fk + fl
	iC = m.G25
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, fk+60307, b+16)
	a = m.M
	d = 0
	e = bO
	f = fj
	goto a
cf:
	fl = 125401
	goto cg
b9:
	fz = 0
	iK = m.T0[bS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	iL = Fn12864(m, iK)
	a = m.M
	if iL < fz {
		d = fz
		e = bT
		f = bd
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		goto aJ
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fB
	if fB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	bf = bT
	bg = be
	goto q
ca:
	fy = 125401
	goto cb
aR:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fD = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fD {
		fE = bV
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fD + 1
	iM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fE = iM
ch:
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = fE
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fF {
		fG = bW
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fF + 1
	iN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fG = iN
ci:
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	goto j
}
