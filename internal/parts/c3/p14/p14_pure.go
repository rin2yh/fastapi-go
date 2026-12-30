//go:build !arm64 && !amd64

package p14

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p13"
	"unsafe"
)

func Fn1059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var xz, b, kA, kB, xA, i, xB, dQ, U, xC, xD, g, g8, e8, kC, kD int32
	var d, ab, ax, e, af, xE, kE, xF, kF, xG, xH, c, aj, xI, kG, xJ int32
	var kH, xK, xL, ay, xM, xN, xO, xP, kI, kJ, kK, kL, kM, xQ, kN, xR int32
	var kO, xS, xT, az, e9, xU, xV, xW, xX, kP, kQ, kR, kS, kT, xY, kU int32
	var xZ, kV, x0, x1, be, x2, kW, x3, kX, x4, x5, aA, kY, kZ, x6, x7 int32
	var x8, x9, k0, k1, k2, k3, k4, k5, ya, hU, yb, fa, k6, k7, yc, yd int32
	var ye, k8, bf, yf, yg, hV, hW, k9, la, lb, lc, fb, ld, dR, le, aI int32
	var lf, lg, lh, li, yh, yi, yj, yk, lj, lk, ll, lm, ln, lo, yl, hX int32
	var ym, fc, lp, lq, yn, yo, yp, lr, bg, yq, yr, hY, hZ, ls, lt, lu int32
	var lv, dS, lw, lx, cn, ys, co, ly, lz, lA, lB, lC, lD, lE, lF, lG int32
	var lH, lI, lJ, ak, lK, yt, h0, yu, fd, lL, lM, lN, yv, yw, yx, h1 int32
	var yy, dT, h2, lO, g9, yz, yA, yB, lP, yC, lQ, yD, yE, bV, lR, yF int32
	var h3, yG, fe, lS, lT, yH, yI, yJ, lU, cp, lV, lW, bh, lX, lY, lZ int32
	var l7, l8, yK, yL, bW, yM, yN, h4, h5, l9, ma, mb, mc, ff, h6, md int32
	var me, fg, mf, mg, mh, mi, mj, yO, h7, fh, mk, ml, al, mm, yP, yQ int32
	var bX, mn, yR, yS, h8, h9, mo, mp, mq, mr, fi, ms, mt, ia, aJ, mu int32
	var mv, ha, yT, yU, yV, yW, mw, mx, my, mz, mA, fj, ib, mB, mC, yX int32
	var yY, yZ, fk, mD, mE, am, mF, y0, y1, bY, y2, y3, ic, id, mG, mH int32
	var mI, mJ, fl, mK, mL, ie, aK, mM, mN, cq, y4, y5, y6, y7, mO, mP int32
	var mQ, mR, mS, y8, y9, aB, za, mT, zb, mU, zc, zd, ae, ig, mV, ih int32
	var ze, mW, mX, zf, zg, zh, zi, zj, zk, zl, zm, zn, zo, zp, hb, zq int32
	var ii, hc, mY, aL, mZ, zr, zs, zt, m0, fm, m1, m2, zu, zv, ij, ik int32
	var m3, m4, m5, m6, m7, m8, il, fn, fo, m9, na, nb, nc, hd, fp, nd int32
	var ne, f, zw, nf, zx, ng, zy, zz, dU, nh, ni, nj, zA, zB, nk, zC int32
	var nl, zD, zE, bi, zF, nm, zG, nn, zH, zI, aC, no, np, zJ, zK, zL int32
	var zM, nq, nr, ns, nt, nu, zN, nv, zO, nw, zP, zQ, cr, nx, zR, zS int32
	var zT, ny, nz, nA, zU, zV, bZ, zW, zX, im, in, nB, nC, nD, nE, fq int32
	var nF, nG, io, aM, nH, nI, ip, zY, zZ, z0, z1, nJ, nK, nL, nM, nN int32
	var nO, z2, z3, b0, z4, z5, iq, ir, nP, nQ, nR, nS, fr, nT, nU, is int32
	var dV, nV, nW, aD, nX, nY, z6, z7, nZ, n0, n1, z8, it, he, n2, l int32
	var dW, b1, iu, n3, n4, z9, n5, n6, n7, iv, b2, n8, Aa, n9, Ab, oa int32
	var Ac, Ad, cs, Ae, ob, oc, od, Af, Ag, oe, iw, of, og, oh, oi, Ah int32
	var Ai, bj, Aj, Ak, b3, Al, Am, ix, iy, oj, ok, ol, om, on, iz, fs int32
	var oo, dX, op, oq, An, Ao, iA, iB, or, os, ot, ou, ov, hf, dY, ow int32
	var Ap, ct, ox, oy, oz, oA, oB, oC, oD, oE, iC, oF, oG, oH, b4, aN int32
	var Aq, hg, oI, oJ, oK, oL, oM, bk, Ar, As, bl, At, Au, ft, Av, Aw int32
	var iD, iE, oN, oO, oP, oQ, oR, iF, oS, fu, aO, oT, oU, oV, oW, hh int32
	var Ax, Ay, Az, AA, oX, oY, oZ, o0, o1, V, AB, AC, b5, AD, AE, iG int32
	var iH, o2, o3, o4, o5, fv, o6, iI, o7, P, o8, o9, pa, AF, AG, pb int32
	var pc, hi, pd, AH, pe, iJ, pf, pg, fw, AI, AJ, AK, AL, iK, ph, pi int32
	var pj, AM, AN, AO, hj, pk, iL, pl, pm, pn, iM, fx, fy, po, pp, an int32
	var pq, pr, ps, AP, iN, cu, fz, pt, AQ, AR, b6, pu, pv, pw, px, py int32
	var W, ao, pz, pA, pB, pC, pD, AS, AT, b7, AU, AV, iO, iP, pE, pF int32
	var pG, pH, pI, fA, pJ, iQ, fB, pK, pL, AW, AX, pM, hk, pN, pO, pP int32
	var pQ, AY, AZ, b8, A0, A1, iR, iS, pR, pS, pT, pU, hl, pV, pW, dZ int32
	var A2, cv, pX, d0, pY, pZ, p0, p1, p2, p3, p4, bm, A3, p5, fC, p6 int32
	var aE, p7, A4, A5, b9, A6, A7, iT, iU, p8, p9, qa, qb, fD, qc, iV int32
	var qd, aP, qe, qf, iW, A8, A9, Ba, Bb, qg, qh, qi, qj, qk, Bc, Bd int32
	var bn, Be, ql, Bf, qm, Bg, Bh, cw, Bi, Bj, iX, iY, qn, qo, qp, qq int32
	var hm, qr, qs, d1, Bk, cx, qt, d2, qu, qv, qw, qx, qy, qz, iZ, qA int32
	var qB, qC, bo, aF, qD, qE, Bl, Bm, X, ap, bp, qF, qG, qH, Bn, qI int32
	var qJ, Bo, Bp, Bq, qK, qL, qM, Br, Bs, qN, Bt, Bu, Bv, aG, hn, qO int32
	var i0, Bw, Bx, aq, qP, i1, qQ, qR, qS, i2, qT, qU, qV, qW, i3, By int32
	var Bz, BA, qX, qY, qZ, i4, BB, i5, ho, q0, ac, q1, ag, cy, q2, q3 int32
	var q4, BC, BD, BE, i6, BF, BG, BH, q5, cz, q6, d3, q7, BI, BJ, BK int32
	var q8, q9, ra, d4, rb, BL, BM, BN, rc, rd, BO, BP, re, hp, rf, rg int32
	var fE, rh, ri, cA, Q, BQ, BR, BS, rj, BT, BU, ca, BV, BW, i7, i8 int32
	var rk, rl, rm, rn, fF, ro, i9, rp, hq, rq, rr, ja, rs, rt, BX, BY int32
	var ah, BZ, B0, B1, B2, ru, rv, rw, rx, B3, B4, cb, B5, B6, jb, jc int32
	var ry, rz, rA, rB, fG, rC, jd, rD, hr, rE, rF, rG, rH, aQ, je, jf int32
	var rI, rJ, rK, hs, jg, rL, rM, rN, rO, rP, cB, rQ, rR, d5, cC, rS int32
	var bq, br, rT, rU, rV, B7, rW, rX, B8, B9, Ca, bs, rY, bt, rZ, r0 int32
	var r1, bu, bv, Cb, r2, Cc, r3, Cd, Ce, cc, r4, r5, r6, r7, d6, r8 int32
	var Cf, Cg, Ch, r9, sa, Ci, Cj, cd, Ck, Cl, jh, ji, sb, sc, sd, se int32
	var fH, sf, sg, jj, ht, sh, si, sj, fI, sk, aR, hu, hv, hw, hx, hy int32
	var hz, hA, hB, hC, hD, k, n, o, p, s, q, r, h, t, Cm, Cn int32
	var Co, Cp, sl, sm, sn, so, fJ, jk, sp, sq, sr, fK, Cq, Cr, bw, jl int32
	var Cs, Ct, fL, Cu, Cv, jm, jn, ss, st, su, sv, sw, jo, fM, sx, aS int32
	var sy, sz, sA, sB, fN, sC, Cw, Cx, Cy, Cz, sD, sE, sF, sG, sH, CA int32
	var sI, CB, sJ, CC, CD, jp, sK, sL, sM, j, hE, CE, ad, sN, jq, sO int32
	var CF, CG, ce, CH, CI, jr, js, sP, sQ, sR, sS, sT, sU, hF, d7, CJ int32
	var cD, sV, R, sW, sX, sY, sZ, s0, s1, s2, s3, s4, CK, CL, s5, s6 int32
	var hG, s7, CM, jt, hH, s8, CN, s9, ju, ta, tb, fO, CO, CP, CQ, CR int32
	var jv, tc, td, te, CS, CT, CU, hI, tf, hJ, tg, jw, th, ti, tj, jx int32
	var tk, fP, fQ, fR, tl, tm, ai, tn, to, CV, CW, hK, d8, tp, CX, d9 int32
	var CY, fS, tq, CZ, C0, tr, ts, tt, tu, tv, tw, cf, cg, ch, C1, hL int32
	var tx, ty, tz, tA, C2, C3, hM, tB, tC, C4, tD, fT, fU, fV, tE, C5 int32
	var C6, ci, C7, C8, jy, jz, tF, tG, tH, tI, fW, tJ, jA, tK, ea, tL int32
	var tM, tN, fX, tO, tP, tQ, tR, C9, Da, cj, tS, Db, Dc, jB, jC, tT int32
	var tU, tV, tW, fY, tX, tY, jD, Y, tZ, t0, Dd, De, Df, Dg, t1, t2 int32
	var t3, Dh, Di, cE, Dj, t4, Dk, t5, Dl, Dm, cF, jE, t6, t7, t8, t9 int32
	var ua, ub, fZ, uc, ud, ue, uf, hN, jF, Dn, ug, Do, Dp, Dq, Dr, Ds int32
	var Dt, Du, Dv, Dw, Dx, Dy, hO, cG, Dz, DA, f0, uh, ui, uj, jG, DB int32
	var DC, f1, uk, ul, um, f2, un, uo, jH, jI, jJ, ar, as, at, au, av int32
	var up, uq, jK, jL, jM, ur, us, DD, DE, DF, DG, DH, ut, jN, jO, uu int32
	var uv, uw, ux, uy, uz, uA, uB, bx, uC, uD, ck, uE, uF, uG, uH, eb int32
	var uI, hP, hQ, hR, by, jP, jQ, jR, jS, ec, uJ, uK, uL, uM, uN, uO int32
	var uP, uQ, uR, uS, uT, uU, uV, uW, uX, aH, Z, aa, f3, uY, uZ, u0 int32
	var u1, u2, u3, u4, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, u5 int32
	var u6, u7, u8, u9, j4, j5, j6, j7, j8, j9, f4, f5, f6, f7, f8, f9 int32
	var ga, gb, va, vb, vc, vd, ve, vf, vg, vh, vi, vj, vk, vl, vm, vn int32
	var vo, vp, vq, vr, vs, vt, vu, vv, vw, vx, ka, kb, kc, kd, vy, vz int32
	var vA, vB, bz, aw, ke, vC, vD, vE, vF, vG, aT, vH, vI, vJ, vK, vL int32
	var vM, vN, vO, vP, vQ, vR, vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1 int32
	var bA, v2, v3, v4, v5, v6, v7, v8, v9, wa, wb, wc, wd, we, wf, wg int32
	var wh, wi, wj, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, wu, wv, ww int32
	var wx, wy, wz, S, T, wA, wB, wC, aU, wD, wE, wF, wG, wH, wI, wJ int32
	var wK, wL, bB, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, kf, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, wM, wN, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, en, eo, ep, eq, er, es, et, eu, gc, gd, ge, gf, gg int32
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int32
	var wO, wP, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, wQ, wR, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, kg int32
	var kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw int32
	var kx, ky, kz, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, cl, bU, wS, wT, wU, wV, gy, gz, gA, gB, gC int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, cm, wW, wX, wY int32
	var wZ, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, w0, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, w1, w2, dA, hS int32
	var dB, hT, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var w3, w4, w5, w6, w7, w8, w9, xa, xb, xc, xd, xe, xf, xg, xh, xi int32
	var xj, xk, xl, xm, xn, xo, xp, xq, xr, xs, xt, xu, xv, xw, xx, xy int32
	_, _, _, _, _, _, _ = AL, AO, Bq, Ca, CR, CU, DH
	xz = m.G0
	b = xz - 144
	m.G0 = b
	kA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < kA {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = kA + 1
df:
	kB = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = xA
	i = 0
	xB = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[1])))
	dQ = Fn854(m, xB, b+112, 1)
	a = m.M
	if dQ != 0 {
		goto dg
	}
	U = 0
	u = l4
	v = b
	w = U
	x = i
	y = 841
	z = U
	A = U
	B = U
	C = U
	D = U
	E = U
	F = U
	G = U
	H = U
	I = U
	J = U
	K = U
	L = U
	N = U
	O = U
a:
	w0 = m.G1
	Fn868(m, w0+71458, y, w0+2649)
	a = m.M
	gP = u
	gQ = v
	gR = w
	gS = x
	gT = z
	gU = A
	gV = B
	gW = C
	gX = D
	gY = E
	gZ = F
	g0 = G
	g1 = H
	g2 = I
	g3 = J
	g4 = K
	g5 = L
	g6 = N
	g7 = O
u:
	if g7 == 0 {
		dA = gP
		hS = gQ
		dB = gR
		hT = gS
		dC = gT
		dD = gU
		dE = gV
		dF = gW
		dG = gX
		dH = gY
		dI = gZ
		dJ = g0
		dK = g1
		dL = g2
		dM = g3
		dN = g4
		dO = g5
		dP = g6
		goto v
	}
	dh = gP
	di = gQ
	dj = gR
	dk = gS
	dl = gT
	dm = gU
	dn = gV
	do = gW
	dp = gX
	dq = gY
	dr = gZ
	ds = g0
	dt = g1
	du = g2
	dv = g3
	dw = g4
	dx = g5
	dy = g6
	dz = g7
l:
	w1 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < w1 {
		dA = dh
		hS = di
		dB = dj
		hT = dk
		dC = dl
		dD = dm
		dE = dn
		dF = do
		dG = dp
		dH = dq
		dI = dr
		dJ = ds
		dK = dt
		dL = du
		dM = dv
		dN = dw
		dO = dx
		dP = dy
		goto v
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = w2
	if w2 != 0 {
		dA = dh
		hS = di
		dB = dj
		hT = dk
		dC = dl
		dD = dm
		dE = dn
		dF = do
		dG = dp
		dH = dq
		dI = dr
		dJ = ds
		dK = dt
		dL = du
		dM = dv
		dN = dw
		dO = dx
		dP = dy
		goto v
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	dA = dh
	hS = di
	dB = dj
	hT = dk
	dC = dl
	dD = dm
	dE = dn
	dF = do
	dG = dp
	dH = dq
	dI = dr
	dJ = ds
	dK = dt
	dL = du
	dM = dv
	dN = dw
	dO = dx
	dP = dy
v:
	if dP == 0 {
		goto w
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < w3 {
		goto w
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = w4
	if w4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
w:
	if dO == 0 {
		goto x
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < w5 {
		goto x
	}
	w6 = w5 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = w6
	if w6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
x:
	if dN == 0 {
		goto y
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < w7 {
		goto y
	}
	w8 = w7 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = w8
	if w8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
y:
	if dM == 0 {
		goto z
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < w9 {
		goto z
	}
	xa = w9 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = xa
	if xa != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
z:
	if dL == 0 {
		goto A
	}
	xb = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < xb {
		goto A
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = xc
	if xc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
A:
	if dK == 0 {
		goto B
	}
	xd = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < xd {
		goto B
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = xe
	if xe != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
B:
	if dJ == 0 {
		goto C
	}
	xf = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < xf {
		goto C
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = xg
	if xg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
C:
	if dI == 0 {
		goto D
	}
	xh = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < xh {
		goto D
	}
	xi = xh + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = xi
	if xi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
D:
	if dH == 0 {
		goto E
	}
	xj = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < xj {
		goto E
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = xk
	if xk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
E:
	if dG == 0 {
		goto F
	}
	xl = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < xl {
		goto F
	}
	xm = xl + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = xm
	if xm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
F:
	if dF == 0 {
		goto G
	}
	xn = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < xn {
		goto G
	}
	xo = xn + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = xo
	if xo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
G:
	if dB == 0 {
		goto H
	}
	xp = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < xp {
		goto H
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = xq
	if xq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
H:
	if dE == 0 {
		goto I
	}
	xr = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < xr {
		goto I
	}
	xs = xr + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = xs
	if xs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
I:
	if dD == 0 {
		goto J
	}
	xt = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < xt {
		goto J
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = xu
	if xu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
J:
	if dC == 0 {
		goto K
	}
	xv = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < xv {
		goto K
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = xw
	if xw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
K:
	if dA == 0 {
		goto L
	}
	xx = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < xx {
		goto L
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = xy
	if xy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
L:
	m.G0 = hS + 144
	return hT
dg:
	xC = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[0])))
	g = Fn855(m, dQ, xD)
	a = m.M
	if g != 0 {
		goto dh
	}
	g8 = 0
	vW = dQ
	vX = 841
	vY = g8
	vZ = g8
	v0 = g8
	v1 = g8
di:
	bA = 0
	v2 = l4
	v3 = vW
	v4 = vX
	v5 = bA
	v6 = bA
	v7 = bA
	v8 = bA
	v9 = bA
	wa = bA
	wb = bA
	wc = bA
	wd = bA
	we = vY
	wf = vZ
	wg = v0
	wh = v1
dj:
	wi = v2
	wj = v3
	wk = v4
	wl = v5
	wm = 0
	wn = v6
	wo = v7
	wp = v8
	wq = v9
	wr = wa
	ws = wb
	wt = wc
	wu = wd
	wv = we
	ww = wf
	wx = wg
	wy = wh
dk:
	wz = 0
	aV = wi
	aW = wj
	aX = wk
	aY = wl
	aZ = wm
	a0 = wz
	a1 = wn
	a2 = wo
	a3 = wp
	a4 = wq
	a5 = wr
	a6 = ws
	a7 = wt
	a8 = wu
	a9 = wv
	ba = ww
	bb = wx
	bc = wy
	bd = wz
f:
	wM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < wM {
		ed = aV
		ee = aX
		ef = aY
		eg = aZ
		eh = a0
		ei = a1
		ej = a2
		ek = a3
		el = a4
		em = a5
		en = a6
		eo = a7
		ep = a8
		eq = a9
		er = ba
		es = bb
		et = bc
		eu = bd
		goto m
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = wN
	if wN != 0 {
		ed = aV
		ee = aX
		ef = aY
		eg = aZ
		eh = a0
		ei = a1
		ej = a2
		ek = a3
		el = a4
		em = a5
		en = a6
		eo = a7
		ep = a8
		eq = a9
		er = ba
		es = bb
		et = bc
		eu = bd
		goto m
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	ed = aV
	ee = aX
	ef = aY
	eg = aZ
	eh = a0
	ei = a1
	ej = a2
	ek = a3
	el = a4
	em = a5
	en = a6
	eo = a7
	ep = a8
	eq = a9
	er = ba
	es = bb
	et = bc
	eu = bd
m:
	if eg == 0 {
		cX = ed
		cY = b
		cZ = i
		c0 = ee
		c1 = ef
		c2 = eh
		c3 = ei
		c4 = ej
		c5 = ek
		c6 = el
		c7 = em
		c8 = en
		c9 = eo
		da = ep
		db = eq
		dc = er
		dd = es
		de = g
		df = et
		dg = eu
		goto i
	}
	gc = ed
	gd = b
	ge = i
	gf = ee
	gg = ef
	gh = eg
	gi = eh
	gj = ei
	gk = ej
	gl = ek
	gm = el
	gn = em
	gp = en
	gq = eo
	gr = ep
	gs = eq
	gt = er
	gu = es
	gv = g
	gw = et
	gx = eu
aj:
	wO = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < wO {
		cX = gc
		cY = gd
		cZ = ge
		c0 = gf
		c1 = gg
		c2 = gi
		c3 = gj
		c4 = gk
		c5 = gl
		c6 = gm
		c7 = gn
		c8 = gp
		c9 = gq
		da = gr
		db = gs
		dc = gt
		dd = gu
		de = gv
		df = gw
		dg = gx
		goto i
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = wP
	if wP != 0 {
		cX = gc
		cY = gd
		cZ = ge
		c0 = gf
		c1 = gg
		c2 = gi
		c3 = gj
		c4 = gk
		c5 = gl
		c6 = gm
		c7 = gn
		c8 = gp
		c9 = gq
		da = gr
		db = gs
		dc = gt
		dd = gu
		de = gv
		df = gw
		dg = gx
		goto i
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
	cX = gc
	cY = gd
	cZ = ge
	c0 = gf
	c1 = gg
	c2 = gi
	c3 = gj
	c4 = gk
	c5 = gl
	c6 = gm
	c7 = gn
	c8 = gp
	c9 = gq
	da = gr
	db = gs
	dc = gt
	dd = gu
	de = gv
	df = gw
	dg = gx
i:
	if c2 == 0 {
		eP = cX
		eQ = cY
		eR = cZ
		eS = c0
		eT = c1
		eU = c3
		eV = c4
		eW = c5
		eX = c6
		eY = c7
		eZ = c8
		e0 = c9
		e1 = da
		e2 = db
		e3 = dc
		e4 = dd
		e5 = de
		e6 = df
		e7 = dg
		goto n
	}
	ev = cX
	ew = cY
	ex = cZ
	ey = c0
	ez = c1
	eA = c2
	eB = c3
	eC = c4
	eD = c5
	eE = c6
	eF = c7
	eG = c8
	eH = c9
	eI = da
	eJ = db
	eK = dc
	eL = dd
	eM = de
	eN = df
	eO = dg
M:
	wQ = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < wQ {
		eP = ev
		eQ = ew
		eR = ex
		eS = ey
		eT = ez
		eU = eB
		eV = eC
		eW = eD
		eX = eE
		eY = eF
		eZ = eG
		e0 = eH
		e1 = eI
		e2 = eJ
		e3 = eK
		e4 = eL
		e5 = eM
		e6 = eN
		e7 = eO
		goto n
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = wR
	if wR != 0 {
		eP = ev
		eQ = ew
		eR = ex
		eS = ey
		eT = ez
		eU = eB
		eV = eC
		eW = eD
		eX = eE
		eY = eF
		eZ = eG
		e0 = eH
		e1 = eI
		e2 = eJ
		e3 = eK
		e4 = eL
		e5 = eM
		e6 = eN
		e7 = eO
		goto n
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	eP = ev
	eQ = ew
	eR = ex
	eS = ey
	eT = ez
	eU = eB
	eV = eC
	eW = eD
	eX = eE
	eY = eF
	eZ = eG
	e0 = eH
	e1 = eI
	e2 = eJ
	e3 = eK
	e4 = eL
	e5 = eM
	e6 = eN
	e7 = eO
n:
	if e6 != 0 {
		goto dl
	}
	gy = eY
	gz = eP
	gA = eQ
	gB = eR
	gC = eS
	gD = eT
	gE = eU
	gF = eV
	gG = eW
	gH = eX
	gI = eZ
	gJ = e0
	gK = e1
	gL = e2
	gM = e3
	gN = e4
	gO = e5
	cm = e7
o:
	wW = 0
	if cm == wW {
		goto N
	}
	wX = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < wX {
		goto N
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = wY
	if wY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
N:
	wZ = 0
	u = gz
	v = gA
	w = wZ
	x = gB
	y = gC
	z = gD
	A = wW
	B = wZ
	C = gE
	D = gF
	E = gG
	F = gH
	G = gy
	H = gI
	I = gJ
	J = gK
	K = gL
	L = gM
	N = gN
	O = gO
	goto a
g:
	wS = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < wS {
		goto ak
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = wT
	if wT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ak:
	if bF == 0 {
		gy = bC
		gz = bD
		gA = bE
		gB = bG
		gC = bH
		gD = bI
		gE = bJ
		gF = bK
		gG = bL
		gH = bM
		gI = bN
		gJ = bO
		gK = bP
		gL = bQ
		gM = bR
		gN = bS
		gO = bT
		cm = bU
		goto o
	}
	wU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < wU {
		gy = bC
		gz = bD
		gA = bE
		gB = bG
		gC = bH
		gD = bI
		gE = bJ
		gF = bK
		gG = bL
		gH = bM
		gI = bN
		gJ = bO
		gK = bP
		gL = bQ
		gM = bR
		gN = bS
		gO = bT
		cm = bU
		goto o
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = wV
	if wV != 0 {
		gy = bC
		gz = bD
		gA = bE
		gB = bG
		gC = bH
		gD = bI
		gE = bJ
		gF = bK
		gG = bL
		gH = bM
		gI = bN
		gJ = bO
		gK = bP
		gL = bQ
		gM = bR
		gN = bS
		gO = bT
		cm = bU
		goto o
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	gy = bC
	gz = bD
	gA = bE
	gB = bG
	gC = bH
	gD = bI
	gE = bJ
	gF = bK
	gG = bL
	gH = bM
	gI = bN
	gJ = bO
	gK = bP
	gL = bQ
	gM = bR
	gN = bS
	gO = bT
	cm = bU
	goto o
O:
	bC = kq
	bD = kg
	bE = kh
	bF = ki
	bG = kj
	bH = kk
	bI = kl
	bJ = km
	bK = kn
	bL = ko
	bM = kp
	bN = kr
	bO = ks
	bP = kt
	bQ = ku
	bR = kv
	bS = kw
	bT = kx
	cl = ky
	bU = kz
	goto g
h:
	kf = 0
	if cI == kf {
		ed = cH
		ee = cJ
		ef = kf
		eg = cK
		eh = cL
		ei = cM
		ej = cN
		ek = cO
		el = cP
		em = cQ
		en = cR
		eo = cS
		ep = cT
		eq = cU
		er = e
		es = d
		et = cV
		eu = cW
		goto m
	}
	aV = cH
	aW = cI
	aX = cJ
	aY = kf
	aZ = cK
	a0 = cL
	a1 = cM
	a2 = cN
	a3 = cO
	a4 = cP
	a5 = cQ
	a6 = cR
	a7 = cS
	a8 = cT
	a9 = cU
	ba = e
	bb = d
	bc = cV
	bd = cW
	goto f
al:
	bB = 0
	cH = l4
	cI = wH
	cJ = wI
	cK = bB
	cL = wJ
	cM = bB
	cN = bB
	cO = bB
	cP = bB
	cQ = bB
	cR = bB
	cS = bB
	cT = bB
	cU = c
	cV = wK
	cW = wL
	goto h
am:
	wG = 0
	wH = wD
	wI = wE
	wJ = wG
	wK = wF
	wL = wG
	goto al
an:
	aU = 0
	u = l4
	v = b
	w = aU
	x = i
	y = wA
	z = wB
	A = wC
	B = aU
	C = aU
	D = aU
	E = aU
	F = aU
	G = aU
	H = aU
	I = aU
	J = aU
	K = c
	L = e
	N = d
	O = g
	goto a
b:
	wA = S
	wB = T
	wC = 0
	goto an
dh:
	e8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e8 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e8 + 1
	if e8 == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e8
	if e8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	kC = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < kC {
		goto ao
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = kD
	if kD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
ao:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		ab = 0
		u = l4
		v = b
		w = ab
		x = i
		y = 843
		z = ab
		A = ab
		B = ab
		C = ab
		D = ab
		E = ab
		F = ab
		G = ab
		H = ab
		I = ab
		J = ab
		K = ab
		L = ab
		N = ab
		O = g
		goto a
	}
	ax = 0
	e = m.Env.PySet_New(m, ax)
	a = m.M
	if e == 0 {
		af = 0
		u = l4
		v = b
		w = af
		x = i
		y = 844
		z = ax
		A = af
		B = af
		C = af
		D = af
		E = af
		F = af
		G = af
		H = af
		I = af
		J = af
		K = af
		L = af
		N = d
		O = g
		goto a
	}
	xE = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[2])))
	xF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(xF)+72))
	if kF == 0 {
		goto dm
	}
	xG = m.T0[kF].(func(*base.Module, int32, int32) int32)(m, l0, kE)
	a = m.M
	c = xG
dn:
	if c != 0 {
		goto do
	}
	aj = 0
	u = l4
	v = b
	w = aj
	x = i
	y = 845
	z = ax
	A = aj
	B = aj
	C = aj
	D = aj
	E = aj
	F = aj
	G = aj
	H = aj
	I = aj
	J = aj
	K = aj
	L = e
	N = d
	O = g
	goto a
dm:
	xH = m.Env.PyObject_GetAttr(m, l0, kE)
	a = m.M
	c = xH
	goto dn
do:
	xI = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[3])))
	xJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(xJ)+72))
	if kH == 0 {
		goto dp
	}
	xK = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, l0, kG)
	a = m.M
	ay = xK
dq:
	if ay != 0 {
		goto dr
	}
	S = 849
	T = ax
	goto b
dp:
	xL = m.Env.PyObject_GetAttr(m, l0, kG)
	a = m.M
	ay = xL
	goto dq
dr:
	xM = m.G9
	if ay == xM {
		goto ap
	}
	xN = m.G10
	if ay == xN {
		goto ap
	}
	xO = m.G5
	if ay != xO {
		goto ds
	}
ap:
	xP = m.G9
	kK = base.B2i32(ay == xP)
dt:
	kL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kL {
		goto aq
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kM
	if kM != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aq:
	if kK == 0 {
		goto ar
	}
	xQ = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[4])))
	xR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(xR)+72))
	if kO == 0 {
		goto du
	}
	xS = m.T0[kO].(func(*base.Module, int32, int32) int32)(m, l0, kN)
	a = m.M
	az = xS
dv:
	e9 = 850
	if az == 0 {
		S = e9
		T = ax
		goto b
	}
	xU = m.G9
	if az == xU {
		goto as
	}
	xV = m.G10
	if az == xV {
		goto as
	}
	xW = m.G5
	if az != xW {
		goto dw
	}
as:
	xX = m.G9
	kR = base.B2i32(az == xX)
dx:
	kS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kS {
		goto at
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kT
	if kT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
at:
	if kR == 0 {
		goto au
	}
	xY = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[4])))
	xZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(xZ)+72))
	if kV == 0 {
		goto dy
	}
	x0 = m.T0[kV].(func(*base.Module, int32, int32) int32)(m, l0, kU)
	a = m.M
	be = x0
dz:
	if be == 0 {
		S = e9
		T = ax
		goto b
	}
	x2 = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[5])))
	x3 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(x3)+72))
	if kX == 0 {
		goto dA
	}
	x4 = m.T0[kX].(func(*base.Module, int32, int32) int32)(m, be, kW)
	a = m.M
	aA = x4
dB:
	if aA != 0 {
		goto dC
	}
	vU = be
	vV = 850
dD:
	vW = vU
	vX = vV
	vY = c
	vZ = e
	v0 = d
	v1 = 0
	goto di
ds:
	kI = 0
	kJ = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if kI <= kJ {
		kK = kJ
		goto dt
	}
	wD = ay
	wE = 849
	wF = kI
	goto am
av:
	ed = l4
	ee = vH
	ef = vI
	eg = vJ
	eh = vK
	ei = vL
	ej = vM
	ek = vN
	el = vO
	em = vP
	en = vQ
	eo = vR
	ep = vS
	eq = c
	er = e
	es = d
	et = vT
	eu = 0
	goto m
aw:
	aT = 0
	vH = vE
	vI = aT
	vJ = vF
	vK = aT
	vL = aT
	vM = aT
	vN = aT
	vO = aT
	vP = aT
	vQ = aT
	vR = aT
	vS = aT
	vT = vG
	goto av
ax:
	vE = 850
	vF = vC
	vG = vD
	goto aw
Q:
	S = ke
	T = 0
	goto b
ay:
	S = 852
	T = ax
	goto b
ar:
	lK = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[6])))
	h0 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[7])))
	yu = *(*int32)(unsafe.Add(a, uint32(h0)+12))
	fd = m.Env.X_PyDict_GetItem_KnownHash(m, yt, h0, yu)
	a = m.M
	if fd == 0 {
		goto dE
	}
	lL = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < lL {
		g9 = fd
		goto R
	}
	lM = lL + 1
	*(*int32)(unsafe.Add(a, uint32(fd))) = lM
	dT = fd
	h2 = lM
dF:
	if 1073741823 < h2 {
		g9 = dT
		goto R
	}
	lO = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = lO
	if lO != 0 {
		g9 = dT
		goto R
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	g9 = dT
R:
	yz = m.G1
	if c == g9 {
		goto p
	}
	yA = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[8])))
	if c == yA {
		goto p
	}
	yB = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[9])))
	yC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(yC)+72))
	if lQ == 0 {
		goto dG
	}
	yD = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, c, lP)
	a = m.M
	bV = yD
dH:
	if bV == 0 {
		goto S
	}
	lR = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[6])))
	h3 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[10])))
	yG = *(*int32)(unsafe.Add(a, uint32(h3)+12))
	fe = m.Env.X_PyDict_GetItem_KnownHash(m, yF, h3, yG)
	a = m.M
	if fe == 0 {
		goto dI
	}
	lS = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < lS {
		cp = fe
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = lS + 1
	cp = fe
az:
	lV = 0
	lW = Fn1039(m, bV, cp)
	a = m.M
	if lV <= lW {
		goto dJ
	}
	bh = 0
	wi = l4
	wj = cp
	wk = 861
	wl = bh
	wm = bV
	wn = bh
	wo = bh
	wp = bh
	wq = bh
	wr = bh
	ws = bh
	wt = bh
	wu = bh
	wv = c
	ww = e
	wx = d
	wy = lV
	goto dk
du:
	xT = m.Env.PyObject_GetAttr(m, l0, kN)
	a = m.M
	az = xT
	goto dv
dw:
	kP = 0
	kQ = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	if kP <= kQ {
		kR = kQ
		goto dx
	}
	wD = az
	wE = 850
	wF = kP
	goto am
aA:
	lo = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[6])))
	hX = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[11])))
	ym = *(*int32)(unsafe.Add(a, uint32(hX)+12))
	fc = m.Env.X_PyDict_GetItem_KnownHash(m, yl, hX, ym)
	a = m.M
	if fc == 0 {
		goto dK
	}
	lp = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < lp {
		bg = fc
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = lp + 1
	bg = fc
aB:
	yq = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	yr = m.G21
	if yq == yr {
		goto dL
	}
	dS = bg
	lw = -2147483647
	lx = b + 112 | 4
	cn = 0
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cn
	ys = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[12])))
	if co == 0 {
		lH = dS
		lI = cn
		goto dN
	}
	ly = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ly {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ly + 1
dO:
	lz = m.Env.PyObject_Vectorcall(m, dS, lx, lw, co)
	a = m.M
	if cn == 0 {
		goto T
	}
	lA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < lA {
		goto T
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = lB
	if lB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
T:
	lC = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < lC {
		goto aC
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = lD
	if lD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aC:
	lE = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < lE {
		goto aD
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = lF
	if lF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
aD:
	if lz != 0 {
		goto dP
	}
	lG = 0
	lH = lG
	lI = lG
dN:
	lJ = 0
	wH = lH
	wI = 852
	wJ = lI
	wK = lJ
	wL = lJ
	goto al
au:
	k5 = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[6])))
	hU = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[13])))
	yb = *(*int32)(unsafe.Add(a, uint32(hU)+12))
	fa = m.Env.X_PyDict_GetItem_KnownHash(m, ya, hU, yb)
	a = m.M
	if fa == 0 {
		goto dQ
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < k6 {
		bf = fa
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = k6 + 1
	bf = fa
aE:
	yf = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	yg = m.G21
	if yf == yg {
		goto dR
	}
	fb = bf
	ld = b + 116
	dR = 0
	le = -2147483646
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dR
	aI = Fn878(m, fb, ld, le)
	a = m.M
	if dR == 0 {
		goto U
	}
	lf = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < lf {
		goto U
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = lg
	if lg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
U:
	lh = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < lh {
		goto aF
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = li
	if li != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
aF:
	if aI == 0 {
		ke = e9
		goto Q
	}
	yh = m.G9
	if aI == yh {
		goto aG
	}
	yi = m.G10
	if aI == yi {
		goto aG
	}
	yj = m.G5
	if aI != yj {
		goto dT
	}
aG:
	yk = m.G9
	ll = base.B2i32(aI == yk)
dU:
	lm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lm {
		goto aH
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ln
	if ln != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aH:
	if ll != 0 {
		goto ar
	}
	goto aA
dy:
	x1 = m.Env.PyObject_GetAttr(m, l0, kU)
	a = m.M
	be = x1
	goto dz
dA:
	x5 = m.Env.PyObject_GetAttr(m, be, kW)
	a = m.M
	aA = x5
	goto dB
dC:
	kY = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kY {
		goto aI
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = kZ
	if kZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aI:
	x6 = m.G9
	if aA == x6 {
		goto aJ
	}
	x7 = m.G10
	if aA == x7 {
		goto aJ
	}
	x8 = m.G5
	if aA != x8 {
		goto dV
	}
aJ:
	x9 = m.G9
	k2 = base.B2i32(aA == x9)
dW:
	k3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < k3 {
		goto aK
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = k4
	if k4 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aK:
	if k2 != 0 {
		goto aA
	}
	goto au
dV:
	k0 = 0
	k1 = m.Env.PyObject_IsTrue(m, aA)
	a = m.M
	if k1 < k0 {
		vC = aA
		vD = k0
		goto ax
	}
	k2 = k1
	goto dW
dQ:
	k7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k7 == 0 {
		goto dX
	}
	yc = m.G16
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	ye = m.Env.PyErr_GivenExceptionMatches(m, k7, yd)
	a = m.M
	if ye == 0 {
		S = e9
		T = ax
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	k8 = Fn871(m, hU)
	a = m.M
	if k8 == 0 {
		S = e9
		T = ax
		goto b
	}
	bf = k8
	goto aE
dR:
	hV = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	k9 = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < k9 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(hW))) = k9 + 1
dY:
	la = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < la {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(hV))) = la + 1
dZ:
	lb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lb {
		goto aL
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = lc
	if lc != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aL:
	fb = hV
	ld = b + 112
	dR = hW
	le = 3
	goto dS
dT:
	lj = 0
	lk = m.Env.PyObject_IsTrue(m, aI)
	a = m.M
	if lk < lj {
		vC = aI
		vD = lj
		goto ax
	}
	ll = lk
	goto dU
dK:
	lq = m.Env.PyErr_Occurred(m)
	a = m.M
	if lq == 0 {
		goto d0
	}
	yn = m.G16
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	yp = m.Env.PyErr_GivenExceptionMatches(m, lq, yo)
	a = m.M
	if yp == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d0:
	lr = Fn871(m, hX)
	a = m.M
	if lr == 0 {
		goto ay
	}
	bg = lr
	goto aB
dL:
	hY = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < ls {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(hZ))) = ls + 1
d1:
	lt = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < lt {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = lt + 1
d2:
	lu = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < lu {
		goto aM
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = lv
	if lv != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aM:
	dS = hY
	lw = 2
	lx = b + 112
	cn = hZ
	goto dM
dP:
	ak = 0
	dh = l4
	di = b
	dj = ak
	dk = lz
	dl = ak
	dm = ak
	dn = ak
	do = ak
	dp = ak
	dq = ak
	dr = ak
	ds = ak
	dt = ak
	du = ak
	dv = ak
	dw = c
	dx = e
	dy = d
	dz = g
	goto l
S:
	S = 861
	T = ax
	goto b
dE:
	lN = m.Env.PyErr_Occurred(m)
	a = m.M
	if lN == 0 {
		goto d3
	}
	yv = m.G16
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	yx = m.Env.PyErr_GivenExceptionMatches(m, lN, yw)
	a = m.M
	if yx == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	h1 = Fn871(m, h0)
	a = m.M
	if h1 == 0 {
		goto S
	}
	yy = *(*int32)(unsafe.Add(a, uint32(h1)))
	dT = h1
	h2 = yy
	goto dF
aN:
	aw = 0
	gc = l4
	gd = b
	ge = i
	gf = 861
	gg = aw
	gh = bV
	gi = aw
	gj = aw
	gk = aw
	gl = aw
	gm = aw
	gn = aw
	gp = aw
	gq = aw
	gr = aw
	gs = c
	gt = e
	gu = d
	gv = g
	gw = aw
	gx = aw
	goto aj
d4:
	yR = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	yS = m.G21
	if yR == yS {
		goto d5
	}
	fi = bX
	ms = -2147483647
	mt = b + 116
	ia = 0
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ia
	aJ = Fn878(m, fi, mt, ms)
	a = m.M
	Fn836(m, ia)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < mu {
		goto aO
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = mv
	if mv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
aO:
	ha = 0
	if aJ == ha {
		S = mm
		T = ha
		goto b
	}
	yT = m.G9
	if aJ == yT {
		goto aP
	}
	yU = m.G10
	if aJ == yU {
		goto aP
	}
	yV = m.G5
	if aJ != yV {
		goto d7
	}
aP:
	yW = m.G9
	my = base.B2i32(aJ == yW)
d8:
	mz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mz {
		goto aQ
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mA
	if mA != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aQ:
	if my == 0 {
		goto d9
	}
	fj = m.Env.PyDict_New(m)
	a = m.M
	if fj != 0 {
		goto ea
	}
	S = 864
	T = ha
	goto b
aR:
	wA = mn
	wB = 0
	wC = mh
	goto an
eb:
	mm = 863
	yP = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[14])))
	bX = Fn856(m, yQ)
	a = m.M
	if bX != 0 {
		goto d4
	}
	mn = mm
	goto aR
p:
	h7 = m.Env.PyDict_New(m)
	a = m.M
	if h7 != 0 {
		goto ec
	}
	S = 862
	T = ax
	goto b
dG:
	yE = m.Env.PyObject_GetAttr(m, c, lP)
	a = m.M
	bV = yE
	goto dH
dI:
	lT = m.Env.PyErr_Occurred(m)
	a = m.M
	if lT == 0 {
		goto ed
	}
	yH = m.G16
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	yJ = m.Env.PyErr_GivenExceptionMatches(m, lT, yI)
	a = m.M
	if yJ == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ed:
	lU = Fn871(m, h3)
	a = m.M
	if lU == 0 {
		goto aN
	}
	cp = lU
	goto az
dJ:
	lX = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lX {
		goto aS
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = lY
	if lY != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aS:
	lZ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < lZ {
		goto aT
	}
	l7 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = l7
	if l7 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aT:
	if lW != 0 {
		goto p
	}
	l8 = 861
	yK = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[15])))
	bW = Fn856(m, yL)
	a = m.M
	if bW == 0 {
		ke = l8
		goto Q
	}
	yM = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	yN = m.G21
	if yM == yN {
		goto ee
	}
	ff = bW
	h6 = 0
	md = b + 116
	me = -2147483647
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h6
	fg = Fn878(m, ff, md, me)
	a = m.M
	Fn836(m, h6)
	a = m.M
	mf = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < mf {
		goto aU
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = mg
	if mg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
aU:
	mh = 0
	if fg == mh {
		mn = l8
		goto aR
	}
	mi = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < mi {
		goto aV
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = mj
	if mj != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
aV:
	yO = m.G8
	if fg != yO {
		goto eb
	}
	goto p
ee:
	h4 = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	l9 = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < l9 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(h5))) = l9 + 1
eg:
	ma = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < ma {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(h4))) = ma + 1
eh:
	mb = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < mb {
		goto aW
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = mc
	if mc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aW:
	ff = h4
	h6 = h5
	md = b + 112
	me = 2
	goto ef
ec:
	fh = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if fh == 0 {
		vU = h7
		vV = 862
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(fh)+16)) = h7
	mk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mk {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = mk + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(fh)+20)) = d
	ml = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ml {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ml + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(fh)+24)) = e
	al = 0
	dh = l4
	di = b
	dj = al
	dk = fh
	dl = al
	dm = al
	dn = al
	do = al
	dp = al
	dq = al
	dr = al
	ds = al
	dt = al
	du = al
	dv = al
	dw = c
	dx = e
	dy = d
	dz = g
	goto l
d5:
	h8 = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	mo = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < mo {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = mo + 1
ek:
	mp = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < mp {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(h8))) = mp + 1
el:
	mq = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < mq {
		goto aX
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = mr
	if mr != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aX:
	fi = h8
	ms = 2
	mt = b + 112
	ia = h9
	goto d6
aY:
	bz = 0
	bC = bz
	bD = l4
	bE = b
	bF = vy
	bG = i
	bH = vz
	bI = bz
	bJ = bz
	bK = bz
	bL = bz
	bM = bz
	bN = bz
	bO = bz
	bP = bz
	bQ = c
	bR = e
	bS = d
	bT = g
	cl = vA
	bU = vB
	goto g
V:
	vy = 0
	vz = kb
	vA = kc
	vB = kd
	goto aY
aZ:
	ka = 0
	ev = vm
	ew = b
	ex = i
	ey = vn
	ez = ka
	eA = vo
	eB = ka
	eC = vp
	eD = vq
	eE = vr
	eF = vs
	eG = vt
	eH = vu
	eI = vv
	eJ = vw
	eK = e
	eL = d
	eM = g
	eN = vx
	eO = ka
	goto M
a0:
	vl = 0
	vm = vb
	vn = vc
	vo = vd
	vp = vl
	vq = vl
	vr = ve
	vs = vf
	vt = vg
	vu = vh
	vv = vi
	vw = vj
	vx = vk
	goto aZ
j:
	va = 0
	vb = f4
	vc = f5
	vd = f6
	ve = va
	vf = va
	vg = f7
	vh = f8
	vi = f9
	vj = ga
	vk = gb
	goto a0
W:
	f4 = l4
	f5 = j4
	f6 = j5
	f7 = 0
	f8 = j6
	f9 = j7
	ga = j8
	gb = j9
	goto j
a1:
	j4 = u6
	j5 = u7
	j6 = 0
	j7 = u8
	j8 = c
	j9 = u9
	goto W
X:
	u5 = 0
	u = l4
	v = b
	w = jU
	x = i
	y = jV
	z = jW
	A = jX
	B = jY
	C = jZ
	D = j0
	E = j1
	F = j2
	G = j3
	H = u5
	I = u5
	J = f
	K = c
	L = e
	N = d
	O = g
	goto a
a2:
	jT = 0
	jU = uY
	jV = uZ
	jW = u0
	jX = u1
	jY = u2
	jZ = u3
	j0 = u4
	j1 = jT
	j2 = jT
	j3 = jT
	goto X
c:
	f3 = 0
	uY = f3
	uZ = Z
	u0 = aa
	u1 = f3
	u2 = f3
	u3 = f3
	u4 = f3
	goto a2
a3:
	aH = 0
	gc = l4
	gd = b
	ge = i
	gf = uW
	gg = aH
	gh = uX
	gi = aH
	gj = aH
	gk = aH
	gl = aH
	gm = aH
	gn = aH
	gp = aH
	gq = aH
	gr = f
	gs = c
	gt = e
	gu = d
	gv = g
	gw = aH
	gx = aH
	goto aj
a4:
	uV = 0
	eP = uJ
	eQ = b
	eR = i
	eS = uK
	eT = uV
	eU = uL
	eV = uM
	eW = uN
	eX = uO
	eY = uP
	eZ = uQ
	e0 = uR
	e1 = uS
	e2 = uT
	e3 = e
	e4 = d
	e5 = g
	e6 = uU
	e7 = uV
	goto n
Y:
	ec = 0
	uJ = l4
	uK = jP
	uL = ec
	uM = ec
	uN = ec
	uO = ec
	uP = ec
	uQ = ec
	uR = jQ
	uS = jR
	uT = c
	uU = jS
	goto a4
d7:
	mw = 0
	mx = m.Env.PyObject_IsTrue(m, aJ)
	a = m.M
	if mw <= mx {
		my = mx
		goto d8
	}
	jP = 863
	jQ = 0
	jR = mw
	jS = aJ
	goto Y
d9:
	mF = 865
	y0 = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[16])))
	bY = Fn856(m, y1)
	a = m.M
	if bY == 0 {
		S = mF
		T = ha
		goto b
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	y3 = m.G21
	if y2 == y3 {
		goto em
	}
	fl = bY
	mK = -2147483647
	mL = b + 116
	ie = 0
en:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ie
	aK = Fn878(m, fl, mL, mK)
	a = m.M
	Fn836(m, ie)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < mM {
		goto a5
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = mN
	if mN != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
a5:
	cq = 0
	if aK == cq {
		S = mF
		T = cq
		goto b
	}
	y4 = m.G9
	if aK == y4 {
		goto a6
	}
	y5 = m.G10
	if aK == y5 {
		goto a6
	}
	y6 = m.G5
	if aK != y6 {
		goto eo
	}
a6:
	y7 = m.G9
	mQ = base.B2i32(aK == y7)
ep:
	mR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < mR {
		goto a7
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = mS
	if mS != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a7:
	if mQ == 0 {
		goto eq
	}
	y8 = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[17])))
	aB = Fn856(m, y9)
	a = m.M
	if aB != 0 {
		goto er
	}
	S = 866
	T = cq
	goto b
ea:
	ib = 0
	mB = 864
	mC = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[18])))
	yY = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[19])))
	yZ = m.Env.PyDict_SetItem(m, fj, yX, yY)
	a = m.M
	if yZ < ib {
		kb = mB
		kc = fj
		kd = ib
		goto V
	}
	fk = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if fk == 0 {
		kb = mB
		kc = fj
		kd = ib
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(fk)+16)) = fj
	mD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mD {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = mD + 1
es:
	*(*int32)(unsafe.Add(a, uint32(fk)+20)) = d
	mE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mE {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = mE + 1
et:
	*(*int32)(unsafe.Add(a, uint32(fk)+24)) = e
	am = 0
	dh = l4
	di = b
	dj = am
	dk = fk
	dl = am
	dm = am
	dn = am
	do = am
	dp = am
	dq = am
	dr = am
	ds = am
	dt = am
	du = am
	dv = am
	dw = c
	dx = e
	dy = d
	dz = g
	goto l
em:
	ic = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	id = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	mG = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < mG {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(id))) = mG + 1
eu:
	mH = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < mH {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(ic))) = mH + 1
ev:
	mI = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < mI {
		goto a8
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = mJ
	if mJ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
a8:
	fl = ic
	mK = 2
	mL = b + 112
	ie = id
	goto en
eo:
	mO = 0
	mP = m.Env.PyObject_IsTrue(m, aK)
	a = m.M
	if mO <= mP {
		mQ = mP
		goto ep
	}
	vE = 865
	vF = aK
	vG = mO
	goto aw
eq:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto ew
	}
	S = 867
	T = cq
	goto b
er:
	za = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[20])))
	zb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(zb)+72))
	if mU == 0 {
		goto ex
	}
	zc = m.T0[mU].(func(*base.Module, int32, int32) int32)(m, l0, mT)
	a = m.M
	ae = zc
ey:
	ig = 0
	mV = 866
	if ae == ig {
		kb = mV
		kc = aB
		kd = ig
		goto V
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ze = m.G27
	if ih != ze {
		goto ez
	}
	mW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if mW <= 1073741823 {
		goto eA
	}
	aL = ae
Z:
	mZ = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = zr
	zs = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = zs
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	zt = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	fm = Fn1036(m, b+112, 3, zt+76, m0<<25>>31+int32(uint32(m0)>>2)&7)
	a = m.M
	if fm == 0 {
		vy = aL
		vz = mV
		vA = aB
		vB = ig
		goto aY
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < m1 {
		goto a9
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = m2
	if m2 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a9:
	zu = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	zv = m.G21
	if zu == zv {
		goto eB
	}
	m7 = b + 108
	m8 = -2147483647
	il = 0
	fn = aB
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = il
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fm
	fo = Fn878(m, fn, m7, m8)
	a = m.M
	Fn836(m, il)
	a = m.M
	m9 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < m9 {
		goto ba
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = na
	if na != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
ba:
	nb = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < nb {
		goto bb
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = nc
	if nc != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
bb:
	hd = 866
	if fo == 0 {
		ke = hd
		goto Q
	}
	fp = 0
	Fn905(m, fo, fp, fp)
	a = m.M
	nd = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < nd {
		S = hd
		T = fp
		goto b
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = ne
	if ne != 0 {
		S = hd
		T = fp
		goto b
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
	S = hd
	T = fp
	goto b
ex:
	zd = m.Env.PyObject_GetAttr(m, l0, mT)
	a = m.M
	ae = zd
	goto ey
bc:
	if 1073741823 < ii {
		aL = hc
		goto Z
	}
	mY = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = mY
	if mY != 0 {
		aL = hc
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aL = hc
	goto Z
ez:
	zf = m.G28
	if ih != zf {
		goto eD
	}
	zg = m.G28
	zh = *(*int32)(unsafe.Add(a, uint32(zg)+44))
	zi = m.T0[zh].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	hb = zi
bd:
	if hb != 0 {
		goto eE
	}
	u6 = 866
	u7 = ae
	u8 = 0
	u9 = aB
	goto a1
eA:
	mX = mW + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = mX
	ii = mX
	hc = ae
	goto bc
eD:
	zj = m.G29
	if ih == zj {
		zk = m.G29
		zl = *(*int32)(unsafe.Add(a, uint32(zk)+44))
		zm = m.T0[zl].(func(*base.Module, int32) int32)(m, ae)
		a = m.M
		hb = zm
		goto bd
	}
	zn = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[23])))
	zp = m.Env.PyObject_Format(m, ae, zo)
	a = m.M
	hb = zp
	goto bd
eE:
	zq = *(*int32)(unsafe.Add(a, uint32(ae)))
	ii = zq
	hc = hb
	goto bc
eB:
	ij = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	m3 = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < m3 {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(ik))) = m3 + 1
eF:
	m4 = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < m4 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = m4 + 1
eG:
	m5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < m5 {
		goto be
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = m6
	if m6 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
be:
	m7 = b + 104
	m8 = 2
	il = ik
	fn = ij
	goto eC
ew:
	zw = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[4])))
	zx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(zx)+72))
	if ng == 0 {
		goto eH
	}
	zy = m.T0[ng].(func(*base.Module, int32, int32) int32)(m, l0, nf)
	a = m.M
	dU = zy
eI:
	nh = 868
	if dU == 0 {
		Z = nh
		aa = cq
		goto c
	}
	ni = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < ni {
		goto bf
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = nj
	if nj != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
bf:
	zA = m.G5
	if dU == zA {
		goto k
	}
	zB = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[4])))
	zC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(zC)+72))
	if nl == 0 {
		goto eJ
	}
	zD = m.T0[nl].(func(*base.Module, int32, int32) int32)(m, l0, nk)
	a = m.M
	bi = zD
eK:
	if bi == 0 {
		Z = nh
		aa = cq
		goto c
	}
	zF = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[5])))
	zG = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	nn = *(*int32)(unsafe.Add(a, uint32(zG)+72))
	if nn == 0 {
		goto eL
	}
	zH = m.T0[nn].(func(*base.Module, int32, int32) int32)(m, bi, nm)
	a = m.M
	aC = zH
eM:
	if aC != 0 {
		goto eN
	}
	uW = 868
	uX = bi
	goto a3
eH:
	zz = m.Env.PyObject_GetAttr(m, l0, nf)
	a = m.M
	dU = zz
	goto eI
q:
	by = 0
	bC = by
	bD = l4
	bE = b
	bF = by
	bG = i
	bH = hP
	bI = by
	bJ = by
	bK = by
	bL = by
	bM = by
	bN = by
	bO = by
	bP = f
	bQ = c
	bR = e
	bS = d
	bT = g
	cl = hQ
	bU = hR
	goto g
k:
	nA = 871
	zU = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[24])))
	bZ = Fn856(m, zV)
	a = m.M
	if bZ == 0 {
		Z = nA
		aa = cq
		goto c
	}
	zW = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	zX = m.G21
	if zW == zX {
		goto eO
	}
	fq = bZ
	nF = -2147483647
	nG = b + 116
	io = 0
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = io
	aM = Fn878(m, fq, nG, nF)
	a = m.M
	Fn836(m, io)
	a = m.M
	nH = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < nH {
		goto bg
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = nI
	if nI != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
bg:
	ip = 0
	if aM == ip {
		Z = nA
		aa = ip
		goto c
	}
	zY = m.G9
	if aM == zY {
		goto bh
	}
	zZ = m.G10
	if aM == zZ {
		goto bh
	}
	z0 = m.G5
	if aM != z0 {
		goto eQ
	}
bh:
	z1 = m.G9
	nL = base.B2i32(aM == z1)
eR:
	nM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nM {
		goto bi
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nN
	if nN != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bi:
	if nL == 0 {
		goto eS
	}
	nO = 872
	z2 = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[25])))
	b0 = Fn856(m, z3)
	a = m.M
	if b0 == 0 {
		Z = nO
		aa = ip
		goto c
	}
	z4 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	z5 = m.G21
	if z4 == z5 {
		goto eT
	}
	fr = b0
	nT = -2147483647
	nU = b + 116
	is = 0
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = is
	dV = Fn878(m, fr, nU, nT)
	a = m.M
	Fn836(m, is)
	a = m.M
	nV = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < nV {
		goto bj
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = nW
	if nW != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
bj:
	if dV == 0 {
		uI = nO
		goto bk
	}
	aD = Fn1060(m, dV)
	a = m.M
	if aD != 0 {
		goto eV
	}
	hP = 872
	hQ = dV
	hR = 0
	goto q
eJ:
	zE = m.Env.PyObject_GetAttr(m, l0, nk)
	a = m.M
	bi = zE
	goto eK
eL:
	zI = m.Env.PyObject_GetAttr(m, bi, nm)
	a = m.M
	aC = zI
	goto eM
eN:
	no = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < no {
		goto bl
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = np
	if np != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bl:
	zJ = m.G9
	if aC == zJ {
		goto bm
	}
	zK = m.G10
	if aC == zK {
		goto bm
	}
	zL = m.G5
	if aC != zL {
		goto eW
	}
bm:
	zM = m.G9
	ns = base.B2i32(aC == zM)
eX:
	nt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nt {
		goto bn
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = nu
	if nu != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bn:
	if ns == 0 {
		goto k
	}
	zN = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[26])))
	zO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nw = *(*int32)(unsafe.Add(a, uint32(zO)+72))
	if nw == 0 {
		goto eY
	}
	zP = m.T0[nw].(func(*base.Module, int32, int32) int32)(m, l0, nv)
	a = m.M
	cr = zP
eZ:
	if cr != 0 {
		goto e0
	}
	Z = 869
	aa = 0
	goto c
eW:
	nq = 0
	nr = m.Env.PyObject_IsTrue(m, aC)
	a = m.M
	if nq <= nr {
		ns = nr
		goto eX
	}
	jP = 868
	jQ = nq
	jR = f
	jS = aC
	goto Y
eY:
	zQ = m.Env.PyObject_GetAttr(m, l0, nv)
	a = m.M
	cr = zQ
	goto eZ
e0:
	nx = 0
	zR = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[5])))
	zT = m.Env.PyObject_SetItem(m, f, zS, cr)
	a = m.M
	if !(nx <= zT) {
		hP = 869
		hQ = cr
		hR = nx
		goto q
	}
	ny = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ny {
		goto k
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = nz
	if nz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto k
eO:
	im = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	in = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	nB = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < nB {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(in))) = nB + 1
e1:
	nC = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < nC {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = nC + 1
e2:
	nD = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < nD {
		goto bo
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = nE
	if nE != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bo:
	fq = im
	nF = 2
	nG = b + 112
	io = in
	goto eP
eQ:
	nJ = 0
	nK = m.Env.PyObject_IsTrue(m, aM)
	a = m.M
	if nJ <= nK {
		nL = nK
		goto eR
	}
	jP = 871
	jQ = nJ
	jR = f
	jS = aM
	goto Y
bk:
	Z = uI
	aa = 0
	goto c
bp:
	Fn836(m, uF)
	a = m.M
	eb = 0
	vH = 874
	vI = eb
	vJ = uG
	vK = uH
	vL = eb
	vM = eb
	vN = eb
	vO = eb
	vP = eb
	vQ = dW
	vR = l
	vS = f
	vT = b1
	goto av
bq:
	uF = b2
	uG = l
	uH = uE
	goto bp
br:
	ck = 0
	bC = ck
	bD = l4
	bE = b
	bF = ck
	bG = i
	bH = uC
	bI = ck
	bJ = ck
	bK = ck
	bL = ck
	bM = ck
	bN = ck
	bO = l
	bP = f
	bQ = c
	bR = e
	bS = d
	bT = g
	cl = uD
	bU = 0
	goto g
bs:
	j4 = 876
	j5 = bj
	j6 = l
	j7 = f
	j8 = c
	j9 = 0
	goto W
bt:
	bx = 0
	u = l4
	v = b
	w = bx
	x = i
	y = uA
	z = uB
	A = bx
	B = bx
	C = bx
	D = bx
	E = bx
	F = bx
	G = bx
	H = bx
	I = l
	J = f
	K = cc
	L = e
	N = d
	O = g
	goto a
bu:
	uA = 887
	uB = 0
	goto bt
e:
	Cm = m.G9
	if h == Cm {
		goto bv
	}
	Cn = m.G10
	if h == Cn {
		goto bv
	}
	Co = m.G5
	if h != Co {
		goto e3
	}
bv:
	Cp = m.G9
	so = base.B2i32(h == Cp)
e4:
	if so == 0 {
		goto e5
	}
	fJ = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if fJ != 0 {
		goto e6
	}
	jk = 0
	ar = 920
	as = jk
	at = jk
	au = jk
	av = t
d:
	up = 0
	u = k
	v = b
	w = up
	x = i
	y = ar
	z = as
	A = at
	B = au
	C = up
	D = n
	E = o
	F = p
	G = s
	H = q
	I = r
	J = h
	K = av
	L = e
	N = d
	O = g
	goto a
r:
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
	k = hu
	n = hw
	o = hx
	p = hy
	s = hz
	q = hA
	r = hB
	h = hC
	t = hD
	goto e
aa:
	Cb = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[9])))
	Cc = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	r3 = *(*int32)(unsafe.Add(a, uint32(Cc)+72))
	if r3 == 0 {
		goto e7
	}
	Cd = m.T0[r3].(func(*base.Module, int32, int32) int32)(m, bv, r2)
	a = m.M
	cc = Cd
e8:
	if cc != 0 {
		goto e9
	}
	uC = 885
	uD = bv
	goto br
eS:
	Ar = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[13])))
	bl = Fn856(m, As)
	a = m.M
	if bl != 0 {
		goto fa
	}
	Z = 888
	aa = 0
	goto c
eT:
	iq = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	nP = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < nP {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(ir))) = nP + 1
fb:
	nQ = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < nQ {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(iq))) = nQ + 1
fc:
	nR = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < nR {
		goto bw
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = nS
	if nS != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bw:
	fr = iq
	nT = 2
	nU = b + 112
	is = ir
	goto eU
eV:
	nX = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < nX {
		goto bx
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = nY
	if nY != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bx:
	z6 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	z7 = m.G31
	if z6 != z7 {
		goto fd
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if nZ <= 1073741823 {
		goto fe
	}
	l = aD
ab:
	dW = 0
	b1 = m.Env.PySet_New(m, dW)
	a = m.M
	if b1 == dW {
		uF = dW
		uG = dW
		uH = dW
		goto bp
	}
	iu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iu {
		n4 = iu
		goto ff
	}
	n3 = iu + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n3
	n4 = n3
ff:
	z9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= z9 {
		goto fg
	}
	oe = 0
	iw = n4
fh:
	if 1073741823 < iw {
		goto by
	}
	of = iw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = of
	if of != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
by:
	Fn836(m, oe)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if og != -1 {
		goto fi
	}
	uC = 874
	uD = b1
	goto br
bz:
	if 1073741823 < it {
		l = he
		goto ab
	}
	n2 = it + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = n2
	if n2 != 0 {
		l = he
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	l = he
	goto ab
fd:
	n1 = m.Env.PySequence_Tuple(m, aD)
	a = m.M
	if n1 != 0 {
		goto fj
	}
	uW = 872
	uX = aD
	goto a3
fe:
	n0 = nZ + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = n0
	it = n0
	he = aD
	goto bz
fj:
	z8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	it = z8
	he = n1
	goto bz
fg:
	n5 = 0
	n6 = n5
	n7 = n5
	iv = l + 16
fk:
	b2 = *(*int32)(unsafe.Add(a, uint32(iv)))
	n8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < n8 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = n8 + 1
fl:
	Fn836(m, n6)
	a = m.M
	Aa = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[9])))
	Ab = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	oa = *(*int32)(unsafe.Add(a, uint32(Ab)+72))
	if oa == 0 {
		goto fm
	}
	Ac = m.T0[oa].(func(*base.Module, int32, int32) int32)(m, b2, n9)
	a = m.M
	cs = Ac
fn:
	if cs != 0 {
		goto fo
	}
	uE = 0
	goto bq
fp:
	Ag = *(*int32)(unsafe.Add(a, uint32(l)))
	oe = b2
	iw = Ag
	goto fh
fm:
	Ad = m.Env.PyObject_GetAttr(m, b2, n9)
	a = m.M
	cs = Ad
	goto fn
fo:
	Ae = m.Env.PySet_Add(m, b1, cs)
	a = m.M
	if Ae != 0 {
		uE = cs
		goto bq
	}
	ob = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ob {
		goto bA
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = oc
	if oc != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bA:
	od = n7 + 1
	Af = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if od < Af {
		n6 = b2
		n7 = od
		iv = iv + 4
		goto fk
	}
	goto fp
fi:
	oh = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < oh {
		goto bB
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = oi
	if oi != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bB:
	if og < 2 {
		goto fq
	}
	Ah = m.G1
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[27])))
	bj = Fn856(m, Ai)
	a = m.M
	if bj != 0 {
		goto fr
	}
	oL = 875
	oM = 0
fs:
	bk = 0
	u = l4
	v = b
	w = bk
	x = i
	y = oL
	z = oM
	A = bk
	B = bk
	C = bk
	D = bk
	E = bk
	F = bk
	G = bk
	H = bk
	I = l
	J = f
	K = c
	L = e
	N = d
	O = g
	goto a
fq:
	Aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if Aq == 0 {
		goto ft
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l)+16))
	oI = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < oI {
		bv = hg
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(hg))) = oI + 1
	bv = hg
	goto aa
fr:
	Aj = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[28])))
	b3 = Fn856(m, Ak)
	a = m.M
	if b3 == 0 {
		goto bs
	}
	Al = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	Am = m.G21
	if Al == Am {
		goto fu
	}
	on = b + 116
	iz = 0
	fs = b3
	oo = -2147483646
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iz
	dX = Fn878(m, fs, on, oo)
	a = m.M
	Fn836(m, iz)
	a = m.M
	op = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < op {
		goto bC
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = oq
	if oq != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
bC:
	if dX == 0 {
		goto bs
	}
	An = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	Ao = m.G21
	if An == Ao {
		goto fw
	}
	ov = b + 112 | 4
	hf = 0
	dY = bj
	ow = -2147483647
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hf
	Ap = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[29])))
	if ct == 0 {
		oF = dX
		oG = hf
		oH = dY
		goto fy
	}
	ox = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ox {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = ox + 1
fz:
	oy = m.Env.PyObject_Vectorcall(m, dY, ov, ow, ct)
	a = m.M
	Fn836(m, hf)
	a = m.M
	oz = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < oz {
		goto bD
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = oA
	if oA != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
bD:
	oB = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < oB {
		goto bE
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = oC
	if oC != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bE:
	oD = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < oD {
		goto bF
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = oE
	if oE != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bF:
	if oy != 0 {
		goto fA
	}
	iC = 0
	oF = iC
	oG = iC
	oH = iC
fy:
	b4 = 0
	cH = l4
	cI = oF
	cJ = 875
	cK = oG
	cL = oH
	cM = b4
	cN = b4
	cO = b4
	cP = b4
	cQ = b4
	cR = b4
	cS = l
	cT = f
	cU = c
	cV = b4
	cW = b4
	goto h
fu:
	ix = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	oj = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < oj {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(iy))) = oj + 1
fB:
	ok = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < ok {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = ok + 1
fC:
	ol = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ol {
		goto bG
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = om
	if om != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bG:
	on = b + 112
	iz = iy
	fs = ix
	oo = 3
	goto fv
fw:
	iA = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	or = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < or {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(iB))) = or + 1
fD:
	os = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < os {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(iA))) = os + 1
fE:
	ot = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ot {
		goto bH
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ou
	if ou != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bH:
	ov = b + 112
	hf = iB
	dY = iA
	ow = 2
	goto fx
fA:
	aN = 0
	gP = l4
	gQ = b
	gR = aN
	gS = oy
	gT = aN
	gU = aN
	gV = aN
	gW = aN
	gX = aN
	gY = aN
	gZ = aN
	g0 = aN
	g1 = aN
	g2 = l
	g3 = f
	g4 = c
	g5 = e
	g6 = d
	g7 = g
	goto u
ft:
	oJ = 0
	oK = Fn1007(m, l, oJ)
	a = m.M
	if oK != 0 {
		bv = oK
		goto aa
	}
	oL = 885
	oM = oJ
	goto fs
fa:
	At = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[30])))
	ft = Fn856(m, Au)
	a = m.M
	if ft == 0 {
		hP = 888
		hQ = bl
		hR = 0
		goto q
	}
	Av = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	Aw = m.G21
	if Av == Aw {
		goto fF
	}
	oR = -2147483646
	iF = 0
	oS = b + 116
	fu = bl
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iF
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ft
	aO = Fn878(m, fu, oS, oR)
	a = m.M
	Fn836(m, iF)
	a = m.M
	oT = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < oT {
		goto bI
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = oU
	if oU != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
bI:
	oV = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < oV {
		goto bJ
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = oW
	if oW != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
bJ:
	hh = 0
	if aO != 0 {
		goto fH
	}
	Z = 888
	aa = hh
	goto c
fF:
	iD = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	oN = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < oN {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(iE))) = oN + 1
fI:
	oO = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < oO {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(iD))) = oO + 1
fJ:
	oP = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oP {
		goto bK
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = oQ
	if oQ != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bK:
	oR = 3
	iF = iE
	oS = b + 112
	fu = iD
	goto fG
fH:
	Ax = m.G9
	if aO == Ax {
		goto bL
	}
	Ay = m.G10
	if aO == Ay {
		goto bL
	}
	Az = m.G5
	if aO != Az {
		goto fK
	}
bL:
	AA = m.G9
	oZ = base.B2i32(aO == AA)
fL:
	o0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < o0 {
		goto bM
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = o1
	if o1 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bM:
	if oZ == 0 {
		goto fM
	}
	V = Fn858(m, l2, c)
	a = m.M
	if V != 0 {
		goto fN
	}
	Z = 889
	aa = hh
	goto c
bN:
	bu = 0
	cX = l4
	cY = b
	cZ = i
	c0 = rZ
	c1 = bu
	c2 = r0
	c3 = bu
	c4 = bu
	c5 = bu
	c6 = bu
	c7 = bu
	c8 = bu
	c9 = bu
	da = f
	db = c
	dc = e
	dd = d
	de = g
	df = r1
	dg = bu
	goto i
fK:
	oX = 0
	oY = m.Env.PyObject_IsTrue(m, aO)
	a = m.M
	if oX <= oY {
		oZ = oY
		goto fL
	}
	rZ = 888
	r0 = aO
	r1 = oX
	goto bN
bO:
	bt = 0
	u = l4
	v = b
	w = bt
	x = i
	y = 890
	z = rY
	A = bt
	B = bt
	C = bt
	D = bt
	E = bt
	F = bt
	G = bt
	H = V
	I = bt
	J = f
	K = c
	L = e
	N = d
	O = g
	goto a
bP:
	rU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rU {
		goto bQ
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = rV
	if rV != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bQ:
	B7 = Fn1018(m)
	a = m.M
	if B7 != 0 {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = rT
	rW = m.G1
	if cu != 0 {
		goto fP
	}
	rX = 21920
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = rW + rX
	B8 = m.G22
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)))
	Ca = m.Env.PyErr_Format(m, B9, rW+45284, b+96)
	a = m.M
fO:
	bs = 0
	cH = l4
	cI = cu
	cJ = 890
	cK = bs
	cL = bs
	cM = bs
	cN = bs
	cO = bs
	cP = bs
	cQ = bs
	cR = V
	cS = bs
	cT = f
	cU = c
	cV = 0
	cW = bs
	goto h
bR:
	br = 0
	bC = br
	bD = ao
	bE = b
	bF = br
	bG = i
	bH = 891
	bI = br
	bJ = br
	bK = br
	bL = br
	bM = br
	bN = V
	bO = br
	bP = W
	bQ = c
	bR = e
	bS = d
	bT = g
	cl = W
	bU = br
	goto g
bS:
	bq = 0
	u = ao
	v = b
	w = bq
	x = i
	y = rS
	z = pM
	A = bq
	B = bq
	C = bq
	D = bq
	E = bq
	F = bq
	G = bq
	H = V
	I = bq
	J = W
	K = c
	L = e
	N = d
	O = g
	goto a
fM:
	p7 = 893
	A4 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[31])))
	b9 = Fn856(m, A5)
	a = m.M
	if b9 == 0 {
		Z = p7
		aa = hh
		goto c
	}
	A6 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	A7 = m.G21
	if A6 == A7 {
		goto fR
	}
	fD = b9
	qc = -2147483647
	iV = 0
	qd = b + 116
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iV
	aP = Fn878(m, fD, qd, qc)
	a = m.M
	Fn836(m, iV)
	a = m.M
	qe = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < qe {
		goto bT
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = qf
	if qf != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
bT:
	iW = 0
	if aP == iW {
		Z = p7
		aa = iW
		goto c
	}
	A8 = m.G9
	if aP == A8 {
		goto bU
	}
	A9 = m.G10
	if aP == A9 {
		goto bU
	}
	Ba = m.G5
	if aP != Ba {
		goto fT
	}
bU:
	Bb = m.G9
	qi = base.B2i32(aP == Bb)
fU:
	qj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < qj {
		goto bV
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = qk
	if qk != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bV:
	if qi == 0 {
		goto fV
	}
	Bc = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[32])))
	bn = Fn856(m, Bd)
	a = m.M
	if bn != 0 {
		goto fW
	}
	Z = 894
	aa = iW
	goto c
fN:
	AB = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[33])))
	b5 = Fn856(m, AC)
	a = m.M
	if b5 == 0 {
		rY = hh
		goto bO
	}
	AD = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	AE = m.G21
	if AD == AE {
		goto fX
	}
	fv = b5
	o6 = -2147483646
	iI = 0
	o7 = b + 116
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iI
	P = Fn878(m, fv, o7, o6)
	a = m.M
	Fn836(m, iI)
	a = m.M
	o8 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < o8 {
		goto bW
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = o9
	if o9 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
bW:
	if P != 0 {
		goto fZ
	}
	rY = 0
	goto bO
fX:
	iG = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	o2 = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < o2 {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(iH))) = o2 + 1
f0:
	o3 = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < o3 {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(iG))) = o3 + 1
f1:
	o4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < o4 {
		goto bX
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = o5
	if o5 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bX:
	fv = iG
	o6 = 3
	iI = iH
	o7 = b + 112
	goto fY
fZ:
	pa = *(*int32)(unsafe.Add(a, uint32(P)+4))
	AF = m.G31
	if pa == AF {
		goto f2
	}
	AG = m.G32
	if pa != AG {
		goto f3
	}
	pb = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if pb != 2 {
		fw = pb
		goto bY
	}
	pc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(pc)))
	pd = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < pd {
		pe = pc
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(hi))) = pd + 1
	AH = *(*int32)(unsafe.Add(a, uint32(P)+12))
	pe = AH
f4:
	iJ = *(*int32)(unsafe.Add(a, uint32(pe)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if pf <= 1073741823 {
		pm = pf
		pn = hi
		iM = iJ
		goto bZ
	}
	fx = hi
	fy = iJ
b0:
	po = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < po {
		W = fx
		ao = fy
		goto s
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = pp
	if pp == 0 {
		pw = P
		px = fx
		py = fy
		goto b1
	}
	W = fx
	ao = fy
s:
	pz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < pz {
		goto b2
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = pA
	if pA != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b2:
	pB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < pB {
		goto b3
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = pC
	if pC != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
b3:
	pD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < pD {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = pD + 1
f5:
	AS = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[34])))
	b7 = Fn856(m, AT)
	a = m.M
	if b7 == 0 {
		goto bR
	}
	AU = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	AV = m.G21
	if AU == AV {
		goto f6
	}
	pI = b + 112 | 4
	fA = b7
	pJ = -2147483644
	iQ = 0
f7:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iQ
	fB = Fn878(m, fA, pI, pJ)
	a = m.M
	Fn836(m, iQ)
	a = m.M
	pK = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < pK {
		goto b4
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = pL
	if pL != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
b4:
	if fB == 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	AW = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fB
	pM = 0
	hk = m.Env.PyObject_VectorcallMethod(m, AX, b+112, int32(-2147483646), pM)
	a = m.M
	Fn836(m, W)
	a = m.M
	pN = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < pN {
		goto b5
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = pO
	if pO != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
b5:
	if hk != 0 {
		goto f8
	}
	rS = 891
	goto bS
b1:
	m.Env.X_Py_Dealloc(m, pw)
	a = m.M
	W = px
	ao = py
	goto s
f9:
	pr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < pr {
		goto b6
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ps
	if ps != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b6:
	AP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(AP)+112))
	cu = m.T0[iN].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	if cu != 0 {
		goto ga
	}
	rT = 0
	goto bP
b7:
	pq = 0
	f4 = l4
	f5 = 890
	f6 = P
	f7 = V
	f8 = pq
	f9 = f
	ga = c
	gb = pq
	goto j
f3:
	an = m.Env.PyObject_GetIter(m, P)
	a = m.M
	if an != 0 {
		goto f9
	}
	goto b7
bZ:
	*(*int32)(unsafe.Add(a, uint32(iM))) = pm + 1
	fx = pn
	fy = iM
	goto b0
gb:
	hj = *(*int32)(unsafe.Add(a, uint32(P)+16))
	pk = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < pk {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(hj))) = pk + 1
gc:
	iL = *(*int32)(unsafe.Add(a, uint32(P)+20))
	pl = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741824 <= pl {
		fx = hj
		fy = iL
		goto b0
	}
	pm = pl
	pn = hj
	iM = iL
	goto bZ
bY:
	if fw < 3 {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	AI = m.G1
	AJ = m.G22
	AK = *(*int32)(unsafe.Add(a, uint32(AJ)))
	AL = m.Env.PyErr_Format(m, AK, AI+104371, b+64)
	a = m.M
	goto b7
f2:
	pg = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if pg == 2 {
		goto gb
	}
	fw = pg
	goto bY
gd:
	iK = 0
	ph = 890
	if !(iK <= fw) {
		f4 = l4
		f5 = ph
		f6 = P
		f7 = V
		f8 = 0
		f9 = f
		ga = c
		gb = iK
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fw
	pi = m.G1
	if fw == 1 {
		goto ge
	}
	pj = 21920
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pi + pj
	AM = m.G22
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	AO = m.Env.PyErr_Format(m, AN, pi+45284, b+80)
	a = m.M
	f4 = l4
	f5 = ph
	f6 = P
	f7 = V
	f8 = 0
	f9 = f
	ga = c
	gb = iK
	goto j
ge:
	pj = 104833
	goto gf
ga:
	fz = m.T0[iN].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	if fz == 0 {
		rT = 1
		goto bP
	}
	pt = 0
	AQ = m.T0[iN].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	AR = Fn1016(m, AQ, 2)
	a = m.M
	if !(pt <= AR) {
		b6 = 0
		aV = l4
		aW = cu
		aX = 890
		aY = b6
		aZ = b6
		a0 = b6
		a1 = b6
		a2 = b6
		a3 = b6
		a4 = b6
		a5 = b6
		a6 = V
		a7 = pt
		a8 = f
		a9 = c
		ba = e
		bb = d
		bc = fz
		bd = an
		goto f
	}
	pu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < pu {
		W = cu
		ao = fz
		goto s
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = pv
	if pv != 0 {
		W = cu
		ao = fz
		goto s
	}
	pw = an
	px = cu
	py = fz
	goto b1
f6:
	iO = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	pE = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < pE {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(iP))) = pE + 1
gg:
	pF = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < pF {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(iO))) = pF + 1
gh:
	pG = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < pG {
		goto b8
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = pH
	if pH != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
b8:
	pI = b + 112
	fA = iO
	pJ = 5
	iQ = iP
	goto f7
f8:
	pP = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < pP {
		goto b9
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = pQ
	if pQ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
b9:
	AY = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[36])))
	b8 = Fn856(m, AZ)
	a = m.M
	if b8 == 0 {
		rS = 892
		goto bS
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	A1 = m.G21
	if A0 == A1 {
		goto gi
	}
	hl = 0
	pV = -2147483647
	pW = b + 116
	dZ = b8
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hl
	A2 = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[37])))
	if cv == 0 {
		p3 = hl
		p4 = dZ
		goto gk
	}
	pX = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < pX {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = pX + 1
gl:
	d0 = m.Env.PyObject_Vectorcall(m, dZ, pW, pV, cv)
	a = m.M
	Fn836(m, hl)
	a = m.M
	pY = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < pY {
		goto ca
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = pZ
	if pZ != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ca:
	p0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < p0 {
		goto cb
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = p1
	if p1 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
cb:
	p2 = 0
	if d0 != 0 {
		goto gm
	}
	p3 = 0
	p4 = p2
gk:
	bm = 0
	cH = ao
	cI = p3
	cJ = 892
	cK = bm
	cL = bm
	cM = bm
	cN = bm
	cO = bm
	cP = bm
	cQ = bm
	cR = V
	cS = bm
	cT = W
	cU = c
	cV = p4
	cW = bm
	goto h
gi:
	iR = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	iS = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	pR = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < pR {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(iS))) = pR + 1
gn:
	pS = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < pS {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(iR))) = pS + 1
gp:
	pT = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < pT {
		goto cc
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = pU
	if pU != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cc:
	hl = iS
	pV = 2
	pW = b + 112
	dZ = iR
	goto gj
gm:
	A3 = m.Env.PyDict_SetItem(m, d, V, d0)
	a = m.M
	if !(0 <= A3) {
		f4 = ao
		f5 = 892
		f6 = d0
		f7 = V
		f8 = 0
		f9 = W
		ga = c
		gb = p2
		goto j
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if !(p5 <= 1073741823) {
		fC = 0
		k = ao
		n = fC
		o = fC
		p = fC
		s = fC
		q = V
		r = fC
		h = W
		t = c
		goto e
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = p6
	aE = 0
	if p6 == aE {
		hu = ao
		hv = d0
		hw = aE
		hx = aE
		hy = aE
		hz = aE
		hA = V
		hB = aE
		hC = W
		hD = c
		goto r
	}
	k = ao
	n = aE
	o = aE
	p = aE
	s = aE
	q = V
	r = aE
	h = W
	t = c
	goto e
fR:
	iT = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	iU = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	p8 = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < p8 {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(iU))) = p8 + 1
gq:
	p9 = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < p9 {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(iT))) = p9 + 1
gr:
	qa = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < qa {
		goto cd
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = qb
	if qb != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cd:
	fD = iT
	qc = 2
	iV = iU
	qd = b + 112
	goto fS
fT:
	qg = 0
	qh = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	if qg <= qh {
		qi = qh
		goto fU
	}
	rZ = 893
	r0 = aP
	r1 = qg
	goto bN
ce:
	cC = 0
	aV = l4
	aW = ag
	aX = 908
	aY = cC
	aZ = cC
	a0 = f
	a1 = cC
	a2 = cC
	a3 = ac
	a4 = ap
	a5 = X
	a6 = cC
	a7 = cC
	a8 = f
	a9 = c
	ba = e
	bb = d
	bc = i6
	bd = cC
	goto f
cf:
	d5 = 0
	aV = l4
	aW = ag
	aX = q3
	aY = d5
	aZ = d5
	a0 = f
	a1 = d5
	a2 = d5
	a3 = ac
	a4 = ap
	a5 = X
	a6 = d5
	a7 = d5
	a8 = f
	a9 = c
	ba = e
	bb = d
	bc = rQ
	bd = rR
	goto f
cg:
	cB = 0
	aV = l4
	aW = ag
	aX = 909
	aY = cB
	aZ = cB
	a0 = f
	a1 = cB
	a2 = cB
	a3 = ac
	a4 = ap
	a5 = X
	a6 = cB
	a7 = cB
	a8 = f
	a9 = c
	ba = e
	bb = d
	bc = 0
	bd = cB
	goto f
ch:
	rP = 0
	k = l4
	n = rL
	o = rM
	p = rN
	s = rO
	q = rP
	r = rP
	h = f
	t = c
	goto e
fV:
	Q = 0
	BQ = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[38])))
	BS = m.Env.PyObject_HasAttrWithError(m, c, BR)
	a = m.M
	switch BS + 1 {
	case 0:
		u = l4
		v = b
		w = Q
		x = i
		y = 912
		z = Q
		A = Q
		B = Q
		C = Q
		D = Q
		E = Q
		F = Q
		G = Q
		H = Q
		I = Q
		J = f
		K = c
		L = e
		N = d
		O = g
		goto a
	case 1:
		goto gs
	default:
		k = l4
		n = Q
		o = Q
		p = Q
		s = Q
		q = Q
		r = Q
		h = f
		t = c
		goto e
	}
fW:
	Be = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[38])))
	Bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qm = *(*int32)(unsafe.Add(a, uint32(Bf)+72))
	if qm == 0 {
		goto gt
	}
	Bg = m.T0[qm].(func(*base.Module, int32, int32) int32)(m, c, ql)
	a = m.M
	cw = Bg
gu:
	if cw != 0 {
		goto gv
	}
	hP = 895
	hQ = bn
	hR = 0
	goto q
gt:
	Bh = m.Env.PyObject_GetAttr(m, c, ql)
	a = m.M
	cw = Bh
	goto gu
gv:
	Bi = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	Bj = m.G21
	if Bi == Bj {
		goto gw
	}
	hm = 0
	qr = b + 112 | 4
	qs = -2147483647
	d1 = bn
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hm
	Bk = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[39])))
	if cx == 0 {
		qA = cw
		qB = hm
		qC = d1
		goto gy
	}
	qt = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < qt {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = qt + 1
gz:
	d2 = m.Env.PyObject_Vectorcall(m, d1, qr, qs, cx)
	a = m.M
	Fn836(m, hm)
	a = m.M
	qu = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < qu {
		goto ci
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = qv
	if qv != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ci:
	qw = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < qw {
		goto cj
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = qx
	if qx != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cj:
	qy = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < qy {
		goto ck
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = qz
	if qz != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
ck:
	if d2 != 0 {
		goto gA
	}
	iZ = 0
	qA = iZ
	qB = iZ
	qC = iZ
gy:
	bo = 0
	cH = l4
	cI = qA
	cJ = 894
	cK = qB
	cL = bo
	cM = bo
	cN = bo
	cO = bo
	cP = bo
	cQ = bo
	cR = bo
	cS = bo
	cT = f
	cU = c
	cV = qC
	cW = bo
	goto h
gw:
	iX = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	qn = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < qn {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(iY))) = qn + 1
gB:
	qo = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < qo {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(iX))) = qo + 1
gC:
	qp = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < qp {
		goto cl
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = qq
	if qq != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cl:
	hm = iY
	qr = b + 112
	qs = 2
	d1 = iX
	goto gx
gA:
	aF = m.Env.PyObject_GetIter(m, d2)
	a = m.M
	if aF == 0 {
		u6 = 894
		u7 = d2
		u8 = f
		u9 = 0
		goto a1
	}
	qD = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < qD {
		goto cm
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = qE
	if qE != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
cm:
	Bl = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)+112))
	X = m.T0[Bm].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	if X == 0 {
		goto gD
	}
	ap = m.Env.PySequence_List(m, aF)
	a = m.M
	if ap == 0 {
		bp = 0
		bC = bp
		bD = l4
		bE = b
		bF = bp
		bG = i
		bH = 894
		bI = bp
		bJ = bp
		bK = bp
		bL = bp
		bM = bp
		bN = bp
		bO = bp
		bP = f
		bQ = c
		bR = e
		bS = d
		bT = g
		cl = X
		bU = aF
		goto g
	}
	qK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < qK {
		goto cn
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = qL
	if qL != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cn:
	qM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Br = m.G11
	Bs = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[40])))
	if qM == Br {
		goto gE
	}
	Bt = m.G33
	if qM != Bt {
		goto gF
	}
gE:
	Bu = Fn857(m, X, qN)
	a = m.M
	aG = Bu
gG:
	if aG != 0 {
		goto gH
	}
	hn = 0
	qT = hn
	qU = hn
	qV = hn
	qW = hn
gI:
	i3 = 0
	jU = qT
	jV = 903
	jW = qU
	jX = qV
	jY = qW
	jZ = i3
	j0 = i3
	j1 = i3
	j2 = ap
	j3 = X
	goto X
gD:
	qF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < qF {
		goto co
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = qG
	if qG != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
co:
	qH = 894
	Bn = Fn1018(m)
	a = m.M
	if Bn != 0 {
		uI = qH
		goto bk
	}
	qI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qI
	qJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qJ + 21920
	Bo = m.G22
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)))
	Bq = m.Env.PyErr_Format(m, Bp, qJ+45284, b+48)
	a = m.M
	Z = qH
	aa = qI
	goto c
gF:
	Bv = m.Env.PyObject_GetItem(m, X, qN)
	a = m.M
	aG = Bv
	goto gG
gJ:
	By = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	Bz = m.G32
	if By != Bz {
		goto cp
	}
	BA = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, aq)
	a = m.M
	if BA == 0 {
		goto cp
	}
	qX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if qX <= 1073741823 {
		goto gK
	}
	ac = aq
ac:
	q1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q1 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q1 + 1
gL:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag != 0 {
		goto gM
	}
	cy = 0
	ev = l4
	ew = b
	ex = i
	ey = 906
	ez = cy
	eA = f
	eB = cy
	eC = cy
	eD = ac
	eE = ap
	eF = X
	eG = cy
	eH = cy
	eI = f
	eJ = c
	eK = e
	eL = d
	eM = g
	eN = cy
	eO = cy
	goto M
gH:
	qO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < qO {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = qO + 1
gN:
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i0
	Bw = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	aq = m.Env.PyObject_VectorcallMethod(m, Bx, b+112, int32(-2147483647), i0)
	a = m.M
	qP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < qP {
		goto ad
	}
	i1 = qP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = i1
	if i1 != 0 {
		qR = i1
		goto gO
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	qQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < qQ {
		goto ad
	}
	qR = qQ
gO:
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = qS
	if qS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ad:
	if aq != 0 {
		goto gJ
	}
	i2 = 0
	qT = i0
	qU = i2
	qV = i2
	qW = i2
	goto gI
cq:
	if 1073741823 < i5 {
		ac = ho
		goto ac
	}
	q0 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = q0
	if q0 != 0 {
		ac = ho
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ac = ho
	goto ac
cp:
	qZ = m.Env.PySequence_List(m, aq)
	a = m.M
	if qZ != 0 {
		goto gP
	}
	i4 = 0
	vb = l4
	vc = 903
	vd = aq
	ve = ap
	vf = X
	vg = i4
	vh = i4
	vi = f
	vj = c
	vk = i4
	goto a0
gK:
	qY = qX + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = qY
	i5 = qY
	ho = aq
	goto cq
gP:
	BB = *(*int32)(unsafe.Add(a, uint32(aq)))
	i5 = BB
	ho = qZ
	goto cq
gM:
	q2 = 0
	q3 = 906
	q4 = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[18])))
	BD = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[42])))
	BE = m.Env.PyDict_SetItem(m, ag, BC, BD)
	a = m.M
	if BE < q2 {
		q5 = q2
		goto gQ
	}
	i6 = 0
	BF = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[43])))
	BH = m.Env.PyDict_SetItem(m, ag, BG, ac)
	a = m.M
	if i6 <= BH {
		goto gR
	}
	q5 = i6
gQ:
	cz = 0
	aV = l4
	aW = ag
	aX = q3
	aY = cz
	aZ = cz
	a0 = f
	a1 = cz
	a2 = cz
	a3 = ac
	a4 = ap
	a5 = X
	a6 = cz
	a7 = cz
	a8 = f
	a9 = c
	ba = e
	bb = d
	bc = q5
	bd = cz
	goto f
gR:
	q6 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if q6 == -1 {
		goto ce
	}
	d3 = m.Env.PyLong_FromSsize_t(m, q6)
	a = m.M
	if d3 == 0 {
		goto ce
	}
	q7 = 0
	BI = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[44])))
	BK = m.Env.PyDict_SetItem(m, ag, BJ, d3)
	a = m.M
	if BK < q7 {
		rQ = q7
		rR = d3
		goto cf
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < q8 {
		goto cr
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = q9
	if q9 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
cr:
	ra = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if ra == -1 {
		goto cg
	}
	d4 = m.Env.PyLong_FromSsize_t(m, ra)
	a = m.M
	if d4 == 0 {
		goto cg
	}
	rb = 0
	BL = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[45])))
	BN = m.Env.PyDict_SetItem(m, ag, BM, d4)
	a = m.M
	if BN < rb {
		rQ = rb
		rR = d4
		goto cf
	}
	rc = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < rc {
		goto cs
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = rd
	if rd != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	BO = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	re = 0
	hp = m.Env.PyObject_VectorcallMethod(m, BP, b+112, int32(-2147483646), re)
	a = m.M
	Fn836(m, f)
	a = m.M
	rf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < rf {
		goto ct
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = rg
	if rg != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ct:
	if hp == 0 {
		fE = 0
		jU = fE
		jV = 904
		jW = re
		jX = fE
		jY = fE
		jZ = fE
		j0 = fE
		j1 = ac
		j2 = ap
		j3 = X
		goto X
	}
	rh = *(*int32)(unsafe.Add(a, uint32(hp)))
	if !(rh <= 1073741823) {
		rL = 0
		rM = ac
		rN = ap
		rO = X
		goto ch
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = ri
	cA = 0
	if ri == cA {
		hu = l4
		hv = hp
		hw = cA
		hx = ac
		hy = ap
		hz = X
		hA = cA
		hB = cA
		hC = f
		hD = c
		goto r
	}
	k = l4
	n = cA
	o = ac
	p = ap
	s = X
	q = cA
	r = cA
	h = f
	t = c
	goto e
gs:
	rj = 913
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[46])))
	ca = Fn856(m, BU)
	a = m.M
	if ca == 0 {
		je = rj
		jf = Q
		goto ae
	}
	BV = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	BW = m.G21
	if BV == BW {
		goto gS
	}
	fF = ca
	ro = -2147483646
	i9 = 0
	rp = b + 116
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i9
	hq = Fn878(m, fF, rp, ro)
	a = m.M
	Fn836(m, i9)
	a = m.M
	rq = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < rq {
		goto cu
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = rr
	if rr != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
cu:
	ja = 0
	if hq == ja {
		Z = rj
		aa = ja
		goto c
	}
	rs = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < rs {
		goto cv
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = rt
	if rt != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
cv:
	BX = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[47])))
	ah = Fn1025(m, c, BY)
	a = m.M
	if ah != 0 {
		goto gU
	}
	Z = 915
	aa = ja
	goto c
cw:
	jg = 0
	rL = ah
	rM = jg
	rN = jg
	rO = jg
	goto ch
cx:
	hs = 0
	uY = hs
	uZ = rI
	u0 = rJ
	u1 = hs
	u2 = hs
	u3 = hs
	u4 = rK
	goto a2
ae:
	rI = je
	rJ = 0
	rK = jf
	goto cx
gS:
	i7 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	rk = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < rk {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = rk + 1
gV:
	rl = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < rl {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(i7))) = rl + 1
gW:
	rm = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < rm {
		goto cy
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = rn
	if rn != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
cy:
	fF = i7
	ro = 3
	i9 = i8
	rp = b + 112
	goto gT
gU:
	BZ = m.G9
	if ah == BZ {
		goto cz
	}
	B0 = m.G10
	if ah == B0 {
		goto cz
	}
	B1 = m.G5
	if ah != B1 {
		goto gX
	}
cz:
	B2 = m.G9
	rw = base.B2i32(ah == B2)
gY:
	if rw == 0 {
		goto cw
	}
	rx = 917
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[48])))
	cb = Fn856(m, B4)
	a = m.M
	if cb == 0 {
		je = rx
		jf = ah
		goto ae
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	B6 = m.G21
	if B5 == B6 {
		goto gZ
	}
	fG = cb
	rC = -2147483645
	jd = 0
	rD = b + 112 | 4
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jd
	hr = Fn878(m, fG, rD, rC)
	a = m.M
	Fn836(m, jd)
	a = m.M
	rE = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < rE {
		goto cA
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = rF
	if rF != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
cA:
	if hr == 0 {
		je = rx
		jf = ah
		goto ae
	}
	rG = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < rG {
		goto cw
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = rH
	aQ = 0
	if rH != 0 {
		k = l4
		n = ah
		o = aQ
		p = aQ
		s = aQ
		q = aQ
		r = aQ
		h = f
		t = c
		goto e
	}
	hu = l4
	hv = hr
	hw = ah
	hx = aQ
	hy = aQ
	hz = aQ
	hA = aQ
	hB = aQ
	hC = f
	hD = c
	goto r
gX:
	ru = 0
	rv = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if ru <= rv {
		rw = rv
		goto gY
	}
	rI = 916
	rJ = ru
	rK = ah
	goto cx
gZ:
	jb = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	ry = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < ry {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = ry + 1
g1:
	rz = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < rz {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(jb))) = rz + 1
g2:
	rA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < rA {
		goto cB
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = rB
	if rB != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
cB:
	fG = jb
	rC = 4
	jd = jc
	rD = b + 112
	goto g0
fP:
	rX = 104833
	goto fQ
e7:
	Ce = m.Env.PyObject_GetAttr(m, bv, r2)
	a = m.M
	cc = Ce
	goto e8
e9:
	r4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < r4 {
		goto cC
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = r5
	if r5 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cC:
	r6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r6 {
		goto cD
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r7
	if r7 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cD:
	d6 = m.Env.PySequence_List(m, l)
	a = m.M
	if d6 == 0 {
		uA = 886
		uB = 0
		goto bt
	}
	r8 = 0
	Cf = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[49])))
	Ch = m.Env.PyObject_SetItem(m, f, Cg, d6)
	a = m.M
	if !(r8 <= Ch) {
		j4 = 886
		j5 = d6
		j6 = l
		j7 = f
		j8 = cc
		j9 = r8
		goto W
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < r9 {
		goto cE
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = sa
	if sa != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
cE:
	Ci = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[46])))
	cd = Fn856(m, Cj)
	a = m.M
	if cd == 0 {
		goto bu
	}
	Ck = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	Cl = m.G21
	if Ck == Cl {
		goto g3
	}
	fH = cd
	sf = -2147483646
	sg = b + 116
	jj = 0
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jj
	ht = Fn878(m, fH, sg, sf)
	a = m.M
	Fn836(m, jj)
	a = m.M
	sh = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < sh {
		goto cF
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = si
	if si != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
cF:
	if ht == 0 {
		goto bu
	}
	sj = *(*int32)(unsafe.Add(a, uint32(ht)))
	if sj <= 1073741823 {
		goto g5
	}
	fI = 0
	k = l4
	n = fI
	o = fI
	p = fI
	s = fI
	q = fI
	r = l
	h = f
	t = cc
	goto e
g3:
	jh = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	sb = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < sb {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(ji))) = sb + 1
g6:
	sc = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < sc {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(jh))) = sc + 1
g7:
	sd = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < sd {
		goto cG
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = se
	if se != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
cG:
	fH = jh
	sf = 3
	sg = b + 112
	jj = ji
	goto g4
g5:
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = sk
	aR = 0
	if sk != 0 {
		k = l4
		n = aR
		o = aR
		p = aR
		s = aR
		q = aR
		r = l
		h = f
		t = cc
		goto e
	}
	hu = l4
	hv = ht
	hw = aR
	hx = aR
	hy = aR
	hz = aR
	hA = aR
	hB = l
	hC = f
	hD = cc
	goto r
cH:
	uz = 0
	u = k
	v = b
	w = uz
	x = i
	y = uw
	z = ux
	A = uy
	B = uz
	C = ad
	D = n
	E = o
	F = p
	G = s
	H = q
	I = r
	J = h
	K = j
	L = e
	N = d
	O = g
	goto a
cI:
	uw = uv
	ux = jq
	uy = 0
	goto cH
af:
	uu = 0
	kg = k
	kh = b
	ki = uu
	kj = i
	kk = jN
	kl = uu
	km = ad
	kn = n
	ko = o
	kp = p
	kq = s
	kr = q
	ks = r
	kt = h
	ku = j
	kv = e
	kw = d
	kx = g
	ky = R
	kz = jO
	goto O
ag:
	ur = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ur {
		goto cJ
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = us
	if us != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cJ:
	DD = Fn1018(m)
	a = m.M
	if DD != 0 {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jM
	DE = m.G1
	DF = m.G22
	DG = *(*int32)(unsafe.Add(a, uint32(DF)))
	DH = m.Env.PyErr_Format(m, DG, DE+45284, b+32)
	a = m.M
g8:
	ut = 0
	cH = k
	cI = jK
	cJ = 929
	cK = ut
	cL = ut
	cM = ad
	cN = n
	cO = o
	cP = p
	cQ = s
	cR = q
	cS = r
	cT = h
	cU = j
	cV = 0
	cW = d8
	goto h
cK:
	u = k
	v = b
	w = cf
	x = i
	y = uq
	z = 0
	A = tA
	B = cg
	C = ad
	D = n
	E = o
	F = p
	G = ch
	H = q
	I = r
	J = h
	K = j
	L = e
	N = d
	O = g
	goto a
e3:
	sl = 0
	sm = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if sl <= sm {
		so = sm
		goto e4
	}
	sn = 0
	ar = 919
	as = sl
	at = sn
	au = sn
	av = t
	goto d
e5:
	Cq = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[13])))
	bw = Fn856(m, Cr)
	a = m.M
	if bw != 0 {
		goto g9
	}
	jl = 0
	ar = 923
	as = jl
	at = jl
	au = jl
	av = t
	goto d
e6:
	sp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < sp {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = sp + 1
ha:
	*(*int32)(unsafe.Add(a, uint32(fJ)+16)) = h
	sq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < sq {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = sq + 1
hb:
	*(*int32)(unsafe.Add(a, uint32(fJ)+20)) = d
	sr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < sr {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = sr + 1
hc:
	*(*int32)(unsafe.Add(a, uint32(fJ)+24)) = e
	fK = 0
	gP = k
	gQ = b
	gR = fK
	gS = fJ
	gT = fK
	gU = fK
	gV = fK
	gW = fK
	gX = n
	gY = o
	gZ = p
	g0 = s
	g1 = q
	g2 = r
	g3 = h
	g4 = t
	g5 = e
	g6 = d
	g7 = g
	goto u
g9:
	Cs = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[38])))
	fL = Fn1025(m, t, Ct)
	a = m.M
	if fL == 0 {
		vm = k
		vn = 923
		vo = bw
		vp = n
		vq = o
		vr = p
		vs = s
		vt = q
		vu = r
		vv = h
		vw = t
		vx = 0
		goto aZ
	}
	Cu = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	Cv = m.G21
	if Cu == Cv {
		goto hd
	}
	sw = b + 116
	jo = 0
	fM = bw
	sx = -2147483646
he:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jo
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fL
	aS = Fn878(m, fM, sw, sx)
	a = m.M
	Fn836(m, jo)
	a = m.M
	sy = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < sy {
		goto cL
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = sz
	if sz != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
cL:
	sA = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < sA {
		goto cM
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = sB
	if sB != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
cM:
	fN = 0
	if aS != 0 {
		goto hf
	}
	sC = 0
	ar = 923
	as = fN
	at = sC
	au = sC
	av = t
	goto d
hd:
	jm = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	jn = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ss = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < ss {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(jn))) = ss + 1
hg:
	st = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < st {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(jm))) = st + 1
hh:
	su = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < su {
		goto cN
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = sv
	if sv != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cN:
	sw = b + 112
	jo = jn
	fM = jm
	sx = 3
	goto he
hf:
	Cw = m.G9
	if aS == Cw {
		goto cO
	}
	Cx = m.G10
	if aS == Cx {
		goto cO
	}
	Cy = m.G5
	if aS != Cy {
		goto hi
	}
cO:
	Cz = m.G9
	sF = base.B2i32(aS == Cz)
hj:
	sG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < sG {
		goto cP
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = sH
	if sH != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cP:
	if sF == 0 {
		j = t
		goto cQ
	}
	CA = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[38])))
	CB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(CB)+72))
	if sJ == 0 {
		goto hk
	}
	CC = m.T0[sJ].(func(*base.Module, int32, int32) int32)(m, t, sI)
	a = m.M
	jp = CC
hl:
	if jp != 0 {
		goto hm
	}
	sK = 0
	ar = 924
	as = fN
	at = sK
	au = sK
	av = t
	goto d
hi:
	sD = 0
	sE = m.Env.PyObject_IsTrue(m, aS)
	a = m.M
	if sD <= sE {
		sF = sE
		goto hj
	}
	uJ = k
	uK = 923
	uL = sD
	uM = n
	uN = o
	uO = p
	uP = s
	uQ = q
	uR = r
	uS = h
	uT = t
	uU = aS
	goto a4
cQ:
	hE = 0
	CE = m.Env.PyObject_IsSubclass(m, j, g)
	a = m.M
	switch CE + 1 {
	case 0:
		u = k
		v = b
		w = hE
		x = i
		y = 926
		z = fN
		A = hE
		B = hE
		C = hE
		D = n
		E = o
		F = p
		G = s
		H = q
		I = r
		J = h
		K = j
		L = e
		N = d
		O = g
		goto a
	case 1:
		goto hn
	default:
	}
	ad = Fn858(m, l2, j)
	a = m.M
	if ad != 0 {
		goto ho
	}
	sN = 0
	ar = 927
	as = fN
	at = sN
	au = sN
	av = j
	goto d
hk:
	CD = m.Env.PyObject_GetAttr(m, t, sI)
	a = m.M
	jp = CD
	goto hl
hm:
	sL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < sL {
		goto cR
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = sM
	if sM != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cR:
	j = jp
	goto cQ
hn:
	tR = 947
	C9 = m.G1
	Da = *(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[50])))
	cj = Fn856(m, Da)
	a = m.M
	if cj != 0 {
		goto hp
	}
	tS = 0
	ar = tR
	as = fN
	at = tS
	au = tS
	av = j
	goto d
ho:
	jq = 0
	sO = m.Env.PySequence_Contains(m, l6, j)
	a = m.M
	if !(jq <= sO) {
		uv = 928
		goto cI
	}
	if sO != 0 {
		goto hq
	}
	CF = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[32])))
	ce = Fn856(m, CG)
	a = m.M
	if ce != 0 {
		goto hr
	}
	uv = 929
	goto cI
hs:
	C7 = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	C8 = m.G21
	if C7 == C8 {
		goto ht
	}
	fW = ci
	tJ = -2147483644
	jA = 0
	tK = b + 112 | 4
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jA
	ea = Fn878(m, fW, tK, tJ)
	a = m.M
	Fn836(m, jA)
	a = m.M
	tL = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < tL {
		goto cS
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = tM
	if tM != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
cS:
	tN = 0
	if ea != 0 {
		goto hv
	}
	u = k
	v = b
	w = fT
	x = i
	y = tE
	z = tN
	A = 0
	B = fU
	C = ad
	D = n
	E = o
	F = p
	G = fV
	H = q
	I = r
	J = h
	K = j
	L = e
	N = d
	O = g
	goto a
hw:
	uw = 942
	ux = 0
	uy = 0
	goto cH
cT:
	tE = 943
	C5 = m.G1
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[34])))
	ci = Fn856(m, C6)
	a = m.M
	if ci != 0 {
		goto hs
	}
	u = k
	v = b
	w = fT
	x = i
	y = tE
	z = jq
	A = 0
	B = fU
	C = ad
	D = n
	E = o
	F = p
	G = fV
	H = q
	I = r
	J = h
	K = j
	L = e
	N = d
	O = g
	goto a
hq:
	C4 = m.Env.PySet_Add(m, e, ad)
	a = m.M
	if C4 == -1 {
		goto hw
	}
	tD = 0
	fT = tD
	fU = tD
	fV = s
	goto cT
hr:
	CH = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	CI = m.G21
	if CH == CI {
		goto hx
	}
	sT = -2147483647
	sU = b + 112 | 4
	hF = 0
	d7 = ce
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hF
	CJ = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[39])))
	if cD == 0 {
		s1 = hF
		s2 = d7
		goto hz
	}
	sV = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < sV {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = sV + 1
hA:
	R = m.Env.PyObject_Vectorcall(m, d7, sU, sT, cD)
	a = m.M
	Fn836(m, hF)
	a = m.M
	sW = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < sW {
		goto cU
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = sX
	if sX != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cU:
	sY = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < sY {
		goto cV
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = sZ
	if sZ != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
cV:
	if R != 0 {
		goto hB
	}
	s0 = 0
	s1 = s0
	s2 = s0
hz:
	s3 = 0
	cX = k
	cY = b
	cZ = i
	c0 = 929
	c1 = s3
	c2 = s1
	c3 = ad
	c4 = n
	c5 = o
	c6 = p
	c7 = s
	c8 = q
	c9 = r
	da = h
	db = j
	dc = e
	dd = d
	de = g
	df = s3
	dg = s2
	goto i
hx:
	jr = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	js = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	sP = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < sP {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(js))) = sP + 1
hC:
	sQ = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < sQ {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(jr))) = sQ + 1
hD:
	sR = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < sR {
		goto cW
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = sS
	if sS != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
cW:
	sT = 2
	sU = b + 112
	hF = js
	d7 = jr
	goto hy
hB:
	s4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	CK = m.G31
	if s4 == CK {
		goto hE
	}
	CL = m.G32
	if s4 != CL {
		goto hF
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if s5 != 3 {
		fO = s5
		goto cX
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hG = *(*int32)(unsafe.Add(a, uint32(s6)))
	s7 = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < s7 {
		jt = s6
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(hG))) = s7 + 1
	CM = *(*int32)(unsafe.Add(a, uint32(R)+12))
	jt = CM
hG:
	hH = *(*int32)(unsafe.Add(a, uint32(jt)+4))
	s8 = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < s8 {
		s9 = jt
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = s8 + 1
	CN = *(*int32)(unsafe.Add(a, uint32(R)+12))
	s9 = CN
hH:
	ju = *(*int32)(unsafe.Add(a, uint32(s9)+8))
	ta = *(*int32)(unsafe.Add(a, uint32(ju)))
	if ta <= 1073741823 {
		ti = ta
		tj = hH
		jx = ju
		tk = hG
		goto cY
	}
	fP = hH
	fQ = ju
	fR = hG
cZ:
	tl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < tl {
		cf = fP
		cg = fQ
		ch = fR
		goto t
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = tm
	if tm == 0 {
		tt = fP
		tu = fQ
		tv = R
		tw = fR
		goto c0
	}
	cf = fP
	cg = fQ
	ch = fR
t:
	Fn836(m, s)
	a = m.M
	C1 = m.G1
	hL = Fn1017(m, C1+878576, d, cf)
	a = m.M
	if hL != 0 {
		goto hI
	}
	tx = 0
	u = k
	v = b
	w = cf
	x = i
	y = 938
	z = tx
	A = tx
	B = cg
	C = ad
	D = n
	E = o
	F = p
	G = ch
	H = q
	I = r
	J = h
	K = j
	L = e
	N = d
	O = g
	goto a
c0:
	m.Env.X_Py_Dealloc(m, tv)
	a = m.M
	cf = tt
	cg = tu
	ch = tw
	goto t
hJ:
	tn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < tn {
		goto c1
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = to
	if to != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
c1:
	CV = m.G1
	CW = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(CW)+112))
	d8 = m.T0[hK].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	if d8 != 0 {
		goto hK
	}
	tp = 0
	jK = tp
	jL = tp
	jM = CV + 21920
	goto ag
c2:
	jN = 929
	jO = 0
	goto af
hF:
	ai = m.Env.PyObject_GetIter(m, R)
	a = m.M
	if ai != 0 {
		goto hJ
	}
	goto c2
cY:
	*(*int32)(unsafe.Add(a, uint32(jx))) = ti + 1
	fP = tj
	fQ = jx
	fR = tk
	goto cZ
hL:
	hI = *(*int32)(unsafe.Add(a, uint32(R)+16))
	tf = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < tf {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(hI))) = tf + 1
hM:
	hJ = *(*int32)(unsafe.Add(a, uint32(R)+20))
	tg = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < tg {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(hJ))) = tg + 1
hN:
	jw = *(*int32)(unsafe.Add(a, uint32(R)+24))
	th = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741824 <= th {
		fP = hJ
		fQ = jw
		fR = hI
		goto cZ
	}
	ti = th
	tj = hJ
	jx = jw
	tk = hI
	goto cY
cX:
	if fO < 4 {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	CO = m.G1
	CP = m.G22
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)))
	CR = m.Env.PyErr_Format(m, CQ, CO+104371, b)
	a = m.M
	goto c2
hE:
	tb = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if tb == 3 {
		goto hL
	}
	fO = tb
	goto cX
hO:
	jv = 0
	tc = 929
	if fO < jv {
		jN = tc
		jO = jv
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fO
	td = m.G1
	if fO == 1 {
		goto hP
	}
	te = 21920
hQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = td + te
	CS = m.G22
	CT = *(*int32)(unsafe.Add(a, uint32(CS)))
	CU = m.Env.PyErr_Format(m, CT, td+45284, b+16)
	a = m.M
	jN = tc
	jO = jv
	goto af
hP:
	te = 104833
	goto hQ
hK:
	CX = m.G1
	d9 = m.T0[hK].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	if d9 == 0 {
		jK = 0
		jL = 1
		jM = CX + 104833
		goto ag
	}
	CY = m.G1
	fS = m.T0[hK].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	if fS == 0 {
		jK = d9
		jL = 2
		jM = CY + 21920
		goto ag
	}
	tq = 0
	CZ = m.T0[hK].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	C0 = Fn1016(m, CZ, 3)
	a = m.M
	if !(tq <= C0) {
		aV = k
		aW = d9
		aX = 929
		aY = 0
		aZ = ai
		a0 = fS
		a1 = ad
		a2 = n
		a3 = o
		a4 = p
		a5 = s
		a6 = q
		a7 = r
		a8 = h
		a9 = j
		ba = e
		bb = d
		bc = tq
		bd = d8
		goto f
	}
	tr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < tr {
		cf = d9
		cg = fS
		ch = d8
		goto t
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ts
	if ts != 0 {
		cf = d9
		cg = fS
		ch = d8
		goto t
	}
	tt = d9
	tu = fS
	tv = ai
	tw = d8
	goto c0
hI:
	ty = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < ty {
		goto c3
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = tz
	if tz != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
c3:
	tA = 0
	C2 = m.Env.PyDict_SetItem(m, d, ad, ch)
	a = m.M
	if !(tA <= C2) {
		uq = 939
		goto cK
	}
	C3 = m.G1
	hM = Fn1017(m, C3+878596, e, cg)
	a = m.M
	if hM == 0 {
		uq = 940
		goto cK
	}
	tB = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < tB {
		goto c4
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = tC
	if tC != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
c4:
	fT = cf
	fU = cg
	fV = ch
	goto cT
ht:
	jy = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	tF = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < tF {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(jz))) = tF + 1
hR:
	tG = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < tG {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(jy))) = tG + 1
hS:
	tH = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < tH {
		goto c5
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = tI
	if tI != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
c5:
	fW = jy
	tJ = 5
	jA = jz
	tK = b + 112
	goto hu
hv:
	fX = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if fX == 0 {
		u = k
		v = b
		w = fT
		x = i
		y = 944
		z = tN
		A = ea
		B = fU
		C = ad
		D = n
		E = o
		F = p
		G = fV
		H = q
		I = r
		J = h
		K = j
		L = e
		N = d
		O = g
		goto a
	}
	tO = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < tO {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = tO + 1
hT:
	*(*int32)(unsafe.Add(a, uint32(fX)+16)) = ea
	tP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < tP {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = tP + 1
hU:
	*(*int32)(unsafe.Add(a, uint32(fX)+20)) = d
	tQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < tQ {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = tQ + 1
hV:
	*(*int32)(unsafe.Add(a, uint32(fX)+24)) = e
	gP = k
	gQ = b
	gR = fT
	gS = fX
	gT = 0
	gU = ea
	gV = fU
	gW = ad
	gX = n
	gY = o
	gZ = p
	g0 = fV
	g1 = q
	g2 = r
	g3 = h
	g4 = j
	g5 = e
	g6 = d
	g7 = g
	goto u
hp:
	Db = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	Dc = m.G21
	if Db == Dc {
		goto hW
	}
	fY = cj
	tX = -2147483647
	tY = b + 116
	jD = 0
hX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jD
	Y = Fn878(m, fY, tY, tX)
	a = m.M
	Fn836(m, jD)
	a = m.M
	tZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < tZ {
		goto c6
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = t0
	if t0 != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
c6:
	if Y != 0 {
		goto hY
	}
	jI = tR
	jJ = 0
c7:
	ar = jI
	as = jJ
	at = 0
	au = 0
	av = j
	goto d
hW:
	jB = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	tT = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < tT {
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(jC))) = tT + 1
hZ:
	tU = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < tU {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(jB))) = tU + 1
h0:
	tV = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < tV {
		goto c8
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = tW
	if tW != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
c8:
	fY = jB
	tX = 2
	tY = b + 112
	jD = jC
	goto hX
hY:
	Dd = m.G5
	if Y == Dd {
		goto ah
	}
	De = m.G9
	if Y == De {
		goto h1
	}
	Df = m.G10
	if Y != Df {
		goto h2
	}
h1:
	Dg = m.G9
	t3 = base.B2i32(Y == Dg)
h3:
	if t3 != 0 {
		goto ah
	}
	Dh = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[51])))
	cE = Fn856(m, Di)
	a = m.M
	if cE != 0 {
		goto h4
	}
	jI = 948
	jJ = Y
	goto c7
ah:
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Dn = m.G27
	if jF != Dn {
		goto h5
	}
	ug = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ug {
		cG = l0
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ug + 1
	cG = l0
c9:
	Dz = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[52])))
	f0 = m.Env.PyUnicode_Concat(m, DA, cG)
	a = m.M
	if f0 != 0 {
		goto h6
	}
	uh = 0
	v2 = k
	v3 = cG
	v4 = 951
	v5 = Y
	v6 = uh
	v7 = n
	v8 = o
	v9 = p
	wa = s
	wb = q
	wc = r
	wd = h
	we = j
	wf = e
	wg = d
	wh = uh
	goto dj
h2:
	t1 = 0
	t2 = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if t1 <= t2 {
		t3 = t2
		goto h3
	}
	ar = 948
	as = Y
	at = t1
	au = 0
	av = j
	goto d
h4:
	Dj = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[53])))
	Dk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t5 = *(*int32)(unsafe.Add(a, uint32(Dk)+72))
	if t5 == 0 {
		goto h7
	}
	Dl = m.T0[t5].(func(*base.Module, int32, int32) int32)(m, j, t4)
	a = m.M
	cF = Dl
h8:
	if cF != 0 {
		goto h9
	}
	jE = 0
	kg = k
	kh = b
	ki = jE
	kj = i
	kk = 948
	kl = Y
	km = jE
	kn = n
	ko = o
	kp = p
	kq = s
	kr = q
	ks = r
	kt = h
	ku = j
	kv = e
	kw = d
	kx = g
	ky = cE
	kz = jE
	goto O
h7:
	Dm = m.Env.PyObject_GetAttr(m, j, t4)
	a = m.M
	cF = Dm
	goto h8
h9:
	t6 = 0
	t7 = m.Env.PySequence_Contains(m, cF, cE)
	a = m.M
	if !(t6 <= t7) {
		ev = k
		ew = b
		ex = i
		ey = 948
		ez = Y
		eA = cF
		eB = t6
		eC = n
		eD = o
		eE = p
		eF = s
		eG = q
		eH = r
		eI = h
		eJ = j
		eK = e
		eL = d
		eM = g
		eN = cE
		eO = 0
		goto M
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < t8 {
		goto da
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = t9
	if t9 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
da:
	ua = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ua {
		goto db
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ub
	if ub != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
db:
	if t7 != 1 {
		goto ah
	}
	fZ = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if fZ == 0 {
		uc = 0
		ar = 949
		as = Y
		at = uc
		au = uc
		av = j
		goto d
	}
	ud = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ud {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ud + 1
ia:
	*(*int32)(unsafe.Add(a, uint32(fZ)+16)) = h
	ue = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ue {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ue + 1
ib:
	*(*int32)(unsafe.Add(a, uint32(fZ)+20)) = d
	uf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < uf {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = uf + 1
ic:
	*(*int32)(unsafe.Add(a, uint32(fZ)+24)) = e
	hN = 0
	dh = k
	di = b
	dj = hN
	dk = fZ
	dl = Y
	dm = hN
	dn = hN
	do = hN
	dp = n
	dq = o
	dr = p
	ds = s
	dt = q
	du = r
	dv = h
	dw = j
	dx = e
	dy = d
	dz = g
	goto l
h5:
	Do = m.G28
	if jF != Do {
		goto id
	}
	Dp = m.G28
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)+44))
	Dr = m.T0[Dq].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	hO = Dr
dc:
	if hO != 0 {
		cG = hO
		goto c9
	}
	jI = 951
	jJ = Y
	goto c7
id:
	Ds = m.G29
	if jF == Ds {
		Dt = m.G29
		Du = *(*int32)(unsafe.Add(a, uint32(Dt)+44))
		Dv = m.T0[Du].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		hO = Dv
		goto dc
	}
	Dw = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[23])))
	Dy = m.Env.PyObject_Format(m, l0, Dx)
	a = m.M
	hO = Dy
	goto dc
h6:
	ui = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ui {
		goto dd
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = uj
	if uj != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
dd:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jG
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f0
	DB = m.G22
	DC = *(*int32)(unsafe.Add(a, uint32(DB)))
	f1 = Fn878(m, DC, b+116, -2147483647)
	a = m.M
	Fn836(m, jG)
	a = m.M
	uk = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < uk {
		goto de
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = ul
	if ul != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
de:
	um = 951
	if f1 == 0 {
		jH = jG
		goto ai
	}
	f2 = 0
	Fn905(m, f1, f2, f2)
	a = m.M
	un = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < un {
		jH = f2
		goto ai
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = uo
	if uo != 0 {
		jH = f2
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
	ar = um
	as = Y
	at = f2
	au = 0
	av = j
	goto d
ai:
	ar = um
	as = Y
	at = jH
	au = 0
	av = j
	goto d
dl:
	kg = eP
	kh = eQ
	ki = 0
	kj = eR
	kk = eS
	kl = eT
	km = eU
	kn = eV
	ko = eW
	kp = eX
	kq = eY
	kr = eZ
	ks = e0
	kt = e1
	ku = e2
	kv = e3
	kw = e4
	kx = e5
	ky = e6
	kz = e7
	goto O
}
func Fn5070(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8440(m *base.Module, l0 int32) int32 {
	a := m.M
	var Ez, b, EA, lm, EB, EC, ED, ln, lo, h5, i8, lp, lq, lr, ls, lt int32
	var lu, i9, EE, EF, EG, EH, ja, lv, jb, lw, EI, lx, jc, EJ, ly, EK int32
	var lz, lA, lB, lC, lD, lE, lF, jd, aJ, fk, lG, lH, je, EL, EM, ed int32
	var h6, dw, EN, EO, lI, lJ, EP, lK, lL, jf, fl, EQ, ER, jg, h7, jh int32
	var ji, h8, h9, jj, jk, ia, jl, ES, ET, lM, lN, ib, EU, ic, lO, lP int32
	var EV, lQ, lR, jm, id, lS, EW, lT, lU, jn, jo, lV, lW, lX, lY, lZ int32
	var jp, l1, EX, EY, EZ, l2, dx, E0, l3, fm, E1, l4, E2, l5, E3, l6 int32
	var E4, l7, E5, l8, fn, l9, ma, mb, mc, E6, E7, jq, E8, E9, Fa, md int32
	var me, mf, mg, mh, mi, mj, Fb, Fc, Fd, Fe, mk, Ff, fo, fp, ml, mm int32
	var mn, mo, mp, Fg, mq, Fh, Fi, Fj, Fk, jr, Fl, Fm, Fn, Fo, js, Fp int32
	var Fq, mr, Fr, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA, FB, FC, FD, FE int32
	var FF, FG, FH, FI, FJ, FK, FL, FM, FN, FO, FP, FQ, FR, aT, FS, FT int32
	var ms, ee, mt, mu, FU, FV, FW, mv, mw, jt, FX, FY, ef, mx, FZ, F0 int32
	var F1, my, mz, ju, F2, F3, eg, mA, F4, F5, F6, mB, mC, jv, F7, F8 int32
	var eh, mD, F9, Ga, Gb, mE, mF, jw, Gc, Gd, ei, mG, Ge, Gf, Gg, mH int32
	var mI, jx, Gh, Gi, ej, mJ, Gj, Gk, Gl, mK, mL, ie, Gm, Gn, ek, mM int32
	var Go, Gp, Gq, mN, mO, fq, Gr, Gs, Gt, Gu, W, fr, mP, mQ, mR, mS int32
	var bG, mT, el, mU, Gv, Gw, Gx, mV, mW, em, mX, Gy, Gz, GA, mY, mZ int32
	var en, m0, GB, GC, GD, m1, m2, eo, m3, GE, GF, GG, m4, m5, ep, GH int32
	var GI, GJ, m6, m7, m8, m9, jy, GK, GL, aU, jz, na, nb, eq, nc, er int32
	var nd, GM, GN, GO, ne, nf, es, ng, GP, GQ, GR, nh, ni, et, GS, GT int32
	var GU, nj, nk, nl, nm, nn, GV, GW, dy, no, GX, np, eu, GY, GZ, G2 int32
	var nq, nr, ns, nt, nu, G4, Ha, dz, nv, Hb, nw, ev, Hc, Hd, He, nx int32
	var ny, nz, nA, jA, Hf, Hg, Hh, bH, nB, nC, ig, nD, ew, nE, Hi, Hj int32
	var Hk, nF, nG, ex, Hl, Hm, Hn, nH, nI, nJ, nK, nL, Ho, Hp, dA, nM int32
	var Hq, nN, ey, Hr, Hs, Ht, nO, nP, nQ, nR, ih, Hu, Hv, Hw, Hx, aV int32
	var jB, nS, nT, ez, nU, eA, nV, Hy, Hz, HA, nW, nX, eB, nY, HB, HC int32
	var HD, nZ, n0, eC, HE, HF, HG, n1, n2, n3, n4, n5, HH, HI, dB, n6 int32
	var HJ, n7, eD, HK, HL, HM, n8, n9, oa, ob, jC, HN, HO, HP, bI, oc int32
	var od, ii, oe, eE, of, HQ, HR, HS, og, oh, eF, HT, HU, HV, oi, oj int32
	var ok, ol, ij, HW, HX, HY, HZ, aW, jD, om, on, eG, oo, eH, op, H0 int32
	var H1, H2, oq, or, eI, os, H3, H4, H5, ot, ou, eJ, H6, H7, H8, ov int32
	var ow, ox, oy, jE, H9, Ia, Ib, bJ, oz, oA, ik, oB, eK, oC, Ic, Id int32
	var Ie, oD, oE, eL, If, Ig, Ih, oF, oG, oH, oI, oJ, Ii, Ij, dC, oK int32
	var Ik, oL, eM, Il, Im, In, oM, oN, oO, oP, oQ, Io, Ip, dD, oR, Iq int32
	var oS, eN, Ir, Is, It, oT, oU, oV, oW, oX, Iu, Iv, dE, oY, Iw, oZ int32
	var eO, Ix, Iy, Iz, o0, o1, o2, o3, il, IA, IB, IC, ID, aX, jF, o4 int32
	var o5, eP, o6, eQ, o7, IE, IF, IG, o8, o9, eR, pa, IH, II, IJ, pb int32
	var pc, eS, IK, IL, IM, pd, pe, pf, pg, fs, IN, IO, IP, IQ, X, ft int32
	var ph, pi, pj, pk, bK, pl, eT, pm, IR, IS, IT, pn, po, eU, pp, IU int32
	var IV, IW, pq, pr, eV, ps, IX, IY, IZ, pt, pu, eW, pv, I0, I1, I2 int32
	var pw, px, eX, I3, I4, I5, py, pz, pA, pB, pC, I6, bL, pD, pE, im int32
	var pF, eY, pG, I7, I8, I9, pH, pI, eZ, jG, Ja, Jb, Jc, pJ, pK, pL int32
	var pM, pN, Jd, Je, ae, pO, in, Q, io, pP, pQ, pR, af, pS, jH, pT int32
	var Jf, Jg, Y, jI, Jh, Ji, jJ, pU, pV, pW, aY, e0, aZ, pX, Jj, Jk int32
	var Jl, pY, Jm, Jn, Jo, pZ, Jp, Jq, Jr, fu, jK, Js, Jt, Ju, Jv, bM int32
	var Jw, Jx, fv, Jy, Jz, JA, p0, JB, JC, p1, p2, p3, p4, JD, JE, c1 int32
	var JF, p5, p6, p7, p8, JG, JH, JI, p9, qa, qb, qc, qd, qe, qf, qg int32
	var JJ, JK, e1, al, qh, qi, qj, ip, am, qk, ql, a0, qm, qn, JL, O int32
	var JM, JN, qo, qp, JO, JP, qq, qr, qs, JQ, JR, qt, qu, JS, JT, qv int32
	var qw, qx, JU, JV, qy, qz, JW, JX, qA, qB, qC, JY, JZ, qD, jL, J0 int32
	var J1, dF, J2, qE, qF, J3, J4, J5, qG, qH, qI, qJ, qK, qL, qM, qN int32
	var b0, qO, J6, J7, J8, qP, J9, Ka, Kb, fw, jM, Kc, Kd, Ke, Kf, c2 int32
	var Kg, fx, qQ, qR, Kh, Ki, Kj, qS, qT, b1, qU, Kk, Kl, Km, qV, Kn int32
	var Ko, Kp, fy, jN, Kq, Kr, Ks, Kt, c3, Ku, fz, qW, qX, Kv, Kw, Kx int32
	var qY, qZ, b2, q0, Ky, Kz, KA, q1, KB, KC, KD, fA, jO, KE, KF, KG int32
	var KH, c4, KI, fB, q2, q3, KJ, KK, KL, q4, q5, a7, q6, KM, KN, KO int32
	var q7, KP, KQ, KR, q8, KS, KT, KU, q9, KV, KW, KX, fC, jP, KY, KZ int32
	var K0, K1, c5, K2, fD, ra, rb, K3, K4, K5, rc, rd, K6, K7, c6, K8 int32
	var re, K9, rf, La, Lb, e2, rg, rh, ri, Lc, Ld, e3, rj, rk, rl, rm int32
	var Le, Lf, Lg, rn, ro, Lh, Li, c7, Lj, rp, Lk, rq, Ll, Lm, e4, rr int32
	var rs, rt, Ln, Lo, e5, ru, rv, rw, rx, Lp, Lq, Lr, ry, rz, b3, rA int32
	var Ls, Lt, Lu, rB, Lv, Lw, Lx, fE, jQ, Ly, Lz, LA, LB, c8, LC, fF int32
	var rC, LD, LE, LF, rD, rE, rF, jR, LG, rG, LH, y, b4, rH, LI, LJ int32
	var LK, rI, LL, LM, LN, fG, jS, LO, LP, LQ, LR, b5, LS, fH, LT, LU int32
	var LV, rJ, LW, LX, rK, rL, rM, rN, a1, iq, rO, LY, LZ, L0, rP, L3 int32
	var L5, L7, rQ, Ma, Mb, Mc, fI, jT, Md, Me, Mf, Mg, b6, Mh, fJ, Mi int32
	var Mj, Mk, rR, Ml, Mm, rS, rT, rU, rV, a8, rW, Mn, Mo, Mp, rX, Mq int32
	var Mr, Ms, rY, Mt, Mu, Mv, rZ, Mw, Mx, My, fK, Mz, r0, MA, MB, MC int32
	var b7, MD, fL, ME, MF, MG, r1, MH, MI, r2, r3, r4, r5, ap, fM, r6 int32
	var MJ, MK, ML, r7, MM, MN, MO, r8, MP, MQ, MR, r9, MS, MT, MU, fN int32
	var MV, sa, MW, MX, MY, b8, MZ, fO, M0, M1, M2, sb, M3, M4, sc, sd int32
	var se, sf, sg, M5, M6, M7, dG, M8, sh, si, M9, Na, Nb, sj, sk, sl int32
	var sm, Nc, Nd, e6, ag, sn, so, sp, x, sq, sr, ss, ir, G, st, su int32
	var Ne, h, Nf, Ng, sv, sw, R, Nh, Ni, Nj, Nk, Nl, Nm, Nn, No, Np int32
	var Nq, Nr, Ns, Nt, Nu, Nv, Nw, Nx, Ny, Nz, NA, ah, sx, sy, NB, NC int32
	var ND, sz, sA, NE, NF, NG, sB, sC, NH, NI, NJ, sD, sE, NK, NL, NM int32
	var sF, sG, NN, NO, NP, sH, sI, NQ, NR, NS, sJ, sK, NT, NU, NV, sL int32
	var sM, NW, NX, NY, fP, sN, NZ, N0, N1, N2, bN, N3, sO, sP, sQ, sR int32
	var sS, sT, N4, N5, N6, sU, N7, N8, sV, sW, sX, sY, b9, sZ, s0, N9 int32
	var Oa, Ob, s1, Oc, Od, Oe, fQ, jU, Of, Og, Oh, Oi, ca, Oj, fR, Ok int32
	var Ol, Om, s2, On, Oo, s3, s4, s5, s6, a9, s7, s8, Op, Oq, Or, s9 int32
	var ta, Os, Ot, Ou, tb, tc, Ov, Ow, Ox, fS, td, Oy, Oz, OA, OB, cb int32
	var OC, fT, OD, OE, OF, te, OG, OH, tf, tg, th, ti, ba, tj, tk, OI int32
	var OJ, OK, tl, OL, OM, ON, tm, OO, OP, OQ, tn, OR, OS, OT, fU, OU int32
	var to, OV, OW, OX, cc, OY, fV, OZ, O0, O1, tp, O2, O3, tq, tr, ts int32
	var tt, bO, tu, tv, O4, O5, O6, tw, tx, O7, O8, O9, fW, ty, Pa, Pb int32
	var Pc, Pd, cd, Pe, fX, Pf, Pg, Ph, tz, Pi, Pj, tA, tB, tC, tD, c9 int32
	var tE, tF, Pk, Pl, Pm, fY, jV, Pn, Po, Pp, Pq, ce, Pr, fZ, Ps, Pt int32
	var Pu, tG, Pv, Pw, tH, tI, tJ, tK, Px, Py, dH, Pz, tL, tM, PA, PB int32
	var PC, tN, tO, tP, tQ, tR, tS, tT, tU, PD, PE, e7, tV, ai, jW, tW int32
	var tX, tY, s, tZ, t0, t1, v, t2, t3, t4, PF, f, t5, PG, PH, t6 int32
	var t7, is, bb, t8, PI, PJ, PK, PL, jX, PM, PN, PO, PP, a2, t9, ua int32
	var PQ, PR, PS, ub, uc, PT, PU, PV, ud, ue, PW, PX, PY, uf, ug, PZ int32
	var P0, P1, uh, ui, P2, P3, P4, it, f0, P5, P6, P7, P8, bP, P9, uj int32
	var uk, ul, um, un, uo, Qa, Qb, Qc, up, Qd, Qe, uq, jY, ur, us, f1 int32
	var bc, ut, uu, Qf, Qg, Qh, uv, uw, Qi, Qj, Qk, iu, f2, Ql, Qm, Qn int32
	var Qo, cf, Qp, f3, Qq, Qr, Qs, ux, Qt, Qu, uy, jZ, uz, uA, e8, a3 int32
	var uB, uC, Qv, Qw, Qx, uD, uE, Qy, Qz, QA, uF, uG, QB, QC, QD, iv int32
	var f4, QE, QF, QG, QH, cg, QI, f5, QJ, QK, QL, uH, QM, QN, uI, j0 int32
	var uJ, uK, dI, aq, uL, uM, QO, QP, QQ, uN, uO, QR, QS, QT, uP, uQ int32
	var QU, QV, QW, uR, uS, QX, QY, QZ, j1, f6, Q0, Q1, Q2, Q3, ch, Q4 int32
	var f7, Q5, Q6, Q7, uT, Q8, Q9, uU, j2, uV, uW, f8, bd, uX, uY, Ra int32
	var Rb, Rc, uZ, u0, Rd, Re, Rf, iw, f9, Rg, Rh, Ri, Rj, ci, Rk, ga int32
	var Rl, Rm, Rn, u1, Ro, Rp, u2, j3, u3, u4, ix, cj, u5, u6, Rq, Rr int32
	var Rs, iy, gb, Rt, Ru, Rv, Rw, ck, Rx, gc, Ry, Rz, RA, u7, RB, RC int32
	var u8, j4, u9, va, vb, RD, RE, dJ, RF, vc, RG, RH, RI, j5, vd, ve int32
	var vf, vg, vh, vi, vj, vk, RJ, RK, e9, an, vl, vm, vn, z, vo, vp int32
	var gd, K, j6, vq, vr, vs, RL, g, j7, vt, RM, RN, vu, vv, be, vw int32
	var RO, RP, RQ, RR, j8, RS, RT, RU, RV, ar, vx, RW, RX, RY, vy, RZ int32
	var R0, R1, vz, R2, R3, R4, vA, R5, R6, R7, vB, R8, R9, Sa, vC, Sb int32
	var Sc, Sd, vD, Se, Sf, Sg, ge, j9, Sh, Si, Sj, Sk, bf, Sl, Sm, ka int32
	var vE, vF, vG, vH, vI, vJ, vK, Sn, So, Sp, vL, Sq, Sr, vM, vN, vO int32
	var vP, vQ, da, vR, vS, Ss, St, Su, iz, gf, Sv, Sw, Sx, Sy, dK, Sz int32
	var gg, kb, SA, SB, dL, vT, vU, SC, SD, SE, vV, SF, SG, vW, vX, vY int32
	var vZ, v0, cl, v1, v2, SH, SI, SJ, v3, v4, SK, SL, SM, iA, gh, SN int32
	var SO, SP, SQ, cm, SR, gi, SS, ST, SU, v5, SV, SW, v6, v7, v8, v9 int32
	var bQ, wa, wb, SX, SY, SZ, wc, wd, S0, S1, S2, we, wf, S3, S4, S5 int32
	var iB, gj, S6, S7, S8, S9, cn, Ta, gk, Tb, Tc, Td, wg, Te, Tf, wh int32
	var wi, wj, wk, wl, bg, wm, wn, Tg, Th, Ti, wo, wp, Tj, Tk, Tl, wq int32
	var wr, Tm, Tn, To, ws, wt, Tp, Tq, Tr, kc, gl, Ts, Tt, Tu, Tv, co int32
	var Tw, gm, Tx, Ty, Tz, wu, TA, TB, wv, ww, wx, wy, cp, wz, wA, TC int32
	var TD, TE, wB, wC, TF, TG, TH, iC, gn, TI, TJ, TK, TL, cq, TM, gp int32
	var TN, TO, TP, wD, TQ, TR, wE, wF, wG, wH, wI, db, wJ, wK, TS, TT int32
	var TU, iD, gq, TV, TW, TX, TY, cr, TZ, gr, T1, T2, T3, wL, T4, T5 int32
	var wM, wN, wO, wP, T6, T7, dM, dc, dd, T8, wQ, wR, T9, Ua, Ub, wS int32
	var wT, wU, wV, wW, wX, wY, wZ, Uc, Ud, fa, w0, w1, aj, kd, w2, w3 int32
	var w4, L, iE, w5, w6, P, w7, w8, w9, Ue, r, xa, Uf, Ug, xb, xc int32
	var ke, bh, xd, xe, Uh, Ui, Uj, xf, xg, Uk, Ul, Um, xh, xi, Un, Uo int32
	var Up, xj, xk, Uq, Ur, Us, iF, gs, Ut, Uu, Uv, Uw, bR, Ux, Uy, kf int32
	var xl, gt, Uz, UA, UB, xm, UC, UD, xn, xo, xp, xq, iG, de, xr, xs int32
	var UE, UF, UG, iH, gu, UH, UI, UJ, UK, dN, UL, gv, kg, UM, UN, dO int32
	var xt, xu, UO, UP, UQ, xv, UR, US, xw, xx, xy, xz, kh, cs, xA, xB int32
	var UT, UU, UV, xC, xD, UW, UX, UY, iI, gw, UZ, U0, U1, U2, ct, U3 int32
	var gx, U4, U5, U6, xE, U7, U8, xF, xG, xH, fb, a4, xI, xJ, U9, Va int32
	var Vb, xK, xL, Vc, Vd, Ve, xM, xN, Vf, Vg, Vh, iJ, gy, Vi, Vj, Vk int32
	var Vl, cu, Vm, gz, Vn, Vo, Vp, xO, Vq, Vr, xP, xQ, xR, xS, ki, bi int32
	var xT, xU, Vs, Vt, Vu, xV, xW, Vv, Vw, Vx, xX, xY, Vy, Vz, VA, xZ int32
	var x0, VB, VC, VD, kj, gA, VE, VF, VG, VH, cv, VI, gB, VJ, VK, VL int32
	var x1, VM, VN, x2, x3, x4, gC, bj, x5, x6, VO, VP, VQ, x7, x8, VR int32
	var VS, VT, iK, gD, VU, VV, VW, VX, cw, VY, gE, VZ, V0, V1, x9, V2 int32
	var V3, ya, yb, yc, yd, kk, df, ye, yf, V4, V5, V6, iL, gF, V7, V8 int32
	var V9, Wa, cx, Wb, gG, Wc, Wd, We, yg, Wf, Wg, yh, yi, yj, Wh, Wi int32
	var dP, Wj, yk, Wk, Wl, Wm, yl, ym, yn, yo, yp, yq, yr, ys, yt, Wn int32
	var Wo, gH, yu, Wp, Wq, fc, yv, yw, iM, yx, Wr, Ws, Wt, yy, yz, Wu int32
	var Wv, dQ, yA, Ww, Wx, fd, fe, yB, yC, yD, yE, kl, yF, ak, yG, yH int32
	var yI, Z, iN, yJ, yK, ao, yL, yM, yN, Wy, N, yO, Wz, WA, yP, yQ int32
	var km, dg, yR, yS, WB, WC, WD, iO, gI, WE, WF, WG, WH, cy, WI, gJ int32
	var WJ, WK, WL, yT, WM, WN, yU, yV, yW, kn, dh, yX, yY, WO, WP, WQ int32
	var ko, gK, WR, WS, WT, WU, cz, WV, gL, WW, WX, WY, yZ, WZ, W0, y0 int32
	var y1, y2, kp, bk, y3, y4, W1, W2, W3, y5, y6, W4, W5, W6, y7, y8 int32
	var W7, W8, W9, y9, za, Xa, Xb, Xc, kq, gM, Xd, Xe, Xf, Xg, cA, Xh int32
	var gN, Xi, Xj, Xk, zb, Xl, Xm, zc, zd, ze, Xn, Xo, dR, Xp, zf, Xq int32
	var Xr, Xs, zg, zh, zi, zj, zk, zl, zm, zn, cB, zo, Xt, Xu, Xv, zp int32
	var Xw, Xx, Xy, gO, kr, Xz, XA, XB, XC, di, XD, gP, zq, zr, XE, XF int32
	var XG, zs, zt, ks, kt, XH, zu, XI, w, ku, dj, kv, zv, zw, XJ, XK int32
	var XL, iP, gQ, XM, XN, XO, XP, cC, XQ, gR, XR, XS, XT, zx, XU, XV int32
	var zy, zz, zA, iQ, cD, zB, zC, XW, XX, XY, kw, gS, XZ, X0, X1, X2 int32
	var cE, X3, gT, X4, X5, X6, zD, X7, X8, zE, zF, zG, zH, zI, kx, cF int32
	var zJ, zK, X9, Ya, Yb, zL, zM, Yc, Yd, Ye, ky, gU, Yf, Yg, Yh, Yi int32
	var cG, Yj, gV, Yk, Yl, Ym, zN, Yn, Yo, zO, zP, zQ, ff, a5, zR, zS int32
	var Yp, Yq, Yr, zT, zU, Ys, Yt, Yu, zV, zW, Yv, Yw, Yx, iR, gW, Yy int32
	var Yz, YA, YB, cH, YC, gX, YD, YE, YF, zX, YG, YH, zY, zZ, z0, z1 int32
	var z2, z3, YI, YJ, z4, YK, dS, YL, z5, z6, YM, YN, YO, z7, z8, z9 int32
	var Aa, Ab, kz, kA, YP, Ac, YQ, c, iS, bl, Ad, YR, YS, YT, YU, kB int32
	var YV, YW, YX, YY, as, Ae, Af, YZ, Y0, Y1, Ag, Ah, Y2, Y3, Y4, Ai int32
	var Aj, Y5, Y6, Y7, Ak, Al, Y8, Y9, Za, Am, An, Zb, Zc, Zd, Ao, Ap int32
	var Ze, Zf, Zg, Aq, Ar, Zh, Zi, Zj, iT, gY, Zk, Zl, Zm, Zn, bm, Zo int32
	var Zp, kC, As, At, Au, Av, Aw, Ax, Ay, Zq, Zr, Zs, Az, Zt, Zu, AA int32
	var AB, AC, AD, AE, kD, bn, AF, AG, Zv, Zw, Zx, AH, AI, Zy, Zz, ZA int32
	var AJ, AK, ZB, ZC, ZD, AL, AM, ZE, ZF, ZG, kE, gZ, ZH, ZI, ZJ, ZK int32
	var cI, ZL, g0, ZM, ZN, ZO, AN, ZP, ZQ, AO, AP, AQ, fg, a6, AR, AS int32
	var ZR, ZS, ZT, AT, AU, ZU, ZV, ZW, AV, AW, ZX, ZY, ZZ, iU, g1, Z0 int32
	var Z1, Z2, Z3, cJ, Z4, g2, Z5, Z6, Z7, AX, Z8, Z9, AY, AZ, A0, A1 int32
	var A2, kF, bo, A3, A4, aaa, aab, aac, A5, A6, aad, aae, aaf, A7, A8, aag int32
	var aah, aai, A9, Ba, aaj, aak, aal, kG, g3, aam, aan, aao, aap, cK, aaq, g4 int32
	var aar, aas, aat, Bb, aau, aav, Bc, Bd, Be, dT, at, Bf, Bg, aaw, aax, aay int32
	var Bh, Bi, aaz, aaA, aaB, Bj, Bk, aaC, aaD, aaE, Bl, Bm, aaF, aaG, aaH, kH int32
	var g5, aaI, aaJ, aaK, aaL, cL, aaM, g6, aaN, aaO, aaP, Bn, aaQ, aaR, Bo, Bp int32
	var Bq, Br, Bs, kI, bp, Bt, Bu, aaS, aaT, aaU, Bv, Bw, aaV, aaW, aaX, Bx int32
	var By, aaY, aaZ, aa0, Bz, BA, aa1, aa2, aa3, kJ, g7, aa4, aa5, aa6, aa7, cM int32
	var aa8, g8, aa9, aba, abb, BB, abc, abd, BC, BD, BE, g9, bq, BF, BG, abe int32
	var abf, abg, BH, BI, abh, abi, abj, iV, ha, abk, abl, abm, abn, cN, abo, hb int32
	var abp, abq, abr, BJ, abs, abt, BK, BL, BM, BN, BO, kK, br, BP, BQ, abu int32
	var abv, abw, BR, BS, abx, aby, abz, BT, BU, abA, abB, abC, BV, BW, abD, abE int32
	var abF, iW, hc, abG, abH, abI, abJ, bS, abK, abL, kL, BX, hd, abM, abN, abO int32
	var BY, abP, abQ, BZ, B0, B1, fh, aK, B2, B3, abR, abS, abT, B4, B5, abU int32
	var abV, abW, B6, B7, abX, abY, abZ, B8, ab0, ab1, ab2, he, kM, ab3, ab4, ab5 int32
	var ab6, bT, ab7, ab8, kN, B9, hf, ab9, aca, acb, Ca, acc, acd, Cb, Cc, Cd int32
	var Ce, Cf, iX, aL, Cg, Ch, ace, acf, acg, Ci, Cj, ach, aci, acj, Ck, Cl int32
	var ack, acl, acm, Cm, Cn, acn, aco, acp, Co, Cp, acq, acr, acs, Cq, Cr, act int32
	var acu, acv, iY, hg, acw, acx, acy, acz, bU, acA, acB, kO, Cs, hh, acC, acD int32
	var acE, Ct, acF, acG, Cu, hi, Cv, Cw, dU, au, Cx, acH, acI, acJ, Cy, acK int32
	var acL, acM, Cz, acN, acO, acP, CA, acQ, acR, acS, hj, kP, acT, acU, acV, acW int32
	var bV, acX, acY, kQ, CB, hk, acZ, ac0, ac1, CC, ac2, ac3, CD, CE, CF, CG int32
	var CH, CI, ac4, ac5, CJ, ac6, dV, ac7, CK, CL, ac8, ac9, ada, CM, CN, CO int32
	var CP, CQ, fi, CR, CS, adb, adc, add, kR, CT, CU, kS, CV, iZ, CW, kT int32
	var hl, CX, hm, CY, hn, CZ, ho, C0, dk, kU, kV, C1, aa, ab, ac, ad int32
	var i0, kW, C2, kX, kY, kZ, C3, av, aw, C4, C5, C6, C7, C8, C9, hp int32
	var Da, Db, Dc, k0, Dd, De, Df, Dg, Dh, k1, Di, hq, dW, dX, dY, dl int32
	var dm, dn, do, dp, dq, Dj, i1, i2, k2, Dk, Dl, hr, dZ, Dm, Dn, ax int32
	var ay, az, aA, aB, aC, Do, Dp, Dq, k3, hs, Dr, i3, k4, Ds, Dt, Du int32
	var Dv, Dw, Dx, ht, hu, hv, hw, hx, hy, Dy, Dz, DA, k5, aD, aE, aF int32
	var aG, aH, aI, DB, fj, k6, DC, d0, i4, DD, DE, DF, DG, DH, DI, DJ int32
	var DK, DL, DM, DN, DO, k7, k8, d1, d2, d3, d4, d5, d6, DP, DQ, DR int32
	var dr, d7, DS, cO, cP, DT, DU, DV, DW, i5, i6, hz, hA, hB, k9, d8 int32
	var d9, ea, DX, bs, bt, bu, bv, bw, DY, DZ, D0, D1, D2, D3, la, D4 int32
	var cQ, cR, cS, cT, cU, cV, D5, lb, lc, ld, le, lf, lg, D6, hC, hD int32
	var hE, hF, hG, D7, H, I, J, lh, t, u, D8, bW, bX, bY, bZ, D9 int32
	var hH, hI, hJ, hK, hL, hM, Ea, S, T, U, V, Eb, A, B, C, D int32
	var E, F, Ec, j, i, k, l, n, o, p, q, Ed, Ee, aM, aN, aO int32
	var aP, aQ, aR, aS, Ef, Eg, hN, hO, hP, hQ, hR, hS, bx, by, bz, bA int32
	var bB, bC, Eh, Ei, hT, hU, hV, hW, hX, cW, cX, cY, cZ, c0, Ej, Ek int32
	var hY, hZ, h0, h1, ds, dt, du, dv, El, Em, h2, h3, h4, bD, bE, bF int32
	var En, Eo, eb, ec, Ep, Eq, Er, ade, adf, adg, li, lj, Es, Et, d, e int32
	var adh, Eu, adi, adj, lk, Ev, i7, adk, Ew, Ex, adl, adm, adn, ado, adp, adq int32
	var Ey, ll int32
	var adr, ads, adt, adu int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = EI, Jw, Jx, JF, J2, Kg, Ku, KI, K2, LC, LS, Mh, MD, MZ, M8, N3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Oj, OC, OY, Pe, Pr, Pz, P9, Qp, QI, Q4, Rk, Rx, RF, Sl, Sz, SR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ta, Tw, TM, TZ, T8, Ux, UL, U3, Vm, VI, VY, Wb, Wj, WI, WV, Xh
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Xp, XD, XQ, X3, Yj, YC, YL, Zo, ZL, Z4, aaq, aaM, aa8, abo, abK, ab7
	_, _, _ = acA, acX, ac7
	Ez = m.G0
	b = Ez - 256
	m.G0 = b
	EA = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[54])))
	if lm == 0 {
		goto eZ
	}
	if lm != l0 {
		goto e0
	}
	ll = 0
bn:
	m.G0 = b + 256
	return ll
eZ:
	ln = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ln {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ln + 1
e1:
	lo = m.G1
	*(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[54]))) = l0
	h5 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[55]))) = h5
	i8 = 0
	if h5 != 0 {
		goto e2
	}
	d = i8
	e = 1
a:
	adh = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(adh)+uint32(_consts[54])))
	if Eu == 0 {
		goto e3
	}
	adi = m.G1
	adj = *(*int32)(unsafe.Add(a, uint32(adi)+uint32(_consts[55])))
	if d^1|base.B2i32(adj == 0) != 0 {
		i7 = Eu
		goto e4
	}
	lk = m.G1
	Fn8478(m, lk+46639, e, lk+2303)
	a = m.M
	Ev = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[54])))
	if Ev == 0 {
		goto q
	}
	i7 = Ev
e4:
	adk = m.G1
	*(*int32)(unsafe.Add(a, uint32(adk)+uint32(_consts[54]))) = 0
	Ew = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < Ew {
		goto q
	}
	Ex = Ew + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = Ex
	if Ex != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
q:
	adp = m.G1
	adq = *(*int32)(unsafe.Add(a, uint32(adp)+uint32(_consts[54])))
	if adq != 0 {
		goto e5
	}
	Ey = -1
e6:
	ll = Ey
	goto bn
e0:
	EB = m.G1
	EC = m.G6
	ED = *(*int32)(unsafe.Add(a, uint32(EC)))
	m.Env.PyErr_SetString(m, ED, EB+102592)
	a = m.M
	ll = -1
	goto bn
e2:
	lp = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < lp {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(h5))) = lp + 1
e7:
	lq = m.G1
	lr = m.Env.PyImport_AddModuleRef(m, lq+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[56]))) = lr
	if lr == 0 {
		d = i8
		e = 1
		goto a
	}
	ls = m.G1
	lt = m.Env.PyImport_AddModuleRef(m, ls+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[57]))) = lt
	if lt == 0 {
		d = i8
		e = 1
		goto a
	}
	lu = 0
	i9 = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[54])))
	EF = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[56])))
	EG = m.Env.PyObject_SetAttrString(m, EE, i9+84169, EF)
	a = m.M
	if !(lu <= EG) {
		d = lu
		e = 1
		goto a
	}
	EH = m.G7
	ja = *(*int32)(unsafe.Add(a, uint32(EH)))
	if ja&-65536 == 51314688 {
		goto e8
	}
	lv = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ja) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ja)>>(uint(lv)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	jb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jb + 46644
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jb + 46433
	lw = b + 48
	EI = m.Env.PyOS_snprintf(m, lw, int32(200), jb+68343, b+lv)
	a = m.M
	lx = 1
	jc = 0
	EJ = m.Env.PyErr_WarnEx(m, jc, lw, lx)
	a = m.M
	if EJ < jc {
		d = jc
		e = lx
		goto a
	}
e8:
	ly = 0
	EK = m.G1
	lz = m.Env.PyTuple_New(m, ly)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[58]))) = lz
	if lz == 0 {
		d = ly
		e = 1
		goto a
	}
	lA = 0
	lB = m.G1
	lC = m.Env.PyBytes_FromStringAndSize(m, lB+104833, lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[59]))) = lC
	if lC == 0 {
		d = lA
		e = 1
		goto a
	}
	lD = 0
	lE = m.G1
	lF = m.Env.PyUnicode_FromStringAndSize(m, lE+104833, lD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[60]))) = lF
	if lF == 0 {
		d = lD
		e = 1
		goto a
	}
	jd = 0
	aJ = m.Env.PyBytes_FromStringAndSize(m, jd, int32(9362))
	a = m.M
	if aJ == jd {
		d = jd
		e = 1
		goto a
	}
	fk = aJ + 16
	lG = 0
	lH = lG
	je = lG
e9:
	EL = m.G1
	EM = int32(*(*uint8)(unsafe.Add(a, uint32(EL+476288+je))))
	ed = lH
	h6 = EM | 65280
	dw = je + 1
fa:
	if h6&1 == 0 {
		goto fb
	}
	EN = m.G1
	EO = int32(*(*uint8)(unsafe.Add(a, uint32(EN+476288+dw))))
	*(*uint8)(unsafe.Add(a, uint32(fk+ed))) = uint8(EO)
	lI = 1
	h8 = ed + lI
	h9 = dw + lI
fc:
	if 9362 <= uint32(h8) {
		goto fd
	}
	if h6&512 == 0 {
		lH = h8
		je = h9
		goto e9
	}
	ed = h8
	h6 = int32(uint32(h6) >> 1)
	dw = h9
	goto fa
fd:
	if h9 != 5737 {
		goto fe
	}
	jj = 0
	jk = jj
	ia = jj
	jl = jj
ff:
	ES = m.G1
	ET = int32(*(*uint8)(unsafe.Add(a, uint32(ES+474464+ia))))
	lM = ET & 127
	lN = 0
	ib = m.Env.PyUnicode_DecodeUTF8(m, fk+jk, lM, lN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ib
	if ib == lN {
		ic = ib
		goto bo
	}
	if uint32(jl) < 81 {
		ic = ib
		goto bo
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	EU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ic = EU
bo:
	if ic != 0 {
		goto fg
	}
	lO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lO {
		goto bp
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lP
	if lP != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bp:
	d = 0
	e = 1
	goto a
fb:
	lJ = dw + 2
	EP = m.G1
	lK = EP + 476288 + dw
	lL = int32(*(*int8)(unsafe.Add(a, uint32(lK))))
	jf = lL & 255
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(lK+1))))
	if lL <= -1 {
		goto fh
	}
	jg = lJ
	h7 = fl
	jh = jf
bq:
	ji = h7 + 3
	if ji == 0 {
		goto fi
	}
	base.MemoryCopy(m, fk+ed, fk+(ed-(jh+h7))+-3, ji)
fi:
	h8 = ji + ed
	h9 = jg
	goto fc
fh:
	if !(base.I32_extend8_s(fl) < 0) {
		jg = lJ
		h7 = fl & 31
		jh = fl<<2&384 + jf
		goto bq
	}
	EQ = m.G1
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(EQ+476288+dw+2))))
	jg = dw + 3
	h7 = ER
	jh = fl<<7&16256 + jf
	goto bq
fe:
	ade = m.G1
	adf = m.G6
	adg = *(*int32)(unsafe.Add(a, uint32(adf)))
	m.Env.PyErr_SetString(m, adg, ade+67512)
	a = m.M
	li = 1
	lj = 0
	Es = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < Es {
		d = lj
		e = li
		goto a
	}
	Et = Es + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Et
	if Et != 0 {
		d = lj
		e = li
		goto a
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	d = lj
	e = li
	goto a
fj:
	jm = lQ
	id = -196
fk:
	lS = m.G1
	EW = int32(*(*uint16)(unsafe.Add(a, uint32(lS+476080+id+196))))
	lT = EW & 511
	lU = m.Env.PyBytes_FromStringAndSize(m, fk+jm, lT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lS+945652+id+2432))) = lU
	if lU != 0 {
		goto fl
	}
	jn = 1
	jo = 0
	lV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lV {
		d = jo
		e = jn
		goto a
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lW
	if lW != 0 {
		d = jo
		e = jn
		goto a
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	d = jo
	e = jn
	goto a
fg:
	EV = m.G1
	*(*int32)(unsafe.Add(a, uint32(EV+945652+ia+632))) = ic
	lQ = jk + lM
	lR = jl + 1
	if lR != 401 {
		jk = lQ
		ia = ia + 4
		jl = lR
		goto ff
	}
	goto fj
fm:
	lY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lY {
		goto br
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lZ
	if lZ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
br:
	jp = 632
fn:
	l1 = 1
	EX = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(EX+945652+jp)))
	EZ = m.Env.PyObject_Hash(m, EY)
	a = m.M
	if EZ == -1 {
		goto fo
	}
	l2 = jp + 4
	if l2 == 2432 {
		goto fp
	}
	jp = l2
	goto fn
fl:
	lX = id + 4
	if lX != 0 {
		jm = jm + lT
		id = lX
		goto fk
	}
	goto fm
fp:
	dx = 0
	E0 = m.G1
	l3 = m.Env.PyLong_FromLong(m, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E0)+uint32(_consts[61]))) = l3
	if l3 == dx {
		d = dx
		e = l1
		goto a
	}
	fm = 1
	E1 = m.G1
	l4 = m.Env.PyLong_FromLong(m, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[62]))) = l4
	if l4 == 0 {
		d = dx
		e = fm
		goto a
	}
	E2 = m.G1
	l5 = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E2)+uint32(_consts[63]))) = l5
	if l5 == 0 {
		d = dx
		e = fm
		goto a
	}
	E3 = m.G1
	l6 = m.Env.PyLong_FromLong(m, int32(404))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[64]))) = l6
	if l6 == 0 {
		d = dx
		e = fm
		goto a
	}
	E4 = m.G1
	l7 = m.Env.PyLong_FromLong(m, int32(405))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[65]))) = l7
	if l7 == 0 {
		d = dx
		e = fm
		goto a
	}
	E5 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = E5
	l8 = 1
	fn = m.Env.PyTuple_Pack(m, l8, b)
	a = m.M
	if fn == 0 {
		goto fq
	}
	l9 = m.G1
	ma = Fn8441(m, 0, l9+807696, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[66]))) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < mb {
		jq = ma
		goto fr
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = mc
	if mc != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
fs:
	E6 = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[66])))
	jq = E7
fr:
	if jq != 0 {
		md = jq
		goto bs
	}
fq:
	E8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if E8 == 0 {
		goto ft
	}
	d = l8
	e = 1
	goto a
fo:
	d = 0
	e = l1
	goto a
bs:
	me = m.G1
	mf = 0
	mg = Fn8441(m, md, me+807784, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[67]))) = mg
	if mg == mf {
		goto fu
	}
	mh = m.G1
	mi = 0
	mj = Fn8441(m, mi, mh+807804, mi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[68]))) = mj
	if mj != 0 {
		goto fv
	}
fu:
	Fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fb != 0 {
		goto d
	}
fv:
	Fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fc != 0 {
		goto d
	}
	Fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fd != 0 {
		goto d
	}
	Fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fe != 0 {
		goto d
	}
	mk = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if mk == 0 {
		goto V
	}
	Ff = m.G1
	fo = m.Env.PyUnicode_FromStringAndSize(m, Ff+94257, int32(9))
	a = m.M
	if fo == 0 {
		goto V
	}
	fp = m.Env.PyObject_GetItem(m, mk, fo)
	a = m.M
	ml = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < ml {
		goto bt
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = mm
	if mm != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
bt:
	if fp == 0 {
		goto V
	}
	mn = m.Env.PyObject_IsTrue(m, fp)
	a = m.M
	mo = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < mo {
		goto bu
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = mp
	if mp != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
bu:
	if mn == -1 {
		goto V
	}
	Fg = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[69]))) = mn
fw:
	Fj = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[70])))
	if Fk == 0 {
		goto fx
	}
	jr = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[54])))
	Fm = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[71])))
	Fn = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[72])))
	Fo = m.Env.PyObject_SetAttr(m, Fl, Fm, Fn)
	a = m.M
	if Fo < 0 {
		goto d
	}
fx:
	js = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if js == 0 {
		goto d
	}
	Fp = m.G1
	Fq = m.Env.PyDict_GetItemString(m, js, Fp+46644)
	a = m.M
	if Fq != 0 {
		goto fy
	}
	mr = m.G1
	Fr = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[54])))
	Fs = m.Env.PyDict_SetItemString(m, js, mr+46644, Fr)
	a = m.M
	if Fs < 0 {
		goto d
	}
fy:
	Ft = Fn8442(m)
	a = m.M
	if Ft < 0 {
		goto d
	}
	Fu = Fn8443(m)
	a = m.M
	if Fu < 0 {
		goto d
	}
	Fv = Fn8444(m)
	a = m.M
	if Fv < 0 {
		goto d
	}
	Fw = Fn8445(m)
	a = m.M
	if Fw < 0 {
		goto d
	}
	Fx = Fn8446(m)
	a = m.M
	if Fx < 0 {
		goto d
	}
	Fy = Fn8447(m)
	a = m.M
	if Fy < 0 {
		goto d
	}
	Fz = Fn8448(m)
	a = m.M
	if Fz < 0 {
		goto d
	}
	FA = Fn8449(m)
	a = m.M
	if FA < 0 {
		goto d
	}
	FB = Fn8450(m)
	a = m.M
	if FB < 0 {
		goto d
	}
	FC = Fn8451(m)
	a = m.M
	if FC < 0 {
		goto d
	}
	FD = Fn8452(m)
	a = m.M
	if FD < 0 {
		goto d
	}
	FE = Fn8453(m)
	a = m.M
	if FE < 0 {
		goto d
	}
	FF = Fn8454(m)
	a = m.M
	if FF < 0 {
		goto d
	}
	FG = Fn8455(m)
	a = m.M
	if FG < 0 {
		goto d
	}
	FH = Fn8456(m)
	a = m.M
	if FH < 0 {
		goto d
	}
	FI = Fn8457(m)
	a = m.M
	if FI < 0 {
		goto d
	}
	FJ = Fn8458(m)
	a = m.M
	if FJ < 0 {
		goto d
	}
	FK = Fn8459(m)
	a = m.M
	if FK < 0 {
		goto d
	}
	FL = Fn8460(m)
	a = m.M
	if FL < 0 {
		goto d
	}
	FM = Fn8461(m)
	a = m.M
	if FM < 0 {
		goto d
	}
	FN = Fn8462(m)
	a = m.M
	if FN < 0 {
		goto d
	}
	FO = Fn8463(m)
	a = m.M
	if FO < 0 {
		goto d
	}
	FP = Fn8464(m)
	a = m.M
	if FP < 0 {
		goto d
	}
	FQ = Fn8465(m)
	a = m.M
	if FQ < 0 {
		goto d
	}
	FR = Fn8466(m)
	a = m.M
	if FR < 0 {
		goto d
	}
	aT = 1
	FS = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[73])))
	ms = 0
	ee = Fn8467(m, FT, ms, ms)
	a = m.M
	if ee != 0 {
		goto fz
	}
	d = aT
	e = 3
	goto a
ft:
	E9 = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[66])))
	md = Fa
	goto bs
d:
	Er = 1
	d = Er
	e = Er
	goto a
V:
	mq = 1
	Fh = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[69]))) = mq
	Fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fi == 0 {
		goto fw
	}
	d = mq
	e = 1
	goto a
fz:
	mt = 0
	mu = m.G1
	FU = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[55])))
	FV = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[73])))
	FW = m.Env.PyDict_SetItem(m, FU, FV, ee)
	a = m.M
	if mt <= FW {
		goto fA
	}
	bW = 3
	bX = ee
	bY = mt
	bZ = 0
n:
	D9 = 0
	hH = bW
	hI = bX
	hJ = D9
	hK = bY
	hL = D9
	hM = bZ
W:
	Ea = 0
	j = hH
	i = hI
	k = hJ
	l = hK
	n = Ea
	o = Ea
	p = hL
	q = hM
b:
	Ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Ed {
		goto bv
	}
	Ee = Ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Ee
	if Ee != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bv:
	if o == 0 {
		hN = j
		hO = k
		hP = l
		hQ = n
		hR = p
		hS = q
		goto aa
	}
	aM = j
	aN = k
	aO = l
	aP = n
	aQ = o
	aR = p
	aS = q
l:
	Ef = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Ef {
		hN = aM
		hO = aN
		hP = aO
		hQ = aP
		hR = aR
		hS = aS
		goto aa
	}
	Eg = Ef + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Eg
	if Eg != 0 {
		hN = aM
		hO = aN
		hP = aO
		hQ = aP
		hR = aR
		hS = aS
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	hN = aM
	hO = aN
	hP = aO
	hQ = aP
	hR = aR
	hS = aS
aa:
	if hQ == 0 {
		hT = hN
		hU = hO
		hV = hP
		hW = hR
		hX = hS
		goto ab
	}
	bx = hN
	by = hO
	bz = hP
	bA = hQ
	bB = hR
	bC = hS
r:
	Eh = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < Eh {
		hT = bx
		hU = by
		hV = bz
		hW = bB
		hX = bC
		goto ab
	}
	Ei = Eh + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = Ei
	if Ei != 0 {
		hT = bx
		hU = by
		hV = bz
		hW = bB
		hX = bC
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	hT = bx
	hU = by
	hV = bz
	hW = bB
	hX = bC
ab:
	if hU == 0 {
		hY = hT
		hZ = hV
		h0 = hW
		h1 = hX
		goto ac
	}
	cW = hT
	cX = hU
	cY = hV
	cZ = hW
	c0 = hX
E:
	Ej = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < Ej {
		hY = cW
		hZ = cY
		h0 = cZ
		h1 = c0
		goto ac
	}
	Ek = Ej + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = Ek
	if Ek != 0 {
		hY = cW
		hZ = cY
		h0 = cZ
		h1 = c0
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	hY = cW
	hZ = cY
	h0 = cZ
	h1 = c0
ac:
	if h0 == 0 {
		h2 = hY
		h3 = hZ
		h4 = h1
		goto ad
	}
	ds = hY
	dt = hZ
	du = h0
	dv = h1
G:
	El = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < El {
		h2 = ds
		h3 = dt
		h4 = dv
		goto ad
	}
	Em = El + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = Em
	if Em != 0 {
		h2 = ds
		h3 = dt
		h4 = dv
		goto ad
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
	h2 = ds
	h3 = dt
	h4 = dv
ad:
	if h4 == 0 {
		eb = h2
		ec = h3
		goto ae
	}
	bD = h2
	bE = h3
	bF = h4
s:
	En = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < En {
		eb = bD
		ec = bE
		goto ae
	}
	Eo = En + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = Eo
	if Eo != 0 {
		eb = bD
		ec = bE
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	eb = bD
	ec = bE
ae:
	if ec == 0 {
		d = aT
		e = eb
		goto a
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < Ep {
		d = aT
		e = eb
		goto a
	}
	Eq = Ep + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = Eq
	if Eq != 0 {
		d = aT
		e = eb
		goto a
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	d = aT
	e = eb
	goto a
e:
	Ec = 0
	j = A
	i = B
	k = Ec
	l = C
	n = Ec
	o = D
	p = E
	q = F
	goto b
g:
	Eb = 0
	A = S
	B = T
	C = Eb
	D = U
	E = V
	F = Eb
	goto e
fA:
	mv = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < mv {
		goto bw
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = mw
	if mw != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
bw:
	jt = 0
	FX = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[74])))
	ef = Fn8467(m, FY, jt, jt)
	a = m.M
	if ef == 0 {
		d = aT
		e = 4
		goto a
	}
	mx = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[55])))
	F0 = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[74])))
	F1 = m.Env.PyDict_SetItem(m, FZ, F0, ef)
	a = m.M
	if !(0 <= F1) {
		bW = 4
		bX = ef
		bY = jt
		bZ = 0
		goto n
	}
	my = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < my {
		goto bx
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = mz
	if mz != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bx:
	ju = 0
	F2 = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[75])))
	eg = Fn8467(m, F3, ju, ju)
	a = m.M
	if eg == 0 {
		d = aT
		e = 5
		goto a
	}
	mA = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[55])))
	F5 = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[75])))
	F6 = m.Env.PyDict_SetItem(m, F4, F5, eg)
	a = m.M
	if !(0 <= F6) {
		bW = 5
		bX = eg
		bY = ju
		bZ = 0
		goto n
	}
	mB = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < mB {
		goto by
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = mC
	if mC != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
by:
	jv = 0
	F7 = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)+uint32(_consts[76])))
	eh = Fn8467(m, F8, jv, jv)
	a = m.M
	if eh == 0 {
		d = aT
		e = 6
		goto a
	}
	mD = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[55])))
	Ga = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[76])))
	Gb = m.Env.PyDict_SetItem(m, F9, Ga, eh)
	a = m.M
	if !(0 <= Gb) {
		bW = 6
		bX = eh
		bY = jv
		bZ = 0
		goto n
	}
	mE = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < mE {
		goto bz
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = mF
	if mF != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bz:
	jw = 0
	Gc = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)+uint32(_consts[77])))
	ei = Fn8467(m, Gd, jw, jw)
	a = m.M
	if ei == 0 {
		d = aT
		e = 7
		goto a
	}
	mG = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[55])))
	Gf = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[77])))
	Gg = m.Env.PyDict_SetItem(m, Ge, Gf, ei)
	a = m.M
	if !(0 <= Gg) {
		bW = 7
		bX = ei
		bY = jw
		bZ = 0
		goto n
	}
	mH = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < mH {
		goto bA
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = mI
	if mI != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bA:
	jx = 0
	Gh = m.G1
	Gi = *(*int32)(unsafe.Add(a, uint32(Gh)+uint32(_consts[78])))
	ej = Fn8467(m, Gi, jx, jx)
	a = m.M
	if ej == 0 {
		d = aT
		e = 8
		goto a
	}
	mJ = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[55])))
	Gk = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[78])))
	Gl = m.Env.PyDict_SetItem(m, Gj, Gk, ej)
	a = m.M
	if !(0 <= Gl) {
		bW = 8
		bX = ej
		bY = jx
		bZ = 0
		goto n
	}
	mK = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < mK {
		goto bB
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = mL
	if mL != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bB:
	ie = 0
	Gm = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[79])))
	ek = Fn8467(m, Gn, ie, ie)
	a = m.M
	if ek == 0 {
		d = aT
		e = 9
		goto a
	}
	mM = m.G1
	Go = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[55])))
	Gp = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[79])))
	Gq = m.Env.PyDict_SetItem(m, Go, Gp, ek)
	a = m.M
	if !(0 <= Gq) {
		bW = 9
		bX = ek
		bY = ie
		bZ = 0
		goto n
	}
	mN = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < mN {
		goto bC
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = mO
	if mO != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bC:
	fq = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gr
	adr = *(*int64)(unsafe.Add(a, uint32(fq)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = adr
	Gs = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Gs
	Gt = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Gt
	Gu = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[84])))
	W = Fn8467(m, Gu, b+48, 5)
	a = m.M
	if W == 0 {
		d = aT
		e = 10
		goto a
	}
	fr = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[83])))
	mQ = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[82])))
	mR = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[85])))
	mS = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[81])))
	bG = 10
	mT = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[80])))
	el = Fn8468(m, W, mT)
	a = m.M
	if el == 0 {
		bW = bG
		bX = W
		bY = ie
		bZ = 0
		goto n
	}
	mU = 0
	Gv = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[55])))
	Gx = m.Env.PyDict_SetItem(m, Gw, mT, el)
	a = m.M
	if Gx < mU {
		S = bG
		T = W
		U = el
		V = mU
		goto g
	}
	mV = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < mV {
		goto bD
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = mW
	if mW != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
bD:
	em = Fn8468(m, W, mS)
	a = m.M
	if em == 0 {
		t = bG
		u = W
		goto c
	}
	mX = 0
	Gy = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[55])))
	GA = m.Env.PyDict_SetItem(m, Gz, mS, em)
	a = m.M
	if GA < mX {
		S = bG
		T = W
		U = em
		V = mX
		goto g
	}
	mY = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < mY {
		goto bE
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = mZ
	if mZ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
bE:
	en = Fn8468(m, W, mR)
	a = m.M
	if en == 0 {
		t = bG
		u = W
		goto c
	}
	m0 = 0
	GB = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(GB)+uint32(_consts[55])))
	GD = m.Env.PyDict_SetItem(m, GC, mR, en)
	a = m.M
	if GD < m0 {
		S = bG
		T = W
		U = en
		V = m0
		goto g
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < m1 {
		goto bF
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = m2
	if m2 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
bF:
	eo = Fn8468(m, W, mQ)
	a = m.M
	if eo == 0 {
		t = bG
		u = W
		goto c
	}
	m3 = 0
	GE = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(GE)+uint32(_consts[55])))
	GG = m.Env.PyDict_SetItem(m, GF, mQ, eo)
	a = m.M
	if GG < m3 {
		S = bG
		T = W
		U = eo
		V = m3
		goto g
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < m4 {
		goto bG
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = m5
	if m5 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bG:
	ep = Fn8468(m, W, mP)
	a = m.M
	if ep == 0 {
		t = bG
		u = W
		goto c
	}
	GH = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[55])))
	GJ = m.Env.PyDict_SetItem(m, GI, mP, ep)
	a = m.M
	if GJ < 0 {
		H = bG
		I = W
		J = ep
		goto f
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < m6 {
		goto bH
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = m7
	if m7 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bH:
	m8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < m8 {
		goto bI
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = m9
	if m9 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bI:
	jy = m.G1
	ads = *(*int64)(unsafe.Add(a, uint32(jy)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ads
	GK = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = GK
	GL = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[73])))
	aU = Fn8467(m, GL, b+48, 3)
	a = m.M
	if aU != 0 {
		goto fB
	}
	d = aT
	e = 11
	goto a
c:
	D8 = 0
	bW = t
	bX = u
	bY = D8
	bZ = D8
	goto n
f:
	lh = 0
	A = H
	B = I
	C = lh
	D = J
	E = lh
	F = lh
	goto e
fB:
	jz = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[87])))
	nb = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[88])))
	eq = 11
	nc = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[86])))
	er = Fn8468(m, aU, nc)
	a = m.M
	if er == 0 {
		t = eq
		u = aU
		goto c
	}
	nd = 0
	GM = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[55])))
	GO = m.Env.PyDict_SetItem(m, GN, nc, er)
	a = m.M
	if GO < nd {
		S = eq
		T = aU
		U = er
		V = nd
		goto g
	}
	ne = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ne {
		goto bJ
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = nf
	if nf != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
bJ:
	es = Fn8468(m, aU, nb)
	a = m.M
	if es == 0 {
		t = eq
		u = aU
		goto c
	}
	ng = 0
	GP = m.G1
	GQ = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[55])))
	GR = m.Env.PyDict_SetItem(m, GQ, nb, es)
	a = m.M
	if GR < ng {
		S = eq
		T = aU
		U = es
		V = ng
		goto g
	}
	nh = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < nh {
		goto bK
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = ni
	if ni != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
bK:
	et = Fn8468(m, aU, na)
	a = m.M
	if et == 0 {
		t = eq
		u = aU
		goto c
	}
	GS = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[55])))
	GU = m.Env.PyDict_SetItem(m, GT, na, et)
	a = m.M
	if GU < 0 {
		H = eq
		I = aU
		J = et
		goto f
	}
	nj = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < nj {
		goto bL
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = nk
	if nk != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
bL:
	nl = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nl {
		goto bM
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = nm
	if nm != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bM:
	nn = m.G1
	GV = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GV
	GW = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[90])))
	dy = Fn8467(m, GW, b+48, 1)
	a = m.M
	if dy == 0 {
		d = 1
		e = 12
		goto a
	}
	no = 12
	GX = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[89])))
	eu = Fn8468(m, dy, np)
	a = m.M
	if eu == 0 {
		t = no
		u = dy
		goto c
	}
	GY = m.G1
	GZ = *(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[55])))
	G2 = m.Env.PyDict_SetItem(m, GZ, np, eu)
	a = m.M
	if G2 < 0 {
		H = no
		I = dy
		J = eu
		goto f
	}
	nq = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < nq {
		goto bN
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = nr
	if nr != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
bN:
	ns = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < ns {
		goto bO
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = nt
	if nt != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bO:
	nu = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G4
	Ha = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[76])))
	dz = Fn8467(m, Ha, b+48, 1)
	a = m.M
	if dz == 0 {
		d = 1
		e = 13
		goto a
	}
	nv = 13
	Hb = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[91])))
	ev = Fn8468(m, dz, nw)
	a = m.M
	if ev == 0 {
		t = nv
		u = dz
		goto c
	}
	Hc = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[55])))
	He = m.Env.PyDict_SetItem(m, Hd, nw, ev)
	a = m.M
	if He < 0 {
		H = nv
		I = dz
		J = ev
		goto f
	}
	nx = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < nx {
		goto bP
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = ny
	if ny != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
bP:
	nz = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < nz {
		goto bQ
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = nA
	if nA != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
bQ:
	jA = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hf
	Hg = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Hg
	Hh = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[94])))
	bH = Fn8467(m, Hh, b+48, 2)
	a = m.M
	if bH == 0 {
		d = 1
		e = 14
		goto a
	}
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[93])))
	ig = 14
	nD = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[92])))
	ew = Fn8468(m, bH, nD)
	a = m.M
	if ew == 0 {
		t = ig
		u = bH
		goto c
	}
	nE = 0
	Hi = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[55])))
	Hk = m.Env.PyDict_SetItem(m, Hj, nD, ew)
	a = m.M
	if Hk < nE {
		S = ig
		T = bH
		U = ew
		V = nE
		goto g
	}
	nF = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < nF {
		goto bR
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = nG
	if nG != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
bR:
	ex = Fn8468(m, bH, nC)
	a = m.M
	if ex == 0 {
		t = ig
		u = bH
		goto c
	}
	Hl = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[55])))
	Hn = m.Env.PyDict_SetItem(m, Hm, nC, ex)
	a = m.M
	if Hn < 0 {
		H = ig
		I = bH
		J = ex
		goto f
	}
	nH = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < nH {
		goto bS
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = nI
	if nI != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
bS:
	nJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < nJ {
		goto bT
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = nK
	if nK != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bT:
	nL = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ho
	Hp = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[96])))
	dA = Fn8467(m, Hp, b+48, 1)
	a = m.M
	if dA == 0 {
		d = 1
		e = 16
		goto a
	}
	nM = 16
	Hq = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[95])))
	ey = Fn8468(m, dA, nN)
	a = m.M
	if ey == 0 {
		t = nM
		u = dA
		goto c
	}
	Hr = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[55])))
	Ht = m.Env.PyDict_SetItem(m, Hs, nN, ey)
	a = m.M
	if Ht < 0 {
		H = nM
		I = dA
		J = ey
		goto f
	}
	nO = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < nO {
		goto bU
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = nP
	if nP != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
bU:
	nQ = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < nQ {
		goto bV
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = nR
	if nR != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
bV:
	ih = m.G1
	Hu = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hu
	Hv = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Hv
	Hw = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Hw
	Hx = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[100])))
	aV = Fn8467(m, Hx, b+48, 3)
	a = m.M
	if aV == 0 {
		d = 1
		e = 17
		goto a
	}
	jB = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[99])))
	nT = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[98])))
	ez = 17
	nU = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[97])))
	eA = Fn8468(m, aV, nU)
	a = m.M
	if eA == 0 {
		t = ez
		u = aV
		goto c
	}
	nV = 0
	Hy = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[55])))
	HA = m.Env.PyDict_SetItem(m, Hz, nU, eA)
	a = m.M
	if HA < nV {
		S = ez
		T = aV
		U = eA
		V = nV
		goto g
	}
	nW = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < nW {
		goto bW
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = nX
	if nX != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
bW:
	eB = Fn8468(m, aV, nT)
	a = m.M
	if eB == 0 {
		t = ez
		u = aV
		goto c
	}
	nY = 0
	HB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[55])))
	HD = m.Env.PyDict_SetItem(m, HC, nT, eB)
	a = m.M
	if HD < nY {
		S = ez
		T = aV
		U = eB
		V = nY
		goto g
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < nZ {
		goto bX
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = n0
	if n0 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bX:
	eC = Fn8468(m, aV, nS)
	a = m.M
	if eC == 0 {
		t = ez
		u = aV
		goto c
	}
	HE = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[55])))
	HG = m.Env.PyDict_SetItem(m, HF, nS, eC)
	a = m.M
	if HG < 0 {
		H = ez
		I = aV
		J = eC
		goto f
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < n1 {
		goto bY
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = n2
	if n2 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bY:
	n3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < n3 {
		goto bZ
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = n4
	if n4 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bZ:
	n5 = m.G1
	HH = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HH
	HI = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[102])))
	dB = Fn8467(m, HI, b+48, 1)
	a = m.M
	if dB == 0 {
		d = 1
		e = 18
		goto a
	}
	n6 = 18
	HJ = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[101])))
	eD = Fn8468(m, dB, n7)
	a = m.M
	if eD == 0 {
		t = n6
		u = dB
		goto c
	}
	HK = m.G1
	HL = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[55])))
	HM = m.Env.PyDict_SetItem(m, HL, n7, eD)
	a = m.M
	if HM < 0 {
		H = n6
		I = dB
		J = eD
		goto f
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < n8 {
		goto b0
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = n9
	if n9 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
b0:
	oa = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < oa {
		goto b1
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = ob
	if ob != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
b1:
	jC = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HN
	HO = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = HO
	HP = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[105])))
	bI = Fn8467(m, HP, b+48, 2)
	a = m.M
	if bI == 0 {
		d = 1
		e = 19
		goto a
	}
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[104])))
	ii = 19
	oe = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[103])))
	eE = Fn8468(m, bI, oe)
	a = m.M
	if eE == 0 {
		t = ii
		u = bI
		goto c
	}
	of = 0
	HQ = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(HQ)+uint32(_consts[55])))
	HS = m.Env.PyDict_SetItem(m, HR, oe, eE)
	a = m.M
	if HS < of {
		S = ii
		T = bI
		U = eE
		V = of
		goto g
	}
	og = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < og {
		goto b2
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = oh
	if oh != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
b2:
	eF = Fn8468(m, bI, od)
	a = m.M
	if eF == 0 {
		t = ii
		u = bI
		goto c
	}
	HT = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[55])))
	HV = m.Env.PyDict_SetItem(m, HU, od, eF)
	a = m.M
	if HV < 0 {
		H = ii
		I = bI
		J = eF
		goto f
	}
	oi = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < oi {
		goto b3
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = oj
	if oj != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
b3:
	ok = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ok {
		goto b4
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ol
	if ol != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
b4:
	ij = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HW
	HX = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = HX
	HY = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = HY
	HZ = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[109])))
	aW = Fn8467(m, HZ, b+48, 3)
	a = m.M
	if aW == 0 {
		d = 1
		e = 20
		goto a
	}
	jD = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[108])))
	on = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[107])))
	eG = 20
	oo = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[106])))
	eH = Fn8468(m, aW, oo)
	a = m.M
	if eH == 0 {
		t = eG
		u = aW
		goto c
	}
	op = 0
	H0 = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[55])))
	H2 = m.Env.PyDict_SetItem(m, H1, oo, eH)
	a = m.M
	if H2 < op {
		S = eG
		T = aW
		U = eH
		V = op
		goto g
	}
	oq = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < oq {
		goto b5
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = or
	if or != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
b5:
	eI = Fn8468(m, aW, on)
	a = m.M
	if eI == 0 {
		t = eG
		u = aW
		goto c
	}
	os = 0
	H3 = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[55])))
	H5 = m.Env.PyDict_SetItem(m, H4, on, eI)
	a = m.M
	if H5 < os {
		S = eG
		T = aW
		U = eI
		V = os
		goto g
	}
	ot = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < ot {
		goto b6
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = ou
	if ou != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
b6:
	eJ = Fn8468(m, aW, om)
	a = m.M
	if eJ == 0 {
		t = eG
		u = aW
		goto c
	}
	H6 = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[55])))
	H8 = m.Env.PyDict_SetItem(m, H7, om, eJ)
	a = m.M
	if H8 < 0 {
		H = eG
		I = aW
		J = eJ
		goto f
	}
	ov = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < ov {
		goto b7
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ow
	if ow != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
b7:
	ox = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ox {
		goto b8
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = oy
	if oy != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
b8:
	jE = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H9
	Ia = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ia
	Ib = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[112])))
	bJ = Fn8467(m, Ib, b+48, 2)
	a = m.M
	if bJ == 0 {
		d = 1
		e = 21
		goto a
	}
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[111])))
	ik = 21
	oB = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[110])))
	eK = Fn8468(m, bJ, oB)
	a = m.M
	if eK == 0 {
		t = ik
		u = bJ
		goto c
	}
	oC = 0
	Ic = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[55])))
	Ie = m.Env.PyDict_SetItem(m, Id, oB, eK)
	a = m.M
	if Ie < oC {
		S = ik
		T = bJ
		U = eK
		V = oC
		goto g
	}
	oD = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < oD {
		goto b9
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = oE
	if oE != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
b9:
	eL = Fn8468(m, bJ, oA)
	a = m.M
	if eL == 0 {
		t = ik
		u = bJ
		goto c
	}
	If = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[55])))
	Ih = m.Env.PyDict_SetItem(m, Ig, oA, eL)
	a = m.M
	if Ih < 0 {
		H = ik
		I = bJ
		J = eL
		goto f
	}
	oF = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < oF {
		goto ca
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = oG
	if oG != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
ca:
	oH = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < oH {
		goto cb
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = oI
	if oI != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
cb:
	oJ = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ii
	Ij = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[114])))
	dC = Fn8467(m, Ij, b+48, 1)
	a = m.M
	if dC == 0 {
		d = 1
		e = 22
		goto a
	}
	oK = 22
	Ik = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[113])))
	eM = Fn8468(m, dC, oL)
	a = m.M
	if eM == 0 {
		t = oK
		u = dC
		goto c
	}
	Il = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[55])))
	In = m.Env.PyDict_SetItem(m, Im, oL, eM)
	a = m.M
	if In < 0 {
		H = oK
		I = dC
		J = eM
		goto f
	}
	oM = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < oM {
		goto cc
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = oN
	if oN != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
cc:
	oO = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < oO {
		goto cd
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = oP
	if oP != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
cd:
	oQ = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Io
	Ip = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[116])))
	dD = Fn8467(m, Ip, b+48, 1)
	a = m.M
	if dD == 0 {
		d = 1
		e = 23
		goto a
	}
	oR = 23
	Iq = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[115])))
	eN = Fn8468(m, dD, oS)
	a = m.M
	if eN == 0 {
		t = oR
		u = dD
		goto c
	}
	Ir = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[55])))
	It = m.Env.PyDict_SetItem(m, Is, oS, eN)
	a = m.M
	if It < 0 {
		H = oR
		I = dD
		J = eN
		goto f
	}
	oT = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < oT {
		goto ce
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = oU
	if oU != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
ce:
	oV = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < oV {
		goto cf
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = oW
	if oW != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
cf:
	oX = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Iu
	Iv = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[118])))
	dE = Fn8467(m, Iv, b+48, 1)
	a = m.M
	if dE == 0 {
		d = 1
		e = 24
		goto a
	}
	oY = 24
	Iw = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[117])))
	eO = Fn8468(m, dE, oZ)
	a = m.M
	if eO == 0 {
		t = oY
		u = dE
		goto c
	}
	Ix = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[55])))
	Iz = m.Env.PyDict_SetItem(m, Iy, oZ, eO)
	a = m.M
	if Iz < 0 {
		H = oY
		I = dE
		J = eO
		goto f
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < o0 {
		goto cg
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = o1
	if o1 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
cg:
	o2 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < o2 {
		goto ch
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = o3
	if o3 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
ch:
	il = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IA
	IB = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = IB
	IC = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = IC
	ID = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[122])))
	aX = Fn8467(m, ID, b+48, 3)
	a = m.M
	if aX == 0 {
		d = 1
		e = 25
		goto a
	}
	jF = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[121])))
	o5 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[120])))
	eP = 25
	o6 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[119])))
	eQ = Fn8468(m, aX, o6)
	a = m.M
	if eQ == 0 {
		t = eP
		u = aX
		goto c
	}
	o7 = 0
	IE = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[55])))
	IG = m.Env.PyDict_SetItem(m, IF, o6, eQ)
	a = m.M
	if IG < o7 {
		S = eP
		T = aX
		U = eQ
		V = o7
		goto g
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < o8 {
		goto ci
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = o9
	if o9 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
ci:
	eR = Fn8468(m, aX, o5)
	a = m.M
	if eR == 0 {
		t = eP
		u = aX
		goto c
	}
	pa = 0
	IH = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[55])))
	IJ = m.Env.PyDict_SetItem(m, II, o5, eR)
	a = m.M
	if IJ < pa {
		S = eP
		T = aX
		U = eR
		V = pa
		goto g
	}
	pb = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < pb {
		goto cj
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = pc
	if pc != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
cj:
	eS = Fn8468(m, aX, o4)
	a = m.M
	if eS == 0 {
		t = eP
		u = aX
		goto c
	}
	IK = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[55])))
	IM = m.Env.PyDict_SetItem(m, IL, o4, eS)
	a = m.M
	if IM < 0 {
		H = eP
		I = aX
		J = eS
		goto f
	}
	pd = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < pd {
		goto ck
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = pe
	if pe != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
ck:
	pf = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < pf {
		goto cl
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = pg
	if pg != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cl:
	fs = m.G1
	IN = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IN
	IO = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = IO
	IP = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = IP
	adt = *(*int64)(unsafe.Add(a, uint32(fs)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = adt
	IQ = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[127])))
	X = Fn8467(m, IQ, b+48, 5)
	a = m.M
	if X == 0 {
		d = 1
		e = 26
		goto a
	}
	ft = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[128])))
	pi = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[126])))
	pj = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[125])))
	pk = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[124])))
	bK = 26
	pl = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[123])))
	eT = Fn8468(m, X, pl)
	a = m.M
	if eT == 0 {
		t = bK
		u = X
		goto c
	}
	pm = 0
	IR = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[55])))
	IT = m.Env.PyDict_SetItem(m, IS, pl, eT)
	a = m.M
	if IT < pm {
		S = bK
		T = X
		U = eT
		V = pm
		goto g
	}
	pn = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < pn {
		goto cm
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = po
	if po != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
cm:
	eU = Fn8468(m, X, pk)
	a = m.M
	if eU == 0 {
		t = bK
		u = X
		goto c
	}
	pp = 0
	IU = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[55])))
	IW = m.Env.PyDict_SetItem(m, IV, pk, eU)
	a = m.M
	if IW < pp {
		S = bK
		T = X
		U = eU
		V = pp
		goto g
	}
	pq = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < pq {
		goto cn
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = pr
	if pr != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
cn:
	eV = Fn8468(m, X, pj)
	a = m.M
	if eV == 0 {
		t = bK
		u = X
		goto c
	}
	ps = 0
	IX = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[55])))
	IZ = m.Env.PyDict_SetItem(m, IY, pj, eV)
	a = m.M
	if IZ < ps {
		S = bK
		T = X
		U = eV
		V = ps
		goto g
	}
	pt = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < pt {
		goto co
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = pu
	if pu != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
co:
	eW = Fn8468(m, X, pi)
	a = m.M
	if eW == 0 {
		t = bK
		u = X
		goto c
	}
	pv = 0
	I0 = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[55])))
	I2 = m.Env.PyDict_SetItem(m, I1, pi, eW)
	a = m.M
	if I2 < pv {
		S = bK
		T = X
		U = eW
		V = pv
		goto g
	}
	pw = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < pw {
		goto cp
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = px
	if px != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
cp:
	eX = Fn8468(m, X, ph)
	a = m.M
	if eX == 0 {
		t = bK
		u = X
		goto c
	}
	I3 = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[55])))
	I5 = m.Env.PyDict_SetItem(m, I4, ph, eX)
	a = m.M
	if I5 < 0 {
		H = bK
		I = X
		J = eX
		goto f
	}
	py = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < py {
		goto cq
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = pz
	if pz != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
cq:
	pA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < pA {
		goto cr
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = pB
	if pB != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
cr:
	pC = m.G1
	adu = *(*int64)(unsafe.Add(a, uint32(pC)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = adu
	I6 = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[130])))
	bL = Fn8467(m, I6, b+48, 2)
	a = m.M
	if bL == 0 {
		d = 1
		e = 27
		goto a
	}
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[131])))
	im = 27
	pF = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[129])))
	eY = Fn8468(m, bL, pF)
	a = m.M
	if eY == 0 {
		t = im
		u = bL
		goto c
	}
	pG = 0
	I7 = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[55])))
	I9 = m.Env.PyDict_SetItem(m, I8, pF, eY)
	a = m.M
	if I9 < pG {
		S = im
		T = bL
		U = eY
		V = pG
		goto g
	}
	pH = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < pH {
		goto cs
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = pI
	if pI != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
cs:
	eZ = Fn8468(m, bL, pE)
	a = m.M
	if eZ == 0 {
		t = im
		u = bL
		goto c
	}
	jG = 0
	Ja = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[55])))
	Jc = m.Env.PyDict_SetItem(m, Jb, pE, eZ)
	a = m.M
	if !(jG <= Jc) {
		pJ = 0
		A = im
		B = bL
		C = pJ
		D = eZ
		E = jG
		F = pJ
		goto e
	}
	pK = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < pK {
		goto ct
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = pL
	if pL != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
ct:
	pM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < pM {
		goto cu
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = pN
	if pN != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cu:
	Jd = m.G16
	Je = *(*int32)(unsafe.Add(a, uint32(Jd)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Je
	ae = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ae == 0 {
		d = 1
		e = 30
		goto a
	}
	pO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < pO {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = pO + 1
fC:
	in = 30
	Q = Fn8469(m, ae)
	a = m.M
	if Q == 0 {
		io = 0
		j = in
		i = ae
		k = io
		l = io
		n = io
		o = ae
		p = jG
		q = io
		goto b
	}
	pP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < pP {
		goto cv
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = pQ
	if pQ != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cv:
	pR = 0
	af = Fn8470(m, Q)
	a = m.M
	if af != 0 {
		goto fD
	}
	pS = 0
	ax = in
	ay = ae
	az = pS
	aA = Q
	aB = pR
	aC = pS
k:
	Do = 0
	j = ax
	i = ay
	k = Do
	l = az
	n = aA
	o = Do
	p = aB
	q = aC
	goto b
H:
	D7 = 0
	aM = hC
	aN = hD
	aO = D7
	aP = hE
	aQ = hF
	aR = hG
	aS = D7
	goto l
af:
	D6 = 0
	j = lb
	i = lc
	k = ld
	l = D6
	n = le
	o = lf
	p = D6
	q = lg
	goto b
o:
	D5 = 0
	j = cQ
	i = cR
	k = cS
	l = D5
	n = cT
	o = cU
	p = cV
	q = D5
	goto b
cw:
	D4 = 0
	hC = D3
	hD = D4
	hE = la
	hF = la
	hG = D4
	goto H
cx:
	D2 = 0
	hC = DZ
	hD = D0
	hE = D2
	hF = D1
	hG = D2
	goto H
m:
	DY = 0
	aM = bs
	aN = bt
	aO = DY
	aP = bu
	aQ = bv
	aR = DY
	aS = bw
	goto l
x:
	DX = 0
	cW = d8
	cX = d9
	cY = DX
	cZ = ea
	c0 = DX
	goto E
ag:
	d8 = 47
	d9 = b0
	ea = 0
	goto x
I:
	k9 = 0
	bx = hz
	by = k9
	bz = k9
	bA = hA
	bB = k9
	bC = hB
	goto r
ah:
	i6 = 0
	bx = 70
	by = i6
	bz = i6
	bA = b1
	bB = i6
	bC = i6
	goto r
ai:
	d8 = 89
	d9 = b2
	ea = 0
	goto x
J:
	i5 = 0
	bx = 93
	by = i5
	bz = i5
	bA = a7
	bB = i5
	bC = i5
	goto r
cy:
	d = 1
	e = 111
	goto a
cz:
	d = 1
	e = 113
	goto a
aj:
	d8 = 116
	d9 = b3
	ea = 0
	goto x
cA:
	DW = 0
	cW = DU
	cX = DV
	cY = DW
	cZ = DW
	c0 = y
	goto E
ak:
	DU = 191
	DV = b4
	goto cA
p:
	DT = 0
	bs = cO
	bt = DT
	bu = DT
	bv = cP
	bw = y
	goto m
K:
	DU = 197
	DV = a8
	goto cA
y:
	DS = 0
	aM = 221
	aN = d7
	aO = DS
	aP = h
	aQ = x
	aR = DS
	aS = G
	goto l
t:
	j = 221
	i = ah
	k = R
	l = 0
	n = h
	o = x
	p = dr
	q = G
	goto b
cB:
	aM = 265
	aN = DQ
	aO = 0
	aP = h
	aQ = x
	aR = DR
	aS = G
	goto l
al:
	DQ = 0
	DR = b9
	goto cB
z:
	DP = 0
	j = d1
	i = d2
	k = DP
	l = DP
	n = d3
	o = d4
	p = d5
	q = d6
	goto b
am:
	d1 = 283
	d2 = a9
	d3 = h
	d4 = x
	d5 = k8
	d6 = G
	goto z
cC:
	k7 = 0
	j = DN
	i = DO
	k = k7
	l = k7
	n = h
	o = x
	p = k7
	q = G
	goto b
cD:
	aM = 294
	aN = DL
	aO = 0
	aP = h
	aQ = x
	aR = DM
	aS = G
	goto l
L:
	DL = 0
	DM = ba
	goto cD
cE:
	d1 = 305
	d2 = bO
	d3 = h
	d4 = x
	d5 = DK
	d6 = G
	goto z
cF:
	aM = 313
	aN = DI
	aO = 0
	aP = h
	aQ = x
	aR = DJ
	aS = G
	goto l
cG:
	DI = 0
	DJ = c9
	goto cF
cH:
	DH = 0
	bx = DD
	by = DH
	bz = DH
	bA = DE
	bB = DF
	bC = DG
	goto r
A:
	i4 = 0
	j = d0
	i = f
	k = i4
	l = i4
	n = s
	o = v
	p = i4
	q = i4
	goto b
an:
	DC = 0
	j = is
	i = f
	k = DC
	l = DC
	n = s
	o = v
	p = k6
	q = bb
	goto b
F:
	j = is
	i = f
	k = fj
	l = 0
	n = s
	o = v
	p = a2
	q = bb
	goto b
i:
	DB = 0
	j = aD
	i = aE
	k = aF
	l = DB
	n = aG
	o = aH
	p = aI
	q = DB
	goto b
ao:
	aD = 387
	aE = z
	aF = k5
	aG = K
	aH = be
	aI = g
	goto i
u:
	DA = 0
	j = 387
	i = z
	k = ar
	l = DA
	n = K
	o = be
	p = g
	q = DA
	goto b
cI:
	aD = 413
	aE = z
	aF = Dz
	aG = K
	aH = da
	aI = g
	goto i
M:
	Dy = 0
	j = ht
	i = hu
	k = hv
	l = hw
	n = hx
	o = Dy
	p = hy
	q = Dy
	goto b
cJ:
	ht = Dt
	hu = Du
	hv = Dv
	hw = 0
	hx = Dw
	hy = Dx
	goto M
ap:
	Ds = 0
	j = 417
	i = z
	k = k4
	l = Ds
	n = K
	o = Ds
	p = g
	q = cl
	goto b
X:
	ht = 450
	hu = z
	hv = i3
	hw = bQ
	hx = K
	hy = g
	goto M
N:
	Dr = 0
	j = 477
	i = z
	k = hs
	l = Dr
	n = K
	o = Dr
	p = g
	q = bg
	goto b
aq:
	ht = 480
	hu = z
	hv = k3
	hw = cp
	hx = K
	hy = g
	goto M
cK:
	Dq = 0
	j = 483
	i = z
	k = Dp
	l = Dq
	n = K
	o = Dq
	p = g
	q = db
	goto b
fD:
	jH = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[132])))
	Jf = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[133])))
	Jg = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[134])))
	Y = Fn8471(m, af, Q, pT, pT, Jf, Jg)
	a = m.M
	if Y == 0 {
		jI = 0
		j = in
		i = ae
		k = jI
		l = jI
		n = Q
		o = af
		p = pR
		q = jI
		goto b
	}
	if Q == ae {
		goto fE
	}
	Jh = m.G1
	Ji = m.Env.PyDict_SetItemString(m, Y, Jh+84701, ae)
	a = m.M
	if !(0 <= Ji) {
		jJ = 0
		j = in
		i = ae
		k = Y
		l = jJ
		n = Q
		o = af
		p = jJ
		q = jJ
		goto b
	}
fE:
	pU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < pU {
		goto cL
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = pV
	if pV != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cL:
	pW = 0
	aY = m.Env.PyList_New(m, pW)
	a = m.M
	if aY == 0 {
		hC = 30
		hD = Y
		hE = Q
		hF = af
		hG = pW
		goto H
	}
	e0 = 36
	aZ = m.Env.PyDict_New(m)
	a = m.M
	if aZ == 0 {
		lb = e0
		lc = aY
		ld = Y
		le = Q
		lf = af
		lg = 0
		goto af
	}
	pX = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[135])))
	Jk = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[136])))
	Jl = m.Env.PyDict_SetItem(m, aZ, Jj, Jk)
	a = m.M
	if Jl < 0 {
		cQ = e0
		cR = aY
		cS = Y
		cT = Q
		cU = af
		cV = aZ
		goto o
	}
	pY = m.G1
	Jm = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[137])))
	Jn = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[138])))
	Jo = m.Env.PyDict_SetItem(m, aZ, Jm, Jn)
	a = m.M
	if Jo < 0 {
		cQ = e0
		cR = aY
		cS = Y
		cT = Q
		cU = af
		cV = aZ
		goto o
	}
	pZ = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[139])))
	Jq = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[140])))
	Jr = m.Env.PyDict_SetItem(m, aZ, Jp, Jq)
	a = m.M
	if Jr < 0 {
		cQ = e0
		cR = aY
		cS = Y
		cT = Q
		cU = af
		cV = aZ
		goto o
	}
	fu = m.G1
	jK = 0
	Js = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[141])))
	Jt = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[133])))
	Ju = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[55])))
	Jv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[142])))
	bM = Fn8472(m, fu+806816, jK, Js, jK, Jt, Ju, Jv)
	a = m.M
	if bM == jK {
		cQ = e0
		cR = aY
		cS = Y
		cT = Q
		cU = af
		cV = aZ
		goto o
	}
	Jw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	Jx = m.Env.PyList_Append(m, aY, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+76)) = aZ
	fv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fv {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fv + 1
	if fv == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fv
	if fv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ar:
	Jy = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Jz = m.G11
	JA = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(JA)+uint32(_consts[143])))
	if Jy != Jz {
		goto fF
	}
	JB = m.Env.PyDict_SetItem(m, Y, p0, bM)
	a = m.M
	p1 = JB
fG:
	if 0 <= p1 {
		goto fH
	}
	p2 = 0
	j = e0
	i = aY
	k = Y
	l = p2
	n = Q
	o = af
	p = p2
	q = bM
	goto b
fF:
	JC = m.Env.PyObject_SetItem(m, Y, p0, bM)
	a = m.M
	p1 = JC
	goto fG
fH:
	p3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < p3 {
		goto cM
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = p4
	if p4 != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cM:
	JD = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[132])))
	c1 = Fn8473(m, af, JE, Q, Y)
	a = m.M
	if c1 == 0 {
		lb = 30
		lc = aY
		ld = Y
		le = Q
		lf = af
		lg = 0
		goto af
	}
	JF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c1)
	a = m.M
	Fn8474(m, aY, c1)
	a = m.M
	p5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < p5 {
		goto cN
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = p6
	if p6 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cN:
	p7 = 0
	p8 = m.G1
	JG = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[55])))
	JH = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[132])))
	JI = m.Env.PyDict_SetItem(m, JG, JH, c1)
	a = m.M
	if !(p7 <= JI) {
		aM = 30
		aN = Y
		aO = 0
		aP = Q
		aQ = af
		aR = p7
		aS = c1
		goto l
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < p9 {
		goto cO
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = qa
	if qa != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
cO:
	qb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < qb {
		goto cP
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = qc
	if qc != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cP:
	qd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < qd {
		goto cQ
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = qe
	if qe != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cQ:
	qf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < qf {
		goto cR
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = qg
	if qg != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cR:
	JJ = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[89])))
	e1 = Fn8475(m, JK)
	a = m.M
	if e1 == 0 {
		d = 1
		e = 41
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e1
	al = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if al == 0 {
		hz = 41
		hA = e1
		hB = 0
		goto I
	}
	qh = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < qh {
		goto cS
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = qi
	if qi != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
cS:
	qj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < qj {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = qj + 1
fI:
	ip = 41
	am = Fn8469(m, al)
	a = m.M
	if am == 0 {
		D3 = ip
		la = al
		goto cw
	}
	qk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < qk {
		goto cT
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ql
	if ql != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cT:
	a0 = Fn8470(m, am)
	a = m.M
	if a0 == 0 {
		DZ = ip
		D0 = am
		D1 = al
		goto cx
	}
	qm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[144])))
	JL = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[133])))
	O = Fn8471(m, a0, am, qn, qn, JL, 0)
	a = m.M
	if O == 0 {
		hC = ip
		hD = am
		hE = a0
		hF = al
		hG = 0
		goto H
	}
	if am == al {
		goto fJ
	}
	JM = m.G1
	JN = m.Env.PyDict_SetItemString(m, O, JM+84701, al)
	a = m.M
	if JN < 0 {
		bs = ip
		bt = am
		bu = a0
		bv = al
		bw = O
		goto m
	}
fJ:
	qo = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < qo {
		goto cU
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = qp
	if qp != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cU:
	JO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	JP = m.G11
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[61])))
	qs = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[145])))
	if JO != JP {
		goto fK
	}
	JQ = m.Env.PyDict_SetItem(m, O, qs, qr)
	a = m.M
	qt = JQ
fL:
	qu = 0
	if qu <= qt {
		goto fM
	}
	bx = 42
	by = am
	bz = 0
	bA = a0
	bB = qu
	bC = O
	goto r
fK:
	JR = m.Env.PyObject_SetItem(m, O, qs, qr)
	a = m.M
	qt = JR
	goto fL
fM:
	JS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	JT = m.G11
	qv = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[62])))
	qx = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[146])))
	if JS != JT {
		goto fN
	}
	JU = m.Env.PyDict_SetItem(m, O, qx, qw)
	a = m.M
	qy = JU
fO:
	qz = 0
	if qz <= qy {
		goto fP
	}
	bx = 43
	by = am
	bz = 0
	bA = a0
	bB = qz
	bC = O
	goto r
fN:
	JV = m.Env.PyObject_SetItem(m, O, qx, qw)
	a = m.M
	qy = JV
	goto fO
fP:
	JW = *(*int32)(unsafe.Add(a, uint32(O)+4))
	JX = m.G11
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[63])))
	qC = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[147])))
	if JW != JX {
		goto fQ
	}
	JY = m.Env.PyDict_SetItem(m, O, qC, qB)
	a = m.M
	qD = JY
fR:
	jL = 0
	if jL <= qD {
		goto fS
	}
	bx = 44
	by = am
	bz = 0
	bA = a0
	bB = jL
	bC = O
	goto r
fQ:
	JZ = m.Env.PyObject_SetItem(m, O, qC, qB)
	a = m.M
	qD = JZ
	goto fR
fS:
	J0 = m.G1
	J1 = *(*int32)(unsafe.Add(a, uint32(J0)+uint32(_consts[144])))
	dF = Fn8473(m, a0, J1, am, O)
	a = m.M
	if dF == 0 {
		bx = 41
		by = am
		bz = 0
		bA = a0
		bB = jL
		bC = O
		goto r
	}
	J2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
	a = m.M
	qE = 0
	qF = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[55])))
	J4 = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[144])))
	J5 = m.Env.PyDict_SetItem(m, J3, J4, dF)
	a = m.M
	if !(qE <= J5) {
		aM = 41
		aN = am
		aO = 0
		aP = a0
		aQ = dF
		aR = qE
		aS = O
		goto l
	}
	qG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < qG {
		goto cV
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = qH
	if qH != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
cV:
	qI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < qI {
		goto cW
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = qJ
	if qJ != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cW:
	qK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < qK {
		goto cX
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = qL
	if qL != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cX:
	qM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qM {
		goto cY
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qN
	if qN != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cY:
	b0 = m.Env.PyDict_New(m)
	a = m.M
	if b0 == 0 {
		d = 1
		e = 47
		goto a
	}
	qO = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[148])))
	J7 = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[149])))
	J8 = m.Env.PyDict_SetItem(m, b0, J6, J7)
	a = m.M
	if J8 < 0 {
		goto ag
	}
	qP = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[139])))
	Ka = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[123])))
	Kb = m.Env.PyDict_SetItem(m, b0, J9, Ka)
	a = m.M
	if Kb < 0 {
		goto ag
	}
	fw = m.G1
	jM = 0
	Kc = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[150])))
	Kd = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[133])))
	Ke = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[55])))
	Kf = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[151])))
	c2 = Fn8472(m, fw+806832, jM, Kc, jM, Kd, Ke, Kf)
	a = m.M
	if c2 == jM {
		goto ag
	}
	Kg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+76)) = b0
	fx = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fx {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fx + 1
	if fx == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fx
	if fx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
as:
	qQ = 0
	qR = m.G1
	Kh = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[55])))
	Ki = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[150])))
	Kj = m.Env.PyDict_SetItem(m, Kh, Ki, c2)
	a = m.M
	if !(qQ <= Kj) {
		hz = 47
		hA = c2
		hB = qQ
		goto I
	}
	qS = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < qS {
		goto cZ
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = qT
	if qT != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
cZ:
	b1 = m.Env.PyDict_New(m)
	a = m.M
	if b1 == 0 {
		d = 1
		e = 70
		goto a
	}
	qU = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[148])))
	Kl = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[152])))
	Km = m.Env.PyDict_SetItem(m, b1, Kk, Kl)
	a = m.M
	if Km < 0 {
		goto ah
	}
	qV = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[139])))
	Ko = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[123])))
	Kp = m.Env.PyDict_SetItem(m, b1, Kn, Ko)
	a = m.M
	if Kp < 0 {
		goto ah
	}
	fy = m.G1
	jN = 0
	Kq = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[153])))
	Kr = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[133])))
	Ks = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[55])))
	Kt = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[154])))
	c3 = Fn8472(m, fy+806848, jN, Kq, jN, Kr, Ks, Kt)
	a = m.M
	if c3 == jN {
		goto ah
	}
	Ku = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+76)) = b1
	fz = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fz {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fz + 1
	if fz == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fz
	if fz != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
at:
	qW = 0
	qX = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[55])))
	Kw = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[153])))
	Kx = m.Env.PyDict_SetItem(m, Kv, Kw, c3)
	a = m.M
	if !(qW <= Kx) {
		d8 = 70
		d9 = c3
		ea = qW
		goto x
	}
	qY = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < qY {
		goto c0
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = qZ
	if qZ != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
c0:
	b2 = m.Env.PyDict_New(m)
	a = m.M
	if b2 == 0 {
		d = 1
		e = 89
		goto a
	}
	q0 = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[155])))
	Kz = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[156])))
	KA = m.Env.PyDict_SetItem(m, b2, Ky, Kz)
	a = m.M
	if KA < 0 {
		goto ai
	}
	q1 = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[139])))
	KC = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[136])))
	KD = m.Env.PyDict_SetItem(m, b2, KB, KC)
	a = m.M
	if KD < 0 {
		goto ai
	}
	fA = m.G1
	jO = 0
	KE = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[157])))
	KF = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[133])))
	KG = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[55])))
	KH = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[158])))
	c4 = Fn8472(m, fA+806864, jO, KE, jO, KF, KG, KH)
	a = m.M
	if c4 == jO {
		goto ai
	}
	KI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+76)) = b2
	fB = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fB {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fB + 1
	if fB == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fB
	if fB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
au:
	q2 = 0
	q3 = m.G1
	KJ = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[55])))
	KK = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[157])))
	KL = m.Env.PyDict_SetItem(m, KJ, KK, c4)
	a = m.M
	if !(q2 <= KL) {
		hz = 89
		hA = c4
		hB = q2
		goto I
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < q4 {
		goto c1
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = q5
	if q5 != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
c1:
	a7 = m.Env.PyDict_New(m)
	a = m.M
	if a7 == 0 {
		d = 1
		e = 93
		goto a
	}
	q6 = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[159])))
	KN = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[136])))
	KO = m.Env.PyDict_SetItem(m, a7, KM, KN)
	a = m.M
	if KO < 0 {
		goto J
	}
	q7 = m.G1
	KP = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[160])))
	KQ = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[161])))
	KR = m.Env.PyDict_SetItem(m, a7, KP, KQ)
	a = m.M
	if KR < 0 {
		goto J
	}
	q8 = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[137])))
	KT = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[162])))
	KU = m.Env.PyDict_SetItem(m, a7, KS, KT)
	a = m.M
	if KU < 0 {
		goto J
	}
	q9 = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[139])))
	KW = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[163])))
	KX = m.Env.PyDict_SetItem(m, a7, KV, KW)
	a = m.M
	if KX < 0 {
		goto J
	}
	fC = m.G1
	jP = 0
	KY = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[164])))
	KZ = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[133])))
	K0 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[55])))
	K1 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[165])))
	c5 = Fn8472(m, fC+806880, jP, KY, jP, KZ, K0, K1)
	a = m.M
	if c5 == jP {
		goto J
	}
	K2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+76)) = a7
	fD = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = fD + 1
	if fD == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = fD
	if fD != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
av:
	ra = 0
	rb = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[55])))
	K4 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[164])))
	K5 = m.Env.PyDict_SetItem(m, K3, K4, c5)
	a = m.M
	if !(ra <= K5) {
		d8 = 93
		d9 = c5
		ea = ra
		goto x
	}
	rc = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < rc {
		goto c2
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = rd
	if rd != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
c2:
	K6 = m.G1
	K7 = *(*int32)(unsafe.Add(a, uint32(K6)+uint32(_consts[76])))
	c6 = Fn8475(m, K7)
	a = m.M
	if c6 == 0 {
		goto cy
	}
	K8 = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(K8)+uint32(_consts[166])))
	K9 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	rf = *(*int32)(unsafe.Add(a, uint32(K9)+72))
	if rf == 0 {
		goto fT
	}
	La = m.T0[rf].(func(*base.Module, int32, int32) int32)(m, c6, re)
	a = m.M
	e2 = La
fU:
	if e2 != 0 {
		goto fV
	}
	bD = 111
	bE = 0
	bF = c6
	goto s
fT:
	Lb = m.Env.PyObject_GetAttr(m, c6, re)
	a = m.M
	e2 = Lb
	goto fU
fV:
	rg = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < rg {
		goto c3
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = rh
	if rh != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
c3:
	ri = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ri
	Lc = m.G1
	Ld = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ld
	e3 = Fn8476(m, e2, b+52, -2147483647, ri)
	a = m.M
	rj = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < rj {
		goto c4
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = rk
	if rk != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
c4:
	if e3 == 0 {
		goto cy
	}
	rl = 0
	rm = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[55])))
	Lf = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[168])))
	Lg = m.Env.PyDict_SetItem(m, Le, Lf, e3)
	a = m.M
	if !(rl <= Lg) {
		d8 = 111
		d9 = e3
		ea = rl
		goto x
	}
	rn = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < rn {
		goto c5
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = ro
	if ro != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
c5:
	Lh = m.G1
	Li = *(*int32)(unsafe.Add(a, uint32(Lh)+uint32(_consts[76])))
	c7 = Fn8475(m, Li)
	a = m.M
	if c7 == 0 {
		goto cz
	}
	Lj = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(Lj)+uint32(_consts[166])))
	Lk = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	rq = *(*int32)(unsafe.Add(a, uint32(Lk)+72))
	if rq == 0 {
		goto fW
	}
	Ll = m.T0[rq].(func(*base.Module, int32, int32) int32)(m, c7, rp)
	a = m.M
	e4 = Ll
fX:
	if e4 != 0 {
		goto fY
	}
	hz = 113
	hA = c7
	hB = 0
	goto I
fW:
	Lm = m.Env.PyObject_GetAttr(m, c7, rp)
	a = m.M
	e4 = Lm
	goto fX
fY:
	rr = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < rr {
		goto c6
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = rs
	if rs != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
c6:
	rt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rt
	Ln = m.G1
	Lo = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Lo
	e5 = Fn8476(m, e4, b+52, -2147483647, rt)
	a = m.M
	ru = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < ru {
		goto c7
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = rv
	if rv != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
c7:
	if e5 == 0 {
		goto cz
	}
	rw = 0
	rx = m.G1
	Lp = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[55])))
	Lq = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[170])))
	Lr = m.Env.PyDict_SetItem(m, Lp, Lq, e5)
	a = m.M
	if !(rw <= Lr) {
		d8 = 113
		d9 = e5
		ea = rw
		goto x
	}
	ry = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < ry {
		goto c8
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = rz
	if rz != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
c8:
	b3 = m.Env.PyDict_New(m)
	a = m.M
	if b3 == 0 {
		d = 1
		e = 116
		goto a
	}
	rA = m.G1
	Ls = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[159])))
	Lt = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[136])))
	Lu = m.Env.PyDict_SetItem(m, b3, Ls, Lt)
	a = m.M
	if Lu < 0 {
		goto aj
	}
	rB = m.G1
	Lv = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[139])))
	Lw = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[171])))
	Lx = m.Env.PyDict_SetItem(m, b3, Lv, Lw)
	a = m.M
	if Lx < 0 {
		goto aj
	}
	fE = m.G1
	jQ = 0
	Ly = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[172])))
	Lz = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[133])))
	LA = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[55])))
	LB = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[173])))
	c8 = Fn8472(m, fE+806896, jQ, Ly, jQ, Lz, LA, LB)
	a = m.M
	if c8 == jQ {
		goto aj
	}
	LC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+76)) = b3
	fF = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fF {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fF + 1
	if fF == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fF
	if fF != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aw:
	rC = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[55])))
	LE = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[172])))
	LF = m.Env.PyDict_SetItem(m, LD, LE, c8)
	a = m.M
	if !(0 <= LF) {
		bD = 116
		bE = 0
		bF = c8
		goto s
	}
	rD = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < rD {
		goto c9
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = rE
	if rE != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
c9:
	rF = 0
	jR = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[58])))
	rG = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[174])))
	LH = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[133])))
	y = Fn8471(m, rF, LG, rG, rG, LH, rF)
	a = m.M
	if y == 0 {
		d = 1
		e = 190
		goto a
	}
	b4 = m.Env.PyDict_New(m)
	a = m.M
	if b4 == 0 {
		bD = 191
		bE = 0
		bF = y
		goto s
	}
	rH = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[175])))
	LJ = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[126])))
	LK = m.Env.PyDict_SetItem(m, b4, LI, LJ)
	a = m.M
	if LK < 0 {
		goto ak
	}
	rI = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[139])))
	LM = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[176])))
	LN = m.Env.PyDict_SetItem(m, b4, LL, LM)
	a = m.M
	if LN < 0 {
		goto ak
	}
	fG = m.G1
	jS = 0
	LO = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[177])))
	LP = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[133])))
	LQ = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[55])))
	LR = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[178])))
	b5 = Fn8472(m, fG+806912, jS, LO, jS, LP, LQ, LR)
	a = m.M
	if b5 == jS {
		goto ak
	}
	LS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+76)) = b4
	fH = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fH {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fH + 1
	if fH == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fH
	if fH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ax:
	LT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	LU = m.G11
	LV = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[179])))
	if LT != LU {
		goto fZ
	}
	LW = m.Env.PyDict_SetItem(m, y, rJ, b5)
	a = m.M
	rK = LW
f0:
	rL = 0
	if rL <= rK {
		goto f1
	}
	bs = 191
	bt = 0
	bu = rL
	bv = b5
	bw = y
	goto m
fZ:
	LX = m.Env.PyObject_SetItem(m, y, rJ, b5)
	a = m.M
	rK = LX
	goto f0
f1:
	rM = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < rM {
		goto da
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = rN
	if rN != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
da:
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 == 0 {
		bD = 194
		bE = 0
		bF = y
		goto s
	}
	iq = 194
	rO = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[135])))
	LZ = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[136])))
	L0 = m.Env.PyDict_SetItem(m, a1, LY, LZ)
	a = m.M
	if L0 < 0 {
		cO = iq
		cP = a1
		goto p
	}
	rP = m.G1
	L3 = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[137])))
	L5 = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[92])))
	L7 = m.Env.PyDict_SetItem(m, a1, L3, L5)
	a = m.M
	if L7 < 0 {
		cO = iq
		cP = a1
		goto p
	}
	rQ = m.G1
	Ma = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[139])))
	Mb = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[108])))
	Mc = m.Env.PyDict_SetItem(m, a1, Ma, Mb)
	a = m.M
	if Mc < 0 {
		cO = iq
		cP = a1
		goto p
	}
	fI = m.G1
	jT = 0
	Md = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[180])))
	Me = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[133])))
	Mf = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[55])))
	Mg = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[181])))
	b6 = Fn8472(m, fI+806928, jT, Md, jT, Me, Mf, Mg)
	a = m.M
	if b6 == jT {
		cO = iq
		cP = a1
		goto p
	}
	Mh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+76)) = a1
	fJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fJ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fJ + 1
	if fJ == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fJ
	if fJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ay:
	Mi = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Mj = m.G11
	Mk = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[182])))
	if Mi != Mj {
		goto f2
	}
	Ml = m.Env.PyDict_SetItem(m, y, rR, b6)
	a = m.M
	rS = Ml
f3:
	rT = 0
	if rT <= rS {
		goto f4
	}
	cW = 194
	cX = b6
	cY = 0
	cZ = rT
	c0 = y
	goto E
f2:
	Mm = m.Env.PyObject_SetItem(m, y, rR, b6)
	a = m.M
	rS = Mm
	goto f3
f4:
	rU = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < rU {
		goto db
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = rV
	if rV != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
db:
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 == 0 {
		bD = 197
		bE = 0
		bF = y
		goto s
	}
	rW = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[175])))
	Mo = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[126])))
	Mp = m.Env.PyDict_SetItem(m, a8, Mn, Mo)
	a = m.M
	if Mp < 0 {
		goto K
	}
	rX = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[183])))
	Mr = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[125])))
	Ms = m.Env.PyDict_SetItem(m, a8, Mq, Mr)
	a = m.M
	if Ms < 0 {
		goto K
	}
	rY = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[184])))
	Mu = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[128])))
	Mv = m.Env.PyDict_SetItem(m, a8, Mt, Mu)
	a = m.M
	if Mv < 0 {
		goto K
	}
	rZ = m.G1
	Mw = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[139])))
	Mx = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[140])))
	My = m.Env.PyDict_SetItem(m, a8, Mw, Mx)
	a = m.M
	if My < 0 {
		goto K
	}
	fK = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[185])))
	r0 = 0
	MA = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[133])))
	MB = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[55])))
	MC = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[186])))
	b7 = Fn8472(m, fK+806944, 8, Mz, r0, MA, MB, MC)
	a = m.M
	if b7 == r0 {
		goto K
	}
	MD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+76)) = a8
	fL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fL + 1
	if fL == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fL
	if fL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
az:
	ME = *(*int32)(unsafe.Add(a, uint32(y)+4))
	MF = m.G11
	MG = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(MG)+uint32(_consts[187])))
	if ME != MF {
		goto f5
	}
	MH = m.Env.PyDict_SetItem(m, y, r1, b7)
	a = m.M
	r2 = MH
f6:
	r3 = 0
	if r3 <= r2 {
		goto f7
	}
	bs = 197
	bt = 0
	bu = r3
	bv = b7
	bw = y
	goto m
f5:
	MI = m.Env.PyObject_SetItem(m, y, r1, b7)
	a = m.M
	r2 = MI
	goto f6
f7:
	r4 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < r4 {
		goto dc
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = r5
	if r5 != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
dc:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		bD = 200
		bE = 0
		bF = y
		goto s
	}
	fM = 200
	r6 = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[175])))
	MK = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[126])))
	ML = m.Env.PyDict_SetItem(m, ap, MJ, MK)
	a = m.M
	if ML < 0 {
		cO = fM
		cP = ap
		goto p
	}
	r7 = m.G1
	MM = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[183])))
	MN = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[125])))
	MO = m.Env.PyDict_SetItem(m, ap, MM, MN)
	a = m.M
	if MO < 0 {
		cO = fM
		cP = ap
		goto p
	}
	r8 = m.G1
	MP = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[184])))
	MQ = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[128])))
	MR = m.Env.PyDict_SetItem(m, ap, MP, MQ)
	a = m.M
	if MR < 0 {
		cO = fM
		cP = ap
		goto p
	}
	r9 = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[139])))
	MT = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[140])))
	MU = m.Env.PyDict_SetItem(m, ap, MS, MT)
	a = m.M
	if MU < 0 {
		cO = fM
		cP = ap
		goto p
	}
	fN = m.G1
	MV = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[188])))
	sa = 0
	MW = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[133])))
	MX = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[55])))
	MY = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[189])))
	b8 = Fn8472(m, fN+806960, 8, MV, sa, MW, MX, MY)
	a = m.M
	if b8 == sa {
		cO = fM
		cP = ap
		goto p
	}
	MZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+76)) = ap
	fO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fO {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = fO + 1
	if fO == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = fO
	if fO != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aA:
	M0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	M1 = m.G11
	M2 = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(M2)+uint32(_consts[190])))
	if M0 != M1 {
		goto f8
	}
	M3 = m.Env.PyDict_SetItem(m, y, sb, b8)
	a = m.M
	sc = M3
f9:
	sd = 0
	if sd <= sc {
		goto ga
	}
	cW = 200
	cX = b8
	cY = 0
	cZ = sd
	c0 = y
	goto E
f8:
	M4 = m.Env.PyObject_SetItem(m, y, sb, b8)
	a = m.M
	sc = M4
	goto f9
ga:
	se = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < se {
		goto dd
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = sf
	if sf != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
dd:
	sg = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[58])))
	M6 = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[174])))
	M7 = m.G8
	dG = Fn8473(m, M7, M6, M5, y)
	a = m.M
	if dG == 0 {
		bD = 190
		bE = 0
		bF = y
		goto s
	}
	M8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dG)
	a = m.M
	sh = 0
	si = m.G1
	M9 = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[55])))
	Na = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[174])))
	Nb = m.Env.PyDict_SetItem(m, M9, Na, dG)
	a = m.M
	if !(sh <= Nb) {
		cW = 190
		cX = dG
		cY = 0
		cZ = sh
		c0 = y
		goto E
	}
	sj = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < sj {
		goto de
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = sk
	if sk != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
de:
	sl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < sl {
		goto df
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = sm
	if sm != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
df:
	Nc = m.G1
	Nd = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[174])))
	e6 = Fn8475(m, Nd)
	a = m.M
	if e6 == 0 {
		d = 1
		e = 220
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e6
	ag = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ag == 0 {
		bD = 220
		bE = 0
		bF = e6
		goto s
	}
	sn = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < sn {
		goto dg
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = so
	if so != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
dg:
	sp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < sp {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = sp + 1
gb:
	x = Fn8469(m, ag)
	a = m.M
	if x == 0 {
		sq = 0
		cW = 220
		cX = ag
		cY = sq
		cZ = sq
		c0 = ag
		goto E
	}
	sr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < sr {
		goto dh
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ss
	if ss != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
dh:
	ir = 220
	G = Fn8470(m, x)
	a = m.M
	if G == 0 {
		DZ = ir
		D0 = ag
		D1 = x
		goto cx
	}
	st = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[191])))
	Ne = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[133])))
	h = Fn8471(m, G, x, su, su, Ne, 0)
	a = m.M
	if h == 0 {
		bs = ir
		bt = ag
		bu = 0
		bv = x
		bw = G
		goto m
	}
	if x == ag {
		goto gc
	}
	Nf = m.G1
	Ng = m.Env.PyDict_SetItemString(m, h, Nf+84701, ag)
	a = m.M
	if Ng < 0 {
		bs = ir
		bt = ag
		bu = h
		bv = x
		bw = G
		goto m
	}
gc:
	sv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < sv {
		goto di
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = sw
	if sw != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
di:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		d7 = 0
		goto y
	}
	Nh = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(Nh)+uint32(_consts[192])))
	Nj = m.G5
	Nk = m.Env.PyDict_SetItem(m, R, Ni, Nj)
	a = m.M
	if Nk < 0 {
		d7 = R
		goto y
	}
	Nl = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(Nl)+uint32(_consts[135])))
	Nn = m.G5
	No = m.Env.PyDict_SetItem(m, R, Nm, Nn)
	a = m.M
	if No < 0 {
		d7 = R
		goto y
	}
	Np = m.G1
	Nq = *(*int32)(unsafe.Add(a, uint32(Np)+uint32(_consts[193])))
	Nr = m.G9
	Ns = m.Env.PyDict_SetItem(m, R, Nq, Nr)
	a = m.M
	if Ns < 0 {
		d7 = R
		goto y
	}
	Nt = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[194])))
	Nv = m.G5
	Nw = m.Env.PyDict_SetItem(m, R, Nu, Nv)
	a = m.M
	if Nw < 0 {
		d7 = R
		goto y
	}
	Nx = m.G1
	Ny = *(*int32)(unsafe.Add(a, uint32(Nx)+uint32(_consts[195])))
	Nz = m.G5
	NA = m.Env.PyDict_SetItem(m, R, Ny, Nz)
	a = m.M
	if NA < 0 {
		d7 = R
		goto y
	}
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		d7 = R
		goto y
	}
	sx = 0
	sy = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[159])))
	NC = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[136])))
	ND = m.Env.PyDict_SetItem(m, ah, NB, NC)
	a = m.M
	if ND < sx {
		dr = sx
		goto t
	}
	sz = 0
	sA = m.G1
	NE = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[155])))
	NF = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[156])))
	NG = m.Env.PyDict_SetItem(m, ah, NE, NF)
	a = m.M
	if NG < sz {
		dr = sz
		goto t
	}
	sB = 0
	sC = m.G1
	NH = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[192])))
	NI = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[196])))
	NJ = m.Env.PyDict_SetItem(m, ah, NH, NI)
	a = m.M
	if NJ < sB {
		dr = sB
		goto t
	}
	sD = 0
	sE = m.G1
	NK = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[135])))
	NL = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[197])))
	NM = m.Env.PyDict_SetItem(m, ah, NK, NL)
	a = m.M
	if NM < sD {
		dr = sD
		goto t
	}
	sF = 0
	sG = m.G1
	NN = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[193])))
	NO = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[198])))
	NP = m.Env.PyDict_SetItem(m, ah, NN, NO)
	a = m.M
	if NP < sF {
		dr = sF
		goto t
	}
	sH = 0
	sI = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[194])))
	NR = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[199])))
	NS = m.Env.PyDict_SetItem(m, ah, NQ, NR)
	a = m.M
	if NS < sH {
		dr = sH
		goto t
	}
	sJ = 0
	sK = m.G1
	NT = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[195])))
	NU = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[200])))
	NV = m.Env.PyDict_SetItem(m, ah, NT, NU)
	a = m.M
	if NV < sJ {
		dr = sJ
		goto t
	}
	sL = 0
	sM = m.G1
	NW = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[139])))
	NX = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[140])))
	NY = m.Env.PyDict_SetItem(m, ah, NW, NX)
	a = m.M
	if NY < sL {
		dr = sL
		goto t
	}
	fP = m.G1
	sN = 0
	NZ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[201])))
	N0 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[133])))
	N1 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[55])))
	N2 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[202])))
	bN = Fn8472(m, fP+806976, sN, NZ, sN, N0, N1, N2)
	a = m.M
	if bN == 0 {
		lb = 221
		lc = ah
		ld = R
		le = h
		lf = x
		lg = G
		goto af
	}
	N3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+68)) = R
	sO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < sO {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = sO + 1
gd:
	*(*int32)(unsafe.Add(a, uint32(bN)+76)) = ah
	sP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < sP {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = sP + 1
ge:
	sQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < sQ {
		goto dj
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = sR
	if sR != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
dj:
	sS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < sS {
		goto dk
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = sT
	if sT != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
dk:
	N4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N5 = m.G11
	N6 = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[143])))
	if N4 != N5 {
		goto gf
	}
	N7 = m.Env.PyDict_SetItem(m, h, sU, bN)
	a = m.M
	sV = N7
gg:
	sW = 0
	if sW <= sV {
		goto gh
	}
	aM = 221
	aN = sW
	aO = 0
	aP = h
	aQ = x
	aR = bN
	aS = G
	goto l
gf:
	N8 = m.Env.PyObject_SetItem(m, h, sU, bN)
	a = m.M
	sV = N8
	goto gg
gh:
	sX = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < sX {
		goto dl
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = sY
	if sY != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
dl:
	b9 = m.Env.PyDict_New(m)
	a = m.M
	if b9 == 0 {
		sZ = 0
		DQ = sZ
		DR = sZ
		goto cB
	}
	s0 = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[175])))
	Oa = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[126])))
	Ob = m.Env.PyDict_SetItem(m, b9, N9, Oa)
	a = m.M
	if Ob < 0 {
		goto al
	}
	s1 = m.G1
	Oc = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[139])))
	Od = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[176])))
	Oe = m.Env.PyDict_SetItem(m, b9, Oc, Od)
	a = m.M
	if Oe < 0 {
		goto al
	}
	fQ = m.G1
	jU = 0
	Of = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[203])))
	Og = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[133])))
	Oh = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[55])))
	Oi = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[204])))
	ca = Fn8472(m, fQ+806992, jU, Of, jU, Og, Oh, Oi)
	a = m.M
	if ca == jU {
		goto al
	}
	Oj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+76)) = b9
	fR = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fR {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fR + 1
	if fR == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fR
	if fR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aB:
	Ok = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Ol = m.G11
	Om = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(Om)+uint32(_consts[179])))
	if Ok != Ol {
		goto gi
	}
	On = m.Env.PyDict_SetItem(m, h, s2, ca)
	a = m.M
	s3 = On
gj:
	s4 = 0
	if s4 <= s3 {
		goto gk
	}
	d1 = 265
	d2 = ca
	d3 = h
	d4 = x
	d5 = s4
	d6 = G
	goto z
gi:
	Oo = m.Env.PyObject_SetItem(m, h, s2, ca)
	a = m.M
	s3 = Oo
	goto gj
gk:
	s5 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < s5 {
		goto dm
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = s6
	if s6 != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
dm:
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		bs = 283
		bt = 0
		bu = h
		bv = x
		bw = G
		goto m
	}
	s7 = 0
	s8 = m.G1
	Op = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[135])))
	Oq = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[136])))
	Or = m.Env.PyDict_SetItem(m, a9, Op, Oq)
	a = m.M
	if Or < s7 {
		k8 = s7
		goto am
	}
	s9 = 0
	ta = m.G1
	Os = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[137])))
	Ot = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[92])))
	Ou = m.Env.PyDict_SetItem(m, a9, Os, Ot)
	a = m.M
	if Ou < s9 {
		k8 = s9
		goto am
	}
	tb = 0
	tc = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[139])))
	Ow = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[108])))
	Ox = m.Env.PyDict_SetItem(m, a9, Ov, Ow)
	a = m.M
	if Ox < tb {
		k8 = tb
		goto am
	}
	fS = m.G1
	td = 0
	Oy = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[205])))
	Oz = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[133])))
	OA = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[55])))
	OB = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[206])))
	cb = Fn8472(m, fS+807008, td, Oy, td, Oz, OA, OB)
	a = m.M
	if cb == 0 {
		DN = 283
		DO = a9
		goto cC
	}
	OC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+76)) = a9
	fT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fT + 1
	if fT == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fT
	if fT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aC:
	OD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	OE = m.G11
	OF = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(OF)+uint32(_consts[182])))
	if OD != OE {
		goto gl
	}
	OG = m.Env.PyDict_SetItem(m, h, te, cb)
	a = m.M
	tf = OG
gm:
	tg = 0
	if tg <= tf {
		goto gn
	}
	aM = 283
	aN = tg
	aO = 0
	aP = h
	aQ = x
	aR = cb
	aS = G
	goto l
gl:
	OH = m.Env.PyObject_SetItem(m, h, te, cb)
	a = m.M
	tf = OH
	goto gm
gn:
	th = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < th {
		goto dn
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ti
	if ti != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
dn:
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba == 0 {
		tj = 0
		DL = tj
		DM = tj
		goto cD
	}
	tk = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[175])))
	OJ = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[126])))
	OK = m.Env.PyDict_SetItem(m, ba, OI, OJ)
	a = m.M
	if OK < 0 {
		goto L
	}
	tl = m.G1
	OL = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[183])))
	OM = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[125])))
	ON = m.Env.PyDict_SetItem(m, ba, OL, OM)
	a = m.M
	if ON < 0 {
		goto L
	}
	tm = m.G1
	OO = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[184])))
	OP = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[128])))
	OQ = m.Env.PyDict_SetItem(m, ba, OO, OP)
	a = m.M
	if OQ < 0 {
		goto L
	}
	tn = m.G1
	OR = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[139])))
	OS = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[140])))
	OT = m.Env.PyDict_SetItem(m, ba, OR, OS)
	a = m.M
	if OT < 0 {
		goto L
	}
	fU = m.G1
	OU = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[207])))
	to = 0
	OV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[133])))
	OW = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[55])))
	OX = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[208])))
	cc = Fn8472(m, fU+807024, 8, OU, to, OV, OW, OX)
	a = m.M
	if cc == to {
		goto L
	}
	OY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+76)) = ba
	fV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fV {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fV + 1
	if fV == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fV
	if fV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aD:
	OZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O0 = m.G11
	O1 = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(O1)+uint32(_consts[187])))
	if OZ != O0 {
		goto gp
	}
	O2 = m.Env.PyDict_SetItem(m, h, tp, cc)
	a = m.M
	tq = O2
gq:
	tr = 0
	if tr <= tq {
		goto gr
	}
	d1 = 294
	d2 = cc
	d3 = h
	d4 = x
	d5 = tr
	d6 = G
	goto z
gp:
	O3 = m.Env.PyObject_SetItem(m, h, tp, cc)
	a = m.M
	tq = O3
	goto gq
gr:
	ts = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ts {
		goto do
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = tt
	if tt != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
do:
	bO = m.Env.PyDict_New(m)
	a = m.M
	if bO == 0 {
		bs = 305
		bt = 0
		bu = h
		bv = x
		bw = G
		goto m
	}
	tu = 0
	tv = m.G1
	O4 = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[209])))
	O5 = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[92])))
	O6 = m.Env.PyDict_SetItem(m, bO, O4, O5)
	a = m.M
	if O6 < tu {
		DK = tu
		goto cE
	}
	tw = 0
	tx = m.G1
	O7 = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[139])))
	O8 = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[198])))
	O9 = m.Env.PyDict_SetItem(m, bO, O7, O8)
	a = m.M
	if O9 < tw {
		DK = tw
		goto cE
	}
	fW = m.G1
	ty = 0
	Pa = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[210])))
	Pb = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[133])))
	Pc = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[55])))
	Pd = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[211])))
	cd = Fn8472(m, fW+807040, ty, Pa, ty, Pb, Pc, Pd)
	a = m.M
	if cd == 0 {
		DN = 305
		DO = bO
		goto cC
	}
	Pe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+76)) = bO
	fX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fX {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fX + 1
	if fX == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fX
	if fX != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aE:
	Pf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Pg = m.G11
	Ph = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[212])))
	if Pf != Pg {
		goto gs
	}
	Pi = m.Env.PyDict_SetItem(m, h, tz, cd)
	a = m.M
	tA = Pi
gt:
	tB = 0
	if tB <= tA {
		goto gu
	}
	aM = 305
	aN = tB
	aO = 0
	aP = h
	aQ = x
	aR = cd
	aS = G
	goto l
gs:
	Pj = m.Env.PyObject_SetItem(m, h, tz, cd)
	a = m.M
	tA = Pj
	goto gt
gu:
	tC = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < tC {
		goto dp
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = tD
	if tD != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
dp:
	c9 = m.Env.PyDict_New(m)
	a = m.M
	if c9 == 0 {
		tE = 0
		DI = tE
		DJ = tE
		goto cF
	}
	tF = m.G1
	Pk = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[139])))
	Pl = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[136])))
	Pm = m.Env.PyDict_SetItem(m, c9, Pk, Pl)
	a = m.M
	if Pm < 0 {
		goto cG
	}
	fY = m.G1
	jV = 0
	Pn = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[213])))
	Po = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[133])))
	Pp = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[55])))
	Pq = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[214])))
	ce = Fn8472(m, fY+807056, jV, Pn, jV, Po, Pp, Pq)
	a = m.M
	if ce == jV {
		goto cG
	}
	Pr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+76)) = c9
	fZ = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fZ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fZ + 1
	if fZ == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fZ
	if fZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aF:
	Ps = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Pt = m.G11
	Pu = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[215])))
	if Ps != Pt {
		goto gv
	}
	Pv = m.Env.PyDict_SetItem(m, h, tG, ce)
	a = m.M
	tH = Pv
gw:
	tI = 0
	if tI <= tH {
		goto gx
	}
	d1 = 313
	d2 = ce
	d3 = h
	d4 = x
	d5 = tI
	d6 = G
	goto z
gv:
	Pw = m.Env.PyObject_SetItem(m, h, tG, ce)
	a = m.M
	tH = Pw
	goto gw
gx:
	tJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < tJ {
		goto dq
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = tK
	if tK != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
dq:
	Px = m.G1
	Py = *(*int32)(unsafe.Add(a, uint32(Px)+uint32(_consts[191])))
	dH = Fn8473(m, G, Py, x, h)
	a = m.M
	if dH == 0 {
		bs = ir
		bt = 0
		bu = h
		bv = x
		bw = G
		goto m
	}
	Pz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dH)
	a = m.M
	tL = 0
	tM = m.G1
	PA = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[55])))
	PB = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[191])))
	PC = m.Env.PyDict_SetItem(m, PA, PB, dH)
	a = m.M
	if !(tL <= PC) {
		d1 = 220
		d2 = dH
		d3 = h
		d4 = x
		d5 = tL
		d6 = G
		goto z
	}
	tN = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < tN {
		goto dr
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = tO
	if tO != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
dr:
	tP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < tP {
		goto ds
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = tQ
	if tQ != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ds:
	tR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < tR {
		goto dt
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = tS
	if tS != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
dt:
	tT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < tT {
		goto du
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = tU
	if tU != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
du:
	PD = m.G1
	PE = *(*int32)(unsafe.Add(a, uint32(PD)+uint32(_consts[174])))
	e7 = Fn8475(m, PE)
	a = m.M
	if e7 == 0 {
		d = 1
		e = 320
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e7
	tV = 320
	ai = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ai == 0 {
		jW = 0
		hC = tV
		hD = jW
		hE = jW
		hF = e7
		hG = jW
		goto H
	}
	tW = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < tW {
		goto dv
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = tX
	if tX != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
dv:
	tY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < tY {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = tY + 1
gy:
	s = Fn8469(m, ai)
	a = m.M
	if s == 0 {
		tZ = 0
		bs = tV
		bt = tZ
		bu = tZ
		bv = ai
		bw = ai
		goto m
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < t0 {
		goto dw
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = t1
	if t1 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dw:
	v = Fn8470(m, s)
	a = m.M
	if v == 0 {
		DD = 320
		DE = s
		DF = 0
		DG = ai
		goto cH
	}
	t2 = 0
	t3 = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[216])))
	PF = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[133])))
	f = Fn8471(m, v, s, t4, t4, PF, t2)
	a = m.M
	if f == 0 {
		bs = 320
		bt = t2
		bu = s
		bv = v
		bw = ai
		goto m
	}
	if s == ai {
		goto gz
	}
	t5 = 0
	PG = m.G1
	PH = m.Env.PyDict_SetItemString(m, f, PG+84701, ai)
	a = m.M
	if !(t5 <= PH) {
		d1 = 320
		d2 = f
		d3 = s
		d4 = v
		d5 = t5
		d6 = ai
		goto z
	}
gz:
	t6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < t6 {
		goto dx
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = t7
	if t7 != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dx:
	is = 321
	bb = m.Env.PyDict_New(m)
	a = m.M
	if bb == 0 {
		d0 = is
		goto A
	}
	t8 = 0
	PI = m.G1
	PJ = *(*int32)(unsafe.Add(a, uint32(PI)+uint32(_consts[135])))
	PK = m.G5
	PL = m.Env.PyDict_SetItem(m, bb, PJ, PK)
	a = m.M
	if PL < t8 {
		k6 = t8
		goto an
	}
	jX = 0
	PM = m.G1
	PN = *(*int32)(unsafe.Add(a, uint32(PM)+uint32(_consts[194])))
	PO = m.G5
	PP = m.Env.PyDict_SetItem(m, bb, PN, PO)
	a = m.M
	if PP < jX {
		k6 = jX
		goto an
	}
	a2 = m.Env.PyDict_New(m)
	a = m.M
	if a2 == 0 {
		k6 = jX
		goto an
	}
	t9 = 0
	ua = m.G1
	PQ = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[159])))
	PR = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[136])))
	PS = m.Env.PyDict_SetItem(m, a2, PQ, PR)
	a = m.M
	if PS < t9 {
		fj = t9
		goto F
	}
	ub = 0
	uc = m.G1
	PT = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[155])))
	PU = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[156])))
	PV = m.Env.PyDict_SetItem(m, a2, PT, PU)
	a = m.M
	if PV < ub {
		fj = ub
		goto F
	}
	ud = 0
	ue = m.G1
	PW = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[135])))
	PX = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[197])))
	PY = m.Env.PyDict_SetItem(m, a2, PW, PX)
	a = m.M
	if PY < ud {
		fj = ud
		goto F
	}
	uf = 0
	ug = m.G1
	PZ = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[194])))
	P0 = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[199])))
	P1 = m.Env.PyDict_SetItem(m, a2, PZ, P0)
	a = m.M
	if P1 < uf {
		fj = uf
		goto F
	}
	uh = 0
	ui = m.G1
	P2 = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[139])))
	P3 = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[140])))
	P4 = m.Env.PyDict_SetItem(m, a2, P2, P3)
	a = m.M
	if P4 < uh {
		fj = uh
		goto F
	}
	it = 0
	f0 = m.G1
	P5 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[217])))
	P6 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[133])))
	P7 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[55])))
	P8 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[218])))
	bP = Fn8472(m, f0+807072, it, P5, it, P6, P7, P8)
	a = m.M
	if bP == it {
		fj = it
		goto F
	}
	P9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+68)) = bb
	uj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < uj {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = uj + 1
gA:
	*(*int32)(unsafe.Add(a, uint32(bP)+76)) = a2
	uk = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < uk {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = uk + 1
gB:
	ul = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ul {
		goto dy
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = um
	if um != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
dy:
	un = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < un {
		goto dz
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = uo
	if uo != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
dz:
	Qa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Qb = m.G11
	Qc = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(Qc)+uint32(_consts[143])))
	if Qa != Qb {
		goto gC
	}
	Qd = m.Env.PyDict_SetItem(m, f, up, bP)
	a = m.M
	uq = Qd
gD:
	if 0 <= uq {
		goto gE
	}
	jY = 0
	j = is
	i = f
	k = bP
	l = jY
	n = s
	o = v
	p = jY
	q = jY
	goto b
gC:
	Qe = m.Env.PyObject_SetItem(m, f, up, bP)
	a = m.M
	uq = Qe
	goto gD
gE:
	ur = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ur {
		goto dA
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = us
	if us != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
dA:
	f1 = 350
	bc = m.Env.PyDict_New(m)
	a = m.M
	if bc == 0 {
		d0 = f1
		goto A
	}
	ut = 0
	uu = m.G1
	Qf = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[175])))
	Qg = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[126])))
	Qh = m.Env.PyDict_SetItem(m, bc, Qf, Qg)
	a = m.M
	if Qh < ut {
		cQ = f1
		cR = f
		cS = bc
		cT = s
		cU = v
		cV = ut
		goto o
	}
	uv = 0
	uw = m.G1
	Qi = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[139])))
	Qj = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[176])))
	Qk = m.Env.PyDict_SetItem(m, bc, Qi, Qj)
	a = m.M
	if Qk < uv {
		cQ = f1
		cR = f
		cS = bc
		cT = s
		cU = v
		cV = uv
		goto o
	}
	iu = 0
	f2 = m.G1
	Ql = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[219])))
	Qm = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[133])))
	Qn = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[55])))
	Qo = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[220])))
	cf = Fn8472(m, f2+807088, iu, Ql, iu, Qm, Qn, Qo)
	a = m.M
	if cf == iu {
		cQ = f1
		cR = f
		cS = bc
		cT = s
		cU = v
		cV = iu
		goto o
	}
	Qp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+76)) = bc
	f3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f3 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = f3 + 1
	if f3 == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = f3
	if f3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aG:
	Qq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Qr = m.G11
	Qs = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(Qs)+uint32(_consts[179])))
	if Qq != Qr {
		goto gF
	}
	Qt = m.Env.PyDict_SetItem(m, f, ux, cf)
	a = m.M
	uy = Qt
gG:
	if 0 <= uy {
		goto gH
	}
	jZ = 0
	j = f1
	i = f
	k = jZ
	l = jZ
	n = s
	o = v
	p = cf
	q = jZ
	goto b
gF:
	Qu = m.Env.PyObject_SetItem(m, f, ux, cf)
	a = m.M
	uy = Qu
	goto gG
gH:
	uz = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < uz {
		goto dB
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = uA
	if uA != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
dB:
	e8 = 365
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		d0 = e8
		goto A
	}
	uB = 0
	uC = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[135])))
	Qw = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[136])))
	Qx = m.Env.PyDict_SetItem(m, a3, Qv, Qw)
	a = m.M
	if Qx < uB {
		cQ = e8
		cR = f
		cS = uB
		cT = s
		cU = v
		cV = a3
		goto o
	}
	uD = 0
	uE = m.G1
	Qy = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[137])))
	Qz = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[92])))
	QA = m.Env.PyDict_SetItem(m, a3, Qy, Qz)
	a = m.M
	if QA < uD {
		cQ = e8
		cR = f
		cS = uD
		cT = s
		cU = v
		cV = a3
		goto o
	}
	uF = 0
	uG = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[139])))
	QC = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[108])))
	QD = m.Env.PyDict_SetItem(m, a3, QB, QC)
	a = m.M
	if QD < uF {
		aD = e8
		aE = f
		aF = uF
		aG = s
		aH = v
		aI = a3
		goto i
	}
	iv = 0
	f4 = m.G1
	QE = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[221])))
	QF = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[133])))
	QG = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[55])))
	QH = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[222])))
	cg = Fn8472(m, f4+807104, iv, QE, iv, QF, QG, QH)
	a = m.M
	if cg == iv {
		aD = e8
		aE = f
		aF = iv
		aG = s
		aH = v
		aI = a3
		goto i
	}
	QI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+76)) = a3
	f5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = f5 + 1
	if f5 == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = f5
	if f5 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aH:
	QJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	QK = m.G11
	QL = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[182])))
	if QJ != QK {
		goto gI
	}
	QM = m.Env.PyDict_SetItem(m, f, uH, cg)
	a = m.M
	uI = QM
gJ:
	if 0 <= uI {
		goto gK
	}
	j0 = 0
	j = e8
	i = f
	k = cg
	l = j0
	n = s
	o = v
	p = j0
	q = j0
	goto b
gI:
	QN = m.Env.PyObject_SetItem(m, f, uH, cg)
	a = m.M
	uI = QN
	goto gJ
gK:
	uJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < uJ {
		goto dC
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = uK
	if uK != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
dC:
	dI = 376
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		d0 = dI
		goto A
	}
	uL = 0
	uM = m.G1
	QO = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[175])))
	QP = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[126])))
	QQ = m.Env.PyDict_SetItem(m, aq, QO, QP)
	a = m.M
	if QQ < uL {
		aD = dI
		aE = f
		aF = aq
		aG = s
		aH = v
		aI = uL
		goto i
	}
	uN = 0
	uO = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[183])))
	QS = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[125])))
	QT = m.Env.PyDict_SetItem(m, aq, QR, QS)
	a = m.M
	if QT < uN {
		aD = dI
		aE = f
		aF = aq
		aG = s
		aH = v
		aI = uN
		goto i
	}
	uP = 0
	uQ = m.G1
	QU = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[184])))
	QV = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[128])))
	QW = m.Env.PyDict_SetItem(m, aq, QU, QV)
	a = m.M
	if QW < uP {
		aD = dI
		aE = f
		aF = aq
		aG = s
		aH = v
		aI = uP
		goto i
	}
	uR = 0
	uS = m.G1
	QX = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[139])))
	QY = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[140])))
	QZ = m.Env.PyDict_SetItem(m, aq, QX, QY)
	a = m.M
	if QZ < uR {
		aD = dI
		aE = f
		aF = aq
		aG = s
		aH = v
		aI = uR
		goto i
	}
	j1 = 0
	f6 = m.G1
	Q0 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[223])))
	Q1 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[133])))
	Q2 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[55])))
	Q3 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[224])))
	ch = Fn8472(m, f6+807120, 8, Q0, j1, Q1, Q2, Q3)
	a = m.M
	if ch == j1 {
		aD = dI
		aE = f
		aF = aq
		aG = s
		aH = v
		aI = j1
		goto i
	}
	Q4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+76)) = aq
	f7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = f7 + 1
	if f7 == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = f7
	if f7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aI:
	Q5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q6 = m.G11
	Q7 = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[187])))
	if Q5 != Q6 {
		goto gL
	}
	Q8 = m.Env.PyDict_SetItem(m, f, uT, ch)
	a = m.M
	uU = Q8
gM:
	if 0 <= uU {
		goto gN
	}
	j2 = 0
	j = dI
	i = f
	k = j2
	l = j2
	n = s
	o = v
	p = ch
	q = j2
	goto b
gL:
	Q9 = m.Env.PyObject_SetItem(m, f, uT, ch)
	a = m.M
	uU = Q9
	goto gM
gN:
	uV = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < uV {
		goto dD
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = uW
	if uW != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
dD:
	f8 = 379
	bd = m.Env.PyDict_New(m)
	a = m.M
	if bd == 0 {
		d0 = f8
		goto A
	}
	uX = 0
	uY = m.G1
	Ra = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[209])))
	Rb = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[92])))
	Rc = m.Env.PyDict_SetItem(m, bd, Ra, Rb)
	a = m.M
	if Rc < uX {
		aD = f8
		aE = f
		aF = uX
		aG = s
		aH = v
		aI = bd
		goto i
	}
	uZ = 0
	u0 = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[139])))
	Re = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[198])))
	Rf = m.Env.PyDict_SetItem(m, bd, Rd, Re)
	a = m.M
	if Rf < uZ {
		aD = f8
		aE = f
		aF = uZ
		aG = s
		aH = v
		aI = bd
		goto i
	}
	iw = 0
	f9 = m.G1
	Rg = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[225])))
	Rh = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[133])))
	Ri = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[55])))
	Rj = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[226])))
	ci = Fn8472(m, f9+807136, iw, Rg, iw, Rh, Ri, Rj)
	a = m.M
	if ci == iw {
		aD = f8
		aE = f
		aF = iw
		aG = s
		aH = v
		aI = bd
		goto i
	}
	Rk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+76)) = bd
	ga = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ga {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ga + 1
	if ga == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ga
	if ga != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aJ:
	Rl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Rm = m.G11
	Rn = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(Rn)+uint32(_consts[212])))
	if Rl != Rm {
		goto gO
	}
	Ro = m.Env.PyDict_SetItem(m, f, u1, ci)
	a = m.M
	u2 = Ro
gP:
	if 0 <= u2 {
		goto gQ
	}
	j3 = 0
	j = f8
	i = f
	k = ci
	l = j3
	n = s
	o = v
	p = j3
	q = j3
	goto b
gO:
	Rp = m.Env.PyObject_SetItem(m, f, u1, ci)
	a = m.M
	u2 = Rp
	goto gP
gQ:
	u3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < u3 {
		goto dE
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = u4
	if u4 != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
dE:
	ix = 382
	cj = m.Env.PyDict_New(m)
	a = m.M
	if cj == 0 {
		d0 = ix
		goto A
	}
	u5 = 0
	u6 = m.G1
	Rq = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[139])))
	Rr = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[136])))
	Rs = m.Env.PyDict_SetItem(m, cj, Rq, Rr)
	a = m.M
	if Rs < u5 {
		aD = ix
		aE = f
		aF = cj
		aG = s
		aH = v
		aI = u5
		goto i
	}
	iy = 0
	gb = m.G1
	Rt = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[227])))
	Ru = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[133])))
	Rv = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[55])))
	Rw = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[228])))
	ck = Fn8472(m, gb+807152, iy, Rt, iy, Ru, Rv, Rw)
	a = m.M
	if ck == iy {
		aD = ix
		aE = f
		aF = cj
		aG = s
		aH = v
		aI = iy
		goto i
	}
	Rx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+76)) = cj
	gc = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gc {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gc + 1
	if gc == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gc
	if gc != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aK:
	Ry = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Rz = m.G11
	RA = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(RA)+uint32(_consts[215])))
	if Ry != Rz {
		goto gR
	}
	RB = m.Env.PyDict_SetItem(m, f, u7, ck)
	a = m.M
	u8 = RB
gS:
	if 0 <= u8 {
		goto gT
	}
	j4 = 0
	j = ix
	i = f
	k = j4
	l = j4
	n = s
	o = v
	p = ck
	q = j4
	goto b
gR:
	RC = m.Env.PyObject_SetItem(m, f, u7, ck)
	a = m.M
	u8 = RC
	goto gS
gT:
	u9 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < u9 {
		goto dF
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = va
	if va != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
dF:
	vb = 320
	RD = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[216])))
	dJ = Fn8473(m, v, RE, s, f)
	a = m.M
	if dJ == 0 {
		d0 = vb
		goto A
	}
	RF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dJ)
	a = m.M
	vc = m.G1
	RG = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[55])))
	RH = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[216])))
	RI = m.Env.PyDict_SetItem(m, RG, RH, dJ)
	a = m.M
	if !(0 <= RI) {
		j5 = 0
		j = vb
		i = f
		k = j5
		l = j5
		n = s
		o = v
		p = dJ
		q = j5
		goto b
	}
	vd = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < vd {
		goto dG
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ve
	if ve != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
dG:
	vf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < vf {
		goto dH
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = vg
	if vg != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
dH:
	vh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < vh {
		goto dI
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = vi
	if vi != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
dI:
	vj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < vj {
		goto dJ
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = vk
	if vk != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
dJ:
	RJ = m.G1
	RK = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[174])))
	e9 = Fn8475(m, RK)
	a = m.M
	if e9 == 0 {
		d = 1
		e = 386
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e9
	an = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if an == 0 {
		hz = 386
		hA = e9
		hB = 0
		goto I
	}
	vl = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < vl {
		goto dK
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = vm
	if vm != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
dK:
	vn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < vn {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = vn + 1
gU:
	z = Fn8469(m, an)
	a = m.M
	if z == 0 {
		D3 = 386
		la = an
		goto cw
	}
	vo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < vo {
		goto dL
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = vp
	if vp != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
dL:
	gd = 386
	K = Fn8470(m, z)
	a = m.M
	if K == 0 {
		j6 = 0
		A = gd
		B = z
		C = j6
		D = an
		E = j6
		F = j6
		goto e
	}
	vq = 0
	vr = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[229])))
	RL = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[133])))
	g = Fn8471(m, K, z, vs, vs, RL, vq)
	a = m.M
	if g == 0 {
		j7 = 0
		j = gd
		i = z
		k = vq
		l = j7
		n = K
		o = an
		p = j7
		q = j7
		goto b
	}
	if z == an {
		goto gV
	}
	vt = 0
	RM = m.G1
	RN = m.Env.PyDict_SetItemString(m, g, RM+84701, an)
	a = m.M
	if RN < vt {
		aD = gd
		aE = z
		aF = vt
		aG = K
		aH = an
		aI = g
		goto i
	}
gV:
	vu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < vu {
		goto dM
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = vv
	if vv != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
dM:
	be = m.Env.PyDict_New(m)
	a = m.M
	if be != 0 {
		goto gW
	}
	dc = 387
	dd = 0
B:
	ax = dc
	ay = z
	az = 0
	aA = K
	aB = g
	aC = dd
	goto k
dN:
	hH = Dm
	hI = P
	hJ = 0
	hK = r
	hL = L
	hM = Dn
	goto W
C:
	Dm = dZ
	Dn = 0
	goto dN
O:
	ht = ke
	hu = P
	hv = hr
	hw = r
	hx = bh
	hy = L
	goto M
dO:
	Dl = 0
	j = iG
	i = P
	k = de
	l = r
	n = Dk
	o = Dl
	p = L
	q = Dl
	goto b
aL:
	ax = kh
	ay = P
	az = r
	aA = k2
	aB = L
	aC = cs
	goto k
Y:
	A = i1
	B = P
	C = r
	D = i2
	E = L
	F = 0
	goto e
v:
	Dj = 0
	j = dl
	i = dm
	k = Dj
	l = dn
	n = do
	o = dp
	p = dq
	q = Dj
	goto b
gX:
	T8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dM)
	a = m.M
	wQ = 0
	wR = m.G1
	T9 = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[55])))
	Ua = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[229])))
	Ub = m.Env.PyDict_SetItem(m, T9, Ua, dM)
	a = m.M
	if wQ <= Ub {
		goto gY
	}
	dl = gd
	dm = z
	dn = dM
	do = K
	dp = wQ
	dq = g
	goto v
gW:
	vw = 0
	RO = m.G1
	RP = *(*int32)(unsafe.Add(a, uint32(RO)+uint32(_consts[194])))
	RQ = m.G5
	RR = m.Env.PyDict_SetItem(m, be, RP, RQ)
	a = m.M
	if RR < vw {
		k5 = vw
		goto ao
	}
	j8 = 0
	RS = m.G1
	RT = *(*int32)(unsafe.Add(a, uint32(RS)+uint32(_consts[195])))
	RU = m.G5
	RV = m.Env.PyDict_SetItem(m, be, RT, RU)
	a = m.M
	if RV < j8 {
		k5 = j8
		goto ao
	}
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		k5 = j8
		goto ao
	}
	vx = m.G1
	RW = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[159])))
	RX = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[136])))
	RY = m.Env.PyDict_SetItem(m, ar, RW, RX)
	a = m.M
	if RY < 0 {
		goto u
	}
	vy = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[230])))
	R0 = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[231])))
	R1 = m.Env.PyDict_SetItem(m, ar, RZ, R0)
	a = m.M
	if R1 < 0 {
		goto u
	}
	vz = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[232])))
	R3 = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[233])))
	R4 = m.Env.PyDict_SetItem(m, ar, R2, R3)
	a = m.M
	if R4 < 0 {
		goto u
	}
	vA = m.G1
	R5 = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[135])))
	R6 = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[197])))
	R7 = m.Env.PyDict_SetItem(m, ar, R5, R6)
	a = m.M
	if R7 < 0 {
		goto u
	}
	vB = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[194])))
	R9 = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[199])))
	Sa = m.Env.PyDict_SetItem(m, ar, R8, R9)
	a = m.M
	if Sa < 0 {
		goto u
	}
	vC = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[195])))
	Sc = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[200])))
	Sd = m.Env.PyDict_SetItem(m, ar, Sb, Sc)
	a = m.M
	if Sd < 0 {
		goto u
	}
	vD = m.G1
	Se = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[139])))
	Sf = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[140])))
	Sg = m.Env.PyDict_SetItem(m, ar, Se, Sf)
	a = m.M
	if Sg < 0 {
		goto u
	}
	ge = m.G1
	j9 = 0
	Sh = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[234])))
	Si = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[133])))
	Sj = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[55])))
	Sk = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[235])))
	bf = Fn8472(m, ge+807168, j9, Sh, j9, Si, Sj, Sk)
	a = m.M
	if bf == j9 {
		goto u
	}
	Sl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	Sm = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(Sm)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(bf)+64)) = ka
	vE = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < vE {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(ka))) = vE + 1
gZ:
	*(*int32)(unsafe.Add(a, uint32(bf)+68)) = be
	vF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < vF {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = vF + 1
g0:
	*(*int32)(unsafe.Add(a, uint32(bf)+76)) = ar
	vG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < vG {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = vG + 1
g1:
	vH = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < vH {
		goto dP
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = vI
	if vI != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
dP:
	vJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < vJ {
		goto dQ
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = vK
	if vK != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
dQ:
	Sn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	So = m.G11
	Sp = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(Sp)+uint32(_consts[143])))
	if Sn != So {
		goto g2
	}
	Sq = m.Env.PyDict_SetItem(m, g, vL, bf)
	a = m.M
	vM = Sq
g3:
	vN = 0
	if vN <= vM {
		goto g4
	}
	vO = 0
	j = 387
	i = z
	k = vO
	l = vO
	n = K
	o = vN
	p = g
	q = bf
	goto b
g2:
	Sr = m.Env.PyObject_SetItem(m, g, vL, bf)
	a = m.M
	vM = Sr
	goto g3
g4:
	vP = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < vP {
		goto dR
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = vQ
	if vQ != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
dR:
	da = m.Env.PyDict_New(m)
	a = m.M
	if da == 0 {
		dc = 413
		dd = 0
		goto B
	}
	vR = 0
	vS = m.G1
	Ss = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[139])))
	St = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[237])))
	Su = m.Env.PyDict_SetItem(m, da, Ss, St)
	a = m.M
	if Su < vR {
		Dz = vR
		goto cI
	}
	iz = 0
	gf = m.G1
	Sv = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[238])))
	Sw = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[133])))
	Sx = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[55])))
	Sy = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[239])))
	dK = Fn8472(m, gf+807184, iz, Sv, iz, Sw, Sx, Sy)
	a = m.M
	if dK == iz {
		Dz = iz
		goto cI
	}
	Sz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+76)) = da
	gg = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < gg {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = gg + 1
	if gg == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = gg
	if gg != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aM:
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kb
	SA = m.G1
	SB = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dK
	dL = Fn8476(m, SB, b+52, -2147483647, kb)
	a = m.M
	vT = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < vT {
		goto dS
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = vU
	if vU != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
dS:
	if dL == 0 {
		Dt = 413
		Du = z
		Dv = kb
		Dw = K
		Dx = g
		goto cJ
	}
	SC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	SD = m.G11
	SE = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[232])))
	if SC != SD {
		goto g5
	}
	SF = m.Env.PyDict_SetItem(m, g, vV, dL)
	a = m.M
	vW = SF
g6:
	vX = 0
	if vX <= vW {
		goto g7
	}
	vY = 0
	j = 413
	i = z
	k = vY
	l = vY
	n = K
	o = vX
	p = g
	q = dL
	goto b
g5:
	SG = m.Env.PyObject_SetItem(m, g, vV, dL)
	a = m.M
	vW = SG
	goto g6
g7:
	vZ = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < vZ {
		goto dT
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = v0
	if v0 != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
dT:
	cl = m.Env.PyDict_New(m)
	a = m.M
	if cl == 0 {
		dc = 417
		dd = 0
		goto B
	}
	v1 = 0
	v2 = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[175])))
	SI = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[126])))
	SJ = m.Env.PyDict_SetItem(m, cl, SH, SI)
	a = m.M
	if SJ < v1 {
		k4 = v1
		goto ap
	}
	v3 = 0
	v4 = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[139])))
	SL = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[176])))
	SM = m.Env.PyDict_SetItem(m, cl, SK, SL)
	a = m.M
	if SM < v3 {
		k4 = v3
		goto ap
	}
	iA = 0
	gh = m.G1
	SN = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[241])))
	SO = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[133])))
	SP = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[55])))
	SQ = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[242])))
	cm = Fn8472(m, gh+807200, iA, SN, iA, SO, SP, SQ)
	a = m.M
	if cm == iA {
		k4 = iA
		goto ap
	}
	SR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+76)) = cl
	gi = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gi {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = gi + 1
	if gi == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = gi
	if gi != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aN:
	SS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ST = m.G11
	SU = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(SU)+uint32(_consts[179])))
	if SS != ST {
		goto g8
	}
	SV = m.Env.PyDict_SetItem(m, g, v5, cm)
	a = m.M
	v6 = SV
g9:
	v7 = 0
	if v7 <= v6 {
		goto ha
	}
	dl = 417
	dm = z
	dn = cm
	do = K
	dp = v7
	dq = g
	goto v
g8:
	SW = m.Env.PyObject_SetItem(m, g, v5, cm)
	a = m.M
	v6 = SW
	goto g9
ha:
	v8 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < v8 {
		goto dU
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = v9
	if v9 != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
dU:
	bQ = m.Env.PyDict_New(m)
	a = m.M
	if bQ == 0 {
		dc = 450
		dd = 0
		goto B
	}
	wa = 0
	wb = m.G1
	SX = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[135])))
	SY = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[136])))
	SZ = m.Env.PyDict_SetItem(m, bQ, SX, SY)
	a = m.M
	if SZ < wa {
		i3 = wa
		goto X
	}
	wc = 0
	wd = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[137])))
	S1 = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[92])))
	S2 = m.Env.PyDict_SetItem(m, bQ, S0, S1)
	a = m.M
	if S2 < wc {
		i3 = wc
		goto X
	}
	we = 0
	wf = m.G1
	S3 = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[139])))
	S4 = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[108])))
	S5 = m.Env.PyDict_SetItem(m, bQ, S3, S4)
	a = m.M
	if S5 < we {
		i3 = we
		goto X
	}
	iB = 0
	gj = m.G1
	S6 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[243])))
	S7 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[133])))
	S8 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[55])))
	S9 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[244])))
	cn = Fn8472(m, gj+807216, iB, S6, iB, S7, S8, S9)
	a = m.M
	if cn == iB {
		i3 = iB
		goto X
	}
	Ta = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+76)) = bQ
	gk = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gk {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gk + 1
	if gk == 1073741823 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gk
	if gk != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aO:
	Tb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Tc = m.G11
	Td = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(Td)+uint32(_consts[182])))
	if Tb != Tc {
		goto hb
	}
	Te = m.Env.PyDict_SetItem(m, g, wg, cn)
	a = m.M
	wh = Te
hc:
	wi = 0
	if wi <= wh {
		goto hd
	}
	wj = 0
	j = 450
	i = z
	k = wj
	l = wj
	n = K
	o = wi
	p = g
	q = cn
	goto b
hb:
	Tf = m.Env.PyObject_SetItem(m, g, wg, cn)
	a = m.M
	wh = Tf
	goto hc
hd:
	wk = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < wk {
		goto dV
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = wl
	if wl != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
dV:
	bg = m.Env.PyDict_New(m)
	a = m.M
	if bg == 0 {
		dc = 477
		dd = 0
		goto B
	}
	wm = 0
	wn = m.G1
	Tg = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[175])))
	Th = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[126])))
	Ti = m.Env.PyDict_SetItem(m, bg, Tg, Th)
	a = m.M
	if Ti < wm {
		hs = wm
		goto N
	}
	wo = 0
	wp = m.G1
	Tj = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[183])))
	Tk = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[125])))
	Tl = m.Env.PyDict_SetItem(m, bg, Tj, Tk)
	a = m.M
	if Tl < wo {
		hs = wo
		goto N
	}
	wq = 0
	wr = m.G1
	Tm = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[184])))
	Tn = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[128])))
	To = m.Env.PyDict_SetItem(m, bg, Tm, Tn)
	a = m.M
	if To < wq {
		hs = wq
		goto N
	}
	ws = 0
	wt = m.G1
	Tp = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[139])))
	Tq = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[140])))
	Tr = m.Env.PyDict_SetItem(m, bg, Tp, Tq)
	a = m.M
	if Tr < ws {
		hs = ws
		goto N
	}
	kc = 0
	gl = m.G1
	Ts = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[245])))
	Tt = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[133])))
	Tu = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[55])))
	Tv = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[246])))
	co = Fn8472(m, gl+807232, 8, Ts, kc, Tt, Tu, Tv)
	a = m.M
	if co == kc {
		hs = kc
		goto N
	}
	Tw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+76)) = bg
	gm = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gm {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gm + 1
	if gm == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gm
	if gm != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aP:
	Tx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Ty = m.G11
	Tz = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(Tz)+uint32(_consts[187])))
	if Tx != Ty {
		goto he
	}
	TA = m.Env.PyDict_SetItem(m, g, wu, co)
	a = m.M
	wv = TA
hf:
	ww = 0
	if ww <= wv {
		goto hg
	}
	dl = 477
	dm = z
	dn = co
	do = K
	dp = ww
	dq = g
	goto v
he:
	TB = m.Env.PyObject_SetItem(m, g, wu, co)
	a = m.M
	wv = TB
	goto hf
hg:
	wx = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < wx {
		goto dW
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = wy
	if wy != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
dW:
	cp = m.Env.PyDict_New(m)
	a = m.M
	if cp == 0 {
		dc = 480
		dd = 0
		goto B
	}
	wz = 0
	wA = m.G1
	TC = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[209])))
	TD = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[92])))
	TE = m.Env.PyDict_SetItem(m, cp, TC, TD)
	a = m.M
	if TE < wz {
		k3 = wz
		goto aq
	}
	wB = 0
	wC = m.G1
	TF = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[139])))
	TG = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[198])))
	TH = m.Env.PyDict_SetItem(m, cp, TF, TG)
	a = m.M
	if TH < wB {
		k3 = wB
		goto aq
	}
	iC = 0
	gn = m.G1
	TI = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[247])))
	TJ = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[133])))
	TK = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[55])))
	TL = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[248])))
	cq = Fn8472(m, gn+807248, iC, TI, iC, TJ, TK, TL)
	a = m.M
	if cq == iC {
		k3 = iC
		goto aq
	}
	TM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+76)) = cp
	gp = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gp {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gp + 1
	if gp == 1073741823 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gp
	if gp != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aQ:
	TN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	TO = m.G11
	TP = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(TP)+uint32(_consts[212])))
	if TN != TO {
		goto hh
	}
	TQ = m.Env.PyDict_SetItem(m, g, wD, cq)
	a = m.M
	wE = TQ
hi:
	wF = 0
	if wF <= wE {
		goto hj
	}
	wG = 0
	j = 480
	i = z
	k = wG
	l = wG
	n = K
	o = wF
	p = g
	q = cq
	goto b
hh:
	TR = m.Env.PyObject_SetItem(m, g, wD, cq)
	a = m.M
	wE = TR
	goto hi
hj:
	wH = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < wH {
		goto dX
	}
	wI = wH + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = wI
	if wI != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
dX:
	db = m.Env.PyDict_New(m)
	a = m.M
	if db == 0 {
		dc = 483
		dd = 0
		goto B
	}
	wJ = 0
	wK = m.G1
	TS = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[139])))
	TT = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[136])))
	TU = m.Env.PyDict_SetItem(m, db, TS, TT)
	a = m.M
	if TU < wJ {
		Dp = wJ
		goto cK
	}
	iD = 0
	gq = m.G1
	TV = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[249])))
	TW = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[133])))
	TX = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[55])))
	TY = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[250])))
	cr = Fn8472(m, gq+807264, iD, TV, iD, TW, TX, TY)
	a = m.M
	if cr == iD {
		Dp = iD
		goto cK
	}
	TZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+76)) = db
	gr = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gr {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gr + 1
	if gr == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gr
	if gr != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
aR:
	T1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T2 = m.G11
	T3 = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(T3)+uint32(_consts[215])))
	if T1 != T2 {
		goto hk
	}
	T4 = m.Env.PyDict_SetItem(m, g, wL, cr)
	a = m.M
	wM = T4
hl:
	wN = 0
	if wN <= wM {
		goto hm
	}
	dl = 483
	dm = z
	dn = cr
	do = K
	dp = wN
	dq = g
	goto v
hk:
	T5 = m.Env.PyObject_SetItem(m, g, wL, cr)
	a = m.M
	wM = T5
	goto hl
hm:
	wO = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < wO {
		goto dY
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = wP
	if wP != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
dY:
	T6 = m.G1
	T7 = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[229])))
	dM = Fn8473(m, K, T7, z, g)
	a = m.M
	if dM != 0 {
		goto gX
	}
	dc = gd
	dd = 0
	goto B
gY:
	wS = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < wS {
		goto dZ
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = wT
	if wT != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
dZ:
	wU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < wU {
		goto d0
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = wV
	if wV != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d0:
	wW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < wW {
		goto d1
	}
	wX = wW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = wX
	if wX != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
d1:
	wY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < wY {
		goto d2
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = wZ
	if wZ != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
d2:
	Uc = m.G1
	Ud = *(*int32)(unsafe.Add(a, uint32(Uc)+uint32(_consts[174])))
	fa = Fn8475(m, Ud)
	a = m.M
	if fa == 0 {
		d = 1
		e = 489
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fa
	w0 = 0
	w1 = 489
	aj = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aj == 0 {
		kd = 0
		hH = w1
		hI = fa
		hJ = w0
		hK = kd
		hL = kd
		hM = kd
		goto W
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < w2 {
		goto d3
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = w3
	if w3 != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
d3:
	w4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < w4 {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = w4 + 1
hn:
	L = Fn8469(m, aj)
	a = m.M
	if L == 0 {
		iE = 0
		j = w1
		i = aj
		k = w0
		l = iE
		n = aj
		o = iE
		p = iE
		q = iE
		goto b
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < w5 {
		goto d4
	}
	w6 = w5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = w6
	if w6 != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
d4:
	P = Fn8470(m, L)
	a = m.M
	if P == 0 {
		DD = 489
		DE = aj
		DF = L
		DG = 0
		goto cH
	}
	w7 = 0
	w8 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[251])))
	Ue = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[133])))
	r = Fn8471(m, P, L, w9, w9, Ue, w7)
	a = m.M
	if r == 0 {
		Dt = 489
		Du = P
		Dv = w7
		Dw = aj
		Dx = L
		goto cJ
	}
	if L == aj {
		goto ho
	}
	xa = 0
	Uf = m.G1
	Ug = m.Env.PyDict_SetItemString(m, r, Uf+84701, aj)
	a = m.M
	if !(xa <= Ug) {
		ht = 489
		hu = P
		hv = xa
		hw = r
		hx = aj
		hy = L
		goto M
	}
ho:
	xb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < xb {
		goto d5
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = xc
	if xc != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
d5:
	ke = 490
	bh = m.Env.PyDict_New(m)
	a = m.M
	if bh == 0 {
		dZ = ke
		goto C
	}
	xd = 0
	xe = m.G1
	Uh = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[252])))
	Ui = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[136])))
	Uj = m.Env.PyDict_SetItem(m, bh, Uh, Ui)
	a = m.M
	if Uj < xd {
		hr = xd
		goto O
	}
	xf = 0
	xg = m.G1
	Uk = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[230])))
	Ul = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[123])))
	Um = m.Env.PyDict_SetItem(m, bh, Uk, Ul)
	a = m.M
	if Um < xf {
		hr = xf
		goto O
	}
	xh = 0
	xi = m.G1
	Un = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[135])))
	Uo = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[197])))
	Up = m.Env.PyDict_SetItem(m, bh, Un, Uo)
	a = m.M
	if Up < xh {
		hr = xh
		goto O
	}
	xj = 0
	xk = m.G1
	Uq = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[139])))
	Ur = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[140])))
	Us = m.Env.PyDict_SetItem(m, bh, Uq, Ur)
	a = m.M
	if Us < xj {
		hr = xj
		goto O
	}
	iF = 0
	gs = m.G1
	Ut = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[253])))
	Uu = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[133])))
	Uv = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[55])))
	Uw = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[254])))
	bR = Fn8472(m, gs+807280, iF, Ut, iF, Uu, Uv, Uw)
	a = m.M
	if bR == iF {
		hr = iF
		goto O
	}
	Ux = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	Uy = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(Uy)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(bR)+64)) = kf
	xl = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < xl {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(kf))) = xl + 1
hp:
	*(*int32)(unsafe.Add(a, uint32(bR)+76)) = bh
	gt = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gt {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gt + 1
	if gt == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gt
	if gt != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aS:
	Uz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	UA = m.G11
	UB = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[143])))
	if Uz != UA {
		goto hq
	}
	UC = m.Env.PyDict_SetItem(m, r, xm, bR)
	a = m.M
	xn = UC
hr:
	xo = 0
	if xo <= xn {
		goto hs
	}
	A = ke
	B = P
	C = r
	D = xo
	E = L
	F = bR
	goto e
hq:
	UD = m.Env.PyObject_SetItem(m, r, xm, bR)
	a = m.M
	xn = UD
	goto hr
hs:
	xp = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < xp {
		goto d6
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = xq
	if xq != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
d6:
	iG = 497
	de = m.Env.PyDict_New(m)
	a = m.M
	if de == 0 {
		dZ = iG
		goto C
	}
	xr = 0
	xs = m.G1
	UE = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[139])))
	UF = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[237])))
	UG = m.Env.PyDict_SetItem(m, de, UE, UF)
	a = m.M
	if UG < xr {
		Dk = xr
		goto dO
	}
	iH = 0
	gu = m.G1
	UH = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[256])))
	UI = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[133])))
	UJ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[55])))
	UK = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[257])))
	dN = Fn8472(m, gu+807296, iH, UH, iH, UI, UJ, UK)
	a = m.M
	if dN == iH {
		Dk = iH
		goto dO
	}
	UL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+76)) = de
	gv = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gv {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = gv + 1
	if gv == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = gv
	if gv != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
aT:
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kg
	UM = m.G1
	UN = *(*int32)(unsafe.Add(a, uint32(UM)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dN
	dO = Fn8476(m, UN, b+52, -2147483647, kg)
	a = m.M
	xt = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < xt {
		goto d7
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = xu
	if xu != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
d7:
	if dO == 0 {
		ax = iG
		ay = P
		az = r
		aA = kg
		aB = L
		aC = 0
		goto k
	}
	UO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	UP = m.G11
	UQ = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(UQ)+uint32(_consts[232])))
	if UO != UP {
		goto ht
	}
	UR = m.Env.PyDict_SetItem(m, r, xv, dO)
	a = m.M
	xw = UR
hu:
	xx = 0
	if xx <= xw {
		goto hv
	}
	A = iG
	B = P
	C = r
	D = xx
	E = L
	F = dO
	goto e
ht:
	US = m.Env.PyObject_SetItem(m, r, xv, dO)
	a = m.M
	xw = US
	goto hu
hv:
	xy = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < xy {
		goto d8
	}
	xz = xy + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = xz
	if xz != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
d8:
	kh = 501
	cs = m.Env.PyDict_New(m)
	a = m.M
	if cs == 0 {
		dZ = kh
		goto C
	}
	xA = 0
	xB = m.G1
	UT = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[175])))
	UU = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[126])))
	UV = m.Env.PyDict_SetItem(m, cs, UT, UU)
	a = m.M
	if UV < xA {
		k2 = xA
		goto aL
	}
	xC = 0
	xD = m.G1
	UW = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[139])))
	UX = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[176])))
	UY = m.Env.PyDict_SetItem(m, cs, UW, UX)
	a = m.M
	if UY < xC {
		k2 = xC
		goto aL
	}
	iI = 0
	gw = m.G1
	UZ = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[258])))
	U0 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[133])))
	U1 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[55])))
	U2 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[259])))
	ct = Fn8472(m, gw+807312, iI, UZ, iI, U0, U1, U2)
	a = m.M
	if ct == iI {
		k2 = iI
		goto aL
	}
	U3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+76)) = cs
	gx = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gx {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = gx + 1
	if gx == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = gx
	if gx != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aU:
	U4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	U5 = m.G11
	U6 = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(U6)+uint32(_consts[179])))
	if U4 != U5 {
		goto hw
	}
	U7 = m.Env.PyDict_SetItem(m, r, xE, ct)
	a = m.M
	xF = U7
hx:
	if xF < 0 {
		i1 = kh
		i2 = ct
		goto Y
	}
	xG = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < xG {
		goto d9
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = xH
	if xH != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
d9:
	fb = 520
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		dZ = fb
		goto C
	}
	xI = 0
	xJ = m.G1
	U9 = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[135])))
	Va = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[136])))
	Vb = m.Env.PyDict_SetItem(m, a4, U9, Va)
	a = m.M
	if Vb < xI {
		dW = fb
		dX = xI
		dY = a4
		goto D
	}
	xK = 0
	xL = m.G1
	Vc = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[137])))
	Vd = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[92])))
	Ve = m.Env.PyDict_SetItem(m, a4, Vc, Vd)
	a = m.M
	if Ve < xK {
		dW = fb
		dX = xK
		dY = a4
		goto D
	}
	xM = 0
	xN = m.G1
	Vf = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[139])))
	Vg = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[108])))
	Vh = m.Env.PyDict_SetItem(m, a4, Vf, Vg)
	a = m.M
	if Vh < xM {
		dW = fb
		dX = xM
		dY = a4
		goto D
	}
	iJ = 0
	gy = m.G1
	Vi = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[260])))
	Vj = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[133])))
	Vk = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[55])))
	Vl = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[261])))
	cu = Fn8472(m, gy+807328, iJ, Vi, iJ, Vj, Vk, Vl)
	a = m.M
	if cu == iJ {
		dW = fb
		dX = iJ
		dY = a4
		goto D
	}
	Vm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+76)) = a4
	gz = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gz {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = gz + 1
	if gz == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = gz
	if gz != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aV:
	Vn = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Vo = m.G11
	Vp = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(Vp)+uint32(_consts[182])))
	if Vn != Vo {
		goto hy
	}
	Vq = m.Env.PyDict_SetItem(m, r, xO, cu)
	a = m.M
	xP = Vq
hz:
	xQ = 0
	if xQ <= xP {
		goto hA
	}
	A = fb
	B = P
	C = r
	D = xQ
	E = L
	F = cu
	goto e
hw:
	U8 = m.Env.PyObject_SetItem(m, r, xE, ct)
	a = m.M
	xF = U8
	goto hx
D:
	dl = dW
	dm = P
	dn = r
	do = dX
	dp = dY
	dq = L
	goto v
hy:
	Vr = m.Env.PyObject_SetItem(m, r, xO, cu)
	a = m.M
	xP = Vr
	goto hz
hA:
	xR = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < xR {
		goto ea
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = xS
	if xS != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ea:
	ki = 543
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		dZ = ki
		goto C
	}
	xT = 0
	xU = m.G1
	Vs = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[175])))
	Vt = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[126])))
	Vu = m.Env.PyDict_SetItem(m, bi, Vs, Vt)
	a = m.M
	if Vu < xT {
		hq = xT
		goto P
	}
	xV = 0
	xW = m.G1
	Vv = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[183])))
	Vw = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[125])))
	Vx = m.Env.PyDict_SetItem(m, bi, Vv, Vw)
	a = m.M
	if Vx < xV {
		hq = xV
		goto P
	}
	xX = 0
	xY = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[184])))
	Vz = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[128])))
	VA = m.Env.PyDict_SetItem(m, bi, Vy, Vz)
	a = m.M
	if VA < xX {
		hq = xX
		goto P
	}
	xZ = 0
	x0 = m.G1
	VB = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[139])))
	VC = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[140])))
	VD = m.Env.PyDict_SetItem(m, bi, VB, VC)
	a = m.M
	if VD < xZ {
		hq = xZ
		goto P
	}
	kj = 0
	gA = m.G1
	VE = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[262])))
	VF = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[133])))
	VG = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[55])))
	VH = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[263])))
	cv = Fn8472(m, gA+807344, 8, VE, kj, VF, VG, VH)
	a = m.M
	if cv == kj {
		hq = kj
		goto P
	}
	VI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+76)) = bi
	gB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gB {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gB + 1
	if gB == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gB
	if gB != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aW:
	VJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	VK = m.G11
	VL = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(VL)+uint32(_consts[187])))
	if VJ != VK {
		goto hB
	}
	VM = m.Env.PyDict_SetItem(m, r, x1, cv)
	a = m.M
	x2 = VM
hC:
	if x2 < 0 {
		i1 = ki
		i2 = cv
		goto Y
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < x3 {
		goto eb
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = x4
	if x4 != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
eb:
	gC = 546
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		dZ = gC
		goto C
	}
	x5 = 0
	x6 = m.G1
	VO = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[209])))
	VP = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[92])))
	VQ = m.Env.PyDict_SetItem(m, bj, VO, VP)
	a = m.M
	if VQ < x5 {
		dW = gC
		dX = x5
		dY = bj
		goto D
	}
	x7 = 0
	x8 = m.G1
	VR = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[139])))
	VS = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[198])))
	VT = m.Env.PyDict_SetItem(m, bj, VR, VS)
	a = m.M
	if VT < x7 {
		dW = gC
		dX = x7
		dY = bj
		goto D
	}
	iK = 0
	gD = m.G1
	VU = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[264])))
	VV = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[133])))
	VW = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[55])))
	VX = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[265])))
	cw = Fn8472(m, gD+807360, iK, VU, iK, VV, VW, VX)
	a = m.M
	if cw == iK {
		dW = gC
		dX = iK
		dY = bj
		goto D
	}
	VY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+76)) = bj
	gE = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gE {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gE + 1
	if gE == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gE
	if gE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aX:
	VZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	V0 = m.G11
	V1 = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(V1)+uint32(_consts[212])))
	if VZ != V0 {
		goto hD
	}
	V2 = m.Env.PyDict_SetItem(m, r, x9, cw)
	a = m.M
	ya = V2
hE:
	yb = 0
	if yb <= ya {
		goto hF
	}
	A = gC
	B = P
	C = r
	D = yb
	E = L
	F = cw
	goto e
P:
	ax = ki
	ay = P
	az = r
	aA = hq
	aB = L
	aC = bi
	goto k
hB:
	VN = m.Env.PyObject_SetItem(m, r, x1, cv)
	a = m.M
	x2 = VN
	goto hC
hD:
	V3 = m.Env.PyObject_SetItem(m, r, x9, cw)
	a = m.M
	ya = V3
	goto hE
hF:
	yc = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < yc {
		goto ec
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = yd
	if yd != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ec:
	kk = 549
	df = m.Env.PyDict_New(m)
	a = m.M
	if df == 0 {
		dZ = kk
		goto C
	}
	ye = 0
	yf = m.G1
	V4 = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[139])))
	V5 = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[136])))
	V6 = m.Env.PyDict_SetItem(m, df, V4, V5)
	a = m.M
	if V6 < ye {
		Di = ye
		goto ed
	}
	iL = 0
	gF = m.G1
	V7 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[266])))
	V8 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[133])))
	V9 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[55])))
	Wa = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[267])))
	cx = Fn8472(m, gF+807376, iL, V7, iL, V8, V9, Wa)
	a = m.M
	if cx == iL {
		Di = iL
		goto ed
	}
	Wb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+76)) = df
	gG = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < gG {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = gG + 1
	if gG == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = gG
	if gG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aY:
	Wc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Wd = m.G11
	We = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(We)+uint32(_consts[215])))
	if Wc != Wd {
		goto hG
	}
	Wf = m.Env.PyDict_SetItem(m, r, yg, cx)
	a = m.M
	yh = Wf
hH:
	if yh < 0 {
		i1 = kk
		i2 = cx
		goto Y
	}
	yi = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < yi {
		goto ee
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = yj
	if yj != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ee:
	Wh = m.G1
	Wi = *(*int32)(unsafe.Add(a, uint32(Wh)+uint32(_consts[251])))
	dP = Fn8473(m, P, Wi, L, r)
	a = m.M
	if dP != 0 {
		goto hI
	}
	Dm = 489
	Dn = 0
	goto dN
ed:
	ax = kk
	ay = P
	az = r
	aA = Di
	aB = L
	aC = df
	goto k
hG:
	Wg = m.Env.PyObject_SetItem(m, r, yg, cx)
	a = m.M
	yh = Wg
	goto hH
hI:
	Wj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dP)
	a = m.M
	yk = m.G1
	Wk = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[55])))
	Wl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[251])))
	Wm = m.Env.PyDict_SetItem(m, Wk, Wl, dP)
	a = m.M
	if !(0 <= Wm) {
		i1 = 489
		i2 = dP
		goto Y
	}
	yl = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < yl {
		goto ef
	}
	ym = yl + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = ym
	if ym != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
ef:
	yn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < yn {
		goto eg
	}
	yo = yn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = yo
	if yo != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
eg:
	yp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < yp {
		goto eh
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = yq
	if yq != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
eh:
	yr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < yr {
		goto ei
	}
	ys = yr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ys
	if ys != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ei:
	yt = 555
	Wn = m.G1
	Wo = *(*int32)(unsafe.Add(a, uint32(Wn)+uint32(_consts[93])))
	gH = Fn8475(m, Wo)
	a = m.M
	if gH == 0 {
		d = 1
		e = yt
		goto a
	}
	yu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yu
	Wp = m.G1
	Wq = *(*int32)(unsafe.Add(a, uint32(Wp)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Wq
	fc = Fn8476(m, gH, b+52, -2147483647, yu)
	a = m.M
	yv = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < yv {
		goto ej
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = yw
	if yw != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
ej:
	if fc == 0 {
		d = 1
		e = yt
		goto a
	}
	iM = 0
	yx = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[55])))
	Ws = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[268])))
	Wt = m.Env.PyDict_SetItem(m, Wr, Ws, fc)
	a = m.M
	if !(iM <= Wt) {
		ds = 555
		dt = 0
		du = fc
		dv = iM
		goto G
	}
	yy = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < yy {
		goto ek
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = yz
	if yz != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
ek:
	Wu = m.G1
	Wv = *(*int32)(unsafe.Add(a, uint32(Wu)+uint32(_consts[86])))
	dQ = Fn8475(m, Wv)
	a = m.M
	if dQ == 0 {
		d = 1
		e = 558
		goto a
	}
	yA = 558
	Ww = m.G1
	Wx = *(*int32)(unsafe.Add(a, uint32(Ww)+uint32(_consts[268])))
	fd = Fn8475(m, Wx)
	a = m.M
	if fd == 0 {
		ds = yA
		dt = 0
		du = dQ
		dv = iM
		goto G
	}
	fe = Fn8477(m, dQ, fd)
	a = m.M
	if fe == 0 {
		ds = yA
		dt = fd
		du = dQ
		dv = iM
		goto G
	}
	yB = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < yB {
		goto el
	}
	yC = yB + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = yC
	if yC != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
el:
	yD = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < yD {
		goto em
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = yE
	if yE != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
em:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fe
	kl = 0
	yF = 558
	ak = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ak == kl {
		Df = yF
		Dg = fe
		Dh = kl
		goto en
	}
	yG = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < yG {
		goto eo
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = yH
	if yH != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
eo:
	yI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < yI {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = yI + 1
hJ:
	Z = Fn8469(m, ak)
	a = m.M
	if Z != 0 {
		goto hK
	}
	iN = 0
	j = yF
	i = ak
	k = iN
	l = ak
	n = kl
	o = iN
	p = iN
	q = iN
	goto b
en:
	k1 = 0
	ax = Df
	ay = Dg
	az = k1
	aA = Dh
	aB = k1
	aC = k1
	goto k
hK:
	yJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < yJ {
		goto ep
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = yK
	if yK != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ep:
	ao = Fn8470(m, Z)
	a = m.M
	if ao == 0 {
		ds = 558
		dt = ak
		du = Z
		dv = 0
		goto G
	}
	yL = 0
	yM = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[269])))
	Wy = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[133])))
	N = Fn8471(m, ao, Z, yN, yN, Wy, yL)
	a = m.M
	if N == 0 {
		ax = 558
		ay = ao
		az = ak
		aA = yL
		aB = Z
		aC = 0
		goto k
	}
	if Z == ak {
		goto hL
	}
	yO = 0
	Wz = m.G1
	WA = m.Env.PyDict_SetItemString(m, N, Wz+84701, ak)
	a = m.M
	if !(yO <= WA) {
		dl = 558
		dm = ao
		dn = ak
		do = yO
		dp = N
		dq = Z
		goto v
	}
hL:
	yP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < yP {
		goto eq
	}
	yQ = yP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = yQ
	if yQ != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
eq:
	km = 559
	dg = m.Env.PyDict_New(m)
	a = m.M
	if dg == 0 {
		k0 = km
		goto aZ
	}
	yR = 0
	yS = m.G1
	WB = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[270])))
	WC = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[271])))
	WD = m.Env.PyDict_SetItem(m, dg, WB, WC)
	a = m.M
	if WD < yR {
		Dc = yR
		goto er
	}
	iO = 0
	gI = m.G1
	WE = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[272])))
	WF = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[133])))
	WG = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[55])))
	WH = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[273])))
	cy = Fn8472(m, gI+807392, iO, WE, iO, WF, WG, WH)
	a = m.M
	if cy == iO {
		Dc = iO
		goto er
	}
	WI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+76)) = dg
	gJ = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gJ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = gJ + 1
	if gJ == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = gJ
	if gJ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
a0:
	WJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	WK = m.G11
	WL = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(WL)+uint32(_consts[143])))
	if WJ != WK {
		goto hM
	}
	WM = m.Env.PyDict_SetItem(m, N, yT, cy)
	a = m.M
	yU = WM
hN:
	if 0 <= yU {
		goto hO
	}
	A = km
	B = ao
	C = 0
	D = N
	E = Z
	F = cy
	goto e
es:
	A = Dd
	B = ao
	C = 0
	D = N
	E = Z
	F = De
	goto e
aZ:
	Dd = k0
	De = 0
	goto es
er:
	dl = km
	dm = ao
	dn = dg
	do = Dc
	dp = N
	dq = Z
	goto v
hM:
	WN = m.Env.PyObject_SetItem(m, N, yT, cy)
	a = m.M
	yU = WN
	goto hN
hO:
	yV = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < yV {
		goto et
	}
	yW = yV + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = yW
	if yW != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
et:
	kn = 562
	dh = m.Env.PyDict_New(m)
	a = m.M
	if dh == 0 {
		k0 = kn
		goto aZ
	}
	yX = 0
	yY = m.G1
	WO = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[139])))
	WP = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[268])))
	WQ = m.Env.PyDict_SetItem(m, dh, WO, WP)
	a = m.M
	if WQ < yX {
		Da = yX
		goto eu
	}
	ko = 0
	gK = m.G1
	WR = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[274])))
	WS = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[133])))
	WT = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[55])))
	WU = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[275])))
	cz = Fn8472(m, gK+807408, 8, WR, ko, WS, WT, WU)
	a = m.M
	if cz == ko {
		Da = ko
		goto eu
	}
	WV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+76)) = dh
	gL = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < gL {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = gL + 1
	if gL == 1073741823 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = gL
	if gL != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
a1:
	WW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	WX = m.G11
	WY = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(WY)+uint32(_consts[276])))
	if WW != WX {
		goto hP
	}
	WZ = m.Env.PyDict_SetItem(m, N, yZ, cz)
	a = m.M
	y0 = WZ
hQ:
	if 0 <= y0 {
		goto hR
	}
	A = kn
	B = ao
	C = cz
	D = N
	E = Z
	F = 0
	goto e
eu:
	Db = 0
	j = kn
	i = ao
	k = Db
	l = Db
	n = Da
	o = N
	p = Z
	q = dh
	goto b
hP:
	W0 = m.Env.PyObject_SetItem(m, N, yZ, cz)
	a = m.M
	y0 = W0
	goto hQ
hR:
	y1 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < y1 {
		goto ev
	}
	y2 = y1 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = y2
	if y2 != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ev:
	kp = 565
	bk = m.Env.PyDict_New(m)
	a = m.M
	if bk == 0 {
		k0 = kp
		goto aZ
	}
	y3 = 0
	y4 = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[277])))
	W2 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[278])))
	W3 = m.Env.PyDict_SetItem(m, bk, W1, W2)
	a = m.M
	if W3 < y3 {
		hp = y3
		goto Q
	}
	y5 = 0
	y6 = m.G1
	W4 = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[279])))
	W5 = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[280])))
	W6 = m.Env.PyDict_SetItem(m, bk, W4, W5)
	a = m.M
	if W6 < y5 {
		hp = y5
		goto Q
	}
	y7 = 0
	y8 = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[77])))
	W8 = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[281])))
	W9 = m.Env.PyDict_SetItem(m, bk, W7, W8)
	a = m.M
	if W9 < y7 {
		hp = y7
		goto Q
	}
	y9 = 0
	za = m.G1
	Xa = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[139])))
	Xb = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[282])))
	Xc = m.Env.PyDict_SetItem(m, bk, Xa, Xb)
	a = m.M
	if Xc < y9 {
		hp = y9
		goto Q
	}
	kq = 0
	gM = m.G1
	Xd = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[283])))
	Xe = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[133])))
	Xf = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[55])))
	Xg = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[284])))
	cA = Fn8472(m, gM+807424, 8, Xd, kq, Xe, Xf, Xg)
	a = m.M
	if cA == kq {
		hp = kq
		goto Q
	}
	Xh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+76)) = bk
	gN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gN {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gN + 1
	if gN == 1073741823 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gN
	if gN != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a2:
	Xi = *(*int32)(unsafe.Add(a, uint32(N)+4))
	Xj = m.G11
	Xk = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[285])))
	if Xi != Xj {
		goto hS
	}
	Xl = m.Env.PyDict_SetItem(m, N, zb, cA)
	a = m.M
	zc = Xl
hT:
	if 0 <= zc {
		goto hU
	}
	A = kp
	B = ao
	C = 0
	D = N
	E = Z
	F = cA
	goto e
Q:
	dl = kp
	dm = ao
	dn = bk
	do = hp
	dp = N
	dq = Z
	goto v
hS:
	Xm = m.Env.PyObject_SetItem(m, N, zb, cA)
	a = m.M
	zc = Xm
	goto hT
hU:
	zd = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < zd {
		goto ew
	}
	ze = zd + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = ze
	if ze != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ew:
	Xn = m.G1
	Xo = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[269])))
	dR = Fn8473(m, ao, Xo, Z, N)
	a = m.M
	if dR == 0 {
		Dd = 558
		De = 0
		goto es
	}
	Xp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dR)
	a = m.M
	zf = m.G1
	Xq = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[55])))
	Xr = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[269])))
	Xs = m.Env.PyDict_SetItem(m, Xq, Xr, dR)
	a = m.M
	if !(0 <= Xs) {
		A = 558
		B = ao
		C = 0
		D = N
		E = Z
		F = dR
		goto e
	}
	zg = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < zg {
		goto ex
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = zh
	if zh != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
ex:
	zi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < zi {
		goto ey
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = zj
	if zj != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ey:
	zk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < zk {
		goto ez
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = zl
	if zl != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ez:
	zm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < zm {
		goto eA
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = zn
	if zn != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
eA:
	cB = m.Env.PyDict_New(m)
	a = m.M
	if cB == 0 {
		d = 1
		e = 574
		goto a
	}
	zo = m.G1
	Xt = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[286])))
	Xu = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[287])))
	Xv = m.Env.PyDict_SetItem(m, cB, Xt, Xu)
	a = m.M
	if Xv < 0 {
		goto a3
	}
	zp = m.G1
	Xw = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[139])))
	Xx = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[288])))
	Xy = m.Env.PyDict_SetItem(m, cB, Xw, Xx)
	a = m.M
	if Xy < 0 {
		goto a3
	}
	gO = m.G1
	kr = 0
	Xz = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[289])))
	XA = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[133])))
	XB = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[55])))
	XC = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[290])))
	di = Fn8472(m, gO+807440, kr, Xz, kr, XA, XB, XC)
	a = m.M
	if di == kr {
		goto a3
	}
	XD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+76)) = cB
	gP = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gP {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gP + 1
	if gP == 1073741823 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gP
	if gP != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
a4:
	zq = 0
	zr = m.G1
	XE = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[55])))
	XF = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[289])))
	XG = m.Env.PyDict_SetItem(m, XE, XF, di)
	a = m.M
	if zq <= XG {
		goto hV
	}
	C6 = 574
	C7 = di
	C8 = zq
hW:
	bW = C6
	bX = C7
	bY = 0
	bZ = C8
	goto n
a3:
	C9 = 0
	ds = 574
	dt = C9
	du = cB
	dv = C9
	goto G
hV:
	zs = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < zs {
		goto eB
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = zt
	if zt != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
eB:
	ks = 0
	kt = m.G1
	XH = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[58])))
	zu = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[291])))
	XI = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[133])))
	w = Fn8471(m, ks, XH, zu, zu, XI, ks)
	a = m.M
	if w == 0 {
		d = 1
		e = 586
		goto a
	}
	ku = 587
	dj = m.Env.PyDict_New(m)
	a = m.M
	if dj == 0 {
		kv = 0
		hH = ku
		hI = w
		hJ = kv
		hK = kv
		hL = ks
		hM = kv
		goto W
	}
	zv = 0
	zw = m.G1
	XJ = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[292])))
	XK = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[293])))
	XL = m.Env.PyDict_SetItem(m, dj, XJ, XK)
	a = m.M
	if XL < zv {
		C4 = zv
		goto eC
	}
	iP = 0
	gQ = m.G1
	XM = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[294])))
	XN = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[133])))
	XO = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[55])))
	XP = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[295])))
	cC = Fn8472(m, gQ+807456, iP, XM, iP, XN, XO, XP)
	a = m.M
	if cC == iP {
		C4 = iP
		goto eC
	}
	XQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+76)) = dj
	gR = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < gR {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = gR + 1
	if gR == 1073741823 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = gR
	if gR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
a5:
	XR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	XS = m.G11
	XT = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(XT)+uint32(_consts[143])))
	if XR != XS {
		goto hX
	}
	XU = m.Env.PyDict_SetItem(m, w, zx, cC)
	a = m.M
	zy = XU
hY:
	if zy < 0 {
		H = ku
		I = w
		J = cC
		goto f
	}
	zz = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < zz {
		goto eD
	}
	zA = zz + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = zA
	if zA != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
eD:
	iQ = 590
	cD = m.Env.PyDict_New(m)
	a = m.M
	if cD == 0 {
		av = iQ
		aw = w
		goto j
	}
	zB = 0
	zC = m.G1
	XW = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[139])))
	XX = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[140])))
	XY = m.Env.PyDict_SetItem(m, cD, XW, XX)
	a = m.M
	if XY < zB {
		kX = iQ
		kY = cD
		kZ = zB
		goto a6
	}
	kw = 0
	gS = m.G1
	XZ = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[296])))
	X0 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[133])))
	X1 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[55])))
	X2 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[297])))
	cE = Fn8472(m, gS+807472, 8, XZ, kw, X0, X1, X2)
	a = m.M
	if cE == kw {
		kX = iQ
		kY = cD
		kZ = kw
		goto a6
	}
	X3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+76)) = cD
	gT = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < gT {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = gT + 1
	if gT == 1073741823 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = gT
	if gT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
a7:
	X4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	X5 = m.G11
	X6 = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[276])))
	if X4 != X5 {
		goto hZ
	}
	X7 = m.Env.PyDict_SetItem(m, w, zD, cE)
	a = m.M
	zE = X7
h0:
	zF = 0
	if zF <= zE {
		goto h1
	}
	zG = 0
	A = iQ
	B = w
	C = zG
	D = zF
	E = cE
	F = zG
	goto e
eC:
	C5 = 0
	ax = ku
	ay = w
	az = C5
	aA = C4
	aB = dj
	aC = C5
	goto k
hX:
	XV = m.Env.PyObject_SetItem(m, w, zx, cC)
	a = m.M
	zy = XV
	goto hY
j:
	C6 = av
	C7 = aw
	C8 = 0
	goto hW
a6:
	C3 = 0
	A = kX
	B = w
	C = C3
	D = kY
	E = kZ
	F = C3
	goto e
hZ:
	X8 = m.Env.PyObject_SetItem(m, w, zD, cE)
	a = m.M
	zE = X8
	goto h0
h1:
	zH = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < zH {
		goto eE
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = zI
	if zI != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
eE:
	kx = 593
	cF = m.Env.PyDict_New(m)
	a = m.M
	if cF == 0 {
		av = kx
		aw = w
		goto j
	}
	zJ = 0
	zK = m.G1
	X9 = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[298])))
	Ya = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[299])))
	Yb = m.Env.PyDict_SetItem(m, cF, X9, Ya)
	a = m.M
	if Yb < zJ {
		kW = zJ
		goto a8
	}
	zL = 0
	zM = m.G1
	Yc = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[139])))
	Yd = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[140])))
	Ye = m.Env.PyDict_SetItem(m, cF, Yc, Yd)
	a = m.M
	if Ye < zL {
		kW = zL
		goto a8
	}
	ky = 0
	gU = m.G1
	Yf = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[300])))
	Yg = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[133])))
	Yh = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[55])))
	Yi = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[301])))
	cG = Fn8472(m, gU+807488, 8, Yf, ky, Yg, Yh, Yi)
	a = m.M
	if cG == ky {
		kW = ky
		goto a8
	}
	Yj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG)+76)) = cF
	gV = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gV {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gV + 1
	if gV == 1073741823 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gV
	if gV != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
a9:
	Yk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Yl = m.G11
	Ym = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(Ym)+uint32(_consts[285])))
	if Yk != Yl {
		goto h2
	}
	Yn = m.Env.PyDict_SetItem(m, w, zN, cG)
	a = m.M
	zO = Yn
h3:
	if zO < 0 {
		H = kx
		I = w
		J = cG
		goto f
	}
	zP = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < zP {
		goto eF
	}
	zQ = zP + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = zQ
	if zQ != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
eF:
	ff = 596
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 == 0 {
		av = ff
		aw = w
		goto j
	}
	zR = 0
	zS = m.G1
	Yp = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[302])))
	Yq = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[268])))
	Yr = m.Env.PyDict_SetItem(m, a5, Yp, Yq)
	a = m.M
	if Yr < zR {
		kX = ff
		kY = a5
		kZ = zR
		goto a6
	}
	zT = 0
	zU = m.G1
	Ys = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[230])))
	Yt = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[299])))
	Yu = m.Env.PyDict_SetItem(m, a5, Ys, Yt)
	a = m.M
	if Yu < zT {
		aa = ff
		ab = w
		ac = zT
		ad = a5
		goto h
	}
	zV = 0
	zW = m.G1
	Yv = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[139])))
	Yw = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[268])))
	Yx = m.Env.PyDict_SetItem(m, a5, Yv, Yw)
	a = m.M
	if Yx < zV {
		aa = ff
		ab = w
		ac = zV
		ad = a5
		goto h
	}
	iR = 0
	gW = m.G1
	Yy = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[303])))
	Yz = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[133])))
	YA = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[55])))
	YB = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[304])))
	cH = Fn8472(m, gW+807504, iR, Yy, iR, Yz, YA, YB)
	a = m.M
	if cH == iR {
		aa = ff
		ab = w
		ac = iR
		ad = a5
		goto h
	}
	YC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+76)) = a5
	gX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gX {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gX + 1
	if gX == 1073741823 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gX
	if gX != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ba:
	YD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	YE = m.G11
	YF = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(YF)+uint32(_consts[190])))
	if YD != YE {
		goto h4
	}
	YG = m.Env.PyDict_SetItem(m, w, zX, cH)
	a = m.M
	zY = YG
h5:
	zZ = 0
	if zZ <= zY {
		goto h6
	}
	z0 = 0
	A = ff
	B = w
	C = z0
	D = zZ
	E = cH
	F = z0
	goto e
a8:
	C2 = 0
	ax = kx
	ay = w
	az = C2
	aA = kW
	aB = cF
	aC = C2
	goto k
h2:
	Yo = m.Env.PyObject_SetItem(m, w, zN, cG)
	a = m.M
	zO = Yo
	goto h3
h:
	i0 = 0
	j = aa
	i = ab
	k = i0
	l = i0
	n = ac
	o = ad
	p = i0
	q = i0
	goto b
h4:
	YH = m.Env.PyObject_SetItem(m, w, zX, cH)
	a = m.M
	zY = YH
	goto h5
h6:
	z1 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < z1 {
		goto eG
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = z2
	if z2 != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
eG:
	z3 = m.G1
	YI = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[58])))
	YJ = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[291])))
	z4 = 586
	YK = m.G8
	dS = Fn8473(m, YK, YJ, YI, w)
	a = m.M
	if dS == 0 {
		av = z4
		aw = w
		goto j
	}
	YL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dS)
	a = m.M
	z5 = 0
	z6 = m.G1
	YM = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[55])))
	YN = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[291])))
	YO = m.Env.PyDict_SetItem(m, YM, YN, dS)
	a = m.M
	if !(z5 <= YO) {
		z7 = 0
		A = z4
		B = w
		C = z7
		D = z5
		E = dS
		F = z7
		goto e
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < z8 {
		goto eH
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = z9
	if z9 != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
eH:
	Aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Aa {
		goto eI
	}
	Ab = Aa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Ab
	if Ab != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
eI:
	kz = 0
	kA = m.G1
	YP = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[58])))
	Ac = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[293])))
	YQ = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[133])))
	c = Fn8471(m, kz, YP, Ac, Ac, YQ, kz)
	a = m.M
	if c == 0 {
		d = 1
		e = 600
		goto a
	}
	iS = 601
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl == 0 {
		Df = iS
		Dg = c
		Dh = kz
		goto en
	}
	Ad = 0
	YR = m.G1
	YS = *(*int32)(unsafe.Add(a, uint32(YR)+uint32(_consts[194])))
	YT = m.G5
	YU = m.Env.PyDict_SetItem(m, bl, YS, YT)
	a = m.M
	if YU < Ad {
		kV = Ad
		goto bb
	}
	kB = 0
	YV = m.G1
	YW = *(*int32)(unsafe.Add(a, uint32(YV)+uint32(_consts[195])))
	YX = m.G5
	YY = m.Env.PyDict_SetItem(m, bl, YW, YX)
	a = m.M
	if YY < kB {
		kV = kB
		goto bb
	}
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		kV = kB
		goto bb
	}
	Ae = 0
	Af = m.G1
	YZ = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[232])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[233])))
	Y1 = m.Env.PyDict_SetItem(m, as, YZ, Y0)
	a = m.M
	if Y1 < Ae {
		dk = Ae
		goto w
	}
	Ag = 0
	Ah = m.G1
	Y2 = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[305])))
	Y3 = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[198])))
	Y4 = m.Env.PyDict_SetItem(m, as, Y2, Y3)
	a = m.M
	if Y4 < Ag {
		dk = Ag
		goto w
	}
	Ai = 0
	Aj = m.G1
	Y5 = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[306])))
	Y6 = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[231])))
	Y7 = m.Env.PyDict_SetItem(m, as, Y5, Y6)
	a = m.M
	if Y7 < Ai {
		dk = Ai
		goto w
	}
	Ak = 0
	Al = m.G1
	Y8 = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[307])))
	Y9 = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[308])))
	Za = m.Env.PyDict_SetItem(m, as, Y8, Y9)
	a = m.M
	if Za < Ak {
		dk = Ak
		goto w
	}
	Am = 0
	An = m.G1
	Zb = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[194])))
	Zc = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[199])))
	Zd = m.Env.PyDict_SetItem(m, as, Zb, Zc)
	a = m.M
	if Zd < Am {
		dk = Am
		goto w
	}
	Ao = 0
	Ap = m.G1
	Ze = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[195])))
	Zf = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[200])))
	Zg = m.Env.PyDict_SetItem(m, as, Ze, Zf)
	a = m.M
	if Zg < Ao {
		dk = Ao
		goto w
	}
	Aq = 0
	Ar = m.G1
	Zh = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[139])))
	Zi = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[140])))
	Zj = m.Env.PyDict_SetItem(m, as, Zh, Zi)
	a = m.M
	if Zj < Aq {
		dk = Aq
		goto w
	}
	iT = 0
	gY = m.G1
	Zk = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[309])))
	Zl = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[133])))
	Zm = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[55])))
	Zn = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[310])))
	bm = Fn8472(m, gY+807520, iT, Zk, iT, Zl, Zm, Zn)
	a = m.M
	if bm == iT {
		dk = iT
		goto w
	}
	Zo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	Zp = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(Zp)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(bm)+64)) = kC
	As = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < As {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(kC))) = As + 1
h7:
	*(*int32)(unsafe.Add(a, uint32(bm)+68)) = bl
	At = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < At {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = At + 1
h8:
	*(*int32)(unsafe.Add(a, uint32(bm)+76)) = as
	Au = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < Au {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = Au + 1
h9:
	Av = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Av {
		goto eJ
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = Aw
	if Aw != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
eJ:
	Ax = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < Ax {
		goto eK
	}
	Ay = Ax + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = Ay
	if Ay != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
eK:
	Zq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Zr = m.G11
	Zs = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(Zs)+uint32(_consts[143])))
	if Zq != Zr {
		goto ia
	}
	Zt = m.Env.PyDict_SetItem(m, c, Az, bm)
	a = m.M
	AA = Zt
ib:
	AB = 0
	if AB <= AA {
		goto ic
	}
	AC = 0
	A = iS
	B = c
	C = AC
	D = AB
	E = AC
	F = bm
	goto e
bb:
	C1 = 0
	ax = iS
	ay = c
	az = C1
	aA = kV
	aB = bl
	aC = C1
	goto k
w:
	kU = 0
	j = iS
	i = c
	k = kU
	l = kU
	n = dk
	o = as
	p = bl
	q = kU
	goto b
ia:
	Zu = m.Env.PyObject_SetItem(m, c, Az, bm)
	a = m.M
	AA = Zu
	goto ib
ic:
	AD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < AD {
		goto eL
	}
	AE = AD + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = AE
	if AE != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
eL:
	kD = 643
	bn = m.Env.PyDict_New(m)
	a = m.M
	if bn == 0 {
		av = kD
		aw = c
		goto j
	}
	AF = 0
	AG = m.G1
	Zv = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[175])))
	Zw = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[126])))
	Zx = m.Env.PyDict_SetItem(m, bn, Zv, Zw)
	a = m.M
	if Zx < AF {
		ho = AF
		goto R
	}
	AH = 0
	AI = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[183])))
	Zz = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[125])))
	ZA = m.Env.PyDict_SetItem(m, bn, Zy, Zz)
	a = m.M
	if ZA < AH {
		ho = AH
		goto R
	}
	AJ = 0
	AK = m.G1
	ZB = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[184])))
	ZC = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[128])))
	ZD = m.Env.PyDict_SetItem(m, bn, ZB, ZC)
	a = m.M
	if ZD < AJ {
		ho = AJ
		goto R
	}
	AL = 0
	AM = m.G1
	ZE = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[139])))
	ZF = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[140])))
	ZG = m.Env.PyDict_SetItem(m, bn, ZE, ZF)
	a = m.M
	if ZG < AL {
		ho = AL
		goto R
	}
	kE = 0
	gZ = m.G1
	ZH = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[312])))
	ZI = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[133])))
	ZJ = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[55])))
	ZK = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[313])))
	cI = Fn8472(m, gZ+807536, 8, ZH, kE, ZI, ZJ, ZK)
	a = m.M
	if cI == kE {
		ho = kE
		goto R
	}
	ZL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cI)+76)) = bn
	g0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = g0 + 1
	if g0 == 1073741823 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = g0
	if g0 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bc:
	ZM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ZN = m.G11
	ZO = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(ZO)+uint32(_consts[314])))
	if ZM != ZN {
		goto id
	}
	ZP = m.Env.PyDict_SetItem(m, c, AN, cI)
	a = m.M
	AO = ZP
ie:
	if AO < 0 {
		H = kD
		I = c
		J = cI
		goto f
	}
	AP = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < AP {
		goto eM
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = AQ
	if AQ != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
eM:
	fg = 658
	a6 = m.Env.PyDict_New(m)
	a = m.M
	if a6 == 0 {
		av = fg
		aw = c
		goto j
	}
	AR = 0
	AS = m.G1
	ZR = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[135])))
	ZS = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[136])))
	ZT = m.Env.PyDict_SetItem(m, a6, ZR, ZS)
	a = m.M
	if ZT < AR {
		aa = fg
		ab = c
		ac = AR
		ad = a6
		goto h
	}
	AT = 0
	AU = m.G1
	ZU = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[137])))
	ZV = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[92])))
	ZW = m.Env.PyDict_SetItem(m, a6, ZU, ZV)
	a = m.M
	if ZW < AT {
		aa = fg
		ab = c
		ac = AT
		ad = a6
		goto h
	}
	AV = 0
	AW = m.G1
	ZX = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[139])))
	ZY = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[108])))
	ZZ = m.Env.PyDict_SetItem(m, a6, ZX, ZY)
	a = m.M
	if ZZ < AV {
		aa = fg
		ab = c
		ac = AV
		ad = a6
		goto h
	}
	iU = 0
	g1 = m.G1
	Z0 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[315])))
	Z1 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[133])))
	Z2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[55])))
	Z3 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[316])))
	cJ = Fn8472(m, g1+807552, iU, Z0, iU, Z1, Z2, Z3)
	a = m.M
	if cJ == iU {
		aa = fg
		ab = c
		ac = iU
		ad = a6
		goto h
	}
	Z4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cJ)+76)) = a6
	g2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < g2 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = g2 + 1
	if g2 == 1073741823 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = g2
	if g2 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bd:
	Z5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z6 = m.G11
	Z7 = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(Z7)+uint32(_consts[182])))
	if Z5 != Z6 {
		goto ig
	}
	Z8 = m.Env.PyDict_SetItem(m, c, AX, cJ)
	a = m.M
	AY = Z8
ih:
	AZ = 0
	if AZ <= AY {
		goto ii
	}
	A0 = 0
	A = fg
	B = c
	C = A0
	D = AZ
	E = A0
	F = cJ
	goto e
R:
	C0 = 0
	ax = kD
	ay = c
	az = C0
	aA = ho
	aB = C0
	aC = bn
	goto k
id:
	ZQ = m.Env.PyObject_SetItem(m, c, AN, cI)
	a = m.M
	AO = ZQ
	goto ie
ig:
	Z9 = m.Env.PyObject_SetItem(m, c, AX, cJ)
	a = m.M
	AY = Z9
	goto ih
ii:
	A1 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < A1 {
		goto eN
	}
	A2 = A1 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = A2
	if A2 != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
eN:
	kF = 666
	bo = m.Env.PyDict_New(m)
	a = m.M
	if bo == 0 {
		av = kF
		aw = c
		goto j
	}
	A3 = 0
	A4 = m.G1
	aaa = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[175])))
	aab = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[126])))
	aac = m.Env.PyDict_SetItem(m, bo, aaa, aab)
	a = m.M
	if aac < A3 {
		hn = A3
		goto S
	}
	A5 = 0
	A6 = m.G1
	aad = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[183])))
	aae = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[125])))
	aaf = m.Env.PyDict_SetItem(m, bo, aad, aae)
	a = m.M
	if aaf < A5 {
		hn = A5
		goto S
	}
	A7 = 0
	A8 = m.G1
	aag = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[184])))
	aah = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[128])))
	aai = m.Env.PyDict_SetItem(m, bo, aag, aah)
	a = m.M
	if aai < A7 {
		hn = A7
		goto S
	}
	A9 = 0
	Ba = m.G1
	aaj = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[139])))
	aak = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[140])))
	aal = m.Env.PyDict_SetItem(m, bo, aaj, aak)
	a = m.M
	if aal < A9 {
		hn = A9
		goto S
	}
	kG = 0
	g3 = m.G1
	aam = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[317])))
	aan = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[133])))
	aao = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[55])))
	aap = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[318])))
	cK = Fn8472(m, g3+807568, 8, aam, kG, aan, aao, aap)
	a = m.M
	if cK == kG {
		hn = kG
		goto S
	}
	aaq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+76)) = bo
	g4 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < g4 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = g4 + 1
	if g4 == 1073741823 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = g4
	if g4 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
be:
	aar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aas = m.G11
	aat = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(aat)+uint32(_consts[307])))
	if aar != aas {
		goto ij
	}
	aau = m.Env.PyDict_SetItem(m, c, Bb, cK)
	a = m.M
	Bc = aau
ik:
	if Bc < 0 {
		H = kF
		I = c
		J = cK
		goto f
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < Bd {
		goto eO
	}
	Be = Bd + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = Be
	if Be != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
eO:
	dT = 693
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		av = dT
		aw = c
		goto j
	}
	Bf = 0
	Bg = m.G1
	aaw = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[175])))
	aax = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[126])))
	aay = m.Env.PyDict_SetItem(m, at, aaw, aax)
	a = m.M
	if aay < Bf {
		aa = dT
		ab = c
		ac = Bf
		ad = at
		goto h
	}
	Bh = 0
	Bi = m.G1
	aaz = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[183])))
	aaA = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[125])))
	aaB = m.Env.PyDict_SetItem(m, at, aaz, aaA)
	a = m.M
	if aaB < Bh {
		aa = dT
		ab = c
		ac = Bh
		ad = at
		goto h
	}
	Bj = 0
	Bk = m.G1
	aaC = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[184])))
	aaD = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[128])))
	aaE = m.Env.PyDict_SetItem(m, at, aaC, aaD)
	a = m.M
	if aaE < Bj {
		aa = dT
		ab = c
		ac = Bj
		ad = at
		goto h
	}
	Bl = 0
	Bm = m.G1
	aaF = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[139])))
	aaG = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[140])))
	aaH = m.Env.PyDict_SetItem(m, at, aaF, aaG)
	a = m.M
	if aaH < Bl {
		aa = dT
		ab = c
		ac = Bl
		ad = at
		goto h
	}
	kH = 0
	g5 = m.G1
	aaI = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[319])))
	aaJ = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[133])))
	aaK = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[55])))
	aaL = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[320])))
	cL = Fn8472(m, g5+807584, 8, aaI, kH, aaJ, aaK, aaL)
	a = m.M
	if cL == kH {
		aa = dT
		ab = c
		ac = kH
		ad = at
		goto h
	}
	aaM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cL)+76)) = at
	g6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g6 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = g6 + 1
	if g6 == 1073741823 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = g6
	if g6 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bf:
	aaN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aaO = m.G11
	aaP = m.G1
	Bn = *(*int32)(unsafe.Add(a, uint32(aaP)+uint32(_consts[190])))
	if aaN != aaO {
		goto il
	}
	aaQ = m.Env.PyDict_SetItem(m, c, Bn, cL)
	a = m.M
	Bo = aaQ
im:
	Bp = 0
	if Bp <= Bo {
		goto in
	}
	Bq = 0
	A = dT
	B = c
	C = Bq
	D = Bp
	E = Bq
	F = cL
	goto e
S:
	CZ = 0
	ax = kF
	ay = c
	az = CZ
	aA = hn
	aB = CZ
	aC = bo
	goto k
ij:
	aav = m.Env.PyObject_SetItem(m, c, Bb, cK)
	a = m.M
	Bc = aav
	goto ik
il:
	aaR = m.Env.PyObject_SetItem(m, c, Bn, cL)
	a = m.M
	Bo = aaR
	goto im
in:
	Br = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < Br {
		goto eP
	}
	Bs = Br + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = Bs
	if Bs != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
eP:
	kI = 699
	bp = m.Env.PyDict_New(m)
	a = m.M
	if bp == 0 {
		av = kI
		aw = c
		goto j
	}
	Bt = 0
	Bu = m.G1
	aaS = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[175])))
	aaT = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[126])))
	aaU = m.Env.PyDict_SetItem(m, bp, aaS, aaT)
	a = m.M
	if aaU < Bt {
		hm = Bt
		goto T
	}
	Bv = 0
	Bw = m.G1
	aaV = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[183])))
	aaW = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[125])))
	aaX = m.Env.PyDict_SetItem(m, bp, aaV, aaW)
	a = m.M
	if aaX < Bv {
		hm = Bv
		goto T
	}
	Bx = 0
	By = m.G1
	aaY = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[184])))
	aaZ = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[128])))
	aa0 = m.Env.PyDict_SetItem(m, bp, aaY, aaZ)
	a = m.M
	if aa0 < Bx {
		hm = Bx
		goto T
	}
	Bz = 0
	BA = m.G1
	aa1 = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[139])))
	aa2 = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[140])))
	aa3 = m.Env.PyDict_SetItem(m, bp, aa1, aa2)
	a = m.M
	if aa3 < Bz {
		hm = Bz
		goto T
	}
	kJ = 0
	g7 = m.G1
	aa4 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[321])))
	aa5 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[133])))
	aa6 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[55])))
	aa7 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[322])))
	cM = Fn8472(m, g7+807600, 8, aa4, kJ, aa5, aa6, aa7)
	a = m.M
	if cM == kJ {
		hm = kJ
		goto T
	}
	aa8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM)+76)) = bp
	g8 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g8 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = g8 + 1
	if g8 == 1073741823 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = g8
	if g8 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bg:
	aa9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aba = m.G11
	abb = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(abb)+uint32(_consts[230])))
	if aa9 != aba {
		goto io
	}
	abc = m.Env.PyDict_SetItem(m, c, BB, cM)
	a = m.M
	BC = abc
ip:
	if BC < 0 {
		H = kI
		I = c
		J = cM
		goto f
	}
	BD = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < BD {
		goto eQ
	}
	BE = BD + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = BE
	if BE != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
eQ:
	g9 = 751
	bq = m.Env.PyDict_New(m)
	a = m.M
	if bq == 0 {
		av = g9
		aw = c
		goto j
	}
	BF = 0
	BG = m.G1
	abe = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[209])))
	abf = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[92])))
	abg = m.Env.PyDict_SetItem(m, bq, abe, abf)
	a = m.M
	if abg < BF {
		aa = g9
		ab = c
		ac = BF
		ad = bq
		goto h
	}
	BH = 0
	BI = m.G1
	abh = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[139])))
	abi = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[198])))
	abj = m.Env.PyDict_SetItem(m, bq, abh, abi)
	a = m.M
	if abj < BH {
		aa = g9
		ab = c
		ac = BH
		ad = bq
		goto h
	}
	iV = 0
	ha = m.G1
	abk = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[323])))
	abl = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[133])))
	abm = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[55])))
	abn = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[324])))
	cN = Fn8472(m, ha+807616, iV, abk, iV, abl, abm, abn)
	a = m.M
	if cN == iV {
		aa = g9
		ab = c
		ac = iV
		ad = bq
		goto h
	}
	abo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cN)+76)) = bq
	hb = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hb {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = hb + 1
	if hb == 1073741823 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = hb
	if hb != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bh:
	abp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abq = m.G11
	abr = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(abr)+uint32(_consts[212])))
	if abp != abq {
		goto iq
	}
	abs = m.Env.PyDict_SetItem(m, c, BJ, cN)
	a = m.M
	BK = abs
ir:
	BL = 0
	if BL <= BK {
		goto is
	}
	BM = 0
	A = g9
	B = c
	C = BM
	D = BL
	E = BM
	F = cN
	goto e
T:
	CY = 0
	ax = kI
	ay = c
	az = CY
	aA = hm
	aB = CY
	aC = bp
	goto k
io:
	abd = m.Env.PyObject_SetItem(m, c, BB, cM)
	a = m.M
	BC = abd
	goto ip
iq:
	abt = m.Env.PyObject_SetItem(m, c, BJ, cN)
	a = m.M
	BK = abt
	goto ir
is:
	BN = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < BN {
		goto eR
	}
	BO = BN + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = BO
	if BO != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
eR:
	kK = 754
	br = m.Env.PyDict_New(m)
	a = m.M
	if br == 0 {
		av = kK
		aw = c
		goto j
	}
	BP = 0
	BQ = m.G1
	abu = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[159])))
	abv = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[136])))
	abw = m.Env.PyDict_SetItem(m, br, abu, abv)
	a = m.M
	if abw < BP {
		hl = BP
		goto U
	}
	BR = 0
	BS = m.G1
	abx = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[230])))
	aby = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[123])))
	abz = m.Env.PyDict_SetItem(m, br, abx, aby)
	a = m.M
	if abz < BR {
		hl = BR
		goto U
	}
	BT = 0
	BU = m.G1
	abA = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[135])))
	abB = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[197])))
	abC = m.Env.PyDict_SetItem(m, br, abA, abB)
	a = m.M
	if abC < BT {
		hl = BT
		goto U
	}
	BV = 0
	BW = m.G1
	abD = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[139])))
	abE = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[140])))
	abF = m.Env.PyDict_SetItem(m, br, abD, abE)
	a = m.M
	if abF < BV {
		hl = BV
		goto U
	}
	iW = 0
	hc = m.G1
	abG = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[325])))
	abH = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[133])))
	abI = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[55])))
	abJ = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[326])))
	bS = Fn8472(m, hc+807632, iW, abG, iW, abH, abI, abJ)
	a = m.M
	if bS == iW {
		hl = iW
		goto U
	}
	abK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	abL = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(abL)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(bS)+64)) = kL
	BX = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < BX {
		goto it
	}
	*(*int32)(unsafe.Add(a, uint32(kL))) = BX + 1
it:
	*(*int32)(unsafe.Add(a, uint32(bS)+76)) = br
	hd = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hd {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hd + 1
	if hd == 1073741823 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hd
	if hd != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bi:
	abM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abN = m.G11
	abO = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(abO)+uint32(_consts[327])))
	if abM != abN {
		goto iu
	}
	abP = m.Env.PyDict_SetItem(m, c, BY, bS)
	a = m.M
	BZ = abP
iv:
	if BZ < 0 {
		H = kK
		I = c
		J = bS
		goto f
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < B0 {
		goto eS
	}
	B1 = B0 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = B1
	if B1 != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
eS:
	fh = 758
	aK = m.Env.PyDict_New(m)
	a = m.M
	if aK == 0 {
		av = fh
		aw = c
		goto j
	}
	B2 = 0
	B3 = m.G1
	abR = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[252])))
	abS = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[136])))
	abT = m.Env.PyDict_SetItem(m, aK, abR, abS)
	a = m.M
	if abT < B2 {
		aa = fh
		ab = c
		ac = B2
		ad = aK
		goto h
	}
	B4 = 0
	B5 = m.G1
	abU = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[230])))
	abV = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[123])))
	abW = m.Env.PyDict_SetItem(m, aK, abU, abV)
	a = m.M
	if abW < B4 {
		aa = fh
		ab = c
		ac = B4
		ad = aK
		goto h
	}
	B6 = 0
	B7 = m.G1
	abX = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[135])))
	abY = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[197])))
	abZ = m.Env.PyDict_SetItem(m, aK, abX, abY)
	a = m.M
	if abZ < B6 {
		aa = fh
		ab = c
		ac = B6
		ad = aK
		goto h
	}
	B8 = m.G1
	ab0 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[139])))
	ab1 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[140])))
	ab2 = m.Env.PyDict_SetItem(m, aK, ab0, ab1)
	a = m.M
	if ab2 < 0 {
		goto eT
	}
	he = m.G1
	kM = 0
	ab3 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[328])))
	ab4 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[133])))
	ab5 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[55])))
	ab6 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[329])))
	bT = Fn8472(m, he+807648, kM, ab3, kM, ab4, ab5, ab6)
	a = m.M
	if bT == kM {
		goto eT
	}
	ab7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	ab8 = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(ab8)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(bT)+64)) = kN
	B9 = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < B9 {
		goto iw
	}
	*(*int32)(unsafe.Add(a, uint32(kN))) = B9 + 1
iw:
	*(*int32)(unsafe.Add(a, uint32(bT)+76)) = aK
	hf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hf {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = hf + 1
	if hf == 1073741823 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = hf
	if hf != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bj:
	ab9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aca = m.G11
	acb = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(acb)+uint32(_consts[252])))
	if ab9 != aca {
		goto ix
	}
	acc = m.Env.PyDict_SetItem(m, c, Ca, bT)
	a = m.M
	Cb = acc
iy:
	Cc = 0
	if Cc <= Cb {
		goto iz
	}
	Cd = 0
	A = fh
	B = c
	C = Cd
	D = Cc
	E = Cd
	F = bT
	goto e
U:
	CX = 0
	ax = kK
	ay = c
	az = CX
	aA = hl
	aB = CX
	aC = br
	goto k
iu:
	abQ = m.Env.PyObject_SetItem(m, c, BY, bS)
	a = m.M
	BZ = abQ
	goto iv
eT:
	kT = 0
	A = fh
	B = c
	C = kT
	D = aK
	E = kT
	F = kT
	goto e
ix:
	acd = m.Env.PyObject_SetItem(m, c, Ca, bT)
	a = m.M
	Cb = acd
	goto iy
iz:
	Ce = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < Ce {
		goto eU
	}
	Cf = Ce + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = Cf
	if Cf != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
eU:
	iX = 762
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL == 0 {
		av = iX
		aw = c
		goto j
	}
	Cg = 0
	Ch = m.G1
	ace = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[159])))
	acf = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[136])))
	acg = m.Env.PyDict_SetItem(m, aL, ace, acf)
	a = m.M
	if acg < Cg {
		iZ = Cg
		goto Z
	}
	Ci = 0
	Cj = m.G1
	ach = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[155])))
	aci = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[149])))
	acj = m.Env.PyDict_SetItem(m, aL, ach, aci)
	a = m.M
	if acj < Ci {
		iZ = Ci
		goto Z
	}
	Ck = 0
	Cl = m.G1
	ack = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[192])))
	acl = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[196])))
	acm = m.Env.PyDict_SetItem(m, aL, ack, acl)
	a = m.M
	if acm < Ck {
		iZ = Ck
		goto Z
	}
	Cm = 0
	Cn = m.G1
	acn = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[135])))
	aco = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[197])))
	acp = m.Env.PyDict_SetItem(m, aL, acn, aco)
	a = m.M
	if acp < Cm {
		iZ = Cm
		goto Z
	}
	Co = 0
	Cp = m.G1
	acq = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[193])))
	acr = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[198])))
	acs = m.Env.PyDict_SetItem(m, aL, acq, acr)
	a = m.M
	if acs < Co {
		kS = Co
		goto bk
	}
	Cq = 0
	Cr = m.G1
	act = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[139])))
	acu = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[140])))
	acv = m.Env.PyDict_SetItem(m, aL, act, acu)
	a = m.M
	if acv < Cq {
		kS = Cq
		goto bk
	}
	iY = 0
	hg = m.G1
	acw = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[330])))
	acx = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[133])))
	acy = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[55])))
	acz = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[331])))
	bU = Fn8472(m, hg+807664, iY, acw, iY, acx, acy, acz)
	a = m.M
	if bU == iY {
		kS = iY
		goto bk
	}
	acA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	acB = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(acB)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(bU)+64)) = kO
	Cs = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < Cs {
		goto iA
	}
	*(*int32)(unsafe.Add(a, uint32(kO))) = Cs + 1
iA:
	*(*int32)(unsafe.Add(a, uint32(bU)+76)) = aL
	hh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hh {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = hh + 1
	if hh == 1073741823 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = hh
	if hh != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bl:
	acC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	acD = m.G11
	acE = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(acE)+uint32(_consts[333])))
	if acC != acD {
		goto iB
	}
	acF = m.Env.PyDict_SetItem(m, c, Ct, bU)
	a = m.M
	Cu = acF
iC:
	if 0 <= Cu {
		goto iD
	}
	hi = 0
	j = iX
	i = c
	k = hi
	l = hi
	n = hi
	o = bU
	p = hi
	q = hi
	goto b
Z:
	CW = 0
	A = iX
	B = c
	C = CW
	D = iZ
	E = CW
	F = aL
	goto e
bk:
	CV = 0
	A = iX
	B = c
	C = CV
	D = kS
	E = CV
	F = aL
	goto e
iB:
	acG = m.Env.PyObject_SetItem(m, c, Ct, bU)
	a = m.M
	Cu = acG
	goto iC
iD:
	Cv = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Cv {
		goto eV
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = Cw
	if Cw != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
eV:
	dU = 779
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		av = dU
		aw = c
		goto j
	}
	Cx = m.G1
	acH = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[159])))
	acI = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[136])))
	acJ = m.Env.PyDict_SetItem(m, au, acH, acI)
	a = m.M
	if acJ < 0 {
		H = dU
		I = c
		J = au
		goto f
	}
	Cy = m.G1
	acK = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[155])))
	acL = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[152])))
	acM = m.Env.PyDict_SetItem(m, au, acK, acL)
	a = m.M
	if acM < 0 {
		H = dU
		I = c
		J = au
		goto f
	}
	Cz = m.G1
	acN = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[135])))
	acO = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[197])))
	acP = m.Env.PyDict_SetItem(m, au, acN, acO)
	a = m.M
	if acP < 0 {
		H = dU
		I = c
		J = au
		goto f
	}
	CA = m.G1
	acQ = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[139])))
	acR = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[140])))
	acS = m.Env.PyDict_SetItem(m, au, acQ, acR)
	a = m.M
	if acS < 0 {
		H = dU
		I = c
		J = au
		goto f
	}
	hj = m.G1
	kP = 0
	acT = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[334])))
	acU = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[133])))
	acV = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[55])))
	acW = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[335])))
	bV = Fn8472(m, hj+807680, kP, acT, kP, acU, acV, acW)
	a = m.M
	if bV == kP {
		H = dU
		I = c
		J = au
		goto f
	}
	acX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	acY = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(acY)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(bV)+64)) = kQ
	CB = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < CB {
		goto iE
	}
	*(*int32)(unsafe.Add(a, uint32(kQ))) = CB + 1
iE:
	*(*int32)(unsafe.Add(a, uint32(bV)+76)) = au
	hk = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hk {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = hk + 1
	if hk == 1073741823 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = hk
	if hk != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bm:
	acZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac0 = m.G11
	ac1 = m.G1
	CC = *(*int32)(unsafe.Add(a, uint32(ac1)+uint32(_consts[336])))
	if acZ != ac0 {
		goto iF
	}
	ac2 = m.Env.PyDict_SetItem(m, c, CC, bV)
	a = m.M
	CD = ac2
iG:
	CE = 0
	if CE <= CD {
		goto iH
	}
	CF = 0
	A = dU
	B = c
	C = CF
	D = CE
	E = CF
	F = bV
	goto e
iF:
	ac3 = m.Env.PyObject_SetItem(m, c, CC, bV)
	a = m.M
	CD = ac3
	goto iG
iH:
	CG = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < CG {
		goto eW
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = CH
	if CH != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
eW:
	CI = m.G1
	ac4 = *(*int32)(unsafe.Add(a, uint32(CI)+uint32(_consts[58])))
	ac5 = *(*int32)(unsafe.Add(a, uint32(CI)+uint32(_consts[293])))
	CJ = 600
	ac6 = m.G8
	dV = Fn8473(m, ac6, ac5, ac4, c)
	a = m.M
	if dV == 0 {
		av = CJ
		aw = c
		goto j
	}
	ac7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dV)
	a = m.M
	CK = 0
	CL = m.G1
	ac8 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[55])))
	ac9 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[293])))
	ada = m.Env.PyDict_SetItem(m, ac8, ac9, dV)
	a = m.M
	if !(CK <= ada) {
		CM = 0
		A = CJ
		B = c
		C = CM
		D = CK
		E = CM
		F = dV
		goto e
	}
	CN = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < CN {
		goto eX
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = CO
	if CO != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
eX:
	CP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < CP {
		goto eY
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = CQ
	if CQ != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
eY:
	fi = m.Env.PyDict_New(m)
	a = m.M
	if fi == 0 {
		goto d
	}
	CR = 0
	CS = m.G1
	adb = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[55])))
	adc = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[337])))
	add = m.Env.PyDict_SetItem(m, adb, adc, fi)
	a = m.M
	if !(CR <= add) {
		kR = 0
		hH = 1
		hI = fi
		hJ = kR
		hK = kR
		hL = CR
		hM = kR
		goto W
	}
	CT = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < CT {
		goto q
	}
	CU = CT + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = CU
	if CU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
	goto q
e3:
	adl = m.Env.PyErr_Occurred(m)
	a = m.M
	if adl != 0 {
		goto q
	}
	adm = m.G1
	adn = m.G3
	ado = *(*int32)(unsafe.Add(a, uint32(adn)))
	m.Env.PyErr_SetString(m, ado, adm+46639)
	a = m.M
	goto q
e5:
	Ey = 0
	goto e6
}
