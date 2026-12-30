//go:build !arm64 && !amd64

package p25

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p24"
	"unsafe"
)

func Fn263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn4645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, t6, b, t7, t8, h3, t9, h4, ua, ub, uc, ud, s, c3, h5, ue int32
	var uf, h6, h7, eZ, h8, ug, e0, c4, h9, uh, e1, e2, ia, ui, ib, c5 int32
	var ic, id, b4, uj, uk, ul, um, e3, ie, ig, un, uo, up, c6, ih, b5 int32
	var ii, e4, ij, b6, ik, b7, b8, b9, e5, e6, il, im, z, e7, in, io int32
	var ip, uq, ur, ca, bB, us, cb, ut, iq, uu, cc, ir, uv, uw, e8, is int32
	var it, bC, c, q, g, c7, d, ux, iu, uy, iv, uz, iw, uA, uB, c8 int32
	var X, E, ix, iy, uC, e9, uD, cd, iz, iA, uE, uF, uG, iB, fa, aw int32
	var uH, iC, uI, iD, uJ, uK, fb, iE, iF, c9, iG, iH, fc, iI, iJ, iK int32
	var fd, J, ax, da, ai, uL, fe, ay, uM, iL, ff, iM, fg, iN, uN, ce int32
	var A, B, iO, uO, fh, uP, cf, iP, iQ, uQ, uR, uS, iR, fi, db, uT int32
	var iS, uU, iT, uV, uW, fj, fk, iU, iV, dc, iW, iX, iY, iZ, uX, fl int32
	var uY, cg, i0, i1, uZ, u0, u1, i2, fm, i3, u2, fn, u3, ch, i4, i5 int32
	var u4, u5, u6, i6, fo, dd, u7, i7, u8, i8, u9, va, az, fp, i9, ja int32
	var jb, jc, jd, je, vb, fq, vc, ci, jf, jg, vd, ve, vf, jh, fr, vg int32
	var vh, vi, vj, aj, fs, ft, vk, ji, vl, jj, vm, vn, aA, jk, jl, jm int32
	var jn, de, vo, vp, vq, jo, jp, vr, fu, vs, cj, jq, jr, vt, vu, vv int32
	var js, fv, jt, vw, ju, vx, vy, ck, jv, vz, jw, vA, vB, fw, df, jx int32
	var jy, fx, jz, jA, dg, vC, jB, vD, jC, vE, vF, fy, fz, fA, jD, jE int32
	var jF, fB, vG, vH, bD, fC, jG, jH, fD, fE, fF, jI, jJ, dh, ak, di int32
	var vI, cl, jK, vJ, jL, vK, fG, jM, jN, fH, jO, jP, fI, jQ, jR, jS int32
	var t, jT, vL, fJ, vM, cm, jU, jV, vN, vO, vP, jW, fK, aB, vQ, jX int32
	var vR, jY, vS, vT, fL, jZ, j0, cn, j1, j2, fM, j3, vU, fN, vV, co int32
	var j4, j5, vW, vX, vY, fO, fP, j6, dj, vZ, j7, v0, j8, v1, v2, N int32
	var cp, fQ, j9, ka, kb, kc, v3, fR, v4, cq, kd, ke, v5, v6, v7, fS int32
	var fT, dk, v8, kf, v9, kg, wa, wb, Y, fU, kh, ki, kj, kk, wc, fV int32
	var wd, cr, kl, km, we, wf, wg, kn, fW, dl, wh, ko, wi, kp, wj, wk int32
	var aC, fX, kq, kr, dm, ks, kt, ku, kv, kw, wl, wm, dn, do, kx, ky int32
	var kz, kA, kB, kC, kD, kE, wn, wo, al, kF, wp, dp, kG, kH, fY, kI int32
	var kJ, kK, kL, fZ, kM, kN, kO, f, kP, kQ, wq, f0, wr, cs, kR, kS int32
	var ws, wt, wu, kT, f1, dq, wv, kU, ww, kV, wx, wy, Z, kW, f2, kX int32
	var kY, kZ, wz, k0, wA, k1, wB, wC, f3, k2, k3, dr, k4, k5, k6, k7 int32
	var wD, f4, wE, ct, k8, k9, wF, wG, wH, f5, aD, wI, la, wJ, lb, wK int32
	var wL, f6, aE, lc, ld, f7, le, lf, lg, wM, f8, wN, cu, lh, li, wO int32
	var wP, wQ, lj, aa, wR, lk, wS, ll, wT, wU, O, lm, ln, wV, wW, bE int32
	var bF, lo, lp, f9, ga, lq, lr, ds, dt, aF, du, ls, bG, dv, lt, lu int32
	var lv, lw, lx, ly, lz, wX, wY, lA, wZ, lB, lC, gb, lD, lE, gc, aG int32
	var w0, w1, w2, w3, lF, lG, w4, dw, lH, lI, lJ, dx, cv, w5, w6, w7 int32
	var w8, w9, xa, lK, gd, ge, gf, gg, lL, lM, dy, dz, lN, xb, xc, cw int32
	var dA, xd, lO, xe, lP, xf, xg, gh, gi, lQ, lR, gj, dB, xh, lS, xi int32
	var gk, lT, xj, gl, lU, xk, gm, lV, xl, gn, lW, lX, dC, xm, xn, cx int32
	var dD, xo, lY, xp, lZ, xq, xr, gp, gq, l2, l3, gr, dE, xs, l4, xt int32
	var gs, l5, xu, gt, l6, xv, gu, l7, xw, gv, l8, l9, dF, xx, xy, cy int32
	var ma, xz, mb, xA, mc, xB, xC, gw, gx, md, me, gy, P, mf, mg, gz int32
	var xD, xE, am, gA, xF, mh, xG, mi, xH, xI, Q, mj, mk, xJ, xK, gB int32
	var bH, ml, mm, gC, gD, mn, mo, dG, dH, dI, xL, mp, xM, xN, gE, mq int32
	var mr, dJ, ms, xO, xP, F, mt, xQ, xR, xS, ab, xT, xU, gF, dK, mu int32
	var mv, mw, mx, cz, my, mz, gG, xV, I, xW, mA, mB, mC, gH, mD, mE int32
	var dL, v, xX, ac, xY, xZ, x0, mF, gI, x1, gJ, gK, R, mG, mH, gL int32
	var mI, mJ, mK, x2, x3, x4, x5, x6, gM, mL, mM, mN, x7, x8, gN, x9 int32
	var ya, yb, cA, yc, yd, ye, yf, yg, cB, mO, mP, mQ, mR, mS, mT, gO int32
	var mU, mV, yh, dM, mW, bI, mX, gP, mY, yi, e, mZ, dN, yj, yk, cC int32
	var dO, yl, m0, ym, m1, yn, yo, K, gQ, m2, m3, m4, yp, m5, yq, m6 int32
	var yr, ys, dP, yt, yu, m7, yv, gR, m8, m9, na, nb, dQ, ad, ae, nc int32
	var yw, yx, cD, nd, yy, ne, yz, yA, yB, gS, nf, ng, nh, aH, ni, yC int32
	var yD, yE, yF, nj, nk, yG, dR, nl, nm, nn, yH, yI, cE, dS, gT, yJ int32
	var no, yK, np, yL, yM, gU, gV, nq, nr, gW, dT, yN, ns, yO, gX, nt int32
	var yP, gY, nu, yQ, gZ, yR, yS, aI, bJ, yT, aJ, yU, yV, yW, yX, yY int32
	var yZ, nv, g0, nw, nx, g1, ny, nz, y0, g2, g3, nA, nB, dU, y1, y2 int32
	var y3, y4, y5, y6, dV, nC, nD, nE, y7, y8, y9, za, g4, zb, zc, an int32
	var nF, zd, ze, cF, zf, nG, zg, nH, zh, zi, S, g5, nI, nJ, nK, zj int32
	var nL, zk, nM, zl, zm, g6, zn, zo, g7, bK, nN, nO, g8, g9, nP, nQ int32
	var aK, dW, dX, zp, zq, zr, cG, nR, nS, zs, ha, nT, nU, hb, nV, nW int32
	var nX, nY, nZ, hc, n0, n1, dY, zt, zu, zv, zw, aL, zx, zy, zz, zA int32
	var zB, zC, zD, n2, hd, n3, n4, he, n5, n6, n7, zE, zF, zG, zH, zI int32
	var zJ, zK, n8, T, n9, oa, zL, zM, ao, zN, ob, zO, oc, zP, zQ, aM int32
	var od, oe, zR, zS, hf, cH, of, og, hg, hh, oh, oi, ap, dZ, d0, zT int32
	var zU, aN, oj, zV, zW, ok, ol, om, on, oo, op, d1, oq, or, os, ot int32
	var ou, ov, d2, aq, zX, zY, ow, ox, zZ, z0, z1, z2, z3, z4, bL, oy int32
	var z5, z6, z7, oz, oA, oB, oC, z8, hi, z9, Aa, Ab, Ac, oD, d3, Ad int32
	var Ae, oE, hj, oF, hk, oG, Af, Ag, Ah, d4, Ai, Aj, Ak, Al, oH, Am int32
	var An, Ao, oI, oJ, oK, oL, oM, hl, cI, d5, C, D, cJ, G, Ap, Aq int32
	var Ar, As, At, Au, Av, Aw, cK, Ax, oN, Ay, oO, Az, AA, hm, hn, oP int32
	var oQ, oR, d6, AB, oS, AC, ho, oT, AD, hp, oU, AE, hq, AF, hr, oV int32
	var oW, hs, AG, AH, AI, AJ, AK, AL, AM, AN, AO, AP, oX, AQ, AR, oY int32
	var cL, aO, aP, d7, ht, oZ, o0, d8, o1, aQ, aR, aS, d9, o2, o3, cM int32
	var ea, AS, o4, AT, o5, AU, AV, U, hu, hv, o6, o7, AW, AX, hw, bM int32
	var o8, o9, hx, hy, pa, pb, eb, ec, ed, AY, AZ, cN, pc, A0, pd, cO int32
	var ee, pe, pf, hz, pg, ph, hA, pi, pj, pk, pl, pm, A1, pn, aT, A2 int32
	var po, A3, pp, A4, A5, V, pq, aU, pr, ps, A6, A7, hB, bN, pt, pu int32
	var hC, hD, pv, pw, ef, eg, eh, A8, px, A9, ei, py, pz, pA, hE, pB int32
	var pC, ej, pD, pE, Ba, pF, pG, Bb, pH, ek, pI, pJ, pK, pL, pM, Bc int32
	var pN, Bd, pO, Be, Bf, el, cP, w, x, pP, pQ, pR, cQ, i, p, h int32
	var j, k, l, n, o, r, em, pS, pT, pU, en, pV, pW, pX, pY, pZ int32
	var eo, p0, p1, p2, ep, p3, p4, p5, eq, p6, p7, p8, er, p9, qa, qb int32
	var qc, Bg, aV, ar, Bh, qd, Bi, Bj, Bk, Bl, Bm, hF, qe, hG, qf, Bn int32
	var qg, hH, qh, Bo, Bp, hI, qi, y, qj, Bq, qk, Br, hJ, Bs, cR, ql int32
	var qm, Bt, Bu, Bv, qn, hK, Bw, qo, aW, as, Bx, qp, By, Bz, BA, BB int32
	var BC, hL, qq, hM, qr, BD, qs, hN, qt, BE, BF, hO, qu, H, qv, BG int32
	var qw, BH, qx, BI, BJ, qy, qz, qA, BK, BL, hP, hQ, qB, qC, qD, qE int32
	var bO, aX, qF, qG, BM, at, qH, BN, qI, qJ, qK, qL, qM, qN, qO, es int32
	var qP, qQ, cS, cT, cU, cV, aY, et, qR, qS, qT, qU, qV, qW, qX, eu int32
	var qY, qZ, q0, ev, q1, q2, q3, af, BO, q4, BP, q5, q6, q7, q8, BQ int32
	var q9, BR, ra, rb, hR, rc, cW, rd, hS, re, bP, hT, bQ, rf, rg, rh int32
	var ew, ri, rj, rk, rl, rm, rn, bR, ex, ey, BS, BT, ez, ro, rp, rq int32
	var rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD, rE, rF, aZ int32
	var BU, rG, BV, rH, BW, BX, hU, rI, rJ, eA, rK, rL, BY, rM, BZ, rN int32
	var B0, B1, rO, rP, rQ, rR, B2, B3, bS, cX, rS, rT, hV, hW, rU, rV int32
	var au, av, eB, eC, B4, a0, rW, B5, rX, rY, rZ, r0, r1, r2, eD, r3 int32
	var r4, r5, r6, r7, eE, r8, r9, sa, sb, sc, eF, eG, sd, se, cY, sf int32
	var sg, eH, sh, si, sj, sk, sl, sm, a1, a2, cZ, a3, eI, sn, so, sp int32
	var sq, sr, eJ, ss, st, su, eK, sv, sw, sx, ag, B6, sy, B7, sz, sA int32
	var sB, hX, sC, c0, sD, hY, sE, bT, hZ, bU, sF, sG, sH, eL, sI, sJ int32
	var sK, sL, sM, sN, bV, eM, eN, B8, B9, eO, sO, sP, sQ, sR, sS, sT int32
	var sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9 int32
	var ta, tb, tc, td, a4, a5, a6, a7, a8, a9, ba, bW, ah, te, eP, tf int32
	var tg, th, ti, c1, tj, tk, bX, bY, bZ, b0, b1, b2, b3, tl, tm, tn int32
	var to, tp, bb, eQ, eR, tq, tr, h0, Ca, Cb, Cc, Cd, Ce, ts, c2, h1 int32
	var h2, L, bc, bd, W, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var eS, tt, tu, tv, tw, eT, tx, ty, eU, tz, tA, eV, tB, tC, eW, tD int32
	var tE, eX, tF, tG, tH, bp, eY, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU, tV int32
	var tW, tX, tY, tZ, t0, t1, t2, t3, t4, t5 int32
	_, _, _, _, _, _ = um, up, Ao, BT, B9, Ce
	u = 0
	t6 = m.G0
	b = t6 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	t7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t8 = m.G12
	if t7 != t8 {
		goto dk
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h3 <= t9>>1 {
		goto dl
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h4
	ua = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ub = *(*int32)(unsafe.Add(a, uint32(ua+h4<<2)))
	s = ub
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = s
	c3 = 0
	if s == c3 {
		c2 = c3
		goto i
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ue = m.G29
	if h5 == ue {
		goto dm
	}
	uf = m.G12
	if h5 != uf {
		goto dn
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if h6 != 4 {
		b4 = h6
		goto a2
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < h8 {
		e0 = h7
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = h8 + 1
	ug = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e0 = ug
do:
	c4 = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < h9 {
		e1 = e0
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = h9 + 1
	uh = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e1 = uh
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c4
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < ia {
		ib = e1
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = ia + 1
	ui = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ib = ui
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e2
	c5 = *(*int32)(unsafe.Add(a, uint32(ib)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ic {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = ic + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c5
	b7 = c5
	b8 = eZ
	b9 = c4
a3:
	e5 = b + 156
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	il = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < il {
		bC = e5
		c = b7
		q = b8
		g = b9
		goto j
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = im
	if im != 0 {
		bC = e5
		c = b7
		q = b8
		g = b9
		goto j
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
	bC = e5
	c = b7
	q = b8
	g = b9
j:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(bC))) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c7
	d = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c7
	ux = m.G5
	if c != ux {
		goto ds
	}
	iu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iu {
		E = d
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iu + 1
	E = d
a4:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ix
	iy = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[0])))
	e9 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[1])))
	uD = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, uC, e9, uD)
	a = m.M
	if cd == ix {
		goto dt
	}
	iz = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < iz {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = iz + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cd
	aw = cd
dv:
	uH = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[2])))
	uI = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(uI)+72))
	if iD == 0 {
		goto dw
	}
	uJ = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, aw, iC)
	a = m.M
	fb = uJ
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fb
	if fb == 0 {
		goto a5
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iE {
		goto a6
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iF
	if iF != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	iG = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < iG {
		goto a7
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = iH
	if iH != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if q != c9 {
		goto dy
	}
	fc = m.G5
	iI = *(*int32)(unsafe.Add(a, uint32(fc)))
	if iI < 1073741824 {
		iK = iI
		fd = fc
		goto a8
	}
	J = fc
a9:
	ax = b + 68
	da = b + 64 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	uL = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	fe = uL
dz:
	ay = *(*int32)(unsafe.Add(a, uint32(fe)))
	if ay == 0 {
		goto dA
	}
	uM = m.G5
	if ay != uM {
		goto dB
	}
dA:
	iL = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	if iL != 0 {
		fe = iL
		goto dz
	}
	ff = 0
	ce = ff
	A = ff
	B = ff
dC:
	iO = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[0])))
	fh = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[1])))
	uP = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, uO, fh, uP)
	a = m.M
	if cf == 0 {
		goto dD
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < iP {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = iP + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cf
	db = cf
dF:
	uT = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[2])))
	uU = *(*int32)(unsafe.Add(a, uint32(db)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(uU)+72))
	if iT == 0 {
		goto dG
	}
	uV = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, db, iS)
	a = m.M
	fj = uV
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fj
	if fj == 0 {
		goto ba
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+156))
	iU = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < iU {
		goto bb
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = iV
	if iV != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	iW = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < iW {
		goto bc
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = iX
	if iX != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if q != dc {
		goto dI
	}
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iY
	iZ = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[0])))
	fl = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[1])))
	uY = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	cg = m.Env.X_PyDict_GetItem_KnownHash(m, uX, fl, uY)
	a = m.M
	if cg == iY {
		goto dJ
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < i0 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = i0 + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cg
	aT = cg
dL:
	A2 = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[2])))
	A3 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(A3)+72))
	if pp == 0 {
		goto dM
	}
	A4 = m.T0[pp].(func(*base.Module, int32, int32) int32)(m, aT, po)
	a = m.M
	V = A4
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	pq = 751
	if V != 0 {
		goto dO
	}
	aU = pq
e:
	w = aU
	x = 0
a:
	pP = w
	pQ = 0
	pR = x
dP:
	cQ = 0
	i = cQ
	p = pP
	h = q
	j = pQ
	k = cQ
	l = cQ
	n = cQ
	o = cQ
	r = pR
b:
	em = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if em == 0 {
		goto w
	}
	pS = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < pS {
		goto w
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = pT
	if pT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
w:
	pU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pU
	en = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if en == pU {
		goto x
	}
	pV = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < pV {
		goto x
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = pW
	if pW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
x:
	pX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = pX
	if r == pX {
		goto y
	}
	pY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pY {
		goto y
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = pZ
	if pZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if eo == 0 {
		goto z
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < p0 {
		goto z
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = p1
	if p1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
z:
	p2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p2
	ep = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ep == p2 {
		goto A
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < p3 {
		goto A
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = p4
	if p4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
A:
	p5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = p5
	eq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if eq == p5 {
		goto B
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < p6 {
		goto B
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = p7
	if p7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
B:
	p8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p8
	er = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if er == p8 {
		goto C
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < p9 {
		goto C
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = qa
	if qa != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
C:
	qb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qb
	qc = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	Bg = m.G63
	if qc == qb {
		ah = p
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(qc)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(Bg)))
	if aV == ar {
		goto D
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	qd = *(*int32)(unsafe.Add(a, uint32(Bh)+84))
	if qd&67108864 == 0 {
		goto dQ
	}
	Bi = Fn4445(m, aV, ar)
	a = m.M
	hI = Bi
bd:
	if hI == 0 {
		goto E
	}
D:
	qi = m.G1
	Fn4423(m, qi+34921, p, qi+2220)
	a = m.M
	Fn4424(m, ai, b+152, b+136, b+140)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	qj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < qj {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = qj + 1
dR:
	Bq = m.G5
	if c == Bq {
		goto dS
	}
	qk = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[0])))
	hJ = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[1])))
	Bs = *(*int32)(unsafe.Add(a, uint32(hJ)+12))
	cR = m.Env.X_PyDict_GetItem_KnownHash(m, Br, hJ, Bs)
	a = m.M
	if cR == 0 {
		goto dT
	}
	ql = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ql {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ql + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cR
	aZ = cR
dV:
	BU = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[2])))
	BV = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	rH = *(*int32)(unsafe.Add(a, uint32(BV)+72))
	if rH == 0 {
		goto dW
	}
	BW = m.T0[rH].(func(*base.Module, int32, int32) int32)(m, aZ, rG)
	a = m.M
	hU = BW
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hU
	if hU == 0 {
		goto be
	}
	rI = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < rI {
		goto bf
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = rJ
	if rJ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	rK = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < rK {
		goto bg
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = rL
	if rL != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if h != eA {
		goto bh
	}
dS:
	BY = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[3])))
	BZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	rN = *(*int32)(unsafe.Add(a, uint32(BZ)+76))
	if rN == 0 {
		goto dY
	}
	B0 = m.T0[rN].(func(*base.Module, int32, int32, int32) int32)(m, y, rM, d)
	a = m.M
	rO = B0
dZ:
	rP = 0
	if rP <= rO {
		goto d0
	}
	a1 = 799
	a2 = rP
F:
	cZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	eI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if eI == a3 {
		goto G
	}
	sn = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < sn {
		goto G
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = so
	if so != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
G:
	sp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = sp
	if a2 == sp {
		goto H
	}
	sq = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < sq {
		goto H
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = sr
	if sr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
H:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if eJ == 0 {
		goto I
	}
	ss = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < ss {
		goto I
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = st
	if st != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
I:
	su = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = su
	eK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if eK == su {
		goto J
	}
	sv = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < sv {
		goto J
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = sw
	if sw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
J:
	sx = *(*int32)(unsafe.Add(a, uint32(cZ)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(sx)))
	B6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(sx))) = B6
	sy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = sy
	if ag == sy {
		goto d1
	}
	B7 = m.G5
	if ag != B7 {
		goto d2
	}
d1:
	sz = 0
	if ag == sz {
		goto K
	}
	sA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < sA {
		goto K
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = sB
	if sB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	sE = 0
	bT = sE
	hZ = sz
	bU = sE
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hZ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bT
	Fn4424(m, cZ, b+112, b+124, b+120)
	a = m.M
	sF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < sF {
		goto bi
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = sG
	if sG != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bi:
	sH = *(*int32)(unsafe.Add(a, uint32(cZ)+92))
	eL = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = hZ
	if eL == 0 {
		goto L
	}
	sI = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < sI {
		goto L
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = sJ
	if sJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
L:
	if bU == 0 {
		goto M
	}
	sK = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < sK {
		goto M
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = sL
	if sL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
M:
	if bT == 0 {
		goto N
	}
	sM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < sM {
		goto N
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = sN
	if sN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
N:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if eN == 0 {
		goto bj
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(eN)+20))
	if B8 == bV {
		goto bj
	}
	B9 = m.Env.PyException_SetTraceback(m, eN, bV)
	a = m.M
bj:
	eO = *(*int32)(unsafe.Add(a, uint32(cZ)+88))
	*(*int32)(unsafe.Add(a, uint32(cZ)+88)) = eN
	if eO == 0 {
		goto O
	}
	sO = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < sO {
		goto O
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = sP
	if sP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
O:
	if eM == 0 {
		goto P
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < sQ {
		goto P
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = sR
	if sR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
P:
	sS = b + 108
	sT = b + 104
	sU = b + 100
	sV = b + 120
	sW = b + 124
	sX = b + 112
	if bV == 0 {
		a4 = sU
		a5 = a1
		a6 = sS
		a7 = sW
		a8 = sT
		a9 = sV
		ba = sX
		goto f
	}
	sY = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < sY {
		a4 = sU
		a5 = a1
		a6 = sS
		a7 = sW
		a8 = sT
		a9 = sV
		ba = sX
		goto f
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = sZ
	s0 = b + 108
	s1 = b + 104
	s2 = b + 100
	s3 = b + 120
	s4 = b + 124
	s5 = b + 112
	if sZ != 0 {
		a4 = s2
		a5 = a1
		a6 = s0
		a7 = s4
		a8 = s1
		a9 = s3
		ba = s5
		goto f
	}
	s6 = bV
	s7 = s2
	s8 = a1
	s9 = s0
	ta = s4
	tb = s1
	tc = s3
	td = s5
d4:
	m.Env.X_Py_Dealloc(m, s6)
	a = m.M
	a4 = s7
	a5 = s8
	a6 = s9
	a7 = ta
	a8 = tb
	a9 = tc
	ba = td
f:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(a7))) = bW
	*(*int32)(unsafe.Add(a, uint32(ba))) = bW
	*(*int32)(unsafe.Add(a, uint32(a9))) = bW
	*(*int32)(unsafe.Add(a, uint32(a4))) = bW
	*(*int32)(unsafe.Add(a, uint32(a8))) = bW
	*(*int32)(unsafe.Add(a, uint32(a6))) = bW
	ah = a5
k:
	te = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	eP = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(te))) = ce
	if eP == 0 {
		goto Q
	}
	tf = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < tf {
		goto Q
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = tg
	if tg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
Q:
	if A == 0 {
		goto R
	}
	th = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < th {
		goto R
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ti
	if ti != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	c1 = 0
	if B == c1 {
		bc = i
		bd = ah
		W = c1
		be = c
		bf = h
		bg = g
		bh = d
		bi = j
		bj = E
		bk = k
		bl = l
		bm = n
		bn = o
		bo = J
		goto g
	}
	tj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < tj {
		bc = i
		bd = ah
		W = c1
		be = c
		bf = h
		bg = g
		bh = d
		bi = j
		bj = E
		bk = k
		bl = l
		bm = n
		bn = o
		bo = J
		goto g
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = tk
	if tk != 0 {
		bc = i
		bd = ah
		W = c1
		be = c
		bf = h
		bg = g
		bh = d
		bi = j
		bj = E
		bk = k
		bl = l
		bm = n
		bn = o
		bo = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	bc = i
	bd = ah
	W = c1
	be = c
	bf = h
	bg = g
	bh = d
	bi = j
	bj = E
	bk = k
	bl = l
	bm = n
	bn = o
	bo = J
g:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if eS == 0 {
		goto S
	}
	tt = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < tt {
		goto S
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = tu
	if tu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
S:
	if W == 0 {
		goto T
	}
	tv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < tv {
		goto T
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = tw
	if tw != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
T:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if eT == 0 {
		goto U
	}
	tx = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < tx {
		goto U
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = ty
	if ty != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
U:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if eU == 0 {
		goto V
	}
	tz = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < tz {
		goto V
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = tA
	if tA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
V:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if eV == 0 {
		goto W
	}
	tB = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < tB {
		goto W
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = tC
	if tC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
W:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eW == 0 {
		goto X
	}
	tD = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < tD {
		goto X
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = tE
	if tE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
X:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if eX == 0 {
		goto Y
	}
	tF = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < tF {
		goto Y
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = tG
	if tG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
Y:
	tH = m.G1
	Fn4423(m, tH+34921, bd, tH+2220)
	a = m.M
	bp = bc
	eY = 0
	bq = be
	br = bf
	bs = bg
	bt = bh
	bu = bi
	bv = bj
	bw = bk
	bx = bl
	by = bm
	bz = bn
	bA = bo
Z:
	if br == 0 {
		goto aa
	}
	tI = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < tI {
		goto aa
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = tJ
	if tJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aa:
	if bs == 0 {
		goto ab
	}
	tK = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < tK {
		goto ab
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = tL
	if tL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ab:
	if bt == 0 {
		goto ac
	}
	tM = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < tM {
		goto ac
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = tN
	if tN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ac:
	if bq == 0 {
		goto ad
	}
	tO = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < tO {
		goto ad
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = tP
	if tP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ad:
	if bv == 0 {
		goto ae
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < tQ {
		goto ae
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = tR
	if tR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ae:
	if bA == 0 {
		goto af
	}
	tS = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < tS {
		goto af
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = tT
	if tT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
af:
	if bz == 0 {
		goto ag
	}
	tU = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < tU {
		goto ag
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = tV
	if tV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ag:
	if by == 0 {
		goto ah
	}
	tW = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < tW {
		goto ah
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = tX
	if tX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ah:
	if bx == 0 {
		goto ai
	}
	tY = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < tY {
		goto ai
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = tZ
	if tZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ai:
	if bw == 0 {
		goto aj
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < t0 {
		goto aj
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = t1
	if t1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aj:
	if bp == 0 {
		goto ak
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < t2 {
		goto ak
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = t3
	if t3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ak:
	if bu == 0 {
		goto al
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < t4 {
		goto al
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = t5
	if t5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
al:
	m.G0 = b + 160
	return eY
dk:
	ud = Fn4646(m, l0)
	a = m.M
	s = ud
	goto a1
dl:
	uc = Fn4640(m, l0)
	a = m.M
	s = uc
	goto a1
am:
	L = 0
	bc = L
	bd = 746
	W = h1
	be = L
	bf = L
	bg = L
	bh = L
	bi = h2
	bj = L
	bk = L
	bl = L
	bm = L
	bn = L
	bo = L
	goto g
i:
	h1 = c2
	h2 = 0
	goto am
bk:
	h1 = bB
	h2 = ts
	goto am
r:
	tq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < tq {
		goto bl
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = tr
	if tr != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bl:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h0
	Ca = Fn4637(m)
	a = m.M
	if Ca != 0 {
		ts = h0
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR
	Cb = m.G1
	Cc = m.G35
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)))
	Ce = m.Env.PyErr_Format(m, Cd, Cb+44210, b+48)
	a = m.M
	h1 = bB
	h2 = h0
	goto am
dn:
	z = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z
	if z == 0 {
		c2 = c3
		goto i
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	in = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < in {
		goto bm
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = io
	if io != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
bm:
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ip
	uq = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(ur)+112))
	bB = m.T0[ca].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if bB != 0 {
		goto d5
	}
	eQ = ip
	eR = uq + 21592
	goto r
d6:
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ih = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ih {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = ih + 1
d7:
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b5
	ii = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ii {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = ii + 1
d8:
	e4 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e4
	ij = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < ij {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = ij + 1
d9:
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b6
	ik = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ik {
		b7 = b6
		b8 = c6
		b9 = b5
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ik + 1
	b7 = b6
	b8 = c6
	b9 = b5
	goto a3
a2:
	if b4 < 5 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	uj = m.G1
	uk = m.G35
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	um = m.Env.PyErr_Format(m, ul, uj+102482, b+16)
	a = m.M
	c2 = c3
	goto i
dm:
	id = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if id == 4 {
		goto d6
	}
	b4 = id
	goto a2
ea:
	e3 = 0
	if b4 < e3 {
		c2 = e3
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4
	ie = m.G1
	if b4 == 1 {
		goto eb
	}
	ig = 21592
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ie + ig
	un = m.G35
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	up = m.Env.PyErr_Format(m, uo, ie+44210, b+32)
	a = m.M
	c2 = e3
	goto i
eb:
	ig = 102944
	goto ec
d5:
	us = m.G1
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if cb == 0 {
		eQ = 1
		eR = us + 102944
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cb
	ut = m.G1
	iq = m.T0[ca].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if iq == 0 {
		eQ = 2
		eR = ut + 21592
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iq
	uu = m.G1
	cc = m.T0[ca].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if cc == 0 {
		eQ = 3
		eR = uu + 21592
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cc
	ir = 0
	uv = m.T0[ca].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	uw = Fn4636(m, uv, 4)
	a = m.M
	if uw < ir {
		ts = ir
		goto bk
	}
	e8 = b + 140
	is = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < is {
		bC = e8
		c = cc
		q = bB
		g = cb
		goto j
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = it
	if it != 0 {
		bC = e8
		c = cc
		q = bB
		g = cb
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	bC = e8
	c = cc
	q = bB
	g = cb
	goto j
ds:
	uy = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[4])))
	uz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(uz)+72))
	if iw == 0 {
		goto ed
	}
	uA = m.T0[iw].(func(*base.Module, int32, int32) int32)(m, c, iv)
	a = m.M
	c8 = uA
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c8
	if c8 != 0 {
		E = c8
		goto a4
	}
	X = 0
	bc = X
	bd = 747
	W = X
	be = c
	bf = q
	bg = g
	bh = d
	bi = X
	bj = X
	bk = X
	bl = X
	bm = X
	bn = X
	bo = X
	goto g
ed:
	uB = m.Env.PyObject_GetAttr(m, c, iv)
	a = m.M
	c8 = uB
	goto ee
bn:
	bb = 0
	bc = bb
	bd = to
	W = tp
	be = c
	bf = q
	bg = g
	bh = d
	bi = bb
	bj = E
	bk = bb
	bl = bb
	bm = bb
	bn = bb
	bo = bb
	goto g
a5:
	to = 748
	tp = 0
	goto bn
dt:
	iA = m.Env.PyErr_Occurred(m)
	a = m.M
	if iA == 0 {
		goto bo
	}
	uE = m.G17
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	uG = m.Env.PyErr_GivenExceptionMatches(m, iA, uF)
	a = m.M
	if uG != 0 {
		goto ef
	}
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iB
	to = 748
	tp = iB
	goto bn
bo:
	fa = Fn4447(m, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fa
	if fa == 0 {
		goto a5
	}
	aw = fa
	goto dv
ef:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
dw:
	uK = m.Env.PyObject_GetAttr(m, aw, iC)
	a = m.M
	fb = uK
	goto dx
a8:
	*(*int32)(unsafe.Add(a, uint32(fd))) = iK + 1
	J = fd
	goto a9
dy:
	iJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iJ {
		J = g
		goto a9
	}
	iK = iJ
	fd = g
	goto a8
dB:
	iM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iM {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = iM + 1
eg:
	fg = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < iN {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = iN + 1
eh:
	uN = m.Env.PyException_GetTraceback(m, ay)
	a = m.M
	ce = ay
	A = fg
	B = uN
	goto dC
l:
	tl = m.G5
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	if 1073741823 < tm {
		bp = bX
		eY = tl
		bq = c
		br = bY
		bs = g
		bt = d
		bu = bZ
		bv = E
		bw = b0
		bx = b1
		by = b2
		bz = b3
		bA = J
		goto Z
	}
	tn = m.G5
	*(*int32)(unsafe.Add(a, uint32(tn))) = tm + 1
	bp = bX
	eY = tn
	bq = c
	br = bY
	bs = g
	bt = d
	bu = bZ
	bv = E
	bw = b0
	bx = b1
	by = b2
	bz = b3
	bA = J
	goto Z
ba:
	w = 750
	x = 0
	goto a
dD:
	iQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iQ == 0 {
		goto bp
	}
	uQ = m.G17
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	uS = m.Env.PyErr_GivenExceptionMatches(m, iQ, uR)
	a = m.M
	if uS != 0 {
		goto ei
	}
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iR
	w = 750
	x = iR
	goto a
bp:
	fi = Fn4447(m, fh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fi
	if fi == 0 {
		goto ba
	}
	db = fi
	goto dF
ei:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
dG:
	uW = m.Env.PyObject_GetAttr(m, db, iS)
	a = m.M
	fj = uW
	goto dH
an:
	pH = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	ek = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = ce
	if ek == 0 {
		goto ao
	}
	pI = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < pI {
		goto ao
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = pJ
	if pJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
ao:
	if A == 0 {
		goto ap
	}
	pK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < pK {
		goto ap
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = pL
	if pL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	pM = 0
	Bc = m.G5
	if B == pM {
		el = Bc
		goto aq
	}
	pN = *(*int32)(unsafe.Add(a, uint32(B)))
	Bd = m.G5
	if 1073741823 < pN {
		el = Bd
		goto aq
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = pO
	Be = m.G5
	if pO != 0 {
		el = Be
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	Bf = m.G5
	el = Bf
aq:
	cP = 0
	bp = cP
	eY = el
	bq = c
	br = q
	bs = g
	bt = d
	bu = pM
	bv = E
	bw = cP
	bx = cP
	by = cP
	bz = cP
	bA = J
	goto Z
bq:
	Bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(Bb))) = pG + 1
	goto an
dO:
	pr = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < pr {
		goto br
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ps
	if ps != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	A6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	A7 = m.G28
	if A6 == A7 {
		goto ej
	}
	ef = V
	eg = ax
	eh = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	A8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A8
	px = 0
	A9 = Fn4448(m, ef, eg, eh, px)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = A9
	ei = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ei == px {
		goto as
	}
	py = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < py {
		goto as
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = pz
	if pz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
as:
	pA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pA
	hE = *(*int32)(unsafe.Add(a, uint32(b)+152))
	pB = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < pB {
		goto bs
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = pC
	if pC != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ej != 0 {
		goto ek
	}
	pP = pq
	pQ = pA
	pR = 0
	goto dP
dI:
	i3 = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[0])))
	fn = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[1])))
	u3 = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, u2, fn, u3)
	a = m.M
	if ch == 0 {
		goto el
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < i4 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = i4 + 1
em:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ch
	dd = ch
en:
	u7 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[5])))
	u8 = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(u8)+72))
	if i8 == 0 {
		goto eo
	}
	u9 = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, dd, i7)
	a = m.M
	az = u9
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = az
	if az == 0 {
		goto bt
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b)+148))
	i9 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < i9 {
		goto bu
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = ja
	if ja != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	jb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jb {
		goto bv
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jc
	if jc != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if q != az {
		goto eq
	}
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jd
	je = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[0])))
	fq = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[1])))
	vc = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, vb, fq, vc)
	a = m.M
	if ci == jd {
		goto er
	}
	jf = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jf {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = jf + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ci
	ea = ci
et:
	AS = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[5])))
	AT = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(AT)+72))
	if o5 == 0 {
		goto eu
	}
	AU = m.T0[o5].(func(*base.Module, int32, int32) int32)(m, ea, o4)
	a = m.M
	U = AU
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	hu = 754
	if U == 0 {
		aU = hu
		goto e
	}
	hv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	o6 = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < o6 {
		goto bw
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = o7
	if o7 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	AW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	AX = m.G28
	if AW == AX {
		goto ew
	}
	eb = U
	ec = ax
	ed = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	AY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = AY
	AZ = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cN
	if cN == 0 {
		aU = hu
		goto e
	}
	pc = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < pc {
		pd = cN
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = pc + 1
	A0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	pd = A0
ex:
	cO = m.Env.PyObject_Vectorcall(m, eb, ec, ed, pd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cO
	ee = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ee == 0 {
		goto au
	}
	pe = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < pe {
		goto au
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = pf
	if pf != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	hz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	pg = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < pg {
		goto bx
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = ph
	if ph != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	hA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	pi = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < pi {
		goto by
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = pj
	if pj != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
by:
	pk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = pk
	if cO == pk {
		aU = hu
		goto e
	}
	pl = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < pl {
		goto bz
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = pm
	if pm != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	A1 = m.G5
	pn = *(*int32)(unsafe.Add(a, uint32(A1)))
	if 1073741824 <= pn {
		goto an
	}
	pG = pn
	goto bq
dJ:
	i1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i1 == 0 {
		goto bA
	}
	uZ = m.G17
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	u1 = m.Env.PyErr_GivenExceptionMatches(m, i1, u0)
	a = m.M
	if u1 != 0 {
		goto ey
	}
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i2
	w = 751
	x = i2
	goto a
bA:
	fm = Fn4447(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fm
	if fm != 0 {
		aT = fm
		goto dL
	}
	w = 751
	x = 0
	goto a
ey:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bA
bt:
	w = 753
	x = 0
	goto a
el:
	i5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i5 == 0 {
		goto bB
	}
	u4 = m.G17
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	u6 = m.Env.PyErr_GivenExceptionMatches(m, i5, u5)
	a = m.M
	if u6 != 0 {
		goto ez
	}
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i6
	w = 753
	x = i6
	goto a
bB:
	fo = Fn4447(m, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fo
	if fo == 0 {
		goto bt
	}
	dd = fo
	goto en
ez:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bB
eo:
	va = m.Env.PyObject_GetAttr(m, dd, i7)
	a = m.M
	az = va
	goto ep
eq:
	vg = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[7])))
	if vh == 0 {
		goto bC
	}
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[1])))
	aj = Fn4427(m, vj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aj
	fs = 759
	ft = 0
	if aj == ft {
		w = fs
		x = ft
		goto a
	}
	vk = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[8])))
	vl = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(vl)+72))
	if jj == 0 {
		goto eA
	}
	vm = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, aj, ji)
	a = m.M
	aA = vm
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aA
	if aA == 0 {
		w = fs
		x = ft
		goto a
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jk {
		goto bD
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jl
	if jl != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	jm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jm {
		goto bE
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jn
	if jn != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	if q == aA {
		goto bC
	}
	de = 0
	vo = m.G44
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	Fn4477(m, vp, de, de, de)
	a = m.M
	w = fs
	x = de
	goto a
er:
	jg = m.Env.PyErr_Occurred(m)
	a = m.M
	if jg == 0 {
		goto bF
	}
	vd = m.G17
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	vf = m.Env.PyErr_GivenExceptionMatches(m, jg, ve)
	a = m.M
	if vf != 0 {
		goto eC
	}
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jh
	w = 754
	x = jh
	goto a
bF:
	fr = Fn4447(m, fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fr
	if fr != 0 {
		ea = fr
		goto et
	}
	w = 754
	x = 0
	goto a
eC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bF
bC:
	vq = m.G5
	if c != vq {
		goto eD
	}
	jo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = jo
	jp = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[0])))
	fu = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[1])))
	vs = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	cj = m.Env.X_PyDict_GetItem_KnownHash(m, vr, fu, vs)
	a = m.M
	if cj == jo {
		goto eE
	}
	jq = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jq {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = jq + 1
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cj
	dg = cj
eG:
	vC = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[8])))
	vD = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(vD)+72))
	if jC == 0 {
		goto eH
	}
	vE = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, dg, jB)
	a = m.M
	fy = vE
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fy
	fz = 761
	if fy == 0 {
		aU = fz
		goto e
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jD = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < jD {
		goto bG
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = jE
	if jE != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
bG:
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jF
	fB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	vG = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	vH = m.G28
	if vG != vH {
		dh = -2147483647
		ak = jF
		di = ax
		goto av
	}
	bD = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bD
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	jG = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jG {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = jG + 1
eJ:
	jH = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < jH {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = jH + 1
eK:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fC
	fE = 2
	fF = b + 64
	jI = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < jI {
		dh = fE
		ak = bD
		di = fF
		goto av
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = jJ
	if jJ != 0 {
		dh = fE
		ak = bD
		di = fF
		goto av
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
	dh = fE
	ak = bD
	di = fF
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	vI = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cl
	if cl == 0 {
		aU = fz
		goto e
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jK {
		jL = cl
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = jK + 1
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jL = vJ
eL:
	vK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fG = m.Env.PyObject_Vectorcall(m, vK, di, dh, jL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fG
	if ak == 0 {
		goto aw
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jM {
		goto aw
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jN
	if jN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jO = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < jO {
		goto bH
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = jP
	if jP != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jQ = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < jQ {
		goto bI
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = jR
	if jR != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
bI:
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jS
	if fG == jS {
		aU = fz
		goto e
	}
	t = fG
eM:
	jT = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[0])))
	fJ = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[1])))
	vM = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, vL, fJ, vM)
	a = m.M
	if cm == 0 {
		goto eN
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jU {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = jU + 1
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cm
	aB = cm
eP:
	vQ = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[9])))
	vR = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(vR)+72))
	if jY == 0 {
		goto eQ
	}
	vS = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, aB, jX)
	a = m.M
	fL = vS
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fL
	if fL == 0 {
		goto bJ
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jZ {
		goto bK
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = j0
	if j0 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	j1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < j1 {
		goto bL
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = j2
	if j2 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bL:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fM
	j3 = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[0])))
	fN = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[1])))
	vV = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, vU, fN, vV)
	a = m.M
	if co == fM {
		goto eS
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < j4 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = j4 + 1
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = co
	dj = co
eU:
	vZ = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[9])))
	v0 = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(v0)+72))
	if j8 == 0 {
		goto eV
	}
	v1 = m.T0[j8].(func(*base.Module, int32, int32) int32)(m, dj, j7)
	a = m.M
	N = v1
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = N
	cp = 766
	if N == 0 {
		goto m
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	j9 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < j9 {
		goto bM
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = ka
	if ka != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
bM:
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kb
	kc = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[0])))
	fR = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[1])))
	v4 = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, v3, fR, v4)
	a = m.M
	if cq == kb {
		goto eX
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kd {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = kd + 1
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cq
	dk = cq
eZ:
	v8 = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[10])))
	v9 = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(v9)+72))
	if kg == 0 {
		goto e0
	}
	wa = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, dk, kf)
	a = m.M
	Y = wa
e1:
	if Y == 0 {
		goto m
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kh = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < kh {
		goto bN
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = ki
	if ki != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
bN:
	kj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kj
	kk = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[0])))
	fV = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[1])))
	wd = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, wc, fV, wd)
	a = m.M
	if cr == kj {
		goto e2
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < kl {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = kl + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cr
	dl = cr
e4:
	wh = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[11])))
	wi = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(wi)+72))
	if kp == 0 {
		goto e5
	}
	wj = m.T0[kp].(func(*base.Module, int32, int32) int32)(m, dl, ko)
	a = m.M
	aC = wj
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aC
	if aC == 0 {
		goto bO
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kq = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < kq {
		goto bP
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = kr
	if kr != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
bP:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dm
	ks = Fn4441(m, Y, aC, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ks
	if ks == dm {
		aQ = cp
		aR = dm
		aS = Y
		goto d
	}
	kt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kt {
		goto bQ
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ku
	if ku != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bQ:
	kv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kv {
		goto bR
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kw
	if kw != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bR:
	wl = *(*int32)(unsafe.Add(a, uint32(N)+4))
	wm = m.G28
	if wl == wm {
		goto e7
	}
	kB = 0
	kC = N
	kD = da
	kE = -2147483646
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kB
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	wn = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wn
	wo = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = al
	if al == 0 {
		goto m
	}
	kF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kF {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = kF + 1
e9:
	wp = m.Env.PyObject_Vectorcall(m, kC, kD, kE, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = wp
	dp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dp == 0 {
		goto ax
	}
	kG = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < kG {
		goto ax
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = kH
	if kH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	fY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kI = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < kI {
		goto bS
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = kJ
	if kJ != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	kK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kK {
		goto bT
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kL
	if kL != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	kM = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < kM {
		goto bU
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = kN
	if kN != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
bU:
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kO
	f = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if f == kO {
		goto m
	}
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kP
	kQ = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[0])))
	f0 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[1])))
	wr = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, wq, f0, wr)
	a = m.M
	if cs == kP {
		goto fa
	}
	kR = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kR {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = kR + 1
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cs
	dq = cs
fc:
	wv = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[12])))
	ww = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(ww)+72))
	if kV == 0 {
		goto fd
	}
	wx = m.T0[kV].(func(*base.Module, int32, int32) int32)(m, dq, kU)
	a = m.M
	Z = wx
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Z
	kW = 768
	if Z == 0 {
		ht = kW
		goto ay
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	kX = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < kX {
		goto bV
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = kY
	if kY != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
bV:
	kZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kZ
	wz = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[13])))
	wA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(wA)+72))
	if k1 == kZ {
		goto ff
	}
	wB = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, Z, k0)
	a = m.M
	f3 = wB
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f3
	if f3 == 0 {
		ht = kW
		goto ay
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < k2 {
		goto bW
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = k3
	if k3 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(b)+156))
	k4 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < k4 {
		goto bX
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = k5
	if k5 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bX:
	k6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k6
	k7 = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[0])))
	f4 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[1])))
	wE = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, wD, f4, wE)
	a = m.M
	if ct == k6 {
		goto fh
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < k8 {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = k8 + 1
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	aD = ct
fj:
	wI = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[12])))
	wJ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(wJ)+72))
	if lb == 0 {
		goto fk
	}
	wK = m.T0[lb].(func(*base.Module, int32, int32) int32)(m, aD, la)
	a = m.M
	f6 = wK
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f6
	aE = 770
	if f6 != 0 {
		goto fm
	}
	C = 0
	D = aE
c:
	cJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	Ap = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn4405(m, Ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = G
	Aq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn4405(m, Aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	Fn4405(m, C)
	a = m.M
	Ar = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn4405(m, Ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = G
	As = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4405(m, As)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = G
	At = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn4405(m, At)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = G
	Au = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn4405(m, Au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	Fn4572(m, cJ, b+120, b+116, b+112)
	a = m.M
	Fn4424(m, cJ, b+132, b+128, b+124)
	a = m.M
	Av = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[1])))
	cK = Fn4427(m, Aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cK
	if cK == G {
		goto s
	}
	Ax = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[2])))
	Ay = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	oO = *(*int32)(unsafe.Add(a, uint32(Ay)+72))
	if oO == 0 {
		goto fn
	}
	Az = m.T0[oO].(func(*base.Module, int32, int32) int32)(m, cK, oN)
	a = m.M
	hm = Az
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hm
	if hm == 0 {
		goto s
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	oP = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < oP {
		goto bY
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = oQ
	if oQ != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
bY:
	oR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = oR
	d6 = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d6
	if d6 == oR {
		goto s
	}
	AB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(d6)+16)) = AB
	oS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < oS {
		ho = d6
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = oS + 1
	AC = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ho = AC
fp:
	*(*int32)(unsafe.Add(a, uint32(ho)+20)) = f
	oT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < oT {
		hp = ho
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = oT + 1
	AD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hp = AD
fq:
	*(*int32)(unsafe.Add(a, uint32(hp)+24)) = d
	oU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oU {
		hq = hp
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = oU + 1
	AE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hq = AE
fr:
	*(*int32)(unsafe.Add(a, uint32(hq)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	AF = Fn4439(m, l0, hq)
	a = m.M
	if AF == -1 {
		goto s
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b)+156))
	oV = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < oV {
		goto bZ
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = oW
	if oW != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
bZ:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hs
	AG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	AH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	AI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn4425(m, cJ, AG, AH, AI)
	a = m.M
	AJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	AK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	AL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn4468(m, cJ, AJ, AK, AL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hs
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hs
	oY = D
fs:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cL
	aO = oY
	aP = cL
h:
	d7 = 0
	i = d7
	p = aO
	h = dr
	j = d7
	k = d7
	l = d7
	n = f
	o = t
	r = aP
	goto b
eA:
	vn = m.Env.PyObject_GetAttr(m, aj, ji)
	a = m.M
	aA = vn
	goto eB
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	jt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jt {
		ju = c
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jt + 1
	vw = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ju = vw
ft:
	vx = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ju
	vy = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ck
	if ck == 0 {
		goto fu
	}
	jv = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jv {
		jw = ck
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = jv + 1
	vz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jw = vz
fv:
	vA = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[15])))
	fw = m.Env.PyObject_VectorcallMethod(m, vB, b+64, int32(-2147483647), jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fw
	df = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if df == 0 {
		goto az
	}
	jx = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < jx {
		goto az
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = jy
	if jy != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jz = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < jz {
		goto b0
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = jA
	if jA != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if fw != 0 {
		t = fw
		goto eM
	}
fu:
	w = 763
	x = 0
	goto a
eE:
	jr = m.Env.PyErr_Occurred(m)
	a = m.M
	if jr == 0 {
		goto b1
	}
	vt = m.G17
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	vv = m.Env.PyErr_GivenExceptionMatches(m, jr, vu)
	a = m.M
	if vv != 0 {
		goto fw
	}
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = js
	w = 761
	x = js
	goto a
b1:
	fv = Fn4447(m, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fv
	if fv != 0 {
		dg = fv
		goto eG
	}
	w = 761
	x = 0
	goto a
fw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b1
eH:
	vF = m.Env.PyObject_GetAttr(m, dg, jB)
	a = m.M
	fy = vF
	goto eI
b2:
	cM = 0
	i = cM
	p = o2
	h = q
	j = cM
	k = cM
	l = cM
	n = cM
	o = t
	r = o3
	goto b
bJ:
	o2 = 765
	o3 = 0
	goto b2
eN:
	jV = m.Env.PyErr_Occurred(m)
	a = m.M
	if jV == 0 {
		goto b3
	}
	vN = m.G17
	vO = *(*int32)(unsafe.Add(a, uint32(vN)))
	vP = m.Env.PyErr_GivenExceptionMatches(m, jV, vO)
	a = m.M
	if vP != 0 {
		goto fx
	}
	jW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jW
	o2 = 765
	o3 = jW
	goto b2
b3:
	fK = Fn4447(m, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fK
	if fK == 0 {
		goto bJ
	}
	aB = fK
	goto eP
fx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b3
eQ:
	vT = m.Env.PyObject_GetAttr(m, aB, jX)
	a = m.M
	fL = vT
	goto eR
d:
	d9 = 0
	i = d9
	p = aQ
	h = cn
	j = aR
	k = d9
	l = d9
	n = d9
	o = t
	r = aS
	goto b
eS:
	j5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j5 == 0 {
		goto b4
	}
	vW = m.G17
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	vY = m.Env.PyErr_GivenExceptionMatches(m, j5, vX)
	a = m.M
	if vY != 0 {
		goto fy
	}
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fO
	aQ = 766
	aR = fO
	aS = fO
	goto d
b4:
	fP = Fn4447(m, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fP
	if fP != 0 {
		dj = fP
		goto eU
	}
	j6 = 0
	aQ = 766
	aR = j6
	aS = j6
	goto d
fy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b4
eV:
	v2 = m.Env.PyObject_GetAttr(m, dj, j7)
	a = m.M
	N = v2
	goto eW
m:
	o1 = 0
	aQ = cp
	aR = o1
	aS = o1
	goto d
eX:
	ke = m.Env.PyErr_Occurred(m)
	a = m.M
	if ke == 0 {
		goto b5
	}
	v5 = m.G17
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	v7 = m.Env.PyErr_GivenExceptionMatches(m, ke, v6)
	a = m.M
	if v7 != 0 {
		goto fz
	}
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fS
	aQ = cp
	aR = fS
	aS = fS
	goto d
b5:
	fT = Fn4447(m, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fT
	if fT == 0 {
		goto m
	}
	dk = fT
	goto eZ
fz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b5
e0:
	wb = m.Env.PyObject_GetAttr(m, dk, kf)
	a = m.M
	Y = wb
	goto e1
bO:
	aQ = cp
	aR = 0
	aS = Y
	goto d
e2:
	km = m.Env.PyErr_Occurred(m)
	a = m.M
	if km == 0 {
		goto b6
	}
	we = m.G17
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	wg = m.Env.PyErr_GivenExceptionMatches(m, km, wf)
	a = m.M
	if wg != 0 {
		goto fA
	}
	kn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kn
	aQ = cp
	aR = kn
	aS = Y
	goto d
b6:
	fW = Fn4447(m, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fW
	if fW == 0 {
		goto bO
	}
	dl = fW
	goto e4
fA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b6
e5:
	wk = m.Env.PyObject_GetAttr(m, dl, ko)
	a = m.M
	aC = wk
	goto e6
e7:
	dn = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(N)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < kx {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = kx + 1
fB:
	ky = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ky {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = ky + 1
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = do
	kz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kz {
		goto b7
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kA
	if kA != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
b7:
	kB = dn
	kC = do
	kD = b + 64
	kE = 3
	goto e8
b8:
	d8 = 0
	i = d8
	p = oZ
	h = cn
	j = d8
	k = d8
	l = d8
	n = f
	o = t
	r = o0
	goto b
ay:
	oZ = ht
	o0 = 0
	goto b8
fa:
	kS = m.Env.PyErr_Occurred(m)
	a = m.M
	if kS == 0 {
		goto b9
	}
	ws = m.G17
	wt = *(*int32)(unsafe.Add(a, uint32(ws)))
	wu = m.Env.PyErr_GivenExceptionMatches(m, kS, wt)
	a = m.M
	if wu != 0 {
		goto fD
	}
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kT
	oZ = 768
	o0 = kT
	goto b8
b9:
	f1 = Fn4447(m, f0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f1
	if f1 != 0 {
		dq = f1
		goto fc
	}
	ht = 768
	goto ay
fD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b9
fd:
	wy = m.Env.PyObject_GetAttr(m, dq, kU)
	a = m.M
	Z = wy
	goto fe
ff:
	wC = m.Env.PyObject_GetAttr(m, Z, k0)
	a = m.M
	f3 = wC
	goto fg
fE:
	xb = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[1])))
	cw = Fn4427(m, xc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cw
	dA = 773
	if cw == 0 {
		C = dx
		D = dA
		goto c
	}
	xd = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[5])))
	xe = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(xe)+72))
	if lP == 0 {
		goto fF
	}
	xf = m.T0[lP].(func(*base.Module, int32, int32) int32)(m, cw, lO)
	a = m.M
	gh = xf
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gh
	if gh == 0 {
		C = dx
		D = dA
		goto c
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lQ = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < lQ {
		goto ca
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = lR
	if lR != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
ca:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gj
	dB = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dB
	if dB == gj {
		C = gj
		D = dA
		goto c
	}
	xh = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(dB)+16)) = xh
	lS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lS {
		gk = dB
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = lS + 1
	xi = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gk = xi
fH:
	*(*int32)(unsafe.Add(a, uint32(gk)+20)) = g
	lT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lT {
		gl = gk
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = lT + 1
	xj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gl = xj
fI:
	*(*int32)(unsafe.Add(a, uint32(gl)+24)) = d
	lU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lU {
		gm = gl
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lU + 1
	xk = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gm = xk
fJ:
	*(*int32)(unsafe.Add(a, uint32(gm)+28)) = c
	lV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lV
	xl = Fn4439(m, l0, gm)
	a = m.M
	if xl == -1 {
		C = lV
		D = dA
		goto c
	}
	gn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lW = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < lW {
		goto cb
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = lX
	if lX != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
cb:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dC
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[1])))
	cx = Fn4427(m, xn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cx
	dD = 775
	if cx == dC {
		aO = dD
		aP = dC
		goto h
	}
	xo = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[2])))
	xp = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(xp)+72))
	if lZ == 0 {
		goto fK
	}
	xq = m.T0[lZ].(func(*base.Module, int32, int32) int32)(m, cx, lY)
	a = m.M
	gp = xq
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gp
	if gp == 0 {
		aO = dD
		aP = dC
		goto h
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	l2 = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < l2 {
		goto cc
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = l3
	if l3 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
cc:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gr
	dE = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dE
	if dE == gr {
		aO = dD
		aP = gr
		goto h
	}
	xs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(dE)+16)) = xs
	l4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l4 {
		gs = dE
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l4 + 1
	xt = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gs = xt
fM:
	*(*int32)(unsafe.Add(a, uint32(gs)+20)) = f
	l5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l5 {
		gt = gs
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l5 + 1
	xu = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gt = xu
fN:
	*(*int32)(unsafe.Add(a, uint32(gt)+24)) = d
	l6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l6 {
		gu = gt
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l6 + 1
	xv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gu = xv
fO:
	*(*int32)(unsafe.Add(a, uint32(gu)+28)) = c
	l7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l7
	xw = Fn4439(m, l0, gu)
	a = m.M
	if xw == -1 {
		aO = dD
		aP = l7
		goto h
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	l8 = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < l8 {
		goto cd
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = l9
	if l9 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
cd:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dF
	xx = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[1])))
	cy = Fn4427(m, xy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cy
	ma = 777
	if cy == dF {
		aO = ma
		aP = dF
		goto h
	}
	xz = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[16])))
	xA = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	mc = *(*int32)(unsafe.Add(a, uint32(xA)+72))
	if mc == 0 {
		goto fP
	}
	xB = m.T0[mc].(func(*base.Module, int32, int32) int32)(m, cy, mb)
	a = m.M
	gw = xB
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gw
	if gw == 0 {
		aO = ma
		aP = dF
		goto h
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	md = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < md {
		goto ce
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = me
	if me != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
ce:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gy
	P = *(*int32)(unsafe.Add(a, uint32(b)+148))
	mf = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < mf {
		goto cf
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = mg
	if mg != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
cf:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gz
	xD = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[1])))
	am = Fn4427(m, xE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = am
	gA = 778
	if am == gz {
		cI = gy
		goto n
	}
	xF = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[16])))
	xG = *(*int32)(unsafe.Add(a, uint32(am)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(xG)+72))
	if mi == 0 {
		goto fR
	}
	xH = m.T0[mi].(func(*base.Module, int32, int32) int32)(m, am, mh)
	a = m.M
	Q = xH
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Q
	if Q == 0 {
		cI = gy
		goto n
	}
	mj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < mj {
		goto cg
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = mk
	if mk != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	xJ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	xK = m.G28
	if xJ == xK {
		goto fT
	}
	dG = Q
	dH = -2147483647
	dI = ax
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	xL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xL
	mp = 0
	xM = Fn4448(m, dG, dI, dH, mp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = xM
	xN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn4405(m, xN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mp
	gE = *(*int32)(unsafe.Add(a, uint32(b)+152))
	mq = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < mq {
		goto ch
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = mr
	if mr != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
ch:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dJ
	ms = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ms == dJ {
		cI = dJ
		goto n
	}
	xO = m.G1
	xP = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[17])))
	F = Fn4590(m, ms, xP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	if F == 0 {
		cI = dJ
		goto n
	}
	mt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mt
	xQ = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(b)+148))
	xS = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[18])))
	ab = Fn4590(m, xR, xS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	if ab == mt {
		goto ci
	}
	xT = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	xU = m.G28
	if xT == xU {
		goto fU
	}
	cz = ab
	my = ax
	mz = -2147483648
fV:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gG
	xV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xV
	I = Fn4448(m, cz, my, mz, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = I
	xW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn4405(m, xW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gG
	mA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < mA {
		goto cj
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = mB
	if mB != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cj:
	mC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = mC
	if I == mC {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	mD = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < mD {
		goto ck
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = mE
	if mE != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	dL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4421(m, dL, b+116, b+120, b+124)
	a = m.M
	v = m.Env.PySequence_List(m, I)
	a = m.M
	if v != 0 {
		goto fW
	}
	xX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn4405(m, xX)
	a = m.M
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	xY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn4405(m, xY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ac
	Fn4405(m, ac)
	a = m.M
	Fn4405(m, ac)
	a = m.M
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4405(m, xZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	x0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn4405(m, x0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ac
	Fn4405(m, ac)
	a = m.M
	mF = m.G1
	Fn4423(m, mF+34921, 779, mF+2220)
	a = m.M
	Fn4424(m, dL, b+140, b+148, b+152)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gI
	x1 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x1
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gJ
	gK = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gK
	if gK == ac {
		goto aB
	}
	R = Fn4440(m, F, gK, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	mG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mG {
		goto cl
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = mH
	if mH != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mI = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < mI {
		goto cm
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = mJ
	if mJ != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
cm:
	mK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mK
	if R == mK {
		goto aB
	}
	x2 = m.G23
	if R == x2 {
		goto cn
	}
	x3 = m.G24
	if R == x3 {
		goto cn
	}
	x4 = m.G5
	if R != x4 {
		goto fX
	}
cn:
	x5 = m.G23
	gM = base.B2i32(R == x5)
fY:
	mL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < mL {
		goto co
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = mM
	if mM != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
co:
	mN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = mN
	if gM < mN {
		goto aB
	}
	if gM != 0 {
		goto fZ
	}
	x7 = m.Env.PyThreadState_Get(m)
	a = m.M
	x8 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4468(m, x7, gI, x8, gJ)
	a = m.M
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gN
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gN
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gN
aB:
	x9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ya = *(*int32)(unsafe.Add(a, uint32(b)+120))
	yb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn4425(m, dL, x9, ya, yb)
	a = m.M
	oL = gA
	oM = ac
f0:
	hl = 0
	i = hl
	p = oL
	h = P
	j = hl
	k = hl
	l = I
	n = f
	o = t
	r = oM
	goto b
t:
	lN = 0
	*(*int32)(unsafe.Add(a, uint32(dz))) = lN
	C = lN
	D = dy
	goto c
fh:
	k9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k9 == 0 {
		goto cp
	}
	wF = m.G17
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	wH = m.Env.PyErr_GivenExceptionMatches(m, k9, wG)
	a = m.M
	if wH != 0 {
		goto f1
	}
	dy = 770
	dz = b + 140
	goto t
cp:
	f5 = Fn4447(m, f4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f5
	if f5 != 0 {
		aD = f5
		goto fj
	}
	C = 0
	D = 770
	goto c
f1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cp
fk:
	wL = m.Env.PyObject_GetAttr(m, aD, la)
	a = m.M
	f6 = wL
	goto fl
fm:
	lc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lc {
		goto cq
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ld
	if ld != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f7
	le = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < le {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = le + 1
f2:
	lf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lf
	lg = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[0])))
	f8 = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[1])))
	wN = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, wM, f8, wN)
	a = m.M
	if cu == lf {
		goto f3
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lh {
		aa = cu
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = lh + 1
	aa = cu
cr:
	wR = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[19])))
	wS = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(wS)+72))
	if ll == 0 {
		goto f4
	}
	wT = m.T0[ll].(func(*base.Module, int32, int32) int32)(m, aa, lk)
	a = m.M
	O = wT
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = O
	if O == 0 {
		C = aa
		D = aE
		goto c
	}
	lm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lm {
		goto cs
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ln
	if ln != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cs:
	wV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	wW = m.G28
	if wV == wW {
		goto f6
	}
	ds = 0
	dt = -2147483647
	aF = O
	du = ax
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ds
	ls = 0
	bG = Fn4448(m, aF, du, dt, ls)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bG
	dv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dv == ls {
		goto aD
	}
	lt = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < lt {
		goto aD
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = lu
	if lu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
aD:
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lw {
		goto ct
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lx
	if lx != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ct:
	ly = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ly
	if bG == ly {
		C = lv
		D = aE
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	lz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lz
	wX = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	lA = 0
	wZ = m.Env.PyObject_VectorcallMethod(m, wY, b+64, int32(-2147483645), lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = wZ
	Fn4405(m, lz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < lB {
		goto cu
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = lC
	if lC != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	lD = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < lD {
		goto cv
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = lE
	if lE != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
cv:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gc
	aG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aG == gc {
		C = gc
		D = aE
		goto c
	}
	w0 = m.G23
	if aG == w0 {
		goto cw
	}
	w1 = m.G24
	if aG == w1 {
		goto cw
	}
	w2 = m.G5
	if aG != w2 {
		goto f7
	}
cw:
	w3 = m.G23
	dw = aG
	lH = base.B2i32(aG != w3)
f8:
	lI = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lI {
		goto cx
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = lJ
	if lJ != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
cx:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dx
	if lH == dx {
		goto fE
	}
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cv
	w5 = m.G1
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w6
	w7 = m.G55
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	w9 = Fn4448(m, w8, b+68, -2147483647, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = w9
	xa = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4405(m, xa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cv
	lK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if lK != 0 {
		goto f9
	}
	C = cv
	D = 772
	goto c
f3:
	li = m.Env.PyErr_Occurred(m)
	a = m.M
	if li == 0 {
		goto cy
	}
	wO = m.G17
	wP = *(*int32)(unsafe.Add(a, uint32(wO)))
	wQ = m.Env.PyErr_GivenExceptionMatches(m, li, wP)
	a = m.M
	if wQ != 0 {
		goto ga
	}
	C = 0
	D = aE
	goto c
cy:
	lj = Fn4447(m, f8)
	a = m.M
	if lj != 0 {
		aa = lj
		goto cr
	}
	C = 0
	D = aE
	goto c
ga:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cy
f4:
	wU = m.Env.PyObject_GetAttr(m, aa, lk)
	a = m.M
	O = wU
	goto f5
f6:
	bE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(O)+8))
	lo = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < lo {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = lo + 1
gb:
	lp = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < lp {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = lp + 1
gc:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bF
	f9 = 2
	ga = b + 64
	lq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lq {
		ds = bE
		dt = f9
		aF = bF
		du = ga
		goto aC
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lr
	if lr != 0 {
		ds = bE
		dt = f9
		aF = bF
		du = ga
		goto aC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	ds = bE
	dt = f9
	aF = bF
	du = ga
	goto aC
f7:
	lF = 0
	lG = m.Env.PyObject_IsTrue(m, aG)
	a = m.M
	if lG < lF {
		C = lF
		D = aE
		goto c
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dw = w4
	lH = base.B2i32(lG == 0)
	goto f8
f9:
	gd = 0
	Fn4477(m, lK, gd, gd, gd)
	a = m.M
	ge = 772
	gf = b + 156
	gg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lL = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < lL {
		dy = ge
		dz = gf
		goto t
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = lM
	if lM != 0 {
		dy = ge
		dz = gf
		goto t
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
	dy = ge
	dz = gf
	goto t
fF:
	xg = m.Env.PyObject_GetAttr(m, cw, lO)
	a = m.M
	gh = xg
	goto fG
fK:
	xr = m.Env.PyObject_GetAttr(m, cx, lY)
	a = m.M
	gp = xr
	goto fL
fP:
	xC = m.Env.PyObject_GetAttr(m, cy, mb)
	a = m.M
	gw = xC
	goto fQ
n:
	d5 = 0
	i = d5
	p = gA
	h = P
	j = d5
	k = d5
	l = d5
	n = f
	o = t
	r = cI
	goto b
fR:
	xI = m.Env.PyObject_GetAttr(m, am, mh)
	a = m.M
	Q = xI
	goto fS
fT:
	gB = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gB
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ml = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < ml {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = ml + 1
gd:
	mm = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < mm {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = mm + 1
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bH
	gC = 2
	gD = b + 64
	mn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mn {
		dG = bH
		dH = gC
		dI = gD
		goto aA
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = mo
	if mo != 0 {
		dG = bH
		dH = gC
		dI = gD
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	dG = bH
	dH = gC
	dI = gD
	goto aA
ci:
	oI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < oI {
		goto cz
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = oJ
	if oJ != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cz:
	oK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = oK
	cI = oK
	goto n
fU:
	gF = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gF
	dK = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	mu = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < mu {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(gF))) = mu + 1
gf:
	mv = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < mv {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = mv + 1
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dK
	mw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mw {
		goto cA
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = mx
	if mx != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cA:
	cz = dK
	my = b + 64
	mz = 1
	goto fV
fZ:
	Fn4405(m, gI)
	a = m.M
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d4
	Ai = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4405(m, Ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d4
	Fn4405(m, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d4
	Aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Ak = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Al = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn4425(m, dL, Aj, Ak, Al)
	a = m.M
	oH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = oH + 20016
	Am = m.G43
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	Ao = m.Env.PyErr_Format(m, An, oH+7274, b)
	a = m.M
	oL = 780
	oM = d4
	goto f0
fW:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cA
	yc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn4405(m, yc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cA
	yd = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn4405(m, yd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cA
	ye = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn4405(m, ye)
	a = m.M
	yf = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[22])))
	cB = Fn4440(m, F, yg, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cB
	mO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mO {
		goto cB
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = mP
	if mP != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if cB != 0 {
		goto gh
	}
	mQ = 0
	i = mQ
	p = gA
	h = P
	j = mQ
	k = v
	l = I
	n = f
	o = t
	r = cA
	goto b
fX:
	x6 = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	gM = x6
	goto fY
gh:
	mR = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < mR {
		goto cC
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = mS
	if mS != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cC:
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mT
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	gO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gO {
		mV = gO
		goto gi
	}
	mU = gO + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = mU
	mV = mU
gi:
	yh = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if yh < 1 {
		oE = 0
		hj = mV
		oF = mT
		hk = v
		goto cD
	}
	dM = 0
	mW = dM
	bI = dM
	mX = v
	gP = dM
	mY = dM
gj:
	yi = *(*int32)(unsafe.Add(a, uint32(mX)+12))
	e = *(*int32)(unsafe.Add(a, uint32(yi+gP)))
	mZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mZ {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = mZ + 1
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	Fn4405(m, mW)
	a = m.M
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dN
	yj = m.G1
	yk = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[1])))
	cC = Fn4427(m, yk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cC
	dO = 781
	if cC != 0 {
		goto gl
	}
	i = e
	p = dO
	h = P
	j = bI
	k = v
	l = I
	n = f
	o = t
	r = dN
	goto b
gm:
	Af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Ag = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn4425(m, ae, Af, Ag, Ah)
	a = m.M
	i = e
	p = aI
	h = P
	j = ad
	k = v
	l = I
	n = f
	o = t
	r = dQ
	goto b
cD:
	if 1073741823 < hj {
		goto cE
	}
	oG = hj + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = oG
	if oG != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	Fn4405(m, A)
	a = m.M
	Fn4405(m, ce)
	a = m.M
	Fn4405(m, B)
	a = m.M
	bX = oE
	bY = P
	bZ = oF
	b0 = v
	b1 = I
	b2 = f
	b3 = t
	goto l
gn:
	Ae = *(*int32)(unsafe.Add(a, uint32(d3)))
	oE = e
	hj = Ae
	oF = ad
	hk = d3
	goto cD
gl:
	yl = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[12])))
	ym = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	m1 = *(*int32)(unsafe.Add(a, uint32(ym)+72))
	if m1 == 0 {
		goto gp
	}
	yn = m.T0[m1].(func(*base.Module, int32, int32) int32)(m, cC, m0)
	a = m.M
	K = yn
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	if K != 0 {
		goto gr
	}
	i = e
	p = dO
	h = P
	j = bI
	k = v
	l = I
	n = f
	o = t
	r = dN
	goto b
gp:
	yo = m.Env.PyObject_GetAttr(m, cC, m0)
	a = m.M
	K = yo
	goto gq
gr:
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	m2 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < m2 {
		goto cF
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = m3
	if m3 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	m4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < m4 {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = m4 + 1
gs:
	yp = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[4])))
	yq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m6 = *(*int32)(unsafe.Add(a, uint32(yq)+72))
	if m6 == 0 {
		goto gt
	}
	yr = m.T0[m6].(func(*base.Module, int32, int32) int32)(m, e, m5)
	a = m.M
	dP = yr
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dP
	if dP != 0 {
		goto gv
	}
	i = e
	p = dO
	h = P
	j = bI
	k = v
	l = I
	n = f
	o = t
	r = dN
	goto b
gt:
	ys = m.Env.PyObject_GetAttr(m, e, m5)
	a = m.M
	dP = ys
	goto gu
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	yt = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[23])))
	m7 = 0
	yv = m.Env.PyObject_VectorcallMethod(m, yu, b+64, int32(-2147483645), m7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = yv
	Fn4405(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = m7
	gR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	m8 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < m8 {
		goto cG
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = m9
	if m9 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	na = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < na {
		goto cH
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = nb
	if nb != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cH:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dQ
	ad = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ad == 0 {
		i = e
		p = dO
		h = P
		j = bI
		k = v
		l = I
		n = f
		o = t
		r = dQ
		goto b
	}
	Fn4405(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4421(m, ae, b+112, b+124, b+120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	nc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nc {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = nc + 1
gw:
	yw = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	yx = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cD
	if cD == 0 {
		ni = e
		goto gx
	}
	nd = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < nd {
		ne = cD
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = nd + 1
	yy = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ne = yy
gy:
	yz = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[24])))
	yB = m.Env.PyObject_VectorcallMethod(m, yA, b+64, int32(-2147483647), ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = yB
	Fn4405(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	nf = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < nf {
		goto cI
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = ng
	if ng != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
cI:
	nh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nh
	aH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aH != 0 {
		goto gz
	}
	ni = nh
gx:
	aI = 783
	bJ = ni
o:
	yT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn4405(m, yT)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aJ
	Fn4405(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	Fn4405(m, aJ)
	a = m.M
	yU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4405(m, yU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ
	yV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn4405(m, yV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	yW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn4405(m, yW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	yX = m.G63
	yY = *(*int32)(unsafe.Add(a, uint32(yX)))
	yZ = Fn4422(m, ae, yY)
	a = m.M
	if yZ == aJ {
		goto gA
	}
	nv = m.G1
	Fn4423(m, nv+34921, aI, nv+2220)
	a = m.M
	Fn4424(m, ae, b+148, b+156, b+136)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	nw = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < nw {
		goto cJ
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = nx
	if nx != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ny = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < ny {
		goto cK
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = nz
	if nz != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	y0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn4405(m, y0)
	a = m.M
	dU = b + 136
aE:
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	y1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	y2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	y3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn4425(m, ae, y1, y2, y3)
	a = m.M
aF:
	oD = mY + 1
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Ad = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	if oD < Ad {
		mW = e
		bI = ad
		mX = d3
		gP = gP + 4
		mY = oD
		goto gj
	}
	goto gn
cL:
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4421(m, an, b+120, b+124, b+112)
	a = m.M
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nF
	zd = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[1])))
	cF = Fn4427(m, ze)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cF
	if cF == nF {
		goto p
	}
	zf = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[25])))
	zg = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(zg)+72))
	if nH == 0 {
		goto gB
	}
	zh = m.T0[nH].(func(*base.Module, int32, int32) int32)(m, cF, nG)
	a = m.M
	S = zh
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	if S == 0 {
		goto p
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	nI = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < nI {
		goto cM
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = nJ
	if nJ != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
cM:
	nK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = nK
	zj = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[4])))
	zk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(zk)+72))
	if nM == nK {
		goto gD
	}
	zl = m.T0[nM].(func(*base.Module, int32, int32) int32)(m, e, nL)
	a = m.M
	g6 = zl
gE:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g6
	if g6 == 0 {
		goto p
	}
	zn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	zo = m.G28
	if zn == zo {
		goto gF
	}
	aK = S
	dW = -2147483647
	dX = ax
aG:
	zp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zp
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	zq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = zq
	zr = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cG
	if cG == 0 {
		goto p
	}
	nR = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < nR {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = nR + 1
gG:
	nS = m.Env.PyObject_Vectorcall(m, aK, dX, dW, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = nS
	zs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn4405(m, zs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ha = *(*int32)(unsafe.Add(a, uint32(b)+148))
	nT = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < nT {
		goto cN
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = nU
	if nU != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	hb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	nV = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < nV {
		goto cO
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = nW
	if nW != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	nX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < nX {
		goto cP
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = nY
	if nY != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cP:
	nZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = nZ
	if nS == nZ {
		goto p
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	n0 = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < n0 {
		goto cQ
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = n1
	if n1 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
cQ:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dY
	zt = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn4405(m, zt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dY
	zu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn4405(m, zu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dY
	zv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn4405(m, zv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dY
	goto aF
gH:
	za = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn4405(m, za)
	a = m.M
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g4
	zb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn4405(m, zb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g4
	zc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn4405(m, zc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g4
	goto cL
gA:
	y4 = m.G55
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)))
	y6 = Fn4422(m, ae, y5)
	a = m.M
	if y6 == 0 {
		goto gm
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	nC = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+88)) = nC
	if dV == nC {
		goto aH
	}
	nD = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < nD {
		goto aH
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = nE
	if nE != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
aH:
	y7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	y8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn4425(m, ae, y7, y8, y9)
	a = m.M
	goto cL
gI:
	g2 = b + 148
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	nA = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < nA {
		dU = g2
		goto aE
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = nB
	if nB != 0 {
		dU = g2
		goto aE
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
	dU = g2
	goto aE
gz:
	yC = m.G23
	if aH == yC {
		goto cR
	}
	yD = m.G24
	if aH == yD {
		goto cR
	}
	yE = m.G5
	if aH != yE {
		goto gJ
	}
cR:
	yF = m.G23
	dR = aH
	nl = base.B2i32(aH != yF)
gK:
	nm = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < nm {
		goto cS
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = nn
	if nn != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if nl != 0 {
		goto gH
	}
	yH = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[1])))
	cE = Fn4427(m, yI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cE
	dS = 785
	gT = 0
	if cE == gT {
		aI = dS
		bJ = gT
		goto o
	}
	yJ = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[8])))
	yK = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	np = *(*int32)(unsafe.Add(a, uint32(yK)+72))
	if np == 0 {
		goto gL
	}
	yL = m.T0[np].(func(*base.Module, int32, int32) int32)(m, cE, no)
	a = m.M
	gU = yL
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gU
	if gU == 0 {
		aI = dS
		bJ = gT
		goto o
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	nq = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < nq {
		goto cT
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = nr
	if nr != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
cT:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gW
	dT = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dT
	if dT == gW {
		aI = dS
		bJ = gW
		goto o
	}
	yN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(dT)+16)) = yN
	ns = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ns {
		gX = dT
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ns + 1
	yO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	gX = yO
gN:
	*(*int32)(unsafe.Add(a, uint32(gX)+20)) = f
	nt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < nt {
		gY = gX
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = nt + 1
	yP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	gY = yP
gO:
	*(*int32)(unsafe.Add(a, uint32(gY)+24)) = ad
	nu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nu {
		gZ = gY
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = nu + 1
	yQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	gZ = yQ
gP:
	*(*int32)(unsafe.Add(a, uint32(gZ)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	yR = Fn4439(m, l0, gZ)
	a = m.M
	if yR != -1 {
		goto gI
	}
	yS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aI = dS
	bJ = yS
	goto o
gJ:
	nj = 0
	nk = m.Env.PyObject_IsTrue(m, aH)
	a = m.M
	if !(nj <= nk) {
		aI = 783
		bJ = nj
		goto o
	}
	yG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	dR = yG
	nl = base.B2i32(nk == 0)
	goto gK
gL:
	yM = m.Env.PyObject_GetAttr(m, cE, no)
	a = m.M
	gU = yM
	goto gM
p:
	zw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn4405(m, zw)
	a = m.M
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aL
	zx = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn4405(m, zx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aL
	Fn4405(m, aL)
	a = m.M
	zy = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4405(m, zy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aL
	zz = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn4405(m, zz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aL
	zA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn4405(m, zA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aL
	zB = m.G63
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	zD = Fn4422(m, an, zC)
	a = m.M
	if zD == aL {
		goto gQ
	}
	n2 = m.G1
	Fn4423(m, n2+34921, 792, n2+2220)
	a = m.M
	Fn4424(m, an, b+136, b+140, b+144)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	n3 = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < n3 {
		goto cU
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = n4
	if n4 != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(b)+140))
	n5 = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < n5 {
		goto cV
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = n6
	if n6 != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
cV:
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n7
	zE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn4405(m, zE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n7
	zF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	zG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	zH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn4425(m, an, zF, zG, zH)
	a = m.M
	goto aF
gB:
	zi = m.Env.PyObject_GetAttr(m, cF, nG)
	a = m.M
	S = zi
	goto gC
gD:
	zm = m.Env.PyObject_GetAttr(m, e, nL)
	a = m.M
	g6 = zm
	goto gE
gF:
	g7 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g7
	bK = *(*int32)(unsafe.Add(a, uint32(S)+8))
	nN = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < nN {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(g7))) = nN + 1
gR:
	nO = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < nO {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = nO + 1
gS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bK
	g8 = 2
	g9 = b + 64
	nP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < nP {
		aK = bK
		dW = g8
		dX = g9
		goto aG
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = nQ
	if nQ != 0 {
		aK = bK
		dW = g8
		dX = g9
		goto aG
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	aK = bK
	dW = g8
	dX = g9
	goto aG
gQ:
	zI = m.G55
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	zK = Fn4422(m, an, zJ)
	a = m.M
	if zK != 0 {
		goto gT
	}
	oy = 792
gU:
	z5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	z6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	z7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn4425(m, an, z5, z6, z7)
	a = m.M
	i = e
	p = oy
	h = P
	j = ad
	k = v
	l = I
	n = f
	o = t
	r = dQ
	goto b
gV:
	oz = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < oz {
		goto cW
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = oA
	if oA != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	oB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < oB {
		goto cX
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = oC
	if oC != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cX:
	z8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn4405(m, z8)
	a = m.M
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hi
	Fn4405(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hi
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn4405(m, z9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hi
	Aa = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn4425(m, an, Aa, Ab, Ac)
	a = m.M
	goto aF
gT:
	n8 = m.G1
	Fn4423(m, n8+34921, 792, n8+2220)
	a = m.M
	Fn4424(m, an, b+144, b+140, b+136)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+140))
	n9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < n9 {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = n9 + 1
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	oa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < oa {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = oa + 1
gX:
	zL = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[1])))
	ao = Fn4427(m, zM)
	a = m.M
	if ao != 0 {
		goto gY
	}
	oq = l1
gZ:
	or = 0
	os = oq
g0:
	ot = 0
	ou = or
	ov = os
g1:
	d2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	zX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn4405(m, zX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	Fn4405(m, ov)
	a = m.M
	Fn4405(m, ot)
	a = m.M
	Fn4405(m, ou)
	a = m.M
	zY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4405(m, zY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	Fn4572(m, d2, b+108, b+104, b+100)
	a = m.M
	Fn4424(m, d2, b+116, b+128, b+132)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ow {
		goto cY
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ox
	if ox != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cY:
	zZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	z0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn4425(m, d2, zZ, z0, z1)
	a = m.M
	z2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	z3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	z4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn4468(m, d2, z2, z3, z4)
	a = m.M
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bL
	oy = 796
	goto gU
gY:
	zN = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[25])))
	zO = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	oc = *(*int32)(unsafe.Add(a, uint32(zO)+72))
	if oc == 0 {
		goto g2
	}
	zP = m.T0[oc].(func(*base.Module, int32, int32) int32)(m, ao, ob)
	a = m.M
	aM = zP
g3:
	if aM != 0 {
		goto g4
	}
	ot = ao
	ou = 0
	ov = l1
	goto g1
g2:
	zQ = m.Env.PyObject_GetAttr(m, ao, ob)
	a = m.M
	aM = zQ
	goto g3
g4:
	od = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < od {
		goto cZ
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = oe
	if oe != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cZ:
	zR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	zS = m.G28
	if zR != zS {
		ap = l1
		dZ = -2147483645
		d0 = da
		goto aI
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hf
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	of = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < of {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(hf))) = of + 1
g5:
	og = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < og {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = og + 1
g6:
	hg = 4
	hh = b + 64
	oh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < oh {
		ap = cH
		dZ = hg
		d0 = hh
		goto aI
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = oi
	if oi != 0 {
		ap = cH
		dZ = hg
		d0 = hh
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	ap = cH
	dZ = hg
	d0 = hh
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	zT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zT
	zU = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[26])))
	if aN == 0 {
		or = aM
		os = ap
		goto g0
	}
	oj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < oj {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = oj + 1
g7:
	zV = m.Env.PyObject_Vectorcall(m, ap, d0, dZ, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = zV
	zW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn4405(m, zW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ok = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ok {
		goto c0
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ol
	if ol != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
c0:
	om = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < om {
		goto c1
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = on
	if on != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
c1:
	oo = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < oo {
		goto c2
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = op
	if op != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
c2:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if d1 != 0 {
		goto gV
	}
	oq = 0
	goto gZ
s:
	AM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	AN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	AO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn4425(m, cJ, AM, AN, AO)
	a = m.M
	AP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn4405(m, AP)
	a = m.M
	oX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = oX
	AQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn4405(m, AQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = oX
	AR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn4405(m, AR)
	a = m.M
	oY = 775
	goto fs
fn:
	AA = m.Env.PyObject_GetAttr(m, cK, oN)
	a = m.M
	hm = AA
	goto fo
eu:
	AV = m.Env.PyObject_GetAttr(m, ea, o4)
	a = m.M
	U = AV
	goto ev
ew:
	hw = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hw
	bM = *(*int32)(unsafe.Add(a, uint32(U)+8))
	o8 = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < o8 {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = o8 + 1
g8:
	o9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < o9 {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = o9 + 1
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bM
	hx = 2
	hy = b + 64
	pa = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < pa {
		eb = bM
		ec = hy
		ed = hx
		goto at
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = pb
	if pb != 0 {
		eb = bM
		ec = hy
		ed = hx
		goto at
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	eb = bM
	ec = hy
	ed = hx
	goto at
dM:
	A5 = m.Env.PyObject_GetAttr(m, aT, po)
	a = m.M
	V = A5
	goto dN
ej:
	hB = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hB
	bN = *(*int32)(unsafe.Add(a, uint32(V)+8))
	pt = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < pt {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = pt + 1
ha:
	pu = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < pu {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = pu + 1
hb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bN
	hC = 2
	hD = b + 64
	pv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < pv {
		ef = bN
		eg = hD
		eh = hC
		goto ar
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = pw
	if pw != 0 {
		ef = bN
		eg = hD
		eh = hC
		goto ar
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	ef = bN
	eg = hD
	eh = hC
	goto ar
ek:
	pD = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < pD {
		goto c3
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = pE
	if pE != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	Ba = m.G5
	pF = *(*int32)(unsafe.Add(a, uint32(Ba)))
	if 1073741824 <= pF {
		goto an
	}
	pG = pF
	goto bq
be:
	a1 = 798
	a2 = 0
	goto F
q:
	sf = 0
	*(*int32)(unsafe.Add(a, uint32(cY))) = sf
	sg = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	eH = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = ce
	if eH == sf {
		goto aJ
	}
	sh = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < sh {
		goto aJ
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = si
	if si != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
aJ:
	if A == 0 {
		goto aK
	}
	sj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < sj {
		goto aK
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = sk
	if sk != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aK:
	if B == 0 {
		bX = i
		bY = h
		bZ = j
		b0 = k
		b1 = l
		b2 = n
		b3 = o
		goto l
	}
	sl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < sl {
		bX = i
		bY = h
		bZ = j
		b0 = k
		b1 = l
		b2 = n
		b3 = o
		goto l
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = sm
	if sm != 0 {
		bX = i
		bY = h
		bZ = j
		b0 = k
		b1 = l
		b2 = n
		b3 = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	bX = i
	bY = h
	bZ = j
	b0 = k
	b1 = l
	b2 = n
	b3 = o
	goto l
bh:
	r6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < r6 {
		goto c4
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = r7
	if r7 != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
c4:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if eE == 0 {
		goto aL
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < r8 {
		goto aL
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = r9
	if r9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	sa = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < sa {
		goto c5
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = sb
	if sb != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
c5:
	sc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = sc
	eF = b + 140
	eG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eG == sc {
		cY = eF
		goto q
	}
	sd = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < sd {
		cY = eF
		goto q
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = se
	if se != 0 {
		cY = eF
		goto q
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
	cY = eF
	goto q
E:
	Bw = m.G55
	qo = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	if qo == 0 {
		ah = p
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(qo)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Bw)))
	if aW == as {
		goto aM
	}
	Bx = *(*int32)(unsafe.Add(a, uint32(as)+4))
	qp = *(*int32)(unsafe.Add(a, uint32(Bx)+84))
	if qp&67108864 == 0 {
		goto hc
	}
	By = Fn4445(m, aW, as)
	a = m.M
	hO = By
c6:
	if hO == 0 {
		ah = p
		goto k
	}
aM:
	qu = m.G1
	Fn4423(m, qu+34921, p, qu+2220)
	a = m.M
	Fn4424(m, ai, b+140, b+136, b+152)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	qv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < qv {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = qv + 1
hd:
	BG = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[3])))
	BH = *(*int32)(unsafe.Add(a, uint32(H)+4))
	qx = *(*int32)(unsafe.Add(a, uint32(BH)+76))
	if qx == 0 {
		goto he
	}
	BI = m.T0[qx].(func(*base.Module, int32, int32, int32) int32)(m, H, qw, d)
	a = m.M
	qy = BI
hf:
	if 0 <= qy {
		goto hg
	}
	qz = 0
	cS = qz
	cT = 802
	cU = qz
hh:
	cV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
	et = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if et == aY {
		goto aN
	}
	qR = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < qR {
		goto aN
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = qS
	if qS != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
aN:
	qT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = qT
	if cU == qT {
		goto aO
	}
	qU = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < qU {
		goto aO
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = qV
	if qV != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aO:
	if cS == 0 {
		goto aP
	}
	qW = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < qW {
		goto aP
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = qX
	if qX != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
aP:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if eu == 0 {
		goto aQ
	}
	qY = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < qY {
		goto aQ
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = qZ
	if qZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
aQ:
	q0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q0
	ev = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ev == q0 {
		goto aR
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < q1 {
		goto aR
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = q2
	if q2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
aR:
	q3 = *(*int32)(unsafe.Add(a, uint32(cV)+92))
	af = *(*int32)(unsafe.Add(a, uint32(q3)))
	BO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(q3))) = BO
	q4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q4
	if af == q4 {
		goto hi
	}
	BP = m.G5
	if af != BP {
		goto hj
	}
hi:
	if af != 0 {
		goto hk
	}
aS:
	re = 0
	bP = re
	hT = 0
	bQ = re
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hT
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bP
	Fn4424(m, cV, b+108, b+104, b+100)
	a = m.M
	rf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < rf {
		goto c7
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = rg
	if rg != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
c7:
	rh = *(*int32)(unsafe.Add(a, uint32(cV)+92))
	ew = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = hT
	if ew == 0 {
		goto aT
	}
	ri = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ri {
		goto aT
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = rj
	if rj != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
aT:
	if bQ == 0 {
		goto aU
	}
	rk = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < rk {
		goto aU
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = rl
	if rl != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aU:
	if bP == 0 {
		goto aV
	}
	rm = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < rm {
		goto aV
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = rn
	if rn != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aV:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ey == 0 {
		goto c8
	}
	BS = *(*int32)(unsafe.Add(a, uint32(ey)+20))
	if BS == bR {
		goto c8
	}
	BT = m.Env.PyException_SetTraceback(m, ey, bR)
	a = m.M
c8:
	ez = *(*int32)(unsafe.Add(a, uint32(cV)+88))
	*(*int32)(unsafe.Add(a, uint32(cV)+88)) = ey
	if ez == 0 {
		goto aW
	}
	ro = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ro {
		goto aW
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = rp
	if rp != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
aW:
	if ex == 0 {
		goto aX
	}
	rq = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < rq {
		goto aX
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = rr
	if rr != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
aX:
	rs = b + 112
	rt = b + 124
	ru = b + 120
	rv = b + 100
	rw = b + 104
	rx = b + 108
	if bR == 0 {
		a4 = ru
		a5 = cT
		a6 = rs
		a7 = rw
		a8 = rt
		a9 = rv
		ba = rx
		goto f
	}
	ry = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ry {
		a4 = ru
		a5 = cT
		a6 = rs
		a7 = rw
		a8 = rt
		a9 = rv
		ba = rx
		goto f
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = rz
	rA = b + 112
	rB = b + 124
	rC = b + 120
	rD = b + 100
	rE = b + 104
	rF = b + 108
	if rz != 0 {
		a4 = rC
		a5 = cT
		a6 = rA
		a7 = rE
		a8 = rB
		a9 = rD
		ba = rF
		goto f
	}
	s6 = bR
	s7 = rC
	s8 = cT
	s9 = rA
	ta = rE
	tb = rB
	tc = rD
	td = rF
	goto d4
dQ:
	Bj = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)+84))
	if -1 < Bk {
		goto u
	}
	if -1 < qd {
		goto u
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(aV)+84))
	if Bl&1073741824 == 0 {
		goto u
	}
	Bm = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+87)))
	if Bm&64 == 0 {
		goto u
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aV)+172))
	if hF == 0 {
		goto hm
	}
	qe = *(*int32)(unsafe.Add(a, uint32(hF)+8))
	if qe < 1 {
		goto E
	}
	hG = hF + 16
	qf = qe
hn:
	Bn = *(*int32)(unsafe.Add(a, uint32(hG)))
	if Bn == ar {
		goto D
	}
	qg = qf + -1
	if qg == 0 {
		goto E
	}
	hG = hG + 4
	qf = qg
	goto hn
u:
	Bp = m.Env.PyErr_GivenExceptionMatches(m, aV, ar)
	a = m.M
	hI = Bp
	goto bd
hm:
	hH = aV
ho:
	if hH == 0 {
		goto hp
	}
	qh = *(*int32)(unsafe.Add(a, uint32(hH)+128))
	if qh != ar {
		hH = qh
		goto ho
	}
	goto D
hp:
	Bo = m.G20
	hI = base.B2i32(ar == Bo)
	goto bd
dT:
	qm = m.Env.PyErr_Occurred(m)
	a = m.M
	if qm == 0 {
		goto c9
	}
	Bt = m.G17
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)))
	Bv = m.Env.PyErr_GivenExceptionMatches(m, qm, Bu)
	a = m.M
	if Bv != 0 {
		goto hq
	}
	qn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = qn
	a1 = 798
	a2 = qn
	goto F
c9:
	hK = Fn4447(m, hJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hK
	if hK != 0 {
		aZ = hK
		goto dV
	}
	goto be
hq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c9
hc:
	Bz = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)+84))
	if -1 < BA {
		goto v
	}
	if -1 < qp {
		goto v
	}
	BB = *(*int32)(unsafe.Add(a, uint32(aW)+84))
	if BB&1073741824 == 0 {
		goto v
	}
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(as)+87)))
	if BC&64 == 0 {
		goto v
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aW)+172))
	if hL == 0 {
		goto hr
	}
	qq = *(*int32)(unsafe.Add(a, uint32(hL)+8))
	if qq < 1 {
		ah = p
		goto k
	}
	hM = hL + 16
	qr = qq
hs:
	BD = *(*int32)(unsafe.Add(a, uint32(hM)))
	if BD == as {
		goto aM
	}
	qs = qr + -1
	if qs == 0 {
		ah = p
		goto k
	}
	hM = hM + 4
	qr = qs
	goto hs
v:
	BF = m.Env.PyErr_GivenExceptionMatches(m, aW, as)
	a = m.M
	hO = BF
	goto c6
hr:
	hN = aW
ht:
	if hN == 0 {
		goto hu
	}
	qt = *(*int32)(unsafe.Add(a, uint32(hN)+128))
	if qt != as {
		hN = qt
		goto ht
	}
	goto aM
hu:
	BE = m.G20
	hO = base.B2i32(as == BE)
	goto c6
he:
	BJ = m.Env.PyObject_SetAttr(m, H, qw, d)
	a = m.M
	qy = BJ
	goto hf
hj:
	hR = *(*int32)(unsafe.Add(a, uint32(af)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < rc {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(hR))) = rc + 1
hv:
	cW = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if cW != 0 {
		goto hw
	}
	hS = 0
da:
	bP = hS
	hT = af
	bQ = hR
	goto hl
hk:
	ra = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ra {
		goto aS
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = rb
	if rb != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto aS
hx:
	q5 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < q5 {
		goto db
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = q6
	if q6 != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
db:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	q7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < q7 {
		goto dc
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = q8
	if q8 != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
dc:
	BQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn4405(m, BQ)
	a = m.M
	q9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q9
	Fn4405(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q9
	BR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn4405(m, BR)
	a = m.M
	cY = b + 152
	goto q
hg:
	qA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < qA {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = qA + 1
hy:
	BK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	BL = m.G28
	if BK == BL {
		goto hz
	}
	bO = l1
	aX = 0
	qF = -2147483645
	qG = da
hA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	BM = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = at
	if at == 0 {
		qP = bO
		qQ = aX
		goto hB
	}
	qH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < qH {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = qH + 1
hC:
	BN = m.Env.PyObject_Vectorcall(m, bO, qG, qF, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = BN
	if aX == 0 {
		goto aY
	}
	qI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < qI {
		goto aY
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = qJ
	if qJ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aY:
	qK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < qK {
		goto dd
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = qL
	if qL != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
dd:
	qM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = qM
	qN = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < qN {
		goto de
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = qO
	if qO != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
de:
	es = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if es != 0 {
		goto hx
	}
	qP = 0
	qQ = qM
hB:
	cS = qP
	cT = 803
	cU = qQ
	goto hh
hz:
	hP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	qB = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < qB {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(hQ))) = qB + 1
hD:
	qC = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < qC {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(hP))) = qC + 1
hE:
	qD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < qD {
		goto df
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = qE
	if qE != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
df:
	bO = hP
	aX = hQ
	qF = 4
	qG = b + 64
	goto hA
hw:
	rd = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < rd {
		hS = cW
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = rd + 1
	hS = cW
	goto da
dW:
	BX = m.Env.PyObject_GetAttr(m, aZ, rG)
	a = m.M
	hU = BX
	goto dX
dY:
	B1 = m.Env.PyObject_SetAttr(m, y, rM, d)
	a = m.M
	rO = B1
	goto dZ
d0:
	rQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = rQ
	rR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < rR {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = rR + 1
hF:
	B2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B3 = m.G28
	if B2 == B3 {
		goto hG
	}
	au = l1
	av = rQ
	eB = -2147483645
	eC = da
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	B4 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[26])))
	if a0 == 0 {
		r3 = au
		goto hH
	}
	rW = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < rW {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = rW + 1
hI:
	B5 = m.Env.PyObject_Vectorcall(m, au, eC, eB, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = B5
	if av == 0 {
		goto a0
	}
	rX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < rX {
		goto a0
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rY
	if rY != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	rZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < rZ {
		goto dg
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = r0
	if r0 != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
dg:
	r1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < r1 {
		goto dh
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = r2
	if r2 != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
dh:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if eD != 0 {
		goto hJ
	}
	r3 = 0
hH:
	a1 = 800
	a2 = r3
	goto F
hG:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bS
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	rS = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < rS {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = rS + 1
hK:
	rT = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < rT {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = rT + 1
hL:
	hV = 4
	hW = b + 64
	rU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < rU {
		au = cX
		av = bS
		eB = hV
		eC = hW
		goto aZ
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = rV
	if rV != 0 {
		au = cX
		av = bS
		eB = hV
		eC = hW
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	au = cX
	av = bS
	eB = hV
	eC = hW
	goto aZ
hJ:
	r4 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < r4 {
		goto di
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = r5
	if r5 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
di:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto bh
d2:
	hX = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	sC = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < sC {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(hX))) = sC + 1
hM:
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if c0 != 0 {
		goto hN
	}
	hY = 0
dj:
	bT = hY
	hZ = ag
	bU = hX
	goto d3
hN:
	sD = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < sD {
		hY = c0
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = sD + 1
	hY = c0
	goto dj
}
func Fn11235(m *base.Module) int32 {
	a := m.M
	var da, b, bc, c, H, db, dc, dd, de, df, dg, dh, bd, aF, di, dj int32
	var dk, dl, be, ak, dm, dn, do, dp, dq, bf, aG, dr, ds, dt, du, bg int32
	var A, dv, dw, dx, dy, dz, dA, dB, dC, bh, aH, dD, dE, dF, dG, bi int32
	var bj, a8, dH, dI, dJ, bk, aI, dK, dL, dM, dN, bl, aJ, dO, dP, dQ int32
	var dR, bm, aK, dS, dT, dU, dV, bn, I, dW, dX, dY, dZ, d0, d1, d2 int32
	var bo, W, d3, d4, d5, d6, d7, d8, bp, X, d9, ea, eb, ec, ed, ee int32
	var bq, J, ef, eg, eh, ei, ej, ek, el, br, K, em, en, eo, bs, ep int32
	var eq, er, bt, L, es, et, eu, ev, ew, ex, ey, bu, N, ez, eA, eB int32
	var eC, eD, eE, eF, bv, w, eG, eH, eI, eJ, eK, eL, eM, eN, eO, bw int32
	var f, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var bx, q, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, by, al, fe, ff int32
	var fg, fh, fi, bz, Y, fj, fk, fl, fm, fn, fo, bA, aL, fp, fq, fr int32
	var fs, bB, am, ft, fu, fv, fw, fx, bC, B, fy, fz, fA, fB, fC, fD int32
	var fE, fF, bD, i, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int32
	var fS, fT, fU, bE, an, fV, fW, fX, fY, fZ, bF, l, f0, f1, f2, f3 int32
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, bG, p, ge, gf, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, gq, bH, Z, gr, gs, gt, gu, gv, gw int32
	var bI, aM, gx, gy, gz, gA, bJ, ao, gB, gC, gD, gE, gF, bK, r, gG int32
	var gH, gI, bL, bM, gJ, bN, gK, gL, gM, bO, aN, gN, gO, gP, gQ, bP int32
	var ap, gR, gS, gT, gU, gV, bQ, aq, gW, gX, gY, gZ, g0, bR, aO, g1 int32
	var g2, g3, g4, bS, aP, g5, g6, g7, g8, bT, aQ, g9, ha, hb, hc, bU int32
	var C, hd, he, hf, hg, hh, hi, hj, hk, bV, aR, hl, hm, hn, ho, bW int32
	var ar, hp, hq, hr, hs, ht, bX, as, hu, hv, hw, hx, hy, bY, x, hz int32
	var hA, hB, hC, hD, hE, hF, hG, hH, bZ, aS, hI, hJ, hK, hL, b0, aa int32
	var hM, hN, hO, hP, hQ, hR, b1, ab, hS, hT, hU, hV, hW, hX, b2, at int32
	var hY, hZ, h0, h1, h2, b3, au, h3, h4, h5, h6, h7, b4, ac, h8, h9 int32
	var ia, ib, ic, id, b5, aT, ie, ig, ih, ii, b6, aU, ij, ik, il, im int32
	var b7, aV, in, io, ip, iq, b8, s, ir, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, iB, b9, av, iC, iD, iE, iF, iG, ca, aw, iH, iI, iJ, iK int32
	var iL, cb, O, iM, iN, iO, iP, iQ, iR, iS, cc, ad, iT, iU, iV, iW int32
	var iX, iY, cd, aW, iZ, i0, i1, i2, ce, D, i3, i4, i5, i6, i7, i8 int32
	var i9, ja, cf, ax, jb, jc, jd, je, jf, cg, E, jg, jh, ji, jj, jk int32
	var jl, jm, jn, ch, ae, jo, jp, jq, jr, js, jt, ci, af, ju, jv, jw int32
	var jx, jy, jz, cj, aX, jA, jB, jC, jD, ck, aY, jE, jF, jG, jH, cl int32
	var t, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, cm, ay, jT, jU int32
	var jV, jW, jX, cn, ag, jY, jZ, j0, j1, j2, co, aZ, j3, j4, j5, j6 int32
	var cp, a0, j7, j8, j9, ka, cq, a1, kb, kc, kd, ke, cr, a2, kf, kg int32
	var kh, ki, cs, ah, kj, kk, kl, km, kn, ko, ct, ai, kp, kq, kr, ks int32
	var kt, ku, cu, o, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG int32
	var kH, kI, cv, a3, kJ, kK, kL, kM, cw, P, kN, kO, kP, kQ, kR, kS int32
	var kT, cx, az, kU, kV, kW, kX, kY, cy, e, kZ, k0, k1, k2, k3, k4 int32
	var k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, cz, aA int32
	var lj, lk, ll, lm, ln, cA, a4, lo, lp, lq, lr, cB, Q, ls, lt, lu int32
	var lv, lw, lx, ly, cC, R, lz, lA, lB, lC, lD, lE, lF, cD, aj, lG int32
	var lH, lI, lJ, lK, lL, cE, aB, lM, lN, lO, lP, lQ, cF, a5, lR, lS int32
	var lT, lU, cG, aC, lV, cH, lW, lX, lY, cI, S, lZ, l0, l1, l2, l3 int32
	var l4, l5, cJ, n, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh int32
	var mi, mj, mk, cK, T, ml, mm, mn, mo, mp, mq, mr, cL, U, ms, mt int32
	var mu, mv, mw, mx, my, cM, F, mz, mA, mB, mC, mD, mE, mF, mG, cN int32
	var y, mH, mI, mJ, mK, mL, a9, mM, mN, mO, cO, j, mP, mQ, mR, mS int32
	var mT, mU, mV, mW, mX, mY, mZ, m0, cP, m1, m2, m3, cQ, V, m4, m5 int32
	var m6, m7, m8, m9, na, cR, u, nb, nc, nd, ne, nf, ng, nh, ni, nj int32
	var nk, nl, cS, v, nm, nn, no, np, nq, nr, ns, nt, nu, nv, cT, G int32
	var nw, nx, ny, nz, nA, nB, nC, nD, cU, a6, nE, nF, nG, nH, cV, aD int32
	var nI, nJ, nK, nL, nM, cW, d, nN, nO, nP, nQ, nR, nS, nT, nU, nV int32
	var nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, cX, aE int32
	var oa, ob, oc, od, oe, cY, z, of, og, oh, oi, oj, ok, ol, om, on int32
	var cZ, g, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB int32
	var oC, oD, oE, oF, c0, k, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP int32
	var oQ, oR, oS, oT, oU, c1, h, oV, oW, oX, oY, oZ, o0, o1, o2, o3 int32
	var o4, o5, o6, c2, o7, o8, o9, pa, pb, c3, c4, c5, ba, c6, bb, c7 int32
	var c8, a7 int32
	var pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr int64
	var ps, pt, pu, pv, pw, c9, px, py, pz, pA, pB, pC, pD, pE, pF, pG int64
	var pH, pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW int64
	var pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc int64
	var qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr, qs int64
	var qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH, qI int64
	var qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY int64
	var qZ, q0, q1, q2, q3, q4, q5 int64
	da = m.G0
	b = da - 960
	m.G0 = b
	bc = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		a7 = bc
		goto b
	}
	H = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = de
	pc = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = pc
	df = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[32])))
	dg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[33])))
	dh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[34])))
	bd = Fn11269(m, b+856, b+864, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[35]))) = bd
	if bd == 0 {
		goto a
	}
	aF = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = di
	pd = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = pd
	dj = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[32])))
	dk = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[38])))
	dl = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[39])))
	be = Fn11269(m, b+848, b+864, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[40]))) = be
	if be == 0 {
		goto a
	}
	ak = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = dn
	pe = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = pe
	do = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[32])))
	dp = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[44])))
	dq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[45])))
	bf = Fn11269(m, b+840, b+864, do, dp, dq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[46]))) = bf
	if bf == 0 {
		goto a
	}
	aG = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = dr
	pf = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = pf
	ds = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[32])))
	dt = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[49])))
	du = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[50])))
	bg = Fn11269(m, b+832, b+864, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[51]))) = bg
	if bg == 0 {
		goto a
	}
	A = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = dz
	pg = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = pg
	dA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[32])))
	dB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[56])))
	dC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[57])))
	bh = Fn11269(m, b+824, b+864, dA, dB, dC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[58]))) = bh
	if bh == 0 {
		goto a
	}
	aH = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = dD
	ph = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ph
	dE = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[32])))
	dF = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[61])))
	dG = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[62])))
	bi = Fn11269(m, b+816, b+864, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[63]))) = bi
	if bi == 0 {
		goto a
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = bj
	a8 = m.G1
	pi = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = pi
	dH = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[32])))
	dI = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[61])))
	dJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[65])))
	bk = Fn11269(m, b+808, b+864, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[66]))) = bk
	if bk == bj {
		goto a
	}
	aI = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = dK
	pj = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = pj
	dL = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[32])))
	dM = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[38])))
	dN = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[69])))
	bl = Fn11269(m, b+800, b+864, dL, dM, dN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[70]))) = bl
	if bl == 0 {
		goto a
	}
	aJ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = dO
	pk = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = pk
	dP = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[32])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[38])))
	dR = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[72])))
	bm = Fn11269(m, b+792, b+864, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[73]))) = bm
	if bm == 0 {
		goto a
	}
	aK = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = dS
	pl = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = pl
	dT = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[32])))
	dU = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[38])))
	dV = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[75])))
	bn = Fn11269(m, b+784, b+864, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[76]))) = bn
	if bn == 0 {
		goto a
	}
	I = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = dZ
	pm = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = pm
	d0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[32])))
	d1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[82])))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[83])))
	bo = Fn11269(m, b+776, b+864, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[84]))) = bo
	if bo == 0 {
		goto a
	}
	W = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = d5
	pn = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = pn
	d6 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[32])))
	d7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[88])))
	d8 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[89])))
	bp = Fn11269(m, b+768, b+864, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[90]))) = bp
	if bp == 0 {
		goto a
	}
	X = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = eb
	po = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = po
	ec = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[32])))
	ed = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[93])))
	ee = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[94])))
	bq = Fn11269(m, b+760, b+864, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[95]))) = bq
	if bq == 0 {
		goto a
	}
	J = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = ei
	pp = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = pp
	ej = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[32])))
	ek = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[100])))
	el = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[101])))
	br = Fn11269(m, b+752, b+864, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[102]))) = br
	if br == 0 {
		goto a
	}
	K = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = em
	en = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = eo
	bs = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = bs
	pq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = pq
	ep = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[32])))
	eq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[105])))
	er = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[106])))
	bt = Fn11269(m, b+744, b+864, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[107]))) = bt
	if bt == 0 {
		goto a
	}
	L = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = es
	et = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = ev
	pr = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = pr
	ew = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[32])))
	ex = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[112])))
	ey = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[113])))
	bu = Fn11269(m, b+736, b+864, ew, ex, ey, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[114]))) = bu
	if bu == 0 {
		goto a
	}
	N = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = eC
	ps = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ps
	eD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[32])))
	eE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[118])))
	eF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[119])))
	bv = Fn11269(m, b+728, b+864, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[120]))) = bv
	if bv == 0 {
		goto a
	}
	w = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = eL
	pt = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = pt
	eM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[32])))
	eN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[127])))
	eO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[128])))
	bw = Fn11269(m, b+720, b+864, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[129]))) = bw
	if bw == 0 {
		goto a
	}
	f = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = e0
	pu = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	c9 = 32
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = base.I64_rotl(pw, c9)
	px = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = base.I64_rotl(px, c9)
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	bx = Fn11269(m, b+712, b+864, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146]))) = bx
	if bx == 0 {
		goto a
	}
	q = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = fa
	py = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+892)) = base.I64_rotl(py, int64(32))
	fb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	fc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[153])))
	fd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[32])))
	pz = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = pz
	by = Fn11269(m, b+704, b+864, fd, fc, fb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[155]))) = by
	if by == 0 {
		goto a
	}
	al = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = ff
	pA = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = pA
	fg = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[32])))
	fh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[158])))
	fi = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[159])))
	bz = Fn11269(m, b+696, b+864, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[160]))) = bz
	if bz == 0 {
		goto a
	}
	Y = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = fl
	pB = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = pB
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[32])))
	fn = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[93])))
	fo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[163])))
	bA = Fn11269(m, b+688, b+864, fm, fn, fo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[164]))) = bA
	if bA == 0 {
		goto a
	}
	aL = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = fp
	pC = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = pC
	fq = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[32])))
	fr = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[166])))
	fs = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[167])))
	bB = Fn11269(m, b+680, b+864, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[168]))) = bB
	if bB == 0 {
		goto a
	}
	am = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = fu
	pD = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = pD
	fv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[32])))
	fw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[166])))
	fx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[171])))
	bC = Fn11269(m, b+672, b+864, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[172]))) = bC
	if bC == 0 {
		goto a
	}
	B = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = fC
	pE = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = pE
	fD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[32])))
	fE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[177])))
	fF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[178])))
	bD = Fn11269(m, b+664, b+864, fD, fE, fF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[179]))) = bD
	if bD == 0 {
		goto a
	}
	i = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = fI
	pF = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+876)) = pF
	fJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = fR
	pG = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = pG
	fS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	fT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[191])))
	fU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[192])))
	bE = Fn11269(m, b+656, b+864, fS, fT, fU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[193]))) = bE
	if bE == 0 {
		goto a
	}
	an = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = fW
	pH = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = pH
	fX = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[32])))
	fY = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[196])))
	fZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[197])))
	bF = Fn11269(m, b+648, b+864, fX, fY, fZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[198]))) = bF
	if bF == 0 {
		goto a
	}
	l = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = f8
	pI = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+900)) = pI
	f9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = ga
	pJ = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = pJ
	gb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	gc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[209])))
	gd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[210])))
	bG = Fn11269(m, b+640, b+864, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[211]))) = bG
	if bG == 0 {
		goto a
	}
	p = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = gm
	pK = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = pK
	gn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	gp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[217])))
	gq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[218])))
	bH = Fn11269(m, b+632, b+864, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[219]))) = bH
	if bH == 0 {
		goto a
	}
	Z = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = gt
	pL = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = pL
	gu = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[32])))
	gv = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[223])))
	gw = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[224])))
	bI = Fn11269(m, b+624, b+864, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[225]))) = bI
	if bI == 0 {
		goto a
	}
	aM = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = gx
	pM = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = pM
	gy = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[32])))
	gz = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[227])))
	gA = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[228])))
	bJ = Fn11269(m, b+616, b+864, gy, gz, gA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[229]))) = bJ
	if bJ == 0 {
		goto a
	}
	ao = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = gC
	pN = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = pN
	gD = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[32])))
	gE = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[232])))
	gF = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[233])))
	bK = Fn11269(m, b+608, b+864, gD, gE, gF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[234]))) = bK
	if bK == 0 {
		goto a
	}
	r = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = gH
	pO = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = pO
	gI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gI
	bL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = bM
	gJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = gJ
	bN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = bN
	pP = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = pP
	gK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	gL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[241])))
	gM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[242])))
	bO = Fn11269(m, b+600, b+864, gK, gL, gM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[243]))) = bO
	if bO == 0 {
		goto a
	}
	aN = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = gN
	pQ = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = pQ
	gO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[32])))
	gP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[93])))
	gQ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[245])))
	bP = Fn11269(m, b+592, b+864, gO, gP, gQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[246]))) = bP
	if bP == 0 {
		goto a
	}
	ap = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = gS
	pR = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = pR
	gT = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[32])))
	gU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[249])))
	gV = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[250])))
	bQ = Fn11269(m, b+584, b+864, gT, gU, gV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[251]))) = bQ
	if bQ == 0 {
		goto a
	}
	aq = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = gX
	pS = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = pS
	gY = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[32])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[253])))
	g0 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[254])))
	bR = Fn11269(m, b+576, b+864, gY, gZ, g0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[255]))) = bR
	if bR == 0 {
		goto a
	}
	aO = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = g1
	pT = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = pT
	g2 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[32])))
	g3 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[257])))
	g4 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[258])))
	bS = Fn11269(m, b+568, b+864, g2, g3, g4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[259]))) = bS
	if bS == 0 {
		goto a
	}
	aP = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = g5
	pU = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = pU
	g6 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[32])))
	g7 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[93])))
	g8 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[261])))
	bT = Fn11269(m, b+560, b+864, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[262]))) = bT
	if bT == 0 {
		goto a
	}
	aQ = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = g9
	pV = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = pV
	ha = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[32])))
	hb = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[264])))
	hc = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[265])))
	bU = Fn11269(m, b+552, b+864, ha, hb, hc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[266]))) = bU
	if bU == 0 {
		goto a
	}
	C = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hh
	pW = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = pW
	hi = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[32])))
	hj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[270])))
	hk = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[271])))
	bV = Fn11269(m, b+544, b+864, hi, hj, hk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[272]))) = bV
	if bV == 0 {
		goto a
	}
	aR = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = hl
	pX = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = pX
	hm = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[32])))
	hn = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[275])))
	ho = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[276])))
	bW = Fn11269(m, b+536, b+864, hm, hn, ho, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[277]))) = bW
	if bW == 0 {
		goto a
	}
	ar = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = hq
	pY = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = pY
	hr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[32])))
	hs = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[281])))
	ht = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[282])))
	bX = Fn11269(m, b+528, b+864, hr, hs, ht, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[283]))) = bX
	if bX == 0 {
		goto a
	}
	as = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = hv
	pZ = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = pZ
	hw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[32])))
	hx = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[286])))
	hy = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[287])))
	bY = Fn11269(m, b+520, b+864, hw, hx, hy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[288]))) = bY
	if bY == 0 {
		goto a
	}
	x = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = hE
	p0 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = p0
	hF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[32])))
	hG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[93])))
	hH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[294])))
	bZ = Fn11269(m, b+512, b+864, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[295]))) = bZ
	if bZ == 0 {
		goto a
	}
	aS = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = hI
	p1 = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p1
	hJ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[32])))
	hK = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[297])))
	hL = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[298])))
	b0 = Fn11269(m, b+504, b+864, hJ, hK, hL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[299]))) = b0
	if b0 == 0 {
		goto a
	}
	aa = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = hO
	p2 = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p2
	hP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[32])))
	hQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[302])))
	hR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[303])))
	b1 = Fn11269(m, b+496, b+864, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[304]))) = b1
	if b1 == 0 {
		goto a
	}
	ab = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = hU
	p3 = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p3
	hV = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[32])))
	hW = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[307])))
	hX = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[308])))
	b2 = Fn11269(m, b+488, b+864, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[309]))) = b2
	if b2 == 0 {
		goto a
	}
	at = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = hZ
	p4 = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p4
	h0 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[32])))
	h1 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[290])))
	h2 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[312])))
	b3 = Fn11269(m, b+480, b+864, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[313]))) = b3
	if b3 == 0 {
		goto a
	}
	au = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = h4
	p5 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p5
	h5 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[32])))
	h6 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[93])))
	h7 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[315])))
	b4 = Fn11269(m, b+472, b+864, h5, h6, h7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[316]))) = b4
	if b4 == 0 {
		goto a
	}
	ac = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = ia
	p6 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p6
	ib = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[32])))
	ic = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[318])))
	id = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[319])))
	b5 = Fn11269(m, b+464, b+864, ib, ic, id, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[320]))) = b5
	if b5 == 0 {
		goto a
	}
	aT = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ie
	p7 = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p7
	ig = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[32])))
	ih = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[297])))
	ii = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[298])))
	b6 = Fn11269(m, b+456, b+864, ig, ih, ii, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[322]))) = b6
	if b6 == 0 {
		goto a
	}
	aU = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ij
	p8 = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p8
	ik = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[32])))
	il = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[257])))
	im = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[324])))
	b7 = Fn11269(m, b+448, b+864, ik, il, im, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[325]))) = b7
	if b7 == 0 {
		goto a
	}
	aV = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = in
	p9 = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p9
	io = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[32])))
	ip = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[290])))
	iq = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[324])))
	b8 = Fn11269(m, b+440, b+864, io, ip, iq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[327]))) = b8
	if b8 == 0 {
		goto a
	}
	s = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = is
	it = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[32])))
	iA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[93])))
	iB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[333])))
	qa = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = qa
	b9 = Fn11269(m, b+432, b+864, iz, iA, iB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[335]))) = b9
	if b9 == 0 {
		goto a
	}
	av = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = iD
	qb = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = qb
	iE = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[32])))
	iF = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[337])))
	iG = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[338])))
	ca = Fn11269(m, b+424, b+864, iE, iF, iG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[339]))) = ca
	if ca == 0 {
		goto a
	}
	aw = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = iI
	qc = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = qc
	iJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[32])))
	iK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[177])))
	iL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[341])))
	cb = Fn11269(m, b+416, b+864, iJ, iK, iL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[342]))) = cb
	if cb == 0 {
		goto a
	}
	O = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = iP
	qd = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = qd
	iQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[32])))
	iR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[347])))
	iS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[348])))
	cc = Fn11269(m, b+408, b+864, iQ, iR, iS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[349]))) = cc
	if cc == 0 {
		goto a
	}
	ad = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = iV
	qe = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = qe
	iW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[32])))
	iX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[352])))
	iY = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[353])))
	cd = Fn11269(m, b+400, b+864, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[354]))) = cd
	if cd == 0 {
		goto a
	}
	aW = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = iZ
	qf = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = qf
	i0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[32])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[356])))
	i2 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[357])))
	ce = Fn11269(m, b+392, b+864, i0, i1, i2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[358]))) = ce
	if ce == 0 {
		goto a
	}
	D = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = i7
	qg = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = qg
	i8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[32])))
	i9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[307])))
	ja = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[362])))
	cf = Fn11269(m, b+384, b+864, i8, i9, ja, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[363]))) = cf
	if cf == 0 {
		goto a
	}
	ax = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = jc
	qh = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = qh
	jd = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[32])))
	je = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[366])))
	jf = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[367])))
	cg = Fn11269(m, b+376, b+864, jd, je, jf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[368]))) = cg
	if cg == 0 {
		goto a
	}
	E = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = jk
	qi = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = qi
	jl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[32])))
	jm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[370])))
	jn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[371])))
	ch = Fn11269(m, b+368, b+864, jl, jm, jn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[372]))) = ch
	if ch == 0 {
		goto a
	}
	ae = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = jq
	qj = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = qj
	jr = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[32])))
	js = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[374])))
	jt = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[375])))
	ci = Fn11269(m, b+360, b+864, jr, js, jt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[376]))) = ci
	if ci == 0 {
		goto a
	}
	af = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = jw
	qk = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = qk
	jx = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[32])))
	jy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[378])))
	jz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[379])))
	cj = Fn11269(m, b+352, b+864, jx, jy, jz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[380]))) = cj
	if cj == 0 {
		goto a
	}
	aX = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = jA
	ql = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ql
	jB = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[32])))
	jC = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[290])))
	jD = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[382])))
	ck = Fn11269(m, b+344, b+864, jB, jC, jD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[383]))) = ck
	if ck == 0 {
		goto a
	}
	aY = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = jE
	qm = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = qm
	jF = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[32])))
	jG = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[385])))
	jH = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[386])))
	cl = Fn11269(m, b+336, b+864, jF, jG, jH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[387]))) = cl
	if cl == 0 {
		goto a
	}
	t = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32])))
	jR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[302])))
	jS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[393])))
	qn = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = qn
	cm = Fn11269(m, b+328, b+864, jQ, jR, jS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[395]))) = cm
	if cm == 0 {
		goto a
	}
	ay = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = jU
	qo = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = qo
	jV = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[32])))
	jW = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[297])))
	jX = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[398])))
	cn = Fn11269(m, b+320, b+864, jV, jW, jX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[399]))) = cn
	if cn == 0 {
		goto a
	}
	ag = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = jY
	qp = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+868)) = qp
	jZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = jZ
	qq = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = qq
	j0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[32])))
	j1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[93])))
	j2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[401])))
	co = Fn11269(m, b+312, b+864, j0, j1, j2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[402]))) = co
	if co == 0 {
		goto a
	}
	aZ = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = j3
	qr = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = qr
	j4 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[32])))
	j5 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[404])))
	j6 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[405])))
	cp = Fn11269(m, b+304, b+864, j4, j5, j6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[406]))) = cp
	if cp == 0 {
		goto a
	}
	a0 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = j7
	qs = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = qs
	j8 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[32])))
	j9 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[408])))
	ka = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[409])))
	cq = Fn11269(m, b+296, b+864, j8, j9, ka, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[410]))) = cq
	if cq == 0 {
		goto a
	}
	a1 = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = kb
	qt = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[411])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = qt
	kc = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[32])))
	kd = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[328])))
	ke = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[412])))
	cr = Fn11269(m, b+288, b+864, kc, kd, ke, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[413]))) = cr
	if cr == 0 {
		goto a
	}
	a2 = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = kf
	qu = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = qu
	kg = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[32])))
	kh = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[415])))
	ki = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[416])))
	cs = Fn11269(m, b+280, b+864, kg, kh, ki, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[417]))) = cs
	if cs == 0 {
		goto a
	}
	ah = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = kl
	qv = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[419])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = qv
	km = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[32])))
	kn = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[318])))
	ko = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[420])))
	ct = Fn11269(m, b+272, b+864, km, kn, ko, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[421]))) = ct
	if ct == 0 {
		goto a
	}
	ai = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = kr
	qw = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[422])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = qw
	ks = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[32])))
	kt = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[290])))
	ku = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[423])))
	cu = Fn11269(m, b+264, b+864, ks, kt, ku, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[424]))) = cu
	if cu == 0 {
		goto a
	}
	o = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = kF
	qx = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = qx
	kG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	kH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	kI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[430])))
	cv = Fn11269(m, b+256, b+864, kG, kH, kI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[431]))) = cv
	if cv == 0 {
		goto a
	}
	a3 = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = kJ
	qy = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = qy
	kK = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[32])))
	kL = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[433])))
	kM = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[416])))
	cw = Fn11269(m, b+248, b+864, kK, kL, kM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[434]))) = cw
	if cw == 0 {
		goto a
	}
	P = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = kQ
	qz = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = qz
	kR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[32])))
	kS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[438])))
	kT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[439])))
	cx = Fn11269(m, b+240, b+864, kR, kS, kT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[440]))) = cx
	if cx == 0 {
		goto a
	}
	az = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = kV
	qA = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = qA
	kW = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[32])))
	kX = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[177])))
	kY = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[442])))
	cy = Fn11269(m, b+232, b+864, kW, kX, kY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[443]))) = cy
	if cy == 0 {
		goto a
	}
	e = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+920)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+924)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = lf
	lg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	lh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[450])))
	li = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[451])))
	qB = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qB
	cz = Fn11269(m, b+224, b+864, lg, lh, li, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[453]))) = cz
	if cz == 0 {
		goto a
	}
	aA = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = lk
	qC = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qC
	ll = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[32])))
	lm = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[455])))
	ln = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[456])))
	cA = Fn11269(m, b+216, b+864, ll, lm, ln, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[457]))) = cA
	if cA == 0 {
		goto a
	}
	a4 = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = lo
	qD = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = qD
	lp = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[32])))
	lq = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[459])))
	lr = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[460])))
	cB = Fn11269(m, b+208, b+864, lp, lq, lr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[461]))) = cB
	if cB == 0 {
		goto a
	}
	Q = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = lv
	qE = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = qE
	lw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[32])))
	lx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[464])))
	ly = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[465])))
	cC = Fn11269(m, b+200, b+864, lw, lx, ly, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[466]))) = cC
	if cC == 0 {
		goto a
	}
	R = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = lC
	qF = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = qF
	lD = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[32])))
	lE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[470])))
	lF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[471])))
	cD = Fn11269(m, b+192, b+864, lD, lE, lF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[472]))) = cD
	if cD == 0 {
		goto a
	}
	aj = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = lG
	lH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = lI
	qG = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = qG
	lJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[32])))
	lK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[475])))
	lL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[476])))
	cE = Fn11269(m, b+184, b+864, lJ, lK, lL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[477]))) = cE
	if cE == 0 {
		goto a
	}
	aB = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = lN
	qH = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = qH
	lO = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[32])))
	lP = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[479])))
	lQ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[480])))
	cF = Fn11269(m, b+176, b+864, lO, lP, lQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[481]))) = cF
	if cF == 0 {
		goto a
	}
	a5 = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = lR
	qI = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = qI
	lS = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[32])))
	lT = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[151])))
	lU = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[460])))
	cG = Fn11269(m, b+168, b+864, lS, lT, lU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[483]))) = cG
	if cG == 0 {
		goto a
	}
	aC = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = lV
	cH = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = cH
	lW = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = lW
	qJ = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = qJ
	lX = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[32])))
	lY = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[485])))
	cI = Fn11269(m, b+160, b+864, lX, cH, lY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[486]))) = cI
	if cI == 0 {
		goto a
	}
	S = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = lZ
	l0 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = l0
	l1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = l2
	qK = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[487])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = qK
	l3 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[32])))
	l4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[307])))
	l5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[488])))
	cJ = Fn11269(m, b+152, b+864, l3, l4, l5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[489]))) = cJ
	if cJ == 0 {
		goto a
	}
	n = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = md
	me = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = mf
	mg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = mg
	mh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = mh
	qL = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[496])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = qL
	mi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32])))
	mj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[497])))
	mk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[498])))
	cK = Fn11269(m, b+144, b+864, mi, mj, mk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[499]))) = cK
	if cK == 0 {
		goto a
	}
	T = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ml
	mm = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = mm
	mn = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = mo
	qM = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[500])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = qM
	mp = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[32])))
	mq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[501])))
	mr = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[502])))
	cL = Fn11269(m, b+136, b+864, mp, mq, mr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[503]))) = cL
	if cL == 0 {
		goto a
	}
	U = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = mv
	qN = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = qN
	mw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[32])))
	mx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[506])))
	my = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[507])))
	cM = Fn11269(m, b+128, b+864, mw, mx, my, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[508]))) = cM
	if cM == 0 {
		goto a
	}
	F = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[509])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = mD
	qO = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[510])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = qO
	mE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[32])))
	mF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[511])))
	mG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[512])))
	cN = Fn11269(m, b+120, b+864, mE, mF, mG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[513]))) = cN
	if cN == 0 {
		goto a
	}
	y = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = mL
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = a9
	mM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[32])))
	mN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[517])))
	mO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[518])))
	qP = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[519])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qP
	cO = Fn11269(m, b+112, b+864, mM, mN, mO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[520]))) = cO
	if cO == 0 {
		goto a
	}
	j = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = mP
	mQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[523])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[525])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[526])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = m0
	cP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = cP
	qQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[529])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = qQ
	m1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	m2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[530])))
	m3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[531])))
	cQ = Fn11269(m, b+104, b+864, m1, m2, m3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[532]))) = cQ
	if cQ == 0 {
		goto a
	}
	V = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = m7
	qR = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[534])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = qR
	m8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[32])))
	m9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[535])))
	na = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[536])))
	cR = Fn11269(m, b+96, b+864, m8, m9, na, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[537]))) = cR
	if cR == 0 {
		goto a
	}
	u = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = nd
	ne = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = ne
	nf = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = nh
	ni = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[32])))
	nk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[318])))
	nl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[540])))
	qS = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[541])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = qS
	cS = Fn11269(m, b+88, b+864, nj, nk, nl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[542]))) = cS
	if cS == 0 {
		goto a
	}
	v = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = nn
	no = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = no
	np = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = ns
	nt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[32])))
	nu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[544])))
	nv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[545])))
	qT = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[546])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = qT
	cT = Fn11269(m, b+80, b+864, nt, nu, nv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[547]))) = cT
	if cT == 0 {
		goto a
	}
	G = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[548])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = ny
	nz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[549])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = nA
	qU = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[550])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = qU
	nB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[32])))
	nC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[551])))
	nD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[552])))
	cU = Fn11269(m, b+72, b+864, nB, nC, nD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[553]))) = cU
	if cU == 0 {
		goto a
	}
	a6 = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = nE
	qV = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qV
	nF = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[32])))
	nG = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[555])))
	nH = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[556])))
	cV = Fn11269(m, b+64, b+864, nF, nG, nH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[557]))) = cV
	if cV == 0 {
		goto a
	}
	aD = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = nJ
	qW = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = qW
	nK = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[32])))
	nL = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[290])))
	nM = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[559])))
	cW = Fn11269(m, b+56, b+864, nK, nL, nM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[560]))) = cW
	if cW == 0 {
		goto a
	}
	d = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = nO
	nP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = nP
	qX = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+876)) = qX
	nQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = nR
	nS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = nS
	nT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[561])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = nU
	nV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = nV
	nW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = nW
	nX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = nX
	nY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = nY
	nZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+920)) = nZ
	n0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+924)) = n0
	n1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[564])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = n1
	n2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[565])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[566])))
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[567])))
	*(*int32)(unsafe.Add(a, uint32(b)+940)) = n4
	n5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = n5
	qY = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(a, uint32(b)+948)) = qY
	n6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[569])))
	n8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[570])))
	n9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	qZ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = qZ
	cX = Fn11269(m, b+48, b+864, n9, n8, n7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[572]))) = cX
	if cX == 0 {
		goto a
	}
	aE = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = ob
	q0 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[573])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q0
	oc = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[32])))
	od = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[574])))
	oe = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[575])))
	cY = Fn11269(m, b+40, b+864, oc, od, oe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[576]))) = cY
	if cY == 0 {
		goto a
	}
	z = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = of
	og = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = og
	oh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = oh
	oi = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = oi
	oj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = oj
	ok = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = ok
	q1 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[578])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q1
	ol = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[32])))
	om = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[93])))
	on = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[579])))
	cZ = Fn11269(m, b+32, b+864, ol, om, on, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[580]))) = cZ
	if cZ == 0 {
		goto a
	}
	g = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[581])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = op
	oq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[582])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[583])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = or
	os = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[584])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[585])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = ot
	ou = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[586])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = ow
	ox = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[587])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = ox
	oy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[588])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = oy
	oz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = oz
	oA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[523])))
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = oB
	oC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[589])))
	*(*int32)(unsafe.Add(a, uint32(b)+920)) = oC
	q2 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[590])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q2
	oD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	oE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[591])))
	oF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[592])))
	c0 = Fn11269(m, b+24, b+864, oD, oE, oF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[593]))) = c0
	if c0 == 0 {
		goto a
	}
	k = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[581])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[582])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = oJ
	q3 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[595])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = q3
	oK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[596])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = oK
	oL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[597])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = oL
	oM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[598])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[599])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[600])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = oO
	oP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[601])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = oP
	oQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[587])))
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = oR
	q4 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[603])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q4
	oS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	oT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[604])))
	oU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[605])))
	c1 = Fn11269(m, b+16, b+864, oS, oT, oU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[606]))) = c1
	if c1 == 0 {
		goto a
	}
	h = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[607])))
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[609])))
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[610])))
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = oY
	oZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[611])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = oZ
	o0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = o0
	o1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = o2
	o3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[612])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = o4
	o5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[614])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = o5
	o6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[615])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = o6
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = c2
	o7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+920)) = o7
	o8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+924)) = o8
	q5 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[616])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q5
	o9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	pa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[617])))
	pb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[618])))
	c3 = Fn11269(m, b+8, b+864, o9, pa, pb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[619]))) = c3
	if c3 == 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		a7 = 0
		goto b
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	ba = 0
	if c5 == ba {
		c8 = ba
		goto c
	}
	a7 = ba
b:
	m.G0 = b + 960
	return a7
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a7 = c8
	goto b
a:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		a7 = bc
		goto b
	}
	bb = -1
	c7 = c6 + bb
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	if c7 != 0 {
		a7 = bb
		goto b
	}
	c8 = bb
	goto c
}
func Fn11503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, v3, b, v4, iQ, v5, iR, v6, v7, a8, iS, aq, iT, v8, fZ, v9 int32
	var cU, iU, iV, wa, wb, wc, iW, ar, wd, iX, we, iY, wf, wg, c, as int32
	var iZ, i0, i1, i2, aM, aN, i3, aO, i, i4, h, e, f, g, k, l int32
	var at, au, i5, i6, i7, i8, wh, wi, wj, wk, wl, wm, wn, co, f0, wo int32
	var wp, f1, cV, i9, ja, f2, f3, f4, jb, jc, eh, aP, ei, wq, wr, ws int32
	var J, jd, je, jf, jg, f5, jh, ji, jj, jk, wt, wu, jl, jm, f6, jn int32
	var wv, jo, ej, jp, jq, cW, ww, wx, wy, wz, jr, js, jt, wA, wB, wC int32
	var f7, ju, cX, jv, cY, jw, jx, S, jy, jz, wD, f8, f9, cZ, jA, wE int32
	var wF, jB, jC, jD, jE, d, j, jF, jG, jH, jI, jJ, jK, wG, wH, cp int32
	var ga, jL, jM, jN, wI, wJ, wK, wL, wM, wN, wO, wP, jO, jP, jQ, jR int32
	var jS, wQ, jT, cq, av, jU, gb, jV, jW, jX, gc, jY, jZ, j0, wR, wS int32
	var j1, j2, wT, wU, aw, wV, wW, wX, aQ, j3, gd, ge, wY, wZ, w0, j4 int32
	var w1, w2, j5, j6, j7, j8, j9, cr, ka, kb, kc, kd, ke, gf, w3, w4 int32
	var gg, c0, kf, kg, gh, gi, gj, kh, ki, ek, c1, el, w5, cs, kj, kk int32
	var gk, kl, km, kn, ko, gl, kp, kq, w6, kr, ks, w7, w8, w9, xa, xb int32
	var kt, gm, xc, ku, kv, xd, xe, xf, kw, xg, xh, ct, gn, kx, ky, kz int32
	var xi, xj, xk, xl, xm, xn, xo, xp, kA, kB, xq, a9, xr, xs, kC, gp int32
	var kD, xt, xu, c2, gq, kE, kF, kG, xv, xw, xx, xy, xz, xA, xB, xC int32
	var kH, kI, xD, cu, kJ, gr, xE, c3, xF, xG, c4, kK, kL, xH, al, kM int32
	var kN, xI, xJ, xK, xL, xM, gs, kO, kP, kQ, kR, kS, N, xN, gt, ba int32
	var xO, kT, gu, kU, gv, kV, xP, cv, ax, ay, kW, kX, kY, kZ, xQ, xR int32
	var xS, xT, xU, xV, xW, cw, em, xX, xY, gw, cx, k0, k1, gx, gy, k2 int32
	var k3, bb, en, eo, xZ, x0, x1, x2, ep, k4, k5, k6, k7, k8, k9, la int32
	var K, lb, x3, x4, lc, ld, eq, le, x5, lf, gz, lg, lh, c5, gA, x6 int32
	var x7, x8, x9, li, lj, lk, ya, yb, yc, c6, ll, gB, lm, c7, ln, lo int32
	var lp, lq, gC, lr, yd, gD, aR, ye, ls, lt, gE, lu, lv, lw, yf, lx int32
	var ly, yg, yh, yi, yj, yk, yl, gF, lz, lA, lB, lC, lD, lE, lF, lG int32
	var D, c8, lH, lI, lJ, lK, aS, lL, lM, ym, lN, lO, yn, yo, yp, yq int32
	var lP, yr, gG, lQ, lR, lS, lT, ys, yt, yu, yv, yw, yx, yy, af, lU int32
	var lV, lW, yz, yA, L, lX, gH, lY, lZ, l2, l3, l4, l5, yB, yC, yD int32
	var yE, l6, l7, l8, l9, yF, gI, yG, c9, ma, mb, yH, yI, yJ, gJ, yK int32
	var yL, er, O, mc, md, me, gK, yM, yN, aT, mf, yO, yP, da, mg, mh int32
	var mi, mj, mk, ml, aU, yQ, yR, es, et, mm, mn, mo, mp, mq, db, cy int32
	var mr, bc, ms, mt, mu, mv, mw, yS, mx, yT, my, yU, yV, mz, mA, mB int32
	var mC, mD, dc, cz, cA, mE, mF, mG, mH, mI, mJ, bd, be, dd, de, df int32
	var dg, yW, eu, ev, ew, ex, ey, mK, ez, eA, eB, eC, eD, eE, mL, mM int32
	var bf, bg, bh, bi, bj, eF, eG, eH, eI, eJ, az, mN, eK, mO, mP, mQ int32
	var eL, mR, mS, eM, mT, mU, aV, gL, mV, cB, mW, cC, mX, aA, B, mY int32
	var yX, gM, yY, dh, mZ, m0, yZ, y0, y1, gN, eN, y2, m1, y3, m2, y4 int32
	var y5, E, gO, m3, m4, y6, y7, y8, y9, m5, za, m6, gP, m7, gQ, gR int32
	var m8, m9, gS, na, zb, di, nb, gT, gU, nc, zc, nd, gV, cD, zd, ze int32
	var zf, eO, gW, ne, gX, nf, zg, ng, gY, nh, zh, ni, dj, gZ, zi, eP int32
	var nj, nk, zj, zk, eQ, nl, nm, nn, no, np, nq, eR, nr, cE, ns, nt int32
	var nu, zl, g0, zm, dk, nv, nw, zn, zo, zp, nx, aB, zq, zr, g1, dl int32
	var ny, nz, g2, g3, nA, nB, bk, eS, eT, zs, zt, zu, dm, eU, nC, nD int32
	var nE, nF, nG, nH, nI, dn, eV, eW, nJ, nK, g4, nL, aC, zv, nM, nN int32
	var nO, g5, nP, do, nQ, g6, nR, zw, bl, aW, zx, nS, zy, zz, zA, zB int32
	var zC, g7, nT, nU, g8, zD, nV, g9, nW, zE, zF, ha, nX, cF, nY, nZ int32
	var zG, hb, zH, dp, n0, n1, zI, zJ, zK, hc, eX, zL, zM, hd, dq, n2 int32
	var n3, he, hf, hg, n4, n5, eY, aX, eZ, zN, zO, zP, dr, n6, n7, hh int32
	var n8, n9, oa, ob, oc, od, ds, e0, e1, oe, of, hi, og, aD, zQ, oh int32
	var oi, oj, hj, ok, dt, ol, hk, om, cG, hl, cH, on, oo, op, e2, oq int32
	var or, os, ot, ou, ov, cI, e3, e4, zR, zS, e5, ow, ox, oy, oz, oA int32
	var oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ int32
	var cJ, hm, cK, oR, oS, oT, e6, oU, oV, oW, oX, oY, oZ, cL, e7, e8 int32
	var zT, zU, e9, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, pc int32
	var pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, bm int32
	var bn, bo, bp, bq, br, bs, du, ps, pt, bt, pu, fa, pv, pw, px, py int32
	var pz, pA, pB, pC, hn, zV, dv, zW, dw, pD, pE, zX, pF, pG, pH, zY int32
	var zZ, z0, z1, z2, ho, pI, pJ, pK, z, pL, pM, A, z3, hp, bu, z4 int32
	var pN, hq, pO, hr, pP, z5, cM, aE, aF, z6, pQ, z7, pR, z8, z9, F int32
	var fb, pS, Aa, bv, Ab, pT, pU, Ac, Ad, Ae, fc, hs, pV, pW, pX, pY int32
	var dx, pZ, p0, ht, hu, hv, Af, Ag, hw, p1, Ah, Ai, hx, Aj, Ak, hy int32
	var p2, bw, p3, p4, G, Al, bx, Am, p5, p6, p7, An, Ao, Ap, fd, hz int32
	var p8, p9, qa, qb, qc, Aq, Ar, hA, As, dy, qd, qe, hB, hC, hD, At int32
	var Au, qf, qg, Av, Aw, am, aY, qh, qi, qj, Ax, hE, qk, Ay, Az, P int32
	var ql, qm, qn, qo, qp, qq, AA, AB, AC, AD, AE, AF, AG, dz, AH, AI int32
	var cN, cO, qr, qs, hF, hG, qt, qu, aZ, fe, by, ff, AJ, AK, AL, qv int32
	var qw, qx, qy, qz, qA, bz, qB, AM, AN, qC, AO, fg, qD, qE, hH, hI int32
	var AP, AQ, AR, AS, qF, qG, qH, qI, qJ, AT, AU, AV, dA, qK, hJ, hK int32
	var qL, qM, qN, ag, hL, qO, qP, qQ, AW, qR, dB, AX, AY, qS, qT, a0 int32
	var AZ, qU, A0, qV, A1, qW, qX, qY, qZ, A2, q0, q1, A3, A4, A5, A6 int32
	var q2, q3, q4, q5, q6, q7, q8, A7, A8, A9, Ba, Bb, q9, Bc, Bd, hM int32
	var ra, rb, R, a1, Be, rc, Bf, rd, Bg, Bh, H, re, Bi, bA, Bj, rf int32
	var rg, rh, Bk, Bl, Bm, fh, hN, ri, rj, rk, rl, rm, Bn, Bo, hO, Bp int32
	var dC, rn, ro, hP, hQ, hR, Bq, Br, rp, rq, Bs, Bt, an, a2, rr, rs int32
	var rt, Bu, hS, ru, Bv, Bw, fi, rv, rw, rx, ry, rz, rA, Bx, By, Bz int32
	var BA, BB, BC, BD, hT, hU, BE, BF, cP, dD, rB, rC, hV, hW, rD, rE int32
	var bB, fj, fk, fl, BG, BH, BI, fm, rF, rG, hX, rH, rI, rJ, rK, bC int32
	var rL, BJ, BK, rM, BL, hY, rN, rO, hZ, h0, BM, BN, BO, BP, rP, rQ int32
	var rR, rS, BQ, BR, BS, h1, rT, h2, rU, dE, h3, rV, ah, h4, rW, rX int32
	var rY, BT, rZ, dF, BU, BV, r0, r1, r2, r3, r4, r5, r6, r7, BW, r8 int32
	var r9, BX, BY, BZ, sa, sb, sc, sd, se, ao, dG, sf, B0, sg, B1, sh int32
	var B2, B3, si, sj, sk, sl, sm, sn, B4, B5, B6, B7, B8, so, B9, Ca int32
	var h5, sp, sq, Q, bD, Cb, sr, Cc, ss, Cd, Ce, I, Cf, bE, Cg, st int32
	var su, sv, Ch, Ci, Cj, fn, h6, sw, sx, sy, sz, sA, Ck, Cl, h7, sB int32
	var Cm, dH, sC, sD, h8, h9, ia, Cn, Co, sE, sF, Cp, Cq, ap, a3, sG int32
	var sH, sI, Cr, ib, sJ, Cs, Ct, a4, sK, sL, sM, sN, sO, sP, Cu, Cv int32
	var Cw, Cx, Cy, Cz, CA, dI, bF, CB, CC, fo, ic, sQ, sR, sS, sT, cQ int32
	var sU, dJ, sV, CD, CE, CF, sW, sX, sY, sZ, s0, s1, id, s2, bG, s3 int32
	var CG, CH, s4, CI, fp, s5, s6, ie, ig, CJ, CK, CL, CM, s7, s8, s9 int32
	var ta, CN, CO, CP, dK, tb, dL, ih, tc, ai, ii, td, te, tf, CQ, tg int32
	var dM, th, CR, CS, ti, tj, tk, tl, tm, tn, to, CT, tp, CU, CV, CW int32
	var tq, tr, ts, tt, tu, aG, dN, tv, CX, tw, CY, tx, CZ, C0, ty, tz int32
	var tA, tB, dO, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO int32
	var T, U, V, W, X, Y, tP, C1, C2, cR, ij, tQ, tR, tS, C3, C4 int32
	var C5, C6, C7, C8, C9, Da, tT, tU, Db, bH, tV, tW, ik, Dc, tX, dP int32
	var Dd, dQ, tY, tZ, De, Df, Dg, Dh, Di, il, t0, t1, t2, t3, t4, fq int32
	var fr, fs, im, in, t5, bI, bJ, bK, t6, ft, fu, io, ip, iq, ir, is int32
	var it, iu, Z, aa, ab, ac, aH, aI, aJ, ad, aK, fv, t7, t8, t9, ua int32
	var ub, bL, iv, uc, iw, fw, ud, ue, uf, fx, ug, uh, fy, ui, uj, a5 int32
	var bM, ix, uk, dR, ul, a6, um, Dj, iy, Dk, dS, un, uo, Dl, Dm, Dn int32
	var up, aL, Do, uq, Dp, ur, Dq, Dr, C, us, ut, aj, Ds, Dt, Du, Dv int32
	var uu, Dw, uv, iz, uw, iA, iB, ux, uy, iC, uz, Dx, dT, uA, iD, iE int32
	var uB, Dy, uC, iF, cS, Dz, DA, DB, fz, iG, uD, iH, uE, DC, uF, iI int32
	var uG, DD, uH, dU, iJ, DE, fA, uI, uJ, uK, fB, DF, DG, fC, uL, uM int32
	var uN, uO, uP, uQ, bN, fD, DH, iK, DI, dV, uR, uS, DJ, DK, DL, uT int32
	var ak, uU, DM, DN, DO, uV, DP, DQ, iL, DR, uW, dW, DS, DT, iM, iN int32
	var uX, uY, uZ, u0, cT, dX, u1, u2, DU, u3, u4, u5, u6, u7, u8, dY int32
	var iO, DV, u9, va, dZ, d0, d1, d2, d3, vb, fE, vc, vd, ve, vf, vg int32
	var vh, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, vi int32
	var vj, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, vk, vl int32
	var vm, vn, DW, vo, vp, DX, DY, DZ, fF, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, vq, vr, fG, a7, n, o, p, y, q, r int32
	var s, t, u, v, w, x, fH, vs, vt, fI, vu, vv, fJ, vw, vx, fK int32
	var vy, vz, vA, iP, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW int32
	var vB, vC, fX, fY, cf, cg, ch, ci, cj, ck, cl, cm, cn, vD, vE, vF int32
	var vG, vH, vI, vJ, vK, vL, vM, vN, vO, vP, vQ, vR, vS, vT, vU int32
	var D0, D1, vV, vW, D2, D3, vX, vY, D4, D5, vZ, v0, D6, D7, v1, v2 int64
	var D8, D9, Ea, Eb, Ec, Ed, Ee float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wl, wz, wC, xM, xU, x9, yc, yi, yw, zk, zS, zU, z2, AE, AS, AV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = A5, Bb, BB, BP, BS, BZ, B8, Cy, CM, CP, CW, Di, DG, DO, DZ
	ae = 0
	v3 = m.G0
	b = v3 - 496
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = ae
	v4 = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[30])))
	v5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(v5)+72))
	if iR == ae {
		goto dL
	}
	v6 = m.T0[iR].(func(*base.Module, int32, int32) int32)(m, l0, iQ)
	a = m.M
	a8 = v6
dM:
	iS = 0
	if a8 != 0 {
		goto dN
	}
	aq = 0
	n = b
	o = aq
	p = iS
	y = 580
	q = aq
	r = aq
	s = aq
	t = aq
	u = aq
	v = aq
	w = aq
	x = aq
a:
	fH = *(*int32)(unsafe.Add(a, uint32(n)+492))
	if fH == 0 {
		goto P
	}
	vs = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < vs {
		goto P
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = vt
	if vt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
P:
	fI = *(*int32)(unsafe.Add(a, uint32(n)+488))
	if fI == 0 {
		goto Q
	}
	vu = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < vu {
		goto Q
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = vv
	if vv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
Q:
	fJ = *(*int32)(unsafe.Add(a, uint32(n)+484))
	if fJ == 0 {
		goto R
	}
	vw = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < vw {
		goto R
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = vx
	if vx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
R:
	fK = *(*int32)(unsafe.Add(a, uint32(n)+460))
	if fK == 0 {
		goto S
	}
	vy = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < vy {
		goto S
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = vz
	if vz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
S:
	vA = m.G1
	Fn11252(m, vA+68187, y, vA+2891)
	a = m.M
	iP = 0
	if o == iP {
		fX = n
		fY = iP
		cf = p
		cg = q
		ch = r
		ci = s
		cj = t
		ck = u
		cl = v
		cm = w
		cn = x
		goto T
	}
	fL = n
	fM = iP
	fN = o
	fO = p
	fP = q
	fQ = r
	fR = s
	fS = t
	fT = u
	fU = v
	fV = w
	fW = x
dO:
	vB = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < vB {
		fX = fL
		fY = fM
		cf = fO
		cg = fP
		ch = fQ
		ci = fR
		cj = fS
		ck = fT
		cl = fU
		cm = fV
		cn = fW
		goto T
	}
	vC = vB + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = vC
	if vC != 0 {
		fX = fL
		fY = fM
		cf = fO
		cg = fP
		ch = fQ
		ci = fR
		cj = fS
		ck = fT
		cl = fU
		cm = fV
		cn = fW
		goto T
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
	fX = fL
	fY = fM
	cf = fO
	cg = fP
	ch = fQ
	ci = fR
	cj = fS
	ck = fT
	cl = fU
	cm = fV
	cn = fW
T:
	if cn == 0 {
		goto U
	}
	vD = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < vD {
		goto U
	}
	vE = vD + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = vE
	if vE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
U:
	if cm == 0 {
		goto V
	}
	vF = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < vF {
		goto V
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = vG
	if vG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
V:
	if cl == 0 {
		goto W
	}
	vH = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < vH {
		goto W
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = vI
	if vI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
W:
	if ck == 0 {
		goto X
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < vJ {
		goto X
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = vK
	if vK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
X:
	if cj == 0 {
		goto Y
	}
	vL = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < vL {
		goto Y
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = vM
	if vM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
Y:
	if ci == 0 {
		goto Z
	}
	vN = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < vN {
		goto Z
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = vO
	if vO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
Z:
	if ch == 0 {
		goto aa
	}
	vP = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < vP {
		goto aa
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = vQ
	if vQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aa:
	if cg == 0 {
		goto ab
	}
	vR = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < vR {
		goto ab
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = vS
	if vS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ab:
	if cf == 0 {
		goto ac
	}
	vT = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < vT {
		goto ac
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = vU
	if vU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ac:
	m.G0 = fX + 496
	return fY
dL:
	v7 = m.Env.PyObject_GetAttr(m, l0, iQ)
	a = m.M
	a8 = v7
	goto dM
dN:
	iT = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[620])))
	fZ = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[621])))
	v9 = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	cU = m.Env.X_PyDict_GetItem_KnownHash(m, v8, fZ, v9)
	a = m.M
	if cU == 0 {
		goto dP
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < iU {
		ar = cU
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = iU + 1
	ar = cU
bA:
	wd = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[200])))
	we = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(we)+72))
	if iY == 0 {
		goto dQ
	}
	wf = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, ar, iX)
	a = m.M
	c = wf
dR:
	if c != 0 {
		goto dS
	}
	as = 0
	bO = b
	bP = as
	bQ = a8
	bR = as
	bS = 581
	bT = as
	bU = as
	bV = as
	bW = as
	bX = as
	bY = as
	bZ = as
	b0 = c
	b1 = ar
A:
	vi = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < vi {
		d4 = bO
		d5 = bP
		d6 = bQ
		d7 = bR
		d8 = bS
		d9 = bT
		ea = bU
		eb = bV
		ec = bW
		ed = bX
		ee = bY
		ef = bZ
		eg = b0
		goto ad
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = vj
	if vj != 0 {
		d4 = bO
		d5 = bP
		d6 = bQ
		d7 = bR
		d8 = bS
		d9 = bT
		ea = bU
		eb = bV
		ec = bW
		ed = bX
		ee = bY
		ef = bZ
		eg = b0
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	d4 = bO
	d5 = bP
	d6 = bQ
	d7 = bR
	d8 = bS
	d9 = bT
	ea = bU
	eb = bV
	ec = bW
	ed = bX
	ee = bY
	ef = bZ
	eg = b0
ad:
	if d5 == 0 {
		n = d4
		o = d6
		p = d7
		y = d8
		q = d9
		r = ea
		s = eb
		t = ec
		u = ed
		v = ee
		w = ef
		x = eg
		goto a
	}
	b2 = d4
	b3 = d5
	b4 = d6
	b5 = d7
	b6 = d8
	b7 = d9
	b8 = ea
	b9 = eb
	ca = ec
	cb = ed
	cc = ee
	cd = ef
	ce = eg
B:
	vq = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < vq {
		n = b2
		o = b4
		p = b5
		y = b6
		q = b7
		r = b8
		s = b9
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		goto a
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = vr
	if vr != 0 {
		n = b2
		o = b4
		p = b5
		y = b6
		q = b7
		r = b8
		s = b9
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		goto a
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	n = b2
	o = b4
	p = b5
	y = b6
	q = b7
	r = b8
	s = b9
	t = ca
	u = cb
	v = cc
	w = cd
	x = ce
	goto a
bB:
	a7 = 0
	n = b
	o = a8
	p = iS
	y = 581
	q = a7
	r = a7
	s = a7
	t = a7
	u = a7
	v = a7
	w = a7
	x = a7
	goto a
dP:
	iV = m.Env.PyErr_Occurred(m)
	a = m.M
	if iV == 0 {
		goto dT
	}
	wa = m.G17
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	wc = m.Env.PyErr_GivenExceptionMatches(m, iV, wb)
	a = m.M
	if wc == 0 {
		goto bB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dT:
	iW = Fn11271(m, fZ)
	a = m.M
	if iW == 0 {
		goto bB
	}
	ar = iW
	goto bA
dQ:
	wg = m.Env.PyObject_GetAttr(m, ar, iX)
	a = m.M
	c = wg
	goto dR
C:
	n = b
	o = i
	p = h
	y = fG
	q = e
	r = f
	s = g
	t = k
	u = l
	v = at
	w = au
	x = c
	goto a
bC:
	fG = 583
	goto C
D:
	b2 = b
	b3 = J
	b4 = i
	b5 = h
	b6 = fF
	b7 = e
	b8 = f
	b9 = g
	ca = k
	cb = l
	cc = at
	cd = au
	ce = c
	goto B
bD:
	vl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < vl {
		goto bE
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = vm
	if vm != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bE:
	vn = 583
	DW = Fn11413(m)
	a = m.M
	if DW != 0 {
		fG = vn
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = vk
	vo = m.G1
	if f9 != 0 {
		goto dU
	}
	vp = 21592
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = vo + vp
	DX = m.G35
	DY = *(*int32)(unsafe.Add(a, uint32(DX)))
	DZ = m.Env.PyErr_Format(m, DY, vo+44210, b+416)
	a = m.M
	fG = vn
	goto C
dS:
	iZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iZ {
		goto bF
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = i0
	if i0 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bF:
	i1 = 582
	i2 = m.Env.PyObject_Size(m, a8)
	a = m.M
	if i2 == -1 {
		aM = 0
		n = b
		o = a8
		p = aM
		y = i1
		q = aM
		r = aM
		s = aM
		t = aM
		u = aM
		v = aM
		w = aM
		x = c
		goto a
	}
	aN = b + 468
	i3 = b + 432
	aO = 0
	i = a8
	i4 = i2
	h = aO
	e = aO
	f = aO
	g = aO
	k = aO
	l = aO
	at = aO
	au = aO
dW:
	if i4 < 4 {
		goto dX
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i5 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i5 + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = c
	i6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+56))
	if i7 == 0 {
		goto dZ
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	if i8 != 0 {
		goto d0
	}
dZ:
	wh = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = wh
	wi = m.G1
	wj = m.G15
	wk = *(*int32)(unsafe.Add(a, uint32(wj)))
	wl = m.Env.PyErr_Format(m, wk, wi+60018, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	fG = 583
	goto C
bG:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if fw == 0 {
		goto ae
	}
	ud = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < ud {
		goto ae
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = ue
	if ue != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
ae:
	uf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = uf
	fx = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if fx == uf {
		goto af
	}
	ug = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < ug {
		goto af
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = uh
	if uh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
af:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if fy == 0 {
		goto ag
	}
	ui = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < ui {
		goto ag
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = uj
	if uj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
ag:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+88))
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = a5
	if a5 == bM {
		a6 = bM
		goto bH
	}
	ix = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ix
	uk = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < uk {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = uk + 1
d1:
	dR = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dR
	if dR == 0 {
		a6 = bM
		goto bH
	}
	ul = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < ul {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = ul + 1
d2:
	a6 = dR
bH:
	um = m.G1
	Dj = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[620])))
	iy = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[621])))
	Dk = *(*int32)(unsafe.Add(a, uint32(iy)+12))
	dS = m.Env.X_PyDict_GetItem_KnownHash(m, Dj, iy, Dk)
	a = m.M
	if dS == 0 {
		goto d3
	}
	un = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < un {
		aL = dS
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = un + 1
	aL = dS
bI:
	Do = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[622])))
	Dp = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ur = *(*int32)(unsafe.Add(a, uint32(Dp)+72))
	if ur == 0 {
		goto d4
	}
	Dq = m.T0[ur].(func(*base.Module, int32, int32) int32)(m, aL, uq)
	a = m.M
	C = Dq
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = C
	if C != 0 {
		goto d6
	}
	d1 = aL
	d2 = 601
	d3 = 0
ah:
	vb = *(*int32)(unsafe.Add(a, uint32(uc)))
	fE = *(*int32)(unsafe.Add(a, uint32(vb)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = cM
	if fE == 0 {
		goto ai
	}
	vc = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < vc {
		goto ai
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = vd
	if vd != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
ai:
	if aF == 0 {
		goto aj
	}
	ve = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ve {
		goto aj
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = vf
	if vf != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aj:
	if aE == 0 {
		goto ak
	}
	vg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < vg {
		goto ak
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = vh
	if vh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ak:
	if d3 == 0 {
		d4 = b
		d5 = d1
		d6 = i
		d7 = h
		d8 = d2
		d9 = e
		ea = f
		eb = g
		ec = bL
		ed = iv
		ee = d
		ef = j
		eg = c
		goto ad
	}
	bO = b
	bP = d1
	bQ = i
	bR = h
	bS = d2
	bT = e
	bU = f
	bV = g
	bW = bL
	bX = iv
	bY = d
	bZ = j
	b0 = c
	b1 = d3
	goto A
c:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if fv == 0 {
		goto al
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < t7 {
		goto al
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = t8
	if t8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
al:
	t9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = t9
	if ad == t9 {
		goto am
	}
	ua = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ua {
		goto am
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ub
	if ub != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
am:
	bL = aJ
	iv = aH
	uc = aI
	iw = aK
	goto bG
b:
	aH = Z
	aI = A + 92
	aJ = aa
	ad = ab
	aK = ac
	goto c
bJ:
	Z = z
	aa = k
	ab = 0
	ac = pS
	goto b
an:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	bL = ir
	iv = is
	uc = it
	iw = iu
	goto bG
ao:
	ir = io
	is = ip
	it = A + 92
	iu = iq
	goto an
E:
	Z = R
	aa = fi
	ab = ft
	ac = fu
	goto b
bK:
	ft = 0
	fu = hU
	goto E
bL:
	ft = t6
	fu = hU
	goto E
e:
	aH = R
	aI = bI
	aJ = fi
	ad = bJ
	aK = bK
	goto c
bM:
	Z = Q
	aa = bD
	ab = t5
	ac = 598
	goto b
ap:
	Z = Q
	aa = a4
	ab = im
	ac = in
	goto b
F:
	aH = Q
	aI = fq
	aJ = a4
	ad = fr
	aK = fs
	goto c
d7:
	n = b
	o = dQ
	p = T
	y = i1
	q = U
	r = V
	s = W
	t = X
	u = Y
	v = d
	w = j
	x = c
	goto a
aq:
	jU = m.Env.PyObject_Size(m, i)
	a = m.M
	if jU != -1 {
		goto d8
	}
	b2 = b
	b3 = av
	b4 = i
	b5 = h
	b6 = 584
	b7 = e
	b8 = f
	b9 = g
	ca = k
	cb = l
	cc = d
	cd = j
	ce = c
	goto B
m:
	if cq != 0 {
		av = cq
		goto aq
	}
	n = b
	o = i
	p = h
	y = 584
	q = e
	r = f
	s = g
	t = k
	u = l
	v = d
	w = j
	x = c
	goto a
bN:
	fL = b
	fM = jT
	fN = i
	fO = h
	fP = e
	fQ = f
	fR = g
	fS = k
	fT = l
	fU = at
	fV = au
	fW = c
	goto dO
d9:
	jR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if jM != 0 {
		goto ea
	}
	jS = jR
eb:
	wQ = m.Env.PyLong_FromLong(m, jS+4)
	a = m.M
	cq = wQ
	goto m
dX:
	jO = m.G5
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < jP {
		jT = jO
		goto bN
	}
	jQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jP + 1
	jT = jQ
	goto bN
d0:
	wm = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[623])))
	co = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, i, wn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = co
	if co == 0 {
		goto bC
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	wo = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	wp = m.G28
	if wo == wp {
		goto ec
	}
	eh = -2147483646
	aP = 0
	ei = aN
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = co
	wq = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[624])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = wr
	ws = *(*int32)(unsafe.Add(a, uint32(b)+492))
	J = Fn11261(m, ws, ei, eh)
	a = m.M
	if aP == 0 {
		goto as
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jd {
		goto as
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = je
	if je != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
as:
	jf = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jf {
		goto bO
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jg
	if jg != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	jh = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < jh {
		goto bP
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = ji
	if ji != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
bP:
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = jj
	if J == jj {
		goto bC
	}
	jk = *(*int32)(unsafe.Add(a, uint32(J)+4))
	wt = m.G29
	if jk == wt {
		goto ed
	}
	wu = m.G12
	if jk != wu {
		goto ee
	}
	jl = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if jl != 2 {
		cW = jl
		goto bQ
	}
	jm = *(*int32)(unsafe.Add(a, uint32(J)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(jm)))
	jn = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < jn {
		jo = jm
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = jn + 1
	wv = *(*int32)(unsafe.Add(a, uint32(J)+12))
	jo = wv
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f6
	ej = *(*int32)(unsafe.Add(a, uint32(jo)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < jp {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = jp + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ej
	cY = ej
bR:
	jw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jw {
		d = cY
		goto G
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jx
	if jx == 0 {
		jD = J
		jE = cY
		goto bS
	}
	d = cY
G:
	j = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if au == 0 {
		goto at
	}
	jF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jF {
		goto at
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jG
	if jG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
at:
	jH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = jH
	if at == jH {
		goto au
	}
	jI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jI {
		goto au
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jJ
	if jJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	jK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	wG = m.G25
	wH = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[625])))
	if jK != wG {
		goto eh
	}
	ga = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ga&1 == 0 {
		goto ei
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jL {
		av = cp
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = jL + 1
	av = cp
	goto aq
ec:
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < i9 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = i9 + 1
ej:
	ja = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < ja {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = ja + 1
ek:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f1
	f3 = 3
	f4 = b + 464
	jb = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < jb {
		eh = f3
		aP = cV
		ei = f4
		goto ar
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = jc
	if jc != 0 {
		eh = f3
		aP = cV
		ei = f4
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
	eh = f3
	aP = cV
	ei = f4
	goto ar
bS:
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
	d = jE
	goto G
ee:
	S = m.Env.PyObject_GetIter(m, J)
	a = m.M
	if S != 0 {
		goto el
	}
	fF = 583
	goto D
em:
	f7 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f7
	ju = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < ju {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = ju + 1
en:
	cX = *(*int32)(unsafe.Add(a, uint32(J)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cX
	jv = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < jv {
		cY = cX
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = jv + 1
	cY = cX
	goto bR
bQ:
	if cW < 3 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 2
	ww = m.G1
	wx = m.G35
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	wz = m.Env.PyErr_Format(m, wy, ww+102482, b+384)
	a = m.M
	fF = 583
	goto D
ed:
	jq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if jq == 2 {
		goto em
	}
	cW = jq
	goto bQ
eo:
	jr = 583
	if cW < 0 {
		fF = jr
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cW
	js = m.G1
	if cW == 1 {
		goto ep
	}
	jt = 21592
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = js + jt
	wA = m.G35
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	wC = m.Env.PyErr_Format(m, wB, js+44210, b+400)
	a = m.M
	fF = jr
	goto D
ep:
	jt = 102944
	goto eq
el:
	jy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jy {
		goto bT
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jz
	if jz != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bT:
	wD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(wD)+112))
	f9 = m.T0[f8].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = f9
	if f9 == 0 {
		vk = 0
		goto bD
	}
	cZ = m.T0[f8].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cZ
	if cZ == 0 {
		vk = 1
		goto bD
	}
	jA = 0
	wE = m.T0[f8].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	wF = Fn11412(m, wE, 2)
	a = m.M
	if !(jA <= wF) {
		bO = b
		bP = jA
		bQ = i
		bR = h
		bS = 583
		bT = e
		bU = f
		bV = g
		bW = k
		bX = l
		bY = at
		bZ = au
		b0 = c
		b1 = S
		goto A
	}
	jB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jB {
		d = cZ
		goto G
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jC
	if jC != 0 {
		d = cZ
		goto G
	}
	jD = S
	jE = cZ
	goto bS
eh:
	wN = m.G22
	if jK != wN {
		goto er
	}
	D8 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	wO = m.Env.PyFloat_FromDouble(m, base.F64_add(D8, float64(4)))
	a = m.M
	cq = wO
	goto m
ei:
	jM = ga & 2
	jN = int32(uint32(ga) >> 3)
	if jN == 1 {
		goto d9
	}
	if jN != 2 {
		goto es
	}
	D0 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	D1 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	vV = D0<<30 | D1
	if jM != 0 {
		goto et
	}
	vW = vV
eu:
	wI = m.Env.PyLong_FromLongLong(m, vW+4)
	a = m.M
	cq = wI
	goto m
es:
	wJ = m.G25
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+48))
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	wM = m.T0[wL].(func(*base.Module, int32, int32) int32)(m, d, cp)
	a = m.M
	cq = wM
	goto m
et:
	vW = 0 - vV
	goto eu
er:
	wP = m.Env.PyNumber_Add(m, d, cp)
	a = m.M
	cq = wP
	goto m
ea:
	jS = 0 - jR
	goto eb
d8:
	gb = m.Env.PyLong_FromSsize_t(m, jU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gb
	if gb == 0 {
		b2 = b
		b3 = av
		b4 = i
		b5 = h
		b6 = 584
		b7 = e
		b8 = f
		b9 = g
		ca = k
		cb = l
		cc = d
		cd = j
		ce = c
		goto B
	}
	jV = Fn11451(m, av, gb)
	a = m.M
	if !(0 <= jV) {
		b2 = b
		b3 = av
		b4 = i
		b5 = h
		b6 = 584
		b7 = e
		b8 = f
		b9 = g
		ca = k
		cb = l
		cc = d
		cd = j
		ce = c
		goto B
	}
	jW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jW {
		goto bU
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jX
	if jX != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bU:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+488))
	jY = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < jY {
		goto bV
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = jZ
	if jZ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
bV:
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = j0
	if jV == j0 {
		goto ev
	}
	wR = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[626])))
	j1 = Fn11250(m, wS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = j1
	j2 = 585
	if j1 == 0 {
		n = b
		o = i
		p = h
		y = j2
		q = e
		r = f
		s = g
		t = k
		u = l
		v = d
		w = j
		x = c
		goto a
	}
	wT = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[627])))
	aw = m.Env.PyObject_Format(m, j, wU)
	a = m.M
	if aw == 0 {
		n = b
		o = i
		p = h
		y = j2
		q = e
		r = f
		s = g
		t = k
		u = l
		v = d
		w = j
		x = c
		goto a
	}
	wV = m.G1
	wW = Fn11504(m, d)
	a = m.M
	wX = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[448])))
	aQ = Fn11487(m, wW, wX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = aQ
	j3 = 585
	gd = 0
	if aQ == gd {
		bO = b
		bP = gd
		bQ = i
		bR = h
		bS = j3
		bT = e
		bU = f
		bV = g
		bW = k
		bX = l
		bY = d
		bZ = j
		b0 = c
		b1 = aw
		goto A
	}
	ge = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[628])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = wY
	wZ = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[629])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = wZ
	w0 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[630])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = w0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = aw
	j4 = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = aQ
	w1 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	w2 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	j5 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	j6 = 25
	j7 = 31
	j8 = 2
	j9 = 7
	cr = Fn11488(m, b+464, 5, w1+w2+28, j5<<(uint(j6)%32)>>(uint(j7)%32)+int32(uint32(j5)>>(uint(j8)%32))&j9|(j4<<(uint(j6)%32)>>(uint(j7)%32)+int32(uint32(j4)>>(uint(j8)%32))&j9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cr
	if cr == 0 {
		bO = b
		bP = gd
		bQ = i
		bR = h
		bS = j3
		bT = e
		bU = f
		bV = g
		bW = k
		bX = l
		bY = d
		bZ = j
		b0 = c
		b1 = aw
		goto A
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ka {
		goto bW
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kb
	if kb != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bW:
	kc = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kc {
		goto bX
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kd
	if kd != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bX:
	ke = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ke
	gf = *(*int32)(unsafe.Add(a, uint32(b)+492))
	w3 = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	w4 = m.G28
	if w3 != w4 {
		ek = -2147483647
		c1 = ke
		el = i3
		goto av
	}
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < kf {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = kf + 1
ew:
	kg = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < kg {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(gg))) = kg + 1
ex:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gg
	gi = 2
	gj = b + 428
	kh = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < kh {
		ek = gi
		c1 = c0
		el = gj
		goto av
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = ki
	if ki != 0 {
		ek = gi
		c1 = c0
		el = gj
		goto av
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
	ek = gi
	c1 = c0
	el = gj
av:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cr
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	cs = Fn11261(m, w5, el, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cs
	Fn11230(m, c1)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < kj {
		goto bY
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = kk
	if kk != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(b)+492))
	kl = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < kl {
		goto bZ
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = km
	if km != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
bZ:
	kn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = kn
	ko = 585
	if cs == kn {
		n = b
		o = i
		p = h
		y = ko
		q = e
		r = f
		s = g
		t = k
		u = l
		v = d
		w = j
		x = c
		goto a
	}
	gl = 0
	Fn11302(m, cs, gl, gl, gl)
	a = m.M
	kp = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kp {
		goto b0
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kq
	if kq != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	n = b
	o = i
	p = h
	y = ko
	q = e
	r = f
	s = g
	t = k
	u = l
	v = d
	w = j
	x = c
	goto a
ev:
	w6 = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[631])))
	if j == kr {
		goto b1
	}
	ks = *(*int32)(unsafe.Add(a, uint32(j)+4))
	w7 = m.G25
	if ks != w7 {
		goto ey
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if w8&-6 != 8 {
		goto ez
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	gm = base.B2i32(w9 == 1)
b2:
	if gm != 0 {
		goto b1
	}
ez:
	xc = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[632])))
	if j == ku {
		goto eA
	}
	kv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	xd = m.G25
	if kv != xd {
		goto eB
	}
	xe = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if xe&-6 != 8 {
		T = h
		U = e
		V = f
		W = g
		X = k
		Y = l
		goto d
	}
	xf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	gp = base.B2i32(xf == 28789)
b3:
	if gp == 0 {
		T = h
		U = e
		V = f
		W = g
		X = k
		Y = l
		goto d
	}
eA:
	kD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	xt = m.G25
	xu = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[625])))
	if kD != xt {
		goto eC
	}
	gq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gq&1 == 0 {
		goto eD
	}
	kE = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < kE {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = kE + 1
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = c2
eF:
	kJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(kJ)+56))
	if gr == 0 {
		goto b4
	}
	xE = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	if xE == 0 {
		goto b4
	}
	c3 = m.Env.PyLong_FromSsize_t(m, int32(4))
	a = m.M
	if c3 == 0 {
		goto aw
	}
	xF = *(*int32)(unsafe.Add(a, uint32(b)+492))
	xG = m.G5
	c4 = m.Env.PySlice_New(m, c3, xF, xG)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < kK {
		goto b5
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = kL
	if kL != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
b5:
	if c4 == 0 {
		goto aw
	}
	xH = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	al = m.T0[xH].(func(*base.Module, int32, int32) int32)(m, i, c4)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < kM {
		goto b6
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = kN
	if kN != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = al
	if al != 0 {
		goto eG
	}
	n = b
	o = i
	p = h
	y = 605
	q = e
	r = f
	s = g
	t = k
	u = l
	v = d
	w = j
	x = c
	goto a
d:
	tP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C1 = m.G25
	C2 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[625])))
	if tP != C1 {
		goto eH
	}
	ij = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ij&1 == 0 {
		goto eI
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < tQ {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = tQ + 1
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cR
	tV = cR
eK:
	tW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(tW)+56))
	if ik == 0 {
		goto b7
	}
	Dc = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	if Dc == 0 {
		goto b7
	}
	tX = m.G5
	dP = m.Env.PySlice_New(m, tV, tX, tX)
	a = m.M
	if dP == 0 {
		goto b8
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	dQ = m.T0[Dd].(func(*base.Module, int32, int32) int32)(m, i, dP)
	a = m.M
	tY = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < tY {
		goto b9
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = tZ
	if tZ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dQ
	if dQ != 0 {
		goto eL
	}
	n = b
	o = i
	p = T
	y = 621
	q = U
	r = V
	s = W
	t = X
	u = Y
	v = d
	w = j
	x = c
	goto a
ca:
	m.Env.X_Py_Dealloc(m, tO)
	a = m.M
	T = tI
	U = tJ
	V = tK
	W = tL
	X = tM
	Y = tN
	goto d
cb:
	pC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(pC)+56))
	if hn == 0 {
		goto cc
	}
	zV = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	if zV == 0 {
		goto cc
	}
	dv = m.Env.PyLong_FromSsize_t(m, int32(4))
	a = m.M
	if dv == 0 {
		goto ax
	}
	zW = m.G5
	dw = m.Env.PySlice_New(m, dv, pB, zW)
	a = m.M
	pD = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < pD {
		goto cd
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = pE
	if pE != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
cd:
	if dw == 0 {
		goto ax
	}
	zX = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	pF = m.T0[zX].(func(*base.Module, int32, int32) int32)(m, i, dw)
	a = m.M
	pG = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < pG {
		goto ce
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = pH
	if pH != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = pF
	if pF != 0 {
		goto eM
	}
	n = b
	o = i
	p = h
	y = 587
	q = e
	r = f
	s = g
	t = k
	u = l
	v = d
	w = j
	x = c
	goto a
eB:
	xr = m.G22
	if kv != xr {
		goto eN
	}
	Eb = *(*float64)(unsafe.Add(a, uint32(j)+8))
	gp = base.F64_eq(Eb, float64(28789))
	goto b3
b1:
	kw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	xg = m.G25
	xh = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[625])))
	if kw != xg {
		goto eO
	}
	gn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gn&1 == 0 {
		goto eP
	}
	kx = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kx {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = kx + 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ct
	pB = ct
	goto cb
ey:
	xa = m.G22
	if ks == xa {
		D9 = *(*float64)(unsafe.Add(a, uint32(j)+8))
		gm = base.F64_eq(D9, float64(1))
		goto b2
	}
	xb = m.Env.PyObject_RichCompare(m, j, kr, int32(2))
	a = m.M
	kt = Fn11425(m, xb)
	a = m.M
	if 0 <= kt {
		gm = kt
		goto b2
	}
	n = b
	o = i
	p = h
	y = 586
	q = e
	r = f
	s = g
	t = k
	u = l
	v = d
	w = j
	x = c
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = a9
	if a9 != 0 {
		pB = a9
		goto cb
	}
	n = b
	o = i
	p = h
	y = 587
	q = e
	r = f
	s = g
	t = k
	u = l
	v = d
	w = j
	x = c
	goto a
eR:
	kA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ky != 0 {
		goto eS
	}
	kB = kA
eT:
	xq = m.Env.PyLong_FromLong(m, kB+4)
	a = m.M
	a9 = xq
	goto n
eO:
	xn = m.G22
	if kw != xn {
		goto eU
	}
	Ea = *(*float64)(unsafe.Add(a, uint32(d)+8))
	xo = m.Env.PyFloat_FromDouble(m, base.F64_add(Ea, float64(4)))
	a = m.M
	a9 = xo
	goto n
eP:
	ky = gn & 2
	kz = int32(uint32(gn) >> 3)
	if kz == 1 {
		goto eR
	}
	if kz != 2 {
		goto eV
	}
	D2 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	D3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	vX = D2<<30 | D3
	if ky != 0 {
		goto eW
	}
	vY = vX
eX:
	xi = m.Env.PyLong_FromLongLong(m, vY+4)
	a = m.M
	a9 = xi
	goto n
eV:
	xj = m.G25
	xk = *(*int32)(unsafe.Add(a, uint32(xj)+48))
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	xm = m.T0[xl].(func(*base.Module, int32, int32) int32)(m, d, ct)
	a = m.M
	a9 = xm
	goto n
eW:
	vY = 0 - vX
	goto eX
eU:
	xp = m.Env.PyNumber_Add(m, d, ct)
	a = m.M
	a9 = xp
	goto n
eS:
	kB = 0 - kA
	goto eT
eN:
	xs = m.Env.PyObject_RichCompare(m, j, ku, int32(2))
	a = m.M
	kC = Fn11425(m, xs)
	a = m.M
	if 0 <= kC {
		gp = kC
		goto b3
	}
	n = b
	o = i
	p = h
	y = 604
	q = e
	r = f
	s = g
	t = k
	u = l
	v = d
	w = j
	x = c
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cu
	if cu != 0 {
		goto eF
	}
	n = b
	o = i
	p = h
	y = 605
	q = e
	r = f
	s = g
	t = k
	u = l
	v = d
	w = j
	x = c
	goto a
eY:
	kH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if kF != 0 {
		goto eZ
	}
	kI = kH
e0:
	xD = m.Env.PyLong_FromLong(m, kI+4)
	a = m.M
	cu = xD
	goto o
eC:
	xA = m.G22
	if kD != xA {
		goto e1
	}
	Ec = *(*float64)(unsafe.Add(a, uint32(d)+8))
	xB = m.Env.PyFloat_FromDouble(m, base.F64_add(Ec, float64(4)))
	a = m.M
	cu = xB
	goto o
eD:
	kF = gq & 2
	kG = int32(uint32(gq) >> 3)
	if kG == 1 {
		goto eY
	}
	if kG != 2 {
		goto e2
	}
	D4 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	D5 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	vZ = D4<<30 | D5
	if kF != 0 {
		goto e3
	}
	v0 = vZ
e4:
	xv = m.Env.PyLong_FromLongLong(m, v0+4)
	a = m.M
	cu = xv
	goto o
e2:
	xw = m.G25
	xx = *(*int32)(unsafe.Add(a, uint32(xw)+48))
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	xz = m.T0[xy].(func(*base.Module, int32, int32) int32)(m, d, c2)
	a = m.M
	cu = xz
	goto o
e3:
	v0 = 0 - vZ
	goto e4
e1:
	xC = m.Env.PyNumber_Add(m, d, c2)
	a = m.M
	cu = xC
	goto o
eZ:
	kI = 0 - kH
	goto e0
eG:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+492))
	kO = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < kO {
		goto cf
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = kP
	if kP != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
cf:
	kQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = kQ
	if l == kQ {
		goto ay
	}
	kR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kR {
		goto ay
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kS
	if kS != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	xN = *(*int32)(unsafe.Add(a, uint32(N)+92))
	gt = xN
e5:
	ba = *(*int32)(unsafe.Add(a, uint32(gt)))
	if ba == 0 {
		goto e6
	}
	xO = m.G5
	if ba != xO {
		goto e7
	}
e6:
	kT = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	if kT != 0 {
		gt = kT
		goto e5
	}
	gu = 0
	cv = gu
	ax = gu
	ay = gu
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	kW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kW {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kW + 1
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = c
	kX = *(*int32)(unsafe.Add(a, uint32(al)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+56))
	if kY == 0 {
		goto fa
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+4))
	if kZ != 0 {
		goto fb
	}
fa:
	xQ = *(*int32)(unsafe.Add(a, uint32(kX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = xQ
	xR = m.G1
	xS = m.G15
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	xU = m.Env.PyErr_Format(m, xT, xR+60018, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	ez = e
	eA = f
	eB = g
	eC = c
	eD = N + 92
	eE = 608
fc:
	mL = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < mL {
		bf = ez
		bg = eA
		bh = eB
		bi = eD
		bj = eE
		goto j
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = mM
	if mM != 0 {
		bf = ez
		bg = eA
		bh = eB
		bi = eD
		bj = eE
		goto j
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
	bf = ez
	bg = eA
	bh = eB
	bi = eD
	bj = eE
j:
	eF = h
	eG = bf
	eH = bh
	eI = bg
	eJ = bi
	az = bj
az:
	mN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = mN
	eK = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if eK == mN {
		goto aA
	}
	mO = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < mO {
		goto aA
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = mP
	if mP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
aA:
	mQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = mQ
	eL = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if eL == mQ {
		goto aB
	}
	mR = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < mR {
		goto aB
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = mS
	if mS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
aB:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if eM == 0 {
		goto aC
	}
	mT = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < mT {
		goto aC
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = mU
	if mU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
aC:
	aV = *(*int32)(unsafe.Add(a, uint32(N)+88))
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = gL
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gL
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gL
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aV
	if aV != 0 {
		goto fd
	}
	mV = 0
	aA = mV
	B = mV
aD:
	mY = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[620])))
	gM = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[621])))
	yY = *(*int32)(unsafe.Add(a, uint32(gM)+12))
	dh = m.Env.X_PyDict_GetItem_KnownHash(m, yX, gM, yY)
	a = m.M
	if dh == 0 {
		goto fe
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < mZ {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = mZ + 1
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dh
	eN = dh
fg:
	y2 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(y2)+uint32(_consts[622])))
	y3 = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(y3)+72))
	if m2 == 0 {
		goto fh
	}
	y4 = m.T0[m2].(func(*base.Module, int32, int32) int32)(m, eN, m1)
	a = m.M
	E = y4
fi:
	if E != 0 {
		goto fj
	}
	bt = 616
k:
	pu = *(*int32)(unsafe.Add(a, uint32(eJ)))
	fa = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = cv
	if fa == 0 {
		goto aE
	}
	pv = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < pv {
		goto aE
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = pw
	if pw != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
aE:
	if ax == 0 {
		goto aF
	}
	px = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < px {
		goto aF
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = py
	if py != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	if ay == 0 {
		goto aG
	}
	pz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < pz {
		goto aG
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = pA
	if pA != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aG:
	n = b
	o = i
	p = eF
	y = bt
	q = eG
	r = eI
	s = eH
	t = k
	u = al
	v = d
	w = j
	x = c
	goto a
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	n = b
	o = i
	p = h
	y = 605
	q = e
	r = f
	s = g
	t = k
	u = l
	v = d
	w = j
	x = c
	goto a
b4:
	xI = *(*int32)(unsafe.Add(a, uint32(kJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = xI
	xJ = m.G1
	xK = m.G15
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	xM = m.Env.PyErr_Format(m, xL, xJ+60018, b+288)
	a = m.M
	goto aw
e7:
	kU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kU {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = kU + 1
fk:
	gv = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < kV {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = kV + 1
fl:
	xP = m.Env.PyException_GetTraceback(m, ba)
	a = m.M
	cv = ba
	ax = gv
	ay = xP
	goto e8
fb:
	xV = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[633])))
	cw = m.T0[kZ].(func(*base.Module, int32, int32) int32)(m, al, xW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cw
	em = 608
	if cw == 0 {
		dd = e
		de = f
		df = g
		dg = em
		goto p
	}
	xX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xY = m.G28
	if xX != xY {
		bb = c
		en = -2147483646
		eo = aN
		goto aH
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gw
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k0 = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < k0 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = k0 + 1
fm:
	k1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < k1 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = k1 + 1
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cx
	gx = 3
	gy = b + 464
	k2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k2 {
		bb = cx
		en = gx
		eo = gy
		goto aH
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k3
	if k3 != 0 {
		bb = cx
		en = gx
		eo = gy
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bb = cx
	en = gx
	eo = gy
aH:
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = xZ
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cw
	x0 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = x1
	x2 = Fn11261(m, bb, eo, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = x2
	ep = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if ep == 0 {
		goto aI
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < k4 {
		goto aI
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = k5
	if k5 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < k6 {
		goto cg
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = k7
	if k7 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < k8 {
		goto ch
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = k9
	if k9 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ch:
	la = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = la
	K = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if K == la {
		dd = e
		de = f
		df = g
		dg = em
		goto p
	}
	lb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	x3 = m.G29
	if lb == x3 {
		goto fo
	}
	x4 = m.G12
	if lb != x4 {
		goto fp
	}
	lc = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if lc != 2 {
		c5 = lc
		goto ci
	}
	ld = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(ld)))
	le = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < le {
		lf = ld
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = le + 1
	x5 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	lf = x5
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = eq
	gz = *(*int32)(unsafe.Add(a, uint32(lf)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < lg {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(gz))) = lg + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gz
	c7 = eq
cj:
	ln = *(*int32)(unsafe.Add(a, uint32(K)))
	if ln <= 1073741823 {
		goto fs
	}
	D = c7
	c8 = b + 488
H:
	lH = 0
	*(*int32)(unsafe.Add(a, uint32(c8))) = lH
	if g == lH {
		goto aJ
	}
	lI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lI {
		goto aJ
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lJ
	if lJ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aJ:
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = lK
	aS = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if f == lK {
		goto aK
	}
	lL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lL {
		goto aK
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = lM
	if lM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	ym = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[631])))
	if D == lN {
		goto ck
	}
	lO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	yn = m.G25
	if lO != yn {
		goto ft
	}
	yo = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if yo&-6 == 8 {
		goto fu
	}
	cz = e
	cA = h
aL:
	if ax == 0 {
		goto aM
	}
	mE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mE {
		goto aM
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mF
	if mF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aM:
	if cv == 0 {
		goto aN
	}
	mG = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < mG {
		goto aN
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = mH
	if mH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aN:
	if ay == 0 {
		goto cl
	}
	mI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < mI {
		goto cl
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = mJ
	if mJ != 0 {
		T = cA
		U = cz
		V = aS
		W = D
		X = k
		Y = al
		goto d
	}
	tI = cA
	tJ = cz
	tK = aS
	tL = D
	tM = k
	tN = al
	tO = ay
	goto ca
aO:
	mK = N + 92
	if ex == 0 {
		bf = eu
		bg = ev
		bh = ew
		bi = mK
		bj = ey
		goto j
	}
	ez = eu
	eA = ev
	eB = ew
	eC = ex
	eD = mK
	eE = ey
	goto fc
p:
	yW = *(*int32)(unsafe.Add(a, uint32(b)+460))
	eu = dd
	ev = de
	ew = df
	ex = yW
	ey = dg
	goto aO
cm:
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
	D = lF
	c8 = lG
	goto H
fs:
	lC = ln + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lC
	lD = b + 488
	if lC != 0 {
		D = c7
		c8 = lD
		goto H
	}
	lE = K
	lF = c7
	lG = lD
	goto cm
fp:
	lo = m.Env.PyObject_GetIter(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = lo
	if lo == 0 {
		dd = e
		de = f
		df = g
		dg = em
		goto p
	}
	lp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lp {
		goto cn
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lq
	if lq != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cn:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gC
	lr = *(*int32)(unsafe.Add(a, uint32(b)+492))
	yd = *(*int32)(unsafe.Add(a, uint32(lr)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(yd)+112))
	aR = m.T0[gD].(func(*base.Module, int32) int32)(m, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aR
	if aR == gC {
		lt = gC
		goto fv
	}
	ye = *(*int32)(unsafe.Add(a, uint32(b)+492))
	ls = m.T0[gD].(func(*base.Module, int32) int32)(m, ye)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ls
	if ls != 0 {
		goto fw
	}
	lt = 1
fv:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+492))
	lu = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < lu {
		goto co
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = lv
	if lv != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	lw = 608
	yf = Fn11413(m)
	a = m.M
	if yf != 0 {
		eu = e
		ev = f
		ew = g
		ex = aR
		ey = lw
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = lt
	lx = m.G1
	if aR != 0 {
		goto fx
	}
	ly = 21592
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = lx + ly
	yg = m.G35
	yh = *(*int32)(unsafe.Add(a, uint32(yg)))
	yi = m.Env.PyErr_Format(m, yh, lx+44210, b+368)
	a = m.M
	eu = e
	ev = f
	ew = g
	ex = aR
	ey = lw
	goto aO
fz:
	c6 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = c6
	ll = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ll {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = ll + 1
fA:
	gB = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gB
	lm = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < lm {
		c7 = c6
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = lm + 1
	c7 = c6
	goto cj
ci:
	gA = N + 92
	if c5 < 3 {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 2
	x6 = m.G1
	x7 = m.G35
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	x9 = m.Env.PyErr_Format(m, x8, x6+102482, b+336)
	a = m.M
	bf = e
	bg = f
	bh = g
	bi = gA
	bj = 608
	goto j
fo:
	lh = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if lh == 2 {
		goto fz
	}
	c5 = lh
	goto ci
fB:
	li = 608
	if c5 < 0 {
		bf = e
		bg = f
		bh = g
		bi = gA
		bj = li
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = c5
	lj = m.G1
	if c5 == 1 {
		goto fC
	}
	lk = 21592
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = lj + lk
	ya = m.G35
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	yc = m.Env.PyErr_Format(m, yb, lj+44210, b+352)
	a = m.M
	bf = e
	bg = f
	bh = g
	bi = gA
	bj = li
	goto j
fC:
	lk = 102944
	goto fD
fw:
	yj = *(*int32)(unsafe.Add(a, uint32(b)+492))
	yk = m.T0[gD].(func(*base.Module, int32) int32)(m, yj)
	a = m.M
	yl = Fn11412(m, yk, 2)
	a = m.M
	if yl < 0 {
		dd = e
		de = f
		df = g
		dg = em
		goto p
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+492))
	lz = *(*int32)(unsafe.Add(a, uint32(gF)))
	if lz <= 1073741823 {
		goto fE
	}
	D = aR
	c8 = b + 492
	goto H
fx:
	ly = 102944
	goto fy
fE:
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = lA
	lB = b + 492
	if lA == 0 {
		lE = gF
		lF = aR
		lG = lB
		goto cm
	}
	D = aR
	c8 = lB
	goto H
f:
	dd = bd
	de = aS
	df = D
	dg = be
	goto p
cp:
	bd = e
	be = 609
	goto f
cq:
	bd = L
	be = 612
	goto f
ck:
	lQ = Fn11426(m, aS, l1)
	a = m.M
	if lQ < 0 {
		goto cp
	}
	if lQ != 0 {
		goto fF
	}
	cz = e
	cA = h
	goto aL
aP:
	if gG != 0 {
		goto ck
	}
	cz = e
	cA = h
	goto aL
fu:
	yr = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gG = base.B2i32(yr == 1)
	goto aP
ft:
	yp = m.G22
	if lO == yp {
		Ed = *(*float64)(unsafe.Add(a, uint32(D)+8))
		gG = base.F64_eq(Ed, float64(1))
		goto aP
	}
	yq = m.Env.PyObject_RichCompare(m, D, lN, int32(2))
	a = m.M
	lP = Fn11425(m, yq)
	a = m.M
	if 0 <= lP {
		gG = lP
		goto aP
	}
	goto cp
fF:
	lR = *(*int32)(unsafe.Add(a, uint32(al)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+56))
	if lS == 0 {
		goto fG
	}
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+4))
	if lT != 0 {
		goto fH
	}
fG:
	ys = *(*int32)(unsafe.Add(a, uint32(lR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ys
	yt = m.G1
	yu = m.G15
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	yw = m.Env.PyErr_Format(m, yv, yt+60018, b+320)
	a = m.M
	eF = h
	eG = e
	eH = D
	eI = aS
	eJ = N + 92
	az = 610
	goto az
fH:
	yx = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[635])))
	af = m.T0[lT].(func(*base.Module, int32, int32) int32)(m, al, yy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = af
	lU = 610
	if af == 0 {
		bd = e
		be = lU
		goto f
	}
	lV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < lV {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = lV + 1
fI:
	lW = m.G1
	yz = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[636])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = yz
	yA = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[637])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = af
	L = m.Env.PyObject_VectorcallMethod(m, yA, b+464, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = L
	lX = *(*int32)(unsafe.Add(a, uint32(af)))
	if lX < 1073741824 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
aQ:
	l3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = l3
	if L == l3 {
		bd = e
		be = lU
		goto f
	}
	if e == 0 {
		goto aR
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l4 {
		goto aR
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l5
	if l5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	yB = m.G23
	if L == yB {
		goto cr
	}
	yC = m.G24
	if L == yC {
		goto cr
	}
	yD = m.G5
	if L != yD {
		goto fK
	}
cr:
	yE = m.G23
	l7 = base.B2i32(L == yE)
fL:
	if l7 == 0 {
		goto fM
	}
	l8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = l8
	l9 = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[620])))
	gI = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[158])))
	yG = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	c9 = m.Env.X_PyDict_GetItem_KnownHash(m, yF, gI, yG)
	a = m.M
	if c9 == l8 {
		goto fN
	}
	ma = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ma {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ma + 1
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = c9
	aU = c9
fP:
	yQ = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	yR = m.G28
	if yQ == yR {
		goto fQ
	}
	mq = aN
	db = aU
	cy = 0
	mr = -2147483647
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = cy
	bc = Fn11261(m, db, mq, mr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bc
	if cy == 0 {
		goto aS
	}
	ms = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ms {
		goto aS
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = mt
	if mt != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	mu = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < mu {
		goto cs
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = mv
	if mv != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
cs:
	mw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = mw
	if bc == mw {
		goto cq
	}
	yS = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[115])))
	yT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	my = *(*int32)(unsafe.Add(a, uint32(yT)+76))
	if my == 0 {
		goto fS
	}
	yU = m.T0[my].(func(*base.Module, int32, int32, int32) int32)(m, l0, mx, bc)
	a = m.M
	mz = yU
fT:
	if mz < 0 {
		goto cq
	}
	mA = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < mA {
		dc = h
		goto I
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = mB
	if mB != 0 {
		dc = h
		goto I
	}
	mC = h
	mD = bc
fU:
	m.Env.X_Py_Dealloc(m, mD)
	a = m.M
	dc = mC
I:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	cz = L
	cA = dc
	goto aL
fJ:
	gH = lX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gH
	if gH == 0 {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	lZ = gH
fW:
	l2 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = l2
	if l2 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto aQ
fV:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	lY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < lY {
		goto aQ
	}
	lZ = lY
	goto fW
fK:
	l6 = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if 0 <= l6 {
		l7 = l6
		goto fL
	}
	bd = L
	be = 611
	goto f
fM:
	yK = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[206])))
	er = 0
	O = Fn11248(m, yL, er, er, er, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = O
	if O != 0 {
		goto fX
	}
	bd = L
	be = 614
	goto f
fN:
	mb = m.Env.PyErr_Occurred(m)
	a = m.M
	if mb == 0 {
		goto ct
	}
	yH = m.G17
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	yJ = m.Env.PyErr_GivenExceptionMatches(m, mb, yI)
	a = m.M
	if yJ != 0 {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	eF = h
	eG = L
	eH = D
	eI = aS
	eJ = N + 92
	az = 612
	goto az
ct:
	gJ = Fn11271(m, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gJ
	if gJ != 0 {
		aU = gJ
		goto fP
	}
	bd = L
	be = 612
	goto f
fY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ct
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = O
	if h == 0 {
		goto aT
	}
	mc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mc {
		goto aT
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = md
	if md != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = O
	me = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < me {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = me + 1
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = O
	gK = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[638])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = yM
	yN = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[639])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = yN
	aT = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aT
	if aT == 0 {
		goto f0
	}
	mf = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mf {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = mf + 1
f1:
	yO = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[641])))
	da = m.Env.PyObject_VectorcallMethod(m, yP, b+464, int32(-2147483646), aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = da
	mg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mg {
		goto cu
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mh
	if mh != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	mi = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mi {
		goto cv
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mj
	if mj != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	if da != 0 {
		goto f2
	}
f0:
	eF = O
	eG = L
	eH = D
	eI = aS
	eJ = N + 92
	az = 615
	goto az
f2:
	mk = *(*int32)(unsafe.Add(a, uint32(da)))
	if !(mk <= 1073741823) {
		dc = O
		goto I
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = ml
	if ml != 0 {
		dc = O
		goto I
	}
	mC = O
	mD = da
	goto fU
fQ:
	es = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = es
	et = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	mm = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < mm {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = mm + 1
f3:
	mn = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < mn {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = mn + 1
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = et
	mo = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < mo {
		goto cw
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = mp
	if mp != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cw:
	mq = b + 464
	db = et
	cy = es
	mr = 2
	goto fR
fS:
	yV = m.Env.PyObject_SetAttr(m, l0, mx, bc)
	a = m.M
	mz = yV
	goto fT
cl:
	T = cA
	U = cz
	V = aS
	W = D
	X = k
	Y = al
	goto d
fd:
	cB = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cB
	mW = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < mW {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = mW + 1
f5:
	cC = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cC
	if cC == 0 {
		aA = 0
		B = cB
		goto aD
	}
	mX = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < mX {
		aA = cC
		B = cB
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = mX + 1
	aA = cC
	B = cB
	goto aD
cx:
	*(*int32)(unsafe.Add(a, uint32(ps))) = 0
	bt = pt
	goto k
fe:
	m0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m0 == 0 {
		goto cy
	}
	yZ = m.G17
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	y1 = m.Env.PyErr_GivenExceptionMatches(m, m0, y0)
	a = m.M
	if y1 != 0 {
		goto f6
	}
	ps = b + 492
	pt = 616
	goto cx
cy:
	gN = Fn11271(m, gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gN
	if gN != 0 {
		eN = gN
		goto fg
	}
	bt = 616
	goto k
f6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cy
fh:
	y5 = m.Env.PyObject_GetAttr(m, eN, m1)
	a = m.M
	E = y5
	goto fi
fj:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+492))
	m3 = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < m3 {
		goto cz
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = m4
	if m4 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	if B == E {
		eP = 1
		goto aU
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)+84))
	if -1 < y7 {
		goto aV
	}
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+87)))
	if y8&64 == 0 {
		goto aV
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(y9)+84))
	if -1 < m5 {
		goto cA
	}
	za = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if za&64 == 0 {
		goto cA
	}
	m6 = 1
	if B == E {
		di = m6
		goto q
	}
	gP = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if gP == 0 {
		goto f7
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(gP)+8))
	if 1 <= m7 {
		goto f8
	}
	nb = 0
f9:
	eP = nb
aU:
	nj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < nj {
		goto cB
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = nk
	if nk != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cB:
	if aV == 0 {
		goto cC
	}
	zj = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	if zj == aA {
		goto cC
	}
	zk = m.Env.PyException_SetTraceback(m, aV, aA)
	a = m.M
cC:
	eQ = *(*int32)(unsafe.Add(a, uint32(N)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = aV
	if eQ == 0 {
		goto aW
	}
	nl = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < nl {
		goto aW
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = nm
	if nm != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
aW:
	if B == 0 {
		goto aX
	}
	nn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < nn {
		goto aX
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = no
	if no != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aX:
	if aA == 0 {
		goto aY
	}
	np = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < np {
		goto aY
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = nq
	if nq != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aY:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = eR
	if eP == eR {
		goto ga
	}
	nr = m.G1
	Fn11252(m, nr+68187, az, nr+2891)
	a = m.M
	Fn11253(m, N, b+484, b+460, b+488)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(b)+460))
	ns = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ns {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = ns + 1
gb:
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = nt
	nu = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[620])))
	g0 = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[626])))
	zm = *(*int32)(unsafe.Add(a, uint32(g0)+12))
	dk = m.Env.X_PyDict_GetItem_KnownHash(m, zl, g0, zm)
	a = m.M
	if dk == nt {
		goto gc
	}
	nv = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < nv {
		aB = dk
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = nv + 1
	aB = dk
cD:
	zq = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	zr = m.G28
	if zq == zr {
		goto gd
	}
	bk = aB
	eS = aN
	eT = -2147483647
aZ:
	zs = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = zs
	zt = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[642])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = zu
	dm = Fn11261(m, bk, eS, eT)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if eU == 0 {
		goto a0
	}
	nC = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < nC {
		goto a0
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = nD
	if nD != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	nE = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < nE {
		goto cE
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = nF
	if nF != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cE:
	if dm == 0 {
		goto r
	}
	nG = 0
	Fn11302(m, dm, nG, nG, cE)
	a = m.M
	nH = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < nH {
		goto r
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = nI
	if nI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
r:
	dn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if eW == eV {
		goto a1
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < nJ {
		goto a1
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = nK
	if nK != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
a1:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = g4
	nL = *(*int32)(unsafe.Add(a, uint32(dn)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = g4
	if aC == g4 {
		goto ge
	}
	zv = m.G5
	if aC != zv {
		goto gf
	}
ge:
	nM = 0
	if aC == nM {
		goto a2
	}
	nN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nN {
		goto a2
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = nO
	if nO != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a2:
	oQ = 0
	cJ = oQ
	hm = nM
	cK = oQ
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cJ
	Fn11253(m, dn, b+456, b+452, b+448)
	a = m.M
	oR = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < oR {
		goto cF
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = oS
	if oS != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cF:
	oT = *(*int32)(unsafe.Add(a, uint32(dn)+92))
	e6 = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = hm
	if e6 == 0 {
		goto a3
	}
	oU = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < oU {
		goto a3
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = oV
	if oV != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
a3:
	if cK == 0 {
		goto a4
	}
	oW = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < oW {
		goto a4
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = oX
	if oX != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
a4:
	if cJ == 0 {
		goto a5
	}
	oY = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < oY {
		goto a5
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = oZ
	if oZ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
a5:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+448))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+456))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if e8 == 0 {
		goto cG
	}
	zT = *(*int32)(unsafe.Add(a, uint32(e8)+20))
	if zT == cL {
		goto cG
	}
	zU = m.Env.PyException_SetTraceback(m, e8, cL)
	a = m.M
cG:
	e9 = *(*int32)(unsafe.Add(a, uint32(dn)+88))
	*(*int32)(unsafe.Add(a, uint32(dn)+88)) = e8
	if e9 == 0 {
		goto a6
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < o0 {
		goto a6
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = o1
	if o1 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
a6:
	if e7 == 0 {
		goto a7
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < o2 {
		goto a7
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = o3
	if o3 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
a7:
	o4 = 617
	o5 = b + 436
	o6 = b + 440
	o7 = b + 444
	o8 = b + 448
	o9 = b + 452
	pa = b + 456
	if cL == 0 {
		bm = o5
		bn = o4
		bo = pa
		bp = o6
		bq = o9
		br = o7
		bs = o8
		goto l
	}
	pb = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < pb {
		bm = o5
		bn = o4
		bo = pa
		bp = o6
		bq = o9
		br = o7
		bs = o8
		goto l
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = pc
	pd = b + 436
	pe = b + 440
	pf = b + 444
	pg = b + 448
	ph = b + 452
	pi = b + 456
	pj = 617
	if pc != 0 {
		bm = pd
		bn = pj
		bo = pi
		bp = pe
		bq = ph
		br = pf
		bs = pg
		goto l
	}
	pk = cL
	pl = pd
	pm = pj
	pn = pi
	po = pe
	pp = ph
	pq = pf
	pr = pg
gh:
	m.Env.X_Py_Dealloc(m, pk)
	a = m.M
	bm = pl
	bn = pm
	bo = pn
	bp = po
	bq = pp
	br = pq
	bs = pr
l:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(bq))) = du
	*(*int32)(unsafe.Add(a, uint32(bo))) = du
	*(*int32)(unsafe.Add(a, uint32(bs))) = du
	*(*int32)(unsafe.Add(a, uint32(br))) = du
	*(*int32)(unsafe.Add(a, uint32(bp))) = du
	ps = bm
	pt = bn
	goto cx
aV:
	zi = m.Env.PyErr_GivenExceptionMatches(m, B, E)
	a = m.M
	eP = zi
	goto aU
cA:
	if m5&67108864 == 0 {
		goto aV
	}
	gT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if 1 <= gT {
		goto gi
	}
	gZ = 0
cH:
	eP = gZ
	goto aU
q:
	nb = di
	goto f9
f7:
	gS = B
gj:
	if gS == 0 {
		goto gk
	}
	na = *(*int32)(unsafe.Add(a, uint32(gS)+128))
	if na != E {
		gS = na
		goto gj
	}
	di = m6
	goto q
f8:
	gQ = gP + 16
	gR = m7 + -1
gl:
	m8 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	m9 = base.B2i32(m8 == E)
	if m8 == E {
		di = m9
		goto q
	}
	if gR != 0 {
		gQ = gQ + 4
		gR = gR + -1
		goto gl
	}
	di = m9
	goto q
gk:
	zb = m.G20
	di = base.B2i32(E == zb)
	goto q
gi:
	gU = E + 16
	nc = gT
gm:
	zc = *(*int32)(unsafe.Add(a, uint32(gU)))
	if B == zc {
		goto gn
	}
	nd = nc + -1
	if nd != 0 {
		gU = gU + 4
		nc = nd
		goto gm
	}
	gV = 0
gp:
	cD = *(*int32)(unsafe.Add(a, uint32(E+16+gV<<2)))
	zd = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	ze = *(*int32)(unsafe.Add(a, uint32(zd)+84))
	if -1 < ze {
		goto s
	}
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+87)))
	if zf&64 == 0 {
		goto s
	}
	eO = 1
	if B == cD {
		dj = eO
		goto t
	}
	gW = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if gW == 0 {
		goto gq
	}
	ne = *(*int32)(unsafe.Add(a, uint32(gW)+8))
	if ne < 1 {
		goto s
	}
	gX = gW + 16
	nf = ne
gr:
	zg = *(*int32)(unsafe.Add(a, uint32(gX)))
	if zg == cD {
		dj = eO
		goto t
	}
	ng = nf + -1
	if ng == 0 {
		goto s
	}
	gX = gX + 4
	nf = ng
	goto gr
gn:
	gZ = 1
	goto cH
t:
	gZ = dj
	goto cH
gs:
	dj = 0
	goto t
s:
	ni = gV + 1
	if ni != gT {
		gV = ni
		goto gp
	}
	goto gs
gq:
	gY = B
gt:
	if gY == 0 {
		goto gu
	}
	nh = *(*int32)(unsafe.Add(a, uint32(gY)+128))
	if nh != cD {
		gY = nh
		goto gt
	}
	dj = eO
	goto t
gu:
	zh = m.G20
	if cD == zh {
		dj = eO
		goto t
	}
	goto s
ga:
	nR = *(*int32)(unsafe.Add(a, uint32(N)+88))
	zw = m.G46
	if nR != 0 {
		goto gv
	}
	bt = az
	goto k
gc:
	nw = m.Env.PyErr_Occurred(m)
	a = m.M
	if nw == 0 {
		goto gw
	}
	zn = m.G17
	zo = *(*int32)(unsafe.Add(a, uint32(zn)))
	zp = m.Env.PyErr_GivenExceptionMatches(m, nw, zo)
	a = m.M
	if zp == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gw:
	nx = Fn11271(m, g0)
	a = m.M
	if nx == 0 {
		goto r
	}
	aB = nx
	goto cD
gd:
	g1 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = g1
	dl = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	ny = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < ny {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = ny + 1
gx:
	nz = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < nz {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = nz + 1
gy:
	g2 = 2
	g3 = b + 464
	nA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < nA {
		bk = dl
		eS = g3
		eT = g2
		goto aZ
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = nB
	if nB != 0 {
		bk = dl
		eS = g3
		eT = g2
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	bk = dl
	eS = g3
	eT = g2
	goto aZ
gf:
	g5 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < nP {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(g5))) = nP + 1
gz:
	do = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if do != 0 {
		goto gA
	}
	g6 = 0
cI:
	cJ = g6
	hm = aC
	cK = g5
	goto gg
gA:
	nQ = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < nQ {
		g6 = do
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = nQ + 1
	g6 = do
	goto cI
gv:
	bl = *(*int32)(unsafe.Add(a, uint32(nR)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(zw)))
	if bl == aW {
		goto a8
	}
	zx = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(zx)+84))
	if nS&67108864 == 0 {
		goto gB
	}
	zy = Fn11272(m, bl, aW)
	a = m.M
	ha = zy
cJ:
	if ha == 0 {
		bt = az
		goto k
	}
a8:
	nX = m.G1
	Fn11252(m, nX+68187, az, nX+2891)
	a = m.M
	Fn11253(m, N, b+488, b+460, b+484)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(b)+460))
	nY = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < nY {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = nY + 1
gC:
	nZ = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[620])))
	hb = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[626])))
	zH = *(*int32)(unsafe.Add(a, uint32(hb)+12))
	dp = m.Env.X_PyDict_GetItem_KnownHash(m, zG, hb, zH)
	a = m.M
	if dp == 0 {
		goto gD
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < n0 {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = n0 + 1
gE:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dp
	eX = dp
gF:
	zL = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	zM = m.G28
	if zL == zM {
		goto gG
	}
	eY = -2147483647
	aX = 0
	eZ = aN
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aX
	zN = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[643])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = zO
	zP = *(*int32)(unsafe.Add(a, uint32(b)+492))
	dr = Fn11261(m, zP, eZ, eY)
	a = m.M
	if aX == 0 {
		goto ba
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < n6 {
		goto ba
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = n7
	if n7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ba:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+492))
	n8 = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < n8 {
		goto cK
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = n9
	if n9 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
cK:
	oa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = oa
	if dr == oa {
		goto u
	}
	ob = 0
	Fn11302(m, dr, ob, ob, cF)
	a = m.M
	oc = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < oc {
		goto u
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = od
	if od != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
u:
	ds = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if e1 == e0 {
		goto bb
	}
	oe = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < oe {
		goto bb
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = of
	if of != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
bb:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hi
	og = *(*int32)(unsafe.Add(a, uint32(ds)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(og))) = hi
	if aD == hi {
		goto gH
	}
	zQ = m.G5
	if aD != zQ {
		goto gI
	}
gH:
	oh = 0
	if aD == oh {
		goto bc
	}
	oi = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < oi {
		goto bc
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = oj
	if oj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bc:
	om = 0
	cG = om
	hl = oh
	cH = om
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cG
	Fn11253(m, ds, b+436, b+440, b+444)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < on {
		goto cL
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = oo
	if oo != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cL:
	op = *(*int32)(unsafe.Add(a, uint32(ds)+92))
	e2 = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(op))) = hl
	if e2 == 0 {
		goto bd
	}
	oq = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < oq {
		goto bd
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = or
	if or != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
bd:
	if cH == 0 {
		goto be
	}
	os = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < os {
		goto be
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ot
	if ot != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
be:
	if cG == 0 {
		goto bf
	}
	ou = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ou {
		goto bf
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = ov
	if ov != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bf:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+444))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if e4 == 0 {
		goto cM
	}
	zR = *(*int32)(unsafe.Add(a, uint32(e4)+20))
	if zR == cI {
		goto cM
	}
	zS = m.Env.PyException_SetTraceback(m, e4, cI)
	a = m.M
cM:
	e5 = *(*int32)(unsafe.Add(a, uint32(ds)+88))
	*(*int32)(unsafe.Add(a, uint32(ds)+88)) = e4
	if e5 == 0 {
		goto bg
	}
	ow = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < ow {
		goto bg
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = ox
	if ox != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
bg:
	if e3 == 0 {
		goto bh
	}
	oy = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < oy {
		goto bh
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = oz
	if oz != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
bh:
	oA = 619
	oB = b + 456
	oC = b + 452
	oD = b + 448
	oE = b + 444
	oF = b + 440
	oG = b + 436
	if cI == 0 {
		bm = oB
		bn = oA
		bo = oG
		bp = oC
		bq = oF
		br = oD
		bs = oE
		goto l
	}
	oH = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < oH {
		bm = oB
		bn = oA
		bo = oG
		bp = oC
		bq = oF
		br = oD
		bs = oE
		goto l
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = oI
	oJ = b + 456
	oK = b + 452
	oL = b + 448
	oM = b + 444
	oN = b + 440
	oO = b + 436
	oP = 619
	if oI != 0 {
		bm = oJ
		bn = oP
		bo = oO
		bp = oK
		bq = oN
		br = oL
		bs = oM
		goto l
	}
	pk = cI
	pl = oJ
	pm = oP
	pn = oO
	po = oK
	pp = oN
	pq = oL
	pr = oM
	goto gh
gB:
	zz = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	zA = *(*int32)(unsafe.Add(a, uint32(zz)+84))
	if -1 < zA {
		goto J
	}
	if -1 < nS {
		goto J
	}
	zB = *(*int32)(unsafe.Add(a, uint32(bl)+84))
	if zB&1073741824 == 0 {
		goto J
	}
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+87)))
	if zC&64 == 0 {
		goto J
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bl)+172))
	if g7 == 0 {
		goto gK
	}
	nT = *(*int32)(unsafe.Add(a, uint32(g7)+8))
	if 1 <= nT {
		goto gL
	}
	bt = az
	goto k
J:
	zF = m.Env.PyErr_GivenExceptionMatches(m, bl, aW)
	a = m.M
	ha = zF
	goto cJ
gK:
	g9 = bl
gM:
	if g9 == 0 {
		goto gN
	}
	nW = *(*int32)(unsafe.Add(a, uint32(g9)+128))
	if nW == aW {
		goto a8
	}
	g9 = nW
	goto gM
gL:
	nU = nT
	g8 = g7 + 16
gO:
	zD = *(*int32)(unsafe.Add(a, uint32(g8)))
	if zD == aW {
		goto a8
	}
	nV = nU + -1
	if nV != 0 {
		nU = nV
		g8 = g8 + 4
		goto gO
	}
	bt = az
	goto k
gN:
	zE = m.G20
	ha = base.B2i32(aW == zE)
	goto cJ
gD:
	n1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n1 == 0 {
		goto cN
	}
	zI = m.G17
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	zK = m.Env.PyErr_GivenExceptionMatches(m, n1, zJ)
	a = m.M
	if zK != 0 {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	goto u
cN:
	hc = Fn11271(m, hb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hc
	if hc == 0 {
		goto u
	}
	eX = hc
	goto gF
gP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cN
gG:
	hd = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	n2 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < n2 {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = n2 + 1
gQ:
	n3 = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < n3 {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = n3 + 1
gR:
	he = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hd
	hf = 2
	hg = b + 464
	n4 = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < n4 {
		eY = hf
		aX = dq
		eZ = hg
		goto a9
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = n5
	if n5 != 0 {
		eY = hf
		aX = dq
		eZ = hg
		goto a9
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
	eY = hf
	aX = dq
	eZ = hg
	goto a9
gI:
	hj = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ok = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < ok {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(hj))) = ok + 1
gS:
	dt = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if dt != 0 {
		goto gT
	}
	hk = 0
cO:
	cG = hk
	hl = aD
	cH = hj
	goto gJ
gT:
	ol = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < ol {
		hk = dt
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = ol + 1
	hk = dt
	goto cO
eM:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+488))
	pI = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < pI {
		goto cP
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = pJ
	if pJ != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
cP:
	pK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = pK
	z = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if l == pK {
		goto bi
	}
	pL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < pL {
		goto bi
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = pM
	if pM != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	z3 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	hp = z3
gU:
	bu = *(*int32)(unsafe.Add(a, uint32(hp)))
	if bu == 0 {
		goto gV
	}
	z4 = m.G5
	if bu != z4 {
		goto gW
	}
gV:
	pN = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	if pN != 0 {
		hp = pN
		goto gU
	}
	hq = 0
	cM = hq
	aE = hq
	aF = hq
gX:
	z6 = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[185])))
	z7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(z7)+72))
	if pR == 0 {
		goto gY
	}
	z8 = m.T0[pR].(func(*base.Module, int32, int32) int32)(m, l0, pQ)
	a = m.M
	F = z8
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = F
	fb = 0
	pS = 590
	if F != 0 {
		goto g0
	}
	Z = z
	aa = k
	ab = fb
	ac = pS
	goto b
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	n = b
	o = i
	p = h
	y = 587
	q = e
	r = f
	s = g
	t = k
	u = l
	v = d
	w = j
	x = c
	goto a
cc:
	zY = *(*int32)(unsafe.Add(a, uint32(pC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = zY
	zZ = m.G1
	z0 = m.G15
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	z2 = m.Env.PyErr_Format(m, z1, zZ+60018, b+16)
	a = m.M
	goto ax
gW:
	pO = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < pO {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = pO + 1
g1:
	hr = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	pP = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < pP {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(hr))) = pP + 1
g2:
	z5 = m.Env.PyException_GetTraceback(m, bu)
	a = m.M
	cM = bu
	aE = z5
	aF = hr
	goto gX
gY:
	z9 = m.Env.PyObject_GetAttr(m, l0, pQ)
	a = m.M
	F = z9
	goto gZ
g0:
	Aa = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[644])))
	Ab = m.G5
	if bv != Ab {
		goto g3
	}
	pT = m.G5
	if F == pT {
		bw = pT
		goto K
	}
g4:
	Aj = m.Env.PyObject_RichCompare(m, F, bv, int32(2))
	a = m.M
	Ak = Fn11425(m, Aj)
	a = m.M
	hy = Ak
g5:
	if hy < 0 {
		goto bJ
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if hy == 0 {
		G = p2
		goto L
	}
	bw = p2
K:
	p3 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < p3 {
		goto cQ
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = p4
	if p4 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
g6:
	Ax = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[645])))
	qk = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < qk {
		P = hE
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = qk + 1
	Ay = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[645])))
	P = Az
g7:
	if k == 0 {
		goto bj
	}
	ql = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ql {
		goto bj
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = qm
	if qm != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	qn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qn {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = qn + 1
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = c
	qo = *(*int32)(unsafe.Add(a, uint32(z)+4))
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+56))
	if qp == 0 {
		goto g9
	}
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+4))
	if qq != 0 {
		goto ha
	}
g9:
	AA = *(*int32)(unsafe.Add(a, uint32(qo)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AA
	AB = m.G1
	AC = m.G15
	AD = *(*int32)(unsafe.Add(a, uint32(AC)))
	AE = m.Env.PyErr_Format(m, AD, AB+60018, b+48)
	a = m.M
	qF = A + 92
hb:
	aH = z
	aI = qF
	aJ = P
	ad = 0
	aK = 592
	goto c
cR:
	Be = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[184])))
	Bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rd = *(*int32)(unsafe.Add(a, uint32(Bf)+72))
	if rd == 0 {
		goto hc
	}
	Bg = m.T0[rd].(func(*base.Module, int32, int32) int32)(m, l0, rc)
	a = m.M
	H = Bg
hd:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = H
	re = 594
	if H != 0 {
		goto he
	}
	Z = R
	aa = a1
	ab = fb
	ac = re
	goto b
L:
	Al = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[646])))
	Am = m.G5
	if bx != Am {
		goto hf
	}
	p5 = m.G5
	if G != p5 {
		goto cS
	}
	am = p5
	aY = 0
g:
	qh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qh {
		goto cT
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qi
	if qi != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cT:
	qj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = qj
	if aY == qj {
		goto g6
	}
	R = z
	a1 = k
	goto cR
g3:
	if F == bv {
		bw = F
		goto K
	}
	pU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Ac = m.G22
	if pU == Ac {
		Ad = Fn11435(m, F, bv)
		a = m.M
		hy = Ad
		goto g5
	}
	Ae = m.G25
	if pU != Ae {
		goto g4
	}
	fc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if fc != hs {
		goto hg
	}
	dx = int32(uint32(fc) >> 3)
hh:
	if dx != 0 {
		goto hi
	}
	bw = F
	goto K
hg:
	pV = 3
	pW = fc & pV
	if pW != hs&pV {
		G = F
		goto L
	}
	pX = 3
	pY = int32(uint32(fc) >> (uint(pX) % 32))
	if base.B2i32(pY-int32(uint32(hs)>>(uint(pX)%32)) != 0)&base.B2i32(pW != 1) != 0 {
		G = F
		goto L
	}
	dx = pY
	goto hh
hi:
	if dx == 1 {
		goto hj
	}
	pZ = dx << 2
	p0 = 8
	ht = dx
	hu = F + pZ + p0
	hv = bv + pZ + p0
hk:
	Af = *(*int32)(unsafe.Add(a, uint32(hu)))
	Ag = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = Af - Ag
	if uint32(ht) < 2 {
		hx = hw
		goto cU
	}
	p1 = -4
	if hw == 0 {
		ht = ht + -1
		hu = hu + p1
		hv = hv + p1
		goto hk
	}
	hx = hw
cU:
	if hx == 0 {
		bw = F
		goto K
	}
	G = F
	goto L
hj:
	Ah = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Ai = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	hx = Ah - Ai
	goto cU
cV:
	if dy == 0 {
		am = G
		aY = p6
		goto g
	}
	if dy == 1 {
		goto hl
	}
	qd = dy << 2
	qe = 8
	hB = dy
	hC = G + qd + qe
	hD = bx + qd + qe
hm:
	At = *(*int32)(unsafe.Add(a, uint32(hC)))
	Au = *(*int32)(unsafe.Add(a, uint32(hD)))
	qf = At - Au
	if uint32(hB) < 2 {
		goto hn
	}
	qg = -4
	if qf == 0 {
		hB = hB + -1
		hC = hC + qg
		hD = hD + qg
		goto hm
	}
hn:
	am = G
	aY = base.B2i32(qf != 0)
	goto g
cW:
	if hA < 0 {
		goto bJ
	}
	As = *(*int32)(unsafe.Add(a, uint32(b)+492))
	am = As
	aY = base.B2i32(hA == 0)
	goto g
cS:
	Aq = m.Env.PyObject_RichCompare(m, G, bx, int32(2))
	a = m.M
	Ar = Fn11425(m, Aq)
	a = m.M
	hA = Ar
	goto cW
hf:
	p6 = 0
	if G == bx {
		am = G
		aY = p6
		goto g
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	An = m.G22
	if p7 == An {
		Ao = Fn11435(m, G, bx)
		a = m.M
		hA = Ao
		goto cW
	}
	Ap = m.G25
	if p7 != Ap {
		goto cS
	}
	fd = *(*int32)(unsafe.Add(a, uint32(G)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if fd == hz {
		dy = int32(uint32(fd) >> 3)
		goto cV
	}
	p8 = 3
	p9 = fd & p8
	if p9 != hz&p8 {
		am = G
		aY = 1
		goto g
	}
	qa = 3
	qb = int32(uint32(fd) >> (uint(qa) % 32))
	qc = 0
	if base.B2i32(qb-int32(uint32(hz)>>(uint(qa)%32)) != qc)&base.B2i32(p9 != 1) == qc {
		dy = qb
		goto cV
	}
	am = G
	aY = 1
	goto g
hl:
	Av = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Aw = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	am = G
	aY = base.B2i32(Av-Aw != 0)
	goto g
cX:
	if 0 <= q2 {
		goto ho
	}
	Z = z
	aa = P
	ab = 0
	ac = 592
	goto b
hp:
	A6 = m.Env.PyObject_SetAttr(m, l0, qU, a0)
	a = m.M
	q2 = A6
	goto cX
hq:
	qW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < qW {
		goto cY
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = qX
	if qX != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cY:
	qY = A + 92
	qZ = 592
	A2 = Fn11413(m)
	a = m.M
	if A2 != 0 {
		aH = z
		aI = qY
		aJ = P
		ad = 0
		aK = qZ
		goto c
	}
	q0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = q0
	q1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = q1 + 21592
	A3 = m.G35
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)))
	A5 = m.Env.PyErr_Format(m, A4, q1+44210, b+272)
	a = m.M
	aH = z
	aI = qY
	aJ = P
	ad = q0
	aK = qZ
	goto c
M:
	AZ = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[185])))
	A0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qV = *(*int32)(unsafe.Add(a, uint32(A0)+76))
	if qV == 0 {
		goto hp
	}
	A1 = m.T0[qV].(func(*base.Module, int32, int32, int32) int32)(m, l0, qU, a0)
	a = m.M
	q2 = A1
	goto cX
hr:
	qN = 592
	ag = m.Env.PyObject_GetIter(m, bz)
	a = m.M
	if ag != 0 {
		goto hs
	}
	Z = z
	aa = P
	ab = 0
	ac = qN
	goto b
bk:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+492))
	qL = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < qL {
		goto cZ
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = qM
	if qM != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	a0 = hJ
	goto M
ht:
	dA = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dA
	qK = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < qK {
		hJ = dA
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = qK + 1
	hJ = dA
	goto bk
hu:
	qG = 0
	qH = 592
	if hH < qG {
		aH = z
		aI = hI
		aJ = P
		ad = qG
		aK = qH
		goto c
	}
	qI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = qI
	qJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = qJ + 21592
	AT = m.G35
	AU = *(*int32)(unsafe.Add(a, uint32(AT)))
	AV = m.Env.PyErr_Format(m, AU, qJ+44210, b+256)
	a = m.M
	aH = z
	aI = hI
	aJ = P
	ad = qI
	aK = qH
	goto c
ha:
	AF = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[647])))
	dz = m.T0[qq].(func(*base.Module, int32, int32) int32)(m, z, AG)
	a = m.M
	if dz == 0 {
		Z = z
		aa = P
		ab = fb
		ac = 592
		goto b
	}
	AH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AI = m.G28
	if AH == AI {
		goto hv
	}
	aZ = 0
	fe = aN
	by = c
	ff = -2147483646
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dz
	AJ = m.G1
	AK = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[648])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = AK
	AL = Fn11261(m, by, fe, ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = AL
	if aZ == 0 {
		goto bm
	}
	qv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < qv {
		goto bm
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = qw
	if qw != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	qx = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < qx {
		goto c0
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = qy
	if qy != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
c0:
	qz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < qz {
		goto c1
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = qA
	if qA != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if bz != 0 {
		goto hw
	}
	io = P
	ip = z
	iq = 592
	goto ao
hv:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qr = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < qr {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = qr + 1
hx:
	qs = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < qs {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = qs + 1
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cO
	hF = 3
	hG = b + 464
	qt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qt {
		aZ = cN
		fe = hG
		by = cO
		ff = hF
		goto bl
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = qu
	if qu != 0 {
		aZ = cN
		fe = hG
		by = cO
		ff = hF
		goto bl
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aZ = cN
	fe = hG
	by = cO
	ff = hF
	goto bl
hw:
	qB = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	AM = m.G29
	if qB == AM {
		goto hz
	}
	AN = m.G12
	if qB != AN {
		goto hr
	}
	qC = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if qC != 1 {
		hH = qC
		goto c2
	}
	AO = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(AO)))
	qD = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < qD {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = qD + 1
hA:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fg
	hJ = fg
	goto bk
c2:
	hI = A + 92
	if hH < 2 {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 1
	AP = m.G1
	AQ = m.G35
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)))
	AS = m.Env.PyErr_Format(m, AR, AP+102482, b+240)
	a = m.M
	qF = hI
	goto hb
hz:
	qE = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if qE == 1 {
		goto ht
	}
	hH = qE
	goto c2
hs:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+492))
	qO = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < qO {
		goto c3
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = qP
	if qP != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
c3:
	qQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = qQ
	AW = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	qR = *(*int32)(unsafe.Add(a, uint32(AW)+112))
	dB = m.T0[qR].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dB
	if dB == qQ {
		goto hq
	}
	AX = m.T0[qR].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	AY = Fn11412(m, AX, 1)
	a = m.M
	if !(0 <= AY) {
		Z = z
		aa = P
		ab = ag
		ac = qN
		goto b
	}
	qS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < qS {
		a0 = dB
		goto M
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = qT
	if qT != 0 {
		a0 = dB
		goto M
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	a0 = dB
	goto M
ho:
	q3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < q3 {
		goto c4
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = q4
	if q4 != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
c4:
	q5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = q5
	q6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+56))
	if q7 == q5 {
		goto hB
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+4))
	if q8 != 0 {
		goto hC
	}
hB:
	A7 = *(*int32)(unsafe.Add(a, uint32(q6)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A7
	A8 = m.G1
	A9 = m.G15
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	Bb = m.Env.PyErr_Format(m, Ba, A8+60018, b+64)
	a = m.M
	q9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = q9
	aH = z
	aI = A + 92
	aJ = P
	ad = q9
	aK = 593
	goto c
hC:
	Bc = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[649])))
	hM = m.T0[q8].(func(*base.Module, int32, int32) int32)(m, z, Bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hM
	if hM == 0 {
		Z = z
		aa = P
		ab = 0
		ac = 593
		goto b
	}
	ra = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ra {
		goto c5
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = rb
	if rb != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	R = hM
	a1 = P
	goto cR
hc:
	Bh = m.Env.PyObject_GetAttr(m, l0, rc)
	a = m.M
	H = Bh
	goto hd
he:
	Bi = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[646])))
	Bj = m.G5
	if bA != Bj {
		goto hD
	}
	rf = m.G5
	if H != rf {
		goto c6
	}
	an = rf
	a2 = 0
h:
	rr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rr {
		goto c7
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = rs
	if rs != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
c7:
	rt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = rt
	if a2 == rt {
		goto hE
	}
	Q = R
	bD = a1
hF:
	Cb = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[561])))
	Cc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ss = *(*int32)(unsafe.Add(a, uint32(Cc)+72))
	if ss == 0 {
		goto hG
	}
	Cd = m.T0[ss].(func(*base.Module, int32, int32) int32)(m, l0, sr)
	a = m.M
	I = Cd
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = I
	if I == 0 {
		t5 = fb
		goto bM
	}
	Cf = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[646])))
	Cg = m.G5
	if bE != Cg {
		goto hI
	}
	st = m.G5
	if I != st {
		goto c8
	}
	ap = st
	a3 = 0
i:
	sG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < sG {
		goto c9
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = sH
	if sH != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
c9:
	sI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = sI
	if a3 == sI {
		goto hJ
	}
	dO = bD
hK:
	if aF == 0 {
		goto bn
	}
	tC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < tC {
		goto bn
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = tD
	if tD != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bn:
	if cM == 0 {
		goto bo
	}
	tE = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < tE {
		goto bo
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = tF
	if tF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bo:
	if aE == 0 {
		T = h
		U = e
		V = f
		W = g
		X = dO
		Y = Q
		goto d
	}
	tG = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < tG {
		T = h
		U = e
		V = f
		W = g
		X = dO
		Y = Q
		goto d
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = tH
	if tH != 0 {
		T = h
		U = e
		V = f
		W = g
		X = dO
		Y = Q
		goto d
	}
	tI = h
	tJ = e
	tK = f
	tL = g
	tM = dO
	tN = Q
	tO = aE
	goto ca
da:
	if dC == 0 {
		an = H
		a2 = rg
		goto h
	}
	if dC == 1 {
		goto hL
	}
	rn = dC << 2
	ro = 8
	hP = dC
	hQ = H + rn + ro
	hR = bA + rn + ro
hM:
	Bq = *(*int32)(unsafe.Add(a, uint32(hQ)))
	Br = *(*int32)(unsafe.Add(a, uint32(hR)))
	rp = Bq - Br
	if uint32(hP) < 2 {
		goto hN
	}
	rq = -4
	if rp == 0 {
		hP = hP + -1
		hQ = hQ + rq
		hR = hR + rq
		goto hM
	}
hN:
	an = H
	a2 = base.B2i32(rp != 0)
	goto h
db:
	if 0 <= hO {
		goto hO
	}
	Z = R
	aa = a1
	ab = 0
	ac = re
	goto b
c6:
	Bn = m.Env.PyObject_RichCompare(m, H, bA, int32(2))
	a = m.M
	Bo = Fn11425(m, Bn)
	a = m.M
	hO = Bo
	goto db
hD:
	rg = 0
	if H == bA {
		an = H
		a2 = rg
		goto h
	}
	rh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	Bk = m.G22
	if rh == Bk {
		Bl = Fn11435(m, H, bA)
		a = m.M
		hO = Bl
		goto db
	}
	Bm = m.G25
	if rh != Bm {
		goto c6
	}
	fh = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if fh == hN {
		dC = int32(uint32(fh) >> 3)
		goto da
	}
	ri = 3
	rj = fh & ri
	if rj != hN&ri {
		an = H
		a2 = 1
		goto h
	}
	rk = 3
	rl = int32(uint32(fh) >> (uint(rk) % 32))
	rm = 0
	if base.B2i32(rl-int32(uint32(hN)>>(uint(rk)%32)) != rm)&base.B2i32(rj != 1) == rm {
		dC = rl
		goto da
	}
	an = H
	a2 = 1
	goto h
hO:
	Bp = *(*int32)(unsafe.Add(a, uint32(b)+492))
	an = Bp
	a2 = base.B2i32(hO == 0)
	goto h
hL:
	Bs = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Bt = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	an = H
	a2 = base.B2i32(Bs-Bt != 0)
	goto h
hE:
	Bu = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[650])))
	ru = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < ru {
		fi = hS
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = ru + 1
	Bv = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[650])))
	fi = Bw
hP:
	if a1 == 0 {
		goto bp
	}
	rv = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < rv {
		goto bp
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = rw
	if rw != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	rx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rx {
		goto hQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = rx + 1
hQ:
	ry = *(*int32)(unsafe.Add(a, uint32(R)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+56))
	if rz == 0 {
		goto hR
	}
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+4))
	if rA != 0 {
		goto hS
	}
hR:
	Bx = *(*int32)(unsafe.Add(a, uint32(ry)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Bx
	By = m.G1
	Bz = m.G15
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)))
	BB = m.Env.PyErr_Format(m, BA, By+60018, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	bI = A + 92
	bJ = c
	bK = 596
	goto e
hS:
	BC = m.G1
	BD = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[647])))
	hT = m.T0[rA].(func(*base.Module, int32, int32) int32)(m, R, BD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hT
	hU = 596
	if hT == 0 {
		ft = c
		fu = hU
		goto E
	}
	BE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BF = m.G28
	if BE == BF {
		goto hT
	}
	bB = c
	fj = aN
	fk = 0
	fl = -2147483646
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = hT
	BG = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[648])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = BH
	BI = Fn11261(m, bB, fj, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = BI
	fm = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if fm == 0 {
		goto br
	}
	rF = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < rF {
		goto br
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = rG
	if rG != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(b)+488))
	rH = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < rH {
		goto dc
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = rI
	if rI != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	rJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < rJ {
		goto dd
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = rK
	if rK != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dd:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if bC == 0 {
		goto bK
	}
	rL = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	BJ = m.G29
	if rL == BJ {
		goto hU
	}
	BK = m.G12
	if rL != BK {
		goto hV
	}
	rM = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if rM != 1 {
		hZ = rM
		goto de
	}
	BL = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	hY = *(*int32)(unsafe.Add(a, uint32(BL)))
	rN = *(*int32)(unsafe.Add(a, uint32(hY)))
	if rN <= 1073741823 {
		h2 = hY
		rU = rN
		goto df
	}
	dE = hY
dg:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	rV = *(*int32)(unsafe.Add(a, uint32(h3)))
	if rV <= 1073741823 {
		goto hW
	}
	ao = dE
	dG = b + 492
N:
	sf = 0
	*(*int32)(unsafe.Add(a, uint32(dG))) = sf
	B0 = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[184])))
	B1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sh = *(*int32)(unsafe.Add(a, uint32(B1)+76))
	if sh == sf {
		goto hX
	}
	B2 = m.T0[sh].(func(*base.Module, int32, int32, int32) int32)(m, l0, sg, ao)
	a = m.M
	si = B2
hY:
	if si < 0 {
		t6 = ao
		goto bL
	}
	sj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < sj {
		goto dh
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = sk
	if sk != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
dh:
	sl = *(*int32)(unsafe.Add(a, uint32(R)+4))
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+56))
	if sm == 0 {
		goto hZ
	}
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+4))
	if sn != 0 {
		goto h0
	}
hZ:
	B4 = *(*int32)(unsafe.Add(a, uint32(sl)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = B4
	B5 = m.G1
	B6 = m.G15
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)))
	B8 = m.Env.PyErr_Format(m, B7, B5+60018, b+176)
	a = m.M
	so = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = so
	bI = A + 92
	bJ = so
	bK = 597
	goto e
hT:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cP
	dD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	rB = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < rB {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = rB + 1
h1:
	rC = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < rC {
		goto h2
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = rC + 1
h2:
	hV = 3
	hW = b + 464
	rD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rD {
		bB = dD
		fj = hW
		fk = cP
		fl = hV
		goto bq
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = rE
	if rE != 0 {
		bB = dD
		fj = hW
		fk = cP
		fl = hV
		goto bq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bB = dD
	fj = hW
	fk = cP
	fl = hV
	goto bq
di:
	m.Env.X_Py_Dealloc(m, se)
	a = m.M
	ao = sc
	dG = sd
	goto N
hW:
	sa = rV + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = sa
	sb = b + 492
	if sa != 0 {
		ao = dE
		dG = sb
		goto N
	}
	sc = dE
	sd = sb
	se = h3
	goto di
hV:
	ah = m.Env.PyObject_GetIter(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ah
	if ah == 0 {
		goto bK
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	rW = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < rW {
		goto dj
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = rX
	if rX != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
dj:
	rY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = rY
	BT = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	rZ = *(*int32)(unsafe.Add(a, uint32(BT)+112))
	dF = m.T0[rZ].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	if dF == rY {
		goto h3
	}
	BU = m.T0[rZ].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	BV = Fn11412(m, BU, 1)
	a = m.M
	if BV < 0 {
		t6 = dF
		goto bL
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if r0 <= 1073741823 {
		goto h4
	}
	ao = dF
	dG = b + 488
	goto N
df:
	*(*int32)(unsafe.Add(a, uint32(h2))) = rU + 1
	dE = h2
	goto dg
h5:
	h1 = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	rT = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741824 <= rT {
		dE = h1
		goto dg
	}
	h2 = h1
	rU = rT
	goto df
de:
	h0 = A + 92
	if hZ < 2 {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 1
	BM = m.G1
	BN = m.G35
	BO = *(*int32)(unsafe.Add(a, uint32(BN)))
	BP = m.Env.PyErr_Format(m, BO, BM+102482, b+192)
	a = m.M
	bI = h0
	bJ = 0
	bK = 596
	goto e
hU:
	rO = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if rO == 1 {
		goto h5
	}
	hZ = rO
	goto de
h6:
	rP = 0
	rQ = 596
	if hZ < rP {
		bI = h0
		bJ = rP
		bK = rQ
		goto e
	}
	rR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = rR
	rS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = rS + 21592
	BQ = m.G35
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)))
	BS = m.Env.PyErr_Format(m, BR, rS+44210, b+208)
	a = m.M
	bI = h0
	bJ = rR
	bK = rQ
	goto e
h3:
	r3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < r3 {
		goto dk
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = r4
	if r4 != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
dk:
	r5 = A + 92
	r6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = r6
	r7 = 596
	BW = Fn11413(m)
	a = m.M
	if BW != 0 {
		bI = r5
		bJ = r6
		bK = r7
		goto e
	}
	r8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = r8
	r9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = r9 + 21592
	BX = m.G35
	BY = *(*int32)(unsafe.Add(a, uint32(BX)))
	BZ = m.Env.PyErr_Format(m, BY, r9+44210, b+224)
	a = m.M
	bI = r5
	bJ = r8
	bK = r7
	goto e
h4:
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = r1
	r2 = b + 488
	if r1 == 0 {
		sc = dF
		sd = r2
		se = ah
		goto di
	}
	ao = dF
	dG = r2
	goto N
hX:
	B3 = m.Env.PyObject_SetAttr(m, l0, sg, ao)
	a = m.M
	si = B3
	goto hY
h0:
	B9 = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[649])))
	h5 = m.T0[sn].(func(*base.Module, int32, int32) int32)(m, R, Ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = h5
	if h5 == 0 {
		ft = 0
		fu = 597
		goto E
	}
	sp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < sp {
		goto dl
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = sq
	if sq != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	Q = h5
	bD = fi
	goto hF
hG:
	Ce = m.Env.PyObject_GetAttr(m, l0, sr)
	a = m.M
	I = Ce
	goto hH
dm:
	if dH == 0 {
		ap = I
		a3 = su
		goto i
	}
	if dH == 1 {
		goto h7
	}
	sC = dH << 2
	sD = 8
	h8 = dH
	h9 = bE + sC + sD
	ia = I + sC + sD
h8:
	Cn = *(*int32)(unsafe.Add(a, uint32(ia)))
	Co = *(*int32)(unsafe.Add(a, uint32(h9)))
	sE = Cn - Co
	if uint32(h8) < 2 {
		goto h9
	}
	sF = -4
	if sE == 0 {
		h8 = h8 + -1
		h9 = h9 + sF
		ia = ia + sF
		goto h8
	}
h9:
	ap = I
	a3 = base.B2i32(sE != 0)
	goto i
dn:
	sB = 0
	if h7 < sB {
		t5 = sB
		goto bM
	}
	Cm = *(*int32)(unsafe.Add(a, uint32(b)+492))
	ap = Cm
	a3 = base.B2i32(h7 == 0)
	goto i
c8:
	Ck = m.Env.PyObject_RichCompare(m, I, bE, int32(2))
	a = m.M
	Cl = Fn11425(m, Ck)
	a = m.M
	h7 = Cl
	goto dn
hI:
	su = 0
	if I == bE {
		ap = I
		a3 = su
		goto i
	}
	sv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Ch = m.G22
	if sv == Ch {
		Ci = Fn11435(m, I, bE)
		a = m.M
		h7 = Ci
		goto dn
	}
	Cj = m.G25
	if sv != Cj {
		goto c8
	}
	fn = *(*int32)(unsafe.Add(a, uint32(I)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if fn == h6 {
		dH = int32(uint32(fn) >> 3)
		goto dm
	}
	sw = 3
	sx = fn & sw
	if sx != h6&sw {
		ap = I
		a3 = 1
		goto i
	}
	sy = 3
	sz = int32(uint32(fn) >> (uint(sy) % 32))
	sA = 0
	if base.B2i32(sz-int32(uint32(h6)>>(uint(sy)%32)) != sA)&base.B2i32(sx != 1) == sA {
		dH = sz
		goto dm
	}
	ap = I
	a3 = 1
	goto i
h7:
	Cp = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Cq = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ap = I
	a3 = base.B2i32(Cp-Cq != 0)
	goto i
hJ:
	Cr = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[651])))
	sJ = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < sJ {
		a4 = ib
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(ib))) = sJ + 1
	Cs = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[651])))
	a4 = Ct
ia:
	if bD == 0 {
		goto bs
	}
	sK = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < sK {
		goto bs
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = sL
	if sL != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bs:
	sM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < sM {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = sM + 1
ib:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = c
	sN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+56))
	if sO == 0 {
		goto ic
	}
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+4))
	if sP != 0 {
		goto id
	}
ic:
	Cu = *(*int32)(unsafe.Add(a, uint32(sN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Cu
	Cv = m.G1
	Cw = m.G15
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)))
	Cy = m.Env.PyErr_Format(m, Cx, Cv+60018, b+96)
	a = m.M
	ir = a4
	is = Q
	it = A + 92
	iu = 600
	goto an
id:
	Cz = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[647])))
	dI = m.T0[sP].(func(*base.Module, int32, int32) int32)(m, Q, CA)
	a = m.M
	if dI == 0 {
		io = a4
		ip = Q
		iq = 600
		goto ao
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+488))
	CB = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	CC = m.G28
	if CB == CC {
		goto ie
	}
	cQ = 0
	sU = -2147483646
	dJ = bF
	sV = aN
ig:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dI
	CD = m.G1
	CE = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[648])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = CE
	CF = Fn11261(m, dJ, sV, sU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = CF
	if cQ == 0 {
		goto bt
	}
	sW = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < sW {
		goto bt
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = sX
	if sX != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bt:
	sY = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < sY {
		goto do
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = sZ
	if sZ != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
do:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	s0 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < s0 {
		goto dp
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = s1
	if s1 != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
dp:
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = id
	s2 = 600
	bG = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if bG == id {
		im = id
		in = s2
		goto ap
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	CG = m.G29
	if s3 == CG {
		goto ih
	}
	CH = m.G12
	if s3 != CH {
		goto ii
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if s4 != 1 {
		ie = s4
		goto dq
	}
	CI = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(CI)))
	s5 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < s5 {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = s5 + 1
ij:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fp
	dL = fp
dr:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+492))
	tc = *(*int32)(unsafe.Add(a, uint32(ih)))
	if tc <= 1073741823 {
		goto ik
	}
	aG = dL
	dN = b + 492
O:
	tv = 0
	*(*int32)(unsafe.Add(a, uint32(dN))) = tv
	CX = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[561])))
	CY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	tx = *(*int32)(unsafe.Add(a, uint32(CY)+76))
	if tx == tv {
		goto il
	}
	CZ = m.T0[tx].(func(*base.Module, int32, int32, int32) int32)(m, l0, tw, aG)
	a = m.M
	ty = CZ
im:
	tz = 0
	if ty < tz {
		im = tz
		in = s2
		goto ap
	}
	tA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < tA {
		goto ds
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = tB
	if tB != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	dO = a4
	goto hK
ie:
	fo = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	sQ = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < sQ {
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(ic))) = sQ + 1
in:
	sR = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < sR {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = sR + 1
io:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fo
	sS = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < sS {
		goto dt
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = sT
	if sT != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
dt:
	cQ = ic
	sU = 3
	dJ = fo
	sV = b + 464
	goto ig
du:
	m.Env.X_Py_Dealloc(m, tu)
	a = m.M
	aG = ts
	dN = tt
	goto O
ik:
	tq = tc + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = tq
	tr = b + 492
	if tq != 0 {
		aG = dL
		dN = tr
		goto O
	}
	ts = dL
	tt = tr
	tu = ih
	goto du
ii:
	ai = m.Env.PyObject_GetIter(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ai
	if ai != 0 {
		goto ip
	}
	io = a4
	ip = Q
	iq = 600
	goto ao
iq:
	dK = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dK
	tb = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < tb {
		dL = dK
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = tb + 1
	dL = dK
	goto dr
dq:
	ig = A + 92
	if ie < 2 {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	CJ = m.G1
	CK = m.G35
	CL = *(*int32)(unsafe.Add(a, uint32(CK)))
	CM = m.Env.PyErr_Format(m, CL, CJ+102482, b+112)
	a = m.M
	fq = ig
	fr = 0
	fs = 600
	goto F
ih:
	s6 = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if s6 == 1 {
		goto iq
	}
	ie = s6
	goto dq
ir:
	s7 = 0
	s8 = 600
	if ie < s7 {
		fq = ig
		fr = s7
		fs = s8
		goto F
	}
	s9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s9
	ta = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ta + 21592
	CN = m.G35
	CO = *(*int32)(unsafe.Add(a, uint32(CN)))
	CP = m.Env.PyErr_Format(m, CO, ta+44210, b+128)
	a = m.M
	fq = ig
	fr = s9
	fs = s8
	goto F
ip:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+492))
	td = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < td {
		goto dv
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = te
	if te != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
dv:
	tf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = tf
	CQ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	tg = *(*int32)(unsafe.Add(a, uint32(CQ)+112))
	dM = m.T0[tg].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dM
	if dM == tf {
		goto is
	}
	th = 0
	CR = m.T0[tg].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	CS = Fn11412(m, CR, 1)
	a = m.M
	if th <= CS {
		goto it
	}
	im = th
	in = 600
	goto ap
is:
	tl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < tl {
		goto dw
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = tm
	if tm != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dw:
	tn = A + 92
	to = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = to
	CT = Fn11413(m)
	a = m.M
	if CT != 0 {
		ir = a4
		is = Q
		it = tn
		iu = 600
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	tp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tp + 21592
	CU = m.G35
	CV = *(*int32)(unsafe.Add(a, uint32(CU)))
	CW = m.Env.PyErr_Format(m, CV, tp+44210, b+144)
	a = m.M
	fq = tn
	fr = to
	fs = 600
	goto F
it:
	ti = *(*int32)(unsafe.Add(a, uint32(ai)))
	if !(ti <= 1073741823) {
		aG = dM
		dN = b + 460
		goto O
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = tj
	tk = b + 460
	if tj == 0 {
		ts = dM
		tt = tk
		tu = ai
		goto du
	}
	aG = dM
	dN = tk
	goto O
il:
	C0 = m.Env.PyObject_SetAttr(m, l0, tw, aG)
	a = m.M
	ty = C0
	goto im
v:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bH
	if bH != 0 {
		tV = bH
		goto eK
	}
	n = b
	o = i
	p = T
	y = 621
	q = U
	r = V
	s = W
	t = X
	u = Y
	v = d
	w = j
	x = c
	goto a
iu:
	tT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if tR != 0 {
		goto iv
	}
	tU = tT
iw:
	Db = m.Env.PyLong_FromLong(m, tU+4)
	a = m.M
	bH = Db
	goto v
eH:
	C8 = m.G22
	if tP != C8 {
		goto ix
	}
	Ee = *(*float64)(unsafe.Add(a, uint32(d)+8))
	C9 = m.Env.PyFloat_FromDouble(m, base.F64_add(Ee, float64(4)))
	a = m.M
	bH = C9
	goto v
eI:
	tR = ij & 2
	tS = int32(uint32(ij) >> 3)
	if tS == 1 {
		goto iu
	}
	if tS != 2 {
		goto iy
	}
	D6 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	D7 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	v1 = D6<<30 | D7
	if tR != 0 {
		goto iz
	}
	v2 = v1
iA:
	C3 = m.Env.PyLong_FromLongLong(m, v2+4)
	a = m.M
	bH = C3
	goto v
iy:
	C4 = m.G25
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)+48))
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)))
	C7 = m.T0[C6].(func(*base.Module, int32, int32) int32)(m, d, cR)
	a = m.M
	bH = C7
	goto v
iz:
	v2 = 0 - v1
	goto iA
ix:
	Da = m.Env.PyNumber_Add(m, d, cR)
	a = m.M
	bH = Da
	goto v
iv:
	tU = 0 - tT
	goto iw
eL:
	il = *(*int32)(unsafe.Add(a, uint32(b)+484))
	t0 = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < t0 {
		goto dx
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = t1
	if t1 != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	t2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t2 {
		goto dy
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = t3
	if t3 != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	t4 = m.Env.PyObject_Size(m, dQ)
	a = m.M
	if t4 != -1 {
		i = dQ
		i4 = t4
		h = T
		e = U
		f = V
		g = W
		k = X
		l = Y
		at = d
		au = j
		goto dW
	}
	goto d7
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 0
	n = b
	o = i
	p = T
	y = 621
	q = U
	r = V
	s = W
	t = X
	u = Y
	v = d
	w = j
	x = c
	goto a
b7:
	De = *(*int32)(unsafe.Add(a, uint32(tW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = De
	Df = m.G1
	Dg = m.G15
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)))
	Di = m.Env.PyErr_Format(m, Dh, Df+60018, b+80)
	a = m.M
	goto b8
w:
	d1 = dZ
	d2 = d0
	d3 = 0
	goto ah
dz:
	dZ = 0
	d0 = 601
	goto w
d3:
	uo = m.Env.PyErr_Occurred(m)
	a = m.M
	if uo == 0 {
		goto iB
	}
	Dl = m.G17
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)))
	Dn = m.Env.PyErr_GivenExceptionMatches(m, uo, Dm)
	a = m.M
	if Dn == 0 {
		goto dz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
iB:
	up = Fn11271(m, iy)
	a = m.M
	if up == 0 {
		goto dz
	}
	aL = up
	goto bI
d4:
	Dr = m.Env.PyObject_GetAttr(m, aL, uq)
	a = m.M
	C = Dr
	goto d5
d6:
	us = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < us {
		goto dA
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ut
	if ut != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
dA:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if aj == C {
		fA = 1
		goto bu
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)+84))
	if -1 < Dt {
		goto bv
	}
	Du = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if Du&64 == 0 {
		goto bv
	}
	Dv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	uu = *(*int32)(unsafe.Add(a, uint32(Dv)+84))
	if -1 < uu {
		goto dB
	}
	Dw = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if Dw&64 == 0 {
		goto dB
	}
	uv = 1
	if aj == C {
		dT = uv
		goto x
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aj)+172))
	if iz == 0 {
		goto iC
	}
	uw = *(*int32)(unsafe.Add(a, uint32(iz)+8))
	if 1 <= uw {
		goto iD
	}
	uA = 0
iE:
	fA = uA
bu:
	uI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < uI {
		goto dC
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = uJ
	if uJ != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
dC:
	uK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = uK
	fB = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if a5 == uK {
		goto dD
	}
	DF = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if DF == a6 {
		goto dD
	}
	DG = m.Env.PyException_SetTraceback(m, a5, a6)
	a = m.M
dD:
	fC = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = a5
	if fC == 0 {
		goto bw
	}
	uL = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < uL {
		goto bw
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = uM
	if uM != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
bw:
	if fB == 0 {
		goto bx
	}
	uN = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < uN {
		goto bx
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = uO
	if uO != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
bx:
	if a6 == 0 {
		goto by
	}
	uP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < uP {
		goto by
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = uQ
	if uQ != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
by:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bN
	if fA != 0 {
		goto iF
	}
	dZ = bN
	d0 = iw
	goto w
bv:
	DE = m.Env.PyErr_GivenExceptionMatches(m, aj, C)
	a = m.M
	fA = DE
	goto bu
dB:
	if uu&67108864 == 0 {
		goto bv
	}
	iD = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if 1 <= iD {
		goto iG
	}
	iJ = 0
dE:
	fA = iJ
	goto bu
x:
	uA = dT
	goto iE
iC:
	iC = aj
iH:
	if iC == 0 {
		goto iI
	}
	uz = *(*int32)(unsafe.Add(a, uint32(iC)+128))
	if uz != C {
		iC = uz
		goto iH
	}
	dT = uv
	goto x
iD:
	iA = iz + 16
	iB = uw + -1
iJ:
	ux = *(*int32)(unsafe.Add(a, uint32(iA)))
	uy = base.B2i32(ux == C)
	if ux == C {
		dT = uy
		goto x
	}
	if iB != 0 {
		iA = iA + 4
		iB = iB + -1
		goto iJ
	}
	dT = uy
	goto x
iI:
	Dx = m.G20
	dT = base.B2i32(C == Dx)
	goto x
iG:
	iE = C + 16
	uB = iD
iK:
	Dy = *(*int32)(unsafe.Add(a, uint32(iE)))
	if aj == Dy {
		goto iL
	}
	uC = uB + -1
	if uC != 0 {
		iE = iE + 4
		uB = uC
		goto iK
	}
	iF = 0
iM:
	cS = *(*int32)(unsafe.Add(a, uint32(C+16+iF<<2)))
	Dz = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)+84))
	if -1 < DA {
		goto y
	}
	DB = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+87)))
	if DB&64 == 0 {
		goto y
	}
	fz = 1
	if aj == cS {
		dU = fz
		goto z
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aj)+172))
	if iG == 0 {
		goto iN
	}
	uD = *(*int32)(unsafe.Add(a, uint32(iG)+8))
	if uD < 1 {
		goto y
	}
	iH = iG + 16
	uE = uD
iO:
	DC = *(*int32)(unsafe.Add(a, uint32(iH)))
	if DC == cS {
		dU = fz
		goto z
	}
	uF = uE + -1
	if uF == 0 {
		goto y
	}
	iH = iH + 4
	uE = uF
	goto iO
iL:
	iJ = 1
	goto dE
z:
	iJ = dU
	goto dE
iP:
	dU = 0
	goto z
y:
	uH = iF + 1
	if uH != iD {
		iF = uH
		goto iM
	}
	goto iP
iN:
	iI = aj
iQ:
	if iI == 0 {
		goto iR
	}
	uG = *(*int32)(unsafe.Add(a, uint32(iI)+128))
	if uG != cS {
		iI = uG
		goto iQ
	}
	dU = fz
	goto z
iR:
	DD = m.G20
	if cS == DD {
		dU = fz
		goto z
	}
	goto y
iF:
	fD = m.G1
	Fn11252(m, fD+68187, iw, fD+2891)
	a = m.M
	Fn11253(m, A, b+460, b+488, b+492)
	a = m.M
	DH = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[620])))
	iK = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[626])))
	DI = *(*int32)(unsafe.Add(a, uint32(iK)+12))
	dV = m.Env.X_PyDict_GetItem_KnownHash(m, DH, iK, DI)
	a = m.M
	if dV == 0 {
		goto iS
	}
	uR = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < uR {
		ak = dV
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = uR + 1
	ak = dV
dF:
	if bL != 0 {
		goto iT
	}
	uU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = uU + 65051
	DM = m.G43
	DN = *(*int32)(unsafe.Add(a, uint32(DM)))
	DO = m.Env.PyErr_Format(m, DN, uU+7274, b+32)
	a = m.M
	d1 = bN
	d2 = 603
	d3 = ak
	goto ah
dG:
	dZ = bN
	d0 = 602
	goto w
iS:
	uS = m.Env.PyErr_Occurred(m)
	a = m.M
	if uS == 0 {
		goto iU
	}
	DJ = m.G17
	DK = *(*int32)(unsafe.Add(a, uint32(DJ)))
	DL = m.Env.PyErr_GivenExceptionMatches(m, uS, DK)
	a = m.M
	if DL == 0 {
		goto dG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
iU:
	uT = Fn11271(m, iK)
	a = m.M
	if uT == 0 {
		goto dG
	}
	ak = uT
	goto dF
iT:
	uV = m.G1
	DP = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[652])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = DP
	DQ = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[653])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = DQ
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bL
	iL = 602
	DR = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	uW = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	dW = Fn11488(m, b+464, 3, DR+38, uW<<25>>31+int32(uint32(uW)>>2)&7)
	a = m.M
	if dW == 0 {
		d1 = bN
		d2 = iL
		d3 = ak
		goto ah
	}
	DS = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	DT = m.G28
	if DS == DT {
		goto iV
	}
	cT = 0
	dX = ak
	u1 = i3
	u2 = -2147483647
iW:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cT
	DU = Fn11261(m, dX, u1, u2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = DU
	if cT == 0 {
		goto bz
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < u3 {
		goto bz
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = u4
	if u4 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bz:
	u5 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < u5 {
		goto dH
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = u6
	if u6 != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
dH:
	u7 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < u7 {
		goto dI
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = u8
	if u8 != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
dI:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if dY != 0 {
		goto iX
	}
	dZ = 0
	d0 = iL
	goto w
iV:
	iM = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	uX = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < uX {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(iN))) = uX + 1
iY:
	uY = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < uY {
		goto iZ
	}
	*(*int32)(unsafe.Add(a, uint32(iM))) = uY + 1
iZ:
	uZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < uZ {
		goto dJ
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = u0
	if u0 != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
dJ:
	cT = iN
	dX = iM
	u1 = b + 428
	u2 = 2
	goto iW
iX:
	iO = 0
	DV = m.G5
	Fn11302(m, dY, iO, iO, DV)
	a = m.M
	u9 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < u9 {
		goto dK
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = va
	if va != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	dZ = iO
	d0 = iL
	goto w
dU:
	vp = 102944
	goto dV
}
