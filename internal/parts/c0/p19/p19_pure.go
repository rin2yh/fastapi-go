//go:build !arm64 && !amd64

package p19

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p18"
	"unsafe"
)

func Fn1676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, b, e, H, d, I, J, K, f, h, i, s, t, j, k, u int32
	var l, L, n, v, N, w, o, x, p, q, y, z, r, A, O, c int32
	var g, P, Q, B, R, S, T, U, V, C, D, E, F int32
	if l1 != 0 {
		goto f
	}
	G = m.G63
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	if b != 0 {
		goto g
	}
	m.Env.PyErr_SetNone(m, e)
	a = m.M
b:
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(R)
c:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+70)) = uint8(E)
	F = E
h:
	return F
f:
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	if T != U {
		F = l1
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1657(m, V, 0, l2)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	goto c
g:
	H = m.G29
	if b == e {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	if b == d {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if -1 < J {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if K&64 == 0 {
		goto e
	}
	if e == 0 {
		goto i
	}
	f = 1
	if b == e {
		c = f
		goto a
	}
	if b == d {
		c = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if h != 0 {
		goto j
	}
	i = b
k:
	if i == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if s != e {
		i = s
		goto k
	}
	c = f
a:
	g = c
d:
	B = g
m:
	if B == 0 {
		goto c
	}
	goto b
e:
	P = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	if P != 0 {
		goto b
	}
	Q = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	B = Q
	goto m
i:
	w = 1
	if b == d {
		c = w
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o == 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= x {
		goto o
	}
	g = 0
	goto d
l:
	L = m.G14
	if e == L {
		c = f
		goto a
	}
	n = b
p:
	if n == 0 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if v != d {
		n = v
		goto p
	}
	c = f
	goto a
j:
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if !(1 <= t) {
		g = 0
		goto d
	}
	j = h + 16
	k = t + -1
r:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	l = base.B2i32(u == e) | base.B2i32(u == d)
	if l != 0 {
		c = l
		goto a
	}
	if k != 0 {
		j = j + 4
		k = k + -1
		goto r
	}
	c = l
	goto a
q:
	N = m.G14
	g = base.B2i32(d == N)
	goto d
n:
	r = b
s:
	if r == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)+128))
	if A != d {
		r = A
		goto s
	}
	c = w
	goto a
o:
	p = o + 16
	q = x + -1
u:
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	z = base.B2i32(y == d)
	if y == d {
		c = z
		goto a
	}
	if q != 0 {
		p = p + 4
		q = q + -1
		goto u
	}
	c = z
	goto a
t:
	O = m.G14
	c = base.B2i32(d == O)
	goto a
}
func Fn6744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, ur, b, c, us, ut, d7, ik, uu, uv, uw, ux, il, d8, uy, im int32
	var uz, uA, S, uB, in, io, uC, uD, uE, ip, uF, iq, ir, d9, is, it int32
	var iu, ea, eb, ec, ed, iv, uG, uH, ee, ef, iw, uI, eg, ix, iy, ci int32
	var iz, iA, iB, uJ, iC, eh, uK, iD, uL, uM, ac, uN, cj, ei, ck, iE int32
	var uO, iF, uP, uQ, iG, uR, uS, uT, uU, iH, iI, iJ, iK, ej, iL, iM int32
	var cl, iN, iO, iP, iQ, iR, uV, cm, iS, iT, ek, uW, iU, el, uX, iV int32
	var uY, uZ, F, em, en, iW, u0, u1, br, eo, iX, iY, iZ, u2, u3, u4 int32
	var u5, u6, u7, u8, u9, i0, i1, va, a4, i2, i3, i4, vb, i5, bs, ep int32
	var vc, i6, vd, ve, i7, cn, i8, i9, eq, ja, vf, jb, er, jc, vg, jd int32
	var vh, vi, je, vj, es, vk, bt, jf, jg, vl, vm, vn, jh, et, ji, eu int32
	var bu, ev, vo, a5, a6, vp, ew, vq, jj, vr, ex, vs, vt, vu, vv, vw int32
	var vx, vy, vz, bv, vA, jk, jl, vB, vC, vD, jm, vE, jn, T, ey, vF int32
	var jo, co, ez, vG, vH, vI, jp, jq, vJ, vK, jr, cp, js, jt, eA, ju int32
	var jv, jw, jx, vL, a7, eB, jy, jz, jA, eC, jB, jC, cq, vM, jD, jE int32
	var jF, eD, vN, jG, jH, vO, jI, eE, vP, jJ, vQ, vR, ad, jK, vS, vT int32
	var vU, vV, cr, jL, vW, jM, cs, jN, jO, jP, ct, eF, jQ, vX, jR, jS int32
	var a8, vY, vZ, jT, jU, jV, jW, aB, jX, v0, bw, v1, v2, v3, v4, v5 int32
	var am, jY, jZ, v6, v7, j0, bx, j1, j2, j3, j4, j5, eG, by, eH, j6 int32
	var j7, eI, v8, j8, j9, ka, eJ, v9, kb, kc, kd, wa, wb, wc, wd, ke int32
	var eK, a9, aC, we, cu, wf, aD, wg, wh, kf, kg, kh, eL, ki, kj, eM int32
	var wi, kk, kl, km, kn, eN, ko, kp, cv, wj, wk, kq, eO, kr, ks, eP int32
	var wl, kt, ku, ae, wm, eQ, aE, wn, kv, eR, kw, eS, kx, wo, aF, aG int32
	var aH, ky, kz, wp, eT, wq, bz, kA, kB, wr, ws, wt, kC, eU, kD, an int32
	var wu, kE, wv, kF, ww, wx, eV, kG, kH, eW, wy, wz, eX, eY, kI, kJ int32
	var eZ, e0, e1, kK, kL, cw, cx, kM, wA, wB, wC, cy, kN, kO, kP, e2 int32
	var kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, cz, wD, bA, wE, wF int32
	var wG, wH, wI, e3, k1, k2, wJ, ao, wK, wL, e4, bB, k3, k4, e5, e6 int32
	var k5, k6, aI, cA, cB, k7, wM, e7, wN, k8, k9, wO, la, wP, wQ, bC int32
	var e8, wR, lb, wS, lc, wT, wU, af, e9, ld, le, lf, wV, wW, bD, bE int32
	var lg, lh, fa, fb, li, lj, aJ, bF, cC, cD, wX, lk, ll, lm, wY, bG int32
	var ln, lo, cE, wZ, w0, w1, w2, fc, aK, w3, lp, fd, lq, fe, lr, w4 int32
	var aL, aM, aN, ff, cF, ls, lt, lu, lv, w5, w6, w7, w8, bH, w9, aO int32
	var xa, xb, xc, xd, xe, xf, lw, lx, ly, lz, lA, lB, lC, fg, fh, xg int32
	var ap, xh, xi, bI, bJ, lD, lE, fi, fj, lF, lG, aP, bK, cG, cH, ag int32
	var lH, lI, lJ, xj, xk, xl, xm, lK, lL, cI, xn, xo, xp, xq, fk, aQ int32
	var xr, lM, fl, lN, fm, lO, xs, cJ, cK, cL, fn, cM, lP, lQ, lR, lS int32
	var xt, xu, xv, xw, G, aR, lT, xx, xy, lU, lV, fo, lW, xz, fp, fq int32
	var lX, xA, lY, cN, lZ, l3, bL, xB, xC, xD, xE, l4, fr, l5, l6, xF int32
	var xG, xH, fs, l7, ft, l8, bM, l9, fu, fv, ma, mb, fw, O, fx, mc int32
	var md, me, xI, cO, mf, xJ, mg, xK, xL, bN, xM, xN, mh, mi, cP, xO int32
	var xP, fy, fz, fA, mj, mk, ml, xQ, xR, xS, xT, xU, fB, ba, bb, xV int32
	var bO, xW, xX, xY, xZ, x0, x1, fC, x2, mm, x3, x4, mn, bP, x5, mo int32
	var fD, x6, mp, x7, x8, U, x9, ya, yb, yc, mq, mr, ms, mt, mu, yd int32
	var ye, aq, mv, fE, yf, yg, fF, bQ, mw, mx, fG, fH, fI, my, mz, bc int32
	var cQ, cR, yh, aS, mA, yi, mB, mC, mD, mE, mF, fJ, mG, mH, cS, mI int32
	var mJ, yj, yk, yl, ym, cT, yn, yo, fK, mK, fL, mL, yp, yq, fM, mM int32
	var fN, mN, yr, ys, fO, mO, fP, mP, yt, yu, fQ, mQ, fR, yv, yw, yx int32
	var fS, mR, mS, cU, yy, yz, yA, mT, yB, yC, yD, fT, yE, yF, bR, fU int32
	var yG, yH, fV, bS, mU, mV, fW, fX, fY, mW, mX, bT, cV, cW, mY, cX int32
	var yI, mZ, m0, fZ, m1, cY, yJ, m2, f0, m3, m4, m5, yK, m6, f1, yL int32
	var m7, yM, yN, cZ, f2, f3, yO, yP, m8, f4, m9, na, nb, yQ, nc, nd int32
	var f5, yR, ne, yS, yT, nf, c0, f6, ng, nh, ni, yU, yV, nj, c1, yW int32
	var yX, nk, f7, yY, nl, f8, yZ, nm, y0, y1, V, y2, y3, y4, y5, nn int32
	var no, y6, np, f9, y7, nq, y8, y9, c2, ga, gb, za, zb, nr, gc, ns int32
	var nt, nu, zc, nv, nw, gd, zd, nx, ze, zf, ny, c3, ge, nz, nA, nB int32
	var c4, nC, zg, nD, zh, zi, zj, nE, zk, zl, c5, nF, nG, nH, zm, nI int32
	var gf, zn, nJ, zo, zp, ah, nK, zq, zr, zs, zt, c6, nL, zu, nM, c7 int32
	var nN, nO, nP, nQ, zv, zw, bU, gg, zx, zy, gh, gi, nR, nS, gj, gk int32
	var gl, nT, nU, c8, c9, gm, zz, da, zA, zB, nV, nW, nX, nY, nZ, gn int32
	var n0, n1, n2, n3, gp, n4, n5, n6, n7, zC, gq, zD, db, n8, n9, zE int32
	var zF, zG, oa, ob, oc, zH, gr, zI, dc, od, oe, zJ, zK, zL, of, og int32
	var gs, zM, zN, gt, gu, oh, oi, gv, gw, gx, oj, ok, dd, de, zO, zP int32
	var zQ, zR, zS, df, ol, om, gy, on, oo, gz, op, oq, or, os, dg, ot int32
	var ou, ov, ow, ox, zT, zU, ar, oy, gA, zV, zW, bd, gB, oz, oA, gC int32
	var gD, gE, oB, oC, bV, dh, di, zX, bW, oD, zY, oE, zZ, z0, oF, oG int32
	var gF, oH, oI, oJ, gG, oK, oL, z1, oM, oN, oO, oP, oQ, z2, gH, z3 int32
	var oR, oS, gI, z4, oT, oU, gJ, z5, oV, oW, gK, gL, oX, gM, oY, z6 int32
	var z7, oZ, gN, gO, o0, z8, z9, o1, gP, gQ, o2, Aa, Ab, o3, gR, dj int32
	var Ac, Ad, Ae, gS, o4, o5, Af, o6, Ag, Ah, be, o7, Ai, Aj, Ak, bX int32
	var Al, Am, gT, gU, o8, o9, gV, gW, gX, pa, pb, dk, dl, pc, An, Ao int32
	var Ap, Aq, gY, pd, pe, pf, pg, ph, gZ, pi, pj, g0, Ar, g1, g2, dm int32
	var pk, i, As, g3, aT, At, pl, g4, pm, g5, pn, Au, j, k, l, g6 int32
	var dn, po, pp, pq, pr, Av, Aw, Ax, Ay, bY, ps, pt, g7, pu, pv, g8 int32
	var pw, Az, px, g9, py, pz, pA, AA, ha, AB, bZ, pB, pC, AC, AD, AE int32
	var hb, bf, hc, hd, pD, pE, pF, do, pG, pH, he, pI, pJ, b0, AF, dp int32
	var AG, pK, AH, AI, W, pL, pM, AJ, AK, b1, hf, pN, pO, pP, AL, AM int32
	var AN, AO, AP, AQ, AR, AS, pQ, pR, AT, bg, AU, pS, AV, AW, X, pT int32
	var AX, AY, b2, hg, pU, pV, pW, AZ, A0, A1, A2, A3, A4, A5, A6, pX int32
	var pY, A7, bh, hh, pZ, p0, p1, A8, p2, p3, hi, A9, p4, Ba, Bb, p5 int32
	var hj, p6, p7, dq, p8, Bc, p9, Bd, Be, Bf, qa, qb, dr, qc, qd, Bg int32
	var b3, qe, qf, hk, qg, Bh, hl, Bi, ds, qh, qi, Bj, Bk, Bl, qj, qk int32
	var Bm, hm, Bn, dt, ql, qm, Bo, Bp, Bq, qn, hn, Br, Bs, ho, hp, qo int32
	var qp, hq, hr, hs, qq, qr, du, dv, Bt, Bu, Bv, Bw, Bx, dw, qs, qt int32
	var ht, qu, qv, hu, qw, qx, qy, hv, qz, qA, qB, By, qC, qD, hw, Bz int32
	var qE, BA, BB, qF, hx, qG, qH, qI, BC, qJ, hy, BD, qK, BE, BF, aU int32
	var qL, qM, qN, BG, BH, qO, hz, BI, qP, BJ, BK, hA, BL, qQ, hB, BM int32
	var qR, BN, BO, dx, qS, BP, qT, hC, qU, qV, hD, qW, qX, qY, dy, qZ int32
	var BQ, q0, BR, BS, b4, q1, BT, q2, BU, BV, BW, BX, hE, q3, q4, dz int32
	var q5, q6, q7, BY, q8, hF, BZ, q9, B0, B1, dA, hG, B2, B3, ra, hH int32
	var rb, rc, rd, B4, re, rf, hI, B5, rg, B6, B7, rh, hJ, ri, rj, rk int32
	var rl, rm, b5, rn, B8, ro, hK, B9, rp, Ca, Cb, hL, rq, Cc, hM, Cd int32
	var Ce, rr, rs, hN, rt, ru, hO, rv, rw, Cf, rx, hP, ry, rz, Cg, hQ int32
	var H, I, J, K, rA, Ch, rB, hR, Ci, rC, Cj, Ck, aV, aW, rD, rE int32
	var Cl, rF, rG, Cm, hS, Cn, b6, rH, rI, Co, Cp, Cq, hT, aX, Cr, Cs int32
	var hU, hV, rJ, rK, hW, hX, rL, rM, dB, dC, rN, Ct, Cu, Cv, dD, rO int32
	var rP, hY, rQ, rR, rS, Cw, Cx, rT, hZ, Cy, rU, Cz, CA, s, t, rV int32
	var CB, dE, CC, CD, CE, rW, CF, rX, rY, CG, CH, CI, CJ, rZ, r0, CK int32
	var r1, r2, CL, r3, CM, r4, CN, r5, CO, CP, CQ, CR, CS, CT, CU, CV int32
	var CW, CX, h0, CY, r6, CZ, r7, r8, r9, C0, sa, sb, C1, sc, C2, sd int32
	var se, C3, C4, sf, C5, sg, sh, b7, bi, C6, C7, si, sj, C8, sk, C9 int32
	var sl, Da, sm, Db, Dc, Dd, De, Df, Dg, Dh, Di, Dj, Dk, Dl, Y, Dm int32
	var sn, Dn, Do, b8, h1, so, sp, h2, sq, sr, ss, Dp, h3, h4, st, su int32
	var h5, h6, sv, Dq, Dr, dF, sw, Ds, sx, Dt, Du, h7, sy, Dv, Dw, h8 int32
	var sz, Dx, Dy, Dz, h9, ia, sA, sB, dG, aY, aZ, a0, a1, sC, sD, sE int32
	var sF, sG, sH, sI, n, o, p, q, r, dH, sJ, sK, C, D, v, E int32
	var P, sL, dI, sM, sN, sO, dJ, sP, sQ, sR, dK, sS, sT, sU, dL, sV int32
	var sW, sX, sY, DA, DB, DC, dM, DD, sZ, DE, DF, DG, s0, DH, DI, DJ int32
	var DK, a2, s1, s2, ib, s3, s4, s5, s6, s7, s8, DL, s9, DM, ta, DN int32
	var DO, Z, b9, as, bj, at, DP, DQ, DR, DS, DT, ic, tb, tc, DU, DV int32
	var DW, DX, id, bk, ai, aj, td, dN, te, tf, tg, th, ca, dO, ti, tj int32
	var dP, tk, tl, tm, dQ, tn, to, tp, dR, tq, tr, ts, tt, dS, tu, tv int32
	var tw, tx, ty, tz, tA, tB, L, aa, N, ak, Q, DY, tC, DZ, tD, D0 int32
	var D1, D2, tE, D3, D4, D5, D6, a3, tF, tG, ie, tH, tI, tJ, tK, tL int32
	var D7, dT, tM, tN, cb, cc, cd, bl, ce, tO, tP, au, dU, R, cf, dV int32
	var tQ, D8, D9, Ea, dW, tR, Eb, tS, tT, tU, dX, dY, bm, bn, bo, dZ int32
	var bp, d0, ig, tV, tW, tX, d, e, f, g, h, tY, w, x, y, u int32
	var z, A, B, d1, tZ, t0, bq, cg, av, ab, aw, ch, ax, d2, t1, t2 int32
	var d3, t3, t4, d4, t5, t6, d5, t7, t8, t9, ua, ub, uc, ud, ue, Ec int32
	var uf, al, ay, az, Ed, ug, uh int32
	var Ee, Ef, Eg, Eh, Ei, Ej, ui, ih, Ek, uj, ii, El float64
	var uk, d6, Em, En, ul, um, ij, Eo, Ep, un, uo, Eq, Er, up, uq int64
	_, _, _, _, _, _, _ = vY, xE, xH, xU, CW, Dj, Ea
	aA = 0
	ur = m.G0
	b = ur - 128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	us = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch us {
	case 0:
		goto c1
	case 1:
		goto c2
	case 2:
		goto c3
	case 3:
		goto c4
	case 4:
		goto c5
	case 5:
		goto c6
	case 6:
		goto c7
	default:
		ug = b
		uh = aA
	}
c8:
	m.G0 = ug + 128
	return uh
g:
	Ed = *(*int32)(unsafe.Add(a, uint32(az)+124))
	ug = az
	uh = Ed
	goto c8
e:
	*(*int32)(unsafe.Add(a, uint32(al)+56)) = -1
	Fn6598(m, al)
	a = m.M
	az = ay
	goto g
m:
	d2 = *(*int32)(unsafe.Add(a, uint32(ab)+116))
	if d2 == 0 {
		goto H
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < t1 {
		goto H
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = t2
	if t2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
H:
	d3 = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	if d3 == 0 {
		goto I
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < t3 {
		goto I
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = t4
	if t4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
I:
	d4 = *(*int32)(unsafe.Add(a, uint32(ab)+108))
	if d4 == 0 {
		goto J
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < t5 {
		goto J
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = t6
	if t6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
J:
	d5 = *(*int32)(unsafe.Add(a, uint32(ab)+104))
	if d5 == 0 {
		goto K
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < t7 {
		goto K
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = t8
	if t8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
K:
	if av == 0 {
		goto L
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < t9 {
		goto L
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ua
	if ua != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	if ax == 0 {
		goto M
	}
	ub = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ub {
		goto M
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = uc
	if uc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
M:
	if aw == 0 {
		goto N
	}
	ud = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ud {
		goto N
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ue
	if ue != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	Ec = *(*int32)(unsafe.Add(a, uint32(cg)+88))
	if Ec == 0 {
		al = bq
		ay = ab
		goto e
	}
	uf = m.G1
	Fn6734(m)
	a = m.M
	Fn6585(m, uf+111626, ch, uf+1532)
	a = m.M
	al = bq
	ay = ab
	goto e
c:
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+120))
	if d1 == 0 {
		bq = w
		cg = x
		av = y
		ab = u
		aw = z
		ch = A
		ax = B
		goto m
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < tZ {
		bq = w
		cg = x
		av = y
		ab = u
		aw = z
		ch = A
		ax = B
		goto m
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = t0
	if t0 != 0 {
		bq = w
		cg = x
		av = y
		ab = u
		aw = z
		ch = A
		ax = B
		goto m
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
	bq = w
	cg = x
	av = y
	ab = u
	aw = z
	ch = A
	ax = B
	goto m
a:
	tY = 0
	w = d
	x = e
	y = tY
	u = f
	z = g
	A = h
	B = tY
	goto c
aQ:
	tX = 0
	bq = l0
	cg = l1
	av = tV
	ab = b
	aw = tX
	ch = tW
	ax = tX
	goto m
O:
	tV = 0
	tW = ig
	goto aQ
w:
	d = l0
	e = l1
	f = b
	g = 0
	h = d0
	goto a
i:
	Fn6749(m, l1, aG, aF, aH)
	a = m.M
	d = l0
	e = l1
	f = b
	g = bA
	h = bp
	goto a
x:
	Fn6749(m, l1, aM, aL, aN)
	a = m.M
	d = l0
	e = l1
	f = b
	g = aO
	h = dZ
	goto a
j:
	Fn6749(m, l1, cK, cJ, cL)
	a = m.M
	w = l0
	x = l1
	y = 0
	u = b
	z = bm
	A = bn
	B = bo
	goto c
y:
	bm = dX
	bn = dY
	bo = 0
	goto j
z:
	dV = *(*int32)(unsafe.Add(a, uint32(cf)+48))
	if dV != 0 {
		goto c9
	}
	tQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(R))) = tQ + 69787
	D8 = m.G27
	D9 = *(*int32)(unsafe.Add(a, uint32(D8)))
	Ea = m.Env.PyErr_Format(m, D9, tQ+11168, R)
	a = m.M
	d = au
	e = dU
	f = R
	g = 0
	h = 216
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(bl)+116)) = 0
	tO = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < tO {
		au = cb
		dU = cc
		R = bl
		cf = ce
		goto z
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = tP
	if tP != 0 {
		au = cb
		dU = cc
		R = bl
		cf = ce
		goto z
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	au = cb
	dU = cc
	R = bl
	cf = ce
	goto z
h:
	if Q == 0 {
		au = L
		dU = aa
		R = N
		cf = ak
		goto z
	}
	DY = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[1])))
	DZ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	tD = *(*int32)(unsafe.Add(a, uint32(DZ)+64))
	if tD != 0 {
		goto da
	}
	D0 = m.Env.PyObject_Call(m, Q, tC, int32(0))
	a = m.M
	a3 = D0
aR:
	tF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < tF {
		goto aS
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = tG
	if tG != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aS:
	ie = 0
	tH = 196
	if a3 == ie {
		d = L
		e = aa
		f = N
		g = ie
		h = tH
		goto a
	}
	tI = Fn6733(m, L, a3, N+124)
	a = m.M
	tJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < tJ {
		goto aT
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = tK
	if tK != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aT:
	if tI == 1 {
		goto db
	}
	tL = 0
	if tI != 0 {
		w = L
		x = aa
		y = tL
		u = N
		z = ie
		A = tH
		B = tL
		goto c
	}
	D7 = *(*int32)(unsafe.Add(a, uint32(N)+124))
	*(*int32)(unsafe.Add(a, uint32(N)+124)) = 0
	cb = L
	cc = aa
	cd = D7
	bl = N
	ce = ak
	goto P
aU:
	m.Env.X_Py_Dealloc(m, tB)
	a = m.M
	L = l0
	aa = l1
	N = b
	ak = c
	Q = tA
	goto h
dc:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dP == 0 {
		goto Q
	}
	tk = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < tk {
		goto Q
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = tl
	if tl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
Q:
	tm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = tm
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dQ == tm {
		goto R
	}
	tn = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < tn {
		goto R
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = to
	if to != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
R:
	tp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = tp
	dR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dR == tp {
		goto S
	}
	tq = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < tq {
		goto S
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = tr
	if tr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
S:
	ts = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ts
	tt = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dS = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = b9
	if dS == ts {
		goto T
	}
	tu = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < tu {
		goto T
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = tv
	if tv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
T:
	if as == 0 {
		goto U
	}
	tw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < tw {
		goto U
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = tx
	if tx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
U:
	if at == 0 {
		L = l0
		aa = l1
		N = b
		ak = c
		Q = bj
		goto h
	}
	ty = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ty {
		L = l0
		aa = l1
		N = b
		ak = c
		Q = bj
		goto h
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = tz
	if tz != 0 {
		L = l0
		aa = l1
		N = b
		ak = c
		Q = bj
		goto h
	}
	tA = bj
	tB = at
	goto aU
k:
	td = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dN = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(td))) = bk
	if dN == 0 {
		goto V
	}
	te = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < te {
		goto V
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = tf
	if tf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
V:
	if ai == 0 {
		goto W
	}
	tg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < tg {
		goto W
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = th
	if th != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
W:
	ca = 0
	dO = 196
	if aj == ca {
		d = l0
		e = l1
		f = b
		g = ca
		h = dO
		goto a
	}
	ti = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ti {
		d = l0
		e = l1
		f = b
		g = ca
		h = dO
		goto a
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = tj
	if tj != 0 {
		d = l0
		e = l1
		f = b
		g = ca
		h = dO
		goto a
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = l0
	e = l1
	f = b
	g = ca
	h = dO
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	DP = m.G31
	if Z == DP {
		goto aV
	}
	DQ = m.G30
	if Z == DQ {
		goto aV
	}
	DR = m.G5
	if Z != DR {
		goto dd
	}
aV:
	DS = m.G31
	ic = base.B2i32(Z == DS)
de:
	tb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < tb {
		goto aW
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = tc
	if tc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aW:
	if ic < 0 {
		bk = b9
		ai = as
		aj = at
		goto k
	}
	if ic != 0 {
		goto dc
	}
	DU = m.Env.PyThreadState_Get(m)
	a = m.M
	DV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	DW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	DX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6615(m, DU, DV, DW, DX)
	a = m.M
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = id
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = id
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = id
	bk = b9
	ai = as
	aj = at
	goto k
d:
	sL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = sL
	dI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dI == sL {
		goto Y
	}
	sM = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < sM {
		goto Y
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = sN
	if sN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
Y:
	sO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = sO
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dJ == sO {
		goto Z
	}
	sP = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < sP {
		goto Z
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = sQ
	if sQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
Z:
	sR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = sR
	dK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dK == sR {
		goto aa
	}
	sS = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < sS {
		goto aa
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = sT
	if sT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
aa:
	sU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = sU
	dL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dL == sU {
		goto ab
	}
	sV = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < sV {
		goto ab
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = sW
	if sW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
ab:
	sX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = sX
	sY = m.G1
	Fn6585(m, sY+111381, P, sY+1532)
	a = m.M
	Fn6736(m, l1, b+104, b+112, b+116)
	a = m.M
	DA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = DA
	DB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = DB
	DC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = DC
	dM = m.Env.PyTuple_FromArray(m, b+92, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dM
	if dM == sX {
		bk = C
		ai = D
		aj = E
		goto k
	}
	DD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	sZ = *(*int32)(unsafe.Add(a, uint32(DD)+64))
	if sZ != 0 {
		goto df
	}
	DE = m.Env.PyObject_Call(m, v, dM, int32(0))
	a = m.M
	a2 = DE
aX:
	s1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < s1 {
		goto aY
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = s2
	if s2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aY:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+120))
	s3 = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < s3 {
		goto aZ
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = s4
	if s4 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
aZ:
	s5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s5
	if a2 == s5 {
		bk = C
		ai = D
		aj = E
		goto k
	}
	s6 = Fn6733(m, l0, a2, b+124)
	a = m.M
	s7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < s7 {
		goto a0
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = s8
	if s8 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a0:
	if s6 == 1 {
		goto dg
	}
	if s6 != 0 {
		bk = C
		ai = D
		aj = E
		goto k
	}
	DL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	s9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s9
	Z = DL
	b9 = C
	as = D
	bj = s9
	at = E
	goto X
b:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dH == 0 {
		C = n
		D = o
		v = p
		E = q
		P = r
		goto d
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < sJ {
		C = n
		D = o
		v = p
		E = q
		P = r
		goto d
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = sK
	if sK != 0 {
		C = n
		D = o
		v = p
		E = q
		P = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	C = n
	D = o
	v = p
	E = q
	P = r
	goto d
A:
	sC = 0
	*(*int32)(unsafe.Add(a, uint32(dG))) = sC
	if aZ == sC {
		goto ac
	}
	sD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < sD {
		goto ac
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = sE
	if sE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ac:
	if aY == 0 {
		goto ad
	}
	sF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < sF {
		goto ad
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = sG
	if sG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ad:
	if a1 == 0 {
		L = l0
		aa = l1
		N = b
		ak = c
		Q = a0
		goto h
	}
	sH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < sH {
		L = l0
		aa = l1
		N = b
		ak = c
		Q = a0
		goto h
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = sI
	if sI == 0 {
		tA = a0
		tB = a1
		goto aU
	}
	L = l0
	aa = l1
	N = b
	ak = c
	Q = a0
	goto h
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hQ
	rA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = rA
	Ch = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[2])))
	hR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Ci = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	rC = *(*int32)(unsafe.Add(a, uint32(Ci)+72))
	if rC == rA {
		goto dh
	}
	Cj = m.T0[rC].(func(*base.Module, int32, int32) int32)(m, hR, rB)
	a = m.M
	aV = Cj
di:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	aW = 207
	if aV == 0 {
		n = H
		o = I
		p = J
		q = K
		r = aW
		goto b
	}
	rD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < rD {
		goto a1
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = rE
	if rE != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Cl = m.G5
	if aV == Cl {
		goto dj
	}
	rF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rF
	rG = m.G1
	Cm = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[3])))
	hS = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[4])))
	Cn = *(*int32)(unsafe.Add(a, uint32(hS)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, Cm, hS, Cn)
	a = m.M
	if b6 == rF {
		goto dk
	}
	rH = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < rH {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = rH + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b6
	aX = b6
dm:
	Cr = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	Cs = m.G43
	if Cr == Cs {
		goto dn
	}
	dB = b + 96
	dC = -2147483648
af:
	rN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = rN
	Ct = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Ct
	Cu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Cv = Fn6577(m, Cu, dB, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Cv
	dD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dD == rN {
		goto ag
	}
	rO = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < rO {
		goto ag
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = rP
	if rP != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	hY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	rQ = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < rQ {
		goto a2
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = rR
	if rR != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
a2:
	rS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = rS
	Cw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Cw == rS {
		n = H
		o = I
		p = J
		q = K
		r = aW
		goto b
	}
	Cx = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[2])))
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Cy = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	rU = *(*int32)(unsafe.Add(a, uint32(Cy)+72))
	if rU == 0 {
		goto do
	}
	Cz = m.T0[rU].(func(*base.Module, int32, int32) int32)(m, hZ, rT)
	a = m.M
	s = Cz
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	if s == 0 {
		n = H
		o = I
		p = J
		q = K
		r = aW
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	rV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	CB = m.G35
	if rV != CB {
		goto dq
	}
	dE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	CC = m.G35
	if dE != CC {
		goto dr
	}
	Ei = *(*float64)(unsafe.Add(a, uint32(s)+8))
	Ej = *(*float64)(unsafe.Add(a, uint32(t)+8))
	CD = m.Env.PyFloat_FromDouble(m, base.F64_add(Ei, Ej))
	a = m.M
	Y = CD
f:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	if Y == 0 {
		n = H
		o = I
		p = J
		q = K
		r = aW
		goto b
	}
a3:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	so = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < so {
		goto a4
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = sp
	if sp != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	sq = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < sq {
		goto a5
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = sr
	if sr != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
a5:
	ss = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ss
	Dp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ss
	h3 = Dp
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h3
	st = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < st {
		goto a6
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = su
	if su != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	h5 = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h5
	if h5 != 0 {
		goto dt
	}
	C = H
	D = I
	v = J
	E = K
	P = 209
	goto d
a7:
	do = *(*int32)(unsafe.Add(a, uint32(b)+120))
	pG = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < pG {
		goto a8
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = pH
	if pH != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(b)+116))
	pI = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < pI {
		goto a9
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = pJ
	if pJ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	AF = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(AF)+72))
	if do != pF {
		goto du
	}
	AG = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[5])))
	if dp == 0 {
		goto dv
	}
	AH = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, b0, pK)
	a = m.M
	W = AH
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	pL = 199
	if W == 0 {
		n = j
		o = k
		p = i
		q = l
		r = pL
		goto b
	}
	pM = *(*int32)(unsafe.Add(a, uint32(W)+4))
	AJ = m.G36
	AK = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[6])))
	if pM != AJ {
		goto dx
	}
	hf = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if hf&1 == 0 {
		goto dy
	}
	pN = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < pN {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = pN + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b1
dA:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	qz = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < qz {
		goto ba
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = qA
	if qA != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
ba:
	qB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = qB
	By = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[5])))
	qD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Bz = *(*int32)(unsafe.Add(a, uint32(hw)+4))
	qE = *(*int32)(unsafe.Add(a, uint32(Bz)+76))
	if qE == qB {
		goto dB
	}
	BA = m.T0[qE].(func(*base.Module, int32, int32, int32) int32)(m, hw, qC, qD)
	a = m.M
	qF = BA
dC:
	if qF < 0 {
		n = j
		o = k
		p = i
		q = l
		r = pL
		goto b
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b)+120))
	qG = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < qG {
		goto bb
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = qH
	if qH != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
bb:
	qI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = qI
	BC = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[7])))
	hy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	BD = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	qK = *(*int32)(unsafe.Add(a, uint32(BD)+72))
	if qK == qI {
		goto dD
	}
	BE = m.T0[qK].(func(*base.Module, int32, int32) int32)(m, hy, qJ)
	a = m.M
	aU = BE
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	qL = 200
	if aU == 0 {
		C = j
		D = k
		v = i
		E = l
		P = qL
		goto d
	}
	qM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < qM {
		goto bc
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = qN
	if qN != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	BG = m.G5
	if aU == BG {
		goto bd
	}
	BH = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[8])))
	hz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	BI = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	qP = *(*int32)(unsafe.Add(a, uint32(BI)+72))
	if qP == 0 {
		goto dF
	}
	BJ = m.T0[qP].(func(*base.Module, int32, int32) int32)(m, hz, qO)
	a = m.M
	hA = BJ
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hA
	if hA == 0 {
		C = j
		D = k
		v = i
		E = l
		P = qL
		goto d
	}
	BL = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[7])))
	hB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	BM = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	qR = *(*int32)(unsafe.Add(a, uint32(BM)+72))
	if qR == 0 {
		goto dH
	}
	BN = m.T0[qR].(func(*base.Module, int32, int32) int32)(m, hB, qQ)
	a = m.M
	dx = BN
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dx
	qS = 200
	if dx == 0 {
		n = j
		o = k
		p = i
		q = l
		r = qS
		goto b
	}
	BP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	qT = Fn6752(m, BP, dx)
	a = m.M
	if qT < 0 {
		n = j
		o = k
		p = i
		q = l
		r = qS
		goto b
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	qU = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < qU {
		goto be
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = qV
	if qV != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	qW = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < qW {
		goto bf
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = qX
	if qX != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
bf:
	qY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = qY
	if qT == qY {
		goto bd
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dy
	qZ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < qZ {
		q0 = dy
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = qZ + 1
	BQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	q0 = BQ
dJ:
	BR = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = BR
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q0
	BS = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	if b4 == 0 {
		goto dK
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < q1 {
		q2 = b4
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = q1 + 1
	BT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q2 = BT
dL:
	BU = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[10])))
	BW = m.Env.PyObject_VectorcallMethod(m, BV, b+92, int32(-2147483647), q2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = BW
	BX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn6559(m, BX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q3 = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < q3 {
		goto bg
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = q4
	if q4 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dz != 0 {
		goto dM
	}
dK:
	n = j
	o = k
	p = i
	q = l
	r = 201
	goto b
ah:
	n = j
	o = k
	p = i
	q = l
	r = 198
	goto b
B:
	hc = 0
	hd = 196
	pD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < pD {
		d = l0
		e = l1
		f = b
		g = hc
		h = hd
		goto a
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = pE
	if pE != 0 {
		d = l0
		e = l1
		f = b
		g = hc
		h = hd
		goto a
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	d = l0
	e = l1
	f = b
	g = hc
	h = hd
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	As = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	g3 = As
dN:
	aT = *(*int32)(unsafe.Add(a, uint32(g3)))
	if aT == 0 {
		goto dO
	}
	At = m.G5
	if aT != At {
		goto dP
	}
dO:
	pl = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	if pl != 0 {
		g3 = pl
		goto dN
	}
	g4 = 0
	j = g4
	k = g4
	l = g4
dQ:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	po = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(po)+52))
	pq = *(*int32)(unsafe.Add(a, uint32(po)+56))
	if pq == 0 {
		goto bh
	}
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+4))
	if pr == 0 {
		goto bh
	}
	Av = m.T0[pr].(func(*base.Module, int32, int32) int32)(m, dn, g6)
	a = m.M
	bY = Av
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bY
	if bY == 0 {
		goto ah
	}
	ps = 0
	pt = Fn6716(m, bY, ps, ps)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = pt
	if pt != 0 {
		goto dR
	}
	C = j
	D = k
	v = i
	E = l
	P = 198
	goto d
bj:
	if 1073741823 < g2 {
		i = dm
		goto C
	}
	pk = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = pk
	if pk != 0 {
		i = dm
		goto C
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
	i = dm
	goto C
dS:
	o7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o7
	Ai = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Ak = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[11])))
	bX = Fn6755(m, Aj, Ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	if bX == o7 {
		bf = be
		goto B
	}
	Al = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	Am = m.G43
	if Al == Am {
		goto dT
	}
	dk = -2147483648
	dl = ae
ai:
	pc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pc
	An = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = An
	Ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Ap = Fn6577(m, Ao, dl, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Ap
	Aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6559(m, Aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pc
	gY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	pd = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < pd {
		goto bk
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = pe
	if pe != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
bk:
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = pf
	pg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if pg == pf {
		bf = be
		goto B
	}
	ph = Fn6733(m, l0, pg, b+124)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	pi = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < pi {
		goto bl
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = pj
	if pj != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if ph == 1 {
		goto dU
	}
	if ph != 0 {
		bf = be
		goto B
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	Ar = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = g0
	g2 = Ar
	dm = be
	goto bj
bm:
	d = l0
	e = l1
	f = b
	g = 0
	h = 196
	goto a
bn:
	Ag = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[12])))
	be = Fn6755(m, o6, Ah)
	a = m.M
	if be != 0 {
		goto dS
	}
	goto bm
dV:
	oP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oP
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	if 1073741823 < oQ {
		goto dW
	}
	z2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(z2))) = oQ + 1
dW:
	gH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z3
	oR = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < oR {
		goto bo
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = oS
	if oS != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
bo:
	gI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	z4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	oT = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < oT {
		goto bp
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = oU
	if oU != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
bp:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	z5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	oV = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < oV {
		goto bq
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = oW
	if oW != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
bq:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gK
	gL = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gL
	oX = 186
	if gL == gK {
		d = l0
		e = l1
		f = b
		g = gK
		h = oX
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	oY = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < oY {
		oZ = gM
		gN = gL
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = oY + 1
	z6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oZ = z6
	gN = z7
dX:
	*(*int32)(unsafe.Add(a, uint32(gN)+16)) = oZ
	gO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	o0 = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < o0 {
		o1 = gO
		gP = gN
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(gO))) = o0 + 1
	z8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o1 = z8
	gP = z9
dY:
	*(*int32)(unsafe.Add(a, uint32(gP)+20)) = o1
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o2 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < o2 {
		o3 = gQ
		gR = gP
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = o2 + 1
	Aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o3 = Aa
	gR = Ab
dZ:
	*(*int32)(unsafe.Add(a, uint32(gR)+24)) = o3
	dj = 0
	Ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Ae = m.Env.PyObject_SetItem(m, Ac, Ad, gR)
	a = m.M
	if Ae < dj {
		w = l0
		x = l1
		y = dj
		u = b
		z = dj
		A = oX
		B = dj
		goto c
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o4 = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < o4 {
		goto br
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = o5
	if o5 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	o6 = Af
	goto bn
bs:
	w = l0
	x = l1
	y = oN
	u = b
	z = oO
	A = f7
	B = 0
	goto c
bt:
	ow = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ow {
		goto bu
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ox
	if ox != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bu:
	zT = m.G31
	zU = m.G30
	if ov != 0 {
		goto d0
	}
	ar = zT
d1:
	oy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < oy {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = oy + 1
d2:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	zV = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	zW = m.G43
	if zV == zW {
		goto d3
	}
	bV = 0
	dh = -2147483648
	di = ae
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bV
	zX = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bW
	if bW == 0 {
		oM = ar
		goto d4
	}
	oD = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < oD {
		oE = bW
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = oD + 1
	zY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	oE = zY
d5:
	zZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z0 = m.Env.PyObject_Vectorcall(m, zZ, di, dh, oE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z0
	Fn6559(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	oF = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < oF {
		goto bv
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = oG
	if oG != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bv:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	oH = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < oH {
		goto bw
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = oI
	if oI != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
bw:
	oJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = oJ
	gG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oK = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < oK {
		goto bx
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = oL
	if oL != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	z1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z1 != 0 {
		goto dV
	}
	oM = oJ
d4:
	oN = oM
	oO = 0
	goto bs
by:
	oc = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[3])))
	gr = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[14])))
	zI = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	dc = m.Env.X_PyDict_GetItem_KnownHash(m, zH, gr, zI)
	a = m.M
	if dc == 0 {
		goto d6
	}
	od = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < od {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = od + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dc
d8:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	zM = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	zN = m.G43
	if zM == zN {
		goto d9
	}
	dd = b + 96
	de = -2147483646
ak:
	zO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = zO
	zP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = zP
	zQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = zQ
	zR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	zS = Fn6577(m, zR, dd, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = zS
	df = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if df == 0 {
		goto al
	}
	ol = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ol {
		goto al
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = om
	if om != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	gy = *(*int32)(unsafe.Add(a, uint32(b)+120))
	on = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < on {
		goto bz
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = oo
	if oo != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	op = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < op {
		goto bA
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = oq
	if oq != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
bA:
	or = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = or
	os = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if os != 0 {
		goto ea
	}
	d = l0
	e = l1
	f = b
	g = or
	h = 194
	goto a
eb:
	n9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n9 == 0 {
		goto bB
	}
	zE = m.G11
	zF = *(*int32)(unsafe.Add(a, uint32(zE)))
	zG = m.Env.PyErr_GivenExceptionMatches(m, n9, zF)
	a = m.M
	if zG != 0 {
		goto ec
	}
	oa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oa
	d = l0
	e = l1
	f = b
	g = oa
	h = 194
	goto a
ed:
	Fn6608(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	az = b
	goto g
am:
	n6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n6
	n7 = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[3])))
	gq = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[15])))
	zD = *(*int32)(unsafe.Add(a, uint32(gq)+12))
	db = m.Env.X_PyDict_GetItem_KnownHash(m, zC, gq, zD)
	a = m.M
	if db == n6 {
		goto eb
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < n8 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = n8 + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = db
	goto by
ef:
	er = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < jc {
		jd = er
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = jc + 1
	vg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jd = vg
eg:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jd
	vh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	vi = *(*int32)(unsafe.Add(a, uint32(vh)+8))
	if vi == 0 {
		goto eh
	}
	je = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[3])))
	es = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[16])))
	vk = *(*int32)(unsafe.Add(a, uint32(es)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, vj, es, vk)
	a = m.M
	if bt == 0 {
		goto ei
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jf {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = jf + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
	ji = bt
ek:
	eu = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eu
	bu = 148
	if eu == 0 {
		d0 = bu
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(eu)+16)) = ji
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ev
	vo = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[17])))
	if a6 == ev {
		goto bC
	}
	vp = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[18])))
	if ew == 4 {
		goto el
	}
	switch ew + -128 {
	case 0:
		goto em
	case 1:
		goto bC
	case 2:
		goto en
	default:
	}
	switch ew + -1 {
	case 0:
		goto eo
	default:
	case 2:
		goto ep
	}
bC:
	vz = m.G0
	bv = vz - 16
	m.G0 = bv
	vA = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[19])))
	if jk != 0 {
		jm = jk
		goto eq
	}
	jl = 0
	vB = Fn6762(m)
	a = m.M
	if vB < jl {
		jn = jl
		goto er
	}
	vC = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[19])))
	jm = vD
eq:
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = 0
	vE = Fn6577(m, jm, bv+12, -2147483647)
	a = m.M
	jn = vE
er:
	m.G0 = bv + 16
	T = jn
n:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	if T == 0 {
		d0 = bu
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ey = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = vF
	jo = b + 96
	co = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[21])))
	ez = *(*int32)(unsafe.Add(a, uint32(co)+4))
	vG = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[22])))
	if ez != vG {
		goto es
	}
	jp = 24
et:
	jq = *(*int32)(unsafe.Add(a, uint32(co+jp)))
	if jq == 0 {
		goto bD
	}
	vJ = m.T0[jq].(func(*base.Module, int32, int32, int32, int32) int32)(m, co, jo, -2147483646, 0)
	a = m.M
	jr = vJ
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jr
	cp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cp == 0 {
		goto an
	}
	js = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < js {
		goto an
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jt
	if jt != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
an:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eA
	ju = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ju {
		goto bE
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jv
	if jv != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bE:
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if jx == jw {
		d = l0
		e = l1
		f = b
		g = eA
		h = bu
		goto a
	}
	vL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a7 = m.Env.PyNumber_Add(m, vL, jx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	if a7 == 0 {
		d = l0
		e = l1
		f = b
		g = eA
		h = bu
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jy = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < jy {
		goto bF
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = jz
	if jz != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bF:
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jA
	eC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	jB = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < jB {
		goto bG
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = jC
	if jC != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bG:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cq
	vM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jD = m.Env.PyNumber_InPlaceAdd(m, vM, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jD
	if jD == cq {
		w = l0
		x = l1
		y = cq
		u = b
		z = jA
		A = bu
		B = cq
		goto c
	}
	jE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jE {
		goto bH
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jF
	if jF != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bH:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	vN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = vN
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	jG = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < jG {
		goto bI
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = jH
	if jH != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
eh:
	vO = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[23])))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	vP = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(vP)+72))
	if jJ == 0 {
		goto ev
	}
	vQ = m.T0[jJ].(func(*base.Module, int32, int32) int32)(m, eE, jI)
	a = m.M
	ad = vQ
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	jK = 150
	if ad == 0 {
		d0 = jK
		goto w
	}
	vS = m.G31
	if ad == vS {
		goto bJ
	}
	vT = m.G30
	if ad == vT {
		goto bJ
	}
	vU = m.G5
	if ad != vU {
		goto ex
	}
bJ:
	vV = m.G31
	jM = base.B2i32(ad != vV)
	cs = ad
ey:
	jN = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jN {
		goto bK
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jO
	if jO != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if jM != 0 {
		goto bL
	}
	jP = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[24])))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[25])))
	if jQ < 1 {
		goto bM
	}
	vX = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	if vX != 24 {
		goto bM
	}
	jR = m.G1
	jS = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[25]))) = jS
	a8 = *(*int32)(unsafe.Add(a, uint32(jR+947524+jS<<2)+1224))
	ij = 0
	*(*int64)(unsafe.Add(a, uint32(a8)+16)) = ij
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = ij
	*(*int64)(unsafe.Add(a, uint32(a8))) = ij
	vY = m.Env.PyObject_Init(m, a8, ct)
	a = m.M
	m.Env.PyObject_GC_Track(m, a8)
	a = m.M
	aB = a8
ez:
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = eF
	jX = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < jX {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = jX + 1
eA:
	v0 = m.G2
	bw = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[26])))
	v2 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[27])))
	v3 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[28])))
	v4 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[29])))
	v5 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[30])))
	am = Fn6732(m, v1, v0+4157, v2, aB, v3, v4, v5)
	a = m.M
	if am == 0 {
		bx = aB
		goto ao
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jY {
		goto bN
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jZ
	if jZ != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	v6 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	v7 = m.G21
	if v6 != v7 {
		goto eB
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < j0 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = j0 + 1
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	by = am
eD:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	j6 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < j6 {
		goto bO
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = j7
	if j7 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
bO:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eI
	v8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j8 = m.Env.PyNumber_InPlaceAdd(m, v8, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j8
	if j8 == eI {
		kg = eI
		goto bP
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < j9 {
		goto bQ
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ka
	if ka != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bQ:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v9
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	kb = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < kb {
		goto bR
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kc
	if kc != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
bR:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kd
	wa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+8))
	if wb == kd {
		goto bL
	}
	wc = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[16])))
	ke = Fn6576(m, wd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ke
	eK = 0
	a9 = 153
	if ke == eK {
		d = l0
		e = l1
		f = b
		g = eK
		h = a9
		goto a
	}
	aC = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	if aC == 0 {
		d = l0
		e = l1
		f = b
		g = eK
		h = a9
		goto a
	}
	we = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = we
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cu
	wf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aD = Fn6747(m, wf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD
	if aD == cu {
		d = l0
		e = l1
		f = b
		g = cu
		h = a9
		goto a
	}
	wg = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	wh = m.G21
	if wg != wh {
		goto eE
	}
	kf = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kf {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = kf + 1
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
eG:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ki = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < ki {
		goto bS
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = kj
	if kj != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
bS:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eM
	wi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kk = m.Env.PyNumber_Add(m, aC, wi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kk
	if kk == eM {
		d = l0
		e = l1
		f = b
		g = eM
		h = a9
		goto a
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kl {
		goto bT
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = km
	if km != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bT:
	kn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kn
	eN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ko = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < ko {
		goto bU
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = kp
	if kp != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
bU:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cv
	wj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	wk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kq = m.Env.PyNumber_InPlaceAdd(m, wj, wk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kq
	if kq == cv {
		w = l0
		x = l1
		y = cv
		u = b
		z = kn
		A = a9
		B = cv
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kr = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < kr {
		goto bV
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = ks
	if ks != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bV:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	wl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = wl
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	kt = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < kt {
		goto bW
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = ku
	if ku != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
bL:
	ae = b + 96
	wm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eQ = wm
eH:
	aE = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if aE == 0 {
		goto eI
	}
	wn = m.G5
	if aE != wn {
		goto eJ
	}
eI:
	kv = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	if kv != 0 {
		eQ = kv
		goto eH
	}
	eR = 0
	aF = eR
	aG = eR
	aH = eR
eK:
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ky
	kz = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[3])))
	eT = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[31])))
	wq = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, wp, eT, wq)
	a = m.M
	if bz == ky {
		goto eL
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kA {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = kA + 1
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
	an = bz
eN:
	wu = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[32])))
	wv = *(*int32)(unsafe.Add(a, uint32(an)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(wv)+72))
	if kF == 0 {
		goto eO
	}
	ww = m.T0[kF].(func(*base.Module, int32, int32) int32)(m, an, kE)
	a = m.M
	eV = ww
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eV
	if eV != 0 {
		goto eQ
	}
	cz = an
ap:
	wD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn6559(m, wD)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	wE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6559(m, wE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	wF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn6559(m, wF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bA
	Fn6559(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	wG = m.G48
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	wI = Fn6748(m, l1, wH)
	a = m.M
	if wI != 0 {
		goto eR
	}
	bp = 156
	goto i
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ek
	uW = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[5])))
	el = *(*int32)(unsafe.Add(a, uint32(c)+44))
	uX = *(*int32)(unsafe.Add(a, uint32(el)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(uX)+72))
	if iV == 0 {
		goto eS
	}
	uY = m.T0[iV].(func(*base.Module, int32, int32) int32)(m, el, iU)
	a = m.M
	F = uY
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	em = 0
	en = 141
	if F == em {
		d = l0
		e = l1
		f = b
		g = em
		h = en
		goto a
	}
	iW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	u0 = m.G36
	u1 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[6])))
	if iW != u0 {
		goto eU
	}
	eo = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if eo&1 == 0 {
		goto eV
	}
	iX = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iX {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = iX + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br
eX:
	i2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i2 {
		goto bX
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = i3
	if i3 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bX:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i4
	vb = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[5])))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+44))
	vc = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(vc)+76))
	if i6 == i4 {
		goto eY
	}
	vd = m.T0[i6].(func(*base.Module, int32, int32, int32) int32)(m, ep, i5, bs)
	a = m.M
	i7 = vd
eZ:
	cn = 0
	if i7 < cn {
		w = l0
		x = l1
		y = cn
		u = b
		z = cn
		A = en
		B = cn
		goto c
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < i8 {
		goto bY
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = i9
	if i9 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ja = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < ja {
		jb = eq
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = ja + 1
	vf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jb = vf
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jb
	al = l0
	ay = b
	goto e
D:
	iz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iz {
		goto bZ
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iA
	if iA != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bZ:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iB
	if ci == iB {
		goto ef
	}
	uJ = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[33])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	uK = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(uK)+72))
	if iD == 0 {
		goto e1
	}
	uL = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, eh, iC)
	a = m.M
	ac = uL
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	if ac != 0 {
		goto e3
	}
	ig = 140
	goto O
c7:
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 0
	if l2 == 0 {
		goto bm
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < iy {
		cb = l0
		cc = l1
		cd = l2
		bl = b
		ce = c
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = iy + 1
	cb = l0
	cc = l1
	cd = l2
	bl = b
	ce = c
	goto P
c6:
	uG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	uH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = d6
	ee = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = d6
	iw = *(*int32)(unsafe.Add(a, uint32(c)+68))
	uI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = d6
	eg = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = uH
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = uG
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = uI
	if l2 == 0 {
		bk = ef
		ai = ee
		aj = eg
		goto k
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ix {
		Z = l2
		b9 = ef
		as = ee
		bj = iw
		at = eg
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ix + 1
	Z = l2
	b9 = ef
	as = ee
	bj = iw
	at = eg
	goto X
c5:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	uk = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = uk
	ec = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = uk
	if l2 != 0 {
		goto e4
	}
	n = eb
	o = ea
	p = ed
	q = ec
	r = 205
	goto b
c4:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	is = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = is
	if l2 == is {
		bf = d9
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l2
	it = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < it {
		i = d9
		goto C
	}
	iu = it + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = iu
	g1 = l2
	g2 = iu
	dm = d9
	goto bj
c3:
	if l2 != 0 {
		goto am
	}
	d = l0
	e = l1
	f = b
	g = 0
	h = 192
	goto a
c2:
	if l2 != 0 {
		goto e5
	}
	d = l0
	e = l1
	f = b
	g = 0
	h = 140
	goto a
c1:
	ut = m.G5
	if l2 == ut {
		goto e6
	}
	d7 = 0
	ik = 137
	if l2 == d7 {
		d = l0
		e = l1
		f = b
		g = d7
		h = ik
		goto a
	}
	uu = m.G1
	uv = m.G10
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	m.Env.PyErr_SetString(m, uw, uu+78268)
	a = m.M
	d = l0
	e = l1
	f = b
	g = d7
	h = ik
	goto a
e6:
	ux = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[7])))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	uy = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	im = *(*int32)(unsafe.Add(a, uint32(uy)+72))
	if im == 0 {
		goto e7
	}
	uz = m.T0[im].(func(*base.Module, int32, int32) int32)(m, d8, il)
	a = m.M
	S = uz
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	if S != 0 {
		goto e9
	}
	ig = 139
	goto O
e7:
	uA = m.Env.PyObject_GetAttr(m, d8, il)
	a = m.M
	S = uA
	goto e8
e9:
	uB = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[34])))
	if S == in {
		ci = 1
		goto D
	}
	io = *(*int32)(unsafe.Add(a, uint32(S)+4))
	uC = m.G36
	if io == uC {
		uD = *(*int32)(unsafe.Add(a, uint32(S)+8))
		ci = uD & 1
		goto D
	}
	uE = m.G35
	if io == uE {
		Ee = *(*float64)(unsafe.Add(a, uint32(S)+8))
		ci = base.F64_eq(Ee, float64(0))
		goto D
	}
	ip = 0
	uF = m.Env.PyObject_RichCompare(m, S, in, int32(2))
	a = m.M
	iq = Fn6739(m, uF)
	a = m.M
	if ip <= iq {
		ci = iq
		goto D
	}
	d = l0
	e = l1
	f = b
	g = ip
	h = 139
	goto a
e5:
	ir = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ir {
		ek = l2
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ir + 1
	ek = l2
	goto aq
e4:
	iv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < iv {
		hQ = l2
		H = eb
		I = ea
		J = ed
		K = ec
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = iv + 1
	hQ = l2
	H = eb
	I = ea
	J = ed
	K = ec
	goto ae
e1:
	uM = m.Env.PyObject_GetAttr(m, eh, iC)
	a = m.M
	ac = uM
	goto e2
e3:
	uN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cj = m.Env.PyDict_Copy(m, uN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
	ei = 0
	ck = 140
	if cj == ei {
		d = l0
		e = l1
		f = b
		g = ei
		h = ck
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	uO = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(uO)+64))
	if iF == 0 {
		goto fa
	}
	uP = m.G1
	uQ = m.Env.Py_EnterRecursiveCall(m, uP+19374)
	a = m.M
	if uQ != 0 {
		goto ar
	}
	iG = m.T0[iF].(func(*base.Module, int32, int32, int32) int32)(m, ac, iE, cj)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iG == 0 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iG
fc:
	iJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iJ {
		goto b0
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iK
	if iK != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(b)+116))
	iL = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < iL {
		goto b1
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = iM
	if iM != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	iN = Fn6733(m, l0, cl, b+124)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iO {
		goto b2
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iP
	if iP != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
b2:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iQ
	if iN == 1 {
		goto fd
	}
	iR = 0
	if iN != 0 {
		w = l0
		x = l1
		y = iR
		u = b
		z = iQ
		A = ck
		B = iR
		goto c
	}
	uV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ek = uV
	goto aq
fa:
	iI = m.Env.PyObject_Call(m, ac, iE, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iI
	if iI == 0 {
		d = l0
		e = l1
		f = b
		g = ei
		h = ck
		goto a
	}
	goto fc
ar:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iH
	d = l0
	e = l1
	f = b
	g = iH
	h = ck
	goto a
fb:
	uR = m.Env.PyErr_Occurred(m)
	a = m.M
	if uR != 0 {
		goto ar
	}
	uS = m.G1
	uT = m.G12
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	m.Env.PyErr_SetString(m, uU, uS+55649)
	a = m.M
	goto ar
fd:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cm == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	iS = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iS {
		goto as
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iT
	if iT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	az = b
	goto g
eS:
	uZ = m.Env.PyObject_GetAttr(m, el, iU)
	a = m.M
	F = uZ
	goto eT
o:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	if a4 == 0 {
		d = l0
		e = l1
		f = b
		g = em
		h = en
		goto a
	}
	goto eX
fe:
	i0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if iY != 0 {
		goto ff
	}
	i1 = i0
fg:
	va = m.Env.PyLong_FromLong(m, i1+1)
	a = m.M
	a4 = va
	goto o
eU:
	u7 = m.G35
	if iW != u7 {
		goto fh
	}
	Ef = *(*float64)(unsafe.Add(a, uint32(F)+8))
	u8 = m.Env.PyFloat_FromDouble(m, base.F64_add(Ef, float64(1)))
	a = m.M
	a4 = u8
	goto o
eV:
	iY = eo & 2
	iZ = int32(uint32(eo) >> 3)
	if iZ == 1 {
		goto fe
	}
	if iZ != 2 {
		goto fi
	}
	Em = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	En = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	ul = Em<<30 | En
	if iY != 0 {
		goto fj
	}
	um = ul
fk:
	u2 = m.Env.PyLong_FromLongLong(m, um+1)
	a = m.M
	a4 = u2
	goto o
fi:
	u3 = m.G36
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+48))
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	u6 = m.T0[u5].(func(*base.Module, int32, int32) int32)(m, F, br)
	a = m.M
	a4 = u6
	goto o
fj:
	um = 0 - ul
	goto fk
fh:
	u9 = m.Env.PyNumber_InPlaceAdd(m, F, br)
	a = m.M
	a4 = u9
	goto o
ff:
	i1 = 0 - i0
	goto fg
eY:
	ve = m.Env.PyObject_SetAttr(m, ep, i5, bs)
	a = m.M
	i7 = ve
	goto eZ
ei:
	jg = m.Env.PyErr_Occurred(m)
	a = m.M
	if jg == 0 {
		goto b3
	}
	vl = m.G11
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	vn = m.Env.PyErr_GivenExceptionMatches(m, jg, vm)
	a = m.M
	if vn != 0 {
		goto fl
	}
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jh
	d = l0
	e = l1
	f = b
	g = jh
	h = 148
	goto a
b3:
	et = Fn6588(m, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = et
	if et != 0 {
		ji = et
		goto ek
	}
	d = l0
	e = l1
	f = b
	g = 0
	h = 148
	goto a
fl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b3
eo:
	vw = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[20])))
	vy = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, a5, vx)
	a = m.M
	T = vy
	goto n
ep:
	vt = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[20])))
	vv = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, a5, vu, 0)
	a = m.M
	T = vv
	goto n
en:
	ex = 0
	vs = m.T0[a6].(func(*base.Module, int32, int32, int32, int32) int32)(m, a5, ex, ex, ex)
	a = m.M
	T = vs
	goto n
em:
	jj = 0
	vr = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, a5, jj, jj)
	a = m.M
	T = vr
	goto n
el:
	vq = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, a5, 0)
	a = m.M
	T = vq
	goto n
bD:
	vK = m.Env.PyObject_VectorcallDict(m, co, jo, int32(-2147483646), int32(0))
	a = m.M
	jr = vK
	goto eu
es:
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+85)))
	if vH&8 == 0 {
		goto bD
	}
	vI = *(*int32)(unsafe.Add(a, uint32(ez)+28))
	jp = vI
	goto et
ev:
	vR = m.Env.PyObject_GetAttr(m, eE, jI)
	a = m.M
	ad = vR
	goto ew
ex:
	cr = 0
	jL = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if jL < cr {
		w = l0
		x = l1
		y = cr
		u = b
		z = cr
		A = jK
		B = cr
		goto c
	}
	vW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	jM = base.B2i32(jL == 0)
	cs = vW
	goto ey
eE:
	kh = m.Env.PySequence_Tuple(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kh
	if kh == 0 {
		d = l0
		e = l1
		f = b
		g = cu
		h = a9
		goto a
	}
	goto eG
bP:
	d = l0
	e = l1
	f = b
	g = kg
	h = 151
	goto a
eB:
	eG = m.Env.PySequence_Tuple(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eG
	if eG != 0 {
		by = eG
		goto eD
	}
	kg = 0
	goto bP
ao:
	j1 = 151
	j2 = m.G1
	Fn6585(m, j2+33400, j1, j2+1532)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < j3 {
		goto b4
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = j4
	if j4 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
b4:
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j5
	d = l0
	e = l1
	f = b
	g = j5
	h = j1
	goto a
bM:
	vZ = *(*int32)(unsafe.Add(a, uint32(ct)+152))
	jT = m.T0[vZ].(func(*base.Module, int32, int32) int32)(m, ct, 0)
	a = m.M
	if jT != 0 {
		aB = jT
		goto ez
	}
	jU = m.G5
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < jV {
		bx = jU
		goto ao
	}
	jW = m.G5
	*(*int32)(unsafe.Add(a, uint32(jW))) = jV + 1
	bx = jW
	goto ao
eJ:
	kw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kw {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = kw + 1
fm:
	eS = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < kx {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = kx + 1
fn:
	wo = m.Env.PyException_GetTraceback(m, aE)
	a = m.M
	aF = aE
	aG = eS
	aH = wo
	goto eK
p:
	w2 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	fc = w2
fo:
	aK = *(*int32)(unsafe.Add(a, uint32(fc)))
	if aK == 0 {
		goto fp
	}
	w3 = m.G5
	if aK != w3 {
		goto fq
	}
fp:
	lp = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	if lp != 0 {
		fc = lp
		goto fo
	}
	fd = 0
	aL = fd
	aM = fd
	aN = fd
fr:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+52))
	lu = *(*int32)(unsafe.Add(a, uint32(ls)+56))
	if lu == 0 {
		goto b5
	}
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+4))
	if lv == 0 {
		goto b5
	}
	w5 = m.T0[lv].(func(*base.Module, int32, int32) int32)(m, cF, ff)
	a = m.M
	bH = w5
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	if bH != 0 {
		goto fs
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn6559(m, w9)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	xa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6559(m, xa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	xb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6559(m, xb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	xc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn6559(m, xc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	Fn6559(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	xd = m.G54
	xe = *(*int32)(unsafe.Add(a, uint32(xd)))
	xf = Fn6748(m, l1, xe)
	a = m.M
	if xf != 0 {
		goto ft
	}
	dZ = 162
	goto x
eL:
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB == 0 {
		goto b7
	}
	wr = m.G11
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	wt = m.Env.PyErr_GivenExceptionMatches(m, kB, ws)
	a = m.M
	if wt != 0 {
		goto fu
	}
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kC
	cz = kC
	goto ap
b7:
	eU = Fn6588(m, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eU
	kD = 0
	if eU == kD {
		cz = kD
		goto ap
	}
	an = eU
	goto eN
fu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b7
eO:
	wx = m.Env.PyObject_GetAttr(m, an, kE)
	a = m.M
	eV = wx
	goto eP
eQ:
	kG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kG {
		goto b8
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kH
	if kH != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	wy = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	wz = m.G43
	if wy != wz {
		cw = -2147483648
		cx = ae
		goto at
	}
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	kI = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < kI {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = kI + 1
fv:
	kJ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < kJ {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = kJ + 1
fw:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eY
	e0 = 1
	e1 = b + 92
	kK = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < kK {
		cw = e0
		cx = e1
		goto at
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = kL
	if kL != 0 {
		cw = e0
		cx = e1
		goto at
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
	cw = e0
	cx = e1
at:
	kM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kM
	wA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = wA
	wB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	wC = Fn6577(m, wB, cx, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = wC
	cy = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cy == kM {
		goto au
	}
	kN = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < kN {
		goto au
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kO
	if kO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
au:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kP
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kQ = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < kQ {
		goto b9
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = kR
	if kR != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
b9:
	kS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if kT == kS {
		cz = kP
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = kT
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kU
	if aG == kU {
		goto av
	}
	kV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kV {
		goto av
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kW
	if kW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
av:
	if aF == 0 {
		goto aw
	}
	kX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kX {
		goto aw
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kY
	if kY != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aw:
	if aH == 0 {
		goto p
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kZ {
		goto p
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = k0
	if k0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto p
eR:
	e3 = m.G1
	Fn6585(m, e3+111381, 156, e3+1532)
	a = m.M
	Fn6736(m, l1, b+112, b+120, b+116)
	a = m.M
	k1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k1
	k2 = 158
	wJ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[35])))
	ao = Fn6576(m, wJ)
	a = m.M
	if ao == k1 {
		bp = k2
		goto i
	}
	wK = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	wL = m.G43
	if wK == wL {
		goto fx
	}
	aI = ao
	cA = ae
	cB = -2147483648
ax:
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k7
	wM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = wM
	e7 = Fn6577(m, aI, cA, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e7
	wN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6559(m, wN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < k8 {
		goto ca
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = k9
	if k9 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ca:
	if e7 == 0 {
		bp = k2
		goto i
	}
	wO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e7
	Fn6559(m, wO)
	a = m.M
	la = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = la
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[31])))
	bC = Fn6576(m, wQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	e8 = 159
	if bC == la {
		bp = e8
		goto i
	}
	wR = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[36])))
	wS = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	lc = *(*int32)(unsafe.Add(a, uint32(wS)+72))
	if lc == 0 {
		goto fy
	}
	wT = m.T0[lc].(func(*base.Module, int32, int32) int32)(m, bC, lb)
	a = m.M
	af = wT
fz:
	if af == 0 {
		bp = e8
		goto i
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ld = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < ld {
		goto cb
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = le
	if le != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
cb:
	lf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lf
	wV = *(*int32)(unsafe.Add(a, uint32(af)+4))
	wW = m.G43
	if wV == wW {
		goto fA
	}
	aJ = af
	bF = lf
	cC = ae
	cD = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	wX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = wX
	lk = Fn6577(m, aJ, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lk
	Fn6559(m, bF)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ll {
		bG = lk
		goto fB
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lm
	if lm != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
fC:
	wY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bG = wY
fB:
	if bG == 0 {
		bp = e8
		goto i
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ln {
		goto cc
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = lo
	if lo != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cc:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cE
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn6559(m, wZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cE
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn6559(m, w0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cE
	w1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6559(m, w1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cE
	Fn6749(m, l1, aG, aF, aH)
	a = m.M
	goto p
fx:
	e4 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e4
	bB = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	k3 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < k3 {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = k3 + 1
fD:
	k4 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < k4 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = k4 + 1
fE:
	e5 = 1
	e6 = b + 92
	k5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < k5 {
		aI = bB
		cA = e6
		cB = e5
		goto ax
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = k6
	if k6 != 0 {
		aI = bB
		cA = e6
		cB = e5
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aI = bB
	cA = e6
	cB = e5
	goto ax
fy:
	wU = m.Env.PyObject_GetAttr(m, bC, lb)
	a = m.M
	af = wU
	goto fz
fA:
	bD = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(af)+12))
	lg = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < lg {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = lg + 1
fF:
	lh = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < lh {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = lh + 1
fG:
	fa = 2
	fb = b + 92
	li = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < li {
		aJ = bD
		bF = bE
		cC = fb
		cD = fa
		goto ay
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = lj
	if lj != 0 {
		aJ = bD
		bF = bE
		cC = fb
		cD = fa
		goto ay
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aJ = bD
	bF = bE
	cC = fb
	cD = fa
	goto ay
fq:
	lq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lq {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = lq + 1
fH:
	fe = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < lr {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = lr + 1
fI:
	w4 = m.Env.PyException_GetTraceback(m, aK)
	a = m.M
	aL = aK
	aM = fe
	aN = w4
	goto fr
b5:
	if lt == 0 {
		goto fJ
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(lt)+12))
	if w6 != 0 {
		w7 = Fn6589(m, cF, ff)
		a = m.M
		bH = w7
		goto b6
	}
fJ:
	w8 = Fn6590(m, cF, ff)
	a = m.M
	bH = w8
	goto b6
q:
	xq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	fk = xq
fK:
	aQ = *(*int32)(unsafe.Add(a, uint32(fk)))
	if aQ == 0 {
		goto fL
	}
	xr = m.G5
	if aQ != xr {
		goto fM
	}
fL:
	lM = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	if lM != 0 {
		fk = lM
		goto fK
	}
	fl = 0
	cJ = fl
	cK = fl
	cL = fl
fN:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lP = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+52))
	lR = *(*int32)(unsafe.Add(a, uint32(lP)+56))
	if lR == 0 {
		goto cd
	}
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	if lS == 0 {
		goto cd
	}
	xt = m.T0[lS].(func(*base.Module, int32, int32) int32)(m, cM, fn)
	a = m.M
	G = xt
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	aR = 0
	if G == aR {
		ba = aR
		bb = aR
		goto l
	}
	lT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	xx = m.G21
	if lT == xx {
		goto fO
	}
	xy = m.G20
	if lT != xy {
		goto fP
	}
	lU = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if lU != 3 {
		bL = lU
		goto cf
	}
	lV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(lV)))
	lW = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < lW {
		fp = lV
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = lW + 1
	xz = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fp = xz
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fo
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < lX {
		lY = fp
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = lX + 1
	xA = *(*int32)(unsafe.Add(a, uint32(G)+12))
	lY = xA
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fq
	cN = *(*int32)(unsafe.Add(a, uint32(lY)+8))
	lZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lZ {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = lZ + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	fu = cN
cg:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ma = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < ma {
		goto ch
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = mb
	if mb != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	cP = fu
az:
	xO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = xO
	xP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = xP
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cP
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fy
	Fn6559(m, cK)
	a = m.M
	Fn6559(m, cJ)
	a = m.M
	Fn6559(m, cL)
	a = m.M
fT:
	mT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	yB = m.G5
	if mT != yB {
		o6 = mT
		goto bn
	}
	yC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	yD = m.G5
	if yC == yD {
		goto ci
	}
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fT
	yE = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[4])))
	bR = Fn6576(m, yF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bR
	fU = 179
	if bR == fT {
		d = l0
		e = l1
		f = b
		g = fT
		h = fU
		goto a
	}
	yG = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	yH = m.G43
	if yG != yH {
		bT = 0
		cV = -2147483648
		cW = ae
		goto aA
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	mU = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < mU {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = mU + 1
fU:
	mV = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < mV {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = mV + 1
fV:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fV
	fX = 1
	fY = b + 92
	mW = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < mW {
		bT = bS
		cV = fX
		cW = fY
		goto aA
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = mX
	if mX != 0 {
		bT = bS
		cV = fX
		cW = fY
		goto aA
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
	bT = bS
	cV = fX
	cW = fY
aA:
	mY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mY
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	cX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	yI = Fn6577(m, cX, cW, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = yI
	Fn6559(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < mZ {
		goto cj
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = m0
	if m0 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
cj:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fZ
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if m1 == fZ {
		d = l0
		e = l1
		f = b
		g = fZ
		h = fU
		goto a
	}
	cY = 0
	yJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m2 = Fn6752(m, m1, yJ)
	a = m.M
	if m2 < cY {
		w = l0
		x = l1
		y = cY
		u = b
		z = cY
		A = fU
		B = cY
		goto c
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	m3 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < m3 {
		goto ck
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = m4
	if m4 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
ck:
	m5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = m5
	if m2 == m5 {
		goto ci
	}
	yK = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[8])))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	yL = *(*int32)(unsafe.Add(a, uint32(f1)+4))
	m7 = *(*int32)(unsafe.Add(a, uint32(yL)+72))
	if m7 == 0 {
		goto fW
	}
	yM = m.T0[m7].(func(*base.Module, int32, int32) int32)(m, f1, m6)
	a = m.M
	cZ = yM
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	f2 = 0
	f3 = 180
	if cZ == f2 {
		d = l0
		e = l1
		f = b
		g = f2
		h = f3
		goto a
	}
	yO = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[6])))
	m8 = Fn6753(m, cZ, yP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = m8
	if m8 == 0 {
		d = l0
		e = l1
		f = b
		g = f2
		h = f3
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	m9 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < m9 {
		goto cl
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = na
	if na != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
cl:
	nb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nb
	yQ = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[8])))
	nd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	yR = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	ne = *(*int32)(unsafe.Add(a, uint32(yR)+76))
	if ne == nb {
		goto fY
	}
	yS = m.T0[ne].(func(*base.Module, int32, int32, int32) int32)(m, f5, nc, nd)
	a = m.M
	nf = yS
fZ:
	c0 = 0
	if nf < c0 {
		w = l0
		x = l1
		y = c0
		u = b
		z = c0
		A = f3
		B = c0
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ng = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < ng {
		goto cm
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = nh
	if nh != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
cm:
	ni = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ni
	yU = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[16])))
	nj = Fn6576(m, yV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = nj
	if nj != 0 {
		goto f0
	}
	d = l0
	e = l1
	f = b
	g = ni
	h = 182
	goto a
ft:
	fg = m.G1
	Fn6585(m, fg+111381, 162, fg+1532)
	a = m.M
	Fn6736(m, l1, b+116, b+120, b+112)
	a = m.M
	fh = 164
	xg = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[37])))
	ap = Fn6576(m, xg)
	a = m.M
	if ap == 0 {
		dZ = fh
		goto x
	}
	xh = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	xi = m.G43
	if xh == xi {
		goto f1
	}
	aP = ap
	bK = 0
	cG = -2147483648
	cH = ae
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bK
	ag = Fn6577(m, aP, cH, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	Fn6559(m, bK)
	a = m.M
	lH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lH {
		goto cn
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lI
	if lI != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cn:
	if ag == 0 {
		dZ = fh
		goto x
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < lJ {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = lJ + 1
f2:
	xj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	Fn6559(m, xj)
	a = m.M
	xk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	xl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	xm = m.Env.PyObject_SetItem(m, xk, xl, ag)
	a = m.M
	if xm < 0 {
		dZ = fh
		goto x
	}
	lK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < lK {
		goto co
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = lL
	if lL != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
co:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cI
	xn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6559(m, xn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	xo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn6559(m, xo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	xp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn6559(m, xp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cI
	Fn6749(m, l1, aM, aL, aN)
	a = m.M
	goto q
fs:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bH
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lw
	if aM == lw {
		goto aC
	}
	lx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lx {
		goto aC
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ly
	if ly != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aC:
	if aL == 0 {
		goto aD
	}
	lz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < lz {
		goto aD
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = lA
	if lA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aD:
	if aN == 0 {
		goto q
	}
	lB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lB {
		goto q
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lC
	if lC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto q
f1:
	bI = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	lD = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < lD {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = lD + 1
f3:
	lE = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < lE {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = lE + 1
f4:
	fi = 1
	fj = b + 92
	lF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lF {
		aP = bI
		bK = bJ
		cG = fi
		cH = fj
		goto aB
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lG
	if lG != 0 {
		aP = bI
		bK = bJ
		cG = fi
		cH = fj
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	aP = bI
	bK = bJ
	cG = fi
	cH = fj
	goto aB
fM:
	lN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < lN {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lN + 1
f5:
	fm = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < lO {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = lO + 1
f6:
	xs = m.Env.PyException_GetTraceback(m, aQ)
	a = m.M
	cJ = aQ
	cK = fm
	cL = xs
	goto fN
cd:
	if lQ == 0 {
		goto f7
	}
	xu = *(*int32)(unsafe.Add(a, uint32(lQ)+12))
	if xu != 0 {
		xv = Fn6589(m, cM, fn)
		a = m.M
		G = xv
		goto ce
	}
f7:
	xw = Fn6590(m, cM, fn)
	a = m.M
	G = xw
	goto ce
l:
	xV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn6559(m, xV)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO
	xW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6559(m, xW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	Fn6559(m, ba)
	a = m.M
	xX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6559(m, xX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	xY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn6559(m, xY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	Fn6559(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bO
	xZ = m.G54
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	x1 = Fn6748(m, l1, x0)
	a = m.M
	if x1 != 0 {
		goto f8
	}
	dX = aR
	dY = 168
	goto y
aE:
	ba = 0
	bb = fB
	goto l
aF:
	mj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mj {
		goto cp
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mk
	if mk != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cp:
	ml = 0
	xQ = Fn6751(m)
	a = m.M
	if xQ != 0 {
		fB = ml
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fz
	xR = m.G1
	xS = m.G25
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	xU = m.Env.PyErr_Format(m, xT, xR+59554, b+80)
	a = m.M
	ba = 0
	bb = ml
	goto l
fP:
	fw = 0
	O = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if O == fw {
		ba = fw
		bb = fw
		goto l
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	mc = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < mc {
		goto cq
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = md
	if md != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
cq:
	me = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = me
	xI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(xI)+112))
	mf = m.T0[cO].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mf
	xJ = m.G1
	if mf != 0 {
		goto f9
	}
	fz = xJ + 30434
	fA = me
	goto aF
ga:
	fs = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fs
	l7 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < l7 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = l7 + 1
gb:
	ft = *(*int32)(unsafe.Add(a, uint32(G)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ft
	l8 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < l8 {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = l8 + 1
gc:
	bM = *(*int32)(unsafe.Add(a, uint32(G)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	l9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < l9 {
		fu = bM
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = l9 + 1
	fu = bM
	goto cg
cf:
	if bL < 4 {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	xB = m.G1
	xC = m.G25
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	xE = m.Env.PyErr_Format(m, xD, xB+123429, b+48)
	a = m.M
	l4 = 0
	ba = l4
	bb = l4
	goto l
fO:
	l3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if l3 == 3 {
		goto ga
	}
	bL = l3
	goto cf
gd:
	fr = 0
	if bL < fr {
		fB = fr
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	l5 = m.G1
	if bL == 1 {
		goto ge
	}
	l6 = 30434
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l5 + l6
	xF = m.G25
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	xH = m.Env.PyErr_Format(m, xG, l5+59554, b+64)
	a = m.M
	fB = fr
	goto aE
ge:
	l6 = 123923
	goto gf
f9:
	mg = m.T0[cO].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mg
	xK = m.G1
	if mg == 0 {
		fz = xK + 123923
		fA = 1
		goto aF
	}
	xL = m.G1
	bN = m.T0[cO].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if bN == 0 {
		fz = xL + 30434
		fA = 2
		goto aF
	}
	xM = m.T0[cO].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	xN = Fn6750(m, xM)
	a = m.M
	if !(0 <= xN) {
		ba = O
		bb = bN
		goto l
	}
	mh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mh {
		cP = bN
		goto az
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mi
	if mi != 0 {
		cP = bN
		goto az
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	cP = bN
	goto az
f8:
	fC = m.G1
	Fn6585(m, fC+111381, 168, fC+1532)
	a = m.M
	Fn6736(m, l1, b+112, b+108, b+116)
	a = m.M
	x2 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[16])))
	mm = Fn6576(m, x2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mm
	if mm == 0 {
		bm = aR
		bn = 172
		bo = 0
		goto j
	}
	x3 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[38])))
	mn = Fn6576(m, x4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mn
	bP = 173
	if mn == 0 {
		dX = aR
		dY = bP
		goto y
	}
	x5 = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[39])))
	fD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	x6 = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(x6)+72))
	if mp == 0 {
		goto gg
	}
	x7 = m.T0[mp].(func(*base.Module, int32, int32) int32)(m, fD, mo)
	a = m.M
	U = x7
gh:
	if U == 0 {
		dX = aR
		dY = bP
		goto y
	}
	x9 = m.G31
	if U == x9 {
		goto cr
	}
	ya = m.G30
	if U == ya {
		goto cr
	}
	yb = m.G5
	if U != yb {
		goto gi
	}
cr:
	yc = m.G31
	ms = base.B2i32(U == yc)
gj:
	mt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mt {
		goto cs
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = mu
	if mu != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cs:
	yd = m.G31
	ye = m.G30
	if ms != 0 {
		goto gk
	}
	aq = yd
gl:
	mv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < mv {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = mv + 1
gm:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	yf = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	yg = m.G43
	if yf == yg {
		goto gn
	}
	bc = 0
	cQ = -2147483648
	cR = ae
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	yh = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[13])))
	if aS == 0 {
		bm = aq
		bn = bP
		bo = bc
		goto j
	}
	mA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mA {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = mA + 1
gp:
	yi = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mB = m.Env.PyObject_Vectorcall(m, yi, cR, cQ, aS)
	a = m.M
	Fn6559(m, bc)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < mC {
		goto ct
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = mD
	if mD != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ct:
	mE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mE {
		goto cu
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mF
	if mF != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cu:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mG = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < mG {
		goto cv
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = mH
	if mH != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
cv:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cS
	if mB == cS {
		bm = cS
		bn = bP
		bo = cS
		goto j
	}
	mI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < mJ {
		goto gq
	}
	yj = m.G5
	*(*int32)(unsafe.Add(a, uint32(yj))) = mJ + 1
gq:
	yk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	yl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = yl
	Fn6559(m, yk)
	a = m.M
	ym = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = mB
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cT
	Fn6559(m, ym)
	a = m.M
	yn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	yo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = yo
	Fn6559(m, yn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cT
	fK = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fK
	mK = 176
	if fK == cT {
		dX = cT
		dY = mK
		goto y
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mL = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < mL {
		fM = fK
		mM = fL
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = mL + 1
	yp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	yq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fM = yq
	mM = yp
gr:
	*(*int32)(unsafe.Add(a, uint32(fM)+16)) = mM
	fN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mN = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < mN {
		fO = fM
		mO = fN
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = mN + 1
	yr = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ys = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fO = ys
	mO = yr
gs:
	*(*int32)(unsafe.Add(a, uint32(fO)+20)) = mO
	fP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mP = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < mP {
		fQ = fO
		mQ = fP
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = mP + 1
	yt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	yu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fQ = yu
	mQ = yt
gt:
	*(*int32)(unsafe.Add(a, uint32(fQ)+24)) = mQ
	fR = 0
	yv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	yw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	yx = m.Env.PyObject_SetItem(m, yv, yw, fQ)
	a = m.M
	if yx < fR {
		bm = fR
		bn = mK
		bo = fR
		goto j
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mR = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < mR {
		goto cw
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = mS
	if mS != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
cw:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cU
	yy = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn6559(m, yy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cU
	yz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn6559(m, yz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cU
	yA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6559(m, yA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cU
	Fn6749(m, l1, cK, cJ, cL)
	a = m.M
	goto fT
gg:
	x8 = m.Env.PyObject_GetAttr(m, fD, mo)
	a = m.M
	U = x8
	goto gh
gi:
	mq = 0
	mr = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if mq <= mr {
		ms = mr
		goto gj
	}
	bm = U
	bn = bP
	bo = mq
	goto j
gk:
	aq = ye
	goto gl
gn:
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	mw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < mw {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = mw + 1
gu:
	mx = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < mx {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = mx + 1
gv:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fF
	fH = 1
	fI = b + 92
	my = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < my {
		bc = bQ
		cQ = fH
		cR = fI
		goto aG
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = mz
	if mz != 0 {
		bc = bQ
		cQ = fH
		cR = fI
		goto aG
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
	bc = bQ
	cQ = fH
	cR = fI
	goto aG
ci:
	y6 = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[40])))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y7 = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	nq = *(*int32)(unsafe.Add(a, uint32(y7)+72))
	if nq == 0 {
		goto gw
	}
	y8 = m.T0[nq].(func(*base.Module, int32, int32) int32)(m, f9, np)
	a = m.M
	c2 = y8
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c2
	ga = 0
	gb = 189
	if c2 == ga {
		d = l0
		e = l1
		f = b
		g = ga
		h = gb
		goto a
	}
	za = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[6])))
	nr = Fn6754(m, c2, zb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nr
	if nr == 0 {
		d = l0
		e = l1
		f = b
		g = ga
		h = gb
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ns = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < ns {
		goto cx
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = nt
	if nt != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
cx:
	nu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nu
	zc = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[40])))
	nw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	zd = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(zd)+76))
	if nx == nu {
		goto gy
	}
	ze = m.T0[nx].(func(*base.Module, int32, int32, int32) int32)(m, gd, nv, nw)
	a = m.M
	ny = ze
gz:
	c3 = 0
	if ny < c3 {
		w = l0
		x = l1
		y = c3
		u = b
		z = c3
		A = gb
		B = c3
		goto c
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+116))
	nz = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < nz {
		goto cy
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = nA
	if nA != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
cy:
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nB
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c4
	nC = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < nC {
		nD = c4
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = nC + 1
	zg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nD = zg
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nD
	zh = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = zh
	zi = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[41])))
	nE = 0
	zk = m.Env.PyObject_VectorcallMethod(m, zj, b+92, int32(-2147483646), nE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = zk
	zl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6559(m, zl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nE
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c5 != 0 {
		goto gB
	}
	d = l0
	e = l1
	f = b
	g = nB
	h = 190
	goto a
fW:
	yN = m.Env.PyObject_GetAttr(m, f1, m6)
	a = m.M
	cZ = yN
	goto fX
fY:
	yT = m.Env.PyObject_SetAttr(m, f5, nc, nd)
	a = m.M
	nf = yT
	goto fZ
f0:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c1
	yW = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[38])))
	nk = Fn6576(m, yX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nk
	f7 = 183
	if nk == c1 {
		d = l0
		e = l1
		f = b
		g = c1
		h = f7
		goto a
	}
	yY = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[39])))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	yZ = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(yZ)+72))
	if nm == 0 {
		goto gC
	}
	y0 = m.T0[nm].(func(*base.Module, int32, int32) int32)(m, f8, nl)
	a = m.M
	V = y0
gD:
	if V == 0 {
		d = l0
		e = l1
		f = b
		g = c1
		h = f7
		goto a
	}
	y2 = m.G31
	if V == y2 {
		goto cz
	}
	y3 = m.G30
	if V == y3 {
		goto cz
	}
	y4 = m.G5
	if V != y4 {
		goto gE
	}
cz:
	y5 = m.G31
	ov = base.B2i32(V == y5)
	goto bt
gC:
	y1 = m.Env.PyObject_GetAttr(m, f8, nl)
	a = m.M
	V = y1
	goto gD
gE:
	nn = 0
	no = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if nn <= no {
		ov = no
		goto bt
	}
	oN = V
	oO = nn
	goto bs
gw:
	y9 = m.Env.PyObject_GetAttr(m, f9, np)
	a = m.M
	c2 = y9
	goto gx
gy:
	zf = m.Env.PyObject_SetAttr(m, gd, nv, nw)
	a = m.M
	ny = zf
	goto gz
gB:
	nF = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < nF {
		goto cA
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = nG
	if nG != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
cA:
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nH
	zm = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[39])))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	zn = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	nJ = *(*int32)(unsafe.Add(a, uint32(zn)+72))
	if nJ == nH {
		goto gF
	}
	zo = m.T0[nJ].(func(*base.Module, int32, int32) int32)(m, gf, nI)
	a = m.M
	ah = zo
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	nK = 191
	if ah == 0 {
		d0 = nK
		goto w
	}
	zq = m.G31
	if ah == zq {
		goto cB
	}
	zr = m.G30
	if ah == zr {
		goto cB
	}
	zs = m.G5
	if ah != zs {
		goto gH
	}
cB:
	zt = m.G31
	nM = base.B2i32(ah != zt)
	c7 = ah
gI:
	nN = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < nN {
		goto cC
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = nO
	if nO != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
cC:
	nP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nP
	if nM != 0 {
		goto am
	}
	nQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nQ
	zv = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[42])))
	bU = Fn6576(m, zw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bU
	gg = 192
	if bU == nQ {
		d = l0
		e = l1
		f = b
		g = nP
		h = gg
		goto a
	}
	zx = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	zy = m.G43
	if zx != zy {
		c8 = -2147483648
		c9 = ae
		goto aH
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < nR {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = nR + 1
gJ:
	nS = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < nS {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = nS + 1
gK:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gi
	gk = 1
	gl = b + 92
	nT = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < nT {
		c8 = gk
		c9 = gl
		goto aH
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = nU
	if nU != 0 {
		c8 = gk
		c9 = gl
		goto aH
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
	c8 = gk
	c9 = gl
aH:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gm
	zz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = zz
	da = *(*int32)(unsafe.Add(a, uint32(b)+112))
	zA = Fn6577(m, da, c9, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = zA
	zB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6559(m, zB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gm
	nV = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < nV {
		goto cD
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = nW
	if nW != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
cD:
	nX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = nX
	nY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if nY == nX {
		d = l0
		e = l1
		f = b
		g = gm
		h = gg
		goto a
	}
	nZ = Fn6733(m, l0, nY, b+124)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	n0 = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < n0 {
		goto cE
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = n1
	if n1 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
cE:
	n2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n2
	if nZ == 1 {
		goto ed
	}
	n3 = 0
	if nZ != 0 {
		w = l0
		x = l1
		y = n3
		u = b
		z = n2
		A = gg
		B = n3
		goto c
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	n4 = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < n4 {
		goto cF
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = n5
	if n5 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto am
gF:
	zp = m.Env.PyObject_GetAttr(m, gf, nI)
	a = m.M
	ah = zp
	goto gG
gH:
	c6 = 0
	nL = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if nL < c6 {
		w = l0
		x = l1
		y = c6
		u = b
		z = c6
		A = nK
		B = c6
		goto c
	}
	zu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	nM = base.B2i32(nL == 0)
	c7 = zu
	goto gI
bB:
	ob = Fn6588(m, gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ob
	if ob != 0 {
		goto by
	}
	d = l0
	e = l1
	f = b
	g = 0
	h = 194
	goto a
ec:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bB
d6:
	oe = m.Env.PyErr_Occurred(m)
	a = m.M
	if oe == 0 {
		goto cG
	}
	zJ = m.G11
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)))
	zL = m.Env.PyErr_GivenExceptionMatches(m, oe, zK)
	a = m.M
	if zL != 0 {
		goto gL
	}
	of = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = of
	tV = of
	tW = 194
	goto aQ
cG:
	og = Fn6588(m, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = og
	if og != 0 {
		goto d8
	}
	ig = 194
	goto O
gL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cG
d9:
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(gs)+8))
	oh = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < oh {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = oh + 1
gM:
	oi = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < oi {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = oi + 1
gN:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gu
	gw = 3
	gx = b + 92
	oj = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < oj {
		dd = gx
		de = gw
		goto ak
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = ok
	if ok != 0 {
		dd = gx
		de = gw
		goto ak
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
	dd = gx
	de = gw
	goto ak
ea:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = os
	if dg == 0 {
		goto aI
	}
	ot = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < ot {
		goto aI
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ou
	if ou != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	al = l0
	ay = b
	goto e
d0:
	ar = zU
	goto d1
d3:
	bd = *(*int32)(unsafe.Add(a, uint32(gA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < oz {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = oz + 1
gO:
	oA = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < oA {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = oA + 1
gP:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gB
	gD = 1
	gE = b + 92
	oB = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < oB {
		bV = bd
		dh = gD
		di = gE
		goto aj
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = oC
	if oC != 0 {
		bV = bd
		dh = gD
		di = gE
		goto aj
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
	bV = bd
	dh = gD
	di = gE
	goto aj
dT:
	gT = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	o8 = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < o8 {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = o8 + 1
gQ:
	o9 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < o9 {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(gU))) = o9 + 1
gR:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gU
	gW = 1
	gX = b + 92
	pa = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < pa {
		dk = gW
		dl = gX
		goto ai
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = pb
	if pb != 0 {
		dk = gW
		dl = gX
		goto ai
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
	dk = gW
	dl = gX
	goto ai
dU:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = be
	Fn6608(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	az = b
	goto g
dP:
	pm = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < pm {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = pm + 1
gS:
	g5 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	pn = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < pn {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(g5))) = pn + 1
gT:
	Au = m.Env.PyException_GetTraceback(m, aT)
	a = m.M
	j = aT
	k = g5
	l = Au
	goto dQ
bh:
	if pp == 0 {
		goto gU
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(pp)+12))
	if Aw != 0 {
		Ax = Fn6589(m, dn, g6)
		a = m.M
		bY = Ax
		goto bi
	}
gU:
	Ay = Fn6590(m, dn, g6)
	a = m.M
	bY = Ay
	goto bi
dR:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	pu = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < pu {
		goto cH
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = pv
	if pv != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	pw = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < pw {
		px = g8
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = pw + 1
	Az = *(*int32)(unsafe.Add(a, uint32(b)+120))
	px = Az
gV:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = px
	py = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < py {
		goto cI
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = pz
	if pz != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
cI:
	pA = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[3])))
	ha = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[16])))
	AB = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, AA, ha, AB)
	a = m.M
	if bZ == 0 {
		goto gW
	}
	pB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < pB {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = pB + 1
gX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bZ
	pF = bZ
	goto a7
gW:
	pC = m.Env.PyErr_Occurred(m)
	a = m.M
	if pC == 0 {
		goto cJ
	}
	AC = m.G11
	AD = *(*int32)(unsafe.Add(a, uint32(AC)))
	AE = m.Env.PyErr_GivenExceptionMatches(m, pC, AD)
	a = m.M
	if AE != 0 {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto ah
cJ:
	hb = Fn6588(m, ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hb
	if hb != 0 {
		pF = hb
		goto a7
	}
	goto ah
gY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cJ
du:
	AU = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[40])))
	if dp == 0 {
		goto gZ
	}
	AV = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, b0, pS)
	a = m.M
	X = AV
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	if X != 0 {
		goto g1
	}
	C = j
	D = k
	v = i
	E = l
	P = 212
	goto d
dv:
	AI = m.Env.PyObject_GetAttr(m, b0, pK)
	a = m.M
	W = AI
	goto dw
r:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bg
	if bg != 0 {
		goto dA
	}
	C = j
	D = k
	v = i
	E = l
	P = 199
	goto d
g2:
	pQ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if pO != 0 {
		goto g3
	}
	pR = pQ
g4:
	AT = m.Env.PyLong_FromLong(m, pR+1)
	a = m.M
	bg = AT
	goto r
dx:
	AQ = m.G35
	if pM != AQ {
		goto g5
	}
	Eg = *(*float64)(unsafe.Add(a, uint32(W)+8))
	AR = m.Env.PyFloat_FromDouble(m, base.F64_add(Eg, float64(1)))
	a = m.M
	bg = AR
	goto r
dy:
	pO = hf & 2
	pP = int32(uint32(hf) >> 3)
	if pP == 1 {
		goto g2
	}
	if pP != 2 {
		goto g6
	}
	Eo = int64(*(*uint32)(unsafe.Add(a, uint32(W)+16)))
	Ep = int64(*(*uint32)(unsafe.Add(a, uint32(W)+12)))
	un = Eo<<30 | Ep
	if pO != 0 {
		goto g7
	}
	uo = un
g8:
	AL = m.Env.PyLong_FromLongLong(m, uo+1)
	a = m.M
	bg = AL
	goto r
g6:
	AM = m.G36
	AN = *(*int32)(unsafe.Add(a, uint32(AM)+48))
	AO = *(*int32)(unsafe.Add(a, uint32(AN)))
	AP = m.T0[AO].(func(*base.Module, int32, int32) int32)(m, W, b1)
	a = m.M
	bg = AP
	goto r
g7:
	uo = 0 - un
	goto g8
g5:
	AS = m.Env.PyNumber_InPlaceAdd(m, W, b1)
	a = m.M
	bg = AS
	goto r
g3:
	pR = 0 - pQ
	goto g4
gZ:
	AW = m.Env.PyObject_GetAttr(m, b0, pS)
	a = m.M
	X = AW
	goto g0
g1:
	pT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	AX = m.G36
	AY = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[6])))
	if pT != AX {
		goto g9
	}
	hg = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if hg&1 == 0 {
		goto ha
	}
	pU = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < pU {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = pU + 1
hb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
hc:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+120))
	pZ = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < pZ {
		goto cK
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = p0
	if p0 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
cK:
	p1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p1
	A8 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[40])))
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	A9 = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(A9)+76))
	if p4 == p1 {
		goto hd
	}
	Ba = m.T0[p4].(func(*base.Module, int32, int32, int32) int32)(m, hi, p2, p3)
	a = m.M
	p5 = Ba
he:
	if 0 <= p5 {
		goto hf
	}
	n = j
	o = k
	p = i
	q = l
	r = 212
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	if bh != 0 {
		goto hc
	}
	n = j
	o = k
	p = i
	q = l
	r = 212
	goto b
hg:
	pX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if pV != 0 {
		goto hh
	}
	pY = pX
hi:
	A7 = m.Env.PyLong_FromLong(m, pY+1)
	a = m.M
	bh = A7
	goto s
g9:
	A4 = m.G35
	if pT != A4 {
		goto hj
	}
	Eh = *(*float64)(unsafe.Add(a, uint32(X)+8))
	A5 = m.Env.PyFloat_FromDouble(m, base.F64_add(Eh, float64(1)))
	a = m.M
	bh = A5
	goto s
ha:
	pV = hg & 2
	pW = int32(uint32(hg) >> 3)
	if pW == 1 {
		goto hg
	}
	if pW != 2 {
		goto hk
	}
	Eq = int64(*(*uint32)(unsafe.Add(a, uint32(X)+16)))
	Er = int64(*(*uint32)(unsafe.Add(a, uint32(X)+12)))
	up = Eq<<30 | Er
	if pV != 0 {
		goto hl
	}
	uq = up
hm:
	AZ = m.Env.PyLong_FromLongLong(m, uq+1)
	a = m.M
	bh = AZ
	goto s
hk:
	A0 = m.G36
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)+48))
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)))
	A3 = m.T0[A2].(func(*base.Module, int32, int32) int32)(m, X, b2)
	a = m.M
	bh = A3
	goto s
hl:
	uq = 0 - up
	goto hm
hj:
	A6 = m.Env.PyNumber_InPlaceAdd(m, X, b2)
	a = m.M
	bh = A6
	goto s
hh:
	pY = 0 - pX
	goto hi
hd:
	Bb = m.Env.PyObject_SetAttr(m, hi, p2, p3)
	a = m.M
	p5 = Bb
	goto he
hf:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p6 = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < p6 {
		goto cL
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = p7
	if p7 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dq
	p8 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < p8 {
		p9 = dq
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = p8 + 1
	Bc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	p9 = Bc
hn:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p9
	Bd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Bd
	Be = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[41])))
	qa = 0
	qb = m.Env.PyObject_VectorcallMethod(m, Bf, b+92, int32(-2147483646), qa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = qb
	dr = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dr == qa {
		b3 = qb
		goto ho
	}
	qc = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < qc {
		goto cM
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = qd
	if qd != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
cM:
	Bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b3 = Bg
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if b3 == 0 {
		C = j
		D = k
		v = i
		E = l
		P = 213
		goto d
	}
	qe = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < qe {
		goto cN
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = qf
	if qf != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cN:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hk
	qg = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[3])))
	hl = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[15])))
	Bi = *(*int32)(unsafe.Add(a, uint32(hl)+12))
	ds = m.Env.X_PyDict_GetItem_KnownHash(m, Bh, hl, Bi)
	a = m.M
	if ds == hk {
		goto hp
	}
	qh = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < qh {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = qh + 1
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ds
hr:
	qk = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[3])))
	hm = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[14])))
	Bn = *(*int32)(unsafe.Add(a, uint32(hm)+12))
	dt = m.Env.X_PyDict_GetItem_KnownHash(m, Bm, hm, Bn)
	a = m.M
	if dt == 0 {
		goto hs
	}
	ql = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < ql {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = ql + 1
ht:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
hu:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Br = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	Bs = m.G43
	if Br != Bs {
		du = -2147483646
		dv = b + 96
		goto aJ
	}
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(hn)+8))
	qo = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < qo {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(ho))) = qo + 1
hv:
	qp = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < qp {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(hp))) = qp + 1
hw:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hp
	hr = 3
	hs = b + 92
	qq = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < qq {
		du = hr
		dv = hs
		goto aJ
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = qr
	if qr != 0 {
		du = hr
		dv = hs
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
	du = hr
	dv = hs
aJ:
	Bt = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Bt
	Bu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Bu
	Bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Bv
	Bw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Bx = Fn6577(m, Bw, dv, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Bx
	dw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dw == 0 {
		goto aK
	}
	qs = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < qs {
		goto aK
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = qt
	if qt != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ht = *(*int32)(unsafe.Add(a, uint32(b)+116))
	qu = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < qu {
		goto cO
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = qv
	if qv != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	qw = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < qw {
		goto cP
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = qx
	if qx != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	qy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if qy != 0 {
		goto hx
	}
	n = j
	o = k
	p = i
	q = l
	r = 214
	goto b
hp:
	qi = m.Env.PyErr_Occurred(m)
	a = m.M
	if qi == 0 {
		goto cQ
	}
	Bj = m.G11
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)))
	Bl = m.Env.PyErr_GivenExceptionMatches(m, qi, Bk)
	a = m.M
	if Bl != 0 {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	n = j
	o = k
	p = i
	q = l
	r = 214
	goto b
cQ:
	qj = Fn6588(m, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = qj
	if qj != 0 {
		goto hr
	}
	n = j
	o = k
	p = i
	q = l
	r = 214
	goto b
hy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cQ
hs:
	qm = m.Env.PyErr_Occurred(m)
	a = m.M
	if qm == 0 {
		goto cR
	}
	Bo = m.G11
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)))
	Bq = m.Env.PyErr_GivenExceptionMatches(m, qm, Bp)
	a = m.M
	if Bq != 0 {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	n = j
	o = k
	p = i
	q = l
	r = 214
	goto b
cR:
	qn = Fn6588(m, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = qn
	if qn != 0 {
		goto hu
	}
	n = j
	o = k
	p = i
	q = l
	r = 214
	goto b
hz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cR
hx:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qy
	dG = b + 104
	aY = j
	aZ = k
	a0 = i
	a1 = l
	goto A
dB:
	BB = m.Env.PyObject_SetAttr(m, hw, qC, qD)
	a = m.M
	qF = BB
	goto dC
dD:
	BF = m.Env.PyObject_GetAttr(m, hy, qJ)
	a = m.M
	aU = BF
	goto dE
t:
	rn = 0
	*(*int32)(unsafe.Add(a, uint32(b5))) = rn
	B8 = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[33])))
	hK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B9 = *(*int32)(unsafe.Add(a, uint32(hK)+4))
	rp = *(*int32)(unsafe.Add(a, uint32(B9)+72))
	if rp == rn {
		goto hA
	}
	Ca = m.T0[rp].(func(*base.Module, int32, int32) int32)(m, hK, ro)
	a = m.M
	hL = Ca
hB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hL
	rq = 205
	if hL == 0 {
		n = j
		o = k
		p = i
		q = l
		r = rq
		goto b
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hM = m.Env.PyDict_Copy(m, Cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hM
	if hM == 0 {
		n = j
		o = k
		p = i
		q = l
		r = rq
		goto b
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	rr = Fn6622(m, Cd, Ce, hM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = rr
	rs = 205
	if rr == 0 {
		C = j
		D = k
		v = i
		E = l
		P = rs
		goto d
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	rt = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < rt {
		goto cS
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = ru
	if ru != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	hO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	rv = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < rv {
		goto cT
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = rw
	if rw != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Cf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	rx = Fn6733(m, l0, Cf, b+124)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ry = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < ry {
		goto cU
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = rz
	if rz != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if rx == 1 {
		goto hC
	}
	if rx != 0 {
		C = j
		D = k
		v = i
		E = l
		P = rs
		goto d
	}
	Cg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hQ = Cg
	H = j
	I = k
	J = i
	K = l
	goto ae
cV:
	m.Env.X_Py_Dealloc(m, rl)
	a = m.M
	b5 = rm
	goto t
bd:
	BY = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[8])))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	BZ = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	q9 = *(*int32)(unsafe.Add(a, uint32(BZ)+72))
	if q9 == 0 {
		goto hD
	}
	B0 = m.T0[q9].(func(*base.Module, int32, int32) int32)(m, hF, q8)
	a = m.M
	dA = B0
hE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dA
	hG = 203
	if dA == 0 {
		n = j
		o = k
		p = i
		q = l
		r = hG
		goto b
	}
	B2 = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[6])))
	ra = Fn6754(m, dA, B3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ra
	if ra == 0 {
		n = j
		o = k
		p = i
		q = l
		r = hG
		goto b
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	rb = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < rb {
		goto cW
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = rc
	if rc != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
cW:
	rd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = rd
	B4 = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[8])))
	rf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B5 = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	rg = *(*int32)(unsafe.Add(a, uint32(B5)+76))
	if rg == rd {
		goto hF
	}
	B6 = m.T0[rg].(func(*base.Module, int32, int32, int32) int32)(m, hI, re, rf)
	a = m.M
	rh = B6
hG:
	if rh < 0 {
		n = j
		o = k
		p = i
		q = l
		r = hG
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ri = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if ri <= 1073741823 {
		goto hH
	}
	b5 = b + 104
	goto t
dF:
	BK = m.Env.PyObject_GetAttr(m, hz, qO)
	a = m.M
	hA = BK
	goto dG
dH:
	BO = m.Env.PyObject_GetAttr(m, hB, qQ)
	a = m.M
	dx = BO
	goto dI
dM:
	q5 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if !(q5 <= 1073741823) {
		b5 = b + 116
		goto t
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = q6
	q7 = b + 116
	if q6 == 0 {
		rl = dz
		rm = q7
		goto cV
	}
	b5 = q7
	goto t
hD:
	B1 = m.Env.PyObject_GetAttr(m, hF, q8)
	a = m.M
	dA = B1
	goto hE
hF:
	B7 = m.Env.PyObject_SetAttr(m, hI, re, rf)
	a = m.M
	rh = B7
	goto hG
hH:
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = rj
	rk = b + 104
	if rj != 0 {
		b5 = rk
		goto t
	}
	rl = hJ
	rm = rk
	goto cV
hA:
	Cb = m.Env.PyObject_GetAttr(m, hK, ro)
	a = m.M
	hL = Cb
	goto hB
hC:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j
	Fn6608(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	az = b
	goto g
dh:
	Ck = m.Env.PyObject_GetAttr(m, hR, rB)
	a = m.M
	aV = Ck
	goto di
u:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	goto a3
dj:
	Dm = m.G5
	sn = *(*int32)(unsafe.Add(a, uint32(Dm)))
	if 1073741823 < sn {
		goto hI
	}
	Dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(Dn))) = sn + 1
hI:
	Do = m.G5
	h3 = Do
	goto ds
dk:
	rI = m.Env.PyErr_Occurred(m)
	a = m.M
	if rI == 0 {
		goto cX
	}
	Co = m.G11
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)))
	Cq = m.Env.PyErr_GivenExceptionMatches(m, rI, Cp)
	a = m.M
	if Cq != 0 {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	n = H
	o = I
	p = J
	q = K
	r = aW
	goto b
cX:
	hT = Fn6588(m, hS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hT
	if hT == 0 {
		n = H
		o = I
		p = J
		q = K
		r = aW
		goto b
	}
	aX = hT
	goto dm
hJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cX
dn:
	hU = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	rJ = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < rJ {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(hU))) = rJ + 1
hK:
	rK = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < rK {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(hV))) = rK + 1
hL:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hV
	hW = 1
	hX = b + 92
	rL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < rL {
		dB = hX
		dC = hW
		goto af
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = rM
	if rM != 0 {
		dB = hX
		dC = hW
		goto af
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	dB = hX
	dC = hW
	goto af
do:
	CA = m.Env.PyObject_GetAttr(m, hZ, rT)
	a = m.M
	s = CA
	goto dp
hM:
	Dl = m.Env.PyLong_FromSsize_t(m, sa+r7)
	a = m.M
	Y = Dl
	goto f
hN:
	Dk = m.Env.PyNumber_Add(m, t, s)
	a = m.M
	Y = Dk
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	n = H
	o = I
	p = J
	q = K
	r = aW
	goto b
aL:
	si = *(*int32)(unsafe.Add(a, uint32(h0)+48))
	if si == 0 {
		goto F
	}
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	if sj == 0 {
		goto F
	}
	C8 = m.G41
	sk = m.T0[sj].(func(*base.Module, int32, int32) int32)(m, t, s)
	a = m.M
	if C8 != sk {
		Y = sk
		goto f
	}
	C9 = m.G41
	sl = *(*int32)(unsafe.Add(a, uint32(C9)))
	if 1073741823 < sl {
		goto F
	}
	Da = m.G41
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(Da))) = sm
	if sm != 0 {
		goto F
	}
	Db = m.G41
	m.Env.X_Py_Dealloc(m, Db)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 43
	Dc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Dd = *(*int32)(unsafe.Add(a, uint32(Dc)+12))
	De = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Df = *(*int32)(unsafe.Add(a, uint32(De)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Df
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Dd
	Dg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 92
	Dh = m.G10
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)))
	Dj = m.Env.PyErr_Format(m, Di, Dg+123706, b+32)
	a = m.M
	goto E
aM:
	El = *(*float64)(unsafe.Add(a, uint32(s)+8))
	C7 = m.Env.PyFloat_FromDouble(m, base.F64_add(ii, El))
	a = m.M
	Y = C7
	goto f
hO:
	uj = m.Env.PyLong_AsDouble(m, t)
	a = m.M
	if base.F64_ne(uj, float64(-1)) != 0 {
		ii = uj
		goto aM
	}
	C6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if C6 != 0 {
		goto E
	}
	ii = float64(-1)
	goto aM
hP:
	ii = base.F64_convert_i32_s(sg)
	goto aM
v:
	*(*int32)(unsafe.Add(a, uint32(bi))) = b7 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	goto a3
dq:
	CX = m.G36
	if rV != CX {
		goto hN
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	CY = m.G36
	if h0 != CY {
		goto hQ
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 15 < uint32(r6) {
		goto hR
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	r7 = CZ * (1 - r6&3)
	if r7 != 0 {
		goto hS
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= r8 {
		b8 = s
		goto u
	}
	b7 = r8
	bi = s
	goto v
dr:
	CE = m.G36
	if dE != CE {
		goto hT
	}
	rW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if 15 < uint32(rW) {
		goto hU
	}
	CF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	rX = CF * (1 - rW&3)
	if rX != 0 {
		goto hV
	}
	rY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= rY {
		b8 = t
		goto u
	}
	b7 = rY
	bi = t
	goto v
hT:
	CI = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+87)))
	if CI&1 == 0 {
		goto aN
	}
	CJ = m.G35
	rZ = *(*int32)(unsafe.Add(a, uint32(CJ)+48))
	if rZ == 0 {
		goto aN
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	if r0 == 0 {
		goto aN
	}
	CK = m.T0[r0].(func(*base.Module, int32, int32) int32)(m, t, s)
	a = m.M
	Y = CK
	goto f
aO:
	Ek = *(*float64)(unsafe.Add(a, uint32(t)+8))
	CH = m.Env.PyFloat_FromDouble(m, base.F64_add(ih, Ek))
	a = m.M
	Y = CH
	goto f
hU:
	ui = m.Env.PyLong_AsDouble(m, s)
	a = m.M
	if base.F64_ne(ui, float64(-1)) != 0 {
		ih = ui
		goto aO
	}
	CG = m.Env.PyErr_Occurred(m)
	a = m.M
	if CG != 0 {
		goto E
	}
	ih = float64(-1)
	goto aO
hV:
	ih = base.F64_convert_i32_s(rX)
	goto aO
aN:
	r1 = *(*int32)(unsafe.Add(a, uint32(dE)+48))
	if r1 == 0 {
		goto G
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	if r2 == 0 {
		goto G
	}
	CL = m.G41
	r3 = m.T0[r2].(func(*base.Module, int32, int32) int32)(m, t, s)
	a = m.M
	if CL != r3 {
		Y = r3
		goto f
	}
	CM = m.G41
	r4 = *(*int32)(unsafe.Add(a, uint32(CM)))
	if 1073741823 < r4 {
		goto G
	}
	CN = m.G41
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(CN))) = r5
	if r5 != 0 {
		goto G
	}
	CO = m.G41
	m.Env.X_Py_Dealloc(m, CO)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 43
	CP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)+12))
	CR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	CS = *(*int32)(unsafe.Add(a, uint32(CR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = CS
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = CQ
	CT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 92
	CU = m.G10
	CV = *(*int32)(unsafe.Add(a, uint32(CU)))
	CW = m.Env.PyErr_Format(m, CV, CT+123706, b+16)
	a = m.M
	goto E
hQ:
	C4 = m.G35
	if h0 != C4 {
		goto aL
	}
	sf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 15 < uint32(sf) {
		goto hO
	}
	C5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	sg = C5 * (1 - sf&3)
	if sg != 0 {
		goto hP
	}
	sh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= sh {
		b8 = s
		goto u
	}
	b7 = sh
	bi = s
	goto v
cY:
	C2 = m.G36
	sd = *(*int32)(unsafe.Add(a, uint32(C2)+48))
	if sd == 0 {
		goto aL
	}
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	if se == 0 {
		goto aL
	}
	C3 = m.T0[se].(func(*base.Module, int32, int32) int32)(m, t, s)
	a = m.M
	Y = C3
	goto f
hR:
	C1 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if C1&1 == 0 {
		goto cY
	}
	sc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= sc {
		b8 = t
		goto u
	}
	b7 = sc
	bi = t
	goto v
hS:
	r9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if 15 < uint32(r9) {
		goto cY
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	sa = C0 * (1 - r9&3)
	if sa != 0 {
		goto hM
	}
	sb = *(*int32)(unsafe.Add(a, uint32(t)))
	if sb < 1073741824 {
		b7 = sb
		bi = t
		goto v
	}
	b8 = t
	goto u
dt:
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	sv = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < sv {
		dF = h5
		sw = h6
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(h6))) = sv + 1
	Dq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Dr = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dF = Dr
	sw = Dq
hW:
	*(*int32)(unsafe.Add(a, uint32(dF)+16)) = sw
	Ds = m.G5
	sx = *(*int32)(unsafe.Add(a, uint32(Ds)))
	if 1073741823 < sx {
		goto hX
	}
	Dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(Dt))) = sx + 1
hX:
	Du = m.G5
	*(*int32)(unsafe.Add(a, uint32(dF)+20)) = Du
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	sy = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < sy {
		h8 = dF
		sz = h7
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(h7))) = sy + 1
	Dv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Dw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	h8 = Dw
	sz = Dv
hY:
	*(*int32)(unsafe.Add(a, uint32(h8)+24)) = sz
	Dx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Dy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Dz = m.Env.PyObject_SetItem(m, Dx, Dy, h8)
	a = m.M
	if !(0 <= Dz) {
		n = H
		o = I
		p = J
		q = K
		r = 209
		goto b
	}
	h9 = b + 120
	ia = *(*int32)(unsafe.Add(a, uint32(b)+120))
	sA = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < sA {
		dG = h9
		aY = H
		aZ = I
		a0 = J
		a1 = K
		goto A
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = sB
	if sB != 0 {
		dG = h9
		aY = H
		aZ = I
		a0 = J
		a1 = K
		goto A
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
	dG = h9
	aY = H
	aZ = I
	a0 = J
	a1 = K
	goto A
df:
	DF = m.G1
	DG = m.Env.Py_EnterRecursiveCall(m, DF+19374)
	a = m.M
	if DG != 0 {
		goto cZ
	}
	s0 = m.T0[sZ].(func(*base.Module, int32, int32, int32) int32)(m, v, dM, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if s0 != 0 {
		a2 = s0
		goto aX
	}
	DH = m.Env.PyErr_Occurred(m)
	a = m.M
	if DH != 0 {
		goto cZ
	}
	DI = m.G1
	DJ = m.G12
	DK = *(*int32)(unsafe.Add(a, uint32(DJ)))
	m.Env.PyErr_SetString(m, DK, DI+55649)
	a = m.M
cZ:
	a2 = 0
	goto aX
dg:
	DM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = DM
	ta = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ta
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = C
	DN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = DN
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ta
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = E
	DO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = DO
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	az = b
	goto g
dd:
	DT = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	ic = DT
	goto de
da:
	D1 = m.G1
	D2 = m.Env.Py_EnterRecursiveCall(m, D1+19374)
	a = m.M
	if D2 != 0 {
		goto c0
	}
	tE = m.T0[tD].(func(*base.Module, int32, int32, int32) int32)(m, Q, tC, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if tE != 0 {
		a3 = tE
		goto aR
	}
	D3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if D3 != 0 {
		goto c0
	}
	D4 = m.G1
	D5 = m.G12
	D6 = *(*int32)(unsafe.Add(a, uint32(D5)))
	m.Env.PyErr_SetString(m, D6, D4+55649)
	a = m.M
c0:
	a3 = 0
	goto aR
db:
	*(*int64)(unsafe.Add(a, uint32(ak)+52)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if dT == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 0
	tM = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < tM {
		goto aP
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = tN
	if tN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = 6
	az = N
	goto g
c9:
	dW = *(*int32)(unsafe.Add(a, uint32(R)+124))
	tR = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < tR {
		tS = dV
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = tR + 1
	Eb = *(*int32)(unsafe.Add(a, uint32(cf)+48))
	tS = Eb
hZ:
	*(*int32)(unsafe.Add(a, uint32(R)+124)) = tS
	if dW == 0 {
		al = au
		ay = R
		goto e
	}
	tT = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < tT {
		al = au
		ay = R
		goto e
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = tU
	if tU != 0 {
		al = au
		ay = R
		goto e
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	al = au
	ay = R
	goto e
}
func Fn8778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dF, sW, b, it, dG, iu, sX, iv, iw, cL, sY, sZ, ix, iy, iz, iA int32
	var iB, iC, c, fL, iD, iE, s0, iF, iG, s1, s2, s3, s4, bg, iH, s5 int32
	var s6, co, fM, iI, iJ, iK, s7, s8, s9, ta, tb, tc, td, te, tf, fN int32
	var iL, tg, th, fO, ti, fP, iM, tj, tk, iN, iO, tl, bC, fQ, fR, iP int32
	var iQ, dH, tm, iR, iS, tn, to, tp, tq, cp, iT, tr, ts, cM, ar, iU int32
	var iV, dI, tt, iW, iX, tu, tv, tw, tx, cq, iY, iZ, ax, ty, tz, fS int32
	var ay, i0, i1, h, j, i2, tA, fT, tB, cN, i3, i4, tC, tD, tE, i5 int32
	var fU, cO, i6, i7, i8, i9, bD, ja, tF, i, jb, f, aM, jc, cP, aZ int32
	var tG, jd, tH, tI, dJ, je, tJ, tK, tL, tM, bh, jf, tN, tO, fV, tP int32
	var jg, tQ, jh, tR, tS, aG, tT, ji, jj, jk, tU, tV, jl, jm, jn, jo int32
	var fW, tW, tX, jp, tY, tZ, fX, dK, dL, jq, dM, cQ, cR, t0, E, K int32
	var g, F, B, d, e, S, bi, t1, t2, jr, t3, fY, js, fZ, jt, f0 int32
	var ju, dN, f1, jv, t4, t5, t6, jw, jx, jy, t7, cr, jz, t8, t9, ua int32
	var ub, uc, ud, ue, jA, jB, jC, uf, jD, ug, jE, uh, ui, aH, jF, uj int32
	var uk, ul, um, jG, jH, jI, jJ, jK, un, jL, uo, jM, up, uq, az, f2 int32
	var f3, jN, ur, us, jO, jP, jQ, dO, ut, jR, uu, f4, dP, dQ, dR, jS int32
	var dS, O, cS, jT, jU, a0, jV, Q, bj, bk, bl, uv, uw, jW, ux, f5 int32
	var jX, f6, jY, jZ, f7, dT, f8, j0, uy, uz, uA, j1, j2, j3, dU, J int32
	var j4, j5, cT, uB, f9, bE, uC, j6, ga, j7, gb, j8, uD, bF, bG, bH int32
	var uE, uF, uG, j9, uH, uI, a1, uJ, cs, uK, uL, uM, uN, uO, ka, gc int32
	var kb, kc, gd, kd, ke, kf, uP, kg, kh, ki, kj, kk, kl, km, kn, ko int32
	var uQ, uR, uS, ge, uT, kp, kq, uU, dV, uV, uW, dW, gf, kr, ks, bI int32
	var kt, uX, ku, kv, uY, uZ, u0, T, ct, kw, kx, ky, u1, u2, kz, kA int32
	var dX, kB, u3, kC, dY, kD, kE, cU, u4, u5, u6, u7, gg, kF, kG, u8 int32
	var u9, va, cV, kH, cW, kI, gh, gi, kJ, kK, aA, kL, kM, gj, vb, gk int32
	var cu, cX, kN, kO, kP, gl, vc, vd, ve, kQ, kR, R, aB, kS, kT, kU int32
	var kV, kW, vf, vg, vh, vi, kX, kY, kZ, k0, vj, vk, vl, k1, k2, k3 int32
	var k4, gm, bm, k5, k6, vm, dZ, k7, vn, vo, vp, vq, k8, vr, k9, vs int32
	var vt, ab, gn, vu, gp, la, lb, vv, vw, vx, vy, vz, vA, vB, vC, vD int32
	var vE, vF, cY, vG, bJ, gq, lc, gr, vH, ld, vI, vJ, vK, vL, vM, vN int32
	var vO, vP, vQ, vR, vS, cZ, bK, vT, d0, le, vU, vV, vW, vX, lf, vY int32
	var lg, vZ, v0, ac, gs, v1, lh, li, v2, v3, v4, v5, v6, v7, v8, v9 int32
	var wa, wb, wc, d1, wd, d2, gt, lj, aI, gu, we, lk, wf, wg, wh, wi int32
	var wj, wk, wl, wm, wn, wo, wp, c0, bL, wq, wr, ll, lm, ws, wt, wu int32
	var wv, d3, d4, d5, d6, ln, lo, a2, lp, lq, lr, ls, lt, lu, lv, lw int32
	var lx, d7, ly, ww, wx, lz, lA, G, H, I, C, wy, d8, lB, wz, wA int32
	var wB, wC, lC, wD, lD, wE, wF, ad, bn, gv, wG, gw, lE, lF, wH, wI int32
	var wJ, wK, wL, wM, wN, wO, wP, wQ, wR, c1, wS, gx, bM, lG, wT, lH int32
	var wU, lI, wV, wW, ae, gy, wX, gz, lJ, lK, wY, wZ, w0, w1, w2, w3 int32
	var w4, w5, w6, w7, w8, c2, w9, gA, d9, lL, xa, ea, lM, xb, xc, xd int32
	var xe, lN, xf, lO, xg, xh, af, gB, xi, lP, lQ, xj, xk, xl, xm, xn int32
	var xo, xp, xq, xr, xs, xt, eb, xu, ec, gC, lR, aN, lS, lT, xv, xw int32
	var xx, gD, gE, gF, gG, lU, N, lV, lW, lX, gH, lY, lZ, l3, l4, xy int32
	var xz, xA, xB, l5, l6, l7, gI, l8, gJ, xC, xD, bo, l9, xE, xF, ma int32
	var xG, xH, gK, mb, mc, md, me, gL, mf, mg, xI, xJ, xK, c3, mh, c4 int32
	var gM, xL, mi, xM, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, c5, mj int32
	var bN, xX, mk, xY, ml, xZ, x0, bO, c6, mm, mn, as, mo, mp, gN, x1 int32
	var mq, mr, x2, x3, x4, x5, x6, x7, x8, x9, ya, yb, yc, ed, yd, ee int32
	var gO, ms, aO, mt, ye, yf, mu, mv, yg, yh, yi, ef, gP, gQ, gR, mw int32
	var gS, mx, my, mz, mA, eg, yj, mB, yk, yl, c7, gT, gU, gV, mC, mD int32
	var mE, mF, cv, cw, cx, cy, cz, bp, bq, br, bs, bt, bu, mG, D, aJ int32
	var mH, mI, c8, ym, gW, bP, yn, mJ, gX, mK, gY, mL, yo, bQ, bR, bS int32
	var yp, yq, yr, mM, ys, yt, U, gZ, yu, yv, yw, mN, yx, mO, yy, mP int32
	var mQ, g0, mR, mS, g1, mT, mU, mV, yz, yA, mW, mX, mY, mZ, m0, m1 int32
	var m2, m3, m4, yB, yC, yD, g2, yE, m5, m6, yF, eh, yG, yH, ei, g3 int32
	var m7, yI, yJ, m8, yK, m9, yL, yM, na, yN, yO, yP, yQ, yR, cA, nb int32
	var nc, yS, yT, yU, yV, yW, yX, yY, nd, ne, nf, ng, g4, cB, a3, yZ int32
	var y0, y1, y2, y3, g5, nh, ni, cC, nj, nk, nl, y4, nm, y5, nn, y6 int32
	var y7, aC, no, np, y8, y9, bT, nq, g6, nr, ns, nt, g7, nu, nv, za int32
	var zb, zc, zd, g8, ze, nw, nx, zf, ej, zg, g9, ek, ny, zh, zi, zj int32
	var zk, zl, nz, nA, nB, zm, ha, zn, c9, nC, nD, zo, zp, zq, nE, hb int32
	var da, nF, nG, nH, nI, zr, nJ, zs, nK, zt, zu, aD, nL, nM, zv, zw int32
	var bU, nN, hc, nO, nP, nQ, aP, nR, nS, nT, zx, hd, zy, db, he, nU int32
	var nV, zz, zA, zB, nW, el, nX, zC, em, dc, nY, zD, zE, zF, zG, nZ int32
	var n0, n1, zH, en, n2, zI, zJ, zK, zL, n3, zM, n4, zN, zO, ag, hf int32
	var zP, hg, n5, n6, zQ, zR, zS, zT, zU, zV, zW, zX, zY, zZ, z0, dd int32
	var z1, hh, bV, n7, z2, n8, hi, z3, n9, z4, z5, ah, hj, z6, oa, z7 int32
	var z8, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, Ah, de, bW, ob, oc, Ai, eo int32
	var od, Aj, Ak, Al, Am, oe, An, of, Ao, Ap, ai, hk, Aq, og, oh, Ar int32
	var As, At, Au, Av, Aw, Ax, Ay, Az, AA, AB, ep, AC, eq, hl, oi, aQ int32
	var AD, AE, oj, ok, AF, AG, AH, er, hm, hn, ho, ol, om, on, oo, op int32
	var oq, or, os, df, ot, es, ou, AI, AJ, AK, et, ov, ow, bX, bY, hp int32
	var hq, hr, ox, bZ, oy, eu, oz, AL, AM, AN, ev, oA, oB, oC, b0, AO int32
	var AP, AQ, AR, oD, oE, oF, AS, oG, hs, oH, oI, V, W, b1, oJ, AT int32
	var oK, oL, AU, AV, AW, dg, P, oM, oN, oO, oP, AX, AY, oQ, oR, ew int32
	var oS, AZ, oT, ex, oU, oV, dh, A0, A1, A2, A3, ht, oW, oX, A4, A5 int32
	var A6, di, oY, dj, oZ, dk, dl, o0, o1, aE, o2, o3, A7, hu, ey, hv int32
	var A8, A9, o4, o5, L, aF, o6, o7, o8, o9, pa, Ba, Bb, Bc, Bd, pb int32
	var pc, pd, pe, pf, pg, Be, hw, ph, pi, aR, Bf, Bg, Bh, Bi, pj, pk int32
	var pl, Bj, ez, pm, Bk, Bl, Bm, Bn, pn, Bo, po, Bp, Bq, aj, hx, Br int32
	var hy, pp, pq, Bs, Bt, Bu, Bv, Bw, Bx, By, Bz, BA, BB, BC, dm, BD int32
	var hz, b2, pr, hA, BE, ps, BF, BG, BH, BI, BJ, BK, BL, BM, BN, BO int32
	var BP, eA, at, BQ, eB, pt, BR, BS, BT, BU, pu, BV, pv, BW, BX, ak int32
	var hB, BY, hC, pw, px, BZ, B0, B1, B2, B3, B4, B5, B6, B7, B8, B9 int32
	var dn, Ca, eC, hD, py, hE, Cb, pz, Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj int32
	var Ck, Cl, Cm, do, eD, Cn, Co, pA, pB, Cp, Cq, Cr, Cs, eE, eF, eG int32
	var eH, pC, pD, a4, pE, pF, pG, pH, hF, pI, pJ, hG, pK, pL, pM, eI int32
	var pN, Ct, Cu, pO, eJ, pP, Cv, Cw, pQ, pR, cD, hH, pS, pT, pU, pV int32
	var pW, eK, eL, eM, eN, eO, pX, pY, pZ, eP, Cx, p0, p1, Cy, Cz, CA int32
	var hI, hJ, hK, hL, hM, p2, CB, CC, CD, CE, p3, p4, CF, CG, CH, CI int32
	var CJ, eQ, p5, CK, CL, CM, CN, p6, CO, p7, CP, CQ, al, bv, a5, hN int32
	var CR, p8, CS, CT, CU, CV, CW, CX, CY, CZ, C0, C1, C2, dp, b3, p9 int32
	var qa, C3, dq, hO, C4, C5, C6, hP, eR, C7, eS, qb, C8, C9, Da, qc int32
	var Db, qd, Dc, qe, Dd, De, am, hQ, Df, qf, qg, Dg, Dh, Di, Dj, Dk int32
	var Dl, Dm, Dn, Do, Dp, Dq, eT, Dr, eU, hR, qh, aS, qi, qj, Ds, Dt int32
	var Du, hS, hT, hU, hV, qk, hW, ql, qm, hX, qn, qo, qp, qq, eV, Dv int32
	var qr, Dw, Dx, Dy, Dz, DA, qs, DB, DC, DD, DE, eW, qt, DF, DG, DH int32
	var qu, DI, qv, DJ, qw, DK, DL, an, bw, b4, hY, DM, qx, qy, DN, DO int32
	var DP, DQ, DR, DS, DT, DU, DV, DW, DX, eX, DY, eY, hZ, qz, au, DZ int32
	var eZ, D0, D1, D2, qA, aT, D3, e0, qB, D4, D5, D6, D7, qC, D8, qD int32
	var D9, Ea, ao, h0, Eb, qE, Ec, Ed, Ee, Ef, Eg, Eh, Ei, Ej, Ek, El int32
	var Em, dr, e1, qF, qG, qH, qI, En, Eo, Ep, h1, h2, h3, h4, qJ, qK int32
	var qL, qM, qN, qO, h5, qP, qQ, ds, qR, Eq, Er, qS, Es, Et, h6, Eu int32
	var Ev, Ew, e2, qT, Ex, Ey, Ez, qU, EA, qV, EB, qW, EC, ED, ap, bx int32
	var a6, h7, EE, h8, qX, qY, EF, EG, EH, EI, EJ, EK, EL, EM, EN, EO int32
	var EP, dt, EQ, b5, h9, qZ, ER, du, ia, ES, ET, EU, ib, b6, EV, e3 int32
	var q0, EW, EX, EY, q1, EZ, q2, E0, q3, E1, E2, aq, ic, E3, q4, q5 int32
	var E4, E5, E6, E7, E8, E9, Fa, Fb, Fc, Fd, Fe, e4, Ff, e5, id, q6 int32
	var aU, q7, q8, Fg, Fh, Fi, ie, ig, ih, ii, q9, ij, ra, rb, rc, rd int32
	var re, rf, e6, rg, Fj, rh, Fk, Fl, ri, rj, ik, e7, Fm, rk, Fn, Fo int32
	var rl, rm, rn, ro, rp, Fp, il, rq, Fq, Fr, Fs, e8, by, e9, Ft, Fu int32
	var Fv, rr, av, Fw, rs, Fx, rt, Fy, Fz, bz, ru, fa, rv, FA, rw, rx int32
	var b7, FB, FC, ry, rz, rA, rB, bA, rC, rD, FD, dv, FE, FF, FG, FH int32
	var FI, cE, rE, rF, im, cF, dw, rG, rH, rI, rJ, rK, rL, rM, rN, rO int32
	var FJ, dx, rP, FK, FL, FM, in, b8, rQ, rR, rS, FN, FO, rT, FP, FQ int32
	var io, rU, rV, rW, rX, ip, rY, rZ, r0, r1, dy, b9, ca, a7, a8, a9 int32
	var FR, r2, FS, FT, iq, aK, aL, r3, X, Y, Z, aa, r4, r5, r6, r7 int32
	var r8, bB, cb, cc, ba, ir, r9, sa, sb, aV, aW, aX, aY, bb, bc, bd int32
	var be, bf, dz, dA, dB, dC, dD, dE, sc, sd, se, sf, is, cG, cH, cI int32
	var cJ, aw, k, n, o, l, p, q, r, s, t, u, v, w, x, y int32
	var z, A, fb, sg, sh, fc, si, sj, fd, sk, sl, fe, sm, sn, so, sp int32
	var sq, sr, ss, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int32
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH int32
	var st, su, fI, cd, fJ, cK, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var sv, sw, sx, sy, sz, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK int32
	var sL, sM, sN, sO, sP, sQ, sR, sS int32
	var sT, FU, FV, sU, sV, fK int64
	var FW float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sY, s3, tp, tw, tL, ua, u0, u7, va, vl, vp, vW, wB, xd, yU, zK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = Al, AW, A3, A6, Bm, BT, CA, CM, Da, DH, D6, Ez, EY, FB
	dF = 0
	sW = m.G0
	b = sW - 528
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dF
	it = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[43])))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[44])))
	if iu < 1 {
		goto aB
	}
	sX = *(*int32)(unsafe.Add(a, uint32(dG)+16))
	if sX != 16 {
		goto aB
	}
	iv = m.G1
	iw = iu + -1
	*(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[44]))) = iw
	cL = *(*int32)(unsafe.Add(a, uint32(iv+961236+iw<<2)+1872))
	sT = 0
	*(*int64)(unsafe.Add(a, uint32(cL)+8)) = sT
	*(*int64)(unsafe.Add(a, uint32(cL))) = sT
	sY = m.Env.PyObject_Init(m, cL, dG)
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
	s0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(s0)+20))
	if iF != 0 {
		goto dr
	}
	iG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = iG + 11403
	s1 = m.G15
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	s3 = m.Env.PyErr_Format(m, s2, iG+76954, b)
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
	sg = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < sg {
		goto w
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = sh
	if sh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
w:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if fc == 0 {
		goto x
	}
	si = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < si {
		goto x
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = sj
	if sj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
x:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+508))
	if fd == 0 {
		goto y
	}
	sk = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < sk {
		goto y
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = sl
	if sl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
y:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if fe == 0 {
		goto z
	}
	sm = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < sm {
		goto z
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = sn
	if sn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	so = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < so {
		goto A
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = sp
	if sp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if l == 0 {
		goto B
	}
	sq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < sq {
		goto B
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = sr
	if sr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	ss = m.G1
	Fn8628(m, ss+20040, p, ss+775)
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
	st = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < st {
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
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = su
	if su != 0 {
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
	sv = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < sv {
		goto D
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = sw
	if sw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
D:
	if cn == 0 {
		goto E
	}
	sx = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < sx {
		goto E
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = sy
	if sy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
E:
	if cm == 0 {
		goto F
	}
	sz = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < sz {
		goto F
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = sA
	if sA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
F:
	if cl == 0 {
		goto G
	}
	sB = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < sB {
		goto G
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = sC
	if sC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
G:
	if ck == 0 {
		goto H
	}
	sD = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < sD {
		goto H
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = sE
	if sE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
H:
	if cj == 0 {
		goto I
	}
	sF = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < sF {
		goto I
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = sG
	if sG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
I:
	if ci == 0 {
		goto J
	}
	sH = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < sH {
		goto J
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = sI
	if sI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
J:
	if cd == 0 {
		goto K
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < sJ {
		goto K
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = sK
	if sK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
K:
	if ch == 0 {
		goto L
	}
	sL = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < sL {
		goto L
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = sM
	if sM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
L:
	if cg == 0 {
		goto M
	}
	sN = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < sN {
		goto M
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = sO
	if sO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
M:
	if cf == 0 {
		goto N
	}
	sP = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < sP {
		goto N
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = sQ
	if sQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
N:
	sR = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < sR {
		goto aD
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = sS
	if sS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aD:
	m.G0 = fI + 528
	return fJ
aB:
	sZ = *(*int32)(unsafe.Add(a, uint32(dG)+152))
	ix = m.T0[sZ].(func(*base.Module, int32, int32) int32)(m, dG, 0)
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
	s4 = m.G5
	if iF == s4 {
		goto dt
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	s5 = m.G36
	s6 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[45])))
	if iH != s5 {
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
	tm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(tm)+20))
	if iR != 0 {
		goto dw
	}
	iS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = iS + 11403
	tn = m.G15
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	tp = m.Env.PyErr_Format(m, to, iS+76954, b+416)
	a = m.M
	cH = c
	cI = dH
	cJ = 151
	goto o
O:
	i2 = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[46])))
	fT = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[47])))
	tB = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, tA, fT, tB)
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
	tF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = tF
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
	tl = m.Env.PyLong_FromLong(m, iO+1)
	a = m.M
	bC = tl
	goto p
dt:
	tf = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[48])))
	iL = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < iL {
		fO = fN
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = iL + 1
	tg = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[48])))
	fO = th
dG:
	ti = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[49])))
	iM = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < iM {
		h = fO
		j = fP
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = iM + 1
	tj = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[49])))
	h = fO
	j = tk
	goto O
du:
	tc = m.G35
	if iH != tc {
		goto dH
	}
	FW = *(*float64)(unsafe.Add(a, uint32(bg)+8))
	td = m.Env.PyFloat_FromDouble(m, base.F64_add(FW, float64(1)))
	a = m.M
	bC = td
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
	FU = int64(*(*uint32)(unsafe.Add(a, uint32(bg)+16)))
	FV = int64(*(*uint32)(unsafe.Add(a, uint32(bg)+12)))
	sU = FU<<30 | FV
	if iJ != 0 {
		goto dJ
	}
	sV = sU
dK:
	s7 = m.Env.PyLong_FromLongLong(m, sV+1)
	a = m.M
	bC = s7
	goto p
dI:
	s8 = m.G36
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+48))
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	tb = m.T0[ta].(func(*base.Module, int32, int32) int32)(m, bg, co)
	a = m.M
	bC = tb
	goto p
dJ:
	sV = 0 - sU
	goto dK
dH:
	te = m.Env.PyNumber_InPlaceAdd(m, bg, co)
	a = m.M
	bC = te
	goto p
dE:
	iO = 0 - iN
	goto dF
dw:
	tq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cp = Fn8779(m, iR, tq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cp
	iT = 151
	if cp == 0 {
		cH = c
		cI = dH
		cJ = iT
		goto o
	}
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[50])))
	cM = m.Env.PyNumber_Add(m, ts, cp)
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
	tt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(tt)+20))
	if iW != 0 {
		goto dL
	}
	iX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = iX + 11403
	tu = m.G15
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	tw = m.Env.PyErr_Format(m, tv, iX+76954, b+432)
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
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[51])))
	fS = m.Env.PyNumber_Add(m, tz, cq)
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
	tx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cq = Fn8779(m, iW, tx)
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
	sf = 0
	k = sf
	n = sc
	o = c
	l = sd
	p = se
	q = h
	r = j
	s = sf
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
	dz = r9
	dA = sa
	dB = sb
	dC = 0
	dD = bT
	dE = d
	goto q
Q:
	r9 = 0
	sa = g7
	sb = ir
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
	k = r4
	n = bB
	o = c
	l = r5
	p = r6
	q = h
	r = j
	s = r7
	t = r8
	u = bB
	v = bB
	w = bB
	x = bB
	y = bB
	z = bB
	A = bB
	goto a
b:
	r4 = X
	r5 = Y
	r6 = Z
	r7 = aa
	r8 = 0
	goto aN
c:
	r3 = 0
	X = r3
	Y = r3
	Z = aK
	aa = aL
	goto b
dP:
	*(*int32)(unsafe.Add(a, uint32(dy)+16)) = ip
	FR = m.G30
	r2 = *(*int32)(unsafe.Add(a, uint32(FR)))
	if 1073741823 < r2 {
		goto dQ
	}
	FS = m.G30
	*(*int32)(unsafe.Add(a, uint32(FS))) = r2 + 1
dQ:
	FT = m.G30
	*(*int32)(unsafe.Add(a, uint32(dy)+20)) = FT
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
	p2 = *(*int32)(unsafe.Add(a, uint32(bD)+84))
	if p2&33554432 == 0 {
		goto dR
	}
	CB = m.G31
	if l1 == CB {
		goto aO
	}
	CC = m.G30
	if l1 == CC {
		goto aO
	}
	CD = m.G5
	if l1 != CD {
		goto dS
	}
aO:
	CE = m.G31
	ro = base.B2i32(l1 == CE)
dT:
	if ro != 0 {
		goto dU
	}
	rp = 0
	Fp = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[52])))
	rq = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < rq {
		cb = il
		cc = rp
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(il))) = rq + 1
	Fq = m.G1
	Fr = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[52])))
	cb = Fr
	cc = rp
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
	tC = m.G11
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	tE = m.Env.PyErr_GivenExceptionMatches(m, i4, tD)
	a = m.M
	if tE != 0 {
		goto dW
	}
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = i5
	b9 = i5
	ca = 156
	goto j
aP:
	fU = Fn8635(m, fT)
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
	tG = m.G31
	jd = *(*int32)(unsafe.Add(a, uint32(tG)))
	if 1073741823 < jd {
		goto dX
	}
	tH = m.G31
	*(*int32)(unsafe.Add(a, uint32(tH))) = jd + 1
dX:
	tI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(tI)+12))
	if dJ == 0 {
		je = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = je + 29199
		tJ = m.G15
		tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
		tL = m.Env.PyErr_Format(m, tK, je+76954, b+112)
		a = m.M
		tM = m.G31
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
		x = tM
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
	tN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+12))
	fV = tO
dY:
	tP = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[53])))
	tQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(tQ)+72))
	if jh == 0 {
		goto dZ
	}
	tR = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, l1, jg)
	a = m.M
	aG = tR
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = aG
	tT = m.G31
	ji = 0
	jj = 162
	if aG == ji {
		is = tT
		goto P
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	tU = m.G20
	if jk == tU {
		goto d1
	}
	tV = m.G21
	if jk != tV {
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
	t0 = m.G31
	E = cR
	K = cR
	g = cR
	F = cR
	B = t0
	d = cP
	e = fV
	S = dM
e:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if cQ != 0 {
		goto d4
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	t2 = m.G20
	jr = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if t1 != t2 {
		goto d5
	}
	if jr <= S {
		goto s
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(t3+S<<2)))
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
	ym = *(*int32)(unsafe.Add(a, uint32(c8)+92))
	gW = ym
d7:
	bP = *(*int32)(unsafe.Add(a, uint32(gW)))
	if bP == 0 {
		goto d8
	}
	yn = m.G5
	if bP != yn {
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
	yp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(yp)+87)))
	if yq&16 == 0 {
		goto aS
	}
	yr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mM = *(*int32)(unsafe.Add(a, uint32(yr)+72))
	if mM == 0 {
		goto aS
	}
	ys = m.T0[mM].(func(*base.Module, int32, int32) int32)(m, l1, D)
	a = m.M
	U = ys
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = U
	if U != 0 {
		goto ec
	}
	gZ = 0
	Fn8602(m, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gZ
	yu = m.G4
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	yw = Fn8780(m, c8, yv)
	a = m.M
	if yw == gZ {
		goto ed
	}
	mN = m.G1
	Fn8628(m, mN+20040, 164, mN+775)
	a = m.M
	Fn8781(m, c8, b+516, b+508, b+504)
	a = m.M
	yx = m.G31
	mO = *(*int32)(unsafe.Add(a, uint32(yx)))
	if 1073741823 < mO {
		goto ee
	}
	yy = m.G31
	*(*int32)(unsafe.Add(a, uint32(yy))) = mO + 1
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
	yz = *(*int32)(unsafe.Add(a, uint32(b)+504))
	Fn8602(m, yz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = mV
	Fn8782(m, c8, bQ, bR, bS)
	a = m.M
	yA = m.G31
	F = D
	e = yA
	S = aJ
	goto e
dZ:
	tS = m.Env.PyObject_GetAttr(m, l1, jg)
	a = m.M
	aG = tS
	goto d0
d2:
	fW = m.Env.PyObject_GetIter(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fW
	tW = m.G31
	if fW == 0 {
		is = tW
		goto P
	}
	tX = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(tX)+112))
	tY = m.G31
	if jp == 0 {
		is = tY
		goto P
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	fX = tZ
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
	t7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(t7)+16))
	if cr != 0 {
		goto ef
	}
	jz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = jz + 26895
	t8 = m.G15
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = m.Env.PyErr_Format(m, t9, jz+76954, b+272)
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
	t4 = m.G22
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	t6 = Fn8650(m, jv, t5)
	a = m.M
	if t6 == 0 {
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
	ub = m.G31
	if cr == ub {
		goto aX
	}
	uc = m.G30
	if cr == uc {
		goto aX
	}
	ud = m.G5
	if cr != ud {
		goto eg
	}
aX:
	ue = m.G31
	jC = base.B2i32(cr == ue)
eh:
	if jC == 0 {
		G = E
		H = K
		I = F
		C = B
		goto T
	}
	uf = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[54])))
	ug = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(ug)+72))
	if jE == 0 {
		goto ei
	}
	uh = m.T0[jE].(func(*base.Module, int32, int32) int32)(m, l1, jD)
	a = m.M
	aH = uh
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
	uj = m.G31
	if aH == uj {
		goto aY
	}
	uk = m.G30
	if aH == uk {
		goto aY
	}
	ul = m.G5
	if aH != ul {
		goto ek
	}
aY:
	um = m.G31
	jH = base.B2i32(aH == um)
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
	un = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[54])))
	uo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(uo)+72))
	if jM == 0 {
		goto em
	}
	up = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, l1, jL)
	a = m.M
	az = up
en:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = az
	f2 = 0
	f3 = 196
	if az == f2 {
		goto a0
	}
	jN = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ur = m.G20
	if jN == ur {
		goto eo
	}
	us = m.G21
	if jN != us {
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
	uv = *(*int32)(unsafe.Add(a, uint32(O)+4))
	uw = m.G20
	jW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uv != uw {
		goto et
	}
	if jW <= bk {
		goto t
	}
	ux = *(*int32)(unsafe.Add(a, uint32(O)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(ux+bk<<2)))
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
	uB = *(*int32)(unsafe.Add(a, uint32(cT)+92))
	f9 = uB
ev:
	bE = *(*int32)(unsafe.Add(a, uint32(f9)))
	if bE == 0 {
		goto ew
	}
	uC = m.G5
	if bE != uC {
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
	uE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(uE)+87)))
	if uF&16 == 0 {
		goto a4
	}
	uG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(uG)+72))
	if j9 == 0 {
		goto a4
	}
	uH = m.T0[j9].(func(*base.Module, int32, int32) int32)(m, l1, J)
	a = m.M
	a1 = uH
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = a1
	if a1 != 0 {
		goto eA
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+508))
	Fn8602(m, uJ)
	a = m.M
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cs
	uK = *(*int32)(unsafe.Add(a, uint32(b)+504))
	Fn8602(m, uK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cs
	uL = *(*int32)(unsafe.Add(a, uint32(b)+516))
	Fn8602(m, uL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cs
	Fn8602(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cs
	uM = m.G4
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	uO = Fn8780(m, cT, uN)
	a = m.M
	if uO == cs {
		goto eB
	}
	ka = m.G1
	Fn8628(m, ka+20040, 198, ka+775)
	a = m.M
	Fn8781(m, cT, b+512, b+504, b+508)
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
	uP = *(*int32)(unsafe.Add(a, uint32(b)+508))
	Fn8602(m, uP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = kf
	Fn8782(m, cT, bF, bG, bH)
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
	wy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(wy)+28))
	if d8 != 0 {
		goto eC
	}
	lB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = lB + 20254
	wz = m.G15
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	wB = m.Env.PyErr_Format(m, wA, lB+76954, b+288)
	a = m.M
	bp = G
	bq = 0
	br = 206
	bs = H
	bt = I
	bu = C
	goto h
ei:
	ui = m.Env.PyObject_GetAttr(m, l1, jD)
	a = m.M
	aH = ui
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
	uq = m.Env.PyObject_GetAttr(m, l1, jL)
	a = m.M
	az = uq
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
	ut = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(ut)+112))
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
	uu = *(*int32)(unsafe.Add(a, uint32(az)))
	f4 = uu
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
	vm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(vm)+28))
	if dZ != 0 {
		goto eF
	}
	k7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = k7 + 20254
	vn = m.G15
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	vp = m.Env.PyErr_Format(m, vo, k7+76954, b+336)
	a = m.M
	goto k
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = kN
	kZ = m.G1
	if cu != 0 {
		goto eH
	}
	k0 = 30434
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = kZ + k0
	vj = m.G25
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	vl = m.Env.PyErr_Format(m, vk, kZ+59554, b+400)
	a = m.M
	c7 = gl
	goto r
eB:
	Fn8782(m, cT, bF, bG, bH)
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
	uX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(uX)+8))
	if ku != 0 {
		goto eL
	}
	kv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = kv + 20078
	uY = m.G15
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	u0 = m.Env.PyErr_Format(m, uZ, kv+76954, b+320)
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
	uy = m.G22
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	uA = Fn8650(m, j0, uz)
	a = m.M
	if uA != 0 {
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
	uD = m.Env.PyException_GetTraceback(m, bE)
	a = m.M
	bF = gb
	bG = bE
	bH = uD
	goto ey
a4:
	uI = m.Env.PyObject_GetAttr(m, l1, J)
	a = m.M
	a1 = uI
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
	uQ = m.G5
	if a1 != uQ {
		goto eP
	}
	uR = m.Env.PyObject_GetOptionalAttr(m, i, J, b+436)
	a = m.M
	if uR != 0 {
		goto eQ
	}
	uS = m.G61
	ge = *(*int32)(unsafe.Add(a, uint32(uS)))
	if 1073741823 < ge {
		kq = ge
		goto eR
	}
	uT = m.G61
	kp = ge + 1
	*(*int32)(unsafe.Add(a, uint32(uT))) = kp
	kq = kp
eR:
	uU = m.G61
	dW = uU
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
	uV = m.G5
	if dV == 0 {
		mC = 0
		mD = uV
		mE = 201
		goto a7
	}
	uW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = dV
	gf = uW
	goto eS
eL:
	T = Fn8778(m, ku, a1, bI)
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
	u1 = m.G21
	if ky == u1 {
		goto eT
	}
	u2 = m.G20
	if ky != u2 {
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
	u3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	kC = u3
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
	vf = m.G31
	if Q == vf {
		goto bk
	}
	vg = m.G30
	if Q == vg {
		goto bk
	}
	vh = m.G5
	if Q != vh {
		goto eX
	}
bk:
	vi = m.G31
	k1 = base.B2i32(Q == vi)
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
	vb = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(vb)+112))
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
	vc = Fn8751(m)
	a = m.M
	if vc == gl {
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
	u4 = m.G1
	u5 = m.G25
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	u7 = m.Env.PyErr_Format(m, u6, u4+123429, b+368)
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
	kG = 30434
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = kF + kG
	u8 = m.G25
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	va = m.Env.PyErr_Format(m, u9, kF+59554, b+384)
	a = m.M
	c7 = gg
	goto r
e3:
	kG = 123923
	goto e4
eZ:
	vd = m.T0[gk].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	ve = Fn8750(m, vd)
	a = m.M
	if !(0 <= ve) {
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
	k0 = 123923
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
	vq = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[55])))
	vr = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(vr)+72))
	if k9 == 0 {
		goto e5
	}
	vs = m.T0[k9].(func(*base.Module, int32, int32) int32)(m, dZ, k8)
	a = m.M
	ab = vs
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ab
	if ab == 0 {
		goto k
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	vu = m.G17
	if gn != vu {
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
	vH = m.G17
	if gr != vH {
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
	vT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(vT)+28))
	if d0 != 0 {
		goto fd
	}
	le = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = le + 20254
	vU = m.G15
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	vW = m.Env.PyErr_Format(m, vV, le+76954, b+352)
	a = m.M
	goto k
e5:
	vt = m.Env.PyObject_GetAttr(m, dZ, k8)
	a = m.M
	ab = vt
	goto e6
e7:
	vv = m.G36
	if gn != vv {
		goto fe
	}
	vw = m.G36
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+44))
	vy = m.T0[vx].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	cY = vy
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cY
	if cY == 0 {
		goto k
	}
	vG = *(*int32)(unsafe.Add(a, uint32(ab)))
	bJ = cY
	gq = vG
	goto e9
fe:
	vz = m.G35
	if gn == vz {
		vA = m.G35
		vB = *(*int32)(unsafe.Add(a, uint32(vA)+44))
		vC = m.T0[vB].(func(*base.Module, int32) int32)(m, ab)
		a = m.M
		cY = vC
		goto bo
	}
	vD = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[56])))
	vF = m.Env.PyObject_Format(m, ab, vE)
	a = m.M
	cY = vF
	goto bo
fa:
	vI = m.G36
	if gr != vI {
		goto ff
	}
	vJ = m.G36
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)+44))
	vL = m.T0[vK].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	cZ = vL
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cZ
	if cZ == 0 {
		goto k
	}
	bK = cZ
	goto fc
ff:
	vM = m.G35
	if gr == vM {
		vN = m.G35
		vO = *(*int32)(unsafe.Add(a, uint32(vN)+44))
		vP = m.T0[vO].(func(*base.Module, int32) int32)(m, J)
		a = m.M
		cZ = vP
		goto bp
	}
	vQ = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[56])))
	vS = m.Env.PyObject_Format(m, J, vR)
	a = m.M
	cZ = vS
	goto bp
fd:
	vX = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[57])))
	vY = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(vY)+72))
	if lg == 0 {
		goto fg
	}
	vZ = m.T0[lg].(func(*base.Module, int32, int32) int32)(m, d0, lf)
	a = m.M
	ac = vZ
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ac
	if ac == 0 {
		goto k
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	v1 = m.G17
	if gs != v1 {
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
	we = m.G17
	if gu != we {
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
	wq = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = wr
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bJ
	ll = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = bK
	lm = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = aI
	ws = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	wt = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	wu = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	wv = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	d3 = 25
	d4 = 31
	d5 = 2
	d6 = 7
	ln = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	lo = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	a2 = Fn8783(m, b+448, 5, ws+wt+wu+wv+1, lm<<(uint(d3)%32)>>(uint(d4)%32)+int32(uint32(lm)>>(uint(d5)%32))&d6|(ll<<(uint(d3)%32)>>(uint(d4)%32)+int32(uint32(ll)>>(uint(d5)%32))&d6)|(ln<<(uint(d3)%32)>>(uint(d4)%32)+int32(uint32(ln)>>(uint(d5)%32))&d6)|(lo<<(uint(d3)%32)>>(uint(d4)%32)+int32(uint32(lo)>>(uint(d5)%32))&d6))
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
	v0 = m.Env.PyObject_GetAttr(m, d0, lf)
	a = m.M
	ac = v0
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
	v2 = m.G36
	if gs != v2 {
		goto fo
	}
	v3 = m.G36
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+44))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, ac)
	a = m.M
	d1 = v5
br:
	if d1 == 0 {
		goto k
	}
	wd = *(*int32)(unsafe.Add(a, uint32(ac)))
	d2 = d1
	gt = wd
	goto bq
fj:
	li = lh + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = li
	d2 = ac
	gt = li
	goto bq
fo:
	v6 = m.G35
	if gs == v6 {
		v7 = m.G35
		v8 = *(*int32)(unsafe.Add(a, uint32(v7)+44))
		v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, ac)
		a = m.M
		d1 = v9
		goto br
	}
	wa = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[56])))
	wc = m.Env.PyObject_Format(m, ac, wb)
	a = m.M
	d1 = wc
	goto br
fk:
	wf = m.G36
	if gu != wf {
		goto fp
	}
	wg = m.G36
	wh = *(*int32)(unsafe.Add(a, uint32(wg)+44))
	wi = m.T0[wh].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	c0 = wi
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
	wj = m.G35
	if gu == wj {
		wk = m.G35
		wl = *(*int32)(unsafe.Add(a, uint32(wk)+44))
		wm = m.T0[wl].(func(*base.Module, int32) int32)(m, R)
		a = m.M
		c0 = wm
		goto bs
	}
	wn = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[56])))
	wp = m.Env.PyObject_Format(m, R, wo)
	a = m.M
	c0 = wp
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
	ww = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(ww+d7<<2))) = a2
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
	wx = m.Env.PyList_Append(m, f, a2)
	a = m.M
	if wx != -1 {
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
	wC = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[59])))
	wD = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(wD)+72))
	if lD == 0 {
		goto fs
	}
	wE = m.T0[lD].(func(*base.Module, int32, int32) int32)(m, d8, lC)
	a = m.M
	ad = wE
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
	wG = m.G17
	if gv != wG {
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
	wT = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[60])))
	wU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(wU)+72))
	if lI == 0 {
		goto fx
	}
	wV = m.T0[lI].(func(*base.Module, int32, int32) int32)(m, i, lH)
	a = m.M
	ae = wV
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
	wX = m.G17
	if gy != wX {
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
	xa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(xa)+28))
	if ea != 0 {
		goto fC
	}
	lM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = lM + 20254
	xb = m.G15
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	xd = m.Env.PyErr_Format(m, xc, lM+76954, b+304)
	a = m.M
	cv = G
	cw = bn
	cx = H
	cy = I
	cz = C
	goto m
fs:
	wF = m.Env.PyObject_GetAttr(m, d8, lC)
	a = m.M
	ad = wF
	goto ft
fu:
	wH = m.G36
	if gv != wH {
		goto fD
	}
	wI = m.G36
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)+44))
	wK = m.T0[wJ].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	c1 = wK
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
	wL = m.G35
	if gv == wL {
		wM = m.G35
		wN = *(*int32)(unsafe.Add(a, uint32(wM)+44))
		wO = m.T0[wN].(func(*base.Module, int32) int32)(m, ad)
		a = m.M
		c1 = wO
		goto bB
	}
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[56])))
	wR = m.Env.PyObject_Format(m, ad, wQ)
	a = m.M
	c1 = wR
	goto bB
fE:
	wS = *(*int32)(unsafe.Add(a, uint32(ad)))
	gx = wS
	bM = c1
	goto fw
fx:
	wW = m.Env.PyObject_GetAttr(m, i, lH)
	a = m.M
	ae = wW
	goto fy
fz:
	wY = m.G36
	if gy != wY {
		goto fF
	}
	wZ = m.G36
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)+44))
	w1 = m.T0[w0].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	c2 = w1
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
	w2 = m.G35
	if gy == w2 {
		w3 = m.G35
		w4 = *(*int32)(unsafe.Add(a, uint32(w3)+44))
		w5 = m.T0[w4].(func(*base.Module, int32) int32)(m, ae)
		a = m.M
		c2 = w5
		goto bC
	}
	w6 = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[56])))
	w8 = m.Env.PyObject_Format(m, ae, w7)
	a = m.M
	c2 = w8
	goto bC
fG:
	w9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	gA = w9
	d9 = c2
	goto fB
fC:
	xe = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[57])))
	xf = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(xf)+72))
	if lO == 0 {
		goto fH
	}
	xg = m.T0[lO].(func(*base.Module, int32, int32) int32)(m, ea, lN)
	a = m.M
	af = xg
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
	xi = m.G17
	if gB != xi {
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
	xv = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	xw = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	xx = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	gD = 25
	gE = 31
	gF = 2
	gG = 7
	lU = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	N = Fn8783(m, b+436, 3, xv+xw+xx, lT<<(uint(gD)%32)>>(uint(gE)%32)+int32(uint32(lT)>>(uint(gF)%32))&gG|(lS<<(uint(gD)%32)>>(uint(gE)%32)+int32(uint32(lS)>>(uint(gF)%32))&gG)|(lU<<(uint(gD)%32)>>(uint(gE)%32)+int32(uint32(lU)>>(uint(gF)%32))&gG))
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
	xh = m.Env.PyObject_GetAttr(m, ea, lN)
	a = m.M
	af = xh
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
	xj = m.G36
	if gB != xj {
		goto fM
	}
	xk = m.G36
	xl = *(*int32)(unsafe.Add(a, uint32(xk)+44))
	xm = m.T0[xl].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	eb = xm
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
	xn = m.G35
	if gB == xn {
		xo = m.G35
		xp = *(*int32)(unsafe.Add(a, uint32(xo)+44))
		xq = m.T0[xp].(func(*base.Module, int32) int32)(m, af)
		a = m.M
		eb = xq
		goto bE
	}
	xr = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[56])))
	xt = m.Env.PyObject_Format(m, af, xs)
	a = m.M
	eb = xt
	goto bE
fN:
	xu = *(*int32)(unsafe.Add(a, uint32(af)))
	ec = eb
	gC = xu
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
	xy = m.G31
	if C == xy {
		goto bI
	}
	xz = m.G30
	if C == xz {
		goto bI
	}
	xA = m.G5
	if C != xA {
		goto fO
	}
bI:
	xB = m.G31
	l7 = base.B2i32(C == xB)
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
	xL = m.G17
	if gM != xL {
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
	xX = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[61])))
	xY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(xY)+72))
	if ml == 0 {
		goto fU
	}
	xZ = m.T0[ml].(func(*base.Module, int32, int32) int32)(m, j, mk)
	a = m.M
	bO = xZ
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
	xC = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[49])))
	bo = m.Env.PyUnicode_Join(m, xD, f)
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
	xE = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = xE
	xF = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = xF
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = N
	ma = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bo
	xG = *(*int32)(unsafe.Add(a, uint32(N)+8))
	xH = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	gK = 2
	mb = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	mc = 25
	md = 31
	me = 7
	gL = Fn8783(m, b+480, 4, xG+xH+gK, mb<<(uint(mc)%32)>>(uint(md)%32)+int32(uint32(mb)>>(uint(gK)%32))&me|(ma<<(uint(mc)%32)>>(uint(md)%32)+int32(uint32(ma)>>(uint(gK)%32))&me))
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
	xI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	xJ = m.G31
	xK = m.G30
	if xI != 0 {
		goto fX
	}
	c3 = xJ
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
	c3 = xK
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
	xM = m.G36
	if gM != xM {
		goto f1
	}
	xN = m.G36
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+44))
	xP = m.T0[xO].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c5 = xP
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
	xQ = m.G35
	if gM == xQ {
		xR = m.G35
		xS = *(*int32)(unsafe.Add(a, uint32(xR)+44))
		xT = m.T0[xS].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		c5 = xT
		goto bL
	}
	xU = m.G1
	xV = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[56])))
	xW = m.Env.PyObject_Format(m, h, xV)
	a = m.M
	c5 = xW
	goto bL
fU:
	x0 = m.Env.PyObject_GetAttr(m, j, mk)
	a = m.M
	bO = x0
	goto fV
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = f
	mn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = mn
	as = Fn8626(m, bO, b+524, -2147483647, mn)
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
	x1 = m.G17
	if gN != x1 {
		goto f2
	}
	mq = *(*int32)(unsafe.Add(a, uint32(as)))
	if mq <= 1073741823 {
		goto f3
	}
	aO = as
ag:
	mt = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ye
	yf = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = yf
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = N
	mu = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bN
	mv = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aO
	yg = *(*int32)(unsafe.Add(a, uint32(N)+8))
	yh = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	yi = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ef = 2
	gP = 25
	gQ = 31
	gR = 7
	mw = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	gS = Fn8783(m, b+448, 5, yg+yh+yi+ef, mv<<(uint(gP)%32)>>(uint(gQ)%32)+int32(uint32(mv)>>(uint(ef)%32))&gR|(mu<<(uint(gP)%32)>>(uint(gQ)%32)+int32(uint32(mu)>>(uint(ef)%32))&gR)|(mw<<(uint(gP)%32)>>(uint(gQ)%32)+int32(uint32(mw)>>(uint(ef)%32))&gR))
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
	x2 = m.G36
	if gN != x2 {
		goto f5
	}
	x3 = m.G36
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+44))
	x5 = m.T0[x4].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	ed = x5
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
	x6 = m.G35
	if gN == x6 {
		x7 = m.G35
		x8 = *(*int32)(unsafe.Add(a, uint32(x7)+44))
		x9 = m.T0[x8].(func(*base.Module, int32) int32)(m, as)
		a = m.M
		ed = x9
		goto bO
	}
	ya = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[56])))
	yc = m.Env.PyObject_Format(m, as, yb)
	a = m.M
	ed = yc
	goto bO
f6:
	yd = *(*int32)(unsafe.Add(a, uint32(as)))
	ee = ed
	gO = yd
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
	yj = m.G30
	mB = *(*int32)(unsafe.Add(a, uint32(yj)))
	if 1073741823 < mB {
		goto f7
	}
	yk = m.G30
	*(*int32)(unsafe.Add(a, uint32(yk))) = mB + 1
f7:
	yl = m.G30
	*(*int32)(unsafe.Add(a, uint32(eg)+20)) = yl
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
	yo = m.Env.PyException_GetTraceback(m, bP)
	a = m.M
	bQ = gY
	bR = bP
	bS = yo
	goto ea
aS:
	yt = m.Env.PyObject_GetAttr(m, l1, D)
	a = m.M
	U = yt
	goto eb
bR:
	if ng != 0 {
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
	yZ = m.G31
	if a3 == yZ {
		goto bS
	}
	y0 = m.G30
	if a3 == y0 {
		goto bS
	}
	y1 = m.G5
	if a3 != y1 {
		goto ga
	}
bS:
	y2 = m.G31
	g5 = base.B2i32(a3 == y2)
gb:
	nh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < nh {
		goto bT
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ni
	if ni != 0 {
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
	Fn8782(m, c8, bQ, bR, bS)
	a = m.M
	sc = E
	sd = 0
	se = 164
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
	yB = m.G5
	if U != yB {
		goto bU
	}
	yC = m.Env.PyObject_GetOptionalAttr(m, i, D, b+436)
	a = m.M
	if yC != 0 {
		goto gd
	}
	yD = m.G61
	g2 = *(*int32)(unsafe.Add(a, uint32(yD)))
	if 1073741823 < g2 {
		m6 = g2
		goto ge
	}
	yE = m.G61
	m5 = g2 + 1
	*(*int32)(unsafe.Add(a, uint32(yE))) = m5
	m6 = m5
ge:
	yF = m.G61
	ei = yF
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
	yI = m.G5
	if ei != yI {
		goto bU
	}
	yJ = m.G31
	m8 = *(*int32)(unsafe.Add(a, uint32(yJ)))
	if 1073741823 < m8 {
		goto gg
	}
	yK = m.G31
	*(*int32)(unsafe.Add(a, uint32(yK))) = m8 + 1
gg:
	m9 = *(*int32)(unsafe.Add(a, uint32(e)))
	yL = m.G31
	yM = m.G5
	if 1073741823 < m9 {
		E = yM
		F = D
		e = yL
		S = aJ
		goto e
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = na
	yN = m.G31
	yO = m.G5
	if na != 0 {
		E = yO
		F = D
		e = yN
		S = aJ
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	yP = m.G31
	yQ = m.G5
	E = yQ
	F = D
	e = yP
	S = aJ
	goto e
bU:
	yR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(yR)+24))
	if cA != 0 {
		goto gh
	}
	nb = m.G1
	nc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = nb + nc
	yS = m.G15
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	yU = m.Env.PyErr_Format(m, yT, nb+76954, b+128)
	a = m.M
	nf = nc
gi:
	aV = nf
	aW = 171
	aX = g
	aY = d
	goto d
gd:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eh
	yG = m.G5
	if eh == 0 {
		sc = yG
		sd = 0
		se = 168
		goto aK
	}
	yH = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = eh
	g3 = yH
	goto gf
gh:
	yV = m.G31
	if cA == yV {
		goto bW
	}
	yW = m.G30
	if cA == yW {
		goto bW
	}
	yX = m.G5
	if cA != yX {
		goto gj
	}
bW:
	yY = m.G31
	ng = base.B2i32(cA == yY)
	goto bR
gj:
	nd = 0
	ne = m.Env.PyObject_IsTrue(m, cA)
	a = m.M
	if nd <= ne {
		ng = ne
		goto bR
	}
	nf = nd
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
	oJ = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < oJ {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = oJ + 1
gk:
	AT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oK = *(*int32)(unsafe.Add(a, uint32(AT)+8))
	if oK != 0 {
		goto gl
	}
	oL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = oL + 20078
	AU = m.G15
	AV = *(*int32)(unsafe.Add(a, uint32(AU)))
	AW = m.Env.PyErr_Format(m, AV, oL+76954, b+144)
	a = m.M
	aV = 0
	aW = 189
	aX = V
	aY = W
	goto d
ga:
	y3 = m.Env.PyObject_IsTrue(m, a3)
	a = m.M
	g5 = y3
	goto gb
gc:
	nj = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < nj {
		goto bX
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = nk
	if nk != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bX:
	nl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = nl
	if g5 == nl {
		goto gm
	}
	y4 = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[64])))
	y5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nn = *(*int32)(unsafe.Add(a, uint32(y5)+72))
	if nn == 0 {
		goto gn
	}
	y6 = m.T0[nn].(func(*base.Module, int32, int32) int32)(m, i, nm)
	a = m.M
	aC = y6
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
	AO = m.G31
	if e == AO {
		goto bY
	}
	AP = m.G30
	if e == AP {
		goto bY
	}
	AQ = m.G5
	if e != AQ {
		goto gr
	}
bY:
	AR = m.G31
	oF = base.B2i32(e == AR)
gs:
	if oF != 0 {
		V = b0
		W = d
		goto ah
	}
	AS = m.Env.PyList_Extend(m, f, d)
	a = m.M
	if AS != -1 {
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
	hK = oC
	hL = B
	hM = d
	goto am
b0:
	if ox != 0 {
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
	nB = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[46])))
	ha = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[65])))
	zn = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	c9 = m.Env.X_PyDict_GetItem_KnownHash(m, zm, ha, zn)
	a = m.M
	if c9 == 0 {
		goto gv
	}
	nC = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < nC {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = nC + 1
gw:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = c9
	da = c9
gx:
	nF = m.Env.PyObject_IsInstance(m, U, da)
	a = m.M
	if nF == -1 {
		goto b1
	}
	nG = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < nG {
		goto b2
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = nH
	if nH != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
b2:
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = nI
	if nF == nI {
		b0 = g
		goto an
	}
	zr = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[64])))
	zs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(zs)+72))
	if nK == 0 {
		goto gy
	}
	zt = m.T0[nK].(func(*base.Module, int32, int32) int32)(m, i, nJ)
	a = m.M
	aD = zt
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
	y7 = m.Env.PyObject_GetAttr(m, i, nm)
	a = m.M
	aC = y7
	goto gp
gq:
	no = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < no {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = no + 1
gB:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = D
	np = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = y8
	y9 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = aC
	bT = m.Env.PyObject_VectorcallMethod(m, y9, b+436, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bT
	nq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if nq < 1073741824 {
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
	g6 = nq + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g6
	if g6 == 0 {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	ns = g6
gF:
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = nt
	if nt != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto ao
gE:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	nr = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nr {
		goto ao
	}
	ns = nr
	goto gF
gD:
	if g == 0 {
		goto ap
	}
	nu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nu {
		goto ap
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nv
	if nv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	za = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[68])))
	zc = m.Env.PyObject_GetOptionalAttr(m, bT, zb, b+436)
	a = m.M
	if zc != 0 {
		goto gG
	}
	zd = m.G61
	g8 = *(*int32)(unsafe.Add(a, uint32(zd)))
	if 1073741823 < g8 {
		nx = g8
		goto gH
	}
	ze = m.G61
	nw = g8 + 1
	*(*int32)(unsafe.Add(a, uint32(ze))) = nw
	nx = nw
gH:
	zf = m.G61
	g9 = nx
	ek = zf
gI:
	if 1073741823 < g9 {
		goto b3
	}
	ny = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = ny
	if ny != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	zh = m.G20
	if ek == zh {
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
	zg = *(*int32)(unsafe.Add(a, uint32(ej)))
	g9 = zg
	ek = ej
	goto gI
gJ:
	zi = m.G31
	if e == zi {
		goto b4
	}
	zj = m.G30
	if e == zj {
		goto b4
	}
	zk = m.G5
	if e != zk {
		goto gK
	}
b4:
	zl = m.G31
	ox = base.B2i32(e == zl)
	goto b0
gK:
	nz = 0
	nA = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if nz <= nA {
		ox = nA
		goto b0
	}
	r9 = nz
	sa = 0
	sb = 175
	goto aM
gy:
	zu = m.Env.PyObject_GetAttr(m, i, nJ)
	a = m.M
	aD = zu
	goto gz
b1:
	bb = cC
	bc = 0
	bd = 178
	be = g
	bf = d
	goto f
gv:
	nD = m.Env.PyErr_Occurred(m)
	a = m.M
	if nD == 0 {
		goto b5
	}
	zo = m.G11
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	zq = m.Env.PyErr_GivenExceptionMatches(m, nD, zp)
	a = m.M
	if zq != 0 {
		goto gL
	}
	nE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = nE
	aV = nE
	aW = 178
	aX = g
	aY = d
	goto d
b5:
	hb = Fn8635(m, ha)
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
	nL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nL {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = nL + 1
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = D
	nM = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = zv
	zw = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = aD
	bU = m.Env.PyObject_VectorcallMethod(m, zw, b+436, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bU
	nN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if nN < 1073741824 {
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
	hc = nN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hc
	if hc == 0 {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	nP = hc
gQ:
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = nQ
	if nQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto aq
gP:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	nO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nO {
		goto aq
	}
	nP = nO
	goto gQ
gO:
	if g == 0 {
		goto ar
	}
	nR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nR {
		goto ar
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nS
	if nS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	nT = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[46])))
	hd = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[69])))
	zy = *(*int32)(unsafe.Add(a, uint32(hd)+12))
	db = m.Env.X_PyDict_GetItem_KnownHash(m, zx, hd, zy)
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
	nU = he + 1
	*(*int32)(unsafe.Add(a, uint32(db))) = nU
	em = nU
	dc = db
b6:
	if 1073741823 < em {
		goto b7
	}
	nY = em + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = nY
	if nY != 0 {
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
	nV = m.Env.PyErr_Occurred(m)
	a = m.M
	if nV == 0 {
		goto b8
	}
	zz = m.G11
	zA = *(*int32)(unsafe.Add(a, uint32(zz)))
	zB = m.Env.PyErr_GivenExceptionMatches(m, nV, zA)
	a = m.M
	if zB != 0 {
		goto gT
	}
	nW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = nW
	nX = nW
gU:
	bX = nX
	bY = 180
	goto l
gV:
	zC = *(*int32)(unsafe.Add(a, uint32(el)))
	em = zC
	dc = el
	goto b6
b8:
	el = Fn8635(m, hd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = el
	if el != 0 {
		goto gV
	}
	nX = aP
	goto gU
gT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b8
gS:
	zD = m.G31
	if e == zD {
		goto b9
	}
	zE = m.G30
	if e == zE {
		goto b9
	}
	zF = m.G5
	if e != zF {
		goto gW
	}
b9:
	zG = m.G31
	n1 = base.B2i32(e == zG)
gX:
	if n1 != 0 {
		E = U
		g = bU
		F = D
		S = aJ
		goto e
	}
	zH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	en = *(*int32)(unsafe.Add(a, uint32(zH)+28))
	if en != 0 {
		goto gY
	}
	n2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = n2 + 20254
	zI = m.G15
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	zK = m.Env.PyErr_Format(m, zJ, n2+76954, b+240)
	a = m.M
	bX = aP
	bY = 183
	goto l
gW:
	nZ = 0
	n0 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if nZ <= n0 {
		n1 = n0
		goto gX
	}
	hp = nZ
	hq = 0
	hr = 181
	goto as
gY:
	zL = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[59])))
	zM = *(*int32)(unsafe.Add(a, uint32(en)+4))
	n4 = *(*int32)(unsafe.Add(a, uint32(zM)+72))
	if n4 == 0 {
		goto gZ
	}
	zN = m.T0[n4].(func(*base.Module, int32, int32) int32)(m, en, n3)
	a = m.M
	ag = zN
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ag
	if ag == 0 {
		goto u
	}
	hf = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	zP = m.G17
	if hf != zP {
		goto g1
	}
	hg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hg {
		n6 = hg
		goto g2
	}
	n5 = hg + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = n5
	n6 = n5
g2:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ag
	hh = n6
	bV = ag
g3:
	if 1073741823 < hh {
		goto ca
	}
	n7 = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = n7
	if n7 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ca:
	z2 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[60])))
	hi = *(*int32)(unsafe.Add(a, uint32(U)+4))
	z3 = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(z3)+72))
	if n9 == 0 {
		goto g4
	}
	z4 = m.T0[n9].(func(*base.Module, int32, int32) int32)(m, hi, n8)
	a = m.M
	ah = z4
g5:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ah
	if ah == 0 {
		goto u
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	z6 = m.G17
	if hj != z6 {
		goto g6
	}
	oa = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < oa {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = oa + 1
g7:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ah
	bW = ah
g8:
	ob = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ob {
		goto cb
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = oc
	if oc != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	Ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(Ai)+28))
	if eo != 0 {
		goto g9
	}
	od = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = od + 20254
	Aj = m.G15
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)))
	Al = m.Env.PyErr_Format(m, Ak, od+76954, b+256)
	a = m.M
	bX = aP
	bY = 184
	goto l
gZ:
	zO = m.Env.PyObject_GetAttr(m, en, n3)
	a = m.M
	ag = zO
	goto g0
u:
	bX = aP
	bY = 183
	goto l
g1:
	zQ = m.G36
	if hf != zQ {
		goto ha
	}
	zR = m.G36
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+44))
	zT = m.T0[zS].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	dd = zT
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dd
	if dd == 0 {
		goto u
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	hh = z1
	bV = dd
	goto g3
ha:
	zU = m.G35
	if hf == zU {
		zV = m.G35
		zW = *(*int32)(unsafe.Add(a, uint32(zV)+44))
		zX = m.T0[zW].(func(*base.Module, int32) int32)(m, ag)
		a = m.M
		dd = zX
		goto cc
	}
	zY = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[56])))
	z0 = m.Env.PyObject_Format(m, ag, zZ)
	a = m.M
	dd = z0
	goto cc
g4:
	z5 = m.Env.PyObject_GetAttr(m, hi, n8)
	a = m.M
	ah = z5
	goto g5
g6:
	z7 = m.G36
	if hj != z7 {
		goto hb
	}
	z8 = m.G36
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)+44))
	Aa = m.T0[z9].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	de = Aa
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = de
	if de == 0 {
		goto u
	}
	bW = de
	goto g8
hb:
	Ab = m.G35
	if hj == Ab {
		Ac = m.G35
		Ad = *(*int32)(unsafe.Add(a, uint32(Ac)+44))
		Ae = m.T0[Ad].(func(*base.Module, int32) int32)(m, ah)
		a = m.M
		de = Ae
		goto cd
	}
	Af = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[56])))
	Ah = m.Env.PyObject_Format(m, ah, Ag)
	a = m.M
	de = Ah
	goto cd
g9:
	Am = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[57])))
	An = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	of = *(*int32)(unsafe.Add(a, uint32(An)+72))
	if of == 0 {
		goto hc
	}
	Ao = m.T0[of].(func(*base.Module, int32, int32) int32)(m, eo, oe)
	a = m.M
	ai = Ao
hd:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ai
	if ai != 0 {
		goto he
	}
	bX = aP
	bY = 184
	goto l
hc:
	Ap = m.Env.PyObject_GetAttr(m, eo, oe)
	a = m.M
	ai = Ap
	goto hd
he:
	hk = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	Aq = m.G17
	if hk != Aq {
		goto hf
	}
	og = *(*int32)(unsafe.Add(a, uint32(ai)))
	if og <= 1073741823 {
		goto hg
	}
	aQ = ai
at:
	AD = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = AE
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bV
	oj = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bW
	ok = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = aQ
	AF = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	AG = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	AH = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	er = 2
	hm = 25
	hn = 31
	ho = 7
	ol = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	om = Fn8783(m, b+480, 4, AF+AG+AH+er, ok<<(uint(hm)%32)>>(uint(hn)%32)+int32(uint32(ok)>>(uint(er)%32))&ho|(oj<<(uint(hm)%32)>>(uint(hn)%32)+int32(uint32(oj)>>(uint(er)%32))&ho)|(ol<<(uint(hm)%32)>>(uint(hn)%32)+int32(uint32(ol)>>(uint(er)%32))&ho))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = om
	if om != 0 {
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
	oi = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = oi
	if oi != 0 {
		aQ = eq
		goto at
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aQ = eq
	goto at
hf:
	Ar = m.G36
	if hk != Ar {
		goto hi
	}
	As = m.G36
	At = *(*int32)(unsafe.Add(a, uint32(As)+44))
	Au = m.T0[At].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	ep = Au
cf:
	if ep != 0 {
		goto hj
	}
	bX = aP
	bY = 184
	goto l
hg:
	oh = og + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = oh
	eq = ai
	hl = oh
	goto ce
hi:
	Av = m.G35
	if hk == Av {
		Aw = m.G35
		Ax = *(*int32)(unsafe.Add(a, uint32(Aw)+44))
		Ay = m.T0[Ax].(func(*base.Module, int32) int32)(m, ai)
		a = m.M
		ep = Ay
		goto cf
	}
	Az = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[56])))
	AB = m.Env.PyObject_Format(m, ai, AA)
	a = m.M
	ep = AB
	goto cf
hj:
	AC = *(*int32)(unsafe.Add(a, uint32(ai)))
	eq = ep
	hl = AC
	goto ce
hh:
	on = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < on {
		goto cg
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = oo
	if oo != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	op = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < op {
		goto ch
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = oq
	if oq != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	or = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < or {
		goto ci
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = os
	if os != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ci:
	df = *(*int32)(unsafe.Add(a, uint32(b)+504))
	ot = *(*int32)(unsafe.Add(a, uint32(d)+16))
	es = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ot <= es {
		goto cj
	}
	if es <= ot>>1 {
		goto cj
	}
	ou = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ou {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = ou + 1
hk:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = es + 1
	AI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(AI+es<<2))) = df
	et = df
hl:
	ov = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < ov {
		goto ck
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = ow
	if ow != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	oC = bU
	goto bZ
cj:
	AJ = m.Env.PyList_Append(m, d, df)
	a = m.M
	if AJ == -1 {
		bX = aP
		bY = 182
		goto l
	}
	AK = *(*int32)(unsafe.Add(a, uint32(b)+504))
	et = AK
	goto hl
gu:
	oy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if oy <= eu {
		goto cl
	}
	if eu <= oy>>1 {
		goto cl
	}
	oz = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < oz {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = oz + 1
hm:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eu + 1
	AL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(AL+eu<<2))) = bZ
	ev = bZ
hn:
	oA = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < oA {
		goto cm
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = oB
	if oB != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	oC = bT
	goto bZ
cl:
	AM = m.Env.PyList_Append(m, d, bZ)
	a = m.M
	if AM == -1 {
		ir = 176
		goto Q
	}
	AN = *(*int32)(unsafe.Add(a, uint32(b)+504))
	ev = AN
	goto hn
gr:
	oD = 0
	oE = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if oD <= oE {
		oF = oE
		goto gs
	}
	aV = oD
	aW = 186
	aX = b0
	aY = d
	goto d
gt:
	oG = 0
	hs = m.Env.PyList_New(m, oG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hs
	if hs == 0 {
		aV = oG
		aW = 188
		aX = b0
		aY = d
		goto d
	}
	oH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < oH {
		goto cn
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = oI
	if oI != 0 {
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
	P = Fn8778(m, oK, U, b1)
	a = m.M
	if P == 0 {
		oM = 0
		dz = oM
		dA = oM
		dB = 189
		dC = dg
		dD = V
		dE = W
		goto q
	}
	oN = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < oN {
		goto co
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = oO
	if oO != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	oP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	AX = m.G21
	if oP == AX {
		goto ho
	}
	AY = m.G20
	if oP != AY {
		goto hp
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if oQ != 2 {
		dh = oQ
		goto cp
	}
	oR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(oR)))
	oS = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < oS {
		oT = oR
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = oS + 1
	AZ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	oT = AZ
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(oT)+4))
	oU = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < oU {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = oU + 1
hr:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ex
	dk = ew
	dl = ex
cq:
	o0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < o0 {
		L = dk
		aF = dl
		goto au
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = o1
	if o1 != 0 {
		L = dk
		aF = dl
		goto au
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	L = dk
	aF = dl
au:
	o6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < o6 {
		goto cr
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = o7
	if o7 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cr:
	o8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = o8
	if K == o8 {
		goto av
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < o9 {
		goto av
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pa
	if pa != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	Ba = m.G31
	if B == Ba {
		goto cs
	}
	Bb = m.G30
	if B == Bb {
		goto cs
	}
	Bc = m.G5
	if B != Bc {
		goto hs
	}
cs:
	Bd = m.G31
	pd = base.B2i32(B == Bd)
ht:
	if pd != 0 {
		goto hu
	}
	pe = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < pe {
		aR = B
		goto hv
	}
	pf = pe + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = pf
	hw = pf
	ph = B
hw:
	if 1073741823 < hw {
		goto ct
	}
	pi = hw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = pi
	if pi != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ct:
	aR = ph
hv:
	Bf = m.G31
	if e == Bf {
		goto cu
	}
	Bg = m.G30
	if e == Bg {
		goto cu
	}
	Bh = m.G5
	if e != Bh {
		goto hx
	}
cu:
	Bi = m.G31
	pl = base.B2i32(e == Bi)
hy:
	if pl == 0 {
		goto hz
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(Bj)+28))
	if ez != 0 {
		goto hA
	}
	pm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = pm + 20254
	Bk = m.G15
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	Bm = m.Env.PyErr_Format(m, Bl, pm+76954, b+160)
	a = m.M
	hH = 192
cv:
	pS = 0
	eK = pS
	eL = pS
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
	pY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < pY {
		goto cx
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = pZ
	if pZ != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cx:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = eP
	Cx = Fn8751(m)
	a = m.M
	if Cx == eP {
		goto hB
	}
	aV = eP
	aW = 189
	aX = V
	aY = W
	goto d
hC:
	o2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < o2 {
		goto cy
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = o3
	if o3 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cy:
	A7 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(A7)+112))
	ey = m.T0[hu].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ey
	if ey != 0 {
		goto hD
	}
	pX = 0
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
	oY = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < oY {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = oY + 1
hF:
	dj = *(*int32)(unsafe.Add(a, uint32(P)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dj
	oZ = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < oZ {
		dk = di
		dl = dj
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = oZ + 1
	dk = di
	dl = dj
	goto cq
cp:
	if dh < 3 {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	A0 = m.G1
	A1 = m.G25
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)))
	A3 = m.Env.PyErr_Format(m, A2, A0+123429, b+192)
	a = m.M
	goto cz
ho:
	oV = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if oV == 2 {
		goto hE
	}
	dh = oV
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
	oW = m.G1
	if dh != 0 {
		goto hH
	}
	oX = 30434
hI:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = oW + oX
	A4 = m.G25
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	A6 = m.Env.PyErr_Format(m, A5, oW+59554, b+208)
	a = m.M
	bb = P
	bc = ht
	bd = 189
	be = V
	bf = W
	goto f
hH:
	oX = 123923
	goto hI
hD:
	hv = m.T0[hu].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hv
	if hv == 0 {
		pX = 1
		goto cw
	}
	A8 = m.T0[hu].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	A9 = Fn8750(m, A8)
	a = m.M
	if !(0 <= A9) {
		aV = 0
		aW = 189
		aX = V
		aY = W
		goto d
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < o4 {
		goto cA
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = o5
	if o5 != 0 {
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
	pW = 0
	eK = pW
	eL = pT
	eM = pU
	eN = pW
	eO = pV
	goto aw
hs:
	pb = 0
	pc = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if pb <= pc {
		pd = pc
		goto ht
	}
	pT = pb
	pU = 190
	pV = B
	goto cB
hu:
	pg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < pg {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = pg + 1
hJ:
	Be = *(*int32)(unsafe.Add(a, uint32(B)))
	hw = Be
	ph = aF
	goto hw
hx:
	pj = 0
	pk = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if pj <= pk {
		pl = pk
		goto hy
	}
	pT = pj
	pU = 191
	pV = aR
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
	pQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pQ {
		E = L
		K = aF
		g = V
		F = D
		B = aR
		d = W
		S = aJ
		goto e
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pR
	if pR != 0 {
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
	pO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if pO <= eJ {
		goto cE
	}
	if eJ <= pO>>1 {
		goto cE
	}
	pP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < pP {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = pP + 1
hK:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eJ + 1
	Cv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(Cv+eJ<<2))) = L
	hI = L
	hJ = aF
	hK = V
	hL = aR
	hM = W
	goto am
hA:
	Bn = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[71])))
	Bo = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	po = *(*int32)(unsafe.Add(a, uint32(Bo)+72))
	if po == 0 {
		goto hL
	}
	Bp = m.T0[po].(func(*base.Module, int32, int32) int32)(m, ez, pn)
	a = m.M
	aj = Bp
hM:
	if aj == 0 {
		goto cC
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	Br = m.G17
	if hx != Br {
		goto hN
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hy {
		pq = hy
		goto hO
	}
	pp = hy + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = pp
	pq = pp
hO:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = aj
	hz = pq
	b2 = aj
hP:
	if 1073741823 < hz {
		goto cF
	}
	pr = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = pr
	if pr != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cF:
	hA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	BE = m.G17
	if hA != BE {
		goto hQ
	}
	ps = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ps {
		at = D
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ps + 1
	at = D
cG:
	BQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(BQ)+28))
	if eB != 0 {
		goto hR
	}
	pt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = pt + 20254
	BR = m.G15
	BS = *(*int32)(unsafe.Add(a, uint32(BR)))
	BT = m.Env.PyErr_Format(m, BS, pt+76954, b+176)
	a = m.M
	cD = at
	goto n
hL:
	Bq = m.Env.PyObject_GetAttr(m, ez, pn)
	a = m.M
	aj = Bq
	goto hM
hN:
	Bs = m.G36
	if hx != Bs {
		goto hS
	}
	Bt = m.G36
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)+44))
	Bv = m.T0[Bu].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	dm = Bv
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dm
	if dm == 0 {
		cD = aj
		goto n
	}
	BD = *(*int32)(unsafe.Add(a, uint32(aj)))
	hz = BD
	b2 = dm
	goto hP
hS:
	Bw = m.G35
	if hx == Bw {
		Bx = m.G35
		By = *(*int32)(unsafe.Add(a, uint32(Bx)+44))
		Bz = m.T0[By].(func(*base.Module, int32) int32)(m, aj)
		a = m.M
		dm = Bz
		goto cH
	}
	BA = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[56])))
	BC = m.Env.PyObject_Format(m, aj, BB)
	a = m.M
	dm = BC
	goto cH
hQ:
	BF = m.G36
	if hA != BF {
		goto hT
	}
	BG = m.G36
	BH = *(*int32)(unsafe.Add(a, uint32(BG)+44))
	BI = m.T0[BH].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	eA = BI
cI:
	if eA == 0 {
		goto cC
	}
	at = eA
	goto cG
hT:
	BJ = m.G35
	if hA == BJ {
		BK = m.G35
		BL = *(*int32)(unsafe.Add(a, uint32(BK)+44))
		BM = m.T0[BL].(func(*base.Module, int32) int32)(m, D)
		a = m.M
		eA = BM
		goto cI
	}
	BN = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[56])))
	BP = m.Env.PyObject_Format(m, D, BO)
	a = m.M
	eA = BP
	goto cI
hR:
	BU = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[57])))
	BV = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	pv = *(*int32)(unsafe.Add(a, uint32(BV)+72))
	if pv == 0 {
		goto hU
	}
	BW = m.T0[pv].(func(*base.Module, int32, int32) int32)(m, eB, pu)
	a = m.M
	ak = BW
hV:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ak
	if ak == 0 {
		cD = at
		goto n
	}
	hB = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	BY = m.G17
	if hB != BY {
		goto hW
	}
	hC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hC {
		px = hC
		goto hX
	}
	pw = hC + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = pw
	px = pw
hX:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ak
	eC = ak
	hD = px
hY:
	if 1073741823 < hD {
		goto cJ
	}
	py = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = py
	if py != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	hE = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Cb = m.G17
	if hE != Cb {
		goto hZ
	}
	pz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < pz {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = pz + 1
h0:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = L
	eD = L
h1:
	Cn = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = Co
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b2
	pA = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = at
	pB = *(*int32)(unsafe.Add(a, uint32(at)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = eC
	Cp = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	Cq = *(*int32)(unsafe.Add(a, uint32(at)+8))
	Cr = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	Cs = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	eE = 25
	eF = 31
	eG = 2
	eH = 7
	pC = *(*int32)(unsafe.Add(a, uint32(eC)+16))
	pD = *(*int32)(unsafe.Add(a, uint32(eD)+16))
	a4 = Fn8783(m, b+448, 5, Cp+Cq+Cr+Cs+1, pB<<(uint(eE)%32)>>(uint(eF)%32)+int32(uint32(pB)>>(uint(eG)%32))&eH|(pA<<(uint(eE)%32)>>(uint(eF)%32)+int32(uint32(pA)>>(uint(eG)%32))&eH)|(pC<<(uint(eE)%32)>>(uint(eF)%32)+int32(uint32(pC)>>(uint(eG)%32))&eH)|(pD<<(uint(eE)%32)>>(uint(eF)%32)+int32(uint32(pD)>>(uint(eG)%32))&eH))
	a = m.M
	if a4 == 0 {
		cD = at
		goto n
	}
	pE = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < pE {
		goto cK
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = pF
	if pF != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	pG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < pG {
		goto cL
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = pH
	if pH != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cL:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+508))
	pI = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < pI {
		goto cM
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = pJ
	if pJ != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	hG = *(*int32)(unsafe.Add(a, uint32(b)+504))
	pK = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < pK {
		goto cN
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = pL
	if pL != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	pM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if pM <= eI {
		goto cO
	}
	if eI <= pM>>1 {
		goto cO
	}
	pN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pN {
		goto h2
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = pN + 1
h2:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eI + 1
	Ct = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(Ct+eI<<2))) = a4
	goto cD
hU:
	BX = m.Env.PyObject_GetAttr(m, eB, pu)
	a = m.M
	ak = BX
	goto hV
hW:
	BZ = m.G36
	if hB != BZ {
		goto h3
	}
	B0 = m.G36
	B1 = *(*int32)(unsafe.Add(a, uint32(B0)+44))
	B2 = m.T0[B1].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	dn = B2
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dn
	if dn == 0 {
		cD = at
		goto n
	}
	Ca = *(*int32)(unsafe.Add(a, uint32(ak)))
	eC = dn
	hD = Ca
	goto hY
h3:
	B3 = m.G35
	if hB == B3 {
		B4 = m.G35
		B5 = *(*int32)(unsafe.Add(a, uint32(B4)+44))
		B6 = m.T0[B5].(func(*base.Module, int32) int32)(m, ak)
		a = m.M
		dn = B6
		goto cP
	}
	B7 = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[56])))
	B9 = m.Env.PyObject_Format(m, ak, B8)
	a = m.M
	dn = B9
	goto cP
hZ:
	Cc = m.G36
	if hE != Cc {
		goto h4
	}
	Cd = m.G36
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)+44))
	Cf = m.T0[Ce].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	do = Cf
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = do
	if do == 0 {
		cD = at
		goto n
	}
	eD = do
	goto h1
h4:
	Cg = m.G35
	if hE == Cg {
		Ch = m.G35
		Ci = *(*int32)(unsafe.Add(a, uint32(Ch)+44))
		Cj = m.T0[Ci].(func(*base.Module, int32) int32)(m, L)
		a = m.M
		do = Cj
		goto cQ
	}
	Ck = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[56])))
	Cm = m.Env.PyObject_Format(m, L, Cl)
	a = m.M
	do = Cm
	goto cQ
cO:
	Cu = m.Env.PyList_Append(m, f, a4)
	a = m.M
	if Cu != -1 {
		goto cD
	}
	eK = 0
	eL = a4
	eM = 192
	eN = dg
	eO = aR
	goto aw
cE:
	Cw = m.Env.PyList_Append(m, f, L)
	a = m.M
	if Cw != -1 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = pX
	p0 = m.G1
	if ey != 0 {
		goto h5
	}
	p1 = 30434
h6:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = p0 + p1
	Cy = m.G25
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)))
	CA = m.Env.PyErr_Format(m, Cz, p0+59554, b+224)
	a = m.M
	aV = eP
	aW = 189
	aX = V
	aY = W
	goto d
h5:
	p1 = 123923
	goto h6
dR:
	CF = m.G5
	CG = m.G1
	if l1 == CF {
		goto cR
	}
	CH = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[72])))
	CI = m.G59
	if bD == CI {
		goto cR
	}
	if l1 != CH {
		goto h7
	}
cR:
	CJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(CJ)+28))
	if eQ != 0 {
		goto h8
	}
	p5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p5 + 20254
	CK = m.G15
	CL = *(*int32)(unsafe.Add(a, uint32(CK)))
	CM = m.Env.PyErr_Format(m, CL, p5+76954, b+80)
	a = m.M
	b9 = 0
	ca = 215
	goto j
dS:
	p3 = 0
	p4 = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if p3 <= p4 {
		ro = p4
		goto dT
	}
	b9 = p3
	ca = 211
	goto j
cS:
	X = rl
	Y = 0
	Z = rm
	aa = rn
	goto b
h7:
	Dy = m.G35
	if bD == Dy {
		goto v
	}
	if p2&16777216 != 0 {
		goto v
	}
	Dz = m.G35
	DA = m.Env.PyType_IsSubtype(m, bD, Dz)
	a = m.M
	if DA != 0 {
		goto v
	}
	qs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	DB = m.G52
	if qs == DB {
		goto v
	}
	DC = m.G52
	DD = m.Env.PyType_IsSubtype(m, qs, DC)
	a = m.M
	if DD == 0 {
		goto h9
	}
v:
	DE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(DE)+28))
	if eW != 0 {
		goto ia
	}
	qt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = qt + 20254
	DF = m.G15
	DG = *(*int32)(unsafe.Add(a, uint32(DF)))
	DH = m.Env.PyErr_Format(m, DG, qt+76954, b+16)
	a = m.M
	qu = 0
	a7 = qu
	a8 = qu
	a9 = 217
	goto g
h8:
	CN = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[73])))
	CO = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	p7 = *(*int32)(unsafe.Add(a, uint32(CO)+72))
	if p7 == 0 {
		goto ib
	}
	CP = m.T0[p7].(func(*base.Module, int32, int32) int32)(m, eQ, p6)
	a = m.M
	al = CP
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
	CR = m.G17
	if hN != CR {
		goto id
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < p8 {
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = p8 + 1
ie:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = al
	b3 = al
ig:
	p9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < p9 {
		goto cT
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = qa
	if qa != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cT:
	C3 = m.G1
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
	CQ = m.Env.PyObject_GetAttr(m, eQ, p6)
	a = m.M
	al = CQ
	goto ic
id:
	CS = m.G36
	if hN != CS {
		goto ii
	}
	CT = m.G36
	CU = *(*int32)(unsafe.Add(a, uint32(CT)+44))
	CV = m.T0[CU].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	dp = CV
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
	CW = m.G35
	if hN == CW {
		CX = m.G35
		CY = *(*int32)(unsafe.Add(a, uint32(CX)+44))
		CZ = m.T0[CY].(func(*base.Module, int32) int32)(m, al)
		a = m.M
		dp = CZ
		goto cU
	}
	C0 = m.G1
	C1 = *(*int32)(unsafe.Add(a, uint32(C0)+uint32(_consts[56])))
	C2 = m.Env.PyObject_Format(m, al, C1)
	a = m.M
	dp = C2
	goto cU
ih:
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[56])))
	C5 = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	C6 = m.G17
	if C5 != C6 {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dq
	eR = dq
ik:
	C7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(C7)+28))
	if eS != 0 {
		goto il
	}
	qb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = qb + 20254
	C8 = m.G15
	C9 = *(*int32)(unsafe.Add(a, uint32(C8)))
	Da = m.Env.PyErr_Format(m, C9, qb+76954, b+96)
	a = m.M
	qc = 0
	X = qc
	Y = qc
	Z = a5
	aa = bv
	goto b
ij:
	hP = Fn8766(m, dq, C4)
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
	Db = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(Db)+uint32(_consts[57])))
	Dc = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	qe = *(*int32)(unsafe.Add(a, uint32(Dc)+72))
	if qe == 0 {
		goto im
	}
	Dd = m.T0[qe].(func(*base.Module, int32, int32) int32)(m, eS, qd)
	a = m.M
	am = Dd
in:
	if am == 0 {
		aK = a5
		aL = bv
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	Df = m.G17
	if hQ != Df {
		goto io
	}
	qf = *(*int32)(unsafe.Add(a, uint32(am)))
	if qf <= 1073741823 {
		goto ip
	}
	aS = am
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b3
	qi = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = eR
	qj = *(*int32)(unsafe.Add(a, uint32(eR)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = aS
	Ds = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	Dt = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	Du = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	hS = 25
	hT = 31
	hU = 2
	hV = 7
	qk = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	hW = Fn8783(m, b+436, 3, Ds+Dt+Du, qj<<(uint(hS)%32)>>(uint(hT)%32)+int32(uint32(qj)>>(uint(hU)%32))&hV|(qi<<(uint(hS)%32)>>(uint(hT)%32)+int32(uint32(qi)>>(uint(hU)%32))&hV)|(qk<<(uint(hS)%32)>>(uint(hT)%32)+int32(uint32(qk)>>(uint(hU)%32))&hV))
	a = m.M
	if hW == 0 {
		rl = aS
		rm = a5
		rn = bv
		goto cS
	}
	ql = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ql {
		goto cV
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = qm
	if qm != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(b)+508))
	qn = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < qn {
		goto cW
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = qo
	if qo != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	qp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < qp {
		goto cX
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = qq
	if qq != 0 {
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
	De = m.Env.PyObject_GetAttr(m, eS, qd)
	a = m.M
	am = De
	goto in
cY:
	if 1073741823 < hR {
		aS = eU
		goto ax
	}
	qh = hR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qh
	if qh != 0 {
		aS = eU
		goto ax
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	aS = eU
	goto ax
io:
	Dg = m.G36
	if hQ != Dg {
		goto ir
	}
	Dh = m.G36
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)+44))
	Dj = m.T0[Di].(func(*base.Module, int32) int32)(m, am)
	a = m.M
	eT = Dj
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
	qg = qf + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = qg
	eU = am
	hR = qg
	goto cY
ir:
	Dk = m.G35
	if hQ == Dk {
		Dl = m.G35
		Dm = *(*int32)(unsafe.Add(a, uint32(Dl)+44))
		Dn = m.T0[Dm].(func(*base.Module, int32) int32)(m, am)
		a = m.M
		eT = Dn
		goto cZ
	}
	Do = m.G1
	Dp = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[56])))
	Dq = m.Env.PyObject_Format(m, am, Dp)
	a = m.M
	eT = Dq
	goto cZ
is:
	Dr = *(*int32)(unsafe.Add(a, uint32(am)))
	eU = eT
	hR = Dr
	goto cY
iq:
	*(*int32)(unsafe.Add(a, uint32(eV)+16)) = hW
	Dv = m.G31
	qr = *(*int32)(unsafe.Add(a, uint32(Dv)))
	if 1073741823 < qr {
		goto it
	}
	Dw = m.G31
	*(*int32)(unsafe.Add(a, uint32(Dw))) = qr + 1
it:
	Dx = m.G31
	*(*int32)(unsafe.Add(a, uint32(eV)+20)) = Dx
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
	Eu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Ev = int32(*(*uint8)(unsafe.Add(a, uint32(Eu)+87)))
	if Ev&24 == 0 {
		goto iu
	}
	Ew = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(Ew)+28))
	if e2 != 0 {
		goto iv
	}
	qT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qT + 20254
	Ex = m.G15
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)))
	Ez = m.Env.PyErr_Format(m, Ey, qT+76954, b+48)
	a = m.M
	qU = 0
	a7 = qU
	a8 = qU
	a9 = 219
	goto g
ia:
	DI = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[74])))
	DJ = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	qw = *(*int32)(unsafe.Add(a, uint32(DJ)+72))
	if qw == 0 {
		goto iw
	}
	DK = m.T0[qw].(func(*base.Module, int32, int32) int32)(m, eW, qv)
	a = m.M
	an = DK
ix:
	bw = 0
	b4 = 217
	if an == bw {
		aK = b4
		aL = bw
		goto c
	}
	hY = *(*int32)(unsafe.Add(a, uint32(an)+4))
	DM = m.G17
	if hY != DM {
		goto iy
	}
	qx = *(*int32)(unsafe.Add(a, uint32(an)))
	if qx <= 1073741823 {
		goto iz
	}
	au = an
ay:
	DZ = m.G1
	eZ = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if eZ == 0 {
		goto c0
	}
	D0 = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[56])))
	D1 = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	D2 = m.G17
	if D1 == D2 {
		aT = eZ
		goto iA
	}
	qA = Fn8766(m, eZ, D0)
	a = m.M
	if qA == 0 {
		goto c0
	}
	aT = qA
iA:
	D3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(D3)+28))
	if e0 != 0 {
		goto iB
	}
	qB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = qB + 20254
	D4 = m.G15
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)))
	D6 = m.Env.PyErr_Format(m, D5, qB+76954, b+32)
	a = m.M
	X = aT
	Y = au
	Z = b4
	aa = bw
	goto b
iw:
	DL = m.Env.PyObject_GetAttr(m, eW, qv)
	a = m.M
	an = DL
	goto ix
c2:
	if 1073741823 < hZ {
		au = eY
		goto ay
	}
	qz = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = qz
	if qz != 0 {
		au = eY
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	au = eY
	goto ay
iy:
	DN = m.G36
	if hY != DN {
		goto iC
	}
	DO = m.G36
	DP = *(*int32)(unsafe.Add(a, uint32(DO)+44))
	DQ = m.T0[DP].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	eX = DQ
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
	qy = qx + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = qy
	eY = an
	hZ = qy
	goto c2
iC:
	DR = m.G35
	if hY == DR {
		DS = m.G35
		DT = *(*int32)(unsafe.Add(a, uint32(DS)+44))
		DU = m.T0[DT].(func(*base.Module, int32) int32)(m, an)
		a = m.M
		eX = DU
		goto c3
	}
	DV = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[56])))
	DX = m.Env.PyObject_Format(m, an, DW)
	a = m.M
	eX = DX
	goto c3
iD:
	DY = *(*int32)(unsafe.Add(a, uint32(an)))
	eY = eX
	hZ = DY
	goto c2
iB:
	D7 = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(D7)+uint32(_consts[57])))
	D8 = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	qD = *(*int32)(unsafe.Add(a, uint32(D8)+72))
	if qD == 0 {
		goto iE
	}
	D9 = m.T0[qD].(func(*base.Module, int32, int32) int32)(m, e0, qC)
	a = m.M
	ao = D9
iF:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ao
	if ao == 0 {
		goto c1
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	Eb = m.G17
	if h0 != Eb {
		goto iG
	}
	qE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qE {
		goto iH
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = qE + 1
iH:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ao
	e1 = ao
iI:
	qF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qF {
		goto c4
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = qG
	if qG != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = au
	qH = *(*int32)(unsafe.Add(a, uint32(au)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = aT
	qI = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = e1
	En = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	Eo = *(*int32)(unsafe.Add(a, uint32(au)+8))
	Ep = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	h1 = 25
	h2 = 31
	h3 = 2
	h4 = 7
	qJ = *(*int32)(unsafe.Add(a, uint32(e1)+16))
	qK = Fn8783(m, b+436, 3, En+Eo+Ep, qI<<(uint(h1)%32)>>(uint(h2)%32)+int32(uint32(qI)>>(uint(h3)%32))&h4|(qH<<(uint(h1)%32)>>(uint(h2)%32)+int32(uint32(qH)>>(uint(h3)%32))&h4)|(qJ<<(uint(h1)%32)>>(uint(h2)%32)+int32(uint32(qJ)>>(uint(h3)%32))&h4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = qK
	if qK != 0 {
		goto iJ
	}
	X = aT
	Y = au
	Z = b4
	aa = bw
	goto b
iE:
	Ea = m.Env.PyObject_GetAttr(m, e0, qC)
	a = m.M
	ao = Ea
	goto iF
iG:
	Ec = m.G36
	if h0 != Ec {
		goto iK
	}
	Ed = m.G36
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)+44))
	Ef = m.T0[Ee].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	dr = Ef
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dr
	if dr == 0 {
		goto c1
	}
	e1 = dr
	goto iI
iK:
	Eg = m.G35
	if h0 == Eg {
		Eh = m.G35
		Ei = *(*int32)(unsafe.Add(a, uint32(Eh)+44))
		Ej = m.T0[Ei].(func(*base.Module, int32) int32)(m, ao)
		a = m.M
		dr = Ej
		goto c5
	}
	Ek = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[56])))
	Em = m.Env.PyObject_Format(m, ao, El)
	a = m.M
	dr = Em
	goto c5
iJ:
	qL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < qL {
		goto c6
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = qM
	if qM != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
c6:
	qN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < qN {
		goto c7
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = qO
	if qO != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
c7:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+516))
	qP = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < qP {
		goto c8
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = qQ
	if qQ != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
c8:
	ds = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ds
	if ds == 0 {
		qR = 0
		X = qR
		Y = qR
		Z = b4
		aa = bw
		goto b
	}
	Eq = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(ds)+16)) = Eq
	Er = m.G31
	qS = *(*int32)(unsafe.Add(a, uint32(Er)))
	if 1073741823 < qS {
		goto iL
	}
	Es = m.G31
	*(*int32)(unsafe.Add(a, uint32(Es))) = qS + 1
iL:
	Et = m.G31
	*(*int32)(unsafe.Add(a, uint32(ds)+20)) = Et
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = h6
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = h6
	cb = ds
	cc = h6
	goto i
iu:
	ri = 0
	rj = 220
	ik = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if ik != 0 {
		goto iM
	}
	a7 = ri
	a8 = 0
	a9 = rj
	goto g
iv:
	EA = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[75])))
	EB = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	qW = *(*int32)(unsafe.Add(a, uint32(EB)+72))
	if qW == 0 {
		goto iN
	}
	EC = m.T0[qW].(func(*base.Module, int32, int32) int32)(m, e2, qV)
	a = m.M
	ap = EC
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
	EE = m.G17
	if h7 != EE {
		goto iP
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < h8 {
		qY = h8
		goto iQ
	}
	qX = h8 + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = qX
	qY = qX
iQ:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ap
	b5 = ap
	h9 = qY
iR:
	if 1073741823 < h9 {
		goto c9
	}
	qZ = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = qZ
	if qZ != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
c9:
	ER = m.G1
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
	ED = m.Env.PyObject_GetAttr(m, e2, qV)
	a = m.M
	ap = ED
	goto iO
iP:
	EF = m.G36
	if h7 != EF {
		goto iT
	}
	EG = m.G36
	EH = *(*int32)(unsafe.Add(a, uint32(EG)+44))
	EI = m.T0[EH].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	dt = EI
da:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dt
	if dt == 0 {
		aK = a6
		aL = bx
		goto c
	}
	EQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	b5 = dt
	h9 = EQ
	goto iR
iT:
	EJ = m.G35
	if h7 == EJ {
		EK = m.G35
		EL = *(*int32)(unsafe.Add(a, uint32(EK)+44))
		EM = m.T0[EL].(func(*base.Module, int32) int32)(m, ap)
		a = m.M
		dt = EM
		goto da
	}
	EN = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[56])))
	EP = m.Env.PyObject_Format(m, ap, EO)
	a = m.M
	dt = EP
	goto da
iS:
	ES = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[56])))
	ET = *(*int32)(unsafe.Add(a, uint32(du)+4))
	EU = m.G17
	if ET != EU {
		goto iU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = du
	b6 = du
iV:
	EV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(EV)+28))
	if e3 != 0 {
		goto iW
	}
	q0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q0 + 20254
	EW = m.G15
	EX = *(*int32)(unsafe.Add(a, uint32(EW)))
	EY = m.Env.PyErr_Format(m, EX, q0+76954, b+64)
	a = m.M
	q1 = 0
	X = q1
	Y = q1
	Z = a6
	aa = bx
	goto b
iU:
	ib = Fn8766(m, du, ES)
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
	EZ = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[57])))
	E0 = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	q3 = *(*int32)(unsafe.Add(a, uint32(E0)+72))
	if q3 == 0 {
		goto iX
	}
	E1 = m.T0[q3].(func(*base.Module, int32, int32) int32)(m, e3, q2)
	a = m.M
	aq = E1
iY:
	if aq == 0 {
		aK = a6
		aL = bx
		goto c
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	E3 = m.G17
	if ic != E3 {
		goto iZ
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if q4 <= 1073741823 {
		goto i0
	}
	aU = aq
az:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b5
	q7 = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b6
	q8 = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = aU
	Fg = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	Fh = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	Fi = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ie = 25
	ig = 31
	ih = 2
	ii = 7
	q9 = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	ij = Fn8783(m, b+436, 3, Fg+Fh+Fi, q8<<(uint(ie)%32)>>(uint(ig)%32)+int32(uint32(q8)>>(uint(ih)%32))&ii|(q7<<(uint(ie)%32)>>(uint(ig)%32)+int32(uint32(q7)>>(uint(ih)%32))&ii)|(q9<<(uint(ie)%32)>>(uint(ig)%32)+int32(uint32(q9)>>(uint(ih)%32))&ii))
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
	E2 = m.Env.PyObject_GetAttr(m, e3, q2)
	a = m.M
	aq = E2
	goto iY
db:
	if 1073741823 < id {
		aU = e5
		goto az
	}
	q6 = id + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = q6
	if q6 != 0 {
		aU = e5
		goto az
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	aU = e5
	goto az
iZ:
	E4 = m.G36
	if ic != E4 {
		goto i2
	}
	E5 = m.G36
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)+44))
	E7 = m.T0[E6].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	e4 = E7
dc:
	if e4 == 0 {
		rl = aq
		rm = a6
		rn = bx
		goto cS
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(aq)))
	e5 = e4
	id = Ff
	goto db
i0:
	q5 = q4 + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = q5
	e5 = aq
	id = q5
	goto db
i2:
	E8 = m.G35
	if ic == E8 {
		E9 = m.G35
		Fa = *(*int32)(unsafe.Add(a, uint32(E9)+44))
		Fb = m.T0[Fa].(func(*base.Module, int32) int32)(m, aq)
		a = m.M
		e4 = Fb
		goto dc
	}
	Fc = m.G1
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[56])))
	Fe = m.Env.PyObject_Format(m, aq, Fd)
	a = m.M
	e4 = Fe
	goto dc
i1:
	ra = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ra {
		goto dd
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = rb
	if rb != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	rc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < rc {
		goto de
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = rd
	if rd != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	re = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < re {
		goto df
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = rf
	if rf != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
df:
	e6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e6 == 0 {
		rg = 0
		X = ij
		Y = rg
		Z = a6
		aa = rg
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e6)+16)) = ij
	Fj = m.G31
	rh = *(*int32)(unsafe.Add(a, uint32(Fj)))
	if 1073741823 < rh {
		goto i3
	}
	Fk = m.G31
	*(*int32)(unsafe.Add(a, uint32(Fk))) = rh + 1
i3:
	Fl = m.G31
	*(*int32)(unsafe.Add(a, uint32(e6)+20)) = Fl
	cb = e6
	cc = 0
	goto i
iM:
	e7 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e7 == 0 {
		a7 = ri
		a8 = ik
		a9 = rj
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e7)+16)) = ik
	Fm = m.G31
	rk = *(*int32)(unsafe.Add(a, uint32(Fm)))
	if 1073741823 < rk {
		goto i4
	}
	Fn = m.G31
	*(*int32)(unsafe.Add(a, uint32(Fn))) = rk + 1
i4:
	Fo = m.G31
	*(*int32)(unsafe.Add(a, uint32(e7)+20)) = Fo
	cb = e7
	cc = 0
	goto i
dU:
	Fs = m.G1
	e8 = 0
	by = 213
	e9 = m.Env.PyObject_Str(m, h)
	a = m.M
	if e9 == e8 {
		aK = by
		aL = e8
		goto c
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[56])))
	Fu = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	Fv = m.G17
	if Fu != Fv {
		goto i5
	}
	av = e9
i6:
	Fw = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[61])))
	Fx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	rt = *(*int32)(unsafe.Add(a, uint32(Fx)+72))
	if rt == 0 {
		goto i7
	}
	Fy = m.T0[rt].(func(*base.Module, int32, int32) int32)(m, j, rs)
	a = m.M
	bz = Fy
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
	rr = Fn8766(m, e9, Ft)
	a = m.M
	if rr == 0 {
		aK = by
		aL = e8
		goto c
	}
	av = rr
	goto i6
i7:
	Fz = m.Env.PyObject_GetAttr(m, j, rs)
	a = m.M
	bz = Fz
	goto i8
i9:
	ru = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[76])))
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[77])))
	if rv < 1 {
		goto dg
	}
	FA = *(*int32)(unsafe.Add(a, uint32(fa)+16))
	if FA != 32 {
		goto dg
	}
	rw = m.G1
	rx = rv + -1
	*(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[77]))) = rx
	b7 = *(*int32)(unsafe.Add(a, uint32(rw+961236+rx<<2)+1908))
	fK = 0
	*(*int64)(unsafe.Add(a, uint32(b7)+24)) = fK
	*(*int64)(unsafe.Add(a, uint32(b7)+16)) = fK
	*(*int64)(unsafe.Add(a, uint32(b7)+8)) = fK
	*(*int64)(unsafe.Add(a, uint32(b7))) = fK
	FB = m.Env.PyObject_Init(m, b7, fa)
	a = m.M
	m.Env.PyObject_GC_Track(m, b7)
	a = m.M
	bA = b7
ja:
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = c
	rC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rC {
		goto jb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = rC + 1
jb:
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = l1
	rD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < rD {
		goto jc
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = rD + 1
jc:
	FD = m.G2
	dv = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[78])))
	FF = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[79])))
	FG = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[80])))
	FH = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[81])))
	FI = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[82])))
	cE = Fn8785(m, FE, FD+5382, FF, bA, FG, FH, FI)
	a = m.M
	if cE == 0 {
		dw = bA
		goto aA
	}
	rE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rE {
		goto dh
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = rF
	if rF != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cE
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = im
	cF = Fn8626(m, bz, b+452, -2147483647, im)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cF
	if cF == 0 {
		r4 = bz
		r5 = av
		r6 = by
		r7 = 0
		r8 = im
		goto aN
	}
	rL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < rL {
		goto di
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = rM
	if rM != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
di:
	rN = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < rN {
		goto dj
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = rO
	if rO != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
dj:
	FJ = m.G1
	dx = m.Env.PyObject_Str(m, cF)
	a = m.M
	if dx != 0 {
		goto jd
	}
	rP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = rP
	a7 = rP
	a8 = av
	a9 = by
	goto g
aA:
	rG = 213
	rH = m.G1
	Fn8628(m, rH+32514, rG, rH+775)
	a = m.M
	rI = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < rI {
		goto dk
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = rJ
	if rJ != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
dk:
	rK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = rK
	X = bz
	Y = av
	Z = rG
	aa = rK
	goto b
dg:
	FC = *(*int32)(unsafe.Add(a, uint32(fa)+152))
	ry = m.T0[FC].(func(*base.Module, int32, int32) int32)(m, fa, 0)
	a = m.M
	if ry != 0 {
		bA = ry
		goto ja
	}
	rz = m.G5
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	if 1073741823 < rA {
		dw = rz
		goto aA
	}
	rB = m.G5
	*(*int32)(unsafe.Add(a, uint32(rB))) = rA + 1
	dw = rB
	goto aA
jd:
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[56])))
	FL = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	FM = m.G17
	if FL != FM {
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dx
	b8 = dx
jf:
	rQ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < rQ {
		goto dl
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = rR
	if rR != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
dl:
	rS = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = FN
	FO = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = FO
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = av
	rT = *(*int32)(unsafe.Add(a, uint32(av)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = b8
	FP = *(*int32)(unsafe.Add(a, uint32(av)+8))
	FQ = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	io = 2
	rU = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	rV = 25
	rW = 31
	rX = 7
	ip = Fn8783(m, b+480, 4, FP+FQ+io, rU<<(uint(rV)%32)>>(uint(rW)%32)+int32(uint32(rU)>>(uint(io)%32))&rX|(rT<<(uint(rV)%32)>>(uint(rW)%32)+int32(uint32(rT)>>(uint(io)%32))&rX))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ip
	if ip == 0 {
		b9 = av
		ca = by
		goto j
	}
	rY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < rY {
		goto dm
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rZ
	if rZ != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
dm:
	r0 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < r0 {
		goto dn
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = r1
	if r1 != 0 {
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
	in = Fn8766(m, dx, FK)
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
func Fn12625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var I, ka, b, dT, dU, dV, dW, cj, kb, kc, q, dX, dY, kd, dZ, ke int32
	var kf, d0, bf, d1, d2, d3, d4, d5, u, kg, kh, y, d6, d7, ki, kj int32
	var kk, kl, d8, d9, ea, eb, ec, km, kn, ed, bg, ee, ef, eg, eh, ei int32
	var ej, ko, kp, kq, kr, ek, el, em, en, ks, bh, kt, ku, kv, eo, kw int32
	var ep, eq, kx, ky, kz, kA, er, es, kB, et, eu, kC, ev, kD, ew, kE int32
	var ex, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, ck, kP, ey, ez, kQ int32
	var eA, eB, kR, kS, kT, eC, kU, eD, eE, kV, kW, eF, kX, kY, kZ, eG int32
	var eH, k0, eI, k1, eJ, k2, eK, k3, k4, k5, k6, k7, k8, k9, la, lb int32
	var lc, z, cl, e, eL, eM, ld, J, le, eN, lf, cm, lg, eO, K, lh int32
	var li, lj, lk, ll, bi, eP, eQ, lm, aF, cn, eR, co, eS, eT, eU, eV int32
	var aG, eW, cp, cq, cr, ln, lo, cs, eX, lp, lq, aH, eY, lr, ls, aI int32
	var eZ, bj, e0, e1, lt, lu, e2, bk, e3, e4, e5, e6, e7, lv, lw, e8 int32
	var bl, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int32
	var c, fo, lx, ct, ly, aJ, fp, fq, lz, lA, lB, fr, L, lC, fs, lD int32
	var ft, lE, lF, f, X, fu, fv, lG, lH, lI, fw, cu, fx, fy, fz, fA int32
	var lJ, lK, lL, lM, lN, lO, fB, cv, fC, lP, aK, lQ, bm, cw, fD, j int32
	var fE, lR, lS, aL, cx, fF, fG, fH, lT, lU, lV, lW, lX, lY, lZ, l9 int32
	var fI, fJ, ma, ao, fK, fL, cy, fM, h, d, aM, mb, fN, mc, md, cz int32
	var me, fO, N, mf, mg, mh, mi, mj, bn, fP, fQ, mk, fR, ml, aN, cA int32
	var fS, cB, fT, fU, fV, fW, aO, fX, cC, cD, cE, mm, mn, cF, fY, mo int32
	var cG, mp, fZ, O, mq, mr, ms, mt, mu, bo, f0, f1, mv, mw, mx, f2 int32
	var my, mz, f3, mA, mB, mC, mD, mE, f4, mF, mG, mH, mI, P, mJ, mK int32
	var mL, mM, mN, bp, f5, f6, cH, cI, S, mO, mP, aP, f7, bq, Y, mQ int32
	var r, f8, mR, g, cJ, f9, cK, ga, gb, cL, gc, gd, A, aQ, ge, gf int32
	var v, mS, cM, Z, mT, gg, cN, gh, cO, gi, mU, br, aa, ab, gj, gk int32
	var mV, cP, mW, aR, gl, gm, mX, mY, mZ, gn, B, m0, gp, m1, gq, m2 int32
	var m3, C, bs, gr, m4, m5, ap, aq, gs, gt, cQ, cR, gu, gv, T, ac int32
	var bt, bu, gw, s, gx, gy, gz, gA, gB, m6, gC, gD, m7, m8, m9, gE int32
	var na, gF, gG, bv, gH, gI, gJ, gK, bw, gL, gM, gN, bx, gO, gP, cS int32
	var gQ, nb, k, nc, ad, nd, w, ne, nf, ng, aS, cT, cU, gR, gS, cV int32
	var cW, gT, cX, nh, cY, gU, ni, gV, cZ, gW, c0, c1, gX, gY, c2, gZ int32
	var nj, t, by, nk, nl, g0, g1, nm, g2, g3, nn, no, bz, g4, g5, g6 int32
	var np, g7, nq, g8, nr, ns, ar, g9, c3, nt, nu, ha, bA, hb, hc, hd int32
	var he, nv, c4, nw, nx, ny, nz, hf, i, hg, c5, nA, nB, hh, nC, hi int32
	var nD, nE, Q, bB, c6, c7, nF, nG, U, hj, nH, hk, nI, hl, nJ, nK int32
	var ae, hm, hn, ho, hp, hq, hr, hs, ht, c8, nL, nM, nN, nO, nP, V int32
	var nQ, hu, nR, hv, nS, nT, as, hw, hx, hy, hz, aT, nU, nV, nW, nX int32
	var D, hA, hB, c9, nY, hC, hD, nZ, hE, n0, n1, n2, n3, hF, hG, x int32
	var l, n4, n5, hH, da, n6, n7, W, n8, hI, n9, hJ, oa, ob, R, hK int32
	var hL, hM, oc, od, aU, aV, hN, hO, db, dc, hP, hQ, bC, af, aW, bD int32
	var oe, of, at, hR, hS, hT, hU, og, oh, bE, hV, hW, hX, hY, oi, oj int32
	var bF, hZ, h0, h1, h2, ok, ol, bG, h3, h4, h5, h6, om, on, bH, h7 int32
	var h8, h9, ia, ib, aX, ic, id, oo, op, ie, oq, ig, or, os, ot, ou int32
	var ov, ih, ii, ij, ik, ow, ox, oy, oz, il, oA, oB, oC, im, E, in int32
	var io, oD, oE, bI, ip, iq, ir, oF, oG, bJ, is, it, iu, iv, oH, dd int32
	var iw, bK, ix, iy, iz, oI, oJ, oK, oL, oM, oN, aY, de, bL, df, dg int32
	var dh, oO, iA, iB, iC, bM, bN, bO, bP, bQ, bR, bS, bT, bU, iD, au int32
	var av, aw, ax, ay, bV, bW, bX, bY, bZ, b0, az, b1, ag, iE, iF, oP int32
	var oQ, oR, oS, oT, oU, di, dj, dk, dl, dm, dn, do, aZ, dp, dq, dr int32
	var ds, iG, oV, oW, iH, a0, iI, iJ, iK, iL, iM, dt, oX, oY, a1, iN int32
	var iO, ah, iP, iQ, iR, ai, iS, iT, iU, oZ, iV, du, o0, o1, a2, iW int32
	var iX, iY, o2, iZ, o3, i0, o4, o5, aj, i1, o6, o7, dv, a3, i2, i3 int32
	var dw, dx, i4, i5, i6, i7, i8, i9, a4, a5, dy, ja, jb, jc, jd, je int32
	var jf, jg, jh, ji, jj, jk, jl, jm, jn, b2, b3, jo, a6, a7, a8, a9 int32
	var ba, bb, bc, jp, b4, jq, jr, js, jt, ju, jv, F, G, H, jw, jx int32
	var n, o, p, dz, dA, dB, dC, dD, dE, dF, dG, jy, jz, jA, jB, jC int32
	var bd, jD, jE, jF, jG, be, b5, jH, jI, b6, jJ, jK, b7, jL, jM, jN int32
	var jO, jP, dH, dI, dJ, dK, dL, dM, dN, dO, dP, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, jQ, jR, ch, ak, aA, al, aB, ci, am, an, jS, jT int32
	var jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3 int32
	var o8, o9, j4, dQ, pa, j5, dR, pb, aC, pc, pd, pe, aD, aE, pf float64
	var pg, ph, j6, dS, j7, pi, pj, j8, j9 int64
	_, _, _ = kN, lb, n3
	I = 0
	ka = m.G0
	b = ka - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	dT = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < dT {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = dT + 1
by:
	dU = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < dU {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = dU + 1
bz:
	dV = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < dV {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = dV + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l3
	dW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < dW {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = dW + 1
bB:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	q = m.Env.PyObject_VectorcallMethod(m, kc, b+48, int32(-2147483647), cj)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < dX {
		goto al
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = dY
	if dY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if q != 0 {
		goto bC
	}
	n = l7
	o = cj
	p = 380
b:
	dz = l5
	dA = n
	dB = l8
	dC = b
	dD = o
	dE = q
	dF = 0
	dG = p
am:
	jy = 0
	jz = jy
	jA = dz
	jB = dA
	jC = dB
	bd = dC
	jD = dD
	jE = dE
	jF = dF
	jG = dG
	be = jy
bD:
	b5 = *(*int32)(unsafe.Add(a, uint32(bd)+124))
	if b5 == 0 {
		goto D
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jH {
		goto D
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jI
	if jI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
D:
	b6 = *(*int32)(unsafe.Add(a, uint32(bd)+120))
	if b6 == 0 {
		goto E
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jJ {
		goto E
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jK
	if jK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
E:
	b7 = *(*int32)(unsafe.Add(a, uint32(bd)+116))
	if b7 == 0 {
		goto F
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jL {
		goto F
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jM
	if jM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
F:
	if be == 0 {
		goto G
	}
	jN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jN {
		goto G
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = jO
	if jO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
G:
	jP = m.G1
	Fn12445(m, jP+53142, jG, jP+903)
	a = m.M
	dH = 0
	dI = jz
	dJ = jA
	dK = jB
	dL = jC
	dM = bd
	dN = jD
	dO = jE
	dP = jF
bE:
	if dO == 0 {
		ch = dH
		ak = dI
		aA = dJ
		al = dK
		aB = dL
		ci = dM
		am = dN
		an = dP
		goto H
	}
	b8 = dH
	b9 = dI
	ca = dJ
	cb = dK
	cc = dL
	cd = dM
	ce = dN
	cf = dO
	cg = dP
bF:
	jQ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jQ {
		ch = b8
		ak = b9
		aA = ca
		al = cb
		aB = cc
		ci = cd
		am = ce
		an = cg
		goto H
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jR
	if jR != 0 {
		ch = b8
		ak = b9
		aA = ca
		al = cb
		aB = cc
		ci = cd
		am = ce
		an = cg
		goto H
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	ch = b8
	ak = b9
	aA = ca
	al = cb
	aB = cc
	ci = cd
	am = ce
	an = cg
H:
	if am == 0 {
		goto I
	}
	jS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jS {
		goto I
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jT
	if jT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
I:
	if an == 0 {
		goto J
	}
	jU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jU {
		goto J
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jV
	if jV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	if ak == 0 {
		goto K
	}
	jW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jW {
		goto K
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jX
	if jX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
K:
	jY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jY {
		goto an
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jZ
	if jZ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
an:
	if al == 0 {
		goto L
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < j0 {
		goto L
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = j1
	if j1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	j2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < j2 {
		goto ao
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = j3
	if j3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ao:
	m.G0 = ci + 128
	return ch
bC:
	kd = m.G5
	if l2 == kd {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dZ {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dZ + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	d0 = 0
	bf = m.Env.PyObject_VectorcallMethod(m, kf, b+48, int32(-2147483646), d0)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d1 {
		goto ap
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d2
	if d2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bf != 0 {
		goto bH
	}
	n = l7
	o = d0
	p = 386
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l1
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d5 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d5 + 1
bI:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	y = m.Env.PyObject_VectorcallMethod(m, kh, b+48, int32(-2147483647), u)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d6 {
		goto aq
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d7
	if d7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if y != 0 {
		goto bJ
	}
	n = l7
	o = u
	p = 387
	goto b
bH:
	d3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < d3 {
		goto q
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = d4
	if d4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto q
bJ:
	ki = m.G31
	if y == ki {
		goto ar
	}
	kj = m.G30
	if y == kj {
		goto ar
	}
	kk = m.G5
	if y != kk {
		goto bK
	}
ar:
	kl = m.G31
	d9 = base.B2i32(y == kl)
bL:
	ea = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ea {
		goto as
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eb
	if eb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	if d9 == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	ec = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ec {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ec + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	ed = 0
	bg = m.Env.PyObject_VectorcallMethod(m, kn, b+48, int32(-2147483645), ed)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ee {
		goto at
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ef
	if ef != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bg != 0 {
		goto bO
	}
	n = l7
	o = ed
	p = 388
	goto b
e:
	jw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jw {
		n = F
		o = u
		p = H
		goto b
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jx
	if jx != 0 {
		n = F
		o = u
		p = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	n = F
	o = u
	p = H
	goto b
bK:
	d8 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= d8 {
		d9 = d8
		goto bL
	}
	F = l7
	G = y
	H = 387
	goto e
M:
	n = l7
	o = u
	p = 391
	goto b
au:
	fo = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[89])))
	ct = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[90])))
	ly = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, lx, ct, ly)
	a = m.M
	if aJ == 0 {
		goto bP
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fp {
		L = aJ
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fp + 1
	L = aJ
av:
	lC = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[91])))
	lD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(lD)+72))
	if ft == 0 {
		goto bQ
	}
	lE = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, L, fs)
	a = m.M
	f = lE
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	X = 398
	if f == 0 {
		F = c
		G = L
		H = X
		goto e
	}
	fu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fu {
		goto aw
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fv
	if fv != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	lG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lH = m.G36
	lI = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[92])))
	if lG != lH {
		goto bS
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cu&1 == 0 {
		goto bT
	}
	fx = *(*int32)(unsafe.Add(a, uint32(f)))
	if fx <= 1073741823 {
		goto bU
	}
	j = f
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lR = m.G36
	lS = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[93])))
	if fE != lR {
		goto bV
	}
	cx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cx&1 == 0 {
		goto bW
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fF {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fF + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
bY:
	fK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fK {
		goto ax
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fL
	if fL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		h = cy
		goto bZ
	}
	fM = cy + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fM
	h = fM
bZ:
	d = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mb = m.G35
	if aM != mb {
		goto b0
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mc = m.G35
	if fN != mc {
		goto b1
	}
	pd = *(*float64)(unsafe.Add(a, uint32(d)+8))
	pe = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_lt(pd, pe) != 0 {
		r = d
		goto d
	}
	g = h
a:
	if 1073741823 < g {
		cK = c
		goto ay
	}
	cJ = c
	f9 = g
b2:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = f9 + 1
	cK = cJ
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cK
	ga = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ga {
		goto az
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gb
	if gb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gc = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gc {
		goto aA
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gd
	if gd != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aA:
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ + 1
	if aQ == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ge = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ge {
		goto aB
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gf
	if gf != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(v)+92))
	cM = mS
b3:
	Z = *(*int32)(unsafe.Add(a, uint32(cM)))
	if Z == 0 {
		goto b4
	}
	mT = m.G5
	if Z != mT {
		goto b5
	}
b4:
	gg = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	if gg != 0 {
		cM = gg
		goto b3
	}
	cN = 0
	br = cN
	aa = cN
	ab = cN
b6:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gj
	gk = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[89])))
	cP = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[94])))
	mW = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, mV, cP, mW)
	a = m.M
	if aR == gj {
		goto b7
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gl {
		B = aR
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gl + 1
	B = aR
aC:
	m0 = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[95])))
	m1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(m1)+72))
	if gq == 0 {
		goto b8
	}
	m2 = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, B, gp)
	a = m.M
	C = m2
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		goto ca
	}
	if 1073741823 < bs {
		goto aD
	}
	gr = bs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gr
	if gr != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aD:
	m4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m5 = m.G43
	if m4 == m5 {
		goto cb
	}
	T = 0
	ac = C
	bt = -2147483644
	bu = b + 48 | 4
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	gw = 0
	s = Fn12434(m, ac, bu, bt, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	if T == gw {
		goto Q
	}
	gx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gx {
		goto Q
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gy
	if gy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gz {
		goto aE
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gA
	if gA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aE:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gB
	if s == gB {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	m6 = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[96])))
	if s == gC {
		goto cd
	}
	gD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m7 = m.G36
	if gD != m7 {
		goto ce
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ds = m8 & 1
aF:
	if ds == 0 {
		goto cf
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	iG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iG {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iG + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	iH = 0
	a0 = m.Env.PyObject_VectorcallMethod(m, oW, b+48, int32(-2147483645), iH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a0
	iI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iI {
		goto aG
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iJ
	if iJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if a0 != 0 {
		goto ch
	}
	b2 = 440
	b3 = iH
R:
	jo = 0
	a6 = jo
	a7 = l5
	a8 = l8
	a9 = s
	ba = jo
	bb = b2
	bc = b3
r:
	jp = *(*int32)(unsafe.Add(a, uint32(v)+92))
	b4 = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = br
	if b4 == 0 {
		goto S
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jq {
		goto S
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jr
	if jr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
S:
	if aa == 0 {
		goto T
	}
	js = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < js {
		goto T
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jt
	if jt != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
T:
	if ab == 0 {
		goto U
	}
	ju = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ju {
		goto U
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jv
	if jv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
U:
	jz = a6
	jA = a7
	jB = A
	jC = a8
	bd = b
	jD = a9
	jE = q
	jF = ba
	jG = bb
	be = bc
	goto bD
m:
	c = e
	goto au
aH:
	fn = 0
	b8 = fk
	b9 = fn
	ca = l5
	cb = fl
	cc = l8
	cd = b
	ce = fm
	cf = q
	cg = fn
	goto bF
ci:
	fk = fd
	fl = e
	fm = 0
	goto aH
aI:
	fk = fi
	fl = fj
	fm = 0
	goto aH
aJ:
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(fh))) = ff + 1
	fi = fh
	fj = fg
	goto aI
bM:
	ko = m.G31
	if l6 == ko {
		goto aK
	}
	kp = m.G30
	if l6 == kp {
		goto aK
	}
	kq = m.G5
	if l6 != kq {
		goto cj
	}
aK:
	kr = m.G31
	em = base.B2i32(l6 == kr)
ck:
	if em == 0 {
		c = l7
		goto au
	}
	en = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ks = m.G35
	if en != ks {
		goto cl
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	kt = m.G35
	if bh != kt {
		goto cm
	}
	o8 = *(*float64)(unsafe.Add(a, uint32(l6)+8))
	o9 = *(*float64)(unsafe.Add(a, uint32(l8)+8))
	ku = m.Env.PyFloat_FromDouble(m, base.F64_sub(o8, o9))
	a = m.M
	z = ku
f:
	if z == 0 {
		goto M
	}
	e = z
s:
	eL = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < eL {
		goto aL
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = eM
	if eM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
aL:
	ld = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[96])))
	le = m.G5
	if J == le {
		goto aM
	}
	if e == J {
		goto g
	}
	eN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lf = m.G35
	if eN != lf {
		goto cn
	}
	aC = *(*float64)(unsafe.Add(a, uint32(e)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if 15 < uint32(cm) {
		goto co
	}
	lg = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if base.F64_le(aC, base.F64_convert_i32_s(lg*(1-cm&3))) != 0 {
		goto g
	}
	goto m
bO:
	eg = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eg {
		goto aN
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eh
	if eh != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aN:
	ei = m.G5
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	if ej < 1073741824 {
		ff = ej
		fg = l7
		goto aJ
	}
	fi = ei
	fj = l7
	goto aI
cj:
	ek = 0
	el = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if ek <= el {
		em = el
		goto ck
	}
	dz = l5
	dA = l7
	dB = l8
	dC = b
	dD = 0
	dE = q
	dF = ek
	dG = 390
	goto am
V:
	*(*int32)(unsafe.Add(a, uint32(l6))) = cl + 1
	e = l6
	goto s
cl:
	kO = m.G36
	if en != kO {
		goto cp
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	kP = m.G36
	if ck != kP {
		goto cq
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if 15 < uint32(ey) {
		goto cr
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if 15 < uint32(ez) {
		goto aO
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l8)+12))
	eA = kQ * (1 - ez&3)
	if eA != 0 {
		goto cs
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741824 <= eB {
		e = l6
		goto s
	}
	cl = eB
	goto V
cm:
	kv = m.G36
	if bh != kv {
		goto ct
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if 15 < uint32(eo) {
		goto cu
	}
	kw = *(*int32)(unsafe.Add(a, uint32(l8)+12))
	ep = kw * (1 - eo&3)
	if ep != 0 {
		goto cv
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l6)))
	if eq < 1073741824 {
		cl = eq
		goto V
	}
	e = l6
	goto s
ct:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+87)))
	if kz&1 == 0 {
		goto W
	}
	kA = m.G35
	er = *(*int32)(unsafe.Add(a, uint32(kA)+48))
	if er == 0 {
		goto W
	}
	es = *(*int32)(unsafe.Add(a, uint32(er)+4))
	if es == 0 {
		goto W
	}
	kB = m.T0[es].(func(*base.Module, int32, int32) int32)(m, l6, l8)
	a = m.M
	z = kB
	goto f
X:
	pa = *(*float64)(unsafe.Add(a, uint32(l6)+8))
	ky = m.Env.PyFloat_FromDouble(m, base.F64_sub(pa, dQ))
	a = m.M
	z = ky
	goto f
cv:
	dQ = base.F64_convert_i32_s(ep)
	goto X
cu:
	j4 = m.Env.PyLong_AsDouble(m, l8)
	a = m.M
	if base.F64_ne(j4, float64(-1)) != 0 {
		dQ = j4
		goto X
	}
	kx = m.Env.PyErr_Occurred(m)
	a = m.M
	if kx == 0 {
		dQ = float64(-1)
		goto X
	}
	goto M
W:
	et = *(*int32)(unsafe.Add(a, uint32(bh)+48))
	if et == 0 {
		goto t
	}
	eu = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if eu == 0 {
		goto t
	}
	kC = m.G41
	ev = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, l6, l8)
	a = m.M
	if kC != ev {
		z = ev
		goto f
	}
	kD = m.G41
	ew = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < ew {
		goto t
	}
	kE = m.G41
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = ex
	if ex != 0 {
		goto t
	}
	kF = m.G41
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 45
	kG = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+12))
	kI = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kH
	kK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 48
	kL = m.G10
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_Format(m, kM, kK+123706, b+16)
	a = m.M
	n = l7
	o = u
	p = 391
	goto b
cp:
	lc = m.Env.PyNumber_Subtract(m, l6, l8)
	a = m.M
	z = lc
	goto f
Y:
	eG = *(*int32)(unsafe.Add(a, uint32(ck)+48))
	if eG == 0 {
		goto u
	}
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	if eH == 0 {
		goto u
	}
	k0 = m.G41
	eI = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, l6, l8)
	a = m.M
	if k0 != eI {
		z = eI
		goto f
	}
	k1 = m.G41
	eJ = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < eJ {
		goto u
	}
	k2 = m.G41
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(k2))) = eK
	if eK != 0 {
		goto u
	}
	k3 = m.G41
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 45
	k4 = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+12))
	k6 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k5
	k8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	k9 = m.G10
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, k8+123706, b+32)
	a = m.M
	n = l7
	o = u
	p = 391
	goto b
cq:
	kW = m.G35
	if ck != kW {
		goto Y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if 15 < uint32(eF) {
		goto cw
	}
	kX = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	dR = base.F64_convert_i32_s(kX * (1 - eF&3))
aP:
	pb = *(*float64)(unsafe.Add(a, uint32(l8)+8))
	kZ = m.Env.PyFloat_FromDouble(m, base.F64_sub(dR, pb))
	a = m.M
	z = kZ
	goto f
aO:
	kU = m.G36
	eD = *(*int32)(unsafe.Add(a, uint32(kU)+48))
	if eD == 0 {
		goto Y
	}
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	if eE == 0 {
		goto Y
	}
	kV = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, l6, l8)
	a = m.M
	z = kV
	goto f
cr:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+8)))
	if kT&1 == 0 {
		goto aO
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l6)))
	if eC < 1073741824 {
		cl = eC
		goto V
	}
	e = l6
	goto s
cs:
	kR = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	kS = m.Env.PyLong_FromSsize_t(m, kR*(1-ey&3)-eA)
	a = m.M
	z = kS
	goto f
cw:
	j5 = m.Env.PyLong_AsDouble(m, l6)
	a = m.M
	if base.F64_ne(j5, float64(-1)) != 0 {
		dR = j5
		goto aP
	}
	kY = m.Env.PyErr_Occurred(m)
	a = m.M
	if kY != 0 {
		goto M
	}
	dR = float64(-1)
	goto aP
g:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e1 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e1 + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	e2 = 0
	bk = m.Env.PyObject_VectorcallMethod(m, lu, b+48, int32(-2147483645), e2)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e3 {
		goto aQ
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = e4
	if e4 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bk != 0 {
		goto cy
	}
	n = e
	o = e2
	p = 393
	goto b
aR:
	if e0 == 0 {
		goto m
	}
	goto g
v:
	e0 = base.B2i32(bj < 1)
	goto aR
Z:
	if aI == 0 {
		goto g
	}
	if aF&2 != 0 {
		goto cz
	}
	eZ = aI
cA:
	bj = eZ
	goto v
cB:
	lr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aI = lr - ls
	goto Z
w:
	eY = 0
	if eY <= aH {
		e0 = aH
		goto aR
	}
	dz = l5
	dA = e
	dB = l8
	dC = b
	dD = 0
	dE = q
	dF = eY
	dG = 392
	goto am
aM:
	lp = m.Env.PyObject_RichCompare(m, e, J, int32(1))
	a = m.M
	lq = Fn12562(m, lp)
	a = m.M
	aH = lq
	goto w
cn:
	lm = m.G36
	if eN != lm {
		goto aM
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if aF != cn {
		goto cC
	}
	aG = int32(uint32(aF) >> 3)
cD:
	if aG == 0 {
		goto g
	}
	if aG == 1 {
		goto cB
	}
	eW = aG<<2 + 8
	cp = aG
	cq = e + eW
	cr = J + eW
cE:
	ln = *(*int32)(unsafe.Add(a, uint32(cq)))
	lo = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = ln - lo
	if uint32(cp) < 2 {
		aI = cs
		goto Z
	}
	eX = -4
	if cs == 0 {
		cp = cp + -1
		cq = cq + eX
		cr = cr + eX
		goto cE
	}
	aI = cs
	goto Z
co:
	if uint64(base.I64_reinterpret_f64(aC)<<1) < 18437736874454810624 {
		goto cF
	}
	if base.F64_le(aC, float64(0)) == 0 {
		goto m
	}
	goto g
cF:
	eO = cm & 3
	if base.F64_ge(aC, float64(0)) == 0 {
		goto cG
	}
	if 1 < uint32(eO) {
		goto m
	}
	if base.F64_lt(aC, float64(1.073741824e+09)) != 0 {
		goto g
	}
cH:
	K = m.Env.PyObject_RichCompare(m, e, J, int32(1))
	a = m.M
	if K != 0 {
		goto cI
	}
	n = e
	o = u
	p = 392
	goto b
cG:
	if eO == 0 {
		goto g
	}
	if base.F64_gt(aC, float64(-1.073741824e+09)) != 0 {
		goto m
	}
	goto cH
cI:
	lh = m.G31
	if K == lh {
		goto aS
	}
	li = m.G30
	if K == li {
		goto aS
	}
	lj = m.G5
	if K != lj {
		goto cJ
	}
aS:
	lk = m.G31
	bi = base.B2i32(K == lk)
cK:
	eP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eP {
		aH = bi
		goto w
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eQ
	if eQ != 0 {
		aH = bi
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	aH = bi
	goto w
cJ:
	ll = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	bi = ll
	goto cK
cC:
	eR = 3
	co = aF & eR
	eS = cn & eR
	if !(uint32(co) <= uint32(eS)) {
		bj = -1
		goto v
	}
	if !(uint32(eS) <= uint32(co)) {
		bj = 1
		goto v
	}
	eT = 3
	eU = int32(uint32(aF) >> (uint(eT) % 32))
	eV = (eU - int32(uint32(cn)>>(uint(eT)%32))) * (1 - co)
	if eV != 0 {
		bj = eV
		goto v
	}
	aG = eU
	goto cD
cz:
	eZ = 0 - aI
	goto cA
cy:
	e5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e5 {
		goto aT
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = e6
	if e6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l1
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e7 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e7 + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l8
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	e8 = 0
	bl = m.Env.PyObject_VectorcallMethod(m, lw, b+48, int32(-2147483646), e8)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e9 {
		goto aU
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = fa
	if fa != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bl == 0 {
		n = e
		o = e8
		p = 394
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fb {
		goto aV
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fc
	if fc != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aV:
	fd = m.G5
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741824 <= fe {
		goto ci
	}
	ff = fe
	fg = e
	goto aJ
aa:
	n = c
	o = u
	p = 398
	goto b
bP:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto cM
	}
	lz = m.G11
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = m.Env.PyErr_GivenExceptionMatches(m, fq, lA)
	a = m.M
	if lB == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	fr = Fn12448(m, ct)
	a = m.M
	if fr == 0 {
		goto aa
	}
	L = fr
	goto av
bQ:
	lF = m.Env.PyObject_GetAttr(m, L, fs)
	a = m.M
	f = lF
	goto bR
aW:
	if 1073741823 < cw {
		j = bm
		goto N
	}
	fD = cw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fD
	if fD != 0 {
		j = bm
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = bm
	goto N
x:
	if aK == 0 {
		goto aa
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(f)))
	bm = aK
	cw = lQ
	goto aW
cN:
	fB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if fz != 0 {
		goto cO
	}
	cv = fB
cP:
	fC = base.I32_div_s(cv, int32(2))
	lP = m.Env.PyLong_FromLong(m, fC-base.B2i32(cv < fC<<1))
	a = m.M
	aK = lP
	goto x
bS:
	lO = m.Env.PyNumber_FloorDivide(m, f, fw)
	a = m.M
	aK = lO
	goto x
bT:
	fz = cu & 2
	fA = int32(uint32(cu) >> 3)
	if fA == 1 {
		goto cN
	}
	if fA != 2 {
		goto cQ
	}
	pg = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	ph = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	j6 = pg<<30 | ph
	if fz != 0 {
		goto cR
	}
	dS = j6
cS:
	j7 = base.I64_div_s(dS, int64(2))
	lJ = m.Env.PyLong_FromLongLong(m, j7-base.I64_extend_i32_u(base.B2i32(dS < j7<<1)))
	a = m.M
	aK = lJ
	goto x
bU:
	fy = fx + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = fy
	bm = f
	cw = fy
	goto aW
cQ:
	lK = m.G36
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+48))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+116))
	lN = m.T0[lM].(func(*base.Module, int32, int32) int32)(m, f, fw)
	a = m.M
	aK = lN
	goto x
cR:
	dS = 0 - j6
	goto cS
cO:
	cv = 0 - fB
	goto cP
n:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	if ao == 0 {
		F = c
		G = j
		H = X
		goto e
	}
	goto bY
cT:
	fI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if fG != 0 {
		goto cU
	}
	fJ = fI
cV:
	ma = m.Env.PyLong_FromLong(m, fJ+1)
	a = m.M
	ao = ma
	goto n
bV:
	lY = m.G35
	if fE != lY {
		goto cW
	}
	pc = *(*float64)(unsafe.Add(a, uint32(j)+8))
	lZ = m.Env.PyFloat_FromDouble(m, base.F64_add(pc, float64(1)))
	a = m.M
	ao = lZ
	goto n
bW:
	fG = cx & 2
	fH = int32(uint32(cx) >> 3)
	if fH == 1 {
		goto cT
	}
	if fH != 2 {
		goto cX
	}
	pi = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	pj = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	j8 = pi<<30 | pj
	if fG != 0 {
		goto cY
	}
	j9 = j8
cZ:
	lT = m.Env.PyLong_FromLongLong(m, j9+1)
	a = m.M
	ao = lT
	goto n
cX:
	lU = m.G36
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+48))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.T0[lW].(func(*base.Module, int32, int32) int32)(m, j, aL)
	a = m.M
	ao = lX
	goto n
cY:
	j9 = 0 - j8
	goto cZ
cW:
	l9 = m.Env.PyNumber_Add(m, j, aL)
	a = m.M
	ao = l9
	goto n
cU:
	fJ = 0 - fI
	goto cV
c0:
	mR = *(*int32)(unsafe.Add(a, uint32(c)))
	g = mR
	goto a
d:
	f8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if f8 < 1073741824 {
		cJ = r
		f9 = f8
		goto b2
	}
	cK = r
	goto ay
i:
	if Y == 0 {
		goto c0
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	r = mQ
	goto d
y:
	Y = int32(uint32(bq) >> 31)
	goto i
ab:
	if aP == 0 {
		g = h
		goto a
	}
	if aN&2 != 0 {
		goto c1
	}
	f7 = aP
c2:
	bq = f7
	goto y
c3:
	mO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	mP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = mO - mP
	goto ab
aX:
	Y = int32(uint32(f2) >> 31)
	goto i
j:
	if 0 <= S {
		Y = S
		goto i
	}
	F = c
	G = c
	H = X
	goto e
ac:
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	S = cI
	goto j
k:
	P = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if P != 0 {
		goto c4
	}
	F = c
	G = c
	H = X
	goto e
b0:
	mk = m.G36
	if aM != mk {
		goto c5
	}
	if d == c {
		g = h
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ml = m.G36
	if fR != ml {
		goto c6
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aN != cA {
		goto c7
	}
	aO = int32(uint32(aN) >> 3)
c8:
	if aO == 0 {
		g = h
		goto a
	}
	if aO == 1 {
		goto c3
	}
	fX = aO<<2 + 8
	cC = aO
	cD = d + fX
	cE = c + fX
c9:
	mm = *(*int32)(unsafe.Add(a, uint32(cD)))
	mn = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = mm - mn
	if uint32(cC) < 2 {
		aP = cF
		goto ab
	}
	fY = -4
	if cF == 0 {
		cC = cC + -1
		cD = cD + fY
		cE = cE + fY
		goto c9
	}
	aP = cF
	goto ab
b1:
	md = m.G36
	if fN != md {
		goto k
	}
	aD = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cz) {
		goto da
	}
	me = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_lt(aD, base.F64_convert_i32_s(me*(1-cz&3))) != 0 {
		r = d
		goto d
	}
	g = h
	goto a
da:
	if uint64(base.I64_reinterpret_f64(aD)<<1) < 18437736874454810624 {
		goto db
	}
	if base.F64_lt(aD, float64(0)) != 0 {
		r = d
		goto d
	}
	g = h
	goto a
db:
	fO = cz & 3
	if base.F64_ge(aD, float64(0)) == 0 {
		goto dc
	}
	if 1 < uint32(fO) {
		g = h
		goto a
	}
	if base.F64_lt(aD, float64(1.073741824e+09)) != 0 {
		r = d
		goto d
	}
dd:
	N = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if N != 0 {
		goto de
	}
	F = c
	G = c
	H = X
	goto e
dc:
	if fO == 0 {
		r = d
		goto d
	}
	if base.F64_gt(aD, float64(-1.073741824e+09)) != 0 {
		g = h
		goto a
	}
	goto dd
de:
	mf = m.G31
	if N == mf {
		goto aY
	}
	mg = m.G30
	if N == mg {
		goto aY
	}
	mh = m.G5
	if N != mh {
		goto df
	}
aY:
	mi = m.G31
	bn = base.B2i32(N == mi)
dg:
	fP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fP {
		S = bn
		goto j
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fQ
	if fQ == 0 {
		cH = N
		cI = bn
		goto ac
	}
	S = bn
	goto j
df:
	mj = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	bn = mj
	goto dg
c5:
	mv = m.G17
	if aM != mv {
		goto dh
	}
	if d == c {
		g = h
		goto a
	}
	mw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mx = m.G17
	if mw != mx {
		goto k
	}
	f2 = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if f2 != -1 {
		goto aX
	}
	my = m.Env.PyErr_Occurred(m)
	a = m.M
	if my == 0 {
		goto aX
	}
	F = c
	G = c
	H = X
	goto e
c6:
	mo = m.G35
	if fR != mo {
		goto k
	}
	aE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cG) {
		goto di
	}
	mp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_gt(aE, base.F64_convert_i32_s(mp*(1-cG&3))) != 0 {
		r = d
		goto d
	}
	g = h
	goto a
c7:
	fS = 3
	cB = aN & fS
	fT = cA & fS
	if !(uint32(cB) <= uint32(fT)) {
		bq = -1
		goto y
	}
	if !(uint32(fT) <= uint32(cB)) {
		bq = 1
		goto y
	}
	fU = 3
	fV = int32(uint32(aN) >> (uint(fU) % 32))
	fW = (fV - int32(uint32(cA)>>(uint(fU)%32))) * (1 - cB)
	if fW != 0 {
		bq = fW
		goto y
	}
	aO = fV
	goto c8
di:
	if uint64(base.I64_reinterpret_f64(aE)<<1) < 18437736874454810624 {
		goto dj
	}
	if base.F64_gt(aE, float64(0)) != 0 {
		r = d
		goto d
	}
	g = h
	goto a
dj:
	fZ = cG & 3
	if base.F64_ge(aE, float64(0)) == 0 {
		goto dk
	}
	if 1 < uint32(fZ) {
		r = d
		goto d
	}
	if base.F64_lt(aE, float64(1.073741824e+09)) != 0 {
		g = h
		goto a
	}
dl:
	O = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if O != 0 {
		goto dm
	}
	F = c
	G = c
	H = X
	goto e
dk:
	if fZ == 0 {
		g = h
		goto a
	}
	if base.F64_gt(aE, float64(-1.073741824e+09)) != 0 {
		r = d
		goto d
	}
	goto dl
dm:
	mq = m.G31
	if O == mq {
		goto aZ
	}
	mr = m.G30
	if O == mr {
		goto aZ
	}
	ms = m.G5
	if O != ms {
		goto dn
	}
aZ:
	mt = m.G31
	bo = base.B2i32(O == mt)
do:
	f0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f0 {
		S = bo
		goto j
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f1
	if f1 == 0 {
		cH = O
		cI = bo
		goto ac
	}
	S = bo
	goto j
dn:
	mu = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	bo = mu
	goto do
dh:
	mz = m.G37
	if aM != mz {
		goto dp
	}
	if d == c {
		g = h
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mA = m.G37
	if f3 != mA {
		goto dq
	}
	mB = Fn12626(m, d, c)
	a = m.M
	Y = mB
	goto i
dp:
	mE = m.G38
	if aM != mE {
		goto k
	}
	if d == c {
		g = h
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mF = m.G38
	if f4 != mF {
		goto dr
	}
	mG = Fn12628(m, d, c)
	a = m.M
	Y = mG
	goto i
dq:
	mC = m.G38
	if f3 != mC {
		goto k
	}
	mD = Fn12627(m, d, c)
	a = m.M
	Y = mD
	goto i
dr:
	mH = m.G37
	if f4 != mH {
		goto k
	}
	mI = Fn12629(m, d, c)
	a = m.M
	Y = mI
	goto i
c4:
	mJ = m.G31
	if P == mJ {
		goto a0
	}
	mK = m.G30
	if P == mK {
		goto a0
	}
	mL = m.G5
	if P != mL {
		goto ds
	}
a0:
	mM = m.G31
	bp = base.B2i32(P == mM)
dt:
	f5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f5 {
		S = bp
		goto j
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f6
	if f6 != 0 {
		S = bp
		goto j
	}
	cH = P
	cI = bp
	goto ac
ds:
	mN = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	bp = mN
	goto dt
c1:
	f7 = 0 - aP
	goto c2
b5:
	gh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gh {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = gh + 1
du:
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gi {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gi + 1
dv:
	mU = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	br = Z
	aa = cO
	ab = mU
	goto b6
a1:
	a6 = jj
	a7 = ah
	a8 = jk
	a9 = s
	ba = jl
	bb = jm
	bc = jn
	goto r
a2:
	jf = m.G5
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < jg {
		ji = jf
		goto dw
	}
	jh = m.G5
	*(*int32)(unsafe.Add(a, uint32(jh))) = jg + 1
	ji = jh
dw:
	dH = ji
	dI = ja
	dJ = jb
	dK = A
	dL = jc
	dM = b
	dN = jd
	dO = q
	dP = je
	goto bE
o:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dy
	Fn12417(m, aa)
	a = m.M
	Fn12417(m, br)
	a = m.M
	Fn12417(m, ab)
	a = m.M
	ja = dy
	jb = a4
	jc = a5
	jd = s
	je = dy
	goto a2
a3:
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
	a4 = i8
	a5 = i9
	goto o
cf:
	ah = Fn12632(m, l5, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	iP = 0
	if ah != 0 {
		goto dx
	}
	b2 = 443
	b3 = iP
	goto R
h:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gK
	bw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bw == gK {
		goto ad
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gL {
		goto ad
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gM
	if gM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ad:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gN
	bx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bx == gN {
		goto ae
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gO {
		goto ae
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gP
	if gP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ae:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	gQ = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if gQ == cS {
		k = cS
		goto dy
	}
	nb = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	k = nb
dy:
	nc = m.G80
	ad = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = m.G79
	if k == ad {
		goto af
	}
	w = *(*int32)(unsafe.Add(a, uint32(nd)))
	if k == w {
		goto af
	}
	ne = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+84))
	if -1 < nf {
		goto a4
	}
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if ng&64 == 0 {
		goto a4
	}
	if ad == 0 {
		goto dz
	}
	aS = 1
	if k == ad {
		t = aS
		goto c
	}
	if k == w {
		t = aS
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if cT != 0 {
		goto dA
	}
	cU = k
dB:
	if cU == 0 {
		goto dC
	}
	gR = *(*int32)(unsafe.Add(a, uint32(cU)+128))
	if gR != ad {
		cU = gR
		goto dB
	}
	t = aS
c:
	by = t
ag:
	g0 = by
dD:
	if g0 == 0 {
		goto dE
	}
af:
	g1 = m.G1
	Fn12445(m, g1+53142, 401, g1+903)
	a = m.M
	Fn12582(m, v, b+124, b+120, b+116)
	a = m.M
	nm = m.G5
	if l2 != nm {
		goto z
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g2 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g2 + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	g3 = 0
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[98])))
	bz = m.Env.PyObject_VectorcallMethod(m, no, b+48, int32(-2147483645), g3)
	a = m.M
	Fn12417(m, l0)
	a = m.M
	if bz != 0 {
		goto dG
	}
	dp = 404
	dq = g3
a5:
	dr = 0
	a6 = dr
	a7 = l5
	a8 = l8
	a9 = dr
	ba = dr
	bb = dp
	bc = dq
	goto r
b7:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto dH
	}
	mX = m.G11
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = m.Env.PyErr_GivenExceptionMatches(m, gm, mY)
	a = m.M
	if mZ == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	gn = Fn12448(m, cP)
	a = m.M
	if gn == 0 {
		goto h
	}
	B = gn
	goto aC
b8:
	m3 = m.Env.PyObject_GetAttr(m, B, gp)
	a = m.M
	C = m3
	goto b9
a6:
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
	goto h
cc:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bv == 0 {
		goto h
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gH {
		goto h
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gI
	if gI != 0 {
		goto h
	}
	gJ = bv
	goto a6
ca:
	if 1073741823 < bs {
		goto h
	}
	gG = bs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gG
	if gG == 0 {
		gJ = B
		goto a6
	}
	goto h
cb:
	ap = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gs {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = gs + 1
dI:
	gt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gt {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = gt + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	cQ = 5
	cR = b + 48
	gu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gu {
		T = ap
		ac = aq
		bt = cQ
		bu = cR
		goto P
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gv
	if gv != 0 {
		T = ap
		ac = aq
		bt = cQ
		bu = cR
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	T = ap
	ac = aq
	bt = cQ
	bu = cR
	goto P
ce:
	m9 = m.G35
	if gD == m9 {
		pf = *(*float64)(unsafe.Add(a, uint32(s)+8))
		ds = base.F64_eq(pf, float64(0))
		goto aF
	}
	gE = 0
	na = m.Env.PyObject_RichCompare(m, s, gC, int32(2))
	a = m.M
	gF = Fn12562(m, na)
	a = m.M
	if gE <= gF {
		ds = gF
		goto aF
	}
	b2 = 438
	b3 = gE
	goto R
ah:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(dj))) = aZ
	*(*int32)(unsafe.Add(a, uint32(dm))) = aZ
	*(*int32)(unsafe.Add(a, uint32(dl))) = aZ
	a6 = dk
	a7 = l5
	a8 = l8
	a9 = aZ
	ba = dn
	bb = do
	bc = aZ
	goto r
A:
	b1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	Fn12417(m, bX)
	a = m.M
	Fn12417(m, bW)
	a = m.M
	Fn12417(m, bY)
	a = m.M
	Fn12417(m, ag)
	a = m.M
	Fn12583(m, b1, b+100, b+96, b+92)
	a = m.M
	Fn12582(m, b1, b+112, b+108, b+104)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iE {
		goto a7
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iF
	if iF != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a7:
	oP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	oR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn12574(m, b1, oP, oQ, oR)
	a = m.M
	oS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	oT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn12473(m, b1, oS, oT, oU)
	a = m.M
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = di
	dj = b + 96
	dk = bV
	dl = b + 92
	dm = b + 100
	dn = bZ
	do = b0
	goto ah
l:
	bV = au
	bW = av
	bX = aw
	bY = ax
	bZ = 0
	b0 = ay
	az = i
	goto A
B:
	iD = 0
	bV = iD
	bW = bQ
	bX = iD
	bY = bR
	bZ = bS
	b0 = bT
	az = bU
	goto A
C:
	bQ = 0
	bR = bM
	bS = bN
	bT = bO
	bU = bP
	goto B
a8:
	iC = 0
	bV = at
	bW = iC
	bX = iC
	bY = iA
	bZ = x
	b0 = iB
	az = l
	goto A
ai:
	Fn12417(m, df)
	a = m.M
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dh
	oO = *(*int32)(unsafe.Add(a, uint32(bL)))
	Fn12417(m, oO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL))) = dh
	Fn12574(m, v, aa, br, ab)
	a = m.M
	ja = de
	jb = l5
	jc = l8
	jd = dh
	je = dg
	goto a2
dE:
	nx = m.G67
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = Fn12573(m, v, ny)
	a = m.M
	if nz == 0 {
		goto dK
	}
	hf = m.G1
	Fn12445(m, hf+53142, 401, hf+903)
	a = m.M
	Fn12582(m, v, b+116, b+120, b+124)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hg {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = hg + 1
dL:
	c5 = 0
	nA = m.G5
	if l2 != nA {
		goto dM
	}
	x = 0
	l = i
aj:
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[96])))
	hH = Fn12631(m, l8, n5)
	a = m.M
	if 0 <= hH {
		goto dN
	}
	bQ = c5
	bR = 0
	bS = x
	bT = 420
	bU = l
	goto B
a4:
	nk = m.Env.PyErr_GivenExceptionMatches(m, k, ad)
	a = m.M
	if nk != 0 {
		goto af
	}
	nl = m.Env.PyErr_GivenExceptionMatches(m, k, w)
	a = m.M
	g0 = nl
	goto dD
dz:
	gV = 1
	if k == w {
		t = gV
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if cZ == 0 {
		goto dO
	}
	gW = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	if 1 <= gW {
		goto dP
	}
	by = 0
	goto ag
dC:
	nh = m.G14
	if ad == nh {
		t = aS
		goto c
	}
	cY = k
dQ:
	if cY == 0 {
		goto dR
	}
	gU = *(*int32)(unsafe.Add(a, uint32(cY)+128))
	if gU != w {
		cY = gU
		goto dQ
	}
	t = aS
	goto c
dA:
	gS = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	if !(1 <= gS) {
		by = 0
		goto ag
	}
	cV = cT + 16
	cW = gS + -1
dS:
	gT = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = base.B2i32(gT == ad) | base.B2i32(gT == w)
	if cX != 0 {
		t = cX
		goto c
	}
	if cW != 0 {
		cV = cV + 4
		cW = cW + -1
		goto dS
	}
	t = cX
	goto c
dR:
	ni = m.G14
	by = base.B2i32(w == ni)
	goto ag
dO:
	c2 = k
dT:
	if c2 == 0 {
		goto dU
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c2)+128))
	if gZ != w {
		c2 = gZ
		goto dT
	}
	t = gV
	goto c
dP:
	c0 = cZ + 16
	c1 = gW + -1
dV:
	gX = *(*int32)(unsafe.Add(a, uint32(c0)))
	gY = base.B2i32(gX == w)
	if gX == w {
		t = gY
		goto c
	}
	if c1 != 0 {
		c0 = c0 + 4
		c1 = c1 + -1
		goto dV
	}
	t = gY
	goto c
dU:
	nj = m.G14
	t = base.B2i32(w == nj)
	goto c
z:
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g6 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g6 + 1
dW:
	np = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[99])))
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if g8 == 0 {
		goto dX
	}
	nr = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, l0, g7)
	a = m.M
	ar = nr
dY:
	g9 = 405
	if ar != 0 {
		goto dZ
	}
	c3 = 0
	a6 = c3
	a7 = l5
	a8 = l8
	a9 = c3
	ba = c3
	bb = g9
	bc = l0
	goto r
dG:
	g4 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g4 {
		goto z
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = g5
	if g5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto z
dX:
	ns = m.Env.PyObject_GetAttr(m, l0, g7)
	a = m.M
	ar = ns
	goto dY
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	ha = 0
	bA = m.Env.PyObject_VectorcallMethod(m, nu, b+48, int32(-2147483637), ha)
	a = m.M
	Fn12417(m, l0)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hb {
		goto a9
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hc
	if hc != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a9:
	if bA == 0 {
		dp = g9
		dq = ha
		goto a5
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hd {
		goto ba
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = he
	if he != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ba:
	nv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn12417(m, nv)
	a = m.M
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c4
	nw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	de = c4
	bL = b + 116
	df = nw
	dg = c4
	goto ai
dK:
	ie = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if ie != 0 {
		goto d0
	}
	ig = 0
d1:
	or = m.G75
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = m.G74
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = Fn12481(m, ig, ou, os)
	a = m.M
	if ov == 0 {
		goto d2
	}
	ih = m.G1
	Fn12445(m, ih+53142, 401, ih+903)
	a = m.M
	ii = b + 124
	ij = b + 120
	ik = b + 116
	Fn12582(m, v, ii, ij, ik)
	a = m.M
	ow = m.Env.PyThreadState_Get(m)
	a = m.M
	ox = *(*int32)(unsafe.Add(a, uint32(b)+124))
	oy = *(*int32)(unsafe.Add(a, uint32(b)+120))
	oz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn12473(m, ow, ox, oy, oz)
	a = m.M
	il = 0
	dj = ij
	dk = il
	dl = ik
	dm = ii
	dn = il
	do = 433
	goto ah
dM:
	nB = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[101])))
	nC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if hi == 0 {
		goto d3
	}
	nD = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, i, hh)
	a = m.M
	Q = nD
d4:
	bB = 410
	c6 = 0
	if Q != 0 {
		goto d5
	}
	c7 = 0
	au = c6
	av = c7
	aw = c7
	ax = c7
	ay = bB
	goto l
d3:
	nE = m.Env.PyObject_GetAttr(m, i, hh)
	a = m.M
	Q = nE
	goto d4
d5:
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[101])))
	U = Fn12432(m, nG)
	a = m.M
	if U == 0 {
		hj = 0
		au = c6
		av = hj
		aw = Q
		ax = hj
		ay = bB
		goto l
	}
	nH = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[102])))
	nI = *(*int32)(unsafe.Add(a, uint32(U)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(nI)+72))
	if hl == 0 {
		goto d6
	}
	nJ = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, U, hk)
	a = m.M
	ae = nJ
d7:
	if ae != 0 {
		goto d8
	}
	au = c6
	av = 0
	aw = Q
	ax = U
	ay = bB
	goto l
d6:
	nK = m.Env.PyObject_GetAttr(m, U, hk)
	a = m.M
	ae = nK
	goto d7
d8:
	hm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hm {
		goto bb
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hn
	if hn != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bb:
	ho = 0
	hp = Fn12584(m, Q, ae)
	a = m.M
	if !(ho <= hp) {
		au = 0
		av = ae
		aw = Q
		ax = ho
		ay = bB
		goto l
	}
	hq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hq {
		goto bc
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hr
	if hr != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bc:
	hs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hs {
		goto bd
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ht
	if ht != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bd:
	c8 = 0
	if hp == c8 {
		x = c8
		l = i
		goto aj
	}
	nL = m.G76
	nM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nN = *(*int32)(unsafe.Add(a, uint32(nL)))
	if nM == nN {
		x = c8
		l = i
		goto aj
	}
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[101])))
	V = Fn12432(m, nP)
	a = m.M
	if V != 0 {
		goto d9
	}
	hw = 0
ea:
	hx = 0
	au = hx
	av = hx
	aw = 0
	ax = hw
	ay = 417
	goto l
eb:
	hy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hy {
		goto be
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hz
	if hz != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
be:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	nW = m.G76
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	D = Fn12434(m, nX, b+52, -2147483646, aT)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hA {
		goto bf
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hB
	if hB != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bf:
	if D != 0 {
		goto ec
	}
	c9 = 0
	au = c9
	av = c9
	aw = c9
	ax = aT
	ay = 416
	goto l
d9:
	nQ = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[102])))
	nR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(nR)+72))
	if hv == 0 {
		goto ed
	}
	nS = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, V, hu)
	a = m.M
	as = nS
ee:
	if as != 0 {
		goto eb
	}
	hw = V
	goto ea
ed:
	nT = m.Env.PyObject_GetAttr(m, V, hu)
	a = m.M
	as = nT
	goto ee
ec:
	nY = Fn12630(m, D, i)
	a = m.M
	if nY == -1 {
		bM = aT
		bN = D
		bO = 418
		bP = i
		goto C
	}
	hC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hC {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = hC + 1
ef:
	hD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+87)))
	if nZ&64 == 0 {
		hE = m.G1
		n0 = *(*int32)(unsafe.Add(a, uint32(hD)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = hE + 49789
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = n0
		n1 = m.G10
		n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
		n3 = m.Env.PyErr_Format(m, n2, hE+30205, b)
		a = m.M
		bQ = D
		bR = aT
		bS = D
		bT = 419
		bU = i
		goto B
	}
	hF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hF {
		goto bg
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hG
	if hG != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bg:
	x = D
	l = D
	goto aj
dN:
	if hH == 0 {
		goto eg
	}
	da = 425
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[104])))
	W = Fn12432(m, n7)
	a = m.M
	if W != 0 {
		goto eh
	}
	bQ = c5
	bR = 0
	bS = x
	bT = da
	bU = l
	goto B
p:
	ic = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ic {
		goto bh
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = id
	if id != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bh:
	oo = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn12417(m, oo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	op = *(*int32)(unsafe.Add(a, uint32(b)+120))
	de = aX
	bL = b + 124
	df = op
	dg = x
	goto ai
bi:
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
	aX = ia
	goto p
eg:
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h1 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h1 + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	h2 = 0
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[88])))
	bG = m.Env.PyObject_VectorcallMethod(m, ol, b+48, int32(-2147483645), h2)
	a = m.M
	Fn12417(m, l0)
	a = m.M
	if bG != 0 {
		goto ej
	}
	bM = h2
	bN = x
	bO = 430
	bP = l
	goto C
eh:
	n8 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[105])))
	n9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(n9)+72))
	if hJ == 0 {
		goto ek
	}
	oa = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, W, hI)
	a = m.M
	R = oa
el:
	if R != 0 {
		goto em
	}
	hK = 0
	bV = hK
	bW = c5
	bX = W
	bY = hK
	bZ = x
	b0 = da
	az = l
	goto A
ek:
	ob = m.Env.PyObject_GetAttr(m, W, hI)
	a = m.M
	R = ob
	goto el
em:
	hL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hL {
		goto bj
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hM
	if hM != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bj:
	oc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	od = m.G43
	if oc == od {
		goto en
	}
	bC = -2147483647
	af = R
	aW = 0
	bD = b + 52
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = of
	at = Fn12434(m, af, bD, bC, 0)
	a = m.M
	Fn12417(m, aW)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hR {
		goto bk
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hS
	if hS != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bk:
	if at != 0 {
		goto eo
	}
	bM = 0
	bN = x
	bO = da
	bP = l
	goto C
en:
	aU = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hN {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = hN + 1
ep:
	hO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hO {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = hO + 1
eq:
	db = 2
	dc = b + 48
	hP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hP {
		bC = db
		af = aU
		aW = aV
		bD = dc
		goto ak
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hQ
	if hQ != 0 {
		bC = db
		af = aU
		aW = aV
		bD = dc
		goto ak
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	bC = db
	af = aU
	aW = aV
	bD = dc
	goto ak
eo:
	hT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hT {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hT + 1
er:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	hU = 0
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[88])))
	bE = m.Env.PyObject_VectorcallMethod(m, oh, b+48, int32(-2147483645), hU)
	a = m.M
	Fn12417(m, l0)
	a = m.M
	if bE == 0 {
		iA = hU
		iB = 427
		goto a8
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hV {
		goto bl
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hW
	if hW != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bl:
	hX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hX {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hX + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	hY = 0
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[107])))
	bF = m.Env.PyObject_VectorcallMethod(m, oj, b+48, int32(-2147483646), hY)
	a = m.M
	Fn12417(m, l1)
	a = m.M
	if bF == 0 {
		iA = hY
		iB = 428
		goto a8
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hZ {
		aX = at
		goto p
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = h0
	if h0 == 0 {
		ia = at
		ib = bF
		goto bi
	}
	aX = at
	goto p
ej:
	h3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < h3 {
		goto bm
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = h4
	if h4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bm:
	h5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h5 {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h5 + 1
et:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	h6 = 0
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[107])))
	bH = m.Env.PyObject_VectorcallMethod(m, on, b+48, int32(-2147483646), h6)
	a = m.M
	Fn12417(m, l1)
	a = m.M
	if bH == 0 {
		bM = h6
		bN = x
		bO = 431
		bP = l
		goto C
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < h7 {
		aX = 0
		goto p
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = h8
	h9 = 0
	if h8 != 0 {
		aX = h9
		goto p
	}
	ia = h9
	ib = bH
	goto bi
d0:
	oq = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	ig = oq
	goto d1
d2:
	oA = m.G70
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = Fn12573(m, v, oB)
	a = m.M
	if oC == 0 {
		dp = 401
		dq = 0
		goto a5
	}
	im = m.G1
	Fn12445(m, im+53142, 401, im+903)
	a = m.M
	Fn12582(m, v, b+116, b+120, b+124)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	in = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < in {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = in + 1
eu:
	io = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < io {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = io + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[88])))
	bI = m.Env.PyObject_VectorcallMethod(m, oE, b+48, int32(-2147483645), int32(0))
	a = m.M
	Fn12417(m, l0)
	a = m.M
	if bI != 0 {
		goto ew
	}
	iw = 435
ex:
	bK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ix
	Fn12417(m, ix)
	a = m.M
	Fn12583(m, bK, b+104, b+108, b+112)
	a = m.M
	Fn12582(m, bK, b+92, b+96, b+100)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iy {
		goto bn
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iz
	if iz != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bn:
	oI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn12574(m, bK, oI, oJ, oK)
	a = m.M
	oL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	oM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	oN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn12473(m, bK, oL, oM, oN)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	dj = b + 108
	dk = aY
	dl = b + 112
	dm = b + 104
	dn = aY
	do = iw
	goto ah
ew:
	ip = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ip {
		goto bo
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = iq
	if iq != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bo:
	ir = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ir {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ir + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[107])))
	bJ = m.Env.PyObject_VectorcallMethod(m, oG, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn12417(m, l1)
	a = m.M
	if bJ == 0 {
		iw = 436
		goto ex
	}
	is = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < is {
		goto bp
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = it
	if it != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bp:
	iu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iu {
		goto bq
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iv
	if iv != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bq:
	oH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn12417(m, oH)
	a = m.M
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dd
	de = dd
	bL = b + 124
	df = E
	dg = dd
	goto ai
ch:
	iK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iK {
		goto br
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iL
	if iL != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
br:
	iM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iM {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = iM + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	dt = 0
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[97])))
	a1 = m.Env.PyObject_VectorcallMethod(m, oY, b+48, int32(-2147483646), dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	Fn12417(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
	if a1 == 0 {
		b2 = 441
		b3 = dt
		goto R
	}
	iN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iN {
		a4 = l5
		a5 = l8
		goto o
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iO
	if iO == 0 {
		i7 = a1
		i8 = l5
		i9 = l8
		goto a3
	}
	a4 = l5
	a5 = l8
	goto o
dx:
	iQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < iQ {
		goto bs
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = iR
	if iR != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
bs:
	ai = Fn12632(m, l8, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	if ai == 0 {
		iS = 0
		jj = iS
		jk = l8
		jl = iS
		jm = 444
		jn = iP
		goto a1
	}
	iT = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < iT {
		goto bt
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = iU
	if iU != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	oZ = m.G5
	if l2 != oZ {
		goto bu
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iV {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iV + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	du = 0
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[98])))
	a2 = m.Env.PyObject_VectorcallMethod(m, o1, b+48, int32(-2147483645), du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	Fn12417(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = du
	if a2 != 0 {
		goto eB
	}
	dw = 446
	dx = du
bv:
	i4 = 0
	jj = i4
	jk = ai
	jl = i4
	jm = dw
	jn = dx
	goto a1
eC:
	i5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if i5 <= 1073741823 {
		goto eD
	}
	a4 = ah
	a5 = ai
	goto o
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	iY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iY {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iY + 1
eE:
	o2 = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[99])))
	o3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(o3)+72))
	if i0 == 0 {
		goto eF
	}
	o4 = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, l0, iZ)
	a = m.M
	aj = o4
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	i1 = 447
	if aj != 0 {
		goto eH
	}
	dw = i1
	dx = 0
	goto bv
eB:
	iW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iW {
		goto bw
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iX
	if iX != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto bu
eF:
	o5 = m.Env.PyObject_GetAttr(m, l0, iZ)
	a = m.M
	aj = o5
	goto eG
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	dv = 0
	a3 = m.Env.PyObject_VectorcallMethod(m, o7, b+48, int32(-2147483637), dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	Fn12417(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dv
	i2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < i2 {
		goto bx
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = i3
	if i3 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if a3 != 0 {
		goto eC
	}
	dw = i1
	dx = dv
	goto bv
eD:
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = i6
	if i6 != 0 {
		a4 = ah
		a5 = ai
		goto o
	}
	i7 = a3
	i8 = ah
	i9 = ai
	goto a3
}
