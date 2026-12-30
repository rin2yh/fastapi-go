//go:build !arm64 && !amd64

package p10

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p9"
	"unsafe"
)

func Fn232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&14 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn5461(m *base.Module, l0 int32) int32 {
	a := m.M
	var yg, b, yh, jf, yi, yj, yk, jg, jh, fA, gY, ji, jj, jk, jl, jm int32
	var jn, gZ, yl, ym, yn, yo, g0, jo, g1, jp, yp, jq, g2, yq, jr, yr int32
	var js, jt, ju, jv, jw, jx, jy, g3, af, ek, jz, jA, g4, ys, yt, cY int32
	var fB, bN, yu, yv, jB, jC, yw, jD, jE, g5, el, yx, yy, g6, fC, g7 int32
	var g8, fD, fE, g9, ha, fF, hb, yz, yA, jF, jG, fG, yB, fH, jH, jI int32
	var yC, jJ, jK, hc, fI, jL, yD, jM, jN, hd, he, jO, jP, jQ, jR, jS int32
	var hf, yE, yF, yG, jT, yH, yI, jU, em, jV, jW, jX, jY, yJ, yK, jZ int32
	var yL, yM, hg, yN, j0, j1, j2, j3, j4, yO, yP, yQ, yR, hh, yS, yT int32
	var yU, yV, hi, yW, yX, j5, yY, yZ, y0, y1, y2, y3, y4, y5, y6, y7 int32
	var y8, y9, za, zb, zc, zd, ze, zf, zg, zh, bO, zi, zj, zk, fJ, cZ int32
	var j6, j7, zl, zm, zn, j8, j9, en, zo, zp, c0, ka, zq, zr, zs, kb int32
	var kc, kd, zt, hj, zu, bP, ke, zv, kf, c1, kg, zw, zx, zy, kh, ki int32
	var kj, kk, hk, zz, hl, zA, ag, hm, kl, km, c2, kn, c3, ko, zB, zC int32
	var zD, kp, kq, c4, kr, zE, zF, zG, ks, kt, c5, ku, zH, zI, zJ, kv int32
	var kw, kx, ky, kz, zK, hn, zL, bQ, kA, zM, kB, c6, kC, zN, zO, zP int32
	var kD, kE, kF, kG, kH, zQ, ho, zR, bR, kI, zS, kJ, c7, kK, zT, zU int32
	var zV, kL, kM, kN, kO, kP, hp, zW, a6, kQ, kR, fK, kS, c8, kT, zX int32
	var zY, zZ, kU, kV, c9, kW, z0, z1, z2, kX, kY, kZ, k0, k1, z3, hq int32
	var z4, bS, k2, z5, k3, da, k4, z6, z7, z8, k5, k6, k7, k8, fL, z9 int32
	var Aa, hr, Ab, T, fM, k9, la, lb, bv, lc, db, ld, Ac, Ad, Ae, le int32
	var lf, dc, lg, Af, Ag, Ah, lh, li, dd, lj, Ai, Aj, Ak, lk, ll, de int32
	var lm, Al, Am, An, ln, lo, lp, lq, hs, Ao, Ap, Aq, bT, lr, Ar, ls int32
	var df, lt, As, At, Au, lu, lv, lw, lx, fN, Av, Aw, Ax, ah, ht, ly int32
	var lz, dg, lA, dh, lB, Ay, Az, AA, lC, lD, di, lE, AB, AC, AD, lF int32
	var lG, dj, lH, AE, AF, AG, lI, lJ, lK, lL, eo, AH, AI, AJ, AK, AL int32
	var ai, hu, lM, lN, dk, lO, dl, lP, AM, AN, AO, lQ, lR, dm, lS, AP int32
	var AQ, AR, lT, lU, dn, lV, AS, AT, AU, lW, lX, lY, lZ, AV, AW, a7 int32
	var AX, AY, AZ, A0, l1, l2, l3, l4, l5, hv, A1, A2, l6, A3, bU, l7 int32
	var A4, l8, do, l9, A5, A6, A7, ma, mb, mc, md, A8, A9, dp, Ba, bV int32
	var me, mf, Bb, Bc, dq, hw, dr, hx, mg, mh, mi, mj, hy, mk, Bd, Be int32
	var Bf, ml, mm, Bg, ds, Bh, dt, mn, mo, hz, mp, Bi, Bj, Bk, mq, mr int32
	var Bl, Bm, du, Bn, dv, ms, mt, hA, mu, Bo, Bp, Bq, mv, mw, Br, Bs int32
	var dw, Bt, dx, mx, my, Bu, dy, mz, mA, hB, mB, Bv, Bw, Bx, mC, mD int32
	var By, dz, Bz, dA, mE, mF, mG, mH, BA, BB, BC, mI, mJ, mK, BD, BE int32
	var ep, BF, BG, dB, mL, mM, mN, mO, BH, BI, BJ, mP, mQ, p, mR, bw int32
	var mS, BK, BL, BM, mT, mU, BN, BO, BP, mV, mW, BQ, BR, BS, mX, mY int32
	var BT, BU, BV, mZ, m0, BW, BX, BY, m1, m2, BZ, B0, B1, fO, eq, B2 int32
	var B3, B4, B5, aj, B6, fP, B7, B8, m3, m4, B9, Ca, bx, m5, hC, Cb int32
	var m6, Cc, m7, Cd, Ce, hD, m8, m9, Cf, Cg, er, hE, na, Ch, Ci, Cj int32
	var nb, nc, nd, Ck, Cl, dC, y, ne, nf, ng, nh, fQ, f, by, ni, nj int32
	var nk, g, fR, hF, nl, Cm, Cn, c, hG, Co, Cp, nm, nn, t, no, bW int32
	var np, Cq, Cr, Cs, nq, nr, Ct, Cu, Cv, ns, nt, Cw, Cx, Cy, nu, nv int32
	var Cz, CA, CB, nw, nx, CC, CD, CE, ny, nz, CF, CG, CH, CI, CJ, CK int32
	var nA, CL, CM, nB, nC, nD, nE, CN, CO, es, bX, nF, nG, CP, CQ, CR int32
	var nH, CS, CT, nI, nJ, nK, nL, nM, CU, CV, et, bY, nN, nO, CW, CX int32
	var CY, nP, CZ, C0, nQ, nR, nS, nT, nU, C1, C2, eu, bZ, nV, nW, C3 int32
	var C4, C5, nX, C6, C7, nY, nZ, n0, n1, n2, C8, C9, ev, b0, n3, n4 int32
	var Da, Db, Dc, n5, Dd, De, n6, n7, n8, n9, oa, Df, Dg, ew, b1, ob int32
	var oc, Dh, Di, Dj, od, Dk, Dl, oe, of, og, oh, oi, Dm, Dn, ex, b2 int32
	var oj, ok, Do, Dp, Dq, ol, Dr, Ds, om, on, oo, op, Dt, Du, b3, Dv int32
	var oq, or, Dw, Dx, Dy, os, ot, ou, ov, ow, ox, oy, oz, Dz, DA, dD int32
	var z, oA, oB, oC, hH, l, oD, oE, oF, q, oG, oH, oI, DB, oJ, j int32
	var oK, DC, DD, oL, oM, fS, bz, oN, oO, DE, DF, DG, fT, ey, DH, DI int32
	var DJ, DK, b4, DL, ez, oP, DM, DN, b5, oQ, oR, DO, DP, DQ, oS, DR int32
	var DS, oT, oU, oV, hI, oW, DT, DU, b6, bA, oX, oY, oZ, DV, DW, DX int32
	var fU, eA, DY, DZ, D0, D1, b7, D2, eB, eC, o0, o1, o2, o3, o4, D3 int32
	var D4, b8, o5, o6, D5, D6, D7, o7, D8, D9, o8, o9, pa, pb, Ea, Eb int32
	var b9, Ec, pc, Ed, Ee, Ef, pd, pe, pf, pg, ph, pi, pj, pk, Eg, Eh int32
	var ca, pl, pm, Ei, Ej, dE, A, dF, pn, po, pp, pq, pr, fV, u, dG int32
	var ps, pt, pu, U, cb, hJ, pv, Ek, El, w, Em, En, pw, px, aL, py int32
	var hK, pz, Eo, Ep, Eq, pA, pB, Er, Es, Et, eD, Eu, pC, Ev, Ew, Ex int32
	var bB, Ey, eE, cc, pD, pE, Ez, EA, EB, pF, EC, ED, pG, pH, pI, pJ int32
	var EE, EF, cd, EG, pK, pL, EH, EI, EJ, pM, pN, pO, pP, pQ, pR, pS int32
	var pT, EK, EL, dH, pU, B, pV, pW, pX, k, dI, pY, pZ, p0, o, p1 int32
	var p2, EM, p3, h, p4, EN, EO, p5, p6, dJ, aM, p7, p8, EP, EQ, ER int32
	var p9, qa, ES, ET, EU, hL, eF, EV, EW, EX, EY, bC, EZ, eG, ce, fW int32
	var qb, qc, E0, E1, E2, qd, E3, E4, qe, qf, qg, hM, eH, E5, E6, cf int32
	var a8, hN, qh, qi, E7, E8, E9, qj, qk, Fa, Fb, Fc, ql, qm, Fd, Fe int32
	var Ff, hO, eI, Fg, Fh, Fi, Fj, cg, Fk, eJ, ch, qn, qo, qp, qq, Fl int32
	var Fm, Fn, qr, Fo, Fp, qs, qt, qu, qv, eK, Fq, Fr, ci, a9, qw, qx int32
	var Fs, Ft, Fu, qy, qz, Fv, Fw, Fx, qA, qB, Fy, Fz, FA, hP, eL, FB int32
	var FC, FD, FE, cj, FF, eM, ck, qC, qD, qE, qF, FG, FH, FI, qG, FJ int32
	var FK, qH, qI, qJ, qK, FL, FM, cl, FN, qL, FO, FP, FQ, qM, qN, qO int32
	var qP, qQ, qR, qS, qT, FR, FS, cm, qU, hQ, FT, FU, dK, cn, qV, qW int32
	var qX, qY, hR, qZ, FV, FW, dL, C, fX, q0, q1, q2, q3, q4, n, q5 int32
	var q6, q7, q8, r, fY, hS, q9, FX, FY, i, ra, FZ, F0, rb, rc, dM int32
	var aN, rd, re, F1, F2, F3, rf, rg, F4, F5, F6, hT, eN, F7, F8, F9 int32
	var Ga, bD, Gb, eO, co, rh, ri, Gc, Gd, Ge, rj, Gf, Gg, rk, rl, rm int32
	var hU, eP, Gh, Gi, cp, bE, hV, rn, ro, Gj, Gk, Gl, hW, eQ, Gm, Gn int32
	var Go, Gp, cq, Gq, eR, cr, rp, rq, rr, rs, Gr, Gs, Gt, rt, Gu, Gv int32
	var ru, rv, rw, dN, ak, rx, ry, Gw, Gx, Gy, rz, rA, Gz, GA, GB, rB int32
	var rC, GC, GD, GE, hX, eS, GF, GG, GH, GI, ba, GJ, GK, hY, rD, eT int32
	var GL, GM, GN, rE, GO, GP, rF, rG, rH, rI, rJ, GQ, GR, cs, GS, rK int32
	var rL, GT, GU, GV, rM, rN, rO, rP, rQ, rR, rS, rT, rU, GW, GX, ct int32
	var rV, rW, GY, GZ, dO, fZ, cu, f0, rX, rY, rZ, r0, G4, Ha, dP, D int32
	var hZ, r1, r2, r3, r4, r5, f1, x, bF, r6, r7, r8, X, f2, h0, r9 int32
	var Hb, Hc, s, sa, Hd, He, sb, sc, sd, aO, se, h1, sf, Hf, Hg, Hh int32
	var sg, sh, Hi, Hj, Hk, eU, Hl, si, Hm, Hn, Ho, bG, Hp, eV, cv, sj int32
	var sk, Hq, Hr, Hs, sl, Ht, Hu, sm, sn, so, sp, Y, sq, eW, sr, Hv int32
	var Hw, Hx, ss, st, Hy, Hz, HA, su, sv, HB, HC, HD, sw, sx, HE, HF int32
	var HG, eX, HH, sy, HI, HJ, HK, br, HL, eY, HM, HN, HO, sz, HP, HQ int32
	var sA, sB, sC, sD, HR, HS, cw, HT, sE, sF, HU, HV, HW, sG, sH, sI int32
	var sJ, sK, sL, sM, sN, HX, HY, dQ, HZ, cx, sO, sP, sQ, sR, H0, H1 int32
	var dR, E, dS, sS, sT, sU, sV, sW, F, sX, sY, sZ, aa, s0, h2, s1 int32
	var H2, H3, V, s2, s3, H4, H5, s4, s5, s6, bs, s7, H6, H7, H8, s8 int32
	var H9, Ia, Ib, eZ, Ic, s9, Id, Ie, If, bH, Ig, e0, cy, ta, tb, Ih int32
	var Ii, Ij, tc, Ik, Il, td, te, tf, tg, th, Im, In, cz, Io, ti, Ip int32
	var Iq, Ir, h3, tj, tk, tl, tm, tn, to, tp, tq, Is, It, cA, tr, ts int32
	var Iu, Iv, dT, cB, dU, tt, tu, tv, tw, tx, Iw, Ix, dV, ty, G, tz int32
	var tA, tB, tC, tD, H, dW, tE, tF, h4, ab, tG, h5, tH, Iy, Iz, v int32
	var IA, IB, tI, tJ, f3, aP, tK, IC, ID, IE, tL, IF, IG, IH, e1, II int32
	var tM, IJ, IK, IL, bI, IM, e2, cC, tN, tO, IN, IO, IP, tP, IQ, IR int32
	var tQ, tR, tS, tT, e3, al, tU, IS, IT, IU, tV, IV, IW, IX, tW, IY int32
	var IZ, I0, e4, I1, tX, I2, I3, I4, bt, I5, e5, I6, I7, I8, tY, I9 int32
	var Ja, tZ, t0, t1, t2, t3, t4, t5, Jb, Jc, cD, dX, Jd, t6, t7, Je int32
	var Jf, Jg, t8, t9, ua, ub, uc, ud, ue, uf, Jh, Ji, dY, Jj, cE, h6 int32
	var ug, uh, Jk, Jl, dZ, ui, I, uj, uk, ul, um, un, W, h7, uo, up int32
	var am, uq, ur, us, ut, uu, h8, uv, Jm, Jn, Z, uw, ux, Jo, Jp, uy int32
	var uz, f4, bu, uA, uB, Jq, Jr, Js, uC, uD, Jt, Ju, Jv, h9, e6, Jw int32
	var Jx, Jy, Jz, bJ, JA, e7, cF, ia, uE, uF, JB, JC, JD, uG, JE, JF int32
	var uH, uI, uJ, uK, uL, uM, JG, JH, cG, JI, uN, uO, JJ, JK, JL, uP int32
	var uQ, uR, uS, uT, uU, uV, uW, uX, d0, uY, uZ, JM, JN, JO, u0, u1 int32
	var ib, ic, u2, id, u3, u4, u5, u6, u7, u8, u9, cH, cI, va, vb, ie int32
	var J, K, L, N, aQ, aR, aS, aT, aU, aV, vc, vd, ve, vf, d1, d2 int32
	var d3, ig, ih, ii, vg, vh, vi, vj, vk, vl, vm, f5, bK, bL, bM, e8 int32
	var vn, vo, vp, vq, vr, vs, vt, vu, ij, f6, vv, vw, vx, vy, vz, vA int32
	var vB, vC, ik, il, im, in, io, ip, vD, f7, vE, vF, vG, vH, vI, vJ int32
	var f8, f9, ga, vK, vL, vM, vN, vO, vP, vQ, vR, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, vS, iq, ir, is, vT, it, iu, iv, iw, gk, gl, gm int32
	var gn, gp, gq, ix, vU, gr, gs, gt, gu, gv, iy, vV, iz, d4, d5, d6 int32
	var d7, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6, iA, iB, iC, iD int32
	var iE, iF, iG, gw, gx, gy, gz, gA, gB, gC, gD, d8, d9, ea, eb, ec int32
	var ed, ee, ef, eg, v7, gE, gF, v8, v9, wa, iH, wb, wc, wd, we, wf int32
	var wg, wh, aF, aG, aH, aI, aJ, aK, aW, aX, aY, aZ, a0, a1, iI, O int32
	var P, Q, R, S, iJ, gG, gH, gI, gJ, gK, gL, gM, gN, wi, an, ao int32
	var ap, aq, ar, wj, wk, wl, wm, wn, wo, wp, wq, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, wr, ws, wt, wu, wv, ww, wx, wy, wz, wA, wB, wC, wD int32
	var wE, wF, wG, wH, wI, wJ, wK, wL, iK, wM, wN, eh, ei, ej, wO, wP int32
	var wQ, wR, wS, wT, gO, ac, ad, bb, bc, bd, be, wU, wV, wW, wX, wY int32
	var wZ, w0, w1, w2, w3, w4, w5, w6, w7, w8, w9, xa, xb, xc, xd, xe int32
	var xf, iL, a2, a3, a4, a5, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV int32
	var iW, iX, iY, iZ, i0, i1, xg, xh, xi, xj, xk, xl, xm, xn, xo, xp int32
	var as, at, au, xq, bf, bg, bh, xr, xs, xt, xu, xv, xw, xx, xy, xz int32
	var xA, xB, xC, xD, xE, xF, xG, xH, xI, xJ, xK, i2, i3, i4, i5, i6 int32
	var i7, i8, i9, ja, xL, av, ae, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var xM, xN, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, xO, xP, fj, fk int32
	var fl, fm, fn, fo, fp, fq, fr, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var xQ, xR, fs, ft, fu, fv, fw, fx, fy, fz, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, xS, xT, cR, cS, cT, cU, cV, cW, cX, xU, xV, xW, xX, xY int32
	var xZ, x0, x1, x2, x3, x4, x5, x6, JP, JQ, JR, jb, jc, x7, x8, x9 int32
	var ya, d, e, JS, yb, JT, JU, jd, yc, gX, JV, yd, ye, JW, JX, JY int32
	var JZ, J0, J1, yf, je int32
	var J2, J3, J4, J5, J6, J7 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yp, B6, Dv, DL, D2, Ec, Ey, EG, EZ, Fk, FF, FN, Gb, Gq, GJ, GS
	_, _, _, _, _, _, _, _, _, _ = Hp, HL, HT, Ig, Io, IM, I5, Jd, JA, JI
	yg = m.G0
	b = yg - 256
	m.G0 = b
	yh = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[0])))
	if jf == 0 {
		goto dM
	}
	if jf != l0 {
		goto dN
	}
	je = 0
ao:
	m.G0 = b + 256
	return je
dM:
	jg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jg {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jg + 1
dO:
	jh = m.G1
	*(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[0]))) = l0
	fA = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[1]))) = fA
	gY = 0
	if fA != 0 {
		goto dP
	}
	d = gY
	e = 1
a:
	JS = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[0])))
	if yb == 0 {
		goto dQ
	}
	JT = m.G1
	JU = *(*int32)(unsafe.Add(a, uint32(JT)+uint32(_consts[1])))
	if d^1|base.B2i32(JU == 0) != 0 {
		gX = yb
		goto dR
	}
	jd = m.G1
	Fn5495(m, jd+22663, e, jd+1007)
	a = m.M
	yc = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[0])))
	if yc == 0 {
		goto o
	}
	gX = yc
dR:
	JV = m.G1
	*(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[0]))) = 0
	yd = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < yd {
		goto o
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = ye
	if ye != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
o:
	J0 = m.G1
	J1 = *(*int32)(unsafe.Add(a, uint32(J0)+uint32(_consts[0])))
	if J1 != 0 {
		goto dS
	}
	yf = -1
dT:
	je = yf
	goto ao
dN:
	yi = m.G1
	yj = m.G6
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	m.Env.PyErr_SetString(m, yk, yi+117492)
	a = m.M
	je = -1
	goto ao
dP:
	ji = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < ji {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = ji + 1
dU:
	jj = m.G1
	jk = m.Env.PyImport_AddModuleRef(m, jj+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[2]))) = jk
	if jk == 0 {
		d = gY
		e = 1
		goto a
	}
	jl = m.G1
	jm = m.Env.PyImport_AddModuleRef(m, jl+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[3]))) = jm
	if jm == 0 {
		d = gY
		e = 1
		goto a
	}
	jn = 0
	gZ = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[0])))
	ym = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[2])))
	yn = m.Env.PyObject_SetAttrString(m, yl, gZ+104043, ym)
	a = m.M
	if !(jn <= yn) {
		d = jn
		e = 1
		goto a
	}
	yo = m.G7
	g0 = *(*int32)(unsafe.Add(a, uint32(yo)))
	if g0&-65536 == 51314688 {
		goto dV
	}
	jo = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(g0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(g0)>>(uint(jo)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	g1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g1 + 22668
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g1 + 60639
	jp = b + 48
	yp = m.Env.PyOS_snprintf(m, jp, int32(200), g1+90976, b+jo)
	a = m.M
	jq = 1
	g2 = 0
	yq = m.Env.PyErr_WarnEx(m, g2, jp, jq)
	a = m.M
	if yq < g2 {
		d = g2
		e = jq
		goto a
	}
dV:
	jr = 0
	yr = m.G1
	js = m.Env.PyTuple_New(m, jr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[4]))) = js
	if js == 0 {
		d = jr
		e = 1
		goto a
	}
	jt = 0
	ju = m.G1
	jv = m.Env.PyBytes_FromStringAndSize(m, ju+122975, jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[5]))) = jv
	if jv == 0 {
		d = jt
		e = 1
		goto a
	}
	jw = 0
	jx = m.G1
	jy = m.Env.PyUnicode_FromStringAndSize(m, jx+122975, jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[6]))) = jy
	if jy == 0 {
		d = jw
		e = 1
		goto a
	}
	g3 = 0
	af = m.Env.PyBytes_FromStringAndSize(m, g3, int32(4818))
	a = m.M
	if af == g3 {
		d = g3
		e = 1
		goto a
	}
	ek = af + 16
	jz = 0
	jA = jz
	g4 = jz
dW:
	ys = m.G1
	yt = int32(*(*uint8)(unsafe.Add(a, uint32(ys+358624+g4))))
	cY = jA
	fB = yt | 65280
	bN = g4 + 1
dX:
	if fB&1 == 0 {
		goto dY
	}
	yu = m.G1
	yv = int32(*(*uint8)(unsafe.Add(a, uint32(yu+358624+bN))))
	*(*uint8)(unsafe.Add(a, uint32(ek+cY))) = uint8(yv)
	jB = 1
	fD = cY + jB
	fE = bN + jB
dZ:
	if 4818 <= uint32(fD) {
		goto d0
	}
	if fB&512 == 0 {
		jA = fD
		g4 = fE
		goto dW
	}
	cY = fD
	fB = int32(uint32(fB) >> 1)
	bN = fE
	goto dX
d0:
	if fE != 2533 {
		goto d1
	}
	g9 = 0
	ha = g9
	fF = g9
	hb = g9
d2:
	yz = m.G1
	yA = int32(*(*uint16)(unsafe.Add(a, uint32(yz+357712+fF))))
	jF = yA & 1023
	jG = 0
	fG = m.Env.PyUnicode_DecodeUTF8(m, ek+ha, jF, jG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fG
	if fG == jG {
		fH = fG
		goto ap
	}
	if uint32(hb) < 37 {
		fH = fG
		goto ap
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	yB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fH = yB
ap:
	if fH != 0 {
		goto d3
	}
	jH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jH {
		goto F
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jI
	if jI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
F:
	d = 0
	e = 1
	goto a
dY:
	jC = bN + 2
	yw = m.G1
	jD = yw + 358624 + bN
	jE = int32(*(*int8)(unsafe.Add(a, uint32(jD))))
	g5 = jE & 255
	el = int32(*(*uint8)(unsafe.Add(a, uint32(jD+1))))
	if jE <= -1 {
		goto d4
	}
	g6 = jC
	fC = el
	g7 = g5
aq:
	g8 = fC + 3
	if g8 == 0 {
		goto d5
	}
	base.MemoryCopy(m, ek+cY, ek+(cY-(g7+fC))+-3, g8)
d5:
	fD = g8 + cY
	fE = g6
	goto dZ
d4:
	if !(base.I32_extend8_s(el) < 0) {
		g6 = jC
		fC = el & 31
		g7 = el<<2&384 + g5
		goto aq
	}
	yx = m.G1
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(yx+358624+bN+2))))
	g6 = bN + 3
	fC = yy
	g7 = el<<7&16256 + g5
	goto aq
ar:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	d = x9
	e = ya
	goto a
d1:
	JP = m.G1
	JQ = m.G6
	JR = *(*int32)(unsafe.Add(a, uint32(JQ)))
	m.Env.PyErr_SetString(m, JR, JP+89267)
	a = m.M
	jb = 0
	jc = 1
	x7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < x7 {
		d = jb
		e = jc
		goto a
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = x8
	if x8 != 0 {
		d = jb
		e = jc
		goto a
	}
	x9 = jb
	ya = jc
	goto ar
d6:
	hc = jJ
	fI = -68
d7:
	jL = m.G1
	yD = int32(*(*uint16)(unsafe.Add(a, uint32(jL+358544+fI+68))))
	jM = yD & 511
	jN = m.Env.PyBytes_FromStringAndSize(m, ek+hc, jM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jL+928276+fI+1204))) = jN
	if jN != 0 {
		goto d8
	}
	hd = 0
	he = 1
	jO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jO {
		d = hd
		e = he
		goto a
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jP
	if jP == 0 {
		x9 = hd
		ya = he
		goto ar
	}
	d = hd
	e = he
	goto a
d3:
	yC = m.G1
	*(*int32)(unsafe.Add(a, uint32(yC+928276+fF+312))) = fH
	jJ = ha + jF
	jK = hb + 1
	if jK != 206 {
		ha = jJ
		fF = fF + 4
		hb = jK
		goto d2
	}
	goto d6
d9:
	jR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jR {
		goto as
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jS
	if jS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
as:
	hf = 312
ea:
	yE = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(yE+928276+hf)))
	yG = m.Env.PyObject_Hash(m, yF)
	a = m.M
	if yG == -1 {
		goto F
	}
	jT = hf + 4
	if jT != 1204 {
		hf = jT
		goto ea
	}
	yH = m.Env.PyErr_Occurred(m)
	a = m.M
	if yH != 0 {
		goto b
	}
	yI = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = yI
	jU = 1
	em = m.Env.PyTuple_Pack(m, jU, b)
	a = m.M
	if em == 0 {
		goto eb
	}
	jV = m.G1
	jW = Fn5462(m, 0, jV+735168, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[7]))) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < jX {
		jZ = jW
		goto ec
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = jY
	if jY != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
ed:
	yJ = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[7])))
	jZ = yK
ec:
	if jZ != 0 {
		goto at
	}
eb:
	yL = m.Env.PyErr_Occurred(m)
	a = m.M
	if yL == 0 {
		goto at
	}
	d = 1
	e = jU
	goto a
d8:
	jQ = fI + 4
	if jQ != 0 {
		hc = hc + jM
		fI = jQ
		goto d7
	}
	goto d9
b:
	x6 = 1
	d = x6
	e = x6
	goto a
at:
	yM = m.Env.PyErr_Occurred(m)
	a = m.M
	if yM != 0 {
		goto b
	}
	hg = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[7])))
	j0 = 0
	j1 = Fn5462(m, yN, hg+735256, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[8]))) = j1
	if j1 == j0 {
		goto ee
	}
	j2 = m.G1
	j3 = 0
	j4 = Fn5462(m, j3, j2+735276, j3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[9]))) = j4
	if j4 != 0 {
		goto ef
	}
ee:
	yO = m.Env.PyErr_Occurred(m)
	a = m.M
	if yO != 0 {
		goto b
	}
ef:
	yP = m.Env.PyErr_Occurred(m)
	a = m.M
	if yP != 0 {
		goto b
	}
	yQ = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[10])))
	if yR == 0 {
		goto eg
	}
	hh = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[0])))
	yT = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[11])))
	yU = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[12])))
	yV = m.Env.PyObject_SetAttr(m, yS, yT, yU)
	a = m.M
	if yV < 0 {
		goto b
	}
eg:
	hi = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if hi == 0 {
		goto b
	}
	yW = m.G1
	yX = m.Env.PyDict_GetItemString(m, hi, yW+22668)
	a = m.M
	if yX != 0 {
		goto eh
	}
	j5 = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[0])))
	yZ = m.Env.PyDict_SetItemString(m, hi, j5+22668, yY)
	a = m.M
	if yZ < 0 {
		goto b
	}
eh:
	y0 = Fn5463(m)
	a = m.M
	if y0 < 0 {
		goto b
	}
	y1 = Fn5464(m)
	a = m.M
	if y1 < 0 {
		goto b
	}
	y2 = Fn5465(m)
	a = m.M
	if y2 < 0 {
		goto b
	}
	y3 = Fn5466(m)
	a = m.M
	if y3 < 0 {
		goto b
	}
	y4 = Fn5467(m)
	a = m.M
	if y4 < 0 {
		goto b
	}
	y5 = Fn5468(m)
	a = m.M
	if y5 < 0 {
		goto b
	}
	y6 = Fn5469(m)
	a = m.M
	if y6 < 0 {
		goto b
	}
	y7 = Fn5470(m)
	a = m.M
	if y7 < 0 {
		goto b
	}
	y8 = Fn5471(m)
	a = m.M
	if y8 < 0 {
		goto b
	}
	y9 = Fn5472(m)
	a = m.M
	if y9 < 0 {
		goto b
	}
	za = Fn5473(m)
	a = m.M
	if za < 0 {
		goto b
	}
	zb = Fn5474(m)
	a = m.M
	if zb < 0 {
		goto b
	}
	zc = Fn5475(m)
	a = m.M
	if zc < 0 {
		goto b
	}
	zd = Fn5476(m)
	a = m.M
	if zd < 0 {
		goto b
	}
	ze = Fn5477(m)
	a = m.M
	if ze < 0 {
		goto b
	}
	zf = Fn5478(m)
	a = m.M
	if zf < 0 {
		goto b
	}
	zg = Fn5479(m)
	a = m.M
	if zg < 0 {
		goto b
	}
	zh = Fn5480(m)
	a = m.M
	if zh < 0 {
		goto b
	}
	bO = 1
	zi = Fn5481(m)
	a = m.M
	if !(0 <= zi) {
		d = bO
		e = 1
		goto a
	}
	zj = m.G1
	zk = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[13])))
	fJ = 0
	cZ = Fn5482(m, zk, fJ, fJ, fJ, fJ)
	a = m.M
	if cZ == 0 {
		d = bO
		e = 3
		goto a
	}
	j6 = 0
	j7 = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[1])))
	zm = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[13])))
	zn = m.Env.PyDict_SetItem(m, zl, zm, cZ)
	a = m.M
	if j6 <= zn {
		goto ei
	}
	bf = 3
	bg = cZ
	bh = j6
n:
	xr = 0
	xs = bf
	xt = bg
	xu = xr
	xv = bh
	xw = xr
ej:
	xx = xs
	xy = xt
	xz = xu
	xA = xv
	xB = xw
	xC = 0
ek:
	xD = xx
	xE = xy
	xF = xz
	xG = xA
	xH = xB
	xI = xC
	xJ = 0
el:
	xK = 0
	i2 = xD
	i3 = xE
	i4 = xF
	i5 = xG
	i6 = xH
	i7 = xK
	i8 = xK
	i9 = xI
	ja = xJ
au:
	xL = 0
	av = i2
	ae = i3
	aw = i4
	ax = xL
	ay = xL
	az = i5
	aA = i6
	aB = i7
	aC = i8
	aD = i9
	aE = ja
i:
	xM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < xM {
		goto av
	}
	xN = xM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = xN
	if xN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
av:
	if ax == 0 {
		fj = av
		fk = aw
		fl = ay
		fm = az
		fn = aA
		fo = aB
		fp = aC
		fq = aD
		fr = aE
		goto G
	}
	e9 = av
	fa = aw
	fb = ax
	fc = ay
	fd = az
	fe = aA
	ff = aB
	fg = aC
	fh = aD
	fi = aE
aw:
	xO = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < xO {
		fj = e9
		fk = fa
		fl = fc
		fm = fd
		fn = fe
		fo = ff
		fp = fg
		fq = fh
		fr = fi
		goto G
	}
	xP = xO + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = xP
	if xP != 0 {
		fj = e9
		fk = fa
		fl = fc
		fm = fd
		fn = fe
		fo = ff
		fp = fg
		fq = fh
		fr = fi
		goto G
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
	fj = e9
	fk = fa
	fl = fc
	fm = fd
	fn = fe
	fo = ff
	fp = fg
	fq = fh
	fr = fi
G:
	if fl == 0 {
		fs = fj
		ft = fk
		fu = fm
		fv = fn
		fw = fo
		fx = fp
		fy = fq
		fz = fr
		goto H
	}
	bi = fj
	bj = fk
	bk = fl
	bl = fm
	bm = fn
	bn = fo
	bo = fp
	bp = fq
	bq = fr
q:
	xQ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < xQ {
		fs = bi
		ft = bj
		fu = bl
		fv = bm
		fw = bn
		fx = bo
		fy = bp
		fz = bq
		goto H
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = xR
	if xR != 0 {
		fs = bi
		ft = bj
		fu = bl
		fv = bm
		fw = bn
		fx = bo
		fy = bp
		fz = bq
		goto H
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	fs = bi
	ft = bj
	fu = bl
	fv = bm
	fw = bn
	fx = bo
	fy = bp
	fz = bq
H:
	if fw == 0 {
		cR = fs
		cS = ft
		cT = fu
		cU = fv
		cV = fx
		cW = fy
		cX = fz
		goto I
	}
	gP = fs
	gQ = ft
	gR = fu
	gS = fv
	gT = fw
	gU = fx
	gV = fy
	gW = fz
em:
	xS = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < xS {
		cR = gP
		cS = gQ
		cT = gR
		cU = gS
		cV = gU
		cW = gV
		cX = gW
		goto I
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = xT
	if xT != 0 {
		cR = gP
		cS = gQ
		cT = gR
		cU = gS
		cV = gU
		cW = gV
		cX = gW
		goto I
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
	cR = gP
	cS = gQ
	cT = gR
	cU = gS
	cV = gU
	cW = gV
	cX = gW
I:
	if cV == 0 {
		goto J
	}
	xU = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < xU {
		goto J
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = xV
	if xV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
J:
	if cX == 0 {
		goto K
	}
	xW = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < xW {
		goto K
	}
	xX = xW + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = xX
	if xX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
K:
	if cW == 0 {
		goto L
	}
	xY = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < xY {
		goto L
	}
	xZ = xY + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = xZ
	if xZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
L:
	if cU == 0 {
		goto M
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < x0 {
		goto M
	}
	x1 = x0 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = x1
	if x1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
M:
	if cS == 0 {
		goto N
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < x2 {
		goto N
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = x3
	if x3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
N:
	if cT == 0 {
		d = bO
		e = cR
		goto a
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < x4 {
		d = bO
		e = cR
		goto a
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = x5
	if x5 != 0 {
		d = bO
		e = cR
		goto a
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	d = bO
	e = cR
	goto a
ei:
	j8 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < j8 {
		goto ax
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = j9
	if j9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
ax:
	en = 0
	zo = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[14])))
	c0 = Fn5482(m, zp, en, en, en, en)
	a = m.M
	if c0 == 0 {
		d = bO
		e = 4
		goto a
	}
	ka = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[1])))
	zr = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[14])))
	zs = m.Env.PyDict_SetItem(m, zq, zr, c0)
	a = m.M
	if !(0 <= zs) {
		bf = 4
		bg = c0
		bh = en
		goto n
	}
	kb = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < kb {
		goto ay
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = kc
	if kc != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
ay:
	kd = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zt
	hj = 0
	zu = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[16])))
	bP = Fn5482(m, zu, b+48, 1, hj, hj)
	a = m.M
	if bP == 0 {
		d = 1
		e = 5
		goto a
	}
	ke = 5
	zv = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[15])))
	c1 = Fn5483(m, bP, kf)
	a = m.M
	if c1 == 0 {
		as = ke
		at = bP
		au = hj
		goto f
	}
	kg = 0
	zw = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[1])))
	zy = m.Env.PyDict_SetItem(m, zx, kf, c1)
	a = m.M
	if zy < kg {
		a2 = ke
		a3 = bP
		a4 = c1
		a5 = kg
		goto j
	}
	kh = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < kh {
		goto az
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = ki
	if ki != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
az:
	kj = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kj {
		goto aA
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = kk
	if kk != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aA:
	hk = m.G1
	J2 = *(*int64)(unsafe.Add(a, uint32(hk)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J2
	zz = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zz
	hl = 0
	zA = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[19])))
	ag = Fn5482(m, zA, b+48, 3, hl, hl)
	a = m.M
	if ag != 0 {
		goto en
	}
	d = 1
	e = 6
	goto a
f:
	xq = 0
	xs = as
	xt = at
	xu = xq
	xv = xq
	xw = au
	goto ej
aB:
	xp = 0
	av = xg
	ae = xh
	aw = xi
	ax = xj
	ay = xp
	az = xk
	aA = xl
	aB = xm
	aC = xp
	aD = xn
	aE = xo
	goto i
O:
	xg = iU
	xh = iV
	xi = iW
	xj = iX
	xk = iY
	xl = iZ
	xm = i0
	xn = i1
	xo = 0
	goto aB
P:
	iU = iN
	iV = iO
	iW = iP
	iX = iQ
	iY = iR
	iZ = iS
	i0 = iT
	i1 = 0
	goto O
j:
	iM = 0
	iN = a2
	iO = a3
	iP = iM
	iQ = a4
	iR = iM
	iS = iM
	iT = a5
	goto P
en:
	hm = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[18])))
	km = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[20])))
	c2 = 6
	kn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[17])))
	c3 = Fn5483(m, ag, kn)
	a = m.M
	if c3 == 0 {
		as = c2
		at = ag
		au = hl
		goto f
	}
	ko = 0
	zB = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[1])))
	zD = m.Env.PyDict_SetItem(m, zC, kn, c3)
	a = m.M
	if zD < ko {
		bb = c2
		bc = ag
		bd = c3
		be = ko
		goto m
	}
	kp = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < kp {
		goto aC
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = kq
	if kq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aC:
	c4 = Fn5483(m, ag, km)
	a = m.M
	if c4 == 0 {
		ac = c2
		ad = ag
		goto e
	}
	kr = 0
	zE = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[1])))
	zG = m.Env.PyDict_SetItem(m, zF, km, c4)
	a = m.M
	if zG < kr {
		bb = c2
		bc = ag
		bd = c4
		be = kr
		goto m
	}
	ks = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ks {
		goto aD
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = kt
	if kt != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
aD:
	c5 = Fn5483(m, ag, kl)
	a = m.M
	if c5 == 0 {
		ac = c2
		ad = ag
		goto e
	}
	ku = 0
	zH = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[1])))
	zJ = m.Env.PyDict_SetItem(m, zI, kl, c5)
	a = m.M
	if zJ < ku {
		a2 = c2
		a3 = ag
		a4 = c5
		a5 = ku
		goto j
	}
	kv = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < kv {
		goto aE
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = kw
	if kw != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
aE:
	kx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kx {
		goto aF
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ky
	if ky != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aF:
	kz = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zK
	hn = 0
	zL = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[22])))
	bQ = Fn5482(m, zL, b+48, 1, hn, hn)
	a = m.M
	if bQ != 0 {
		goto eo
	}
	d = 1
	e = 7
	goto a
aG:
	iL = 0
	av = w8
	ae = w9
	aw = xa
	ax = xb
	ay = iL
	az = xc
	aA = xd
	aB = iL
	aC = iL
	aD = xe
	aE = xf
	goto i
aH:
	w8 = w1
	w9 = w2
	xa = w3
	xb = w4
	xc = w5
	xd = w6
	xe = w7
	xf = 0
	goto aG
aI:
	w1 = wV
	w2 = wW
	w3 = wX
	w4 = wY
	w5 = wZ
	w6 = w0
	w7 = 0
	goto aH
m:
	wU = 0
	wV = bb
	wW = bc
	wX = wU
	wY = bd
	wZ = wU
	w0 = be
	goto aI
e:
	bf = ac
	bg = ad
	bh = 0
	goto n
eo:
	kA = 7
	zM = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[21])))
	c6 = Fn5483(m, bQ, kB)
	a = m.M
	if c6 == 0 {
		as = kA
		at = bQ
		au = hn
		goto f
	}
	kC = 0
	zN = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[1])))
	zP = m.Env.PyDict_SetItem(m, zO, kB, c6)
	a = m.M
	if zP < kC {
		a2 = kA
		a3 = bQ
		a4 = c6
		a5 = kC
		goto j
	}
	kD = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kD {
		goto aJ
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = kE
	if kE != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aJ:
	kF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kF {
		goto aK
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kG
	if kG != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aK:
	kH = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zQ
	ho = 0
	zR = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[24])))
	bR = Fn5482(m, zR, b+48, 1, ho, ho)
	a = m.M
	if bR == 0 {
		d = 1
		e = 8
		goto a
	}
	kI = 8
	zS = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[23])))
	c7 = Fn5483(m, bR, kJ)
	a = m.M
	if c7 == 0 {
		as = kI
		at = bR
		au = ho
		goto f
	}
	kK = 0
	zT = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[1])))
	zV = m.Env.PyDict_SetItem(m, zU, kJ, c7)
	a = m.M
	if zV < kK {
		a2 = kI
		a3 = bR
		a4 = c7
		a5 = kK
		goto j
	}
	kL = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < kL {
		goto aL
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = kM
	if kM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aL:
	kN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kN {
		goto aM
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kO
	if kO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aM:
	kP = m.G1
	J3 = *(*int64)(unsafe.Add(a, uint32(kP)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J3
	hp = 0
	zW = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[26])))
	a6 = Fn5482(m, zW, b+48, 2, hp, hp)
	a = m.M
	if a6 == 0 {
		d = 1
		e = 9
		goto a
	}
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[27])))
	fK = 9
	kS = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[25])))
	c8 = Fn5483(m, a6, kS)
	a = m.M
	if c8 == 0 {
		as = fK
		at = a6
		au = hp
		goto f
	}
	kT = 0
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[1])))
	zZ = m.Env.PyDict_SetItem(m, zY, kS, c8)
	a = m.M
	if zZ < kT {
		bb = fK
		bc = a6
		bd = c8
		be = kT
		goto m
	}
	kU = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kU {
		goto aN
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = kV
	if kV != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aN:
	c9 = Fn5483(m, a6, kR)
	a = m.M
	if c9 == 0 {
		ac = fK
		ad = a6
		goto e
	}
	kW = 0
	z0 = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[1])))
	z2 = m.Env.PyDict_SetItem(m, z1, kR, c9)
	a = m.M
	if z2 < kW {
		a2 = fK
		a3 = a6
		a4 = c9
		a5 = kW
		goto j
	}
	kX = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < kX {
		goto aO
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = kY
	if kY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aO:
	kZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kZ {
		goto aP
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = k0
	if k0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aP:
	k1 = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z3
	hq = 0
	z4 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[14])))
	bS = Fn5482(m, z4, b+48, 1, hq, hq)
	a = m.M
	if bS == 0 {
		d = 1
		e = 10
		goto a
	}
	k2 = 10
	z5 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[28])))
	da = Fn5483(m, bS, k3)
	a = m.M
	if da == 0 {
		as = k2
		at = bS
		au = hq
		goto f
	}
	k4 = 0
	z6 = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[1])))
	z8 = m.Env.PyDict_SetItem(m, z7, k3, da)
	a = m.M
	if z8 < k4 {
		a2 = k2
		a3 = bS
		a4 = da
		a5 = k4
		goto j
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < k5 {
		goto aQ
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = k6
	if k6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aQ:
	k7 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < k7 {
		goto aR
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = k8
	if k8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aR:
	fL = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z9
	Aa = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Aa
	J4 = *(*int64)(unsafe.Add(a, uint32(fL)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J4
	hr = 0
	Ab = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[32])))
	T = Fn5482(m, Ab, b+48, 4, hr, hr)
	a = m.M
	if T == 0 {
		d = 1
		e = 11
		goto a
	}
	fM = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[33])))
	la = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[31])))
	lb = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[30])))
	bv = 11
	lc = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[29])))
	db = Fn5483(m, T, lc)
	a = m.M
	if db == 0 {
		as = bv
		at = T
		au = hr
		goto f
	}
	ld = 0
	Ac = m.G1
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[1])))
	Ae = m.Env.PyDict_SetItem(m, Ad, lc, db)
	a = m.M
	if Ae < ld {
		bb = bv
		bc = T
		bd = db
		be = ld
		goto m
	}
	le = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < le {
		goto aS
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = lf
	if lf != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
aS:
	dc = Fn5483(m, T, lb)
	a = m.M
	if dc == 0 {
		ac = bv
		ad = T
		goto e
	}
	lg = 0
	Af = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[1])))
	Ah = m.Env.PyDict_SetItem(m, Ag, lb, dc)
	a = m.M
	if Ah < lg {
		bb = bv
		bc = T
		bd = dc
		be = lg
		goto m
	}
	lh = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < lh {
		goto aT
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = li
	if li != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aT:
	dd = Fn5483(m, T, la)
	a = m.M
	if dd == 0 {
		ac = bv
		ad = T
		goto e
	}
	lj = 0
	Ai = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[1])))
	Ak = m.Env.PyDict_SetItem(m, Aj, la, dd)
	a = m.M
	if Ak < lj {
		bb = bv
		bc = T
		bd = dd
		be = lj
		goto m
	}
	lk = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < lk {
		goto aU
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = ll
	if ll != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
aU:
	de = Fn5483(m, T, k9)
	a = m.M
	if de == 0 {
		ac = bv
		ad = T
		goto e
	}
	lm = 0
	Al = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[1])))
	An = m.Env.PyDict_SetItem(m, Am, k9, de)
	a = m.M
	if An < lm {
		a2 = bv
		a3 = T
		a4 = de
		a5 = lm
		goto j
	}
	ln = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < ln {
		goto aV
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = lo
	if lo != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
aV:
	lp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < lp {
		goto aW
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = lq
	if lq != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aW:
	hs = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ao
	Ap = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[35])))
	Aq = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[36])))
	bT = Fn5482(m, Ap, b+48, 1, Aq, 2)
	a = m.M
	if bT == 0 {
		d = 1
		e = 13
		goto a
	}
	lr = 13
	Ar = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[34])))
	df = Fn5483(m, bT, ls)
	a = m.M
	if df == 0 {
		ac = lr
		ad = bT
		goto e
	}
	lt = 0
	As = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[1])))
	Au = m.Env.PyDict_SetItem(m, At, ls, df)
	a = m.M
	if Au < lt {
		a2 = lr
		a3 = bT
		a4 = df
		a5 = lt
		goto j
	}
	lu = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < lu {
		goto aX
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = lv
	if lv != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aX:
	lw = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < lw {
		goto aY
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = lx
	if lx != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aY:
	fN = m.G1
	J5 = *(*int64)(unsafe.Add(a, uint32(fN)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J5
	Av = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Av
	Aw = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[39])))
	Ax = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[40])))
	ah = Fn5482(m, Aw, b+48, 3, Ax, 2)
	a = m.M
	if ah == 0 {
		d = 1
		e = 14
		goto a
	}
	ht = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[38])))
	lz = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[41])))
	dg = 14
	lA = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[37])))
	dh = Fn5483(m, ah, lA)
	a = m.M
	if dh == 0 {
		ac = dg
		ad = ah
		goto e
	}
	lB = 0
	Ay = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[1])))
	AA = m.Env.PyDict_SetItem(m, Az, lA, dh)
	a = m.M
	if AA < lB {
		bb = dg
		bc = ah
		bd = dh
		be = lB
		goto m
	}
	lC = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < lC {
		goto aZ
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = lD
	if lD != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
aZ:
	di = Fn5483(m, ah, lz)
	a = m.M
	if di == 0 {
		ac = dg
		ad = ah
		goto e
	}
	lE = 0
	AB = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[1])))
	AD = m.Env.PyDict_SetItem(m, AC, lz, di)
	a = m.M
	if AD < lE {
		bb = dg
		bc = ah
		bd = di
		be = lE
		goto m
	}
	lF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lF {
		goto a0
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = lG
	if lG != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
a0:
	dj = Fn5483(m, ah, ly)
	a = m.M
	if dj == 0 {
		ac = dg
		ad = ah
		goto e
	}
	lH = 0
	AE = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[1])))
	AG = m.Env.PyDict_SetItem(m, AF, ly, dj)
	a = m.M
	if AG < lH {
		a2 = dg
		a3 = ah
		a4 = dj
		a5 = lH
		goto j
	}
	lI = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lI {
		goto a1
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = lJ
	if lJ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
a1:
	lK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < lK {
		goto a2
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = lL
	if lL != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a2:
	eo = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AH
	AI = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = AI
	AJ = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = AJ
	AK = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[45])))
	AL = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[46])))
	ai = Fn5482(m, AK, b+48, 3, AL, 1)
	a = m.M
	if ai == 0 {
		d = 1
		e = 19
		goto a
	}
	hu = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[44])))
	lN = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[43])))
	dk = 19
	lO = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[42])))
	dl = Fn5483(m, ai, lO)
	a = m.M
	if dl == 0 {
		ac = dk
		ad = ai
		goto e
	}
	lP = 0
	AM = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[1])))
	AO = m.Env.PyDict_SetItem(m, AN, lO, dl)
	a = m.M
	if AO < lP {
		bb = dk
		bc = ai
		bd = dl
		be = lP
		goto m
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < lQ {
		goto a3
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = lR
	if lR != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
a3:
	dm = Fn5483(m, ai, lN)
	a = m.M
	if dm == 0 {
		ac = dk
		ad = ai
		goto e
	}
	lS = 0
	AP = m.G1
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[1])))
	AR = m.Env.PyDict_SetItem(m, AQ, lN, dm)
	a = m.M
	if AR < lS {
		bb = dk
		bc = ai
		bd = dm
		be = lS
		goto m
	}
	lT = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < lT {
		goto a4
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = lU
	if lU != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
a4:
	dn = Fn5483(m, ai, lM)
	a = m.M
	if dn == 0 {
		ac = dk
		ad = ai
		goto e
	}
	lV = 0
	AS = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[1])))
	AU = m.Env.PyDict_SetItem(m, AT, lM, dn)
	a = m.M
	if AU < lV {
		a2 = dk
		a3 = ai
		a4 = dn
		a5 = lV
		goto j
	}
	lW = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < lW {
		goto a5
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = lX
	if lX != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
a5:
	lY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lY {
		goto a6
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = lZ
	if lZ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a6:
	AV = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[29])))
	a7 = Fn5484(m, AW)
	a = m.M
	if a7 == 0 {
		d = 1
		e = 21
		goto a
	}
	AX = m.G31
	if a7 == AX {
		goto a7
	}
	AY = m.G30
	if a7 == AY {
		goto a7
	}
	AZ = m.G5
	if a7 != AZ {
		goto ep
	}
a7:
	A0 = m.G31
	l3 = base.B2i32(a7 == A0)
eq:
	l4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < l4 {
		goto a8
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = l5
	if l5 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a8:
	if l3 == 0 {
		goto x
	}
	hv = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A1
	A2 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[48])))
	l6 = 1
	A3 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[49])))
	bU = Fn5482(m, A2, b+48, l6, A3, l6)
	a = m.M
	if bU != 0 {
		goto er
	}
	d = 1
	e = 22
	goto a
ep:
	l1 = 0
	l2 = m.Env.PyObject_IsTrue(m, a7)
	a = m.M
	if l1 <= l2 {
		l3 = l2
		goto eq
	}
	bf = 21
	bg = a7
	bh = l1
	goto n
x:
	A8 = m.G1
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[25])))
	dp = Fn5484(m, A9)
	a = m.M
	if dp != 0 {
		goto es
	}
	d = 1
	e = 24
	goto a
er:
	l7 = 22
	A4 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[47])))
	do = Fn5483(m, bU, l8)
	a = m.M
	if do == 0 {
		ac = l7
		ad = bU
		goto e
	}
	l9 = 0
	A5 = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[1])))
	A7 = m.Env.PyDict_SetItem(m, A6, l8, do)
	a = m.M
	if A7 < l9 {
		a2 = l7
		a3 = bU
		a4 = do
		a5 = l9
		goto j
	}
	ma = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ma {
		goto a9
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = mb
	if mb != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
a9:
	mc = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < mc {
		goto x
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = md
	if md != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	goto x
es:
	Ba = m.G17
	bV = m.Env.PyNumber_Or(m, Ba, dp)
	a = m.M
	if bV == 0 {
		bf = 24
		bg = dp
		bh = 0
		goto n
	}
	me = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < me {
		goto ba
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = mf
	if mf != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
ba:
	Bb = m.G1
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[27])))
	dq = Fn5484(m, Bc)
	a = m.M
	if dq != 0 {
		goto et
	}
	hw = 0
	O = 24
	P = bV
	Q = hw
	R = hw
	S = hw
d:
	iJ = 0
	gG = O
	gH = P
	gI = Q
	gJ = iJ
	gK = R
	gL = S
	gM = iJ
	gN = iJ
Q:
	wi = 0
	e9 = gG
	fa = wi
	fb = gH
	fc = gI
	fd = wi
	fe = gJ
	ff = gK
	fg = gL
	fh = gM
	fi = gN
	goto aw
bb:
	gO = 0
	bi = wP
	bj = wQ
	bk = wR
	bl = wS
	bm = wT
	bn = gO
	bo = gO
	bp = gO
	bq = gO
	goto q
t:
	wO = 0
	wP = eh
	wQ = wO
	wR = ei
	wS = ej
	wT = wO
	goto bb
bc:
	eh = 27
	ei = wM
	ej = wN
	goto t
bd:
	iK = 0
	xx = wJ
	xy = wK
	xz = iK
	xA = iK
	xB = iK
	xC = wL
	goto ek
be:
	i2 = wB
	i3 = wC
	i4 = wD
	i5 = wE
	i6 = wF
	i7 = wG
	i8 = 0
	i9 = wH
	ja = wI
	goto au
bf:
	wA = 0
	av = wr
	ae = ws
	aw = wt
	ax = wu
	ay = wv
	az = ww
	aA = wx
	aB = wy
	aC = wA
	aD = wz
	aE = wA
	goto i
r:
	wr = cJ
	ws = cK
	wt = cL
	wu = cM
	wv = cN
	ww = cO
	wx = cP
	wy = cQ
	wz = 0
	goto bf
bg:
	cJ = wk
	cK = wl
	cL = wm
	cM = wn
	cN = wo
	cO = wp
	cP = 0
	cQ = wq
	goto r
g:
	wj = 0
	wk = an
	wl = ao
	wm = wj
	wn = ap
	wo = aq
	wp = wj
	wq = ar
	goto bg
et:
	dr = Fn5485(m, bV, dq)
	a = m.M
	if dr == 0 {
		hx = 0
		wV = 24
		wW = dq
		wX = hx
		wY = bV
		wZ = hx
		w0 = hx
		goto aI
	}
	mg = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < mg {
		goto bh
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = mh
	if mh != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bh:
	mi = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < mi {
		goto bi
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = mj
	if mj != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bi:
	hy = 0
	mk = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[1])))
	Be = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[50])))
	Bf = m.Env.PyDict_SetItem(m, Bd, Be, dr)
	a = m.M
	if !(hy <= Bf) {
		eh = 24
		ei = dr
		ej = hy
		goto t
	}
	ml = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < ml {
		goto bj
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = mm
	if mm != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bj:
	Bg = m.G1
	J6 = *(*int64)(unsafe.Add(a, uint32(Bg)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J6
	ds = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if ds == 0 {
		d = 1
		e = 25
		goto a
	}
	Bh = m.G21
	dt = Fn5486(m, Bh, ds)
	a = m.M
	if dt == 0 {
		eh = 25
		ei = ds
		ej = hy
		goto t
	}
	mn = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < mn {
		goto bk
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = mo
	if mo != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bk:
	hz = 0
	mp = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[1])))
	Bj = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[52])))
	Bk = m.Env.PyDict_SetItem(m, Bi, Bj, dt)
	a = m.M
	if !(hz <= Bk) {
		bf = 25
		bg = dt
		bh = hz
		goto n
	}
	mq = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < mq {
		goto bl
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = mr
	if mr != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bl:
	Bl = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[52])))
	du = Fn5484(m, Bm)
	a = m.M
	if du == 0 {
		d = 1
		e = 26
		goto a
	}
	Bn = m.G17
	dv = m.Env.PyNumber_Or(m, du, Bn)
	a = m.M
	if dv == 0 {
		bf = 26
		bg = du
		bh = hz
		goto n
	}
	ms = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < ms {
		goto bm
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = mt
	if mt != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
bm:
	hA = 0
	mu = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[1])))
	Bp = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[53])))
	Bq = m.Env.PyDict_SetItem(m, Bo, Bp, dv)
	a = m.M
	if !(hA <= Bq) {
		eh = 26
		ei = dv
		ej = hA
		goto t
	}
	mv = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < mv {
		goto bn
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = mw
	if mw != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
bn:
	Br = m.G1
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[52])))
	dw = Fn5484(m, Bs)
	a = m.M
	if dw == 0 {
		d = 1
		e = 27
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dw
	Bt = m.G37
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bt
	dx = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if dx == 0 {
		wM = dw
		wN = hA
		goto bc
	}
	mx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < mx {
		goto bo
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = my
	if my != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bo:
	Bu = m.G21
	dy = Fn5486(m, Bu, dx)
	a = m.M
	if dy == 0 {
		bf = 27
		bg = dx
		bh = 0
		goto n
	}
	mz = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < mz {
		goto bp
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = mA
	if mA != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bp:
	hB = 0
	mB = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[1])))
	Bw = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[54])))
	Bx = m.Env.PyDict_SetItem(m, Bv, Bw, dy)
	a = m.M
	if Bx < hB {
		wM = dy
		wN = hB
		goto bc
	}
	mC = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < mC {
		goto bq
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = mD
	if mD != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bq:
	By = m.G1
	J7 = *(*int64)(unsafe.Add(a, uint32(By)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J7
	dz = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if dz == 0 {
		d = 1
		e = 28
		goto a
	}
	Bz = m.G21
	dA = Fn5486(m, Bz, dz)
	a = m.M
	if dA == 0 {
		eh = 28
		ei = dz
		ej = hB
		goto t
	}
	mE = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < mE {
		goto br
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = mF
	if mF != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
br:
	mG = 0
	mH = m.G1
	BA = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[1])))
	BB = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[56])))
	BC = m.Env.PyDict_SetItem(m, BA, BB, dA)
	a = m.M
	if !(mG <= BC) {
		bf = 28
		bg = dA
		bh = mG
		goto n
	}
	mI = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < mI {
		goto bs
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = mJ
	if mJ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
bs:
	mK = 29
	BD = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[33])))
	ep = Fn5484(m, BE)
	a = m.M
	if ep == 0 {
		d = 1
		e = mK
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	BF = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = BG
	dB = Fn5487(m, ep, b+52, -2147483647)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < mL {
		goto bt
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = mM
	if mM != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bt:
	if dB == 0 {
		d = 1
		e = mK
		goto a
	}
	mN = 0
	mO = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[1])))
	BI = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[57])))
	BJ = m.Env.PyDict_SetItem(m, BH, BI, dB)
	a = m.M
	if !(mN <= BJ) {
		bf = 29
		bg = dB
		bh = mN
		goto n
	}
	mP = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < mP {
		goto bu
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = mQ
	if mQ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
bu:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		d = 1
		e = 32
		goto a
	}
	mR = 0
	bw = 32
	mS = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[58])))
	BL = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[59])))
	BM = m.Env.PyDict_SetItem(m, p, BK, BL)
	a = m.M
	if BM < mR {
		as = bw
		at = p
		au = mR
		goto f
	}
	mT = 0
	mU = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[60])))
	BO = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[61])))
	BP = m.Env.PyDict_SetItem(m, p, BN, BO)
	a = m.M
	if BP < mT {
		as = bw
		at = p
		au = mT
		goto f
	}
	mV = 0
	mW = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[62])))
	BR = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[63])))
	BS = m.Env.PyDict_SetItem(m, p, BQ, BR)
	a = m.M
	if BS < mV {
		as = bw
		at = p
		au = mV
		goto f
	}
	mX = 0
	mY = m.G1
	BT = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[64])))
	BU = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[65])))
	BV = m.Env.PyDict_SetItem(m, p, BT, BU)
	a = m.M
	if BV < mX {
		as = bw
		at = p
		au = mX
		goto f
	}
	mZ = 0
	m0 = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[66])))
	BX = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[65])))
	BY = m.Env.PyDict_SetItem(m, p, BW, BX)
	a = m.M
	if BY < mZ {
		as = bw
		at = p
		au = mZ
		goto f
	}
	m1 = 0
	m2 = m.G1
	BZ = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[67])))
	B0 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[68])))
	B1 = m.Env.PyDict_SetItem(m, p, BZ, B0)
	a = m.M
	if B1 < m1 {
		as = bw
		at = p
		au = m1
		goto f
	}
	fO = 0
	eq = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[69])))
	B3 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[70])))
	B4 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[1])))
	B5 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[71])))
	aj = Fn5488(m, eq+734912, fO, B2, fO, B3, B4, B5)
	a = m.M
	if aj == fO {
		wJ = bw
		wK = p
		wL = fO
		goto bd
	}
	B6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	fP = 0
	B7 = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[72])))
	m3 = m.Env.PyObject_CallObject(m, B8, fP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+56)) = m3
	if m3 == fP {
		m5 = bw
		goto eu
	}
	m4 = 35
	B9 = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[14])))
	bx = Fn5484(m, Ca)
	a = m.M
	if bx != 0 {
		goto ev
	}
	m5 = m4
eu:
	hC = 0
	w1 = m5
	w2 = p
	w3 = hC
	w4 = aj
	w5 = hC
	w6 = hC
	w7 = fP
	goto aH
ev:
	Cb = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[73])))
	Cc = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	m7 = *(*int32)(unsafe.Add(a, uint32(Cc)+72))
	if m7 == 0 {
		goto ew
	}
	Cd = m.T0[m7].(func(*base.Module, int32, int32) int32)(m, bx, m6)
	a = m.M
	hD = Cd
ex:
	if hD != 0 {
		goto ey
	}
	ik = m4
	il = p
	im = aj
	in = bx
	io = 0
	ip = fP
bv:
	vD = 0
	vK = ik
	vL = il
	vM = vD
	vN = im
	vO = in
	vP = io
	vQ = vD
	vR = ip
ez:
	gb = vK
	gc = vL
	gd = vM
	ge = vN
	gf = vO
	gg = vP
	gh = vQ
	gi = vR
	gj = 0
R:
	vS = 0
	av = gb
	ae = gc
	aw = gd
	ax = ge
	ay = gf
	az = gg
	aA = gh
	aB = vS
	aC = vS
	aD = gi
	aE = gj
	goto i
ew:
	Ce = m.Env.PyObject_GetAttr(m, bx, m6)
	a = m.M
	hD = Ce
	goto ex
bw:
	O = 101
	P = g
	Q = c
	R = f
	S = 0
	goto d
k:
	iI = 0
	wr = aW
	ws = aX
	wt = iI
	wu = aY
	wv = aZ
	ww = iI
	wx = iI
	wy = a0
	wz = a1
	goto bf
h:
	wk = aF
	wl = aG
	wm = aH
	wn = aI
	wo = aJ
	wp = 0
	wq = aK
	goto bg
bx:
	wh = 0
	gP = wb
	gQ = wh
	gR = wh
	gS = wc
	gT = wd
	gU = we
	gV = wf
	gW = wg
	goto em
by:
	iH = 0
	wb = v8
	wc = iH
	wd = v9
	we = wa
	wf = iH
	wg = iH
	goto bx
y:
	v8 = gE
	v9 = gF
	wa = 0
	goto by
u:
	v7 = 0
	av = d8
	ae = d9
	aw = ea
	ax = v7
	ay = eb
	az = ec
	aA = ed
	aB = ee
	aC = v7
	aD = ef
	aE = eg
	goto i
z:
	d8 = gw
	d9 = gx
	ea = gy
	eb = gz
	ec = gA
	ed = gB
	ee = gC
	ef = gD
	eg = 0
	goto u
S:
	gw = iA
	gx = iB
	gy = iC
	gz = iD
	gA = iE
	gB = iF
	gC = iG
	gD = 0
	goto z
bz:
	iA = v1
	iB = v2
	iC = v3
	iD = v4
	iE = v5
	iF = 0
	iG = v6
	goto S
bA:
	v1 = vW
	v2 = vX
	v3 = vY
	v4 = vZ
	v5 = 0
	v6 = v0
	goto bz
v:
	vW = d4
	vX = d5
	vY = 0
	vZ = d6
	v0 = d7
	goto bA
bB:
	iz = 0
	d8 = fS
	d9 = j
	ea = iz
	eb = l
	ec = iz
	ed = iz
	ee = q
	ef = vV
	eg = bz
	goto u
A:
	iy = 0
	gw = gr
	gx = gs
	gy = iy
	gz = gt
	gA = iy
	gB = iy
	gC = gu
	gD = gv
	goto z
bC:
	gw = 174
	gx = j
	gy = bA
	gz = l
	gA = 0
	gB = b6
	gC = q
	gD = vU
	goto z
B:
	ix = 0
	bi = gk
	bj = gl
	bk = gm
	bl = gn
	bm = gp
	bn = gq
	bo = ix
	bp = ix
	bq = ix
	goto q
T:
	iw = 0
	gk = it
	gl = iw
	gm = iu
	gn = iw
	gp = iw
	gq = iv
	goto B
U:
	vT = 0
	O = iq
	P = ir
	Q = vT
	R = is
	S = vT
	goto d
C:
	ga = 0
	vK = f9
	vL = h
	vM = ga
	vN = k
	vO = o
	vP = ga
	vQ = ga
	vR = ga
	goto ez
bD:
	f8 = 0
	gb = vF
	gc = vG
	gd = f8
	ge = vH
	gf = vI
	gg = f8
	gh = f8
	gi = f8
	gj = vJ
	goto R
D:
	vE = 0
	gb = eH
	gc = h
	gd = vE
	ge = k
	gf = o
	gg = vE
	gh = a8
	gi = cf
	gj = f7
	goto R
ey:
	m8 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < m8 {
		goto bE
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = m9
	if m9 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = p
	Cf = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(Cf)+8)) = hD
	Cg = m.G2
	*(*int32)(unsafe.Add(a, uint32(aj)+72)) = Cg + 3441
	er = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < er {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = er + 1
	if er == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = er
	if er != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	hE = 0
	na = m.G1
	Ch = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[1])))
	Ci = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[69])))
	Cj = m.Env.PyDict_SetItem(m, Ch, Ci, aj)
	a = m.M
	if !(hE <= Cj) {
		nb = 0
		O = 32
		P = aj
		Q = hE
		R = nb
		S = nb
		goto d
	}
	nc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < nc {
		goto bF
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = nd
	if nd != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bF:
	Ck = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[41])))
	dC = Fn5484(m, Cl)
	a = m.M
	if dC == 0 {
		d = 1
		e = 101
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dC
	y = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if y == 0 {
		ne = 0
		O = 101
		P = dC
		Q = hE
		R = ne
		S = ne
		goto d
	}
	nf = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < nf {
		goto bG
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = ng
	if ng != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
bG:
	nh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nh {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = nh + 1
eA:
	fQ = 101
	f = Fn5490(m, y)
	a = m.M
	if f == 0 {
		by = 0
		av = fQ
		ae = y
		aw = by
		ax = y
		ay = by
		az = by
		aA = by
		aB = by
		aC = by
		aD = by
		aE = by
		goto i
	}
	ni = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ni {
		goto bH
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nj
	if nj != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bH:
	nk = 0
	g = Fn5491(m, f)
	a = m.M
	if g == 0 {
		fR = 0
		wB = fQ
		wC = y
		wD = fR
		wE = fR
		wF = fR
		wG = f
		wH = nk
		wI = fR
		goto be
	}
	hF = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[74])))
	Cm = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[70])))
	Cn = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[75])))
	c = Fn5492(m, g, f, nl, nl, Cm, Cn)
	a = m.M
	if c == 0 {
		hG = 0
		iU = fQ
		iV = y
		iW = hG
		iX = g
		iY = hG
		iZ = hG
		i0 = f
		i1 = nk
		goto O
	}
	if f == y {
		goto eB
	}
	Co = m.G1
	Cp = m.Env.PyDict_SetItemString(m, c, Co+104136, y)
	a = m.M
	if Cp < 0 {
		an = fQ
		ao = y
		ap = g
		aq = c
		ar = f
		goto g
	}
eB:
	nm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nm {
		goto bI
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nn
	if nn != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bI:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		goto bw
	}
	no = 0
	bW = 101
	np = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[76])))
	Cr = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[28])))
	Cs = m.Env.PyDict_SetItem(m, t, Cq, Cr)
	a = m.M
	if Cs < no {
		aW = bW
		aX = t
		aY = g
		aZ = c
		a0 = f
		a1 = no
		goto k
	}
	nq = 0
	nr = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[77])))
	Cu = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[53])))
	Cv = m.Env.PyDict_SetItem(m, t, Ct, Cu)
	a = m.M
	if Cv < nq {
		aW = bW
		aX = t
		aY = g
		aZ = c
		a0 = f
		a1 = nq
		goto k
	}
	ns = 0
	nt = m.G1
	Cw = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[78])))
	Cx = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[79])))
	Cy = m.Env.PyDict_SetItem(m, t, Cw, Cx)
	a = m.M
	if Cy < ns {
		aW = bW
		aX = t
		aY = g
		aZ = c
		a0 = f
		a1 = ns
		goto k
	}
	nu = 0
	nv = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[80])))
	CA = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[68])))
	CB = m.Env.PyDict_SetItem(m, t, Cz, CA)
	a = m.M
	if CB < nu {
		aW = bW
		aX = t
		aY = g
		aZ = c
		a0 = f
		a1 = nu
		goto k
	}
	nw = 0
	nx = m.G1
	CC = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[81])))
	CD = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[53])))
	CE = m.Env.PyDict_SetItem(m, t, CC, CD)
	a = m.M
	if CE < nw {
		aW = bW
		aX = t
		aY = g
		aZ = c
		a0 = f
		a1 = nw
		goto k
	}
	ny = 0
	nz = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[82])))
	CG = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[79])))
	CH = m.Env.PyDict_SetItem(m, t, CF, CG)
	a = m.M
	if CH < ny {
		aW = bW
		aX = t
		aY = g
		aZ = c
		a0 = f
		a1 = ny
		goto k
	}
	CI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CJ = m.G9
	CK = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[83])))
	if CI != CJ {
		goto eC
	}
	CL = m.Env.PyDict_SetItem(m, c, nA, t)
	a = m.M
	nB = CL
eD:
	if nB < 0 {
		an = bW
		ao = t
		ap = g
		aq = c
		ar = f
		goto g
	}
	nC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nC {
		goto bJ
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = nD
	if nD != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bJ:
	nE = 134
	CN = m.G1
	CO = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[38])))
	es = Fn5484(m, CO)
	a = m.M
	if es == 0 {
		J = nE
		K = g
		L = c
		N = f
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bX = Fn5487(m, es, b+52, -2147483648)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < nF {
		goto bK
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = nG
	if nG != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
bK:
	if bX == 0 {
		J = nE
		K = g
		L = c
		N = f
		goto c
	}
	CP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CQ = m.G9
	CR = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[76])))
	if CP != CQ {
		goto eE
	}
	CS = m.Env.PyDict_SetItem(m, c, nH, bX)
	a = m.M
	nI = CS
eF:
	nJ = 0
	if nJ <= nI {
		goto eG
	}
	aF = 134
	aG = bX
	aH = nJ
	aI = g
	aJ = c
	aK = f
	goto h
eC:
	CM = m.Env.PyObject_SetItem(m, c, nA, t)
	a = m.M
	nB = CM
	goto eD
bL:
	vC = 0
	av = vw
	ae = h
	aw = vx
	ax = k
	ay = o
	az = vy
	aA = vz
	aB = vC
	aC = vA
	aD = vB
	aE = vC
	goto i
E:
	vv = 0
	vw = eK
	vx = vv
	vy = ci
	vz = vv
	vA = a9
	vB = f6
	goto bL
bM:
	ij = 0
	av = vn
	ae = vo
	aw = vp
	ax = ij
	ay = vq
	az = vr
	aA = vs
	aB = ij
	aC = ij
	aD = vt
	aE = vu
	goto i
p:
	e8 = 0
	av = bK
	ae = n
	aw = e8
	ax = bL
	ay = r
	az = e8
	aA = e8
	aB = i
	aC = e8
	aD = e8
	aE = bM
	goto i
bN:
	f5 = 0
	d8 = vi
	d9 = vj
	ea = f5
	eb = vk
	ec = f5
	ed = f5
	ee = vl
	ef = f5
	eg = vm
	goto u
bO:
	vh = 0
	d8 = eP
	d9 = n
	ea = vh
	eb = r
	ec = vh
	ed = cp
	ee = i
	ef = bE
	eg = vg
	goto u
W:
	gk = ih
	gl = ii
	gm = X
	gn = 0
	gp = s
	gq = x
	goto B
w:
	ig = 0
	d8 = d1
	d9 = d2
	ea = ig
	eb = X
	ec = ig
	ed = s
	ee = x
	ef = ig
	eg = d3
	goto u
bP:
	vf = 0
	iA = vd
	iB = ve
	iC = vf
	iD = X
	iE = vf
	iF = s
	iG = x
	goto S
l:
	vc = 0
	gG = aQ
	gH = aR
	gI = aS
	gJ = aT
	gK = aU
	gL = aV
	gM = vc
	gN = vc
	goto Q
c:
	O = J
	P = K
	Q = L
	R = N
	S = 0
	goto d
eE:
	CT = m.Env.PyObject_SetItem(m, c, nH, bX)
	a = m.M
	nI = CT
	goto eF
eG:
	nK = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < nK {
		goto bQ
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = nL
	if nL != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bQ:
	nM = 135
	CU = m.G1
	CV = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[38])))
	et = Fn5484(m, CV)
	a = m.M
	if et == 0 {
		J = nM
		K = g
		L = c
		N = f
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bY = Fn5487(m, et, b+52, -2147483648)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < nN {
		goto bR
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = nO
	if nO != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
bR:
	if bY == 0 {
		J = nM
		K = g
		L = c
		N = f
		goto c
	}
	CW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CX = m.G9
	CY = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[77])))
	if CW != CX {
		goto eH
	}
	CZ = m.Env.PyDict_SetItem(m, c, nP, bY)
	a = m.M
	nQ = CZ
eI:
	nR = 0
	if nR <= nQ {
		goto eJ
	}
	aF = 135
	aG = bY
	aH = nR
	aI = g
	aJ = c
	aK = f
	goto h
eH:
	C0 = m.Env.PyObject_SetItem(m, c, nP, bY)
	a = m.M
	nQ = C0
	goto eI
eJ:
	nS = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < nS {
		goto bS
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = nT
	if nT != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bS:
	nU = 136
	C1 = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[38])))
	eu = Fn5484(m, C2)
	a = m.M
	if eu == 0 {
		J = nU
		K = g
		L = c
		N = f
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bZ = Fn5487(m, eu, b+52, -2147483648)
	a = m.M
	nV = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < nV {
		goto bT
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = nW
	if nW != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
bT:
	if bZ == 0 {
		J = nU
		K = g
		L = c
		N = f
		goto c
	}
	C3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C4 = m.G9
	C5 = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[78])))
	if C3 != C4 {
		goto eK
	}
	C6 = m.Env.PyDict_SetItem(m, c, nX, bZ)
	a = m.M
	nY = C6
eL:
	nZ = 0
	if nZ <= nY {
		goto eM
	}
	aF = 136
	aG = bZ
	aH = nZ
	aI = g
	aJ = c
	aK = f
	goto h
eK:
	C7 = m.Env.PyObject_SetItem(m, c, nX, bZ)
	a = m.M
	nY = C7
	goto eL
eM:
	n0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < n0 {
		goto bU
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = n1
	if n1 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bU:
	n2 = 137
	C8 = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[38])))
	ev = Fn5484(m, C9)
	a = m.M
	if ev == 0 {
		J = n2
		K = g
		L = c
		N = f
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	b0 = Fn5487(m, ev, b+52, -2147483648)
	a = m.M
	n3 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < n3 {
		goto bV
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = n4
	if n4 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
bV:
	if b0 == 0 {
		J = n2
		K = g
		L = c
		N = f
		goto c
	}
	Da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Db = m.G9
	Dc = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[80])))
	if Da != Db {
		goto eN
	}
	Dd = m.Env.PyDict_SetItem(m, c, n5, b0)
	a = m.M
	n6 = Dd
eO:
	n7 = 0
	if n7 <= n6 {
		goto eP
	}
	aF = 137
	aG = b0
	aH = n7
	aI = g
	aJ = c
	aK = f
	goto h
eN:
	De = m.Env.PyObject_SetItem(m, c, n5, b0)
	a = m.M
	n6 = De
	goto eO
eP:
	n8 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < n8 {
		goto bW
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = n9
	if n9 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bW:
	oa = 138
	Df = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[38])))
	ew = Fn5484(m, Dg)
	a = m.M
	if ew == 0 {
		J = oa
		K = g
		L = c
		N = f
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	b1 = Fn5487(m, ew, b+52, -2147483648)
	a = m.M
	ob = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ob {
		goto bX
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = oc
	if oc != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
bX:
	if b1 == 0 {
		J = oa
		K = g
		L = c
		N = f
		goto c
	}
	Dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Di = m.G9
	Dj = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[81])))
	if Dh != Di {
		goto eQ
	}
	Dk = m.Env.PyDict_SetItem(m, c, od, b1)
	a = m.M
	oe = Dk
eR:
	of = 0
	if of <= oe {
		goto eS
	}
	aF = 138
	aG = b1
	aH = of
	aI = g
	aJ = c
	aK = f
	goto h
eQ:
	Dl = m.Env.PyObject_SetItem(m, c, od, b1)
	a = m.M
	oe = Dl
	goto eR
eS:
	og = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < og {
		goto bY
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = oh
	if oh != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bY:
	oi = 139
	Dm = m.G1
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[38])))
	ex = Fn5484(m, Dn)
	a = m.M
	if ex == 0 {
		J = oi
		K = g
		L = c
		N = f
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	b2 = Fn5487(m, ex, b+52, -2147483648)
	a = m.M
	oj = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < oj {
		goto bZ
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = ok
	if ok != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
bZ:
	if b2 == 0 {
		J = oi
		K = g
		L = c
		N = f
		goto c
	}
	Do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Dp = m.G9
	Dq = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[82])))
	if Do != Dp {
		goto eT
	}
	Dr = m.Env.PyDict_SetItem(m, c, ol, b2)
	a = m.M
	om = Dr
eU:
	on = 0
	if on <= om {
		goto eV
	}
	aF = 139
	aG = b2
	aH = on
	aI = g
	aJ = c
	aK = f
	goto h
eT:
	Ds = m.Env.PyObject_SetItem(m, c, ol, b2)
	a = m.M
	om = Ds
	goto eU
eV:
	oo = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < oo {
		goto b0
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = op
	if op != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
b0:
	Dt = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[74])))
	b3 = Fn5493(m, g, Du, f, c)
	a = m.M
	if b3 == 0 {
		goto bw
	}
	Dv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	oq = 0
	or = m.G1
	Dw = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[1])))
	Dx = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[74])))
	Dy = m.Env.PyDict_SetItem(m, Dw, Dx, b3)
	a = m.M
	if !(oq <= Dy) {
		aF = 101
		aG = b3
		aH = oq
		aI = g
		aJ = c
		aK = f
		goto h
	}
	os = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < os {
		goto b1
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ot
	if ot != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
b1:
	ou = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ou {
		goto b2
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ov
	if ov != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b2:
	ow = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ow {
		goto b3
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ox
	if ox != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b3:
	oy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < oy {
		goto b4
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = oz
	if oz != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b4:
	Dz = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[37])))
	dD = Fn5484(m, DA)
	a = m.M
	if dD == 0 {
		d = 1
		e = 142
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dD
	z = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if z == 0 {
		gE = 142
		gF = dD
		goto y
	}
	oA = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < oA {
		goto b5
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = oB
	if oB != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
b5:
	oC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < oC {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = oC + 1
eW:
	hH = 142
	l = Fn5490(m, z)
	a = m.M
	if l == 0 {
		oD = 0
		O = hH
		P = z
		Q = oD
		R = z
		S = oD
		goto d
	}
	oE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < oE {
		goto b6
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = oF
	if oF != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
b6:
	q = Fn5491(m, l)
	a = m.M
	if q == 0 {
		oG = 0
		O = hH
		P = z
		Q = l
		R = oG
		S = oG
		goto d
	}
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[84])))
	DB = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[70])))
	oJ = 0
	j = Fn5492(m, q, l, oI, oI, DB, oJ)
	a = m.M
	if j == oJ {
		J = hH
		K = z
		L = l
		N = q
		goto c
	}
	if l == z {
		goto eX
	}
	oK = 0
	DC = m.G1
	DD = m.Env.PyDict_SetItemString(m, j, DC+104136, z)
	a = m.M
	if !(oK <= DD) {
		aF = 142
		aG = j
		aH = oK
		aI = z
		aJ = l
		aK = q
		goto h
	}
eX:
	oL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < oL {
		goto b7
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = oM
	if oM != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
b7:
	fS = 143
	bz = m.Env.PyDict_New(m)
	a = m.M
	if bz == 0 {
		d4 = fS
		d5 = j
		d6 = l
		d7 = q
		goto v
	}
	oN = 0
	oO = m.G1
	DE = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[67])))
	DF = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[85])))
	DG = m.Env.PyDict_SetItem(m, bz, DE, DF)
	a = m.M
	if DG < oN {
		vV = oN
		goto bB
	}
	fT = 0
	ey = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[86])))
	DI = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[70])))
	DJ = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[1])))
	DK = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[87])))
	b4 = Fn5488(m, ey+734928, fT, DH, fT, DI, DJ, DK)
	a = m.M
	if b4 == fT {
		vV = fT
		goto bB
	}
	DL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+76)) = bz
	ez = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ez {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ez + 1
	if ez == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ez
	if ez != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
X:
	oP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oP
	DM = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
	b5 = Fn5487(m, DN, b+52, -2147483647)
	a = m.M
	oQ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < oQ {
		goto b8
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = oR
	if oR != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
b8:
	if b5 == 0 {
		gr = fS
		gs = j
		gt = l
		gu = q
		gv = oP
		goto A
	}
	DO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	DP = m.G9
	DQ = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[89])))
	if DO != DP {
		goto eY
	}
	DR = m.Env.PyDict_SetItem(m, j, oS, b5)
	a = m.M
	oT = DR
eZ:
	if oT < 0 {
		an = fS
		ao = j
		ap = b5
		aq = l
		ar = q
		goto g
	}
	oU = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < oU {
		goto b9
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = oV
	if oV != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
b9:
	hI = 0
	oW = 175
	DT = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(DT)+uint32(_consts[15])))
	b6 = Fn5484(m, DU)
	a = m.M
	if b6 == hI {
		gr = oW
		gs = j
		gt = l
		gu = q
		gv = hI
		goto A
	}
	bA = m.Env.PyDict_New(m)
	a = m.M
	if bA != 0 {
		goto e0
	}
	oX = 0
	gw = 174
	gx = j
	gy = oX
	gz = l
	gA = oX
	gB = b6
	gC = q
	gD = hI
	goto z
eY:
	DS = m.Env.PyObject_SetItem(m, j, oS, b5)
	a = m.M
	oT = DS
	goto eZ
e0:
	oY = 0
	oZ = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[67])))
	DW = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[68])))
	DX = m.Env.PyDict_SetItem(m, bA, DV, DW)
	a = m.M
	if DX < oY {
		vU = oY
		goto bC
	}
	fU = 0
	eA = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[90])))
	DZ = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[70])))
	D0 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[1])))
	D1 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[91])))
	b7 = Fn5488(m, eA+734944, fU, DY, fU, DZ, D0, D1)
	a = m.M
	if b7 == fU {
		vU = fU
		goto bC
	}
	D2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+76)) = bA
	eB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eB {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eB + 1
	if eB == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eB
	if eB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b7
	eC = Fn5487(m, b6, b+52, -2147483647)
	a = m.M
	o0 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < o0 {
		goto ca
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = o1
	if o1 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
ca:
	o2 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < o2 {
		goto cb
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = o3
	if o3 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
cb:
	if eC == 0 {
		d4 = oW
		d5 = j
		d6 = l
		d7 = q
		goto v
	}
	o4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o4
	D3 = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eC
	b8 = Fn5487(m, D4, b+52, -2147483647)
	a = m.M
	o5 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < o5 {
		goto cc
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = o6
	if o6 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
cc:
	if b8 == 0 {
		gr = 174
		gs = j
		gt = l
		gu = q
		gv = o4
		goto A
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D6 = m.G9
	D7 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(D7)+uint32(_consts[92])))
	if D5 != D6 {
		goto e1
	}
	D8 = m.Env.PyDict_SetItem(m, j, o7, b8)
	a = m.M
	o8 = D8
e2:
	if 0 <= o8 {
		goto e3
	}
	an = 174
	ao = j
	ap = b8
	aq = l
	ar = q
	goto g
e1:
	D9 = m.Env.PyObject_SetItem(m, j, o7, b8)
	a = m.M
	o8 = D9
	goto e2
e3:
	o9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < o9 {
		goto cd
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = pa
	if pa != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cd:
	pb = 142
	Ea = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[84])))
	b9 = Fn5493(m, q, Eb, l, j)
	a = m.M
	if b9 == 0 {
		d4 = pb
		d5 = j
		d6 = l
		d7 = q
		goto v
	}
	Ec = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	pc = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[1])))
	Ee = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[84])))
	Ef = m.Env.PyDict_SetItem(m, Ed, Ee, b9)
	a = m.M
	if Ef < 0 {
		an = pb
		ao = j
		ap = b9
		aq = l
		ar = q
		goto g
	}
	pd = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < pd {
		goto ce
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = pe
	if pe != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ce:
	pf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < pf {
		goto cf
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = pg
	if pg != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cf:
	ph = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ph {
		goto cg
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = pi
	if pi != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cg:
	pj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < pj {
		goto ch
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = pk
	if pk != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ch:
	Eg = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[42])))
	ca = Fn5484(m, Eh)
	a = m.M
	if ca == 0 {
		d = 1
		e = 180
		goto a
	}
	pl = 0
	pm = 180
	Ei = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[84])))
	dE = Fn5484(m, Ej)
	a = m.M
	if dE == pl {
		it = pm
		iu = ca
		iv = pl
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ca
	A = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if A == 0 {
		dF = 0
		bi = pm
		bj = dF
		bk = ca
		bl = dF
		bm = dF
		bn = dE
		bo = dF
		bp = dF
		bq = dF
		goto q
	}
	pn = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < pn {
		goto ci
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = po
	if po != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ci:
	pp = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < pp {
		goto cj
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = pq
	if pq != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
cj:
	pr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < pr {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = pr + 1
e4:
	fV = 180
	u = Fn5490(m, A)
	a = m.M
	if u == 0 {
		dG = 0
		i2 = fV
		i3 = A
		i4 = dG
		i5 = dG
		i6 = dG
		i7 = A
		i8 = dG
		i9 = dG
		ja = dG
		goto au
	}
	ps = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ps {
		goto ck
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = pt
	if pt != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ck:
	pu = 0
	U = Fn5491(m, u)
	a = m.M
	if U == 0 {
		cb = 0
		av = fV
		ae = A
		aw = cb
		ax = cb
		ay = u
		az = cb
		aA = cb
		aB = cb
		aC = cb
		aD = pu
		aE = cb
		goto i
	}
	hJ = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[93])))
	Ek = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[70])))
	El = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[94])))
	w = Fn5492(m, U, u, pv, pv, Ek, El)
	a = m.M
	if w == 0 {
		gr = fV
		gs = A
		gt = u
		gu = U
		gv = pu
		goto A
	}
	if u == A {
		goto e5
	}
	Em = m.G1
	En = m.Env.PyDict_SetItemString(m, w, Em+104136, A)
	a = m.M
	if En < 0 {
		an = fV
		ao = A
		ap = w
		aq = u
		ar = U
		goto g
	}
e5:
	pw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < pw {
		goto cl
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = px
	if px != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cl:
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL == 0 {
		O = 187
		P = w
		Q = u
		R = U
		S = 0
		goto d
	}
	py = 0
	hK = 187
	pz = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[58])))
	Ep = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[59])))
	Eq = m.Env.PyDict_SetItem(m, aL, Eo, Ep)
	a = m.M
	if Eq < py {
		aW = hK
		aX = aL
		aY = w
		aZ = u
		a0 = U
		a1 = py
		goto k
	}
	pA = 0
	pB = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[67])))
	Es = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[93])))
	Et = m.Env.PyDict_SetItem(m, aL, Er, Es)
	a = m.M
	if Et < pA {
		aW = hK
		aX = aL
		aY = w
		aZ = u
		a0 = U
		a1 = pA
		goto k
	}
	eD = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[95])))
	pC = 0
	Ev = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[70])))
	Ew = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[1])))
	Ex = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[96])))
	bB = Fn5488(m, eD+734960, 10, Eu, pC, Ev, Ew, Ex)
	a = m.M
	if bB == pC {
		an = hK
		ao = aL
		ap = w
		aq = u
		ar = U
		goto g
	}
	Ey = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+76)) = aL
	eE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eE {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eE + 1
	if eE == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eE
	if eE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
Z:
	cc = Fn5494(m, bB)
	a = m.M
	if cc == 0 {
		O = 187
		P = w
		Q = u
		R = U
		S = bB
		goto d
	}
	pD = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < pD {
		goto cm
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = pE
	if pE != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cm:
	Ez = *(*int32)(unsafe.Add(a, uint32(w)+4))
	EA = m.G9
	EB = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[97])))
	if Ez != EA {
		goto e6
	}
	EC = m.Env.PyDict_SetItem(m, w, pF, cc)
	a = m.M
	pG = EC
e7:
	pH = 0
	if pH <= pG {
		goto e8
	}
	aF = 187
	aG = cc
	aH = pH
	aI = w
	aJ = u
	aK = U
	goto h
e6:
	ED = m.Env.PyObject_SetItem(m, w, pF, cc)
	a = m.M
	pG = ED
	goto e7
e8:
	pI = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < pI {
		goto cn
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = pJ
	if pJ != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
cn:
	EE = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[93])))
	cd = Fn5493(m, U, EF, u, w)
	a = m.M
	if cd == 0 {
		O = 180
		P = w
		Q = u
		R = U
		S = 0
		goto d
	}
	EG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	pK = 0
	pL = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[1])))
	EI = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[93])))
	EJ = m.Env.PyDict_SetItem(m, EH, EI, cd)
	a = m.M
	if !(pK <= EJ) {
		aF = 180
		aG = cd
		aH = pK
		aI = w
		aJ = u
		aK = U
		goto h
	}
	pM = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < pM {
		goto co
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = pN
	if pN != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
co:
	pO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < pO {
		goto cp
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = pP
	if pP != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cp:
	pQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < pQ {
		goto cq
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = pR
	if pR != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cq:
	pS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < pS {
		goto cr
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = pT
	if pT != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
cr:
	EK = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[93])))
	dH = Fn5484(m, EL)
	a = m.M
	if dH == 0 {
		d = 1
		e = 203
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dH
	pU = 203
	B = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if B == 0 {
		eh = pU
		ei = dH
		ej = 0
		goto t
	}
	pV = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < pV {
		goto cs
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = pW
	if pW != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
cs:
	pX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < pX {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = pX + 1
e9:
	k = Fn5490(m, B)
	a = m.M
	if k == 0 {
		dI = 0
		bi = pU
		bj = dI
		bk = B
		bl = dI
		bm = dI
		bn = B
		bo = dI
		bp = dI
		bq = dI
		goto q
	}
	pY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < pY {
		goto ct
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = pZ
	if pZ != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ct:
	p0 = 203
	o = Fn5491(m, k)
	a = m.M
	if o == 0 {
		iq = p0
		ir = k
		is = B
		goto U
	}
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[98])))
	EM = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[70])))
	p3 = 0
	h = Fn5492(m, o, k, p2, p2, EM, p3)
	a = m.M
	if h == p3 {
		J = p0
		K = k
		L = o
		N = B
		goto c
	}
	if k == B {
		goto fa
	}
	p4 = 0
	EN = m.G1
	EO = m.Env.PyDict_SetItemString(m, h, EN+104136, B)
	a = m.M
	if !(p4 <= EO) {
		aF = 203
		aG = h
		aH = p4
		aI = k
		aJ = o
		aK = B
		goto h
	}
fa:
	p5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < p5 {
		goto cu
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = p6
	if p6 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cu:
	dJ = 204
	aM = m.Env.PyDict_New(m)
	a = m.M
	if aM == 0 {
		f9 = dJ
		goto C
	}
	p7 = 0
	p8 = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[58])))
	EQ = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[59])))
	ER = m.Env.PyDict_SetItem(m, aM, EP, EQ)
	a = m.M
	if ER < p7 {
		aW = dJ
		aX = h
		aY = k
		aZ = o
		a0 = aM
		a1 = p7
		goto k
	}
	p9 = 0
	qa = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[67])))
	ET = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[98])))
	EU = m.Env.PyDict_SetItem(m, aM, ES, ET)
	a = m.M
	if EU < p9 {
		aW = dJ
		aX = h
		aY = k
		aZ = o
		a0 = aM
		a1 = p9
		goto k
	}
	hL = 0
	eF = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[99])))
	EW = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[70])))
	EX = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[1])))
	EY = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[100])))
	bC = Fn5488(m, eF+734976, 10, EV, hL, EW, EX, EY)
	a = m.M
	if bC == hL {
		aW = dJ
		aX = h
		aY = k
		aZ = o
		a0 = aM
		a1 = hL
		goto k
	}
	EZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+76)) = aM
	eG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = eG + 1
	if eG == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = eG
	if eG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aa:
	ce = Fn5494(m, bC)
	a = m.M
	if ce == 0 {
		fW = 0
		vw = dJ
		vx = fW
		vy = fW
		vz = fW
		vA = bC
		vB = fW
		goto bL
	}
	qb = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < qb {
		goto cv
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = qc
	if qc != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cv:
	E0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E1 = m.G9
	E2 = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(E2)+uint32(_consts[97])))
	if E0 != E1 {
		goto fb
	}
	E3 = m.Env.PyDict_SetItem(m, h, qd, ce)
	a = m.M
	qe = E3
fc:
	if qe < 0 {
		an = dJ
		ao = h
		ap = k
		aq = o
		ar = ce
		goto g
	}
	qf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < qf {
		goto cw
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = qg
	if qg != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
cw:
	hM = 0
	eH = 221
	E5 = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[15])))
	cf = Fn5484(m, E6)
	a = m.M
	if cf == hM {
		vF = eH
		vG = h
		vH = k
		vI = o
		vJ = hM
		goto bD
	}
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 != 0 {
		goto fd
	}
	hN = 0
	gb = eH
	gc = h
	gd = hN
	ge = k
	gf = o
	gg = hN
	gh = hN
	gi = cf
	gj = hM
	goto R
fb:
	E4 = m.Env.PyObject_SetItem(m, h, qd, ce)
	a = m.M
	qe = E4
	goto fc
fd:
	qh = 0
	qi = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[101])))
	E8 = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[102])))
	E9 = m.Env.PyDict_SetItem(m, a8, E7, E8)
	a = m.M
	if E9 < qh {
		f7 = qh
		goto D
	}
	qj = 0
	qk = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[103])))
	Fb = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[104])))
	Fc = m.Env.PyDict_SetItem(m, a8, Fa, Fb)
	a = m.M
	if Fc < qj {
		f7 = qj
		goto D
	}
	ql = 0
	qm = m.G1
	Fd = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[67])))
	Fe = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[105])))
	Ff = m.Env.PyDict_SetItem(m, a8, Fd, Fe)
	a = m.M
	if Ff < ql {
		f7 = ql
		goto D
	}
	hO = 0
	eI = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[106])))
	Fh = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[70])))
	Fi = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[1])))
	Fj = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[107])))
	cg = Fn5488(m, eI+734992, 8, Fg, hO, Fh, Fi, Fj)
	a = m.M
	if cg == hO {
		f7 = hO
		goto D
	}
	Fk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+76)) = a8
	eJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eJ + 1
	if eJ == 1073741823 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eJ
	if eJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg
	ch = Fn5487(m, cf, b+52, -2147483647)
	a = m.M
	qn = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < qn {
		goto cx
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = qo
	if qo != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
cx:
	qp = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < qp {
		goto cy
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = qq
	if qq != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
cy:
	if ch == 0 {
		f9 = eH
		goto C
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fm = m.G9
	Fn = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(Fn)+uint32(_consts[108])))
	if Fl != Fm {
		goto fe
	}
	Fo = m.Env.PyDict_SetItem(m, h, qr, ch)
	a = m.M
	qs = Fo
ff:
	if qs < 0 {
		an = eH
		ao = h
		ap = k
		aq = o
		ar = ch
		goto g
	}
	qt = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < qt {
		goto cz
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = qu
	if qu != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cz:
	qv = 0
	eK = 231
	Fq = m.G1
	Fr = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[15])))
	ci = Fn5484(m, Fr)
	a = m.M
	if ci != 0 {
		goto fg
	}
	ik = eK
	il = h
	im = k
	in = o
	io = 0
	ip = qv
	goto bv
fe:
	Fp = m.Env.PyObject_SetItem(m, h, qr, ch)
	a = m.M
	qs = Fp
	goto ff
fg:
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		ik = eK
		il = h
		im = k
		in = o
		io = ci
		ip = qv
		goto bv
	}
	qw = 0
	qx = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[109])))
	Ft = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[79])))
	Fu = m.Env.PyDict_SetItem(m, a9, Fs, Ft)
	a = m.M
	if Fu < qw {
		f6 = qw
		goto E
	}
	qy = 0
	qz = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[110])))
	Fw = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[79])))
	Fx = m.Env.PyDict_SetItem(m, a9, Fv, Fw)
	a = m.M
	if Fx < qy {
		f6 = qy
		goto E
	}
	qA = 0
	qB = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[67])))
	Fz = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[111])))
	FA = m.Env.PyDict_SetItem(m, a9, Fy, Fz)
	a = m.M
	if FA < qA {
		f6 = qA
		goto E
	}
	hP = 0
	eL = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[112])))
	FC = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[70])))
	FD = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[1])))
	FE = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[113])))
	cj = Fn5488(m, eL+735008, 8, FB, hP, FC, FD, FE)
	a = m.M
	if cj == hP {
		f6 = hP
		goto E
	}
	FF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+76)) = a9
	eM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eM {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eM + 1
	if eM == 1073741823 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eM
	if eM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	ck = Fn5487(m, ci, b+52, -2147483647)
	a = m.M
	qC = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < qC {
		goto cA
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = qD
	if qD != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
cA:
	qE = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < qE {
		goto cB
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = qF
	if qF != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
cB:
	if ck == 0 {
		f9 = eK
		goto C
	}
	FG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	FH = m.G9
	FI = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[114])))
	if FG != FH {
		goto fh
	}
	FJ = m.Env.PyDict_SetItem(m, h, qG, ck)
	a = m.M
	qH = FJ
fi:
	if qH < 0 {
		an = eK
		ao = h
		ap = k
		aq = o
		ar = ck
		goto g
	}
	qI = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < qI {
		goto cC
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = qJ
	if qJ != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
cC:
	qK = 203
	FL = m.G1
	FM = *(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[98])))
	cl = Fn5493(m, o, FM, k, h)
	a = m.M
	if cl == 0 {
		f9 = qK
		goto C
	}
	FN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
	a = m.M
	qL = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[1])))
	FP = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[98])))
	FQ = m.Env.PyDict_SetItem(m, FO, FP, cl)
	a = m.M
	if FQ < 0 {
		an = qK
		ao = h
		ap = k
		aq = o
		ar = cl
		goto g
	}
	qM = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < qM {
		goto cD
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = qN
	if qN != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
cD:
	qO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < qO {
		goto cE
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = qP
	if qP != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
cE:
	qQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < qQ {
		goto cF
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = qR
	if qR != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
cF:
	qS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < qS {
		goto cG
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = qT
	if qT != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cG:
	FR = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(FR)+uint32(_consts[43])))
	cm = Fn5484(m, FS)
	a = m.M
	if cm != 0 {
		goto fj
	}
	d = 1
	e = 242
	goto a
fh:
	FK = m.Env.PyObject_SetItem(m, h, qG, ck)
	a = m.M
	qH = FK
	goto fi
fj:
	qU = 242
	hQ = 0
	FT = m.G1
	FU = *(*int32)(unsafe.Add(a, uint32(FT)+uint32(_consts[93])))
	dK = Fn5484(m, FU)
	a = m.M
	if dK == hQ {
		iq = qU
		ir = cm
		is = hQ
		goto U
	}
	cn = Fn5486(m, cm, dK)
	a = m.M
	if cn == 0 {
		J = qU
		K = cm
		L = dK
		N = hQ
		goto c
	}
	qV = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < qV {
		goto cH
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = qW
	if qW != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cH:
	qX = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < qX {
		goto cI
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = qY
	if qY != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
cI:
	hR = 0
	qZ = 242
	FV = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(FV)+uint32(_consts[84])))
	dL = Fn5484(m, FW)
	a = m.M
	if dL == hR {
		wJ = qZ
		wK = cn
		wL = hR
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	C = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if C == 0 {
		fX = 0
		vn = qZ
		vo = cn
		vp = fX
		vq = dL
		vr = fX
		vs = fX
		vt = hR
		vu = fX
		goto bM
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < q0 {
		goto cJ
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = q1
	if q1 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cJ:
	q2 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < q2 {
		goto cK
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = q3
	if q3 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
cK:
	q4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < q4 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = q4 + 1
fk:
	n = Fn5490(m, C)
	a = m.M
	if n == 0 {
		q5 = 0
		O = 242
		P = C
		Q = C
		R = q5
		S = q5
		goto d
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < q6 {
		goto cL
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = q7
	if q7 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cL:
	q8 = 0
	r = Fn5491(m, n)
	a = m.M
	if r == 0 {
		fY = 0
		w8 = 242
		w9 = n
		xa = fY
		xb = C
		xc = fY
		xd = fY
		xe = fY
		xf = q8
		goto aG
	}
	hS = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[115])))
	FX = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[70])))
	FY = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[116])))
	i = Fn5492(m, r, n, q9, q9, FX, FY)
	a = m.M
	if i == 0 {
		vF = 242
		vG = n
		vH = C
		vI = r
		vJ = q8
		goto bD
	}
	if n == C {
		goto fl
	}
	ra = 0
	FZ = m.G1
	F0 = m.Env.PyDict_SetItemString(m, i, FZ+104136, C)
	a = m.M
	if !(ra <= F0) {
		bK = 242
		bL = C
		bM = ra
		goto p
	}
fl:
	rb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < rb {
		goto cM
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = rc
	if rc != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cM:
	dM = 249
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		d4 = dM
		d5 = n
		d6 = r
		d7 = i
		goto v
	}
	rd = 0
	re = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[58])))
	F2 = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[59])))
	F3 = m.Env.PyDict_SetItem(m, aN, F1, F2)
	a = m.M
	if F3 < rd {
		bK = dM
		bL = aN
		bM = rd
		goto p
	}
	rf = 0
	rg = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[67])))
	F5 = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[115])))
	F6 = m.Env.PyDict_SetItem(m, aN, F4, F5)
	a = m.M
	if F6 < rf {
		bK = dM
		bL = aN
		bM = rf
		goto p
	}
	hT = 0
	eN = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[117])))
	F8 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[70])))
	F9 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[1])))
	Ga = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[118])))
	bD = Fn5488(m, eN+735024, 10, F7, hT, F8, F9, Ga)
	a = m.M
	if bD == hT {
		bK = dM
		bL = aN
		bM = hT
		goto p
	}
	Gb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = aN
	eO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eO {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eO + 1
	if eO == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eO
	if eO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ad:
	co = Fn5494(m, bD)
	a = m.M
	if co == 0 {
		v1 = dM
		v2 = n
		v3 = 0
		v4 = r
		v5 = bD
		v6 = i
		goto bz
	}
	rh = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < rh {
		goto cN
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ri
	if ri != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cN:
	Gc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Gd = m.G9
	Ge = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[97])))
	if Gc != Gd {
		goto fm
	}
	Gf = m.Env.PyDict_SetItem(m, i, rj, co)
	a = m.M
	rk = Gf
fn:
	if rk < 0 {
		an = dM
		ao = n
		ap = co
		aq = r
		ar = i
		goto g
	}
	rl = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < rl {
		goto cO
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = rm
	if rm != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cO:
	hU = 0
	eP = 266
	Gh = m.G1
	Gi = *(*int32)(unsafe.Add(a, uint32(Gh)+uint32(_consts[15])))
	cp = Fn5484(m, Gi)
	a = m.M
	if cp == hU {
		vi = eP
		vj = n
		vk = r
		vl = i
		vm = hU
		goto bN
	}
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE != 0 {
		goto fo
	}
	hV = 0
	d8 = eP
	d9 = n
	ea = hV
	eb = r
	ec = hV
	ed = cp
	ee = i
	ef = hV
	eg = hU
	goto u
fm:
	Gg = m.Env.PyObject_SetItem(m, i, rj, co)
	a = m.M
	rk = Gg
	goto fn
fo:
	rn = 0
	ro = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[67])))
	Gk = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[93])))
	Gl = m.Env.PyDict_SetItem(m, bE, Gj, Gk)
	a = m.M
	if Gl < rn {
		vg = rn
		goto bO
	}
	hW = 0
	eQ = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[119])))
	Gn = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[70])))
	Go = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[1])))
	Gp = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[120])))
	cq = Fn5488(m, eQ+735040, 8, Gm, hW, Gn, Go, Gp)
	a = m.M
	if cq == hW {
		vg = hW
		goto bO
	}
	Gq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+76)) = bE
	eR = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eR + 1
	if eR == 1073741823 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eR
	if eR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cq
	cr = Fn5487(m, cp, b+52, -2147483647)
	a = m.M
	rp = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < rp {
		goto cP
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = rq
	if rq != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cP:
	rr = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < rr {
		goto cQ
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = rs
	if rs != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cQ:
	if cr == 0 {
		d4 = eP
		d5 = n
		d6 = r
		d7 = i
		goto v
	}
	Gr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Gs = m.G9
	Gt = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(Gt)+uint32(_consts[121])))
	if Gr != Gs {
		goto fp
	}
	Gu = m.Env.PyDict_SetItem(m, i, rt, cr)
	a = m.M
	ru = Gu
fq:
	if ru < 0 {
		an = eP
		ao = n
		ap = cr
		aq = r
		ar = i
		goto g
	}
	rv = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < rv {
		goto cR
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = rw
	if rw != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
cR:
	dN = 270
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		d4 = dN
		d5 = n
		d6 = r
		d7 = i
		goto v
	}
	rx = 0
	ry = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[122])))
	Gx = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[123])))
	Gy = m.Env.PyDict_SetItem(m, ak, Gw, Gx)
	a = m.M
	if Gy < rx {
		bK = dN
		bL = ak
		bM = rx
		goto p
	}
	rz = 0
	rA = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[124])))
	GA = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[125])))
	GB = m.Env.PyDict_SetItem(m, ak, Gz, GA)
	a = m.M
	if GB < rz {
		bK = dN
		bL = ak
		bM = rz
		goto p
	}
	rB = 0
	rC = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[67])))
	GD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[105])))
	GE = m.Env.PyDict_SetItem(m, ak, GC, GD)
	a = m.M
	if GE < rB {
		bK = dN
		bL = ak
		bM = rB
		goto p
	}
	hX = 0
	eS = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[126])))
	GG = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[70])))
	GH = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[1])))
	GI = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[127])))
	ba = Fn5488(m, eS+735056, 8, GF, hX, GG, GH, GI)
	a = m.M
	if ba == hX {
		bK = dN
		bL = ak
		bM = hX
		goto p
	}
	GJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	GK = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(ba)+64)) = hY
	rD = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < rD {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = rD + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(ba)+76)) = ak
	eT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eT {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eT + 1
	if eT == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eT
	if eT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
af:
	GL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	GM = m.G9
	GN = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[129])))
	if GL != GM {
		goto fs
	}
	GO = m.Env.PyDict_SetItem(m, i, rE, ba)
	a = m.M
	rF = GO
ft:
	rG = 0
	if rG <= rF {
		goto fu
	}
	rH = 0
	cJ = dN
	cK = n
	cL = rH
	cM = rG
	cN = r
	cO = rH
	cP = ba
	cQ = i
	goto r
fp:
	Gv = m.Env.PyObject_SetItem(m, i, rt, cr)
	a = m.M
	ru = Gv
	goto fq
fs:
	GP = m.Env.PyObject_SetItem(m, i, rE, ba)
	a = m.M
	rF = GP
	goto ft
fu:
	rI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < rI {
		goto cS
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = rJ
	if rJ != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
cS:
	GQ = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[115])))
	cs = Fn5493(m, r, GR, n, i)
	a = m.M
	if cs == 0 {
		vW = 242
		vX = n
		vY = 0
		vZ = r
		v0 = i
		goto bA
	}
	GS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	rK = 0
	rL = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[1])))
	GU = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[115])))
	GV = m.Env.PyDict_SetItem(m, GT, GU, cs)
	a = m.M
	if !(rK <= GV) {
		rM = 0
		cJ = 242
		cK = n
		cL = rM
		cM = rK
		cN = r
		cO = rM
		cP = cs
		cQ = i
		goto r
	}
	rN = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < rN {
		goto cT
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = rO
	if rO != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cT:
	rP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < rP {
		goto cU
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = rQ
	if rQ != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cU:
	rR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < rR {
		goto cV
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = rS
	if rS != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cV:
	rT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < rT {
		goto cW
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = rU
	if rU != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cW:
	GW = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[44])))
	ct = Fn5484(m, GX)
	a = m.M
	if ct == 0 {
		d = 1
		e = 286
		goto a
	}
	rV = 0
	rW = 286
	GY = m.G1
	GZ = *(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[54])))
	dO = Fn5484(m, GZ)
	a = m.M
	if dO == 0 {
		fZ = 0
		xD = rW
		xE = ct
		xF = fZ
		xG = fZ
		xH = fZ
		xI = fZ
		xJ = rV
		goto el
	}
	cu = Fn5486(m, ct, dO)
	a = m.M
	if cu == 0 {
		f0 = 0
		vn = rW
		vo = ct
		vp = f0
		vq = dO
		vr = f0
		vs = f0
		vt = f0
		vu = rV
		goto bM
	}
	rX = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < rX {
		goto cX
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = rY
	if rY != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cX:
	rZ = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < rZ {
		goto cY
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = r0
	if r0 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
cY:
	G4 = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[84])))
	dP = Fn5484(m, Ha)
	a = m.M
	if dP == 0 {
		gE = 286
		gF = cu
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cu
	D = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if D == 0 {
		hZ = 0
		gk = 286
		gl = hZ
		gm = dP
		gn = hZ
		gp = hZ
		gq = cu
		goto B
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < r1 {
		goto cZ
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = r2
	if r2 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cZ:
	r3 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < r3 {
		goto c0
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = r4
	if r4 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
c0:
	r5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < r5 {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = r5 + 1
fv:
	f1 = 286
	x = Fn5490(m, D)
	a = m.M
	if x == 0 {
		bF = 0
		av = f1
		ae = D
		aw = bF
		ax = bF
		ay = D
		az = bF
		aA = bF
		aB = bF
		aC = bF
		aD = bF
		aE = bF
		goto i
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < r6 {
		goto c1
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = r7
	if r7 != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
c1:
	r8 = 0
	X = Fn5491(m, x)
	a = m.M
	if X == 0 {
		f2 = 0
		wB = f1
		wC = D
		wD = f2
		wE = f2
		wF = f2
		wG = x
		wH = f2
		wI = r8
		goto be
	}
	h0 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[130])))
	Hb = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[70])))
	Hc = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[131])))
	s = Fn5492(m, X, x, r9, r9, Hb, Hc)
	a = m.M
	if s == 0 {
		vi = f1
		vj = D
		vk = X
		vl = x
		vm = r8
		goto bN
	}
	if x == D {
		goto fw
	}
	sa = 0
	Hd = m.G1
	He = m.Env.PyDict_SetItemString(m, s, Hd+104136, D)
	a = m.M
	if !(sa <= He) {
		sb = 0
		cJ = f1
		cK = D
		cL = sb
		cM = sa
		cN = X
		cO = sb
		cP = s
		cQ = x
		goto r
	}
fw:
	sc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < sc {
		goto c2
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = sd
	if sd != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
c2:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		ih = 293
		ii = 0
		goto W
	}
	se = 0
	h1 = 293
	sf = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[58])))
	Hg = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[59])))
	Hh = m.Env.PyDict_SetItem(m, aO, Hf, Hg)
	a = m.M
	if Hh < se {
		d1 = h1
		d2 = aO
		d3 = se
		goto w
	}
	sg = 0
	sh = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[67])))
	Hj = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[130])))
	Hk = m.Env.PyDict_SetItem(m, aO, Hi, Hj)
	a = m.M
	if Hk < sg {
		d1 = h1
		d2 = aO
		d3 = sg
		goto w
	}
	eU = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[132])))
	si = 0
	Hm = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[70])))
	Hn = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[1])))
	Ho = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[133])))
	bG = Fn5488(m, eU+735072, 10, Hl, si, Hm, Hn, Ho)
	a = m.M
	if bG == si {
		vd = h1
		ve = aO
		goto bP
	}
	Hp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+76)) = aO
	eV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eV {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eV + 1
	if eV == 1073741823 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eV
	if eV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ag:
	cv = Fn5494(m, bG)
	a = m.M
	if cv == 0 {
		aQ = 293
		aR = bG
		aS = X
		aT = s
		aU = x
		aV = 0
		goto l
	}
	sj = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < sj {
		goto c3
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = sk
	if sk != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
c3:
	Hq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Hr = m.G9
	Hs = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[97])))
	if Hq != Hr {
		goto fx
	}
	Ht = m.Env.PyDict_SetItem(m, s, sl, cv)
	a = m.M
	sm = Ht
fy:
	sn = 0
	if sn <= sm {
		goto fz
	}
	iA = 293
	iB = cv
	iC = sn
	iD = X
	iE = 0
	iF = s
	iG = x
	goto S
fx:
	Hu = m.Env.PyObject_SetItem(m, s, sl, cv)
	a = m.M
	sm = Hu
	goto fy
fz:
	so = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < so {
		goto c4
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = sp
	if sp != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
c4:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		ih = 308
		ii = 0
		goto W
	}
	sq = 0
	eW = 308
	sr = m.G1
	Hv = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[134])))
	Hw = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[102])))
	Hx = m.Env.PyDict_SetItem(m, Y, Hv, Hw)
	a = m.M
	if Hx < sq {
		d1 = eW
		d2 = Y
		d3 = sq
		goto w
	}
	ss = 0
	st = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[135])))
	Hz = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[136])))
	HA = m.Env.PyDict_SetItem(m, Y, Hy, Hz)
	a = m.M
	if HA < ss {
		d1 = eW
		d2 = Y
		d3 = ss
		goto w
	}
	su = 0
	sv = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[137])))
	HC = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[79])))
	HD = m.Env.PyDict_SetItem(m, Y, HB, HC)
	a = m.M
	if HD < su {
		d1 = eW
		d2 = Y
		d3 = su
		goto w
	}
	sw = 0
	sx = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[67])))
	HF = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[105])))
	HG = m.Env.PyDict_SetItem(m, Y, HE, HF)
	a = m.M
	if HG < sw {
		d1 = eW
		d2 = Y
		d3 = sw
		goto w
	}
	eX = m.G1
	HH = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[138])))
	sy = 0
	HI = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[70])))
	HJ = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[1])))
	HK = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[139])))
	br = Fn5488(m, eX+735088, 8, HH, sy, HI, HJ, HK)
	a = m.M
	if br == sy {
		vd = eW
		ve = Y
		goto bP
	}
	HL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+76)) = Y
	eY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eY {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = eY + 1
	if eY == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = eY
	if eY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ah:
	HM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	HN = m.G9
	HO = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[140])))
	if HM != HN {
		goto fA
	}
	HP = m.Env.PyDict_SetItem(m, s, sz, br)
	a = m.M
	sA = HP
fB:
	sB = 0
	if sB <= sA {
		goto fC
	}
	aQ = 308
	aR = br
	aS = X
	aT = s
	aU = x
	aV = sB
	goto l
fA:
	HQ = m.Env.PyObject_SetItem(m, s, sz, br)
	a = m.M
	sA = HQ
	goto fB
fC:
	sC = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < sC {
		goto c5
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = sD
	if sD != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
c5:
	HR = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[130])))
	cw = Fn5493(m, X, HS, x, s)
	a = m.M
	if cw == 0 {
		ih = 286
		ii = 0
		goto W
	}
	HT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	sE = 0
	sF = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[1])))
	HV = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[130])))
	HW = m.Env.PyDict_SetItem(m, HU, HV, cw)
	a = m.M
	if !(sE <= HW) {
		aQ = 286
		aR = cw
		aS = X
		aT = s
		aU = x
		aV = sE
		goto l
	}
	sG = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < sG {
		goto c6
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = sH
	if sH != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
c6:
	sI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < sI {
		goto c7
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = sJ
	if sJ != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
c7:
	sK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < sK {
		goto c8
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = sL
	if sL != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
c8:
	sM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < sM {
		goto c9
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = sN
	if sN != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
c9:
	HX = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[44])))
	dQ = Fn5484(m, HY)
	a = m.M
	if dQ == 0 {
		d = 1
		e = 316
		goto a
	}
	HZ = m.G37
	cx = Fn5486(m, dQ, HZ)
	a = m.M
	if cx == 0 {
		gE = 316
		gF = dQ
		goto y
	}
	sO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < sO {
		goto da
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = sP
	if sP != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
da:
	sQ = 0
	sR = 316
	H0 = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[84])))
	dR = Fn5484(m, H1)
	a = m.M
	if dR == sQ {
		it = sR
		iu = cx
		iv = sQ
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	E = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if E == 0 {
		dS = 0
		bi = sR
		bj = dS
		bk = cx
		bl = dS
		bm = dS
		bn = dR
		bo = dS
		bp = dS
		bq = dS
		goto q
	}
	sS = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < sS {
		goto db
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = sT
	if sT != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
db:
	sU = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < sU {
		goto dc
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = sV
	if sV != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
dc:
	sW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < sW {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = sW + 1
fD:
	F = Fn5490(m, E)
	a = m.M
	if F != 0 {
		goto fE
	}
	uq = 316
	ur = E
	us = E
	ut = 0
fF:
	uu = 0
	wb = uq
	wc = ur
	wd = us
	we = ut
	wf = uu
	wg = uu
	goto bx
ai:
	ie = 0
	gG = s6
	gH = V
	gI = F
	gJ = bs
	gK = aa
	gL = ie
	gM = ie
	gN = ie
	goto Q
dd:
	vb = 0
	aQ = va
	aR = H
	aS = vb
	aT = v
	aU = ab
	aV = vb
	goto l
s:
	aQ = cH
	aR = H
	aS = cI
	aT = v
	aU = ab
	aV = 0
	goto l
de:
	u9 = 0
	iU = u3
	iV = u4
	iW = u9
	iX = u5
	iY = u9
	iZ = u6
	i0 = u7
	i1 = u8
	goto O
fG:
	h8 = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[141])))
	Jm = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[70])))
	Jn = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[142])))
	Z = Fn5492(m, am, W, uv, uv, Jm, Jn)
	a = m.M
	if Z != 0 {
		goto fH
	}
	uw = 0
	aQ = 375
	aR = am
	aS = uw
	aT = I
	aU = W
	aV = uw
	goto l
fE:
	sX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < sX {
		goto df
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = sY
	if sY != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
df:
	sZ = 316
	aa = Fn5491(m, F)
	a = m.M
	if aa == 0 {
		s0 = 0
		wP = sZ
		wQ = s0
		wR = F
		wS = s0
		wT = E
		goto bb
	}
	h2 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[143])))
	H2 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[70])))
	H3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[144])))
	V = Fn5492(m, aa, F, s1, s1, H2, H3)
	a = m.M
	if V == 0 {
		s2 = 0
		gk = sZ
		gl = s2
		gm = F
		gn = s2
		gp = E
		gq = aa
		goto B
	}
	if F == E {
		goto fI
	}
	s3 = 0
	H4 = m.G1
	H5 = m.Env.PyDict_SetItemString(m, V, H4+104136, E)
	a = m.M
	if !(s3 <= H5) {
		aQ = 316
		aR = V
		aS = F
		aT = E
		aU = aa
		aV = s3
		goto l
	}
fI:
	s4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < s4 {
		goto dg
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = s5
	if s5 != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
dg:
	s6 = 323
	bs = m.Env.PyDict_New(m)
	a = m.M
	if bs == 0 {
		J = s6
		K = V
		L = F
		N = aa
		goto c
	}
	s7 = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[58])))
	H7 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[59])))
	H8 = m.Env.PyDict_SetItem(m, bs, H6, H7)
	a = m.M
	if H8 < 0 {
		goto ai
	}
	s8 = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[67])))
	Ia = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[143])))
	Ib = m.Env.PyDict_SetItem(m, bs, H9, Ia)
	a = m.M
	if Ib < 0 {
		goto ai
	}
	eZ = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[145])))
	s9 = 0
	Id = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[70])))
	Ie = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[1])))
	If = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[146])))
	bH = Fn5488(m, eZ+735104, 10, Ic, s9, Id, Ie, If)
	a = m.M
	if bH == s9 {
		goto ai
	}
	Ig = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+76)) = bs
	e0 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < e0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = e0 + 1
	if e0 == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = e0
	if e0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aj:
	cy = Fn5494(m, bH)
	a = m.M
	if cy == 0 {
		aF = 323
		aG = bH
		aH = 0
		aI = V
		aJ = F
		aK = aa
		goto h
	}
	ta = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ta {
		goto dh
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = tb
	if tb != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
dh:
	Ih = *(*int32)(unsafe.Add(a, uint32(V)+4))
	Ii = m.G9
	Ij = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[97])))
	if Ih != Ii {
		goto fJ
	}
	Ik = m.Env.PyDict_SetItem(m, V, tc, cy)
	a = m.M
	td = Ik
fK:
	te = 0
	if te <= td {
		goto fL
	}
	aQ = 323
	aR = V
	aS = F
	aT = cy
	aU = aa
	aV = te
	goto l
fJ:
	Il = m.Env.PyObject_SetItem(m, V, tc, cy)
	a = m.M
	td = Il
	goto fK
fL:
	tf = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < tf {
		goto di
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = tg
	if tg != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
di:
	th = 316
	Im = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[143])))
	cz = Fn5493(m, aa, In, F, V)
	a = m.M
	if cz == 0 {
		J = th
		K = V
		L = F
		N = aa
		goto c
	}
	Io = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cz)
	a = m.M
	ti = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[1])))
	Iq = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[143])))
	Ir = m.Env.PyDict_SetItem(m, Ip, Iq, cz)
	a = m.M
	if !(0 <= Ir) {
		h3 = 0
		gG = th
		gH = V
		gI = F
		gJ = cz
		gK = aa
		gL = h3
		gM = h3
		gN = h3
		goto Q
	}
	tj = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < tj {
		goto dj
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = tk
	if tk != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
dj:
	tl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < tl {
		goto dk
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = tm
	if tm != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
dk:
	tn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < tn {
		goto dl
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = to
	if to != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
dl:
	tp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < tp {
		goto dm
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = tq
	if tq != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
dm:
	Is = m.G1
	It = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[44])))
	cA = Fn5484(m, It)
	a = m.M
	if cA == 0 {
		d = 1
		e = 344
		goto a
	}
	tr = 0
	ts = 344
	Iu = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[56])))
	dT = Fn5484(m, Iv)
	a = m.M
	if dT == tr {
		it = ts
		iu = cA
		iv = tr
		goto T
	}
	cB = Fn5486(m, cA, dT)
	a = m.M
	if cB == 0 {
		dU = 0
		bi = ts
		bj = dU
		bk = cA
		bl = dU
		bm = dU
		bn = dT
		bo = dU
		bp = dU
		bq = dU
		goto q
	}
	tt = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < tt {
		goto dn
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = tu
	if tu != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
dn:
	tv = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < tv {
		goto do
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = tw
	if tw != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
do:
	tx = 0
	Iw = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[84])))
	dV = Fn5484(m, Ix)
	a = m.M
	if dV == 0 {
		ty = 0
		O = 344
		P = cB
		Q = tx
		R = ty
		S = ty
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cB
	G = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if G == 0 {
		O = 343
		P = cB
		Q = tx
		R = dV
		S = 0
		goto d
	}
	tz = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < tz {
		goto dp
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = tA
	if tA != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
dp:
	tB = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < tB {
		goto dq
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = tC
	if tC != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
dq:
	tD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < tD {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = tD + 1
fM:
	H = Fn5490(m, G)
	a = m.M
	if H == 0 {
		dW = 0
		bi = 343
		bj = dW
		bk = G
		bl = dW
		bm = dW
		bn = G
		bo = dW
		bp = dW
		bq = dW
		goto q
	}
	tE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < tE {
		goto dr
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = tF
	if tF != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
dr:
	h4 = 343
	ab = Fn5491(m, H)
	a = m.M
	if ab == 0 {
		tG = 0
		O = h4
		P = H
		Q = G
		R = tG
		S = tG
		goto d
	}
	h5 = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[147])))
	Iy = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[70])))
	Iz = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[148])))
	v = Fn5492(m, ab, H, tH, tH, Iy, Iz)
	a = m.M
	if v == 0 {
		O = h4
		P = H
		Q = G
		R = ab
		S = 0
		goto d
	}
	if H == G {
		goto fN
	}
	IA = m.G1
	IB = m.Env.PyDict_SetItemString(m, v, IA+104136, G)
	a = m.M
	if !(0 <= IB) {
		aQ = h4
		aR = H
		aS = G
		aT = v
		aU = ab
		aV = 0
		goto l
	}
fN:
	tI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < tI {
		goto ds
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = tJ
	if tJ != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ds:
	f3 = 352
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		va = f3
		goto dd
	}
	tK = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[58])))
	ID = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[59])))
	IE = m.Env.PyDict_SetItem(m, aP, IC, ID)
	a = m.M
	if IE < 0 {
		cH = f3
		cI = aP
		goto s
	}
	tL = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[67])))
	IG = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[147])))
	IH = m.Env.PyDict_SetItem(m, aP, IF, IG)
	a = m.M
	if IH < 0 {
		cH = f3
		cI = aP
		goto s
	}
	e1 = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[149])))
	tM = 0
	IJ = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[70])))
	IK = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[1])))
	IL = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[150])))
	bI = Fn5488(m, e1+735120, 10, II, tM, IJ, IK, IL)
	a = m.M
	if bI == tM {
		cH = f3
		cI = aP
		goto s
	}
	IM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+76)) = aP
	e2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = e2 + 1
	if e2 == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = e2
	if e2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ak:
	cC = Fn5494(m, bI)
	a = m.M
	if cC != 0 {
		goto fO
	}
	t1 = 352
	t2 = bI
	t3 = 0
fP:
	iN = t1
	iO = t2
	iP = t3
	iQ = H
	iR = 0
	iS = v
	iT = ab
	goto P
fQ:
	t4 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < t4 {
		goto dt
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = t5
	if t5 != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
dt:
	Jb = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[147])))
	cD = Fn5493(m, ab, Jc, H, v)
	a = m.M
	if cD != 0 {
		goto fR
	}
	dX = 0
	e9 = 343
	fa = dX
	fb = H
	fc = dX
	fd = dX
	fe = v
	ff = ab
	fg = dX
	fh = dX
	fi = dX
	goto aw
fO:
	tN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < tN {
		goto du
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = tO
	if tO != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
du:
	IN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	IO = m.G9
	IP = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[97])))
	if IN != IO {
		goto fS
	}
	IQ = m.Env.PyDict_SetItem(m, v, tP, cC)
	a = m.M
	tQ = IQ
fT:
	tR = 0
	if tR <= tQ {
		goto fU
	}
	aQ = 352
	aR = H
	aS = cC
	aT = v
	aU = ab
	aV = tR
	goto l
fS:
	IR = m.Env.PyObject_SetItem(m, v, tP, cC)
	a = m.M
	tQ = IR
	goto fT
fU:
	tS = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < tS {
		goto dv
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = tT
	if tT != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
dv:
	e3 = 370
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		va = e3
		goto dd
	}
	tU = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[134])))
	IT = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[102])))
	IU = m.Env.PyDict_SetItem(m, al, IS, IT)
	a = m.M
	if IU < 0 {
		cH = e3
		cI = al
		goto s
	}
	tV = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[151])))
	IW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[136])))
	IX = m.Env.PyDict_SetItem(m, al, IV, IW)
	a = m.M
	if IX < 0 {
		cH = e3
		cI = al
		goto s
	}
	tW = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[67])))
	IZ = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[105])))
	I0 = m.Env.PyDict_SetItem(m, al, IY, IZ)
	a = m.M
	if I0 < 0 {
		cH = e3
		cI = al
		goto s
	}
	e4 = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[152])))
	tX = 0
	I2 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[70])))
	I3 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[1])))
	I4 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[153])))
	bt = Fn5488(m, e4+735136, 8, I1, tX, I2, I3, I4)
	a = m.M
	if bt == tX {
		cH = e3
		cI = al
		goto s
	}
	I5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+76)) = al
	e5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e5 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = e5 + 1
	if e5 == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = e5
	if e5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
al:
	I6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	I7 = m.G9
	I8 = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[140])))
	if I6 != I7 {
		goto fV
	}
	I9 = m.Env.PyDict_SetItem(m, v, tY, bt)
	a = m.M
	tZ = I9
fW:
	t0 = 0
	if t0 <= tZ {
		goto fQ
	}
	t1 = 370
	t2 = bt
	t3 = t0
	goto fP
fV:
	Ja = m.Env.PyObject_SetItem(m, v, tY, bt)
	a = m.M
	tZ = Ja
	goto fW
fR:
	Jd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cD)
	a = m.M
	t6 = 0
	t7 = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[1])))
	Jf = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[147])))
	Jg = m.Env.PyDict_SetItem(m, Je, Jf, cD)
	a = m.M
	if !(t6 <= Jg) {
		u3 = 343
		u4 = cD
		u5 = H
		u6 = v
		u7 = ab
		u8 = t6
		goto de
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < t8 {
		goto dw
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = t9
	if t9 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
dw:
	ua = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ua {
		goto dx
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ub
	if ub != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
dx:
	uc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < uc {
		goto dy
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ud
	if ud != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
dy:
	ue = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ue {
		goto dz
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = uf
	if uf != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
dz:
	Jh = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[44])))
	dY = Fn5484(m, Ji)
	a = m.M
	if dY == 0 {
		d = 1
		e = 375
		goto a
	}
	Jj = m.G37
	cE = Fn5486(m, dY, Jj)
	a = m.M
	if cE == 0 {
		h6 = 0
		O = 375
		P = dY
		Q = h6
		R = h6
		S = h6
		goto d
	}
	ug = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < ug {
		goto dA
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = uh
	if uh != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
dA:
	Jk = m.G1
	Jl = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[84])))
	dZ = Fn5484(m, Jl)
	a = m.M
	if dZ == 0 {
		gE = 375
		gF = cE
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cE
	ui = 375
	I = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if I == 0 {
		iq = ui
		ir = dZ
		is = cE
		goto U
	}
	uj = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < uj {
		goto dB
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = uk
	if uk != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
dB:
	ul = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < ul {
		goto dC
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = um
	if um != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
dC:
	un = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < un {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = un + 1
fX:
	W = Fn5490(m, I)
	a = m.M
	if W == 0 {
		h7 = 0
		aQ = ui
		aR = I
		aS = h7
		aT = I
		aU = h7
		aV = h7
		goto l
	}
	uo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < uo {
		goto dD
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = up
	if up != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
dD:
	am = Fn5491(m, W)
	a = m.M
	if am != 0 {
		goto fG
	}
	uq = 375
	ur = I
	us = W
	ut = 0
	goto fF
fH:
	if W == I {
		goto fY
	}
	ux = 0
	Jo = m.G1
	Jp = m.Env.PyDict_SetItemString(m, Z, Jo+104136, I)
	a = m.M
	if !(ux <= Jp) {
		u3 = 375
		u4 = Z
		u5 = am
		u6 = I
		u7 = W
		u8 = ux
		goto de
	}
fY:
	uy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < uy {
		goto dE
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = uz
	if uz != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
dE:
	f4 = 382
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu == 0 {
		u2 = f4
		goto dF
	}
	uA = 0
	uB = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[58])))
	Jr = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[59])))
	Js = m.Env.PyDict_SetItem(m, bu, Jq, Jr)
	a = m.M
	if Js < uA {
		ib = uA
		goto am
	}
	uC = 0
	uD = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[67])))
	Ju = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[141])))
	Jv = m.Env.PyDict_SetItem(m, bu, Jt, Ju)
	a = m.M
	if Jv < uC {
		ib = uC
		goto am
	}
	h9 = 0
	e6 = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[154])))
	Jx = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[70])))
	Jy = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[1])))
	Jz = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[155])))
	bJ = Fn5488(m, e6+735152, 10, Jw, h9, Jx, Jy, Jz)
	a = m.M
	if bJ == h9 {
		ib = h9
		goto am
	}
	JA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+76)) = bu
	e7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < e7 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = e7 + 1
	if e7 == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = e7
	if e7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
an:
	cF = Fn5494(m, bJ)
	a = m.M
	if cF != 0 {
		goto fZ
	}
	ia = 0
	cJ = f4
	cK = Z
	cL = ia
	cM = am
	cN = bJ
	cO = ia
	cP = ia
	cQ = W
	goto r
dF:
	id = 0
	iN = u2
	iO = Z
	iP = id
	iQ = am
	iR = id
	iS = id
	iT = W
	goto P
am:
	ic = 0
	xg = f4
	xh = Z
	xi = ic
	xj = am
	xk = ic
	xl = bu
	xm = W
	xn = ic
	xo = ib
	goto aB
fZ:
	uE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < uE {
		goto dG
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = uF
	if uF != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
dG:
	JB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	JC = m.G9
	JD = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[97])))
	if JB != JC {
		goto f0
	}
	JE = m.Env.PyDict_SetItem(m, Z, uG, cF)
	a = m.M
	uH = JE
f1:
	uI = 0
	if uI <= uH {
		goto f2
	}
	uJ = 0
	cJ = f4
	cK = Z
	cL = uJ
	cM = am
	cN = uI
	cO = uJ
	cP = cF
	cQ = W
	goto r
f0:
	JF = m.Env.PyObject_SetItem(m, Z, uG, cF)
	a = m.M
	uH = JF
	goto f1
f2:
	uK = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < uK {
		goto dH
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = uL
	if uL != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
dH:
	uM = 375
	JG = m.G1
	JH = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[141])))
	cG = Fn5493(m, am, JH, W, Z)
	a = m.M
	if cG == 0 {
		u2 = uM
		goto dF
	}
	JI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
	a = m.M
	uN = 0
	uO = m.G1
	JJ = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[1])))
	JK = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[141])))
	JL = m.Env.PyDict_SetItem(m, JJ, JK, cG)
	a = m.M
	if !(uN <= JL) {
		uP = 0
		cJ = uM
		cK = Z
		cL = uP
		cM = am
		cN = uN
		cO = uP
		cP = cG
		cQ = W
		goto r
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < uQ {
		goto dI
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = uR
	if uR != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
dI:
	uS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < uS {
		goto dJ
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = uT
	if uT != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
dJ:
	uU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < uU {
		goto dK
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = uV
	if uV != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
dK:
	uW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < uW {
		goto dL
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = uX
	if uX != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
dL:
	d0 = m.Env.PyDict_New(m)
	a = m.M
	if d0 == 0 {
		goto b
	}
	uY = 0
	uZ = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[1])))
	JN = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[156])))
	JO = m.Env.PyDict_SetItem(m, JM, JN, d0)
	a = m.M
	if !(uY <= JO) {
		v8 = 1
		v9 = d0
		wa = uY
		goto by
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < u0 {
		goto o
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = u1
	if u1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
	goto o
dQ:
	JW = m.Env.PyErr_Occurred(m)
	a = m.M
	if JW != 0 {
		goto o
	}
	JX = m.G1
	JY = m.G3
	JZ = *(*int32)(unsafe.Add(a, uint32(JY)))
	m.Env.PyErr_SetString(m, JZ, JX+22663)
	a = m.M
	goto o
dS:
	yf = 0
	goto dT
}
func Fn10760(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, Bw, b, Bx, kq, By, Bz, BA, kr, ks, dz, aj, kt, ku, kv, kw int32
	var kx, ky, eE, BB, BC, BD, BE, eF, kz, eG, kA, BF, eH, BG, eI, eJ int32
	var BH, kB, eK, kC, kD, eL, kE, kF, eM, F, bz, kG, kH, eN, BI, BJ int32
	var bo, dA, a9, BK, BL, kI, kJ, BM, kK, kL, eO, bA, BN, BO, eP, dB int32
	var eQ, eR, dC, dD, eS, eT, dE, eU, BP, BQ, kM, kN, dF, BR, dG, kO int32
	var kP, BS, kQ, kR, eV, dH, kS, BT, kT, kU, kV, kW, kX, kY, kZ, k0 int32
	var k1, eW, eX, BU, BV, BW, k2, eY, BX, k3, BY, k4, bp, BZ, k5, B0 int32
	var k6, B1, k7, B2, k8, B3, k9, B4, la, bB, lb, lc, ld, le, B5, B6 int32
	var eZ, B7, B8, B9, lf, e0, lg, lh, li, lj, lk, Ca, bC, Cb, Cc, ll int32
	var Cd, bD, bE, lm, ln, lo, lp, lq, Ce, lr, Cf, Cg, Ch, Ci, Cj, ls int32
	var e1, Ck, Cl, Cm, Cn, e2, Co, Cp, lt, lu, Cq, Cr, lv, Cs, lw, Ct int32
	var lx, Cu, ly, Cv, lz, Cw, lA, Cx, lB, Cy, lC, Cz, lD, CA, lE, CB int32
	var lF, CC, lG, CD, lH, CE, lI, CF, lJ, CG, lK, v, CH, lL, lM, e3 int32
	var CI, CJ, CK, CL, bq, CM, CN, dI, lN, lO, lP, CO, CP, CQ, e4, lQ int32
	var lR, ba, CR, CS, dJ, lS, lT, lU, CT, CU, CV, e5, lV, lW, bb, CW int32
	var CX, dK, lX, lY, lZ, CY, CZ, C0, e6, l1, l2, bc, C1, C2, dL, l3 int32
	var l4, l5, C3, C4, C5, e7, l6, l7, bd, C6, C7, dM, l8, l9, ma, C8 int32
	var C9, Da, e8, mb, mc, be, Db, Dc, dN, md, me, mf, Dd, De, Df, e9 int32
	var mg, mh, bf, Dg, Dh, dO, mi, mj, mk, Di, Dj, Dk, fa, ml, mm, bg int32
	var Dl, Dm, dP, mn, mo, mp, Dn, Do, Dp, fb, mq, mr, bh, Dq, Dr, dQ int32
	var ms, mt, mu, Ds, Dt, Du, fc, mv, mw, br, bF, Dv, Dw, fd, mx, Dx int32
	var Dy, Dz, fe, my, mz, ff, DA, DB, DC, DD, DE, DF, DG, dR, DH, DI int32
	var DJ, DK, mA, DL, DM, DN, DO, fg, DP, DQ, DR, DS, DT, fh, DU, bG int32
	var DV, DW, dS, fi, fj, DX, mB, fk, dT, DY, DZ, D0, fl, mC, mD, fm int32
	var fn, mE, mF, mG, fo, D1, bH, D2, D3, dU, fp, D4, mH, fq, dV, D5 int32
	var D6, D7, fr, mI, mJ, fs, ft, mK, mL, mM, fu, D8, bI, D9, Ea, dW int32
	var fv, Eb, mN, fw, dX, Ec, Ed, Ee, fx, mO, mP, fy, fz, mQ, mR, mS int32
	var fA, Ef, bJ, Eg, Eh, dY, fB, Ei, mT, fC, dZ, Ej, Ek, El, fD, mU int32
	var mV, fE, fF, mW, mX, mY, fG, Em, bK, En, Eo, d0, fH, Ep, mZ, fI int32
	var d1, Eq, Er, Es, fJ, m0, m1, fK, fL, m2, m3, m4, fM, Et, bL, Eu int32
	var Ev, d2, fN, Ew, m5, fO, d3, Ex, Ey, Ez, fP, m6, m7, fQ, fR, m8 int32
	var m9, na, fS, EA, bM, EB, EC, d4, fT, ED, nb, fU, d5, EE, EF, EG int32
	var fV, nc, nd, fW, fX, ne, nf, ng, fY, EH, bN, EI, EJ, d6, fZ, EK int32
	var nh, f0, d7, EL, EM, EN, f1, ni, nj, f2, f3, nk, nl, nm, f4, EO int32
	var A, EP, EQ, d8, f5, ER, nn, f6, no, ES, ET, EU, f7, np, nq, f8 int32
	var f9, nr, ns, nt, EV, EW, bO, d9, EX, nu, EY, nv, EZ, E0, ga, gb int32
	var nw, nx, ny, E1, E2, E3, nz, gc, nA, nB, E4, E5, bP, nC, nD, nE int32
	var E6, E7, E8, gd, nF, nG, ge, E9, Fa, ak, nH, Fb, Fc, Fd, Fe, nI int32
	var nJ, Ff, ea, nK, nL, nM, nN, bQ, Fg, Fh, bR, Fi, Fj, nO, Fk, nP int32
	var Fl, Fm, bs, gf, nQ, nR, gg, Fn, Fo, Fp, Fq, Fr, nS, nT, nU, nV int32
	var nW, nX, Fs, Ft, Fu, gh, nY, nZ, eb, Fv, Fw, Fx, ec, bS, Fy, Fz int32
	var FA, FB, FC, FD, ed, FE, FF, FG, FH, n0, FI, FJ, FK, FL, gi, FM int32
	var FN, FO, FP, FQ, bT, n1, FR, FS, FT, FU, gj, n2, FV, n3, n4, FW int32
	var FX, FY, FZ, gk, n5, n6, ee, F0, F1, bU, bV, F2, n7, F3, n8, F4 int32
	var F5, bi, gl, n9, oa, bW, ef, ob, oc, od, bj, oe, of, og, oh, F6 int32
	var gm, gn, gp, F7, oi, F8, F9, gq, Ga, gr, oj, Gb, Gc, Gd, eg, ok int32
	var ol, eh, om, i, on, gs, bX, Ge, Gf, Gg, Gh, L, Gi, Gj, Gk, Gl int32
	var gt, oo, gu, Gm, Gn, Go, op, Gp, Gq, oq, or, os, ot, gv, N, ou int32
	var Gr, Gs, Gt, Gu, ov, Gv, Gw, Gx, Gy, ow, Gz, GA, GB, GC, gw, bY int32
	var GD, GE, GF, GG, O, GH, GI, gx, ox, bZ, gy, GJ, GK, GL, oy, GM int32
	var GN, oz, oA, oB, oC, gz, b0, oD, GO, GP, GQ, GR, w, GS, b1, GT int32
	var GU, oE, GV, GW, al, GX, oF, GY, oG, GZ, G4, gA, oH, oI, Ha, Hb int32
	var Hc, am, Hd, oJ, He, oK, Hf, Hg, gB, oL, oM, Hh, Hi, gC, Hj, Hk int32
	var Hl, oN, Hm, Hn, oO, oP, oQ, oR, oS, b2, oT, Ho, Hp, Hq, Hr, T int32
	var Hs, Ht, gD, oU, gE, Hu, Hv, Hw, oV, Hx, Hy, oW, oX, oY, oZ, o0 int32
	var b3, o1, Hz, HA, HB, HC, U, HD, HE, HF, gF, HG, HH, HI, o2, HJ int32
	var HK, o3, o4, o5, o6, o7, b4, o8, HL, HM, HN, HO, an, HP, gG, HQ int32
	var HR, HS, o9, HT, HU, pa, pb, pc, pd, pe, b5, pf, HV, HW, HX, HY int32
	var ao, HZ, gH, H0, H1, H2, pg, H3, H4, ph, pi, pj, pk, pl, b6, pm int32
	var H5, H6, H7, H8, ap, H9, gI, Ia, Ib, Ic, pn, Id, Ie, po, pp, pq int32
	var pr, ps, b7, pt, If, Ig, Ih, Ii, aq, Ij, gJ, Ik, Il, Im, pu, In int32
	var Io, pv, pw, px, py, pz, b8, pA, Ip, Iq, Ir, Is, ar, It, gK, Iu int32
	var Iv, Iw, pB, Ix, Iy, pC, pD, pE, pF, gL, b9, pG, Iz, IA, IB, IC int32
	var x, ID, ca, IE, IF, pH, IG, IH, as, II, pI, IJ, pJ, IK, IL, gM int32
	var pK, pL, IM, IN, IO, at, IP, pM, IQ, pN, IR, IS, gN, pO, pP, IT int32
	var IU, gO, IV, IW, IX, pQ, IY, IZ, pR, pS, pT, pU, gP, cb, pV, I0 int32
	var I1, I2, I3, y, I4, cc, I5, I6, pW, I7, I8, au, I9, pX, Ja, pY int32
	var Jb, Jc, gQ, pZ, p0, Jd, Je, Jf, av, Jg, p1, Jh, p2, Ji, Jj, gR int32
	var p3, p4, Jk, Jl, gS, Jm, Jn, Jo, p5, Jp, Jq, p6, p7, p8, p9, gT int32
	var cd, Jr, Js, Jt, Ju, z, Jv, ce, Jw, Jx, qa, Jy, Jz, aw, JA, qb int32
	var JB, qc, JC, JD, gU, qd, qe, JE, JF, JG, ax, JH, qf, JI, qg, JJ int32
	var JK, gV, qh, qi, JL, JM, gW, JN, JO, JP, qj, JQ, JR, qk, ql, qm int32
	var qn, qo, cf, qp, JS, JT, JU, JV, ay, JW, gX, JX, JY, JZ, qq, J0 int32
	var J1, qr, qs, qt, qu, ei, V, qv, J2, J3, J4, J5, qw, cg, J6, J7 int32
	var J8, J9, W, Ka, ch, gY, Kb, Kc, Kd, qx, Ke, Kf, qy, qz, qA, qB int32
	var qC, gZ, ci, Kg, Kh, Ki, Kj, az, Kk, g0, Kl, Km, Kn, qD, Ko, Kp int32
	var qE, qF, qG, qH, g1, aA, qI, Kq, Kr, Ks, Kt, g2, cj, Ku, Kv, Kw int32
	var Kx, X, Ky, ck, g3, Kz, KA, KB, qJ, KC, KD, qK, qL, qM, qN, qO int32
	var cl, qP, KE, KF, KG, KH, aB, KI, g4, KJ, KK, KL, qQ, KM, KN, qR int32
	var qS, qT, qU, qV, cm, qW, KO, KP, KQ, KR, aC, KS, g5, KT, KU, KV int32
	var qX, KW, KX, qY, qZ, q0, q1, q2, cn, q3, KY, KZ, K0, K1, aD, K2 int32
	var g6, K3, K4, K5, q4, K6, K7, q5, q6, q7, q8, q9, co, ra, K8, K9 int32
	var La, Lb, aE, Lc, g7, Ld, Le, Lf, rb, Lg, Lh, rc, rd, re, rf, rg int32
	var cp, rh, Li, Lj, Lk, Ll, aF, Lm, g8, Ln, Lo, Lp, ri, Lq, Lr, rj int32
	var rk, rl, rm, rn, cq, Ls, Lt, Lu, Lv, aG, Lw, g9, Lx, Ly, Lz, ro int32
	var LA, LB, rp, rq, rr, rs, rt, cr, ru, LC, LD, LE, LF, Y, LG, LH int32
	var ha, rv, hb, LI, LJ, LK, rw, LL, LM, rx, ry, rz, rA, rB, cs, rC int32
	var LN, LO, LP, LQ, aH, LR, hc, LS, LT, LU, rD, LV, LW, rE, rF, rG int32
	var rH, rI, ct, LX, LY, LZ, L0, aI, L3, hd, L4, L6, Ma, rJ, Mb, Mc int32
	var rK, rL, rM, rN, rO, cu, rP, Md, Me, Mf, Mg, aJ, Mh, he, Mi, Mj int32
	var Mk, rQ, Ml, Mm, rR, rS, rT, rU, rV, cv, Mn, Mo, Mp, Mq, aK, Mr int32
	var hf, Ms, Mt, Mu, rW, Mv, Mw, rX, rY, rZ, r0, r1, cw, r2, Mx, My int32
	var Mz, MA, aL, MB, hg, MC, MD, ME, r3, MF, MG, r4, r5, r6, r7, r8 int32
	var cx, MH, MI, MJ, MK, Z, ML, MM, hh, r9, hi, MN, MO, MP, sa, MQ int32
	var MR, sb, sc, sd, se, sf, cy, sg, MS, MT, MU, MV, aM, MW, hj, MX int32
	var MY, MZ, sh, M0, M1, si, sj, sk, sl, sm, cz, M2, M3, M4, M5, aN int32
	var M6, hk, M7, M8, M9, sn, Na, Nb, so, sp, sq, sr, ss, cA, st, Nc int32
	var Nd, Ne, Nf, aO, Ng, hl, Nh, Ni, Nj, su, Nk, Nl, sv, sw, sx, sy int32
	var sz, cB, Nm, Nn, No, Np, aP, Nq, hm, Nr, Ns, Nt, sA, Nu, Nv, sB int32
	var sC, sD, sE, sF, cC, sG, Nw, Nx, Ny, Nz, aQ, NA, hn, NB, NC, ND int32
	var sH, NE, NF, sI, sJ, sK, sL, sM, cD, NG, NH, NI, NJ, aR, NK, ho int32
	var NL, NM, NN, sN, NO, NP, sO, sP, sQ, sR, sS, cE, sT, NQ, NR, NS int32
	var NT, aS, NU, hp, NV, NW, NX, sU, NY, NZ, sV, sW, sX, sY, sZ, cF int32
	var s0, N0, N1, N2, N3, aa, N4, N5, hq, s1, hr, N6, N7, N8, s2, N9 int32
	var Oa, s3, s4, s5, s6, s7, cG, s8, Ob, Oc, Od, Oe, aT, Of, hs, Og int32
	var Oh, Oi, s9, Oj, Ok, ta, tb, tc, td, te, cH, Ol, Om, On, Oo, aU int32
	var Op, ht, Oq, Or, Os, tf, Ot, Ou, tg, th, ti, tj, tk, cI, tl, Ov int32
	var Ow, Ox, Oy, aV, Oz, hu, OA, OB, OC, tm, OD, OE, tn, to, tp, tq int32
	var tr, cJ, OF, OG, OH, OI, aW, OJ, hv, OK, OL, OM, ts, ON, OO, tt int32
	var tu, tv, tw, tx, cK, ty, OP, OQ, OR, OS, aX, OT, hw, OU, OV, OW int32
	var tz, OX, OY, tA, tB, tC, tD, tE, cL, tF, OZ, O0, O1, O2, aY, O3 int32
	var hx, O4, O5, O6, tG, O7, O8, tH, tI, tJ, tK, O9, ej, Pa, Pb, Pc int32
	var aZ, hy, Pd, Pe, hz, tL, tM, hA, tN, Pf, Pg, Ph, tO, tP, hB, tQ int32
	var tR, tS, tT, hC, tU, tV, ek, Pi, Pj, cM, el, Pk, tW, Pl, tX, Pm int32
	var Pn, bk, hD, tY, tZ, t0, Po, Pp, cN, Pq, t1, Pr, t2, Ps, Pt, hE int32
	var hF, t3, t4, em, Pu, t5, t6, t7, t8, hG, t9, ua, en, ub, Pv, uc int32
	var ab, hH, hI, ud, ue, uf, hJ, hK, hL, n, ug, uh, Pw, ui, h, hM int32
	var uj, Px, Py, Pz, eo, uk, ul, ep, um, PA, PB, un, uo, up, PC, PD int32
	var uq, ur, PE, PF, PG, us, PH, PI, PJ, PK, ut, uu, uv, cO, PL, PM int32
	var PN, PO, hN, uw, PP, PQ, PR, PS, PT, PU, hO, ux, PV, PW, PX, uy int32
	var uz, PY, PZ, uA, uB, hP, uC, uD, hQ, cP, P0, P1, P2, P3, hR, uE int32
	var P4, P5, P6, P7, uF, uG, P8, P9, uH, uI, hS, uJ, uK, hT, cQ, Qa int32
	var Qb, Qc, Qd, hU, uL, Qe, Qf, Qg, Qh, uM, uN, Qi, Qj, uO, uP, hV int32
	var uQ, uR, hW, cR, Qk, Ql, Qm, Qn, hX, uS, Qo, Qp, Qq, Qr, uT, uU int32
	var Qs, Qt, uV, uW, hY, uX, uY, hZ, cS, Qu, Qv, Qw, Qx, h0, uZ, Qy int32
	var Qz, QA, QB, u0, u1, QC, QD, u2, u3, h1, u4, u5, h2, cT, QE, QF int32
	var QG, QH, h3, u6, QI, QJ, QK, QL, u7, u8, QM, QN, u9, va, h4, vb int32
	var vc, h5, cU, QO, QP, QQ, QR, h6, vd, QS, QT, QU, QV, ve, vf, QW int32
	var QX, vg, vh, h7, vi, vj, h8, cV, QY, QZ, Q0, Q1, h9, vk, Q2, Q3 int32
	var Q4, Q5, vl, vm, Q6, Q7, vn, vo, ia, vp, vq, ib, cW, Q8, Q9, Ra int32
	var Rb, ic, vr, Rc, Rd, Re, Rf, vs, vt, Rg, Rh, vu, vv, id, vw, vx int32
	var ie, cX, Ri, Rj, Rk, Rl, ig, vy, Rm, Rn, Ro, Rp, vz, vA, Rq, Rr int32
	var vB, vC, ih, vD, vE, ii, cY, Rs, Rt, Ru, Rv, ij, cZ, Rw, Rx, eq int32
	var Ry, Rz, vF, RA, RB, a0, RC, vG, RD, vH, RE, RF, ik, vI, vJ, er int32
	var RG, RH, RI, RJ, RK, vK, RL, RM, vL, vM, il, vN, vO, im, c0, RN int32
	var RO, RP, RQ, in, vP, RR, RS, RT, io, vQ, RU, RV, RW, vR, vS, RX int32
	var RY, vT, vU, ip, vV, vW, iq, c1, RZ, R0, R1, R2, ir, vX, R3, R4 int32
	var R5, R6, vY, vZ, R7, R8, v0, v1, is, v2, v3, it, c2, R9, Sa, Sb int32
	var Sc, iu, v4, Sd, Se, Sf, Sg, v5, v6, Sh, Si, v7, v8, iv, v9, wa int32
	var iw, c3, Sj, Sk, Sl, Sm, ix, wb, Sn, So, Sp, Sq, wc, wd, Sr, Ss int32
	var we, wf, iy, wg, wh, iz, c4, St, Su, Sv, Sw, iA, wi, Sx, Sy, Sz int32
	var SA, wj, wk, SB, SC, wl, wm, iB, wn, wo, iC, c5, SD, SE, SF, SG int32
	var iD, wp, SH, SI, SJ, SK, wq, wr, SL, SM, ws, wt, iE, wu, wv, iF int32
	var c6, SN, SO, SP, SQ, iG, ww, SR, SS, ST, SU, wx, wy, SV, SW, wz int32
	var wA, iH, wB, wC, iI, SX, SY, SZ, iJ, S0, S1, S2, iK, wD, wE, iL int32
	var wF, S3, S4, S5, S6, iM, wG, wH, wI, wJ, iN, wK, wL, wM, wN, wO int32
	var S7, S8, bt, wP, wQ, wR, wS, wT, bl, wU, es, et, wV, j, wW, wX int32
	var wY, bm, wZ, w0, w1, S9, iO, iP, w2, Ta, Tb, Tc, eu, w3, w4, iQ int32
	var w5, iR, iS, iT, iU, iV, Td, Te, Tf, w6, Tg, Th, Ti, Tj, w7, ev int32
	var k, Tk, Tl, c7, ew, Tm, w8, Tn, w9, To, Tp, ac, iW, xa, xb, xc int32
	var Tq, xd, Tr, xe, Ts, Tt, iX, xf, xg, iY, Tu, Tv, Tw, xh, xi, Tx int32
	var Ty, xj, xk, iZ, xl, xm, i0, c8, Tz, TA, TB, TC, i1, xn, TD, TE int32
	var TF, TG, TH, TI, i2, xo, i3, TJ, TK, TL, xp, xq, TM, TN, xr, xs int32
	var i4, xt, xu, i5, c9, TO, TP, TQ, TR, i6, xv, TS, TT, TU, TV, i7 int32
	var TW, TX, TY, xw, xx, TZ, T1, xy, xz, i8, xA, xB, i9, da, T2, T3 int32
	var T4, T5, ja, xC, T6, jb, T7, T8, T9, xD, xE, Ua, Ub, xF, xG, jc int32
	var xH, xI, jd, db, Uc, Ud, Ue, Uf, je, xJ, Ug, jf, Uh, Ui, Uj, xK int32
	var xL, Uk, Ul, xM, xN, jg, xO, xP, jh, dc, Um, Un, Uo, Up, ji, xQ int32
	var Uq, jj, Ur, Us, Ut, xR, xS, Uu, Uv, xT, xU, jk, xV, xW, jl, dd int32
	var Uw, Ux, Uy, Uz, jm, xX, UA, jn, UB, UC, UD, xY, xZ, UE, UF, x0 int32
	var x1, jo, x2, x3, jp, de, UG, UH, UI, UJ, jq, x4, UK, jr, UL, UM int32
	var UN, x5, x6, UO, UP, x7, x8, js, x9, ya, jt, df, UQ, UR, US, UT int32
	var ju, yb, UU, jv, UV, UW, UX, yc, yd, UY, UZ, ye, yf, jw, yg, yh int32
	var jx, dg, U0, U1, U2, U3, jy, yi, U4, jz, U5, U6, U7, yj, yk, U8 int32
	var U9, yl, ym, jA, yn, yo, yp, jB, dh, yq, yr, Va, Vb, Vc, ys, yt int32
	var Vd, Ve, Vf, Vg, yu, di, Vh, Vi, Vj, Vk, ad, Vl, jC, yv, jD, yw int32
	var yx, jE, Vm, Vn, Vo, yy, Vp, Vq, yz, yA, yB, yC, yD, dj, Vr, Vs int32
	var Vt, Vu, a1, Vv, jF, Vw, Vx, Vy, yE, Vz, VA, yF, yG, yH, yI, yJ int32
	var dk, VB, VC, VD, VE, a2, VF, jG, VG, VH, VI, yK, VJ, VK, yL, yM int32
	var yN, yO, yP, dl, VL, VM, VN, VO, a3, VP, jH, VQ, VR, VS, yQ, VT int32
	var VU, yR, yS, yT, yU, yV, dm, VV, VW, VX, VY, a4, VZ, jI, V0, V1 int32
	var V2, yW, V3, V4, yX, yY, yZ, y0, y1, dn, V5, V6, V7, V8, ae, V9 int32
	var Wa, Wb, jJ, Wc, Wd, We, y2, Wf, Wg, y3, y4, y5, y6, y7, do, Wh int32
	var Wi, Wj, Wk, a5, Wl, jK, Wm, Wn, Wo, y8, Wp, Wq, y9, za, zb, zc int32
	var zd, dp, Wr, Ws, Wt, Wu, a6, Wv, jL, Ww, Wx, Wy, ze, Wz, WA, zf int32
	var zg, zh, zi, zj, dq, WB, WC, WD, WE, af, WF, WG, WH, jM, WI, WJ int32
	var WK, zk, WL, WM, zl, zm, zn, zo, WN, WO, WP, a7, G, H, I, zp int32
	var WQ, WR, jN, zq, zr, zs, zt, WS, WT, WU, zu, zv, jO, zw, zx, zy int32
	var zz, zA, zB, jP, WV, WW, bu, zC, WX, WY, a8, WZ, zD, W0, zE, W1 int32
	var W2, jQ, zF, zG, W3, K, zH, zI, jR, zJ, zK, zL, W4, zM, t, zN int32
	var jS, zO, zP, jT, jU, zQ, zR, W5, l, zS, W6, W7, zT, zU, zV, bn int32
	var W8, W9, dr, Xa, zW, Xb, zX, Xc, Xd, jV, B, zY, jW, zZ, z0, Xe int32
	var Xf, Xg, z1, z2, Xh, Xi, z3, jX, z4, z5, Xj, Xk, z6, z7, z8, Xl int32
	var Xm, z9, Aa, ds, Xn, Xo, Xp, Xq, jY, Ab, Xr, Xs, Xt, Xu, Xv, jZ int32
	var Ac, Xw, Xx, Xy, Ad, Ae, Xz, XA, Af, j0, Ag, Ah, Ai, dt, XB, XC int32
	var XD, XE, j1, Aj, XF, XG, XH, XI, Ak, Al, XJ, XK, Am, j2, An, Ao int32
	var Ap, du, XL, XM, XN, XO, j3, Aq, XP, XQ, XR, XS, Ar, As, XT, XU int32
	var At, j4, Au, Av, Aw, dv, XV, XW, XX, XY, j5, Ax, XZ, X0, X1, j6 int32
	var Ay, X2, X3, X4, Az, AA, X5, X6, AB, j7, AC, AD, AE, dw, X7, X8 int32
	var X9, Ya, j8, AF, Yb, Yc, Yd, Ye, AG, AH, Yf, Yg, AI, j9, AJ, AK int32
	var AL, Yh, Yi, Yj, ka, Yk, Yl, AM, AN, AO, AP, Ym, Yn, Yo, Yp, kb int32
	var AQ, AR, AS, AT, kc, AU, AV, AW, AX, AY, bv, AZ, A0, Yq, Yr, Ys int32
	var A1, A2, dx, dy, ex, A3, o, p, kd, ey, J, P, Q, R, A4, q int32
	var r, s, A5, C, D, E, A6, u, ke, kf, kg, kh, ki, A7, kj, Yt int32
	var Yu, Yv, A8, A9, Ba, Bb, Bc, kk, S, ag, ah, kl, c, d, e, f int32
	var g, ez, Bd, Be, bw, km, bx, by, kn, eA, Bf, Bg, eB, Bh, Bi, eC int32
	var Bj, Bk, Bl, Bm, Bn, Bo, Bp, Bq, Yw, Br, Yx, Yy, ko, Bs, eD, Yz int32
	var Bt, Bu, YA, YB, YC, YD, YE, YF, Bv, kp int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = BF, FV, Gi, Gk, GH, GS, Hs, HD, HF, HP, HZ, H9, Ij, It, ID, I4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Jv, JW, Ka, Kk, Ky, KI, KS, K2, Lc, Lm, Lw, LG, LR, L3, Mh, Mr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = MB, ML, MW, M6, Ng, Nq, NA, NK, NU, N4, Of, Op, Oz, OJ, OT, O3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Pd, PP, PS, P4, Qe, Qo, Qy, QI, QS, Q2, Rc, Rm, Rw, RR, R3, Sd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Sn, Sx, SH, SR, S0, TD, TG, TS, TV, T6, Ug, Uq, UA, UK, UU, U4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Vl, Vv, VF, VP, VZ, V9, Wb, Wl, Wv, WF, WH, WQ, Xr, Xt, XF, XP
	_, _, _ = XZ, Yb, Yk
	ai = 0
	Bw = m.G0
	b = Bw - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	Bx = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[157])))
	if kq == ai {
		goto cW
	}
	if kq == l0 {
		kp = ai
		goto D
	}
	By = m.G1
	Bz = m.G6
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)))
	m.Env.PyErr_SetString(m, BA, By+117238)
	a = m.M
	kp = -1
D:
	m.G0 = b + 288
	return kp
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	kr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kr {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kr + 1
cX:
	ks = m.G1
	*(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[157]))) = l0
	dz = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[158]))) = dz
	aj = 1
	if dz == 0 {
		S = aj
		goto h
	}
	kt = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < kt {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = kt + 1
cY:
	ku = m.G1
	kv = m.Env.PyImport_AddModuleRef(m, ku+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[159]))) = kv
	if kv == 0 {
		S = aj
		goto h
	}
	kw = m.G1
	kx = m.Env.PyImport_AddModuleRef(m, kw+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[160]))) = kx
	if kx == 0 {
		S = aj
		goto h
	}
	ky = 0
	eE = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[157])))
	BC = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[159])))
	BD = m.Env.PyObject_SetAttrString(m, BB, eE+104043, BC)
	a = m.M
	if BD < ky {
		ag = ky
		ah = aj
		goto i
	}
	BE = m.G7
	eF = *(*int32)(unsafe.Add(a, uint32(BE)))
	if eF&-65536 == 51314688 {
		goto E
	}
	kz = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(eF) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(eF)>>(uint(kz)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	eG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eG + 20598
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eG + 60639
	kA = b + 80
	BF = m.Env.PyOS_snprintf(m, kA, int32(200), eG+90976, b+kz)
	a = m.M
	eH = 0
	BG = m.Env.PyErr_WarnEx(m, eH, kA, int32(1))
	a = m.M
	if eH <= BG {
		goto E
	}
	eI = 0
	c = eH
	d = 1
	e = eI
	f = eI
	g = eI
a:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ez == 0 {
		goto p
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < Bd {
		goto p
	}
	Be = Bd + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = Be
	if Be != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
p:
	bw = c
	km = d
	bx = e
	by = f
	kn = g
F:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eA == 0 {
		goto q
	}
	Bf = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < Bf {
		goto q
	}
	Bg = Bf + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = Bg
	if Bg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
q:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eB == 0 {
		goto r
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < Bh {
		goto r
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = Bi
	if Bi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
r:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eC == 0 {
		goto s
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < Bj {
		goto s
	}
	Bk = Bj + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = Bk
	if Bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
s:
	if bw == 0 {
		goto t
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < Bl {
		goto t
	}
	Bm = Bl + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = Bm
	if Bm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
t:
	if bx == 0 {
		goto u
	}
	Bn = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < Bn {
		goto u
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = Bo
	if Bo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
u:
	if by == 0 {
		goto v
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Bp {
		goto v
	}
	Bq = Bp + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = Bq
	if Bq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
v:
	Yw = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(Yw)+uint32(_consts[157])))
	if Br == 0 {
		goto cZ
	}
	Yx = m.G1
	Yy = *(*int32)(unsafe.Add(a, uint32(Yx)+uint32(_consts[158])))
	if kn^1|base.B2i32(Yy == 0) != 0 {
		eD = Br
		goto c0
	}
	ko = m.G1
	Fn10781(m, ko+20593, km, ko+884)
	a = m.M
	Bs = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[157])))
	if Bs == 0 {
		goto k
	}
	eD = Bs
c0:
	Yz = m.G1
	*(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[157]))) = 0
	Bt = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < Bt {
		goto k
	}
	Bu = Bt + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = Bu
	if Bu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
k:
	YE = m.G1
	YF = *(*int32)(unsafe.Add(a, uint32(YE)+uint32(_consts[157])))
	if YF != 0 {
		goto c1
	}
	Bv = -1
c2:
	kp = Bv
	goto D
i:
	kl = 0
	c = ag
	d = ah
	e = kl
	f = kl
	g = kl
	goto a
h:
	ag = 0
	ah = S
	goto i
E:
	eJ = 0
	BH = m.G1
	kB = m.Env.PyTuple_New(m, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[161]))) = kB
	if kB == eJ {
		ag = eJ
		ah = aj
		goto i
	}
	eK = 0
	kC = m.G1
	kD = m.Env.PyBytes_FromStringAndSize(m, kC+122975, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[162]))) = kD
	if kD == eK {
		ag = eK
		ah = aj
		goto i
	}
	eL = 0
	kE = m.G1
	kF = m.Env.PyUnicode_FromStringAndSize(m, kE+122975, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[163]))) = kF
	if kF == eL {
		ag = eL
		ah = aj
		goto i
	}
	eM = 0
	F = m.Env.PyBytes_FromStringAndSize(m, eM, int32(14380))
	a = m.M
	if F == eM {
		ag = eM
		ah = aj
		goto i
	}
	bz = F + 16
	kG = 0
	kH = kG
	eN = kG
c3:
	BI = m.G1
	BJ = int32(*(*uint8)(unsafe.Add(a, uint32(BI+506416+eN))))
	bo = kH
	dA = BJ | 65280
	a9 = eN + 1
c4:
	if dA&1 == 0 {
		goto c5
	}
	BK = m.G1
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(BK+506416+a9))))
	*(*uint8)(unsafe.Add(a, uint32(bz+bo))) = uint8(BL)
	kI = 1
	dC = bo + kI
	dD = a9 + kI
c6:
	if 14380 <= uint32(dC) {
		goto c7
	}
	if dA&512 == 0 {
		kH = dC
		eN = dD
		goto c3
	}
	bo = dC
	dA = int32(uint32(dA) >> 1)
	a9 = dD
	goto c4
c7:
	if dD != 7150 {
		goto c8
	}
	eS = 0
	eT = eS
	dE = eS
	eU = eS
c9:
	BP = m.G1
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(BP+504208+dE))))
	kM = BQ & 127
	kN = 0
	dF = m.Env.PyUnicode_DecodeUTF8(m, bz+eT, kM, kN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dF
	if dF == kN {
		dG = dF
		goto G
	}
	if uint32(eU) < 55 {
		dG = dF
		goto G
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	BR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dG = BR
G:
	if dG != 0 {
		goto da
	}
	kO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kO {
		goto H
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kP
	if kP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
H:
	ag = 0
	ah = 1
	goto i
c5:
	kJ = a9 + 2
	BM = m.G1
	kK = BM + 506416 + a9
	kL = int32(*(*int8)(unsafe.Add(a, uint32(kK))))
	eO = kL & 255
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(kK+1))))
	if kL <= -1 {
		goto db
	}
	eP = kJ
	dB = bA
	eQ = eO
I:
	eR = dB + 3
	if eR == 0 {
		goto dc
	}
	base.MemoryCopy(m, bz+bo, bz+(bo-(eQ+dB))+-3, eR)
dc:
	dC = eR + bo
	dD = eP
	goto c6
db:
	if !(base.I32_extend8_s(bA) < 0) {
		eP = kJ
		dB = bA & 31
		eQ = bA<<2&384 + eO
		goto I
	}
	BN = m.G1
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(BN+506416+a9+2))))
	eP = a9 + 3
	dB = BO
	eQ = bA<<7&16256 + eO
	goto I
J:
	kk = 0
	c = kk
	d = A8
	e = Bc
	f = kk
	g = kk
	goto a
K:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	ag = 0
	ah = Bb
	goto i
c8:
	Yt = m.G1
	Yu = m.G6
	Yv = *(*int32)(unsafe.Add(a, uint32(Yu)))
	m.Env.PyErr_SetString(m, Yv, Yt+89267)
	a = m.M
	A8 = 1
	A9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < A9 {
		Bc = 0
		goto J
	}
	Ba = A9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = Ba
	if Ba != 0 {
		Bc = 0
		goto J
	}
	Bb = A8
	goto K
dd:
	eV = kQ
	dH = -300
de:
	kS = m.G1
	BT = int32(*(*uint16)(unsafe.Add(a, uint32(kS+506112+dH+300))))
	kT = BT & 511
	kU = m.Env.PyBytes_FromStringAndSize(m, bz+eV, kT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kS+966420+dH+2788))) = kU
	if kU != 0 {
		goto df
	}
	kV = 1
	kW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kW {
		A7 = 0
		goto dg
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kX
	kY = 0
	if kX == kY {
		Bb = kV
		goto K
	}
	A7 = kY
dg:
	kj = 0
	c = kj
	d = kV
	e = A7
	f = kj
	g = kj
	goto a
da:
	BS = m.G1
	*(*int32)(unsafe.Add(a, uint32(BS+966420+dE+588))) = dG
	kQ = eT + kM
	kR = eU + 1
	if kR != 475 {
		eT = kQ
		dE = dE + 4
		eU = kR
		goto c9
	}
	goto dd
dh:
	k0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < k0 {
		goto L
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = k1
	if k1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	eW = 588
di:
	eX = 1
	BU = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(BU+966420+eW)))
	BW = m.Env.PyObject_Hash(m, BV)
	a = m.M
	if BW == -1 {
		S = eX
		goto h
	}
	k2 = eW + 4
	if k2 != 2788 {
		eW = k2
		goto di
	}
	eY = 0
	BX = m.G1
	k3 = m.Env.PyLong_FromLong(m, eY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[164]))) = k3
	if k3 == eY {
		ag = eY
		ah = eX
		goto i
	}
	BY = m.G1
	k4 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[165]))) = k4
	if k4 == 0 {
		S = eX
		goto h
	}
	bp = 1
	BZ = m.G1
	k5 = m.Env.PyLong_FromLong(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[166]))) = k5
	if k5 == 0 {
		S = bp
		goto h
	}
	B0 = m.G1
	k6 = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[167]))) = k6
	if k6 == 0 {
		S = bp
		goto h
	}
	B1 = m.G1
	k7 = m.Env.PyLong_FromLong(m, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[168]))) = k7
	if k7 == 0 {
		S = bp
		goto h
	}
	B2 = m.G1
	k8 = m.Env.PyLong_FromLong(m, int32(4096))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[169]))) = k8
	if k8 == 0 {
		S = bp
		goto h
	}
	B3 = m.G1
	k9 = m.Env.PyLong_FromLong(m, int32(262144))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[170]))) = k9
	if k9 == 0 {
		S = bp
		goto h
	}
	B4 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = B4
	la = 1
	bB = m.Env.PyTuple_Pack(m, la, b)
	a = m.M
	if bB == 0 {
		goto dj
	}
	lb = m.G1
	lc = Fn10761(m, 0, lb+829856, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[171]))) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ld {
		eZ = lc
		goto dk
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = le
	if le != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dl:
	B5 = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[171])))
	eZ = B6
dk:
	if eZ != 0 {
		lf = eZ
		goto M
	}
dj:
	B7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if B7 == 0 {
		goto dm
	}
	ke = 0
	kf = la
N:
	kg = ke
	kh = kf
	ki = 0
O:
	c = kg
	d = kh
	e = ki
	f = 0
	g = 1
	goto a
df:
	kZ = dH + 4
	if kZ != 0 {
		eV = eV + kT
		dH = kZ
		goto de
	}
	goto dh
M:
	e0 = 0
	lg = m.G1
	lh = Fn10761(m, lf, lg+829944, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[172]))) = lh
	if lh == e0 {
		goto dn
	}
	li = m.G1
	lj = 0
	lk = Fn10761(m, lj, li+829964, lj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[173]))) = lk
	if lk != 0 {
		goto do
	}
dn:
	Ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ca != 0 {
		u = e0
		goto d
	}
do:
	bC = 0
	Cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if Cb != 0 {
		u = bC
		goto d
	}
	Cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if Cc != 0 {
		u = bC
		goto d
	}
	ll = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ll == 0 {
		goto m
	}
	Cd = m.G1
	bD = m.Env.PyUnicode_FromStringAndSize(m, Cd+112165, int32(9))
	a = m.M
	if bD == 0 {
		goto m
	}
	bE = m.Env.PyObject_GetItem(m, ll, bD)
	a = m.M
	lm = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < lm {
		goto P
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ln
	if ln != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
P:
	if bE == 0 {
		goto m
	}
	lo = m.Env.PyObject_IsTrue(m, bE)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < lp {
		goto Q
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = lq
	if lq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
Q:
	if lo == -1 {
		goto m
	}
	Ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[174]))) = lo
dp:
	Ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ch != 0 {
		u = bC
		goto d
	}
	Ci = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[175])))
	if Cj == 0 {
		goto R
	}
	ls = 0
	e1 = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[157])))
	Cl = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[176])))
	Cm = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[177])))
	Cn = m.Env.PyObject_SetAttr(m, Ck, Cl, Cm)
	a = m.M
	if ls <= Cn {
		goto R
	}
	kg = 0
	kh = 1
	ki = ls
	goto O
dm:
	B8 = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[171])))
	lf = B9
	goto M
d:
	ke = u
	kf = 1
	goto N
m:
	lr = 1
	Cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[174]))) = lr
	Cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if Cg != 0 {
		ke = bC
		kf = lr
		goto N
	}
	goto dp
R:
	e2 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if e2 == 0 {
		u = bC
		goto d
	}
	Co = m.G1
	Cp = m.Env.PyDict_GetItemString(m, e2, Co+20598)
	a = m.M
	if Cp != 0 {
		goto dq
	}
	lt = 0
	lu = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[157])))
	Cr = m.Env.PyDict_SetItemString(m, e2, lu+20598, Cq)
	a = m.M
	if Cr < lt {
		u = lt
		goto d
	}
dq:
	lv = 0
	Cs = Fn10762(m)
	a = m.M
	if Cs < lv {
		u = lv
		goto d
	}
	lw = 0
	Ct = Fn10763(m)
	a = m.M
	if Ct < lw {
		u = lw
		goto d
	}
	lx = 0
	Cu = Fn10764(m)
	a = m.M
	if Cu < lx {
		u = lx
		goto d
	}
	ly = 0
	Cv = Fn10765(m)
	a = m.M
	if Cv < ly {
		u = ly
		goto d
	}
	lz = 0
	Cw = Fn10766(m)
	a = m.M
	if Cw < lz {
		u = lz
		goto d
	}
	lA = 0
	Cx = Fn10767(m)
	a = m.M
	if Cx < lA {
		u = lA
		goto d
	}
	lB = 0
	Cy = Fn10768(m)
	a = m.M
	if Cy < lB {
		u = lB
		goto d
	}
	lC = 0
	Cz = Fn10769(m)
	a = m.M
	if Cz < lC {
		u = lC
		goto d
	}
	lD = 0
	CA = Fn10770(m)
	a = m.M
	if CA < lD {
		u = lD
		goto d
	}
	lE = 0
	CB = Fn10771(m)
	a = m.M
	if CB < lE {
		u = lE
		goto d
	}
	lF = 0
	CC = Fn10772(m)
	a = m.M
	if CC < lF {
		u = lF
		goto d
	}
	lG = 0
	CD = Fn10773(m)
	a = m.M
	if CD < lG {
		u = lG
		goto d
	}
	lH = 0
	CE = Fn10774(m)
	a = m.M
	if CE < lH {
		u = lH
		goto d
	}
	lI = 0
	CF = Fn10775(m)
	a = m.M
	if CF < lI {
		u = lI
		goto d
	}
	lJ = 0
	CG = Fn10776(m)
	a = m.M
	if CG < lJ {
		u = lJ
		goto d
	}
	lK = 0
	v = 1
	CH = Fn10777(m)
	a = m.M
	if !(lK <= CH) {
		lL = 0
		c = lK
		d = 1
		e = lL
		f = lL
		g = v
		goto a
	}
	lM = 0
	e3 = m.G1
	CI = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[158])))
	CJ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[178])))
	CK = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[179])))
	CL = m.Env.PyDict_SetItem(m, CI, CJ, CK)
	a = m.M
	if lM <= CL {
		goto dr
	}
	P = lM
	Q = 7
	R = v
j:
	A4 = 0
	c = P
	d = Q
	e = A4
	f = A4
	g = R
	goto a
e:
	A6 = 0
	c = A6
	d = C
	e = D
	f = A6
	g = E
	goto a
c:
	A5 = 0
	c = A5
	d = q
	e = r
	f = A5
	g = s
	goto a
dr:
	bq = 0
	CM = m.G1
	CN = *(*int32)(unsafe.Add(a, uint32(CM)+uint32(_consts[180])))
	dI = Fn10778(m, CN, bq, bq, bq, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dI
	lN = 9
	if dI == bq {
		C = lN
		D = bq
		E = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dI
	lO = 0
	lP = m.G1
	CO = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[158])))
	CP = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[180])))
	CQ = m.Env.PyDict_SetItem(m, CO, CP, dI)
	a = m.M
	if CQ < lO {
		q = lN
		r = lO
		s = v
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	lQ = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < lQ {
		goto S
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = lR
	if lR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
S:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	CR = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[181])))
	dJ = Fn10778(m, CS, ba, ba, ba, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dJ
	lS = 10
	if dJ == ba {
		C = lS
		D = ba
		E = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dJ
	lT = 0
	lU = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[158])))
	CU = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[181])))
	CV = m.Env.PyDict_SetItem(m, CT, CU, dJ)
	a = m.M
	if CV < lT {
		q = lS
		r = lT
		s = v
		goto c
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	lV = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < lV {
		goto T
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = lW
	if lW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
T:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	CW = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[182])))
	dK = Fn10778(m, CX, bb, bb, bb, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dK
	lX = 11
	if dK == bb {
		C = lX
		D = bb
		E = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dK
	lY = 0
	lZ = m.G1
	CY = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[158])))
	CZ = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[182])))
	C0 = m.Env.PyDict_SetItem(m, CY, CZ, dK)
	a = m.M
	if C0 < lY {
		q = lX
		r = lY
		s = v
		goto c
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l1 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < l1 {
		goto U
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = l2
	if l2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
U:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	C1 = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[183])))
	dL = Fn10778(m, C2, bc, bc, bc, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dL
	l3 = 12
	if dL == bc {
		C = l3
		D = bc
		E = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dL
	l4 = 0
	l5 = m.G1
	C3 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[158])))
	C4 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[183])))
	C5 = m.Env.PyDict_SetItem(m, C3, C4, dL)
	a = m.M
	if C5 < l4 {
		q = l3
		r = l4
		s = v
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l6 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < l6 {
		goto V
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = l7
	if l7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
V:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	C6 = m.G1
	C7 = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[184])))
	dM = Fn10778(m, C7, bd, bd, bd, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dM
	l8 = 13
	if dM == bd {
		C = l8
		D = bd
		E = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dM
	l9 = 0
	ma = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[158])))
	C9 = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[184])))
	Da = m.Env.PyDict_SetItem(m, C8, C9, dM)
	a = m.M
	if Da < l9 {
		q = l8
		r = l9
		s = v
		goto c
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mb = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < mb {
		goto W
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = mc
	if mc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
W:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	Db = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(Db)+uint32(_consts[185])))
	dN = Fn10778(m, Dc, be, be, be, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dN
	md = 14
	if dN == be {
		C = md
		D = be
		E = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	me = 0
	mf = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[158])))
	De = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[185])))
	Df = m.Env.PyDict_SetItem(m, Dd, De, dN)
	a = m.M
	if Df < me {
		q = md
		r = me
		s = v
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mg = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < mg {
		goto X
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = mh
	if mh != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
X:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bf
	Dg = m.G1
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[186])))
	dO = Fn10778(m, Dh, bf, bf, bf, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dO
	mi = 15
	if dO == bf {
		C = mi
		D = bf
		E = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dO
	mj = 0
	mk = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[158])))
	Dj = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[186])))
	Dk = m.Env.PyDict_SetItem(m, Di, Dj, dO)
	a = m.M
	if Dk < mj {
		q = mi
		r = mj
		s = v
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ml = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < ml {
		goto Y
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = mm
	if mm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
Y:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	Dl = m.G1
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[187])))
	dP = Fn10778(m, Dm, bg, bg, bg, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dP
	mn = 16
	if dP == bg {
		C = mn
		D = bg
		E = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dP
	mo = 0
	mp = m.G1
	Dn = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[158])))
	Do = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[187])))
	Dp = m.Env.PyDict_SetItem(m, Dn, Do, dP)
	a = m.M
	if Dp < mo {
		q = mn
		r = mo
		s = v
		goto c
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mq = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < mq {
		goto Z
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = mr
	if mr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
Z:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh
	Dq = m.G1
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[188])))
	dQ = Fn10778(m, Dr, bh, bh, bh, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dQ
	ms = 17
	if dQ == bh {
		C = ms
		D = bh
		E = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dQ
	mt = 0
	mu = m.G1
	Ds = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[158])))
	Dt = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[188])))
	Du = m.Env.PyDict_SetItem(m, Ds, Dt, dQ)
	a = m.M
	if Du < mt {
		q = ms
		r = mt
		s = v
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mv = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < mv {
		goto aa
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = mw
	if mw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
aa:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	bF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10779(m, bF, b+76, b+68, b+64)
	a = m.M
	Dv = m.G1
	Dw = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[189])))
	fd = Fn10778(m, Dw, br, br, br, br)
	a = m.M
	if fd == br {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fd
	mx = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[158])))
	Dy = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[189])))
	Dz = m.Env.PyDict_SetItem(m, Dx, Dy, fd)
	a = m.M
	if Dz < 0 {
		goto ab
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+72))
	my = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < my {
		goto ac
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = mz
	if mz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
ac:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ff
	DA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10759(m, DA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ff
	DB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10759(m, DB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ff
	DC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10759(m, DC)
	a = m.M
ds:
	fh = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = DU
	bG = 1
	DV = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[191])))
	DW = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[192])))
	dS = Fn10778(m, DV, b+80, bG, DW, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS
	fi = 23
	fj = 0
	if dS == fj {
		G = fi
		H = fj
		I = bG
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dS
	DX = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(DX)+uint32(_consts[190])))
	fk = Fn10784(m, dS, mB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fk
	if fk == 0 {
		C = fi
		D = fj
		E = bG
		goto e
	}
	dT = 0
	DY = m.G1
	DZ = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[158])))
	D0 = m.Env.PyDict_SetItem(m, DZ, mB, fk)
	a = m.M
	if D0 < dT {
		c = dT
		d = fi
		e = dT
		f = dT
		g = bG
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mC = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < mC {
		goto ad
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = mD
	if mD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
ad:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mE = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < mE {
		goto ae
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = mF
	if mF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
ae:
	mG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mG
	fo = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D1
	bH = 1
	D2 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[191])))
	D3 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[192])))
	dU = Fn10778(m, D2, b+80, bH, D3, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dU
	fp = 24
	if dU == mG {
		G = fp
		H = fm
		I = bH
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dU
	D4 = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[193])))
	fq = Fn10784(m, dU, mH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fq
	if fq == 0 {
		C = fp
		D = fm
		E = bH
		goto e
	}
	dV = 0
	D5 = m.G1
	D6 = *(*int32)(unsafe.Add(a, uint32(D5)+uint32(_consts[158])))
	D7 = m.Env.PyDict_SetItem(m, D6, mH, fq)
	a = m.M
	if D7 < dV {
		c = dV
		d = fp
		e = dV
		f = dV
		g = bH
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mI = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < mI {
		goto af
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = mJ
	if mJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
af:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mK = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < mK {
		goto ag
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = mL
	if mL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
ag:
	mM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mM
	fu = m.G1
	D8 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D8
	bI = 1
	D9 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[191])))
	Ea = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[192])))
	dW = Fn10778(m, D9, b+80, bI, Ea, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dW
	fv = 25
	if dW == mM {
		G = fv
		H = fs
		I = bI
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dW
	Eb = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[194])))
	fw = Fn10784(m, dW, mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fw
	if fw == 0 {
		C = fv
		D = fs
		E = bI
		goto e
	}
	dX = 0
	Ec = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)+uint32(_consts[158])))
	Ee = m.Env.PyDict_SetItem(m, Ed, mN, fw)
	a = m.M
	if Ee < dX {
		c = dX
		d = fv
		e = dX
		f = dX
		g = bI
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mO = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < mO {
		goto ah
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = mP
	if mP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
ah:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mQ = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < mQ {
		goto ai
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = mR
	if mR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
ai:
	mS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mS
	fA = m.G1
	Ef = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ef
	bJ = 1
	Eg = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[191])))
	Eh = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[192])))
	dY = Fn10778(m, Eg, b+80, bJ, Eh, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dY
	fB = 26
	if dY == mS {
		G = fB
		H = fy
		I = bJ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dY
	Ei = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[195])))
	fC = Fn10784(m, dY, mT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fC
	if fC == 0 {
		C = fB
		D = fy
		E = bJ
		goto e
	}
	dZ = 0
	Ej = m.G1
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[158])))
	El = m.Env.PyDict_SetItem(m, Ek, mT, fC)
	a = m.M
	if El < dZ {
		c = dZ
		d = fB
		e = dZ
		f = dZ
		g = bJ
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mU = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < mU {
		goto aj
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = mV
	if mV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
aj:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mW = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < mW {
		goto ak
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = mX
	if mX != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
ak:
	mY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mY
	fG = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Em
	bK = 1
	En = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[191])))
	Eo = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[192])))
	d0 = Fn10778(m, En, b+80, bK, Eo, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d0
	fH = 27
	if d0 == mY {
		G = fH
		H = fE
		I = bK
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d0
	Ep = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(Ep)+uint32(_consts[196])))
	fI = Fn10784(m, d0, mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fI
	if fI == 0 {
		C = fH
		D = fE
		E = bK
		goto e
	}
	d1 = 0
	Eq = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[158])))
	Es = m.Env.PyDict_SetItem(m, Er, mZ, fI)
	a = m.M
	if Es < d1 {
		c = d1
		d = fH
		e = d1
		f = d1
		g = bK
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m0 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < m0 {
		goto al
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = m1
	if m1 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
al:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m2 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < m2 {
		goto am
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = m3
	if m3 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
am:
	m4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = m4
	fM = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Et
	bL = 1
	Eu = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[191])))
	Ev = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[192])))
	d2 = Fn10778(m, Eu, b+80, bL, Ev, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d2
	fN = 28
	if d2 == m4 {
		G = fN
		H = fK
		I = bL
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d2
	Ew = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[197])))
	fO = Fn10784(m, d2, m5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fO
	if fO == 0 {
		C = fN
		D = fK
		E = bL
		goto e
	}
	d3 = 0
	Ex = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[158])))
	Ez = m.Env.PyDict_SetItem(m, Ey, m5, fO)
	a = m.M
	if Ez < d3 {
		c = d3
		d = fN
		e = d3
		f = d3
		g = bL
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m6 = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < m6 {
		goto an
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = m7
	if m7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
an:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m8 = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < m8 {
		goto ao
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = m9
	if m9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
ao:
	na = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = na
	fS = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = EA
	bM = 1
	EB = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[191])))
	EC = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[192])))
	d4 = Fn10778(m, EB, b+80, bM, EC, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d4
	fT = 29
	if d4 == na {
		G = fT
		H = fQ
		I = bM
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d4
	ED = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[198])))
	fU = Fn10784(m, d4, nb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fU
	if fU == 0 {
		q = fT
		r = fQ
		s = bM
		goto c
	}
	d5 = 0
	EE = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[158])))
	EG = m.Env.PyDict_SetItem(m, EF, nb, fU)
	a = m.M
	if EG < d5 {
		c = d5
		d = fT
		e = d5
		f = d5
		g = bM
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	nc = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < nc {
		goto ap
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = nd
	if nd != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
ap:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ne = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < ne {
		goto aq
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = nf
	if nf != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
aq:
	ng = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ng
	fY = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = EH
	bN = 1
	EI = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[191])))
	EJ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[192])))
	d6 = Fn10778(m, EI, b+80, bN, EJ, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d6
	fZ = 30
	if d6 == ng {
		G = fZ
		H = fW
		I = bN
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d6
	EK = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[199])))
	f0 = Fn10784(m, d6, nh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f0
	if f0 == 0 {
		q = fZ
		r = fW
		s = bN
		goto c
	}
	d7 = 0
	EL = m.G1
	EM = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[158])))
	EN = m.Env.PyDict_SetItem(m, EM, nh, f0)
	a = m.M
	if EN < d7 {
		c = d7
		d = fZ
		e = d7
		f = d7
		g = bN
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ni = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < ni {
		goto ar
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = nj
	if nj != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
ar:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nk = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < nk {
		goto as
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = nl
	if nl != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
as:
	nm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nm
	f4 = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = EO
	A = 1
	EP = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[201])))
	EQ = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[202])))
	d8 = Fn10778(m, EP, b+80, A, EQ, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d8
	f5 = 31
	if d8 == nm {
		G = f5
		H = f2
		I = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d8
	ER = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[200])))
	f6 = Fn10784(m, d8, nn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f6
	if f6 == 0 {
		q = f5
		r = f2
		s = A
		goto c
	}
	no = 0
	ES = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[158])))
	EU = m.Env.PyDict_SetItem(m, ET, nn, f6)
	a = m.M
	if EU < no {
		q = f5
		r = no
		s = A
		goto c
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	np = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < np {
		goto at
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = nq
	if nq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
at:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nr = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < nr {
		goto au
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = ns
	if ns != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
au:
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nt
	EV = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[186])))
	bO = Fn10785(m, EW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bO
	d9 = 33
	if bO == nt {
		G = d9
		H = f8
		I = A
		goto f
	}
	EX = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[186])))
	EY = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	nv = *(*int32)(unsafe.Add(a, uint32(EY)+72))
	if nv == 0 {
		goto dt
	}
	EZ = m.T0[nv].(func(*base.Module, int32, int32) int32)(m, bO, nu)
	a = m.M
	ga = EZ
du:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ga
	if ga == 0 {
		q = d9
		r = f8
		s = A
		goto c
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nw = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < nw {
		goto av
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = nx
	if nx != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
av:
	ny = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ny
	E1 = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	E3 = *(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[203])))
	nz = m.Env.PyObject_HasAttrWithError(m, E2, E3)
	a = m.M
	if nz == -1 {
		q = d9
		r = ny
		s = A
		goto c
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	nA = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < nA {
		goto aw
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = nB
	if nB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
aw:
	E4 = m.G30
	E5 = m.G31
	if nz != 0 {
		goto dv
	}
	bP = E4
dw:
	nC = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < nC {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = nC + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bP
	nD = 0
	nE = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[158])))
	E7 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[204])))
	E8 = m.Env.PyDict_SetItem(m, E6, E7, bP)
	a = m.M
	if E8 < nD {
		q = d9
		r = nD
		s = A
		goto c
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	nF = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < nF {
		goto ax
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = nG
	if nG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
ax:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ge
	E9 = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[204])))
	ak = Fn10785(m, Fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	nH = 35
	if ak == ge {
		q = nH
		r = ge
		s = A
		goto c
	}
	Fb = m.G31
	if ak == Fb {
		goto ay
	}
	Fc = m.G30
	if ak == Fc {
		goto ay
	}
	Fd = m.G5
	if ak != Fd {
		goto dy
	}
ay:
	Fe = m.G31
	ea = ak
	nK = base.B2i32(ak != Fe)
dz:
	nL = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < nL {
		goto az
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = nM
	if nM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
az:
	nN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nN
	if nK != 0 {
		goto w
	}
	bQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10779(m, bQ, b+64, b+68, b+76)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Fg = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[184])))
	bR = Fn10785(m, Fh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	if bR != 0 {
		goto dA
	}
	Fi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ec = Fi
x:
	Fn10759(m, ec)
	a = m.M
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bS
	Fy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10759(m, Fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	Fz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10759(m, Fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS
	FA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10759(m, FA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bS
	FB = m.G67
	FC = *(*int32)(unsafe.Add(a, uint32(FB)))
	FD = Fn10780(m, bQ, FC)
	a = m.M
	if FD != 0 {
		goto dB
	}
	n0 = 37
dC:
	FI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	FJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	FK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10783(m, bQ, FI, FJ, FK)
	a = m.M
	P = bS
	Q = n0
	R = A
	goto j
ab:
	DD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10759(m, DD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	DE = m.G3
	DF = *(*int32)(unsafe.Add(a, uint32(DE)))
	DG = Fn10780(m, bF, DF)
	a = m.M
	if DG != 0 {
		goto dD
	}
	mA = 19
dE:
	DL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	DM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	DN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10783(m, bF, DL, DM, DN)
	a = m.M
	P = 0
	Q = mA
	R = v
	goto j
dF:
	DO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10759(m, DO)
	a = m.M
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fg
	DP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10759(m, DP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fg
	DQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10759(m, DQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fg
	DR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	DS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	DT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10783(m, bF, DR, DS, DT)
	a = m.M
	goto ds
dD:
	dR = m.G1
	Fn10781(m, dR+20598, 19, dR+884)
	a = m.M
	Fn10782(m, bF, b+72, b+60, b+56)
	a = m.M
	DH = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[158])))
	DI = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[189])))
	DJ = m.G5
	DK = m.Env.PyDict_SetItem(m, DH, DI, DJ)
	a = m.M
	if 0 <= DK {
		goto dF
	}
	mA = 21
	goto dE
g:
	P = 0
	Q = J
	R = i
	goto j
n:
	c = N
	d = gv
	e = ey
	f = 0
	g = i
	goto a
b:
	kd = 0
	c = kd
	d = o
	e = kd
	f = kd
	g = p
	goto a
aA:
	c = aA
	d = g1
	e = A3
	f = 0
	g = i
	goto a
o:
	c = 0
	d = 768
	e = h
	f = ex
	g = n
	goto a
dG:
	WQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	WR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10796(m, WR, a7)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	zq = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < zq {
		goto aB
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = zr
	if zr != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
aB:
	zs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = zs
	zt = m.G1
	WS = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[158])))
	WT = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[205])))
	WU = m.Env.PyDict_SetItem(m, WS, WT, a7)
	a = m.M
	if zs <= WU {
		goto dH
	}
	c = 0
	d = zo
	e = j
	f = a7
	g = k
	goto a
f:
	zp = 0
	c = zp
	d = G
	e = H
	f = zp
	g = I
	goto a
dt:
	E0 = m.Env.PyObject_GetAttr(m, bO, nu)
	a = m.M
	ga = E0
	goto du
dv:
	bP = E5
	goto dw
dy:
	nI = 0
	nJ = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	if nJ < nI {
		q = nH
		r = nI
		s = A
		goto c
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ea = Ff
	nK = base.B2i32(nJ == 0)
	goto dz
w:
	bT = m.G1
	n1 = 0
	FR = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[206])))
	FS = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[207])))
	FT = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[158])))
	FU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[208])))
	gj = Fn10787(m, bT+828480, n1, FR, FS, FT, FU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gj
	n2 = 42
	if gj == n1 {
		q = n2
		r = nN
		s = A
		goto c
	}
	FV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gj)
	a = m.M
	n3 = 0
	n4 = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[158])))
	FX = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[206])))
	FY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	FZ = m.Env.PyDict_SetItem(m, FW, FX, FY)
	a = m.M
	if FZ < n3 {
		q = n2
		r = n3
		s = A
		goto c
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n5 = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < n5 {
		goto aC
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = n6
	if n6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
aC:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ee
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[190])))
	bU = Fn10785(m, F1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bU
	bV = 53
	if bU == ee {
		G = bV
		H = ee
		I = A
		goto f
	}
	F2 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[209])))
	F3 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	n8 = *(*int32)(unsafe.Add(a, uint32(F3)+72))
	if n8 == 0 {
		goto dI
	}
	F4 = m.T0[n8].(func(*base.Module, int32, int32) int32)(m, bU, n7)
	a = m.M
	bi = F4
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	if bi == 0 {
		q = bV
		r = ee
		s = A
		goto c
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n9 = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < n9 {
		goto aD
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = oa
	if oa != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
aD:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	ef = 1
	ob = m.Env.PyTuple_FromArray(m, b+80, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ob
	if ob == bW {
		P = bW
		Q = bV
		R = ef
		goto j
	}
	oc = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < oc {
		goto aE
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = od
	if od != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aE:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	oe = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < oe {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = oe + 1
dK:
	of = Fn10788(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = of
	if of == 0 {
		P = bW
		Q = bV
		R = ef
		goto j
	}
	og = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < og {
		goto aF
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = oh
	if oh != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aF:
	F6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gm = Fn10789(m, F6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gm
	gn = 0
	if gm == gn {
		c = bW
		d = bV
		e = gn
		f = gn
		g = ef
		goto a
	}
	gp = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	oi = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[210])))
	F8 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[207])))
	F9 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[211])))
	gq = Fn10790(m, gm, F7, oi, oi, F8, F9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gq
	if gq != 0 {
		goto dL
	}
	hK = 53
	hL = 0
aG:
	iR = hK
	iS = 0
	iT = hL
	iU = 1
aH:
	bw = 0
	km = iR
	bx = iS
	by = iT
	kn = iU
	goto F
dA:
	Fj = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[212])))
	Fk = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(Fk)+72))
	if nP == 0 {
		goto dM
	}
	Fl = m.T0[nP].(func(*base.Module, int32, int32) int32)(m, bR, nO)
	a = m.M
	bs = Fl
dN:
	if bs != 0 {
		goto dO
	}
	ec = 0
	goto x
dM:
	Fm = m.Env.PyObject_GetAttr(m, bR, nO)
	a = m.M
	bs = Fm
	goto dN
dO:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nQ = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < nQ {
		goto aI
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = nR
	if nR != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
aI:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gg
	Fn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Fn
	Fo = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Fp
	Fq = Fn10786(m, bs, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Fq
	Fr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10759(m, Fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gg
	nS = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < nS {
		goto aJ
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = nT
	if nT != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aJ:
	nU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nU
	nV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if nV == nU {
		ec = gg
		goto x
	}
	nW = 0
	nX = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[158])))
	Ft = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[213])))
	Fu = m.Env.PyDict_SetItem(m, Fs, Ft, nV)
	a = m.M
	if Fu < nW {
		ec = nW
		goto x
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	nY = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < nY {
		goto aK
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = nZ
	if nZ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
aK:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eb
	Fv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10759(m, Fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eb
	Fw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10759(m, Fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eb
	Fx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10759(m, Fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eb
	goto w
dP:
	FL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10759(m, FL)
	a = m.M
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gi
	FM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10759(m, FM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gi
	FN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10759(m, FN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gi
	FO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	FP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	FQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10783(m, bQ, FO, FP, FQ)
	a = m.M
	goto w
dB:
	ed = m.G1
	Fn10781(m, ed+20598, 37, ed+884)
	a = m.M
	Fn10782(m, bQ, b+60, b+52, b+56)
	a = m.M
	FE = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[158])))
	FF = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[204])))
	FG = m.G30
	FH = m.Env.PyDict_SetItem(m, FE, FF, FG)
	a = m.M
	if 0 <= FH {
		goto dP
	}
	n0 = 40
	goto dC
dI:
	F5 = m.Env.PyObject_GetAttr(m, bU, n7)
	a = m.M
	bi = F5
	goto dJ
dQ:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Td = *(*int32)(unsafe.Add(a, uint32(iV)+4))
	Te = m.G9
	Tf = m.G1
	w6 = *(*int32)(unsafe.Add(a, uint32(Tf)+uint32(_consts[214])))
	if Td != Te {
		goto dR
	}
	Tg = m.G31
	Th = m.Env.PyDict_SetItem(m, iV, w6, Tg)
	a = m.M
	w7 = Th
dS:
	ev = 0
	k = 1
	if ev <= w7 {
		goto dT
	}
	c = ev
	d = 941
	e = j
	f = 0
	g = k
	goto a
dU:
	n = 1
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[215])))
	Pw = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[207])))
	ui = 0
	h = Fn10790(m, hJ, ab, uh, uh, Pw, ui)
	a = m.M
	if h == ui {
		o = 768
		p = n
		goto b
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == hM {
		eo = hM
		goto dV
	}
	uj = 0
	Px = m.G1
	Py = m.Env.PyDict_SetItemString(m, h, Px+104136, hM)
	a = m.M
	if Py < uj {
		ex = uj
		goto o
	}
	Pz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eo = Pz
dV:
	uk = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < uk {
		goto aL
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = ul
	if ul != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
aL:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ep
	um = m.Env.PyList_New(m, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = um
	if um == ep {
		ex = ep
		goto o
	}
	PA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	PB = m.G9
	un = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[170])))
	up = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[216])))
	if PA != PB {
		goto dW
	}
	PC = m.Env.PyDict_SetItem(m, h, up, uo)
	a = m.M
	uq = PC
dX:
	ur = 0
	if ur <= uq {
		goto dY
	}
	c = ur
	d = 771
	e = h
	f = 0
	g = n
	goto a
dL:
	Ga = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Ga == gr {
		eg = gr
		goto aM
	}
	oj = 0
	Gb = m.G1
	Gc = m.Env.PyDict_SetItemString(m, gq, Gb+104136, gr)
	a = m.M
	if oj <= Gc {
		goto dZ
	}
	P = oj
	Q = 53
	R = 1
	goto j
aM:
	ok = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < ok {
		goto aN
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = ol
	if ol != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
aN:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eh
	om = m.Env.PyList_New(m, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = om
	i = 1
	if om == eh {
		q = 53
		r = eh
		s = i
		goto c
	}
	on = 59
	gs = 0
	bX = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[217])))
	Gf = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[207])))
	Gg = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[158])))
	Gh = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[218])))
	L = Fn10787(m, bX+828496, gs, Ge, Gf, Gg, Gh)
	a = m.M
	if L == gs {
		q = on
		r = gs
		s = i
		goto c
	}
	Gi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	Gj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Gk = m.Env.PyList_Append(m, Gj, L)
	a = m.M
	Gl = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = gt
	oo = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < oo {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = oo + 1
d0:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Gm = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	Gn = m.G9
	Go = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[220])))
	if Gm != Gn {
		goto d1
	}
	Gp = m.Env.PyDict_SetItem(m, gu, op, L)
	a = m.M
	oq = Gp
d2:
	or = 0
	if or <= oq {
		goto d3
	}
	c = L
	d = on
	e = or
	f = 0
	g = i
	goto a
dZ:
	Gd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eg = Gd
	goto aM
d1:
	Gq = m.Env.PyObject_SetItem(m, gu, op, L)
	a = m.M
	oq = Gq
	goto d2
d3:
	os = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < os {
		goto aO
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ot
	if ot != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aO:
	gv = 69
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		J = gv
		goto g
	}
	ou = 0
	Gr = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[221])))
	Gt = m.G5
	Gu = m.Env.PyDict_SetItem(m, N, Gs, Gt)
	a = m.M
	if Gu < ou {
		ey = ou
		goto n
	}
	ov = 0
	Gv = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[222])))
	Gx = m.G5
	Gy = m.Env.PyDict_SetItem(m, N, Gw, Gx)
	a = m.M
	if Gy < ov {
		ey = ov
		goto n
	}
	ow = 0
	Gz = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[223])))
	GB = m.G5
	GC = m.Env.PyDict_SetItem(m, N, GA, GB)
	a = m.M
	if GC < ow {
		ey = ow
		goto n
	}
	gw = 0
	bY = m.G1
	GD = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[224])))
	GE = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[207])))
	GF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[158])))
	GG = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[225])))
	O = Fn10787(m, bY+828512, gw, GD, GE, GF, GG)
	a = m.M
	if O == gw {
		ey = gw
		goto n
	}
	GH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	GI = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(O)+64)) = gx
	ox = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < ox {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = ox + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(O)+68)) = N
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bZ {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bZ + 1
	if bZ == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bZ
	if bZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	GJ = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	GK = m.G9
	GL = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(GL)+uint32(_consts[226])))
	if GJ != GK {
		goto d5
	}
	GM = m.Env.PyDict_SetItem(m, gy, oy, O)
	a = m.M
	oz = GM
d6:
	oA = 0
	if oA <= oz {
		goto d7
	}
	c = 0
	d = gv
	e = O
	f = oA
	g = i
	goto a
d5:
	GN = m.Env.PyObject_SetItem(m, gy, oy, O)
	a = m.M
	oz = GN
	goto d6
d7:
	oB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < oB {
		goto aP
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = oC
	if oC != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aP:
	gz = 75
	b0 = m.G1
	oD = 0
	GO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[227])))
	GP = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[207])))
	GQ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[158])))
	GR = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[228])))
	w = Fn10787(m, b0+828528, oD, GO, GP, GQ, GR)
	a = m.M
	if w == oD {
		o = gz
		p = i
		goto b
	}
	GS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	b1 = 0
	GT = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[229])))
	oE = m.Env.PyObject_CallObject(m, GU, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = oE
	if oE == 0 {
		c = 0
		d = gz
		e = w
		f = b1
		g = i
		goto a
	}
	GV = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[193])))
	al = Fn10785(m, GW)
	a = m.M
	if al == 0 {
		c = 0
		d = 79
		e = w
		f = b1
		g = i
		goto a
	}
	GX = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[230])))
	GY = *(*int32)(unsafe.Add(a, uint32(al)+4))
	oG = *(*int32)(unsafe.Add(a, uint32(GY)+72))
	if oG == 0 {
		goto d8
	}
	GZ = m.T0[oG].(func(*base.Module, int32, int32) int32)(m, al, oF)
	a = m.M
	gA = GZ
d9:
	if gA != 0 {
		goto ea
	}
	c = al
	d = 79
	e = w
	f = b1
	g = i
	goto a
d8:
	G4 = m.Env.PyObject_GetAttr(m, al, oF)
	a = m.M
	gA = G4
	goto d9
ea:
	oH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oH {
		goto aQ
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = oI
	if oI != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aQ:
	Ha = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(Ha)+8)) = gA
	Hb = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[193])))
	am = Fn10785(m, Hc)
	a = m.M
	if am == 0 {
		c = 0
		d = 80
		e = w
		f = b1
		g = i
		goto a
	}
	Hd = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[231])))
	He = *(*int32)(unsafe.Add(a, uint32(am)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(He)+72))
	if oK == 0 {
		goto eb
	}
	Hf = m.T0[oK].(func(*base.Module, int32, int32) int32)(m, am, oJ)
	a = m.M
	gB = Hf
ec:
	if gB != 0 {
		goto ed
	}
	c = 0
	d = 80
	e = w
	f = am
	g = i
	goto a
eb:
	Hg = m.Env.PyObject_GetAttr(m, am, oJ)
	a = m.M
	gB = Hg
	goto ec
ed:
	oL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < oL {
		goto aR
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = oM
	if oM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aR:
	Hh = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(Hh)+12)) = gB
	Hi = m.G2
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = Hi + 6660
	gC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Hj = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	Hk = m.G9
	Hl = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[232])))
	if Hj != Hk {
		goto ee
	}
	Hm = m.Env.PyDict_SetItem(m, gC, oN, w)
	a = m.M
	oO = Hm
ef:
	oP = 0
	if oP <= oO {
		goto eg
	}
	c = 0
	d = gz
	e = w
	f = oP
	g = i
	goto a
ee:
	Hn = m.Env.PyObject_SetItem(m, gC, oN, w)
	a = m.M
	oO = Hn
	goto ef
eg:
	oQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < oQ {
		goto aS
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = oR
	if oR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aS:
	oS = 94
	b2 = m.G1
	oT = 0
	Ho = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[233])))
	Hp = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[207])))
	Hq = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[158])))
	Hr = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[234])))
	T = Fn10787(m, b2+828544, oT, Ho, Hp, Hq, Hr)
	a = m.M
	if T == oT {
		o = oS
		p = i
		goto b
	}
	Hs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	Ht = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = gD
	oU = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < oU {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = oU + 1
eh:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Hu = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	Hv = m.G9
	Hw = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[236])))
	if Hu != Hv {
		goto ei
	}
	Hx = m.Env.PyDict_SetItem(m, gE, oV, T)
	a = m.M
	oW = Hx
ej:
	oX = 0
	if oX <= oW {
		goto ek
	}
	c = 0
	d = oS
	e = T
	f = oX
	g = i
	goto a
ei:
	Hy = m.Env.PyObject_SetItem(m, gE, oV, T)
	a = m.M
	oW = Hy
	goto ej
ek:
	oY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < oY {
		goto aT
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = oZ
	if oZ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aT:
	o0 = 100
	b3 = m.G1
	o1 = 0
	Hz = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[237])))
	HA = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[207])))
	HB = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[158])))
	HC = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[238])))
	U = Fn10787(m, b3+828560, o1, Hz, HA, HB, HC)
	a = m.M
	if U == o1 {
		o = o0
		p = i
		goto b
	}
	HD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	HE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	HF = m.Env.PyList_Append(m, HE, U)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	HG = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	HH = m.G9
	HI = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[239])))
	if HG != HH {
		goto el
	}
	HJ = m.Env.PyDict_SetItem(m, gF, o2, U)
	a = m.M
	o3 = HJ
em:
	o4 = 0
	if o4 <= o3 {
		goto en
	}
	c = 0
	d = o0
	e = U
	f = o4
	g = i
	goto a
el:
	HK = m.Env.PyObject_SetItem(m, gF, o2, U)
	a = m.M
	o3 = HK
	goto em
en:
	o5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < o5 {
		goto aU
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = o6
	if o6 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aU:
	o7 = 111
	b4 = m.G1
	o8 = 0
	HL = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[240])))
	HM = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[207])))
	HN = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[158])))
	HO = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[241])))
	an = Fn10787(m, b4+828576, o8, HL, HM, HN, HO)
	a = m.M
	if an == o8 {
		o = o7
		p = i
		goto b
	}
	HP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	HQ = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	HR = m.G9
	HS = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[242])))
	if HQ != HR {
		goto eo
	}
	HT = m.Env.PyDict_SetItem(m, gG, o9, an)
	a = m.M
	pa = HT
ep:
	pb = 0
	if pb <= pa {
		goto eq
	}
	c = 0
	d = o7
	e = an
	f = pb
	g = i
	goto a
eo:
	HU = m.Env.PyObject_SetItem(m, gG, o9, an)
	a = m.M
	pa = HU
	goto ep
eq:
	pc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < pc {
		goto aV
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = pd
	if pd != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aV:
	pe = 119
	b5 = m.G1
	pf = 0
	HV = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[243])))
	HW = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[207])))
	HX = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[158])))
	HY = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[244])))
	ao = Fn10787(m, b5+828592, pf, HV, HW, HX, HY)
	a = m.M
	if ao == pf {
		o = pe
		p = i
		goto b
	}
	HZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H0 = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	H1 = m.G9
	H2 = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[245])))
	if H0 != H1 {
		goto er
	}
	H3 = m.Env.PyDict_SetItem(m, gH, pg, ao)
	a = m.M
	ph = H3
es:
	pi = 0
	if pi <= ph {
		goto et
	}
	c = 0
	d = pe
	e = ao
	f = pi
	g = i
	goto a
er:
	H4 = m.Env.PyObject_SetItem(m, gH, pg, ao)
	a = m.M
	ph = H4
	goto es
et:
	pj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < pj {
		goto aW
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = pk
	if pk != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aW:
	pl = 127
	b6 = m.G1
	pm = 0
	H5 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[246])))
	H6 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[207])))
	H7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[158])))
	H8 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[247])))
	ap = Fn10787(m, b6+828608, pm, H5, H6, H7, H8)
	a = m.M
	if ap == pm {
		o = pl
		p = i
		goto b
	}
	H9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ia = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	Ib = m.G9
	Ic = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[248])))
	if Ia != Ib {
		goto eu
	}
	Id = m.Env.PyDict_SetItem(m, gI, pn, ap)
	a = m.M
	po = Id
ev:
	pp = 0
	if pp <= po {
		goto ew
	}
	c = 0
	d = pl
	e = ap
	f = pp
	g = i
	goto a
eu:
	Ie = m.Env.PyObject_SetItem(m, gI, pn, ap)
	a = m.M
	po = Ie
	goto ev
ew:
	pq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < pq {
		goto aX
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = pr
	if pr != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aX:
	ps = 130
	b7 = m.G1
	pt = 0
	If = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[249])))
	Ig = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[207])))
	Ih = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[158])))
	Ii = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[250])))
	aq = Fn10787(m, b7+828624, pt, If, Ig, Ih, Ii)
	a = m.M
	if aq == pt {
		o = ps
		p = i
		goto b
	}
	Ij = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ik = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	Il = m.G9
	Im = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[251])))
	if Ik != Il {
		goto ex
	}
	In = m.Env.PyDict_SetItem(m, gJ, pu, aq)
	a = m.M
	pv = In
ey:
	pw = 0
	if pw <= pv {
		goto ez
	}
	c = 0
	d = ps
	e = aq
	f = pw
	g = i
	goto a
ex:
	Io = m.Env.PyObject_SetItem(m, gJ, pu, aq)
	a = m.M
	pv = Io
	goto ey
ez:
	px = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < px {
		goto aY
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = py
	if py != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aY:
	pz = 142
	b8 = m.G1
	pA = 0
	Ip = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[252])))
	Iq = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[207])))
	Ir = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[158])))
	Is = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[253])))
	ar = Fn10787(m, b8+828640, pA, Ip, Iq, Ir, Is)
	a = m.M
	if ar == pA {
		o = pz
		p = i
		goto b
	}
	It = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Iu = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	Iv = m.G9
	Iw = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[254])))
	if Iu != Iv {
		goto eA
	}
	Ix = m.Env.PyDict_SetItem(m, gK, pB, ar)
	a = m.M
	pC = Ix
eB:
	pD = 0
	if pD <= pC {
		goto eC
	}
	c = 0
	d = pz
	e = ar
	f = pD
	g = i
	goto a
eA:
	Iy = m.Env.PyObject_SetItem(m, gK, pB, ar)
	a = m.M
	pC = Iy
	goto eB
eC:
	pE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < pE {
		goto aZ
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = pF
	if pF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aZ:
	gL = 160
	b9 = m.G1
	pG = 0
	Iz = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[255])))
	IA = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[207])))
	IB = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[158])))
	IC = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[256])))
	x = Fn10787(m, b9+828656, pG, Iz, IA, IB, IC)
	a = m.M
	if x == pG {
		o = gL
		p = i
		goto b
	}
	ID = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	ca = 0
	IE = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[229])))
	pH = m.Env.PyObject_CallObject(m, IF, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = pH
	if pH == 0 {
		c = 0
		d = gL
		e = x
		f = ca
		g = i
		goto a
	}
	IG = m.G1
	IH = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[193])))
	as = Fn10785(m, IH)
	a = m.M
	if as == 0 {
		c = 0
		d = 162
		e = x
		f = ca
		g = i
		goto a
	}
	II = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[230])))
	IJ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	pJ = *(*int32)(unsafe.Add(a, uint32(IJ)+72))
	if pJ == 0 {
		goto eD
	}
	IK = m.T0[pJ].(func(*base.Module, int32, int32) int32)(m, as, pI)
	a = m.M
	gM = IK
eE:
	if gM != 0 {
		goto eF
	}
	c = as
	d = 162
	e = x
	f = ca
	g = i
	goto a
eD:
	IL = m.Env.PyObject_GetAttr(m, as, pI)
	a = m.M
	gM = IL
	goto eE
eF:
	pK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < pK {
		goto a0
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = pL
	if pL != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a0:
	IM = *(*int32)(unsafe.Add(a, uint32(x)+56))
	*(*int32)(unsafe.Add(a, uint32(IM)+8)) = gM
	IN = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[193])))
	at = Fn10785(m, IO)
	a = m.M
	if at == 0 {
		c = 0
		d = 163
		e = x
		f = ca
		g = i
		goto a
	}
	IP = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[231])))
	IQ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(IQ)+72))
	if pN == 0 {
		goto eG
	}
	IR = m.T0[pN].(func(*base.Module, int32, int32) int32)(m, at, pM)
	a = m.M
	gN = IR
eH:
	if gN != 0 {
		goto eI
	}
	c = 0
	d = 163
	e = x
	f = at
	g = i
	goto a
eG:
	IS = m.Env.PyObject_GetAttr(m, at, pM)
	a = m.M
	gN = IS
	goto eH
eI:
	pO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < pO {
		goto a1
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = pP
	if pP != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a1:
	IT = *(*int32)(unsafe.Add(a, uint32(x)+56))
	*(*int32)(unsafe.Add(a, uint32(IT)+12)) = gN
	IU = m.G2
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = IU + 6661
	gO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	IV = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	IW = m.G9
	IX = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[257])))
	if IV != IW {
		goto eJ
	}
	IY = m.Env.PyDict_SetItem(m, gO, pQ, x)
	a = m.M
	pR = IY
eK:
	pS = 0
	if pS <= pR {
		goto eL
	}
	c = 0
	d = gL
	e = x
	f = pS
	g = i
	goto a
eJ:
	IZ = m.Env.PyObject_SetItem(m, gO, pQ, x)
	a = m.M
	pR = IZ
	goto eK
eL:
	pT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < pT {
		goto a2
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = pU
	if pU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a2:
	gP = 168
	cb = m.G1
	pV = 0
	I0 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[258])))
	I1 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[207])))
	I2 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[158])))
	I3 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[259])))
	y = Fn10787(m, cb+828672, pV, I0, I1, I2, I3)
	a = m.M
	if y == pV {
		o = gP
		p = i
		goto b
	}
	I4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	cc = 0
	I5 = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[229])))
	pW = m.Env.PyObject_CallObject(m, I6, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = pW
	if pW == 0 {
		c = 0
		d = gP
		e = y
		f = cc
		g = i
		goto a
	}
	I7 = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[193])))
	au = Fn10785(m, I8)
	a = m.M
	if au == 0 {
		c = 0
		d = 171
		e = y
		f = cc
		g = i
		goto a
	}
	I9 = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[230])))
	Ja = *(*int32)(unsafe.Add(a, uint32(au)+4))
	pY = *(*int32)(unsafe.Add(a, uint32(Ja)+72))
	if pY == 0 {
		goto eM
	}
	Jb = m.T0[pY].(func(*base.Module, int32, int32) int32)(m, au, pX)
	a = m.M
	gQ = Jb
eN:
	if gQ != 0 {
		goto eO
	}
	c = au
	d = 171
	e = y
	f = cc
	g = i
	goto a
eM:
	Jc = m.Env.PyObject_GetAttr(m, au, pX)
	a = m.M
	gQ = Jc
	goto eN
eO:
	pZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < pZ {
		goto a3
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = p0
	if p0 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a3:
	Jd = *(*int32)(unsafe.Add(a, uint32(y)+56))
	*(*int32)(unsafe.Add(a, uint32(Jd)+8)) = gQ
	Je = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[193])))
	av = Fn10785(m, Jf)
	a = m.M
	if av == 0 {
		c = 0
		d = 172
		e = y
		f = cc
		g = i
		goto a
	}
	Jg = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[231])))
	Jh = *(*int32)(unsafe.Add(a, uint32(av)+4))
	p2 = *(*int32)(unsafe.Add(a, uint32(Jh)+72))
	if p2 == 0 {
		goto eP
	}
	Ji = m.T0[p2].(func(*base.Module, int32, int32) int32)(m, av, p1)
	a = m.M
	gR = Ji
eQ:
	if gR != 0 {
		goto eR
	}
	c = 0
	d = 172
	e = y
	f = av
	g = i
	goto a
eP:
	Jj = m.Env.PyObject_GetAttr(m, av, p1)
	a = m.M
	gR = Jj
	goto eQ
eR:
	p3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < p3 {
		goto a4
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = p4
	if p4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a4:
	Jk = *(*int32)(unsafe.Add(a, uint32(y)+56))
	*(*int32)(unsafe.Add(a, uint32(Jk)+12)) = gR
	Jl = m.G2
	*(*int32)(unsafe.Add(a, uint32(y)+72)) = Jl + 6662
	gS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Jm = *(*int32)(unsafe.Add(a, uint32(gS)+4))
	Jn = m.G9
	Jo = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[260])))
	if Jm != Jn {
		goto eS
	}
	Jp = m.Env.PyDict_SetItem(m, gS, p5, y)
	a = m.M
	p6 = Jp
eT:
	p7 = 0
	if p7 <= p6 {
		goto eU
	}
	c = 0
	d = gP
	e = y
	f = p7
	g = i
	goto a
eS:
	Jq = m.Env.PyObject_SetItem(m, gS, p5, y)
	a = m.M
	p6 = Jq
	goto eT
eU:
	p8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < p8 {
		goto a5
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = p9
	if p9 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a5:
	gT = 219
	cd = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[261])))
	Js = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[207])))
	Jt = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[158])))
	Ju = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[262])))
	z = Fn10787(m, cd+828688, 8, Jr, Js, Jt, Ju)
	a = m.M
	if z == 0 {
		J = gT
		goto g
	}
	Jv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	ce = 0
	Jw = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[229])))
	qa = m.Env.PyObject_CallObject(m, Jx, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = qa
	if qa == 0 {
		c = 0
		d = gT
		e = z
		f = ce
		g = i
		goto a
	}
	Jy = m.G1
	Jz = *(*int32)(unsafe.Add(a, uint32(Jy)+uint32(_consts[193])))
	aw = Fn10785(m, Jz)
	a = m.M
	if aw == 0 {
		c = 0
		d = 222
		e = z
		f = ce
		g = i
		goto a
	}
	JA = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(JA)+uint32(_consts[230])))
	JB = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	qc = *(*int32)(unsafe.Add(a, uint32(JB)+72))
	if qc == 0 {
		goto eV
	}
	JC = m.T0[qc].(func(*base.Module, int32, int32) int32)(m, aw, qb)
	a = m.M
	gU = JC
eW:
	if gU != 0 {
		goto eX
	}
	c = aw
	d = 222
	e = z
	f = ce
	g = i
	goto a
eV:
	JD = m.Env.PyObject_GetAttr(m, aw, qb)
	a = m.M
	gU = JD
	goto eW
eX:
	qd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < qd {
		goto a6
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = qe
	if qe != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a6:
	JE = *(*int32)(unsafe.Add(a, uint32(z)+56))
	*(*int32)(unsafe.Add(a, uint32(JE)+8)) = gU
	JF = m.G1
	JG = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[193])))
	ax = Fn10785(m, JG)
	a = m.M
	if ax == 0 {
		c = 0
		d = 223
		e = z
		f = ce
		g = i
		goto a
	}
	JH = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[231])))
	JI = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	qg = *(*int32)(unsafe.Add(a, uint32(JI)+72))
	if qg == 0 {
		goto eY
	}
	JJ = m.T0[qg].(func(*base.Module, int32, int32) int32)(m, ax, qf)
	a = m.M
	gV = JJ
eZ:
	if gV != 0 {
		goto e0
	}
	c = 0
	d = 223
	e = z
	f = ax
	g = i
	goto a
eY:
	JK = m.Env.PyObject_GetAttr(m, ax, qf)
	a = m.M
	gV = JK
	goto eZ
e0:
	qh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < qh {
		goto a7
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = qi
	if qi != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a7:
	JL = *(*int32)(unsafe.Add(a, uint32(z)+56))
	*(*int32)(unsafe.Add(a, uint32(JL)+12)) = gV
	JM = m.G2
	*(*int32)(unsafe.Add(a, uint32(z)+72)) = JM + 6663
	gW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	JN = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	JO = m.G9
	JP = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[263])))
	if JN != JO {
		goto e1
	}
	JQ = m.Env.PyDict_SetItem(m, gW, qj, z)
	a = m.M
	qk = JQ
e2:
	ql = 0
	if ql <= qk {
		goto e3
	}
	c = 0
	d = gT
	e = z
	f = ql
	g = i
	goto a
e1:
	JR = m.Env.PyObject_SetItem(m, gW, qj, z)
	a = m.M
	qk = JR
	goto e2
e3:
	qm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < qm {
		goto a8
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = qn
	if qn != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a8:
	qo = 267
	cf = m.G1
	qp = 0
	JS = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[264])))
	JT = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[207])))
	JU = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[158])))
	JV = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[265])))
	ay = Fn10787(m, cf+828704, qp, JS, JT, JU, JV)
	a = m.M
	if ay == qp {
		o = qo
		p = i
		goto b
	}
	JW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	JX = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	JY = m.G9
	JZ = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(JZ)+uint32(_consts[266])))
	if JX != JY {
		goto e4
	}
	J0 = m.Env.PyDict_SetItem(m, gX, qq, ay)
	a = m.M
	qr = J0
e5:
	qs = 0
	if qs <= qr {
		goto e6
	}
	c = 0
	d = qo
	e = ay
	f = qs
	g = i
	goto a
e4:
	J1 = m.Env.PyObject_SetItem(m, gX, qq, ay)
	a = m.M
	qr = J1
	goto e5
e6:
	qt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < qt {
		goto a9
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = qu
	if qu != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a9:
	ei = 281
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		J = ei
		goto g
	}
	qv = 0
	J2 = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(J2)+uint32(_consts[223])))
	J4 = m.G5
	J5 = m.Env.PyDict_SetItem(m, V, J3, J4)
	a = m.M
	if !(qv <= J5) {
		c = 0
		d = ei
		e = V
		f = qv
		g = i
		goto a
	}
	qw = 0
	cg = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[267])))
	J7 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[207])))
	J8 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[158])))
	J9 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[268])))
	W = Fn10787(m, cg+828720, qw, J6, J7, J8, J9)
	a = m.M
	if W == 0 {
		c = 0
		d = ei
		e = V
		f = qw
		g = i
		goto a
	}
	Ka = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+68)) = V
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ch {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ch + 1
	if ch == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
z:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Kb = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	Kc = m.G9
	Kd = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[269])))
	if Kb != Kc {
		goto e7
	}
	Ke = m.Env.PyDict_SetItem(m, gY, qx, W)
	a = m.M
	qy = Ke
e8:
	qz = 0
	if qz <= qy {
		goto e9
	}
	c = W
	d = ei
	e = qz
	f = 0
	g = i
	goto a
e7:
	Kf = m.Env.PyObject_SetItem(m, gY, qx, W)
	a = m.M
	qy = Kf
	goto e8
e9:
	qA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < qA {
		goto ba
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = qB
	if qB != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ba:
	qC = 296
	gZ = 0
	ci = m.G1
	Kg = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[270])))
	Kh = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[207])))
	Ki = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[158])))
	Kj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[271])))
	az = Fn10787(m, ci+828736, gZ, Kg, Kh, Ki, Kj)
	a = m.M
	if az == gZ {
		q = qC
		r = gZ
		s = i
		goto c
	}
	Kk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Kl = *(*int32)(unsafe.Add(a, uint32(g0)+4))
	Km = m.G9
	Kn = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[272])))
	if Kl != Km {
		goto fa
	}
	Ko = m.Env.PyDict_SetItem(m, g0, qD, az)
	a = m.M
	qE = Ko
fb:
	qF = 0
	if qF <= qE {
		goto fc
	}
	c = az
	d = qC
	e = qF
	f = 0
	g = i
	goto a
fa:
	Kp = m.Env.PyObject_SetItem(m, g0, qD, az)
	a = m.M
	qE = Kp
	goto fb
fc:
	qG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < qG {
		goto bb
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = qH
	if qH != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bb:
	g1 = 315
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		J = g1
		goto g
	}
	qI = 0
	Kq = m.G1
	Kr = *(*int32)(unsafe.Add(a, uint32(Kq)+uint32(_consts[223])))
	Ks = m.G5
	Kt = m.Env.PyDict_SetItem(m, aA, Kr, Ks)
	a = m.M
	if Kt < qI {
		A3 = qI
		goto aA
	}
	g2 = 0
	cj = m.G1
	Ku = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[273])))
	Kv = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[207])))
	Kw = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[158])))
	Kx = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[274])))
	X = Fn10787(m, cj+828752, g2, Ku, Kv, Kw, Kx)
	a = m.M
	if X == g2 {
		A3 = g2
		goto aA
	}
	Ky = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = aA
	ck = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ck {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ck + 1
	if ck == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ck
	if ck != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
A:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Kz = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	KA = m.G9
	KB = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(KB)+uint32(_consts[275])))
	if Kz != KA {
		goto fd
	}
	KC = m.Env.PyDict_SetItem(m, g3, qJ, X)
	a = m.M
	qK = KC
fe:
	qL = 0
	if qL <= qK {
		goto ff
	}
	c = 0
	d = g1
	e = X
	f = qL
	g = i
	goto a
fd:
	KD = m.Env.PyObject_SetItem(m, g3, qJ, X)
	a = m.M
	qK = KD
	goto fe
ff:
	qM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < qM {
		goto bc
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = qN
	if qN != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bc:
	qO = 330
	cl = m.G1
	qP = 0
	KE = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[276])))
	KF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[207])))
	KG = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[158])))
	KH = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[277])))
	aB = Fn10787(m, cl+828768, qP, KE, KF, KG, KH)
	a = m.M
	if aB == qP {
		o = qO
		p = i
		goto b
	}
	KI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	KJ = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	KK = m.G9
	KL = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(KL)+uint32(_consts[278])))
	if KJ != KK {
		goto fg
	}
	KM = m.Env.PyDict_SetItem(m, g4, qQ, aB)
	a = m.M
	qR = KM
fh:
	qS = 0
	if qS <= qR {
		goto fi
	}
	c = 0
	d = qO
	e = aB
	f = qS
	g = i
	goto a
fg:
	KN = m.Env.PyObject_SetItem(m, g4, qQ, aB)
	a = m.M
	qR = KN
	goto fh
fi:
	qT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < qT {
		goto bd
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = qU
	if qU != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bd:
	qV = 351
	cm = m.G1
	qW = 0
	KO = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[279])))
	KP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[207])))
	KQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[158])))
	KR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[280])))
	aC = Fn10787(m, cm+828784, qW, KO, KP, KQ, KR)
	a = m.M
	if aC == qW {
		o = qV
		p = i
		goto b
	}
	KS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	KT = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	KU = m.G9
	KV = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[281])))
	if KT != KU {
		goto fj
	}
	KW = m.Env.PyDict_SetItem(m, g5, qX, aC)
	a = m.M
	qY = KW
fk:
	qZ = 0
	if qZ <= qY {
		goto fl
	}
	c = 0
	d = qV
	e = aC
	f = qZ
	g = i
	goto a
fj:
	KX = m.Env.PyObject_SetItem(m, g5, qX, aC)
	a = m.M
	qY = KX
	goto fk
fl:
	q0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < q0 {
		goto be
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = q1
	if q1 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
be:
	q2 = 356
	cn = m.G1
	q3 = 0
	KY = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[282])))
	KZ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[207])))
	K0 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[158])))
	K1 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[283])))
	aD = Fn10787(m, cn+828800, q3, KY, KZ, K0, K1)
	a = m.M
	if aD == q3 {
		o = q2
		p = i
		goto b
	}
	K2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K3 = *(*int32)(unsafe.Add(a, uint32(g6)+4))
	K4 = m.G9
	K5 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[284])))
	if K3 != K4 {
		goto fm
	}
	K6 = m.Env.PyDict_SetItem(m, g6, q4, aD)
	a = m.M
	q5 = K6
fn:
	q6 = 0
	if q6 <= q5 {
		goto fo
	}
	c = 0
	d = q2
	e = aD
	f = q6
	g = i
	goto a
fm:
	K7 = m.Env.PyObject_SetItem(m, g6, q4, aD)
	a = m.M
	q5 = K7
	goto fn
fo:
	q7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < q7 {
		goto bf
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = q8
	if q8 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bf:
	q9 = 361
	co = m.G1
	ra = 0
	K8 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[285])))
	K9 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[207])))
	La = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[158])))
	Lb = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[286])))
	aE = Fn10787(m, co+828816, ra, K8, K9, La, Lb)
	a = m.M
	if aE == ra {
		o = q9
		p = i
		goto b
	}
	Lc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ld = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	Le = m.G9
	Lf = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[287])))
	if Ld != Le {
		goto fp
	}
	Lg = m.Env.PyDict_SetItem(m, g7, rb, aE)
	a = m.M
	rc = Lg
fq:
	rd = 0
	if rd <= rc {
		goto fr
	}
	c = 0
	d = q9
	e = aE
	f = rd
	g = i
	goto a
fp:
	Lh = m.Env.PyObject_SetItem(m, g7, rb, aE)
	a = m.M
	rc = Lh
	goto fq
fr:
	re = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < re {
		goto bg
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = rf
	if rf != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bg:
	rg = 366
	cp = m.G1
	rh = 0
	Li = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[288])))
	Lj = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[207])))
	Lk = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[158])))
	Ll = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[289])))
	aF = Fn10787(m, cp+828832, rh, Li, Lj, Lk, Ll)
	a = m.M
	if aF == rh {
		o = rg
		p = i
		goto b
	}
	Lm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ln = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	Lo = m.G9
	Lp = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(Lp)+uint32(_consts[290])))
	if Ln != Lo {
		goto fs
	}
	Lq = m.Env.PyDict_SetItem(m, g8, ri, aF)
	a = m.M
	rj = Lq
ft:
	rk = 0
	if rk <= rj {
		goto fu
	}
	c = 0
	d = rg
	e = aF
	f = rk
	g = i
	goto a
fs:
	Lr = m.Env.PyObject_SetItem(m, g8, ri, aF)
	a = m.M
	rj = Lr
	goto ft
fu:
	rl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < rl {
		goto bh
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = rm
	if rm != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bh:
	rn = 371
	cq = m.G1
	Ls = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[291])))
	Lt = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[207])))
	Lu = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[158])))
	Lv = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[292])))
	aG = Fn10787(m, cq+828848, 8, Ls, Lt, Lu, Lv)
	a = m.M
	if aG == 0 {
		J = rn
		goto g
	}
	Lw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Lx = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	Ly = m.G9
	Lz = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(Lz)+uint32(_consts[293])))
	if Lx != Ly {
		goto fv
	}
	LA = m.Env.PyDict_SetItem(m, g9, ro, aG)
	a = m.M
	rp = LA
fw:
	rq = 0
	if rq <= rp {
		goto fx
	}
	c = 0
	d = rn
	e = aG
	f = rq
	g = i
	goto a
fv:
	LB = m.Env.PyObject_SetItem(m, g9, ro, aG)
	a = m.M
	rp = LB
	goto fw
fx:
	rr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < rr {
		goto bi
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = rs
	if rs != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bi:
	rt = 393
	cr = m.G1
	ru = 0
	LC = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[294])))
	LD = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[207])))
	LE = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[158])))
	LF = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[295])))
	Y = Fn10787(m, cr+828864, ru, LC, LD, LE, LF)
	a = m.M
	if Y == ru {
		o = rt
		p = i
		goto b
	}
	LG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	LH = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(LH)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = ha
	rv = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < rv {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = rv + 1
fy:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	LI = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	LJ = m.G9
	LK = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(LK)+uint32(_consts[296])))
	if LI != LJ {
		goto fz
	}
	LL = m.Env.PyDict_SetItem(m, hb, rw, Y)
	a = m.M
	rx = LL
fA:
	ry = 0
	if ry <= rx {
		goto fB
	}
	c = 0
	d = rt
	e = Y
	f = ry
	g = i
	goto a
fz:
	LM = m.Env.PyObject_SetItem(m, hb, rw, Y)
	a = m.M
	rx = LM
	goto fA
fB:
	rz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < rz {
		goto bj
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = rA
	if rA != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bj:
	rB = 397
	cs = m.G1
	rC = 0
	LN = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[297])))
	LO = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[207])))
	LP = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[158])))
	LQ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[298])))
	aH = Fn10787(m, cs+828880, rC, LN, LO, LP, LQ)
	a = m.M
	if aH == rC {
		o = rB
		p = i
		goto b
	}
	LR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	LS = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	LT = m.G9
	LU = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(LU)+uint32(_consts[299])))
	if LS != LT {
		goto fC
	}
	LV = m.Env.PyDict_SetItem(m, hc, rD, aH)
	a = m.M
	rE = LV
fD:
	rF = 0
	if rF <= rE {
		goto fE
	}
	c = 0
	d = rB
	e = aH
	f = rF
	g = i
	goto a
fC:
	LW = m.Env.PyObject_SetItem(m, hc, rD, aH)
	a = m.M
	rE = LW
	goto fD
fE:
	rG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < rG {
		goto bk
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = rH
	if rH != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bk:
	rI = 413
	ct = m.G1
	LX = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[300])))
	LY = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[207])))
	LZ = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[158])))
	L0 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[301])))
	aI = Fn10787(m, ct+828896, 8, LX, LY, LZ, L0)
	a = m.M
	if aI == 0 {
		J = rI
		goto g
	}
	L3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L4 = *(*int32)(unsafe.Add(a, uint32(hd)+4))
	L6 = m.G9
	Ma = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[302])))
	if L4 != L6 {
		goto fF
	}
	Mb = m.Env.PyDict_SetItem(m, hd, rJ, aI)
	a = m.M
	rK = Mb
fG:
	rL = 0
	if rL <= rK {
		goto fH
	}
	c = 0
	d = rI
	e = aI
	f = rL
	g = i
	goto a
fF:
	Mc = m.Env.PyObject_SetItem(m, hd, rJ, aI)
	a = m.M
	rK = Mc
	goto fG
fH:
	rM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < rM {
		goto bl
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = rN
	if rN != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bl:
	rO = 434
	cu = m.G1
	rP = 0
	Md = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[303])))
	Me = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[207])))
	Mf = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[158])))
	Mg = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[304])))
	aJ = Fn10787(m, cu+828912, rP, Md, Me, Mf, Mg)
	a = m.M
	if aJ == rP {
		o = rO
		p = i
		goto b
	}
	Mh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Mi = *(*int32)(unsafe.Add(a, uint32(he)+4))
	Mj = m.G9
	Mk = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[305])))
	if Mi != Mj {
		goto fI
	}
	Ml = m.Env.PyDict_SetItem(m, he, rQ, aJ)
	a = m.M
	rR = Ml
fJ:
	rS = 0
	if rS <= rR {
		goto fK
	}
	c = 0
	d = rO
	e = aJ
	f = rS
	g = i
	goto a
fI:
	Mm = m.Env.PyObject_SetItem(m, he, rQ, aJ)
	a = m.M
	rR = Mm
	goto fJ
fK:
	rT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < rT {
		goto bm
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = rU
	if rU != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bm:
	rV = 451
	cv = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[306])))
	Mo = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[207])))
	Mp = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[158])))
	Mq = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[307])))
	aK = Fn10787(m, cv+828928, 8, Mn, Mo, Mp, Mq)
	a = m.M
	if aK == 0 {
		J = rV
		goto g
	}
	Mr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ms = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	Mt = m.G9
	Mu = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[308])))
	if Ms != Mt {
		goto fL
	}
	Mv = m.Env.PyDict_SetItem(m, hf, rW, aK)
	a = m.M
	rX = Mv
fM:
	rY = 0
	if rY <= rX {
		goto fN
	}
	c = 0
	d = rV
	e = aK
	f = rY
	g = i
	goto a
fL:
	Mw = m.Env.PyObject_SetItem(m, hf, rW, aK)
	a = m.M
	rX = Mw
	goto fM
fN:
	rZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < rZ {
		goto bn
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = r0
	if r0 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bn:
	r1 = 474
	cw = m.G1
	r2 = 0
	Mx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[309])))
	My = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[207])))
	Mz = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[158])))
	MA = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[310])))
	aL = Fn10787(m, cw+828944, r2, Mx, My, Mz, MA)
	a = m.M
	if aL == r2 {
		o = r1
		p = i
		goto b
	}
	MB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	MC = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	MD = m.G9
	ME = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(ME)+uint32(_consts[311])))
	if MC != MD {
		goto fO
	}
	MF = m.Env.PyDict_SetItem(m, hg, r3, aL)
	a = m.M
	r4 = MF
fP:
	r5 = 0
	if r5 <= r4 {
		goto fQ
	}
	c = 0
	d = r1
	e = aL
	f = r5
	g = i
	goto a
fO:
	MG = m.Env.PyObject_SetItem(m, hg, r3, aL)
	a = m.M
	r4 = MG
	goto fP
fQ:
	r6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < r6 {
		goto bo
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = r7
	if r7 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bo:
	r8 = 491
	cx = m.G1
	MH = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[312])))
	MI = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[207])))
	MJ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[158])))
	MK = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[313])))
	Z = Fn10787(m, cx+828960, 8, MH, MI, MJ, MK)
	a = m.M
	if Z == 0 {
		J = r8
		goto g
	}
	ML = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	MM = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(MM)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = hh
	r9 = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < r9 {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(hh))) = r9 + 1
fR:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	MN = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	MO = m.G9
	MP = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(MP)+uint32(_consts[315])))
	if MN != MO {
		goto fS
	}
	MQ = m.Env.PyDict_SetItem(m, hi, sa, Z)
	a = m.M
	sb = MQ
fT:
	sc = 0
	if sc <= sb {
		goto fU
	}
	c = 0
	d = r8
	e = Z
	f = sc
	g = i
	goto a
fS:
	MR = m.Env.PyObject_SetItem(m, hi, sa, Z)
	a = m.M
	sb = MR
	goto fT
fU:
	sd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < sd {
		goto bp
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = se
	if se != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bp:
	sf = 516
	cy = m.G1
	sg = 0
	MS = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[316])))
	MT = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[207])))
	MU = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[158])))
	MV = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[317])))
	aM = Fn10787(m, cy+828976, sg, MS, MT, MU, MV)
	a = m.M
	if aM == sg {
		o = sf
		p = i
		goto b
	}
	MW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	MX = *(*int32)(unsafe.Add(a, uint32(hj)+4))
	MY = m.G9
	MZ = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(MZ)+uint32(_consts[318])))
	if MX != MY {
		goto fV
	}
	M0 = m.Env.PyDict_SetItem(m, hj, sh, aM)
	a = m.M
	si = M0
fW:
	sj = 0
	if sj <= si {
		goto fX
	}
	c = 0
	d = sf
	e = aM
	f = sj
	g = i
	goto a
fV:
	M1 = m.Env.PyObject_SetItem(m, hj, sh, aM)
	a = m.M
	si = M1
	goto fW
fX:
	sk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < sk {
		goto bq
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = sl
	if sl != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bq:
	sm = 533
	cz = m.G1
	M2 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[319])))
	M3 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[207])))
	M4 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[158])))
	M5 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[320])))
	aN = Fn10787(m, cz+828992, 8, M2, M3, M4, M5)
	a = m.M
	if aN == 0 {
		J = sm
		goto g
	}
	M6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	hk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	M7 = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	M8 = m.G9
	M9 = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(M9)+uint32(_consts[321])))
	if M7 != M8 {
		goto fY
	}
	Na = m.Env.PyDict_SetItem(m, hk, sn, aN)
	a = m.M
	so = Na
fZ:
	sp = 0
	if sp <= so {
		goto f0
	}
	c = 0
	d = sm
	e = aN
	f = sp
	g = i
	goto a
fY:
	Nb = m.Env.PyObject_SetItem(m, hk, sn, aN)
	a = m.M
	so = Nb
	goto fZ
f0:
	sq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < sq {
		goto br
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = sr
	if sr != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
br:
	ss = 565
	cA = m.G1
	st = 0
	Nc = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[322])))
	Nd = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[207])))
	Ne = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[158])))
	Nf = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[323])))
	aO = Fn10787(m, cA+829008, st, Nc, Nd, Ne, Nf)
	a = m.M
	if aO == st {
		o = ss
		p = i
		goto b
	}
	Ng = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Nh = *(*int32)(unsafe.Add(a, uint32(hl)+4))
	Ni = m.G9
	Nj = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(Nj)+uint32(_consts[324])))
	if Nh != Ni {
		goto f1
	}
	Nk = m.Env.PyDict_SetItem(m, hl, su, aO)
	a = m.M
	sv = Nk
f2:
	sw = 0
	if sw <= sv {
		goto f3
	}
	c = 0
	d = ss
	e = aO
	f = sw
	g = i
	goto a
f1:
	Nl = m.Env.PyObject_SetItem(m, hl, su, aO)
	a = m.M
	sv = Nl
	goto f2
f3:
	sx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < sx {
		goto bs
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = sy
	if sy != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bs:
	sz = 587
	cB = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[325])))
	Nn = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[207])))
	No = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[158])))
	Np = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[326])))
	aP = Fn10787(m, cB+829024, 8, Nm, Nn, No, Np)
	a = m.M
	if aP == 0 {
		J = sz
		goto g
	}
	Nq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Nr = *(*int32)(unsafe.Add(a, uint32(hm)+4))
	Ns = m.G9
	Nt = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[327])))
	if Nr != Ns {
		goto f4
	}
	Nu = m.Env.PyDict_SetItem(m, hm, sA, aP)
	a = m.M
	sB = Nu
f5:
	sC = 0
	if sC <= sB {
		goto f6
	}
	c = 0
	d = sz
	e = aP
	f = sC
	g = i
	goto a
f4:
	Nv = m.Env.PyObject_SetItem(m, hm, sA, aP)
	a = m.M
	sB = Nv
	goto f5
f6:
	sD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < sD {
		goto bt
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = sE
	if sE != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bt:
	sF = 611
	cC = m.G1
	sG = 0
	Nw = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[328])))
	Nx = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[207])))
	Ny = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[158])))
	Nz = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[329])))
	aQ = Fn10787(m, cC+829040, sG, Nw, Nx, Ny, Nz)
	a = m.M
	if aQ == sG {
		o = sF
		p = i
		goto b
	}
	NA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	NB = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	NC = m.G9
	ND = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(ND)+uint32(_consts[330])))
	if NB != NC {
		goto f7
	}
	NE = m.Env.PyDict_SetItem(m, hn, sH, aQ)
	a = m.M
	sI = NE
f8:
	sJ = 0
	if sJ <= sI {
		goto f9
	}
	c = 0
	d = sF
	e = aQ
	f = sJ
	g = i
	goto a
f7:
	NF = m.Env.PyObject_SetItem(m, hn, sH, aQ)
	a = m.M
	sI = NF
	goto f8
f9:
	sK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < sK {
		goto bu
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = sL
	if sL != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bu:
	sM = 626
	cD = m.G1
	NG = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[331])))
	NH = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[207])))
	NI = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[158])))
	NJ = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[332])))
	aR = Fn10787(m, cD+829056, 8, NG, NH, NI, NJ)
	a = m.M
	if aR == 0 {
		J = sM
		goto g
	}
	NK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(b)+72))
	NL = *(*int32)(unsafe.Add(a, uint32(ho)+4))
	NM = m.G9
	NN = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(NN)+uint32(_consts[333])))
	if NL != NM {
		goto ga
	}
	NO = m.Env.PyDict_SetItem(m, ho, sN, aR)
	a = m.M
	sO = NO
gb:
	sP = 0
	if sP <= sO {
		goto gc
	}
	c = 0
	d = sM
	e = aR
	f = sP
	g = i
	goto a
ga:
	NP = m.Env.PyObject_SetItem(m, ho, sN, aR)
	a = m.M
	sO = NP
	goto gb
gc:
	sQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < sQ {
		goto bv
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = sR
	if sR != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bv:
	sS = 651
	cE = m.G1
	sT = 0
	NQ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[334])))
	NR = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[207])))
	NS = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[158])))
	NT = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[335])))
	aS = Fn10787(m, cE+829072, sT, NQ, NR, NS, NT)
	a = m.M
	if aS == sT {
		o = sS
		p = i
		goto b
	}
	NU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	NV = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	NW = m.G9
	NX = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(NX)+uint32(_consts[336])))
	if NV != NW {
		goto gd
	}
	NY = m.Env.PyDict_SetItem(m, hp, sU, aS)
	a = m.M
	sV = NY
ge:
	sW = 0
	if sW <= sV {
		goto gf
	}
	c = 0
	d = sS
	e = aS
	f = sW
	g = i
	goto a
gd:
	NZ = m.Env.PyObject_SetItem(m, hp, sU, aS)
	a = m.M
	sV = NZ
	goto ge
gf:
	sX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < sX {
		goto bw
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = sY
	if sY != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bw:
	sZ = 674
	cF = m.G1
	s0 = 0
	N0 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[337])))
	N1 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[207])))
	N2 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[158])))
	N3 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[338])))
	aa = Fn10787(m, cF+829088, s0, N0, N1, N2, N3)
	a = m.M
	if aa == s0 {
		o = sZ
		p = i
		goto b
	}
	N4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	N5 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(N5)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = hq
	s1 = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < s1 {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(hq))) = s1 + 1
gg:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N6 = *(*int32)(unsafe.Add(a, uint32(hr)+4))
	N7 = m.G9
	N8 = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(N8)+uint32(_consts[339])))
	if N6 != N7 {
		goto gh
	}
	N9 = m.Env.PyDict_SetItem(m, hr, s2, aa)
	a = m.M
	s3 = N9
gi:
	s4 = 0
	if s4 <= s3 {
		goto gj
	}
	c = 0
	d = sZ
	e = aa
	f = s4
	g = i
	goto a
gh:
	Oa = m.Env.PyObject_SetItem(m, hr, s2, aa)
	a = m.M
	s3 = Oa
	goto gi
gj:
	s5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < s5 {
		goto bx
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s6
	if s6 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bx:
	s7 = 678
	cG = m.G1
	s8 = 0
	Ob = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[340])))
	Oc = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[207])))
	Od = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[158])))
	Oe = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[341])))
	aT = Fn10787(m, cG+829104, s8, Ob, Oc, Od, Oe)
	a = m.M
	if aT == s8 {
		o = s7
		p = i
		goto b
	}
	Of = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Og = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	Oh = m.G9
	Oi = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(Oi)+uint32(_consts[342])))
	if Og != Oh {
		goto gk
	}
	Oj = m.Env.PyDict_SetItem(m, hs, s9, aT)
	a = m.M
	ta = Oj
gl:
	tb = 0
	if tb <= ta {
		goto gm
	}
	c = 0
	d = s7
	e = aT
	f = tb
	g = i
	goto a
gk:
	Ok = m.Env.PyObject_SetItem(m, hs, s9, aT)
	a = m.M
	ta = Ok
	goto gl
gm:
	tc = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < tc {
		goto by
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = td
	if td != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
by:
	te = 699
	cH = m.G1
	Ol = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[343])))
	Om = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[207])))
	On = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[158])))
	Oo = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[344])))
	aU = Fn10787(m, cH+829120, 8, Ol, Om, On, Oo)
	a = m.M
	if aU == 0 {
		J = te
		goto g
	}
	Op = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Oq = *(*int32)(unsafe.Add(a, uint32(ht)+4))
	Or = m.G9
	Os = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(Os)+uint32(_consts[345])))
	if Oq != Or {
		goto gn
	}
	Ot = m.Env.PyDict_SetItem(m, ht, tf, aU)
	a = m.M
	tg = Ot
gp:
	th = 0
	if th <= tg {
		goto gq
	}
	c = 0
	d = te
	e = aU
	f = th
	g = i
	goto a
gn:
	Ou = m.Env.PyObject_SetItem(m, ht, tf, aU)
	a = m.M
	tg = Ou
	goto gp
gq:
	ti = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ti {
		goto bz
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = tj
	if tj != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bz:
	tk = 715
	cI = m.G1
	tl = 0
	Ov = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[346])))
	Ow = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[207])))
	Ox = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[158])))
	Oy = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[347])))
	aV = Fn10787(m, cI+829136, tl, Ov, Ow, Ox, Oy)
	a = m.M
	if aV == tl {
		o = tk
		p = i
		goto b
	}
	Oz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	OA = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	OB = m.G9
	OC = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[348])))
	if OA != OB {
		goto gr
	}
	OD = m.Env.PyDict_SetItem(m, hu, tm, aV)
	a = m.M
	tn = OD
gs:
	to = 0
	if to <= tn {
		goto gt
	}
	c = 0
	d = tk
	e = aV
	f = to
	g = i
	goto a
gr:
	OE = m.Env.PyObject_SetItem(m, hu, tm, aV)
	a = m.M
	tn = OE
	goto gs
gt:
	tp = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < tp {
		goto bA
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = tq
	if tq != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bA:
	tr = 735
	cJ = m.G1
	OF = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[349])))
	OG = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[207])))
	OH = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[158])))
	OI = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[350])))
	aW = Fn10787(m, cJ+829152, 8, OF, OG, OH, OI)
	a = m.M
	if aW == 0 {
		J = tr
		goto g
	}
	OJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	OK = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	OL = m.G9
	OM = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[351])))
	if OK != OL {
		goto gu
	}
	ON = m.Env.PyDict_SetItem(m, hv, ts, aW)
	a = m.M
	tt = ON
gv:
	tu = 0
	if tu <= tt {
		goto gw
	}
	c = 0
	d = tr
	e = aW
	f = tu
	g = i
	goto a
gu:
	OO = m.Env.PyObject_SetItem(m, hv, ts, aW)
	a = m.M
	tt = OO
	goto gv
gw:
	tv = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < tv {
		goto bB
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = tw
	if tw != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bB:
	tx = 749
	cK = m.G1
	ty = 0
	OP = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[352])))
	OQ = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[207])))
	OR = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[158])))
	OS = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[353])))
	aX = Fn10787(m, cK+829168, ty, OP, OQ, OR, OS)
	a = m.M
	if aX == ty {
		o = tx
		p = i
		goto b
	}
	OT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	OU = *(*int32)(unsafe.Add(a, uint32(hw)+4))
	OV = m.G9
	OW = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(OW)+uint32(_consts[354])))
	if OU != OV {
		goto gx
	}
	OX = m.Env.PyDict_SetItem(m, hw, tz, aX)
	a = m.M
	tA = OX
gy:
	tB = 0
	if tB <= tA {
		goto gz
	}
	c = 0
	d = tx
	e = aX
	f = tB
	g = i
	goto a
gx:
	OY = m.Env.PyObject_SetItem(m, hw, tz, aX)
	a = m.M
	tA = OY
	goto gy
gz:
	tC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < tC {
		goto bC
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = tD
	if tD != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bC:
	tE = 763
	cL = m.G1
	tF = 0
	OZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[355])))
	O0 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[207])))
	O1 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[158])))
	O2 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[356])))
	aY = Fn10787(m, cL+829184, tF, OZ, O0, O1, O2)
	a = m.M
	if aY == tF {
		o = tE
		p = i
		goto b
	}
	O3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O4 = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	O5 = m.G9
	O6 = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(O6)+uint32(_consts[357])))
	if O4 != O5 {
		goto gA
	}
	O7 = m.Env.PyDict_SetItem(m, hx, tG, aY)
	a = m.M
	tH = O7
gB:
	tI = 0
	if tI <= tH {
		goto gC
	}
	c = 0
	d = tE
	e = aY
	f = tI
	g = i
	goto a
gA:
	O8 = m.Env.PyObject_SetItem(m, hx, tG, aY)
	a = m.M
	tH = O8
	goto gB
gC:
	tJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < tJ {
		goto bD
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = tK
	if tK != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bD:
	O9 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Pa = *(*int32)(unsafe.Add(a, uint32(O9)+uint32(_consts[210])))
	Pb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Pc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aZ = Fn10795(m, ej, Pa, Pb, Pc)
	a = m.M
	if aZ == 0 {
		hy = 0
		c = hy
		d = 53
		e = hy
		f = hy
		g = i
		goto a
	}
	Pd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	Pe = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10796(m, Pe, aZ)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tL = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < tL {
		goto bE
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = tM
	if tM != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
bE:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hA
	tN = m.G1
	Pf = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[158])))
	Pg = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[210])))
	Ph = m.Env.PyDict_SetItem(m, Pf, Pg, aZ)
	a = m.M
	if !(hA <= Ph) {
		c = 0
		d = 53
		e = aZ
		f = hA
		g = i
		goto a
	}
	tO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < tO {
		goto bF
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = tP
	if tP != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bF:
	hB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	tQ = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < tQ {
		goto bG
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = tR
	if tR != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	tS = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < tS {
		goto bH
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = tT
	if tT != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	tU = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < tU {
		goto bI
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = tV
	if tV != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
bI:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ek
	Pi = m.G1
	Pj = *(*int32)(unsafe.Add(a, uint32(Pi)+uint32(_consts[198])))
	cM = Fn10785(m, Pj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	el = 768
	if cM == ek {
		G = el
		H = ek
		I = i
		goto f
	}
	Pk = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(Pk)+uint32(_consts[358])))
	Pl = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	tX = *(*int32)(unsafe.Add(a, uint32(Pl)+72))
	if tX == 0 {
		goto gD
	}
	Pm = m.T0[tX].(func(*base.Module, int32, int32) int32)(m, cM, tW)
	a = m.M
	bk = Pm
gE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk
	if bk == 0 {
		q = el
		r = ek
		s = i
		goto c
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	tY = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < tY {
		goto bJ
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = tZ
	if tZ != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
bJ:
	t0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t0
	Po = m.G1
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)+uint32(_consts[198])))
	cN = Fn10785(m, Pp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN
	if cN != 0 {
		goto gF
	}
	P = t0
	Q = 769
	R = i
	goto j
gD:
	Pn = m.Env.PyObject_GetAttr(m, cM, tW)
	a = m.M
	bk = Pn
	goto gE
gF:
	Pq = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[359])))
	Pr = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	t2 = *(*int32)(unsafe.Add(a, uint32(Pr)+72))
	if t2 == 0 {
		goto gG
	}
	Ps = m.T0[t2].(func(*base.Module, int32, int32) int32)(m, cN, t1)
	a = m.M
	hE = Ps
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hE
	if hE != 0 {
		goto gI
	}
	hK = 769
	hL = 0
	goto aG
gG:
	Pt = m.Env.PyObject_GetAttr(m, cN, t1)
	a = m.M
	hE = Pt
	goto gH
gI:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t3 = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < t3 {
		goto bK
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = t4
	if t4 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
bK:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	Pu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Pu
	t5 = m.Env.PyTuple_FromArray(m, b+80, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t5
	t6 = 1
	if t5 == em {
		P = em
		Q = el
		R = t6
		goto j
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < t7 {
		goto bL
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = t8
	if t8 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bL:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t9 = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < t9 {
		goto bM
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = ua
	if ua != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
bM:
	en = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = en
	ub = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < ub {
		uc = en
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = ub + 1
	Pv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uc = Pv
gJ:
	ab = Fn10788(m, uc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	hH = 0
	if ab == hH {
		c = em
		d = el
		e = hH
		f = hH
		g = t6
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ud = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < ud {
		goto bN
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = ue
	if ue != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
bN:
	uf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uf
	hJ = Fn10789(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hJ
	if hJ != 0 {
		goto dU
	}
	hK = 768
	hL = uf
	goto aG
dW:
	PD = m.Env.PyObject_SetItem(m, h, up, uo)
	a = m.M
	uq = PD
	goto dX
dY:
	PE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	PF = m.G9
	PG = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(PG)+uint32(_consts[360])))
	if PE != PF {
		goto gK
	}
	PH = m.G5
	PI = m.Env.PyDict_SetItem(m, h, us, PH)
	a = m.M
	ut = PI
gL:
	uu = 0
	if uu <= ut {
		goto gM
	}
	c = uu
	d = 776
	e = h
	f = 0
	g = n
	goto a
gK:
	PJ = m.G5
	PK = m.Env.PyObject_SetItem(m, h, us, PJ)
	a = m.M
	ut = PK
	goto gL
gM:
	uv = 0
	cO = m.G1
	PL = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[361])))
	PM = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[207])))
	PN = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[158])))
	PO = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[362])))
	hN = Fn10787(m, cO+829200, uv, PL, PM, PN, PO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hN
	uw = 778
	if hN == 0 {
		c = 0
		d = uw
		e = h
		f = uv
		g = n
		goto a
	}
	PP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hN)
	a = m.M
	PQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	PR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	PS = m.Env.PyList_Append(m, PQ, PR)
	a = m.M
	PT = m.G1
	PU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hO = *(*int32)(unsafe.Add(a, uint32(PT)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(PU)+64)) = hO
	ux = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < ux {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = ux + 1
gN:
	PV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	PW = m.G9
	PX = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(PX)+uint32(_consts[220])))
	uz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if PV != PW {
		goto gO
	}
	PY = m.Env.PyDict_SetItem(m, h, uy, uz)
	a = m.M
	uA = PY
gP:
	uB = 0
	if uB <= uA {
		goto gQ
	}
	c = 0
	d = uw
	e = h
	f = uB
	g = n
	goto a
gO:
	PZ = m.Env.PyObject_SetItem(m, h, uy, uz)
	a = m.M
	uA = PZ
	goto gP
gQ:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uC = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < uC {
		goto bO
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = uD
	if uD != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
bO:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hQ
	cP = m.G1
	P0 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[363])))
	P1 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[207])))
	P2 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[158])))
	P3 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[364])))
	hR = Fn10787(m, cP+829216, hQ, P0, P1, P2, P3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hR
	uE = 807
	if hR == 0 {
		c = 0
		d = uE
		e = h
		f = hQ
		g = n
		goto a
	}
	P4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hR)
	a = m.M
	P5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P6 = m.G9
	P7 = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(P7)+uint32(_consts[365])))
	uG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P5 != P6 {
		goto gR
	}
	P8 = m.Env.PyDict_SetItem(m, h, uF, uG)
	a = m.M
	uH = P8
gS:
	uI = 0
	if uI <= uH {
		goto gT
	}
	c = 0
	d = uE
	e = h
	f = uI
	g = n
	goto a
gR:
	P9 = m.Env.PyObject_SetItem(m, h, uF, uG)
	a = m.M
	uH = P9
	goto gS
gT:
	hS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uJ = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < uJ {
		goto bP
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = uK
	if uK != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
bP:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hT
	cQ = m.G1
	Qa = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[366])))
	Qb = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[207])))
	Qc = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[158])))
	Qd = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[367])))
	hU = Fn10787(m, cQ+829232, hT, Qa, Qb, Qc, Qd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hU
	uL = 835
	if hU == 0 {
		c = 0
		d = uL
		e = h
		f = hT
		g = n
		goto a
	}
	Qe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hU)
	a = m.M
	Qf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Qg = m.G9
	Qh = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(Qh)+uint32(_consts[368])))
	uN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Qf != Qg {
		goto gU
	}
	Qi = m.Env.PyDict_SetItem(m, h, uM, uN)
	a = m.M
	uO = Qi
gV:
	uP = 0
	if uP <= uO {
		goto gW
	}
	c = 0
	d = uL
	e = h
	f = uP
	g = n
	goto a
gU:
	Qj = m.Env.PyObject_SetItem(m, h, uM, uN)
	a = m.M
	uO = Qj
	goto gV
gW:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uQ = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < uQ {
		goto bQ
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = uR
	if uR != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
bQ:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hW
	cR = m.G1
	Qk = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[369])))
	Ql = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[207])))
	Qm = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[158])))
	Qn = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[370])))
	hX = Fn10787(m, cR+829248, hW, Qk, Ql, Qm, Qn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hX
	uS = 838
	if hX == 0 {
		c = 0
		d = uS
		e = h
		f = hW
		g = n
		goto a
	}
	Qo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hX)
	a = m.M
	Qp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Qq = m.G9
	Qr = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(Qr)+uint32(_consts[371])))
	uU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Qp != Qq {
		goto gX
	}
	Qs = m.Env.PyDict_SetItem(m, h, uT, uU)
	a = m.M
	uV = Qs
gY:
	uW = 0
	if uW <= uV {
		goto gZ
	}
	c = 0
	d = uS
	e = h
	f = uW
	g = n
	goto a
gX:
	Qt = m.Env.PyObject_SetItem(m, h, uT, uU)
	a = m.M
	uV = Qt
	goto gY
gZ:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uX = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < uX {
		goto bR
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = uY
	if uY != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
bR:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hZ
	cS = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[372])))
	Qv = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[207])))
	Qw = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[158])))
	Qx = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[373])))
	h0 = Fn10787(m, cS+829264, hZ, Qu, Qv, Qw, Qx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h0
	uZ = 842
	if h0 == 0 {
		c = 0
		d = uZ
		e = h
		f = hZ
		g = n
		goto a
	}
	Qy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h0)
	a = m.M
	Qz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	QA = m.G9
	QB = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(QB)+uint32(_consts[374])))
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Qz != QA {
		goto g0
	}
	QC = m.Env.PyDict_SetItem(m, h, u0, u1)
	a = m.M
	u2 = QC
g1:
	u3 = 0
	if u3 <= u2 {
		goto g2
	}
	c = 0
	d = uZ
	e = h
	f = u3
	g = n
	goto a
g0:
	QD = m.Env.PyObject_SetItem(m, h, u0, u1)
	a = m.M
	u2 = QD
	goto g1
g2:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	u4 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < u4 {
		goto bS
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = u5
	if u5 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
bS:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h2
	cT = m.G1
	QE = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[375])))
	QF = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[207])))
	QG = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[158])))
	QH = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[376])))
	h3 = Fn10787(m, cT+829280, h2, QE, QF, QG, QH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h3
	u6 = 845
	if h3 == 0 {
		c = 0
		d = u6
		e = h
		f = h2
		g = n
		goto a
	}
	QI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h3)
	a = m.M
	QJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	QK = m.G9
	QL = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[377])))
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if QJ != QK {
		goto g3
	}
	QM = m.Env.PyDict_SetItem(m, h, u7, u8)
	a = m.M
	u9 = QM
g4:
	va = 0
	if va <= u9 {
		goto g5
	}
	c = 0
	d = u6
	e = h
	f = va
	g = n
	goto a
g3:
	QN = m.Env.PyObject_SetItem(m, h, u7, u8)
	a = m.M
	u9 = QN
	goto g4
g5:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vb = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < vb {
		goto bT
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = vc
	if vc != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
bT:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h5
	cU = m.G1
	QO = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[378])))
	QP = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[207])))
	QQ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[158])))
	QR = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[379])))
	h6 = Fn10787(m, cU+829296, h5, QO, QP, QQ, QR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h6
	vd = 848
	if h6 == 0 {
		c = 0
		d = vd
		e = h
		f = h5
		g = n
		goto a
	}
	QS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h6)
	a = m.M
	QT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	QU = m.G9
	QV = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[380])))
	vf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if QT != QU {
		goto g6
	}
	QW = m.Env.PyDict_SetItem(m, h, ve, vf)
	a = m.M
	vg = QW
g7:
	vh = 0
	if vh <= vg {
		goto g8
	}
	c = 0
	d = vd
	e = h
	f = vh
	g = n
	goto a
g6:
	QX = m.Env.PyObject_SetItem(m, h, ve, vf)
	a = m.M
	vg = QX
	goto g7
g8:
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vi = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < vi {
		goto bU
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = vj
	if vj != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
bU:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h8
	cV = m.G1
	QY = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[381])))
	QZ = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[207])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[158])))
	Q1 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[382])))
	h9 = Fn10787(m, cV+829312, h8, QY, QZ, Q0, Q1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h9
	vk = 851
	if h9 == 0 {
		c = 0
		d = vk
		e = h
		f = h8
		g = n
		goto a
	}
	Q2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h9)
	a = m.M
	Q3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q4 = m.G9
	Q5 = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[383])))
	vm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Q3 != Q4 {
		goto g9
	}
	Q6 = m.Env.PyDict_SetItem(m, h, vl, vm)
	a = m.M
	vn = Q6
ha:
	vo = 0
	if vo <= vn {
		goto hb
	}
	c = 0
	d = vk
	e = h
	f = vo
	g = n
	goto a
g9:
	Q7 = m.Env.PyObject_SetItem(m, h, vl, vm)
	a = m.M
	vn = Q7
	goto ha
hb:
	ia = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vp = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < vp {
		goto bV
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = vq
	if vq != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
bV:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ib
	cW = m.G1
	Q8 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[384])))
	Q9 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[207])))
	Ra = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[158])))
	Rb = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[385])))
	ic = Fn10787(m, cW+829328, ib, Q8, Q9, Ra, Rb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ic
	vr = 859
	if ic == 0 {
		c = 0
		d = vr
		e = h
		f = ib
		g = n
		goto a
	}
	Rc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ic)
	a = m.M
	Rd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Re = m.G9
	Rf = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(Rf)+uint32(_consts[386])))
	vt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Rd != Re {
		goto hc
	}
	Rg = m.Env.PyDict_SetItem(m, h, vs, vt)
	a = m.M
	vu = Rg
hd:
	vv = 0
	if vv <= vu {
		goto he
	}
	c = 0
	d = vr
	e = h
	f = vv
	g = n
	goto a
hc:
	Rh = m.Env.PyObject_SetItem(m, h, vs, vt)
	a = m.M
	vu = Rh
	goto hd
he:
	id = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vw = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < vw {
		goto bW
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = vx
	if vx != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
bW:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ie
	cX = m.G1
	Ri = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[387])))
	Rj = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[207])))
	Rk = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[158])))
	Rl = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[388])))
	ig = Fn10787(m, cX+829344, ie, Ri, Rj, Rk, Rl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ig
	vy = 867
	if ig == 0 {
		c = 0
		d = vy
		e = h
		f = ie
		g = n
		goto a
	}
	Rm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ig)
	a = m.M
	Rn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Ro = m.G9
	Rp = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(Rp)+uint32(_consts[239])))
	vA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Rn != Ro {
		goto hf
	}
	Rq = m.Env.PyDict_SetItem(m, h, vz, vA)
	a = m.M
	vB = Rq
hg:
	vC = 0
	if vC <= vB {
		goto hh
	}
	c = 0
	d = vy
	e = h
	f = vC
	g = n
	goto a
hf:
	Rr = m.Env.PyObject_SetItem(m, h, vz, vA)
	a = m.M
	vB = Rr
	goto hg
hh:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vD = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < vD {
		goto bX
	}
	vE = vD + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = vE
	if vE != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
bX:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ii
	cY = m.G1
	Rs = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[389])))
	Rt = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[207])))
	Ru = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[158])))
	Rv = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[390])))
	ij = Fn10787(m, cY+829360, ii, Rs, Rt, Ru, Rv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ij
	cZ = 877
	if ij == 0 {
		c = 0
		d = cZ
		e = h
		f = ii
		g = n
		goto a
	}
	Rw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ij)
	a = m.M
	Rx = m.G1
	eq = 0
	Ry = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Rz = *(*int32)(unsafe.Add(a, uint32(Rx)+uint32(_consts[391])))
	vF = m.Env.PyObject_CallObject(m, Rz, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ry)+56)) = vF
	if vF == 0 {
		c = 0
		d = cZ
		e = h
		f = eq
		g = n
		goto a
	}
	RA = m.G1
	RB = *(*int32)(unsafe.Add(a, uint32(RA)+uint32(_consts[187])))
	a0 = Fn10785(m, RB)
	a = m.M
	if a0 == 0 {
		c = 0
		d = cZ
		e = h
		f = eq
		g = n
		goto a
	}
	RC = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[392])))
	RD = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	vH = *(*int32)(unsafe.Add(a, uint32(RD)+72))
	if vH == 0 {
		goto hi
	}
	RE = m.T0[vH].(func(*base.Module, int32, int32) int32)(m, a0, vG)
	a = m.M
	ik = RE
hj:
	if ik != 0 {
		goto hk
	}
	c = a0
	d = cZ
	e = h
	f = eq
	g = n
	goto a
hi:
	RF = m.Env.PyObject_GetAttr(m, a0, vG)
	a = m.M
	ik = RF
	goto hj
hk:
	vI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < vI {
		goto bY
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = vJ
	if vJ != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bY:
	er = *(*int32)(unsafe.Add(a, uint32(b)+56))
	RG = *(*int32)(unsafe.Add(a, uint32(er)+56))
	*(*int32)(unsafe.Add(a, uint32(RG)+8)) = ik
	RH = m.G2
	*(*int32)(unsafe.Add(a, uint32(er)+72)) = RH + 6664
	RI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	RJ = m.G9
	RK = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(RK)+uint32(_consts[393])))
	if RI != RJ {
		goto hl
	}
	RL = m.Env.PyDict_SetItem(m, h, vK, er)
	a = m.M
	vL = RL
hm:
	vM = 0
	if vM <= vL {
		goto hn
	}
	c = 0
	d = cZ
	e = h
	f = vM
	g = n
	goto a
hl:
	RM = m.Env.PyObject_SetItem(m, h, vK, er)
	a = m.M
	vL = RM
	goto hm
hn:
	il = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vN = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < vN {
		goto bZ
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = vO
	if vO != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
bZ:
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = im
	c0 = m.G1
	RN = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[394])))
	RO = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[207])))
	RP = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[158])))
	RQ = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[395])))
	in = Fn10787(m, c0+829376, im, RN, RO, RP, RQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = in
	vP = 884
	if in == 0 {
		c = 0
		d = vP
		e = h
		f = im
		g = n
		goto a
	}
	RR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, in)
	a = m.M
	RS = m.G1
	RT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	io = *(*int32)(unsafe.Add(a, uint32(RS)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(RT)+64)) = io
	vQ = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < vQ {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = vQ + 1
ho:
	RU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	RV = m.G9
	RW = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[397])))
	vS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if RU != RV {
		goto hp
	}
	RX = m.Env.PyDict_SetItem(m, h, vR, vS)
	a = m.M
	vT = RX
hq:
	vU = 0
	if vU <= vT {
		goto hr
	}
	c = 0
	d = vP
	e = h
	f = vU
	g = n
	goto a
hp:
	RY = m.Env.PyObject_SetItem(m, h, vR, vS)
	a = m.M
	vT = RY
	goto hq
hr:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vV = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < vV {
		goto b0
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = vW
	if vW != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
b0:
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iq
	c1 = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[398])))
	R0 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[207])))
	R1 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[158])))
	R2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[399])))
	ir = Fn10787(m, c1+829392, iq, RZ, R0, R1, R2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ir
	vX = 898
	if ir == 0 {
		c = 0
		d = vX
		e = h
		f = iq
		g = n
		goto a
	}
	R3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ir)
	a = m.M
	R4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R5 = m.G9
	R6 = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(R6)+uint32(_consts[400])))
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R4 != R5 {
		goto hs
	}
	R7 = m.Env.PyDict_SetItem(m, h, vY, vZ)
	a = m.M
	v0 = R7
ht:
	v1 = 0
	if v1 <= v0 {
		goto hu
	}
	c = 0
	d = vX
	e = h
	f = v1
	g = n
	goto a
hs:
	R8 = m.Env.PyObject_SetItem(m, h, vY, vZ)
	a = m.M
	v0 = R8
	goto ht
hu:
	is = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v2 = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < v2 {
		goto b1
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = v3
	if v3 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
b1:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = it
	c2 = m.G1
	R9 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[401])))
	Sa = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[207])))
	Sb = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[158])))
	Sc = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[402])))
	iu = Fn10787(m, c2+829408, it, R9, Sa, Sb, Sc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iu
	v4 = 911
	if iu == 0 {
		c = 0
		d = v4
		e = h
		f = it
		g = n
		goto a
	}
	Sd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iu)
	a = m.M
	Se = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Sf = m.G9
	Sg = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(Sg)+uint32(_consts[403])))
	v6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Se != Sf {
		goto hv
	}
	Sh = m.Env.PyDict_SetItem(m, h, v5, v6)
	a = m.M
	v7 = Sh
hw:
	v8 = 0
	if v8 <= v7 {
		goto hx
	}
	c = 0
	d = v4
	e = h
	f = v8
	g = n
	goto a
hv:
	Si = m.Env.PyObject_SetItem(m, h, v5, v6)
	a = m.M
	v7 = Si
	goto hw
hx:
	iv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v9 = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < v9 {
		goto b2
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = wa
	if wa != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
b2:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iw
	c3 = m.G1
	Sj = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[404])))
	Sk = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[207])))
	Sl = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[158])))
	Sm = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[405])))
	ix = Fn10787(m, c3+829424, iw, Sj, Sk, Sl, Sm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ix
	wb = 925
	if ix == 0 {
		c = 0
		d = wb
		e = h
		f = iw
		g = n
		goto a
	}
	Sn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ix)
	a = m.M
	So = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Sp = m.G9
	Sq = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(Sq)+uint32(_consts[406])))
	wd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if So != Sp {
		goto hy
	}
	Sr = m.Env.PyDict_SetItem(m, h, wc, wd)
	a = m.M
	we = Sr
hz:
	wf = 0
	if wf <= we {
		goto hA
	}
	c = 0
	d = wb
	e = h
	f = wf
	g = n
	goto a
hy:
	Ss = m.Env.PyObject_SetItem(m, h, wc, wd)
	a = m.M
	we = Ss
	goto hz
hA:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wg = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < wg {
		goto b3
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = wh
	if wh != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
b3:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iz
	c4 = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[407])))
	Su = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[207])))
	Sv = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[158])))
	Sw = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[408])))
	iA = Fn10787(m, c4+829440, iz, St, Su, Sv, Sw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iA
	wi = 928
	if iA == 0 {
		c = 0
		d = wi
		e = h
		f = iz
		g = n
		goto a
	}
	Sx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iA)
	a = m.M
	Sy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Sz = m.G9
	SA = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[269])))
	wk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Sy != Sz {
		goto hB
	}
	SB = m.Env.PyDict_SetItem(m, h, wj, wk)
	a = m.M
	wl = SB
hC:
	wm = 0
	if wm <= wl {
		goto hD
	}
	c = 0
	d = wi
	e = h
	f = wm
	g = n
	goto a
hB:
	SC = m.Env.PyObject_SetItem(m, h, wj, wk)
	a = m.M
	wl = SC
	goto hC
hD:
	iB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wn = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < wn {
		goto b4
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = wo
	if wo != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
b4:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iC
	c5 = m.G1
	SD = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[409])))
	SE = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[207])))
	SF = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[158])))
	SG = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[410])))
	iD = Fn10787(m, c5+829456, iC, SD, SE, SF, SG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iD
	wp = 933
	if iD == 0 {
		c = 0
		d = wp
		e = h
		f = iC
		g = n
		goto a
	}
	SH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iD)
	a = m.M
	SI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	SJ = m.G9
	SK = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(SK)+uint32(_consts[275])))
	wr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if SI != SJ {
		goto hE
	}
	SL = m.Env.PyDict_SetItem(m, h, wq, wr)
	a = m.M
	ws = SL
hF:
	wt = 0
	if wt <= ws {
		goto hG
	}
	c = 0
	d = wp
	e = h
	f = wt
	g = n
	goto a
hE:
	SM = m.Env.PyObject_SetItem(m, h, wq, wr)
	a = m.M
	ws = SM
	goto hF
hG:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wu = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < wu {
		goto b5
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = wv
	if wv != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
b5:
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iF
	c6 = m.G1
	SN = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[411])))
	SO = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[207])))
	SP = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[158])))
	SQ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[412])))
	iG = Fn10787(m, c6+829472, iF, SN, SO, SP, SQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iG
	ww = 936
	if iG == 0 {
		c = 0
		d = ww
		e = h
		f = iF
		g = n
		goto a
	}
	SR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iG)
	a = m.M
	SS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ST = m.G9
	SU = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(SU)+uint32(_consts[413])))
	wy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if SS != ST {
		goto hH
	}
	SV = m.Env.PyDict_SetItem(m, h, wx, wy)
	a = m.M
	wz = SV
hI:
	wA = 0
	if wA <= wz {
		goto hJ
	}
	c = 0
	d = ww
	e = h
	f = wA
	g = n
	goto a
hH:
	SW = m.Env.PyObject_SetItem(m, h, wx, wy)
	a = m.M
	wz = SW
	goto hI
hJ:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wB = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < wB {
		goto b6
	}
	wC = wB + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = wC
	if wC != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
b6:
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iI
	SX = m.G1
	SY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	SZ = *(*int32)(unsafe.Add(a, uint32(SX)+uint32(_consts[215])))
	iJ = Fn10795(m, SY, SZ, ab, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iJ
	if iJ == iI {
		ex = iI
		goto o
	}
	S0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iJ)
	a = m.M
	S1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	S2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10796(m, S1, S2)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	wD = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < wD {
		goto b7
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = wE
	if wE != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
b7:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iL
	wF = m.G1
	S3 = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[158])))
	S4 = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[215])))
	S5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S6 = m.Env.PyDict_SetItem(m, S3, S4, S5)
	a = m.M
	if S6 < iL {
		ex = iL
		goto o
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wG = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < wG {
		goto b8
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = wH
	if wH != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	wI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < wI {
		goto b9
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = wJ
	if wJ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b9:
	iN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	wK = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < wK {
		goto ca
	}
	wL = wK + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = wL
	if wL != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
ca:
	wM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wM
	wN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < wN {
		goto cb
	}
	wO = wN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = wO
	if wO != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cb:
	S7 = m.G1
	S8 = *(*int32)(unsafe.Add(a, uint32(S7)+uint32(_consts[215])))
	bt = Fn10785(m, S8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt
	if bt == 0 {
		P = wM
		Q = 939
		R = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt
	wP = 1
	wQ = m.Env.PyTuple_FromArray(m, b+80, wP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wQ
	if wQ == 0 {
		wR = 0
		iR = 939
		iS = wR
		iT = wR
		iU = wP
		goto aH
	}
	wS = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < wS {
		goto cc
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = wT
	if wT != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cc:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl
	wU = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < wU {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = wU + 1
hK:
	es = 1
	et = 939
	wV = 0
	j = Fn10788(m, bl)
	a = m.M
	if j == 0 {
		wW = 0
		c = wW
		d = et
		e = wW
		f = wV
		g = es
		goto a
	}
	wX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < wX {
		goto cd
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = wY
	if wY != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cd:
	bm = Fn10789(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
	if bm == 0 {
		c = 0
		d = et
		e = j
		f = wV
		g = es
		goto a
	}
	wZ = 0
	w0 = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[205])))
	S9 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[207])))
	iO = Fn10790(m, bm, j, w1, w1, S9, wZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iO
	if iO == 0 {
		c = 0
		d = et
		e = j
		f = wZ
		g = es
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == iP {
		eu = iP
		goto ce
	}
	w2 = 0
	Ta = m.G1
	Tb = m.Env.PyDict_SetItemString(m, iO, Ta+104136, iP)
	a = m.M
	if w2 <= Tb {
		goto hL
	}
	c = 0
	d = et
	e = j
	f = w2
	g = es
	goto a
ce:
	w3 = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < w3 {
		goto cf
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = w4
	if w4 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
cf:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iQ
	w5 = m.Env.PyList_New(m, iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w5
	if w5 != 0 {
		goto dQ
	}
	iR = 939
	iS = j
	iT = iQ
	iU = 1
	goto aH
hL:
	Tc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eu = Tc
	goto ce
dR:
	Ti = m.G31
	Tj = m.Env.PyObject_SetItem(m, iV, w6, Ti)
	a = m.M
	w7 = Tj
	goto dS
dT:
	Tk = m.G1
	Tl = *(*int32)(unsafe.Add(a, uint32(Tk)+uint32(_consts[193])))
	c7 = Fn10785(m, Tl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c7
	ew = 942
	if c7 == 0 {
		c = ev
		d = ew
		e = j
		f = 0
		g = k
		goto a
	}
	Tm = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(Tm)+uint32(_consts[414])))
	Tn = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	w9 = *(*int32)(unsafe.Add(a, uint32(Tn)+72))
	if w9 == 0 {
		goto hM
	}
	To = m.T0[w9].(func(*base.Module, int32, int32) int32)(m, c7, w8)
	a = m.M
	ac = To
hN:
	if ac != 0 {
		goto hO
	}
	c = ev
	d = ew
	e = j
	f = 0
	g = k
	goto a
hM:
	Tp = m.Env.PyObject_GetAttr(m, c7, w8)
	a = m.M
	ac = Tp
	goto hN
hO:
	iW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	xa = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < xa {
		goto cg
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = xb
	if xb != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
cg:
	xc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = xc
	Tq = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(Tq)+uint32(_consts[415])))
	Tr = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	xe = *(*int32)(unsafe.Add(a, uint32(Tr)+72))
	if xe == xc {
		goto hP
	}
	Ts = m.T0[xe].(func(*base.Module, int32, int32) int32)(m, ac, xd)
	a = m.M
	iX = Ts
hQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iX
	if iX != 0 {
		goto hR
	}
	c = 0
	d = ew
	e = j
	f = ac
	g = k
	goto a
hP:
	Tt = m.Env.PyObject_GetAttr(m, ac, xd)
	a = m.M
	iX = Tt
	goto hQ
hR:
	xf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < xf {
		goto ch
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = xg
	if xg != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ch:
	iY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Tu = *(*int32)(unsafe.Add(a, uint32(iY)+4))
	Tv = m.G9
	Tw = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(Tw)+uint32(_consts[416])))
	xi = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Tu != Tv {
		goto hS
	}
	Tx = m.Env.PyDict_SetItem(m, iY, xh, xi)
	a = m.M
	xj = Tx
hT:
	xk = 0
	if xk <= xj {
		goto hU
	}
	c = 0
	d = ew
	e = j
	f = xk
	g = k
	goto a
hS:
	Ty = m.Env.PyObject_SetItem(m, iY, xh, xi)
	a = m.M
	xj = Ty
	goto hT
hU:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	xl = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < xl {
		goto ci
	}
	xm = xl + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = xm
	if xm != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
ci:
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i0
	c8 = m.G1
	Tz = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[417])))
	TA = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[207])))
	TB = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[158])))
	TC = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[418])))
	i1 = Fn10787(m, c8+829488, i0, Tz, TA, TB, TC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i1
	xn = 944
	if i1 == 0 {
		c = 0
		d = xn
		e = j
		f = i0
		g = k
		goto a
	}
	TD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i1)
	a = m.M
	TE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	TF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	TG = m.Env.PyList_Append(m, TE, TF)
	a = m.M
	TH = m.G1
	TI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i2 = *(*int32)(unsafe.Add(a, uint32(TH)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(TI)+64)) = i2
	xo = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < xo {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = xo + 1
hV:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	TJ = *(*int32)(unsafe.Add(a, uint32(i3)+4))
	TK = m.G9
	TL = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(TL)+uint32(_consts[220])))
	xq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if TJ != TK {
		goto hW
	}
	TM = m.Env.PyDict_SetItem(m, i3, xp, xq)
	a = m.M
	xr = TM
hX:
	xs = 0
	if xs <= xr {
		goto hY
	}
	c = 0
	d = xn
	e = j
	f = xs
	g = k
	goto a
hW:
	TN = m.Env.PyObject_SetItem(m, i3, xp, xq)
	a = m.M
	xr = TN
	goto hX
hY:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	xt = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < xt {
		goto cj
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = xu
	if xu != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
cj:
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i5
	c9 = m.G1
	TO = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[420])))
	TP = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[207])))
	TQ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[158])))
	TR = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[421])))
	i6 = Fn10787(m, c9+829504, i5, TO, TP, TQ, TR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i6
	xv = 966
	if i6 == 0 {
		c = 0
		d = xv
		e = j
		f = i5
		g = k
		goto a
	}
	TS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i6)
	a = m.M
	TT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	TU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	TV = m.Env.PyList_Append(m, TT, TU)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	TW = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	TX = m.G9
	TY = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(TY)+uint32(_consts[371])))
	xx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if TW != TX {
		goto hZ
	}
	TZ = m.Env.PyDict_SetItem(m, i7, xw, xx)
	a = m.M
	xy = TZ
h0:
	xz = 0
	if xz <= xy {
		goto h1
	}
	c = 0
	d = xv
	e = j
	f = xz
	g = k
	goto a
hZ:
	T1 = m.Env.PyObject_SetItem(m, i7, xw, xx)
	a = m.M
	xy = T1
	goto h0
h1:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	xA = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < xA {
		goto ck
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = xB
	if xB != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
ck:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i9
	da = m.G1
	T2 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[422])))
	T3 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[207])))
	T4 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[158])))
	T5 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[423])))
	ja = Fn10787(m, da+829520, i9, T2, T3, T4, T5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ja
	xC = 974
	if ja == 0 {
		c = 0
		d = xC
		e = j
		f = i9
		g = k
		goto a
	}
	T6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ja)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T7 = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	T8 = m.G9
	T9 = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(T9)+uint32(_consts[424])))
	xE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T7 != T8 {
		goto h2
	}
	Ua = m.Env.PyDict_SetItem(m, jb, xD, xE)
	a = m.M
	xF = Ua
h3:
	xG = 0
	if xG <= xF {
		goto h4
	}
	c = 0
	d = xC
	e = j
	f = xG
	g = k
	goto a
h2:
	Ub = m.Env.PyObject_SetItem(m, jb, xD, xE)
	a = m.M
	xF = Ub
	goto h3
h4:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	xH = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < xH {
		goto cl
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = xI
	if xI != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
cl:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jd
	db = m.G1
	Uc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[425])))
	Ud = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[207])))
	Ue = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[158])))
	Uf = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[426])))
	je = Fn10787(m, db+829536, jd, Uc, Ud, Ue, Uf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = je
	xJ = 977
	if je == 0 {
		c = 0
		d = xJ
		e = j
		f = jd
		g = k
		goto a
	}
	Ug = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, je)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Uh = *(*int32)(unsafe.Add(a, uint32(jf)+4))
	Ui = m.G9
	Uj = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[427])))
	xL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Uh != Ui {
		goto h5
	}
	Uk = m.Env.PyDict_SetItem(m, jf, xK, xL)
	a = m.M
	xM = Uk
h6:
	xN = 0
	if xN <= xM {
		goto h7
	}
	c = 0
	d = xJ
	e = j
	f = xN
	g = k
	goto a
h5:
	Ul = m.Env.PyObject_SetItem(m, jf, xK, xL)
	a = m.M
	xM = Ul
	goto h6
h7:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	xO = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < xO {
		goto cm
	}
	xP = xO + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = xP
	if xP != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
cm:
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jh
	dc = m.G1
	Um = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[428])))
	Un = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[207])))
	Uo = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[158])))
	Up = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[429])))
	ji = Fn10787(m, dc+829552, jh, Um, Un, Uo, Up)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ji
	xQ = 1014
	if ji == 0 {
		c = 0
		d = xQ
		e = j
		f = jh
		g = k
		goto a
	}
	Uq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ji)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ur = *(*int32)(unsafe.Add(a, uint32(jj)+4))
	Us = m.G9
	Ut = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[430])))
	xS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Ur != Us {
		goto h8
	}
	Uu = m.Env.PyDict_SetItem(m, jj, xR, xS)
	a = m.M
	xT = Uu
h9:
	xU = 0
	if xU <= xT {
		goto ia
	}
	c = 0
	d = xQ
	e = j
	f = xU
	g = k
	goto a
h8:
	Uv = m.Env.PyObject_SetItem(m, jj, xR, xS)
	a = m.M
	xT = Uv
	goto h9
ia:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	xV = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < xV {
		goto cn
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = xW
	if xW != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
cn:
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jl
	dd = m.G1
	Uw = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[431])))
	Ux = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[207])))
	Uy = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[158])))
	Uz = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[432])))
	jm = Fn10787(m, dd+829568, jl, Uw, Ux, Uy, Uz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jm
	xX = 1039
	if jm == 0 {
		c = 0
		d = xX
		e = j
		f = jl
		g = k
		goto a
	}
	UA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jm)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	UB = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	UC = m.G9
	UD = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(UD)+uint32(_consts[433])))
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if UB != UC {
		goto ib
	}
	UE = m.Env.PyDict_SetItem(m, jn, xY, xZ)
	a = m.M
	x0 = UE
ic:
	x1 = 0
	if x1 <= x0 {
		goto id
	}
	c = 0
	d = xX
	e = j
	f = x1
	g = k
	goto a
ib:
	UF = m.Env.PyObject_SetItem(m, jn, xY, xZ)
	a = m.M
	x0 = UF
	goto ic
id:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	x2 = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < x2 {
		goto co
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = x3
	if x3 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
co:
	jp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jp
	de = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[434])))
	UH = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[207])))
	UI = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[158])))
	UJ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[435])))
	jq = Fn10787(m, de+829584, jp, UG, UH, UI, UJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jq
	x4 = 1060
	if jq == 0 {
		c = 0
		d = x4
		e = j
		f = jp
		g = k
		goto a
	}
	UK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jq)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	UL = *(*int32)(unsafe.Add(a, uint32(jr)+4))
	UM = m.G9
	UN = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(UN)+uint32(_consts[436])))
	x6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if UL != UM {
		goto ie
	}
	UO = m.Env.PyDict_SetItem(m, jr, x5, x6)
	a = m.M
	x7 = UO
ig:
	x8 = 0
	if x8 <= x7 {
		goto ih
	}
	c = 0
	d = x4
	e = j
	f = x8
	g = k
	goto a
ie:
	UP = m.Env.PyObject_SetItem(m, jr, x5, x6)
	a = m.M
	x7 = UP
	goto ig
ih:
	js = *(*int32)(unsafe.Add(a, uint32(b)+60))
	x9 = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < x9 {
		goto cp
	}
	ya = x9 + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = ya
	if ya != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
cp:
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jt
	df = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[437])))
	UR = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[207])))
	US = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[158])))
	UT = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[438])))
	ju = Fn10787(m, df+829600, jt, UQ, UR, US, UT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ju
	yb = 1100
	if ju == 0 {
		c = 0
		d = yb
		e = j
		f = jt
		g = k
		goto a
	}
	UU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ju)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	UV = *(*int32)(unsafe.Add(a, uint32(jv)+4))
	UW = m.G9
	UX = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[439])))
	yd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if UV != UW {
		goto ii
	}
	UY = m.Env.PyDict_SetItem(m, jv, yc, yd)
	a = m.M
	ye = UY
ij:
	yf = 0
	if yf <= ye {
		goto ik
	}
	c = 0
	d = yb
	e = j
	f = yf
	g = k
	goto a
ii:
	UZ = m.Env.PyObject_SetItem(m, jv, yc, yd)
	a = m.M
	ye = UZ
	goto ij
ik:
	jw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	yg = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < yg {
		goto cq
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = yh
	if yh != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
cq:
	jx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jx
	dg = m.G1
	U0 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[440])))
	U1 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[207])))
	U2 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[158])))
	U3 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[441])))
	jy = Fn10787(m, dg+829616, jx, U0, U1, U2, U3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jy
	yi = 1103
	if jy == 0 {
		c = 0
		d = yi
		e = j
		f = jx
		g = k
		goto a
	}
	U4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jy)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U5 = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	U6 = m.G9
	U7 = m.G1
	yj = *(*int32)(unsafe.Add(a, uint32(U7)+uint32(_consts[442])))
	yk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if U5 != U6 {
		goto il
	}
	U8 = m.Env.PyDict_SetItem(m, jz, yj, yk)
	a = m.M
	yl = U8
im:
	ym = 0
	if ym <= yl {
		goto in
	}
	c = 0
	d = yi
	e = j
	f = ym
	g = k
	goto a
il:
	U9 = m.Env.PyObject_SetItem(m, jz, yj, yk)
	a = m.M
	yl = U9
	goto im
in:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	yn = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < yn {
		goto cr
	}
	yo = yn + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = yo
	if yo != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
cr:
	yp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = yp
	jB = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jB
	dh = 1134
	if jB == 0 {
		c = 0
		d = dh
		e = j
		f = yp
		g = k
		goto a
	}
	yq = 0
	yr = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[443])))
	Vb = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[444])))
	Vc = m.Env.PyDict_SetItem(m, jB, Va, Vb)
	a = m.M
	if !(yq <= Vc) {
		c = 0
		d = dh
		e = j
		f = yq
		g = k
		goto a
	}
	ys = m.G1
	yt = 0
	Vd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Ve = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[445])))
	Vf = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[446])))
	Vg = m.Env.PyDict_SetItem(m, Vd, Ve, Vf)
	a = m.M
	if !(yt <= Vg) {
		c = 0
		d = dh
		e = j
		f = yt
		g = k
		goto a
	}
	yu = 0
	di = m.G1
	Vh = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[447])))
	Vi = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[207])))
	Vj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[158])))
	Vk = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[448])))
	ad = Fn10787(m, di+829632, yu, Vh, Vi, Vj, Vk)
	a = m.M
	if ad == 0 {
		c = 0
		d = dh
		e = j
		f = yu
		g = k
		goto a
	}
	Vl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = jC
	yv = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < yv {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(jC))) = yv + 1
	jD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	yw = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < yw {
		goto B
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = yx
	if yx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	jE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Vm = *(*int32)(unsafe.Add(a, uint32(jE)+4))
	Vn = m.G9
	Vo = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[449])))
	if Vm != Vn {
		goto io
	}
	Vp = m.Env.PyDict_SetItem(m, jE, yy, ad)
	a = m.M
	yz = Vp
ip:
	if 0 <= yz {
		goto iq
	}
	c = 0
	d = dh
	e = j
	f = ad
	g = k
	goto a
io:
	Vq = m.Env.PyObject_SetItem(m, jE, yy, ad)
	a = m.M
	yz = Vq
	goto ip
iq:
	yA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < yA {
		goto cs
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = yB
	if yB != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cs:
	yC = 1146
	yD = 0
	dj = m.G1
	Vr = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[450])))
	Vs = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[207])))
	Vt = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[158])))
	Vu = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[451])))
	a1 = Fn10787(m, dj+829648, yD, Vr, Vs, Vt, Vu)
	a = m.M
	if a1 == 0 {
		c = 0
		d = yC
		e = j
		f = yD
		g = k
		goto a
	}
	Vv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Vw = *(*int32)(unsafe.Add(a, uint32(jF)+4))
	Vx = m.G9
	Vy = m.G1
	yE = *(*int32)(unsafe.Add(a, uint32(Vy)+uint32(_consts[452])))
	if Vw != Vx {
		goto ir
	}
	Vz = m.Env.PyDict_SetItem(m, jF, yE, a1)
	a = m.M
	yF = Vz
is:
	if 0 <= yF {
		goto it
	}
	c = 0
	d = yC
	e = j
	f = a1
	g = k
	goto a
ir:
	VA = m.Env.PyObject_SetItem(m, jF, yE, a1)
	a = m.M
	yF = VA
	goto is
it:
	yG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < yG {
		goto ct
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = yH
	if yH != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ct:
	yI = 1182
	yJ = 0
	dk = m.G1
	VB = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[453])))
	VC = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[207])))
	VD = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[158])))
	VE = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[454])))
	a2 = Fn10787(m, dk+829664, yJ, VB, VC, VD, VE)
	a = m.M
	if a2 == 0 {
		c = 0
		d = yI
		e = j
		f = yJ
		g = k
		goto a
	}
	VF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	VG = *(*int32)(unsafe.Add(a, uint32(jG)+4))
	VH = m.G9
	VI = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(VI)+uint32(_consts[455])))
	if VG != VH {
		goto iu
	}
	VJ = m.Env.PyDict_SetItem(m, jG, yK, a2)
	a = m.M
	yL = VJ
iv:
	if 0 <= yL {
		goto iw
	}
	c = 0
	d = yI
	e = j
	f = a2
	g = k
	goto a
iu:
	VK = m.Env.PyObject_SetItem(m, jG, yK, a2)
	a = m.M
	yL = VK
	goto iv
iw:
	yM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < yM {
		goto cu
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = yN
	if yN != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cu:
	yO = 1189
	yP = 0
	dl = m.G1
	VL = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[456])))
	VM = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[207])))
	VN = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[158])))
	VO = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[457])))
	a3 = Fn10787(m, dl+829680, yP, VL, VM, VN, VO)
	a = m.M
	if a3 == 0 {
		c = 0
		d = yO
		e = j
		f = yP
		g = k
		goto a
	}
	VP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	VQ = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	VR = m.G9
	VS = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(VS)+uint32(_consts[458])))
	if VQ != VR {
		goto ix
	}
	VT = m.Env.PyDict_SetItem(m, jH, yQ, a3)
	a = m.M
	yR = VT
iy:
	if 0 <= yR {
		goto iz
	}
	c = 0
	d = yO
	e = j
	f = a3
	g = k
	goto a
ix:
	VU = m.Env.PyObject_SetItem(m, jH, yQ, a3)
	a = m.M
	yR = VU
	goto iy
iz:
	yS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < yS {
		goto cv
	}
	yT = yS + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = yT
	if yT != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cv:
	yU = 1217
	yV = 0
	dm = m.G1
	VV = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[459])))
	VW = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[207])))
	VX = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[158])))
	VY = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[460])))
	a4 = Fn10787(m, dm+829696, yV, VV, VW, VX, VY)
	a = m.M
	if a4 == 0 {
		c = 0
		d = yU
		e = j
		f = yV
		g = k
		goto a
	}
	VZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V0 = *(*int32)(unsafe.Add(a, uint32(jI)+4))
	V1 = m.G9
	V2 = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(V2)+uint32(_consts[461])))
	if V0 != V1 {
		goto iA
	}
	V3 = m.Env.PyDict_SetItem(m, jI, yW, a4)
	a = m.M
	yX = V3
iB:
	if 0 <= yX {
		goto iC
	}
	c = 0
	d = yU
	e = j
	f = a4
	g = k
	goto a
iA:
	V4 = m.Env.PyObject_SetItem(m, jI, yW, a4)
	a = m.M
	yX = V4
	goto iB
iC:
	yY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < yY {
		goto cw
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = yZ
	if yZ != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cw:
	y0 = 1220
	y1 = 0
	dn = m.G1
	V5 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[462])))
	V6 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[207])))
	V7 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[158])))
	V8 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[463])))
	ae = Fn10787(m, dn+829712, y1, V5, V6, V7, V8)
	a = m.M
	if ae == 0 {
		c = 0
		d = y0
		e = j
		f = y1
		g = k
		goto a
	}
	V9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	Wa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Wb = m.Env.PyList_Append(m, Wa, ae)
	a = m.M
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Wc = *(*int32)(unsafe.Add(a, uint32(jJ)+4))
	Wd = m.G9
	We = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(We)+uint32(_consts[403])))
	if Wc != Wd {
		goto iD
	}
	Wf = m.Env.PyDict_SetItem(m, jJ, y2, ae)
	a = m.M
	y3 = Wf
iE:
	if 0 <= y3 {
		goto iF
	}
	c = 0
	d = y0
	e = j
	f = ae
	g = k
	goto a
iD:
	Wg = m.Env.PyObject_SetItem(m, jJ, y2, ae)
	a = m.M
	y3 = Wg
	goto iE
iF:
	y4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < y4 {
		goto cx
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = y5
	if y5 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cx:
	y6 = 1230
	y7 = 0
	do = m.G1
	Wh = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[464])))
	Wi = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[207])))
	Wj = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[158])))
	Wk = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[465])))
	a5 = Fn10787(m, do+829728, y7, Wh, Wi, Wj, Wk)
	a = m.M
	if a5 == 0 {
		c = 0
		d = y6
		e = j
		f = y7
		g = k
		goto a
	}
	Wl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Wm = *(*int32)(unsafe.Add(a, uint32(jK)+4))
	Wn = m.G9
	Wo = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(Wo)+uint32(_consts[466])))
	if Wm != Wn {
		goto iG
	}
	Wp = m.Env.PyDict_SetItem(m, jK, y8, a5)
	a = m.M
	y9 = Wp
iH:
	if 0 <= y9 {
		goto iI
	}
	c = 0
	d = y6
	e = j
	f = a5
	g = k
	goto a
iG:
	Wq = m.Env.PyObject_SetItem(m, jK, y8, a5)
	a = m.M
	y9 = Wq
	goto iH
iI:
	za = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < za {
		goto cy
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = zb
	if zb != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cy:
	zc = 1238
	zd = 0
	dp = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[467])))
	Ws = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[207])))
	Wt = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[158])))
	Wu = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[468])))
	a6 = Fn10787(m, dp+829744, zd, Wr, Ws, Wt, Wu)
	a = m.M
	if a6 == 0 {
		c = 0
		d = zc
		e = j
		f = zd
		g = k
		goto a
	}
	Wv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ww = *(*int32)(unsafe.Add(a, uint32(jL)+4))
	Wx = m.G9
	Wy = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(Wy)+uint32(_consts[469])))
	if Ww != Wx {
		goto iJ
	}
	Wz = m.Env.PyDict_SetItem(m, jL, ze, a6)
	a = m.M
	zf = Wz
iK:
	if 0 <= zf {
		goto iL
	}
	c = 0
	d = zc
	e = j
	f = a6
	g = k
	goto a
iJ:
	WA = m.Env.PyObject_SetItem(m, jL, ze, a6)
	a = m.M
	zf = WA
	goto iK
iL:
	zg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < zg {
		goto cz
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = zh
	if zh != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cz:
	zi = 1241
	zj = 0
	dq = m.G1
	WB = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[470])))
	WC = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[207])))
	WD = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[158])))
	WE = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[471])))
	af = Fn10787(m, dq+829760, zj, WB, WC, WD, WE)
	a = m.M
	if af == 0 {
		c = 0
		d = zi
		e = j
		f = zj
		g = k
		goto a
	}
	WF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	WG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	WH = m.Env.PyList_Append(m, WG, af)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WI = *(*int32)(unsafe.Add(a, uint32(jM)+4))
	WJ = m.G9
	WK = m.G1
	zk = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[239])))
	if WI != WJ {
		goto iM
	}
	WL = m.Env.PyDict_SetItem(m, jM, zk, af)
	a = m.M
	zl = WL
iN:
	if 0 <= zl {
		goto iO
	}
	c = 0
	d = zi
	e = j
	f = af
	g = k
	goto a
iM:
	WM = m.Env.PyObject_SetItem(m, jM, zk, af)
	a = m.M
	zl = WM
	goto iN
iO:
	zm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < zm {
		goto cA
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = zn
	if zn != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cA:
	zo = 939
	WN = m.G1
	WO = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[205])))
	WP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7 = Fn10795(m, bm, WO, j, WP)
	a = m.M
	if a7 != 0 {
		goto dG
	}
	G = zo
	H = j
	I = k
	goto f
dH:
	zu = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < zu {
		goto cB
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = zv
	if zv != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cB:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zw = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < zw {
		goto cC
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = zx
	if zx != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	zy = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < zy {
		goto cD
	}
	zz = zy + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = zz
	if zz != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	zA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < zA {
		goto cE
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = zB
	if zB != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cE:
	jP = 0
	WV = m.G1
	WW = *(*int32)(unsafe.Add(a, uint32(WV)+uint32(_consts[215])))
	bu = Fn10785(m, WW)
	a = m.M
	if bu == 0 {
		zC = 0
		c = zC
		d = 1246
		e = zC
		f = jP
		g = k
		goto a
	}
	WX = m.G1
	WY = *(*int32)(unsafe.Add(a, uint32(WX)+uint32(_consts[198])))
	a8 = Fn10785(m, WY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8
	if a8 == 0 {
		goto C
	}
	WZ = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(WZ)+uint32(_consts[472])))
	W0 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	zE = *(*int32)(unsafe.Add(a, uint32(W0)+72))
	if zE == 0 {
		goto iP
	}
	W1 = m.T0[zE].(func(*base.Module, int32, int32) int32)(m, a8, zD)
	a = m.M
	jQ = W1
iQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jQ
	if jQ == 0 {
		goto C
	}
	zF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < zF {
		goto cF
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = zG
	if zG != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	W3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W3
	K = m.Env.PyTuple_FromArray(m, b+80, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	if K == 0 {
		goto C
	}
	zH = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < zH {
		goto cG
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = zI
	if zI != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cG:
	jR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zJ = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < zJ {
		goto cH
	}
	zK = zJ + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = zK
	if zK != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	zL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < zL {
		zM = K
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = zL + 1
	W4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zM = W4
iR:
	t = Fn10788(m, zM)
	a = m.M
	if t != 0 {
		goto iS
	}
	zN = 0
	c = zN
	d = 1246
	e = zN
	f = jP
	g = k
	goto a
C:
	c = 0
	d = 1246
	e = bu
	f = jP
	g = k
	goto a
iP:
	W2 = m.Env.PyObject_GetAttr(m, a8, zD)
	a = m.M
	jQ = W2
	goto iQ
iS:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zO = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < zO {
		goto cI
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = zP
	if zP != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
cI:
	jT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jT
	jU = Fn10789(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jU
	if jU == jT {
		dx = jT
		dy = k
		goto l
	}
	zQ = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[473])))
	W5 = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[207])))
	l = Fn10790(m, jU, t, zR, zR, W5, 0)
	a = m.M
	if l != 0 {
		goto iT
	}
	zS = 0
	c = zS
	d = 1246
	e = t
	f = zS
	g = k
	goto a
l:
	c = 0
	d = 1246
	e = t
	f = dx
	g = dy
	goto a
iT:
	if t == K {
		goto iU
	}
	W6 = m.G1
	W7 = m.Env.PyDict_SetItemString(m, l, W6+104136, K)
	a = m.M
	if W7 < 0 {
		dx = l
		dy = k
		goto l
	}
iU:
	zT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < zT {
		goto cJ
	}
	zU = zT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = zU
	if zU != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cJ:
	zV = 0
	bn = m.Env.PyList_New(m, zV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bn
	if bn == zV {
		dx = l
		dy = k
		goto l
	}
	W8 = m.G1
	W9 = *(*int32)(unsafe.Add(a, uint32(W8)+uint32(_consts[180])))
	dr = Fn10785(m, W9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dr
	if dr == 0 {
		bw = 0
		km = 1248
		bx = t
		by = l
		kn = 1
		goto F
	}
	Xa = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(Xa)+uint32(_consts[474])))
	Xb = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	zX = *(*int32)(unsafe.Add(a, uint32(Xb)+72))
	if zX == 0 {
		goto iV
	}
	Xc = m.T0[zX].(func(*base.Module, int32, int32) int32)(m, dr, zW)
	a = m.M
	jV = Xc
iW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jV
	B = 1
	zY = 1248
	if jV != 0 {
		goto iX
	}
	c = 0
	d = zY
	e = t
	f = l
	g = B
	goto a
iV:
	Xd = m.Env.PyObject_GetAttr(m, dr, zW)
	a = m.M
	jV = Xd
	goto iW
iX:
	jW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	zZ = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < zZ {
		goto cK
	}
	z0 = zZ + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = z0
	if z0 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Xe = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Xf = m.G9
	Xg = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(Xg)+uint32(_consts[475])))
	z2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Xe != Xf {
		goto iY
	}
	Xh = m.Env.PyDict_SetItem(m, l, z1, z2)
	a = m.M
	z3 = Xh
iZ:
	if 0 <= z3 {
		goto i0
	}
	c = 0
	d = zY
	e = t
	f = l
	g = B
	goto a
iY:
	Xi = m.Env.PyObject_SetItem(m, l, z1, z2)
	a = m.M
	z3 = Xi
	goto iZ
i0:
	jX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	z4 = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < z4 {
		goto cL
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = z5
	if z5 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Xj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Xk = m.G9
	z6 = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[167])))
	z8 = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[476])))
	if Xj != Xk {
		goto i1
	}
	Xl = m.Env.PyDict_SetItem(m, l, z8, z7)
	a = m.M
	z9 = Xl
i2:
	Aa = 0
	if Aa <= z9 {
		goto i3
	}
	c = Aa
	d = 1249
	e = t
	f = l
	g = B
	goto a
i1:
	Xm = m.Env.PyObject_SetItem(m, l, z8, z7)
	a = m.M
	z9 = Xm
	goto i2
i3:
	ds = m.G1
	Xn = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[477])))
	Xo = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[207])))
	Xp = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[158])))
	Xq = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[478])))
	jY = Fn10787(m, ds+829776, 0, Xn, Xo, Xp, Xq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jY
	Ab = 1251
	if jY == 0 {
		c = 0
		d = Ab
		e = t
		f = l
		g = B
		goto a
	}
	Xr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jY)
	a = m.M
	Xs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Xt = m.Env.PyList_Append(m, bn, Xs)
	a = m.M
	Xu = m.G1
	Xv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jZ = *(*int32)(unsafe.Add(a, uint32(Xu)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(Xv)+64)) = jZ
	Ac = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < Ac {
		goto i4
	}
	*(*int32)(unsafe.Add(a, uint32(jZ))) = Ac + 1
i4:
	Xw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Xx = m.G9
	Xy = m.G1
	Ad = *(*int32)(unsafe.Add(a, uint32(Xy)+uint32(_consts[220])))
	Ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Xw != Xx {
		goto i5
	}
	Xz = m.Env.PyDict_SetItem(m, l, Ad, Ae)
	a = m.M
	Af = Xz
i6:
	if 0 <= Af {
		goto i7
	}
	c = 0
	d = Ab
	e = t
	f = l
	g = B
	goto a
i5:
	XA = m.Env.PyObject_SetItem(m, l, Ad, Ae)
	a = m.M
	Af = XA
	goto i6
i7:
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Ag = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < Ag {
		goto cM
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(j0))) = Ah
	if Ah != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, j0)
	a = m.M
cM:
	Ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Ai
	dt = m.G1
	XB = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[479])))
	XC = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[207])))
	XD = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[158])))
	XE = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[480])))
	j1 = Fn10787(m, dt+829792, Ai, XB, XC, XD, XE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j1
	Aj = 1263
	if j1 == 0 {
		c = 0
		d = Aj
		e = t
		f = l
		g = B
		goto a
	}
	XF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j1)
	a = m.M
	XG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	XH = m.G9
	XI = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(XI)+uint32(_consts[406])))
	Al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if XG != XH {
		goto i8
	}
	XJ = m.Env.PyDict_SetItem(m, l, Ak, Al)
	a = m.M
	Am = XJ
i9:
	if 0 <= Am {
		goto ja
	}
	c = 0
	d = Aj
	e = t
	f = l
	g = B
	goto a
i8:
	XK = m.Env.PyObject_SetItem(m, l, Ak, Al)
	a = m.M
	Am = XK
	goto i9
ja:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	An = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < An {
		goto cN
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = Ao
	if Ao != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
cN:
	Ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Ap
	du = m.G1
	XL = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[481])))
	XM = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[207])))
	XN = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[158])))
	XO = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[482])))
	j3 = Fn10787(m, du+829808, Ap, XL, XM, XN, XO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j3
	Aq = 1266
	if j3 == 0 {
		c = 0
		d = Aq
		e = t
		f = l
		g = B
		goto a
	}
	XP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j3)
	a = m.M
	XQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	XR = m.G9
	XS = m.G1
	Ar = *(*int32)(unsafe.Add(a, uint32(XS)+uint32(_consts[424])))
	As = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if XQ != XR {
		goto jb
	}
	XT = m.Env.PyDict_SetItem(m, l, Ar, As)
	a = m.M
	At = XT
jc:
	if 0 <= At {
		goto jd
	}
	c = 0
	d = Aq
	e = t
	f = l
	g = B
	goto a
jb:
	XU = m.Env.PyObject_SetItem(m, l, Ar, As)
	a = m.M
	At = XU
	goto jc
jd:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Au = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < Au {
		goto cO
	}
	Av = Au + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = Av
	if Av != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, j4)
	a = m.M
cO:
	Aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Aw
	dv = m.G1
	XV = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[483])))
	XW = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[207])))
	XX = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[158])))
	XY = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[484])))
	j5 = Fn10787(m, dv+829824, Aw, XV, XW, XX, XY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j5
	Ax = 1282
	if j5 == 0 {
		c = 0
		d = Ax
		e = t
		f = l
		g = B
		goto a
	}
	XZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j5)
	a = m.M
	X0 = m.G1
	X1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j6 = *(*int32)(unsafe.Add(a, uint32(X0)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(X1)+64)) = j6
	Ay = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < Ay {
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(j6))) = Ay + 1
je:
	X2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	X3 = m.G9
	X4 = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(X4)+uint32(_consts[485])))
	AA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X2 != X3 {
		goto jf
	}
	X5 = m.Env.PyDict_SetItem(m, l, Az, AA)
	a = m.M
	AB = X5
jg:
	if 0 <= AB {
		goto jh
	}
	c = 0
	d = Ax
	e = t
	f = l
	g = B
	goto a
jf:
	X6 = m.Env.PyObject_SetItem(m, l, Az, AA)
	a = m.M
	AB = X6
	goto jg
jh:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	AC = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < AC {
		goto cP
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = AD
	if AD != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
cP:
	AE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = AE
	dw = m.G1
	X7 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[486])))
	X8 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[207])))
	X9 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[158])))
	Ya = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[487])))
	j8 = Fn10787(m, dw+829840, AE, X7, X8, X9, Ya)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j8
	AF = 1324
	if j8 == 0 {
		c = 0
		d = AF
		e = t
		f = l
		g = B
		goto a
	}
	Yb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j8)
	a = m.M
	Yc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Yd = m.G9
	Ye = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(Ye)+uint32(_consts[488])))
	AH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Yc != Yd {
		goto ji
	}
	Yf = m.Env.PyDict_SetItem(m, l, AG, AH)
	a = m.M
	AI = Yf
jj:
	if 0 <= AI {
		goto jk
	}
	c = 0
	d = AF
	e = t
	f = l
	g = B
	goto a
ji:
	Yg = m.Env.PyObject_SetItem(m, l, AG, AH)
	a = m.M
	AI = Yg
	goto jj
jk:
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	AJ = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < AJ {
		goto cQ
	}
	AK = AJ + -1
	*(*int32)(unsafe.Add(a, uint32(j9))) = AK
	if AK != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, j9)
	a = m.M
cQ:
	AL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = AL
	Yh = m.G1
	Yi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Yj = *(*int32)(unsafe.Add(a, uint32(Yh)+uint32(_consts[473])))
	ka = Fn10795(m, Yi, Yj, t, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ka
	if ka == AL {
		dx = l
		dy = B
		goto l
	}
	Yk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ka)
	a = m.M
	Yl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10796(m, bn, Yl)
	a = m.M
	AM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < AM {
		goto cR
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = AN
	if AN != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cR:
	AO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = AO
	AP = m.G1
	Ym = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[158])))
	Yn = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[473])))
	Yo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Yp = m.Env.PyDict_SetItem(m, Ym, Yn, Yo)
	a = m.M
	if Yp < AO {
		dx = l
		dy = B
		goto l
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	AQ = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < AQ {
		goto cS
	}
	AR = AQ + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = AR
	if AR != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	AS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < AS {
		goto cT
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = AT
	if AT != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
cT:
	kc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	AU = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < AU {
		goto cU
	}
	AV = AU + -1
	*(*int32)(unsafe.Add(a, uint32(kc))) = AV
	if AV != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, kc)
	a = m.M
cU:
	AW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = AW
	AX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < AX {
		goto cV
	}
	AY = AX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = AY
	if AY != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cV:
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv == 0 {
		u = AW
		goto d
	}
	AZ = 0
	A0 = m.G1
	Yq = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[158])))
	Yr = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[489])))
	Ys = m.Env.PyDict_SetItem(m, Yq, Yr, bv)
	a = m.M
	if !(AZ <= Ys) {
		kg = AZ
		kh = 1
		ki = bv
		goto O
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < A1 {
		goto k
	}
	A2 = A1 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = A2
	if A2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	goto k
cZ:
	YA = m.Env.PyErr_Occurred(m)
	a = m.M
	if YA != 0 {
		goto k
	}
	YB = m.G1
	YC = m.G3
	YD = *(*int32)(unsafe.Add(a, uint32(YC)))
	m.Env.PyErr_SetString(m, YD, YB+20593)
	a = m.M
	goto k
c1:
	Bv = 0
	goto c2
}
