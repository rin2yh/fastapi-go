//go:build !arm64 && !amd64

package p19

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p18"
	"unsafe"
)

func Fn416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[1])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+3272))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn3699(m *base.Module, l0 int32, l1 int32) int32 {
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
	t8 = m.G20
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
	ue = m.G21
	if h5 == ue {
		goto dm
	}
	uf = m.G20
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
	uC = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[2])))
	e9 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[3])))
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
	iC = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[4])))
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
	uO = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[2])))
	fh = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[3])))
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
	iS = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[4])))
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
	uX = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[2])))
	fl = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[3])))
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
	po = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[4])))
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
	Bg = m.G62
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
	Bi = Fn3499(m, aV, ar)
	a = m.M
	hI = Bi
bd:
	if hI == 0 {
		goto E
	}
D:
	qi = m.G1
	Fn3477(m, qi+29997, p, qi+1979)
	a = m.M
	Fn3478(m, ai, b+152, b+136, b+140)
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
	Br = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[2])))
	hJ = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[3])))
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
	rG = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[4])))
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
	rM = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[5])))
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
	Fn3478(m, cZ, b+112, b+124, b+120)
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
	Fn3477(m, tH+29997, bd, tH+1979)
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
	ud = Fn3700(m, l0)
	a = m.M
	s = ud
	goto a1
dl:
	uc = Fn3694(m, l0)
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
	Ca = Fn3691(m)
	a = m.M
	if Ca != 0 {
		ts = h0
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR
	Cb = m.G1
	Cc = m.G38
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)))
	Ce = m.Env.PyErr_Format(m, Cd, Cb+37992, b+48)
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
	eR = uq + 18628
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
	uk = m.G38
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	um = m.Env.PyErr_Format(m, ul, uj+88972, b+16)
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
	ig = 18628
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ie + ig
	un = m.G38
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	up = m.Env.PyErr_Format(m, uo, ie+37992, b+32)
	a = m.M
	c2 = e3
	goto i
eb:
	ig = 89434
	goto ec
d5:
	us = m.G1
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if cb == 0 {
		eQ = 1
		eR = us + 89434
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cb
	ut = m.G1
	iq = m.T0[ca].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if iq == 0 {
		eQ = 2
		eR = ut + 18628
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iq
	uu = m.G1
	cc = m.T0[ca].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if cc == 0 {
		eQ = 3
		eR = uu + 18628
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cc
	ir = 0
	uv = m.T0[ca].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	uw = Fn3690(m, uv, 4)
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
	iv = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[6])))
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
	uE = m.G15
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
	fa = Fn3501(m, e9)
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
	uQ = m.G15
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
	fi = Fn3501(m, fh)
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
	A9 = Fn3502(m, ef, eg, eh, px)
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
	u2 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[2])))
	fn = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[3])))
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
	i7 = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[7])))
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
	vb = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[2])))
	fq = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[3])))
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
	o4 = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[7])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[8])))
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
	uZ = m.G15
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
	fm = Fn3501(m, fl)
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
	u4 = m.G15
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
	fo = Fn3501(m, fn)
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
	vh = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[9])))
	if vh == 0 {
		goto bC
	}
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[3])))
	aj = Fn3481(m, vj)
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
	ji = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[10])))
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
	vo = m.G50
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	Fn3531(m, vp, de, de, de)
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
	vd = m.G15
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
	fr = Fn3501(m, fq)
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
	vr = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[2])))
	fu = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[3])))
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
	jB = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[10])))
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
	cl = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[8])))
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
	vL = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[2])))
	fJ = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[3])))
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
	jX = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[11])))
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
	vU = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[2])))
	fN = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[3])))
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
	j7 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[11])))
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
	v3 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[2])))
	fR = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[3])))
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
	kf = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[12])))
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
	wc = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[2])))
	fV = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[3])))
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
	ko = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[13])))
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
	ks = Fn3495(m, Y, aC, dm)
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
	al = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[8])))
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
	wq = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[2])))
	f0 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[3])))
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
	kU = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[14])))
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
	k0 = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[15])))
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
	wD = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[2])))
	f4 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[3])))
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
	la = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[14])))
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
	Fn3459(m, Ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = G
	Aq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn3459(m, Aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	Fn3459(m, C)
	a = m.M
	Ar = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn3459(m, Ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = G
	As = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn3459(m, As)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = G
	At = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn3459(m, At)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = G
	Au = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn3459(m, Au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	Fn3626(m, cJ, b+120, b+116, b+112)
	a = m.M
	Fn3478(m, cJ, b+132, b+128, b+124)
	a = m.M
	Av = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[3])))
	cK = Fn3481(m, Aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cK
	if cK == G {
		goto s
	}
	Ax = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[4])))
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
	AF = Fn3493(m, l0, hq)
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
	Fn3479(m, cJ, AG, AH, AI)
	a = m.M
	AJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	AK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	AL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3522(m, cJ, AJ, AK, AL)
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
	vx = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ju
	vy = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[16])))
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
	vB = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[17])))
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
	vt = m.G15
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
	fv = Fn3501(m, fu)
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
	vN = m.G15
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
	fK = Fn3501(m, fJ)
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
	vW = m.G15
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
	fP = Fn3501(m, fN)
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
	v5 = m.G15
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
	fT = Fn3501(m, fR)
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
	we = m.G15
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
	fW = Fn3501(m, fV)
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
	ws = m.G15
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
	f1 = Fn3501(m, f0)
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
	xc = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[3])))
	cw = Fn3481(m, xc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cw
	dA = 773
	if cw == 0 {
		C = dx
		D = dA
		goto c
	}
	xd = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[7])))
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
	xl = Fn3493(m, l0, gm)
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
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[3])))
	cx = Fn3481(m, xn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cx
	dD = 775
	if cx == dC {
		aO = dD
		aP = dC
		goto h
	}
	xo = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[4])))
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
	xw = Fn3493(m, l0, gu)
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
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[3])))
	cy = Fn3481(m, xy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cy
	ma = 777
	if cy == dF {
		aO = ma
		aP = dF
		goto h
	}
	xz = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[18])))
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
	xE = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[3])))
	am = Fn3481(m, xE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = am
	gA = 778
	if am == gz {
		cI = gy
		goto n
	}
	xF = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[18])))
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
	xM = Fn3502(m, dG, dI, dH, mp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = xM
	xN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn3459(m, xN)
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
	xP = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[19])))
	F = Fn3644(m, ms, xP)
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
	xS = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[20])))
	ab = Fn3644(m, xR, xS)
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
	I = Fn3502(m, cz, my, mz, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = I
	xW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn3459(m, xW)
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
	Fn3475(m, dL, b+116, b+120, b+124)
	a = m.M
	v = m.Env.PySequence_List(m, I)
	a = m.M
	if v != 0 {
		goto fW
	}
	xX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn3459(m, xX)
	a = m.M
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	xY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn3459(m, xY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ac
	Fn3459(m, ac)
	a = m.M
	Fn3459(m, ac)
	a = m.M
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn3459(m, xZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	x0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn3459(m, x0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ac
	Fn3459(m, ac)
	a = m.M
	mF = m.G1
	Fn3477(m, mF+29997, 779, mF+1979)
	a = m.M
	Fn3478(m, dL, b+140, b+148, b+152)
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
	R = Fn3494(m, F, gK, 0)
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
	x2 = m.G11
	if R == x2 {
		goto cn
	}
	x3 = m.G12
	if R == x3 {
		goto cn
	}
	x4 = m.G5
	if R != x4 {
		goto fX
	}
cn:
	x5 = m.G11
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
	Fn3522(m, x7, gI, x8, gJ)
	a = m.M
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gN
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gN
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gN
aB:
	x9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ya = *(*int32)(unsafe.Add(a, uint32(b)+120))
	yb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3479(m, dL, x9, ya, yb)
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
	wF = m.G15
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
	f5 = Fn3501(m, f4)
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
	wM = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[2])))
	f8 = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[3])))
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
	lk = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[21])))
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
	bG = Fn3502(m, aF, du, dt, ls)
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
	wY = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	lA = 0
	wZ = m.Env.PyObject_VectorcallMethod(m, wY, b+64, int32(-2147483645), lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = wZ
	Fn3459(m, lz)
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
	w0 = m.G11
	if aG == w0 {
		goto cw
	}
	w1 = m.G12
	if aG == w1 {
		goto cw
	}
	w2 = m.G5
	if aG != w2 {
		goto f7
	}
cw:
	w3 = m.G11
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
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w6
	w7 = m.G54
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	w9 = Fn3502(m, w8, b+68, -2147483647, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = w9
	xa = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn3459(m, xa)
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
	wO = m.G15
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
	lj = Fn3501(m, f8)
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
	Fn3531(m, lK, gd, gd, gd)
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
	Fn3459(m, gI)
	a = m.M
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d4
	Ai = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn3459(m, Ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d4
	Fn3459(m, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d4
	Aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Ak = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Al = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3479(m, dL, Aj, Ak, Al)
	a = m.M
	oH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = oH + 17311
	Am = m.G42
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	Ao = m.Env.PyErr_Format(m, An, oH+6390, b)
	a = m.M
	oL = 780
	oM = d4
	goto f0
fW:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cA
	yc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn3459(m, yc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cA
	yd = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn3459(m, yd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cA
	ye = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3459(m, ye)
	a = m.M
	yf = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[24])))
	cB = Fn3494(m, F, yg, cA)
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
	Fn3459(m, mW)
	a = m.M
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dN
	yj = m.G1
	yk = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[3])))
	cC = Fn3481(m, yk)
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
	Fn3479(m, ae, Af, Ag, Ah)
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
	Fn3459(m, A)
	a = m.M
	Fn3459(m, ce)
	a = m.M
	Fn3459(m, B)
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
	m0 = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[14])))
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
	m5 = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[6])))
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
	yu = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[25])))
	m7 = 0
	yv = m.Env.PyObject_VectorcallMethod(m, yu, b+64, int32(-2147483645), m7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = yv
	Fn3459(m, K)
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
	Fn3459(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3475(m, ae, b+112, b+124, b+120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	nc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nc {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = nc + 1
gw:
	yw = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	yx = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[16])))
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
	yA = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[26])))
	yB = m.Env.PyObject_VectorcallMethod(m, yA, b+64, int32(-2147483647), ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = yB
	Fn3459(m, e)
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
	Fn3459(m, yT)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aJ
	Fn3459(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	Fn3459(m, aJ)
	a = m.M
	yU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn3459(m, yU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ
	yV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn3459(m, yV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	yW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn3459(m, yW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	yX = m.G62
	yY = *(*int32)(unsafe.Add(a, uint32(yX)))
	yZ = Fn3476(m, ae, yY)
	a = m.M
	if yZ == aJ {
		goto gA
	}
	nv = m.G1
	Fn3477(m, nv+29997, aI, nv+1979)
	a = m.M
	Fn3478(m, ae, b+148, b+156, b+136)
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
	Fn3459(m, y0)
	a = m.M
	dU = b + 136
aE:
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	y1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	y2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	y3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn3479(m, ae, y1, y2, y3)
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
	Fn3475(m, an, b+120, b+124, b+112)
	a = m.M
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nF
	zd = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[3])))
	cF = Fn3481(m, ze)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cF
	if cF == nF {
		goto p
	}
	zf = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[27])))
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
	nL = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[6])))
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
	cG = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[8])))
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
	Fn3459(m, zs)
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
	Fn3459(m, zt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dY
	zu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3459(m, zu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dY
	zv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn3459(m, zv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dY
	goto aF
gH:
	za = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn3459(m, za)
	a = m.M
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g4
	zb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3459(m, zb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g4
	zc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn3459(m, zc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g4
	goto cL
gA:
	y4 = m.G54
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)))
	y6 = Fn3476(m, ae, y5)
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
	Fn3479(m, ae, y7, y8, y9)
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
	yC = m.G11
	if aH == yC {
		goto cR
	}
	yD = m.G12
	if aH == yD {
		goto cR
	}
	yE = m.G5
	if aH != yE {
		goto gJ
	}
cR:
	yF = m.G11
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
	yI = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[3])))
	cE = Fn3481(m, yI)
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
	no = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[10])))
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
	yR = Fn3493(m, l0, gZ)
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
	Fn3459(m, zw)
	a = m.M
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aL
	zx = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn3459(m, zx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aL
	Fn3459(m, aL)
	a = m.M
	zy = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn3459(m, zy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aL
	zz = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn3459(m, zz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aL
	zA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn3459(m, zA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aL
	zB = m.G62
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	zD = Fn3476(m, an, zC)
	a = m.M
	if zD == aL {
		goto gQ
	}
	n2 = m.G1
	Fn3477(m, n2+29997, 792, n2+1979)
	a = m.M
	Fn3478(m, an, b+136, b+140, b+144)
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
	Fn3459(m, zE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n7
	zF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	zG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	zH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn3479(m, an, zF, zG, zH)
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
	zI = m.G54
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	zK = Fn3476(m, an, zJ)
	a = m.M
	if zK != 0 {
		goto gT
	}
	oy = 792
gU:
	z5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	z6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	z7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn3479(m, an, z5, z6, z7)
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
	Fn3459(m, z8)
	a = m.M
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hi
	Fn3459(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hi
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn3459(m, z9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hi
	Aa = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn3479(m, an, Aa, Ab, Ac)
	a = m.M
	goto aF
gT:
	n8 = m.G1
	Fn3477(m, n8+29997, 792, n8+1979)
	a = m.M
	Fn3478(m, an, b+144, b+140, b+136)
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
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[3])))
	ao = Fn3481(m, zM)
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
	Fn3459(m, zX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	Fn3459(m, ov)
	a = m.M
	Fn3459(m, ot)
	a = m.M
	Fn3459(m, ou)
	a = m.M
	zY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn3459(m, zY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	Fn3626(m, d2, b+108, b+104, b+100)
	a = m.M
	Fn3478(m, d2, b+116, b+128, b+132)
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
	Fn3479(m, d2, zZ, z0, z1)
	a = m.M
	z2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	z3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	z4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn3522(m, d2, z2, z3, z4)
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
	ob = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[27])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[28])))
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
	Fn3459(m, zW)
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
	Fn3479(m, cJ, AM, AN, AO)
	a = m.M
	AP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn3459(m, AP)
	a = m.M
	oX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = oX
	AQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn3459(m, AQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = oX
	AR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3459(m, AR)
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
	Bw = m.G54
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
	By = Fn3499(m, aW, as)
	a = m.M
	hO = By
c6:
	if hO == 0 {
		ah = p
		goto k
	}
aM:
	qu = m.G1
	Fn3477(m, qu+29997, p, qu+1979)
	a = m.M
	Fn3478(m, ai, b+140, b+136, b+152)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	qv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < qv {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = qv + 1
hd:
	BG = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[5])))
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
	Fn3478(m, cV, b+108, b+104, b+100)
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
	Bo = m.G18
	hI = base.B2i32(ar == Bo)
	goto bd
dT:
	qm = m.Env.PyErr_Occurred(m)
	a = m.M
	if qm == 0 {
		goto c9
	}
	Bt = m.G15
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
	hK = Fn3501(m, hJ)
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
	BE = m.G18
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
	Fn3459(m, BQ)
	a = m.M
	q9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q9
	Fn3459(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q9
	BR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn3459(m, BR)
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
	at = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[28])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[28])))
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
func Fn8434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, kc, b, dV, bA, dW, cr, dX, cs, dY, ct, dZ, kd, ke, cu, d0 int32
	var cv, d1, cw, d2, bB, kf, kg, kh, ki, kj, d3, d4, cx, cy, kk, cz int32
	var cA, aw, ax, kl, km, kn, ko, d5, aM, aN, c, bC, d6, kp, cB, kq int32
	var aO, d7, d8, kr, ks, kt, d9, cC, U, ku, kv, bD, bE, ea, eb, ec int32
	var ed, aP, ee, ay, ef, kw, eg, eh, ei, ej, ek, e, cD, aQ, kx, ky int32
	var kz, kA, el, em, en, eo, ep, kB, cE, kC, aR, eq, er, kD, kE, kF int32
	var es, cF, ae, kG, et, kH, eu, kI, kJ, w, cG, ev, ew, ex, kK, kL int32
	var bF, bG, ey, ez, eA, eB, eC, az, aS, eD, x, eE, eF, eG, eH, eI int32
	var eJ, kM, kN, kO, kP, eK, eL, eM, eN, eO, eP, kQ, eQ, kR, eR, kS int32
	var kT, H, eS, kU, eT, kV, eU, kW, kX, n, kY, kZ, k0, eV, eW, cH int32
	var k1, cI, bH, eX, I, cJ, eY, k2, cK, k3, aT, eZ, e0, k4, k5, k6 int32
	var e1, cL, e2, e3, k7, cM, k8, aU, e4, e5, k9, la, lb, e6, cN, af int32
	var lc, e7, ld, e8, le, lf, y, cO, e9, fa, fb, lg, lh, bI, bJ, fc int32
	var fd, fe, ff, fg, fh, aA, fi, z, fj, fk, cP, cQ, fl, fm, bK, li int32
	var lj, lk, ll, fn, fo, fp, fq, fr, aB, lm, cR, ag, ln, fs, cS, ft int32
	var cT, fu, lo, bL, A, B, lp, fv, lq, fw, lr, ls, aV, aW, lt, lu int32
	var lv, cU, fx, lw, cV, lx, aX, fy, fz, ly, lz, lA, fA, cW, cX, fB int32
	var lB, fC, lC, lD, lE, lF, bM, fD, fE, lG, cY, lH, aY, fF, fG, lI int32
	var lJ, lK, fH, cZ, lL, fI, lM, lN, ah, lO, fJ, lP, fK, lQ, lR, C int32
	var c0, fL, fM, fN, lS, lT, bN, bO, fO, fP, fQ, fR, fS, fT, aC, fU int32
	var D, fV, fW, fX, c1, fY, fZ, f0, lU, lV, lW, lX, f1, f2, f3, f4 int32
	var f5, f6, aD, lY, c2, ai, lZ, f7, c3, f8, c4, f9, l4, bP, aj, ak int32
	var l5, ga, l6, gb, l7, l8, v, aZ, l9, ma, mb, aE, mc, c5, al, md int32
	var gc, c6, gd, c7, ge, me, am, an, ao, mf, gf, mg, gg, mh, mi, J int32
	var gh, gi, gj, gk, mj, mk, ml, mm, bQ, gl, gm, gn, gp, gq, gr, gs int32
	var gt, gu, gv, gw, aF, mn, mo, mp, bR, gx, gy, gz, i, c8, mq, mr int32
	var K, V, ms, mt, bS, bT, gA, gB, gC, gD, gE, a0, c9, gF, mu, mv int32
	var W, gG, f, gH, gI, gJ, gK, gL, gM, mw, mx, gN, gO, a1, gP, my int32
	var gQ, da, gR, gS, a2, mz, mA, mB, mC, db, gT, gU, mD, mE, mF, a3 int32
	var gV, dc, gW, gX, dd, gY, a4, a5, gZ, o, g0, g1, de, mG, df, aG int32
	var a6, g2, g3, g4, dg, mH, g5, g6, mI, mJ, mK, g7, mL, mM, g8, g9 int32
	var ha, hb, hc, hd, he, hf, hg, p, d, a7, dh, mN, mO, mP, mQ, hh int32
	var di, hi, mR, hj, mS, mT, mU, mV, a8, mW, hk, mX, mY, bU, dj, hl int32
	var a9, hm, aH, hn, dk, ho, mZ, dl, hp, m0, dm, dn, hq, ba, hr, hs int32
	var ht, hu, q, r, s, bb, bc, bd, be, hv, bV, hw, hx, hy, hz, hA int32
	var hB, hC, X, m1, m2, bW, bX, hD, hE, hF, hG, bf, aI, hH, hI, m3 int32
	var m4, Y, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, j, hS, m5, m6, hT int32
	var hU, bg, hV, m7, hW, do, hX, hY, bh, m8, m9, na, nb, dp, hZ, h0 int32
	var h1, nc, nd, ne, bi, h2, dq, h3, dr, h4, h5, bj, bk, h6, t, bY int32
	var h7, h8, ds, nf, dt, aJ, bl, h9, ia, ib, du, ng, ic, id, nh, ni int32
	var nj, dv, nk, nl, ie, ig, ih, ii, ij, ik, il, im, in, k, bm, L int32
	var dw, nm, nn, no, np, io, ip, bn, iq, ir, is, dx, it, bo, iu, bZ int32
	var iv, iw, ix, iy, b0, iz, iA, iB, iC, iD, iE, iF, dy, dz, dA, dB int32
	var dC, E, F, dD, dE, dF, iG, b1, iH, iI, iJ, iK, iL, iM, Z, nq int32
	var nr, b2, b3, iN, iO, iP, iQ, bp, aK, iR, iS, ns, nt, aa, iT, iU int32
	var iV, iW, iX, iY, iZ, i0, i1, l, i2, nu, nv, i3, i4, b4, i5, nw int32
	var i6, b5, i7, i8, bq, nx, ny, nz, nA, dG, i9, ja, jb, nB, nC, nD int32
	var br, jc, bs, jd, bt, bu, je, u, b6, jf, jg, dH, nE, dI, aL, bv int32
	var jh, ji, jj, b7, nF, jk, nG, nH, jl, jm, jn, jo, jp, nI, nJ, nK int32
	var jq, jr, js, jt, ju, jv, ab, G, bw, dJ, jw, jx, jy, ap, jz, jA int32
	var bx, jB, jC, dK, ac, ad, jD, dL, dM, g, h, b8, N, O, P, Q int32
	var R, S, T, b9, jE, jF, ca, jG, jH, cb, jI, jJ, cc, jK, jL, jM int32
	var dN, dO, dP, dQ, dR, dS, dT, cd, ce, cf, cg, ch, ci, cj, jN, jO int32
	var aq, ar, as, at, au, av, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY int32
	var ck, jZ, j0, cl, j1, j2, cm, j3, j4, by, cn, nL, nM, nN, co, j5 int32
	var j6, cp, j7, j8, cq, j9, ka, kb, bz int32
	var nO, nP int64
	_, _, _, _, _, _, _, _, _, _, _ = kh, mC, mF, mK, nb, ne, nj, nA, nD, nK, nN
	dU = 0
	kc = m.G0
	b = kc - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
	dV = m.G1
	nO = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = nP
	if l3 == dU {
		goto ad
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA < 0 {
		goto h
	}
	if bA == 0 {
		goto ad
	}
	dW = l1 + l2<<2
	switch l2 {
	case 0:
		goto bq
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto br
	default:
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 3
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB + 27708
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bB + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bB + 18628
	kf = m.G13
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, bB+88888, b+144)
	a = m.M
i:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cp == 0 {
		goto q
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < j7 {
		goto q
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = j8
	if j8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
q:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cq == 0 {
		goto r
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < j9 {
		goto r
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ka
	if ka != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
r:
	kb = m.G1
	Fn8293(m, kb+27676, 528, kb+1768)
	a = m.M
	bz = 0
j:
	m.G0 = b + 256
	return bz
h:
	co = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if co == 0 {
		goto i
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < j5 {
		goto i
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = j6
	if j6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 3
	cn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cn + 27708
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cn + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cn + 18628
	nL = m.G13
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	nN = m.Env.PyErr_Format(m, nM, cn+88888, b+176)
	a = m.M
	goto h
bt:
	by = ax + 2
	goto f
bu:
	by = ax + 3
	goto f
bv:
	by = l2 + cy
	goto f
k:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+212))
	c = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bC
	d6 = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[31])))
	cB = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[32])))
	kq = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, kp, cB, kq)
	a = m.M
	if aO == bC {
		goto bw
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d7 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d7 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aO
	U = aO
by:
	ku = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kv = m.G28
	if ku == kv {
		goto bz
	}
	aP = U
	ee = b + 228
	ay = 0
	ef = -2147483647
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ay
	kw = Fn8288(m, aP, ee, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kw
	if ay == 0 {
		goto s
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eg {
		goto s
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eh
	if eh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ej {
		goto ag
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ek
	if ek != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if e != 0 {
		goto bB
	}
	cD = ei
ah:
	aQ = 0
	N = aQ
	O = aQ
	P = cD
	Q = aQ
	R = aQ
	S = aQ
	T = 531
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if b9 == 0 {
		goto t
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jE {
		goto t
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jF
	if jF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
t:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ca == 0 {
		goto u
	}
	jG = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jG {
		goto u
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jH
	if jH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
u:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cb == 0 {
		goto v
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jI {
		goto v
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jJ
	if jJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
v:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cc == 0 {
		goto w
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jK {
		goto w
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jL
	if jL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
w:
	jM = m.G1
	Fn8293(m, jM+27676, T, jM+1768)
	a = m.M
	dN = N
	dO = O
	dP = P
	dQ = Q
	dR = R
	dS = S
	dT = 0
bC:
	if dO == 0 {
		aq = dN
		ar = dP
		as = dQ
		at = dR
		au = dS
		av = dT
		goto x
	}
	cd = dN
	ce = dO
	cf = dP
	cg = dQ
	ch = dR
	ci = dS
	cj = dT
bD:
	jN = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jN {
		aq = cd
		ar = cf
		as = cg
		at = ch
		au = ci
		av = cj
		goto x
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jO
	if jO != 0 {
		aq = cd
		ar = cf
		as = cg
		at = ch
		au = ci
		av = cj
		goto x
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	aq = cd
	ar = cf
	as = cg
	at = ch
	au = ci
	av = cj
x:
	if aq == 0 {
		goto y
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jP {
		goto y
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jQ
	if jQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	if as == 0 {
		goto z
	}
	jR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jR {
		goto z
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jS
	if jS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
z:
	if at == 0 {
		goto A
	}
	jT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jT {
		goto A
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jU
	if jU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
A:
	if au == 0 {
		goto B
	}
	jV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jV {
		goto B
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jW
	if jW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
B:
	if ar == 0 {
		goto C
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jX {
		goto C
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jY
	if jY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
C:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ck == 0 {
		goto D
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jZ {
		goto D
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = j0
	if j0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
D:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cl == 0 {
		goto E
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < j1 {
		goto E
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = j2
	if j2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
E:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cm == 0 {
		bz = av
		goto j
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < j3 {
		bz = av
		goto j
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = j4
	if j4 != 0 {
		bz = av
		goto j
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	bz = av
	goto j
ai:
	d3 = 3
	d4 = l2 & d3
	if d4 == d3 {
		cA = l2
		goto bE
	}
	cx = b + 208 + l2<<2
	cy = 0
bF:
	kk = *(*int32)(unsafe.Add(a, uint32(cx)))
	if kk == 0 {
		goto bv
	}
	cz = cy + 1
	if d4^cz != 3 {
		cx = cx + 4
		cy = cz
		goto bF
	}
	cA = l2 + cz
bE:
	if uint32(l2) < 3 {
		goto k
	}
	aw = b + 208 + cA<<2
	ax = cA
bG:
	kl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if kl == 0 {
		by = ax
		goto f
	}
	km = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if km != 0 {
		goto bH
	}
	by = ax + 1
	goto f
bq:
	ki = m.G1
	kj = Fn8395(m, l3, dW, b+224, b+208, l2, bA, ki+27708)
	a = m.M
	if kj < 0 {
		goto h
	}
	goto ai
ad:
	if l2 != 3 {
		goto bs
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	d0 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < d0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = d0 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = d1 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < d2 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = d2 + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cw
	goto k
ae:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dZ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dZ + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ct
	kd = m.G1
	ke = Fn8395(m, l3, dW, b+224, b+208, l2, bA, kd+27708)
	a = m.M
	if ke < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto ai
af:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dY + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cs
	goto ae
br:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dX {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dX + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cr
	goto af
bH:
	kn = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if kn == 0 {
		goto bt
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	if ko == 0 {
		goto bu
	}
	d5 = ax + 4
	if d5 != 3 {
		aw = aw + 16
		ax = d5
		goto bG
	}
	goto k
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	kx = m.G11
	if aM == kx {
		goto aj
	}
	ky = m.G12
	if aM == ky {
		goto aj
	}
	kz = m.G5
	if aM != kz {
		goto bO
	}
aj:
	kA = m.G11
	en = base.B2i32(aM == kA)
bP:
	if en == 0 {
		goto ak
	}
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eo
	ep = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[31])))
	cE = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[33])))
	kC = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, kB, cE, kC)
	a = m.M
	if aR == eo {
		goto bQ
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eq + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aR
	ae = aR
bS:
	kG = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[34])))
	kH = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(kH)+72))
	if eu == 0 {
		goto bT
	}
	kI = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, ae, et)
	a = m.M
	w = kI
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = w
	cG = 532
	if w == 0 {
		dM = cG
		goto F
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ev {
		goto al
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ew
	if ew != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ex
	kK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kL = m.G28
	if kK == kL {
		goto bV
	}
	eC = b + 228
	az = ex
	aS = w
	eD = -2147483647
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = az
	x = Fn8288(m, aS, eC, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = x
	if az == 0 {
		goto G
	}
	eE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eE {
		goto G
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eF
	if eF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
G:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eH {
		goto am
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eI
	if eI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
am:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eJ
	if x == eJ {
		g = eG
		h = cG
		goto a
	}
	kM = m.G11
	if x == kM {
		goto an
	}
	kN = m.G12
	if x == kN {
		goto an
	}
	kO = m.G5
	if x != kO {
		goto bX
	}
an:
	kP = m.G11
	eM = base.B2i32(x == kP)
bY:
	eN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eN {
		goto ao
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eO
	if eO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eP
	if eM == eP {
		goto ak
	}
	kQ = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[35])))
	kR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(kR)+72))
	if eR == 0 {
		goto bZ
	}
	kS = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, c, eQ)
	a = m.M
	H = kS
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = H
	eS = 0
	if H != 0 {
		goto b1
	}
	g = eS
	h = 533
a:
	b8 = 0
	N = b8
	O = e
	P = g
	Q = b8
	R = b8
	S = b8
	T = h
	goto d
bw:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto ap
	}
	kr = m.G15
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, d8, ks)
	a = m.M
	if kt != 0 {
		goto b2
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d9
	cD = d9
	goto ah
ap:
	cC = Fn8296(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cC
	if cC != 0 {
		U = cC
		goto by
	}
	cD = 0
	goto ah
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bz:
	bD = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ea {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ea + 1
b3:
	eb = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eb {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eb + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bE
	ec = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ec {
		goto aq
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ed
	if ed != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aq:
	aP = bE
	ee = b + 224
	ay = bD
	ef = 2
	goto bA
bO:
	el = 0
	em = m.Env.PyObject_IsTrue(m, aM)
	a = m.M
	if el <= em {
		en = em
		goto bP
	}
	g = el
	h = 532
	goto a
F:
	g = 0
	h = dM
	goto a
ar:
	dL = 0
	N = H
	O = e
	P = eS
	Q = dL
	R = dL
	S = dL
	T = 534
	goto d
e:
	jD = 0
	N = H
	O = e
	P = ac
	Q = I
	R = jD
	S = jD
	T = ad
	goto d
l:
	ac = 0
	ad = 539
	goto e
as:
	nq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	nr = m.G28
	if nq == nr {
		goto b5
	}
	bp = Z
	aK = 0
	iR = b + 224 | 4
	iS = -2147483647
b6:
	ns = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ns
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aK
	nt = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aa
	if aa == 0 {
		goto l
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iT {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = iT + 1
b7:
	iU = m.Env.PyObject_Vectorcall(m, bp, iR, iS, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = iU
	if aK == 0 {
		goto H
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iV {
		goto H
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iW
	if iW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	iX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iX {
		goto at
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iY
	if iY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iZ {
		goto au
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = i0
	if i0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
au:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = i1
	if iU == i1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+240))
	i2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nu = m.G21
	if i2 == nu {
		goto b8
	}
	nv = m.G20
	if i2 != nv {
		goto b9
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if i3 != 2 {
		bq = i3
		goto av
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i5 {
		i6 = i4
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = i5 + 1
	nw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	i6 = nw
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < i7 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = i7 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b5
	bt = b5
	bu = b4
aw:
	je = *(*int32)(unsafe.Add(a, uint32(l)))
	if je <= 1073741823 {
		goto cc
	}
	ab = bt
	G = bu
	bw = b + 240
m:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(bw))) = dJ
	jw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jw {
		goto ax
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jx
	if jx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ax:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jy
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jy
	ap = m.Env.PyNumber_Add(m, ab, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ap
	if ap != 0 {
		goto cd
	}
	N = G
	O = e
	P = dJ
	Q = I
	R = ab
	S = 0
	T = 542
	goto d
ak:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e2
	e3 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[31])))
	cM = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[33])))
	k8 = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, k7, cM, k8)
	a = m.M
	if aU == e2 {
		goto ce
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e4 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = e4 + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aU
	af = aU
cg:
	lc = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[37])))
	ld = *(*int32)(unsafe.Add(a, uint32(af)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if e8 == 0 {
		goto ch
	}
	le = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, af, e7)
	a = m.M
	y = le
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
	cO = 544
	if y == 0 {
		dM = cO
		goto F
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < e9 {
		goto ay
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fa
	if fa != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ay:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fb
	lg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lh = m.G28
	if lg == lh {
		goto cj
	}
	fg = b + 228
	fh = y
	aA = fb
	fi = -2147483647
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aA
	z = Fn8288(m, fh, fg, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = z
	if aA == 0 {
		goto I
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fj {
		goto I
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fk
	if fk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
I:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	fl = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fl {
		goto az
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fm
	if fm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	if z != 0 {
		goto cl
	}
	bK = 0
	N = bK
	O = e
	P = bK
	Q = bK
	R = cP
	S = bK
	T = cO
	goto d
bQ:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto aA
	}
	kD = m.G15
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = m.Env.PyErr_GivenExceptionMatches(m, er, kE)
	a = m.M
	if kF != 0 {
		goto cm
	}
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = es
	g = es
	h = 532
	goto a
aA:
	cF = Fn8296(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cF
	if cF != 0 {
		ae = cF
		goto bS
	}
	g = 0
	h = 532
	goto a
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bT:
	kJ = m.Env.PyObject_GetAttr(m, ae, et)
	a = m.M
	w = kJ
	goto bU
bV:
	bF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ey {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ey + 1
cn:
	ez = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ez {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ez + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bG
	eA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eA {
		goto aB
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eB
	if eB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	eC = b + 224
	az = bF
	aS = bG
	eD = 2
	goto bW
bX:
	eK = 0
	eL = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eL < eK {
		g = eK
		h = cG
		goto a
	}
	eM = eL
	goto bY
bZ:
	kT = m.Env.PyObject_GetAttr(m, c, eQ)
	a = m.M
	H = kT
	goto b0
b1:
	kU = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[38])))
	kV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(kV)+72))
	if eU == 0 {
		goto cp
	}
	kW = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, c, eT)
	a = m.M
	n = kW
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = n
	if n == 0 {
		goto ar
	}
	kY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kZ = m.G20
	if kY != kZ {
		goto aC
	}
	k0 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, n)
	a = m.M
	if k0 == 0 {
		goto aC
	}
	eV = *(*int32)(unsafe.Add(a, uint32(n)))
	if eV <= 1073741823 {
		goto cr
	}
	I = n
J:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cJ
	eY = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[31])))
	cK = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[39])))
	k3 = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, k2, cK, k3)
	a = m.M
	if aT == cJ {
		goto cs
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eZ {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eZ + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aT
	Z = aT
	goto as
cp:
	kX = m.Env.PyObject_GetAttr(m, c, eT)
	a = m.M
	n = kX
	goto cq
aD:
	if 1073741823 < cI {
		I = bH
		goto J
	}
	eX = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eX
	if eX != 0 {
		I = bH
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	I = bH
	goto J
aC:
	cH = m.Env.PySequence_List(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cH
	if cH == 0 {
		goto ar
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(n)))
	cI = k1
	bH = cH
	goto aD
cr:
	eW = eV + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = eW
	cI = eW
	bH = n
	goto aD
cs:
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 == 0 {
		goto aE
	}
	k4 = m.G15
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_GivenExceptionMatches(m, e0, k5)
	a = m.M
	if k6 != 0 {
		goto cu
	}
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e1
	ac = e1
	ad = 539
	goto e
aE:
	cL = Fn8296(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cL
	if cL != 0 {
		Z = cL
		goto as
	}
	goto l
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
ce:
	e5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e5 == 0 {
		goto aF
	}
	k9 = m.G15
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_GivenExceptionMatches(m, e5, la)
	a = m.M
	if lb != 0 {
		goto cv
	}
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e6
	g = e6
	h = 544
	goto a
aF:
	cN = Fn8296(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cN
	if cN != 0 {
		af = cN
		goto cg
	}
	g = 0
	h = 544
	goto a
cv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
ch:
	lf = m.Env.PyObject_GetAttr(m, af, e7)
	a = m.M
	y = lf
	goto ci
cj:
	bI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fc {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = fc + 1
cw:
	fd = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fd {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fd + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bJ
	fe = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fe {
		goto aG
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ff
	if ff != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aG:
	fg = b + 224
	fh = bJ
	aA = bI
	fi = 2
	goto ck
cl:
	li = m.G11
	if z == li {
		goto aH
	}
	lj = m.G12
	if z == lj {
		goto aH
	}
	lk = m.G5
	if z != lk {
		goto cy
	}
aH:
	ll = m.G11
	fp = base.B2i32(z == ll)
cz:
	fq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fq {
		goto aI
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fr
	if fr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	if fp == 0 {
		goto cA
	}
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lm = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	cR = lm
cB:
	ag = *(*int32)(unsafe.Add(a, uint32(cR)))
	if ag == 0 {
		goto cC
	}
	ln = m.G5
	if ag != ln {
		goto cD
	}
cC:
	fs = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if fs != 0 {
		cR = fs
		goto cB
	}
	cS = 0
	bL = cS
	A = cS
	B = cS
cE:
	lp = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[40])))
	lq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	if fw == 0 {
		goto cF
	}
	lr = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, c, fv)
	a = m.M
	aV = lr
cG:
	if aV != 0 {
		goto cH
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aW
	lt = m.G19
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = Fn8405(m, aB, lu)
	a = m.M
	if lv != 0 {
		goto cI
	}
	E = aW
	F = 546
c:
	dD = E
	dE = 0
	dF = F
aJ:
	iG = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = bL
	if b1 == 0 {
		goto K
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iH {
		goto K
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iI
	if iI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
K:
	if A == 0 {
		goto L
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iJ {
		goto L
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iK
	if iK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if B == 0 {
		goto M
	}
	iL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iL {
		goto M
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iM
	if iM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	N = 0
	O = e
	P = dD
	Q = dE
	R = cP
	S = aV
	T = dF
	goto d
cy:
	fn = 0
	fo = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if fo < fn {
		g = fn
		h = cO
		goto a
	}
	fp = fo
	goto cz
n:
	E = 0
	F = 551
	goto c
N:
	dN = 0
	dO = e
	dP = dy
	dQ = dz
	dR = dA
	dS = dB
	dT = dC
	goto bC
aK:
	m1 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	m2 = m.G28
	if m1 == m2 {
		goto cJ
	}
	bf = X
	aI = 0
	hH = b + 224 | 4
	hI = -2147483647
cK:
	m3 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = m3
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aI
	m4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Y
	if Y == 0 {
		goto n
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hJ {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = hJ + 1
cL:
	hK = m.Env.PyObject_Vectorcall(m, bf, hH, hI, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hK
	if aI == 0 {
		goto O
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hL {
		goto O
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hM
	if hM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	hN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hN {
		goto aL
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hO
	if hO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hP {
		goto aM
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hQ
	if hQ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aM:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hR
	if hK == hR {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+240))
	hS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m5 = m.G21
	if hS == m5 {
		goto cM
	}
	m6 = m.G20
	if hS != m6 {
		goto cN
	}
	hT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hT != 2 {
		bh = hT
		goto aN
	}
	hU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hV {
		hW = hU
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hV + 1
	m7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hW = m7
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bg
	do = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(do)))
	if hX <= 1073741823 {
		dr = do
		h4 = hX
		h5 = bg
		goto aO
	}
	bj = do
	bk = bg
aP:
	h6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if h6 <= 1073741823 {
		goto cP
	}
	k = bj
	bm = b + 240
	L = bk
o:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(bm))) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dw
	nm = m.G11
	if k == nm {
		goto aQ
	}
	nn = m.G12
	if k == nn {
		goto aQ
	}
	no = m.G5
	if k != no {
		goto cQ
	}
aQ:
	np = m.G11
	ip = base.B2i32(k == np)
cR:
	if ip == 0 {
		goto cS
	}
	bn = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bn
	if bn != 0 {
		goto cT
	}
	bZ = 558
P:
	dD = L
	dE = k
	dF = bZ
	goto aJ
g:
	hv = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = bP
	if bV == 0 {
		goto Q
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hw {
		goto Q
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hx
	if hx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
Q:
	if ak == 0 {
		goto R
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hy {
		goto R
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hz
	if hz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
R:
	hA = 0
	if aj == hA {
		goto S
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hB {
		goto S
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hC
	if hC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
S:
	N = 0
	O = e
	P = be
	Q = bb
	R = hA
	S = bc
	T = bd
	goto d
b:
	bb = 0
	bc = q
	bd = r
	be = s
	goto g
T:
	q = i
	r = V
	s = 0
	goto b
aR:
	if hn == 0 {
		goto cU
	}
	dk = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dk
	if dk != 0 {
		goto cV
	}
	bb = d
	bc = i
	bd = 588
	be = p
	goto g
U:
	bU = 0
	dj = m.Env.PyList_New(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dj
	hl = 591
	if dj == bU {
		g = bU
		h = hl
		goto a
	}
	a9 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a9
	if a9 == 0 {
		g = bU
		h = hl
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hm {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hm + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = dj
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = c
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aH
	dy = aH
	dz = aH
	dA = aH
	dB = aH
	dC = a9
	goto N
aS:
	lO = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[37])))
	lP = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if fK == 0 {
		goto cX
	}
	lQ = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, ah, fJ)
	a = m.M
	C = lQ
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = C
	c0 = 560
	if C == 0 {
		dM = c0
		goto F
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fL {
		goto aT
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fM
	if fM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aT:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fN
	lS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lT = m.G28
	if lS == lT {
		goto cZ
	}
	fS = b + 228
	fT = C
	aC = fN
	fU = -2147483647
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aC
	D = Fn8288(m, fT, fS, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = D
	if aC == 0 {
		goto V
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fV {
		goto V
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fW
	if fW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
V:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fX
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	fY = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fY {
		goto aU
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = fZ
	if fZ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aU:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f0
	if D == f0 {
		g = fX
		h = c0
		goto a
	}
	lU = m.G11
	if D == lU {
		goto aV
	}
	lV = m.G12
	if D == lV {
		goto aV
	}
	lW = m.G5
	if D != lW {
		goto c1
	}
aV:
	lX = m.G11
	f3 = base.B2i32(D == lX)
c2:
	f4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f4 {
		goto aW
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f5
	if f5 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aW:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f6
	if f3 == f6 {
		goto U
	}
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	c2 = lY
c3:
	ai = *(*int32)(unsafe.Add(a, uint32(c2)))
	if ai == 0 {
		goto c4
	}
	lZ = m.G5
	if ai != lZ {
		goto c5
	}
c4:
	f7 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if f7 != 0 {
		c2 = f7
		goto c3
	}
	c3 = 0
	bP = c3
	aj = c3
	ak = c3
c6:
	l5 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[40])))
	l6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if gb == 0 {
		goto c7
	}
	l7 = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, e, ga)
	a = m.M
	v = l7
c8:
	if v != 0 {
		goto c9
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aZ
	l9 = m.G19
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = Fn8405(m, aD, ma)
	a = m.M
	if mb != 0 {
		goto da
	}
	q = 0
	r = 565
	s = aZ
	goto b
db:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn8270(m, lL)
	a = m.M
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fI
	lM = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn8270(m, lM)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn8270(m, lN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fI
	Fn8410(m, aB, A, bL, B)
	a = m.M
	goto U
cA:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fD
	fE = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[31])))
	cY = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[33])))
	lH = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, lG, cY, lH)
	a = m.M
	if aY == fD {
		goto dc
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fF {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fF + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aY
	ah = aY
	goto aS
cD:
	ft = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ft {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ft + 1
de:
	cT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fu {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fu + 1
df:
	lo = m.Env.PyException_GetTraceback(m, ag)
	a = m.M
	bL = ag
	A = cT
	B = lo
	goto cE
cF:
	ls = m.Env.PyObject_GetAttr(m, c, fv)
	a = m.M
	aV = ls
	goto cG
cI:
	cX = m.G1
	Fn8293(m, cX+27676, 546, cX+1768)
	a = m.M
	Fn8406(m, aB, b+244, b+240, b+248)
	a = m.M
	fB = 0
	lB = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[41])))
	fC = Fn8412(m, aN, lB)
	a = m.M
	if fB <= fC {
		goto dg
	}
	E = fB
	F = 548
	goto c
cH:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cU
	fx = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[31])))
	cV = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[39])))
	lx = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, lw, cV, lx)
	a = m.M
	if aX == cU {
		goto dh
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fy {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fy + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aX
	X = aX
	goto aK
dh:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		goto aX
	}
	ly = m.G15
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_GivenExceptionMatches(m, fz, lz)
	a = m.M
	if lA != 0 {
		goto dj
	}
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fA
	E = fA
	F = 551
	goto c
aX:
	cW = Fn8296(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cW
	if cW != 0 {
		X = cW
		goto aK
	}
	goto n
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
dg:
	if fC == 0 {
		goto db
	}
	lC = m.Env.PyThreadState_Get(m)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	lE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	lF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn8320(m, lC, lD, lE, lF)
	a = m.M
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bM
	E = bM
	F = 549
	goto c
dc:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto aY
	}
	lI = m.G15
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, fG, lJ)
	a = m.M
	if lK != 0 {
		goto dk
	}
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fH
	g = fH
	h = 560
	goto a
aY:
	cZ = Fn8296(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cZ
	if cZ != 0 {
		ah = cZ
		goto aS
	}
	g = 0
	h = 560
	goto a
dk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
cX:
	lR = m.Env.PyObject_GetAttr(m, ah, fJ)
	a = m.M
	C = lR
	goto cY
cZ:
	bN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fO {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fO + 1
dl:
	fP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fP {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fP + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bO
	fQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fQ {
		goto aZ
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fR
	if fR != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aZ:
	fS = b + 224
	fT = bO
	aC = bN
	fU = 2
	goto c0
c1:
	f1 = 0
	f2 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if f2 < f1 {
		g = f1
		h = c0
		goto a
	}
	f3 = f2
	goto c2
c5:
	f8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f8 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = f8 + 1
dn:
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < f9 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = f9 + 1
do:
	l4 = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	bP = ai
	aj = l4
	ak = c4
	goto c6
c7:
	l8 = m.Env.PyObject_GetAttr(m, e, ga)
	a = m.M
	v = l8
	goto c8
dp:
	Fn8410(m, aE, an, am, ao)
	a = m.M
	q = v
	r = 579
	s = aF
	goto b
da:
	di = m.G1
	Fn8293(m, di+27676, 565, di+1768)
	a = m.M
	Fn8406(m, aD, b+244, b+252, b+240)
	a = m.M
	hi = 0
	mR = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[41])))
	hj = Fn8412(m, aN, mR)
	a = m.M
	if hi <= hj {
		goto dq
	}
	q = 0
	r = 567
	s = hi
	goto b
c9:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	c5 = mc
dr:
	al = *(*int32)(unsafe.Add(a, uint32(c5)))
	if al == 0 {
		goto ds
	}
	md = m.G5
	if al != md {
		goto dt
	}
ds:
	gc = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if gc != 0 {
		c5 = gc
		goto dr
	}
	c6 = 0
	am = c6
	an = c6
	ao = c6
du:
	mf = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[42])))
	mg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if gg == 0 {
		goto dv
	}
	mh = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, c, gf)
	a = m.M
	J = mh
dw:
	if J == 0 {
		goto a0
	}
	gh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+52))
	gj = *(*int32)(unsafe.Add(a, uint32(gh)+56))
	if gj == 0 {
		goto a1
	}
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	if gk == 0 {
		goto a1
	}
	mj = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, v, J)
	a = m.M
	bQ = mj
a2:
	if bQ == 0 {
		goto a0
	}
	gl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gl {
		goto a3
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gm
	if gm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	gn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gn {
		goto a4
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gp
	if gp != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a4:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gq
	if an == gq {
		goto W
	}
	gr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gr {
		goto W
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gs
	if gs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
W:
	if am == 0 {
		goto X
	}
	gt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gt {
		goto X
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gu
	if gu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	if ao == 0 {
		goto Y
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gv {
		goto Y
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gw
	if gw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Y:
	i = bQ
dx:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c8
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[39])))
	K = Fn8283(m, mr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = K
	V = 584
	if K == c8 {
		q = i
		r = V
		s = c8
		goto b
	}
	ms = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mt = m.G28
	if ms == mt {
		goto dy
	}
	gE = -2147483647
	a0 = K
	c9 = 0
	gF = b + 224 | 4
dz:
	mu = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mu
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c9
	mv = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = W
	if W == 0 {
		goto T
	}
	gG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gG {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gG + 1
dA:
	f = m.Env.PyObject_Vectorcall(m, a0, gF, gE, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f
	Fn8270(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	gH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gH {
		goto a5
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gI
	if gI != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gJ {
		goto a6
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gK
	if gK != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a6:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gL
	if f == gL {
		goto T
	}
	gM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mw = m.G21
	if gM == mw {
		goto dB
	}
	mx = m.G20
	if gM != mx {
		goto dC
	}
	gN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gN != 2 {
		a2 = gN
		goto a7
	}
	gO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gP {
		gQ = gO
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gP + 1
	my = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gQ = my
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a1
	da = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(da)))
	if gR <= 1073741823 {
		gX = a1
		dd = da
		gY = gR
		goto a8
	}
	a4 = a1
	a5 = da
a9:
	gZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if gZ <= 1073741823 {
		goto dE
	}
	p = a4
	d = a5
	a7 = b + 252
p:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(a7))) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dh
	mN = m.G11
	if d == mN {
		goto ba
	}
	mO = m.G12
	if d == mO {
		goto ba
	}
	mP = m.G5
	if d != mP {
		goto dF
	}
ba:
	mQ = m.G11
	hn = base.B2i32(d == mQ)
	goto aR
dt:
	gd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gd {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = gd + 1
dG:
	c7 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ge {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = ge + 1
dH:
	me = m.Env.PyException_GetTraceback(m, al)
	a = m.M
	am = al
	an = c7
	ao = me
	goto du
dv:
	mi = m.Env.PyObject_GetAttr(m, c, gf)
	a = m.M
	J = mi
	goto dw
a0:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aF
	Fn8270(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aF
	mn = m.G13
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = Fn8405(m, aE, mo)
	a = m.M
	if mp == aF {
		goto dp
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = gx
	if bR == gx {
		goto Z
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gy {
		goto Z
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gz
	if gz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
Z:
	Fn8410(m, aE, an, am, ao)
	a = m.M
	i = v
	goto dx
a1:
	if gi == 0 {
		goto dI
	}
	mk = *(*int32)(unsafe.Add(a, uint32(gi)+12))
	if mk != 0 {
		ml = Fn8301(m, v, J)
		a = m.M
		bQ = ml
		goto a2
	}
dI:
	mm = Fn8302(m, v, J)
	a = m.M
	bQ = mm
	goto a2
dy:
	bS = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gA {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = gA + 1
dJ:
	gB = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gB {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = gB + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bT
	gC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gC {
		goto bb
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gD
	if gD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bb:
	gE = 2
	a0 = bT
	c9 = bS
	gF = b + 224
	goto dz
bc:
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
	p = he
	d = hf
	a7 = hg
	goto p
dE:
	hb = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hb
	hc = b + 252
	if hb != 0 {
		p = a4
		d = a5
		a7 = hc
		goto p
	}
	hd = f
	he = a4
	hf = a5
	hg = hc
	goto bc
dC:
	o = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = o
	if o == 0 {
		goto T
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g0 {
		goto bd
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g1
	if g1 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bd:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = de
	mG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	df = *(*int32)(unsafe.Add(a, uint32(mG)+112))
	aG = m.T0[df].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aG
	if aG == de {
		g2 = de
		goto dL
	}
	a6 = m.T0[df].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a6
	if a6 != 0 {
		goto dM
	}
	g2 = 1
dL:
	g3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g3 {
		goto be
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g4
	if g4 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
be:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dg
	mH = Fn8417(m)
	a = m.M
	if mH != 0 {
		q = i
		r = V
		s = dg
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g2
	g5 = m.G1
	if aG != 0 {
		goto dN
	}
	g6 = 18628
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g5 + g6
	mI = m.G38
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = m.Env.PyErr_Format(m, mJ, g5+37992, b+32)
	a = m.M
	q = i
	r = V
	s = dg
	goto b
a8:
	*(*int32)(unsafe.Add(a, uint32(dd))) = gY + 1
	a4 = gX
	a5 = dd
	goto a9
dP:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a3
	gV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gV {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gV + 1
dQ:
	dc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	gW = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741824 <= gW {
		a4 = a3
		a5 = dc
		goto a9
	}
	gX = a3
	dd = dc
	gY = gW
	goto a8
a7:
	if a2 < 3 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	mz = m.G1
	mA = m.G38
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_Format(m, mB, mz+88972, b)
	a = m.M
	q = i
	r = V
	s = 0
	goto b
dB:
	gS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gS == 2 {
		goto dP
	}
	a2 = gS
	goto a7
dR:
	db = 0
	if a2 < db {
		q = i
		r = V
		s = db
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	gT = m.G1
	if a2 != 0 {
		goto dS
	}
	gU = 18628
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gT + gU
	mD = m.G38
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_Format(m, mE, gT+37992, b+16)
	a = m.M
	q = i
	r = V
	s = db
	goto b
dS:
	gU = 89434
	goto dT
dM:
	g7 = 0
	mL = m.T0[df].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	mM = Fn8416(m, mL)
	a = m.M
	if mM < g7 {
		q = i
		r = V
		s = g7
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if g8 <= 1073741823 {
		goto dU
	}
	p = aG
	d = a6
	a7 = b + 248
	goto p
dN:
	g6 = 89434
	goto dO
dU:
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g9
	ha = b + 248
	if g9 == 0 {
		hd = o
		he = aG
		hf = a6
		hg = ha
		goto bc
	}
	p = aG
	d = a6
	a7 = ha
	goto p
dF:
	hh = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= hh {
		hn = hh
		goto aR
	}
	bb = d
	bc = i
	bd = 587
	be = p
	goto g
dq:
	if hj != 0 {
		mS = m.Env.PyThreadState_Get(m)
		a = m.M
		mT = *(*int32)(unsafe.Add(a, uint32(b)+244))
		mU = *(*int32)(unsafe.Add(a, uint32(b)+252))
		mV = *(*int32)(unsafe.Add(a, uint32(b)+240))
		Fn8320(m, mS, mT, mU, mV)
		a = m.M
		a8 = 0
		*(*int32)(unsafe.Add(a, uint32(b)+252)) = a8
		*(*int32)(unsafe.Add(a, uint32(b)+244)) = a8
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = a8
		q = a8
		r = 568
		s = a8
		goto b
	}
	mW = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn8270(m, mW)
	a = m.M
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hk
	mX = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn8270(m, mX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hk
	mY = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn8270(m, mY)
	a = m.M
	Fn8410(m, aD, ak, bP, aj)
	a = m.M
	goto U
bf:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu
	Fn8410(m, aD, ak, bP, aj)
	a = m.M
	dy = p
	dz = d
	dA = hu
	dB = i
	dC = ht
	goto N
cU:
	dn = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dn
	hq = 589
	if dn != 0 {
		goto dV
	}
	bb = d
	bc = i
	bd = hq
	be = p
	goto g
cV:
	ho = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ho {
		dl = dk
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ho + 1
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dl = mZ
dW:
	*(*int32)(unsafe.Add(a, uint32(dl)+16)) = p
	hp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hp {
		dm = dl
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hp + 1
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dm = m0
dX:
	*(*int32)(unsafe.Add(a, uint32(dm)+20)) = d
	hs = b + 252
	ht = dm
	goto bf
dV:
	ba = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ba
	if ba == 0 {
		bb = d
		bc = i
		bd = hq
		be = p
		goto g
	}
	hr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hr {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hr + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = dn
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	hs = b + 244
	ht = ba
	goto bf
cJ:
	bW = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(X)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hD {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = hD + 1
dZ:
	hE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hE {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = hE + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bX
	hF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hF {
		goto bg
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hG
	if hG != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bg:
	bf = bX
	aI = bW
	hH = b + 224
	hI = 2
	goto cK
bh:
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
	k = ik
	bm = im
	L = in
	goto o
cP:
	ii = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ii
	ij = b + 240
	if ii != 0 {
		k = bj
		bm = ij
		L = bk
		goto o
	}
	ik = bj
	il = j
	im = ij
	in = bk
	goto bh
cN:
	t = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = t
	bY = 551
	if t != 0 {
		goto d1
	}
	E = 0
	F = bY
	goto c
aO:
	*(*int32)(unsafe.Add(a, uint32(dr))) = h4 + 1
	bj = dr
	bk = h5
	goto aP
d2:
	bi = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bi
	h2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < h2 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = h2 + 1
d3:
	dq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	h3 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741824 <= h3 {
		bj = dq
		bk = bi
		goto aP
	}
	dr = dq
	h4 = h3
	h5 = bi
	goto aO
aN:
	if bh < 3 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	m8 = m.G1
	m9 = m.G38
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_Format(m, na, m8+88972, b+48)
	a = m.M
	goto n
cM:
	hY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hY == 2 {
		goto d2
	}
	bh = hY
	goto aN
d4:
	dp = 0
	hZ = 551
	if bh < dp {
		E = dp
		F = hZ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	h0 = m.G1
	if bh != 0 {
		goto d5
	}
	h1 = 18628
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h0 + h1
	nc = m.G38
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_Format(m, nd, h0+37992, b+64)
	a = m.M
	E = dp
	F = hZ
	goto c
d5:
	h1 = 89434
	goto d6
d1:
	h7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h7 {
		goto bi
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h8
	if h8 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bi:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ds
	nf = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(nf)+112))
	aJ = m.T0[dt].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aJ
	if aJ == ds {
		h9 = ds
		goto d7
	}
	bl = m.T0[dt].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bl
	if bl != 0 {
		goto d8
	}
	h9 = 1
d7:
	ia = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ia {
		goto bj
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ib
	if ib != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bj:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = du
	ng = Fn8417(m)
	a = m.M
	if ng != 0 {
		E = du
		F = bY
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h9
	ic = m.G1
	if aJ != 0 {
		goto d9
	}
	id = 18628
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ic + id
	nh = m.G38
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_Format(m, ni, ic+37992, b+80)
	a = m.M
	E = du
	F = bY
	goto c
d8:
	dv = 0
	nk = m.T0[dt].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	nl = Fn8416(m, nk)
	a = m.M
	if nl < dv {
		dD = dv
		dE = dv
		dF = bY
		goto aJ
	}
	ie = *(*int32)(unsafe.Add(a, uint32(t)))
	if ie <= 1073741823 {
		goto eb
	}
	k = bl
	bm = b + 252
	L = aJ
	goto o
d9:
	id = 89434
	goto ea
eb:
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ig
	ih = b + 252
	if ig == 0 {
		ik = bl
		il = t
		im = ih
		in = aJ
		goto bh
	}
	k = bl
	bm = ih
	L = aJ
	goto o
bk:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	b0 = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = bL
	if b0 == ix {
		goto aa
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iz {
		goto aa
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iA
	if iA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aa:
	if A == 0 {
		goto ab
	}
	iB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iB {
		goto ab
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iC
	if iC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	iD = 0
	if B == iD {
		goto ac
	}
	iE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iE {
		goto ac
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iF
	if iF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	dy = L
	dz = k
	dA = iD
	dB = aV
	dC = iw
	goto N
cQ:
	io = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= io {
		ip = io
		goto cR
	}
	bZ = 554
	goto P
cS:
	is = 0
	dx = m.Env.PyList_New(m, is)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dx
	it = 559
	if dx == is {
		bZ = it
		goto P
	}
	bo = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bo
	if bo == 0 {
		bZ = it
		goto P
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iu {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iu + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(bo)+20)) = dx
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	iv = b + 244
	iw = bo
	goto bk
cT:
	iq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iq {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = iq + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = L
	ir = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ir {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ir + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = k
	iv = b + 240
	iw = bn
	goto bk
b5:
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iN {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = iN + 1
ef:
	iO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iO {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = iO + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b3
	iP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iP {
		goto bl
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iQ
	if iQ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bl:
	bp = b3
	aK = b2
	iR = b + 224
	iS = 2
	goto b6
bm:
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
	ab = jt
	G = ju
	bw = jv
	goto m
cc:
	jq = je + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jq
	jr = b + 240
	if jq != 0 {
		ab = bt
		G = bu
		bw = jr
		goto m
	}
	js = l
	jt = bt
	ju = bu
	jv = jr
	goto bm
b9:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = u
	b6 = 539
	if u != 0 {
		goto eh
	}
	ac = 0
	ad = b6
	goto e
ei:
	br = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = br
	jc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jc {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = jc + 1
ej:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bs
	jd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jd {
		bt = bs
		bu = br
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = jd + 1
	bt = bs
	bu = br
	goto aw
av:
	if bq < 3 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	nx = m.G1
	ny = m.G38
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = m.Env.PyErr_Format(m, nz, nx+88972, b+96)
	a = m.M
	goto l
b8:
	i8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if i8 == 2 {
		goto ei
	}
	bq = i8
	goto av
ek:
	dG = 0
	i9 = 539
	if bq < dG {
		ac = dG
		ad = i9
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	ja = m.G1
	if bq != 0 {
		goto el
	}
	jb = 18628
em:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ja + jb
	nB = m.G38
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = m.Env.PyErr_Format(m, nC, ja+37992, b+112)
	a = m.M
	ac = dG
	ad = i9
	goto e
el:
	jb = 89434
	goto em
eh:
	jf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jf {
		goto bn
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jg
	if jg != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bn:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dH
	nE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(nE)+112))
	aL = m.T0[dI].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aL
	if aL == dH {
		jh = dH
		goto en
	}
	bv = m.T0[dI].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bv
	if bv != 0 {
		goto eo
	}
	jh = 1
en:
	ji = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ji {
		goto bo
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jj
	if jj != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bo:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b7
	nF = Fn8417(m)
	a = m.M
	if nF != b7 {
		ac = b7
		ad = b6
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jh
	jo = m.G1
	if aL != 0 {
		goto ep
	}
	jp = 18628
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jo + jp
	nI = m.G38
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_Format(m, nJ, jo+37992, b+128)
	a = m.M
	ac = b7
	ad = b6
	goto e
eo:
	jk = 0
	nG = m.T0[dI].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	nH = Fn8416(m, nG)
	a = m.M
	if nH < jk {
		ac = jk
		ad = b6
		goto e
	}
	jl = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(jl <= 1073741823) {
		ab = bv
		G = aL
		bw = b + 252
		goto m
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jm
	jn = b + 252
	if jm == 0 {
		js = u
		jt = bv
		ju = aL
		jv = jn
		goto bm
	}
	ab = bv
	G = aL
	bw = jn
	goto m
ep:
	jp = 89434
	goto eq
cd:
	jz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jz {
		goto bp
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jA
	if jA != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bp:
	bx = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bx
	if bx == 0 {
		N = G
		O = e
		P = dJ
		Q = ap
		R = ab
		S = 0
		T = 543
		goto d
	}
	jB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jB {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = jB + 1
er:
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = G
	jC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jC {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = jC + 1
es:
	*(*int32)(unsafe.Add(a, uint32(bx)+20)) = ap
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dK
	cd = G
	ce = e
	cf = dK
	cg = ap
	ch = ab
	ci = dK
	cj = bx
	goto bD
}
func Fn9177(m *base.Module, l0 int32) int32 {
	a := m.M
	var ra, e, rb, f4, rc, rd, re, f5, f6, dp, d9, f7, f8, f9, ga, gb int32
	var gc, ea, rf, rg, rh, ri, eb, gd, ec, ge, rj, gf, ed, rk, gg, rl int32
	var gh, gi, gj, gk, gl, gm, gn, ee, W, b9, gp, gq, ef, rm, rn, bJ int32
	var dq, bj, ro, rp, gr, gs, rq, gt, gu, eg, ca, rr, rs, eh, dr, ei int32
	var ej, ds, dt, ek, el, du, em, rt, ru, gv, gw, dv, rv, dw, gx, gy int32
	var rw, gz, gA, en, dx, gB, gC, gD, eo, ep, gE, gF, gG, gH, gI, eq int32
	var rx, ry, rz, gJ, rA, gK, cb, gL, gM, gN, gO, rB, rC, gP, rD, rE int32
	var rF, er, rG, gQ, rH, gR, rI, cc, cd, gS, gT, gU, gV, gW, rJ, gX int32
	var rK, rL, rM, rN, es, rO, rP, rQ, rR, et, rS, rT, gY, rU, rV, rW int32
	var rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, bK, r9, as, sa int32
	var sb, sc, sd, se, sf, sg, bL, bk, sh, si, sj, sk, sl, sm, eu, gZ int32
	var bM, sn, so, sp, g0, g1, g2, g3, g4, g5, sq, sr, bl, g6, ss, g7 int32
	var bN, g8, st, su, sv, g9, ha, hb, hc, ev, sw, sx, bO, hd, sy, sz int32
	var sA, he, hf, hg, ew, sB, sC, bP, hh, sD, sE, sF, hi, hj, hk, ce int32
	var sG, sH, bQ, hl, sI, sJ, sK, hm, hn, ho, sL, sM, bm, hp, sN, sO int32
	var bR, bS, hq, hr, hs, ht, hu, hv, sP, sQ, sR, hw, hx, Y, sS, sT int32
	var sU, sV, sW, sX, sY, sZ, s0, s1, s2, bT, hy, hz, s3, s4, s5, hA int32
	var hB, s6, s7, at, s8, hC, s9, hD, ta, tb, X, ex, hE, hF, hG, tc int32
	var td, cf, te, tf, dy, hH, hI, hJ, hK, hL, hM, hN, hO, tg, th, bU int32
	var hP, L, hQ, hR, hS, G, hT, hU, hV, ey, bV, H, ez, hW, ti, tj int32
	var x, hX, hY, tk, tl, hZ, h0, eA, J, tm, tn, h1, h2, h3, to, tp int32
	var h4, h5, h6, cg, tq, tr, ts, tt, au, tu, tv, eB, h7, tw, tx, ty int32
	var h8, h9, eC, ch, tz, tA, tB, tC, ah, tD, tE, tF, tG, tH, ia, tI int32
	var tJ, ib, ic, id, eD, ci, tK, tL, tM, tN, av, tO, tP, tQ, tR, ie int32
	var tS, tT, ig, ih, ii, eE, cj, tU, tV, tW, tX, aw, tY, tZ, t0, t1 int32
	var ij, t2, t3, ik, il, im, in, t4, t5, ax, t6, io, t7, ip, t8, t9 int32
	var ay, iq, ir, ua, ub, uc, is, ud, ue, it, iu, iv, iw, uf, ug, az int32
	var uh, ix, iy, iz, iA, ui, uj, uk, iB, iC, iD, iE, iF, iG, iH, iI int32
	var ul, um, aA, un, iJ, uo, iK, up, uq, bn, eF, iL, iM, N, iN, iO int32
	var iP, dz, g, dA, iQ, iR, eG, p, eH, iS, ur, us, b, iT, iU, ut int32
	var uu, iV, iW, eI, ck, uv, uw, ux, uy, ai, uz, uA, eJ, iX, uB, uC int32
	var uD, iY, uE, uF, iZ, i0, i1, i2, eK, cl, uG, uH, uI, uJ, aB, uK int32
	var uL, uM, uN, i3, uO, uP, i4, i5, i6, i7, eL, cm, uQ, uR, uS, uT int32
	var aC, uU, uV, uW, uX, i8, uY, uZ, i9, ja, jb, jc, eM, cn, u0, u1 int32
	var u2, u3, aD, u4, u5, u6, u7, jd, u8, u9, je, jf, jg, jh, eN, co int32
	var va, vb, vc, vd, aE, ve, vf, vg, vh, ji, vi, vj, jj, jk, jl, jm int32
	var eO, cp, vk, vl, vm, vn, aF, vo, vp, vq, vr, jn, vs, vt, jo, jp int32
	var jq, jr, eP, cq, vu, vv, vw, vx, aG, vy, vz, vA, vB, js, vC, vD int32
	var jt, ju, jv, jw, eQ, cr, vE, vF, vG, vH, aH, vI, vJ, vK, vL, jx int32
	var vM, vN, jy, jz, jA, jB, vO, vP, jC, vQ, vR, jD, bo, vS, vT, vU int32
	var jE, vV, vW, jF, jG, jH, jI, eR, cs, vX, vY, vZ, v0, aI, v1, v2 int32
	var v3, v4, jJ, v5, v6, jK, jL, jM, jN, eS, ct, v7, v8, v9, wa, aj int32
	var wb, wc, eT, jO, wd, we, wf, jP, wg, wh, jQ, jR, jS, jT, eU, cu int32
	var wi, wj, wk, wl, aJ, wm, wn, wo, wp, jU, wq, wr, jV, jW, jX, jY int32
	var eV, cv, ws, wt, wu, wv, aK, ww, wx, wy, wz, jZ, wA, wB, j0, j1 int32
	var j2, j3, wC, wD, j4, wE, wF, j5, bp, wG, wH, wI, j6, wJ, wK, j7 int32
	var j8, j9, ka, eW, cw, wL, wM, wN, wO, aL, wP, wQ, wR, wS, kb, wT int32
	var wU, kc, kd, ke, kf, eX, cx, wV, wW, wX, wY, aM, wZ, w0, w1, w2 int32
	var kg, w3, w4, kh, ki, kj, kk, eY, cy, w5, w6, w7, w8, aN, w9, xa int32
	var xb, xc, kl, xd, xe, km, kn, ko, kp, eZ, cz, xf, xg, xh, xi, aO int32
	var xj, xk, xl, xm, kq, xn, xo, kr, ks, kt, ku, e0, cA, xp, xq, xr int32
	var xs, ak, xt, xu, e1, kv, xv, xw, xx, kw, xy, xz, kx, ky, kz, kA int32
	var e2, cB, xA, xB, xC, xD, al, xE, xF, e3, kB, xG, xH, xI, kC, xJ int32
	var xK, kD, kE, kF, kG, e4, cC, xL, xM, xN, xO, aP, xP, xQ, xR, xS int32
	var kH, xT, xU, kI, kJ, kK, kL, e5, cD, xV, xW, xX, xY, aQ, xZ, x0 int32
	var x1, x2, kM, x3, x4, kN, kO, kP, kQ, e6, cE, x5, x6, x7, x8, aR int32
	var x9, ya, yb, yc, kR, yd, ye, kS, kT, kU, kV, e7, cF, yf, yg, yh int32
	var yi, aS, yj, yk, yl, ym, kW, yn, yo, kX, kY, kZ, k0, yp, yq, bq int32
	var yr, k1, k2, ys, yt, yu, k3, k4, k5, k6, k7, k8, k9, la, yv, yw int32
	var bW, lb, lc, O, ld, le, lf, K, lg, lh, V, li, e8, lj, yx, yy int32
	var I, lk, yz, yA, ll, lm, e9, fa, Z, yB, yC, ln, lo, lp, yD, yE int32
	var lq, lr, ls, cG, yF, yG, yH, yI, br, yJ, lt, yK, yL, yM, lu, lv int32
	var fb, cH, yN, yO, yP, yQ, am, yR, yS, yT, yU, yV, lw, yW, yX, lx int32
	var ly, lz, lA, yY, yZ, aT, lB, lC, lD, lE, lF, lG, y0, lH, lI, lJ int32
	var lK, y1, y2, y3, lL, lM, lN, lO, lP, lQ, lR, lS, y4, y5, aU, y6 int32
	var lT, y7, lU, y8, y9, bs, lV, lW, lX, lY, P, lZ, l1, l2, o, l3 int32
	var l4, fc, cI, q, fd, l5, za, zb, c, l6, zc, zd, l7, l8, fe, cJ int32
	var ze, zf, zg, zh, an, zi, zj, ff, l9, zk, zl, zm, ma, zn, zo, mb int32
	var mc, md, me, fg, cK, zp, zq, zr, zs, aV, zt, zu, zv, zw, mf, zx int32
	var zy, mg, mh, mi, mj, fh, cL, zz, zA, zB, zC, aW, zD, zE, zF, zG int32
	var mk, zH, zI, ml, mm, mn, mo, fi, cM, zJ, zK, zL, zM, aX, zN, zO int32
	var zP, zQ, mp, zR, zS, mq, mr, ms, mt, fj, cN, zT, zU, zV, zW, aY int32
	var zX, zY, zZ, z0, mu, z1, z2, mv, mw, mx, my, fk, cO, z3, z4, z5 int32
	var z6, aZ, z7, z8, z9, Aa, mz, Ab, Ac, mA, mB, mC, mD, fl, cP, Ad int32
	var Ae, Af, Ag, a0, Ah, Ai, Aj, Ak, mE, Al, Am, mF, mG, mH, mI, An int32
	var Ao, mJ, Ap, Aq, mK, mL, bt, Ar, As, At, mM, Au, Av, mN, mO, mP int32
	var mQ, fm, cQ, Aw, Ax, Ay, Az, a1, AA, AB, AC, AD, mR, AE, AF, mS int32
	var mT, mU, mV, fn, cR, AG, AH, AI, AJ, ao, AK, AL, fo, mW, AM, AN int32
	var AO, mX, AP, AQ, mY, mZ, m0, m1, fp, cS, AR, AS, AT, AU, a2, AV int32
	var AW, AX, AY, m2, AZ, A0, m3, m4, m5, m6, fq, cT, A1, A2, A3, A4 int32
	var a3, A5, A6, A7, A8, m7, A9, Ba, m8, m9, na, nb, fr, cU, Bb, Bc int32
	var Bd, Be, a4, Bf, Bg, Bh, Bi, nc, Bj, Bk, nd, ne, nf, ng, Bl, Bm int32
	var nh, Bn, Bo, ni, nj, bu, Bp, Bq, Br, nk, Bs, Bt, nl, nm, nn, no int32
	var fs, cV, Bu, Bv, Bw, Bx, a5, By, Bz, BA, BB, np, BC, BD, nq, nr int32
	var ns, nt, ft, cW, BE, BF, BG, BH, a6, BI, BJ, BK, BL, nu, BM, BN int32
	var nv, nw, nx, ny, fu, cX, BO, BP, BQ, BR, a7, BS, BT, BU, BV, nz int32
	var BW, BX, nA, nB, nC, nD, fv, cY, BY, BZ, B0, B1, a8, B2, B3, B4 int32
	var B5, nE, B6, B7, nF, nG, nH, nI, fw, cZ, B8, B9, Ca, Cb, ap, Cc int32
	var Cd, fx, nJ, Ce, Cf, Cg, nK, Ch, Ci, nL, nM, nN, nO, fy, c0, Cj int32
	var Ck, Cl, Cm, aq, Cn, Co, fz, nP, Cp, Cq, Cr, nQ, Cs, Ct, nR, nS int32
	var nT, nU, fA, c1, Cu, Cv, Cw, Cx, a9, Cy, Cz, CA, CB, nV, CC, CD int32
	var nW, nX, nY, nZ, fB, c2, CE, CF, CG, CH, ba, CI, CJ, CK, CL, n0 int32
	var CM, CN, n1, n2, n3, n4, fC, c3, CO, CP, CQ, CR, bb, CS, CT, CU int32
	var CV, n5, CW, CX, n6, n7, n8, n9, CY, CZ, bv, C0, oa, ob, C1, C2 int32
	var C3, oc, od, oe, of, og, oh, oi, oj, dB, C4, ok, C5, C6, d, C7 int32
	var C8, ol, om, on, C9, Da, oo, fD, op, oq, bw, Db, Dc, Dd, or, De int32
	var Df, os, ot, ou, ov, Dg, Dh, Di, ow, Dj, Dk, Dl, Dm, ox, dC, dD int32
	var Dn, Do, bc, Dp, oy, Dq, oz, Dr, Ds, bX, oA, oB, oC, bx, oD, oE int32
	var Dt, Du, Dv, oF, Dw, Dx, oG, oH, oI, oJ, Dy, Dz, DA, oK, DB, DC int32
	var DD, DE, oL, oM, oN, DF, DG, DH, oO, DI, DJ, DK, DL, oP, oQ, oR int32
	var dE, fE, dF, DM, DN, DO, DP, aa, DQ, DR, oS, oT, oU, DS, DT, oV int32
	var fF, oW, DU, DV, DW, bd, DX, DY, DZ, D0, oX, D1, D2, oY, oZ, o0 int32
	var o1, o2, o3, dG, o4, c4, D3, D4, D5, D6, be, D7, D8, D9, Ea, o5 int32
	var Eb, Ec, o6, o7, o8, o9, dH, pa, c5, Ed, Ee, Ef, Eg, ar, Eh, Ei int32
	var fG, pb, Ej, Ek, El, pc, Em, En, pd, pe, pf, pg, dI, ph, c6, Eo int32
	var Ep, Eq, Er, bf, Es, Et, Eu, Ev, pi, Ew, Ex, pj, pk, pl, pm, dJ int32
	var pn, c7, Ey, Ez, EA, EB, bg, EC, ED, EE, EF, po, EG, EH, pp, pq int32
	var pr, ps, dK, fH, c8, EI, EJ, EK, EL, bY, EM, fI, EN, EO, by, pt int32
	var pu, EP, EQ, ER, pv, ES, ET, pw, px, py, pz, dL, fJ, c9, EU, EV int32
	var EW, EX, bZ, EY, fK, EZ, E0, bz, pA, pB, E1, E2, E3, pC, E4, E5 int32
	var pD, pE, pF, pG, E6, E7, pH, E8, E9, pI, fL, bh, Fa, pJ, Fb, pK int32
	var Fc, Fd, bA, dM, pL, pM, fM, da, Fe, Ff, Fg, Fh, b0, Fi, pN, bB int32
	var pO, pP, pQ, pR, Fj, Fk, Fl, pS, Fm, Fn, pT, pU, pV, pW, dN, pX int32
	var db, Fo, Fp, Fq, Fr, bi, Fs, Ft, Fu, Fv, pY, Fw, Fx, pZ, p0, p1 int32
	var p2, dO, fN, dc, Fy, Fz, FA, FB, bC, FC, bD, p3, p4, FD, FE, FF int32
	var p5, FG, FH, p6, p7, p8, p9, dP, fO, dd, FI, FJ, FK, FL, bE, FM int32
	var bF, qa, qb, FN, FO, FP, qc, FQ, FR, qd, qe, qf, qg, qh, FS, FT int32
	var qi, FU, bG, FV, qj, qk, FW, FX, FY, ql, qm, qn, qo, b1, qp, qq int32
	var FZ, F0, F1, qr, qs, qt, dQ, dR, dS, dT, ab, ac, ad, qu, b2, b3 int32
	var qv, fP, fQ, fR, fS, qw, qx, qy, qz, qA, dU, dV, dW, dX, qB, de int32
	var df, dg, dh, qC, qD, qE, qF, qG, dY, dZ, d0, d1, d2, r, s, t int32
	var u, v, w, qH, qI, qJ, qK, qL, qM, fT, fU, fV, fW, d3, d4, d5 int32
	var qN, ae, af, ag, qO, fX, fY, fZ, Q, R, S, T, U, qP, h, i int32
	var j, k, f, l, n, qQ, qR, A, B, C, D, E, F, qS, qT, di int32
	var dj, dk, dl, dm, b4, b5, b6, b7, b8, qU, qV, dn, do, bH, bI, qW int32
	var qX, qY, qZ, d6, d7, q0, q1, q2, F2, F3, F4, f0, f1, q3, q4, y int32
	var z, F5, q5, F6, F7, f2, q6, d8, F8, q7, q8, F9, Ga, Gb, Gc, Gd int32
	var Ge, q9, f3 int32
	var Gf, Gg, Gh int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rj, tu, tD, tE, tO, tY, uh, uz, uK, uU, u4, ve, vo, vy, vI, v1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wb, wm, ww, wP, wZ, w9, xj, xt, xE, xP, xZ, x9, yj, yr, yJ, yR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yS, y0, zi, zt, zD, zN, zX, z7, Ah, AA, AK, AV, A5, Bf, By, BI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = BS, B2, Cc, Cn, Cy, CI, CS, C0, DX, D7, Eh, Es, EC, EM, EY, Fi
	_, _, _, _ = Fs, FC, FM, FV
	ra = m.G0
	e = ra - 256
	m.G0 = e
	rb = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[43])))
	if f4 == 0 {
		goto b7
	}
	if f4 != l0 {
		goto b8
	}
	f3 = 0
z:
	m.G0 = e + 256
	return f3
b7:
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f5 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f5 + 1
b9:
	f6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[43]))) = l0
	dp = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[44]))) = dp
	d9 = 0
	if dp != 0 {
		goto ca
	}
	y = d9
	z = 1
c:
	F5 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[43])))
	if q5 == 0 {
		goto cb
	}
	F6 = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[44])))
	if y^1|base.B2i32(F7 == 0) != 0 {
		d8 = q5
		goto cc
	}
	f2 = m.G1
	Fn9206(m, f2+40328, z, f2+2134)
	a = m.M
	q6 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[43])))
	if q6 == 0 {
		goto i
	}
	d8 = q6
cc:
	F8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[43]))) = 0
	q7 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < q7 {
		goto i
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = q8
	if q8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
i:
	Gd = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(Gd)+uint32(_consts[43])))
	if Ge != 0 {
		goto cd
	}
	q9 = -1
ce:
	f3 = q9
	goto z
b8:
	rc = m.G1
	rd = m.G6
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	m.Env.PyErr_SetString(m, re, rc+87751)
	a = m.M
	f3 = -1
	goto z
ca:
	f7 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < f7 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = f7 + 1
cf:
	f8 = m.G1
	f9 = m.Env.PyImport_AddModuleRef(m, f8+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[45]))) = f9
	if f9 == 0 {
		y = d9
		z = 1
		goto c
	}
	ga = m.G1
	gb = m.Env.PyImport_AddModuleRef(m, ga+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[46]))) = gb
	if gb == 0 {
		y = d9
		z = 1
		goto c
	}
	gc = 0
	ea = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[43])))
	rg = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[45])))
	rh = m.Env.PyObject_SetAttrString(m, rf, ea+71284, rg)
	a = m.M
	if !(gc <= rh) {
		y = gc
		z = 1
		goto c
	}
	ri = m.G7
	eb = *(*int32)(unsafe.Add(a, uint32(ri)))
	if eb&-65536 == 51314688 {
		goto cg
	}
	gd = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(eb) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(eb)>>(uint(gd)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	ec = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ec + 40333
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ec + 38923
	ge = e + 48
	rj = m.Env.PyOS_snprintf(m, ge, int32(200), ec+58098, e+gd)
	a = m.M
	gf = 1
	ed = 0
	rk = m.Env.PyErr_WarnEx(m, ed, ge, gf)
	a = m.M
	if rk < ed {
		y = ed
		z = gf
		goto c
	}
cg:
	gg = 0
	rl = m.G1
	gh = m.Env.PyTuple_New(m, gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[47]))) = gh
	if gh == 0 {
		y = gg
		z = 1
		goto c
	}
	gi = 0
	gj = m.G1
	gk = m.Env.PyBytes_FromStringAndSize(m, gj+89434, gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[48]))) = gk
	if gk == 0 {
		y = gi
		z = 1
		goto c
	}
	gl = 0
	gm = m.G1
	gn = m.Env.PyUnicode_FromStringAndSize(m, gm+89434, gl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[49]))) = gn
	if gn == 0 {
		y = gl
		z = 1
		goto c
	}
	ee = 0
	W = m.Env.PyBytes_FromStringAndSize(m, ee, int32(7008))
	a = m.M
	if W == ee {
		y = ee
		z = 1
		goto c
	}
	b9 = W + 16
	gp = 0
	gq = gp
	ef = gp
ch:
	rm = m.G1
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(rm+543104+ef))))
	bJ = gq
	dq = rn | 65280
	bj = ef + 1
ci:
	if dq&1 == 0 {
		goto cj
	}
	ro = m.G1
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(ro+543104+bj))))
	*(*uint8)(unsafe.Add(a, uint32(b9+bJ))) = uint8(rp)
	gr = 1
	ds = bJ + gr
	dt = bj + gr
ck:
	if 7008 <= uint32(ds) {
		goto cl
	}
	if dq&512 == 0 {
		gq = ds
		ef = dt
		goto ch
	}
	bJ = ds
	dq = int32(uint32(dq) >> 1)
	bj = dt
	goto ci
cl:
	if dt != 4043 {
		goto cm
	}
	ek = 0
	el = ek
	du = ek
	em = ek
cn:
	rt = m.G1
	ru = int32(*(*uint16)(unsafe.Add(a, uint32(rt+541952+du))))
	gv = ru & 1023
	gw = 0
	dv = m.Env.PyUnicode_DecodeUTF8(m, b9+el, gv, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dv
	if dv == gw {
		dw = dv
		goto A
	}
	if uint32(em) < 17 {
		dw = dv
		goto A
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	rv = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dw = rv
A:
	if dw != 0 {
		goto co
	}
	gx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gx {
		goto t
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gy
	if gy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	y = 0
	z = 1
	goto c
cj:
	gs = bj + 2
	rq = m.G1
	gt = rq + 543104 + bj
	gu = int32(*(*int8)(unsafe.Add(a, uint32(gt))))
	eg = gu & 255
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(gt+1))))
	if gu <= -1 {
		goto cp
	}
	eh = gs
	dr = ca
	ei = eg
B:
	ej = dr + 3
	if ej == 0 {
		goto cq
	}
	base.MemoryCopy(m, b9+bJ, b9+(bJ-(ei+dr))+-3, ej)
cq:
	ds = ej + bJ
	dt = eh
	goto ck
cp:
	if !(base.I32_extend8_s(ca) < 0) {
		eh = gs
		dr = ca & 31
		ei = ca<<2&384 + eg
		goto B
	}
	rr = m.G1
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(rr+543104+bj+2))))
	eh = bj + 3
	dr = rs
	ei = ca<<7&16256 + eg
	goto B
cm:
	F2 = m.G1
	F3 = m.G6
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)))
	m.Env.PyErr_SetString(m, F4, F2+57320)
	a = m.M
	f0 = 0
	f1 = 1
	q3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < q3 {
		y = f0
		z = f1
		goto c
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = q4
	if q4 != 0 {
		y = f0
		z = f1
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	y = f0
	z = f1
	goto c
cr:
	en = gz
	dx = -208
cs:
	gB = m.G1
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB+542896+dx+208))))
	gD = m.Env.PyBytes_FromStringAndSize(m, b9+en, gC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gB+834260+dx+1596))) = gD
	if gD != 0 {
		goto ct
	}
	eo = 0
	ep = 1
	gE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gE {
		y = eo
		z = ep
		goto c
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gF
	if gF != 0 {
		y = eo
		z = ep
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	y = eo
	z = ep
	goto c
co:
	rw = m.G1
	*(*int32)(unsafe.Add(a, uint32(rw+834260+du+456))) = dw
	gz = el + gv
	gA = em + 1
	if gA != 233 {
		el = gz
		du = du + 4
		em = gA
		goto cn
	}
	goto cr
cu:
	gH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gH {
		goto C
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gI
	if gI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
C:
	eq = 456
cv:
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx+834260+eq)))
	rz = m.Env.PyObject_Hash(m, ry)
	a = m.M
	if rz == -1 {
		goto t
	}
	gJ = eq + 4
	if gJ != 1596 {
		eq = gJ
		goto cv
	}
	rA = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = rA
	gK = 1
	cb = m.Env.PyTuple_Pack(m, gK, e)
	a = m.M
	if cb == 0 {
		goto cw
	}
	gL = m.G1
	gM = Fn9178(m, 0, gL+733024, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[50]))) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gN {
		gP = gM
		goto cx
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gO
	if gO != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
cy:
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[50])))
	gP = rC
cx:
	if gP != 0 {
		goto D
	}
cw:
	rD = m.Env.PyErr_Occurred(m)
	a = m.M
	if rD == 0 {
		goto D
	}
	y = 1
	z = gK
	goto c
ct:
	gG = dx + 4
	if gG != 0 {
		en = en + gC
		dx = gG
		goto cs
	}
	goto cu
D:
	rE = m.Env.PyErr_Occurred(m)
	a = m.M
	if rE != 0 {
		goto e
	}
	rF = m.Env.PyErr_Occurred(m)
	a = m.M
	if rF != 0 {
		goto e
	}
	er = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[50])))
	gQ = Fn9178(m, rG, er+733112, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[51]))) = gQ
	if gQ != 0 {
		goto cz
	}
	rH = m.Env.PyErr_Occurred(m)
	a = m.M
	if rH != 0 {
		goto e
	}
cz:
	gR = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if gR == 0 {
		goto l
	}
	rI = m.G1
	cc = m.Env.PyUnicode_FromStringAndSize(m, rI+80167, int32(9))
	a = m.M
	if cc == 0 {
		goto l
	}
	cd = m.Env.PyObject_GetItem(m, gR, cc)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gS {
		goto E
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = gT
	if gT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
E:
	if cd == 0 {
		goto l
	}
	gU = m.Env.PyObject_IsTrue(m, cd)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gV {
		goto F
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gW
	if gW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
F:
	if gU == -1 {
		goto l
	}
	rJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[52]))) = gU
cA:
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[53])))
	if rN == 0 {
		goto cB
	}
	es = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[43])))
	rP = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[54])))
	rQ = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[55])))
	rR = m.Env.PyObject_SetAttr(m, rO, rP, rQ)
	a = m.M
	if rR < 0 {
		goto e
	}
cB:
	et = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if et == 0 {
		goto e
	}
	rS = m.G1
	rT = m.Env.PyDict_GetItemString(m, et, rS+40333)
	a = m.M
	if rT != 0 {
		goto cC
	}
	gY = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[43])))
	rV = m.Env.PyDict_SetItemString(m, et, gY+40333, rU)
	a = m.M
	if rV < 0 {
		goto e
	}
cC:
	rW = Fn9179(m)
	a = m.M
	if rW < 0 {
		goto e
	}
	rX = Fn9180(m)
	a = m.M
	if rX < 0 {
		goto e
	}
	rY = Fn9181(m)
	a = m.M
	if rY < 0 {
		goto e
	}
	rZ = Fn9182(m)
	a = m.M
	if rZ < 0 {
		goto e
	}
	r0 = Fn9183(m)
	a = m.M
	if r0 < 0 {
		goto e
	}
	r1 = Fn9184(m)
	a = m.M
	if r1 < 0 {
		goto e
	}
	r2 = Fn9185(m)
	a = m.M
	if r2 < 0 {
		goto e
	}
	r3 = Fn9186(m)
	a = m.M
	if r3 < 0 {
		goto e
	}
	r4 = Fn9187(m)
	a = m.M
	if r4 < 0 {
		goto e
	}
	r5 = Fn9188(m)
	a = m.M
	if r5 < 0 {
		goto e
	}
	r6 = Fn9189(m)
	a = m.M
	if r6 < 0 {
		goto e
	}
	r7 = Fn9190(m)
	a = m.M
	if r7 < 0 {
		goto e
	}
	r8 = Fn9191(m)
	a = m.M
	if r8 < 0 {
		goto e
	}
	bK = 1
	r9 = Fn9192(m)
	a = m.M
	if 0 <= r9 {
		goto cD
	}
	y = bK
	z = 1
	goto c
e:
	q2 = 1
	y = q2
	z = q2
	goto c
l:
	gX = 1
	rK = m.G1
	*(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[52]))) = gX
	rL = m.Env.PyErr_Occurred(m)
	a = m.M
	if rL == 0 {
		goto cA
	}
	y = 1
	z = gX
	goto c
cD:
	as = m.G1
	Gf = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = Gf
	sa = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = sa
	sb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = sb
	sc = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = sc
	sd = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = sd
	se = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = se
	sf = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = sf
	sg = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[63])))
	bL = Fn9193(m, sg, e+48, 8)
	a = m.M
	if bL == 0 {
		y = bK
		z = 12
		goto c
	}
	bk = m.G1
	Gg = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = Gg
	sh = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = sh
	si = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = si
	sj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = sj
	sk = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = sk
	sl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = sl
	sm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = sm
	eu = 0
cE:
	gZ = *(*int32)(unsafe.Add(a, uint32(e+48+eu)))
	bM = Fn9194(m, bL, gZ)
	a = m.M
	if bM == 0 {
		goto G
	}
	sn = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[44])))
	sp = m.Env.PyDict_SetItem(m, so, gZ, bM)
	a = m.M
	if sp < 0 {
		goto G
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < g0 {
		goto H
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = g1
	if g1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
H:
	g2 = eu + 4
	if g2 != 32 {
		eu = g2
		goto cE
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g3 {
		goto I
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g4
	if g4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
I:
	g5 = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = sq
	sr = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[65])))
	bl = Fn9193(m, sr, e+48, 1)
	a = m.M
	if bl != 0 {
		goto cF
	}
	y = 1
	z = 22
	goto c
J:
	q0 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < q0 {
		y = bK
		z = d6
		goto c
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = q1
	if q1 != 0 {
		y = bK
		z = d6
		goto c
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
	y = bK
	z = d6
	goto c
m:
	if bI == 0 {
		goto u
	}
	qW = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < qW {
		goto u
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = qX
	if qX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
u:
	if bH == 0 {
		goto v
	}
	qY = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < qY {
		goto v
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = qZ
	if qZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
v:
	if do == 0 {
		y = bK
		z = dn
		goto c
	}
	d6 = dn
	d7 = do
	goto J
n:
	qU = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < qU {
		dn = b4
		do = b5
		bH = b6
		bI = b7
		goto m
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = qV
	if qV != 0 {
		dn = b4
		do = b5
		bH = b6
		bI = b7
		goto m
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	dn = b4
	do = b5
	bH = b6
	bI = b7
	goto m
o:
	if dm == 0 {
		dn = di
		do = dj
		bH = dk
		bI = dl
		goto m
	}
	b4 = di
	b5 = dj
	b6 = dk
	b7 = dl
	b8 = dm
	goto n
d:
	qS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < qS {
		di = A
		dj = C
		dk = D
		dl = E
		dm = F
		goto o
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = qT
	if qT != 0 {
		di = A
		dj = C
		dk = D
		dl = E
		dm = F
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	di = A
	dj = C
	dk = D
	dl = E
	dm = F
	goto o
a:
	qQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < qQ {
		goto K
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = qR
	if qR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if i == 0 {
		di = h
		dj = j
		dk = k
		dl = l
		dm = n
		goto o
	}
	A = h
	B = i
	C = j
	D = k
	E = l
	F = n
	goto d
f:
	qP = 0
	h = Q
	i = qP
	j = R
	k = S
	f = T
	l = U
	n = qP
	goto a
w:
	fZ = 0
	Q = fX
	R = fZ
	S = fZ
	T = fY
	U = fZ
	goto f
g:
	qO = 0
	Q = ae
	R = af
	S = qO
	T = ag
	U = qO
	goto f
p:
	qN = 0
	b4 = d3
	b5 = d4
	b6 = qN
	b7 = qN
	b8 = d5
	goto n
L:
	y = 1
	z = 36
	goto c
x:
	Q = fT
	R = fU
	S = 0
	T = fV
	U = fW
	goto f
M:
	qM = 0
	h = qH
	i = qI
	j = qM
	k = qM
	f = qJ
	l = qK
	n = qL
	goto a
b:
	h = r
	i = s
	j = t
	k = u
	f = v
	l = w
	n = 0
	goto a
q:
	r = dY
	s = dZ
	t = d0
	u = d1
	v = d2
	w = 0
	goto b
N:
	dY = qD
	dZ = qE
	d0 = 0
	d1 = qF
	d2 = qG
	goto q
k:
	qC = 0
	A = de
	B = df
	C = dg
	D = qC
	E = qC
	F = dh
	goto d
r:
	qB = 0
	A = dU
	B = dV
	C = qB
	D = qB
	E = dW
	F = dX
	goto d
O:
	Q = qx
	R = qy
	S = qz
	T = qA
	U = 0
	goto f
y:
	qw = 0
	r = fP
	s = fQ
	t = qw
	u = qw
	v = fR
	w = fS
	goto b
j:
	qv = 0
	Q = b2
	R = qv
	S = b3
	T = d
	U = qv
	goto f
h:
	qu = 0
	r = ab
	s = ac
	t = qu
	u = qu
	v = d
	w = ad
	goto b
s:
	dY = dQ
	dZ = dR
	d0 = dS
	d1 = 0
	d2 = dT
	goto q
G:
	dQ = 12
	dR = bM
	dS = 0
	dT = bL
	goto s
cF:
	g6 = 22
	ss = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[64])))
	bN = Fn9194(m, bl, g7)
	a = m.M
	if bN == 0 {
		fX = g6
		fY = bl
		goto w
	}
	g8 = 0
	st = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[44])))
	sv = m.Env.PyDict_SetItem(m, su, g7, bN)
	a = m.M
	if sv < g8 {
		fP = g6
		fQ = bN
		fR = bl
		fS = g8
		goto y
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g9 {
		goto P
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ha
	if ha != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
P:
	hb = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hb {
		goto Q
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hc
	if hc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
Q:
	ev = 0
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[66])))
	bO = Fn9193(m, sx, ev, ev)
	a = m.M
	if bO == 0 {
		y = 1
		z = 24
		goto c
	}
	hd = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[44])))
	sz = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[66])))
	sA = m.Env.PyDict_SetItem(m, sy, sz, bO)
	a = m.M
	if !(0 <= sA) {
		he = 0
		Q = 24
		R = ev
		S = he
		T = bO
		U = he
		goto f
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hf {
		goto R
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hg
	if hg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
R:
	ew = 0
	sB = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[67])))
	bP = Fn9193(m, sC, ew, ew)
	a = m.M
	if bP == 0 {
		y = 1
		z = 25
		goto c
	}
	hh = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[44])))
	sE = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[67])))
	sF = m.Env.PyDict_SetItem(m, sD, sE, bP)
	a = m.M
	if !(0 <= sF) {
		hi = 0
		Q = 25
		R = ew
		S = hi
		T = bP
		U = hi
		goto f
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hj {
		goto S
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hk
	if hk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
S:
	ce = 0
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[68])))
	bQ = Fn9193(m, sH, ce, ce)
	a = m.M
	if bQ == 0 {
		y = 1
		z = 26
		goto c
	}
	hl = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[44])))
	sJ = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[68])))
	sK = m.Env.PyDict_SetItem(m, sI, sJ, bQ)
	a = m.M
	if !(0 <= sK) {
		hm = 0
		Q = 26
		R = ce
		S = hm
		T = bQ
		U = hm
		goto f
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hn {
		goto T
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ho
	if ho != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
T:
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[60])))
	bm = Fn9195(m, sM)
	a = m.M
	if bm == 0 {
		y = 1
		z = 28
		goto c
	}
	hp = 28
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[59])))
	bR = Fn9195(m, sO)
	a = m.M
	if bR == 0 {
		ae = hp
		af = ce
		ag = bm
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bR
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bm
	bS = m.Env.PyTuple_FromArray(m, e+48, int32(2))
	a = m.M
	if bS == 0 {
		dQ = hp
		dR = bR
		dS = ce
		dT = bm
		goto s
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hq {
		goto U
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hr
	if hr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
U:
	hs = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hs {
		goto V
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ht
	if ht != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
V:
	hu = 0
	hv = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[44])))
	sQ = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[69])))
	sR = m.Env.PyDict_SetItem(m, sP, sQ, bS)
	a = m.M
	if !(hu <= sR) {
		d3 = 28
		d4 = hu
		d5 = bS
		goto p
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hw {
		goto W
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hx
	if hx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
W:
	Y = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = sS
	sT = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = sT
	Gh = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = Gh
	sU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = sU
	sV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = sV
	sW = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = sW
	sX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = sX
	sY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = sY
	sZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = sZ
	s0 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = s0
	s1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = s1
	s2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = s2
	bT = Fn9196(m, e+48, 13)
	a = m.M
	if bT == 0 {
		y = 1
		z = 30
		goto c
	}
	hy = 0
	hz = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[44])))
	s4 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[74])))
	s5 = m.Env.PyDict_SetItem(m, s3, s4, bT)
	a = m.M
	if !(hy <= s5) {
		d3 = 30
		d4 = hy
		d5 = bT
		goto p
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hA {
		goto X
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hB
	if hB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
X:
	s6 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[66])))
	at = Fn9195(m, s7)
	a = m.M
	if at == 0 {
		goto L
	}
	s8 = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[75])))
	s9 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(s9)+72))
	if hD == 0 {
		goto cG
	}
	ta = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, at, hC)
	a = m.M
	X = ta
cH:
	if X != 0 {
		goto cI
	}
	ex = 0
	Q = 36
	R = ex
	S = ex
	T = at
	U = ex
	goto f
cG:
	tb = m.Env.PyObject_GetAttr(m, at, hC)
	a = m.M
	X = tb
	goto cH
cI:
	hE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hE {
		goto Y
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hF
	if hF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Y:
	hG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hG {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = hG + 1
cJ:
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[64])))
	cf = Fn9195(m, td)
	a = m.M
	if cf == 0 {
		dU = 36
		dV = X
		dW = X
		dX = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = cf
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = X
	dy = m.Env.PyObject_VectorcallMethod(m, tf, e+48, int32(-2147483646), int32(0))
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hH {
		goto Z
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hI
	if hI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Z:
	hJ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hJ {
		goto aa
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hK
	if hK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aa:
	hL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hL {
		goto ab
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hM
	if hM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ab:
	if dy == 0 {
		goto L
	}
	hN = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < hN {
		goto ac
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = hO
	if hO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
ac:
	tg = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[57])))
	bU = Fn9195(m, th)
	a = m.M
	if bU == 0 {
		y = 1
		z = 38
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bU
	hP = 38
	L = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if L == 0 {
		d3 = hP
		d4 = 0
		d5 = bU
		goto p
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hQ {
		goto ad
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hR
	if hR != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ad:
	hS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hS {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = hS + 1
cK:
	G = Fn9197(m, L)
	a = m.M
	if G == 0 {
		hT = 0
		b4 = hP
		b5 = hT
		b6 = hT
		b7 = L
		b8 = L
		goto n
	}
	hU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hU {
		goto ae
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hV
	if hV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	ey = 0
	bV = 38
	H = Fn9198(m, G)
	a = m.M
	if H == ey {
		fT = bV
		fU = ey
		fV = G
		fW = L
		goto x
	}
	ez = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[72])))
	ti = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[77])))
	tj = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[78])))
	x = Fn9199(m, H, G, hW, hW, ti, tj)
	a = m.M
	if x == 0 {
		hX = 0
		h = bV
		i = hX
		j = ey
		k = hX
		f = G
		l = L
		n = H
		goto a
	}
	if G == L {
		goto cL
	}
	hY = 0
	tk = m.G1
	tl = m.Env.PyDict_SetItemString(m, x, tk+71720, L)
	a = m.M
	if !(hY <= tl) {
		h = bV
		i = x
		j = hY
		k = 0
		f = G
		l = L
		n = H
		goto a
	}
cL:
	hZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hZ {
		goto af
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = h0
	if h0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
af:
	eA = 0
	J = m.Env.PyList_New(m, eA)
	a = m.M
	if J == eA {
		lB = bV
		lC = x
		lD = eA
		lE = G
		lF = H
		goto ag
	}
	tm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tn = m.G9
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[79])))
	h3 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[80])))
	if tm != tn {
		goto cM
	}
	to = m.Env.PyDict_SetItem(m, x, h3, h2)
	a = m.M
	h4 = to
cN:
	h5 = 0
	if h5 <= h4 {
		goto cO
	}
	h = 44
	i = x
	j = h5
	k = 0
	f = G
	l = J
	n = H
	goto a
cP:
	y0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	Fn9203(m, Z, aT)
	a = m.M
	lH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lH {
		goto ah
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = lI
	if lI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ah:
	lJ = 0
	lK = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[44])))
	y2 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[81])))
	y3 = m.Env.PyDict_SetItem(m, y1, y2, aT)
	a = m.M
	if y3 < lJ {
		r = fa
		s = V
		t = K
		u = lJ
		v = I
		w = aT
		goto b
	}
	lL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lL {
		goto ai
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lM
	if lM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ai:
	lN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lN {
		goto aj
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = lO
	if lO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aj:
	lP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lP {
		goto ak
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lQ
	if lQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ak:
	lR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lR {
		goto al
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lS
	if lS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
al:
	y4 = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[66])))
	aU = Fn9195(m, y5)
	a = m.M
	if aU != 0 {
		goto cQ
	}
	y = 1
	z = 298
	goto c
ag:
	lG = 0
	h = lB
	i = lC
	j = lD
	k = lG
	f = lE
	l = lG
	n = lF
	goto a
cM:
	tp = m.Env.PyObject_SetItem(m, x, h3, h2)
	a = m.M
	h4 = tp
	goto cN
cO:
	h6 = 0
	cg = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[82])))
	tr = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[77])))
	ts = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[44])))
	tt = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[83])))
	au = Fn9200(m, cg+732080, 1, tq, h6, tr, ts, tt)
	a = m.M
	if au == 0 {
		h = 46
		i = x
		j = h6
		k = 0
		f = G
		l = J
		n = H
		goto a
	}
	tu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	tv = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(au)+64)) = eB
	h7 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < h7 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = h7 + 1
cR:
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[85])))
	ty = Fn9201(m, x, tx, au)
	a = m.M
	if !(0 <= ty) {
		h = 46
		i = x
		j = 0
		k = au
		f = G
		l = J
		n = H
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < h8 {
		goto am
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = h9
	if h9 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
am:
	eC = 0
	ch = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[86])))
	tA = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[77])))
	tB = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[44])))
	tC = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[87])))
	ah = Fn9200(m, ch+732096, eC, tz, eC, tA, tB, tC)
	a = m.M
	if ah == 0 {
		h = 68
		i = x
		j = eC
		k = 0
		f = G
		l = J
		n = H
		goto a
	}
	tD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	tE = m.Env.PyList_Append(m, J, ah)
	a = m.M
	tF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tG = m.G9
	tH = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[88])))
	if tF != tG {
		goto cS
	}
	tI = m.Env.PyDict_SetItem(m, x, ia, ah)
	a = m.M
	ib = tI
cT:
	if 0 <= ib {
		goto cU
	}
	h = 68
	i = x
	j = 0
	k = ah
	f = G
	l = J
	n = H
	goto a
cS:
	tJ = m.Env.PyObject_SetItem(m, x, ia, ah)
	a = m.M
	ib = tJ
	goto cT
cU:
	ic = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ic {
		goto an
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = id
	if id != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
an:
	eD = 0
	ci = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[89])))
	tL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[77])))
	tM = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[44])))
	tN = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[90])))
	av = Fn9200(m, ci+732112, eD, tK, eD, tL, tM, tN)
	a = m.M
	if av == 0 {
		h = 75
		i = x
		j = eD
		k = 0
		f = G
		l = J
		n = H
		goto a
	}
	tO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	tP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tQ = m.G9
	tR = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[91])))
	if tP != tQ {
		goto cV
	}
	tS = m.Env.PyDict_SetItem(m, x, ie, av)
	a = m.M
	ig = tS
cW:
	if 0 <= ig {
		goto cX
	}
	h = 75
	i = x
	j = 0
	k = av
	f = G
	l = J
	n = H
	goto a
cV:
	tT = m.Env.PyObject_SetItem(m, x, ie, av)
	a = m.M
	ig = tT
	goto cW
cX:
	ih = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ih {
		goto ao
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ii
	if ii != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ao:
	eE = 0
	cj = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[92])))
	tV = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[77])))
	tW = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[44])))
	tX = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[93])))
	aw = Fn9200(m, cj+732128, eE, tU, eE, tV, tW, tX)
	a = m.M
	if aw == 0 {
		h = 82
		i = x
		j = eE
		k = 0
		f = G
		l = J
		n = H
		goto a
	}
	tY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	tZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	t0 = m.G9
	t1 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[94])))
	if tZ != t0 {
		goto cY
	}
	t2 = m.Env.PyDict_SetItem(m, x, ij, aw)
	a = m.M
	ik = t2
cZ:
	if 0 <= ik {
		goto c0
	}
	h = 82
	i = x
	j = 0
	k = aw
	f = G
	l = J
	n = H
	goto a
cY:
	t3 = m.Env.PyObject_SetItem(m, x, ij, aw)
	a = m.M
	ik = t3
	goto cZ
c0:
	il = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < il {
		goto ap
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = im
	if im != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ap:
	in = 0
	t4 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[57])))
	ax = Fn9195(m, t5)
	a = m.M
	if ax == 0 {
		h = 89
		i = x
		j = in
		k = 0
		f = G
		l = J
		n = H
		goto a
	}
	t6 = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[95])))
	t7 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(t7)+72))
	if ip == 0 {
		goto c1
	}
	t8 = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, ax, io)
	a = m.M
	ay = t8
c2:
	if ay != 0 {
		goto c3
	}
	h = 89
	i = x
	j = in
	k = ax
	f = G
	l = J
	n = H
	goto a
c1:
	t9 = m.Env.PyObject_GetAttr(m, ax, io)
	a = m.M
	ay = t9
	goto c2
c3:
	iq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iq {
		goto aq
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ir
	if ir != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aq:
	ua = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ub = m.G9
	uc = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[95])))
	if ua != ub {
		goto c4
	}
	ud = m.Env.PyDict_SetItem(m, x, is, ay)
	a = m.M
	it = ud
c5:
	iu = 0
	if iu <= it {
		goto c6
	}
	h = 89
	i = x
	j = ay
	k = iu
	f = G
	l = J
	n = H
	goto a
c4:
	ue = m.Env.PyObject_SetItem(m, x, is, ay)
	a = m.M
	it = ue
	goto c5
c6:
	iv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iv {
		goto ar
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iw
	if iw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ar:
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[72])))
	az = Fn9202(m, H, ug, G, x)
	a = m.M
	if az == 0 {
		qH = bV
		qI = x
		qJ = G
		qK = J
		qL = H
		goto M
	}
	uh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	Fn9203(m, J, az)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ix {
		goto as
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iy
	if iy != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	iz = 0
	iA = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[44])))
	uj = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[72])))
	uk = m.Env.PyDict_SetItem(m, ui, uj, az)
	a = m.M
	if !(iz <= uk) {
		h = bV
		i = x
		j = az
		k = iz
		f = G
		l = 0
		n = H
		goto a
	}
	iB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iB {
		goto at
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iC
	if iC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
at:
	iD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iD {
		goto au
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iE
	if iE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	iF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iF {
		goto av
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iG
	if iG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	iH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iH {
		goto aw
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iI
	if iI != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[66])))
	aA = Fn9195(m, um)
	a = m.M
	if aA == 0 {
		y = 1
		z = 92
		goto c
	}
	un = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[96])))
	uo = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(uo)+72))
	if iK == 0 {
		goto c7
	}
	up = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, aA, iJ)
	a = m.M
	bn = up
c8:
	if bn != 0 {
		goto c9
	}
	eF = 0
	Q = 92
	R = eF
	S = eF
	T = aA
	U = eF
	goto f
c7:
	uq = m.Env.PyObject_GetAttr(m, aA, iJ)
	a = m.M
	bn = uq
	goto c8
c9:
	iL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iL {
		goto ax
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iM
	if iM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bn
	N = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if N == 0 {
		d3 = 92
		d4 = 0
		d5 = bn
		goto p
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iN {
		goto ay
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iO
	if iO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ay:
	iP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iP {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = iP + 1
da:
	dz = 92
	g = Fn9197(m, N)
	a = m.M
	if g == 0 {
		dA = 0
		h = dz
		i = dA
		j = dA
		k = dA
		f = N
		l = dA
		n = N
		goto a
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iQ {
		goto az
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iR
	if iR != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	eG = 0
	p = Fn9198(m, g)
	a = m.M
	if p == eG {
		qD = dz
		qE = g
		qF = eG
		qG = N
		goto N
	}
	eH = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[71])))
	ur = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[77])))
	us = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[97])))
	b = Fn9199(m, p, g, iS, iS, ur, us)
	a = m.M
	if b == 0 {
		iT = 0
		h = dz
		i = g
		j = iT
		k = eG
		f = N
		l = iT
		n = p
		goto a
	}
	if g == N {
		goto db
	}
	iU = 0
	ut = m.G1
	uu = m.Env.PyDict_SetItemString(m, b, ut+71720, N)
	a = m.M
	if !(iU <= uu) {
		h = dz
		i = g
		j = b
		k = iU
		f = N
		l = 0
		n = p
		goto a
	}
db:
	iV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iV {
		goto aA
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iW
	if iW != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aA:
	eI = 0
	ck = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[98])))
	uw = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[77])))
	ux = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[44])))
	uy = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[99])))
	ai = Fn9200(m, ck+732144, eI, uv, eI, uw, ux, uy)
	a = m.M
	if ai == 0 {
		A = 104
		B = g
		C = b
		D = 0
		E = eI
		F = p
		goto d
	}
	uz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	uA = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(ai)+64)) = eJ
	iX = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < iX {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = iX + 1
dc:
	uB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uC = m.G9
	uD = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[101])))
	if uB != uC {
		goto dd
	}
	uE = m.Env.PyDict_SetItem(m, b, iY, ai)
	a = m.M
	iZ = uE
de:
	i0 = 0
	if i0 <= iZ {
		goto df
	}
	h = 104
	i = g
	j = b
	k = i0
	f = ai
	l = 0
	n = p
	goto a
dd:
	uF = m.Env.PyObject_SetItem(m, b, iY, ai)
	a = m.M
	iZ = uF
	goto de
df:
	i1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i1 {
		goto aB
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = i2
	if i2 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aB:
	eK = 0
	cl = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[102])))
	uH = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[77])))
	uI = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[44])))
	uJ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[103])))
	aB = Fn9200(m, cl+732160, eK, uG, eK, uH, uI, uJ)
	a = m.M
	if aB == 0 {
		A = 115
		B = g
		C = b
		D = 0
		E = eK
		F = p
		goto d
	}
	uK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	uL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uM = m.G9
	uN = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[104])))
	if uL != uM {
		goto dg
	}
	uO = m.Env.PyDict_SetItem(m, b, i3, aB)
	a = m.M
	i4 = uO
dh:
	i5 = 0
	if i5 <= i4 {
		goto di
	}
	h = 115
	i = g
	j = b
	k = i5
	f = aB
	l = 0
	n = p
	goto a
dg:
	uP = m.Env.PyObject_SetItem(m, b, i3, aB)
	a = m.M
	i4 = uP
	goto dh
di:
	i6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < i6 {
		goto aC
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = i7
	if i7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aC:
	eL = 0
	cm = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[105])))
	uR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[77])))
	uS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[44])))
	uT = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[106])))
	aC = Fn9200(m, cm+732176, eL, uQ, eL, uR, uS, uT)
	a = m.M
	if aC == 0 {
		A = 122
		B = g
		C = b
		D = 0
		E = eL
		F = p
		goto d
	}
	uU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	uV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uW = m.G9
	uX = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[107])))
	if uV != uW {
		goto dj
	}
	uY = m.Env.PyDict_SetItem(m, b, i8, aC)
	a = m.M
	i9 = uY
dk:
	ja = 0
	if ja <= i9 {
		goto dl
	}
	h = 122
	i = g
	j = b
	k = ja
	f = aC
	l = 0
	n = p
	goto a
dj:
	uZ = m.Env.PyObject_SetItem(m, b, i8, aC)
	a = m.M
	i9 = uZ
	goto dk
dl:
	jb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jb {
		goto aD
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jc
	if jc != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aD:
	eM = 0
	cn = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[108])))
	u1 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[77])))
	u2 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[44])))
	u3 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[109])))
	aD = Fn9200(m, cn+732192, eM, u0, eM, u1, u2, u3)
	a = m.M
	if aD == 0 {
		A = 125
		B = g
		C = b
		D = 0
		E = eM
		F = p
		goto d
	}
	u4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u6 = m.G9
	u7 = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[110])))
	if u5 != u6 {
		goto dm
	}
	u8 = m.Env.PyDict_SetItem(m, b, jd, aD)
	a = m.M
	je = u8
dn:
	jf = 0
	if jf <= je {
		goto do
	}
	h = 125
	i = g
	j = b
	k = jf
	f = aD
	l = 0
	n = p
	goto a
dm:
	u9 = m.Env.PyObject_SetItem(m, b, jd, aD)
	a = m.M
	je = u9
	goto dn
do:
	jg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jg {
		goto aE
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jh
	if jh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aE:
	eN = 0
	co = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[111])))
	vb = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[77])))
	vc = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[44])))
	vd = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[112])))
	aE = Fn9200(m, co+732208, eN, va, eN, vb, vc, vd)
	a = m.M
	if aE == 0 {
		A = 128
		B = g
		C = b
		D = 0
		E = eN
		F = p
		goto d
	}
	ve = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	vf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vg = m.G9
	vh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[113])))
	if vf != vg {
		goto dp
	}
	vi = m.Env.PyDict_SetItem(m, b, ji, aE)
	a = m.M
	jj = vi
dq:
	jk = 0
	if jk <= jj {
		goto dr
	}
	h = 128
	i = g
	j = b
	k = jk
	f = aE
	l = 0
	n = p
	goto a
dp:
	vj = m.Env.PyObject_SetItem(m, b, ji, aE)
	a = m.M
	jj = vj
	goto dq
dr:
	jl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jl {
		goto aF
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jm
	if jm != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aF:
	eO = 0
	cp = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[114])))
	vl = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[77])))
	vm = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[44])))
	vn = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[115])))
	aF = Fn9200(m, cp+732224, eO, vk, eO, vl, vm, vn)
	a = m.M
	if aF == 0 {
		A = 135
		B = g
		C = b
		D = 0
		E = eO
		F = p
		goto d
	}
	vo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	vp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vq = m.G9
	vr = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[116])))
	if vp != vq {
		goto ds
	}
	vs = m.Env.PyDict_SetItem(m, b, jn, aF)
	a = m.M
	jo = vs
dt:
	jp = 0
	if jp <= jo {
		goto du
	}
	h = 135
	i = g
	j = b
	k = jp
	f = aF
	l = 0
	n = p
	goto a
ds:
	vt = m.Env.PyObject_SetItem(m, b, jn, aF)
	a = m.M
	jo = vt
	goto dt
du:
	jq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jq {
		goto aG
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jr
	if jr != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aG:
	eP = 0
	cq = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[117])))
	vv = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[77])))
	vw = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[44])))
	vx = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[118])))
	aG = Fn9200(m, cq+732240, eP, vu, eP, vv, vw, vx)
	a = m.M
	if aG == 0 {
		A = 138
		B = g
		C = b
		D = 0
		E = eP
		F = p
		goto d
	}
	vy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	vz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vA = m.G9
	vB = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[119])))
	if vz != vA {
		goto dv
	}
	vC = m.Env.PyDict_SetItem(m, b, js, aG)
	a = m.M
	jt = vC
dw:
	ju = 0
	if ju <= jt {
		goto dx
	}
	h = 138
	i = g
	j = b
	k = ju
	f = aG
	l = 0
	n = p
	goto a
dv:
	vD = m.Env.PyObject_SetItem(m, b, js, aG)
	a = m.M
	jt = vD
	goto dw
dx:
	jv = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jv {
		goto aH
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jw
	if jw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aH:
	eQ = 0
	cr = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[120])))
	vF = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[77])))
	vG = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[44])))
	vH = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[121])))
	aH = Fn9200(m, cr+732256, eQ, vE, eQ, vF, vG, vH)
	a = m.M
	if aH == 0 {
		A = 141
		B = g
		C = b
		D = 0
		E = eQ
		F = p
		goto d
	}
	vI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vK = m.G9
	vL = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[122])))
	if vJ != vK {
		goto dy
	}
	vM = m.Env.PyDict_SetItem(m, b, jx, aH)
	a = m.M
	jy = vM
dz:
	jz = 0
	if jz <= jy {
		goto dA
	}
	h = 141
	i = g
	j = b
	k = jz
	f = aH
	l = 0
	n = p
	goto a
dy:
	vN = m.Env.PyObject_SetItem(m, b, jx, aH)
	a = m.M
	jy = vN
	goto dz
dA:
	jA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jA {
		goto aI
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jB
	if jB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aI:
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[122])))
	jC = m.Env.PyObject_GetItem(m, b, vP)
	a = m.M
	if jC != 0 {
		bo = jC
		goto aJ
	}
	vQ = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[122])))
	jD = Fn9195(m, vR)
	a = m.M
	if jD != 0 {
		bo = jD
		goto aJ
	}
	de = 149
	df = g
	dg = b
	dh = p
	goto k
aJ:
	vS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vT = m.G9
	vU = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[123])))
	if vS != vT {
		goto dB
	}
	vV = m.Env.PyDict_SetItem(m, b, jE, bo)
	a = m.M
	jF = vV
dC:
	jG = 0
	if jG <= jF {
		goto dD
	}
	h = 149
	i = g
	j = b
	k = jG
	f = bo
	l = 0
	n = p
	goto a
dB:
	vW = m.Env.PyObject_SetItem(m, b, jE, bo)
	a = m.M
	jF = vW
	goto dC
dD:
	jH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jH {
		goto aK
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jI
	if jI != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aK:
	eR = 0
	cs = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[124])))
	vY = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[77])))
	vZ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[44])))
	v0 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[125])))
	aI = Fn9200(m, cs+732272, eR, vX, eR, vY, vZ, v0)
	a = m.M
	if aI == 0 {
		A = 151
		B = g
		C = b
		D = 0
		E = eR
		F = p
		goto d
	}
	v1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v3 = m.G9
	v4 = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[126])))
	if v2 != v3 {
		goto dE
	}
	v5 = m.Env.PyDict_SetItem(m, b, jJ, aI)
	a = m.M
	jK = v5
dF:
	jL = 0
	if jL <= jK {
		goto dG
	}
	h = 151
	i = g
	j = b
	k = jL
	f = aI
	l = 0
	n = p
	goto a
dE:
	v6 = m.Env.PyObject_SetItem(m, b, jJ, aI)
	a = m.M
	jK = v6
	goto dF
dG:
	jM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jM {
		goto aL
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jN
	if jN != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aL:
	eS = 0
	ct = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[127])))
	v8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[77])))
	v9 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[44])))
	wa = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[128])))
	aj = Fn9200(m, ct+732288, eS, v7, eS, v8, v9, wa)
	a = m.M
	if aj == 0 {
		A = 160
		B = g
		C = b
		D = 0
		E = eS
		F = p
		goto d
	}
	wb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	wc = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aj)+64)) = eT
	jO = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < jO {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = jO + 1
dH:
	wd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	we = m.G9
	wf = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[129])))
	if wd != we {
		goto dI
	}
	wg = m.Env.PyDict_SetItem(m, b, jP, aj)
	a = m.M
	jQ = wg
dJ:
	jR = 0
	if jR <= jQ {
		goto dK
	}
	h = 160
	i = g
	j = b
	k = jR
	f = aj
	l = 0
	n = p
	goto a
dI:
	wh = m.Env.PyObject_SetItem(m, b, jP, aj)
	a = m.M
	jQ = wh
	goto dJ
dK:
	jS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jS {
		goto aM
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jT
	if jT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aM:
	eU = 0
	cu = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[130])))
	wj = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[77])))
	wk = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[44])))
	wl = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[131])))
	aJ = Fn9200(m, cu+732304, eU, wi, eU, wj, wk, wl)
	a = m.M
	if aJ == 0 {
		A = 173
		B = g
		C = b
		D = 0
		E = eU
		F = p
		goto d
	}
	wm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	wn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wo = m.G9
	wp = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[132])))
	if wn != wo {
		goto dL
	}
	wq = m.Env.PyDict_SetItem(m, b, jU, aJ)
	a = m.M
	jV = wq
dM:
	jW = 0
	if jW <= jV {
		goto dN
	}
	h = 173
	i = g
	j = b
	k = jW
	f = aJ
	l = 0
	n = p
	goto a
dL:
	wr = m.Env.PyObject_SetItem(m, b, jU, aJ)
	a = m.M
	jV = wr
	goto dM
dN:
	jX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jX {
		goto aN
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jY
	if jY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aN:
	eV = 0
	cv = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[133])))
	wt = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[77])))
	wu = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[44])))
	wv = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[134])))
	aK = Fn9200(m, cv+732320, eV, ws, eV, wt, wu, wv)
	a = m.M
	if aK == 0 {
		A = 179
		B = g
		C = b
		D = 0
		E = eV
		F = p
		goto d
	}
	ww = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	wx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wy = m.G9
	wz = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[135])))
	if wx != wy {
		goto dO
	}
	wA = m.Env.PyDict_SetItem(m, b, jZ, aK)
	a = m.M
	j0 = wA
dP:
	j1 = 0
	if j1 <= j0 {
		goto dQ
	}
	h = 179
	i = g
	j = b
	k = j1
	f = aK
	l = 0
	n = p
	goto a
dO:
	wB = m.Env.PyObject_SetItem(m, b, jZ, aK)
	a = m.M
	j0 = wB
	goto dP
dQ:
	j2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < j2 {
		goto aO
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = j3
	if j3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aO:
	wC = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[135])))
	j4 = m.Env.PyObject_GetItem(m, b, wD)
	a = m.M
	if j4 != 0 {
		bp = j4
		goto aP
	}
	wE = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	wF = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[135])))
	j5 = Fn9195(m, wF)
	a = m.M
	if j5 != 0 {
		bp = j5
		goto aP
	}
	de = 184
	df = g
	dg = b
	dh = p
	goto k
aP:
	wG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wH = m.G9
	wI = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[136])))
	if wG != wH {
		goto dR
	}
	wJ = m.Env.PyDict_SetItem(m, b, j6, bp)
	a = m.M
	j7 = wJ
dS:
	j8 = 0
	if j8 <= j7 {
		goto dT
	}
	h = 184
	i = g
	j = b
	k = j8
	f = bp
	l = 0
	n = p
	goto a
dR:
	wK = m.Env.PyObject_SetItem(m, b, j6, bp)
	a = m.M
	j7 = wK
	goto dS
dT:
	j9 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < j9 {
		goto aQ
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ka
	if ka != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aQ:
	eW = 0
	cw = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[137])))
	wM = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[77])))
	wN = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[44])))
	wO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[138])))
	aL = Fn9200(m, cw+732336, eW, wL, eW, wM, wN, wO)
	a = m.M
	if aL == 0 {
		A = 186
		B = g
		C = b
		D = 0
		E = eW
		F = p
		goto d
	}
	wP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	wQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wR = m.G9
	wS = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[139])))
	if wQ != wR {
		goto dU
	}
	wT = m.Env.PyDict_SetItem(m, b, kb, aL)
	a = m.M
	kc = wT
dV:
	kd = 0
	if kd <= kc {
		goto dW
	}
	h = 186
	i = g
	j = b
	k = kd
	f = aL
	l = 0
	n = p
	goto a
dU:
	wU = m.Env.PyObject_SetItem(m, b, kb, aL)
	a = m.M
	kc = wU
	goto dV
dW:
	ke = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ke {
		goto aR
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kf
	if kf != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aR:
	eX = 0
	cx = m.G1
	wV = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[140])))
	wW = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[77])))
	wX = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[44])))
	wY = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[141])))
	aM = Fn9200(m, cx+732352, eX, wV, eX, wW, wX, wY)
	a = m.M
	if aM == 0 {
		A = 198
		B = g
		C = b
		D = 0
		E = eX
		F = p
		goto d
	}
	wZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w1 = m.G9
	w2 = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[142])))
	if w0 != w1 {
		goto dX
	}
	w3 = m.Env.PyDict_SetItem(m, b, kg, aM)
	a = m.M
	kh = w3
dY:
	ki = 0
	if ki <= kh {
		goto dZ
	}
	h = 198
	i = g
	j = b
	k = ki
	f = aM
	l = 0
	n = p
	goto a
dX:
	w4 = m.Env.PyObject_SetItem(m, b, kg, aM)
	a = m.M
	kh = w4
	goto dY
dZ:
	kj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kj {
		goto aS
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kk
	if kk != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aS:
	eY = 0
	cy = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[143])))
	w6 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[77])))
	w7 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[44])))
	w8 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[144])))
	aN = Fn9200(m, cy+732368, eY, w5, eY, w6, w7, w8)
	a = m.M
	if aN == 0 {
		A = 204
		B = g
		C = b
		D = 0
		E = eY
		F = p
		goto d
	}
	w9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	xa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xb = m.G9
	xc = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[145])))
	if xa != xb {
		goto d0
	}
	xd = m.Env.PyDict_SetItem(m, b, kl, aN)
	a = m.M
	km = xd
d1:
	kn = 0
	if kn <= km {
		goto d2
	}
	h = 204
	i = g
	j = b
	k = kn
	f = aN
	l = 0
	n = p
	goto a
d0:
	xe = m.Env.PyObject_SetItem(m, b, kl, aN)
	a = m.M
	km = xe
	goto d1
d2:
	ko = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ko {
		goto aT
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kp
	if kp != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aT:
	eZ = 0
	cz = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[146])))
	xg = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[77])))
	xh = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[44])))
	xi = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[147])))
	aO = Fn9200(m, cz+732384, eZ, xf, eZ, xg, xh, xi)
	a = m.M
	if aO == 0 {
		A = 211
		B = g
		C = b
		D = 0
		E = eZ
		F = p
		goto d
	}
	xj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	xk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xl = m.G9
	xm = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[148])))
	if xk != xl {
		goto d3
	}
	xn = m.Env.PyDict_SetItem(m, b, kq, aO)
	a = m.M
	kr = xn
d4:
	ks = 0
	if ks <= kr {
		goto d5
	}
	h = 211
	i = g
	j = b
	k = ks
	f = aO
	l = 0
	n = p
	goto a
d3:
	xo = m.Env.PyObject_SetItem(m, b, kq, aO)
	a = m.M
	kr = xo
	goto d4
d5:
	kt = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < kt {
		goto aU
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ku
	if ku != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aU:
	e0 = 0
	cA = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[149])))
	xq = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[77])))
	xr = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[44])))
	xs = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[150])))
	ak = Fn9200(m, cA+732400, e0, xp, e0, xq, xr, xs)
	a = m.M
	if ak == 0 {
		A = 224
		B = g
		C = b
		D = 0
		E = e0
		F = p
		goto d
	}
	xt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	xu = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(ak)+64)) = e1
	kv = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < kv {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = kv + 1
d6:
	xv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xw = m.G9
	xx = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[151])))
	if xv != xw {
		goto d7
	}
	xy = m.Env.PyDict_SetItem(m, b, kw, ak)
	a = m.M
	kx = xy
d8:
	ky = 0
	if ky <= kx {
		goto d9
	}
	h = 224
	i = g
	j = b
	k = ky
	f = ak
	l = 0
	n = p
	goto a
d7:
	xz = m.Env.PyObject_SetItem(m, b, kw, ak)
	a = m.M
	kx = xz
	goto d8
d9:
	kz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kz {
		goto aV
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kA
	if kA != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aV:
	e2 = 0
	cB = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[152])))
	xB = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[77])))
	xC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[44])))
	xD = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[153])))
	al = Fn9200(m, cB+732416, e2, xA, e2, xB, xC, xD)
	a = m.M
	if al == 0 {
		A = 235
		B = g
		C = b
		D = 0
		E = e2
		F = p
		goto d
	}
	xE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	xF = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(al)+64)) = e3
	kB = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < kB {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = kB + 1
ea:
	xG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xH = m.G9
	xI = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[154])))
	if xG != xH {
		goto eb
	}
	xJ = m.Env.PyDict_SetItem(m, b, kC, al)
	a = m.M
	kD = xJ
ec:
	kE = 0
	if kE <= kD {
		goto ed
	}
	h = 235
	i = g
	j = b
	k = kE
	f = al
	l = 0
	n = p
	goto a
eb:
	xK = m.Env.PyObject_SetItem(m, b, kC, al)
	a = m.M
	kD = xK
	goto ec
ed:
	kF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kF {
		goto aW
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kG
	if kG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aW:
	e4 = 0
	cC = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[155])))
	xM = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[77])))
	xN = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[44])))
	xO = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[156])))
	aP = Fn9200(m, cC+732432, e4, xL, e4, xM, xN, xO)
	a = m.M
	if aP == 0 {
		A = 245
		B = g
		C = b
		D = 0
		E = e4
		F = p
		goto d
	}
	xP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	xQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xR = m.G9
	xS = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[157])))
	if xQ != xR {
		goto ee
	}
	xT = m.Env.PyDict_SetItem(m, b, kH, aP)
	a = m.M
	kI = xT
ef:
	kJ = 0
	if kJ <= kI {
		goto eg
	}
	h = 245
	i = g
	j = b
	k = kJ
	f = aP
	l = 0
	n = p
	goto a
ee:
	xU = m.Env.PyObject_SetItem(m, b, kH, aP)
	a = m.M
	kI = xU
	goto ef
eg:
	kK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kK {
		goto aX
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = kL
	if kL != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aX:
	e5 = 0
	cD = m.G1
	xV = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[158])))
	xW = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[77])))
	xX = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[44])))
	xY = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[159])))
	aQ = Fn9200(m, cD+732448, e5, xV, e5, xW, xX, xY)
	a = m.M
	if aQ == 0 {
		A = 257
		B = g
		C = b
		D = 0
		E = e5
		F = p
		goto d
	}
	xZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	x0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x1 = m.G9
	x2 = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[160])))
	if x0 != x1 {
		goto eh
	}
	x3 = m.Env.PyDict_SetItem(m, b, kM, aQ)
	a = m.M
	kN = x3
ei:
	kO = 0
	if kO <= kN {
		goto ej
	}
	h = 257
	i = g
	j = b
	k = kO
	f = aQ
	l = 0
	n = p
	goto a
eh:
	x4 = m.Env.PyObject_SetItem(m, b, kM, aQ)
	a = m.M
	kN = x4
	goto ei
ej:
	kP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kP {
		goto aY
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kQ
	if kQ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aY:
	e6 = 0
	cE = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[161])))
	x6 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[77])))
	x7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[44])))
	x8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[162])))
	aR = Fn9200(m, cE+732464, e6, x5, e6, x6, x7, x8)
	a = m.M
	if aR == 0 {
		A = 261
		B = g
		C = b
		D = 0
		E = e6
		F = p
		goto d
	}
	x9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	ya = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yb = m.G9
	yc = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[163])))
	if ya != yb {
		goto ek
	}
	yd = m.Env.PyDict_SetItem(m, b, kR, aR)
	a = m.M
	kS = yd
el:
	kT = 0
	if kT <= kS {
		goto em
	}
	h = 261
	i = g
	j = b
	k = kT
	f = aR
	l = 0
	n = p
	goto a
ek:
	ye = m.Env.PyObject_SetItem(m, b, kR, aR)
	a = m.M
	kS = ye
	goto el
em:
	kU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kU {
		goto aZ
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kV
	if kV != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aZ:
	e7 = 0
	cF = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[164])))
	yg = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[77])))
	yh = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[44])))
	yi = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[165])))
	aS = Fn9200(m, cF+732480, e7, yf, e7, yg, yh, yi)
	a = m.M
	if aS == 0 {
		A = 268
		B = g
		C = b
		D = 0
		E = e7
		F = p
		goto d
	}
	yj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	yk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yl = m.G9
	ym = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[166])))
	if yk != yl {
		goto en
	}
	yn = m.Env.PyDict_SetItem(m, b, kW, aS)
	a = m.M
	kX = yn
eo:
	kY = 0
	if kY <= kX {
		goto ep
	}
	h = 268
	i = g
	j = b
	k = kY
	f = aS
	l = 0
	n = p
	goto a
en:
	yo = m.Env.PyObject_SetItem(m, b, kW, aS)
	a = m.M
	kX = yo
	goto eo
ep:
	kZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kZ {
		goto a0
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = k0
	if k0 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a0:
	yp = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[71])))
	bq = Fn9202(m, p, yq, g, b)
	a = m.M
	if bq == 0 {
		de = 92
		df = g
		dg = b
		dh = p
		goto k
	}
	yr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	k1 = 0
	k2 = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[44])))
	yt = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[71])))
	yu = m.Env.PyDict_SetItem(m, ys, yt, bq)
	a = m.M
	if !(k1 <= yu) {
		h = 92
		i = g
		j = b
		k = k1
		f = bq
		l = 0
		n = p
		goto a
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < k3 {
		goto a1
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = k4
	if k4 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a1:
	k5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k5 {
		goto a2
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k6
	if k6 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a2:
	k7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < k7 {
		goto a3
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = k8
	if k8 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a3:
	k9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k9 {
		goto a4
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = la
	if la != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a4:
	yv = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[57])))
	bW = Fn9195(m, yw)
	a = m.M
	if bW == 0 {
		y = 1
		z = 277
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bW
	lb = 277
	lc = 0
	O = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if O == 0 {
		dU = lb
		dV = bW
		dW = lc
		dX = 0
		goto r
	}
	ld = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ld {
		goto a5
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = le
	if le != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
a5:
	lf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lf {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = lf + 1
eq:
	K = Fn9197(m, O)
	a = m.M
	if K == 0 {
		dU = lb
		dV = O
		dW = lc
		dX = O
		goto r
	}
	lg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lg {
		goto a6
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lh
	if lh != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a6:
	V = Fn9198(m, K)
	a = m.M
	if V == 0 {
		li = 0
		b4 = 277
		b5 = K
		b6 = li
		b7 = li
		b8 = O
		goto n
	}
	e8 = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[81])))
	yx = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[77])))
	yy = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[167])))
	I = Fn9199(m, V, K, lj, lj, yx, yy)
	a = m.M
	if I == 0 {
		de = 277
		df = V
		dg = K
		dh = O
		goto k
	}
	if K == O {
		goto er
	}
	lk = 0
	yz = m.G1
	yA = m.Env.PyDict_SetItemString(m, I, yz+71720, O)
	a = m.M
	if !(lk <= yA) {
		h = 277
		i = V
		j = K
		k = lk
		f = I
		l = 0
		n = O
		goto a
	}
er:
	ll = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ll {
		goto a7
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lm
	if lm != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a7:
	e9 = 0
	fa = 277
	Z = m.Env.PyList_New(m, e9)
	a = m.M
	if Z == e9 {
		dY = fa
		dZ = V
		d0 = K
		d1 = e9
		d2 = I
		goto q
	}
	yB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	yC = m.G9
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[168])))
	lp = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[80])))
	if yB != yC {
		goto es
	}
	yD = m.Env.PyDict_SetItem(m, I, lp, lo)
	a = m.M
	lq = yD
et:
	lr = 0
	if lr <= lq {
		goto eu
	}
	h = 287
	i = V
	j = K
	k = lr
	f = I
	l = 0
	n = Z
	goto a
es:
	yE = m.Env.PyObject_SetItem(m, I, lp, lo)
	a = m.M
	lq = yE
	goto et
eu:
	ls = 0
	cG = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[169])))
	yG = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[77])))
	yH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[44])))
	yI = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[170])))
	br = Fn9200(m, cG+732496, 1, yF, ls, yG, yH, yI)
	a = m.M
	if br == 0 {
		h = 289
		i = V
		j = K
		k = ls
		f = I
		l = 0
		n = Z
		goto a
	}
	yJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	lt = 0
	yK = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[85])))
	yM = Fn9201(m, I, yL, br)
	a = m.M
	if !(lt <= yM) {
		h = 289
		i = V
		j = K
		k = lt
		f = I
		l = br
		n = Z
		goto a
	}
	lu = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < lu {
		goto a8
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = lv
	if lv != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a8:
	fb = 0
	cH = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[171])))
	yO = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[77])))
	yP = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[44])))
	yQ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[172])))
	am = Fn9200(m, cH+732512, fb, yN, fb, yO, yP, yQ)
	a = m.M
	if am == 0 {
		h = 294
		i = V
		j = K
		k = fb
		f = I
		l = 0
		n = Z
		goto a
	}
	yR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	yS = m.Env.PyList_Append(m, Z, am)
	a = m.M
	yT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	yU = m.G9
	yV = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[101])))
	if yT != yU {
		goto ev
	}
	yW = m.Env.PyDict_SetItem(m, I, lw, am)
	a = m.M
	lx = yW
ew:
	ly = 0
	if ly <= lx {
		goto ex
	}
	h = 294
	i = V
	j = K
	k = ly
	f = I
	l = am
	n = Z
	goto a
ev:
	yX = m.Env.PyObject_SetItem(m, I, lw, am)
	a = m.M
	lx = yX
	goto ew
ex:
	lz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lz {
		goto a9
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = lA
	if lA != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a9:
	yY = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[81])))
	aT = Fn9202(m, V, yZ, K, I)
	a = m.M
	if aT != 0 {
		goto cP
	}
	lB = fa
	lC = V
	lD = K
	lE = I
	lF = Z
	goto ag
cQ:
	y6 = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[96])))
	y7 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(y7)+72))
	if lU == 0 {
		goto ey
	}
	y8 = m.T0[lU].(func(*base.Module, int32, int32) int32)(m, aU, lT)
	a = m.M
	bs = y8
ez:
	if bs != 0 {
		goto eA
	}
	d6 = 298
	d7 = aU
	goto J
ey:
	y9 = m.Env.PyObject_GetAttr(m, aU, lT)
	a = m.M
	bs = y9
	goto ez
eA:
	lV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lV {
		goto ba
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lW
	if lW != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bs
	lX = 298
	lY = 0
	P = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if P == 0 {
		dU = lX
		dV = bs
		dW = 0
		dX = lY
		goto r
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lZ {
		goto bb
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = l1
	if l1 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bb:
	l2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < l2 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = l2 + 1
eB:
	o = Fn9197(m, P)
	a = m.M
	if o == 0 {
		de = lX
		df = P
		dg = P
		dh = lY
		goto k
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < l3 {
		goto bc
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = l4
	if l4 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bc:
	fc = 0
	cI = 298
	q = Fn9198(m, o)
	a = m.M
	if q == fc {
		qx = cI
		qy = P
		qz = fc
		qA = o
		goto O
	}
	fd = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[70])))
	za = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[77])))
	zb = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[173])))
	c = Fn9199(m, q, o, l5, l5, za, zb)
	a = m.M
	if c == 0 {
		dY = cI
		dZ = q
		d0 = P
		d1 = fc
		d2 = o
		goto q
	}
	if o == P {
		goto eC
	}
	l6 = 0
	zc = m.G1
	zd = m.Env.PyDict_SetItemString(m, c, zc+71720, P)
	a = m.M
	if zd < l6 {
		r = cI
		s = q
		t = P
		u = l6
		v = o
		w = c
		goto b
	}
eC:
	l7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < l7 {
		goto bd
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = l8
	if l8 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bd:
	fe = 0
	cJ = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[174])))
	zf = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[77])))
	zg = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[44])))
	zh = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[175])))
	an = Fn9200(m, cJ+732528, fe, ze, fe, zf, zg, zh)
	a = m.M
	if an == 0 {
		r = 309
		s = q
		t = fe
		u = 0
		v = o
		w = c
		goto b
	}
	zi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	zj = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = ff
	l9 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < l9 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = l9 + 1
eD:
	zk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zl = m.G9
	zm = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[101])))
	if zk != zl {
		goto eE
	}
	zn = m.Env.PyDict_SetItem(m, c, ma, an)
	a = m.M
	mb = zn
eF:
	mc = 0
	if mc <= mb {
		goto eG
	}
	r = 309
	s = q
	t = an
	u = mc
	v = o
	w = c
	goto b
eE:
	zo = m.Env.PyObject_SetItem(m, c, ma, an)
	a = m.M
	mb = zo
	goto eF
eG:
	md = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < md {
		goto be
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = me
	if me != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
be:
	fg = 0
	cK = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[176])))
	zq = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[77])))
	zr = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[44])))
	zs = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[177])))
	aV = Fn9200(m, cK+732544, fg, zp, fg, zq, zr, zs)
	a = m.M
	if aV == 0 {
		r = 322
		s = q
		t = fg
		u = 0
		v = o
		w = c
		goto b
	}
	zt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	zu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zv = m.G9
	zw = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[107])))
	if zu != zv {
		goto eH
	}
	zx = m.Env.PyDict_SetItem(m, c, mf, aV)
	a = m.M
	mg = zx
eI:
	mh = 0
	if mh <= mg {
		goto eJ
	}
	r = 322
	s = q
	t = aV
	u = mh
	v = o
	w = c
	goto b
eH:
	zy = m.Env.PyObject_SetItem(m, c, mf, aV)
	a = m.M
	mg = zy
	goto eI
eJ:
	mi = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < mi {
		goto bf
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = mj
	if mj != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bf:
	fh = 0
	cL = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[178])))
	zA = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[77])))
	zB = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[44])))
	zC = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[179])))
	aW = Fn9200(m, cL+732560, fh, zz, fh, zA, zB, zC)
	a = m.M
	if aW == 0 {
		r = 325
		s = q
		t = fh
		u = 0
		v = o
		w = c
		goto b
	}
	zD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	zE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zF = m.G9
	zG = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[104])))
	if zE != zF {
		goto eK
	}
	zH = m.Env.PyDict_SetItem(m, c, mk, aW)
	a = m.M
	ml = zH
eL:
	mm = 0
	if mm <= ml {
		goto eM
	}
	r = 325
	s = q
	t = aW
	u = mm
	v = o
	w = c
	goto b
eK:
	zI = m.Env.PyObject_SetItem(m, c, mk, aW)
	a = m.M
	ml = zI
	goto eL
eM:
	mn = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < mn {
		goto bg
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = mo
	if mo != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bg:
	fi = 0
	cM = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[180])))
	zK = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[77])))
	zL = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[44])))
	zM = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[181])))
	aX = Fn9200(m, cM+732576, fi, zJ, fi, zK, zL, zM)
	a = m.M
	if aX == 0 {
		r = 328
		s = q
		t = fi
		u = 0
		v = o
		w = c
		goto b
	}
	zN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	zO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zP = m.G9
	zQ = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[110])))
	if zO != zP {
		goto eN
	}
	zR = m.Env.PyDict_SetItem(m, c, mp, aX)
	a = m.M
	mq = zR
eO:
	mr = 0
	if mr <= mq {
		goto eP
	}
	r = 328
	s = q
	t = aX
	u = mr
	v = o
	w = c
	goto b
eN:
	zS = m.Env.PyObject_SetItem(m, c, mp, aX)
	a = m.M
	mq = zS
	goto eO
eP:
	ms = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ms {
		goto bh
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = mt
	if mt != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bh:
	fj = 0
	cN = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[182])))
	zU = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[77])))
	zV = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[44])))
	zW = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[183])))
	aY = Fn9200(m, cN+732592, fj, zT, fj, zU, zV, zW)
	a = m.M
	if aY == 0 {
		r = 331
		s = q
		t = fj
		u = 0
		v = o
		w = c
		goto b
	}
	zX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	zY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zZ = m.G9
	z0 = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[116])))
	if zY != zZ {
		goto eQ
	}
	z1 = m.Env.PyDict_SetItem(m, c, mu, aY)
	a = m.M
	mv = z1
eR:
	mw = 0
	if mw <= mv {
		goto eS
	}
	r = 331
	s = q
	t = aY
	u = mw
	v = o
	w = c
	goto b
eQ:
	z2 = m.Env.PyObject_SetItem(m, c, mu, aY)
	a = m.M
	mv = z2
	goto eR
eS:
	mx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mx {
		goto bi
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = my
	if my != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bi:
	fk = 0
	cO = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[184])))
	z4 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[77])))
	z5 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[44])))
	z6 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[185])))
	aZ = Fn9200(m, cO+732608, fk, z3, fk, z4, z5, z6)
	a = m.M
	if aZ == 0 {
		r = 334
		s = q
		t = fk
		u = 0
		v = o
		w = c
		goto b
	}
	z7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	z8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z9 = m.G9
	Aa = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[119])))
	if z8 != z9 {
		goto eT
	}
	Ab = m.Env.PyDict_SetItem(m, c, mz, aZ)
	a = m.M
	mA = Ab
eU:
	mB = 0
	if mB <= mA {
		goto eV
	}
	r = 334
	s = q
	t = aZ
	u = mB
	v = o
	w = c
	goto b
eT:
	Ac = m.Env.PyObject_SetItem(m, c, mz, aZ)
	a = m.M
	mA = Ac
	goto eU
eV:
	mC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mC {
		goto bj
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mD
	if mD != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bj:
	fl = 0
	cP = m.G1
	Ad = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[186])))
	Ae = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[77])))
	Af = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[44])))
	Ag = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[187])))
	a0 = Fn9200(m, cP+732624, fl, Ad, fl, Ae, Af, Ag)
	a = m.M
	if a0 == 0 {
		r = 337
		s = q
		t = fl
		u = 0
		v = o
		w = c
		goto b
	}
	Ah = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	Ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Aj = m.G9
	Ak = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[122])))
	if Ai != Aj {
		goto eW
	}
	Al = m.Env.PyDict_SetItem(m, c, mE, a0)
	a = m.M
	mF = Al
eX:
	mG = 0
	if mG <= mF {
		goto eY
	}
	r = 337
	s = q
	t = a0
	u = mG
	v = o
	w = c
	goto b
eW:
	Am = m.Env.PyObject_SetItem(m, c, mE, a0)
	a = m.M
	mF = Am
	goto eX
eY:
	mH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mH {
		goto bk
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mI
	if mI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bk:
	An = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[122])))
	mJ = m.Env.PyObject_GetItem(m, c, Ao)
	a = m.M
	if mJ != 0 {
		bt = mJ
		goto bl
	}
	Ap = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[122])))
	mK = Fn9195(m, Aq)
	a = m.M
	if mK != 0 {
		bt = mK
		goto bl
	}
	mL = 0
	r = 345
	s = q
	t = mL
	u = mL
	v = o
	w = c
	goto b
bl:
	Ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	As = m.G9
	At = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[123])))
	if Ar != As {
		goto eZ
	}
	Au = m.Env.PyDict_SetItem(m, c, mM, bt)
	a = m.M
	mN = Au
e0:
	mO = 0
	if mO <= mN {
		goto e1
	}
	r = 345
	s = q
	t = bt
	u = mO
	v = o
	w = c
	goto b
eZ:
	Av = m.Env.PyObject_SetItem(m, c, mM, bt)
	a = m.M
	mN = Av
	goto e0
e1:
	mP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mP {
		goto bm
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mQ
	if mQ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bm:
	fm = 0
	cQ = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[188])))
	Ax = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[77])))
	Ay = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[44])))
	Az = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[189])))
	a1 = Fn9200(m, cQ+732640, fm, Aw, fm, Ax, Ay, Az)
	a = m.M
	if a1 == 0 {
		r = 347
		s = q
		t = fm
		u = 0
		v = o
		w = c
		goto b
	}
	AA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	AB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AC = m.G9
	AD = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[126])))
	if AB != AC {
		goto e2
	}
	AE = m.Env.PyDict_SetItem(m, c, mR, a1)
	a = m.M
	mS = AE
e3:
	mT = 0
	if mT <= mS {
		goto e4
	}
	r = 347
	s = q
	t = a1
	u = mT
	v = o
	w = c
	goto b
e2:
	AF = m.Env.PyObject_SetItem(m, c, mR, a1)
	a = m.M
	mS = AF
	goto e3
e4:
	mU = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < mU {
		goto bn
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = mV
	if mV != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bn:
	fn = 0
	cR = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[190])))
	AH = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[77])))
	AI = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[44])))
	AJ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[191])))
	ao = Fn9200(m, cR+732656, fn, AG, fn, AH, AI, AJ)
	a = m.M
	if ao == 0 {
		r = 356
		s = q
		t = fn
		u = 0
		v = o
		w = c
		goto b
	}
	AK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	AL = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = fo
	mW = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < mW {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = mW + 1
e5:
	AM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AN = m.G9
	AO = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[129])))
	if AM != AN {
		goto e6
	}
	AP = m.Env.PyDict_SetItem(m, c, mX, ao)
	a = m.M
	mY = AP
e7:
	mZ = 0
	if mZ <= mY {
		goto e8
	}
	r = 356
	s = q
	t = ao
	u = mZ
	v = o
	w = c
	goto b
e6:
	AQ = m.Env.PyObject_SetItem(m, c, mX, ao)
	a = m.M
	mY = AQ
	goto e7
e8:
	m0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < m0 {
		goto bo
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = m1
	if m1 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bo:
	fp = 0
	cS = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[192])))
	AS = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[77])))
	AT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[44])))
	AU = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[193])))
	a2 = Fn9200(m, cS+732672, fp, AR, fp, AS, AT, AU)
	a = m.M
	if a2 == 0 {
		r = 359
		s = q
		t = fp
		u = 0
		v = o
		w = c
		goto b
	}
	AV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	AW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AX = m.G9
	AY = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[113])))
	if AW != AX {
		goto e9
	}
	AZ = m.Env.PyDict_SetItem(m, c, m2, a2)
	a = m.M
	m3 = AZ
fa:
	m4 = 0
	if m4 <= m3 {
		goto fb
	}
	r = 359
	s = q
	t = a2
	u = m4
	v = o
	w = c
	goto b
e9:
	A0 = m.Env.PyObject_SetItem(m, c, m2, a2)
	a = m.M
	m3 = A0
	goto fa
fb:
	m5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < m5 {
		goto bp
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = m6
	if m6 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bp:
	fq = 0
	cT = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[194])))
	A2 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[77])))
	A3 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[44])))
	A4 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[195])))
	a3 = Fn9200(m, cT+732688, fq, A1, fq, A2, A3, A4)
	a = m.M
	if a3 == 0 {
		r = 366
		s = q
		t = fq
		u = 0
		v = o
		w = c
		goto b
	}
	A5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	A6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A7 = m.G9
	A8 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[132])))
	if A6 != A7 {
		goto fc
	}
	A9 = m.Env.PyDict_SetItem(m, c, m7, a3)
	a = m.M
	m8 = A9
fd:
	m9 = 0
	if m9 <= m8 {
		goto fe
	}
	r = 366
	s = q
	t = a3
	u = m9
	v = o
	w = c
	goto b
fc:
	Ba = m.Env.PyObject_SetItem(m, c, m7, a3)
	a = m.M
	m8 = Ba
	goto fd
fe:
	na = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < na {
		goto bq
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = nb
	if nb != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bq:
	fr = 0
	cU = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[196])))
	Bc = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[77])))
	Bd = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[44])))
	Be = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[197])))
	a4 = Fn9200(m, cU+732704, fr, Bb, fr, Bc, Bd, Be)
	a = m.M
	if a4 == 0 {
		r = 372
		s = q
		t = fr
		u = 0
		v = o
		w = c
		goto b
	}
	Bf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	Bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bh = m.G9
	Bi = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[135])))
	if Bg != Bh {
		goto ff
	}
	Bj = m.Env.PyDict_SetItem(m, c, nc, a4)
	a = m.M
	nd = Bj
fg:
	ne = 0
	if ne <= nd {
		goto fh
	}
	r = 372
	s = q
	t = a4
	u = ne
	v = o
	w = c
	goto b
ff:
	Bk = m.Env.PyObject_SetItem(m, c, nc, a4)
	a = m.M
	nd = Bk
	goto fg
fh:
	nf = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < nf {
		goto br
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ng
	if ng != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
br:
	Bl = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[135])))
	nh = m.Env.PyObject_GetItem(m, c, Bm)
	a = m.M
	if nh != 0 {
		bu = nh
		goto bs
	}
	Bn = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[135])))
	ni = Fn9195(m, Bo)
	a = m.M
	if ni != 0 {
		bu = ni
		goto bs
	}
	nj = 0
	r = 378
	s = q
	t = nj
	u = nj
	v = o
	w = c
	goto b
bs:
	Bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bq = m.G9
	Br = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[136])))
	if Bp != Bq {
		goto fi
	}
	Bs = m.Env.PyDict_SetItem(m, c, nk, bu)
	a = m.M
	nl = Bs
fj:
	nm = 0
	if nm <= nl {
		goto fk
	}
	r = 378
	s = q
	t = bu
	u = nm
	v = o
	w = c
	goto b
fi:
	Bt = m.Env.PyObject_SetItem(m, c, nk, bu)
	a = m.M
	nl = Bt
	goto fj
fk:
	nn = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < nn {
		goto bt
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = no
	if no != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bt:
	fs = 0
	cV = m.G1
	Bu = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[198])))
	Bv = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[77])))
	Bw = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[44])))
	Bx = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[199])))
	a5 = Fn9200(m, cV+732720, fs, Bu, fs, Bv, Bw, Bx)
	a = m.M
	if a5 == 0 {
		r = 380
		s = q
		t = fs
		u = 0
		v = o
		w = c
		goto b
	}
	By = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	Bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BA = m.G9
	BB = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[142])))
	if Bz != BA {
		goto fl
	}
	BC = m.Env.PyDict_SetItem(m, c, np, a5)
	a = m.M
	nq = BC
fm:
	nr = 0
	if nr <= nq {
		goto fn
	}
	r = 380
	s = q
	t = a5
	u = nr
	v = o
	w = c
	goto b
fl:
	BD = m.Env.PyObject_SetItem(m, c, np, a5)
	a = m.M
	nq = BD
	goto fm
fn:
	ns = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ns {
		goto bu
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = nt
	if nt != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bu:
	ft = 0
	cW = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[200])))
	BF = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[77])))
	BG = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[44])))
	BH = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[201])))
	a6 = Fn9200(m, cW+732736, ft, BE, ft, BF, BG, BH)
	a = m.M
	if a6 == 0 {
		r = 385
		s = q
		t = ft
		u = 0
		v = o
		w = c
		goto b
	}
	BI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	BJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BK = m.G9
	BL = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[202])))
	if BJ != BK {
		goto fo
	}
	BM = m.Env.PyDict_SetItem(m, c, nu, a6)
	a = m.M
	nv = BM
fp:
	nw = 0
	if nw <= nv {
		goto fq
	}
	r = 385
	s = q
	t = a6
	u = nw
	v = o
	w = c
	goto b
fo:
	BN = m.Env.PyObject_SetItem(m, c, nu, a6)
	a = m.M
	nv = BN
	goto fp
fq:
	nx = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < nx {
		goto bv
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ny
	if ny != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bv:
	fu = 0
	cX = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[203])))
	BP = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[77])))
	BQ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[44])))
	BR = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[204])))
	a7 = Fn9200(m, cX+732752, fu, BO, fu, BP, BQ, BR)
	a = m.M
	if a7 == 0 {
		r = 397
		s = q
		t = fu
		u = 0
		v = o
		w = c
		goto b
	}
	BS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	BT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BU = m.G9
	BV = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[145])))
	if BT != BU {
		goto fr
	}
	BW = m.Env.PyDict_SetItem(m, c, nz, a7)
	a = m.M
	nA = BW
fs:
	nB = 0
	if nB <= nA {
		goto ft
	}
	r = 397
	s = q
	t = a7
	u = nB
	v = o
	w = c
	goto b
fr:
	BX = m.Env.PyObject_SetItem(m, c, nz, a7)
	a = m.M
	nA = BX
	goto fs
ft:
	nC = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < nC {
		goto bw
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = nD
	if nD != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bw:
	fv = 0
	cY = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[205])))
	BZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[77])))
	B0 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[44])))
	B1 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[206])))
	a8 = Fn9200(m, cY+732768, fv, BY, fv, BZ, B0, B1)
	a = m.M
	if a8 == 0 {
		r = 404
		s = q
		t = fv
		u = 0
		v = o
		w = c
		goto b
	}
	B2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	B3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B4 = m.G9
	B5 = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[148])))
	if B3 != B4 {
		goto fu
	}
	B6 = m.Env.PyDict_SetItem(m, c, nE, a8)
	a = m.M
	nF = B6
fv:
	nG = 0
	if nG <= nF {
		goto fw
	}
	h = 404
	i = q
	j = a8
	k = 0
	f = o
	l = c
	n = nG
	goto a
fu:
	B7 = m.Env.PyObject_SetItem(m, c, nE, a8)
	a = m.M
	nF = B7
	goto fv
fw:
	nH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < nH {
		goto bx
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = nI
	if nI != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bx:
	fw = 0
	cZ = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[207])))
	B9 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[77])))
	Ca = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[44])))
	Cb = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[208])))
	ap = Fn9200(m, cZ+732784, fw, B8, fw, B9, Ca, Cb)
	a = m.M
	if ap == 0 {
		r = 407
		s = q
		t = fw
		u = 0
		v = o
		w = c
		goto b
	}
	Cc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	Cd = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(ap)+64)) = fx
	nJ = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < nJ {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = nJ + 1
fx:
	Ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cf = m.G9
	Cg = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[151])))
	if Ce != Cf {
		goto fy
	}
	Ch = m.Env.PyDict_SetItem(m, c, nK, ap)
	a = m.M
	nL = Ch
fz:
	nM = 0
	if nM <= nL {
		goto fA
	}
	h = 407
	i = q
	j = ap
	k = 0
	f = o
	l = c
	n = nM
	goto a
fy:
	Ci = m.Env.PyObject_SetItem(m, c, nK, ap)
	a = m.M
	nL = Ci
	goto fz
fA:
	nN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < nN {
		goto by
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = nO
	if nO != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
by:
	fy = 0
	c0 = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[209])))
	Ck = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[77])))
	Cl = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[44])))
	Cm = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[210])))
	aq = Fn9200(m, c0+732800, fy, Cj, fy, Ck, Cl, Cm)
	a = m.M
	if aq == 0 {
		r = 410
		s = q
		t = fy
		u = 0
		v = o
		w = c
		goto b
	}
	Cn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	Co = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aq)+64)) = fz
	nP = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < nP {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = nP + 1
fB:
	Cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cq = m.G9
	Cr = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[154])))
	if Cp != Cq {
		goto fC
	}
	Cs = m.Env.PyDict_SetItem(m, c, nQ, aq)
	a = m.M
	nR = Cs
fD:
	nS = 0
	if nS <= nR {
		goto fE
	}
	h = 410
	i = q
	j = aq
	k = 0
	f = o
	l = c
	n = nS
	goto a
fC:
	Ct = m.Env.PyObject_SetItem(m, c, nQ, aq)
	a = m.M
	nR = Ct
	goto fD
fE:
	nT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < nT {
		goto bz
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = nU
	if nU != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bz:
	fA = 0
	c1 = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[211])))
	Cv = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[77])))
	Cw = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[44])))
	Cx = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[212])))
	a9 = Fn9200(m, c1+732816, fA, Cu, fA, Cv, Cw, Cx)
	a = m.M
	if a9 == 0 {
		r = 422
		s = q
		t = fA
		u = 0
		v = o
		w = c
		goto b
	}
	Cy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	Cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CA = m.G9
	CB = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[160])))
	if Cz != CA {
		goto fF
	}
	CC = m.Env.PyDict_SetItem(m, c, nV, a9)
	a = m.M
	nW = CC
fG:
	nX = 0
	if nX <= nW {
		goto fH
	}
	h = 422
	i = q
	j = a9
	k = 0
	f = o
	l = c
	n = nX
	goto a
fF:
	CD = m.Env.PyObject_SetItem(m, c, nV, a9)
	a = m.M
	nW = CD
	goto fG
fH:
	nY = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < nY {
		goto bA
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = nZ
	if nZ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bA:
	fB = 0
	c2 = m.G1
	CE = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[213])))
	CF = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[77])))
	CG = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[44])))
	CH = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[214])))
	ba = Fn9200(m, c2+732832, fB, CE, fB, CF, CG, CH)
	a = m.M
	if ba == 0 {
		r = 426
		s = q
		t = fB
		u = 0
		v = o
		w = c
		goto b
	}
	CI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	CJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CK = m.G9
	CL = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[163])))
	if CJ != CK {
		goto fI
	}
	CM = m.Env.PyDict_SetItem(m, c, n0, ba)
	a = m.M
	n1 = CM
fJ:
	n2 = 0
	if n2 <= n1 {
		goto fK
	}
	h = 426
	i = q
	j = ba
	k = 0
	f = o
	l = c
	n = n2
	goto a
fI:
	CN = m.Env.PyObject_SetItem(m, c, n0, ba)
	a = m.M
	n1 = CN
	goto fJ
fK:
	n3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < n3 {
		goto bB
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = n4
	if n4 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bB:
	fC = 0
	c3 = m.G1
	CO = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[215])))
	CP = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[77])))
	CQ = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[44])))
	CR = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[216])))
	bb = Fn9200(m, c3+732848, fC, CO, fC, CP, CQ, CR)
	a = m.M
	if bb == 0 {
		r = 433
		s = q
		t = fC
		u = 0
		v = o
		w = c
		goto b
	}
	CS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	CT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CU = m.G9
	CV = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[166])))
	if CT != CU {
		goto fL
	}
	CW = m.Env.PyDict_SetItem(m, c, n5, bb)
	a = m.M
	n6 = CW
fM:
	n7 = 0
	if n7 <= n6 {
		goto fN
	}
	h = 433
	i = q
	j = bb
	k = 0
	f = o
	l = c
	n = n7
	goto a
fL:
	CX = m.Env.PyObject_SetItem(m, c, n5, bb)
	a = m.M
	n6 = CX
	goto fM
fN:
	n8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < n8 {
		goto bC
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = n9
	if n9 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bC:
	CY = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[70])))
	bv = Fn9202(m, q, CZ, o, c)
	a = m.M
	if bv == 0 {
		fP = cI
		fQ = q
		fR = o
		fS = c
		goto y
	}
	C0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	oa = 0
	ob = m.G1
	C1 = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[44])))
	C2 = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[70])))
	C3 = m.Env.PyDict_SetItem(m, C1, C2, bv)
	a = m.M
	if !(oa <= C3) {
		h = cI
		i = q
		j = bv
		k = 0
		f = o
		l = c
		n = oa
		goto a
	}
	oc = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < oc {
		goto bD
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = od
	if od != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bD:
	oe = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oe {
		goto bE
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = of
	if of != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bE:
	og = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < og {
		goto bF
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = oh
	if oh != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bF:
	oi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < oi {
		goto bG
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = oj
	if oj != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bG:
	dB = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[47])))
	ok = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[73])))
	C5 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[77])))
	C6 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[217])))
	d = Fn9199(m, 0, C4, ok, ok, C5, C6)
	a = m.M
	if d == 0 {
		y = 1
		z = 442
		goto c
	}
	C7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C8 = m.G9
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[47])))
	on = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[80])))
	if C7 != C8 {
		goto fO
	}
	C9 = m.Env.PyDict_SetItem(m, d, on, om)
	a = m.M
	oo = C9
fP:
	fD = 0
	if fD <= oo {
		goto fQ
	}
	op = 0
	Q = 460
	R = fD
	S = op
	T = d
	U = op
	goto f
fO:
	Da = m.Env.PyObject_SetItem(m, d, on, om)
	a = m.M
	oo = Da
	goto fP
fQ:
	oq = 461
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		ae = oq
		af = fD
		ag = d
		goto g
	}
	Db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Dc = m.G9
	Dd = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[218])))
	if Db != Dc {
		goto fR
	}
	De = m.Env.PyDict_SetItem(m, d, or, bw)
	a = m.M
	os = De
fS:
	ot = 0
	if os < ot {
		fP = oq
		fQ = bw
		fR = d
		fS = ot
		goto y
	}
	ou = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ou {
		goto bH
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ov
	if ov != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bH:
	Dg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Dh = m.G9
	Di = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(Di)+uint32(_consts[219])))
	if Dg != Dh {
		goto fT
	}
	Dj = m.G12
	Dk = m.Env.PyDict_SetItem(m, d, ow, Dj)
	a = m.M
	ox = Dk
fU:
	dC = 0
	if dC <= ox {
		goto fV
	}
	b2 = 462
	b3 = dC
	goto j
fR:
	Df = m.Env.PyObject_SetItem(m, d, or, bw)
	a = m.M
	os = Df
	goto fS
fT:
	Dl = m.G12
	Dm = m.Env.PyObject_SetItem(m, d, ow, Dl)
	a = m.M
	ox = Dm
	goto fU
fV:
	dD = 463
	Dn = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[68])))
	bc = Fn9195(m, Do)
	a = m.M
	if bc == 0 {
		b2 = dD
		b3 = dC
		goto j
	}
	Dp = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[220])))
	Dq = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	oz = *(*int32)(unsafe.Add(a, uint32(Dq)+72))
	if oz == 0 {
		goto fW
	}
	Dr = m.T0[oz].(func(*base.Module, int32, int32) int32)(m, bc, oy)
	a = m.M
	bX = Dr
fX:
	if bX == 0 {
		qx = dD
		qy = bc
		qz = dC
		qA = d
		goto O
	}
	oA = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < oA {
		goto bI
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = oB
	if oB != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bI:
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	oC = 0
	bx = Fn9204(m, bX, e+52, -2147483648, oC)
	a = m.M
	oD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < oD {
		goto bJ
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = oE
	if oE != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bJ:
	if bx == 0 {
		ae = dD
		af = oC
		ag = d
		goto g
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Du = m.G9
	Dv = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[221])))
	if Dt != Du {
		goto fY
	}
	Dw = m.Env.PyDict_SetItem(m, d, oF, bx)
	a = m.M
	oG = Dw
fZ:
	oH = 0
	if oG < oH {
		ab = dD
		ac = bx
		ad = oH
		goto h
	}
	oI = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < oI {
		goto bK
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = oJ
	if oJ != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bK:
	Dy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Dz = m.G9
	DA = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[222])))
	if Dy != Dz {
		goto f0
	}
	DB = m.G12
	DC = m.Env.PyDict_SetItem(m, d, oK, DB)
	a = m.M
	oL = DC
f1:
	oM = 0
	if oM <= oL {
		goto f2
	}
	oN = 0
	Q = 464
	R = oM
	S = oN
	T = d
	U = oN
	goto f
fW:
	Ds = m.Env.PyObject_GetAttr(m, bc, oy)
	a = m.M
	bX = Ds
	goto fX
fY:
	Dx = m.Env.PyObject_SetItem(m, d, oF, bx)
	a = m.M
	oG = Dx
	goto fZ
f0:
	DD = m.G12
	DE = m.Env.PyObject_SetItem(m, d, oK, DD)
	a = m.M
	oL = DE
	goto f1
f2:
	DF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	DG = m.G9
	DH = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[223])))
	if DF != DG {
		goto f3
	}
	DI = m.G12
	DJ = m.Env.PyDict_SetItem(m, d, oO, DI)
	a = m.M
	oP = DJ
f4:
	oQ = 0
	if oQ <= oP {
		goto f5
	}
	oR = 0
	Q = 465
	R = oQ
	S = oR
	T = d
	U = oR
	goto f
f3:
	DK = m.G12
	DL = m.Env.PyObject_SetItem(m, d, oO, DK)
	a = m.M
	oP = DL
	goto f4
f5:
	dE = 0
	fE = 467
	dF = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[47])))
	DN = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[224])))
	DO = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[225])))
	DP = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[77])))
	aa = Fn9199(m, dE, DM, DN, DO, DP, dE)
	a = m.M
	if aa == dE {
		ae = fE
		af = dE
		ag = d
		goto g
	}
	DQ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	DR = m.G9
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[226])))
	oU = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[80])))
	if DQ != DR {
		goto f6
	}
	DS = m.Env.PyDict_SetItem(m, aa, oU, oT)
	a = m.M
	oV = DS
f7:
	fF = 0
	if fF <= oV {
		goto f8
	}
	dQ = 468
	dR = aa
	dS = fF
	dT = d
	goto s
f6:
	DT = m.Env.PyObject_SetItem(m, aa, oU, oT)
	a = m.M
	oV = DT
	goto f7
f8:
	oW = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[47])))
	DV = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[224])))
	DW = m.G8
	bd = Fn9202(m, DW, DV, DU, aa)
	a = m.M
	if bd == 0 {
		dQ = fE
		dR = aa
		dS = fF
		dT = d
		goto s
	}
	DX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	DY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	DZ = m.G9
	D0 = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[224])))
	if DY != DZ {
		goto f9
	}
	D1 = m.Env.PyDict_SetItem(m, d, oX, bd)
	a = m.M
	oY = D1
ga:
	oZ = 0
	if oY < oZ {
		qH = fE
		qI = aa
		qJ = d
		qK = oZ
		qL = bd
		goto M
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < o0 {
		goto bL
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = o1
	if o1 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bL:
	o2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < o2 {
		goto bM
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = o3
	if o3 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bM:
	dG = 0
	o4 = 470
	c4 = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[227])))
	D4 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[77])))
	D5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[44])))
	D6 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[228])))
	be = Fn9200(m, c4+732864, dG, D3, dG, D4, D5, D6)
	a = m.M
	if be == dG {
		ae = o4
		af = dG
		ag = d
		goto g
	}
	D7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	D8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D9 = m.G9
	Ea = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[101])))
	if D8 != D9 {
		goto gb
	}
	Eb = m.Env.PyDict_SetItem(m, d, o5, be)
	a = m.M
	o6 = Eb
gc:
	o7 = 0
	if o6 < o7 {
		ab = o4
		ac = be
		ad = o7
		goto h
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < o8 {
		goto bN
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = o9
	if o9 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bN:
	dH = 0
	pa = 487
	c5 = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[229])))
	Ee = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[77])))
	Ef = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[44])))
	Eg = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[230])))
	ar = Fn9200(m, c5+732880, dH, Ed, dH, Ee, Ef, Eg)
	a = m.M
	if ar == dH {
		ae = pa
		af = dH
		ag = d
		goto g
	}
	Eh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	Ei = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(ar)+64)) = fG
	pb = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < pb {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = pb + 1
gd:
	Ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ek = m.G9
	El = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[88])))
	if Ej != Ek {
		goto ge
	}
	Em = m.Env.PyDict_SetItem(m, d, pc, ar)
	a = m.M
	pd = Em
gf:
	pe = 0
	if pd < pe {
		ab = pa
		ac = ar
		ad = pe
		goto h
	}
	pf = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < pf {
		goto bO
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = pg
	if pg != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bO:
	dI = 0
	ph = 494
	c6 = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[231])))
	Ep = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[77])))
	Eq = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[44])))
	Er = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[232])))
	bf = Fn9200(m, c6+732896, dI, Eo, dI, Ep, Eq, Er)
	a = m.M
	if bf == dI {
		ae = ph
		af = dI
		ag = d
		goto g
	}
	Es = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	Et = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Eu = m.G9
	Ev = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(Ev)+uint32(_consts[233])))
	if Et != Eu {
		goto gg
	}
	Ew = m.Env.PyDict_SetItem(m, d, pi, bf)
	a = m.M
	pj = Ew
gh:
	pk = 0
	if pj < pk {
		ab = ph
		ac = bf
		ad = pk
		goto h
	}
	pl = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < pl {
		goto bP
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = pm
	if pm != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bP:
	dJ = 0
	pn = 502
	c7 = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[234])))
	Ez = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[77])))
	EA = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[44])))
	EB = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[235])))
	bg = Fn9200(m, c7+732912, dJ, Ey, dJ, Ez, EA, EB)
	a = m.M
	if bg == dJ {
		ae = pn
		af = dJ
		ag = d
		goto g
	}
	EC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	ED = *(*int32)(unsafe.Add(a, uint32(d)+4))
	EE = m.G9
	EF = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[236])))
	if ED != EE {
		goto gi
	}
	EG = m.Env.PyDict_SetItem(m, d, po, bg)
	a = m.M
	pp = EG
gj:
	pq = 0
	if pp < pq {
		ab = pn
		ac = bg
		ad = pq
		goto h
	}
	pr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < pr {
		goto bQ
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ps
	if ps != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bQ:
	dK = 0
	fH = 510
	c8 = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[237])))
	EJ = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[77])))
	EK = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[44])))
	EL = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[238])))
	bY = Fn9200(m, c8+732928, dK, EI, dK, EJ, EK, EL)
	a = m.M
	if bY == dK {
		ae = fH
		af = dK
		ag = d
		goto g
	}
	EM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bY
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fI
	EN = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[239])))
	by = Fn9204(m, EO, e+52, -2147483647, fI)
	a = m.M
	pt = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < pt {
		goto bR
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = pu
	if pu != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bR:
	if by == 0 {
		ae = fH
		af = fI
		ag = d
		goto g
	}
	EP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	EQ = m.G9
	ER = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[240])))
	if EP != EQ {
		goto gk
	}
	ES = m.Env.PyDict_SetItem(m, d, pv, by)
	a = m.M
	pw = ES
gl:
	px = 0
	if pw < px {
		ab = fH
		ac = by
		ad = px
		goto h
	}
	py = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < py {
		goto bS
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pz
	if pz != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bS:
	dL = 0
	fJ = 515
	c9 = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[241])))
	EV = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[77])))
	EW = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[44])))
	EX = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[242])))
	bZ = Fn9200(m, c9+732944, dL, EU, dL, EV, EW, EX)
	a = m.M
	if bZ == dL {
		ae = fJ
		af = dL
		ag = d
		goto g
	}
	EY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bZ
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fK
	EZ = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[239])))
	bz = Fn9204(m, E0, e+52, -2147483647, fK)
	a = m.M
	pA = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < pA {
		goto bT
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = pB
	if pB != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bT:
	if bz == 0 {
		b2 = fJ
		b3 = fK
		goto j
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E2 = m.G9
	E3 = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[243])))
	if E1 != E2 {
		goto gm
	}
	E4 = m.Env.PyDict_SetItem(m, d, pC, bz)
	a = m.M
	pD = E4
gn:
	pE = 0
	if pD < pE {
		ab = fJ
		ac = bz
		ad = pE
		goto h
	}
	pF = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pF {
		goto bU
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = pG
	if pG != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bU:
	E6 = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[243])))
	pH = m.Env.PyObject_GetItem(m, d, E7)
	a = m.M
	if pH != 0 {
		bh = pH
		goto bV
	}
	E8 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)+uint32(_consts[243])))
	pI = Fn9195(m, E9)
	a = m.M
	if pI != 0 {
		bh = pI
		goto bV
	}
	fL = 0
	Q = 521
	R = fL
	S = fL
	T = d
	U = fL
	goto f
f9:
	D2 = m.Env.PyObject_SetItem(m, d, oX, bd)
	a = m.M
	oY = D2
	goto ga
gb:
	Ec = m.Env.PyObject_SetItem(m, d, o5, be)
	a = m.M
	o6 = Ec
	goto gc
ge:
	En = m.Env.PyObject_SetItem(m, d, pc, ar)
	a = m.M
	pd = En
	goto gf
gg:
	Ex = m.Env.PyObject_SetItem(m, d, pi, bf)
	a = m.M
	pj = Ex
	goto gh
gi:
	EH = m.Env.PyObject_SetItem(m, d, po, bg)
	a = m.M
	pp = EH
	goto gj
gk:
	ET = m.Env.PyObject_SetItem(m, d, pv, by)
	a = m.M
	pw = ET
	goto gl
gm:
	E5 = m.Env.PyObject_SetItem(m, d, pC, bz)
	a = m.M
	pD = E5
	goto gn
bV:
	Fa = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[244])))
	Fb = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	pK = *(*int32)(unsafe.Add(a, uint32(Fb)+72))
	if pK == 0 {
		goto gp
	}
	Fc = m.T0[pK].(func(*base.Module, int32, int32) int32)(m, bh, pJ)
	a = m.M
	bA = Fc
gq:
	dM = 521
	if bA != 0 {
		goto gr
	}
	fT = dM
	fU = 0
	fV = d
	fW = bh
	goto x
gp:
	Fd = m.Env.PyObject_GetAttr(m, bh, pJ)
	a = m.M
	bA = Fd
	goto gq
gr:
	pL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < pL {
		goto bW
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = pM
	if pM != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bW:
	fM = 0
	da = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[241])))
	Ff = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[77])))
	Fg = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[44])))
	Fh = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[245])))
	b0 = Fn9200(m, da+732960, fM, Fe, fM, Ff, Fg, Fh)
	a = m.M
	if b0 == 0 {
		Q = dM
		R = bA
		S = fM
		T = d
		U = 0
		goto f
	}
	Fi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = b0
	pN = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = pN
	bB = Fn9204(m, bA, e+52, -2147483647, pN)
	a = m.M
	pO = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < pO {
		goto bX
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = pP
	if pP != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bX:
	pQ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < pQ {
		goto bY
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = pR
	if pR != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bY:
	if bB == 0 {
		fX = dM
		fY = d
		goto w
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fk = m.G9
	Fl = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[243])))
	if Fj != Fk {
		goto gs
	}
	Fm = m.Env.PyDict_SetItem(m, d, pS, bB)
	a = m.M
	pT = Fm
gt:
	pU = 0
	if pT < pU {
		ab = dM
		ac = bB
		ad = pU
		goto h
	}
	pV = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < pV {
		goto bZ
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = pW
	if pW != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bZ:
	dN = 0
	pX = 527
	db = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[246])))
	Fp = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[77])))
	Fq = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[44])))
	Fr = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[247])))
	bi = Fn9200(m, db+732976, dN, Fo, dN, Fp, Fq, Fr)
	a = m.M
	if bi == dN {
		b2 = pX
		b3 = dN
		goto j
	}
	Fs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	Ft = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fu = m.G9
	Fv = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(Fv)+uint32(_consts[116])))
	if Ft != Fu {
		goto gu
	}
	Fw = m.Env.PyDict_SetItem(m, d, pY, bi)
	a = m.M
	pZ = Fw
gv:
	p0 = 0
	if pZ < p0 {
		ab = pX
		ac = bi
		ad = p0
		goto h
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < p1 {
		goto b0
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = p2
	if p2 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
b0:
	dO = 0
	fN = 536
	dc = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[248])))
	Fz = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[77])))
	FA = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[44])))
	FB = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[249])))
	bC = Fn9200(m, dc+732992, 2, Fy, dO, Fz, FA, FB)
	a = m.M
	if bC == dO {
		b2 = fN
		b3 = dO
		goto j
	}
	FC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	bD = Fn9205(m, bC)
	a = m.M
	if bD == 0 {
		qD = fN
		qE = bC
		qF = dO
		qG = d
		goto N
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < p3 {
		goto b1
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = p4
	if p4 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
b1:
	FD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	FE = m.G9
	FF = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[250])))
	if FD != FE {
		goto gw
	}
	FG = m.Env.PyDict_SetItem(m, d, p5, bD)
	a = m.M
	p6 = FG
gx:
	p7 = 0
	if p7 <= p6 {
		goto gy
	}
	fT = fN
	fU = bD
	fV = d
	fW = p7
	goto x
gs:
	Fn = m.Env.PyObject_SetItem(m, d, pS, bB)
	a = m.M
	pT = Fn
	goto gt
gu:
	Fx = m.Env.PyObject_SetItem(m, d, pY, bi)
	a = m.M
	pZ = Fx
	goto gv
gw:
	FH = m.Env.PyObject_SetItem(m, d, p5, bD)
	a = m.M
	p6 = FH
	goto gx
gy:
	p8 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < p8 {
		goto b2
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = p9
	if p9 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
b2:
	dP = 0
	fO = 543
	dd = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[251])))
	FJ = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[77])))
	FK = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[44])))
	FL = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[252])))
	bE = Fn9200(m, dd+733008, 2, FI, dP, FJ, FK, FL)
	a = m.M
	if bE == dP {
		b2 = fO
		b3 = dP
		goto j
	}
	FM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	bF = Fn9205(m, bE)
	a = m.M
	if bF == 0 {
		Q = fO
		R = bE
		S = dP
		T = d
		U = 0
		goto f
	}
	qa = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < qa {
		goto b3
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = qb
	if qb != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
b3:
	FN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	FO = m.G9
	FP = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[253])))
	if FN != FO {
		goto gz
	}
	FQ = m.Env.PyDict_SetItem(m, d, qc, bF)
	a = m.M
	qd = FQ
gA:
	qe = 0
	if qd < qe {
		ab = fO
		ac = bF
		ad = qe
		goto h
	}
	qf = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < qf {
		goto b4
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = qg
	if qg != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
b4:
	qh = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[47])))
	FT = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[73])))
	qi = 442
	FU = m.G8
	bG = Fn9202(m, FU, FT, FS, d)
	a = m.M
	if bG == 0 {
		fX = qi
		fY = d
		goto w
	}
	FV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	qj = 0
	qk = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[44])))
	FX = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[73])))
	FY = m.Env.PyDict_SetItem(m, FW, FX, bG)
	a = m.M
	if FY < qj {
		ab = qi
		ac = bG
		ad = qj
		goto h
	}
	ql = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ql {
		goto b5
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = qm
	if qm != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
b5:
	qn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < qn {
		goto b6
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = qo
	if qo != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b6:
	b1 = m.Env.PyDict_New(m)
	a = m.M
	if b1 == 0 {
		goto e
	}
	qp = 0
	qq = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[44])))
	F0 = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[254])))
	F1 = m.Env.PyDict_SetItem(m, FZ, F0, b1)
	a = m.M
	if qp <= F1 {
		goto gB
	}
	qr = 0
	Q = 1
	R = qp
	S = qr
	T = b1
	U = qr
	goto f
gz:
	FR = m.Env.PyObject_SetItem(m, d, qc, bF)
	a = m.M
	qd = FR
	goto gA
gB:
	qs = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < qs {
		goto i
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = qt
	if qt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	goto i
cb:
	F9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if F9 != 0 {
		goto i
	}
	Ga = m.G1
	Gb = m.G3
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)))
	m.Env.PyErr_SetString(m, Gc, Ga+40328)
	a = m.M
	goto i
cd:
	q9 = 0
	goto ce
}
