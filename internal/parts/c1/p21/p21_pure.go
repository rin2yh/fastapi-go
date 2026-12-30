//go:build !arm64 && !amd64

package p21

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p20"
	"unsafe"
)

func Fn282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if l0 != c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if d&16 == 0 {
		goto b
	}
a:
	e = Fn283(m, l0, l1, l2, l3)
	a = m.M
	return e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return g
}
func Fn7826(m *base.Module, l0 int32, l1 int32) int32 {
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
	var s6, s7, G3, G4, G6, G7, G9, Ha, s8, s9, hL, ta, Hb, dR, aO, hM int32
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
	ed = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[1])))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[2])))
	if iU < 1 {
		goto a9
	}
	yO = *(*int32)(unsafe.Add(a, uint32(ed)+16))
	if yO != 20 {
		goto a9
	}
	iV = m.G1
	iW = iU + -1
	*(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[2]))) = iW
	cd = *(*int32)(unsafe.Add(a, uint32(iV+941956+iW<<2)+1980))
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
	yR = m.G23
	yS = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[3])))
	if i3 == yR {
		goto dM
	}
	yT = m.G18
	if i3 != yT {
		goto dN
	}
dM:
	yU = Fn7820(m, l1, i4)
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
	Fn7660(m, xM+61953, N, xM+1735)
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
	yW = m.G33
	if av == yW {
		goto bc
	}
	yX = m.G34
	if av == yX {
		goto bc
	}
	yY = m.G5
	if av != yY {
		goto dR
	}
bc:
	yZ = m.G33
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
	fu = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[4])))
	ja = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ja {
		k = fu
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = ja + 1
	y1 = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[4])))
	k = y2
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	jd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y4 = m.G23
	y5 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[5])))
	if jd == y4 {
		goto dU
	}
	y6 = m.G18
	if jd != y6 {
		goto dV
	}
dU:
	y7 = Fn7820(m, l1, je)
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
	fv = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[6])))
	jp = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < jp {
		l = fv
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = jp + 1
	ze = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[6])))
	l = zf
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	js = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	zh = m.G23
	zi = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[7])))
	if js == zh {
		goto d2
	}
	zj = m.G18
	if js != zj {
		goto d3
	}
d2:
	zk = Fn7820(m, l1, jt)
	a = m.M
	an = zk
d4:
	fw = 0
	if an == fw {
		goto bg
	}
	zm = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[8])))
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
	zp = m.G15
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
	fz = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[9])))
	jE = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < jE {
		aA = fz
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = jE + 1
	zB = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[9])))
	aA = zC
bj:
	jH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	zI = m.G23
	zJ = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[10])))
	if jH == zI {
		goto ec
	}
	zK = m.G18
	if jH != zK {
		goto ed
	}
ec:
	zL = Fn7820(m, l1, jI)
	a = m.M
	aX = zL
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aX
	jJ = 500
	if aX == 0 {
		iH = jJ
		goto ay
	}
	zN = m.G33
	if aX == zN {
		goto bk
	}
	zO = m.G34
	if aX == zO {
		goto bk
	}
	zP = m.G5
	if aX != zP {
		goto ef
	}
bk:
	zQ = m.G33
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
	zR = m.G23
	zS = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[11])))
	if jP == zR {
		goto eh
	}
	zT = m.G18
	if jP != zT {
		goto ei
	}
eh:
	zU = Fn7820(m, l1, jQ)
	a = m.M
	aY = zU
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aY
	jR = 501
	if aY == 0 {
		iH = jR
		goto ay
	}
	zW = m.G33
	if aY == zW {
		goto bm
	}
	zX = m.G34
	if aY == zX {
		goto bm
	}
	zY = m.G5
	if aY != zY {
		goto ek
	}
bm:
	zZ = m.G33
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
	z0 = m.G23
	z1 = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[12])))
	if jW == z0 {
		goto em
	}
	z2 = m.G18
	if jW != z2 {
		goto en
	}
em:
	z3 = Fn7820(m, l1, jX)
	a = m.M
	aZ = z3
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aZ
	jY = 502
	if aZ == 0 {
		iH = jY
		goto ay
	}
	z5 = m.G33
	if aZ == z5 {
		goto bo
	}
	z6 = m.G34
	if aZ == z6 {
		goto bo
	}
	z7 = m.G5
	if aZ != z7 {
		goto ep
	}
bo:
	z8 = m.G33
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
	z9 = m.G23
	Aa = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[13])))
	if j3 == z9 {
		goto er
	}
	Ab = m.G18
	if j3 != Ab {
		goto es
	}
er:
	Ac = Fn7820(m, l1, j4)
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
	y9 = m.G33
	if aw == y9 {
		goto bs
	}
	za = m.G34
	if aw == za {
		goto bs
	}
	zb = m.G5
	if aw != zb {
		goto ew
	}
bs:
	zc = m.G33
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
	jB = Fn7767(m, zz)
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
	zD = m.G23
	zE = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[7])))
	if jF == zD {
		goto eG
	}
	zF = m.G18
	if jF != zF {
		goto eH
	}
eG:
	zG = Fn7820(m, l1, jG)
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
	Ae = m.G33
	if aB == Ae {
		goto bv
	}
	Af = m.G34
	if aB == Af {
		goto bv
	}
	Ag = m.G5
	if aB != Ag {
		goto eJ
	}
bv:
	Ah = m.G33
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
	fG = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[14])))
	ka = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < ka {
		kb = fG
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = ka + 1
	Aj = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[14])))
	kb = Ak
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kb
az:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Al = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	Am = m.G11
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
	Ao = m.G23
	Ap = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[15])))
	if ki == Ao {
		goto eP
	}
	Aq = m.G18
	if ki != Aq {
		goto eQ
	}
eP:
	Ar = Fn7820(m, l1, kj)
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
	Ay = m.G33
	if aP == Ay {
		goto by
	}
	Az = m.G34
	if aP == Az {
		goto by
	}
	AA = m.G5
	if aP != AA {
		goto eY
	}
by:
	AB = m.G33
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
	fL = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[16])))
	ks = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < ks {
		a0 = fL
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = ks + 1
	AD = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[16])))
	a0 = AE
bA:
	AF = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	AG = m.G11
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
	AH = m.G23
	AI = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[17])))
	if kz == AH {
		goto e4
	}
	AJ = m.G18
	if kz != AJ {
		goto e5
	}
e4:
	AK = Fn7820(m, l1, kA)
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
	At = m.G23
	Au = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[18])))
	if kl == At {
		goto e9
	}
	Av = m.G18
	if kl != Av {
		goto fa
	}
e9:
	Aw = Fn7820(m, l1, km)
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
	fM = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[9])))
	kM = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < kM {
		kN = fM
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = kM + 1
	AR = m.G1
	AS = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[9])))
	kN = AS
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kN
aC:
	kQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	AT = m.G23
	AU = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[19])))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if kQ == AT {
		goto fe
	}
	AV = m.G18
	if kQ != AV {
		goto ff
	}
fe:
	AW = Fn7820(m, l1, kR)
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
	AM = m.G33
	if aD == AM {
		goto bE
	}
	AN = m.G34
	if aD == AN {
		goto bE
	}
	AO = m.G5
	if aD != AO {
		goto fi
	}
bE:
	AP = m.G33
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
	kT = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[20])))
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
	kZ = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[21])))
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
	AZ = m.G33
	A0 = m.G34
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
	fN = m.G34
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
	k8 = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[22])))
	if l == k8 {
		goto aF
	}
	A4 = m.G5
	if l == A4 {
		c7 = cf
		goto x
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	A6 = m.G15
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
	lo = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[23])))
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
	fQ = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[24])))
	k4 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < k4 {
		a7 = fQ
		goto aE
	}
	k5 = k3 + 943180
	k6 = k4
	k7 = fQ
	goto bL
bG:
	k1 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[25])))
	k2 = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741824 <= k2 {
		a7 = fP
		goto aE
	}
	k5 = k1 + 942540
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
	lg = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[14])))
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
	lf = Fn7767(m, Bg)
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
	Bk = m.G15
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
	ln = Fn7767(m, Bu)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[26])))
	if x == eJ {
		dE = eJ
		goto aG
	}
	Em = m.G5
	if x == Em {
		goto aH
	}
	En = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Eo = m.G15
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
	ED = m.G33
	if aF == ED {
		goto bS
	}
	EE = m.G34
	if aF == EE {
		goto bS
	}
	EF = m.G5
	if aF != EF {
		goto fZ
	}
bS:
	EG = m.G33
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
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[27])))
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
	ct = Fn7777(m, aW, i)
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
	DG = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[28])))
	gO = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[29])))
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
	oL = *(*int32)(unsafe.Add(a, uint32(DL)+uint32(_consts[30])))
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
	Ck = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[28])))
	ga = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[31])))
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
	me = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[30])))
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
	Cg = m.G11
	if Cf == Cg {
		l2 = eu
		goto gr
	}
	lZ = 0
	Ch = Fn7827(m, b+168)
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
	lC = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[20])))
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
	lq = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[26])))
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
	BK = m.G11
	BL = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[32])))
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
	Bz = m.G15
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
	lx = Fn7767(m, BJ)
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
	BS = m.G12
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
	BO = m.G11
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
	B1 = m.G11
	B2 = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[33])))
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
	lN = Fn7767(m, B0)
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
	B8 = m.G12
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
	B4 = m.G11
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
	Cm = m.G8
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
	gb = Fn7656(m, ga)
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
	mi = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[34])))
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
	Cy = m.G32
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
	CA = Fn7646(m, dg, mo, mp)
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
	CB = m.G16
	if my == CB {
		goto hh
	}
	CC = m.G22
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
	m5 = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[35])))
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
	DB = Fn7659(m)
	a = m.M
	if DB != 0 {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gy
	DC = m.G1
	DD = m.G39
	DE = *(*int32)(unsafe.Add(a, uint32(DD)))
	DF = m.Env.PyErr_Format(m, DE, DC+49410, b+112)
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
	gy = CN + 26280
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
	CG = m.G39
	CH = *(*int32)(unsafe.Add(a, uint32(CG)))
	CI = m.Env.PyErr_Format(m, CH, CF+98481, b+80)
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
	mH = 26280
hx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mG + mH
	CJ = m.G39
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)))
	CL = m.Env.PyErr_Format(m, CK, mG+49410, b+96)
	a = m.M
	b1 = bW
	b2 = gg
	goto e
hw:
	mH = 99017
	goto hx
hr:
	CO = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cl = m.T0[ez].(func(*base.Module, int32) int32)(m, CP)
	a = m.M
	if cl == 0 {
		gy = CO + 99017
		gz = 1
		gA = 0
		goto aM
	}
	CQ = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dp = m.T0[ez].(func(*base.Module, int32) int32)(m, CR)
	a = m.M
	if dp == 0 {
		gy = CQ + 26280
		gz = 2
		gA = cl
		goto aM
	}
	mU = 0
	CS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	CT = m.T0[ez].(func(*base.Module, int32) int32)(m, CS)
	a = m.M
	CU = Fn7654(m, CT, 3)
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
	Dl = m.G33
	if bZ == Dl {
		goto cf
	}
	Dm = m.G34
	if bZ == Dm {
		goto cf
	}
	Dn = m.G5
	if bZ != Dn {
		goto hy
	}
cf:
	Do = m.G33
	n7 = base.B2i32(bZ == Do)
hz:
	if n7 == 0 {
		goto hA
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	Dp = m.G11
	Dq = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[33])))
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
	Dk = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[36])))
	bY = Fn7828(m, cn, Dk)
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
	bm = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[37])))
	C0 = m.G5
	if bm == C0 {
		goto F
	}
	C1 = m.G34
	if ax == bm {
		ay = C1
		a8 = 0
		goto d
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	C2 = m.G12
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
	C4 = m.G33
	if base.F64_gt(cY, base.F64_convert_i32_s(C3*(m9-gm&3))) != 0 {
		ay = C4
		a8 = m9
		goto d
	}
aN:
	Di = m.G34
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
	cn = Fn7788(m, ax, aJ)
	a = m.M
	if cn != 0 {
		goto hH
	}
	gv = ns
	goto ca
b9:
	CW = m.G33
	m7 = *(*int32)(unsafe.Add(a, uint32(CW)))
	if 1073741823 < m7 {
		goto hN
	}
	CX = m.G33
	*(*int32)(unsafe.Add(a, uint32(CX))) = m7 + 1
hN:
	CY = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = CY
	goto f
hm:
	if m6 != 1 {
		goto hK
	}
	goto b9
aO:
	nn = m.G33
	gu = base.B2i32(aS == nn)
	if aS == nn {
		ay = aS
		a8 = gu
		goto d
	}
	Dg = m.G34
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
	C8 = m.G11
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
	De = m.G33
	if 0 < nk {
		cm = De
		goto cl
	}
aP:
	Df = m.G34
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
	C5 = m.G33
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
	C6 = m.G33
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
	C7 = m.G33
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
	C9 = m.G33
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
	Dx = m.G12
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
	Dt = m.G11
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
	DI = m.G8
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
	gP = Fn7656(m, gO)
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
	oP = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[34])))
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
	DT = m.G34
	DU = m.G33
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
	DW = m.G32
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
	DY = Fn7646(m, dz, oX, oW)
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
	DZ = m.G16
	if o9 == DZ {
		goto id
	}
	D0 = m.G22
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
	Eh = m.G34
	py = *(*int32)(unsafe.Add(a, uint32(Eh)))
	if 1073741823 < py {
		goto ii
	}
	Ei = m.G34
	*(*int32)(unsafe.Add(a, uint32(Ei))) = py + 1
ii:
	pz = *(*int32)(unsafe.Add(a, uint32(e)))
	Ej = m.G34
	if 1073741823 < pz {
		pA = Ej
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = pz + 1
	Ek = m.G34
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
	Ea = Fn7659(m)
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
	pu = 26280
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pt + pu
	Eb = m.G39
	Ec = *(*int32)(unsafe.Add(a, uint32(Eb)))
	Ed = m.Env.PyErr_Format(m, Ec, pt+49410, b+64)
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
	D3 = m.G39
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)))
	D5 = m.Env.PyErr_Format(m, D4, D2+98481, b+32)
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
	ph = 26280
iu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pg + ph
	D6 = m.G39
	D7 = *(*int32)(unsafe.Add(a, uint32(D6)))
	D8 = m.Env.PyErr_Format(m, D7, pg+49410, b+48)
	a = m.M
	bg = bp
	bh = gU
	goto c
it:
	ph = 99017
	goto iu
in:
	pv = 0
	Ee = m.T0[g0].(func(*base.Module, int32) int32)(m, aT)
	a = m.M
	Ef = Fn7654(m, Ee, 2)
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
	pu = 99017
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
	EP = m.G11
	EQ = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(EQ)+uint32(_consts[33])))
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
	E0 = m.G15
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
	Fd = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = Fd
	Fe = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = Fe
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ba
	qb = 552
	Ff = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	qc = 2
	qd = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	cy = Fn7797(m, c+152, 3, Ff+qc, qd<<25>>31+int32(uint32(qd)>>(uint(qc)%32))&7)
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
	g9 = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[9])))
	p0 = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < p0 {
		aH = g9
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = p0 + 1
	EN = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[9])))
	aH = EO
	goto g
f4:
	EK = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[39])))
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
	EC = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[26])))
	aH = EC
	goto g
fT:
	pG = 0
	Ey = m.Env.PyObject_RichCompare(m, x, eJ, int32(2))
	a = m.M
	pH = Fn7767(m, Ey)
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
	EA = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[26])))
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
	eL = Fn7829(m, c+172, cu)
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
	Fg = m.G33
	if aG == Fg {
		goto cD
	}
	Fh = m.G34
	if aG == Fh {
		goto cD
	}
	Fi = m.G5
	if aG != Fi {
		goto iM
	}
cD:
	Fj = m.G33
	qD = base.B2i32(aG == Fj)
iN:
	if qD == 0 {
		goto iO
	}
	Fk = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[8])))
	qE = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < qE {
		aI = he
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(he))) = qE + 1
	Fl = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[8])))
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
	Fp = m.G11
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
	EW = m.G12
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
	ES = m.G11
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
	E1 = m.G11
	if hb != E1 {
		goto i0
	}
	E2 = m.G11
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
	E5 = m.G12
	if hb == E5 {
		E6 = m.G12
		E7 = *(*int32)(unsafe.Add(a, uint32(E6)+44))
		E8 = m.T0[E7].(func(*base.Module, int32) int32)(m, aN)
		a = m.M
		eM = E8
		goto cJ
	}
	E9 = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[40])))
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
	Fw = Fn7784(m, aq, i)
	a = m.M
	ar = Fw
	goto h
cE:
	Fu = m.G11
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
	hg = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[40])))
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
	FI = m.G11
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
	hm = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[40])))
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
	FZ = m.G33
	if aK == FZ {
		goto jj
	}
	F0 = m.G34
	if aK != F0 {
		goto jk
	}
jj:
	F1 = m.G33
	rz = base.B2i32(aK == F1)
jl:
	if rz == 0 {
		goto I
	}
	rA = 561
	hp = 0
	rB = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F3 = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[14])))
	eU = Fn7831(m, rB+942080, F2, F3)
	a = m.M
	if eU == hp {
		fl = rA
		fm = hp
		goto H
	}
	rC = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	F4 = m.G15
	if rC == F4 {
		goto jm
	}
	rD = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(rC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = rD + 26609
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F5
	F6 = m.G26
	F7 = *(*int32)(unsafe.Add(a, uint32(F6)))
	F8 = m.Env.PyErr_Format(m, F7, rD+26051, c+16)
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
	hf = Fn7830(m, dH)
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
	FP = Fn7784(m, as, i)
	a = m.M
	at = FP
	goto i
cP:
	FN = m.G11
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
	hk = Fn7830(m, dJ)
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
	F9 = m.G33
	if dL == F9 {
		goto cT
	}
	Ga = m.G34
	if dL == Ga {
		goto cT
	}
	Gb = m.G5
	if dL != Gb {
		goto jJ
	}
cT:
	Gc = m.G33
	rI = base.B2i32(dL == Gc)
jK:
	if rI != 0 {
		goto cS
	}
	rJ = m.G1
	rK = rJ + 942356
	rL = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[9])))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	if rM < 1073741824 {
		rR = rL
		rS = rM
		rT = rK
		goto cU
	}
	hr = rK
cV:
	Gd = m.G33
	g = *(*int32)(unsafe.Add(a, uint32(hr)))
	if y == Gd {
		goto cW
	}
	Ge = m.G34
	if y == Ge {
		goto cW
	}
	Gf = m.G5
	if y != Gf {
		goto jL
	}
cW:
	Gg = m.G33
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
	Gi = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = Gi
	Gj = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = Gj
	r4 = c + 128 | 4
	Gk = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[42])))
	Gl = m.G20
	hw = *(*int32)(unsafe.Add(a, uint32(Gl)+4))
	if Gk != hw {
		goto jP
	}
	r5 = 24
jQ:
	Go = m.G20
	r6 = *(*int32)(unsafe.Add(a, uint32(Go+r5)))
	if r6 == 0 {
		goto cY
	}
	Gp = m.G20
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
	eW = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[43])))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[44])))
	if sc < 1 {
		goto cZ
	}
	Gu = *(*int32)(unsafe.Add(a, uint32(eW)+16))
	if Gu != 28 {
		goto cZ
	}
	sd = m.G1
	se = sc + -1
	*(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[44]))) = se
	b8 = *(*int32)(unsafe.Add(a, uint32(sd+941956+se<<2)+2016))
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
	Gy = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[45])))
	Gz = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[46])))
	GA = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[47])))
	GB = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[48])))
	GC = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[49])))
	sl = Fn7833(m, Gy, Gx+4143, Gz, bq, GA, GB, GC)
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
	GF = *(*int32)(unsafe.Add(a, uint32(GE)+uint32(_consts[50])))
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
	rO = rN + 942408
	rP = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[51])))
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
	Gr = m.G20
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
	Fn7660(m, sy+33680, sx, sy+1735)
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
	cE = Fn7822(m, aR, hE)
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
	F = Fn7822(m, cE, hG)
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
	GH = m.G33
	if dQ == GH {
		goto db
	}
	GI = m.G34
	if dQ == GI {
		goto db
	}
	GJ = m.G5
	if dQ != GJ {
		goto j1
	}
db:
	GK = m.G33
	sX = base.B2i32(dQ == GK)
j2:
	if sX == 0 {
		goto j3
	}
	sY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	GL = m.G11
	GM = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[41])))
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
	GO = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[52])))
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
	Hc = m.G11
	Hd = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[33])))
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
	tl = Fn7831(m, Ho+942100, Hp, b9)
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
	Hv = m.G33
	if dT == Hv {
		goto dh
	}
	Hw = m.G34
	if dT == Hw {
		goto dh
	}
	Hx = m.G5
	if dT != Hx {
		goto ke
	}
dh:
	Hy = m.G33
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
	GY = m.G11
	GZ = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[52])))
	if GX != GY {
		goto kl
	}
	bb = br
	s4 = s3
	goto j7
km:
	GT = m.G11
	GU = *(*int32)(unsafe.Add(a, uint32(GT)+48))
	GV = *(*int32)(unsafe.Add(a, uint32(GU)+8))
	GW = m.T0[GV].(func(*base.Module, int32, int32) int32)(m, sZ, F)
	a = m.M
	br = GW
	goto O
j4:
	GQ = m.G12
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
	G4 = m.G11
	G6 = *(*int32)(unsafe.Add(a, uint32(G4)+48))
	G7 = *(*int32)(unsafe.Add(a, uint32(G6)+116))
	G9 = m.T0[G7].(func(*base.Module, int32, int32) int32)(m, bb, s4)
	a = m.M
	dR = G9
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
	Hj = m.G12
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
	Hf = m.G11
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
	Hq = m.G15
	if tq != Hq {
		tr = m.G1
		Hr = *(*int32)(unsafe.Add(a, uint32(tq)+12))
		*(*int32)(unsafe.Add(a, uint32(c))) = tr + 26609
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = Hr
		Hs = m.G26
		Ht = *(*int32)(unsafe.Add(a, uint32(Hs)))
		Hu = m.Env.PyErr_Format(m, Ht, tr+26051, c)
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
	hS = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[40])))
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
	HD = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = HD
	tQ = c + 128 | 4
	HE = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[42])))
	HF = m.G20
	hY = *(*int32)(unsafe.Add(a, uint32(HF)+4))
	if HE != hY {
		goto kJ
	}
	tR = 24
kK:
	HI = m.G20
	tS = *(*int32)(unsafe.Add(a, uint32(HI+tR)))
	if tS == 0 {
		goto dn
	}
	HJ = m.G20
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
	e8 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[53])))
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[54])))
	if t0 < 1 {
		goto dq
	}
	HN = *(*int32)(unsafe.Add(a, uint32(e8)+16))
	if HN != 20 {
		goto dq
	}
	t1 = m.G1
	t2 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[54]))) = t2
	cI = *(*int32)(unsafe.Add(a, uint32(t1+941956+t2<<2)+2052))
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
	HR = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[45])))
	HS = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[55])))
	HT = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[47])))
	HU = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[48])))
	HV = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[49])))
	bf = Fn7833(m, HR, HQ+4144, HS, bs, HT, HU, HV)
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
	HZ = m.G39
	H0 = *(*int32)(unsafe.Add(a, uint32(HZ)))
	m.Env.PyErr_SetString(m, H0, HY+51096)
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
	HL = m.G20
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
	H2 = Fn7676(m, bf, H1, c+128)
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
	H4 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[9])))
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
	Fn7660(m, ud+33680, h2, ud+1735)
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
	ul = Fn7829(m, c+164, cK)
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
	cN = Fn7822(m, aR, cM)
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
	ux = Fn7822(m, cN, cO)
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
	G = Fn7823(m, aU, H6)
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
	uF = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[6])))
	if d == uF {
		goto a6
	}
	H8 = m.G5
	if d == H8 {
		goto kW
	}
	H9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ia = m.G15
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
	uS = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[56])))
	if d == uS {
		goto a7
	}
	It = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Iu = m.G15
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
	u2 = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[57])))
	if d == u2 {
		goto a8
	}
	IG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	IH = m.G15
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
	cQ = Fn7777(m, aI, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cQ
	vc = 597
	ic = 0
	if cQ == ic {
		cS = ic
		cT = vc
		goto l
	}
	vd = Fn7777(m, cQ, E)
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
	ij = Fn7777(m, aI, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ij
	vv = 592
	ik = 0
	if ij == ik {
		cS = ik
		cT = vv
		goto l
	}
	vw = Fn7777(m, ij, G)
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
	In = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[56])))
	Io = m.G5
	if In == Io {
		goto a7
	}
	Ip = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[57])))
	Ir = m.G5
	if Iq == Ir {
		goto a8
	}
	goto ll
a6:
	uN = 590
	cP = Fn7777(m, G, aI)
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
	uO = Fn7777(m, cP, E)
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
	uM = Fn7767(m, Ik)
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
	u0 = Fn7767(m, IE)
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
	va = Fn7767(m, IR)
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
	cR = Fn7824(m, G, bt, vk, bt, bt, bt, vj)
	a = m.M
	if cR == bt {
		cS = bt
		cT = d4
		goto l
	}
	vl = Fn7777(m, cR, aI)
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
	cb = Fn7777(m, IT, E)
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
	ig = Fn7824(m, G, vk, bu, bu, bu, 1, bu)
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
	ih = Fn7777(m, cb, ig)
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
func Fn11263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, vP, b, vQ, vR, vS, vT, jP, jQ, jR, jS, cP, vU, vV, aM, jT int32
	var vW, vX, fO, fP, jU, jV, jW, jX, cQ, jY, jZ, vY, vZ, v0, cR, v1 int32
	var j0, j1, j2, fQ, bX, j3, j4, fR, j5, j6, j7, j8, j9, ka, v2, v3 int32
	var v4, v5, v6, fS, v7, v8, A, fT, v9, kb, kc, wa, wb, wc, wd, we int32
	var wf, wg, wh, wi, wj, wk, dQ, kd, wl, dR, fU, ke, p, fV, dS, cS int32
	var wm, kf, kg, kh, ki, dT, wn, kj, kk, wo, fW, kl, fX, wp, dU, ab int32
	var fY, dV, br, ap, dW, km, kn, wq, dX, ko, dY, dZ, d0, wr, kp, ws int32
	var kq, wt, kr, wu, fZ, f0, f1, f2, ks, wv, kt, ku, ww, kv, E, kw int32
	var kx, ky, wx, wy, wz, wA, wB, kz, wC, wD, aq, f3, f4, f5, wE, kA int32
	var wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO, wP, wQ, cT, f6, kB, kC int32
	var f7, f8, kD, wR, wS, kE, kF, wT, wU, wV, kG, kH, kI, kJ, kK, kL int32
	var kM, kN, kO, f9, kP, kQ, wW, kR, kS, bY, kT, kU, wX, ga, wY, cU int32
	var kV, kW, wZ, w0, w1, kX, ac, w2, kY, d1, w3, w4, w5, kZ, bZ, w6 int32
	var w7, k0, k1, k2, w8, w9, gb, gc, k3, k4, k5, k6, k7, k8, cV, xa int32
	var xb, xc, d2, k9, la, gd, lb, lc, ld, le, lf, lg, d3, ge, lh, li int32
	var lj, xd, lk, xe, ll, xf, xg, B, lm, ln, xh, xi, b0, gf, lo, xj int32
	var lp, lq, xk, xl, xm, xn, xo, xp, xq, xr, lr, ls, xs, b1, cW, d int32
	var lt, lu, lv, lw, xt, cX, lx, xu, ly, xv, xw, c, d4, lz, lA, gg int32
	var lB, lC, gh, lD, aN, xx, cY, lE, xy, xz, xA, gi, gj, lF, lG, xB int32
	var xC, lH, lI, gk, lJ, lK, d5, bs, xD, gl, aO, xE, lL, cZ, lM, d6 int32
	var lN, xF, ar, aP, aQ, lO, xG, gm, xH, d7, lP, lQ, xI, xJ, xK, lR int32
	var xL, xM, lS, xN, lT, xO, xP, xQ, xR, xS, d8, bt, xT, xU, gn, c0 int32
	var lU, lV, gp, gq, gr, lW, lX, d9, aR, ea, xV, xW, xX, lY, lZ, gs int32
	var l2, l3, gt, l4, l5, eb, xY, l6, xZ, l7, x0, x1, gu, gv, l8, l9 int32
	var gw, h, ma, mb, mc, md, me, mf, mg, mh, x2, x3, x4, mi, gx, mj int32
	var mk, ml, mm, ec, mn, mo, mp, ed, mq, mr, ee, ef, gy, ms, eg, mt int32
	var mu, x5, gz, x6, c1, mv, mw, x7, x8, x9, mx, my, mz, ya, mA, gA int32
	var yb, yc, yd, ye, yf, yg, aS, yh, yi, b2, mB, mC, mD, mE, yj, yk int32
	var yl, ym, gB, gC, mF, mG, yn, gD, yo, gE, mH, yp, yq, yr, ys, gF int32
	var gG, gH, mI, mJ, mK, yt, yu, c2, mL, eh, mM, yv, mN, yw, yx, yy int32
	var mO, ei, mP, mQ, gI, mR, mS, yz, yA, mT, mU, mV, mW, yB, yC, yD int32
	var yE, ej, ek, yF, gJ, yG, mX, yH, yI, yJ, yK, gK, gL, gM, mY, mZ int32
	var m0, yL, yM, c3, m1, el, m2, yN, m3, yO, yP, yQ, m4, em, m5, m6 int32
	var gN, m7, m8, e, gO, m9, C, yR, na, nb, yS, c4, gP, nc, gQ, nd int32
	var ne, nf, ng, c5, nh, gR, gS, gT, yT, yU, gU, ni, yV, yW, yX, yY int32
	var gV, nj, yZ, y0, y1, c6, nk, en, c7, bu, nl, nm, gW, y2, y3, nn int32
	var gX, c8, y4, y5, y6, no, gY, np, nq, nr, y7, c9, y8, y9, za, gZ int32
	var eo, g0, ns, zb, zc, nt, zd, ze, nu, nv, nw, nx, ny, nz, g1, nA int32
	var nB, nC, g2, nD, nE, g3, ep, zf, zg, da, g4, zh, zi, g5, g6, nF int32
	var nG, g7, g8, g9, nH, nI, eq, er, zj, zk, zl, zm, nJ, ha, nK, nL int32
	var nM, nN, es, hb, nO, nP, zn, nQ, zo, hc, nR, b3, zp, hd, zq, zr int32
	var nS, zs, nT, zt, zu, he, zv, zw, nU, zx, nV, zy, zz, zA, zB, nW int32
	var et, nX, nY, eu, hf, nZ, n0, n1, n2, zC, hg, zD, zE, hh, zF, hi int32
	var n3, n4, hj, zG, hk, zH, zI, db, hl, o, hm, aT, hn, n5, n6, n7 int32
	var n8, n9, oa, ob, zJ, zK, zL, zM, ad, oc, zN, zO, zP, zQ, od, oe int32
	var zR, ev, of, og, oh, oi, zS, zT, ho, zU, oj, zV, zW, zX, zY, bv int32
	var ew, hp, zZ, z0, aU, z1, z2, hq, dc, ok, ol, hr, hs, om, on, bw int32
	var ex, ey, z3, z4, z5, oo, op, oq, or, ez, ht, os, ot, ou, z6, ov int32
	var z7, ow, z8, dd, z9, hu, ox, oy, de, f, g, oz, Aa, Ab, Ac, oA int32
	var oB, oC, oD, hv, oE, oF, eA, Ad, oG, hw, oH, hx, oI, hy, oJ, oK int32
	var eB, Ae, Af, Ag, oL, hz, oM, oN, b4, q, aV, Ah, Ai, Aj, Ak, oO int32
	var oP, Al, eC, oQ, oR, oS, eD, Am, An, D, oT, oU, Ao, Ap, Aq, Ar int32
	var oV, oW, oX, eE, As, oY, At, Au, oZ, Av, o0, Aw, Ax, eF, Ay, o1 int32
	var Az, o2, AA, hA, o3, o4, hB, o5, o6, o7, AB, hC, o8, AC, AD, ae int32
	var df, AE, AF, as, hD, AG, AH, o9, AI, pa, AJ, AK, hE, AL, AM, aW int32
	var AN, pb, pc, pd, AO, eG, pe, pf, AP, AQ, hF, eH, pg, ph, pi, pj int32
	var pk, dg, pl, AR, AS, AT, AU, hG, pm, pn, po, pp, hH, pq, eI, AV int32
	var b5, hI, pr, ps, hJ, aX, pt, AW, AX, AY, AZ, A0, pu, pv, A1, A2 int32
	var eJ, pw, px, py, hK, A3, hL, pz, A4, A5, af, eK, A6, A7, pA, b6 int32
	var A8, A9, pB, Ba, Bb, Bc, Bd, hM, Be, hN, Bf, Bg, b7, hO, pC, pD int32
	var hP, hQ, hR, pE, pF, dh, eL, eM, Bh, Bi, Bj, hS, pG, pH, pI, hT int32
	var pJ, pK, pL, pM, Bk, b8, hU, pN, pO, aY, pP, Bl, Bm, Bn, Bo, Bp int32
	var pQ, pR, Bq, Br, eN, pS, pT, pU, eO, Bs, hV, pV, Bt, Bu, ag, eP int32
	var Bv, Bw, pW, b9, Bx, By, pX, Bz, BA, BB, BC, bx, BD, hW, BE, BF int32
	var hX, hY, pY, pZ, hZ, h0, h1, p0, p1, eQ, eR, BG, BH, BI, BJ, p2 int32
	var p3, h2, p4, p5, h3, p6, BK, ca, h4, p7, p8, p9, qa, BL, di, BM int32
	var BN, eS, qb, BO, dj, qc, BP, BQ, ah, at, au, BR, F, G, H, I int32
	var J, qd, BS, h5, qe, BT, BU, aZ, qf, BV, BW, av, BX, qg, BY, BZ int32
	var B0, B1, h6, h7, B2, B3, h8, h9, qh, qi, qj, qk, ql, qm, dk, B4 int32
	var B5, B6, B7, ia, qn, qo, qp, qq, qr, qs, eT, ib, qt, qu, i, a0 int32
	var qv, B8, B9, Ca, Cb, qw, qx, Cc, eU, qy, qz, qA, ic, Cd, Ce, Y int32
	var qB, qC, Cf, Cg, Ch, Ci, qD, qE, qF, K, Cj, qG, Ck, qH, Cl, Cm int32
	var id, qI, Cn, Co, cb, Cp, Cq, qJ, qK, ie, Cr, qL, Cs, Ct, Cu, Cv int32
	var ig, ih, Cw, Cx, ii, dl, qM, qN, ij, ik, il, qO, qP, eV, dm, eW int32
	var Cy, Cz, CA, im, qQ, qR, qS, in, qT, qU, qV, qW, eX, io, qX, qY int32
	var CB, ip, iq, qZ, eY, ir, CC, q0, is, q1, q2, q3, it, q4, q5, iu int32
	var a1, CD, CE, q6, q7, CF, iv, q8, CG, CH, by, iw, CI, CJ, q9, CK int32
	var ra, CL, rb, CM, CN, bz, ix, CO, CP, iy, rc, rd, a2, re, rf, cc int32
	var rg, rh, iz, CQ, CR, iA, iB, ri, rj, iC, iD, iE, rk, rl, eZ, e0 int32
	var CS, CT, CU, CV, rm, rn, iF, ro, rp, rq, rr, rs, e1, iG, rt, ru int32
	var rv, cd, ce, cf, dn, CW, iH, rw, CX, CY, cg, e2, CZ, C0, C1, e3 int32
	var rx, iI, C2, iJ, iK, ry, rz, rA, C3, iL, do, iM, a3, iN, ch, iO int32
	var rB, rC, C4, C5, bA, rD, rE, rF, rG, rH, rI, rJ, C6, C7, C8, C9 int32
	var dp, Da, Db, Dc, rK, rL, iP, rM, rN, rO, rP, rQ, iQ, rR, rS, rT int32
	var rU, rV, Dd, iR, ai, a4, rW, De, Df, Dg, iS, rX, rY, rZ, Dh, Di int32
	var iT, r0, r1, iU, r2, r3, ci, r4, r5, r6, iV, dq, Dj, Dk, Dl, Dm int32
	var Dn, Do, iW, r7, r8, r9, iX, Dp, iY, iZ, sa, sb, sc, Dq, i0, cj int32
	var i1, sd, i2, a5, i3, Dr, Ds, aw, se, sf, sg, ck, Dt, Du, Dv, sh int32
	var Dw, Dx, si, sj, sk, e4, i4, sl, sm, sn, so, Dy, i5, cl, i6, sp int32
	var Dz, DA, DB, i7, sq, sr, ss, st, DC, DD, DE, j, k, l, DF, cm int32
	var DG, DH, DI, DJ, DK, DL, su, cn, sv, e5, DM, DN, Z, DO, e6, DP int32
	var DQ, DR, sw, ax, DS, e7, DT, DU, DV, sx, a6, DW, DX, sy, DY, DZ int32
	var sz, sA, sB, sC, sD, dr, sE, sF, sG, sH, D0, D1, i8, i9, sI, sJ int32
	var sK, sL, sM, ja, sN, ds, D2, sO, sP, sQ, sR, sS, jb, D3, jc, sT int32
	var sU, jd, sV, e8, e9, fa, fb, a7, D4, sW, sX, D5, D6, D7, D8, D9 int32
	var Ea, co, sY, Eb, Ec, Ed, sZ, s0, s1, s2, je, s3, fc, fd, fe, ff int32
	var s4, fg, bB, bC, bD, s5, fh, fi, ay, az, aA, aB, aC, n, aa, Ee int32
	var Ef, Eg, Eh, s6, Ei, s7, jf, s8, jg, jh, s9, ta, ji, tb, Ej, dt int32
	var tc, jj, jk, td, Ek, te, jl, cp, El, Em, En, fj, jm, tf, jn, tg int32
	var Eo, th, jo, ti, Ep, tj, du, jp, Eq, fk, tk, tl, cq, fl, fm, Er int32
	var Es, fn, tm, tn, to, tp, tq, tr, jq, ts, jr, tt, Et, dv, tu, Eu int32
	var js, Ev, dw, tv, tw, Ew, Ex, Ey, tx, jt, fo, L, Ez, fp, fq, EA int32
	var EB, EC, ty, aj, ED, fr, EE, EF, EG, tz, a8, EH, EI, tA, EJ, EK int32
	var tB, tC, tD, tE, tF, dx, tG, tH, tI, tJ, EL, EM, fs, ju, tK, tL int32
	var tM, tN, cr, dy, tO, tP, dz, tQ, tR, tS, tT, tU, tV, dA, dB, EN int32
	var tW, tX, ft, tY, tZ, aD, aE, aF, dC, bE, t0, t1, t2, t3, t4, t5 int32
	var t6, t7, aG, EO, EP, t8, t9, ua, jv, ub, dD, uc, jw, ud, cs, ct int32
	var jx, ue, uf, ug, fu, uh, ui, uj, uk, ul, um, cu, fv, fw, EQ, ER int32
	var fx, un, uo, up, uq, ur, us, cv, ES, ET, EU, bF, bG, fy, bH, ut int32
	var fz, uu, uv, uw, ux, dE, uy, uz, fA, uA, EV, EW, uB, EX, EY, uC int32
	var uD, uE, jy, uF, uG, fB, fC, jz, EZ, E0, a9, E1, E2, aH, jA, jB int32
	var uH, uI, uJ, uK, dF, uL, uM, E3, E4, E5, uN, uO, uP, uQ, fD, jC int32
	var uR, uS, uT, bI, bJ, bK, jD, fE, fF, uU, uV, uW, ba, uX, uY, bb int32
	var cw, cx, uZ, ak, al, am, an, u0, cy, cz, cA, cB, cC, cD, u1, r int32
	var s, t, u, v, w, x, y, jE, jF, jG, jH, jI, jJ, jK, jL, jM int32
	var jN, N, O, P, Q, R, S, T, U, V, W, X, u2, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, fG, fH, fI, fJ, bp, u3 int32
	var u4, u5, u6, u7, u8, u9, bq, bL, bM, bN, bO, bP, bQ, bR, aI, bS int32
	var bT, bU, bV, bW, va, vb, aJ, ao, aK, aL, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, fK, vc, vd, ve, vf, fL, vg, vh, fM, vi, vj int32
	var fN, vk, vl, vm, vn, vo, vp, vq, dG, dH, dI, dJ, dK, vr, dL, dM int32
	var dN, dO, dP, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB, vC, vD, vE int32
	var vF, vG, vH, vI, vJ, vK, vL int32
	var E6, E7, vM, vN, E8, E9, vO, jO int64
	var Fa float64
	_, _, _, _, _ = v6, wo, wB, Es, ER
	z = 0
	vP = m.G0
	b = vP - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	vQ = m.G33
	if l1 == vQ {
		goto aT
	}
	vR = m.G34
	if l1 == vR {
		goto aT
	}
	vS = m.G5
	if l1 != vS {
		goto dI
	}
aT:
	vT = m.G33
	jR = base.B2i32(l1 == vT)
dJ:
	if jR != 0 {
		goto dK
	}
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jS
	cP = 1663
	vU = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[58])))
	aM = Fn10859(m, vV)
	a = m.M
	if aM != 0 {
		goto dL
	}
	jT = 0
	ak = jT
	al = cP
	am = jS
	an = jT
e:
	u0 = 0
	cy = ak
	cz = al
	cA = am
	cB = an
	cC = u0
	cD = u0
n:
	u1 = 0
	r = cy
	s = cz
	t = cA
	u = cB
	v = u1
	w = cC
	x = cD
	y = u1
b:
	jE = b
	jF = r
	jG = s
	jH = t
	jI = u
	jJ = v
	jK = w
	jL = x
	jM = y
	jN = 0
aU:
	N = jE
	O = jF
	P = jG
	Q = jH
	R = jI
	S = jJ
	T = jK
	U = jL
	V = jM
	W = jN
	X = 0
d:
	u2 = 0
	bc = N
	bd = O
	be = P
	bf = Q
	bg = R
	bh = S
	bi = T
	bj = U
	bk = u2
	bl = u2
	bm = V
	bn = W
	bo = X
h:
	ao = bc
	aK = 0
	aL = bd
	cE = be
	cF = bf
	cG = bg
	cH = bh
	cI = bi
	cJ = bj
	cK = bk
	cL = bl
	cM = bm
	cN = bn
	cO = bo
o:
	fK = *(*int32)(unsafe.Add(a, uint32(ao)+108))
	if fK == 0 {
		goto L
	}
	vc = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < vc {
		goto L
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = vd
	if vd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
L:
	if aK == 0 {
		goto M
	}
	ve = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ve {
		goto M
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = vf
	if vf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
M:
	fL = *(*int32)(unsafe.Add(a, uint32(ao)+104))
	if fL == 0 {
		goto N
	}
	vg = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < vg {
		goto N
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = vh
	if vh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
N:
	fM = *(*int32)(unsafe.Add(a, uint32(ao)+76))
	if fM == 0 {
		goto O
	}
	vi = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < vi {
		goto O
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = vj
	if vj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
O:
	fN = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	if fN == 0 {
		goto P
	}
	vk = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < vk {
		goto P
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = vl
	if vl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
P:
	vm = m.G1
	Fn10864(m, vm+51557, cE, vm+1359)
	a = m.M
	vn = 0
	if aL == vn {
		goto Q
	}
	vo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < vo {
		goto Q
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = vp
	if vp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
Q:
	vq = ao
	dG = cK
	dH = cF
	dI = cG
	dJ = cH
	dK = cI
	vr = vn
	dL = cJ
	dM = cL
	dN = cM
	dO = cN
	dP = cO
dM:
	if dH == 0 {
		goto R
	}
	vs = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < vs {
		goto R
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = vt
	if vt != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
R:
	if dI == 0 {
		goto S
	}
	vu = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < vu {
		goto S
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = vv
	if vv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
S:
	if dK == 0 {
		goto T
	}
	vw = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < vw {
		goto T
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = vx
	if vx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
T:
	if dL == 0 {
		goto U
	}
	vy = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < vy {
		goto U
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = vz
	if vz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
U:
	if dN == 0 {
		goto V
	}
	vA = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < vA {
		goto V
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = vB
	if vB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
V:
	if dJ == 0 {
		goto W
	}
	vC = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < vC {
		goto W
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = vD
	if vD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
W:
	if dO == 0 {
		goto X
	}
	vE = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < vE {
		goto X
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = vF
	if vF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
X:
	if dP == 0 {
		goto Y
	}
	vG = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < vG {
		goto Y
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = vH
	if vH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
Y:
	if dM == 0 {
		goto Z
	}
	vI = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < vI {
		goto Z
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = vJ
	if vJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
Z:
	if dG == 0 {
		goto aa
	}
	vK = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < vK {
		goto aa
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = vL
	if vL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
aa:
	m.G0 = vq + 112
	return vr
aV:
	aJ = 0
	ao = b
	aK = p
	aL = l1
	cE = fS
	cF = aJ
	cG = aJ
	cH = aJ
	cI = aJ
	cJ = aJ
	cK = fR
	cL = aJ
	cM = aJ
	cN = aJ
	cO = aJ
	goto o
i:
	va = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < va {
		goto aW
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = vb
	if vb != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aW:
	ao = b
	aK = bM
	aL = bL
	cE = bN
	cF = bO
	cG = bP
	cH = bQ
	cI = bR
	cJ = bS
	cK = fR
	cL = bT
	cM = bU
	cN = bV
	cO = bW
	goto o
aX:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(u8))) = bq
	bL = u3
	bM = u4
	bN = u5
	bO = u6
	bP = u7
	bQ = bq
	bR = bq
	aI = u9
	bS = bq
	bT = bq
	bU = bq
	bV = bq
	bW = bq
	goto i
u:
	bp = 0
	bL = l1
	bM = fG
	bN = fH
	bO = bp
	bP = bp
	bQ = bp
	bR = bp
	aI = fI
	bS = bp
	bT = fJ
	bU = bp
	bV = bp
	bW = bp
	goto i
m:
	uZ = 0
	ak = cw
	al = cx
	am = uZ
	an = uZ
	goto e
dI:
	jP = 0
	jQ = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if jP <= jQ {
		jR = jQ
		goto dJ
	}
	cw = jP
	cx = 1662
	goto m
aY:
	cw = bY
	cx = 1668
	goto m
aZ:
	bb = 0
	bL = bY
	bM = uX
	bN = uY
	bO = bb
	bP = bb
	bQ = bb
	bR = bb
	aI = ac
	bS = bb
	bT = kY
	bU = bb
	bV = bb
	bW = bb
	goto i
a0:
	uX = 0
	uY = 1669
	goto aZ
a1:
	ba = 0
	bc = b
	bd = uU
	be = uV
	bf = uW
	bg = ba
	bh = ba
	bi = ba
	bj = ba
	bk = fR
	bl = ba
	bm = ba
	bn = ba
	bo = ba
	goto h
v:
	uU = fE
	uV = fF
	uW = 0
	goto a1
ab:
	fE = 0
	fF = jD
	goto v
j:
	cy = 0
	cz = bI
	cA = d
	cB = c
	cC = bJ
	cD = bK
	goto n
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fC
	E3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E3
	E4 = Fn10857(m, dF, uL, uM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E4
	E5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10823(m, E5)
	a = m.M
	uN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = uN
	uO = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < uO {
		goto a3
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = uP
	if uP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
a3:
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uQ == 0 {
		bI = jz
		bJ = fC
		bK = uN
		goto j
	}
	fD = 0
	Fn10898(m, uQ, fD, fD, fD)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	uR = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < uR {
		goto a4
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = uS
	if uS != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
a4:
	uT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = uT
	cy = fD
	cz = jz
	cA = d
	cB = c
	cC = fC
	cD = uT
	goto n
dN:
	jA = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	uH = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < uH {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(jA))) = uH + 1
dO:
	uI = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < uI {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(jB))) = uI + 1
dP:
	uJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < uJ {
		goto a5
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = uK
	if uK != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a5:
	dF = jB
	uL = b + 28
	uM = 2
	goto a2
a6:
	aH = 0
	bL = aH
	bM = aH
	bN = 1680
	bO = d
	bP = c
	bQ = aH
	bR = aH
	aI = aN
	bS = aH
	bT = aH
	bU = aH
	bV = aH
	bW = aH
	goto i
a7:
	uA = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = EV
	EW = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = EW
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fA
	uB = *(*int32)(unsafe.Add(a, uint32(fA)+16))
	EX = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	EY = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	uC = Fn11093(m, b+80, 4, EX+EY+28, uB<<25>>31+int32(uint32(uB)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = uC
	if uC == 0 {
		goto a6
	}
	uD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < uD {
		goto a8
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = uE
	if uE != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a8:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	uF = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < uF {
		goto a9
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = uG
	if uG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
a9:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fB
	jz = 1681
	EZ = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[58])))
	a9 = Fn10859(m, E0)
	a = m.M
	if a9 == fB {
		bI = jz
		bJ = fC
		bK = fB
		goto j
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	E2 = m.G32
	if E1 == E2 {
		goto dN
	}
	dF = a9
	uL = b + 32
	uM = -2147483647
	goto a2
w:
	ut = *(*int32)(unsafe.Add(a, uint32(bs)+92))
	fz = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(ut))) = fy
	if fz == 0 {
		goto ac
	}
	uu = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < uu {
		goto ac
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = uv
	if uv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
ac:
	if bH == 0 {
		goto ad
	}
	uw = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < uw {
		goto ad
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ux
	if ux != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ad:
	dE = 0
	if bF == dE {
		ak = dE
		al = bG
		am = d
		an = c
		goto e
	}
	uy = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < uy {
		ak = dE
		al = bG
		am = d
		an = c
		goto e
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = uz
	if uz != 0 {
		ak = dE
		al = bG
		am = d
		an = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	ak = dE
	al = bG
	am = d
	an = c
	goto e
ae:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == n {
		fk = 1
		goto af
	}
	Ee = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	Ef = *(*int32)(unsafe.Add(a, uint32(Ee)+84))
	if -1 < Ef {
		goto ag
	}
	Eg = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if Eg&64 == 0 {
		goto ag
	}
	Eh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	s6 = *(*int32)(unsafe.Add(a, uint32(Eh)+84))
	if -1 < s6 {
		goto ba
	}
	Ei = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if Ei&64 == 0 {
		goto ba
	}
	s7 = 1
	if aa == n {
		dt = s7
		goto p
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aa)+172))
	if jf == 0 {
		goto dQ
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(jf)+8))
	if 1 <= s8 {
		goto dR
	}
	tc = 0
dS:
	fk = tc
af:
	tk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < tk {
		goto bb
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = tl
	if tl != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bb:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fm == 0 {
		goto bc
	}
	Er = *(*int32)(unsafe.Add(a, uint32(fm)+20))
	if Er == cq {
		goto bc
	}
	Es = m.Env.PyException_SetTraceback(m, fm, cq)
	a = m.M
bc:
	fn = *(*int32)(unsafe.Add(a, uint32(bs)+88))
	*(*int32)(unsafe.Add(a, uint32(bs)+88)) = fm
	if fn == 0 {
		goto ah
	}
	tm = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < tm {
		goto ah
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = tn
	if tn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
ah:
	if fl == 0 {
		goto ai
	}
	to = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < to {
		goto ai
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = tp
	if tp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
ai:
	if cq == 0 {
		goto aj
	}
	tq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < tq {
		goto aj
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = tr
	if tr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aj:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jq
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jq
	if fk != 0 {
		goto dT
	}
	bF = ar
	bG = 1686
	fy = aP
	bH = aQ
	goto w
f:
	cy = ay
	cz = az
	cA = aA
	cB = aB
	cC = 0
	cD = aC
	goto n
dK:
	fR = 0
	j5 = m.Env.PyObject_Size(m, l1)
	a = m.M
	if j5 != -1 {
		goto dU
	}
	jD = 1664
	goto ab
dL:
	vW = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	vX = m.G32
	if vW == vX {
		goto dV
	}
	cQ = aM
	jY = b + 84
	jZ = -2147483647
dW:
	vY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vY
	vZ = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v0
	cR = Fn10857(m, cQ, jY, jZ)
	a = m.M
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn10823(m, v1)
	a = m.M
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < j1 {
		goto bd
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = j2
	if j2 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bd:
	if cR != 0 {
		goto dX
	}
	fQ = 0
	ay = fQ
	az = cP
	aA = fQ
	aB = fQ
	aC = j0
	goto f
dV:
	fO = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	jU = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < jU {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = jU + 1
dY:
	jV = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < jV {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = jV + 1
dZ:
	jW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jW {
		goto be
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jX
	if jX != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
be:
	cQ = fP
	jY = b + 80
	jZ = 2
	goto dW
dX:
	bX = 0
	Fn10898(m, cR, bX, bX, bX)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < j3 {
		cw = bX
		cx = cP
		goto m
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = j4
	if j4 != 0 {
		cw = bX
		cx = cP
		goto m
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	cw = bX
	cx = cP
	goto m
dU:
	if j5 < 46 {
		goto d0
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j6 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j6 + 1
d1:
	j7 = m.Env.PyObject_Size(m, l1)
	a = m.M
	if j7 != -1 {
		goto d2
	}
	fE = l1
	fF = 1666
	goto v
d0:
	xd = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[62])))
	xe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(xe)+72))
	if ll == 0 {
		goto d3
	}
	xf = m.T0[ll].(func(*base.Module, int32, int32) int32)(m, l0, lk)
	a = m.M
	B = xf
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	lm = 1674
	if B == 0 {
		jD = lm
		goto ab
	}
	ln = *(*int32)(unsafe.Add(a, uint32(B)+4))
	xh = m.G11
	xi = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[63])))
	if ln != xh {
		goto d5
	}
	gf = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if gf&1 == 0 {
		goto d6
	}
	lo = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < lo {
		cW = B
		d = b0
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = lo + 1
	xj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cW = xj
	d = b0
bf:
	lt = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < lt {
		goto bg
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = lu
	if lu != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l1
	lv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < lv {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = lv + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	lw = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xt
	cX = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cX
	if cX == 0 {
		goto d8
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lx {
		ly = cX
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = lx + 1
	xu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ly = xu
d9:
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[66])))
	c = m.Env.PyObject_VectorcallMethod(m, xw, b+80, int32(-2147483646), ly)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d4 == 0 {
		goto ak
	}
	lz = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < lz {
		goto ak
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = lA
	if lA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lB = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < lB {
		goto bh
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = lC
	if lC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if c != 0 {
		goto ea
	}
d8:
	uU = 0
	uV = 1675
	uW = d
	goto a1
d2:
	if 101 <= j7 {
		goto eb
	}
	bY = l1
ec:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kT
	kU = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[67])))
	ga = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[58])))
	wY = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	cU = m.Env.X_PyDict_GetItem_KnownHash(m, wX, ga, wY)
	a = m.M
	if cU == kT {
		goto ed
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < kV {
		ac = cU
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = kV + 1
	ac = cU
bi:
	w2 = m.G1
	kY = 0
	d1 = m.Env.PyObject_Repr(m, bY)
	a = m.M
	if d1 == kY {
		goto a0
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[68])))
	w4 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	w5 = m.G15
	if w4 == w5 {
		bZ = d1
		goto ee
	}
	kZ = Fn11050(m, d1, w3)
	a = m.M
	if kZ == 0 {
		goto a0
	}
	bZ = kZ
ee:
	w6 = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[69])))
	k0 = m.Env.PyUnicode_Concat(m, w7, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k0
	if k0 != 0 {
		goto ef
	}
	uX = bZ
	uY = 1668
	goto aZ
eb:
	j8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+56))
	if j9 == 0 {
		goto eg
	}
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	if ka != 0 {
		goto eh
	}
eg:
	v2 = *(*int32)(unsafe.Add(a, uint32(j8)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v2
	v3 = m.G1
	v4 = m.G26
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	v6 = m.Env.PyErr_Format(m, v5, v3+62991, b)
	a = m.M
	fE = l1
	fF = 1667
	goto v
eh:
	fS = 1667
	v7 = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[70])))
	A = m.T0[ka].(func(*base.Module, int32, int32) int32)(m, l1, v8)
	a = m.M
	if A == 0 {
		fE = l1
		fF = fS
		goto v
	}
	fT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	v9 = m.G15
	if fT != v9 {
		goto ei
	}
	kb = *(*int32)(unsafe.Add(a, uint32(A)))
	if kb <= 1073741823 {
		goto ej
	}
	p = A
al:
	fV = m.Env.PyObject_Size(m, l1)
	a = m.M
	if fV == -1 {
		goto aV
	}
	dS = fV + -90
	cS = b + 95
ek:
	wm = m.G1
	kf = 100
	kg = base.I32_div_s(dS, kf)
	kh = dS - kg*kf
	ki = kh >> 31
	dT = kh ^ ki - ki
	wn = int32(*(*uint16)(unsafe.Add(a, uint32(wm+610464+dT<<1))))
	*(*uint16)(unsafe.Add(a, uint32(cS+-3))) = uint16(wn)
	kj = cS + -2
	if 198 < uint32(dS+99) {
		dS = kg
		cS = kj
		goto ek
	}
	kk = cS + -3
	wo = base.B2i32(uint32(dT) < 10)
	if uint32(dT) < 10 {
		goto el
	}
	fW = kk
em:
	kl = b + 94 - fW
	if 89 < fV {
		dU = fW
		ab = kl
		goto en
	}
	if uint32(dT) < 10 {
		goto eo
	}
	fX = cS + -4
ep:
	wp = 45
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(wp)
	dU = fX
	ab = kl + 1
en:
	if ab == 1 {
		goto eq
	}
	fY = 0
	if fY < ab {
		goto er
	}
	dV = fY
es:
	br = m.Env.PyUnicode_New(m, dV, int32(127))
	a = m.M
	if br != 0 {
		goto et
	}
	ap = 0
	ao = b
	aK = p
	aL = l1
	cE = fS
	cF = fY
	cG = ap
	cH = ap
	cI = ap
	cJ = ap
	cK = ap
	cL = ap
	cM = ap
	cN = ap
	cO = ap
	goto o
bj:
	if 1073741823 < fU {
		p = dR
		goto al
	}
	ke = fU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ke
	if ke != 0 {
		p = dR
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = dR
	goto al
ei:
	wa = m.G11
	if fT != wa {
		goto eu
	}
	wb = m.G11
	wc = *(*int32)(unsafe.Add(a, uint32(wb)+44))
	wd = m.T0[wc].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	dQ = wd
bk:
	if dQ != 0 {
		goto ev
	}
	kd = 0
	fG = kd
	fH = 1667
	fI = A
	fJ = kd
	goto u
ej:
	kc = kb + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = kc
	dR = A
	fU = kc
	goto bj
eu:
	we = m.G12
	if fT == we {
		wf = m.G12
		wg = *(*int32)(unsafe.Add(a, uint32(wf)+44))
		wh = m.T0[wg].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		dQ = wh
		goto bk
	}
	wi = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[68])))
	wk = m.Env.PyObject_Format(m, A, wj)
	a = m.M
	dQ = wk
	goto bk
ev:
	wl = *(*int32)(unsafe.Add(a, uint32(A)))
	dR = dQ
	fU = wl
	goto bj
el:
	fW = kj
	goto em
eo:
	fX = kk
	goto ep
x:
	kw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+56))
	if kx == 0 {
		goto ew
	}
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+4))
	if ky != 0 {
		goto ex
	}
ew:
	wx = *(*int32)(unsafe.Add(a, uint32(kw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = wx
	wy = m.G1
	wz = m.G26
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	wB = m.Env.PyErr_Format(m, wA, wy+62991, b+16)
	a = m.M
	kz = 0
	u3 = l1
	u4 = p
	u5 = 1667
	u6 = kz
	u7 = kz
	u8 = b + 108
	u9 = E
	goto aX
eq:
	ww = int32(*(*int8)(unsafe.Add(a, uint32(dU))))
	kv = m.Env.PyUnicode_FromOrdinal(m, ww)
	a = m.M
	if kv == 0 {
		goto aV
	}
	E = kv
	goto x
et:
	dW = dV - ab
	km = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if km&32 == 0 {
		goto ey
	}
	if km&64 != 0 {
		goto ez
	}
	kn = 28
eA:
	dX = br + kn
eB:
	if dW < 1 {
		goto bl
	}
	if dW == 0 {
		goto bl
	}
	base.MemoryFill(m, dX, int32(32), dW)
bl:
	if ab < 1 {
		E = br
		goto x
	}
	ko = ab & 3
	if uint32(ab) < 4 {
		f0 = 0
		goto eC
	}
	dY = 0
eD:
	dZ = dX + dW + dY
	d0 = dU + dY
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	*(*uint8)(unsafe.Add(a, uint32(dZ))) = uint8(wr)
	kp = 1
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(d0+kp))))
	*(*uint8)(unsafe.Add(a, uint32(dZ+kp))) = uint8(ws)
	kq = 2
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(d0+kq))))
	*(*uint8)(unsafe.Add(a, uint32(dZ+kq))) = uint8(wt)
	kr = 3
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(d0+kr))))
	*(*uint8)(unsafe.Add(a, uint32(dZ+kr))) = uint8(wu)
	fZ = dY + 4
	if ab&2147483644 != fZ {
		dY = fZ
		goto eD
	}
	if ko == 0 {
		E = br
		goto x
	}
	f0 = fZ
eC:
	f1 = dU + f0
	f2 = dX + (f0 + dV - ab)
	ks = ko
eE:
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
	*(*uint8)(unsafe.Add(a, uint32(f2))) = uint8(wv)
	kt = 1
	ku = ks + -1
	if ku != 0 {
		f1 = f1 + kt
		f2 = f2 + kt
		ks = ku
		goto eE
	}
	E = br
	goto x
er:
	dV = ab
	goto es
ey:
	wq = *(*int32)(unsafe.Add(a, uint32(br)+28))
	dX = wq
	goto eB
ez:
	kn = 20
	goto eA
ex:
	wC = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[71])))
	aq = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, l1, wD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	f3 = 0
	f4 = 1667
	if aq == f3 {
		fG = p
		fH = f4
		fI = E
		fJ = f3
		goto u
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	wE = m.G15
	if f5 != wE {
		goto eF
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if kA < 1073741824 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
eH:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kB = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < kB {
		goto bm
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = kC
	if kC != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
bm:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f7
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f8
	kD = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wR
	wS = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = wS
	kE = *(*int32)(unsafe.Add(a, uint32(f7)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	kF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	wT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	wU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	wV = *(*int32)(unsafe.Add(a, uint32(f7)+8))
	kG = 25
	kH = 31
	kI = 2
	kJ = 7
	kK = Fn11093(m, b+80, 5, wT+wU+wV+15, kE<<(uint(kG)%32)>>(uint(kH)%32)+int32(uint32(kE)>>(uint(kI)%32))&kJ|(kF<<(uint(kG)%32)>>(uint(kH)%32)+int32(uint32(kF)>>(uint(kI)%32))&kJ))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kK
	if kK == f8 {
		fG = p
		fH = f4
		fI = E
		fJ = f8
		goto u
	}
	kL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kL {
		goto bn
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kM
	if kM != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bn:
	kN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kN {
		goto bo
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kO
	if kO != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bo:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	kP = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < kP {
		goto bp
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = kQ
	if kQ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	wW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < kR {
		goto bq
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = kS
	if kS != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bY = wW
	goto ec
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cT
	if cT == 0 {
		fG = p
		fH = f4
		fI = E
		fJ = f3
		goto u
	}
	goto eH
eF:
	wG = m.G11
	if f5 != wG {
		goto eI
	}
	wH = m.G11
	wI = *(*int32)(unsafe.Add(a, uint32(wH)+44))
	wJ = m.T0[wI].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	cT = wJ
	goto y
eG:
	*(*int32)(unsafe.Add(a, uint32(aq))) = kA + 1
	wF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cT = wF
	goto y
eI:
	wK = m.G12
	if f5 == wK {
		wL = m.G12
		wM = *(*int32)(unsafe.Add(a, uint32(wL)+44))
		wN = m.T0[wM].(func(*base.Module, int32) int32)(m, aq)
		a = m.M
		cT = wN
		goto y
	}
	wO = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[68])))
	wQ = m.Env.PyObject_Format(m, aq, wP)
	a = m.M
	cT = wQ
	goto y
ed:
	kW = m.Env.PyErr_Occurred(m)
	a = m.M
	if kW == 0 {
		goto eJ
	}
	wZ = m.G8
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	w1 = m.Env.PyErr_GivenExceptionMatches(m, kW, w0)
	a = m.M
	if w1 == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eJ:
	kX = Fn10871(m, ga)
	a = m.M
	if kX == 0 {
		goto aY
	}
	ac = kX
	goto bi
ef:
	k1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < k1 {
		goto br
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = k2
	if k2 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
br:
	w8 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	w9 = m.G32
	if w8 == w9 {
		goto eK
	}
	k7 = b + 32
	k8 = -2147483647
	cV = ac
eL:
	xa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = xa
	xb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = xb
	xc = Fn10857(m, cV, k7, k8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = xc
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d2 == 0 {
		goto am
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < k9 {
		goto am
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = la
	if la != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lb = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < lb {
		goto bs
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = lc
	if lc != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ld = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ld {
		goto bt
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = le
	if le != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bt:
	lf = 1668
	lg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if lg == 0 {
		cw = bY
		cx = lf
		goto m
	}
	d3 = 0
	Fn10898(m, lg, d3, d3, d3)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(b)+108))
	lh = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < lh {
		goto bu
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = li
	if li != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
bu:
	lj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lj
	ak = bY
	al = lf
	am = d3
	an = lj
	goto e
eK:
	gb = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	k3 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < k3 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = k3 + 1
eM:
	k4 = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < k4 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = k4 + 1
eN:
	k5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < k5 {
		goto bv
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = k6
	if k6 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bv:
	k7 = b + 28
	k8 = 2
	cV = gc
	goto eL
d3:
	xg = m.Env.PyObject_GetAttr(m, l0, lk)
	a = m.M
	B = xg
	goto d4
q:
	if b1 == 0 {
		jD = lm
		goto ab
	}
	cW = B
	d = b1
	goto bf
eO:
	lr = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if lp != 0 {
		goto eP
	}
	ls = lr
eQ:
	xs = m.Env.PyLong_FromLong(m, ls+1)
	a = m.M
	b1 = xs
	goto q
d5:
	xp = m.G12
	if ln != xp {
		goto eR
	}
	Fa = *(*float64)(unsafe.Add(a, uint32(B)+8))
	xq = m.Env.PyFloat_FromDouble(m, base.F64_add(Fa, float64(1)))
	a = m.M
	b1 = xq
	goto q
d6:
	lp = gf & 2
	lq = int32(uint32(gf) >> 3)
	if lq == 1 {
		goto eO
	}
	if lq != 2 {
		goto eS
	}
	E6 = int64(*(*uint32)(unsafe.Add(a, uint32(B)+16)))
	E7 = int64(*(*uint32)(unsafe.Add(a, uint32(B)+12)))
	vM = E6<<30 | E7
	if lp != 0 {
		goto eT
	}
	vN = vM
eU:
	xk = m.Env.PyLong_FromLongLong(m, vN+1)
	a = m.M
	b1 = xk
	goto q
eS:
	xl = m.G11
	xm = *(*int32)(unsafe.Add(a, uint32(xl)+48))
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	xo = m.T0[xn].(func(*base.Module, int32, int32) int32)(m, B, b0)
	a = m.M
	b1 = xo
	goto q
eT:
	vN = 0 - vM
	goto eU
eR:
	xr = m.Env.PyNumber_Add(m, B, b0)
	a = m.M
	b1 = xr
	goto q
eP:
	ls = 0 - lr
	goto eQ
ea:
	gh = 0
	lD = m.Env.PyObject_Size(m, c)
	a = m.M
	if lD == -1 {
		ak = gh
		al = 1679
		am = d
		an = c
		goto e
	}
	if 2 < lD {
		goto eV
	}
	aN = m.Env.PyUnicode_FromOrdinal(m, int32(51))
	a = m.M
	if aN != 0 {
		goto eW
	}
	ak = gh
	al = 1680
	am = d
	an = c
	goto e
eV:
	gj = Fn11145(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gj
	lF = 1684
	if gj == 0 {
		ak = gh
		al = lF
		am = d
		an = c
		goto e
	}
	lG = 0
	xB = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[74])))
	lH = m.Env.PySequence_Contains(m, gj, xC)
	a = m.M
	if lG <= lH {
		goto eX
	}
	lI = 0
	cy = lI
	cz = lF
	cA = d
	cB = c
	cC = lG
	cD = lI
	goto n
eW:
	xx = m.G1
	cY = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if cY == 0 {
		lE = 0
		u3 = lE
		u4 = lE
		u5 = 1680
		u6 = d
		u7 = c
		u8 = b + 76
		u9 = aN
		goto aX
	}
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[68])))
	xz = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	xA = m.G15
	if xz == xA {
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = cY
		fA = cY
		goto a7
	}
	gi = Fn11050(m, cY, xy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gi
	if gi != 0 {
		fA = gi
		goto a7
	}
	goto a6
eX:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	lJ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < lJ {
		goto bw
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = lK
	if lK != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
bw:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d5
	if lH != 1 {
		e = d5
		goto bx
	}
	bs = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	xD = *(*int32)(unsafe.Add(a, uint32(bs)+92))
	gl = xD
eY:
	aO = *(*int32)(unsafe.Add(a, uint32(gl)))
	if aO == 0 {
		goto eZ
	}
	xE = m.G5
	if aO != xE {
		goto e0
	}
eZ:
	lL = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	if lL != 0 {
		gl = lL
		goto eY
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	ar = cZ
	aP = cZ
	aQ = cZ
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	lO = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[67])))
	gm = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[75])))
	xH = *(*int32)(unsafe.Add(a, uint32(gm)+12))
	d7 = m.Env.X_PyDict_GetItem_KnownHash(m, xG, gm, xH)
	a = m.M
	if d7 == 0 {
		goto e2
	}
	lP = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < lP {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = lP + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d7
e4:
	xL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xM = m.G22
	if xL != xM {
		goto e5
	}
	lS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	xN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if lS <= xN>>1 {
		goto e6
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = lT
	xO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	xP = *(*int32)(unsafe.Add(a, uint32(xO+lT<<2)))
	d8 = xP
by:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d8
	bt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d8 == 0 {
		goto e7
	}
	xT = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	xU = m.G32
	if xT == xU {
		goto e8
	}
	d9 = b + 84
	aR = 0
	ea = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	xV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xV
	xW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	xX = Fn10857(m, xW, d9, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = xX
	if aR == 0 {
		goto ao
	}
	lY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < lY {
		goto ao
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = lZ
	if lZ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ao:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l2 = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < l2 {
		goto bz
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = l3
	if l3 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l4 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < l4 {
		goto bA
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = l5
	if l5 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eb != 0 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
z:
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = mp
	ed = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ed == mp {
		goto ap
	}
	mq = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < mq {
		goto ap
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = mr
	if mr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
ap:
	ee = *(*int32)(unsafe.Add(a, uint32(bs)+88))
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+88)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ee
	if ee == ef {
		goto aq
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gy
	ms = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < ms {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = ms + 1
fa:
	eg = *(*int32)(unsafe.Add(a, uint32(ee)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eg
	if eg == 0 {
		goto aq
	}
	mt = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < mt {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = mt + 1
aq:
	mu = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[67])))
	gz = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[58])))
	x6 = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	c1 = m.Env.X_PyDict_GetItem_KnownHash(m, x5, gz, x6)
	a = m.M
	if c1 == 0 {
		goto fb
	}
	mv = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < mv {
		n = c1
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = mv + 1
	n = c1
	goto ae
bB:
	ay = 0
	az = 1689
	aA = d
	aB = c
	aC = h
	goto f
A:
	ay = 0
	az = fh
	aA = d
	aB = c
	aC = fi
	goto f
bx:
	gO = 1695
	m9 = m.Env.PyObject_Size(m, c)
	a = m.M
	if m9 == -1 {
		ay = d5
		az = gO
		aA = d
		aB = c
		aC = e
		goto f
	}
	C = m.Env.PyLong_FromSsize_t(m, m9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	if C == 0 {
		ay = d5
		az = gO
		aA = d
		aB = c
		aC = e
		goto f
	}
	yR = m.G5
	if C == yR {
		goto bC
	}
	na = 1
	if C == d {
		c7 = na
		bu = C
		goto B
	}
	nb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	yS = m.G11
	if nb != yS {
		goto fc
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c4 != gP {
		goto fd
	}
	c5 = int32(uint32(c4) >> 3)
fe:
	if c5 == 0 {
		c7 = na
		bu = C
		goto B
	}
	if c5 == 1 {
		goto ff
	}
	nh = c5<<2 + 8
	gR = c5
	gS = C + nh
	gT = d + nh
fg:
	yT = *(*int32)(unsafe.Add(a, uint32(gS)))
	yU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = yT - yU
	if uint32(gR) < 2 {
		c6 = gU
		goto bD
	}
	ni = -4
	if gU == 0 {
		gR = gR + -1
		gS = gS + ni
		gT = gT + ni
		goto fg
	}
	c6 = gU
bD:
	if c6 != 0 {
		goto fh
	}
	c7 = 1
	bu = C
B:
	nl = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < nl {
		goto bE
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = nm
	if nm != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bE:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gW
	if c7 != 0 {
		goto fi
	}
	y2 = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)+uint32(_consts[63])))
	nn = 0
	gX = Fn10862(m, d, y3, nn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gX
	c8 = 1696
	if gX == nn {
		ay = gW
		az = c8
		aA = d
		aB = c
		aC = e
		goto f
	}
	y4 = m.G1
	y5 = Fn11176(m, gX)
	a = m.M
	y6 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[76])))
	no = Fn11050(m, y5, y6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = no
	if no == 0 {
		ay = gW
		az = c8
		aA = d
		aB = c
		aC = e
		goto f
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	np = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < np {
		goto bF
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = nq
	if nq != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
bF:
	nr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nr
	y7 = m.G1
	c9 = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if c9 != 0 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ay = nr
	az = c8
	aA = d
	aB = c
	aC = e
	goto f
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	lM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lM {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = lM + 1
fk:
	d6 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d6
	lN = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < lN {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = lN + 1
fl:
	xF = m.Env.PyException_GetTraceback(m, aO)
	a = m.M
	ar = xF
	aP = aO
	aQ = d6
	goto e1
bG:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mF = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < mF {
		goto bH
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = mG
	if mG != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	yn = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[77])))
	yo = m.G5
	gE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if gD == yo {
		goto fm
	}
	mH = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	yp = *(*int32)(unsafe.Add(a, uint32(mH)+84))
	yq = m.G15
	if mH == yq {
		goto bI
	}
	if yp&268435456 == 0 {
		goto bI
	}
fm:
	yr = m.Env.PyNumber_Remainder(m, gD, gE)
	a = m.M
	gF = yr
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gF
	gG = 1689
	if gF == 0 {
		fh = gG
		fi = h
		goto A
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mI = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < mI {
		goto bJ
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = mJ
	if mJ != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
bJ:
	mK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = mK
	yt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yu = m.G22
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if yt != yu {
		goto fo
	}
	mL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mL <= eh {
		goto bK
	}
	if eh <= mL>>1 {
		goto bK
	}
	mM = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < mM {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = mM + 1
fp:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eh + 1
	yv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(yv+eh<<2))) = c2
C:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mR = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < mR {
		goto bL
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = mS
	if mS != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	yz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yA = m.G11
	if yz != yA {
		goto fq
	}
	mT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if mT&1 == 0 {
		goto fr
	}
	mU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mU {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = mU + 1
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	ek = h
ft:
	yF = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[77])))
	yG = m.G5
	if gJ == yG {
		goto fu
	}
	mX = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	yH = *(*int32)(unsafe.Add(a, uint32(mX)+84))
	yI = m.G15
	if mX == yI {
		goto bM
	}
	if yH&268435456 == 0 {
		goto bM
	}
fu:
	yJ = m.Env.PyNumber_Remainder(m, gJ, ek)
	a = m.M
	gK = yJ
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gK
	gL = 1690
	if gK == 0 {
		fh = gL
		fi = h
		goto A
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mY = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < mY {
		goto bN
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = mZ
	if mZ != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
bN:
	m0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = m0
	yL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yM = m.G22
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if yL != yM {
		goto fw
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	el = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if m1 <= el {
		goto bO
	}
	if el <= m1>>1 {
		goto bO
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < m2 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = m2 + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = el + 1
	yN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(yN+el<<2))) = c3
D:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m7 = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < m7 {
		goto bP
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = m8
	if m8 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	e = h
	goto bx
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gB
	if gB == 0 {
		goto bB
	}
	goto bG
fy:
	yk = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[78])))
	ym = m.Env.PyNumber_And(m, aS, yl)
	a = m.M
	gB = ym
	goto bQ
bR:
	mB = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if mB&1 == 0 {
		goto fz
	}
	mC = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < mC {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = mC + 1
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	goto bG
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	if aS == 0 {
		goto bB
	}
	yh = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	yi = m.G11
	if yh != yi {
		goto fy
	}
	b2 = aS
	goto bR
fB:
	yg = m.Env.PyLong_FromLong(m, int32(uint32(gA)>>16))
	a = m.M
	aS = yg
	goto E
fC:
	yc = m.G11
	yd = *(*int32)(unsafe.Add(a, uint32(yc)+48))
	ye = *(*int32)(unsafe.Add(a, uint32(yd)+48))
	yf = m.T0[ye].(func(*base.Module, int32, int32) int32)(m, h, mi)
	a = m.M
	aS = yf
	goto E
ar:
	yb = m.Env.PyNumber_Rshift(m, h, mi)
	a = m.M
	aS = yb
	goto E
fD:
	my = gx & 2
	mz = int32(uint32(gx) >> 3)
	if mz == 1 {
		goto fE
	}
	if mz != 2 {
		goto fC
	}
	E8 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	E9 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	vO = E8<<30 | E9
	if my != 0 {
		goto fF
	}
	jO = vO
fG:
	if jO < 0 {
		goto ar
	}
	ya = m.Env.PyLong_FromLongLong(m, int64(uint64(jO)>>16))
	a = m.M
	aS = ya
	goto E
k:
	mm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mm
	ec = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ec == mm {
		goto z
	}
	mn = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < mn {
		goto z
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = mo
	if mo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	goto z
e2:
	lQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lQ == 0 {
		goto fH
	}
	xI = m.G8
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	xK = m.Env.PyErr_GivenExceptionMatches(m, lQ, xJ)
	a = m.M
	if xK == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fH:
	lR = Fn10871(m, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lR
	if lR == 0 {
		goto k
	}
	goto e4
e5:
	xS = Fn11264(m, c)
	a = m.M
	d8 = xS
	goto by
e6:
	xQ = m.G1
	xR = Fn11117(m, xQ+986164, c)
	a = m.M
	d8 = xR
	goto by
e7:
	if bt == 0 {
		goto k
	}
	mk = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mk {
		goto k
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ml
	if ml != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	goto k
e8:
	gn = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	lU = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < lU {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = lU + 1
fI:
	lV = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < lV {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = lV + 1
fJ:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gn
	gq = 2
	gr = b + 80
	lW = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < lW {
		d9 = gr
		aR = c0
		ea = gq
		goto an
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = lX
	if lX != 0 {
		d9 = gr
		aR = c0
		ea = gq
		goto an
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
	d9 = gr
	aR = c0
	ea = gq
	goto an
e9:
	xY = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[79])))
	xZ = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(xZ)+72))
	if l7 == 0 {
		goto fK
	}
	x0 = m.T0[l7].(func(*base.Module, int32, int32) int32)(m, eb, l6)
	a = m.M
	gu = x0
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gu
	if gu == 0 {
		goto k
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	l8 = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < l8 {
		goto bS
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = l9
	if l9 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
bS:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gw
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gw
	if aQ == gw {
		goto as
	}
	ma = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ma {
		goto as
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mb
	if mb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
as:
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mc
	if aP == mc {
		goto at
	}
	md = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < md {
		goto at
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = me
	if me != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
at:
	mf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mf
	if ar == mf {
		goto au
	}
	mg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mg {
		goto au
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mh
	if mh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	x2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x3 = m.G11
	x4 = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[80])))
	if x2 != x3 {
		goto ar
	}
	gx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gx&1 == 0 {
		goto fD
	}
	mj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mj {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = mj + 1
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	b2 = h
	goto bR
fK:
	x1 = m.Env.PyObject_GetAttr(m, eb, l6)
	a = m.M
	gu = x1
	goto fL
fb:
	mw = m.Env.PyErr_Occurred(m)
	a = m.M
	if mw == 0 {
		goto bT
	}
	x7 = m.G8
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	x9 = m.Env.PyErr_GivenExceptionMatches(m, mw, x8)
	a = m.M
	if x9 != 0 {
		goto fN
	}
	bF = ar
	bG = 1687
	fy = aP
	bH = aQ
	goto w
bT:
	mx = Fn10871(m, gz)
	a = m.M
	if mx != 0 {
		n = mx
		goto ae
	}
	bF = ar
	bG = 1687
	fy = aP
	bH = aQ
	goto w
fN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bT
fE:
	mA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if my != 0 {
		goto fO
	}
	gA = mA
fP:
	if 0 <= gA {
		goto fB
	}
	goto ar
fF:
	jO = 0 - vO
	goto fG
fO:
	gA = 0 - mA
	goto fP
fz:
	mD = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if mB&2 == 0 {
		mE = mD
		goto fQ
	}
	mE = 1073741824 - mD
fQ:
	yj = m.Env.PyLong_FromLong(m, mE&65535)
	a = m.M
	gB = yj
	goto bQ
bI:
	ys = m.Env.PyUnicode_Format(m, gD, gE)
	a = m.M
	gF = ys
	goto fn
fo:
	yx = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	mO = 0
	ei = m.Env.PyObject_VectorcallMethod(m, yy, b+80, int32(-2147483646), mO)
	a = m.M
	if ei == mO {
		bI = gG
		bJ = mK
		bK = h
		goto j
	}
	mP = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < mP {
		goto C
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = mQ
	if mQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
	goto C
bK:
	mN = 0
	yw = m.Env.PyList_Append(m, c, c2)
	a = m.M
	if yw < mN {
		bI = gG
		bJ = mN
		bK = h
		goto j
	}
	goto C
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ej
	if ej != 0 {
		ek = ej
		goto ft
	}
	ay = 0
	az = 1690
	aA = d
	aB = c
	aC = h
	goto f
fq:
	yC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[78])))
	yE = m.Env.PyNumber_And(m, h, yD)
	a = m.M
	ej = yE
	goto bU
fr:
	mV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if mT&2 == 0 {
		mW = mV
		goto fR
	}
	mW = 1073741824 - mV
fR:
	yB = m.Env.PyLong_FromLong(m, mW&65535)
	a = m.M
	ej = yB
	goto bU
bM:
	yK = m.Env.PyUnicode_Format(m, gJ, ek)
	a = m.M
	gK = yK
	goto fv
fw:
	yP = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	m4 = 0
	em = m.Env.PyObject_VectorcallMethod(m, yQ, b+80, int32(-2147483646), m4)
	a = m.M
	if em == m4 {
		bI = gL
		bJ = m0
		bK = h
		goto j
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < m5 {
		goto D
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = m6
	if m6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
	goto D
bO:
	m3 = 0
	yO = m.Env.PyList_Append(m, c, c3)
	a = m.M
	if yO < m3 {
		bI = gL
		bJ = m3
		bK = h
		goto j
	}
	goto D
F:
	c7 = base.B2i32(en < 1)
	bu = C
	goto B
ff:
	y0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	y1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c6 = y0 - y1
	goto bD
bV:
	nj = 0
	if gV < nj {
		bI = gO
		bJ = nj
		bK = e
		goto j
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c7 = base.B2i32(gV == 0)
	bu = yZ
	goto B
bC:
	yX = m.Env.PyObject_RichCompare(m, C, d, int32(4))
	a = m.M
	yY = Fn11078(m, yX)
	a = m.M
	gV = yY
	goto bV
fc:
	yV = m.G12
	if nb != yV {
		goto bC
	}
	yW = Fn11098(m, C, d)
	a = m.M
	gV = yW
	goto bV
fd:
	nc = 3
	gQ = c4 & nc
	nd = gP & nc
	if !(uint32(gQ) <= uint32(nd)) {
		en = -1
		goto F
	}
	if !(uint32(nd) <= uint32(gQ)) {
		en = 1
		goto F
	}
	ne = 3
	nf = int32(uint32(c4) >> (uint(ne) % 32))
	ng = (nf - int32(uint32(gP)>>(uint(ne)%32))) * (1 - gQ)
	if ng != 0 {
		en = ng
		goto F
	}
	c5 = nf
	goto fe
fh:
	if c4&2 != 0 {
		goto fS
	}
	nk = c6
fT:
	en = nk
	goto F
fS:
	nk = 0 - c6
	goto fT
l:
	s5 = 0
	r = s5
	s = bB
	t = d
	u = c
	v = s5
	w = bC
	x = e
	y = bD
	goto b
fi:
	zn = m.G5
	nQ = *(*int32)(unsafe.Add(a, uint32(zn)))
	if 1073741823 < nQ {
		goto fU
	}
	zo = m.G5
	*(*int32)(unsafe.Add(a, uint32(zo))) = nQ + 1
fU:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hc
	nR = m.Env.PyObject_Size(m, c)
	a = m.M
	b3 = 1702
	zp = m.G5
	if nR == -1 {
		bB = b3
		bC = hc
		bD = zp
		goto l
	}
	hd = m.Env.PyLong_FromSsize_t(m, nR+-1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hd
	zq = m.G5
	if hd == 0 {
		bB = b3
		bC = hc
		bD = zq
		goto l
	}
	zr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = zr
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hd
	nS = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zs
	nT = b + 84
	zt = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[82])))
	zu = m.G20
	he = *(*int32)(unsafe.Add(a, uint32(zu)+4))
	if zt != he {
		goto fV
	}
	nU = 24
fW:
	zx = m.G20
	nV = *(*int32)(unsafe.Add(a, uint32(zx+nU)))
	if nV == 0 {
		goto bW
	}
	zy = m.G20
	zz = m.T0[nV].(func(*base.Module, int32, int32, int32, int32) int32)(m, zy, nT, -2147483646, 0)
	a = m.M
	nW = zz
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nW
	et = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if et == 0 {
		goto av
	}
	nX = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < nX {
		goto av
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = nY
	if nY != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
av:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eu
	hf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nZ = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < nZ {
		goto bX
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = n0
	if n0 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
bX:
	n1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n1
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	zC = m.G5
	if n2 == n1 {
		bB = b3
		bC = eu
		bD = zC
		goto l
	}
	hg = m.Env.PyObject_GetIter(m, n2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hg
	zD = m.G5
	if hg == 0 {
		bB = b3
		bC = eu
		bD = zD
		goto l
	}
	zE = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(zE)+112))
	zF = m.G5
	if hh == 0 {
		bB = b3
		bC = eu
		bD = zF
		goto l
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n3 = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < n3 {
		goto bY
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = n4
	if n4 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
bY:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hj
	zG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hk = m.T0[hh].(func(*base.Module, int32) int32)(m, zG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hk
	zH = m.G5
	if hk == hj {
		f = hj
		g = zH
		goto bZ
	}
	zI = m.G5
	hl = 0
	hm = hk
	hn = zI
	db = hl
	o = hm
	aT = hn
fY:
	if db == 0 {
		goto aw
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < n5 {
		goto aw
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = n6
	if n6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
aw:
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n7
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+52))
	oa = *(*int32)(unsafe.Add(a, uint32(n8)+56))
	if oa == n7 {
		goto b0
	}
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+4))
	if ob == 0 {
		goto b0
	}
	zJ = m.T0[ob].(func(*base.Module, int32, int32) int32)(m, c, o)
	a = m.M
	ad = zJ
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	oc = 0
	if ad != 0 {
		goto fZ
	}
	ox = oc
	oy = 0
f0:
	de = 0
	ao = b
	aK = de
	aL = ox
	cE = 1703
	cF = d
	cG = c
	cH = o
	cI = oy
	cJ = e
	cK = de
	cL = de
	cM = aT
	cN = de
	cO = de
	goto o
fj:
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[68])))
	y9 = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	za = m.G15
	if y9 != za {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c9
	eo = c9
f2:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g0
	ns = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = zb
	zc = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = zc
	nt = *(*int32)(unsafe.Add(a, uint32(g0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eo
	zd = *(*int32)(unsafe.Add(a, uint32(g0)+8))
	ze = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	nu = *(*int32)(unsafe.Add(a, uint32(eo)+16))
	nv = 25
	nw = 31
	nx = 2
	ny = 7
	nz = Fn11093(m, b+80, 4, zd+ze+29, nu<<(uint(nv)%32)>>(uint(nw)%32)+int32(uint32(nu)>>(uint(nx)%32))&ny|(nt<<(uint(nv)%32)>>(uint(nw)%32)+int32(uint32(nt)>>(uint(nx)%32))&ny))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nz
	if nz == 0 {
		fh = c8
		fi = e
		goto A
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nA = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < nA {
		goto b2
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = nB
	if nB != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
b2:
	nC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nC
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nD = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < nD {
		goto b3
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = nE
	if nE != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
b3:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g3
	ep = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g3
	zf = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[58])))
	da = Fn10859(m, zg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = da
	g4 = 1697
	if da == g3 {
		bB = g4
		bC = ep
		bD = nC
		goto l
	}
	zh = *(*int32)(unsafe.Add(a, uint32(da)+4))
	zi = m.G32
	if zh == zi {
		goto f3
	}
	eq = b + 32
	er = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ep
	zj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = zj
	zk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	zl = Fn10857(m, zk, eq, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = zl
	zm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn10823(m, zm)
	a = m.M
	nJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nJ
	ha = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nK = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < nK {
		goto b4
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = nL
	if nL != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
b4:
	nM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if nN == nM {
		bB = g4
		bC = ep
		bD = nJ
		goto l
	}
	es = 0
	Fn10898(m, nN, es, es, es)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nO = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < nO {
		goto b5
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = nP
	if nP != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cy = es
	cz = g4
	cA = d
	cB = c
	cC = ep
	cD = e
	goto n
f1:
	gZ = Fn11050(m, c9, y8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gZ
	if gZ == 0 {
		fh = c8
		fi = e
		goto A
	}
	eo = gZ
	goto f2
f3:
	g5 = *(*int32)(unsafe.Add(a, uint32(da)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(da)+8))
	nF = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < nF {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(g5))) = nF + 1
f4:
	nG = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < nG {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(g6))) = nG + 1
f5:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g6
	g8 = 2
	g9 = b + 28
	nH = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < nH {
		eq = g9
		er = g8
		goto ax
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = nI
	if nI != 0 {
		eq = g9
		er = g8
		goto ax
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
	eq = g9
	er = g8
	goto ax
bW:
	zA = m.G20
	zB = m.Env.PyObject_VectorcallDict(m, zA, nT, int32(-2147483646), int32(0))
	a = m.M
	nW = zB
	goto fX
fV:
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(he)+85)))
	if zv&8 == 0 {
		goto bW
	}
	zw = *(*int32)(unsafe.Add(a, uint32(he)+28))
	nU = zw
	goto fW
G:
	jE = b
	jF = 0
	jG = 1715
	jH = d
	jI = c
	jJ = f
	jK = fg
	jL = e
	jM = g
	jN = g
	goto aU
b6:
	N = b
	O = 0
	P = 1716
	Q = d
	R = c
	S = f
	T = s4
	U = e
	V = g
	W = g
	X = q
	goto d
H:
	N = b
	O = 0
	P = fc
	Q = d
	R = c
	S = f
	T = fd
	U = e
	V = g
	W = fe
	X = ff
	goto d
ay:
	s3 = 0
	bc = b
	bd = s3
	be = qK
	bf = d
	bg = c
	bh = f
	bi = cb
	bj = e
	bk = s3
	bl = je
	bm = g
	bn = i
	bo = Y
	goto h
b7:
	s2 = 0
	ao = b
	aK = iw
	aL = s2
	cE = 1729
	cF = d
	cG = c
	cH = f
	cI = by
	cJ = e
	cK = s2
	cL = a1
	cM = g
	cN = i
	cO = K
	goto o
b8:
	bL = 0
	bM = s0
	bN = 1729
	bO = d
	bP = c
	bQ = f
	bR = by
	aI = s1
	bS = e
	bT = a1
	bU = g
	bV = i
	bW = K
	goto i
I:
	dn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11056(m, dn, b+64, b+68, b+72)
	a = m.M
	CW = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[85])))
	rw = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < rw {
		cg = iH
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(iH))) = rw + 1
	CX = m.G1
	CY = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[85])))
	cg = CY
f6:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e2
	CZ = m.G20
	C0 = Fn10857(m, CZ, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C0
	C1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10823(m, C1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e2
	e3 = 1750
	rx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if rx == e2 {
		j = e3
		k = f
		l = cg
		goto a
	}
	iI = m.Env.PyObject_GetIter(m, rx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iI
	if iI == 0 {
		j = e3
		k = f
		l = cg
		goto a
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(iI)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(C2)+112))
	if iJ == 0 {
		j = e3
		k = f
		l = cg
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ry = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < ry {
		goto b9
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = rz
	if rz != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
b9:
	rA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = rA
	C3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iL = m.T0[iJ].(func(*base.Module, int32) int32)(m, C3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iL
	if iL == rA {
		ai = f
		a4 = cg
		goto ca
	}
	iM = f
	iN = iL
	iO = cg
	do = iM
	a3 = iN
	ch = iO
f7:
	if do == 0 {
		goto az
	}
	rB = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < rB {
		goto az
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = rC
	if rC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	C4 = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[80])))
	bA = Fn11265(m, ch, C5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	if bA != 0 {
		goto f8
	}
	j = 1751
	k = a3
	l = ch
a:
	DF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10823(m, DF)
	a = m.M
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cm
	DG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10823(m, DG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cm
	Fn10823(m, cm)
	a = m.M
	DH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn10823(m, DH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cm
	DI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10823(m, DI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	DJ = m.G39
	DK = *(*int32)(unsafe.Add(a, uint32(DJ)))
	DL = Fn11063(m, dn, DK)
	a = m.M
	if DL == cm {
		sY = j
		goto f9
	}
	su = m.G1
	Fn10864(m, su+51557, j, su+1359)
	a = m.M
	Fn11062(m, dn, b+108, b+60, b+76)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	sv = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < sv {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = sv + 1
ga:
	e5 = 0
	DM = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[58])))
	Z = Fn10859(m, DN)
	a = m.M
	if Z == e5 {
		e8 = e5
		e9 = e5
		fa = e5
		goto aA
	}
	DO = m.G1
	e6 = m.Env.PyObject_Str(m, cn)
	a = m.M
	if e6 == 0 {
		goto cb
	}
	DP = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[68])))
	DQ = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	DR = m.G15
	if DQ == DR {
		ax = e6
		goto gb
	}
	sw = Fn11050(m, e6, DP)
	a = m.M
	if sw == 0 {
		goto cb
	}
	ax = sw
gb:
	DS = m.G1
	e7 = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if e7 == 0 {
		goto cc
	}
	DT = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[68])))
	DU = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	DV = m.G15
	if DU == DV {
		a6 = e7
		goto gc
	}
	sx = Fn11050(m, e7, DT)
	a = m.M
	if sx == 0 {
		goto cc
	}
	a6 = sx
gc:
	DW = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = DX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	sy = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	DY = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	DZ = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	sz = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	sA = 25
	sB = 31
	sC = 2
	sD = 7
	dr = Fn11093(m, b+80, 3, DY+DZ+4, sz<<(uint(sA)%32)>>(uint(sB)%32)+int32(uint32(sz)>>(uint(sC)%32))&sD|(sy<<(uint(sA)%32)>>(uint(sB)%32)+int32(uint32(sy)>>(uint(sC)%32))&sD))
	a = m.M
	if dr != 0 {
		goto gd
	}
	e8 = Z
	e9 = ax
	fa = a6
aA:
	fb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	Fn10823(m, a7)
	a = m.M
	Fn10823(m, fa)
	a = m.M
	Fn10823(m, e8)
	a = m.M
	Fn10823(m, e9)
	a = m.M
	D4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10823(m, D4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	Fn11229(m, fb, b+48, b+52, b+56)
	a = m.M
	Fn11062(m, fb, b+36, b+40, b+44)
	a = m.M
	sW = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < sW {
		goto cd
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = sX
	if sX != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cd:
	D5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	D6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	D7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11057(m, fb, D5, D6, D7)
	a = m.M
	D8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	D9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ea = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10888(m, fb, D8, D9, Ea)
	a = m.M
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	sY = 1759
f9:
	Eb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Ec = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ed = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn11057(m, dn, Eb, Ec, Ed)
	a = m.M
	sZ = 0
	bc = b
	bd = sZ
	be = sY
	bf = d
	bg = c
	bh = k
	bi = sZ
	bj = e
	bk = l
	bl = cd
	bm = g
	bn = ce
	bo = cf
	goto h
ce:
	a0 = Fn11145(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	qv = 1721
	if a0 != 0 {
		goto ge
	}
	N = b
	O = eD
	P = qv
	Q = d
	R = c
	S = f
	T = 0
	U = e
	V = g
	W = i
	X = q
	goto d
cf:
	if qd == 0 {
		i = D
		goto ce
	}
	BS = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[87])))
	qe = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < qe {
		aZ = h5
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(h5))) = qe + 1
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[87])))
	aZ = BU
gf:
	qf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = qf
	BV = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[58])))
	av = Fn10859(m, BW)
	a = m.M
	if av != 0 {
		goto gg
	}
	N = b
	O = qf
	P = 1720
	Q = d
	R = c
	S = f
	T = aZ
	U = e
	V = g
	W = D
	X = q
	goto d
c:
	jE = b
	jF = 0
	jG = F
	jH = d
	jI = c
	jJ = G
	jK = H
	jL = e
	jM = I
	jN = J
	goto aU
cg:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oE = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < oE {
		goto ch
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = oF
	if oF != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
ch:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eA
	Ad = m.G5
	if g == Ad {
		goto gh
	}
	oG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < oG {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = oG + 1
gi:
	hw = 0
	oH = m.Env.PyObject_Size(m, c)
	a = m.M
	if oH == -1 {
		fg = hw
		goto G
	}
	hx = m.Env.PyLong_FromSsize_t(m, oH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hx
	if hx == 0 {
		fg = hw
		goto G
	}
	oI = Fn11165(m, hx, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oI
	if oI == 0 {
		fg = hw
		goto G
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oJ = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < oJ {
		goto ci
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = oK
	if oK != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
ci:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eB
	Ae = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Ag = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[63])))
	oL = Fn10862(m, Af, Ag, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = oL
	if oL == eB {
		fg = eB
		goto G
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oM = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < oM {
		goto cj
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = oN
	if oN != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
cj:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	aV = Fn11145(m, c, b4, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	if aV == b4 {
		s4 = b4
		goto b6
	}
	Ah = m.G33
	if aV == Ah {
		goto ck
	}
	Ai = m.G34
	if aV == Ai {
		goto ck
	}
	Aj = m.G5
	if aV != Aj {
		goto gj
	}
ck:
	Ak = m.G33
	eC = aV
	oQ = base.B2i32(aV != Ak)
gk:
	oR = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < oR {
		goto cl
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = oS
	if oS != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
cl:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eD
	if oQ == eD {
		i = g
		goto ce
	}
	Am = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[63])))
	D = Fn10862(m, g, An, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	if D != 0 {
		goto gl
	}
	N = b
	O = eD
	P = 1717
	Q = d
	R = c
	S = f
	T = 0
	U = e
	V = g
	W = g
	X = q
	goto d
gm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cg
cm:
	r = oA
	s = oB
	t = d
	u = c
	v = oC
	w = 0
	x = e
	y = oD
	goto b
bZ:
	oz = m.Env.PyErr_Occurred(m)
	a = m.M
	if oz == 0 {
		goto cg
	}
	Aa = m.G37
	Ab = *(*int32)(unsafe.Add(a, uint32(Aa)))
	Ac = Fn10887(m, oz, Ab)
	a = m.M
	if Ac != 0 {
		goto gm
	}
	oA = 0
	oB = b3
	oC = f
	oD = g
	goto cm
b0:
	if n9 == 0 {
		goto gn
	}
	zK = *(*int32)(unsafe.Add(a, uint32(n9)+12))
	if zK != 0 {
		zL = Fn11224(m, c, o)
		a = m.M
		ad = zL
		goto b1
	}
gn:
	zM = Fn11225(m, c, o)
	a = m.M
	ad = zM
	goto b1
fZ:
	zN = m.G33
	if ad == zN {
		goto cn
	}
	zO = m.G34
	if ad == zO {
		goto cn
	}
	zP = m.G5
	if ad != zP {
		goto gp
	}
cn:
	zQ = m.G33
	ev = ad
	of = base.B2i32(ad != zQ)
gq:
	og = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < og {
		goto co
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = oh
	if oh != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
co:
	oi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oi
	if of == oi {
		dd = aT
		goto J
	}
	zS = m.G5
	if aT == zS {
		goto gr
	}
	zT = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[88])))
	zU = m.G5
	if ho == zU {
		goto gs
	}
	oj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	zV = *(*int32)(unsafe.Add(a, uint32(oj)+84))
	zW = m.G15
	if oj == zW {
		goto cp
	}
	if zV&268435456 == 0 {
		goto cp
	}
gs:
	zX = m.Env.PyNumber_Remainder(m, ho, l1)
	a = m.M
	bv = zX
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	if bv != 0 {
		goto gu
	}
	oA = oc
	oB = 1706
	oC = o
	oD = aT
	goto cm
gp:
	od = 0
	oe = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if !(od <= oe) {
		ox = 0
		oy = od
		goto f0
	}
	zR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ev = zR
	of = base.B2i32(oe == 0)
	goto gq
J:
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hu = m.T0[hh].(func(*base.Module, int32) int32)(m, z9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hu
	if hu != 0 {
		hl = o
		hm = hu
		hn = dd
		db = hl
		o = hm
		aT = hn
		goto fY
	}
	f = o
	g = dd
	goto bZ
gr:
	ou = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ou {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ou + 1
gv:
	z6 = m.G5
	ov = *(*int32)(unsafe.Add(a, uint32(z6)))
	if 1073741823 < ov {
		dd = o
		goto J
	}
	z7 = m.G5
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(z7))) = ow
	if ow != 0 {
		dd = o
		goto J
	}
	z8 = m.G5
	m.Env.X_Py_Dealloc(m, z8)
	a = m.M
	dd = o
	goto J
cp:
	zY = m.Env.PyUnicode_Format(m, ho, l1)
	a = m.M
	bv = zY
	goto gt
gu:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ew
	hp = 1707
	zZ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[58])))
	aU = Fn10859(m, z0)
	a = m.M
	if aU == ew {
		F = hp
		G = o
		H = bv
		I = aT
		J = ew
		goto c
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	z2 = m.G32
	if z1 == z2 {
		goto gw
	}
	bw = aU
	ex = -2147483647
	ey = b + 84
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bv
	z3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z3
	z4 = Fn10857(m, bw, ey, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z4
	z5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10823(m, z5)
	a = m.M
	oo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < op {
		goto cq
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = oq
	if oq != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cq:
	or = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if or == 0 {
		F = hp
		G = o
		H = bv
		I = aT
		J = oo
		goto c
	}
	ez = 0
	Fn10898(m, or, ez, ez, ez)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(b)+104))
	os = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < os {
		goto cr
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = ot
	if ot != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	r = ez
	s = hp
	t = d
	u = c
	v = o
	w = bv
	x = e
	y = aT
	goto b
gw:
	hq = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hq
	dc = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ok = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < ok {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(hq))) = ok + 1
gx:
	ol = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ol {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = ol + 1
gy:
	hr = 2
	hs = b + 80
	om = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < om {
		bw = dc
		ex = hr
		ey = hs
		goto aB
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = on
	if on != 0 {
		bw = dc
		ex = hr
		ey = hs
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	bw = dc
	ex = hr
	ey = hs
	goto aB
gh:
	oX = m.Env.PyObject_Size(m, c)
	a = m.M
	eE = 1734
	As = m.G5
	if oX != -1 {
		goto gz
	}
	r = 0
	s = eE
	t = d
	u = c
	v = f
	w = eA
	x = e
	y = As
	goto b
gj:
	oO = 0
	oP = m.Env.PyObject_IsTrue(m, aV)
	a = m.M
	if oP < oO {
		s4 = oO
		goto b6
	}
	Al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eC = Al
	oQ = base.B2i32(oP == 0)
	goto gk
gl:
	oT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < oT {
		goto cs
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = oU
	if oU != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	Ao = m.G33
	if D == Ao {
		goto ct
	}
	Ap = m.G34
	if D == Ap {
		goto ct
	}
	Aq = m.G5
	if D != Aq {
		goto gA
	}
ct:
	Ar = m.G33
	qd = base.B2i32(D == Ar)
	goto cf
gA:
	oV = 0
	oW = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if oV <= oW {
		qd = oW
		goto cf
	}
	N = b
	O = 0
	P = 1718
	Q = d
	R = c
	S = f
	T = oV
	U = e
	V = g
	W = D
	X = q
	goto d
gz:
	oY = m.Env.PyLong_FromSsize_t(m, oX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oY
	At = m.G5
	if oY == 0 {
		r = 0
		s = eE
		t = d
		u = c
		v = f
		w = eA
		x = e
		y = At
		goto b
	}
	Au = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[62])))
	Av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(Av)+72))
	if o0 == 0 {
		goto gB
	}
	Aw = m.T0[o0].(func(*base.Module, int32, int32) int32)(m, l0, oZ)
	a = m.M
	eF = Aw
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eF
	Ay = m.G5
	if eF != 0 {
		goto gD
	}
	r = 0
	s = eE
	t = d
	u = c
	v = f
	w = eA
	x = e
	y = Ay
	goto b
gB:
	Ax = m.Env.PyObject_GetAttr(m, l0, oZ)
	a = m.M
	eF = Ax
	goto gC
gD:
	o1 = 0
	Az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o2 = Fn11135(m, Az, eF)
	a = m.M
	AA = m.G5
	if !(o1 <= o2) {
		r = 0
		s = eE
		t = d
		u = c
		v = f
		w = o1
		x = e
		y = AA
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o3 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < o3 {
		goto cu
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = o4
	if o4 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	o5 = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < o5 {
		goto cv
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = o6
	if o6 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
cv:
	o7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o7
	if o2 == o7 {
		goto gE
	}
	AB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[89])))
	o8 = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < o8 {
		ae = hC
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = o8 + 1
	AC = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[89])))
	ae = AD
gF:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	AE = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[58])))
	as = Fn10859(m, AF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	hD = 1736
	AG = m.G5
	if as == df {
		F = hD
		G = f
		H = ae
		I = AG
		J = df
		goto c
	}
	AH = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[62])))
	AI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pa = *(*int32)(unsafe.Add(a, uint32(AI)+72))
	if pa == 0 {
		goto gG
	}
	AJ = m.T0[pa].(func(*base.Module, int32, int32) int32)(m, l0, o9)
	a = m.M
	hE = AJ
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hE
	AL = m.G5
	if hE == 0 {
		F = hD
		G = f
		H = ae
		I = AL
		J = df
		goto c
	}
	AM = m.G5
	aW = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aW == 0 {
		F = hD
		G = f
		H = ae
		I = AM
		J = df
		goto c
	}
	AN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = AN
	pb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < pb {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = pb + 1
gI:
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = l1
	pc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pc
	pd = m.Env.PyUnicode_Format(m, ae, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pd
	AO = m.G5
	if pd != 0 {
		goto gJ
	}
	eG = 0
	bL = eG
	bM = pc
	bN = 1736
	bO = d
	bP = c
	bQ = f
	bR = ae
	aI = aW
	bS = e
	bT = eG
	bU = AO
	bV = eG
	bW = eG
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	BR = m.G5
	r = ah
	s = at
	t = d
	u = c
	v = f
	w = au
	x = e
	y = BR
	goto b
gE:
	hJ = 0
	aX = Fn11145(m, c, hJ, hJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	pt = 1737
	AW = m.G5
	if aX != 0 {
		goto gK
	}
	r = 0
	s = pt
	t = d
	u = c
	v = f
	w = hJ
	x = e
	y = AW
	goto b
gG:
	AK = m.Env.PyObject_GetAttr(m, l0, o9)
	a = m.M
	hE = AK
	goto gH
gJ:
	pe = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < pe {
		goto cw
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = pf
	if pf != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cw:
	AP = *(*int32)(unsafe.Add(a, uint32(as)+4))
	AQ = m.G32
	if AP == AQ {
		goto gL
	}
	pk = b + 84
	dg = as
	pl = -2147483647
gM:
	AR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = AR
	AS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = AS
	AT = Fn10857(m, dg, pk, pl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = AT
	AU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10823(m, AU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	hG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pm = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < pm {
		goto cx
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = pn
	if pn != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	po = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < po {
		goto cy
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = pp
	if pp != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
cy:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hH
	pq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eI = 1736
	AV = m.G5
	if pq == hH {
		F = eI
		G = f
		H = ae
		I = AV
		J = hH
		goto c
	}
	b5 = 0
	Fn10898(m, pq, b5, b5, b5)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	pr = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < pr {
		ah = b5
		at = eI
		au = ae
		goto g
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = ps
	if ps != 0 {
		ah = b5
		at = eI
		au = ae
		goto g
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
	ah = b5
	at = eI
	au = ae
	goto g
gL:
	hF = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hF
	eH = *(*int32)(unsafe.Add(a, uint32(as)+8))
	pg = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < pg {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(hF))) = pg + 1
gN:
	ph = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < ph {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = ph + 1
gO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eH
	pi = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < pi {
		goto cz
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = pj
	if pj != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cz:
	pk = b + 80
	dg = eH
	pl = 2
	goto gM
gK:
	AX = m.G33
	if aX == AX {
		goto cA
	}
	AY = m.G34
	if aX == AY {
		goto cA
	}
	AZ = m.G5
	if aX != AZ {
		goto gP
	}
cA:
	A0 = m.G33
	eJ = aX
	pw = base.B2i32(aX != A0)
gQ:
	px = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < px {
		goto cB
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = py
	if py != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
cB:
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hK
	if pw == hK {
		goto gR
	}
	A3 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[87])))
	pz = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < pz {
		af = hL
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = pz + 1
	A4 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[87])))
	af = A5
gS:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eK
	A6 = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[58])))
	pA = Fn10859(m, A7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pA
	b6 = 1739
	A8 = m.G5
	if pA == eK {
		F = b6
		G = f
		H = af
		I = A8
		J = eK
		goto c
	}
	A9 = m.G5
	if af == A9 {
		goto gT
	}
	pB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Ba = *(*int32)(unsafe.Add(a, uint32(pB)+84))
	Bb = m.G15
	if pB == Bb {
		goto cC
	}
	if Ba&268435456 == 0 {
		goto cC
	}
gT:
	Bc = m.Env.PyNumber_Remainder(m, af, l1)
	a = m.M
	hM = Bc
gU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hM
	Be = m.G5
	if hM == 0 {
		F = b6
		G = f
		H = af
		I = Be
		J = eK
		goto c
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Bf = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	Bg = m.G32
	if Bf == Bg {
		goto gV
	}
	dh = 0
	eL = b + 84
	eM = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dh
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Bh
	Bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Bj = Fn10857(m, Bi, eL, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Bj
	Fn10823(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	pG = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < pG {
		goto cD
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = pH
	if pH != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
cD:
	pI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pI
	hT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pJ = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < pJ {
		goto cE
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = pK
	if pK != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
cE:
	pL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Bk = m.G5
	if pM == pL {
		F = b6
		G = f
		H = af
		I = Bk
		J = pI
		goto c
	}
	b8 = 0
	Fn10898(m, pM, b8, b8, b8)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	pN = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < pN {
		ah = b8
		at = b6
		au = af
		goto g
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = pO
	if pO != 0 {
		ah = b8
		at = b6
		au = af
		goto g
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
	ah = b8
	at = b6
	au = af
	goto g
gP:
	pu = 0
	pv = m.Env.PyObject_IsTrue(m, aX)
	a = m.M
	A1 = m.G5
	if !(pu <= pv) {
		r = 0
		s = pt
		t = d
		u = c
		v = f
		w = pu
		x = e
		y = A1
		goto b
	}
	A2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eJ = A2
	pw = base.B2i32(pv == 0)
	goto gQ
gR:
	aY = Fn11145(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	pP = 1740
	Bl = m.G5
	if aY != 0 {
		goto gW
	}
	r = 0
	s = pP
	t = d
	u = c
	v = f
	w = hK
	x = e
	y = Bl
	goto b
cC:
	Bd = m.Env.PyUnicode_Format(m, af, l1)
	a = m.M
	hM = Bd
	goto gU
gV:
	b7 = *(*int32)(unsafe.Add(a, uint32(hN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b7
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+8))
	pC = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < pC {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = pC + 1
gX:
	pD = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < pD {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = pD + 1
gY:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hO
	hQ = 2
	hR = b + 80
	pE = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < pE {
		dh = b7
		eL = hR
		eM = hQ
		goto aC
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = pF
	if pF != 0 {
		dh = b7
		eL = hR
		eM = hQ
		goto aC
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
	dh = b7
	eL = hR
	eM = hQ
	goto aC
gW:
	Bm = m.G33
	if aY == Bm {
		goto cF
	}
	Bn = m.G34
	if aY == Bn {
		goto cF
	}
	Bo = m.G5
	if aY != Bo {
		goto gZ
	}
cF:
	Bp = m.G33
	eN = aY
	pS = base.B2i32(aY != Bp)
g0:
	pT = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < pT {
		goto cG
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = pU
	if pU != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
cG:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eO
	if pS == eO {
		goto g1
	}
	Bs = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[90])))
	pV = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < pV {
		ag = hV
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(hV))) = pV + 1
	Bt = m.G1
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[90])))
	ag = Bu
g2:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eP
	Bv = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[58])))
	pW = Fn10859(m, Bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pW
	b9 = 1742
	Bx = m.G5
	if pW == eP {
		F = b9
		G = f
		H = ag
		I = Bx
		J = eP
		goto c
	}
	By = m.G5
	if ag == By {
		goto g3
	}
	pX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Bz = *(*int32)(unsafe.Add(a, uint32(pX)+84))
	BA = m.G15
	if pX == BA {
		goto cH
	}
	if Bz&268435456 == 0 {
		goto cH
	}
g3:
	BB = m.Env.PyNumber_Remainder(m, ag, l1)
	a = m.M
	bx = BB
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	BD = m.G5
	if bx == 0 {
		F = b9
		G = f
		H = ag
		I = BD
		J = eP
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	BE = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	BF = m.G32
	if BE == BF {
		goto g5
	}
	eQ = b + 84
	eR = -2147483647
aD:
	BG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = BG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx
	BH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	BI = Fn10857(m, BH, eQ, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = BI
	BJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10823(m, BJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	p2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < p2 {
		goto cI
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = p3
	if p3 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p4 = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < p4 {
		goto cJ
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = p5
	if p5 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
cJ:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h3
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	BK = m.G5
	if p6 == h3 {
		F = b9
		G = f
		H = ag
		I = BK
		J = h3
		goto c
	}
	ca = 0
	Fn10898(m, p6, ca, ca, ca)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	p7 = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < p7 {
		ah = ca
		at = b9
		au = ag
		goto g
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = p8
	if p8 != 0 {
		ah = ca
		at = b9
		au = ag
		goto g
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
	ah = ca
	at = b9
	au = ag
	goto g
gZ:
	pQ = 0
	pR = m.Env.PyObject_IsTrue(m, aY)
	a = m.M
	Bq = m.G5
	if !(pQ <= pR) {
		r = 0
		s = pP
		t = d
		u = c
		v = f
		w = pQ
		x = e
		y = Bq
		goto b
	}
	Br = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eN = Br
	pS = base.B2i32(pR == 0)
	goto g0
g1:
	p9 = m.Env.PyObject_Size(m, c)
	a = m.M
	qa = 1743
	BL = m.G5
	if p9 != -1 {
		goto g6
	}
	r = 0
	s = qa
	t = d
	u = c
	v = f
	w = eO
	x = e
	y = BL
	goto b
cH:
	BC = m.Env.PyUnicode_Format(m, ag, l1)
	a = m.M
	bx = BC
	goto g4
g5:
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(hW)+8))
	pY = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < pY {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(hX))) = pY + 1
g7:
	pZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < pZ {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = pZ + 1
g8:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hY
	h0 = 2
	h1 = b + 80
	p0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < p0 {
		eQ = h1
		eR = h0
		goto aD
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = p1
	if p1 != 0 {
		eQ = h1
		eR = h0
		goto aD
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
	eQ = h1
	eR = h0
	goto aD
g6:
	di = m.Env.PyLong_FromSsize_t(m, p9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	BM = m.G5
	if di == 0 {
		r = 0
		s = qa
		t = d
		u = c
		v = f
		w = eO
		x = e
		y = BM
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	BN = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[85])))
	qb = *(*int32)(unsafe.Add(a, uint32(eS)))
	if !(qb <= 1073741823) {
		cd = eS
		ce = di
		cf = eS
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = qb + 1
	BO = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[85])))
	qc = *(*int32)(unsafe.Add(a, uint32(dj)))
	if !(qc <= 1073741823) {
		cd = dj
		ce = di
		cf = dj
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = qc + 1
	BP = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[85])))
	cd = BQ
	ce = di
	cf = dj
	goto I
gg:
	BX = m.G5
	if aZ == BX {
		goto g9
	}
	qg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	BY = *(*int32)(unsafe.Add(a, uint32(qg)+84))
	BZ = m.G15
	if qg == BZ {
		goto cK
	}
	if BY&268435456 == 0 {
		goto cK
	}
g9:
	B0 = m.Env.PyNumber_Remainder(m, aZ, l1)
	a = m.M
	h6 = B0
ha:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h6
	if h6 != 0 {
		goto hb
	}
	h7 = 0
	bL = h7
	bM = h7
	bN = 1720
	bO = d
	bP = c
	bQ = f
	bR = aZ
	aI = av
	bS = e
	bT = h7
	bU = g
	bV = D
	bW = q
	goto i
cK:
	B1 = m.Env.PyUnicode_Format(m, aZ, l1)
	a = m.M
	h6 = B1
	goto ha
hb:
	B2 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	B3 = m.G32
	if B2 == B3 {
		goto hc
	}
	ql = b + 84
	qm = -2147483647
	dk = av
hd:
	B4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B4
	B5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B5
	B6 = Fn10857(m, dk, ql, qm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B6
	B7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10823(m, B7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ia = *(*int32)(unsafe.Add(a, uint32(b)+76))
	qn = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < qn {
		goto cL
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = qo
	if qo != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	qp = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < qp {
		goto cM
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = qq
	if qq != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
cM:
	qr = 1720
	qs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if qs == 0 {
		fc = qr
		fd = aZ
		fe = D
		ff = q
		goto H
	}
	eT = 0
	Fn10898(m, qs, eT, eT, eT)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(b)+108))
	qt = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < qt {
		goto cN
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = qu
	if qu != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	N = b
	O = eT
	P = qr
	Q = d
	R = c
	S = f
	T = aZ
	U = e
	V = g
	W = D
	X = q
	goto d
hc:
	h8 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	qh = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < qh {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(h8))) = qh + 1
he:
	qi = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < qi {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = qi + 1
hf:
	qj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < qj {
		goto cO
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = qk
	if qk != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cO:
	ql = b + 80
	qm = 2
	dk = h9
	goto hd
ge:
	B8 = m.G33
	if a0 == B8 {
		goto cP
	}
	B9 = m.G34
	if a0 == B9 {
		goto cP
	}
	Ca = m.G5
	if a0 != Ca {
		goto hg
	}
cP:
	Cb = m.G33
	eU = a0
	qy = base.B2i32(a0 != Cb)
hh:
	qz = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < qz {
		goto cQ
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = qA
	if qA != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
cQ:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ic
	if qy == ic {
		K = q
		goto cR
	}
	Cd = m.G1
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[63])))
	Y = Fn10862(m, q, Ce, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	if Y != 0 {
		goto hi
	}
	N = b
	O = ic
	P = 1722
	Q = d
	R = c
	S = f
	T = 0
	U = e
	V = g
	W = i
	X = q
	goto d
hg:
	qw = 0
	qx = m.Env.PyObject_IsTrue(m, a0)
	a = m.M
	if qx < qw {
		fc = qv
		fd = qw
		fe = i
		ff = q
		goto H
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eU = Cc
	qy = base.B2i32(qx == 0)
	goto hh
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ip
	iq = 1726
	if ip != 0 {
		goto hj
	}
	qZ = 0
	N = b
	O = qZ
	P = iq
	Q = d
	R = c
	S = f
	T = qZ
	U = e
	V = g
	W = i
	X = K
	goto d
hk:
	CB = m.Env.PyObject_GetAttr(m, l0, qG)
	a = m.M
	ip = CB
	goto cS
hl:
	Cm = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[90])))
	qI = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < qI {
		cb = id
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(id))) = qI + 1
	Cn = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[90])))
	cb = Co
hm:
	Cp = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[58])))
	qJ = Fn10859(m, Cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qJ
	qK = 1725
	ie = 0
	if qJ == ie {
		je = ie
		goto ay
	}
	Cr = m.G5
	if cb == Cr {
		goto hn
	}
	qL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Cs = *(*int32)(unsafe.Add(a, uint32(qL)+84))
	Ct = m.G15
	if qL == Ct {
		goto cT
	}
	if Cs&268435456 == 0 {
		goto cT
	}
hn:
	Cu = m.Env.PyNumber_Remainder(m, cb, l1)
	a = m.M
	ig = Cu
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ig
	if ig == 0 {
		je = ie
		goto ay
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Cw = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	Cx = m.G32
	if Cw == Cx {
		goto hp
	}
	eV = b + 84
	dm = 0
	eW = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dm
	Cy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Cy
	Cz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	CA = Fn10857(m, Cz, eV, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = CA
	Fn10823(m, dm)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(b)+104))
	qQ = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < qQ {
		goto cU
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = qR
	if qR != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
cU:
	qS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = qS
	in = *(*int32)(unsafe.Add(a, uint32(b)+76))
	qT = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < qT {
		goto cV
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = qU
	if qU != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
cV:
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qV
	qW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if qW == qV {
		je = qS
		goto ay
	}
	eX = 0
	Fn10898(m, qW, eX, eX, eX)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(b)+108))
	qX = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < qX {
		goto cW
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = qY
	if qY != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	N = b
	O = eX
	P = qK
	Q = d
	R = c
	S = f
	T = cb
	U = e
	V = g
	W = i
	X = Y
	goto d
cR:
	Cj = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[62])))
	Ck = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qH = *(*int32)(unsafe.Add(a, uint32(Ck)+72))
	if qH == 0 {
		goto hk
	}
	Cl = m.T0[qH].(func(*base.Module, int32, int32) int32)(m, l0, qG)
	a = m.M
	ip = Cl
	goto cS
hi:
	qB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < qB {
		goto cX
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = qC
	if qC != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	Cf = m.G33
	if Y == Cf {
		goto cY
	}
	Cg = m.G34
	if Y == Cg {
		goto cY
	}
	Ch = m.G5
	if Y != Ch {
		goto hq
	}
cY:
	Ci = m.G33
	qF = base.B2i32(Y == Ci)
hr:
	if qF != 0 {
		goto hl
	}
	K = Y
	goto cR
hq:
	qD = 0
	qE = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if qD <= qE {
		qF = qE
		goto hr
	}
	N = b
	O = qD
	P = 1723
	Q = d
	R = c
	S = f
	T = 0
	U = e
	V = g
	W = i
	X = Y
	goto d
cT:
	Cv = m.Env.PyUnicode_Format(m, cb, l1)
	a = m.M
	ig = Cv
	goto ho
hp:
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(ih)+12))
	qM = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < qM {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = qM + 1
hs:
	qN = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < qN {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(ii))) = qN + 1
ht:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ii
	ik = 2
	il = b + 80
	qO = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < qO {
		eV = il
		dm = dl
		eW = ik
		goto aE
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = qP
	if qP != 0 {
		eV = il
		dm = dl
		eW = ik
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
	eV = il
	dm = dl
	eW = ik
	goto aE
hj:
	eY = 0
	ir = Fn11091(m, i, K, eY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ir
	if ir == eY {
		fc = iq
		fd = eY
		fe = i
		ff = K
		goto H
	}
	CC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q0 = Fn11096(m, CC, ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q0
	if q0 == 0 {
		fc = iq
		fd = eY
		fe = i
		ff = K
		goto H
	}
	is = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q1 = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < q1 {
		goto cZ
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = q2
	if q2 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
cZ:
	q3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q3
	it = *(*int32)(unsafe.Add(a, uint32(b)+76))
	q4 = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < q4 {
		goto c0
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = q5
	if q5 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
c0:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iu
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iu
	CD = m.G1
	CE = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[63])))
	q6 = Fn11133(m, a1, CE)
	a = m.M
	if !(iu <= q6) {
		q7 = 0
		bc = b
		bd = q3
		be = 1727
		bf = d
		bg = c
		bh = f
		bi = q7
		bj = e
		bk = q7
		bl = a1
		bm = g
		bn = i
		bo = K
		goto h
	}
	if q6 == 0 {
		cd = a1
		ce = i
		cf = K
		goto I
	}
	CF = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[91])))
	q8 = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < q8 {
		by = iv
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(iv))) = q8 + 1
	CG = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[91])))
	by = CH
hu:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iw
	CI = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(CI)+uint32(_consts[58])))
	q9 = Fn10859(m, CJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q9
	if q9 == iw {
		goto b7
	}
	CK = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[62])))
	CL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rb = *(*int32)(unsafe.Add(a, uint32(CL)+72))
	if rb == 0 {
		goto hv
	}
	CM = m.T0[rb].(func(*base.Module, int32, int32) int32)(m, l0, ra)
	a = m.M
	bz = CM
hw:
	if bz == 0 {
		goto b7
	}
	ix = 0
	CO = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[63])))
	iy = Fn10862(m, bz, CP, ix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iy
	if iy == ix {
		s0 = ix
		s1 = bz
		goto b8
	}
	rc = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < rc {
		goto c1
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = rd
	if rd != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
c1:
	a2 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a2 != 0 {
		goto hx
	}
	re = 0
	bc = b
	bd = re
	be = 1729
	bf = d
	bg = c
	bh = f
	bi = by
	bj = e
	bk = re
	bl = a1
	bm = g
	bn = i
	bo = K
	goto h
hv:
	CN = m.Env.PyObject_GetAttr(m, l0, ra)
	a = m.M
	bz = CN
	goto hw
hx:
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = iy
	rf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < rf {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = rf + 1
hy:
	*(*int32)(unsafe.Add(a, uint32(a2)+20)) = l1
	cc = m.Env.PyUnicode_Format(m, by, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cc
	if cc == 0 {
		s0 = 0
		s1 = a2
		goto b8
	}
	rg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < rg {
		goto c2
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = rh
	if rh != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
c2:
	iz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	CQ = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	CR = m.G32
	if CQ == CR {
		goto hz
	}
	eZ = -2147483647
	e0 = b + 84
aF:
	CS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = CS
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	CT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	CU = Fn10857(m, CT, e0, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = CU
	CV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10823(m, CV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	rm = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < rm {
		goto c3
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = rn
	if rn != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	iF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ro = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < ro {
		goto c4
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = rp
	if rp != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
c4:
	rq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = rq
	rr = 1729
	rs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if rs != 0 {
		goto hA
	}
	bc = b
	bd = 0
	be = rr
	bf = d
	bg = c
	bh = f
	bi = by
	bj = e
	bk = rq
	bl = a1
	bm = g
	bn = i
	bo = K
	goto h
hz:
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(iz)+8))
	ri = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < ri {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(iA))) = ri + 1
hB:
	rj = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < rj {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(iB))) = rj + 1
hC:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iB
	iD = 2
	iE = b + 80
	rk = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < rk {
		eZ = iD
		e0 = iE
		goto aF
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = rl
	if rl != 0 {
		eZ = iD
		e0 = iE
		goto aF
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
	eZ = iD
	e0 = iE
	goto aF
hA:
	e1 = 0
	Fn10898(m, rs, e1, e1, e1)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	rt = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < rt {
		goto c5
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = ru
	if ru != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
c5:
	rv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rv
	bc = b
	bd = e1
	be = rr
	bf = d
	bg = c
	bh = f
	bi = by
	bj = e
	bk = rv
	bl = a1
	bm = g
	bn = i
	bo = K
	goto h
ca:
	rW = m.Env.PyErr_Occurred(m)
	a = m.M
	if rW == 0 {
		goto hD
	}
	De = m.G37
	Df = *(*int32)(unsafe.Add(a, uint32(De)))
	Dg = Fn10887(m, rW, Df)
	a = m.M
	if Dg == 0 {
		j = e3
		k = ai
		l = a4
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hD:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	rX = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < rX {
		goto c6
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = rY
	if rY != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
c6:
	rZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rZ
	Dh = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[80])))
	iT = Fn11267(m, Di, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iT
	r0 = 1753
	if iT == rZ {
		j = r0
		k = ai
		l = a4
		goto a
	}
	r1 = m.Env.PyNumber_InPlaceLshift(m, a4, iT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r1
	if r1 == 0 {
		j = r0
		k = ai
		l = a4
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	r2 = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < r2 {
		goto c7
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = r3
	if r3 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(b)+76))
	r4 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < r4 {
		goto c8
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = r5
	if r5 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
c8:
	r6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r6
	iV = m.Env.PyNumber_Negative(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iV
	dq = 1754
	if iV != 0 {
		goto hE
	}
	j = dq
	k = ai
	l = ci
	goto a
hF:
	j = 1752
	k = a3
	l = bA
	goto a
f8:
	rD = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < rD {
		goto c9
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = rE
	if rE != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	rF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < rF {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = rF + 1
hG:
	rG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+52))
	rI = *(*int32)(unsafe.Add(a, uint32(rG)+56))
	if rI == 0 {
		goto da
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+4))
	if rJ == 0 {
		goto da
	}
	C6 = m.T0[rJ].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	dp = C6
db:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dp
	if dp == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dp
	Da = m.G1
	Db = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	Dc = m.Env.PyObject_VectorcallMethod(m, Db, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Dc
	rK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < rK {
		goto dc
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = rL
	if rL != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	iP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	rM = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < rM {
		goto dd
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = rN
	if rN != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
dd:
	rO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rO
	rP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if rP == rO {
		goto aG
	}
	rQ = Fn11266(m, bA, rP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rQ
	if rQ == 0 {
		goto aG
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < rR {
		goto de
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = rS
	if rS != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	rT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	rU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rU {
		goto df
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = rV
	if rV != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Dd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iR = m.T0[iJ].(func(*base.Module, int32) int32)(m, Dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iR
	if iR != 0 {
		iM = a3
		iN = iR
		iO = rT
		do = iM
		a3 = iN
		ch = iO
		goto f7
	}
	ai = a3
	a4 = rT
	goto ca
da:
	if rH == 0 {
		goto hH
	}
	C7 = *(*int32)(unsafe.Add(a, uint32(rH)+12))
	if C7 != 0 {
		C8 = Fn11224(m, c, a3)
		a = m.M
		dp = C8
		goto db
	}
hH:
	C9 = Fn11225(m, c, a3)
	a = m.M
	dp = C9
	goto db
aG:
	goto hF
hE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iV
	Dj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Dj
	Dk = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Dl
	Dm = m.G20
	Dn = Fn10857(m, Dm, b+84, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Dn
	Do = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10823(m, Do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	iW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	r7 = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < r7 {
		goto dg
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = r8
	if r8 != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r9 == 0 {
		j = dq
		k = ai
		l = ci
		goto a
	}
	iX = m.Env.PyObject_GetIter(m, r9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iX
	if iX == 0 {
		j = dq
		k = ai
		l = ci
		goto a
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(Dp)+112))
	if iY == 0 {
		j = dq
		k = ai
		l = ci
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	sa = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < sa {
		goto dh
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = sb
	if sb != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
dh:
	sc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sc
	Dq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i0 = m.T0[iY].(func(*base.Module, int32) int32)(m, Dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i0
	if i0 == sc {
		cl = ci
		i6 = ai
		goto di
	}
	i1 = ci
	i2 = ai
	i3 = i0
	cj = i1
	sd = i2
	a5 = i3
hI:
	Fn10823(m, sd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Dr = m.G1
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[80])))
	aw = Fn11265(m, cj, Ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	if aw != 0 {
		goto hJ
	}
	j = 1755
	k = a5
	l = cj
	goto a
di:
	sp = m.Env.PyErr_Occurred(m)
	a = m.M
	if sp == 0 {
		goto dj
	}
	Dz = m.G37
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)))
	DB = Fn10887(m, sp, DA)
	a = m.M
	if DB != 0 {
		goto hK
	}
	j = dq
	k = i6
	l = cl
	goto a
hL:
	cl = e4
	i6 = a5
	goto di
hJ:
	se = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < se {
		goto dk
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = sf
	if sf != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	sg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < sg {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = sg + 1
hM:
	ck = Fn11226(m, c, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ck
	if ck == 0 {
		j = 1756
		k = a5
		l = aw
		goto a
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Dt
	Du = m.G1
	Dv = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ck
	sh = 0
	Dw = m.Env.PyObject_VectorcallMethod(m, Dv, b+80, int32(-2147483646), sh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Dw
	Dx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10823(m, Dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = sh
	si = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < si {
		goto dl
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = sj
	if sj != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	sk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if sk == 0 {
		j = 1756
		k = a5
		l = aw
		goto a
	}
	e4 = Fn11266(m, aw, sk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e4
	if e4 == 0 {
		j = 1756
		k = a5
		l = aw
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	sl = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < sl {
		goto dm
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = sm
	if sm != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	sn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < sn {
		goto dn
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = so
	if so != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Dy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i5 = m.T0[iY].(func(*base.Module, int32) int32)(m, Dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i5
	if i5 != 0 {
		i1 = e4
		i2 = a5
		i3 = i5
		cj = i1
		sd = i2
		a5 = i3
		goto hI
	}
	goto hL
dj:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	sq = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < sq {
		goto do
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = sr
	if sr != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
do:
	ss = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ss
	st = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < st {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = st + 1
hN:
	DC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	DD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	DE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn11057(m, dn, DC, DD, DE)
	a = m.M
	vq = b
	dG = cl
	dH = d
	dI = c
	dJ = i6
	dK = ss
	vr = cl
	dL = e
	dM = cd
	dN = g
	dO = ce
	dP = cf
	goto dM
hK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dj
aH:
	sV = 0
	e8 = jd
	e9 = sV
	fa = sV
	goto aA
cb:
	jd = Z
	goto aH
cc:
	e8 = Z
	e9 = ax
	fa = 0
	goto aA
gd:
	sE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < sE {
		goto dp
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = sF
	if sF != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
dp:
	sG = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < sG {
		goto dq
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = sH
	if sH != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
dq:
	D0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	D1 = m.G32
	if D0 == D1 {
		goto hO
	}
	sM = -2147483647
	ja = 0
	sN = b + 32
	ds = Z
hP:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ja
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dr
	D2 = Fn10857(m, ds, sN, sM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D2
	Fn10823(m, ja)
	a = m.M
	sO = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < sO {
		goto dr
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = sP
	if sP != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
dr:
	sQ = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < sQ {
		goto ds
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = sR
	if sR != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
ds:
	sS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if sS != 0 {
		goto hQ
	}
	jd = 0
	goto aH
hO:
	i8 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	sI = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < sI {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(i9))) = sI + 1
hR:
	sJ = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < sJ {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = sJ + 1
hS:
	sK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < sK {
		goto dt
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = sL
	if sL != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
dt:
	sM = 2
	ja = i9
	sN = b + 28
	ds = i8
	goto hP
hQ:
	jb = 0
	D3 = m.G5
	Fn10898(m, sS, jb, jb, D3)
	a = m.M
	jc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	sT = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < sT {
		goto du
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = sU
	if sU != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
du:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	jd = jb
	goto aH
ag:
	Eq = m.Env.PyErr_GivenExceptionMatches(m, aa, n)
	a = m.M
	fk = Eq
	goto af
ba:
	if s6&67108864 == 0 {
		goto ag
	}
	jj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= jj {
		goto hT
	}
	jp = 0
dv:
	fk = jp
	goto af
p:
	tc = dt
	goto dS
dQ:
	ji = aa
hU:
	if ji == 0 {
		goto hV
	}
	tb = *(*int32)(unsafe.Add(a, uint32(ji)+128))
	if tb != n {
		ji = tb
		goto hU
	}
	dt = s7
	goto p
dR:
	jg = jf + 16
	jh = s8 + -1
hW:
	s9 = *(*int32)(unsafe.Add(a, uint32(jg)))
	ta = base.B2i32(s9 == n)
	if s9 == n {
		dt = ta
		goto p
	}
	if jh != 0 {
		jg = jg + 4
		jh = jh + -1
		goto hW
	}
	dt = ta
	goto p
hV:
	Ej = m.G30
	dt = base.B2i32(n == Ej)
	goto p
hT:
	jk = n + 16
	td = jj
hX:
	Ek = *(*int32)(unsafe.Add(a, uint32(jk)))
	if aa == Ek {
		goto hY
	}
	te = td + -1
	if te != 0 {
		jk = jk + 4
		td = te
		goto hX
	}
	jl = 0
hZ:
	cp = *(*int32)(unsafe.Add(a, uint32(n+16+jl<<2)))
	El = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	Em = *(*int32)(unsafe.Add(a, uint32(El)+84))
	if -1 < Em {
		goto r
	}
	En = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+87)))
	if En&64 == 0 {
		goto r
	}
	fj = 1
	if aa == cp {
		du = fj
		goto s
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aa)+172))
	if jm == 0 {
		goto h0
	}
	tf = *(*int32)(unsafe.Add(a, uint32(jm)+8))
	if tf < 1 {
		goto r
	}
	jn = jm + 16
	tg = tf
h1:
	Eo = *(*int32)(unsafe.Add(a, uint32(jn)))
	if Eo == cp {
		du = fj
		goto s
	}
	th = tg + -1
	if th == 0 {
		goto r
	}
	jn = jn + 4
	tg = th
	goto h1
hY:
	jp = 1
	goto dv
s:
	jp = du
	goto dv
h2:
	du = 0
	goto s
r:
	tj = jl + 1
	if tj != jj {
		jl = tj
		goto hZ
	}
	goto h2
h0:
	jo = aa
h3:
	if jo == 0 {
		goto h4
	}
	ti = *(*int32)(unsafe.Add(a, uint32(jo)+128))
	if ti != cp {
		jo = ti
		goto h3
	}
	du = fj
	goto s
h4:
	Ep = m.G30
	if cp == Ep {
		du = fj
		goto s
	}
	goto r
dT:
	ts = m.G1
	Fn10864(m, ts+51557, 1686, ts+1359)
	a = m.M
	Fn11062(m, bs, b+104, b+108, b+76)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	tt = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < tt {
		dv = jr
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(jr))) = tt + 1
	Et = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dv = Et
h5:
	tu = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[67])))
	js = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[58])))
	Ev = *(*int32)(unsafe.Add(a, uint32(js)+12))
	dw = m.Env.X_PyDict_GetItem_KnownHash(m, Eu, js, Ev)
	a = m.M
	if dw == 0 {
		goto h6
	}
	tv = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < tv {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = tv + 1
h7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dw
	L = dw
h8:
	Ez = m.G1
	fp = 0
	fq = m.Env.PyObject_Str(m, dv)
	a = m.M
	if fq == fp {
		goto dw
	}
	EA = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[68])))
	EB = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	EC = m.G15
	if EB == EC {
		aj = fq
		goto h9
	}
	ty = Fn11050(m, fq, EA)
	a = m.M
	if ty == 0 {
		goto dw
	}
	aj = ty
h9:
	ED = m.G1
	fr = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if fr != 0 {
		goto ia
	}
	aD = aj
	aE = fp
	aF = L
t:
	dC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bE
	if aF == bE {
		goto aI
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < t0 {
		goto aI
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = t1
	if t1 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aI:
	t2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t2
	if aD == t2 {
		goto aJ
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < t3 {
		goto aJ
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = t4
	if t4 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aJ:
	if aE == 0 {
		goto aK
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < t5 {
		goto aK
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = t6
	if t6 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aK:
	t7 = *(*int32)(unsafe.Add(a, uint32(dC)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(t7)))
	EO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(t7))) = EO
	if aG == 0 {
		goto ib
	}
	EP = m.G5
	if aG != EP {
		goto ic
	}
ib:
	t8 = 0
	if aG == t8 {
		goto aL
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < t9 {
		goto aL
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ua
	if ua != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aL:
	ud = 0
	cs = ud
	ct = ud
	jx = t8
id:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jx
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ct
	Fn11062(m, dC, b+56, b+52, b+48)
	a = m.M
	ue = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < ue {
		goto dx
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = uf
	if uf != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
dx:
	ug = *(*int32)(unsafe.Add(a, uint32(dC)+92))
	fu = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = jx
	if fu == 0 {
		goto aM
	}
	uh = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < uh {
		goto aM
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = ui
	if ui != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
aM:
	if cs == 0 {
		goto aN
	}
	uj = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < uj {
		goto aN
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = uk
	if uk != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aN:
	if ct == 0 {
		goto aO
	}
	ul = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ul {
		goto aO
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = um
	if um != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aO:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fw == 0 {
		goto dy
	}
	EQ = *(*int32)(unsafe.Add(a, uint32(fw)+20))
	if EQ == cu {
		goto dy
	}
	ER = m.Env.PyException_SetTraceback(m, fw, cu)
	a = m.M
dy:
	fx = *(*int32)(unsafe.Add(a, uint32(dC)+88))
	*(*int32)(unsafe.Add(a, uint32(dC)+88)) = fw
	if fx == 0 {
		goto aP
	}
	un = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < un {
		goto aP
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = uo
	if uo != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
aP:
	if fv == 0 {
		goto aQ
	}
	up = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < up {
		goto aQ
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = uq
	if uq != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
aQ:
	if cu == 0 {
		goto aR
	}
	ur = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ur {
		goto aR
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = us
	if us != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aR:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cv
	ES = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ET = *(*int32)(unsafe.Add(a, uint32(b)+68))
	EU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bF = ES
	bG = 1688
	fy = ET
	bH = EU
	goto w
dz:
	aD = 0
	aE = tY
	aF = tZ
	goto t
dw:
	tY = fp
	tZ = L
	goto dz
K:
	tY = 0
	tZ = ft
	goto dz
h6:
	tw = m.Env.PyErr_Occurred(m)
	a = m.M
	if tw == 0 {
		goto dA
	}
	Ew = m.G8
	Ex = *(*int32)(unsafe.Add(a, uint32(Ew)))
	Ey = m.Env.PyErr_GivenExceptionMatches(m, tw, Ex)
	a = m.M
	if Ey != 0 {
		goto ie
	}
	tx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = tx
	ft = tx
	goto K
dA:
	jt = Fn10871(m, js)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jt
	fo = 0
	if jt == fo {
		aD = fo
		aE = fo
		aF = fo
		goto t
	}
	L = jt
	goto h8
ie:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dA
ia:
	EE = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[68])))
	EF = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	EG = m.G15
	if EF == EG {
		a8 = fr
		goto dB
	}
	tz = Fn11050(m, fr, EE)
	a = m.M
	if tz != 0 {
		a8 = tz
		goto dB
	}
	aD = aj
	aE = fp
	aF = L
	goto t
dB:
	EH = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = EI
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	tA = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a8
	EJ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	EK = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	tB = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	tC = 25
	tD = 31
	tE = 2
	tF = 7
	dx = Fn11093(m, b+80, 3, EJ+EK+4, tB<<(uint(tC)%32)>>(uint(tD)%32)+int32(uint32(tB)>>(uint(tE)%32))&tF|(tA<<(uint(tC)%32)>>(uint(tD)%32)+int32(uint32(tA)>>(uint(tE)%32))&tF))
	a = m.M
	if dx == 0 {
		aD = aj
		aE = a8
		aF = L
		goto t
	}
	tG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < tG {
		goto dC
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = tH
	if tH != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
dC:
	tI = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < tI {
		goto dD
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = tJ
	if tJ != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
dD:
	EL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	EM = m.G32
	if EL == EM {
		goto ig
	}
	cr = 0
	dy = L
	tO = -2147483647
	tP = b + 32
ih:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cr
	dz = Fn10857(m, dy, tP, tO)
	a = m.M
	if cr == 0 {
		goto aS
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < tQ {
		goto aS
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = tR
	if tR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aS:
	tS = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < tS {
		goto dE
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = tT
	if tT != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
dE:
	tU = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < tU {
		goto dF
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = tV
	if tV != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
dF:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dA
	if dz == dA {
		aD = dA
		aE = dA
		aF = dA
		goto t
	}
	dB = 0
	EN = m.G5
	Fn10898(m, dz, dB, dB, EN)
	a = m.M
	tW = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < tW {
		ft = dB
		goto K
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = tX
	if tX != 0 {
		ft = dB
		goto K
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	ft = dB
	goto K
ig:
	fs = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ju = *(*int32)(unsafe.Add(a, uint32(L)+12))
	tK = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < tK {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = tK + 1
ii:
	tL = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < tL {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = tL + 1
ij:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fs
	tM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < tM {
		goto dG
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = tN
	if tN != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
dG:
	cr = ju
	dy = fs
	tO = 2
	tP = b + 28
	goto ih
ic:
	jv = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ub = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < ub {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(jv))) = ub + 1
ik:
	dD = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if dD != 0 {
		goto il
	}
	jw = 0
dH:
	cs = jv
	ct = jw
	jx = aG
	goto id
il:
	uc = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < uc {
		jw = dD
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = uc + 1
	jw = dD
	goto dH
}
func Fn11792(m *base.Module, l0 int32) int32 {
	a := m.M
	var m1, e, fb, dD, m2, m3, D, fc, fd, a4, dE, m4, m5, fe, m6, ff int32
	var m7, fg, m8, m9, F, na, fh, nb, fi, dF, nc, nd, dG, fj, ne, nf int32
	var ng, nh, fk, fl, fm, fn, fo, fp, fq, x, dH, ni, nj, fr, nk, fs int32
	var nl, ft, nm, nn, W, no, fu, np, fv, nq, nr, dI, fw, fx, an, ns int32
	var fy, fz, fA, fB, A, fC, fD, fE, nt, nu, fF, fG, cY, fH, nv, fI int32
	var dJ, fJ, fK, bU, nw, nx, ny, nz, dK, fL, fM, fN, nA, nB, nC, cZ int32
	var fO, dL, fP, fQ, fR, dM, bV, bW, fS, fT, G, fU, fV, nD, dN, a5 int32
	var bX, fW, nE, nF, fX, fY, fZ, f0, f1, bY, f2, f3, f4, f5, f6, bZ int32
	var b0, f7, f8, nG, dO, f9, nH, nI, s, c, ga, nJ, nK, gb, c0, gc int32
	var nL, nM, gd, aK, ge, gf, gg, gh, gi, nN, nO, nP, nQ, nR, nS, nT int32
	var C, gj, gk, gl, nU, nV, gm, gn, c1, gp, nW, gq, dP, gr, gs, b1 int32
	var nX, nY, nZ, n0, dQ, gt, gu, gv, n1, n2, n3, c2, gw, dR, gx, gy int32
	var dS, gz, b2, b3, gA, gB, H, gC, gD, n4, dT, bv, dU, gE, n5, n6 int32
	var b4, gF, gG, n7, dV, gH, n8, n9, gI, d, b, gJ, oa, ob, oc, gK int32
	var od, gL, gM, gN, oe, gO, of, gP, og, oh, ao, dW, oi, gQ, oj, gR int32
	var dX, ok, ol, dY, gS, om, on, oo, op, gT, gU, X, gV, gW, oq, gX int32
	var or, gY, os, ot, Y, ou, gZ, ov, g0, ow, ox, g1, g2, g3, dZ, oy int32
	var g4, g5, g6, g7, b5, g8, g9, ha, hb, oz, oA, bw, hc, hd, he, hf int32
	var hg, g, f, hh, oB, oC, oD, c3, oE, hi, hj, hk, oF, oG, bx, c4 int32
	var hl, hm, hn, ho, hp, t, hq, oH, d0, oI, b6, hr, hs, oJ, oK, oL int32
	var ht, aq, oM, hu, oN, hv, oO, oP, ar, hw, hx, oQ, oR, d1, d2, hy int32
	var hz, hA, hB, b7, by, hC, hD, oS, aL, hE, hF, hG, hH, d3, hI, hJ int32
	var oT, hK, hL, oU, hM, oV, hN, oW, hO, oX, d4, oY, b8, hP, hQ, oZ int32
	var o0, o1, o2, o3, hR, as, o4, hS, o5, hT, o6, o7, at, o8, hU, hV int32
	var hW, o9, pa, d5, d6, hX, hY, hZ, h0, h1, bz, b9, h2, pb, u, h3 int32
	var h4, h5, h6, pc, pd, h7, pe, h8, pf, h9, c5, pg, ph, ia, c6, pi int32
	var pj, aM, pk, pl, d7, d8, ib, ic, id, ie, d9, ca, ig, ih, ea, ii int32
	var ij, pm, ik, pn, il, po, pp, a6, pq, pr, bA, im, in, io, ap, ip int32
	var iq, ir, eb, ps, pt, bB, is, ec, it, iu, iv, iw, ix, iy, iz, Z int32
	var pu, iA, iB, iC, iD, iE, iF, iG, iH, pv, iI, iJ, iK, pw, px, bC int32
	var iL, iM, c7, iN, iO, iP, iQ, iR, h, py, pz, aN, pA, iS, pB, iT int32
	var pC, pD, au, iU, iV, pE, pF, ed, ee, iW, iX, iY, iZ, i0, ef, cb int32
	var i1, pG, v, i2, i3, i4, i5, pH, c8, pI, pJ, i6, c9, pK, pL, aO int32
	var pM, pN, eg, eh, i7, i8, i9, ja, ei, cc, jb, jc, ej, jd, je, pO int32
	var jf, pP, jg, pQ, pR, a7, pS, pT, y, jh, ji, jj, pU, pV, jk, jl int32
	var da, jm, pW, jn, ek, jo, jp, cd, pX, pY, pZ, p0, el, jq, jr, js int32
	var p1, p2, p3, db, jt, em, ju, en, jv, jw, ce, cf, jx, jy, I, jz int32
	var jA, p4, eo, aP, cg, jB, p5, p6, jC, jD, jE, jF, jG, aa, ab, jH int32
	var jI, jJ, jK, p7, p8, aQ, p9, qa, ep, eq, jL, jM, jN, jO, ch, jP int32
	var er, jQ, bD, jR, jS, qb, qc, bE, jT, jU, jV, jW, dc, jX, jY, jZ int32
	var qd, j0, j1, qe, j2, qf, qg, qh, qi, aR, qj, j3, qk, j4, ql, qm int32
	var av, qn, j5, j6, j7, qo, qp, es, et, j8, j9, ka, kb, eu, kc, ci int32
	var kd, qq, w, ke, kf, qr, qs, kg, qt, kh, qu, ki, dd, qv, qw, kj int32
	var kk, qx, qy, aS, qz, qA, ev, ew, kl, km, kn, ko, kp, ex, cj, kq int32
	var ck, kr, ks, kt, ku, kv, kw, qB, qC, aT, qD, qE, ey, ez, kx, ky int32
	var kz, kA, eA, cl, kB, kC, kD, kE, kF, eB, qF, kG, qG, kH, qH, qI int32
	var a8, qJ, qK, B, kI, kJ, kK, kL, qL, qM, kM, kN, de, kO, qN, kP int32
	var eC, kQ, kR, cm, qO, qP, qQ, qR, eD, kS, kT, kU, qS, qT, qU, df int32
	var kV, eE, kW, kX, eF, kY, cn, co, kZ, k0, J, k1, k2, qV, eG, a9 int32
	var cp, k3, qW, qX, k4, k5, k6, k7, k8, z, E, k9, la, lb, lc, qY int32
	var qZ, bF, ld, le, lf, lg, q0, q1, aU, q2, q3, eH, eI, lh, li, lj int32
	var lk, cq, eJ, ll, lm, bG, ln, lo, q4, q5, bH, lp, lq, lr, dg, ls int32
	var lt, lu, lv, lw, q6, lx, ly, q7, q8, q9, lz, lA, lB, lC, lD, lE int32
	var eK, eL, eM, eN, lF, lG, lH, lI, ra, eO, eP, lJ, lK, lL, lM, ba int32
	var bI, bb, bc, eQ, eR, eS, lN, lO, lP, lQ, lR, lS, eT, lT, rb, dh int32
	var cr, lU, lV, lW, lX, lY, lZ, l1, l2, l3, l4, l5, l6, rc, rd, re int32
	var di, dj, dk, dl, dm, dn, do, dp, cs, eU, eV, eW, l7, l8, l9, ma int32
	var mb, mc, ct, cu, cv, cw, cx, cy, cz, cA, md, me, mf, cB, mg, mh int32
	var mi, rf, mj, mk, rg, rh, ri, bd, ml, mm, mn, eX, mo, mp, mq, rj int32
	var rk, rl, eY, aw, ax, ay, az, cC, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, cD, cE, be, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, mC, mD, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, K, L, N, O, P, Q, R, S, T, U, V int32
	var mE, mF, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, fa, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, mG, mH, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, mI, mJ int32
	var dz, dA, dB, bT, i, j, k, l, n, o, p, q, r, mK, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var mL, mM, bo, bp, bq, br, bs, bt, bu, dC, mN, mO, mP, mQ, mR, mS int32
	var mT, mU, mV, mW, mX, mY, mZ, m0 int32
	_, _, _, _, _, _, _, _, _, _, _, _ = nz, nC, nR, n0, n3, p0, p3, qR, qU, q9, re, ri
	m1 = m.G0
	e = m1 - 208
	m.G0 = e
	fb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fb {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fb + 1
bE:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = dD
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = l0
	D = m.Env.PyObject_VectorcallMethod(m, m3, e+196, int32(-2147483647), dD)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fc {
		goto O
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fd
	if fd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
O:
	if D != 0 {
		goto bF
	}
	a4 = 0
	i = a4
	j = dD
	k = 405
	l = a4
	n = a4
	o = a4
	p = a4
	q = a4
	r = a4
a:
	mK = m.G1
	Fn11639(m, mK+52818, k, mK+3007)
	a = m.M
	aV = i
	aW = j
	aX = l
	aY = n
	aZ = o
	a0 = p
	a1 = q
	a2 = r
	a3 = 0
f:
	if aV == 0 {
		bo = aW
		bp = aX
		bq = aY
		br = aZ
		bs = a0
		bt = a1
		bu = a2
		dC = a3
		goto t
	}
	bf = aV
	bg = aW
	bh = aX
	bi = aY
	bj = aZ
	bk = a0
	bl = a1
	bm = a2
	bn = a3
m:
	mL = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mL {
		bo = bg
		bp = bh
		bq = bi
		br = bj
		bs = bk
		bt = bl
		bu = bm
		dC = bn
		goto t
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mM
	if mM != 0 {
		bo = bg
		bp = bh
		bq = bi
		br = bj
		bs = bk
		bt = bl
		bu = bm
		dC = bn
		goto t
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	bo = bg
	bp = bh
	bq = bi
	br = bj
	bs = bk
	bt = bl
	bu = bm
	dC = bn
t:
	if bu == 0 {
		goto u
	}
	mN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < mN {
		goto u
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = mO
	if mO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
u:
	if bt == 0 {
		goto v
	}
	mP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mP {
		goto v
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mQ
	if mQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
v:
	if bs == 0 {
		goto w
	}
	mR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < mR {
		goto w
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = mS
	if mS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
w:
	if br == 0 {
		goto x
	}
	mT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mT {
		goto x
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mU
	if mU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
x:
	if bq == 0 {
		goto y
	}
	mV = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mV {
		goto y
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = mW
	if mW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
y:
	if bp == 0 {
		goto z
	}
	mX = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mX {
		goto z
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = mY
	if mY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
z:
	if bo == 0 {
		goto A
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mZ {
		goto A
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = m0
	if m0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
A:
	m.G0 = e + 208
	return dC
bF:
	dE = 0
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[94])))
	fe = m.Env.PySequence_Contains(m, D, m5)
	a = m.M
	if dE <= fe {
		goto bG
	}
	dz = D
	dA = dE
	dB = 406
B:
	bT = 0
	i = dz
	j = dA
	k = dB
	l = bT
	n = bT
	o = bT
	p = bT
	q = bT
	r = bT
	goto a
bG:
	if fe != 1 {
		x = D
		goto P
	}
	m6 = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[98])))
	m7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if fg == 0 {
		goto bH
	}
	m8 = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, D, ff)
	a = m.M
	F = m8
bI:
	if F != 0 {
		goto bJ
	}
	dz = D
	dA = dE
	dB = 408
	goto B
e:
	mI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mI {
		i = aA
		j = aB
		k = aC
		l = aD
		n = aE
		o = aF
		p = aG
		q = aH
		r = aI
		goto a
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mJ
	if mJ != 0 {
		i = aA
		j = aB
		k = aC
		l = aD
		n = aE
		o = aF
		p = aG
		q = aH
		r = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	i = aA
	j = aB
	k = aC
	l = aD
	n = aE
	o = aF
	p = aG
	q = aH
	r = aI
	goto a
n:
	if cX == 0 {
		i = cO
		j = cP
		k = cQ
		l = cR
		n = cS
		o = cT
		p = cU
		q = cV
		r = cW
		goto a
	}
	aA = cO
	aB = cP
	aC = cQ
	aD = cR
	aE = cS
	aF = cT
	aG = cU
	aH = cV
	aI = cW
	aJ = cX
	goto e
c:
	mG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < mG {
		cO = ac
		cP = ad
		cQ = ae
		cR = af
		cS = ag
		cT = ah
		cU = ai
		cV = aj
		cW = ak
		cX = al
		goto n
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = mH
	if mH != 0 {
		cO = ac
		cP = ad
		cQ = ae
		cR = af
		cS = ag
		cT = ah
		cU = ai
		cV = aj
		cW = ak
		cX = al
		goto n
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	cO = ac
	cP = ad
	cQ = ae
	cR = af
	cS = ag
	cT = ah
	cU = ai
	cV = aj
	cW = ak
	cX = al
	goto n
h:
	fa = 0
	if bS == fa {
		cO = bJ
		cP = fa
		cQ = bK
		cR = bL
		cS = bM
		cT = bN
		cU = bO
		cV = bP
		cW = bQ
		cX = bR
		goto n
	}
	ac = bJ
	ad = fa
	ae = bK
	af = bL
	ag = bM
	ah = bN
	ai = bO
	aj = bP
	ak = bQ
	al = bR
	am = bS
	goto c
b:
	mE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < mE {
		bJ = K
		bK = L
		bL = N
		bM = O
		bN = P
		bO = Q
		bP = R
		bQ = S
		bR = U
		bS = V
		goto h
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = mF
	if mF != 0 {
		bJ = K
		bK = L
		bL = N
		bM = O
		bN = P
		bO = Q
		bP = R
		bQ = S
		bR = U
		bS = V
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	bJ = K
	bK = L
	bL = N
	bM = O
	bN = P
	bO = Q
	bP = R
	bQ = S
	bR = U
	bS = V
	goto h
Q:
	if e7 == 0 {
		bJ = eZ
		bK = e0
		bL = e1
		bM = e2
		bN = e3
		bO = e4
		bP = e5
		bQ = e6
		bR = e8
		bS = e9
		goto h
	}
	K = eZ
	L = e0
	N = e1
	O = e2
	P = e3
	Q = e4
	R = e5
	S = e6
	T = e7
	U = e8
	V = e9
	goto b
i:
	mC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < mC {
		goto R
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = mD
	if mD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
R:
	eZ = cD
	e0 = cF
	e1 = cG
	e2 = cH
	e3 = cI
	e4 = cJ
	e5 = cK
	e6 = cL
	e7 = cE
	e8 = cM
	e9 = cN
	goto Q
S:
	mB = 0
	cD = mr
	cE = ms
	be = mt
	cF = mu
	cG = mv
	cH = mw
	cI = mx
	cJ = my
	cK = mz
	cL = mA
	cM = mB
	cN = mB
	goto i
o:
	mr = dq
	ms = 0
	mt = dr
	mu = ds
	mv = dt
	mw = du
	mx = dv
	my = dw
	mz = dx
	mA = dy
	goto S
d:
	cC = 0
	dq = aw
	dr = ax
	ds = ay
	dt = cC
	du = cC
	dv = cC
	dw = cC
	dx = cC
	dy = az
	goto o
P:
	dH = 0
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[95])))
	fr = m.Env.PySequence_Contains(m, x, nj)
	a = m.M
	if dH <= fr {
		goto bK
	}
	dz = x
	dA = dH
	dB = 409
	goto B
bH:
	m9 = m.Env.PyObject_GetAttr(m, D, ff)
	a = m.M
	F = m9
	goto bI
bJ:
	na = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[104])))
	nb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(nb)+64))
	if fi == 0 {
		goto bL
	}
	dF = 408
	nc = m.G1
	nd = m.Env.Py_EnterRecursiveCall(m, nc+12836)
	a = m.M
	if nd == 0 {
		goto bM
	}
	aw = D
	ax = F
	ay = dF
	az = 0
	goto d
T:
	fn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fn {
		goto U
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fo
	if fo != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	fp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fp {
		goto V
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fq
	if fq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	x = fm
	goto P
bL:
	fk = 0
	fl = m.Env.PyObject_Call(m, F, fh, fk)
	a = m.M
	if fl != 0 {
		fm = fl
		goto T
	}
	aw = D
	ax = F
	ay = 408
	az = fk
	goto d
bM:
	dG = 0
	fj = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, F, fh, dG)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fj != 0 {
		fm = fj
		goto T
	}
	ne = m.Env.PyErr_Occurred(m)
	a = m.M
	if ne != 0 {
		aw = D
		ax = F
		ay = dF
		az = dG
		goto d
	}
	nf = m.G1
	ng = m.G28
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	m.Env.PyErr_SetString(m, nh, nf+47128)
	a = m.M
	aw = D
	ax = F
	ay = dF
	az = dG
	goto d
bK:
	if fr != 1 {
		goto bN
	}
	nk = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[105])))
	nl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(nl)+72))
	if ft == 0 {
		goto bO
	}
	nm = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, x, fs)
	a = m.M
	W = nm
bP:
	if W != 0 {
		goto bQ
	}
	dz = x
	dA = dH
	dB = 410
	goto B
W:
	rj = m.G1
	rk = m.G28
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	m.Env.PyErr_SetString(m, rl, rj+47128)
	a = m.M
	eY = 0
	K = mm
	L = mo
	N = eY
	O = mp
	P = eX
	Q = mn
	R = eX
	S = ml
	T = mq
	U = eY
	V = eY
	goto b
X:
	mh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mh {
		goto Y
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mi
	if mi != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Y:
	rf = Fn11646(m)
	a = m.M
	if rf != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = mg
	mj = m.G1
	if a5 != 0 {
		goto bS
	}
	mk = 26280
bT:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = mj + mk
	rg = m.G39
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	ri = m.Env.PyErr_Format(m, rh, mj+49410, e+176)
	a = m.M
bR:
	bd = 0
	eZ = x
	e0 = 410
	e1 = bd
	e2 = bd
	e3 = bd
	e4 = bd
	e5 = bd
	e6 = 0
	e7 = a5
	e8 = bd
	e9 = bd
	goto Q
C:
	ga = 0
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[97])))
	gb = m.Env.PySequence_Contains(m, s, nK)
	a = m.M
	if ga <= gb {
		goto bU
	}
	me = ga
	mf = 413
bV:
	cB = 0
	i = s
	j = me
	k = mf
	l = cB
	n = cB
	o = cB
	p = cB
	q = cB
	r = c
	goto a
D:
	s = bZ
	c = b0
	goto C
bN:
	nG = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[96])))
	f9 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < f9 {
		s = x
		c = dO
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = f9 + 1
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[96])))
	s = x
	c = nI
	goto C
bO:
	nn = m.Env.PyObject_GetAttr(m, x, fs)
	a = m.M
	W = nn
	goto bP
bQ:
	no = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[106])))
	np = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(np)+64))
	if fv == 0 {
		goto bW
	}
	nq = m.G1
	nr = m.Env.Py_EnterRecursiveCall(m, nq+12836)
	a = m.M
	if nr == 0 {
		goto bX
	}
	fA = 0
bY:
	fB = 0
	fX = 410
	fY = fB
	fZ = W
	f0 = fA
	f1 = fB
bZ:
	bY = 0
	K = x
	L = fX
	N = fY
	O = bY
	P = bY
	Q = bY
	R = bY
	S = bY
	T = fZ
	U = f0
	V = f1
	goto b
j:
	f7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f7 {
		goto D
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f8
	if f8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto D
Z:
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
	bZ = f5
	b0 = f6
	goto j
b0:
	f2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f2 {
		bZ = a5
		b0 = bX
		goto j
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f3
	if f3 != 0 {
		bZ = a5
		b0 = bX
		goto j
	}
	f4 = G
	f5 = a5
	f6 = bX
	goto Z
aa:
	fC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fC {
		goto ab
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fD
	if fD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ab:
	fE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	nt = m.G16
	if fE == nt {
		goto b1
	}
	nu = m.G22
	if fE != nu {
		goto b2
	}
	fF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if fF != 2 {
		bU = fF
		goto ac
	}
	fG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fH {
		fI = fG
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fH + 1
	nv = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fI = nv
b3:
	dJ = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if fJ <= 1073741823 {
		fQ = fJ
		fR = cY
		dM = dJ
		goto ad
	}
	bV = cY
	bW = dJ
ae:
	fS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fS {
		bZ = bV
		b0 = bW
		goto j
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fT
	if fT == 0 {
		f4 = A
		f5 = bV
		f6 = bW
		goto Z
	}
	bZ = bV
	b0 = bW
	goto j
bW:
	fy = 0
	fz = m.Env.PyObject_Call(m, W, fu, fy)
	a = m.M
	if fz != 0 {
		A = fz
		goto aa
	}
	fA = fy
	goto bY
bX:
	dI = 0
	fw = m.T0[fv].(func(*base.Module, int32, int32, int32) int32)(m, W, fu, dI)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fw != 0 {
		A = fw
		goto aa
	}
	fx = 410
	an = 0
	ns = m.Env.PyErr_Occurred(m)
	a = m.M
	if ns != 0 {
		K = x
		L = fx
		N = an
		O = dI
		P = an
		Q = an
		R = an
		S = an
		T = W
		U = an
		V = an
		goto b
	}
	ml = an
	mm = x
	mn = an
	eX = an
	mo = fx
	mp = dI
	mq = W
	goto W
b4:
	fU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fU {
		goto af
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fV
	if fV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	nD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(nD)+112))
	a5 = m.T0[dN].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if a5 != 0 {
		goto b5
	}
	mg = 0
	goto X
ag:
	aw = x
	ax = A
	ay = 410
	az = 0
	goto d
b2:
	G = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if G != 0 {
		goto b4
	}
	goto ag
ad:
	*(*int32)(unsafe.Add(a, uint32(dM))) = fQ + 1
	bV = fR
	bW = dM
	goto ae
b6:
	cZ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < fO {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fO + 1
b7:
	dL = *(*int32)(unsafe.Add(a, uint32(A)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741824 <= fP {
		bV = cZ
		bW = dL
		goto ae
	}
	fQ = fP
	fR = cZ
	dM = dL
	goto ad
ac:
	if bU < 3 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = 2
	nw = m.G1
	nx = m.G39
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = m.Env.PyErr_Format(m, ny, nw+98481, e+144)
	a = m.M
	goto ag
b1:
	fK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if fK == 2 {
		goto b6
	}
	bU = fK
	goto ac
b8:
	dK = 0
	fL = 410
	if bU < dK {
		aw = x
		ax = A
		ay = fL
		az = dK
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = bU
	fM = m.G1
	if bU == 1 {
		goto b9
	}
	fN = 26280
ca:
	*(*int32)(unsafe.Add(a, uint32(e)+164)) = fM + fN
	nA = m.G39
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_Format(m, nB, fM+49410, e+160)
	a = m.M
	aw = x
	ax = A
	ay = fL
	az = dK
	goto d
b9:
	fN = 99017
	goto ca
b5:
	bX = m.T0[dN].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if bX == 0 {
		mg = 1
		goto X
	}
	fW = 0
	nE = m.T0[dN].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	nF = Fn11647(m, nE, 2)
	a = m.M
	if fW <= nF {
		goto b0
	}
	fX = 410
	fY = fW
	fZ = a5
	f0 = G
	f1 = bX
	goto bZ
bU:
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if gb != 1 {
		goto cb
	}
	if 1073741823 < c0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c0 + 1
cc:
	gc = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = s
	gd = 0
	aK = m.Env.PyObject_VectorcallMethod(m, nM, e+196, int32(-2147483646), gd)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ge {
		goto ah
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gf
	if gf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	if aK != 0 {
		goto cd
	}
	me = gd
	mf = 414
	goto bV
k:
	md = 0
	ac = ct
	ad = md
	ae = cu
	af = cv
	ag = cw
	ah = cx
	ai = cy
	aj = cz
	ak = c
	al = md
	am = cA
	goto c
ai:
	ct = s
	cu = l7
	cv = 0
	cw = l8
	cx = l9
	cy = ma
	cz = mb
	cA = mc
	goto k
E:
	eW = 0
	l7 = eU
	l8 = eW
	l9 = eW
	ma = eW
	mb = eV
	mc = C
	goto ai
F:
	cs = 0
	if dj == cs {
		i = di
		j = cs
		k = dk
		l = dl
		n = dm
		o = dn
		p = do
		q = dp
		r = c
		goto a
	}
	cD = di
	cE = cs
	be = dj
	cF = dk
	cG = dl
	cH = dm
	cI = dn
	cJ = do
	cK = dp
	cL = c
	cM = cs
	cN = cs
	goto i
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = l4
	l5 = m.G1
	if lV != 0 {
		goto ce
	}
	l6 = 99017
cf:
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = l5 + l6
	rc = m.G39
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = m.Env.PyErr_Format(m, rd, l5+49410, e+96)
	a = m.M
	di = lU
	dj = lW
	dk = lX
	dl = lY
	dm = lZ
	dn = l1
	do = l2
	dp = l3
	goto F
ak:
	lR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lR {
		goto al
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = lS
	if lS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
al:
	eT = 0
	lT = 414
	rb = Fn11646(m)
	a = m.M
	if rb == eT {
		goto cg
	}
	dh = 0
	di = s
	dj = bv
	dk = lT
	dl = eT
	dm = dh
	dn = dh
	do = dh
	dp = dh
	goto F
l:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gJ {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = gJ + 1
ch:
	oa = m.G5
	ob = m.G34
	oc = m.G33
	gK = base.B2i32(d == oc) | (base.B2i32(d == ob) | base.B2i32(d == oa))
	if gK != 1 {
		goto ci
	}
	od = m.G33
	gN = base.B2i32(d == od)
cj:
	if gN != 0 {
		goto ck
	}
	g = 0
	f = b
cl:
	hh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hh {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hh + 1
cm:
	oB = m.G5
	oC = m.G34
	oD = m.G33
	c3 = base.B2i32(c == oD) | (base.B2i32(c == oC) | base.B2i32(c == oB))
	if c3 != 1 {
		goto cn
	}
	oE = m.G33
	hk = base.B2i32(c == oE)
co:
	if hk == 0 {
		t = f
		goto p
	}
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[95])))
	bx = m.Env.PyNumber_Add(m, oG, c)
	a = m.M
	if bx != 0 {
		goto cp
	}
	i = s
	j = 0
	k = 427
	l = f
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
G:
	d = dU
	b = bv
	goto l
cb:
	if 1073741823 < c0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c0 + 1
cq:
	n7 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[96])))
	gH = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < gH {
		gI = dV
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = gH + 1
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[96])))
	gI = n9
cr:
	d = gI
	b = s
	goto l
cd:
	gg = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+56))
	if gh == 0 {
		goto cs
	}
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	if gi != 0 {
		goto ct
	}
cs:
	nN = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = nN
	nO = m.G1
	nP = m.G26
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = m.Env.PyErr_Format(m, nQ, nO+62991, e)
	a = m.M
	aw = s
	ax = aK
	ay = 414
	az = c
	goto d
ct:
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[107])))
	C = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, aK, nT)
	a = m.M
	if C == 0 {
		aw = s
		ax = aK
		ay = 414
		az = c
		goto d
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gj {
		goto am
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gk
	if gk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
am:
	gl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	nU = m.G16
	if gl == nU {
		goto cu
	}
	nV = m.G22
	if gl != nV {
		goto cv
	}
	gm = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if gm != 2 {
		b1 = gm
		goto an
	}
	gn = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gp {
		gq = gn
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = gp + 1
	nW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gq = nW
cw:
	dP = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(dP)))
	if gr <= 1073741823 {
		gy = gr
		dS = dP
		gz = c1
		goto ao
	}
	b2 = dP
	b3 = c1
ap:
	gA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gA {
		d = b2
		b = b3
		goto l
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gB
	if gB != 0 {
		d = b2
		b = b3
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = b2
	b = b3
	goto l
cx:
	gC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gC {
		goto aq
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gD
	if gD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aq:
	n4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(n4)+112))
	bv = m.T0[dT].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if bv != 0 {
		goto cy
	}
	lQ = 0
	goto ak
ar:
	eU = 414
	eV = 0
	goto E
cv:
	H = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if H != 0 {
		goto cx
	}
	goto ar
ao:
	*(*int32)(unsafe.Add(a, uint32(dS))) = gy + 1
	b2 = dS
	b3 = gz
	goto ap
cz:
	c2 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	gw = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < gw {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = gw + 1
cA:
	dR = *(*int32)(unsafe.Add(a, uint32(C)+20))
	gx = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741824 <= gx {
		b2 = dR
		b3 = c2
		goto ap
	}
	gy = gx
	dS = dR
	gz = c2
	goto ao
an:
	if b1 < 3 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 2
	nX = m.G1
	nY = m.G39
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = m.Env.PyErr_Format(m, nZ, nX+98481, e+112)
	a = m.M
	goto ar
cu:
	gs = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if gs == 2 {
		goto cz
	}
	b1 = gs
	goto an
cB:
	dQ = 0
	gt = 414
	if b1 < dQ {
		eU = gt
		eV = dQ
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = b1
	gu = m.G1
	if b1 == 1 {
		goto cC
	}
	gv = 26280
cD:
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = gu + gv
	n1 = m.G39
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = m.Env.PyErr_Format(m, n2, gu+49410, e+128)
	a = m.M
	eU = gt
	eV = dQ
	goto E
cC:
	gv = 99017
	goto cD
cy:
	dU = m.T0[dT].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if dU == 0 {
		lQ = 1
		goto ak
	}
	gE = 0
	n5 = m.T0[dT].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	n6 = Fn11647(m, n5, 2)
	a = m.M
	if !(gE <= n6) {
		b4 = 0
		cD = s
		cE = dU
		be = bv
		cF = 414
		cG = b4
		cH = b4
		cI = b4
		cJ = b4
		cK = gE
		cL = c
		cM = H
		cN = b4
		goto i
	}
	gF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gF {
		goto G
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gG
	if gG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto G
as:
	lP = 0
	i = s
	j = lN
	k = lO
	l = lP
	n = lP
	o = b
	p = d
	q = b
	r = c
	goto a
ci:
	gL = 0
	gM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if gL <= gM {
		gN = gM
		goto cj
	}
	lN = gL
	lO = 421
	goto as
H:
	ct = s
	cu = eR
	cv = eS
	cw = 0
	cx = b
	cy = d
	cz = b
	cA = ao
	goto k
ck:
	oe = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[98])))
	of = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(of)+72))
	if gP == 0 {
		goto cE
	}
	og = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, d, gO)
	a = m.M
	ao = og
cF:
	dW = 0
	if ao != 0 {
		goto cG
	}
	lN = dW
	lO = 422
	goto as
cE:
	oh = m.Env.PyObject_GetAttr(m, d, gO)
	a = m.M
	ao = oh
	goto cF
cG:
	oi = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[99])))
	oj = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(oj)+64))
	if gR == 0 {
		goto cH
	}
	dX = 422
	ok = m.G1
	ol = m.Env.Py_EnterRecursiveCall(m, ok+12836)
	a = m.M
	if ol == 0 {
		goto cI
	}
	l7 = dX
	l8 = 0
	l9 = b
	ma = d
	mb = b
	mc = ao
	goto ai
at:
	gV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gV {
		goto au
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gW
	if gW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
au:
	oq = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[98])))
	or = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if gY == 0 {
		goto cJ
	}
	os = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, X, gX)
	a = m.M
	Y = os
cK:
	if Y != 0 {
		goto cL
	}
	i = s
	j = dW
	k = 423
	l = 0
	n = X
	o = b
	p = d
	q = b
	r = c
	goto a
cH:
	gT = 0
	gU = m.Env.PyObject_Call(m, ao, gQ, gT)
	a = m.M
	if gU != 0 {
		X = gU
		goto at
	}
	eR = 422
	eS = gT
	goto H
cI:
	dY = 0
	gS = m.T0[gR].(func(*base.Module, int32, int32, int32) int32)(m, ao, gQ, dY)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gS != 0 {
		X = gS
		goto at
	}
	om = m.Env.PyErr_Occurred(m)
	a = m.M
	if om != 0 {
		eR = dX
		eS = dY
		goto H
	}
	on = m.G1
	oo = m.G28
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	m.Env.PyErr_SetString(m, op, on+47128)
	a = m.M
	eR = dX
	eS = dY
	goto H
cJ:
	ot = m.Env.PyObject_GetAttr(m, X, gX)
	a = m.M
	Y = ot
	goto cK
cL:
	ou = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[100])))
	ov = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(ov)+64))
	if g0 == 0 {
		goto cM
	}
	ow = m.G1
	ox = m.Env.Py_EnterRecursiveCall(m, ow+12836)
	a = m.M
	if ox == 0 {
		goto cN
	}
	g6 = 0
cO:
	g7 = 0
	K = s
	L = 423
	N = g7
	O = X
	P = b
	Q = d
	R = b
	S = c
	T = Y
	U = g6
	V = g7
	goto b
av:
	g8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g8 {
		goto aw
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g9
	if g9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aw:
	ha = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ha {
		goto ax
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hb
	if hb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[97])))
	bw = m.Env.PyNumber_Add(m, oA, b5)
	a = m.M
	if bw != 0 {
		goto cP
	}
	i = s
	j = dW
	k = 424
	l = 0
	n = b5
	o = b
	p = d
	q = b
	r = c
	goto a
cM:
	g4 = 0
	g5 = m.Env.PyObject_Call(m, Y, gZ, g4)
	a = m.M
	if g5 != 0 {
		b5 = g5
		goto av
	}
	g6 = g4
	goto cO
cN:
	g1 = 0
	g2 = m.T0[g0].(func(*base.Module, int32, int32, int32) int32)(m, Y, gZ, g1)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g2 != 0 {
		b5 = g2
		goto av
	}
	g3 = 423
	dZ = 0
	oy = m.Env.PyErr_Occurred(m)
	a = m.M
	if oy == dZ {
		ml = c
		mm = s
		mn = d
		eX = b
		mo = g3
		mp = X
		mq = Y
		goto W
	}
	K = s
	L = g3
	N = dZ
	O = X
	P = b
	Q = d
	R = b
	S = c
	T = Y
	U = g1
	V = dZ
	goto b
cP:
	hc = Fn11768(m, b, bw, 1)
	a = m.M
	if hc == 0 {
		ct = s
		cu = 424
		cv = 0
		cw = b5
		cx = b
		cy = d
		cz = b
		cA = bw
		goto k
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hd {
		goto ay
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = he
	if he != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ay:
	hf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hf {
		goto az
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hg
	if hg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
az:
	g = b5
	f = hc
	goto cl
cn:
	hi = 0
	hj = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if hi <= hj {
		hk = hj
		goto co
	}
	i = s
	j = hi
	k = 426
	l = f
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
p:
	hq = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[101])))
	d0 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[102])))
	oI = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, oH, d0, oI)
	a = m.M
	if b6 == 0 {
		goto cQ
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hr {
		aq = b6
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = hr + 1
	aq = b6
aA:
	oM = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[103])))
	oN = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(oN)+72))
	if hv == 0 {
		goto cR
	}
	oO = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, aq, hu)
	a = m.M
	ar = oO
cS:
	if ar != 0 {
		goto cT
	}
	dq = s
	dr = aq
	ds = 428
	dt = t
	du = g
	dv = f
	dw = d
	dx = b
	dy = c
	goto o
cp:
	c4 = Fn11768(m, f, bx, 1)
	a = m.M
	if c4 == 0 {
		hl = 0
		K = s
		L = 427
		N = f
		O = g
		P = f
		Q = d
		R = b
		S = c
		T = bx
		U = hl
		V = hl
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hm {
		goto aB
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hn
	if hn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aB:
	ho = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ho {
		t = c4
		goto p
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hp
	if hp != 0 {
		t = c4
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = c4
	goto p
aC:
	i = s
	j = 0
	k = 428
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
cQ:
	hs = m.Env.PyErr_Occurred(m)
	a = m.M
	if hs == 0 {
		goto cU
	}
	oJ = m.G8
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = m.Env.PyErr_GivenExceptionMatches(m, hs, oK)
	a = m.M
	if oL == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	ht = Fn11659(m, d0)
	a = m.M
	if ht == 0 {
		goto aC
	}
	aq = ht
	goto aA
cR:
	oP = m.Env.PyObject_GetAttr(m, aq, hu)
	a = m.M
	ar = oP
	goto cS
cT:
	hw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hw {
		goto aD
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hx
	if hx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aD:
	oQ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	oR = m.G32
	if oQ == oR {
		goto cV
	}
	b7 = ar
	by = 0
	hC = e + 200
	hD = -2147483646
cW:
	oS = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = oS
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = by
	aL = Fn11643(m, b7, hC, hD)
	a = m.M
	if by == 0 {
		goto I
	}
	hE = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hE {
		goto I
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hF
	if hF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
I:
	hG = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hG {
		goto aE
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hH
	if hH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aE:
	d3 = 0
	if aL != 0 {
		goto cX
	}
	i = s
	j = d3
	k = 428
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
cV:
	d1 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < hy {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = hy + 1
cY:
	hz = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < hz {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = hz + 1
cZ:
	hA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hA {
		goto aF
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hB
	if hB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aF:
	b7 = d1
	by = d2
	hC = e + 196
	hD = 3
	goto cW
cX:
	hI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hI {
		goto aG
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hJ
	if hJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aG:
	oT = m.G5
	if aL == oT {
		goto c0
	}
	hK = 0
	hL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if hL <= 1073741823 {
		goto c1
	}
	aV = aL
	aW = hK
	aX = t
	aY = g
	aZ = f
	a0 = d
	a1 = b
	a2 = c
	a3 = aL
	goto f
c0:
	if c3 == 0 {
		goto c2
	}
	oU = m.G33
	hN = base.B2i32(c == oU)
c3:
	oW = m.G5
	if hN == 0 {
		Z = oW
		goto J
	}
	hO = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[101])))
	d4 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[102])))
	oY = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	b8 = m.Env.X_PyDict_GetItem_KnownHash(m, oX, d4, oY)
	a = m.M
	if b8 == 0 {
		goto c4
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hP {
		as = b8
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hP + 1
	as = b8
aH:
	o4 = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[103])))
	o5 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(o5)+72))
	if hT == 0 {
		goto c5
	}
	o6 = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, as, hS)
	a = m.M
	at = o6
c6:
	o8 = m.G5
	if at != 0 {
		goto c7
	}
	hU = 0
	K = o8
	L = 435
	N = t
	O = g
	P = f
	Q = d
	R = b
	S = c
	T = as
	U = hU
	V = hU
	goto b
c1:
	*(*int32)(unsafe.Add(a, uint32(aL))) = hL + 1
	aV = aL
	aW = hK
	aX = t
	aY = g
	aZ = f
	a0 = d
	a1 = b
	a2 = c
	a3 = aL
	goto f
c2:
	hM = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	oV = m.G5
	if 0 <= hM {
		hN = hM
		goto c3
	}
	i = oV
	j = 0
	k = 433
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
g:
	eQ = 0
	if bc == eQ {
		i = ba
		j = eQ
		k = bI
		l = bb
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	aV = ba
	aW = eQ
	aX = bb
	aY = g
	aZ = f
	a0 = d
	a1 = b
	a2 = c
	a3 = bc
	goto f
aI:
	if iE == 0 {
		eO = t
		eP = Z
		goto K
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iF {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = iF + 1
c8:
	iG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iG {
		goto aJ
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iH
	if iH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aJ:
	if c3 == 0 {
		goto c9
	}
	pv = m.G33
	iK = base.B2i32(c == pv)
da:
	if iK == 0 {
		h = b
		goto q
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[95])))
	bC = m.Env.PyNumber_Add(m, px, c)
	a = m.M
	if bC != 0 {
		goto db
	}
	iL = 0
	iM = 448
dc:
	i = Z
	j = iL
	k = iM
	l = b
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dd:
	iC = 0
	iD = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if iC <= iD {
		iE = iD
		goto aI
	}
	i = Z
	j = iC
	k = 444
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
de:
	iA = 0
	iB = *(*int32)(unsafe.Add(a, uint32(u)))
	if iB <= 1073741823 {
		goto df
	}
	aV = u
	aW = iA
	aX = t
	aY = g
	aZ = f
	a0 = d
	a1 = b
	a2 = c
	a3 = u
	goto f
J:
	if gK == 0 {
		goto dd
	}
	pu = m.G33
	iE = base.B2i32(d == pu)
	goto aI
c4:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ == 0 {
		goto aK
	}
	oZ = m.G8
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = m.G5
	o2 = m.Env.PyErr_GivenExceptionMatches(m, hQ, o0)
	a = m.M
	if o2 != 0 {
		goto dg
	}
	i = o1
	j = d3
	k = 435
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
aK:
	o3 = m.G5
	hR = Fn11659(m, d4)
	a = m.M
	if hR != 0 {
		as = hR
		goto aH
	}
	i = o3
	j = d3
	k = 435
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
c5:
	o7 = m.Env.PyObject_GetAttr(m, as, hS)
	a = m.M
	at = o7
	goto c6
c7:
	hV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hV {
		goto aL
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hW
	if hW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aL:
	o9 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	pa = m.G32
	if o9 == pa {
		goto dh
	}
	h1 = e + 200
	bz = 0
	b9 = at
	h2 = -2147483646
di:
	pb = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = pb
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = bz
	u = Fn11643(m, b9, h1, h2)
	a = m.M
	if bz == 0 {
		goto L
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < h3 {
		goto L
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = h4
	if h4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
L:
	h5 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < h5 {
		goto aM
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = h6
	if h6 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aM:
	pc = m.G5
	if u != 0 {
		goto dj
	}
	i = pc
	j = 0
	k = 435
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dh:
	d5 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < hX {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = hX + 1
dk:
	hY = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < hY {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = hY + 1
dl:
	hZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hZ {
		goto aN
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = h0
	if h0 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aN:
	h1 = e + 196
	bz = d6
	b9 = d5
	h2 = 3
	goto di
dj:
	pd = m.G5
	h7 = *(*int32)(unsafe.Add(a, uint32(pd)))
	if 1073741823 < h7 {
		goto aO
	}
	pe = m.G5
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(pe))) = h8
	if h8 != 0 {
		goto aO
	}
	pf = m.G5
	m.Env.X_Py_Dealloc(m, pf)
	a = m.M
aO:
	h9 = m.G5
	if u == h9 {
		Z = h9
		goto J
	}
	c5 = 0
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[95])))
	ia = m.Env.PySequence_Contains(m, u, ph)
	a = m.M
	if !(c5 <= ia) {
		i = u
		j = c5
		k = 438
		l = t
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	if ia != 0 {
		goto dm
	}
	c6 = 439
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[108])))
	aM = Fn11642(m, pj)
	a = m.M
	if aM == 0 {
		i = u
		j = c5
		k = c6
		l = t
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	pk = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	pl = m.G32
	if pk == pl {
		goto dn
	}
	d9 = 0
	ca = aM
	ig = e + 200
	ih = -2147483646
do:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = d9
	ea = Fn11643(m, ca, ig, ih)
	a = m.M
	Fn11623(m, d9)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ii {
		ba = u
		bI = c6
		bb = t
		bc = ea
		goto g
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ij
	if ij != 0 {
		ba = u
		bI = c6
		bb = t
		bc = ea
		goto g
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	ba = u
	bI = c6
	bb = t
	bc = ea
	goto g
dm:
	pm = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[105])))
	pn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	il = *(*int32)(unsafe.Add(a, uint32(pn)+72))
	if il == 0 {
		goto dp
	}
	po = m.T0[il].(func(*base.Module, int32, int32) int32)(m, u, ik)
	a = m.M
	a6 = po
dq:
	if a6 != 0 {
		goto dr
	}
	i = u
	j = c5
	k = 440
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dn:
	d7 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < ib {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = ib + 1
ds:
	ic = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < ic {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = ic + 1
dt:
	id = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < id {
		goto aP
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ie
	if ie != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aP:
	d9 = d8
	ca = d7
	ig = e + 196
	ih = 3
	goto do
dp:
	pp = m.Env.PyObject_GetAttr(m, u, ik)
	a = m.M
	a6 = pp
	goto dq
dr:
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[106])))
	bA = Fn11648(m, a6, pr)
	a = m.M
	if bA == 0 {
		dq = u
		dr = a6
		ds = 440
		dt = t
		du = g
		dv = f
		dw = d
		dx = b
		dy = c
		goto o
	}
	im = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < im {
		goto aQ
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = in
	if in != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aQ:
	io = 0
	ap = Fn11767(m, bA, 1, io)
	a = m.M
	if ap == 0 {
		K = u
		L = 440
		N = t
		O = g
		P = f
		Q = d
		R = b
		S = c
		T = bA
		U = io
		V = 0
		goto b
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ip {
		goto aR
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = iq
	if iq != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aR:
	ir = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ir {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ir + 1
du:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = eb
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ap
	bB = m.Env.PyObject_VectorcallMethod(m, pt, e+196, int32(-2147483647), eb)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < is {
		goto M
	}
	ec = is + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ec
	if ec != 0 {
		iu = ec
		goto dv
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < it {
		goto M
	}
	iu = it
dv:
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iv
	if iv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
M:
	if bB == 0 {
		i = u
		j = eb
		k = 440
		l = t
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	iw = 0
	ix = Fn11757(m, bB, c)
	a = m.M
	if !(iw <= ix) {
		ac = u
		ad = iw
		ae = 440
		af = t
		ag = g
		ah = f
		ai = d
		aj = b
		ak = c
		al = 0
		am = bB
		goto c
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iy {
		goto aS
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iz
	if iz != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aS:
	if ix != 0 {
		goto de
	}
	Z = u
	goto J
df:
	*(*int32)(unsafe.Add(a, uint32(u))) = iB + 1
	aV = u
	aW = iA
	aX = t
	aY = g
	aZ = f
	a0 = d
	a1 = b
	a2 = c
	a3 = u
	goto f
aT:
	lM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lM {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lM + 1
dw:
	aV = lL
	aW = lJ
	aX = lK
	aY = g
	aZ = f
	a0 = d
	a1 = b
	a2 = c
	a3 = l0
	goto f
K:
	lJ = 0
	lK = eO
	lL = eP
	goto aT
q:
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[102])))
	aN = Fn11642(m, pz)
	a = m.M
	if aN == 0 {
		goto aU
	}
	pA = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[103])))
	pB = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(pB)+72))
	if iT == 0 {
		goto dx
	}
	pC = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, aN, iS)
	a = m.M
	au = pC
dy:
	if au != 0 {
		goto dz
	}
	aA = Z
	aB = 0
	aC = 449
	aD = h
	aE = g
	aF = f
	aG = d
	aH = b
	aI = c
	aJ = aN
	goto e
db:
	c7 = Fn11768(m, b, bC, 1)
	a = m.M
	if c7 != 0 {
		goto dA
	}
	iN = 0
	ac = Z
	ad = iN
	ae = 448
	af = b
	ag = g
	ah = f
	ai = d
	aj = b
	ak = c
	al = iN
	am = bC
	goto c
c9:
	iI = 0
	iJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if iI <= iJ {
		iK = iJ
		goto da
	}
	iL = iI
	iM = 447
	goto dc
dA:
	iO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < iO {
		goto aV
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = iP
	if iP != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aV:
	iQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iQ {
		h = c7
		goto q
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = iR
	if iR != 0 {
		h = c7
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = c7
	goto q
aU:
	i = Z
	j = 0
	k = 449
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dx:
	pD = m.Env.PyObject_GetAttr(m, aN, iS)
	a = m.M
	au = pD
	goto dy
dz:
	iU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iU {
		goto aW
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iV
	if iV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aW:
	pE = *(*int32)(unsafe.Add(a, uint32(au)+4))
	pF = m.G32
	if pE == pF {
		goto dB
	}
	i0 = e + 200
	ef = 0
	cb = au
	i1 = -2147483646
dC:
	pG = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = pG
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ef
	v = Fn11643(m, cb, i0, i1)
	a = m.M
	Fn11623(m, ef)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < i2 {
		goto aX
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = i3
	if i3 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aX:
	if v == 0 {
		goto aU
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i4 {
		goto aY
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = i5
	if i5 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aY:
	pH = m.G5
	if v == pH {
		goto dD
	}
	c8 = 0
	pI = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[95])))
	i6 = m.Env.PySequence_Contains(m, v, pJ)
	a = m.M
	if c8 <= i6 {
		goto dE
	}
	i = v
	j = c8
	k = 452
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dB:
	ed = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(au)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < iW {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = iW + 1
dF:
	iX = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < iX {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = iX + 1
dG:
	iY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iY {
		goto aZ
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iZ
	if iZ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aZ:
	i0 = e + 196
	ef = ee
	cb = ed
	i1 = 3
	goto dC
a0:
	lG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lG {
		goto a1
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = lH
	if lH != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a1:
	lI = 454
	ra = Fn11646(m)
	a = m.M
	if ra == 0 {
		goto dH
	}
	di = v
	dj = aP
	dk = lI
	dl = h
	dm = g
	dn = f
	do = d
	dp = b
	goto F
a2:
	i = ab
	j = 0
	k = 455
	l = h
	n = g
	o = f
	p = d
	q = b
	r = aa
	goto a
N:
	bf = eN
	bg = eL
	bh = h
	bi = g
	bj = f
	bk = d
	bl = b
	bm = eK
	bn = eM
	goto m
a3:
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
	eK = lA
	eL = lB
	eM = lD
	eN = lE
	goto N
dD:
	if c3 == 0 {
		goto dI
	}
	qd = m.G33
	j2 = base.B2i32(c == qd)
dJ:
	qf = m.G5
	if j2 == 0 {
		eO = h
		eP = qf
		goto K
	}
	qg = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[102])))
	qi = m.G5
	aR = Fn11642(m, qh)
	a = m.M
	if aR == 0 {
		lz = qi
		goto a4
	}
	qj = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[103])))
	qk = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(qk)+72))
	if j4 == 0 {
		goto dK
	}
	ql = m.T0[j4].(func(*base.Module, int32, int32) int32)(m, aR, j3)
	a = m.M
	av = ql
dL:
	qn = m.G5
	if av != 0 {
		goto dM
	}
	j5 = 0
	K = qn
	L = 459
	N = h
	O = g
	P = f
	Q = d
	R = b
	S = c
	T = aR
	U = j5
	V = j5
	goto b
dE:
	if i6 != 0 {
		goto dN
	}
	c9 = 453
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[109])))
	aO = Fn11642(m, pL)
	a = m.M
	if aO == 0 {
		i = v
		j = c8
		k = c9
		l = h
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	pM = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	pN = m.G32
	if pM == pN {
		goto dO
	}
	ei = 0
	cc = aO
	jb = e + 200
	jc = -2147483646
dP:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ei
	ej = Fn11643(m, cc, jb, jc)
	a = m.M
	Fn11623(m, ei)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jd {
		ba = v
		bI = c9
		bb = h
		bc = ej
		goto g
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = je
	if je != 0 {
		ba = v
		bI = c9
		bb = h
		bc = ej
		goto g
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	ba = v
	bI = c9
	bb = h
	bc = ej
	goto g
dN:
	pO = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[105])))
	pP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(pP)+72))
	if jg == 0 {
		goto dQ
	}
	pQ = m.T0[jg].(func(*base.Module, int32, int32) int32)(m, v, jf)
	a = m.M
	a7 = pQ
dR:
	if a7 != 0 {
		goto dS
	}
	i = v
	j = c8
	k = 454
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dO:
	eg = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	i7 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < i7 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = i7 + 1
dT:
	i8 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < i8 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = i8 + 1
dU:
	i9 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < i9 {
		goto a5
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ja
	if ja != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a5:
	ei = eh
	cc = eg
	jb = e + 196
	jc = 3
	goto dP
dQ:
	pR = m.Env.PyObject_GetAttr(m, v, jf)
	a = m.M
	a7 = pR
	goto dR
dS:
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[106])))
	y = Fn11648(m, a7, pT)
	a = m.M
	if y == 0 {
		dq = v
		dr = a7
		ds = 454
		dt = h
		du = g
		dv = f
		dw = d
		dx = b
		dy = c
		goto o
	}
	jh = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jh {
		goto a6
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ji
	if ji != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a6:
	jj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	pU = m.G16
	if jj == pU {
		goto dV
	}
	pV = m.G22
	if jj != pV {
		goto dW
	}
	jk = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if jk != 2 {
		cd = jk
		goto a7
	}
	jl = *(*int32)(unsafe.Add(a, uint32(y)+12))
	da = *(*int32)(unsafe.Add(a, uint32(jl)))
	jm = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < jm {
		jn = jl
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = jm + 1
	pW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jn = pW
dX:
	ek = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(ek)))
	if jo <= 1073741823 {
		en = ek
		jv = jo
		jw = da
		goto a8
	}
	ce = ek
	cf = da
a9:
	jx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jx {
		aa = ce
		ab = cf
		goto r
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jy
	if jy == 0 {
		jE = ce
		jF = y
		jG = cf
		goto ba
	}
	aa = ce
	ab = cf
r:
	jH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jH {
		goto bb
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jI
	if jI != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bb:
	jJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jJ {
		goto bc
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jK
	if jK != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bc:
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[109])))
	aQ = Fn11642(m, p8)
	a = m.M
	if aQ == 0 {
		goto a2
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	qa = m.G32
	if p9 == qa {
		goto dY
	}
	ch = aQ
	jP = e + 200
	er = 0
	jQ = -2147483646
dZ:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = er
	bD = Fn11643(m, ch, jP, jQ)
	a = m.M
	Fn11623(m, er)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jR {
		goto bd
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jS
	if jS != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bd:
	if bD == 0 {
		goto a2
	}
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[95])))
	bE = m.Env.PyNumber_Add(m, bD, qc)
	a = m.M
	if bE != 0 {
		goto d0
	}
	jT = 0
	ac = ab
	ad = jT
	ae = 455
	af = h
	ag = g
	ah = f
	ai = d
	aj = b
	ak = aa
	al = jT
	am = bD
	goto c
ba:
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
	aa = jE
	ab = jG
	goto r
dW:
	I = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if I != 0 {
		goto d1
	}
	ct = v
	cu = 454
	cv = h
	cw = g
	cx = f
	cy = d
	cz = b
	cA = y
	goto k
a8:
	*(*int32)(unsafe.Add(a, uint32(en))) = jv + 1
	ce = en
	cf = jw
	goto a9
d2:
	db = *(*int32)(unsafe.Add(a, uint32(y)+16))
	jt = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < jt {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = jt + 1
d3:
	em = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ju = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741824 <= ju {
		ce = em
		cf = db
		goto a9
	}
	en = em
	jv = ju
	jw = db
	goto a8
a7:
	if cd < 3 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 2
	pX = m.G1
	pY = m.G39
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	p0 = m.Env.PyErr_Format(m, pZ, pX+98481, e+64)
	a = m.M
	ct = v
	cu = 454
	cv = h
	cw = g
	cx = f
	cy = d
	cz = b
	cA = y
	goto k
dV:
	jp = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if jp == 2 {
		goto d2
	}
	cd = jp
	goto a7
d4:
	el = 0
	jq = 454
	if !(el <= cd) {
		ac = v
		ad = el
		ae = jq
		af = h
		ag = g
		ah = f
		ai = d
		aj = b
		ak = c
		al = 0
		am = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = cd
	jr = m.G1
	if cd == 1 {
		goto d5
	}
	js = 26280
d6:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = jr + js
	p1 = m.G39
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	p3 = m.Env.PyErr_Format(m, p2, jr+49410, e+80)
	a = m.M
	ac = v
	ad = el
	ae = jq
	af = h
	ag = g
	ah = f
	ai = d
	aj = b
	ak = c
	al = 0
	am = y
	goto c
d5:
	js = 99017
	goto d6
d1:
	jz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jz {
		goto be
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jA
	if jA != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
be:
	p4 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(p4)+112))
	aP = m.T0[eo].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if aP == 0 {
		lF = 0
		goto a0
	}
	cg = m.T0[eo].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if cg == 0 {
		lF = 1
		goto a0
	}
	jB = 0
	p5 = m.T0[eo].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	p6 = Fn11647(m, p5, 2)
	a = m.M
	if !(jB <= p6) {
		cD = v
		cE = cg
		be = aP
		cF = 454
		cG = h
		cH = g
		cI = f
		cJ = d
		cK = b
		cL = c
		cM = I
		cN = jB
		goto i
	}
	jC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jC {
		aa = cg
		ab = aP
		goto r
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jD
	if jD != 0 {
		aa = cg
		ab = aP
		goto r
	}
	jE = cg
	jF = I
	jG = aP
	goto ba
dY:
	ep = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	jL = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < jL {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = jL + 1
d7:
	jM = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < jM {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = jM + 1
d8:
	jN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jN {
		goto bf
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jO
	if jO != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bf:
	ch = ep
	jP = e + 196
	er = eq
	jQ = 3
	goto dZ
d0:
	jU = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jU {
		goto bg
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jV
	if jV != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bg:
	jW = 0
	dc = Fn11768(m, bE, aa, jW)
	a = m.M
	if dc == 0 {
		mr = ab
		ms = jW
		mt = bE
		mu = 455
		mv = h
		mw = g
		mx = f
		my = d
		mz = b
		mA = aa
		goto S
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jX {
		eK = aa
		eL = 0
		eM = dc
		eN = ab
		goto N
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jY
	jZ = 0
	if jY != 0 {
		eK = aa
		eL = jZ
		eM = dc
		eN = ab
		goto N
	}
	lA = aa
	lB = jZ
	lC = bE
	lD = dc
	lE = ab
	goto a3
dI:
	j0 = 0
	j1 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	qe = m.G5
	if j0 <= j1 {
		j2 = j1
		goto dJ
	}
	i = qe
	j = j0
	k = 457
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
a4:
	i = lz
	j = 0
	k = 459
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dK:
	qm = m.Env.PyObject_GetAttr(m, aR, j3)
	a = m.M
	av = qm
	goto dL
dM:
	j6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < j6 {
		goto bh
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = j7
	if j7 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bh:
	qo = *(*int32)(unsafe.Add(a, uint32(av)+4))
	qp = m.G32
	if qo == qp {
		goto d9
	}
	eu = 0
	kc = e + 200
	ci = av
	kd = -2147483646
ea:
	qq = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = qq
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = eu
	w = Fn11643(m, ci, kc, kd)
	a = m.M
	Fn11623(m, eu)
	a = m.M
	ke = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ke {
		goto bi
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kf
	if kf != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bi:
	qr = m.G5
	if w == 0 {
		lz = qr
		goto a4
	}
	qs = m.G5
	kg = *(*int32)(unsafe.Add(a, uint32(qs)))
	if 1073741823 < kg {
		goto bj
	}
	qt = m.G5
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(qt))) = kh
	if kh != 0 {
		goto bj
	}
	qu = m.G5
	m.Env.X_Py_Dealloc(m, qu)
	a = m.M
bj:
	ki = m.G5
	if w == ki {
		eO = h
		eP = ki
		goto K
	}
	dd = 0
	qv = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[95])))
	kj = m.Env.PySequence_Contains(m, w, qw)
	a = m.M
	if dd <= kj {
		goto eb
	}
	i = w
	j = dd
	k = 462
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
d9:
	es = *(*int32)(unsafe.Add(a, uint32(av)+8))
	et = *(*int32)(unsafe.Add(a, uint32(av)+12))
	j8 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < j8 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = j8 + 1
ec:
	j9 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < j9 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = j9 + 1
ed:
	ka = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ka {
		goto bk
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kb
	if kb != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bk:
	eu = et
	kc = e + 196
	ci = es
	kd = 3
	goto ea
eb:
	if kj != 0 {
		goto ee
	}
	kk = 463
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[109])))
	aS = Fn11642(m, qy)
	a = m.M
	if aS != 0 {
		goto ef
	}
	i = w
	j = dd
	k = kk
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
ee:
	qF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[105])))
	qG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(qG)+72))
	if kH == 0 {
		goto eg
	}
	qH = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, w, kG)
	a = m.M
	a8 = qH
eh:
	if a8 != 0 {
		goto ei
	}
	i = w
	j = dd
	k = 465
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
ef:
	qz = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	qA = m.G32
	if qz == qA {
		goto ej
	}
	kp = e + 200
	ex = 0
	cj = aS
	kq = -2147483646
ek:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ex
	ck = Fn11643(m, cj, kp, kq)
	a = m.M
	Fn11623(m, ex)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kr {
		goto bl
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ks
	if ks != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bl:
	kt = 0
	if ck != 0 {
		goto el
	}
	i = w
	j = kt
	k = kk
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
ej:
	ev = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	kl = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < kl {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = kl + 1
em:
	km = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < km {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = km + 1
en:
	kn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kn {
		goto bm
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ko
	if ko != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bm:
	kp = e + 196
	ex = ew
	cj = ev
	kq = 3
	goto ek
el:
	ku = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ku {
		goto bn
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kv
	if kv != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bn:
	kw = 464
	qB = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[108])))
	aT = Fn11642(m, qC)
	a = m.M
	if aT == 0 {
		i = ck
		j = kt
		k = kw
		l = h
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	qD = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	qE = m.G32
	if qD == qE {
		goto eo
	}
	eA = 0
	cl = aT
	kB = e + 200
	kC = -2147483646
ep:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = ck
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = eA
	kD = Fn11643(m, cl, kB, kC)
	a = m.M
	Fn11623(m, eA)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kE {
		goto bo
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = kF
	if kF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bo:
	eB = 0
	if kD == eB {
		i = ck
		j = eB
		k = kw
		l = h
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	bf = ck
	bg = eB
	bh = h
	bi = g
	bj = f
	bk = d
	bl = b
	bm = c
	bn = kD
	goto m
eo:
	ey = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	kx = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < kx {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = kx + 1
eq:
	ky = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < ky {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = ky + 1
er:
	kz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kz {
		goto bp
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kA
	if kA != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bp:
	eA = ez
	cl = ey
	kB = e + 196
	kC = 3
	goto ep
eg:
	qI = m.Env.PyObject_GetAttr(m, w, kG)
	a = m.M
	a8 = qI
	goto eh
ei:
	qJ = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[106])))
	B = Fn11648(m, a8, qK)
	a = m.M
	if B == 0 {
		kI = 0
		ac = w
		ad = kI
		ae = 465
		af = h
		ag = g
		ah = f
		ai = d
		aj = b
		ak = c
		al = kI
		am = a8
		goto c
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kJ {
		goto bq
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kK
	if kK != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bq:
	kL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	qL = m.G16
	if kL == qL {
		goto es
	}
	qM = m.G22
	if kL != qM {
		goto et
	}
	kM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if kM != 2 {
		cm = kM
		goto br
	}
	kN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	de = *(*int32)(unsafe.Add(a, uint32(kN)))
	kO = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kO {
		kP = kN
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = kO + 1
	qN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	kP = qN
eu:
	eC = *(*int32)(unsafe.Add(a, uint32(kP)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(eC)))
	if kQ <= 1073741823 {
		kX = kQ
		eF = eC
		kY = de
		goto bs
	}
	cn = eC
	co = de
bt:
	kZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kZ {
		z = cn
		E = co
		goto s
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = k0
	if k0 == 0 {
		k6 = cn
		k7 = B
		k8 = co
		goto bu
	}
	z = cn
	E = co
s:
	k9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < k9 {
		goto bv
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = la
	if la != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bv:
	lb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lb {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = lb + 1
ev:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = lc
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = z
	qY = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[93])))
	bF = m.Env.PyObject_VectorcallMethod(m, qZ, e+196, int32(-2147483647), lc)
	a = m.M
	Fn11623(m, z)
	a = m.M
	if bF != 0 {
		goto ew
	}
	i = E
	j = z
	k = 466
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
bw:
	lv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lv {
		goto bx
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lw
	if lw != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bx:
	q6 = Fn11646(m)
	a = m.M
	if q6 != 0 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lu
	lx = m.G1
	if a9 != 0 {
		goto ey
	}
	ly = 26280
ez:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = lx + ly
	q7 = m.G39
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	q9 = m.Env.PyErr_Format(m, q8, lx+49410, e+48)
	a = m.M
ex:
	bJ = w
	bK = 465
	bL = h
	bM = g
	bN = f
	bO = d
	bP = b
	bQ = c
	bR = 0
	bS = a9
	goto h
bu:
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
	z = k6
	E = k8
	goto s
eA:
	k1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < k1 {
		goto by
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = k2
	if k2 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
by:
	qV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(qV)+112))
	a9 = m.T0[eG].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if a9 != 0 {
		goto eB
	}
	lu = 0
	goto bw
bz:
	aA = w
	aB = 0
	aC = 465
	aD = h
	aE = g
	aF = f
	aG = d
	aH = b
	aI = c
	aJ = B
	goto e
et:
	J = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if J != 0 {
		goto eA
	}
	goto bz
bs:
	*(*int32)(unsafe.Add(a, uint32(eF))) = kX + 1
	cn = eF
	co = kY
	goto bt
eC:
	df = *(*int32)(unsafe.Add(a, uint32(B)+16))
	kV = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kV {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = kV + 1
eD:
	eE = *(*int32)(unsafe.Add(a, uint32(B)+20))
	kW = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741824 <= kW {
		cn = eE
		co = df
		goto bt
	}
	kX = kW
	eF = eE
	kY = df
	goto bs
br:
	if cm < 3 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 2
	qO = m.G1
	qP = m.G39
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	qR = m.Env.PyErr_Format(m, qQ, qO+98481, e+16)
	a = m.M
	goto bz
es:
	kR = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if kR == 2 {
		goto eC
	}
	cm = kR
	goto br
eE:
	eD = 0
	kS = 465
	if !(eD <= cm) {
		aA = w
		aB = eD
		aC = kS
		aD = h
		aE = g
		aF = f
		aG = d
		aH = b
		aI = c
		aJ = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cm
	kT = m.G1
	if cm == 1 {
		goto eF
	}
	kU = 26280
eG:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = kT + kU
	qS = m.G39
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	qU = m.Env.PyErr_Format(m, qT, kT+49410, e+32)
	a = m.M
	aA = w
	aB = eD
	aC = kS
	aD = h
	aE = g
	aF = f
	aG = d
	aH = b
	aI = c
	aJ = B
	goto e
eF:
	kU = 99017
	goto eG
eB:
	cp = m.T0[eG].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if cp == 0 {
		lu = 1
		goto bw
	}
	k3 = 0
	qW = m.T0[eG].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	qX = Fn11647(m, qW, 2)
	a = m.M
	if !(k3 <= qX) {
		cD = w
		cE = J
		be = cp
		cF = 465
		cG = h
		cH = g
		cI = f
		cJ = d
		cK = b
		cL = c
		cM = k3
		cN = a9
		goto i
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < k4 {
		z = cp
		E = a9
		goto s
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = k5
	if k5 != 0 {
		z = cp
		E = a9
		goto s
	}
	k6 = cp
	k7 = J
	k8 = a9
	goto bu
ew:
	ld = Fn11757(m, bF, c)
	a = m.M
	if !(0 <= ld) {
		aA = E
		aB = z
		aC = 466
		aD = h
		aE = g
		aF = f
		aG = d
		aH = b
		aI = c
		aJ = bF
		goto e
	}
	le = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < le {
		goto bA
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = lf
	if lf != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bA:
	if ld == 0 {
		lJ = z
		lK = h
		lL = E
		goto aT
	}
	lg = 467
	q0 = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[109])))
	aU = Fn11642(m, q1)
	a = m.M
	if aU == 0 {
		i = E
		j = z
		k = lg
		l = h
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	q3 = m.G32
	if q2 == q3 {
		goto eH
	}
	cq = aU
	eJ = 0
	ll = e + 200
	lm = -2147483646
eI:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = eJ
	bG = Fn11643(m, cq, ll, lm)
	a = m.M
	Fn11623(m, eJ)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ln {
		goto bB
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = lo
	if lo != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bB:
	if bG != 0 {
		goto eJ
	}
	i = E
	j = z
	k = lg
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
eH:
	eH = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	lh = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < lh {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = lh + 1
eK:
	li = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < li {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = li + 1
eL:
	lj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lj {
		goto bC
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lk
	if lk != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bC:
	cq = eH
	eJ = eI
	ll = e + 196
	lm = 3
	goto eI
eJ:
	q4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[95])))
	bH = m.Env.PyNumber_Add(m, bG, q5)
	a = m.M
	if bH == 0 {
		aA = E
		aB = z
		aC = 467
		aD = h
		aE = g
		aF = f
		aG = d
		aH = b
		aI = c
		aJ = bG
		goto e
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < lp {
		goto bD
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = lq
	if lq != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bD:
	lr = 0
	dg = Fn11768(m, bH, z, lr)
	a = m.M
	if dg == 0 {
		ac = E
		ad = z
		ae = 467
		af = h
		ag = g
		ah = f
		ai = d
		aj = b
		ak = c
		al = lr
		am = bH
		goto c
	}
	ls = *(*int32)(unsafe.Add(a, uint32(bH)))
	if !(ls <= 1073741823) {
		bf = E
		bg = z
		bh = h
		bi = g
		bj = f
		bk = d
		bl = b
		bm = c
		bn = dg
		goto m
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = lt
	if lt == 0 {
		lA = c
		lB = z
		lC = bH
		lD = dg
		lE = E
		goto a3
	}
	bf = E
	bg = z
	bh = h
	bi = g
	bj = f
	bk = d
	bl = b
	bm = c
	bn = dg
	goto m
ey:
	ly = 99017
	goto ez
dH:
	lU = v
	lV = base.B2i32(aP == 0)
	lW = aP
	lX = lI
	lY = h
	lZ = g
	l1 = f
	l2 = d
	l3 = b
	l4 = lF
	goto aj
cg:
	cr = 0
	lU = s
	lV = base.B2i32(bv == cr)
	lW = bv
	lX = lT
	lY = eT
	lZ = cr
	l1 = cr
	l2 = cr
	l3 = cr
	l4 = lQ
	goto aj
ce:
	l6 = 26280
	goto cf
bS:
	mk = 99017
	goto bT
}
