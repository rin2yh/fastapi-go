//go:build !arm64 && !amd64

package p28

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p27"
	"unsafe"
)

func Fn374(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, b, d, f, g, k, l, c, n, h, i int32
	_ = l
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	l = Fn382(m, k, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = Fn375(m, l0, c, l1)
	a = m.M
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return n
}
func Fn3412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var zP, c, mK, gT, mL, zQ, mM, mN, gU, zR, jV, zS, mO, mP, mQ, mR int32
	var mS, b, mT, mU, mV, mW, mX, zT, jW, zU, d6, mY, mZ, zV, zW, zX int32
	var m0, bb, zY, m1, zZ, m2, z0, z1, a3, gV, m3, m4, m5, z2, jX, z3 int32
	var d7, m6, m7, z4, z5, z6, m8, cK, z7, z8, jY, jZ, m9, na, nb, nc int32
	var nd, ne, d8, cL, nf, bU, ng, nh, ni, nj, nk, nl, z9, nm, j0, Aa int32
	var nn, Ab, Ac, no, np, nq, Ad, nr, j1, Ae, ns, Af, Ag, nt, nu, Ah int32
	var nv, j2, Ai, nw, Aj, Ak, nx, ny, nz, nA, nB, j3, Al, nC, Am, An int32
	var nD, nE, Ao, nF, j4, Ap, nG, Aq, Ar, As, At, nH, nI, Au, nJ, nK int32
	var j5, Av, nL, Aw, Ax, nM, nN, Ay, nO, nP, j6, Az, nQ, AA, AB, nR int32
	var nS, AC, nT, j7, AD, nU, AE, AF, nV, j8, AG, nW, j9, AH, nX, AI int32
	var AJ, aG, nY, nZ, ka, AK, AL, bV, n0, kb, n1, n2, n3, AM, n4, kc int32
	var AN, n5, AO, AP, n6, n7, n8, n9, AQ, oa, kd, AR, ob, AS, AT, aH int32
	var oc, od, AU, AV, ke, gW, oe, kf, of, og, oh, oi, oj, AW, ok, kg int32
	var AX, ol, AY, AZ, bc, om, A0, A1, on, A2, A3, A4, kh, oo, op, A5 int32
	var oq, ki, A6, or, A7, A8, bd, os, A9, Ba, ot, Bb, Bc, Bd, kj, ou int32
	var ov, cM, Be, kk, ow, Bf, Bg, ox, kl, oy, Bh, oz, oA, oB, d9, gX int32
	var gY, gZ, o, Bi, km, oC, Bj, Bk, oD, kn, oE, Bl, oF, p, k, ea int32
	var g0, oG, ko, bo, bp, aA, oH, oI, Bm, Bn, oJ, Bo, Bp, Bq, Br, Bs int32
	var eb, Bt, Bu, Bv, Bw, kp, oK, oL, oM, Bx, By, Bz, d, oN, e, oO int32
	var oP, oQ, oR, BA, BB, oS, BC, BD, BE, BF, aI, oT, oU, oV, oW, kq int32
	var BG, BH, BI, BJ, oX, BK, BL, oY, oZ, BM, BN, BO, aJ, o0, BP, o1 int32
	var kr, g1, BQ, BR, BS, o2, bq, BT, BU, o3, BV, BW, o4, o5, o6, o7 int32
	var o8, ec, u, o9, pa, pb, pc, ks, BX, BY, ed, pd, pe, pf, kt, pg int32
	var ph, pi, f, pj, pk, BZ, pl, B0, ku, B1, B2, pm, B3, B4, pn, B5 int32
	var po, br, pp, pq, B6, B7, B8, B9, ee, Ca, Cb, Cc, Cd, Ce, kv, aa int32
	var ef, Cf, aB, af, pr, ps, Cg, Ch, Ci, pt, Cj, pu, pv, Ck, Cl, Cm int32
	var Cn, pw, px, Co, Cp, Cq, Cr, py, pz, Cs, Ct, Cu, Cv, eg, Cw, Cx int32
	var Cy, Cz, pA, CA, aC, eh, CB, bs, aD, pB, pC, CC, CD, CE, CF, ei int32
	var CG, CH, CI, CJ, CK, kw, a4, ej, CL, CM, CN, a5, aK, CO, a6, ag int32
	var pD, CP, CQ, CR, CS, kx, pE, CT, CU, CV, CW, g2, CX, CY, CZ, C0 int32
	var C1, pF, ky, C2, pG, C3, C4, be, C5, pH, pI, C6, C7, pJ, C8, C9 int32
	var Da, bW, Db, pK, pL, Dc, Dd, kz, kA, pM, pN, pO, pP, g3, pQ, pR int32
	var cN, De, bX, pS, g4, pT, pU, pV, pW, pX, pY, pZ, p0, g5, p1, p2 int32
	var p3, p4, Df, cO, Dg, p5, aL, p6, Dh, Di, p7, Dj, p8, ah, p9, Dk int32
	var Dl, qa, Dm, ai, Dn, kB, qb, Do, kC, qc, Dp, Dq, qd, Dr, kD, qe int32
	var Ds, Dt, qf, Du, qg, Dv, qh, bt, qi, qj, Dw, Dx, Dy, Dz, ek, DA int32
	var DB, DC, DD, kE, DE, q, el, DF, aM, a7, qk, ql, DG, DH, DI, DJ int32
	var qm, qn, DK, DL, DM, DN, qo, qp, DO, DP, DQ, DR, qq, qr, DS, DT int32
	var DU, DV, em, DW, DX, DY, DZ, D0, kF, T, en, D1, aN, bf, qs, qt int32
	var D2, D3, D4, D5, qu, qv, D6, D7, D8, D9, qw, qx, Ea, Eb, Ec, Ed int32
	var qy, qz, Ee, Ef, Eg, Eh, eo, Ei, Ej, Ek, El, kG, Em, ab, ep, En int32
	var bu, bv, qA, qB, Eo, Ep, Eq, Er, eq, Es, Et, Eu, Ev, Ew, kH, aj int32
	var er, Ex, bw, bY, qC, qD, Ey, Ez, EA, EB, es, EC, ED, EE, EF, kI int32
	var EG, aO, et, EH, EI, EJ, aP, bZ, EK, ak, kJ, qE, EL, EM, EN, eu int32
	var EO, qF, EP, EQ, ER, ES, qG, ET, EU, EV, EW, qH, EX, EY, EZ, E0 int32
	var g6, E1, E2, E3, E4, E5, qI, kK, E6, qJ, E7, E8, bg, qK, E9, qL int32
	var Fa, Fb, qM, Fc, Fd, Fe, b0, Ff, a8, qN, qO, Fg, Fh, kL, kM, qP int32
	var qQ, qR, qS, qT, g7, qU, cP, Fi, b1, qV, g8, qW, qX, qY, qZ, q0 int32
	var q1, q2, q3, g9, q4, q5, q6, q7, Fj, ha, Fk, q8, b2, Fl, q9, r int32
	var hb, Fm, Fn, ra, Fo, Fp, Fq, rb, kN, Fr, rc, Fs, Ft, aQ, Fu, rd int32
	var al, re, rf, Fv, Fw, kO, hc, rg, kP, rh, ri, rj, Fx, am, rk, rl int32
	var Fy, Fz, FA, ev, bx, an, FB, FC, ew, ex, rm, rn, kQ, kR, ro, rp int32
	var hd, b3, he, ey, FD, FE, ez, rq, rr, FF, eA, rs, FG, ao, rt, FH int32
	var ap, FI, FJ, ru, rv, FK, kS, rw, FL, rx, FM, hf, FN, ry, FO, FP int32
	var FQ, kT, rz, FR, FS, rA, FT, kU, rB, FU, FV, rC, FW, by, rD, rE int32
	var FX, FY, FZ, F0, eB, F1, F2, F3, F4, F5, kV, h, eC, F6, aR, cQ int32
	var rF, rG, F7, F8, F9, Ga, rH, rI, Gb, Gc, Gd, Ge, rJ, rK, Gf, Gg int32
	var Gh, Gi, rL, rM, Gj, Gk, Gl, Gm, eD, Gn, Go, Gp, Gq, kW, Gr, i int32
	var eE, Gs, bz, eF, rN, rO, Gt, Gu, Gv, Gw, eG, Gx, Gy, Gz, GA, GB int32
	var kX, l, eH, GC, aS, hg, rP, rQ, GD, GE, GF, GG, rR, rS, GH, GI int32
	var GJ, GK, rT, rU, GL, GM, GN, GO, rV, rW, GP, GQ, GR, GS, eI, GT int32
	var GU, GV, GW, kY, GX, s, eJ, GY, aT, kZ, rX, rY, GZ, G2, G3, G4 int32
	var rZ, r0, G6, G7, G8, Ha, r1, r2, Hb, Hc, Hd, He, r3, r4, Hf, Hg int32
	var Hh, Hi, eK, Hj, Hk, Hl, Hm, Hn, k0, U, eL, Ho, bA, r5, r6, r7 int32
	var Hp, Hq, Hr, Hs, eM, Ht, Hu, Hv, Hw, k1, Hx, ac, eN, Hy, bB, r8 int32
	var r9, Hz, HA, HB, HC, eO, HD, HE, HF, HG, HH, k2, aq, eP, HI, bC int32
	var sa, sb, HJ, HK, HL, HM, k3, eQ, HN, HO, HP, HQ, sc, HR, aU, k4 int32
	var eR, HS, HT, HU, aV, hh, HV, bh, g, sd, se, HW, HX, HY, HZ, sf int32
	var H0, H1, H2, H3, sg, H4, H5, H6, H7, sh, H8, H9, Ia, Ib, si, Ic int32
	var Id, Ie, If, sj, Ig, Ih, Ii, Ij, sk, Ik, Il, Im, In, k5, Io, Ip int32
	var Iq, Ir, Is, sl, k6, It, sm, Iu, Iv, bi, Iw, sn, Ix, Iy, so, Iz int32
	var IA, IB, a9, IC, bD, sp, sq, ID, sr, k7, IE, ss, IF, IG, bj, IH int32
	var st, II, IJ, su, IK, IL, IM, bk, IN, b4, sv, sw, IO, sx, k8, IP int32
	var sy, IQ, IR, bl, IS, sz, sA, IT, IU, sB, IV, IW, IX, b5, IY, cR int32
	var sC, sD, IZ, I0, k9, la, sE, sF, sG, sH, sI, sJ, cS, hi, I1, b6 int32
	var sK, hj, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, cT, sX int32
	var sY, sZ, s0, s1, s2, b7, I2, I3, s3, hk, s4, s5, s6, s7, s8, s9 int32
	var ta, tb, tc, td, te, tf, tg, th, I4, ti, ar, I5, tj, lb, I6, tk int32
	var I7, I8, aW, I9, tl, as, tm, tn, Ja, Jb, lc, hl, to, ld, tp, tq int32
	var tr, Jc, at, ts, tt, Jd, Je, Jf, bm, le, Jg, tu, Jh, Ji, Jj, Jk int32
	var Jl, Jm, Jn, Jo, Jp, Jq, Jr, hm, Js, cU, Jt, tv, j, lf, lg, lh int32
	var li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, Ju, bE, bF, bG int32
	var bH, ba, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, Jv, tw, lu, Jw int32
	var tx, Jx, Jy, ty, tz, tA, tB, Jz, JA, JB, JC, t, b8, JD, JE, JF int32
	var eS, eT, tC, tD, tE, tF, tG, tH, tI, tJ, aE, tK, tL, JG, JH, eU int32
	var eV, tM, tN, lv, lw, tO, tP, hn, b9, eW, ho, eX, tQ, tR, tS, tT int32
	var JI, hp, eY, tU, JJ, au, tV, JK, av, JL, tW, tX, tY, tZ, t0, t1 int32
	var t2, t3, t4, t5, t6, aX, aY, aZ, a0, lx, t7, t8, t9, ua, ub, uc int32
	var ud, eZ, ue, uf, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq, ur int32
	var us, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, ly, uF, uG int32
	var uH, uI, uJ, cV, uK, uL, lz, lA, uM, uN, uO, lB, e0, e1, cW, uP int32
	var uQ, cX, e2, e3, cY, uR, uS, bS, hq, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, hA, hB, hC, uT, uU, cZ, c0, c1, a1, lC, lD, lE, lF, lG int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW int32
	var lX, lY, uV, uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5, u6, u7, u8 int32
	var u9, va, vb, vc, vd, ve, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo int32
	var vp, vq, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB, vC, vD, vE int32
	var vF, vG, vH, vI, vJ, vK, vL, vM, vN, vO, vP, vQ, vR, vS, lZ, vT int32
	var vU, vV, vW, vX, bn, hD, hE, vY, vZ, v0, e4, e5, a2, l8, l9, ma int32
	var mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, v1, v2 int32
	var v3, v4, v5, v6, v7, v8, v9, wa, wb, wc, wd, we, wf, wg, wh, wi int32
	var wj, wk, wl, wm, wn, wo, wp, wq, wr, hF, hG, hH, ws, wt, wu, wv int32
	var ww, wx, aw, wy, wz, wA, wB, wC, wD, wE, wF, wG, wH, wI, wJ, wK int32
	var wL, wM, wN, wO, wP, wQ, wR, wS, wT, wU, wV, wW, ad, hI, hJ, wX int32
	var wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7, w8, w9, xa, xb, xc, xd int32
	var xe, xf, xg, xh, xi, xj, xk, xl, xm, xn, xo, xp, xq, xr, xs, xt int32
	var xu, xv, xw, xx, xy, xz, aF, xA, xB, V, xC, xD, xE, xF, xG, xH int32
	var xI, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, ax int32
	var ay, az, c2, ca, cb, cc, cd, ce, cf, cg, ch, ci, xX, xY, xZ, x0 int32
	var x1, x2, x3, x4, x5, x6, mp, e6, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, fh, fi, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB int32
	var mC, mD, x7, mE, mF, v, W, x8, x9, ya, yb, yc, yd, ye, yf, yg int32
	var yh, yi, yj, yk, yl, ym, yn, yo, yp, yq, yr, ys, yt, hK, hL, hM int32
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, w, c3 int32
	var bT, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, yu, yv, h1, h2, h3, h4, h5, h6 int32
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in int32
	var io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, yw, yx, mG, mH int32
	var x, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF int32
	var fG, yy, yz, yA, yB, yC, yD, yE, yF, yG, yH, yI, yJ, yK, yL, yM int32
	var yN, yO, yP, yQ, yR, yS, yT, yU, yV, yW, yX, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, yY, yZ, n, fH, fI, fJ, fK, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var y0, y1, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj int32
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, iQ, iR, iS, iT, iU, iV int32
	var iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb int32
	var jc, jd, y2, y3, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int32
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, je, jf, jg, jh, ji int32
	var jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy int32
	var jz, jA, y4, y5, cI, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL int32
	var jM, jN, jO, jP, jQ, jR, jS, jT, jU, cJ, y6, y7, y8, y9, X, Y int32
	var Z, za, zb, zc, zd, ae, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, ze, dP, dQ, dR, mI, dS int32
	var mJ, gS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, zf int32
	var zg, zh, zi, zj, zk, zl, zm, zn, zo, zp, zq, zr, zs, zt, zu, zv int32
	var zw, zx, zy, zz, zA, zB, zC, zD, zE, zF, zG, zH, zI, zJ, zK, zL int32
	var zM, zN, zO int32
	_, _, _, _, _ = zR, Br, Bw, Bz, BF
	zP = m.G0
	c = zP - 96
	m.G0 = c
	mK = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[0])))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[1])))
	if mL < 1 {
		goto az
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(gT)+16))
	if zQ != 76 {
		goto az
	}
	mM = m.G1
	mN = mL + -1
	*(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[1]))) = mN
	gU = *(*int32)(unsafe.Add(a, uint32(mM+889956+mN<<2)+3460))
	base.MemoryFill(m, gU, int32(0), int32(76))
	zR = m.Env.PyObject_Init(m, gU, gT)
	a = m.M
	m.Env.PyObject_GC_Track(m, gU)
	a = m.M
	b = gU
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	mT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mT {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mT + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	mU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < mU {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = mU + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	mV = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < mV {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = mV + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l6
	mW = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < mW {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = mW + 1
b7:
	mX = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[2])))
	jW = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[3])))
	zU = *(*int32)(unsafe.Add(a, uint32(jW)+12))
	d6 = m.Env.X_PyDict_GetItem_KnownHash(m, zT, jW, zU)
	a = m.M
	if d6 == 0 {
		goto b8
	}
	mY = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < mY {
		bb = d6
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = mY + 1
	bb = d6
aA:
	zY = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[4])))
	zZ = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(zZ)+72))
	if m2 == 0 {
		goto b9
	}
	z0 = m.T0[m2].(func(*base.Module, int32, int32) int32)(m, bb, m1)
	a = m.M
	a3 = z0
ca:
	if a3 != 0 {
		goto cb
	}
	gV = 0
	wm = gV
	wn = bb
	wo = 1860
	wp = gV
	wq = gV
	wr = gV
cc:
	wX = wm
	wY = wn
	wZ = 0
	w0 = wo
	w1 = wp
	w2 = wq
	w3 = wr
cd:
	w4 = wX
	w5 = wY
	w6 = wZ
	w7 = w0
	w8 = w1
	w9 = w2
	xa = w3
	xb = 0
ce:
	xc = 0
	xd = w4
	xe = w5
	xf = w6
	xg = w7
	xh = w8
	xi = w9
	xj = xa
	xk = xc
	xl = xb
	xm = xc
cf:
	xn = 0
	xo = xd
	xp = xe
	xq = xf
	xr = xg
	xs = xh
	xt = xi
	xu = xj
	xv = xk
	xw = xl
	xx = xm
	xy = xn
	xz = xn
cg:
	aF = 0
	fj = aF
	fk = aF
	fl = aF
	fm = xo
	fn = xp
	fo = xq
	fp = aF
	fq = xr
	fr = xs
	fs = xt
	ft = xu
	fu = xv
	fv = xw
	fw = xx
	fx = xy
	fy = xz
	fz = aF
	fA = aF
	fB = aF
	fC = aF
	fD = aF
	fE = aF
	fF = aF
	fG = aF
aB:
	yy = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < yy {
		cj = fj
		ck = fk
		cl = fl
		cm = fm
		cn = fo
		co = c
		cp = b
		cq = fp
		cr = fq
		cs = fr
		ct = fs
		cu = ft
		cv = fu
		cw = fv
		cx = fw
		cy = fx
		cz = fy
		cA = fz
		cB = fA
		cC = fB
		cD = fC
		cE = fD
		cF = fE
		cG = fF
		cH = fG
		goto i
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = yz
	if yz != 0 {
		cj = fj
		ck = fk
		cl = fl
		cm = fm
		cn = fo
		co = c
		cp = b
		cq = fp
		cr = fq
		cs = fr
		ct = fs
		cu = ft
		cv = fu
		cw = fv
		cx = fw
		cy = fx
		cz = fy
		cA = fz
		cB = fA
		cC = fB
		cD = fC
		cE = fD
		cF = fE
		cG = fF
		cH = fG
		goto i
	}
	yA = fs
	yB = fk
	yC = fn
	yD = fr
	yE = fq
	yF = ft
	yG = fo
	yH = fv
	yI = fu
	yJ = fw
	yK = fx
	yL = fm
	yM = fy
	yN = fz
	yO = fC
	yP = fD
	yQ = fE
	yR = fF
	yS = fl
	yT = fp
	yU = fj
	yV = fG
	yW = fA
	yX = fB
ch:
	m.Env.X_Py_Dealloc(m, yC)
	a = m.M
	cj = yU
	ck = yB
	cl = yS
	cm = yL
	cn = yG
	co = c
	cp = b
	cq = yT
	cr = yE
	cs = yD
	ct = yA
	cu = yF
	cv = yI
	cw = yH
	cx = yJ
	cy = yK
	cz = yM
	cA = yN
	cB = yW
	cC = yX
	cD = yO
	cE = yP
	cF = yQ
	cG = yR
	cH = yV
i:
	if ck == 0 {
		f6 = cj
		f7 = cl
		f8 = cm
		f9 = cn
		ga = co
		gb = cp
		gc = cq
		gd = cr
		ge = cs
		gf = ct
		gg = cu
		gh = cv
		gi = cw
		gj = cx
		gk = cy
		gl = cz
		gm = cA
		gn = cB
		gp = cC
		gq = cD
		gr = cE
		gs = cF
		gt = cG
		gu = cH
		goto s
	}
	fH = cj
	fI = ck
	fJ = cl
	fK = cm
	fL = cn
	fM = co
	fN = cp
	fO = cq
	fP = cr
	fQ = cs
	fR = ct
	fS = cu
	fT = cv
	fU = cw
	fV = cx
	fW = cy
	fX = cz
	fY = cA
	fZ = cB
	f0 = cC
	f1 = cD
	f2 = cE
	f3 = cF
	f4 = cG
	f5 = cH
aC:
	y0 = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < y0 {
		f6 = fH
		f7 = fJ
		f8 = fK
		f9 = fL
		ga = fM
		gb = fN
		gc = fO
		gd = fP
		ge = fQ
		gf = fR
		gg = fS
		gh = fT
		gi = fU
		gj = fV
		gk = fW
		gl = fX
		gm = fY
		gn = fZ
		gp = f0
		gq = f1
		gr = f2
		gs = f3
		gt = f4
		gu = f5
		goto s
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = y1
	if y1 != 0 {
		f6 = fH
		f7 = fJ
		f8 = fK
		f9 = fL
		ga = fM
		gb = fN
		gc = fO
		gd = fP
		ge = fQ
		gf = fR
		gg = fS
		gh = fT
		gi = fU
		gj = fV
		gk = fW
		gl = fX
		gm = fY
		gn = fZ
		gp = f0
		gq = f1
		gr = f2
		gs = f3
		gt = f4
		gu = f5
		goto s
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
	f6 = fH
	f7 = fJ
	f8 = fK
	f9 = fL
	ga = fM
	gb = fN
	gc = fO
	gd = fP
	ge = fQ
	gf = fR
	gg = fS
	gh = fT
	gi = fU
	gj = fV
	gk = fW
	gl = fX
	gm = fY
	gn = fZ
	gp = f0
	gq = f1
	gr = f2
	gs = f3
	gt = f4
	gu = f5
s:
	if gp == 0 {
		gv = f6
		gw = f7
		gx = f8
		gy = f9
		gz = ga
		gA = gb
		gB = gc
		gC = gd
		gD = ge
		gE = gf
		gF = gg
		gG = gh
		gH = gi
		gI = gj
		gJ = gk
		gK = gl
		gL = gm
		gM = gn
		gN = gq
		gO = gr
		gP = gs
		gQ = gt
		gR = gu
		goto t
	}
	iQ = f6
	iR = f7
	iS = f8
	iT = f9
	iU = ga
	iV = gb
	iW = gc
	iX = gd
	iY = ge
	iZ = gf
	i0 = gg
	i1 = gh
	i2 = gi
	i3 = gj
	i4 = gk
	i5 = gl
	i6 = gm
	i7 = gn
	i8 = gp
	i9 = gq
	ja = gr
	jb = gs
	jc = gt
	jd = gu
ci:
	y2 = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < y2 {
		gv = iQ
		gw = iR
		gx = iS
		gy = iT
		gz = iU
		gA = iV
		gB = iW
		gC = iX
		gD = iY
		gE = iZ
		gF = i0
		gG = i1
		gH = i2
		gI = i3
		gJ = i4
		gK = i5
		gL = i6
		gM = i7
		gN = i9
		gO = ja
		gP = jb
		gQ = jc
		gR = jd
		goto t
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = y3
	if y3 != 0 {
		gv = iQ
		gw = iR
		gx = iS
		gy = iT
		gz = iU
		gA = iV
		gB = iW
		gC = iX
		gD = iY
		gE = iZ
		gF = i0
		gG = i1
		gH = i2
		gI = i3
		gJ = i4
		gK = i5
		gL = i6
		gM = i7
		gN = i9
		gO = ja
		gP = jb
		gQ = jc
		gR = jd
		goto t
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
	gv = iQ
	gw = iR
	gx = iS
	gy = iT
	gz = iU
	gA = iV
	gB = iW
	gC = iX
	gD = iY
	gE = iZ
	gF = i0
	gG = i1
	gH = i2
	gI = i3
	gJ = i4
	gK = i5
	gL = i6
	gM = i7
	gN = i9
	gO = ja
	gP = jb
	gQ = jc
	gR = jd
t:
	if gM == 0 {
		cI = gv
		jB = gw
		jC = gx
		jD = gy
		jE = gz
		jF = gA
		jG = gB
		jH = gC
		jI = gD
		jJ = gE
		jK = gF
		jL = gG
		jM = gH
		jN = gI
		jO = gJ
		jP = gK
		jQ = gL
		jR = gN
		jS = gO
		jT = gP
		jU = gQ
		cJ = gR
		goto u
	}
	je = gv
	jf = gw
	jg = gx
	jh = gy
	ji = gz
	jj = gA
	jk = gB
	jl = gC
	jm = gD
	jn = gE
	jo = gF
	jp = gG
	jq = gH
	jr = gI
	js = gJ
	jt = gK
	ju = gL
	jv = gM
	jw = gN
	jx = gO
	jy = gP
	jz = gQ
	jA = gR
cj:
	y4 = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < y4 {
		cI = je
		jB = jf
		jC = jg
		jD = jh
		jE = ji
		jF = jj
		jG = jk
		jH = jl
		jI = jm
		jJ = jn
		jK = jo
		jL = jp
		jM = jq
		jN = jr
		jO = js
		jP = jt
		jQ = ju
		jR = jw
		jS = jx
		jT = jy
		jU = jz
		cJ = jA
		goto u
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = y5
	if y5 != 0 {
		cI = je
		jB = jf
		jC = jg
		jD = jh
		jE = ji
		jF = jj
		jG = jk
		jH = jl
		jI = jm
		jJ = jn
		jK = jo
		jL = jp
		jM = jq
		jN = jr
		jO = js
		jP = jt
		jQ = ju
		jR = jw
		jS = jx
		jT = jy
		jU = jz
		cJ = jA
		goto u
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
	cI = je
	jB = jf
	jC = jg
	jD = jh
	jE = ji
	jF = jj
	jG = jk
	jH = jl
	jI = jm
	jJ = jn
	jK = jo
	jL = jp
	jM = jq
	jN = jr
	jO = js
	jP = jt
	jQ = ju
	jR = jw
	jS = jx
	jT = jy
	jU = jz
	cJ = jA
u:
	if cJ == 0 {
		goto v
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < y6 {
		goto v
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = y7
	if y7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
v:
	if cI == 0 {
		goto w
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < y8 {
		goto w
	}
	y9 = y8 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = y9
	if y9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
w:
	y = jJ
	z = jB
	A = jC
	B = jD
	C = jE
	D = jF
	E = jI
	F = jG
	G = jH
	H = jK
	I = jL
	J = jM
	K = jN
	L = jO
	N = jP
	O = jQ
	P = jR
	Q = jS
	R = jT
	S = jU
a:
	ze = m.G1
	Fn3161(m, ze+74542, G, ze+811)
	a = m.M
	dP = y
	dQ = z
	dR = A
	mI = 0
	dS = B
	mJ = C
	gS = D
	dT = E
	dU = F
	dV = H
	dW = I
	dX = J
	dY = K
	dZ = L
	d0 = N
	d1 = O
	d2 = P
	d3 = Q
	d4 = R
	d5 = S
aD:
	if dT == 0 {
		goto x
	}
	zf = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < zf {
		goto x
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = zg
	if zg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
x:
	if dP == 0 {
		goto y
	}
	zh = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < zh {
		goto y
	}
	zi = zh + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = zi
	if zi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
y:
	if dV == 0 {
		goto z
	}
	zj = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < zj {
		goto z
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = zk
	if zk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
z:
	if dR == 0 {
		goto A
	}
	zl = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < zl {
		goto A
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = zm
	if zm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
A:
	if dS == 0 {
		goto B
	}
	zn = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < zn {
		goto B
	}
	zo = zn + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = zo
	if zo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
B:
	if dX == 0 {
		goto C
	}
	zp = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < zp {
		goto C
	}
	zq = zp + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = zq
	if zq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
C:
	if dW == 0 {
		goto D
	}
	zr = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < zr {
		goto D
	}
	zs = zr + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = zs
	if zs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
D:
	if dY == 0 {
		goto E
	}
	zt = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < zt {
		goto E
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = zu
	if zu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
E:
	if dZ == 0 {
		goto F
	}
	zv = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < zv {
		goto F
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = zw
	if zw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
F:
	if d0 == 0 {
		goto G
	}
	zx = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < zx {
		goto G
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = zy
	if zy != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
G:
	if d1 == 0 {
		goto H
	}
	zz = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < zz {
		goto H
	}
	zA = zz + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = zA
	if zA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
H:
	if d2 == 0 {
		goto I
	}
	zB = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < zB {
		goto I
	}
	zC = zB + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = zC
	if zC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
I:
	if d3 == 0 {
		goto J
	}
	zD = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < zD {
		goto J
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = zE
	if zE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
J:
	if d4 == 0 {
		goto K
	}
	zF = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < zF {
		goto K
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = zG
	if zG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
K:
	if d5 == 0 {
		goto L
	}
	zH = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < zH {
		goto L
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = zI
	if zI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
L:
	if dQ == 0 {
		goto M
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < zJ {
		goto M
	}
	zK = zJ + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = zK
	if zK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
M:
	if dU == 0 {
		goto N
	}
	zL = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < zL {
		goto N
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = zM
	if zM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
N:
	zN = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < zN {
		goto aE
	}
	zO = zN + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = zO
	if zO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
aE:
	m.G0 = mJ + 96
	return mI
aF:
	ae = 0
	y = ae
	z = za
	A = ae
	B = ae
	C = c
	D = zb
	E = ae
	F = zc
	G = zd
	H = ae
	I = ae
	J = ae
	K = ae
	L = ae
	N = ae
	O = ae
	P = ae
	Q = ae
	R = ae
	S = ae
	goto a
b:
	za = 0
	zb = X
	zc = Y
	zd = Z
	goto aF
az:
	jV = 0
	zS = *(*int32)(unsafe.Add(a, uint32(gT)+152))
	mO = m.T0[zS].(func(*base.Module, int32, int32) int32)(m, gT, jV)
	a = m.M
	if mO != 0 {
		b = mO
		goto b3
	}
	mP = 1850
	mQ = m.G5
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < mR {
		X = mQ
		Y = jV
		Z = mP
		goto b
	}
	mS = m.G5
	*(*int32)(unsafe.Add(a, uint32(mS))) = mR + 1
	X = mS
	Y = jV
	Z = mP
	goto b
O:
	X = b
	Y = 0
	Z = 1860
	goto b
b8:
	mZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if mZ == 0 {
		goto ck
	}
	zV = m.G17
	zW = *(*int32)(unsafe.Add(a, uint32(zV)))
	zX = m.Env.PyErr_GivenExceptionMatches(m, mZ, zW)
	a = m.M
	if zX == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	m0 = Fn3164(m, jW)
	a = m.M
	if m0 == 0 {
		goto O
	}
	bb = m0
	goto aA
b9:
	z1 = m.Env.PyObject_GetAttr(m, bb, m1)
	a = m.M
	a3 = z1
	goto ca
aG:
	n = 0
	fH = n
	fI = yY
	fJ = n
	fK = n
	fL = n
	fM = c
	fN = b
	fO = n
	fP = yZ
	fQ = n
	fR = n
	fS = n
	fT = n
	fU = n
	fV = n
	fW = n
	fX = n
	fY = n
	fZ = n
	f0 = n
	f1 = n
	f2 = n
	f3 = n
	f4 = n
	f5 = n
	goto aC
aH:
	yY = a3
	yZ = 1860
	goto aG
j:
	if dv == 0 {
		cj = dr
		ck = ds
		cl = dt
		cm = du
		cn = dw
		co = c
		cp = b
		cq = dx
		cr = dy
		cs = dz
		ct = dA
		cu = dB
		cv = dC
		cw = dD
		cx = dE
		cy = dF
		cz = dG
		cA = dH
		cB = dI
		cC = dJ
		cD = dK
		cE = dL
		cF = dM
		cG = dN
		cH = dO
		goto i
	}
	fj = dr
	fk = ds
	fl = dt
	fm = du
	fn = dv
	fo = dw
	fp = dx
	fq = dy
	fr = dz
	fs = dA
	ft = dB
	fu = dC
	fv = dD
	fw = dE
	fx = dF
	fy = dG
	fz = dH
	fA = dI
	fB = dJ
	fC = dK
	fD = dL
	fE = dM
	fF = dN
	fG = dO
	goto aB
P:
	x = 0
	dr = x
	ds = p
	dt = x
	du = x
	dv = aA
	dw = x
	dx = x
	dy = mG
	dz = bo
	dA = bp
	dB = x
	dC = x
	dD = x
	dE = x
	dF = x
	dG = x
	dH = x
	dI = x
	dJ = mH
	dK = x
	dL = x
	dM = x
	dN = x
	dO = x
	goto j
aI:
	yw = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < yw {
		dr = ir
		ds = is
		dt = it
		du = iu
		dv = iv
		dw = iw
		dx = ix
		dy = iy
		dz = iz
		dA = iA
		dB = iB
		dC = iC
		dD = iD
		dE = iE
		dF = iF
		dG = iG
		dH = iH
		dI = iI
		dJ = iK
		dK = iL
		dL = iM
		dM = iN
		dN = iO
		dO = iP
		goto j
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = yx
	if yx != 0 {
		dr = ir
		ds = is
		dt = it
		du = iu
		dv = iv
		dw = iw
		dx = ix
		dy = iy
		dz = iz
		dA = iA
		dB = iB
		dC = iC
		dD = iD
		dE = iE
		dF = iF
		dG = iG
		dH = iH
		dI = iI
		dJ = iK
		dK = iL
		dL = iM
		dM = iN
		dN = iO
		dO = iP
		goto j
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
	dr = ir
	ds = is
	dt = it
	du = iu
	dv = iv
	dw = iw
	dx = ix
	dy = iy
	dz = iz
	dA = iA
	dB = iB
	dC = iC
	dD = iD
	dE = iE
	dF = iF
	dG = iG
	dH = iH
	dI = iI
	dJ = iK
	dK = iL
	dL = iM
	dM = iN
	dN = iO
	dO = iP
	goto j
Q:
	if ik == 0 {
		dr = h1
		ds = h2
		dt = h3
		du = h4
		dv = h5
		dw = h6
		dx = h7
		dy = h8
		dz = h9
		dA = ia
		dB = ib
		dC = ic
		dD = id
		dE = ie
		dF = ig
		dG = ih
		dH = ii
		dI = ij
		dJ = il
		dK = im
		dL = in
		dM = io
		dN = ip
		dO = iq
		goto j
	}
	ir = h1
	is = h2
	it = h3
	iu = h4
	iv = h5
	iw = h6
	ix = h7
	iy = h8
	iz = h9
	iA = ia
	iB = ib
	iC = ic
	iD = id
	iE = ie
	iF = ig
	iG = ih
	iH = ii
	iI = ij
	iJ = ik
	iK = il
	iL = im
	iM = in
	iN = io
	iO = ip
	iP = iq
	goto aI
f:
	yu = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < yu {
		goto aJ
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = yv
	if yv != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aJ:
	h1 = 0
	h2 = c4
	h3 = dl
	h4 = c5
	h5 = c6
	h6 = c7
	h7 = dm
	h8 = c9
	h9 = da
	ia = db
	ib = dc
	ic = dd
	id = de
	ie = df
	ig = dg
	ih = dh
	ii = di
	ij = do
	ik = dp
	il = dq
	im = c3
	in = c8
	io = dj
	ip = dk
	iq = dn
	goto Q
R:
	w = 0
	if hK == w {
		h1 = w
		h2 = hL
		h3 = w
		h4 = hM
		h5 = hN
		h6 = hO
		h7 = w
		h8 = hP
		h9 = hQ
		ia = hR
		ib = hS
		ic = hT
		id = hU
		ie = hV
		ig = hW
		ih = hX
		ii = w
		ij = hY
		ik = hZ
		il = h0
		im = w
		in = w
		io = w
		ip = w
		iq = w
		goto Q
	}
	c3 = w
	bT = hK
	c4 = hL
	c5 = hM
	c6 = hN
	c7 = hO
	c8 = w
	c9 = hP
	da = hQ
	db = hR
	dc = hS
	dd = hT
	de = hU
	df = hV
	dg = hW
	dh = hX
	di = w
	dj = w
	dk = w
	dl = w
	dm = w
	dn = w
	do = hY
	dp = hZ
	dq = h0
	goto f
aK:
	yt = 0
	c3 = x8
	bT = x9
	c4 = ya
	c5 = yb
	c6 = yt
	c7 = yc
	c8 = yd
	c9 = ye
	da = d
	db = e
	dc = yf
	dd = yg
	de = yh
	df = yi
	dg = yj
	dh = yk
	di = yl
	dj = ym
	dk = yn
	dl = yo
	dm = yp
	dn = yq
	do = yr
	dp = ys
	dq = yt
	goto f
aL:
	W = 0
	x8 = W
	x9 = aJ
	ya = p
	yb = W
	yc = W
	yd = W
	ye = o1
	yf = kr
	yg = W
	yh = W
	yi = W
	yj = W
	yk = W
	yl = W
	ym = W
	yn = W
	yo = W
	yp = W
	yq = W
	yr = W
	ys = W
	goto aK
S:
	v = 0
	cj = v
	ck = p
	cl = v
	cm = v
	cn = v
	co = c
	cp = b
	cq = v
	cr = mE
	cs = d
	ct = e
	cu = mF
	cv = v
	cw = v
	cx = v
	cy = v
	cz = v
	cA = v
	cB = v
	cC = v
	cD = v
	cE = v
	cF = v
	cG = v
	cH = v
	goto i
T:
	x7 = 0
	y = e
	z = mq
	A = x7
	B = x7
	C = c
	D = b
	E = d
	F = mr
	G = ms
	H = mt
	I = mu
	J = mv
	K = mw
	L = mx
	N = my
	O = mz
	P = mA
	Q = mB
	R = mC
	S = mD
	goto a
k:
	mq = e6
	mr = e7
	ms = e8
	mt = e9
	mu = fa
	mv = 0
	mw = fb
	mx = fc
	my = fd
	mz = fe
	mA = ff
	mB = fg
	mC = fh
	mD = fi
	goto T
aM:
	mp = 0
	e6 = xX
	e7 = xY
	e8 = xZ
	e9 = x0
	fa = mp
	fb = mp
	fc = mp
	fd = x1
	fe = x2
	ff = x3
	fg = x4
	fh = x5
	fi = x6
	goto k
e:
	xX = ca
	xY = cb
	xZ = cc
	x0 = cd
	x1 = 0
	x2 = ce
	x3 = cf
	x4 = cg
	x5 = ch
	x6 = ci
	goto aM
c:
	c2 = 0
	ca = c2
	cb = ax
	cc = ay
	cd = az
	ce = c2
	cf = c2
	cg = c2
	ch = c2
	ci = c2
	goto e
aN:
	fH = xC
	fI = xD
	fJ = xE
	fK = xF
	fL = xG
	fM = c
	fN = b
	fO = xH
	fP = xI
	fQ = d
	fR = e
	fS = xJ
	fT = xK
	fU = xL
	fV = xM
	fW = xN
	fX = xO
	fY = xP
	fZ = xQ
	f0 = xR
	f1 = xS
	f2 = xT
	f3 = xU
	f4 = xV
	f5 = xW
	goto aC
aO:
	V = 0
	xC = V
	xD = br
	xE = V
	xF = V
	xG = V
	xH = V
	xI = 1889
	xJ = xA
	xK = V
	xL = V
	xM = V
	xN = V
	xO = V
	xP = V
	xQ = V
	xR = xB
	xS = V
	xT = V
	xU = V
	xV = V
	xW = V
	goto aN
o:
	wX = aa
	wY = aB
	wZ = hI
	w0 = pt
	w1 = d
	w2 = e
	w3 = hJ
	goto cd
aP:
	ad = 0
	xC = ad
	xD = bs
	xE = ad
	xF = aa
	xG = aC
	xH = ad
	xI = 1898
	xJ = wV
	xK = ad
	xL = ad
	xM = ad
	xN = ad
	xO = ad
	xP = ad
	xQ = ad
	xR = wW
	xS = ad
	xT = ad
	xU = ad
	xV = ad
	xW = ad
	goto aN
aQ:
	ir = wy
	is = wz
	it = wA
	iu = wB
	iv = wC
	iw = wD
	ix = wE
	iy = wF
	iz = d
	iA = e
	iB = wG
	iC = wH
	iD = wI
	iE = wJ
	iF = wK
	iG = wL
	iH = wM
	iI = wN
	iJ = wO
	iK = wP
	iL = wQ
	iM = wR
	iN = wS
	iO = wT
	iP = wU
	goto aI
aR:
	aw = 0
	wy = aw
	wz = wt
	wA = aw
	wB = aa
	wC = wu
	wD = aC
	wE = aw
	wF = wv
	wG = ww
	wH = aw
	wI = a4
	wJ = aw
	wK = aw
	wL = aw
	wM = aw
	wN = a5
	wO = a6
	wP = wx
	wQ = aw
	wR = aw
	wS = aw
	wT = aw
	wU = aw
	goto aQ
p:
	ws = 0
	wt = ws
	wu = hF
	wv = hG
	ww = hH
	wx = ws
	goto aR
cb:
	m3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < m3 {
		goto aS
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = m4
	if m4 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aS:
	m5 = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[2])))
	jX = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[5])))
	z3 = *(*int32)(unsafe.Add(a, uint32(jX)+12))
	d7 = m.Env.X_PyDict_GetItem_KnownHash(m, z2, jX, z3)
	a = m.M
	if d7 == 0 {
		goto cl
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < m6 {
		cK = d7
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = m6 + 1
	cK = d7
aT:
	z7 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	z8 = m.G28
	if z7 == z8 {
		goto cm
	}
	nd = -2147483647
	ne = c + 68
	d8 = a3
	cL = 0
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cK
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cL
	nf = 0
	bU = Fn3151(m, d8, ne, nd, nf)
	a = m.M
	if cL == nf {
		goto U
	}
	ng = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ng {
		goto U
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = nh
	if nh != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
U:
	ni = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ni {
		goto aU
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = nj
	if nj != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aU:
	nk = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < nk {
		goto aV
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = nl
	if nl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
aV:
	if bU == 0 {
		goto O
	}
	z9 = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[6])))
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Aa = *(*int32)(unsafe.Add(a, uint32(j0)+4))
	nn = *(*int32)(unsafe.Add(a, uint32(Aa)+76))
	if nn == 0 {
		goto co
	}
	Ab = m.T0[nn].(func(*base.Module, int32, int32, int32) int32)(m, j0, nm, bU)
	a = m.M
	no = Ab
cp:
	if 0 <= no {
		goto cq
	}
	gX = bU
	gY = 1860
	gZ = 0
V:
	o = 0
	lC = o
	lD = gX
	lE = o
	lF = o
	lG = o
	lH = gY
	lI = gZ
	lJ = o
	lK = o
	lL = o
	lM = o
	lN = o
	lO = o
	lP = o
	lQ = o
	lR = o
	lS = o
	lT = o
	lU = o
	lV = o
	lW = o
	lX = o
	lY = o
aW:
	uV = 0
	c3 = lC
	bT = lD
	c4 = uV
	c5 = lE
	c6 = uV
	c7 = lF
	c8 = lG
	c9 = lH
	da = lI
	db = lJ
	dc = lK
	dd = lL
	de = lM
	df = lN
	dg = lO
	dh = lP
	di = lQ
	dj = lR
	dk = lS
	dl = lT
	dm = lU
	dn = lV
	do = lW
	dp = lX
	dq = lY
	goto f
cl:
	m7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m7 == 0 {
		goto cr
	}
	z4 = m.G17
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)))
	z6 = m.Env.PyErr_GivenExceptionMatches(m, m7, z5)
	a = m.M
	if z6 == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	m8 = Fn3164(m, jX)
	a = m.M
	if m8 == 0 {
		goto aH
	}
	cK = m8
	goto aT
cm:
	jY = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	jZ = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	m9 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < m9 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(jZ))) = m9 + 1
cs:
	na = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < na {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(jY))) = na + 1
ct:
	nb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < nb {
		goto aX
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = nc
	if nc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aX:
	nd = 2
	ne = c + 64
	d8 = jY
	cL = jZ
	goto cn
co:
	Ac = m.Env.PyObject_SetAttr(m, j0, nm, bU)
	a = m.M
	no = Ac
	goto cp
aY:
	wm = wk
	wn = bt
	wo = 1924
	wp = d
	wq = e
	wr = wl
	goto cc
aZ:
	je = v1
	jf = v2
	jg = v3
	jh = v4
	ji = c
	jj = b
	jk = v5
	jl = v6
	jm = d
	jn = e
	jo = v7
	jp = v8
	jq = v9
	jr = wa
	js = wb
	jt = wc
	ju = wd
	jv = we
	jw = wf
	jx = wg
	jy = wh
	jz = wi
	jA = wj
	goto cj
W:
	mo = 0
	v1 = l8
	v2 = l9
	v3 = mo
	v4 = mo
	v5 = ma
	v6 = mb
	v7 = mc
	v8 = md
	v9 = mo
	wa = me
	wb = mf
	wc = mg
	wd = mh
	we = mi
	wf = mj
	wg = mk
	wh = ml
	wi = mm
	wj = mn
	goto aZ
l:
	a2 = 0
	l8 = a2
	l9 = a2
	ma = a2
	mb = 1931
	mc = e4
	md = q
	me = a2
	mf = a2
	mg = a2
	mh = a2
	mi = aM
	mj = a2
	mk = a2
	ml = a2
	mm = a2
	mn = e5
	goto W
a0:
	xd = vY
	xe = aN
	xf = vZ
	xg = 1938
	xh = d
	xi = e
	xj = v0
	xk = q
	xl = 0
	xm = T
	goto cf
q:
	vY = 0
	vZ = hD
	v0 = hE
	goto a0
a1:
	bn = 0
	l8 = bn
	l9 = bn
	ma = bn
	mb = 1948
	mc = vW
	md = q
	me = T
	mf = ab
	mg = bn
	mh = bn
	mi = bu
	mj = bn
	mk = bn
	ml = bn
	mm = bn
	mn = vX
	goto W
a2:
	vV = 0
	xo = vV
	xp = bw
	xq = vT
	xr = 1963
	xs = d
	xt = e
	xu = vU
	xv = q
	xw = vV
	xx = T
	xy = ab
	xz = aj
	goto cg
a3:
	lZ = 0
	iQ = lZ
	iR = vC
	iS = vD
	iT = vE
	iU = c
	iV = b
	iW = vF
	iX = vG
	iY = d
	iZ = e
	i0 = vH
	i1 = vI
	i2 = vJ
	i3 = vK
	i4 = vL
	i5 = vM
	i6 = vN
	i7 = lZ
	i8 = vO
	i9 = vP
	ja = vQ
	jb = vR
	jc = vS
	jd = lZ
	goto ci
a4:
	vB = 0
	vC = vB
	vD = vm
	vE = vn
	vF = vB
	vG = vo
	vH = vp
	vI = vq
	vJ = vr
	vK = vs
	vL = vt
	vM = vu
	vN = vv
	vO = vw
	vP = vx
	vQ = vy
	vR = vz
	vS = vA
	goto a3
a5:
	vl = 0
	vm = u8
	vn = u9
	vo = va
	vp = vb
	vq = vc
	vr = vd
	vs = ve
	vt = vf
	vu = vg
	vv = vh
	vw = vi
	vx = vj
	vy = vk
	vz = vl
	vA = vl
	goto a4
a6:
	u7 = 0
	u8 = uW
	u9 = uX
	va = uY
	vb = uZ
	vc = u0
	vd = u1
	ve = u2
	vf = u3
	vg = u4
	vh = u5
	vi = u6
	vj = u7
	vk = u7
	goto a5
cu:
	Bi = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[7])))
	oC = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < oC {
		oD = km
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(km))) = oC + 1
	Bj = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[7])))
	oD = Bk
cv:
	*(*int32)(unsafe.Add(a, uint32(d9)+16)) = oD
	kn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	oE = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < oE {
		oF = kn
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(kn))) = oE + 1
	Bl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	oF = Bl
cw:
	*(*int32)(unsafe.Add(a, uint32(d9)+20)) = oF
	p = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if p != 0 {
		goto cx
	}
	k = 0
	c3 = k
	bT = cM
	c4 = d9
	c5 = k
	c6 = k
	c7 = k
	c8 = k
	c9 = oA
	da = oB
	db = k
	dc = k
	dd = k
	de = k
	df = k
	dg = k
	dh = k
	di = k
	dj = k
	dk = k
	dl = k
	dm = k
	dn = k
	do = k
	dp = k
	dq = k
	goto f
cq:
	np = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < np {
		goto a7
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = nq
	if nq != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
a7:
	Ad = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[8])))
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ae = *(*int32)(unsafe.Add(a, uint32(j1)+4))
	ns = *(*int32)(unsafe.Add(a, uint32(Ae)+76))
	if ns == 0 {
		goto cy
	}
	Af = m.T0[ns].(func(*base.Module, int32, int32, int32) int32)(m, j1, nr, l1)
	a = m.M
	nt = Af
cz:
	nu = 0
	if nu <= nt {
		goto cA
	}
	X = b
	Y = nu
	Z = 1863
	goto b
cy:
	Ag = m.Env.PyObject_SetAttr(m, j1, nr, l1)
	a = m.M
	nt = Ag
	goto cz
cA:
	Ah = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[9])))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ai = *(*int32)(unsafe.Add(a, uint32(j2)+4))
	nw = *(*int32)(unsafe.Add(a, uint32(Ai)+76))
	if nw == 0 {
		goto cB
	}
	Aj = m.T0[nw].(func(*base.Module, int32, int32, int32) int32)(m, j2, nv, l5)
	a = m.M
	nx = Aj
cC:
	ny = 0
	if ny <= nx {
		goto cD
	}
	X = b
	Y = ny
	Z = 1864
	goto b
cB:
	Ak = m.Env.PyObject_SetAttr(m, j2, nv, l5)
	a = m.M
	nx = Ak
	goto cC
cD:
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[10])))
	nB = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[11])))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Al = *(*int32)(unsafe.Add(a, uint32(j3)+4))
	nC = *(*int32)(unsafe.Add(a, uint32(Al)+76))
	if nC == 0 {
		goto cE
	}
	Am = m.T0[nC].(func(*base.Module, int32, int32, int32) int32)(m, j3, nB, nA)
	a = m.M
	nD = Am
cF:
	nE = 0
	if nE <= nD {
		goto cG
	}
	X = b
	Y = nE
	Z = 1865
	goto b
cE:
	An = m.Env.PyObject_SetAttr(m, j3, nB, nA)
	a = m.M
	nD = An
	goto cF
cG:
	Ao = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[12])))
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ap = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	nG = *(*int32)(unsafe.Add(a, uint32(Ap)+76))
	if nG == 0 {
		goto cH
	}
	Aq = m.G5
	Ar = m.T0[nG].(func(*base.Module, int32, int32, int32) int32)(m, j4, nF, Aq)
	a = m.M
	nH = Ar
cI:
	nI = 0
	if nI <= nH {
		goto cJ
	}
	X = b
	Y = nI
	Z = 1866
	goto b
cH:
	As = m.G5
	At = m.Env.PyObject_SetAttr(m, j4, nF, As)
	a = m.M
	nH = At
	goto cI
cJ:
	Au = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[13])))
	nK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Av = *(*int32)(unsafe.Add(a, uint32(j5)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(Av)+76))
	if nL == 0 {
		goto cK
	}
	Aw = m.T0[nL].(func(*base.Module, int32, int32, int32) int32)(m, j5, nJ, nK)
	a = m.M
	nM = Aw
cL:
	nN = 0
	if nN <= nM {
		goto cM
	}
	X = b
	Y = nN
	Z = 1869
	goto b
cK:
	Ax = m.Env.PyObject_SetAttr(m, j5, nJ, nK)
	a = m.M
	nM = Ax
	goto cL
cM:
	Ay = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[14])))
	nP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Az = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(Az)+76))
	if nQ == 0 {
		goto cN
	}
	AA = m.T0[nQ].(func(*base.Module, int32, int32, int32) int32)(m, j6, nO, nP)
	a = m.M
	nR = AA
cO:
	nS = 0
	if nS <= nR {
		goto cP
	}
	X = b
	Y = nS
	Z = 1870
	goto b
cN:
	AB = m.Env.PyObject_SetAttr(m, j6, nO, nP)
	a = m.M
	nR = AB
	goto cO
cP:
	AC = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[15])))
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	AD = *(*int32)(unsafe.Add(a, uint32(j7)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(AD)+76))
	if nU == 0 {
		goto cQ
	}
	AE = m.T0[nU].(func(*base.Module, int32, int32, int32) int32)(m, j7, nT, l4)
	a = m.M
	nV = AE
cR:
	j8 = 0
	if j8 <= nV {
		goto cS
	}
	X = b
	Y = j8
	Z = 1871
	goto b
cQ:
	AF = m.Env.PyObject_SetAttr(m, j7, nT, l4)
	a = m.M
	nV = AF
	goto cR
cS:
	AG = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[16])))
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	AH = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	nX = *(*int32)(unsafe.Add(a, uint32(AH)+72))
	if nX == 0 {
		goto cT
	}
	AI = m.T0[nX].(func(*base.Module, int32, int32) int32)(m, j9, nW)
	a = m.M
	aG = AI
cU:
	nY = 1874
	if aG == 0 {
		X = b
		Y = j8
		Z = nY
		goto b
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < nZ {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = nZ + 1
cV:
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ka
	AK = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aG
	bV = m.Env.PyObject_VectorcallMethod(m, AL, c+64, int32(-2147483647), ka)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < n0 {
		goto X
	}
	kb = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kb
	if kb != 0 {
		n2 = kb
		goto cW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	n1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < n1 {
		goto X
	}
	n2 = n1
cW:
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = n3
	if n3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
X:
	if bV != 0 {
		goto cX
	}
	za = ka
	zb = b
	zc = 0
	zd = nY
	goto aF
cT:
	AJ = m.Env.PyObject_GetAttr(m, j9, nW)
	a = m.M
	aG = AJ
	goto cU
cX:
	AM = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[18])))
	kc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	AN = *(*int32)(unsafe.Add(a, uint32(kc)+4))
	n5 = *(*int32)(unsafe.Add(a, uint32(AN)+76))
	if n5 == 0 {
		goto cY
	}
	AO = m.T0[n5].(func(*base.Module, int32, int32, int32) int32)(m, kc, n4, bV)
	a = m.M
	n6 = AO
cZ:
	n7 = 0
	if n7 <= n6 {
		goto c0
	}
	gX = bV
	gY = 1874
	gZ = n7
	goto V
cY:
	AP = m.Env.PyObject_SetAttr(m, kc, n4, bV)
	a = m.M
	n6 = AP
	goto cZ
c0:
	n8 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < n8 {
		goto a8
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = n9
	if n9 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
a8:
	AQ = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[18])))
	kd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	AR = *(*int32)(unsafe.Add(a, uint32(kd)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(AR)+72))
	if ob == 0 {
		goto c1
	}
	AS = m.T0[ob].(func(*base.Module, int32, int32) int32)(m, kd, oa)
	a = m.M
	aH = AS
c2:
	oc = 1875
	if aH != 0 {
		goto c3
	}
	X = b
	Y = 0
	Z = oc
	goto b
c1:
	AT = m.Env.PyObject_GetAttr(m, kd, oa)
	a = m.M
	aH = AT
	goto c2
c3:
	od = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < od {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = od + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l7
	AU = m.G1
	AV = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aH
	ke = 0
	gW = m.Env.PyObject_VectorcallMethod(m, AV, c+64, int32(-2147483646), ke)
	a = m.M
	oe = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < oe {
		goto Y
	}
	kf = oe + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kf
	if kf != 0 {
		og = kf
		goto c5
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	of = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < of {
		goto Y
	}
	og = of
c5:
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = oh
	if oh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Y:
	if gW == 0 {
		X = b
		Y = ke
		Z = oc
		goto b
	}
	oi = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < oi {
		goto a9
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = oj
	if oj != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
a9:
	AW = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[18])))
	kg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	AX = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	ol = *(*int32)(unsafe.Add(a, uint32(AX)+72))
	if ol == 0 {
		goto c6
	}
	AY = m.T0[ol].(func(*base.Module, int32, int32) int32)(m, kg, ok)
	a = m.M
	bc = AY
c7:
	if bc != 0 {
		goto c8
	}
	X = b
	Y = ke
	Z = 1877
	goto b
c6:
	AZ = m.Env.PyObject_GetAttr(m, kg, ok)
	a = m.M
	bc = AZ
	goto c7
c8:
	om = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	A0 = m.G9
	A1 = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[20])))
	if om == A0 {
		goto c9
	}
	A2 = m.G33
	if om != A2 {
		goto da
	}
c9:
	A3 = Fn3413(m, bc, on)
	a = m.M
	kh = A3
db:
	if kh != 0 {
		goto dc
	}
	gX = bc
	gY = 1877
	gZ = 0
	goto V
da:
	A4 = m.Env.PyObject_GetItem(m, bc, on)
	a = m.M
	kh = A4
	goto db
dc:
	oo = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < oo {
		goto ba
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = op
	if op != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kh
	A5 = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[18])))
	ki = *(*int32)(unsafe.Add(a, uint32(b)+68))
	A6 = *(*int32)(unsafe.Add(a, uint32(ki)+4))
	or = *(*int32)(unsafe.Add(a, uint32(A6)+72))
	if or == 0 {
		goto dd
	}
	A7 = m.T0[or].(func(*base.Module, int32, int32) int32)(m, ki, oq)
	a = m.M
	bd = A7
de:
	if bd != 0 {
		goto df
	}
	X = b
	Y = 0
	Z = 1878
	goto b
dd:
	A8 = m.Env.PyObject_GetAttr(m, ki, oq)
	a = m.M
	bd = A8
	goto de
df:
	os = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	A9 = m.G9
	Ba = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[7])))
	if os == A9 {
		goto dg
	}
	Bb = m.G33
	if os != Bb {
		goto dh
	}
dg:
	Bc = Fn3413(m, bd, ot)
	a = m.M
	kj = Bc
di:
	if kj != 0 {
		goto dj
	}
	yY = bd
	yZ = 1878
	goto aG
dh:
	Bd = m.Env.PyObject_GetItem(m, bd, ot)
	a = m.M
	kj = Bd
	goto di
dj:
	ou = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ou {
		goto bb
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ov
	if ov != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kj
	cM = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cM == 0 {
		X = b
		Y = 0
		Z = 1879
		goto b
	}
	Be = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[20])))
	ow = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < ow {
		ox = kk
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(kk))) = ow + 1
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[20])))
	ox = Bg
dk:
	*(*int32)(unsafe.Add(a, uint32(cM)+16)) = ox
	kl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oy = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < oy {
		oz = kl
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(kl))) = oy + 1
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oz = Bh
dl:
	*(*int32)(unsafe.Add(a, uint32(cM)+20)) = oz
	oA = 1879
	oB = 0
	d9 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d9 != 0 {
		goto cu
	}
	gX = cM
	gY = oA
	gZ = oB
	goto V
cx:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = d9
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cM
	ea = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ea {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ea + 1
	if ea == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ea
	if ea != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	g0 = c + 68
	oG = 0
	ko = 16
	bo = oG
	bp = oG
dm:
	aA = *(*int32)(unsafe.Add(a, uint32(p+ko)))
	oH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < oH {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = oH + 1
dn:
	oI = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	Bm = m.G29
	if oI == Bm {
		goto do
	}
	Bn = m.G5
	if aA == Bn {
		goto bc
	}
	oJ = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(oI)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = oJ + 58022
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Bo
	Bp = m.G15
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)))
	Br = m.Env.PyErr_Format(m, Bq, oJ+21363, c+48)
	a = m.M
dp:
	mG = 1879
	mH = 0
	goto P
g:
	a1 = 0
	lC = a1
	lD = ak
	lE = cZ
	lF = a1
	lG = a1
	lH = c0
	lI = d
	lJ = e
	lK = c1
	lL = q
	lM = aO
	lN = T
	lO = ab
	lP = aj
	lQ = a1
	lR = a1
	lS = a1
	lT = a1
	lU = a1
	lV = a1
	lW = a1
	lX = a1
	lY = aP
	goto aW
bd:
	ax = 0
	ay = uT
	az = uU
	goto c
r:
	hC = 0
	l8 = hq
	l9 = hr
	ma = hs
	mb = ht
	mc = hu
	md = hC
	me = hC
	mf = hC
	mg = hC
	mh = hv
	mi = hw
	mj = hx
	mk = hy
	ml = hz
	mm = hA
	mn = hB
	goto W
be:
	bS = 0
	hq = bS
	hr = bS
	hs = bS
	ht = 1994
	hu = uR
	hv = bS
	hw = by
	hx = bS
	hy = bS
	hz = bS
	hA = bS
	hB = uS
	goto r
m:
	cY = 0
	uW = cY
	uX = cY
	uY = 1999
	uZ = e2
	u0 = cY
	u1 = e3
	u2 = cY
	u3 = cY
	u4 = cY
	u5 = h
	u6 = aR
	goto a6
bf:
	cX = 0
	hq = cX
	hr = cX
	hs = cX
	ht = 2009
	hu = uP
	hv = h
	hw = bz
	hx = i
	hy = cX
	hz = cX
	hA = cX
	hB = uQ
	goto r
n:
	cW = 0
	u8 = cW
	u9 = cW
	va = 2022
	vb = e0
	vc = cW
	vd = e1
	ve = cW
	vf = cW
	vg = cW
	vh = h
	vi = aS
	vj = i
	vk = l
	goto a5
bg:
	lB = 0
	hq = uM
	hr = lB
	hs = lB
	ht = 2025
	hu = uN
	hv = h
	hw = aT
	hx = i
	hy = l
	hz = s
	hA = lB
	hB = uO
	goto r
aa:
	uM = 0
	uN = lz
	uO = lA
	goto bg
bh:
	uM = uK
	uN = uL
	uO = 0
	goto bg
bi:
	cV = 0
	vm = cV
	vn = cV
	vo = 2028
	vp = uI
	vq = cV
	vr = uJ
	vs = cV
	vt = cV
	vu = cV
	vv = h
	vw = bA
	vx = i
	vy = l
	vz = s
	vA = U
	goto a4
bj:
	uH = 0
	hq = uF
	hr = ac
	hs = uH
	ht = 2033
	hu = uG
	hv = h
	hw = bB
	hx = i
	hy = l
	hz = s
	hA = U
	hB = uH
	goto r
bk:
	ly = 0
	vC = ac
	vD = uA
	vE = uB
	vF = aq
	vG = 2089
	vH = uC
	vI = uD
	vJ = uE
	vK = ly
	vL = ly
	vM = ly
	vN = h
	vO = bC
	vP = i
	vQ = l
	vR = s
	vS = U
	goto a3
bl:
	uz = 0
	wy = ue
	wz = uf
	wA = ug
	wB = uz
	wC = uh
	wD = uz
	wE = ui
	wF = uj
	wG = uk
	wH = ul
	wI = um
	wJ = un
	wK = uo
	wL = up
	wM = uq
	wN = ur
	wO = us
	wP = ut
	wQ = uu
	wR = uv
	wS = uw
	wT = ux
	wU = uy
	goto aQ
bm:
	eZ = 0
	ue = eZ
	uf = t7
	ug = ac
	uh = t8
	ui = aq
	uj = t9
	uk = ua
	ul = eZ
	um = aU
	un = eZ
	uo = eZ
	up = eZ
	uq = h
	ur = ub
	us = aV
	ut = uc
	uu = i
	uv = l
	uw = s
	ux = U
	uy = ud
	goto bl
d:
	lx = 0
	t7 = aX
	t8 = aY
	t9 = aZ
	ua = a0
	ub = lx
	uc = lx
	ud = lx
	goto bm
bn:
	t6 = 0
	c3 = i
	bT = tW
	c4 = g
	c5 = tX
	c6 = a9
	c7 = tY
	c8 = l
	c9 = tZ
	da = d
	db = e
	dc = t0
	dd = t1
	de = aU
	df = t2
	dg = t3
	dh = t4
	di = h
	dj = s
	dk = U
	dl = ac
	dm = aq
	dn = t5
	do = t6
	dp = aV
	dq = t6
	goto f
dq:
	tK = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < tK {
		goto bo
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = tL
	if tL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bo:
	JG = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	JH = m.G28
	if JG == JH {
		goto dr
	}
	hn = -2147483647
	b9 = bm
	eW = 0
	ho = g0
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eW
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eS
	eX = Fn3151(m, b9, ho, hn, 0)
	a = m.M
	Fn3129(m, eW)
	a = m.M
	tQ = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < tQ {
		goto bp
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = tR
	if tR != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
bp:
	tS = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < tS {
		goto bq
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = tT
	if tT != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bq:
	JI = m.G5
	hp = 2113
	if eX == 0 {
		uT = hp
		uU = JI
		goto bd
	}
	eY = 0
	Fn3198(m, eX, eY, eY)
	a = m.M
	tU = *(*int32)(unsafe.Add(a, uint32(eX)))
	JJ = m.G5
	if tU <= 1073741823 {
		goto ds
	}
	au = 0
	y = e
	z = au
	A = au
	B = au
	C = c
	D = b
	E = d
	F = eY
	G = hp
	H = JJ
	I = au
	J = au
	K = au
	L = au
	N = au
	O = au
	P = au
	Q = au
	R = au
	S = au
	goto a
br:
	aE = 0
	ue = tC
	uf = tD
	ug = aE
	uh = tE
	ui = aE
	uj = tF
	uk = tG
	ul = aE
	um = aE
	un = aE
	uo = aE
	up = aE
	uq = aE
	ur = tH
	us = bm
	ut = tI
	uu = aE
	uv = aE
	uw = aE
	ux = aE
	uy = tJ
	goto bl
ac:
	JD = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[21])))
	JF = m.G5
	eS = m.Env.PyUnicode_Concat(m, JE, b8)
	a = m.M
	if eS != 0 {
		goto dq
	}
	eT = 0
	tC = b8
	tD = eT
	tE = eT
	tF = 2113
	tG = JF
	tH = eT
	tI = eT
	tJ = eT
	goto br
bc:
	Jz = m.G1
	JA = m.G15
	JB = *(*int32)(unsafe.Add(a, uint32(JA)))
	m.Env.PyErr_SetString(m, JB, Jz+59857)
	a = m.M
	JC = m.G5
	t = 0
	fj = t
	fk = p
	fl = t
	fm = t
	fn = JC
	fo = t
	fp = t
	fq = 1879
	fr = bo
	fs = bp
	ft = t
	fu = t
	fv = t
	fw = t
	fx = t
	fy = t
	fz = t
	fA = t
	fB = t
	fC = t
	fD = t
	fE = t
	fF = t
	fG = t
	goto aB
dt:
	pj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < pj {
		goto bs
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = pk
	if pk != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bs:
	BZ = m.G5
	pl = *(*int32)(unsafe.Add(a, uint32(BZ)))
	if 1073741823 < pl {
		goto du
	}
	B0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(B0))) = pl + 1
du:
	ku = 0
	B1 = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[22])))
	pm = Fn3289(m, l1, B2)
	a = m.M
	B3 = m.G5
	if ku <= pm {
		goto dv
	}
	ax = ku
	ay = 1886
	az = B3
	goto c
dw:
	BM = m.G5
	if d != BM {
		aJ = d
		goto dx
	}
	BN = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[23])))
	aJ = BO
dx:
	o0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < o0 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = o0 + 1
dy:
	BP = m.G1
	o1 = 1881
	kr = 0
	g1 = m.Env.PyObject_Repr(m, e)
	a = m.M
	if g1 == kr {
		goto aL
	}
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[24])))
	BR = *(*int32)(unsafe.Add(a, uint32(g1)+4))
	BS = m.G11
	if BR == BS {
		bq = g1
		goto dz
	}
	o2 = Fn3308(m, g1, BQ)
	a = m.M
	if o2 == 0 {
		goto aL
	}
	bq = o2
dz:
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = BU
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aJ
	o3 = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bq
	BV = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	BW = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	o4 = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	o5 = 25
	o6 = 31
	o7 = 2
	o8 = 7
	ec = Fn3309(m, c+64, 3, BV+BW+36, o4<<(uint(o5)%32)>>(uint(o6)%32)+int32(uint32(o4)>>(uint(o7)%32))&o8|(o3<<(uint(o5)%32)>>(uint(o6)%32)+int32(uint32(o3)>>(uint(o7)%32))&o8))
	a = m.M
	if ec != 0 {
		goto dA
	}
	u = 0
	c3 = u
	bT = aJ
	c4 = p
	c5 = u
	c6 = u
	c7 = u
	c8 = u
	c9 = o1
	da = d
	db = e
	dc = kr
	dd = u
	de = u
	df = u
	dg = u
	dh = u
	di = u
	dj = u
	dk = u
	dl = u
	dm = u
	dn = u
	do = u
	dp = u
	dq = bq
	goto f
dB:
	d = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	oN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < oN {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = oN + 1
dC:
	e = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	oO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < oO {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = oO + 1
dD:
	oP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < oP {
		goto bt
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = oQ
	if oQ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bt:
	oR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	BA = m.G11
	if oR == BA {
		goto bu
	}
	BB = m.G5
	if d == BB {
		goto bu
	}
	oS = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(oR)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = oS + 21735
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = BC
	BD = m.G15
	BE = *(*int32)(unsafe.Add(a, uint32(BD)))
	BF = m.Env.PyErr_Format(m, BE, oS+21363, c)
	a = m.M
	aI = 0
	hK = d
	hL = p
	hM = aI
	hN = aI
	hO = aI
	hP = 1879
	hQ = bo
	hR = bp
	hS = aI
	hT = aI
	hU = aI
	hV = aI
	hW = aI
	hX = aI
	hY = aI
	hZ = e
	h0 = aI
	goto R
dE:
	kp = 0
	oK = 1879
	if eb < kp {
		mG = oK
		mH = kp
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eb
	oL = m.G1
	if eb == 1 {
		goto dF
	}
	oM = 21592
dG:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = oL + oM
	Bx = m.G35
	By = *(*int32)(unsafe.Add(a, uint32(Bx)))
	Bz = m.Env.PyErr_Format(m, By, oL+44210, c+32)
	a = m.M
	mG = oK
	mH = kp
	goto P
do:
	Bs = m.G5
	if aA == Bs {
		goto bc
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if eb == 2 {
		goto dB
	}
	if eb < 3 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	Bt = m.G1
	Bu = m.G35
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)))
	Bw = m.Env.PyErr_Format(m, Bv, Bt+102482, c+16)
	a = m.M
	goto dp
dF:
	oM = 102944
	goto dG
bu:
	if bo == 0 {
		goto ad
	}
	oT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < oT {
		goto ad
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = oU
	if oU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ad:
	if bp == 0 {
		goto ae
	}
	oV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < oV {
		goto ae
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = oW
	if oW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ae:
	kq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	BG = *(*int32)(unsafe.Add(a, uint32(kq)+84))
	BH = m.G22
	if kq == BH {
		goto bv
	}
	if BG&16777216 != 0 {
		goto bv
	}
	BI = m.G22
	BJ = m.Env.PyType_IsSubtype(m, kq, BI)
	a = m.M
	if BJ == 0 {
		goto bw
	}
bv:
	oX = 0
	BK = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[10])))
	oY = Fn3392(m, e, BL)
	a = m.M
	if oX <= oY {
		goto dH
	}
	mE = 1880
	mF = oX
	goto S
bw:
	goto dw
dH:
	if oY == 0 {
		goto bw
	}
	oZ = ko + 4
	if oZ == 24 {
		goto dt
	}
	ko = oZ
	bo = d
	bp = e
	goto dm
dA:
	o9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < o9 {
		goto bx
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = pa
	if pa != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bx:
	pb = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < pb {
		goto by
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = pc
	if pc != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
by:
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ks
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ec
	BX = m.G35
	BY = *(*int32)(unsafe.Add(a, uint32(BX)))
	ed = Fn3151(m, BY, c+92, -2147483647, ks)
	a = m.M
	pd = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < pd {
		goto bz
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = pe
	if pe != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
bz:
	pf = 1881
	if ed == 0 {
		mE = pf
		mF = ks
		goto S
	}
	kt = 0
	Fn3198(m, ed, kt, kt)
	a = m.M
	pg = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < pg {
		mE = pf
		mF = kt
		goto S
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = ph
	pi = 1881
	f = 0
	if ph != 0 {
		cj = f
		ck = p
		cl = f
		cm = f
		cn = f
		co = c
		cp = b
		cq = f
		cr = pi
		cs = d
		ct = e
		cu = f
		cv = f
		cw = f
		cx = f
		cy = f
		cz = f
		cA = f
		cB = f
		cC = f
		cD = f
		cE = f
		cF = f
		cG = f
		cH = f
		goto i
	}
	yA = e
	yB = p
	yC = ed
	yD = d
	yE = pi
	yF = f
	yG = f
	yH = f
	yI = f
	yJ = f
	yK = f
	yL = f
	yM = f
	yN = f
	yO = f
	yP = f
	yQ = f
	yR = f
	yS = f
	yT = f
	yU = f
	yV = f
	yW = f
	yX = f
	goto ch
dv:
	if pm == 0 {
		goto dI
	}
	B4 = m.G5
	pn = *(*int32)(unsafe.Add(a, uint32(B4)))
	if 1073741823 < pn {
		goto dJ
	}
	B5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(B5))) = pn + 1
dJ:
	po = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = po
	br = m.Env.PyDict_New(m)
	a = m.M
	if br != 0 {
		goto dK
	}
	ax = ku
	ay = 1889
	az = po
	goto c
h:
	Jv = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[12])))
	lu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Jw = *(*int32)(unsafe.Add(a, uint32(lu)+4))
	tx = *(*int32)(unsafe.Add(a, uint32(Jw)+76))
	if tx == 0 {
		goto dL
	}
	Jx = m.T0[tx].(func(*base.Module, int32, int32, int32) int32)(m, lu, tw, ba)
	a = m.M
	ty = Jx
dM:
	if 0 <= ty {
		goto dN
	}
	y = e
	z = bE
	A = bF
	B = bG
	C = c
	D = b
	E = d
	F = bH
	G = 2115
	H = ba
	I = bI
	J = bJ
	K = bK
	L = bL
	N = bM
	O = bN
	P = bO
	Q = bP
	R = bQ
	S = bR
	goto a
af:
	Ju = m.G5
	m.Env.X_Py_Dealloc(m, Ju)
	a = m.M
	bE = lf
	bF = lg
	bG = lh
	bH = li
	ba = lj
	bI = lk
	bJ = ll
	bK = lm
	bL = ln
	bM = lo
	bN = lp
	bO = lq
	bP = lr
	bQ = ls
	bR = lt
	goto h
dO:
	Jt = m.G5
	tv = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(Jt))) = tv
	j = 0
	if tv != 0 {
		bE = j
		bF = aa
		bG = aC
		bH = j
		ba = g4
		bI = j
		bJ = a4
		bK = j
		bL = j
		bM = j
		bN = j
		bO = j
		bP = j
		bQ = j
		bR = j
		goto h
	}
	lf = j
	lg = aa
	lh = aC
	li = j
	lj = g4
	lk = j
	ll = a4
	lm = j
	ln = j
	lo = j
	lp = j
	lq = j
	lr = j
	ls = j
	lt = j
	goto af
dI:
	p6 = 0
	Dh = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[26])))
	p7 = Fn3289(m, l1, Di)
	a = m.M
	Dj = m.G5
	p8 = 1918
	if p6 <= p7 {
		goto dP
	}
	ah = 0
	y = e
	z = ah
	A = ah
	B = ah
	C = c
	D = b
	E = d
	F = p6
	G = p8
	H = Dj
	I = ah
	J = ah
	K = ah
	L = ah
	N = ah
	O = ah
	P = ah
	Q = ah
	R = ah
	S = ah
	goto a
dK:
	pp = 0
	pq = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[27])))
	B7 = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[28])))
	B8 = m.Env.PyDict_SetItem(m, br, B6, B7)
	a = m.M
	B9 = m.G5
	if B8 < pp {
		xA = B9
		xB = pp
		goto aO
	}
	ee = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[29])))
	Cb = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[2])))
	Cc = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[30])))
	Cd = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[31])))
	Ce = m.G5
	kv = 0
	aa = Fn3147(m, ee+723828, kv, Cd, b, Cc, Cb, Ca)
	a = m.M
	if aa == kv {
		xA = Ce
		xB = kv
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = br
	ef = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ef {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ef + 1
	if ef == 1073741823 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ef
	if ef != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ag:
	Cf = m.G5
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		af = 0
		y = e
		z = af
		A = aa
		B = af
		C = c
		D = b
		E = d
		F = af
		G = 1893
		H = Cf
		I = af
		J = af
		K = af
		L = af
		N = af
		O = af
		P = af
		Q = af
		R = af
		S = af
		goto a
	}
	pr = 0
	ps = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[32])))
	Ch = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[33])))
	Ci = m.Env.PyDict_SetItem(m, aB, Cg, Ch)
	a = m.M
	pt = 1893
	Cj = m.G5
	if Ci < pr {
		hI = pr
		hJ = Cj
		goto o
	}
	pu = 0
	pv = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[34])))
	Cl = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[35])))
	Cm = m.Env.PyDict_SetItem(m, aB, Ck, Cl)
	a = m.M
	Cn = m.G5
	if Cm < pu {
		hI = pu
		hJ = Cn
		goto o
	}
	pw = 0
	px = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[36])))
	Cp = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[35])))
	Cq = m.Env.PyDict_SetItem(m, aB, Co, Cp)
	a = m.M
	Cr = m.G5
	if Cq < pw {
		hI = pw
		hJ = Cr
		goto o
	}
	py = 0
	pz = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[27])))
	Ct = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[28])))
	Cu = m.Env.PyDict_SetItem(m, aB, Cs, Ct)
	a = m.M
	Cv = m.G5
	if Cu < py {
		hI = py
		hJ = Cv
		goto o
	}
	eg = m.G1
	Cw = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[37])))
	Cx = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[2])))
	Cy = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[30])))
	Cz = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[38])))
	pA = 0
	CA = m.G5
	aC = Fn3147(m, eg+723844, pA, Cz, b, Cy, Cx, Cw)
	a = m.M
	if aC == 0 {
		w4 = aa
		w5 = aB
		w6 = 0
		w7 = pt
		w8 = d
		w9 = e
		xa = CA
		xb = pA
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+76)) = aB
	eh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eh {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = eh + 1
	if eh == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = eh
	if eh != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ah:
	CB = m.G5
	bs = m.Env.PyDict_New(m)
	a = m.M
	if bs == 0 {
		aD = 0
		y = e
		z = aD
		A = aa
		B = aC
		C = c
		D = b
		E = d
		F = aD
		G = 1898
		H = CB
		I = aD
		J = aD
		K = aD
		L = aD
		N = aD
		O = aD
		P = aD
		Q = aD
		R = aD
		S = aD
		goto a
	}
	pB = 0
	pC = m.G1
	CC = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[27])))
	CD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[28])))
	CE = m.Env.PyDict_SetItem(m, bs, CC, CD)
	a = m.M
	CF = m.G5
	if CE < pB {
		wV = CF
		wW = pB
		goto aP
	}
	ei = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[39])))
	CH = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[2])))
	CI = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[30])))
	CJ = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[40])))
	CK = m.G5
	kw = 0
	a4 = Fn3147(m, ei+723860, kw, CJ, b, CI, CH, CG)
	a = m.M
	if a4 == kw {
		wV = CK
		wW = kw
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+76)) = bs
	ej = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ej {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ej + 1
	if ej == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ej
	if ej != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ai:
	CL = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[41])))
	CN = m.G5
	a5 = Fn3143(m, CM)
	a = m.M
	if a5 == 0 {
		aK = 0
		y = e
		z = aK
		A = aa
		B = aC
		C = c
		D = b
		E = d
		F = aK
		G = 1913
		H = CN
		I = aK
		J = a4
		K = aK
		L = aK
		N = aK
		O = aK
		P = aK
		Q = aK
		R = aK
		S = aK
		goto a
	}
	CO = m.G5
	a6 = m.Env.PyDict_New(m)
	a = m.M
	if a6 == 0 {
		ag = 0
		v1 = ag
		v2 = ag
		v3 = aa
		v4 = aC
		v5 = ag
		v6 = 1914
		v7 = CO
		v8 = ag
		v9 = a4
		wa = ag
		wb = ag
		wc = ag
		wd = ag
		we = a5
		wf = ag
		wg = ag
		wh = ag
		wi = ag
		wj = ag
		goto aZ
	}
	pD = 0
	CP = m.G1
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[42])))
	CR = m.Env.PyDict_SetItem(m, a6, CQ, aa)
	a = m.M
	CS = m.G5
	kx = 1914
	if CR < pD {
		hF = pD
		hG = kx
		hH = CS
		goto p
	}
	pE = 0
	CT = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[43])))
	CV = m.Env.PyDict_SetItem(m, a6, CU, aC)
	a = m.M
	CW = m.G5
	if CV < pE {
		hF = pE
		hG = kx
		hH = CW
		goto p
	}
	g2 = 0
	CX = m.G1
	CY = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[15])))
	CZ = m.Env.PyDict_SetItem(m, a6, CY, a4)
	a = m.M
	C0 = m.G5
	if CZ < g2 {
		hF = g2
		hG = kx
		hH = C0
		goto p
	}
	C1 = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[18])))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+68))
	C2 = *(*int32)(unsafe.Add(a, uint32(ky)+4))
	pG = *(*int32)(unsafe.Add(a, uint32(C2)+72))
	if pG == 0 {
		goto dQ
	}
	C3 = m.T0[pG].(func(*base.Module, int32, int32) int32)(m, ky, pF)
	a = m.M
	be = C3
dR:
	C5 = m.G5
	pH = 1915
	if be == 0 {
		hF = g2
		hG = pH
		hH = C5
		goto p
	}
	pI = *(*int32)(unsafe.Add(a, uint32(be)+4))
	C6 = m.G9
	C7 = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[44])))
	if pI == C6 {
		goto dS
	}
	C8 = m.G33
	if pI != C8 {
		goto dT
	}
dS:
	C9 = Fn3413(m, be, pJ)
	a = m.M
	bW = C9
dU:
	Db = m.G5
	if bW != 0 {
		goto dV
	}
	wt = 0
	wu = g2
	wv = pH
	ww = Db
	wx = be
	goto aR
dQ:
	C4 = m.Env.PyObject_GetAttr(m, ky, pF)
	a = m.M
	be = C4
	goto dR
dT:
	Da = m.Env.PyObject_GetItem(m, be, pJ)
	a = m.M
	bW = Da
	goto dU
dV:
	pK = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < pK {
		goto bA
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = pL
	if pL != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bA:
	Dc = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	Dd = m.G28
	if Dc == Dd {
		goto dW
	}
	g3 = 0
	pQ = g0
	pR = -2147483648
	cN = a5
dX:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g3
	De = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[45])))
	if bX == 0 {
		p1 = bW
		p2 = g3
		p3 = cN
		p4 = a6
		goto dY
	}
	pS = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < pS {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = pS + 1
dZ:
	g4 = m.Env.PyObject_Vectorcall(m, cN, pQ, pR, bX)
	a = m.M
	Fn3129(m, g3)
	a = m.M
	pT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pT {
		goto bB
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pU
	if pU != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bB:
	pV = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < pV {
		goto bC
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = pW
	if pW != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bC:
	pX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < pX {
		goto bD
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = pY
	if pY != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bD:
	pZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < pZ {
		goto bE
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = p0
	if p0 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
bE:
	if g4 != 0 {
		goto d0
	}
	g5 = 0
	p1 = g5
	p2 = g5
	p3 = g5
	p4 = g5
dY:
	Df = m.G5
	cO = 0
	hK = p1
	hL = p2
	hM = aa
	hN = cO
	hO = aC
	hP = 1913
	hQ = d
	hR = e
	hS = Df
	hT = cO
	hU = a4
	hV = cO
	hW = cO
	hX = cO
	hY = p3
	hZ = p4
	h0 = cO
	goto R
dW:
	kz = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	kA = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	pM = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < pM {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(kA))) = pM + 1
d1:
	pN = *(*int32)(unsafe.Add(a, uint32(kz)))
	if 1073741823 < pN {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(kz))) = pN + 1
d2:
	pO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pO {
		goto bF
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pP
	if pP != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bF:
	g3 = kA
	pQ = c + 64
	pR = 1
	cN = kz
	goto dX
d0:
	Dg = m.G5
	p5 = *(*int32)(unsafe.Add(a, uint32(Dg)))
	if p5 <= 1073741823 {
		goto dO
	}
	aL = 0
	bE = aL
	bF = aa
	bG = aC
	bH = aL
	ba = g4
	bI = aL
	bJ = a4
	bK = aL
	bL = aL
	bM = aL
	bN = aL
	bO = aL
	bP = aL
	bQ = aL
	bR = aL
	goto h
dP:
	if p7 != 0 {
		goto bG
	}
	p9 = 0
	Dk = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[46])))
	qa = Fn3289(m, l1, Dl)
	a = m.M
	Dm = m.G5
	if p9 <= qa {
		goto d3
	}
	ai = 0
	y = e
	z = ai
	A = ai
	B = ai
	C = c
	D = b
	E = d
	F = p9
	G = p8
	H = Dm
	I = ai
	J = ai
	K = ai
	L = ai
	N = ai
	O = ai
	P = ai
	Q = ai
	R = ai
	S = ai
	goto a
d4:
	I5 = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[6])))
	lb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	I6 = *(*int32)(unsafe.Add(a, uint32(lb)+4))
	tk = *(*int32)(unsafe.Add(a, uint32(I6)+72))
	if tk == 0 {
		goto d5
	}
	I7 = m.T0[tk].(func(*base.Module, int32, int32) int32)(m, lb, tj)
	a = m.M
	aW = I7
d6:
	I9 = m.G5
	tl = 2112
	if aW != 0 {
		goto d7
	}
	as = 0
	y = e
	z = as
	A = as
	B = as
	C = c
	D = b
	E = d
	F = hb
	G = tl
	H = I9
	I = as
	J = as
	K = as
	L = as
	N = as
	O = as
	P = as
	Q = as
	R = as
	S = as
	goto a
d8:
	I4 = m.G5
	ti = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(I4))) = ti
	ar = 0
	if ti == ar {
		lf = ac
		lg = ar
		lh = ar
		li = aq
		lj = hj
		lk = ar
		ll = aU
		lm = ar
		ln = ar
		lo = ar
		lp = h
		lq = i
		lr = l
		ls = s
		lt = U
		goto af
	}
	bE = ac
	bF = ar
	bG = ar
	bH = aq
	ba = hj
	bI = ar
	bJ = aU
	bK = ar
	bL = ar
	bM = ar
	bN = h
	bO = i
	bP = l
	bQ = s
	bR = U
	goto h
bH:
	th = 0
	bE = s4
	bF = th
	bG = th
	bH = s5
	ba = s6
	bI = s7
	bJ = s8
	bK = s9
	bL = ta
	bM = tb
	bN = tc
	bO = td
	bP = te
	bQ = tf
	bR = tg
	goto h
d9:
	hb = 0
	Fm = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[47])))
	ra = Fn3289(m, l1, Fn)
	a = m.M
	Fo = m.G5
	if hb <= ra {
		goto ea
	}
	ax = hb
	ay = 1979
	az = Fo
	goto c
bG:
	Dn = m.G5
	kB = 0
	qb = m.Env.PyList_New(m, kB)
	a = m.M
	if qb != 0 {
		goto eb
	}
	ax = kB
	ay = 1919
	az = Dn
	goto c
d3:
	if qa == 0 {
		goto d9
	}
	goto bG
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qb
	Do = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[10])))
	qc = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < qc {
		qd = kC
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(kC))) = qc + 1
	Dp = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[10])))
	qd = Dq
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = qd
	Dr = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[10])))
	qe = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < qe {
		qf = kD
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(kD))) = qe + 1
	Ds = m.G1
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[10])))
	qf = Dt
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = qf
	Du = m.G5
	qg = *(*int32)(unsafe.Add(a, uint32(Du)))
	if 1073741823 < qg {
		goto ee
	}
	Dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(Dv))) = qg + 1
ee:
	qh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = qh
	bt = m.Env.PyDict_New(m)
	a = m.M
	if bt == 0 {
		ax = kB
		ay = 1924
		az = qh
		goto c
	}
	qi = 0
	qj = m.G1
	Dw = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[27])))
	Dx = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[28])))
	Dy = m.Env.PyDict_SetItem(m, bt, Dw, Dx)
	a = m.M
	Dz = m.G5
	if Dy < qi {
		wk = qi
		wl = Dz
		goto aY
	}
	ek = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[48])))
	DB = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[2])))
	DC = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[30])))
	DD = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[49])))
	kE = 0
	DE = m.G5
	q = Fn3147(m, ek+723876, kE, DD, b, DC, DB, DA)
	a = m.M
	if q == kE {
		wk = kE
		wl = DE
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = bt
	el = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < el {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = el + 1
	if el == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = el
	if el != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aj:
	DF = m.G5
	aM = m.Env.PyDict_New(m)
	a = m.M
	if aM == 0 {
		a7 = 0
		e6 = a7
		e7 = a7
		e8 = 1931
		e9 = DF
		fa = q
		fb = a7
		fc = a7
		fd = a7
		fe = a7
		ff = a7
		fg = a7
		fh = a7
		fi = a7
		goto k
	}
	qk = 0
	ql = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[32])))
	DH = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[33])))
	DI = m.Env.PyDict_SetItem(m, aM, DG, DH)
	a = m.M
	DJ = m.G5
	if DI < qk {
		e4 = DJ
		e5 = qk
		goto l
	}
	qm = 0
	qn = m.G1
	DK = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[34])))
	DL = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[35])))
	DM = m.Env.PyDict_SetItem(m, aM, DK, DL)
	a = m.M
	DN = m.G5
	if DM < qm {
		e4 = DN
		e5 = qm
		goto l
	}
	qo = 0
	qp = m.G1
	DO = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[36])))
	DP = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[35])))
	DQ = m.Env.PyDict_SetItem(m, aM, DO, DP)
	a = m.M
	DR = m.G5
	if DQ < qo {
		e4 = DR
		e5 = qo
		goto l
	}
	qq = 0
	qr = m.G1
	DS = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[27])))
	DT = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[28])))
	DU = m.Env.PyDict_SetItem(m, aM, DS, DT)
	a = m.M
	DV = m.G5
	if DU < qq {
		e4 = DV
		e5 = qq
		goto l
	}
	em = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[50])))
	DX = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[2])))
	DY = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[30])))
	DZ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[51])))
	D0 = m.G5
	kF = 0
	T = Fn3147(m, em+723892, kF, DZ, b, DY, DX, DW)
	a = m.M
	if T == kF {
		e4 = D0
		e5 = kF
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = aM
	en = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < en {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = en + 1
	if en == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = en
	if en != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ak:
	D1 = m.G5
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		bf = 0
		e6 = bf
		e7 = bf
		e8 = 1938
		e9 = D1
		fa = q
		fb = T
		fc = bf
		fd = bf
		fe = bf
		ff = bf
		fg = bf
		fh = bf
		fi = bf
		goto k
	}
	qs = 0
	qt = m.G1
	D2 = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[32])))
	D3 = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[33])))
	D4 = m.Env.PyDict_SetItem(m, aN, D2, D3)
	a = m.M
	D5 = m.G5
	if !(qs <= D4) {
		vY = qs
		vZ = 0
		v0 = D5
		goto a0
	}
	qu = 0
	qv = m.G1
	D6 = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[34])))
	D7 = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[35])))
	D8 = m.Env.PyDict_SetItem(m, aN, D6, D7)
	a = m.M
	D9 = m.G5
	if D8 < qu {
		hD = qu
		hE = D9
		goto q
	}
	qw = 0
	qx = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[36])))
	Eb = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[35])))
	Ec = m.Env.PyDict_SetItem(m, aN, Ea, Eb)
	a = m.M
	Ed = m.G5
	if Ec < qw {
		hD = qw
		hE = Ed
		goto q
	}
	qy = 0
	qz = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[27])))
	Ef = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[28])))
	Eg = m.Env.PyDict_SetItem(m, aN, Ee, Ef)
	a = m.M
	Eh = m.G5
	if Eg < qy {
		hD = qy
		hE = Eh
		goto q
	}
	eo = m.G1
	Ei = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[52])))
	Ej = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[2])))
	Ek = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[30])))
	El = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[53])))
	kG = 0
	Em = m.G5
	ab = Fn3147(m, eo+723908, kG, El, b, Ek, Ej, Ei)
	a = m.M
	if ab == kG {
		hD = kG
		hE = Em
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = aN
	ep = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ep {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ep + 1
	if ep == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ep
	if ep != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
al:
	En = m.G5
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu == 0 {
		bv = 0
		e6 = bv
		e7 = bv
		e8 = 1948
		e9 = En
		fa = q
		fb = T
		fc = ab
		fd = bv
		fe = bv
		ff = bv
		fg = bv
		fh = bv
		fi = bv
		goto k
	}
	qA = 0
	qB = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[27])))
	Ep = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[28])))
	Eq = m.Env.PyDict_SetItem(m, bu, Eo, Ep)
	a = m.M
	Er = m.G5
	if Eq < qA {
		vW = Er
		vX = qA
		goto a1
	}
	eq = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[54])))
	Et = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[2])))
	Eu = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[30])))
	Ev = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[55])))
	Ew = m.G5
	kH = 0
	aj = Fn3147(m, eq+723924, kH, Ev, b, Eu, Et, Es)
	a = m.M
	if aj == kH {
		vW = Ew
		vX = kH
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = bu
	er = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < er {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = er + 1
	if er == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = er
	if er != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
am:
	Ex = m.G5
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		bY = 0
		e6 = bY
		e7 = bY
		e8 = 1963
		e9 = Ex
		fa = q
		fb = T
		fc = ab
		fd = aj
		fe = bY
		ff = bY
		fg = bY
		fh = bY
		fi = bY
		goto k
	}
	qC = 0
	qD = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[27])))
	Ez = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[28])))
	EA = m.Env.PyDict_SetItem(m, bw, Ey, Ez)
	a = m.M
	EB = m.G5
	if EA < qC {
		vT = qC
		vU = EB
		goto a2
	}
	es = m.G1
	EC = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[56])))
	ED = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[2])))
	EE = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[30])))
	EF = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[40])))
	kI = 0
	EG = m.G5
	aO = Fn3147(m, es+723940, kI, EF, b, EE, ED, EC)
	a = m.M
	if aO == kI {
		vT = kI
		vU = EG
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = bw
	et = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < et {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = et + 1
	if et == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = et
	if et != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
an:
	EH = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[57])))
	EJ = m.G5
	aP = Fn3143(m, EI)
	a = m.M
	if aP == 0 {
		bZ = 0
		mq = bZ
		mr = bZ
		ms = 1968
		mt = EJ
		mu = q
		mv = aO
		mw = T
		mx = ab
		my = aj
		mz = bZ
		mA = bZ
		mB = bZ
		mC = bZ
		mD = bZ
		goto T
	}
	EK = m.G5
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		kJ = 0
		uW = kJ
		uX = kJ
		uY = 1970
		uZ = EK
		u0 = q
		u1 = aO
		u2 = T
		u3 = ab
		u4 = aj
		u5 = kJ
		u6 = aP
		goto a6
	}
	qE = 0
	EL = m.G1
	EM = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[58])))
	EN = m.Env.PyDict_SetItem(m, ak, EM, q)
	a = m.M
	eu = 1970
	EO = m.G5
	if EN < qE {
		cZ = qE
		c0 = eu
		c1 = EO
		goto g
	}
	qF = 0
	EP = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[59])))
	ER = m.Env.PyDict_SetItem(m, ak, EQ, T)
	a = m.M
	ES = m.G5
	if ER < qF {
		cZ = qF
		c0 = eu
		c1 = ES
		goto g
	}
	qG = 0
	ET = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(ET)+uint32(_consts[60])))
	EV = m.Env.PyDict_SetItem(m, ak, EU, ab)
	a = m.M
	EW = m.G5
	if EV < qG {
		cZ = qG
		c0 = eu
		c1 = EW
		goto g
	}
	qH = 0
	EX = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[61])))
	EZ = m.Env.PyDict_SetItem(m, ak, EY, aj)
	a = m.M
	E0 = m.G5
	if EZ < qH {
		cZ = qH
		c0 = eu
		c1 = E0
		goto g
	}
	g6 = 0
	E1 = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[15])))
	E3 = m.Env.PyDict_SetItem(m, ak, E2, aO)
	a = m.M
	E4 = m.G5
	if E3 < g6 {
		cZ = g6
		c0 = eu
		c1 = E4
		goto g
	}
	E5 = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[18])))
	kK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	E6 = *(*int32)(unsafe.Add(a, uint32(kK)+4))
	qJ = *(*int32)(unsafe.Add(a, uint32(E6)+72))
	if qJ == 0 {
		goto ef
	}
	E7 = m.T0[qJ].(func(*base.Module, int32, int32) int32)(m, kK, qI)
	a = m.M
	bg = E7
eg:
	qK = 1976
	E9 = m.G5
	if bg == 0 {
		cZ = g6
		c0 = qK
		c1 = E9
		goto g
	}
	qL = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Fa = m.G9
	Fb = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[44])))
	if qL == Fa {
		goto eh
	}
	Fc = m.G33
	if qL != Fc {
		goto ei
	}
eh:
	Fd = Fn3413(m, bg, qM)
	a = m.M
	b0 = Fd
ej:
	Ff = m.G5
	if b0 != 0 {
		goto ek
	}
	a8 = 0
	lC = a8
	lD = ak
	lE = g6
	lF = a8
	lG = a8
	lH = qK
	lI = d
	lJ = e
	lK = Ff
	lL = q
	lM = aO
	lN = T
	lO = ab
	lP = aj
	lQ = a8
	lR = a8
	lS = a8
	lT = a8
	lU = a8
	lV = a8
	lW = a8
	lX = bg
	lY = aP
	goto aW
ef:
	E8 = m.Env.PyObject_GetAttr(m, kK, qI)
	a = m.M
	bg = E8
	goto eg
ei:
	Fe = m.Env.PyObject_GetItem(m, bg, qM)
	a = m.M
	b0 = Fe
	goto ej
ek:
	qN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < qN {
		goto bI
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = qO
	if qO != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bI:
	Fg = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	Fh = m.G28
	if Fg == Fh {
		goto el
	}
	qT = -2147483648
	g7 = 0
	qU = g0
	cP = aP
em:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g7
	Fi = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[45])))
	if b1 == 0 {
		q4 = ak
		q5 = b0
		q6 = g7
		q7 = cP
		goto en
	}
	qV = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < qV {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = qV + 1
eo:
	g8 = m.Env.PyObject_Vectorcall(m, cP, qU, qT, b1)
	a = m.M
	Fn3129(m, g7)
	a = m.M
	qW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < qW {
		goto bJ
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = qX
	if qX != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bJ:
	qY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < qY {
		goto bK
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = qZ
	if qZ != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bK:
	q0 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < q0 {
		goto bL
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = q1
	if q1 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bL:
	q2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < q2 {
		goto bM
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = q3
	if q3 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bM:
	if g8 != 0 {
		goto ep
	}
	g9 = 0
	q4 = g9
	q5 = g9
	q6 = g9
	q7 = g9
en:
	Fj = m.G5
	ha = 0
	hK = q4
	hL = q5
	hM = ha
	hN = q6
	hO = ha
	hP = 1968
	hQ = d
	hR = e
	hS = Fj
	hT = q
	hU = aO
	hV = T
	hW = ab
	hX = aj
	hY = ha
	hZ = ha
	h0 = q7
	goto R
el:
	kL = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	kM = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	qP = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < qP {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(kM))) = qP + 1
eq:
	qQ = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < qQ {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(kL))) = qQ + 1
er:
	qR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < qR {
		goto bN
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = qS
	if qS != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bN:
	qT = 1
	g7 = kM
	qU = c + 64
	cP = kL
	goto em
ep:
	Fk = m.G5
	q8 = *(*int32)(unsafe.Add(a, uint32(Fk)))
	if !(q8 <= 1073741823) {
		b2 = 0
		s4 = b2
		s5 = b2
		s6 = g8
		s7 = q
		s8 = aO
		s9 = T
		ta = ab
		tb = aj
		tc = b2
		td = b2
		te = b2
		tf = b2
		tg = b2
		goto bH
	}
	Fl = m.G5
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(Fl))) = q9
	r = 0
	if q9 == r {
		lf = r
		lg = r
		lh = r
		li = r
		lj = g8
		lk = q
		ll = aO
		lm = T
		ln = ab
		lo = aj
		lp = r
		lq = r
		lr = r
		ls = r
		lt = r
		goto af
	}
	bE = r
	bF = r
	bG = r
	bH = r
	ba = g8
	bI = q
	bJ = aO
	bK = T
	bL = ab
	bM = aj
	bN = r
	bO = r
	bP = r
	bQ = r
	bR = r
	goto h
ea:
	if ra == 0 {
		goto d4
	}
	Fp = m.G5
	if l5 != Fp {
		goto es
	}
	Fq = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[6])))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fr = *(*int32)(unsafe.Add(a, uint32(kN)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(Fr)+72))
	if rc == 0 {
		goto et
	}
	Fs = m.T0[rc].(func(*base.Module, int32, int32) int32)(m, kN, rb)
	a = m.M
	aQ = Fs
eu:
	Fu = m.G5
	rd = 1981
	if aQ != 0 {
		goto ev
	}
	al = 0
	y = e
	z = al
	A = al
	B = al
	C = c
	D = b
	E = d
	F = hb
	G = rd
	H = Fu
	I = al
	J = al
	K = al
	L = al
	N = al
	O = al
	P = al
	Q = al
	R = al
	S = al
	goto a
es:
	FJ = m.G5
	ru = 0
	rv = m.Env.PyList_New(m, ru)
	a = m.M
	if rv != 0 {
		goto ew
	}
	ax = ru
	ay = 1984
	az = FJ
	goto c
et:
	Ft = m.Env.PyObject_GetAttr(m, kN, rb)
	a = m.M
	aQ = Ft
	goto eu
ev:
	re = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < re {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = re + 1
ex:
	rf = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Fv
	Fw = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aQ
	kO = 0
	hc = m.Env.PyObject_VectorcallMethod(m, Fw, c+64, int32(-2147483646), kO)
	a = m.M
	rg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < rg {
		goto ao
	}
	kP = rg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kP
	if kP != 0 {
		ri = kP
		goto ey
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	rh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < rh {
		goto ao
	}
	ri = rh
ey:
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = rj
	if rj != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ao:
	Fx = m.G5
	if hc == 0 {
		am = 0
		y = e
		z = am
		A = am
		B = am
		C = c
		D = b
		E = d
		F = kO
		G = rd
		H = Fx
		I = am
		J = am
		K = am
		L = am
		N = am
		O = am
		P = am
		Q = am
		R = am
		S = am
		goto a
	}
	rk = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < rk {
		goto bO
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = rl
	if rl != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
bO:
	Fy = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[64])))
	FA = m.G5
	ev = 1982
	bx = Fn3143(m, Fz)
	a = m.M
	if bx == 0 {
		an = 0
		y = e
		z = an
		A = an
		B = an
		C = c
		D = b
		E = d
		F = kO
		G = ev
		H = FA
		I = an
		J = an
		K = an
		L = an
		N = an
		O = an
		P = an
		Q = an
		R = an
		S = an
		goto a
	}
	FB = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	FC = m.G28
	if FB == FC {
		goto ez
	}
	hd = -2147483647
	b3 = bx
	he = g0
	ey = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ey
	FD = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = FE
	ez = Fn3151(m, b3, he, hd, 0)
	a = m.M
	Fn3129(m, ey)
	a = m.M
	rq = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < rq {
		goto bP
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = rr
	if rr != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bP:
	FF = m.G5
	if ez == 0 {
		uT = ev
		uU = FF
		goto bd
	}
	eA = 0
	Fn3198(m, ez, eA, eA)
	a = m.M
	rs = *(*int32)(unsafe.Add(a, uint32(ez)))
	FG = m.G5
	if rs <= 1073741823 {
		goto eA
	}
	ao = 0
	y = e
	z = ao
	A = ao
	B = ao
	C = c
	D = b
	E = d
	F = eA
	G = ev
	H = FG
	I = ao
	J = ao
	K = ao
	L = ao
	N = ao
	O = ao
	P = ao
	Q = ao
	R = ao
	S = ao
	goto a
ez:
	ew = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	rm = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < rm {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = rm + 1
eB:
	rn = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < rn {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = rn + 1
eC:
	kQ = 2
	kR = c + 64
	ro = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ro {
		hd = kQ
		b3 = ew
		he = kR
		ey = ex
		goto ap
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = rp
	if rp != 0 {
		hd = kQ
		b3 = ew
		he = kR
		ey = ex
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	hd = kQ
	b3 = ew
	he = kR
	ey = ex
	goto ap
eA:
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = rt
	FH = m.G5
	if rt != 0 {
		ap = 0
		y = e
		z = ap
		A = ap
		B = ap
		C = c
		D = b
		E = d
		F = eA
		G = ev
		H = FH
		I = ap
		J = ap
		K = ap
		L = ap
		N = ap
		O = ap
		P = ap
		Q = ap
		R = ap
		S = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
	FI = m.G5
	ax = eA
	ay = ev
	az = FI
	goto c
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = rv
	FK = m.G5
	kS = 0
	rw = m.Env.PyList_New(m, kS)
	a = m.M
	if rw == 0 {
		ax = kS
		ay = 1985
		az = FK
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = rw
	FL = m.G5
	rx = m.Env.PyDict_New(m)
	a = m.M
	if rx == 0 {
		ax = kS
		ay = 1986
		az = FL
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rx
	FM = m.G5
	hf = *(*int32)(unsafe.Add(a, uint32(FM)))
	if hf < 1073741824 {
		goto eD
	}
	FN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = FN
bQ:
	FP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = FP
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	FQ = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[10])))
	rz = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < rz {
		rA = kT
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(kT))) = rz + 1
	FR = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(FR)+uint32(_consts[10])))
	rA = FS
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rA
	FT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(FT)+uint32(_consts[10])))
	rB = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < rB {
		rC = kU
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(kU))) = rB + 1
	FU = m.G1
	FV = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[10])))
	rC = FV
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rC
	FW = m.G5
	by = m.Env.PyDict_New(m)
	a = m.M
	if by != 0 {
		goto eG
	}
	ax = 0
	ay = 1994
	az = FW
	goto c
eD:
	ry = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ry
	*(*int32)(unsafe.Add(a, uint32(ry))) = hf + 1
	if hf == 1073741823 {
		goto bQ
	}
	FO = m.G5
	*(*int32)(unsafe.Add(a, uint32(FO))) = hf + 2
	goto bQ
eG:
	rD = 0
	rE = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[27])))
	FY = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[28])))
	FZ = m.Env.PyDict_SetItem(m, by, FX, FY)
	a = m.M
	F0 = m.G5
	if FZ < rD {
		uR = F0
		uS = rD
		goto be
	}
	eB = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[65])))
	F2 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[2])))
	F3 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[30])))
	F4 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[66])))
	F5 = m.G5
	kV = 0
	h = Fn3147(m, eB+723956, kV, F4, b, F3, F2, F1)
	a = m.M
	if h == kV {
		uR = F5
		uS = kV
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = by
	eC = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = eC + 1
	if eC == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = eC
	if eC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aq:
	F6 = m.G5
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		cQ = 0
		ca = cQ
		cb = cQ
		cc = 1999
		cd = F6
		ce = h
		cf = cQ
		cg = cQ
		ch = cQ
		ci = cQ
		goto e
	}
	rF = 0
	rG = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[32])))
	F8 = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[33])))
	F9 = m.Env.PyDict_SetItem(m, aR, F7, F8)
	a = m.M
	Ga = m.G5
	if F9 < rF {
		e2 = Ga
		e3 = rF
		goto m
	}
	rH = 0
	rI = m.G1
	Gb = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[34])))
	Gc = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[35])))
	Gd = m.Env.PyDict_SetItem(m, aR, Gb, Gc)
	a = m.M
	Ge = m.G5
	if Gd < rH {
		e2 = Ge
		e3 = rH
		goto m
	}
	rJ = 0
	rK = m.G1
	Gf = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[36])))
	Gg = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[35])))
	Gh = m.Env.PyDict_SetItem(m, aR, Gf, Gg)
	a = m.M
	Gi = m.G5
	if Gh < rJ {
		e2 = Gi
		e3 = rJ
		goto m
	}
	rL = 0
	rM = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[27])))
	Gk = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[28])))
	Gl = m.Env.PyDict_SetItem(m, aR, Gj, Gk)
	a = m.M
	Gm = m.G5
	if Gl < rL {
		e2 = Gm
		e3 = rL
		goto m
	}
	eD = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[67])))
	Go = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[2])))
	Gp = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[30])))
	Gq = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[68])))
	kW = 0
	Gr = m.G5
	i = Fn3147(m, eD+723972, kW, Gq, b, Gp, Go, Gn)
	a = m.M
	if i == kW {
		e2 = Gr
		e3 = kW
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = aR
	eE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eE {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eE + 1
	if eE == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eE
	if eE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ar:
	Gs = m.G5
	bz = m.Env.PyDict_New(m)
	a = m.M
	if bz == 0 {
		eF = 0
		ca = eF
		cb = eF
		cc = 2009
		cd = Gs
		ce = h
		cf = i
		cg = eF
		ch = eF
		ci = eF
		goto e
	}
	rN = 0
	rO = m.G1
	Gt = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[27])))
	Gu = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[28])))
	Gv = m.Env.PyDict_SetItem(m, bz, Gt, Gu)
	a = m.M
	Gw = m.G5
	if Gv < rN {
		uP = Gw
		uQ = rN
		goto bf
	}
	eG = m.G1
	Gx = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[69])))
	Gy = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[2])))
	Gz = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[30])))
	GA = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[70])))
	GB = m.G5
	kX = 0
	l = Fn3147(m, eG+723988, kX, GA, b, Gz, Gy, Gx)
	a = m.M
	if l == kX {
		uP = GB
		uQ = kX
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = bz
	eH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = eH + 1
	if eH == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = eH
	if eH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
as:
	GC = m.G5
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS == 0 {
		hg = 0
		ca = hg
		cb = hg
		cc = 2022
		cd = GC
		ce = h
		cf = i
		cg = l
		ch = hg
		ci = hg
		goto e
	}
	rP = 0
	rQ = m.G1
	GD = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[32])))
	GE = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[33])))
	GF = m.Env.PyDict_SetItem(m, aS, GD, GE)
	a = m.M
	GG = m.G5
	if GF < rP {
		e0 = GG
		e1 = rP
		goto n
	}
	rR = 0
	rS = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[34])))
	GI = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[35])))
	GJ = m.Env.PyDict_SetItem(m, aS, GH, GI)
	a = m.M
	GK = m.G5
	if GJ < rR {
		e0 = GK
		e1 = rR
		goto n
	}
	rT = 0
	rU = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[36])))
	GM = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[35])))
	GN = m.Env.PyDict_SetItem(m, aS, GL, GM)
	a = m.M
	GO = m.G5
	if GN < rT {
		e0 = GO
		e1 = rT
		goto n
	}
	rV = 0
	rW = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[27])))
	GQ = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[28])))
	GR = m.Env.PyDict_SetItem(m, aS, GP, GQ)
	a = m.M
	GS = m.G5
	if GR < rV {
		e0 = GS
		e1 = rV
		goto n
	}
	eI = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[71])))
	GU = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[2])))
	GV = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[30])))
	GW = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[72])))
	kY = 0
	GX = m.G5
	s = Fn3147(m, eI+724004, kY, GW, b, GV, GU, GT)
	a = m.M
	if s == kY {
		e0 = GX
		e1 = kY
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = aS
	eJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eJ + 1
	if eJ == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eJ
	if eJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
at:
	GY = m.G5
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		kZ = 0
		ca = kZ
		cb = kZ
		cc = 2025
		cd = GY
		ce = h
		cf = i
		cg = l
		ch = s
		ci = kZ
		goto e
	}
	rX = 0
	rY = m.G1
	GZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[32])))
	G2 = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[33])))
	G3 = m.Env.PyDict_SetItem(m, aT, GZ, G2)
	a = m.M
	G4 = m.G5
	if G3 < rX {
		lz = G4
		lA = rX
		goto aa
	}
	rZ = 0
	r0 = m.G1
	G6 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[34])))
	G7 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[35])))
	G8 = m.Env.PyDict_SetItem(m, aT, G6, G7)
	a = m.M
	Ha = m.G5
	if G8 < rZ {
		lz = Ha
		lA = rZ
		goto aa
	}
	r1 = 0
	r2 = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[36])))
	Hc = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[35])))
	Hd = m.Env.PyDict_SetItem(m, aT, Hb, Hc)
	a = m.M
	He = m.G5
	if Hd < r1 {
		lz = He
		lA = r1
		goto aa
	}
	r3 = 0
	r4 = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[27])))
	Hg = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[28])))
	Hh = m.Env.PyDict_SetItem(m, aT, Hf, Hg)
	a = m.M
	Hi = m.G5
	if Hh < r3 {
		uK = r3
		uL = Hi
		goto bh
	}
	eK = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[73])))
	Hk = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[2])))
	Hl = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[30])))
	Hm = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[74])))
	Hn = m.G5
	k0 = 0
	U = Fn3147(m, eK+724020, k0, Hm, b, Hl, Hk, Hj)
	a = m.M
	if U == k0 {
		uK = k0
		uL = Hn
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = aT
	eL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eL {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eL + 1
	if eL == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eL
	if eL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
au:
	Ho = m.G5
	bA = m.Env.PyDict_New(m)
	a = m.M
	if bA == 0 {
		r5 = 0
		ca = r5
		cb = r5
		cc = 2028
		cd = Ho
		ce = h
		cf = i
		cg = l
		ch = s
		ci = U
		goto e
	}
	r6 = 0
	r7 = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[27])))
	Hq = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[28])))
	Hr = m.Env.PyDict_SetItem(m, bA, Hp, Hq)
	a = m.M
	Hs = m.G5
	if Hr < r6 {
		uI = Hs
		uJ = r6
		goto bi
	}
	eM = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[75])))
	Hu = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[2])))
	Hv = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[30])))
	Hw = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[76])))
	k1 = 0
	Hx = m.G5
	ac = Fn3147(m, eM+724036, k1, Hw, b, Hv, Hu, Ht)
	a = m.M
	if ac == k1 {
		uI = Hx
		uJ = k1
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = bA
	eN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eN + 1
	if eN == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eN
	if eN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
av:
	Hy = m.G5
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		ca = ac
		cb = 0
		cc = 2033
		cd = Hy
		ce = h
		cf = i
		cg = l
		ch = s
		ci = U
		goto e
	}
	r8 = 0
	r9 = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[27])))
	HA = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[28])))
	HB = m.Env.PyDict_SetItem(m, bB, Hz, HA)
	a = m.M
	HC = m.G5
	if HB < r8 {
		uF = r8
		uG = HC
		goto bj
	}
	eO = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[77])))
	HE = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[2])))
	HF = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[30])))
	HG = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[78])))
	HH = m.G5
	k2 = 0
	aq = Fn3147(m, eO+724052, k2, HG, b, HF, HE, HD)
	a = m.M
	if aq == k2 {
		uF = k2
		uG = HH
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = bB
	eP = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eP + 1
	if eP == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eP
	if eP != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aw:
	HI = m.G5
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		xX = ac
		xY = aq
		xZ = 2089
		x0 = HI
		x1 = 0
		x2 = h
		x3 = i
		x4 = l
		x5 = s
		x6 = U
		goto aM
	}
	sa = 0
	sb = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[27])))
	HK = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[28])))
	HL = m.Env.PyDict_SetItem(m, bC, HJ, HK)
	a = m.M
	HM = m.G5
	if !(sa <= HL) {
		k3 = 0
		uA = k3
		uB = k3
		uC = HM
		uD = k3
		uE = sa
		goto bk
	}
	eQ = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[79])))
	HO = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[2])))
	HP = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[30])))
	HQ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[40])))
	sc = 0
	HR = m.G5
	aU = Fn3147(m, eQ+724068, sc, HQ, b, HP, HO, HN)
	a = m.M
	if aU == 0 {
		k4 = 0
		uA = k4
		uB = k4
		uC = HR
		uD = sc
		uE = k4
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+76)) = bC
	eR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eR + 1
	if eR == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eR
	if eR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ax:
	HS = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[80])))
	HU = m.G5
	aV = Fn3143(m, HT)
	a = m.M
	if aV == 0 {
		hh = 0
		mq = ac
		mr = aq
		ms = 2094
		mt = HU
		mu = hh
		mv = aU
		mw = hh
		mx = hh
		my = hh
		mz = h
		mA = i
		mB = l
		mC = s
		mD = U
		goto T
	}
	HV = m.G5
	bh = 2097
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		sd = 0
		aX = sd
		aY = sd
		aZ = bh
		a0 = HV
		goto d
	}
	se = 0
	HW = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[81])))
	HY = m.Env.PyDict_SetItem(m, g, HX, h)
	a = m.M
	HZ = m.G5
	if HY < se {
		aX = g
		aY = se
		aZ = bh
		a0 = HZ
		goto d
	}
	sf = 0
	H0 = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[82])))
	H2 = m.Env.PyDict_SetItem(m, g, H1, i)
	a = m.M
	H3 = m.G5
	if H2 < sf {
		aX = g
		aY = sf
		aZ = bh
		a0 = H3
		goto d
	}
	sg = 0
	H4 = m.G1
	H5 = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[83])))
	H6 = m.Env.PyDict_SetItem(m, g, H5, l)
	a = m.M
	H7 = m.G5
	if H6 < sg {
		aX = g
		aY = sg
		aZ = bh
		a0 = H7
		goto d
	}
	sh = 0
	H8 = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[84])))
	Ia = m.Env.PyDict_SetItem(m, g, H9, s)
	a = m.M
	Ib = m.G5
	if Ia < sh {
		aX = g
		aY = sh
		aZ = bh
		a0 = Ib
		goto d
	}
	si = 0
	Ic = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[85])))
	Ie = m.Env.PyDict_SetItem(m, g, Id, U)
	a = m.M
	If = m.G5
	if Ie < si {
		aX = g
		aY = si
		aZ = bh
		a0 = If
		goto d
	}
	sj = 0
	Ig = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[86])))
	Ii = m.Env.PyDict_SetItem(m, g, Ih, ac)
	a = m.M
	Ij = m.G5
	if Ii < sj {
		aX = g
		aY = sj
		aZ = bh
		a0 = Ij
		goto d
	}
	sk = 0
	Ik = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[87])))
	Im = m.Env.PyDict_SetItem(m, g, Il, aq)
	a = m.M
	In = m.G5
	if Im < sk {
		aX = g
		aY = sk
		aZ = bh
		a0 = In
		goto d
	}
	k5 = 0
	Io = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[15])))
	Iq = m.Env.PyDict_SetItem(m, g, Ip, aU)
	a = m.M
	Ir = m.G5
	if Iq < k5 {
		aX = g
		aY = k5
		aZ = bh
		a0 = Ir
		goto d
	}
	Is = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[18])))
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	It = *(*int32)(unsafe.Add(a, uint32(k6)+4))
	sm = *(*int32)(unsafe.Add(a, uint32(It)+72))
	if sm == 0 {
		goto eH
	}
	Iu = m.T0[sm].(func(*base.Module, int32, int32) int32)(m, k6, sl)
	a = m.M
	bi = Iu
eI:
	Iw = m.G5
	if bi != 0 {
		goto eJ
	}
	aX = g
	aY = k5
	aZ = 2106
	a0 = Iw
	goto d
eH:
	Iv = m.Env.PyObject_GetAttr(m, k6, sl)
	a = m.M
	bi = Iv
	goto eI
eJ:
	sn = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	Ix = m.G9
	Iy = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[44])))
	if sn == Ix {
		goto eK
	}
	Iz = m.G33
	if sn != Iz {
		goto eL
	}
eK:
	IA = Fn3413(m, bi, so)
	a = m.M
	a9 = IA
eM:
	IC = m.G5
	if a9 != 0 {
		goto eN
	}
	bD = 0
	x8 = i
	x9 = bi
	ya = g
	yb = bD
	yc = bD
	yd = l
	ye = 2106
	yf = IC
	yg = bD
	yh = aU
	yi = bD
	yj = bD
	yk = bD
	yl = h
	ym = s
	yn = U
	yo = ac
	yp = aq
	yq = bD
	yr = bD
	ys = aV
	goto aK
eL:
	IB = m.Env.PyObject_GetItem(m, bi, so)
	a = m.M
	a9 = IB
	goto eM
eN:
	sp = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < sp {
		goto bR
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = sq
	if sq != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bR:
	ID = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[18])))
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	IE = *(*int32)(unsafe.Add(a, uint32(k7)+4))
	ss = *(*int32)(unsafe.Add(a, uint32(IE)+72))
	if ss == 0 {
		goto eO
	}
	IF = m.T0[ss].(func(*base.Module, int32, int32) int32)(m, k7, sr)
	a = m.M
	bj = IF
eP:
	IH = m.G5
	if bj != 0 {
		goto eQ
	}
	aX = g
	aY = a9
	aZ = 2107
	a0 = IH
	goto d
eO:
	IG = m.Env.PyObject_GetAttr(m, k7, sr)
	a = m.M
	bj = IG
	goto eP
eQ:
	st = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	II = m.G9
	IJ = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[88])))
	if st == II {
		goto eR
	}
	IK = m.G33
	if st != IK {
		goto eS
	}
eR:
	IL = Fn3413(m, bj, su)
	a = m.M
	bk = IL
eT:
	IN = m.G5
	if bk != 0 {
		goto eU
	}
	b4 = 0
	tW = bj
	tX = b4
	tY = b4
	tZ = 2107
	t0 = IN
	t1 = b4
	t2 = b4
	t3 = b4
	t4 = b4
	t5 = b4
	goto bn
eS:
	IM = m.Env.PyObject_GetItem(m, bj, su)
	a = m.M
	bk = IM
	goto eT
eU:
	sv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < sv {
		goto bS
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = sw
	if sw != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bS:
	IO = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[18])))
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	IP = *(*int32)(unsafe.Add(a, uint32(k8)+4))
	sy = *(*int32)(unsafe.Add(a, uint32(IP)+72))
	if sy == 0 {
		goto eV
	}
	IQ = m.T0[sy].(func(*base.Module, int32, int32) int32)(m, k8, sx)
	a = m.M
	bl = IQ
eW:
	IS = m.G5
	if bl != 0 {
		goto eX
	}
	sz = 0
	t7 = g
	t8 = a9
	t9 = 2108
	ua = IS
	ub = sz
	uc = sz
	ud = bk
	goto bm
eV:
	IR = m.Env.PyObject_GetAttr(m, k8, sx)
	a = m.M
	bl = IR
	goto eW
eX:
	sA = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	IT = m.G9
	IU = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[89])))
	if sA == IT {
		goto eY
	}
	IV = m.G33
	if sA != IV {
		goto eZ
	}
eY:
	IW = Fn3413(m, bl, sB)
	a = m.M
	b5 = IW
e0:
	IY = m.G5
	if b5 != 0 {
		goto e1
	}
	cR = 0
	tW = bl
	tX = cR
	tY = cR
	tZ = 2108
	t0 = IY
	t1 = cR
	t2 = cR
	t3 = cR
	t4 = cR
	t5 = bk
	goto bn
eZ:
	IX = m.Env.PyObject_GetItem(m, bl, sB)
	a = m.M
	b5 = IX
	goto e0
e1:
	sC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < sC {
		goto bT
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = sD
	if sD != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bT:
	IZ = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	I0 = m.G28
	if IZ == I0 {
		goto e2
	}
	sI = -2147483647
	sJ = c + 64 | 4
	cS = aV
	hi = 0
e3:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hi
	I1 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[90])))
	if b6 == 0 {
		sX = b5
		sY = g
		sZ = a9
		s0 = cS
		s1 = hi
		s2 = bk
		goto e4
	}
	sK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < sK {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = sK + 1
e5:
	hj = m.Env.PyObject_Vectorcall(m, cS, sJ, sI, b6)
	a = m.M
	Fn3129(m, hi)
	a = m.M
	sL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < sL {
		goto bU
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = sM
	if sM != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bU:
	sN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < sN {
		goto bV
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = sO
	if sO != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bV:
	sP = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < sP {
		goto bW
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = sQ
	if sQ != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bW:
	sR = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < sR {
		goto bX
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = sS
	if sS != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bX:
	sT = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < sT {
		goto bY
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = sU
	if sU != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bY:
	sV = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < sV {
		goto bZ
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = sW
	if sW != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bZ:
	if hj != 0 {
		goto e6
	}
	cT = 0
	sX = cT
	sY = cT
	sZ = cT
	s0 = cT
	s1 = cT
	s2 = cT
e4:
	b7 = 0
	I2 = m.G5
	h1 = sX
	h2 = sY
	h3 = ac
	h4 = b7
	h5 = sZ
	h6 = b7
	h7 = aq
	h8 = 2094
	h9 = d
	ia = e
	ib = I2
	ic = b7
	id = aU
	ie = b7
	ig = b7
	ih = b7
	ii = h
	ij = b7
	ik = s0
	il = s1
	im = i
	in = l
	io = s
	ip = U
	iq = s2
	goto Q
e2:
	k9 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	la = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	sE = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < sE {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(la))) = sE + 1
e7:
	sF = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < sF {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(k9))) = sF + 1
e8:
	sG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < sG {
		goto b0
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = sH
	if sH != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
b0:
	sI = 2
	sJ = c + 64
	cS = k9
	hi = la
	goto e3
e6:
	I3 = m.G5
	s3 = *(*int32)(unsafe.Add(a, uint32(I3)))
	if s3 <= 1073741823 {
		goto d8
	}
	hk = 0
	s4 = ac
	s5 = aq
	s6 = hj
	s7 = hk
	s8 = aU
	s9 = hk
	ta = hk
	tb = hk
	tc = h
	td = i
	te = l
	tf = s
	tg = U
	goto bH
d5:
	I8 = m.Env.PyObject_GetAttr(m, lb, tj)
	a = m.M
	aW = I8
	goto d6
d7:
	tm = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < tm {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = tm + 1
e9:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l1
	tn = m.G1
	Ja = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Ja
	Jb = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aW
	lc = 0
	hl = m.Env.PyObject_VectorcallMethod(m, Jb, c+64, int32(-2147483645), lc)
	a = m.M
	to = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < to {
		goto ay
	}
	ld = to + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ld
	if ld != 0 {
		tq = ld
		goto fa
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	tp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < tp {
		goto ay
	}
	tq = tp
fa:
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = tr
	if tr != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ay:
	Jc = m.G5
	if hl == 0 {
		at = 0
		y = e
		z = at
		A = at
		B = at
		C = c
		D = b
		E = d
		F = lc
		G = tl
		H = Jc
		I = at
		J = at
		K = at
		L = at
		N = at
		O = at
		P = at
		Q = at
		R = at
		S = at
		goto a
	}
	ts = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < ts {
		goto b1
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = tt
	if tt != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
b1:
	Jd = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[64])))
	Jf = m.G5
	bm = Fn3143(m, Je)
	a = m.M
	if bm == 0 {
		ax = lc
		ay = 2113
		az = Jf
		goto c
	}
	le = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Jg = m.G11
	if le != Jg {
		goto fb
	}
	tu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < tu {
		b8 = l1
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = tu + 1
	b8 = l1
	goto ac
fb:
	Jh = m.G25
	if le != Jh {
		goto fc
	}
	Ji = m.G25
	Jj = *(*int32)(unsafe.Add(a, uint32(Ji)+44))
	Jk = m.T0[Jj].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	hm = Jk
b2:
	Js = m.G5
	if hm != 0 {
		b8 = hm
		goto ac
	}
	cU = 0
	tC = cU
	tD = cU
	tE = cU
	tF = 2113
	tG = Js
	tH = cU
	tI = cU
	tJ = cU
	goto br
fc:
	Jl = m.G22
	if le == Jl {
		Jm = m.G22
		Jn = *(*int32)(unsafe.Add(a, uint32(Jm)+44))
		Jo = m.T0[Jn].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		hm = Jo
		goto b2
	}
	Jp = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[24])))
	Jr = m.Env.PyObject_Format(m, l1, Jq)
	a = m.M
	hm = Jr
	goto b2
dL:
	Jy = m.Env.PyObject_SetAttr(m, lu, tw, ba)
	a = m.M
	ty = Jy
	goto dM
dN:
	tz = m.G5
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	if 1073741823 < tA {
		dP = e
		dQ = bE
		dR = bF
		mI = tz
		dS = bG
		mJ = c
		gS = b
		dT = d
		dU = bH
		dV = ba
		dW = bI
		dX = bJ
		dY = bK
		dZ = bL
		d0 = bM
		d1 = bN
		d2 = bO
		d3 = bP
		d4 = bQ
		d5 = bR
		goto aD
	}
	tB = m.G5
	*(*int32)(unsafe.Add(a, uint32(tB))) = tA + 1
	dP = e
	dQ = bE
	dR = bF
	mI = tB
	dS = bG
	mJ = c
	gS = b
	dT = d
	dU = bH
	dV = ba
	dW = bI
	dX = bJ
	dY = bK
	dZ = bL
	d0 = bM
	d1 = bN
	d2 = bO
	d3 = bP
	d4 = bQ
	d5 = bR
	goto aD
dr:
	eU = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	tM = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < tM {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = tM + 1
fd:
	tN = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < tN {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = tN + 1
fe:
	lv = 2
	lw = c + 64
	tO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < tO {
		hn = lv
		b9 = eU
		eW = eV
		ho = lw
		goto ab
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = tP
	if tP != 0 {
		hn = lv
		b9 = eU
		eW = eV
		ho = lw
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	hn = lv
	b9 = eU
	eW = eV
	ho = lw
	goto ab
ds:
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = tV
	JK = m.G5
	if tV != 0 {
		av = 0
		y = e
		z = av
		A = av
		B = av
		C = c
		D = b
		E = d
		F = eY
		G = hp
		H = JK
		I = av
		J = av
		K = av
		L = av
		N = av
		O = av
		P = av
		Q = av
		R = av
		S = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	JL = m.G5
	ax = eY
	ay = hp
	az = JL
	goto c
}
func Fn3896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bL, sf, b, sg, sh, is, cS, si, sj, sk, sl, cT, dG, cj, it, iu int32
	var sm, cU, sn, iv, so, sp, sq, sr, ss, eH, iw, st, cV, su, ix, sv int32
	var sw, sx, sy, sz, eI, iy, sA, eJ, iz, sB, sC, eK, sD, sE, sF, sG int32
	var sH, iA, iB, iC, iD, sI, eL, iE, sJ, sK, sL, eM, iF, sM, sN, eN int32
	var sO, sP, sQ, sR, sS, iG, iH, iI, iJ, iK, dH, sT, sU, sV, sW, cW int32
	var dI, ck, iL, iM, sX, iN, sY, iO, sZ, s0, c, s1, iP, iQ, s2, s3 int32
	var s4, s5, iR, s6, iS, eO, s7, cX, s8, iT, iU, s9, eP, ta, cY, iV int32
	var iW, tb, tc, td, iX, am, iY, te, tf, eQ, eR, iZ, i0, eS, eT, eU int32
	var i1, i2, dJ, dK, i3, cZ, tg, n, i4, i5, eV, i6, i7, eW, eX, c0 int32
	var th, i8, ti, tj, tk, eY, tl, tm, tn, i9, to, tp, tq, ja, tr, c1 int32
	var eZ, ts, jb, e0, jc, jd, je, jf, c2, jg, e1, e2, e3, tt, tu, e4 int32
	var jh, tv, e5, tw, tx, ty, ji, tz, tA, tB, tC, tD, jj, tE, jk, tF int32
	var tG, jl, tH, jm, tI, tJ, tK, tL, tM, jn, tN, tO, tP, tQ, jo, tR int32
	var tS, tT, tU, tV, jp, jq, jr, v, tW, c3, js, jt, tX, tY, cl, ju int32
	var s, jv, jw, tZ, t0, dL, e6, jx, jy, jz, jA, c4, jB, jC, jD, t1 int32
	var jE, dM, jF, jG, e7, jH, jI, jJ, jK, i, t2, t3, e8, jL, jM, jN int32
	var t4, t5, t6, t7, e9, t8, t9, jO, ua, ub, dN, jP, fa, fb, fc, jQ int32
	var uc, ud, cm, jR, jS, fd, jT, jU, fe, jV, jW, jX, jY, ue, t, ff int32
	var cn, jZ, j0, uf, ug, j1, j2, j3, j4, uh, dO, j5, ui, c5, j6, uj int32
	var uk, an, a6, fg, j7, ul, um, a7, un, uo, co, up, uq, fh, fi, j8 int32
	var j9, ka, kb, c6, fj, kc, kd, ur, ke, kf, kg, kh, ki, w, us, ut int32
	var uu, uv, kj, kk, uw, ux, fk, cp, dP, kl, uy, uz, km, kn, ko, fl int32
	var uA, uB, kp, dQ, uC, uD, fm, uE, uF, kq, fn, dR, bM, uG, uH, cq int32
	var kr, ks, c7, kt, ku, kv, kw, C, kx, ky, kz, kA, fo, uI, uJ, cr int32
	var fp, kB, kC, fq, fr, fs, kD, kE, c8, dS, dT, uK, uL, kF, kG, ft int32
	var kH, kI, fu, g, uM, uN, fv, uO, uP, kJ, fw, kK, kL, c9, d, uQ int32
	var uR, fx, uS, uT, kM, fy, kN, kO, fz, uU, uV, fA, fB, uW, e, fC int32
	var kP, kQ, fD, fE, kR, kS, kT, kU, cs, kV, uX, uY, kW, D, kX, kY int32
	var k, fF, uZ, u0, fG, u1, u2, l, fH, kZ, k0, ao, bk, k1, a8, k2 int32
	var r, u, A, k3, p, k4, k5, k6, k7, bN, ap, E, k8, u3, u4, fI int32
	var fJ, k9, la, fK, fL, fM, lb, lc, dU, dV, ld, u5, u6, aq, dW, le int32
	var lf, fN, lg, lh, dX, li, lj, lk, u7, u8, u9, va, fO, vb, vc, vd int32
	var ve, h, ll, lm, ln, lo, vf, fP, vg, da, lp, lq, vh, vi, vj, fQ int32
	var fR, dY, vk, vl, fS, fT, lr, ls, fU, fV, fW, lt, lu, dZ, d0, db int32
	var vm, L, lv, lw, fX, lx, ly, dc, fY, lz, vn, vo, fZ, f0, f1, vp int32
	var vq, f2, vr, vs, dd, vt, vu, f3, f4, lA, lB, j, lC, lD, de, vv int32
	var f5, bO, vw, lE, f6, lF, f7, lG, vx, bP, bQ, bR, lH, vy, f8, vz int32
	var d1, lI, lJ, vA, vB, vC, lK, lL, lM, vD, f9, vE, vF, vG, vH, vI int32
	var vJ, vK, bl, ga, ct, lN, lO, cu, lP, lQ, gb, cv, lR, lS, cw, lT int32
	var lU, gc, vL, vM, gd, df, lV, lW, ge, gf, gg, lX, lY, bm, d2, d3 int32
	var vN, vO, lZ, l3, l4, l5, gh, l6, l7, gi, f, l8, l9, ma, mb, mc int32
	var md, me, mf, mg, mh, mi, vP, vQ, mj, mk, ml, mm, vR, vS, gj, gk int32
	var mn, mo, gl, gm, gn, mp, mq, d4, d5, mr, ms, vT, q, gp, mt, mu int32
	var mv, dg, mw, vU, vV, mx, my, mz, mA, mB, vW, vX, cx, gq, vY, vZ int32
	var mC, mD, mE, gr, v0, aM, gs, mF, mG, bS, v1, v2, mH, mI, v3, v4 int32
	var cy, dh, gt, mJ, mK, gu, v5, v6, gv, gw, mL, mM, gx, gy, gz, mN int32
	var mO, d6, d7, v7, v8, bn, v9, mP, mQ, gA, mR, mS, gB, gC, wa, wb int32
	var a9, gD, wc, wd, gE, gF, di, gG, mT, mU, we, wf, gH, dj, mV, mW int32
	var gI, gJ, mX, mY, bT, d8, d9, mZ, bo, m0, m1, m2, m3, m4, gK, gL int32
	var wg, wh, ba, gM, wi, wj, m5, wk, wl, gN, gO, m6, m7, m8, m9, na int32
	var dk, gP, nb, ea, cz, nc, nd, ne, nf, gQ, wm, wn, bb, gR, ng, wo int32
	var wp, dl, nh, gS, ni, nj, wq, wr, gT, dm, nk, nl, gU, gV, nm, nn int32
	var eb, bU, ec, no, cA, np, nq, nr, ns, nt, gW, nu, nv, nw, nx, ny int32
	var x, y, F, z, nz, cB, cC, nA, nB, nC, cD, nD, nE, cE, nF, nG int32
	var ar, nH, nI, nJ, nK, nL, ws, wt, bc, nM, wu, wv, ed, gX, nN, nO int32
	var nP, nQ, dn, gY, nR, nS, as, nT, nU, nV, nW, nX, nY, nZ, n0, n1 int32
	var ww, n2, do, wx, wy, bd, n3, wz, wA, n4, wB, wC, gZ, g0, n5, n6 int32
	var n7, n8, g1, dp, n9, oa, ee, g2, ob, oc, od, oe, g3, cF, g4, of int32
	var og, g5, wD, wE, aN, g6, wF, wG, oh, dq, g7, oi, oj, wH, wI, g8 int32
	var dr, ok, ol, g9, ha, om, on, ef, bV, eg, oo, cG, op, oq, or, os int32
	var aO, ot, ou, ov, ow, wJ, hb, wK, ox, cH, hc, oy, oz, cI, oA, oB int32
	var oC, oD, oE, oF, oG, oH, oI, oJ, hd, oK, oL, wL, wM, wN, he, ds int32
	var hf, hg, hh, hi, hj, hk, wO, wP, wQ, wR, oM, oN, oO, oP, oQ, oR int32
	var oS, oT, oU, oV, oW, oX, hl, oY, oZ, o0, o1, o2, o3, o4, o5, hm int32
	var eh, ei, hn, ho, bp, wS, ej, wT, wU, wV, wW, wX, o6, hp, o7, o8 int32
	var hq, o9, pa, pb, wY, aP, aQ, aR, aS, N, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, pc, pd, pe, ek, pf, pg, ph, hr, o, be int32
	var dt, wZ, hs, bW, w0, pi, ht, pj, hu, pk, w1, bX, G, H, pl, w2 int32
	var hv, w3, el, pm, pn, w4, w5, w6, po, pp, w7, hw, w8, em, pq, pr int32
	var w9, xa, xb, ps, pt, xc, xd, du, dv, pu, pv, hx, hy, pw, px, bY int32
	var bq, en, eo, py, dw, pz, pA, pB, pC, cJ, xe, xf, hz, dx, pD, pE int32
	var hA, hB, pF, pG, br, ep, eq, xg, bZ, pH, pI, pJ, pK, hC, pL, pM int32
	var pN, pO, er, pP, b0, xh, xi, es, hD, pQ, pR, pS, pT, cK, dy, pU int32
	var pV, xj, xk, pW, pX, hE, pY, pZ, p0, p1, bf, p2, xl, xm, cL, hF int32
	var p3, p4, p5, xn, xo, xp, xq, xr, xs, xt, xu, p6, p7, xv, b1, p8 int32
	var hG, p9, qa, qb, qc, hH, qd, qe, cM, qf, qg, qh, qi, qj, qk, ql int32
	var qm, qn, hI, qo, qp, et, qq, qr, qs, eu, qt, qu, qv, ev, qw, qx int32
	var qy, qz, xw, b2, bs, xx, qA, xy, xz, xA, xB, xC, hJ, qB, hK, qC int32
	var xD, qD, hL, qE, xE, xF, hM, qF, hN, qG, qH, hO, qI, qJ, qK, ew int32
	var qL, qM, qN, ex, qO, qP, qQ, qR, qS, qT, qU, qV, ey, qW, qX, qY int32
	var qZ, ez, dz, q0, q1, q2, q3, q4, xG, xH, cN, hP, q5, q6, q7, xI int32
	var xJ, xK, xL, xM, xN, xO, xP, q8, q9, xQ, b3, ra, rb, rc, rd, re int32
	var dA, eA, eB, at, hQ, hR, hS, hT, hU, O, au, av, hV, rf, cO, cP int32
	var rg, bg, bh, bi, hW, P, Q, R, S, T, U, rh, ri, rj, rk, rl int32
	var rm, rn, hX, hY, hZ, h0, h1, h2, h3, h4, bj, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, h5, h6, h7, h8 int32
	var h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ro int32
	var I, J, B, aw, K, a5, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, eC, rp, rq, rr, rs, rt, ru, eD, rv, rw, eE int32
	var rx, ry, rz, rA, rB, ip, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, rC, rD, eF, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, eG, rE, rF, rG, rH, rI int32
	var rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY int32
	var rZ, r0, r1, r2, r3, r4, r5, r6, r7, dB, dC int32
	var xR, xS, xT, xU, xV, iq, xW, ir, xX, xY, xZ, cQ, cR, x0, x1, x2 float64
	var r8, dD, x3, r9, dE, x4, sa, dF, x5, x6, x7, x8 float64
	var x9, ya, sb, sc, yb, yc, sd, se int64
	_, _ = wN, wR
	bL = 0
	sf = m.G0
	b = sf - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bL
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[93])))
	is = Fn3834(m, l1, sh)
	a = m.M
	if bL <= is {
		goto c7
	}
	rg = 812
c8:
	bg = bL
	bh = rg
	bi = 0
i:
	hW = 0
	P = bg
	Q = bh
	R = bi
	S = hW
	T = hW
	U = hW
c:
	rh = P
	ri = Q
	rj = R
	rk = S
	rl = T
	rm = U
	rn = 0
c9:
	hX = rh
	hY = ri
	hZ = rj
	h0 = rk
	h1 = rl
	h2 = rm
	h3 = rn
	h4 = 0
aU:
	bj = 0
	V = hX
	W = hY
	X = hZ
	Y = bj
	Z = h0
	aa = bj
	ab = h1
	ac = h2
	ad = h3
	ae = h4
	af = bj
	ag = bj
	ah = bj
	ai = bj
	aj = bj
	ak = bj
	al = bj
d:
	h5 = 0
	h6 = b
	h7 = V
	h8 = W
	h9 = X
	ia = Y
	ib = Z
	ic = aa
	id = ab
	ie = ac
	ig = ad
	ih = ae
	ii = af
	ij = ag
	ik = ah
	il = ai
	im = aj
	in = ak
	io = al
aV:
	ro = 0
	I = h5
	J = ro
	B = h6
	aw = h7
	K = ro
	a5 = h8
	ax = h9
	ay = ia
	az = ib
	aA = ic
	aB = id
	aC = ie
	aD = ig
	aE = ih
	aF = ii
	aG = ij
	aH = ik
	aI = il
	aJ = im
	aK = in
	aL = io
h:
	eC = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if eC == 0 {
		goto D
	}
	rp = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < rp {
		goto D
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = rq
	if rq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
D:
	if I == 0 {
		goto E
	}
	rr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < rr {
		goto E
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = rs
	if rs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	if J == 0 {
		goto F
	}
	rt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < rt {
		goto F
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ru
	if ru != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	eD = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if eD == 0 {
		goto G
	}
	rv = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < rv {
		goto G
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = rw
	if rw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
G:
	eE = *(*int32)(unsafe.Add(a, uint32(B)+36))
	if eE == 0 {
		goto H
	}
	rx = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < rx {
		goto H
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = ry
	if ry != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
H:
	if K == 0 {
		goto I
	}
	rz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < rz {
		goto I
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = rA
	if rA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	rB = m.G1
	Fn3701(m, rB+50540, a5, rB+2189)
	a = m.M
	ip = 0
	if ax == ip {
		eF = B
		b4 = aw
		b5 = ay
		b6 = az
		b7 = aA
		b8 = aB
		b9 = aC
		ca = aD
		cb = aE
		cc = aF
		cd = aG
		ce = aH
		cf = aI
		cg = aJ
		ch = aK
		ci = aL
		eG = ip
		goto J
	}
	bt = B
	bu = aw
	bv = ax
	bw = ay
	bx = az
	by = aA
	bz = aB
	bA = aC
	bB = aD
	bC = aE
	bD = aF
	bE = aG
	bF = aH
	bG = aI
	bH = aJ
	bI = aK
	bJ = aL
	bK = ip
n:
	rC = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < rC {
		eF = bt
		b4 = bu
		b5 = bw
		b6 = bx
		b7 = by
		b8 = bz
		b9 = bA
		ca = bB
		cb = bC
		cc = bD
		cd = bE
		ce = bF
		cf = bG
		cg = bH
		ch = bI
		ci = bJ
		eG = bK
		goto J
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = rD
	if rD != 0 {
		eF = bt
		b4 = bu
		b5 = bw
		b6 = bx
		b7 = by
		b8 = bz
		b9 = bA
		ca = bB
		cb = bC
		cc = bD
		cd = bE
		ce = bF
		cf = bG
		cg = bH
		ch = bI
		ci = bJ
		eG = bK
		goto J
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	eF = bt
	b4 = bu
	b5 = bw
	b6 = bx
	b7 = by
	b8 = bz
	b9 = bA
	ca = bB
	cb = bC
	cc = bD
	cd = bE
	ce = bF
	cf = bG
	cg = bH
	ch = bI
	ci = bJ
	eG = bK
J:
	if b4 == 0 {
		goto K
	}
	rE = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < rE {
		goto K
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = rF
	if rF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
K:
	if b6 == 0 {
		goto L
	}
	rG = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < rG {
		goto L
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = rH
	if rH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
L:
	if b8 == 0 {
		goto M
	}
	rI = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < rI {
		goto M
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = rJ
	if rJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
M:
	if b9 == 0 {
		goto N
	}
	rK = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < rK {
		goto N
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = rL
	if rL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
N:
	if ca == 0 {
		goto O
	}
	rM = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < rM {
		goto O
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = rN
	if rN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
O:
	if cb == 0 {
		goto P
	}
	rO = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < rO {
		goto P
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = rP
	if rP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
P:
	if cc == 0 {
		goto Q
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < rQ {
		goto Q
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = rR
	if rR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
Q:
	if b5 == 0 {
		goto R
	}
	rS = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < rS {
		goto R
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = rT
	if rT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
R:
	if b7 == 0 {
		goto S
	}
	rU = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < rU {
		goto S
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = rV
	if rV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
S:
	if cd == 0 {
		goto T
	}
	rW = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < rW {
		goto T
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = rX
	if rX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
T:
	if ce == 0 {
		goto U
	}
	rY = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < rY {
		goto U
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = rZ
	if rZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
U:
	if cf == 0 {
		goto V
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < r0 {
		goto V
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = r1
	if r1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
V:
	if cg == 0 {
		goto W
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < r2 {
		goto W
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = r3
	if r3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
W:
	if ch == 0 {
		goto X
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < r4 {
		goto X
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = r5
	if r5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
X:
	if ci == 0 {
		goto Y
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < r6 {
		goto Y
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = r7
	if r7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
Y:
	dB = eG
	dC = eF
u:
	m.G0 = dC + 48
	return dB
c7:
	if is == 0 {
		goto da
	}
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cS
	si = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = sj
	sk = m.G35
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	cT = Fn3687(m, sl, b+28, -2147483647)
	a = m.M
	Fn3674(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cS
	dG = 813
	if cT == cS {
		cO = dG
		cP = cS
		goto m
	}
	cj = 0
	Fn3734(m, cT, cj, cj, cj)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < it {
		cO = dG
		cP = cj
		goto m
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = iu
	if iu != 0 {
		cO = dG
		cP = cj
		goto m
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	bg = 0
	bh = dG
	bi = cj
	goto i
m:
	bg = 0
	bh = cO
	bi = cP
	goto i
da:
	sm = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[95])))
	sn = m.G5
	if cU == sn {
		goto aW
	}
	iv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	so = m.G22
	if iv != so {
		goto db
	}
	xR = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	xS = *(*float64)(unsafe.Add(a, uint32(cU)+8))
	if base.F64_le(xR, xS) == 0 {
		goto aX
	}
o:
	sA = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[95])))
	if l2 == eJ {
		goto dc
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	sB = m.G22
	if iz != sB {
		goto dd
	}
	xV = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	iq = xV
aY:
	iD = base.F64_eq(iq, float64(0))
de:
	if iD == 0 {
		goto df
	}
dc:
	sI = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[93])))
	iE = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < iE {
		dB = eL
		dC = b
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = iE + 1
	sJ = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[93])))
	dB = sK
	dC = b
	goto u
aZ:
	bg = 0
	bh = 814
	bi = rf
	goto i
a0:
	sX = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[96])))
	sY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(sY)+72))
	if iO == 0 {
		goto dg
	}
	sZ = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, l0, iN)
	a = m.M
	c = sZ
dh:
	if c != 0 {
		goto di
	}
	rg = 821
	goto c8
aX:
	st = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[97])))
	su = m.G5
	if cV == su {
		goto a1
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	sv = m.G22
	if ix != sv {
		goto dj
	}
	xT = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	xU = *(*float64)(unsafe.Add(a, uint32(cV)+8))
	if base.F64_ge(xT, xU) != 0 {
		goto o
	}
	goto a0
a2:
	iw = 0
	if eH < iw {
		rf = iw
		goto aZ
	}
	if eH != 0 {
		goto o
	}
	goto aX
aW:
	sr = m.Env.PyObject_RichCompare(m, l2, cU, int32(1))
	a = m.M
	ss = Fn3792(m, sr)
	a = m.M
	eH = ss
	goto a2
db:
	sp = m.G25
	if iv != sp {
		goto aW
	}
	if l2 == cU {
		goto o
	}
	sq = Fn3858(m, l2, cU)
	a = m.M
	eH = sq
	goto a2
a3:
	iy = 0
	if eI < iy {
		rf = iy
		goto aZ
	}
	if eI == 0 {
		goto a0
	}
	goto o
a1:
	sy = m.Env.PyObject_RichCompare(m, l2, cV, int32(5))
	a = m.M
	sz = Fn3792(m, sy)
	a = m.M
	eI = sz
	goto a3
dj:
	sw = m.G25
	if ix != sw {
		goto a1
	}
	if l2 == cV {
		goto o
	}
	sx = Fn3821(m, l2, cV)
	a = m.M
	eI = sx
	goto a3
df:
	sL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[97])))
	if l2 == eM {
		goto dk
	}
	iF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	sM = m.G22
	if iF != sM {
		goto dl
	}
	xW = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	ir = xW
a4:
	iJ = base.F64_eq(ir, float64(1))
dm:
	if iJ == 0 {
		goto dn
	}
dk:
	iK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iK {
		dB = l1
		dC = b
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = iK + 1
	dB = l1
	dC = b
	goto u
a5:
	iB = 0
	iC = Fn3792(m, iA)
	a = m.M
	if iB <= iC {
		iD = iC
		goto de
	}
	bg = 0
	bh = 815
	bi = iB
	goto i
do:
	sH = m.Env.PyObject_RichCompare(m, l2, eJ, int32(2))
	a = m.M
	iA = sH
	goto a5
dp:
	sE = m.G22
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+100))
	sG = m.T0[sF].(func(*base.Module, int32, int32, int32) int32)(m, eJ, l2, 2)
	a = m.M
	iA = sG
	goto a5
dd:
	sC = m.G25
	if iz != sC {
		goto do
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eK&1 != 0 {
		iq = float64(0)
		goto aY
	}
	if 15 < uint32(eK) {
		goto dp
	}
	sD = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	iq = base.F64_convert_i32_s(sD * (1 - eK&2))
	goto aY
dn:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dH
	sT = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = sU
	sV = m.G35
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	cW = Fn3687(m, sW, b+28, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dH
	dI = 819
	if cW == dH {
		cO = dI
		cP = dH
		goto m
	}
	ck = 0
	Fn3734(m, cW, ck, ck, ck)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < iL {
		cO = dI
		cP = ck
		goto m
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = iM
	if iM != 0 {
		cO = dI
		cP = ck
		goto m
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	bg = 0
	bh = dI
	bi = ck
	goto i
a6:
	iH = 0
	iI = Fn3792(m, iG)
	a = m.M
	if iH <= iI {
		iJ = iI
		goto dm
	}
	bg = 0
	bh = 817
	bi = iH
	goto i
dq:
	sS = m.Env.PyObject_RichCompare(m, l2, eM, int32(2))
	a = m.M
	iG = sS
	goto a6
dr:
	sP = m.G22
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)+100))
	sR = m.T0[sQ].(func(*base.Module, int32, int32, int32) int32)(m, eM, l2, 2)
	a = m.M
	iG = sR
	goto a6
dl:
	sN = m.G25
	if iF != sN {
		goto dq
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eN&1 != 0 {
		ir = float64(0)
		goto a4
	}
	if 15 < uint32(eN) {
		goto dr
	}
	sO = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ir = base.F64_convert_i32_s(sO * (1 - eN&2))
	goto a4
dg:
	s0 = m.Env.PyObject_GetAttr(m, l0, iN)
	a = m.M
	c = s0
	goto dh
di:
	s1 = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[99])))
	if l1 == iP {
		goto a7
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s2 = m.G25
	if iQ != s2 {
		goto ds
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s3&-6 != 8 {
		goto dt
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eO = base.B2i32(s4 == 1)
a8:
	if eO != 0 {
		goto a7
	}
dt:
	s7 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[100])))
	s8 = m.G5
	if cX != s8 {
		goto du
	}
dv:
	t2 = m.Env.PyObject_RichCompare(m, l2, cX, int32(4))
	a = m.M
	t3 = Fn3792(m, t2)
	a = m.M
	e8 = t3
dw:
	jL = 0
	if jL <= e8 {
		goto dx
	}
	au = 828
	av = jL
e:
	hV = 0
	P = hV
	Q = au
	R = c
	S = av
	T = hV
	U = hV
	goto c
Z:
	O = 0
	h5 = hQ
	h6 = b
	h7 = hR
	h8 = hS
	h9 = c
	ia = O
	ib = hT
	ic = O
	id = hU
	ie = O
	ig = O
	ih = O
	ii = O
	ij = O
	ik = O
	il = O
	im = O
	in = O
	io = O
	goto aV
a9:
	if ph == 0 {
		goto dy
	}
	hr = b + 28
	o = an
	be = a6
p:
	dt = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	wZ = *(*int32)(unsafe.Add(a, uint32(dt)+92))
	hs = wZ
dz:
	bW = *(*int32)(unsafe.Add(a, uint32(hs)))
	if bW == 0 {
		goto dA
	}
	w0 = m.G5
	if bW != w0 {
		goto dB
	}
dA:
	pi = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	if pi != 0 {
		hs = pi
		goto dz
	}
	ht = 0
	bX = ht
	G = ht
	H = ht
dC:
	pl = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[101])))
	hv = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[102])))
	w3 = *(*int32)(unsafe.Add(a, uint32(hv)+12))
	el = m.Env.X_PyDict_GetItem_KnownHash(m, w2, hv, w3)
	a = m.M
	if el == 0 {
		goto dD
	}
	pm = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < pm {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = pm + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = el
dF:
	pp = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[101])))
	hw = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[103])))
	w8 = *(*int32)(unsafe.Add(a, uint32(hw)+12))
	em = m.Env.X_PyDict_GetItem_KnownHash(m, w7, hw, w8)
	a = m.M
	if em == 0 {
		goto dG
	}
	pq = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < pq {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = pq + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = em
dI:
	pt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pt {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = pt + 1
dJ:
	xc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xd = m.G28
	if xc == xd {
		goto dK
	}
	bY = c
	bq = 0
	en = -2147483648
	eo = hr
aa:
	py = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = py
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq
	dw = Fn3687(m, bY, eo, en)
	a = m.M
	if bq == py {
		goto ab
	}
	pz = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < pz {
		goto ab
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = pA
	if pA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ab:
	pB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < pB {
		goto ba
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = pC
	if pC != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ba:
	if dw == 0 {
		goto j
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xe = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	xf = m.G28
	if xe == xf {
		goto dL
	}
	br = 0
	ep = -2147483647
	eq = hr
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = br
	xg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bZ = Fn3687(m, xg, eq, ep)
	a = m.M
	if br == 0 {
		goto ad
	}
	pH = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < pH {
		goto ad
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = pI
	if pI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ad:
	pJ = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < pJ {
		goto bb
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = pK
	if pK != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bb:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pL = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < pL {
		goto bc
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = pM
	if pM != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
bc:
	pN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pN
	if bZ == pN {
		goto j
	}
	pO = m.Env.PyNumber_TrueDivide(m, bZ, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pO
	er = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if pO == 0 {
		goto dM
	}
	if 1073741823 < er {
		goto bd
	}
	pP = er + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = pP
	if pP != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bd:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	xh = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	xi = m.G28
	if xh == xi {
		goto dN
	}
	cK = 0
	dy = b0
	pU = -2147483647
	pV = hr
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cK
	xj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = xj
	xk = Fn3687(m, dy, pV, pU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = xk
	if cK == 0 {
		goto ae
	}
	pW = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < pW {
		goto ae
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = pX
	if pX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ae:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pY = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < pY {
		goto be
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = pZ
	if pZ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	p0 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < p0 {
		goto bf
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = p1
	if p1 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bf:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bf == 0 {
		goto k
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	xl = m.G25
	xm = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[99])))
	if p2 != xl {
		goto dP
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if hF&1 == 0 {
		goto dQ
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < p3 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = p3 + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cL
	p8 = cL
dS:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	p9 = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < p9 {
		goto bg
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = qa
	if qa != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
bg:
	qb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qb
	qc = Fn3798(m, be, p8, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qc
	if qc == qb {
		goto j
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qd = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < qd {
		goto bh
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = qe
	if qe != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	qf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < qf {
		goto bi
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = qg
	if qg != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bi:
	qh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qh
	if G == qh {
		goto af
	}
	qi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qi {
		goto af
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qj
	if qj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	if bX == 0 {
		goto ag
	}
	qk = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < qk {
		goto ag
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ql
	if ql != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ag:
	if H == 0 {
		goto ah
	}
	qm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < qm {
		goto ah
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = qn
	if qn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ah:
	hI = 0
	qo = Fn3869(m, cM, l1)
	a = m.M
	if hI <= qo {
		goto dT
	}
	P = o
	Q = 844
	R = c
	S = cM
	T = w
	U = hI
	goto c
bj:
	pg = 0
	P = pg
	Q = 854
	R = c
	S = fu
	T = pg
	U = g
	goto c
v:
	pf = 0
	rh = pf
	ri = 855
	rj = c
	rk = ek
	rl = pf
	rm = g
	rn = d
	goto c9
bk:
	hX = 0
	hY = 857
	hZ = c
	h0 = fF
	h1 = k
	h2 = g
	h3 = d
	h4 = e
	goto aU
bl:
	V = 0
	W = 862
	X = c
	Y = aq
	Z = dX
	aa = ap
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = E
	ah = a8
	ai = A
	aj = u
	ak = r
	al = p
	goto d
f:
	pc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < pc {
		goto bm
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = pd
	if pd != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bm:
	pe = 0
	I = aP
	J = pe
	B = b
	aw = bL
	K = aQ
	a5 = aR
	ax = c
	ay = aS
	az = pe
	aA = a4
	aB = aT
	aC = aU
	aD = aV
	aE = aW
	aF = aX
	aG = a0
	aH = aY
	aI = a3
	aJ = a2
	aK = a1
	aL = aZ
	goto h
dU:
	kx = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < kx {
		goto bn
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ky
	if ky != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bn:
	kz = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kz {
		goto bo
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = kA
	if kA != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bo:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	uI = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	uJ = m.G28
	if uI == uJ {
		goto dV
	}
	c8 = 0
	dS = b + 28
	dT = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c7
	uK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	uL = Fn3687(m, uK, dS, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uL
	Fn3674(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	kF = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < kF {
		goto bp
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = kG
	if kG != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bp:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+36))
	kH = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < kH {
		goto bq
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = kI
	if kI != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
bq:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fu
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if g != 0 {
		goto dW
	}
	au = 853
	av = fu
	goto e
br:
	C = 0
	aP = kt
	aQ = ku
	aR = kv
	aS = C
	N = kw
	aT = C
	aU = C
	aV = C
	aW = C
	aX = C
	aY = C
	aZ = C
	a0 = C
	a1 = C
	a2 = C
	a3 = C
	a4 = C
	goto f
aj:
	ff = 0
	cn = Fn3827(m, l1, l2, ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cn
	jZ = 831
	if cn == ff {
		au = jZ
		av = ff
		goto e
	}
	j0 = 0
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[104])))
	j1 = Fn3890(m, cn, ug)
	a = m.M
	if j1 < j0 {
		au = jZ
		av = j0
		goto e
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < j2 {
		goto bs
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = j3
	if j3 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bs:
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j4
	if j1 == j4 {
		goto dX
	}
	uh = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[93])))
	j5 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if j5 <= 1073741823 {
		goto dY
	}
	an = dO
	a6 = dO
bt:
	fg = 835
	j7 = 0
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[103])))
	a7 = Fn3686(m, um)
	a = m.M
	if a7 != 0 {
		goto dZ
	}
	P = an
	Q = fg
	R = c
	S = a6
	T = j7
	U = 0
	goto c
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	cm = m.Env.PyObject_VectorcallMethod(m, ud, b+24, int32(-2147483645), int32(0))
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jR {
		goto bu
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = jS
	if jS != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bu:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jT = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < jT {
		goto bv
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = jU
	if jU != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
bv:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fe
	if cm == fe {
		au = jP
		av = fe
		goto e
	}
	jV = Fn3828(m, l1, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jV
	if jV != 0 {
		goto d1
	}
	jW = 0
	kt = jW
	ku = jW
	kv = 829
	kw = cm
	goto br
ak:
	jQ = 0
	hQ = fa
	hR = fb
	hS = fc
	hT = jQ
	hU = jQ
	goto Z
bw:
	jM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jM {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jM + 1
d2:
	jN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t4 = m.G22
	t5 = m.G1
	if jN != t4 {
		goto d3
	}
	x2 = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	dD = x2
w:
	ub = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), dD))
	a = m.M
	dN = ub
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dN
	jP = 829
	if dN != 0 {
		goto d0
	}
	fa = l0
	fb = bL
	fc = jP
	goto ak
bx:
	bg = 0
	bh = 825
	bi = c
	goto i
by:
	jv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jv {
		goto bz
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jw
	if jw != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bz:
	tZ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	t0 = m.G28
	if tZ == t0 {
		goto d5
	}
	c4 = am
	jB = b + 28
	jC = 0
	jD = -2147483647
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jC
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t1
	jE = Fn3687(m, c4, jB, jD)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dM == 0 {
		goto al
	}
	jF = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jF {
		goto al
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = jG
	if jG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jH = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < jH {
		goto bA
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = jI
	if jI != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jJ {
		goto bB
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jK
	if jK != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bB:
	i = 0
	if jE != 0 {
		bt = b
		bu = i
		bv = c
		bw = i
		bx = i
		by = i
		bz = i
		bA = i
		bB = i
		bC = i
		bD = i
		bE = i
		bF = i
		bG = i
		bH = i
		bI = i
		bJ = i
		bK = jE
		goto n
	}
	I = i
	J = i
	B = b
	aw = i
	K = i
	a5 = eX
	ax = c
	ay = i
	az = i
	aA = i
	aB = i
	aC = i
	aD = i
	aE = i
	aF = i
	aG = i
	aH = i
	aI = i
	aJ = i
	aK = i
	aL = i
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	goto by
am:
	ju = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ju {
		s = cl
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = ju + 1
	s = cl
	goto a
x:
	tY = m.G24
	cl = tY
	goto am
bC:
	tX = m.G23
	if jt < 0 {
		cl = tX
		goto am
	}
	goto x
an:
	if c3 == 0 {
		goto x
	}
	if c1&2 != 0 {
		goto d7
	}
	js = c3
d8:
	jt = js
	goto bC
b:
	tW = m.G24
	s = tW
	goto a
bD:
	v = 0
	I = am
	J = n
	B = b
	aw = jr
	K = v
	a5 = eX
	ax = c
	ay = v
	az = v
	aA = v
	aB = v
	aC = v
	aD = v
	aE = v
	aF = v
	aG = v
	aH = v
	aI = v
	aJ = v
	aK = v
	aL = v
	goto h
g:
	jp = 0
	jq = m.Env.PyObject_RichCompare(m, n, l2, jp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jq
	if jq != 0 {
		goto by
	}
	jr = jp
	goto bD
d9:
	tU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	tV = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c3 = tU - tV
	goto an
du:
	jo = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tR = m.G22
	if jo != tR {
		goto ea
	}
	x0 = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	x1 = *(*float64)(unsafe.Add(a, uint32(cX)+8))
	if base.F64_gt(x0, x1) != 0 {
		goto bw
	}
	goto aj
a7:
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iT
	iU = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[101])))
	eP = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[106])))
	ta = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	cY = m.Env.X_PyDict_GetItem_KnownHash(m, s9, eP, ta)
	a = m.M
	if cY == iT {
		goto eb
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < iV {
		am = cY
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = iV + 1
	am = cY
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iY {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iY + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	te = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tf = m.G28
	if te == tf {
		goto ed
	}
	dJ = b + 28
	dK = -2147483648
ao:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i3
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cZ
	tg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	n = Fn3687(m, tg, dJ, dK)
	a = m.M
	if cZ == i3 {
		goto ap
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < i4 {
		goto ap
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = i5
	if i5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	i6 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < i6 {
		goto bF
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = i7
	if i7 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bF:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eW
	eX = 825
	if n == eW {
		fa = am
		fb = eW
		fc = eX
		goto ak
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	th = m.G22
	if c0 != th {
		goto ee
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ti = m.G22
	if i8 != ti {
		goto ef
	}
	xY = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	xZ = *(*float64)(unsafe.Add(a, uint32(n)+8))
	tj = m.G23
	if base.F64_lt(xZ, xY) == 0 {
		goto b
	}
	s = tj
	goto a
ds:
	s5 = m.G22
	if iQ == s5 {
		xX = *(*float64)(unsafe.Add(a, uint32(l1)+8))
		eO = base.F64_eq(xX, float64(1))
		goto a8
	}
	iR = 0
	s6 = m.Env.PyObject_RichCompare(m, l1, iP, int32(2))
	a = m.M
	iS = Fn3792(m, s6)
	a = m.M
	if iR <= iS {
		eO = iS
		goto a8
	}
	au = 824
	av = iR
	goto e
eb:
	iW = m.Env.PyErr_Occurred(m)
	a = m.M
	if iW == 0 {
		goto eg
	}
	tb = m.G17
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	td = m.Env.PyErr_GivenExceptionMatches(m, iW, tc)
	a = m.M
	if td == 0 {
		goto bx
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eg:
	iX = Fn3704(m, eP)
	a = m.M
	if iX == 0 {
		goto bx
	}
	am = iX
	goto bE
ed:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < iZ {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = iZ + 1
eh:
	i0 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < i0 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = i0 + 1
ei:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eR
	eT = 1
	eU = b + 24
	i1 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < i1 {
		dJ = eU
		dK = eT
		goto ao
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = i2
	if i2 != 0 {
		dJ = eU
		dK = eT
		goto ao
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	dJ = eU
	dK = eT
	goto ao
ee:
	tq = m.G25
	if c0 != tq {
		goto ej
	}
	if n == l2 {
		goto b
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tr = m.G25
	if ja != tr {
		goto ek
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c1 != eZ {
		goto el
	}
	c2 = int32(uint32(c1) >> 3)
em:
	if c2 == 0 {
		goto x
	}
	if c2 == 1 {
		goto d9
	}
	jg = c2<<2 + 8
	e1 = l2 + jg
	e2 = n + jg
	e3 = c2
en:
	tt = *(*int32)(unsafe.Add(a, uint32(e2)))
	tu = *(*int32)(unsafe.Add(a, uint32(e1)))
	e4 = tt - tu
	if uint32(e3) < 2 {
		c3 = e4
		goto an
	}
	jh = -4
	if e4 == 0 {
		e1 = e1 + jh
		e2 = e2 + jh
		e3 = e3 + -1
		goto en
	}
	c3 = e4
	goto an
ef:
	tk = m.G25
	if i8 != tk {
		goto g
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(n)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 15 < uint32(eY) {
		goto eo
	}
	tl = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	tm = m.G23
	if base.F64_lt(cQ, base.F64_convert_i32_s(tl*(1-eY&3))) == 0 {
		goto b
	}
	s = tm
	goto a
eo:
	if uint64(base.I64_reinterpret_f64(cQ)<<1) < 18437736874454810624 {
		goto ep
	}
	tn = m.G23
	if base.F64_lt(cQ, float64(0)) == 0 {
		goto b
	}
	s = tn
	goto a
ep:
	i9 = eY & 3
	if base.F64_ge(cQ, float64(0)) == 0 {
		goto eq
	}
	if 1 < uint32(i9) {
		goto b
	}
	to = m.G23
	if base.F64_lt(cQ, float64(1.073741824e+09)) == 0 {
		goto g
	}
	s = to
	goto a
eq:
	tp = m.G23
	if i9 == 0 {
		s = tp
		goto a
	}
	if base.F64_gt(cQ, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
ej:
	tB = m.G11
	if c0 != tB {
		goto er
	}
	if n == l2 {
		goto b
	}
	tC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tD = m.G11
	if tC != tD {
		goto g
	}
	jj = m.Env.PyUnicode_Compare(m, n, l2)
	a = m.M
	if jj != -1 {
		goto bG
	}
	tE = m.Env.PyErr_Occurred(m)
	a = m.M
	if tE == 0 {
		goto bG
	}
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jk
	jr = jk
	goto bD
ek:
	tv = m.G22
	if ja != tv {
		goto g
	}
	cR = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 15 < uint32(e5) {
		goto es
	}
	tw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	tx = m.G23
	if base.F64_gt(cR, base.F64_convert_i32_s(tw*(1-e5&3))) != 0 {
		s = tx
		goto a
	}
	goto b
el:
	ts = m.G23
	jb = 3
	e0 = c1 & jb
	jc = eZ & jb
	if uint32(jc) < uint32(e0) {
		cl = ts
		goto am
	}
	if uint32(e0) < uint32(jc) {
		goto x
	}
	jd = 3
	je = int32(uint32(c1) >> (uint(jd) % 32))
	jf = (je - int32(uint32(eZ)>>(uint(jd)%32))) * (1 - e0)
	if jf != 0 {
		jt = jf
		goto bC
	}
	c2 = je
	goto em
es:
	if uint64(base.I64_reinterpret_f64(cR)<<1) < 18437736874454810624 {
		goto et
	}
	ty = m.G23
	if base.F64_gt(cR, float64(0)) == 0 {
		goto b
	}
	s = ty
	goto a
et:
	ji = e5 & 3
	if base.F64_ge(cR, float64(0)) == 0 {
		goto eu
	}
	tz = m.G23
	if 1 < uint32(ji) {
		s = tz
		goto a
	}
	if base.F64_lt(cR, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto g
eu:
	if ji == 0 {
		goto b
	}
	tA = m.G23
	if base.F64_gt(cR, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	s = tA
	goto a
er:
	tH = m.G10
	if c0 != tH {
		goto ev
	}
	if n == l2 {
		goto b
	}
	jm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tI = m.G10
	if jm != tI {
		goto ew
	}
	tJ = Fn3897(m, n, l2)
	a = m.M
	s = tJ
	goto a
bG:
	tF = m.G24
	tG = m.G23
	if jj < 0 {
		goto ex
	}
	jl = tF
ey:
	s = jl
	goto a
ex:
	jl = tG
	goto ey
ev:
	tM = m.G26
	if c0 != tM {
		goto g
	}
	if n == l2 {
		goto b
	}
	jn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tN = m.G26
	if jn != tN {
		goto ez
	}
	tO = Fn3899(m, n, l2)
	a = m.M
	s = tO
	goto a
ew:
	tK = m.G26
	if jm != tK {
		goto g
	}
	tL = Fn3898(m, n, l2)
	a = m.M
	s = tL
	goto a
ez:
	tP = m.G10
	if jn != tP {
		goto g
	}
	tQ = Fn3900(m, n, l2)
	a = m.M
	s = tQ
	goto a
ea:
	tS = m.G25
	if jo != tS {
		goto dv
	}
	if l2 == cX {
		goto aj
	}
	tT = Fn3870(m, l2, cX)
	a = m.M
	e8 = tT
	goto dw
d7:
	js = 0 - c3
	goto d8
d5:
	dL = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dL
	e6 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < jx {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = jx + 1
eA:
	jy = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < jy {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = jy + 1
eB:
	jz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jz {
		goto bH
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jA
	if jA != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bH:
	c4 = e6
	jB = b + 24
	jC = dL
	jD = 2
	goto d6
dx:
	if e8 == 0 {
		goto aj
	}
	goto bw
d3:
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[97])))
	t7 = m.G25
	if jN != t7 {
		goto eC
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e9&1 != 0 {
		dD = float64(0)
		goto w
	}
	if 15 < uint32(e9) {
		goto eD
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dD = base.F64_convert_i32_s(t8 * (1 - e9&2))
	goto w
eC:
	ua = m.Env.PyNumber_Subtract(m, t6, l2)
	a = m.M
	dN = ua
	goto d4
eD:
	r8 = m.Env.PyLong_AsDouble(m, l2)
	a = m.M
	if base.F64_ne(r8, float64(-1)) != 0 {
		dD = r8
		goto w
	}
	t9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if t9 == 0 {
		dD = float64(-1)
		goto w
	}
	jO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jO
	fa = l0
	fb = jO
	fc = 829
	goto ak
d1:
	jX = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jX {
		goto bI
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jY
	if jY != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bI:
	ue = *(*int32)(unsafe.Add(a, uint32(b)+36))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	bt = b
	bu = t
	bv = c
	bw = t
	bx = t
	by = t
	bz = t
	bA = t
	bB = t
	bC = t
	bD = t
	bE = t
	bF = t
	bG = t
	bH = t
	bI = t
	bJ = t
	bK = ue
	goto n
dX:
	uw = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[107])))
	if ux == 0 {
		goto bJ
	}
	fk = 0
	cp = Fn3827(m, l1, l2, fk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cp
	dP = 850
	if cp == fk {
		au = dP
		av = fk
		goto e
	}
	kl = 0
	uy = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[104])))
	km = Fn3891(m, cp, uz)
	a = m.M
	if km < kl {
		au = dP
		av = kl
		goto e
	}
	kn = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kn {
		goto bK
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ko
	if ko != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bK:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fl
	if km == fl {
		goto eE
	}
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[100])))
	kp = Fn3866(m, l2, uB)
	a = m.M
	if kp < 0 {
		au = dP
		av = fl
		goto e
	}
	if kp != 0 {
		goto bJ
	}
eE:
	dQ = 0
	uC = m.G44
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	Fn3734(m, uD, dQ, dQ, dQ)
	a = m.M
	bg = dQ
	bh = dP
	bi = c
	goto i
dY:
	*(*int32)(unsafe.Add(a, uint32(dO))) = j5 + 1
	ui = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[93])))
	j6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if !(j6 <= 1073741823) {
		an = c5
		a6 = c5
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = j6 + 1
	uj = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[93])))
	an = c5
	a6 = uk
	goto bt
dZ:
	un = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[97])))
	co = Fn3875(m, uo, l2, float64(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = co
	if co == 0 {
		hQ = a7
		hR = an
		hS = fg
		hT = a6
		hU = j7
		goto Z
	}
	up = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	uq = m.G28
	if up == uq {
		goto eF
	}
	c6 = a7
	fj = 0
	kc = b + 28
	kd = -2147483647
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = co
	ur = Fn3687(m, c6, kc, kd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ur
	Fn3674(m, fj)
	a = m.M
	ke = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ke {
		goto bL
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = kf
	if kf != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bL:
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kh {
		goto bM
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = ki
	if ki != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bM:
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if w != 0 {
		goto eH
	}
	P = an
	Q = fg
	R = c
	S = a6
	T = 0
	U = kg
	goto c
eF:
	fh = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	j8 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < j8 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = j8 + 1
eI:
	j9 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < j9 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = j9 + 1
eJ:
	ka = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ka {
		goto bN
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kb
	if kb != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bN:
	c6 = fh
	fj = fi
	kc = b + 24
	kd = 2
	goto eG
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	us = m.G23
	if w == us {
		goto bO
	}
	ut = m.G24
	if w == ut {
		goto bO
	}
	uu = m.G5
	if w != uu {
		goto eK
	}
bO:
	uv = m.G23
	ph = base.B2i32(w == uv)
	goto a9
eK:
	kj = 0
	kk = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if kj <= kk {
		ph = kk
		goto a9
	}
	P = an
	Q = 836
	R = c
	S = a6
	T = w
	U = kj
	goto c
bJ:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fm
	uE = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[108])))
	kq = Fn3686(m, uF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kq
	fn = 853
	if kq == fm {
		au = fn
		av = fm
		goto e
	}
	dR = 0
	bM = Fn3827(m, l1, l2, dR)
	a = m.M
	if bM == dR {
		au = fn
		av = dR
		goto e
	}
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[97])))
	cq = Fn3875(m, uH, l2, float64(1))
	a = m.M
	if cq == 0 {
		kr = 0
		hQ = bM
		hR = kr
		hS = fn
		hT = dR
		hU = kr
		goto Z
	}
	ks = 0
	c7 = Fn3827(m, bM, cq, ks)
	a = m.M
	if c7 != 0 {
		goto dU
	}
	kt = bM
	ku = ks
	kv = 853
	kw = cq
	goto br
dV:
	cr = *(*int32)(unsafe.Add(a, uint32(fo)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cr
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+8))
	kB = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < kB {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = kB + 1
eL:
	kC = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < kC {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = kC + 1
eM:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fp
	fr = 2
	fs = b + 24
	kD = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < kD {
		c8 = cr
		dS = fs
		dT = fr
		goto ai
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = kE
	if kE != 0 {
		c8 = cr
		dS = fs
		dT = fr
		goto ai
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
	c8 = cr
	dS = fs
	dT = fr
	goto ai
dW:
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[109])))
	fv = Fn3883(m, uN, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fv
	if fv == 0 {
		goto bj
	}
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[110])))
	kJ = Fn3689(m, uP, fv, float64(1.15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kJ
	if kJ == 0 {
		goto bj
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kK = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < kK {
		goto bP
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = kL
	if kL != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
bP:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c9
	d = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c9
	uQ = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[111])))
	fx = Fn3883(m, uR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fx
	if fx == c9 {
		ek = c9
		goto v
	}
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[112])))
	kM = Fn3689(m, uT, fx, float64(-0.0873))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kM
	if kM == 0 {
		ek = c9
		goto v
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+36))
	kN = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < kN {
		goto bQ
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = kO
	if kO != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
bQ:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fz
	uU = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[113])))
	fA = Fn3883(m, uV, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fA
	if fA == fz {
		ek = fz
		goto v
	}
	fB = 0
	uW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e = Fn3798(m, uW, fA, fB)
	a = m.M
	if e == fB {
		ek = fB
		goto v
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kP = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < kP {
		goto bR
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = kQ
	if kQ != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
bR:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	kR = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < kR {
		goto bS
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = kS
	if kS != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
bS:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kT
	kU = 856
	cs = Fn3827(m, l1, l2, kT)
	a = m.M
	if cs == 0 {
		kV = 0
		hX = kV
		hY = kU
		hZ = c
		h0 = fD
		h1 = kV
		h2 = g
		h3 = d
		h4 = e
		goto aU
	}
	uX = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[100])))
	kW = Fn3865(m, cs, uY, float64(0.5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kW
	if kW == 0 {
		D = 0
		I = D
		J = D
		B = b
		aw = D
		K = cs
		a5 = kU
		ax = c
		ay = D
		az = fD
		aA = D
		aB = D
		aC = g
		aD = d
		aE = e
		aF = D
		aG = D
		aH = D
		aI = D
		aJ = D
		aK = D
		aL = D
		goto h
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kX {
		goto bT
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kY
	if kY != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bT:
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fF
	uZ = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[114])))
	fG = Fn3887(m, u0, d, float64(4.2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fG
	if fG == fF {
		goto bk
	}
	u1 = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[115])))
	l = Fn3875(m, u2, fG, float64(0.92))
	a = m.M
	if l == 0 {
		goto bk
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	kZ = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < kZ {
		goto bU
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = k0
	if k0 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
bU:
	ao = b + 28
	bk = 0
	k1 = bk
	a8 = bk
	k2 = bk
	r = bk
	u = bk
	A = bk
	k3 = bk
	p = bk
	k4 = 1
eN:
	k5 = k1
	k6 = k2
	k7 = k3
eO:
	bN = k5
	ap = k7
	E = k6
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k8 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k8 + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	u3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u4 = m.G28
	if u3 == u4 {
		goto eQ
	}
	dU = -2147483648
	dV = ao
aq:
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ld
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u5
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aq = Fn3687(m, u6, dV, dU)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dW == ld {
		goto ar
	}
	le = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < le {
		goto ar
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = lf
	if lf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lg = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < lg {
		goto bW
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = lh
	if lh != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
bW:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dX
	if aq != 0 {
		goto eR
	}
	fZ = 861
	f0 = bN
	f1 = dX
bX:
	V = 0
	W = fZ
	X = c
	Y = f0
	Z = f1
	aa = ap
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = E
	ah = a8
	ai = A
	aj = u
	ak = r
	al = p
	goto d
eS:
	Fn3797(m, de, bQ, bP, bR)
	a = m.M
	V = 0
	W = 865
	X = c
	Y = h
	Z = dc
	aa = j
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = E
	ah = a8
	ai = A
	aj = u
	ak = r
	al = p
	goto d
l:
	Fn3674(m, bp)
	a = m.M
	wS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3674(m, wS)
	a = m.M
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ej
	wT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3674(m, wT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ej
	wU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3674(m, wU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ej
	wV = m.G53
	wW = *(*int32)(unsafe.Add(a, uint32(wV)))
	wX = Fn3803(m, de, wW)
	a = m.M
	if wX == ej {
		goto eS
	}
	o6 = m.G1
	Fn3701(m, o6+50540, 865, o6+2189)
	a = m.M
	Fn3796(m, de, b+36, b+40, b+44)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	o7 = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < o7 {
		goto bY
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = o8
	if o8 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	hq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	o9 = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < o9 {
		goto bZ
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = pa
	if pa != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
bZ:
	pb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pb
	wY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3674(m, wY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pb
	Fn3797(m, de, bQ, bP, bR)
	a = m.M
	k5 = h
	k6 = E
	k7 = j
	goto eO
as:
	V = 0
	W = hn
	X = c
	Y = h
	Z = ho
	aa = j
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = f
	ah = a8
	ai = A
	aj = u
	ak = r
	al = p
	goto d
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	mm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mm {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mm + 1
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	vR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vS = m.G28
	if vR == vS {
		goto eV
	}
	d4 = -2147483648
	d5 = ao
at:
	mr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ms
	vT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = Fn3687(m, vT, d5, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	Fn3674(m, ms)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mr
	gp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	mt = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < mt {
		goto b0
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = mu
	if mu != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
b0:
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mv
	if q != 0 {
		goto eW
	}
	hn = 871
	ho = mv
	goto as
eQ:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k9 = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < k9 {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = k9 + 1
eX:
	la = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < la {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = la + 1
eY:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fJ
	fL = 1
	fM = b + 24
	lb = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < lb {
		dU = fL
		dV = fM
		goto aq
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = lc
	if lc != 0 {
		dU = fL
		dV = fM
		goto aq
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
	dU = fL
	dV = fM
	goto aq
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f3
	if f3 != 0 {
		goto eZ
	}
	f4 = 0
	I = f4
	J = f4
	B = b
	aw = f4
	K = L
	a5 = fY
	ax = c
	ay = h
	az = dc
	aA = ap
	aB = k
	aC = g
	aD = d
	aE = e
	aF = l
	aG = E
	aH = a8
	aI = A
	aJ = u
	aK = r
	aL = p
	goto h
q:
	vu = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(0.5), dF))
	a = m.M
	f3 = vu
	goto b1
e0:
	vp = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[100])))
	vq = m.G25
	if lz != vq {
		goto e1
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if f2&1 == 0 {
		goto e2
	}
	dF = float64(0)
	goto q
eR:
	if bN == 0 {
		goto au
	}
	li = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < li {
		goto au
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = lj
	if lj != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
au:
	lk = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	u7 = m.G22
	u8 = m.G1
	if lk != u7 {
		goto e3
	}
	x3 = *(*float64)(unsafe.Add(a, uint32(aq)+8))
	dE = x3
y:
	ve = m.Env.PyFloat_FromDouble(m, base.F64_add(dE, float64(-0.5)))
	a = m.M
	h = ve
e4:
	if h == 0 {
		goto bl
	}
	ll = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ll {
		goto b2
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lm
	if lm != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
b2:
	ln = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ln
	lo = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[101])))
	fP = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[116])))
	vg = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	da = m.Env.X_PyDict_GetItem_KnownHash(m, vf, fP, vg)
	a = m.M
	if da == ln {
		goto e5
	}
	lp = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < lp {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = lp + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = da
	dY = da
e7:
	vk = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	vl = m.G28
	if vk != vl {
		dZ = -2147483647
		d0 = ao
		goto av
	}
	fS = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < lr {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = lr + 1
e8:
	ls = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < ls {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = ls + 1
e9:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fT
	fV = 2
	fW = b + 24
	lt = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < lt {
		dZ = fV
		d0 = fW
		goto av
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = lu
	if lu != 0 {
		dZ = fV
		d0 = fW
		goto av
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
	dZ = fV
	d0 = fW
av:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	db = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = db
	vm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	L = Fn3687(m, vm, d0, dZ)
	a = m.M
	if db == 0 {
		goto aw
	}
	lv = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < lv {
		goto aw
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = lw
	if lw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	lx = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < lx {
		goto b3
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = ly
	if ly != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
b3:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dc
	fY = 863
	if L == dc {
		fZ = fY
		f0 = h
		f1 = dc
		goto bX
	}
	lz = *(*int32)(unsafe.Add(a, uint32(L)+4))
	vn = m.G22
	vo = m.G1
	if lz != vn {
		goto e0
	}
	x4 = *(*float64)(unsafe.Add(a, uint32(L)+8))
	dF = x4
	goto q
e3:
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[100])))
	va = m.G25
	if lk != va {
		goto fa
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if fO&1 == 0 {
		goto fb
	}
	dE = float64(0)
	goto y
fc:
	dE = float64(-1)
	goto y
fa:
	vd = m.Env.PyNumber_InPlaceSubtract(m, aq, u9)
	a = m.M
	h = vd
	goto e4
fb:
	if !(15 < uint32(fO)) {
		vb = *(*int32)(unsafe.Add(a, uint32(aq)+12))
		dE = base.F64_convert_i32_s(vb * (1 - fO&2))
		goto y
	}
	r9 = m.Env.PyLong_AsDouble(m, aq)
	a = m.M
	if base.F64_ne(r9, float64(-1)) != 0 {
		dE = r9
		goto y
	}
	vc = m.Env.PyErr_Occurred(m)
	a = m.M
	if vc == 0 {
		goto fc
	}
	goto bl
e5:
	lq = m.Env.PyErr_Occurred(m)
	a = m.M
	if lq == 0 {
		goto b4
	}
	vh = m.G17
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	vj = m.Env.PyErr_GivenExceptionMatches(m, lq, vi)
	a = m.M
	if vj != 0 {
		goto fd
	}
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fQ
	V = fQ
	W = 863
	X = c
	Y = h
	Z = fQ
	aa = ap
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = E
	ah = a8
	ai = A
	aj = u
	ak = r
	al = p
	goto d
b4:
	fR = Fn3704(m, fP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fR
	if fR != 0 {
		dY = fR
		goto e7
	}
	fZ = 863
	f0 = h
	f1 = dX
	goto bX
fd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b4
e1:
	vt = m.Env.PyNumber_Subtract(m, vp, L)
	a = m.M
	f3 = vt
	goto b1
e2:
	if !(15 < uint32(f2)) {
		vr = *(*int32)(unsafe.Add(a, uint32(L)+12))
		dF = base.F64_convert_i32_s(vr * (1 - f2&2))
		goto q
	}
	sa = m.Env.PyLong_AsDouble(m, L)
	a = m.M
	if base.F64_ne(sa, float64(-1)) != 0 {
		dF = sa
		goto q
	}
	vs = m.Env.PyErr_Occurred(m)
	a = m.M
	if vs == 0 {
		dF = float64(-1)
		goto q
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dd
	I = dd
	J = dd
	B = b
	aw = dd
	K = L
	a5 = fY
	ax = c
	ay = h
	az = dd
	aA = ap
	aB = k
	aC = g
	aD = d
	aE = e
	aF = l
	aG = E
	aH = a8
	aI = A
	aJ = u
	aK = r
	aL = p
	goto h
eZ:
	lA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lA {
		goto b5
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lB
	if lB != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
b5:
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ap == 0 {
		goto ax
	}
	lC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lC {
		goto ax
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lD
	if lD != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	de = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	vv = *(*int32)(unsafe.Add(a, uint32(de)+92))
	f5 = vv
fe:
	bO = *(*int32)(unsafe.Add(a, uint32(f5)))
	if bO == 0 {
		goto ff
	}
	vw = m.G5
	if bO != vw {
		goto fg
	}
ff:
	lE = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	if lE != 0 {
		f5 = lE
		goto fe
	}
	f6 = 0
	bP = f6
	bQ = f6
	bR = f6
fh:
	lH = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[101])))
	f8 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[102])))
	vz = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	d1 = m.Env.X_PyDict_GetItem_KnownHash(m, vy, f8, vz)
	a = m.M
	if d1 == 0 {
		goto fi
	}
	lI = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < lI {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = lI + 1
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d1
fk:
	vD = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[117])))
	vE = m.G5
	if f9 == vE {
		goto fl
	}
	vF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	vG = m.G22
	if vF != vG {
		goto fm
	}
	x5 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	x6 = *(*float64)(unsafe.Add(a, uint32(f9)+8))
	vH = m.Env.PyFloat_FromDouble(m, base.F64_mul(x5, x6))
	a = m.M
	bl = vH
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	ga = 0
	if bl == ga {
		bp = ga
		goto l
	}
	ct = m.Env.PyNumber_TrueDivide(m, bl, j)
	a = m.M
	if ct == 0 {
		bp = ga
		goto l
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lN {
		goto b7
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lO
	if lO != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
b7:
	cu = Fn3798(m, ct, d, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cu
	if cu != 0 {
		goto fn
	}
	bp = ct
	goto l
fg:
	lF = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < lF {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = lF + 1
fo:
	f7 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < lG {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = lG + 1
fp:
	vx = m.Env.PyException_GetTraceback(m, bO)
	a = m.M
	bP = bO
	bQ = f7
	bR = vx
	goto fh
fi:
	lJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lJ == 0 {
		goto b8
	}
	vA = m.G17
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	vC = m.Env.PyErr_GivenExceptionMatches(m, lJ, vB)
	a = m.M
	if vC != 0 {
		goto fq
	}
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lK
	bp = lK
	goto l
b8:
	lL = Fn3704(m, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lL
	lM = 0
	if lL == lM {
		bp = lM
		goto l
	}
	goto fk
fq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b8
fl:
	vJ = m.G5
	vK = m.Env.PyNumber_Multiply(m, vJ, e)
	a = m.M
	bl = vK
	goto b6
fm:
	vI = Fn3829(m, f9, e, 0)
	a = m.M
	bl = vI
	goto b6
fn:
	lP = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < lP {
		goto b9
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = lQ
	if lQ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
b9:
	gb = 0
	cv = Fn3827(m, cu, h, gb)
	a = m.M
	if cv == gb {
		bp = gb
		goto l
	}
	lR = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lR {
		goto ca
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lS
	if lS != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ca:
	cw = Fn3798(m, cv, k, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cw
	if cw == 0 {
		bp = cv
		goto l
	}
	lT = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lT {
		goto cb
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = lU
	if lU != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
cb:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	vL = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	vM = m.G28
	if vL == vM {
		goto fr
	}
	bm = 0
	d2 = -2147483647
	d3 = ao
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bm
	vN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	vO = Fn3687(m, vN, d3, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = vO
	if bm == 0 {
		goto az
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lZ {
		goto az
	}
	l3 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = l3
	if l3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
az:
	l4 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < l4 {
		goto cc
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = l5
	if l5 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	gh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l6 = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < l6 {
		goto cd
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = l7
	if l7 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
cd:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gi
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if f == gi {
		bp = gi
		goto l
	}
	if E == 0 {
		goto aA
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < l8 {
		goto aA
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = l9
	if l9 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aA:
	ma = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ma
	if bQ == ma {
		goto aB
	}
	mb = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < mb {
		goto aB
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = mc
	if mc != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aB:
	if bP == 0 {
		goto aC
	}
	md = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < md {
		goto aC
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = me
	if me != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aC:
	if bR == 0 {
		goto aD
	}
	mf = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < mf {
		goto aD
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = mg
	if mg != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aD:
	mh = 0
	mi = 869
	vP = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[93])))
	mj = Fn3834(m, f, vQ)
	a = m.M
	if mj < mh {
		hn = mi
		ho = mh
		goto as
	}
	if mj != 0 {
		bN = h
		ap = j
		E = f
		goto bV
	}
	mk = 0
	ml = Fn3869(m, f, l1)
	a = m.M
	if ml < mk {
		hn = mi
		ho = mk
		goto as
	}
	if ml != 0 {
		bN = h
		ap = j
		E = f
		goto bV
	}
	goto eT
fr:
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	df = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	lV = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < lV {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = lV + 1
fs:
	lW = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < lW {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = lW + 1
ft:
	ge = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gd
	gf = 2
	gg = b + 24
	lX = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < lX {
		bm = df
		d2 = gf
		d3 = gg
		goto ay
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = lY
	if lY != 0 {
		bm = df
		d2 = gf
		d3 = gg
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
	bm = df
	d2 = gf
	d3 = gg
	goto ay
eV:
	gj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mn = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < mn {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = mn + 1
fu:
	mo = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < mo {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = mo + 1
fv:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gk
	gm = 1
	gn = b + 24
	mp = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < mp {
		d4 = gm
		d5 = gn
		goto at
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = mq
	if mq != 0 {
		d4 = gm
		d5 = gn
		goto at
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
	d4 = gm
	d5 = gn
	goto at
eW:
	Fn3674(m, a8)
	a = m.M
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dg
	mw = 875
	vU = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[118])))
	mx = Fn3891(m, j, vV)
	a = m.M
	if mx < dg {
		eh = mw
		ei = dg
		goto z
	}
	if mx == 0 {
		goto ce
	}
	my = 0
	mz = Fn3877(m, q, l)
	a = m.M
	if my <= mz {
		goto fw
	}
	mA = 0
	h5 = my
	h6 = b
	h7 = mA
	h8 = mw
	h9 = c
	ia = h
	ib = mA
	ic = j
	id = k
	ie = g
	ig = d
	ih = e
	ii = l
	ij = f
	ik = q
	il = A
	im = u
	in = r
	io = p
	goto aV
z:
	V = 0
	W = eh
	X = c
	Y = h
	Z = ei
	aa = j
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = f
	ah = q
	ai = A
	aj = u
	ak = r
	al = p
	goto d
cf:
	bt = b
	bu = 0
	bv = c
	bw = h
	bx = 0
	by = j
	bz = k
	bA = g
	bB = d
	bC = e
	bD = l
	bE = f
	bF = q
	bG = A
	bH = u
	bI = r
	bJ = p
	bK = f
	goto n
ce:
	if k4&1 == 0 {
		goto fx
	}
	vW = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[119])))
	cx = Fn3887(m, vX, d, float64(5.1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cx
	gq = 879
	if cx == 0 {
		eh = gq
		ei = dg
		goto z
	}
	vY = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[120])))
	mC = Fn3689(m, vZ, cx, float64(2.83))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mC
	if mC == 0 {
		eh = gq
		ei = dg
		goto z
	}
	mD = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < mD {
		goto cg
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = mE
	if mE != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cg:
	gr = 0
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aM = Fn3827(m, v0, g, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM
	if aM == gr {
		eh = gq
		ei = gr
		goto z
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b)+36))
	mF = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < mF {
		goto ch
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = mG
	if mG != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
ch:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS
	Fn3674(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bS
	v1 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[121])))
	mH = Fn3686(m, v2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mH
	mI = 880
	if mH == bS {
		hm = bS
		goto aE
	}
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[97])))
	cy = Fn3875(m, v4, l2, float64(1))
	a = m.M
	if cy == 0 {
		hm = bS
		goto aE
	}
	dh = m.Env.PyNumber_TrueDivide(m, l2, cy)
	a = m.M
	if dh != 0 {
		goto fy
	}
	gt = 0
	I = gt
	J = gt
	B = b
	aw = gt
	K = cy
	a5 = mI
	ax = c
	ay = h
	az = bS
	aA = j
	aB = k
	aC = g
	aD = d
	aE = e
	aF = l
	aG = f
	aH = q
	aI = aM
	aJ = u
	aK = r
	aL = p
	goto h
fw:
	if mz == 0 {
		goto ce
	}
	mB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mB {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = mB + 1
	goto cf
aE:
	V = 0
	W = mI
	X = c
	Y = h
	Z = hm
	aa = j
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = f
	ah = q
	ai = aM
	aj = u
	ak = r
	al = p
	goto d
ci:
	V = o3
	W = o4
	X = c
	Y = h
	Z = o5
	aa = j
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = f
	ah = q
	ai = aM
	aj = bn
	ak = r
	al = p
	goto d
cj:
	aP = 0
	aQ = o2
	aR = 881
	aS = h
	N = a9
	aT = k
	aU = g
	aV = d
	aW = e
	aX = l
	aY = q
	aZ = p
	a0 = f
	a1 = r
	a2 = bn
	a3 = aM
	a4 = j
	goto f
ck:
	V = oZ
	W = o0
	X = c
	Y = h
	Z = o1
	aa = j
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = f
	ah = q
	ai = aM
	aj = bn
	ak = bo
	al = p
	goto d
cl:
	oZ = 0
	o0 = gL
	o1 = oY
	goto ck
cm:
	hl = 0
	I = hl
	J = hl
	B = b
	aw = hl
	K = oV
	a5 = oW
	ax = c
	ay = h
	az = oX
	aA = j
	aB = k
	aC = g
	aD = d
	aE = e
	aF = l
	aG = f
	aH = q
	aI = aM
	aJ = bn
	aK = bo
	aL = p
	goto h
cn:
	oU = 0
	oZ = oU
	o0 = oT
	o1 = oU
	goto ck
co:
	oS = 0
	aP = oS
	aQ = oS
	aR = 888
	aS = h
	N = oR
	aT = k
	aU = g
	aV = d
	aW = e
	aX = l
	aY = q
	aZ = z
	a0 = f
	a1 = x
	a2 = y
	a3 = F
	a4 = j
	goto f
cp:
	oQ = 0
	I = oQ
	J = oQ
	B = b
	aw = oM
	K = oN
	a5 = oO
	ax = c
	ay = h
	az = oP
	aA = j
	aB = k
	aC = g
	aD = d
	aE = e
	aF = l
	aG = f
	aH = q
	aI = F
	aJ = y
	aK = x
	aL = z
	goto h
aF:
	*(*int32)(unsafe.Add(a, uint32(b))) = hg
	wO = m.G1
	wP = m.G43
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	wR = m.Env.PyErr_Format(m, wQ, wO+7274, b)
	a = m.M
	aP = 0
	aQ = hh
	aR = 889
	aS = h
	N = as
	aT = k
	aU = g
	aV = d
	aW = e
	aX = l
	aY = ar
	aZ = hi
	a0 = f
	a1 = hj
	a2 = hk
	a3 = F
	a4 = j
	goto f
aG:
	aP = cF
	aQ = hf
	aR = do
	aS = h
	N = as
	aT = k
	aU = g
	aV = d
	aW = e
	aX = l
	aY = ar
	aZ = z
	a0 = f
	a1 = x
	a2 = y
	a3 = F
	a4 = j
	goto f
aH:
	hf = 0
	goto aG
r:
	aP = 0
	aQ = ds
	aR = do
	aS = h
	N = as
	aT = k
	aU = g
	aV = d
	aW = e
	aX = l
	aY = ar
	aZ = z
	a0 = f
	a1 = x
	a2 = y
	a3 = F
	a4 = j
	goto f
cq:
	bt = b
	bu = 0
	bv = c
	bw = h
	bx = 0
	by = j
	bz = k
	bA = g
	bB = d
	bC = e
	bD = l
	bE = f
	bF = ar
	bG = F
	bH = y
	bI = x
	bJ = z
	bK = f
	goto n
fz:
	oL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = oL + 71620
	wL = m.G43
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	wN = m.Env.PyErr_Format(m, wM, oL+7274, b+16)
	a = m.M
	he = 0
	V = he
	W = 888
	X = c
	Y = h
	Z = he
	aa = j
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = f
	ah = q
	ai = he
	aj = u
	ak = r
	al = p
	goto d
cr:
	nz = 0
	cB = Fn3827(m, j, j, nz)
	a = m.M
	if cB != 0 {
		goto fA
	}
	nY = 0
	nZ = 888
	n0 = nz
	n1 = q
fB:
	V = nY
	W = nZ
	X = c
	Y = h
	Z = n0
	aa = j
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = f
	ah = n1
	ai = F
	aj = y
	ak = x
	al = z
	goto d
fx:
	if A == 0 {
		goto fz
	}
	x = r
	y = u
	F = A
	z = p
	goto cr
fy:
	mJ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < mJ {
		goto cs
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = mK
	if mK != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cs:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v5 = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	v6 = m.G28
	if v5 != v6 {
		d6 = -2147483647
		d7 = ao
		goto aI
	}
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(gu)+8))
	mL = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < mL {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = mL + 1
fC:
	mM = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < mM {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = mM + 1
fD:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gw
	gy = 2
	gz = b + 24
	mN = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < mN {
		d6 = gy
		d7 = gz
		goto aI
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = mO
	if mO != 0 {
		d6 = gy
		d7 = gz
		goto aI
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
	d6 = gy
	d7 = gz
aI:
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dh
	v8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bn = Fn3687(m, v8, d7, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bn
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3674(m, v9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	mP = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < mP {
		goto ct
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = mQ
	if mQ != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
ct:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mR = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < mR {
		goto cu
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = mS
	if mS != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
cu:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gB
	if bn == gB {
		hm = gB
		goto aE
	}
	Fn3674(m, u)
	a = m.M
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gC
	wa = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[102])))
	a9 = Fn3686(m, wb)
	a = m.M
	if a9 == 0 {
		o3 = 0
		o4 = 881
		o5 = gC
		goto ci
	}
	gD = 0
	wc = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[99])))
	gE = Fn3838(m, l1, wd, 1, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gE
	if gE == gD {
		o2 = gD
		goto cj
	}
	gF = 0
	di = Fn3827(m, gE, l2, gF)
	a = m.M
	if di == gF {
		o2 = gF
		goto cj
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	mT = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < mT {
		goto cv
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = mU
	if mU != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	we = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	wf = m.G28
	if we == wf {
		goto fE
	}
	bT = a9
	d8 = -2147483647
	d9 = ao
aJ:
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mZ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = di
	bo = Fn3687(m, bT, d9, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bo
	Fn3674(m, mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	m0 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < m0 {
		goto cw
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = m1
	if m1 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
cw:
	m2 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < m2 {
		goto cx
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = m3
	if m3 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
cx:
	if bo != 0 {
		goto fF
	}
	m4 = 0
	o3 = m4
	o4 = 881
	o5 = m4
	goto ci
fE:
	gH = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gH
	dj = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	mV = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < mV {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(gH))) = mV + 1
fG:
	mW = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < mW {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = mW + 1
fH:
	gI = 2
	gJ = b + 24
	mX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < mX {
		bT = dj
		d8 = gI
		d9 = gJ
		goto aJ
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = mY
	if mY != 0 {
		bT = dj
		d8 = gI
		d9 = gJ
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	bT = dj
	d8 = gI
	d9 = gJ
	goto aJ
fF:
	Fn3674(m, r)
	a = m.M
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gK
	gL = 882
	wg = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[122])))
	ba = Fn3686(m, wh)
	a = m.M
	if ba == gK {
		oY = gK
		goto cl
	}
	gM = 0
	wi = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[99])))
	m5 = Fn3838(m, bo, wj, 1, gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = m5
	if m5 == gM {
		oV = ba
		oW = gL
		oX = gM
		goto cm
	}
	wk = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	wl = m.G28
	if wk == wl {
		goto fI
	}
	na = -2147483647
	dk = ba
	gP = 0
	nb = ao
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gP
	ea = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ea
	cz = Fn3687(m, dk, nb, na)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cz
	Fn3674(m, gP)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < nc {
		goto cy
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = nd
	if nd != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ne = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ne {
		goto cz
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = nf
	if nf != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
cz:
	if cz == 0 {
		oT = gL
		goto cn
	}
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gQ
	wm = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[122])))
	bb = Fn3686(m, wn)
	a = m.M
	if bb == gQ {
		oY = gQ
		goto cl
	}
	gR = Fn3828(m, l1, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gR
	if gR != 0 {
		goto fK
	}
	nh = 0
fL:
	aP = 0
	aQ = nh
	aR = 882
	aS = h
	N = bb
	aT = k
	aU = g
	aV = d
	aW = e
	aX = l
	aY = q
	aZ = p
	a0 = f
	a1 = bo
	a2 = bn
	a3 = aM
	a4 = j
	goto f
fI:
	gN = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	m6 = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < m6 {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(gO))) = m6 + 1
fM:
	m7 = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < m7 {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(gN))) = m7 + 1
fN:
	m8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < m8 {
		goto cA
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = m9
	if m9 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
cA:
	na = 2
	dk = gN
	gP = gO
	nb = b + 24
	goto fJ
fO:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ni = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < ni {
		goto cB
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = nj
	if nj != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	wq = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	wr = m.G28
	if wq == wr {
		goto fP
	}
	eb = -2147483647
	bU = bb
	ec = ao
aK:
	no = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = no
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dl
	cA = Fn3687(m, bU, ec, eb)
	a = m.M
	Fn3674(m, no)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	np = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < np {
		goto cC
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = nq
	if nq != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
cC:
	nr = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < nr {
		goto cD
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ns
	if ns != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cD:
	nt = 882
	if cA == 0 {
		oT = nt
		goto cn
	}
	gW = 0
	nu = Fn3798(m, cz, cA, gW)
	a = m.M
	if nu == gW {
		oV = cA
		oW = nt
		oX = gW
		goto cm
	}
	nv = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < nv {
		goto cE
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = nw
	if nw != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	nx = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < nx {
		goto cF
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = ny
	if ny != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cF:
	Fn3674(m, p)
	a = m.M
	x = bo
	y = bn
	F = aM
	z = nu
	goto cr
fK:
	ng = 0
	wo = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[99])))
	dl = Fn3838(m, gR, wp, 1, ng)
	a = m.M
	if dl != 0 {
		goto fO
	}
	nh = ng
	goto fL
fP:
	gT = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gT
	dm = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	nk = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < nk {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = nk + 1
fQ:
	nl = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < nl {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = nl + 1
fR:
	gU = 2
	gV = b + 24
	nm = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < nm {
		eb = gU
		bU = dm
		ec = gV
		goto aK
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = nn
	if nn != 0 {
		eb = gU
		bU = dm
		ec = gV
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	eb = gU
	bU = dm
	ec = gV
	goto aK
fS:
	ww = m.G1
	if z != 0 {
		goto fT
	}
	n2 = 0
	hg = ww + 45416
	hh = n2
	hi = n2
	hj = x
	hk = y
	goto aF
fA:
	cC = m.Env.PyNumber_TrueDivide(m, e, cB)
	a = m.M
	if cC == 0 {
		oR = cB
		goto co
	}
	nA = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < nA {
		goto cG
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = nB
	if nB != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cG:
	nC = 0
	cD = Fn3798(m, cC, d, nC)
	a = m.M
	if cD == 0 {
		oM = 0
		oN = cC
		oO = 888
		oP = nC
		goto cp
	}
	nD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < nD {
		goto cH
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = nE
	if nE != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cH:
	cE = m.Env.PyNumber_TrueDivide(m, F, cD)
	a = m.M
	if cE == 0 {
		oR = cD
		goto co
	}
	nF = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < nF {
		goto cI
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = nG
	if nG != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cI:
	ar = Fn3827(m, q, cE, 1)
	a = m.M
	if ar == 0 {
		nH = 0
		oM = nH
		oN = cE
		oO = 888
		oP = nH
		goto cp
	}
	nI = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < nI {
		goto cJ
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = nJ
	if nJ != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cJ:
	nK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nK {
		goto cK
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = nL
	if nL != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cK:
	ws = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[121])))
	bc = Fn3686(m, wt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc
	if bc != 0 {
		goto fU
	}
	nM = 0
	nW = nM
	nX = nM
fV:
	nY = nW
	nZ = 889
	n0 = nX
	n1 = ar
	goto fB
fU:
	wu = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	wv = m.G28
	if wu == wv {
		goto fW
	}
	dn = bc
	gY = 0
	nR = -2147483647
	nS = ao
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gY
	as = Fn3687(m, dn, nS, nR)
	a = m.M
	Fn3674(m, gY)
	a = m.M
	nT = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < nT {
		goto cL
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = nU
	if nU != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
cL:
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nV
	if as != 0 {
		goto fS
	}
	nW = 0
	nX = nV
	goto fV
fW:
	ed = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	nN = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < nN {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(gX))) = nN + 1
fY:
	nO = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < nO {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = nO + 1
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ed
	nP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nP {
		goto cM
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nQ
	if nQ != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cM:
	dn = ed
	gY = gX
	nR = 2
	nS = b + 24
	goto fX
fT:
	do = 889
	wx = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[122])))
	bd = Fn3686(m, wy)
	a = m.M
	if bd == 0 {
		ds = 0
		goto r
	}
	n3 = 0
	wz = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[99])))
	n4 = Fn3838(m, f, wA, 1, n3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n4
	if n4 == 0 {
		aP = bd
		aQ = n3
		aR = do
		aS = h
		N = as
		aT = k
		aU = g
		aV = d
		aW = e
		aX = l
		aY = ar
		aZ = z
		a0 = f
		a1 = x
		a2 = y
		a3 = F
		a4 = j
		goto f
	}
	wB = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	wC = m.G28
	if wB == wC {
		goto f0
	}
	g1 = 0
	dp = bd
	n9 = -2147483647
	oa = ao
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g1
	ee = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ee
	g2 = Fn3687(m, dp, oa, n9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g2
	Fn3674(m, g1)
	a = m.M
	ob = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < ob {
		goto cN
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = oc
	if oc != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	od = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < od {
		goto cO
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = oe
	if oe != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
cO:
	g3 = 0
	if g2 == g3 {
		ds = g3
		goto r
	}
	cF = Fn3828(m, z, g2)
	a = m.M
	if cF == 0 {
		ds = g3
		goto r
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	of = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < of {
		goto cP
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = og
	if og != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
cP:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g5
	wD = m.G1
	wE = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[122])))
	aN = Fn3686(m, wE)
	a = m.M
	if aN == g5 {
		goto aH
	}
	g6 = Fn3828(m, l1, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g6
	if g6 == 0 {
		hf = aN
		goto aG
	}
	wF = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[99])))
	oh = 0
	dq = Fn3838(m, g6, wG, 1, oh)
	a = m.M
	if dq == oh {
		hf = aN
		goto aG
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	oi = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < oi {
		goto cQ
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = oj
	if oj != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	wH = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	wI = m.G28
	if wH == wI {
		goto f2
	}
	ef = -2147483647
	bV = aN
	eg = ao
aL:
	oo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = oo
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dq
	cG = Fn3687(m, bV, eg, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cG
	Fn3674(m, oo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	op = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < op {
		goto cR
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = oq
	if oq != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
cR:
	or = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < or {
		goto cS
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = os
	if os != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cS:
	if cG == 0 {
		goto aH
	}
	aO = Fn3828(m, cF, cG)
	a = m.M
	if aO == 0 {
		goto aH
	}
	ot = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ot {
		goto cT
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ou
	if ou != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cT:
	ov = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ov {
		goto cU
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = ow
	if ow != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	wJ = m.G1
	if x != 0 {
		goto f3
	}
	hg = wJ + 41443
	hh = aO
	hi = z
	hj = 0
	hk = y
	goto aF
f0:
	gZ = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	n5 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < n5 {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = n5 + 1
f4:
	n6 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < n6 {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = n6 + 1
f5:
	n7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < n7 {
		goto cV
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = n8
	if n8 != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cV:
	g1 = g0
	dp = gZ
	n9 = 2
	oa = b + 24
	goto f1
f2:
	g8 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g8
	dr = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ok = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < ok {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = ok + 1
f6:
	ol = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < ol {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = ol + 1
f7:
	g9 = 2
	ha = b + 24
	om = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < om {
		ef = g9
		bV = dr
		eg = ha
		goto aL
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = on
	if on != 0 {
		ef = g9
		bV = dr
		eg = ha
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ef = g9
	bV = dr
	eg = ha
	goto aL
f3:
	hb = Fn3828(m, f, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hb
	if hb == 0 {
		ds = aO
		goto r
	}
	wK = m.G1
	if y == 0 {
		hg = wK + 33585
		hh = aO
		hi = z
		hj = x
		hk = 0
		goto aF
	}
	ox = 0
	cH = Fn3827(m, hb, y, ox)
	a = m.M
	if cH == 0 {
		aP = ox
		aQ = aO
		aR = do
		aS = h
		N = as
		aT = k
		aU = g
		aV = d
		aW = e
		aX = l
		aY = ar
		aZ = z
		a0 = f
		a1 = x
		a2 = y
		a3 = F
		a4 = j
		goto f
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oy = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < oy {
		goto cW
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = oz
	if oz != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
cW:
	cI = Fn3798(m, aO, cH, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cI
	if cI == 0 {
		aP = cH
		aQ = aO
		aR = do
		aS = h
		N = as
		aT = k
		aU = g
		aV = d
		aW = e
		aX = l
		aY = ar
		aZ = z
		a0 = f
		a1 = x
		a2 = y
		a3 = F
		a4 = j
		goto f
	}
	oA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < oA {
		goto cX
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = oB
	if oB != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cX:
	oC = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < oC {
		goto cY
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = oD
	if oD != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cY:
	oE = 0
	oF = Fn3877(m, as, cI)
	a = m.M
	if oF < oE {
		ds = oE
		goto r
	}
	oG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < oG {
		goto cZ
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = oH
	if oH != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cZ:
	oI = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < oI {
		goto c0
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = oJ
	if oJ != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
c0:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hd
	if oF == hd {
		k1 = h
		a8 = ar
		k2 = f
		r = x
		u = y
		A = F
		k3 = j
		p = z
		k4 = hd
		goto eN
	}
	oK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < oK {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = oK + 1
	goto cq
A:
	at = 0
	bt = b
	bu = dA
	bv = c
	bw = at
	bx = eA
	by = at
	bz = w
	bA = eB
	bB = at
	bC = at
	bD = at
	bE = at
	bF = at
	bG = at
	bH = at
	bI = at
	bJ = at
	bK = dA
	goto n
dy:
	rd = 0
	re = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < re {
		dA = an
		eA = a6
		eB = rd
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = re + 1
	dA = an
	eA = a6
	eB = rd
	goto A
dB:
	pj = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < pj {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = pj + 1
f8:
	hu = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < pk {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(hu))) = pk + 1
f9:
	w1 = m.Env.PyException_GetTraceback(m, bW)
	a = m.M
	bX = bW
	G = hu
	H = w1
	goto dC
dT:
	if qo == 0 {
		goto ga
	}
	q2 = 0
	q3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if q3 <= 1073741823 {
		goto gb
	}
	dA = o
	eA = cM
	eB = q2
	goto A
k:
	qs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qs
	eu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if eu == qs {
		goto aM
	}
	qt = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < qt {
		goto aM
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = qu
	if qu != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
aM:
	qv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = qv
	ev = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ev == qv {
		goto aN
	}
	qw = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < qw {
		goto aN
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = qx
	if qx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
aN:
	qy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qy
	qz = *(*int32)(unsafe.Add(a, uint32(dt)+88))
	xw = m.G35
	if qz == qy {
		goto B
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(qz)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(xw)))
	if b2 == bs {
		goto aO
	}
	xx = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	qA = *(*int32)(unsafe.Add(a, uint32(xx)+84))
	if qA&67108864 == 0 {
		goto gc
	}
	xy = Fn3795(m, b2, bs)
	a = m.M
	hM = xy
c1:
	if hM == 0 {
		goto B
	}
aO:
	qF = m.G1
	Fn3701(m, qF+50540, 840, qF+2189)
	a = m.M
	Fn3796(m, dt, b+36, b+44, b+40)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	qG = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < qG {
		goto c2
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = qH
	if qH != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	hO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qI = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < qI {
		goto c3
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = qJ
	if qJ != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
c3:
	qK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qK
	ew = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ew == qK {
		goto aP
	}
	qL = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < qL {
		goto aP
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = qM
	if qM != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
aP:
	qN = *(*int32)(unsafe.Add(a, uint32(dt)+92))
	ex = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = bX
	qO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = qO
	if ex == qO {
		goto aQ
	}
	qP = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < qP {
		goto aQ
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = qQ
	if qQ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
aQ:
	if G == 0 {
		goto aR
	}
	qR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qR {
		goto aR
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qS
	if qS != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aR:
	if H == 0 {
		goto p
	}
	qT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < qT {
		goto p
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = qU
	if qU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto p
dD:
	pn = m.Env.PyErr_Occurred(m)
	a = m.M
	if pn == 0 {
		goto gd
	}
	w4 = m.G17
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	w6 = m.Env.PyErr_GivenExceptionMatches(m, pn, w5)
	a = m.M
	if w6 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gd:
	po = Fn3704(m, hv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = po
	if po == 0 {
		goto k
	}
	goto dF
j:
	et = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if et == 0 {
		goto k
	}
	qq = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < qq {
		goto k
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = qr
	if qr != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
	goto k
dG:
	pr = m.Env.PyErr_Occurred(m)
	a = m.M
	if pr == 0 {
		goto c4
	}
	w9 = m.G17
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	xb = m.Env.PyErr_GivenExceptionMatches(m, pr, xa)
	a = m.M
	if xb != 0 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto j
c4:
	ps = Fn3704(m, hw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ps
	if ps == 0 {
		goto j
	}
	goto dI
ge:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c4
dK:
	du = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	pu = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < pu {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = pu + 1
gf:
	pv = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < pv {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = pv + 1
gg:
	hx = 1
	hy = b + 24
	pw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pw {
		bY = du
		bq = dv
		en = hx
		eo = hy
		goto aa
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = px
	if px != 0 {
		bY = du
		bq = dv
		en = hx
		eo = hy
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bY = du
	bq = dv
	en = hx
	eo = hy
	goto aa
dL:
	hz = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	pD = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < pD {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = pD + 1
gh:
	pE = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < pE {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(hz))) = pE + 1
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hz
	hA = 2
	hB = b + 24
	pF = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < pF {
		br = dx
		ep = hA
		eq = hB
		goto ac
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = pG
	if pG != 0 {
		br = dx
		ep = hA
		eq = hB
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	br = dx
	ep = hA
	eq = hB
	goto ac
dM:
	if 1073741823 < er {
		goto j
	}
	qp = er + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = qp
	if qp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	goto j
dN:
	es = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	pQ = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < pQ {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(hD))) = pQ + 1
gj:
	pR = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < pR {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = pR + 1
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = es
	pS = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < pS {
		goto c5
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = pT
	if pT != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
c5:
	cK = hD
	dy = es
	pU = 2
	pV = b + 24
	goto dO
s:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1
	if b1 == 0 {
		goto k
	}
	p8 = b1
	goto dS
gl:
	p6 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if p4 != 0 {
		goto gm
	}
	p7 = p6
gn:
	xv = m.Env.PyLong_FromLong(m, p7+1)
	a = m.M
	b1 = xv
	goto s
dP:
	xs = m.G22
	if p2 != xs {
		goto gp
	}
	x7 = *(*float64)(unsafe.Add(a, uint32(bf)+8))
	xt = m.Env.PyFloat_FromDouble(m, base.F64_add(x7, float64(1)))
	a = m.M
	b1 = xt
	goto s
dQ:
	p4 = hF & 2
	p5 = int32(uint32(hF) >> 3)
	if p5 == 1 {
		goto gl
	}
	if p5 != 2 {
		goto gq
	}
	x9 = int64(*(*uint32)(unsafe.Add(a, uint32(bf)+16)))
	ya = int64(*(*uint32)(unsafe.Add(a, uint32(bf)+12)))
	sb = x9<<30 | ya
	if p4 != 0 {
		goto gr
	}
	sc = sb
gs:
	xn = m.Env.PyLong_FromLongLong(m, sc+1)
	a = m.M
	b1 = xn
	goto s
gq:
	xo = m.G25
	xp = *(*int32)(unsafe.Add(a, uint32(xo)+48))
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	xr = m.T0[xq].(func(*base.Module, int32, int32) int32)(m, bf, cL)
	a = m.M
	b1 = xr
	goto s
gr:
	sc = 0 - sb
	goto gs
gp:
	xu = m.Env.PyNumber_Add(m, bf, cL)
	a = m.M
	b1 = xu
	goto s
gm:
	p7 = 0 - p6
	goto gn
B:
	qV = *(*int32)(unsafe.Add(a, uint32(dt)+92))
	ey = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = bX
	if ey == 0 {
		goto aS
	}
	qW = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < qW {
		goto aS
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = qX
	if qX != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
aS:
	if G == 0 {
		goto aT
	}
	qY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qY {
		goto aT
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qZ
	if qZ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aT:
	ez = 840
	dz = 0
	if H == dz {
		P = o
		Q = ez
		R = c
		S = be
		T = w
		U = dz
		goto c
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < q0 {
		P = o
		Q = ez
		R = c
		S = be
		T = w
		U = dz
		goto c
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = q1
	if q1 != 0 {
		P = o
		Q = ez
		R = c
		S = be
		T = w
		U = dz
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	P = o
	Q = ez
	R = c
	S = be
	T = w
	U = dz
	goto c
gc:
	xz = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	xA = *(*int32)(unsafe.Add(a, uint32(xz)+84))
	if -1 < xA {
		goto C
	}
	if -1 < qA {
		goto C
	}
	xB = *(*int32)(unsafe.Add(a, uint32(b2)+84))
	if xB&1073741824 == 0 {
		goto C
	}
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+87)))
	if xC&64 == 0 {
		goto C
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b2)+172))
	if hJ == 0 {
		goto gt
	}
	qB = *(*int32)(unsafe.Add(a, uint32(hJ)+8))
	if qB < 1 {
		goto B
	}
	hK = hJ + 16
	qC = qB
gu:
	xD = *(*int32)(unsafe.Add(a, uint32(hK)))
	if xD == bs {
		goto aO
	}
	qD = qC + -1
	if qD == 0 {
		goto B
	}
	hK = hK + 4
	qC = qD
	goto gu
C:
	xF = m.Env.PyErr_GivenExceptionMatches(m, b2, bs)
	a = m.M
	hM = xF
	goto c1
gt:
	hL = b2
gv:
	if hL == 0 {
		goto gw
	}
	qE = *(*int32)(unsafe.Add(a, uint32(hL)+128))
	if qE != bs {
		hL = qE
		goto gv
	}
	goto aO
gw:
	xE = m.G20
	hM = base.B2i32(bs == xE)
	goto c1
ga:
	q4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	xG = m.G25
	xH = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[99])))
	if q4 != xG {
		goto gx
	}
	hP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if hP&1 == 0 {
		goto gy
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < q5 {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = q5 + 1
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cN
	ra = cN
gA:
	rb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < rb {
		goto c6
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = rc
	if rc != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o = ra
	be = cM
	goto p
gb:
	*(*int32)(unsafe.Add(a, uint32(o))) = q3 + 1
	dA = o
	eA = cM
	eB = q2
	goto A
t:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b3
	if b3 != 0 {
		ra = b3
		goto gA
	}
	P = o
	Q = 846
	R = c
	S = cM
	T = w
	U = hI
	goto c
gB:
	q8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if q6 != 0 {
		goto gC
	}
	q9 = q8
gD:
	xQ = m.Env.PyLong_FromLong(m, q9+1)
	a = m.M
	b3 = xQ
	goto t
gx:
	xN = m.G22
	if q4 != xN {
		goto gE
	}
	x8 = *(*float64)(unsafe.Add(a, uint32(o)+8))
	xO = m.Env.PyFloat_FromDouble(m, base.F64_add(x8, float64(1)))
	a = m.M
	b3 = xO
	goto t
gy:
	q6 = hP & 2
	q7 = int32(uint32(hP) >> 3)
	if q7 == 1 {
		goto gB
	}
	if q7 != 2 {
		goto gF
	}
	yb = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	yc = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	sd = yb<<30 | yc
	if q6 != 0 {
		goto gG
	}
	se = sd
gH:
	xI = m.Env.PyLong_FromLongLong(m, se+1)
	a = m.M
	b3 = xI
	goto t
gF:
	xJ = m.G25
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)+48))
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	xM = m.T0[xL].(func(*base.Module, int32, int32) int32)(m, o, cN)
	a = m.M
	b3 = xM
	goto t
gG:
	se = 0 - sd
	goto gH
gE:
	xP = m.Env.PyNumber_InPlaceAdd(m, o, cN)
	a = m.M
	b3 = xP
	goto t
gC:
	q9 = 0 - q8
	goto gD
}
func Fn9245(m *base.Module) int32 {
	a := m.M
	var aC, sv, b, aD, gY, gZ, C, g0, sw, sx, sy, g1, g2, g3, g4, sz int32
	var dt, sA, aY, g5, g6, sB, sC, sD, g7, du, g8, ai, sE, g9, sF, ha int32
	var sG, sH, t, cj, hb, hc, hd, he, sI, dv, sJ, aZ, hf, hg, sK, sL int32
	var sM, hh, dw, aj, sN, hi, sO, hj, sP, sQ, aE, hk, hl, hm, sR, sS int32
	var sT, hn, ho, hp, hq, hr, hs, B, ak, ht, hu, sU, dx, sV, a0, hv int32
	var hw, sW, sX, sY, hx, J, sZ, hy, s0, hz, s1, s2, u, hA, ck, hB int32
	var hC, hD, hE, s3, dy, s4, a1, hF, hG, s5, s6, s7, hH, K, s8, hI int32
	var s9, hJ, ta, tb, dz, hK, hL, tc, td, te, tf, hM, hN, dA, hO, hP int32
	var hQ, hR, hS, al, cl, hT, hU, tg, dB, th, a2, hV, hW, ti, tj, tk int32
	var hX, dC, hY, am, L, hZ, h0, tl, dD, tm, a3, h1, h2, tn, to, tp int32
	var h3, dE, h4, aF, D, E, aG, tq, dF, T, tr, h5, a4, h6, cm, h7 int32
	var ts, an, ao, U, h8, tt, dG, tu, a5, h9, ia, tv, tw, tx, ib, dH int32
	var ic, cn, ty, id, tz, ie, tA, tB, dI, co, ig, ih, ii, ij, ik, il int32
	var im, in, io, ip, iq, dJ, ap, tC, tD, tE, tF, cp, ir, is, it, tG int32
	var dK, iu, tH, tI, iv, F, iw, tJ, dL, tK, a6, ix, iy, tL, tM, tN int32
	var iz, N, tO, iA, tP, iB, tQ, tR, cq, dM, iC, iD, tS, aq, tT, a7 int32
	var tU, tV, dN, tW, tX, tY, O, tZ, t0, t1, t2, t3, dO, iE, iF, iG int32
	var t4, a8, dP, iH, iI, iJ, iK, t5, dQ, t6, cr, iL, iM, t7, t8, t9 int32
	var iN, iO, a9, iP, ua, dR, ub, ba, iQ, iR, uc, ud, ue, iS, dS, bb int32
	var dT, uf, ug, dU, bc, iT, iU, dV, dW, dX, iV, iW, V, cs, ct, uh int32
	var ui, iX, iY, iZ, i0, i1, dY, i2, i3, i4, cu, i5, i6, i7, i8, uj int32
	var dZ, uk, bd, i9, ja, ul, um, un, jb, d0, jc, cv, uo, jd, up, je int32
	var uq, ur, d1, jf, d2, jg, jh, d3, us, ut, uu, ji, d4, jj, jk, jl int32
	var uv, d5, uw, be, jm, jn, ux, uy, uz, jo, d6, cw, jp, uA, uB, jq int32
	var uC, uD, uE, d7, d8, jr, js, bf, jt, ju, jv, jw, uF, d9, uG, bg int32
	var jx, jy, uH, uI, uJ, jz, ea, cx, jA, uK, uL, jB, uM, uN, uO, eb int32
	var ec, jC, jD, cy, jE, jF, jG, jH, uP, ed, uQ, bh, jI, jJ, uR, uS int32
	var uT, jK, ee, cz, jL, uU, uV, jM, uW, uX, uY, ef, eg, jN, jO, eh int32
	var jP, jQ, jR, jS, uZ, ei, u0, bi, jT, jU, u1, u2, u3, ej, ek, cA int32
	var jV, u4, u5, jW, u6, u7, u8, el, em, jX, jY, jZ, j0, j1, j2, j3 int32
	var u9, en, va, bj, j4, j5, vb, vc, vd, j6, eo, cB, j7, ve, vf, j8 int32
	var vg, vh, vi, ep, eq, j9, ka, vj, kb, kc, kd, cC, ke, kf, kg, kh int32
	var er, ki, cD, kj, cE, kk, cF, x, y, z, v, w, kl, vk, es, vl int32
	var bk, km, kn, vm, vn, vo, ko, et, kp, kq, vp, vq, vr, eu, kr, ks int32
	var kt, ku, vs, ev, vt, bl, kv, ew, kw, vu, vv, vw, kx, ex, ky, kz int32
	var vx, vy, vz, ey, kA, kB, kC, kD, vA, ez, vB, cG, kE, kF, kG, vC int32
	var vD, vE, kH, kI, kJ, vF, eA, vG, bm, kK, kL, vH, vI, vJ, kM, eB int32
	var kN, kO, vK, vL, vM, vN, eC, kP, kQ, eD, kR, kS, kT, kU, vO, eE int32
	var vP, cH, kV, kW, vQ, vR, vS, kX, kY, kZ, vT, eF, vU, bn, k0, k1 int32
	var vV, vW, vX, k2, eG, k3, k4, vY, vZ, v0, v1, eH, k5, k6, eI, k7 int32
	var k8, k9, la, v2, eJ, v3, cI, lb, lc, v4, v5, v6, ld, le, lf, v7 int32
	var eK, v8, bo, lg, lh, v9, wa, wb, li, eL, lj, lk, wc, wd, we, wf int32
	var eM, ll, lm, eN, ln, lo, lp, lq, wg, eO, wh, bp, lr, ls, wi, wj int32
	var wk, lt, eP, lu, lv, wl, wm, wn, eQ, lw, lx, ly, lz, wo, eR, wp int32
	var bq, lA, lB, lC, wq, wr, ws, lD, eS, lE, lF, wt, wu, wv, eT, lG int32
	var lH, lI, lJ, ww, eU, wx, br, lK, lL, lM, wy, wz, wA, lN, eV, lO int32
	var lP, wB, wC, wD, eW, lQ, lR, lS, lT, wE, eX, wF, bs, lU, lV, lW int32
	var wG, wH, wI, lX, eY, lY, lZ, wJ, wK, wL, eZ, l0, l1, l2, l3, wM int32
	var e0, wN, cJ, l4, l5, l6, wO, wP, wQ, l7, l8, l9, wR, e1, wS, bt int32
	var ma, mb, wT, wU, wV, mc, e2, md, me, wW, wX, wY, wZ, e3, mf, mg int32
	var e4, mh, mi, mj, mk, w0, e5, w1, bu, ml, mm, w2, w3, w4, mn, e6 int32
	var cK, w5, mo, w6, mp, w7, w8, e7, cL, e8, mq, mr, ms, mt, w9, e9 int32
	var xa, bv, mu, mv, xb, xc, xd, mw, fa, mx, my, xe, xf, xg, xh, fb int32
	var mz, mA, fc, mB, mC, fd, mD, xi, fe, xj, bw, mE, mF, xk, xl, xm int32
	var mG, ff, W, xn, xo, fg, aH, mH, mI, fh, fi, mJ, mK, ar, cM, cN int32
	var mL, xp, xq, cO, mM, mN, mO, mP, cP, cQ, xr, mQ, xs, fj, xt, bx int32
	var mR, mS, xu, xv, xw, mT, fk, by, mU, xx, xy, xz, xA, mV, mW, fl int32
	var mX, mY, mZ, m0, xB, fm, xC, bz, m1, m2, xD, xE, xF, m3, P, xG int32
	var xH, bA, bB, m4, m5, fn, fo, m6, m7, X, cR, as, cS, m8, xI, m9 int32
	var na, nb, nc, cT, Y, nd, ne, xJ, xK, xL, nf, ng, fp, nh, ni, cU int32
	var xM, xN, xO, fq, nj, xP, xQ, xR, xS, fr, nk, nl, nm, fs, nn, no int32
	var np, xT, xU, ft, nq, nr, xV, xW, xX, fu, ns, nt, nu, bC, xY, xZ int32
	var bD, x0, nv, x1, nw, x2, x3, fv, fw, nx, ny, nz, x4, nA, fx, x5 int32
	var nB, x6, x7, fy, fz, nC, nD, fA, x8, x9, ya, nE, fB, nF, nG, nH int32
	var yb, yc, fC, yd, ye, yf, yg, fD, nI, nJ, fE, nK, nL, cV, yh, yi int32
	var yj, yk, fF, yl, ym, yn, yo, yp, fG, nM, yq, aI, nN, yr, ys, yt int32
	var nO, nP, yu, nQ, yv, yw, yx, yy, yz, yA, yB, Z, fH, fI, yC, nR int32
	var yD, nS, yE, yF, fJ, nT, nU, fK, yG, yH, yI, nV, fL, nW, nX, bE int32
	var nY, yJ, yK, nZ, fM, yL, yM, bF, fN, yN, yO, aJ, fO, n0, n1, fP int32
	var fQ, fR, n2, n3, cW, bG, cX, yP, yQ, n4, n5, fS, n6, n7, fT, cY int32
	var n8, n9, cZ, yR, yS, bH, oa, yT, ob, yU, oc, yV, yW, fU, fV, od int32
	var oe, fW, yX, yY, fX, of, yZ, y0, y1, y2, fY, og, oh, fZ, oi, oj int32
	var y3, y4, aa, ok, y5, y6, y7, y8, ol, om, y9, c0, on, oo, op, oq int32
	var or, c1, za, zb, ab, zc, zd, f0, bI, os, ot, f1, f2, ou, ov, c2 int32
	var at, c3, c4, ze, zf, zg, ow, ox, zh, zi, zj, aK, oy, zk, zl, zm int32
	var zn, oz, oA, f3, oB, oC, c5, zo, zp, ac, aL, zq, oD, zr, oE, zs int32
	var zt, Q, oF, oG, zu, zv, f4, bJ, oH, oI, f5, f6, oJ, oK, au, c6 int32
	var c7, zw, zx, zy, G, zz, oL, oM, f7, zA, zB, zC, zD, oN, oO, oP int32
	var oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, f8, zE, zF int32
	var zG, aM, o3, zH, zI, zJ, zK, o4, o5, f9, o6, o7, bK, c8, zL, zM int32
	var ad, zN, o8, zO, o9, zP, zQ, ga, pa, pb, zR, zS, bL, gb, zT, zU int32
	var gc, bM, pc, pd, gd, ge, gf, pe, pf, bN, c9, da, zV, zW, zX, zY int32
	var pg, ph, gg, pi, pj, gh, A, db, zZ, z0, bO, gi, z1, pk, z2, pl int32
	var z3, z4, gj, gk, pm, pn, gl, z5, z6, z7, po, gm, pp, pq, z8, z9 int32
	var ae, pr, Aa, Ab, Ac, Ad, ps, pt, Ae, pu, dc, pv, pw, aN, Af, Ag int32
	var s, bP, Ah, px, Ai, py, Aj, Ak, H, pz, pA, pB, pC, pD, Al, Am int32
	var af, An, Ao, bQ, bR, pE, pF, gn, gp, pG, pH, dd, bS, av, de, pI int32
	var bT, pJ, pK, Ap, Aq, Ar, pL, As, At, pM, pN, pO, pP, aw, df, pQ int32
	var Au, Av, ag, Aw, pR, Ax, pS, Ay, Az, gq, pT, pU, dg, pV, pW, AA int32
	var AB, AC, gr, pX, pY, pZ, dh, p0, p1, di, AD, p2, AE, p3, AF, AG int32
	var R, p4, p5, p6, AH, AI, S, AJ, AK, aO, bU, p7, p8, gs, gt, p9 int32
	var qa, ax, dj, bV, dk, bW, qb, qc, gu, AL, AM, AN, qd, AO, AP, qe int32
	var qf, qg, qh, dl, qi, qj, qk, ql, qm, bX, bY, aP, bZ, dm, AQ, AR int32
	var ah, gv, AS, AT, gw, gx, qn, qo, qp, qq, gy, b0, qr, qs, AU, qt int32
	var qu, gz, AV, AW, AX, aQ, qv, AY, AZ, A0, A1, qw, qx, gA, qy, qz int32
	var dn, A2, A3, b1, gB, A4, qA, A5, qB, A6, A7, ay, gC, qC, qD, gD int32
	var A8, A9, qE, qF, qG, qH, gE, Ba, Bb, I, qI, qJ, Bc, Bd, b2, Be int32
	var Bf, Bg, qK, do, Bh, qL, qM, qN, qO, b3, qP, Bi, Bj, Bk, Bl, qQ int32
	var qR, qS, qT, gF, gG, qU, b4, b5, gH, gI, gJ, qV, qW, qX, qY, gK int32
	var qZ, q0, b6, b7, b8, b9, ca, q1, gL, q2, q3, gM, gN, gO, gP, q4 int32
	var q5, q6, Bm, Bn, Bo, g, h, q7, az, aA, q8, gQ, c, d, q9, ra int32
	var rb, aR, aS, aT, aU, rc, rd, re, rf, rg, rh, ri, aV, aW, aX, rj int32
	var rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz int32
	var rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP int32
	var gR, gS, gT, gU, rQ, rR, rS, rT, rU, rV, rW, dp, rX, rY, gV, gW int32
	var gX, rZ, r0, r1, r2, aB, i, j, e, f, k, l, n, o, p, q int32
	var r, dq, r3, r4, r5, r6, dr, r7, r8, ds, r9, sa, sb, sc, sd, cb int32
	var se, cc, cd, ce, cf, cg, ch, ci, sf, sg, sh, si, sj, sk, sl, sm int32
	var sn, so, sp, sq, sr, ss, st, su int32
	aC = 0
	sv = m.G0
	b = sv - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	gY = 510
	if aD != 0 {
		goto c9
	}
	gZ = 0
	rZ = aC
	r0 = gY
	r1 = gZ
	r2 = gZ
da:
	aB = 0
	i = rZ
	j = r0
	e = r1
	f = r2
	k = aB
	l = aB
	n = aB
	o = aB
	p = aB
	q = aB
	r = aB
c:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dq == 0 {
		goto p
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < r3 {
		goto p
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = r4
	if r4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r5 {
		goto q
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r6
	if r6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dr == 0 {
		goto r
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < r7 {
		goto r
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = r8
	if r8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
r:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ds == 0 {
		goto s
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < r9 {
		goto s
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = sa
	if sa != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
s:
	if e == 0 {
		goto t
	}
	sb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < sb {
		goto t
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = sc
	if sc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	sd = m.G1
	Fn9135(m, sd+14895, j, sd+2760)
	a = m.M
	cb = i
	se = 0
	cc = k
	cd = l
	ce = n
	cf = o
	cg = p
	ch = q
	ci = r
db:
	if ci == 0 {
		goto u
	}
	sf = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < sf {
		goto u
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = sg
	if sg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
u:
	if ch == 0 {
		goto v
	}
	sh = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < sh {
		goto v
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = si
	if si != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
v:
	if cg == 0 {
		goto w
	}
	sj = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < sj {
		goto w
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = sk
	if sk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
w:
	if cf == 0 {
		goto x
	}
	sl = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < sl {
		goto x
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = sm
	if sm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
x:
	if ce == 0 {
		goto y
	}
	sn = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < sn {
		goto y
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = so
	if so != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
y:
	if cd == 0 {
		goto z
	}
	sp = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < sp {
		goto z
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = sq
	if sq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
z:
	if cc == 0 {
		goto A
	}
	sr = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < sr {
		goto A
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ss
	if ss != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
A:
	if cb == 0 {
		goto B
	}
	st = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < st {
		goto B
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = su
	if su != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
B:
	m.G0 = b + 48
	return se
c9:
	C = 0
	g0 = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[123])))
	sx = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[124])))
	sy = m.Env.PyDict_SetItem(m, sw, sx, aD)
	a = m.M
	if sy < C {
		i = C
		j = gY
		e = C
		f = C
		k = C
		l = C
		n = C
		o = C
		p = C
		q = C
		r = C
		goto c
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g1 {
		goto Z
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = g2
	if g2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Z:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g3
	g4 = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[123])))
	dt = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[125])))
	sA = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, sz, dt, sA)
	a = m.M
	if aY == g3 {
		goto dc
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < g5 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = g5 + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	ai = aY
de:
	sE = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[126])))
	sF = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(sF)+72))
	if ha == 0 {
		goto df
	}
	sG = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, ai, g9)
	a = m.M
	t = sG
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	cj = 512
	if t != 0 {
		goto dh
	}
	rX = cj
	rY = 0
di:
	gV = rX
	gW = rY
	gX = 0
aa:
	rZ = 0
	r0 = gV
	r1 = gW
	r2 = gX
	goto da
dc:
	g6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g6 == 0 {
		goto ab
	}
	sB = m.G17
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	sD = m.Env.PyErr_GivenExceptionMatches(m, g6, sC)
	a = m.M
	if sD != 0 {
		goto dj
	}
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g7
	g8 = g7
dk:
	rX = 512
	rY = g8
	goto di
ab:
	du = Fn9137(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = du
	if du != 0 {
		ai = du
		goto de
	}
	g8 = 0
	goto dk
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
df:
	sH = m.Env.PyObject_GetAttr(m, ai, g9)
	a = m.M
	t = sH
	goto dg
dh:
	hb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hb {
		goto ac
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hc
	if hc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hd {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = hd + 1
dl:
	he = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[123])))
	dv = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[127])))
	sJ = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, sI, dv, sJ)
	a = m.M
	if aZ == 0 {
		goto dm
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hf {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hf + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aZ
	aj = aZ
do:
	sN = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[128])))
	sO = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(sO)+72))
	if hj == 0 {
		goto dp
	}
	sP = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, aj, hi)
	a = m.M
	aE = sP
dq:
	if aE == 0 {
		goto ad
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hk {
		goto ae
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hl
	if hl != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ae:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	sR = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	sT = m.Env.PyObject_VectorcallMethod(m, sS, b+12, int32(-2147483646), hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = sT
	hn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hn {
		goto af
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ho
	if ho != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	hp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hp {
		goto ag
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hq
	if hq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ag:
	hr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hr {
		goto ah
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hs
	if hs != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ah:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ak == B {
		i = B
		j = cj
		e = B
		f = B
		k = B
		l = B
		n = B
		o = B
		p = B
		q = B
		r = B
		goto c
	}
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ht
	hu = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[123])))
	dx = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[125])))
	sV = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, sU, dx, sV)
	a = m.M
	if a0 == ht {
		goto dr
	}
	hv = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hv {
		J = a0
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = hv + 1
	J = a0
ai:
	sZ = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[126])))
	s0 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(s0)+72))
	if hz == 0 {
		goto ds
	}
	s1 = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, J, hy)
	a = m.M
	u = s1
dt:
	hA = 0
	ck = 513
	if u != 0 {
		goto du
	}
	gR = hA
	gS = ck
	gT = J
	gU = 0
aj:
	rQ = 0
	rR = gR
	rS = gS
	rT = gT
	rU = gU
	rV = rQ
	rW = rQ
dv:
	dp = 0
	i = rR
	j = rS
	e = rT
	f = rU
	k = rV
	l = rW
	n = dp
	o = dp
	p = dp
	q = dp
	r = ak
	goto c
ad:
	gV = cj
	gW = 0
	gX = t
	goto aa
dm:
	hg = m.Env.PyErr_Occurred(m)
	a = m.M
	if hg == 0 {
		goto ak
	}
	sK = m.G17
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	sM = m.Env.PyErr_GivenExceptionMatches(m, hg, sL)
	a = m.M
	if sM != 0 {
		goto dw
	}
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hh
	gV = cj
	gW = hh
	gX = t
	goto aa
ak:
	dw = Fn9137(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dw
	if dw == 0 {
		goto ad
	}
	aj = dw
	goto do
dw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
dp:
	sQ = m.Env.PyObject_GetAttr(m, aj, hi)
	a = m.M
	aE = sQ
	goto dq
al:
	gR = 0
	gS = rN
	gT = rO
	gU = rP
	goto aj
am:
	rM = 0
	rN = 513
	rO = rM
	rP = rM
	goto al
dr:
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw == 0 {
		goto dx
	}
	sW = m.G17
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_GivenExceptionMatches(m, hw, sX)
	a = m.M
	if sY == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dx:
	hx = Fn9137(m, dx)
	a = m.M
	if hx == 0 {
		goto am
	}
	J = hx
	goto ai
ds:
	s2 = m.Env.PyObject_GetAttr(m, J, hy)
	a = m.M
	u = s2
	goto dt
du:
	hB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hB {
		goto an
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hC
	if hC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	hD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hD {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hD + 1
dy:
	hE = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[123])))
	dy = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[127])))
	s4 = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, s3, dy, s4)
	a = m.M
	if a1 == 0 {
		goto dz
	}
	hF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hF {
		K = a1
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = hF + 1
	K = a1
ao:
	s8 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[130])))
	s9 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(s9)+72))
	if hJ == 0 {
		goto dA
	}
	ta = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, K, hI)
	a = m.M
	dz = ta
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dz
	if dz != 0 {
		goto dC
	}
	gR = hA
	gS = ck
	gT = K
	gU = u
	goto aj
ap:
	rN = ck
	rO = 0
	rP = u
	goto al
dz:
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		goto dD
	}
	s5 = m.G17
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = m.Env.PyErr_GivenExceptionMatches(m, hG, s6)
	a = m.M
	if s7 == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	hH = Fn9137(m, dy)
	a = m.M
	if hH == 0 {
		goto ap
	}
	K = hH
	goto ao
dA:
	tb = m.Env.PyObject_GetAttr(m, K, hI)
	a = m.M
	dz = tb
	goto dB
dC:
	hK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hK {
		goto aq
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hL
	if hL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	tc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = tc
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	tf = m.Env.PyObject_VectorcallMethod(m, te, b+12, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = tf
	hM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hM {
		goto ar
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hN
	if hN != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hO = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < hO {
		goto as
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = hP
	if hP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
as:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hR {
		goto at
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hS
	if hS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	al = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if al == 0 {
		cl = 0
		rR = cl
		rS = ck
		rT = cl
		rU = cl
		rV = cl
		rW = hQ
		goto dv
	}
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hT
	hU = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[123])))
	dB = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[131])))
	th = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, tg, dB, th)
	a = m.M
	if a2 == hT {
		goto dE
	}
	hV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hV {
		L = a2
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = hV + 1
	L = a2
au:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hZ
	h0 = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[123])))
	dD = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[132])))
	tm = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, tl, dD, tm)
	a = m.M
	if a3 == hZ {
		goto dF
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < h1 {
		D = a3
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = h1 + 1
	D = a3
av:
	E = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	tq = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	dF = tq
dG:
	T = *(*int32)(unsafe.Add(a, uint32(dF)))
	if T == 0 {
		goto dH
	}
	tr = m.G5
	if T != tr {
		goto dI
	}
dH:
	h5 = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if h5 != 0 {
		dF = h5
		goto dG
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a4
	an = a4
	ao = a4
	U = a4
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	h8 = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[123])))
	dG = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[127])))
	tu = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, tt, dG, tu)
	a = m.M
	if a5 == 0 {
		goto dK
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < h9 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = h9 + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	cn = a5
dM:
	ty = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[133])))
	tz = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(tz)+72))
	if ie == 0 {
		goto dN
	}
	tA = m.T0[ie].(func(*base.Module, int32, int32) int32)(m, cn, id)
	a = m.M
	dI = tA
dO:
	co = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dI == 0 {
		dJ = co
		goto C
	}
	ig = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ig {
		goto aw
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ih
	if ih != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aw:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ii
	if ao == ii {
		goto D
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ij {
		goto D
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ik
	if ik != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
D:
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = il
	if an == il {
		goto E
	}
	im = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < im {
		goto E
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = in
	if in != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
E:
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = io
	if U == io {
		goto F
	}
	ip = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ip {
		goto F
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iq
	if iq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	F = dI
dP:
	iw = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[123])))
	dL = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[125])))
	tK = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, tJ, dL, tK)
	a = m.M
	if a6 == 0 {
		goto dQ
	}
	ix = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ix {
		N = a6
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ix + 1
	N = a6
ax:
	tO = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[134])))
	tP = *(*int32)(unsafe.Add(a, uint32(N)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(tP)+72))
	if iB == 0 {
		goto dR
	}
	tQ = m.T0[iB].(func(*base.Module, int32, int32) int32)(m, N, iA)
	a = m.M
	cq = tQ
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq
	dM = 522
	if cq != 0 {
		goto dT
	}
	aV = dM
	aW = 0
	aX = N
f:
	rj = 0
	rk = aV
	rl = aW
	rm = aX
dU:
	rn = 0
	ro = rj
	rp = rk
	rq = rl
	rr = rm
	rs = rn
	rt = rn
	ru = F
dV:
	rv = ro
	rw = rp
	rx = rq
	ry = rr
	rz = rs
	rA = rt
	rB = ru
	rC = D
dW:
	rD = rv
	rE = rw
	rF = rx
	rG = ry
	rH = rz
	rI = rA
	rJ = rB
	rK = rC
	rL = L
dX:
	i = rD
	j = rE
	e = rF
	f = rG
	k = rH
	l = rI
	n = rJ
	o = rK
	p = rL
	q = al
	r = ak
	goto c
dE:
	hW = m.Env.PyErr_Occurred(m)
	a = m.M
	if hW == 0 {
		goto ay
	}
	ti = m.G17
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	tk = m.Env.PyErr_GivenExceptionMatches(m, hW, tj)
	a = m.M
	if tk != 0 {
		goto dY
	}
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hX
	hY = hX
dZ:
	am = 0
	rD = am
	rE = 514
	rF = hY
	rG = am
	rH = am
	rI = am
	rJ = am
	rK = am
	rL = am
	goto dX
ay:
	dC = Fn9137(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dC
	if dC != 0 {
		L = dC
		goto au
	}
	hY = 0
	goto dZ
dY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
dF:
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 == 0 {
		goto az
	}
	tn = m.G17
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	tp = m.Env.PyErr_GivenExceptionMatches(m, h2, to)
	a = m.M
	if tp != 0 {
		goto d0
	}
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h3
	h4 = h3
d1:
	aF = 0
	rv = aF
	rw = 515
	rx = h4
	ry = aF
	rz = aF
	rA = aF
	rB = aF
	rC = aF
	goto dW
az:
	dE = Fn9137(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dE
	if dE != 0 {
		D = dE
		goto av
	}
	h4 = 0
	goto d1
d0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	h6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h6 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = h6 + 1
d2:
	cm = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cm
	h7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < h7 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = h7 + 1
d3:
	ts = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	an = T
	ao = cm
	U = ts
	goto dJ
aA:
	ri = 0
	aV = 522
	aW = ri
	aX = ri
	goto f
aB:
	rh = 0
	aV = rg
	aW = rh
	aX = rh
	goto f
aC:
	rf = 0
	rj = rd
	rk = re
	rl = rf
	rm = rf
	goto dU
aD:
	kl = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[123])))
	es = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[124])))
	vl = *(*int32)(unsafe.Add(a, uint32(es)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, vk, es, vl)
	a = m.M
	if bk == 0 {
		goto d4
	}
	km = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < km {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = km + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk
	kp = bk
d6:
	kq = 0
	vp = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[128])))
	vr = m.Env.PyObject_SetItem(m, kp, vq, w)
	a = m.M
	if vr < kq {
		ew = kq
		goto G
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kr = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < kr {
		goto aE
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = ks
	if ks != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
aE:
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kt
	ku = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[123])))
	ev = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[124])))
	vt = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, vs, ev, vt)
	a = m.M
	if bl == kt {
		goto d7
	}
	kv = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kv {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = kv + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	ky = bl
d9:
	kz = 0
	vx = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[130])))
	vz = m.Env.PyObject_SetItem(m, ky, vy, v)
	a = m.M
	if vz < kz {
		kF = kz
		goto aF
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kA = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < kA {
		goto aG
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = kB
	if kB != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
aG:
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kC
	kD = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[123])))
	ez = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[135])))
	vB = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	cG = m.Env.X_PyDict_GetItem_KnownHash(m, vA, ez, vB)
	a = m.M
	if cG == kC {
		goto ea
	}
	kE = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kE {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = kE + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cG
ec:
	kJ = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[123])))
	eA = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[124])))
	vG = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, vF, eA, vG)
	a = m.M
	if bm == 0 {
		goto ed
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < kK {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = kK + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bm
	kN = bm
ef:
	kO = 0
	vK = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[136])))
	vM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	vN = m.Env.PyObject_SetItem(m, kN, vL, vM)
	a = m.M
	if kO <= vN {
		goto eg
	}
	c = 537
	d = kO
a:
	q9 = c
	ra = 0
	rb = d
eh:
	aR = 0
	aS = q9
	aT = ra
	aU = rb
g:
	rc = 0
	i = aR
	j = aS
	e = aT
	f = aU
	k = rc
	l = rc
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
aH:
	x = F
	y = D
	z = L
	v = al
	w = ak
	goto aD
l:
	aV = 523
	aW = cF
	aX = 0
	goto f
aI:
	cF = 0
	goto l
aJ:
	iP = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[123])))
	dR = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[124])))
	ub = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, ua, dR, ub)
	a = m.M
	if ba == 0 {
		goto ei
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iQ {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = iQ + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba
	bb = ba
ek:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	uf = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	ug = m.G28
	if uf == ug {
		goto el
	}
	V = 0
	cs = E
	ct = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	uh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ui = Fn9127(m, uh, cs, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ui
	if V == 0 {
		goto I
	}
	iX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iX {
		goto I
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iY
	if iY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	iZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iZ {
		goto aK
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = i0
	if i0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aK:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i1
	dY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	i2 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < i2 {
		goto aL
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = i3
	if i3 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
aL:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i4
	cu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cu == i4 {
		cF = i1
		goto l
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < i5 {
		goto aM
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = i6
	if i6 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aM:
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i7
	i8 = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[123])))
	dZ = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[125])))
	uk = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, uj, dZ, uk)
	a = m.M
	if bd == i7 {
		goto em
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < i9 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = i9 + 1
en:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd
	cv = bd
eo:
	uo = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[137])))
	up = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	je = *(*int32)(unsafe.Add(a, uint32(up)+72))
	if je == 0 {
		goto ep
	}
	uq = m.T0[je].(func(*base.Module, int32, int32) int32)(m, cv, jd)
	a = m.M
	d1 = uq
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d1
	jf = 525
	if d1 == 0 {
		rg = jf
		goto aB
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jg = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < jg {
		goto aN
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = jh
	if jh != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
aN:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d3
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(b)+40))
	uu = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[138])))
	ji = m.Env.PySequence_Contains(m, ut, uu)
	a = m.M
	if ji < d3 {
		rd = d3
		re = jf
		goto aC
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jj = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < jj {
		goto aO
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = jk
	if jk != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if ji != 1 {
		goto aH
	}
	jl = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[123])))
	d5 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[124])))
	uw = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, uv, d5, uw)
	a = m.M
	if be == 0 {
		goto er
	}
	jm = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jm {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = jm + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	cw = be
et:
	jp = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	uA = m.G9
	uB = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[139])))
	if jp == uA {
		goto eu
	}
	uC = m.G33
	if jp != uC {
		goto ev
	}
eu:
	uD = Fn9125(m, cw, jq)
	a = m.M
	d7 = uD
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d7
	if d7 == 0 {
		goto aP
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jr = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < jr {
		goto aQ
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = js
	if js != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jt {
		goto aR
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ju
	if ju != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aR:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jv
	jw = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[123])))
	d9 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[124])))
	uG = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, uF, d9, uG)
	a = m.M
	if bg == jv {
		goto ex
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jx {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = jx + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	cx = bg
ez:
	jA = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	uK = m.G9
	uL = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[140])))
	if jA == uK {
		goto eA
	}
	uM = m.G33
	if jA != uM {
		goto eB
	}
eA:
	uN = Fn9125(m, cx, jB)
	a = m.M
	eb = uN
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eb
	if eb == 0 {
		goto aS
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jC = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < jC {
		goto aT
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = jD
	if jD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jE {
		goto aU
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jF
	if jF != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aU:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jG
	jH = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[123])))
	ed = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[124])))
	uQ = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, uP, ed, uQ)
	a = m.M
	if bh == jG {
		goto eD
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jI {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = jI + 1
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bh
	cz = bh
eF:
	jL = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	uU = m.G9
	uV = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[139])))
	if jL == uU {
		goto eG
	}
	uW = m.G33
	if jL != uW {
		goto eH
	}
eG:
	uX = Fn9125(m, cz, jM)
	a = m.M
	ef = uX
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ef
	if ef == 0 {
		goto aV
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jN = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < jN {
		goto aW
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = jO
	if jO != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jP {
		goto aX
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jQ
	if jQ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aX:
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jR
	jS = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[123])))
	ei = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[124])))
	u0 = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, uZ, ei, u0)
	a = m.M
	if bi == jR {
		goto eJ
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jT {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = jT + 1
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi
	cA = bi
eL:
	jV = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	u4 = m.G9
	u5 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[140])))
	if jV == u4 {
		goto eM
	}
	u6 = m.G33
	if jV != u6 {
		goto eN
	}
eM:
	u7 = Fn9125(m, cA, jW)
	a = m.M
	el = u7
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = el
	if el == 0 {
		goto aY
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jX = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < jX {
		goto aZ
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = jY
	if jY != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < j0 {
		goto a0
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = j1
	if j1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a0:
	j2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j2
	j3 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[123])))
	en = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[124])))
	va = *(*int32)(unsafe.Add(a, uint32(en)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, u9, en, va)
	a = m.M
	if bj == j2 {
		goto eP
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < j4 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = j4 + 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bj
	cB = bj
eR:
	j7 = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	ve = m.G9
	vf = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[141])))
	if j7 == ve {
		goto eS
	}
	vg = m.G33
	if j7 != vg {
		goto eT
	}
eS:
	vh = Fn9125(m, cB, j8)
	a = m.M
	ep = vh
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ep
	if ep == 0 {
		goto a1
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j9 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < j9 {
		goto a2
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = ka
	if ka != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	vj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kb {
		goto a3
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kc
	if kc != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	x = vj
	y = jZ
	z = eh
	v = cy
	w = bf
	goto aD
eV:
	Fn9201(m, aG, ao, an, U)
	a = m.M
	a9 = 0
	ro = a9
	rp = 518
	rq = ap
	rr = a9
	rs = a9
	rt = a9
	ru = a9
	goto dV
C:
	Fn9112(m, dJ)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	Fn9112(m, ap)
	a = m.M
	tC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9112(m, tC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	Fn9112(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	tD = m.G4
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	tF = Fn9198(m, aG, tE)
	a = m.M
	if tF == ap {
		goto eV
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+88)) = ir
	if cp == ir {
		goto J
	}
	is = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < is {
		goto J
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = it
	if it != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
J:
	tG = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[142])))
	iu = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < iu {
		iv = dK
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = iu + 1
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[142])))
	iv = tI
eW:
	Fn9201(m, aG, ao, an, U)
	a = m.M
	F = iv
	goto dP
dK:
	ia = m.Env.PyErr_Occurred(m)
	a = m.M
	if ia == 0 {
		goto a4
	}
	tv = m.G17
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = m.Env.PyErr_GivenExceptionMatches(m, ia, tw)
	a = m.M
	if tx != 0 {
		goto eX
	}
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ib
	dJ = ib
	goto C
a4:
	dH = Fn9137(m, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dH
	ic = 0
	if dH == ic {
		dJ = ic
		goto C
	}
	cn = dH
	goto dM
eX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
dN:
	tB = m.Env.PyObject_GetAttr(m, cn, id)
	a = m.M
	dI = tB
	goto dO
dQ:
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy == 0 {
		goto eY
	}
	tL = m.G17
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	tN = m.Env.PyErr_GivenExceptionMatches(m, iy, tM)
	a = m.M
	if tN == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eY:
	iz = Fn9137(m, dL)
	a = m.M
	if iz == 0 {
		goto aA
	}
	N = iz
	goto ax
dR:
	tR = m.Env.PyObject_GetAttr(m, N, iA)
	a = m.M
	cq = tR
	goto dS
dT:
	iC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iC {
		aq = cq
		goto eZ
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iD
	if iD != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
e0:
	tS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aq = tS
eZ:
	tT = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[143])))
	tU = m.G5
	if a7 != tU {
		goto e1
	}
	tV = m.G5
	if aq != tV {
		goto m
	}
	a8 = 1
n:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	iH = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < iH {
		goto a5
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = iI
	if iI != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
a5:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iJ
	if a8 == iJ {
		goto aH
	}
	iK = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[123])))
	dQ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[144])))
	t6 = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, t5, dQ, t6)
	a = m.M
	if cr == 0 {
		goto e2
	}
	iL = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < iL {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = iL + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cr
	goto aJ
e4:
	t4 = m.Env.PyUnicode_Equal(m, aq, a7)
	a = m.M
	a8 = base.B2i32(t4 != 0)
	goto n
m:
	O = m.Env.PyObject_RichCompare(m, aq, a7, int32(2))
	a = m.M
	if O == 0 {
		rg = dM
		goto aB
	}
	tZ = m.G23
	if O == tZ {
		goto a6
	}
	t0 = m.G24
	if O == t0 {
		goto a6
	}
	t1 = m.G5
	if O != t1 {
		goto e5
	}
a6:
	t2 = m.G23
	dO = base.B2i32(O == t2)
e6:
	iE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iE {
		goto a7
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iF
	if iF != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a7:
	iG = 0
	if iG <= dO {
		a8 = dO
		goto n
	}
	rd = iG
	re = dM
	goto aC
e1:
	dN = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	tW = m.G22
	if dN == tW {
		goto m
	}
	tX = m.G25
	if dN != tX {
		goto e7
	}
	if aq != a7 {
		goto m
	}
	a8 = 1
	goto n
e7:
	tY = m.G11
	if dN != tY {
		goto m
	}
	if aq != a7 {
		goto e4
	}
	a8 = 1
	goto n
e5:
	t3 = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	dO = t3
	goto e6
e2:
	iM = m.Env.PyErr_Occurred(m)
	a = m.M
	if iM == 0 {
		goto a8
	}
	t7 = m.G17
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	t9 = m.Env.PyErr_GivenExceptionMatches(m, iM, t8)
	a = m.M
	if t9 != 0 {
		goto e8
	}
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iN
	cF = iN
	goto l
a8:
	iO = Fn9137(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iO
	if iO != 0 {
		goto aJ
	}
	goto aI
e8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
ei:
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR == 0 {
		goto a9
	}
	uc = m.G17
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	ue = m.Env.PyErr_GivenExceptionMatches(m, iR, ud)
	a = m.M
	if ue != 0 {
		goto e9
	}
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iS
	cF = iS
	goto l
a9:
	dS = Fn9137(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dS
	if dS == 0 {
		goto aI
	}
	bb = dS
	goto ek
e9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
el:
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iT {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = iT + 1
fa:
	iU = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < iU {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = iU + 1
fb:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dU
	dW = 2
	dX = b + 12
	iV = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < iV {
		V = bc
		cs = dX
		ct = dW
		goto H
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = iW
	if iW != 0 {
		V = bc
		cs = dX
		ct = dW
		goto H
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	V = bc
	cs = dX
	ct = dW
	goto H
em:
	ja = m.Env.PyErr_Occurred(m)
	a = m.M
	if ja == 0 {
		goto ba
	}
	ul = m.G17
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	un = m.Env.PyErr_GivenExceptionMatches(m, ja, um)
	a = m.M
	if un != 0 {
		goto fc
	}
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jb
	jc = jb
fd:
	aV = 525
	aW = jc
	aX = 0
	goto f
ba:
	d0 = Fn9137(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d0
	if d0 != 0 {
		cv = d0
		goto eo
	}
	jc = 0
	goto fd
fc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ba
ep:
	ur = m.Env.PyObject_GetAttr(m, cv, jd)
	a = m.M
	d1 = ur
	goto eq
bb:
	aV = 526
	aW = kk
	aX = 0
	goto f
aP:
	kk = 0
	goto bb
er:
	jn = m.Env.PyErr_Occurred(m)
	a = m.M
	if jn == 0 {
		goto bc
	}
	ux = m.G17
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	uz = m.Env.PyErr_GivenExceptionMatches(m, jn, uy)
	a = m.M
	if uz != 0 {
		goto fe
	}
	jo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jo
	kk = jo
	goto bb
bc:
	d6 = Fn9137(m, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d6
	if d6 == 0 {
		goto aP
	}
	cw = d6
	goto et
fe:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
ev:
	uE = m.Env.PyObject_GetItem(m, cw, jq)
	a = m.M
	d7 = uE
	goto ew
bd:
	cE = 0
	i = cE
	j = 527
	e = kj
	f = cE
	k = cE
	l = cE
	n = F
	o = D
	p = L
	q = al
	r = bf
	goto c
aS:
	kj = 0
	goto bd
ex:
	jy = m.Env.PyErr_Occurred(m)
	a = m.M
	if jy == 0 {
		goto be
	}
	uH = m.G17
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	uJ = m.Env.PyErr_GivenExceptionMatches(m, jy, uI)
	a = m.M
	if uJ != 0 {
		goto ff
	}
	jz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jz
	kj = jz
	goto bd
be:
	ea = Fn9137(m, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ea
	if ea == 0 {
		goto aS
	}
	cx = ea
	goto ez
ff:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto be
eB:
	uO = m.Env.PyObject_GetItem(m, cx, jB)
	a = m.M
	eb = uO
	goto eC
bf:
	cD = 0
	i = cD
	j = 528
	e = ki
	f = cD
	k = cD
	l = cD
	n = F
	o = D
	p = L
	q = cy
	r = bf
	goto c
aV:
	ki = 0
	goto bf
eD:
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ == 0 {
		goto bg
	}
	uR = m.G17
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	uT = m.Env.PyErr_GivenExceptionMatches(m, jJ, uS)
	a = m.M
	if uT != 0 {
		goto fg
	}
	jK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jK
	ki = jK
	goto bf
bg:
	ee = Fn9137(m, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ee
	if ee == 0 {
		goto aV
	}
	cz = ee
	goto eF
fg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
eH:
	uY = m.Env.PyObject_GetItem(m, cz, jM)
	a = m.M
	ef = uY
	goto eI
bh:
	er = 0
	i = er
	j = kf
	e = kg
	f = kh
	k = er
	l = er
	n = F
	o = D
	p = eh
	q = cy
	r = bf
	goto c
aY:
	ke = 0
	kf = 529
	kg = ke
	kh = ke
	goto bh
eJ:
	jU = m.Env.PyErr_Occurred(m)
	a = m.M
	if jU == 0 {
		goto bi
	}
	u1 = m.G17
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	u3 = m.Env.PyErr_GivenExceptionMatches(m, jU, u2)
	a = m.M
	if u3 != 0 {
		goto fh
	}
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ej
	kf = 529
	kg = ej
	kh = ej
	goto bh
bi:
	ek = Fn9137(m, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ek
	if ek == 0 {
		goto aY
	}
	cA = ek
	goto eL
fh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bi
eN:
	u8 = m.Env.PyObject_GetItem(m, cA, jW)
	a = m.M
	el = u8
	goto eO
bj:
	cC = 0
	i = cC
	j = 530
	e = cC
	f = kd
	k = cC
	l = cC
	n = F
	o = jZ
	p = eh
	q = cy
	r = bf
	goto c
a1:
	kd = 0
	goto bj
eP:
	j5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j5 == 0 {
		goto bk
	}
	vb = m.G17
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	vd = m.Env.PyErr_GivenExceptionMatches(m, j5, vc)
	a = m.M
	if vd != 0 {
		goto fi
	}
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j6
	kd = j6
	goto bj
bk:
	eo = Fn9137(m, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eo
	if eo == 0 {
		goto a1
	}
	cB = eo
	goto eR
fi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bk
eT:
	vi = m.Env.PyObject_GetItem(m, cB, j8)
	a = m.M
	ep = vi
	goto eU
bl:
	c = 537
	d = 0
	goto a
ea:
	kG = m.Env.PyErr_Occurred(m)
	a = m.M
	if kG == 0 {
		goto bm
	}
	vC = m.G17
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	vE = m.Env.PyErr_GivenExceptionMatches(m, kG, vD)
	a = m.M
	if vE != 0 {
		goto fj
	}
	kH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kH
	c = 537
	d = kH
	goto a
aF:
	c = 536
	d = kF
	goto a
d7:
	kw = m.Env.PyErr_Occurred(m)
	a = m.M
	if kw == 0 {
		goto bn
	}
	vu = m.G17
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	vw = m.Env.PyErr_GivenExceptionMatches(m, kw, vv)
	a = m.M
	if vw != 0 {
		goto fk
	}
	kx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kx
	c = 536
	d = kx
	goto a
G:
	c = 535
	d = ew
	goto a
d4:
	kn = m.Env.PyErr_Occurred(m)
	a = m.M
	if kn == 0 {
		goto bo
	}
	vm = m.G17
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	vo = m.Env.PyErr_GivenExceptionMatches(m, kn, vn)
	a = m.M
	if vo != 0 {
		goto fl
	}
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ko
	ew = ko
	goto G
bo:
	et = Fn9137(m, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = et
	if et != 0 {
		kp = et
		goto d6
	}
	ew = 0
	goto G
fl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
bn:
	ex = Fn9137(m, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ex
	if ex != 0 {
		ky = ex
		goto d9
	}
	kF = 0
	goto aF
fk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bn
bm:
	kI = Fn9137(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kI
	if kI == 0 {
		goto bl
	}
	goto ec
fj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
ed:
	kL = m.Env.PyErr_Occurred(m)
	a = m.M
	if kL == 0 {
		goto bp
	}
	vH = m.G17
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	vJ = m.Env.PyErr_GivenExceptionMatches(m, kL, vI)
	a = m.M
	if vJ != 0 {
		goto fm
	}
	kM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kM
	c = 537
	d = kM
	goto a
bp:
	eB = Fn9137(m, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eB
	if eB == 0 {
		goto bl
	}
	kN = eB
	goto ef
fm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
eg:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kP = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < kP {
		goto bq
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = kQ
	if kQ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kR = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < kR {
		goto br
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = kS
	if kS != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
br:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kT
	kU = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[123])))
	eE = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[145])))
	vP = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	cH = m.Env.X_PyDict_GetItem_KnownHash(m, vO, eE, vP)
	a = m.M
	if cH == kT {
		goto fn
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < kV {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = kV + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cH
fp:
	kZ = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[123])))
	eF = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[124])))
	vU = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, vT, eF, vU)
	a = m.M
	if bn == 0 {
		goto fq
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < k0 {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = k0 + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bn
	k3 = bn
fs:
	k4 = 0
	vY = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[146])))
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v1 = m.Env.PyObject_SetItem(m, k3, vZ, v0)
	a = m.M
	if k4 <= v1 {
		goto ft
	}
	c = 538
	d = k4
	goto a
bs:
	c = 538
	d = 0
	goto a
fn:
	kW = m.Env.PyErr_Occurred(m)
	a = m.M
	if kW == 0 {
		goto bt
	}
	vQ = m.G17
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	vS = m.Env.PyErr_GivenExceptionMatches(m, kW, vR)
	a = m.M
	if vS != 0 {
		goto fu
	}
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kX
	c = 538
	d = kX
	goto a
bt:
	kY = Fn9137(m, eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kY
	if kY == 0 {
		goto bs
	}
	goto fp
fu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
fq:
	k1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k1 == 0 {
		goto bu
	}
	vV = m.G17
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	vX = m.Env.PyErr_GivenExceptionMatches(m, k1, vW)
	a = m.M
	if vX != 0 {
		goto fv
	}
	k2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k2
	c = 538
	d = k2
	goto a
bu:
	eG = Fn9137(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eG
	if eG == 0 {
		goto bs
	}
	k3 = eG
	goto fs
fv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
ft:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k5 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < k5 {
		goto bv
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = k6
	if k6 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k7 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < k7 {
		goto bw
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = k8
	if k8 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
bw:
	k9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k9
	la = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[123])))
	eJ = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[147])))
	v3 = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	cI = m.Env.X_PyDict_GetItem_KnownHash(m, v2, eJ, v3)
	a = m.M
	if cI == k9 {
		goto fw
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lb {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = lb + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cI
fy:
	lf = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[123])))
	eK = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[124])))
	v8 = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, v7, eK, v8)
	a = m.M
	if bo == 0 {
		goto fz
	}
	lg = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lg {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = lg + 1
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	lj = bo
fB:
	lk = 0
	wc = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[148])))
	we = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wf = m.Env.PyObject_SetItem(m, lj, wd, we)
	a = m.M
	if lk <= wf {
		goto fC
	}
	c = 539
	d = lk
	goto a
bx:
	c = 539
	d = 0
	goto a
fw:
	lc = m.Env.PyErr_Occurred(m)
	a = m.M
	if lc == 0 {
		goto by
	}
	v4 = m.G17
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	v6 = m.Env.PyErr_GivenExceptionMatches(m, lc, v5)
	a = m.M
	if v6 != 0 {
		goto fD
	}
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ld
	c = 539
	d = ld
	goto a
by:
	le = Fn9137(m, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = le
	if le == 0 {
		goto bx
	}
	goto fy
fD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto by
fz:
	lh = m.Env.PyErr_Occurred(m)
	a = m.M
	if lh == 0 {
		goto bz
	}
	v9 = m.G17
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	wb = m.Env.PyErr_GivenExceptionMatches(m, lh, wa)
	a = m.M
	if wb != 0 {
		goto fE
	}
	li = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = li
	c = 539
	d = li
	goto a
bz:
	eL = Fn9137(m, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eL
	if eL == 0 {
		goto bx
	}
	lj = eL
	goto fB
fE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bz
fC:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ll = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < ll {
		goto bA
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = lm
	if lm != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ln = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < ln {
		goto bB
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = lo
	if lo != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
bB:
	lp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lp
	lq = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[123])))
	eO = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[124])))
	wh = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, wg, eO, wh)
	a = m.M
	if bp == lp {
		goto fF
	}
	lr = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lr {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = lr + 1
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bp
	lu = bp
fH:
	lv = 0
	wl = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[149])))
	wn = m.Env.PyObject_SetItem(m, lu, wm, z)
	a = m.M
	if wn < lv {
		lB = lv
		goto bC
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lw = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < lw {
		goto bD
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = lx
	if lx != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
bD:
	ly = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ly
	lz = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[123])))
	eR = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[124])))
	wp = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, wo, eR, wp)
	a = m.M
	if bq == ly {
		goto fI
	}
	lA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lA {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = lA + 1
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	lE = bq
fK:
	lF = 0
	wt = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[150])))
	wv = m.Env.PyObject_SetItem(m, lE, wu, w)
	a = m.M
	if wv < lF {
		lL = lF
		goto bE
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lG = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < lG {
		goto bF
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = lH
	if lH != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
bF:
	lI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lI
	lJ = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[123])))
	eU = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[124])))
	wx = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, ww, eU, wx)
	a = m.M
	if br == lI {
		goto fL
	}
	lK = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < lK {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = lK + 1
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = br
	lO = br
fN:
	lP = 0
	wB = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[151])))
	wD = m.Env.PyObject_SetItem(m, lO, wC, y)
	a = m.M
	if wD < lP {
		lV = lP
		goto bG
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lQ = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < lQ {
		goto bH
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = lR
	if lR != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
bH:
	lS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lS
	lT = m.G1
	wE = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[123])))
	eX = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[124])))
	wF = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, wE, eX, wF)
	a = m.M
	if bs == lS {
		goto fO
	}
	lU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lU {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = lU + 1
fP:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs
	lY = bs
fQ:
	lZ = 0
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[152])))
	wL = m.Env.PyObject_SetItem(m, lY, wK, v)
	a = m.M
	if wL < lZ {
		l5 = lZ
		goto bI
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < l0 {
		goto bJ
	}
	l1 = l0 + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = l1
	if l1 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
bJ:
	l2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	l3 = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[123])))
	e0 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[153])))
	wN = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	cJ = m.Env.X_PyDict_GetItem_KnownHash(m, wM, e0, wN)
	a = m.M
	if cJ == l2 {
		goto fR
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < l4 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = l4 + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cJ
fT:
	l9 = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[123])))
	e1 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[124])))
	wS = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, wR, e1, wS)
	a = m.M
	if bt == 0 {
		goto fU
	}
	ma = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ma {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ma + 1
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bt
	md = bt
fW:
	me = 0
	wW = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[154])))
	wY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wZ = m.Env.PyObject_SetItem(m, md, wX, wY)
	a = m.M
	if me <= wZ {
		goto fX
	}
	c = 544
	d = me
	goto a
bK:
	c = 544
	d = 0
	goto a
fR:
	l6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l6 == 0 {
		goto bL
	}
	wO = m.G17
	wP = *(*int32)(unsafe.Add(a, uint32(wO)))
	wQ = m.Env.PyErr_GivenExceptionMatches(m, l6, wP)
	a = m.M
	if wQ != 0 {
		goto fY
	}
	l7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l7
	c = 544
	d = l7
	goto a
bI:
	c = 543
	d = l5
	goto a
fO:
	lW = m.Env.PyErr_Occurred(m)
	a = m.M
	if lW == 0 {
		goto bM
	}
	wG = m.G17
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	wI = m.Env.PyErr_GivenExceptionMatches(m, lW, wH)
	a = m.M
	if wI != 0 {
		goto fZ
	}
	lX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lX
	c = 543
	d = lX
	goto a
bG:
	c = 542
	d = lV
	goto a
fL:
	lM = m.Env.PyErr_Occurred(m)
	a = m.M
	if lM == 0 {
		goto bN
	}
	wy = m.G17
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	wA = m.Env.PyErr_GivenExceptionMatches(m, lM, wz)
	a = m.M
	if wA != 0 {
		goto f0
	}
	lN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lN
	c = 542
	d = lN
	goto a
bE:
	c = 541
	d = lL
	goto a
fI:
	lC = m.Env.PyErr_Occurred(m)
	a = m.M
	if lC == 0 {
		goto bO
	}
	wq = m.G17
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	ws = m.Env.PyErr_GivenExceptionMatches(m, lC, wr)
	a = m.M
	if ws != 0 {
		goto f1
	}
	lD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lD
	c = 541
	d = lD
	goto a
bC:
	c = 540
	d = lB
	goto a
fF:
	ls = m.Env.PyErr_Occurred(m)
	a = m.M
	if ls == 0 {
		goto bP
	}
	wi = m.G17
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	wk = m.Env.PyErr_GivenExceptionMatches(m, ls, wj)
	a = m.M
	if wk != 0 {
		goto f2
	}
	lt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lt
	c = 540
	d = lt
	goto a
bP:
	eP = Fn9137(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eP
	if eP != 0 {
		lu = eP
		goto fH
	}
	lB = 0
	goto bC
f2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bP
bO:
	eS = Fn9137(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eS
	if eS != 0 {
		lE = eS
		goto fK
	}
	lL = 0
	goto bE
f1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bO
bN:
	eV = Fn9137(m, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eV
	if eV != 0 {
		lO = eV
		goto fN
	}
	lV = 0
	goto bG
f0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bN
bM:
	eY = Fn9137(m, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eY
	if eY != 0 {
		lY = eY
		goto fQ
	}
	l5 = 0
	goto bI
fZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bM
bL:
	l8 = Fn9137(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l8
	if l8 == 0 {
		goto bK
	}
	goto fT
fY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bL
fU:
	mb = m.Env.PyErr_Occurred(m)
	a = m.M
	if mb == 0 {
		goto bQ
	}
	wT = m.G17
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	wV = m.Env.PyErr_GivenExceptionMatches(m, mb, wU)
	a = m.M
	if wV != 0 {
		goto f3
	}
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mc
	c = 544
	d = mc
	goto a
bQ:
	e2 = Fn9137(m, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e2
	if e2 == 0 {
		goto bK
	}
	md = e2
	goto fW
f3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bQ
fX:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mf = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < mf {
		goto bR
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = mg
	if mg != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mh = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < mh {
		goto bS
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = mi
	if mi != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
bS:
	mj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mj
	mk = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[123])))
	e5 = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[127])))
	w1 = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, w0, e5, w1)
	a = m.M
	if bu == mj {
		goto f4
	}
	ml = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ml {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ml + 1
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bu
	cK = bu
f6:
	w5 = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[155])))
	w6 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(w6)+72))
	if mp == 0 {
		goto f7
	}
	w7 = m.T0[mp].(func(*base.Module, int32, int32) int32)(m, cK, mo)
	a = m.M
	e7 = w7
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e7
	cL = 545
	if e7 == 0 {
		gQ = cL
		goto K
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mq = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < mq {
		goto bT
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = mr
	if mr != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
bT:
	ms = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ms
	mt = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[123])))
	e9 = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[124])))
	xa = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, w9, e9, xa)
	a = m.M
	if bv == ms {
		goto f9
	}
	mu = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mu {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = mu + 1
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv
	mx = bv
gb:
	my = 0
	xe = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[155])))
	xg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xh = m.Env.PyObject_SetItem(m, mx, xf, xg)
	a = m.M
	if xh < my {
		az = my
		aA = cL
		goto d
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mz = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < mz {
		goto bU
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = mA
	if mA != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mB = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < mB {
		goto bV
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = mC
	if mC != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
bV:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fd
	mD = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[123])))
	fe = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[156])))
	xj = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, xi, fe, xj)
	a = m.M
	if bw == fd {
		goto gc
	}
	mE = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mE {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = mE + 1
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw
	W = bw
ge:
	xn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	xo = m.G28
	if xn == xo {
		goto gf
	}
	ar = W
	cM = E
	cN = -2147483648
L:
	mL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mL
	xp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = xp
	xq = Fn9127(m, ar, cM, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = xq
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cO == mL {
		goto M
	}
	mM = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < mM {
		goto M
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = mN
	if mN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	mO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mO {
		goto bW
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mP
	if mP != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bW:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cP
	cQ = 546
	xr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if xr == cP {
		g = cP
		h = cQ
		goto b
	}
	mQ = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[123])))
	fj = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[124])))
	xt = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, xs, fj, xt)
	a = m.M
	if bx == 0 {
		goto gg
	}
	mR = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mR {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = mR + 1
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bx
	by = bx
gi:
	mU = 0
	xx = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[157])))
	xz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xA = m.Env.PyObject_SetItem(m, by, xy, xz)
	a = m.M
	if xA < mU {
		az = mU
		aA = cQ
		goto d
	}
	mV = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < mV {
		goto bX
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = mW
	if mW != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mX = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < mX {
		goto bY
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = mY
	if mY != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
bY:
	mZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mZ
	m0 = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[123])))
	fm = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[156])))
	xC = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, xB, fm, xC)
	a = m.M
	if bz == mZ {
		goto gj
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < m1 {
		P = bz
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = m1 + 1
	P = bz
bZ:
	xG = *(*int32)(unsafe.Add(a, uint32(P)+4))
	xH = m.G28
	if xG == xH {
		goto gk
	}
	X = 0
	cR = -2147483648
	as = P
	cS = E
N:
	m8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = m8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	xI = Fn9127(m, as, cS, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = xI
	if X == m8 {
		goto O
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < m9 {
		goto O
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = na
	if na != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	nb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < nb {
		goto b0
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = nc
	if nc != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
b0:
	cT = 547
	Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Y == 0 {
		gQ = cT
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	nd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nd {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = nd + 1
gl:
	ne = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ne
	xJ = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	xL = m.Env.PyObject_VectorcallMethod(m, xK, b+12, int32(-2147483647), ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = xL
	nf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nf {
		goto b1
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ng
	if ng != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nh = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < nh {
		goto b2
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = ni
	if ni != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
b2:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cU
	xM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if xM == cU {
		g = cU
		h = cT
		goto b
	}
	xN = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[124])))
	fq = Fn9123(m, xO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fq
	if fq == 0 {
		g = cU
		h = cT
		goto b
	}
	nj = 0
	xP = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[159])))
	xR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xS = m.Env.PyObject_SetItem(m, fq, xQ, xR)
	a = m.M
	if xS < nj {
		az = nj
		aA = cT
		goto d
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nk = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < nk {
		goto b3
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = nl
	if nl != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
b3:
	nm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nm
	fs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nn = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < nn {
		goto b4
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = no
	if no != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
b4:
	np = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = np
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[124])))
	ft = Fn9123(m, xU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ft
	nq = 548
	if ft == np {
		g = nm
		h = nq
		goto b
	}
	nr = 0
	xV = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[133])))
	xX = m.Env.PyObject_SetItem(m, ft, xW, x)
	a = m.M
	if xX < nr {
		az = nr
		aA = nq
		goto d
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ns = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ns {
		goto b5
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = nt
	if nt != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
b5:
	nu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nu
	bC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9197(m, bC, b+24, b+28, b+32)
	a = m.M
	xY = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[127])))
	bD = Fn9123(m, xZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bD
	if bD == nu {
		goto e
	}
	x0 = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[160])))
	x1 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	nw = *(*int32)(unsafe.Add(a, uint32(x1)+72))
	if nw == 0 {
		goto gm
	}
	x2 = m.T0[nw].(func(*base.Module, int32, int32) int32)(m, bD, nv)
	a = m.M
	fv = x2
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fv
	if fv == 0 {
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < nx {
		goto b6
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = ny
	if ny != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
b6:
	nz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nz
	x4 = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[161])))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x5 = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	nB = *(*int32)(unsafe.Add(a, uint32(x5)+72))
	if nB == nz {
		goto gp
	}
	x6 = m.T0[nB].(func(*base.Module, int32, int32) int32)(m, fx, nA)
	a = m.M
	fy = x6
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fy
	if fy == 0 {
		goto e
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nC = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < nC {
		goto b7
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = nD
	if nD != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
b7:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fA
	x8 = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ya = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[162])))
	nE = Fn9187(m, x9, ya, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nE
	if nE == fA {
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nF = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < nF {
		goto b8
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = nG
	if nG != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
b8:
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nH
	yb = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[124])))
	fC = Fn9123(m, yc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fC
	if fC == nH {
		goto e
	}
	yd = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[163])))
	yf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yg = m.Env.PyObject_SetItem(m, fC, ye, yf)
	a = m.M
	if yg < 0 {
		goto e
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nI = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < nI {
		goto b9
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = nJ
	if nJ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nK = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < nK {
		goto ca
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = nL
	if nL != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
ca:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cV
	yh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9112(m, yh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cV
	yi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9112(m, yi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cV
	yj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9112(m, yj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cV
gr:
	yA = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[125])))
	Z = Fn9123(m, yB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	fH = 0
	fI = 554
	if Z == fH {
		g = fH
		h = fI
		goto b
	}
	yC = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[134])))
	yD = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(yD)+72))
	if nS == 0 {
		goto gs
	}
	yE = m.T0[nS].(func(*base.Module, int32, int32) int32)(m, Z, nR)
	a = m.M
	fJ = yE
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fJ
	if fJ == 0 {
		g = fH
		h = fI
		goto b
	}
	nT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < nT {
		goto cb
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = nU
	if nU != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cb:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fK
	yG = m.G1
	yH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	yI = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[164])))
	nV = Fn9124(m, yH, yI)
	a = m.M
	if nV < fK {
		az = fK
		aA = fI
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nW = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < nW {
		goto cc
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = nX
	if nX != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
cc:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
	if nV == bE {
		goto gu
	}
	nY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nY
	yJ = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[165])))
	nZ = Fn9123(m, yK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nZ
	fM = 555
	if nZ == nY {
		g = bE
		h = fM
		goto b
	}
	yL = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[124])))
	bF = Fn9123(m, yM)
	a = m.M
	if bF == 0 {
		g = bE
		h = fM
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yN = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	yO = m.G28
	if yN != yO {
		cW = -2147483647
		bG = 0
		cX = E
		goto P
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+8))
	n0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < n0 {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = n0 + 1
gv:
	n1 = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < n1 {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = n1 + 1
gw:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fO
	fQ = 2
	fR = b + 12
	n2 = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < n2 {
		cW = fQ
		bG = aJ
		cX = fR
		goto P
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = n3
	if n3 != 0 {
		cW = fQ
		bG = aJ
		cX = fR
		goto P
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
	cW = fQ
	bG = aJ
	cX = fR
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	yP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	yQ = Fn9127(m, yP, cX, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = yQ
	Fn9112(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < n4 {
		goto cd
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = n5
	if n5 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cd:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	n6 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < n6 {
		goto ce
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = n7
	if n7 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
ce:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fT
	cY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cY == fT {
		q2 = fM
		q3 = fT
		goto cf
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < n8 {
		goto cg
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = n9
	if n9 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
cg:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cZ
	yR = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[127])))
	bH = Fn9123(m, yS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bH
	oa = 556
	if bH == cZ {
		gL = cZ
		goto Q
	}
	yT = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[166])))
	yU = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	oc = *(*int32)(unsafe.Add(a, uint32(yU)+72))
	if oc == 0 {
		goto gx
	}
	yV = m.T0[oc].(func(*base.Module, int32, int32) int32)(m, bH, ob)
	a = m.M
	fU = yV
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fU
	if fU == 0 {
		gL = cZ
		goto Q
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	od = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < od {
		goto ch
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = oe
	if oe != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
ch:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fW
	yX = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[124])))
	fX = Fn9123(m, yY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fX
	if fX == fW {
		gL = fW
		goto Q
	}
	of = 0
	yZ = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[167])))
	y1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y2 = m.Env.PyObject_SetItem(m, fX, y0, y1)
	a = m.M
	if y2 < of {
		q2 = oa
		q3 = of
		goto cf
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	og = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < og {
		goto ci
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = oh
	if oh != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oi = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < oi {
		goto cj
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = oj
	if oj != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
gu:
	y3 = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[168])))
	aa = Fn9123(m, y4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	ok = 557
	if aa == 0 {
		g = bE
		h = ok
		goto b
	}
	y5 = m.G23
	if aa == y5 {
		goto ck
	}
	y6 = m.G24
	if aa == y6 {
		goto ck
	}
	y7 = m.G5
	if aa != y7 {
		goto gz
	}
ck:
	y8 = m.G23
	c0 = aa
	on = base.B2i32(aa != y8)
gA:
	oo = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < oo {
		goto cl
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = op
	if op != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
cl:
	oq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = oq
	if on != 0 {
		goto cm
	}
	or = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = or
	c1 = 561
	za = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[169])))
	ab = Fn9123(m, zb)
	a = m.M
	if ab == or {
		g = oq
		h = c1
		goto b
	}
	zc = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	zd = m.G28
	if zc == zd {
		goto gB
	}
	c2 = -2147483648
	at = ab
	c3 = E
R:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c4
	ze = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ze
	zf = Fn9127(m, at, c3, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zf
	zg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9112(m, zg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c4
	ow = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ow {
		goto cn
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ox
	if ox != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cn:
	zh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if zh == 0 {
		g = c4
		h = c1
		goto b
	}
	zi = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[124])))
	aK = Fn9123(m, zj)
	a = m.M
	if aK == 0 {
		g = c4
		h = c1
		goto b
	}
	oy = 0
	zk = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[170])))
	zm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zn = m.Env.PyObject_SetItem(m, aK, zl, zm)
	a = m.M
	if oy <= zn {
		goto gC
	}
	aR = oy
	aS = c1
	aT = aK
	aU = 0
	goto g
f4:
	mm = m.Env.PyErr_Occurred(m)
	a = m.M
	if mm == 0 {
		goto co
	}
	w2 = m.G17
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	w4 = m.Env.PyErr_GivenExceptionMatches(m, mm, w3)
	a = m.M
	if w4 != 0 {
		goto gD
	}
	mn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mn
	c = 545
	d = mn
	goto a
co:
	e6 = Fn9137(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e6
	if e6 != 0 {
		cK = e6
		goto f6
	}
	c = 545
	d = 0
	goto a
gD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto co
f7:
	w8 = m.Env.PyObject_GetAttr(m, cK, mo)
	a = m.M
	e7 = w8
	goto f8
K:
	c = gQ
	d = 0
	goto a
f9:
	mv = m.Env.PyErr_Occurred(m)
	a = m.M
	if mv == 0 {
		goto cp
	}
	xb = m.G17
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	xd = m.Env.PyErr_GivenExceptionMatches(m, mv, xc)
	a = m.M
	if xd != 0 {
		goto gE
	}
	mw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mw
	c = cL
	d = mw
	goto a
cp:
	fa = Fn9137(m, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fa
	if fa == 0 {
		gQ = cL
		goto K
	}
	mx = fa
	goto gb
gE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cp
d:
	q8 = 0
	aR = az
	aS = aA
	aT = q8
	aU = q8
	goto g
gc:
	mF = m.Env.PyErr_Occurred(m)
	a = m.M
	if mF == 0 {
		goto cq
	}
	xk = m.G17
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	xm = m.Env.PyErr_GivenExceptionMatches(m, mF, xl)
	a = m.M
	if xm != 0 {
		goto gF
	}
	mG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mG
	c = 546
	d = mG
	goto a
cq:
	ff = Fn9137(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ff
	if ff != 0 {
		W = ff
		goto ge
	}
	c = 546
	d = 0
	goto a
gF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cq
gf:
	fg = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fg
	aH = *(*int32)(unsafe.Add(a, uint32(W)+8))
	mH = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < mH {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = mH + 1
gG:
	mI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < mI {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = mI + 1
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	fh = 1
	fi = b + 12
	mJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < mJ {
		ar = aH
		cM = fi
		cN = fh
		goto L
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = mK
	if mK != 0 {
		ar = aH
		cM = fi
		cN = fh
		goto L
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	ar = aH
	cM = fi
	cN = fh
	goto L
b:
	q7 = 0
	aR = g
	aS = h
	aT = q7
	aU = q7
	goto g
gg:
	mS = m.Env.PyErr_Occurred(m)
	a = m.M
	if mS == 0 {
		goto cr
	}
	xu = m.G17
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	xw = m.Env.PyErr_GivenExceptionMatches(m, mS, xv)
	a = m.M
	if xw != 0 {
		goto gI
	}
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mT
	c = cQ
	d = mT
	goto a
cr:
	fk = Fn9137(m, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fk
	if fk == 0 {
		g = cP
		h = cQ
		goto b
	}
	by = fk
	goto gi
gI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cr
cs:
	c = 547
	d = 0
	goto a
gj:
	m2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m2 == 0 {
		goto gJ
	}
	xD = m.G17
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	xF = m.Env.PyErr_GivenExceptionMatches(m, m2, xE)
	a = m.M
	if xF == 0 {
		goto cs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gJ:
	m3 = Fn9137(m, fm)
	a = m.M
	if m3 == 0 {
		goto cs
	}
	P = m3
	goto bZ
gk:
	bA = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m4 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < m4 {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = m4 + 1
gK:
	m5 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < m5 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = m5 + 1
gL:
	fn = 1
	fo = b + 12
	m6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < m6 {
		X = bB
		cR = fn
		as = bA
		cS = fo
		goto N
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = m7
	if m7 != 0 {
		X = bB
		cR = fn
		as = bA
		cS = fo
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	X = bB
	cR = fn
	as = bA
	cS = fo
	goto N
ct:
	Bm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Bo = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9201(m, bC, Bm, Bn, Bo)
	a = m.M
	q9 = q5
	ra = q6
	rb = 0
	goto eh
cu:
	q5 = q4
	q6 = 0
	goto ct
e:
	yk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9112(m, yk)
	a = m.M
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fF
	yl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9112(m, yl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fF
	ym = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9112(m, ym)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fF
	yn = m.G4
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	yp = Fn9198(m, bC, yo)
	a = m.M
	if yp != 0 {
		goto gM
	}
	q4 = 550
	goto cu
gm:
	x3 = m.Env.PyObject_GetAttr(m, bD, nv)
	a = m.M
	fv = x3
	goto gn
gp:
	x7 = m.Env.PyObject_GetAttr(m, fx, nA)
	a = m.M
	fy = x7
	goto gq
gM:
	fG = m.G1
	Fn9135(m, fG+14895, 550, fG+2760)
	a = m.M
	Fn9207(m, bC, b+44, b+40, b+36)
	a = m.M
	nM = 552
	yq = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[124])))
	aI = Fn9123(m, yq)
	a = m.M
	if aI == 0 {
		q4 = nM
		goto cu
	}
	nN = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[163])))
	ys = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[142])))
	yt = m.Env.PyObject_SetItem(m, aI, yr, ys)
	a = m.M
	if !(0 <= yt) {
		q5 = nM
		q6 = aI
		goto ct
	}
	nO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < nO {
		goto cv
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = nP
	if nP != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cv:
	yu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9112(m, yu)
	a = m.M
	nQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nQ
	yv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9112(m, yv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nQ
	yw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9112(m, yw)
	a = m.M
	yx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	yy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	yz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9201(m, bC, yx, yy, yz)
	a = m.M
	goto gr
gs:
	yF = m.Env.PyObject_GetAttr(m, Z, nR)
	a = m.M
	fJ = yF
	goto gt
S:
	gP = 0
	i = gP
	j = gM
	e = gN
	f = gP
	k = gO
	l = gP
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
cf:
	gM = q2
	gN = 0
	gO = q3
	goto S
Q:
	gM = oa
	gN = 0
	gO = gL
	goto S
gx:
	yW = m.Env.PyObject_GetAttr(m, bH, ob)
	a = m.M
	fU = yW
	goto gy
gz:
	ol = 0
	om = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if om < ol {
		az = ol
		aA = ok
		goto d
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c0 = y9
	on = base.B2i32(om == 0)
	goto gA
cm:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c5
	zo = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[124])))
	ac = Fn9123(m, zp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	aL = 564
	if ac == c5 {
		g = c5
		h = aL
		goto b
	}
	zq = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[171])))
	zr = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	oE = *(*int32)(unsafe.Add(a, uint32(zr)+72))
	if oE == 0 {
		goto gN
	}
	zs = m.T0[oE].(func(*base.Module, int32, int32) int32)(m, ac, oD)
	a = m.M
	Q = zs
gO:
	if Q == 0 {
		g = c5
		h = aL
		goto b
	}
	oF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < oF {
		goto cw
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = oG
	if oG != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	zu = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	zv = m.G28
	if zu == zv {
		goto gP
	}
	au = Q
	c6 = -2147483647
	c7 = E
T:
	zw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = zw
	zx = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = zy
	G = Fn9127(m, au, c7, c6)
	a = m.M
	zz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9112(m, zz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	oL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < oL {
		goto cx
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = oM
	if oM != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cx:
	f7 = 0
	if G == f7 {
		g = f7
		h = aL
		goto b
	}
	zA = m.G23
	if G == zA {
		goto cy
	}
	zB = m.G24
	if G == zB {
		goto cy
	}
	zC = m.G5
	if G != zC {
		goto gQ
	}
cy:
	zD = m.G23
	oP = base.B2i32(G == zD)
gR:
	oQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < oQ {
		goto cz
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = oR
	if oR != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
cz:
	if oP == 0 {
		goto gS
	}
	oS = m.G1
	oT = oS + 941652
	oU = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[173])))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	if oV < 1073741824 {
		o0 = oV
		o1 = oT
		o2 = oU
		goto cA
	}
	f8 = oT
cB:
	zE = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zE
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[124])))
	aM = Fn9123(m, zG)
	a = m.M
	if aM == 0 {
		g = f7
		h = aL
		goto b
	}
	o3 = 0
	zH = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[174])))
	zJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	zK = m.Env.PyObject_SetItem(m, aM, zI, zJ)
	a = m.M
	if o3 <= zK {
		goto gT
	}
	aR = o3
	aS = aL
	aT = aM
	aU = 0
	goto g
gB:
	f0 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f0
	bI = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	os = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < os {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = os + 1
gU:
	ot = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ot {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = ot + 1
gV:
	f1 = 1
	f2 = b + 12
	ou = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ou {
		c2 = f1
		at = bI
		c3 = f2
		goto R
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ov
	if ov != 0 {
		c2 = f1
		at = bI
		c3 = f2
		goto R
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	c2 = f1
	at = bI
	c3 = f2
	goto R
gC:
	oz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < oz {
		goto cC
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = oA
	if oA != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cC:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oB = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < oB {
		goto cD
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = oC
	if oC != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto cm
gN:
	zt = m.Env.PyObject_GetAttr(m, ac, oD)
	a = m.M
	Q = zt
	goto gO
gP:
	f4 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f4
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	oH = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < oH {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = oH + 1
gW:
	oI = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < oI {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = oI + 1
gX:
	f5 = 2
	f6 = b + 12
	oJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < oJ {
		au = bJ
		c6 = f5
		c7 = f6
		goto T
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = oK
	if oK != 0 {
		au = bJ
		c6 = f5
		c7 = f6
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	au = bJ
	c6 = f5
	c7 = f6
	goto T
gQ:
	oN = 0
	oO = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if oN <= oO {
		oP = oO
		goto gR
	}
	gM = aL
	gN = G
	gO = oN
	goto S
cA:
	*(*int32)(unsafe.Add(a, uint32(o2))) = o0 + 1
	f8 = o1
	goto cB
gS:
	oW = m.G1
	oX = oW + 940356
	oY = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[142])))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	if 1073741823 < oZ {
		f8 = oX
		goto cB
	}
	o0 = oZ
	o1 = oX
	o2 = oY
	goto cA
gT:
	o4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < o4 {
		goto cE
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = o5
	if o5 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cE:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	o6 = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < o6 {
		goto cF
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = o7
	if o7 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
cF:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bK
	c8 = 567
	zL = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[124])))
	ad = Fn9123(m, zM)
	a = m.M
	if ad == bK {
		g = bK
		h = c8
		goto b
	}
	zN = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[171])))
	zO = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(zO)+72))
	if o9 == 0 {
		goto gY
	}
	zP = m.T0[o9].(func(*base.Module, int32, int32) int32)(m, ad, o8)
	a = m.M
	ga = zP
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ga
	if ga != 0 {
		goto g0
	}
	aR = bK
	aS = c8
	aT = 0
	aU = ad
	goto g
gY:
	zQ = m.Env.PyObject_GetAttr(m, ad, o8)
	a = m.M
	ga = zQ
	goto gZ
g0:
	pa = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < pa {
		goto cG
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = pb
	if pb != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cG:
	zR = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[153])))
	bL = Fn9123(m, zS)
	a = m.M
	if bL == 0 {
		g = bK
		h = c8
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	zT = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	zU = m.G28
	if zT == zU {
		goto g1
	}
	bN = 0
	c9 = -2147483646
	da = E
U:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bN
	zV = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = zW
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bL
	zX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	zY = Fn9127(m, zX, da, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = zY
	Fn9112(m, bN)
	a = m.M
	pg = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < pg {
		goto cH
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ph
	if ph != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cH:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pi = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < pi {
		goto cI
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = pj
	if pj != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
cI:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gh
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if A == gh {
		az = gh
		aA = c8
		goto d
	}
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = db
	zZ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[125])))
	bO = Fn9123(m, z0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bO
	gi = 568
	if bO == db {
		b6 = db
		b7 = gi
		goto h
	}
	z1 = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[134])))
	z2 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	pl = *(*int32)(unsafe.Add(a, uint32(z2)+72))
	if pl == 0 {
		goto g2
	}
	z3 = m.T0[pl].(func(*base.Module, int32, int32) int32)(m, bO, pk)
	a = m.M
	gj = z3
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gj
	if gj == 0 {
		b6 = db
		b7 = gi
		goto h
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pm = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < pm {
		goto cJ
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = pn
	if pn != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
cJ:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gl
	z5 = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z7 = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[143])))
	po = Fn9124(m, z6, z7)
	a = m.M
	if po < gl {
		qZ = gl
		q0 = gi
		goto cK
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pp = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < pp {
		goto cL
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = pq
	if pq != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if po != 0 {
		goto g4
	}
	aP = A
	bZ = 0
g5:
	dm = 581
	AQ = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[176])))
	ah = Fn9123(m, AR)
	a = m.M
	if ah != 0 {
		goto g6
	}
	gv = 0
	i = gv
	j = dm
	e = gv
	f = gv
	k = bZ
	l = aP
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
g1:
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	pc = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < pc {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = pc + 1
g7:
	pd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < pd {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = pd + 1
g8:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gc
	ge = 3
	gf = b + 12
	pe = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < pe {
		bN = bM
		c9 = ge
		da = gf
		goto U
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = pf
	if pf != 0 {
		bN = bM
		c9 = ge
		da = gf
		goto U
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
	bN = bM
	c9 = ge
	da = gf
	goto U
i:
	q1 = 0
	i = b8
	j = b9
	e = ca
	f = q1
	k = q1
	l = A
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
h:
	b8 = b6
	b9 = b7
	ca = 0
	goto i
g2:
	z4 = m.Env.PyObject_GetAttr(m, bO, pk)
	a = m.M
	gj = z4
	goto g3
cK:
	b8 = qZ
	b9 = q0
	ca = 0
	goto i
V:
	b6 = 0
	b7 = gK
	goto h
cM:
	qY = 0
	i = qX
	j = pQ
	e = qY
	f = qY
	k = aw
	l = A
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
cN:
	qW = 0
	i = qV
	j = di
	e = qW
	f = R
	k = qW
	l = A
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
g4:
	z8 = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[177])))
	ae = Fn9123(m, z9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	pr = 569
	if ae == 0 {
		gK = pr
		goto V
	}
	Aa = m.G23
	if ae == Aa {
		goto cO
	}
	Ab = m.G24
	if ae == Ab {
		goto cO
	}
	Ac = m.G5
	if ae != Ac {
		goto g9
	}
cO:
	Ad = m.G23
	pu = base.B2i32(ae != Ad)
	dc = ae
ha:
	pv = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < pv {
		goto cP
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = pw
	if pw != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
cP:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aN
	Af = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[125])))
	s = Fn9123(m, Ag)
	a = m.M
	if pu != 0 {
		goto hb
	}
	bP = 573
	if s == 0 {
		b6 = aN
		b7 = bP
		goto h
	}
	Ah = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[126])))
	Ai = *(*int32)(unsafe.Add(a, uint32(s)+4))
	py = *(*int32)(unsafe.Add(a, uint32(Ai)+72))
	if py == 0 {
		goto hc
	}
	Aj = m.T0[py].(func(*base.Module, int32, int32) int32)(m, s, px)
	a = m.M
	H = Aj
hd:
	if H != 0 {
		goto he
	}
	pz = 0
	i = aN
	j = bP
	e = pz
	f = s
	k = pz
	l = A
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
g9:
	ps = 0
	pt = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if pt < ps {
		qZ = ps
		q0 = pr
		goto cK
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pu = base.B2i32(pt == 0)
	dc = Ae
	goto ha
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	aP = bX
	bZ = bY
	goto g5
cQ:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	bX = ql
	bY = qm
	goto j
hb:
	di = 580
	if s == 0 {
		b6 = aN
		b7 = di
		goto h
	}
	AD = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[126])))
	AE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(AE)+72))
	if p3 == 0 {
		goto hf
	}
	AF = m.T0[p3].(func(*base.Module, int32, int32) int32)(m, s, p2)
	a = m.M
	R = AF
hg:
	if R != 0 {
		goto hh
	}
	b8 = aN
	b9 = di
	ca = s
	goto i
hc:
	Ak = m.Env.PyObject_GetAttr(m, s, px)
	a = m.M
	H = Ak
	goto hd
he:
	pA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < pA {
		goto cR
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = pB
	if pB != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	pC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < pC {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = pC + 1
hi:
	pD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pD
	Al = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[178])))
	af = Fn9123(m, Am)
	a = m.M
	if af == 0 {
		b8 = pD
		b9 = bP
		ca = H
		goto i
	}
	An = *(*int32)(unsafe.Add(a, uint32(af)+4))
	Ao = m.G28
	if An == Ao {
		goto hj
	}
	dd = -2147483648
	bS = 0
	av = af
	de = E
W:
	pI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bS
	bT = Fn9127(m, av, de, dd)
	a = m.M
	Fn9112(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pI
	pJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < pJ {
		goto cS
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = pK
	if pK != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cS:
	if bT != 0 {
		goto hk
	}
	b8 = 0
	b9 = bP
	ca = H
	goto i
hj:
	bQ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(af)+12))
	pE = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < pE {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = pE + 1
hl:
	pF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < pF {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = pF + 1
hm:
	gn = 1
	gp = b + 12
	pG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < pG {
		dd = gn
		bS = bR
		av = bQ
		de = gp
		goto W
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = pH
	if pH != 0 {
		dd = gn
		bS = bR
		av = bQ
		de = gp
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	dd = gn
	bS = bR
	av = bQ
	de = gp
	goto W
hk:
	Ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Ap
	Aq = m.G1
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT
	pL = 0
	As = m.Env.PyObject_VectorcallMethod(m, Ar, b+12, int32(-2147483646), pL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = As
	At = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9112(m, At)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < pM {
		goto cT
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = pN
	if pN != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
cT:
	pO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < pO {
		goto cU
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = pP
	if pP != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cU:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aw == 0 {
		gK = bP
		goto V
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = df
	pQ = 574
	Au = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[125])))
	ag = Fn9123(m, Av)
	a = m.M
	if ag == df {
		qX = df
		goto cM
	}
	Aw = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[126])))
	Ax = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	pS = *(*int32)(unsafe.Add(a, uint32(Ax)+72))
	if pS == 0 {
		goto hn
	}
	Ay = m.T0[pS].(func(*base.Module, int32, int32) int32)(m, ag, pR)
	a = m.M
	gq = Ay
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gq
	if gq != 0 {
		goto hp
	}
	i = df
	j = pQ
	e = 0
	f = ag
	k = aw
	l = A
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
hn:
	Az = m.Env.PyObject_GetAttr(m, ag, pR)
	a = m.M
	gq = Az
	goto ho
hp:
	pT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < pT {
		goto cV
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = pU
	if pU != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cV:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pV = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < pV {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = pV + 1
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dg
	pW = 0
	AA = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[180])))
	AC = m.Env.PyObject_VectorcallMethod(m, AB, b+12, int32(-2147483645), pW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = AC
	Fn9112(m, dg)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pX = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < pX {
		goto cW
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = pY
	if pY != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
cW:
	pZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pZ
	dh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dh == pZ {
		qX = pW
		goto cM
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < p0 {
		bX = dh
		bY = aw
		goto j
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = p1
	if p1 == 0 {
		ql = dh
		qm = aw
		goto cQ
	}
	bX = dh
	bY = aw
	goto j
hf:
	AG = m.Env.PyObject_GetAttr(m, s, p2)
	a = m.M
	R = AG
	goto hg
hh:
	p4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < p4 {
		goto cX
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = p5
	if p5 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	p6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < p6 {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = p6 + 1
hr:
	AH = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[178])))
	S = Fn9123(m, AI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	if S == 0 {
		qV = aN
		goto cN
	}
	AJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	AK = m.G28
	if AJ == AK {
		goto hs
	}
	ax = S
	dj = -2147483648
	bV = 0
	dk = E
X:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bV
	bW = Fn9127(m, ax, dk, dj)
	a = m.M
	Fn9112(m, bV)
	a = m.M
	qb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < qb {
		goto cY
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = qc
	if qc != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
cY:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gu
	if bW == gu {
		qV = gu
		goto cN
	}
	AL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = AL
	AM = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bW
	qd = 0
	AO = m.Env.PyObject_VectorcallMethod(m, AN, b+12, int32(-2147483646), qd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = AO
	AP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9112(m, AP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qd
	qe = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < qe {
		goto cZ
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = qf
	if qf != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cZ:
	qg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < qg {
		goto c0
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = qh
	if qh != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
c0:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dl == 0 {
		gK = di
		goto V
	}
	qi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < qi {
		bX = dl
		bY = 0
		goto j
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = qj
	qk = 0
	if qj != 0 {
		bX = dl
		bY = qk
		goto j
	}
	ql = dl
	qm = qk
	goto cQ
hs:
	aO = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+12))
	p7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < p7 {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = p7 + 1
ht:
	p8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < p8 {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = p8 + 1
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	gs = 1
	gt = b + 12
	p9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < p9 {
		ax = aO
		dj = gs
		bV = bU
		dk = gt
		goto X
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = qa
	if qa != 0 {
		ax = aO
		dj = gs
		bV = bU
		dk = gt
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	ax = aO
	dj = gs
	bV = bU
	dk = gt
	goto X
g6:
	AS = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	AT = m.G28
	if AS == AT {
		goto hv
	}
	gy = 0
	b0 = ah
	qr = -2147483647
	qs = E
hw:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gy
	AU = Fn9127(m, b0, qs, qr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = AU
	Fn9112(m, gy)
	a = m.M
	qt = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < qt {
		goto c1
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = qu
	if qu != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
c1:
	gz = 0
	AV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if AV == gz {
		b4 = gz
		b5 = dm
		goto k
	}
	AW = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[124])))
	aQ = Fn9123(m, AX)
	a = m.M
	if aQ == 0 {
		b4 = gz
		b5 = dm
		goto k
	}
	qv = 0
	AY = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[175])))
	A0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A1 = m.Env.PyObject_SetItem(m, aQ, AZ, A0)
	a = m.M
	if qv <= A1 {
		goto hx
	}
	gH = qv
	gI = dm
	gJ = aQ
c2:
	i = gH
	j = gI
	e = gJ
	f = 0
	k = bZ
	l = aP
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
hv:
	gw = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	qn = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < qn {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = qn + 1
hy:
	qo = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < qo {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = qo + 1
hz:
	qp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < qp {
		goto c3
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = qq
	if qq != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
c3:
	gy = gx
	b0 = gw
	qr = 2
	qs = b + 12
	goto hw
k:
	gH = b4
	gI = b5
	gJ = 0
	goto c2
hx:
	qw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qw {
		goto c4
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = qx
	if qx != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
c4:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	qy = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < qy {
		goto c5
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = qz
	if qz != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
c5:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dn
	A2 = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[127])))
	b1 = Fn9123(m, A3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1
	gB = 585
	if b1 == dn {
		b4 = dn
		b5 = gB
		goto k
	}
	A4 = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[181])))
	A5 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	qB = *(*int32)(unsafe.Add(a, uint32(A5)+72))
	if qB == 0 {
		goto hA
	}
	A6 = m.T0[qB].(func(*base.Module, int32, int32) int32)(m, b1, qA)
	a = m.M
	ay = A6
hB:
	if ay == 0 {
		b4 = dn
		b5 = gB
		goto k
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	qC = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < qC {
		goto c6
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = qD
	if qD != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
c6:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gD
	A8 = m.G1
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[182])))
	qE = Fn9124(m, ay, A9)
	a = m.M
	if gD <= qE {
		goto hC
	}
	gH = gD
	gI = gB
	gJ = ay
	goto c2
hA:
	A7 = m.Env.PyObject_GetAttr(m, b1, qA)
	a = m.M
	ay = A7
	goto hB
hC:
	qF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < qF {
		goto c7
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = qG
	if qG != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
c7:
	qH = 0
	if qE == qH {
		b3 = qH
		goto o
	}
	gE = 0
	Ba = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[183])))
	I = Fn9120(m, Bb, gE, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	if I != 0 {
		goto hD
	}
	b4 = gE
	b5 = 586
	goto k
Y:
	qU = 0
	i = gG
	j = gF
	e = qU
	f = qU
	k = bZ
	l = aP
	n = x
	o = y
	p = z
	q = v
	r = w
	goto c
o:
	qP = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[123])))
	Bj = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[184])))
	Bk = m.G23
	Bl = m.Env.PyDict_SetItem(m, Bi, Bj, Bk)
	a = m.M
	if 0 <= Bl {
		goto hE
	}
	gF = 590
	gG = b3
	goto Y
hD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	qI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < qI {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = qI + 1
hF:
	qJ = 587
	Bc = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[124])))
	b2 = Fn9123(m, Bd)
	a = m.M
	if b2 == 0 {
		gF = qJ
		gG = I
		goto Y
	}
	Be = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Be
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b2
	qK = 0
	do = m.Env.PyObject_VectorcallMethod(m, Bg, b+12, int32(-2147483646), qK)
	a = m.M
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9112(m, Bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = qK
	qL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < qL {
		goto c8
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = qM
	if qM != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
c8:
	if do == 0 {
		gF = qJ
		gG = I
		goto Y
	}
	qN = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < qN {
		b3 = I
		goto o
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = qO
	if qO != 0 {
		b3 = I
		goto o
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	b3 = I
	goto o
hE:
	qQ = m.G5
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	if 1073741823 < qR {
		qT = qQ
		goto hG
	}
	qS = m.G5
	*(*int32)(unsafe.Add(a, uint32(qS))) = qR + 1
	qT = qS
hG:
	cb = b3
	se = qT
	cc = bZ
	cd = aP
	ce = x
	cf = y
	cg = z
	ch = v
	ci = w
	goto db
}
