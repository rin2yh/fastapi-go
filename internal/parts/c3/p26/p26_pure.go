//go:build !arm64 && !amd64

package p26

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p25"
	"unsafe"
)

func Fn281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn283(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var xn, b, ld, gQ, le, xo, lf, lg, dR, xp, iY, xq, lh, li, lj, lk int32
	var ll, c, iZ, lm, ln, lo, xr, i0, xs, dS, lp, lq, xt, xu, xv, lr int32
	var aY, xw, xx, i1, i2, ls, lt, lu, lv, cF, dT, lw, lx, xy, ao, ly int32
	var lz, lA, lB, xz, xA, xB, xC, lC, lD, ba, lE, lF, lG, bb, lH, lI int32
	var xD, i3, xE, dU, lJ, lK, xF, xG, xH, lL, bz, lM, lN, lO, lP, lQ int32
	var lR, lS, xI, i4, xJ, dV, lT, lU, xK, xL, xM, lV, ap, lW, xN, i5 int32
	var xO, dW, lX, lY, xP, xQ, xR, lZ, cG, l2, xS, i6, xT, dX, l3, l4 int32
	var xU, xV, xW, l5, dY, l6, xX, i7, xY, dZ, l7, l8, xZ, x0, x1, l9 int32
	var gR, bc, ma, x2, x3, i8, i9, mb, mc, md, me, mf, cH, mg, d0, x4 int32
	var aq, mh, mi, mj, mk, ml, mm, mn, x5, x6, x7, x8, mo, mp, ad, mq int32
	var mr, ms, ja, mt, x9, mu, ya, jb, yb, d1, mv, mw, yc, yd, ye, mx int32
	var aZ, yf, yg, jc, jd, my, mz, mA, mB, mC, d2, cI, mD, yh, d, mE int32
	var mF, mG, mH, yi, mI, yj, yk, bd, yl, ym, je, jf, mJ, mK, mL, mM int32
	var mN, d3, jg, mO, yn, e, mP, mQ, mR, mS, d4, cJ, ar, mT, mU, yo int32
	var yp, yq, yr, mV, mW, a0, mX, mY, mZ, m0, jh, m1, ys, m2, yt, yu int32
	var d5, m3, m4, ji, cK, yv, m5, m6, yw, yx, yy, gS, jj, m7, m8, m9 int32
	var yz, yA, be, yB, yC, jk, jl, na, nb, nc, nd, ne, d6, jm, nf, as int32
	var ng, nh, gT, yD, yE, yF, yG, ni, nj, a1, nk, nl, nm, yH, yI, bf int32
	var nn, jn, ae, yJ, yK, no, np, nq, bg, yL, jo, gU, nr, bh, gV, d7 int32
	var ns, nt, jp, nu, nv, yM, yN, cL, nw, gW, nx, ny, yO, gX, nz, yP int32
	var yQ, yR, yS, nA, yT, nB, yU, yV, cM, cN, nC, nD, yW, yX, gY, nE int32
	var yY, yZ, y0, y1, nF, y2, nG, y3, y4, cO, nH, nI, y5, y6, gZ, nJ int32
	var y7, y8, y9, za, nK, zb, nL, zc, zd, cP, nM, nN, ze, zf, zg, nO int32
	var zh, zi, zj, nP, a2, nQ, zk, zl, zm, nR, zn, zo, zp, jq, zq, zr int32
	var zs, zt, zu, zv, g0, nS, nT, nU, nV, zw, zx, o, jr, bA, zy, zz int32
	var nW, js, af, nX, nY, nZ, n0, n1, g1, n2, n3, zA, g2, n4, zB, zC int32
	var zD, zE, n5, zF, n6, zG, zH, ag, bB, zI, zJ, g3, zK, n7, zL, n8 int32
	var zM, zN, a3, jt, zO, zP, g4, n9, zQ, oa, zR, ob, zS, zT, bC, g5 int32
	var zU, zV, ju, jv, oc, od, oe, of, cQ, og, oh, g6, zW, bD, oi, oj int32
	var ok, ol, om, on, oo, op, oq, or, os, ot, ou, ov, cR, ow, ox, oy int32
	var oz, oA, oB, zX, zY, cS, oC, oD, oE, zZ, g7, oF, z0, z1, z2, z3 int32
	var oG, z4, oH, z5, z6, cT, d8, jw, oI, oJ, z7, z8, g8, oK, z9, Aa int32
	var Ab, Ac, oL, Ad, oM, Ae, Af, cU, oN, oO, Ag, Ah, Ai, oP, Aj, Ak int32
	var Al, oQ, bi, oR, Am, An, Ao, jx, Ap, Aq, Ar, As, At, Au, g9, oS int32
	var oT, oU, oV, Av, Aw, v, jy, bE, Ax, Ay, oW, a4, jz, oX, oY, Az int32
	var ha, oZ, AA, AB, AC, AD, o0, AE, o1, AF, AG, a5, bF, AH, AI, hb int32
	var AJ, o2, AK, o3, AL, AM, bG, o4, AN, AO, jA, jB, o5, o6, o7, o8 int32
	var o9, hc, pa, cV, AP, bH, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk int32
	var pl, pm, d9, pn, po, pp, pq, pr, jC, AQ, AR, cW, ps, pt, pu, AS int32
	var hd, pv, AT, AU, AV, AW, pw, AX, px, AY, AZ, cX, ea, jD, py, pz int32
	var A0, A1, he, pA, A2, A3, A4, A5, pB, A6, pC, A7, A8, cY, pD, pE int32
	var A9, Ba, Bb, pF, Bc, Bd, Be, pG, at, pH, jE, Bf, Bg, Bh, jF, Bi int32
	var Bj, Bk, Bl, Bm, Bn, hf, pI, pJ, pK, pL, Bo, Bp, s, jG, bI, Bq int32
	var Br, pM, pN, au, hg, pO, pP, Bs, Bt, hh, Bu, pQ, Bv, pR, Bw, Bx int32
	var a6, jH, By, Bz, hi, jI, BA, pS, BB, pT, BC, BD, bJ, eb, BE, BF int32
	var jJ, jK, pU, pV, pW, pX, hj, pY, pZ, cZ, BG, bK, p0, p1, p2, p3 int32
	var p4, p5, p6, p7, p8, p9, qa, qb, ec, qc, qd, qe, qf, qg, qh, jL int32
	var BH, BI, c0, BJ, BK, ed, BL, BM, hk, BN, BO, hl, BP, BQ, jM, qi int32
	var qj, j, ee, ef, c1, qk, p, eg, BR, c2, ql, bL, BS, c3, qm, bM int32
	var BT, c4, qn, bN, BU, t, qo, bO, BV, a7, jN, ah, BW, BX, qp, qq int32
	var qr, BY, jO, hm, qs, bj, qt, qu, qv, qw, qx, qy, qz, BZ, B0, c5 int32
	var qA, qB, qC, B1, B2, ai, qD, jP, c6, qE, bP, B3, B4, qF, jQ, jR int32
	var hn, qG, qH, bk, qI, qJ, qK, qL, qM, qN, jS, qO, qP, jT, jU, qQ int32
	var qR, qS, qT, eh, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, B5 int32
	var B6, B7, B8, ho, hp, hq, hr, hs, ht, ei, q5, q6, q7, hu, jV, q8 int32
	var q9, ra, rb, rc, rd, re, rf, hv, hw, hx, hy, hz, hA, hB, hC, hD int32
	var hE, hF, bQ, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs int32
	var rt, ru, rv, rw, rx, ry, rz, rA, rB, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, B9, Ca, Cb, Cc, rC, hO, ej, bR, bS, bT, bU, rD, rE, rF, rG int32
	var rH, rI, rJ, rK, rL, rM, rN, h, i, hP, rO, rP, rQ, rR, rS, rT int32
	var rU, rV, rW, rX, hQ, jW, jX, jY, jZ, j0, j1, j2, j3, ek, bl, bm int32
	var hR, f, g, Cd, hS, Ce, Cf, c7, el, Cg, Ch, Ci, j4, hT, rY, rZ int32
	var av, r0, Cj, Ck, Cl, j5, r1, hU, Cm, Cn, Co, j6, Cp, bn, j7, j8 int32
	var j9, ka, kb, kc, kd, ke, r2, Cq, r3, r4, r5, r6, r7, Cr, kf, r8 int32
	var Cs, Ct, c8, Cu, r9, Cv, sa, Cw, Cx, a8, sb, sc, Cy, Cz, CA, CB int32
	var kg, sd, CC, CD, CE, CF, em, CG, CH, CI, CJ, CK, en, eo, CL, se int32
	var CM, sf, kh, bV, sg, CN, sh, CO, ki, kj, si, sj, aw, sk, CP, CQ int32
	var CR, hV, CS, CT, CU, kk, sl, sm, sn, so, sp, sq, sr, CV, bo, hW int32
	var hX, hY, hZ, h0, h1, h2, ss, CW, st, su, sv, sw, sx, CX, kl, sy int32
	var CY, CZ, w, C0, sz, C1, sA, C2, bp, sB, C3, C4, C5, c9, sC, C6 int32
	var sD, sE, sF, sG, C7, aj, sH, sI, C8, C9, Da, Db, km, kn, sJ, Dc int32
	var Dd, De, Df, ep, Dg, Dh, Di, Dj, Dk, eq, er, Dl, sK, Dm, sL, ko int32
	var Dn, Do, Dp, h3, Dq, sM, Dr, sN, kp, bW, sO, Ds, sP, sQ, Dt, sR int32
	var sS, Du, kq, sT, Dv, Dw, x, Dx, sU, Dy, sV, Dz, bq, sW, DA, DB int32
	var DC, da, sX, DD, sY, sZ, s0, s1, DE, ak, s2, s3, DF, DG, DH, DI int32
	var kr, ks, s4, DJ, DK, DL, DM, es, DN, DO, DP, DQ, DR, et, eu, DS int32
	var s5, DT, s6, kt, DU, DV, DW, h4, DX, s7, DY, s8, ku, br, s9, DZ int32
	var D0, D1, db, ta, D2, tb, tc, td, te, tf, tg, th, C, ti, D3, D4 int32
	var D5, tj, bX, D6, D7, D8, dc, D9, Ea, h5, Eb, dd, tk, Ec, Ed, Ee int32
	var ev, tl, tm, tn, to, tp, Ef, Eg, Eh, h6, tq, Ei, Ej, Ek, kv, El int32
	var D, Em, tr, En, Eo, ts, Ep, tt, tu, tv, tw, tx, ty, tz, Eq, kw int32
	var tA, Er, Es, bs, Et, tB, Eu, tC, Ev, bY, tD, Ew, tE, tF, Ex, tG int32
	var tH, Ey, Ez, EA, h7, tI, tJ, al, bt, tK, EB, EC, ED, de, tL, EE int32
	var bZ, tM, tN, tO, tP, EF, EG, EH, h8, tQ, tR, tS, am, EI, EJ, EK int32
	var df, EL, dg, tT, tU, EM, b0, tV, tW, EN, EO, EP, dh, EQ, h9, b1 int32
	var tX, tY, ER, tZ, ES, t0, di, dj, dk, ET, y, z, k, t1, kx, EU int32
	var EV, t2, t3, ia, ib, n, q, l, EW, EX, t4, EY, EZ, E0, dl, E1 int32
	var E2, E3, ic, t5, t6, t7, t8, A, dm, Q, t9, ua, ub, E4, E5, uc int32
	var ud, ue, id, uf, ug, uh, ky, E6, ui, kz, E7, ie, kA, ig, ih, uj int32
	var u, ii, ew, uk, ax, bu, ay, E8, E9, ul, Fa, kB, um, kC, un, uo int32
	var kD, kE, up, uq, Fb, Fc, Fd, ur, us, ut, Fe, Ff, Fg, an, Fh, Fi int32
	var b2, uu, bv, Fj, uv, Fk, Fl, Fm, uw, Fn, Fo, ex, ux, uy, uz, uA int32
	var Fp, Fq, kF, kG, uB, uC, uD, uE, uF, kH, ey, uG, ez, uH, uI, uJ int32
	var uK, uL, uM, dn, Fr, Fs, uN, do, uO, uP, kI, r, uQ, Ft, Fu, uR int32
	var uS, ij, uT, Fv, uU, kJ, uV, uW, eA, Fw, Fx, Fy, Fz, kK, uX, uY int32
	var FA, FB, FC, ik, uZ, kL, u0, kM, u1, u2, eB, eC, u3, u4, R, u5 int32
	var u6, FD, kN, b3, eD, u7, FE, FF, u8, u9, va, vb, vc, a9, bw, vd int32
	var ve, vf, vg, FG, FH, il, vh, vi, vj, FI, vk, vl, FJ, FK, FL, vm int32
	var vn, vo, im, vp, vq, vr, vs, vt, vu, vv, vw, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, kO, kP, vx, FM, eM, eN, eO, eP, eQ, eR, eS, vy, vz int32
	var vA, vB, vC, vD, vE, vF, vG, kQ, kR, kS, kT, kU, kV, in, b4, b5 int32
	var b6, b7, b8, kW, vH, vI, vJ, vK, vL, vM, vN, vO, vP, vQ, vR, vS int32
	var vT, vU, vV, io, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6, v7 int32
	var v8, v9, wa, wb, wc, wd, we, kX, kY, eT, b9, ca, cb, cc, wf, wg int32
	var wh, wi, wj, wk, wl, wm, wn, wo, kZ, wp, wq, wr, ws, wt, wu, wv int32
	var ww, wx, wy, wz, wA, wB, wC, wD, wE, wF, k0, wG, wH, wI, wJ, wK int32
	var wL, wM, k1, ip, eU, iq, ir, is, it, iu, iv, bx, iw, ix, iy, iz int32
	var iA, iB, iC, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, wN, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, wO, S, B, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, E, wP, wQ, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, lc, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, wR, wS, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, wT, wU, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, wV, wW, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, wX int32
	var wY, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, wZ, w0, gt, gu, gv int32
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, w1, w2, gF, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, w3, w4, iO int32
	var iP, iQ, iR, iS, iT, iU, iV, iW, iX, cC, cD, cE, dO, F, G, H int32
	var I, J, K, L, N, O, P, w5, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, w6, w7, w8, w9, xa, xb, xc, xd, xe, xf, xg, xh, xi, xj int32
	var dP, dQ, by, xk, xl int32
	var xm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xp, yy, yR, y0, y9, zj, zD, z2, Ab, Al, AC, AV, A4, Be, B8, Cc
	_, _, _, _ = E0, Fz, FC, FL
	xn = m.G0
	b = xn - 336
	m.G0 = b
	ld = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[0])))
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[1])))
	if le < 1 {
		goto as
	}
	xo = *(*int32)(unsafe.Add(a, uint32(gQ)+16))
	if xo != 16 {
		goto as
	}
	lf = m.G1
	lg = le + -1
	*(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[1]))) = lg
	dR = *(*int32)(unsafe.Add(a, uint32(lf+837332+lg<<2)+2356))
	xm = 0
	*(*int64)(unsafe.Add(a, uint32(dR)+8)) = xm
	*(*int64)(unsafe.Add(a, uint32(dR))) = xm
	xp = m.Env.PyObject_Init(m, dR, gQ)
	a = m.M
	m.Env.PyObject_GC_Track(m, dR)
	a = m.M
	c = dR
de:
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iZ
	lm = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < lm {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(iZ))) = lm + 1
df:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	ln = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ln {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ln + 1
dg:
	lo = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[2])))
	i0 = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[3])))
	xs = *(*int32)(unsafe.Add(a, uint32(i0)+12))
	dS = m.Env.X_PyDict_GetItem_KnownHash(m, xr, i0, xs)
	a = m.M
	if dS == 0 {
		goto dh
	}
	lp = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < lp {
		aY = dS
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = lp + 1
	aY = dS
at:
	xw = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	xx = m.G23
	if xw == xx {
		goto di
	}
	cF = 0
	dT = aY
	lw = b + 308
	lx = -2147483647
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cF
	xy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = xy
	ao = Fn599(m, dT, lw, lx)
	a = m.M
	if cF == 0 {
		goto D
	}
	ly = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ly {
		goto D
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = lz
	if lz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
D:
	lA = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < lA {
		goto au
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = lB
	if lB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
au:
	if ao == 0 {
		goto E
	}
	xz = m.G9
	if ao == xz {
		goto av
	}
	xA = m.G10
	if ao == xA {
		goto av
	}
	xB = m.G5
	if ao != xB {
		goto dk
	}
av:
	xC = m.G9
	lE = base.B2i32(ao == xC)
dl:
	lF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < lF {
		goto aw
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = lG
	if lG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aw:
	if lE != 0 {
		goto F
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lH {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = lH + 1
dm:
	lI = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[2])))
	i3 = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[4])))
	xE = *(*int32)(unsafe.Add(a, uint32(i3)+12))
	dU = m.Env.X_PyDict_GetItem_KnownHash(m, xD, i3, xE)
	a = m.M
	if dU == 0 {
		goto dn
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < lJ {
		bz = dU
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = lJ + 1
	bz = dU
ax:
	lM = m.Env.PyObject_IsInstance(m, bb, bz)
	a = m.M
	if lM != -1 {
		goto do
	}
	lN = 0
	nX = bz
	nY = bb
	nZ = 1043
	n0 = lN
	n1 = lN
dp:
	g1 = 0
	k3 = nX
	k4 = nY
	k5 = g1
	k6 = nZ
	k7 = n0
	k8 = g1
	k9 = n1
	la = g1
	lb = g1
ay:
	wN = 0
	cd = k3
	ce = k4
	cf = k5
	cg = k6
	ch = k7
	ci = wN
	cj = wN
	ck = k8
	cl = k9
	cm = la
	cn = lb
k:
	wO = 0
	S = cd
	B = ce
	T = cf
	U = cg
	V = ch
	W = wO
	X = wO
	Y = ci
	Z = cj
	aa = ck
	ab = cl
	ac = cm
	E = cn
d:
	wP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < wP {
		goto az
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = wQ
	if wQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	eV = S
	eW = T
	eX = U
	eY = V
	eZ = E
	e0 = W
	e1 = X
	e2 = Y
	e3 = Z
	e4 = aa
	e5 = ab
	e6 = 0
	e7 = E
	e8 = ac
G:
	lc = 0
	if eW == lc {
		co = eV
		cp = lc
		cq = eX
		cr = eY
		cs = eZ
		ct = e0
		cu = e1
		cv = e2
		cw = e3
		cx = e4
		cy = e5
		cz = e6
		cA = e7
		cB = e8
		goto n
	}
	az = eV
	aA = lc
	aB = eX
	aC = eY
	aD = eZ
	aE = e0
	aF = e1
	aG = e2
	aH = e3
	aI = e4
	aJ = e5
	aK = eW
	aL = e6
	aM = e7
	aN = e8
f:
	wR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < wR {
		co = az
		cp = aA
		cq = aB
		cr = aC
		cs = aD
		ct = aE
		cu = aF
		cv = aG
		cw = aH
		cx = aI
		cy = aJ
		cz = aL
		cA = aM
		cB = aN
		goto n
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = wS
	if wS != 0 {
		co = az
		cp = aA
		cq = aB
		cr = aC
		cs = aD
		ct = aE
		cu = aF
		cv = aG
		cw = aH
		cx = aI
		cy = aJ
		cz = aL
		cA = aM
		cB = aN
		goto n
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	co = az
	cp = aA
	cq = aB
	cr = aC
	cs = aD
	ct = aE
	cu = aF
	cv = aG
	cw = aH
	cx = aI
	cy = aJ
	cz = aL
	cA = aM
	cB = aN
n:
	if co == 0 {
		fn = cp
		fo = cq
		fp = cr
		fq = cs
		fr = ct
		fs = cu
		ft = cv
		fu = cw
		fv = cx
		fw = cy
		fx = cz
		fy = cA
		fz = cB
		goto H
	}
	e9 = co
	fa = cp
	fb = cq
	fc = cr
	fd = cs
	fe = ct
	ff = cu
	fg = cv
	fh = cw
	fi = cx
	fj = cy
	fk = cz
	fl = cA
	fm = cB
aA:
	wT = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < wT {
		fn = fa
		fo = fb
		fp = fc
		fq = fd
		fr = fe
		fs = ff
		ft = fg
		fu = fh
		fv = fi
		fw = fj
		fx = fk
		fy = fl
		fz = fm
		goto H
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = wU
	if wU != 0 {
		fn = fa
		fo = fb
		fp = fc
		fq = fd
		fr = fe
		fs = ff
		ft = fg
		fu = fh
		fv = fi
		fw = fj
		fx = fk
		fy = fl
		fz = fm
		goto H
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
	fn = fa
	fo = fb
	fp = fc
	fq = fd
	fr = fe
	fs = ff
	ft = fg
	fu = fh
	fv = fi
	fw = fj
	fx = fk
	fy = fl
	fz = fm
H:
	if fv == 0 {
		fN = fn
		fO = b
		fP = c
		fQ = fo
		fR = fp
		fS = fq
		fT = fr
		fU = fs
		fV = ft
		fW = fu
		fX = fw
		fY = fx
		fZ = fy
		f0 = fz
		goto I
	}
	fA = fn
	fB = fo
	fC = fp
	fD = fq
	fE = fr
	fF = fs
	fG = ft
	fH = fu
	fI = fv
	fJ = fw
	fK = fx
	fL = fy
	fM = fz
aB:
	wV = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < wV {
		fN = fA
		fO = b
		fP = c
		fQ = fB
		fR = fC
		fS = fD
		fT = fE
		fU = fF
		fV = fG
		fW = fH
		fX = fJ
		fY = fK
		fZ = fL
		f0 = fM
		goto I
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = wW
	if wW != 0 {
		fN = fA
		fO = b
		fP = c
		fQ = fB
		fR = fC
		fS = fD
		fT = fE
		fU = fF
		fV = fG
		fW = fH
		fX = fJ
		fY = fK
		fZ = fL
		f0 = fM
		goto I
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
	fN = fA
	fO = b
	fP = c
	fQ = fB
	fR = fC
	fS = fD
	fT = fE
	fU = fF
	fV = fG
	fW = fH
	fX = fJ
	fY = fK
	fZ = fL
	f0 = fM
I:
	if fW == 0 {
		gf = fN
		gg = fO
		gh = fP
		gi = fQ
		gj = fR
		gk = fS
		gl = fT
		gm = fU
		gn = fV
		gp = fX
		gq = fY
		gr = fZ
		gs = f0
		goto J
	}
	f1 = fN
	f2 = fO
	f3 = fP
	f4 = fQ
	f5 = fR
	f6 = fS
	f7 = fT
	f8 = fU
	f9 = fV
	ga = fW
	gb = fX
	gc = fY
	gd = fZ
	ge = f0
aC:
	wX = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < wX {
		gf = f1
		gg = f2
		gh = f3
		gi = f4
		gj = f5
		gk = f6
		gl = f7
		gm = f8
		gn = f9
		gp = gb
		gq = gc
		gr = gd
		gs = ge
		goto J
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = wY
	if wY != 0 {
		gf = f1
		gg = f2
		gh = f3
		gi = f4
		gj = f5
		gk = f6
		gl = f7
		gm = f8
		gn = f9
		gp = gb
		gq = gc
		gr = gd
		gs = ge
		goto J
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
	gf = f1
	gg = f2
	gh = f3
	gi = f4
	gj = f5
	gk = f6
	gl = f7
	gm = f8
	gn = f9
	gp = gb
	gq = gc
	gr = gd
	gs = ge
J:
	if gn == 0 {
		gt = gf
		gu = gg
		gv = gh
		gw = gi
		gx = gj
		gy = gk
		gz = gl
		gA = gm
		gB = gp
		gC = gq
		gD = gr
		gE = gs
		goto K
	}
	dp = gf
	dq = gg
	dr = gh
	ds = gi
	dt = gj
	du = gk
	dv = gl
	dw = gm
	dx = gn
	dy = gp
	dz = gq
	dA = gr
	dB = gs
L:
	wZ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < wZ {
		gt = dp
		gu = dq
		gv = dr
		gw = ds
		gx = dt
		gy = du
		gz = dv
		gA = dw
		gB = dy
		gC = dz
		gD = dA
		gE = dB
		goto K
	}
	w0 = wZ + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = w0
	if w0 != 0 {
		gt = dp
		gu = dq
		gv = dr
		gw = ds
		gx = dt
		gy = du
		gz = dv
		gA = dw
		gB = dy
		gC = dz
		gD = dA
		gE = dB
		goto K
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	gt = dp
	gu = dq
	gv = dr
	gw = ds
	gx = dt
	gy = du
	gz = dv
	gA = dw
	gB = dy
	gC = dz
	gD = dA
	gE = dB
K:
	if gA == 0 {
		gF = gt
		gG = gu
		gH = gv
		gI = gw
		gJ = gx
		gK = gy
		gL = gz
		gM = gB
		gN = gC
		gO = gD
		gP = gE
		goto M
	}
	dC = gt
	dD = gu
	dE = gv
	dF = gw
	dG = gx
	dH = gy
	dI = gz
	dJ = gA
	dK = gB
	dL = gC
	dM = gD
	dN = gE
N:
	w1 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < w1 {
		gF = dC
		gG = dD
		gH = dE
		gI = dF
		gJ = dG
		gK = dH
		gL = dI
		gM = dK
		gN = dL
		gO = dM
		gP = dN
		goto M
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = w2
	if w2 != 0 {
		gF = dC
		gG = dD
		gH = dE
		gI = dF
		gJ = dG
		gK = dH
		gL = dI
		gM = dK
		gN = dL
		gO = dM
		gP = dN
		goto M
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	gF = dC
	gG = dD
	gH = dE
	gI = dF
	gJ = dG
	gK = dH
	gL = dI
	gM = dK
	gN = dL
	gO = dM
	gP = dN
M:
	if gL == 0 {
		iO = gF
		iP = gG
		iQ = gH
		iR = gI
		iS = gJ
		iT = gK
		iU = gM
		iV = gN
		iW = gO
		iX = gP
		goto O
	}
	iD = gF
	iE = gG
	iF = gH
	iG = gI
	iH = gJ
	iI = gK
	iJ = gL
	iK = gM
	iL = gN
	iM = gO
	iN = gP
dq:
	w3 = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < w3 {
		iO = iD
		iP = iE
		iQ = iF
		iR = iG
		iS = iH
		iT = iI
		iU = iK
		iV = iL
		iW = iM
		iX = iN
		goto O
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = w4
	if w4 != 0 {
		iO = iD
		iP = iE
		iQ = iF
		iR = iG
		iS = iH
		iT = iI
		iU = iK
		iV = iL
		iW = iM
		iX = iN
		goto O
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
	iO = iD
	iP = iE
	iQ = iF
	iR = iG
	iS = iH
	iT = iI
	iU = iK
	iV = iL
	iW = iM
	iX = iN
O:
	F = iP
	G = iQ
	H = iO
	I = iR
	J = iS
	K = iT
	L = iU
	N = iV
	O = iW
	P = iX
c:
	w5 = m.G1
	Fn589(m, w5+34570, I, w5+2522)
	a = m.M
	aO = 0
	aP = F
	aQ = G
	aR = H
	aS = J
	aT = K
	aU = L
	aV = N
	aW = O
	aX = P
l:
	if aS == 0 {
		goto P
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < w6 {
		goto P
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = w7
	if w7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
P:
	if aU == 0 {
		goto Q
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < w8 {
		goto Q
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = w9
	if w9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Q:
	if aX == 0 {
		goto R
	}
	xa = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < xa {
		goto R
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = xb
	if xb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
R:
	if aW == 0 {
		goto S
	}
	xc = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < xc {
		goto S
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = xd
	if xd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
S:
	if aT == 0 {
		goto T
	}
	xe = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < xe {
		goto T
	}
	xf = xe + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = xf
	if xf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
T:
	if aV == 0 {
		goto U
	}
	xg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < xg {
		goto U
	}
	xh = xg + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = xh
	if xh != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
U:
	if aR == 0 {
		dP = aO
		dQ = aP
		by = aQ
		goto o
	}
	xi = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < xi {
		dP = aO
		dQ = aP
		by = aQ
		goto o
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = xj
	if xj != 0 {
		dP = aO
		dQ = aP
		by = aQ
		goto o
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	dP = aO
	dQ = aP
	by = aQ
o:
	xk = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < xk {
		goto aD
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = xl
	if xl != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aD:
	m.G0 = dQ + 336
	return dP
g:
	dO = 0
	F = b
	G = cC
	H = cD
	I = cE
	J = dO
	K = dO
	L = dO
	N = dO
	O = dO
	P = dO
	goto c
as:
	iY = 0
	xq = *(*int32)(unsafe.Add(a, uint32(gQ)+152))
	lh = m.T0[xq].(func(*base.Module, int32, int32) int32)(m, gQ, iY)
	a = m.M
	if lh != 0 {
		c = lh
		goto de
	}
	li = 1040
	lj = m.G5
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < lk {
		cC = lj
		cD = iY
		cE = li
		goto g
	}
	ll = m.G5
	*(*int32)(unsafe.Add(a, uint32(ll))) = lk + 1
	cC = ll
	cD = iY
	cE = li
	goto g
E:
	cC = c
	cD = 0
	cE = 1042
	goto g
dh:
	lq = m.Env.PyErr_Occurred(m)
	a = m.M
	if lq == 0 {
		goto dr
	}
	xt = m.G18
	xu = *(*int32)(unsafe.Add(a, uint32(xt)))
	xv = m.Env.PyErr_GivenExceptionMatches(m, lq, xu)
	a = m.M
	if xv == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	lr = Fn592(m, i0)
	a = m.M
	if lr == 0 {
		goto E
	}
	aY = lr
	goto at
di:
	i1 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < ls {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = ls + 1
ds:
	lt = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < lt {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(i1))) = lt + 1
dt:
	lu = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lu {
		goto aE
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lv
	if lv != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aE:
	cF = i2
	dT = i1
	lw = b + 304
	lx = 2
	goto dj
r:
	k2 = 0
	k3 = k2
	k4 = ix
	k5 = k2
	k6 = iy
	k7 = iz
	k8 = k2
	k9 = iA
	la = iB
	lb = iC
	goto ay
aF:
	iw = 0
	ix = bb
	iy = 1043
	iz = iw
	iA = iw
	iB = iw
	iC = iw
	goto r
aG:
	cC = c
	cD = 0
	cE = 1044
	goto g
s:
	bx = 0
	az = bx
	aA = bx
	aB = iq
	aC = bx
	aD = bx
	aE = ir
	aF = is
	aG = it
	aH = iu
	aI = iv
	aJ = bx
	aK = ap
	aL = bx
	aM = bx
	aN = bx
	goto f
aH:
	eU = 0
	iq = 1044
	ir = eU
	is = eU
	it = eU
	iu = eU
	iv = eU
	goto s
aI:
	ip = 0
	iq = 1044
	ir = ip
	is = ip
	it = ip
	iu = ip
	iv = cG
	goto s
aJ:
	k1 = 0
	iq = 1044
	ir = k1
	is = k1
	it = k1
	iu = dY
	iv = cG
	goto s
aK:
	cC = c
	cD = mn
	cE = 1047
	goto g
aL:
	wM = 0
	az = wE
	aA = wM
	aB = wF
	aC = d
	aD = k0
	aE = wG
	aF = wH
	aG = wI
	aH = wJ
	aI = wK
	aJ = f
	aK = wL
	aL = wM
	aM = k0
	aN = g
	goto f
aM:
	wE = 0
	wF = wx
	k0 = wy
	wG = wz
	wH = wA
	wI = wB
	wJ = wC
	wK = wD
	wL = ww
	goto aL
aN:
	ww = wp
	wx = wq
	wy = wr
	wz = ws
	wA = wt
	wB = wu
	wC = wv
	wD = 0
	goto aM
aO:
	kZ = 0
	wp = wl
	wq = wm
	wr = wn
	ws = kZ
	wt = wo
	wu = kZ
	wv = kZ
	goto aN
aP:
	wp = wf
	wq = wg
	wr = wh
	ws = wi
	wt = wj
	wu = 0
	wv = wk
	goto aN
h:
	F = b
	G = c
	H = b9
	I = ca
	J = d
	K = cb
	L = f
	N = 0
	O = cc
	P = g
	goto c
V:
	eT = 0
	fA = eT
	fB = 1093
	fC = d
	fD = kX
	fE = eT
	fF = eT
	fG = kY
	fH = eT
	fI = a8
	fJ = f
	fK = eT
	fL = c8
	fM = g
	goto aB
aQ:
	we = 0
	wE = we
	wF = v7
	k0 = v8
	wG = v9
	wH = wa
	wI = wb
	wJ = wc
	wK = we
	wL = wd
	goto aL
aR:
	v7 = v1
	v8 = v2
	v9 = v3
	wa = v4
	wb = v5
	wc = 0
	wd = v6
	goto aQ
aS:
	v0 = 0
	v1 = vW
	v2 = vX
	v3 = v0
	v4 = vY
	v5 = v0
	v6 = vZ
	goto aR
aT:
	io = 0
	az = io
	aA = io
	aB = vO
	aC = d
	aD = vP
	aE = vQ
	aF = vR
	aG = vS
	aH = vT
	aI = io
	aJ = f
	aK = vU
	aL = io
	aM = vV
	aN = g
	goto f
aU:
	vN = 0
	vO = vH
	vP = vI
	vQ = vJ
	vR = vN
	vS = vN
	vT = vK
	vU = vL
	vV = vM
	goto aT
i:
	kW = 0
	vO = b4
	vP = b5
	vQ = kW
	vR = b6
	vS = kW
	vT = kW
	vU = b7
	vV = b8
	goto aT
W:
	in = 0
	f1 = in
	f2 = b
	f3 = c
	f4 = kR
	f5 = d
	f6 = kS
	f7 = in
	f8 = in
	f9 = in
	ga = kT
	gb = f
	gc = kU
	gd = kV
	ge = g
	goto aC
aV:
	kR = vF
	kS = kQ
	kT = vG
	kU = sQ
	kV = kQ
	goto W
aW:
	vE = 0
	v7 = vz
	v8 = vA
	v9 = vE
	wa = vB
	wb = vE
	wc = vC
	wd = vD
	goto aQ
p:
	vy = 0
	dC = vy
	dD = b
	dE = c
	dF = eM
	dG = d
	dH = eN
	dI = vy
	dJ = eO
	dK = eP
	dL = eQ
	dM = eR
	dN = eS
	goto N
aX:
	kP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	vx = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < vx {
		aO = kP
		aP = b
		aQ = c
		aR = kO
		aS = d
		aT = n
		aU = f
		aV = q
		aW = l
		aX = g
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(kP))) = vx + 1
	FM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = FM
	aP = b
	aQ = c
	aR = kO
	aS = d
	aT = n
	aU = f
	aV = q
	aW = l
	aX = g
	goto l
q:
	Fn557(m, eK)
	a = m.M
	Fn557(m, eL)
	a = m.M
	eV = eE
	eW = A
	eX = eF
	eY = d
	eZ = n
	e0 = eG
	e1 = eH
	e2 = eI
	e3 = 0
	e4 = eJ
	e5 = f
	e6 = q
	e7 = l
	e8 = g
	goto G
aY:
	vw = 0
	eE = vq
	eF = vr
	eG = vs
	eH = vt
	eI = vu
	eJ = vv
	eK = vw
	eL = vw
	goto q
t:
	vp = 0
	eE = u
	eF = dm
	eG = vp
	eH = r
	eI = im
	eJ = vp
	eK = ax
	eL = ay
	goto q
aZ:
	vo = 0
	eE = u
	eF = dm
	eG = vm
	eH = vn
	eI = vo
	eJ = vo
	eK = ax
	eL = ay
	goto q
a0:
	vi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < vi {
		goto a1
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = vj
	if vj != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a1:
	FI = Fn738(m)
	a = m.M
	if FI != 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vh
	vk = m.G1
	if b3 != 0 {
		goto dv
	}
	vl = 20997
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vk + vl
	FJ = m.G26
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)))
	FL = m.Env.PyErr_Format(m, FK, vk+42843, b+48)
	a = m.M
du:
	vm = b3
	vn = 0
	goto aZ
dx:
	F = b
	G = c
	H = t2
	I = 1135
	J = d
	K = y
	L = f
	N = z
	O = k
	P = g
	goto c
u:
	if ib != 0 {
		goto dy
	}
	kO = 0
	goto aX
b:
	t1 = m.G9
	kx = base.B2i32(k == t1)
	if k == t1 {
		ia = kx
		goto X
	}
	EU = m.G10
	if k == EU {
		ia = kx
		goto X
	}
	EV = m.G5
	if k == EV {
		ia = kx
		goto X
	}
	t2 = 0
	t3 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if t3 < t2 {
		goto dx
	}
	ia = t3
X:
	ib = ia
	n = y
	q = z
	l = k
	goto u
m:
	ET = m.G5
	m.Env.X_Py_Dealloc(m, ET)
	a = m.M
	y = di
	z = dj
	k = dk
	goto b
a2:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < sO {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = sO + 1
dz:
	Ds = m.G13
	sP = m.Env.PyObject_IsSubclass(m, bW, Ds)
	a = m.M
	sQ = 0
	Dt = m.G5
	if sP != -1 {
		goto dA
	}
	vF = 1105
	vG = bW
	kQ = Dt
	goto aV
dB:
	*(*int32)(unsafe.Add(a, uint32(bo)+20)) = kk
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = hV
	ss = m.Env.PyObject_IsSubclass(m, aw, bo)
	a = m.M
	CW = m.G5
	if ss != -1 {
		goto dC
	}
	st = 0
	wf = aw
	wg = 1096
	wh = CW
	wi = st
	wj = st
	wk = bo
	goto aP
v:
	k3 = 0
	k4 = hW
	k5 = hX
	k6 = hY
	k7 = d
	k8 = hZ
	k9 = h0
	la = h1
	lb = h2
	goto ay
dD:
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = j6
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = hU
	r2 = m.Env.PyObject_IsSubclass(m, av, bn)
	a = m.M
	Cq = m.G5
	if r2 != -1 {
		goto dE
	}
	r3 = 0
	sl = av
	sm = 1090
	sn = Cq
	so = r3
	sp = r3
	sq = bn
dF:
	sr = 0
	ww = sl
	wx = sm
	wy = sn
	wz = so
	wA = sp
	wB = sr
	wC = sr
	wD = sq
	goto aM
Y:
	ke = 0
	cd = ke
	ce = j7
	cf = j8
	cg = j9
	ch = d
	ci = ke
	cj = ka
	ck = ke
	cl = kb
	cm = kc
	cn = kd
	goto k
a3:
	Cd = m.G5
	hS = *(*int32)(unsafe.Add(a, uint32(Cd)))
	if 1073741823 < hS {
		goto a4
	}
	Ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ce))) = hS + 1
	if hS == 1073741823 {
		goto a4
	}
	Cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cf))) = hS + 2
a4:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	el = *(*int32)(unsafe.Add(a, uint32(c7)))
	if el < 1073741824 {
		goto dG
	}
	Cg = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)+84))
	hT = Ch
Z:
	rY = 0
	rZ = m.G5
	if -1 < hT {
		ib = rY
		n = rZ
		q = rY
		l = rZ
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < r0 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = r0 + 1
dH:
	Cj = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[5])))
	Cl = m.G5
	j5 = 0
	r1 = 1090
	hU = Fn577(m, Ck)
	a = m.M
	if hU == j5 {
		wl = av
		wm = r1
		wn = Cl
		wo = j5
		goto aO
	}
	Cm = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[6])))
	Co = m.G5
	j6 = Fn577(m, Cn)
	a = m.M
	if j6 != 0 {
		goto dI
	}
	wf = av
	wg = r1
	wh = Co
	wi = 0
	wj = j5
	wk = hU
	goto aP
e:
	hR = 0
	aO = bl
	aP = b
	aQ = c
	aR = bm
	aS = d
	aT = hR
	aU = e
	aV = hR
	aW = hR
	aX = hR
	goto l
aa:
	ek = 0
	az = jW
	aA = ek
	aB = jX
	aC = d
	aD = ek
	aE = jY
	aF = jZ
	aG = j0
	aH = j1
	aI = j2
	aJ = e
	aK = j3
	aL = ek
	aM = ek
	aN = ek
	goto f
a5:
	hQ = 0
	jW = hQ
	jX = rU
	jY = rV
	jZ = rW
	j0 = hQ
	j1 = hQ
	j2 = hQ
	j3 = rX
	goto aa
a6:
	rU = rR
	rV = rS
	rW = 0
	rX = rT
	goto a5
a7:
	m.Env.X_Py_Dealloc(m, rQ)
	a = m.M
	bl = rO
	bm = rP
	goto e
a:
	hP = 0
	F = b
	G = c
	H = h
	I = i
	J = d
	K = hP
	L = e
	N = hP
	O = hP
	P = hP
	goto c
a8:
	rN = 0
	e9 = rD
	fa = rE
	fb = rF
	fc = d
	fd = rG
	fe = rN
	ff = rN
	fg = rH
	fh = rI
	fi = rJ
	fj = e
	fk = rK
	fl = rL
	fm = rM
	goto aA
j:
	bU = 0
	rD = bR
	rE = bU
	rF = bS
	rG = bU
	rH = bU
	rI = bU
	rJ = bU
	rK = bU
	rL = bU
	rM = bT
	goto a8
w:
	ej = 0
	dC = ej
	dD = b
	dE = c
	dF = 1064
	dG = d
	dH = ej
	dI = ej
	dJ = a2
	dK = e
	dL = ej
	dM = ej
	dN = hO
	goto N
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hH
	B9 = m.G1
	Ca = m.G16
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)))
	Cc = m.Env.PyErr_Format(m, Cb, B9+54049, b+80)
	a = m.M
	rC = 0
	cd = hG
	ce = hI
	cf = rC
	cg = hJ
	ch = d
	ci = hK
	cj = hL
	ck = hM
	cl = e
	cm = hN
	cn = rC
	goto k
a9:
	hG = rv
	hH = rw
	hI = rx
	hJ = ry
	hK = 0
	hL = rz
	hM = rA
	hN = rB
	goto x
ba:
	ru = 0
	hG = ro
	hH = rp
	hI = rq
	hJ = rr
	hK = rs
	hL = ru
	hM = ru
	hN = rt
	goto x
bb:
	rn = 0
	cd = rg
	ce = rh
	cf = ri
	cg = rj
	ch = d
	ci = rk
	cj = rn
	ck = rn
	cl = e
	cm = rl
	cn = rm
	goto k
ab:
	bQ = 0
	if hw == bQ {
		eV = hv
		eW = hx
		eX = hy
		eY = hz
		eZ = bQ
		e0 = hA
		e1 = hB
		e2 = hC
		e3 = hD
		e4 = hE
		e5 = hF
		e6 = bQ
		e7 = bQ
		e8 = bQ
		goto G
	}
	S = hv
	B = hw
	T = hx
	U = hy
	V = hz
	W = hA
	X = hB
	Y = hC
	Z = hD
	aa = hE
	ab = hF
	ac = bQ
	E = bQ
	goto d
dk:
	lC = 0
	lD = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	if lC <= lD {
		lE = lD
		goto dl
	}
	ba = 0
	hv = ba
	hw = ao
	hx = ba
	hy = 1042
	hz = ba
	hA = lC
	hB = ba
	hC = ba
	hD = ba
	hE = ba
	hF = ba
	goto ab
bc:
	hv = q8
	hw = q9
	hx = 0
	hy = ra
	hz = d
	hA = rb
	hB = rc
	hC = rd
	hD = re
	hE = rf
	hF = e
	goto ab
bd:
	h = 0
	i = 1072
	goto a
ac:
	rU = 1073
	rV = 0
	rW = jV
	rX = bi
	goto a5
be:
	hu = 0
	iD = q5
	iE = b
	iF = c
	iG = q6
	iH = d
	iI = hu
	iJ = q7
	iK = e
	iL = hu
	iM = hu
	iN = hu
	goto dq
y:
	ei = 0
	fA = ei
	fB = ho
	fC = d
	fD = ei
	fE = hp
	fF = hq
	fG = hr
	fH = hs
	fI = ht
	fJ = e
	fK = ei
	fL = ei
	fM = ei
	goto aB
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = qZ
	B5 = m.G1
	B6 = m.G16
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)))
	B8 = m.Env.PyErr_Format(m, B7, B5+54049, b+144)
	a = m.M
	ho = q0
	hp = q1
	hq = 0
	hr = q2
	hs = q3
	ht = q4
	goto y
bg:
	qZ = qU
	q0 = qV
	q1 = qW
	q2 = qX
	q3 = 0
	q4 = qY
	goto bf
bh:
	h = 0
	i = 1076
	goto a
bi:
	eh = 0
	dp = eh
	dq = b
	dr = c
	ds = qQ
	dt = d
	du = eh
	dv = qR
	dw = qS
	dx = qT
	dy = e
	dz = eh
	dA = eh
	dB = eh
	goto L
bj:
	BH = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[7])))
	c0 = Fn577(m, BI)
	a = m.M
	if c0 != 0 {
		goto dJ
	}
	h = 0
	i = 1080
	goto a
ad:
	bl = jL
	bm = 0
	goto e
bk:
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[8])))
	cS = Fn577(m, zY)
	a = m.M
	if cS == 0 {
		goto bd
	}
	oC = m.Env.PyObject_IsSubclass(m, d, cS)
	a = m.M
	if oC != -1 {
		goto dK
	}
	rR = 1072
	rS = 0
	rT = cS
	goto a6
dL:
	n2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < n2 {
		goto bl
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = n3
	if n3 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bl:
	zA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(zA)+8))
	if g2 != 0 {
		goto dM
	}
	n4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = n4 + 35002
	zB = m.G16
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	zD = m.Env.PyErr_Format(m, zC, n4+54049, b+288)
	a = m.M
dN:
	bB = 0
	rD = o
	rE = bB
	rF = 1067
	rG = bB
	rH = af
	rI = bB
	rJ = bB
	rK = bB
	rL = bB
	rM = bB
	goto a8
dO:
	mu = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[2])))
	jb = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[9])))
	yb = *(*int32)(unsafe.Add(a, uint32(jb)+12))
	d1 = m.Env.X_PyDict_GetItem_KnownHash(m, ya, jb, yb)
	a = m.M
	if d1 == 0 {
		goto dP
	}
	mv = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < mv {
		aZ = d1
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = mv + 1
	aZ = d1
bm:
	yf = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	yg = m.G23
	if yf == yg {
		goto dQ
	}
	mC = b + 308
	d2 = aZ
	cI = 0
	mD = -2147483647
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cI
	yh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = yh
	d = Fn599(m, d2, mC, mD)
	a = m.M
	if cI == 0 {
		goto ae
	}
	mE = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < mE {
		goto ae
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = mF
	if mF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ae:
	mG = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < mG {
		goto bn
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = mH
	if mH != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
bn:
	if d != 0 {
		goto dS
	}
	cC = c
	cD = 0
	cE = 1047
	goto g
F:
	ja = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < mt {
		dP = ja
		dQ = b
		by = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ja))) = mt + 1
	x9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dP = x9
	dQ = b
	by = c
	goto o
dn:
	lK = m.Env.PyErr_Occurred(m)
	a = m.M
	if lK == 0 {
		goto dT
	}
	xF = m.G18
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	xH = m.Env.PyErr_GivenExceptionMatches(m, lK, xG)
	a = m.M
	if xH == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dT:
	lL = Fn592(m, i3)
	a = m.M
	if lL == 0 {
		goto aF
	}
	bz = lL
	goto ax
do:
	lO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lO {
		goto bo
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lP
	if lP != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bo:
	lQ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < lQ {
		goto bp
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = lR
	if lR != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bp:
	if lM != 0 {
		goto F
	}
	lS = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[2])))
	i4 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[10])))
	xJ = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	dV = m.Env.X_PyDict_GetItem_KnownHash(m, xI, i4, xJ)
	a = m.M
	if dV == 0 {
		goto dU
	}
	lT = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < lT {
		ap = dV
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = lT + 1
	ap = dV
bq:
	lW = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[2])))
	i5 = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[11])))
	xO = *(*int32)(unsafe.Add(a, uint32(i5)+12))
	dW = m.Env.X_PyDict_GetItem_KnownHash(m, xN, i5, xO)
	a = m.M
	if dW == 0 {
		goto dV
	}
	lX = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < lX {
		cG = dW
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = lX + 1
	cG = dW
br:
	l2 = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[2])))
	i6 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[12])))
	xT = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	dX = m.Env.X_PyDict_GetItem_KnownHash(m, xS, i6, xT)
	a = m.M
	if dX == 0 {
		goto dW
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < l3 {
		dY = dX
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = l3 + 1
	dY = dX
bs:
	l6 = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[2])))
	i7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[13])))
	xY = *(*int32)(unsafe.Add(a, uint32(i7)+12))
	dZ = m.Env.X_PyDict_GetItem_KnownHash(m, xX, i7, xY)
	a = m.M
	if dZ == 0 {
		goto dX
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < l7 {
		gR = dZ
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = l7 + 1
	gR = dZ
bt:
	bc = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if bc != 0 {
		goto dY
	}
	ma = 0
	iq = 1044
	ir = ma
	is = ma
	it = gR
	iu = dY
	iv = cG
	goto s
dU:
	lU = m.Env.PyErr_Occurred(m)
	a = m.M
	if lU == 0 {
		goto dZ
	}
	xK = m.G18
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	xM = m.Env.PyErr_GivenExceptionMatches(m, lU, xL)
	a = m.M
	if xM == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	lV = Fn592(m, i4)
	a = m.M
	if lV == 0 {
		goto aG
	}
	ap = lV
	goto bq
dV:
	lY = m.Env.PyErr_Occurred(m)
	a = m.M
	if lY == 0 {
		goto d0
	}
	xP = m.G18
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	xR = m.Env.PyErr_GivenExceptionMatches(m, lY, xQ)
	a = m.M
	if xR == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d0:
	lZ = Fn592(m, i5)
	a = m.M
	if lZ == 0 {
		goto aH
	}
	cG = lZ
	goto br
dW:
	l4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l4 == 0 {
		goto d1
	}
	xU = m.G18
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	xW = m.Env.PyErr_GivenExceptionMatches(m, l4, xV)
	a = m.M
	if xW == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d1:
	l5 = Fn592(m, i6)
	a = m.M
	if l5 == 0 {
		goto aI
	}
	dY = l5
	goto bs
dX:
	l8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l8 == 0 {
		goto d2
	}
	xZ = m.G18
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	x1 = m.Env.PyErr_GivenExceptionMatches(m, l8, x0)
	a = m.M
	if x1 == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	l9 = Fn592(m, i7)
	a = m.M
	if l9 == 0 {
		goto aJ
	}
	gR = l9
	goto bt
dY:
	*(*int32)(unsafe.Add(a, uint32(bc)+24)) = gR
	*(*int32)(unsafe.Add(a, uint32(bc)+20)) = dY
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = cG
	x2 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	x3 = m.G23
	if x2 == x3 {
		goto d3
	}
	mf = b + 308
	cH = 0
	mg = -2147483646
	d0 = ap
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bc
	x4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = x4
	aq = Fn599(m, d0, mf, mg)
	a = m.M
	if cH == 0 {
		goto af
	}
	mh = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < mh {
		goto af
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = mi
	if mi != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
af:
	mj = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < mj {
		goto bu
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = mk
	if mk != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bu:
	ml = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < ml {
		goto bv
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = mm
	if mm != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
bv:
	mn = 0
	if aq != 0 {
		goto d5
	}
	cC = c
	cD = mn
	cE = 1044
	goto g
d3:
	i8 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	mb = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < mb {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(i9))) = mb + 1
d6:
	mc = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < mc {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = mc + 1
d7:
	md = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < md {
		goto bw
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = me
	if me != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bw:
	mf = b + 304
	cH = i9
	mg = 3
	d0 = i8
	goto d4
d5:
	x5 = m.G9
	if aq == x5 {
		goto bx
	}
	x6 = m.G10
	if aq == x6 {
		goto bx
	}
	x7 = m.G5
	if aq != x7 {
		goto d8
	}
bx:
	x8 = m.G9
	mq = base.B2i32(aq == x8)
d9:
	mr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < mr {
		goto by
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ms
	if ms != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
by:
	if mq == 0 {
		goto dO
	}
	goto F
d8:
	mo = 0
	mp = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	if mo <= mp {
		mq = mp
		goto d9
	}
	ad = 0
	co = aq
	cp = ad
	cq = 1044
	cr = ad
	cs = ad
	ct = mo
	cu = ad
	cv = ad
	cw = ad
	cx = ad
	cy = ad
	cz = ad
	cA = ad
	cB = ad
	goto n
dP:
	mw = m.Env.PyErr_Occurred(m)
	a = m.M
	if mw == 0 {
		goto ea
	}
	yc = m.G18
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	ye = m.Env.PyErr_GivenExceptionMatches(m, mw, yd)
	a = m.M
	if ye == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ea:
	mx = Fn592(m, jb)
	a = m.M
	if mx == 0 {
		goto aK
	}
	aZ = mx
	goto bm
dQ:
	jc = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	my = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < my {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(jd))) = my + 1
eb:
	mz = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < mz {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = mz + 1
ec:
	mA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mA {
		goto bz
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mB
	if mB != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bz:
	mC = b + 304
	d2 = jc
	cI = jd
	mD = 2
	goto dR
dS:
	yi = m.G5
	if d == yi {
		mI = 0
		f = mI
		g = mI
		goto a3
	}
	yj = m.G1
	yk = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[14])))
	bd = Fn577(m, yk)
	a = m.M
	if bd != 0 {
		goto ed
	}
	mS = 0
ee:
	d4 = 0
	F = b
	G = c
	H = mS
	I = 1049
	J = d
	K = d4
	L = d4
	N = d4
	O = d4
	P = d4
	goto c
ef:
	cJ = Fn792(m, e)
	a = m.M
	if cJ != 0 {
		goto eg
	}
	h = mR
	i = 1050
	goto a
ed:
	yl = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	ym = m.G23
	if yl == ym {
		goto eh
	}
	mN = b + 308
	d3 = bd
	jg = 0
	mO = -2147483647
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jg
	yn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = yn
	e = Fn599(m, d3, mN, mO)
	a = m.M
	Fn557(m, jg)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < mP {
		goto bA
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = mQ
	if mQ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
bA:
	mR = 0
	if e != 0 {
		goto ef
	}
	mS = mR
	goto ee
eh:
	je = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	mJ = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < mJ {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(jf))) = mJ + 1
ej:
	mK = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < mK {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(je))) = mK + 1
ek:
	mL = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mL {
		goto bB
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mM
	if mM != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bB:
	mN = b + 304
	d3 = je
	jg = jf
	mO = 2
	goto ei
eg:
	ar = Fn793(m, cJ)
	a = m.M
	if ar == 0 {
		bR = cJ
		bS = 1050
		bT = 0
		goto j
	}
	mT = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < mT {
		goto bC
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = mU
	if mU != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bC:
	yo = m.G9
	if ar == yo {
		goto bD
	}
	yp = m.G10
	if ar == yp {
		goto bD
	}
	yq = m.G5
	if ar != yq {
		goto el
	}
bD:
	yr = m.G9
	mX = base.B2i32(ar == yr)
em:
	mY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mY {
		goto bE
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mZ
	if mZ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bE:
	if mX == 0 {
		goto en
	}
	m0 = 0
	jh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m1 = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < m1 {
		bl = jh
		bm = m0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(jh))) = m1 + 1
	ys = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = ys
	bm = m0
	goto e
el:
	mV = 0
	mW = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	if mV <= mW {
		mX = mW
		goto em
	}
	a0 = 0
	eV = a0
	eW = ar
	eX = 1050
	eY = d
	eZ = a0
	e0 = a0
	e1 = a0
	e2 = a0
	e3 = a0
	e4 = a0
	e5 = e
	e6 = a0
	e7 = a0
	e8 = mV
	goto G
en:
	m2 = 0
	yt = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[15])))
	d5 = Fn577(m, yu)
	a = m.M
	if d5 == 0 {
		h = m2
		i = 1054
		goto a
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < m3 {
		goto bF
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = m4
	if m4 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
bF:
	if d != d5 {
		goto eo
	}
	ji = 0
	cK = Fn724(m, e, ji, ji)
	a = m.M
	if cK != 0 {
		goto ep
	}
	h = ji
	i = 1055
	goto a
eo:
	m9 = 1056
	yz = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[16])))
	be = Fn577(m, yA)
	a = m.M
	if be == 0 {
		h = m2
		i = m9
		goto a
	}
	yB = *(*int32)(unsafe.Add(a, uint32(be)+4))
	yC = m.G23
	if yB == yC {
		goto eq
	}
	ne = b + 308
	d6 = be
	jm = 0
	nf = -2147483647
er:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jm
	as = Fn599(m, d6, ne, nf)
	a = m.M
	Fn557(m, jm)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < ng {
		goto bG
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = nh
	if nh != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
bG:
	gT = 0
	if as == gT {
		h = gT
		i = m9
		goto a
	}
	yD = m.G9
	if as == yD {
		goto bH
	}
	yE = m.G10
	if as == yE {
		goto bH
	}
	yF = m.G5
	if as != yF {
		goto es
	}
bH:
	yG = m.G9
	nk = base.B2i32(as == yG)
et:
	nl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < nl {
		goto bI
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = nm
	if nm != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bI:
	if nk == 0 {
		goto eu
	}
	yH = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[17])))
	bf = Fn577(m, yI)
	a = m.M
	if bf != 0 {
		goto ev
	}
	h = gT
	i = 1057
	goto a
ep:
	yv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m5 = *(*int32)(unsafe.Add(a, uint32(yv)+12))
	if m5 != 0 {
		goto ew
	}
	m6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = m6 + 34621
	yw = m.G16
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	yy = m.Env.PyErr_Format(m, yx, m6+54049, b+64)
	a = m.M
ex:
	rR = 1055
	rS = 0
	rT = cK
	goto a6
ey:
	jj = 0
	m7 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < m7 {
		bl = gS
		bm = jj
		goto e
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = m8
	if m8 != 0 {
		bl = gS
		bm = jj
		goto e
	}
	rO = gS
	rP = jj
	rQ = cK
	goto a7
ew:
	gS = Fn791(m, m5, cK)
	a = m.M
	if gS != 0 {
		goto ey
	}
	goto ex
eq:
	jk = *(*int32)(unsafe.Add(a, uint32(be)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(be)+12))
	na = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < na {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(jl))) = na + 1
ez:
	nb = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < nb {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(jk))) = nb + 1
eA:
	nc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < nc {
		goto bJ
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = nd
	if nd != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bJ:
	ne = b + 304
	d6 = jk
	jm = jl
	nf = 2
	goto er
es:
	ni = 0
	nj = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	if ni <= nj {
		nk = nj
		goto et
	}
	a1 = 0
	co = as
	cp = a1
	cq = 1056
	cr = d
	cs = a1
	ct = ni
	cu = a1
	cv = a1
	cw = a1
	cx = a1
	cy = e
	cz = a1
	cA = a1
	cB = a1
	goto n
eu:
	yM = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[18])))
	cL = Fn577(m, yN)
	a = m.M
	if cL != 0 {
		goto eB
	}
	h = gT
	i = 1059
	goto a
ev:
	nn = 1057
	jn = 0
	ae = Fn794(m, c, e)
	a = m.M
	if ae == jn {
		bR = bf
		bS = nn
		bT = jn
		goto j
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	yK = m.G32
	if yJ != yK {
		goto eC
	}
	no = *(*int32)(unsafe.Add(a, uint32(ae)))
	if no <= 1073741823 {
		goto eD
	}
	bh = ae
ag:
	gV = Fn579(m, bf, bh)
	a = m.M
	if gV != 0 {
		goto eE
	}
	d7 = 0
	jW = bf
	jX = 1057
	jY = d7
	jZ = d7
	j0 = d7
	j1 = d7
	j2 = d7
	j3 = bh
	goto aa
bK:
	if 1073741823 < jo {
		bh = gU
		goto ag
	}
	nr = jo + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = nr
	if nr != 0 {
		bh = gU
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	bh = gU
	goto ag
eC:
	nq = m.Env.PySequence_Tuple(m, ae)
	a = m.M
	if nq != 0 {
		goto eF
	}
	bg = 0
	e9 = bf
	fa = bg
	fb = nn
	fc = d
	fd = bg
	fe = bg
	ff = ae
	fg = bg
	fh = bg
	fi = bg
	fj = e
	fk = bg
	fl = bg
	fm = jn
	goto aA
eD:
	np = no + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = np
	jo = np
	gU = ae
	goto bK
eF:
	yL = *(*int32)(unsafe.Add(a, uint32(ae)))
	jo = yL
	gU = nq
	goto bK
eE:
	ns = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ns {
		goto bL
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = nt
	if nt != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bL:
	jp = 0
	nu = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < nu {
		bl = gV
		bm = jp
		goto e
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = nv
	if nv != 0 {
		bl = gV
		bm = jp
		goto e
	}
	rO = gV
	rP = jp
	rQ = bh
	goto a7
eB:
	nw = m.Env.PyObject_IsSubclass(m, d, cL)
	a = m.M
	if nw == -1 {
		gW = 0
		eM = 1059
		eN = gW
		eO = cL
		eP = e
		eQ = gW
		eR = gW
		eS = gW
		goto p
	}
	nx = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < nx {
		goto bM
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ny
	if ny != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
bM:
	if nw == 0 {
		goto bk
	}
	yO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(yO)+8))
	if gX == 0 {
		nz = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = nz + 35002
		yP = m.G16
		yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
		yR = m.Env.PyErr_Format(m, yQ, nz+54049, b+224)
		a = m.M
		h = 0
		i = 1060
		goto a
	}
	yS = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[19])))
	yT = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	nB = *(*int32)(unsafe.Add(a, uint32(yT)+72))
	if nB == 0 {
		goto eG
	}
	yU = m.T0[nB].(func(*base.Module, int32, int32) int32)(m, gX, nA)
	a = m.M
	cM = yU
eH:
	cN = 0
	if cM != 0 {
		goto eI
	}
	h = cN
	i = 1060
	goto a
eG:
	yV = m.Env.PyObject_GetAttr(m, gX, nA)
	a = m.M
	cM = yV
	goto eH
eI:
	nC = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < nC {
		goto bN
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = nD
	if nD != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bN:
	yW = m.G5
	if cM != yW {
		goto ah
	}
	yX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(yX)+8))
	if gY != 0 {
		goto eJ
	}
	nE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = nE + 35002
	yY = m.G16
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)))
	y0 = m.Env.PyErr_Format(m, yZ, nE+54049, b+240)
	a = m.M
	h = cN
	i = 1061
	goto a
ah:
	zf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	zg = *(*int32)(unsafe.Add(a, uint32(zf)+16))
	if zg != 0 {
		goto eK
	}
	nO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = nO + 12301
	zh = m.G16
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	zj = m.Env.PyErr_Format(m, zi, nO+54049, b+272)
	a = m.M
	h = cN
	i = 1064
	goto a
eJ:
	y1 = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[20])))
	y2 = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	nG = *(*int32)(unsafe.Add(a, uint32(y2)+72))
	if nG == 0 {
		goto eL
	}
	y3 = m.T0[nG].(func(*base.Module, int32, int32) int32)(m, gY, nF)
	a = m.M
	cO = y3
eM:
	if cO != 0 {
		goto eN
	}
	h = cN
	i = 1061
	goto a
eL:
	y4 = m.Env.PyObject_GetAttr(m, gY, nF)
	a = m.M
	cO = y4
	goto eM
eN:
	nH = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < nH {
		goto bO
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = nI
	if nI != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bO:
	y5 = m.G5
	if cO != y5 {
		goto ah
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(y6)+8))
	if gZ == 0 {
		nJ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+256)) = nJ + 35002
		y7 = m.G16
		y8 = *(*int32)(unsafe.Add(a, uint32(y7)))
		y9 = m.Env.PyErr_Format(m, y8, nJ+54049, b+256)
		a = m.M
		h = cN
		i = 1062
		goto a
	}
	za = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[21])))
	zb = *(*int32)(unsafe.Add(a, uint32(gZ)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(zb)+72))
	if nL == 0 {
		goto eO
	}
	zc = m.T0[nL].(func(*base.Module, int32, int32) int32)(m, gZ, nK)
	a = m.M
	cP = zc
eP:
	if cP != 0 {
		goto eQ
	}
	h = cN
	i = 1062
	goto a
eO:
	zd = m.Env.PyObject_GetAttr(m, gZ, nK)
	a = m.M
	cP = zd
	goto eP
eQ:
	nM = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < nM {
		goto bP
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = nN
	if nN != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bP:
	ze = m.G5
	if cP == ze {
		goto bk
	}
	goto ah
eK:
	nP = 0
	a2 = m.Env.PySet_New(m, nP)
	a = m.M
	if a2 == 0 {
		h = nP
		i = 1064
		goto a
	}
	nQ = 0
	zk = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[19])))
	zm = m.Env.PySet_Add(m, a2, zl)
	a = m.M
	if zm < nQ {
		hO = nQ
		goto w
	}
	nR = 0
	zn = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[20])))
	zp = m.Env.PySet_Add(m, a2, zo)
	a = m.M
	if zp < nR {
		hO = nR
		goto w
	}
	jq = 0
	zq = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[21])))
	zs = m.Env.PySet_Add(m, a2, zr)
	a = m.M
	if zs < jq {
		hO = jq
		goto w
	}
	zt = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	zv = *(*int32)(unsafe.Add(a, uint32(zu)+16))
	g0 = Fn737(m, zt+837524, zv, a2)
	a = m.M
	if g0 == 0 {
		hO = jq
		goto w
	}
	nS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < nS {
		goto bQ
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = nT
	if nT != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bQ:
	nU = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < nU {
		goto bR
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = nV
	if nV != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
bR:
	zw = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[22])))
	o = Fn577(m, zx)
	a = m.M
	if o == 0 {
		h = 0
		i = 1065
		goto a
	}
	jr = 0
	bA = Fn724(m, e, jr, jr)
	a = m.M
	if bA == 0 {
		bR = o
		bS = 1066
		bT = jr
		goto j
	}
	zy = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nW = *(*int32)(unsafe.Add(a, uint32(zz)+12))
	if nW == 0 {
		js = 0
		rv = o
		rw = zy + 34621
		rx = bA
		ry = 1066
		rz = js
		rA = js
		rB = js
		goto a9
	}
	af = Fn791(m, nW, bA)
	a = m.M
	if af != 0 {
		goto dL
	}
	nX = o
	nY = bA
	nZ = 1066
	n0 = d
	n1 = e
	goto dp
eR:
	zI = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(zJ)+8))
	if g3 != 0 {
		goto eS
	}
	ro = o
	rp = zI + 35002
	rq = ag
	rr = 1068
	rs = af
	rt = 0
	goto ba
dM:
	zE = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[19])))
	zF = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	n6 = *(*int32)(unsafe.Add(a, uint32(zF)+72))
	if n6 == 0 {
		goto eT
	}
	zG = m.T0[n6].(func(*base.Module, int32, int32) int32)(m, g2, n5)
	a = m.M
	ag = zG
eU:
	if ag != 0 {
		goto eR
	}
	goto dN
eT:
	zH = m.Env.PyObject_GetAttr(m, g2, n5)
	a = m.M
	ag = zH
	goto eU
eS:
	zK = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[20])))
	zL = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	n8 = *(*int32)(unsafe.Add(a, uint32(zL)+72))
	if n8 == 0 {
		goto eV
	}
	zM = m.T0[n8].(func(*base.Module, int32, int32) int32)(m, g3, n7)
	a = m.M
	a3 = zM
eW:
	if a3 != 0 {
		goto eX
	}
	jt = 0
	rg = o
	rh = ag
	ri = jt
	rj = 1068
	rk = af
	rl = jt
	rm = jt
	goto bb
eV:
	zN = m.Env.PyObject_GetAttr(m, g3, n7)
	a = m.M
	a3 = zN
	goto eW
eX:
	zO = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(zP)+8))
	if g4 == 0 {
		n9 = 0
		hG = o
		hH = zO + 35002
		hI = ag
		hJ = 1069
		hK = af
		hL = a3
		hM = n9
		hN = n9
		goto x
	}
	zQ = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[21])))
	zR = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(zR)+72))
	if ob == 0 {
		goto eY
	}
	zS = m.T0[ob].(func(*base.Module, int32, int32) int32)(m, g4, oa)
	a = m.M
	bC = zS
eZ:
	if bC != 0 {
		goto e0
	}
	g5 = 0
	cd = o
	ce = ag
	cf = g5
	cg = 1069
	ch = d
	ci = af
	cj = a3
	ck = g5
	cl = e
	cm = g5
	cn = g5
	goto k
eY:
	zT = m.Env.PyObject_GetAttr(m, g4, oa)
	a = m.M
	bC = zT
	goto eZ
e0:
	zU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	zV = m.G23
	if zU == zV {
		goto e1
	}
	cQ = o
	og = b + 304 | 4
	oh = -2147483647
	g6 = 0
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = g6
	zW = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[23])))
	if bD == 0 {
		ow = cQ
		ox = ag
		oy = g6
		oz = af
		oA = a3
		oB = bC
		goto e3
	}
	oi = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < oi {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = oi + 1
e4:
	oj = m.Env.PyObject_Vectorcall(m, cQ, og, oh, bD)
	a = m.M
	Fn557(m, g6)
	a = m.M
	ok = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ok {
		goto bS
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ol
	if ol != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bS:
	om = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < om {
		goto bT
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = on
	if on != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bT:
	oo = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < oo {
		goto bU
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = op
	if op != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bU:
	oq = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < oq {
		goto bV
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = or
	if or != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bV:
	os = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < os {
		goto bW
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ot
	if ot != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bW:
	ou = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ou {
		goto bX
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ov
	if ov != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bX:
	if oj != 0 {
		jL = oj
		goto ad
	}
	cR = 0
	ow = cR
	ox = cR
	oy = cR
	oz = cR
	oA = cR
	oB = cR
e3:
	q8 = ow
	q9 = ox
	ra = 1065
	rb = 0
	rc = oy
	rd = oz
	re = oA
	rf = oB
	goto bc
e1:
	ju = *(*int32)(unsafe.Add(a, uint32(o)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	oc = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < oc {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(jv))) = oc + 1
e5:
	od = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < od {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = od + 1
e6:
	oe = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < oe {
		goto bY
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = of
	if of != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bY:
	cQ = ju
	og = b + 304
	oh = 2
	g6 = jv
	goto e2
dK:
	oD = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < oD {
		goto bZ
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = oE
	if oE != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bZ:
	if oC == 0 {
		goto b0
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(zZ)+8))
	if g7 != 0 {
		goto e7
	}
	oF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = oF + 35002
	z0 = m.G16
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	z2 = m.Env.PyErr_Format(m, z1, oF+54049, b+160)
	a = m.M
	goto bd
b0:
	AQ = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[24])))
	cW = Fn577(m, AR)
	a = m.M
	if cW == 0 {
		goto bh
	}
	ps = m.Env.PyObject_IsSubclass(m, d, cW)
	a = m.M
	if ps != -1 {
		goto e8
	}
	bR = cW
	bS = 1076
	bT = 0
	goto j
e7:
	z3 = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[19])))
	z4 = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(z4)+72))
	if oH == 0 {
		goto e9
	}
	z5 = m.T0[oH].(func(*base.Module, int32, int32) int32)(m, g7, oG)
	a = m.M
	cT = z5
fa:
	d8 = 0
	jw = 1072
	if cT == d8 {
		h = d8
		i = jw
		goto a
	}
	oI = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < oI {
		goto b1
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = oJ
	if oJ != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
b1:
	z7 = m.G5
	if cT != z7 {
		goto b2
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(z8)+8))
	if g8 != 0 {
		goto fb
	}
	oK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = oK + 35002
	z9 = m.G16
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)))
	Ab = m.Env.PyErr_Format(m, Aa, oK+54049, b+176)
	a = m.M
	h = d8
	i = jw
	goto a
e9:
	z6 = m.Env.PyObject_GetAttr(m, g7, oG)
	a = m.M
	cT = z6
	goto fa
b2:
	Ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)+16))
	if Ai != 0 {
		goto fc
	}
	oP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oP + 12301
	Aj = m.G16
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)))
	Al = m.Env.PyErr_Format(m, Ak, oP+54049, b+192)
	a = m.M
	h = d8
	i = 1073
	goto a
fb:
	Ac = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[20])))
	Ad = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	oM = *(*int32)(unsafe.Add(a, uint32(Ad)+72))
	if oM == 0 {
		goto fd
	}
	Ae = m.T0[oM].(func(*base.Module, int32, int32) int32)(m, g8, oL)
	a = m.M
	cU = Ae
fe:
	if cU == 0 {
		h = d8
		i = jw
		goto a
	}
	oN = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < oN {
		goto b3
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = oO
	if oO != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
b3:
	Ag = m.G5
	if cU == Ag {
		goto b0
	}
	goto b2
fd:
	Af = m.Env.PyObject_GetAttr(m, g8, oL)
	a = m.M
	cU = Af
	goto fe
fc:
	oQ = 0
	bi = m.Env.PySet_New(m, oQ)
	a = m.M
	if bi == 0 {
		h = oQ
		i = 1073
		goto a
	}
	oR = 0
	Am = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[19])))
	Ao = m.Env.PySet_Add(m, bi, An)
	a = m.M
	if Ao < oR {
		jV = oR
		goto ac
	}
	jx = 0
	Ap = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[20])))
	Ar = m.Env.PySet_Add(m, bi, Aq)
	a = m.M
	if Ar < jx {
		jV = jx
		goto ac
	}
	As = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Au = *(*int32)(unsafe.Add(a, uint32(At)+16))
	g9 = Fn737(m, As+837524, Au, bi)
	a = m.M
	if g9 == 0 {
		jV = jx
		goto ac
	}
	oS = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < oS {
		goto b4
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = oT
	if oT != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
b4:
	oU = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < oU {
		goto b5
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = oV
	if oV != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
b5:
	Av = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[25])))
	v = Fn577(m, Aw)
	a = m.M
	if v == 0 {
		h = 0
		i = 1074
		goto a
	}
	jy = 0
	bE = Fn724(m, e, jy, jy)
	a = m.M
	if bE == 0 {
		q5 = jy
		q6 = 1074
		q7 = v
		goto be
	}
	Ax = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oW = *(*int32)(unsafe.Add(a, uint32(Ay)+12))
	if oW == 0 {
		qU = Ax + 34621
		qV = 1074
		qW = v
		qX = 0
		qY = bE
		goto bg
	}
	a4 = Fn791(m, oW, bE)
	a = m.M
	if a4 == 0 {
		jz = 0
		ho = 1074
		hp = v
		hq = jz
		hr = jz
		hs = jz
		ht = bE
		goto y
	}
	oX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < oX {
		goto b6
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = oY
	if oY != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
b6:
	Az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(Az)+8))
	if ha != 0 {
		goto ff
	}
	oZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = oZ + 35002
	AA = m.G16
	AB = *(*int32)(unsafe.Add(a, uint32(AA)))
	AC = m.Env.PyErr_Format(m, AB, oZ+54049, b+208)
	a = m.M
fg:
	bF = 0
	f1 = bF
	f2 = b
	f3 = c
	f4 = 1074
	f5 = d
	f6 = bF
	f7 = v
	f8 = bF
	f9 = bF
	ga = a4
	gb = e
	gc = bF
	gd = bF
	ge = bF
	goto aC
fh:
	AH = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(AI)+8))
	if hb != 0 {
		goto fi
	}
	qZ = AH + 35002
	q0 = 1074
	q1 = v
	q2 = 0
	q3 = a4
	q4 = a5
	goto bf
ff:
	AD = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[19])))
	AE = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	o1 = *(*int32)(unsafe.Add(a, uint32(AE)+72))
	if o1 == 0 {
		goto fj
	}
	AF = m.T0[o1].(func(*base.Module, int32, int32) int32)(m, ha, o0)
	a = m.M
	a5 = AF
fk:
	if a5 != 0 {
		goto fh
	}
	goto fg
fj:
	AG = m.Env.PyObject_GetAttr(m, ha, o0)
	a = m.M
	a5 = AG
	goto fk
fi:
	AJ = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[20])))
	AK = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	o3 = *(*int32)(unsafe.Add(a, uint32(AK)+72))
	if o3 == 0 {
		goto fl
	}
	AL = m.T0[o3].(func(*base.Module, int32, int32) int32)(m, hb, o2)
	a = m.M
	bG = AL
fm:
	if bG != 0 {
		goto fn
	}
	o4 = 0
	ho = 1074
	hp = v
	hq = o4
	hr = o4
	hs = a4
	ht = a5
	goto y
fl:
	AM = m.Env.PyObject_GetAttr(m, hb, o2)
	a = m.M
	bG = AM
	goto fm
fn:
	AN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	AO = m.G23
	if AN == AO {
		goto fo
	}
	o9 = b + 304 | 4
	hc = 0
	pa = -2147483647
	cV = v
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hc
	AP = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[26])))
	if bH == 0 {
		pn = bG
		po = hc
		pp = cV
		pq = a4
		pr = a5
		goto fq
	}
	pb = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < pb {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = pb + 1
fr:
	pc = m.Env.PyObject_Vectorcall(m, cV, o9, pa, bH)
	a = m.M
	Fn557(m, hc)
	a = m.M
	pd = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pd {
		goto b7
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pe
	if pe != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
b7:
	pf = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pf {
		goto b8
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pg
	if pg != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
b8:
	ph = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ph {
		goto b9
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = pi
	if pi != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
b9:
	pj = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < pj {
		goto ca
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = pk
	if pk != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ca:
	pl = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < pl {
		goto cb
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = pm
	if pm != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
cb:
	if pc != 0 {
		jL = pc
		goto ad
	}
	d9 = 0
	pn = d9
	po = d9
	pp = d9
	pq = d9
	pr = d9
fq:
	jC = 0
	hv = jC
	hw = pn
	hx = po
	hy = 1074
	hz = d
	hA = pp
	hB = jC
	hC = jC
	hD = pq
	hE = pr
	hF = e
	goto ab
fo:
	jA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	jB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	o5 = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < o5 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(jB))) = o5 + 1
fs:
	o6 = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < o6 {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(jA))) = o6 + 1
ft:
	o7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < o7 {
		goto cc
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = o8
	if o8 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
cc:
	o9 = b + 304
	hc = jB
	pa = 2
	cV = jA
	goto fp
e8:
	pt = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < pt {
		goto cd
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = pu
	if pu != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
cd:
	if ps == 0 {
		goto bj
	}
	AS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(AS)+8))
	if hd == 0 {
		pv = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = pv + 35002
		AT = m.G16
		AU = *(*int32)(unsafe.Add(a, uint32(AT)))
		AV = m.Env.PyErr_Format(m, AU, pv+54049, b+96)
		a = m.M
		goto bh
	}
	AW = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[19])))
	AX = *(*int32)(unsafe.Add(a, uint32(hd)+4))
	px = *(*int32)(unsafe.Add(a, uint32(AX)+72))
	if px == 0 {
		goto fu
	}
	AY = m.T0[px].(func(*base.Module, int32, int32) int32)(m, hd, pw)
	a = m.M
	cX = AY
fv:
	ea = 0
	jD = 1076
	if cX == ea {
		h = ea
		i = jD
		goto a
	}
	py = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < py {
		goto ce
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = pz
	if pz != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ce:
	A0 = m.G5
	if cX != A0 {
		goto cf
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	he = *(*int32)(unsafe.Add(a, uint32(A1)+8))
	if he != 0 {
		goto fw
	}
	pA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = pA + 35002
	A2 = m.G16
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)))
	A4 = m.Env.PyErr_Format(m, A3, pA+54049, b+112)
	a = m.M
	h = ea
	i = jD
	goto a
fu:
	AZ = m.Env.PyObject_GetAttr(m, hd, pw)
	a = m.M
	cX = AZ
	goto fv
cf:
	Ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+16))
	if Bb != 0 {
		goto fx
	}
	pF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = pF + 12301
	Bc = m.G16
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	Be = m.Env.PyErr_Format(m, Bd, pF+54049, b+128)
	a = m.M
	h = ea
	i = 1077
	goto a
fw:
	A5 = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[20])))
	A6 = *(*int32)(unsafe.Add(a, uint32(he)+4))
	pC = *(*int32)(unsafe.Add(a, uint32(A6)+72))
	if pC == 0 {
		goto fy
	}
	A7 = m.T0[pC].(func(*base.Module, int32, int32) int32)(m, he, pB)
	a = m.M
	cY = A7
fz:
	if cY == 0 {
		h = ea
		i = jD
		goto a
	}
	pD = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < pD {
		goto cg
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = pE
	if pE != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
cg:
	A9 = m.G5
	if cY == A9 {
		goto bj
	}
	goto cf
fy:
	A8 = m.Env.PyObject_GetAttr(m, he, pB)
	a = m.M
	cY = A8
	goto fz
fx:
	pG = 0
	at = m.Env.PySet_New(m, pG)
	a = m.M
	if at == 0 {
		h = pG
		i = 1077
		goto a
	}
	pH = 0
	jE = 1077
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[19])))
	Bh = m.Env.PySet_Add(m, at, Bg)
	a = m.M
	if Bh < pH {
		bR = at
		bS = jE
		bT = pH
		goto j
	}
	jF = 0
	Bi = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[20])))
	Bk = m.Env.PySet_Add(m, at, Bj)
	a = m.M
	if Bk < jF {
		bR = at
		bS = jE
		bT = jF
		goto j
	}
	Bl = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm)+16))
	hf = Fn737(m, Bl+837524, Bn, at)
	a = m.M
	if hf == 0 {
		bR = at
		bS = jE
		bT = jF
		goto j
	}
	pI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < pI {
		goto ch
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = pJ
	if pJ != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ch:
	pK = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < pK {
		goto ci
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = pL
	if pL != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
ci:
	Bo = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[27])))
	s = Fn577(m, Bp)
	a = m.M
	if s == 0 {
		h = 0
		i = 1078
		goto a
	}
	jG = 0
	bI = Fn724(m, e, jG, jG)
	a = m.M
	if bI == 0 {
		qQ = 1078
		qR = jG
		qS = 0
		qT = s
		goto bi
	}
	Bq = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	pM = *(*int32)(unsafe.Add(a, uint32(Br)+12))
	if pM == 0 {
		pN = 0
		ro = pN
		rp = Bq + 34621
		rq = bI
		rr = 1078
		rs = s
		rt = pN
		goto ba
	}
	au = Fn791(m, pM, bI)
	a = m.M
	if au == 0 {
		hg = 0
		rg = hg
		rh = bI
		ri = hg
		rj = 1078
		rk = s
		rl = hg
		rm = hg
		goto bb
	}
	pO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < pO {
		goto cj
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = pP
	if pP != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
cj:
	Bs = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(Bt)+8))
	if hh == 0 {
		qU = Bs + 35002
		qV = 1078
		qW = 0
		qX = s
		qY = au
		goto bg
	}
	Bu = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[19])))
	Bv = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(Bv)+72))
	if pR == 0 {
		goto fA
	}
	Bw = m.T0[pR].(func(*base.Module, int32, int32) int32)(m, hh, pQ)
	a = m.M
	a6 = Bw
fB:
	if a6 != 0 {
		goto fC
	}
	jH = 0
	ho = 1078
	hp = jH
	hq = jH
	hr = s
	hs = jH
	ht = au
	goto y
fA:
	Bx = m.Env.PyObject_GetAttr(m, hh, pQ)
	a = m.M
	a6 = Bx
	goto fB
fC:
	By = m.G1
	Bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(Bz)+8))
	if hi == 0 {
		jI = 0
		hG = jI
		hH = By + 35002
		hI = a6
		hJ = 1078
		hK = s
		hL = jI
		hM = au
		hN = jI
		goto x
	}
	BA = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[20])))
	BB = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	pT = *(*int32)(unsafe.Add(a, uint32(BB)+72))
	if pT == 0 {
		goto fD
	}
	BC = m.T0[pT].(func(*base.Module, int32, int32) int32)(m, hi, pS)
	a = m.M
	bJ = BC
fE:
	if bJ != 0 {
		goto fF
	}
	eb = 0
	cd = eb
	ce = a6
	cf = eb
	cg = 1078
	ch = d
	ci = s
	cj = eb
	ck = au
	cl = e
	cm = eb
	cn = eb
	goto k
fD:
	BD = m.Env.PyObject_GetAttr(m, hi, pS)
	a = m.M
	bJ = BD
	goto fE
fF:
	BE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	BF = m.G23
	if BE == BF {
		goto fG
	}
	hj = 0
	pY = b + 304 | 4
	pZ = -2147483647
	cZ = s
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hj
	BG = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[26])))
	if bK == 0 {
		qc = hj
		qd = a6
		qe = cZ
		qf = bJ
		qg = au
		goto fI
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < p0 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = p0 + 1
fJ:
	p1 = m.Env.PyObject_Vectorcall(m, cZ, pY, pZ, bK)
	a = m.M
	Fn557(m, hj)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < p2 {
		goto ck
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = p3
	if p3 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ck:
	p4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < p4 {
		goto cl
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = p5
	if p5 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cl:
	p6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < p6 {
		goto cm
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = p7
	if p7 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
cm:
	p8 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < p8 {
		goto cn
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = p9
	if p9 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cn:
	qa = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < qa {
		goto co
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = qb
	if qb != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
co:
	if p1 != 0 {
		jL = p1
		goto ad
	}
	ec = 0
	qc = ec
	qd = ec
	qe = ec
	qf = ec
	qg = ec
fI:
	qh = 0
	q8 = qc
	q9 = qd
	ra = 1078
	rb = qh
	rc = qh
	rd = qe
	re = qf
	rf = qg
	goto bc
fG:
	jJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	pU = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < pU {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(jK))) = pU + 1
fK:
	pV = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < pV {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(jJ))) = pV + 1
fL:
	pW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < pW {
		goto cp
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = pX
	if pX != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cp:
	hj = jK
	pY = b + 304
	pZ = 2
	cZ = jJ
	goto fH
dJ:
	BJ = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[18])))
	ed = Fn577(m, BK)
	a = m.M
	if ed == 0 {
		q5 = 0
		q6 = 1080
		q7 = c0
		goto be
	}
	BL = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[8])))
	hk = Fn577(m, BM)
	a = m.M
	if hk == 0 {
		qQ = 1080
		qR = c0
		qS = 0
		qT = ed
		goto bi
	}
	BN = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[24])))
	hl = Fn577(m, BO)
	a = m.M
	if hl != 0 {
		goto fM
	}
	qi = 0
fN:
	qj = 0
	jW = qj
	jX = 1080
	jY = c0
	jZ = 0
	j0 = ed
	j1 = qi
	j2 = qj
	j3 = hk
	goto aa
fO:
	j = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if j != 0 {
		goto fP
	}
	ee = 0
	S = ee
	B = jM
	T = hk
	U = 1080
	V = d
	W = c0
	X = ee
	Y = ed
	Z = hl
	aa = ee
	ab = e
	ac = ee
	E = ee
	goto d
fM:
	BP = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[28])))
	jM = Fn577(m, BQ)
	a = m.M
	if jM != 0 {
		goto fO
	}
	qi = hl
	goto fN
fP:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = jM
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = hl
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = hk
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ed
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c0
	ef = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ef {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ef + 1
	if ef == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ef
	if ef != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	qk = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < qk {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = qk + 1
fQ:
	p = 0
	Fn557(m, p)
	a = m.M
	eg = 1081
	BR = m.Env.PyObject_IsSubclass(m, d, c1)
	a = m.M
	switch BR + 1 {
	case 0:
		S = p
		B = j
		T = p
		U = eg
		V = d
		W = p
		X = p
		Y = p
		Z = p
		aa = p
		ab = e
		ac = c1
		E = p
		goto d
	case 1:
		goto fR
	default:
		a7 = c1
	}
z:
	jN = 1082
	ah = Fn795(m, c, e)
	a = m.M
	if ah == 0 {
		ix = j
		iy = jN
		iz = d
		iA = e
		iB = a7
		iC = p
		goto r
	}
	BW = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	BX = m.G32
	if BW != BX {
		goto fS
	}
	qp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if qp <= 1073741823 {
		goto fT
	}
	bj = ah
aj:
	qt = Fn579(m, a7, bj)
	a = m.M
	if qt != 0 {
		goto fU
	}
	j7 = j
	j8 = 0
	j9 = jN
	ka = bj
	kb = e
	kc = a7
	kd = p
	goto Y
ak:
	jU = 0
	aO = qt
	aP = b
	aQ = c
	aR = 0
	aS = d
	aT = jU
	aU = e
	aV = jU
	aW = jU
	aX = a7
	goto l
fV:
	qy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= qy {
		goto cq
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = qz
	if qz != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cq:
	BZ = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[29])))
	c5 = Fn577(m, B0)
	a = m.M
	if c5 != 0 {
		goto fW
	}
	qO = 0
	qP = 1084
fX:
	jT = 0
	F = b
	G = c
	H = qO
	I = qP
	J = d
	K = jT
	L = e
	N = jT
	O = jT
	P = t
	goto c
fR:
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ql = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ql {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = ql + 1
fY:
	Fn557(m, c1)
	a = m.M
	bL = 0
	BS = m.Env.PyObject_IsSubclass(m, d, c2)
	a = m.M
	switch BS + 1 {
	case 0:
		S = bL
		B = j
		T = bL
		U = eg
		V = d
		W = bL
		X = bL
		Y = bL
		Z = bL
		aa = bL
		ab = e
		ac = c2
		E = p
		goto d
	case 1:
	default:
		a7 = c2
		goto z
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	qm = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < qm {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = qm + 1
fZ:
	Fn557(m, c2)
	a = m.M
	bM = 0
	BT = m.Env.PyObject_IsSubclass(m, d, c3)
	a = m.M
	switch BT + 1 {
	case 0:
		S = bM
		B = j
		T = bM
		U = eg
		V = d
		W = bM
		X = bM
		Y = bM
		Z = bM
		aa = bM
		ab = e
		ac = c3
		E = p
		goto d
	case 1:
	default:
		a7 = c3
		goto z
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	qn = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < qn {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = qn + 1
f0:
	Fn557(m, c3)
	a = m.M
	bN = 0
	BU = m.Env.PyObject_IsSubclass(m, d, c4)
	a = m.M
	switch BU + 1 {
	case 0:
		S = bN
		B = j
		T = bN
		U = eg
		V = d
		W = bN
		X = bN
		Y = bN
		Z = bN
		aa = bN
		ab = e
		ac = c4
		E = p
		goto d
	case 1:
	default:
		a7 = c4
		goto z
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+32))
	qo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < qo {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = qo + 1
f1:
	Fn557(m, c4)
	a = m.M
	bO = 0
	BV = m.Env.PyObject_IsSubclass(m, d, t)
	a = m.M
	switch BV + 1 {
	case 0:
		S = bO
		B = j
		T = bO
		U = eg
		V = d
		W = bO
		X = bO
		Y = bO
		Z = bO
		aa = bO
		ab = e
		ac = t
		E = p
		goto d
	case 1:
		goto fV
	default:
		a7 = t
		goto z
	}
cr:
	if 1073741823 < jO {
		bj = hm
		goto aj
	}
	qs = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = qs
	if qs != 0 {
		bj = hm
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	bj = hm
	goto aj
fS:
	qr = m.Env.PySequence_Tuple(m, ah)
	a = m.M
	if qr != 0 {
		goto f2
	}
	hW = j
	hX = 0
	hY = jN
	hZ = ah
	h0 = e
	h1 = a7
	h2 = p
	goto v
fT:
	qq = qp + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = qq
	jO = qq
	hm = ah
	goto cr
f2:
	BY = *(*int32)(unsafe.Add(a, uint32(ah)))
	jO = BY
	hm = qr
	goto cr
fU:
	qu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < qu {
		goto cs
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = qv
	if qv != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cs:
	qw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qw {
		goto ak
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = qx
	if qx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto ak
fW:
	qA = m.Env.PyObject_IsSubclass(m, d, c5)
	a = m.M
	if qA == -1 {
		ix = c5
		iy = 1084
		iz = d
		iA = e
		iB = t
		iC = 0
		goto r
	}
	qB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < qB {
		goto ct
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = qC
	if qC != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
ct:
	if qA == 0 {
		f = e
		g = t
		goto a3
	}
	B1 = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[29])))
	ai = Fn577(m, B2)
	a = m.M
	if ai == 0 {
		qO = 0
		qP = 1085
		goto fX
	}
	qD = 1085
	jP = 0
	c6 = Fn724(m, e, jP, jP)
	a = m.M
	if c6 == 0 {
		ix = ai
		iy = qD
		iz = d
		iA = e
		iB = t
		iC = jP
		goto r
	}
	qE = 0
	bP = Fn724(m, e, 1, qE)
	a = m.M
	if bP == 0 {
		hW = ai
		hX = 0
		hY = qD
		hZ = c6
		h0 = e
		h1 = t
		h2 = qE
		goto v
	}
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qF = *(*int32)(unsafe.Add(a, uint32(B4)+12))
	if qF == 0 {
		rv = 0
		rw = B3 + 34621
		rx = ai
		ry = 1085
		rz = bP
		rA = c6
		rB = t
		goto a9
	}
	jQ = 1085
	jR = Fn791(m, qF, bP)
	a = m.M
	if jR == 0 {
		hn = 0
		cd = hn
		ce = ai
		cf = hn
		cg = jQ
		ch = d
		ci = hn
		cj = bP
		ck = c6
		cl = e
		cm = t
		cn = hn
		goto k
	}
	qG = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < qG {
		goto cu
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = qH
	if qH != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cu:
	bk = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bk == 0 {
		hW = ai
		hX = jR
		hY = jQ
		hZ = c6
		h0 = e
		h1 = t
		h2 = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+20)) = jR
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = c6
	qI = Fn579(m, ai, bk)
	a = m.M
	if qI == 0 {
		qJ = 0
		j7 = ai
		j8 = qJ
		j9 = jQ
		ka = bk
		kb = e
		kc = t
		kd = qJ
		goto Y
	}
	qK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < qK {
		goto cv
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = qL
	if qL != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cv:
	qM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < qM {
		goto cw
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = qN
	if qN != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cw:
	jS = 0
	aO = qI
	aP = b
	aQ = c
	aR = 0
	aS = d
	aT = jS
	aU = e
	aV = jS
	aW = jS
	aX = t
	goto l
dG:
	*(*int32)(unsafe.Add(a, uint32(c7))) = el + 1
	Ci = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(Ci)+84))
	if el == 1073741823 {
		hT = j4
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = el
	if el != 0 {
		hT = j4
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	hT = j4
	goto Z
dI:
	Cp = m.G5
	bn = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bn != 0 {
		goto dD
	}
	j7 = j6
	j8 = av
	j9 = 1090
	ka = hU
	kb = f
	kc = g
	kd = Cp
	goto Y
f3:
	CV = m.G5
	bo = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bo != 0 {
		goto dB
	}
	hW = kk
	hX = aw
	hY = 1096
	hZ = hV
	h0 = f
	h1 = g
	h2 = CV
	goto v
dE:
	r4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < r4 {
		goto cx
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = r5
	if r5 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cx:
	r6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < r6 {
		goto cy
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = r7
	if r7 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cy:
	if r2 == 0 {
		goto f4
	}
	Cr = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[30])))
	r8 = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < r8 {
		c8 = kf
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(kf))) = r8 + 1
	Cs = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[30])))
	c8 = Ct
f5:
	Cu = m.G5
	r9 = *(*int32)(unsafe.Add(a, uint32(Cu)))
	if 1073741823 < r9 {
		goto cz
	}
	Cv = m.G5
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(Cv))) = sa
	if sa != 0 {
		goto cz
	}
	Cw = m.G5
	m.Env.X_Py_Dealloc(m, Cw)
	a = m.M
cz:
	Cx = m.G5
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 != 0 {
		goto f6
	}
	b9 = 0
	ca = 1093
	cb = Cx
	cc = c8
	goto h
f4:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sg = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < sg {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = sg + 1
f7:
	CN = m.G14
	sh = m.Env.PyObject_IsSubclass(m, bV, CN)
	a = m.M
	CO = m.G5
	ki = 0
	kj = 1096
	if sh == -1 {
		vW = kj
		vX = CO
		vY = ki
		vZ = bV
		goto aS
	}
	si = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < si {
		goto cA
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = sj
	if sj != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cA:
	if sh == 0 {
		goto a2
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < sk {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = sk + 1
f8:
	CP = m.G1
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[31])))
	CR = m.G5
	hV = Fn577(m, CQ)
	a = m.M
	if hV == 0 {
		wl = aw
		wm = kj
		wn = CR
		wo = ki
		goto aO
	}
	CS = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[32])))
	CU = m.G5
	kk = Fn577(m, CT)
	a = m.M
	if kk != 0 {
		goto f3
	}
	sl = aw
	sm = kj
	sn = CU
	so = 0
	sp = ki
	sq = hV
	goto dF
f6:
	sb = 0
	sc = m.G1
	Cy = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[33])))
	Cz = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[34])))
	CA = m.Env.PyDict_SetItem(m, a8, Cy, Cz)
	a = m.M
	CB = m.G5
	if CA < sb {
		kX = CB
		kY = sb
		goto V
	}
	kg = 0
	sd = m.G1
	CC = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[35])))
	CD = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[36])))
	CE = m.Env.PyDict_SetItem(m, a8, CC, CD)
	a = m.M
	CF = m.G5
	if CE < kg {
		kX = CF
		kY = kg
		goto V
	}
	em = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[37])))
	CH = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[2])))
	CI = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[38])))
	CJ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[39])))
	CK = m.G5
	en = Fn580(m, em+661064, CJ, c, CI, CH, CG)
	a = m.M
	if en == 0 {
		kX = CK
		kY = kg
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(en)+76)) = a8
	eo = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eo {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eo + 1
	if eo == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eo
	if eo != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
al:
	CL = m.G5
	se = *(*int32)(unsafe.Add(a, uint32(CL)))
	if !(se <= 1073741823) {
		y = en
		z = 0
		k = c8
		goto b
	}
	CM = m.G5
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(CM))) = sf
	kh = 0
	if sf == kh {
		di = en
		dj = kh
		dk = c8
		goto m
	}
	y = en
	z = kh
	k = c8
	goto b
dC:
	su = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < su {
		goto cB
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = sv
	if sv != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cB:
	sw = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < sw {
		goto cC
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = sx
	if sx != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cC:
	if ss != 0 {
		goto a2
	}
	CX = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[40])))
	sy = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < sy {
		w = kl
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(kl))) = sy + 1
	CY = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[40])))
	w = CZ
f9:
	C0 = m.G5
	sz = *(*int32)(unsafe.Add(a, uint32(C0)))
	if 1073741823 < sz {
		goto cD
	}
	C1 = m.G5
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(C1))) = sA
	if sA != 0 {
		goto cD
	}
	C2 = m.G5
	m.Env.X_Py_Dealloc(m, C2)
	a = m.M
cD:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sB = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < sB {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = sB + 1
ga:
	C3 = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[41])))
	C5 = m.G5
	c9 = Fn577(m, C4)
	a = m.M
	if c9 == 0 {
		kR = 1098
		kS = C5
		kT = bp
		kU = 0
		kV = w
		goto W
	}
	sC = m.Env.PyObject_IsSubclass(m, bp, c9)
	a = m.M
	C6 = m.G5
	if sC == -1 {
		vH = 1098
		vI = C6
		vJ = 0
		vK = bp
		vL = c9
		vM = w
		goto aU
	}
	sD = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < sD {
		goto cE
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = sE
	if sE != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
cE:
	sF = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < sF {
		goto cF
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = sG
	if sG != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
cF:
	if sC == 0 {
		goto gb
	}
	C7 = m.G5
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj != 0 {
		goto gc
	}
	b9 = 0
	ca = 1100
	cb = C7
	cc = w
	goto h
gb:
	Dn = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[42])))
	Dp = m.G5
	h3 = Fn577(m, Do)
	a = m.M
	if h3 != 0 {
		goto gd
	}
	b9 = 0
	ca = 1104
	cb = Dp
	cc = w
	goto h
gc:
	sH = 0
	sI = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[33])))
	C9 = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[34])))
	Da = m.Env.PyDict_SetItem(m, aj, C8, C9)
	a = m.M
	Db = m.G5
	km = 1100
	if Da < sH {
		b4 = km
		b5 = Db
		b6 = sH
		b7 = aj
		b8 = w
		goto i
	}
	kn = 0
	sJ = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[35])))
	Dd = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[36])))
	De = m.Env.PyDict_SetItem(m, aj, Dc, Dd)
	a = m.M
	Df = m.G5
	if De < kn {
		b4 = km
		b5 = Df
		b6 = kn
		b7 = aj
		b8 = w
		goto i
	}
	ep = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[43])))
	Dh = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[2])))
	Di = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[38])))
	Dj = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[39])))
	Dk = m.G5
	eq = Fn580(m, ep+661080, Dj, c, Di, Dh, Dg)
	a = m.M
	if eq == 0 {
		b4 = km
		b5 = Dk
		b6 = kn
		b7 = aj
		b8 = w
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(eq)+76)) = aj
	er = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < er {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = er + 1
	if er == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = er
	if er != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
am:
	Dl = m.G5
	sK = *(*int32)(unsafe.Add(a, uint32(Dl)))
	if !(sK <= 1073741823) {
		y = eq
		z = 0
		k = w
		goto b
	}
	Dm = m.G5
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(Dm))) = sL
	ko = 0
	if sL == ko {
		di = eq
		dj = ko
		dk = w
		goto m
	}
	y = eq
	z = ko
	k = w
	goto b
gd:
	Dq = m.G5
	sM = *(*int32)(unsafe.Add(a, uint32(Dq)))
	if !(sM <= 1073741823) {
		y = h3
		z = 0
		k = w
		goto b
	}
	Dr = m.G5
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(Dr))) = sN
	kp = 0
	if sN == kp {
		di = h3
		dj = kp
		dk = w
		goto m
	}
	y = h3
	z = kp
	k = w
	goto b
dA:
	sR = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < sR {
		goto cG
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = sS
	if sS != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cG:
	if sP == 0 {
		goto ge
	}
	Du = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[40])))
	sT = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < sT {
		x = kq
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(kq))) = sT + 1
	Dv = m.G1
	Dw = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[40])))
	x = Dw
gf:
	Dx = m.G5
	sU = *(*int32)(unsafe.Add(a, uint32(Dx)))
	if 1073741823 < sU {
		goto cH
	}
	Dy = m.G5
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(Dy))) = sV
	if sV != 0 {
		goto cH
	}
	Dz = m.G5
	m.Env.X_Py_Dealloc(m, Dz)
	a = m.M
cH:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sW = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < sW {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = sW + 1
gg:
	DA = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[44])))
	DC = m.G5
	da = Fn577(m, DB)
	a = m.M
	if da != 0 {
		goto gh
	}
	kR = 1107
	kS = DC
	kT = bq
	kU = sQ
	kV = x
	goto W
ge:
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < s9 {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = s9 + 1
gi:
	DZ = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[45])))
	D1 = m.G5
	db = Fn577(m, D0)
	a = m.M
	if db != 0 {
		goto gj
	}
	vF = 1114
	vG = br
	kQ = D1
	goto aV
gh:
	sX = m.Env.PyObject_IsSubclass(m, bq, da)
	a = m.M
	DD = m.G5
	if sX == -1 {
		vH = 1107
		vI = DD
		vJ = 0
		vK = bq
		vL = da
		vM = x
		goto aU
	}
	sY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < sY {
		goto cI
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = sZ
	if sZ != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cI:
	s0 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < s0 {
		goto cJ
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = s1
	if s1 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
cJ:
	if sX == 0 {
		goto gk
	}
	DE = m.G5
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak != 0 {
		goto gl
	}
	b9 = 0
	ca = 1109
	cb = DE
	cc = x
	goto h
gk:
	DU = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[46])))
	DW = m.G5
	h4 = Fn577(m, DV)
	a = m.M
	if h4 != 0 {
		goto gm
	}
	b9 = 0
	ca = 1113
	cb = DW
	cc = x
	goto h
gl:
	s2 = 0
	s3 = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[33])))
	DG = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[34])))
	DH = m.Env.PyDict_SetItem(m, ak, DF, DG)
	a = m.M
	DI = m.G5
	kr = 1109
	if DH < s2 {
		b4 = kr
		b5 = DI
		b6 = s2
		b7 = ak
		b8 = x
		goto i
	}
	ks = 0
	s4 = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[35])))
	DK = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[36])))
	DL = m.Env.PyDict_SetItem(m, ak, DJ, DK)
	a = m.M
	DM = m.G5
	if DL < ks {
		b4 = kr
		b5 = DM
		b6 = ks
		b7 = ak
		b8 = x
		goto i
	}
	es = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[47])))
	DO = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[2])))
	DP = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[38])))
	DQ = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[39])))
	DR = m.G5
	et = Fn580(m, es+661096, DQ, c, DP, DO, DN)
	a = m.M
	if et == 0 {
		b4 = kr
		b5 = DR
		b6 = ks
		b7 = ak
		b8 = x
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(et)+76)) = ak
	eu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eu {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eu + 1
	if eu == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eu
	if eu != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
an:
	DS = m.G5
	s5 = *(*int32)(unsafe.Add(a, uint32(DS)))
	if !(s5 <= 1073741823) {
		y = et
		z = 0
		k = x
		goto b
	}
	DT = m.G5
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(DT))) = s6
	kt = 0
	if s6 == kt {
		di = et
		dj = kt
		dk = x
		goto m
	}
	y = et
	z = kt
	k = x
	goto b
gm:
	DX = m.G5
	s7 = *(*int32)(unsafe.Add(a, uint32(DX)))
	if !(s7 <= 1073741823) {
		y = h4
		z = 0
		k = x
		goto b
	}
	DY = m.G5
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(DY))) = s8
	ku = 0
	if s8 == ku {
		di = h4
		dj = ku
		dk = x
		goto m
	}
	y = h4
	z = ku
	k = x
	goto b
gj:
	ta = m.Env.PyObject_IsSubclass(m, br, db)
	a = m.M
	D2 = m.G5
	tb = 1114
	if ta == -1 {
		vz = tb
		vA = D2
		vB = 0
		vC = br
		vD = db
		goto aW
	}
	tc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < tc {
		goto cK
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = td
	if td != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cK:
	te = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < te {
		goto cL
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = tf
	if tf != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
cL:
	tg = m.G5
	if ta == 0 {
		th = 0
		ib = th
		n = tg
		q = th
		l = tg
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ti = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ti {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ti + 1
gn:
	D3 = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[48])))
	D5 = m.G5
	tj = 0
	bX = Fn577(m, D4)
	a = m.M
	if bX == 0 {
		vW = 1117
		vX = D5
		vY = tj
		vZ = C
		goto aS
	}
	D6 = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[49])))
	D8 = m.G5
	dc = Fn577(m, D7)
	a = m.M
	if dc == 0 {
		vz = 1118
		vA = D8
		vB = tj
		vC = bX
		vD = C
		goto aW
	}
	D9 = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[50])))
	h5 = 0
	Eb = m.G5
	dd = Fn577(m, Ea)
	a = m.M
	if dd != 0 {
		goto gp
	}
	tk = 0
	tl = tk
	tm = 1119
	tn = tk
	to = Eb
gq:
	tp = 0
	S = tl
	B = dc
	T = C
	U = tm
	V = d
	W = tp
	X = h5
	Y = tp
	Z = bX
	aa = tn
	ab = f
	ac = g
	E = to
	goto d
gr:
	Ef = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[12])))
	Eh = m.G5
	h6 = Fn577(m, Eg)
	a = m.M
	if h6 != 0 {
		goto gs
	}
	tq = 0
	S = tq
	B = dc
	T = C
	U = 1121
	V = d
	W = tq
	X = h5
	Y = ev
	Z = bX
	aa = dd
	ab = f
	ac = g
	E = Eh
	goto d
gp:
	Ec = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)+uint32(_consts[11])))
	Ee = m.G5
	ev = Fn577(m, Ed)
	a = m.M
	if ev != 0 {
		goto gr
	}
	tl = 0
	tm = 1120
	tn = dd
	to = Ee
	goto gq
gs:
	Ei = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[13])))
	Ek = m.G5
	kv = Fn577(m, Ej)
	a = m.M
	if kv == 0 {
		S = 0
		B = dc
		T = C
		U = 1122
		V = d
		W = h6
		X = h5
		Y = ev
		Z = bX
		aa = dd
		ab = f
		ac = g
		E = Ek
		goto d
	}
	El = m.G5
	D = m.Env.PyTuple_New(m, int32(7))
	a = m.M
	if D == 0 {
		S = kv
		B = dc
		T = C
		U = 1117
		V = d
		W = h6
		X = h5
		Y = ev
		Z = bX
		aa = dd
		ab = f
		ac = g
		E = El
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = kv
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = h6
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = ev
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = dd
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = dc
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bX
	Em = m.G43
	tr = *(*int32)(unsafe.Add(a, uint32(Em)))
	if 1073741823 < tr {
		goto gt
	}
	En = m.G43
	*(*int32)(unsafe.Add(a, uint32(En))) = tr + 1
gt:
	Eo = m.G43
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = Eo
	ts = m.Env.PyObject_IsSubclass(m, C, D)
	a = m.M
	Ep = m.G5
	if ts == -1 {
		tt = 0
		v1 = tb
		v2 = Ep
		v3 = tt
		v4 = D
		v5 = tt
		v6 = C
		goto aR
	}
	tu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < tu {
		goto cM
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = tv
	if tv != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cM:
	tw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < tw {
		goto cN
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = tx
	if tx != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cN:
	ty = 0
	tz = m.G5
	if ts != 0 {
		ib = ty
		n = tz
		q = ty
		l = tz
		goto u
	}
	Eq = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[51])))
	tA = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < tA {
		bs = kw
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(kw))) = tA + 1
	Er = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[51])))
	bs = Es
gu:
	Et = m.G5
	tB = *(*int32)(unsafe.Add(a, uint32(Et)))
	if 1073741823 < tB {
		goto cO
	}
	Eu = m.G5
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(Eu))) = tC
	if tC != 0 {
		goto cO
	}
	Ev = m.G5
	m.Env.X_Py_Dealloc(m, Ev)
	a = m.M
cO:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	tD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < tD {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = tD + 1
gv:
	Ew = m.G34
	tE = m.Env.PyObject_IsSubclass(m, bY, Ew)
	a = m.M
	tF = 0
	Ex = m.G5
	if tE == -1 {
		eM = 1128
		eN = Ex
		eO = bY
		eP = f
		eQ = tF
		eR = bs
		eS = g
		goto p
	}
	tG = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < tG {
		goto cP
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = tH
	if tH != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cP:
	if tE != 0 {
		goto gw
	}
	al = bs
ao:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	tK = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < tK {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = tK + 1
gx:
	EB = m.G1
	EC = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[52])))
	ED = m.G5
	de = Fn577(m, EC)
	a = m.M
	if de != 0 {
		goto gy
	}
	eM = 1130
	eN = ED
	eO = bt
	eP = f
	eQ = tF
	eR = al
	eS = g
	goto p
gw:
	Ey = m.G1
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[53])))
	EA = m.G5
	h7 = m.Env.PyNumber_InPlaceAdd(m, bs, Ez)
	a = m.M
	if h7 == 0 {
		b9 = 0
		ca = 1129
		cb = EA
		cc = bs
		goto h
	}
	tI = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < tI {
		al = h7
		goto ao
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = tJ
	if tJ != 0 {
		al = h7
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	al = h7
	goto ao
gy:
	tL = m.Env.PyObject_IsSubclass(m, bt, de)
	a = m.M
	EE = m.G5
	if tL == -1 {
		bZ = 0
		az = bZ
		aA = bZ
		aB = 1130
		aC = d
		aD = EE
		aE = bZ
		aF = bt
		aG = bZ
		aH = bZ
		aI = bZ
		aJ = f
		aK = de
		aL = bZ
		aM = al
		aN = g
		goto f
	}
	tM = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < tM {
		goto cQ
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = tN
	if tN != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cQ:
	tO = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < tO {
		goto cR
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = tP
	if tP != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
cR:
	if tL != 0 {
		goto gz
	}
	am = al
ap:
	EI = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[45])))
	EK = m.G5
	df = Fn577(m, EJ)
	a = m.M
	if df != 0 {
		goto gA
	}
	b9 = 0
	ca = 1132
	cb = EK
	cc = am
	goto h
gz:
	EF = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[54])))
	EH = m.G5
	h8 = m.Env.PyNumber_InPlaceAdd(m, al, EG)
	a = m.M
	if h8 == 0 {
		tQ = 0
		F = b
		G = c
		H = tQ
		I = 1131
		J = d
		K = EH
		L = f
		N = tQ
		O = al
		P = g
		goto c
	}
	tR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < tR {
		am = h8
		goto ap
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = tS
	if tS != 0 {
		am = h8
		goto ap
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	am = h8
	goto ap
gA:
	EL = m.G5
	dg = Fn796(m, c, df)
	a = m.M
	if dg == 0 {
		b4 = 1132
		b5 = EL
		b6 = 0
		b7 = df
		b8 = am
		goto i
	}
	tT = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < tT {
		goto cS
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = tU
	if tU != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
cS:
	EM = m.G5
	b0 = Fn797(m, dg)
	a = m.M
	if b0 == 0 {
		eM = 1132
		eN = EM
		eO = dg
		eP = f
		eQ = 0
		eR = am
		eS = g
		goto p
	}
	tV = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < tV {
		goto cT
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = tW
	if tW != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
cT:
	EN = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[55])))
	EP = m.G5
	dh = Fn577(m, EO)
	a = m.M
	if dh == 0 {
		F = b
		G = c
		H = 0
		I = 1133
		J = d
		K = EP
		L = f
		N = b0
		O = am
		P = g
		goto c
	}
	EQ = m.G5
	h9 = Fn579(m, dh, b0)
	a = m.M
	if h9 == 0 {
		b1 = 0
		az = b1
		aA = b1
		aB = 1133
		aC = d
		aD = EQ
		aE = b1
		aF = b1
		aG = b1
		aH = b1
		aI = b1
		aJ = f
		aK = dh
		aL = b0
		aM = am
		aN = g
		goto f
	}
	tX = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < tX {
		goto cU
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = tY
	if tY != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
cU:
	ER = m.G5
	tZ = *(*int32)(unsafe.Add(a, uint32(ER)))
	if 1073741823 < tZ {
		y = h9
		z = b0
		k = am
		goto b
	}
	ES = m.G5
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(ES))) = t0
	if t0 != 0 {
		y = h9
		z = b0
		k = am
		goto b
	}
	di = h9
	dj = b0
	dk = am
	goto m
dy:
	EW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	EX = *(*int32)(unsafe.Add(a, uint32(EW)+16))
	if EX != 0 {
		goto gB
	}
	t4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t4 + 12301
	EY = m.G16
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)))
	E0 = m.Env.PyErr_Format(m, EZ, t4+54049, b)
	a = m.M
gC:
	F = b
	G = c
	H = 0
	I = 1136
	J = d
	K = n
	L = f
	N = q
	O = l
	P = g
	goto c
gD:
	E1 = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)+16))
	ic = Fn737(m, E1+837524, E3, dl)
	a = m.M
	if ic != 0 {
		goto gE
	}
	eM = 1136
	eN = n
	eO = dl
	eP = f
	eQ = q
	eR = l
	eS = g
	goto p
gB:
	dl = m.Env.PySet_New(m, l)
	a = m.M
	if dl != 0 {
		goto gD
	}
	goto gC
gE:
	t5 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < t5 {
		goto cV
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = t6
	if t6 != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
cV:
	t7 = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < t7 {
		goto cW
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = t8
	if t8 != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
cW:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A != 0 {
		goto gF
	}
	t9 = 1137
gG:
	ua = 0
	uf = t9
	ug = ua
	uh = ua
gH:
	ky = 0
	vq = ky
	vr = uf
	vs = ug
	vt = uh
	vu = ky
	vv = ky
	goto aY
A:
	uk = 0
	ax = uk
	bu = ii
	ay = uk
cX:
	if ew != 0 {
		goto gI
	}
	E8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	E9 = m.G31
	ul = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if E8 != E9 {
		goto gJ
	}
	if ul <= bu {
		goto B
	}
	Fa = *(*int32)(unsafe.Add(a, uint32(u)+12))
	kB = *(*int32)(unsafe.Add(a, uint32(Fa+bu<<2)))
	um = *(*int32)(unsafe.Add(a, uint32(kB)))
	if um < 1073741824 {
		uo = um
		kD = kB
		goto cY
	}
	kE = kB
cZ:
	kI = bu + 1
	r = kE
gK:
	uQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Ft = m.G32
	if uQ == Ft {
		goto gL
	}
	Fu = m.G31
	if uQ != Fu {
		goto gM
	}
	uR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uR != 2 {
		eA = uR
		goto c0
	}
	uS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(uS)))
	uT = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < uT {
		uU = uS
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = uT + 1
	Fv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	uU = Fv
gN:
	kJ = *(*int32)(unsafe.Add(a, uint32(uU)+4))
	uV = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if uV <= 1073741823 {
		kM = kJ
		u1 = uV
		u2 = ij
		goto c1
	}
	eB = kJ
	eC = ij
c2:
	u3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u3 {
		a9 = eB
		bw = eC
		goto C
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = u4
	if u4 == 0 {
		va = eB
		vb = r
		vc = eC
		goto c3
	}
	a9 = eB
	bw = eC
C:
	if ay == 0 {
		goto aq
	}
	vd = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < vd {
		goto aq
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ve
	if ve != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aq:
	if ax == 0 {
		goto ar
	}
	vf = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < vf {
		goto ar
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = vg
	if vg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ar:
	FG = m.G5
	if a9 == FG {
		ax = a9
		bu = kI
		ay = bw
		goto cX
	}
	FH = m.Env.PyDict_SetItem(m, A, bw, a9)
	a = m.M
	if FH == 0 {
		ax = a9
		bu = kI
		ay = bw
		goto cX
	}
	il = 0
	eE = u
	eF = 1138
	eG = il
	eH = il
	eI = il
	eJ = il
	eK = a9
	eL = bw
	goto q
c4:
	if 1073741823 < kA {
		u = ie
		ii = ig
		ew = ih
		goto A
	}
	uj = kA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = uj
	if uj != 0 {
		u = ie
		ii = ig
		ew = ih
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	u = ie
	ii = ig
	ew = ih
	goto A
gO:
	E6 = *(*int32)(unsafe.Add(a, uint32(id)+4))
	ui = *(*int32)(unsafe.Add(a, uint32(E6)+112))
	if ui != 0 {
		goto gP
	}
	kz = 0
	vq = id
	vr = dm
	vs = kz
	vt = Q
	vu = kz
	vv = kz
	goto aY
gQ:
	ub = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	E4 = m.G31
	if ub == E4 {
		goto gR
	}
	E5 = m.G32
	if ub != E5 {
		goto gS
	}
gR:
	uc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uc <= 1073741823 {
		goto gT
	}
	u = Q
	ii = 0
	ew = 0
	goto A
gF:
	dm = 1139
	Q = Fn798(m, c, l)
	a = m.M
	if Q != 0 {
		goto gQ
	}
	t9 = dm
	goto gG
gS:
	id = m.Env.PyObject_GetIter(m, Q)
	a = m.M
	if id != 0 {
		goto gO
	}
	uf = dm
	ug = 0
	uh = Q
	goto gH
gT:
	ud = uc + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ud
	ue = 0
	ie = Q
	kA = ud
	ig = ue
	ih = ue
	goto c4
gP:
	E7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	ie = id
	kA = E7
	ig = -1
	ih = ui
	goto c4
B:
	us = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < us {
		goto c5
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ut
	if ut != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
c5:
	Fn557(m, ax)
	a = m.M
	Fn557(m, ay)
	a = m.M
	Fe = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if Fe == 0 {
		kO = A
		goto aX
	}
	Ff = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[56])))
	an = Fn577(m, Fg)
	a = m.M
	if an != 0 {
		goto gU
	}
	F = b
	G = c
	H = A
	I = 1143
	J = d
	K = n
	L = f
	N = q
	O = l
	P = g
	goto c
gI:
	up = m.T0[ew].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if up != 0 {
		kI = bu
		r = up
		goto gK
	}
	uq = m.Env.PyErr_Occurred(m)
	a = m.M
	if uq == 0 {
		goto B
	}
	Fb = m.G27
	Fc = *(*int32)(unsafe.Add(a, uint32(Fb)))
	Fd = Fn614(m, uq, Fc)
	a = m.M
	if Fd != 0 {
		goto gV
	}
	ur = 0
	vm = ur
	vn = ur
	goto aZ
cY:
	*(*int32)(unsafe.Add(a, uint32(kD))) = uo + 1
	kE = kD
	goto cZ
gJ:
	if ul <= bu {
		goto B
	}
	kC = *(*int32)(unsafe.Add(a, uint32(u+16+bu<<2)))
	un = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < un {
		kE = kC
		goto cZ
	}
	uo = un
	kD = kC
	goto cY
gV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
gU:
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[57])))
	b2 = Fn577(m, Fi)
	a = m.M
	if b2 == 0 {
		dC = A
		dD = b
		dE = c
		dF = 1143
		dG = d
		dH = n
		dI = 0
		dJ = an
		dK = f
		dL = q
		dM = l
		dN = g
		goto N
	}
	uu = 1143
	bv = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bv == 0 {
		dp = A
		dq = b
		dr = c
		ds = uu
		dt = d
		du = n
		dv = 0
		dw = an
		dx = b2
		dy = f
		dz = q
		dA = l
		dB = g
		goto L
	}
	Fj = m.G47
	uv = *(*int32)(unsafe.Add(a, uint32(Fj)))
	if 1073741823 < uv {
		goto gW
	}
	Fk = m.G47
	*(*int32)(unsafe.Add(a, uint32(Fk))) = uv + 1
gW:
	Fl = m.G47
	*(*int32)(unsafe.Add(a, uint32(bv)+16)) = Fl
	Fm = m.G8
	uw = *(*int32)(unsafe.Add(a, uint32(Fm)))
	if 1073741823 < uw {
		goto gX
	}
	Fn = m.G8
	*(*int32)(unsafe.Add(a, uint32(Fn))) = uw + 1
gX:
	Fo = m.G8
	*(*int32)(unsafe.Add(a, uint32(bv)+20)) = Fo
	ex = Fn579(m, b2, bv)
	a = m.M
	if ex == 0 {
		dp = A
		dq = b
		dr = c
		ds = uu
		dt = d
		du = n
		dv = bv
		dw = an
		dx = b2
		dy = f
		dz = q
		dA = l
		dB = g
		goto L
	}
	ux = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ux {
		goto c6
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = uy
	if uy != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
c6:
	uz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < uz {
		goto c7
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = uA
	if uA != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
c7:
	Fp = *(*int32)(unsafe.Add(a, uint32(an)+4))
	Fq = m.G23
	if Fp == Fq {
		goto gY
	}
	uF = -2147483646
	kH = 0
	ey = an
	uG = b + 308
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = kH
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ex
	ez = Fn599(m, ey, uG, uF)
	a = m.M
	Fn557(m, kH)
	a = m.M
	uH = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < uH {
		goto c8
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = uI
	if uI != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
c8:
	uJ = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < uJ {
		goto c9
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = uK
	if uK != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
c9:
	if ez != 0 {
		goto g0
	}
	F = b
	G = c
	H = A
	I = 1143
	J = d
	K = n
	L = f
	N = q
	O = l
	P = g
	goto c
gY:
	kF = *(*int32)(unsafe.Add(a, uint32(an)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(an)+12))
	uB = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < uB {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(kG))) = uB + 1
g1:
	uC = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < uC {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(kF))) = uC + 1
g2:
	uD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < uD {
		goto da
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = uE
	if uE != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
da:
	uF = 3
	kH = kG
	ey = kF
	uG = b + 304
	goto gZ
g0:
	uL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < uL {
		goto db
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = uM
	if uM != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
db:
	dn = m.Env.PyDict_Copy(m, A)
	a = m.M
	if dn == 0 {
		F = b
		G = c
		H = A
		I = 1144
		J = d
		K = ez
		L = f
		N = q
		O = l
		P = g
		goto c
	}
	Fr = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[58])))
	uN = Fn619(m, ez, Fs, dn)
	a = m.M
	if uN == 0 {
		do = 0
		az = do
		aA = A
		aB = 1144
		aC = d
		aD = ez
		aE = do
		aF = do
		aG = do
		aH = do
		aI = do
		aJ = f
		aK = dn
		aL = q
		aM = l
		aN = g
		goto f
	}
	uO = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < uO {
		goto dc
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = uP
	if uP != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
dc:
	aO = uN
	aP = b
	aQ = c
	aR = A
	aS = d
	aT = ez
	aU = f
	aV = q
	aW = l
	aX = g
	goto l
c3:
	m.Env.X_Py_Dealloc(m, vb)
	a = m.M
	a9 = va
	bw = vc
	goto C
gM:
	R = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if R != 0 {
		goto g3
	}
	im = 0
	goto t
c1:
	*(*int32)(unsafe.Add(a, uint32(kM))) = u1 + 1
	eB = kM
	eC = u2
	goto c2
g4:
	ik = *(*int32)(unsafe.Add(a, uint32(r)+16))
	uZ = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < uZ {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(ik))) = uZ + 1
g5:
	kL = *(*int32)(unsafe.Add(a, uint32(r)+20))
	u0 = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741824 <= u0 {
		eB = kL
		eC = ik
		goto c2
	}
	kM = kL
	u1 = u0
	u2 = ik
	goto c1
c0:
	if eA < 3 {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	Fw = m.G1
	Fx = m.G26
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)))
	Fz = m.Env.PyErr_Format(m, Fy, Fw+99663, b+16)
	a = m.M
	im = 0
	goto t
gL:
	uW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uW == 2 {
		goto g4
	}
	eA = uW
	goto c0
g6:
	kK = 0
	if eA < kK {
		im = kK
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eA
	uX = m.G1
	if eA == 1 {
		goto g7
	}
	uY = 20997
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = uX + uY
	FA = m.G26
	FB = *(*int32)(unsafe.Add(a, uint32(FA)))
	FC = m.Env.PyErr_Format(m, FB, uX+42843, b+32)
	a = m.M
	im = kK
	goto t
g7:
	uY = 100125
	goto g8
g3:
	u5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u5 {
		goto dd
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = u6
	if u6 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
dd:
	FD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(FD)+112))
	b3 = m.T0[kN].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if b3 == 0 {
		vh = 0
		goto a0
	}
	eD = m.T0[kN].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if eD == 0 {
		vh = 1
		goto a0
	}
	u7 = 0
	FE = m.T0[kN].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	FF = Fn736(m, FE, 2)
	a = m.M
	if !(u7 <= FF) {
		eE = u
		eF = dm
		eG = b3
		eH = u7
		eI = eD
		eJ = R
		eK = ax
		eL = ay
		goto q
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < u8 {
		a9 = eD
		bw = b3
		goto C
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = u9
	if u9 != 0 {
		a9 = eD
		bw = b3
		goto C
	}
	va = eD
	vb = R
	vc = b3
	goto c3
dv:
	vl = 100125
	goto dw
}
func Fn3045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	var rZ, r0, G6, G7, G8, G9, r1, r2, Ha, Hb, Hc, Hd, r3, r4, He, Hf int32
	var Hg, Hh, eK, Hi, Hj, Hk, Hl, Hm, k0, U, eL, Hn, bA, r5, r6, r7 int32
	var Ho, Hp, Hq, Hr, eM, Hs, Ht, Hu, Hv, k1, Hw, ac, eN, Hx, bB, r8 int32
	var r9, Hy, Hz, HA, HB, eO, HC, HD, HE, HF, HG, k2, aq, eP, HH, bC int32
	var sa, sb, HI, HJ, HK, HL, k3, eQ, HM, HN, HO, HP, sc, HQ, aU, k4 int32
	var eR, HR, HS, HT, aV, hh, HU, bh, g, sd, se, HV, HW, HX, HY, sf int32
	var HZ, H0, H1, H2, sg, H3, H4, H5, H6, sh, H7, H8, H9, Ia, si, Ib int32
	var Ic, Id, Ie, sj, If, Ig, Ih, Ii, sk, Ij, Ik, Il, Im, k5, In, Io int32
	var Ip, Iq, Ir, sl, k6, Is, sm, It, Iu, bi, Iv, sn, Iw, Ix, so, Iy int32
	var Iz, IA, a9, IB, bD, sp, sq, IC, sr, k7, ID, ss, IE, IF, bj, IG int32
	var st, IH, II, su, IJ, IK, IL, bk, IM, b4, sv, sw, IN, sx, k8, IO int32
	var sy, IP, IQ, bl, IR, sz, sA, IS, IT, sB, IU, IV, IW, b5, IX, cR int32
	var sC, sD, IY, IZ, k9, la, sE, sF, sG, sH, sI, sJ, cS, hi, I0, b6 int32
	var sK, hj, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, cT, sX int32
	var sY, sZ, s0, s1, s2, b7, I1, I2, s3, hk, s4, s5, s6, s7, s8, s9 int32
	var ta, tb, tc, td, te, tf, tg, th, I3, ti, ar, I4, tj, lb, I5, tk int32
	var I6, I7, aW, I8, tl, as, tm, tn, I9, Ja, lc, hl, to, ld, tp, tq int32
	var tr, Jb, at, ts, tt, Jc, Jd, Je, bm, le, Jf, tu, Jg, Jh, Ji, Jj int32
	var Jk, Jl, Jm, Jn, Jo, Jp, Jq, hm, Jr, cU, Js, tv, j, lf, lg, lh int32
	var li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, Jt, bE, bF, bG int32
	var bH, ba, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, Ju, tw, lu, Jv int32
	var tx, Jw, Jx, ty, tz, tA, tB, Jy, Jz, JA, JB, t, b8, JC, JD, JE int32
	var eS, eT, tC, tD, tE, tF, tG, tH, tI, tJ, aE, tK, tL, JF, JG, eU int32
	var eV, tM, tN, lv, lw, tO, tP, hn, b9, eW, ho, eX, tQ, tR, tS, tT int32
	var JH, hp, eY, tU, JI, au, tV, JJ, av, JK, tW, tX, tY, tZ, t0, t1 int32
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
	gT = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[59])))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[60])))
	if mL < 1 {
		goto az
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(gT)+16))
	if zQ != 76 {
		goto az
	}
	mM = m.G1
	mN = mL + -1
	*(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[60]))) = mN
	gU = *(*int32)(unsafe.Add(a, uint32(mM+860340+mN<<2)+3460))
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
	zT = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[61])))
	jW = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[62])))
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
	m1 = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[63])))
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
	Fn2794(m, ze+72685, G, ze+779)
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
	zV = m.G18
	zW = *(*int32)(unsafe.Add(a, uint32(zV)))
	zX = m.Env.PyErr_GivenExceptionMatches(m, mZ, zW)
	a = m.M
	if zX == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	m0 = Fn2797(m, jW)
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
	z2 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[61])))
	jX = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[64])))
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
	z8 = m.G23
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
	bU = Fn2784(m, d8, ne, nd, nf)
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
	nm = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[65])))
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
	z4 = m.G18
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)))
	z6 = m.Env.PyErr_GivenExceptionMatches(m, m7, z5)
	a = m.M
	if z6 == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	m8 = Fn2797(m, jX)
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
	km = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[66])))
	oC = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < oC {
		oD = km
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(km))) = oC + 1
	Bj = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[66])))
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
	nr = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[67])))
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
	nv = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[68])))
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
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[69])))
	nB = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[70])))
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
	nF = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[71])))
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
	nJ = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[72])))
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
	nO = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[73])))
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
	nT = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[74])))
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
	nW = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[75])))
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
	AL = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[76])))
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
	n4 = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[77])))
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
	oa = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[77])))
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
	AV = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[78])))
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
	ok = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[77])))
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
	A0 = m.G11
	A1 = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[79])))
	if om == A0 {
		goto c9
	}
	A2 = m.G33
	if om != A2 {
		goto da
	}
c9:
	A3 = Fn3046(m, bc, on)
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
	oq = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[77])))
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
	A9 = m.G11
	Ba = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[66])))
	if os == A9 {
		goto dg
	}
	Bb = m.G33
	if os != Bb {
		goto dh
	}
dg:
	Bc = Fn3046(m, bd, ot)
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
	kk = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[79])))
	ow = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < ow {
		ox = kk
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(kk))) = ow + 1
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[79])))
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
	Bm = m.G32
	if oI == Bm {
		goto do
	}
	Bn = m.G5
	if aA == Bn {
		goto bc
	}
	oJ = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(oI)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = oJ + 56427
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Bo
	Bp = m.G15
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)))
	Br = m.Env.PyErr_Format(m, Bq, oJ+20768, c+48)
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
	JF = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	JG = m.G23
	if JF == JG {
		goto dr
	}
	hn = -2147483647
	b9 = bm
	eW = 0
	ho = g0
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eW
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eS
	eX = Fn2784(m, b9, ho, hn, 0)
	a = m.M
	Fn2762(m, eW)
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
	JH = m.G5
	hp = 2113
	if eX == 0 {
		uT = hp
		uU = JH
		goto bd
	}
	eY = 0
	Fn2831(m, eX, eY, eY)
	a = m.M
	tU = *(*int32)(unsafe.Add(a, uint32(eX)))
	JI = m.G5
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
	H = JI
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
	JC = m.G1
	JD = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[80])))
	JE = m.G5
	eS = m.Env.PyUnicode_Concat(m, JD, b8)
	a = m.M
	if eS != 0 {
		goto dq
	}
	eT = 0
	tC = b8
	tD = eT
	tE = eT
	tF = 2113
	tG = JE
	tH = eT
	tI = eT
	tJ = eT
	goto br
bc:
	Jy = m.G1
	Jz = m.G15
	JA = *(*int32)(unsafe.Add(a, uint32(Jz)))
	m.Env.PyErr_SetString(m, JA, Jy+58224)
	a = m.M
	JB = m.G5
	t = 0
	fj = t
	fk = p
	fl = t
	fm = t
	fn = JB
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
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[81])))
	pm = Fn2922(m, l1, B2)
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
	BO = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[82])))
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
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[83])))
	BR = *(*int32)(unsafe.Add(a, uint32(g1)+4))
	BS = m.G14
	if BR == BS {
		bq = g1
		goto dz
	}
	o2 = Fn2941(m, g1, BQ)
	a = m.M
	if o2 == 0 {
		goto aL
	}
	bq = o2
dz:
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[84])))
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
	ec = Fn2942(m, c+64, 3, BV+BW+36, o4<<(uint(o5)%32)>>(uint(o6)%32)+int32(uint32(o4)>>(uint(o7)%32))&o8|(o3<<(uint(o5)%32)>>(uint(o6)%32)+int32(uint32(o3)>>(uint(o7)%32))&o8))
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
	BA = m.G14
	if oR == BA {
		goto bu
	}
	BB = m.G5
	if d == BB {
		goto bu
	}
	oS = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(oR)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = oS + 21140
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = BC
	BD = m.G15
	BE = *(*int32)(unsafe.Add(a, uint32(BD)))
	BF = m.Env.PyErr_Format(m, BE, oS+20768, c)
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
	oM = 20997
dG:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = oL + oM
	Bx = m.G26
	By = *(*int32)(unsafe.Add(a, uint32(Bx)))
	Bz = m.Env.PyErr_Format(m, By, oL+42843, c+32)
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
	Bu = m.G26
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)))
	Bw = m.Env.PyErr_Format(m, Bv, Bt+99663, c+16)
	a = m.M
	goto dp
dF:
	oM = 100125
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
	BH = m.G34
	if kq == BH {
		goto bv
	}
	if BG&16777216 != 0 {
		goto bv
	}
	BI = m.G34
	BJ = m.Env.PyType_IsSubtype(m, kq, BI)
	a = m.M
	if BJ == 0 {
		goto bw
	}
bv:
	oX = 0
	BK = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[69])))
	oY = Fn3025(m, e, BL)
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
	BX = m.G26
	BY = *(*int32)(unsafe.Add(a, uint32(BX)))
	ed = Fn2784(m, BY, c+92, -2147483647, ks)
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
	Fn2831(m, ed, kt, kt)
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
	Ju = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[71])))
	lu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Jv = *(*int32)(unsafe.Add(a, uint32(lu)+4))
	tx = *(*int32)(unsafe.Add(a, uint32(Jv)+76))
	if tx == 0 {
		goto dL
	}
	Jw = m.T0[tx].(func(*base.Module, int32, int32, int32) int32)(m, lu, tw, ba)
	a = m.M
	ty = Jw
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
	Jt = m.G5
	m.Env.X_Py_Dealloc(m, Jt)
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
	Js = m.G5
	tv = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(Js))) = tv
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
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[85])))
	p7 = Fn2922(m, l1, Di)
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
	B6 = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[86])))
	B7 = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[87])))
	B8 = m.Env.PyDict_SetItem(m, br, B6, B7)
	a = m.M
	B9 = m.G5
	if B8 < pp {
		xA = B9
		xB = pp
		goto aO
	}
	ee = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[88])))
	Cb = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[61])))
	Cc = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[89])))
	Cd = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[90])))
	Ce = m.G5
	kv = 0
	aa = Fn2780(m, ee+698084, kv, Cd, b, Cc, Cb, Ca)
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
	Cg = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[91])))
	Ch = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[92])))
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
	Ck = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[93])))
	Cl = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[94])))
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
	Co = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[95])))
	Cp = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[94])))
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
	Cs = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[86])))
	Ct = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[87])))
	Cu = m.Env.PyDict_SetItem(m, aB, Cs, Ct)
	a = m.M
	Cv = m.G5
	if Cu < py {
		hI = py
		hJ = Cv
		goto o
	}
	eg = m.G1
	Cw = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[96])))
	Cx = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[61])))
	Cy = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[89])))
	Cz = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[97])))
	pA = 0
	CA = m.G5
	aC = Fn2780(m, eg+698100, pA, Cz, b, Cy, Cx, Cw)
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
	CC = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[86])))
	CD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[87])))
	CE = m.Env.PyDict_SetItem(m, bs, CC, CD)
	a = m.M
	CF = m.G5
	if CE < pB {
		wV = CF
		wW = pB
		goto aP
	}
	ei = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[98])))
	CH = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[61])))
	CI = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[89])))
	CJ = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[99])))
	CK = m.G5
	kw = 0
	a4 = Fn2780(m, ei+698116, kw, CJ, b, CI, CH, CG)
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
	CM = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[100])))
	CN = m.G5
	a5 = Fn2776(m, CM)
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
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[101])))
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
	CU = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[102])))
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
	CY = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[74])))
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
	pF = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[77])))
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
	C6 = m.G11
	C7 = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[103])))
	if pI == C6 {
		goto dS
	}
	C8 = m.G33
	if pI != C8 {
		goto dT
	}
dS:
	C9 = Fn3046(m, be, pJ)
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
	Dd = m.G23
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
	bX = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[104])))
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
	Fn2762(m, g3)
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
	Dl = *(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[105])))
	qa = Fn2922(m, l1, Dl)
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
	I4 = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[65])))
	lb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	I5 = *(*int32)(unsafe.Add(a, uint32(lb)+4))
	tk = *(*int32)(unsafe.Add(a, uint32(I5)+72))
	if tk == 0 {
		goto d5
	}
	I6 = m.T0[tk].(func(*base.Module, int32, int32) int32)(m, lb, tj)
	a = m.M
	aW = I6
d6:
	I8 = m.G5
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
	H = I8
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
	I3 = m.G5
	ti = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(I3))) = ti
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
	Fn = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[106])))
	ra = Fn2922(m, l1, Fn)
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
	kC = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[69])))
	qc = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < qc {
		qd = kC
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(kC))) = qc + 1
	Dp = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[69])))
	qd = Dq
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = qd
	Dr = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[69])))
	qe = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < qe {
		qf = kD
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(kD))) = qe + 1
	Ds = m.G1
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[69])))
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
	Dw = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[86])))
	Dx = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[87])))
	Dy = m.Env.PyDict_SetItem(m, bt, Dw, Dx)
	a = m.M
	Dz = m.G5
	if Dy < qi {
		wk = qi
		wl = Dz
		goto aY
	}
	ek = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[107])))
	DB = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[61])))
	DC = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[89])))
	DD = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[108])))
	kE = 0
	DE = m.G5
	q = Fn2780(m, ek+698132, kE, DD, b, DC, DB, DA)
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
	DG = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[91])))
	DH = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[92])))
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
	DK = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[93])))
	DL = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[94])))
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
	DO = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[95])))
	DP = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[94])))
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
	DS = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[86])))
	DT = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[87])))
	DU = m.Env.PyDict_SetItem(m, aM, DS, DT)
	a = m.M
	DV = m.G5
	if DU < qq {
		e4 = DV
		e5 = qq
		goto l
	}
	em = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[109])))
	DX = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[61])))
	DY = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[89])))
	DZ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[110])))
	D0 = m.G5
	kF = 0
	T = Fn2780(m, em+698148, kF, DZ, b, DY, DX, DW)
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
	D2 = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[91])))
	D3 = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[92])))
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
	D6 = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[93])))
	D7 = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[94])))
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
	Ea = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[95])))
	Eb = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[94])))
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
	Ee = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[86])))
	Ef = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[87])))
	Eg = m.Env.PyDict_SetItem(m, aN, Ee, Ef)
	a = m.M
	Eh = m.G5
	if Eg < qy {
		hD = qy
		hE = Eh
		goto q
	}
	eo = m.G1
	Ei = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[111])))
	Ej = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[61])))
	Ek = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[89])))
	El = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[112])))
	kG = 0
	Em = m.G5
	ab = Fn2780(m, eo+698164, kG, El, b, Ek, Ej, Ei)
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
	Eo = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[86])))
	Ep = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[87])))
	Eq = m.Env.PyDict_SetItem(m, bu, Eo, Ep)
	a = m.M
	Er = m.G5
	if Eq < qA {
		vW = Er
		vX = qA
		goto a1
	}
	eq = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[113])))
	Et = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[61])))
	Eu = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[89])))
	Ev = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[114])))
	Ew = m.G5
	kH = 0
	aj = Fn2780(m, eq+698180, kH, Ev, b, Eu, Et, Es)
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
	Ey = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[86])))
	Ez = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[87])))
	EA = m.Env.PyDict_SetItem(m, bw, Ey, Ez)
	a = m.M
	EB = m.G5
	if EA < qC {
		vT = qC
		vU = EB
		goto a2
	}
	es = m.G1
	EC = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[115])))
	ED = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[61])))
	EE = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[89])))
	EF = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[99])))
	kI = 0
	EG = m.G5
	aO = Fn2780(m, es+698196, kI, EF, b, EE, ED, EC)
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
	EI = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[116])))
	EJ = m.G5
	aP = Fn2776(m, EI)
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
	EM = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[117])))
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
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[118])))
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
	EU = *(*int32)(unsafe.Add(a, uint32(ET)+uint32(_consts[119])))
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
	EY = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[120])))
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
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[74])))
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
	qI = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[77])))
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
	Fa = m.G11
	Fb = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[103])))
	if qL == Fa {
		goto eh
	}
	Fc = m.G33
	if qL != Fc {
		goto ei
	}
eh:
	Fd = Fn3046(m, bg, qM)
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
	Fh = m.G23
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
	b1 = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[104])))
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
	Fn2762(m, g7)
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
	rb = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[65])))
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
	Fv = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Fv
	Fw = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[122])))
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
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[123])))
	FA = m.G5
	ev = 1982
	bx = Fn2776(m, Fz)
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
	FC = m.G23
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
	FE = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = FE
	ez = Fn2784(m, b3, he, hd, 0)
	a = m.M
	Fn2762(m, ey)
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
	Fn2831(m, ez, eA, eA)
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
	kT = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[69])))
	rz = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < rz {
		rA = kT
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(kT))) = rz + 1
	FR = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(FR)+uint32(_consts[69])))
	rA = FS
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rA
	FT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(FT)+uint32(_consts[69])))
	rB = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < rB {
		rC = kU
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(kU))) = rB + 1
	FU = m.G1
	FV = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[69])))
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
	FX = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[86])))
	FY = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[87])))
	FZ = m.Env.PyDict_SetItem(m, by, FX, FY)
	a = m.M
	F0 = m.G5
	if FZ < rD {
		uR = F0
		uS = rD
		goto be
	}
	eB = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[124])))
	F2 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[61])))
	F3 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[89])))
	F4 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[125])))
	F5 = m.G5
	kV = 0
	h = Fn2780(m, eB+698212, kV, F4, b, F3, F2, F1)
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
	F7 = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[91])))
	F8 = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[92])))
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
	Gb = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[93])))
	Gc = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[94])))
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
	Gf = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[95])))
	Gg = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[94])))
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
	Gj = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[86])))
	Gk = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[87])))
	Gl = m.Env.PyDict_SetItem(m, aR, Gj, Gk)
	a = m.M
	Gm = m.G5
	if Gl < rL {
		e2 = Gm
		e3 = rL
		goto m
	}
	eD = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[126])))
	Go = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[61])))
	Gp = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[89])))
	Gq = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[127])))
	kW = 0
	Gr = m.G5
	i = Fn2780(m, eD+698228, kW, Gq, b, Gp, Go, Gn)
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
	Gt = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[86])))
	Gu = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[87])))
	Gv = m.Env.PyDict_SetItem(m, bz, Gt, Gu)
	a = m.M
	Gw = m.G5
	if Gv < rN {
		uP = Gw
		uQ = rN
		goto bf
	}
	eG = m.G1
	Gx = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[128])))
	Gy = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[61])))
	Gz = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[89])))
	GA = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[129])))
	GB = m.G5
	kX = 0
	l = Fn2780(m, eG+698244, kX, GA, b, Gz, Gy, Gx)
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
	GD = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[91])))
	GE = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[92])))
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
	GH = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[93])))
	GI = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[94])))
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
	GL = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[95])))
	GM = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[94])))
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
	GP = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[86])))
	GQ = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[87])))
	GR = m.Env.PyDict_SetItem(m, aS, GP, GQ)
	a = m.M
	GS = m.G5
	if GR < rV {
		e0 = GS
		e1 = rV
		goto n
	}
	eI = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[130])))
	GU = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[61])))
	GV = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[89])))
	GW = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[131])))
	kY = 0
	GX = m.G5
	s = Fn2780(m, eI+698260, kY, GW, b, GV, GU, GT)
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
	GZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[91])))
	G2 = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[92])))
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
	G6 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[93])))
	G7 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[94])))
	G8 = m.Env.PyDict_SetItem(m, aT, G6, G7)
	a = m.M
	G9 = m.G5
	if G8 < rZ {
		lz = G9
		lA = rZ
		goto aa
	}
	r1 = 0
	r2 = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[95])))
	Hb = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[94])))
	Hc = m.Env.PyDict_SetItem(m, aT, Ha, Hb)
	a = m.M
	Hd = m.G5
	if Hc < r1 {
		lz = Hd
		lA = r1
		goto aa
	}
	r3 = 0
	r4 = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[86])))
	Hf = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[87])))
	Hg = m.Env.PyDict_SetItem(m, aT, He, Hf)
	a = m.M
	Hh = m.G5
	if Hg < r3 {
		uK = r3
		uL = Hh
		goto bh
	}
	eK = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[132])))
	Hj = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[61])))
	Hk = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[89])))
	Hl = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[133])))
	Hm = m.G5
	k0 = 0
	U = Fn2780(m, eK+698276, k0, Hl, b, Hk, Hj, Hi)
	a = m.M
	if U == k0 {
		uK = k0
		uL = Hm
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
	Hn = m.G5
	bA = m.Env.PyDict_New(m)
	a = m.M
	if bA == 0 {
		r5 = 0
		ca = r5
		cb = r5
		cc = 2028
		cd = Hn
		ce = h
		cf = i
		cg = l
		ch = s
		ci = U
		goto e
	}
	r6 = 0
	r7 = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[86])))
	Hp = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[87])))
	Hq = m.Env.PyDict_SetItem(m, bA, Ho, Hp)
	a = m.M
	Hr = m.G5
	if Hq < r6 {
		uI = Hr
		uJ = r6
		goto bi
	}
	eM = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[134])))
	Ht = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[61])))
	Hu = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[89])))
	Hv = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[135])))
	k1 = 0
	Hw = m.G5
	ac = Fn2780(m, eM+698292, k1, Hv, b, Hu, Ht, Hs)
	a = m.M
	if ac == k1 {
		uI = Hw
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
	Hx = m.G5
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		ca = ac
		cb = 0
		cc = 2033
		cd = Hx
		ce = h
		cf = i
		cg = l
		ch = s
		ci = U
		goto e
	}
	r8 = 0
	r9 = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[86])))
	Hz = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[87])))
	HA = m.Env.PyDict_SetItem(m, bB, Hy, Hz)
	a = m.M
	HB = m.G5
	if HA < r8 {
		uF = r8
		uG = HB
		goto bj
	}
	eO = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[136])))
	HD = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[61])))
	HE = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[89])))
	HF = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[137])))
	HG = m.G5
	k2 = 0
	aq = Fn2780(m, eO+698308, k2, HF, b, HE, HD, HC)
	a = m.M
	if aq == k2 {
		uF = k2
		uG = HG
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
	HH = m.G5
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		xX = ac
		xY = aq
		xZ = 2089
		x0 = HH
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
	HI = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[86])))
	HJ = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[87])))
	HK = m.Env.PyDict_SetItem(m, bC, HI, HJ)
	a = m.M
	HL = m.G5
	if !(sa <= HK) {
		k3 = 0
		uA = k3
		uB = k3
		uC = HL
		uD = k3
		uE = sa
		goto bk
	}
	eQ = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[138])))
	HN = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[61])))
	HO = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[89])))
	HP = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[99])))
	sc = 0
	HQ = m.G5
	aU = Fn2780(m, eQ+698324, sc, HP, b, HO, HN, HM)
	a = m.M
	if aU == 0 {
		k4 = 0
		uA = k4
		uB = k4
		uC = HQ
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
	HR = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[139])))
	HT = m.G5
	aV = Fn2776(m, HS)
	a = m.M
	if aV == 0 {
		hh = 0
		mq = ac
		mr = aq
		ms = 2094
		mt = HT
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
	HU = m.G5
	bh = 2097
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		sd = 0
		aX = sd
		aY = sd
		aZ = bh
		a0 = HU
		goto d
	}
	se = 0
	HV = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[140])))
	HX = m.Env.PyDict_SetItem(m, g, HW, h)
	a = m.M
	HY = m.G5
	if HX < se {
		aX = g
		aY = se
		aZ = bh
		a0 = HY
		goto d
	}
	sf = 0
	HZ = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[141])))
	H1 = m.Env.PyDict_SetItem(m, g, H0, i)
	a = m.M
	H2 = m.G5
	if H1 < sf {
		aX = g
		aY = sf
		aZ = bh
		a0 = H2
		goto d
	}
	sg = 0
	H3 = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[142])))
	H5 = m.Env.PyDict_SetItem(m, g, H4, l)
	a = m.M
	H6 = m.G5
	if H5 < sg {
		aX = g
		aY = sg
		aZ = bh
		a0 = H6
		goto d
	}
	sh = 0
	H7 = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[143])))
	H9 = m.Env.PyDict_SetItem(m, g, H8, s)
	a = m.M
	Ia = m.G5
	if H9 < sh {
		aX = g
		aY = sh
		aZ = bh
		a0 = Ia
		goto d
	}
	si = 0
	Ib = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(Ib)+uint32(_consts[144])))
	Id = m.Env.PyDict_SetItem(m, g, Ic, U)
	a = m.M
	Ie = m.G5
	if Id < si {
		aX = g
		aY = si
		aZ = bh
		a0 = Ie
		goto d
	}
	sj = 0
	If = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[145])))
	Ih = m.Env.PyDict_SetItem(m, g, Ig, ac)
	a = m.M
	Ii = m.G5
	if Ih < sj {
		aX = g
		aY = sj
		aZ = bh
		a0 = Ii
		goto d
	}
	sk = 0
	Ij = m.G1
	Ik = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[146])))
	Il = m.Env.PyDict_SetItem(m, g, Ik, aq)
	a = m.M
	Im = m.G5
	if Il < sk {
		aX = g
		aY = sk
		aZ = bh
		a0 = Im
		goto d
	}
	k5 = 0
	In = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[74])))
	Ip = m.Env.PyDict_SetItem(m, g, Io, aU)
	a = m.M
	Iq = m.G5
	if Ip < k5 {
		aX = g
		aY = k5
		aZ = bh
		a0 = Iq
		goto d
	}
	Ir = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[77])))
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Is = *(*int32)(unsafe.Add(a, uint32(k6)+4))
	sm = *(*int32)(unsafe.Add(a, uint32(Is)+72))
	if sm == 0 {
		goto eH
	}
	It = m.T0[sm].(func(*base.Module, int32, int32) int32)(m, k6, sl)
	a = m.M
	bi = It
eI:
	Iv = m.G5
	if bi != 0 {
		goto eJ
	}
	aX = g
	aY = k5
	aZ = 2106
	a0 = Iv
	goto d
eH:
	Iu = m.Env.PyObject_GetAttr(m, k6, sl)
	a = m.M
	bi = Iu
	goto eI
eJ:
	sn = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	Iw = m.G11
	Ix = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[103])))
	if sn == Iw {
		goto eK
	}
	Iy = m.G33
	if sn != Iy {
		goto eL
	}
eK:
	Iz = Fn3046(m, bi, so)
	a = m.M
	a9 = Iz
eM:
	IB = m.G5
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
	yf = IB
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
	IA = m.Env.PyObject_GetItem(m, bi, so)
	a = m.M
	a9 = IA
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
	IC = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[77])))
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ID = *(*int32)(unsafe.Add(a, uint32(k7)+4))
	ss = *(*int32)(unsafe.Add(a, uint32(ID)+72))
	if ss == 0 {
		goto eO
	}
	IE = m.T0[ss].(func(*base.Module, int32, int32) int32)(m, k7, sr)
	a = m.M
	bj = IE
eP:
	IG = m.G5
	if bj != 0 {
		goto eQ
	}
	aX = g
	aY = a9
	aZ = 2107
	a0 = IG
	goto d
eO:
	IF = m.Env.PyObject_GetAttr(m, k7, sr)
	a = m.M
	bj = IF
	goto eP
eQ:
	st = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	IH = m.G11
	II = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[147])))
	if st == IH {
		goto eR
	}
	IJ = m.G33
	if st != IJ {
		goto eS
	}
eR:
	IK = Fn3046(m, bj, su)
	a = m.M
	bk = IK
eT:
	IM = m.G5
	if bk != 0 {
		goto eU
	}
	b4 = 0
	tW = bj
	tX = b4
	tY = b4
	tZ = 2107
	t0 = IM
	t1 = b4
	t2 = b4
	t3 = b4
	t4 = b4
	t5 = b4
	goto bn
eS:
	IL = m.Env.PyObject_GetItem(m, bj, su)
	a = m.M
	bk = IL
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
	IN = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[77])))
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	IO = *(*int32)(unsafe.Add(a, uint32(k8)+4))
	sy = *(*int32)(unsafe.Add(a, uint32(IO)+72))
	if sy == 0 {
		goto eV
	}
	IP = m.T0[sy].(func(*base.Module, int32, int32) int32)(m, k8, sx)
	a = m.M
	bl = IP
eW:
	IR = m.G5
	if bl != 0 {
		goto eX
	}
	sz = 0
	t7 = g
	t8 = a9
	t9 = 2108
	ua = IR
	ub = sz
	uc = sz
	ud = bk
	goto bm
eV:
	IQ = m.Env.PyObject_GetAttr(m, k8, sx)
	a = m.M
	bl = IQ
	goto eW
eX:
	sA = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	IS = m.G11
	IT = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[148])))
	if sA == IS {
		goto eY
	}
	IU = m.G33
	if sA != IU {
		goto eZ
	}
eY:
	IV = Fn3046(m, bl, sB)
	a = m.M
	b5 = IV
e0:
	IX = m.G5
	if b5 != 0 {
		goto e1
	}
	cR = 0
	tW = bl
	tX = cR
	tY = cR
	tZ = 2108
	t0 = IX
	t1 = cR
	t2 = cR
	t3 = cR
	t4 = cR
	t5 = bk
	goto bn
eZ:
	IW = m.Env.PyObject_GetItem(m, bl, sB)
	a = m.M
	b5 = IW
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
	IY = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	IZ = m.G23
	if IY == IZ {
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
	I0 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[149])))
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
	Fn2762(m, hi)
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
	I1 = m.G5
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
	ib = I1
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
	I2 = m.G5
	s3 = *(*int32)(unsafe.Add(a, uint32(I2)))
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
	I7 = m.Env.PyObject_GetAttr(m, lb, tj)
	a = m.M
	aW = I7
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
	I9 = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = I9
	Ja = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aW
	lc = 0
	hl = m.Env.PyObject_VectorcallMethod(m, Ja, c+64, int32(-2147483645), lc)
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
	Jb = m.G5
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
		H = Jb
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
	Jc = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[123])))
	Je = m.G5
	bm = Fn2776(m, Jd)
	a = m.M
	if bm == 0 {
		ax = lc
		ay = 2113
		az = Je
		goto c
	}
	le = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Jf = m.G14
	if le != Jf {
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
	Jg = m.G12
	if le != Jg {
		goto fc
	}
	Jh = m.G12
	Ji = *(*int32)(unsafe.Add(a, uint32(Jh)+44))
	Jj = m.T0[Ji].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	hm = Jj
b2:
	Jr = m.G5
	if hm != 0 {
		b8 = hm
		goto ac
	}
	cU = 0
	tC = cU
	tD = cU
	tE = cU
	tF = 2113
	tG = Jr
	tH = cU
	tI = cU
	tJ = cU
	goto br
fc:
	Jk = m.G34
	if le == Jk {
		Jl = m.G34
		Jm = *(*int32)(unsafe.Add(a, uint32(Jl)+44))
		Jn = m.T0[Jm].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		hm = Jn
		goto b2
	}
	Jo = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[83])))
	Jq = m.Env.PyObject_Format(m, l1, Jp)
	a = m.M
	hm = Jq
	goto b2
dL:
	Jx = m.Env.PyObject_SetAttr(m, lu, tw, ba)
	a = m.M
	ty = Jx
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
	JJ = m.G5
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
		H = JJ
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
	JK = m.G5
	ax = eY
	ay = hp
	az = JK
	goto c
}
func Fn3529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[152])))
	is = Fn3467(m, l1, sh)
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
	Fn3334(m, rB+49024, a5, rB+2103)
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
	sj = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = sj
	sk = m.G26
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	cT = Fn3320(m, sl, b+28, -2147483647)
	a = m.M
	Fn3307(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cS
	dG = 813
	if cT == cS {
		cO = dG
		cP = cS
		goto m
	}
	cj = 0
	Fn3367(m, cT, cj, cj, cj)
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
	cU = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[154])))
	sn = m.G5
	if cU == sn {
		goto aW
	}
	iv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	so = m.G34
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
	eJ = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[154])))
	if l2 == eJ {
		goto dc
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	sB = m.G34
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
	eL = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[152])))
	iE = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < iE {
		dB = eL
		dC = b
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = iE + 1
	sJ = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[152])))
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
	iN = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[155])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[156])))
	su = m.G5
	if cV == su {
		goto a1
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	sv = m.G34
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
	ss = Fn3425(m, sr)
	a = m.M
	eH = ss
	goto a2
db:
	sp = m.G12
	if iv != sp {
		goto aW
	}
	if l2 == cU {
		goto o
	}
	sq = Fn3491(m, l2, cU)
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
	sz = Fn3425(m, sy)
	a = m.M
	eI = sz
	goto a3
dj:
	sw = m.G12
	if ix != sw {
		goto a1
	}
	if l2 == cV {
		goto o
	}
	sx = Fn3454(m, l2, cV)
	a = m.M
	eI = sx
	goto a3
df:
	sL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[156])))
	if l2 == eM {
		goto dk
	}
	iF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	sM = m.G34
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
	iC = Fn3425(m, iA)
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
	sE = m.G34
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+100))
	sG = m.T0[sF].(func(*base.Module, int32, int32, int32) int32)(m, eJ, l2, 2)
	a = m.M
	iA = sG
	goto a5
dd:
	sC = m.G12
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
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = sU
	sV = m.G26
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	cW = Fn3320(m, sW, b+28, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dH
	dI = 819
	if cW == dH {
		cO = dI
		cP = dH
		goto m
	}
	ck = 0
	Fn3367(m, cW, ck, ck, ck)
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
	iI = Fn3425(m, iG)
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
	sP = m.G34
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)+100))
	sR = m.T0[sQ].(func(*base.Module, int32, int32, int32) int32)(m, eM, l2, 2)
	a = m.M
	iG = sR
	goto a6
dl:
	sN = m.G12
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
	iP = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[158])))
	if l1 == iP {
		goto a7
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s2 = m.G12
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
	cX = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[159])))
	s8 = m.G5
	if cX != s8 {
		goto du
	}
dv:
	t2 = m.Env.PyObject_RichCompare(m, l2, cX, int32(4))
	a = m.M
	t3 = Fn3425(m, t2)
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
	w2 = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[160])))
	hv = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[161])))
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
	w7 = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[160])))
	hw = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[162])))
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
	xd = m.G23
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
	dw = Fn3320(m, bY, eo, en)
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
	xf = m.G23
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
	bZ = Fn3320(m, xg, eq, ep)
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
	xi = m.G23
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
	xk = Fn3320(m, dy, pV, pU)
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
	xl = m.G12
	xm = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[158])))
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
	qc = Fn3431(m, be, p8, 1)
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
	qo = Fn3502(m, cM, l1)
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
	uJ = m.G23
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
	uL = Fn3320(m, uK, dS, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uL
	Fn3307(m, c8)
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
	cn = Fn3460(m, l1, l2, ff)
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
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[163])))
	j1 = Fn3523(m, cn, ug)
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
	dO = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[152])))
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
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[162])))
	a7 = Fn3319(m, um)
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
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[164])))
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
	jV = Fn3461(m, l1, cm)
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
	t4 = m.G34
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
	t0 = m.G23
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
	jE = Fn3320(m, c4, jB, jD)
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
	tY = m.G10
	cl = tY
	goto am
bC:
	tX = m.G9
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
	tW = m.G10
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
	tR = m.G34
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
	s9 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[160])))
	eP = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[165])))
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
	tf = m.G23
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
	n = Fn3320(m, tg, dJ, dK)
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
	th = m.G34
	if c0 != th {
		goto ee
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ti = m.G34
	if i8 != ti {
		goto ef
	}
	xY = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	xZ = *(*float64)(unsafe.Add(a, uint32(n)+8))
	tj = m.G9
	if base.F64_lt(xZ, xY) == 0 {
		goto b
	}
	s = tj
	goto a
ds:
	s5 = m.G34
	if iQ == s5 {
		xX = *(*float64)(unsafe.Add(a, uint32(l1)+8))
		eO = base.F64_eq(xX, float64(1))
		goto a8
	}
	iR = 0
	s6 = m.Env.PyObject_RichCompare(m, l1, iP, int32(2))
	a = m.M
	iS = Fn3425(m, s6)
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
	tb = m.G18
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	td = m.Env.PyErr_GivenExceptionMatches(m, iW, tc)
	a = m.M
	if td == 0 {
		goto bx
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eg:
	iX = Fn3337(m, eP)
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
	tq = m.G12
	if c0 != tq {
		goto ej
	}
	if n == l2 {
		goto b
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tr = m.G12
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
	tk = m.G12
	if i8 != tk {
		goto g
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(n)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 15 < uint32(eY) {
		goto eo
	}
	tl = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	tm = m.G9
	if base.F64_lt(cQ, base.F64_convert_i32_s(tl*(1-eY&3))) == 0 {
		goto b
	}
	s = tm
	goto a
eo:
	if uint64(base.I64_reinterpret_f64(cQ)<<1) < 18437736874454810624 {
		goto ep
	}
	tn = m.G9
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
	to = m.G9
	if base.F64_lt(cQ, float64(1.073741824e+09)) == 0 {
		goto g
	}
	s = to
	goto a
eq:
	tp = m.G9
	if i9 == 0 {
		s = tp
		goto a
	}
	if base.F64_gt(cQ, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
ej:
	tB = m.G14
	if c0 != tB {
		goto er
	}
	if n == l2 {
		goto b
	}
	tC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tD = m.G14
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
	tv = m.G34
	if ja != tv {
		goto g
	}
	cR = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 15 < uint32(e5) {
		goto es
	}
	tw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	tx = m.G9
	if base.F64_gt(cR, base.F64_convert_i32_s(tw*(1-e5&3))) != 0 {
		s = tx
		goto a
	}
	goto b
el:
	ts = m.G9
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
	ty = m.G9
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
	tz = m.G9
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
	tA = m.G9
	if base.F64_gt(cR, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	s = tA
	goto a
er:
	tH = m.G13
	if c0 != tH {
		goto ev
	}
	if n == l2 {
		goto b
	}
	jm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tI = m.G13
	if jm != tI {
		goto ew
	}
	tJ = Fn3530(m, n, l2)
	a = m.M
	s = tJ
	goto a
bG:
	tF = m.G10
	tG = m.G9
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
	tM = m.G36
	if c0 != tM {
		goto g
	}
	if n == l2 {
		goto b
	}
	jn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tN = m.G36
	if jn != tN {
		goto ez
	}
	tO = Fn3532(m, n, l2)
	a = m.M
	s = tO
	goto a
ew:
	tK = m.G36
	if jm != tK {
		goto g
	}
	tL = Fn3531(m, n, l2)
	a = m.M
	s = tL
	goto a
ez:
	tP = m.G13
	if jn != tP {
		goto g
	}
	tQ = Fn3533(m, n, l2)
	a = m.M
	s = tQ
	goto a
ea:
	tS = m.G12
	if jo != tS {
		goto dv
	}
	if l2 == cX {
		goto aj
	}
	tT = Fn3503(m, l2, cX)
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
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[156])))
	t7 = m.G12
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
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[166])))
	if ux == 0 {
		goto bJ
	}
	fk = 0
	cp = Fn3460(m, l1, l2, fk)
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
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[163])))
	km = Fn3524(m, cp, uz)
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
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[159])))
	kp = Fn3499(m, l2, uB)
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
	uC = m.G37
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	Fn3367(m, uD, dQ, dQ, dQ)
	a = m.M
	bg = dQ
	bh = dP
	bi = c
	goto i
dY:
	*(*int32)(unsafe.Add(a, uint32(dO))) = j5 + 1
	ui = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[152])))
	j6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if !(j6 <= 1073741823) {
		an = c5
		a6 = c5
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = j6 + 1
	uj = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[152])))
	an = c5
	a6 = uk
	goto bt
dZ:
	un = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[156])))
	co = Fn3508(m, uo, l2, float64(1))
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
	uq = m.G23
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
	ur = Fn3320(m, c6, kc, kd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ur
	Fn3307(m, fj)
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
	us = m.G9
	if w == us {
		goto bO
	}
	ut = m.G10
	if w == ut {
		goto bO
	}
	uu = m.G5
	if w != uu {
		goto eK
	}
bO:
	uv = m.G9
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
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[167])))
	kq = Fn3319(m, uF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kq
	fn = 853
	if kq == fm {
		au = fn
		av = fm
		goto e
	}
	dR = 0
	bM = Fn3460(m, l1, l2, dR)
	a = m.M
	if bM == dR {
		au = fn
		av = dR
		goto e
	}
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[156])))
	cq = Fn3508(m, uH, l2, float64(1))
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
	c7 = Fn3460(m, bM, cq, ks)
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
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[168])))
	fv = Fn3516(m, uN, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fv
	if fv == 0 {
		goto bj
	}
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[169])))
	kJ = Fn3322(m, uP, fv, float64(1.15))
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
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[170])))
	fx = Fn3516(m, uR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fx
	if fx == c9 {
		ek = c9
		goto v
	}
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[171])))
	kM = Fn3322(m, uT, fx, float64(-0.0873))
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
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[172])))
	fA = Fn3516(m, uV, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fA
	if fA == fz {
		ek = fz
		goto v
	}
	fB = 0
	uW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e = Fn3431(m, uW, fA, fB)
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
	cs = Fn3460(m, l1, l2, kT)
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
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[159])))
	kW = Fn3498(m, cs, uY, float64(0.5))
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
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[173])))
	fG = Fn3520(m, u0, d, float64(4.2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fG
	if fG == fF {
		goto bk
	}
	u1 = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[174])))
	l = Fn3508(m, u2, fG, float64(0.92))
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
	u4 = m.G23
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
	aq = Fn3320(m, u6, dV, dU)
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
	Fn3430(m, de, bQ, bP, bR)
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
	Fn3307(m, bp)
	a = m.M
	wS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3307(m, wS)
	a = m.M
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ej
	wT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3307(m, wT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ej
	wU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3307(m, wU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ej
	wV = m.G52
	wW = *(*int32)(unsafe.Add(a, uint32(wV)))
	wX = Fn3436(m, de, wW)
	a = m.M
	if wX == ej {
		goto eS
	}
	o6 = m.G1
	Fn3334(m, o6+49024, 865, o6+2103)
	a = m.M
	Fn3429(m, de, b+36, b+40, b+44)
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
	Fn3307(m, wY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pb
	Fn3430(m, de, bQ, bP, bR)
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
	vS = m.G23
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
	q = Fn3320(m, vT, d5, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	Fn3307(m, ms)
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
	vp = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[159])))
	vq = m.G12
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
	u7 = m.G34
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
	vf = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[160])))
	fP = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[175])))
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
	vl = m.G23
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
	L = Fn3320(m, vm, d0, dZ)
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
	vn = m.G34
	vo = m.G1
	if lz != vn {
		goto e0
	}
	x4 = *(*float64)(unsafe.Add(a, uint32(L)+8))
	dF = x4
	goto q
e3:
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[159])))
	va = m.G12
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
	vh = m.G18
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
	fR = Fn3337(m, fP)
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
	vy = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[160])))
	f8 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[161])))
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
	f9 = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[176])))
	vE = m.G5
	if f9 == vE {
		goto fl
	}
	vF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	vG = m.G34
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
	cu = Fn3431(m, ct, d, 0)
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
	vA = m.G18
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
	lL = Fn3337(m, f8)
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
	vI = Fn3462(m, f9, e, 0)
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
	cv = Fn3460(m, cu, h, gb)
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
	cw = Fn3431(m, cv, k, 0)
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
	vM = m.G23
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
	vO = Fn3320(m, vN, d3, d2)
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
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[152])))
	mj = Fn3467(m, f, vQ)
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
	ml = Fn3502(m, f, l1)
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
	Fn3307(m, a8)
	a = m.M
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dg
	mw = 875
	vU = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[177])))
	mx = Fn3524(m, j, vV)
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
	mz = Fn3510(m, q, l)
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
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[178])))
	cx = Fn3520(m, vX, d, float64(5.1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cx
	gq = 879
	if cx == 0 {
		eh = gq
		ei = dg
		goto z
	}
	vY = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[179])))
	mC = Fn3322(m, vZ, cx, float64(2.83))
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
	aM = Fn3460(m, v0, g, gr)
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
	Fn3307(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bS
	v1 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[180])))
	mH = Fn3319(m, v2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mH
	mI = 880
	if mH == bS {
		hm = bS
		goto aE
	}
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[156])))
	cy = Fn3508(m, v4, l2, float64(1))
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
	wP = m.G39
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	wR = m.Env.PyErr_Format(m, wQ, wO+7102, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = oL + 69872
	wL = m.G39
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	wN = m.Env.PyErr_Format(m, wM, oL+7102, b+16)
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
	cB = Fn3460(m, j, j, nz)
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
	v6 = m.G23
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
	bn = Fn3320(m, v8, d7, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bn
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3307(m, v9)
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
	Fn3307(m, u)
	a = m.M
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gC
	wa = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[161])))
	a9 = Fn3319(m, wb)
	a = m.M
	if a9 == 0 {
		o3 = 0
		o4 = 881
		o5 = gC
		goto ci
	}
	gD = 0
	wc = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[158])))
	gE = Fn3471(m, l1, wd, 1, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gE
	if gE == gD {
		o2 = gD
		goto cj
	}
	gF = 0
	di = Fn3460(m, gE, l2, gF)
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
	wf = m.G23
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
	bo = Fn3320(m, bT, d9, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bo
	Fn3307(m, mZ)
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
	Fn3307(m, r)
	a = m.M
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gK
	gL = 882
	wg = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[181])))
	ba = Fn3319(m, wh)
	a = m.M
	if ba == gK {
		oY = gK
		goto cl
	}
	gM = 0
	wi = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[158])))
	m5 = Fn3471(m, bo, wj, 1, gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = m5
	if m5 == gM {
		oV = ba
		oW = gL
		oX = gM
		goto cm
	}
	wk = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	wl = m.G23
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
	cz = Fn3320(m, dk, nb, na)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cz
	Fn3307(m, gP)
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
	wn = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[181])))
	bb = Fn3319(m, wn)
	a = m.M
	if bb == gQ {
		oY = gQ
		goto cl
	}
	gR = Fn3461(m, l1, bo)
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
	wr = m.G23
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
	cA = Fn3320(m, bU, ec, eb)
	a = m.M
	Fn3307(m, no)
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
	nu = Fn3431(m, cz, cA, gW)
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
	Fn3307(m, p)
	a = m.M
	x = bo
	y = bn
	F = aM
	z = nu
	goto cr
fK:
	ng = 0
	wo = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[158])))
	dl = Fn3471(m, gR, wp, 1, ng)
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
	hg = ww + 44012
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
	cD = Fn3431(m, cC, d, nC)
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
	ar = Fn3460(m, q, cE, 1)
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
	wt = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[180])))
	bc = Fn3319(m, wt)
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
	wv = m.G23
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
	as = Fn3320(m, dn, nS, nR)
	a = m.M
	Fn3307(m, gY)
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
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[181])))
	bd = Fn3319(m, wy)
	a = m.M
	if bd == 0 {
		ds = 0
		goto r
	}
	n3 = 0
	wz = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[158])))
	n4 = Fn3471(m, f, wA, 1, n3)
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
	wC = m.G23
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
	g2 = Fn3320(m, dp, oa, n9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g2
	Fn3307(m, g1)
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
	cF = Fn3461(m, z, g2)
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
	wE = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[181])))
	aN = Fn3319(m, wE)
	a = m.M
	if aN == g5 {
		goto aH
	}
	g6 = Fn3461(m, l1, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g6
	if g6 == 0 {
		hf = aN
		goto aG
	}
	wF = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[158])))
	oh = 0
	dq = Fn3471(m, g6, wG, 1, oh)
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
	wI = m.G23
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
	cG = Fn3320(m, bV, eg, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cG
	Fn3307(m, oo)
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
	aO = Fn3461(m, cF, cG)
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
	hg = wJ + 40138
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
	hb = Fn3461(m, f, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hb
	if hb == 0 {
		ds = aO
		goto r
	}
	wK = m.G1
	if y == 0 {
		hg = wK + 32525
		hh = aO
		hi = z
		hj = x
		hk = 0
		goto aF
	}
	ox = 0
	cH = Fn3460(m, hb, y, ox)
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
	cI = Fn3431(m, aO, cH, 0)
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
	oF = Fn3510(m, as, cI)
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
	xw = m.G26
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
	xy = Fn3428(m, b2, bs)
	a = m.M
	hM = xy
c1:
	if hM == 0 {
		goto B
	}
aO:
	qF = m.G1
	Fn3334(m, qF+49024, 840, qF+2103)
	a = m.M
	Fn3429(m, dt, b+36, b+44, b+40)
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
	w4 = m.G18
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	w6 = m.Env.PyErr_GivenExceptionMatches(m, pn, w5)
	a = m.M
	if w6 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gd:
	po = Fn3337(m, hv)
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
	w9 = m.G18
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	xb = m.Env.PyErr_GivenExceptionMatches(m, pr, xa)
	a = m.M
	if xb != 0 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto j
c4:
	ps = Fn3337(m, hw)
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
	xs = m.G34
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
	xo = m.G12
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
	xE = m.G21
	hM = base.B2i32(bs == xE)
	goto c1
ga:
	q4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	xG = m.G12
	xH = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[158])))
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
	xN = m.G34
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
	xJ = m.G12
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
