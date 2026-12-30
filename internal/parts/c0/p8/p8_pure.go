//go:build !arm64 && !amd64

package p8

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p7"
	"unsafe"
)

func Fn1789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dF, sV, b, it, dG, iu, sW, iv, iw, cL, sX, sY, ix, iy, iz, iA int32
	var iB, iC, c, fL, iD, iE, sZ, iF, iG, s0, s1, s2, s3, bg, iH, s4 int32
	var s5, co, fM, iI, iJ, iK, s6, s7, s8, s9, ta, tb, tc, td, te, fN int32
	var iL, tf, tg, fO, th, fP, iM, ti, tj, iN, iO, tk, bC, fQ, fR, iP int32
	var iQ, dH, tl, iR, iS, tm, tn, to, tp, cp, iT, tq, tr, cM, ar, iU int32
	var iV, dI, ts, iW, iX, tt, tu, tv, tw, cq, iY, iZ, ax, tx, ty, fS int32
	var ay, i0, i1, h, j, i2, tz, fT, tA, cN, i3, i4, tB, tC, tD, i5 int32
	var fU, cO, i6, i7, i8, i9, bD, ja, tE, i, jb, f, aM, jc, cP, aZ int32
	var tF, jd, tG, tH, dJ, je, tI, tJ, tK, tL, bh, jf, tM, tN, fV, tO int32
	var jg, tP, jh, tQ, tR, aG, tS, ji, jj, jk, tT, tU, jl, jm, jn, jo int32
	var fW, tV, tW, jp, tX, tY, fX, dK, dL, jq, dM, cQ, cR, tZ, E, K int32
	var g, F, B, d, e, S, bi, t0, t1, jr, t2, fY, js, fZ, jt, f0 int32
	var ju, dN, f1, jv, t3, t4, t5, jw, jx, jy, t6, cr, jz, t7, t8, t9 int32
	var ua, ub, uc, ud, jA, jB, jC, ue, jD, uf, jE, ug, uh, aH, jF, ui int32
	var uj, uk, ul, jG, jH, jI, jJ, jK, um, jL, un, jM, uo, up, az, f2 int32
	var f3, jN, uq, ur, jO, jP, jQ, dO, us, jR, ut, f4, dP, dQ, dR, jS int32
	var dS, O, cS, jT, jU, a0, jV, Q, bj, bk, bl, uu, uv, jW, uw, f5 int32
	var jX, f6, jY, jZ, f7, dT, f8, j0, ux, uy, uz, j1, j2, j3, dU, J int32
	var j4, j5, cT, uA, f9, bE, uB, j6, ga, j7, gb, j8, uC, bF, bG, bH int32
	var uD, uE, uF, j9, uG, uH, a1, uI, cs, uJ, uK, uL, uM, uN, ka, gc int32
	var kb, kc, gd, kd, ke, kf, uO, kg, kh, ki, kj, kk, kl, km, kn, ko int32
	var uP, uQ, uR, ge, uS, kp, kq, uT, dV, uU, uV, dW, gf, kr, ks, bI int32
	var kt, uW, ku, kv, uX, uY, uZ, T, ct, kw, kx, ky, u0, u1, kz, kA int32
	var dX, kB, u2, kC, dY, kD, kE, cU, u3, u4, u5, u6, gg, kF, kG, u7 int32
	var u8, u9, cV, kH, cW, kI, gh, gi, kJ, kK, aA, kL, kM, gj, va, gk int32
	var cu, cX, kN, kO, kP, gl, vb, vc, vd, kQ, kR, R, aB, kS, kT, kU int32
	var kV, kW, ve, vf, vg, vh, kX, kY, kZ, k0, vi, vj, vk, k1, k2, k3 int32
	var k4, gm, bm, k5, k6, vl, dZ, k7, vm, vn, vo, vp, k8, vq, k9, vr int32
	var vs, ab, gn, vt, gp, la, lb, vu, vv, vw, vx, vy, vz, vA, vB, vC int32
	var vD, vE, cY, vF, bJ, gq, lc, gr, vG, ld, vH, vI, vJ, vK, vL, vM int32
	var vN, vO, vP, vQ, vR, cZ, bK, vS, d0, le, vT, vU, vV, vW, lf, vX int32
	var lg, vY, vZ, ac, gs, v0, lh, li, v1, v2, v3, v4, v5, v6, v7, v8 int32
	var v9, wa, wb, d1, wc, d2, gt, lj, aI, gu, wd, lk, we, wf, wg, wh int32
	var wi, wj, wk, wl, wm, wn, wo, c0, bL, wp, wq, ll, lm, wr, ws, wt int32
	var wu, d3, d4, d5, d6, ln, lo, a2, lp, lq, lr, ls, lt, lu, lv, lw int32
	var lx, d7, ly, wv, ww, lz, lA, G, H, I, C, wx, d8, lB, wy, wz int32
	var wA, wB, lC, wC, lD, wD, wE, ad, bn, gv, wF, gw, lE, lF, wG, wH int32
	var wI, wJ, wK, wL, wM, wN, wO, wP, wQ, c1, wR, gx, bM, lG, wS, lH int32
	var wT, lI, wU, wV, ae, gy, wW, gz, lJ, lK, wX, wY, wZ, w0, w1, w2 int32
	var w3, w4, w5, w6, w7, c2, w8, gA, d9, lL, w9, ea, lM, xa, xb, xc int32
	var xd, lN, xe, lO, xf, xg, af, gB, xh, lP, lQ, xi, xj, xk, xl, xm int32
	var xn, xo, xp, xq, xr, xs, eb, xt, ec, gC, lR, aN, lS, lT, xu, xv int32
	var xw, gD, gE, gF, gG, lU, N, lV, lW, lX, gH, lY, lZ, l3, l4, xx int32
	var xy, xz, xA, l5, l6, l7, gI, l8, gJ, xB, xC, bo, l9, xD, xE, ma int32
	var xF, xG, gK, mb, mc, md, me, gL, mf, mg, xH, xI, xJ, c3, mh, c4 int32
	var gM, xK, mi, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU, xV, c5, mj int32
	var bN, xW, mk, xX, ml, xY, xZ, bO, c6, mm, mn, as, mo, mp, gN, x0 int32
	var mq, mr, x1, x2, x3, x4, x5, x6, x7, x8, x9, ya, yb, ed, yc, ee int32
	var gO, ms, aO, mt, yd, ye, mu, mv, yf, yg, yh, ef, gP, gQ, gR, mw int32
	var gS, mx, my, mz, mA, eg, yi, mB, yj, yk, c7, gT, gU, gV, mC, mD int32
	var mE, mF, cv, cw, cx, cy, cz, bp, bq, br, bs, bt, bu, mG, D, aJ int32
	var mH, mI, c8, yl, gW, bP, ym, mJ, gX, mK, gY, mL, yn, bQ, bR, bS int32
	var yo, yp, yq, mM, yr, ys, U, gZ, yt, yu, yv, mN, yw, mO, yx, mP int32
	var mQ, g0, mR, mS, g1, mT, mU, mV, yy, yz, mW, mX, mY, mZ, m0, m1 int32
	var m2, m3, m4, yA, yB, yC, g2, yD, m5, m6, yE, eh, yF, yG, ei, g3 int32
	var m7, yH, yI, m8, yJ, m9, yK, yL, na, yM, yN, yO, yP, yQ, cA, nb int32
	var yR, yS, yT, yU, yV, yW, yX, nc, nd, ne, nf, g4, cB, a3, yY, yZ int32
	var y0, y1, y2, g5, ng, nh, cC, ni, nj, nk, y3, nl, y4, nm, y5, y6 int32
	var aC, nn, no, y7, y8, bT, np, g6, nq, nr, ns, g7, nt, nu, y9, za int32
	var zb, zc, g8, zd, nv, nw, ze, ej, zf, g9, ek, nx, zg, zh, zi, zj int32
	var zk, ny, nz, nA, zl, ha, zm, c9, nB, nC, zn, zo, zp, nD, hb, da int32
	var nE, nF, nG, nH, zq, nI, zr, nJ, zs, zt, aD, nK, nL, zu, zv, bU int32
	var nM, hc, nN, nO, nP, aP, nQ, nR, nS, zw, hd, zx, db, he, nT, nU int32
	var zy, zz, zA, nV, el, nW, zB, em, dc, nX, zC, zD, zE, zF, nY, nZ int32
	var n0, zG, en, n1, zH, zI, zJ, zK, n2, zL, n3, zM, zN, ag, hf, zO int32
	var hg, n4, n5, zP, zQ, zR, zS, zT, zU, zV, zW, zX, zY, zZ, dd, z0 int32
	var hh, bV, n6, z1, n7, hi, z2, n8, z3, z4, ah, hj, z5, n9, z6, z7 int32
	var z8, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, de, bW, oa, ob, Ah, eo, oc int32
	var Ai, Aj, Ak, Al, od, Am, oe, An, Ao, ai, hk, Ap, of, og, Aq, Ar int32
	var As, At, Au, Av, Aw, Ax, Ay, Az, AA, ep, AB, eq, hl, oh, aQ, AC int32
	var AD, oi, oj, AE, AF, AG, er, hm, hn, ho, ok, ol, om, on, oo, op int32
	var oq, or, df, os, es, ot, AH, AI, AJ, et, ou, ov, bX, bY, hp, hq int32
	var hr, ow, bZ, ox, eu, oy, AK, AL, AM, ev, oz, oA, oB, b0, AN, AO int32
	var AP, AQ, oC, oD, oE, AR, oF, hs, oG, oH, V, W, b1, oI, AS, oJ int32
	var oK, AT, AU, AV, dg, P, oL, oM, oN, oO, AW, AX, oP, oQ, ew, oR int32
	var AY, oS, ex, oT, oU, dh, AZ, A0, A1, A2, ht, oV, oW, A3, A4, A5 int32
	var di, oX, dj, oY, dk, dl, oZ, o0, aE, o1, o2, A6, hu, ey, hv, A7 int32
	var A8, o3, o4, L, aF, o5, o6, o7, o8, o9, A9, Ba, Bb, Bc, pa, pb int32
	var pc, pd, pe, pf, Bd, hw, pg, ph, aR, Be, Bf, Bg, Bh, pi, pj, pk int32
	var Bi, ez, pl, Bj, Bk, Bl, Bm, pm, Bn, pn, Bo, Bp, aj, hx, Bq, hy int32
	var po, pp, Br, Bs, Bt, Bu, Bv, Bw, Bx, By, Bz, BA, BB, dm, BC, hz int32
	var b2, pq, hA, BD, pr, BE, BF, BG, BH, BI, BJ, BK, BL, BM, BN, BO int32
	var eA, at, BP, eB, ps, BQ, BR, BS, BT, pt, BU, pu, BV, BW, ak, hB int32
	var BX, hC, pv, pw, BY, BZ, B0, B1, B2, B3, B4, B5, B6, B7, B8, dn int32
	var B9, eC, hD, px, hE, Ca, py, Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj int32
	var Ck, Cl, do, eD, Cm, Cn, pz, pA, Co, Cp, Cq, Cr, eE, eF, eG, eH int32
	var pB, pC, a4, pD, pE, pF, pG, hF, pH, pI, hG, pJ, pK, pL, eI, pM int32
	var Cs, Ct, pN, eJ, pO, Cu, Cv, pP, pQ, cD, hH, pR, pS, pT, pU, pV int32
	var eK, eL, eM, eN, eO, pW, pX, pY, eP, Cw, pZ, p0, Cx, Cy, Cz, hI int32
	var hJ, hK, hL, hM, p1, CA, CB, CC, CD, p2, p3, CE, CF, CG, CH, CI int32
	var eQ, p4, CJ, CK, CL, CM, p5, CN, p6, CO, CP, al, bv, a5, hN, CQ int32
	var p7, CR, CS, CT, CU, CV, CW, CX, CY, CZ, C0, C1, dp, b3, p8, p9 int32
	var C2, dq, hO, C3, C4, C5, hP, eR, C6, eS, qa, C7, C8, C9, qb, Da int32
	var qc, Db, qd, Dc, Dd, am, hQ, De, qe, qf, Df, Dg, Dh, Di, Dj, Dk int32
	var Dl, Dm, Dn, Do, Dp, eT, Dq, eU, hR, qg, aS, qh, qi, Dr, Ds, Dt int32
	var hS, hT, hU, hV, qj, hW, qk, ql, hX, qm, qn, qo, qp, eV, Du, qq int32
	var Dv, Dw, Dx, Dy, Dz, qr, DA, DB, DC, DD, eW, qs, DE, DF, DG, qt int32
	var DH, qu, DI, qv, DJ, DK, an, bw, b4, hY, DL, qw, qx, DM, DN, DO int32
	var DP, DQ, DR, DS, DT, DU, DV, DW, eX, DX, eY, hZ, qy, au, DY, eZ int32
	var DZ, D0, D1, qz, aT, D2, e0, qA, D3, D4, D5, D6, qB, D7, qC, D8 int32
	var D9, ao, h0, Ea, qD, Eb, Ec, Ed, Ee, Ef, Eg, Eh, Ei, Ej, Ek, El int32
	var dr, e1, qE, qF, qG, qH, Em, En, Eo, h1, h2, h3, h4, qI, qJ, qK int32
	var qL, qM, qN, h5, qO, qP, ds, qQ, Ep, Eq, qR, Er, Es, h6, Et, Eu int32
	var Ev, e2, qS, Ew, Ex, Ey, qT, Ez, qU, EA, qV, EB, EC, ap, bx, a6 int32
	var h7, ED, h8, qW, qX, EE, EF, EG, EH, EI, EJ, EK, EL, EM, EN, EO int32
	var dt, EP, b5, h9, qY, EQ, du, ia, ER, ES, ET, ib, b6, EU, e3, qZ int32
	var EV, EW, EX, q0, EY, q1, EZ, q2, E0, E1, aq, ic, E2, q3, q4, E3 int32
	var E4, E5, E6, E7, E8, E9, Fa, Fb, Fc, Fd, e4, Fe, e5, id, q5, aU int32
	var q6, q7, Ff, Fg, Fh, ie, ig, ih, ii, q8, ij, q9, ra, rb, rc, rd int32
	var re, e6, rf, Fi, rg, Fj, Fk, rh, ri, ik, e7, Fl, rj, Fm, Fn, rk int32
	var rl, rm, rn, ro, Fo, il, rp, Fp, Fq, Fr, e8, by, e9, Fs, Ft, Fu int32
	var rq, av, Fv, rr, Fw, rs, Fx, Fy, bz, rt, fa, ru, Fz, rv, rw, b7 int32
	var FA, FB, rx, ry, rz, rA, bA, rB, rC, FC, dv, FD, FE, FF, FG, FH int32
	var cE, rD, rE, im, cF, dw, rF, rG, rH, rI, rJ, rK, rL, rM, rN, FI int32
	var dx, rO, FJ, FK, FL, in, b8, rP, rQ, rR, FM, FN, rS, FO, FP, io int32
	var rT, rU, rV, rW, ip, rX, rY, rZ, r0, dy, b9, ca, a7, a8, a9, FQ int32
	var r1, FR, FS, iq, aK, aL, r2, X, Y, Z, aa, r3, r4, r5, r6, r7 int32
	var bB, cb, cc, ba, ir, r8, r9, sa, aV, aW, aX, aY, bb, bc, bd, be int32
	var bf, dz, dA, dB, dC, dD, dE, sb, sc, sd, se, is, cG, cH, cI, cJ int32
	var aw, k, n, o, l, p, q, r, s, t, u, v, w, x, y, z int32
	var A, fb, sf, sg, fc, sh, si, fd, sj, sk, fe, sl, sm, sn, so, sp int32
	var sq, sr, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, ss int32
	var st, fI, cd, fJ, cK, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, su int32
	var sv, sw, sx, sy, sz, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK int32
	var sL, sM, sN, sO, sP, sQ, sR int32
	var sS, FT, FU, sT, sU, fK int64
	var FV float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sX, s2, to, tv, tK, t9, uZ, u6, u9, vk, vo, vV, wA, xc, yT, zJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ak, AV, A2, A5, Bl, BS, Cz, CL, C9, DG, D5, Ey, EX, FA
	dF = 0
	sV = m.G0
	b = sV - 528
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dF
	it = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[0])))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[1])))
	if iu < 1 {
		goto aB
	}
	sW = *(*int32)(unsafe.Add(a, uint32(dG)+16))
	if sW != 16 {
		goto aB
	}
	iv = m.G1
	iw = iu + -1
	*(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[1]))) = iw
	cL = *(*int32)(unsafe.Add(a, uint32(iv+785300+iw<<2)+1872))
	sS = 0
	*(*int64)(unsafe.Add(a, uint32(cL)+8)) = sS
	*(*int64)(unsafe.Add(a, uint32(cL))) = sS
	sX = m.Env.PyObject_Init(m, cL, dG)
	a = m.M
	m.Env.PyObject_GC_Track(m, cL)
	a = m.M
	c = cL
do:
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fL
	iD = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < iD {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = iD + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	iE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < iE {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = iE + 1
dq:
	sZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(sZ)+20))
	if iF != 0 {
		goto dr
	}
	iG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = iG + 11310
	s0 = m.G15
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	s2 = m.Env.PyErr_Format(m, s1, iG+63452, b)
	a = m.M
	cH = c
	cI = 0
	cJ = 149
o:
	aw = 0
	k = aw
	n = aw
	o = cH
	l = cI
	p = cJ
	q = aw
	r = aw
	s = aw
	t = aw
	u = aw
	v = aw
	w = aw
	x = aw
	y = aw
	z = aw
	A = aw
a:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+516))
	if fb == 0 {
		goto w
	}
	sf = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < sf {
		goto w
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = sg
	if sg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
w:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if fc == 0 {
		goto x
	}
	sh = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < sh {
		goto x
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = si
	if si != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
x:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+508))
	if fd == 0 {
		goto y
	}
	sj = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < sj {
		goto y
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = sk
	if sk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
y:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if fe == 0 {
		goto z
	}
	sl = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < sl {
		goto z
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = sm
	if sm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	sn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < sn {
		goto A
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = so
	if so != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if l == 0 {
		goto B
	}
	sp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < sp {
		goto B
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = sq
	if sq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	sr = m.G1
	Fn1639(m, sr+15827, p, sr+787)
	a = m.M
	ff = n
	fg = 0
	fh = o
	fi = q
	fj = r
	fk = s
	fl = t
	fm = u
	fn = v
	fo = w
	fp = x
	fq = y
	fr = z
	fs = A
aC:
	if fi == 0 {
		fI = b
		cd = ff
		fJ = fg
		cK = fh
		ce = fj
		cf = fk
		cg = fl
		ch = fm
		ci = fn
		cj = fo
		ck = fp
		cl = fq
		cm = fr
		cn = fs
		goto C
	}
	ft = b
	fu = ff
	fv = fg
	fw = fh
	fx = fi
	fy = fj
	fz = fk
	fA = fl
	fB = fm
	fC = fn
	fD = fo
	fE = fp
	fF = fq
	fG = fr
	fH = fs
ds:
	ss = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < ss {
		fI = ft
		cd = fu
		fJ = fv
		cK = fw
		ce = fy
		cf = fz
		cg = fA
		ch = fB
		ci = fC
		cj = fD
		ck = fE
		cl = fF
		cm = fG
		cn = fH
		goto C
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = st
	if st != 0 {
		fI = ft
		cd = fu
		fJ = fv
		cK = fw
		ce = fy
		cf = fz
		cg = fA
		ch = fB
		ci = fC
		cj = fD
		ck = fE
		cl = fF
		cm = fG
		cn = fH
		goto C
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
	fI = ft
	cd = fu
	fJ = fv
	cK = fw
	ce = fy
	cf = fz
	cg = fA
	ch = fB
	ci = fC
	cj = fD
	ck = fE
	cl = fF
	cm = fG
	cn = fH
C:
	if ce == 0 {
		goto D
	}
	su = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < su {
		goto D
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = sv
	if sv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
D:
	if cn == 0 {
		goto E
	}
	sw = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < sw {
		goto E
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = sx
	if sx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
E:
	if cm == 0 {
		goto F
	}
	sy = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < sy {
		goto F
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = sz
	if sz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
F:
	if cl == 0 {
		goto G
	}
	sA = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < sA {
		goto G
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = sB
	if sB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
G:
	if ck == 0 {
		goto H
	}
	sC = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < sC {
		goto H
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = sD
	if sD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
H:
	if cj == 0 {
		goto I
	}
	sE = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < sE {
		goto I
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = sF
	if sF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
I:
	if ci == 0 {
		goto J
	}
	sG = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < sG {
		goto J
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = sH
	if sH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
J:
	if cd == 0 {
		goto K
	}
	sI = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < sI {
		goto K
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = sJ
	if sJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
K:
	if ch == 0 {
		goto L
	}
	sK = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < sK {
		goto L
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = sL
	if sL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
L:
	if cg == 0 {
		goto M
	}
	sM = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < sM {
		goto M
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = sN
	if sN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
M:
	if cf == 0 {
		goto N
	}
	sO = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < sO {
		goto N
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = sP
	if sP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
N:
	sQ = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < sQ {
		goto aD
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = sR
	if sR != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aD:
	m.G0 = fI + 528
	return fJ
aB:
	sY = *(*int32)(unsafe.Add(a, uint32(dG)+152))
	ix = m.T0[sY].(func(*base.Module, int32, int32) int32)(m, dG, 0)
	a = m.M
	if ix != 0 {
		c = ix
		goto do
	}
	iy = 0
	iz = 148
	iA = m.G5
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < iB {
		cH = iA
		cI = iy
		cJ = iz
		goto o
	}
	iC = m.G5
	*(*int32)(unsafe.Add(a, uint32(iC))) = iB + 1
	cH = iC
	cI = iy
	cJ = iz
	goto o
dr:
	s3 = m.G5
	if iF == s3 {
		goto dt
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	s4 = m.G36
	s5 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[2])))
	if iH != s4 {
		goto du
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if fM&1 == 0 {
		goto dv
	}
	iI = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iI {
		fQ = co
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = iI + 1
	fQ = co
aE:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fQ
	iP = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < iP {
		goto aF
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = iQ
	if iQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
aF:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dH
	tl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(tl)+20))
	if iR != 0 {
		goto dw
	}
	iS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = iS + 11310
	tm = m.G15
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = m.Env.PyErr_Format(m, tn, iS+63452, b+416)
	a = m.M
	cH = c
	cI = dH
	cJ = 151
	goto o
O:
	i2 = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[3])))
	fT = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[4])))
	tA = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, tz, fT, tA)
	a = m.M
	if cN == 0 {
		goto dx
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < i3 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = i3 + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cN
	cO = cN
dz:
	i6 = m.Env.PyObject_IsInstance(m, l1, cO)
	a = m.M
	if i6 == -1 {
		goto aG
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < i7 {
		goto aH
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = i8
	if i8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aH:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = i9
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i6 == i9 {
		goto dA
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ja {
		i = bD
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ja + 1
	tE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = tE
dB:
	jb = 0
	f = m.Env.PyList_New(m, jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = f
	if f != 0 {
		goto dC
	}
	aM = 0
	k = aM
	n = aM
	o = c
	l = jb
	p = 158
	q = h
	r = j
	s = aM
	t = aM
	u = aM
	v = aM
	w = aM
	x = aM
	y = aM
	z = aM
	A = i
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = bC
	if bC != 0 {
		fQ = bC
		goto aE
	}
	cH = c
	cI = 0
	cJ = 150
	goto o
dD:
	iN = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if iJ != 0 {
		goto dE
	}
	iO = iN
dF:
	tk = m.Env.PyLong_FromLong(m, iO+1)
	a = m.M
	bC = tk
	goto p
dt:
	te = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[5])))
	iL = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < iL {
		fO = fN
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = iL + 1
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[5])))
	fO = tg
dG:
	th = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[6])))
	iM = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < iM {
		h = fO
		j = fP
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = iM + 1
	ti = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[6])))
	h = fO
	j = tj
	goto O
du:
	tb = m.G35
	if iH != tb {
		goto dH
	}
	FV = *(*float64)(unsafe.Add(a, uint32(bg)+8))
	tc = m.Env.PyFloat_FromDouble(m, base.F64_add(FV, float64(1)))
	a = m.M
	bC = tc
	goto p
dv:
	iJ = fM & 2
	iK = int32(uint32(fM) >> 3)
	if iK == 1 {
		goto dD
	}
	if iK != 2 {
		goto dI
	}
	FT = int64(*(*uint32)(unsafe.Add(a, uint32(bg)+16)))
	FU = int64(*(*uint32)(unsafe.Add(a, uint32(bg)+12)))
	sT = FT<<30 | FU
	if iJ != 0 {
		goto dJ
	}
	sU = sT
dK:
	s6 = m.Env.PyLong_FromLongLong(m, sU+1)
	a = m.M
	bC = s6
	goto p
dI:
	s7 = m.G36
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+48))
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	ta = m.T0[s9].(func(*base.Module, int32, int32) int32)(m, bg, co)
	a = m.M
	bC = ta
	goto p
dJ:
	sU = 0 - sT
	goto dK
dH:
	td = m.Env.PyNumber_InPlaceAdd(m, bg, co)
	a = m.M
	bC = td
	goto p
dE:
	iO = 0 - iN
	goto dF
dw:
	tp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cp = Fn1790(m, iR, tp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cp
	iT = 151
	if cp == 0 {
		cH = c
		cI = dH
		cJ = iT
		goto o
	}
	tq = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[7])))
	cM = m.Env.PyNumber_Add(m, tr, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cM
	if cM == 0 {
		ar = 0
		k = ar
		n = ar
		o = c
		l = dH
		p = iT
		q = ar
		r = ar
		s = ar
		t = ar
		u = ar
		v = ar
		w = ar
		x = ar
		y = ar
		z = ar
		A = ar
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iU {
		goto aI
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iV
	if iV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aI:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dI
	ts = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(ts)+20))
	if iW != 0 {
		goto dL
	}
	iX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = iX + 11310
	tt = m.G15
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	tv = m.Env.PyErr_Format(m, tu, iX+63452, b+432)
	a = m.M
	iZ = 152
dM:
	ax = 0
	k = ax
	n = ax
	o = c
	l = dI
	p = iZ
	q = cM
	r = ax
	s = ax
	t = ax
	u = ax
	v = ax
	w = ax
	x = ax
	y = ax
	z = ax
	A = ax
	goto a
dN:
	tx = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[8])))
	fS = m.Env.PyNumber_Add(m, ty, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = fS
	if fS != 0 {
		goto dO
	}
	ay = 0
	k = ay
	n = ay
	o = c
	l = dI
	p = iY
	q = cM
	r = ay
	s = ay
	t = ay
	u = ay
	v = ay
	w = ay
	x = ay
	y = ay
	z = ay
	A = ay
	goto a
dL:
	tw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cq = Fn1790(m, iW, tw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cq
	iY = 152
	if cq != 0 {
		goto dN
	}
	iZ = iY
	goto dM
dO:
	i0 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < i0 {
		goto aJ
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = i1
	if i1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	h = cM
	j = fS
	goto O
P:
	cG = 0
	k = ji
	n = cG
	o = c
	l = cG
	p = jj
	q = h
	r = j
	s = cG
	t = cG
	u = cG
	v = cG
	w = fV
	x = is
	y = cP
	z = f
	A = i
	goto a
aK:
	se = 0
	k = se
	n = sb
	o = c
	l = sc
	p = sd
	q = h
	r = j
	s = se
	t = K
	u = g
	v = D
	w = e
	x = B
	y = d
	z = f
	A = i
	goto a
q:
	k = dz
	n = U
	o = c
	l = dA
	p = dB
	q = h
	r = j
	s = dC
	t = K
	u = dD
	v = D
	w = e
	x = B
	y = dE
	z = f
	A = i
	goto a
f:
	dz = bb
	dA = bc
	dB = bd
	dC = 0
	dD = be
	dE = bf
	goto q
aL:
	bb = g4
	bc = 0
	bd = 172
	be = g
	bf = d
	goto f
d:
	bb = 0
	bc = aV
	bd = aW
	be = aX
	bf = aY
	goto f
aM:
	dz = r8
	dA = r9
	dB = sa
	dC = 0
	dD = bT
	dE = d
	goto q
Q:
	r8 = 0
	r9 = g7
	sa = ir
	goto aM
i:
	ba = 0
	ff = ba
	fg = cb
	fh = c
	fi = h
	fj = j
	fk = cc
	fl = ba
	fm = ba
	fn = ba
	fo = ba
	fp = ba
	fq = ba
	fr = ba
	fs = ba
	goto aC
aN:
	bB = 0
	k = r3
	n = bB
	o = c
	l = r4
	p = r5
	q = h
	r = j
	s = r6
	t = r7
	u = bB
	v = bB
	w = bB
	x = bB
	y = bB
	z = bB
	A = bB
	goto a
b:
	r3 = X
	r4 = Y
	r5 = Z
	r6 = aa
	r7 = 0
	goto aN
c:
	r2 = 0
	X = r2
	Y = r2
	Z = aK
	aa = aL
	goto b
dP:
	*(*int32)(unsafe.Add(a, uint32(dy)+16)) = ip
	FQ = m.G30
	r1 = *(*int32)(unsafe.Add(a, uint32(FQ)))
	if 1073741823 < r1 {
		goto dQ
	}
	FR = m.G30
	*(*int32)(unsafe.Add(a, uint32(FR))) = r1 + 1
dQ:
	FS = m.G30
	*(*int32)(unsafe.Add(a, uint32(dy)+20)) = FS
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = iq
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = iq
	cb = dy
	cc = iq
	goto i
g:
	X = a7
	Y = a8
	Z = a9
	aa = 0
	goto b
j:
	a7 = 0
	a8 = b9
	a9 = ca
	goto g
dA:
	p1 = *(*int32)(unsafe.Add(a, uint32(bD)+84))
	if p1&33554432 == 0 {
		goto dR
	}
	CA = m.G31
	if l1 == CA {
		goto aO
	}
	CB = m.G30
	if l1 == CB {
		goto aO
	}
	CC = m.G5
	if l1 != CC {
		goto dS
	}
aO:
	CD = m.G31
	rn = base.B2i32(l1 == CD)
dT:
	if rn != 0 {
		goto dU
	}
	ro = 0
	Fo = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[9])))
	rp = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < rp {
		cb = il
		cc = ro
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(il))) = rp + 1
	Fp = m.G1
	Fq = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[9])))
	cb = Fq
	cc = ro
	goto i
dC:
	jc = 0
	cP = m.Env.PyList_New(m, jc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cP
	if cP != 0 {
		goto dV
	}
	aZ = 0
	k = aZ
	n = aZ
	o = c
	l = jc
	p = 159
	q = h
	r = j
	s = aZ
	t = aZ
	u = aZ
	v = aZ
	w = aZ
	x = aZ
	y = aZ
	z = f
	A = i
	goto a
aG:
	b9 = 0
	ca = 156
	goto j
dx:
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 == 0 {
		goto aP
	}
	tB = m.G11
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	tD = m.Env.PyErr_GivenExceptionMatches(m, i4, tC)
	a = m.M
	if tD != 0 {
		goto dW
	}
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = i5
	b9 = i5
	ca = 156
	goto j
aP:
	fU = Fn1646(m, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = fU
	if fU == 0 {
		goto aG
	}
	cO = fU
	goto dz
dW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	tF = m.G31
	jd = *(*int32)(unsafe.Add(a, uint32(tF)))
	if 1073741823 < jd {
		goto dX
	}
	tG = m.G31
	*(*int32)(unsafe.Add(a, uint32(tG))) = jd + 1
dX:
	tH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(tH)+12))
	if dJ == 0 {
		je = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = je + 24189
		tI = m.G15
		tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
		tK = m.Env.PyErr_Format(m, tJ, je+63452, b+112)
		a = m.M
		tL = m.G31
		bh = 0
		k = bh
		n = bh
		o = c
		l = bh
		p = 161
		q = h
		r = j
		s = bh
		t = bh
		u = bh
		v = bh
		w = bh
		x = tL
		y = cP
		z = f
		A = i
		goto a
	}
	jf = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < jf {
		fV = dJ
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = jf + 1
	tM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+12))
	fV = tN
dY:
	tO = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[10])))
	tP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(tP)+72))
	if jh == 0 {
		goto dZ
	}
	tQ = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, l1, jg)
	a = m.M
	aG = tQ
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = aG
	tS = m.G31
	ji = 0
	jj = 162
	if aG == ji {
		is = tS
		goto P
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	tT = m.G20
	if jk == tT {
		goto d1
	}
	tU = m.G21
	if jk != tU {
		goto d2
	}
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = aG
	jl = 0
	jm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jm {
		dM = jl
		cQ = jl
		goto R
	}
	jn = jm + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jn
	jo = 0
	fX = jn
	dK = jo
	dL = jo
d3:
	if 1073741823 < fX {
		dM = dK
		cQ = dL
		goto R
	}
	jq = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jq
	if jq != 0 {
		dM = dK
		cQ = dL
		goto R
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	dM = dK
	cQ = dL
R:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cR
	tZ = m.G31
	E = cR
	K = cR
	g = cR
	F = cR
	B = tZ
	d = cP
	e = fV
	S = dM
e:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if cQ != 0 {
		goto d4
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	t1 = m.G20
	jr = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if t0 != t1 {
		goto d5
	}
	if jr <= S {
		goto s
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(t2+S<<2)))
	js = *(*int32)(unsafe.Add(a, uint32(fY)))
	if js < 1073741824 {
		f0 = fY
		ju = js
		goto aQ
	}
	dN = fY
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dN
	D = dN
	aJ = S + 1
d6:
	if F == 0 {
		goto S
	}
	mH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mH {
		goto S
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = mI
	if mI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	c8 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	yl = *(*int32)(unsafe.Add(a, uint32(c8)+92))
	gW = yl
d7:
	bP = *(*int32)(unsafe.Add(a, uint32(gW)))
	if bP == 0 {
		goto d8
	}
	ym = m.G5
	if bP != ym {
		goto d9
	}
d8:
	mJ = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	if mJ != 0 {
		gW = mJ
		goto d7
	}
	gX = 0
	bQ = gX
	bR = gX
	bS = gX
ea:
	yo = *(*int32)(unsafe.Add(a, uint32(D)+4))
	yp = int32(*(*uint8)(unsafe.Add(a, uint32(yo)+87)))
	if yp&16 == 0 {
		goto aS
	}
	yq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mM = *(*int32)(unsafe.Add(a, uint32(yq)+72))
	if mM == 0 {
		goto aS
	}
	yr = m.T0[mM].(func(*base.Module, int32, int32) int32)(m, l1, D)
	a = m.M
	U = yr
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = U
	if U != 0 {
		goto ec
	}
	gZ = 0
	Fn1613(m, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gZ
	yt = m.G4
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	yv = Fn1791(m, c8, yu)
	a = m.M
	if yv == gZ {
		goto ed
	}
	mN = m.G1
	Fn1639(m, mN+15827, 164, mN+787)
	a = m.M
	Fn1792(m, c8, b+516, b+508, b+504)
	a = m.M
	yw = m.G31
	mO = *(*int32)(unsafe.Add(a, uint32(yw)))
	if 1073741823 < mO {
		goto ee
	}
	yx = m.G31
	*(*int32)(unsafe.Add(a, uint32(yx))) = mO + 1
ee:
	mP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mP {
		goto aT
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mQ
	if mQ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aT:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+516))
	mR = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < mR {
		goto aU
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = mS
	if mS != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	mT = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < mT {
		goto aV
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = mU
	if mU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
aV:
	mV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = mV
	yy = *(*int32)(unsafe.Add(a, uint32(b)+504))
	Fn1613(m, yy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = mV
	Fn1793(m, c8, bQ, bR, bS)
	a = m.M
	yz = m.G31
	F = D
	e = yz
	S = aJ
	goto e
dZ:
	tR = m.Env.PyObject_GetAttr(m, l1, jg)
	a = m.M
	aG = tR
	goto d0
d2:
	fW = m.Env.PyObject_GetIter(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fW
	tV = m.G31
	if fW == 0 {
		is = tV
		goto P
	}
	tW = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(tW)+112))
	tX = m.G31
	if jp == 0 {
		is = tX
		goto P
	}
	tY = *(*int32)(unsafe.Add(a, uint32(aG)))
	fX = tY
	dK = -1
	dL = jp
	goto d3
h:
	mG = 0
	k = mG
	n = bp
	o = c
	l = bq
	p = br
	q = h
	r = j
	s = mG
	t = bs
	u = g
	v = bt
	w = e
	x = bu
	y = d
	z = f
	A = i
	goto a
m:
	bp = cv
	bq = 0
	br = cw
	bs = cx
	bt = cy
	bu = cz
	goto h
s:
	jw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jw {
		goto aW
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jx
	if jx != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aW:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = jy
	t6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(t6)+16))
	if cr != 0 {
		goto ef
	}
	jz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = jz + 23044
	t7 = m.G15
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	t9 = m.Env.PyErr_Format(m, t8, jz+63452, b+272)
	a = m.M
	bp = E
	bq = jy
	br = 195
	bs = K
	bt = F
	bu = B
	goto h
d4:
	f1 = m.T0[cQ].(func(*base.Module, int32) int32)(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = f1
	if f1 != 0 {
		D = f1
		aJ = S
		goto d6
	}
	jv = m.Env.PyErr_Occurred(m)
	a = m.M
	if jv == 0 {
		goto s
	}
	t3 = m.G22
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	t5 = Fn1661(m, jv, t4)
	a = m.M
	if t5 == 0 {
		cv = E
		cw = jj
		cx = K
		cy = F
		cz = B
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
aQ:
	*(*int32)(unsafe.Add(a, uint32(f0))) = ju + 1
	dN = f0
	goto aR
d5:
	if jr <= S {
		goto s
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bi+S<<2+16)))
	jt = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < jt {
		dN = fZ
		goto aR
	}
	f0 = fZ
	ju = jt
	goto aQ
ef:
	ua = m.G31
	if cr == ua {
		goto aX
	}
	ub = m.G30
	if cr == ub {
		goto aX
	}
	uc = m.G5
	if cr != uc {
		goto eg
	}
aX:
	ud = m.G31
	jC = base.B2i32(cr == ud)
eh:
	if jC == 0 {
		G = E
		H = K
		I = F
		C = B
		goto T
	}
	ue = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[11])))
	uf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(uf)+72))
	if jE == 0 {
		goto ei
	}
	ug = m.T0[jE].(func(*base.Module, int32, int32) int32)(m, l1, jD)
	a = m.M
	aH = ug
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = aH
	jF = 195
	if aH == 0 {
		cv = E
		cw = jF
		cx = K
		cy = F
		cz = B
		goto m
	}
	ui = m.G31
	if aH == ui {
		goto aY
	}
	uj = m.G30
	if aH == uj {
		goto aY
	}
	uk = m.G5
	if aH != uk {
		goto ek
	}
aY:
	ul = m.G31
	jH = base.B2i32(aH == ul)
el:
	jI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jI {
		goto aZ
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jJ
	if jJ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aZ:
	jK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = jK
	if jH == jK {
		G = E
		H = K
		I = F
		C = B
		goto T
	}
	um = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[11])))
	un = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(un)+72))
	if jM == 0 {
		goto em
	}
	uo = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, l1, jL)
	a = m.M
	az = uo
en:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = az
	f2 = 0
	f3 = 196
	if az == f2 {
		goto a0
	}
	jN = *(*int32)(unsafe.Add(a, uint32(az)+4))
	uq = m.G20
	if jN == uq {
		goto eo
	}
	ur = m.G21
	if jN != ur {
		goto ep
	}
eo:
	jO = *(*int32)(unsafe.Add(a, uint32(az)))
	if jO <= 1073741823 {
		goto eq
	}
	dS = 0
	O = az
	cS = 0
U:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	jT = E
	jU = dS
	a0 = K
	jV = F
	Q = B
er:
	bj = jT
	bk = jU
	bl = jV
a1:
	if cS != 0 {
		goto es
	}
	uu = *(*int32)(unsafe.Add(a, uint32(O)+4))
	uv = m.G20
	jW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uu != uv {
		goto et
	}
	if jW <= bk {
		goto t
	}
	uw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(uw+bk<<2)))
	jX = *(*int32)(unsafe.Add(a, uint32(f5)))
	if jX < 1073741824 {
		jZ = jX
		f7 = f5
		goto a2
	}
	dT = f5
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dT
	dU = bk + 1
	J = dT
eu:
	if bl == 0 {
		goto V
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < j4 {
		goto V
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = j5
	if j5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	cT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	uA = *(*int32)(unsafe.Add(a, uint32(cT)+92))
	f9 = uA
ev:
	bE = *(*int32)(unsafe.Add(a, uint32(f9)))
	if bE == 0 {
		goto ew
	}
	uB = m.G5
	if bE != uB {
		goto ex
	}
ew:
	j6 = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	if j6 != 0 {
		f9 = j6
		goto ev
	}
	ga = 0
	bF = ga
	bG = ga
	bH = ga
ey:
	uD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(uD)+87)))
	if uE&16 == 0 {
		goto a4
	}
	uF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(uF)+72))
	if j9 == 0 {
		goto a4
	}
	uG = m.T0[j9].(func(*base.Module, int32, int32) int32)(m, l1, J)
	a = m.M
	a1 = uG
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = a1
	if a1 != 0 {
		goto eA
	}
	uI = *(*int32)(unsafe.Add(a, uint32(b)+508))
	Fn1613(m, uI)
	a = m.M
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cs
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+504))
	Fn1613(m, uJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cs
	uK = *(*int32)(unsafe.Add(a, uint32(b)+516))
	Fn1613(m, uK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cs
	Fn1613(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cs
	uL = m.G4
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	uN = Fn1791(m, cT, uM)
	a = m.M
	if uN == cs {
		goto eB
	}
	ka = m.G1
	Fn1639(m, ka+15827, 198, ka+787)
	a = m.M
	Fn1792(m, cT, b+512, b+504, b+508)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(b)+512))
	kb = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < kb {
		goto a5
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = kc
	if kc != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(b)+504))
	kd = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < kd {
		goto a6
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = ke
	if ke != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
a6:
	kf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = kf
	uO = *(*int32)(unsafe.Add(a, uint32(b)+508))
	Fn1613(m, uO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = kf
	Fn1793(m, cT, bF, bG, bH)
	a = m.M
	bk = dU
	bl = J
	goto a1
eg:
	jA = 0
	jB = m.Env.PyObject_IsTrue(m, cr)
	a = m.M
	if jA <= jB {
		jC = jB
		goto eh
	}
	bp = E
	bq = jA
	br = 195
	bs = K
	bt = F
	bu = B
	goto h
a0:
	mF = 0
	k = f2
	n = E
	o = c
	l = mF
	p = f3
	q = h
	r = j
	s = mF
	t = K
	u = g
	v = F
	w = e
	x = B
	y = d
	z = f
	A = i
	goto a
a7:
	k = mC
	n = mD
	o = c
	l = O
	p = mE
	q = h
	r = j
	s = 0
	t = a0
	u = g
	v = J
	w = e
	x = Q
	y = d
	z = f
	A = i
	goto a
W:
	k = gT
	n = a1
	o = c
	l = O
	p = gU
	q = h
	r = j
	s = gV
	t = a0
	u = g
	v = J
	w = e
	x = Q
	y = d
	z = f
	A = i
	goto a
X:
	gT = 0
	gU = 203
	gV = ct
	goto W
r:
	gT = c7
	gU = 203
	gV = 0
	goto W
k:
	k = 0
	n = R
	o = c
	l = O
	p = 205
	q = h
	r = j
	s = ct
	t = aB
	u = g
	v = J
	w = e
	x = bm
	y = d
	z = f
	A = i
	goto a
T:
	wx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(wx)+28))
	if d8 != 0 {
		goto eC
	}
	lB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = lB + 15973
	wy = m.G15
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	wA = m.Env.PyErr_Format(m, wz, lB+63452, b+288)
	a = m.M
	bp = G
	bq = 0
	br = 206
	bs = H
	bt = I
	bu = C
	goto h
ei:
	uh = m.Env.PyObject_GetAttr(m, l1, jD)
	a = m.M
	aH = uh
	goto ej
ek:
	jG = m.Env.PyObject_IsTrue(m, aH)
	a = m.M
	if 0 <= jG {
		jH = jG
		goto el
	}
	bp = E
	bq = 0
	br = jF
	bs = K
	bt = F
	bu = B
	goto h
em:
	up = m.Env.PyObject_GetAttr(m, l1, jL)
	a = m.M
	az = up
	goto en
a8:
	if 1073741823 < f4 {
		dS = dP
		O = dQ
		cS = dR
		goto U
	}
	jS = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jS
	if jS != 0 {
		dS = dP
		O = dQ
		cS = dR
		goto U
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	dS = dP
	O = dQ
	cS = dR
	goto U
ep:
	dO = m.Env.PyObject_GetIter(m, az)
	a = m.M
	if dO == 0 {
		goto a0
	}
	us = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(us)+112))
	if jR != 0 {
		goto eD
	}
	k = f2
	n = E
	o = c
	l = dO
	p = f3
	q = h
	r = j
	s = 0
	t = K
	u = g
	v = F
	w = e
	x = B
	y = d
	z = f
	A = i
	goto a
eq:
	jP = jO + 1
	*(*int32)(unsafe.Add(a, uint32(az))) = jP
	jQ = 0
	f4 = jP
	dP = jQ
	dQ = az
	dR = jQ
	goto a8
eD:
	ut = *(*int32)(unsafe.Add(a, uint32(az)))
	f4 = ut
	dP = -1
	dQ = dO
	dR = jR
	goto a8
a9:
	if k1 != 0 {
		goto eE
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if k2 < 1073741824 {
		k4 = k2
		gm = Q
		goto ba
	}
	bm = Q
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bm
	k5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < k5 {
		goto bc
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = k6
	if k6 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	vl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(vl)+28))
	if dZ != 0 {
		goto eF
	}
	k7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = k7 + 15973
	vm = m.G15
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	vo = m.Env.PyErr_Format(m, vn, k7+63452, b+336)
	a = m.M
	goto k
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = kN
	kZ = m.G1
	if cu != 0 {
		goto eH
	}
	k0 = 24710
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = kZ + k0
	vi = m.G25
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	vk = m.Env.PyErr_Format(m, vj, kZ+49421, b+400)
	a = m.M
	c7 = gl
	goto r
eB:
	Fn1793(m, cT, bF, bG, bH)
	a = m.M
	mC = 0
	mD = bj
	mE = 198
	goto a7
eJ:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = bI
	kt = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kt {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = kt + 1
eK:
	uW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(uW)+8))
	if ku != 0 {
		goto eL
	}
	kv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = kv + 15865
	uX = m.G15
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	uZ = m.Env.PyErr_Format(m, uY, kv+63452, b+320)
	a = m.M
	c7 = 0
	goto r
t:
	j2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < j2 {
		goto bd
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = j3
	if j3 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bd:
	G = bj
	H = a0
	I = bl
	C = Q
	goto T
es:
	f8 = m.T0[cS].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = f8
	if f8 != 0 {
		dU = bk
		J = f8
		goto eu
	}
	j0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j0 == 0 {
		goto t
	}
	ux = m.G22
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	uz = Fn1661(m, j0, uy)
	a = m.M
	if uz != 0 {
		goto eM
	}
	j1 = 0
	k = j1
	n = bj
	o = c
	l = O
	p = f3
	q = h
	r = j
	s = j1
	t = a0
	u = g
	v = bl
	w = e
	x = Q
	y = d
	z = f
	A = i
	goto a
a2:
	*(*int32)(unsafe.Add(a, uint32(f7))) = jZ + 1
	dT = f7
	goto a3
et:
	if jW <= bk {
		goto t
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(O+16+bk<<2)))
	jY = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < jY {
		dT = f6
		goto a3
	}
	jZ = jY
	f7 = f6
	goto a2
eM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
ex:
	j7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < j7 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = j7 + 1
eN:
	gb = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < j8 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = j8 + 1
eO:
	uC = m.Env.PyException_GetTraceback(m, bE)
	a = m.M
	bF = gb
	bG = bE
	bH = uC
	goto ey
a4:
	uH = m.Env.PyObject_GetAttr(m, l1, J)
	a = m.M
	a1 = uH
	goto ez
eA:
	if bj == 0 {
		goto Y
	}
	kg = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < kg {
		goto Y
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = kh
	if kh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
Y:
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ki
	if bF == ki {
		goto Z
	}
	kj = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < kj {
		goto Z
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = kk
	if kk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
Z:
	if bG == 0 {
		goto aa
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < kl {
		goto aa
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = km
	if km != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aa:
	if bH == 0 {
		goto ab
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < kn {
		goto ab
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ko
	if ko != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ab:
	uP = m.G5
	if a1 != uP {
		goto eP
	}
	uQ = m.Env.PyObject_GetOptionalAttr(m, i, J, b+436)
	a = m.M
	if uQ != 0 {
		goto eQ
	}
	uR = m.G61
	ge = *(*int32)(unsafe.Add(a, uint32(uR)))
	if 1073741823 < ge {
		kq = ge
		goto eR
	}
	uS = m.G61
	kp = ge + 1
	*(*int32)(unsafe.Add(a, uint32(uS))) = kp
	kq = kp
eR:
	uT = m.G61
	dW = uT
	gf = kq
eS:
	if 1073741823 < gf {
		goto be
	}
	kr = gf + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = kr
	if kr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	ks = m.G5
	if dW == ks {
		bj = ks
		bk = dU
		bl = J
		goto a1
	}
eP:
	goto eJ
eQ:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dV
	uU = m.G5
	if dV == 0 {
		mC = 0
		mD = uU
		mE = 201
		goto a7
	}
	uV = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = dV
	gf = uV
	goto eS
eL:
	T = Fn1789(m, ku, a1, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = T
	ct = 0
	if T == ct {
		goto X
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kw {
		goto bf
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = kx
	if kx != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	ky = *(*int32)(unsafe.Add(a, uint32(T)+4))
	u0 = m.G21
	if ky == u0 {
		goto eT
	}
	u1 = m.G20
	if ky != u1 {
		goto eU
	}
	kz = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if kz != 2 {
		cU = kz
		goto bg
	}
	kA = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < kB {
		kC = kA
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = kB + 1
	u2 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	kC = u2
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(kC)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < kD {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = kD + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dY
	gh = dX
	gi = dY
bh:
	kJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kJ {
		goto bi
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kK
	if kK != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	R = gh
	aB = gi
ac:
	kS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kS {
		goto bj
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kT
	if kT != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bj:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = kU
	if a0 == kU {
		goto ad
	}
	kV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kV {
		goto ad
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kW
	if kW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	ve = m.G31
	if Q == ve {
		goto bk
	}
	vf = m.G30
	if Q == vf {
		goto bk
	}
	vg = m.G5
	if Q != vg {
		goto eX
	}
bk:
	vh = m.G31
	k1 = base.B2i32(Q == vh)
	goto a9
eU:
	aA = m.Env.PyObject_GetIter(m, T)
	a = m.M
	if aA == 0 {
		goto X
	}
	kL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kL {
		goto bl
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kM
	if kM != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bl:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gj
	va = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(va)+112))
	cu = m.T0[gk].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cu
	if cu == gj {
		kN = gj
		goto eY
	}
	cX = m.T0[gk].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cX
	if cX != 0 {
		goto eZ
	}
	kN = 1
eY:
	kO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kO {
		goto bm
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kP
	if kP != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bm:
	gl = 0
	vb = Fn1762(m)
	a = m.M
	if vb == gl {
		goto eG
	}
	c7 = gl
	goto r
e0:
	cV = *(*int32)(unsafe.Add(a, uint32(T)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cV
	kH = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kH {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = kH + 1
e1:
	cW = *(*int32)(unsafe.Add(a, uint32(T)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cW
	kI = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kI {
		gh = cV
		gi = cW
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = kI + 1
	gh = cV
	gi = cW
	goto bh
bg:
	if cU < 3 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 2
	u3 = m.G1
	u4 = m.G25
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	u6 = m.Env.PyErr_Format(m, u5, u3+98363, b+368)
	a = m.M
	goto X
eT:
	kE = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if kE == 2 {
		goto e0
	}
	cU = kE
	goto bg
e2:
	gg = 0
	if cU < gg {
		c7 = gg
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cU
	kF = m.G1
	if cU != 0 {
		goto e3
	}
	kG = 24710
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = kF + kG
	u7 = m.G25
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	u9 = m.Env.PyErr_Format(m, u8, kF+49421, b+384)
	a = m.M
	c7 = gg
	goto r
e3:
	kG = 98896
	goto e4
eZ:
	vc = m.T0[gk].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	vd = Fn1761(m, vc)
	a = m.M
	if !(0 <= vd) {
		gT = aA
		gU = 203
		gV = 0
		goto W
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kQ {
		R = cu
		aB = cX
		goto ac
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kR
	if kR != 0 {
		R = cu
		aB = cX
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	R = cu
	aB = cX
	goto ac
eX:
	kX = 0
	kY = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if kX <= kY {
		k1 = kY
		goto a9
	}
	k = kX
	n = R
	o = c
	l = O
	p = 204
	q = h
	r = j
	s = 0
	t = aB
	u = g
	v = J
	w = e
	x = Q
	y = d
	z = f
	A = i
	goto a
eH:
	k0 = 98896
	goto eI
ba:
	*(*int32)(unsafe.Add(a, uint32(gm))) = k4 + 1
	bm = gm
	goto bb
eE:
	k3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < k3 {
		bm = aB
		goto bb
	}
	k4 = k3
	gm = aB
	goto ba
eF:
	vp = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[12])))
	vq = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(vq)+72))
	if k9 == 0 {
		goto e5
	}
	vr = m.T0[k9].(func(*base.Module, int32, int32) int32)(m, dZ, k8)
	a = m.M
	ab = vr
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ab
	if ab == 0 {
		goto k
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	vt = m.G17
	if gn != vt {
		goto e7
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gp {
		lb = gp
		goto e8
	}
	la = gp + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = la
	lb = la
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ab
	bJ = ab
	gq = lb
e9:
	if 1073741823 < gq {
		goto bn
	}
	lc = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lc
	if lc != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	gr = *(*int32)(unsafe.Add(a, uint32(J)+4))
	vG = m.G17
	if gr != vG {
		goto fa
	}
	ld = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ld {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ld + 1
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = J
	bK = J
fc:
	vS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(vS)+28))
	if d0 != 0 {
		goto fd
	}
	le = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = le + 15973
	vT = m.G15
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	vV = m.Env.PyErr_Format(m, vU, le+63452, b+352)
	a = m.M
	goto k
e5:
	vs = m.Env.PyObject_GetAttr(m, dZ, k8)
	a = m.M
	ab = vs
	goto e6
e7:
	vu = m.G36
	if gn != vu {
		goto fe
	}
	vv = m.G36
	vw = *(*int32)(unsafe.Add(a, uint32(vv)+44))
	vx = m.T0[vw].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	cY = vx
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cY
	if cY == 0 {
		goto k
	}
	vF = *(*int32)(unsafe.Add(a, uint32(ab)))
	bJ = cY
	gq = vF
	goto e9
fe:
	vy = m.G35
	if gn == vy {
		vz = m.G35
		vA = *(*int32)(unsafe.Add(a, uint32(vz)+44))
		vB = m.T0[vA].(func(*base.Module, int32) int32)(m, ab)
		a = m.M
		cY = vB
		goto bo
	}
	vC = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[13])))
	vE = m.Env.PyObject_Format(m, ab, vD)
	a = m.M
	cY = vE
	goto bo
fa:
	vH = m.G36
	if gr != vH {
		goto ff
	}
	vI = m.G36
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)+44))
	vK = m.T0[vJ].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	cZ = vK
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cZ
	if cZ == 0 {
		goto k
	}
	bK = cZ
	goto fc
ff:
	vL = m.G35
	if gr == vL {
		vM = m.G35
		vN = *(*int32)(unsafe.Add(a, uint32(vM)+44))
		vO = m.T0[vN].(func(*base.Module, int32) int32)(m, J)
		a = m.M
		cZ = vO
		goto bp
	}
	vP = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[13])))
	vR = m.Env.PyObject_Format(m, J, vQ)
	a = m.M
	cZ = vR
	goto bp
fd:
	vW = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[14])))
	vX = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(vX)+72))
	if lg == 0 {
		goto fg
	}
	vY = m.T0[lg].(func(*base.Module, int32, int32) int32)(m, d0, lf)
	a = m.M
	ac = vY
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ac
	if ac == 0 {
		goto k
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	v0 = m.G17
	if gs != v0 {
		goto fi
	}
	lh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if lh <= 1073741823 {
		goto fj
	}
	aI = ac
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	gu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	wd = m.G17
	if gu != wd {
		goto fk
	}
	lk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < lk {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = lk + 1
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = R
	bL = R
fm:
	wp = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = wq
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bJ
	ll = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = bK
	lm = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = aI
	wr = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	ws = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	wt = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	wu = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	d3 = 25
	d4 = 31
	d5 = 2
	d6 = 7
	ln = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	lo = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	a2 = Fn1794(m, b+448, 5, wr+ws+wt+wu+1, lm<<(uint(d3)%32)>>(uint(d4)%32)+int32(uint32(lm)>>(uint(d5)%32))&d6|(ll<<(uint(d3)%32)>>(uint(d4)%32)+int32(uint32(ll)>>(uint(d5)%32))&d6)|(ln<<(uint(d3)%32)>>(uint(d4)%32)+int32(uint32(ln)>>(uint(d5)%32))&d6)|(lo<<(uint(d3)%32)>>(uint(d4)%32)+int32(uint32(lo)>>(uint(d5)%32))&d6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = a2
	if a2 != 0 {
		goto fn
	}
	k = aI
	n = R
	o = c
	l = O
	p = 205
	q = h
	r = j
	s = ct
	t = aB
	u = g
	v = J
	w = e
	x = bm
	y = d
	z = f
	A = i
	goto a
fg:
	vZ = m.Env.PyObject_GetAttr(m, d0, lf)
	a = m.M
	ac = vZ
	goto fh
bq:
	if 1073741823 < gt {
		aI = d2
		goto ae
	}
	lj = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = lj
	if lj != 0 {
		aI = d2
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	aI = d2
	goto ae
fi:
	v1 = m.G36
	if gs != v1 {
		goto fo
	}
	v2 = m.G36
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)+44))
	v4 = m.T0[v3].(func(*base.Module, int32) int32)(m, ac)
	a = m.M
	d1 = v4
br:
	if d1 == 0 {
		goto k
	}
	wc = *(*int32)(unsafe.Add(a, uint32(ac)))
	d2 = d1
	gt = wc
	goto bq
fj:
	li = lh + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = li
	d2 = ac
	gt = li
	goto bq
fo:
	v5 = m.G35
	if gs == v5 {
		v6 = m.G35
		v7 = *(*int32)(unsafe.Add(a, uint32(v6)+44))
		v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, ac)
		a = m.M
		d1 = v8
		goto br
	}
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[13])))
	wb = m.Env.PyObject_Format(m, ac, wa)
	a = m.M
	d1 = wb
	goto br
fk:
	we = m.G36
	if gu != we {
		goto fp
	}
	wf = m.G36
	wg = *(*int32)(unsafe.Add(a, uint32(wf)+44))
	wh = m.T0[wg].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	c0 = wh
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = c0
	if c0 != 0 {
		bL = c0
		goto fm
	}
	k = aI
	n = R
	o = c
	l = O
	p = 205
	q = h
	r = j
	s = ct
	t = aB
	u = g
	v = J
	w = e
	x = bm
	y = d
	z = f
	A = i
	goto a
fp:
	wi = m.G35
	if gu == wi {
		wj = m.G35
		wk = *(*int32)(unsafe.Add(a, uint32(wj)+44))
		wl = m.T0[wk].(func(*base.Module, int32) int32)(m, R)
		a = m.M
		c0 = wl
		goto bs
	}
	wm = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[13])))
	wo = m.Env.PyObject_Format(m, R, wn)
	a = m.M
	c0 = wo
	goto bs
fn:
	lp = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < lp {
		goto bt
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = lq
	if lq != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	lr = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < lr {
		goto bu
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ls
	if ls != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	lt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lt {
		goto bv
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lu
	if lu != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bv:
	lv = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < lv {
		goto bw
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = lw
	if lw != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	lx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if lx <= d7 {
		goto bx
	}
	if d7 <= lx>>1 {
		goto bx
	}
	ly = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ly {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ly + 1
fq:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d7 + 1
	wv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(wv+d7<<2))) = a2
fr:
	lz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lz {
		goto by
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lA
	if lA != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	jT = R
	jU = dU
	a0 = aB
	jV = J
	Q = bm
	goto er
bx:
	ww = m.Env.PyList_Append(m, f, a2)
	a = m.M
	if ww != -1 {
		goto fr
	}
	k = 0
	n = R
	o = c
	l = O
	p = 205
	q = h
	r = j
	s = ct
	t = aB
	u = g
	v = J
	w = e
	x = bm
	y = d
	z = f
	A = i
	goto a
eC:
	wB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[16])))
	wC = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(wC)+72))
	if lD == 0 {
		goto fs
	}
	wD = m.T0[lD].(func(*base.Module, int32, int32) int32)(m, d8, lC)
	a = m.M
	ad = wD
ft:
	bn = 206
	if ad == 0 {
		cv = G
		cw = bn
		cx = H
		cy = I
		cz = C
		goto m
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	wF = m.G17
	if gv != wF {
		goto fu
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gw {
		lF = gw
		goto fv
	}
	lE = gw + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lE
	lF = lE
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ad
	gx = lF
	bM = ad
fw:
	if 1073741823 < gx {
		goto bz
	}
	lG = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lG
	if lG != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bz:
	wS = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[17])))
	wT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(wT)+72))
	if lI == 0 {
		goto fx
	}
	wU = m.T0[lI].(func(*base.Module, int32, int32) int32)(m, i, lH)
	a = m.M
	ae = wU
fy:
	if ae == 0 {
		cv = G
		cw = bn
		cx = H
		cy = I
		cz = C
		goto m
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	wW = m.G17
	if gy != wW {
		goto fz
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gz {
		lK = gz
		goto fA
	}
	lJ = gz + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = lJ
	lK = lJ
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ae
	gA = lK
	d9 = ae
fB:
	if 1073741823 < gA {
		goto bA
	}
	lL = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = lL
	if lL != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bA:
	w9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(w9)+28))
	if ea != 0 {
		goto fC
	}
	lM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = lM + 15973
	xa = m.G15
	xb = *(*int32)(unsafe.Add(a, uint32(xa)))
	xc = m.Env.PyErr_Format(m, xb, lM+63452, b+304)
	a = m.M
	cv = G
	cw = bn
	cx = H
	cy = I
	cz = C
	goto m
fs:
	wE = m.Env.PyObject_GetAttr(m, d8, lC)
	a = m.M
	ad = wE
	goto ft
fu:
	wG = m.G36
	if gv != wG {
		goto fD
	}
	wH = m.G36
	wI = *(*int32)(unsafe.Add(a, uint32(wH)+44))
	wJ = m.T0[wI].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	c1 = wJ
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = c1
	if c1 != 0 {
		goto fE
	}
	bp = G
	bq = ad
	br = bn
	bs = H
	bt = I
	bu = C
	goto h
fD:
	wK = m.G35
	if gv == wK {
		wL = m.G35
		wM = *(*int32)(unsafe.Add(a, uint32(wL)+44))
		wN = m.T0[wM].(func(*base.Module, int32) int32)(m, ad)
		a = m.M
		c1 = wN
		goto bB
	}
	wO = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[13])))
	wQ = m.Env.PyObject_Format(m, ad, wP)
	a = m.M
	c1 = wQ
	goto bB
fE:
	wR = *(*int32)(unsafe.Add(a, uint32(ad)))
	gx = wR
	bM = c1
	goto fw
fx:
	wV = m.Env.PyObject_GetAttr(m, i, lH)
	a = m.M
	ae = wV
	goto fy
fz:
	wX = m.G36
	if gy != wX {
		goto fF
	}
	wY = m.G36
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)+44))
	w0 = m.T0[wZ].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	c2 = w0
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = c2
	if c2 != 0 {
		goto fG
	}
	bp = G
	bq = ae
	br = bn
	bs = H
	bt = I
	bu = C
	goto h
fF:
	w1 = m.G35
	if gy == w1 {
		w2 = m.G35
		w3 = *(*int32)(unsafe.Add(a, uint32(w2)+44))
		w4 = m.T0[w3].(func(*base.Module, int32) int32)(m, ae)
		a = m.M
		c2 = w4
		goto bC
	}
	w5 = m.G1
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[13])))
	w7 = m.Env.PyObject_Format(m, ae, w6)
	a = m.M
	c2 = w7
	goto bC
fG:
	w8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	gA = w8
	d9 = c2
	goto fB
fC:
	xd = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[14])))
	xe = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(xe)+72))
	if lO == 0 {
		goto fH
	}
	xf = m.T0[lO].(func(*base.Module, int32, int32) int32)(m, ea, lN)
	a = m.M
	af = xf
fI:
	if af == 0 {
		cv = G
		cw = bn
		cx = H
		cy = I
		cz = C
		goto m
	}
	gB = *(*int32)(unsafe.Add(a, uint32(af)+4))
	xh = m.G17
	if gB != xh {
		goto fJ
	}
	lP = *(*int32)(unsafe.Add(a, uint32(af)))
	if lP <= 1073741823 {
		goto fK
	}
	aN = af
af:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bM
	lS = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = d9
	lT = *(*int32)(unsafe.Add(a, uint32(d9)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = aN
	xu = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	xv = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	xw = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	gD = 25
	gE = 31
	gF = 2
	gG = 7
	lU = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	N = Fn1794(m, b+436, 3, xu+xv+xw, lT<<(uint(gD)%32)>>(uint(gE)%32)+int32(uint32(lT)>>(uint(gF)%32))&gG|(lS<<(uint(gD)%32)>>(uint(gE)%32)+int32(uint32(lS)>>(uint(gF)%32))&gG)|(lU<<(uint(gD)%32)>>(uint(gE)%32)+int32(uint32(lU)>>(uint(gF)%32))&gG))
	a = m.M
	if N != 0 {
		goto fL
	}
	lV = 0
	k = aN
	n = G
	o = c
	l = lV
	p = bn
	q = h
	r = j
	s = lV
	t = H
	u = g
	v = I
	w = e
	x = C
	y = d
	z = f
	A = i
	goto a
fH:
	xg = m.Env.PyObject_GetAttr(m, ea, lN)
	a = m.M
	af = xg
	goto fI
bD:
	if 1073741823 < gC {
		aN = ec
		goto af
	}
	lR = gC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = lR
	if lR != 0 {
		aN = ec
		goto af
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aN = ec
	goto af
fJ:
	xi = m.G36
	if gB != xi {
		goto fM
	}
	xj = m.G36
	xk = *(*int32)(unsafe.Add(a, uint32(xj)+44))
	xl = m.T0[xk].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	eb = xl
bE:
	if eb != 0 {
		goto fN
	}
	bp = G
	bq = af
	br = bn
	bs = H
	bt = I
	bu = C
	goto h
fK:
	lQ = lP + 1
	*(*int32)(unsafe.Add(a, uint32(af))) = lQ
	ec = af
	gC = lQ
	goto bD
fM:
	xm = m.G35
	if gB == xm {
		xn = m.G35
		xo = *(*int32)(unsafe.Add(a, uint32(xn)+44))
		xp = m.T0[xo].(func(*base.Module, int32) int32)(m, af)
		a = m.M
		eb = xp
		goto bE
	}
	xq = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[13])))
	xs = m.Env.PyObject_Format(m, af, xr)
	a = m.M
	eb = xs
	goto bE
fN:
	xt = *(*int32)(unsafe.Add(a, uint32(af)))
	ec = eb
	gC = xt
	goto bD
fL:
	lW = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < lW {
		goto bF
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = lX
	if lX != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	gH = *(*int32)(unsafe.Add(a, uint32(b)+508))
	lY = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < lY {
		goto bG
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = lZ
	if lZ != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	l3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < l3 {
		goto bH
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = l4
	if l4 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bH:
	xx = m.G31
	if C == xx {
		goto bI
	}
	xy = m.G30
	if C == xy {
		goto bI
	}
	xz = m.G5
	if C != xz {
		goto fO
	}
bI:
	xA = m.G31
	l7 = base.B2i32(C == xA)
fP:
	if l7 == 0 {
		goto bJ
	}
	gI = 0
	l8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l8 != -1 {
		goto fQ
	}
	k = gI
	n = G
	o = c
	l = 0
	p = 207
	q = h
	r = j
	s = N
	t = H
	u = g
	v = I
	w = e
	x = C
	y = d
	z = f
	A = i
	goto a
fO:
	l5 = 0
	l6 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if l5 <= l6 {
		l7 = l6
		goto fP
	}
	k = 0
	n = G
	o = c
	l = l5
	p = 207
	q = h
	r = j
	s = N
	t = H
	u = g
	v = I
	w = e
	x = C
	y = d
	z = f
	A = i
	goto a
bJ:
	gM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xK = m.G17
	if gM != xK {
		goto fR
	}
	mi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mi {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = mi + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = h
	bN = h
fT:
	xW = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[18])))
	xX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(xX)+72))
	if ml == 0 {
		goto fU
	}
	xY = m.T0[ml].(func(*base.Module, int32, int32) int32)(m, j, mk)
	a = m.M
	bO = xY
fV:
	c6 = 209
	if bO != 0 {
		goto fW
	}
	mm = 0
	k = mm
	n = G
	o = c
	l = mm
	p = c6
	q = h
	r = j
	s = N
	t = H
	u = g
	v = I
	w = e
	x = C
	y = d
	z = f
	A = i
	goto a
fQ:
	if 3 < l8 {
		goto bJ
	}
	gJ = 208
	xB = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[6])))
	bo = m.Env.PyUnicode_Join(m, xC, f)
	a = m.M
	if bo == 0 {
		k = gI
		n = G
		o = c
		l = 0
		p = gJ
		q = h
		r = j
		s = N
		t = H
		u = g
		v = I
		w = e
		x = C
		y = d
		z = f
		A = i
		goto a
	}
	l9 = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = xD
	xE = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = xE
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = N
	ma = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bo
	xF = *(*int32)(unsafe.Add(a, uint32(N)+8))
	xG = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	gK = 2
	mb = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	mc = 25
	md = 31
	me = 7
	gL = Fn1794(m, b+480, 4, xF+xG+gK, mb<<(uint(mc)%32)>>(uint(md)%32)+int32(uint32(mb)>>(uint(gK)%32))&me|(ma<<(uint(mc)%32)>>(uint(md)%32)+int32(uint32(ma)>>(uint(gK)%32))&me))
	a = m.M
	if gL == 0 {
		k = gI
		n = G
		o = c
		l = bo
		p = gJ
		q = h
		r = j
		s = N
		t = H
		u = g
		v = I
		w = e
		x = C
		y = d
		z = f
		A = i
		goto a
	}
	mf = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mf {
		goto bK
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = mg
	if mg != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bK:
	xH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	xI = m.G31
	xJ = m.G30
	if xH != 0 {
		goto fX
	}
	c3 = xI
fY:
	mh = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < mh {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = mh + 1
fZ:
	c4 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = c4
	if c4 != 0 {
		goto f0
	}
	k = gL
	n = G
	o = c
	l = c3
	p = gJ
	q = h
	r = j
	s = N
	t = H
	u = g
	v = I
	w = e
	x = C
	y = d
	z = f
	A = i
	goto a
fX:
	c3 = xJ
	goto fY
f0:
	*(*int32)(unsafe.Add(a, uint32(c4)+20)) = c3
	*(*int32)(unsafe.Add(a, uint32(c4)+16)) = gL
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	ff = G
	fg = c4
	fh = c
	fi = h
	fj = j
	fk = N
	fl = H
	fm = g
	fn = I
	fo = e
	fp = C
	fq = d
	fr = f
	fs = i
	goto aC
fR:
	xL = m.G36
	if gM != xL {
		goto f1
	}
	xM = m.G36
	xN = *(*int32)(unsafe.Add(a, uint32(xM)+44))
	xO = m.T0[xN].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c5 = xO
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = c5
	if c5 != 0 {
		bN = c5
		goto fT
	}
	mj = 0
	k = mj
	n = G
	o = c
	l = mj
	p = 209
	q = h
	r = j
	s = N
	t = H
	u = g
	v = I
	w = e
	x = C
	y = d
	z = f
	A = i
	goto a
f1:
	xP = m.G35
	if gM == xP {
		xQ = m.G35
		xR = *(*int32)(unsafe.Add(a, uint32(xQ)+44))
		xS = m.T0[xR].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		c5 = xS
		goto bL
	}
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[13])))
	xV = m.Env.PyObject_Format(m, h, xU)
	a = m.M
	c5 = xV
	goto bL
fU:
	xZ = m.Env.PyObject_GetAttr(m, j, mk)
	a = m.M
	bO = xZ
	goto fV
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = f
	mn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = mn
	as = Fn1637(m, bO, b+524, -2147483647, mn)
	a = m.M
	if as == 0 {
		k = 0
		n = G
		o = c
		l = bO
		p = c6
		q = h
		r = j
		s = N
		t = H
		u = g
		v = I
		w = e
		x = C
		y = d
		z = f
		A = i
		goto a
	}
	mo = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < mo {
		goto bM
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = mp
	if mp != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bM:
	gN = *(*int32)(unsafe.Add(a, uint32(as)+4))
	x0 = m.G17
	if gN != x0 {
		goto f2
	}
	mq = *(*int32)(unsafe.Add(a, uint32(as)))
	if mq <= 1073741823 {
		goto f3
	}
	aO = as
ag:
	mt = m.G1
	yd = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = yd
	ye = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ye
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = N
	mu = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bN
	mv = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aO
	yf = *(*int32)(unsafe.Add(a, uint32(N)+8))
	yg = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	yh = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ef = 2
	gP = 25
	gQ = 31
	gR = 7
	mw = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	gS = Fn1794(m, b+448, 5, yf+yg+yh+ef, mv<<(uint(gP)%32)>>(uint(gQ)%32)+int32(uint32(mv)>>(uint(ef)%32))&gR|(mu<<(uint(gP)%32)>>(uint(gQ)%32)+int32(uint32(mu)>>(uint(ef)%32))&gR)|(mw<<(uint(gP)%32)>>(uint(gQ)%32)+int32(uint32(mw)>>(uint(ef)%32))&gR))
	a = m.M
	if gS != 0 {
		goto f4
	}
	k = 0
	n = G
	o = c
	l = aO
	p = c6
	q = h
	r = j
	s = N
	t = H
	u = g
	v = I
	w = e
	x = C
	y = d
	z = f
	A = i
	goto a
bN:
	if 1073741823 < gO {
		aO = ee
		goto ag
	}
	ms = gO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ms
	if ms != 0 {
		aO = ee
		goto ag
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aO = ee
	goto ag
f2:
	x1 = m.G36
	if gN != x1 {
		goto f5
	}
	x2 = m.G36
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)+44))
	x4 = m.T0[x3].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	ed = x4
bO:
	if ed != 0 {
		goto f6
	}
	k = as
	n = G
	o = c
	l = 0
	p = c6
	q = h
	r = j
	s = N
	t = H
	u = g
	v = I
	w = e
	x = C
	y = d
	z = f
	A = i
	goto a
f3:
	mr = mq + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = mr
	ee = as
	gO = mr
	goto bN
f5:
	x5 = m.G35
	if gN == x5 {
		x6 = m.G35
		x7 = *(*int32)(unsafe.Add(a, uint32(x6)+44))
		x8 = m.T0[x7].(func(*base.Module, int32) int32)(m, as)
		a = m.M
		ed = x8
		goto bO
	}
	x9 = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[13])))
	yb = m.Env.PyObject_Format(m, as, ya)
	a = m.M
	ed = yb
	goto bO
f6:
	yc = *(*int32)(unsafe.Add(a, uint32(as)))
	ee = ed
	gO = yc
	goto bN
f4:
	mx = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < mx {
		goto bP
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = my
	if my != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	mz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < mz {
		goto bQ
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = mA
	if mA != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bQ:
	eg = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if eg == 0 {
		k = gS
		n = G
		o = c
		l = 0
		p = c6
		q = h
		r = j
		s = N
		t = H
		u = g
		v = I
		w = e
		x = C
		y = d
		z = f
		A = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eg)+16)) = gS
	yi = m.G30
	mB = *(*int32)(unsafe.Add(a, uint32(yi)))
	if 1073741823 < mB {
		goto f7
	}
	yj = m.G30
	*(*int32)(unsafe.Add(a, uint32(yj))) = mB + 1
f7:
	yk = m.G30
	*(*int32)(unsafe.Add(a, uint32(eg)+20)) = yk
	ft = b
	fu = G
	fv = eg
	fw = c
	fx = h
	fy = j
	fz = N
	fA = H
	fB = g
	fC = I
	fD = e
	fE = C
	fF = d
	fG = f
	fH = i
	goto ds
d9:
	mK = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mK {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = mK + 1
f8:
	gY = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < mL {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(gY))) = mL + 1
f9:
	yn = m.Env.PyException_GetTraceback(m, bP)
	a = m.M
	bQ = gY
	bR = bP
	bS = yn
	goto ea
aS:
	ys = m.Env.PyObject_GetAttr(m, l1, D)
	a = m.M
	U = ys
	goto eb
bR:
	if nf != 0 {
		V = g
		W = d
		goto ah
	}
	g4 = 0
	cB = m.Env.PyList_New(m, g4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cB
	if cB == g4 {
		goto aL
	}
	a3 = m.Env.PyObject_RichCompare(m, U, cB, int32(2))
	a = m.M
	if a3 == 0 {
		goto aL
	}
	yY = m.G31
	if a3 == yY {
		goto bS
	}
	yZ = m.G30
	if a3 == yZ {
		goto bS
	}
	y0 = m.G5
	if a3 != y0 {
		goto ga
	}
bS:
	y1 = m.G31
	g5 = base.B2i32(a3 == y1)
gb:
	ng = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ng {
		goto bT
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = nh
	if nh != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bT:
	cC = 0
	if cC <= g5 {
		goto gc
	}
	bb = cC
	bc = 0
	bd = 172
	be = g
	bf = d
	goto f
ed:
	Fn1793(m, c8, bQ, bR, bS)
	a = m.M
	sb = E
	sc = 0
	sd = 164
	goto aK
ec:
	if E == 0 {
		goto ai
	}
	mW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mW {
		goto ai
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mX
	if mX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	mY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = mY
	if bQ == mY {
		goto aj
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < mZ {
		goto aj
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = m0
	if m0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aj:
	if bR == 0 {
		goto ak
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < m1 {
		goto ak
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = m2
	if m2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ak:
	if bS == 0 {
		goto al
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < m3 {
		goto al
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = m4
	if m4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
al:
	yA = m.G5
	if U != yA {
		goto bU
	}
	yB = m.Env.PyObject_GetOptionalAttr(m, i, D, b+436)
	a = m.M
	if yB != 0 {
		goto gd
	}
	yC = m.G61
	g2 = *(*int32)(unsafe.Add(a, uint32(yC)))
	if 1073741823 < g2 {
		m6 = g2
		goto ge
	}
	yD = m.G61
	m5 = g2 + 1
	*(*int32)(unsafe.Add(a, uint32(yD))) = m5
	m6 = m5
ge:
	yE = m.G61
	ei = yE
	g3 = m6
gf:
	if 1073741823 < g3 {
		goto bV
	}
	m7 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = m7
	if m7 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	yH = m.G5
	if ei != yH {
		goto bU
	}
	yI = m.G31
	m8 = *(*int32)(unsafe.Add(a, uint32(yI)))
	if 1073741823 < m8 {
		goto gg
	}
	yJ = m.G31
	*(*int32)(unsafe.Add(a, uint32(yJ))) = m8 + 1
gg:
	m9 = *(*int32)(unsafe.Add(a, uint32(e)))
	yK = m.G31
	yL = m.G5
	if 1073741823 < m9 {
		E = yL
		F = D
		e = yK
		S = aJ
		goto e
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = na
	yM = m.G31
	yN = m.G5
	if na != 0 {
		E = yN
		F = D
		e = yM
		S = aJ
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	yO = m.G31
	yP = m.G5
	E = yP
	F = D
	e = yO
	S = aJ
	goto e
bU:
	yQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(yQ)+24))
	if cA != 0 {
		goto gh
	}
	nb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = nb + 88
	yR = m.G15
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	yT = m.Env.PyErr_Format(m, yS, nb+63452, b+128)
	a = m.M
	ne = 0
gi:
	aV = ne
	aW = 171
	aX = g
	aY = d
	goto d
gd:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eh
	yF = m.G5
	if eh == 0 {
		sb = yF
		sc = 0
		sd = 168
		goto aK
	}
	yG = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = eh
	g3 = yG
	goto gf
gh:
	yU = m.G31
	if cA == yU {
		goto bW
	}
	yV = m.G30
	if cA == yV {
		goto bW
	}
	yW = m.G5
	if cA != yW {
		goto gj
	}
bW:
	yX = m.G31
	nf = base.B2i32(cA == yX)
	goto bR
gj:
	nc = 0
	nd = m.Env.PyObject_IsTrue(m, cA)
	a = m.M
	if nc <= nd {
		nf = nd
		goto bR
	}
	ne = nc
	goto gi
am:
	E = hI
	K = hJ
	g = hK
	F = D
	B = hL
	d = hM
	S = aJ
	goto e
ah:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = b1
	oI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < oI {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = oI + 1
gk:
	AS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oJ = *(*int32)(unsafe.Add(a, uint32(AS)+8))
	if oJ != 0 {
		goto gl
	}
	oK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = oK + 15865
	AT = m.G15
	AU = *(*int32)(unsafe.Add(a, uint32(AT)))
	AV = m.Env.PyErr_Format(m, AU, oK+63452, b+144)
	a = m.M
	aV = 0
	aW = 189
	aX = V
	aY = W
	goto d
ga:
	y2 = m.Env.PyObject_IsTrue(m, a3)
	a = m.M
	g5 = y2
	goto gb
gc:
	ni = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ni {
		goto bX
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = nj
	if nj != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bX:
	nk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = nk
	if g5 == nk {
		goto gm
	}
	y3 = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[21])))
	y4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(y4)+72))
	if nm == 0 {
		goto gn
	}
	y5 = m.T0[nm].(func(*base.Module, int32, int32) int32)(m, i, nl)
	a = m.M
	aC = y5
gp:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = aC
	if aC != 0 {
		goto gq
	}
	bb = cC
	bc = 0
	bd = 173
	be = g
	bf = d
	goto f
an:
	AN = m.G31
	if e == AN {
		goto bY
	}
	AO = m.G30
	if e == AO {
		goto bY
	}
	AP = m.G5
	if e != AP {
		goto gr
	}
bY:
	AQ = m.G31
	oE = base.B2i32(e == AQ)
gs:
	if oE != 0 {
		V = b0
		W = d
		goto ah
	}
	AR = m.Env.PyList_Extend(m, f, d)
	a = m.M
	if AR != -1 {
		goto gt
	}
	bb = cC
	bc = 0
	bd = 187
	be = b0
	bf = d
	goto f
bZ:
	hI = U
	hJ = K
	hK = oB
	hL = B
	hM = d
	goto am
b0:
	if ow != 0 {
		E = U
		g = bT
		F = D
		S = aJ
		goto e
	}
	bZ = m.Env.PyObject_Repr(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bZ
	if bZ != 0 {
		goto gu
	}
	ir = 176
	goto Q
gm:
	nA = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[3])))
	ha = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[22])))
	zm = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	c9 = m.Env.X_PyDict_GetItem_KnownHash(m, zl, ha, zm)
	a = m.M
	if c9 == 0 {
		goto gv
	}
	nB = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < nB {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = nB + 1
gw:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = c9
	da = c9
gx:
	nE = m.Env.PyObject_IsInstance(m, U, da)
	a = m.M
	if nE == -1 {
		goto b1
	}
	nF = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < nF {
		goto b2
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = nG
	if nG != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
b2:
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = nH
	if nE == nH {
		b0 = g
		goto an
	}
	zq = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[21])))
	zr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nJ = *(*int32)(unsafe.Add(a, uint32(zr)+72))
	if nJ == 0 {
		goto gy
	}
	zs = m.T0[nJ].(func(*base.Module, int32, int32) int32)(m, i, nI)
	a = m.M
	aD = zs
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = aD
	if aD != 0 {
		goto gA
	}
	bb = cC
	bc = 0
	bd = 179
	be = g
	bf = d
	goto f
gn:
	y6 = m.Env.PyObject_GetAttr(m, i, nl)
	a = m.M
	aC = y6
	goto gp
gq:
	nn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nn {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = nn + 1
gB:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = D
	no = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = y7
	y8 = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = aC
	bT = m.Env.PyObject_VectorcallMethod(m, y8, b+436, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bT
	np = *(*int32)(unsafe.Add(a, uint32(aC)))
	if np < 1073741824 {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
ao:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = g7
	if bT != 0 {
		goto gD
	}
	aV = g7
	aW = 173
	aX = g
	aY = d
	goto d
gC:
	g6 = np + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g6
	if g6 == 0 {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	nr = g6
gF:
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ns
	if ns != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto ao
gE:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	nq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nq {
		goto ao
	}
	nr = nq
	goto gF
gD:
	if g == 0 {
		goto ap
	}
	nt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nt {
		goto ap
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nu
	if nu != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	y9 = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[25])))
	zb = m.Env.PyObject_GetOptionalAttr(m, bT, za, b+436)
	a = m.M
	if zb != 0 {
		goto gG
	}
	zc = m.G61
	g8 = *(*int32)(unsafe.Add(a, uint32(zc)))
	if 1073741823 < g8 {
		nw = g8
		goto gH
	}
	zd = m.G61
	nv = g8 + 1
	*(*int32)(unsafe.Add(a, uint32(zd))) = nv
	nw = nv
gH:
	ze = m.G61
	g9 = nw
	ek = ze
gI:
	if 1073741823 < g9 {
		goto b3
	}
	nx = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = nx
	if nx != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	zg = m.G20
	if ek == zg {
		goto gJ
	}
	b0 = bT
	goto an
gG:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ej
	if ej == 0 {
		ir = 174
		goto Q
	}
	zf = *(*int32)(unsafe.Add(a, uint32(ej)))
	g9 = zf
	ek = ej
	goto gI
gJ:
	zh = m.G31
	if e == zh {
		goto b4
	}
	zi = m.G30
	if e == zi {
		goto b4
	}
	zj = m.G5
	if e != zj {
		goto gK
	}
b4:
	zk = m.G31
	ow = base.B2i32(e == zk)
	goto b0
gK:
	ny = 0
	nz = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ny <= nz {
		ow = nz
		goto b0
	}
	r8 = ny
	r9 = 0
	sa = 175
	goto aM
gy:
	zt = m.Env.PyObject_GetAttr(m, i, nI)
	a = m.M
	aD = zt
	goto gz
b1:
	bb = cC
	bc = 0
	bd = 178
	be = g
	bf = d
	goto f
gv:
	nC = m.Env.PyErr_Occurred(m)
	a = m.M
	if nC == 0 {
		goto b5
	}
	zn = m.G11
	zo = *(*int32)(unsafe.Add(a, uint32(zn)))
	zp = m.Env.PyErr_GivenExceptionMatches(m, nC, zo)
	a = m.M
	if zp != 0 {
		goto gL
	}
	nD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = nD
	aV = nD
	aW = 178
	aX = g
	aY = d
	goto d
b5:
	hb = Fn1646(m, ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hb
	if hb == 0 {
		goto b1
	}
	da = hb
	goto gx
gL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b5
gA:
	nK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nK {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = nK + 1
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = D
	nL = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = zu
	zv = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = aD
	bU = m.Env.PyObject_VectorcallMethod(m, zv, b+436, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bU
	nM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if nM < 1073741824 {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
aq:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = aP
	if bU != 0 {
		goto gO
	}
	aV = aP
	aW = 179
	aX = g
	aY = d
	goto d
gN:
	hc = nM + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hc
	if hc == 0 {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	nO = hc
gQ:
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = nP
	if nP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto aq
gP:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	nN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nN {
		goto aq
	}
	nO = nN
	goto gQ
gO:
	if g == 0 {
		goto ar
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nQ {
		goto ar
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nR
	if nR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	nS = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[3])))
	hd = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[26])))
	zx = *(*int32)(unsafe.Add(a, uint32(hd)+12))
	db = m.Env.X_PyDict_GetItem_KnownHash(m, zw, hd, zx)
	a = m.M
	if db == 0 {
		goto gR
	}
	he = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < he {
		em = he
		dc = db
		goto b6
	}
	nT = he + 1
	*(*int32)(unsafe.Add(a, uint32(db))) = nT
	em = nT
	dc = db
b6:
	if 1073741823 < em {
		goto b7
	}
	nX = em + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = nX
	if nX != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	if bU == dc {
		goto gS
	}
	b0 = bU
	goto an
as:
	dz = hp
	dA = hq
	dB = hr
	dC = 0
	dD = bU
	dE = d
	goto q
l:
	hp = 0
	hq = bX
	hr = bY
	goto as
gR:
	nU = m.Env.PyErr_Occurred(m)
	a = m.M
	if nU == 0 {
		goto b8
	}
	zy = m.G11
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	zA = m.Env.PyErr_GivenExceptionMatches(m, nU, zz)
	a = m.M
	if zA != 0 {
		goto gT
	}
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = nV
	nW = nV
gU:
	bX = nW
	bY = 180
	goto l
gV:
	zB = *(*int32)(unsafe.Add(a, uint32(el)))
	em = zB
	dc = el
	goto b6
b8:
	el = Fn1646(m, hd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = el
	if el != 0 {
		goto gV
	}
	nW = aP
	goto gU
gT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b8
gS:
	zC = m.G31
	if e == zC {
		goto b9
	}
	zD = m.G30
	if e == zD {
		goto b9
	}
	zE = m.G5
	if e != zE {
		goto gW
	}
b9:
	zF = m.G31
	n0 = base.B2i32(e == zF)
gX:
	if n0 != 0 {
		E = U
		g = bU
		F = D
		S = aJ
		goto e
	}
	zG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	en = *(*int32)(unsafe.Add(a, uint32(zG)+28))
	if en != 0 {
		goto gY
	}
	n1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = n1 + 15973
	zH = m.G15
	zI = *(*int32)(unsafe.Add(a, uint32(zH)))
	zJ = m.Env.PyErr_Format(m, zI, n1+63452, b+240)
	a = m.M
	bX = aP
	bY = 183
	goto l
gW:
	nY = 0
	nZ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if nY <= nZ {
		n0 = nZ
		goto gX
	}
	hp = nY
	hq = 0
	hr = 181
	goto as
gY:
	zK = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[16])))
	zL = *(*int32)(unsafe.Add(a, uint32(en)+4))
	n3 = *(*int32)(unsafe.Add(a, uint32(zL)+72))
	if n3 == 0 {
		goto gZ
	}
	zM = m.T0[n3].(func(*base.Module, int32, int32) int32)(m, en, n2)
	a = m.M
	ag = zM
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ag
	if ag == 0 {
		goto u
	}
	hf = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	zO = m.G17
	if hf != zO {
		goto g1
	}
	hg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hg {
		n5 = hg
		goto g2
	}
	n4 = hg + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = n4
	n5 = n4
g2:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ag
	hh = n5
	bV = ag
g3:
	if 1073741823 < hh {
		goto ca
	}
	n6 = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = n6
	if n6 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ca:
	z1 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[17])))
	hi = *(*int32)(unsafe.Add(a, uint32(U)+4))
	z2 = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	n8 = *(*int32)(unsafe.Add(a, uint32(z2)+72))
	if n8 == 0 {
		goto g4
	}
	z3 = m.T0[n8].(func(*base.Module, int32, int32) int32)(m, hi, n7)
	a = m.M
	ah = z3
g5:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ah
	if ah == 0 {
		goto u
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	z5 = m.G17
	if hj != z5 {
		goto g6
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < n9 {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = n9 + 1
g7:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ah
	bW = ah
g8:
	oa = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < oa {
		goto cb
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ob
	if ob != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	Ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(Ah)+28))
	if eo != 0 {
		goto g9
	}
	oc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = oc + 15973
	Ai = m.G15
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)))
	Ak = m.Env.PyErr_Format(m, Aj, oc+63452, b+256)
	a = m.M
	bX = aP
	bY = 184
	goto l
gZ:
	zN = m.Env.PyObject_GetAttr(m, en, n2)
	a = m.M
	ag = zN
	goto g0
u:
	bX = aP
	bY = 183
	goto l
g1:
	zP = m.G36
	if hf != zP {
		goto ha
	}
	zQ = m.G36
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)+44))
	zS = m.T0[zR].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	dd = zS
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dd
	if dd == 0 {
		goto u
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	hh = z0
	bV = dd
	goto g3
ha:
	zT = m.G35
	if hf == zT {
		zU = m.G35
		zV = *(*int32)(unsafe.Add(a, uint32(zU)+44))
		zW = m.T0[zV].(func(*base.Module, int32) int32)(m, ag)
		a = m.M
		dd = zW
		goto cc
	}
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[13])))
	zZ = m.Env.PyObject_Format(m, ag, zY)
	a = m.M
	dd = zZ
	goto cc
g4:
	z4 = m.Env.PyObject_GetAttr(m, hi, n7)
	a = m.M
	ah = z4
	goto g5
g6:
	z6 = m.G36
	if hj != z6 {
		goto hb
	}
	z7 = m.G36
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)+44))
	z9 = m.T0[z8].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	de = z9
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = de
	if de == 0 {
		goto u
	}
	bW = de
	goto g8
hb:
	Aa = m.G35
	if hj == Aa {
		Ab = m.G35
		Ac = *(*int32)(unsafe.Add(a, uint32(Ab)+44))
		Ad = m.T0[Ac].(func(*base.Module, int32) int32)(m, ah)
		a = m.M
		de = Ad
		goto cd
	}
	Ae = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[13])))
	Ag = m.Env.PyObject_Format(m, ah, Af)
	a = m.M
	de = Ag
	goto cd
g9:
	Al = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[14])))
	Am = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	oe = *(*int32)(unsafe.Add(a, uint32(Am)+72))
	if oe == 0 {
		goto hc
	}
	An = m.T0[oe].(func(*base.Module, int32, int32) int32)(m, eo, od)
	a = m.M
	ai = An
hd:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ai
	if ai != 0 {
		goto he
	}
	bX = aP
	bY = 184
	goto l
hc:
	Ao = m.Env.PyObject_GetAttr(m, eo, od)
	a = m.M
	ai = Ao
	goto hd
he:
	hk = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	Ap = m.G17
	if hk != Ap {
		goto hf
	}
	of = *(*int32)(unsafe.Add(a, uint32(ai)))
	if of <= 1073741823 {
		goto hg
	}
	aQ = ai
at:
	AC = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = AD
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bV
	oi = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bW
	oj = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = aQ
	AE = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	AF = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	AG = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	er = 2
	hm = 25
	hn = 31
	ho = 7
	ok = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	ol = Fn1794(m, b+480, 4, AE+AF+AG+er, oj<<(uint(hm)%32)>>(uint(hn)%32)+int32(uint32(oj)>>(uint(er)%32))&ho|(oi<<(uint(hm)%32)>>(uint(hn)%32)+int32(uint32(oi)>>(uint(er)%32))&ho)|(ok<<(uint(hm)%32)>>(uint(hn)%32)+int32(uint32(ok)>>(uint(er)%32))&ho))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ol
	if ol != 0 {
		goto hh
	}
	hp = aQ
	hq = aP
	hr = 183
	goto as
ce:
	if 1073741823 < hl {
		aQ = eq
		goto at
	}
	oh = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = oh
	if oh != 0 {
		aQ = eq
		goto at
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aQ = eq
	goto at
hf:
	Aq = m.G36
	if hk != Aq {
		goto hi
	}
	Ar = m.G36
	As = *(*int32)(unsafe.Add(a, uint32(Ar)+44))
	At = m.T0[As].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	ep = At
cf:
	if ep != 0 {
		goto hj
	}
	bX = aP
	bY = 184
	goto l
hg:
	og = of + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = og
	eq = ai
	hl = og
	goto ce
hi:
	Au = m.G35
	if hk == Au {
		Av = m.G35
		Aw = *(*int32)(unsafe.Add(a, uint32(Av)+44))
		Ax = m.T0[Aw].(func(*base.Module, int32) int32)(m, ai)
		a = m.M
		ep = Ax
		goto cf
	}
	Ay = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[13])))
	AA = m.Env.PyObject_Format(m, ai, Az)
	a = m.M
	ep = AA
	goto cf
hj:
	AB = *(*int32)(unsafe.Add(a, uint32(ai)))
	eq = ep
	hl = AB
	goto ce
hh:
	om = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < om {
		goto cg
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = on
	if on != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	oo = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < oo {
		goto ch
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = op
	if op != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	oq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < oq {
		goto ci
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = or
	if or != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ci:
	df = *(*int32)(unsafe.Add(a, uint32(b)+504))
	os = *(*int32)(unsafe.Add(a, uint32(d)+16))
	es = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if os <= es {
		goto cj
	}
	if es <= os>>1 {
		goto cj
	}
	ot = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ot {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = ot + 1
hk:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = es + 1
	AH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(AH+es<<2))) = df
	et = df
hl:
	ou = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < ou {
		goto ck
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = ov
	if ov != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	oB = bU
	goto bZ
cj:
	AI = m.Env.PyList_Append(m, d, df)
	a = m.M
	if AI == -1 {
		bX = aP
		bY = 182
		goto l
	}
	AJ = *(*int32)(unsafe.Add(a, uint32(b)+504))
	et = AJ
	goto hl
gu:
	ox = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ox <= eu {
		goto cl
	}
	if eu <= ox>>1 {
		goto cl
	}
	oy = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < oy {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = oy + 1
hm:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eu + 1
	AK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(AK+eu<<2))) = bZ
	ev = bZ
hn:
	oz = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < oz {
		goto cm
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = oA
	if oA != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	oB = bT
	goto bZ
cl:
	AL = m.Env.PyList_Append(m, d, bZ)
	a = m.M
	if AL == -1 {
		ir = 176
		goto Q
	}
	AM = *(*int32)(unsafe.Add(a, uint32(b)+504))
	ev = AM
	goto hn
gr:
	oC = 0
	oD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if oC <= oD {
		oE = oD
		goto gs
	}
	aV = oC
	aW = 186
	aX = b0
	aY = d
	goto d
gt:
	oF = 0
	hs = m.Env.PyList_New(m, oF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hs
	if hs == 0 {
		aV = oF
		aW = 188
		aX = b0
		aY = d
		goto d
	}
	oG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < oG {
		goto cn
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = oH
	if oH != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cn:
	V = b0
	W = hs
	goto ah
gl:
	dg = 0
	P = Fn1789(m, oJ, U, b1)
	a = m.M
	if P == 0 {
		oL = 0
		dz = oL
		dA = oL
		dB = 189
		dC = dg
		dD = V
		dE = W
		goto q
	}
	oM = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < oM {
		goto co
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = oN
	if oN != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	oO = *(*int32)(unsafe.Add(a, uint32(P)+4))
	AW = m.G21
	if oO == AW {
		goto ho
	}
	AX = m.G20
	if oO != AX {
		goto hp
	}
	oP = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if oP != 2 {
		dh = oP
		goto cp
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oR = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < oR {
		oS = oQ
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = oR + 1
	AY = *(*int32)(unsafe.Add(a, uint32(P)+12))
	oS = AY
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(oS)+4))
	oT = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < oT {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = oT + 1
hr:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ex
	dk = ew
	dl = ex
cq:
	oZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < oZ {
		L = dk
		aF = dl
		goto au
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = o0
	if o0 != 0 {
		L = dk
		aF = dl
		goto au
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	L = dk
	aF = dl
au:
	o5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < o5 {
		goto cr
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = o6
	if o6 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cr:
	o7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = o7
	if K == o7 {
		goto av
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < o8 {
		goto av
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = o9
	if o9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	A9 = m.G31
	if B == A9 {
		goto cs
	}
	Ba = m.G30
	if B == Ba {
		goto cs
	}
	Bb = m.G5
	if B != Bb {
		goto hs
	}
cs:
	Bc = m.G31
	pc = base.B2i32(B == Bc)
ht:
	if pc != 0 {
		goto hu
	}
	pd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < pd {
		aR = B
		goto hv
	}
	pe = pd + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = pe
	hw = pe
	pg = B
hw:
	if 1073741823 < hw {
		goto ct
	}
	ph = hw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ph
	if ph != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ct:
	aR = pg
hv:
	Be = m.G31
	if e == Be {
		goto cu
	}
	Bf = m.G30
	if e == Bf {
		goto cu
	}
	Bg = m.G5
	if e != Bg {
		goto hx
	}
cu:
	Bh = m.G31
	pk = base.B2i32(e == Bh)
hy:
	if pk == 0 {
		goto hz
	}
	Bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(Bi)+28))
	if ez != 0 {
		goto hA
	}
	pl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = pl + 15973
	Bj = m.G15
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)))
	Bl = m.Env.PyErr_Format(m, Bk, pl+63452, b+160)
	a = m.M
	hH = 192
cv:
	pR = 0
	eK = pR
	eL = pR
	eM = hH
	eN = dg
	eO = aR
aw:
	k = eK
	n = L
	o = c
	l = eL
	p = eM
	q = h
	r = j
	s = eN
	t = aF
	u = V
	v = D
	w = e
	x = eO
	y = W
	z = f
	A = i
	goto a
cw:
	pX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < pX {
		goto cx
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = pY
	if pY != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cx:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = eP
	Cw = Fn1762(m)
	a = m.M
	if Cw == eP {
		goto hB
	}
	aV = eP
	aW = 189
	aX = V
	aY = W
	goto d
hC:
	o1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < o1 {
		goto cy
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = o2
	if o2 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cy:
	A6 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(A6)+112))
	ey = m.T0[hu].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ey
	if ey != 0 {
		goto hD
	}
	pW = 0
	goto cw
cz:
	dz = P
	dA = 0
	dB = 189
	dC = dg
	dD = V
	dE = W
	goto q
hp:
	aE = m.Env.PyObject_GetIter(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = aE
	if aE != 0 {
		goto hC
	}
	goto cz
hE:
	di = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = di
	oX = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < oX {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = oX + 1
hF:
	dj = *(*int32)(unsafe.Add(a, uint32(P)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dj
	oY = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < oY {
		dk = di
		dl = dj
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = oY + 1
	dk = di
	dl = dj
	goto cq
cp:
	if dh < 3 {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	AZ = m.G1
	A0 = m.G25
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	A2 = m.Env.PyErr_Format(m, A1, AZ+98363, b+192)
	a = m.M
	goto cz
ho:
	oU = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if oU == 2 {
		goto hE
	}
	dh = oU
	goto cp
hG:
	ht = 0
	if !(ht <= dh) {
		bb = P
		bc = ht
		bd = 189
		be = V
		bf = W
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dh
	oV = m.G1
	if dh != 0 {
		goto hH
	}
	oW = 24710
hI:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = oV + oW
	A3 = m.G25
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)))
	A5 = m.Env.PyErr_Format(m, A4, oV+49421, b+208)
	a = m.M
	bb = P
	bc = ht
	bd = 189
	be = V
	bf = W
	goto f
hH:
	oW = 98896
	goto hI
hD:
	hv = m.T0[hu].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hv
	if hv == 0 {
		pW = 1
		goto cw
	}
	A7 = m.T0[hu].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	A8 = Fn1761(m, A7)
	a = m.M
	if !(0 <= A8) {
		aV = 0
		aW = 189
		aX = V
		aY = W
		goto d
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < o3 {
		goto cA
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = o4
	if o4 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	L = ey
	aF = hv
	goto au
cB:
	pV = 0
	eK = pV
	eL = pS
	eM = pT
	eN = pV
	eO = pU
	goto aw
hs:
	pa = 0
	pb = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if pa <= pb {
		pc = pb
		goto ht
	}
	pS = pa
	pT = 190
	pU = B
	goto cB
hu:
	pf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < pf {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = pf + 1
hJ:
	Bd = *(*int32)(unsafe.Add(a, uint32(B)))
	hw = Bd
	pg = aF
	goto hw
hx:
	pi = 0
	pj = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if pi <= pj {
		pk = pj
		goto hy
	}
	pS = pi
	pT = 191
	pU = aR
	goto cB
cC:
	hH = 192
	goto cv
n:
	eK = cD
	eL = 0
	eM = 192
	eN = dg
	eO = aR
	goto aw
cD:
	pP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pP {
		E = L
		K = aF
		g = V
		F = D
		B = aR
		d = W
		S = aJ
		goto e
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pQ
	if pQ != 0 {
		E = L
		K = aF
		g = V
		F = D
		B = aR
		d = W
		S = aJ
		goto e
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	hI = L
	hJ = aF
	hK = V
	hL = aR
	hM = W
	goto am
hz:
	pN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if pN <= eJ {
		goto cE
	}
	if eJ <= pN>>1 {
		goto cE
	}
	pO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < pO {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = pO + 1
hK:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eJ + 1
	Cu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(Cu+eJ<<2))) = L
	hI = L
	hJ = aF
	hK = V
	hL = aR
	hM = W
	goto am
hA:
	Bm = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[28])))
	Bn = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	pn = *(*int32)(unsafe.Add(a, uint32(Bn)+72))
	if pn == 0 {
		goto hL
	}
	Bo = m.T0[pn].(func(*base.Module, int32, int32) int32)(m, ez, pm)
	a = m.M
	aj = Bo
hM:
	if aj == 0 {
		goto cC
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	Bq = m.G17
	if hx != Bq {
		goto hN
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hy {
		pp = hy
		goto hO
	}
	po = hy + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = po
	pp = po
hO:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = aj
	hz = pp
	b2 = aj
hP:
	if 1073741823 < hz {
		goto cF
	}
	pq = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = pq
	if pq != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cF:
	hA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	BD = m.G17
	if hA != BD {
		goto hQ
	}
	pr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pr {
		at = D
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = pr + 1
	at = D
cG:
	BP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(BP)+28))
	if eB != 0 {
		goto hR
	}
	ps = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ps + 15973
	BQ = m.G15
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)))
	BS = m.Env.PyErr_Format(m, BR, ps+63452, b+176)
	a = m.M
	cD = at
	goto n
hL:
	Bp = m.Env.PyObject_GetAttr(m, ez, pm)
	a = m.M
	aj = Bp
	goto hM
hN:
	Br = m.G36
	if hx != Br {
		goto hS
	}
	Bs = m.G36
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs)+44))
	Bu = m.T0[Bt].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	dm = Bu
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dm
	if dm == 0 {
		cD = aj
		goto n
	}
	BC = *(*int32)(unsafe.Add(a, uint32(aj)))
	hz = BC
	b2 = dm
	goto hP
hS:
	Bv = m.G35
	if hx == Bv {
		Bw = m.G35
		Bx = *(*int32)(unsafe.Add(a, uint32(Bw)+44))
		By = m.T0[Bx].(func(*base.Module, int32) int32)(m, aj)
		a = m.M
		dm = By
		goto cH
	}
	Bz = m.G1
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[13])))
	BB = m.Env.PyObject_Format(m, aj, BA)
	a = m.M
	dm = BB
	goto cH
hQ:
	BE = m.G36
	if hA != BE {
		goto hT
	}
	BF = m.G36
	BG = *(*int32)(unsafe.Add(a, uint32(BF)+44))
	BH = m.T0[BG].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	eA = BH
cI:
	if eA == 0 {
		goto cC
	}
	at = eA
	goto cG
hT:
	BI = m.G35
	if hA == BI {
		BJ = m.G35
		BK = *(*int32)(unsafe.Add(a, uint32(BJ)+44))
		BL = m.T0[BK].(func(*base.Module, int32) int32)(m, D)
		a = m.M
		eA = BL
		goto cI
	}
	BM = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[13])))
	BO = m.Env.PyObject_Format(m, D, BN)
	a = m.M
	eA = BO
	goto cI
hR:
	BT = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[14])))
	BU = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	pu = *(*int32)(unsafe.Add(a, uint32(BU)+72))
	if pu == 0 {
		goto hU
	}
	BV = m.T0[pu].(func(*base.Module, int32, int32) int32)(m, eB, pt)
	a = m.M
	ak = BV
hV:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ak
	if ak == 0 {
		cD = at
		goto n
	}
	hB = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	BX = m.G17
	if hB != BX {
		goto hW
	}
	hC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hC {
		pw = hC
		goto hX
	}
	pv = hC + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = pv
	pw = pv
hX:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ak
	eC = ak
	hD = pw
hY:
	if 1073741823 < hD {
		goto cJ
	}
	px = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = px
	if px != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	hE = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Ca = m.G17
	if hE != Ca {
		goto hZ
	}
	py = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < py {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = py + 1
h0:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = L
	eD = L
h1:
	Cm = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = Cn
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b2
	pz = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = at
	pA = *(*int32)(unsafe.Add(a, uint32(at)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = eC
	Co = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	Cp = *(*int32)(unsafe.Add(a, uint32(at)+8))
	Cq = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	Cr = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	eE = 25
	eF = 31
	eG = 2
	eH = 7
	pB = *(*int32)(unsafe.Add(a, uint32(eC)+16))
	pC = *(*int32)(unsafe.Add(a, uint32(eD)+16))
	a4 = Fn1794(m, b+448, 5, Co+Cp+Cq+Cr+1, pA<<(uint(eE)%32)>>(uint(eF)%32)+int32(uint32(pA)>>(uint(eG)%32))&eH|(pz<<(uint(eE)%32)>>(uint(eF)%32)+int32(uint32(pz)>>(uint(eG)%32))&eH)|(pB<<(uint(eE)%32)>>(uint(eF)%32)+int32(uint32(pB)>>(uint(eG)%32))&eH)|(pC<<(uint(eE)%32)>>(uint(eF)%32)+int32(uint32(pC)>>(uint(eG)%32))&eH))
	a = m.M
	if a4 == 0 {
		cD = at
		goto n
	}
	pD = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < pD {
		goto cK
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = pE
	if pE != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	pF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < pF {
		goto cL
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = pG
	if pG != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cL:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+508))
	pH = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < pH {
		goto cM
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = pI
	if pI != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	hG = *(*int32)(unsafe.Add(a, uint32(b)+504))
	pJ = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < pJ {
		goto cN
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = pK
	if pK != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	pL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if pL <= eI {
		goto cO
	}
	if eI <= pL>>1 {
		goto cO
	}
	pM = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pM {
		goto h2
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = pM + 1
h2:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eI + 1
	Cs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(Cs+eI<<2))) = a4
	goto cD
hU:
	BW = m.Env.PyObject_GetAttr(m, eB, pt)
	a = m.M
	ak = BW
	goto hV
hW:
	BY = m.G36
	if hB != BY {
		goto h3
	}
	BZ = m.G36
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)+44))
	B1 = m.T0[B0].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	dn = B1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dn
	if dn == 0 {
		cD = at
		goto n
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	eC = dn
	hD = B9
	goto hY
h3:
	B2 = m.G35
	if hB == B2 {
		B3 = m.G35
		B4 = *(*int32)(unsafe.Add(a, uint32(B3)+44))
		B5 = m.T0[B4].(func(*base.Module, int32) int32)(m, ak)
		a = m.M
		dn = B5
		goto cP
	}
	B6 = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[13])))
	B8 = m.Env.PyObject_Format(m, ak, B7)
	a = m.M
	dn = B8
	goto cP
hZ:
	Cb = m.G36
	if hE != Cb {
		goto h4
	}
	Cc = m.G36
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)+44))
	Ce = m.T0[Cd].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	do = Ce
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = do
	if do == 0 {
		cD = at
		goto n
	}
	eD = do
	goto h1
h4:
	Cf = m.G35
	if hE == Cf {
		Cg = m.G35
		Ch = *(*int32)(unsafe.Add(a, uint32(Cg)+44))
		Ci = m.T0[Ch].(func(*base.Module, int32) int32)(m, L)
		a = m.M
		do = Ci
		goto cQ
	}
	Cj = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[13])))
	Cl = m.Env.PyObject_Format(m, L, Ck)
	a = m.M
	do = Cl
	goto cQ
cO:
	Ct = m.Env.PyList_Append(m, f, a4)
	a = m.M
	if Ct != -1 {
		goto cD
	}
	eK = 0
	eL = a4
	eM = 192
	eN = dg
	eO = aR
	goto aw
cE:
	Cv = m.Env.PyList_Append(m, f, L)
	a = m.M
	if Cv != -1 {
		E = L
		K = aF
		g = V
		F = D
		B = aR
		d = W
		S = aJ
		goto e
	}
	hH = 194
	goto cv
hB:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = pW
	pZ = m.G1
	if ey != 0 {
		goto h5
	}
	p0 = 24710
h6:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = pZ + p0
	Cx = m.G25
	Cy = *(*int32)(unsafe.Add(a, uint32(Cx)))
	Cz = m.Env.PyErr_Format(m, Cy, pZ+49421, b+224)
	a = m.M
	aV = eP
	aW = 189
	aX = V
	aY = W
	goto d
h5:
	p0 = 98896
	goto h6
dR:
	CE = m.G5
	CF = m.G1
	if l1 == CE {
		goto cR
	}
	CG = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[29])))
	CH = m.G59
	if bD == CH {
		goto cR
	}
	if l1 != CG {
		goto h7
	}
cR:
	CI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(CI)+28))
	if eQ != 0 {
		goto h8
	}
	p4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p4 + 15973
	CJ = m.G15
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)))
	CL = m.Env.PyErr_Format(m, CK, p4+63452, b+80)
	a = m.M
	b9 = 0
	ca = 215
	goto j
dS:
	p2 = 0
	p3 = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if p2 <= p3 {
		rn = p3
		goto dT
	}
	b9 = p2
	ca = 211
	goto j
cS:
	X = rk
	Y = 0
	Z = rl
	aa = rm
	goto b
h7:
	Dx = m.G35
	if bD == Dx {
		goto v
	}
	if p1&16777216 != 0 {
		goto v
	}
	Dy = m.G35
	Dz = m.Env.PyType_IsSubtype(m, bD, Dy)
	a = m.M
	if Dz != 0 {
		goto v
	}
	qr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	DA = m.G52
	if qr == DA {
		goto v
	}
	DB = m.G52
	DC = m.Env.PyType_IsSubtype(m, qr, DB)
	a = m.M
	if DC == 0 {
		goto h9
	}
v:
	DD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(DD)+28))
	if eW != 0 {
		goto ia
	}
	qs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = qs + 15973
	DE = m.G15
	DF = *(*int32)(unsafe.Add(a, uint32(DE)))
	DG = m.Env.PyErr_Format(m, DF, qs+63452, b+16)
	a = m.M
	qt = 0
	a7 = qt
	a8 = qt
	a9 = 217
	goto g
h8:
	CM = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(CM)+uint32(_consts[30])))
	CN = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	p6 = *(*int32)(unsafe.Add(a, uint32(CN)+72))
	if p6 == 0 {
		goto ib
	}
	CO = m.T0[p6].(func(*base.Module, int32, int32) int32)(m, eQ, p5)
	a = m.M
	al = CO
ic:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = al
	bv = 0
	a5 = 215
	if al == bv {
		aK = a5
		aL = bv
		goto c
	}
	hN = *(*int32)(unsafe.Add(a, uint32(al)+4))
	CQ = m.G17
	if hN != CQ {
		goto id
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < p7 {
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = p7 + 1
ie:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = al
	b3 = al
ig:
	p8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < p8 {
		goto cT
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = p9
	if p9 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cT:
	C2 = m.G1
	dq = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if dq != 0 {
		goto ih
	}
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hO
	a7 = hO
	a8 = hO
	a9 = a5
	goto g
ib:
	CP = m.Env.PyObject_GetAttr(m, eQ, p5)
	a = m.M
	al = CP
	goto ic
id:
	CR = m.G36
	if hN != CR {
		goto ii
	}
	CS = m.G36
	CT = *(*int32)(unsafe.Add(a, uint32(CS)+44))
	CU = m.T0[CT].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	dp = CU
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dp
	if dp == 0 {
		aK = a5
		aL = bv
		goto c
	}
	b3 = dp
	goto ig
ii:
	CV = m.G35
	if hN == CV {
		CW = m.G35
		CX = *(*int32)(unsafe.Add(a, uint32(CW)+44))
		CY = m.T0[CX].(func(*base.Module, int32) int32)(m, al)
		a = m.M
		dp = CY
		goto cU
	}
	CZ = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[13])))
	C1 = m.Env.PyObject_Format(m, al, C0)
	a = m.M
	dp = C1
	goto cU
ih:
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[13])))
	C4 = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	C5 = m.G17
	if C4 != C5 {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dq
	eR = dq
ik:
	C6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(C6)+28))
	if eS != 0 {
		goto il
	}
	qa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = qa + 15973
	C7 = m.G15
	C8 = *(*int32)(unsafe.Add(a, uint32(C7)))
	C9 = m.Env.PyErr_Format(m, C8, qa+63452, b+96)
	a = m.M
	qb = 0
	X = qb
	Y = qb
	Z = a5
	aa = bv
	goto b
ij:
	hP = Fn1777(m, dq, C3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hP
	if hP == 0 {
		aK = a5
		aL = bv
		goto c
	}
	eR = hP
	goto ik
il:
	Da = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[14])))
	Db = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	qd = *(*int32)(unsafe.Add(a, uint32(Db)+72))
	if qd == 0 {
		goto im
	}
	Dc = m.T0[qd].(func(*base.Module, int32, int32) int32)(m, eS, qc)
	a = m.M
	am = Dc
in:
	if am == 0 {
		aK = a5
		aL = bv
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	De = m.G17
	if hQ != De {
		goto io
	}
	qe = *(*int32)(unsafe.Add(a, uint32(am)))
	if qe <= 1073741823 {
		goto ip
	}
	aS = am
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b3
	qh = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = eR
	qi = *(*int32)(unsafe.Add(a, uint32(eR)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = aS
	Dr = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	Ds = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	Dt = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	hS = 25
	hT = 31
	hU = 2
	hV = 7
	qj = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	hW = Fn1794(m, b+436, 3, Dr+Ds+Dt, qi<<(uint(hS)%32)>>(uint(hT)%32)+int32(uint32(qi)>>(uint(hU)%32))&hV|(qh<<(uint(hS)%32)>>(uint(hT)%32)+int32(uint32(qh)>>(uint(hU)%32))&hV)|(qj<<(uint(hS)%32)>>(uint(hT)%32)+int32(uint32(qj)>>(uint(hU)%32))&hV))
	a = m.M
	if hW == 0 {
		rk = aS
		rl = a5
		rm = bv
		goto cS
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < qk {
		goto cV
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ql
	if ql != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(b)+508))
	qm = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < qm {
		goto cW
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = qn
	if qn != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	qo = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < qo {
		goto cX
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = qp
	if qp != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cX:
	eV = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if eV != 0 {
		goto iq
	}
	a7 = 0
	a8 = hW
	a9 = a5
	goto g
im:
	Dd = m.Env.PyObject_GetAttr(m, eS, qc)
	a = m.M
	am = Dd
	goto in
cY:
	if 1073741823 < hR {
		aS = eU
		goto ax
	}
	qg = hR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qg
	if qg != 0 {
		aS = eU
		goto ax
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	aS = eU
	goto ax
io:
	Df = m.G36
	if hQ != Df {
		goto ir
	}
	Dg = m.G36
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)+44))
	Di = m.T0[Dh].(func(*base.Module, int32) int32)(m, am)
	a = m.M
	eT = Di
cZ:
	if eT != 0 {
		goto is
	}
	X = 0
	Y = am
	Z = a5
	aa = bv
	goto b
ip:
	qf = qe + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = qf
	eU = am
	hR = qf
	goto cY
ir:
	Dj = m.G35
	if hQ == Dj {
		Dk = m.G35
		Dl = *(*int32)(unsafe.Add(a, uint32(Dk)+44))
		Dm = m.T0[Dl].(func(*base.Module, int32) int32)(m, am)
		a = m.M
		eT = Dm
		goto cZ
	}
	Dn = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[13])))
	Dp = m.Env.PyObject_Format(m, am, Do)
	a = m.M
	eT = Dp
	goto cZ
is:
	Dq = *(*int32)(unsafe.Add(a, uint32(am)))
	eU = eT
	hR = Dq
	goto cY
iq:
	*(*int32)(unsafe.Add(a, uint32(eV)+16)) = hW
	Du = m.G31
	qq = *(*int32)(unsafe.Add(a, uint32(Du)))
	if 1073741823 < qq {
		goto it
	}
	Dv = m.G31
	*(*int32)(unsafe.Add(a, uint32(Dv))) = qq + 1
it:
	Dw = m.G31
	*(*int32)(unsafe.Add(a, uint32(eV)+20)) = Dw
	cb = eV
	cc = 0
	goto i
c0:
	X = 0
	Y = au
	Z = b4
	aa = bw
	goto b
c1:
	X = aT
	Y = au
	Z = b4
	aa = bw
	goto b
h9:
	Et = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Eu = int32(*(*uint8)(unsafe.Add(a, uint32(Et)+87)))
	if Eu&24 == 0 {
		goto iu
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(Ev)+28))
	if e2 != 0 {
		goto iv
	}
	qS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qS + 15973
	Ew = m.G15
	Ex = *(*int32)(unsafe.Add(a, uint32(Ew)))
	Ey = m.Env.PyErr_Format(m, Ex, qS+63452, b+48)
	a = m.M
	qT = 0
	a7 = qT
	a8 = qT
	a9 = 219
	goto g
ia:
	DH = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[31])))
	DI = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	qv = *(*int32)(unsafe.Add(a, uint32(DI)+72))
	if qv == 0 {
		goto iw
	}
	DJ = m.T0[qv].(func(*base.Module, int32, int32) int32)(m, eW, qu)
	a = m.M
	an = DJ
ix:
	bw = 0
	b4 = 217
	if an == bw {
		aK = b4
		aL = bw
		goto c
	}
	hY = *(*int32)(unsafe.Add(a, uint32(an)+4))
	DL = m.G17
	if hY != DL {
		goto iy
	}
	qw = *(*int32)(unsafe.Add(a, uint32(an)))
	if qw <= 1073741823 {
		goto iz
	}
	au = an
ay:
	DY = m.G1
	eZ = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if eZ == 0 {
		goto c0
	}
	DZ = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[13])))
	D0 = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	D1 = m.G17
	if D0 == D1 {
		aT = eZ
		goto iA
	}
	qz = Fn1777(m, eZ, DZ)
	a = m.M
	if qz == 0 {
		goto c0
	}
	aT = qz
iA:
	D2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(D2)+28))
	if e0 != 0 {
		goto iB
	}
	qA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = qA + 15973
	D3 = m.G15
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)))
	D5 = m.Env.PyErr_Format(m, D4, qA+63452, b+32)
	a = m.M
	X = aT
	Y = au
	Z = b4
	aa = bw
	goto b
iw:
	DK = m.Env.PyObject_GetAttr(m, eW, qu)
	a = m.M
	an = DK
	goto ix
c2:
	if 1073741823 < hZ {
		au = eY
		goto ay
	}
	qy = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = qy
	if qy != 0 {
		au = eY
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	au = eY
	goto ay
iy:
	DM = m.G36
	if hY != DM {
		goto iC
	}
	DN = m.G36
	DO = *(*int32)(unsafe.Add(a, uint32(DN)+44))
	DP = m.T0[DO].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	eX = DP
c3:
	if eX != 0 {
		goto iD
	}
	X = an
	Y = 0
	Z = b4
	aa = bw
	goto b
iz:
	qx = qw + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = qx
	eY = an
	hZ = qx
	goto c2
iC:
	DQ = m.G35
	if hY == DQ {
		DR = m.G35
		DS = *(*int32)(unsafe.Add(a, uint32(DR)+44))
		DT = m.T0[DS].(func(*base.Module, int32) int32)(m, an)
		a = m.M
		eX = DT
		goto c3
	}
	DU = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[13])))
	DW = m.Env.PyObject_Format(m, an, DV)
	a = m.M
	eX = DW
	goto c3
iD:
	DX = *(*int32)(unsafe.Add(a, uint32(an)))
	eY = eX
	hZ = DX
	goto c2
iB:
	D6 = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[14])))
	D7 = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	qC = *(*int32)(unsafe.Add(a, uint32(D7)+72))
	if qC == 0 {
		goto iE
	}
	D8 = m.T0[qC].(func(*base.Module, int32, int32) int32)(m, e0, qB)
	a = m.M
	ao = D8
iF:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ao
	if ao == 0 {
		goto c1
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	Ea = m.G17
	if h0 != Ea {
		goto iG
	}
	qD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qD {
		goto iH
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = qD + 1
iH:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ao
	e1 = ao
iI:
	qE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qE {
		goto c4
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = qF
	if qF != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = au
	qG = *(*int32)(unsafe.Add(a, uint32(au)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = aT
	qH = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = e1
	Em = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	En = *(*int32)(unsafe.Add(a, uint32(au)+8))
	Eo = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	h1 = 25
	h2 = 31
	h3 = 2
	h4 = 7
	qI = *(*int32)(unsafe.Add(a, uint32(e1)+16))
	qJ = Fn1794(m, b+436, 3, Em+En+Eo, qH<<(uint(h1)%32)>>(uint(h2)%32)+int32(uint32(qH)>>(uint(h3)%32))&h4|(qG<<(uint(h1)%32)>>(uint(h2)%32)+int32(uint32(qG)>>(uint(h3)%32))&h4)|(qI<<(uint(h1)%32)>>(uint(h2)%32)+int32(uint32(qI)>>(uint(h3)%32))&h4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = qJ
	if qJ != 0 {
		goto iJ
	}
	X = aT
	Y = au
	Z = b4
	aa = bw
	goto b
iE:
	D9 = m.Env.PyObject_GetAttr(m, e0, qB)
	a = m.M
	ao = D9
	goto iF
iG:
	Eb = m.G36
	if h0 != Eb {
		goto iK
	}
	Ec = m.G36
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)+44))
	Ee = m.T0[Ed].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	dr = Ee
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dr
	if dr == 0 {
		goto c1
	}
	e1 = dr
	goto iI
iK:
	Ef = m.G35
	if h0 == Ef {
		Eg = m.G35
		Eh = *(*int32)(unsafe.Add(a, uint32(Eg)+44))
		Ei = m.T0[Eh].(func(*base.Module, int32) int32)(m, ao)
		a = m.M
		dr = Ei
		goto c5
	}
	Ej = m.G1
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[13])))
	El = m.Env.PyObject_Format(m, ao, Ek)
	a = m.M
	dr = El
	goto c5
iJ:
	qK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < qK {
		goto c6
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = qL
	if qL != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
c6:
	qM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < qM {
		goto c7
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = qN
	if qN != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
c7:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+516))
	qO = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < qO {
		goto c8
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = qP
	if qP != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
c8:
	ds = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ds
	if ds == 0 {
		qQ = 0
		X = qQ
		Y = qQ
		Z = b4
		aa = bw
		goto b
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(ds)+16)) = Ep
	Eq = m.G31
	qR = *(*int32)(unsafe.Add(a, uint32(Eq)))
	if 1073741823 < qR {
		goto iL
	}
	Er = m.G31
	*(*int32)(unsafe.Add(a, uint32(Er))) = qR + 1
iL:
	Es = m.G31
	*(*int32)(unsafe.Add(a, uint32(ds)+20)) = Es
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = h6
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = h6
	cb = ds
	cc = h6
	goto i
iu:
	rh = 0
	ri = 220
	ik = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if ik != 0 {
		goto iM
	}
	a7 = rh
	a8 = 0
	a9 = ri
	goto g
iv:
	Ez = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[32])))
	EA = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	qV = *(*int32)(unsafe.Add(a, uint32(EA)+72))
	if qV == 0 {
		goto iN
	}
	EB = m.T0[qV].(func(*base.Module, int32, int32) int32)(m, e2, qU)
	a = m.M
	ap = EB
iO:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ap
	bx = 0
	a6 = 219
	if ap == bx {
		aK = a6
		aL = bx
		goto c
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ED = m.G17
	if h7 != ED {
		goto iP
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < h8 {
		qX = h8
		goto iQ
	}
	qW = h8 + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = qW
	qX = qW
iQ:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ap
	b5 = ap
	h9 = qX
iR:
	if 1073741823 < h9 {
		goto c9
	}
	qY = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = qY
	if qY != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
c9:
	EQ = m.G1
	du = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if du != 0 {
		goto iS
	}
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ia
	a7 = ia
	a8 = ia
	a9 = a6
	goto g
iN:
	EC = m.Env.PyObject_GetAttr(m, e2, qU)
	a = m.M
	ap = EC
	goto iO
iP:
	EE = m.G36
	if h7 != EE {
		goto iT
	}
	EF = m.G36
	EG = *(*int32)(unsafe.Add(a, uint32(EF)+44))
	EH = m.T0[EG].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	dt = EH
da:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dt
	if dt == 0 {
		aK = a6
		aL = bx
		goto c
	}
	EP = *(*int32)(unsafe.Add(a, uint32(ap)))
	b5 = dt
	h9 = EP
	goto iR
iT:
	EI = m.G35
	if h7 == EI {
		EJ = m.G35
		EK = *(*int32)(unsafe.Add(a, uint32(EJ)+44))
		EL = m.T0[EK].(func(*base.Module, int32) int32)(m, ap)
		a = m.M
		dt = EL
		goto da
	}
	EM = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[13])))
	EO = m.Env.PyObject_Format(m, ap, EN)
	a = m.M
	dt = EO
	goto da
iS:
	ER = *(*int32)(unsafe.Add(a, uint32(EQ)+uint32(_consts[13])))
	ES = *(*int32)(unsafe.Add(a, uint32(du)+4))
	ET = m.G17
	if ES != ET {
		goto iU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = du
	b6 = du
iV:
	EU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(EU)+28))
	if e3 != 0 {
		goto iW
	}
	qZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qZ + 15973
	EV = m.G15
	EW = *(*int32)(unsafe.Add(a, uint32(EV)))
	EX = m.Env.PyErr_Format(m, EW, qZ+63452, b+64)
	a = m.M
	q0 = 0
	X = q0
	Y = q0
	Z = a6
	aa = bx
	goto b
iU:
	ib = Fn1777(m, du, ER)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ib
	if ib == 0 {
		aK = a6
		aL = bx
		goto c
	}
	b6 = ib
	goto iV
iW:
	EY = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(EY)+uint32(_consts[14])))
	EZ = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	q2 = *(*int32)(unsafe.Add(a, uint32(EZ)+72))
	if q2 == 0 {
		goto iX
	}
	E0 = m.T0[q2].(func(*base.Module, int32, int32) int32)(m, e3, q1)
	a = m.M
	aq = E0
iY:
	if aq == 0 {
		aK = a6
		aL = bx
		goto c
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	E2 = m.G17
	if ic != E2 {
		goto iZ
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if q3 <= 1073741823 {
		goto i0
	}
	aU = aq
az:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b5
	q6 = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b6
	q7 = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = aU
	Ff = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	Fg = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	Fh = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ie = 25
	ig = 31
	ih = 2
	ii = 7
	q8 = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	ij = Fn1794(m, b+436, 3, Ff+Fg+Fh, q7<<(uint(ie)%32)>>(uint(ig)%32)+int32(uint32(q7)>>(uint(ih)%32))&ii|(q6<<(uint(ie)%32)>>(uint(ig)%32)+int32(uint32(q6)>>(uint(ih)%32))&ii)|(q8<<(uint(ie)%32)>>(uint(ig)%32)+int32(uint32(q8)>>(uint(ih)%32))&ii))
	a = m.M
	if ij != 0 {
		goto i1
	}
	X = 0
	Y = aU
	Z = a6
	aa = bx
	goto b
iX:
	E1 = m.Env.PyObject_GetAttr(m, e3, q1)
	a = m.M
	aq = E1
	goto iY
db:
	if 1073741823 < id {
		aU = e5
		goto az
	}
	q5 = id + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = q5
	if q5 != 0 {
		aU = e5
		goto az
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	aU = e5
	goto az
iZ:
	E3 = m.G36
	if ic != E3 {
		goto i2
	}
	E4 = m.G36
	E5 = *(*int32)(unsafe.Add(a, uint32(E4)+44))
	E6 = m.T0[E5].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	e4 = E6
dc:
	if e4 == 0 {
		rk = aq
		rl = a6
		rm = bx
		goto cS
	}
	Fe = *(*int32)(unsafe.Add(a, uint32(aq)))
	e5 = e4
	id = Fe
	goto db
i0:
	q4 = q3 + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = q4
	e5 = aq
	id = q4
	goto db
i2:
	E7 = m.G35
	if ic == E7 {
		E8 = m.G35
		E9 = *(*int32)(unsafe.Add(a, uint32(E8)+44))
		Fa = m.T0[E9].(func(*base.Module, int32) int32)(m, aq)
		a = m.M
		e4 = Fa
		goto dc
	}
	Fb = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[13])))
	Fd = m.Env.PyObject_Format(m, aq, Fc)
	a = m.M
	e4 = Fd
	goto dc
i1:
	q9 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < q9 {
		goto dd
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ra
	if ra != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	rb = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < rb {
		goto de
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = rc
	if rc != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	rd = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < rd {
		goto df
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = re
	if re != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
df:
	e6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e6 == 0 {
		rf = 0
		X = ij
		Y = rf
		Z = a6
		aa = rf
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e6)+16)) = ij
	Fi = m.G31
	rg = *(*int32)(unsafe.Add(a, uint32(Fi)))
	if 1073741823 < rg {
		goto i3
	}
	Fj = m.G31
	*(*int32)(unsafe.Add(a, uint32(Fj))) = rg + 1
i3:
	Fk = m.G31
	*(*int32)(unsafe.Add(a, uint32(e6)+20)) = Fk
	cb = e6
	cc = 0
	goto i
iM:
	e7 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e7 == 0 {
		a7 = rh
		a8 = ik
		a9 = ri
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e7)+16)) = ik
	Fl = m.G31
	rj = *(*int32)(unsafe.Add(a, uint32(Fl)))
	if 1073741823 < rj {
		goto i4
	}
	Fm = m.G31
	*(*int32)(unsafe.Add(a, uint32(Fm))) = rj + 1
i4:
	Fn = m.G31
	*(*int32)(unsafe.Add(a, uint32(e7)+20)) = Fn
	cb = e7
	cc = 0
	goto i
dU:
	Fr = m.G1
	e8 = 0
	by = 213
	e9 = m.Env.PyObject_Str(m, h)
	a = m.M
	if e9 == e8 {
		aK = by
		aL = e8
		goto c
	}
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[13])))
	Ft = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	Fu = m.G17
	if Ft != Fu {
		goto i5
	}
	av = e9
i6:
	Fv = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(Fv)+uint32(_consts[18])))
	Fw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	rs = *(*int32)(unsafe.Add(a, uint32(Fw)+72))
	if rs == 0 {
		goto i7
	}
	Fx = m.T0[rs].(func(*base.Module, int32, int32) int32)(m, j, rr)
	a = m.M
	bz = Fx
i8:
	if bz != 0 {
		goto i9
	}
	X = 0
	Y = av
	Z = by
	aa = e8
	goto b
i5:
	rq = Fn1777(m, e9, Fs)
	a = m.M
	if rq == 0 {
		aK = by
		aL = e8
		goto c
	}
	av = rq
	goto i6
i7:
	Fy = m.Env.PyObject_GetAttr(m, j, rr)
	a = m.M
	bz = Fy
	goto i8
i9:
	rt = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[33])))
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[34])))
	if ru < 1 {
		goto dg
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(fa)+16))
	if Fz != 32 {
		goto dg
	}
	rv = m.G1
	rw = ru + -1
	*(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[34]))) = rw
	b7 = *(*int32)(unsafe.Add(a, uint32(rv+785300+rw<<2)+1908))
	fK = 0
	*(*int64)(unsafe.Add(a, uint32(b7)+24)) = fK
	*(*int64)(unsafe.Add(a, uint32(b7)+16)) = fK
	*(*int64)(unsafe.Add(a, uint32(b7)+8)) = fK
	*(*int64)(unsafe.Add(a, uint32(b7))) = fK
	FA = m.Env.PyObject_Init(m, b7, fa)
	a = m.M
	m.Env.PyObject_GC_Track(m, b7)
	a = m.M
	bA = b7
ja:
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = c
	rB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rB {
		goto jb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = rB + 1
jb:
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = l1
	rC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < rC {
		goto jc
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = rC + 1
jc:
	FC = m.G2
	dv = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[35])))
	FE = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[36])))
	FF = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[37])))
	FG = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[38])))
	FH = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[39])))
	cE = Fn1796(m, FD, FC+833, FE, bA, FF, FG, FH)
	a = m.M
	if cE == 0 {
		dw = bA
		goto aA
	}
	rD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rD {
		goto dh
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = rE
	if rE != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cE
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = im
	cF = Fn1637(m, bz, b+452, -2147483647, im)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cF
	if cF == 0 {
		r3 = bz
		r4 = av
		r5 = by
		r6 = 0
		r7 = im
		goto aN
	}
	rK = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < rK {
		goto di
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = rL
	if rL != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
di:
	rM = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < rM {
		goto dj
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = rN
	if rN != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
dj:
	FI = m.G1
	dx = m.Env.PyObject_Str(m, cF)
	a = m.M
	if dx != 0 {
		goto jd
	}
	rO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = rO
	a7 = rO
	a8 = av
	a9 = by
	goto g
aA:
	rF = 213
	rG = m.G1
	Fn1639(m, rG+27774, rF, rG+787)
	a = m.M
	rH = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < rH {
		goto dk
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = rI
	if rI != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
dk:
	rJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = rJ
	X = bz
	Y = av
	Z = rF
	aa = rJ
	goto b
dg:
	FB = *(*int32)(unsafe.Add(a, uint32(fa)+152))
	rx = m.T0[FB].(func(*base.Module, int32, int32) int32)(m, fa, 0)
	a = m.M
	if rx != 0 {
		bA = rx
		goto ja
	}
	ry = m.G5
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	if 1073741823 < rz {
		dw = ry
		goto aA
	}
	rA = m.G5
	*(*int32)(unsafe.Add(a, uint32(rA))) = rz + 1
	dw = rA
	goto aA
jd:
	FJ = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[13])))
	FK = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	FL = m.G17
	if FK != FL {
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dx
	b8 = dx
jf:
	rP = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < rP {
		goto dl
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = rQ
	if rQ != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
dl:
	rR = m.G1
	FM = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = FM
	FN = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = FN
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = av
	rS = *(*int32)(unsafe.Add(a, uint32(av)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = b8
	FO = *(*int32)(unsafe.Add(a, uint32(av)+8))
	FP = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	io = 2
	rT = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	rU = 25
	rV = 31
	rW = 7
	ip = Fn1794(m, b+480, 4, FO+FP+io, rT<<(uint(rU)%32)>>(uint(rV)%32)+int32(uint32(rT)>>(uint(io)%32))&rW|(rS<<(uint(rU)%32)>>(uint(rV)%32)+int32(uint32(rS)>>(uint(io)%32))&rW))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ip
	if ip == 0 {
		b9 = av
		ca = by
		goto j
	}
	rX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < rX {
		goto dm
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rY
	if rY != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
dm:
	rZ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < rZ {
		goto dn
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = r0
	if r0 != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
dn:
	dy = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dy
	if dy != 0 {
		goto dP
	}
	b9 = 0
	ca = by
	goto j
je:
	in = Fn1777(m, dx, FJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = in
	if in == 0 {
		b9 = av
		ca = by
		goto j
	}
	b8 = in
	goto jf
}
func Fn3771(m *base.Module, l0 int32) int32 {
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
	kq = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[42])))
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
	m.Env.PyErr_SetString(m, BA, By+93791)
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
	*(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[42]))) = l0
	dz = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[43]))) = dz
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
	kv = m.Env.PyImport_AddModuleRef(m, ku+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[44]))) = kv
	if kv == 0 {
		S = aj
		goto h
	}
	kw = m.G1
	kx = m.Env.PyImport_AddModuleRef(m, kw+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[45]))) = kx
	if kx == 0 {
		S = aj
		goto h
	}
	ky = 0
	eE = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[42])))
	BC = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[44])))
	BD = m.Env.PyObject_SetAttrString(m, BB, eE+83040, BC)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eG + 16963
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eG + 50801
	kA = b + 80
	BF = m.Env.PyOS_snprintf(m, kA, int32(200), eG+74492, b+kz)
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
	Br = *(*int32)(unsafe.Add(a, uint32(Yw)+uint32(_consts[42])))
	if Br == 0 {
		goto cZ
	}
	Yx = m.G1
	Yy = *(*int32)(unsafe.Add(a, uint32(Yx)+uint32(_consts[43])))
	if kn^1|base.B2i32(Yy == 0) != 0 {
		eD = Br
		goto c0
	}
	ko = m.G1
	Fn3792(m, ko+16958, km, ko+969)
	a = m.M
	Bs = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[42])))
	if Bs == 0 {
		goto k
	}
	eD = Bs
c0:
	Yz = m.G1
	*(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[42]))) = 0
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
	YF = *(*int32)(unsafe.Add(a, uint32(YE)+uint32(_consts[42])))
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
	*(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[46]))) = kB
	if kB == eJ {
		ag = eJ
		ah = aj
		goto i
	}
	eK = 0
	kC = m.G1
	kD = m.Env.PyBytes_FromStringAndSize(m, kC+98896, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[47]))) = kD
	if kD == eK {
		ag = eK
		ah = aj
		goto i
	}
	eL = 0
	kE = m.G1
	kF = m.Env.PyUnicode_FromStringAndSize(m, kE+98896, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[48]))) = kF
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
	BJ = int32(*(*uint8)(unsafe.Add(a, uint32(BI+330224+eN))))
	bo = kH
	dA = BJ | 65280
	a9 = eN + 1
c4:
	if dA&1 == 0 {
		goto c5
	}
	BK = m.G1
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(BK+330224+a9))))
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
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(BP+328016+dE))))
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
	kK = BM + 330224 + a9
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
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(BN+330224+a9+2))))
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
	m.Env.PyErr_SetString(m, Yv, Yt+73750)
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
	BT = int32(*(*uint16)(unsafe.Add(a, uint32(kS+329920+dH+300))))
	kT = BT & 511
	kU = m.Env.PyBytes_FromStringAndSize(m, bz+eV, kT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kS+802388+dH+2788))) = kU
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
	*(*int32)(unsafe.Add(a, uint32(BS+802388+dE+588))) = dG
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
	BV = *(*int32)(unsafe.Add(a, uint32(BU+802388+eW)))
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
	*(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[49]))) = k3
	if k3 == eY {
		ag = eY
		ah = eX
		goto i
	}
	BY = m.G1
	k4 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[50]))) = k4
	if k4 == 0 {
		S = eX
		goto h
	}
	bp = 1
	BZ = m.G1
	k5 = m.Env.PyLong_FromLong(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[51]))) = k5
	if k5 == 0 {
		S = bp
		goto h
	}
	B0 = m.G1
	k6 = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[52]))) = k6
	if k6 == 0 {
		S = bp
		goto h
	}
	B1 = m.G1
	k7 = m.Env.PyLong_FromLong(m, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[53]))) = k7
	if k7 == 0 {
		S = bp
		goto h
	}
	B2 = m.G1
	k8 = m.Env.PyLong_FromLong(m, int32(4096))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[54]))) = k8
	if k8 == 0 {
		S = bp
		goto h
	}
	B3 = m.G1
	k9 = m.Env.PyLong_FromLong(m, int32(262144))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[55]))) = k9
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
	lc = Fn3772(m, 0, lb+673520, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[56]))) = lc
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
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[56])))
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
	lh = Fn3772(m, lf, lg+673608, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[57]))) = lh
	if lh == e0 {
		goto dn
	}
	li = m.G1
	lj = 0
	lk = Fn3772(m, lj, li+673628, lj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[58]))) = lk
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
	bD = m.Env.PyUnicode_FromStringAndSize(m, Cd+89535, int32(9))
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
	*(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[59]))) = lo
dp:
	Ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ch != 0 {
		u = bC
		goto d
	}
	Ci = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[60])))
	if Cj == 0 {
		goto R
	}
	ls = 0
	e1 = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[42])))
	Cl = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[61])))
	Cm = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[62])))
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
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[56])))
	lf = B9
	goto M
d:
	ke = u
	kf = 1
	goto N
m:
	lr = 1
	Cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[59]))) = lr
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
	Cp = m.Env.PyDict_GetItemString(m, e2, Co+16963)
	a = m.M
	if Cp != 0 {
		goto dq
	}
	lt = 0
	lu = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[42])))
	Cr = m.Env.PyDict_SetItemString(m, e2, lu+16963, Cq)
	a = m.M
	if Cr < lt {
		u = lt
		goto d
	}
dq:
	lv = 0
	Cs = Fn3773(m)
	a = m.M
	if Cs < lv {
		u = lv
		goto d
	}
	lw = 0
	Ct = Fn3774(m)
	a = m.M
	if Ct < lw {
		u = lw
		goto d
	}
	lx = 0
	Cu = Fn3775(m)
	a = m.M
	if Cu < lx {
		u = lx
		goto d
	}
	ly = 0
	Cv = Fn3776(m)
	a = m.M
	if Cv < ly {
		u = ly
		goto d
	}
	lz = 0
	Cw = Fn3777(m)
	a = m.M
	if Cw < lz {
		u = lz
		goto d
	}
	lA = 0
	Cx = Fn3778(m)
	a = m.M
	if Cx < lA {
		u = lA
		goto d
	}
	lB = 0
	Cy = Fn3779(m)
	a = m.M
	if Cy < lB {
		u = lB
		goto d
	}
	lC = 0
	Cz = Fn3780(m)
	a = m.M
	if Cz < lC {
		u = lC
		goto d
	}
	lD = 0
	CA = Fn3781(m)
	a = m.M
	if CA < lD {
		u = lD
		goto d
	}
	lE = 0
	CB = Fn3782(m)
	a = m.M
	if CB < lE {
		u = lE
		goto d
	}
	lF = 0
	CC = Fn3783(m)
	a = m.M
	if CC < lF {
		u = lF
		goto d
	}
	lG = 0
	CD = Fn3784(m)
	a = m.M
	if CD < lG {
		u = lG
		goto d
	}
	lH = 0
	CE = Fn3785(m)
	a = m.M
	if CE < lH {
		u = lH
		goto d
	}
	lI = 0
	CF = Fn3786(m)
	a = m.M
	if CF < lI {
		u = lI
		goto d
	}
	lJ = 0
	CG = Fn3787(m)
	a = m.M
	if CG < lJ {
		u = lJ
		goto d
	}
	lK = 0
	v = 1
	CH = Fn3788(m)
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
	CI = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[43])))
	CJ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[63])))
	CK = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[64])))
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
	CN = *(*int32)(unsafe.Add(a, uint32(CM)+uint32(_consts[65])))
	dI = Fn3789(m, CN, bq, bq, bq, bq)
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
	CO = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[43])))
	CP = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[65])))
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
	CS = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[66])))
	dJ = Fn3789(m, CS, ba, ba, ba, ba)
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
	CT = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[43])))
	CU = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[66])))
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
	CX = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[67])))
	dK = Fn3789(m, CX, bb, bb, bb, bb)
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
	CY = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[43])))
	CZ = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[67])))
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
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[68])))
	dL = Fn3789(m, C2, bc, bc, bc, bc)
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
	C3 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[43])))
	C4 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[68])))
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
	C7 = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[69])))
	dM = Fn3789(m, C7, bd, bd, bd, bd)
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
	C8 = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[43])))
	C9 = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[69])))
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
	Dc = *(*int32)(unsafe.Add(a, uint32(Db)+uint32(_consts[70])))
	dN = Fn3789(m, Dc, be, be, be, be)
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
	Dd = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[43])))
	De = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[70])))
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
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[71])))
	dO = Fn3789(m, Dh, bf, bf, bf, bf)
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
	Di = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[43])))
	Dj = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[71])))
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
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[72])))
	dP = Fn3789(m, Dm, bg, bg, bg, bg)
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
	Dn = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[43])))
	Do = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[72])))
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
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[73])))
	dQ = Fn3789(m, Dr, bh, bh, bh, bh)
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
	Ds = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[43])))
	Dt = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[73])))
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
	Fn3790(m, bF, b+76, b+68, b+64)
	a = m.M
	Dv = m.G1
	Dw = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[74])))
	fd = Fn3789(m, Dw, br, br, br, br)
	a = m.M
	if fd == br {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fd
	mx = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[43])))
	Dy = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[74])))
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
	Fn3770(m, DA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ff
	DB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3770(m, DB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ff
	DC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn3770(m, DC)
	a = m.M
ds:
	fh = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = DU
	bG = 1
	DV = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[76])))
	DW = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[77])))
	dS = Fn3789(m, DV, b+80, bG, DW, bG)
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
	mB = *(*int32)(unsafe.Add(a, uint32(DX)+uint32(_consts[75])))
	fk = Fn3795(m, dS, mB)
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
	DZ = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[43])))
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
	D1 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D1
	bH = 1
	D2 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[76])))
	D3 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[77])))
	dU = Fn3789(m, D2, b+80, bH, D3, bH)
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
	mH = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[78])))
	fq = Fn3795(m, dU, mH)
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
	D6 = *(*int32)(unsafe.Add(a, uint32(D5)+uint32(_consts[43])))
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
	D8 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D8
	bI = 1
	D9 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[76])))
	Ea = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[77])))
	dW = Fn3789(m, D9, b+80, bI, Ea, bI)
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
	mN = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[79])))
	fw = Fn3795(m, dW, mN)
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
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)+uint32(_consts[43])))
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
	Ef = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ef
	bJ = 1
	Eg = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[76])))
	Eh = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[77])))
	dY = Fn3789(m, Eg, b+80, bJ, Eh, bJ)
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
	mT = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[80])))
	fC = Fn3795(m, dY, mT)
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
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[43])))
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
	Em = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Em
	bK = 1
	En = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[76])))
	Eo = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[77])))
	d0 = Fn3789(m, En, b+80, bK, Eo, bK)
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
	mZ = *(*int32)(unsafe.Add(a, uint32(Ep)+uint32(_consts[81])))
	fI = Fn3795(m, d0, mZ)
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
	Er = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[43])))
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
	Et = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Et
	bL = 1
	Eu = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[76])))
	Ev = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[77])))
	d2 = Fn3789(m, Eu, b+80, bL, Ev, bL)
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
	m5 = *(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[82])))
	fO = Fn3795(m, d2, m5)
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
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[43])))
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
	EA = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = EA
	bM = 1
	EB = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[76])))
	EC = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[77])))
	d4 = Fn3789(m, EB, b+80, bM, EC, bM)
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
	nb = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[83])))
	fU = Fn3795(m, d4, nb)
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
	EF = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[43])))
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
	EH = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = EH
	bN = 1
	EI = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[76])))
	EJ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[77])))
	d6 = Fn3789(m, EI, b+80, bN, EJ, bN)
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
	nh = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[84])))
	f0 = Fn3795(m, d6, nh)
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
	EM = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[43])))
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
	EO = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = EO
	A = 1
	EP = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[86])))
	EQ = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[87])))
	d8 = Fn3789(m, EP, b+80, A, EQ, A)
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
	nn = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[85])))
	f6 = Fn3795(m, d8, nn)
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
	ET = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[43])))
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
	EW = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[71])))
	bO = Fn3796(m, EW)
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
	nu = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[71])))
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
	E3 = *(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[88])))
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
	E6 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[43])))
	E7 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[89])))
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
	Fa = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[89])))
	ak = Fn3796(m, Fa)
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
	Fn3790(m, bQ, b+64, b+68, b+76)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Fg = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[69])))
	bR = Fn3796(m, Fh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	if bR != 0 {
		goto dA
	}
	Fi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ec = Fi
x:
	Fn3770(m, ec)
	a = m.M
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bS
	Fy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3770(m, Fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	Fz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3770(m, Fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS
	FA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3770(m, FA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bS
	FB = m.G63
	FC = *(*int32)(unsafe.Add(a, uint32(FB)))
	FD = Fn3791(m, bQ, FC)
	a = m.M
	if FD != 0 {
		goto dB
	}
	n0 = 37
dC:
	FI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	FJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	FK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3794(m, bQ, FI, FJ, FK)
	a = m.M
	P = bS
	Q = n0
	R = A
	goto j
ab:
	DD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3770(m, DD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	DE = m.G3
	DF = *(*int32)(unsafe.Add(a, uint32(DE)))
	DG = Fn3791(m, bF, DF)
	a = m.M
	if DG != 0 {
		goto dD
	}
	mA = 19
dE:
	DL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	DM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	DN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn3794(m, bF, DL, DM, DN)
	a = m.M
	P = 0
	Q = mA
	R = v
	goto j
dF:
	DO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3770(m, DO)
	a = m.M
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fg
	DP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3770(m, DP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fg
	DQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3770(m, DQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fg
	DR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	DS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	DT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn3794(m, bF, DR, DS, DT)
	a = m.M
	goto ds
dD:
	dR = m.G1
	Fn3792(m, dR+16963, 19, dR+969)
	a = m.M
	Fn3793(m, bF, b+72, b+60, b+56)
	a = m.M
	DH = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[43])))
	DI = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[74])))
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
	Fn3807(m, WR, a7)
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
	WS = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[43])))
	WT = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[90])))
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
	FR = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[91])))
	FS = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[92])))
	FT = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[43])))
	FU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[93])))
	gj = Fn3798(m, bT+672144, n1, FR, FS, FT, FU)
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
	FW = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[43])))
	FX = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[91])))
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
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[75])))
	bU = Fn3796(m, F1)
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
	n7 = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[94])))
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
	of = Fn3799(m, bj)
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
	gm = Fn3800(m, F6)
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
	oi = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[95])))
	F8 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[92])))
	F9 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[96])))
	gq = Fn3801(m, gm, F7, oi, oi, F8, F9)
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
	nO = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[97])))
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
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Fp
	Fq = Fn3797(m, bs, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Fq
	Fr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3770(m, Fr)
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
	Fs = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[43])))
	Ft = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[98])))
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
	Fn3770(m, Fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eb
	Fw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3770(m, Fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eb
	Fx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3770(m, Fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eb
	goto w
dP:
	FL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3770(m, FL)
	a = m.M
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gi
	FM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3770(m, FM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gi
	FN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3770(m, FN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gi
	FO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	FP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	FQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3794(m, bQ, FO, FP, FQ)
	a = m.M
	goto w
dB:
	ed = m.G1
	Fn3792(m, ed+16963, 37, ed+969)
	a = m.M
	Fn3793(m, bQ, b+60, b+52, b+56)
	a = m.M
	FE = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[43])))
	FF = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[89])))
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
	w6 = *(*int32)(unsafe.Add(a, uint32(Tf)+uint32(_consts[99])))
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
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[100])))
	Pw = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[92])))
	ui = 0
	h = Fn3801(m, hJ, ab, uh, uh, Pw, ui)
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
	Py = m.Env.PyDict_SetItemString(m, h, Px+83216, hM)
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
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[55])))
	up = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[101])))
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
	Gc = m.Env.PyDict_SetItemString(m, gq, Gb+83216, gr)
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
	Ge = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[102])))
	Gf = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[92])))
	Gg = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[43])))
	Gh = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[103])))
	L = Fn3798(m, bX+672160, gs, Ge, Gf, Gg, Gh)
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
	gt = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[104])))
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
	op = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[105])))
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
	Gs = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[106])))
	Gt = m.G5
	Gu = m.Env.PyDict_SetItem(m, N, Gs, Gt)
	a = m.M
	if Gu < ou {
		ey = ou
		goto n
	}
	ov = 0
	Gv = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[107])))
	Gx = m.G5
	Gy = m.Env.PyDict_SetItem(m, N, Gw, Gx)
	a = m.M
	if Gy < ov {
		ey = ov
		goto n
	}
	ow = 0
	Gz = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[108])))
	GB = m.G5
	GC = m.Env.PyDict_SetItem(m, N, GA, GB)
	a = m.M
	if GC < ow {
		ey = ow
		goto n
	}
	gw = 0
	bY = m.G1
	GD = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[109])))
	GE = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[92])))
	GF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[43])))
	GG = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[110])))
	O = Fn3798(m, bY+672176, gw, GD, GE, GF, GG)
	a = m.M
	if O == gw {
		ey = gw
		goto n
	}
	GH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	GI = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[104])))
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
	oy = *(*int32)(unsafe.Add(a, uint32(GL)+uint32(_consts[111])))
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
	GO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[112])))
	GP = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[92])))
	GQ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[43])))
	GR = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[113])))
	w = Fn3798(m, b0+672192, oD, GO, GP, GQ, GR)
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
	GU = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[114])))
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
	GW = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[78])))
	al = Fn3796(m, GW)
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
	oF = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[115])))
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
	Hc = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[78])))
	am = Fn3796(m, Hc)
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
	oJ = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[116])))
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
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = Hi + 2111
	gC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Hj = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	Hk = m.G9
	Hl = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[117])))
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
	Ho = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[118])))
	Hp = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[92])))
	Hq = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[43])))
	Hr = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[119])))
	T = Fn3798(m, b2+672208, oT, Ho, Hp, Hq, Hr)
	a = m.M
	if T == oT {
		o = oS
		p = i
		goto b
	}
	Hs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	Ht = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[120])))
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
	oV = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[121])))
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
	Hz = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[122])))
	HA = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[92])))
	HB = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[43])))
	HC = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[123])))
	U = Fn3798(m, b3+672224, o1, Hz, HA, HB, HC)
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
	o2 = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[124])))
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
	HL = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[125])))
	HM = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[92])))
	HN = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[43])))
	HO = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[126])))
	an = Fn3798(m, b4+672240, o8, HL, HM, HN, HO)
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
	o9 = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[127])))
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
	HV = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[128])))
	HW = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[92])))
	HX = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[43])))
	HY = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[129])))
	ao = Fn3798(m, b5+672256, pf, HV, HW, HX, HY)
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
	pg = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[130])))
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
	H5 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[131])))
	H6 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[92])))
	H7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[43])))
	H8 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[132])))
	ap = Fn3798(m, b6+672272, pm, H5, H6, H7, H8)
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
	pn = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[133])))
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
	If = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[134])))
	Ig = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[92])))
	Ih = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[43])))
	Ii = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[135])))
	aq = Fn3798(m, b7+672288, pt, If, Ig, Ih, Ii)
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
	pu = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[136])))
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
	Ip = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[137])))
	Iq = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[92])))
	Ir = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[43])))
	Is = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[138])))
	ar = Fn3798(m, b8+672304, pA, Ip, Iq, Ir, Is)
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
	pB = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[139])))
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
	Iz = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[140])))
	IA = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[92])))
	IB = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[43])))
	IC = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[141])))
	x = Fn3798(m, b9+672320, pG, Iz, IA, IB, IC)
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
	IF = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[114])))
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
	IH = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[78])))
	as = Fn3796(m, IH)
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
	pI = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[115])))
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
	IO = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[78])))
	at = Fn3796(m, IO)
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
	pM = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[116])))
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
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = IU + 2112
	gO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	IV = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	IW = m.G9
	IX = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[142])))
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
	I0 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[143])))
	I1 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[92])))
	I2 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[43])))
	I3 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[144])))
	y = Fn3798(m, cb+672336, pV, I0, I1, I2, I3)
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
	I6 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[114])))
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
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[78])))
	au = Fn3796(m, I8)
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
	pX = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[115])))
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
	Jf = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[78])))
	av = Fn3796(m, Jf)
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
	p1 = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[116])))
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
	*(*int32)(unsafe.Add(a, uint32(y)+72)) = Jl + 2113
	gS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Jm = *(*int32)(unsafe.Add(a, uint32(gS)+4))
	Jn = m.G9
	Jo = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[145])))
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
	Jr = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[146])))
	Js = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[92])))
	Jt = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[43])))
	Ju = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[147])))
	z = Fn3798(m, cd+672352, 8, Jr, Js, Jt, Ju)
	a = m.M
	if z == 0 {
		J = gT
		goto g
	}
	Jv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	ce = 0
	Jw = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[114])))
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
	Jz = *(*int32)(unsafe.Add(a, uint32(Jy)+uint32(_consts[78])))
	aw = Fn3796(m, Jz)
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
	qb = *(*int32)(unsafe.Add(a, uint32(JA)+uint32(_consts[115])))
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
	JG = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[78])))
	ax = Fn3796(m, JG)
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
	qf = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[116])))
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
	*(*int32)(unsafe.Add(a, uint32(z)+72)) = JM + 2114
	gW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	JN = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	JO = m.G9
	JP = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[148])))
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
	JS = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[149])))
	JT = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[92])))
	JU = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[43])))
	JV = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[150])))
	ay = Fn3798(m, cf+672368, qp, JS, JT, JU, JV)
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
	qq = *(*int32)(unsafe.Add(a, uint32(JZ)+uint32(_consts[151])))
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
	J3 = *(*int32)(unsafe.Add(a, uint32(J2)+uint32(_consts[108])))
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
	J6 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[152])))
	J7 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[92])))
	J8 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[43])))
	J9 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[153])))
	W = Fn3798(m, cg+672384, qw, J6, J7, J8, J9)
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
	qx = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[154])))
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
	Kg = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[155])))
	Kh = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[92])))
	Ki = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[43])))
	Kj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[156])))
	az = Fn3798(m, ci+672400, gZ, Kg, Kh, Ki, Kj)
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
	qD = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[157])))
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
	Kr = *(*int32)(unsafe.Add(a, uint32(Kq)+uint32(_consts[108])))
	Ks = m.G5
	Kt = m.Env.PyDict_SetItem(m, aA, Kr, Ks)
	a = m.M
	if Kt < qI {
		A3 = qI
		goto aA
	}
	g2 = 0
	cj = m.G1
	Ku = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[158])))
	Kv = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[92])))
	Kw = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[43])))
	Kx = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[159])))
	X = Fn3798(m, cj+672416, g2, Ku, Kv, Kw, Kx)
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
	qJ = *(*int32)(unsafe.Add(a, uint32(KB)+uint32(_consts[160])))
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
	KE = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[161])))
	KF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[92])))
	KG = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[43])))
	KH = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[162])))
	aB = Fn3798(m, cl+672432, qP, KE, KF, KG, KH)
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
	qQ = *(*int32)(unsafe.Add(a, uint32(KL)+uint32(_consts[163])))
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
	KO = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[164])))
	KP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[92])))
	KQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[43])))
	KR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[165])))
	aC = Fn3798(m, cm+672448, qW, KO, KP, KQ, KR)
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
	qX = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[166])))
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
	KY = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[167])))
	KZ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[92])))
	K0 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[43])))
	K1 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[168])))
	aD = Fn3798(m, cn+672464, q3, KY, KZ, K0, K1)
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
	q4 = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[169])))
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
	K8 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[170])))
	K9 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[92])))
	La = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[43])))
	Lb = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[171])))
	aE = Fn3798(m, co+672480, ra, K8, K9, La, Lb)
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
	rb = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[172])))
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
	Li = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[173])))
	Lj = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[92])))
	Lk = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[43])))
	Ll = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[174])))
	aF = Fn3798(m, cp+672496, rh, Li, Lj, Lk, Ll)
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
	ri = *(*int32)(unsafe.Add(a, uint32(Lp)+uint32(_consts[175])))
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
	Ls = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[176])))
	Lt = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[92])))
	Lu = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[43])))
	Lv = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[177])))
	aG = Fn3798(m, cq+672512, 8, Ls, Lt, Lu, Lv)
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
	ro = *(*int32)(unsafe.Add(a, uint32(Lz)+uint32(_consts[178])))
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
	LC = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[179])))
	LD = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[92])))
	LE = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[43])))
	LF = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[180])))
	Y = Fn3798(m, cr+672528, ru, LC, LD, LE, LF)
	a = m.M
	if Y == ru {
		o = rt
		p = i
		goto b
	}
	LG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	LH = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(LH)+uint32(_consts[104])))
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
	rw = *(*int32)(unsafe.Add(a, uint32(LK)+uint32(_consts[181])))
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
	LN = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[182])))
	LO = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[92])))
	LP = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[43])))
	LQ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[183])))
	aH = Fn3798(m, cs+672544, rC, LN, LO, LP, LQ)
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
	rD = *(*int32)(unsafe.Add(a, uint32(LU)+uint32(_consts[184])))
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
	LX = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[185])))
	LY = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[92])))
	LZ = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[43])))
	L0 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[186])))
	aI = Fn3798(m, ct+672560, 8, LX, LY, LZ, L0)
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
	rJ = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[187])))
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
	Md = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[188])))
	Me = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[92])))
	Mf = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[43])))
	Mg = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[189])))
	aJ = Fn3798(m, cu+672576, rP, Md, Me, Mf, Mg)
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
	rQ = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[190])))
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
	Mn = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[191])))
	Mo = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[92])))
	Mp = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[43])))
	Mq = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[192])))
	aK = Fn3798(m, cv+672592, 8, Mn, Mo, Mp, Mq)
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
	rW = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[193])))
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
	Mx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[194])))
	My = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[92])))
	Mz = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[43])))
	MA = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[195])))
	aL = Fn3798(m, cw+672608, r2, Mx, My, Mz, MA)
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
	r3 = *(*int32)(unsafe.Add(a, uint32(ME)+uint32(_consts[196])))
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
	MH = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[197])))
	MI = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[92])))
	MJ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[43])))
	MK = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[198])))
	Z = Fn3798(m, cx+672624, 8, MH, MI, MJ, MK)
	a = m.M
	if Z == 0 {
		J = r8
		goto g
	}
	ML = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	MM = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(MM)+uint32(_consts[199])))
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
	sa = *(*int32)(unsafe.Add(a, uint32(MP)+uint32(_consts[200])))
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
	MS = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[201])))
	MT = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[92])))
	MU = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[43])))
	MV = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[202])))
	aM = Fn3798(m, cy+672640, sg, MS, MT, MU, MV)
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
	sh = *(*int32)(unsafe.Add(a, uint32(MZ)+uint32(_consts[203])))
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
	M2 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[204])))
	M3 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[92])))
	M4 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[43])))
	M5 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[205])))
	aN = Fn3798(m, cz+672656, 8, M2, M3, M4, M5)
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
	sn = *(*int32)(unsafe.Add(a, uint32(M9)+uint32(_consts[206])))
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
	Nc = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[207])))
	Nd = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[92])))
	Ne = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[43])))
	Nf = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[208])))
	aO = Fn3798(m, cA+672672, st, Nc, Nd, Ne, Nf)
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
	su = *(*int32)(unsafe.Add(a, uint32(Nj)+uint32(_consts[209])))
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
	Nm = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[210])))
	Nn = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[92])))
	No = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[43])))
	Np = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[211])))
	aP = Fn3798(m, cB+672688, 8, Nm, Nn, No, Np)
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
	sA = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[212])))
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
	Nw = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[213])))
	Nx = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[92])))
	Ny = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[43])))
	Nz = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[214])))
	aQ = Fn3798(m, cC+672704, sG, Nw, Nx, Ny, Nz)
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
	sH = *(*int32)(unsafe.Add(a, uint32(ND)+uint32(_consts[215])))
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
	NG = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[216])))
	NH = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[92])))
	NI = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[43])))
	NJ = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[217])))
	aR = Fn3798(m, cD+672720, 8, NG, NH, NI, NJ)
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
	sN = *(*int32)(unsafe.Add(a, uint32(NN)+uint32(_consts[218])))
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
	NQ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[219])))
	NR = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[92])))
	NS = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[43])))
	NT = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[220])))
	aS = Fn3798(m, cE+672736, sT, NQ, NR, NS, NT)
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
	sU = *(*int32)(unsafe.Add(a, uint32(NX)+uint32(_consts[221])))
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
	N0 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[222])))
	N1 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[92])))
	N2 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[43])))
	N3 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[223])))
	aa = Fn3798(m, cF+672752, s0, N0, N1, N2, N3)
	a = m.M
	if aa == s0 {
		o = sZ
		p = i
		goto b
	}
	N4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	N5 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(N5)+uint32(_consts[104])))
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
	s2 = *(*int32)(unsafe.Add(a, uint32(N8)+uint32(_consts[224])))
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
	Ob = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[225])))
	Oc = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[92])))
	Od = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[43])))
	Oe = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[226])))
	aT = Fn3798(m, cG+672768, s8, Ob, Oc, Od, Oe)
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
	s9 = *(*int32)(unsafe.Add(a, uint32(Oi)+uint32(_consts[227])))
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
	Ol = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[228])))
	Om = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[92])))
	On = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[43])))
	Oo = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[229])))
	aU = Fn3798(m, cH+672784, 8, Ol, Om, On, Oo)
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
	tf = *(*int32)(unsafe.Add(a, uint32(Os)+uint32(_consts[230])))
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
	Ov = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[231])))
	Ow = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[92])))
	Ox = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[43])))
	Oy = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[232])))
	aV = Fn3798(m, cI+672800, tl, Ov, Ow, Ox, Oy)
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
	tm = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[233])))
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
	OF = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[234])))
	OG = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[92])))
	OH = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[43])))
	OI = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[235])))
	aW = Fn3798(m, cJ+672816, 8, OF, OG, OH, OI)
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
	ts = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[236])))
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
	OP = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[237])))
	OQ = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[92])))
	OR = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[43])))
	OS = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[238])))
	aX = Fn3798(m, cK+672832, ty, OP, OQ, OR, OS)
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
	tz = *(*int32)(unsafe.Add(a, uint32(OW)+uint32(_consts[239])))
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
	OZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[240])))
	O0 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[92])))
	O1 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[43])))
	O2 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[241])))
	aY = Fn3798(m, cL+672848, tF, OZ, O0, O1, O2)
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
	tG = *(*int32)(unsafe.Add(a, uint32(O6)+uint32(_consts[242])))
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
	Pa = *(*int32)(unsafe.Add(a, uint32(O9)+uint32(_consts[95])))
	Pb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Pc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aZ = Fn3806(m, ej, Pa, Pb, Pc)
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
	Fn3807(m, Pe, aZ)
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
	Pf = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[43])))
	Pg = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[95])))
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
	Pj = *(*int32)(unsafe.Add(a, uint32(Pi)+uint32(_consts[83])))
	cM = Fn3796(m, Pj)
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
	tW = *(*int32)(unsafe.Add(a, uint32(Pk)+uint32(_consts[243])))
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
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)+uint32(_consts[83])))
	cN = Fn3796(m, Pp)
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
	t1 = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[244])))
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
	ab = Fn3799(m, uc)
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
	hJ = Fn3800(m, ab)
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
	us = *(*int32)(unsafe.Add(a, uint32(PG)+uint32(_consts[245])))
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
	PL = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[246])))
	PM = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[92])))
	PN = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[43])))
	PO = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[247])))
	hN = Fn3798(m, cO+672864, uv, PL, PM, PN, PO)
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
	hO = *(*int32)(unsafe.Add(a, uint32(PT)+uint32(_consts[120])))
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
	uy = *(*int32)(unsafe.Add(a, uint32(PX)+uint32(_consts[105])))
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
	P0 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[248])))
	P1 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[92])))
	P2 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[43])))
	P3 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[249])))
	hR = Fn3798(m, cP+672880, hQ, P0, P1, P2, P3)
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
	uF = *(*int32)(unsafe.Add(a, uint32(P7)+uint32(_consts[250])))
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
	Qa = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[251])))
	Qb = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[92])))
	Qc = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[43])))
	Qd = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[252])))
	hU = Fn3798(m, cQ+672896, hT, Qa, Qb, Qc, Qd)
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
	uM = *(*int32)(unsafe.Add(a, uint32(Qh)+uint32(_consts[253])))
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
	Qk = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[254])))
	Ql = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[92])))
	Qm = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[43])))
	Qn = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[255])))
	hX = Fn3798(m, cR+672912, hW, Qk, Ql, Qm, Qn)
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
	uT = *(*int32)(unsafe.Add(a, uint32(Qr)+uint32(_consts[256])))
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
	Qu = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[257])))
	Qv = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[92])))
	Qw = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[43])))
	Qx = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[258])))
	h0 = Fn3798(m, cS+672928, hZ, Qu, Qv, Qw, Qx)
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
	u0 = *(*int32)(unsafe.Add(a, uint32(QB)+uint32(_consts[259])))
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
	QE = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[260])))
	QF = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[92])))
	QG = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[43])))
	QH = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[261])))
	h3 = Fn3798(m, cT+672944, h2, QE, QF, QG, QH)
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
	u7 = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[262])))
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
	QO = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[263])))
	QP = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[92])))
	QQ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[43])))
	QR = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[264])))
	h6 = Fn3798(m, cU+672960, h5, QO, QP, QQ, QR)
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
	ve = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[265])))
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
	QY = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[266])))
	QZ = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[92])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[43])))
	Q1 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[267])))
	h9 = Fn3798(m, cV+672976, h8, QY, QZ, Q0, Q1)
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
	vl = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[268])))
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
	Q8 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[269])))
	Q9 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[92])))
	Ra = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[43])))
	Rb = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[270])))
	ic = Fn3798(m, cW+672992, ib, Q8, Q9, Ra, Rb)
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
	vs = *(*int32)(unsafe.Add(a, uint32(Rf)+uint32(_consts[271])))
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
	Ri = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[272])))
	Rj = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[92])))
	Rk = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[43])))
	Rl = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[273])))
	ig = Fn3798(m, cX+673008, ie, Ri, Rj, Rk, Rl)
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
	vz = *(*int32)(unsafe.Add(a, uint32(Rp)+uint32(_consts[124])))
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
	Rs = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[274])))
	Rt = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[92])))
	Ru = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[43])))
	Rv = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[275])))
	ij = Fn3798(m, cY+673024, ii, Rs, Rt, Ru, Rv)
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
	Rz = *(*int32)(unsafe.Add(a, uint32(Rx)+uint32(_consts[276])))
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
	RB = *(*int32)(unsafe.Add(a, uint32(RA)+uint32(_consts[72])))
	a0 = Fn3796(m, RB)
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
	vG = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[277])))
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
	*(*int32)(unsafe.Add(a, uint32(er)+72)) = RH + 2115
	RI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	RJ = m.G9
	RK = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(RK)+uint32(_consts[278])))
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
	RN = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[279])))
	RO = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[92])))
	RP = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[43])))
	RQ = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[280])))
	in = Fn3798(m, c0+673040, im, RN, RO, RP, RQ)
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
	io = *(*int32)(unsafe.Add(a, uint32(RS)+uint32(_consts[281])))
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
	vR = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[282])))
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
	RZ = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[283])))
	R0 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[92])))
	R1 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[43])))
	R2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[284])))
	ir = Fn3798(m, c1+673056, iq, RZ, R0, R1, R2)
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
	vY = *(*int32)(unsafe.Add(a, uint32(R6)+uint32(_consts[285])))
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
	R9 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[286])))
	Sa = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[92])))
	Sb = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[43])))
	Sc = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[287])))
	iu = Fn3798(m, c2+673072, it, R9, Sa, Sb, Sc)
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
	v5 = *(*int32)(unsafe.Add(a, uint32(Sg)+uint32(_consts[288])))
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
	Sj = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[289])))
	Sk = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[92])))
	Sl = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[43])))
	Sm = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[290])))
	ix = Fn3798(m, c3+673088, iw, Sj, Sk, Sl, Sm)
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
	wc = *(*int32)(unsafe.Add(a, uint32(Sq)+uint32(_consts[291])))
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
	St = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[292])))
	Su = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[92])))
	Sv = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[43])))
	Sw = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[293])))
	iA = Fn3798(m, c4+673104, iz, St, Su, Sv, Sw)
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
	wj = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[154])))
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
	SD = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[294])))
	SE = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[92])))
	SF = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[43])))
	SG = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[295])))
	iD = Fn3798(m, c5+673120, iC, SD, SE, SF, SG)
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
	wq = *(*int32)(unsafe.Add(a, uint32(SK)+uint32(_consts[160])))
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
	SN = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[296])))
	SO = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[92])))
	SP = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[43])))
	SQ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[297])))
	iG = Fn3798(m, c6+673136, iF, SN, SO, SP, SQ)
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
	wx = *(*int32)(unsafe.Add(a, uint32(SU)+uint32(_consts[298])))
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
	SZ = *(*int32)(unsafe.Add(a, uint32(SX)+uint32(_consts[100])))
	iJ = Fn3806(m, SY, SZ, ab, h)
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
	Fn3807(m, S1, S2)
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
	S3 = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[43])))
	S4 = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[100])))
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
	S8 = *(*int32)(unsafe.Add(a, uint32(S7)+uint32(_consts[100])))
	bt = Fn3796(m, S8)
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
	j = Fn3799(m, bl)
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
	bm = Fn3800(m, j)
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
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[90])))
	S9 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[92])))
	iO = Fn3801(m, bm, j, w1, w1, S9, wZ)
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
	Tb = m.Env.PyDict_SetItemString(m, iO, Ta+83216, iP)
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
	Tl = *(*int32)(unsafe.Add(a, uint32(Tk)+uint32(_consts[78])))
	c7 = Fn3796(m, Tl)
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
	w8 = *(*int32)(unsafe.Add(a, uint32(Tm)+uint32(_consts[299])))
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
	xd = *(*int32)(unsafe.Add(a, uint32(Tq)+uint32(_consts[300])))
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
	xh = *(*int32)(unsafe.Add(a, uint32(Tw)+uint32(_consts[301])))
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
	Tz = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[302])))
	TA = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[92])))
	TB = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[43])))
	TC = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[303])))
	i1 = Fn3798(m, c8+673152, i0, Tz, TA, TB, TC)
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
	i2 = *(*int32)(unsafe.Add(a, uint32(TH)+uint32(_consts[304])))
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
	xp = *(*int32)(unsafe.Add(a, uint32(TL)+uint32(_consts[105])))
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
	TO = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[305])))
	TP = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[92])))
	TQ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[43])))
	TR = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[306])))
	i6 = Fn3798(m, c9+673168, i5, TO, TP, TQ, TR)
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
	xw = *(*int32)(unsafe.Add(a, uint32(TY)+uint32(_consts[256])))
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
	T2 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[307])))
	T3 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[92])))
	T4 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[43])))
	T5 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[308])))
	ja = Fn3798(m, da+673184, i9, T2, T3, T4, T5)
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
	xD = *(*int32)(unsafe.Add(a, uint32(T9)+uint32(_consts[309])))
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
	Uc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[310])))
	Ud = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[92])))
	Ue = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[43])))
	Uf = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[311])))
	je = Fn3798(m, db+673200, jd, Uc, Ud, Ue, Uf)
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
	xK = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[312])))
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
	Um = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[313])))
	Un = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[92])))
	Uo = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[43])))
	Up = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[314])))
	ji = Fn3798(m, dc+673216, jh, Um, Un, Uo, Up)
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
	xR = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[315])))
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
	Uw = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[316])))
	Ux = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[92])))
	Uy = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[43])))
	Uz = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[317])))
	jm = Fn3798(m, dd+673232, jl, Uw, Ux, Uy, Uz)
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
	xY = *(*int32)(unsafe.Add(a, uint32(UD)+uint32(_consts[318])))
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
	UG = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[319])))
	UH = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[92])))
	UI = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[43])))
	UJ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[320])))
	jq = Fn3798(m, de+673248, jp, UG, UH, UI, UJ)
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
	x5 = *(*int32)(unsafe.Add(a, uint32(UN)+uint32(_consts[321])))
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
	UQ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[322])))
	UR = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[92])))
	US = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[43])))
	UT = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[323])))
	ju = Fn3798(m, df+673264, jt, UQ, UR, US, UT)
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
	yc = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[324])))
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
	U0 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[325])))
	U1 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[92])))
	U2 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[43])))
	U3 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[326])))
	jy = Fn3798(m, dg+673280, jx, U0, U1, U2, U3)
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
	yj = *(*int32)(unsafe.Add(a, uint32(U7)+uint32(_consts[327])))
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
	Va = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[328])))
	Vb = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[329])))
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
	Ve = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[330])))
	Vf = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[331])))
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
	Vh = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[332])))
	Vi = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[92])))
	Vj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[43])))
	Vk = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[333])))
	ad = Fn3798(m, di+673296, yu, Vh, Vi, Vj, Vk)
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
	yy = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[334])))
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
	Vr = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[335])))
	Vs = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[92])))
	Vt = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[43])))
	Vu = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[336])))
	a1 = Fn3798(m, dj+673312, yD, Vr, Vs, Vt, Vu)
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
	yE = *(*int32)(unsafe.Add(a, uint32(Vy)+uint32(_consts[337])))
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
	VB = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[338])))
	VC = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[92])))
	VD = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[43])))
	VE = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[339])))
	a2 = Fn3798(m, dk+673328, yJ, VB, VC, VD, VE)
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
	yK = *(*int32)(unsafe.Add(a, uint32(VI)+uint32(_consts[340])))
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
	VL = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[341])))
	VM = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[92])))
	VN = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[43])))
	VO = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[342])))
	a3 = Fn3798(m, dl+673344, yP, VL, VM, VN, VO)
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
	yQ = *(*int32)(unsafe.Add(a, uint32(VS)+uint32(_consts[343])))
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
	VV = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[344])))
	VW = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[92])))
	VX = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[43])))
	VY = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[345])))
	a4 = Fn3798(m, dm+673360, yV, VV, VW, VX, VY)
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
	yW = *(*int32)(unsafe.Add(a, uint32(V2)+uint32(_consts[346])))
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
	V5 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[347])))
	V6 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[92])))
	V7 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[43])))
	V8 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[348])))
	ae = Fn3798(m, dn+673376, y1, V5, V6, V7, V8)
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
	y2 = *(*int32)(unsafe.Add(a, uint32(We)+uint32(_consts[288])))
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
	Wh = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[349])))
	Wi = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[92])))
	Wj = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[43])))
	Wk = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[350])))
	a5 = Fn3798(m, do+673392, y7, Wh, Wi, Wj, Wk)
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
	y8 = *(*int32)(unsafe.Add(a, uint32(Wo)+uint32(_consts[351])))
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
	Wr = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[352])))
	Ws = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[92])))
	Wt = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[43])))
	Wu = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[353])))
	a6 = Fn3798(m, dp+673408, zd, Wr, Ws, Wt, Wu)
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
	ze = *(*int32)(unsafe.Add(a, uint32(Wy)+uint32(_consts[354])))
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
	WB = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[355])))
	WC = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[92])))
	WD = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[43])))
	WE = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[356])))
	af = Fn3798(m, dq+673424, zj, WB, WC, WD, WE)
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
	zk = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[124])))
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
	WO = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[90])))
	WP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7 = Fn3806(m, bm, WO, j, WP)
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
	WW = *(*int32)(unsafe.Add(a, uint32(WV)+uint32(_consts[100])))
	bu = Fn3796(m, WW)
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
	WY = *(*int32)(unsafe.Add(a, uint32(WX)+uint32(_consts[83])))
	a8 = Fn3796(m, WY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8
	if a8 == 0 {
		goto C
	}
	WZ = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(WZ)+uint32(_consts[357])))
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
	t = Fn3799(m, zM)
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
	jU = Fn3800(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jU
	if jU == jT {
		dx = jT
		dy = k
		goto l
	}
	zQ = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[358])))
	W5 = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[92])))
	l = Fn3801(m, jU, t, zR, zR, W5, 0)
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
	W7 = m.Env.PyDict_SetItemString(m, l, W6+83216, K)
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
	W9 = *(*int32)(unsafe.Add(a, uint32(W8)+uint32(_consts[65])))
	dr = Fn3796(m, W9)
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
	zW = *(*int32)(unsafe.Add(a, uint32(Xa)+uint32(_consts[359])))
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
	z1 = *(*int32)(unsafe.Add(a, uint32(Xg)+uint32(_consts[360])))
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
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[52])))
	z8 = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[361])))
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
	Xn = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[362])))
	Xo = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[92])))
	Xp = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[43])))
	Xq = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[363])))
	jY = Fn3798(m, ds+673440, 0, Xn, Xo, Xp, Xq)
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
	jZ = *(*int32)(unsafe.Add(a, uint32(Xu)+uint32(_consts[120])))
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
	Ad = *(*int32)(unsafe.Add(a, uint32(Xy)+uint32(_consts[105])))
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
	XB = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[364])))
	XC = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[92])))
	XD = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[43])))
	XE = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[365])))
	j1 = Fn3798(m, dt+673456, Ai, XB, XC, XD, XE)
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
	Ak = *(*int32)(unsafe.Add(a, uint32(XI)+uint32(_consts[291])))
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
	XL = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[366])))
	XM = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[92])))
	XN = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[43])))
	XO = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[367])))
	j3 = Fn3798(m, du+673472, Ap, XL, XM, XN, XO)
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
	Ar = *(*int32)(unsafe.Add(a, uint32(XS)+uint32(_consts[309])))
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
	XV = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[368])))
	XW = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[92])))
	XX = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[43])))
	XY = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[369])))
	j5 = Fn3798(m, dv+673488, Aw, XV, XW, XX, XY)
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
	j6 = *(*int32)(unsafe.Add(a, uint32(X0)+uint32(_consts[104])))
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
	Az = *(*int32)(unsafe.Add(a, uint32(X4)+uint32(_consts[370])))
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
	X7 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[371])))
	X8 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[92])))
	X9 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[43])))
	Ya = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[372])))
	j8 = Fn3798(m, dw+673504, AE, X7, X8, X9, Ya)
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
	AG = *(*int32)(unsafe.Add(a, uint32(Ye)+uint32(_consts[373])))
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
	Yj = *(*int32)(unsafe.Add(a, uint32(Yh)+uint32(_consts[358])))
	ka = Fn3806(m, Yi, Yj, t, l)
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
	Fn3807(m, bn, Yl)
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
	Ym = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[43])))
	Yn = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[358])))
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
	Yq = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[43])))
	Yr = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[374])))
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
	m.Env.PyErr_SetString(m, YD, YB+16958)
	a = m.M
	goto k
c1:
	Bv = 0
	goto c2
}
func Fn6444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, ab, o, b, v, ac, w, r, x, ad, y, z, s, A, B, C int32
	var g, D, E, p, ae, F, q, G, H, h, i, I, J, t, K, L int32
	var e, u, j, d, N, af, O, P, Q, R, S, T, U, V, c, ag int32
	var k, W, X, f, Y, Z, l, n int32
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[375])))
	if l3 != 0 {
		goto i
	}
	o = l0
j:
	b = m.Env.PyImport_GetModule(m, o)
	a = m.M
	if b != 0 {
		goto k
	}
	v = 0
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto l
	}
	w = v
m:
	h = v
	i = w
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = e
		goto b
	}
	if l1 == 0 {
		c = u
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	N = l2 << 2
	if N == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, af, l1, N)
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
o:
	if l2 == 1 {
		c = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
p:
	if l2 == 2 {
		c = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
q:
	if l2 == 3 {
		c = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = V + 1
	c = d
a:
	if e != 0 {
		k = e
		goto r
	}
	ag = m.Env.PyImport_ImportModuleLevelObject(m, l0, ab, j, c, l4)
	a = m.M
	k = ag
r:
	if c == 0 {
		f = k
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		f = k
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		l = f
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
s:
	t = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		e = t
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		e = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = t
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I <= 1073741823 {
		goto t
	}
	return 0
k:
	if l1 == 0 {
		goto u
	}
	if l2 == 0 {
		n = b
		goto d
	}
	r = l1
	x = l2
v:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	y = m.Env.PyObject_HasAttrWithError(m, b, ad)
	a = m.M
	if y != 0 {
		goto w
	}
	z = 6
x:
	if y == -1 {
		goto y
	}
	s = z
z:
	if s == 0 {
		goto A
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto s
	}
i:
	o = l3
	goto j
l:
	w = -1
	goto m
u:
	B = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch B + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	C = 0
	g = m.Env.PyUnicode_Substring(m, o, C, B)
	a = m.M
	if g == C {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	p = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if p != 0 {
		q = 1
		goto B
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae != 0 {
		goto C
	}
	F = 0
D:
	q = F
B:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		h = p
		i = q
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		h = p
		i = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
	i = q
	goto f
A:
	A = x + -1
	if A != 0 {
		r = r + 4
		x = A
		goto v
	}
	n = b
	goto d
w:
	z = 0
	goto x
y:
	s = 5
	goto z
C:
	F = -1
	goto D
t:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
