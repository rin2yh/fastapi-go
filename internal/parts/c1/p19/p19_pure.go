//go:build !arm64 && !amd64

package p19

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p18"
	"unsafe"
)

func Fn299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ff, C9, b, kR, dF, kS, Da, kT, kU, ck, Db, Dc, kV, kW, kX, kY int32
	var kZ, k0, f, k1, Dd, k2, De, k3, Df, Dg, bF, fg, k4, k5, Dh, Di int32
	var k6, Dj, k7, k8, Dk, k9, Dl, la, Dm, Dn, aH, lb, dG, Do, lc, Dp int32
	var ld, Dq, Dr, fh, dH, le, lf, Ds, Dt, fi, fj, Du, h, Dv, fk, lg int32
	var Dw, Dx, c, lh, Dy, fl, Dz, cl, li, lj, DA, DB, DC, lk, DD, fm int32
	var DE, dI, DF, DG, fn, cm, ll, lm, fo, fp, fq, ln, lo, a4, dJ, dK int32
	var DH, lp, DI, lq, lr, fr, ls, lt, lu, d, DJ, fs, ft, Z, lv, dL int32
	var lw, aI, lx, DK, e, DL, ly, DM, lz, DN, lA, DO, fu, DP, cn, lB int32
	var lC, DQ, DR, DS, lD, fv, lE, lF, lG, fw, lH, lI, lJ, lK, DT, fx int32
	var DU, co, lL, lM, lN, DV, DW, DX, lO, aq, DY, lP, DZ, lQ, D0, D1 int32
	var fy, aJ, D2, D3, fz, fA, lR, lS, lT, lU, lV, lW, cp, D4, D5, D6 int32
	var lX, D7, dM, lY, lZ, fB, l4, l5, dN, l6, l7, aK, l8, D8, D9, l9 int32
	var ma, fC, mb, Ea, mc, fD, md, me, cq, Eb, Ec, Ed, Ee, fE, mf, mg int32
	var Ef, Eg, Eh, dO, mh, fF, mi, cr, fG, mj, mk, fH, ml, mm, fI, mn int32
	var Ei, fJ, a5, Ej, mo, mp, fK, mq, mr, dP, Ek, ms, El, Em, En, fL int32
	var mt, mu, mv, mw, mx, Eo, Ep, Eq, my, mz, mA, mB, mC, cs, ct, mD int32
	var mE, Er, mF, mG, mH, mI, Es, fM, Et, cu, mJ, mK, Eu, Ev, Ew, mL int32
	var fN, mM, mN, mO, fO, mP, mQ, Ex, mR, Ey, fP, Ez, cv, mS, mT, mU int32
	var EA, EB, EC, mV, fQ, ED, fR, EE, cw, mW, mX, EF, EG, EH, mY, fS int32
	var mZ, m0, m1, dQ, m2, fT, m3, m4, m5, EI, fU, EJ, cx, m6, m7, EK int32
	var EL, EM, m8, fV, m9, na, nb, fW, nc, nd, ne, EN, fX, EO, EP, nf int32
	var dR, ng, nh, EQ, bG, ni, nj, nk, ER, ES, nl, nm, dS, nn, no, ET int32
	var L, np, fY, fZ, EU, EV, EW, aL, EX, EY, EZ, E0, E1, f0, nq, cy int32
	var nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, b4, f1, nB, nC, nD, nE int32
	var f2, nF, nG, f3, nH, nI, nJ, nK, E2, b5, E3, E4, E5, dT, nL, f4 int32
	var E6, nM, E7, E8, E9, Fa, Fb, Fc, Fd, Fe, Ff, Fg, Fh, cz, nN, Fi int32
	var Fj, f5, f6, nO, nP, nQ, f7, nR, nS, nT, Fk, Fl, f8, nU, nV, f9 int32
	var nW, nX, nY, Fm, Fn, ga, nZ, n0, gb, n1, n2, n3, Fo, Fp, gc, n4 int32
	var n5, gd, n6, n7, n8, n9, Fq, Fr, ge, dU, oa, ob, Fs, oc, Ft, Fu int32
	var T, Fv, Fw, Fx, aa, bH, gf, Fy, Fz, od, oe, FA, of, FB, og, FC int32
	var FD, gg, gh, FE, FF, gi, gj, oh, oi, gk, gl, gm, oj, ok, dV, dW int32
	var FG, FH, FI, ol, k, FJ, gn, om, on, gp, oo, op, cA, oq, FK, FL int32
	var or, os, gq, ot, FM, ou, gr, ov, ow, cB, FN, FO, FP, FQ, gs, ox int32
	var oy, FR, FS, FT, gt, oz, gu, oA, oB, oC, oD, oE, oF, oG, oH, FU int32
	var gv, gw, FV, oI, oJ, FW, FX, FY, b6, gx, oK, oL, ar, dX, a6, FZ int32
	var F0, oM, gy, F1, oN, F2, oO, F3, F4, gz, gA, F5, F6, gB, gC, oP int32
	var oQ, gD, gE, gF, oR, oS, dY, dZ, F7, F8, F9, oT, l, Ga, gG, oU int32
	var oV, gH, oW, oX, cC, oY, Gb, Gc, oZ, o0, gI, o1, Gd, o2, gJ, o3 int32
	var o4, cD, Ge, Gf, Gg, Gh, gK, o5, o6, Gi, Gj, Gk, gL, o7, gM, o8 int32
	var o9, pa, pb, pc, pd, pe, pf, Gl, gN, gO, Gm, pg, ph, Gn, Go, Gp int32
	var cE, gP, pi, pj, bI, gQ, cF, pk, Gq, Gr, b7, gR, pl, pm, pn, po int32
	var pp, pq, pr, ps, pt, gS, d0, pu, Gs, gT, pv, Gt, gU, pw, px, gV int32
	var py, pz, gW, pA, pB, d1, Gu, Gv, gX, pC, pD, gY, pE, pF, pG, Gw int32
	var Gx, pH, as, Gy, pI, Gz, pJ, GA, GB, gZ, g0, GC, GD, g1, cG, pK int32
	var pL, g2, g3, g4, pM, pN, d2, cH, d3, GE, GF, GG, GH, g5, pO, pP int32
	var d4, g6, pQ, pR, pS, aM, pT, GI, GJ, pU, pV, g7, pW, GK, pX, g8 int32
	var pY, pZ, cI, GL, GM, GN, GO, g9, p0, p1, GP, GQ, GR, ha, p2, hb int32
	var p3, hc, p4, p5, U, hd, p6, p7, he, GS, hf, hg, p8, p9, qa, qb int32
	var qc, GT, qd, qe, GU, GV, GW, qf, GX, GY, qg, qh, hh, qi, qj, d5 int32
	var hi, qk, ql, GZ, G2, hj, qm, qn, qo, hk, qp, qq, cJ, G3, G4, qr int32
	var hl, G6, G7, G8, hm, G9, qs, d6, hn, qt, qu, ho, qv, qw, i, qx int32
	var qy, qz, qA, qB, Ha, Hb, Hc, a7, qC, Hd, He, Hf, Hg, qD, qE, bJ int32
	var Hh, d7, qF, qG, qH, hp, aN, hq, Hi, qI, Hj, Hk, Hl, Hm, Hn, Ho int32
	var Hp, Hq, Hr, Hs, Ht, cK, Hu, Hv, hr, qJ, qK, qL, hs, qM, qN, b8 int32
	var Hw, Hx, qO, d8, Hy, Hz, qP, bK, HA, qQ, HB, HC, HD, qR, HE, HF int32
	var HG, HH, d9, HI, qS, ht, qT, qU, qV, qW, qX, qY, HJ, HK, HL, hu int32
	var hv, qZ, q0, q1, HM, HN, hw, q2, q3, q4, hx, q5, q6, cL, HO, HP int32
	var hy, ea, q7, hz, q8, q9, hA, HQ, ra, hB, rb, rc, hC, HR, HS, HT int32
	var rd, hD, re, rf, rg, HU, rh, ri, HV, HW, hE, rj, rk, rl, hF, rm int32
	var rn, cM, HX, HY, hG, aO, HZ, ro, hH, rp, rq, a8, rr, H0, H1, rs int32
	var rt, hI, ru, H2, rv, hJ, rw, rx, cN, H3, H4, H5, H6, hK, ry, rz int32
	var H7, H8, H9, hL, rA, hM, rB, hN, rC, rD, V, hO, rE, rF, hP, Ia int32
	var hQ, hR, rG, rH, rI, rJ, hS, Ib, rK, Ic, Id, rL, rM, Ie, rN, If int32
	var rO, rP, Ig, Ih, hT, rQ, rR, rS, hU, rT, rU, cO, Ii, Ij, hV, rV int32
	var Ik, rW, hW, rX, rY, rZ, Il, r0, r1, Im, In, hX, r2, r3, r4, hY int32
	var r5, r6, cP, Io, Ip, hZ, r7, Iq, r8, h0, r9, sa, eb, h1, sb, sc int32
	var Ir, Is, h2, sd, se, sf, h3, sg, sh, cQ, It, Iu, h4, si, Iv, sj int32
	var h5, sk, sl, sm, at, sn, so, sp, sq, Iw, Ix, sr, ss, Iy, Iz, b9 int32
	var st, su, cR, sv, sw, IA, IB, h6, sx, sy, sz, h7, sA, sB, cS, IC int32
	var ID, h8, sC, IE, sD, h9, sE, sF, ec, ia, sG, sH, IF, IG, ib, sI int32
	var sJ, sK, ic, sL, sM, id, IH, II, IJ, IK, sN, sO, IL, IM, ie, sP int32
	var sQ, sR, ig, sS, sT, sU, aP, IN, IO, IP, IQ, sV, sW, sX, sY, IR int32
	var IS, IT, sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, ta, ih, ed int32
	var tb, tc, td, te, tf, tg, th, ti, tj, tk, tl, tm, tn, to, ii, ee int32
	var tp, tq, tr, cT, bL, a9, ij, ik, ts, tt, tu, ba, tv, tw, tx, ty int32
	var tz, tA, tB, tC, tD, tE, tF, tG, cU, au, tH, tI, aQ, ef, tJ, IU int32
	var IV, IW, tK, tL, il, tM, tN, eg, im, tO, tP, tQ, tR, bM, tS, tT int32
	var tU, tV, tW, tX, tY, tZ, t0, in, t, u, cV, t1, io, t2, t3, ip int32
	var IX, t4, t5, IY, IZ, I0, iq, eh, ei, ir, ej, t6, is, t7, t8, it int32
	var I1, t9, ua, I2, I3, I4, iu, ek, el, iv, em, ub, uc, ud, ue, uf int32
	var ug, uh, N, O, iw, ca, en, ix, I5, I6, ui, I7, I8, iy, uj, uk int32
	var ul, um, un, iz, uo, up, uq, iA, ur, us, ut, aR, uu, bN, uv, uw int32
	var ux, uy, uz, uA, uB, uC, uD, iB, uE, uF, uG, uH, uI, uJ, bO, W int32
	var X, uK, uL, uM, iC, uN, uO, uP, iD, uQ, uR, uS, uT, uU, I9, iE int32
	var Ja, cW, uV, uW, uX, Jb, Jc, Jd, uY, av, aw, Je, Jf, Jg, uZ, iF int32
	var u0, u1, u2, Jh, Ji, Jj, Jk, Jl, Jm, u3, iG, u4, Jn, cX, u5, Jo int32
	var iH, Jp, cY, u6, u7, Jq, Jr, Js, u8, iI, u9, va, vb, iJ, vc, vd int32
	var iK, ve, vf, Jt, iL, Ju, cZ, vg, iM, vh, Jv, Jw, Jx, vi, ax, ay int32
	var Jy, Jz, JA, vj, iN, vk, vl, vm, JB, JC, JD, JE, JF, JG, vn, iO int32
	var vo, JH, c0, JI, JJ, iP, vp, vq, vr, iQ, vs, vt, c1, vu, az, JK int32
	var JL, aS, JM, JN, JO, vv, JP, JQ, iR, iS, vw, vx, vy, vz, vA, c2 int32
	var vB, JR, JS, vC, JT, JU, iT, vD, vE, vF, vG, eo, aT, vH, JV, JW int32
	var vI, vJ, iU, vK, JX, vL, iV, vM, vN, c3, JY, JZ, J0, J1, iW, vO int32
	var vP, J2, J3, J4, ep, vQ, iX, vR, c4, iY, vS, vT, iZ, vU, vV, i0 int32
	var vW, J5, i1, bb, J6, vX, vY, i2, vZ, v0, i3, J7, v1, v2, J8, J9 int32
	var Ka, v3, Kb, Kc, Kd, i4, v4, v5, v6, v7, v8, v9, wa, wb, c5, aA int32
	var wc, wd, n, we, wf, i5, Ke, Kf, Kg, bc, Kh, Ki, Kj, Kk, wg, wh int32
	var Kl, eq, wi, wj, wk, wl, Km, Kn, Ko, Kp, wm, wn, bP, Kq, Kr, i6 int32
	var wo, wp, wq, i7, wr, ws, er, wt, aB, Ks, Kt, aU, Ku, Kv, Kw, wu int32
	var Kx, Ky, i8, i9, wv, ww, wx, wy, wz, c6, wA, Kz, KA, wB, KB, KC int32
	var ja, wC, wD, wE, wF, es, aV, wG, KD, KE, wH, wI, jb, wJ, KF, wK int32
	var jc, wL, wM, c7, KG, KH, KI, KJ, jd, wN, wO, KK, KL, KM, et, wP int32
	var je, wQ, c8, jf, wR, wS, jg, wT, wU, jh, wV, KN, ji, bd, KO, wW int32
	var wX, jj, wY, wZ, eu, KP, w0, KQ, KR, KS, jk, w1, w2, w3, w4, w5 int32
	var KT, KU, KV, w6, w7, w8, w9, xa, c9, Y, xb, xc, g, xd, xe, jl int32
	var KW, KX, KY, be, jm, KZ, K0, K1, K2, xf, xg, K3, ev, xh, xi, xj int32
	var xk, K4, K5, K6, K7, xl, xm, jn, aW, K8, K9, bf, La, Lb, jo, jp int32
	var xn, xo, xp, xq, xr, da, xs, Lc, Ld, db, Le, Lf, xt, xu, aX, xv int32
	var Lg, Lh, xw, xx, jq, xy, Li, xz, jr, xA, xB, dc, Lj, Lk, Ll, Lm int32
	var js, xC, xD, Ln, Lo, Lp, ew, xE, jt, xF, dd, ju, xG, xH, jv, xI int32
	var xJ, jw, xK, Lq, jx, bg, Lr, xL, xM, jy, xN, xO, jz, Ls, xP, xQ int32
	var Lt, Lu, Lv, xR, Lw, Lx, Ly, jA, xS, xT, xU, xV, xW, xX, xY, xZ int32
	var de, df, x0, x1, Lz, x2, x3, bh, bi, x4, x5, LA, LB, LC, bj, jB int32
	var LD, LE, LF, LG, jC, LH, x6, LI, LJ, LK, LL, LM, LN, LO, LP, LQ int32
	var LR, LS, ex, x7, x8, LT, ey, x9, ya, yb, yc, LU, LV, LW, LX, yd int32
	var ye, yf, jD, LY, yg, LZ, L0, L7, L8, L9, Ma, Mb, Mc, Md, Me, Mf int32
	var ez, Mg, Mh, yh, jE, yi, yj, eA, jF, yk, yl, aY, Mi, Mj, ym, jG int32
	var yn, yo, eB, jH, yp, yq, yr, ys, cb, yt, yu, bQ, eC, eD, cc, yv int32
	var yw, yx, yy, yz, yA, yB, yC, yD, yE, yF, yG, yH, yI, yJ, yK, yL int32
	var jI, yM, yN, yO, yP, yQ, yR, eE, eF, yS, jJ, jK, yT, jL, Mk, yU int32
	var Ml, Mm, Mn, Mo, Mp, Mq, Mr, Ms, Mt, Mu, Mv, eG, Mw, Mx, yV, jM int32
	var yW, yX, eH, jN, yY, yZ, dg, cd, dh, ab, aZ, y0, bR, y1, y2, y3 int32
	var y4, y5, y6, y7, y8, jO, P, Q, bk, bS, bT, y9, za, zb, eI, My int32
	var Mz, jP, jQ, zc, zd, ze, zf, zg, di, zh, MA, MB, zi, MC, eJ, zj int32
	var zk, jR, zl, zm, eK, zn, zo, bl, a0, zp, MD, ME, zq, zr, jS, zs int32
	var MF, zt, jT, zu, zv, dj, MG, MH, MI, MJ, jU, zw, zx, MK, ML, MM int32
	var eL, zy, jV, zz, dk, jW, zA, zB, jX, zC, zD, jY, zE, MN, jZ, bm int32
	var MO, zF, zG, j0, zH, zI, j1, MP, zJ, zK, MQ, MR, MS, zL, MT, MU int32
	var MV, j2, zM, zN, zO, zP, zQ, zR, zS, zT, dl, aC, zU, zV, o, zW int32
	var zX, j3, MW, MX, MY, bn, MZ, M0, M1, M2, zY, zZ, M3, eM, z0, z1 int32
	var z2, z3, M4, M5, M6, M7, z4, z5, bU, z6, j4, M8, z7, M9, Na, Nb int32
	var Nc, Nd, Ne, Nf, Ng, Nh, Ni, Nj, eN, Nk, Nl, z8, j5, z9, Aa, eO int32
	var j6, Ab, Ac, bV, bo, bW, ac, a1, Ad, bX, Ae, Af, Ag, Ah, Ai, Aj int32
	var Ak, Al, j7, Am, Nm, Nn, j8, j9, An, Ao, Ap, Aq, Ar, As, dm, No int32
	var Np, At, Nq, eP, Au, Av, ka, Aw, Ax, kb, Ay, Az, bY, a2, AA, Nr int32
	var Ns, AB, AC, kc, AD, Nt, AE, kd, AF, AG, dn, Nu, Nv, Nw, Nx, ke int32
	var AH, AI, Ny, Nz, NA, eQ, AJ, kf, AK, do, kg, AL, AM, kh, AN, AO int32
	var ki, AP, NB, kj, bp, NC, AQ, AR, kk, AS, AT, eR, ND, AU, NE, NF int32
	var NG, kl, AV, AW, AX, AY, AZ, NH, NI, NJ, A0, A1, A2, A3, A4, dp int32
	var aD, A5, A6, p, A7, A8, km, NK, NL, NM, bq, NN, NO, NP, NQ, A9 int32
	var Ba, NR, eS, Bb, Bc, Bd, Be, NS, NT, NU, NV, Bf, Bg, bZ, Bh, kn int32
	var NW, Bi, NX, NY, NZ, N0, N1, N2, N3, N4, N5, N6, N7, eT, N8, N9 int32
	var Bj, ko, Bk, Bl, eU, kp, Bm, Bn, b0, br, b1, bs, bt, bu, b2, ad int32
	var Bo, Bp, Bq, Br, Bs, Bt, Bu, Bv, Bw, Bx, By, a3, R, ae, af, S int32
	var ag, ah, ai, aj, ak, al, am, an, kq, Bz, Oa, kr, BA, Ob, ks, BB int32
	var b3, BC, BD, BE, BF, BG, BH, BI, BJ, kt, ce, cf, cg, ch, ci, cj int32
	var dq, ku, kv, kw, BK, BL, aE, aF, kx, ky, kz, kA, kB, kC, kD, BM int32
	var BN, BO, BP, BQ, BR, BS, BT, BU, BV, BW, BX, BY, BZ, B0, B1, B2 int32
	var B3, B4, B5, B6, B7, B8, ao, ap, q, r, s, eV, eW, eX, eY, B9 int32
	var Ca, Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj, Ck, Cl, Cm, Cn, Co, Cp int32
	var Cq, kE, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, eZ, e0, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, kF, kG, kH, fa, kI, kJ, kK, kL, kM int32
	var kN, kO, aG, v, w, x, y, z, A, j, B, C, D, E, F, G int32
	var H, I, J, K, fb, Cr, Cs, fc, Ct, Cu, Cv, Cw, fd, Cx, Cy, Cz int32
	var dr, ds, dt, du, fe, dv, CA, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var CB, CC, CD, CE, CF, CG, CH, CI, CJ, CK, CL, CM, CN, CO, CP, CQ int32
	var CR, CS, CT, CU, CV, CW, CX, CY, CZ, C0, C1, C2, C3, C4 int32
	var Oc, Od, C5, kP, C6, Oe, Of, C7, kQ, C8 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Db, Ee, Eh, Eq, FQ, FT, Gh, Gk, GO, GR, GW, H6, H9, IT, I0, I4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = J1, J4, Ka, KJ, KM, KV, Lm, Lp, Lv, MJ, MM, MS, Nx, NA, NJ
	ff = 0
	C9 = m.G0
	b = C9 - 512
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ff
	kR = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[0])))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[1])))
	if kS < 1 {
		goto ay
	}
	Da = *(*int32)(unsafe.Add(a, uint32(dF)+16))
	if Da != 12 {
		goto ay
	}
	kT = m.G1
	kU = kS + -1
	*(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[1]))) = kU
	ck = *(*int32)(unsafe.Add(a, uint32(kT+903604+kU<<2)+3016))
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ck))) = 0
	Db = m.Env.PyObject_Init(m, ck, dF)
	a = m.M
	m.Env.PyObject_GC_Track(m, ck)
	a = m.M
	f = ck
eN:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l2
	k1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < k1 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k1 + 1
eO:
	Dd = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[2])))
	De = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(De)+72))
	if k3 == 0 {
		goto eP
	}
	Df = m.T0[k3].(func(*base.Module, int32, int32) int32)(m, l0, k2)
	a = m.M
	bF = Df
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bF
	fg = 579
	if bF != 0 {
		goto eR
	}
	kF = f
	kG = 0
	kH = fg
az:
	fa = 0
	kI = fa
	kJ = kF
	kK = kG
	kL = kH
	kM = fa
	kN = fa
	kO = fa
aA:
	aG = 0
	v = aG
	w = kI
	x = aG
	y = aG
	z = kJ
	A = aG
	j = kK
	B = kL
	C = aG
	D = kM
	E = kN
	F = kO
	G = aG
	H = aG
	I = aG
	J = aG
	K = aG
c:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+508))
	if fb == 0 {
		goto L
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < Cr {
		goto L
	}
	Cs = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = Cs
	if Cs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
L:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if fc == 0 {
		goto M
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < Ct {
		goto M
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = Cu
	if Cu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
M:
	if j == 0 {
		goto N
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Cv {
		goto N
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Cw
	if Cw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+500))
	if fd == 0 {
		goto O
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < Cx {
		goto O
	}
	Cy = Cx + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = Cy
	if Cy != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
O:
	Cz = m.G1
	Fn277(m, Cz+37107, B, Cz+2009)
	a = m.M
	dr = v
	ds = w
	dt = x
	du = y
	fe = z
	dv = A
	CA = 0
	dw = C
	dx = D
	dy = E
	dz = F
	dA = G
	dB = H
	dC = I
	dD = J
	dE = K
eS:
	if dw == 0 {
		goto P
	}
	CB = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < CB {
		goto P
	}
	CC = CB + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = CC
	if CC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
P:
	if dv == 0 {
		goto Q
	}
	CD = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < CD {
		goto Q
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = CE
	if CE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
Q:
	if dr == 0 {
		goto R
	}
	CF = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < CF {
		goto R
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = CG
	if CG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
R:
	if dt == 0 {
		goto S
	}
	CH = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < CH {
		goto S
	}
	CI = CH + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = CI
	if CI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
S:
	if du == 0 {
		goto T
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < CJ {
		goto T
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = CK
	if CK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
T:
	if dE == 0 {
		goto U
	}
	CL = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < CL {
		goto U
	}
	CM = CL + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = CM
	if CM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
U:
	if dD == 0 {
		goto V
	}
	CN = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < CN {
		goto V
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = CO
	if CO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
V:
	if dC == 0 {
		goto W
	}
	CP = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < CP {
		goto W
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = CQ
	if CQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
W:
	if dB == 0 {
		goto X
	}
	CR = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < CR {
		goto X
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = CS
	if CS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
X:
	if dA == 0 {
		goto Y
	}
	CT = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < CT {
		goto Y
	}
	CU = CT + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = CU
	if CU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
Y:
	if dx == 0 {
		goto Z
	}
	CV = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < CV {
		goto Z
	}
	CW = CV + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = CW
	if CW != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
Z:
	if dz == 0 {
		goto aa
	}
	CX = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < CX {
		goto aa
	}
	CY = CX + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = CY
	if CY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
aa:
	if dy == 0 {
		goto ab
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < CZ {
		goto ab
	}
	C0 = CZ + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = C0
	if C0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
ab:
	if ds == 0 {
		goto ac
	}
	C1 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < C1 {
		goto ac
	}
	C2 = C1 + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = C2
	if C2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
ac:
	C3 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < C3 {
		goto aB
	}
	C4 = C3 + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = C4
	if C4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
aB:
	m.G0 = b + 512
	return CA
ay:
	Dc = *(*int32)(unsafe.Add(a, uint32(dF)+152))
	kV = m.T0[Dc].(func(*base.Module, int32, int32) int32)(m, dF, 0)
	a = m.M
	if kV != 0 {
		f = kV
		goto eN
	}
	kW = 0
	kX = 578
	kY = m.G5
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < kZ {
		kF = kY
		kG = kW
		kH = kX
		goto az
	}
	k0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k0))) = kZ + 1
	kF = k0
	kG = kW
	kH = kX
	goto az
eP:
	Dg = m.Env.PyObject_GetAttr(m, l0, k2)
	a = m.M
	bF = Dg
	goto eQ
eR:
	k4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < k4 {
		goto aC
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = k5
	if k5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	Dh = m.G5
	if bF != Dh {
		goto eT
	}
	Di = m.G5
	k6 = *(*int32)(unsafe.Add(a, uint32(Di)))
	if k6 < 1073741824 {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	Dj = m.G5
	h = Dj
aD:
	Dv = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[4])))
	lg = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < lg {
		c = fk
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = lg + 1
	Dw = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[4])))
	c = Dx
eV:
	lh = m.G1
	Dy = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[5])))
	fl = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[6])))
	Dz = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, Dy, fl, Dz)
	a = m.M
	if cl == 0 {
		goto eW
	}
	li = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < li {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = li + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cl
	dI = cl
eY:
	DF = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	DG = m.G32
	if DF == DG {
		goto eZ
	}
	a4 = 0
	dJ = b + 484
	dK = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = a4
	DH = *(*int32)(unsafe.Add(a, uint32(b)+504))
	lp = 0
	DI = Fn261(m, DH, dJ, dK, lp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = DI
	if a4 == lp {
		goto ae
	}
	lq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lq {
		goto ae
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lr
	if lr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ae:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+504))
	ls = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < ls {
		goto aE
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = lt
	if lt != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
aE:
	lu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = lu
	d = *(*int32)(unsafe.Add(a, uint32(b)+508))
	DJ = m.G5
	if d != 0 {
		goto e0
	}
	fs = DJ
	ft = lu
aF:
	Z = 0
	v = c
	w = Z
	x = Z
	y = Z
	z = f
	A = fs
	j = ft
	B = 582
	C = h
	D = Z
	E = Z
	F = Z
	G = Z
	H = Z
	I = Z
	J = Z
	K = Z
	goto c
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	if 1073741823 < fi {
		h = fj
		goto aD
	}
	Du = m.G5
	*(*int32)(unsafe.Add(a, uint32(Du))) = fi + 1
	h = fj
	goto aD
eT:
	Dk = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[2])))
	Dl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	la = *(*int32)(unsafe.Add(a, uint32(Dl)+72))
	if la == 0 {
		goto e1
	}
	Dm = m.T0[la].(func(*base.Module, int32, int32) int32)(m, l0, k9)
	a = m.M
	aH = Dm
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = aH
	lb = 0
	if aH != 0 {
		goto e3
	}
	dG = 0
	kI = dG
	kJ = f
	kK = dG
	kL = fg
	kM = lb
	kN = dG
	kO = dG
	goto aA
eU:
	k7 = m.G5
	k8 = k6 + 1
	*(*int32)(unsafe.Add(a, uint32(k7))) = k8
	fi = k8
	fj = k7
	goto aG
e1:
	Dn = m.Env.PyObject_GetAttr(m, l0, k9)
	a = m.M
	aH = Dn
	goto e2
e3:
	Do = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[3])))
	Dp = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	ld = *(*int32)(unsafe.Add(a, uint32(Dp)+72))
	if ld == 0 {
		goto e4
	}
	Dq = m.T0[ld].(func(*base.Module, int32, int32) int32)(m, aH, lc)
	a = m.M
	fh = Dq
e5:
	if fh != 0 {
		goto e6
	}
	dH = 0
	kI = dH
	kJ = f
	kK = dH
	kL = fg
	kM = lb
	kN = dH
	kO = dH
	goto aA
e4:
	Dr = m.Env.PyObject_GetAttr(m, aH, lc)
	a = m.M
	fh = Dr
	goto e5
e6:
	le = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < le {
		goto aH
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lf
	if lf != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	Ds = m.G5
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)))
	fi = Dt
	fj = fh
	goto aG
e0:
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = lv
	dL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	lw = m.G5
	if dL != lw {
		goto e7
	}
	aI = 0
	R = c
	ae = aI
	af = aI
	S = lw
	ag = aI
	ah = aI
	ai = lv
	aj = aI
	ak = aI
	al = aI
	am = aI
	an = aI
i:
	kq = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = kq
	if kq != 0 {
		goto e8
	}
	v = R
	w = ae
	x = d
	y = af
	z = f
	A = S
	j = 0
	B = 657
	C = h
	D = ag
	E = ah
	F = ai
	G = aj
	H = ak
	I = al
	J = am
	K = an
	goto c
eW:
	lj = m.Env.PyErr_Occurred(m)
	a = m.M
	if lj == 0 {
		goto aI
	}
	DA = m.G20
	DB = *(*int32)(unsafe.Add(a, uint32(DA)))
	DC = m.Env.PyErr_GivenExceptionMatches(m, lj, DB)
	a = m.M
	if DC != 0 {
		goto e9
	}
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = lk
	DD = m.G5
	fs = DD
	ft = lk
	goto aF
aI:
	fm = Fn278(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fm
	DE = m.G5
	if fm != 0 {
		dI = fm
		goto eY
	}
	fs = DE
	ft = 0
	goto aF
e9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
eZ:
	fn = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	ll = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ll {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ll + 1
fa:
	lm = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < lm {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = lm + 1
fb:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fn
	fp = 2
	fq = b + 480
	ln = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < ln {
		a4 = cm
		dJ = fq
		dK = fp
		goto ad
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = lo
	if lo != 0 {
		a4 = cm
		dJ = fq
		dK = fp
		goto ad
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
	a4 = cm
	dJ = fq
	dK = fp
	goto ad
w:
	v = c
	w = eZ
	x = d
	y = 0
	z = f
	A = e
	j = e0
	B = e1
	C = h
	D = e2
	E = e3
	F = e4
	G = e5
	H = e6
	I = e7
	J = e8
	K = e9
	goto c
j:
	eZ = bv
	e0 = bw
	e1 = bx
	e2 = by
	e3 = bz
	e4 = bA
	e5 = bB
	e6 = bC
	e7 = bD
	e8 = bE
	e9 = 0
	goto w
aJ:
	kE = 0
	bv = Ck
	bw = Cl
	bx = Cm
	by = Cn
	bz = Co
	bA = Cp
	bB = Cq
	bC = kE
	bD = kE
	bE = kE
	goto j
aK:
	Ck = Ce
	Cl = Cf
	Cm = Cg
	Cn = Ch
	Co = Ci
	Cp = Cj
	Cq = 0
	goto aJ
aL:
	Ce = B9
	Cf = Ca
	Cg = Cb
	Ch = 0
	Ci = Cc
	Cj = Cd
	goto aK
x:
	B9 = eV
	Ca = eW
	Cb = eX
	Cc = eY
	Cd = 0
	goto aL
a:
	eV = q
	eW = r
	eX = s
	eY = 0
	goto x
g:
	q = 0
	r = ao
	s = ap
	goto a
aM:
	ao = 0
	ap = 590
	goto g
aN:
	B8 = 0
	bv = B0
	bw = B1
	bx = B2
	by = B3
	bz = B4
	bA = B5
	bB = B6
	bC = B7
	bD = B8
	bE = B8
	goto j
aO:
	B0 = BT
	B1 = BU
	B2 = BV
	B3 = BW
	B4 = BX
	B5 = BY
	B6 = BZ
	B7 = 0
	goto aN
aP:
	BT = BN
	BU = BO
	BV = BP
	BW = BQ
	BX = BR
	BY = BS
	BZ = 0
	goto aO
af:
	BM = 0
	BN = kA
	BO = kB
	BP = kC
	BQ = BM
	BR = kD
	BS = BM
	goto aP
ag:
	kA = kx
	kB = ky
	kC = kz
	kD = 0
	goto af
h:
	kx = aE
	ky = 0
	kz = aF
	goto ag
aQ:
	kx = 0
	ky = BK
	kz = BL
	goto ag
ah:
	kx = ku
	ky = kv
	kz = kw
	goto ag
p:
	dq = 0
	B0 = dq
	B1 = ch
	B2 = ci
	B3 = dq
	B4 = dq
	B5 = dq
	B6 = dq
	B7 = cj
	goto aN
q:
	ch = ce
	ci = cf
	cj = cg
	goto p
aR:
	ao = 0
	ap = 593
	goto g
aS:
	q = kb
	r = 0
	s = bY
	goto a
aT:
	kt = 0
	v = p
	w = BC
	x = d
	y = kt
	z = f
	A = aD
	j = BD
	B = 594
	C = h
	D = BE
	E = BF
	F = BG
	G = BH
	H = BI
	I = BJ
	J = kt
	K = kt
	goto c
aU:
	b3 = 0
	BC = b3
	BD = b3
	BE = b3
	BF = b3
	BG = b3
	BH = BB
	BI = b3
	BJ = b3
	goto aT
e7:
	lx = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < lx {
		e = dL
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = lx + 1
	DK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e = DK
fc:
	DL = m.G5
	ly = *(*int32)(unsafe.Add(a, uint32(DL)))
	if 1073741823 < ly {
		goto aV
	}
	DM = m.G5
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(DM))) = lz
	if lz != 0 {
		goto aV
	}
	DN = m.G5
	m.Env.X_Py_Dealloc(m, DN)
	a = m.M
aV:
	lA = m.G1
	DO = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[5])))
	fu = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[7])))
	DP = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, DO, fu, DP)
	a = m.M
	if cn == 0 {
		goto fd
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < lB {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = lB + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cn
	lE = cn
ff:
	lF = 0
	lG = m.Env.PySequence_Contains(m, lE, d)
	a = m.M
	if lG < lF {
		lM = lF
		goto aW
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+508))
	lH = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < lH {
		goto aX
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = lI
	if lI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	if lG != 1 {
		goto fg
	}
	lJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = lJ
	lK = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[5])))
	fx = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[9])))
	DU = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, DT, fx, DU)
	a = m.M
	if co == lJ {
		goto fh
	}
	lL = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < lL {
		aq = co
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = lL + 1
	aq = co
aY:
	DY = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[10])))
	DZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(DZ)+72))
	if lQ == 0 {
		goto fi
	}
	D0 = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, l0, lP)
	a = m.M
	fy = D0
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fy
	aJ = 590
	if fy == 0 {
		ao = aq
		ap = aJ
		goto g
	}
	D2 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	D3 = m.G32
	if D2 == D3 {
		goto fk
	}
	lV = -2147483645
	lW = b + 480 | 4
	cp = aq
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = d
	D4 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = D4
	D5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = D5
	D6 = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = D6
	lX = 0
	D7 = Fn261(m, cp, lW, lV, lX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = D7
	dM = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if dM == lX {
		goto ai
	}
	lY = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < lY {
		goto ai
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = lZ
	if lZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	fB = *(*int32)(unsafe.Add(a, uint32(b)+500))
	l4 = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < l4 {
		goto aZ
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = l5
	if l5 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
aZ:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dN
	l6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < l6 {
		goto a0
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = l7
	if l7 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
a0:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+508))
	if aK == 0 {
		aE = dN
		aF = aJ
		goto h
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	D8 = m.G13
	if l8 == D8 {
		goto fm
	}
	D9 = m.G11
	if l8 != D9 {
		goto fn
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if l9 != 2 {
		cq = l9
		goto a1
	}
	ma = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < mb {
		mc = ma
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = mb + 1
	Ea = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	mc = Ea
fo:
	fD = *(*int32)(unsafe.Add(a, uint32(mc)+4))
	md = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < md {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = md + 1
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fD
	cr = fC
a2:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+508))
	mj = *(*int32)(unsafe.Add(a, uint32(fG)))
	if mj <= 1073741823 {
		goto fq
	}
	cs = b + 508
	ct = cr
y:
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	mD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mD {
		goto a3
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mE
	if mE != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a3:
	Er = *(*int32)(unsafe.Add(a, uint32(b)+500))
	mF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mF {
		goto a4
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mG
	if mG != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a4:
	mH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = mH
	bs = Er
	bt = mH
	bu = ct
l:
	b2 = 0
	Bo = bs
	Bp = bt
	Bq = bu
	Br = b2
	Bs = b2
	Bt = b2
	Bu = b2
	Bv = b2
	Bw = b2
	Bx = b2
fr:
	By = 0
	R = Bo
	ae = Bp
	af = By
	S = Bq
	ag = Br
	ah = Bs
	ai = Bt
	aj = Bu
	ak = Bv
	al = Bw
	am = Bx
	an = By
	goto i
a5:
	a3 = 0
	R = p
	ae = a3
	af = a3
	S = aD
	ag = a3
	ah = a3
	ai = Be
	aj = a3
	ak = a3
	al = a3
	am = a3
	an = a3
	goto i
a6:
	ad = 0
	v = p
	w = ad
	x = d
	y = ad
	z = f
	A = aD
	j = ad
	B = 595
	C = h
	D = ad
	E = ad
	F = ad
	G = ad
	H = ad
	I = ad
	J = ad
	K = ad
	goto c
fg:
	mI = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[5])))
	fM = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[8])))
	Et = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, Es, fM, Et)
	a = m.M
	if cu == 0 {
		goto fs
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < mJ {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = mJ + 1
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cu
	mM = cu
fu:
	mN = 0
	mO = m.Env.PySequence_Contains(m, mM, d)
	a = m.M
	if mO < mN {
		mT = mN
		goto a7
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)+508))
	mP = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < mP {
		goto a8
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = mQ
	if mQ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	Ex = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[5])))
	if mO != 1 {
		goto fv
	}
	Ey = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[11])))
	Ez = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	cv = m.Env.X_PyDict_GetItem_KnownHash(m, mR, fP, Ez)
	a = m.M
	if cv == 0 {
		goto fw
	}
	mS = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < mS {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = mS + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cv
	uN = cv
fy:
	uO = 0
	uP = Fn440(m, d, uN)
	a = m.M
	if uP < uO {
		uW = uO
		goto a9
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b)+508))
	uQ = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < uQ {
		goto ba
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = uR
	if uR != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
ba:
	uS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = uS
	if uP == uS {
		goto fz
	}
	uT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = uT
	uU = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[5])))
	iE = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[12])))
	Ja = *(*int32)(unsafe.Add(a, uint32(iE)+12))
	cW = m.Env.X_PyDict_GetItem_KnownHash(m, I9, iE, Ja)
	a = m.M
	if cW == uT {
		goto fA
	}
	uV = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < uV {
		av = cW
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = uV + 1
	av = cW
bb:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Je = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Jf = m.G27
	Jg = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[13])))
	if Je != Jf {
		goto fB
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if iF&1 == 0 {
		goto fC
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < u0 {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = u0 + 1
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = aw
fE:
	Nm = *(*int32)(unsafe.Add(a, uint32(av)+4))
	Nn = m.G32
	if Nm == Nn {
		goto fF
	}
	Ar = -2147483646
	As = b + 484
	dm = av
fG:
	No = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = No
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = h
	Np = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = Np
	At = 0
	Nq = Fn261(m, dm, As, Ar, At)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = Nq
	eP = *(*int32)(unsafe.Add(a, uint32(b)+500))
	if eP == At {
		goto aj
	}
	Au = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < Au {
		goto aj
	}
	Av = Au + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = Av
	if Av != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 0
	ka = *(*int32)(unsafe.Add(a, uint32(b)+504))
	Aw = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < Aw {
		goto bc
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = Ax
	if Ax != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ka)
	a = m.M
bc:
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = kb
	Ay = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < Ay {
		goto bd
	}
	Az = Ay + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = Az
	if Az != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bd:
	bY = 593
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	if a2 == 0 {
		goto aS
	}
	AA = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	Nr = m.G13
	if AA == Nr {
		goto fH
	}
	Ns = m.G11
	if AA != Ns {
		goto fI
	}
	AB = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if AB != 2 {
		dn = AB
		goto be
	}
	AC = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	kc = *(*int32)(unsafe.Add(a, uint32(AC)))
	AD = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < AD {
		AE = AC
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(kc))) = AD + 1
	Nt = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	AE = Nt
fJ:
	kd = *(*int32)(unsafe.Add(a, uint32(AE)+4))
	AF = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < AF {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(kd))) = AF + 1
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = kd
	do = kc
bf:
	kg = *(*int32)(unsafe.Add(a, uint32(b)+508))
	AL = *(*int32)(unsafe.Add(a, uint32(kg)))
	if AL <= 1073741823 {
		goto fL
	}
	dp = b + 508
	aD = do
z:
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	A5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A5 {
		goto bg
	}
	A6 = A5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A6
	if A6 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bg:
	p = *(*int32)(unsafe.Add(a, uint32(b)+504))
	A7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A7 {
		goto bh
	}
	A8 = A7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A8
	if A8 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bh:
	km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = km
	NK = m.G1
	NL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	NM = *(*int32)(unsafe.Add(a, uint32(NK)+uint32(_consts[14])))
	bq = Fn483(m, NL, NM, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = bq
	if bq == km {
		BB = km
		goto aU
	}
	NN = m.G26
	if bq == NN {
		goto bi
	}
	NO = m.G14
	if bq == NO {
		goto bi
	}
	NP = m.G5
	if bq != NP {
		goto fM
	}
bi:
	NQ = m.G26
	eS = bq
	Bb = base.B2i32(bq != NQ)
fN:
	Bc = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < Bc {
		goto bj
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = Bd
	if Bd != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
bj:
	Be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = Be
	if Bb != 0 {
		goto a5
	}
	NS = m.G26
	if p == NS {
		goto bk
	}
	NT = m.G14
	if p == NT {
		goto bk
	}
	NU = m.G5
	if p != NU {
		goto fO
	}
bk:
	NV = m.G26
	Bh = base.B2i32(p == NV)
fP:
	if Bh == 0 {
		goto a5
	}
	kn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	NW = m.G33
	if kn != NW {
		goto fQ
	}
	Bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Bi {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Bi + 1
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = p
fS:
	N8 = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(N8)+uint32(_consts[15])))
	Bj = Fn470(m, b+508, N9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = Bj
	if Bj == 0 {
		goto a6
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b)+508))
	Bk = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < Bk {
		goto bl
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = Bl
	if Bl != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
bl:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = eU
	kp = *(*int32)(unsafe.Add(a, uint32(b)+504))
	Bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Bm {
		b0 = kp
		br = eU
		b1 = aD
		goto r
	}
	Bn = Bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Bn
	if Bn != 0 {
		b0 = kp
		br = eU
		b1 = aD
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b0 = kp
	br = eU
	b1 = aD
r:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = br
	bs = b0
	bt = br
	bu = b1
	goto l
fh:
	lN = m.Env.PyErr_Occurred(m)
	a = m.M
	if lN == 0 {
		goto fT
	}
	DV = m.G20
	DW = *(*int32)(unsafe.Add(a, uint32(DV)))
	DX = m.Env.PyErr_GivenExceptionMatches(m, lN, DW)
	a = m.M
	if DX == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fT:
	lO = Fn278(m, fx)
	a = m.M
	if lO == 0 {
		goto aM
	}
	aq = lO
	goto aY
aW:
	ao = lM
	ap = 589
	goto g
fd:
	lC = m.Env.PyErr_Occurred(m)
	a = m.M
	if lC == 0 {
		goto bm
	}
	DQ = m.G20
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)))
	DS = m.Env.PyErr_GivenExceptionMatches(m, lC, DR)
	a = m.M
	if DS != 0 {
		goto fU
	}
	lD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = lD
	ao = lD
	ap = 589
	goto g
bm:
	fv = Fn278(m, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fv
	if fv != 0 {
		lE = fv
		goto ff
	}
	lM = 0
	goto aW
fU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
fi:
	D1 = m.Env.PyObject_GetAttr(m, l0, lP)
	a = m.M
	fy = D1
	goto fj
fk:
	fz = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < lR {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = lR + 1
fV:
	lS = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < lS {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = lS + 1
fW:
	lT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lT {
		goto bn
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lU
	if lU != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bn:
	lV = 4
	lW = b + 480
	cp = fA
	goto fl
bo:
	m.Env.X_Py_Dealloc(m, mC)
	a = m.M
	cs = mA
	ct = mB
	goto y
fq:
	my = mj + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = my
	mz = b + 508
	if my != 0 {
		cs = mz
		ct = cr
		goto y
	}
	mA = mz
	mB = cr
	mC = fG
	goto bo
fn:
	mk = m.Env.PyObject_GetIter(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = mk
	if mk == 0 {
		aE = dN
		aF = aJ
		goto h
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+508))
	ml = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < ml {
		goto bp
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = mm
	if mm != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
bp:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fI
	mn = *(*int32)(unsafe.Add(a, uint32(b)+504))
	Ei = *(*int32)(unsafe.Add(a, uint32(mn)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(Ei)+112))
	a5 = m.T0[fJ].(func(*base.Module, int32) int32)(m, mn)
	a = m.M
	if a5 == fI {
		mp = fI
		goto fX
	}
	Ej = *(*int32)(unsafe.Add(a, uint32(b)+504))
	mo = m.T0[fJ].(func(*base.Module, int32) int32)(m, Ej)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = mo
	if mo != 0 {
		goto fY
	}
	mp = 1
fX:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+504))
	mq = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < mq {
		goto bq
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = mr
	if mr != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
bq:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dP
	Ek = Fn281(m)
	a = m.M
	if Ek == dP {
		goto fZ
	}
	ku = dP
	kv = a5
	kw = aJ
	goto ah
f0:
	dO = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	mh = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < mh {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = mh + 1
f1:
	fF = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fF
	mi = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < mi {
		cr = dO
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = mi + 1
	cr = dO
	goto a2
a1:
	if cq < 3 {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	Eb = m.G1
	Ec = m.G34
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)))
	Ee = m.Env.PyErr_Format(m, Ed, Eb+106128, b)
	a = m.M
	q = dN
	r = 0
	s = aJ
	goto a
fm:
	me = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if me == 2 {
		goto f0
	}
	cq = me
	goto a1
f2:
	fE = 0
	if cq < fE {
		BK = fE
		BL = aJ
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cq
	mf = m.G1
	if cq == 1 {
		goto f3
	}
	mg = 29040
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mf + mg
	Ef = m.G34
	Eg = *(*int32)(unsafe.Add(a, uint32(Ef)))
	Eh = m.Env.PyErr_Format(m, Eg, mf+55209, b+16)
	a = m.M
	ao = fE
	ap = aJ
	goto g
f3:
	mg = 106664
	goto f4
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mp
	mw = m.G1
	if a5 != 0 {
		goto f5
	}
	mx = 29040
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mw + mx
	Eo = m.G34
	Ep = *(*int32)(unsafe.Add(a, uint32(Eo)))
	Eq = m.Env.PyErr_Format(m, Ep, mw+55209, b+32)
	a = m.M
	q = dP
	r = a5
	s = aJ
	goto a
fY:
	ms = 0
	El = *(*int32)(unsafe.Add(a, uint32(b)+504))
	Em = m.T0[fJ].(func(*base.Module, int32) int32)(m, El)
	a = m.M
	En = Fn409(m, Em, 2)
	a = m.M
	if En < ms {
		ce = a5
		cf = aJ
		cg = ms
		goto q
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+504))
	mt = *(*int32)(unsafe.Add(a, uint32(fL)))
	if !(mt <= 1073741823) {
		cs = b + 504
		ct = a5
		goto y
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = mu
	mv = b + 504
	if mu == 0 {
		mA = mv
		mB = a5
		mC = fL
		goto bo
	}
	cs = mv
	ct = a5
	goto y
f5:
	mx = 106664
	goto f6
br:
	Am = 0
	q = Am
	r = Am
	s = 597
	goto a
bs:
	j7 = 0
	v = o
	w = Ae
	x = d
	y = j7
	z = f
	A = aC
	j = Af
	B = 598
	C = h
	D = Ag
	E = Ah
	F = Ai
	G = Aj
	H = Ak
	I = Al
	J = j7
	K = j7
	goto c
bt:
	bX = 0
	Ae = bX
	Af = bX
	Ag = bX
	Ah = bX
	Ai = bX
	Aj = Ad
	Ak = bX
	Al = bX
	goto bs
bu:
	a1 = 0
	R = o
	ae = a1
	af = a1
	S = aC
	ag = a1
	ah = a1
	ai = z3
	aj = a1
	ak = a1
	al = a1
	am = a1
	an = a1
	goto i
bv:
	ac = 0
	v = o
	w = ac
	x = d
	y = ac
	z = f
	A = aC
	j = ac
	B = 599
	C = h
	D = ac
	E = ac
	F = ac
	G = ac
	H = ac
	I = ac
	J = ac
	K = ac
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bo
	bs = bV
	bt = bo
	bu = bW
	goto l
bw:
	My = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	Mz = m.G32
	if My == Mz {
		goto f7
	}
	zg = b + 484
	di = ax
	zh = -2147483646
f8:
	MA = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = MA
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = h
	MB = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = MB
	zi = 0
	MC = Fn261(m, di, zg, zh, zi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = MC
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+508))
	if eJ == zi {
		goto ak
	}
	zj = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < zj {
		goto ak
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = zk
	if zk != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	jR = *(*int32)(unsafe.Add(a, uint32(b)+500))
	zl = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < zl {
		goto bx
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = zm
	if zm != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
bx:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eK
	zn = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < zn {
		goto by
	}
	zo = zn + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = zo
	if zo != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
by:
	bl = 597
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if a0 == 0 {
		aE = eK
		aF = bl
		goto h
	}
	zp = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	MD = m.G13
	if zp == MD {
		goto f9
	}
	ME = m.G11
	if zp != ME {
		goto ga
	}
	zq = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if zq != 2 {
		dj = zq
		goto bz
	}
	zr = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	jS = *(*int32)(unsafe.Add(a, uint32(zr)))
	zs = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < zs {
		zt = zr
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(jS))) = zs + 1
	MF = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	zt = MF
gb:
	jT = *(*int32)(unsafe.Add(a, uint32(zt)+4))
	zu = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < zu {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(jT))) = zu + 1
gc:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = jT
	dk = jS
bA:
	jW = *(*int32)(unsafe.Add(a, uint32(b)+504))
	zA = *(*int32)(unsafe.Add(a, uint32(jW)))
	if zA <= 1073741823 {
		goto gd
	}
	dl = b + 504
	aC = dk
A:
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	zU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < zU {
		goto bB
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = zV
	if zV != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bB:
	o = *(*int32)(unsafe.Add(a, uint32(b)+500))
	zW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < zW {
		goto bC
	}
	zX = zW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = zX
	if zX != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bC:
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = j3
	MW = m.G1
	MX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	MY = *(*int32)(unsafe.Add(a, uint32(MW)+uint32(_consts[14])))
	bn = Fn483(m, MX, MY, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bn
	if bn == j3 {
		Ad = j3
		goto bt
	}
	MZ = m.G26
	if bn == MZ {
		goto bD
	}
	M0 = m.G14
	if bn == M0 {
		goto bD
	}
	M1 = m.G5
	if bn != M1 {
		goto ge
	}
bD:
	M2 = m.G26
	eM = bn
	z0 = base.B2i32(bn != M2)
gf:
	z1 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < z1 {
		goto bE
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = z2
	if z2 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bE:
	z3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = z3
	if z0 != 0 {
		goto bu
	}
	M4 = m.G26
	if o == M4 {
		goto bF
	}
	M5 = m.G14
	if o == M5 {
		goto bF
	}
	M6 = m.G5
	if o != M6 {
		goto gg
	}
bF:
	M7 = m.G26
	z6 = base.B2i32(o == M7)
gh:
	if z6 == 0 {
		goto bu
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	M8 = m.G33
	if j4 != M8 {
		goto gi
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z7 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z7 + 1
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = o
gk:
	Nk = m.G1
	Nl = *(*int32)(unsafe.Add(a, uint32(Nk)+uint32(_consts[16])))
	z8 = Fn470(m, b+504, Nl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = z8
	if z8 == 0 {
		goto bv
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	z9 = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < z9 {
		goto bG
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = Aa
	if Aa != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
bG:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eO
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+500))
	Ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Ab {
		bV = j6
		bo = eO
		bW = aC
		goto m
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Ac
	if Ac != 0 {
		bV = j6
		bo = eO
		bW = aC
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bV = j6
	bo = eO
	bW = aC
	goto m
bH:
	eI = 0
	BT = eI
	BU = y9
	BV = za
	BW = eI
	BX = eI
	BY = eI
	BZ = zb
	goto aO
n:
	y9 = 0
	za = bS
	zb = bT
	goto bH
d:
	bk = 0
	bv = bk
	bw = bk
	bx = P
	by = bk
	bz = bk
	bA = bk
	bB = bk
	bC = bk
	bD = Q
	bE = bk
	goto j
bI:
	jO = 0
	v = n
	w = y1
	x = d
	y = jO
	z = f
	A = aA
	j = y2
	B = 602
	C = h
	D = y3
	E = y4
	F = y5
	G = y6
	H = y7
	I = y8
	J = jO
	K = jO
	goto c
bJ:
	bR = 0
	y1 = bR
	y2 = bR
	y3 = bR
	y4 = bR
	y5 = bR
	y6 = bR
	y7 = y0
	y8 = bR
	goto bI
bK:
	aZ = 0
	R = n
	ae = aZ
	af = aZ
	S = aA
	ag = aZ
	ah = aZ
	ai = wl
	aj = aZ
	ak = aZ
	al = aZ
	am = aZ
	an = aZ
	goto i
bL:
	ab = 0
	v = n
	w = ab
	x = d
	y = ab
	z = f
	A = aA
	j = ab
	B = 603
	C = h
	D = ab
	E = ab
	F = ab
	G = ab
	H = ab
	I = ab
	J = ab
	K = ab
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cd
	bs = dg
	bt = cd
	bu = dh
	goto l
bM:
	if yT == 0 {
		goto bK
	}
	jL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Mk = m.G33
	if jL != Mk {
		goto gl
	}
	yU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < yU {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = yU + 1
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = n
gn:
	Mw = m.G1
	Mx = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[16])))
	yV = Fn470(m, b+500, Mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = yV
	if yV == 0 {
		goto bL
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b)+500))
	yW = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < yW {
		goto bN
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(jM))) = yX
	if yX != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, jM)
	a = m.M
bN:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eH
	jN = *(*int32)(unsafe.Add(a, uint32(b)+508))
	yY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < yY {
		dg = jN
		cd = eH
		dh = aA
		goto t
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = yZ
	if yZ != 0 {
		dg = jN
		cd = eH
		dh = aA
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	dg = jN
	cd = eH
	dh = aA
	goto t
al:
	ch = 0
	ci = jJ
	cj = jK
	goto p
B:
	yS = 0
	kA = yS
	kB = yS
	kC = eE
	kD = eF
	goto af
bO:
	kA = 0
	kB = yP
	kC = yQ
	kD = yR
	goto af
bP:
	eV = 0
	eW = yM
	eX = yN
	eY = yO
	goto x
bQ:
	jI = 0
	v = g
	w = yD
	x = d
	y = jI
	z = f
	A = Y
	j = yE
	B = yF
	C = h
	D = yG
	E = yH
	F = yI
	G = yJ
	H = yK
	I = yL
	J = jI
	K = jI
	goto c
bR:
	yD = yv
	yE = yw
	yF = yx
	yG = yy
	yH = yz
	yI = yA
	yJ = yB
	yK = yC
	yL = 0
	goto bQ
C:
	cc = 0
	yv = cc
	yw = cc
	yx = eC
	yy = cc
	yz = cc
	yA = cc
	yB = cc
	yC = eD
	goto bR
bS:
	bQ = 0
	yD = bQ
	yE = bQ
	yF = yt
	yG = bQ
	yH = bQ
	yI = bQ
	yJ = bQ
	yK = bQ
	yL = yu
	goto bQ
bT:
	cb = 0
	yv = cb
	yw = cb
	yx = yr
	yy = cb
	yz = ys
	yA = cb
	yB = cb
	yC = cb
	goto bR
bU:
	yr = 607
	ys = 0
	goto bT
bV:
	Mi = m.G1
	Mj = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[17])))
	ym = Fn470(m, b+508, Mj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ym
	if ym == 0 {
		goto bU
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b)+508))
	yn = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < yn {
		goto bW
	}
	yo = yn + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = yo
	if yo != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
bW:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = eB
	jH = *(*int32)(unsafe.Add(a, uint32(b)+504))
	yp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < yp {
		b0 = jH
		br = eB
		b1 = Y
		goto r
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = yq
	if yq != 0 {
		b0 = jH
		br = eB
		b1 = Y
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b0 = jH
	br = eB
	b1 = Y
	goto r
bX:
	ya = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < ya {
		goto bY
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = yb
	if yb != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
bY:
	yc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = yc
	if x9 != 0 {
		goto bZ
	}
	LU = m.G26
	if g == LU {
		goto b0
	}
	LV = m.G14
	if g == LV {
		goto b0
	}
	LW = m.G5
	if g != LW {
		goto gp
	}
b0:
	LX = m.G26
	yf = base.B2i32(g == LX)
gq:
	if yf == 0 {
		goto bZ
	}
	jD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	LY = m.G33
	if jD != LY {
		goto gr
	}
	yg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < yg {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = yg + 1
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = g
gt:
	Mg = m.G1
	Mh = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[18])))
	yh = Fn470(m, b+504, Mh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = yh
	if yh == 0 {
		goto b1
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b)+504))
	yi = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < yi {
		goto b2
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = yj
	if yj != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
b2:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eA
	jF = *(*int32)(unsafe.Add(a, uint32(b)+508))
	yk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < yk {
		dg = jF
		cd = eA
		dh = Y
		goto t
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = yl
	if yl != 0 {
		dg = jF
		cd = eA
		dh = Y
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	bs = jF
	bt = eA
	bu = Y
	goto l
gu:
	x7 = 0
	x8 = m.Env.PyObject_IsTrue(m, bj)
	a = m.M
	if x8 < x7 {
		eC = jB
		eD = x7
		goto C
	}
	LT = *(*int32)(unsafe.Add(a, uint32(b)+504))
	ey = LT
	x9 = base.B2i32(x8 == 0)
	goto bX
gv:
	jC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	LH = m.G33
	if jC != LH {
		goto gw
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x6 {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x6 + 1
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = g
	goto bV
b3:
	LA = m.G1
	LB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	LC = *(*int32)(unsafe.Add(a, uint32(LA)+uint32(_consts[13])))
	bj = Fn483(m, LB, LC, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bj
	jB = 608
	if bj == 0 {
		eC = jB
		eD = xk
		goto C
	}
	LD = m.G26
	if bj == LD {
		goto b4
	}
	LE = m.G14
	if bj == LE {
		goto b4
	}
	LF = m.G5
	if bj != LF {
		goto gu
	}
b4:
	LG = m.G26
	ey = bj
	x9 = base.B2i32(bj != LG)
	goto bX
b5:
	if x5 != 0 {
		goto gv
	}
	goto b3
k:
	x4 = 0
	eV = x4
	eW = x4
	eX = bh
	eY = bi
	goto x
fz:
	u5 = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[5])))
	iH = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[19])))
	Jp = *(*int32)(unsafe.Add(a, uint32(iH)+12))
	cY = m.Env.X_PyDict_GetItem_KnownHash(m, Jo, iH, Jp)
	a = m.M
	if cY == 0 {
		goto gy
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < u6 {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = u6 + 1
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cY
	u9 = cY
gA:
	va = 0
	vb = Fn440(m, d, u9)
	a = m.M
	if vb < va {
		iM = va
		goto am
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+504))
	vc = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < vc {
		goto b6
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = vd
	if vd != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
b6:
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = iK
	if vb == iK {
		goto gB
	}
	ve = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ve
	vf = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[5])))
	iL = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[12])))
	Ju = *(*int32)(unsafe.Add(a, uint32(iL)+12))
	cZ = m.Env.X_PyDict_GetItem_KnownHash(m, Jt, iL, Ju)
	a = m.M
	if cZ == ve {
		goto gC
	}
	vg = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < vg {
		ax = cZ
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = vg + 1
	ax = cZ
b7:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Jy = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	Jz = m.G27
	JA = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(JA)+uint32(_consts[13])))
	if Jy != Jz {
		goto gD
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if iN&1 == 0 {
		goto gE
	}
	vk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < vk {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = vk + 1
gF:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ay
	goto bw
fA:
	uX = m.Env.PyErr_Occurred(m)
	a = m.M
	if uX == 0 {
		goto gG
	}
	Jb = m.G20
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)))
	Jd = m.Env.PyErr_GivenExceptionMatches(m, uX, Jc)
	a = m.M
	if Jd == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gG:
	uY = Fn278(m, iE)
	a = m.M
	if uY == 0 {
		goto aR
	}
	av = uY
	goto bb
a9:
	ao = uW
	ap = 592
	goto g
fv:
	ED = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[20])))
	EE = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	cw = m.Env.X_PyDict_GetItem_KnownHash(m, mR, fR, EE)
	a = m.M
	if cw == 0 {
		goto gH
	}
	mW = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < mW {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = mW + 1
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cw
	m0 = cw
gJ:
	m1 = 0
	dQ = 612
	m2 = m.Env.PySequence_Contains(m, m0, d)
	a = m.M
	if m2 < m1 {
		W = dQ
		X = m1
		goto f
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+508))
	m3 = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < m3 {
		goto b8
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = m4
	if m4 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	if m2 == 1 {
		goto gK
	}
	m5 = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[5])))
	fU = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[21])))
	EJ = *(*int32)(unsafe.Add(a, uint32(fU)+12))
	cx = m.Env.X_PyDict_GetItem_KnownHash(m, EI, fU, EJ)
	a = m.M
	if cx == 0 {
		goto gL
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < m6 {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = m6 + 1
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cx
	m9 = cx
gN:
	na = 0
	nb = m.Env.PySequence_Contains(m, m9, d)
	a = m.M
	if nb < na {
		jJ = dQ
		jK = na
		goto al
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+508))
	nc = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < nc {
		goto b9
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = nd
	if nd != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	if nb != 1 {
		goto gO
	}
gK:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = l0
	ne = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ne {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ne + 1
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = l0
	EN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = EN
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = l3
	fX = 0
	EO = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(EO)+uint32(_consts[22])))
	nf = m.Env.PyObject_VectorcallMethod(m, EP, b+480, int32(-2147483644), fX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = nf
	dR = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if dR == fX {
		bG = nf
		goto gQ
	}
	ng = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < ng {
		goto ca
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = nh
	if nh != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
ca:
	EQ = *(*int32)(unsafe.Add(a, uint32(b)+508))
	bG = EQ
gQ:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	if bG != 0 {
		goto gR
	}
	bh = 613
	bi = fX
	goto k
fw:
	mU = m.Env.PyErr_Occurred(m)
	a = m.M
	if mU == 0 {
		goto cb
	}
	EA = m.G20
	EB = *(*int32)(unsafe.Add(a, uint32(EA)))
	EC = m.Env.PyErr_GivenExceptionMatches(m, mU, EB)
	a = m.M
	if EC != 0 {
		goto gS
	}
	mV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = mV
	ao = mV
	ap = 592
	goto g
a7:
	ao = mT
	ap = 591
	goto g
fs:
	mK = m.Env.PyErr_Occurred(m)
	a = m.M
	if mK == 0 {
		goto cc
	}
	Eu = m.G20
	Ev = *(*int32)(unsafe.Add(a, uint32(Eu)))
	Ew = m.Env.PyErr_GivenExceptionMatches(m, mK, Ev)
	a = m.M
	if Ew != 0 {
		goto gT
	}
	mL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = mL
	ao = mL
	ap = 591
	goto g
cc:
	fN = Fn278(m, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fN
	if fN != 0 {
		mM = fN
		goto fu
	}
	mT = 0
	goto a7
gT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cc
cb:
	fQ = Fn278(m, fP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fQ
	if fQ != 0 {
		uN = fQ
		goto fy
	}
	uW = 0
	goto a9
gS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cb
gH:
	mX = m.Env.PyErr_Occurred(m)
	a = m.M
	if mX == 0 {
		goto cd
	}
	EF = m.G20
	EG = *(*int32)(unsafe.Add(a, uint32(EF)))
	EH = m.Env.PyErr_GivenExceptionMatches(m, mX, EG)
	a = m.M
	if EH != 0 {
		goto gU
	}
	mY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = mY
	mZ = mY
gV:
	bh = 612
	bi = mZ
	goto k
cd:
	fS = Fn278(m, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fS
	if fS != 0 {
		m0 = fS
		goto gJ
	}
	mZ = 0
	goto gV
gU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cd
ce:
	iC = 0
	Ce = iC
	Cf = uK
	Cg = uL
	Ch = uM
	Ci = iC
	Cj = iC
	goto aK
f:
	uK = 0
	uL = W
	uM = X
	goto ce
cf:
	bO = 0
	v = c
	w = uE
	x = d
	y = bO
	z = f
	A = uF
	j = uG
	B = uH
	C = h
	D = bO
	E = uI
	F = uJ
	G = bO
	H = bO
	I = bO
	J = bO
	K = bO
	goto c
cg:
	iB = 0
	v = c
	w = uv
	x = d
	y = uw
	z = f
	A = bG
	j = ux
	B = uy
	C = h
	D = uz
	E = uA
	F = uB
	G = uC
	H = uD
	I = iB
	J = iB
	K = iB
	goto c
an:
	bN = 0
	R = un
	ae = bN
	af = L
	S = bG
	ag = bN
	ah = uq
	ai = bN
	aj = bN
	ak = bN
	al = bN
	am = bN
	an = b5
	goto i
gW:
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = uu
	if uu != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto an
ch:
	aR = 0
	v = c
	w = aR
	x = d
	y = L
	z = f
	A = bG
	j = aR
	B = 617
	C = h
	D = aR
	E = aR
	F = aR
	G = aR
	H = aR
	I = aR
	J = aR
	K = b5
	goto c
ci:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ix
	I5 = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = I6
	ui = *(*int32)(unsafe.Add(a, uint32(ix)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = en
	I7 = *(*int32)(unsafe.Add(a, uint32(ix)+8))
	I8 = *(*int32)(unsafe.Add(a, uint32(en)+8))
	iy = 2
	uj = *(*int32)(unsafe.Add(a, uint32(en)+16))
	uk = 25
	ul = 31
	um = 7
	un = Fn462(m, b+480, 3, I7+I8+iy, uj<<(uint(uk)%32)>>(uint(ul)%32)+int32(uint32(uj)>>(uint(iy)%32))&um|(ui<<(uint(uk)%32)>>(uint(ul)%32)+int32(uint32(ui)>>(uint(iy)%32))&um))
	a = m.M
	if un == 0 {
		goto ch
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b)+508))
	uo = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < uo {
		goto cj
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = up
	if up != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
cj:
	uq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = uq
	iA = *(*int32)(unsafe.Add(a, uint32(b)+504))
	ur = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < ur {
		goto ck
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = us
	if us != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	ut = *(*int32)(unsafe.Add(a, uint32(c)))
	if ut <= 1073741823 {
		goto gW
	}
	goto an
gO:
	nN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nN {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = nN + 1
gX:
	Fi = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[24])))
	f5 = Fn259(m, Fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = f5
	f6 = 618
	if f5 != 0 {
		goto gY
	}
	nO = 0
	eV = nO
	eW = d
	eX = f6
	eY = nO
	goto x
gL:
	m7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m7 == 0 {
		goto cl
	}
	EK = m.G20
	EL = *(*int32)(unsafe.Add(a, uint32(EK)))
	EM = m.Env.PyErr_GivenExceptionMatches(m, m7, EL)
	a = m.M
	if EM != 0 {
		goto gZ
	}
	m8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = m8
	bh = dQ
	bi = m8
	goto k
cl:
	fV = Fn278(m, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fV
	if fV != 0 {
		m9 = fV
		goto gN
	}
	bh = dQ
	bi = 0
	goto k
gZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cl
gR:
	ni = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ni {
		goto cm
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = nj
	if nj != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = l0
	nk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < nk {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = nk + 1
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = l0
	ER = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[25])))
	nl = 0
	nm = m.Env.PyObject_VectorcallMethod(m, ES, b+480, int32(-2147483646), nl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = nm
	dS = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if dS == nl {
		L = nm
		goto g1
	}
	nn = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < nn {
		goto cn
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = no
	if no != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
cn:
	ET = *(*int32)(unsafe.Add(a, uint32(b)+508))
	L = ET
g1:
	np = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = np
	if L == 0 {
		fY = 0
		uE = fY
		uF = bG
		uG = fY
		uH = 614
		uI = np
		uJ = fY
		goto cf
	}
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fZ
	EU = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(EU)+uint32(_consts[26])))
	if EV == fZ {
		goto co
	}
	EW = m.G5
	if L != EW {
		goto co
	}
	aL = 0
	EX = m.G12
	EY = *(*int32)(unsafe.Add(a, uint32(EX)))
	Fn265(m, EY, aL, aL, aL)
	a = m.M
	EZ = m.G5
	nr = aL
	ns = EZ
	nt = aL
	nu = 615
	nv = aL
	nw = aL
	nx = aL
	ny = aL
g2:
	uv = nr
	uw = ns
	ux = nt
	uy = nu
	uz = nv
	uA = nw
	uB = nx
	uC = ny
	uD = 0
	goto cg
g3:
	nz = 0
	nA = Fn440(m, d, f0)
	a = m.M
	if nz <= nA {
		goto g4
	}
	b4 = 0
	uv = b4
	uw = L
	ux = b4
	uy = nq
	uz = b4
	uA = b4
	uB = b4
	uC = b4
	uD = nz
	goto cg
co:
	E0 = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(E0)+uint32(_consts[27])))
	f0 = Fn259(m, E1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = f0
	nq = 616
	if f0 != 0 {
		goto g3
	}
	cy = 0
	nr = cy
	ns = L
	nt = cy
	nu = nq
	nv = cy
	nw = cy
	nx = cy
	ny = fZ
	goto g2
g4:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	nB = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < nB {
		goto cp
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = nC
	if nC != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
cp:
	nD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = nD
	if nA == nD {
		goto g5
	}
	nE = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[28])))
	nF = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741824 <= nF {
		b5 = f2
		goto cq
	}
	nI = nF
	nJ = nE + 905580
	nK = f2
g6:
	*(*int32)(unsafe.Add(a, uint32(nK))) = nI + 1
	E2 = *(*int32)(unsafe.Add(a, uint32(nJ)))
	b5 = E2
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	E3 = m.G5
	if b5 != E3 {
		dT = b5
		goto g7
	}
	E4 = m.G1
	E5 = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[29])))
	dT = E5
g7:
	nL = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < nL {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = nL + 1
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dT
	f4 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	E6 = m.G33
	if f4 != E6 {
		goto g9
	}
	nM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < nM {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = nM + 1
ha:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = L
	en = L
	goto ci
g5:
	nG = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[30])))
	nH = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < nH {
		b5 = f3
		goto cq
	}
	nI = nH
	nJ = nG + 906168
	nK = f3
	goto g6
g9:
	E7 = m.G27
	if f4 != E7 {
		goto hb
	}
	E8 = m.G27
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)+44))
	Fa = m.T0[E9].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	cz = Fa
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cz
	if cz != 0 {
		en = cz
		goto ci
	}
	goto ch
hb:
	Fb = m.G25
	if f4 == Fb {
		Fc = m.G25
		Fd = *(*int32)(unsafe.Add(a, uint32(Fc)+44))
		Fe = m.T0[Fd].(func(*base.Module, int32) int32)(m, L)
		a = m.M
		cz = Fe
		goto cr
	}
	Ff = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[31])))
	Fh = m.Env.PyObject_Format(m, L, Fg)
	a = m.M
	cz = Fh
	goto cr
gY:
	nP = 0
	nQ = Fn440(m, d, f5)
	a = m.M
	if nQ < nP {
		ca = nP
		goto s
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	nR = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < nR {
		goto cs
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = nS
	if nS != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
cs:
	nT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = nT
	if nQ != 0 {
		goto ao
	}
	Fk = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[32])))
	f8 = Fn259(m, Fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = f8
	if f8 == 0 {
		ca = nT
		goto s
	}
	nU = 0
	nV = Fn440(m, d, f8)
	a = m.M
	if nV < nU {
		ca = nU
		goto s
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	nW = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < nW {
		goto ct
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = nX
	if nX != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
ct:
	nY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = nY
	if nV != 0 {
		goto ao
	}
	Fm = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[33])))
	ga = Fn259(m, Fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ga
	if ga == 0 {
		ca = nY
		goto s
	}
	nZ = 0
	n0 = Fn440(m, d, ga)
	a = m.M
	if n0 < nZ {
		ca = nZ
		goto s
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+504))
	n1 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < n1 {
		goto cu
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = n2
	if n2 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
cu:
	n3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = n3
	if n0 != 0 {
		goto ao
	}
	Fo = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[34])))
	gc = Fn259(m, Fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gc
	if gc == 0 {
		ca = n3
		goto s
	}
	n4 = 0
	n5 = Fn440(m, d, gc)
	a = m.M
	if n4 <= n5 {
		goto hc
	}
	ch = d
	ci = f6
	cj = n4
	goto p
s:
	uK = d
	uL = f6
	uM = ca
	goto ce
e:
	iw = 0
	B9 = iw
	Ca = iw
	Cb = N
	Cc = iw
	Cd = O
	goto aL
cv:
	N = uh
	O = 0
	goto e
cw:
	ug = 0
	bv = ub
	bw = uc
	bx = oe
	by = ud
	bz = ue
	bA = uf
	bB = ug
	bC = ug
	bD = aa
	bE = T
	goto j
cx:
	em = 0
	ub = em
	uc = em
	ud = gf
	ue = em
	uf = em
	goto cw
D:
	iv = 0
	ub = iv
	uc = ek
	ud = iv
	ue = el
	uf = iv
	goto cw
ap:
	ek = 0
	el = iu
	goto D
cy:
	is = *(*int32)(unsafe.Add(a, uint32(b)+504))
	t7 = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < t7 {
		goto cz
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = t8
	if t8 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
cz:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = it
	I1 = Fn281(m)
	a = m.M
	if I1 != 0 {
		iu = it
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = t6
	t9 = m.G1
	if gw != 0 {
		goto hd
	}
	ua = 29040
he:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = t9 + ua
	I2 = m.G34
	I3 = *(*int32)(unsafe.Add(a, uint32(I2)))
	I4 = m.Env.PyErr_Format(m, I3, t9+55209, b+464)
	a = m.M
	iu = it
	goto ap
cA:
	ej = 0
	bv = ej
	bw = ej
	bx = gy
	by = dX
	bz = ej
	bA = ej
	bB = a6
	bC = ar
	bD = aa
	bE = T
	goto j
E:
	ir = 0
	bv = ir
	bw = eh
	bx = gy
	by = ir
	bz = ir
	bA = ei
	bB = a6
	bC = ar
	bD = aa
	bE = T
	goto j
aq:
	eh = 0
	ei = iq
	goto E
cB:
	io = *(*int32)(unsafe.Add(a, uint32(b)+500))
	t2 = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < t2 {
		goto cC
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = t3
	if t3 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
cC:
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ip
	IX = Fn281(m)
	a = m.M
	if IX != 0 {
		iq = ip
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = t1
	t4 = m.G1
	if gO != 0 {
		goto hf
	}
	t5 = 29040
hg:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = t4 + t5
	IY = m.G34
	IZ = *(*int32)(unsafe.Add(a, uint32(IY)))
	I0 = m.Env.PyErr_Format(m, IZ, t4+55209, b+416)
	a = m.M
	iq = ip
	goto aq
hh:
	py = 0
	pz = m.Env.PySequence_Contains(m, ge, d)
	a = m.M
	if pz < py {
		W = dU
		X = py
		goto f
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+504))
	pA = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < pA {
		goto cD
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = pB
	if pB != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
cD:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = d1
	if pz == 1 {
		goto hi
	}
	Gu = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[35])))
	gX = Fn259(m, Gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gX
	if gX == 0 {
		W = dU
		X = d1
		goto f
	}
	pC = 0
	pD = m.Env.PySequence_Contains(m, gX, d)
	a = m.M
	if pD < pC {
		P = dU
		Q = pC
		goto d
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+504))
	pE = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < pE {
		goto cE
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = pF
	if pF != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
cE:
	pG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = pG
	if pD != 1 {
		goto hj
	}
hi:
	Gw = m.G1
	Gx = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[12])))
	pH = Fn259(m, Gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = pH
	as = 626
	if pH == 0 {
		W = as
		X = d1
		goto f
	}
	Gy = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[36])))
	Gz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pJ = *(*int32)(unsafe.Add(a, uint32(Gz)+72))
	if pJ == 0 {
		goto hk
	}
	GA = m.T0[pJ].(func(*base.Module, int32, int32) int32)(m, l0, pI)
	a = m.M
	gZ = GA
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gZ
	if gZ == 0 {
		W = as
		X = d1
		goto f
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	GC = *(*int32)(unsafe.Add(a, uint32(g0)+4))
	GD = m.G32
	if GC == GD {
		goto hm
	}
	d2 = b + 484
	cH = 0
	d3 = -2147483646
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cH
	GE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	GF = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = GF
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = GE
	GG = *(*int32)(unsafe.Add(a, uint32(b)+508))
	GH = Fn261(m, GG, d2, d3, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = GH
	Fn236(m, cH)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+500))
	pO = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < pO {
		goto cF
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = pP
	if pP != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
cF:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = d4
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	pQ = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < pQ {
		goto cG
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = pR
	if pR != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
cG:
	pS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = pS
	aM = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if aM == pS {
		N = as
		O = d4
		goto e
	}
	pT = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	GI = m.G13
	if pT == GI {
		goto hn
	}
	GJ = m.G11
	if pT != GJ {
		goto ho
	}
	pU = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if pU != 2 {
		cI = pU
		goto cH
	}
	pV = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(pV)))
	pW = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < pW {
		pX = pV
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(g7))) = pW + 1
	GK = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	pX = GK
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(pX)+4))
	pY = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < pY {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = pY + 1
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = g8
cI:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+504))
	p4 = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < p4 {
		goto cJ
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = p5
	if p5 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
as:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+508))
	qi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < qi {
		goto cK
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = qj
	if qj != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cK:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = d5
	hi = *(*int32)(unsafe.Add(a, uint32(b)+500))
	qk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qk {
		bV = hi
		bo = d5
		bW = hh
		goto m
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ql
	if ql != 0 {
		bV = hi
		bo = d5
		bW = hh
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 0
	bs = hi
	bt = d5
	bu = hh
	goto l
F:
	Fs = m.G1
	oc = 0
	Ft = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fu = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[37])))
	T = Fn482(m, Ft, Fu, 4)
	a = m.M
	if T != 0 {
		goto hr
	}
	bh = 619
	bi = oc
	goto k
ao:
	oa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < oa {
		goto F
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ob
	if ob != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto F
hc:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+504))
	n6 = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < n6 {
		goto cL
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = n7
	if n7 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	n8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n8 {
		goto cM
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n9
	if n9 != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cM:
	if n5 != 0 {
		goto F
	}
	Fq = m.G1
	Fr = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[38])))
	ge = Fn259(m, Fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ge
	dU = 625
	if ge != 0 {
		goto hh
	}
	uh = dU
	goto cv
hr:
	Fv = m.G1
	Fw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fx = *(*int32)(unsafe.Add(a, uint32(Fv)+uint32(_consts[39])))
	aa = Fn483(m, Fw, Fx, 15)
	a = m.M
	if aa == 0 {
		bH = 0
		bv = bH
		bw = bH
		bx = 620
		by = bH
		bz = oc
		bA = bH
		bB = bH
		bC = bH
		bD = bH
		bE = T
		goto j
	}
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gf
	Fy = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[12])))
	od = Fn259(m, Fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = od
	oe = 621
	if od == gf {
		goto cx
	}
	FA = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[36])))
	FB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	og = *(*int32)(unsafe.Add(a, uint32(FB)+72))
	if og == 0 {
		goto hs
	}
	FC = m.T0[og].(func(*base.Module, int32, int32) int32)(m, l0, of)
	a = m.M
	gg = FC
ht:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gg
	if gg == 0 {
		goto cx
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+508))
	FE = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	FF = m.G32
	if FE == FF {
		goto hu
	}
	dV = b + 484
	dW = -2147483646
at:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = T
	FG = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = FG
	FH = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = FH
	FI = *(*int32)(unsafe.Add(a, uint32(b)+508))
	ol = 0
	k = Fn261(m, FI, dV, dW, ol)
	a = m.M
	FJ = *(*int32)(unsafe.Add(a, uint32(b)+504))
	Fn236(m, FJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ol
	gn = *(*int32)(unsafe.Add(a, uint32(b)+500))
	om = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < om {
		goto cN
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = on
	if on != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 0
	gp = *(*int32)(unsafe.Add(a, uint32(b)+508))
	oo = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < oo {
		goto cO
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = op
	if op != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
cO:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cA
	if k == cA {
		iu = cA
		goto ap
	}
	oq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	FK = m.G13
	if oq == FK {
		goto hv
	}
	FL = m.G11
	if oq != FL {
		goto hw
	}
	or = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if or != 2 {
		cB = or
		goto cP
	}
	os = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(os)))
	ot = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < ot {
		ou = os
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(gq))) = ot + 1
	FM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ou = FM
hx:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(ou)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < ov {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(gr))) = ov + 1
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gr
cQ:
	oB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oB {
		goto au
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oC
	if oC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+508))
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dX
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dX
	FZ = m.G1
	F0 = *(*int32)(unsafe.Add(a, uint32(FZ)+uint32(_consts[12])))
	oM = Fn259(m, F0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = oM
	gy = 622
	if oM == dX {
		goto cA
	}
	F1 = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[36])))
	F2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oO = *(*int32)(unsafe.Add(a, uint32(F2)+72))
	if oO == 0 {
		goto hz
	}
	F3 = m.T0[oO].(func(*base.Module, int32, int32) int32)(m, l0, oN)
	a = m.M
	gz = F3
hA:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gz
	if gz == 0 {
		goto cA
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+508))
	F5 = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	F6 = m.G32
	if F5 == F6 {
		goto hB
	}
	dY = -2147483646
	dZ = b + 484
av:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = aa
	F7 = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = F7
	F8 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = F8
	F9 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	oT = 0
	l = Fn261(m, F9, dZ, dY, oT)
	a = m.M
	Ga = *(*int32)(unsafe.Add(a, uint32(b)+500))
	Fn236(m, Ga)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = oT
	gG = *(*int32)(unsafe.Add(a, uint32(b)+504))
	oU = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < oU {
		goto cR
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = oV
	if oV != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	gH = *(*int32)(unsafe.Add(a, uint32(b)+508))
	oW = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < oW {
		goto cS
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = oX
	if oX != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
cS:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cC
	if l == cC {
		iq = cC
		goto aq
	}
	oY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Gb = m.G13
	if oY == Gb {
		goto hC
	}
	Gc = m.G11
	if oY != Gc {
		goto hD
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if oZ != 2 {
		cD = oZ
		goto cT
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(o0)))
	o1 = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < o1 {
		o2 = o0
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(gI))) = o1 + 1
	Gd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o2 = Gd
hE:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(o2)+4))
	o3 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < o3 {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = o3 + 1
hF:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gJ
cU:
	o9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < o9 {
		goto aw
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = pa
	if pa != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aw:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+508))
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gQ
	cF = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gQ
	pk = 623
	Gq = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[40])))
	b7 = m.Env.PyNumber_Add(m, a6, Gr)
	a = m.M
	if b7 != 0 {
		goto hG
	}
	gR = 0
	eZ = gR
	e0 = gR
	e1 = pk
	e2 = bI
	e3 = gR
	e4 = cF
	e5 = a6
	e6 = ar
	e7 = aa
	e8 = T
	e9 = gQ
	goto w
hs:
	FD = m.Env.PyObject_GetAttr(m, l0, of)
	a = m.M
	gg = FD
	goto ht
hu:
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(gh)+8))
	oh = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < oh {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = oh + 1
hH:
	oi = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < oi {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = oi + 1
hI:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gj
	gl = 3
	gm = b + 480
	oj = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < oj {
		dV = gm
		dW = gl
		goto at
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = ok
	if ok != 0 {
		dV = gm
		dW = gl
		goto at
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
	dV = gm
	dW = gl
	goto at
hJ:
	oF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oF {
		goto cV
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oG
	if oG != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cV:
	oH = *(*int32)(unsafe.Add(a, uint32(b)+504))
	FU = *(*int32)(unsafe.Add(a, uint32(oH)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(FU)+112))
	gw = m.T0[gv].(func(*base.Module, int32) int32)(m, oH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gw
	if gw != 0 {
		goto hK
	}
	t6 = 0
	goto cy
cW:
	ek = k
	el = oE
	goto D
hw:
	oD = m.Env.PyObject_GetIter(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = oD
	if oD != 0 {
		goto hJ
	}
	oE = cA
	goto cW
hL:
	gt = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gt
	oz = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < oz {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = oz + 1
hM:
	gu = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gu
	oA = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < oA {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = oA + 1
	goto cQ
cP:
	if cB < 3 {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 2
	FN = m.G1
	FO = m.G34
	FP = *(*int32)(unsafe.Add(a, uint32(FO)))
	FQ = m.Env.PyErr_Format(m, FP, FN+106128, b+432)
	a = m.M
	ek = k
	el = cA
	goto D
hv:
	ow = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ow == 2 {
		goto hL
	}
	cB = ow
	goto cP
hN:
	gs = 0
	if cB < gs {
		oE = gs
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cB
	ox = m.G1
	if cB == 1 {
		goto hO
	}
	oy = 29040
hP:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ox + oy
	FR = m.G34
	FS = *(*int32)(unsafe.Add(a, uint32(FR)))
	FT = m.Env.PyErr_Format(m, FS, ox+55209, b+448)
	a = m.M
	ek = k
	el = gs
	goto D
hO:
	oy = 106664
	goto hP
hK:
	FV = *(*int32)(unsafe.Add(a, uint32(b)+504))
	oI = m.T0[gv].(func(*base.Module, int32) int32)(m, FV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = oI
	if oI == 0 {
		t6 = 1
		goto cy
	}
	oJ = 0
	FW = *(*int32)(unsafe.Add(a, uint32(b)+504))
	FX = m.T0[gv].(func(*base.Module, int32) int32)(m, FW)
	a = m.M
	FY = Fn409(m, FX, 2)
	a = m.M
	if !(oJ <= FY) {
		b6 = 0
		bv = b6
		bw = b6
		bx = oe
		by = b6
		bz = b6
		bA = b6
		bB = b6
		bC = oJ
		bD = aa
		bE = T
		goto j
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+504))
	oK = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < oK {
		goto cX
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = oL
	if oL != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	goto au
hz:
	F4 = m.Env.PyObject_GetAttr(m, l0, oN)
	a = m.M
	gz = F4
	goto hA
hB:
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(gA)+8))
	oP = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < oP {
		goto hQ
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = oP + 1
hQ:
	oQ = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < oQ {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(gC))) = oQ + 1
hR:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gC
	gE = 3
	gF = b + 480
	oR = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < oR {
		dY = gE
		dZ = gF
		goto av
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = oS
	if oS != 0 {
		dY = gE
		dZ = gF
		goto av
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
	dY = gE
	dZ = gF
	goto av
hS:
	pd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < pd {
		goto cY
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = pe
	if pe != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
cY:
	pf = *(*int32)(unsafe.Add(a, uint32(b)+500))
	Gl = *(*int32)(unsafe.Add(a, uint32(pf)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(Gl)+112))
	gO = m.T0[gN].(func(*base.Module, int32) int32)(m, pf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gO
	if gO != 0 {
		goto hT
	}
	t1 = 0
	goto cB
cZ:
	eh = l
	ei = pc
	goto E
hD:
	pb = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = pb
	if pb != 0 {
		goto hS
	}
	pc = cC
	goto cZ
hU:
	gL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gL
	o7 = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < o7 {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = o7 + 1
hV:
	gM = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gM
	o8 = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < o8 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = o8 + 1
	goto cU
cT:
	if cD < 3 {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 2
	Ge = m.G1
	Gf = m.G34
	Gg = *(*int32)(unsafe.Add(a, uint32(Gf)))
	Gh = m.Env.PyErr_Format(m, Gg, Ge+106128, b+384)
	a = m.M
	eh = l
	ei = cC
	goto E
hC:
	o4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if o4 == 2 {
		goto hU
	}
	cD = o4
	goto cT
hW:
	gK = 0
	if cD < gK {
		pc = gK
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cD
	o5 = m.G1
	if cD == 1 {
		goto hX
	}
	o6 = 29040
hY:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = o5 + o6
	Gi = m.G34
	Gj = *(*int32)(unsafe.Add(a, uint32(Gi)))
	Gk = m.Env.PyErr_Format(m, Gj, o5+55209, b+400)
	a = m.M
	eh = l
	ei = gK
	goto E
hX:
	o6 = 106664
	goto hY
hT:
	Gm = *(*int32)(unsafe.Add(a, uint32(b)+500))
	pg = m.T0[gN].(func(*base.Module, int32) int32)(m, Gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = pg
	if pg == 0 {
		t1 = 1
		goto cB
	}
	ph = 0
	Gn = *(*int32)(unsafe.Add(a, uint32(b)+500))
	Go = m.T0[gN].(func(*base.Module, int32) int32)(m, Gn)
	a = m.M
	Gp = Fn409(m, Go, 2)
	a = m.M
	if !(ph <= Gp) {
		cE = 0
		eZ = cE
		e0 = cE
		e1 = gy
		e2 = cE
		e3 = cE
		e4 = cE
		e5 = a6
		e6 = ar
		e7 = aa
		e8 = T
		e9 = ph
		goto w
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+500))
	pi = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < pi {
		goto c0
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = pj
	if pj != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 0
	goto aw
hG:
	pl = 0
	pm = Fn450(m, b7, cF, pl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = pm
	if pm == 0 {
		pn = 0
		eZ = pn
		e0 = b7
		e1 = pk
		e2 = bI
		e3 = pn
		e4 = cF
		e5 = a6
		e6 = ar
		e7 = aa
		e8 = T
		e9 = pl
		goto w
	}
	po = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < po {
		goto c1
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = pp
	if pp != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
c1:
	pq = *(*int32)(unsafe.Add(a, uint32(b)+504))
	pr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pr {
		goto c2
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ps
	if ps != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c2:
	pt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = pt
	gS = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gS
	if gS == 0 {
		d0 = 0
		v = pq
		w = d0
		x = d
		y = d0
		z = f
		A = e
		j = d0
		B = 624
		C = h
		D = bI
		E = d0
		F = cF
		G = a6
		H = ar
		I = aa
		J = T
		K = pt
		goto c
	}
	pu = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < pu {
		gT = gS
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = pu + 1
	Gs = *(*int32)(unsafe.Add(a, uint32(b)+504))
	gT = Gs
hZ:
	*(*int32)(unsafe.Add(a, uint32(gT)+16)) = ar
	pv = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < pv {
		gU = gT
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = pv + 1
	Gt = *(*int32)(unsafe.Add(a, uint32(b)+504))
	gU = Gt
h0:
	*(*int32)(unsafe.Add(a, uint32(gU)+20)) = bI
	pw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < pw {
		goto c3
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = px
	if px != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c3:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gV
	Bo = pq
	Bp = gV
	Bq = gU
	Br = bI
	Bs = gV
	Bt = cF
	Bu = a6
	Bv = ar
	Bw = aa
	Bx = T
	goto fr
hj:
	GZ = m.G1
	G2 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[41])))
	hj = Fn259(m, G2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hj
	qm = 627
	if hj == 0 {
		t = qm
		u = pG
		goto b
	}
	qn = 0
	qo = m.Env.PySequence_Contains(m, hj, d)
	a = m.M
	if qo < qn {
		P = qm
		Q = qn
		goto d
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+504))
	qp = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < qp {
		goto c4
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = qq
	if qq != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
c4:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cJ
	if qo != 1 {
		goto h1
	}
	G3 = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(G3)+uint32(_consts[42])))
	qr = Fn259(m, G4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = qr
	hl = 628
	if qr == 0 {
		W = hl
		X = cJ
		goto f
	}
	G6 = m.G1
	G7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G8 = *(*int32)(unsafe.Add(a, uint32(G6)+uint32(_consts[43])))
	hm = Fn482(m, G7, G8, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hm
	if hm == 0 {
		W = hl
		X = cJ
		goto f
	}
	G9 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	qs = Fn432(m, G9, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = qs
	if qs != 0 {
		goto h2
	}
	d6 = 0
	BN = d6
	BO = d6
	BP = hl
	BQ = cJ
	BR = d6
	BS = d6
	goto aP
hk:
	GB = m.Env.PyObject_GetAttr(m, l0, pI)
	a = m.M
	gZ = GB
	goto hl
hm:
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(g0)+12))
	pK = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < pK {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = pK + 1
h3:
	pL = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < pL {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = pL + 1
h4:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = g1
	g3 = 3
	g4 = b + 480
	pM = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < pM {
		d2 = g4
		cH = cG
		d3 = g3
		goto ar
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = pN
	if pN != 0 {
		d2 = g4
		cH = cG
		d3 = g3
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
	d2 = g4
	cH = cG
	d3 = g3
	goto ar
ho:
	U = m.Env.PyObject_GetIter(m, aM)
	a = m.M
	if U == 0 {
		N = as
		O = d4
		goto e
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+504))
	p6 = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < p6 {
		goto c5
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = p7
	if p7 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
c5:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = he
	GS = *(*int32)(unsafe.Add(a, uint32(U)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(GS)+112))
	hg = m.T0[hf].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hg
	if hg == he {
		p9 = he
		goto h5
	}
	p8 = m.T0[hf].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = p8
	if p8 != 0 {
		goto h6
	}
	p9 = 1
h5:
	qa = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < qa {
		goto c6
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = qb
	if qb != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
c6:
	qc = 0
	GT = Fn281(m)
	a = m.M
	if GT != 0 {
		N = as
		O = qc
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = p9
	qd = m.G1
	if hg != 0 {
		goto h7
	}
	qe = 29040
h8:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = qd + qe
	GU = m.G34
	GV = *(*int32)(unsafe.Add(a, uint32(GU)))
	GW = m.Env.PyErr_Format(m, GV, qd+55209, b+320)
	a = m.M
	N = as
	O = qc
	goto e
h9:
	ha = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ha
	p2 = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < p2 {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = p2 + 1
ia:
	hb = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hb
	p3 = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < p3 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = p3 + 1
	goto cI
cH:
	if cI < 3 {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 2
	GL = m.G1
	GM = m.G34
	GN = *(*int32)(unsafe.Add(a, uint32(GM)))
	GO = m.Env.PyErr_Format(m, GN, GL+106128, b+288)
	a = m.M
	N = as
	O = d4
	goto e
hn:
	pZ = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if pZ == 2 {
		goto h9
	}
	cI = pZ
	goto cH
ib:
	g9 = 0
	if cI < g9 {
		N = as
		O = g9
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cI
	p0 = m.G1
	if cI == 1 {
		goto ic
	}
	p1 = 29040
id:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = p0 + p1
	GP = m.G34
	GQ = *(*int32)(unsafe.Add(a, uint32(GP)))
	GR = m.Env.PyErr_Format(m, GQ, p0+55209, b+304)
	a = m.M
	N = as
	O = g9
	goto e
ic:
	p1 = 106664
	goto id
h6:
	qf = 0
	GX = m.T0[hf].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	GY = Fn409(m, GX, 2)
	a = m.M
	if qf <= GY {
		goto ie
	}
	ch = U
	ci = as
	cj = qf
	goto p
h7:
	qe = 106664
	goto h8
ie:
	qg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < qg {
		goto as
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = qh
	if qh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto as
b:
	cV = 0
	Ck = cV
	Cl = cV
	Cm = t
	Cn = cV
	Co = cV
	Cp = cV
	Cq = u
	goto aJ
c7:
	in = 0
	v = i
	w = tS
	x = d
	y = in
	z = f
	A = i
	j = tT
	B = tU
	C = h
	D = tV
	E = tW
	F = tX
	G = tY
	H = tZ
	I = t0
	J = in
	K = in
	goto c
c8:
	bM = 0
	tS = bM
	tT = bM
	tU = tQ
	tV = bM
	tW = bM
	tX = tR
	tY = bM
	tZ = bM
	t0 = bM
	goto c7
c9:
	tQ = 631
	tR = 0
	goto c8
da:
	tJ = m.G1
	IU = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = IU
	IV = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = IV
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ef
	IW = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	tK = *(*int32)(unsafe.Add(a, uint32(ef)+16))
	tL = Fn462(m, b+480, 3, IW+6, tK<<25>>31+int32(uint32(tK)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = tL
	if tL == 0 {
		goto c9
	}
	il = *(*int32)(unsafe.Add(a, uint32(b)+508))
	tM = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < tM {
		goto db
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = tN
	if tN != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
db:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = eg
	im = *(*int32)(unsafe.Add(a, uint32(b)+500))
	tO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < tO {
		bV = im
		bo = eg
		bW = i
		goto m
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = tP
	if tP != 0 {
		bV = im
		bo = eg
		bW = i
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 0
	bs = im
	bt = eg
	bu = i
	goto l
h1:
	Hu = m.G1
	Hv = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[46])))
	hr = Fn259(m, Hv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hr
	qJ = 632
	if hr == 0 {
		W = qJ
		X = cJ
		goto f
	}
	qK = 0
	qL = Fn440(m, d, hr)
	a = m.M
	if qL < qK {
		P = qJ
		Q = qK
		goto d
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b)+500))
	qM = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < qM {
		goto dc
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = qN
	if qN != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
dc:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = b8
	if qL == b8 {
		goto ig
	}
	Hw = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[47])))
	qO = Fn278(m, Hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = qO
	d8 = 633
	if qO == 0 {
		W = d8
		X = b8
		goto f
	}
	Hy = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[48])))
	qP = Fn278(m, Hz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = qP
	if qP == 0 {
		W = d8
		X = b8
		goto f
	}
	bK = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bK
	if bK == 0 {
		W = d8
		X = b8
		goto f
	}
	HA = m.G5
	qQ = *(*int32)(unsafe.Add(a, uint32(HA)))
	if 1073741823 < qQ {
		goto ih
	}
	HB = m.G5
	*(*int32)(unsafe.Add(a, uint32(HB))) = qQ + 1
ih:
	HC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = HC
	HD = m.G33
	qR = *(*int32)(unsafe.Add(a, uint32(HD)))
	if 1073741823 < qR {
		goto ii
	}
	HE = m.G33
	*(*int32)(unsafe.Add(a, uint32(HE))) = qR + 1
ii:
	HF = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(bK)+24)) = HF
	HG = m.G33
	*(*int32)(unsafe.Add(a, uint32(bK)+20)) = HG
	HH = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(bK)+28)) = HH
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = d9
	HI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	qS = Fn432(m, bK, HI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = qS
	if qS == d9 {
		P = d8
		Q = d9
		goto d
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+504))
	qT = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < qT {
		goto dd
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = qU
	if qU != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
dd:
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = qV
	qW = *(*int32)(unsafe.Add(a, uint32(b)+508))
	qX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < qX {
		goto de
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = qY
	if qY != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	HJ = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[49])))
	HL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hu = Fn432(m, HK, HL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hu
	if hu != 0 {
		goto ij
	}
	hv = 0
	uE = hv
	uF = qW
	uG = hv
	uH = 634
	uI = hv
	uJ = qV
	goto cf
h2:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+504))
	qt = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < qt {
		goto df
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = qu
	if qu != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	ho = *(*int32)(unsafe.Add(a, uint32(b)+500))
	qv = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < qv {
		goto dg
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = qw
	if qw != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+508))
	qx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < qx {
		goto dh
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = qy
	if qy != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	qz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < qz {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = qz + 1
ik:
	qA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qA {
		goto di
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = qB
	if qB != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
di:
	Ha = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Hc = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[50])))
	a7 = Fn483(m, Hb, Hc, 16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = a7
	qC = 630
	if a7 == 0 {
		tQ = qC
		tR = 0
		goto c8
	}
	Hd = m.G26
	if a7 == Hd {
		goto dj
	}
	He = m.G14
	if a7 == He {
		goto dj
	}
	Hf = m.G5
	if a7 != Hf {
		goto il
	}
dj:
	Hg = m.G26
	d7 = a7
	qF = base.B2i32(a7 != Hg)
im:
	qG = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < qG {
		goto dk
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = qH
	if qH != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
dk:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hp
	if qF == hp {
		goto in
	}
	aN = 0
	R = i
	ae = aN
	af = aN
	S = i
	ag = hp
	ah = aN
	ai = aN
	aj = aN
	ak = aN
	al = aN
	am = aN
	an = aN
	goto i
il:
	qD = 0
	qE = m.Env.PyObject_IsTrue(m, a7)
	a = m.M
	if !(qD <= qE) {
		bJ = 0
		tS = bJ
		tT = bJ
		tU = qC
		tV = bJ
		tW = bJ
		tX = bJ
		tY = bJ
		tZ = bJ
		t0 = qD
		goto c7
	}
	Hh = *(*int32)(unsafe.Add(a, uint32(b)+508))
	d7 = Hh
	qF = base.B2i32(qE == 0)
	goto im
in:
	hq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Hi = m.G33
	if hq != Hi {
		goto io
	}
	qI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < qI {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = qI + 1
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = i
	ef = i
	goto da
io:
	Hj = m.G27
	if hq != Hj {
		goto iq
	}
	Hk = m.G27
	Hl = *(*int32)(unsafe.Add(a, uint32(Hk)+44))
	Hm = m.T0[Hl].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	cK = Hm
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cK
	if cK != 0 {
		ef = cK
		goto da
	}
	goto c9
iq:
	Hn = m.G25
	if hq == Hn {
		Ho = m.G25
		Hp = *(*int32)(unsafe.Add(a, uint32(Ho)+44))
		Hq = m.T0[Hp].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		cK = Hq
		goto dl
	}
	Hr = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[31])))
	Ht = m.Env.PyObject_Format(m, i, Hs)
	a = m.M
	cK = Ht
	goto dl
ig:
	HM = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[51])))
	hw = Fn259(m, HN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hw
	q2 = 635
	if hw == 0 {
		W = q2
		X = b8
		goto f
	}
	q3 = 0
	q4 = Fn440(m, d, hw)
	a = m.M
	if q4 < q3 {
		P = q2
		Q = q3
		goto d
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b)+508))
	q5 = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < q5 {
		goto dm
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = q6
	if q6 != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
dm:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cL
	if q4 == cL {
		goto ir
	}
	HO = m.G1
	HP = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[52])))
	hy = Fn259(m, HP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hy
	ea = 636
	if hy == 0 {
		t = ea
		u = cL
		goto b
	}
	q7 = Fn484(m, f, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = q7
	if q7 == 0 {
		t = ea
		u = cL
		goto b
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b)+508))
	q8 = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < q8 {
		goto dn
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = q9
	if q9 != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
dn:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hA
	HQ = *(*int32)(unsafe.Add(a, uint32(b)+504))
	ra = Fn473(m, HQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ra
	if ra == hA {
		t = ea
		u = hA
		goto b
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)+504))
	rb = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < rb {
		goto do
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = rc
	if rc != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
do:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hC
	HR = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[40])))
	HT = *(*int32)(unsafe.Add(a, uint32(b)+508))
	rd = m.Env.PyUnicode_Join(m, HS, HT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = rd
	if rd == hC {
		P = ea
		Q = hC
		goto d
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b)+508))
	re = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < re {
		goto dp
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = rf
	if rf != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
dp:
	rg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = rg
	HU = *(*int32)(unsafe.Add(a, uint32(b)+504))
	rh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rh {
		goto dq
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ri
	if ri != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	ij = HU
	ik = rg
dr:
	ts = ij
	tt = ik
	tu = 0
is:
	ba = 0
	tv = ts
	tw = tt
	tx = ba
	ty = ba
	tz = tu
	tA = ba
	tB = ba
	tC = ba
	tD = ba
	tE = ba
	tF = ba
it:
	R = tv
	ae = tw
	af = tx
	S = e
	ag = ty
	ah = tz
	ai = tA
	aj = tB
	ak = tC
	al = tD
	am = tE
	an = tF
	goto i
ij:
	qZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qZ {
		goto ds
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q0
	if q0 != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ds:
	q1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = q1
	bs = hu
	bt = q1
	bu = qW
	goto l
dt:
	aQ = 0
	v = c
	w = at
	x = d
	y = aQ
	z = f
	A = at
	j = aQ
	B = tH
	C = h
	D = aQ
	E = aQ
	F = tI
	G = aQ
	H = aQ
	I = aQ
	J = aQ
	K = aQ
	goto c
u:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = au
	R = cU
	ae = at
	af = au
	S = at
	ag = au
	ah = au
	ai = au
	aj = au
	ak = au
	al = au
	am = au
	an = au
	goto i
du:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cU = tG
	goto u
ir:
	HV = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[53])))
	hE = Fn259(m, HW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hE
	rj = 638
	if hE == 0 {
		t = rj
		u = cL
		goto b
	}
	rk = 0
	rl = Fn440(m, d, hE)
	a = m.M
	if rl < rk {
		P = rj
		Q = rk
		goto d
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+504))
	rm = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < rm {
		goto dv
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = rn
	if rn != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
dv:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cM
	if rl == cM {
		goto iu
	}
	HX = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[54])))
	hG = Fn259(m, HY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hG
	aO = 639
	if hG == 0 {
		t = aO
		u = cM
		goto b
	}
	HZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ro = Fn432(m, hG, HZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ro
	if ro == 0 {
		t = aO
		u = cM
		goto b
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)+504))
	rp = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < rp {
		goto dw
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = rq
	if rq != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	rr = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	H0 = m.G13
	if rr == H0 {
		goto iv
	}
	H1 = m.G11
	if rr != H1 {
		goto iw
	}
	rs = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if rs != 2 {
		cN = rs
		goto dx
	}
	rt = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(rt)))
	ru = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < ru {
		rv = rt
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(hI))) = ru + 1
	H2 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	rv = H2
ix:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(rv)+4))
	rw = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < rw {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(hJ))) = rw + 1
iy:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hJ
dy:
	hN = *(*int32)(unsafe.Add(a, uint32(b)+508))
	rC = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < rC {
		goto dz
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = rD
	if rD != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
ax:
	Ie = *(*int32)(unsafe.Add(a, uint32(b)+504))
	rN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = rN
	If = *(*int32)(unsafe.Add(a, uint32(b)+500))
	rO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rO {
		goto dA
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = rP
	if rP != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 0
	ts = If
	tt = rN
	tu = Ie
	goto is
o:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = a9
	ij = bL
	ik = a9
	goto dr
v:
	bL = cT
	a9 = 0
	goto o
dB:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cT = tr
	goto v
dC:
	if td == 0 {
		goto iz
	}
	te = m.G1
	tf = te + 904488
	tg = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[55])))
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	if th < 1073741824 {
		tm = tg
		tn = tf
		to = th
		goto dD
	}
	ii = tf
dE:
	ee = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ee
	tp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < tp {
		cT = ee
		goto v
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = tq
	if tq != 0 {
		cT = ee
		goto v
	}
	tr = ee
	goto dB
dF:
	if sZ == 0 {
		goto iA
	}
	s0 = m.G1
	s1 = s0 + 904504
	s2 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[56])))
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	if s3 < 1073741824 {
		s8 = s2
		s9 = s1
		ta = s3
		goto dG
	}
	ih = s1
dH:
	ed = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ed
	tb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < tb {
		cT = ed
		goto v
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = tc
	if tc != 0 {
		cT = ed
		goto v
	}
	tr = ed
	goto dB
iB:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = rH
	sX = m.G1
	if hR != 0 {
		goto iC
	}
	sY = 29040
iD:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = sX + sY
	IR = m.G34
	IS = *(*int32)(unsafe.Add(a, uint32(IR)))
	IT = m.Env.PyErr_Format(m, IS, sX+55209, b+368)
	a = m.M
	N = aO
	O = hS
	goto e
iu:
	Ig = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[57])))
	hT = Fn259(m, Ih)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hT
	rQ = 640
	if hT == 0 {
		t = rQ
		u = cM
		goto b
	}
	rR = 0
	rS = Fn440(m, d, hT)
	a = m.M
	if rS < rR {
		P = rQ
		Q = rR
		goto d
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)+508))
	rT = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < rT {
		goto dI
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = rU
	if rU != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
dI:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cO
	if rS == cO {
		goto iE
	}
	Ii = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[58])))
	hV = Fn259(m, Ij)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hV
	rV = 641
	if hV == 0 {
		t = rV
		u = cO
		goto b
	}
	Ik = *(*int32)(unsafe.Add(a, uint32(f)+8))
	rW = Fn432(m, hV, Ik)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = rW
	if rW == 0 {
		bS = rV
		bT = cO
		goto n
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+508))
	rX = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < rX {
		goto dJ
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = rY
	if rY != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
dJ:
	rZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = rZ
	Il = *(*int32)(unsafe.Add(a, uint32(b)+500))
	r0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r0 {
		goto dK
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r1
	if r1 != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 0
	ij = Il
	ik = rZ
	goto dr
iw:
	V = m.Env.PyObject_GetIter(m, a8)
	a = m.M
	if V == 0 {
		uh = aO
		goto cv
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b)+508))
	rE = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < rE {
		goto dL
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = rF
	if rF != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
dL:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hP
	Ia = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(Ia)+112))
	hR = m.T0[hQ].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hR
	if hR == hP {
		rH = hP
		goto iF
	}
	rG = m.T0[hQ].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = rG
	if rG != 0 {
		goto iG
	}
	rH = 1
iF:
	rI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < rI {
		goto dM
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = rJ
	if rJ != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
dM:
	hS = 0
	Ib = Fn281(m)
	a = m.M
	if Ib == hS {
		goto iB
	}
	N = aO
	O = hS
	goto e
iH:
	hL = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hL
	rA = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < rA {
		goto iI
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = rA + 1
iI:
	hM = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hM
	rB = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < rB {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(hM))) = rB + 1
	goto dy
dx:
	if cN < 3 {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 2
	H3 = m.G1
	H4 = m.G34
	H5 = *(*int32)(unsafe.Add(a, uint32(H4)))
	H6 = m.Env.PyErr_Format(m, H5, H3+106128, b+336)
	a = m.M
	N = aO
	O = 0
	goto e
iv:
	rx = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if rx == 2 {
		goto iH
	}
	cN = rx
	goto dx
iJ:
	hK = 0
	if cN < hK {
		N = aO
		O = hK
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cN
	ry = m.G1
	if cN == 1 {
		goto iK
	}
	rz = 29040
iL:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ry + rz
	H7 = m.G34
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)))
	H9 = m.Env.PyErr_Format(m, H8, ry+55209, b+352)
	a = m.M
	N = aO
	O = hK
	goto e
iK:
	rz = 106664
	goto iL
iG:
	rK = 0
	Ic = m.T0[hQ].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	Id = Fn409(m, Ic, 2)
	a = m.M
	if !(rK <= Id) {
		ch = V
		ci = aO
		cj = rK
		goto p
	}
	rL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < rL {
		goto ax
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = rM
	if rM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto ax
iE:
	Im = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[59])))
	hX = Fn259(m, In)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hX
	r2 = 642
	if hX == 0 {
		t = r2
		u = cO
		goto b
	}
	r3 = 0
	r4 = Fn440(m, d, hX)
	a = m.M
	if r4 < r3 {
		P = r2
		Q = r3
		goto d
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b)+500))
	r5 = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < r5 {
		goto dN
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = r6
	if r6 != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
dN:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cP
	if r4 == cP {
		goto iM
	}
	Io = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[60])))
	hZ = Fn259(m, Ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hZ
	r7 = 643
	if hZ == 0 {
		t = r7
		u = cP
		goto b
	}
	Iq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r8 = Fn432(m, hZ, Iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = r8
	if r8 == 0 {
		bS = r7
		bT = cP
		goto n
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+500))
	r9 = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < r9 {
		goto dO
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = sa
	if sa != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
dO:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eb
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	sb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < sb {
		bL = h1
		a9 = eb
		goto o
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = sc
	if sc != 0 {
		bL = h1
		a9 = eb
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bL = h1
	a9 = eb
	goto o
iM:
	Ir = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[61])))
	h2 = Fn259(m, Is)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = h2
	sd = 644
	if h2 == 0 {
		t = sd
		u = cP
		goto b
	}
	se = 0
	sf = Fn440(m, d, h2)
	a = m.M
	if sf < se {
		P = sd
		Q = se
		goto d
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	sg = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < sg {
		goto dP
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = sh
	if sh != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
dP:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cQ
	if sf == cQ {
		goto iN
	}
	It = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[62])))
	h4 = Fn259(m, Iu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = h4
	si = 645
	if h4 == 0 {
		t = si
		u = cQ
		goto b
	}
	Iv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	sj = Fn432(m, h4, Iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = sj
	if sj == 0 {
		bS = si
		bT = cQ
		goto n
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	sk = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < sk {
		goto dQ
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = sl
	if sl != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
dQ:
	sm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = sm
	at = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = sm
	sn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < sn {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = sn + 1
iO:
	so = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < so {
		goto dR
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = sp
	if sp != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
dR:
	sq = *(*int32)(unsafe.Add(a, uint32(at)+4))
	Iw = *(*int32)(unsafe.Add(a, uint32(sq)+84))
	if -1 < Iw {
		goto iP
	}
	Ix = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[63])))
	ss = *(*int32)(unsafe.Add(a, uint32(sq)+72))
	if ss == 0 {
		goto iQ
	}
	Iy = m.T0[ss].(func(*base.Module, int32, int32) int32)(m, at, sr)
	a = m.M
	b9 = Iy
iR:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = b9
	if b9 != 0 {
		goto iS
	}
	tH = 648
	tI = 0
	goto dt
iN:
	IA = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[64])))
	h6 = Fn259(m, IB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = h6
	sx = 651
	if h6 == 0 {
		t = sx
		u = cQ
		goto b
	}
	sy = 0
	sz = Fn440(m, d, h6)
	a = m.M
	if sz < sy {
		P = sx
		Q = sy
		goto d
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+500))
	sA = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < sA {
		goto dS
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = sB
	if sB != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
dS:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cS
	if sz == cS {
		goto iT
	}
	IC = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[65])))
	h8 = Fn259(m, ID)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = h8
	sC = 652
	if h8 == 0 {
		t = sC
		u = cS
		goto b
	}
	IE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	sD = Fn432(m, h8, IE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = sD
	if sD == 0 {
		bS = sC
		bT = cS
		goto n
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+500))
	sE = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < sE {
		goto dT
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = sF
	if sF != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
dT:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ec
	ia = *(*int32)(unsafe.Add(a, uint32(b)+508))
	sG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < sG {
		bL = ia
		a9 = ec
		goto o
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = sH
	if sH != 0 {
		bL = ia
		a9 = ec
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bL = ia
	a9 = ec
	goto o
iP:
	cR = m.Env.PyObject_Repr(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cR
	if cR != 0 {
		goto iU
	}
	tH = 650
	tI = 0
	goto dt
iQ:
	Iz = m.Env.PyObject_GetAttr(m, at, sr)
	a = m.M
	b9 = Iz
	goto iR
iS:
	st = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < st {
		cU = b9
		goto u
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = su
	if su != 0 {
		cU = b9
		goto u
	}
	tG = b9
	goto du
iU:
	sv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < sv {
		cU = cR
		goto u
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = sw
	if sw == 0 {
		tG = cR
		goto du
	}
	cU = cR
	goto u
iT:
	IF = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[66])))
	ib = Fn259(m, IG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ib
	sI = 653
	if ib == 0 {
		t = sI
		u = cS
		goto b
	}
	sJ = 0
	sK = Fn440(m, d, ib)
	a = m.M
	if sK < sJ {
		P = sI
		Q = sJ
		goto d
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b)+508))
	sL = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < sL {
		goto dU
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = sM
	if sM != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
dU:
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = id
	if sK == id {
		goto iV
	}
	IH = m.G26
	if e == IH {
		goto dV
	}
	II = m.G14
	if e == II {
		goto dV
	}
	IJ = m.G5
	if e != IJ {
		goto iW
	}
dV:
	IK = m.G26
	td = base.B2i32(e == IK)
	goto dC
iV:
	IL = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[67])))
	ie = Fn259(m, IM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ie
	sP = 655
	if ie == 0 {
		t = sP
		u = id
		goto b
	}
	sQ = 0
	sR = Fn440(m, d, ie)
	a = m.M
	if sR < sQ {
		P = sP
		Q = sQ
		goto d
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+508))
	sS = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < sS {
		goto dW
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = sT
	if sT != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
dW:
	sU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = sU
	if sR != 0 {
		goto iX
	}
	aP = 0
	tv = c
	tw = aP
	tx = aP
	ty = sU
	tz = aP
	tA = aP
	tB = aP
	tC = aP
	tD = aP
	tE = aP
	tF = aP
	goto it
iW:
	sN = 0
	sO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if sN <= sO {
		td = sO
		goto dC
	}
	N = 654
	O = sN
	goto e
iX:
	IN = m.G26
	if e == IN {
		goto dX
	}
	IO = m.G14
	if e == IO {
		goto dX
	}
	IP = m.G5
	if e != IP {
		goto iY
	}
dX:
	IQ = m.G26
	sZ = base.B2i32(e == IQ)
	goto dF
iY:
	sV = 0
	sW = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if sV <= sW {
		sZ = sW
		goto dF
	}
	N = 656
	O = sV
	goto e
iC:
	sY = 106664
	goto iD
dG:
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta + 1
	ih = s9
	goto dH
iA:
	s4 = m.G1
	s5 = s4 + 905704
	s6 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[68])))
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	if 1073741823 < s7 {
		ih = s5
		goto dH
	}
	s8 = s6
	s9 = s5
	ta = s7
	goto dG
dD:
	*(*int32)(unsafe.Add(a, uint32(tm))) = to + 1
	ii = tn
	goto dE
iz:
	ti = m.G1
	tj = ti + 905732
	tk = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[69])))
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	if 1073741823 < tl {
		ii = tj
		goto dE
	}
	tm = tk
	tn = tj
	to = tl
	goto dD
hf:
	t5 = 106664
	goto hg
hd:
	ua = 106664
	goto he
G:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cX
	if cX != 0 {
		goto fE
	}
	q = 0
	r = av
	s = 593
	goto a
iZ:
	u3 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if u1 != 0 {
		goto i0
	}
	iG = u3
i1:
	u4 = base.I32_div_s(iG, int32(2))
	Jn = m.Env.PyLong_FromLong(m, u4-base.B2i32(iG < u4<<1))
	a = m.M
	cX = Jn
	goto G
fB:
	Jm = m.Env.PyNumber_FloorDivide(m, aw, uZ)
	a = m.M
	cX = Jm
	goto G
fC:
	u1 = iF & 2
	u2 = int32(uint32(iF) >> 3)
	if u2 == 1 {
		goto iZ
	}
	if u2 != 2 {
		goto i2
	}
	Oc = int64(*(*uint32)(unsafe.Add(a, uint32(aw)+16)))
	Od = int64(*(*uint32)(unsafe.Add(a, uint32(aw)+12)))
	C5 = Oc<<30 | Od
	if u1 != 0 {
		goto i3
	}
	kP = C5
i4:
	C6 = base.I64_div_s(kP, int64(2))
	Jh = m.Env.PyLong_FromLongLong(m, C6-base.I64_extend_i32_u(base.B2i32(kP < C6<<1)))
	a = m.M
	cX = Jh
	goto G
i2:
	Ji = m.G27
	Jj = *(*int32)(unsafe.Add(a, uint32(Ji)+48))
	Jk = *(*int32)(unsafe.Add(a, uint32(Jj)+116))
	Jl = m.T0[Jk].(func(*base.Module, int32, int32) int32)(m, aw, uZ)
	a = m.M
	cX = Jl
	goto G
i3:
	kP = 0 - C5
	goto i4
i0:
	iG = 0 - u3
	goto i1
gB:
	JI = m.G1
	JJ = *(*int32)(unsafe.Add(a, uint32(JI)+uint32(_consts[70])))
	iP = Fn259(m, JJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = iP
	vp = 600
	if iP == 0 {
		bS = vp
		bT = iK
		goto n
	}
	vq = 0
	vr = Fn440(m, d, iP)
	a = m.M
	if vr < vq {
		P = vp
		Q = vq
		goto d
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+500))
	vs = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < vs {
		goto dY
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = vt
	if vt != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
dY:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = c1
	if vr == c1 {
		goto i5
	}
	vu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = vu
	az = 601
	JK = m.G1
	JL = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[12])))
	aS = Fn259(m, JL)
	a = m.M
	if aS == vu {
		bS = az
		bT = c1
		goto n
	}
	JM = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	JO = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[37])))
	vv = Fn485(m, JN, JO, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = vv
	if vv != 0 {
		goto i6
	}
	y9 = aS
	za = az
	zb = c1
	goto bH
gC:
	vh = m.Env.PyErr_Occurred(m)
	a = m.M
	if vh == 0 {
		goto i7
	}
	Jv = m.G20
	Jw = *(*int32)(unsafe.Add(a, uint32(Jv)))
	Jx = m.Env.PyErr_GivenExceptionMatches(m, vh, Jw)
	a = m.M
	if Jx == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
i7:
	vi = Fn278(m, iL)
	a = m.M
	if vi == 0 {
		goto br
	}
	ax = vi
	goto b7
am:
	q = iM
	r = 0
	s = 596
	goto a
gy:
	u7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if u7 == 0 {
		goto dZ
	}
	Jq = m.G20
	Jr = *(*int32)(unsafe.Add(a, uint32(Jq)))
	Js = m.Env.PyErr_GivenExceptionMatches(m, u7, Jr)
	a = m.M
	if Js != 0 {
		goto i8
	}
	u8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = u8
	iM = u8
	goto am
dZ:
	iI = Fn278(m, iH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = iI
	if iI != 0 {
		u9 = iI
		goto gA
	}
	iM = 0
	goto am
i8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dZ
H:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = c0
	if c0 != 0 {
		goto bw
	}
	q = 0
	r = ax
	s = 597
	goto a
i9:
	vn = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if vl != 0 {
		goto ja
	}
	iO = vn
jb:
	vo = base.I32_div_s(iO, int32(2))
	JH = m.Env.PyLong_FromLong(m, vo-base.B2i32(iO < vo<<1))
	a = m.M
	c0 = JH
	goto H
gD:
	JG = m.Env.PyNumber_FloorDivide(m, ay, vj)
	a = m.M
	c0 = JG
	goto H
gE:
	vl = iN & 2
	vm = int32(uint32(iN) >> 3)
	if vm == 1 {
		goto i9
	}
	if vm != 2 {
		goto jc
	}
	Oe = int64(*(*uint32)(unsafe.Add(a, uint32(ay)+16)))
	Of = int64(*(*uint32)(unsafe.Add(a, uint32(ay)+12)))
	C7 = Oe<<30 | Of
	if vl != 0 {
		goto jd
	}
	kQ = C7
je:
	C8 = base.I64_div_s(kQ, int64(2))
	JB = m.Env.PyLong_FromLongLong(m, C8-base.I64_extend_i32_u(base.B2i32(kQ < C8<<1)))
	a = m.M
	c0 = JB
	goto H
jc:
	JC = m.G27
	JD = *(*int32)(unsafe.Add(a, uint32(JC)+48))
	JE = *(*int32)(unsafe.Add(a, uint32(JD)+116))
	JF = m.T0[JE].(func(*base.Module, int32, int32) int32)(m, ay, vj)
	a = m.M
	c0 = JF
	goto H
jd:
	kQ = 0 - C7
	goto je
ja:
	iO = 0 - vn
	goto jb
i5:
	Kq = m.G1
	Kr = *(*int32)(unsafe.Add(a, uint32(Kq)+uint32(_consts[71])))
	i6 = Fn259(m, Kr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = i6
	wo = 604
	if i6 == 0 {
		bS = wo
		bT = c1
		goto n
	}
	wp = 0
	wq = Fn440(m, d, i6)
	a = m.M
	if wq < wp {
		P = wo
		Q = wp
		goto d
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	wr = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < wr {
		goto d0
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = ws
	if ws != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
d0:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = er
	if wq == er {
		goto jf
	}
	wt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = wt
	aB = 605
	Ks = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[12])))
	aU = Fn259(m, Kt)
	a = m.M
	if aU == wt {
		jJ = aB
		jK = er
		goto al
	}
	Ku = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Kw = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[37])))
	wu = Fn485(m, Kv, Kw, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = wu
	if wu != 0 {
		goto jg
	}
	ch = aU
	ci = aB
	cj = er
	goto p
i6:
	JP = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	JQ = m.G32
	if JP == JQ {
		goto jh
	}
	vA = b + 484
	c2 = aS
	vB = -2147483646
ji:
	JR = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = JR
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = h
	JS = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = JS
	vC = 0
	JT = Fn261(m, c2, vA, vB, vC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = JT
	JU = *(*int32)(unsafe.Add(a, uint32(b)+504))
	Fn236(m, JU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = vC
	iT = *(*int32)(unsafe.Add(a, uint32(b)+508))
	vD = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < vD {
		goto d1
	}
	vE = vD + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = vE
	if vE != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	vF = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < vF {
		goto d2
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = vG
	if vG != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
d2:
	eo = 0
	aT = *(*int32)(unsafe.Add(a, uint32(b)+500))
	if aT == eo {
		aE = eo
		aF = az
		goto h
	}
	vH = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	JV = m.G13
	if vH == JV {
		goto jj
	}
	JW = m.G11
	if vH != JW {
		goto jk
	}
	vI = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if vI != 2 {
		c3 = vI
		goto d3
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	iU = *(*int32)(unsafe.Add(a, uint32(vJ)))
	vK = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < vK {
		vL = vJ
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(iU))) = vK + 1
	JX = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	vL = JX
jl:
	iV = *(*int32)(unsafe.Add(a, uint32(vL)+4))
	vM = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < vM {
		goto jm
	}
	*(*int32)(unsafe.Add(a, uint32(iV))) = vM + 1
jm:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = iV
	c4 = iU
d4:
	iY = *(*int32)(unsafe.Add(a, uint32(b)+500))
	vS = *(*int32)(unsafe.Add(a, uint32(iY)))
	if vS <= 1073741823 {
		goto jn
	}
	c5 = b + 500
	aA = c4
I:
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	wc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < wc {
		goto d5
	}
	wd = wc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = wd
	if wd != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d5:
	n = *(*int32)(unsafe.Add(a, uint32(b)+508))
	we = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < we {
		goto d6
	}
	wf = we + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = wf
	if wf != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d6:
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = i5
	Ke = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Kg = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[14])))
	bc = Fn483(m, Kf, Kg, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bc
	if bc == i5 {
		y0 = i5
		goto bJ
	}
	Kh = m.G26
	if bc == Kh {
		goto d7
	}
	Ki = m.G14
	if bc == Ki {
		goto d7
	}
	Kj = m.G5
	if bc != Kj {
		goto jo
	}
d7:
	Kk = m.G26
	eq = bc
	wi = base.B2i32(bc != Kk)
jp:
	wj = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < wj {
		goto d8
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = wk
	if wk != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
d8:
	wl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = wl
	if wi != 0 {
		goto bK
	}
	Km = m.G26
	if n == Km {
		goto d9
	}
	Kn = m.G14
	if n == Kn {
		goto d9
	}
	Ko = m.G5
	if n != Ko {
		goto jq
	}
d9:
	Kp = m.G26
	yT = base.B2i32(n == Kp)
	goto bM
jh:
	iR = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	vw = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < vw {
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(iR))) = vw + 1
jr:
	vx = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < vx {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(iS))) = vx + 1
js:
	vy = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < vy {
		goto ea
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = vz
	if vz != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ea:
	vA = b + 480
	c2 = iS
	vB = 3
	goto ji
eb:
	m.Env.X_Py_Dealloc(m, wb)
	a = m.M
	c5 = v9
	aA = wa
	goto I
jn:
	v7 = vS + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = v7
	v8 = b + 500
	if v7 != 0 {
		c5 = v8
		aA = c4
		goto I
	}
	v9 = v8
	wa = c4
	wb = iY
	goto eb
jk:
	vT = m.Env.PyObject_GetIter(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = vT
	if vT == 0 {
		aE = eo
		aF = az
		goto h
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+500))
	vU = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < vU {
		goto ec
	}
	vV = vU + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = vV
	if vV != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
ec:
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = i0
	vW = *(*int32)(unsafe.Add(a, uint32(b)+504))
	J5 = *(*int32)(unsafe.Add(a, uint32(vW)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(J5)+112))
	bb = m.T0[i1].(func(*base.Module, int32) int32)(m, vW)
	a = m.M
	if bb == i0 {
		vY = i0
		goto jt
	}
	J6 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	vX = m.T0[i1].(func(*base.Module, int32) int32)(m, J6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = vX
	if vX != 0 {
		goto ju
	}
	vY = 1
jt:
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	vZ = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < vZ {
		goto ed
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = v0
	if v0 != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
ed:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = i3
	J7 = Fn281(m)
	a = m.M
	if J7 != 0 {
		ku = i3
		kv = bb
		kw = az
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = vY
	v1 = m.G1
	if bb != 0 {
		goto jv
	}
	v2 = 29040
jw:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = v1 + v2
	J8 = m.G34
	J9 = *(*int32)(unsafe.Add(a, uint32(J8)))
	Ka = m.Env.PyErr_Format(m, J9, v1+55209, b+176)
	a = m.M
	q = i3
	r = bb
	s = az
	goto a
jx:
	ep = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	vQ = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < vQ {
		goto jy
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = vQ + 1
jy:
	iX = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = iX
	vR = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < vR {
		c4 = ep
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(iX))) = vR + 1
	c4 = ep
	goto d4
d3:
	if c3 < 3 {
		goto jz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	JY = m.G1
	JZ = m.G34
	J0 = *(*int32)(unsafe.Add(a, uint32(JZ)))
	J1 = m.Env.PyErr_Format(m, J0, JY+106128, b+144)
	a = m.M
	q = eo
	r = 0
	s = az
	goto a
jj:
	vN = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if vN == 2 {
		goto jx
	}
	c3 = vN
	goto d3
jz:
	iW = 0
	if c3 < iW {
		aE = iW
		aF = az
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c3
	vO = m.G1
	if c3 == 1 {
		goto jA
	}
	vP = 29040
jB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = vO + vP
	J2 = m.G34
	J3 = *(*int32)(unsafe.Add(a, uint32(J2)))
	J4 = m.Env.PyErr_Format(m, J3, vO+55209, b+160)
	a = m.M
	q = iW
	r = 0
	s = az
	goto a
jA:
	vP = 106664
	goto jB
ju:
	v3 = 0
	Kb = *(*int32)(unsafe.Add(a, uint32(b)+504))
	Kc = m.T0[i1].(func(*base.Module, int32) int32)(m, Kb)
	a = m.M
	Kd = Fn409(m, Kc, 2)
	a = m.M
	if Kd < v3 {
		ce = bb
		cf = az
		cg = v3
		goto q
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	v4 = *(*int32)(unsafe.Add(a, uint32(i4)))
	if v4 <= 1073741823 {
		goto jC
	}
	c5 = b + 504
	aA = bb
	goto I
jv:
	v2 = 106664
	goto jw
jC:
	v5 = v4 + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = v5
	v6 = b + 504
	if v5 == 0 {
		v9 = v6
		wa = bb
		wb = i4
		goto eb
	}
	c5 = v6
	aA = bb
	goto I
jo:
	wg = 0
	wh = m.Env.PyObject_IsTrue(m, bc)
	a = m.M
	if wh < wg {
		y0 = wg
		goto bJ
	}
	Kl = *(*int32)(unsafe.Add(a, uint32(b)+500))
	eq = Kl
	wi = base.B2i32(wh == 0)
	goto jp
jq:
	wm = 0
	wn = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if wm <= wn {
		yT = wn
		goto bM
	}
	bP = 0
	y1 = bP
	y2 = bP
	y3 = bP
	y4 = bP
	y5 = bP
	y6 = bP
	y7 = bP
	y8 = wm
	goto bI
jf:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = jn
	aW = 611
	K8 = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(K8)+uint32(_consts[12])))
	bf = Fn259(m, K9)
	a = m.M
	if bf == jn {
		jJ = aW
		jK = jn
		goto al
	}
	La = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	Lb = m.G32
	if La == Lb {
		goto jD
	}
	xr = b + 484
	da = bf
	xs = -2147483646
jE:
	Lc = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = Lc
	Ld = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = Ld
	db = 0
	Le = Fn261(m, da, xr, xs, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = Le
	Lf = *(*int32)(unsafe.Add(a, uint32(b)+504))
	Fn236(m, Lf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = db
	xt = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < xt {
		goto ee
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = xu
	if xu != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
ee:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+508))
	if aX == 0 {
		eE = aW
		eF = db
		goto B
	}
	xv = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	Lg = m.G13
	if xv == Lg {
		goto jF
	}
	Lh = m.G11
	if xv != Lh {
		goto jG
	}
	xw = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if xw != 2 {
		dc = xw
		goto ef
	}
	xx = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(xx)))
	xy = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < xy {
		xz = xx
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(jq))) = xy + 1
	Li = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	xz = Li
jH:
	jr = *(*int32)(unsafe.Add(a, uint32(xz)+4))
	xA = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < xA {
		goto jI
	}
	*(*int32)(unsafe.Add(a, uint32(jr))) = xA + 1
jI:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = jr
	dd = jq
eg:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+508))
	xG = *(*int32)(unsafe.Add(a, uint32(ju)))
	if xG <= 1073741823 {
		goto jJ
	}
	de = b + 508
	df = dd
J:
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	x0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x0 {
		goto eh
	}
	x1 = x0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x1
	if x1 != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
eh:
	Lz = *(*int32)(unsafe.Add(a, uint32(b)+504))
	x2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x2 {
		goto ei
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x3
	if x3 != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ei:
	b0 = Lz
	br = 0
	b1 = df
	goto r
jg:
	Kx = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	Ky = m.G32
	if Kx == Ky {
		goto jK
	}
	wz = b + 484
	c6 = aU
	wA = -2147483646
jL:
	Kz = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = Kz
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = h
	KA = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = KA
	wB = 0
	KB = Fn261(m, c6, wz, wA, wB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = KB
	KC = *(*int32)(unsafe.Add(a, uint32(b)+500))
	Fn236(m, KC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = wB
	ja = *(*int32)(unsafe.Add(a, uint32(b)+504))
	wC = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < wC {
		goto ej
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = wD
	if wD != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	wE = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < wE {
		goto ek
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = wF
	if wF != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
ek:
	es = 0
	aV = *(*int32)(unsafe.Add(a, uint32(b)+508))
	if aV == es {
		aE = es
		aF = aB
		goto h
	}
	wG = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	KD = m.G13
	if wG == KD {
		goto jM
	}
	KE = m.G11
	if wG != KE {
		goto jN
	}
	wH = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if wH != 2 {
		c7 = wH
		goto el
	}
	wI = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	jb = *(*int32)(unsafe.Add(a, uint32(wI)))
	wJ = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < wJ {
		wK = wI
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(jb))) = wJ + 1
	KF = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	wK = KF
jO:
	jc = *(*int32)(unsafe.Add(a, uint32(wK)+4))
	wL = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < wL {
		goto jP
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = wL + 1
jP:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = jc
	c8 = jb
em:
	jf = *(*int32)(unsafe.Add(a, uint32(b)+508))
	wR = *(*int32)(unsafe.Add(a, uint32(jf)))
	if wR <= 1073741823 {
		goto jQ
	}
	c9 = b + 508
	Y = c8
K:
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	xb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < xb {
		goto en
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = xc
	if xc != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
en:
	g = *(*int32)(unsafe.Add(a, uint32(b)+504))
	xd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < xd {
		goto eo
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = xe
	if xe != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
eo:
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = jl
	KW = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	KY = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[14])))
	be = Fn483(m, KX, KY, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = be
	jm = 606
	if be == jl {
		eC = jm
		eD = jl
		goto C
	}
	KZ = m.G26
	if be == KZ {
		goto ep
	}
	K0 = m.G14
	if be == K0 {
		goto ep
	}
	K1 = m.G5
	if be != K1 {
		goto jR
	}
ep:
	K2 = m.G26
	ev = be
	xh = base.B2i32(be != K2)
jS:
	xi = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < xi {
		goto eq
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = xj
	if xj != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
eq:
	xk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = xk
	if xh != 0 {
		goto b3
	}
	K4 = m.G26
	if g == K4 {
		goto er
	}
	K5 = m.G14
	if g == K5 {
		goto er
	}
	K6 = m.G5
	if g != K6 {
		goto jT
	}
er:
	K7 = m.G26
	x5 = base.B2i32(g == K7)
	goto b5
jK:
	i8 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	wv = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < wv {
		goto jU
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = wv + 1
jU:
	ww = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < ww {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(i9))) = ww + 1
jV:
	wx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < wx {
		goto es
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = wy
	if wy != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
es:
	wz = b + 480
	c6 = i9
	wA = 3
	goto jL
et:
	m.Env.X_Py_Dealloc(m, xa)
	a = m.M
	c9 = w8
	Y = w9
	goto K
jQ:
	w6 = wR + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = w6
	w7 = b + 508
	if w6 != 0 {
		c9 = w7
		Y = c8
		goto K
	}
	w8 = w7
	w9 = c8
	xa = jf
	goto et
jN:
	wS = m.Env.PyObject_GetIter(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = wS
	if wS == 0 {
		aE = es
		aF = aB
		goto h
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b)+508))
	wT = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < wT {
		goto eu
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = wU
	if wU != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
eu:
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = jh
	wV = *(*int32)(unsafe.Add(a, uint32(b)+500))
	KN = *(*int32)(unsafe.Add(a, uint32(wV)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(KN)+112))
	bd = m.T0[ji].(func(*base.Module, int32) int32)(m, wV)
	a = m.M
	if bd == jh {
		wX = jh
		goto jW
	}
	KO = *(*int32)(unsafe.Add(a, uint32(b)+500))
	wW = m.T0[ji].(func(*base.Module, int32) int32)(m, KO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = wW
	if wW != 0 {
		goto jX
	}
	wX = 1
jW:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+500))
	wY = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < wY {
		goto ev
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = wZ
	if wZ != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
ev:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eu
	KP = Fn281(m)
	a = m.M
	if KP == eu {
		goto jY
	}
	yP = bd
	yQ = aB
	yR = eu
	goto bO
jZ:
	et = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	wP = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < wP {
		goto j0
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = wP + 1
j0:
	je = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = je
	wQ = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < wQ {
		c8 = et
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(je))) = wQ + 1
	c8 = et
	goto em
el:
	if c7 < 3 {
		goto j1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	KG = m.G1
	KH = m.G34
	KI = *(*int32)(unsafe.Add(a, uint32(KH)))
	KJ = m.Env.PyErr_Format(m, KI, KG+106128, b+96)
	a = m.M
	q = es
	r = 0
	s = aB
	goto a
jM:
	wM = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if wM == 2 {
		goto jZ
	}
	c7 = wM
	goto el
j1:
	jd = 0
	if c7 < jd {
		eE = aB
		eF = jd
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c7
	wN = m.G1
	if c7 == 1 {
		goto j2
	}
	wO = 29040
j3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = wN + wO
	KK = m.G34
	KL = *(*int32)(unsafe.Add(a, uint32(KK)))
	KM = m.Env.PyErr_Format(m, KL, wN+55209, b+112)
	a = m.M
	bh = aB
	bi = jd
	goto k
j2:
	wO = 106664
	goto j3
jY:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = wX
	w4 = m.G1
	if bd != 0 {
		goto j4
	}
	w5 = 29040
j5:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w4 + w5
	KT = m.G34
	KU = *(*int32)(unsafe.Add(a, uint32(KT)))
	KV = m.Env.PyErr_Format(m, KU, w4+55209, b+128)
	a = m.M
	yM = bd
	yN = aB
	yO = eu
	goto bP
jX:
	w0 = 0
	KQ = *(*int32)(unsafe.Add(a, uint32(b)+500))
	KR = m.T0[ji].(func(*base.Module, int32) int32)(m, KQ)
	a = m.M
	KS = Fn409(m, KR, 2)
	a = m.M
	if KS < w0 {
		ce = bd
		cf = aB
		cg = w0
		goto q
	}
	jk = *(*int32)(unsafe.Add(a, uint32(b)+500))
	w1 = *(*int32)(unsafe.Add(a, uint32(jk)))
	if !(w1 <= 1073741823) {
		c9 = b + 500
		Y = bd
		goto K
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = w2
	w3 = b + 500
	if w2 == 0 {
		w8 = w3
		w9 = bd
		xa = jk
		goto et
	}
	c9 = w3
	Y = bd
	goto K
j4:
	w5 = 106664
	goto j5
jR:
	xf = 0
	xg = m.Env.PyObject_IsTrue(m, be)
	a = m.M
	if xg < xf {
		eC = jm
		eD = xf
		goto C
	}
	K3 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	ev = K3
	xh = base.B2i32(xg == 0)
	goto jS
jT:
	xl = 0
	xm = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if xl <= xm {
		x5 = xm
		goto b5
	}
	yt = jm
	yu = xl
	goto bS
jD:
	jo = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	xn = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < xn {
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(jo))) = xn + 1
j6:
	xo = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < xo {
		goto j7
	}
	*(*int32)(unsafe.Add(a, uint32(jp))) = xo + 1
j7:
	xp = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < xp {
		goto ew
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = xq
	if xq != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ew:
	xr = b + 480
	da = jp
	xs = 3
	goto jE
ex:
	m.Env.X_Py_Dealloc(m, xZ)
	a = m.M
	de = xX
	df = xY
	goto J
jJ:
	xV = xG + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = xV
	xW = b + 508
	if xV != 0 {
		de = xW
		df = dd
		goto J
	}
	xX = xW
	xY = dd
	xZ = ju
	goto ex
jG:
	xH = m.Env.PyObject_GetIter(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = xH
	if xH == 0 {
		eE = aW
		eF = db
		goto B
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b)+508))
	xI = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < xI {
		goto ey
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = xJ
	if xJ != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
ey:
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = jw
	xK = *(*int32)(unsafe.Add(a, uint32(b)+500))
	Lq = *(*int32)(unsafe.Add(a, uint32(xK)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(Lq)+112))
	bg = m.T0[jx].(func(*base.Module, int32) int32)(m, xK)
	a = m.M
	if bg == jw {
		xM = jw
		goto j8
	}
	Lr = *(*int32)(unsafe.Add(a, uint32(b)+500))
	xL = m.T0[jx].(func(*base.Module, int32) int32)(m, Lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = xL
	if xL != 0 {
		goto j9
	}
	xM = 1
j8:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+500))
	xN = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < xN {
		goto ez
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = xO
	if xO != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
ez:
	jz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = jz
	Ls = Fn281(m)
	a = m.M
	if Ls != 0 {
		yP = bg
		yQ = aW
		yR = jz
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xM
	xP = m.G1
	if bg != 0 {
		goto ka
	}
	xQ = 29040
kb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xP + xQ
	Lt = m.G34
	Lu = *(*int32)(unsafe.Add(a, uint32(Lt)))
	Lv = m.Env.PyErr_Format(m, Lu, xP+55209, b+80)
	a = m.M
	yM = bg
	yN = aW
	yO = jz
	goto bP
kc:
	ew = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	xE = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < xE {
		goto kd
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = xE + 1
kd:
	jt = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = jt
	xF = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < xF {
		dd = ew
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(jt))) = xF + 1
	dd = ew
	goto eg
ef:
	if dc < 3 {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	Lj = m.G1
	Lk = m.G34
	Ll = *(*int32)(unsafe.Add(a, uint32(Lk)))
	Lm = m.Env.PyErr_Format(m, Ll, Lj+106128, b+48)
	a = m.M
	bh = aW
	bi = db
	goto k
jF:
	xB = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if xB == 2 {
		goto kc
	}
	dc = xB
	goto ef
ke:
	js = 0
	if dc < js {
		eE = aW
		eF = js
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dc
	xC = m.G1
	if dc == 1 {
		goto kf
	}
	xD = 29040
kg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xC + xD
	Ln = m.G34
	Lo = *(*int32)(unsafe.Add(a, uint32(Ln)))
	Lp = m.Env.PyErr_Format(m, Lo, xC+55209, b+64)
	a = m.M
	bh = aW
	bi = js
	goto k
kf:
	xD = 106664
	goto kg
j9:
	xR = 0
	Lw = *(*int32)(unsafe.Add(a, uint32(b)+500))
	Lx = m.T0[jx].(func(*base.Module, int32) int32)(m, Lw)
	a = m.M
	Ly = Fn409(m, Lx, 2)
	a = m.M
	if Ly < xR {
		ce = bg
		cf = aW
		cg = xR
		goto q
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b)+500))
	xS = *(*int32)(unsafe.Add(a, uint32(jA)))
	if xS <= 1073741823 {
		goto kh
	}
	de = b + 500
	df = bg
	goto J
ka:
	xQ = 106664
	goto kb
kh:
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = xT
	xU = b + 500
	if xT == 0 {
		xX = xU
		xY = bg
		xZ = jA
		goto ex
	}
	de = xU
	df = bg
	goto J
gw:
	LI = m.G27
	if jC != LI {
		goto ki
	}
	LJ = m.G27
	LK = *(*int32)(unsafe.Add(a, uint32(LJ)+44))
	LL = m.T0[LK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ex = LL
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ex
	if ex != 0 {
		goto bV
	}
	goto bU
ki:
	LM = m.G25
	if jC == LM {
		LN = m.G25
		LO = *(*int32)(unsafe.Add(a, uint32(LN)+44))
		LP = m.T0[LO].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ex = LP
		goto eA
	}
	LQ = m.G1
	LR = *(*int32)(unsafe.Add(a, uint32(LQ)+uint32(_consts[31])))
	LS = m.Env.PyObject_Format(m, g, LR)
	a = m.M
	ex = LS
	goto eA
bZ:
	aY = 0
	R = g
	ae = aY
	af = aY
	S = Y
	ag = aY
	ah = aY
	ai = yc
	aj = aY
	ak = aY
	al = aY
	am = aY
	an = aY
	goto i
gp:
	yd = 0
	ye = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ye < yd {
		yt = jB
		yu = yd
		goto bS
	}
	yf = ye
	goto gq
b1:
	yr = 609
	ys = 0
	goto bT
gr:
	LZ = m.G27
	if jD != LZ {
		goto kj
	}
	L0 = m.G27
	L7 = *(*int32)(unsafe.Add(a, uint32(L0)+44))
	L8 = m.T0[L7].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ez = L8
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ez
	if ez == 0 {
		goto b1
	}
	goto gt
kj:
	L9 = m.G25
	if jD == L9 {
		Ma = m.G25
		Mb = *(*int32)(unsafe.Add(a, uint32(Ma)+44))
		Mc = m.T0[Mb].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ez = Mc
		goto eB
	}
	Md = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(Md)+uint32(_consts[31])))
	Mf = m.Env.PyObject_Format(m, g, Me)
	a = m.M
	ez = Mf
	goto eB
gl:
	Ml = m.G27
	if jL != Ml {
		goto kk
	}
	Mm = m.G27
	Mn = *(*int32)(unsafe.Add(a, uint32(Mm)+44))
	Mo = m.T0[Mn].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	eG = Mo
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eG
	if eG == 0 {
		goto bL
	}
	goto gn
kk:
	Mp = m.G25
	if jL == Mp {
		Mq = m.G25
		Mr = *(*int32)(unsafe.Add(a, uint32(Mq)+44))
		Ms = m.T0[Mr].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		eG = Ms
		goto eC
	}
	Mt = m.G1
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[31])))
	Mv = m.Env.PyObject_Format(m, n, Mu)
	a = m.M
	eG = Mv
	goto eC
f7:
	jP = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	zc = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < zc {
		goto kl
	}
	*(*int32)(unsafe.Add(a, uint32(jP))) = zc + 1
kl:
	zd = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < zd {
		goto km
	}
	*(*int32)(unsafe.Add(a, uint32(jQ))) = zd + 1
km:
	ze = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ze {
		goto eD
	}
	zf = ze + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = zf
	if zf != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
eD:
	zg = b + 480
	di = jQ
	zh = 3
	goto f8
eE:
	m.Env.X_Py_Dealloc(m, zT)
	a = m.M
	dl = zR
	aC = zS
	goto A
gd:
	zP = zA + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = zP
	zQ = b + 504
	if zP != 0 {
		dl = zQ
		aC = dk
		goto A
	}
	zR = zQ
	zS = dk
	zT = jW
	goto eE
ga:
	zB = m.Env.PyObject_GetIter(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = zB
	if zB == 0 {
		aE = eK
		aF = bl
		goto h
	}
	jX = *(*int32)(unsafe.Add(a, uint32(b)+504))
	zC = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < zC {
		goto eF
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = zD
	if zD != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
eF:
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = jY
	zE = *(*int32)(unsafe.Add(a, uint32(b)+508))
	MN = *(*int32)(unsafe.Add(a, uint32(zE)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(MN)+112))
	bm = m.T0[jZ].(func(*base.Module, int32) int32)(m, zE)
	a = m.M
	if bm == jY {
		zG = jY
		goto kn
	}
	MO = *(*int32)(unsafe.Add(a, uint32(b)+508))
	zF = m.T0[jZ].(func(*base.Module, int32) int32)(m, MO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = zF
	if zF != 0 {
		goto ko
	}
	zG = 1
kn:
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	zH = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < zH {
		goto eG
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(j0))) = zI
	if zI != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, j0)
	a = m.M
eG:
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = j1
	MP = Fn281(m)
	a = m.M
	if MP != 0 {
		ku = j1
		kv = bm
		kw = bl
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = zG
	zJ = m.G1
	if bm != 0 {
		goto kp
	}
	zK = 29040
kq:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = zJ + zK
	MQ = m.G34
	MR = *(*int32)(unsafe.Add(a, uint32(MQ)))
	MS = m.Env.PyErr_Format(m, MR, zJ+55209, b+224)
	a = m.M
	q = j1
	r = bm
	s = bl
	goto a
kr:
	eL = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	zy = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < zy {
		goto ks
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = zy + 1
ks:
	jV = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = jV
	zz = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < zz {
		dk = eL
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(jV))) = zz + 1
	dk = eL
	goto bA
bz:
	if dj < 3 {
		goto kt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	MG = m.G1
	MH = m.G34
	MI = *(*int32)(unsafe.Add(a, uint32(MH)))
	MJ = m.Env.PyErr_Format(m, MI, MG+106128, b+192)
	a = m.M
	q = eK
	r = 0
	s = bl
	goto a
f9:
	zv = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if zv == 2 {
		goto kr
	}
	dj = zv
	goto bz
kt:
	jU = 0
	if dj < jU {
		aE = jU
		aF = bl
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dj
	zw = m.G1
	if dj == 1 {
		goto ku
	}
	zx = 29040
kv:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = zw + zx
	MK = m.G34
	ML = *(*int32)(unsafe.Add(a, uint32(MK)))
	MM = m.Env.PyErr_Format(m, ML, zw+55209, b+208)
	a = m.M
	q = jU
	r = 0
	s = bl
	goto a
ku:
	zx = 106664
	goto kv
ko:
	zL = 0
	MT = *(*int32)(unsafe.Add(a, uint32(b)+508))
	MU = m.T0[jZ].(func(*base.Module, int32) int32)(m, MT)
	a = m.M
	MV = Fn409(m, MU, 2)
	a = m.M
	if MV < zL {
		ce = bm
		cf = bl
		cg = zL
		goto q
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	zM = *(*int32)(unsafe.Add(a, uint32(j2)))
	if zM <= 1073741823 {
		goto kw
	}
	dl = b + 508
	aC = bm
	goto A
kp:
	zK = 106664
	goto kq
kw:
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = zN
	zO = b + 508
	if zN == 0 {
		zR = zO
		zS = bm
		zT = j2
		goto eE
	}
	dl = zO
	aC = bm
	goto A
ge:
	zY = 0
	zZ = m.Env.PyObject_IsTrue(m, bn)
	a = m.M
	if zZ < zY {
		Ad = zY
		goto bt
	}
	M3 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	eM = M3
	z0 = base.B2i32(zZ == 0)
	goto gf
gg:
	z4 = 0
	z5 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if z4 <= z5 {
		z6 = z5
		goto gh
	}
	bU = 0
	Ae = bU
	Af = bU
	Ag = bU
	Ah = bU
	Ai = bU
	Aj = bU
	Ak = bU
	Al = z4
	goto bs
gi:
	M9 = m.G27
	if j4 != M9 {
		goto kx
	}
	Na = m.G27
	Nb = *(*int32)(unsafe.Add(a, uint32(Na)+44))
	Nc = m.T0[Nb].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	eN = Nc
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eN
	if eN == 0 {
		goto bv
	}
	goto gk
kx:
	Nd = m.G25
	if j4 == Nd {
		Ne = m.G25
		Nf = *(*int32)(unsafe.Add(a, uint32(Ne)+44))
		Ng = m.T0[Nf].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		eN = Ng
		goto eH
	}
	Nh = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(Nh)+uint32(_consts[31])))
	Nj = m.Env.PyObject_Format(m, o, Ni)
	a = m.M
	eN = Nj
	goto eH
fF:
	j8 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	An = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < An {
		goto ky
	}
	*(*int32)(unsafe.Add(a, uint32(j8))) = An + 1
ky:
	Ao = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < Ao {
		goto kz
	}
	*(*int32)(unsafe.Add(a, uint32(j9))) = Ao + 1
kz:
	Ap = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < Ap {
		goto eI
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = Aq
	if Aq != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
eI:
	Ar = 3
	As = b + 480
	dm = j9
	goto fG
eJ:
	m.Env.X_Py_Dealloc(m, A4)
	a = m.M
	dp = A2
	aD = A3
	goto z
fL:
	A0 = AL + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = A0
	A1 = b + 508
	if A0 != 0 {
		dp = A1
		aD = do
		goto z
	}
	A2 = A1
	A3 = do
	A4 = kg
	goto eJ
fI:
	AM = m.Env.PyObject_GetIter(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = AM
	if AM == 0 {
		goto aS
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b)+508))
	AN = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < AN {
		goto eK
	}
	AO = AN + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = AO
	if AO != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
eK:
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ki
	AP = *(*int32)(unsafe.Add(a, uint32(b)+500))
	NB = *(*int32)(unsafe.Add(a, uint32(AP)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(NB)+112))
	bp = m.T0[kj].(func(*base.Module, int32) int32)(m, AP)
	a = m.M
	if bp == ki {
		AR = ki
		goto kA
	}
	NC = *(*int32)(unsafe.Add(a, uint32(b)+500))
	AQ = m.T0[kj].(func(*base.Module, int32) int32)(m, NC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = AQ
	if AQ != 0 {
		goto kB
	}
	AR = 1
kA:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+500))
	AS = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < AS {
		goto eL
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(kk))) = AT
	if AT != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, kk)
	a = m.M
eL:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eR
	ND = Fn281(m)
	a = m.M
	if ND == eR {
		goto kC
	}
	q = eR
	r = bp
	s = bY
	goto a
kD:
	eQ = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	AJ = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < AJ {
		goto kE
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = AJ + 1
kE:
	kf = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = kf
	AK = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < AK {
		do = eQ
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(kf))) = AK + 1
	do = eQ
	goto bf
be:
	if dn < 3 {
		goto kF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 2
	Nu = m.G1
	Nv = m.G34
	Nw = *(*int32)(unsafe.Add(a, uint32(Nv)))
	Nx = m.Env.PyErr_Format(m, Nw, Nu+106128, b+240)
	a = m.M
	q = kb
	r = 0
	s = bY
	goto a
fH:
	AG = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if AG == 2 {
		goto kD
	}
	dn = AG
	goto be
kF:
	ke = 0
	if dn < ke {
		BK = ke
		BL = bY
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dn
	AH = m.G1
	if dn == 1 {
		goto kG
	}
	AI = 29040
kH:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = AH + AI
	Ny = m.G34
	Nz = *(*int32)(unsafe.Add(a, uint32(Ny)))
	NA = m.Env.PyErr_Format(m, Nz, AH+55209, b+256)
	a = m.M
	ao = ke
	ap = bY
	goto g
kG:
	AI = 106664
	goto kH
kC:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = AR
	AY = m.G1
	if bp != 0 {
		goto kI
	}
	AZ = 29040
kJ:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = AY + AZ
	NH = m.G34
	NI = *(*int32)(unsafe.Add(a, uint32(NH)))
	NJ = m.Env.PyErr_Format(m, NI, AY+55209, b+272)
	a = m.M
	q = eR
	r = bp
	s = bY
	goto a
kB:
	AU = 0
	NE = *(*int32)(unsafe.Add(a, uint32(b)+500))
	NF = m.T0[kj].(func(*base.Module, int32) int32)(m, NE)
	a = m.M
	NG = Fn409(m, NF, 2)
	a = m.M
	if NG < AU {
		ce = bp
		cf = bY
		cg = AU
		goto q
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b)+500))
	AV = *(*int32)(unsafe.Add(a, uint32(kl)))
	if !(AV <= 1073741823) {
		dp = b + 500
		aD = bp
		goto z
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = AW
	AX = b + 500
	if AW == 0 {
		A2 = AX
		A3 = bp
		A4 = kl
		goto eJ
	}
	dp = AX
	aD = bp
	goto z
kI:
	AZ = 106664
	goto kJ
fM:
	A9 = 0
	Ba = m.Env.PyObject_IsTrue(m, bq)
	a = m.M
	if Ba < A9 {
		BB = A9
		goto aU
	}
	NR = *(*int32)(unsafe.Add(a, uint32(b)+508))
	eS = NR
	Bb = base.B2i32(Ba == 0)
	goto fN
fO:
	Bf = 0
	Bg = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if Bf <= Bg {
		Bh = Bg
		goto fP
	}
	bZ = 0
	BC = bZ
	BD = bZ
	BE = bZ
	BF = bZ
	BG = bZ
	BH = bZ
	BI = bZ
	BJ = Bf
	goto aT
fQ:
	NX = m.G27
	if kn != NX {
		goto kK
	}
	NY = m.G27
	NZ = *(*int32)(unsafe.Add(a, uint32(NY)+44))
	N0 = m.T0[NZ].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	eT = N0
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = eT
	if eT == 0 {
		goto a6
	}
	goto fS
kK:
	N1 = m.G25
	if kn == N1 {
		N2 = m.G25
		N3 = *(*int32)(unsafe.Add(a, uint32(N2)+44))
		N4 = m.T0[N3].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		eT = N4
		goto eM
	}
	N5 = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(N5)+uint32(_consts[31])))
	N7 = m.Env.PyObject_Format(m, p, N6)
	a = m.M
	eT = N7
	goto eM
e8:
	Bz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < Bz {
		kr = kq
		goto kL
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = Bz + 1
	Oa = *(*int32)(unsafe.Add(a, uint32(b)+508))
	kr = Oa
kL:
	*(*int32)(unsafe.Add(a, uint32(kr)+16)) = S
	BA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < BA {
		ks = kr
		goto kM
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = BA + 1
	Ob = *(*int32)(unsafe.Add(a, uint32(b)+508))
	ks = Ob
kM:
	*(*int32)(unsafe.Add(a, uint32(ks)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	dr = R
	ds = ae
	dt = d
	du = af
	fe = f
	dv = S
	CA = ks
	dw = h
	dx = ag
	dy = ah
	dz = ai
	dA = aj
	dB = ak
	dC = al
	dD = am
	dE = an
	goto eS
}
func Fn1160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i3, x9, b, ya, eN, yb, yc, yd, fY, i4, ye, yf, dt, i5, yg, fZ int32
	var yh, du, i6, i7, yi, yj, yk, i8, yl, f0, ym, yn, b9, yo, i9, yp int32
	var ja, yq, yr, jb, jc, ys, yt, yu, yv, jd, yw, je, jf, yx, yy, jg int32
	var jh, yz, f1, f2, eO, aX, ji, jj, jk, o, dv, yA, jl, bi, jm, yB int32
	var jn, dw, f3, bj, aY, jo, g, cJ, f, n, d, e, t, Q, R, bk int32
	var aj, eP, dx, dy, jp, yC, c, f4, jq, jr, js, yD, yE, jt, f5, yF int32
	var ju, jv, yG, yH, yI, yJ, yK, yL, yM, yN, yO, jw, yP, jx, yQ, yR int32
	var bl, yS, f6, yT, dz, yU, yV, f7, yW, yX, yY, yZ, bm, y0, y1, y2 int32
	var y3, y4, f8, jy, jz, y5, jA, y6, dA, f9, jB, jC, jD, jE, jF, y7 int32
	var ga, y8, dB, jG, jH, y9, za, zb, zc, zd, jI, ze, zf, jJ, gb, zg int32
	var jK, jL, zh, j, jM, jN, zi, jO, zj, jP, zk, zl, bn, zm, dC, zn int32
	var dD, zo, zp, gc, zq, zr, zs, zt, bo, zu, zv, zw, zx, zy, gd, jQ int32
	var jR, zz, jS, zA, dE, ge, jT, jU, jV, jW, zB, zC, jX, jY, jZ, zD int32
	var bQ, zE, zF, zG, zH, zI, zJ, j0, j1, zK, j2, eQ, j3, j4, j5, zL int32
	var gf, zM, dF, j6, j7, zN, zO, zP, j8, zQ, gg, zR, j9, ka, zS, gh int32
	var zT, dG, kb, kc, zU, zV, zW, zX, zY, kd, bp, zZ, ke, z0, kf, z1 int32
	var z2, aZ, z3, gi, kg, kh, ki, z4, z5, eR, eS, kj, kk, kl, km, cK int32
	var dH, kn, ko, z6, kp, kq, kr, ks, kt, z7, ca, z8, z9, Aa, Ab, Ac int32
	var ku, kv, Ad, eT, eU, kw, kx, cb, Ae, ky, Af, kz, Ag, Ah, a0, Ai int32
	var gj, kA, kB, kC, Aj, Ak, cL, dI, kD, kE, gk, gl, kF, kG, bR, eV int32
	var cc, eW, Al, kH, kI, kJ, kK, kL, Am, cd, An, Ao, Ap, Aq, Ar, kM int32
	var kN, As, eX, eY, kO, kP, kQ, kR, dJ, kS, dK, At, gm, ce, Au, kT int32
	var gn, kU, gp, kV, Av, cf, ac, ad, kW, Aw, Ax, kX, kY, kZ, Ay, cg int32
	var bq, Az, br, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, gq, eZ int32
	var lb, lc, cM, AA, ld, AB, le, ch, bS, AC, lf, AD, AE, AF, AG, AH int32
	var gr, AI, lg, gs, lh, AJ, li, gt, lj, AK, AL, gu, lk, ll, AM, lm int32
	var AN, AO, bs, AP, ln, e0, lo, AQ, lp, lq, dL, AR, AS, lr, ls, lt int32
	var lu, ci, lv, AT, dM, AU, AV, AW, AX, AY, a1, lw, lx, ly, lz, AZ int32
	var A0, lA, lB, A1, A2, dN, lC, lD, lE, lF, lG, A3, A4, A5, A6, lH int32
	var A7, lI, a2, lJ, lK, A8, A9, Ba, Bb, Bc, lL, lM, lN, lO, lP, Bd int32
	var gv, lQ, Be, Bf, dO, lR, lS, Bg, gw, lT, Bh, Bi, dP, lU, lV, lW int32
	var cj, e1, lX, lY, lZ, e2, l5, l6, l7, e3, l8, l9, ma, e4, mb, mc int32
	var md, me, mf, mg, mh, i, Bj, mi, Bk, mj, e5, mk, Bl, ml, mm, dQ int32
	var Bm, Bn, mn, mo, mp, mq, ck, mr, Bo, dR, Bp, Bq, Br, Bs, Bt, bt int32
	var ms, mt, Bu, Bv, mu, mv, Bw, Bx, mw, dS, gx, mx, my, mz, mA, By int32
	var mB, Bz, BA, BB, W, a3, BC, mC, mD, mE, BD, BE, BF, BG, BH, mF int32
	var mG, mH, mI, mJ, mK, BI, mL, BJ, mM, mN, BK, mO, BL, mP, BM, BN int32
	var aB, BO, BP, mQ, BQ, BR, BS, BT, BU, mR, mS, BV, mT, mU, mV, mW int32
	var BW, mX, BX, dT, mY, BY, mZ, BZ, B0, cl, m0, m1, gy, m2, m3, B1 int32
	var B2, B3, m4, B4, m5, B5, B6, e6, B7, B8, e7, B9, m6, Ca, gz, m7 int32
	var m8, m9, na, gA, Cb, nb, dU, nc, dV, nd, ne, Cc, nf, ng, nh, Cd int32
	var Ce, Cf, Cg, Ch, Ci, Cj, ni, Ck, Cl, nj, nk, nl, cm, nm, nn, no int32
	var Cm, np, Cn, nq, Co, Cp, e8, Cq, Cr, nr, Cs, aC, ns, Ct, gB, nt int32
	var nu, nv, Cu, V, U, nw, nx, Cv, Cw, Cx, ny, Cy, cn, nz, Cz, CA int32
	var cN, CB, CC, CD, nA, CE, nB, nC, cO, CF, CG, ak, CH, CI, nD, nE int32
	var CJ, ae, gC, nF, CK, dW, gD, nG, gE, nH, nI, nJ, nK, dX, nL, nM int32
	var gF, gG, gH, CL, CM, gI, nN, CN, CO, CP, CQ, gJ, CR, nO, CS, CT int32
	var gK, CU, nP, gL, CV, gM, nQ, nR, nS, nT, nU, CW, nV, CX, nW, CY int32
	var CZ, aD, C0, nX, C1, C2, C3, C4, C5, nY, nZ, C6, C7, n0, n1, n2 int32
	var n3, n4, dY, C8, n5, C9, Da, Db, Dc, n6, Dd, e9, gN, n7, n8, n9 int32
	var oa, dZ, ob, oc, gO, gP, gQ, De, Df, od, oe, Dg, gR, Dh, of, Di int32
	var bu, Dj, Dk, Dl, Dm, Dn, fa, og, oh, Do, Dp, Dq, Dr, Ds, oi, Dt int32
	var Du, Dv, Dw, Dx, oj, Dy, Dz, DA, DB, DC, bv, DD, DE, DF, DG, DH int32
	var fb, ok, ol, bT, DI, om, DJ, on, DK, oo, DL, gS, op, DM, DN, oq int32
	var or, os, k, l, h, af, bU, bV, DO, co, ot, cP, DP, gT, DQ, DR int32
	var ou, gU, ov, ow, gV, gW, DS, DT, cQ, gX, ox, oy, gY, DU, oz, oA int32
	var oB, oC, oD, DV, oE, gZ, cR, cS, DW, oF, oG, oH, DX, DY, oI, oJ int32
	var oK, oL, DZ, g0, D0, d0, oM, oN, D1, D2, D3, oO, D4, g1, D5, D6 int32
	var oP, D7, oQ, D8, D9, aE, Ea, X, oR, Eb, Ec, Ed, Ee, Ef, oS, oT int32
	var Eg, Eh, oU, oV, oW, Ei, g2, oX, Ej, cT, Ek, oY, oZ, o0, o1, o2 int32
	var o3, El, g3, Em, d1, o4, o5, En, Eo, Ep, o6, Eq, g4, Er, fc, Es int32
	var Et, cU, g5, o7, o8, g6, g7, g8, o9, pa, bW, fd, fe, Eu, Y, pb int32
	var pc, g9, pd, pe, ha, Ev, pf, pg, Ew, Ex, Ey, Ez, EA, ph, pi, pj int32
	var pk, EB, pl, hb, EC, ED, a4, ff, pm, pn, po, EE, pp, pq, pr, ps int32
	var pt, EF, EG, EH, EI, EJ, pu, pv, pw, px, py, S, pz, pA, EK, EL int32
	var EM, pB, a5, EN, EO, pC, fg, pD, EP, EQ, pE, ER, pF, ES, pG, fh int32
	var pH, pI, pJ, pK, bX, ET, hc, d2, pL, pM, EU, hd, EV, d3, pN, pO int32
	var EW, EX, EY, EZ, E0, pP, E1, T, pQ, pR, E2, pS, E3, pT, E4, E5 int32
	var ag, E6, he, E7, d4, E8, E9, hf, Fa, Fb, Fc, Fd, bw, Fe, Ff, Fg int32
	var Fh, Fi, hg, pU, pV, Fj, pW, Fk, d5, pX, pY, pZ, Fl, hh, Fm, d6 int32
	var p0, p1, Fn, Fo, Fp, Fq, Fr, p2, Fs, p3, Ft, p4, Fu, Fv, ah, Fw int32
	var hi, Fx, d7, Fy, Fz, hj, FA, FB, FC, FD, bx, FE, FF, FG, FH, FI int32
	var hk, p5, p6, FJ, p7, FK, d8, p8, p9, qa, FL, hl, FM, d9, qb, qc int32
	var FN, FO, FP, FQ, FR, qd, FS, qe, FT, qf, FU, FV, aF, FW, qg, FX int32
	var FY, FZ, F0, F1, qh, qi, qj, qk, ql, F2, F3, qm, F4, F5, qn, F6 int32
	var hm, F7, ea, qo, qp, F8, F9, Ga, qq, Gb, hn, Gc, fi, Gd, Ge, ho int32
	var eb, qr, qs, hp, hq, hr, qt, qu, bY, fj, fk, Gf, aa, qv, qw, hs int32
	var qx, qy, ht, Gg, qz, qA, Gh, Gi, Gj, Gk, Gl, qB, qC, qD, qE, Gm int32
	var qF, hu, Gn, Go, a6, fl, qG, qH, fm, Gp, qI, Gq, Gr, Gs, Gt, Gu int32
	var qJ, qK, qL, qM, Gv, qN, a7, Gw, Gx, qO, fn, qP, Gy, Gz, qQ, GA int32
	var qR, GB, qS, fo, qT, qU, qV, qW, GC, hv, cV, qX, GD, qY, qZ, q0 int32
	var GE, GF, GG, hw, q1, q2, q3, GH, hx, GI, ec, q4, q5, GJ, GK, GL int32
	var fp, GM, hy, GN, q6, GO, q7, q8, cp, hz, q9, ra, rb, GP, hA, GQ int32
	var GR, GS, GT, GU, rc, rd, re, rf, rg, hB, hC, hD, rh, ri, rj, rk int32
	var fq, fr, fs, rl, al, GV, rm, GW, rn, hE, ro, GX, rp, GY, GZ, rq int32
	var G3, G4, G6, rr, rs, hF, rt, ru, G7, rv, by, G8, G9, rw, am, rx int32
	var Ha, ft, Hb, hG, ed, ry, rz, hH, Hc, Z, rA, rB, rC, rD, Hd, rE int32
	var He, rF, Hf, Hg, ai, rG, hI, Hh, ee, Hi, Hj, hJ, Hk, Hl, Hm, bz int32
	var Hn, Ho, Hp, Hq, Hr, hK, rH, rI, Hs, ef, rJ, rK, rL, Ht, hL, Hu int32
	var fu, rM, rN, Hv, Hw, Hx, rO, rP, rQ, rR, Hy, hM, Hz, eg, rS, rT int32
	var HA, HB, HC, rU, bA, HD, HE, hN, hO, rV, rW, rX, rY, eh, rZ, cW int32
	var r0, ei, r1, r2, r3, r4, r5, cq, HF, HG, fv, hP, r6, r7, r8, r9 int32
	var sa, cX, ej, sb, HH, HI, sc, sd, se, sf, sg, sh, si, hQ, bZ, HJ int32
	var hR, HK, HL, sj, sk, sl, hS, HM, ek, fw, sm, sn, so, sp, sq, sr int32
	var HN, ss, st, su, sv, sw, HO, hT, HP, el, sx, sy, HQ, HR, HS, HT int32
	var HU, sz, sA, sB, an, HV, sC, HW, sD, fx, hU, sE, HX, sF, HY, HZ int32
	var sG, H0, H1, H2, sH, sI, hV, sJ, sK, H3, cr, sL, H4, H5, H6, fy int32
	var hW, sM, sN, sO, sP, sQ, sR, ab, H7, sS, H8, sT, H9, Ia, aG, Ib int32
	var sU, Ic, Id, Ie, If, Ig, sV, sW, sX, sY, sZ, s0, Ih, Ii, cY, hX int32
	var s1, s2, s3, Ij, Ik, Il, Im, In, Io, Ip, Iq, s4, s5, Ir, cZ, Is int32
	var em, s6, s7, s8, fz, s9, It, Iu, Iv, fA, Iw, ta, tb, tc, td, te int32
	var tf, tg, b0, b1, Ix, th, ti, Iy, Iz, tj, tk, tl, tm, a8, IA, tn int32
	var IB, to, IC, ID, tp, hY, IE, IF, IG, IH, tq, II, tr, hZ, IJ, ts int32
	var tt, tu, IK, tv, bB, IL, tw, h0, IM, h1, tx, ty, IN, h2, en, h3 int32
	var tz, IO, bC, tA, tB, tC, h4, tD, IP, h5, IQ, eo, tE, tF, IR, IS int32
	var IT, tG, ao, tH, IU, h6, IV, ep, tI, tJ, IW, IX, IY, tK, bD, IZ int32
	var I0, h7, h8, tL, tM, tN, tO, eq, c0, tP, tQ, er, tR, tS, tT, tU int32
	var I1, I2, I3, fB, h9, tV, tW, tX, tY, tZ, es, t0, t1, I4, I5, I6 int32
	var fC, t2, t3, t4, t5, t6, t7, ia, c1, c2, I7, ib, I8, I9, t8, t9 int32
	var ua, Ja, Jb, et, ic, eu, ub, uc, ud, Jc, c3, ue, uf, ug, uh, ui int32
	var Jd, id, Je, ev, uj, uk, Jf, Jg, Jh, ul, Ji, ie, Jj, cs, Jk, um int32
	var Jl, un, fD, ig, uo, Jm, up, Jn, Jo, uq, Jp, Jq, Jr, ur, us, ih int32
	var ut, uu, ct, Js, Jt, Ju, cu, uv, uw, ux, uy, uz, uA, uB, uC, Jv int32
	var ii, Jw, ew, uD, uE, Jx, Jy, Jz, JA, JB, uF, uG, bE, JC, JD, fE int32
	var ij, uH, uI, uJ, uK, uL, uM, uN, c4, JE, ex, uO, JF, uP, fF, fG int32
	var uQ, uR, ik, uS, uT, uU, uV, uW, JG, uX, uY, uZ, cv, cw, cx, u0 int32
	var u1, u2, u3, c5, JH, u4, u5, JI, JJ, il, ap, aq, ar, as, cy, cz int32
	var b2, b3, b4, b5, c6, JK, JL, JM, u6, a9, fH, u7, u8, u9, va, vb int32
	var vc, vd, JN, JO, JP, JQ, JR, JS, ve, vf, vg, vh, vi, fI, JT, vj int32
	var JU, vk, JV, vl, JW, JX, vm, vn, c7, c8, c9, da, ey, JY, vo, vp int32
	var cA, vq, vr, vs, JZ, im, J0, J1, J2, J3, J4, vt, vu, cB, cC, cD int32
	var cE, cF, vv, J5, ez, J6, J7, in, J8, J9, Ka, Kb, Kc, vw, bF, Kd int32
	var Ke, Kf, Kg, Kh, io, vx, vy, Ki, vz, vA, Kj, eA, Kk, Kl, ip, Km int32
	var Kn, Ko, Kp, Kq, vB, bG, Kr, Ks, Kt, Ku, Kv, iq, vC, vD, Kw, vE int32
	var vF, Kx, eB, Ky, Kz, ir, KA, KB, KC, KD, KE, vG, bH, KF, KG, KH int32
	var KI, KJ, is, vH, vI, KK, vJ, vK, KL, vL, KM, vM, KN, vN, KO, KP int32
	var bI, vO, vP, KQ, it, KR, fJ, vQ, vR, KS, KT, KU, vS, KV, vT, KW int32
	var KX, vU, KY, vV, KZ, K0, db, K1, K2, K3, cG, vW, iu, K4, K5, dc int32
	var iv, vX, vY, iw, ix, iy, vZ, v0, fK, b6, fL, K6, iz, v1, v2, v3 int32
	var v4, v5, v6, iA, v7, v8, v9, K7, wa, wb, wc, wd, we, iB, iC, wf int32
	var wg, wh, wi, eC, wj, wk, bJ, cH, wl, wm, wn, wo, wp, wq, K8, iD int32
	var K9, eD, wr, ws, La, Lb, Lc, wt, Ld, Le, iE, Lf, Lg, b7, Lh, Li int32
	var iF, dd, wu, wv, iG, iH, ww, wx, cI, fM, fN, Lj, bK, fO, wy, wz int32
	var wA, wB, wC, Lk, Ll, wD, wE, Lm, Ln, wF, fP, wG, Lo, Lp, wH, Lq int32
	var Lr, wI, Ls, wJ, fQ, Lt, wK, wL, eE, de, Lu, Lv, iI, df, Lw, Lx int32
	var wM, wN, iJ, Ly, Lz, LA, wO, wP, wQ, LB, wR, wS, wT, wU, wV, wW int32
	var wX, wY, wZ, w0, w1, eF, eG, eH, eI, eJ, aH, aI, aJ, aK, aL, aM int32
	var at, au, av, aw, ax, ay, az, aA, w2, iK, aN, aO, aP, aQ, w3, fR int32
	var w4, w5, w6, w7, eK, w8, w9, aR, aS, aT, aU, aV, u, v, w, x int32
	var y, z, A, B, xa, bL, LC, LD, fS, iL, xb, xc, xd, xe, xf, eL int32
	var xg, xh, LE, fT, xi, xj, xk, xl, LF, fU, xm, xn, xo, b8, LG, xp int32
	var xq, dg, dh, iM, iN, iO, xr, ba, bb, aW, bc, bd, be, bf, bg, bh int32
	var bM, bN, bO, bP, LH, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ int32
	var i0, xs, xt, xu, p, C, D, q, E, F, G, H, r, s, I, J int32
	var K, L, N, O, P, fV, xv, xw, fW, xx, xy, xz, xA, fX, xB, xC int32
	var xD, xE, xF, xG, LI, i1, i2, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU int32
	var xV, xW, xX, xY, xZ, x0, x1, x2 int32
	var LJ, LK, x3, x4, x5, x6, LL, LM, x7, x8 int64
	var LN, LO, LP, eM, LQ float64
	_, _, _, _, _, _, _ = AR, A6, Bm, BB, Cj, GT, J3
	i3 = 0
	x9 = m.G0
	b = x9 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i3
	ya = m.G5
	eN = *(*int32)(unsafe.Add(a, uint32(ya)))
	if 1073741823 < eN {
		goto bq
	}
	yb = m.G5
	*(*int32)(unsafe.Add(a, uint32(yb))) = eN + 1
	if eN == 1073741823 {
		goto bq
	}
	yc = m.G5
	*(*int32)(unsafe.Add(a, uint32(yc))) = eN + 2
bq:
	yd = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[72])))
	i4 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < i4 {
		dt = fY
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = i4 + 1
	ye = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[72])))
	dt = yf
eO:
	i5 = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[73])))
	fZ = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[74])))
	yh = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	du = m.Env.X_PyDict_GetItem_KnownHash(m, yg, fZ, yh)
	a = m.M
	if du == 0 {
		goto eP
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < i6 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = i6 + 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = du
	b9 = du
eR:
	yo = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[75])))
	yp = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(yp)+64))
	if ja == 0 {
		goto eS
	}
	yq = m.G1
	yr = m.Env.Py_EnterRecursiveCall(m, yq+14034)
	a = m.M
	if yr != 0 {
		goto W
	}
	jb = 0
	jc = m.T0[ja].(func(*base.Module, int32, int32, int32) int32)(m, b9, i9, jb)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jc == jb {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jc
eU:
	ji = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ji {
		goto br
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jj
	if jj != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
br:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jk
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dv = m.Env.PySequence_List(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dv
	yA = m.G1
	jl = m.G5
	if dv != 0 {
		goto eV
	}
	bi = 0
	p = b
	C = dt
	D = bi
	q = jk
	E = yA + 2244
	F = jl
	G = bi
	H = 2917
	r = bi
	s = bi
	I = bi
	J = bi
	K = bi
	L = bi
	N = bi
	O = o
	P = jl
a:
	fV = *(*int32)(unsafe.Add(a, uint32(p)+92))
	if fV == 0 {
		goto X
	}
	xv = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < xv {
		goto X
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = xw
	if xw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
X:
	fW = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if fW == 0 {
		goto Y
	}
	xx = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < xx {
		goto Y
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = xy
	if xy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
Y:
	if s == 0 {
		goto Z
	}
	xz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < xz {
		goto Z
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = xA
	if xA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	fX = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if fX == 0 {
		goto aa
	}
	xB = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < xB {
		goto aa
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = xC
	if xC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
aa:
	if r == 0 {
		goto ab
	}
	xD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < xD {
		goto ab
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = xE
	if xE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	if q == 0 {
		goto ac
	}
	xF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < xF {
		goto ac
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = xG
	if xG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	LI = m.G1
	Fn780(m, LI+5508, H, E)
	a = m.M
	i1 = p
	i2 = 0
	di = C
	dj = D
	dk = F
	dl = G
	dm = I
	dn = J
	do = K
	dp = L
	dq = N
	dr = O
	ds = P
bs:
	if ds == 0 {
		goto ad
	}
	xH = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < xH {
		goto ad
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = xI
	if xI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
ad:
	if dk == 0 {
		goto ae
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < xJ {
		goto ae
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = xK
	if xK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ae:
	if di == 0 {
		goto af
	}
	xL = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < xL {
		goto af
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = xM
	if xM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
af:
	if dr == 0 {
		goto ag
	}
	xN = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < xN {
		goto ag
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = xO
	if xO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
ag:
	if dl == 0 {
		goto ah
	}
	xP = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < xP {
		goto ah
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = xQ
	if xQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
ah:
	if dj == 0 {
		goto ai
	}
	xR = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < xR {
		goto ai
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = xS
	if xS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
ai:
	if dq == 0 {
		goto aj
	}
	xT = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < xT {
		goto aj
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = xU
	if xU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
aj:
	if dp == 0 {
		goto ak
	}
	xV = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < xV {
		goto ak
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = xW
	if xW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
ak:
	if do == 0 {
		goto al
	}
	xX = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < xX {
		goto al
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = xY
	if xY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
al:
	if dn == 0 {
		goto am
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < xZ {
		goto am
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = x0
	if x0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
am:
	if dm == 0 {
		goto an
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < x1 {
		goto an
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = x2
	if x2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
an:
	m.G0 = i1 + 96
	return i2
ao:
	aX = 0
	p = b
	C = dt
	D = aX
	q = f1
	E = f2
	F = eO
	G = aX
	H = 2916
	r = aX
	s = aX
	I = aX
	J = aX
	K = aX
	L = aX
	N = aX
	O = aX
	P = eO
	goto a
bt:
	yz = m.G5
	f1 = jg
	f2 = jh
	eO = yz
	goto ao
eP:
	i7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i7 == 0 {
		goto bu
	}
	yi = m.G20
	yj = *(*int32)(unsafe.Add(a, uint32(yi)))
	yk = m.Env.PyErr_GivenExceptionMatches(m, i7, yj)
	a = m.M
	if yk != 0 {
		goto eW
	}
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i8
	yl = m.G1
	jg = i8
	jh = yl + 2244
	goto bt
bu:
	f0 = Fn783(m, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f0
	ym = m.G1
	yn = m.G5
	if f0 != 0 {
		b9 = f0
		goto eR
	}
	f1 = 0
	f2 = ym + 2244
	eO = yn
	goto ao
eW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
eS:
	je = 0
	jf = m.Env.PyObject_Call(m, b9, i9, je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jf
	yx = m.G1
	yy = m.G5
	if jf != 0 {
		goto eU
	}
	f1 = je
	f2 = yx + 2244
	eO = yy
	goto ao
W:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jd
	yw = m.G1
	jg = jd
	jh = yw + 2244
	goto bt
eT:
	ys = m.Env.PyErr_Occurred(m)
	a = m.M
	if ys != 0 {
		goto W
	}
	yt = m.G1
	yu = m.G24
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	m.Env.PyErr_SetString(m, yv, yt+52899)
	a = m.M
	goto W
eV:
	jm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jm
	yB = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	jn = m.G5
	if yB != 0 {
		goto eX
	}
	dw = 0
	iP = b
	iQ = dt
	iR = dw
	iS = jn
	iT = dv
	iU = jm
	iV = dw
	iW = dw
	iX = dw
	iY = o
	iZ = jn
	i0 = dw
eY:
	xs = m.G5
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	if xt <= 1073741823 {
		goto eZ
	}
	i1 = iP
	i2 = xs
	di = iQ
	dj = iR
	dk = iS
	dl = iT
	dm = iU
	dn = iV
	do = iW
	dp = iX
	dq = i0
	dr = iY
	ds = iZ
	goto bs
eX:
	f3 = b + 48 | 4
	bj = b + 52
	aY = 0
	jo = m.G5
	g = dt
	cJ = aY
	f = jo
	n = dv
	d = aY
	e = aY
	t = aY
	Q = aY
	R = jo
	bk = aY
	aj = aY
	eP = aY
	dx = aY
	dy = aY
e0:
	jp = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[72])))
	c = Fn1014(m, n, yC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	if c != 0 {
		goto e1
	}
	f4 = 0
	p = b
	C = g
	D = cJ
	q = f4
	E = jp + 2244
	F = f
	G = n
	H = 2919
	r = f4
	s = f4
	I = d
	J = e
	K = t
	L = Q
	N = bk
	O = o
	P = R
	goto a
e2:
	iP = b
	iQ = ba
	iR = c
	iS = bb
	iT = aW
	iU = bc
	iV = bd
	iW = be
	iX = bf
	iY = o
	iZ = bg
	i0 = bh
	goto eY
e1:
	if cJ == 0 {
		goto ap
	}
	jq = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jq {
		goto ap
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jr
	if jr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if c != o {
		goto e3
	}
	js = *(*int32)(unsafe.Add(a, uint32(g)+4))
	yD = m.G27
	yE = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[76])))
	if js != yD {
		goto e4
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if f5&1 == 0 {
		goto e5
	}
	yF = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	b8 = yF
v:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b8
	LG = m.G1
	if b8 != 0 {
		goto e6
	}
	dg = LG + 2244
	dh = 2921
w:
	iM = 0
	iN = dg
	iO = dh
bv:
	xr = 0
	p = b
	C = g
	D = c
	q = iM
	E = iN
	F = f
	G = n
	H = iO
	r = xr
	s = xr
	I = d
	J = e
	K = t
	L = Q
	N = bk
	O = o
	P = R
	goto a
i:
	LH = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if LH != 0 {
		g = ba
		cJ = c
		f = bb
		n = aW
		d = bc
		e = bd
		t = be
		Q = bf
		R = bg
		bk = bh
		aj = bM
		eP = bN
		dx = bO
		dy = bP
		goto e0
	}
	goto e2
aq:
	LC = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	LD = m.G32
	if LC == LD {
		goto e7
	}
	xf = 0
	eL = bL
	xg = -2147483644
	xh = f3
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xf
	LE = Fn772(m, eL, xh, xg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = LE
	fT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fT == 0 {
		goto ar
	}
	xi = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < xi {
		goto ar
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = xj
	if xj != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	xk = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < xk {
		goto bw
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = xl
	if xl != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
bw:
	LF = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if fU != 0 {
		goto e9
	}
	iM = 0
	iN = LF + 2244
	iO = 2925
	goto bv
bx:
	if bk == 0 {
		goto as
	}
	jM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < jM {
		goto as
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jN
	if jN != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if eP != 0 {
		kS = 1
		goto by
	}
	zi = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[77])))
	zj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(zj)+72))
	if jP == 0 {
		goto fa
	}
	zk = m.T0[jP].(func(*base.Module, int32, int32) int32)(m, c, jO)
	a = m.M
	bn = zk
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	zm = m.G1
	dC = 2930
	if bn != 0 {
		goto fc
	}
	aR = zm + 2244
	aS = dC
	aT = t
	aU = Q
	aV = R
h:
	u = 0
	v = aR
	w = aS
	x = d
	y = e
	z = aT
	A = aU
	B = aV
b:
	xa = 0
	p = b
	C = g
	D = c
	q = u
	E = v
	F = f
	G = n
	H = w
	r = xa
	s = xa
	I = x
	J = y
	K = z
	L = A
	N = j
	O = o
	P = B
	goto a
fd:
	jK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ju != 0 {
		goto fe
	}
	jL = jK
ff:
	zh = m.Env.PyLong_FromLong(m, jL+-1)
	a = m.M
	b8 = zh
	goto v
e3:
	yO = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[77])))
	yP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(yP)+72))
	if jx == 0 {
		goto fg
	}
	yQ = m.T0[jx].(func(*base.Module, int32, int32) int32)(m, c, jw)
	a = m.M
	bl = yQ
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bl
	yS = m.G1
	f6 = 2923
	if bl != 0 {
		goto fi
	}
	dg = yS + 2244
	dh = f6
	goto w
e4:
	yL = m.G25
	if js != yL {
		goto fj
	}
	LN = *(*float64)(unsafe.Add(a, uint32(g)+8))
	yM = m.Env.PyFloat_FromDouble(m, base.F64_add(LN, float64(-1)))
	a = m.M
	b8 = yM
	goto v
e5:
	ju = f5 & 2
	jv = int32(uint32(f5) >> 3)
	if jv == 1 {
		goto fd
	}
	if jv != 2 {
		goto fk
	}
	LJ = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	LK = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	x3 = LJ<<30 | LK
	if ju != 0 {
		goto fl
	}
	x4 = x3
fm:
	yG = m.Env.PyLong_FromLongLong(m, x4+-1)
	a = m.M
	b8 = yG
	goto v
fk:
	yH = m.G27
	yI = *(*int32)(unsafe.Add(a, uint32(yH)+48))
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)+4))
	yK = m.T0[yJ].(func(*base.Module, int32, int32) int32)(m, g, jt)
	a = m.M
	b8 = yK
	goto v
fl:
	x4 = 0 - x3
	goto fm
fj:
	yN = m.Env.PyNumber_InPlaceSubtract(m, g, jt)
	a = m.M
	b8 = yN
	goto v
fg:
	yR = m.Env.PyObject_GetAttr(m, c, jw)
	a = m.M
	bl = yR
	goto fh
fi:
	yT = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[78])))
	yU = m.G5
	if dz != yU {
		goto fn
	}
	yV = m.G5
	if bl != yV {
		goto C
	}
	dA = 1
D:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	jB = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < jB {
		goto bz
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = jC
	if jC != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
bz:
	jD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jD
	if dA == jD {
		goto fo
	}
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jE
	jF = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[73])))
	ga = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[79])))
	y8 = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	dB = m.Env.X_PyDict_GetItem_KnownHash(m, y7, ga, y8)
	a = m.M
	if dB == jE {
		goto fp
	}
	jG = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < jG {
		bL = dB
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = jG + 1
	bL = dB
	goto aq
fq:
	y6 = m.Env.PyUnicode_Equal(m, bl, dz)
	a = m.M
	dA = base.B2i32(y6 != 0)
	goto D
C:
	yZ = m.G1
	bm = m.Env.PyObject_RichCompare(m, bl, dz, int32(2))
	a = m.M
	if bm != 0 {
		goto fr
	}
	dg = yZ + 2244
	dh = f6
	goto w
fn:
	f7 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	yW = m.G25
	if f7 == yW {
		goto C
	}
	yX = m.G27
	if f7 != yX {
		goto fs
	}
	if bl != dz {
		goto C
	}
	dA = 1
	goto D
fs:
	yY = m.G33
	if f7 != yY {
		goto C
	}
	if bl != dz {
		goto fq
	}
	dA = 1
	goto D
fr:
	y0 = m.G26
	if bm == y0 {
		goto bA
	}
	y1 = m.G14
	if bm == y1 {
		goto bA
	}
	y2 = m.G5
	if bm != y2 {
		goto ft
	}
bA:
	y3 = m.G26
	f8 = base.B2i32(bm == y3)
fu:
	jy = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jy {
		goto bB
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jz
	if jz != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bB:
	y5 = m.G1
	jA = 0
	if jA <= f8 {
		dA = f8
		goto D
	}
	iM = jA
	iN = y5 + 2244
	iO = f6
	goto bv
ft:
	y4 = m.Env.PyObject_IsTrue(m, bm)
	a = m.M
	f8 = y4
	goto fu
fo:
	ze = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zf = m.G33
	if ze != zf {
		goto fv
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jJ {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jJ + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	j = c
	goto bx
fp:
	jH = m.Env.PyErr_Occurred(m)
	a = m.M
	if jH == 0 {
		goto bC
	}
	y9 = m.G1
	za = m.G20
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	zc = m.Env.PyErr_GivenExceptionMatches(m, jH, zb)
	a = m.M
	if zc != 0 {
		goto fx
	}
	dg = y9 + 2244
	dh = 2925
	goto w
bC:
	zd = m.G1
	jI = Fn783(m, ga)
	a = m.M
	if jI != 0 {
		bL = jI
		goto aq
	}
	dg = zd + 2244
	dh = 2925
	goto w
fx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bC
fv:
	gb = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gb
	zg = m.G1
	if gb != 0 {
		j = gb
		goto bx
	}
	dg = zg + 2244
	dh = 2928
	goto w
fe:
	jL = 0 - jK
	goto ff
by:
	dK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	At = *(*int32)(unsafe.Add(a, uint32(dK)+92))
	gm = At
fy:
	ce = *(*int32)(unsafe.Add(a, uint32(gm)))
	if ce == 0 {
		goto fz
	}
	Au = m.G5
	if ce != Au {
		goto fA
	}
fz:
	kT = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	if kT != 0 {
		gm = kT
		goto fy
	}
	gn = 0
	cf = gn
	ac = gn
	ad = gn
fB:
	kW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kW {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = kW + 1
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	Aw = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	kX = m.Env.PyObject_VectorcallMethod(m, Ax, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kY {
		cg = kX
		goto fD
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kZ
	if kZ != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
fE:
	Ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cg = Ay
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if cg != 0 {
		goto fF
	}
	bq = 2937
fG:
	Az = m.G1
	if cg != 0 {
		goto fH
	}
	br = Az + 2244
fI:
	if cg == 0 {
		goto fJ
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < k0 {
		goto bD
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = k1
	if k1 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	k2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < k2 {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = k2 + 1
fK:
	if Q == 0 {
		goto at
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < k3 {
		goto at
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = k4
	if k4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
at:
	if ac == 0 {
		goto au
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < k5 {
		goto au
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = k6
	if k6 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
au:
	if cf == 0 {
		goto av
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < k7 {
		goto av
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = k8
	if k8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
av:
	if ad == 0 {
		goto aw
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < k9 {
		goto aw
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = la
	if la != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aw:
	if kS != 0 {
		i = l3
		goto bE
	}
	k = t
	l = l3
	h = R
	af = 0
	bU = dx
	bV = dy
ax:
	DO = m.G1
	co = 3005
	ot = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ot != -1 {
		goto fL
	}
	aR = DO + 2244
	aS = co
	aT = k
	aU = l
	aV = h
	goto h
fa:
	zl = m.Env.PyObject_GetAttr(m, c, jO)
	a = m.M
	bn = zl
	goto fb
fc:
	zn = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[81])))
	zo = m.G5
	if dD != zo {
		goto fM
	}
	zp = m.G5
	if bn != zp {
		goto E
	}
	dE = 1
F:
	ge = *(*int32)(unsafe.Add(a, uint32(b)+88))
	jT = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < jT {
		goto bF
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = jU
	if jU != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if dE != 0 {
		goto bG
	}
	jV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jV {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jV + 1
fN:
	jW = m.G1
	zB = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zB
	zC = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	jX = m.Env.PyObject_VectorcallMethod(m, zC, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jY {
		bQ = jX
		goto fO
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jZ
	if jZ != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
fP:
	zD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bQ = zD
fO:
	zE = m.G1
	if bQ != 0 {
		goto fQ
	}
	aR = zE + 2244
	aS = dC
	aT = t
	aU = Q
	aV = R
	goto h
fR:
	zA = m.Env.PyUnicode_Equal(m, bn, dD)
	a = m.M
	dE = base.B2i32(zA != 0)
	goto F
E:
	zt = m.G1
	bo = m.Env.PyObject_RichCompare(m, bn, dD, int32(2))
	a = m.M
	if bo != 0 {
		goto fS
	}
	aR = zt + 2244
	aS = dC
	aT = t
	aU = Q
	aV = R
	goto h
fM:
	gc = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	zq = m.G25
	if gc == zq {
		goto E
	}
	zr = m.G27
	if gc != zr {
		goto fT
	}
	if bn != dD {
		goto E
	}
	dE = 1
	goto F
fT:
	zs = m.G33
	if gc != zs {
		goto E
	}
	if bn != dD {
		goto fR
	}
	dE = 1
	goto F
fS:
	zu = m.G26
	if bo == zu {
		goto bH
	}
	zv = m.G14
	if bo == zv {
		goto bH
	}
	zw = m.G5
	if bo != zw {
		goto fU
	}
bH:
	zx = m.G26
	gd = base.B2i32(bo == zx)
fV:
	jQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jQ {
		goto bI
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jR
	if jR != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bI:
	zz = m.G1
	jS = 0
	if jS <= gd {
		dE = gd
		goto F
	}
	u = jS
	v = zz + 2244
	w = dC
	x = d
	y = e
	z = t
	A = Q
	B = R
	goto b
fU:
	zy = m.Env.PyObject_IsTrue(m, bo)
	a = m.M
	gd = zy
	goto fV
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	kS = dJ
	goto by
bJ:
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
	dJ = kR
	goto x
bK:
	Ae = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[84])))
	Af = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(Af)+72))
	if kz == 0 {
		goto fW
	}
	Ag = m.T0[kz].(func(*base.Module, int32, int32) int32)(m, cb, ky)
	a = m.M
	a0 = Ag
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	Ai = m.G1
	gj = 2932
	if a0 != 0 {
		goto fY
	}
	aR = Ai + 2244
	aS = gj
	aT = t
	aU = Q
	aV = R
	goto h
fZ:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j9
	ka = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[73])))
	gh = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[85])))
	zT = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	dG = m.Env.X_PyDict_GetItem_KnownHash(m, zS, gh, zT)
	a = m.M
	if dG == j9 {
		goto f0
	}
	kb = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < kb {
		bp = dG
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = kb + 1
	bp = dG
bL:
	zZ = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[84])))
	z0 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(z0)+72))
	if kf == 0 {
		goto f1
	}
	z1 = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, bp, ke)
	a = m.M
	aZ = z1
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	z3 = m.G1
	gi = 2935
	if aZ != 0 {
		goto f3
	}
	kg = 0
	p = b
	C = g
	D = c
	q = kg
	E = z3 + 2244
	F = f
	G = n
	H = gi
	r = kg
	s = bp
	I = d
	J = e
	K = t
	L = Q
	N = j
	O = o
	P = R
	goto a
bG:
	j5 = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[73])))
	gf = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[86])))
	zM = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	dF = m.Env.X_PyDict_GetItem_KnownHash(m, zL, gf, zM)
	a = m.M
	if dF == 0 {
		goto f4
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < j6 {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = j6 + 1
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dF
	cb = dF
	goto bK
fQ:
	zF = m.G26
	if bQ == zF {
		goto bM
	}
	zG = m.G14
	if bQ == zG {
		goto bM
	}
	zH = m.G5
	if bQ != zH {
		goto f6
	}
bM:
	zI = m.G26
	j2 = base.B2i32(bQ != zI)
	eQ = bQ
f7:
	j3 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < j3 {
		goto bN
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = j4
	if j4 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if j2 != 0 {
		goto fZ
	}
	goto bG
f6:
	zJ = m.G1
	j0 = 0
	j1 = m.Env.PyObject_IsTrue(m, bQ)
	a = m.M
	if !(j0 <= j1) {
		u = j0
		v = zJ + 2244
		w = dC
		x = d
		y = e
		z = t
		A = Q
		B = R
		goto b
	}
	zK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j2 = base.B2i32(j1 == 0)
	eQ = zK
	goto f7
f4:
	j7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j7 == 0 {
		goto bO
	}
	zN = m.G20
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	zP = m.Env.PyErr_GivenExceptionMatches(m, j7, zO)
	a = m.M
	if zP != 0 {
		goto f8
	}
	j8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j8
	zQ = m.G1
	u = j8
	v = zQ + 2244
	w = 2932
	x = d
	y = e
	z = t
	A = Q
	B = R
	goto b
bO:
	gg = Fn783(m, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gg
	zR = m.G1
	if gg != 0 {
		cb = gg
		goto bK
	}
	aR = zR + 2244
	aS = 2932
	aT = t
	aU = Q
	aV = R
	goto h
f8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bO
f0:
	kc = m.Env.PyErr_Occurred(m)
	a = m.M
	if kc == 0 {
		goto bP
	}
	zU = m.G1
	zV = m.G20
	zW = *(*int32)(unsafe.Add(a, uint32(zV)))
	zX = m.Env.PyErr_GivenExceptionMatches(m, kc, zW)
	a = m.M
	if zX != 0 {
		goto f9
	}
	aR = zU + 2244
	aS = 2935
	aT = t
	aU = Q
	aV = R
	goto h
bP:
	zY = m.G1
	kd = Fn783(m, gh)
	a = m.M
	if kd != 0 {
		bp = kd
		goto bL
	}
	aR = zY + 2244
	aS = 2935
	aT = t
	aU = Q
	aV = R
	goto h
f9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bP
f1:
	z2 = m.Env.PyObject_GetAttr(m, bp, ke)
	a = m.M
	aZ = z2
	goto f2
f3:
	kh = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kh {
		goto bQ
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ki
	if ki != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bQ:
	z4 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	z5 = m.G32
	if z4 == z5 {
		goto ga
	}
	cK = 0
	dH = aZ
	kn = bj
	ko = -2147483647
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cK
	z6 = Fn772(m, dH, kn, ko)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z6
	if cK == 0 {
		goto ay
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < kp {
		goto ay
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = kq
	if kq != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	kr = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < kr {
		goto bR
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = ks
	if ks != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bR:
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kt
	z7 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ca != 0 {
		goto gc
	}
	u = kt
	v = z7 + 2244
	w = gi
	x = d
	y = e
	z = t
	A = Q
	B = R
	goto b
ga:
	eR = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < kj {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = kj + 1
gd:
	kk = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < kk {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = kk + 1
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eS
	kl = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kl {
		goto bS
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = km
	if km != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bS:
	cK = eR
	dH = eS
	kn = b + 48
	ko = 2
	goto gb
gc:
	z8 = m.G26
	if ca == z8 {
		goto bT
	}
	z9 = m.G14
	if ca == z9 {
		goto bT
	}
	Aa = m.G5
	if ca != Aa {
		goto gf
	}
bT:
	Ab = m.G26
	eT = ca
	eU = base.B2i32(ca != Ab)
gg:
	kw = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < kw {
		dJ = eU
		goto x
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = kx
	if kx != 0 {
		dJ = eU
		goto x
	}
	kQ = eT
	kR = eU
	goto bJ
gf:
	Ac = m.G1
	ku = 0
	kv = m.Env.PyObject_IsTrue(m, ca)
	a = m.M
	if !(ku <= kv) {
		u = ku
		v = Ac + 2244
		w = gi
		x = d
		y = e
		z = t
		A = Q
		B = R
		goto b
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eT = Ad
	eU = base.B2i32(kv == 0)
	goto gg
fW:
	Ah = m.Env.PyObject_GetAttr(m, cb, ky)
	a = m.M
	a0 = Ah
	goto fX
fY:
	kA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kA {
		goto bU
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kB
	if kB != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bU:
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kC
	Aj = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Ak = m.G32
	if Aj == Ak {
		goto gh
	}
	bR = kC
	eV = -2147483647
	cc = a0
	eW = bj
az:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bR
	Al = Fn772(m, cc, eW, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Al
	if bR == 0 {
		goto aA
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kH {
		goto aA
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kI
	if kI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aA:
	kJ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < kJ {
		goto bV
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = kK
	if kK != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bV:
	kL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kL
	Am = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cd != 0 {
		goto gi
	}
	u = kL
	v = Am + 2244
	w = gj
	x = d
	y = e
	z = t
	A = Q
	B = R
	goto b
gh:
	cL = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	kD = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < kD {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = kD + 1
gj:
	kE = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kE {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = kE + 1
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cL
	gk = 2
	gl = b + 48
	kF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kF {
		bR = dI
		eV = gk
		cc = cL
		eW = gl
		goto az
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kG
	if kG != 0 {
		bR = dI
		eV = gk
		cc = cL
		eW = gl
		goto az
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	bR = dI
	eV = gk
	cc = cL
	eW = gl
	goto az
gi:
	An = m.G26
	if cd == An {
		goto bW
	}
	Ao = m.G14
	if cd == Ao {
		goto bW
	}
	Ap = m.G5
	if cd != Ap {
		goto gl
	}
bW:
	Aq = m.G26
	eX = cd
	eY = base.B2i32(cd != Aq)
gm:
	kO = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < kO {
		dJ = eY
		goto x
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = kP
	if kP != 0 {
		dJ = eY
		goto x
	}
	kQ = eX
	kR = eY
	goto bJ
gl:
	Ar = m.G1
	kM = 0
	kN = m.Env.PyObject_IsTrue(m, cd)
	a = m.M
	if !(kM <= kN) {
		u = kM
		v = Ar + 2244
		w = gj
		x = d
		y = e
		z = t
		A = Q
		B = R
		goto b
	}
	As = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eX = As
	eY = base.B2i32(kN == 0)
	goto gm
fA:
	kU = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kU {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = kU + 1
gn:
	gp = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < kV {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = kV + 1
gp:
	Av = m.Env.PyException_GetTraceback(m, ce)
	a = m.M
	cf = ce
	ac = gp
	ad = Av
	goto fB
fF:
	bq = dx
	goto fG
fH:
	br = dy
	goto fI
j:
	w3 = *(*int32)(unsafe.Add(a, uint32(dK)+92))
	fR = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(w3))) = cf
	if fR == 0 {
		goto aB
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < w4 {
		goto aB
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = w5
	if w5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
aB:
	if ac == 0 {
		goto aC
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < w6 {
		goto aC
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = w7
	if w7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aC:
	eK = 0
	if ad == eK {
		p = b
		C = g
		D = c
		q = eK
		E = aN
		F = f
		G = n
		H = aO
		r = aP
		s = aQ
		I = d
		J = e
		K = t
		L = Q
		N = j
		O = o
		P = R
		goto a
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < w8 {
		p = b
		C = g
		D = c
		q = eK
		E = aN
		F = f
		G = n
		H = aO
		r = aP
		s = aQ
		I = d
		J = e
		K = t
		L = Q
		N = j
		O = o
		P = R
		goto a
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = w9
	if w9 != 0 {
		p = b
		C = g
		D = c
		q = eK
		E = aN
		F = f
		G = n
		H = aO
		r = aP
		s = aQ
		I = d
		J = e
		K = t
		L = Q
		N = j
		O = o
		P = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	p = b
	C = g
	D = c
	q = eK
	E = aN
	F = f
	G = n
	H = aO
	r = aP
	s = aQ
	I = d
	J = e
	K = t
	L = Q
	N = j
	O = o
	P = R
	goto a
bX:
	aN = br
	aO = bq
	aP = 0
	aQ = cM
	goto j
aD:
	aN = iK
	aO = lC
	aP = 0
	aQ = bs
	goto j
e:
	w2 = 0
	p = b
	C = g
	D = c
	q = w2
	E = at
	F = f
	G = n
	H = au
	r = av
	s = w2
	I = aw
	J = ax
	K = ay
	L = az
	N = j
	O = o
	P = aA
	goto a
g:
	p = b
	C = g
	D = c
	q = aH
	E = aI
	F = f
	G = n
	H = aJ
	r = aK
	s = 0
	I = d
	J = aL
	K = cm
	L = i
	N = j
	O = o
	P = aM
	goto a
y:
	aH = eF
	aI = eG
	aJ = eH
	aK = 0
	aL = eI
	aM = eJ
	goto g
bY:
	w1 = 0
	p = b
	C = g
	D = c
	q = wY
	E = wZ
	F = f
	G = n
	H = 2964
	r = w1
	s = w1
	I = d
	J = bK
	K = cm
	L = i
	N = j
	O = o
	P = w0
	goto a
bZ:
	ba = g
	bb = f
	aW = n
	bc = d
	bd = wR
	be = wS
	bf = wT
	bg = wU
	bh = j
	bM = 0
	bN = wV
	bO = wW
	bP = wX
	goto i
l:
	wl = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < wl {
		goto b0
	}
	wm = wl + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = wm
	if wm != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	wn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < wn {
		goto b1
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = wo
	if wo != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if cH != 0 {
		eE = e
		goto b2
	}
	wp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = wp
	wq = m.G1
	K8 = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[73])))
	iD = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[87])))
	K9 = *(*int32)(unsafe.Add(a, uint32(iD)+12))
	eD = m.Env.X_PyDict_GetItem_KnownHash(m, K8, iD, K9)
	a = m.M
	if eD == wp {
		goto gq
	}
	wr = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < wr {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = wr + 1
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eD
	b7 = eD
gs:
	Lh = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	Li = m.G32
	if Lh == Li {
		goto gt
	}
	cI = b7
	fM = bj
	fN = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	Lj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Lj
	bK = Fn772(m, cI, fM, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	fO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if fO == 0 {
		goto aF
	}
	wy = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < wy {
		goto aF
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = wz
	if wz != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	wA = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < wA {
		goto b3
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = wB
	if wB != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
b3:
	wC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = wC
	Lk = m.G1
	Ll = m.G5
	if bK != 0 {
		goto gu
	}
	eF = wC
	eG = Lk + 2244
	eH = 2962
	eI = e
	eJ = Ll
	goto y
b4:
	bJ = ae
	cH = base.B2i32(wk < 1)
	goto l
aG:
	if eC == 0 {
		bJ = ae
		cH = gC
		goto l
	}
	if dW&2 != 0 {
		goto gv
	}
	wj = eC
gw:
	wk = wj
	goto b4
z:
	vO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = vO
	vP = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[73])))
	it = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[88])))
	KR = *(*int32)(unsafe.Add(a, uint32(it)+12))
	fJ = m.Env.X_PyDict_GetItem_KnownHash(m, KQ, it, KR)
	a = m.M
	if fJ == vO {
		goto gx
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < vQ {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = vQ + 1
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fJ
gz:
	KX = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[89])))
	KY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vV = *(*int32)(unsafe.Add(a, uint32(KY)+72))
	if vV == 0 {
		goto gA
	}
	KZ = m.T0[vV].(func(*base.Module, int32, int32) int32)(m, c, vU)
	a = m.M
	db = KZ
gB:
	K1 = m.G1
	if db != 0 {
		goto gC
	}
	wf = W
	wg = K1 + 2244
	wh = 2990
gD:
	wi = 0
	p = b
	C = g
	D = c
	q = wf
	E = wg
	F = f
	G = n
	H = wh
	r = wi
	s = wi
	I = d
	J = e
	K = V
	L = i
	N = j
	O = o
	P = bI
	goto a
A:
	KL = m.G5
	vL = *(*int32)(unsafe.Add(a, uint32(KL)))
	if 1073741823 < vL {
		goto gE
	}
	KM = m.G5
	*(*int32)(unsafe.Add(a, uint32(KM))) = vL + 1
gE:
	vM = *(*int32)(unsafe.Add(a, uint32(U)))
	KN = m.G5
	if 1073741823 < vM {
		bI = KN
		goto z
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = vN
	KO = m.G5
	if vN != 0 {
		bI = KO
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	KP = m.G5
	bI = KP
	goto z
c:
	bI = U
	goto z
d:
	J5 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(J5)+uint32(_consts[90])))
	J6 = m.G5
	if ez != J6 {
		goto gF
	}
	J7 = m.G5
	if f != J7 {
		goto G
	}
	goto A
b5:
	if vv == 0 {
		goto c
	}
	goto d
m:
	ba = g
	bb = f
	aW = n
	bc = cB
	bd = cC
	be = k
	bf = l
	bg = cD
	bh = j
	bM = cE
	bN = cF
	bO = bU
	bP = bV
	goto i
b6:
	JY = m.G1
	vo = 0
	vp = 3007
	cA = Fn1168(m, j, ey)
	a = m.M
	if cA != 0 {
		goto gG
	}
	u = vo
	v = JY + 2244
	w = vp
	x = d
	y = e
	z = k
	A = l
	B = h
	goto b
b7:
	oV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < oV {
		goto b8
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = oW
	if oW != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
b8:
	if oU == 0 {
		S = e
		goto aH
	}
	Ei = m.G1
	g2 = 3014
	oX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if oX != -1 {
		goto gH
	}
	u = X
	v = Ei + 2244
	w = g2
	x = d
	y = e
	z = k
	A = l
	B = h
	goto b
gI:
	Eg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Eh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if Eg-Eh != 0 {
		goto d
	}
	goto c
bE:
	Bj = m.G5
	if g == Bj {
		goto gJ
	}
	mi = 1
	Bk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Bk&mi == 0 {
		oq = t
		or = R
		os = mi
		goto b9
	}
gJ:
	mj = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[91])))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[92])))
	if mk < 1 {
		goto ca
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(e5)+16))
	if Bl != 16 {
		goto ca
	}
	ml = m.G1
	mm = mk + -1
	*(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[92]))) = mm
	dQ = *(*int32)(unsafe.Add(a, uint32(ml+908276+mm<<2)+uint32(_consts[93])))
	x6 = 0
	*(*int64)(unsafe.Add(a, uint32(dQ)+8)) = x6
	*(*int64)(unsafe.Add(a, uint32(dQ))) = x6
	Bm = m.Env.PyObject_Init(m, dQ, e5)
	a = m.M
	m.Env.PyObject_GC_Track(m, dQ)
	a = m.M
	ck = dQ
gK:
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = c
	mr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mr {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mr + 1
gL:
	Bo = m.G2
	dR = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[94])))
	Bq = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[95])))
	Br = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[96])))
	Bs = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[97])))
	Bt = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[98])))
	bt = Fn939(m, Bp, Bo+324, Bq, ck, Br, Bs, Bt)
	a = m.M
	if bt == 0 {
		dS = ck
		goto aI
	}
	ms = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ms {
		goto cb
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = mt
	if mt != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+60)))
	Bv = 1
	*(*uint8)(unsafe.Add(a, uint32(bt)+60)) = uint8(Bv)
	mu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mu
	if Bu == mu {
		goto gM
	}
	mv = m.G1
	Bw = m.G34
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)))
	m.Env.PyErr_SetString(m, Bx, mv+57650)
	a = m.M
	mw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mw
	u = mw
	v = mv + 2244
	w = 2951
	x = d
	y = e
	z = t
	A = i
	B = R
	goto b
fJ:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gq
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if eZ == gq {
		goto aJ
	}
	lb = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < lb {
		goto aJ
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = lc
	if lc != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
aJ:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
	AA = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(dK)+88))
	AB = m.G51
	le = 2937
	if ld == 0 {
		aN = AA + 2244
		aO = le
		aP = 0
		aQ = cM
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(AB)))
	if ch == bS {
		goto aK
	}
	AC = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(AC)+84))
	if lf&67108864 == 0 {
		goto gN
	}
	AD = Fn1041(m, ch, bS)
	a = m.M
	gu = AD
cc:
	if gu == 0 {
		goto bX
	}
aK:
	lk = m.G1
	Fn780(m, lk+5508, bq, br)
	a = m.M
	Fn941(m, dK, b+88, b+92, b+84)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[99])))
	AM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(AM)+72))
	if lm == 0 {
		goto gO
	}
	AN = m.T0[lm].(func(*base.Module, int32, int32) int32)(m, c, ll)
	a = m.M
	bs = AN
gP:
	AP = m.G1
	if bs != 0 {
		goto gQ
	}
	aN = AP + 2244
	aO = 2941
	aP = 0
	aQ = cM
	goto j
gN:
	AE = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	AF = *(*int32)(unsafe.Add(a, uint32(AE)+84))
	if -1 < AF {
		goto H
	}
	if -1 < lf {
		goto H
	}
	AG = *(*int32)(unsafe.Add(a, uint32(ch)+84))
	if AG&1073741824 == 0 {
		goto H
	}
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+87)))
	if AH&64 == 0 {
		goto H
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ch)+172))
	if gr == 0 {
		goto gR
	}
	AI = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(gr)+8))
	if 1 <= lg {
		goto gS
	}
	aN = AI + 2244
	aO = le
	aP = 0
	aQ = cM
	goto j
H:
	AL = m.Env.PyErr_GivenExceptionMatches(m, ch, bS)
	a = m.M
	gu = AL
	goto cc
gR:
	gt = ch
gT:
	if gt == 0 {
		goto gU
	}
	lj = *(*int32)(unsafe.Add(a, uint32(gt)+128))
	if lj != bS {
		gt = lj
		goto gT
	}
	goto aK
gS:
	gs = gr + 16
	lh = lg
gV:
	AJ = *(*int32)(unsafe.Add(a, uint32(gs)))
	if AJ == bS {
		goto aK
	}
	li = lh + -1
	if li != 0 {
		gs = gs + 4
		lh = li
		goto gV
	}
	goto bX
gU:
	AK = m.G23
	gu = base.B2i32(bS == AK)
	goto cc
gO:
	AO = m.Env.PyObject_GetAttr(m, c, ll)
	a = m.M
	bs = AO
	goto gP
gQ:
	ln = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[100])))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[101])))
	if lo < 1 {
		goto cd
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(e0)+16))
	if AQ != 16 {
		goto cd
	}
	lp = m.G1
	lq = lo + -1
	*(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[101]))) = lq
	dL = *(*int32)(unsafe.Add(a, uint32(lp+908276+lq<<2)+uint32(_consts[102])))
	x5 = 0
	*(*int64)(unsafe.Add(a, uint32(dL)+8)) = x5
	*(*int64)(unsafe.Add(a, uint32(dL))) = x5
	AR = m.Env.PyObject_Init(m, dL, e0)
	a = m.M
	m.Env.PyObject_GC_Track(m, dL)
	a = m.M
	ci = dL
gW:
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = bs
	lv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lv {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = lv + 1
gX:
	AT = m.G2
	dM = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[94])))
	AV = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[103])))
	AW = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[96])))
	AX = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[97])))
	AY = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[98])))
	a1 = Fn939(m, AU, AT+323, AV, ci, AW, AX, AY)
	a = m.M
	if a1 == 0 {
		dN = ci
		goto aL
	}
	lw = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < lw {
		goto ce
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = lx
	if lx != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ce:
	ly = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ly {
		goto cf
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = lz
	if lz != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cf:
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+60)))
	A0 = 1
	*(*uint8)(unsafe.Add(a, uint32(a1)+60)) = uint8(A0)
	lA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lA
	if AZ != lA {
		lB = m.G1
		A1 = m.G34
		A2 = *(*int32)(unsafe.Add(a, uint32(A1)))
		m.Env.PyErr_SetString(m, A2, lB+57650)
		a = m.M
		aN = lB + 2244
		aO = 2940
		aP = a1
		aQ = cM
		goto j
	}
	A5 = m.G5
	A6 = Fn796(m, a1, A5, b+48)
	a = m.M
	lH = 0
	*(*uint8)(unsafe.Add(a, uint32(a1)+60)) = uint8(lH)
	A7 = m.G1
	lI = 2940
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a2 != 0 {
		goto gY
	}
	aN = A7 + 2244
	aO = lI
	aP = a1
	aQ = lH
	goto j
aL:
	lC = 2940
	lD = m.G1
	lE = lD + 2244
	Fn780(m, lD+33689, lC, lE)
	a = m.M
	lF = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < lF {
		iK = lE
		goto aD
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = lG
	A3 = m.G1
	if lG == 0 {
		goto gZ
	}
	iK = A3 + 2244
	goto aD
cd:
	AS = *(*int32)(unsafe.Add(a, uint32(e0)+152))
	lr = m.T0[AS].(func(*base.Module, int32, int32) int32)(m, e0, 0)
	a = m.M
	if lr != 0 {
		ci = lr
		goto gW
	}
	ls = m.G5
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < lt {
		dN = ls
		goto aL
	}
	lu = m.G5
	*(*int32)(unsafe.Add(a, uint32(lu))) = lt + 1
	dN = lu
	goto aL
gZ:
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	A4 = m.G1
	iK = A4 + 2244
	goto aD
gY:
	lJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < lJ {
		goto cg
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = lK
	if lK != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cg:
	A8 = m.G26
	if a2 == A8 {
		goto ch
	}
	A9 = m.G14
	if a2 == A9 {
		goto ch
	}
	Ba = m.G5
	if a2 != Ba {
		goto g0
	}
ch:
	Bb = m.G26
	lN = base.B2i32(a2 == Bb)
g1:
	lO = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lO {
		goto ci
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lP
	if lP != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ci:
	if lN == 0 {
		goto g2
	}
	Bd = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[90])))
	lQ = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < lQ {
		dO = gv
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = lQ + 1
	Be = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[90])))
	dO = Bf
g3:
	if Q == 0 {
		cj = dO
		goto q
	}
	lR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lR {
		cj = dO
		goto q
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lS
	if lS == 0 {
		lW = dO
		goto cj
	}
	cj = dO
q:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if e1 == 0 {
		goto aM
	}
	lX = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < lX {
		goto aM
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = lY
	if lY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
aM:
	lZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lZ
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if e2 == lZ {
		goto aN
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < l5 {
		goto aN
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = l6
	if l6 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
aN:
	l7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l7
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if e3 == l7 {
		goto aO
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < l8 {
		goto aO
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = l9
	if l9 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
aO:
	ma = *(*int32)(unsafe.Add(a, uint32(dK)+92))
	e4 = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = cf
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mb
	if e4 == mb {
		goto aP
	}
	mc = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < mc {
		goto aP
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = md
	if md != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
aP:
	if ac == 0 {
		goto aQ
	}
	me = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < me {
		goto aQ
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mf
	if mf != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aQ:
	if ad == 0 {
		goto aR
	}
	mg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < mg {
		goto aR
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = mh
	if mh != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aR:
	i = cj
	goto bE
g0:
	Bc = m.G1
	lL = 0
	lM = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	if lL <= lM {
		lN = lM
		goto g1
	}
	aN = Bc + 2244
	aO = lI
	aP = lL
	aQ = a2
	goto j
cj:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	cj = lW
	goto q
g2:
	Bg = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[104])))
	lT = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < lT {
		dP = gw
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = lT + 1
	Bh = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[104])))
	dP = Bi
g4:
	if Q == 0 {
		cj = dP
		goto q
	}
	lU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lU {
		cj = dP
		goto q
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lV
	if lV != 0 {
		cj = dP
		goto q
	}
	lW = dP
	goto cj
b9:
	k = oq
	l = i
	h = or
	af = os
	bU = bq
	bV = br
	goto ax
gM:
	BA = m.G5
	BB = Fn796(m, bt, BA, b+48)
	a = m.M
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(bt)+60)) = uint8(W)
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a3
	BC = m.G1
	mC = 2951
	if a3 != 0 {
		goto g5
	}
	u = W
	v = BC + 2244
	w = mC
	x = d
	y = e
	z = t
	A = i
	B = R
	goto b
aI:
	gx = 2951
	mx = m.G1
	Fn780(m, mx+33689, gx, mx+2244)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < my {
		goto ck
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = mz
	if mz != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	mA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mA
	By = m.G1
	u = mA
	v = By + 2244
	w = gx
	x = d
	y = e
	z = t
	A = i
	B = R
	goto b
ca:
	Bn = *(*int32)(unsafe.Add(a, uint32(e5)+152))
	mn = m.T0[Bn].(func(*base.Module, int32, int32) int32)(m, e5, 0)
	a = m.M
	if mn != 0 {
		ck = mn
		goto gK
	}
	mo = m.G5
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < mp {
		dS = mo
		goto aI
	}
	mq = m.G5
	*(*int32)(unsafe.Add(a, uint32(mq))) = mp + 1
	dS = mq
	goto aI
ck:
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mB
	Bz = m.G1
	u = mB
	v = Bz + 2244
	w = gx
	x = d
	y = e
	z = t
	A = i
	B = R
	goto b
g5:
	mD = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mD {
		goto cl
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mE
	if mE != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	BD = m.G26
	if a3 == BD {
		goto cm
	}
	BE = m.G14
	if a3 == BE {
		goto cm
	}
	BF = m.G5
	if a3 != BF {
		goto g6
	}
cm:
	BG = m.G26
	mH = base.B2i32(a3 == BG)
g7:
	mI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < mI {
		goto cn
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = mJ
	if mJ != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cn:
	mK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mK
	if mH == mK {
		V = t
		U = R
		goto aS
	}
	BI = m.G5
	mL = *(*int32)(unsafe.Add(a, uint32(BI)))
	if 1073741823 < mL {
		goto g8
	}
	BJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(BJ))) = mL + 1
g8:
	mM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < mM {
		goto co
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = mN
	if mN != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
co:
	BK = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[105])))
	BL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mP = *(*int32)(unsafe.Add(a, uint32(BL)+72))
	if mP == 0 {
		goto g9
	}
	BM = m.T0[mP].(func(*base.Module, int32, int32) int32)(m, c, mO)
	a = m.M
	aB = BM
ha:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	BO = m.G1
	BP = m.G5
	mQ = 2956
	if aB != 0 {
		goto hb
	}
	u = W
	v = BO + 2244
	w = mQ
	x = d
	y = e
	z = t
	A = i
	B = BP
	goto b
g6:
	BH = m.G1
	mF = 0
	mG = m.Env.PyObject_IsTrue(m, a3)
	a = m.M
	if mF <= mG {
		mH = mG
		goto g7
	}
	at = BH + 2244
	au = mC
	av = mF
	aw = d
	ax = e
	ay = t
	az = i
	aA = R
	goto e
cp:
	n1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < n1 {
		goto cq
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = n2
	if n2 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cq:
	n3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n3
	if n0 == n3 {
		goto hc
	}
	n4 = m.G5
	if U == n4 {
		bI = n4
		goto z
	}
	dY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	C8 = m.G25
	if dY != C8 {
		goto hd
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C9 = m.G25
	if n5 != C9 {
		goto he
	}
	LO = *(*float64)(unsafe.Add(a, uint32(i)+8))
	LP = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(LO, LP) != 0 {
		goto d
	}
	goto c
hf:
	C6 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	C7 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	eC = C6 - C7
	goto aG
hg:
	CW = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[106])))
	CX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(CX)+72))
	if nW == 0 {
		goto hh
	}
	CY = m.T0[nW].(func(*base.Module, int32, int32) int32)(m, c, nV)
	a = m.M
	aD = CY
hi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	C0 = m.G1
	nX = 2977
	if aD != 0 {
		goto hj
	}
	u = W
	v = C0 + 2244
	w = nX
	x = d
	y = e
	z = V
	A = i
	B = U
	goto b
hk:
	gK = m.Env.PySequence_List(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gK
	CU = m.G1
	nP = 2974
	if gK != 0 {
		goto hl
	}
	u = W
	v = CU + 2244
	w = nP
	x = d
	y = e
	z = V
	A = i
	B = U
	goto b
hm:
	Cx = m.G1
	ny = m.Env.PyObject_Size(m, cm)
	a = m.M
	Cy = m.G5
	cn = 2960
	if ny != -1 {
		goto hn
	}
	aH = 0
	aI = Cx + 2244
	aJ = cn
	aK = aC
	aL = e
	aM = Cy
	goto g
aS:
	nw = m.G1
	nx = 0
	Cv = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[80])))
	Cw = m.Env.PyObject_HasAttrWithError(m, c, Cv)
	a = m.M
	switch Cw + 1 {
	case 0:
		p = b
		C = g
		D = c
		q = W
		E = nw + 2244
		F = f
		G = n
		H = 2972
		r = nx
		s = nx
		I = d
		J = e
		K = V
		L = i
		N = j
		O = o
		P = U
		goto a
	case 1:
		goto hk
	default:
		goto hg
	}
g9:
	BN = m.Env.PyObject_GetAttr(m, c, mO)
	a = m.M
	aB = BN
	goto ha
hb:
	BQ = m.G26
	if aB == BQ {
		goto cr
	}
	BR = m.G14
	if aB == BR {
		goto cr
	}
	BS = m.G5
	if aB != BS {
		goto ho
	}
cr:
	BT = m.G26
	mT = base.B2i32(aB == BT)
hp:
	mU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mU {
		goto cs
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mV
	if mV != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cs:
	mW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mW
	BW = m.G5
	if mT == mW {
		V = t
		U = BW
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	mX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mX {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mX + 1
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	BX = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dT
	if dT == 0 {
		goto hr
	}
	mY = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < mY {
		mZ = dT
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = mY + 1
	BY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	mZ = BY
hs:
	BZ = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[108])))
	cl = m.Env.PyObject_VectorcallMethod(m, B0, b+48, int32(-2147483647), mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cl
	m0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m0 {
		goto ct
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = m1
	if m1 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	gy = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m2 = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < m2 {
		goto cu
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = m3
	if m3 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if cl != 0 {
		goto ht
	}
hr:
	B1 = m.G1
	B2 = m.G5
	u = W
	v = B1 + 2244
	w = 2957
	x = d
	y = e
	z = t
	A = i
	B = B2
	goto b
ho:
	BU = m.G1
	mR = 0
	mS = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	BV = m.G5
	if mR <= mS {
		mT = mS
		goto hp
	}
	at = BU + 2244
	au = mQ
	av = mR
	aw = d
	ax = e
	ay = t
	az = i
	aA = BV
	goto e
ht:
	B3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[109])))
	B4 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(B4)+72))
	if m5 == 0 {
		goto hu
	}
	B5 = m.T0[m5].(func(*base.Module, int32, int32) int32)(m, l4, m4)
	a = m.M
	e6 = B5
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e6
	B7 = m.G1
	B8 = m.G5
	e7 = 2957
	if e6 != 0 {
		goto hw
	}
	u = W
	v = B7 + 2244
	w = e7
	x = d
	y = e
	z = t
	A = i
	B = B8
	goto b
hu:
	B6 = m.Env.PyObject_GetAttr(m, l4, m4)
	a = m.M
	e6 = B6
	goto hv
hw:
	B9 = m.G1
	m6 = m.Env.PyObject_Size(m, e6)
	a = m.M
	Ca = m.G5
	if m6 == -1 {
		u = W
		v = B9 + 2244
		w = e7
		x = d
		y = e
		z = t
		A = i
		B = Ca
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m7 = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < m7 {
		goto cv
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = m8
	if m8 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
cv:
	m9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = m9
	na = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(na)+56))
	if gA == m9 {
		goto cw
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	if Cb == 0 {
		goto cw
	}
	nb = 0
	dU = m.Env.PyLong_FromSsize_t(m, nb-m6)
	a = m.M
	if dU == nb {
		goto aT
	}
	nc = m.G5
	dV = m.Env.PySlice_New(m, nc, dU, nc)
	a = m.M
	nd = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < nd {
		goto cx
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = ne
	if ne != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
cx:
	if dV == 0 {
		goto aT
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	nf = m.T0[Cc].(func(*base.Module, int32, int32) int32)(m, cl, dV)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ng {
		goto cy
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = nh
	if nh != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = nf
	Cd = m.G1
	Ce = m.G5
	if nf == 0 {
		u = W
		v = Cd + 2244
		w = e7
		x = d
		y = e
		z = t
		A = i
		B = Ce
		goto b
	}
	nj = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < nj {
		goto cz
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = nk
	if nk != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
cz:
	nl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nl
	cm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == nl {
		goto aU
	}
	nm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nm {
		goto aU
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = nn
	if nn != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aU:
	no = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = no
	Cm = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[109])))
	Cn = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	nq = *(*int32)(unsafe.Add(a, uint32(Cn)+72))
	if nq == no {
		goto hx
	}
	Co = m.T0[nq].(func(*base.Module, int32, int32) int32)(m, l4, np)
	a = m.M
	e8 = Co
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e8
	Cq = m.G1
	Cr = m.G5
	nr = 2958
	if e8 != 0 {
		goto hz
	}
	eF = W
	eG = Cq + 2244
	eH = nr
	eI = e
	eJ = Cr
	goto y
aT:
	ni = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ni
	Ck = m.G1
	Cl = m.G5
	u = ni
	v = Ck + 2244
	w = e7
	x = d
	y = e
	z = t
	A = i
	B = Cl
	goto b
cw:
	Cf = *(*int32)(unsafe.Add(a, uint32(na)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Cf
	Cg = m.G1
	Ch = m.G16
	Ci = *(*int32)(unsafe.Add(a, uint32(Ch)))
	Cj = m.Env.PyErr_Format(m, Ci, Cg+71107, b+32)
	a = m.M
	goto aT
hx:
	Cp = m.Env.PyObject_GetAttr(m, l4, np)
	a = m.M
	e8 = Cp
	goto hy
hz:
	Cs = m.G1
	aC = 0
	ns = m.Env.PySequence_Contains(m, cm, e8)
	a = m.M
	Ct = m.G5
	if !(aC <= ns) {
		aH = 0
		aI = Cs + 2244
		aJ = nr
		aK = aC
		aL = e
		aM = Ct
		goto g
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	nt = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < nt {
		goto cA
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = nu
	if nu != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
cA:
	nv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = nv
	Cu = m.G5
	if ns == nv {
		goto hm
	}
	V = cm
	U = Cu
	goto aS
hn:
	nz = m.Env.PyLong_FromSsize_t(m, ny)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = nz
	Cz = m.G1
	CA = m.G5
	if nz == 0 {
		aH = 0
		aI = Cz + 2244
		aJ = cn
		aK = aC
		aL = e
		aM = CA
		goto g
	}
	cN = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	CB = m.G1
	CC = m.G5
	if cN == 0 {
		aH = 0
		aI = CB + 2244
		aJ = cn
		aK = aC
		aL = e
		aM = CC
		goto g
	}
	CD = m.G1
	nA = m.Env.PyObject_Size(m, cN)
	a = m.M
	CE = m.G5
	if nA == -1 {
		aH = 0
		aI = CD + 2244
		aJ = cn
		aK = aC
		aL = e
		aM = CE
		goto g
	}
	nB = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < nB {
		goto cB
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = nC
	if nC != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
cB:
	cO = m.Env.PyLong_FromSsize_t(m, nA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cO
	CF = m.G1
	CG = m.G5
	if cO == 0 {
		aH = 0
		aI = CF + 2244
		aJ = cn
		aK = aC
		aL = e
		aM = CG
		goto g
	}
	ak = Fn1156(m, l2, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	CH = m.G1
	CI = m.G5
	if ak == 0 {
		aH = 0
		aI = CH + 2244
		aJ = cn
		aK = aC
		aL = e
		aM = CI
		goto g
	}
	nD = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < nD {
		goto cC
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = nE
	if nE != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	CJ = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if CJ == ae {
		goto cD
	}
	gC = 1
	if ae == ak {
		bJ = ae
		cH = gC
		goto l
	}
	nF = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	CK = m.G27
	if nF != CK {
		goto hA
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if dW != gD {
		goto hB
	}
	dX = int32(uint32(dW) >> 3)
hC:
	if dX == 0 {
		bJ = ae
		cH = gC
		goto l
	}
	if dX == 1 {
		goto hf
	}
	nL = dX << 2
	nM = 8
	gF = ae + nL + nM
	gG = dX
	gH = ak + nL + nM
hD:
	CL = *(*int32)(unsafe.Add(a, uint32(gF)))
	CM = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = CL - CM
	if uint32(gG) < 2 {
		eC = gI
		goto aG
	}
	nN = -4
	if gI == 0 {
		gF = gF + nN
		gG = gG + -1
		gH = gH + nN
		goto hD
	}
	eC = gI
	goto aG
cE:
	CR = m.G1
	nO = 0
	CS = m.G5
	if nO <= gJ {
		goto hE
	}
	eF = nO
	eG = CR + 2244
	eH = cn
	eI = e
	eJ = CS
	goto y
cD:
	CP = m.Env.PyObject_RichCompare(m, ae, ak, int32(4))
	a = m.M
	CQ = Fn963(m, CP)
	a = m.M
	gJ = CQ
	goto cE
hA:
	CN = m.G25
	if nF != CN {
		goto cD
	}
	CO = Fn1163(m, ae, ak)
	a = m.M
	gJ = CO
	goto cE
hB:
	nG = 3
	gE = dW & nG
	nH = gD & nG
	if !(uint32(gE) <= uint32(nH)) {
		bJ = ae
		cH = 1
		goto l
	}
	if !(uint32(nH) <= uint32(gE)) {
		bJ = ae
		cH = 0
		goto l
	}
	nI = 3
	nJ = int32(uint32(dW) >> (uint(nI) % 32))
	nK = (nJ - int32(uint32(gD)>>(uint(nI)%32))) * (1 - gE)
	if nK != 0 {
		wk = nK
		goto b4
	}
	dX = nJ
	goto hC
hE:
	CT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bJ = CT
	cH = base.B2i32(gJ == 0)
	goto l
hl:
	gL = m.Env.PyNumber_Add(m, gK, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gL
	CV = m.G1
	if gL == 0 {
		u = W
		v = CV + 2244
		w = nP
		x = d
		y = e
		z = V
		A = i
		B = U
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	nQ = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < nQ {
		goto cF
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = nR
	if nR != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	nS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < nS {
		goto cG
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = nT
	if nT != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cG:
	nU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nU
	ba = g
	bb = f
	aW = gL
	bc = d
	bd = e
	be = V
	bf = i
	bg = U
	bh = j
	bM = aj
	bN = nU
	bO = bq
	bP = br
	goto i
hh:
	CZ = m.Env.PyObject_GetAttr(m, c, nV)
	a = m.M
	aD = CZ
	goto hi
hj:
	C1 = m.G26
	if aD == C1 {
		goto cH
	}
	C2 = m.G14
	if aD == C2 {
		goto cH
	}
	C3 = m.G5
	if aD != C3 {
		goto hF
	}
cH:
	C4 = m.G26
	n0 = base.B2i32(aD == C4)
	goto cp
hF:
	C5 = m.G1
	nY = 0
	nZ = m.Env.PyObject_IsTrue(m, aD)
	a = m.M
	if nY <= nZ {
		n0 = nZ
		goto cp
	}
	at = C5 + 2244
	au = nX
	av = nY
	aw = d
	ax = e
	ay = V
	az = i
	aA = U
	goto e
hc:
	DJ = m.G5
	on = *(*int32)(unsafe.Add(a, uint32(DJ)))
	if 1073741823 < on {
		goto hG
	}
	DK = m.G5
	*(*int32)(unsafe.Add(a, uint32(DK))) = on + 1
hG:
	oo = *(*int32)(unsafe.Add(a, uint32(U)))
	DL = m.G5
	gS = 0
	if oo <= 1073741823 {
		goto hH
	}
	k = V
	l = i
	h = DL
	af = gS
	bU = bq
	bV = br
	goto ax
n:
	DI = m.G1
	om = 0
	if om <= bT {
		vv = bT
		goto b5
	}
	at = DI + 2244
	au = 2981
	av = om
	aw = d
	ax = e
	ay = V
	az = i
	aA = U
	goto e
r:
	DC = m.G1
	bv = m.Env.PyObject_RichCompare(m, i, f, int32(3))
	a = m.M
	if bv != 0 {
		goto hI
	}
	u = W
	v = DC + 2244
	w = 2981
	x = d
	y = e
	z = V
	A = i
	B = U
	goto b
hd:
	Dc = m.G27
	if dY != Dc {
		goto hJ
	}
	if i == f {
		goto c
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Dd = m.G27
	if n6 != Dd {
		goto hK
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e9 != gN {
		goto hL
	}
	dZ = int32(uint32(e9) >> 3)
hM:
	if dZ == 0 {
		goto c
	}
	if dZ == 1 {
		goto gI
	}
	ob = dZ << 2
	oc = 8
	gO = i + ob + oc
	gP = dZ
	gQ = f + ob + oc
hN:
	De = *(*int32)(unsafe.Add(a, uint32(gO)))
	Df = *(*int32)(unsafe.Add(a, uint32(gQ)))
	od = De - Df
	if uint32(gP) < 2 {
		goto hO
	}
	oe = -4
	if od == 0 {
		gO = gO + oe
		gP = gP + -1
		gQ = gQ + oe
		goto hN
	}
hO:
	if od != 0 {
		goto d
	}
	goto c
he:
	Da = m.G27
	if n5 != Da {
		goto r
	}
	Db = Fn1039(m, i, f)
	a = m.M
	bT = Db
	goto n
hJ:
	Do = m.G33
	if dY != Do {
		goto hP
	}
	if i == f {
		goto c
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Dq = m.G33
	if Dp != Dq {
		goto r
	}
	Dr = m.Env.PyUnicode_Equal(m, i, f)
	a = m.M
	if Dr == 0 {
		goto d
	}
	goto c
hK:
	Dg = m.G25
	if n6 != Dg {
		goto r
	}
	eM = *(*float64)(unsafe.Add(a, uint32(f)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(gR) {
		goto hQ
	}
	Dh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if base.F64_eq(eM, base.F64_convert_i32_s(Dh*(1-gR&3))) != 0 {
		goto c
	}
	goto d
hL:
	n7 = 3
	n8 = e9 & n7
	if n8 != gN&n7 {
		goto d
	}
	n9 = 3
	oa = int32(uint32(e9) >> (uint(n9) % 32))
	if base.B2i32(oa-int32(uint32(gN)>>(uint(n9)%32)) != 0)&base.B2i32(n8 != 1) != 0 {
		goto d
	}
	dZ = oa
	goto hM
hQ:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(eM)<<1) {
		goto d
	}
	of = gR & 3
	if base.F64_ge(eM, float64(0)) == 0 {
		goto hR
	}
	if 1 < uint32(of) {
		goto d
	}
	if base.F64_lt(eM, float64(1.073741824e+09)) != 0 {
		goto d
	}
hS:
	Di = m.G1
	bu = m.Env.PyObject_RichCompare(m, i, f, int32(3))
	a = m.M
	if bu != 0 {
		goto hT
	}
	u = W
	v = Di + 2244
	w = 2981
	x = d
	y = e
	z = V
	A = i
	B = U
	goto b
hR:
	if of == 0 {
		goto d
	}
	if base.F64_gt(eM, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto hS
hT:
	Dj = m.G26
	if bu == Dj {
		goto cI
	}
	Dk = m.G14
	if bu == Dk {
		goto cI
	}
	Dl = m.G5
	if bu != Dl {
		goto hU
	}
cI:
	Dm = m.G26
	fa = base.B2i32(bu == Dm)
hV:
	og = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < og {
		bT = fa
		goto n
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = oh
	if oh != 0 {
		bT = fa
		goto n
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	bT = fa
	goto n
hU:
	Dn = m.Env.PyObject_IsTrue(m, bu)
	a = m.M
	fa = Dn
	goto hV
hP:
	Ds = m.G42
	if dY != Ds {
		goto hW
	}
	if i == f {
		goto c
	}
	oi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Dt = m.G42
	if oi != Dt {
		goto hX
	}
	Du = Fn1164(m, i, f)
	a = m.M
	if Du != 0 {
		goto d
	}
	goto c
hW:
	Dx = m.G38
	if dY != Dx {
		goto r
	}
	if i == f {
		goto c
	}
	oj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Dy = m.G38
	if oj != Dy {
		goto hY
	}
	Dz = Fn1166(m, i, f)
	a = m.M
	if Dz != 0 {
		goto d
	}
	goto c
hX:
	Dv = m.G38
	if oi != Dv {
		goto r
	}
	Dw = Fn1165(m, i, f)
	a = m.M
	if Dw != 0 {
		goto d
	}
	goto c
hY:
	DA = m.G42
	if oj != DA {
		goto r
	}
	DB = Fn1167(m, i, f)
	a = m.M
	vv = DB
	goto b5
hI:
	DD = m.G26
	if bv == DD {
		goto cJ
	}
	DE = m.G14
	if bv == DE {
		goto cJ
	}
	DF = m.G5
	if bv != DF {
		goto hZ
	}
cJ:
	DG = m.G26
	fb = base.B2i32(bv == DG)
h0:
	ok = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ok {
		bT = fb
		goto n
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ol
	if ol != 0 {
		bT = fb
		goto n
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	bT = fb
	goto n
hZ:
	DH = m.Env.PyObject_IsTrue(m, bv)
	a = m.M
	fb = DH
	goto h0
hH:
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = op
	DM = m.G5
	if op != 0 {
		k = V
		l = i
		h = DM
		af = gS
		bU = bq
		bV = br
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	DN = m.G5
	oq = V
	or = DN
	os = gS
	goto b9
fL:
	cP = m.Env.PyLong_FromSsize_t(m, ot)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cP
	DP = m.G1
	if cP == 0 {
		aR = DP + 2244
		aS = co
		aT = k
		aU = l
		aV = h
		goto h
	}
	gT = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gT
	DQ = m.G1
	if gT == 0 {
		aR = DQ + 2244
		aS = co
		aT = k
		aU = l
		aV = h
		goto h
	}
	DR = m.G1
	ou = m.Env.PyObject_Size(m, gT)
	a = m.M
	if ou == -1 {
		aR = DR + 2244
		aS = co
		aT = k
		aU = l
		aV = h
		goto h
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ov = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < ov {
		goto cK
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = ow
	if ow != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
cK:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gV
	gW = m.Env.PyLong_FromSsize_t(m, ou)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gW
	DS = m.G1
	if gW == 0 {
		u = gV
		v = DS + 2244
		w = co
		x = d
		y = e
		z = k
		A = l
		B = h
		goto b
	}
	DT = m.G1
	cQ = Fn1156(m, l2, gW)
	a = m.M
	if cQ == 0 {
		u = gV
		v = DT + 2244
		w = co
		x = d
		y = e
		z = k
		A = l
		B = h
		goto b
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ox = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < ox {
		goto cL
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = oy
	if oy != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
cL:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gY
	DU = m.G1
	oz = Fn1157(m, cP, cQ)
	a = m.M
	if !(gY <= oz) {
		p = b
		C = g
		D = c
		q = gY
		E = DU + 2244
		F = f
		G = n
		H = co
		r = cQ
		s = 0
		I = d
		J = e
		K = k
		L = l
		N = j
		O = o
		P = h
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < oA {
		goto cM
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = oB
	if oB != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	oC = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < oC {
		goto cN
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = oD
	if oD != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
cN:
	if oz == 0 {
		goto h1
	}
	DV = m.G1
	oE = 0
	gZ = 3006
	cR = Fn948(m, l1, -1, 1)
	a = m.M
	if cR != 0 {
		goto h2
	}
	u = oE
	v = DV + 2244
	w = gZ
	x = d
	y = e
	z = k
	A = l
	B = h
	goto b
h1:
	D6 = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[105])))
	D7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(D7)+72))
	if oQ == 0 {
		goto h3
	}
	D8 = m.T0[oQ].(func(*base.Module, int32, int32) int32)(m, c, oP)
	a = m.M
	aE = D8
h4:
	Ea = m.G1
	X = 0
	oR = 3013
	if aE != 0 {
		goto h5
	}
	u = X
	v = Ea + 2244
	w = oR
	x = d
	y = e
	z = k
	A = l
	B = h
	goto b
h2:
	cS = m.Env.PyNumber_InPlaceAdd(m, cR, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cS
	DW = m.G1
	if cS == 0 {
		p = b
		C = g
		D = c
		q = oE
		E = DW + 2244
		F = f
		G = n
		H = gZ
		r = cR
		s = 0
		I = d
		J = e
		K = k
		L = l
		N = j
		O = o
		P = h
		goto a
	}
	oF = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < oF {
		goto cO
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = oG
	if oG != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
cO:
	oH = 0
	DX = Fn1016(m, l1, -1, cS, 1)
	a = m.M
	DY = m.G1
	if !(oH <= DX) {
		u = oH
		v = DY + 2244
		w = gZ
		x = d
		y = e
		z = k
		A = l
		B = h
		goto b
	}
	oI = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < oI {
		goto cP
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = oJ
	if oJ != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
cP:
	oK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oK
	if aj == oK {
		wR = e
		wS = k
		wT = l
		wU = h
		wV = af
		wW = bU
		wX = bV
		goto bZ
	}
	oL = m.G1
	DZ = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[73])))
	g0 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[110])))
	D0 = *(*int32)(unsafe.Add(a, uint32(g0)+12))
	d0 = m.Env.X_PyDict_GetItem_KnownHash(m, DZ, g0, D0)
	a = m.M
	if d0 == 0 {
		goto h6
	}
	oM = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < oM {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = oM + 1
h7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d0
	ey = d0
	goto b6
h6:
	oN = m.Env.PyErr_Occurred(m)
	a = m.M
	if oN == 0 {
		goto cQ
	}
	D1 = m.G20
	D2 = *(*int32)(unsafe.Add(a, uint32(D1)))
	D3 = m.Env.PyErr_GivenExceptionMatches(m, oN, D2)
	a = m.M
	if D3 != 0 {
		goto h8
	}
	oO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oO
	D4 = m.G1
	u = oO
	v = D4 + 2244
	w = 3007
	x = d
	y = e
	z = k
	A = l
	B = h
	goto b
cQ:
	g1 = Fn783(m, g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g1
	D5 = m.G1
	if g1 != 0 {
		ey = g1
		goto b6
	}
	u = 0
	v = D5 + 2244
	w = 3007
	x = d
	y = e
	z = k
	A = l
	B = h
	goto b
h8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cQ
h3:
	D9 = m.Env.PyObject_GetAttr(m, c, oP)
	a = m.M
	aE = D9
	goto h4
h5:
	Eb = m.G26
	if aE == Eb {
		goto cR
	}
	Ec = m.G14
	if aE == Ec {
		goto cR
	}
	Ed = m.G5
	if aE != Ed {
		goto h9
	}
cR:
	Ee = m.G26
	oU = base.B2i32(aE == Ee)
	goto b7
h9:
	Ef = m.G1
	oS = 0
	oT = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	if oS <= oT {
		oU = oT
		goto b7
	}
	p = b
	C = g
	D = c
	q = 0
	E = Ef + 2244
	F = f
	G = n
	H = oR
	r = aE
	s = oS
	I = d
	J = e
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
s:
	p = b
	C = g
	D = c
	q = c7
	E = c8
	F = f
	G = n
	H = c9
	r = da
	s = 0
	I = d
	J = Y
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
cS:
	c7 = vm
	c8 = vn
	c9 = pB
	da = a5
	goto s
cT:
	JT = m.G5
	vj = *(*int32)(unsafe.Add(a, uint32(JT)))
	if 1073741823 < vj {
		goto ia
	}
	JU = m.G5
	*(*int32)(unsafe.Add(a, uint32(JU))) = vj + 1
ia:
	vk = *(*int32)(unsafe.Add(a, uint32(h)))
	JV = m.G5
	if vk <= 1073741823 {
		goto ib
	}
	ba = g
	bb = f
	aW = n
	bc = d
	bd = Y
	be = k
	bf = l
	bg = JV
	bh = j
	bM = fI
	bN = af
	bO = bU
	bP = bV
	goto i
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c6
	JK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = JK
	JL = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[111])))
	u6 = 0
	a9 = m.Env.PyObject_VectorcallMethod(m, JM, b+48, int32(-2147483646), u6)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if fH == u6 {
		goto aW
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < u7 {
		goto aW
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = u8
	if u8 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	u9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < u9 {
		goto cU
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = va
	if va != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
cU:
	vb = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < vb {
		goto cV
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = vc
	if vc != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cV:
	vd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = vd
	JN = m.G1
	if a9 != 0 {
		goto ic
	}
	c7 = vd
	c8 = JN + 2244
	c9 = d2
	da = 0
	goto s
k:
	p = b
	C = g
	D = c
	q = b2
	E = b3
	F = f
	G = n
	H = b4
	r = b5
	s = 0
	I = T
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
o:
	b2 = X
	b3 = cy
	b4 = cz
	b5 = 0
	goto k
f:
	p = b
	C = g
	D = c
	q = 0
	E = ap
	F = f
	G = n
	H = aq
	r = ar
	s = as
	I = T
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
aX:
	IA = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[112])))
	IB = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	to = *(*int32)(unsafe.Add(a, uint32(IB)+64))
	if to == 0 {
		goto id
	}
	IC = m.G1
	ID = m.Env.Py_EnterRecursiveCall(m, IC+14034)
	a = m.M
	if ID != 0 {
		goto aY
	}
	tp = 0
	hY = m.T0[to].(func(*base.Module, int32, int32, int32) int32)(m, a8, tn, tp)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hY == tp {
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hY
	ts = hY
ig:
	tt = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < tt {
		goto cW
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = tu
	if tu != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
cW:
	IK = m.G1
	tv = 3030
	bB = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bB != 0 {
		goto ih
	}
	cy = IK + 2244
	cz = tv
	goto o
cX:
	p = b
	C = g
	D = c
	q = tk
	E = tl
	F = f
	G = n
	H = tm
	r = by
	s = am
	I = T
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
p:
	Ix = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(Z)))
	if th <= 1073741823 {
		goto ii
	}
	tj = Ix + 2244
ij:
	tk = b0
	tl = tj
	tm = b1
	goto cX
I:
	b0 = 0
	b1 = 3039
	goto p
J:
	H7 = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[106])))
	H8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sT = *(*int32)(unsafe.Add(a, uint32(H8)+72))
	if sT == 0 {
		goto ik
	}
	H9 = m.T0[sT].(func(*base.Module, int32, int32) int32)(m, c, sS)
	a = m.M
	aG = H9
il:
	Ib = m.G1
	sU = 3043
	if aG != 0 {
		goto im
	}
	u = X
	v = Ib + 2244
	w = sU
	x = ab
	y = S
	z = k
	A = l
	B = h
	goto b
aZ:
	GV = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[113])))
	GW = *(*int32)(unsafe.Add(a, uint32(al)+4))
	rn = *(*int32)(unsafe.Add(a, uint32(GW)+64))
	if rn == 0 {
		goto in
	}
	hE = 3038
	ro = m.G1
	GX = m.Env.Py_EnterRecursiveCall(m, ro+14034)
	a = m.M
	if GX == 0 {
		goto io
	}
	b2 = X
	b3 = ro + 2244
	b4 = hE
	b5 = al
	goto k
ip:
	FS = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[106])))
	FT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qf = *(*int32)(unsafe.Add(a, uint32(FT)+72))
	if qf == 0 {
		goto iq
	}
	FU = m.T0[qf].(func(*base.Module, int32, int32) int32)(m, c, qe)
	a = m.M
	aF = FU
ir:
	FW = m.G1
	qg = 3048
	if aF != 0 {
		goto is
	}
	u = X
	v = FW + 2244
	w = qg
	x = d
	y = S
	z = k
	A = l
	B = h
	goto b
it:
	E1 = m.G1
	T = m.Env.PySequence_List(m, c)
	a = m.M
	if T != 0 {
		goto iu
	}
	u = X
	v = E1 + 2244
	w = 3024
	x = d
	y = S
	z = k
	A = l
	B = h
	goto b
cY:
	EM = m.G1
	pB = 3017
	a5 = m.Env.PyNumber_Add(m, Y, j)
	a = m.M
	if a5 != 0 {
		goto iv
	}
	c7 = 0
	c8 = EM + 2244
	c9 = pB
	da = ha
	goto s
aH:
	pz = m.G1
	pA = 0
	EK = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[80])))
	EL = m.Env.PyObject_HasAttrWithError(m, c, EK)
	a = m.M
	switch EL + 1 {
	case 0:
		p = b
		C = g
		D = c
		q = X
		E = pz + 2244
		F = f
		G = n
		H = 3022
		r = pA
		s = pA
		I = d
		J = S
		K = k
		L = l
		N = j
		O = o
		P = h
		goto a
	case 1:
		goto it
	default:
		goto ip
	}
gH:
	Ej = m.G1
	cT = m.Env.PyLong_FromSsize_t(m, oX+1)
	a = m.M
	if cT == 0 {
		u = X
		v = Ej + 2244
		w = g2
		x = d
		y = e
		z = k
		A = l
		B = h
		goto b
	}
	Ek = m.G1
	oY = 0
	oZ = Fn1157(m, cT, l2)
	a = m.M
	if !(oY <= oZ) {
		p = b
		C = g
		D = c
		q = 0
		E = Ek + 2244
		F = f
		G = n
		H = g2
		r = cT
		s = oY
		I = d
		J = e
		K = k
		L = l
		N = j
		O = o
		P = h
		goto a
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < o0 {
		goto cZ
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = o1
	if o1 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
cZ:
	if oZ == 0 {
		S = e
		goto aH
	}
	o2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o2
	o3 = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[73])))
	g3 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[87])))
	Em = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	d1 = m.Env.X_PyDict_GetItem_KnownHash(m, El, g3, Em)
	a = m.M
	if d1 == o2 {
		goto iw
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < o4 {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = o4 + 1
ix:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d1
	fc = d1
iy:
	Es = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	Et = m.G32
	if Es == Et {
		goto iz
	}
	bW = 0
	fd = -2147483647
	fe = bj
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bW
	Eu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Y = Fn772(m, Eu, fe, fd)
	a = m.M
	if bW == 0 {
		goto a1
	}
	pb = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < pb {
		goto a1
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = pc
	if pc != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	pd = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < pd {
		goto c0
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = pe
	if pe != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
c0:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ha
	Ev = m.G1
	if Y != 0 {
		goto iA
	}
	at = Ev + 2244
	au = 3015
	av = ha
	aw = d
	ax = e
	ay = k
	az = l
	aA = h
	goto e
iw:
	o5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o5 == 0 {
		goto c1
	}
	En = m.G20
	Eo = *(*int32)(unsafe.Add(a, uint32(En)))
	Ep = m.Env.PyErr_GivenExceptionMatches(m, o5, Eo)
	a = m.M
	if Ep != 0 {
		goto iB
	}
	o6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o6
	Eq = m.G1
	u = o6
	v = Eq + 2244
	w = 3015
	x = d
	y = e
	z = k
	A = l
	B = h
	goto b
c1:
	g4 = Fn783(m, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g4
	Er = m.G1
	if g4 != 0 {
		fc = g4
		goto iy
	}
	u = 0
	v = Er + 2244
	w = 3015
	x = d
	y = e
	z = k
	A = l
	B = h
	goto b
iB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c1
iz:
	cU = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cU
	g5 = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	o7 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < o7 {
		goto iC
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = o7 + 1
iC:
	o8 = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < o8 {
		goto iD
	}
	*(*int32)(unsafe.Add(a, uint32(g5))) = o8 + 1
iD:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g5
	g7 = 2
	g8 = b + 48
	o9 = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < o9 {
		bW = cU
		fd = g7
		fe = g8
		goto a0
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = pa
	if pa != 0 {
		bW = cU
		fd = g7
		fe = g8
		goto a0
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
	bW = cU
	fd = g7
	fe = g8
	goto a0
iA:
	if e == 0 {
		goto a2
	}
	pf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < pf {
		goto a2
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = pg
	if pg != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a2:
	Ew = m.G26
	if Y == Ew {
		goto c2
	}
	Ex = m.G14
	if Y == Ex {
		goto c2
	}
	Ey = m.G5
	if Y != Ey {
		goto iE
	}
c2:
	Ez = m.G26
	pj = base.B2i32(Y == Ez)
iF:
	if pj != 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	pk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pk {
		pl = c
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = pk + 1
	EB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	pl = EB
iG:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hb
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pl
	EC = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[114])))
	a4 = m.Env.PyObject_VectorcallMethod(m, ED, b+48, int32(-2147483647), hb)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ff == hb {
		goto a3
	}
	pm = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < pm {
		goto a3
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = pn
	if pn != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
a3:
	po = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = po
	EE = m.G1
	pp = 3016
	if a4 != 0 {
		goto iH
	}
	pq = EE + 2244
	pr = pp
	ps = po
iI:
	pt = 0
	p = b
	C = g
	D = c
	q = pt
	E = pq
	F = f
	G = n
	H = pr
	r = pt
	s = ps
	I = d
	J = Y
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
iH:
	EF = m.G26
	if a4 == EF {
		goto c3
	}
	EG = m.G14
	if a4 == EG {
		goto c3
	}
	EH = m.G5
	if a4 != EH {
		goto iJ
	}
c3:
	EI = m.G26
	pw = base.B2i32(a4 == EI)
iK:
	px = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < px {
		goto c4
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = py
	if py != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
c4:
	if pw != 0 {
		goto cY
	}
	S = Y
	goto aH
iE:
	EA = m.G1
	ph = 0
	pi = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if ph <= pi {
		pj = pi
		goto iF
	}
	pq = EA + 2244
	pr = 3016
	ps = ph
	goto iI
iJ:
	EJ = m.G1
	pu = 0
	pv = m.Env.PyObject_IsTrue(m, a4)
	a = m.M
	if pu <= pv {
		pw = pv
		goto iK
	}
	p = b
	C = g
	D = c
	q = 0
	E = EJ + 2244
	F = f
	G = n
	H = pp
	r = a4
	s = pu
	I = d
	J = Y
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
iv:
	EN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	EO = m.G11
	if EN != EO {
		goto iL
	}
	pC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if pC <= fg {
		goto c5
	}
	if fg <= pC>>1 {
		goto c5
	}
	pD = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pD {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = pD + 1
iM:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fg + 1
	EP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(EP+fg<<2))) = a5
K:
	pJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pJ {
		goto c6
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pK
	if pK != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
c6:
	if aj != 0 {
		goto iN
	}
	fI = 0
	goto cT
iL:
	pF = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	pG = 0
	fh = m.Env.PyObject_VectorcallMethod(m, ES, b+48, int32(-2147483646), pG)
	a = m.M
	if fh != 0 {
		goto iO
	}
	vm = pG
	vn = pF + 2244
	goto cS
c5:
	EQ = m.G1
	pE = 0
	ER = m.Env.PyList_Append(m, l1, a5)
	a = m.M
	if pE <= ER {
		goto K
	}
	vm = pE
	vn = EQ + 2244
	goto cS
iO:
	pH = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < pH {
		goto K
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = pI
	if pI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
	goto K
iN:
	bX = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX
	ET = m.G1
	hc = 0
	d2 = 3019
	if bX == 0 {
		c7 = hc
		c8 = ET + 2244
		c9 = d2
		da = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bX
	pL = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < pL {
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = pL + 1
iP:
	pM = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[73])))
	hd = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[110])))
	EV = *(*int32)(unsafe.Add(a, uint32(hd)+12))
	d3 = m.Env.X_PyDict_GetItem_KnownHash(m, EU, hd, EV)
	a = m.M
	if d3 == 0 {
		goto iQ
	}
	pN = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < pN {
		c6 = d3
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = pN + 1
	c6 = d3
	goto aV
iQ:
	pO = m.Env.PyErr_Occurred(m)
	a = m.M
	if pO == 0 {
		goto c7
	}
	EW = m.G1
	EX = m.G20
	EY = *(*int32)(unsafe.Add(a, uint32(EX)))
	EZ = m.Env.PyErr_GivenExceptionMatches(m, pO, EY)
	a = m.M
	if EZ != 0 {
		goto iR
	}
	c7 = hc
	c8 = EW + 2244
	c9 = d2
	da = 0
	goto s
c7:
	E0 = m.G1
	pP = Fn783(m, hd)
	a = m.M
	if pP != 0 {
		c6 = pP
		goto aV
	}
	c7 = hc
	c8 = E0 + 2244
	c9 = d2
	da = 0
	goto s
iR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c7
iu:
	if d == 0 {
		goto a4
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < pQ {
		goto a4
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = pR
	if pR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a4:
	E2 = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(E2)+uint32(_consts[77])))
	E3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pT = *(*int32)(unsafe.Add(a, uint32(E3)+72))
	if pT == 0 {
		goto iS
	}
	E4 = m.T0[pT].(func(*base.Module, int32, int32) int32)(m, c, pS)
	a = m.M
	ag = E4
iT:
	E6 = m.G1
	he = 3025
	if ag != 0 {
		goto iU
	}
	cy = E6 + 2244
	cz = he
	goto o
iS:
	E5 = m.Env.PyObject_GetAttr(m, c, pS)
	a = m.M
	ag = E5
	goto iT
iU:
	E7 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(E7)+uint32(_consts[116])))
	E8 = m.G5
	if d4 != E8 {
		goto iV
	}
	E9 = m.G5
	if ag != E9 {
		goto L
	}
	d5 = 1
M:
	pX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < pX {
		goto c8
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = pY
	if pY != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
c8:
	if d5 == 0 {
		goto iW
	}
	pZ = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[73])))
	hh = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[117])))
	Fm = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	d6 = m.Env.X_PyDict_GetItem_KnownHash(m, Fl, hh, Fm)
	a = m.M
	if d6 == 0 {
		goto iX
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < p0 {
		a8 = d6
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = p0 + 1
	a8 = d6
	goto aX
iY:
	Fk = m.Env.PyUnicode_Equal(m, ag, d4)
	a = m.M
	d5 = base.B2i32(Fk != 0)
	goto M
L:
	Fd = m.G1
	bw = m.Env.PyObject_RichCompare(m, ag, d4, int32(2))
	a = m.M
	if bw != 0 {
		goto iZ
	}
	b2 = X
	b3 = Fd + 2244
	b4 = he
	b5 = ag
	goto k
iV:
	hf = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Fa = m.G25
	if hf == Fa {
		goto L
	}
	Fb = m.G27
	if hf != Fb {
		goto i0
	}
	if ag != d4 {
		goto L
	}
	d5 = 1
	goto M
i0:
	Fc = m.G33
	if hf != Fc {
		goto L
	}
	if ag != d4 {
		goto iY
	}
	d5 = 1
	goto M
iZ:
	Fe = m.G26
	if bw == Fe {
		goto c9
	}
	Ff = m.G14
	if bw == Ff {
		goto c9
	}
	Fg = m.G5
	if bw != Fg {
		goto i1
	}
c9:
	Fh = m.G26
	hg = base.B2i32(bw == Fh)
i2:
	pU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < pU {
		goto da
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = pV
	if pV != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
da:
	Fj = m.G1
	pW = 0
	if pW <= hg {
		d5 = hg
		goto M
	}
	ap = Fj + 2244
	aq = he
	ar = ag
	as = pW
	goto f
i1:
	Fi = m.Env.PyObject_IsTrue(m, bw)
	a = m.M
	hg = Fi
	goto i2
iW:
	Fs = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[77])))
	Ft = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(Ft)+72))
	if p4 == 0 {
		goto i3
	}
	Fu = m.T0[p4].(func(*base.Module, int32, int32) int32)(m, c, p3)
	a = m.M
	ah = Fu
i4:
	Fw = m.G1
	hi = 3036
	if ah != 0 {
		goto i5
	}
	cy = Fw + 2244
	cz = hi
	goto o
iX:
	p1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if p1 == 0 {
		goto db
	}
	Fn = m.G1
	Fo = m.G20
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)))
	Fq = m.Env.PyErr_GivenExceptionMatches(m, p1, Fp)
	a = m.M
	if Fq != 0 {
		goto i6
	}
	cy = Fn + 2244
	cz = 3030
	goto o
db:
	Fr = m.G1
	p2 = Fn783(m, hh)
	a = m.M
	if p2 != 0 {
		a8 = p2
		goto aX
	}
	cy = Fr + 2244
	cz = 3030
	goto o
i6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto db
i3:
	Fv = m.Env.PyObject_GetAttr(m, c, p3)
	a = m.M
	ah = Fv
	goto i4
i5:
	Fx = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[118])))
	Fy = m.G5
	if d7 != Fy {
		goto i7
	}
	Fz = m.G5
	if ah != Fz {
		goto N
	}
	d8 = 1
O:
	p8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < p8 {
		goto dc
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = p9
	if p9 != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
dc:
	if d8 != 0 {
		goto i8
	}
	ab = T
	goto J
i9:
	FK = m.Env.PyUnicode_Equal(m, ah, d7)
	a = m.M
	d8 = base.B2i32(FK != 0)
	goto O
N:
	FD = m.G1
	bx = m.Env.PyObject_RichCompare(m, ah, d7, int32(2))
	a = m.M
	if bx != 0 {
		goto ja
	}
	b2 = X
	b3 = FD + 2244
	b4 = hi
	b5 = ah
	goto k
i7:
	hj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	FA = m.G25
	if hj == FA {
		goto N
	}
	FB = m.G27
	if hj != FB {
		goto jb
	}
	if ah != d7 {
		goto N
	}
	d8 = 1
	goto O
jb:
	FC = m.G33
	if hj != FC {
		goto N
	}
	if ah != d7 {
		goto i9
	}
	d8 = 1
	goto O
ja:
	FE = m.G26
	if bx == FE {
		goto dd
	}
	FF = m.G14
	if bx == FF {
		goto dd
	}
	FG = m.G5
	if bx != FG {
		goto jc
	}
dd:
	FH = m.G26
	hk = base.B2i32(bx == FH)
jd:
	p5 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < p5 {
		goto de
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = p6
	if p6 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
de:
	FJ = m.G1
	p7 = 0
	if p7 <= hk {
		d8 = hk
		goto O
	}
	ap = FJ + 2244
	aq = hi
	ar = ah
	as = p7
	goto f
jc:
	FI = m.Env.PyObject_IsTrue(m, bx)
	a = m.M
	hk = FI
	goto jd
i8:
	qa = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[73])))
	hl = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[117])))
	FM = *(*int32)(unsafe.Add(a, uint32(hl)+12))
	d9 = m.Env.X_PyDict_GetItem_KnownHash(m, FL, hl, FM)
	a = m.M
	if d9 == 0 {
		goto je
	}
	qb = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < qb {
		al = d9
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = qb + 1
	al = d9
	goto aZ
je:
	qc = m.Env.PyErr_Occurred(m)
	a = m.M
	if qc == 0 {
		goto df
	}
	FN = m.G1
	FO = m.G20
	FP = *(*int32)(unsafe.Add(a, uint32(FO)))
	FQ = m.Env.PyErr_GivenExceptionMatches(m, qc, FP)
	a = m.M
	if FQ != 0 {
		goto jf
	}
	cy = FN + 2244
	cz = 3038
	goto o
df:
	FR = m.G1
	qd = Fn783(m, hl)
	a = m.M
	if qd != 0 {
		al = qd
		goto aZ
	}
	cy = FR + 2244
	cz = 3038
	goto o
jf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto df
iq:
	FV = m.Env.PyObject_GetAttr(m, c, qe)
	a = m.M
	aF = FV
	goto ir
is:
	FX = m.G26
	if aF == FX {
		goto dg
	}
	FY = m.G14
	if aF == FY {
		goto dg
	}
	FZ = m.G5
	if aF != FZ {
		goto jg
	}
dg:
	F0 = m.G26
	qj = base.B2i32(aF == F0)
jh:
	qk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < qk {
		goto dh
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ql
	if ql != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
dh:
	if qj == 0 {
		goto di
	}
	F2 = m.G5
	if g == F2 {
		goto ji
	}
	F3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if F3&1 == 0 {
		goto di
	}
ji:
	qm = 0
	F4 = m.Env.PyList_Insert(m, n, qm, c)
	a = m.M
	F5 = m.G1
	if F4 == -1 {
		goto jj
	}
	cB = d
	cC = S
	cD = h
	cE = aj
	cF = 1
	goto m
jg:
	F1 = m.G1
	qh = 0
	qi = m.Env.PyObject_IsTrue(m, aF)
	a = m.M
	if qh <= qi {
		qj = qi
		goto jh
	}
	p = b
	C = g
	D = c
	q = 0
	E = F1 + 2244
	F = f
	G = n
	H = qg
	r = aF
	s = qh
	I = d
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
di:
	qn = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[73])))
	hm = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[87])))
	F7 = *(*int32)(unsafe.Add(a, uint32(hm)+12))
	ea = m.Env.X_PyDict_GetItem_KnownHash(m, F6, hm, F7)
	a = m.M
	if ea == 0 {
		goto jk
	}
	qo = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < qo {
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = qo + 1
jl:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ea
	fi = ea
jm:
	Gd = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	Ge = m.G32
	if Gd == Ge {
		goto jn
	}
	bY = 0
	fj = -2147483647
	fk = bj
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bY
	Gf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aa = Fn772(m, Gf, fk, fj)
	a = m.M
	if bY == 0 {
		goto a6
	}
	qv = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < qv {
		goto a6
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = qw
	if qw != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
a6:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+88))
	qx = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < qx {
		goto dj
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = qy
	if qy != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
dj:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ht
	Gg = m.G1
	if aa != 0 {
		goto jo
	}
	at = Gg + 2244
	au = 3055
	av = ht
	aw = d
	ax = S
	ay = k
	az = l
	aA = h
	goto e
jj:
	at = F5 + 2244
	au = 3051
	av = qm
	aw = d
	ax = S
	ay = k
	az = l
	aA = h
	goto e
jk:
	qp = m.Env.PyErr_Occurred(m)
	a = m.M
	if qp == 0 {
		goto dk
	}
	F8 = m.G20
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)))
	Ga = m.Env.PyErr_GivenExceptionMatches(m, qp, F9)
	a = m.M
	if Ga != 0 {
		goto jp
	}
	qq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qq
	Gb = m.G1
	at = Gb + 2244
	au = 3055
	av = qq
	aw = d
	ax = S
	ay = k
	az = l
	aA = h
	goto e
dk:
	hn = Fn783(m, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hn
	Gc = m.G1
	if hn != 0 {
		fi = hn
		goto jm
	}
	u = X
	v = Gc + 2244
	w = 3055
	x = d
	y = S
	z = k
	A = l
	B = h
	goto b
jp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dk
jn:
	ho = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	qr = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < qr {
		goto jq
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = qr + 1
jq:
	qs = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < qs {
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(ho))) = qs + 1
jr:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ho
	hq = 2
	hr = b + 48
	qt = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < qt {
		bY = eb
		fj = hq
		fk = hr
		goto a5
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = qu
	if qu != 0 {
		bY = eb
		fj = hq
		fk = hr
		goto a5
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
	bY = eb
	fj = hq
	fk = hr
	goto a5
jo:
	if S == 0 {
		goto a7
	}
	qz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < qz {
		goto a7
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = qA
	if qA != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a7:
	Gh = m.G26
	if aa == Gh {
		goto dl
	}
	Gi = m.G14
	if aa == Gi {
		goto dl
	}
	Gj = m.G5
	if aa != Gj {
		goto js
	}
dl:
	Gk = m.G26
	qD = base.B2i32(aa == Gk)
jt:
	if qD != 0 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	qE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qE {
		qF = c
		goto ju
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = qE + 1
	Gm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	qF = Gm
ju:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hu
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qF
	Gn = m.G1
	Go = *(*int32)(unsafe.Add(a, uint32(Gn)+uint32(_consts[114])))
	a6 = m.Env.PyObject_VectorcallMethod(m, Go, b+48, int32(-2147483647), hu)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if fl == hu {
		goto a8
	}
	qG = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < qG {
		goto a8
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = qH
	if qH != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
a8:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fm
	Gp = m.G1
	qI = 3056
	if a6 != 0 {
		goto jv
	}
	fq = Gp + 2244
	fr = qI
	fs = fm
a9:
	rl = 0
	p = b
	C = g
	D = c
	q = rl
	E = fq
	F = f
	G = n
	H = fr
	r = rl
	s = fs
	I = d
	J = aa
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
js:
	Gl = m.G1
	qB = 0
	qC = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if qB <= qC {
		qD = qC
		goto jt
	}
	fq = Gl + 2244
	fr = 3056
	fs = qB
	goto a9
dn:
	p = b
	C = g
	D = c
	q = rh
	E = ri
	F = f
	G = n
	H = rj
	r = rk
	s = 0
	I = d
	J = aa
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
ba:
	rh = 0
	ri = hB
	rj = hC
	rk = hD
	goto dn
do:
	p = b
	C = g
	D = c
	q = 0
	E = rf
	F = f
	G = n
	H = qN
	r = a7
	s = rg
	I = d
	J = aa
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
P:
	if aj != 0 {
		goto jw
	}
	re = 0
jx:
	cB = d
	cC = aa
	cD = h
	cE = re
	cF = af
	goto m
jy:
	GC = m.G1
	hv = 3060
	cV = Fn948(m, l1, -1, 1)
	a = m.M
	if cV != 0 {
		goto jz
	}
	fq = GC + 2244
	fr = hv
	fs = fm
	goto a9
dm:
	Gv = m.G1
	qN = 3057
	a7 = m.Env.PyNumber_Add(m, aa, j)
	a = m.M
	if a7 != 0 {
		goto jA
	}
	hB = Gv + 2244
	hC = qN
	hD = ht
	goto ba
jv:
	Gq = m.G26
	if a6 == Gq {
		goto dp
	}
	Gr = m.G14
	if a6 == Gr {
		goto dp
	}
	Gs = m.G5
	if a6 != Gs {
		goto jB
	}
dp:
	Gt = m.G26
	qK = base.B2i32(a6 == Gt)
jC:
	qL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < qL {
		goto dq
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = qM
	if qM != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
dq:
	if qK == 0 {
		goto jy
	}
	goto dm
jB:
	Gu = m.G1
	qJ = m.Env.PyObject_IsTrue(m, a6)
	a = m.M
	if 0 <= qJ {
		qK = qJ
		goto jC
	}
	rh = 0
	ri = Gu + 2244
	rj = qI
	rk = a6
	goto dn
jA:
	Gw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Gx = m.G11
	if Gw != Gx {
		goto jD
	}
	qO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if qO <= fn {
		goto dr
	}
	if fn <= qO>>1 {
		goto dr
	}
	qP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < qP {
		goto jE
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = qP + 1
jE:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fn + 1
	Gy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(Gy+fn<<2))) = a7
Q:
	qV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < qV {
		goto P
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = qW
	if qW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto P
jD:
	qR = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	qS = 0
	fo = m.Env.PyObject_VectorcallMethod(m, GB, b+48, int32(-2147483646), qS)
	a = m.M
	if fo != 0 {
		goto jF
	}
	rf = qR + 2244
	rg = qS
	goto do
dr:
	Gz = m.G1
	qQ = 0
	GA = m.Env.PyList_Append(m, l1, a7)
	a = m.M
	if qQ <= GA {
		goto Q
	}
	rf = Gz + 2244
	rg = qQ
	goto do
jF:
	qT = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < qT {
		goto Q
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = qU
	if qU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
	goto Q
jz:
	qX = m.Env.PyNumber_InPlaceAdd(m, cV, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qX
	GD = m.G1
	if qX == 0 {
		p = b
		C = g
		D = c
		q = 0
		E = GD + 2244
		F = f
		G = n
		H = hv
		r = cV
		s = fm
		I = d
		J = aa
		K = k
		L = l
		N = j
		O = o
		P = h
		goto a
	}
	qY = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < qY {
		goto ds
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = qZ
	if qZ != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
ds:
	q0 = 0
	GE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	GF = Fn1016(m, l1, -1, GE, 1)
	a = m.M
	GG = m.G1
	if !(q0 <= GF) {
		hB = GG + 2244
		hC = hv
		hD = q0
		goto ba
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	q1 = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < q1 {
		goto dt
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = q2
	if q2 != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto P
jw:
	q3 = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[73])))
	hx = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[110])))
	GI = *(*int32)(unsafe.Add(a, uint32(hx)+12))
	ec = m.Env.X_PyDict_GetItem_KnownHash(m, GH, hx, GI)
	a = m.M
	if ec == 0 {
		goto jG
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < q4 {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = q4 + 1
jH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ec
	q6 = ec
jI:
	GO = m.G1
	q7 = 0
	q8 = 3061
	cp = Fn1168(m, j, q6)
	a = m.M
	if cp != 0 {
		goto jJ
	}
	fq = GO + 2244
	fr = q8
	fs = q7
	goto a9
jG:
	q5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q5 == 0 {
		goto du
	}
	GJ = m.G20
	GK = *(*int32)(unsafe.Add(a, uint32(GJ)))
	GL = m.Env.PyErr_GivenExceptionMatches(m, q5, GK)
	a = m.M
	if GL != 0 {
		goto jK
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fp
	GM = m.G1
	p = b
	C = g
	D = c
	q = fp
	E = GM + 2244
	F = f
	G = n
	H = 3061
	r = fp
	s = fp
	I = d
	J = aa
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
du:
	hy = Fn783(m, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hy
	GN = m.G1
	if hy != 0 {
		q6 = hy
		goto jI
	}
	hB = GN + 2244
	hC = 3061
	hD = 0
	goto ba
jK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto du
jJ:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	q9 = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < q9 {
		goto dv
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = ra
	if ra != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	rb = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	GP = m.G33
	if rb != GP {
		hA = m.G1
		GQ = *(*int32)(unsafe.Add(a, uint32(rb)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = hA + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = GQ
		GR = m.G16
		GS = *(*int32)(unsafe.Add(a, uint32(GR)))
		GT = m.Env.PyErr_Format(m, GS, hA+28805, b)
		a = m.M
		p = b
		C = g
		D = c
		q = 0
		E = hA + 2244
		F = f
		G = n
		H = q8
		r = cp
		s = q7
		I = d
		J = aa
		K = k
		L = l
		N = j
		O = o
		P = h
		goto a
	}
	GU = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	rc = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < rc {
		goto dw
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = rd
	if rd != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
dw:
	re = base.B2i32(GU == 0)
	goto jx
dx:
	rt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < rt {
		goto dy
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ru
	if ru != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
dy:
	G7 = m.G1
	rv = 3038
	by = m.Env.PyList_New(m, int32(1))
	a = m.M
	if by != 0 {
		goto jL
	}
	p = b
	C = g
	D = c
	q = X
	E = G7 + 2244
	F = f
	G = n
	H = rv
	r = 0
	s = hF
	I = T
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
in:
	G6 = m.G1
	rr = 0
	rs = m.Env.PyObject_Call(m, al, rm, rr)
	a = m.M
	if rs != 0 {
		hF = rs
		goto dx
	}
	ap = G6 + 2244
	aq = 3038
	ar = al
	as = rr
	goto f
io:
	rp = m.T0[rn].(func(*base.Module, int32, int32, int32) int32)(m, al, rm, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if rp != 0 {
		hF = rp
		goto dx
	}
	GY = m.G1
	GZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if GZ != 0 {
		b2 = X
		b3 = GY + 2244
		b4 = hE
		b5 = al
		goto k
	}
	rq = m.G1
	G3 = m.G24
	G4 = *(*int32)(unsafe.Add(a, uint32(G3)))
	m.Env.PyErr_SetString(m, G4, rq+52899)
	a = m.M
	b2 = X
	b3 = rq + 2244
	b4 = hE
	b5 = al
	goto k
jL:
	G8 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	*(*int32)(unsafe.Add(a, uint32(G8))) = hF
	G9 = m.G1
	rw = 0
	am = m.Env.PyList_New(m, rw)
	a = m.M
	if am == 0 {
		ap = G9 + 2244
		aq = 3039
		ar = by
		as = rw
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	rx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < rx {
		ft = T
		goto jM
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = rx + 1
	Ha = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ft = Ha
jM:
	Hb = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	if 1 <= Hb {
		goto jN
	}
	ek = 0
	fw = ft
jO:
	sm = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < sm {
		goto dz
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = sn
	if sn != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
dz:
	so = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = so
	if ek == so {
		goto bb
	}
	sp = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < sp {
		goto bb
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = sq
	if sq != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bb:
	sr = m.Env.PyNumber_Add(m, by, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = sr
	HN = m.G1
	if sr != 0 {
		goto jP
	}
	tk = 0
	tl = HN + 2244
	tm = rv
	goto cX
jN:
	hG = 0
	ed = hG
	ry = hG
	rz = ft
	hH = hG
jQ:
	Hc = *(*int32)(unsafe.Add(a, uint32(rz)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Hc+hH)))
	rA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < rA {
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = rA + 1
jR:
	if ed == 0 {
		goto bc
	}
	rB = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < rB {
		goto bc
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = rC
	if rC != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
bc:
	rD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rD
	Hd = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[77])))
	He = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	rF = *(*int32)(unsafe.Add(a, uint32(He)+72))
	if rF == rD {
		goto jS
	}
	Hf = m.T0[rF].(func(*base.Module, int32, int32) int32)(m, Z, rE)
	a = m.M
	ai = Hf
jT:
	rG = 0
	hI = 3040
	if ai == rG {
		b0 = rG
		b1 = hI
		goto p
	}
	Hh = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[81])))
	Hi = m.G5
	if ee != Hi {
		goto jU
	}
	Hj = m.G5
	if ai != Hj {
		goto R
	}
	ef = 1
S:
	rJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < rJ {
		goto dA
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = rK
	if rK != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dA:
	if ef == 0 {
		goto jV
	}
	rL = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[73])))
	hL = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[117])))
	Hu = *(*int32)(unsafe.Add(a, uint32(hL)+12))
	fu = m.Env.X_PyDict_GetItem_KnownHash(m, Ht, hL, Hu)
	a = m.M
	if fu == 0 {
		goto jW
	}
	rM = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < rM {
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = rM + 1
jX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fu
jY:
	rR = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[73])))
	hM = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[119])))
	Hz = *(*int32)(unsafe.Add(a, uint32(hM)+12))
	eg = m.Env.X_PyDict_GetItem_KnownHash(m, Hy, hM, Hz)
	a = m.M
	if eg == 0 {
		goto jZ
	}
	rS = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < rS {
		bA = eg
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = rS + 1
	bA = eg
dB:
	HD = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	HE = m.G32
	if HD == HE {
		goto j0
	}
	eh = bA
	rZ = -2147483647
	cW = 0
	r0 = bj
j1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cW
	ei = Fn772(m, eh, r0, rZ)
	a = m.M
	if cW == 0 {
		goto bd
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < r1 {
		goto bd
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = r2
	if r2 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bd:
	r3 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < r3 {
		goto dC
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = r4
	if r4 != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
dC:
	r5 = 3039
	if ei != 0 {
		goto j2
	}
	b0 = 0
	b1 = r5
	goto p
j3:
	ek = Z
	fw = hS
	goto jO
jS:
	Hg = m.Env.PyObject_GetAttr(m, Z, rE)
	a = m.M
	ai = Hg
	goto jT
j4:
	Hs = m.Env.PyUnicode_Equal(m, ai, ee)
	a = m.M
	ef = base.B2i32(Hs != 0)
	goto S
R:
	bz = m.Env.PyObject_RichCompare(m, ai, ee, int32(2))
	a = m.M
	if bz != 0 {
		goto j5
	}
	b0 = ai
	b1 = hI
	goto p
jU:
	hJ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	Hk = m.G25
	if hJ == Hk {
		goto R
	}
	Hl = m.G27
	if hJ != Hl {
		goto j6
	}
	if ai != ee {
		goto R
	}
	ef = 1
	goto S
j6:
	Hm = m.G33
	if hJ != Hm {
		goto R
	}
	if ai != ee {
		goto j4
	}
	ef = 1
	goto S
j5:
	Hn = m.G26
	if bz == Hn {
		goto dD
	}
	Ho = m.G14
	if bz == Ho {
		goto dD
	}
	Hp = m.G5
	if bz != Hp {
		goto j7
	}
dD:
	Hq = m.G26
	hK = base.B2i32(bz == Hq)
j8:
	rH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < rH {
		goto dE
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = rI
	if rI != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
dE:
	if 0 <= hK {
		ef = hK
		goto S
	}
	b0 = ai
	b1 = hI
	goto p
j7:
	Hr = m.Env.PyObject_IsTrue(m, bz)
	a = m.M
	hK = Hr
	goto j8
be:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bZ
	HJ = *(*int32)(unsafe.Add(a, uint32(am)+16))
	hR = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if HJ <= hR {
		goto j9
	}
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = hR + 1
	HK = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(HK+hR<<2))) = bZ
ka:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	sl = ry + 1
	hS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	HM = *(*int32)(unsafe.Add(a, uint32(hS)+8))
	if sl < HM {
		ed = Z
		ry = sl
		rz = hS
		hH = hH + 4
		goto jQ
	}
	goto j3
jV:
	rQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < rQ {
		bZ = Z
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = rQ + 1
	bZ = Z
	goto be
jW:
	rN = m.Env.PyErr_Occurred(m)
	a = m.M
	if rN == 0 {
		goto dF
	}
	Hv = m.G20
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)))
	Hx = m.Env.PyErr_GivenExceptionMatches(m, rN, Hw)
	a = m.M
	if Hx != 0 {
		goto kb
	}
	rO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = rO
	b0 = rO
	b1 = 3039
	goto p
dF:
	rP = Fn783(m, hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = rP
	if rP != 0 {
		goto jY
	}
	goto I
kb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dF
jZ:
	rT = m.Env.PyErr_Occurred(m)
	a = m.M
	if rT == 0 {
		goto kc
	}
	HA = m.G20
	HB = *(*int32)(unsafe.Add(a, uint32(HA)))
	HC = m.Env.PyErr_GivenExceptionMatches(m, rT, HB)
	a = m.M
	if HC == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kc:
	rU = Fn783(m, hM)
	a = m.M
	if rU == 0 {
		goto I
	}
	bA = rU
	goto dB
j0:
	hN = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	rV = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < rV {
		goto kd
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = rV + 1
kd:
	rW = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < rW {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(hN))) = rW + 1
ke:
	rX = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rX {
		goto dG
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = rY
	if rY != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
dG:
	eh = hN
	rZ = 2
	cW = hO
	r0 = b + 48
	goto j1
j2:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	HF = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	HG = m.G32
	if HF == HG {
		goto kf
	}
	sa = -2147483646
	cX = 0
	ej = cq
	sb = bj
kg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cX
	HH = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = HI
	sc = Fn772(m, ej, sb, sa)
	a = m.M
	if cX == 0 {
		goto bf
	}
	sd = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < sd {
		goto bf
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = se
	if se != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bf:
	sf = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < sf {
		goto dH
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = sg
	if sg != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
dH:
	sh = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < sh {
		goto dI
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = si
	if si != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
dI:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hQ
	if sc == hQ {
		b0 = hQ
		b1 = r5
		goto p
	}
	bZ = sc
	goto be
kf:
	fv = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	r6 = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < r6 {
		goto kh
	}
	*(*int32)(unsafe.Add(a, uint32(hP))) = r6 + 1
kh:
	r7 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < r7 {
		goto ki
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = r7 + 1
ki:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fv
	r8 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < r8 {
		goto dJ
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = r9
	if r9 != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
dJ:
	sa = 3
	cX = hP
	ej = fv
	sb = b + 48
	goto kg
j9:
	HL = m.Env.PyList_Append(m, am, bZ)
	a = m.M
	sj = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < sj {
		goto dK
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = sk
	if sk != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dK:
	if HL != 0 {
		goto I
	}
	goto ka
jP:
	ss = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ss {
		goto dL
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = st
	if st != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
dL:
	su = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < su {
		goto dM
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = sv
	if sv != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
dM:
	sw = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[73])))
	hT = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[117])))
	HP = *(*int32)(unsafe.Add(a, uint32(hT)+12))
	el = m.Env.X_PyDict_GetItem_KnownHash(m, HO, hT, HP)
	a = m.M
	if el == 0 {
		goto kj
	}
	sx = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < sx {
		an = el
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = sx + 1
	an = el
dN:
	HV = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[120])))
	HW = *(*int32)(unsafe.Add(a, uint32(an)+4))
	sD = *(*int32)(unsafe.Add(a, uint32(HW)+64))
	if sD == 0 {
		goto kk
	}
	fx = 0
	hU = 3042
	sE = m.G1
	HX = m.Env.Py_EnterRecursiveCall(m, sE+14034)
	a = m.M
	if HX == fx {
		goto kl
	}
	ap = sE + 2244
	aq = hU
	ar = fx
	as = an
	goto f
kj:
	sy = m.Env.PyErr_Occurred(m)
	a = m.M
	if sy == 0 {
		goto dO
	}
	HQ = m.G1
	HR = m.G20
	HS = *(*int32)(unsafe.Add(a, uint32(HR)))
	HT = m.Env.PyErr_GivenExceptionMatches(m, sy, HS)
	a = m.M
	if HT != 0 {
		goto km
	}
	sA = HQ + 2244
kn:
	sB = 0
	b2 = sB
	b3 = sA
	b4 = 3042
	b5 = sB
	goto k
dO:
	HU = m.G1
	sz = Fn783(m, hT)
	a = m.M
	if sz != 0 {
		an = sz
		goto dN
	}
	sA = HU + 2244
	goto kn
km:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dO
dP:
	sJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < sJ {
		goto dQ
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = sK
	if sK != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
dQ:
	H3 = m.G1
	cr = m.Env.PyList_New(m, int32(1))
	a = m.M
	if cr != 0 {
		goto ko
	}
	sL = 0
	p = b
	C = g
	D = c
	q = sL
	E = H3 + 2244
	F = f
	G = n
	H = 3042
	r = hV
	s = sL
	I = T
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
kk:
	H2 = m.G1
	sH = 0
	sI = m.Env.PyObject_Call(m, an, sC, sH)
	a = m.M
	if sI != 0 {
		hV = sI
		goto dP
	}
	ap = H2 + 2244
	aq = 3042
	ar = sH
	as = an
	goto f
kl:
	sF = m.T0[sD].(func(*base.Module, int32, int32, int32) int32)(m, an, sC, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if sF != 0 {
		hV = sF
		goto dP
	}
	HY = m.G1
	HZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if HZ != 0 {
		ap = HY + 2244
		aq = hU
		ar = fx
		as = an
		goto f
	}
	sG = m.G1
	H0 = m.G24
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)))
	m.Env.PyErr_SetString(m, H1, sG+52899)
	a = m.M
	ap = sG + 2244
	aq = hU
	ar = fx
	as = an
	goto f
ko:
	H4 = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	*(*int32)(unsafe.Add(a, uint32(H4))) = hV
	H5 = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fy = m.Env.PyNumber_Add(m, H6, cr)
	a = m.M
	if fy == 0 {
		ap = H5 + 2244
		aq = 3041
		ar = 0
		as = cr
		goto f
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	sM = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < sM {
		goto dR
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = sN
	if sN != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	sO = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < sO {
		goto dS
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = sP
	if sP != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
dS:
	sQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < sQ {
		ab = fy
		goto J
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = sR
	if sR != 0 {
		ab = fy
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	ab = fy
	goto J
ik:
	Ia = m.Env.PyObject_GetAttr(m, c, sS)
	a = m.M
	aG = Ia
	goto il
im:
	Ic = m.G26
	if aG == Ic {
		goto dT
	}
	Id = m.G14
	if aG == Id {
		goto dT
	}
	Ie = m.G5
	if aG != Ie {
		goto kp
	}
dT:
	If = m.G26
	sX = base.B2i32(aG == If)
kq:
	sY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < sY {
		goto dU
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = sZ
	if sZ != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
dU:
	if sX == 0 {
		goto kr
	}
	fA = g
dV:
	Iw = m.G1
	ta = m.Env.PyNumber_Add(m, ab, n)
	a = m.M
	if ta != 0 {
		goto ks
	}
	tb = fA
	tc = Iw + 2244
	td = 3046
kt:
	te = 0
	p = b
	C = tb
	D = c
	q = X
	E = tc
	F = f
	G = n
	H = td
	r = te
	s = te
	I = ab
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
kp:
	Ig = m.G1
	sV = 0
	sW = m.Env.PyObject_IsTrue(m, aG)
	a = m.M
	if sV <= sW {
		sX = sW
		goto kq
	}
	p = b
	C = g
	D = c
	q = 0
	E = Ig + 2244
	F = f
	G = n
	H = sU
	r = aG
	s = sV
	I = ab
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
ks:
	tf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < tf {
		goto dW
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = tg
	if tg != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
dW:
	ba = fA
	bb = f
	aW = ta
	bc = ab
	bd = S
	be = k
	bf = l
	bg = h
	bh = j
	bM = aj
	bN = af
	bO = bU
	bP = bV
	goto i
kr:
	s0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Ih = m.G27
	Ii = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[76])))
	if s0 != Ih {
		goto ku
	}
	hX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hX&1 == 0 {
		goto kv
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < s1 {
		em = cY
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = s1 + 1
	em = cY
dX:
	s6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s6 {
		goto dY
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s7
	if s7 != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
dY:
	s8 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	fz = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if s8 <= fz {
		goto dZ
	}
	if fz <= s8>>1 {
		goto dZ
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < s9 {
		goto kw
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s9 + 1
kw:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = fz + 1
	It = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(It+fz<<2))) = o
	fA = em
	goto dV
B:
	Is = m.G1
	if cZ != 0 {
		em = cZ
		goto dX
	}
	u = X
	v = Is + 2244
	w = 3044
	x = ab
	y = S
	z = k
	A = l
	B = h
	goto b
kx:
	s4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if s2 != 0 {
		goto ky
	}
	s5 = s4
kz:
	Ir = m.Env.PyLong_FromLong(m, s5+1)
	a = m.M
	cZ = Ir
	goto B
ku:
	Io = m.G25
	if s0 != Io {
		goto kA
	}
	LQ = *(*float64)(unsafe.Add(a, uint32(g)+8))
	Ip = m.Env.PyFloat_FromDouble(m, base.F64_add(LQ, float64(1)))
	a = m.M
	cZ = Ip
	goto B
kv:
	s2 = hX & 2
	s3 = int32(uint32(hX) >> 3)
	if s3 == 1 {
		goto kx
	}
	if s3 != 2 {
		goto kB
	}
	LL = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	LM = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	x7 = LL<<30 | LM
	if s2 != 0 {
		goto kC
	}
	x8 = x7
kD:
	Ij = m.Env.PyLong_FromLongLong(m, x8+1)
	a = m.M
	cZ = Ij
	goto B
kB:
	Ik = m.G27
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)+48))
	Im = *(*int32)(unsafe.Add(a, uint32(Il)))
	In = m.T0[Im].(func(*base.Module, int32, int32) int32)(m, g, cY)
	a = m.M
	cZ = In
	goto B
kC:
	x8 = 0 - x7
	goto kD
kA:
	Iq = m.Env.PyNumber_InPlaceAdd(m, g, cY)
	a = m.M
	cZ = Iq
	goto B
ky:
	s5 = 0 - s4
	goto kz
dZ:
	Iu = m.G1
	Iv = m.Env.PyList_Append(m, ab, o)
	a = m.M
	if Iv != -1 {
		fA = em
		goto dV
	}
	tb = em
	tc = Iu + 2244
	td = 3045
	goto kt
ii:
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ti
	Iy = m.G1
	if ti != 0 {
		tj = Iy + 2244
		goto ij
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	Iz = m.G1
	p = b
	C = g
	D = c
	q = b0
	E = Iz + 2244
	F = f
	G = n
	H = b1
	r = by
	s = am
	I = T
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
id:
	tr = 0
	hZ = m.Env.PyObject_Call(m, a8, tn, tr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hZ
	IJ = m.G1
	if hZ != 0 {
		ts = hZ
		goto ig
	}
	ap = IJ + 2244
	aq = 3030
	ar = a8
	as = tr
	goto f
aY:
	tq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tq
	II = m.G1
	b2 = tq
	b3 = II + 2244
	b4 = 3030
	b5 = a8
	goto k
ie:
	IE = m.Env.PyErr_Occurred(m)
	a = m.M
	if IE != 0 {
		goto aY
	}
	IF = m.G1
	IG = m.G24
	IH = *(*int32)(unsafe.Add(a, uint32(IG)))
	m.Env.PyErr_SetString(m, IH, IF+52899)
	a = m.M
	goto aY
ih:
	IL = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	*(*int32)(unsafe.Add(a, uint32(IL))) = ts
	tw = 0
	h0 = m.Env.PyList_New(m, tw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h0
	IM = m.G1
	if h0 == 0 {
		ap = IM + 2244
		aq = 3031
		ar = bB
		as = tw
		goto f
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h1 {
		ty = h1
		goto kE
	}
	tx = h1 + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = tx
	ty = tx
kE:
	IN = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if 1 <= IN {
		goto kF
	}
	et = h0
	ic = ty
	eu = 0
kG:
	if 1073741823 < ic {
		goto d0
	}
	ub = ic + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ub
	if ub != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
d0:
	if eu == 0 {
		goto bg
	}
	uc = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < uc {
		goto bg
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = ud
	if ud != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
bg:
	Jc = m.G1
	c3 = m.Env.PyNumber_Add(m, bB, et)
	a = m.M
	if c3 != 0 {
		goto kH
	}
	ap = Jc + 2244
	aq = tv
	ar = bB
	as = 0
	goto f
t:
	JH = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if u4 <= 1073741823 {
		goto kI
	}
	il = JH + 2244
d1:
	p = b
	C = g
	D = c
	q = c5
	E = il
	F = f
	G = n
	H = 3031
	r = bB
	s = T
	I = T
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
d2:
	c5 = 0
	goto t
kF:
	h2 = 0
	en = h2
	h3 = h2
	tz = h2
kJ:
	IO = *(*int32)(unsafe.Add(a, uint32(T)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(IO+h3)))
	tA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < tA {
		goto kK
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = tA + 1
kK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	if en == 0 {
		goto bh
	}
	tB = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < tB {
		goto bh
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = tC
	if tC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
bh:
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h4
	tD = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[73])))
	h5 = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[117])))
	IQ = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	eo = m.Env.X_PyDict_GetItem_KnownHash(m, IP, h5, IQ)
	a = m.M
	if eo == h4 {
		goto kL
	}
	tE = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < tE {
		ao = eo
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = tE + 1
	ao = eo
d3:
	tH = m.G1
	IU = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[73])))
	h6 = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[121])))
	IV = *(*int32)(unsafe.Add(a, uint32(h6)+12))
	ep = m.Env.X_PyDict_GetItem_KnownHash(m, IU, h6, IV)
	a = m.M
	if ep == 0 {
		goto kM
	}
	tI = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < tI {
		bD = ep
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = tI + 1
	bD = ep
d4:
	IZ = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	I0 = m.G32
	if IZ == I0 {
		goto kN
	}
	eq = bD
	c0 = 0
	tP = -2147483647
	tQ = bj
kO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c0
	er = Fn772(m, eq, tQ, tP)
	a = m.M
	if c0 == 0 {
		goto bi
	}
	tR = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < tR {
		goto bi
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = tS
	if tS != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bi:
	tT = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < tT {
		goto d5
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = tU
	if tU != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
d5:
	if er == 0 {
		c5 = ao
		goto t
	}
	I1 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	I2 = m.G32
	if I1 == I2 {
		goto kP
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	tZ = I3
	es = ao
	t0 = -2147483646
	t1 = bj
kQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tZ
	I4 = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I5
	I6 = Fn772(m, es, t1, t0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I6
	fC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fC == 0 {
		goto bj
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < t2 {
		goto bj
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = t3
	if t3 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	t4 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < t4 {
		goto d6
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = t5
	if t5 != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
d6:
	t6 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < t6 {
		goto d7
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = t7
	if t7 != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
d7:
	ia = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c1 == ia {
		c5 = ia
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	I7 = *(*int32)(unsafe.Add(a, uint32(c2)+16))
	ib = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	if I7 <= ib {
		goto kR
	}
	*(*int32)(unsafe.Add(a, uint32(c2)+8)) = ib + 1
	I8 = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	*(*int32)(unsafe.Add(a, uint32(I8+ib<<2))) = c1
kS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ua = tz + 1
	Ja = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if ua < Ja {
		en = bC
		h3 = h3 + 4
		tz = ua
		goto kJ
	}
	Jb = *(*int32)(unsafe.Add(a, uint32(T)))
	et = c2
	ic = Jb
	eu = bC
	goto kG
kL:
	tF = m.Env.PyErr_Occurred(m)
	a = m.M
	if tF == 0 {
		goto kT
	}
	IR = m.G20
	IS = *(*int32)(unsafe.Add(a, uint32(IR)))
	IT = m.Env.PyErr_GivenExceptionMatches(m, tF, IS)
	a = m.M
	if IT == 0 {
		goto d2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kT:
	tG = Fn783(m, h5)
	a = m.M
	if tG == 0 {
		goto d2
	}
	ao = tG
	goto d3
kM:
	tJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if tJ == 0 {
		goto kU
	}
	IW = m.G20
	IX = *(*int32)(unsafe.Add(a, uint32(IW)))
	IY = m.Env.PyErr_GivenExceptionMatches(m, tJ, IX)
	a = m.M
	if IY == 0 {
		c5 = ao
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kU:
	tK = Fn783(m, h6)
	a = m.M
	if tK == 0 {
		c5 = ao
		goto t
	}
	bD = tK
	goto d4
kN:
	h7 = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	tL = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < tL {
		goto kV
	}
	*(*int32)(unsafe.Add(a, uint32(h8))) = tL + 1
kV:
	tM = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < tM {
		goto kW
	}
	*(*int32)(unsafe.Add(a, uint32(h7))) = tM + 1
kW:
	tN = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < tN {
		goto d8
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = tO
	if tO != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
d8:
	eq = h7
	c0 = h8
	tP = 2
	tQ = b + 48
	goto kO
kP:
	fB = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fB
	h9 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	tV = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < tV {
		goto kX
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = tV + 1
kX:
	tW = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < tW {
		goto kY
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = tW + 1
kY:
	tX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < tX {
		goto d9
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = tY
	if tY != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
d9:
	tZ = fB
	es = h9
	t0 = 3
	t1 = b + 48
	goto kQ
kR:
	I9 = m.Env.PyList_Append(m, c2, c1)
	a = m.M
	t8 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < t8 {
		goto ea
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = t9
	if t9 != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
ea:
	if I9 != 0 {
		c5 = ia
		goto t
	}
	goto kS
kH:
	ue = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ue {
		goto eb
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = uf
	if uf != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
eb:
	ug = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < ug {
		goto ec
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = uh
	if uh != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
ec:
	ui = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[73])))
	id = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[117])))
	Je = *(*int32)(unsafe.Add(a, uint32(id)+12))
	ev = m.Env.X_PyDict_GetItem_KnownHash(m, Jd, id, Je)
	a = m.M
	if ev == 0 {
		goto kZ
	}
	uj = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < uj {
		goto k0
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = uj + 1
k0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ev
	cs = ev
k1:
	Jk = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[112])))
	Jl = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	un = *(*int32)(unsafe.Add(a, uint32(Jl)+64))
	if un == 0 {
		goto k2
	}
	fD = 0
	ig = 3033
	uo = m.G1
	Jm = m.Env.Py_EnterRecursiveCall(m, uo+14034)
	a = m.M
	if Jm == fD {
		goto k3
	}
	cv = uo + 2244
	cw = ig
	cx = fD
u:
	u0 = 0
	u1 = cv
	u2 = cw
	u3 = cx
k4:
	p = b
	C = g
	D = c
	q = u0
	E = u1
	F = f
	G = n
	H = u2
	r = u3
	s = c3
	I = T
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
kZ:
	uk = m.Env.PyErr_Occurred(m)
	a = m.M
	if uk == 0 {
		goto ed
	}
	Jf = m.G20
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf)))
	Jh = m.Env.PyErr_GivenExceptionMatches(m, uk, Jg)
	a = m.M
	if Jh != 0 {
		goto k5
	}
	ul = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ul
	Ji = m.G1
	cv = Ji + 2244
	cw = 3033
	cx = ul
	goto u
ed:
	ie = Fn783(m, id)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ie
	Jj = m.G1
	if ie != 0 {
		cs = ie
		goto k1
	}
	cv = Jj + 2244
	cw = 3033
	cx = 0
	goto u
k5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ed
ee:
	ut = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ut {
		goto ef
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = uu
	if uu != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ef:
	ct = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
	Js = m.G1
	if ct != 0 {
		goto k6
	}
	u0 = 0
	u1 = Js + 2244
	u2 = 3033
	u3 = ih
	goto k4
k2:
	Jr = m.G1
	ur = 0
	us = m.Env.PyObject_Call(m, cs, um, ur)
	a = m.M
	if us != 0 {
		ih = us
		goto ee
	}
	cv = Jr + 2244
	cw = 3033
	cx = ur
	goto u
k3:
	up = m.T0[un].(func(*base.Module, int32, int32, int32) int32)(m, cs, um, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if up != 0 {
		ih = up
		goto ee
	}
	Jn = m.G1
	Jo = m.Env.PyErr_Occurred(m)
	a = m.M
	if Jo != 0 {
		cv = Jn + 2244
		cw = ig
		cx = fD
		goto u
	}
	uq = m.G1
	Jp = m.G24
	Jq = *(*int32)(unsafe.Add(a, uint32(Jp)))
	m.Env.PyErr_SetString(m, Jq, uq+52899)
	a = m.M
	cv = uq + 2244
	cw = ig
	cx = fD
	goto u
k6:
	Jt = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	*(*int32)(unsafe.Add(a, uint32(Jt))) = ih
	Ju = m.G1
	cu = m.Env.PyNumber_Add(m, c3, ct)
	a = m.M
	if cu == 0 {
		cv = Ju + 2244
		cw = 3032
		cx = 0
		goto u
	}
	uv = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < uv {
		goto eg
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = uw
	if uw != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
eg:
	ux = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ux {
		goto eh
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = uy
	if uy != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
eh:
	uz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < uz {
		goto ei
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = uA
	if uA != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ei:
	uB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = uB
	uC = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[73])))
	ii = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[122])))
	Jw = *(*int32)(unsafe.Add(a, uint32(ii)+12))
	ew = m.Env.X_PyDict_GetItem_KnownHash(m, Jv, ii, Jw)
	a = m.M
	if ew == uB {
		goto k7
	}
	uD = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < uD {
		bE = ew
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = uD + 1
	bE = ew
ej:
	JC = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	JD = m.G32
	if JC == JD {
		goto k8
	}
	uL = -2147483644
	uM = 0
	uN = f3
	c4 = bE
k9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uM
	JE = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ex
	if ex == 0 {
		uW = c4
		goto la
	}
	uO = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < uO {
		uP = ex
		goto lb
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = uO + 1
	JF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	uP = JF
lb:
	fF = m.Env.PyObject_Vectorcall(m, c4, uN, uL, uP)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if fG == 0 {
		goto bk
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < uQ {
		goto bk
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = uR
	if uR != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ik = *(*int32)(unsafe.Add(a, uint32(b)+88))
	uS = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < uS {
		goto ek
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = uT
	if uT != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	uU = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < uU {
		goto el
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = uV
	if uV != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
el:
	if fF != 0 {
		goto lc
	}
	uW = 0
la:
	JG = m.G1
	uX = 0
	p = b
	C = g
	D = c
	q = uX
	E = JG + 2244
	F = f
	G = n
	H = 3034
	r = uX
	s = uW
	I = cu
	J = S
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
k7:
	uE = m.Env.PyErr_Occurred(m)
	a = m.M
	if uE == 0 {
		goto em
	}
	Jx = m.G1
	Jy = m.G20
	Jz = *(*int32)(unsafe.Add(a, uint32(Jy)))
	JA = m.Env.PyErr_GivenExceptionMatches(m, uE, Jz)
	a = m.M
	if JA != 0 {
		goto ld
	}
	uG = Jx + 2244
le:
	at = uG
	au = 3034
	av = 0
	aw = cu
	ax = S
	ay = k
	az = l
	aA = h
	goto e
em:
	JB = m.G1
	uF = Fn783(m, ii)
	a = m.M
	if uF != 0 {
		bE = uF
		goto ej
	}
	uG = JB + 2244
	goto le
ld:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto em
k8:
	fE = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fE
	ij = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	uH = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < uH {
		goto lf
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = uH + 1
lf:
	uI = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < uI {
		goto lg
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = uI + 1
lg:
	uJ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < uJ {
		goto en
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = uK
	if uK != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
en:
	uL = 5
	uM = fE
	uN = b + 48
	c4 = ij
	goto k9
lc:
	uY = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < uY {
		cB = cu
		cC = S
		cD = h
		cE = aj
		cF = af
		goto m
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = uZ
	if uZ != 0 {
		cB = cu
		cC = S
		cD = h
		cE = aj
		cF = af
		goto m
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
	cB = cu
	cC = S
	cD = h
	cE = aj
	cF = af
	goto m
kI:
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = u5
	JI = m.G1
	if u5 != 0 {
		il = JI + 2244
		goto d1
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	JJ = m.G1
	il = JJ + 2244
	goto d1
ic:
	JO = m.G26
	if a9 == JO {
		goto eo
	}
	JP = m.G14
	if a9 == JP {
		goto eo
	}
	JQ = m.G5
	if a9 != JQ {
		goto lh
	}
eo:
	JR = m.G26
	vg = base.B2i32(a9 == JR)
li:
	vh = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < vh {
		goto ep
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = vi
	if vi != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ep:
	fI = base.B2i32(vg == 0)
	goto cT
lh:
	JS = m.G1
	ve = 0
	vf = m.Env.PyObject_IsTrue(m, a9)
	a = m.M
	if ve <= vf {
		vg = vf
		goto li
	}
	p = b
	C = g
	D = c
	q = 0
	E = JS + 2244
	F = f
	G = n
	H = d2
	r = a9
	s = ve
	I = d
	J = Y
	K = k
	L = l
	N = j
	O = o
	P = h
	goto a
ib:
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = vl
	JW = m.G5
	if vl != 0 {
		ba = g
		bb = f
		aW = n
		bc = d
		bd = Y
		be = k
		bf = l
		bg = JW
		bh = j
		bM = fI
		bN = af
		bO = bU
		bP = bV
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	JX = m.G5
	cB = d
	cC = Y
	cD = JX
	cE = fI
	cF = af
	goto m
gG:
	vq = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < vq {
		goto eq
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = vr
	if vr != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	vs = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	JZ = m.G33
	if vs != JZ {
		im = m.G1
		J0 = *(*int32)(unsafe.Add(a, uint32(vs)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = im + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = J0
		J1 = m.G16
		J2 = *(*int32)(unsafe.Add(a, uint32(J1)))
		J3 = m.Env.PyErr_Format(m, J2, im+28805, b+16)
		a = m.M
		p = b
		C = g
		D = c
		q = vo
		E = im + 2244
		F = f
		G = n
		H = vp
		r = cA
		s = 0
		I = d
		J = e
		K = k
		L = l
		N = j
		O = o
		P = h
		goto a
	}
	J4 = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	vt = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < vt {
		goto er
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = vu
	if vu != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
er:
	cB = d
	cC = e
	cD = h
	cE = base.B2i32(J4 == 0)
	cF = af
	goto m
es:
	if vA != 0 {
		goto A
	}
	Kj = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[104])))
	Kk = m.G5
	if eA != Kk {
		goto lj
	}
	Kl = m.G5
	if f != Kl {
		goto T
	}
bl:
	Kx = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[123])))
	Ky = m.G5
	if eB != Ky {
		goto lk
	}
	Kz = m.G5
	if i != Kz {
		goto U
	}
	goto c
G:
	Kc = m.G1
	vw = 2982
	bF = m.Env.PyObject_RichCompare(m, f, ez, int32(2))
	a = m.M
	if bF != 0 {
		goto ll
	}
	u = W
	v = Kc + 2244
	w = vw
	x = d
	y = e
	z = V
	A = i
	B = U
	goto b
gF:
	in = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J8 = m.G25
	if in == J8 {
		goto G
	}
	J9 = m.G27
	if in != J9 {
		goto lm
	}
	if f == ez {
		goto A
	}
	goto G
lm:
	Ka = m.G33
	if in != Ka {
		goto G
	}
	if f == ez {
		goto A
	}
	Kb = m.Env.PyUnicode_Equal(m, f, ez)
	a = m.M
	vA = base.B2i32(Kb != 0)
	goto es
ll:
	Kd = m.G26
	if bF == Kd {
		goto et
	}
	Ke = m.G14
	if bF == Ke {
		goto et
	}
	Kf = m.G5
	if bF != Kf {
		goto ln
	}
et:
	Kg = m.G26
	io = base.B2i32(bF == Kg)
lo:
	vx = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < vx {
		goto eu
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = vy
	if vy != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
eu:
	Ki = m.G1
	vz = 0
	if vz <= io {
		vA = io
		goto es
	}
	at = Ki + 2244
	au = vw
	av = vz
	aw = d
	ax = e
	ay = V
	az = i
	aA = U
	goto e
ln:
	Kh = m.Env.PyObject_IsTrue(m, bF)
	a = m.M
	io = Kh
	goto lo
ev:
	if vF == 0 {
		goto c
	}
	goto bl
T:
	Kq = m.G1
	vB = 2983
	bG = m.Env.PyObject_RichCompare(m, f, eA, int32(2))
	a = m.M
	if bG != 0 {
		goto lp
	}
	u = W
	v = Kq + 2244
	w = vB
	x = d
	y = e
	z = V
	A = i
	B = U
	goto b
lj:
	ip = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Km = m.G25
	if ip == Km {
		goto T
	}
	Kn = m.G27
	if ip != Kn {
		goto lq
	}
	if f == eA {
		goto bl
	}
	goto T
lq:
	Ko = m.G33
	if ip != Ko {
		goto T
	}
	if f == eA {
		goto bl
	}
	Kp = m.Env.PyUnicode_Equal(m, f, eA)
	a = m.M
	vF = base.B2i32(Kp != 0)
	goto ev
lp:
	Kr = m.G26
	if bG == Kr {
		goto ew
	}
	Ks = m.G14
	if bG == Ks {
		goto ew
	}
	Kt = m.G5
	if bG != Kt {
		goto lr
	}
ew:
	Ku = m.G26
	iq = base.B2i32(bG == Ku)
ls:
	vC = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < vC {
		goto ex
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = vD
	if vD != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ex:
	Kw = m.G1
	vE = 0
	if vE <= iq {
		vF = iq
		goto ev
	}
	at = Kw + 2244
	au = vB
	av = vE
	aw = d
	ax = e
	ay = V
	az = i
	aA = U
	goto e
lr:
	Kv = m.Env.PyObject_IsTrue(m, bG)
	a = m.M
	iq = Kv
	goto ls
ey:
	if vK != 0 {
		goto A
	}
	goto c
U:
	KE = m.G1
	vG = 2983
	bH = m.Env.PyObject_RichCompare(m, i, eB, int32(3))
	a = m.M
	if bH != 0 {
		goto lt
	}
	u = W
	v = KE + 2244
	w = vG
	x = d
	y = e
	z = V
	A = i
	B = U
	goto b
lk:
	ir = *(*int32)(unsafe.Add(a, uint32(i)+4))
	KA = m.G25
	if ir == KA {
		goto U
	}
	KB = m.G27
	if ir != KB {
		goto lu
	}
	if i == eB {
		goto c
	}
	goto U
lu:
	KC = m.G33
	if ir != KC {
		goto U
	}
	if i == eB {
		goto c
	}
	KD = m.Env.PyUnicode_Equal(m, i, eB)
	a = m.M
	vK = base.B2i32(KD == 0)
	goto ey
lt:
	KF = m.G26
	if bH == KF {
		goto ez
	}
	KG = m.G14
	if bH == KG {
		goto ez
	}
	KH = m.G5
	if bH != KH {
		goto lv
	}
ez:
	KI = m.G26
	is = base.B2i32(bH == KI)
lw:
	vH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < vH {
		goto eA
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = vI
	if vI != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
eA:
	KK = m.G1
	vJ = 0
	if vJ <= is {
		vK = is
		goto ey
	}
	at = KK + 2244
	au = vG
	av = vJ
	aw = d
	ax = e
	ay = V
	az = i
	aA = U
	goto e
lv:
	KJ = m.Env.PyObject_IsTrue(m, bH)
	a = m.M
	is = KJ
	goto lw
bm:
	wf = iB
	wg = iC
	wh = 2985
	goto gD
gx:
	vR = m.Env.PyErr_Occurred(m)
	a = m.M
	if vR == 0 {
		goto eB
	}
	KS = m.G20
	KT = *(*int32)(unsafe.Add(a, uint32(KS)))
	KU = m.Env.PyErr_GivenExceptionMatches(m, vR, KT)
	a = m.M
	if KU != 0 {
		goto lx
	}
	vS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = vS
	KV = m.G1
	iB = vS
	iC = KV + 2244
	goto bm
eB:
	vT = Fn783(m, it)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = vT
	KW = m.G1
	if vT != 0 {
		goto gz
	}
	iB = W
	iC = KW + 2244
	goto bm
lx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eB
gA:
	K0 = m.Env.PyObject_GetAttr(m, c, vU)
	a = m.M
	db = K0
	goto gB
gC:
	K2 = m.G14
	K3 = m.G26
	if aj != 0 {
		goto ly
	}
	cG = K2
lz:
	vW = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < vW {
		goto lA
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = vW + 1
lA:
	iu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	K4 = *(*int32)(unsafe.Add(a, uint32(iu)+4))
	K5 = m.G32
	if K4 == K5 {
		goto lB
	}
	fK = -2147483641
	b6 = 0
	fL = f3
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b6
	K6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	iz = Fn772(m, K6, fL, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iz
	if b6 == 0 {
		goto bo
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < v1 {
		goto bo
	}
	v2 = v1 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = v2
	if v2 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	v3 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < v3 {
		goto eC
	}
	v4 = v3 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = v4
	if v4 != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
eC:
	v5 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < v5 {
		goto eD
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = v6
	if v6 != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
eD:
	iA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	v7 = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < v7 {
		goto eE
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = v8
	if v8 != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
eE:
	v9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v9
	K7 = m.G1
	if iz != 0 {
		goto lC
	}
	iB = v9
	iC = K7 + 2244
	goto bm
ly:
	cG = K3
	goto lz
lB:
	dc = *(*int32)(unsafe.Add(a, uint32(iu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dc
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+8))
	vX = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < vX {
		goto lD
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = vX + 1
lD:
	vY = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < vY {
		goto lE
	}
	*(*int32)(unsafe.Add(a, uint32(iv))) = vY + 1
lE:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iv
	ix = 8
	iy = b + 48
	vZ = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < vZ {
		fK = ix
		b6 = dc
		fL = iy
		goto bn
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = v0
	if v0 != 0 {
		fK = ix
		b6 = dc
		fL = iy
		goto bn
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
	fK = ix
	b6 = dc
	fL = iy
	goto bn
lC:
	wa = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < wa {
		goto eF
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = wb
	if wb != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	wc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < wc {
		goto lF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = wc + 1
lF:
	wd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < wd {
		goto eG
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = we
	if we != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
eG:
	ba = g
	bb = i
	aW = n
	bc = d
	bd = e
	be = V
	bf = i
	bg = iz
	bh = j
	bM = 1
	bN = 0
	bO = bq
	bP = br
	goto i
gv:
	wj = 0 - eC
	goto gw
b2:
	de = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = de
	Lu = m.G1
	Lv = m.G5
	iI = 2965
	if de != 0 {
		goto lG
	}
	aH = 0
	aI = Lu + 2244
	aJ = iI
	aK = aC
	aL = eE
	aM = Lv
	goto g
gq:
	ws = m.Env.PyErr_Occurred(m)
	a = m.M
	if ws == 0 {
		goto eH
	}
	La = m.G20
	Lb = *(*int32)(unsafe.Add(a, uint32(La)))
	Lc = m.Env.PyErr_GivenExceptionMatches(m, ws, Lb)
	a = m.M
	if Lc != 0 {
		goto lH
	}
	wt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = wt
	Ld = m.G1
	Le = m.G5
	eF = wt
	eG = Ld + 2244
	eH = 2962
	eI = e
	eJ = Le
	goto y
eH:
	iE = Fn783(m, iD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iE
	Lf = m.G1
	Lg = m.G5
	if iE != 0 {
		b7 = iE
		goto gs
	}
	aH = 0
	aI = Lf + 2244
	aJ = 2962
	aK = aC
	aL = e
	aM = Lg
	goto g
lH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eH
gt:
	iF = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iF
	dd = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	wu = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < wu {
		goto lI
	}
	*(*int32)(unsafe.Add(a, uint32(iF))) = wu + 1
lI:
	wv = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < wv {
		goto lJ
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = wv + 1
lJ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dd
	iG = 2
	iH = b + 48
	ww = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ww {
		cI = dd
		fM = iH
		fN = iG
		goto aE
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = wx
	if wx != 0 {
		cI = dd
		fM = iH
		fN = iG
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	cI = dd
	fM = iH
	fN = iG
	goto aE
gu:
	if e == 0 {
		goto bp
	}
	wD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < wD {
		goto bp
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = wE
	if wE != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Lm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Ln = m.G11
	if Lm != Ln {
		goto lK
	}
	wF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if wF <= fP {
		goto eI
	}
	if fP <= wF>>1 {
		goto eI
	}
	wG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < wG {
		goto lL
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = wG + 1
lL:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fP + 1
	Lo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(Lo+fP<<2))) = bK
V:
	eE = bK
	goto b2
lK:
	wI = m.G1
	Ls = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	wJ = 0
	fQ = m.Env.PyObject_VectorcallMethod(m, Ls, b+48, int32(-2147483646), wJ)
	a = m.M
	Lt = m.G5
	if fQ != 0 {
		goto lM
	}
	wY = wJ
	wZ = wI + 2244
	w0 = Lt
	goto bY
eI:
	Lp = m.G1
	wH = 0
	Lq = m.Env.PyList_Append(m, l1, bK)
	a = m.M
	Lr = m.G5
	if wH <= Lq {
		goto V
	}
	wY = wH
	wZ = Lp + 2244
	w0 = Lr
	goto bY
lM:
	wK = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < wK {
		goto V
	}
	wL = wK + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = wL
	if wL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
	goto V
lG:
	df = Fn1000(m, de, cm, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = df
	Lw = m.G1
	Lx = m.G5
	if df == 0 {
		aH = 0
		aI = Lw + 2244
		aJ = iI
		aK = aC
		aL = eE
		aM = Lx
		goto g
	}
	wM = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < wM {
		goto eJ
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = wN
	if wN != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
eJ:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iJ
	Ly = Fn1016(m, l1, -1, df, 1)
	a = m.M
	Lz = m.G1
	LA = m.G5
	if !(iJ <= Ly) {
		eF = iJ
		eG = Lz + 2244
		eH = iI
		eI = eE
		eJ = LA
		goto y
	}
	wO = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < wO {
		goto eK
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = wP
	if wP != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
eK:
	wQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = wQ
	LB = m.G5
	wR = eE
	wS = cm
	wT = i
	wU = LB
	wV = wQ
	wW = bq
	wX = br
	goto bZ
e7:
	fS = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fS
	iL = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	xb = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < xb {
		goto lN
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = xb + 1
lN:
	xc = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < xc {
		goto lO
	}
	*(*int32)(unsafe.Add(a, uint32(iL))) = xc + 1
lO:
	xd = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < xd {
		goto eL
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = xe
	if xe != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
eL:
	xf = fS
	eL = iL
	xg = 5
	xh = b + 48
	goto e8
e9:
	xm = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < xm {
		goto eM
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = xn
	if xn != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
eM:
	xo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = xo
	ba = g
	bb = f
	aW = n
	bc = d
	bd = e
	be = t
	bf = Q
	bg = R
	bh = bk
	bM = xo
	bN = eP
	bO = dx
	bP = dy
	goto i
e6:
	xp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < xp {
		goto eN
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = xq
	if xq != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ba = b8
	bb = f
	aW = n
	bc = d
	bd = e
	be = t
	bf = Q
	bg = R
	bh = bk
	bM = aj
	bN = eP
	bO = dx
	bP = dy
	goto i
eZ:
	xu = m.G5
	*(*int32)(unsafe.Add(a, uint32(xu))) = xt + 1
	i1 = iP
	i2 = xu
	di = iQ
	dj = iR
	dk = iS
	dl = iT
	dm = iU
	dn = iV
	do = iW
	dp = iX
	dq = i0
	dr = iY
	ds = iZ
	goto bs
}
