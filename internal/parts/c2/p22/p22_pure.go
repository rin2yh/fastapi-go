//go:build !arm64 && !amd64

package p22

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p21"
	"unsafe"
)

func Fn297(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn3169(m *base.Module, l0 int32) int32 {
	a := m.M
	var vG, b, vH, h5, vI, vJ, vK, h6, h7, eD, fI, h8, h9, ia, ib, ic int32
	var id, fJ, vL, vM, vN, vO, fK, ie, fL, ig, vP, ih, fM, vQ, ii, vR int32
	var ij, ik, il, im, in, io, ip, fN, ah, c6, iq, ir, fO, vS, vT, b6 int32
	var eE, bp, vU, vV, is, it, vW, iu, iv, fP, c7, vX, vY, fQ, eF, fR int32
	var fS, eG, eH, fT, fU, eI, fV, vZ, v0, iw, ix, eJ, v1, eK, iy, iz int32
	var v2, iA, iB, fW, eL, iC, iD, iE, fX, fY, iF, iG, iH, iI, iJ, fZ int32
	var iK, iL, v3, v4, v5, iM, v6, iN, v7, v8, iO, c8, iP, iQ, iR, iS int32
	var v9, wa, iT, wb, wc, f0, wd, iU, we, wf, wg, f1, wh, wi, wj, wk int32
	var f2, wl, wm, iV, wn, wo, wp, wq, wr, ws, wt, wu, f3, wv, ww, c9 int32
	var wx, aA, iW, iX, eM, iY, b7, iZ, wy, wz, wA, i0, i1, b8, i2, wB int32
	var wC, wD, i3, i4, i5, i6, i7, wE, wF, bq, i8, wG, i9, b9, ja, wH int32
	var wI, wJ, jb, jc, jd, je, jf, wK, wL, br, jg, wM, jh, ca, ji, wN int32
	var wO, wP, jj, jk, jl, jm, da, wQ, wR, wS, wT, S, db, jn, jo, jp int32
	var jq, aB, jr, cb, js, wU, wV, wW, jt, ju, cc, jv, wX, wY, wZ, jw int32
	var jx, cd, jy, w0, w1, w2, jz, jA, ce, jB, w3, w4, w5, jC, jD, cf int32
	var jE, w6, w7, w8, jF, jG, jH, jI, f4, w9, xa, xb, aC, jJ, jK, eN int32
	var jL, cg, jM, xc, xd, xe, jN, jO, ch, jP, xf, xg, xh, jQ, jR, jS int32
	var jT, eO, xi, xj, xk, xl, ai, f5, jU, jV, ci, jW, cj, jX, xm, xn int32
	var xo, jY, jZ, ck, j0, xp, xq, xr, j1, j2, cl, j3, xs, xt, xu, j4 int32
	var j5, j6, j7, eP, dc, xv, xw, xx, xy, bs, xz, j8, xA, xB, xC, j9 int32
	var ka, xD, xE, cm, kb, V, kc, kd, ke, A, kf, kg, kh, D, a7, f6 int32
	var ki, xF, xG, o, kj, kk, xH, xI, kl, km, aw, kn, ko, kp, xJ, xK int32
	var xL, kq, kr, xM, xN, xO, xP, xQ, xR, ks, xS, xT, kt, ku, kv, kw int32
	var ax, kx, ky, kz, xU, xV, xW, kA, kB, xX, xY, xZ, kC, dd, x0, x1 int32
	var x2, x3, aT, x4, de, x5, x6, x7, kD, x8, x9, kE, kF, kG, kH, ay int32
	var kI, kJ, kK, ya, yb, yc, kL, kM, yd, ye, yf, kN, df, yg, yh, yi int32
	var yj, aU, yk, dg, yl, ym, yn, kO, yo, yp, kP, kQ, kR, kS, az, kT int32
	var kU, kV, yq, yr, ys, kW, kX, yt, yu, yv, kY, dh, yw, yx, yy, yz int32
	var aV, yA, di, yB, yC, yD, kZ, yE, yF, k0, k1, k2, k3, k4, yG, yH int32
	var aW, yI, yJ, yK, dj, f7, cn, k5, k6, k7, yL, yM, yN, k8, k9, la int32
	var lb, lc, ld, le, lf, lg, lh, yO, yP, co, W, f8, li, lj, lk, eQ int32
	var z, f9, ll, lm, ln, B, lo, ga, lp, yQ, yR, n, lq, yS, yT, lr int32
	var ls, aj, gb, dk, yU, yV, yW, yX, aq, lt, yY, yZ, y0, lu, y1, y2 int32
	var y3, dl, y4, y5, y6, y7, aD, y8, lv, lw, lx, ly, lz, lA, y9, za int32
	var zb, lB, zc, zd, lC, lD, lE, lF, lG, ar, lH, ze, zf, zg, zh, as int32
	var lI, gc, lJ, zi, zj, zk, lK, lL, zl, zm, zn, gd, dm, zo, zp, zq int32
	var zr, aE, zs, lM, lN, lO, lP, lQ, lR, zt, zu, zv, lS, zw, zx, lT int32
	var lU, lV, lW, ak, ge, dn, zy, zz, zA, zB, at, lX, zC, zD, zE, lY int32
	var zF, zG, zH, do, zI, zJ, zK, zL, aF, zM, lZ, l1, l2, l3, l4, l5 int32
	var zN, zO, zP, l6, zQ, zR, l7, l8, l9, ma, gf, aX, mb, mc, zS, zT int32
	var zU, gg, dp, zV, zW, zX, zY, aY, zZ, dq, z0, z1, z2, md, z3, z4 int32
	var me, mf, mg, mh, z5, z6, aZ, z7, mi, z8, z9, dr, gh, cp, mj, mk int32
	var ml, mm, Aa, Ab, Ac, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, Ad int32
	var Ae, cq, X, mx, my, mz, mA, gi, Q, ds, mB, mC, gj, T, gk, mD int32
	var Af, Ag, E, mE, Ah, Ai, mF, mG, gl, dt, Aj, Ak, Al, Am, cr, An int32
	var gm, Ao, Ap, bt, mH, mI, Aq, Ar, As, mJ, At, Au, mK, mL, mM, mN int32
	var gn, du, Av, Aw, Ax, Ay, cs, Az, gp, AA, AB, bu, mO, mP, AC, AD int32
	var AE, mQ, AF, AG, mR, mS, mT, mU, gq, dv, AH, AI, AJ, AK, ct, AL int32
	var gr, AM, AN, bv, mV, mW, AO, AP, AQ, mX, AR, AS, mY, mZ, m0, m1 int32
	var gs, AT, AU, dw, gt, AV, AW, bw, m2, m3, AX, AY, AZ, m4, A0, A1 int32
	var m5, m6, m7, m8, m9, A2, A3, bx, A4, na, nb, A5, A6, A7, nc, nd int32
	var ne, nf, ng, nh, ni, nj, A8, A9, cu, Y, eR, nk, nl, nm, f, nn int32
	var no, np, e, nq, gu, nr, Ba, Bb, c, ns, Bc, Bd, nt, nu, Be, Bf int32
	var nv, nw, nx, Bg, Bh, ny, gv, nz, nA, Bi, Bj, cv, nB, dx, Bk, Bl int32
	var Bm, Bn, cw, nC, Bo, nD, dy, nE, nF, nG, nH, gw, Bp, Bq, by, nI int32
	var nJ, Br, Bs, Bt, nK, Bu, Bv, nL, nM, nN, nO, eS, Bw, Bx, cx, nP int32
	var dz, By, Bz, BA, BB, cy, BC, nQ, bz, nR, nS, nT, nU, BD, BE, BF int32
	var nV, BG, BH, nW, nX, nY, nZ, eT, BI, BJ, cz, gx, dA, BK, BL, BM int32
	var BN, cA, BO, n0, bA, n1, n2, n3, n4, BP, BQ, BR, n5, BS, BT, n6 int32
	var n7, n8, n9, gy, gz, dB, BU, BV, BW, BX, cB, BY, gA, BZ, B0, bB int32
	var oa, ob, B1, B2, B3, oc, B4, B5, od, oe, of, og, gB, gC, dC, B6 int32
	var B7, B8, B9, cC, Ca, gD, Cb, Cc, bC, oh, oi, Cd, Ce, Cf, oj, Cg int32
	var Ch, ok, ol, om, on, gE, gF, dD, Ci, Cj, Ck, Cl, cD, Cm, gG, Cn int32
	var Co, bD, oo, op, Cp, Cq, Cr, oq, Cs, Ct, or, os, ot, ou, gH, gI int32
	var dE, Cu, Cv, Cw, Cx, cE, Cy, gJ, Cz, CA, bE, ov, ow, CB, CC, CD int32
	var ox, CE, CF, oy, oz, oA, oB, gK, gL, dF, CG, CH, CI, CJ, cF, CK int32
	var gM, CL, CM, bF, oC, oD, CN, CO, CP, oE, CQ, CR, oF, oG, oH, oI int32
	var oJ, gN, dG, CS, CT, CU, CV, a8, CW, CX, CY, CZ, oK, C0, C1, oL int32
	var oM, oN, oO, oP, gO, dH, C2, C3, C4, C5, a9, C6, C7, C8, C9, oQ int32
	var Da, Db, oR, oS, oT, oU, oV, gP, dI, Dc, Dd, De, Df, ba, Dg, Dh int32
	var Di, Dj, oW, Dk, Dl, oX, oY, oZ, o0, gQ, gR, dJ, Dm, Dn, Do, Dp int32
	var cG, Dq, gS, Dr, Ds, bG, o1, o2, Dt, Du, Dv, o3, Dw, Dx, o4, o5 int32
	var o6, o7, o8, gT, dK, Dy, Dz, DA, DB, bb, DC, DD, DE, DF, o9, DG int32
	var DH, pa, pb, pc, pd, pe, gU, dL, DI, DJ, DK, DL, bc, DM, DN, DO int32
	var DP, pf, DQ, DR, pg, ph, pi, pj, pk, gV, dM, DS, DT, DU, DV, bd int32
	var DW, DX, DY, DZ, pl, D0, D1, pm, pn, po, pp, gW, gX, dN, D2, D3 int32
	var D4, D5, cH, D6, gY, D7, D8, bH, pq, pr, D9, Ea, Eb, ps, Ec, Ed int32
	var pt, pu, pv, pw, gZ, g0, dO, Ee, Ef, Eg, Eh, cI, Ei, g1, Ej, Ek int32
	var bI, px, py, El, Em, En, pz, Eo, Ep, pA, pB, pC, pD, g2, be, pE int32
	var Eq, Er, Es, Et, g3, dP, Eu, Ev, Ew, Ex, a0, Ey, dQ, Ez, EA, EB int32
	var pF, EC, ED, pG, pH, pI, pJ, pK, g4, dR, EE, EF, EG, EH, bf, EI int32
	var EJ, EK, EL, pL, EM, EN, pM, pN, pO, pP, pQ, g5, dS, EO, EP, EQ int32
	var ER, bg, ES, ET, EU, EV, pR, EW, EX, pS, pT, pU, pV, EY, EZ, bJ int32
	var pW, E0, pX, pY, E1, E2, E3, pZ, p0, p1, p2, p3, p4, p5, p6, p7 int32
	var E4, E5, cJ, p8, p9, Z, eU, qa, qb, qc, C, qd, qe, F, eV, g6 int32
	var qf, E6, E7, d, qg, E8, E9, qh, qi, Fa, Fb, qj, qk, ql, Fc, Fd int32
	var qm, g7, Fe, Ff, cK, qn, dT, Fg, Fh, Fi, Fj, cL, g8, Fk, qo, dU int32
	var qp, qq, qr, qs, g9, Fl, Fm, bK, qt, qu, ha, Fn, Fo, Fp, qv, Fq int32
	var Fr, qw, qx, qy, qz, qA, Fs, Ft, cM, qB, dV, Fu, Fv, Fw, Fx, cN int32
	var Fy, qC, bL, qD, qE, qF, qG, Fz, FA, FB, qH, FC, FD, qI, qJ, qK int32
	var qL, qM, qN, dW, FE, FF, FG, FH, bh, hb, FI, FJ, FK, FL, qO, FM int32
	var FN, qP, qQ, qR, qS, qT, qU, dX, FO, FP, FQ, FR, a1, hc, FS, FT int32
	var hd, qV, FU, FV, FW, qW, FX, FY, qX, qY, qZ, q0, q1, FZ, F0, cO int32
	var q2, dY, F1, F2, F3, F4, cP, he, F5, q3, bM, q4, q5, q6, q7, F6 int32
	var F7, F8, q8, F9, Ga, q9, ra, rb, rc, rd, bi, eW, re, Gb, Gc, Gd int32
	var Ge, hf, dZ, Gf, Gg, Gh, Gi, a2, Gj, d0, Gk, Gl, Gm, rf, Gn, Go int32
	var rg, rh, hg, ri, rj, rk, d1, Gp, Gq, Gr, Gs, a3, eX, Gt, Gu, hh int32
	var rl, Gv, Gw, Gx, rm, Gy, Gz, rn, ro, hi, rp, rq, GA, GB, cQ, rr int32
	var d2, GC, GD, GE, GF, cR, GG, rs, bN, rt, ru, rv, rw, GH, GI, GJ int32
	var rx, GK, GL, ry, rz, hj, rA, rB, rC, d3, GM, GN, GO, GP, bj, eY int32
	var GQ, GR, GS, GT, rD, GU, GV, rE, rF, hk, rG, rH, rI, d4, GW, GX int32
	var GY, GZ, bk, eZ, G2, G4, G5, Ha, rJ, Hb, Hc, rK, rL, hl, rM, rN int32
	var Hd, He, bO, rO, Hf, rP, rQ, Hg, Hh, Hi, hm, rR, rS, rT, rU, rV int32
	var rW, rX, rY, Hj, Hk, cS, aa, hn, rZ, r0, r1, ho, R, e0, r2, r3 int32
	var U, hp, r4, Hl, Hm, r, r5, e1, r6, Hn, Ho, r7, r8, Hp, Hq, r9 int32
	var sa, sb, Hr, Hs, sc, hq, hr, Ht, Hu, cT, sd, d5, Hv, Hw, Hx, Hy int32
	var bP, se, Hz, HA, hs, sf, sg, bQ, sh, si, sj, sk, HB, HC, HD, sl int32
	var HE, HF, sm, sn, so, sp, ht, HG, HH, cU, hu, d6, HI, HJ, HK, HL int32
	var cV, HM, sq, bR, sr, ss, st, su, HN, HO, HP, sv, HQ, HR, sw, sx int32
	var sy, sz, hv, HS, HT, cW, sA, d7, HU, HV, HW, HX, cX, HY, sB, bS int32
	var sC, sD, sE, sF, HZ, H0, H1, sG, H2, H3, sH, sI, sJ, sK, sL, d8 int32
	var H4, H5, H6, H7, bl, H8, H9, Ia, Ib, sM, Ic, Id, sN, sO, sP, sQ int32
	var sR, d9, Ie, If, Ig, Ih, a4, Ii, Ij, hw, sS, Ik, Il, Im, sT, In int32
	var Io, sU, sV, sW, sX, sY, ea, Ip, Iq, Ir, Is, a5, It, Iu, hx, sZ int32
	var Iv, Iw, Ix, s0, Iy, Iz, s1, s2, s3, s4, IA, IB, bT, IC, s5, s6 int32
	var ID, IE, IF, s7, s8, s9, ta, tb, tc, td, te, IG, IH, bm, II, tf int32
	var IJ, tg, IK, IL, bU, th, ti, IM, IN, eb, tj, e2, tk, tl, tm, tn int32
	var to, tp, IO, IP, bn, IQ, tq, IR, tr, IS, IT, bV, ts, tt, IU, IV int32
	var ec, hy, tu, e3, tv, tw, tx, ty, tz, tA, IW, IX, bo, IY, tB, IZ int32
	var tC, I0, I1, bW, tD, tE, I2, I3, ed, tF, e4, tG, tH, tI, tJ, tK int32
	var tL, cY, tM, tN, I4, I5, I6, tO, tP, bX, bY, bZ, tQ, tR, tS, tT int32
	var tU, ee, aG, aH, aI, aJ, aK, tV, tW, tX, tY, tZ, t0, t1, hz, t2 int32
	var t3, t4, t5, t6, t7, t8, t9, ua, ub, e5, uc, ud, ue, uf, ug, uh int32
	var ui, uj, uk, ul, um, un, uo, up, uq, ur, us, ut, uu, uv, uw, ux int32
	var uy, uz, uA, e6, e7, e8, e9, fa, fb, fc, hA, uB, cZ, c0, c1, c2 int32
	var c3, uC, au, av, uD, hB, hC, hD, hE, hF, hG, hH, uE, uF, uG, b0 int32
	var b1, b2, b3, hI, uH, uI, uJ, uK, fd, fe, ff, fg, uL, uM, uN, uO int32
	var uP, uQ, uR, ef, hJ, uS, uT, uU, uV, uW, uX, uY, uZ, u0, u1, u2 int32
	var u3, u4, u5, u6, u7, hK, fh, fi, fj, fk, fl, fm, al, am, an, ao int32
	var ap, u8, fn, fo, fp, u9, va, vb, eg, eh, ei, ej, ek, hL, hM, hN int32
	var hO, fq, s, t, u, v, w, x, y, vc, ab, ac, ad, ae, vd, af int32
	var ag, hP, hQ, hR, hS, h, i, j, g, k, l, ve, vf, a6, G, H int32
	var I, J, K, L, N, O, P, vg, vh, hT, hU, hV, hW, hX, hY, hZ int32
	var h0, aL, aM, aN, aO, aP, aQ, aR, aS, vi, vj, el, em, en, eo, ep int32
	var eq, er, fr, fs, ft, fu, fv, fw, fx, vk, vl, es, et, eu, ev, ew int32
	var ex, fy, fz, fA, fB, fC, fD, vm, vn, ey, ez, b4, eA, b5, vo, vp int32
	var vq, vr, fE, fF, fG, vs, vt, eB, eC, c4, c5, vu, vv, vw, I7, I8 int32
	var I9, h1, h2, vx, vy, vz, vA, p, q, Ja, vB, Jb, Jc, h3, vC, fH int32
	var Jd, vD, vE, Je, Jf, Jg, Jh, Ji, Jj, vF, h4 int32
	var Jk int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vP, xz, x4, yk, yA, yI, y8, zs, zM, zZ, z7, An, Az, AL, A4, Bo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = BC, BO, BY, Ca, Cm, Cy, CK, CW, C6, Dg, Dq, DC, DM, DW, D6, Ei
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ey, EI, ES, E0, Fk, Fy, FI, FS, F5, Gj, Gt, GG, GQ, G2, Hf, Hz
	_, _, _, _, _, _ = HM, HY, H8, Ii, It, IC
	vG = m.G0
	b = vG - 256
	m.G0 = b
	vH = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[0])))
	if h5 == 0 {
		goto dg
	}
	if h5 != l0 {
		goto dh
	}
	h4 = 0
L:
	m.G0 = b + 256
	return h4
dg:
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h6 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h6 + 1
di:
	h7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[0]))) = l0
	eD = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[1]))) = eD
	fI = 0
	if eD != 0 {
		goto dj
	}
	p = fI
	q = 1
b:
	Ja = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[0])))
	if vB == 0 {
		goto dk
	}
	Jb = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[1])))
	if p^1|base.B2i32(Jc == 0) != 0 {
		fH = vB
		goto dl
	}
	h3 = m.G1
	Fn3186(m, h3+24578, q, h3+2222)
	a = m.M
	vC = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[0])))
	if vC == 0 {
		goto k
	}
	fH = vC
dl:
	Jd = m.G1
	*(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[0]))) = 0
	vD = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < vD {
		goto k
	}
	vE = vD + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = vE
	if vE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
k:
	Ji = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[0])))
	if Jj != 0 {
		goto dm
	}
	vF = -1
dn:
	h4 = vF
	goto L
dh:
	vI = m.G1
	vJ = m.G6
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	m.Env.PyErr_SetString(m, vK, vI+118454)
	a = m.M
	h4 = -1
	goto L
dj:
	h8 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < h8 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = h8 + 1
do:
	h9 = m.G1
	ia = m.Env.PyImport_AddModuleRef(m, h9+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[2]))) = ia
	if ia == 0 {
		p = fI
		q = 1
		goto b
	}
	ib = m.G1
	ic = m.Env.PyImport_AddModuleRef(m, ib+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[3]))) = ic
	if ic == 0 {
		p = fI
		q = 1
		goto b
	}
	id = 0
	fJ = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[0])))
	vM = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[2])))
	vN = m.Env.PyObject_SetAttrString(m, vL, fJ+93996, vM)
	a = m.M
	if !(id <= vN) {
		p = id
		q = 1
		goto b
	}
	vO = m.G7
	fK = *(*int32)(unsafe.Add(a, uint32(vO)))
	if fK&-65536 == 51314688 {
		goto dp
	}
	ie = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(fK) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(fK)>>(uint(ie)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	fL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fL + 24583
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fL + 53884
	ig = b + 48
	vP = m.Env.PyOS_snprintf(m, ig, int32(200), fL+71310, b+ie)
	a = m.M
	ih = 1
	fM = 0
	vQ = m.Env.PyErr_WarnEx(m, fM, ig, ih)
	a = m.M
	if vQ < fM {
		p = fM
		q = ih
		goto b
	}
dp:
	ii = 0
	vR = m.G1
	ij = m.Env.PyTuple_New(m, ii)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[4]))) = ij
	if ij == 0 {
		p = ii
		q = 1
		goto b
	}
	ik = 0
	il = m.G1
	im = m.Env.PyBytes_FromStringAndSize(m, il+122704, ik)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[5]))) = im
	if im == 0 {
		p = ik
		q = 1
		goto b
	}
	in = 0
	io = m.G1
	ip = m.Env.PyUnicode_FromStringAndSize(m, io+122704, in)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[6]))) = ip
	if ip == 0 {
		p = in
		q = 1
		goto b
	}
	fN = 0
	ah = m.Env.PyBytes_FromStringAndSize(m, fN, int32(5749))
	a = m.M
	if ah == fN {
		p = fN
		q = 1
		goto b
	}
	c6 = ah + 16
	iq = 0
	ir = iq
	fO = iq
dq:
	vS = m.G1
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(vS+251408+fO))))
	b6 = ir
	eE = vT | 65280
	bp = fO + 1
dr:
	if eE&1 == 0 {
		goto ds
	}
	vU = m.G1
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(vU+251408+bp))))
	*(*uint8)(unsafe.Add(a, uint32(c6+b6))) = uint8(vV)
	is = 1
	eG = b6 + is
	eH = bp + is
dt:
	if 5749 <= uint32(eG) {
		goto du
	}
	if eE&512 == 0 {
		ir = eG
		fO = eH
		goto dq
	}
	b6 = eG
	eE = int32(uint32(eE) >> 1)
	bp = eH
	goto dr
du:
	if eH != 3567 {
		goto dv
	}
	fT = 0
	fU = fT
	eI = fT
	fV = fT
dw:
	vZ = m.G1
	v0 = int32(*(*uint16)(unsafe.Add(a, uint32(vZ+250240+eI))))
	iw = v0 & 511
	ix = 0
	eJ = m.Env.PyUnicode_DecodeUTF8(m, c6+fU, iw, ix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eJ
	if eJ == ix {
		eK = eJ
		goto M
	}
	if uint32(fV) < 30 {
		eK = eJ
		goto M
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eK = v1
M:
	if eK != 0 {
		goto dx
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iy {
		goto N
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iz
	if iz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
N:
	p = 0
	q = 1
	goto b
ds:
	it = bp + 2
	vW = m.G1
	iu = vW + 251408 + bp
	iv = int32(*(*int8)(unsafe.Add(a, uint32(iu))))
	fP = iv & 255
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(iu+1))))
	if iv <= -1 {
		goto dy
	}
	fQ = it
	eF = c7
	fR = fP
O:
	fS = eF + 3
	if fS == 0 {
		goto dz
	}
	base.MemoryCopy(m, c6+b6, c6+(b6-(fR+eF))+-3, fS)
dz:
	eG = fS + b6
	eH = fQ
	goto dt
dy:
	if !(base.I32_extend8_s(c7) < 0) {
		fQ = it
		eF = c7 & 31
		fR = c7<<2&384 + fP
		goto O
	}
	vX = m.G1
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(vX+251408+bp+2))))
	fQ = bp + 3
	eF = vY
	fR = c7<<7&16256 + fP
	goto O
P:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	p = vz
	q = vA
	goto b
dv:
	I7 = m.G1
	I8 = m.G6
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)))
	m.Env.PyErr_SetString(m, I9, I7+70322)
	a = m.M
	h1 = 1
	h2 = 0
	vx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < vx {
		p = h2
		q = h1
		goto b
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = vy
	if vy != 0 {
		p = h2
		q = h1
		goto b
	}
	vz = h2
	vA = h1
	goto P
dA:
	fW = iA
	eL = -164
dB:
	iC = m.G1
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(iC+251232+eL+164))))
	iE = m.Env.PyBytes_FromStringAndSize(m, c6+fW, iD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iC+922356+eL+1500))) = iE
	if iE != 0 {
		goto dC
	}
	fX = 1
	fY = 0
	iF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iF {
		p = fY
		q = fX
		goto b
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iG
	if iG == 0 {
		vz = fY
		vA = fX
		goto P
	}
	p = fY
	q = fX
	goto b
dx:
	v2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(v2+922356+eI+352))) = eK
	iA = fU + iw
	iB = fV + 1
	if iB != 246 {
		fU = iA
		eI = eI + 4
		fV = iB
		goto dw
	}
	goto dA
dD:
	iI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iI {
		goto Q
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iJ
	if iJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Q:
	fZ = 352
dE:
	iK = 1
	iL = 0
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3+922356+fZ)))
	v5 = m.Env.PyObject_Hash(m, v4)
	a = m.M
	if v5 == -1 {
		p = iL
		q = iK
		goto b
	}
	iM = fZ + 4
	if iM != 1500 {
		fZ = iM
		goto dE
	}
	v6 = m.G1
	iN = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[7]))) = iN
	if iN == 0 {
		p = iL
		q = iK
		goto b
	}
	v7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if v7 != 0 {
		goto g
	}
	v8 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = v8
	iO = 1
	c8 = m.Env.PyTuple_Pack(m, iO, b)
	a = m.M
	if c8 == 0 {
		goto dF
	}
	iP = m.G1
	iQ = Fn3170(m, 0, iP+777040, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[8]))) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < iR {
		iT = iQ
		goto dG
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = iS
	if iS != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
dH:
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[8])))
	iT = wa
dG:
	if iT != 0 {
		goto R
	}
dF:
	wb = m.Env.PyErr_Occurred(m)
	a = m.M
	if wb == 0 {
		goto R
	}
	p = iO
	q = 1
	goto b
dC:
	iH = eL + 4
	if iH != 0 {
		fW = fW + iD
		eL = iH
		goto dB
	}
	goto dD
g:
	vw = 1
	p = vw
	q = vw
	goto b
R:
	wc = m.Env.PyErr_Occurred(m)
	a = m.M
	if wc != 0 {
		goto g
	}
	f0 = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[8])))
	iU = Fn3170(m, wd, f0+777128, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[9]))) = iU
	if iU != 0 {
		goto dI
	}
	we = m.Env.PyErr_Occurred(m)
	a = m.M
	if we != 0 {
		goto g
	}
dI:
	wf = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[10])))
	if wg == 0 {
		goto dJ
	}
	f1 = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[0])))
	wi = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[11])))
	wj = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[12])))
	wk = m.Env.PyObject_SetAttr(m, wh, wi, wj)
	a = m.M
	if wk < 0 {
		goto g
	}
dJ:
	f2 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if f2 == 0 {
		goto g
	}
	wl = m.G1
	wm = m.Env.PyDict_GetItemString(m, f2, wl+24583)
	a = m.M
	if wm != 0 {
		goto dK
	}
	iV = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[0])))
	wo = m.Env.PyDict_SetItemString(m, f2, iV+24583, wn)
	a = m.M
	if wo < 0 {
		goto g
	}
dK:
	wp = Fn3171(m)
	a = m.M
	if wp < 0 {
		goto g
	}
	wq = Fn3172(m)
	a = m.M
	if wq < 0 {
		goto g
	}
	wr = Fn3173(m)
	a = m.M
	if wr < 0 {
		goto g
	}
	ws = Fn3174(m)
	a = m.M
	if ws < 0 {
		goto g
	}
	wt = Fn3175(m)
	a = m.M
	if wt < 0 {
		goto g
	}
	wu = Fn3176(m)
	a = m.M
	if wu < 0 {
		goto g
	}
	f3 = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wv
	ww = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ww
	c9 = 1
	wx = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[15])))
	aA = Fn3177(m, wx, b+48, 2)
	a = m.M
	if aA == 0 {
		p = c9
		q = 13
		goto b
	}
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[14])))
	eM = 13
	iY = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[13])))
	b7 = Fn3178(m, aA, iY)
	a = m.M
	if b7 == 0 {
		af = eM
		ag = aA
		goto e
	}
	iZ = 0
	wy = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[1])))
	wA = m.Env.PyDict_SetItem(m, wz, iY, b7)
	a = m.M
	if wA < iZ {
		ab = b7
		ac = eM
		ad = aA
		ae = iZ
		goto f
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < i0 {
		goto S
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = i1
	if i1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
S:
	b8 = Fn3178(m, aA, iX)
	a = m.M
	if b8 == 0 {
		af = eM
		ag = aA
		goto e
	}
	i2 = 0
	wB = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[1])))
	wD = m.Env.PyDict_SetItem(m, wC, iX, b8)
	a = m.M
	if wD < i2 {
		ab = b8
		ac = eM
		ad = aA
		ae = i2
		goto f
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < i3 {
		goto T
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = i4
	if i4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
T:
	i5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i5 {
		goto U
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i6
	if i6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
U:
	i7 = m.G1
	wE = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wE
	wF = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[17])))
	bq = Fn3177(m, wF, b+48, 1)
	a = m.M
	if bq != 0 {
		goto dL
	}
	p = 1
	q = 14
	goto b
s:
	vu = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < vu {
		p = c9
		q = c4
		goto b
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = vv
	if vv != 0 {
		p = c9
		q = c4
		goto b
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	p = c9
	q = c4
	goto b
t:
	if eC == 0 {
		p = c9
		q = eB
		goto b
	}
	c4 = eB
	c5 = eC
	goto s
V:
	vs = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < vs {
		eB = fE
		eC = fG
		goto t
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = vt
	if vt != 0 {
		eB = fE
		eC = fG
		goto t
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
	eB = fE
	eC = fG
	goto t
u:
	if b5 == 0 {
		goto B
	}
	vo = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < vo {
		goto B
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = vp
	if vp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
B:
	if b4 == 0 {
		goto C
	}
	vq = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < vq {
		goto C
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = vr
	if vr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
C:
	if ez == 0 {
		eB = ey
		eC = eA
		goto t
	}
	fE = ey
	fF = ez
	fG = eA
	goto V
W:
	vm = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < vm {
		ey = fy
		ez = fz
		b4 = fB
		eA = fC
		b5 = fD
		goto u
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = vn
	if vn != 0 {
		ey = fy
		ez = fz
		b4 = fB
		eA = fC
		b5 = fD
		goto u
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
	ey = fy
	ez = fz
	b4 = fB
	eA = fC
	b5 = fD
	goto u
v:
	if eu == 0 {
		ey = es
		ez = et
		b4 = ev
		eA = ew
		b5 = ex
		goto u
	}
	fy = es
	fz = et
	fA = eu
	fB = ev
	fC = ew
	fD = ex
	goto W
X:
	vk = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < vk {
		es = fr
		et = ft
		eu = fu
		ev = fv
		ew = fw
		ex = fx
		goto v
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = vl
	if vl != 0 {
		es = fr
		et = ft
		eu = fu
		ev = fv
		ew = fw
		ex = fx
		goto v
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
	es = fr
	et = ft
	eu = fu
	ev = fv
	ew = fw
	ex = fx
	goto v
w:
	if em == 0 {
		es = el
		et = en
		eu = eo
		ev = ep
		ew = eq
		ex = er
		goto v
	}
	fr = el
	fs = em
	ft = en
	fu = eo
	fv = ep
	fw = eq
	fx = er
	goto X
l:
	vi = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < vi {
		el = aL
		em = aM
		en = aN
		eo = aP
		ep = aQ
		eq = aR
		er = aS
		goto w
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = vj
	if vj != 0 {
		el = aL
		em = aM
		en = aN
		eo = aP
		ep = aQ
		eq = aR
		er = aS
		goto w
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	el = aL
	em = aM
	en = aN
	eo = aP
	ep = aQ
	eq = aR
	er = aS
	goto w
Y:
	if hW == 0 {
		el = hT
		em = hU
		en = hV
		eo = hX
		ep = hY
		eq = hZ
		er = h0
		goto w
	}
	aL = hT
	aM = hU
	aN = hV
	aO = hW
	aP = hX
	aQ = hY
	aR = hZ
	aS = h0
	goto l
d:
	vg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < vg {
		goto Z
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = vh
	if vh != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Z:
	hT = H
	hU = I
	hV = O
	hW = J
	hX = K
	hY = N
	hZ = P
	h0 = L
	goto Y
a:
	ve = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ve {
		goto aa
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = vf
	if vf != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	a6 = 0
	if h == a6 {
		hT = i
		hU = j
		hV = a6
		hW = k
		hX = l
		hY = a6
		hZ = a6
		h0 = a6
		goto Y
	}
	G = h
	H = i
	I = j
	J = k
	K = l
	L = a6
	N = a6
	O = a6
	P = a6
	goto d
D:
	hS = 0
	h = hS
	i = hP
	j = hS
	g = hQ
	k = hS
	l = hR
	goto a
e:
	hP = af
	hQ = ag
	hR = 0
	goto D
f:
	vd = 0
	h = ab
	i = ac
	j = vd
	g = ad
	k = vd
	l = ae
	goto a
dL:
	i8 = 14
	wG = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[16])))
	b9 = Fn3178(m, bq, i9)
	a = m.M
	if b9 == 0 {
		af = i8
		ag = bq
		goto e
	}
	ja = 0
	wH = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[1])))
	wJ = m.Env.PyDict_SetItem(m, wI, i9, b9)
	a = m.M
	if wJ < ja {
		ab = b9
		ac = i8
		ad = bq
		ae = ja
		goto f
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jb {
		goto ab
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jc
	if jc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ab:
	jd = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jd {
		goto ac
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = je
	if je != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ac:
	jf = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wK
	wL = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[19])))
	br = Fn3177(m, wL, b+48, 1)
	a = m.M
	if br == 0 {
		p = 1
		q = 15
		goto b
	}
	jg = 15
	wM = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[18])))
	ca = Fn3178(m, br, jh)
	a = m.M
	if ca == 0 {
		af = jg
		ag = br
		goto e
	}
	ji = 0
	wN = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[1])))
	wP = m.Env.PyDict_SetItem(m, wO, jh, ca)
	a = m.M
	if wP < ji {
		ab = ca
		ac = jg
		ad = br
		ae = ji
		goto f
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jj {
		goto ad
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jk
	if jk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ad:
	jl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jl {
		goto ae
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jm
	if jm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ae:
	da = m.G1
	Jk = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Jk
	wQ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wQ
	wR = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = wR
	wS = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wS
	wT = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[24])))
	S = Fn3177(m, wT, b+48, 5)
	a = m.M
	if S == 0 {
		p = 1
		q = 16
		goto b
	}
	db = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[23])))
	jo = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[22])))
	jp = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[21])))
	jq = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[25])))
	aB = 16
	jr = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[20])))
	cb = Fn3178(m, S, jr)
	a = m.M
	if cb == 0 {
		af = aB
		ag = S
		goto e
	}
	js = 0
	wU = m.G1
	wV = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[1])))
	wW = m.Env.PyDict_SetItem(m, wV, jr, cb)
	a = m.M
	if wW < js {
		ab = cb
		ac = aB
		ad = S
		ae = js
		goto f
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jt {
		goto af
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ju
	if ju != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
af:
	cc = Fn3178(m, S, jq)
	a = m.M
	if cc == 0 {
		af = aB
		ag = S
		goto e
	}
	jv = 0
	wX = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[1])))
	wZ = m.Env.PyDict_SetItem(m, wY, jq, cc)
	a = m.M
	if wZ < jv {
		ab = cc
		ac = aB
		ad = S
		ae = jv
		goto f
	}
	jw = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jw {
		goto ag
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jx
	if jx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ag:
	cd = Fn3178(m, S, jp)
	a = m.M
	if cd == 0 {
		af = aB
		ag = S
		goto e
	}
	jy = 0
	w0 = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[1])))
	w2 = m.Env.PyDict_SetItem(m, w1, jp, cd)
	a = m.M
	if w2 < jy {
		ab = cd
		ac = aB
		ad = S
		ae = jy
		goto f
	}
	jz = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jz {
		goto ah
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jA
	if jA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ah:
	ce = Fn3178(m, S, jo)
	a = m.M
	if ce == 0 {
		af = aB
		ag = S
		goto e
	}
	jB = 0
	w3 = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[1])))
	w5 = m.Env.PyDict_SetItem(m, w4, jo, ce)
	a = m.M
	if w5 < jB {
		ab = ce
		ac = aB
		ad = S
		ae = jB
		goto f
	}
	jC = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jC {
		goto ai
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jD
	if jD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ai:
	cf = Fn3178(m, S, jn)
	a = m.M
	if cf == 0 {
		af = aB
		ag = S
		goto e
	}
	jE = 0
	w6 = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[1])))
	w8 = m.Env.PyDict_SetItem(m, w7, jn, cf)
	a = m.M
	if w8 < jE {
		ab = cf
		ac = aB
		ad = S
		ae = jE
		goto f
	}
	jF = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jF {
		goto aj
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jG
	if jG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aj:
	jH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jH {
		goto ak
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jI
	if jI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	f4 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w9
	xa = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xa
	xb = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[28])))
	aC = Fn3177(m, xb, b+48, 2)
	a = m.M
	if aC == 0 {
		p = 1
		q = 18
		goto b
	}
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[27])))
	eN = 18
	jL = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[26])))
	cg = Fn3178(m, aC, jL)
	a = m.M
	if cg == 0 {
		af = eN
		ag = aC
		goto e
	}
	jM = 0
	xc = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[1])))
	xe = m.Env.PyDict_SetItem(m, xd, jL, cg)
	a = m.M
	if xe < jM {
		ab = cg
		ac = eN
		ad = aC
		ae = jM
		goto f
	}
	jN = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jN {
		goto al
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jO
	if jO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
al:
	ch = Fn3178(m, aC, jK)
	a = m.M
	if ch == 0 {
		af = eN
		ag = aC
		goto e
	}
	jP = 0
	xf = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[1])))
	xh = m.Env.PyDict_SetItem(m, xg, jK, ch)
	a = m.M
	if xh < jP {
		ab = ch
		ac = eN
		ad = aC
		ae = jP
		goto f
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jQ {
		goto am
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jR
	if jR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
am:
	jS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jS {
		goto an
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jT
	if jT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
an:
	eO = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xi
	xj = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xj
	xk = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xk
	xl = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[32])))
	ai = Fn3177(m, xl, b+48, 3)
	a = m.M
	if ai == 0 {
		p = 1
		q = 19
		goto b
	}
	f5 = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[31])))
	jV = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[30])))
	ci = 19
	jW = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[29])))
	cj = Fn3178(m, ai, jW)
	a = m.M
	if cj == 0 {
		af = ci
		ag = ai
		goto e
	}
	jX = 0
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[1])))
	xo = m.Env.PyDict_SetItem(m, xn, jW, cj)
	a = m.M
	if xo < jX {
		ab = cj
		ac = ci
		ad = ai
		ae = jX
		goto f
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jY {
		goto ao
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jZ
	if jZ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
ao:
	ck = Fn3178(m, ai, jV)
	a = m.M
	if ck == 0 {
		af = ci
		ag = ai
		goto e
	}
	j0 = 0
	xp = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[1])))
	xr = m.Env.PyDict_SetItem(m, xq, jV, ck)
	a = m.M
	if xr < j0 {
		ab = ck
		ac = ci
		ad = ai
		ae = j0
		goto f
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < j1 {
		goto ap
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = j2
	if j2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ap:
	cl = Fn3178(m, ai, jU)
	a = m.M
	if cl == 0 {
		af = ci
		ag = ai
		goto e
	}
	j3 = 0
	xs = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[1])))
	xu = m.Env.PyDict_SetItem(m, xt, jU, cl)
	a = m.M
	if xu < j3 {
		ab = cl
		ac = ci
		ad = ai
		ae = j3
		goto f
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < j4 {
		goto aq
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = j5
	if j5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aq:
	j6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < j6 {
		goto ar
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = j7
	if j7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ar:
	eP = 0
	dc = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[33])))
	xw = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[34])))
	xx = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[1])))
	xy = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[35])))
	bs = Fn3179(m, dc+776288, eP, xv, xw, xx, xy)
	a = m.M
	if bs == 0 {
		p = 1
		q = 22
		goto b
	}
	xz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	j8 = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[1])))
	xB = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[33])))
	xC = m.Env.PyDict_SetItem(m, xA, xB, bs)
	a = m.M
	if !(0 <= xC) {
		hP = 22
		hQ = bs
		hR = eP
		goto D
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < j9 {
		goto as
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ka
	if ka != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
as:
	xD = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[30])))
	cm = Fn3180(m, xE)
	a = m.M
	if cm == 0 {
		p = 1
		q = 38
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cm
	kb = 38
	V = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if V == 0 {
		hP = kb
		hQ = cm
		hR = eP
		goto D
	}
	kc = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < kc {
		goto at
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kd
	if kd != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
at:
	ke = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ke {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ke + 1
dM:
	A = Fn3181(m, V)
	a = m.M
	if A == 0 {
		kf = 0
		h = V
		i = kb
		j = kf
		g = V
		k = kf
		l = eP
		goto a
	}
	kg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kg {
		goto au
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kh
	if kh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
au:
	D = Fn3182(m, A)
	a = m.M
	if D != 0 {
		goto dN
	}
	hM = V
	hN = 38
	hO = A
av:
	fq = 0
	s = hM
	t = hN
	u = fq
	v = hO
	w = fq
	x = fq
	y = fq
c:
	vc = 0
	G = s
	H = t
	I = u
	J = v
	K = w
	L = x
	N = y
	O = vc
	P = vc
	goto d
dN:
	a7 = 38
	f6 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[36])))
	xF = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[34])))
	xG = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[37])))
	o = Fn3183(m, D, A, ki, ki, xF, xG)
	a = m.M
	if o == 0 {
		kj = 0
		h = V
		i = a7
		j = kj
		g = D
		k = A
		l = kj
		goto a
	}
	if A == V {
		goto dO
	}
	kk = 0
	xH = m.G1
	xI = m.Env.PyDict_SetItemString(m, o, xH+95045, V)
	a = m.M
	if xI < kk {
		h = V
		i = a7
		j = o
		g = D
		k = A
		l = kk
		goto a
	}
dO:
	kl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kl {
		goto aw
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = km
	if km != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aw:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		kn = 0
		h = kn
		i = a7
		j = o
		g = D
		k = A
		l = kn
		goto a
	}
	ko = 0
	kp = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[38])))
	xK = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[39])))
	xL = m.Env.PyDict_SetItem(m, aw, xJ, xK)
	a = m.M
	if xL < ko {
		h = aw
		i = a7
		j = o
		g = D
		k = A
		l = ko
		goto a
	}
	kq = 0
	kr = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[40])))
	xN = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[41])))
	xO = m.Env.PyDict_SetItem(m, aw, xM, xN)
	a = m.M
	if xO < kq {
		h = aw
		i = a7
		j = o
		g = D
		k = A
		l = kq
		goto a
	}
	xP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	xQ = m.G9
	xR = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[42])))
	if xP != xQ {
		goto dP
	}
	xS = m.Env.PyDict_SetItem(m, o, ks, aw)
	a = m.M
	kt = xS
dQ:
	ku = 0
	if kt < ku {
		h = aw
		i = a7
		j = o
		g = D
		k = A
		l = ku
		goto a
	}
	kv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kv {
		goto ax
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kw
	if kw != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ax:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax != 0 {
		goto dR
	}
	kx = 0
	h = kx
	i = 48
	j = o
	g = D
	k = A
	l = kx
	goto a
dP:
	xT = m.Env.PyObject_SetItem(m, o, ks, aw)
	a = m.M
	kt = xT
	goto dQ
dR:
	ky = 0
	kz = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[43])))
	xV = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[39])))
	xW = m.Env.PyDict_SetItem(m, ax, xU, xV)
	a = m.M
	if !(ky <= xW) {
		h = ax
		i = 48
		j = o
		g = D
		k = A
		l = ky
		goto a
	}
	kA = 0
	kB = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[44])))
	xY = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[45])))
	xZ = m.Env.PyDict_SetItem(m, ax, xX, xY)
	a = m.M
	if !(kA <= xZ) {
		h = ax
		i = 48
		j = o
		g = D
		k = A
		l = kA
		goto a
	}
	kC = 0
	dd = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[46])))
	x1 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[34])))
	x2 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[1])))
	x3 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[47])))
	aT = Fn3179(m, dd+776304, kC, x0, x1, x2, x3)
	a = m.M
	if aT == 0 {
		h = ax
		i = 48
		j = o
		g = D
		k = A
		l = kC
		goto a
	}
	x4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = ax
	de = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < de {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = de + 1
	if de == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = de
	if de != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
E:
	x5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	x6 = m.G9
	x7 = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[48])))
	if x5 != x6 {
		goto dS
	}
	x8 = m.Env.PyDict_SetItem(m, o, kD, aT)
	a = m.M
	kE = x8
dT:
	kF = 0
	if kF <= kE {
		goto dU
	}
	h = kF
	i = 48
	j = o
	g = D
	k = A
	l = aT
	goto a
dS:
	x9 = m.Env.PyObject_SetItem(m, o, kD, aT)
	a = m.M
	kE = x9
	goto dT
dU:
	kG = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kG {
		goto ay
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kH
	if kH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ay:
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		kI = 0
		h = kI
		i = 49
		j = o
		g = D
		k = A
		l = kI
		goto a
	}
	kJ = 0
	kK = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[43])))
	yb = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[39])))
	yc = m.Env.PyDict_SetItem(m, ay, ya, yb)
	a = m.M
	if !(kJ <= yc) {
		h = kJ
		i = 49
		j = o
		g = D
		k = A
		l = ay
		goto a
	}
	kL = 0
	kM = m.G1
	yd = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[44])))
	ye = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[45])))
	yf = m.Env.PyDict_SetItem(m, ay, yd, ye)
	a = m.M
	if !(kL <= yf) {
		h = kL
		i = 49
		j = o
		g = D
		k = A
		l = ay
		goto a
	}
	kN = 0
	df = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[49])))
	yh = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[34])))
	yi = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[1])))
	yj = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[50])))
	aU = Fn3179(m, df+776320, kN, yg, yh, yi, yj)
	a = m.M
	if aU == 0 {
		h = kN
		i = 49
		j = o
		g = D
		k = A
		l = ay
		goto a
	}
	yk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+76)) = ay
	dg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dg {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dg + 1
	if dg == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dg
	if dg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
F:
	yl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ym = m.G9
	yn = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[51])))
	if yl != ym {
		goto dV
	}
	yo = m.Env.PyDict_SetItem(m, o, kO, aU)
	a = m.M
	kP = yo
dW:
	kQ = 0
	if kQ <= kP {
		goto dX
	}
	h = aU
	i = 49
	j = o
	g = D
	k = A
	l = kQ
	goto a
dV:
	yp = m.Env.PyObject_SetItem(m, o, kO, aU)
	a = m.M
	kP = yp
	goto dW
dX:
	kR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kR {
		goto az
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kS
	if kS != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
az:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		kT = 0
		h = kT
		i = 50
		j = o
		g = D
		k = A
		l = kT
		goto a
	}
	kU = 0
	kV = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[43])))
	yr = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[39])))
	ys = m.Env.PyDict_SetItem(m, az, yq, yr)
	a = m.M
	if !(kU <= ys) {
		h = az
		i = 50
		j = o
		g = D
		k = A
		l = kU
		goto a
	}
	kW = 0
	kX = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[44])))
	yu = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[39])))
	yv = m.Env.PyDict_SetItem(m, az, yt, yu)
	a = m.M
	if !(kW <= yv) {
		h = az
		i = 50
		j = o
		g = D
		k = A
		l = kW
		goto a
	}
	kY = 0
	dh = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[52])))
	yx = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[34])))
	yy = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[1])))
	yz = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[53])))
	aV = Fn3179(m, dh+776336, kY, yw, yx, yy, yz)
	a = m.M
	if aV == 0 {
		h = az
		i = 50
		j = o
		g = D
		k = A
		l = kY
		goto a
	}
	yA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = az
	di = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < di {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = di + 1
	if di == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = di
	if di != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
G:
	yB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	yC = m.G9
	yD = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[54])))
	if yB != yC {
		goto dY
	}
	yE = m.Env.PyDict_SetItem(m, o, kZ, aV)
	a = m.M
	k0 = yE
dZ:
	k1 = 0
	if k1 <= k0 {
		goto d0
	}
	h = k1
	i = 50
	j = o
	g = D
	k = A
	l = aV
	goto a
dY:
	yF = m.Env.PyObject_SetItem(m, o, kZ, aV)
	a = m.M
	k0 = yF
	goto dZ
d0:
	k2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < k2 {
		goto aA
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = k3
	if k3 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aA:
	k4 = 0
	yG = m.G1
	yH = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[36])))
	aW = Fn3184(m, D, yH, A, o)
	a = m.M
	if aW == 0 {
		h = k4
		i = a7
		j = o
		g = D
		k = A
		l = 0
		goto a
	}
	yI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	yJ = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[31])))
	dj = Fn3180(m, yK)
	a = m.M
	if dj == 0 {
		h = k4
		i = 37
		j = o
		g = D
		k = A
		l = aW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f7
	cn = Fn3185(m, dj, b+52, -2147483647, f7)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < k5 {
		goto aB
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = k6
	if k6 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
aB:
	if cn == 0 {
		h = f7
		i = 37
		j = o
		g = D
		k = A
		l = aW
		goto a
	}
	k7 = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[1])))
	yM = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[36])))
	yN = m.Env.PyDict_SetItem(m, yL, yM, cn)
	a = m.M
	if !(0 <= yN) {
		h = cn
		i = a7
		j = o
		g = D
		k = A
		l = aW
		goto a
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < k8 {
		goto aC
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = k9
	if k9 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aC:
	la = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < la {
		goto aD
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = lb
	if lb != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aD:
	lc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lc {
		goto aE
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ld
	if ld != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aE:
	le = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < le {
		goto aF
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lf
	if lf != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aF:
	lg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lg {
		goto aG
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lh
	if lh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aG:
	yO = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[30])))
	co = Fn3180(m, yP)
	a = m.M
	if co == 0 {
		p = 1
		q = 54
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	W = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if W != 0 {
		goto d1
	}
	f8 = 0
	aG = 54
	aH = f8
	aI = co
	aJ = f8
	aK = f8
j:
	tV = aG
	tW = aH
	tX = aI
	tY = aJ
	tZ = aK
	t0 = 0
d2:
	t1 = 0
	aL = tV
	aM = t1
	aN = tW
	aO = tX
	aP = t1
	aQ = tY
	aR = tZ
	aS = t0
	goto l
p:
	hL = 0
	aL = eg
	aM = eh
	aN = hL
	aO = ei
	aP = ej
	aQ = hL
	aR = ek
	aS = hL
	goto l
aH:
	eg = vb
	eh = z
	ei = B
	ej = n
	ek = 0
	goto p
aI:
	va = 0
	aL = lG
	aM = z
	aN = va
	aO = B
	aP = n
	aQ = ar
	aR = lH
	aS = va
	goto l
x:
	u9 = 0
	aL = fn
	aM = z
	aN = u9
	aO = B
	aP = n
	aQ = fo
	aR = fp
	aS = u9
	goto l
h:
	u8 = 0
	s = al
	t = am
	u = an
	v = ao
	w = ap
	x = u8
	y = u8
	goto c
y:
	s = fh
	t = fi
	u = fj
	v = fk
	w = fl
	x = fm
	y = 0
	goto c
aJ:
	hK = 0
	fr = u4
	fs = u5
	ft = hK
	fu = u6
	fv = hK
	fw = hK
	fx = u7
	goto X
aK:
	u3 = 0
	aL = uX
	aM = u3
	aN = uY
	aO = uZ
	aP = u0
	aQ = u1
	aR = u2
	aS = u3
	goto l
aL:
	uW = 0
	uX = uS
	uY = uW
	uZ = uT
	u0 = uU
	u1 = uW
	u2 = uV
	goto aK
q:
	hJ = 0
	s = E
	t = ef
	u = T
	v = hJ
	w = Q
	x = hJ
	y = hJ
	goto c
aM:
	G = f
	H = 83
	I = uM
	J = uN
	K = uO
	L = uP
	N = uQ
	O = uR
	P = 0
	goto d
z:
	uL = 0
	uM = fd
	uN = fe
	uO = ff
	uP = fg
	uQ = uL
	uR = uL
	goto aM
aN:
	G = f
	H = 92
	I = uH
	J = c
	K = e
	L = uI
	N = uJ
	O = uK
	P = 0
	goto d
m:
	hI = 0
	s = b0
	t = b1
	u = hI
	v = b2
	w = b3
	x = hI
	y = hI
	goto c
aO:
	uG = 0
	uH = uE
	uI = uF
	uJ = uG
	uK = uG
	goto aN
H:
	hH = 0
	G = hB
	H = hC
	I = hD
	J = hE
	K = hF
	L = hH
	N = hH
	O = hG
	P = hH
	goto d
i:
	uD = 0
	s = f
	t = au
	u = uD
	v = c
	w = e
	x = av
	y = uD
	goto c
n:
	uC = 0
	s = cZ
	t = c0
	u = uC
	v = c1
	w = c2
	x = uC
	y = c3
	goto c
aP:
	s = f
	t = g2
	u = be
	v = c
	w = e
	x = 0
	y = uB
	goto c
A:
	hA = 0
	G = e7
	H = e8
	I = hA
	J = e9
	K = fa
	L = hA
	N = fb
	O = fc
	P = hA
	goto d
aQ:
	e6 = 0
	G = F
	H = 285
	I = uA
	J = C
	K = e6
	L = e6
	N = e6
	O = d
	P = e6
	goto d
aR:
	G = F
	H = 284
	I = uw
	J = C
	K = ux
	L = uy
	N = uz
	O = d
	P = 0
	goto d
aS:
	G = F
	H = 293
	I = us
	J = C
	K = ut
	L = uu
	N = uv
	O = d
	P = 0
	goto d
aT:
	ur = 0
	us = up
	ut = uq
	uu = ur
	uv = ur
	goto aS
aU:
	uo = 0
	up = uo
	uq = uo
	goto aT
aV:
	G = F
	H = 301
	I = uk
	J = C
	K = ul
	L = um
	N = un
	O = d
	P = 0
	goto d
aW:
	G = F
	H = 308
	I = ug
	J = C
	K = uh
	L = ui
	N = uj
	O = d
	P = 0
	goto d
aX:
	G = F
	H = 318
	I = uc
	J = C
	K = ud
	L = ue
	N = uf
	O = d
	P = 0
	goto d
aY:
	e5 = 0
	uc = e5
	ud = e5
	ue = e5
	uf = e5
	goto aX
aZ:
	G = F
	H = 327
	I = t8
	J = C
	K = t9
	L = ua
	N = ub
	O = d
	P = 0
	goto d
a0:
	t7 = 0
	t8 = t7
	t9 = bi
	ua = t7
	ub = t6
	goto aZ
a1:
	t5 = 0
	G = F
	H = 374
	I = t2
	J = C
	K = t3
	L = t4
	N = t5
	O = d
	P = t5
	goto d
a2:
	hz = 0
	t2 = hz
	t3 = hz
	t4 = hz
	goto a1
d1:
	li = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < li {
		goto a3
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = lj
	if lj != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
a3:
	lk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lk {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = lk + 1
d3:
	eQ = 54
	z = Fn3181(m, W)
	a = m.M
	if z == 0 {
		f9 = 0
		h = f9
		i = eQ
		j = f9
		g = W
		k = W
		l = f9
		goto a
	}
	ll = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ll {
		goto a4
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lm
	if lm != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a4:
	ln = 0
	B = Fn3182(m, z)
	a = m.M
	if B == 0 {
		lo = 0
		h = ln
		i = eQ
		j = z
		g = W
		k = lo
		l = lo
		goto a
	}
	ga = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[55])))
	yQ = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[34])))
	yR = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[56])))
	n = Fn3183(m, B, z, lp, lp, yQ, yR)
	a = m.M
	if n == 0 {
		h = ln
		i = eQ
		j = z
		g = W
		k = B
		l = 0
		goto a
	}
	if z == W {
		goto d4
	}
	lq = 0
	yS = m.G1
	yT = m.Env.PyDict_SetItemString(m, n, yS+95045, W)
	a = m.M
	if yT < lq {
		h = lq
		i = eQ
		j = z
		g = W
		k = B
		l = n
		goto a
	}
d4:
	lr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lr {
		goto a5
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ls
	if ls != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a5:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		eg = 58
		eh = z
		ei = B
		ej = n
		ek = 0
		goto p
	}
	gb = 0
	dk = 58
	yU = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[57])))
	yW = m.G22
	yX = m.Env.PyDict_SetItem(m, aj, yV, yW)
	a = m.M
	if yX < gb {
		h = gb
		i = dk
		j = z
		g = aj
		k = B
		l = n
		goto a
	}
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		h = gb
		i = dk
		j = z
		g = aj
		k = B
		l = n
		goto a
	}
	lt = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[57])))
	yZ = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[58])))
	y0 = m.Env.PyDict_SetItem(m, aq, yY, yZ)
	a = m.M
	if !(0 <= y0) {
		h = aq
		i = dk
		j = z
		g = aj
		k = B
		l = n
		goto a
	}
	lu = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[44])))
	y2 = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[58])))
	y3 = m.Env.PyDict_SetItem(m, aq, y1, y2)
	a = m.M
	if !(0 <= y3) {
		h = aq
		i = dk
		j = z
		g = aj
		k = B
		l = n
		goto a
	}
	dl = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[59])))
	y5 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[34])))
	y6 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[1])))
	y7 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[60])))
	aD = Fn3179(m, dl+776352, 0, y4, y5, y6, y7)
	a = m.M
	if aD == 0 {
		h = aq
		i = dk
		j = z
		g = aj
		k = B
		l = n
		goto a
	}
	y8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+68)) = aj
	lv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lv {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = lv + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = aq
	lw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lw {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = lw + 1
d6:
	lx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lx {
		goto a6
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ly
	if ly != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a6:
	lz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lz {
		goto a7
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lA
	if lA != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a7:
	y9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	za = m.G9
	zb = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(zb)+uint32(_consts[61])))
	if y9 != za {
		goto d7
	}
	zc = m.Env.PyDict_SetItem(m, n, lB, aD)
	a = m.M
	lC = zc
d8:
	lD = 0
	if lD <= lC {
		goto d9
	}
	fn = 58
	fo = aD
	fp = lD
	goto x
d7:
	zd = m.Env.PyObject_SetItem(m, n, lB, aD)
	a = m.M
	lC = zd
	goto d8
d9:
	lE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lE {
		goto a8
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lF
	if lF != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a8:
	lG = 59
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		vb = lG
		goto aH
	}
	lH = 0
	ze = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[57])))
	zg = m.G22
	zh = m.Env.PyDict_SetItem(m, ar, zf, zg)
	a = m.M
	if zh < lH {
		goto aI
	}
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		goto aI
	}
	lI = 0
	gc = 59
	lJ = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[57])))
	zj = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[58])))
	zk = m.Env.PyDict_SetItem(m, as, zi, zj)
	a = m.M
	if zk < lI {
		s = as
		t = gc
		u = z
		v = B
		w = n
		x = lI
		y = ar
		goto c
	}
	lK = 0
	lL = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[44])))
	zm = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[58])))
	zn = m.Env.PyDict_SetItem(m, as, zl, zm)
	a = m.M
	if zn < lK {
		s = as
		t = gc
		u = z
		v = B
		w = n
		x = lK
		y = ar
		goto c
	}
	gd = 0
	dm = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[62])))
	zp = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[34])))
	zq = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[1])))
	zr = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[63])))
	aE = Fn3179(m, dm+776368, gd, zo, zp, zq, zr)
	a = m.M
	if aE == gd {
		s = as
		t = gc
		u = z
		v = B
		w = n
		x = gd
		y = ar
		goto c
	}
	zs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+68)) = ar
	lM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < lM {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = lM + 1
ea:
	*(*int32)(unsafe.Add(a, uint32(aE)+76)) = as
	lN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lN {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = lN + 1
eb:
	lO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < lO {
		goto a9
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = lP
	if lP != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a9:
	lQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lQ {
		goto ba
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = lR
	if lR != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ba:
	zt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	zu = m.G9
	zv = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[64])))
	if zt != zu {
		goto ec
	}
	zw = m.Env.PyDict_SetItem(m, n, lS, aE)
	a = m.M
	lT = zw
ed:
	lU = 0
	if lU <= lT {
		goto ee
	}
	h = lU
	i = 59
	j = z
	g = aE
	k = B
	l = n
	goto a
ec:
	zx = m.Env.PyObject_SetItem(m, n, lS, aE)
	a = m.M
	lT = zx
	goto ed
ee:
	lV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < lV {
		goto bb
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = lW
	if lW != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bb:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		eg = 60
		eh = z
		ei = B
		ej = n
		ek = 0
		goto p
	}
	ge = 0
	dn = 60
	zy = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[57])))
	zA = m.G22
	zB = m.Env.PyDict_SetItem(m, ak, zz, zA)
	a = m.M
	if zB < ge {
		h = ge
		i = dn
		j = z
		g = ak
		k = B
		l = n
		goto a
	}
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		h = ge
		i = dn
		j = z
		g = ak
		k = B
		l = n
		goto a
	}
	lX = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[57])))
	zD = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[58])))
	zE = m.Env.PyDict_SetItem(m, at, zC, zD)
	a = m.M
	if !(0 <= zE) {
		h = at
		i = dn
		j = z
		g = ak
		k = B
		l = n
		goto a
	}
	lY = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[44])))
	zG = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[58])))
	zH = m.Env.PyDict_SetItem(m, at, zF, zG)
	a = m.M
	if !(0 <= zH) {
		h = at
		i = dn
		j = z
		g = ak
		k = B
		l = n
		goto a
	}
	do = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[65])))
	zJ = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[34])))
	zK = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[1])))
	zL = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[66])))
	aF = Fn3179(m, do+776384, 0, zI, zJ, zK, zL)
	a = m.M
	if aF == 0 {
		h = at
		i = dn
		j = z
		g = ak
		k = B
		l = n
		goto a
	}
	zM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+68)) = ak
	lZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lZ {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = lZ + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = at
	l1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < l1 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = l1 + 1
eg:
	l2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < l2 {
		goto bc
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = l3
	if l3 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bc:
	l4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < l4 {
		goto bd
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = l5
	if l5 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bd:
	zN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	zO = m.G9
	zP = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[67])))
	if zN != zO {
		goto eh
	}
	zQ = m.Env.PyDict_SetItem(m, n, l6, aF)
	a = m.M
	l7 = zQ
ei:
	l8 = 0
	if l8 <= l7 {
		goto ej
	}
	fn = 60
	fo = aF
	fp = l8
	goto x
eh:
	zR = m.Env.PyObject_SetItem(m, n, l6, aF)
	a = m.M
	l7 = zR
	goto ei
ej:
	l9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < l9 {
		goto be
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ma
	if ma != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
be:
	gf = 61
	aX = m.Env.PyDict_New(m)
	a = m.M
	if aX == 0 {
		vb = gf
		goto aH
	}
	mb = 0
	mc = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[44])))
	zT = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[58])))
	zU = m.Env.PyDict_SetItem(m, aX, zS, zT)
	a = m.M
	if zU < mb {
		fn = gf
		fo = aX
		fp = mb
		goto x
	}
	gg = 0
	dp = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[68])))
	zW = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[34])))
	zX = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[1])))
	zY = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[69])))
	aY = Fn3179(m, dp+776400, gg, zV, zW, zX, zY)
	a = m.M
	if aY == gg {
		fn = gf
		fo = aX
		fp = gg
		goto x
	}
	zZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = aX
	dq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dq + 1
	if dq == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dq
	if dq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
I:
	z0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	z1 = m.G9
	z2 = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[70])))
	if z0 != z1 {
		goto ek
	}
	z3 = m.Env.PyDict_SetItem(m, n, md, aY)
	a = m.M
	me = z3
el:
	mf = 0
	if mf <= me {
		goto em
	}
	s = aY
	t = 61
	u = z
	v = B
	w = n
	x = mf
	y = 0
	goto c
ek:
	z4 = m.Env.PyObject_SetItem(m, n, md, aY)
	a = m.M
	me = z4
	goto el
em:
	mg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mg {
		goto bf
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = mh
	if mh != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bf:
	z5 = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[55])))
	aZ = Fn3184(m, B, z6, z, n)
	a = m.M
	if aZ == 0 {
		eg = 54
		eh = z
		ei = B
		ej = n
		ek = 0
		goto p
	}
	z7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	mi = 53
	z8 = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[31])))
	dr = Fn3180(m, z9)
	a = m.M
	if dr == 0 {
		al = aZ
		am = mi
		an = z
		ao = B
		ap = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gh
	cp = Fn3185(m, dr, b+52, -2147483647, gh)
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < mj {
		goto bg
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = mk
	if mk != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bg:
	if cp == 0 {
		fh = aZ
		fi = mi
		fj = z
		fk = B
		fl = n
		fm = gh
		goto y
	}
	ml = 0
	mm = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[1])))
	Ab = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[55])))
	Ac = m.Env.PyDict_SetItem(m, Aa, Ab, cp)
	a = m.M
	if !(ml <= Ac) {
		s = aZ
		t = 54
		u = z
		v = B
		w = n
		x = ml
		y = cp
		goto c
	}
	mn = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < mn {
		goto bh
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = mo
	if mo != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bh:
	mp = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mp {
		goto bi
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mq
	if mq != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bi:
	mr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mr {
		goto bj
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ms
	if ms != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bj:
	mt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < mt {
		goto bk
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = mu
	if mu != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bk:
	mv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mv {
		goto bl
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mw
	if mw != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bl:
	Ad = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[16])))
	cq = Fn3180(m, Ae)
	a = m.M
	if cq == 0 {
		p = 1
		q = 64
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cq
	X = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if X == 0 {
		mx = 0
		u4 = 64
		u5 = cq
		u6 = mx
		u7 = mx
		goto aJ
	}
	my = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < my {
		goto bm
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = mz
	if mz != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bm:
	mA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < mA {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = mA + 1
en:
	gi = 64
	Q = Fn3181(m, X)
	a = m.M
	if Q == 0 {
		ds = 0
		aL = gi
		aM = X
		aN = ds
		aO = X
		aP = ds
		aQ = ds
		aR = ds
		aS = ds
		goto l
	}
	mB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < mB {
		goto bn
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = mC
	if mC != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bn:
	gj = 0
	T = Fn3182(m, Q)
	a = m.M
	if T == gj {
		uS = gi
		uT = X
		uU = Q
		uV = gj
		goto aL
	}
	gk = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[71])))
	Af = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[34])))
	Ag = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[72])))
	E = Fn3183(m, T, Q, mD, mD, Af, Ag)
	a = m.M
	if E == 0 {
		eg = gi
		eh = T
		ei = X
		ej = Q
		ek = gj
		goto p
	}
	if Q == X {
		goto eo
	}
	mE = 0
	Ah = m.G1
	Ai = m.Env.PyDict_SetItemString(m, E, Ah+95045, X)
	a = m.M
	if !(mE <= Ai) {
		s = E
		t = 64
		u = T
		v = X
		w = Q
		x = mE
		y = 0
		goto c
	}
eo:
	mF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < mF {
		goto bo
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = mG
	if mG != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bo:
	gl = 68
	dt = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[73])))
	Ak = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[34])))
	Al = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[1])))
	Am = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[74])))
	cr = Fn3179(m, dt+776416, 1, Aj, Ak, Al, Am)
	a = m.M
	if cr == 0 {
		ef = gl
		goto q
	}
	An = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cr
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gm
	Ao = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[75])))
	bt = Fn3185(m, Ap, b+52, -2147483647, gm)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mH {
		goto bp
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = mI
	if mI != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bp:
	if bt == 0 {
		al = E
		am = gl
		an = T
		ao = gm
		ap = Q
		goto h
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Ar = m.G9
	As = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[76])))
	if Aq != Ar {
		goto ep
	}
	At = m.Env.PyDict_SetItem(m, E, mJ, bt)
	a = m.M
	mK = At
eq:
	mL = 0
	if mL <= mK {
		goto er
	}
	s = E
	t = gl
	u = T
	v = bt
	w = Q
	x = mL
	y = 0
	goto c
ep:
	Au = m.Env.PyObject_SetItem(m, E, mJ, bt)
	a = m.M
	mK = Au
	goto eq
er:
	mM = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mM {
		goto bq
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mN
	if mN != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bq:
	gn = 72
	du = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[77])))
	Aw = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[34])))
	Ax = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[1])))
	Ay = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[78])))
	cs = Fn3179(m, du+776432, 1, Av, Aw, Ax, Ay)
	a = m.M
	if cs == 0 {
		ef = gn
		goto q
	}
	Az = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cs
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gp
	AA = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[75])))
	bu = Fn3185(m, AB, b+52, -2147483647, gp)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < mO {
		goto br
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = mP
	if mP != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
br:
	if bu == 0 {
		al = E
		am = gn
		an = T
		ao = gp
		ap = Q
		goto h
	}
	AC = *(*int32)(unsafe.Add(a, uint32(E)+4))
	AD = m.G9
	AE = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[79])))
	if AC != AD {
		goto es
	}
	AF = m.Env.PyDict_SetItem(m, E, mQ, bu)
	a = m.M
	mR = AF
et:
	mS = 0
	if mS <= mR {
		goto eu
	}
	s = E
	t = gn
	u = T
	v = bu
	w = Q
	x = mS
	y = 0
	goto c
es:
	AG = m.Env.PyObject_SetItem(m, E, mQ, bu)
	a = m.M
	mR = AG
	goto et
eu:
	mT = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < mT {
		goto bs
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = mU
	if mU != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bs:
	gq = 76
	dv = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[80])))
	AI = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[34])))
	AJ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[1])))
	AK = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[81])))
	ct = Fn3179(m, dv+776448, 1, AH, AI, AJ, AK)
	a = m.M
	if ct == 0 {
		ef = gq
		goto q
	}
	AL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ct
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gr
	AM = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[75])))
	bv = Fn3185(m, AN, b+52, -2147483647, gr)
	a = m.M
	mV = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < mV {
		goto bt
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = mW
	if mW != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bt:
	if bv == 0 {
		al = E
		am = gq
		an = T
		ao = gr
		ap = Q
		goto h
	}
	AO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	AP = m.G9
	AQ = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[82])))
	if AO != AP {
		goto ev
	}
	AR = m.Env.PyDict_SetItem(m, E, mX, bv)
	a = m.M
	mY = AR
ew:
	mZ = 0
	if mZ <= mY {
		goto ex
	}
	s = E
	t = gq
	u = T
	v = bv
	w = Q
	x = mZ
	y = 0
	goto c
ev:
	AS = m.Env.PyObject_SetItem(m, E, mX, bv)
	a = m.M
	mY = AS
	goto ew
ex:
	m0 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < m0 {
		goto bu
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = m1
	if m1 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bu:
	gs = 80
	AT = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[25])))
	dw = Fn3180(m, AU)
	a = m.M
	if dw == 0 {
		ef = gs
		goto q
	}
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gt
	AV = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dw
	bw = Fn3185(m, AW, b+52, -2147483647, gt)
	a = m.M
	m2 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < m2 {
		goto bv
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = m3
	if m3 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bv:
	if bw == 0 {
		al = E
		am = gs
		an = T
		ao = gt
		ap = Q
		goto h
	}
	AX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	AY = m.G9
	AZ = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[83])))
	if AX != AY {
		goto ey
	}
	A0 = m.Env.PyDict_SetItem(m, E, m4, bw)
	a = m.M
	m5 = A0
ez:
	m6 = 0
	if m6 <= m5 {
		goto eA
	}
	s = E
	t = gs
	u = T
	v = bw
	w = Q
	x = m6
	y = 0
	goto c
ey:
	A1 = m.Env.PyObject_SetItem(m, E, m4, bw)
	a = m.M
	m5 = A1
	goto ez
eA:
	m7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < m7 {
		goto bw
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = m8
	if m8 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bw:
	m9 = 64
	A2 = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[71])))
	bx = Fn3184(m, T, A3, Q, E)
	a = m.M
	if bx == 0 {
		ef = m9
		goto q
	}
	A4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	na = 0
	nb = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[1])))
	A6 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[71])))
	A7 = m.Env.PyDict_SetItem(m, A5, A6, bx)
	a = m.M
	if A7 < na {
		fh = E
		fi = m9
		fj = T
		fk = bx
		fl = Q
		fm = na
		goto y
	}
	nc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < nc {
		goto bx
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = nd
	if nd != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bx:
	ne = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ne {
		goto by
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = nf
	if nf != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
by:
	ng = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ng {
		goto bz
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = nh
	if nh != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bz:
	ni = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ni {
		goto bA
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = nj
	if nj != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bA:
	A8 = m.G1
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[13])))
	cu = Fn3180(m, A9)
	a = m.M
	if cu == 0 {
		p = 1
		q = 83
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cu
	Y = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Y == 0 {
		eR = 0
		fy = 83
		fz = eR
		fA = cu
		fB = eR
		fC = eR
		fD = eR
		goto W
	}
	nk = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nk {
		goto bB
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = nl
	if nl != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bB:
	nm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nm {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = nm + 1
eB:
	f = Fn3181(m, Y)
	a = m.M
	if f == 0 {
		u4 = 83
		u5 = Y
		u6 = Y
		u7 = 0
		goto aJ
	}
	nn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nn {
		goto bC
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = no
	if no != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bC:
	np = 0
	e = Fn3182(m, f)
	a = m.M
	if e == 0 {
		nq = 0
		fd = Y
		fe = nq
		ff = nq
		fg = np
		goto z
	}
	gu = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[84])))
	Ba = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[34])))
	Bb = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[85])))
	c = Fn3183(m, e, f, nr, nr, Ba, Bb)
	a = m.M
	if c == 0 {
		fd = Y
		fe = 0
		ff = e
		fg = np
		goto z
	}
	if f == Y {
		goto eC
	}
	ns = 0
	Bc = m.G1
	Bd = m.Env.PyDict_SetItemString(m, c, Bc+95045, Y)
	a = m.M
	if Bd < ns {
		fd = Y
		fe = c
		ff = e
		fg = ns
		goto z
	}
eC:
	nt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nt {
		goto bD
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = nu
	if nu != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bD:
	Be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bf = m.G9
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[4])))
	nx = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[86])))
	if Be != Bf {
		goto eD
	}
	Bg = m.Env.PyDict_SetItem(m, c, nx, nw)
	a = m.M
	ny = Bg
eE:
	gv = 0
	if gv <= ny {
		goto eF
	}
	nz = 0
	s = f
	t = 90
	u = gv
	v = c
	w = e
	x = nz
	y = nz
	goto c
eD:
	Bh = m.Env.PyObject_SetItem(m, c, nx, nw)
	a = m.M
	ny = Bh
	goto eE
eF:
	nA = 93
	Bi = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[14])))
	cv = Fn3180(m, Bj)
	a = m.M
	if cv == 0 {
		al = f
		am = nA
		an = gv
		ao = c
		ap = e
		goto h
	}
	nB = 0
	dx = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[87])))
	Bl = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[34])))
	Bm = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[1])))
	Bn = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[88])))
	cw = Fn3179(m, dx+776464, nB, Bk, Bl, Bm, Bn)
	a = m.M
	if cw == 0 {
		nC = 0
		uH = nB
		uI = nC
		uJ = nC
		uK = cv
		goto aN
	}
	Bo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cw
	nD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nD
	dy = Fn3185(m, cv, b+52, -2147483647, nD)
	a = m.M
	nE = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < nE {
		goto bE
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = nF
	if nF != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bE:
	nG = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < nG {
		goto bF
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = nH
	if nH != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bF:
	if dy == 0 {
		b0 = f
		b1 = nA
		b2 = c
		b3 = e
		goto m
	}
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gw
	Bp = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dy
	by = Fn3185(m, Bq, b+52, -2147483647, gw)
	a = m.M
	nI = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < nI {
		goto bG
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = nJ
	if nJ != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bG:
	if by == 0 {
		uE = gw
		uF = 0
		goto aO
	}
	Br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bs = m.G9
	Bt = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[90])))
	if Br != Bs {
		goto eG
	}
	Bu = m.Env.PyDict_SetItem(m, c, nK, by)
	a = m.M
	nL = Bu
eH:
	nM = 0
	if nM <= nL {
		goto eI
	}
	uE = by
	uF = nM
	goto aO
eG:
	Bv = m.Env.PyObject_SetItem(m, c, nK, by)
	a = m.M
	nL = Bv
	goto eH
eI:
	nN = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < nN {
		goto bH
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = nO
	if nO != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bH:
	eS = 100
	Bw = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[14])))
	cx = Fn3180(m, Bx)
	a = m.M
	if cx == 0 {
		b0 = f
		b1 = eS
		b2 = c
		b3 = e
		goto m
	}
	nP = 0
	dz = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[91])))
	Bz = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[34])))
	BA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[1])))
	BB = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[92])))
	cy = Fn3179(m, dz+776480, nP, By, Bz, BA, BB)
	a = m.M
	if cy == 0 {
		s = f
		t = eS
		u = nP
		v = c
		w = e
		x = 0
		y = cx
		goto c
	}
	BC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cy
	nQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nQ
	bz = Fn3185(m, cx, b+52, -2147483647, nQ)
	a = m.M
	nR = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < nR {
		goto bI
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = nS
	if nS != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bI:
	nT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < nT {
		goto bJ
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = nU
	if nU != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bJ:
	if bz == 0 {
		b0 = f
		b1 = eS
		b2 = c
		b3 = e
		goto m
	}
	BD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BE = m.G9
	BF = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[93])))
	if BD != BE {
		goto eJ
	}
	BG = m.Env.PyDict_SetItem(m, c, nV, bz)
	a = m.M
	nW = BG
eK:
	nX = 0
	if nW < nX {
		fh = f
		fi = eS
		fj = bz
		fk = c
		fl = e
		fm = nX
		goto y
	}
	nY = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < nY {
		goto bK
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = nZ
	if nZ != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bK:
	eT = 108
	BI = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[14])))
	cz = Fn3180(m, BJ)
	a = m.M
	if cz == 0 {
		b0 = f
		b1 = eT
		b2 = c
		b3 = e
		goto m
	}
	gx = 0
	dA = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[94])))
	BL = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[34])))
	BM = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[1])))
	BN = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[95])))
	cA = Fn3179(m, dA+776496, gx, BK, BL, BM, BN)
	a = m.M
	if cA == gx {
		hB = f
		hC = eT
		hD = gx
		hE = c
		hF = e
		hG = cz
		goto H
	}
	BO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cA
	n0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n0
	bA = Fn3185(m, cz, b+52, -2147483647, n0)
	a = m.M
	n1 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < n1 {
		goto bL
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = n2
	if n2 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
bL:
	n3 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < n3 {
		goto bM
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = n4
	if n4 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bM:
	if bA == 0 {
		b0 = f
		b1 = eT
		b2 = c
		b3 = e
		goto m
	}
	BP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BQ = m.G9
	BR = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[96])))
	if BP != BQ {
		goto eL
	}
	BS = m.Env.PyDict_SetItem(m, c, n5, bA)
	a = m.M
	n6 = BS
eM:
	n7 = 0
	if n6 < n7 {
		fh = f
		fi = eT
		fj = bA
		fk = c
		fl = e
		fm = n7
		goto y
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < n8 {
		goto bN
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = n9
	if n9 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bN:
	gy = 113
	gz = 0
	dB = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[97])))
	BV = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[34])))
	BW = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[1])))
	BX = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[98])))
	cB = Fn3179(m, dB+776512, gz, BU, BV, BW, BX)
	a = m.M
	if cB == gz {
		al = f
		am = gy
		an = gz
		ao = c
		ap = e
		goto h
	}
	BY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gA
	BZ = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[89])))
	bB = Fn3185(m, B0, b+52, -2147483647, gA)
	a = m.M
	oa = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < oa {
		goto bO
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = ob
	if ob != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bO:
	if bB == 0 {
		al = f
		am = gy
		an = gA
		ao = c
		ap = e
		goto h
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B2 = m.G9
	B3 = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[99])))
	if B1 != B2 {
		goto eN
	}
	B4 = m.Env.PyDict_SetItem(m, c, oc, bB)
	a = m.M
	od = B4
eO:
	oe = 0
	if oe <= od {
		goto eP
	}
	s = f
	t = gy
	u = bB
	v = c
	w = e
	x = oe
	y = 0
	goto c
eJ:
	BH = m.Env.PyObject_SetItem(m, c, nV, bz)
	a = m.M
	nW = BH
	goto eK
eL:
	BT = m.Env.PyObject_SetItem(m, c, n5, bA)
	a = m.M
	n6 = BT
	goto eM
eN:
	B5 = m.Env.PyObject_SetItem(m, c, oc, bB)
	a = m.M
	od = B5
	goto eO
eP:
	of = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < of {
		goto bP
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = og
	if og != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bP:
	gB = 118
	gC = 0
	dC = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[100])))
	B7 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[34])))
	B8 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[1])))
	B9 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[101])))
	cC = Fn3179(m, dC+776528, gC, B6, B7, B8, B9)
	a = m.M
	if cC == gC {
		al = f
		am = gB
		an = gC
		ao = c
		ap = e
		goto h
	}
	Ca = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cC
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gD
	Cb = m.G1
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[89])))
	bC = Fn3185(m, Cc, b+52, -2147483647, gD)
	a = m.M
	oh = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < oh {
		goto bQ
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = oi
	if oi != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
bQ:
	if bC == 0 {
		al = f
		am = gB
		an = gD
		ao = c
		ap = e
		goto h
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ce = m.G9
	Cf = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[102])))
	if Cd != Ce {
		goto eQ
	}
	Cg = m.Env.PyDict_SetItem(m, c, oj, bC)
	a = m.M
	ok = Cg
eR:
	ol = 0
	if ol <= ok {
		goto eS
	}
	s = f
	t = gB
	u = bC
	v = c
	w = e
	x = ol
	y = 0
	goto c
eQ:
	Ch = m.Env.PyObject_SetItem(m, c, oj, bC)
	a = m.M
	ok = Ch
	goto eR
eS:
	om = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < om {
		goto bR
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = on
	if on != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bR:
	gE = 123
	gF = 0
	dD = m.G1
	Ci = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[103])))
	Cj = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[34])))
	Ck = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[1])))
	Cl = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[104])))
	cD = Fn3179(m, dD+776544, gF, Ci, Cj, Ck, Cl)
	a = m.M
	if cD == gF {
		al = f
		am = gE
		an = gF
		ao = c
		ap = e
		goto h
	}
	Cm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cD
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gG
	Cn = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[89])))
	bD = Fn3185(m, Co, b+52, -2147483647, gG)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < oo {
		goto bS
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = op
	if op != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
bS:
	if bD == 0 {
		al = f
		am = gE
		an = gG
		ao = c
		ap = e
		goto h
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cq = m.G9
	Cr = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[105])))
	if Cp != Cq {
		goto eT
	}
	Cs = m.Env.PyDict_SetItem(m, c, oq, bD)
	a = m.M
	or = Cs
eU:
	os = 0
	if os <= or {
		goto eV
	}
	s = f
	t = gE
	u = bD
	v = c
	w = e
	x = os
	y = 0
	goto c
eT:
	Ct = m.Env.PyObject_SetItem(m, c, oq, bD)
	a = m.M
	or = Ct
	goto eU
eV:
	ot = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ot {
		goto bT
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ou
	if ou != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bT:
	gH = 132
	gI = 0
	dE = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[106])))
	Cv = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[34])))
	Cw = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[1])))
	Cx = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[107])))
	cE = Fn3179(m, dE+776560, gI, Cu, Cv, Cw, Cx)
	a = m.M
	if cE == gI {
		al = f
		am = gH
		an = gI
		ao = c
		ap = e
		goto h
	}
	Cy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cE
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gJ
	Cz = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[89])))
	bE = Fn3185(m, CA, b+52, -2147483647, gJ)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ov {
		goto bU
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = ow
	if ow != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bU:
	if bE == 0 {
		au = gH
		av = gJ
		goto i
	}
	CB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CC = m.G9
	CD = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[108])))
	if CB != CC {
		goto eW
	}
	CE = m.Env.PyDict_SetItem(m, c, ox, bE)
	a = m.M
	oy = CE
eX:
	oz = 0
	if oz <= oy {
		goto eY
	}
	s = f
	t = gH
	u = bE
	v = c
	w = e
	x = oz
	y = 0
	goto c
eW:
	CF = m.Env.PyObject_SetItem(m, c, ox, bE)
	a = m.M
	oy = CF
	goto eX
eY:
	oA = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < oA {
		goto bV
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = oB
	if oB != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bV:
	gK = 147
	gL = 0
	dF = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[109])))
	CH = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[34])))
	CI = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[1])))
	CJ = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[110])))
	cF = Fn3179(m, dF+776576, gL, CG, CH, CI, CJ)
	a = m.M
	if cF == gL {
		au = gK
		av = gL
		goto i
	}
	CK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cF
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gM
	CL = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[89])))
	bF = Fn3185(m, CM, b+52, -2147483647, gM)
	a = m.M
	oC = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < oC {
		goto bW
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = oD
	if oD != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
bW:
	if bF == 0 {
		au = gK
		av = gM
		goto i
	}
	CN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CO = m.G9
	CP = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[111])))
	if CN != CO {
		goto eZ
	}
	CQ = m.Env.PyDict_SetItem(m, c, oE, bF)
	a = m.M
	oF = CQ
e0:
	oG = 0
	if oG <= oF {
		goto e1
	}
	s = f
	t = gK
	u = bF
	v = c
	w = e
	x = oG
	y = 0
	goto c
eZ:
	CR = m.Env.PyObject_SetItem(m, c, oE, bF)
	a = m.M
	oF = CR
	goto e0
e1:
	oH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < oH {
		goto bX
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = oI
	if oI != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bX:
	oJ = 152
	gN = 0
	dG = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[112])))
	CT = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[34])))
	CU = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[1])))
	CV = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[113])))
	a8 = Fn3179(m, dG+776592, gN, CS, CT, CU, CV)
	a = m.M
	if a8 == gN {
		au = oJ
		av = gN
		goto i
	}
	CW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	CX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CY = m.G9
	CZ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[114])))
	if CX != CY {
		goto e2
	}
	C0 = m.Env.PyDict_SetItem(m, c, oK, a8)
	a = m.M
	oL = C0
e3:
	oM = 0
	if oM <= oL {
		goto e4
	}
	s = f
	t = oJ
	u = a8
	v = c
	w = e
	x = oM
	y = 0
	goto c
e2:
	C1 = m.Env.PyObject_SetItem(m, c, oK, a8)
	a = m.M
	oL = C1
	goto e3
e4:
	oN = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < oN {
		goto bY
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = oO
	if oO != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bY:
	oP = 161
	gO = 0
	dH = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[115])))
	C3 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[34])))
	C4 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[1])))
	C5 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[116])))
	a9 = Fn3179(m, dH+776608, gO, C2, C3, C4, C5)
	a = m.M
	if a9 == gO {
		au = oP
		av = gO
		goto i
	}
	C6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	C7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C8 = m.G9
	C9 = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[117])))
	if C7 != C8 {
		goto e5
	}
	Da = m.Env.PyDict_SetItem(m, c, oQ, a9)
	a = m.M
	oR = Da
e6:
	oS = 0
	if oS <= oR {
		goto e7
	}
	s = f
	t = oP
	u = a9
	v = c
	w = e
	x = oS
	y = 0
	goto c
e5:
	Db = m.Env.PyObject_SetItem(m, c, oQ, a9)
	a = m.M
	oR = Db
	goto e6
e7:
	oT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < oT {
		goto bZ
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = oU
	if oU != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bZ:
	oV = 172
	gP = 0
	dI = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[118])))
	Dd = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[34])))
	De = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[1])))
	Df = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[119])))
	ba = Fn3179(m, dI+776624, gP, Dc, Dd, De, Df)
	a = m.M
	if ba == gP {
		au = oV
		av = gP
		goto i
	}
	Dg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	Dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Di = m.G9
	Dj = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[120])))
	if Dh != Di {
		goto e8
	}
	Dk = m.Env.PyDict_SetItem(m, c, oW, ba)
	a = m.M
	oX = Dk
e9:
	oY = 0
	if oY <= oX {
		goto fa
	}
	s = f
	t = oV
	u = ba
	v = c
	w = e
	x = oY
	y = 0
	goto c
e8:
	Dl = m.Env.PyObject_SetItem(m, c, oW, ba)
	a = m.M
	oX = Dl
	goto e9
fa:
	oZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < oZ {
		goto b0
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = o0
	if o0 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
b0:
	gQ = 186
	gR = 0
	dJ = m.G1
	Dm = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[121])))
	Dn = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[34])))
	Do = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[1])))
	Dp = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[122])))
	cG = Fn3179(m, dJ+776640, gR, Dm, Dn, Do, Dp)
	a = m.M
	if cG == gR {
		au = gQ
		av = gR
		goto i
	}
	Dq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cG
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gS
	Dr = m.G1
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[89])))
	bG = Fn3185(m, Ds, b+52, -2147483647, gS)
	a = m.M
	o1 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < o1 {
		goto b1
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = o2
	if o2 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
b1:
	if bG == 0 {
		au = gQ
		av = gS
		goto i
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Du = m.G9
	Dv = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[123])))
	if Dt != Du {
		goto fb
	}
	Dw = m.Env.PyDict_SetItem(m, c, o3, bG)
	a = m.M
	o4 = Dw
fc:
	o5 = 0
	if o5 <= o4 {
		goto fd
	}
	s = f
	t = gQ
	u = bG
	v = c
	w = e
	x = o5
	y = 0
	goto c
fb:
	Dx = m.Env.PyObject_SetItem(m, c, o3, bG)
	a = m.M
	o4 = Dx
	goto fc
fd:
	o6 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < o6 {
		goto b2
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = o7
	if o7 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
b2:
	o8 = 195
	gT = 0
	dK = m.G1
	Dy = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[124])))
	Dz = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[34])))
	DA = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[1])))
	DB = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[125])))
	bb = Fn3179(m, dK+776656, gT, Dy, Dz, DA, DB)
	a = m.M
	if bb == gT {
		au = o8
		av = gT
		goto i
	}
	DC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	DD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DE = m.G9
	DF = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(DF)+uint32(_consts[126])))
	if DD != DE {
		goto fe
	}
	DG = m.Env.PyDict_SetItem(m, c, o9, bb)
	a = m.M
	pa = DG
ff:
	pb = 0
	if pb <= pa {
		goto fg
	}
	s = f
	t = o8
	u = bb
	v = c
	w = e
	x = pb
	y = 0
	goto c
fe:
	DH = m.Env.PyObject_SetItem(m, c, o9, bb)
	a = m.M
	pa = DH
	goto ff
fg:
	pc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < pc {
		goto b3
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = pd
	if pd != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
b3:
	pe = 203
	gU = 0
	dL = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[127])))
	DJ = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[34])))
	DK = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[1])))
	DL = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[128])))
	bc = Fn3179(m, dL+776672, gU, DI, DJ, DK, DL)
	a = m.M
	if bc == gU {
		au = pe
		av = gU
		goto i
	}
	DM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	DN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DO = m.G9
	DP = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[129])))
	if DN != DO {
		goto fh
	}
	DQ = m.Env.PyDict_SetItem(m, c, pf, bc)
	a = m.M
	pg = DQ
fi:
	ph = 0
	if ph <= pg {
		goto fj
	}
	s = f
	t = pe
	u = bc
	v = c
	w = e
	x = ph
	y = 0
	goto c
fh:
	DR = m.Env.PyObject_SetItem(m, c, pf, bc)
	a = m.M
	pg = DR
	goto fi
fj:
	pi = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pi {
		goto b4
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = pj
	if pj != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
b4:
	pk = 209
	gV = 0
	dM = m.G1
	DS = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[130])))
	DT = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[34])))
	DU = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[1])))
	DV = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[131])))
	bd = Fn3179(m, dM+776688, gV, DS, DT, DU, DV)
	a = m.M
	if bd == gV {
		au = pk
		av = gV
		goto i
	}
	DW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	DX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DY = m.G9
	DZ = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[132])))
	if DX != DY {
		goto fk
	}
	D0 = m.Env.PyDict_SetItem(m, c, pl, bd)
	a = m.M
	pm = D0
fl:
	pn = 0
	if pn <= pm {
		goto fm
	}
	s = f
	t = pk
	u = bd
	v = c
	w = e
	x = pn
	y = 0
	goto c
fk:
	D1 = m.Env.PyObject_SetItem(m, c, pl, bd)
	a = m.M
	pm = D1
	goto fl
fm:
	po = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < po {
		goto b5
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = pp
	if pp != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
b5:
	gW = 215
	gX = 0
	dN = m.G1
	D2 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[133])))
	D3 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[34])))
	D4 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[1])))
	D5 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[134])))
	cH = Fn3179(m, dN+776704, gX, D2, D3, D4, D5)
	a = m.M
	if cH == gX {
		au = gW
		av = gX
		goto i
	}
	D6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gY
	D7 = m.G1
	D8 = *(*int32)(unsafe.Add(a, uint32(D7)+uint32(_consts[89])))
	bH = Fn3185(m, D8, b+52, -2147483647, gY)
	a = m.M
	pq = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < pq {
		goto b6
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = pr
	if pr != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
b6:
	if bH == 0 {
		cZ = f
		c0 = gW
		c1 = c
		c2 = e
		c3 = gY
		goto n
	}
	D9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ea = m.G9
	Eb = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[135])))
	if D9 != Ea {
		goto fn
	}
	Ec = m.Env.PyDict_SetItem(m, c, ps, bH)
	a = m.M
	pt = Ec
fo:
	pu = 0
	if pu <= pt {
		goto fp
	}
	s = f
	t = gW
	u = bH
	v = c
	w = e
	x = 0
	y = pu
	goto c
fn:
	Ed = m.Env.PyObject_SetItem(m, c, ps, bH)
	a = m.M
	pt = Ed
	goto fo
fp:
	pv = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < pv {
		goto b7
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = pw
	if pw != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
b7:
	gZ = 224
	g0 = 0
	dO = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[136])))
	Ef = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[34])))
	Eg = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[1])))
	Eh = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[137])))
	cI = Fn3179(m, dO+776720, g0, Ee, Ef, Eg, Eh)
	a = m.M
	if cI == g0 {
		cZ = f
		c0 = gZ
		c1 = c
		c2 = e
		c3 = g0
		goto n
	}
	Ei = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cI
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g1
	Ej = m.G1
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[89])))
	bI = Fn3185(m, Ek, b+52, -2147483647, g1)
	a = m.M
	px = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < px {
		goto b8
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = py
	if py != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
b8:
	if bI == 0 {
		cZ = f
		c0 = gZ
		c1 = c
		c2 = e
		c3 = g1
		goto n
	}
	El = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Em = m.G9
	En = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[138])))
	if El != Em {
		goto fq
	}
	Eo = m.Env.PyDict_SetItem(m, c, pz, bI)
	a = m.M
	pA = Eo
fr:
	pB = 0
	if pB <= pA {
		goto fs
	}
	s = f
	t = gZ
	u = bI
	v = c
	w = e
	x = 0
	y = pB
	goto c
fq:
	Ep = m.Env.PyObject_SetItem(m, c, pz, bI)
	a = m.M
	pA = Ep
	goto fr
fs:
	pC = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < pC {
		goto b9
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = pD
	if pD != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
b9:
	g2 = 237
	be = m.Env.PyDict_New(m)
	a = m.M
	if be == 0 {
		b0 = f
		b1 = g2
		b2 = c
		b3 = e
		goto m
	}
	pE = 0
	Eq = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[139])))
	Es = m.G21
	Et = m.Env.PyDict_SetItem(m, be, Er, Es)
	a = m.M
	if Et < pE {
		uB = pE
		goto aP
	}
	g3 = 0
	dP = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[140])))
	Ev = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[34])))
	Ew = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[1])))
	Ex = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[141])))
	a0 = Fn3179(m, dP+776736, g3, Eu, Ev, Ew, Ex)
	a = m.M
	if a0 == g3 {
		uB = g3
		goto aP
	}
	Ey = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+68)) = be
	dQ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dQ {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dQ + 1
	if dQ == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dQ
	if dQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
J:
	Ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EA = m.G9
	EB = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[142])))
	if Ez != EA {
		goto ft
	}
	EC = m.Env.PyDict_SetItem(m, c, pF, a0)
	a = m.M
	pG = EC
fu:
	pH = 0
	if pG < pH {
		e7 = f
		e8 = g2
		e9 = c
		fa = e
		fb = pH
		fc = a0
		goto A
	}
	pI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < pI {
		goto ca
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = pJ
	if pJ != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ca:
	pK = 259
	g4 = 0
	dR = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[143])))
	EF = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[34])))
	EG = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[1])))
	EH = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[144])))
	bf = Fn3179(m, dR+776752, g4, EE, EF, EG, EH)
	a = m.M
	if bf == g4 {
		cZ = f
		c0 = pK
		c1 = c
		c2 = e
		c3 = g4
		goto n
	}
	EI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	EJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EK = m.G9
	EL = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[145])))
	if EJ != EK {
		goto fv
	}
	EM = m.Env.PyDict_SetItem(m, c, pL, bf)
	a = m.M
	pM = EM
fw:
	pN = 0
	if pM < pN {
		e7 = f
		e8 = pK
		e9 = c
		fa = e
		fb = pN
		fc = bf
		goto A
	}
	pO = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < pO {
		goto cb
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = pP
	if pP != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cb:
	pQ = 264
	g5 = 0
	dS = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[146])))
	EP = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[34])))
	EQ = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[1])))
	ER = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[147])))
	bg = Fn3179(m, dS+776768, g5, EO, EP, EQ, ER)
	a = m.M
	if bg == g5 {
		cZ = f
		c0 = pQ
		c1 = c
		c2 = e
		c3 = g5
		goto n
	}
	ES = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	ET = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EU = m.G9
	EV = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[148])))
	if ET != EU {
		goto fx
	}
	EW = m.Env.PyDict_SetItem(m, c, pR, bg)
	a = m.M
	pS = EW
fy:
	pT = 0
	if pS < pT {
		e7 = f
		e8 = pQ
		e9 = c
		fa = e
		fb = pT
		fc = bg
		goto A
	}
	pU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < pU {
		goto cc
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = pV
	if pV != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cc:
	EY = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)+uint32(_consts[84])))
	bJ = Fn3184(m, e, EZ, f, c)
	a = m.M
	if bJ != 0 {
		goto fz
	}
	pW = 0
	fd = pW
	fe = c
	ff = e
	fg = pW
	goto z
ft:
	ED = m.Env.PyObject_SetItem(m, c, pF, a0)
	a = m.M
	pG = ED
	goto fu
fv:
	EN = m.Env.PyObject_SetItem(m, c, pL, bf)
	a = m.M
	pM = EN
	goto fw
fx:
	EX = m.Env.PyObject_SetItem(m, c, pR, bg)
	a = m.M
	pS = EX
	goto fy
fz:
	E0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	pX = 0
	pY = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[1])))
	E2 = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[84])))
	E3 = m.Env.PyDict_SetItem(m, E1, E2, bJ)
	a = m.M
	if !(pX <= E3) {
		pZ = 0
		uM = pZ
		uN = c
		uO = e
		uP = pZ
		uQ = pX
		uR = bJ
		goto aM
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < p0 {
		goto cd
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = p1
	if p1 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
cd:
	p2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p2 {
		goto ce
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p3
	if p3 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ce:
	p4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p4 {
		goto cf
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p5
	if p5 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cf:
	p6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p6 {
		goto cg
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p7
	if p7 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
cg:
	E4 = m.G1
	E5 = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[84])))
	cJ = Fn3180(m, E5)
	a = m.M
	if cJ == 0 {
		p = 1
		q = 275
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cJ
	p8 = 275
	p9 = 0
	Z = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Z == 0 {
		eU = 0
		s = cJ
		t = p8
		u = eU
		v = eU
		w = eU
		x = eU
		y = p9
		goto c
	}
	qa = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < qa {
		goto ch
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = qb
	if qb != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ch:
	qc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < qc {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = qc + 1
fA:
	C = Fn3181(m, Z)
	a = m.M
	if C == 0 {
		cZ = Z
		c0 = p8
		c1 = 0
		c2 = Z
		c3 = p9
		goto n
	}
	qd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < qd {
		goto ci
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = qe
	if qe != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ci:
	F = Fn3182(m, C)
	a = m.M
	if F == 0 {
		uS = 275
		uT = C
		uU = Z
		uV = 0
		goto aL
	}
	eV = 275
	g6 = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[149])))
	E6 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[34])))
	E7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[150])))
	d = Fn3183(m, F, C, qf, qf, E6, E7)
	a = m.M
	if d == 0 {
		b0 = F
		b1 = eV
		b2 = C
		b3 = Z
		goto m
	}
	if C == Z {
		goto fB
	}
	qg = 0
	E8 = m.G1
	E9 = m.Env.PyDict_SetItemString(m, d, E8+95045, Z)
	a = m.M
	if E9 < qg {
		e7 = F
		e8 = eV
		e9 = C
		fa = Z
		fb = qg
		fc = d
		goto A
	}
fB:
	qh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < qh {
		goto cj
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = qi
	if qi != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cj:
	Fa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fb = m.G9
	qj = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[4])))
	ql = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[86])))
	if Fa != Fb {
		goto fC
	}
	Fc = m.Env.PyDict_SetItem(m, d, ql, qk)
	a = m.M
	qm = Fc
fD:
	g7 = 0
	if g7 <= qm {
		goto fE
	}
	hB = F
	hC = 282
	hD = g7
	hE = C
	hF = 0
	hG = d
	goto H
fC:
	Fd = m.Env.PyObject_SetItem(m, d, ql, qk)
	a = m.M
	qm = Fd
	goto fD
fE:
	Fe = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[14])))
	cK = Fn3180(m, Ff)
	a = m.M
	if cK == 0 {
		uA = g7
		goto aQ
	}
	qn = 0
	dT = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[151])))
	Fh = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[34])))
	Fi = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[1])))
	Fj = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[152])))
	cL = Fn3179(m, dT+776784, qn, Fg, Fh, Fi, Fj)
	a = m.M
	if cL == 0 {
		g8 = 0
		G = F
		H = 284
		I = g8
		J = C
		K = qn
		L = g8
		N = g8
		O = d
		P = cK
		goto d
	}
	Fk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	qo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qo
	dU = Fn3185(m, cK, b+52, -2147483647, qo)
	a = m.M
	qp = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < qp {
		goto ck
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = qq
	if qq != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ck:
	qr = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < qr {
		goto cl
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = qs
	if qs != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
cl:
	if dU == 0 {
		uA = 0
		goto aQ
	}
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g9
	Fl = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dU
	bK = Fn3185(m, Fm, b+52, -2147483647, g9)
	a = m.M
	qt = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < qt {
		goto cm
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = qu
	if qu != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
cm:
	if bK == 0 {
		ha = 0
		uw = ha
		ux = g9
		uy = ha
		uz = ha
		goto aR
	}
	Fn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fo = m.G9
	Fp = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[153])))
	if Fn != Fo {
		goto fF
	}
	Fq = m.Env.PyDict_SetItem(m, d, qv, bK)
	a = m.M
	qw = Fq
fG:
	qx = 0
	if qx <= qw {
		goto fH
	}
	qy = 0
	uw = qy
	ux = bK
	uy = qy
	uz = qx
	goto aR
fF:
	Fr = m.Env.PyObject_SetItem(m, d, qv, bK)
	a = m.M
	qw = Fr
	goto fG
fH:
	qz = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < qz {
		goto cn
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = qA
	if qA != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cn:
	Fs = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[14])))
	cM = Fn3180(m, Ft)
	a = m.M
	if cM == 0 {
		goto aU
	}
	qB = 0
	dV = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[154])))
	Fv = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[34])))
	Fw = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[1])))
	Fx = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[155])))
	cN = Fn3179(m, dV+776800, qB, Fu, Fv, Fw, Fx)
	a = m.M
	if cN == 0 {
		up = cM
		uq = qB
		goto aT
	}
	Fy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cN
	qC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qC
	bL = Fn3185(m, cM, b+52, -2147483647, qC)
	a = m.M
	qD = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < qD {
		goto co
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = qE
	if qE != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
co:
	qF = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < qF {
		goto cp
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = qG
	if qG != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
cp:
	if bL == 0 {
		goto aU
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	FA = m.G9
	FB = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[156])))
	if Fz != FA {
		goto fI
	}
	FC = m.Env.PyDict_SetItem(m, d, qH, bL)
	a = m.M
	qI = FC
fJ:
	qJ = 0
	if qJ <= qI {
		goto fK
	}
	qK = 0
	us = qK
	ut = bL
	uu = qK
	uv = qJ
	goto aS
fI:
	FD = m.Env.PyObject_SetItem(m, d, qH, bL)
	a = m.M
	qI = FD
	goto fJ
fK:
	qL = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < qL {
		goto cq
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = qM
	if qM != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cq:
	qN = 0
	dW = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[157])))
	FF = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[34])))
	FG = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[1])))
	FH = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[158])))
	bh = Fn3179(m, dW+776816, qN, FE, FF, FG, FH)
	a = m.M
	if bh == 0 {
		hb = 0
		uk = hb
		ul = qN
		um = hb
		un = hb
		goto aV
	}
	FI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	FJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	FK = m.G9
	FL = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[159])))
	if FJ != FK {
		goto fL
	}
	FM = m.Env.PyDict_SetItem(m, d, qO, bh)
	a = m.M
	qP = FM
fM:
	qQ = 0
	if qQ <= qP {
		goto fN
	}
	qR = 0
	uk = qR
	ul = bh
	um = qR
	un = qQ
	goto aV
fL:
	FN = m.Env.PyObject_SetItem(m, d, qO, bh)
	a = m.M
	qP = FN
	goto fM
fN:
	qS = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < qS {
		goto cr
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = qT
	if qT != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cr:
	qU = 0
	dX = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[160])))
	FP = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[34])))
	FQ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[1])))
	FR = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[161])))
	a1 = Fn3179(m, dX+776832, qU, FO, FP, FQ, FR)
	a = m.M
	if a1 == 0 {
		hc = 0
		ug = hc
		uh = qU
		ui = hc
		uj = hc
		goto aW
	}
	FS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	FT = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(FT)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(a1)+64)) = hd
	qV = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < qV {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = qV + 1
fO:
	FU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	FV = m.G9
	FW = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[163])))
	if FU != FV {
		goto fP
	}
	FX = m.Env.PyDict_SetItem(m, d, qW, a1)
	a = m.M
	qX = FX
fQ:
	qY = 0
	if qY <= qX {
		goto fR
	}
	qZ = 0
	ug = qZ
	uh = a1
	ui = qZ
	uj = qY
	goto aW
fP:
	FY = m.Env.PyObject_SetItem(m, d, qW, a1)
	a = m.M
	qX = FY
	goto fQ
fR:
	q0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < q0 {
		goto cs
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = q1
	if q1 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cs:
	FZ = m.G1
	F0 = *(*int32)(unsafe.Add(a, uint32(FZ)+uint32(_consts[14])))
	cO = Fn3180(m, F0)
	a = m.M
	if cO == 0 {
		goto aY
	}
	q2 = 0
	dY = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[164])))
	F2 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[34])))
	F3 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[1])))
	F4 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[165])))
	cP = Fn3179(m, dY+776848, q2, F1, F2, F3, F4)
	a = m.M
	if cP == 0 {
		he = 0
		G = F
		H = 318
		I = he
		J = C
		K = q2
		L = he
		N = he
		O = d
		P = cO
		goto d
	}
	F5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cP
	q3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q3
	bM = Fn3185(m, cO, b+52, -2147483647, q3)
	a = m.M
	q4 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < q4 {
		goto ct
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = q5
	if q5 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ct:
	q6 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < q6 {
		goto cu
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = q7
	if q7 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
cu:
	if bM == 0 {
		goto aY
	}
	F6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F7 = m.G9
	F8 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[166])))
	if F6 != F7 {
		goto fS
	}
	F9 = m.Env.PyDict_SetItem(m, d, q8, bM)
	a = m.M
	q9 = F9
fT:
	ra = 0
	if ra <= q9 {
		goto fU
	}
	rb = 0
	uc = rb
	ud = bM
	ue = rb
	uf = ra
	goto aX
fS:
	Ga = m.Env.PyObject_SetItem(m, d, q8, bM)
	a = m.M
	q9 = Ga
	goto fT
fU:
	rc = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < rc {
		goto cv
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = rd
	if rd != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cv:
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		eW = 0
		t8 = eW
		t9 = eW
		ua = eW
		ub = eW
		goto aZ
	}
	re = 0
	Gb = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)+uint32(_consts[167])))
	Gd = m.G22
	Ge = m.Env.PyDict_SetItem(m, bi, Gc, Gd)
	a = m.M
	if Ge < re {
		t6 = re
		goto a0
	}
	hf = 0
	dZ = m.G1
	Gf = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[168])))
	Gg = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[34])))
	Gh = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[1])))
	Gi = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[169])))
	a2 = Fn3179(m, dZ+776864, hf, Gf, Gg, Gh, Gi)
	a = m.M
	if a2 == hf {
		t6 = hf
		goto a0
	}
	Gj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+68)) = bi
	d0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < d0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = d0 + 1
	if d0 == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = d0
	if d0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
K:
	Gk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Gl = m.G9
	Gm = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[17])))
	if Gk != Gl {
		goto fV
	}
	Gn = m.Env.PyDict_SetItem(m, d, rf, a2)
	a = m.M
	rg = Gn
fW:
	rh = 0
	if rh <= rg {
		goto fX
	}
	hg = 0
	G = F
	H = 327
	I = hg
	J = C
	K = rh
	L = hg
	N = hg
	O = d
	P = a2
	goto d
fV:
	Go = m.Env.PyObject_SetItem(m, d, rf, a2)
	a = m.M
	rg = Go
	goto fW
fX:
	ri = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ri {
		goto cw
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = rj
	if rj != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cw:
	rk = 0
	d1 = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[170])))
	Gq = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[34])))
	Gr = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[1])))
	Gs = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[171])))
	a3 = Fn3179(m, d1+776880, rk, Gp, Gq, Gr, Gs)
	a = m.M
	if a3 == 0 {
		eX = 0
		G = F
		H = 343
		I = eX
		J = C
		K = rk
		L = eX
		N = eX
		O = d
		P = eX
		goto d
	}
	Gt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	Gu = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(a3)+64)) = hh
	rl = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < rl {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(hh))) = rl + 1
fY:
	Gv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Gw = m.G9
	Gx = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[173])))
	if Gv != Gw {
		goto fZ
	}
	Gy = m.Env.PyDict_SetItem(m, d, rm, a3)
	a = m.M
	rn = Gy
f0:
	ro = 0
	if ro <= rn {
		goto f1
	}
	hi = 0
	G = F
	H = 343
	I = hi
	J = C
	K = ro
	L = hi
	N = hi
	O = d
	P = a3
	goto d
fZ:
	Gz = m.Env.PyObject_SetItem(m, d, rm, a3)
	a = m.M
	rn = Gz
	goto f0
f1:
	rp = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < rp {
		goto cx
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = rq
	if rq != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cx:
	GA = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[14])))
	cQ = Fn3180(m, GB)
	a = m.M
	if cQ == 0 {
		goto a2
	}
	rr = 0
	d2 = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[174])))
	GD = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[34])))
	GE = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[1])))
	GF = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[175])))
	cR = Fn3179(m, d2+776896, rr, GC, GD, GE, GF)
	a = m.M
	if cR == 0 {
		t2 = 0
		t3 = rr
		t4 = cQ
		goto a1
	}
	GG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cR
	rs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rs
	bN = Fn3185(m, cQ, b+52, -2147483647, rs)
	a = m.M
	rt = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < rt {
		goto cy
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = ru
	if ru != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
cy:
	rv = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < rv {
		goto cz
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = rw
	if rw != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
cz:
	if bN == 0 {
		goto a2
	}
	GH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	GI = m.G9
	GJ = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[176])))
	if GH != GI {
		goto f2
	}
	GK = m.Env.PyDict_SetItem(m, d, rx, bN)
	a = m.M
	ry = GK
f3:
	rz = 0
	if rz <= ry {
		goto f4
	}
	hj = 0
	G = F
	H = 374
	I = hj
	J = C
	K = rz
	L = hj
	N = hj
	O = d
	P = bN
	goto d
f2:
	GL = m.Env.PyObject_SetItem(m, d, rx, bN)
	a = m.M
	ry = GL
	goto f3
f4:
	rA = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < rA {
		goto cA
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = rB
	if rB != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
cA:
	rC = 0
	d3 = m.G1
	GM = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[177])))
	GN = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[34])))
	GO = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[1])))
	GP = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[178])))
	bj = Fn3179(m, d3+776912, rC, GM, GN, GO, GP)
	a = m.M
	if bj == 0 {
		eY = 0
		G = F
		H = 381
		I = eY
		J = C
		K = rC
		L = eY
		N = eY
		O = d
		P = eY
		goto d
	}
	GQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	GR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	GS = m.G9
	GT = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[179])))
	if GR != GS {
		goto f5
	}
	GU = m.Env.PyDict_SetItem(m, d, rD, bj)
	a = m.M
	rE = GU
f6:
	rF = 0
	if rF <= rE {
		goto f7
	}
	hk = 0
	G = F
	H = 381
	I = hk
	J = C
	K = rF
	L = hk
	N = hk
	O = d
	P = bj
	goto d
f5:
	GV = m.Env.PyObject_SetItem(m, d, rD, bj)
	a = m.M
	rE = GV
	goto f6
f7:
	rG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < rG {
		goto cB
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = rH
	if rH != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cB:
	rI = 0
	d4 = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[180])))
	GX = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[34])))
	GY = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[1])))
	GZ = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[181])))
	bk = Fn3179(m, d4+776928, rI, GW, GX, GY, GZ)
	a = m.M
	if bk == 0 {
		eZ = 0
		G = F
		H = 389
		I = eZ
		J = C
		K = rI
		L = eZ
		N = eZ
		O = d
		P = eZ
		goto d
	}
	G2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	G4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G5 = m.G9
	Ha = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[182])))
	if G4 != G5 {
		goto f8
	}
	Hb = m.Env.PyDict_SetItem(m, d, rJ, bk)
	a = m.M
	rK = Hb
f9:
	rL = 0
	if rL <= rK {
		goto ga
	}
	hl = 0
	G = F
	H = 389
	I = hl
	J = C
	K = rL
	L = hl
	N = hl
	O = d
	P = bk
	goto d
f8:
	Hc = m.Env.PyObject_SetItem(m, d, rJ, bk)
	a = m.M
	rK = Hc
	goto f9
ga:
	rM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < rM {
		goto cC
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = rN
	if rN != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cC:
	Hd = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[149])))
	bO = Fn3184(m, F, He, C, d)
	a = m.M
	if bO == 0 {
		rO = 0
		hB = F
		hC = eV
		hD = rO
		hE = C
		hF = rO
		hG = d
		goto H
	}
	Hf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	rP = 0
	rQ = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[1])))
	Hh = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[149])))
	Hi = m.Env.PyDict_SetItem(m, Hg, Hh, bO)
	a = m.M
	if !(rP <= Hi) {
		hm = 0
		G = F
		H = eV
		I = hm
		J = C
		K = rP
		L = hm
		N = hm
		O = d
		P = bO
		goto d
	}
	rR = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < rR {
		goto cD
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = rS
	if rS != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cD:
	rT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < rT {
		goto cE
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = rU
	if rU != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cE:
	rV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < rV {
		goto cF
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = rW
	if rW != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cF:
	rX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < rX {
		goto cG
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = rY
	if rY != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cG:
	Hj = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[84])))
	cS = Fn3180(m, Hk)
	a = m.M
	if cS == 0 {
		p = 1
		q = 399
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cS
	aa = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aa == 0 {
		hn = 0
		aG = 399
		aH = hn
		aI = cS
		aJ = hn
		aK = hn
		goto j
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < rZ {
		goto cH
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = r0
	if r0 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
cH:
	r1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < r1 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = r1 + 1
gb:
	ho = 399
	R = Fn3181(m, aa)
	a = m.M
	if R == 0 {
		e0 = 0
		s = aa
		t = ho
		u = e0
		v = aa
		w = e0
		x = e0
		y = e0
		goto c
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < r2 {
		goto cI
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = r3
	if r3 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cI:
	U = Fn3182(m, R)
	a = m.M
	if U != 0 {
		goto gc
	}
	r5 = 0
gd:
	e1 = 0
	G = aa
	H = ho
	I = e1
	J = r5
	K = 0
	L = e1
	N = e1
	O = R
	P = e1
	goto d
ge:
	if R == aa {
		goto cJ
	}
	r6 = 0
	Hn = m.G1
	Ho = m.Env.PyDict_SetItemString(m, r, Hn+95045, aa)
	a = m.M
	if r6 <= Ho {
		goto cJ
	}
	tQ = aa
	tR = ho
	tS = 0
	tT = r6
gf:
	tU = 0
	G = tQ
	H = tR
	I = tS
	J = U
	K = tT
	L = tU
	N = tU
	O = R
	P = r
	goto d
gc:
	hp = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[183])))
	Hl = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[34])))
	Hm = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[184])))
	r = Fn3183(m, U, R, r4, r4, Hl, Hm)
	a = m.M
	if r != 0 {
		goto ge
	}
	r5 = U
	goto gd
r:
	aG = ee
	aH = R
	aI = U
	aJ = 0
	aK = r
	goto j
cJ:
	r7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < r7 {
		goto cK
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = r8
	if r8 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cK:
	Hp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Hq = m.G9
	r9 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[4])))
	sb = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[86])))
	if Hp != Hq {
		goto gg
	}
	Hr = m.Env.PyDict_SetItem(m, r, sb, sa)
	a = m.M
	sc = Hr
gh:
	hq = 0
	if hq <= sc {
		goto gi
	}
	aG = 406
	aH = R
	aI = U
	aJ = hq
	aK = r
	goto j
gg:
	Hs = m.Env.PyObject_SetItem(m, r, sb, sa)
	a = m.M
	sc = Hs
	goto gh
gi:
	hr = 408
	Ht = m.G1
	Hu = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[14])))
	cT = Fn3180(m, Hu)
	a = m.M
	if cT == 0 {
		aG = hr
		aH = R
		aI = U
		aJ = hq
		aK = r
		goto j
	}
	sd = 0
	d5 = m.G1
	Hv = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[185])))
	Hw = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[34])))
	Hx = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[1])))
	Hy = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[186])))
	bP = Fn3179(m, d5+776944, sd, Hv, Hw, Hx, Hy)
	a = m.M
	if bP == 0 {
		se = 0
		aL = hr
		aM = cT
		aN = R
		aO = U
		aP = se
		aQ = sd
		aR = r
		aS = se
		goto l
	}
	Hz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	HA = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(bP)+64)) = hs
	sf = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < sf {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(hs))) = sf + 1
gj:
	sg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sg
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	bQ = Fn3185(m, cT, b+52, -2147483647, sg)
	a = m.M
	sh = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < sh {
		goto cL
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = si
	if si != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cL:
	sj = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < sj {
		goto cM
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = sk
	if sk != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
cM:
	if bQ == 0 {
		ee = hr
		goto r
	}
	HB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	HC = m.G9
	HD = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[188])))
	if HB != HC {
		goto gk
	}
	HE = m.Env.PyDict_SetItem(m, r, sl, bQ)
	a = m.M
	sm = HE
gl:
	sn = 0
	if sn <= sm {
		goto gm
	}
	bX = bQ
	bY = 408
	bZ = sn
o:
	tQ = bX
	tR = bY
	tS = bZ
	tT = 0
	goto gf
gk:
	HF = m.Env.PyObject_SetItem(m, r, sl, bQ)
	a = m.M
	sm = HF
	goto gl
gm:
	so = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < so {
		goto cN
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = sp
	if sp != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
cN:
	ht = 416
	HG = m.G1
	HH = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[14])))
	cU = Fn3180(m, HH)
	a = m.M
	if cU == 0 {
		ee = ht
		goto r
	}
	hu = 0
	d6 = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[189])))
	HJ = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[34])))
	HK = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[1])))
	HL = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[190])))
	cV = Fn3179(m, d6+776960, hu, HI, HJ, HK, HL)
	a = m.M
	if cV == hu {
		uX = ht
		uY = R
		uZ = U
		u0 = cU
		u1 = hu
		u2 = r
		goto aK
	}
	HM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cV
	sq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sq
	bR = Fn3185(m, cU, b+52, -2147483647, sq)
	a = m.M
	sr = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < sr {
		goto cO
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = ss
	if ss != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
cO:
	st = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < st {
		goto cP
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = su
	if su != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
cP:
	if bR == 0 {
		ee = ht
		goto r
	}
	HN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	HO = m.G9
	HP = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[191])))
	if HN != HO {
		goto gn
	}
	HQ = m.Env.PyDict_SetItem(m, r, sv, bR)
	a = m.M
	sw = HQ
gp:
	sx = 0
	if sx <= sw {
		goto gq
	}
	bX = bR
	bY = 416
	bZ = sx
	goto o
gn:
	HR = m.Env.PyObject_SetItem(m, r, sv, bR)
	a = m.M
	sw = HR
	goto gp
gq:
	sy = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < sy {
		goto cQ
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = sz
	if sz != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cQ:
	hv = 423
	HS = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[14])))
	cW = Fn3180(m, HT)
	a = m.M
	if cW == 0 {
		ee = hv
		goto r
	}
	sA = 0
	d7 = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[192])))
	HV = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[34])))
	HW = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[1])))
	HX = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[193])))
	cX = Fn3179(m, d7+776976, sA, HU, HV, HW, HX)
	a = m.M
	if cX == 0 {
		tV = hv
		tW = R
		tX = U
		tY = sA
		tZ = r
		t0 = cW
		goto d2
	}
	HY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cX
	sB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sB
	bS = Fn3185(m, cW, b+52, -2147483647, sB)
	a = m.M
	sC = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < sC {
		goto cR
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = sD
	if sD != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
cR:
	sE = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < sE {
		goto cS
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = sF
	if sF != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
cS:
	if bS == 0 {
		ee = hv
		goto r
	}
	HZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	H0 = m.G9
	H1 = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[194])))
	if HZ != H0 {
		goto gr
	}
	H2 = m.Env.PyDict_SetItem(m, r, sG, bS)
	a = m.M
	sH = H2
gs:
	sI = 0
	if sI <= sH {
		goto gt
	}
	bX = bS
	bY = 423
	bZ = sI
	goto o
gr:
	H3 = m.Env.PyObject_SetItem(m, r, sG, bS)
	a = m.M
	sH = H3
	goto gs
gt:
	sJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < sJ {
		goto cT
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = sK
	if sK != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
cT:
	sL = 0
	d8 = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[195])))
	H5 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[34])))
	H6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[1])))
	H7 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[196])))
	bl = Fn3179(m, d8+776992, sL, H4, H5, H6, H7)
	a = m.M
	if bl == 0 {
		aG = 431
		aH = R
		aI = U
		aJ = sL
		aK = r
		goto j
	}
	H8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	H9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Ia = m.G9
	Ib = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(Ib)+uint32(_consts[197])))
	if H9 != Ia {
		goto gu
	}
	Ic = m.Env.PyDict_SetItem(m, r, sM, bl)
	a = m.M
	sN = Ic
gv:
	sO = 0
	if sO <= sN {
		goto gw
	}
	bX = bl
	bY = 431
	bZ = sO
	goto o
gu:
	Id = m.Env.PyObject_SetItem(m, r, sM, bl)
	a = m.M
	sN = Id
	goto gv
gw:
	sP = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < sP {
		goto cU
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = sQ
	if sQ != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cU:
	sR = 0
	d9 = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[198])))
	If = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[34])))
	Ig = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[1])))
	Ih = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[199])))
	a4 = Fn3179(m, d9+777008, sR, Ie, If, Ig, Ih)
	a = m.M
	if a4 == 0 {
		aG = 440
		aH = R
		aI = U
		aJ = sR
		aK = r
		goto j
	}
	Ii = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	Ij = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(a4)+64)) = hw
	sS = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < sS {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = sS + 1
gx:
	Ik = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Il = m.G9
	Im = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[200])))
	if Ik != Il {
		goto gy
	}
	In = m.Env.PyDict_SetItem(m, r, sT, a4)
	a = m.M
	sU = In
gz:
	sV = 0
	if sV <= sU {
		goto gA
	}
	bX = a4
	bY = 440
	bZ = sV
	goto o
gy:
	Io = m.Env.PyObject_SetItem(m, r, sT, a4)
	a = m.M
	sU = Io
	goto gz
gA:
	sW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < sW {
		goto cV
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = sX
	if sX != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cV:
	sY = 0
	ea = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[201])))
	Iq = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[34])))
	Ir = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[1])))
	Is = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[202])))
	a5 = Fn3179(m, ea+777024, sY, Ip, Iq, Ir, Is)
	a = m.M
	if a5 == 0 {
		aG = 453
		aH = R
		aI = U
		aJ = sY
		aK = r
		goto j
	}
	It = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	Iu = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(a5)+64)) = hx
	sZ = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < sZ {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(hx))) = sZ + 1
gB:
	Iv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Iw = m.G9
	Ix = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[204])))
	if Iv != Iw {
		goto gC
	}
	Iy = m.Env.PyDict_SetItem(m, r, s0, a5)
	a = m.M
	s1 = Iy
gD:
	s2 = 0
	if s2 <= s1 {
		goto gE
	}
	bX = a5
	bY = 453
	bZ = s2
	goto o
gC:
	Iz = m.Env.PyObject_SetItem(m, r, s0, a5)
	a = m.M
	s1 = Iz
	goto gD
gE:
	s3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < s3 {
		goto cW
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = s4
	if s4 != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cW:
	IA = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[183])))
	bT = Fn3184(m, U, IB, R, r)
	a = m.M
	if bT == 0 {
		aG = 399
		aH = R
		aI = U
		aJ = 0
		aK = r
		goto j
	}
	IC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	s5 = 0
	s6 = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[1])))
	IE = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[183])))
	IF = m.Env.PyDict_SetItem(m, ID, IE, bT)
	a = m.M
	if !(s5 <= IF) {
		bX = bT
		bY = 399
		bZ = s5
		goto o
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < s7 {
		goto cX
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = s8
	if s8 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
cX:
	s9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < s9 {
		goto cY
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ta
	if ta != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cY:
	tb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < tb {
		goto cZ
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = tc
	if tc != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cZ:
	td = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < td {
		goto c0
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = te
	if te != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
c0:
	IG = m.G1
	IH = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[84])))
	bm = Fn3180(m, IH)
	a = m.M
	if bm == 0 {
		goto c1
	}
	II = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[205])))
	IJ = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	tg = *(*int32)(unsafe.Add(a, uint32(IJ)+72))
	if tg == 0 {
		goto gF
	}
	IK = m.T0[tg].(func(*base.Module, int32, int32) int32)(m, bm, tf)
	a = m.M
	bU = IK
gG:
	if bU != 0 {
		goto gH
	}
	c4 = 474
	c5 = bm
	goto s
c1:
	p = 1
	q = 474
	goto b
gF:
	IL = m.Env.PyObject_GetAttr(m, bm, tf)
	a = m.M
	bU = IL
	goto gG
gH:
	th = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < th {
		goto c2
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ti
	if ti != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
c2:
	IM = m.G1
	IN = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[26])))
	eb = Fn3180(m, IN)
	a = m.M
	if eb == 0 {
		hM = bU
		hN = 474
		hO = 0
		goto av
	}
	tj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eb
	e2 = Fn3185(m, bU, b+52, -2147483647, tj)
	a = m.M
	tk = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < tk {
		goto c3
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = tl
	if tl != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
c3:
	tm = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < tm {
		goto c4
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = tn
	if tn != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
c4:
	if e2 == 0 {
		goto c1
	}
	to = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < to {
		goto c5
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = tp
	if tp != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
c5:
	IO = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[149])))
	bn = Fn3180(m, IP)
	a = m.M
	if bn == 0 {
		goto c6
	}
	IQ = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[205])))
	IR = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	tr = *(*int32)(unsafe.Add(a, uint32(IR)+72))
	if tr == 0 {
		goto gI
	}
	IS = m.T0[tr].(func(*base.Module, int32, int32) int32)(m, bn, tq)
	a = m.M
	bV = IS
gJ:
	if bV != 0 {
		goto gK
	}
	c4 = 475
	c5 = bn
	goto s
c6:
	p = 1
	q = 475
	goto b
gI:
	IT = m.Env.PyObject_GetAttr(m, bn, tq)
	a = m.M
	bV = IT
	goto gJ
gK:
	ts = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ts {
		goto c7
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = tt
	if tt != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
c7:
	IU = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[27])))
	ec = Fn3180(m, IV)
	a = m.M
	if ec == 0 {
		hy = 0
		aG = 475
		aH = hy
		aI = bV
		aJ = hy
		aK = hy
		goto j
	}
	tu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tu
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ec
	e3 = Fn3185(m, bV, b+52, -2147483647, tu)
	a = m.M
	tv = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < tv {
		goto c8
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = tw
	if tw != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
c8:
	tx = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < tx {
		goto c9
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ty
	if ty != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
c9:
	if e3 == 0 {
		goto c6
	}
	tz = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < tz {
		goto da
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = tA
	if tA != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
da:
	IW = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[183])))
	bo = Fn3180(m, IX)
	a = m.M
	if bo == 0 {
		goto db
	}
	IY = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[205])))
	IZ = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	tC = *(*int32)(unsafe.Add(a, uint32(IZ)+72))
	if tC == 0 {
		goto gL
	}
	I0 = m.T0[tC].(func(*base.Module, int32, int32) int32)(m, bo, tB)
	a = m.M
	bW = I0
gM:
	if bW != 0 {
		goto gN
	}
	c4 = 476
	c5 = bo
	goto s
db:
	p = 1
	q = 476
	goto b
gL:
	I1 = m.Env.PyObject_GetAttr(m, bo, tB)
	a = m.M
	bW = I1
	goto gM
gN:
	tD = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < tD {
		goto dc
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = tE
	if tE != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
dc:
	I2 = m.G1
	I3 = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[27])))
	ed = Fn3180(m, I3)
	a = m.M
	if ed == 0 {
		hM = bW
		hN = 476
		hO = 0
		goto av
	}
	tF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ed
	e4 = Fn3185(m, bW, b+52, -2147483647, tF)
	a = m.M
	tG = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < tG {
		goto dd
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = tH
	if tH != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
dd:
	tI = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < tI {
		goto de
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = tJ
	if tJ != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
de:
	if e4 == 0 {
		goto db
	}
	tK = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < tK {
		goto df
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = tL
	if tL != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
df:
	cY = m.Env.PyDict_New(m)
	a = m.M
	if cY == 0 {
		goto g
	}
	tM = 0
	tN = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[1])))
	I5 = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[206])))
	I6 = m.Env.PyDict_SetItem(m, I4, I5, cY)
	a = m.M
	if !(tM <= I6) {
		fE = 1
		fF = cY
		fG = tM
		goto V
	}
	tO = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < tO {
		goto k
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = tP
	if tP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	goto k
dk:
	Je = m.Env.PyErr_Occurred(m)
	a = m.M
	if Je != 0 {
		goto k
	}
	Jf = m.G1
	Jg = m.G3
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)))
	m.Env.PyErr_SetString(m, Jh, Jf+24578)
	a = m.M
	goto k
dm:
	vF = 0
	goto dn
}
func Fn10741(m *base.Module, l0 int32) int32 {
	a := m.M
	var z7, b, z8, jn, z9, Aa, Ab, jo, jp, gx, hf, jq, jr, js, jt, ju int32
	var jv, hg, Ac, Ad, Ae, Af, hh, jw, hi, jx, Ag, jy, hj, Ah, jz, Ai int32
	var jA, jB, jC, jD, jE, jF, jG, hk, aS, ex, jH, jI, hl, Aj, Ak, df int32
	var gy, cD, Al, Am, jJ, jK, An, jL, jM, hm, ey, Ao, Ap, hn, gz, ho int32
	var hp, gA, gB, hq, hr, gC, hs, Aq, Ar, jN, jO, gD, As, gE, jP, jQ int32
	var At, jR, jS, ht, gF, jT, Au, jU, jV, hu, hv, jW, jX, jY, jZ, j0 int32
	var hw, j1, Av, Aw, Ax, j2, an, Ay, j3, aF, Az, j4, AA, j5, AB, j6 int32
	var AC, j7, AD, j8, AE, j9, AF, ka, AG, kb, AH, kc, AI, kd, AJ, ke int32
	var AK, kf, AL, kg, AM, kh, AN, ki, AO, ez, eA, kj, kk, kl, km, kn int32
	var AP, ko, AQ, AR, AS, kp, eB, kq, kr, ks, kt, AT, AU, ku, AV, AW int32
	var hx, AX, kv, AY, AZ, A0, hy, A1, A2, A3, A4, hz, A5, A6, kw, A7 int32
	var A8, A9, Ba, Bb, Bc, Bd, Be, Bf, Bg, Bh, Bi, Bj, Bk, gG, Bl, Bm int32
	var dg, kx, Bn, Bo, Bp, ky, kz, eC, gH, Bq, Br, dh, kA, Bs, Bt, Bu int32
	var kB, kC, hA, Bv, kD, Bw, aT, hB, kE, kF, di, Bx, dj, kG, kH, By int32
	var Bz, BA, kI, kJ, dk, kK, BB, BC, BD, kL, kM, dl, kN, BE, BF, BG int32
	var kO, kP, kQ, kR, gI, BH, BI, BJ, BK, aU, hC, BL, BM, dm, kS, dn int32
	var kT, BN, BO, BP, kU, kV, do, kW, kX, BQ, BR, BS, kY, kZ, dp, k0 int32
	var k1, BT, BU, BV, k2, k3, k4, k5, ao, BW, BX, BY, BZ, B0, B1, B2 int32
	var B3, B4, B5, B6, B7, dq, ay, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg int32
	var Ch, Ci, hD, k6, dr, Cj, Ck, Cl, k7, k8, k9, la, lb, hE, Cm, Cn int32
	var Co, bu, lc, ld, gJ, le, ds, lf, Cp, Cq, Cr, lg, lh, dt, li, Cs int32
	var Ct, Cu, lj, lk, ll, lm, ln, Cv, hF, Cw, cE, lo, Cx, Cy, du, lp int32
	var lq, Cz, CA, CB, lr, ls, lt, lu, gK, CC, CD, CE, CF, aV, hG, lv int32
	var lw, dv, lx, dw, ly, CG, CH, CI, lz, lA, dx, lB, CJ, CK, CL, lC int32
	var lD, dy, lE, CM, CN, CO, lF, lG, lH, lI, lJ, CP, aG, CQ, cF, lK int32
	var CR, lL, dz, lM, CS, CT, CU, lN, lO, lP, lQ, eD, CV, CW, CX, CY int32
	var CZ, az, gL, lR, lS, lT, cl, lU, dA, lV, C0, C1, C2, lW, lX, dB int32
	var lY, C3, C4, C5, lZ, l1, dC, l2, C6, C7, C8, l3, l4, dD, l5, C9 int32
	var Da, Db, l6, l7, l8, l9, ma, Dc, bv, mb, mc, gM, md, dE, me, Dd int32
	var De, Df, mf, mg, dF, mh, Dg, Dh, Di, mi, mj, mk, ml, a5, Dj, Dk int32
	var Dl, Dm, Dn, Do, Dp, Dq, Dr, Ds, dG, bh, Dt, Du, Dv, Dw, Dx, Dy int32
	var Dz, DA, DB, hH, mm, dH, DC, DD, DE, mn, mo, mp, mq, mr, bL, DF int32
	var DG, DH, DI, DJ, DK, DL, DM, dI, cm, DN, DO, DP, DQ, DR, DS, DT int32
	var hI, ms, dJ, DU, DV, DW, mt, mu, mv, mw, mx, eE, DX, DY, DZ, D0 int32
	var D1, aA, gN, my, mz, mA, cn, mB, dK, mC, D2, D3, D4, mD, mE, dL int32
	var mF, D5, D6, D7, mG, mH, dM, mI, D8, D9, Ea, mJ, mK, dN, mL, Eb int32
	var Ec, Ed, mM, mN, mO, mP, hJ, Ee, Ef, Eg, Eh, mQ, Ei, Ej, eF, mR int32
	var Ek, El, dO, mS, mT, mU, mV, Em, En, Eo, mW, mX, hK, hL, Ep, mY int32
	var Eq, G, hM, co, mZ, m0, Er, Es, Et, hN, eG, Eu, Ev, Ew, Ex, bM int32
	var Ey, eH, Ez, EA, EB, m1, EC, ED, m2, m3, m4, m5, eI, bi, m6, m7 int32
	var EE, EF, EG, m8, m9, EH, EI, EJ, hO, eJ, EK, EL, EM, EN, bN, EO int32
	var eK, EP, EQ, ER, na, ES, ET, nb, nc, nd, ne, hP, cp, nf, ng, EU int32
	var EV, EW, hQ, eL, EX, EY, EZ, E0, bO, E1, eM, E2, E3, E4, nh, E5 int32
	var E6, ni, nj, nk, nl, dP, aW, nm, nn, E7, E8, E9, no, np, Fa, Fb int32
	var Fc, nq, nr, Fd, Fe, Ff, hR, eN, Fg, Fh, Fi, Fj, bP, Fk, eO, Fl int32
	var Fm, Fn, ns, Fo, Fp, nt, nu, nv, nw, nx, Fq, Fr, ny, Fs, cG, Ft int32
	var nz, nA, Fu, Fv, Fw, nB, nC, nD, nE, nF, Fx, Fy, eP, dQ, nG, nH int32
	var hS, nI, Fz, FA, FB, nJ, nK, FC, FD, bw, FE, FF, FG, FH, nL, nM int32
	var nN, nO, nP, nQ, nR, nS, nT, FI, FJ, cH, nU, FK, nV, dR, nW, FL int32
	var FM, FN, nX, nY, nZ, n0, n1, FO, FP, cI, n2, FQ, n3, dS, n4, FR int32
	var FS, FT, n5, n6, n7, n8, n9, FU, FV, cJ, oa, FW, ob, dT, oc, FX int32
	var FY, FZ, od, oe, of, og, oh, F0, F1, cK, oi, F2, oj, dU, ok, F3 int32
	var F4, F5, ol, om, on, oo, gO, F6, F7, F8, F9, aX, hT, op, oq, dV int32
	var or, dW, os, Ga, Gb, Gc, ot, ou, dX, ov, Gd, Ge, Gf, ow, ox, dY int32
	var oy, Gg, Gh, Gi, oz, oA, oB, oC, Gj, Gk, aY, gP, cq, Gl, Gm, cL int32
	var oD, Gn, Go, dZ, eQ, bQ, gQ, oE, oF, oG, oH, Gp, Gq, cM, gR, Gr int32
	var Gs, d0, d1, hU, oI, oJ, oK, oL, d2, oM, oN, oO, oP, d3, eR, oQ int32
	var oR, oS, oT, hV, oU, Gt, Gu, Gv, oV, oW, Gw, Gx, aZ, Gy, Gz, bx int32
	var GA, GB, cN, oX, GC, oY, d4, d5, hW, oZ, o0, o1, o2, GD, o3, d6 int32
	var o4, o5, d7, o6, o7, o8, o9, GE, d8, pa, pb, d9, pc, pd, pe, pf int32
	var eS, pg, GF, GG, GH, ph, pi, GI, GJ, cr, hX, GK, GL, ea, GM, eb int32
	var pj, pk, pl, ec, pm, pn, po, pp, pq, pr, ps, GN, GO, GP, pt, pu int32
	var GQ, GR, ed, pv, ap, pw, px, py, r, pz, pA, pB, E, pC, pD, pE int32
	var pF, pG, hY, pH, GS, GT, j, pI, pJ, GU, GV, pK, pL, GW, GX, pM int32
	var pN, pO, GY, GZ, pP, hZ, pQ, Y, G4, Ha, Hb, Hc, Hd, He, Hf, Hg int32
	var Hh, Hi, Hj, Hk, Hl, Hm, Hn, Ho, Hp, Hq, Hr, Hs, Ht, Hu, Hv, Hw int32
	var Hx, Hy, Hz, HA, HB, HC, HD, HE, HF, HG, HH, HI, HJ, HK, HL, HM int32
	var HN, HO, HP, HQ, HR, HS, HT, HU, HV, HW, HX, HY, HZ, H0, H1, H2 int32
	var H3, H4, H5, H6, H7, H8, H9, pR, Ia, Ib, pS, pT, pU, pV, eT, aH int32
	var pW, Ic, Id, Ie, pX, If, Ig, Ih, pY, Ii, Ij, Ik, eU, pZ, Il, Im int32
	var In, Io, aN, Ip, Iq, Ir, p0, p1, h0, Is, It, p2, Iu, Iv, eV, Iw int32
	var Ix, Iy, p3, Iz, IA, p4, p5, p6, p7, bR, p8, p9, qa, IB, IC, ID int32
	var eW, qb, IE, IF, IG, IH, bS, II, eX, IJ, IK, IL, qc, IM, IN, qd int32
	var qe, qf, qg, h1, bT, qh, IO, IP, IQ, eY, qi, IR, IS, IT, IU, bU int32
	var IV, eZ, IW, IX, IY, qj, IZ, I0, qk, ql, qm, qn, bj, qo, h2, qp int32
	var I1, I2, I3, qq, qr, I4, I5, I6, e0, qs, I7, I8, I9, Ja, bV, Jb int32
	var e1, Jc, Jd, Je, qt, Jf, Jg, qu, qv, qw, qx, h3, bW, qy, Jh, Ji int32
	var Jj, e2, qz, Jk, Jl, Jm, Jn, bX, Jo, e3, Jp, Jq, Jr, qA, Js, Jt int32
	var qB, qC, qD, qE, Ju, Jv, cO, Jw, qF, qG, Jx, Jy, Jz, qH, qI, qJ int32
	var qK, qL, qM, qN, qO, ac, i, N, qP, JA, JB, JC, qQ, JD, JE, JF int32
	var qR, JG, JH, JI, qS, JJ, JK, JL, qT, JM, JN, JO, qU, JP, JQ, JR int32
	var qV, JS, JT, JU, qW, JV, JW, JX, qX, JY, JZ, J0, qY, J1, J2, J3 int32
	var qZ, J4, J5, J6, q0, J7, J8, J9, q1, Ka, Kb, Kc, q2, Kd, Ke, Kf int32
	var q3, Kg, Kh, Ki, q4, Kj, Kk, Kl, q5, Km, Kn, Ko, q6, Kp, Kq, Kr int32
	var q7, Ks, Kt, Ku, q8, Kv, Kw, Kx, q9, Ky, Kz, KA, ra, KB, KC, KD int32
	var rb, KE, KF, KG, rc, KH, KI, KJ, rd, KK, KL, KM, re, KN, KO, KP int32
	var rf, KQ, KR, KS, e4, rg, KT, KU, KV, KW, a0, KX, gS, KY, KZ, rh int32
	var K0, K1, ri, K2, K3, e5, rj, rk, K4, K5, K6, rl, rm, h4, K7, K8 int32
	var K9, La, h5, Lb, Lc, Ld, Le, h6, Lf, Lg, Lh, Li, h7, Lj, Lk, Ll int32
	var Lm, h8, Ln, Lo, Lp, Lq, h9, Lr, Ls, Lt, Lu, ia, Lv, Lw, Lx, Ly int32
	var ib, Lz, LA, LB, LC, ic, LD, LE, LF, LG, id, LH, LI, LJ, LK, ie int32
	var LL, LM, LN, LO, ig, LP, LQ, LR, LS, ih, LT, LU, LV, LW, ii, LX int32
	var LY, LZ, L0, O, L3, L5, ee, L7, Ma, Mb, rn, ro, Mc, Md, ef, Me int32
	var Mf, Mg, rp, rq, Mh, Mi, eg, Mj, Mk, Ml, rr, rs, Mm, Mn, eh, Mo int32
	var Mp, Mq, rt, ru, Mr, Ms, ei, Mt, Mu, Mv, rv, rw, Mw, Mx, ej, My int32
	var Mz, MA, rx, ry, MB, MC, ek, MD, ME, MF, rz, rA, MG, MH, el, MI int32
	var MJ, MK, rB, rC, ML, MM, em, MN, MO, MP, rD, rE, MQ, MR, en, MS int32
	var MT, MU, rF, rG, ij, rH, MV, MW, MX, rI, rJ, MY, MZ, by, M0, M1 int32
	var bz, M2, M3, bA, M4, M5, bB, e6, rK, aO, M6, rL, rM, rN, M7, rO int32
	var rP, rQ, M8, rR, rS, rT, M9, rU, rV, rW, ik, rX, Na, Nb, Nc, rY int32
	var rZ, Nd, Ne, eo, aq, r0, r1, r2, gT, d, r3, r4, r5, e, il, r6 int32
	var r7, Nf, c, r8, Ng, Nh, r9, sa, Ni, Nj, sb, sc, sd, Nk, Nl, se int32
	var im, L, sf, a1, sg, Nm, Nn, No, sh, si, Np, Nq, Nr, sj, sk, Ns int32
	var Nt, Nu, sl, sm, Nv, Nw, Nx, sn, so, Ny, Nz, NA, sp, sq, NB, NC int32
	var ND, sr, ss, NE, NF, NG, st, su, NH, NI, NJ, sv, sw, NK, NL, NM int32
	var sx, sy, NN, NO, NP, sz, sA, NQ, NR, NS, e7, NT, NU, NV, NW, aP int32
	var in, NX, io, NY, NZ, sB, N0, N1, sC, N2, N3, e8, N4, N5, N6, sD int32
	var N7, N8, sE, sF, sG, sH, sI, cs, sJ, N9, Oa, Ob, e9, sK, Oc, Od int32
	var Oe, Of, bY, Og, fa, Oh, Oi, Oj, sL, Ok, Ol, sM, sN, sO, sP, ip int32
	var a6, sQ, Om, On, Oo, sR, Op, Oq, Or, sS, Os, Ot, Ou, sT, Ov, Ow int32
	var Ox, sU, Oy, Oz, OA, fb, OB, OC, OD, OE, cP, OF, fc, sV, OG, OH int32
	var cQ, sW, sX, OI, OJ, OK, sY, OL, OM, sZ, s0, s1, s2, aa, s3, cR int32
	var s4, ON, OO, OP, s5, s6, OQ, OR, OS, s7, s8, OT, OU, OV, s9, ta int32
	var OW, OX, OY, tb, tc, OZ, O0, O1, iq, td, O2, O3, O4, fd, O5, O6 int32
	var O7, O8, ct, O9, fe, cS, te, tf, tg, Pa, Pb, Pc, th, Pd, Pe, ti int32
	var tj, tk, tl, bk, tm, ir, tn, Pf, Pg, Ph, to, tp, Pi, Pj, Pk, ff int32
	var tq, Pl, Pm, Pn, Po, bZ, Pp, fg, Pq, Pr, Ps, tr, Pt, Pu, ts, tt int32
	var tu, tv, gU, cu, tw, Pv, Pw, Px, fh, tx, Py, Pz, PA, PB, cT, PC int32
	var fi, ty, PD, PE, cU, tz, tA, PF, PG, PH, tB, PI, PJ, tC, tD, tE int32
	var tF, is, cv, tG, PK, PL, PM, fj, tH, PN, PO, PP, PQ, b0, PR, fk int32
	var PS, PT, PU, tI, PV, PW, tJ, tK, tL, tM, it, cw, tN, PX, PY, PZ int32
	var fl, tO, P0, P1, P2, P3, b1, P4, fm, P5, P6, P7, tP, P8, P9, tQ int32
	var tR, tS, tT, iu, cx, tU, Qa, Qb, Qc, fn, tV, Qd, Qe, Qf, Qg, b2 int32
	var Qh, fo, Qi, Qj, Qk, tW, Ql, Qm, tX, tY, tZ, t0, iv, cy, t1, Qn int32
	var Qo, Qp, fp, t2, Qq, Qr, Qs, Qt, b3, Qu, fq, Qv, Qw, Qx, t3, Qy int32
	var Qz, t4, t5, t6, t7, iw, bC, QA, QB, QC, QD, a7, t8, QE, QF, QG int32
	var t9, QH, QI, QJ, ua, QK, QL, QM, ub, QN, QO, QP, fr, uc, QQ, QR int32
	var QS, QT, bD, QU, ud, ue, uf, ug, uh, ui, QV, QW, QX, uj, QY, QZ int32
	var uk, ul, um, un, b4, uo, up, uq, Q0, Q1, Q2, fs, ur, Q3, Q4, Q5 int32
	var Q6, b5, Q7, ft, Q8, Q9, Ra, us, Rb, Rc, ut, uu, uv, uw, ux, bl int32
	var Rd, Re, Rf, Rg, aQ, uy, uz, uA, Rh, Ri, Rj, uB, uC, Rk, Rl, Rm int32
	var uD, uE, Rn, Ro, Rp, uF, uG, Rq, Rr, Rs, uH, uI, Rt, Ru, Rv, uJ int32
	var fu, Rw, Rx, Ry, Rz, bE, RA, uK, uL, uM, uN, uO, uP, RB, RC, RD int32
	var uQ, RE, RF, uR, uS, uT, uU, uV, a8, uW, RG, RH, RI, uX, RJ, RK int32
	var RL, uY, RM, RN, RO, uZ, RP, RQ, RR, u0, RS, RT, RU, fv, u1, RV int32
	var RW, RX, RY, b6, RZ, fw, R0, R1, R2, u2, R3, R4, u3, u4, u5, u6 int32
	var ar, u7, ep, u8, R5, R6, R7, u9, va, R8, R9, Sa, vb, vc, Sb, Sc int32
	var Sd, vd, ve, Se, Sf, Sg, vf, vg, Sh, Si, Sj, fx, vh, Sk, Sl, Sm int32
	var Sn, b7, So, fy, Sp, Sq, Sr, vi, Ss, St, vj, vk, vl, vm, vn, a9 int32
	var vo, Su, Sv, Sw, vp, Sx, Sy, Sz, vq, SA, SB, SC, vr, SD, SE, SF int32
	var vs, SG, SH, SI, fz, vt, SJ, SK, SL, SM, b8, SN, fA, SO, SP, SQ int32
	var vu, SR, SS, vv, vw, vx, vy, as, vz, eq, vA, ST, SU, SV, vB, vC int32
	var SW, SX, SY, vD, vE, SZ, S0, S1, vF, vG, S2, S3, S4, vH, vI, S5 int32
	var S6, S7, fB, vJ, S8, S9, Ta, Tb, b9, Tc, fC, Td, Te, Tf, vK, Tg int32
	var Th, vL, vM, vN, vO, vP, bF, vQ, Ti, Tj, Tk, vR, Tl, Tm, Tn, vS int32
	var To, Tp, Tq, fD, vT, Tr, Ts, Tt, Tu, ca, Tv, fE, Tw, Tx, Ty, vU int32
	var Tz, TA, vV, vW, vX, vY, at, vZ, er, v0, TB, TC, TD, v1, v2, TE int32
	var TF, TG, v3, v4, TH, TI, TJ, v5, v6, TK, TL, TM, v7, v8, TN, TO int32
	var TP, fF, v9, TQ, TR, TS, TT, cb, TU, fG, TV, TW, TX, wa, TY, TZ int32
	var wb, wc, wd, we, wf, ba, wg, T0, T1, T2, wh, T3, T4, T5, wi, T6 int32
	var T7, T8, wj, T9, Ua, Ub, wk, Uc, Ud, Ue, fH, wl, Uf, Ug, Uh, Ui int32
	var cc, Uj, fI, Uk, Ul, Um, wm, Un, Uo, wn, wo, wp, wq, ab, wr, cV int32
	var ws, Up, Uq, Ur, wt, wu, Us, Ut, Uu, wv, ww, Uv, Uw, Ux, wx, wy int32
	var Uy, Uz, UA, wz, wA, UB, UC, UD, wB, wC, UE, UF, UG, fJ, wD, UH int32
	var UI, UJ, UK, cd, UL, fK, UM, UN, UO, wE, UP, UQ, wF, wG, wH, wI int32
	var wJ, cz, wK, UR, US, UT, fL, wL, UU, UV, UW, UX, ce, UY, fM, UZ int32
	var U0, U1, wM, U2, U3, wN, wO, wP, wQ, cf, wR, wS, wT, U4, U5, U6 int32
	var fN, wU, U7, U8, U9, Va, cg, Vb, fO, Vc, Vd, Ve, wV, Vf, Vg, wW int32
	var wX, wY, wZ, w0, cA, w1, Vh, Vi, Vj, fP, w2, Vk, Vl, Vm, Vn, ch int32
	var Vo, fQ, Vp, Vq, Vr, w3, Vs, Vt, w4, w5, w6, w7, Vu, Vv, cW, Vw int32
	var w8, w9, Vx, Vy, Vz, xa, xb, xc, xd, xe, xf, xg, xh, VA, VB, es int32
	var xi, au, xj, xk, xl, X, xm, xn, xo, Z, ix, xp, xq, xr, VC, F int32
	var xs, VD, VE, xt, xu, VF, VG, xv, xw, xx, VH, VI, xy, iy, cX, aR int32
	var xz, xA, VJ, VK, VL, xB, xC, VM, VN, VO, xD, xE, VP, VQ, VR, iz int32
	var fR, VS, VT, VU, VV, a2, VW, iA, VX, VY, xF, VZ, V0, xG, V1, V2 int32
	var fS, V3, V4, V5, xH, V6, V7, xI, xJ, xK, xL, iB, cB, xM, xN, V8 int32
	var V9, Wa, iC, fT, Wb, Wc, Wd, We, ci, Wf, fU, Wg, Wh, Wi, xO, Wj int32
	var Wk, xP, iD, xQ, xR, fV, bm, xS, xT, Wl, Wm, Wn, xU, xV, Wo, Wp int32
	var Wq, iE, fW, Wr, Ws, Wt, Wu, cj, Wv, fX, Ww, Wx, Wy, xW, Wz, WA int32
	var xX, xY, xZ, x0, x1, WB, WC, cY, WD, x2, x3, WE, WF, WG, x4, x5 int32
	var x6, x7, x8, x9, ya, yb, iF, aI, gV, yc, WH, WI, WJ, yd, WK, WL int32
	var WM, ye, WN, WO, WP, fY, yf, WQ, WR, WS, WT, a3, WU, gW, WV, WW int32
	var yg, yh, WX, WY, yi, WZ, W0, fZ, yj, yk, W1, W2, W3, yl, ym, yn int32
	var gX, W4, yo, W5, W6, cZ, yp, W7, W8, yq, W9, c0, Xa, yr, ys, Xb int32
	var Xc, Xd, yt, yu, yv, yw, a4, yx, gY, yy, Xe, Xf, Xg, yz, yA, Xh int32
	var Xi, Xj, yB, yC, Xk, Xl, Xm, f0, yD, Xn, Xo, Xp, Xq, cC, Xr, f1 int32
	var yE, yF, Xs, Xt, Xu, yG, yH, et, yI, yJ, Xv, Xw, Xx, yK, yL, yM int32
	var yN, yO, yP, iG, iH, iI, iJ, yQ, yR, eu, ev, ew, yS, yT, yU, yV int32
	var yW, yX, yY, f2, yZ, y0, y1, y2, y3, y4, c1, c2, f3, f4, f5, f6 int32
	var f7, f8, y5, y6, bb, bc, bd, be, bf, bg, y7, bG, iK, iL, iM, iN int32
	var iO, y8, H, I, y9, gZ, g0, g1, g2, za, iP, iQ, iR, zb, zc, zd int32
	var iS, ad, ae, af, ag, ah, ai, ze, k, l, n, o, p, q, zf, g3 int32
	var g4, g5, g6, av, aw, ax, zg, aj, ak, al, am, s, t, u, v, w int32
	var zh, iT, iU, iV, iW, iX, iY, zi, zj, zk, zl, zm, iZ, zn, zo, i0 int32
	var i1, i2, zp, bH, bI, bJ, bK, zq, zr, zs, i3, i4, i5, i6, i7, zt int32
	var aB, aC, aD, aE, zu, J, K, aJ, aK, aL, aM, f9, ga, gb, gc, gd int32
	var i8, i9, ja, jb, jc, jd, zv, c3, c4, c5, je, jf, jg, jh, zw, zx int32
	var zy, zz, zA, zB, zC, zD, zE, zF, zG, zH, Q, P, R, S, T, U int32
	var V, W, zI, zJ, x, y, z, A, B, C, D, zK, zL, ge, gf, gg int32
	var gh, gi, gj, gk, bn, bo, bp, bq, br, bs, bt, zM, zN, gl, gm, gn int32
	var gp, gq, gr, g7, g8, g9, ha, hb, hc, zO, zP, gs, gt, gu, gv, gw int32
	var c6, c7, c8, c9, da, zQ, zR, db, dc, dd, de, zS, zT, hd, zU, zV int32
	var zW, Xy, Xz, XA, ji, jj, zX, zY, zZ, z0, z1, g, f, h, XB, z2 int32
	var XC, XD, jk, z3, he, XE, z4, z5, XF, XG, XH, XI, ck, XJ, XK, z6 int32
	var jl, jm int32
	var XL, XM, XN, XO, XP, XQ, XR, XS, XT, XU, XV, XW, XX, XY, XZ, X0 int64
	var X1, X2, X3 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ag, Ey, EO, E1, Fk, Ft, Ip, II, IV, Jb, Jo, Jw, KX, NX, Og, OF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = O9, Pp, PC, PR, P4, Qh, Qu, QU, Q7, RA, RZ, So, SN, Tc, Tv, TU
	_, _, _, _, _, _, _, _, _, _, _, _, _ = Uj, UL, UY, Vb, Vo, Vw, VW, Wf, Wv, WD, WU, Xa, Xr
	z7 = m.G0
	b = z7 - 256
	m.G0 = b
	z8 = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[207])))
	if jn == 0 {
		goto dW
	}
	if jn != l0 {
		goto dX
	}
	jl = 0
	jm = b
aG:
	m.G0 = jm + 256
	return jl
dW:
	jo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jo {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jo + 1
dY:
	jp = m.G1
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[207]))) = l0
	gx = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[208]))) = gx
	hf = 0
	if gx != 0 {
		goto dZ
	}
	g = hf
	f = b
	h = 1
a:
	XB = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(XB)+uint32(_consts[207])))
	if z2 == 0 {
		goto d0
	}
	XC = m.G1
	XD = *(*int32)(unsafe.Add(a, uint32(XC)+uint32(_consts[208])))
	if g^1|base.B2i32(XD == 0) != 0 {
		he = z2
		goto d1
	}
	jk = m.G1
	Fn10771(m, jk+26539, h, jk+2309)
	a = m.M
	z3 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[207])))
	if z3 == 0 {
		ck = f
		goto r
	}
	he = z3
d1:
	XE = m.G1
	*(*int32)(unsafe.Add(a, uint32(XE)+uint32(_consts[207]))) = 0
	z4 = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < z4 {
		ck = f
		goto r
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = z5
	if z5 != 0 {
		ck = f
		goto r
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
	ck = f
r:
	XJ = m.G1
	XK = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[207])))
	if XK != 0 {
		goto d2
	}
	z6 = -1
d3:
	jl = z6
	jm = ck
	goto aG
dX:
	z9 = m.G1
	Aa = m.G6
	Ab = *(*int32)(unsafe.Add(a, uint32(Aa)))
	m.Env.PyErr_SetString(m, Ab, z9+118706)
	a = m.M
	jl = -1
	jm = b
	goto aG
dZ:
	jq = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < jq {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = jq + 1
d4:
	jr = m.G1
	js = m.Env.PyImport_AddModuleRef(m, jr+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[209]))) = js
	if js == 0 {
		g = hf
		f = b
		h = 1
		goto a
	}
	jt = m.G1
	ju = m.Env.PyImport_AddModuleRef(m, jt+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[210]))) = ju
	if ju == 0 {
		g = hf
		f = b
		h = 1
		goto a
	}
	jv = 0
	hg = m.G1
	Ac = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[207])))
	Ad = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[209])))
	Ae = m.Env.PyObject_SetAttrString(m, Ac, hg+93996, Ad)
	a = m.M
	if !(jv <= Ae) {
		g = jv
		f = b
		h = 1
		goto a
	}
	Af = m.G7
	hh = *(*int32)(unsafe.Add(a, uint32(Af)))
	if hh&-65536 == 51314688 {
		goto d5
	}
	jw = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(hh) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(hh)>>(uint(jw)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	hi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hi + 26544
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hi + 53884
	jx = b + 48
	Ag = m.Env.PyOS_snprintf(m, jx, int32(200), hi+71310, b+jw)
	a = m.M
	jy = 1
	hj = 0
	Ah = m.Env.PyErr_WarnEx(m, hj, jx, jy)
	a = m.M
	if Ah < hj {
		g = hj
		f = b
		h = jy
		goto a
	}
d5:
	jz = 0
	Ai = m.G1
	jA = m.Env.PyTuple_New(m, jz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[211]))) = jA
	if jA == 0 {
		g = jz
		f = b
		h = 1
		goto a
	}
	jB = 0
	jC = m.G1
	jD = m.Env.PyBytes_FromStringAndSize(m, jC+122704, jB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[212]))) = jD
	if jD == 0 {
		g = jB
		f = b
		h = 1
		goto a
	}
	jE = 0
	jF = m.G1
	jG = m.Env.PyUnicode_FromStringAndSize(m, jF+122704, jE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[213]))) = jG
	if jG == 0 {
		g = jE
		f = b
		h = 1
		goto a
	}
	hk = 0
	aS = m.Env.PyBytes_FromStringAndSize(m, hk, int32(13581))
	a = m.M
	if aS == hk {
		g = hk
		f = b
		h = 1
		goto a
	}
	ex = aS + 16
	jH = 0
	jI = jH
	hl = jH
d6:
	Aj = m.G1
	Ak = int32(*(*uint8)(unsafe.Add(a, uint32(Aj+699440+hl))))
	df = jI
	gy = Ak | 65280
	cD = hl + 1
d7:
	if gy&1 == 0 {
		goto d8
	}
	Al = m.G1
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(Al+699440+cD))))
	*(*uint8)(unsafe.Add(a, uint32(ex+df))) = uint8(Am)
	jJ = 1
	gA = df + jJ
	gB = cD + jJ
d9:
	if 13581 <= uint32(gA) {
		goto ea
	}
	if gy&512 == 0 {
		jI = gA
		hl = gB
		goto d6
	}
	df = gA
	gy = int32(uint32(gy) >> 1)
	cD = gB
	goto d7
ea:
	if gB != 8638 {
		goto eb
	}
	hq = 0
	hr = hq
	gC = hq
	hs = hq
ec:
	Aq = m.G1
	Ar = int32(*(*uint8)(unsafe.Add(a, uint32(Aq+697456+gC))))
	jN = Ar & 127
	jO = 0
	gD = m.Env.PyUnicode_DecodeUTF8(m, ex+hr, jN, jO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gD
	if gD == jO {
		gE = gD
		goto aH
	}
	if uint32(hs) < 64 {
		gE = gD
		goto aH
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	As = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gE = As
aH:
	if gE != 0 {
		goto ed
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jP {
		goto aI
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jQ
	if jQ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aI:
	z1 = 1
ee:
	g = 0
	f = b
	h = z1
	goto a
d8:
	jK = cD + 2
	An = m.G1
	jL = An + 699440 + cD
	jM = int32(*(*int8)(unsafe.Add(a, uint32(jL))))
	hm = jM & 255
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(jL+1))))
	if jM <= -1 {
		goto ef
	}
	hn = jK
	gz = ey
	ho = hm
aJ:
	hp = gz + 3
	if hp == 0 {
		goto eg
	}
	base.MemoryCopy(m, ex+df, ex+(df-(ho+gz))+-3, hp)
eg:
	gA = hp + df
	gB = hn
	goto d9
ef:
	if !(base.I32_extend8_s(ey) < 0) {
		hn = jK
		gz = ey & 31
		ho = ey<<2&384 + hm
		goto aJ
	}
	Ao = m.G1
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(Ao+699440+cD+2))))
	hn = cD + 3
	gz = Ap
	ho = ey<<7&16256 + hm
	goto aJ
aK:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	g = zZ
	f = b
	h = z0
	goto a
eb:
	Xy = m.G1
	Xz = m.G6
	XA = *(*int32)(unsafe.Add(a, uint32(Xz)))
	m.Env.PyErr_SetString(m, XA, Xy+70322)
	a = m.M
	ji = 1
	jj = 0
	zX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < zX {
		g = jj
		f = b
		h = ji
		goto a
	}
	zY = zX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = zY
	if zY != 0 {
		g = jj
		f = b
		h = ji
		goto a
	}
	zZ = jj
	z0 = ji
	goto aK
eh:
	ht = jR
	gF = -176
ei:
	jT = m.G1
	Au = int32(*(*uint16)(unsafe.Add(a, uint32(jT+699264+gF+176))))
	jU = Au & 2047
	jV = m.Env.PyBytes_FromStringAndSize(m, ex+ht, jU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jT+1003972+gF+2404))) = jV
	if jV != 0 {
		goto ej
	}
	hu = 1
	hv = 0
	jW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jW {
		g = hv
		f = b
		h = hu
		goto a
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jX
	if jX == 0 {
		zZ = hv
		z0 = hu
		goto aK
	}
	g = hv
	f = b
	h = hu
	goto a
ed:
	At = m.G1
	*(*int32)(unsafe.Add(a, uint32(At+1003972+gC+420))) = gE
	jR = hr + jN
	jS = hs + 1
	if jS != 452 {
		hr = jR
		gC = gC + 4
		hs = jS
		goto ec
	}
	goto eh
ek:
	jZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jZ {
		goto aL
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = j0
	if j0 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aL:
	hw = 420
el:
	j1 = 1
	Av = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(Av+1003972+hw)))
	Ax = m.Env.PyObject_Hash(m, Aw)
	a = m.M
	if Ax == -1 {
		z1 = j1
		goto ee
	}
	j2 = hw + 4
	if j2 != 2404 {
		hw = j2
		goto el
	}
	an = 0
	Ay = m.G1
	j3 = m.Env.PyLong_FromLong(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[214]))) = j3
	if j3 == an {
		g = an
		f = b
		h = j1
		goto a
	}
	aF = 1
	Az = m.G1
	j4 = m.Env.PyLong_FromLong(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[215]))) = j4
	if j4 == 0 {
		g = an
		f = b
		h = aF
		goto a
	}
	AA = m.G1
	j5 = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[216]))) = j5
	if j5 == 0 {
		g = an
		f = b
		h = aF
		goto a
	}
	AB = m.G1
	j6 = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[217]))) = j6
	if j6 == 0 {
		g = an
		f = b
		h = aF
		goto a
	}
	AC = m.G1
	j7 = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[218]))) = j7
	if j7 == 0 {
		g = an
		f = b
		h = aF
		goto a
	}
	AD = m.G1
	j8 = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[219]))) = j8
	if j8 == 0 {
		g = an
		f = b
		h = aF
		goto a
	}
	AE = m.G1
	j9 = m.Env.PyLong_FromLong(m, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[220]))) = j9
	if j9 == 0 {
		g = an
		f = b
		h = aF
		goto a
	}
	AF = m.G1
	ka = m.Env.PyLong_FromLong(m, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[221]))) = ka
	if ka == 0 {
		g = an
		f = b
		h = aF
		goto a
	}
	AG = m.G1
	kb = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[222]))) = kb
	if kb == 0 {
		g = an
		f = b
		h = aF
		goto a
	}
	AH = m.G1
	kc = m.Env.PyLong_FromLong(m, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[223]))) = kc
	if kc == 0 {
		g = an
		f = b
		h = aF
		goto a
	}
	AI = m.G1
	kd = m.Env.PyLong_FromLong(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[224]))) = kd
	if kd == 0 {
		g = an
		f = b
		h = aF
		goto a
	}
	AJ = m.G1
	ke = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[225]))) = ke
	if ke == 0 {
		g = an
		f = b
		h = aF
		goto a
	}
	AK = m.G1
	kf = m.Env.PyLong_FromLong(m, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[226]))) = kf
	if kf == 0 {
		g = an
		f = b
		h = aF
		goto a
	}
	AL = m.G1
	kg = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[227]))) = kg
	if kg == 0 {
		g = an
		f = b
		h = aF
		goto a
	}
	AM = m.G1
	kh = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[228]))) = kh
	if kh == 0 {
		g = an
		f = b
		h = aF
		goto a
	}
	AN = m.Env.PyErr_Occurred(m)
	a = m.M
	if AN != 0 {
		goto h
	}
	ki = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ki == 0 {
		goto E
	}
	AO = m.G1
	ez = m.Env.PyUnicode_FromStringAndSize(m, AO+102922, int32(9))
	a = m.M
	if ez == 0 {
		goto E
	}
	eA = m.Env.PyObject_GetItem(m, ki, ez)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < kj {
		goto aM
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = kk
	if kk != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
aM:
	if eA == 0 {
		goto E
	}
	kl = m.Env.PyObject_IsTrue(m, eA)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < km {
		goto aN
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = kn
	if kn != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
aN:
	if kl == -1 {
		goto E
	}
	AP = m.G1
	*(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[229]))) = kl
em:
	AS = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = AS
	kp = 1
	eB = m.Env.PyTuple_Pack(m, kp, b)
	a = m.M
	if eB == 0 {
		goto en
	}
	kq = m.G1
	kr = Fn10742(m, 0, kq+890584, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[230]))) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < ks {
		ku = kr
		goto eo
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = kt
	if kt != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
ep:
	AT = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[230])))
	ku = AU
eo:
	if ku != 0 {
		goto aO
	}
en:
	AV = m.Env.PyErr_Occurred(m)
	a = m.M
	if AV == 0 {
		goto aO
	}
	g = kp
	f = b
	h = 1
	goto a
ej:
	jY = gF + 4
	if jY != 0 {
		ht = ht + jU
		gF = jY
		goto ei
	}
	goto ek
h:
	zW = 1
	g = zW
	f = b
	h = zW
	goto a
E:
	ko = 1
	AQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[229]))) = ko
	AR = m.Env.PyErr_Occurred(m)
	a = m.M
	if AR == 0 {
		goto em
	}
	g = ko
	f = b
	h = 1
	goto a
aO:
	AW = m.Env.PyErr_Occurred(m)
	a = m.M
	if AW != 0 {
		goto h
	}
	hx = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[230])))
	kv = Fn10742(m, AX, hx+890664, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[231]))) = kv
	if kv != 0 {
		goto eq
	}
	AY = m.Env.PyErr_Occurred(m)
	a = m.M
	if AY != 0 {
		goto h
	}
eq:
	AZ = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[232])))
	if A0 == 0 {
		goto er
	}
	hy = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[207])))
	A2 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[233])))
	A3 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[234])))
	A4 = m.Env.PyObject_SetAttr(m, A1, A2, A3)
	a = m.M
	if A4 < 0 {
		goto h
	}
er:
	hz = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if hz == 0 {
		goto h
	}
	A5 = m.G1
	A6 = m.Env.PyDict_GetItemString(m, hz, A5+26544)
	a = m.M
	if A6 != 0 {
		goto es
	}
	kw = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[207])))
	A8 = m.Env.PyDict_SetItemString(m, hz, kw+26544, A7)
	a = m.M
	if A8 < 0 {
		goto h
	}
es:
	A9 = Fn10743(m)
	a = m.M
	if A9 < 0 {
		goto h
	}
	Ba = Fn10744(m)
	a = m.M
	if Ba < 0 {
		goto h
	}
	Bb = Fn10745(m)
	a = m.M
	if Bb < 0 {
		goto h
	}
	Bc = Fn10746(m)
	a = m.M
	if Bc < 0 {
		goto h
	}
	Bd = Fn10747(m)
	a = m.M
	if Bd < 0 {
		goto h
	}
	Be = Fn10748(m)
	a = m.M
	if Be < 0 {
		goto h
	}
	Bf = Fn10749(m)
	a = m.M
	if Bf < 0 {
		goto h
	}
	Bg = Fn10750(m)
	a = m.M
	if Bg < 0 {
		goto h
	}
	Bh = Fn10751(m)
	a = m.M
	if Bh < 0 {
		goto h
	}
	Bi = Fn10752(m)
	a = m.M
	if Bi < 0 {
		goto h
	}
	Bj = Fn10753(m)
	a = m.M
	if Bj < 0 {
		goto h
	}
	Bk = Fn10754(m)
	a = m.M
	if Bk < 0 {
		goto h
	}
	gG = 0
	Bl = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[235])))
	dg = Fn10755(m, Bm, gG, gG)
	a = m.M
	if dg == gG {
		goto h
	}
	kx = m.G1
	Bn = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[208])))
	Bo = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[235])))
	Bp = m.Env.PyDict_SetItem(m, Bn, Bo, dg)
	a = m.M
	if 0 <= Bp {
		goto et
	}
	c3 = 1
	c4 = dg
	c5 = gG
u:
	je = c3
	jf = c4
	jg = c5
	jh = 0
aP:
	zw = je
	zx = jf
	zy = jg
	zz = jh
	zA = 0
eu:
	zB = zw
	zC = zx
	zD = 0
	zE = zy
	zF = zz
	zG = zA
ev:
	zH = 0
	Q = zB
	P = zC
	R = zH
	S = zH
	T = zD
	U = zE
	V = zF
	W = zG
g:
	zI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < zI {
		goto aQ
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = zJ
	if zJ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aQ:
	if S == 0 {
		ge = b
		gf = Q
		gg = R
		gh = T
		gi = U
		gj = V
		gk = W
		goto K
	}
	x = Q
	y = R
	z = S
	A = T
	B = U
	C = V
	D = W
d:
	zK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < zK {
		ge = b
		gf = x
		gg = y
		gh = A
		gi = B
		gj = C
		gk = D
		goto K
	}
	zL = zK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = zL
	if zL != 0 {
		ge = b
		gf = x
		gg = y
		gh = A
		gi = B
		gj = C
		gk = D
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	ge = b
	gf = x
	gg = y
	gh = A
	gi = B
	gj = C
	gk = D
K:
	if gg == 0 {
		gl = ge
		gm = gf
		gn = gh
		gp = gi
		gq = gj
		gr = gk
		goto L
	}
	bn = ge
	bo = gf
	bp = gg
	bq = gh
	br = gi
	bs = gj
	bt = gk
s:
	zM = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < zM {
		gl = bn
		gm = bo
		gn = bq
		gp = br
		gq = bs
		gr = bt
		goto L
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = zN
	if zN != 0 {
		gl = bn
		gm = bo
		gn = bq
		gp = br
		gq = bs
		gr = bt
		goto L
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	gl = bn
	gm = bo
	gn = bq
	gp = br
	gq = bs
	gr = bt
L:
	if gn == 0 {
		gs = gl
		gt = gm
		gu = gp
		gv = gq
		gw = gr
		goto M
	}
	g7 = gl
	g8 = gm
	g9 = gn
	ha = gp
	hb = gq
	hc = gr
ew:
	zO = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < zO {
		gs = g7
		gt = g8
		gu = ha
		gv = hb
		gw = hc
		goto M
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = zP
	if zP != 0 {
		gs = g7
		gt = g8
		gu = ha
		gv = hb
		gw = hc
		goto M
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
	gs = g7
	gt = g8
	gu = ha
	gv = hb
	gw = hc
M:
	if gw == 0 {
		db = gs
		dc = gt
		dd = gu
		de = gv
		goto N
	}
	c6 = gs
	c7 = gt
	c8 = gu
	c9 = gv
	da = gw
F:
	zQ = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < zQ {
		db = c6
		dc = c7
		dd = c8
		de = c9
		goto N
	}
	zR = zQ + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = zR
	if zR != 0 {
		db = c6
		dc = c7
		dd = c8
		de = c9
		goto N
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	db = c6
	dc = c7
	dd = c8
	de = c9
N:
	if de == 0 {
		goto O
	}
	zS = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < zS {
		goto O
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = zT
	if zT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
O:
	hd = 1
	if dd == 0 {
		g = hd
		f = db
		h = dc
		goto a
	}
	zU = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < zU {
		g = hd
		f = db
		h = dc
		goto a
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = zV
	if zV != 0 {
		g = hd
		f = db
		h = dc
		goto a
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	g = hd
	f = db
	h = dc
	goto a
et:
	ky = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < ky {
		goto aR
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = kz
	if kz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aR:
	eC = 1
	gH = 0
	Bq = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[236])))
	dh = Fn10755(m, Br, gH, gH)
	a = m.M
	if dh == 0 {
		g = eC
		f = b
		h = 2
		goto a
	}
	kA = m.G1
	Bs = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[208])))
	Bt = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[236])))
	Bu = m.Env.PyDict_SetItem(m, Bs, Bt, dh)
	a = m.M
	if !(0 <= Bu) {
		c3 = 2
		c4 = dh
		c5 = gH
		goto u
	}
	kB = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < kB {
		goto aS
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = kC
	if kC != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
aS:
	hA = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bv
	XL = *(*int64)(unsafe.Add(a, uint32(hA)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = XL
	kD = 3
	Bw = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[239])))
	aT = Fn10755(m, Bw, b+48, kD)
	a = m.M
	if aT == 0 {
		g = eC
		f = b
		h = kD
		goto a
	}
	hB = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[240])))
	kF = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[238])))
	di = 3
	Bx = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[237])))
	dj = Fn10756(m, aT, Bx)
	a = m.M
	if dj == 0 {
		c3 = di
		c4 = aT
		c5 = gH
		goto u
	}
	kG = 0
	kH = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[208])))
	Bz = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[241])))
	BA = m.Env.PyDict_SetItem(m, By, Bz, dj)
	a = m.M
	if BA < kG {
		aJ = di
		aK = aT
		aL = dj
		aM = kG
		goto m
	}
	kI = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kI {
		goto aT
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = kJ
	if kJ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
aT:
	dk = Fn10756(m, aT, kF)
	a = m.M
	if dk == 0 {
		J = di
		K = aT
		goto e
	}
	kK = 0
	BB = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[208])))
	BD = m.Env.PyDict_SetItem(m, BC, kF, dk)
	a = m.M
	if BD < kK {
		aJ = di
		aK = aT
		aL = dk
		aM = kK
		goto m
	}
	kL = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < kL {
		goto aU
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = kM
	if kM != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
aU:
	dl = Fn10756(m, aT, kE)
	a = m.M
	if dl == 0 {
		J = di
		K = aT
		goto e
	}
	kN = 0
	BE = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[208])))
	BG = m.Env.PyDict_SetItem(m, BF, kE, dl)
	a = m.M
	if BG < kN {
		aB = di
		aC = aT
		aD = dl
		aE = kN
		goto l
	}
	kO = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < kO {
		goto aV
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = kP
	if kP != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
aV:
	kQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kQ {
		goto aW
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kR
	if kR != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aW:
	gI = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = BH
	BI = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = BI
	BJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = BJ
	BK = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[245])))
	aU = Fn10755(m, BK, b+48, 3)
	a = m.M
	if aU != 0 {
		goto ex
	}
	g = eC
	f = b
	h = 4
	goto a
P:
	zv = 0
	Q = i8
	P = i9
	R = zv
	S = ja
	T = zv
	U = jb
	V = jc
	W = jd
	goto g
A:
	i8 = f9
	i9 = ga
	ja = gb
	jb = gc
	jc = gd
	jd = 0
	goto P
m:
	f9 = aJ
	ga = aK
	gb = aL
	gc = 0
	gd = aM
	goto A
e:
	c3 = J
	c4 = K
	c5 = 0
	goto u
l:
	zu = 0
	i8 = aB
	i9 = aC
	ja = aD
	jb = zu
	jc = zu
	jd = aE
	goto P
ex:
	hC = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[244])))
	BM = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[243])))
	dm = 4
	kS = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[242])))
	dn = Fn10756(m, aU, kS)
	a = m.M
	if dn == 0 {
		J = dm
		K = aU
		goto e
	}
	kT = 0
	BN = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[208])))
	BP = m.Env.PyDict_SetItem(m, BO, kS, dn)
	a = m.M
	if BP < kT {
		aJ = dm
		aK = aU
		aL = dn
		aM = kT
		goto m
	}
	kU = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < kU {
		goto aX
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = kV
	if kV != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
aX:
	do = Fn10756(m, aU, BM)
	a = m.M
	if do == 0 {
		J = dm
		K = aU
		goto e
	}
	kW = 0
	kX = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[208])))
	BR = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[246])))
	BS = m.Env.PyDict_SetItem(m, BQ, BR, do)
	a = m.M
	if BS < kW {
		aJ = dm
		aK = aU
		aL = do
		aM = kW
		goto m
	}
	kY = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < kY {
		goto aY
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = kZ
	if kZ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
aY:
	dp = Fn10756(m, aU, BL)
	a = m.M
	if dp == 0 {
		J = dm
		K = aU
		goto e
	}
	k0 = 0
	k1 = m.G1
	BT = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[208])))
	BU = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[247])))
	BV = m.Env.PyDict_SetItem(m, BT, BU, dp)
	a = m.M
	if BV < k0 {
		aB = dm
		aC = aU
		aD = dp
		aE = k0
		goto l
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < k2 {
		goto aZ
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = k3
	if k3 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
aZ:
	k4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < k4 {
		goto a0
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = k5
	if k5 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a0:
	ao = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = BW
	BX = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = BX
	XM = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = XM
	XN = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = XN
	XO = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = XO
	BY = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = BY
	BZ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = BZ
	B0 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B0
	B1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B1
	B2 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B2
	XP = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = XP
	B3 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B3
	B4 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B4
	B5 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B5
	XQ = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = XQ
	B6 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B6
	B7 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[262])))
	dq = Fn10755(m, B7, b+48, 21)
	a = m.M
	if dq == 0 {
		g = eC
		f = b
		h = 5
		goto a
	}
	ay = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B8
	B9 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B9
	XR = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = XR
	XS = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = XS
	XT = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = XT
	Ca = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ca
	Cb = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Cb
	Cc = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Cc
	Cd = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Cd
	Ce = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Ce
	XU = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = XU
	Cf = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Cf
	Cg = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Cg
	Ch = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Ch
	XV = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = XV
	Ci = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Ci
	hD = 0
ey:
	k6 = *(*int32)(unsafe.Add(a, uint32(b+48+hD)))
	dr = Fn10756(m, dq, k6)
	a = m.M
	if dr == 0 {
		goto a1
	}
	Cj = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[208])))
	Cl = m.Env.PyDict_SetItem(m, Ck, k6, dr)
	a = m.M
	if Cl < 0 {
		goto a1
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < k7 {
		goto a2
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = k8
	if k8 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
a2:
	k9 = hD + 4
	if k9 != 84 {
		hD = k9
		goto ey
	}
	la = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < la {
		goto a3
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = lb
	if lb != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
a3:
	hE = m.G1
	Cm = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Cm
	Cn = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Cn
	Co = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[265])))
	bu = Fn10755(m, Co, b+48, 2)
	a = m.M
	if bu != 0 {
		goto ez
	}
	g = eC
	f = b
	h = 29
	goto a
Q:
	zt = 0
	Q = i3
	P = G
	R = i4
	S = zt
	T = zt
	U = i5
	V = i6
	W = i7
	goto g
a4:
	zs = 0
	i3 = hM
	i4 = co
	i5 = zs
	i6 = zr
	i7 = zs
	goto Q
p:
	zq = 0
	i8 = bH
	i9 = bI
	ja = bJ
	jb = zq
	jc = zq
	jd = bK
	goto P
R:
	zp = 0
	i3 = i0
	i4 = i1
	i5 = zp
	i6 = zp
	i7 = i2
	goto Q
a5:
	zo = 0
	i3 = hP
	i4 = cp
	i5 = zo
	i6 = zo
	i7 = zn
	goto Q
a6:
	nR = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < nR {
		goto a7
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = nS
	if nS != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a7:
	if nQ == 0 {
		goto G
	}
	nT = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FI
	FJ = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[267])))
	cH = Fn10755(m, FJ, b+48, 1)
	a = m.M
	if cH != 0 {
		goto eA
	}
	g = 1
	f = b
	h = 86
	goto a
a8:
	nP = 0
	f9 = 51
	ga = dI
	gb = dJ
	gc = nP
	gd = nP
	goto A
a9:
	nO = 0
	f9 = 36
	ga = dG
	gb = dH
	gc = nO
	gd = nO
	goto A
a1:
	nN = 0
	f9 = 5
	ga = dq
	gb = dr
	gc = nN
	gd = nN
	goto A
ez:
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[264])))
	gJ = 29
	le = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[263])))
	ds = Fn10756(m, bu, le)
	a = m.M
	if ds == 0 {
		J = gJ
		K = bu
		goto e
	}
	lf = 0
	Cp = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[208])))
	Cr = m.Env.PyDict_SetItem(m, Cq, le, ds)
	a = m.M
	if Cr < lf {
		aJ = gJ
		aK = bu
		aL = ds
		aM = lf
		goto m
	}
	lg = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < lg {
		goto ba
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = lh
	if lh != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
ba:
	dt = Fn10756(m, bu, ld)
	a = m.M
	if dt == 0 {
		J = gJ
		K = bu
		goto e
	}
	li = 0
	Cs = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[208])))
	Cu = m.Env.PyDict_SetItem(m, Ct, ld, dt)
	a = m.M
	if Cu < li {
		aB = gJ
		aC = bu
		aD = dt
		aE = li
		goto l
	}
	lj = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < lj {
		goto bb
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = lk
	if lk != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bb:
	ll = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ll {
		goto bc
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = lm
	if lm != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bc:
	ln = m.G1
	Cv = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Cv
	hF = 1
	Cw = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[269])))
	cE = Fn10755(m, Cw, b+48, hF)
	a = m.M
	if cE == 0 {
		g = hF
		f = b
		h = 31
		goto a
	}
	lo = 31
	Cx = m.G1
	Cy = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[268])))
	du = Fn10756(m, cE, Cy)
	a = m.M
	if du == 0 {
		J = lo
		K = cE
		goto e
	}
	lp = 0
	lq = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[208])))
	CA = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[270])))
	CB = m.Env.PyDict_SetItem(m, Cz, CA, du)
	a = m.M
	if CB < lp {
		aB = lo
		aC = cE
		aD = du
		aE = lp
		goto l
	}
	lr = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < lr {
		goto bd
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = ls
	if ls != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
bd:
	lt = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < lt {
		goto be
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = lu
	if lu != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
be:
	gK = m.G1
	CC = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CC
	CD = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = CD
	CE = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = CE
	CF = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[267])))
	aV = Fn10755(m, CF, b+48, 3)
	a = m.M
	if aV == 0 {
		g = hF
		f = b
		h = 32
		goto a
	}
	hG = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[273])))
	lw = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[272])))
	dv = 32
	lx = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[271])))
	dw = Fn10756(m, aV, lx)
	a = m.M
	if dw == 0 {
		J = dv
		K = aV
		goto e
	}
	ly = 0
	CG = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[208])))
	CI = m.Env.PyDict_SetItem(m, CH, lx, dw)
	a = m.M
	if CI < ly {
		aJ = dv
		aK = aV
		aL = dw
		aM = ly
		goto m
	}
	lz = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lz {
		goto bf
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = lA
	if lA != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bf:
	dx = Fn10756(m, aV, lw)
	a = m.M
	if dx == 0 {
		J = dv
		K = aV
		goto e
	}
	lB = 0
	CJ = m.G1
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[208])))
	CL = m.Env.PyDict_SetItem(m, CK, lw, dx)
	a = m.M
	if CL < lB {
		aJ = dv
		aK = aV
		aL = dx
		aM = lB
		goto m
	}
	lC = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lC {
		goto bg
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lD
	if lD != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bg:
	dy = Fn10756(m, aV, lv)
	a = m.M
	if dy == 0 {
		J = dv
		K = aV
		goto e
	}
	lE = 0
	CM = m.G1
	CN = *(*int32)(unsafe.Add(a, uint32(CM)+uint32(_consts[208])))
	CO = m.Env.PyDict_SetItem(m, CN, lv, dy)
	a = m.M
	if CO < lE {
		aB = dv
		aC = aV
		aD = dy
		aE = lE
		goto l
	}
	lF = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < lF {
		goto bh
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = lG
	if lG != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bh:
	lH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < lH {
		goto bi
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = lI
	if lI != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bi:
	lJ = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CP
	aG = 1
	CQ = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[275])))
	cF = Fn10755(m, CQ, b+48, aG)
	a = m.M
	if cF == 0 {
		g = aG
		f = b
		h = 33
		goto a
	}
	lK = 33
	CR = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[274])))
	dz = Fn10756(m, cF, lL)
	a = m.M
	if dz == 0 {
		J = lK
		K = cF
		goto e
	}
	lM = 0
	CS = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[208])))
	CU = m.Env.PyDict_SetItem(m, CT, lL, dz)
	a = m.M
	if CU < lM {
		aB = lK
		aC = cF
		aD = dz
		aE = lM
		goto l
	}
	lN = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < lN {
		goto bj
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = lO
	if lO != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
bj:
	lP = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < lP {
		goto bk
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = lQ
	if lQ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
bk:
	eD = m.G1
	CV = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CV
	CW = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = CW
	CX = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = CX
	CY = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = CY
	CZ = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[280])))
	az = Fn10755(m, CZ, b+48, 4)
	a = m.M
	if az == 0 {
		g = aG
		f = b
		h = 34
		goto a
	}
	gL = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[279])))
	lS = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[278])))
	lT = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[277])))
	cl = 34
	lU = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[276])))
	dA = Fn10756(m, az, lU)
	a = m.M
	if dA == 0 {
		J = cl
		K = az
		goto e
	}
	lV = 0
	C0 = m.G1
	C1 = *(*int32)(unsafe.Add(a, uint32(C0)+uint32(_consts[208])))
	C2 = m.Env.PyDict_SetItem(m, C1, lU, dA)
	a = m.M
	if C2 < lV {
		aJ = cl
		aK = az
		aL = dA
		aM = lV
		goto m
	}
	lW = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < lW {
		goto bl
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = lX
	if lX != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
bl:
	dB = Fn10756(m, az, lT)
	a = m.M
	if dB == 0 {
		J = cl
		K = az
		goto e
	}
	lY = 0
	C3 = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[208])))
	C5 = m.Env.PyDict_SetItem(m, C4, lT, dB)
	a = m.M
	if C5 < lY {
		aJ = cl
		aK = az
		aL = dB
		aM = lY
		goto m
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < lZ {
		goto bm
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = l1
	if l1 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
bm:
	dC = Fn10756(m, az, lS)
	a = m.M
	if dC == 0 {
		J = cl
		K = az
		goto e
	}
	l2 = 0
	C6 = m.G1
	C7 = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[208])))
	C8 = m.Env.PyDict_SetItem(m, C7, lS, dC)
	a = m.M
	if C8 < l2 {
		aJ = cl
		aK = az
		aL = dC
		aM = l2
		goto m
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < l3 {
		goto bn
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = l4
	if l4 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
bn:
	dD = Fn10756(m, az, lR)
	a = m.M
	if dD == 0 {
		J = cl
		K = az
		goto e
	}
	l5 = 0
	C9 = m.G1
	Da = *(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[208])))
	Db = m.Env.PyDict_SetItem(m, Da, lR, dD)
	a = m.M
	if Db < l5 {
		aB = cl
		aC = az
		aD = dD
		aE = l5
		goto l
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < l6 {
		goto bo
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = l7
	if l7 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
bo:
	l8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < l8 {
		goto bp
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = l9
	if l9 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bp:
	ma = m.G1
	XW = *(*int64)(unsafe.Add(a, uint32(ma)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = XW
	Dc = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[282])))
	bv = Fn10755(m, Dc, b+48, 2)
	a = m.M
	if bv == 0 {
		g = aG
		f = b
		h = 35
		goto a
	}
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[283])))
	gM = 35
	md = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[281])))
	dE = Fn10756(m, bv, md)
	a = m.M
	if dE == 0 {
		J = gM
		K = bv
		goto e
	}
	me = 0
	Dd = m.G1
	De = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[208])))
	Df = m.Env.PyDict_SetItem(m, De, md, dE)
	a = m.M
	if Df < me {
		aJ = gM
		aK = bv
		aL = dE
		aM = me
		goto m
	}
	mf = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < mf {
		goto bq
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = mg
	if mg != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
bq:
	dF = Fn10756(m, bv, mc)
	a = m.M
	if dF == 0 {
		J = gM
		K = bv
		goto e
	}
	mh = 0
	Dg = m.G1
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[208])))
	Di = m.Env.PyDict_SetItem(m, Dh, mc, dF)
	a = m.M
	if Di < mh {
		aB = gM
		aC = bv
		aD = dF
		aE = mh
		goto l
	}
	mi = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < mi {
		goto br
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = mj
	if mj != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
br:
	mk = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mk {
		goto bs
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ml
	if ml != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bs:
	a5 = m.G1
	Dj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Dj
	Dk = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Dk
	Dl = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Dl
	Dm = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Dm
	Dn = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Dn
	Do = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Do
	Dp = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Dp
	XX = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = XX
	Dq = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Dq
	XY = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = XY
	Dr = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Dr
	Ds = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[295])))
	dG = Fn10755(m, Ds, b+48, 13)
	a = m.M
	if dG == 0 {
		g = aG
		f = b
		h = 36
		goto a
	}
	bh = m.G1
	Dt = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Dt
	Du = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Du
	Dv = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Dv
	Dw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Dw
	Dx = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Dx
	Dy = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Dy
	Dz = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Dz
	XZ = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = XZ
	DA = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = DA
	X0 = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X0
	DB = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = DB
	hH = 0
eB:
	mm = *(*int32)(unsafe.Add(a, uint32(b+48+hH)))
	dH = Fn10756(m, dG, mm)
	a = m.M
	if dH == 0 {
		goto a9
	}
	DC = m.G1
	DD = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[208])))
	DE = m.Env.PyDict_SetItem(m, DD, mm, dH)
	a = m.M
	if DE < 0 {
		goto a9
	}
	mn = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < mn {
		goto bt
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = mo
	if mo != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bt:
	mp = hH + 4
	if mp != 52 {
		hH = mp
		goto eB
	}
	mq = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < mq {
		goto bu
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = mr
	if mr != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bu:
	bL = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = DF
	DG = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = DG
	DH = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = DH
	DI = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = DI
	DJ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = DJ
	X1 = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = X1
	DK = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = DK
	DL = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = DL
	DM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[304])))
	dI = Fn10755(m, DM, b+48, 9)
	a = m.M
	if dI == 0 {
		g = aG
		f = b
		h = 51
		goto a
	}
	cm = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = DN
	DO = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = DO
	DP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = DP
	DQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = DQ
	DR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = DR
	X2 = *(*int64)(unsafe.Add(a, uint32(cm)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = X2
	DS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = DS
	DT = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = DT
	hI = 0
eC:
	ms = *(*int32)(unsafe.Add(a, uint32(b+48+hI)))
	dJ = Fn10756(m, dI, ms)
	a = m.M
	if dJ == 0 {
		goto a8
	}
	DU = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[208])))
	DW = m.Env.PyDict_SetItem(m, DV, ms, dJ)
	a = m.M
	if DW < 0 {
		goto a8
	}
	mt = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < mt {
		goto bv
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = mu
	if mu != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
bv:
	mv = hI + 4
	if mv != 36 {
		hI = mv
		goto eC
	}
	mw = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < mw {
		goto bw
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = mx
	if mx != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
bw:
	eE = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = DX
	DY = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = DY
	DZ = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = DZ
	D0 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D0
	D1 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[309])))
	aA = Fn10755(m, D1, b+48, 4)
	a = m.M
	if aA == 0 {
		g = aG
		f = b
		h = 62
		goto a
	}
	gN = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[308])))
	mz = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[307])))
	mA = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[306])))
	cn = 62
	mB = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[305])))
	dK = Fn10756(m, aA, mB)
	a = m.M
	if dK == 0 {
		J = cn
		K = aA
		goto e
	}
	mC = 0
	D2 = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[208])))
	D4 = m.Env.PyDict_SetItem(m, D3, mB, dK)
	a = m.M
	if D4 < mC {
		aJ = cn
		aK = aA
		aL = dK
		aM = mC
		goto m
	}
	mD = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < mD {
		goto bx
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = mE
	if mE != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
bx:
	dL = Fn10756(m, aA, mA)
	a = m.M
	if dL == 0 {
		J = cn
		K = aA
		goto e
	}
	mF = 0
	D5 = m.G1
	D6 = *(*int32)(unsafe.Add(a, uint32(D5)+uint32(_consts[208])))
	D7 = m.Env.PyDict_SetItem(m, D6, mA, dL)
	a = m.M
	if D7 < mF {
		aJ = cn
		aK = aA
		aL = dL
		aM = mF
		goto m
	}
	mG = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < mG {
		goto by
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = mH
	if mH != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
by:
	dM = Fn10756(m, aA, mz)
	a = m.M
	if dM == 0 {
		J = cn
		K = aA
		goto e
	}
	mI = 0
	D8 = m.G1
	D9 = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[208])))
	Ea = m.Env.PyDict_SetItem(m, D9, mz, dM)
	a = m.M
	if Ea < mI {
		aJ = cn
		aK = aA
		aL = dM
		aM = mI
		goto m
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < mJ {
		goto bz
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = mK
	if mK != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
bz:
	dN = Fn10756(m, aA, my)
	a = m.M
	if dN == 0 {
		J = cn
		K = aA
		goto e
	}
	mL = 0
	Eb = m.G1
	Ec = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[208])))
	Ed = m.Env.PyDict_SetItem(m, Ec, my, dN)
	a = m.M
	if Ed < mL {
		aB = cn
		aC = aA
		aD = dN
		aE = mL
		goto l
	}
	mM = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < mM {
		goto bA
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = mN
	if mN != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
bA:
	mO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mO {
		goto bB
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mP
	if mP != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bB:
	hJ = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[208])))
	Ef = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[310])))
	Eg = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[311])))
	Eh = m.Env.PyDict_SetItem(m, Ee, Ef, Eg)
	a = m.M
	if !(0 <= Eh) {
		g = aG
		f = b
		h = 64
		goto a
	}
	mQ = 66
	Ei = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[312])))
	eF = Fn10757(m, Ej)
	a = m.M
	if eF == 0 {
		g = aG
		f = b
		h = mQ
		goto a
	}
	mR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mR
	Ek = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = El
	dO = Fn10758(m, eF, b+52, -2147483647, mR)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < mS {
		goto bC
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = mT
	if mT != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bC:
	if dO == 0 {
		g = aG
		f = b
		h = mQ
		goto a
	}
	mU = 0
	mV = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[208])))
	En = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[313])))
	Eo = m.Env.PyDict_SetItem(m, Em, En, dO)
	a = m.M
	if !(mU <= Eo) {
		c3 = 66
		c4 = dO
		c5 = mU
		goto u
	}
	mW = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < mW {
		goto bD
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = mX
	if mX != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
bD:
	hK = 0
	hL = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[211])))
	mY = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[314])))
	Eq = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[315])))
	G = Fn10759(m, hK, Ep, mY, mY, Eq, hK)
	a = m.M
	if G == 0 {
		g = aG
		f = b
		h = 69
		goto a
	}
	hM = 70
	co = m.Env.PyDict_New(m)
	a = m.M
	if co == 0 {
		je = hM
		jf = G
		jg = 0
		jh = hK
		goto aP
	}
	mZ = 0
	m0 = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[316])))
	Es = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[317])))
	Et = m.Env.PyDict_SetItem(m, co, Er, Es)
	a = m.M
	if Et < mZ {
		zr = mZ
		goto a4
	}
	hN = 0
	eG = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[318])))
	Ev = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[315])))
	Ew = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[208])))
	Ex = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[319])))
	bM = Fn10760(m, eG+889952, hN, Eu, Ev, Ew, Ex)
	a = m.M
	if bM == hN {
		zr = hN
		goto a4
	}
	Ey = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+76)) = co
	eH = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < eH {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = eH + 1
	if eH == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = eH
	if eH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
S:
	Ez = *(*int32)(unsafe.Add(a, uint32(G)+4))
	EA = m.G9
	EB = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[320])))
	if Ez != EA {
		goto eD
	}
	EC = m.Env.PyDict_SetItem(m, G, m1, bM)
	a = m.M
	m2 = EC
eE:
	m3 = 0
	if m2 < m3 {
		aB = hM
		aC = G
		aD = bM
		aE = m3
		goto l
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < m4 {
		goto bE
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = m5
	if m5 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bE:
	eI = 73
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		J = eI
		K = G
		goto e
	}
	m6 = 0
	m7 = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[321])))
	EF = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[313])))
	EG = m.Env.PyDict_SetItem(m, bi, EE, EF)
	a = m.M
	if EG < m6 {
		bH = eI
		bI = G
		bJ = bi
		bK = m6
		goto p
	}
	m8 = 0
	m9 = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[316])))
	EI = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[313])))
	EJ = m.Env.PyDict_SetItem(m, bi, EH, EI)
	a = m.M
	if EJ < m8 {
		bH = eI
		bI = G
		bJ = bi
		bK = m8
		goto p
	}
	hO = 0
	eJ = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[322])))
	EL = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[315])))
	EM = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[208])))
	EN = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[323])))
	bN = Fn10760(m, eJ+889968, hO, EK, EL, EM, EN)
	a = m.M
	if bN == hO {
		bH = eI
		bI = G
		bJ = bi
		bK = hO
		goto p
	}
	EO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+76)) = bi
	eK = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eK {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = eK + 1
	if eK == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = eK
	if eK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
T:
	EP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	EQ = m.G9
	ER = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[324])))
	if EP != EQ {
		goto eF
	}
	ES = m.Env.PyDict_SetItem(m, G, na, bN)
	a = m.M
	nb = ES
eG:
	nc = 0
	if nb < nc {
		i0 = eI
		i1 = bN
		i2 = nc
		goto R
	}
	nd = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < nd {
		goto bF
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ne
	if ne != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bF:
	hP = 76
	cp = m.Env.PyDict_New(m)
	a = m.M
	if cp == 0 {
		J = hP
		K = G
		goto e
	}
	nf = 0
	ng = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[316])))
	EV = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[317])))
	EW = m.Env.PyDict_SetItem(m, cp, EU, EV)
	a = m.M
	if EW < nf {
		zn = nf
		goto a5
	}
	hQ = 0
	eL = m.G1
	EX = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[325])))
	EY = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[315])))
	EZ = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[208])))
	E0 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[326])))
	bO = Fn10760(m, eL+889984, hQ, EX, EY, EZ, E0)
	a = m.M
	if bO == hQ {
		zn = hQ
		goto a5
	}
	E1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+76)) = cp
	eM = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eM {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eM + 1
	if eM == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eM
	if eM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
U:
	E2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	E3 = m.G9
	E4 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[327])))
	if E2 != E3 {
		goto eH
	}
	E5 = m.Env.PyDict_SetItem(m, G, nh, bO)
	a = m.M
	ni = E5
eI:
	nj = 0
	if ni < nj {
		aB = hP
		aC = G
		aD = bO
		aE = nj
		goto l
	}
	nk = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < nk {
		goto bG
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = nl
	if nl != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bG:
	dP = 79
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		J = dP
		K = G
		goto e
	}
	nm = 0
	nn = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[321])))
	E8 = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[313])))
	E9 = m.Env.PyDict_SetItem(m, aW, E7, E8)
	a = m.M
	if E9 < nm {
		bH = dP
		bI = G
		bJ = aW
		bK = nm
		goto p
	}
	no = 0
	np = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[328])))
	Fb = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[249])))
	Fc = m.Env.PyDict_SetItem(m, aW, Fa, Fb)
	a = m.M
	if Fc < no {
		bH = dP
		bI = G
		bJ = aW
		bK = no
		goto p
	}
	nq = 0
	nr = m.G1
	Fd = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[316])))
	Fe = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[313])))
	Ff = m.Env.PyDict_SetItem(m, aW, Fd, Fe)
	a = m.M
	if Ff < nq {
		bH = dP
		bI = G
		bJ = aW
		bK = nq
		goto p
	}
	hR = 0
	eN = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[329])))
	Fh = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[315])))
	Fi = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[208])))
	Fj = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[330])))
	bP = Fn10760(m, eN+890000, hR, Fg, Fh, Fi, Fj)
	a = m.M
	if bP == hR {
		bH = dP
		bI = G
		bJ = aW
		bK = hR
		goto p
	}
	Fk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+76)) = aW
	eO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eO {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = eO + 1
	if eO == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = eO
	if eO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
V:
	Fl = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Fm = m.G9
	Fn = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(Fn)+uint32(_consts[331])))
	if Fl != Fm {
		goto eJ
	}
	Fo = m.Env.PyDict_SetItem(m, G, ns, bP)
	a = m.M
	nt = Fo
eK:
	nu = 0
	if nt < nu {
		i0 = dP
		i1 = bP
		i2 = nu
		goto R
	}
	nv = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < nv {
		goto bH
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = nw
	if nw != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bH:
	nx = m.G1
	Fq = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[211])))
	Fr = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[314])))
	ny = 69
	Fs = m.G8
	cG = Fn10761(m, Fs, Fr, Fq, G)
	a = m.M
	if cG == 0 {
		J = ny
		K = G
		goto e
	}
	Ft = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
	a = m.M
	nz = 0
	nA = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[208])))
	Fv = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[314])))
	Fw = m.Env.PyDict_SetItem(m, Fu, Fv, cG)
	a = m.M
	if Fw < nz {
		i0 = ny
		i1 = cG
		i2 = nz
		goto R
	}
	nB = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < nB {
		goto bI
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = nC
	if nC != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bI:
	nD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nD {
		goto bJ
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = nE
	if nE != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bJ:
	nF = 83
	Fx = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[314])))
	eP = Fn10757(m, Fy)
	a = m.M
	if eP == 0 {
		g = aG
		f = b
		h = nF
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	dQ = Fn10758(m, eP, b+52, -2147483648, 0)
	a = m.M
	nG = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < nG {
		goto bK
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = nH
	if nH != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
bK:
	if dQ == 0 {
		g = aG
		f = b
		h = nF
		goto a
	}
	hS = 0
	nI = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[208])))
	FA = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[332])))
	FB = m.Env.PyDict_SetItem(m, Fz, FA, dQ)
	a = m.M
	if hS <= FB {
		goto eL
	}
	c3 = 83
	c4 = dQ
	c5 = hS
	goto u
eD:
	ED = m.Env.PyObject_SetItem(m, G, m1, bM)
	a = m.M
	m2 = ED
	goto eE
eF:
	ET = m.Env.PyObject_SetItem(m, G, na, bN)
	a = m.M
	nb = ET
	goto eG
eH:
	E6 = m.Env.PyObject_SetItem(m, G, nh, bO)
	a = m.M
	ni = E6
	goto eI
eJ:
	Fp = m.Env.PyObject_SetItem(m, G, ns, bP)
	a = m.M
	nt = Fp
	goto eK
eL:
	nJ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < nJ {
		goto bL
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = nK
	if nK != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bL:
	FC = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[248])))
	bw = Fn10757(m, FD)
	a = m.M
	if bw == 0 {
		g = aG
		f = b
		h = 85
		goto a
	}
	FE = m.G22
	if bw == FE {
		goto bM
	}
	FF = m.G21
	if bw == FF {
		goto bM
	}
	FG = m.G5
	if bw != FG {
		goto eM
	}
bM:
	FH = m.G22
	nQ = base.B2i32(bw == FH)
	goto a6
eM:
	nL = 0
	nM = m.Env.PyObject_IsTrue(m, bw)
	a = m.M
	if nL <= nM {
		nQ = nM
		goto a6
	}
	je = 85
	jf = bw
	jg = 0
	jh = nL
	goto aP
bN:
	iZ = 0
	Q = zi
	P = zj
	R = zk
	S = zl
	T = zm
	U = iZ
	V = iZ
	W = iZ
	goto g
W:
	iY = 0
	Q = iT
	P = iU
	R = iY
	S = iV
	T = iW
	U = iY
	V = iY
	W = iX
	goto g
c:
	zh = 0
	x = s
	y = t
	z = u
	A = v
	B = zh
	C = zh
	D = w
	goto d
i:
	s = aj
	t = ak
	u = al
	v = 0
	w = am
	goto c
k:
	zg = 0
	g7 = b
	g8 = av
	g9 = aw
	ha = zg
	hb = zg
	hc = ax
	goto ew
n:
	s = pQ
	t = r
	u = j
	v = E
	w = Y
	goto c
H:
	s = g3
	t = g4
	u = g5
	v = g6
	w = 0
	goto c
b:
	zf = 0
	Q = k
	P = l
	R = n
	S = o
	T = p
	U = zf
	V = zf
	W = q
	goto g
j:
	ze = 0
	Q = ad
	P = ae
	R = af
	S = ag
	T = ah
	U = ze
	V = ze
	W = ai
	goto g
bO:
	iS = 0
	Q = zc
	P = zd
	R = r
	S = j
	T = E
	U = iS
	V = iS
	W = iS
	goto g
X:
	zb = 0
	Q = iP
	P = iQ
	R = r
	S = j
	T = E
	U = zb
	V = iR
	W = zb
	goto g
I:
	za = 0
	bn = b
	bo = gZ
	bp = g0
	bq = za
	br = g1
	bs = g2
	bt = za
	goto s
eN:
	hY = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[333])))
	GS = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[315])))
	GT = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[334])))
	j = Fn10759(m, E, r, pH, pH, GS, GT)
	a = m.M
	if j != 0 {
		goto eO
	}
	pI = 0
	bn = b
	bo = pB
	bp = r
	bq = E
	br = pI
	bs = pI
	bt = ap
	goto s
bP:
	pG = 0
	bn = b
	bo = pC
	bp = pD
	bq = pG
	br = pE
	bs = pG
	bt = pF
	goto s
G:
	GQ = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[297])))
	ed = Fn10757(m, GR)
	a = m.M
	if ed != 0 {
		goto eP
	}
	g = aG
	f = b
	h = 97
	goto a
eA:
	nU = 86
	FK = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(FK)+uint32(_consts[266])))
	dR = Fn10756(m, cH, nV)
	a = m.M
	if dR == 0 {
		c3 = nU
		c4 = cH
		c5 = hS
		goto u
	}
	nW = 0
	FL = m.G1
	FM = *(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[208])))
	FN = m.Env.PyDict_SetItem(m, FM, nV, dR)
	a = m.M
	if FN < nW {
		aB = nU
		aC = cH
		aD = dR
		aE = nW
		goto l
	}
	nX = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < nX {
		goto bQ
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = nY
	if nY != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
bQ:
	nZ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < nZ {
		goto bR
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = n0
	if n0 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bR:
	n1 = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FO
	FP = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[336])))
	cI = Fn10755(m, FP, b+48, 1)
	a = m.M
	if cI == 0 {
		g = 1
		f = b
		h = 87
		goto a
	}
	n2 = 87
	FQ = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[335])))
	dS = Fn10756(m, cI, n3)
	a = m.M
	if dS == 0 {
		J = n2
		K = cI
		goto e
	}
	n4 = 0
	FR = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(FR)+uint32(_consts[208])))
	FT = m.Env.PyDict_SetItem(m, FS, n3, dS)
	a = m.M
	if FT < n4 {
		aB = n2
		aC = cI
		aD = dS
		aE = n4
		goto l
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < n5 {
		goto bS
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = n6
	if n6 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bS:
	n7 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < n7 {
		goto bT
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = n8
	if n8 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
bT:
	n9 = m.G1
	FU = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FU
	FV = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[275])))
	cJ = Fn10755(m, FV, b+48, 1)
	a = m.M
	if cJ == 0 {
		g = 1
		f = b
		h = 88
		goto a
	}
	oa = 88
	FW = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[337])))
	dT = Fn10756(m, cJ, ob)
	a = m.M
	if dT == 0 {
		J = oa
		K = cJ
		goto e
	}
	oc = 0
	FX = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[208])))
	FZ = m.Env.PyDict_SetItem(m, FY, ob, dT)
	a = m.M
	if FZ < oc {
		aB = oa
		aC = cJ
		aD = dT
		aE = oc
		goto l
	}
	od = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < od {
		goto bU
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = oe
	if oe != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bU:
	of = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < of {
		goto bV
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = og
	if og != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bV:
	oh = m.G1
	F0 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F0
	F1 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[282])))
	cK = Fn10755(m, F1, b+48, 1)
	a = m.M
	if cK == 0 {
		g = 1
		f = b
		h = 89
		goto a
	}
	oi = 89
	F2 = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[338])))
	dU = Fn10756(m, cK, oj)
	a = m.M
	if dU == 0 {
		J = oi
		K = cK
		goto e
	}
	ok = 0
	F3 = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[208])))
	F5 = m.Env.PyDict_SetItem(m, F4, oj, dU)
	a = m.M
	if F5 < ok {
		aB = oi
		aC = cK
		aD = dU
		aE = ok
		goto l
	}
	ol = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < ol {
		goto bW
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = om
	if om != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
bW:
	on = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < on {
		goto bX
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = oo
	if oo != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
bX:
	gO = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F6
	F7 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F7
	F8 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F8
	F9 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[295])))
	aX = Fn10755(m, F9, b+48, 3)
	a = m.M
	if aX == 0 {
		g = 1
		f = b
		h = 90
		goto a
	}
	hT = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[341])))
	oq = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[340])))
	dV = 90
	or = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[339])))
	dW = Fn10756(m, aX, or)
	a = m.M
	if dW == 0 {
		J = dV
		K = aX
		goto e
	}
	os = 0
	Ga = m.G1
	Gb = *(*int32)(unsafe.Add(a, uint32(Ga)+uint32(_consts[208])))
	Gc = m.Env.PyDict_SetItem(m, Gb, or, dW)
	a = m.M
	if Gc < os {
		bH = dV
		bI = aX
		bJ = dW
		bK = os
		goto p
	}
	ot = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < ot {
		goto bY
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = ou
	if ou != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
bY:
	dX = Fn10756(m, aX, oq)
	a = m.M
	if dX == 0 {
		J = dV
		K = aX
		goto e
	}
	ov = 0
	Gd = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(Gd)+uint32(_consts[208])))
	Gf = m.Env.PyDict_SetItem(m, Ge, oq, dX)
	a = m.M
	if Gf < ov {
		bH = dV
		bI = aX
		bJ = dX
		bK = ov
		goto p
	}
	ow = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < ow {
		goto bZ
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = ox
	if ox != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
bZ:
	dY = Fn10756(m, aX, op)
	a = m.M
	if dY == 0 {
		J = dV
		K = aX
		goto e
	}
	oy = 0
	Gg = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[208])))
	Gi = m.Env.PyDict_SetItem(m, Gh, op, dY)
	a = m.M
	if Gi < oy {
		aB = dV
		aC = aX
		aD = dY
		aE = oy
		goto l
	}
	oz = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < oz {
		goto b0
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = oA
	if oA != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
b0:
	oB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < oB {
		goto b1
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = oC
	if oC != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
b1:
	Gj = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[259])))
	aY = Fn10757(m, Gk)
	a = m.M
	if aY == 0 {
		g = 1
		f = b
		h = 92
		goto a
	}
	gP = 0
	cq = 92
	Gl = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[256])))
	cL = Fn10757(m, Gm)
	a = m.M
	if cL == 0 {
		oD = 0
		f9 = cq
		ga = aY
		gb = gP
		gc = oD
		gd = oD
		goto A
	}
	Gn = m.G1
	Go = *(*int32)(unsafe.Add(a, uint32(Gn)+uint32(_consts[249])))
	dZ = Fn10757(m, Go)
	a = m.M
	if dZ == 0 {
		eQ = 0
		Q = cq
		P = aY
		R = eQ
		S = cL
		T = eQ
		U = eQ
		V = eQ
		W = eQ
		goto g
	}
	bQ = Fn10762(m, cL, dZ)
	a = m.M
	if bQ == 0 {
		gQ = 0
		Q = cq
		P = aY
		R = dZ
		S = cL
		T = gQ
		U = gQ
		V = gQ
		W = gQ
		goto g
	}
	oE = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < oE {
		goto b2
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = oF
	if oF != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
b2:
	oG = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < oG {
		goto b3
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = oH
	if oH != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
b3:
	Gp = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[256])))
	cM = Fn10757(m, Gq)
	a = m.M
	if cM == 0 {
		gR = 0
		Q = cq
		P = aY
		R = gR
		S = gP
		T = bQ
		U = gR
		V = gR
		W = gR
		goto g
	}
	Gr = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[337])))
	d0 = Fn10757(m, Gs)
	a = m.M
	if d0 == 0 {
		zi = cq
		zj = aY
		zk = cM
		zl = gP
		zm = bQ
		goto bN
	}
	d1 = Fn10762(m, cM, d0)
	a = m.M
	if d1 == 0 {
		hU = 0
		Q = cq
		P = aY
		R = cM
		S = d0
		T = bQ
		U = hU
		V = hU
		W = hU
		goto g
	}
	oI = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < oI {
		goto b4
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = oJ
	if oJ != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
b4:
	oK = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < oK {
		goto b5
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = oL
	if oL != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bQ
	d2 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if d2 == 0 {
		iT = cq
		iU = aY
		iV = gP
		iW = bQ
		iX = d1
		goto W
	}
	oM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < oM {
		goto b6
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = oN
	if oN != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
b6:
	oO = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < oO {
		goto b7
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = oP
	if oP != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
b7:
	d3 = Fn10762(m, aY, d2)
	a = m.M
	if d3 == 0 {
		eR = 0
		Q = cq
		P = aY
		R = eR
		S = d2
		T = eR
		U = eR
		V = eR
		W = eR
		goto g
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < oQ {
		goto b8
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = oR
	if oR != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
b8:
	oS = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < oS {
		goto b9
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = oT
	if oT != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
b9:
	hV = 0
	oU = m.G1
	Gt = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[208])))
	Gu = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[342])))
	Gv = m.Env.PyDict_SetItem(m, Gt, Gu, d3)
	a = m.M
	if !(hV <= Gv) {
		c6 = b
		c7 = 92
		c8 = hV
		c9 = 0
		da = d3
		goto F
	}
	oV = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < oV {
		goto ca
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = oW
	if oW != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
ca:
	Gw = m.G1
	Gx = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[261])))
	aZ = Fn10757(m, Gx)
	a = m.M
	if aZ == 0 {
		g = 1
		f = b
		h = 93
		goto a
	}
	Gy = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[259])))
	bx = Fn10757(m, Gz)
	a = m.M
	if bx == 0 {
		c6 = b
		c7 = 93
		c8 = hV
		c9 = 0
		da = aZ
		goto F
	}
	GA = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[261])))
	cN = Fn10757(m, GB)
	a = m.M
	if cN == 0 {
		oX = 0
		s = 93
		t = oX
		u = bx
		v = oX
		w = aZ
		goto c
	}
	GC = m.G1
	X3 = *(*int64)(unsafe.Add(a, uint32(GC)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X3
	oY = 93
	d4 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if d4 == 0 {
		bH = oY
		bI = cN
		bJ = bx
		bK = aZ
		goto p
	}
	d5 = Fn10762(m, cN, d4)
	a = m.M
	if d5 == 0 {
		hW = 0
		Q = oY
		P = cN
		R = hW
		S = bx
		T = d4
		U = hW
		V = hW
		W = aZ
		goto g
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < oZ {
		goto cb
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = o0
	if o0 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
cb:
	o1 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < o1 {
		goto cc
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = o2
	if o2 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
cc:
	GD = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d5
	o3 = 93
	d6 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if d6 == 0 {
		aj = o3
		ak = d5
		al = bx
		am = aZ
		goto i
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < o4 {
		goto cd
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = o5
	if o5 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
cd:
	d7 = Fn10762(m, bx, d6)
	a = m.M
	if d7 == 0 {
		s = o3
		t = 0
		u = bx
		v = d6
		w = aZ
		goto c
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < o6 {
		goto ce
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = o7
	if o7 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ce:
	o8 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < o8 {
		goto cf
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = o9
	if o9 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
cf:
	GE = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d7
	d8 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if d8 == 0 {
		pC = 93
		pD = d7
		pE = 0
		pF = aZ
		goto bP
	}
	pa = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < pa {
		goto cg
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = pb
	if pb != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
cg:
	d9 = Fn10762(m, aZ, d8)
	a = m.M
	if d9 == 0 {
		av = 93
		aw = d8
		ax = aZ
		goto k
	}
	pc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < pc {
		goto ch
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pd
	if pd != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ch:
	pe = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < pe {
		goto ci
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = pf
	if pf != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
ci:
	eS = 0
	pg = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[208])))
	GG = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[344])))
	GH = m.Env.PyDict_SetItem(m, GF, GG, d9)
	a = m.M
	if !(eS <= GH) {
		gZ = 93
		g0 = d9
		g1 = eS
		g2 = 0
		goto I
	}
	ph = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < ph {
		goto cj
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = pi
	if pi != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
cj:
	GI = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[261])))
	cr = Fn10757(m, GJ)
	a = m.M
	if cr == 0 {
		g = 1
		f = b
		h = 94
		goto a
	}
	hX = 94
	GK = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[314])))
	ea = Fn10757(m, GL)
	a = m.M
	if ea == 0 {
		gZ = hX
		g0 = cr
		g1 = eS
		g2 = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ea
	GM = m.G42
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GM
	eb = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if eb == 0 {
		pj = 0
		bn = b
		bo = hX
		bp = cr
		bq = ea
		br = eS
		bs = pj
		bt = pj
		goto s
	}
	pk = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < pk {
		goto ck
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = pl
	if pl != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
ck:
	ec = Fn10762(m, cr, eb)
	a = m.M
	if ec == 0 {
		pm = 0
		bn = b
		bo = hX
		bp = cr
		bq = pm
		br = eS
		bs = pm
		bt = eb
		goto s
	}
	pn = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < pn {
		goto cl
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = po
	if po != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
cl:
	pp = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < pp {
		goto cm
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = pq
	if pq != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
cm:
	pr = 0
	ps = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[208])))
	GO = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[345])))
	GP = m.Env.PyDict_SetItem(m, GN, GO, ec)
	a = m.M
	if !(pr <= GP) {
		av = 94
		aw = ec
		ax = pr
		goto k
	}
	pt = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < pt {
		goto G
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = pu
	if pu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	goto G
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ed
	pv = 97
	ap = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ap == 0 {
		av = pv
		aw = ed
		ax = 0
		goto k
	}
	pw = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < pw {
		goto cn
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = px
	if px != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
cn:
	py = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < py {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = py + 1
eQ:
	r = Fn10763(m, ap)
	a = m.M
	if r == 0 {
		av = pv
		aw = ap
		ax = ap
		goto k
	}
	pz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < pz {
		goto co
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = pA
	if pA != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
co:
	pB = 97
	E = Fn10764(m, r)
	a = m.M
	if E != 0 {
		goto eN
	}
	pC = pB
	pD = r
	pE = 0
	pF = ap
	goto bP
eO:
	if r == ap {
		goto eR
	}
	pJ = 0
	GU = m.G1
	GV = m.Env.PyDict_SetItemString(m, j, GU+95045, ap)
	a = m.M
	if !(pJ <= GV) {
		x = 97
		y = r
		z = j
		A = E
		B = 0
		C = pJ
		D = ap
		goto d
	}
eR:
	pK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < pK {
		goto cp
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = pL
	if pL != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cp:
	GW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	GX = m.G9
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[346])))
	pO = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[347])))
	if GW != GX {
		goto eS
	}
	GY = m.Env.PyDict_SetItem(m, j, pO, pN)
	a = m.M
	pP = GY
eT:
	hZ = 0
	if hZ <= pP {
		goto eU
	}
	s = 102
	t = r
	u = j
	v = E
	w = hZ
	goto c
eS:
	GZ = m.Env.PyObject_SetItem(m, j, pO, pN)
	a = m.M
	pP = GZ
	goto eT
eU:
	pQ = 134
	Y = m.Env.X_PyDict_NewPresized(m, int32(15))
	a = m.M
	if Y == 0 {
		s = pQ
		t = r
		u = j
		v = E
		w = hZ
		goto c
	}
	G4 = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[348])))
	Hb = m.G5
	Hc = m.Env.PyDict_SetItem(m, Y, Ha, Hb)
	a = m.M
	if Hc < 0 {
		goto n
	}
	Hd = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[349])))
	Hf = m.G5
	Hg = m.Env.PyDict_SetItem(m, Y, He, Hf)
	a = m.M
	if Hg < 0 {
		goto n
	}
	Hh = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[350])))
	Hj = m.G5
	Hk = m.Env.PyDict_SetItem(m, Y, Hi, Hj)
	a = m.M
	if Hk < 0 {
		goto n
	}
	Hl = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[351])))
	Hn = m.G5
	Ho = m.Env.PyDict_SetItem(m, Y, Hm, Hn)
	a = m.M
	if Ho < 0 {
		goto n
	}
	Hp = m.G1
	Hq = *(*int32)(unsafe.Add(a, uint32(Hp)+uint32(_consts[352])))
	Hr = m.G5
	Hs = m.Env.PyDict_SetItem(m, Y, Hq, Hr)
	a = m.M
	if Hs < 0 {
		goto n
	}
	Ht = m.G1
	Hu = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[353])))
	Hv = m.G5
	Hw = m.Env.PyDict_SetItem(m, Y, Hu, Hv)
	a = m.M
	if Hw < 0 {
		goto n
	}
	Hx = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[354])))
	Hz = m.G5
	HA = m.Env.PyDict_SetItem(m, Y, Hy, Hz)
	a = m.M
	if HA < 0 {
		goto n
	}
	HB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[355])))
	HD = m.G5
	HE = m.Env.PyDict_SetItem(m, Y, HC, HD)
	a = m.M
	if HE < 0 {
		goto n
	}
	HF = m.G1
	HG = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[356])))
	HH = m.G5
	HI = m.Env.PyDict_SetItem(m, Y, HG, HH)
	a = m.M
	if HI < 0 {
		goto n
	}
	HJ = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[357])))
	HL = m.G5
	HM = m.Env.PyDict_SetItem(m, Y, HK, HL)
	a = m.M
	if HM < 0 {
		goto n
	}
	HN = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[358])))
	HP = m.G5
	HQ = m.Env.PyDict_SetItem(m, Y, HO, HP)
	a = m.M
	if HQ < 0 {
		goto n
	}
	HR = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[359])))
	HT = m.G5
	HU = m.Env.PyDict_SetItem(m, Y, HS, HT)
	a = m.M
	if HU < 0 {
		goto n
	}
	HV = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[360])))
	HX = m.G5
	HY = m.Env.PyDict_SetItem(m, Y, HW, HX)
	a = m.M
	if HY < 0 {
		goto n
	}
	HZ = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[361])))
	H1 = m.G5
	H2 = m.Env.PyDict_SetItem(m, Y, H0, H1)
	a = m.M
	if H2 < 0 {
		goto n
	}
	H3 = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[362])))
	H5 = m.G22
	H6 = m.Env.PyDict_SetItem(m, Y, H4, H5)
	a = m.M
	if H6 < 0 {
		goto n
	}
	H7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	H8 = m.G9
	H9 = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[363])))
	if H7 != H8 {
		goto eV
	}
	Ia = m.Env.PyDict_SetItem(m, j, pR, Y)
	a = m.M
	pS = Ia
eW:
	pT = 0
	if pT <= pS {
		goto eX
	}
	x = 133
	y = r
	z = j
	A = E
	B = 0
	C = pT
	D = Y
	goto d
eV:
	Ib = m.Env.PyObject_SetItem(m, j, pR, Y)
	a = m.M
	pS = Ib
	goto eW
eX:
	pU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < pU {
		goto cq
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = pV
	if pV != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cq:
	eT = 151
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH == 0 {
		g3 = eT
		g4 = r
		g5 = j
		g6 = E
		goto H
	}
	pW = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[364])))
	Id = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[249])))
	Ie = m.Env.PyDict_SetItem(m, aH, Ic, Id)
	a = m.M
	if Ie < 0 {
		s = eT
		t = r
		u = j
		v = E
		w = aH
		goto c
	}
	pX = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[365])))
	Ig = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[249])))
	Ih = m.Env.PyDict_SetItem(m, aH, If, Ig)
	a = m.M
	if Ih < 0 {
		s = eT
		t = r
		u = j
		v = E
		w = aH
		goto c
	}
	pY = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[316])))
	Ij = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[366])))
	Ik = m.Env.PyDict_SetItem(m, aH, Ii, Ij)
	a = m.M
	if Ik < 0 {
		s = eT
		t = r
		u = j
		v = E
		w = aH
		goto c
	}
	eU = m.G1
	pZ = 0
	Il = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[367])))
	Im = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[315])))
	In = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[208])))
	Io = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[368])))
	aN = Fn10760(m, eU+890024, pZ, Il, Im, In, Io)
	a = m.M
	if aN == pZ {
		s = eT
		t = r
		u = j
		v = E
		w = aH
		goto c
	}
	Ip = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	Iq = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[369])))
	p0 = 0
	p1 = m.Env.PyObject_CallObject(m, Ir, p0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+56)) = p1
	h0 = 151
	if p1 == p0 {
		k = h0
		l = aN
		n = r
		o = j
		p = E
		q = aH
		goto b
	}
	Is = m.G1
	It = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[332])))
	p2 = Fn10757(m, It)
	a = m.M
	if p2 == 0 {
		k = h0
		l = aN
		n = r
		o = j
		p = E
		q = aH
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+76)) = aH
	Iu = *(*int32)(unsafe.Add(a, uint32(aN)+56))
	*(*int32)(unsafe.Add(a, uint32(Iu)+8)) = p2
	Iv = m.G2
	*(*int32)(unsafe.Add(a, uint32(aN)+72)) = Iv + 5904
	eV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eV {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV + 1
	if eV == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Y:
	Iw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Ix = m.G9
	Iy = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[370])))
	if Iw != Ix {
		goto eY
	}
	Iz = m.Env.PyDict_SetItem(m, j, p3, aN)
	a = m.M
	p4 = Iz
eZ:
	p5 = 0
	if p4 < p5 {
		ad = h0
		ae = aN
		af = r
		ag = j
		ah = E
		ai = p5
		goto j
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < p6 {
		goto cr
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = p7
	if p7 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cr:
	bR = m.Env.PyDict_New(m)
	a = m.M
	if bR != 0 {
		goto e0
	}
	s = 180
	t = r
	u = j
	v = E
	w = 0
	goto c
eY:
	IA = m.Env.PyObject_SetItem(m, j, p3, aN)
	a = m.M
	p4 = IA
	goto eZ
e0:
	p8 = 0
	p9 = 180
	qa = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[316])))
	IC = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[371])))
	ID = m.Env.PyDict_SetItem(m, bR, IB, IC)
	a = m.M
	if ID < p8 {
		k = p9
		l = bR
		n = r
		o = j
		p = E
		q = p8
		goto b
	}
	eW = m.G1
	qb = 0
	IE = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[372])))
	IF = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[315])))
	IG = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[208])))
	IH = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[373])))
	bS = Fn10760(m, eW+890040, qb, IE, IF, IG, IH)
	a = m.M
	if bS == qb {
		zc = p9
		zd = bR
		goto bO
	}
	II = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+76)) = bR
	eX = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eX {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eX + 1
	if eX == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eX
	if eX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
Z:
	IJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	IK = m.G9
	IL = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[374])))
	if IJ != IK {
		goto e1
	}
	IM = m.Env.PyDict_SetItem(m, j, qc, bS)
	a = m.M
	qd = IM
e2:
	qe = 0
	if qe <= qd {
		goto e3
	}
	x = 180
	y = r
	z = j
	A = E
	B = 0
	C = qe
	D = bS
	goto d
e1:
	IN = m.Env.PyObject_SetItem(m, j, qc, bS)
	a = m.M
	qd = IN
	goto e2
e3:
	qf = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < qf {
		goto cs
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = qg
	if qg != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
cs:
	h1 = 189
	bT = m.Env.PyDict_New(m)
	a = m.M
	if bT == 0 {
		g3 = h1
		g4 = r
		g5 = j
		g6 = E
		goto H
	}
	qh = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[316])))
	IP = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[375])))
	IQ = m.Env.PyDict_SetItem(m, bT, IO, IP)
	a = m.M
	if IQ < 0 {
		s = h1
		t = r
		u = j
		v = E
		w = bT
		goto c
	}
	eY = m.G1
	qi = 0
	IR = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[376])))
	IS = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[315])))
	IT = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[208])))
	IU = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[377])))
	bU = Fn10760(m, eY+890056, qi, IR, IS, IT, IU)
	a = m.M
	if bU == qi {
		s = h1
		t = r
		u = j
		v = E
		w = bT
		goto c
	}
	IV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+76)) = bT
	eZ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eZ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eZ + 1
	if eZ == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eZ
	if eZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aa:
	IW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	IX = m.G9
	IY = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[378])))
	if IW != IX {
		goto e4
	}
	IZ = m.Env.PyDict_SetItem(m, j, qj, bU)
	a = m.M
	qk = IZ
e5:
	ql = 0
	if ql <= qk {
		goto e6
	}
	iP = 189
	iQ = bU
	iR = ql
	goto X
e4:
	I0 = m.Env.PyObject_SetItem(m, j, qj, bU)
	a = m.M
	qk = I0
	goto e5
e6:
	qm = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < qm {
		goto ct
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = qn
	if qn != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ct:
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		s = 197
		t = r
		u = j
		v = E
		w = 0
		goto c
	}
	qo = 0
	h2 = 197
	qp = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[379])))
	I2 = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[380])))
	I3 = m.Env.PyDict_SetItem(m, bj, I1, I2)
	a = m.M
	if I3 < qo {
		k = h2
		l = bj
		n = r
		o = j
		p = E
		q = qo
		goto b
	}
	qq = 0
	qr = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[316])))
	I5 = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[366])))
	I6 = m.Env.PyDict_SetItem(m, bj, I4, I5)
	a = m.M
	if I6 < qq {
		k = h2
		l = bj
		n = r
		o = j
		p = E
		q = qq
		goto b
	}
	e0 = m.G1
	qs = 0
	I7 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[381])))
	I8 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[315])))
	I9 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[208])))
	Ja = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[382])))
	bV = Fn10760(m, e0+890072, qs, I7, I8, I9, Ja)
	a = m.M
	if bV == qs {
		zc = h2
		zd = bj
		goto bO
	}
	Jb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+76)) = bj
	e1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e1 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = e1 + 1
	if e1 == 1073741823 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = e1
	if e1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ab:
	Jc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Jd = m.G9
	Je = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[383])))
	if Jc != Jd {
		goto e7
	}
	Jf = m.Env.PyDict_SetItem(m, j, qt, bV)
	a = m.M
	qu = Jf
e8:
	qv = 0
	if qv <= qu {
		goto e9
	}
	x = 197
	y = r
	z = j
	A = E
	B = 0
	C = qv
	D = bV
	goto d
e7:
	Jg = m.Env.PyObject_SetItem(m, j, qt, bV)
	a = m.M
	qu = Jg
	goto e8
e9:
	qw = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < qw {
		goto cu
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = qx
	if qx != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cu:
	h3 = 216
	bW = m.Env.PyDict_New(m)
	a = m.M
	if bW == 0 {
		g3 = h3
		g4 = r
		g5 = j
		g6 = E
		goto H
	}
	qy = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[316])))
	Ji = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[366])))
	Jj = m.Env.PyDict_SetItem(m, bW, Jh, Ji)
	a = m.M
	if Jj < 0 {
		s = h3
		t = r
		u = j
		v = E
		w = bW
		goto c
	}
	e2 = m.G1
	qz = 0
	Jk = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[384])))
	Jl = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[315])))
	Jm = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[208])))
	Jn = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[385])))
	bX = Fn10760(m, e2+890088, qz, Jk, Jl, Jm, Jn)
	a = m.M
	if bX == qz {
		s = h3
		t = r
		u = j
		v = E
		w = bW
		goto c
	}
	Jo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+76)) = bW
	e3 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < e3 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = e3 + 1
	if e3 == 1073741823 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = e3
	if e3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ac:
	Jp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Jq = m.G9
	Jr = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[386])))
	if Jp != Jq {
		goto fa
	}
	Js = m.Env.PyDict_SetItem(m, j, qA, bX)
	a = m.M
	qB = Js
fb:
	qC = 0
	if qC <= qB {
		goto fc
	}
	iP = 216
	iQ = bX
	iR = qC
	goto X
fa:
	Jt = m.Env.PyObject_SetItem(m, j, qA, bX)
	a = m.M
	qB = Jt
	goto fb
fc:
	qD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < qD {
		goto cv
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = qE
	if qE != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cv:
	Ju = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[333])))
	cO = Fn10761(m, E, Jv, r, j)
	a = m.M
	if cO == 0 {
		s = 97
		t = r
		u = j
		v = E
		w = 0
		goto c
	}
	Jw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cO)
	a = m.M
	qF = 0
	qG = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[208])))
	Jy = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[333])))
	Jz = m.Env.PyDict_SetItem(m, Jx, Jy, cO)
	a = m.M
	if !(qF <= Jz) {
		iP = 97
		iQ = cO
		iR = qF
		goto X
	}
	qH = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < qH {
		goto cw
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = qI
	if qI != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
cw:
	qJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qJ {
		goto cx
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = qK
	if qK != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cx:
	qL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < qL {
		goto cy
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = qM
	if qM != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cy:
	qN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < qN {
		goto cz
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = qO
	if qO != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cz:
	ac = 1
	i = m.Env.X_PyDict_NewPresized(m, int32(27))
	a = m.M
	if i == 0 {
		g = ac
		f = b
		h = 221
		goto a
	}
	N = 221
	qP = m.G1
	JA = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[364])))
	JB = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[249])))
	JC = m.Env.PyDict_SetItem(m, i, JA, JB)
	a = m.M
	if JC < 0 {
		H = N
		I = i
		goto f
	}
	qQ = m.G1
	JD = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[387])))
	JE = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[388])))
	JF = m.Env.PyDict_SetItem(m, i, JD, JE)
	a = m.M
	if JF < 0 {
		H = N
		I = i
		goto f
	}
	qR = m.G1
	JG = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[389])))
	JH = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[390])))
	JI = m.Env.PyDict_SetItem(m, i, JG, JH)
	a = m.M
	if JI < 0 {
		H = N
		I = i
		goto f
	}
	qS = m.G1
	JJ = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[391])))
	JK = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[390])))
	JL = m.Env.PyDict_SetItem(m, i, JJ, JK)
	a = m.M
	if JL < 0 {
		H = N
		I = i
		goto f
	}
	qT = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[392])))
	JN = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[390])))
	JO = m.Env.PyDict_SetItem(m, i, JM, JN)
	a = m.M
	if JO < 0 {
		H = N
		I = i
		goto f
	}
	qU = m.G1
	JP = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[393])))
	JQ = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[394])))
	JR = m.Env.PyDict_SetItem(m, i, JP, JQ)
	a = m.M
	if JR < 0 {
		H = N
		I = i
		goto f
	}
	qV = m.G1
	JS = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[395])))
	JT = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[394])))
	JU = m.Env.PyDict_SetItem(m, i, JS, JT)
	a = m.M
	if JU < 0 {
		H = N
		I = i
		goto f
	}
	qW = m.G1
	JV = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[396])))
	JW = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[397])))
	JX = m.Env.PyDict_SetItem(m, i, JV, JW)
	a = m.M
	if JX < 0 {
		H = N
		I = i
		goto f
	}
	qX = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[351])))
	JZ = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[398])))
	J0 = m.Env.PyDict_SetItem(m, i, JY, JZ)
	a = m.M
	if J0 < 0 {
		H = N
		I = i
		goto f
	}
	qY = m.G1
	J1 = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[353])))
	J2 = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[398])))
	J3 = m.Env.PyDict_SetItem(m, i, J1, J2)
	a = m.M
	if J3 < 0 {
		H = N
		I = i
		goto f
	}
	qZ = m.G1
	J4 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[352])))
	J5 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[398])))
	J6 = m.Env.PyDict_SetItem(m, i, J4, J5)
	a = m.M
	if J6 < 0 {
		H = N
		I = i
		goto f
	}
	q0 = m.G1
	J7 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[354])))
	J8 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[398])))
	J9 = m.Env.PyDict_SetItem(m, i, J7, J8)
	a = m.M
	if J9 < 0 {
		H = N
		I = i
		goto f
	}
	q1 = m.G1
	Ka = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[355])))
	Kb = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[398])))
	Kc = m.Env.PyDict_SetItem(m, i, Ka, Kb)
	a = m.M
	if Kc < 0 {
		H = N
		I = i
		goto f
	}
	q2 = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[356])))
	Ke = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[397])))
	Kf = m.Env.PyDict_SetItem(m, i, Kd, Ke)
	a = m.M
	if Kf < 0 {
		H = N
		I = i
		goto f
	}
	q3 = m.G1
	Kg = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[357])))
	Kh = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[399])))
	Ki = m.Env.PyDict_SetItem(m, i, Kg, Kh)
	a = m.M
	if Ki < 0 {
		H = N
		I = i
		goto f
	}
	q4 = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[358])))
	Kk = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[399])))
	Kl = m.Env.PyDict_SetItem(m, i, Kj, Kk)
	a = m.M
	if Kl < 0 {
		H = N
		I = i
		goto f
	}
	q5 = m.G1
	Km = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[359])))
	Kn = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[399])))
	Ko = m.Env.PyDict_SetItem(m, i, Km, Kn)
	a = m.M
	if Ko < 0 {
		H = N
		I = i
		goto f
	}
	q6 = m.G1
	Kp = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[360])))
	Kq = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[399])))
	Kr = m.Env.PyDict_SetItem(m, i, Kp, Kq)
	a = m.M
	if Kr < 0 {
		H = N
		I = i
		goto f
	}
	q7 = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[361])))
	Kt = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[397])))
	Ku = m.Env.PyDict_SetItem(m, i, Ks, Kt)
	a = m.M
	if Ku < 0 {
		H = N
		I = i
		goto f
	}
	q8 = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[348])))
	Kw = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[399])))
	Kx = m.Env.PyDict_SetItem(m, i, Kv, Kw)
	a = m.M
	if Kx < 0 {
		H = N
		I = i
		goto f
	}
	q9 = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[349])))
	Kz = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[399])))
	KA = m.Env.PyDict_SetItem(m, i, Ky, Kz)
	a = m.M
	if KA < 0 {
		H = N
		I = i
		goto f
	}
	ra = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[362])))
	KC = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[400])))
	KD = m.Env.PyDict_SetItem(m, i, KB, KC)
	a = m.M
	if KD < 0 {
		H = N
		I = i
		goto f
	}
	rb = m.G1
	KE = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[350])))
	KF = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[390])))
	KG = m.Env.PyDict_SetItem(m, i, KE, KF)
	a = m.M
	if KG < 0 {
		H = N
		I = i
		goto f
	}
	rc = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[401])))
	KI = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[390])))
	KJ = m.Env.PyDict_SetItem(m, i, KH, KI)
	a = m.M
	if KJ < 0 {
		H = N
		I = i
		goto f
	}
	rd = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[402])))
	KL = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[400])))
	KM = m.Env.PyDict_SetItem(m, i, KK, KL)
	a = m.M
	if KM < 0 {
		H = N
		I = i
		goto f
	}
	re = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[403])))
	KO = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[249])))
	KP = m.Env.PyDict_SetItem(m, i, KN, KO)
	a = m.M
	if KP < 0 {
		H = N
		I = i
		goto f
	}
	rf = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[316])))
	KR = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[249])))
	KS = m.Env.PyDict_SetItem(m, i, KQ, KR)
	a = m.M
	if KS < 0 {
		H = N
		I = i
		goto f
	}
	e4 = m.G1
	rg = 0
	KT = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[404])))
	KU = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[315])))
	KV = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[208])))
	KW = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[405])))
	a0 = Fn10760(m, e4+890104, rg, KT, KU, KV, KW)
	a = m.M
	if a0 == rg {
		H = N
		I = i
		goto f
	}
	KX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	gS = 0
	KY = m.G1
	KZ = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[369])))
	rh = m.Env.PyObject_CallObject(m, KZ, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+56)) = rh
	if rh == gS {
		iL = N
		iM = i
		iN = a0
		iO = gS
		goto cA
	}
	K0 = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[332])))
	ri = Fn10757(m, K1)
	a = m.M
	if ri != 0 {
		goto fd
	}
	iL = 222
	iM = i
	iN = a0
	iO = gS
cA:
	y8 = 0
	bn = b
	bo = iL
	bp = iM
	bq = iN
	br = y8
	bs = iO
	bt = y8
	goto s
f:
	y9 = 0
	gZ = H
	g0 = I
	g1 = y9
	g2 = y9
	goto I
fd:
	*(*int32)(unsafe.Add(a, uint32(a0)+76)) = i
	K2 = *(*int32)(unsafe.Add(a, uint32(a0)+56))
	*(*int32)(unsafe.Add(a, uint32(K2)+8)) = ri
	K3 = m.G2
	*(*int32)(unsafe.Add(a, uint32(a0)+72)) = K3 + 5905
	e5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e5 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = e5 + 1
	if e5 == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = e5
	if e5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	rj = 0
	rk = m.G1
	K4 = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[208])))
	K5 = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[404])))
	K6 = m.Env.PyDict_SetItem(m, K4, K5, a0)
	a = m.M
	if !(rj <= K6) {
		av = 221
		aw = a0
		ax = rj
		goto k
	}
	rl = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < rl {
		goto cB
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = rm
	if rm != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cB:
	h4 = m.G1
	K7 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[208])))
	K8 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[406])))
	K9 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[215])))
	La = m.Env.PyDict_SetItem(m, K7, K8, K9)
	a = m.M
	if !(0 <= La) {
		g = ac
		f = b
		h = 334
		goto a
	}
	h5 = m.G1
	Lb = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[208])))
	Lc = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[407])))
	Ld = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[216])))
	Le = m.Env.PyDict_SetItem(m, Lb, Lc, Ld)
	a = m.M
	if !(0 <= Le) {
		g = ac
		f = b
		h = 335
		goto a
	}
	h6 = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[208])))
	Lg = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[408])))
	Lh = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[217])))
	Li = m.Env.PyDict_SetItem(m, Lf, Lg, Lh)
	a = m.M
	if !(0 <= Li) {
		g = ac
		f = b
		h = 336
		goto a
	}
	h7 = m.G1
	Lj = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[208])))
	Lk = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[409])))
	Ll = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[218])))
	Lm = m.Env.PyDict_SetItem(m, Lj, Lk, Ll)
	a = m.M
	if !(0 <= Lm) {
		g = ac
		f = b
		h = 337
		goto a
	}
	h8 = m.G1
	Ln = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[208])))
	Lo = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[410])))
	Lp = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[219])))
	Lq = m.Env.PyDict_SetItem(m, Ln, Lo, Lp)
	a = m.M
	if !(0 <= Lq) {
		g = ac
		f = b
		h = 338
		goto a
	}
	h9 = m.G1
	Lr = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[208])))
	Ls = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[411])))
	Lt = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[220])))
	Lu = m.Env.PyDict_SetItem(m, Lr, Ls, Lt)
	a = m.M
	if !(0 <= Lu) {
		g = ac
		f = b
		h = 339
		goto a
	}
	ia = m.G1
	Lv = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[208])))
	Lw = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[412])))
	Lx = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[221])))
	Ly = m.Env.PyDict_SetItem(m, Lv, Lw, Lx)
	a = m.M
	if !(0 <= Ly) {
		g = ac
		f = b
		h = 340
		goto a
	}
	ib = m.G1
	Lz = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[208])))
	LA = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[413])))
	LB = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[222])))
	LC = m.Env.PyDict_SetItem(m, Lz, LA, LB)
	a = m.M
	if !(0 <= LC) {
		g = ac
		f = b
		h = 341
		goto a
	}
	ic = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[208])))
	LE = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[414])))
	LF = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[223])))
	LG = m.Env.PyDict_SetItem(m, LD, LE, LF)
	a = m.M
	if !(0 <= LG) {
		g = ac
		f = b
		h = 342
		goto a
	}
	id = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[208])))
	LI = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[415])))
	LJ = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[224])))
	LK = m.Env.PyDict_SetItem(m, LH, LI, LJ)
	a = m.M
	if !(0 <= LK) {
		g = ac
		f = b
		h = 343
		goto a
	}
	ie = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[208])))
	LM = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[416])))
	LN = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[225])))
	LO = m.Env.PyDict_SetItem(m, LL, LM, LN)
	a = m.M
	if !(0 <= LO) {
		g = ac
		f = b
		h = 344
		goto a
	}
	ig = m.G1
	LP = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[208])))
	LQ = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[417])))
	LR = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[226])))
	LS = m.Env.PyDict_SetItem(m, LP, LQ, LR)
	a = m.M
	if !(0 <= LS) {
		g = ac
		f = b
		h = 345
		goto a
	}
	ih = m.G1
	LT = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[208])))
	LU = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[418])))
	LV = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[227])))
	LW = m.Env.PyDict_SetItem(m, LT, LU, LV)
	a = m.M
	if !(0 <= LW) {
		g = ac
		f = b
		h = 346
		goto a
	}
	ii = m.G1
	LX = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[208])))
	LY = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[419])))
	LZ = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[228])))
	L0 = m.Env.PyDict_SetItem(m, LX, LY, LZ)
	a = m.M
	if !(0 <= L0) {
		g = ac
		f = b
		h = 347
		goto a
	}
	O = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if O == 0 {
		g = ac
		f = b
		h = 349
		goto a
	}
	L3 = m.G1
	L5 = *(*int32)(unsafe.Add(a, uint32(L3)+uint32(_consts[407])))
	ee = Fn10757(m, L5)
	a = m.M
	if ee == 0 {
		av = 349
		aw = O
		ax = 0
		goto k
	}
	L7 = m.G1
	Ma = *(*int32)(unsafe.Add(a, uint32(L7)+uint32(_consts[420])))
	Mb = m.Env.PyDict_SetItem(m, O, ee, Ma)
	a = m.M
	if Mb < 0 {
		bG = ee
		goto q
	}
	rn = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < rn {
		goto cC
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = ro
	if ro != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
cC:
	Mc = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(Mc)+uint32(_consts[408])))
	ef = Fn10757(m, Md)
	a = m.M
	if ef != 0 {
		goto fe
	}
	av = 350
	aw = O
	ax = 0
	goto k
q:
	iK = 0
	bn = b
	bo = 349
	bp = bG
	bq = O
	br = iK
	bs = iK
	bt = iK
	goto s
fe:
	Me = m.G1
	Mf = *(*int32)(unsafe.Add(a, uint32(Me)+uint32(_consts[421])))
	Mg = m.Env.PyDict_SetItem(m, O, ef, Mf)
	a = m.M
	if Mg < 0 {
		bG = ef
		goto q
	}
	rp = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < rp {
		goto cD
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = rq
	if rq != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
cD:
	Mh = m.G1
	Mi = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[411])))
	eg = Fn10757(m, Mi)
	a = m.M
	if eg == 0 {
		av = 351
		aw = O
		ax = 0
		goto k
	}
	Mj = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[422])))
	Ml = m.Env.PyDict_SetItem(m, O, eg, Mk)
	a = m.M
	if Ml < 0 {
		bG = eg
		goto q
	}
	rr = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < rr {
		goto cE
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = rs
	if rs != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
cE:
	Mm = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[412])))
	eh = Fn10757(m, Mn)
	a = m.M
	if eh == 0 {
		av = 352
		aw = O
		ax = 0
		goto k
	}
	Mo = m.G1
	Mp = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[423])))
	Mq = m.Env.PyDict_SetItem(m, O, eh, Mp)
	a = m.M
	if Mq < 0 {
		bG = eh
		goto q
	}
	rt = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < rt {
		goto cF
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = ru
	if ru != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
cF:
	Mr = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[413])))
	ei = Fn10757(m, Ms)
	a = m.M
	if ei == 0 {
		av = 353
		aw = O
		ax = 0
		goto k
	}
	Mt = m.G1
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[424])))
	Mv = m.Env.PyDict_SetItem(m, O, ei, Mu)
	a = m.M
	if Mv < 0 {
		bG = ei
		goto q
	}
	rv = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < rv {
		goto cG
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = rw
	if rw != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
cG:
	Mw = m.G1
	Mx = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[414])))
	ej = Fn10757(m, Mx)
	a = m.M
	if ej == 0 {
		av = 354
		aw = O
		ax = 0
		goto k
	}
	My = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[425])))
	MA = m.Env.PyDict_SetItem(m, O, ej, Mz)
	a = m.M
	if MA < 0 {
		bG = ej
		goto q
	}
	rx = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < rx {
		goto cH
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = ry
	if ry != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
cH:
	MB = m.G1
	MC = *(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[416])))
	ek = Fn10757(m, MC)
	a = m.M
	if ek == 0 {
		av = 355
		aw = O
		ax = 0
		goto k
	}
	MD = m.G1
	ME = *(*int32)(unsafe.Add(a, uint32(MD)+uint32(_consts[426])))
	MF = m.Env.PyDict_SetItem(m, O, ek, ME)
	a = m.M
	if MF < 0 {
		bG = ek
		goto q
	}
	rz = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < rz {
		goto cI
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = rA
	if rA != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
cI:
	MG = m.G1
	MH = *(*int32)(unsafe.Add(a, uint32(MG)+uint32(_consts[417])))
	el = Fn10757(m, MH)
	a = m.M
	if el == 0 {
		av = 356
		aw = O
		ax = 0
		goto k
	}
	MI = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[427])))
	MK = m.Env.PyDict_SetItem(m, O, el, MJ)
	a = m.M
	if MK < 0 {
		bG = el
		goto q
	}
	rB = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < rB {
		goto cJ
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = rC
	if rC != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
cJ:
	ML = m.G1
	MM = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[418])))
	em = Fn10757(m, MM)
	a = m.M
	if em == 0 {
		av = 357
		aw = O
		ax = 0
		goto k
	}
	MN = m.G1
	MO = *(*int32)(unsafe.Add(a, uint32(MN)+uint32(_consts[428])))
	MP = m.Env.PyDict_SetItem(m, O, em, MO)
	a = m.M
	if MP < 0 {
		bG = em
		goto q
	}
	rD = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < rD {
		goto cK
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = rE
	if rE != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
cK:
	MQ = m.G1
	MR = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[419])))
	en = Fn10757(m, MR)
	a = m.M
	if en == 0 {
		av = 358
		aw = O
		ax = 0
		goto k
	}
	MS = m.G1
	MT = *(*int32)(unsafe.Add(a, uint32(MS)+uint32(_consts[429])))
	MU = m.Env.PyDict_SetItem(m, O, en, MT)
	a = m.M
	if MU < 0 {
		bG = en
		goto q
	}
	rF = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < rF {
		goto cL
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = rG
	if rG != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
cL:
	ij = 0
	rH = m.G1
	MV = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[208])))
	MW = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[430])))
	MX = m.Env.PyDict_SetItem(m, MV, MW, O)
	a = m.M
	if !(ij <= MX) {
		av = 348
		aw = O
		ax = ij
		goto k
	}
	rI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < rI {
		goto cM
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = rJ
	if rJ != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cM:
	MY = m.G1
	MZ = *(*int32)(unsafe.Add(a, uint32(MY)+uint32(_consts[418])))
	by = Fn10757(m, MZ)
	a = m.M
	if by == 0 {
		g = ac
		f = b
		h = 361
		goto a
	}
	M0 = m.G1
	M1 = *(*int32)(unsafe.Add(a, uint32(M0)+uint32(_consts[417])))
	bz = Fn10757(m, M1)
	a = m.M
	if bz == 0 {
		av = 361
		aw = by
		ax = ij
		goto k
	}
	M2 = m.G1
	M3 = *(*int32)(unsafe.Add(a, uint32(M2)+uint32(_consts[409])))
	bA = Fn10757(m, M3)
	a = m.M
	if bA == 0 {
		iL = 361
		iM = bz
		iN = by
		iO = 0
		goto cA
	}
	M4 = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(M4)+uint32(_consts[419])))
	bB = Fn10757(m, M5)
	a = m.M
	if bB == 0 {
		s = 361
		t = bz
		u = bA
		v = by
		w = 0
		goto c
	}
	e6 = 361
	rK = 0
	aO = m.Env.PySet_New(m, rK)
	a = m.M
	if aO == rK {
		zi = e6
		zj = bB
		zk = bz
		zl = bA
		zm = by
		goto bN
	}
	M6 = m.Env.PySet_Add(m, aO, by)
	a = m.M
	if M6 < 0 {
		k = e6
		l = bB
		n = bz
		o = bA
		p = by
		q = aO
		goto b
	}
	rL = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < rL {
		goto cN
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = rM
	if rM != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cN:
	rN = 0
	M7 = m.Env.PySet_Add(m, aO, bz)
	a = m.M
	if M7 < rN {
		k = e6
		l = bB
		n = bz
		o = bA
		p = rN
		q = aO
		goto b
	}
	rO = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < rO {
		goto cO
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = rP
	if rP != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cO:
	rQ = 0
	M8 = m.Env.PySet_Add(m, aO, bA)
	a = m.M
	if M8 < rQ {
		iT = e6
		iU = bB
		iV = bA
		iW = rQ
		iX = aO
		goto W
	}
	rR = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rR {
		goto cP
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = rS
	if rS != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cP:
	rT = 0
	M9 = m.Env.PySet_Add(m, aO, bB)
	a = m.M
	if !(rT <= M9) {
		rU = 0
		zB = e6
		zC = bB
		zD = rT
		zE = rU
		zF = rU
		zG = aO
		goto ev
	}
	rV = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < rV {
		goto cQ
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = rW
	if rW != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cQ:
	ik = 0
	rX = m.G1
	Na = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[208])))
	Nb = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[431])))
	Nc = m.Env.PyDict_SetItem(m, Na, Nb, aO)
	a = m.M
	if !(ik <= Nc) {
		c6 = b
		c7 = 361
		c8 = 0
		c9 = ik
		da = aO
		goto F
	}
	rY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < rY {
		goto cR
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = rZ
	if rZ != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cR:
	Nd = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(Nd)+uint32(_consts[297])))
	eo = Fn10757(m, Ne)
	a = m.M
	if eo == 0 {
		g = ac
		f = b
		h = 364
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eo
	aq = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aq == 0 {
		c6 = b
		c7 = 364
		c8 = 0
		c9 = ik
		da = eo
		goto F
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < r0 {
		goto cS
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = r1
	if r1 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
cS:
	r2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < r2 {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = r2 + 1
ff:
	gT = 364
	d = Fn10763(m, aq)
	a = m.M
	if d == 0 {
		r3 = 0
		zw = gT
		zx = aq
		zy = r3
		zz = r3
		zA = aq
		goto eu
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < r4 {
		goto cT
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = r5
	if r5 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cT:
	e = Fn10764(m, d)
	a = m.M
	if e == 0 {
		aJ = gT
		aK = aq
		aL = d
		aM = 0
		goto m
	}
	il = 0
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[432])))
	Nf = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[315])))
	c = Fn10759(m, e, d, r7, r7, Nf, il)
	a = m.M
	if c == il {
		iT = gT
		iU = aq
		iV = d
		iW = il
		iX = e
		goto W
	}
	if d == aq {
		goto fg
	}
	r8 = 0
	Ng = m.G1
	Nh = m.Env.PyDict_SetItemString(m, c, Ng+95045, aq)
	a = m.M
	if Nh < r8 {
		ad = gT
		ae = aq
		af = c
		ag = d
		ah = r8
		ai = e
		goto j
	}
fg:
	r9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < r9 {
		goto cU
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = sa
	if sa != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cU:
	Ni = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Nj = m.G9
	sb = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[433])))
	sd = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[347])))
	if Ni != Nj {
		goto fh
	}
	Nk = m.Env.PyDict_SetItem(m, c, sd, sc)
	a = m.M
	se = Nk
fi:
	im = 0
	if im <= se {
		goto fj
	}
	s = 365
	t = c
	u = d
	v = im
	w = e
	goto c
fh:
	Nl = m.Env.PyObject_SetItem(m, c, sd, sc)
	a = m.M
	se = Nl
	goto fi
fj:
	L = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if L == 0 {
		s = 393
		t = c
		u = d
		v = im
		w = e
		goto c
	}
	sf = 0
	a1 = 393
	sg = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[434])))
	Nn = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[317])))
	No = m.Env.PyDict_SetItem(m, L, Nm, Nn)
	a = m.M
	if No < sf {
		k = a1
		l = L
		n = c
		o = d
		p = sf
		q = e
		goto b
	}
	sh = 0
	si = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[435])))
	Nq = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[436])))
	Nr = m.Env.PyDict_SetItem(m, L, Np, Nq)
	a = m.M
	if Nr < sh {
		k = a1
		l = L
		n = c
		o = d
		p = sh
		q = e
		goto b
	}
	sj = 0
	sk = m.G1
	Ns = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[437])))
	Nt = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[438])))
	Nu = m.Env.PyDict_SetItem(m, L, Ns, Nt)
	a = m.M
	if Nu < sj {
		k = a1
		l = L
		n = c
		o = d
		p = sj
		q = e
		goto b
	}
	sl = 0
	sm = m.G1
	Nv = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[439])))
	Nw = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[440])))
	Nx = m.Env.PyDict_SetItem(m, L, Nv, Nw)
	a = m.M
	if Nx < sl {
		k = a1
		l = L
		n = c
		o = d
		p = sl
		q = e
		goto b
	}
	sn = 0
	so = m.G1
	Ny = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[364])))
	Nz = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[249])))
	NA = m.Env.PyDict_SetItem(m, L, Ny, Nz)
	a = m.M
	if NA < sn {
		k = a1
		l = L
		n = c
		o = d
		p = sn
		q = e
		goto b
	}
	sp = 0
	sq = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[387])))
	NC = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[388])))
	ND = m.Env.PyDict_SetItem(m, L, NB, NC)
	a = m.M
	if ND < sp {
		k = a1
		l = L
		n = c
		o = d
		p = sp
		q = e
		goto b
	}
	sr = 0
	ss = m.G1
	NE = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[441])))
	NF = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[442])))
	NG = m.Env.PyDict_SetItem(m, L, NE, NF)
	a = m.M
	if NG < sr {
		k = a1
		l = L
		n = c
		o = d
		p = sr
		q = e
		goto b
	}
	st = 0
	su = m.G1
	NH = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[443])))
	NI = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[400])))
	NJ = m.Env.PyDict_SetItem(m, L, NH, NI)
	a = m.M
	if NJ < st {
		k = a1
		l = L
		n = c
		o = d
		p = st
		q = e
		goto b
	}
	sv = 0
	sw = m.G1
	NK = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[389])))
	NL = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[390])))
	NM = m.Env.PyDict_SetItem(m, L, NK, NL)
	a = m.M
	if NM < sv {
		k = a1
		l = L
		n = c
		o = d
		p = sv
		q = e
		goto b
	}
	sx = 0
	sy = m.G1
	NN = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[444])))
	NO = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[445])))
	NP = m.Env.PyDict_SetItem(m, L, NN, NO)
	a = m.M
	if NP < sx {
		k = a1
		l = L
		n = c
		o = d
		p = sx
		q = e
		goto b
	}
	sz = 0
	sA = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[316])))
	NR = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[366])))
	NS = m.Env.PyDict_SetItem(m, L, NQ, NR)
	a = m.M
	if NS < sz {
		k = a1
		l = L
		n = c
		o = d
		p = sz
		q = e
		goto b
	}
	e7 = m.G1
	NT = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[446])))
	NU = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[315])))
	NV = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[208])))
	NW = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[447])))
	aP = Fn10760(m, e7+890120, 0, NT, NU, NV, NW)
	a = m.M
	if aP == 0 {
		in = 0
		Q = a1
		P = L
		R = c
		S = d
		T = in
		U = in
		V = in
		W = e
		goto g
	}
	NX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	io = 0
	NY = m.G1
	NZ = *(*int32)(unsafe.Add(a, uint32(NY)+uint32(_consts[369])))
	sB = m.Env.PyObject_CallObject(m, NZ, io)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+56)) = sB
	if sB == 0 {
		Q = a1
		P = L
		R = c
		S = d
		T = aP
		U = 0
		V = io
		W = e
		goto g
	}
	N0 = m.G1
	N1 = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[332])))
	sC = Fn10757(m, N1)
	a = m.M
	if sC == 0 {
		Q = 402
		P = L
		R = c
		S = d
		T = aP
		U = 0
		V = io
		W = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = L
	N2 = *(*int32)(unsafe.Add(a, uint32(aP)+56))
	*(*int32)(unsafe.Add(a, uint32(N2)+8)) = sC
	N3 = m.G2
	*(*int32)(unsafe.Add(a, uint32(aP)+72)) = N3 + 5906
	e8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e8 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = e8 + 1
	if e8 == 1073741823 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = e8
	if e8 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	N4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N5 = m.G9
	N6 = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[370])))
	if N4 != N5 {
		goto fk
	}
	N7 = m.Env.PyDict_SetItem(m, c, sD, aP)
	a = m.M
	sE = N7
fl:
	sF = 0
	if sF <= sE {
		goto fm
	}
	x = 393
	y = c
	z = d
	A = aP
	B = 0
	C = sF
	D = e
	goto d
fk:
	N8 = m.Env.PyObject_SetItem(m, c, sD, aP)
	a = m.M
	sE = N8
	goto fl
fm:
	sG = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < sG {
		goto cV
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = sH
	if sH != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cV:
	sI = 436
	cs = m.Env.PyDict_New(m)
	a = m.M
	if cs == 0 {
		aj = sI
		ak = c
		al = d
		am = e
		goto i
	}
	sJ = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[316])))
	Oa = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[249])))
	Ob = m.Env.PyDict_SetItem(m, cs, N9, Oa)
	a = m.M
	if Ob < 0 {
		goto cW
	}
	e9 = m.G1
	sK = 0
	Oc = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[448])))
	Od = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[315])))
	Oe = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[208])))
	Of = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[449])))
	bY = Fn10760(m, e9+890136, sK, Oc, Od, Oe, Of)
	a = m.M
	if bY == sK {
		goto cW
	}
	Og = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+76)) = cs
	fa = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fa {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fa + 1
	if fa == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fa
	if fa != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
af:
	Oh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Oi = m.G9
	Oj = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(Oj)+uint32(_consts[450])))
	if Oh != Oi {
		goto fn
	}
	Ok = m.Env.PyDict_SetItem(m, c, sL, bY)
	a = m.M
	sM = Ok
fo:
	sN = 0
	if sN <= sM {
		goto fp
	}
	bb = 436
	bc = bY
	bd = c
	be = d
	bf = sN
	bg = e
o:
	y7 = 0
	Q = bb
	P = bc
	R = bd
	S = be
	T = y7
	U = y7
	V = bf
	W = bg
	goto g
cW:
	s = sI
	t = c
	u = d
	v = cs
	w = e
	goto c
fn:
	Ol = m.Env.PyObject_SetItem(m, c, sL, bY)
	a = m.M
	sM = Ol
	goto fo
fp:
	sO = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < sO {
		goto cX
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = sP
	if sP != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cX:
	ip = 439
	a6 = m.Env.PyDict_New(m)
	a = m.M
	if a6 == 0 {
		aj = ip
		ak = c
		al = d
		am = e
		goto i
	}
	sQ = m.G1
	Om = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[451])))
	On = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[317])))
	Oo = m.Env.PyDict_SetItem(m, a6, Om, On)
	a = m.M
	if Oo < 0 {
		goto v
	}
	sR = m.G1
	Op = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[452])))
	Oq = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[249])))
	Or = m.Env.PyDict_SetItem(m, a6, Op, Oq)
	a = m.M
	if Or < 0 {
		goto v
	}
	sS = m.G1
	Os = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[453])))
	Ot = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[249])))
	Ou = m.Env.PyDict_SetItem(m, a6, Os, Ot)
	a = m.M
	if Ou < 0 {
		goto v
	}
	sT = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[454])))
	Ow = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[440])))
	Ox = m.Env.PyDict_SetItem(m, a6, Ov, Ow)
	a = m.M
	if Ox < 0 {
		goto v
	}
	sU = m.G1
	Oy = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[316])))
	Oz = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[455])))
	OA = m.Env.PyDict_SetItem(m, a6, Oy, Oz)
	a = m.M
	if OA < 0 {
		goto v
	}
	fb = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[456])))
	OC = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[315])))
	OD = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[208])))
	OE = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[457])))
	cP = Fn10760(m, fb+890152, 1, OB, OC, OD, OE)
	a = m.M
	if cP == 0 {
		goto v
	}
	OF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cP)+76)) = a6
	fc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fc {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fc + 1
	if fc == 1073741823 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fc
	if fc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ag:
	sV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sV
	OG = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cP
	cQ = Fn10758(m, OH, b+52, -2147483647, sV)
	a = m.M
	sW = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < sW {
		goto cY
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = sX
	if sX != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
cY:
	if cQ == 0 {
		aj = ip
		ak = c
		al = d
		am = e
		goto i
	}
	OI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	OJ = m.G9
	OK = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[459])))
	if OI != OJ {
		goto fq
	}
	OL = m.Env.PyDict_SetItem(m, c, sY, cQ)
	a = m.M
	sZ = OL
fr:
	s0 = 0
	if s0 <= sZ {
		goto fs
	}
	bb = 439
	bc = cQ
	bd = c
	be = d
	bf = s0
	bg = e
	goto o
v:
	y6 = 0
	x = ip
	y = c
	z = d
	A = y6
	B = y6
	C = a6
	D = e
	goto d
fq:
	OM = m.Env.PyObject_SetItem(m, c, sY, cQ)
	a = m.M
	sZ = OM
	goto fr
fs:
	s1 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < s1 {
		goto cZ
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = s2
	if s2 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
cZ:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		s = 483
		t = c
		u = d
		v = 0
		w = e
		goto c
	}
	s3 = 0
	cR = 483
	s4 = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[434])))
	OO = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[317])))
	OP = m.Env.PyDict_SetItem(m, aa, ON, OO)
	a = m.M
	if OP < s3 {
		k = cR
		l = aa
		n = c
		o = d
		p = s3
		q = e
		goto b
	}
	s5 = 0
	s6 = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[453])))
	OR = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[249])))
	OS = m.Env.PyDict_SetItem(m, aa, OQ, OR)
	a = m.M
	if OS < s5 {
		k = cR
		l = aa
		n = c
		o = d
		p = s5
		q = e
		goto b
	}
	s7 = 0
	s8 = m.G1
	OT = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[452])))
	OU = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[249])))
	OV = m.Env.PyDict_SetItem(m, aa, OT, OU)
	a = m.M
	if OV < s7 {
		k = cR
		l = aa
		n = c
		o = d
		p = s7
		q = e
		goto b
	}
	s9 = 0
	ta = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[437])))
	OX = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[438])))
	OY = m.Env.PyDict_SetItem(m, aa, OW, OX)
	a = m.M
	if OY < s9 {
		k = cR
		l = aa
		n = c
		o = d
		p = s9
		q = e
		goto b
	}
	tb = 0
	tc = m.G1
	OZ = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[454])))
	O0 = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[440])))
	O1 = m.Env.PyDict_SetItem(m, aa, OZ, O0)
	a = m.M
	if O1 < tb {
		k = cR
		l = aa
		n = c
		o = d
		p = tb
		q = e
		goto b
	}
	iq = 0
	td = m.G1
	O2 = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[316])))
	O3 = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[460])))
	O4 = m.Env.PyDict_SetItem(m, aa, O2, O3)
	a = m.M
	if O4 < iq {
		k = cR
		l = aa
		n = c
		o = d
		p = iq
		q = e
		goto b
	}
	fd = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[461])))
	O6 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[315])))
	O7 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[208])))
	O8 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[462])))
	ct = Fn10760(m, fd+890168, 2, O5, O6, O7, O8)
	a = m.M
	if ct == 0 {
		ad = cR
		ae = aa
		af = c
		ag = d
		ah = iq
		ai = e
		goto j
	}
	O9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+76)) = aa
	fe = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fe {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fe + 1
	if fe == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fe
	if fe != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ah:
	cS = Fn10768(m, ct)
	a = m.M
	if cS == 0 {
		te = 0
		x = 483
		y = c
		z = d
		A = te
		B = ct
		C = te
		D = e
		goto d
	}
	tf = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < tf {
		goto c0
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = tg
	if tg != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
c0:
	Pa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Pb = m.G9
	Pc = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(Pc)+uint32(_consts[463])))
	if Pa != Pb {
		goto ft
	}
	Pd = m.Env.PyDict_SetItem(m, c, th, cS)
	a = m.M
	ti = Pd
fu:
	tj = 0
	if tj <= ti {
		goto fv
	}
	bb = 483
	bc = cS
	bd = c
	be = d
	bf = tj
	bg = e
	goto o
ft:
	Pe = m.Env.PyObject_SetItem(m, c, th, cS)
	a = m.M
	ti = Pe
	goto fu
fv:
	tk = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < tk {
		goto c1
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = tl
	if tl != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
c1:
	bk = m.Env.PyDict_New(m)
	a = m.M
	if bk == 0 {
		s = 516
		t = c
		u = d
		v = 0
		w = e
		goto c
	}
	tm = 0
	ir = 516
	tn = m.G1
	Pf = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[454])))
	Pg = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[440])))
	Ph = m.Env.PyDict_SetItem(m, bk, Pf, Pg)
	a = m.M
	if Ph < tm {
		k = ir
		l = bk
		n = c
		o = d
		p = tm
		q = e
		goto b
	}
	to = 0
	tp = m.G1
	Pi = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[316])))
	Pj = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[366])))
	Pk = m.Env.PyDict_SetItem(m, bk, Pi, Pj)
	a = m.M
	if Pk < to {
		k = ir
		l = bk
		n = c
		o = d
		p = to
		q = e
		goto b
	}
	ff = m.G1
	tq = 0
	Pl = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[464])))
	Pm = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[315])))
	Pn = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[208])))
	Po = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[465])))
	bZ = Fn10760(m, ff+890184, tq, Pl, Pm, Pn, Po)
	a = m.M
	if bZ == tq {
		c1 = ir
		c2 = bk
		goto t
	}
	Pp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = bk
	fg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fg {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fg + 1
	if fg == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fg
	if fg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ai:
	Pq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Pr = m.G9
	Ps = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[466])))
	if Pq != Pr {
		goto fw
	}
	Pt = m.Env.PyDict_SetItem(m, c, tr, bZ)
	a = m.M
	ts = Pt
fx:
	tt = 0
	if tt <= ts {
		goto fy
	}
	x = 516
	y = c
	z = d
	A = tt
	B = bZ
	C = 0
	D = e
	goto d
B:
	y5 = 0
	Q = f3
	P = f4
	R = f5
	S = f6
	T = y5
	U = f7
	V = y5
	W = f8
	goto g
t:
	f3 = c1
	f4 = c2
	f5 = c
	f6 = d
	f7 = 0
	f8 = e
	goto B
fw:
	Pu = m.Env.PyObject_SetItem(m, c, tr, bZ)
	a = m.M
	ts = Pu
	goto fx
fy:
	tu = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < tu {
		goto c2
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = tv
	if tv != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
c2:
	gU = 533
	cu = m.Env.PyDict_New(m)
	a = m.M
	if cu == 0 {
		aj = gU
		ak = c
		al = d
		am = e
		goto i
	}
	tw = m.G1
	Pv = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[316])))
	Pw = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[400])))
	Px = m.Env.PyDict_SetItem(m, cu, Pv, Pw)
	a = m.M
	if Px < 0 {
		goto c3
	}
	fh = m.G1
	tx = 0
	Py = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[467])))
	Pz = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[315])))
	PA = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[208])))
	PB = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[468])))
	cT = Fn10760(m, fh+890200, tx, Py, Pz, PA, PB)
	a = m.M
	if cT == tx {
		goto c3
	}
	PC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+76)) = cu
	fi = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fi {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = fi + 1
	if fi == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = fi
	if fi != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aj:
	ty = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ty
	PD = m.G1
	PE = *(*int32)(unsafe.Add(a, uint32(PD)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cT
	cU = Fn10758(m, PE, b+52, -2147483647, ty)
	a = m.M
	tz = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < tz {
		goto c4
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = tA
	if tA != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
c4:
	if cU == 0 {
		aj = gU
		ak = c
		al = d
		am = e
		goto i
	}
	PF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	PG = m.G9
	PH = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[470])))
	if PF != PG {
		goto fz
	}
	PI = m.Env.PyDict_SetItem(m, c, tB, cU)
	a = m.M
	tC = PI
fA:
	if 0 <= tC {
		goto fB
	}
	tD = 0
	x = gU
	y = c
	z = d
	A = tD
	B = cU
	C = tD
	D = e
	goto d
c3:
	s = gU
	t = c
	u = d
	v = cu
	w = e
	goto c
fz:
	PJ = m.Env.PyObject_SetItem(m, c, tB, cU)
	a = m.M
	tC = PJ
	goto fA
fB:
	tE = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < tE {
		goto c5
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = tF
	if tF != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
c5:
	is = 537
	cv = m.Env.PyDict_New(m)
	a = m.M
	if cv == 0 {
		aj = is
		ak = c
		al = d
		am = e
		goto i
	}
	tG = m.G1
	PK = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[316])))
	PL = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[366])))
	PM = m.Env.PyDict_SetItem(m, cv, PK, PL)
	a = m.M
	if PM < 0 {
		goto c6
	}
	fj = m.G1
	tH = 0
	PN = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[471])))
	PO = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[315])))
	PP = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[208])))
	PQ = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[472])))
	b0 = Fn10760(m, fj+890216, tH, PN, PO, PP, PQ)
	a = m.M
	if b0 == tH {
		goto c6
	}
	PR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+76)) = cv
	fk = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fk {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = fk + 1
	if fk == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = fk
	if fk != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ak:
	PS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	PT = m.G9
	PU = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(PU)+uint32(_consts[473])))
	if PS != PT {
		goto fC
	}
	PV = m.Env.PyDict_SetItem(m, c, tI, b0)
	a = m.M
	tJ = PV
fD:
	if 0 <= tJ {
		goto fE
	}
	tK = 0
	x = is
	y = c
	z = d
	A = tK
	B = tK
	C = b0
	D = e
	goto d
c6:
	y4 = 0
	x = is
	y = c
	z = d
	A = y4
	B = cv
	C = y4
	D = e
	goto d
fC:
	PW = m.Env.PyObject_SetItem(m, c, tI, b0)
	a = m.M
	tJ = PW
	goto fD
fE:
	tL = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < tL {
		goto c7
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = tM
	if tM != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
c7:
	it = 557
	cw = m.Env.PyDict_New(m)
	a = m.M
	if cw == 0 {
		aj = it
		ak = c
		al = d
		am = e
		goto i
	}
	tN = m.G1
	PX = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[316])))
	PY = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[366])))
	PZ = m.Env.PyDict_SetItem(m, cw, PX, PY)
	a = m.M
	if PZ < 0 {
		goto c8
	}
	fl = m.G1
	tO = 0
	P0 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[474])))
	P1 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[315])))
	P2 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[208])))
	P3 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[475])))
	b1 = Fn10760(m, fl+890232, tO, P0, P1, P2, P3)
	a = m.M
	if b1 == tO {
		goto c8
	}
	P4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+76)) = cw
	fm = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fm {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fm + 1
	if fm == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fm
	if fm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
al:
	P5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P6 = m.G9
	P7 = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(P7)+uint32(_consts[476])))
	if P5 != P6 {
		goto fF
	}
	P8 = m.Env.PyDict_SetItem(m, c, tP, b1)
	a = m.M
	tQ = P8
fG:
	if 0 <= tQ {
		goto fH
	}
	tR = 0
	x = it
	y = c
	z = d
	A = tR
	B = b1
	C = tR
	D = e
	goto d
c8:
	y3 = 0
	x = it
	y = c
	z = d
	A = y3
	B = y3
	C = cw
	D = e
	goto d
fF:
	P9 = m.Env.PyObject_SetItem(m, c, tP, b1)
	a = m.M
	tQ = P9
	goto fG
fH:
	tS = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < tS {
		goto c9
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = tT
	if tT != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
c9:
	iu = 581
	cx = m.Env.PyDict_New(m)
	a = m.M
	if cx == 0 {
		aj = iu
		ak = c
		al = d
		am = e
		goto i
	}
	tU = m.G1
	Qa = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[316])))
	Qb = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[366])))
	Qc = m.Env.PyDict_SetItem(m, cx, Qa, Qb)
	a = m.M
	if Qc < 0 {
		goto da
	}
	fn = m.G1
	tV = 0
	Qd = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[477])))
	Qe = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[315])))
	Qf = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[208])))
	Qg = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[478])))
	b2 = Fn10760(m, fn+890248, tV, Qd, Qe, Qf, Qg)
	a = m.M
	if b2 == tV {
		goto da
	}
	Qh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+76)) = cx
	fo = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fo {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fo + 1
	if fo == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fo
	if fo != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
am:
	Qi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Qj = m.G9
	Qk = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(Qk)+uint32(_consts[479])))
	if Qi != Qj {
		goto fI
	}
	Ql = m.Env.PyDict_SetItem(m, c, tW, b2)
	a = m.M
	tX = Ql
fJ:
	if 0 <= tX {
		goto fK
	}
	tY = 0
	x = iu
	y = c
	z = d
	A = tY
	B = tY
	C = b2
	D = e
	goto d
da:
	y2 = 0
	x = iu
	y = c
	z = d
	A = y2
	B = cx
	C = y2
	D = e
	goto d
fI:
	Qm = m.Env.PyObject_SetItem(m, c, tW, b2)
	a = m.M
	tX = Qm
	goto fJ
fK:
	tZ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < tZ {
		goto db
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = t0
	if t0 != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
db:
	iv = 758
	cy = m.Env.PyDict_New(m)
	a = m.M
	if cy == 0 {
		aj = iv
		ak = c
		al = d
		am = e
		goto i
	}
	t1 = m.G1
	Qn = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[316])))
	Qo = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[366])))
	Qp = m.Env.PyDict_SetItem(m, cy, Qn, Qo)
	a = m.M
	if Qp < 0 {
		goto dc
	}
	fp = m.G1
	t2 = 0
	Qq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[480])))
	Qr = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[315])))
	Qs = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[208])))
	Qt = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[481])))
	b3 = Fn10760(m, fp+890264, t2, Qq, Qr, Qs, Qt)
	a = m.M
	if b3 == t2 {
		goto dc
	}
	Qu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+76)) = cy
	fq = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fq {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fq + 1
	if fq == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fq
	if fq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
an:
	Qv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Qw = m.G9
	Qx = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(Qx)+uint32(_consts[482])))
	if Qv != Qw {
		goto fL
	}
	Qy = m.Env.PyDict_SetItem(m, c, t3, b3)
	a = m.M
	t4 = Qy
fM:
	if 0 <= t4 {
		goto fN
	}
	t5 = 0
	x = iv
	y = c
	z = d
	A = t5
	B = b3
	C = t5
	D = e
	goto d
dc:
	y1 = 0
	x = iv
	y = c
	z = d
	A = y1
	B = y1
	C = cy
	D = e
	goto d
fL:
	Qz = m.Env.PyObject_SetItem(m, c, t3, b3)
	a = m.M
	t4 = Qz
	goto fM
fN:
	t6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < t6 {
		goto dd
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = t7
	if t7 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
dd:
	iw = 786
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		aj = iw
		ak = c
		al = d
		am = e
		goto i
	}
	QA = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(QA)+uint32(_consts[483])))
	QC = m.G21
	QD = m.Env.PyDict_SetItem(m, bC, QB, QC)
	a = m.M
	if QD < 0 {
		goto de
	}
	a7 = m.Env.PyDict_New(m)
	a = m.M
	if a7 == 0 {
		goto de
	}
	t8 = m.G1
	QE = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[435])))
	QF = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[436])))
	QG = m.Env.PyDict_SetItem(m, a7, QE, QF)
	a = m.M
	if QG < 0 {
		goto C
	}
	t9 = m.G1
	QH = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[434])))
	QI = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[317])))
	QJ = m.Env.PyDict_SetItem(m, a7, QH, QI)
	a = m.M
	if QJ < 0 {
		goto C
	}
	ua = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[483])))
	QL = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[400])))
	QM = m.Env.PyDict_SetItem(m, a7, QK, QL)
	a = m.M
	if QM < 0 {
		goto C
	}
	ub = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[316])))
	QO = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[460])))
	QP = m.Env.PyDict_SetItem(m, a7, QN, QO)
	a = m.M
	if QP < 0 {
		goto C
	}
	fr = m.G1
	uc = 0
	QQ = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[484])))
	QR = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[315])))
	QS = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[208])))
	QT = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[485])))
	bD = Fn10760(m, fr+890280, uc, QQ, QR, QS, QT)
	a = m.M
	if bD == uc {
		goto C
	}
	QU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+68)) = bC
	ud = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ud {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ud + 1
fO:
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = a7
	ue = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ue {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ue + 1
fP:
	uf = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < uf {
		goto df
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ug
	if ug != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
df:
	uh = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < uh {
		goto dg
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ui
	if ui != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dg:
	QV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	QW = m.G9
	QX = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(QX)+uint32(_consts[486])))
	if QV != QW {
		goto fQ
	}
	QY = m.Env.PyDict_SetItem(m, c, uj, bD)
	a = m.M
	uk = QY
fR:
	ul = 0
	if ul <= uk {
		goto fS
	}
	bb = 786
	bc = bD
	bd = c
	be = d
	bf = ul
	bg = e
	goto o
de:
	y0 = 0
	x = iw
	y = c
	z = d
	A = y0
	B = bC
	C = y0
	D = e
	goto d
C:
	x = iw
	y = c
	z = d
	A = 0
	B = bC
	C = a7
	D = e
	goto d
fQ:
	QZ = m.Env.PyObject_SetItem(m, c, uj, bD)
	a = m.M
	uk = QZ
	goto fR
fS:
	um = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < um {
		goto dh
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = un
	if un != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
dh:
	b4 = m.Env.PyDict_New(m)
	a = m.M
	if b4 == 0 {
		s = 814
		t = c
		u = d
		v = 0
		w = e
		goto c
	}
	uo = 0
	up = 814
	uq = m.G1
	Q0 = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[316])))
	Q1 = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[366])))
	Q2 = m.Env.PyDict_SetItem(m, b4, Q0, Q1)
	a = m.M
	if Q2 < uo {
		k = up
		l = b4
		n = c
		o = d
		p = uo
		q = e
		goto b
	}
	fs = m.G1
	ur = 0
	Q3 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[487])))
	Q4 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[315])))
	Q5 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[208])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[488])))
	b5 = Fn10760(m, fs+890296, ur, Q3, Q4, Q5, Q6)
	a = m.M
	if b5 == ur {
		c1 = up
		c2 = b4
		goto t
	}
	Q7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+76)) = b4
	ft = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ft {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = ft + 1
	if ft == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = ft
	if ft != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ao:
	Q8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q9 = m.G9
	Ra = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(Ra)+uint32(_consts[489])))
	if Q8 != Q9 {
		goto fT
	}
	Rb = m.Env.PyDict_SetItem(m, c, us, b5)
	a = m.M
	ut = Rb
fU:
	uu = 0
	if uu <= ut {
		goto fV
	}
	x = 814
	y = c
	z = d
	A = uu
	B = 0
	C = b5
	D = e
	goto d
fT:
	Rc = m.Env.PyObject_SetItem(m, c, us, b5)
	a = m.M
	ut = Rc
	goto fU
fV:
	uv = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < uv {
		goto di
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = uw
	if uw != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
di:
	ux = 850
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl == 0 {
		aj = ux
		ak = c
		al = d
		am = e
		goto i
	}
	Rd = m.G1
	Re = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[490])))
	Rf = m.G5
	Rg = m.Env.PyDict_SetItem(m, bl, Re, Rf)
	a = m.M
	if Rg < 0 {
		goto dj
	}
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ == 0 {
		goto dj
	}
	uy = 0
	uz = 850
	uA = m.G1
	Rh = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[491])))
	Ri = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[249])))
	Rj = m.Env.PyDict_SetItem(m, aQ, Rh, Ri)
	a = m.M
	if Rj < uy {
		f2 = uy
		goto D
	}
	uB = 0
	uC = m.G1
	Rk = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[492])))
	Rl = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[380])))
	Rm = m.Env.PyDict_SetItem(m, aQ, Rk, Rl)
	a = m.M
	if Rm < uB {
		f2 = uB
		goto D
	}
	uD = 0
	uE = m.G1
	Rn = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[493])))
	Ro = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[494])))
	Rp = m.Env.PyDict_SetItem(m, aQ, Rn, Ro)
	a = m.M
	if Rp < uD {
		f2 = uD
		goto D
	}
	uF = 0
	uG = m.G1
	Rq = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[490])))
	Rr = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[495])))
	Rs = m.Env.PyDict_SetItem(m, aQ, Rq, Rr)
	a = m.M
	if Rs < uF {
		f2 = uF
		goto D
	}
	uH = 0
	uI = m.G1
	Rt = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[316])))
	Ru = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[496])))
	Rv = m.Env.PyDict_SetItem(m, aQ, Rt, Ru)
	a = m.M
	if Rv < uH {
		f2 = uH
		goto D
	}
	uJ = 0
	fu = m.G1
	Rw = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[497])))
	Rx = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[315])))
	Ry = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[208])))
	Rz = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[498])))
	bE = Fn10760(m, fu+890312, uJ, Rw, Rx, Ry, Rz)
	a = m.M
	if bE != 0 {
		goto fW
	}
	Q = uz
	P = aQ
	R = c
	S = d
	T = uJ
	U = 0
	V = bl
	W = e
	goto g
dj:
	yZ = 0
	x = ux
	y = c
	z = d
	A = yZ
	B = yZ
	C = bl
	D = e
	goto d
D:
	Q = uz
	P = aQ
	R = c
	S = d
	T = f2
	U = 0
	V = bl
	W = e
	goto g
fW:
	RA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+68)) = bl
	uK = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < uK {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = uK + 1
fX:
	*(*int32)(unsafe.Add(a, uint32(bE)+76)) = aQ
	uL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < uL {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = uL + 1
fY:
	uM = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < uM {
		goto dk
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = uN
	if uN != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
dk:
	uO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < uO {
		goto dl
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = uP
	if uP != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
dl:
	RB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	RC = m.G9
	RD = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[499])))
	if RB != RC {
		goto fZ
	}
	RE = m.Env.PyDict_SetItem(m, c, uQ, bE)
	a = m.M
	uR = RE
f0:
	uS = 0
	if uS <= uR {
		goto f1
	}
	x = 850
	y = c
	z = d
	A = uS
	B = bE
	C = 0
	D = e
	goto d
fZ:
	RF = m.Env.PyObject_SetItem(m, c, uQ, bE)
	a = m.M
	uR = RF
	goto f0
f1:
	uT = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < uT {
		goto dm
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = uU
	if uU != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
dm:
	uV = 898
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 == 0 {
		aj = uV
		ak = c
		al = d
		am = e
		goto i
	}
	uW = m.G1
	RG = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[491])))
	RH = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[249])))
	RI = m.Env.PyDict_SetItem(m, a8, RG, RH)
	a = m.M
	if RI < 0 {
		goto w
	}
	uX = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[492])))
	RK = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[380])))
	RL = m.Env.PyDict_SetItem(m, a8, RJ, RK)
	a = m.M
	if RL < 0 {
		goto w
	}
	uY = m.G1
	RM = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[493])))
	RN = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[494])))
	RO = m.Env.PyDict_SetItem(m, a8, RM, RN)
	a = m.M
	if RO < 0 {
		goto w
	}
	uZ = m.G1
	RP = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[490])))
	RQ = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[495])))
	RR = m.Env.PyDict_SetItem(m, a8, RP, RQ)
	a = m.M
	if RR < 0 {
		goto w
	}
	u0 = m.G1
	RS = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[316])))
	RT = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[496])))
	RU = m.Env.PyDict_SetItem(m, a8, RS, RT)
	a = m.M
	if RU < 0 {
		goto w
	}
	fv = m.G1
	u1 = 0
	RV = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[500])))
	RW = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[315])))
	RX = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[208])))
	RY = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[501])))
	b6 = Fn10760(m, fv+890328, u1, RV, RW, RX, RY)
	a = m.M
	if b6 == u1 {
		goto w
	}
	RZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+76)) = a8
	fw = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fw + 1
	if fw == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fw
	if fw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ap:
	R0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R1 = m.G9
	R2 = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(R2)+uint32(_consts[502])))
	if R0 != R1 {
		goto f2
	}
	R3 = m.Env.PyDict_SetItem(m, c, u2, b6)
	a = m.M
	u3 = R3
f3:
	u4 = 0
	if u4 <= u3 {
		goto f4
	}
	bb = 898
	bc = b6
	bd = c
	be = d
	bf = u4
	bg = e
	goto o
w:
	yY = 0
	x = uV
	y = c
	z = d
	A = yY
	B = a8
	C = yY
	D = e
	goto d
f2:
	R4 = m.Env.PyObject_SetItem(m, c, u2, b6)
	a = m.M
	u3 = R4
	goto f3
f4:
	u5 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < u5 {
		goto dn
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = u6
	if u6 != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
dn:
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		s = 955
		t = c
		u = d
		v = 0
		w = e
		goto c
	}
	u7 = 0
	ep = 955
	u8 = m.G1
	R5 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[491])))
	R6 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[249])))
	R7 = m.Env.PyDict_SetItem(m, ar, R5, R6)
	a = m.M
	if R7 < u7 {
		k = ep
		l = ar
		n = c
		o = d
		p = u7
		q = e
		goto b
	}
	u9 = 0
	va = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[492])))
	R9 = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[380])))
	Sa = m.Env.PyDict_SetItem(m, ar, R8, R9)
	a = m.M
	if Sa < u9 {
		k = ep
		l = ar
		n = c
		o = d
		p = u9
		q = e
		goto b
	}
	vb = 0
	vc = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[493])))
	Sc = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[494])))
	Sd = m.Env.PyDict_SetItem(m, ar, Sb, Sc)
	a = m.M
	if Sd < vb {
		k = ep
		l = ar
		n = c
		o = d
		p = vb
		q = e
		goto b
	}
	vd = 0
	ve = m.G1
	Se = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[490])))
	Sf = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[495])))
	Sg = m.Env.PyDict_SetItem(m, ar, Se, Sf)
	a = m.M
	if Sg < vd {
		k = ep
		l = ar
		n = c
		o = d
		p = vd
		q = e
		goto b
	}
	vf = 0
	vg = m.G1
	Sh = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[316])))
	Si = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[496])))
	Sj = m.Env.PyDict_SetItem(m, ar, Sh, Si)
	a = m.M
	if Sj < vf {
		k = ep
		l = ar
		n = c
		o = d
		p = vf
		q = e
		goto b
	}
	fx = m.G1
	vh = 0
	Sk = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[503])))
	Sl = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[315])))
	Sm = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[208])))
	Sn = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[504])))
	b7 = Fn10760(m, fx+890344, vh, Sk, Sl, Sm, Sn)
	a = m.M
	if b7 == vh {
		c1 = ep
		c2 = ar
		goto t
	}
	So = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+76)) = ar
	fy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fy {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fy + 1
	if fy == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fy
	if fy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aq:
	Sp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Sq = m.G9
	Sr = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(Sr)+uint32(_consts[505])))
	if Sp != Sq {
		goto f5
	}
	Ss = m.Env.PyDict_SetItem(m, c, vi, b7)
	a = m.M
	vj = Ss
f6:
	vk = 0
	if vk <= vj {
		goto f7
	}
	x = 955
	y = c
	z = d
	A = vk
	B = b7
	C = 0
	D = e
	goto d
f5:
	St = m.Env.PyObject_SetItem(m, c, vi, b7)
	a = m.M
	vj = St
	goto f6
f7:
	vl = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < vl {
		goto do
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = vm
	if vm != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
do:
	vn = 970
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		aj = vn
		ak = c
		al = d
		am = e
		goto i
	}
	vo = m.G1
	Su = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[491])))
	Sv = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[249])))
	Sw = m.Env.PyDict_SetItem(m, a9, Su, Sv)
	a = m.M
	if Sw < 0 {
		goto x
	}
	vp = m.G1
	Sx = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[492])))
	Sy = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[380])))
	Sz = m.Env.PyDict_SetItem(m, a9, Sx, Sy)
	a = m.M
	if Sz < 0 {
		goto x
	}
	vq = m.G1
	SA = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[493])))
	SB = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[494])))
	SC = m.Env.PyDict_SetItem(m, a9, SA, SB)
	a = m.M
	if SC < 0 {
		goto x
	}
	vr = m.G1
	SD = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[490])))
	SE = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[495])))
	SF = m.Env.PyDict_SetItem(m, a9, SD, SE)
	a = m.M
	if SF < 0 {
		goto x
	}
	vs = m.G1
	SG = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[316])))
	SH = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[496])))
	SI = m.Env.PyDict_SetItem(m, a9, SG, SH)
	a = m.M
	if SI < 0 {
		goto x
	}
	fz = m.G1
	vt = 0
	SJ = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[506])))
	SK = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[315])))
	SL = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[208])))
	SM = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[507])))
	b8 = Fn10760(m, fz+890360, vt, SJ, SK, SL, SM)
	a = m.M
	if b8 == vt {
		goto x
	}
	SN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+76)) = a9
	fA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fA {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fA + 1
	if fA == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fA
	if fA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ar:
	SO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	SP = m.G9
	SQ = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(SQ)+uint32(_consts[508])))
	if SO != SP {
		goto f8
	}
	SR = m.Env.PyDict_SetItem(m, c, vu, b8)
	a = m.M
	vv = SR
f9:
	vw = 0
	if vw <= vv {
		goto ga
	}
	bb = 970
	bc = b8
	bd = c
	be = d
	bf = vw
	bg = e
	goto o
x:
	yX = 0
	x = vn
	y = c
	z = d
	A = yX
	B = a9
	C = yX
	D = e
	goto d
f8:
	SS = m.Env.PyObject_SetItem(m, c, vu, b8)
	a = m.M
	vv = SS
	goto f9
ga:
	vx = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < vx {
		goto dp
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = vy
	if vy != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
dp:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		s = 1000
		t = c
		u = d
		v = 0
		w = e
		goto c
	}
	vz = 0
	eq = 1000
	vA = m.G1
	ST = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[491])))
	SU = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[249])))
	SV = m.Env.PyDict_SetItem(m, as, ST, SU)
	a = m.M
	if SV < vz {
		k = eq
		l = as
		n = c
		o = d
		p = vz
		q = e
		goto b
	}
	vB = 0
	vC = m.G1
	SW = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[492])))
	SX = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[380])))
	SY = m.Env.PyDict_SetItem(m, as, SW, SX)
	a = m.M
	if SY < vB {
		k = eq
		l = as
		n = c
		o = d
		p = vB
		q = e
		goto b
	}
	vD = 0
	vE = m.G1
	SZ = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[493])))
	S0 = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[494])))
	S1 = m.Env.PyDict_SetItem(m, as, SZ, S0)
	a = m.M
	if S1 < vD {
		k = eq
		l = as
		n = c
		o = d
		p = vD
		q = e
		goto b
	}
	vF = 0
	vG = m.G1
	S2 = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[490])))
	S3 = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[495])))
	S4 = m.Env.PyDict_SetItem(m, as, S2, S3)
	a = m.M
	if S4 < vF {
		k = eq
		l = as
		n = c
		o = d
		p = vF
		q = e
		goto b
	}
	vH = 0
	vI = m.G1
	S5 = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[316])))
	S6 = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[496])))
	S7 = m.Env.PyDict_SetItem(m, as, S5, S6)
	a = m.M
	if S7 < vH {
		k = eq
		l = as
		n = c
		o = d
		p = vH
		q = e
		goto b
	}
	fB = m.G1
	vJ = 0
	S8 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[509])))
	S9 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[315])))
	Ta = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[208])))
	Tb = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[510])))
	b9 = Fn10760(m, fB+890376, vJ, S8, S9, Ta, Tb)
	a = m.M
	if b9 == vJ {
		c1 = eq
		c2 = as
		goto t
	}
	Tc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+76)) = as
	fC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = fC + 1
	if fC == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = fC
	if fC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
as:
	Td = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Te = m.G9
	Tf = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(Tf)+uint32(_consts[511])))
	if Td != Te {
		goto gb
	}
	Tg = m.Env.PyDict_SetItem(m, c, vK, b9)
	a = m.M
	vL = Tg
gc:
	vM = 0
	if vM <= vL {
		goto gd
	}
	x = 1000
	y = c
	z = d
	A = vM
	B = b9
	C = 0
	D = e
	goto d
gb:
	Th = m.Env.PyObject_SetItem(m, c, vK, b9)
	a = m.M
	vL = Th
	goto gc
gd:
	vN = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < vN {
		goto dq
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = vO
	if vO != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
dq:
	vP = 1035
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		aj = vP
		ak = c
		al = d
		am = e
		goto i
	}
	vQ = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[512])))
	Tj = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[313])))
	Tk = m.Env.PyDict_SetItem(m, bF, Ti, Tj)
	a = m.M
	if Tk < 0 {
		goto J
	}
	vR = m.G1
	Tl = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[513])))
	Tm = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[514])))
	Tn = m.Env.PyDict_SetItem(m, bF, Tl, Tm)
	a = m.M
	if Tn < 0 {
		goto J
	}
	vS = m.G1
	To = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[316])))
	Tp = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[515])))
	Tq = m.Env.PyDict_SetItem(m, bF, To, Tp)
	a = m.M
	if Tq < 0 {
		goto J
	}
	fD = m.G1
	vT = 0
	Tr = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[516])))
	Ts = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[315])))
	Tt = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[208])))
	Tu = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[517])))
	ca = Fn10760(m, fD+890392, vT, Tr, Ts, Tt, Tu)
	a = m.M
	if ca == vT {
		goto J
	}
	Tv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+76)) = bF
	fE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fE {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fE + 1
	if fE == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fE
	if fE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
at:
	Tw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Tx = m.G9
	Ty = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(Ty)+uint32(_consts[518])))
	if Tw != Tx {
		goto ge
	}
	Tz = m.Env.PyDict_SetItem(m, c, vU, ca)
	a = m.M
	vV = Tz
gf:
	vW = 0
	if vW <= vV {
		goto gg
	}
	bb = 1035
	bc = ca
	bd = c
	be = d
	bf = vW
	bg = e
	goto o
J:
	yW = 0
	x = vP
	y = c
	z = d
	A = yW
	B = bF
	C = yW
	D = e
	goto d
ge:
	TA = m.Env.PyObject_SetItem(m, c, vU, ca)
	a = m.M
	vV = TA
	goto gf
gg:
	vX = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < vX {
		goto dr
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = vY
	if vY != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
dr:
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		s = 1053
		t = c
		u = d
		v = 0
		w = e
		goto c
	}
	vZ = 0
	er = 1053
	v0 = m.G1
	TB = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[491])))
	TC = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[249])))
	TD = m.Env.PyDict_SetItem(m, at, TB, TC)
	a = m.M
	if TD < vZ {
		k = er
		l = at
		n = c
		o = d
		p = vZ
		q = e
		goto b
	}
	v1 = 0
	v2 = m.G1
	TE = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[492])))
	TF = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[380])))
	TG = m.Env.PyDict_SetItem(m, at, TE, TF)
	a = m.M
	if TG < v1 {
		k = er
		l = at
		n = c
		o = d
		p = v1
		q = e
		goto b
	}
	v3 = 0
	v4 = m.G1
	TH = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[493])))
	TI = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[494])))
	TJ = m.Env.PyDict_SetItem(m, at, TH, TI)
	a = m.M
	if TJ < v3 {
		k = er
		l = at
		n = c
		o = d
		p = v3
		q = e
		goto b
	}
	v5 = 0
	v6 = m.G1
	TK = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[490])))
	TL = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[495])))
	TM = m.Env.PyDict_SetItem(m, at, TK, TL)
	a = m.M
	if TM < v5 {
		k = er
		l = at
		n = c
		o = d
		p = v5
		q = e
		goto b
	}
	v7 = 0
	v8 = m.G1
	TN = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[316])))
	TO = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[496])))
	TP = m.Env.PyDict_SetItem(m, at, TN, TO)
	a = m.M
	if TP < v7 {
		ad = er
		ae = at
		af = c
		ag = d
		ah = v7
		ai = e
		goto j
	}
	fF = m.G1
	v9 = 0
	TQ = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[519])))
	TR = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[315])))
	TS = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[208])))
	TT = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[520])))
	cb = Fn10760(m, fF+890408, v9, TQ, TR, TS, TT)
	a = m.M
	if cb == v9 {
		c1 = er
		c2 = at
		goto t
	}
	TU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+76)) = at
	fG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fG {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fG + 1
	if fG == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fG
	if fG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
au:
	TV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	TW = m.G9
	TX = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(TX)+uint32(_consts[521])))
	if TV != TW {
		goto gh
	}
	TY = m.Env.PyDict_SetItem(m, c, wa, cb)
	a = m.M
	wb = TY
gi:
	wc = 0
	if wc <= wb {
		goto gj
	}
	x = 1053
	y = c
	z = d
	A = wc
	B = cb
	C = 0
	D = e
	goto d
gh:
	TZ = m.Env.PyObject_SetItem(m, c, wa, cb)
	a = m.M
	wb = TZ
	goto gi
gj:
	wd = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < wd {
		goto ds
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = we
	if we != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ds:
	wf = 1100
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba == 0 {
		aj = wf
		ak = c
		al = d
		am = e
		goto i
	}
	wg = m.G1
	T0 = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[491])))
	T1 = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[249])))
	T2 = m.Env.PyDict_SetItem(m, ba, T0, T1)
	a = m.M
	if T2 < 0 {
		goto y
	}
	wh = m.G1
	T3 = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[492])))
	T4 = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[380])))
	T5 = m.Env.PyDict_SetItem(m, ba, T3, T4)
	a = m.M
	if T5 < 0 {
		goto y
	}
	wi = m.G1
	T6 = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[493])))
	T7 = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[494])))
	T8 = m.Env.PyDict_SetItem(m, ba, T6, T7)
	a = m.M
	if T8 < 0 {
		goto y
	}
	wj = m.G1
	T9 = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[490])))
	Ua = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[495])))
	Ub = m.Env.PyDict_SetItem(m, ba, T9, Ua)
	a = m.M
	if Ub < 0 {
		goto y
	}
	wk = m.G1
	Uc = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[316])))
	Ud = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[496])))
	Ue = m.Env.PyDict_SetItem(m, ba, Uc, Ud)
	a = m.M
	if Ue < 0 {
		goto y
	}
	fH = m.G1
	wl = 0
	Uf = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[522])))
	Ug = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[315])))
	Uh = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[208])))
	Ui = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[523])))
	cc = Fn10760(m, fH+890424, wl, Uf, Ug, Uh, Ui)
	a = m.M
	if cc == wl {
		goto y
	}
	Uj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+76)) = ba
	fI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fI {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fI + 1
	if fI == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fI
	if fI != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
av:
	Uk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ul = m.G9
	Um = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(Um)+uint32(_consts[524])))
	if Uk != Ul {
		goto gk
	}
	Un = m.Env.PyDict_SetItem(m, c, wm, cc)
	a = m.M
	wn = Un
gl:
	wo = 0
	if wo <= wn {
		goto gm
	}
	bb = 1100
	bc = cc
	bd = c
	be = d
	bf = wo
	bg = e
	goto o
y:
	yV = 0
	x = wf
	y = c
	z = d
	A = yV
	B = ba
	C = yV
	D = e
	goto d
gk:
	Uo = m.Env.PyObject_SetItem(m, c, wm, cc)
	a = m.M
	wn = Uo
	goto gl
gm:
	wp = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < wp {
		goto dt
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = wq
	if wq != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
dt:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		s = 1149
		t = c
		u = d
		v = 0
		w = e
		goto c
	}
	wr = 0
	cV = 1149
	ws = m.G1
	Up = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[491])))
	Uq = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[249])))
	Ur = m.Env.PyDict_SetItem(m, ab, Up, Uq)
	a = m.M
	if Ur < wr {
		ad = cV
		ae = ab
		af = c
		ag = d
		ah = wr
		ai = e
		goto j
	}
	wt = 0
	wu = m.G1
	Us = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[492])))
	Ut = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[380])))
	Uu = m.Env.PyDict_SetItem(m, ab, Us, Ut)
	a = m.M
	if Uu < wt {
		ad = cV
		ae = ab
		af = c
		ag = d
		ah = wt
		ai = e
		goto j
	}
	wv = 0
	ww = m.G1
	Uv = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[493])))
	Uw = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[494])))
	Ux = m.Env.PyDict_SetItem(m, ab, Uv, Uw)
	a = m.M
	if Ux < wv {
		ad = cV
		ae = ab
		af = c
		ag = d
		ah = wv
		ai = e
		goto j
	}
	wx = 0
	wy = m.G1
	Uy = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[490])))
	Uz = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[495])))
	UA = m.Env.PyDict_SetItem(m, ab, Uy, Uz)
	a = m.M
	if UA < wx {
		ad = cV
		ae = ab
		af = c
		ag = d
		ah = wx
		ai = e
		goto j
	}
	wz = 0
	wA = m.G1
	UB = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[525])))
	UC = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[526])))
	UD = m.Env.PyDict_SetItem(m, ab, UB, UC)
	a = m.M
	if UD < wz {
		ad = cV
		ae = ab
		af = c
		ag = d
		ah = wz
		ai = e
		goto j
	}
	wB = 0
	wC = m.G1
	UE = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[316])))
	UF = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[496])))
	UG = m.Env.PyDict_SetItem(m, ab, UE, UF)
	a = m.M
	if UG < wB {
		ad = cV
		ae = ab
		af = c
		ag = d
		ah = wB
		ai = e
		goto j
	}
	fJ = m.G1
	wD = 0
	UH = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[527])))
	UI = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[315])))
	UJ = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[208])))
	UK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[528])))
	cd = Fn10760(m, fJ+890440, wD, UH, UI, UJ, UK)
	a = m.M
	if cd == wD {
		c1 = cV
		c2 = ab
		goto t
	}
	UL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+76)) = ab
	fK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fK {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = fK + 1
	if fK == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = fK
	if fK != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aw:
	UM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	UN = m.G9
	UO = m.G1
	wE = *(*int32)(unsafe.Add(a, uint32(UO)+uint32(_consts[529])))
	if UM != UN {
		goto gn
	}
	UP = m.Env.PyDict_SetItem(m, c, wE, cd)
	a = m.M
	wF = UP
gp:
	wG = 0
	if wG <= wF {
		goto gq
	}
	x = 1149
	y = c
	z = d
	A = wG
	B = cd
	C = 0
	D = e
	goto d
gn:
	UQ = m.Env.PyObject_SetItem(m, c, wE, cd)
	a = m.M
	wF = UQ
	goto gp
gq:
	wH = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < wH {
		goto du
	}
	wI = wH + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = wI
	if wI != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
du:
	wJ = 1159
	cz = m.Env.PyDict_New(m)
	a = m.M
	if cz == 0 {
		aj = wJ
		ak = c
		al = d
		am = e
		goto i
	}
	wK = m.G1
	UR = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[316])))
	US = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[400])))
	UT = m.Env.PyDict_SetItem(m, cz, UR, US)
	a = m.M
	if UT < 0 {
		goto dv
	}
	fL = m.G1
	wL = 0
	UU = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[530])))
	UV = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[315])))
	UW = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[208])))
	UX = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[531])))
	ce = Fn10760(m, fL+890456, wL, UU, UV, UW, UX)
	a = m.M
	if ce == wL {
		goto dv
	}
	UY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+76)) = cz
	fM = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fM {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fM + 1
	if fM == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fM
	if fM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ax:
	UZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U0 = m.G9
	U1 = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(U1)+uint32(_consts[532])))
	if UZ != U0 {
		goto gr
	}
	U2 = m.Env.PyDict_SetItem(m, c, wM, ce)
	a = m.M
	wN = U2
gs:
	wO = 0
	if wO <= wN {
		goto gt
	}
	bb = 1159
	bc = ce
	bd = c
	be = d
	bf = wO
	bg = e
	goto o
dv:
	yU = 0
	x = wJ
	y = c
	z = d
	A = yU
	B = cz
	C = yU
	D = e
	goto d
gr:
	U3 = m.Env.PyObject_SetItem(m, c, wM, ce)
	a = m.M
	wN = U3
	goto gs
gt:
	wP = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < wP {
		goto dw
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = wQ
	if wQ != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
dw:
	cf = m.Env.PyDict_New(m)
	a = m.M
	if cf == 0 {
		s = 1171
		t = c
		u = d
		v = 0
		w = e
		goto c
	}
	wR = 0
	wS = 1171
	wT = m.G1
	U4 = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[316])))
	U5 = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[296])))
	U6 = m.Env.PyDict_SetItem(m, cf, U4, U5)
	a = m.M
	if U6 < wR {
		ad = wS
		ae = cf
		af = c
		ag = d
		ah = wR
		ai = e
		goto j
	}
	fN = m.G1
	wU = 0
	U7 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[533])))
	U8 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[315])))
	U9 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[208])))
	Va = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[534])))
	cg = Fn10760(m, fN+890472, wU, U7, U8, U9, Va)
	a = m.M
	if cg == wU {
		c1 = wS
		c2 = cf
		goto t
	}
	Vb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+76)) = cf
	fO = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fO {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fO + 1
	if fO == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fO
	if fO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ay:
	Vc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Vd = m.G9
	Ve = m.G1
	wV = *(*int32)(unsafe.Add(a, uint32(Ve)+uint32(_consts[535])))
	if Vc != Vd {
		goto gu
	}
	Vf = m.Env.PyDict_SetItem(m, c, wV, cg)
	a = m.M
	wW = Vf
gv:
	wX = 0
	if wX <= wW {
		goto gw
	}
	x = 1171
	y = c
	z = d
	A = wX
	B = cg
	C = 0
	D = e
	goto d
gu:
	Vg = m.Env.PyObject_SetItem(m, c, wV, cg)
	a = m.M
	wW = Vg
	goto gv
gw:
	wY = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < wY {
		goto dx
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = wZ
	if wZ != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
dx:
	w0 = 1190
	cA = m.Env.PyDict_New(m)
	a = m.M
	if cA == 0 {
		aj = w0
		ak = c
		al = d
		am = e
		goto i
	}
	w1 = m.G1
	Vh = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[316])))
	Vi = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[371])))
	Vj = m.Env.PyDict_SetItem(m, cA, Vh, Vi)
	a = m.M
	if Vj < 0 {
		goto dy
	}
	fP = m.G1
	w2 = 0
	Vk = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[536])))
	Vl = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[315])))
	Vm = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[208])))
	Vn = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[537])))
	ch = Fn10760(m, fP+890488, w2, Vk, Vl, Vm, Vn)
	a = m.M
	if ch == w2 {
		goto dy
	}
	Vo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+76)) = cA
	fQ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = fQ + 1
	if fQ == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = fQ
	if fQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
az:
	Vp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Vq = m.G9
	Vr = m.G1
	w3 = *(*int32)(unsafe.Add(a, uint32(Vr)+uint32(_consts[374])))
	if Vp != Vq {
		goto gx
	}
	Vs = m.Env.PyDict_SetItem(m, c, w3, ch)
	a = m.M
	w4 = Vs
gy:
	w5 = 0
	if w5 <= w4 {
		goto gz
	}
	bb = 1190
	bc = ch
	bd = c
	be = d
	bf = w5
	bg = e
	goto o
dy:
	yT = 0
	x = w0
	y = c
	z = d
	A = yT
	B = cA
	C = yT
	D = e
	goto d
gx:
	Vt = m.Env.PyObject_SetItem(m, c, w3, ch)
	a = m.M
	w4 = Vt
	goto gy
gz:
	w6 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < w6 {
		goto dz
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = w7
	if w7 != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
dz:
	Vu = m.G1
	Vv = *(*int32)(unsafe.Add(a, uint32(Vu)+uint32(_consts[432])))
	cW = Fn10761(m, e, Vv, d, c)
	a = m.M
	if cW == 0 {
		s = 364
		t = c
		u = d
		v = 0
		w = e
		goto c
	}
	Vw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cW)
	a = m.M
	w8 = 0
	w9 = m.G1
	Vx = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[208])))
	Vy = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[432])))
	Vz = m.Env.PyDict_SetItem(m, Vx, Vy, cW)
	a = m.M
	if !(w8 <= Vz) {
		bb = 364
		bc = cW
		bd = c
		be = d
		bf = w8
		bg = e
		goto o
	}
	xa = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < xa {
		goto dA
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = xb
	if xb != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
dA:
	xc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < xc {
		goto dB
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = xd
	if xd != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
dB:
	xe = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < xe {
		goto dC
	}
	xf = xe + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = xf
	if xf != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
dC:
	xg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < xg {
		goto dD
	}
	xh = xg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = xh
	if xh != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
dD:
	VA = m.G1
	VB = *(*int32)(unsafe.Add(a, uint32(VA)+uint32(_consts[297])))
	es = Fn10757(m, VB)
	a = m.M
	if es == 0 {
		g = 1
		f = b
		h = 1204
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = es
	xi = 1204
	au = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if au == 0 {
		yQ = xi
		yR = es
		goto dE
	}
	xj = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < xj {
		goto dF
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = xk
	if xk != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
dF:
	xl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < xl {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = xl + 1
gA:
	X = Fn10763(m, au)
	a = m.M
	if X != 0 {
		goto gB
	}
	xm = 0
	s = xi
	t = xm
	u = au
	v = xm
	w = au
	goto c
z:
	yS = 0
	s = eu
	t = ev
	u = ew
	v = yS
	w = yS
	goto c
dE:
	eu = yQ
	ev = 0
	ew = yR
	goto z
gB:
	xn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < xn {
		goto dG
	}
	xo = xn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = xo
	if xo != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
dG:
	Z = Fn10764(m, X)
	a = m.M
	if Z == 0 {
		ix = 0
		bn = b
		bo = 1204
		bp = X
		bq = ix
		br = ix
		bs = ix
		bt = au
		goto s
	}
	xp = 0
	xq = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[538])))
	VC = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[315])))
	F = Fn10759(m, Z, X, xr, xr, VC, xp)
	a = m.M
	if F == 0 {
		s = 1204
		t = X
		u = Z
		v = xp
		w = au
		goto c
	}
	if X == au {
		goto gC
	}
	xs = 0
	VD = m.G1
	VE = m.Env.PyDict_SetItemString(m, F, VD+95045, au)
	a = m.M
	if !(xs <= VE) {
		bb = 1204
		bc = F
		bd = X
		be = Z
		bf = xs
		bg = au
		goto o
	}
gC:
	xt = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < xt {
		goto dH
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = xu
	if xu != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
dH:
	VF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	VG = m.G9
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[539])))
	xx = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[347])))
	if VF != VG {
		goto gD
	}
	VH = m.Env.PyDict_SetItem(m, F, xx, xw)
	a = m.M
	xy = VH
gE:
	iy = 0
	if iy <= xy {
		goto gF
	}
	iH = 1205
	iI = iy
dI:
	iJ = 0
	Q = iH
	P = F
	R = X
	S = Z
	T = iJ
	U = iJ
	V = iI
	W = iJ
	goto g
gD:
	VI = m.Env.PyObject_SetItem(m, F, xx, xw)
	a = m.M
	xy = VI
	goto gE
gF:
	cX = 1207
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		iH = cX
		iI = iy
		goto dI
	}
	xz = 0
	xA = m.G1
	VJ = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[364])))
	VK = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[249])))
	VL = m.Env.PyDict_SetItem(m, aR, VJ, VK)
	a = m.M
	if VL < xz {
		ad = cX
		ae = F
		af = X
		ag = Z
		ah = xz
		ai = aR
		goto j
	}
	xB = 0
	xC = m.G1
	VM = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[387])))
	VN = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[388])))
	VO = m.Env.PyDict_SetItem(m, aR, VM, VN)
	a = m.M
	if VO < xB {
		ad = cX
		ae = F
		af = X
		ag = Z
		ah = xB
		ai = aR
		goto j
	}
	xD = 0
	xE = m.G1
	VP = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[316])))
	VQ = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[366])))
	VR = m.Env.PyDict_SetItem(m, aR, VP, VQ)
	a = m.M
	if VR < xD {
		ad = cX
		ae = F
		af = X
		ag = Z
		ah = xD
		ai = aR
		goto j
	}
	iz = 0
	fR = m.G1
	VS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[540])))
	VT = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[315])))
	VU = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[208])))
	VV = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[541])))
	a2 = Fn10760(m, fR+890504, iz, VS, VT, VU, VV)
	a = m.M
	if a2 == iz {
		ad = cX
		ae = F
		af = X
		ag = Z
		ah = iz
		ai = aR
		goto j
	}
	VW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	iA = 0
	VX = m.G1
	VY = *(*int32)(unsafe.Add(a, uint32(VX)+uint32(_consts[369])))
	xF = m.Env.PyObject_CallObject(m, VY, iA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+56)) = xF
	if xF == iA {
		goto dJ
	}
	VZ = m.G1
	V0 = *(*int32)(unsafe.Add(a, uint32(VZ)+uint32(_consts[332])))
	xG = Fn10757(m, V0)
	a = m.M
	if xG == 0 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+76)) = aR
	V1 = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	*(*int32)(unsafe.Add(a, uint32(V1)+8)) = xG
	V2 = m.G2
	*(*int32)(unsafe.Add(a, uint32(a2)+72)) = V2 + 5907
	fS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fS {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fS + 1
	if fS == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fS
	if fS != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aA:
	V3 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	V4 = m.G9
	V5 = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(V5)+uint32(_consts[370])))
	if V3 != V4 {
		goto gG
	}
	V6 = m.Env.PyDict_SetItem(m, F, xH, a2)
	a = m.M
	xI = V6
gH:
	xJ = 0
	if xJ <= xI {
		goto gI
	}
	f3 = cX
	f4 = F
	f5 = X
	f6 = Z
	f7 = a2
	f8 = xJ
	goto B
dJ:
	Q = cX
	P = F
	R = X
	S = Z
	T = iA
	U = a2
	V = 0
	W = aR
	goto g
gG:
	V7 = m.Env.PyObject_SetItem(m, F, xH, a2)
	a = m.M
	xI = V7
	goto gH
gI:
	xK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < xK {
		goto dK
	}
	xL = xK + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = xL
	if xL != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
dK:
	iB = 1211
	cB = m.Env.PyDict_New(m)
	a = m.M
	if cB == 0 {
		iG = iB
		goto aB
	}
	xM = 0
	xN = m.G1
	V8 = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[316])))
	V9 = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[249])))
	Wa = m.Env.PyDict_SetItem(m, cB, V8, V9)
	a = m.M
	if Wa < xM {
		yP = xM
		goto dL
	}
	iC = 0
	fT = m.G1
	Wb = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[542])))
	Wc = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[315])))
	Wd = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[208])))
	We = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[543])))
	ci = Fn10760(m, fT+890520, iC, Wb, Wc, Wd, We)
	a = m.M
	if ci == iC {
		yP = iC
		goto dL
	}
	Wf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+76)) = cB
	fU = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fU + 1
	if fU == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fU
	if fU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aC:
	Wg = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Wh = m.G9
	Wi = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(Wi)+uint32(_consts[450])))
	if Wg != Wh {
		goto gJ
	}
	Wj = m.Env.PyDict_SetItem(m, F, xO, ci)
	a = m.M
	xP = Wj
gK:
	if 0 <= xP {
		goto gL
	}
	iD = 0
	Q = iB
	P = F
	R = X
	S = Z
	T = iD
	U = iD
	V = iD
	W = ci
	goto g
aB:
	iH = iG
	iI = 0
	goto dI
dL:
	f3 = iB
	f4 = F
	f5 = X
	f6 = Z
	f7 = cB
	f8 = yP
	goto B
gJ:
	Wk = m.Env.PyObject_SetItem(m, F, xO, ci)
	a = m.M
	xP = Wk
	goto gK
gL:
	xQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < xQ {
		goto dM
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = xR
	if xR != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
dM:
	fV = 1214
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		iG = fV
		goto aB
	}
	xS = 0
	xT = m.G1
	Wl = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[544])))
	Wm = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[249])))
	Wn = m.Env.PyDict_SetItem(m, bm, Wl, Wm)
	a = m.M
	if Wn < xS {
		ad = fV
		ae = F
		af = X
		ag = Z
		ah = xS
		ai = bm
		goto j
	}
	xU = 0
	xV = m.G1
	Wo = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[316])))
	Wp = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[400])))
	Wq = m.Env.PyDict_SetItem(m, bm, Wo, Wp)
	a = m.M
	if Wq < xU {
		ad = fV
		ae = F
		af = X
		ag = Z
		ah = xU
		ai = bm
		goto j
	}
	iE = 0
	fW = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[545])))
	Ws = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[315])))
	Wt = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[208])))
	Wu = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[546])))
	cj = Fn10760(m, fW+890536, iE, Wr, Ws, Wt, Wu)
	a = m.M
	if cj == iE {
		ad = fV
		ae = F
		af = X
		ag = Z
		ah = iE
		ai = bm
		goto j
	}
	Wv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+76)) = bm
	fX = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fX {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = fX + 1
	if fX == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = fX
	if fX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aD:
	Ww = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Wx = m.G9
	Wy = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(Wy)+uint32(_consts[547])))
	if Ww != Wx {
		goto gM
	}
	Wz = m.Env.PyDict_SetItem(m, F, xW, cj)
	a = m.M
	xX = Wz
gN:
	xY = 0
	if xY <= xX {
		goto gO
	}
	f3 = fV
	f4 = F
	f5 = X
	f6 = Z
	f7 = cj
	f8 = xY
	goto B
gM:
	WA = m.Env.PyObject_SetItem(m, F, xW, cj)
	a = m.M
	xX = WA
	goto gN
gO:
	xZ = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < xZ {
		goto dN
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = x0
	if x0 != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
dN:
	x1 = 1204
	WB = m.G1
	WC = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[538])))
	cY = Fn10761(m, Z, WC, X, F)
	a = m.M
	if cY == 0 {
		iG = x1
		goto aB
	}
	WD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cY)
	a = m.M
	x2 = 0
	x3 = m.G1
	WE = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[208])))
	WF = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[538])))
	WG = m.Env.PyDict_SetItem(m, WE, WF, cY)
	a = m.M
	if !(x2 <= WG) {
		f3 = x1
		f4 = F
		f5 = X
		f6 = Z
		f7 = cY
		f8 = x2
		goto B
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < x4 {
		goto dO
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = x5
	if x5 != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
dO:
	x6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < x6 {
		goto dP
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = x7
	if x7 != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
dP:
	x8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < x8 {
		goto dQ
	}
	x9 = x8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = x9
	if x9 != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
dQ:
	ya = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ya {
		goto dR
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = yb
	if yb != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
dR:
	iF = 1
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI == 0 {
		g = iF
		f = b
		h = 1221
		goto a
	}
	gV = 1221
	yc = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[364])))
	WI = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[249])))
	WJ = m.Env.PyDict_SetItem(m, aI, WH, WI)
	a = m.M
	if WJ < 0 {
		H = gV
		I = aI
		goto f
	}
	yd = m.G1
	WK = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[387])))
	WL = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[388])))
	WM = m.Env.PyDict_SetItem(m, aI, WK, WL)
	a = m.M
	if WM < 0 {
		H = gV
		I = aI
		goto f
	}
	ye = m.G1
	WN = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[316])))
	WO = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[249])))
	WP = m.Env.PyDict_SetItem(m, aI, WN, WO)
	a = m.M
	if WP < 0 {
		H = gV
		I = aI
		goto f
	}
	fY = m.G1
	yf = 0
	WQ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[548])))
	WR = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[315])))
	WS = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[208])))
	WT = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[549])))
	a3 = Fn10760(m, fY+890552, yf, WQ, WR, WS, WT)
	a = m.M
	if a3 == yf {
		H = gV
		I = aI
		goto f
	}
	WU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	gW = 0
	WV = m.G1
	WW = *(*int32)(unsafe.Add(a, uint32(WV)+uint32(_consts[369])))
	yg = m.Env.PyObject_CallObject(m, WW, gW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+56)) = yg
	yh = 1221
	if yg == gW {
		g3 = yh
		g4 = aI
		g5 = a3
		g6 = gW
		goto H
	}
	WX = m.G1
	WY = *(*int32)(unsafe.Add(a, uint32(WX)+uint32(_consts[332])))
	yi = Fn10757(m, WY)
	a = m.M
	if yi == 0 {
		s = 1222
		t = aI
		u = a3
		v = gW
		w = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+76)) = aI
	WZ = *(*int32)(unsafe.Add(a, uint32(a3)+56))
	*(*int32)(unsafe.Add(a, uint32(WZ)+8)) = yi
	W0 = m.G2
	*(*int32)(unsafe.Add(a, uint32(a3)+72)) = W0 + 5908
	fZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fZ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fZ + 1
	if fZ == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fZ
	if fZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aE:
	yj = 0
	yk = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[208])))
	W2 = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[548])))
	W3 = m.Env.PyDict_SetItem(m, W1, W2, a3)
	a = m.M
	if W3 < yj {
		eu = yh
		ev = yj
		ew = a3
		goto z
	}
	yl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < yl {
		goto dS
	}
	ym = yl + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ym
	if ym != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
dS:
	yn = 0
	gX = m.G1
	W4 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[211])))
	yo = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[550])))
	W5 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[315])))
	W6 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[551])))
	cZ = Fn10759(m, yn, W4, yo, yo, W5, W6)
	a = m.M
	if cZ == 0 {
		g = iF
		f = b
		h = 1246
		goto a
	}
	yp = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[211])))
	W8 = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[550])))
	yq = 1246
	W9 = m.G8
	c0 = Fn10761(m, W9, W8, W7, cZ)
	a = m.M
	if c0 == 0 {
		eu = yq
		ev = yn
		ew = cZ
		goto z
	}
	Xa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c0)
	a = m.M
	yr = 0
	ys = m.G1
	Xb = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[208])))
	Xc = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[550])))
	Xd = m.Env.PyDict_SetItem(m, Xb, Xc, c0)
	a = m.M
	if !(yr <= Xd) {
		s = yq
		t = c0
		u = cZ
		v = 0
		w = yr
		goto c
	}
	yt = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < yt {
		goto dT
	}
	yu = yt + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = yu
	if yu != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
dT:
	yv = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < yv {
		goto dU
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = yw
	if yw != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
dU:
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		g = iF
		f = b
		h = 1252
		goto a
	}
	yx = 0
	gY = 1252
	yy = m.G1
	Xe = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[435])))
	Xf = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[436])))
	Xg = m.Env.PyDict_SetItem(m, a4, Xe, Xf)
	a = m.M
	if Xg < yx {
		eu = gY
		ev = yx
		ew = a4
		goto z
	}
	yz = 0
	yA = m.G1
	Xh = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[552])))
	Xi = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[249])))
	Xj = m.Env.PyDict_SetItem(m, a4, Xh, Xi)
	a = m.M
	if Xj < yz {
		eu = gY
		ev = yz
		ew = a4
		goto z
	}
	yB = 0
	yC = m.G1
	Xk = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[316])))
	Xl = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[400])))
	Xm = m.Env.PyDict_SetItem(m, a4, Xk, Xl)
	a = m.M
	if Xm < yB {
		eu = gY
		ev = yB
		ew = a4
		goto z
	}
	f0 = m.G1
	yD = 0
	Xn = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[553])))
	Xo = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[315])))
	Xp = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[208])))
	Xq = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[554])))
	cC = Fn10760(m, f0+890568, yD, Xn, Xo, Xp, Xq)
	a = m.M
	if cC == yD {
		yQ = gY
		yR = a4
		goto dE
	}
	Xr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+76)) = a4
	f1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = f1 + 1
	if f1 == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = f1
	if f1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aF:
	yE = 0
	yF = m.G1
	Xs = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[208])))
	Xt = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[553])))
	Xu = m.Env.PyDict_SetItem(m, Xs, Xt, cC)
	a = m.M
	if yE <= Xu {
		goto gP
	}
	yM = 1252
	yN = cC
	yO = yE
gQ:
	gZ = yM
	g0 = yN
	g1 = 0
	g2 = yO
	goto I
gP:
	yG = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < yG {
		goto dV
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = yH
	if yH != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
dV:
	et = m.Env.PyDict_New(m)
	a = m.M
	if et == 0 {
		goto h
	}
	yI = 0
	yJ = m.G1
	Xv = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[208])))
	Xw = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[555])))
	Xx = m.Env.PyDict_SetItem(m, Xv, Xw, et)
	a = m.M
	if !(yI <= Xx) {
		yM = 1
		yN = et
		yO = yI
		goto gQ
	}
	yK = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < yK {
		ck = b
		goto r
	}
	yL = yK + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = yL
	if yL != 0 {
		ck = b
		goto r
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
	ck = b
	goto r
d0:
	XF = m.Env.PyErr_Occurred(m)
	a = m.M
	if XF != 0 {
		ck = f
		goto r
	}
	XG = m.G1
	XH = m.G3
	XI = *(*int32)(unsafe.Add(a, uint32(XH)))
	m.Env.PyErr_SetString(m, XI, XG+26539)
	a = m.M
	ck = f
	goto r
d2:
	z6 = 0
	goto d3
}
