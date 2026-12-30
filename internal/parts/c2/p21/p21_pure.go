//go:build !arm64 && !amd64

package p21

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p20"
	"unsafe"
)

func Fn4396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var gG, vK, b, jF, eo, jG, vL, jH, jI, dk, vM, vN, jJ, jK, jL, jM int32
	var jN, jO, f, jP, jQ, vO, vP, gH, gI, jR, jS, jT, jU, dl, bR, jV int32
	var jW, jX, c, jY, jZ, j0, j1, j2, vQ, j3, vR, vS, aB, bl, j4, j5 int32
	var vT, vU, vV, j6, dm, vW, vX, vY, vZ, d, dn, j7, v0, gJ, v1, do int32
	var j8, j9, v2, v3, v4, ka, at, v5, v6, gK, gL, kb, kc, kd, ke, dp int32
	var kf, bS, kg, v7, bm, kh, ki, kj, kk, kl, km, kn, v8, v9, wa, wb int32
	var wc, wd, we, dq, ae, ko, kp, kq, wf, wg, L, kr, ks, kt, wh, wi int32
	var ku, kv, kw, kx, ky, ep, bn, wj, kz, gM, wk, gN, eq, er, es, kA int32
	var et, l, dr, kB, gO, h, au, g, j, wl, wm, kC, wn, gP, kD, gQ int32
	var kE, kF, gR, gS, kG, kH, wo, wp, wq, kI, kJ, wr, ws, aC, eu, wt int32
	var wu, gT, gU, kK, kL, kM, kN, bT, kO, ev, kP, wv, ww, wx, bo, kQ int32
	var q, kR, kS, kT, kU, kV, kW, kX, gV, kY, wy, wz, kZ, k0, ew, k1 int32
	var wA, k2, gW, k3, k4, ds, wB, wC, wD, wE, gX, k5, k6, k7, wF, wG int32
	var wH, ex, k8, gY, k9, la, lb, gZ, dt, du, lc, ld, N, le, lf, wI int32
	var g0, bp, dv, lg, wJ, wK, ey, lh, li, lj, lk, ll, e, i, wL, lm int32
	var wM, ln, wN, wO, O, lo, wP, lp, wQ, lq, wR, wS, bU, wT, wU, ez int32
	var lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, wV, lB, wW, lC, wX, wY int32
	var P, lD, wZ, lE, w0, lF, w1, w2, bV, w3, w4, eA, lG, lH, lI, lJ int32
	var lK, lL, g1, lM, lN, w5, lO, w6, lP, w7, w8, Q, lQ, w9, lR, xa int32
	var lS, xb, xc, bW, xd, xe, eB, lT, lU, lV, lW, lX, lY, g2, lZ, l3 int32
	var xf, l4, xg, l5, xh, xi, R, l6, xj, l7, xk, l8, xl, xm, bX, xn int32
	var xo, eC, l9, ma, mb, mc, md, me, g3, mf, mg, xp, mh, xq, mi, xr int32
	var xs, S, mj, xt, mk, xu, ml, xv, xw, bY, xx, xy, eD, mm, mn, mo int32
	var mp, mq, mr, g4, ms, mt, xz, mu, xA, mv, xB, xC, T, mw, xD, mx int32
	var xE, my, xF, xG, bZ, xH, xI, eE, mz, mA, mB, mC, mD, mE, g5, mF int32
	var mG, xJ, mH, xK, mI, xL, xM, U, mJ, xN, mK, xO, mL, xP, xQ, b0 int32
	var xR, xS, eF, mM, mN, mO, mP, mQ, mR, mS, mT, xT, xU, xV, xW, mU int32
	var mV, mW, mX, xX, xY, xZ, x0, mY, mZ, m0, m1, m2, x1, x2, m3, m4 int32
	var m5, eG, m6, x3, m7, g6, eH, D, m8, av, af, ag, x4, x5, m9, x6 int32
	var g7, na, g8, nb, g9, nc, ha, nd, ne, x7, x8, x9, nf, ng, eI, t int32
	var nh, ya, yb, ni, nj, eJ, nk, yc, nl, hb, nm, nn, dw, yd, ye, yf int32
	var yg, hc, no, np, nq, yh, yi, yj, eK, nr, hd, ns, nt, he, nu, dx int32
	var dy, nv, nw, V, nx, ny, yk, hf, bq, dz, yl, ym, nz, nA, nB, nC int32
	var nD, aw, ax, br, nE, yn, nF, nG, bs, bt, nH, nI, yo, yp, eL, nJ int32
	var nK, nL, nM, nN, nO, nP, yq, nQ, nR, yr, ys, yt, hg, hh, nS, nT int32
	var nU, nV, nW, nX, hi, nY, nZ, n0, hj, hk, n1, hl, eM, eN, n2, n3 int32
	var n4, yu, n5, n6, yv, yw, yx, hm, n7, n8, n9, oa, ob, oc, eO, n int32
	var od, oe, yy, of, yz, og, yA, yB, ah, eP, oh, oi, yC, yD, hn, oj int32
	var ho, ok, ol, om, on, oo, yE, op, yF, hp, yG, dA, oq, or, yH, yI int32
	var yJ, yK, yL, os, an, dB, yM, yN, yO, yP, hq, yQ, b1, eQ, hr, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, yR, yS, hC, hD, ot, ou, ov int32
	var ow, b2, bu, ox, oy, yT, yU, bv, oz, o, oA, oB, oC, oD, oE, oF int32
	var oG, oH, hE, oI, oJ, oK, yV, oL, oM, yW, yX, oN, oO, eR, oP, yY int32
	var oQ, hF, oR, oS, dC, yZ, y0, y1, y2, y3, hG, oT, y4, oU, oV, y5 int32
	var y6, y7, y8, eS, oW, hH, oX, oY, oZ, hI, dD, dE, o0, o1, y9, W int32
	var o2, o3, za, hJ, bw, dF, o4, zb, zc, zd, dG, o5, o6, o7, o8, o9 int32
	var dH, dI, ze, pa, zf, pb, zg, pc, pd, k, X, zh, pe, zi, pf, zj int32
	var zk, r, pg, ph, eT, aD, b3, pi, zl, pj, zm, pk, zn, zo, E, zp int32
	var pl, zq, zr, zs, hK, zt, zu, pm, pn, zv, po, aE, pp, zw, pq, pr int32
	var ps, pt, zx, zy, hL, hM, pu, pv, zz, aF, b4, bx, hN, pw, px, eU int32
	var zA, hO, by, bz, zB, zC, hP, py, pz, ay, pA, pB, pC, pD, dJ, zD int32
	var zE, zF, b5, pE, pF, pG, pH, zG, pI, pJ, pK, pL, pM, zH, zI, eV int32
	var pN, pO, pP, pQ, pR, pS, pT, pU, pV, zJ, pW, zK, pX, zL, zM, Y int32
	var pY, pZ, p0, bA, p1, zN, p2, zO, p3, zP, zQ, aG, zR, p4, zS, zT int32
	var zU, zV, zW, bB, p5, p6, eW, zX, zY, bC, bD, hQ, zZ, z0, hR, p7 int32
	var p8, az, p9, qa, qb, qc, dK, z1, z2, z3, b6, qd, qe, qf, qg, z4 int32
	var qh, qi, qj, qk, ql, z5, z6, eX, qm, qn, qo, qp, qq, qr, hS, qs int32
	var qt, z7, qu, z8, qv, z9, Aa, Z, qw, qx, qy, aH, qz, Ab, qA, Ac int32
	var qB, Ad, Ae, aI, Af, qC, Ag, Ah, Ai, Aj, Ak, aJ, qD, qE, aK, qF int32
	var Al, qG, Am, bE, hT, ai, qH, eY, dL, An, Ao, Ap, qI, b7, qJ, qK int32
	var Aq, qL, qM, hU, hV, hW, eZ, e0, dM, e1, dN, e2, dO, Ar, As, ao int32
	var G, qN, dP, At, Au, Av, qO, aL, qP, qQ, Aw, qR, qS, hX, hY, hZ int32
	var h0, h1, qT, qU, qV, qW, qX, Ax, Ay, e3, qY, qZ, q0, q1, q2, q3 int32
	var h2, q4, q5, Az, q6, AA, q7, AB, AC, aa, q8, q9, ra, aM, rb, AD int32
	var rc, AE, rd, AF, AG, aN, AH, re, AI, AJ, AK, AL, AM, aO, rf, rg int32
	var aP, rh, AN, ri, AO, bF, h3, aj, rj, e4, dQ, AP, AQ, AR, rk, b8 int32
	var rl, rm, AS, rn, ro, h4, h5, h6, e5, e6, e7, e8, dR, dS, dT, AT int32
	var AU, ap, H, rp, dU, AV, AW, AX, rq, aQ, rr, rs, AY, rt, ru, h7 int32
	var h8, h9, ia, ib, rv, rw, rx, ry, rz, AZ, A0, e9, rA, rB, rC, rD int32
	var rE, rF, ic, rG, rH, A1, rI, A2, rJ, A3, A4, ab, rK, rL, rM, aR int32
	var rN, A5, rO, A6, rP, A7, A8, aS, A9, rQ, Ba, Bb, Bc, Bd, Be, aT int32
	var rR, rS, aU, rT, Bf, rU, Bg, bG, id, ak, rV, fa, dV, Bh, Bi, Bj int32
	var rW, b9, rX, rY, Bk, rZ, r0, ie, ig, ih, fb, fc, fd, fe, dW, dX int32
	var dY, Bl, Bm, aq, I, r1, dZ, Bn, Bo, Bp, r2, aV, r3, r4, Bq, r5 int32
	var r6, ii, ij, ik, il, im, r7, r8, r9, sa, sb, Br, Bs, ff, sc, sd int32
	var se, sf, sg, sh, in, si, sj, Bt, sk, Bu, sl, Bv, Bw, ac, sm, sn int32
	var so, aW, sp, Bx, sq, By, sr, Bz, BA, aX, BB, ss, BC, BD, BE, BF int32
	var BG, aY, st, su, aZ, sv, BH, sw, BI, bH, io, al, sx, fg, d0, BJ int32
	var BK, BL, sy, ca, sz, sA, BM, sB, sC, ip, iq, ir, fh, fi, d1, fj int32
	var d2, fk, d3, BN, BO, ar, J, sD, d4, BP, BQ, BR, sE, a0, sF, sG int32
	var BS, sH, sI, is, it, iu, iv, iw, sJ, sK, sL, sM, sN, BT, BU, fl int32
	var sO, sP, sQ, sR, sS, sT, ix, sU, sV, BV, sW, BW, sX, BX, BY, ad int32
	var sY, sZ, s0, a1, s1, BZ, s2, B0, s3, B1, B2, a2, B3, s4, B4, B5 int32
	var B6, B7, B8, a3, s5, s6, a4, s7, B9, s8, Ca, bI, iy, am, s9, fm int32
	var d5, Cb, Cc, Cd, ta, cb, tb, tc, Ce, td, te, iz, iA, iB, fn, fo int32
	var fp, fq, d6, d7, d8, Cf, Cg, as, K, tf, d9, Ch, Ci, Cj, tg, a5 int32
	var th, ti, Ck, tj, tk, iC, iD, iE, iF, iG, tl, tm, tn, to, tp, Cl int32
	var Cm, fr, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB, tC, tD int32
	var tE, tF, tG, tH, tI, cc, cd, ce, iH, iI, iJ, iK, tJ, tK, tL, cf int32
	var cg, ch, iL, iM, iN, iO, tM, tN, tO, ci, cj, ck, iP, iQ, iR, iS int32
	var tP, tQ, tR, cl, cm, cn, iT, iU, iV, iW, tS, tT, tU, tV, tW, iX int32
	var tX, tY, co, cp, cq, iY, iZ, i0, i1, tZ, t0, t1, t2, t3, t4, i2 int32
	var t5, a6, a7, t6, t7, t8, i3, t9, ua, ub, uc, ud, ue, i4, uf, ea int32
	var eb, ug, uh, ui, i5, uj, ec, ed, uk, ul, um, un, uo, fs, ee, up int32
	var uq, ur, Cn, Co, us, ut, Cp, Cq, Cr, Cs, uu, i6, ef, eg, eh, ei int32
	var ej, ek, el, em, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, aA, uv int32
	var bJ, bK, bL, bM, bN, bO, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF int32
	var uG, cr, uH, uI, bi, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT int32
	var uU, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, uV, bj int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, uW, uX int32
	var jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, ft, fu int32
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, uY int32
	var uZ, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, u0, u1, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, bP, fV int32
	var fW, fX, u2, u3, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int32
	var u4, u5, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, bQ, gB, gC, u6 int32
	var u7, jy, jz, jA, bk, u, v, p, w, s, x, F, y, z, A, B int32
	var C, gD, u8, u9, gE, va, vb, gF, vc, vd, ve, Ct, vf, vg, vh, jB int32
	var vi, vj, vk, vl, vm, vn, vo, jC, vp, vq, dc, dd, jD, en, de, jE int32
	var df, dg, dh, di, dj, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB int32
	var vC, vD, vE, vF, vG, vH, vI int32
	var vJ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vM, wc, wE, wH, yg, yj, yt, yx, y2, y7, zs, zU, Ai, AK, Bc, BE
	_, _ = B6, Cr
	gG = 0
	vK = m.G0
	b = vK - 320
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gG
	jF = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[0])))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[1])))
	if jG < 1 {
		goto az
	}
	vL = *(*int32)(unsafe.Add(a, uint32(eo)+16))
	if vL != 16 {
		goto az
	}
	jH = m.G1
	jI = jG + -1
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[1]))) = jI
	dk = *(*int32)(unsafe.Add(a, uint32(jH+933828+jI<<2)+1928))
	vJ = 0
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = vJ
	*(*int64)(unsafe.Add(a, uint32(dk))) = vJ
	vM = m.Env.PyObject_Init(m, dk, eo)
	a = m.M
	m.Env.PyObject_GC_Track(m, dk)
	a = m.M
	f = dk
dv:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	jP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jP {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jP + 1
dw:
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jQ {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jQ + 1
dx:
	vO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vP = m.G27
	if vO == vP {
		goto dy
	}
	dl = l0
	bR = 0
	jV = b + 276
	jW = -2147483648
dz:
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = jX
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bR
	c = Fn4260(m, dl, jV, jW)
	a = m.M
	if bR == jX {
		goto B
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < jY {
		goto B
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = jZ
	if jZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
B:
	j0 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < j0 {
		goto aA
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = j1
	if j1 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
aA:
	j2 = 0
	if c != 0 {
		goto dA
	}
	jy = j2
	jz = f
	jA = 454
aB:
	bk = 0
	u = bk
	v = jy
	p = b
	w = jz
	s = bk
	x = bk
	F = jA
	y = bk
	z = bk
	A = bk
	B = bk
	C = bk
a:
	gD = *(*int32)(unsafe.Add(a, uint32(p)+304))
	if gD == 0 {
		goto C
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < u8 {
		goto C
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = u9
	if u9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
C:
	gE = *(*int32)(unsafe.Add(a, uint32(p)+300))
	if gE == 0 {
		goto D
	}
	va = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < va {
		goto D
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = vb
	if vb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
D:
	gF = *(*int32)(unsafe.Add(a, uint32(p)+296))
	if gF == 0 {
		goto E
	}
	vc = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < vc {
		goto E
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = vd
	if vd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
E:
	ve = m.G1
	Fn4266(m, ve+68475, F, ve+1361)
	a = m.M
	if s != 0 {
		goto dB
	}
	dc = u
	dd = v
	jD = p
	en = w
	de = x
	jE = 0
	df = y
	dg = z
	dh = A
	di = B
	dj = C
aC:
	if df == 0 {
		goto F
	}
	vr = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < vr {
		goto F
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = vs
	if vs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
F:
	if dj == 0 {
		goto G
	}
	vt = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < vt {
		goto G
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = vu
	if vu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
G:
	if de == 0 {
		goto H
	}
	vv = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < vv {
		goto H
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = vw
	if vw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
H:
	if di == 0 {
		goto I
	}
	vx = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < vx {
		goto I
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = vy
	if vy != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
I:
	if dc == 0 {
		goto J
	}
	vz = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < vz {
		goto J
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = vA
	if vA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
J:
	if dh == 0 {
		goto K
	}
	vB = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < vB {
		goto K
	}
	vC = vB + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = vC
	if vC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
K:
	if dg == 0 {
		goto L
	}
	vD = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < vD {
		goto L
	}
	vE = vD + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = vE
	if vE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
L:
	if dd == 0 {
		goto M
	}
	vF = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < vF {
		goto M
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = vG
	if vG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
M:
	vH = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < vH {
		goto aD
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = vI
	if vI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
aD:
	m.G0 = jD + 320
	return jE
aE:
	if 1073741823 < jC {
		goto aF
	}
	vq = jC + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = vq
	if vq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
aF:
	dc = vf
	dd = vp
	jD = vg
	en = vh
	de = vi
	jE = vj
	df = vk
	dg = vl
	dh = vm
	di = vn
	dj = vo
	goto aC
az:
	vN = *(*int32)(unsafe.Add(a, uint32(eo)+152))
	jJ = m.T0[vN].(func(*base.Module, int32, int32) int32)(m, eo, 0)
	a = m.M
	if jJ != 0 {
		f = jJ
		goto dv
	}
	jK = 0
	jL = 429
	jM = m.G5
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < jN {
		jy = jK
		jz = jM
		jA = jL
		goto aB
	}
	jO = m.G5
	*(*int32)(unsafe.Add(a, uint32(jO))) = jN + 1
	jy = jK
	jz = jO
	jA = jL
	goto aB
dy:
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jR = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < jR {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(gI))) = jR + 1
dC:
	jS = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < jS {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(gH))) = jS + 1
dD:
	jT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jT {
		goto aG
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = jU
	if jU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aG:
	dl = gH
	bR = gI
	jV = b + 272
	jW = 1
	goto dz
dA:
	vQ = m.G5
	j3 = *(*int32)(unsafe.Add(a, uint32(vQ)))
	if 1073741823 < j3 {
		goto dE
	}
	vR = m.G5
	*(*int32)(unsafe.Add(a, uint32(vR))) = j3 + 1
dE:
	vS = m.G5
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = vS
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		bl = 0
		u = bl
		v = j2
		p = b
		w = f
		s = c
		x = bl
		F = 458
		y = bl
		z = bl
		A = bl
		B = bl
		C = bl
		goto a
	}
	j4 = 0
	j5 = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[2])))
	vU = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[3])))
	vV = m.Env.PyDict_SetItem(m, aB, vT, vU)
	a = m.M
	if j4 <= vV {
		goto dF
	}
	uH = j4
	uI = 0
dG:
	bi = 0
	uJ = aB
	uK = bi
	uL = 458
	uM = uH
	uN = bi
	uO = bi
	uP = bi
	uQ = uI
	uR = bi
	uS = bi
	uT = bi
	uU = bi
dH:
	i7 = uJ
	i8 = uK
	i9 = uL
	ja = uM
	jb = uN
	jc = uO
	jd = uP
	je = uQ
	jf = 0
	jg = uR
	jh = uS
	ji = uT
	jj = uU
aH:
	uV = 0
	bj = i7
	cs = i8
	ct = i9
	cu = ja
	cv = jb
	cw = jc
	cx = jd
	cy = je
	cz = uV
	cA = uV
	cB = jf
	cC = jg
	cD = jh
	cE = ji
	cF = jj
k:
	uW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < uW {
		goto aI
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = uX
	if uX != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aI:
	jk = cs
	jl = cF
	jm = ct
	jn = cu
	jo = cx
	jp = cw
	jq = cy
	jr = cz
	js = cA
	jt = cB
	ju = cC
	jv = cv
	jw = cD
	jx = cE
dI:
	if jk == 0 {
		cG = jl
		cH = b
		cI = f
		cJ = c
		cK = jm
		cL = jn
		cM = jo
		cN = jp
		cO = jq
		cP = jr
		cQ = js
		cR = jt
		cS = ju
		cT = jv
		cU = jw
		cV = jx
		goto n
	}
	ft = jk
	fu = jl
	fv = b
	fw = f
	fx = c
	fy = jm
	fz = jn
	fA = jo
	fB = jp
	fC = jq
	fD = jr
	fE = js
	fF = jt
	fG = ju
	fH = jv
	fI = jw
	fJ = jx
dJ:
	uY = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < uY {
		cG = fu
		cH = fv
		cI = fw
		cJ = fx
		cK = fy
		cL = fz
		cM = fA
		cN = fB
		cO = fC
		cP = fD
		cQ = fE
		cR = fF
		cS = fG
		cT = fH
		cU = fI
		cV = fJ
		goto n
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = uZ
	if uZ != 0 {
		cG = fu
		cH = fv
		cI = fw
		cJ = fx
		cK = fy
		cL = fz
		cM = fA
		cN = fB
		cO = fC
		cP = fD
		cQ = fE
		cR = fF
		cS = fG
		cT = fH
		cU = fI
		cV = fJ
		goto n
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
	cG = fu
	cH = fv
	cI = fw
	cJ = fx
	cK = fy
	cL = fz
	cM = fA
	cN = fB
	cO = fC
	cP = fD
	cQ = fE
	cR = fF
	cS = fG
	cT = fH
	cU = fI
	cV = fJ
n:
	if cS == 0 {
		fK = cG
		fL = cH
		fM = cI
		fN = cJ
		fO = cK
		fP = cL
		fQ = cM
		fR = cN
		fS = cO
		fT = cP
		fU = cQ
		bP = cR
		fV = cT
		fW = cU
		fX = cV
		goto N
	}
	cW = cG
	cX = cH
	cY = cI
	cZ = cJ
	c0 = cK
	c1 = cL
	c2 = cM
	c3 = cN
	c4 = cO
	c5 = cP
	c6 = cQ
	c7 = cR
	c8 = cS
	c9 = cT
	da = cU
	db = cV
O:
	u0 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < u0 {
		fK = cW
		fL = cX
		fM = cY
		fN = cZ
		fO = c0
		fP = c1
		fQ = c2
		fR = c3
		fS = c4
		fT = c5
		fU = c6
		bP = c7
		fV = c9
		fW = da
		fX = db
		goto N
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = u1
	if u1 != 0 {
		fK = cW
		fL = cX
		fM = cY
		fN = cZ
		fO = c0
		fP = c1
		fQ = c2
		fR = c3
		fS = c4
		fT = c5
		fU = c6
		bP = c7
		fV = c9
		fW = da
		fX = db
		goto N
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	fK = cW
	fL = cX
	fM = cY
	fN = cZ
	fO = c0
	fP = c1
	fQ = c2
	fR = c3
	fS = c4
	fT = c5
	fU = c6
	bP = c7
	fV = c9
	fW = da
	fX = db
N:
	if bP == 0 {
		goto P
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < u2 {
		goto P
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = u3
	if u3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
P:
	fY = fL
	fZ = fM
	f0 = fN
	f1 = fX
	f2 = fO
	f3 = fP
	f4 = fV
	f5 = fQ
	f6 = fR
	f7 = fS
	f8 = fT
	f9 = fU
	ga = fW
	gb = fK
aJ:
	if f9 == 0 {
		gr = fY
		gs = fZ
		gt = f0
		gu = f1
		gv = f2
		gw = f3
		gx = f4
		gy = f5
		gz = f6
		gA = f7
		bQ = f8
		gB = ga
		gC = gb
		goto Q
	}
	gc = fY
	gd = fZ
	ge = f0
	gf = f1
	gg = f2
	gh = f3
	gi = f4
	gj = f5
	gk = f6
	gl = f7
	gm = f8
	gn = f9
	gp = ga
	gq = gb
dK:
	u4 = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < u4 {
		gr = gc
		gs = gd
		gt = ge
		gu = gf
		gv = gg
		gw = gh
		gx = gi
		gy = gj
		gz = gk
		gA = gl
		bQ = gm
		gB = gp
		gC = gq
		goto Q
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = u5
	if u5 != 0 {
		gr = gc
		gs = gd
		gt = ge
		gu = gf
		gv = gg
		gw = gh
		gx = gi
		gy = gj
		gz = gk
		gA = gl
		bQ = gm
		gB = gp
		gC = gq
		goto Q
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
	gr = gc
	gs = gd
	gt = ge
	gu = gf
	gv = gg
	gw = gh
	gx = gi
	gy = gj
	gz = gk
	gA = gl
	bQ = gm
	gB = gp
	gC = gq
Q:
	if bQ == 0 {
		goto R
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < u6 {
		goto R
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = u7
	if u7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
R:
	u = gB
	v = gC
	p = gr
	w = gs
	s = gt
	x = gu
	F = gv
	y = gw
	z = gx
	A = gy
	B = gz
	C = gA
	goto a
dF:
	j6 = 0
	dm = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[4])))
	vX = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[5])))
	vY = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[6])))
	vZ = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[7])))
	d = Fn4264(m, dm+793040, j6, vW, f, vX, vY, vZ)
	a = m.M
	if d == 0 {
		uH = 0
		uI = j6
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aB
	dn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dn {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dn + 1
	if dn == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dn
	if dn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
S:
	j7 = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[6])))
	gJ = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[8])))
	v1 = *(*int32)(unsafe.Add(a, uint32(gJ)+12))
	do = m.Env.X_PyDict_GetItem_KnownHash(m, v0, gJ, v1)
	a = m.M
	if do == 0 {
		goto dL
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < j8 {
		at = do
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = j8 + 1
	at = do
aK:
	v5 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	v6 = m.G27
	if v5 == v6 {
		goto dM
	}
	dp = at
	kf = b + 276
	bS = 0
	kg = -2147483647
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bS
	v7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = v7
	bm = Fn4260(m, dp, kf, kg)
	a = m.M
	if bS == 0 {
		goto T
	}
	kh = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kh {
		goto T
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ki
	if ki != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
T:
	kj = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < kj {
		goto aL
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = kk
	if kk != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
aL:
	if bm == 0 {
		goto U
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	km = *(*int32)(unsafe.Add(a, uint32(kl)+56))
	if km == 0 {
		goto dO
	}
	kn = *(*int32)(unsafe.Add(a, uint32(km)+4))
	if kn != 0 {
		goto dP
	}
dO:
	v8 = *(*int32)(unsafe.Add(a, uint32(kl)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v8
	v9 = m.G1
	wa = m.G10
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	wc = m.Env.PyErr_Format(m, wb, v9+64768, b)
	a = m.M
dQ:
	ae = 0
	ft = bm
	fu = ae
	fv = b
	fw = f
	fx = c
	fy = 468
	fz = d
	fA = ae
	fB = ae
	fC = ae
	fD = ae
	fE = ae
	fF = ae
	fG = ae
	fH = ae
	fI = ae
	fJ = ae
	goto dJ
aM:
	cr = 0
	u = cr
	v = uG
	p = b
	w = f
	s = c
	x = cr
	F = 468
	y = d
	z = cr
	A = cr
	B = cr
	C = cr
	goto a
U:
	uG = 0
	goto aM
dL:
	j9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j9 == 0 {
		goto dR
	}
	v2 = m.G13
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	v4 = m.Env.PyErr_GivenExceptionMatches(m, j9, v3)
	a = m.M
	if v4 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dR:
	ka = Fn4269(m, gJ)
	a = m.M
	if ka == 0 {
		goto U
	}
	at = ka
	goto aK
dM:
	gK = *(*int32)(unsafe.Add(a, uint32(at)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(at)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < kb {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = kb + 1
dS:
	kc = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < kc {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(gK))) = kc + 1
dT:
	kd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kd {
		goto aN
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ke
	if ke != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aN:
	dp = gK
	kf = b + 272
	bS = gL
	kg = 2
	goto dN
dU:
	ko = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ko {
		goto aO
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = kp
	if kp != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aO:
	kq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = kq
	wf = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dq
	L = Fn4260(m, wg, b+276, -2147483647)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < kr {
		goto aP
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = ks
	if ks != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
aP:
	if L == 0 {
		uG = kq
		goto aM
	}
	kt = *(*int32)(unsafe.Add(a, uint32(L)+4))
	wh = m.G28
	if kt == wh {
		goto dV
	}
	wi = m.G29
	if kt != wi {
		goto dW
	}
dV:
	ku = *(*int32)(unsafe.Add(a, uint32(L)))
	if ku <= 1073741823 {
		goto dX
	}
	et = 0
	l = L
	dr = 0
V:
	kB = b + 272 | 4
	gO = 0
	h = gO
	au = et
	g = gO
	j = gO
W:
	if dr != 0 {
		goto dY
	}
	wl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	wm = m.G28
	kC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if wl != wm {
		goto dZ
	}
	if kC <= au {
		goto o
	}
	wn = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(wn+au<<2)))
	kD = *(*int32)(unsafe.Add(a, uint32(gP)))
	if kD < 1073741824 {
		kF = kD
		gR = gP
		goto aQ
	}
	gS = gP
aR:
	eO = au + 1
	n = gS
d0:
	if j == 0 {
		goto X
	}
	od = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < od {
		goto X
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = oe
	if oe != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	yy = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[10])))
	yz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	og = *(*int32)(unsafe.Add(a, uint32(yz)+72))
	if og == 0 {
		goto d1
	}
	yA = m.T0[og].(func(*base.Module, int32, int32) int32)(m, n, of)
	a = m.M
	ah = yA
d2:
	eP = 0
	if ah == eP {
		goto aS
	}
	oh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < oh {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = oh + 1
d3:
	oi = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = yC
	yD = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ah
	hn = m.Env.PyObject_VectorcallMethod(m, yD, b+272, int32(-2147483646), int32(0))
	a = m.M
	oj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < oj {
		goto Y
	}
	ho = oj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ho
	if ho != 0 {
		ol = ho
		goto d4
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	ok = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ok {
		goto Y
	}
	ol = ok
d4:
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = om
	if om != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Y:
	if hn == 0 {
		goto aS
	}
	if h == 0 {
		goto Z
	}
	on = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < on {
		goto Z
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = oo
	if oo != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	yE = m.G5
	if hn == yE {
		goto d5
	}
	k = hn
	X = g
d6:
	zh = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[13])))
	zi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(zi)+72))
	if pf == 0 {
		goto d7
	}
	zj = m.T0[pf].(func(*base.Module, int32, int32) int32)(m, c, pe)
	a = m.M
	r = zj
d8:
	if r != 0 {
		goto d9
	}
	bJ = k
	bK = 478
	bL = X
	bM = n
	bN = l
	bO = eP
d:
	uw = 0
	ux = bJ
	uy = bK
	uz = uw
	uA = uw
	uB = bL
	uC = bM
	uD = bN
	uE = bO
ea:
	uF = 0
	gc = b
	gd = f
	ge = c
	gf = ux
	gg = uy
	gh = d
	gi = uz
	gj = uA
	gk = uB
	gl = uC
	gm = uF
	gn = uD
	gp = uE
	gq = uF
	goto dK
dP:
	wd = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[14])))
	dq = m.T0[kn].(func(*base.Module, int32, int32) int32)(m, bm, we)
	a = m.M
	if dq != 0 {
		goto dU
	}
	goto dQ
aS:
	bJ = h
	bK = 469
	bL = g
	bM = n
	bN = l
	bO = eP
	goto d
aT:
	bJ = uv
	bK = 471
	bL = g
	bM = n
	bN = l
	bO = eP
	goto d
c:
	aA = 0
	if a8 == aA {
		jk = a9
		jl = aA
		jm = ba
		jn = d
		jo = aA
		jp = bb
		jq = bc
		jr = bd
		js = be
		jt = bf
		ju = bg
		jv = aA
		jw = aA
		jx = bh
		goto dI
	}
	bj = a8
	cs = a9
	ct = ba
	cu = d
	cv = aA
	cw = bb
	cx = aA
	cy = bc
	cz = bd
	cA = be
	cB = bf
	cC = bg
	cD = aA
	cE = bh
	cF = aA
	goto k
l:
	em = 0
	cW = em
	cX = b
	cY = f
	cZ = c
	c0 = ef
	c1 = d
	c2 = em
	c3 = eg
	c4 = eh
	c5 = em
	c6 = ei
	c7 = em
	c8 = ej
	c9 = em
	da = ek
	db = el
	goto O
aU:
	uq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < uq {
		goto aV
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ur
	if ur != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aV:
	Cn = m.G5
	Co = Fn4398(m)
	a = m.M
	if Co != 0 {
		uu = Cn
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = up
	us = m.G1
	if bw != 0 {
		goto ec
	}
	ut = 27185
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = us + ut
	Cp = m.G17
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)))
	Cr = m.Env.PyErr_Format(m, Cq, us+52540, b+160)
	a = m.M
	Cs = m.G5
	uu = Cs
eb:
	i6 = 0
	a8 = bw
	a9 = i6
	ba = 471
	bb = g
	bc = n
	bd = 0
	be = l
	bf = i6
	bg = i6
	bh = uu
	goto c
p:
	ee = 0
	bj = r
	cs = ee
	ct = ph
	cu = d
	cv = ee
	cw = X
	cx = ee
	cy = n
	cz = r
	cA = l
	cB = aD
	cC = ee
	cD = fs
	cE = k
	cF = ee
	goto k
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = uj
	if ec == 0 {
		goto aa
	}
	uk = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < uk {
		goto aa
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = ul
	if ul != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
aa:
	um = 0
	if ed == um {
		goto ab
	}
	un = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < un {
		goto ab
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = uo
	if uo != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
ab:
	a8 = r
	a9 = bx
	ba = 478
	bb = X
	bc = n
	bd = r
	be = l
	bf = aD
	bg = um
	bh = k
	goto c
ac:
	uj = pD
	ec = hP
	ed = ay
	goto aW
aX:
	i5 = 0
	fY = b
	fZ = f
	f0 = c
	f1 = k
	f2 = ug
	f3 = d
	f4 = i5
	f5 = i5
	f6 = X
	f7 = n
	f8 = uh
	f9 = l
	ga = i5
	gb = ui
	goto aJ
m:
	ug = ea
	uh = eb
	ui = 0
	goto aX
aY:
	a8 = i4
	a9 = uc
	ba = ud
	bb = X
	bc = n
	bd = ue
	be = l
	bf = i4
	bg = uf
	bh = k
	goto c
aZ:
	Fn4244(m, t9)
	a = m.M
	Fn4244(m, ub)
	a = m.M
	uc = ua
	ud = 480
	ue = bA
	i4 = Y
	uf = p0
	goto aY
q:
	i3 = 0
	t9 = i3
	ua = i3
	ub = i3
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = t8
	t9 = t6
	ua = bB
	ub = t7
	goto aZ
ad:
	t6 = hR
	t7 = az
	t8 = qc
	goto a0
b:
	ug = a6
	uh = 0
	ui = a7
	goto aX
a1:
	a8 = t2
	a9 = t3
	ba = t4
	bb = X
	bc = n
	bd = i2
	be = l
	bf = i2
	bg = t5
	bh = k
	goto c
a2:
	Fn4244(m, t1)
	a = m.M
	Fn4244(m, t0)
	a = m.M
	t2 = aH
	t3 = tZ
	t4 = 482
	i2 = Z
	t5 = qy
	goto a1
r:
	i1 = 0
	tZ = i1
	t0 = i1
	t1 = i1
	goto a2
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iY
	tZ = aJ
	t0 = iZ
	t1 = i0
	goto a2
e:
	iY = cp
	iZ = co
	i0 = cq
	goto ae
a3:
	a8 = iX
	a9 = tV
	ba = tW
	bb = X
	bc = n
	bd = iX
	be = l
	bf = tX
	bg = tY
	bh = k
	goto c
a4:
	Fn4244(m, tT)
	a = m.M
	Fn4244(m, tU)
	a = m.M
	tV = tS
	tW = 484
	iX = aa
	tX = aM
	tY = ra
	goto a3
s:
	iW = 0
	tS = iW
	tT = iW
	tU = iW
	goto a4
af:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iT
	tS = aO
	tT = iU
	tU = iV
	goto a4
f:
	iT = cm
	iU = cn
	iV = cl
	goto af
a5:
	Fn4244(m, tQ)
	a = m.M
	Fn4244(m, tR)
	a = m.M
	uc = tP
	ud = 487
	ue = aR
	i4 = ab
	uf = rM
	goto aY
t:
	iS = 0
	tP = iS
	tQ = iS
	tR = iS
	goto a5
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iP
	tP = aT
	tQ = iQ
	tR = iR
	goto a5
g:
	iP = cj
	iQ = ck
	iR = ci
	goto ag
a6:
	Fn4244(m, tO)
	a = m.M
	Fn4244(m, tN)
	a = m.M
	t2 = aW
	t3 = tM
	t4 = 490
	i2 = ac
	t5 = so
	goto a1
u:
	iO = 0
	tM = iO
	tN = iO
	tO = iO
	goto a6
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iL
	tM = aY
	tN = iM
	tO = iN
	goto a6
h:
	iL = cg
	iM = cf
	iN = ch
	goto ah
a7:
	Fn4244(m, tK)
	a = m.M
	Fn4244(m, tL)
	a = m.M
	tV = tJ
	tW = 492
	iX = ad
	tX = a1
	tY = s0
	goto a3
v:
	iK = 0
	tJ = iK
	tK = iK
	tL = iK
	goto a7
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iH
	tJ = a3
	tK = iI
	tL = iJ
	goto a7
i:
	iH = cd
	iI = ce
	iJ = cc
	goto ai
a8:
	tI = 0
	cW = ty
	cX = b
	cY = f
	cZ = c
	c0 = tz
	c1 = d
	c2 = tA
	c3 = tB
	c4 = tC
	c5 = tI
	c6 = tI
	c7 = tD
	c8 = tE
	c9 = tF
	da = tG
	db = tH
	goto O
a9:
	if 1073741823 < gN {
		et = eq
		l = er
		dr = es
		goto V
	}
	kA = gN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kA
	if kA != 0 {
		et = eq
		l = er
		dr = es
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	et = eq
	l = er
	dr = es
	goto V
dW:
	kx = 468
	ky = 0
	ep = m.Env.PyObject_GetIter(m, L)
	a = m.M
	if ep != 0 {
		goto ee
	}
	bn = 0
	ty = bn
	tz = kx
	tA = bn
	tB = bn
	tC = ky
	tD = bn
	tE = L
	tF = bn
	tG = bn
	tH = bn
	goto a8
dX:
	kv = ku + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = kv
	kw = 0
	gN = kv
	eq = kw
	er = L
	es = kw
	goto a9
ee:
	wj = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(wj)+112))
	if kz == 0 {
		gM = 0
		ef = kx
		eg = gM
		eh = ky
		ei = ep
		ej = L
		ek = gM
		el = gM
		goto l
	}
	wk = *(*int32)(unsafe.Add(a, uint32(L)))
	gN = wk
	eq = -1
	er = ep
	es = kz
	goto a9
ef:
	yR = *(*int32)(unsafe.Add(a, uint32(an)+4))
	yS = m.G27
	if yR == yS {
		goto eg
	}
	b2 = an
	bu = 0
	ox = -2147483647
	oy = kB
eh:
	yT = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = yT
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bu
	yU = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[15])))
	if bv == 0 {
		oI = b2
		oJ = bu
		oK = b1
		goto ei
	}
	oz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < oz {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = oz + 1
ej:
	o = m.Env.PyObject_Vectorcall(m, b2, oy, ox, bv)
	a = m.M
	if bu == 0 {
		goto aj
	}
	oA = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < oA {
		goto aj
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = oB
	if oB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aj:
	oC = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < oC {
		goto ba
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = oD
	if oD != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ba:
	oE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < oE {
		goto bb
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = oF
	if oF != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bb:
	oG = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < oG {
		goto bc
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = oH
	if oH != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bc:
	if o != 0 {
		goto ek
	}
	hE = 0
	oI = hE
	oJ = hE
	oK = hE
ei:
	yV = m.G5
	oL = 0
	a8 = oI
	a9 = oJ
	ba = 471
	bb = g
	bc = n
	bd = oL
	be = l
	bf = oK
	bg = oL
	bh = yV
	goto c
ak:
	hB = 0
	bj = hr
	cs = hs
	ct = ht
	cu = d
	cv = hu
	cw = g
	cx = hv
	cy = hw
	cz = hB
	cA = hx
	cB = hB
	cC = hB
	cD = hy
	cE = hz
	cF = hA
	goto k
o:
	kI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kI {
		goto bd
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kJ
	if kJ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bd:
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[16])))
	aC = Fn4257(m, ws)
	a = m.M
	if aC != 0 {
		goto el
	}
	eu = 0
	u = eu
	v = eu
	p = b
	w = f
	s = c
	x = h
	F = 494
	y = d
	z = eu
	A = eu
	B = g
	C = j
	goto a
dY:
	kG = m.T0[dr].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if kG != 0 {
		eO = au
		n = kG
		goto d0
	}
	kH = m.Env.PyErr_Occurred(m)
	a = m.M
	if kH == 0 {
		goto o
	}
	wo = m.G18
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	wq = Fn4290(m, kH, wp)
	a = m.M
	if wq != 0 {
		goto em
	}
	bJ = h
	bK = 468
	bL = g
	bM = j
	bN = l
	bO = 0
	goto d
aQ:
	*(*int32)(unsafe.Add(a, uint32(gR))) = kF + 1
	gS = gR
	goto aR
dZ:
	if kC <= au {
		goto o
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l+16+au<<2)))
	kE = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < kE {
		gS = gQ
		goto aR
	}
	kF = kE
	gR = gQ
	goto aQ
em:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
el:
	wt = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	wu = m.G27
	if wt == wu {
		goto en
	}
	bT = aC
	kO = -2147483647
	ev = 0
	kP = kB
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ev
	wv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d
	ww = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ww
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = wv
	wx = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[15])))
	if bo == 0 {
		kW = bT
		kX = ev
		goto ep
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kQ {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = kQ + 1
eq:
	q = m.Env.PyObject_Vectorcall(m, bT, kP, kO, bo)
	a = m.M
	Fn4244(m, ev)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kR {
		goto be
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = kS
	if kS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
be:
	kT = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kT {
		goto bf
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kU
	if kU != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bf:
	if q != 0 {
		goto er
	}
	kV = 0
	kW = kV
	kX = kV
ep:
	gV = 0
	n7 = kW
	n8 = 494
	n9 = gV
	oa = gV
	ob = gV
	oc = kX
es:
	a8 = n7
	a9 = 0
	ba = n8
	bb = g
	bc = j
	bd = n9
	be = oa
	bf = ob
	bg = oc
	bh = h
	goto c
en:
	gT = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	kK = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < kK {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(gU))) = kK + 1
et:
	kL = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < kL {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = kL + 1
eu:
	kM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kM {
		goto bg
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kN
	if kN != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bg:
	bT = gT
	kO = 2
	ev = gU
	kP = b + 272
	goto eo
er:
	kY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	wy = m.G29
	if kY == wy {
		goto ev
	}
	wz = m.G28
	if kY != wz {
		goto ew
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if kZ != 2 {
		ds = kZ
		goto bh
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < k1 {
		k2 = k0
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = k1 + 1
	wA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	k2 = wA
ex:
	gW = *(*int32)(unsafe.Add(a, uint32(k2)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(gW)))
	if k3 <= 1073741823 {
		la = ew
		lb = k3
		gZ = gW
		goto bi
	}
	dt = ew
	du = gW
bj:
	lc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lc {
		e = dt
		i = du
		goto w
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ld
	if ld == 0 {
		lj = dt
		lk = du
		ll = q
		goto bk
	}
	e = dt
	i = du
w:
	wL = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[13])))
	wM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(wM)+72))
	if ln == 0 {
		goto ey
	}
	wN = m.T0[ln].(func(*base.Module, int32, int32) int32)(m, c, lm)
	a = m.M
	O = wN
ez:
	if O != 0 {
		goto eA
	}
	ly = 0
eB:
	u = e
	v = ly
	p = b
	w = f
	s = c
	x = h
	F = 496
	y = d
	z = 0
	A = i
	B = g
	C = j
	goto a
bl:
	n3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < n3 {
		goto bm
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = n4
	if n4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bm:
	yu = Fn4398(m)
	a = m.M
	if yu != 0 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = n2
	n5 = m.G1
	if bp != 0 {
		goto eD
	}
	n6 = 27185
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n5 + n6
	yv = m.G17
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	yx = m.Env.PyErr_Format(m, yw, n5+52540, b+256)
	a = m.M
eC:
	hm = 0
	n7 = bp
	n8 = 494
	n9 = 0
	oa = hm
	ob = hm
	oc = hm
	goto es
bk:
	m.Env.X_Py_Dealloc(m, ll)
	a = m.M
	e = lj
	i = lk
	goto w
eF:
	le = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < le {
		goto bn
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lf
	if lf != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bn:
	wI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(wI)+112))
	bp = m.T0[g0].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if bp != 0 {
		goto eG
	}
	n2 = 0
	goto bl
bo:
	bJ = h
	bK = 494
	bL = g
	bM = j
	bN = q
	bO = 0
	goto d
ew:
	N = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if N != 0 {
		goto eF
	}
	goto bo
bi:
	*(*int32)(unsafe.Add(a, uint32(gZ))) = lb + 1
	dt = la
	du = gZ
	goto bj
eH:
	ex = *(*int32)(unsafe.Add(a, uint32(q)+16))
	k8 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < k8 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = k8 + 1
eI:
	gY = *(*int32)(unsafe.Add(a, uint32(q)+20))
	k9 = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741824 <= k9 {
		dt = ex
		du = gY
		goto bj
	}
	la = ex
	lb = k9
	gZ = gY
	goto bi
bh:
	if ds < 3 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 2
	wB = m.G1
	wC = m.G17
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	wE = m.Env.PyErr_Format(m, wD, wB+122329, b+224)
	a = m.M
	goto bo
ev:
	k4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if k4 == 2 {
		goto eH
	}
	ds = k4
	goto bh
eJ:
	gX = 0
	k5 = 494
	if ds < gX {
		bJ = h
		bK = k5
		bL = g
		bM = j
		bN = q
		bO = gX
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ds
	k6 = m.G1
	if ds == 1 {
		goto eK
	}
	k7 = 27185
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = k6 + k7
	wF = m.G17
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	wH = m.Env.PyErr_Format(m, wG, k6+52540, b+240)
	a = m.M
	bJ = h
	bK = k5
	bL = g
	bM = j
	bN = q
	bO = gX
	goto d
eK:
	k7 = 122704
	goto eL
eG:
	dv = m.T0[g0].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if dv == 0 {
		n2 = 1
		goto bl
	}
	lg = 0
	wJ = m.T0[g0].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	wK = Fn4397(m, wJ)
	a = m.M
	if !(lg <= wK) {
		ey = 0
		i7 = bp
		i8 = ey
		i9 = 494
		ja = d
		jb = ey
		jc = g
		jd = ey
		je = j
		jf = dv
		jg = N
		jh = lg
		ji = h
		jj = ey
		goto aH
	}
	lh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lh {
		e = bp
		i = dv
		goto w
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = li
	if li != 0 {
		e = bp
		i = dv
		goto w
	}
	lj = bp
	lk = dv
	ll = N
	goto bk
ey:
	wO = m.Env.PyObject_GetAttr(m, c, lm)
	a = m.M
	O = wO
	goto ez
al:
	eN = 0
	i7 = eM
	i8 = eN
	i9 = hl
	ja = d
	jb = eN
	jc = g
	jd = i
	je = j
	jf = eM
	jg = eN
	jh = e
	ji = h
	jj = eN
	goto aH
eM:
	lz = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < lz {
		goto bp
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = lA
	if lA != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
bp:
	wV = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[17])))
	wW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(wW)+72))
	if lC == 0 {
		goto eN
	}
	wX = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, c, lB)
	a = m.M
	P = wX
eO:
	if P == 0 {
		n1 = lx
		goto bq
	}
	lD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lD {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = lD + 1
eP:
	wZ = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[17])))
	w0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(w0)+72))
	if lF == 0 {
		goto eQ
	}
	w1 = m.T0[lF].(func(*base.Module, int32, int32) int32)(m, e, lE)
	a = m.M
	bV = w1
eR:
	if bV != 0 {
		goto eS
	}
	n0 = 497
	hj = P
eT:
	hk = 0
	uJ = hj
	uK = hk
	uL = n0
	uM = d
	uN = hk
	uO = g
	uP = i
	uQ = j
	uR = hj
	uS = e
	uT = h
	uU = hk
	goto dH
eA:
	lo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lo {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = lo + 1
eU:
	wP = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[13])))
	wQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lq = *(*int32)(unsafe.Add(a, uint32(wQ)+72))
	if lq == 0 {
		goto eV
	}
	wR = m.T0[lq].(func(*base.Module, int32, int32) int32)(m, e, lp)
	a = m.M
	bU = wR
eW:
	if bU != 0 {
		goto eX
	}
	hl = 496
	eM = O
	goto al
eV:
	wS = m.Env.PyObject_GetAttr(m, e, lp)
	a = m.M
	bU = wS
	goto eW
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bU
	wT = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = O
	ez = m.Env.PyObject_VectorcallMethod(m, wU, b+272, int32(-2147483646), int32(0))
	a = m.M
	lr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lr {
		goto br
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ls
	if ls != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
br:
	lt = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < lt {
		goto bs
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = lu
	if lu != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bs:
	lv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lv {
		goto bt
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lw
	if lw != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bt:
	lx = 0
	if ez != 0 {
		goto eM
	}
	ly = lx
	goto eB
eN:
	wY = m.Env.PyObject_GetAttr(m, c, lB)
	a = m.M
	P = wY
	goto eO
bq:
	u = e
	v = n1
	p = b
	w = f
	s = c
	x = h
	F = 497
	y = d
	z = 0
	A = i
	B = g
	C = j
	goto a
eQ:
	w2 = m.Env.PyObject_GetAttr(m, e, lE)
	a = m.M
	bV = w2
	goto eR
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bV
	w3 = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = P
	eA = m.Env.PyObject_VectorcallMethod(m, w4, b+272, int32(-2147483646), int32(0))
	a = m.M
	lG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lG {
		goto bu
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lH
	if lH != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bu:
	lI = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lI {
		goto bv
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = lJ
	if lJ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bv:
	lK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lK {
		goto bw
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lL
	if lL != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bw:
	g1 = 0
	if eA == g1 {
		n1 = g1
		goto bq
	}
	lM = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < lM {
		goto bx
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = lN
	if lN != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
bx:
	w5 = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[19])))
	w6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(w6)+72))
	if lP == 0 {
		goto eY
	}
	w7 = m.T0[lP].(func(*base.Module, int32, int32) int32)(m, c, lO)
	a = m.M
	Q = w7
eZ:
	if Q == 0 {
		nZ = g1
		goto by
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lQ {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = lQ + 1
e0:
	w9 = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[19])))
	xa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(xa)+72))
	if lS == 0 {
		goto e1
	}
	xb = m.T0[lS].(func(*base.Module, int32, int32) int32)(m, e, lR)
	a = m.M
	bW = xb
e2:
	if bW != 0 {
		goto e3
	}
	nX = 498
	hi = Q
e4:
	nY = 0
	ty = nY
	tz = nX
	tA = i
	tB = g
	tC = j
	tD = hi
	tE = hi
	tF = nY
	tG = e
	tH = h
	goto a8
eY:
	w8 = m.Env.PyObject_GetAttr(m, c, lO)
	a = m.M
	Q = w8
	goto eZ
by:
	u = e
	v = nZ
	p = b
	w = f
	s = c
	x = h
	F = 498
	y = d
	z = 0
	A = i
	B = g
	C = j
	goto a
e1:
	xc = m.Env.PyObject_GetAttr(m, e, lR)
	a = m.M
	bW = xc
	goto e2
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bW
	xd = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Q
	eB = m.Env.PyObject_VectorcallMethod(m, xe, b+272, int32(-2147483646), int32(0))
	a = m.M
	lT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lT {
		goto bz
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lU
	if lU != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bz:
	lV = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < lV {
		goto bA
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = lW
	if lW != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bA:
	lX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lX {
		goto bB
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lY
	if lY != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bB:
	g2 = 0
	if eB == g2 {
		nZ = g2
		goto by
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < lZ {
		goto bC
	}
	l3 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = l3
	if l3 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bC:
	xf = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[20])))
	xg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l5 = *(*int32)(unsafe.Add(a, uint32(xg)+72))
	if l5 == 0 {
		goto e5
	}
	xh = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, c, l4)
	a = m.M
	R = xh
e6:
	if R == 0 {
		nW = g2
		goto bD
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < l6 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = l6 + 1
e7:
	xj = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[20])))
	xk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(xk)+72))
	if l8 == 0 {
		goto e8
	}
	xl = m.T0[l8].(func(*base.Module, int32, int32) int32)(m, e, l7)
	a = m.M
	bX = xl
e9:
	if bX != 0 {
		goto fa
	}
	hl = 499
	eM = R
	goto al
e5:
	xi = m.Env.PyObject_GetAttr(m, c, l4)
	a = m.M
	R = xi
	goto e6
bD:
	u = e
	v = nW
	p = b
	w = f
	s = c
	x = h
	F = 499
	y = d
	z = 0
	A = i
	B = g
	C = j
	goto a
e8:
	xm = m.Env.PyObject_GetAttr(m, e, l7)
	a = m.M
	bX = xm
	goto e9
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bX
	xn = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = R
	eC = m.Env.PyObject_VectorcallMethod(m, xo, b+272, int32(-2147483646), int32(0))
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < l9 {
		goto bE
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ma
	if ma != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bE:
	mb = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < mb {
		goto bF
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = mc
	if mc != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bF:
	md = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < md {
		goto bG
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = me
	if me != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bG:
	g3 = 0
	if eC == g3 {
		nW = g3
		goto bD
	}
	mf = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < mf {
		goto bH
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = mg
	if mg != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bH:
	xp = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[21])))
	xq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(xq)+72))
	if mi == 0 {
		goto fb
	}
	xr = m.T0[mi].(func(*base.Module, int32, int32) int32)(m, c, mh)
	a = m.M
	S = xr
fc:
	if S == 0 {
		nV = g3
		goto bI
	}
	mj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mj {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = mj + 1
fd:
	xt = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[21])))
	xu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(xu)+72))
	if ml == 0 {
		goto fe
	}
	xv = m.T0[ml].(func(*base.Module, int32, int32) int32)(m, e, mk)
	a = m.M
	bY = xv
ff:
	if bY != 0 {
		goto fg
	}
	n0 = 500
	hj = S
	goto eT
fb:
	xs = m.Env.PyObject_GetAttr(m, c, mh)
	a = m.M
	S = xs
	goto fc
bI:
	u = e
	v = nV
	p = b
	w = f
	s = c
	x = h
	F = 500
	y = d
	z = 0
	A = i
	B = g
	C = j
	goto a
fe:
	xw = m.Env.PyObject_GetAttr(m, e, mk)
	a = m.M
	bY = xw
	goto ff
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bY
	xx = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = S
	eD = m.Env.PyObject_VectorcallMethod(m, xy, b+272, int32(-2147483646), int32(0))
	a = m.M
	mm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mm {
		goto bJ
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = mn
	if mn != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bJ:
	mo = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < mo {
		goto bK
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = mp
	if mp != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bK:
	mq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mq {
		goto bL
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = mr
	if mr != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bL:
	g4 = 0
	if eD == g4 {
		nV = g4
		goto bI
	}
	ms = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < ms {
		goto bM
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = mt
	if mt != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
bM:
	xz = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[22])))
	xA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(xA)+72))
	if mv == 0 {
		goto fh
	}
	xB = m.T0[mv].(func(*base.Module, int32, int32) int32)(m, c, mu)
	a = m.M
	T = xB
fi:
	if T == 0 {
		nU = g4
		goto bN
	}
	mw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < mw {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = mw + 1
fj:
	xD = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[22])))
	xE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	my = *(*int32)(unsafe.Add(a, uint32(xE)+72))
	if my == 0 {
		goto fk
	}
	xF = m.T0[my].(func(*base.Module, int32, int32) int32)(m, e, mx)
	a = m.M
	bZ = xF
fl:
	if bZ != 0 {
		goto fm
	}
	nX = 501
	hi = T
	goto e4
fh:
	xC = m.Env.PyObject_GetAttr(m, c, mu)
	a = m.M
	T = xC
	goto fi
bN:
	u = e
	v = nU
	p = b
	w = f
	s = c
	x = h
	F = 501
	y = d
	z = 0
	A = i
	B = g
	C = j
	goto a
fk:
	xG = m.Env.PyObject_GetAttr(m, e, mx)
	a = m.M
	bZ = xG
	goto fl
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bZ
	xH = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = T
	eE = m.Env.PyObject_VectorcallMethod(m, xI, b+272, int32(-2147483646), int32(0))
	a = m.M
	mz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < mz {
		goto bO
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = mA
	if mA != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bO:
	mB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < mB {
		goto bP
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = mC
	if mC != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bP:
	mD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < mD {
		goto bQ
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = mE
	if mE != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bQ:
	g5 = 0
	if eE == g5 {
		nU = g5
		goto bN
	}
	mF = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < mF {
		goto bR
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = mG
	if mG != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
bR:
	xJ = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[23])))
	xK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(xK)+72))
	if mI == 0 {
		goto fn
	}
	xL = m.T0[mI].(func(*base.Module, int32, int32) int32)(m, c, mH)
	a = m.M
	U = xL
fo:
	if U == 0 {
		nT = g5
		goto bS
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mJ {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = mJ + 1
fp:
	xN = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[23])))
	xO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(xO)+72))
	if mL == 0 {
		goto fq
	}
	xP = m.T0[mL].(func(*base.Module, int32, int32) int32)(m, e, mK)
	a = m.M
	b0 = xP
fr:
	if b0 != 0 {
		goto fs
	}
	hl = 502
	eM = U
	goto al
fn:
	xM = m.Env.PyObject_GetAttr(m, c, mH)
	a = m.M
	U = xM
	goto fo
bS:
	u = e
	v = nT
	p = b
	w = f
	s = c
	x = h
	F = 502
	y = d
	z = 0
	A = i
	B = g
	C = j
	goto a
fq:
	xQ = m.Env.PyObject_GetAttr(m, e, mK)
	a = m.M
	b0 = xQ
	goto fr
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b0
	xR = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = U
	eF = m.Env.PyObject_VectorcallMethod(m, xS, b+272, int32(-2147483646), int32(0))
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mM {
		goto bT
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = mN
	if mN != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bT:
	mO = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < mO {
		goto bU
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = mP
	if mP != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bU:
	mQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mQ {
		goto bV
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = mR
	if mR != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bV:
	if eF == 0 {
		nT = 0
		goto bS
	}
	mS = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < mS {
		goto bW
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = mT
	if mT != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bW:
	xT = m.G22
	if l2 == xT {
		goto bX
	}
	xU = m.G21
	if l2 == xU {
		goto bX
	}
	xV = m.G5
	if l2 != xV {
		goto ft
	}
bX:
	xW = m.G22
	mW = base.B2i32(l2 == xW)
fu:
	mX = 0
	if mW != 0 {
		goto fv
	}
	bs = 0
	bt = mX
x:
	nH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nH {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = nH + 1
fw:
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = nI
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c
	yo = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[24])))
	eL = m.Env.PyObject_VectorcallMethod(m, yp, b+272, int32(-2147483647), nI)
	a = m.M
	Fn4244(m, c)
	a = m.M
	if eL != 0 {
		goto fx
	}
	u = e
	v = bt
	p = b
	w = f
	s = c
	x = h
	F = 508
	y = d
	z = bs
	A = i
	B = g
	C = j
	goto a
bY:
	u = e
	v = nS
	p = b
	w = f
	s = c
	x = h
	F = 504
	y = d
	z = 0
	A = i
	B = g
	C = j
	goto a
ft:
	mU = 0
	mV = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if mV < mU {
		nS = mU
		goto bY
	}
	mW = mV
	goto fu
am:
	hr = t
	hs = hg
	ht = hh
	hu = af
	hv = i
	hw = j
	hx = D
	hy = e
	hz = h
	hA = ag
	goto ak
bZ:
	nO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < nO {
		goto b0
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = nP
	if nP != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
b0:
	yq = Fn4398(m)
	a = m.M
	if yq != 0 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = nN
	nQ = m.G1
	if bq != 0 {
		goto fz
	}
	nR = 27185
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = nQ + nR
	yr = m.G17
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	yt = m.Env.PyErr_Format(m, ys, nQ+52540, b+208)
	a = m.M
fy:
	cG = ag
	cH = b
	cI = f
	cJ = c
	cK = 505
	cL = d
	cM = i
	cN = g
	cO = j
	cP = 0
	cQ = D
	cR = 0
	cS = bq
	cT = af
	cU = e
	cV = h
	goto n
fv:
	xX = m.G22
	if i == xX {
		goto b1
	}
	xY = m.G21
	if i == xY {
		goto b1
	}
	xZ = m.G5
	if i != xZ {
		goto fB
	}
b1:
	x0 = m.G22
	m0 = base.B2i32(i == x0)
fC:
	m1 = 0
	if m0 == m1 {
		bs = m1
		bt = mX
		goto x
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	x1 = m.G28
	if m2 == x1 {
		goto fD
	}
	x2 = m.G29
	if m2 != x2 {
		goto fE
	}
fD:
	m3 = 0
	m4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < m4 {
		g6 = m3
		eH = m3
		D = i
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = m4 + 1
	m5 = 0
	g6 = m5
	eH = m5
	D = i
b2:
	m8 = 0
	av = g6
	af = m8
	ag = m8
an:
	if eH != 0 {
		goto fF
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	x5 = m.G28
	m9 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if x4 != x5 {
		goto fG
	}
	if m9 <= av {
		goto y
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(x6+av<<2)))
	na = *(*int32)(unsafe.Add(a, uint32(g7)))
	if na < 1073741824 {
		g9 = g7
		nc = na
		goto b3
	}
	ha = g7
b4:
	eI = av + 1
	t = ha
fH:
	nh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ya = m.G29
	if nh == ya {
		goto fI
	}
	yb = m.G28
	if nh != yb {
		goto fJ
	}
	ni = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ni != 2 {
		dw = ni
		goto b5
	}
	nj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(nj)))
	nk = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < nk {
		nl = nj
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = nk + 1
	yc = *(*int32)(unsafe.Add(a, uint32(t)+12))
	nl = yc
fK:
	hb = *(*int32)(unsafe.Add(a, uint32(nl)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(hb)))
	if nm <= 1073741823 {
		nt = nm
		he = hb
		nu = eJ
		goto b6
	}
	dx = hb
	dy = eJ
b7:
	nv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nv {
		aw = dx
		ax = dy
		goto z
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = nw
	if nw == 0 {
		nB = t
		nC = dx
		nD = dy
		goto b8
	}
	aw = dx
	ax = dy
z:
	Fn4244(m, af)
	a = m.M
	Fn4244(m, ag)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	nE = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nE {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = nE + 1
fL:
	yn = m.Env.PyObject_SetAttr(m, br, ax, aw)
	a = m.M
	if yn != -1 {
		goto fM
	}
	hr = br
	hs = 0
	ht = 506
	hu = ax
	hv = i
	hw = j
	hx = D
	hy = e
	hz = h
	hA = aw
	goto ak
fB:
	mY = 0
	mZ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if mZ < mY {
		nS = mY
		goto bY
	}
	m0 = mZ
	goto fC
fE:
	eG = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if eG == 0 {
		m6 = 0
		u = e
		v = m6
		p = b
		w = f
		s = c
		x = h
		F = 505
		y = d
		z = m6
		A = i
		B = g
		C = j
		goto a
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	m7 = *(*int32)(unsafe.Add(a, uint32(x3)+112))
	if m7 != 0 {
		g6 = -1
		eH = m7
		D = eG
		goto b2
	}
	ux = h
	uy = 505
	uz = 0
	uA = i
	uB = g
	uC = j
	uD = eG
	uE = e
	goto ea
y:
	nf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < nf {
		bs = af
		bt = ag
		goto x
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ng
	if ng != 0 {
		bs = af
		bt = ag
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	bs = af
	bt = ag
	goto x
fF:
	nd = m.T0[eH].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if nd != 0 {
		eI = av
		t = nd
		goto fH
	}
	ne = m.Env.PyErr_Occurred(m)
	a = m.M
	if ne == 0 {
		goto y
	}
	x7 = m.G18
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	x9 = Fn4290(m, ne, x8)
	a = m.M
	if x9 != 0 {
		goto fN
	}
	fY = b
	fZ = f
	f0 = c
	f1 = h
	f2 = 505
	f3 = d
	f4 = af
	f5 = i
	f6 = g
	f7 = j
	f8 = 0
	f9 = D
	ga = e
	gb = ag
	goto aJ
b3:
	*(*int32)(unsafe.Add(a, uint32(g9))) = nc + 1
	ha = g9
	goto b4
fG:
	if m9 <= av {
		goto y
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(D+16+av<<2)))
	nb = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < nb {
		ha = g8
		goto b4
	}
	g9 = g8
	nc = nb
	goto b3
fN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
b8:
	m.Env.X_Py_Dealloc(m, nB)
	a = m.M
	aw = nC
	ax = nD
	goto z
fO:
	nx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nx {
		goto b9
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ny
	if ny != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
b9:
	yk = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(yk)+112))
	bq = m.T0[hf].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if bq != 0 {
		goto fP
	}
	nN = 0
	goto bZ
ca:
	hg = 0
	hh = 505
	goto am
fJ:
	V = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if V != 0 {
		goto fO
	}
	goto ca
b6:
	*(*int32)(unsafe.Add(a, uint32(he))) = nt + 1
	dx = he
	dy = nu
	goto b7
fQ:
	eK = *(*int32)(unsafe.Add(a, uint32(t)+16))
	nr = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < nr {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = nr + 1
fR:
	hd = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ns = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741824 <= ns {
		dx = hd
		dy = eK
		goto b7
	}
	nt = ns
	he = hd
	nu = eK
	goto b6
b5:
	if dw < 3 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	yd = m.G1
	ye = m.G17
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	yg = m.Env.PyErr_Format(m, yf, yd+122329, b+176)
	a = m.M
	goto ca
fI:
	nn = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if nn == 2 {
		goto fQ
	}
	dw = nn
	goto b5
fS:
	hc = 0
	no = 505
	if dw < hc {
		hg = hc
		hh = no
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dw
	np = m.G1
	if dw == 1 {
		goto fT
	}
	nq = 27185
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = np + nq
	yh = m.G17
	yi = *(*int32)(unsafe.Add(a, uint32(yh)))
	yj = m.Env.PyErr_Format(m, yi, np+52540, b+192)
	a = m.M
	hg = hc
	hh = no
	goto am
fT:
	nq = 122704
	goto fU
fP:
	dz = m.T0[hf].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if dz == 0 {
		nN = 1
		goto bZ
	}
	yl = m.T0[hf].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	ym = Fn4397(m, yl)
	a = m.M
	if !(0 <= ym) {
		cW = ag
		cX = b
		cY = f
		cZ = c
		c0 = 505
		c1 = d
		c2 = i
		c3 = g
		c4 = j
		c5 = V
		c6 = D
		c7 = dz
		c8 = bq
		c9 = af
		da = e
		db = h
		goto O
	}
	nz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < nz {
		aw = dz
		ax = bq
		goto z
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = nA
	if nA != 0 {
		aw = dz
		ax = bq
		goto z
	}
	nB = V
	nC = dz
	nD = bq
	goto b8
fM:
	nF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nF {
		av = eI
		af = ax
		ag = aw
		goto an
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = nG
	if nG != 0 {
		av = eI
		af = ax
		ag = aw
		goto an
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	av = eI
	af = ax
	ag = aw
	goto an
fx:
	nJ = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < nJ {
		goto cb
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = nK
	if nK != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
cb:
	nL = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(nL <= 1073741823) {
		dc = e
		dd = bt
		jD = b
		en = f
		de = h
		jE = c
		df = d
		dg = bs
		dh = i
		di = g
		dj = j
		goto aC
	}
	nM = nL + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = nM
	vf = e
	vg = b
	vh = f
	jB = c
	vi = h
	vj = c
	vk = d
	vl = bs
	vm = i
	vn = g
	vo = j
	jC = nM
	vp = bt
	goto aE
fz:
	nR = 122704
	goto fA
eD:
	n6 = 122704
	goto eE
d1:
	yB = m.Env.PyObject_GetAttr(m, n, of)
	a = m.M
	ah = yB
	goto d2
d5:
	op = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[6])))
	hp = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[16])))
	yG = *(*int32)(unsafe.Add(a, uint32(hp)+12))
	dA = m.Env.X_PyDict_GetItem_KnownHash(m, yF, hp, yG)
	a = m.M
	if dA == 0 {
		goto fV
	}
	oq = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < oq {
		an = dA
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = oq + 1
	an = dA
cc:
	dB = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[25])))
	yN = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[6])))
	yO = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[5])))
	yP = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[26])))
	hq = 0
	yQ = m.G5
	b1 = Fn4264(m, dB+793056, hq, yP, hq, yO, yN, yM)
	a = m.M
	if b1 != 0 {
		goto ef
	}
	eQ = 0
	hr = an
	hs = eQ
	ht = 475
	hu = eQ
	hv = eQ
	hw = n
	hx = l
	hy = hq
	hz = yQ
	hA = eQ
	goto ak
fV:
	or = m.Env.PyErr_Occurred(m)
	a = m.M
	if or == 0 {
		goto fW
	}
	yH = m.G13
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	yJ = m.G5
	yK = m.Env.PyErr_GivenExceptionMatches(m, or, yI)
	a = m.M
	if yK == 0 {
		uv = yJ
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fW:
	yL = m.G5
	os = Fn4269(m, hp)
	a = m.M
	if os == 0 {
		uv = yL
		goto aT
	}
	an = os
	goto cc
eg:
	hC = *(*int32)(unsafe.Add(a, uint32(an)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ot = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < ot {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(hD))) = ot + 1
fX:
	ou = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < ou {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = ou + 1
fY:
	ov = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ov {
		goto cd
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ow
	if ow != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cd:
	b2 = hC
	bu = hD
	ox = 2
	oy = b + 272
	goto eh
ek:
	oM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	yW = m.G29
	if oM == yW {
		goto fZ
	}
	yX = m.G28
	if oM != yX {
		goto f0
	}
	oN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if oN != 2 {
		dC = oN
		goto ce
	}
	oO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(oO)))
	oP = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < oP {
		oQ = oO
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = oP + 1
	yY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	oQ = yY
f1:
	hF = *(*int32)(unsafe.Add(a, uint32(oQ)+4))
	oR = *(*int32)(unsafe.Add(a, uint32(hF)))
	if oR <= 1073741823 {
		oY = oR
		oZ = eR
		hI = hF
		goto cf
	}
	dD = eR
	dE = hF
cg:
	o0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < o0 {
		dH = dD
		dI = dE
		goto A
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = o1
	if o1 == 0 {
		o7 = dD
		o8 = dE
		o9 = o
		goto ch
	}
	dH = dD
	dI = dE
A:
	ze = m.G5
	pa = *(*int32)(unsafe.Add(a, uint32(ze)))
	if 1073741823 < pa {
		goto ci
	}
	zf = m.G5
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(zf))) = pb
	if pb != 0 {
		goto ci
	}
	zg = m.G5
	m.Env.X_Py_Dealloc(m, zg)
	a = m.M
ci:
	if g == 0 {
		goto ao
	}
	pc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < pc {
		goto ao
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = pd
	if pd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	k = dH
	X = dI
	goto d6
ch:
	m.Env.X_Py_Dealloc(m, o9)
	a = m.M
	dH = o7
	dI = o8
	goto A
f0:
	y9 = m.G5
	W = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if W != 0 {
		goto f2
	}
	ef = 471
	eg = g
	eh = n
	ei = l
	ej = o
	ek = 0
	el = y9
	goto l
cf:
	*(*int32)(unsafe.Add(a, uint32(hI))) = oY + 1
	dD = oZ
	dE = hI
	goto cg
f3:
	eS = *(*int32)(unsafe.Add(a, uint32(o)+16))
	oW = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < oW {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = oW + 1
f4:
	hH = *(*int32)(unsafe.Add(a, uint32(o)+20))
	oX = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741824 <= oX {
		dD = eS
		dE = hH
		goto cg
	}
	oY = oX
	oZ = eS
	hI = hH
	goto cf
ce:
	if dC < 3 {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	yZ = m.G1
	y0 = m.G17
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	y2 = m.Env.PyErr_Format(m, y1, yZ+122329, b+128)
	a = m.M
	y3 = m.G5
	ef = 471
	eg = g
	eh = n
	ei = l
	ej = o
	ek = 0
	el = y3
	goto l
fZ:
	oS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if oS == 2 {
		goto f3
	}
	dC = oS
	goto ce
f5:
	hG = 0
	oT = 471
	y4 = m.G5
	if dC < hG {
		ef = oT
		eg = g
		eh = n
		ei = l
		ej = o
		ek = hG
		el = y4
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dC
	oU = m.G1
	if dC == 1 {
		goto f6
	}
	oV = 27185
f7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = oU + oV
	y5 = m.G17
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	y7 = m.Env.PyErr_Format(m, y6, oU+52540, b+144)
	a = m.M
	y8 = m.G5
	ef = oT
	eg = g
	eh = n
	ei = l
	ej = o
	ek = hG
	el = y8
	goto l
f6:
	oV = 122704
	goto f7
f2:
	o2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < o2 {
		goto cj
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = o3
	if o3 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
cj:
	za = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(za)+112))
	bw = m.T0[hJ].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	if bw == 0 {
		up = 0
		goto aU
	}
	dF = m.T0[hJ].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	if dF == 0 {
		up = 1
		goto aU
	}
	o4 = 0
	zb = m.T0[hJ].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	zc = Fn4397(m, zb)
	a = m.M
	zd = m.G5
	if !(o4 <= zc) {
		dG = 0
		bj = bw
		cs = dG
		ct = 471
		cu = d
		cv = dG
		cw = g
		cx = dG
		cy = n
		cz = dF
		cA = l
		cB = W
		cC = dG
		cD = o4
		cE = zd
		cF = dG
		goto k
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < o5 {
		dH = bw
		dI = dF
		goto A
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = o6
	if o6 != 0 {
		dH = bw
		dI = dF
		goto A
	}
	o7 = bw
	o8 = dF
	o9 = W
	goto ch
d7:
	zk = m.Env.PyObject_GetAttr(m, c, pe)
	a = m.M
	r = zk
	goto d8
d9:
	pg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pg {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = pg + 1
f8:
	ph = 478
	eT = 0
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		b3 = 0
		bj = r
		cs = b3
		ct = ph
		cu = d
		cv = b3
		cw = X
		cx = b3
		cy = n
		cz = r
		cA = l
		cB = b3
		cC = b3
		cD = eT
		cE = k
		cF = b3
		goto k
	}
	pi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = pi
	zl = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[13])))
	zm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(zm)+72))
	if pk == pi {
		goto f9
	}
	zn = m.T0[pk].(func(*base.Module, int32, int32) int32)(m, k, pj)
	a = m.M
	E = zn
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = E
	if E == 0 {
		fs = eT
		goto p
	}
	zp = m.G5
	if E != zp {
		goto gb
	}
	pl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pl + 19817
	zq = m.G4
	zr = *(*int32)(unsafe.Add(a, uint32(zq)))
	zs = m.Env.PyErr_Format(m, zr, pl+122409, b+16)
	a = m.M
	fs = eT
	goto p
f9:
	zo = m.Env.PyObject_GetAttr(m, k, pj)
	a = m.M
	E = zo
	goto ga
gb:
	hK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	zt = m.G9
	zu = m.G1
	if hK == zt {
		goto gc
	}
	pm = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[27])))
	pn = m.G33
	zv = base.B2i32(hK == pn)
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = zv
	if hK == pn {
		goto ck
	}
	po = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = po
	if pm == po {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = E
	aE = m.Env.PyObject_VectorcallMethod(m, pm, b+272, int32(-2147483647), int32(0))
	a = m.M
	if aE != 0 {
		goto ge
	}
	pp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = pp
	fs = pp
	goto p
ap:
	pw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pw {
		goto cl
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = px
	if px != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cl:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eU
	zA = *(*int32)(unsafe.Add(a, uint32(b)+296))
	hO = zA
	by = eU
	bz = eU
gf:
	zB = *(*int32)(unsafe.Add(a, uint32(b)+312))
	zC = Fn4399(m, bx, zB, b+316, b+300, b+304, hN)
	a = m.M
	switch zC + 1 {
	case 0:
		uj = hO
		ec = by
		ed = bz
		goto aW
	case 1:
		goto gg
	default:
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if by == 0 {
		goto aq
	}
	py = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < py {
		goto aq
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pz
	if pz != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aq:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if bz == 0 {
		goto ar
	}
	pA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pA {
		goto ar
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = pB
	if pB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ay
	pC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < pC {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = pC + 1
gh:
	pD = 0
	dJ = Fn4400(m, d)
	a = m.M
	if dJ == pD {
		goto ac
	}
	zD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = zD
	zE = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ay
	b5 = m.Env.PyObject_VectorcallMethod(m, zF, b+272, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b5
	pE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < pE {
		goto cm
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = pF
	if pF != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	pG = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < pG {
		goto cn
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = pH
	if pH != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
cn:
	if b5 == 0 {
		goto ac
	}
	zG = m.Env.PyDict_SetItem(m, aD, hP, b5)
	a = m.M
	if zG != 0 {
		goto ac
	}
	pI = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < pI {
		goto co
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = pJ
	if pJ != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
co:
	pK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = pK
	hO = pK
	by = hP
	bz = ay
	goto gf
j:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aF
	if aF == 0 {
		fs = eT
		goto p
	}
	bx = aF
	hN = b4
	goto ap
gd:
	zz = m.Env.PyObject_GetIter(m, E)
	a = m.M
	aF = zz
	b4 = 0
	goto j
ge:
	ps = 0
	pt = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	zx = m.G29
	if pt != zx {
		goto gi
	}
	bx = aE
	hN = ps
	goto ap
ck:
	zw = m.Env.PyDict_Size(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = zw
	pq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pq {
		aF = E
		b4 = 1
		goto j
	}
	pr = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = pq + pr
	aF = E
	b4 = pr
	goto j
gc:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 1
	goto ck
gi:
	zy = m.G28
	if pt == zy {
		bx = aE
		hN = ps
		goto ap
	}
	hL = m.Env.PyObject_GetIter(m, aE)
	a = m.M
	hM = 0
	pu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < pu {
		aF = hL
		b4 = hM
		goto j
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = pv
	if pv != 0 {
		aF = hL
		b4 = hM
		goto j
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aF = hL
	b4 = hM
	goto j
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hO
	pL = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < pL {
		goto cp
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pM
	if pM != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cp:
	Fn4244(m, by)
	a = m.M
	Fn4244(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aD
	zH = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = r
	eV = m.Env.PyObject_VectorcallMethod(m, zI, b+272, int32(-2147483646), int32(0))
	a = m.M
	pN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pN {
		goto cq
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = pO
	if pO != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cq:
	pP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < pP {
		goto cr
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = pQ
	if pQ != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cr:
	pR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pR {
		goto cs
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = pS
	if pS != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cs:
	pT = 0
	if eV == 0 {
		ea = 478
		eb = pT
		goto m
	}
	pU = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < pU {
		goto ct
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = pV
	if pV != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
ct:
	zJ = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[17])))
	zK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pX = *(*int32)(unsafe.Add(a, uint32(zK)+72))
	if pX == 0 {
		goto gj
	}
	zL = m.T0[pX].(func(*base.Module, int32, int32) int32)(m, c, pW)
	a = m.M
	Y = zL
gk:
	pY = 479
	if Y == 0 {
		ea = pY
		eb = pT
		goto m
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < pZ {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = pZ + 1
gl:
	p0 = 0
	bA = m.Env.PyDict_New(m)
	a = m.M
	if bA == p0 {
		goto q
	}
	p1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = p1
	zN = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[17])))
	zO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(zO)+72))
	if p3 == p1 {
		goto gm
	}
	zP = m.T0[p3].(func(*base.Module, int32, int32) int32)(m, k, p2)
	a = m.M
	aG = zP
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aG
	if aG == 0 {
		goto q
	}
	zR = m.G5
	if aG != zR {
		goto gp
	}
	p4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p4 + 19817
	zS = m.G4
	zT = *(*int32)(unsafe.Add(a, uint32(zS)))
	zU = m.Env.PyErr_Format(m, zT, p4+122409, b+32)
	a = m.M
	goto q
gj:
	zM = m.Env.PyObject_GetAttr(m, c, pW)
	a = m.M
	Y = zM
	goto gk
gm:
	zQ = m.Env.PyObject_GetAttr(m, k, p2)
	a = m.M
	aG = zQ
	goto gn
gp:
	zV = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[27])))
	bB = Fn4401(m, aG, zW, b+316, b+308)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bB
	if bB == 0 {
		goto q
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < p5 {
		goto cu
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = p6
	if p6 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cu:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eW
	zX = *(*int32)(unsafe.Add(a, uint32(b)+300))
	zY = *(*int32)(unsafe.Add(a, uint32(b)+308))
	bC = eW
	bD = eW
	hQ = zX
gq:
	zZ = *(*int32)(unsafe.Add(a, uint32(b)+316))
	z0 = Fn4399(m, bB, zZ, b+312, b+296, b+304, zY)
	a = m.M
	switch z0 + 1 {
	case 0:
		t6 = bC
		t7 = bD
		t8 = hQ
		goto a0
	case 1:
		goto gr
	default:
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bC == 0 {
		goto as
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < p7 {
		goto as
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = p8
	if p8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
as:
	az = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if bD == 0 {
		goto at
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < p9 {
		goto at
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = qa
	if qa != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = az
	qb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < qb {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = qb + 1
gs:
	qc = 0
	dK = Fn4400(m, d)
	a = m.M
	if dK == qc {
		goto ad
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = z1
	z2 = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = az
	b6 = m.Env.PyObject_VectorcallMethod(m, z3, b+272, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b6
	qd = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < qd {
		goto cv
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = qe
	if qe != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	qf = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < qf {
		goto cw
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = qg
	if qg != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
cw:
	if b6 == 0 {
		goto ad
	}
	z4 = m.Env.PyDict_SetItem(m, bA, hR, b6)
	a = m.M
	if z4 != 0 {
		goto ad
	}
	qh = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < qh {
		goto cx
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = qi
	if qi != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
cx:
	qj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = qj
	bC = hR
	bD = az
	hQ = qj
	goto gq
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hQ
	qk = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < qk {
		goto cy
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ql
	if ql != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cy:
	Fn4244(m, bC)
	a = m.M
	Fn4244(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bA
	z5 = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Y
	eX = m.Env.PyObject_VectorcallMethod(m, z6, b+272, int32(-2147483646), int32(0))
	a = m.M
	qm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < qm {
		goto cz
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = qn
	if qn != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cz:
	qo = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < qo {
		goto cA
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = qp
	if qp != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cA:
	qq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < qq {
		goto cB
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = qr
	if qr != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cB:
	hS = 0
	if eX == hS {
		a6 = pY
		a7 = hS
		goto b
	}
	qs = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < qs {
		goto cC
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = qt
	if qt != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
cC:
	z7 = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[19])))
	z8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qv = *(*int32)(unsafe.Add(a, uint32(z8)+72))
	if qv == 0 {
		goto gt
	}
	z9 = m.T0[qv].(func(*base.Module, int32, int32) int32)(m, c, qu)
	a = m.M
	Z = z9
gu:
	qw = 482
	if Z == 0 {
		a6 = qw
		a7 = hS
		goto b
	}
	qx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < qx {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = qx + 1
gv:
	qy = 0
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH == qy {
		goto r
	}
	qz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = qz
	Ab = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[19])))
	Ac = *(*int32)(unsafe.Add(a, uint32(k)+4))
	qB = *(*int32)(unsafe.Add(a, uint32(Ac)+72))
	if qB == qz {
		goto gw
	}
	Ad = m.T0[qB].(func(*base.Module, int32, int32) int32)(m, k, qA)
	a = m.M
	aI = Ad
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aI
	if aI == 0 {
		goto r
	}
	Af = m.G5
	if aI != Af {
		goto gy
	}
	qC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qC + 19817
	Ag = m.G4
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)))
	Ai = m.Env.PyErr_Format(m, Ah, qC+122409, b+48)
	a = m.M
	goto r
gt:
	Aa = m.Env.PyObject_GetAttr(m, c, qu)
	a = m.M
	Z = Aa
	goto gu
gw:
	Ae = m.Env.PyObject_GetAttr(m, k, qA)
	a = m.M
	aI = Ae
	goto gx
gy:
	Aj = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[27])))
	aJ = Fn4401(m, aI, Ak, b+312, b+308)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aJ
	if aJ == 0 {
		goto r
	}
	qD = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < qD {
		goto cD
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = qE
	if qE != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cD:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aK
	qF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Al = *(*int32)(unsafe.Add(a, uint32(b)+312))
	qG = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Am = Fn4399(m, aJ, Al, b+316, b+300, b+304, qG)
	a = m.M
	switch Am + 1 {
	case 0:
		iY = qF
		iZ = aK
		i0 = aK
		goto ae
	case 1:
		qT = aK
		qU = qF
		qV = aK
		goto cE
	default:
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+300))
	hT = 0
	Fn4244(m, hT)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4244(m, hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hT
	qH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < qH {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = qH + 1
gz:
	eY = 0
	dL = Fn4400(m, d)
	a = m.M
	if dL == eY {
		co = ai
		cp = eY
		cq = bE
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ai
	An = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = An
	Ao = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dL
	qI = 0
	b7 = m.Env.PyObject_VectorcallMethod(m, Ap, b+272, int32(-2147483645), qI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b7
	Fn4244(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = qI
	qJ = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < qJ {
		goto cF
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = qK
	if qK != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
cF:
	if b7 == 0 {
		co = ai
		cp = eY
		cq = bE
		goto e
	}
	Aq = m.Env.PyDict_SetItem(m, aH, bE, b7)
	a = m.M
	if Aq != 0 {
		co = ai
		cp = eY
		cq = bE
		goto e
	}
	qL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < qL {
		goto gA
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = qM
	if qM != 0 {
		goto gB
	}
	hU = 0
	hV = ai
	hW = bE
cG:
	eZ = ai
	e0 = hU
	dM = hV
	e1 = bE
	dN = hW
	e2 = b7
au:
	switch e0 {
	case 0:
		goto gC
	case 1:
		goto gD
	default:
	}
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dO
	Ar = *(*int32)(unsafe.Add(a, uint32(b)+312))
	As = Fn4399(m, aJ, Ar, b+316, b+300, b+304, qG)
	a = m.M
	switch As + 1 {
	case 0:
		iY = dO
		iZ = dM
		i0 = dN
		goto ae
	case 1:
		goto gE
	default:
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn4244(m, dN)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4244(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	qN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qN {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = qN + 1
gF:
	dP = Fn4400(m, d)
	a = m.M
	if dP == 0 {
		co = G
		cp = dO
		cq = ao
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = G
	At = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = At
	Au = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dP
	qO = 0
	aL = m.Env.PyObject_VectorcallMethod(m, Av, b+272, int32(-2147483645), qO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aL
	Fn4244(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = qO
	qP = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < qP {
		goto cH
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = qQ
	if qQ != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
cH:
	if aL == 0 {
		co = G
		cp = dO
		cq = ao
		goto e
	}
	Aw = m.Env.PyDict_SetItem(m, aH, ao, aL)
	a = m.M
	if Aw != 0 {
		co = G
		cp = dO
		cq = ao
		goto e
	}
	qR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < qR {
		hX = G
		hY = G
		hZ = ao
		h0 = ao
		h1 = aL
		goto cI
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = qS
	if qS == 0 {
		goto gG
	}
	hX = G
	hY = G
	hZ = ao
	h0 = ao
	h1 = aL
cI:
	eZ = hX
	e0 = 2
	dM = hY
	e1 = hZ
	dN = h0
	e2 = h1
	goto au
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = qU
	qW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < qW {
		goto cJ
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = qX
	if qX != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cJ:
	Fn4244(m, qT)
	a = m.M
	Fn4244(m, qV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aH
	Ax = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Z
	e3 = m.Env.PyObject_VectorcallMethod(m, Ay, b+272, int32(-2147483646), int32(0))
	a = m.M
	qY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < qY {
		goto cK
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = qZ
	if qZ != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cK:
	q0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < q0 {
		goto cL
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = q1
	if q1 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cL:
	q2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < q2 {
		goto cM
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = q3
	if q3 != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cM:
	h2 = 0
	if e3 == h2 {
		a6 = qw
		a7 = h2
		goto b
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < q4 {
		goto cN
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = q5
	if q5 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
cN:
	Az = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[20])))
	AA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q7 = *(*int32)(unsafe.Add(a, uint32(AA)+72))
	if q7 == 0 {
		goto gH
	}
	AB = m.T0[q7].(func(*base.Module, int32, int32) int32)(m, c, q6)
	a = m.M
	aa = AB
gI:
	q8 = 483
	if aa == 0 {
		a6 = q8
		a7 = h2
		goto b
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < q9 {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = q9 + 1
gJ:
	ra = 0
	aM = m.Env.PyDict_New(m)
	a = m.M
	if aM == ra {
		goto s
	}
	rb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = rb
	AD = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[20])))
	AE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	rd = *(*int32)(unsafe.Add(a, uint32(AE)+72))
	if rd == rb {
		goto gK
	}
	AF = m.T0[rd].(func(*base.Module, int32, int32) int32)(m, k, rc)
	a = m.M
	aN = AF
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aN
	if aN == 0 {
		goto s
	}
	AH = m.G5
	if aN != AH {
		goto gM
	}
	re = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = re + 19817
	AI = m.G4
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	AK = m.Env.PyErr_Format(m, AJ, re+122409, b+64)
	a = m.M
	goto s
gA:
	hU = 1
	hV = aK
	hW = aK
	goto cG
gB:
	hU = 2
	hV = ai
	hW = bE
	goto cG
gG:
	eZ = G
	e0 = 0
	dM = G
	e1 = ao
	dN = ao
	e2 = aL
	goto au
gE:
	qT = dN
	qU = 0
	qV = dM
	goto cE
gD:
	hX = eZ
	hY = eZ
	hZ = e1
	h0 = e1
	h1 = e2
	goto cI
gC:
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
	e0 = 1
	goto au
gH:
	AC = m.Env.PyObject_GetAttr(m, c, q6)
	a = m.M
	aa = AC
	goto gI
gK:
	AG = m.Env.PyObject_GetAttr(m, k, rc)
	a = m.M
	aN = AG
	goto gL
gM:
	AL = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[27])))
	aO = Fn4401(m, aN, AM, b+316, b+308)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aO
	if aO == 0 {
		goto s
	}
	rf = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < rf {
		goto cO
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = rg
	if rg != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cO:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aP
	rh = *(*int32)(unsafe.Add(a, uint32(b)+300))
	AN = *(*int32)(unsafe.Add(a, uint32(b)+316))
	ri = *(*int32)(unsafe.Add(a, uint32(b)+308))
	AO = Fn4399(m, aO, AN, b+312, b+296, b+304, ri)
	a = m.M
	switch AO + 1 {
	case 0:
		iT = rh
		iU = aP
		iV = aP
		goto af
	case 1:
		rv = aP
		rw = rh
		rx = aP
		goto cP
	default:
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	h3 = 0
	Fn4244(m, h3)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4244(m, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = h3
	rj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < rj {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = rj + 1
gN:
	e4 = 0
	dQ = Fn4400(m, d)
	a = m.M
	if dQ == e4 {
		cl = aj
		cm = e4
		cn = bF
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aj
	AP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = AP
	AQ = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dQ
	rk = 0
	b8 = m.Env.PyObject_VectorcallMethod(m, AR, b+272, int32(-2147483645), rk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b8
	Fn4244(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rk
	rl = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < rl {
		goto cQ
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = rm
	if rm != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
cQ:
	if b8 == 0 {
		cl = aj
		cm = e4
		cn = bF
		goto f
	}
	AS = m.Env.PyDict_SetItem(m, aM, bF, b8)
	a = m.M
	if AS != 0 {
		cl = aj
		cm = e4
		cn = bF
		goto f
	}
	rn = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < rn {
		goto gO
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ro
	if ro != 0 {
		goto gP
	}
	h4 = 0
	h5 = bF
	h6 = aj
cR:
	e5 = aj
	e6 = h4
	e7 = b8
	e8 = bF
	dR = h5
	dS = h6
av:
	switch e6 {
	case 0:
		goto gQ
	case 1:
		goto gR
	default:
	}
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dT
	AT = *(*int32)(unsafe.Add(a, uint32(b)+316))
	AU = Fn4399(m, aO, AT, b+312, b+296, b+304, ri)
	a = m.M
	switch AU + 1 {
	case 0:
		iT = dT
		iU = dR
		iV = dS
		goto af
	case 1:
		goto gS
	default:
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn4244(m, dR)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4244(m, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	rp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < rp {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = rp + 1
gT:
	dU = Fn4400(m, d)
	a = m.M
	if dU == 0 {
		cl = H
		cm = dT
		cn = ap
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = H
	AV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = AV
	AW = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dU
	rq = 0
	aQ = m.Env.PyObject_VectorcallMethod(m, AX, b+272, int32(-2147483645), rq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aQ
	Fn4244(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rq
	rr = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < rr {
		goto cS
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = rs
	if rs != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
cS:
	if aQ == 0 {
		cl = H
		cm = dT
		cn = ap
		goto f
	}
	AY = m.Env.PyDict_SetItem(m, aM, ap, aQ)
	a = m.M
	if AY != 0 {
		cl = H
		cm = dT
		cn = ap
		goto f
	}
	rt = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < rt {
		h7 = H
		h8 = aQ
		h9 = ap
		ia = ap
		ib = H
		goto cT
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ru
	if ru == 0 {
		goto gU
	}
	h7 = H
	h8 = aQ
	h9 = ap
	ia = ap
	ib = H
cT:
	e5 = h7
	e6 = 2
	e7 = h8
	e8 = h9
	dR = ia
	dS = ib
	goto av
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = rw
	ry = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ry {
		goto cU
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = rz
	if rz != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cU:
	Fn4244(m, rv)
	a = m.M
	Fn4244(m, rx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aM
	AZ = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aa
	e9 = m.Env.PyObject_VectorcallMethod(m, A0, b+272, int32(-2147483646), int32(0))
	a = m.M
	rA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < rA {
		goto cV
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = rB
	if rB != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cV:
	rC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < rC {
		goto cW
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = rD
	if rD != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cW:
	rE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < rE {
		goto cX
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = rF
	if rF != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cX:
	ic = 0
	if e9 == ic {
		ea = q8
		eb = ic
		goto m
	}
	rG = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < rG {
		goto cY
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = rH
	if rH != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
cY:
	A1 = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[21])))
	A2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rJ = *(*int32)(unsafe.Add(a, uint32(A2)+72))
	if rJ == 0 {
		goto gV
	}
	A3 = m.T0[rJ].(func(*base.Module, int32, int32) int32)(m, c, rI)
	a = m.M
	ab = A3
gW:
	rK = 486
	if ab == 0 {
		ea = rK
		eb = ic
		goto m
	}
	rL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < rL {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = rL + 1
gX:
	rM = 0
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == rM {
		goto t
	}
	rN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = rN
	A5 = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[21])))
	A6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	rP = *(*int32)(unsafe.Add(a, uint32(A6)+72))
	if rP == rN {
		goto gY
	}
	A7 = m.T0[rP].(func(*base.Module, int32, int32) int32)(m, k, rO)
	a = m.M
	aS = A7
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aS
	if aS == 0 {
		goto t
	}
	A9 = m.G5
	if aS != A9 {
		goto g0
	}
	rQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = rQ + 19817
	Ba = m.G4
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)))
	Bc = m.Env.PyErr_Format(m, Bb, rQ+122409, b+80)
	a = m.M
	goto t
gO:
	h4 = 1
	h5 = aP
	h6 = aP
	goto cR
gP:
	h4 = 2
	h5 = bF
	h6 = aj
	goto cR
gU:
	e5 = H
	e6 = 0
	e7 = aQ
	e8 = ap
	dR = ap
	dS = H
	goto av
gS:
	rv = dR
	rw = 0
	rx = dS
	goto cP
gR:
	h7 = e5
	h8 = e7
	h9 = e8
	ia = e8
	ib = e5
	goto cT
gQ:
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
	e6 = 1
	goto av
gV:
	A4 = m.Env.PyObject_GetAttr(m, c, rI)
	a = m.M
	ab = A4
	goto gW
gY:
	A8 = m.Env.PyObject_GetAttr(m, k, rO)
	a = m.M
	aS = A8
	goto gZ
g0:
	Bd = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[27])))
	aT = Fn4401(m, aS, Be, b+312, b+308)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aT
	if aT == 0 {
		goto t
	}
	rR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < rR {
		goto cZ
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = rS
	if rS != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cZ:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aU
	rT = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Bf = *(*int32)(unsafe.Add(a, uint32(b)+312))
	rU = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Bg = Fn4399(m, aT, Bf, b+316, b+300, b+304, rU)
	a = m.M
	switch Bg + 1 {
	case 0:
		iP = rT
		iQ = aU
		iR = aU
		goto ag
	case 1:
		r7 = aU
		r8 = rT
		r9 = aU
		goto c0
	default:
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+300))
	id = 0
	Fn4244(m, id)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4244(m, id)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = id
	rV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < rV {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = rV + 1
g1:
	fa = 0
	dV = Fn4400(m, d)
	a = m.M
	if dV == fa {
		ci = ak
		cj = fa
		ck = bG
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ak
	Bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Bh
	Bi = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dV
	rW = 0
	b9 = m.Env.PyObject_VectorcallMethod(m, Bj, b+272, int32(-2147483645), rW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b9
	Fn4244(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = rW
	rX = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < rX {
		goto c1
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = rY
	if rY != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
c1:
	if b9 == 0 {
		ci = ak
		cj = fa
		ck = bG
		goto g
	}
	Bk = m.Env.PyDict_SetItem(m, aR, bG, b9)
	a = m.M
	if Bk != 0 {
		ci = ak
		cj = fa
		ck = bG
		goto g
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < rZ {
		goto g2
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = r0
	if r0 != 0 {
		goto g3
	}
	ie = 0
	ig = bG
	ih = ak
c2:
	fb = ak
	fc = ie
	fd = b9
	fe = bG
	dW = ig
	dX = ih
aw:
	switch fc {
	case 0:
		goto g4
	case 1:
		goto g5
	default:
	}
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dY
	Bl = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Bm = Fn4399(m, aT, Bl, b+316, b+300, b+304, rU)
	a = m.M
	switch Bm + 1 {
	case 0:
		iP = dY
		iQ = dW
		iR = dX
		goto ag
	case 1:
		goto g6
	default:
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn4244(m, dW)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4244(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	r1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < r1 {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = r1 + 1
g7:
	dZ = Fn4400(m, d)
	a = m.M
	if dZ == 0 {
		ci = I
		cj = dY
		ck = aq
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = I
	Bn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Bn
	Bo = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dZ
	r2 = 0
	aV = m.Env.PyObject_VectorcallMethod(m, Bp, b+272, int32(-2147483645), r2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aV
	Fn4244(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = r2
	r3 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < r3 {
		goto c3
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = r4
	if r4 != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
c3:
	if aV == 0 {
		ci = I
		cj = dY
		ck = aq
		goto g
	}
	Bq = m.Env.PyDict_SetItem(m, aR, aq, aV)
	a = m.M
	if Bq != 0 {
		ci = I
		cj = dY
		ck = aq
		goto g
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < r5 {
		ii = I
		ij = aV
		ik = aq
		il = aq
		im = I
		goto c4
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = r6
	if r6 == 0 {
		goto g8
	}
	ii = I
	ij = aV
	ik = aq
	il = aq
	im = I
c4:
	fb = ii
	fc = 2
	fd = ij
	fe = ik
	dW = il
	dX = im
	goto aw
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = r8
	sa = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < sa {
		goto c5
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = sb
	if sb != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
c5:
	Fn4244(m, r7)
	a = m.M
	Fn4244(m, r9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aR
	Br = m.G1
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ab
	ff = m.Env.PyObject_VectorcallMethod(m, Bs, b+272, int32(-2147483646), int32(0))
	a = m.M
	sc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < sc {
		goto c6
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = sd
	if sd != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
c6:
	se = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < se {
		goto c7
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = sf
	if sf != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
c7:
	sg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < sg {
		goto c8
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = sh
	if sh != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
c8:
	in = 0
	if ff == in {
		a6 = rK
		a7 = in
		goto b
	}
	si = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < si {
		goto c9
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = sj
	if sj != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
c9:
	Bt = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[22])))
	Bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sl = *(*int32)(unsafe.Add(a, uint32(Bu)+72))
	if sl == 0 {
		goto g9
	}
	Bv = m.T0[sl].(func(*base.Module, int32, int32) int32)(m, c, sk)
	a = m.M
	ac = Bv
ha:
	sm = 489
	if ac == 0 {
		a6 = sm
		a7 = in
		goto b
	}
	sn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < sn {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = sn + 1
hb:
	so = 0
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == so {
		goto u
	}
	sp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = sp
	Bx = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[22])))
	By = *(*int32)(unsafe.Add(a, uint32(k)+4))
	sr = *(*int32)(unsafe.Add(a, uint32(By)+72))
	if sr == sp {
		goto hc
	}
	Bz = m.T0[sr].(func(*base.Module, int32, int32) int32)(m, k, sq)
	a = m.M
	aX = Bz
hd:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aX
	if aX == 0 {
		goto u
	}
	BB = m.G5
	if aX != BB {
		goto he
	}
	ss = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ss + 19817
	BC = m.G4
	BD = *(*int32)(unsafe.Add(a, uint32(BC)))
	BE = m.Env.PyErr_Format(m, BD, ss+122409, b+96)
	a = m.M
	goto u
g2:
	ie = 1
	ig = aU
	ih = aU
	goto c2
g3:
	ie = 2
	ig = bG
	ih = ak
	goto c2
g8:
	fb = I
	fc = 0
	fd = aV
	fe = aq
	dW = aq
	dX = I
	goto aw
g6:
	r7 = dW
	r8 = 0
	r9 = dX
	goto c0
g5:
	ii = fb
	ij = fd
	ik = fe
	il = fe
	im = fb
	goto c4
g4:
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	fc = 1
	goto aw
g9:
	Bw = m.Env.PyObject_GetAttr(m, c, sk)
	a = m.M
	ac = Bw
	goto ha
hc:
	BA = m.Env.PyObject_GetAttr(m, k, sq)
	a = m.M
	aX = BA
	goto hd
he:
	BF = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[27])))
	aY = Fn4401(m, aX, BG, b+316, b+308)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aY
	if aY == 0 {
		goto u
	}
	st = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < st {
		goto da
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = su
	if su != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
da:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aZ
	sv = *(*int32)(unsafe.Add(a, uint32(b)+300))
	BH = *(*int32)(unsafe.Add(a, uint32(b)+316))
	sw = *(*int32)(unsafe.Add(a, uint32(b)+308))
	BI = Fn4399(m, aY, BH, b+312, b+296, b+304, sw)
	a = m.M
	switch BI + 1 {
	case 0:
		iL = sv
		iM = aZ
		iN = aZ
		goto ah
	case 1:
		sJ = aZ
		sK = sv
		sL = aZ
		goto db
	default:
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+296))
	io = 0
	Fn4244(m, io)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4244(m, io)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = io
	sx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < sx {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = sx + 1
hf:
	fg = 0
	d0 = Fn4400(m, d)
	a = m.M
	if d0 == fg {
		cf = al
		cg = fg
		ch = bH
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = al
	BJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = BJ
	BK = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d0
	sy = 0
	ca = m.Env.PyObject_VectorcallMethod(m, BL, b+272, int32(-2147483645), sy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ca
	Fn4244(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = sy
	sz = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < sz {
		goto dc
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = sA
	if sA != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
dc:
	if ca == 0 {
		cf = al
		cg = fg
		ch = bH
		goto h
	}
	BM = m.Env.PyDict_SetItem(m, aW, bH, ca)
	a = m.M
	if BM != 0 {
		cf = al
		cg = fg
		ch = bH
		goto h
	}
	sB = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < sB {
		goto hg
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = sC
	if sC != 0 {
		goto hh
	}
	ip = 0
	iq = al
	ir = bH
dd:
	fh = al
	fi = ip
	d1 = iq
	fj = bH
	d2 = ir
	fk = ca
ax:
	switch fi {
	case 0:
		goto hi
	case 1:
		goto hj
	default:
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = d3
	BN = *(*int32)(unsafe.Add(a, uint32(b)+316))
	BO = Fn4399(m, aY, BN, b+312, b+296, b+304, sw)
	a = m.M
	switch BO + 1 {
	case 0:
		iL = d3
		iM = d1
		iN = d2
		goto ah
	case 1:
		goto hk
	default:
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn4244(m, d2)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4244(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	sD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < sD {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = sD + 1
hl:
	d4 = Fn4400(m, d)
	a = m.M
	if d4 == 0 {
		cf = J
		cg = d3
		ch = ar
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = J
	BP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = BP
	BQ = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d4
	sE = 0
	a0 = m.Env.PyObject_VectorcallMethod(m, BR, b+272, int32(-2147483645), sE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a0
	Fn4244(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = sE
	sF = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < sF {
		goto de
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = sG
	if sG != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
de:
	if a0 == 0 {
		cf = J
		cg = d3
		ch = ar
		goto h
	}
	BS = m.Env.PyDict_SetItem(m, aW, ar, a0)
	a = m.M
	if BS != 0 {
		cf = J
		cg = d3
		ch = ar
		goto h
	}
	sH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < sH {
		is = J
		it = J
		iu = ar
		iv = ar
		iw = a0
		goto df
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = sI
	if sI == 0 {
		goto hm
	}
	is = J
	it = J
	iu = ar
	iv = ar
	iw = a0
df:
	fh = is
	fi = 2
	d1 = it
	fj = iu
	d2 = iv
	fk = iw
	goto ax
db:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = sK
	sM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < sM {
		goto dg
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = sN
	if sN != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
dg:
	Fn4244(m, sJ)
	a = m.M
	Fn4244(m, sL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aW
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ac
	fl = m.Env.PyObject_VectorcallMethod(m, BU, b+272, int32(-2147483646), int32(0))
	a = m.M
	sO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < sO {
		goto dh
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = sP
	if sP != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
dh:
	sQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < sQ {
		goto di
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = sR
	if sR != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
di:
	sS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < sS {
		goto dj
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = sT
	if sT != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
dj:
	ix = 0
	if fl == ix {
		a6 = sm
		a7 = ix
		goto b
	}
	sU = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < sU {
		goto dk
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = sV
	if sV != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
dk:
	BV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[23])))
	BW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sX = *(*int32)(unsafe.Add(a, uint32(BW)+72))
	if sX == 0 {
		goto hn
	}
	BX = m.T0[sX].(func(*base.Module, int32, int32) int32)(m, c, sW)
	a = m.M
	ad = BX
ho:
	sY = 492
	if ad == 0 {
		a6 = sY
		a7 = ix
		goto b
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < sZ {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = sZ + 1
hp:
	s0 = 0
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 == s0 {
		goto v
	}
	s1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = s1
	BZ = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[23])))
	B0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	s3 = *(*int32)(unsafe.Add(a, uint32(B0)+72))
	if s3 == s1 {
		goto hq
	}
	B1 = m.T0[s3].(func(*base.Module, int32, int32) int32)(m, k, s2)
	a = m.M
	a2 = B1
hr:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a2
	if a2 == 0 {
		goto v
	}
	B3 = m.G5
	if a2 != B3 {
		goto hs
	}
	s4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s4 + 19817
	B4 = m.G4
	B5 = *(*int32)(unsafe.Add(a, uint32(B4)))
	B6 = m.Env.PyErr_Format(m, B5, s4+122409, b+112)
	a = m.M
	goto v
hg:
	ip = 1
	iq = aZ
	ir = aZ
	goto dd
hh:
	ip = 2
	iq = al
	ir = bH
	goto dd
hm:
	fh = J
	fi = 0
	d1 = J
	fj = ar
	d2 = ar
	fk = a0
	goto ax
hk:
	sJ = d2
	sK = 0
	sL = d1
	goto db
hj:
	is = fh
	it = fh
	iu = fj
	iv = fj
	iw = fk
	goto df
hi:
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
	fi = 1
	goto ax
hn:
	BY = m.Env.PyObject_GetAttr(m, c, sW)
	a = m.M
	ad = BY
	goto ho
hq:
	B2 = m.Env.PyObject_GetAttr(m, k, s2)
	a = m.M
	a2 = B2
	goto hr
hs:
	B7 = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[27])))
	a3 = Fn4401(m, a2, B8, b+312, b+308)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = a3
	if a3 == 0 {
		goto v
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < s5 {
		goto dl
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = s6
	if s6 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
dl:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a4
	s7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	B9 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Ca = Fn4399(m, a3, B9, b+316, b+300, b+304, s8)
	a = m.M
	switch Ca + 1 {
	case 0:
		iH = s7
		iI = a4
		iJ = a4
		goto ai
	case 1:
		tl = a4
		tm = s7
		tn = a4
		goto dm
	default:
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+300))
	iy = 0
	Fn4244(m, iy)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4244(m, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iy
	s9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < s9 {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = s9 + 1
ht:
	fm = 0
	d5 = Fn4400(m, d)
	a = m.M
	if d5 == fm {
		cc = am
		cd = fm
		ce = bI
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = am
	Cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Cb
	Cc = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d5
	ta = 0
	cb = m.Env.PyObject_VectorcallMethod(m, Cd, b+272, int32(-2147483645), ta)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cb
	Fn4244(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ta
	tb = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < tb {
		goto dn
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = tc
	if tc != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
dn:
	if cb == 0 {
		cc = am
		cd = fm
		ce = bI
		goto i
	}
	Ce = m.Env.PyDict_SetItem(m, a1, bI, cb)
	a = m.M
	if Ce != 0 {
		cc = am
		cd = fm
		ce = bI
		goto i
	}
	td = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < td {
		goto hu
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = te
	if te != 0 {
		goto hv
	}
	iz = 0
	iA = bI
	iB = am
do:
	fn = am
	fo = iz
	fp = cb
	fq = bI
	d6 = iA
	d7 = iB
ay:
	switch fo {
	case 0:
		goto hw
	case 1:
		goto hx
	default:
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = d8
	Cf = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Cg = Fn4399(m, a3, Cf, b+316, b+300, b+304, s8)
	a = m.M
	switch Cg + 1 {
	case 0:
		iH = d8
		iI = d6
		iJ = d7
		goto ai
	case 1:
		goto hy
	default:
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn4244(m, d6)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4244(m, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	tf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < tf {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = tf + 1
hz:
	d9 = Fn4400(m, d)
	a = m.M
	if d9 == 0 {
		cc = K
		cd = d8
		ce = as
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = K
	Ch = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Ch
	Ci = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d9
	tg = 0
	a5 = m.Env.PyObject_VectorcallMethod(m, Cj, b+272, int32(-2147483645), tg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a5
	Fn4244(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = tg
	th = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < th {
		goto dp
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = ti
	if ti != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
dp:
	if a5 == 0 {
		cc = K
		cd = d8
		ce = as
		goto i
	}
	Ck = m.Env.PyDict_SetItem(m, a1, as, a5)
	a = m.M
	if Ck != 0 {
		cc = K
		cd = d8
		ce = as
		goto i
	}
	tj = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < tj {
		iC = K
		iD = a5
		iE = as
		iF = as
		iG = K
		goto dq
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = tk
	if tk == 0 {
		goto hA
	}
	iC = K
	iD = a5
	iE = as
	iF = as
	iG = K
dq:
	fn = iC
	fo = 2
	fp = iD
	fq = iE
	d6 = iF
	d7 = iG
	goto ay
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = tm
	to = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < to {
		goto dr
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = tp
	if tp != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
dr:
	Fn4244(m, tl)
	a = m.M
	Fn4244(m, tn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a1
	Cl = m.G1
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ad
	fr = m.Env.PyObject_VectorcallMethod(m, Cm, b+272, int32(-2147483646), int32(0))
	a = m.M
	tq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < tq {
		goto ds
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = tr
	if tr != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ds:
	ts = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ts {
		goto dt
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = tt
	if tt != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
dt:
	tu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < tu {
		goto du
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = tv
	if tv != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
du:
	if fr != 0 {
		goto hB
	}
	ea = sY
	eb = 0
	goto m
hu:
	iz = 1
	iA = a4
	iB = a4
	goto do
hv:
	iz = 2
	iA = bI
	iB = am
	goto do
hA:
	fn = K
	fo = 0
	fp = a5
	fq = as
	d6 = as
	d7 = K
	goto ay
hy:
	tl = d6
	tm = 0
	tn = d7
	goto dm
hx:
	iC = fn
	iD = fp
	iE = fq
	iF = fq
	iG = fn
	goto dq
hw:
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
	fo = 1
	goto ay
hB:
	tw = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < tw {
		h = k
		au = eO
		g = X
		j = n
		goto W
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = tx
	if tx != 0 {
		h = k
		au = eO
		g = X
		j = n
		goto W
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
	h = k
	au = eO
	g = X
	j = n
	goto W
ec:
	ut = 122704
	goto ed
dB:
	Ct = *(*int32)(unsafe.Add(a, uint32(s)))
	vf = u
	vg = p
	vh = w
	jB = s
	vi = x
	vj = 0
	vk = y
	vl = z
	vm = A
	vn = B
	vo = C
	jC = Ct
	vp = v
	goto aE
}
func Fn5276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, FB, b, nS, FC, iI, FD, dX, nT, nU, FE, FF, FG, nV, iJ, f6 int32
	var FH, FI, iK, dY, nW, nX, iL, iM, iN, nY, nZ, bx, f7, f8, n0, FJ int32
	var T, n1, n2, iO, n3, n4, n5, iP, E, n6, n7, FK, iQ, FL, dZ, n8 int32
	var n9, FM, FN, FO, oa, at, FP, ob, FQ, oc, FR, FS, iR, f9, od, iS int32
	var FT, FU, iT, iU, oe, of, iV, iW, iX, og, oh, ga, gb, FV, FW, O int32
	var gc, oi, oj, d0, iY, ok, ol, FX, om, FY, on, FZ, F0, bT, by, oo int32
	var F1, op, F2, bU, oq, F3, F4, am, gd, or, os, ot, ou, iZ, ov, ow int32
	var ox, F5, oy, oz, bV, F6, oA, oB, oC, U, F7, oD, oE, bW, oF, oG int32
	var oH, ge, F8, i0, oI, F9, i1, d1, oJ, oK, i2, i3, i4, oL, oM, bz int32
	var gf, gg, oN, Ga, Gb, oO, oP, i5, oQ, oR, oS, oT, oU, oV, af, bA int32
	var d2, Gc, i6, bX, Gd, oW, i7, oX, i8, oY, Ge, d3, bB, bC, bD, oZ int32
	var Gf, o0, Gg, o1, Gh, o2, Gi, Gj, aI, o3, i9, o4, o5, Gk, Gl, Gm int32
	var o6, o7, ja, o8, o9, C, e, d4, Gn, Go, Gp, jb, pa, pb, jc, pc int32
	var pd, pe, Gq, Gr, pf, Gs, Gt, Gu, gh, pg, ph, Gv, Gw, pi, jd, pj int32
	var pk, pl, Gx, pm, Gy, pn, Gz, GA, aJ, po, pp, GB, pq, je, GC, GD int32
	var GE, GF, pr, ps, pt, pu, pv, an, GG, GH, d5, GI, GJ, jf, d6, pw int32
	var px, jg, jh, ji, py, pz, d7, gi, gj, GK, GL, jj, pA, pB, jk, au int32
	var GM, GN, GO, GP, pC, pD, GQ, GR, pE, gk, GS, pF, GT, pG, GU, GV int32
	var bY, jl, GW, GX, jm, d8, pH, pI, jn, jo, jp, pJ, pK, aK, gl, gm int32
	var GY, GZ, d9, pL, G2, pM, G3, G6, pN, pO, jq, pP, pQ, pR, jr, pS int32
	var pT, pU, ah, pV, G7, pW, G8, pX, Ha, Hb, bZ, ea, pY, Hc, pZ, gn int32
	var Hd, He, Hf, Hg, js, p0, p1, p2, p3, Hh, Hi, Y, eb, Hj, Hk, Hl int32
	var bE, Hm, Hn, jt, ju, p4, p5, p6, p7, ec, p8, p9, qa, Ho, Hp, Hq int32
	var qb, qc, gp, qd, qe, jv, qf, qg, qh, ed, Hr, qi, Hs, qj, Ht, Hu int32
	var aL, qk, Hv, ql, jw, Hw, Hx, Hy, Hz, qm, qn, qo, HA, HB, ai, ee int32
	var HC, HD, HE, ef, HF, HG, jx, jy, qp, qq, jz, jA, jB, qr, qs, gq int32
	var gr, qt, HH, HI, gs, HJ, jC, qu, qv, qw, qx, qy, jD, qz, qA, qB int32
	var eg, HK, qC, HL, qD, HM, HN, ao, qE, qF, HO, qG, HP, qH, HQ, HR int32
	var gt, HS, b0, qI, HT, HU, HV, qJ, qK, jE, qL, qM, qN, qO, jF, qP int32
	var qQ, qR, g, jG, qS, qT, V, qU, HW, qV, HX, qW, HY, HZ, aM, qX int32
	var H0, H1, H2, H3, qY, qZ, gu, H4, gv, q0, q1, q2, q3, jH, q4, H5 int32
	var H6, q5, jI, q6, q7, jJ, q8, H7, H8, H9, jK, Z, Ia, q9, Ib, ra int32
	var Ic, Id, gw, rb, rc, Ie, If, rd, eh, jL, re, rf, gx, ei, gy, Ig int32
	var Ih, ap, Ii, rg, Ij, rh, Ik, Il, jM, Im, ri, In, rj, Io, Ip, bF int32
	var Iq, gz, rk, Ir, Is, It, rl, gA, Iu, Iv, rm, b1, Iw, rn, Ix, ro int32
	var Iy, Iz, av, rp, IA, rq, IB, rr, IC, ID, jN, IE, IF, aN, IG, IH int32
	var gB, jO, rs, rt, ru, rv, ej, jP, rw, rx, II, ry, rz, rA, IJ, jQ int32
	var IK, IL, jR, ek, rB, rC, jS, jT, jU, rD, rE, cv, gC, gD, IM, IN int32
	var IO, bG, rF, IP, IQ, rG, rH, jV, rI, rJ, jW, rK, rL, rM, rN, rO int32
	var jX, rP, rQ, jY, aO, rR, IR, IS, rS, rT, jZ, rU, IT, rV, gE, rW int32
	var rX, el, IU, IV, IW, IX, j0, rY, rZ, IY, IZ, I0, j1, r0, em, r1 int32
	var en, j2, r2, r3, r4, j3, r5, r6, j4, r7, I1, j5, j6, I2, eo, r8 int32
	var j7, r9, sa, j8, I3, sb, sc, I4, I5, I6, j9, I7, I8, I9, ka, sd int32
	var se, sf, sg, sh, si, sj, sk, ep, eq, er, Ja, Jb, Jc, Jd, sl, h int32
	var f, sm, Je, sn, Jf, so, Jg, Jh, c, aa, sp, Ji, sq, Jj, sr, Jk int32
	var Jl, i, ad, ss, Jm, st, Jn, su, Jo, Jp, aP, es, Jq, Jr, Js, Jt int32
	var sv, sw, Ju, gF, sx, sy, sz, kb, Jv, sA, Jw, sB, Jx, Jy, aQ, Jz int32
	var JA, JB, JC, sC, sD, JD, gG, sE, sF, sG, sH, JE, sI, JF, sJ, JG int32
	var JH, aR, JI, JJ, JK, JL, sK, sL, JM, gH, sM, sN, sO, JN, JO, sP int32
	var JP, JQ, sQ, sR, JR, sS, JS, sT, JT, JU, aj, sU, gI, JV, JW, cw int32
	var sV, kc, sW, sX, sY, sZ, JX, s0, JY, s1, JZ, J0, aq, s2, gJ, J1 int32
	var J2, cx, s3, kd, s4, s5, s6, J3, s7, J4, s8, J5, J6, ar, s9, ke int32
	var J7, J8, et, ta, kf, tb, tc, td, kg, J9, Ka, kh, eu, te, tf, ki int32
	var kj, kk, tg, th, ev, gK, gL, Kb, Kc, ti, tj, tk, tl, tm, tn, kl int32
	var to, tp, km, Kd, tq, b2, Ke, Kf, b3, cy, Kg, Kh, Ki, Kj, Kk, tr int32
	var ts, tt, tu, cz, Kl, Km, b4, Kn, Ko, Kp, Kq, Kr, tv, Ks, Kt, tw int32
	var tx, kn, Ku, Kv, cA, ko, ty, tz, kp, kq, kr, tA, tB, ew, gM, gN int32
	var Kw, Kx, Ky, Kz, ks, tC, tD, kt, tE, tF, ku, tG, tH, tI, gO, tJ int32
	var tK, tL, KA, tM, KB, tN, KC, KD, b5, tO, tP, KE, tQ, gP, KF, KG int32
	var KH, KI, kv, tR, tS, tT, D, KJ, gQ, KK, KL, tU, KM, tV, tW, KN int32
	var gR, KO, KP, KQ, tX, KR, tY, tZ, KS, KT, t0, KU, t1, kw, t2, t3 int32
	var t4, gS, kx, ky, KV, gT, KW, KX, t5, KY, kz, KZ, t6, K0, t7, K1 int32
	var K2, kA, K3, kB, K4, K5, kC, kD, t8, t9, kE, kF, kG, ua, ub, gU int32
	var gV, K6, K7, K8, K9, La, kH, uc, ud, kI, ue, uf, ug, ex, Lb, ey int32
	var gW, Lc, uh, Ld, Le, ez, Lf, kJ, Lg, Lh, kK, kL, ui, uj, kM, kN int32
	var kO, uk, ul, gX, gY, Li, Lj, Lk, Ll, Lm, Ln, um, kP, un, uo, up int32
	var uq, Lo, gZ, kQ, ur, us, Lp, ut, Lq, uu, Lr, uv, Ls, Lt, g0, Lu int32
	var Lv, Lw, Lx, Ly, eA, uw, Lz, ux, LA, LB, LC, LD, kR, uy, uz, kS int32
	var uA, uB, aS, LE, LF, uC, LG, LH, uD, uE, kT, uF, LI, uG, kU, uH int32
	var uI, eB, LJ, LK, LL, LM, LN, LO, kV, LP, LQ, uJ, uK, uL, LR, LS int32
	var LT, LU, LV, kW, uM, kX, uN, kY, uO, uP, LW, LX, g1, uQ, kZ, uR int32
	var uS, k0, uT, LY, k1, k2, LZ, uU, uV, k3, uW, uX, k4, L0, L7, L9 int32
	var uY, uZ, Ma, Mb, Mc, Md, Me, u0, Mf, Mg, Mh, Mi, Mj, eC, k5, u1 int32
	var u2, u3, u4, u5, u6, u7, eD, g2, aw, Mk, Ml, ax, u8, k6, Mm, Mn int32
	var Mo, Mp, u9, va, Mq, b6, Mr, vb, Ms, vc, Mt, bH, vd, Mu, Mv, eE int32
	var Mw, Mx, g3, My, ve, Mz, vf, MA, MB, k7, MC, MD, k8, vg, vh, k9 int32
	var ME, MF, la, lb, vi, vj, lc, ld, le, vk, vl, g4, g5, MG, MH, MI int32
	var MJ, lf, vm, vn, lg, b7, MK, ML, MM, MN, MO, MP, vo, vp, MQ, MR int32
	var MS, g6, vq, vr, vs, vt, MT, MU, vu, lh, MV, MW, MX, MY, vv, MZ int32
	var M0, b8, M1, vw, M2, vx, M3, M4, P, Q, R, K, L, li, vy, M5 int32
	var M6, vz, lj, vA, vB, g7, vC, M7, vD, vE, M8, M9, vF, Na, Nb, lk int32
	var vG, vH, ll, ab, vI, Nc, vJ, Nd, vK, Ne, Nf, aT, vL, Ng, Nh, Ni int32
	var Nj, vM, vN, Nk, g8, vO, vP, vQ, lm, vR, vS, Nl, Nm, vT, Nn, No int32
	var Np, g9, aU, Nq, vU, Nr, eF, Ns, Nt, Nu, ln, vV, vW, vX, aV, vY int32
	var Nv, Nw, vZ, v0, lo, v1, Nx, v2, lp, v3, v4, eG, Ny, Nz, NA, NB int32
	var lq, v5, v6, NC, ND, NE, lr, v7, ls, v8, lt, v9, wa, lu, wb, wc int32
	var lv, wd, NF, lw, lx, NG, we, wf, ly, wg, wh, lz, NH, wi, wj, NI int32
	var NJ, NK, wk, NL, NM, NN, lA, wl, wm, wn, wo, wp, wq, wr, eH, ha int32
	var cB, aW, NO, ws, NP, wt, NQ, NR, aX, eI, NS, NT, NU, NV, wu, wv int32
	var NW, hb, ww, wx, wy, wz, wA, cC, NX, wB, NY, NZ, lB, N0, N1, wC int32
	var wD, wE, eJ, wF, N2, wG, wH, N3, lC, N4, N5, N6, lD, wI, wJ, wK int32
	var b9, N7, N8, N9, Oa, wL, wM, Ob, hc, wN, wO, wP, cD, wQ, Oc, Od int32
	var wR, wS, wT, Oe, Of, bI, Og, wU, Oh, wV, Oi, Oj, ay, wW, wX, Ok int32
	var wY, Ol, wZ, Om, On, hd, Oo, Op, lE, lF, w0, w1, w2, w3, eK, lG int32
	var w4, w5, Oq, lH, w6, w7, w8, w9, xa, xb, Or, xc, eL, Os, Ot, lI int32
	var xd, xe, lJ, Ou, Ov, lK, lL, xf, xg, lM, lN, lO, xh, xi, he, hf int32
	var Ow, Ox, eM, xj, Oy, xk, Oz, OA, OB, xl, xm, lP, xn, xo, lQ, xp int32
	var xq, hg, xr, xs, xt, OC, OD, eN, xu, hh, OE, OF, lR, lS, xv, xw int32
	var lT, lU, lV, xx, xy, hi, hj, OG, OH, OI, OJ, OK, OL, xz, lW, xA int32
	var xB, xC, hk, xD, xE, hl, OM, ON, eO, lX, OO, xF, OP, xG, OQ, OR int32
	var az, lY, xH, xI, xJ, OS, OT, OU, xK, OV, OW, OX, xL, OY, OZ, lZ int32
	var cE, xM, xN, l2, l3, xO, xP, ca, hm, hn, O0, O1, O2, O3, O4, cb int32
	var xQ, O5, O6, l4, xR, xS, l5, xT, xU, xV, xW, xX, xY, xZ, x0, ho int32
	var x1, x2, O7, O8, bJ, l6, l7, x3, O9, x4, Pa, x5, Pb, Pc, l8, x6 int32
	var x7, hp, ae, l9, Pd, x8, Pe, Pf, Pg, ma, Ph, Pi, x9, Pj, ya, mb int32
	var Pk, hq, yb, hr, Pl, Pm, hs, mc, yc, Pn, Po, md, cF, Pp, Pq, yd int32
	var ye, Pr, me, yf, yg, cc, yh, yi, yj, Ps, yk, Pt, Pu, Pv, yl, Pw int32
	var Px, ym, yn, Py, eP, ht, Pz, hu, yo, PA, PB, eQ, yp, PC, yq, PD int32
	var yr, PE, PF, cG, PG, PH, PI, ys, yt, yu, PJ, PK, yv, yw, PL, yx int32
	var PM, yy, PN, PO, cd, yz, mf, PP, PQ, cH, mg, yA, yB, mh, mi, mj int32
	var yC, yD, hv, eR, hw, PR, PS, eS, yE, PT, yF, PU, PV, yG, yH, mk int32
	var yI, yJ, yK, yL, ml, yM, yN, yO, mm, yP, yQ, cI, yR, eT, PW, PX int32
	var yS, PY, yT, PZ, yU, P0, P1, aY, yV, P2, yW, hx, P3, P4, cJ, P5 int32
	var yX, yY, mn, P6, P7, mo, mp, yZ, y0, mq, mr, ms, y1, y2, hy, hz int32
	var P8, P9, Qa, Qb, y3, y4, mt, y5, y6, mu, cK, hA, Qc, Qd, aZ, Qe int32
	var Qf, mv, cL, y7, y8, mw, mx, y9, za, hB, ce, hC, Qg, Qh, Qi, Qj int32
	var Qk, zb, zc, zd, ze, hD, zf, zg, hE, Ql, Qm, eU, my, Qn, zh, Qo int32
	var zi, Qp, Qq, mz, mA, zj, zk, mB, Qr, Qs, Qt, zl, Qu, Qv, Qw, cM int32
	var mC, Qx, Qy, cN, mD, zm, zn, mE, mF, mG, zo, zp, hF, eV, hG, Qz int32
	var QA, QB, eW, zq, QC, zr, QD, QE, mH, zs, zt, zu, zv, mI, zw, zx int32
	var zy, mJ, zz, zA, zB, hH, hI, zC, bK, a0, bL, bM, zD, QF, zE, QG int32
	var zF, QH, QI, a1, zG, mK, zH, zI, QJ, QK, QL, zJ, zK, mL, zL, zM int32
	var mM, zN, QM, mN, QN, QO, QP, QQ, mO, zO, zP, zQ, cO, zR, zS, hJ int32
	var QR, QS, eX, QT, QU, mP, mQ, zT, zU, mR, mS, mT, zV, zW, hK, hL int32
	var QV, QW, QX, QY, QZ, Q0, zX, mU, zY, zZ, z0, cP, z1, z2, z3, Q1 int32
	var z4, Q2, z5, Q3, Q4, cf, mV, z6, Q5, z7, mW, Q6, Q7, Q8, Q9, mX int32
	var z8, z9, hM, Aa, Ab, Ac, Ad, Ra, Rb, Rc, Rd, Re, eY, Ae, Af, Ag int32
	var Ah, mY, Rf, Rg, Rh, Ri, Rj, eZ, Ai, Aj, Ak, Al, hN, Am, An, Ao int32
	var mZ, Ap, Aq, Ar, As, At, W, Rk, Rl, Au, Av, Rm, Rn, m0, Aw, Ax int32
	var m1, m2, Ay, Az, AA, AB, AC, AD, AE, AF, AG, AH, AI, AJ, hO, hP int32
	var AK, AL, AM, AN, AO, e0, e1, AP, AQ, AR, AS, AT, AU, e2, cg, ch int32
	var AV, AW, AX, AY, AZ, m3, m4, m5, m6, A0, A1, bN, bO, m7, m8, m9 int32
	var a2, a3, a4, a5, A2, A3, A4, A5, A6, na, hQ, e3, e4, e5, e6, e7 int32
	var e8, e9, hR, A7, A8, A9, Ba, Bb, Bc, Bd, Be, Bf, Bg, Bh, nb, Bi int32
	var Bj, Bk, Bl, ci, cj, ck, cl, hS, hT, hU, hV, hW, hX, Bm, Bn, Bo int32
	var Bp, nc, Bq, Br, Bs, Bt, hY, nd, ne, nf, Bu, Bv, Bw, Bx, By, Bz int32
	var ng, BA, BB, BC, nh, BD, BE, BF, BG, fa, BH, BI, BJ, BK, ni, nj int32
	var BL, fb, fc, fd, fe, BM, ff, BN, hZ, h0, BO, fg, fh, fi, BP, BQ int32
	var BR, BS, BT, BU, BV, BW, BX, BY, BZ, a6, nk, aA, aB, as, Ro, cm int32
	var Rp, Rq, Rr, Rs, Rt, Ru, Rv, B0, cn, B1, nl, Rw, Rx, bP, Ry, B2 int32
	var Rz, B3, RA, RB, a7, B4, B5, RC, RD, nm, fj, B6, B7, nn, no, B8 int32
	var B9, co, h1, h2, RE, RF, RG, Ca, Cb, Cc, Cd, np, nq, Ce, Cf, h3 int32
	var h4, fk, RH, RI, Cg, Ch, RJ, RK, RL, RM, RN, RO, cQ, Ci, RP, RQ int32
	var RR, Cj, Ck, nr, Cl, RS, RT, RU, Cm, Cn, cR, ns, Co, Cp, RV, RW int32
	var nt, fl, Cq, Cr, nu, nv, Cs, Ct, bQ, h5, h6, RX, RY, RZ, fm, Cu int32
	var R0, Cv, R1, R2, nw, Cw, Cx, Cy, Cz, nx, CA, CB, CC, CD, CE, CF int32
	var h7, ny, CG, CH, CI, h8, h9, CJ, nz, CK, cp, cq, cr, cs, CL, CM int32
	var CN, CO, CP, CQ, CR, CS, CT, CU, CV, CW, CX, CY, ak, j, k, l int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, F, G, H int32
	var I, A, R3, bR, R4, R5, R6, R7, R8, CZ, R9, Sa, Sb, nA, aC, C0 int32
	var C1, nB, C2, C3, C4, Sc, Sd, Se, Sf, Sg, nC, C5, C6, C7, Sh, Si int32
	var Sj, Sk, nD, Sl, Sm, Sn, So, cS, Sp, Sq, Sr, Ss, St, Su, Sv, Sw int32
	var Sx, Sy, fn, C8, C9, Da, Db, Dc, Dd, De, Df, ag, ia, ib, ic, id int32
	var ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, aD, Sz, SA int32
	var SB, SC, SD, SE, Dg, Dh, SF, SG, SH, nE, a8, Di, Dj, nF, Dk, Dl int32
	var Dm, SI, SJ, SK, SL, SM, nG, Dn, Do, SN, SO, SP, SQ, nH, SR, SS int32
	var ST, Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, Dx, Dy, Dz, DA, DB, DC, DD int32
	var DE, DF, DG, DH, SU, nI, SV, SW, SX, SY, SZ, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, S0, S1, is, DI int32
	var DJ, S2, nJ, DK, DL, it, DM, S3, DN, S4, DO, S5, S6, a9, DP, DQ int32
	var S7, DR, nK, S8, S9, Ta, Tb, DS, DT, DU, DV, DW, DX, DY, ac, DZ int32
	var D0, D1, ct, cu, aE, aF, aG, aH, X, d, cT, cU, cV, fF, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var fG, bS, iu, D2, D3, D4, D5, D6, iv, D7, D8, D9, iw, Ea, Eb, Ec int32
	var ix, Ed, Ee, Ef, iy, Eg, Eh, Ei, iz, Ej, Ek, El, Em, Tc, Td, Te int32
	var nL, ba, En, Eo, nM, Ep, Eq, Er, Tf, Tg, Th, Ti, Tj, nN, Es, Et int32
	var Tk, Tl, Tm, Tn, nO, To, Tp, nP, Tq, Tr, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var nQ, Eu, nR, S, f3, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, Ev, iA, Ew, Ex, Ey, Ez, EA, EB int32
	var Ts, Tt, iB, EC, ED, EE, EF, dx, N, f4, f5, J, al, dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, iC, EG, EH, iD, EI, EJ, iE, EK, EL, iF, EM, EN int32
	var iG, EO, EP, iH, EQ, ER, ES, dV, dW, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, ET int32
	var EU, EV, EW, EX, EY, EZ, E0, E1, E2, E3, E4, E5, E6, E7, E8, E9 int32
	var Fa, Fb, Fc, Fd, Fe, Ff, Fg, Fh, Fi, Fj, Fk, Fl, Fm, Fn, Fo, Fp int32
	var Fq, Fr, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA int32
	_, _, _, _, _, _, _, _, _, _, _ = IX, I0, I6, LM, LT, Mc, NB, NE, NK, Pg, Pv
	B = 0
	FB = m.G0
	b = FB - 336
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = B
	nS = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[29])))
	iI = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[30])))
	FD = *(*int32)(unsafe.Add(a, uint32(iI)+12))
	dX = m.Env.X_PyDict_GetItem_KnownHash(m, FC, iI, FD)
	a = m.M
	if dX == B {
		goto eU
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < nT {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = nT + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dX
	f6 = dX
eW:
	FH = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	FI = m.G27
	if FH == FI {
		goto eX
	}
	bx = 0
	f7 = b + 180
	f8 = -2147483648
E:
	n0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bx
	FJ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	T = Fn4931(m, FJ, f7, f8)
	a = m.M
	if bx == n0 {
		goto F
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < n1 {
		goto F
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = n2
	if n2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
F:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+332))
	n3 = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < n3 {
		goto bd
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = n4
	if n4 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
bd:
	n5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = n5
	if T != 0 {
		goto eY
	}
	iP = n5
be:
	E = 0
	al = b
	dy = iP
	dz = E
	dA = E
	dB = E
	dC = 886
	dD = E
	dE = E
	dF = E
	dG = E
	dH = E
	dI = E
	dJ = E
	dK = E
	dL = E
	dM = E
	dN = E
	dO = E
	dP = E
	dQ = E
	dR = E
	dS = E
	dT = E
	dU = E
k:
	iC = *(*int32)(unsafe.Add(a, uint32(al)+332))
	if iC == 0 {
		goto G
	}
	EG = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < EG {
		goto G
	}
	EH = EG + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = EH
	if EH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
G:
	iD = *(*int32)(unsafe.Add(a, uint32(al)+328))
	if iD == 0 {
		goto H
	}
	EI = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < EI {
		goto H
	}
	EJ = EI + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = EJ
	if EJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
H:
	iE = *(*int32)(unsafe.Add(a, uint32(al)+324))
	if iE == 0 {
		goto I
	}
	EK = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < EK {
		goto I
	}
	EL = EK + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = EL
	if EL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
I:
	iF = *(*int32)(unsafe.Add(a, uint32(al)+296))
	if iF == 0 {
		goto J
	}
	EM = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < EM {
		goto J
	}
	EN = EM + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = EN
	if EN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
J:
	iG = *(*int32)(unsafe.Add(a, uint32(al)+276))
	if iG == 0 {
		goto K
	}
	EO = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < EO {
		goto K
	}
	EP = EO + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = EP
	if EP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
K:
	iH = *(*int32)(unsafe.Add(a, uint32(al)+244))
	if iH == 0 {
		goto L
	}
	EQ = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < EQ {
		goto L
	}
	ER = EQ + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = ER
	if ER != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
L:
	ES = m.G1
	Fn4944(m, ES+79623, dC, ES+3579)
	a = m.M
	dV = 0
	dW = al
	bb = dy
	bc = dz
	bd = dA
	be = dB
	bf = dD
	bg = dE
	bh = dF
	bi = dG
	bj = dH
	bk = dI
	bl = dJ
	bm = dK
	bn = dL
	bo = dM
	bp = dN
	bq = dO
	br = dP
	bs = dQ
	bt = dR
	bu = dS
	bv = dT
	bw = dU
l:
	if bc == 0 {
		goto M
	}
	ET = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ET {
		goto M
	}
	EU = ET + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = EU
	if EU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
M:
	if bd == 0 {
		goto N
	}
	EV = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < EV {
		goto N
	}
	EW = EV + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = EW
	if EW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
N:
	if be == 0 {
		goto O
	}
	EX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < EX {
		goto O
	}
	EY = EX + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = EY
	if EY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
O:
	if bw == 0 {
		goto P
	}
	EZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < EZ {
		goto P
	}
	E0 = EZ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = E0
	if E0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
P:
	if bv == 0 {
		goto Q
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < E1 {
		goto Q
	}
	E2 = E1 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = E2
	if E2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
Q:
	if bu == 0 {
		goto R
	}
	E3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < E3 {
		goto R
	}
	E4 = E3 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = E4
	if E4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
R:
	if bt == 0 {
		goto S
	}
	E5 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < E5 {
		goto S
	}
	E6 = E5 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = E6
	if E6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
S:
	if bs == 0 {
		goto T
	}
	E7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < E7 {
		goto T
	}
	E8 = E7 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = E8
	if E8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
T:
	if br == 0 {
		goto U
	}
	E9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < E9 {
		goto U
	}
	Fa = E9 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = Fa
	if Fa != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
U:
	if bq == 0 {
		goto V
	}
	Fb = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Fb {
		goto V
	}
	Fc = Fb + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Fc
	if Fc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
V:
	if bp == 0 {
		goto W
	}
	Fd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < Fd {
		goto W
	}
	Fe = Fd + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = Fe
	if Fe != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
W:
	if bo == 0 {
		goto X
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < Ff {
		goto X
	}
	Fg = Ff + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = Fg
	if Fg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
X:
	if bn == 0 {
		goto Y
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < Fh {
		goto Y
	}
	Fi = Fh + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = Fi
	if Fi != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
Y:
	if bm == 0 {
		goto Z
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Fj {
		goto Z
	}
	Fk = Fj + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = Fk
	if Fk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
Z:
	if bl == 0 {
		goto aa
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Fl {
		goto aa
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = Fm
	if Fm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aa:
	if bk == 0 {
		goto ab
	}
	Fn = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Fn {
		goto ab
	}
	Fo = Fn + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = Fo
	if Fo != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ab:
	if bj == 0 {
		goto ac
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Fp {
		goto ac
	}
	Fq = Fp + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = Fq
	if Fq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ac:
	if bi == 0 {
		goto ad
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Fr {
		goto ad
	}
	Fs = Fr + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = Fs
	if Fs != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ad:
	if bh == 0 {
		goto ae
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Ft {
		goto ae
	}
	Fu = Ft + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = Fu
	if Fu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ae:
	if bg == 0 {
		goto af
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Fv {
		goto af
	}
	Fw = Fv + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Fw
	if Fw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
af:
	if bf == 0 {
		goto ag
	}
	Fx = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Fx {
		goto ag
	}
	Fy = Fx + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = Fy
	if Fy != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ag:
	if bb == 0 {
		goto ah
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Fz {
		goto ah
	}
	FA = Fz + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = FA
	if FA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ah:
	m.G0 = dW + 336
	return dV
eY:
	n6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = n6
	n7 = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[29])))
	iQ = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[31])))
	FL = *(*int32)(unsafe.Add(a, uint32(iQ)+12))
	dZ = m.Env.X_PyDict_GetItem_KnownHash(m, FK, iQ, FL)
	a = m.M
	if dZ == n6 {
		goto eZ
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < n8 {
		at = dZ
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = n8 + 1
	at = dZ
bf:
	FP = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[32])))
	FQ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	oc = *(*int32)(unsafe.Add(a, uint32(FQ)+72))
	if oc == 0 {
		goto e0
	}
	FR = m.T0[oc].(func(*base.Module, int32, int32) int32)(m, at, ob)
	a = m.M
	iR = FR
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = iR
	f9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if iR == 0 {
		goto e2
	}
	if 1073741823 < f9 {
		goto bg
	}
	od = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = od
	if od != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bg:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+328))
	FT = *(*int32)(unsafe.Add(a, uint32(iS)+4))
	FU = m.G27
	if FT == FU {
		goto e3
	}
	ga = b + 180
	gb = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l1
	FV = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = FV
	FW = *(*int32)(unsafe.Add(a, uint32(b)+328))
	O = Fn4931(m, FW, ga, gb)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if gc == 0 {
		goto aj
	}
	oi = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < oi {
		goto aj
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = oj
	if oj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
aj:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d0
	iY = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ok = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < ok {
		goto bh
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = ol
	if ol != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	if O != 0 {
		goto e4
	}
	f4 = d0
	f5 = 888
u:
	J = 0
	al = b
	dy = f4
	dz = T
	dA = J
	dB = J
	dC = f5
	dD = J
	dE = J
	dF = J
	dG = J
	dH = J
	dI = J
	dJ = J
	dK = J
	dL = J
	dM = J
	dN = J
	dO = J
	dP = J
	dQ = J
	dR = J
	dS = J
	dT = J
	dU = J
	goto k
eU:
	nU = m.Env.PyErr_Occurred(m)
	a = m.M
	if nU == 0 {
		goto bi
	}
	FE = m.G13
	FF = *(*int32)(unsafe.Add(a, uint32(FE)))
	FG = m.Env.PyErr_GivenExceptionMatches(m, nU, FF)
	a = m.M
	if FG != 0 {
		goto e5
	}
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = nV
	iP = nV
	goto be
bi:
	iJ = Fn4947(m, iI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = iJ
	if iJ != 0 {
		f6 = iJ
		goto eW
	}
	iP = 0
	goto be
e5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bi
eX:
	iK = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(f6)+12))
	nW = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < nW {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = nW + 1
e6:
	nX = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < nX {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = nX + 1
e7:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = iK
	iM = 1
	iN = b + 176
	nY = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < nY {
		bx = dY
		f7 = iN
		f8 = iM
		goto E
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = nZ
	if nZ != 0 {
		bx = dY
		f7 = iN
		f8 = iM
		goto E
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
	bx = dY
	f7 = iN
	f8 = iM
	goto E
bj:
	f4 = 0
	f5 = 888
	goto u
eZ:
	n9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n9 == 0 {
		goto e8
	}
	FM = m.G13
	FN = *(*int32)(unsafe.Add(a, uint32(FM)))
	FO = m.Env.PyErr_GivenExceptionMatches(m, n9, FN)
	a = m.M
	if FO == 0 {
		goto bj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e8:
	oa = Fn4947(m, iQ)
	a = m.M
	if oa == 0 {
		goto bj
	}
	at = oa
	goto bf
e0:
	FS = m.Env.PyObject_GetAttr(m, at, ob)
	a = m.M
	iR = FS
	goto e1
j:
	N = 0
	al = b
	dy = dx
	dz = T
	dA = O
	dB = N
	dC = by
	dD = N
	dE = N
	dF = N
	dG = N
	dH = N
	dI = N
	dJ = N
	dK = N
	dL = N
	dM = N
	dN = N
	dO = N
	dP = N
	dQ = N
	dR = N
	dS = N
	dT = N
	dU = N
	goto k
ak:
	Ev = *(*int32)(unsafe.Add(a, uint32(d2)+92))
	iA = *(*int32)(unsafe.Add(a, uint32(Ev)))
	*(*int32)(unsafe.Add(a, uint32(Ev))) = d3
	if iA == 0 {
		goto al
	}
	Ew = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < Ew {
		goto al
	}
	Ex = Ew + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = Ex
	if Ex != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
al:
	if bB == 0 {
		goto am
	}
	Ey = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < Ey {
		goto am
	}
	Ez = Ey + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = Ez
	if Ez != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
am:
	if bC == 0 {
		goto an
	}
	EA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < EA {
		goto an
	}
	EB = EA + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = EB
	if EB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
an:
	Ts = m.G1
	Tt = *(*int32)(unsafe.Add(a, uint32(Ts)+uint32(_consts[33])))
	iB = Fn4980(m, U, Tt)
	a = m.M
	EC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < EC {
		goto bk
	}
	ED = EC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ED
	if ED != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bk:
	if iB != 0 {
		goto e9
	}
	al = b
	dy = de
	dz = T
	dA = O
	dB = bD
	dC = by
	dD = df
	dE = dg
	dF = dw
	dG = dh
	dH = di
	dI = dj
	dJ = dk
	dK = dl
	dL = dm
	dM = dn
	dN = do
	dO = dp
	dP = dq
	dQ = dr
	dR = ds
	dS = dt
	dT = du
	dU = dv
	goto k
bl:
	S = 0
	f3 = bD
	de = oZ
	df = S
	dg = S
	dh = S
	di = S
	dj = S
	dk = S
	dl = S
	dm = S
	dn = S
	do = S
	dp = S
	dq = S
	dr = S
	ds = S
	dt = S
	du = S
	dv = S
	dw = S
	goto ak
v:
	nQ = m.G5
	Eu = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if Eu <= 1073741823 {
		goto fa
	}
	dV = nQ
	dW = fH
	bb = fI
	bc = fJ
	bd = fK
	be = nQ
	bf = fL
	bg = fM
	bh = fN
	bi = fO
	bj = fP
	bk = fQ
	bl = fR
	bm = fS
	bn = fT
	bo = fU
	bp = fV
	bq = fW
	br = fX
	bs = fY
	bt = fZ
	bu = f0
	bv = f1
	bw = f2
	goto l
m:
	iu = *(*int32)(unsafe.Add(a, uint32(d)+324))
	if iu == 0 {
		goto ao
	}
	D2 = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < D2 {
		goto ao
	}
	D3 = D2 + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = D3
	if D3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
ao:
	D4 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = D4
	if bS == D4 {
		goto ap
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < D5 {
		goto ap
	}
	D6 = D5 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = D6
	if D6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ap:
	iv = *(*int32)(unsafe.Add(a, uint32(d)+296))
	if iv == 0 {
		goto aq
	}
	D7 = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < D7 {
		goto aq
	}
	D8 = D7 + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = D8
	if D8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
aq:
	D9 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = D9
	iw = *(*int32)(unsafe.Add(a, uint32(d)+332))
	if iw == D9 {
		goto ar
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < Ea {
		goto ar
	}
	Eb = Ea + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = Eb
	if Eb != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
ar:
	Ec = 0
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = Ec
	ix = *(*int32)(unsafe.Add(a, uint32(d)+276))
	if ix == Ec {
		goto as
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < Ed {
		goto as
	}
	Ee = Ed + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = Ee
	if Ee != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
as:
	Ef = 0
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = Ef
	iy = *(*int32)(unsafe.Add(a, uint32(d)+244))
	if iy == Ef {
		goto at
	}
	Eg = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < Eg {
		goto at
	}
	Eh = Eg + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = Eh
	if Eh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
at:
	Ei = 0
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = Ei
	iz = *(*int32)(unsafe.Add(a, uint32(d)+328))
	if iz == Ei {
		goto au
	}
	Ej = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < Ej {
		goto au
	}
	Ek = Ej + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = Ek
	if Ek != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
au:
	El = 0
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = El
	Em = m.G1
	Fn4944(m, Em+79623, fG, Em+3579)
	a = m.M
	Fn5254(m, d2, d+296, d+324, d+328)
	a = m.M
	Tc = *(*int32)(unsafe.Add(a, uint32(d)+296))
	*(*int32)(unsafe.Add(a, uint32(d)+228)) = Tc
	Td = *(*int32)(unsafe.Add(a, uint32(d)+324))
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = Td
	Te = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = Te
	nL = m.Env.PyTuple_FromArray(m, d+228, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = nL
	if nL == El {
		goto av
	}
	ba = Fn4980(m, U, nL)
	a = m.M
	En = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < En {
		goto bm
	}
	Eo = En + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = Eo
	if Eo != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bm:
	nM = *(*int32)(unsafe.Add(a, uint32(d)+332))
	Ep = *(*int32)(unsafe.Add(a, uint32(nM)))
	if 1073741823 < Ep {
		goto bn
	}
	Eq = Ep + -1
	*(*int32)(unsafe.Add(a, uint32(nM))) = Eq
	if Eq != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, nM)
	a = m.M
bn:
	Er = 0
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = Er
	if ba == Er {
		goto av
	}
	Tf = m.G22
	if ba == Tf {
		goto bo
	}
	Tg = m.G21
	if ba == Tg {
		goto bo
	}
	Th = m.G5
	if ba != Th {
		goto fb
	}
bo:
	Ti = m.G22
	nN = base.B2i32(ba == Ti)
fc:
	Es = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Es {
		goto bp
	}
	Et = Es + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = Et
	if Et != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bp:
	if nN < 0 {
		goto av
	}
	if nN != 0 {
		goto fd
	}
	Tk = m.Env.PyThreadState_Get(m)
	a = m.M
	Tl = *(*int32)(unsafe.Add(a, uint32(d)+296))
	Tm = *(*int32)(unsafe.Add(a, uint32(d)+324))
	Tn = *(*int32)(unsafe.Add(a, uint32(d)+328))
	Fn4969(m, Tk, Tl, Tm, Tn)
	a = m.M
	nO = 0
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = nO
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = nO
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = nO
av:
	Fn5258(m, d2, bB, d3, bC)
	a = m.M
	To = m.G5
	al = d
	dy = cT
	dz = cU
	dA = cV
	dB = To
	dC = fF
	dD = cW
	dE = cX
	dF = cY
	dG = cZ
	dH = c0
	dI = c1
	dJ = c2
	dK = c3
	dL = c4
	dM = c5
	dN = c6
	dO = c7
	dP = c8
	dQ = c9
	dR = da
	dS = db
	dT = dc
	dU = dd
	goto k
b:
	X = 0
	d = b
	cT = X
	cU = T
	cV = O
	fF = by
	cW = X
	cX = X
	cY = X
	cZ = X
	c0 = X
	c1 = X
	c2 = X
	c3 = X
	c4 = X
	c5 = X
	c6 = X
	c7 = X
	c8 = X
	c9 = X
	da = X
	db = aE
	dc = aF
	dd = aG
	fG = aH
	bS = X
	goto m
f:
	aE = 0
	aF = ct
	aG = e
	aH = cu
	goto b
bq:
	D1 = 0
	aE = D1
	aF = D1
	aG = e
	aH = D0
	goto b
br:
	aE = DZ
	aF = 0
	aG = an
	aH = 897
	goto b
bs:
	if DM == 0 {
		goto fe
	}
	S3 = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[34])))
	S4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	DO = *(*int32)(unsafe.Add(a, uint32(S4)+72))
	if DO == 0 {
		goto ff
	}
	S5 = m.T0[DO].(func(*base.Module, int32, int32) int32)(m, l0, DN)
	a = m.M
	a9 = S5
fg:
	DP = 899
	if a9 != 0 {
		goto fh
	}
	aE = 0
	aF = au
	aG = an
	aH = DP
	goto b
w:
	aE = ah
	aF = it
	aG = e
	aH = ea
	goto b
bt:
	Fn4894(m, bB)
	a = m.M
	Fn4894(m, d3)
	a = m.M
	Fn4894(m, bC)
	a = m.M
	S0 = m.G1
	S1 = *(*int32)(unsafe.Add(a, uint32(S0)+uint32(_consts[33])))
	is = Fn4980(m, U, S1)
	a = m.M
	DI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < DI {
		goto bu
	}
	DJ = DI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = DJ
	if DJ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bu:
	S2 = m.G5
	if is != 0 {
		goto fi
	}
	al = b
	dy = fo
	dz = T
	dA = O
	dB = S2
	dC = by
	dD = fp
	dE = fq
	dF = fr
	dG = fs
	dH = ft
	dI = fu
	dJ = fv
	dK = fw
	dL = fx
	dM = fy
	dN = fz
	dO = fA
	dP = fB
	dQ = fC
	dR = fD
	dS = ah
	dT = 0
	dU = fE
	goto k
fj:
	SU = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn4894(m, SU)
	a = m.M
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = nI
	SV = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn4894(m, SV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = nI
	SW = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn4894(m, SW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = nI
	SX = *(*int32)(unsafe.Add(a, uint32(b)+320))
	SY = *(*int32)(unsafe.Add(a, uint32(b)+316))
	SZ = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Fn5258(m, ed, SX, SY, SZ)
	a = m.M
	fo = ia
	fp = ib
	fq = ic
	fr = id
	fs = ie
	ft = ig
	fu = ih
	fv = ii
	fw = ij
	fx = ik
	fy = il
	fz = im
	fA = in
	fB = io
	fC = ip
	fD = iq
	fE = ir
	goto bt
bv:
	d = b
	cT = Dp
	cU = T
	cV = O
	fF = by
	cW = Dq
	cX = Dr
	cY = Ds
	cZ = Dt
	c0 = Du
	c1 = Dv
	c2 = Dw
	c3 = Dx
	c4 = Dy
	c5 = Dz
	c6 = DA
	c7 = DB
	c8 = DC
	c9 = DD
	da = DE
	db = ah
	dc = DF
	dd = DH
	fG = DG
	bS = 0
	goto m
aw:
	aD = 0
	Fn4894(m, aD)
	a = m.M
	Sz = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn4894(m, Sz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aD
	Fn4894(m, aD)
	a = m.M
	SA = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn4894(m, SA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aD
	SB = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn4894(m, SB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aD
	SC = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn4894(m, SC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aD
	SD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn4894(m, SD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aD
	Fn4894(m, aD)
	a = m.M
	SE = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn4894(m, SE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aD
	Dg = 905
	Dh = m.G1
	Fn4944(m, Dh+79623, Dg, Dh+3579)
	a = m.M
	Fn5254(m, ed, b+328, b+324, b+296)
	a = m.M
	SF = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = SF
	SG = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = SG
	SH = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = SH
	nE = m.Env.PyTuple_FromArray(m, b+228, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = nE
	if nE == aD {
		goto ax
	}
	a8 = Fn4980(m, Y, nE)
	a = m.M
	Di = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Di {
		goto bw
	}
	Dj = Di + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Dj
	if Dj != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bw:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Dk = *(*int32)(unsafe.Add(a, uint32(nF)))
	if 1073741823 < Dk {
		goto bx
	}
	Dl = Dk + -1
	*(*int32)(unsafe.Add(a, uint32(nF))) = Dl
	if Dl != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, nF)
	a = m.M
bx:
	Dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Dm
	if a8 == Dm {
		goto ax
	}
	SI = m.G22
	if a8 == SI {
		goto by
	}
	SJ = m.G21
	if a8 == SJ {
		goto by
	}
	SK = m.G5
	if a8 != SK {
		goto fk
	}
by:
	SL = m.G22
	nG = base.B2i32(a8 == SL)
fl:
	Dn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Dn {
		goto bz
	}
	Do = Dn + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Do
	if Do != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bz:
	if nG < 0 {
		goto ax
	}
	if nG != 0 {
		goto fj
	}
	SN = m.Env.PyThreadState_Get(m)
	a = m.M
	SO = *(*int32)(unsafe.Add(a, uint32(b)+328))
	SP = *(*int32)(unsafe.Add(a, uint32(b)+324))
	SQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn4969(m, SN, SO, SP, SQ)
	a = m.M
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = nH
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = nH
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = nH
ax:
	SR = *(*int32)(unsafe.Add(a, uint32(b)+320))
	SS = *(*int32)(unsafe.Add(a, uint32(b)+316))
	ST = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Fn5258(m, ed, SR, SS, ST)
	a = m.M
	Dp = ia
	Dq = ib
	Dr = ic
	Ds = id
	Dt = ie
	Du = ig
	Dv = ih
	Dw = ii
	Dx = ij
	Dy = ik
	Dz = il
	DA = im
	DB = in
	DC = io
	DD = ip
	DE = iq
	DF = 0
	DG = Dg
	DH = ir
	goto bv
bA:
	ag = 0
	ia = Dd
	ib = De
	ic = Df
	id = ag
	ie = ag
	ig = ag
	ih = ag
	ii = ag
	ij = ag
	ik = ag
	il = ag
	im = ag
	in = ag
	io = ag
	ip = ag
	iq = ag
	ir = e
	goto aw
bB:
	Dc = 0
	Dd = Dc
	De = Dc
	Df = jw
	goto bA
a:
	Fn4894(m, H)
	a = m.M
	R3 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn4894(m, R3)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bR
	Fn4894(m, F)
	a = m.M
	R4 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn4894(m, R4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bR
	R5 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn4894(m, R5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bR
	R6 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn4894(m, R6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bR
	R7 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn4894(m, R7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bR
	Fn4894(m, I)
	a = m.M
	Fn4894(m, bR)
	a = m.M
	R8 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn4894(m, R8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bR
	CZ = m.G1
	Fn4944(m, CZ+79623, G, CZ+3579)
	a = m.M
	Fn5254(m, eg, b+296, b+324, b+328)
	a = m.M
	R9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = R9
	Sa = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = Sa
	Sb = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Sb
	nA = m.Env.PyTuple_FromArray(m, b+228, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = nA
	if nA == bR {
		goto ay
	}
	aC = Fn4980(m, ai, nA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aC
	C0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < C0 {
		goto bC
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = C1
	if C1 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bC:
	nB = *(*int32)(unsafe.Add(a, uint32(b)+332))
	C2 = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741823 < C2 {
		goto bD
	}
	C3 = C2 + -1
	*(*int32)(unsafe.Add(a, uint32(nB))) = C3
	if C3 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, nB)
	a = m.M
bD:
	C4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = C4
	if aC == C4 {
		goto ay
	}
	Sc = m.G22
	if aC == Sc {
		goto bE
	}
	Sd = m.G21
	if aC == Sd {
		goto bE
	}
	Se = m.G5
	if aC != Se {
		goto fm
	}
bE:
	Sf = m.G22
	nC = base.B2i32(aC == Sf)
fn:
	C5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < C5 {
		goto bF
	}
	C6 = C5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = C6
	if C6 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bF:
	C7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = C7
	if nC < C7 {
		goto ay
	}
	if nC != 0 {
		goto fo
	}
	Sh = m.Env.PyThreadState_Get(m)
	a = m.M
	Si = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Sj = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Sk = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn4969(m, Sh, Si, Sj, Sk)
	a = m.M
	nD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = nD
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = nD
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = nD
ay:
	Sl = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Sm = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Sn = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn5258(m, eg, Sl, Sm, Sn)
	a = m.M
	ia = j
	ib = k
	ic = l
	id = n
	ie = o
	ig = p
	ih = q
	ii = r
	ij = s
	ik = t
	il = u
	im = v
	in = w
	io = x
	ip = y
	iq = z
	ir = A
	goto aw
bG:
	ak = 0
	j = CS
	k = CT
	l = CU
	n = ak
	o = ak
	p = ak
	q = ak
	r = ak
	s = ak
	t = ak
	u = ak
	v = ak
	w = ak
	x = ak
	y = ak
	z = g
	F = CV
	G = CW
	H = CX
	I = CY
	A = e
	goto a
bH:
	CS = CM
	CT = CN
	CU = 0
	CV = CO
	CW = CP
	CX = CQ
	CY = CR
	goto bG
g:
	CL = 0
	CM = CL
	CN = CL
	CO = cp
	CP = cq
	CQ = cr
	CR = cs
	goto bH
az:
	CK = 0
	cp = q3
	cq = nz
	cr = CK
	cs = CK
	goto g
x:
	CJ = 0
	cp = CJ
	cq = h8
	cr = CJ
	cs = h9
	goto g
bI:
	cp = 0
	cq = CI
	cr = ap
	cs = ei
	goto g
bJ:
	CI = 925
	goto bI
bK:
	Cj = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < Cj {
		goto bL
	}
	Ck = Cj + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = Ck
	if Ck != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bL:
	nr = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = nr
	Cl = m.G1
	RS = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = RS
	RT = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = RT
	RU = *(*int32)(unsafe.Add(a, uint32(nr)+8))
	Cm = RU + 21
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = Cm
	Cn = *(*int32)(unsafe.Add(a, uint32(nr)+16))
	cR = Fn5155(m, b+176, 3, Cm, Cn<<25>>31+int32(uint32(Cn)>>2)&7)
	a = m.M
	if cR == 0 {
		goto bJ
	}
	ns = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Co = *(*int32)(unsafe.Add(a, uint32(ns)))
	if 1073741823 < Co {
		goto bM
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(ns))) = Cp
	if Cp != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ns)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	RV = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	RW = m.G27
	if RV == RW {
		goto fp
	}
	bQ = ap
	h5 = -2147483648
	h6 = b + 232
aA:
	RX = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = RX
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cR
	RY = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = RY
	RZ = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fm
	if fm != 0 {
		goto fq
	}
	cp = cR
	cq = gy
	cr = bQ
	cs = 0
	goto g
c:
	Fn4894(m, aB)
	a = m.M
	Ro = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn4894(m, Ro)
	a = m.M
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cm
	Fn4894(m, aA)
	a = m.M
	Rp = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn4894(m, Rp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cm
	Rq = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn4894(m, Rq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cm
	Rr = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn4894(m, Rr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cm
	Rs = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn4894(m, Rs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cm
	Rt = m.G11
	Ru = *(*int32)(unsafe.Add(a, uint32(Rt)))
	Rv = Fn5256(m, gA, Ru)
	a = m.M
	if Rv == cm {
		Ci = as
		goto fr
	}
	B0 = m.G1
	Fn4944(m, B0+79623, as, B0+3579)
	a = m.M
	Fn5254(m, gA, b+332, b+276, b+296)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+276))
	B1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < B1 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = B1 + 1
fs:
	nl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = nl
	Rw = m.G1
	Rx = *(*int32)(unsafe.Add(a, uint32(Rw)+uint32(_consts[38])))
	bP = Fn4925(m, Rx)
	a = m.M
	if bP == nl {
		h3 = nl
		goto aB
	}
	Ry = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(Ry)+uint32(_consts[39])))
	Rz = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	B3 = *(*int32)(unsafe.Add(a, uint32(Rz)+72))
	if B3 == 0 {
		goto ft
	}
	RA = m.T0[B3].(func(*base.Module, int32, int32) int32)(m, bP, B2)
	a = m.M
	a7 = RA
fu:
	if a7 != 0 {
		goto fv
	}
	h3 = bP
aB:
	h4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fk
	Fn4894(m, fk)
	a = m.M
	RH = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn4894(m, RH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fk
	Fn4894(m, h3)
	a = m.M
	RI = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn4894(m, RI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fk
	Fn5257(m, h4, b+256, b+252, b+248)
	a = m.M
	Fn5254(m, h4, b+268, b+264, b+260)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fk
	Cg = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < Cg {
		goto bN
	}
	Ch = Cg + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = Ch
	if Ch != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bN:
	RJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	RK = *(*int32)(unsafe.Add(a, uint32(b)+252))
	RL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn5258(m, h4, RJ, RK, RL)
	a = m.M
	RM = *(*int32)(unsafe.Add(a, uint32(b)+268))
	RN = *(*int32)(unsafe.Add(a, uint32(b)+264))
	RO = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn4969(m, h4, RM, RN, RO)
	a = m.M
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cQ
	Ci = 935
fr:
	RP = *(*int32)(unsafe.Add(a, uint32(b)+288))
	RQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	RR = *(*int32)(unsafe.Add(a, uint32(b)+280))
	Fn5258(m, gA, RP, RQ, RR)
	a = m.M
	h8 = Ci
	h9 = cm
	goto x
aC:
	aA = nk
	aB = 0
	as = b1
	goto c
bO:
	a6 = 0
	j = BU
	k = BV
	l = a6
	n = a6
	o = a6
	p = a6
	q = a6
	r = a6
	s = a6
	t = a6
	u = a6
	v = i
	w = c
	x = h
	y = f
	z = g
	F = BW
	G = BX
	H = BY
	I = BZ
	A = e
	goto a
bP:
	BT = 0
	BU = BT
	BV = BT
	BW = BP
	BX = BQ
	BY = BR
	BZ = BS
	goto bO
n:
	BP = fg
	BQ = fh
	BR = 0
	BS = fi
	goto bP
bQ:
	BO = 0
	fg = BO
	fh = es
	fi = BO
	goto n
y:
	fg = hZ
	fh = h0
	fi = 0
	goto n
o:
	BN = 0
	BP = BN
	BQ = ff
	BR = kb
	BS = BN
	goto bP
p:
	BM = 0
	BU = BM
	BV = fb
	BW = fc
	BX = fd
	BY = BM
	BZ = fe
	goto bO
aD:
	BL = 0
	fb = ni
	fc = BL
	fd = nj
	fe = BL
	goto p
bR:
	fb = BJ
	fc = cw
	fd = BK
	fe = 0
	goto p
bS:
	BJ = BI
	BK = 943
	goto bR
bT:
	BJ = BH
	BK = 944
	goto bR
bU:
	fa = 0
	j = BA
	k = BB
	l = BC
	n = fa
	o = fa
	p = fa
	q = fa
	r = fa
	s = nh
	t = nh
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = BD
	G = BE
	H = BF
	I = BG
	A = e
	goto a
bV:
	ng = 0
	BA = ng
	BB = ng
	BC = ng
	nh = Bv
	BD = Bw
	BE = Bx
	BF = By
	BG = Bz
	goto bU
aE:
	Bu = 0
	Bv = nd
	Bw = ne
	Bx = nf
	By = Bu
	Bz = Bu
	goto bV
bW:
	hY = 0
	j = Bm
	k = Bn
	l = Bo
	n = hY
	o = hY
	p = hY
	q = hY
	r = Bp
	s = nc
	t = nc
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = Bq
	G = Br
	H = Bs
	I = Bt
	A = e
	goto a
z:
	hX = 0
	Bm = hX
	Bn = hX
	Bo = hX
	Bp = hS
	nc = hT
	Bq = hU
	Br = hV
	Bs = hX
	Bt = hW
	goto bW
h:
	hS = ci
	hT = cj
	hU = 0
	hV = ck
	hW = cl
	goto z
bX:
	hS = Bi
	hT = Bj
	hU = Bk
	hV = Bl
	hW = 0
	goto z
bY:
	nb = 0
	j = A7
	k = A8
	l = nb
	n = nb
	o = nb
	p = A9
	q = Ba
	r = Bb
	s = Bc
	t = Bd
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = Be
	G = Bf
	H = Bg
	I = Bh
	A = e
	goto a
q:
	hR = 0
	A7 = hR
	A8 = hR
	A9 = e3
	Ba = e4
	Bb = e5
	Bc = e6
	Bd = e7
	Be = hR
	Bf = e8
	Bg = e9
	Bh = hR
	goto bY
bZ:
	hQ = 0
	A7 = hQ
	A8 = t4
	A9 = P
	Ba = Q
	Bb = R
	Bc = K
	Bd = L
	Be = hQ
	Bf = vy
	Bg = hQ
	Bh = hQ
	goto bY
b0:
	na = 0
	j = A2
	k = na
	l = na
	n = na
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = A3
	G = A4
	H = A5
	I = A6
	A = e
	goto a
d:
	A2 = 0
	A3 = a2
	A4 = a3
	A5 = a4
	A6 = a5
	goto b0
aF:
	a2 = m7
	a3 = m8
	a4 = 0
	a5 = m9
	goto d
e:
	m7 = bN
	m8 = bO
	m9 = 0
	goto aF
b1:
	bN = 0
	bO = A1
	goto e
aG:
	A0 = 0
	j = A0
	k = A0
	l = aW
	n = cB
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = m3
	G = m4
	H = m5
	I = m6
	A = e
	goto a
b2:
	m3 = AX
	m4 = AY
	m5 = 0
	m6 = AZ
	goto aG
b3:
	AW = 0
	AX = AW
	AY = eI
	AZ = AW
	goto b2
i:
	AV = 0
	m3 = AV
	m4 = cg
	m5 = ch
	m6 = AV
	goto aG
r:
	cg = 981
	ch = e2
	goto i
b4:
	AU = 0
	j = AU
	k = AU
	l = aW
	n = hk
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = AQ
	G = AR
	H = AS
	I = AT
	A = e
	goto a
b5:
	AP = 0
	AQ = AP
	AR = lX
	AS = hl
	AT = AP
	goto b4
s:
	Fn4894(m, e1)
	a = m.M
	Fn4894(m, e0)
	a = m.M
	m7 = ae
	m8 = 998
	m9 = hp
	goto aF
b6:
	e0 = mc
	e1 = hs
	goto s
b7:
	Fn4894(m, AM)
	a = m.M
	a2 = ae
	a3 = AN
	a4 = cc
	a5 = AO
	goto d
b8:
	AM = yj
	AN = AL
	AO = 0
	goto b7
A:
	AK = 0
	A2 = cI
	A3 = AK
	A4 = 1007
	A5 = hP
	A6 = AK
	goto b0
b9:
	hO = 0
	j = cI
	k = hO
	l = hO
	n = cK
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = hO
	G = 1008
	H = AJ
	I = hO
	A = e
	goto a
ca:
	AI = 0
	j = cI
	k = AI
	l = AI
	n = hD
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = AE
	G = AF
	H = AG
	I = AH
	A = e
	goto a
cb:
	AD = 0
	AE = AD
	AF = my
	AG = hE
	AH = AD
	goto ca
cc:
	AC = 0
	j = bK
	k = a0
	l = bL
	n = bM
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = AC
	G = zG
	H = AB
	I = AC
	A = e
	goto a
cd:
	AA = 0
	j = bK
	k = a0
	l = bL
	n = bM
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = AA
	G = 1022
	H = Az
	I = AA
	A = cO
	goto a
e2:
	m1 = 0
	m2 = 888
	if 1073741823 < f9 {
		f4 = m1
		f5 = m2
		goto u
	}
	Ay = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = Ay
	if Ay != 0 {
		f4 = m1
		f5 = m2
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	f4 = m1
	f5 = m2
	goto u
e3:
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(iS)+8))
	oe = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < oe {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(iT))) = oe + 1
fw:
	of = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < of {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(iU))) = of + 1
fx:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = iU
	iW = 2
	iX = b + 176
	og = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < og {
		ga = iX
		gb = iW
		goto ai
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = oh
	if oh != 0 {
		ga = iX
		gb = iW
		goto ai
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
	ga = iX
	gb = iW
	goto ai
e4:
	FX = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[34])))
	FY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	on = *(*int32)(unsafe.Add(a, uint32(FY)+72))
	if on == 0 {
		goto fy
	}
	FZ = m.T0[on].(func(*base.Module, int32, int32) int32)(m, l0, om)
	a = m.M
	bT = FZ
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bT
	by = 889
	if bT == 0 {
		dx = d0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bT
	oo = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < oo {
		op = bT
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = oo + 1
	F1 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	op = F1
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = op
	F2 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[40])))
	if bU == 0 {
		dx = d0
		goto j
	}
	oq = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < oq {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = oq + 1
fB:
	F3 = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[41])))
	am = m.Env.PyObject_VectorcallMethod(m, F4, b+176, int32(-2147483647), bU)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if gd == 0 {
		goto aH
	}
	or = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < or {
		goto aH
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = os
	if os != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	ot = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ot {
		goto ce
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ou
	if ou != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ce:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	ov = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < ov {
		goto cf
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = ow
	if ow != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
cf:
	ox = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ox
	if am == ox {
		dx = d0
		goto j
	}
	F5 = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(am)+4))
	oz = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[42])))
	bV = m.Env.X_PyType_Lookup(m, oy, oz)
	a = m.M
	if bV == 0 {
		goto fC
	}
	F6 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	oA = *(*int32)(unsafe.Add(a, uint32(F6)+136))
	if oA != 0 {
		goto fD
	}
	oB = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < oB {
		U = bV
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = oB + 1
	U = bV
cg:
	F7 = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(am)+4))
	oE = *(*int32)(unsafe.Add(a, uint32(F7)+uint32(_consts[43])))
	bW = m.Env.X_PyType_Lookup(m, oD, oE)
	a = m.M
	if bW == 0 {
		goto fE
	}
	oF = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+136))
	if oG != 0 {
		goto fF
	}
	oH = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < oH {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = oH + 1
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bW
	i0 = bW
	oI = oF
fH:
	F9 = m.G27
	if oI == F9 {
		goto fI
	}
	bz = 0
	gf = b + 180
	gg = -2147483648
aI:
	oN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = oN
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bz
	Ga = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Gb = Fn4931(m, Ga, gf, gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Gb
	if bz == oN {
		goto aJ
	}
	oO = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < oO {
		goto aJ
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = oP
	if oP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aJ:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	oQ = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < oQ {
		goto ch
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = oR
	if oR != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
ch:
	oS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if oT == oS {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = oT
	oU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < oU {
		goto ci
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = oV
	if oV != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ci:
	af = b + 180
	bA = b + 176 | 4
	d2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Gc = *(*int32)(unsafe.Add(a, uint32(d2)+92))
	i6 = Gc
fJ:
	bX = *(*int32)(unsafe.Add(a, uint32(i6)))
	if bX == 0 {
		goto fK
	}
	Gd = m.G5
	if bX != Gd {
		goto fL
	}
fK:
	oW = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	if oW != 0 {
		i6 = oW
		goto fJ
	}
	i7 = 0
	d3 = i7
	bB = i7
	bC = i7
fM:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+328))
	oZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = oZ
	Gf = m.G5
	if bD == Gf {
		goto fN
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < o0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = o0 + 1
	goto bl
fy:
	F0 = m.Env.PyObject_GetAttr(m, l0, om)
	a = m.M
	bT = F0
	goto fz
t:
	m0 = 0
	Aw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < Aw {
		dx = m0
		goto j
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = Ax
	if Ax != 0 {
		dx = m0
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	dx = m0
	goto j
fC:
	Rm = m.G4
	Rn = *(*int32)(unsafe.Add(a, uint32(Rm)))
	m.Env.PyErr_SetObject(m, Rn, oz)
	a = m.M
	goto t
fD:
	oC = m.T0[oA].(func(*base.Module, int32, int32, int32) int32)(m, bV, am, oy)
	a = m.M
	if oC == 0 {
		goto t
	}
	U = oC
	goto cg
aK:
	Au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < Au {
		goto t
	}
	Av = Au + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = Av
	if Av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto t
fE:
	Rk = m.G4
	Rl = *(*int32)(unsafe.Add(a, uint32(Rk)))
	m.Env.PyErr_SetObject(m, Rl, oE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	goto aK
fF:
	ge = m.T0[oG].(func(*base.Module, int32, int32, int32) int32)(m, bW, am, oD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ge
	if ge == 0 {
		goto aK
	}
	F8 = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	i0 = ge
	oI = F8
	goto fH
fI:
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(i0)+12))
	oJ = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < oJ {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = oJ + 1
fO:
	oK = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < oK {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(i1))) = oK + 1
fP:
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = i1
	i3 = 1
	i4 = b + 176
	oL = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < oL {
		bz = d1
		gf = i4
		gg = i3
		goto aI
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = oM
	if oM != 0 {
		bz = d1
		gf = i4
		gg = i3
		goto aI
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
	bz = d1
	gf = i4
	gg = i3
	goto aI
fL:
	oX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < oX {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = oX + 1
fQ:
	i8 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	oY = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < oY {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = oY + 1
fR:
	Ge = m.Env.PyException_GetTraceback(m, bX)
	a = m.M
	d3 = bX
	bB = i8
	bC = Ge
	goto fM
fN:
	Gg = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[44])))
	Gh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o2 = *(*int32)(unsafe.Add(a, uint32(Gh)+72))
	if o2 == 0 {
		goto fS
	}
	Gi = m.T0[o2].(func(*base.Module, int32, int32) int32)(m, l1, o1)
	a = m.M
	aI = Gi
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aI
	o3 = 893
	if aI != 0 {
		goto fU
	}
	i9 = 0
	aE = i9
	aF = i9
	aG = i9
	aH = o3
	goto b
fS:
	Gj = m.Env.PyObject_GetAttr(m, l1, o1)
	a = m.M
	aI = Gj
	goto fT
fU:
	o4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < o4 {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = o4 + 1
fV:
	o5 = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Gk
	Gl = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aI
	Gm = m.Env.PyObject_VectorcallMethod(m, Gl, b+176, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Gm
	o6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < o6 {
		goto cj
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = o7
	if o7 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cj:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+332))
	o8 = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < o8 {
		goto ck
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = o9
	if o9 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
ck:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = C
	e = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if e == C {
		d = b
		cT = C
		cU = T
		cV = O
		fF = by
		cW = C
		cX = C
		cY = C
		cZ = C
		c0 = C
		c1 = C
		c2 = C
		c3 = C
		c4 = C
		c5 = C
		c6 = C
		c7 = C
		c8 = C
		c9 = C
		da = C
		db = C
		dc = C
		dd = C
		fG = o3
		bS = C
		goto m
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d4
	Gn = m.G5
	if e == Gn {
		goto cl
	}
	Go = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[47])))
	jb = Fn4925(m, Gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = jb
	pa = 894
	if jb == 0 {
		ct = d4
		cu = pa
		goto f
	}
	pb = m.Env.PyObject_IsInstance(m, e, jb)
	a = m.M
	if pb == -1 {
		ct = d4
		cu = pa
		goto f
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+328))
	pc = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < pc {
		goto cm
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = pd
	if pd != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	if pb != 0 {
		goto cl
	}
	pe = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Gq = m.G9
	Gr = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[48])))
	if pe == Gq {
		goto fW
	}
	Gs = m.G33
	if pe != Gs {
		goto fX
	}
fW:
	Gt = Fn4930(m, e, pf)
	a = m.M
	gh = Gt
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = gh
	pg = 895
	if gh == 0 {
		D0 = pg
		goto bq
	}
	ph = 0
	Gv = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[49])))
	pi = Fn5158(m, gh, Gw)
	a = m.M
	if pi < ph {
		ct = ph
		cu = pg
		goto f
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b)+328))
	pj = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < pj {
		goto cn
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = pk
	if pk != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
cn:
	pl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = pl
	if pi != 0 {
		goto fZ
	}
	an = e
f0:
	GG = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[50])))
	d5 = Fn4925(m, GH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d5
	if d5 == 0 {
		DZ = pl
		goto br
	}
	GI = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	GJ = m.G27
	if GI == GJ {
		goto f1
	}
	d7 = 0
	gi = -2147483647
	gj = af
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d7
	GK = *(*int32)(unsafe.Add(a, uint32(b)+332))
	GL = Fn4931(m, GK, gj, gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = GL
	Fn4894(m, d7)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(b)+332))
	pA = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < pA {
		goto co
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = pB
	if pB != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
co:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jk
	au = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if au == jk {
		DZ = jk
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	GM = m.G22
	if au == GM {
		goto cp
	}
	GN = m.G21
	if au == GN {
		goto cp
	}
	GO = m.G5
	if au != GO {
		goto f2
	}
cp:
	GP = m.G22
	DM = base.B2i32(au == GP)
	goto bs
cl:
	GQ = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[51])))
	pE = Fn4925(m, GR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = pE
	gk = 903
	if pE == 0 {
		ct = d4
		cu = gk
		goto f
	}
	GS = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[52])))
	GT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pG = *(*int32)(unsafe.Add(a, uint32(GT)+72))
	if pG == 0 {
		goto f3
	}
	GU = m.T0[pG].(func(*base.Module, int32, int32) int32)(m, l1, pF)
	a = m.M
	bY = GU
f4:
	if bY == 0 {
		ct = d4
		cu = gk
		goto f
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)+332))
	GW = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	GX = m.G27
	if GW == GX {
		goto f5
	}
	aK = 0
	gl = -2147483647
	gm = af
aM:
	GY = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = GY
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aK
	GZ = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = d9
	if d9 == 0 {
		goto f6
	}
	pL = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < pL {
		pM = d9
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = pL + 1
	G2 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	pM = G2
f7:
	G3 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	G6 = m.Env.PyObject_Vectorcall(m, G3, gm, gl, pM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = G6
	Fn4894(m, aK)
	a = m.M
	pN = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < pN {
		goto cq
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = pO
	if pO != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cq:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+324))
	pP = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < pP {
		goto cr
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = pQ
	if pQ != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
cr:
	pR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = pR
	jr = *(*int32)(unsafe.Add(a, uint32(b)+332))
	pS = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < pS {
		goto cs
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = pT
	if pT != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
cs:
	pU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = pU
	ah = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ah == pU {
		ct = pR
		cu = gk
		goto f
	}
	pV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = pV
	G7 = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(G7)+uint32(_consts[54])))
	G8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pX = *(*int32)(unsafe.Add(a, uint32(G8)+72))
	if pX == pV {
		goto f8
	}
	Ha = m.T0[pX].(func(*base.Module, int32, int32) int32)(m, l0, pW)
	a = m.M
	bZ = Ha
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bZ
	ea = 905
	if bZ != 0 {
		goto ga
	}
	aE = ah
	aF = 0
	aG = e
	aH = ea
	goto b
fX:
	Gu = m.Env.PyObject_GetItem(m, e, pf)
	a = m.M
	gh = Gu
	goto fY
fZ:
	Gx = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[34])))
	Gy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pn = *(*int32)(unsafe.Add(a, uint32(Gy)+72))
	if pn == 0 {
		goto gb
	}
	Gz = m.T0[pn].(func(*base.Module, int32, int32) int32)(m, l0, pm)
	a = m.M
	aJ = Gz
gc:
	po = 896
	if aJ == 0 {
		D0 = po
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aJ
	pp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < pp {
		pq = aJ
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = pp + 1
	GB = *(*int32)(unsafe.Add(a, uint32(b)+332))
	pq = GB
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = pq
	je = 0
	GC = m.G1
	GD = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[55])))
	GE = m.Env.PyObject_VectorcallMethod(m, GD, b+176, int32(-2147483646), je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = GE
	GF = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn4894(m, GF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = je
	pr = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < pr {
		goto ct
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ps
	if ps != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ct:
	pt = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if pt == 0 {
		ct = je
		cu = po
		goto f
	}
	pu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < pu {
		goto cu
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = pv
	if pv != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	an = pt
	goto f0
gb:
	GA = m.Env.PyObject_GetAttr(m, l0, pm)
	a = m.M
	aJ = GA
	goto gc
f1:
	jf = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	pw = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < pw {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = pw + 1
ge:
	px = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < px {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(jf))) = px + 1
gf:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jf
	jh = 2
	ji = b + 176
	py = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < py {
		d7 = d6
		gi = jh
		gj = ji
		goto aL
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = pz
	if pz != 0 {
		d7 = d6
		gi = jh
		gj = ji
		goto aL
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
	d7 = d6
	gi = jh
	gj = ji
	goto aL
f2:
	pC = 0
	pD = m.Env.PyObject_IsTrue(m, au)
	a = m.M
	if pC <= pD {
		DM = pD
		goto bs
	}
	aE = pC
	aF = au
	aG = an
	aH = 898
	goto b
f3:
	GV = m.Env.PyObject_GetAttr(m, l1, pF)
	a = m.M
	bY = GV
	goto f4
f5:
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(jl)+12))
	pH = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < pH {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = pH + 1
gg:
	pI = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < pI {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(jm))) = pI + 1
gh:
	jn = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jm
	jo = 2
	jp = b + 176
	pJ = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < pJ {
		aK = d8
		gl = jo
		gm = jp
		goto aM
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = pK
	if pK != 0 {
		aK = d8
		gl = jo
		gm = jp
		goto aM
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
	aK = d8
	gl = jo
	gm = jp
	goto aM
f6:
	Ar = 0
	if aK == Ar {
		goto aN
	}
	As = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < As {
		goto aN
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = At
	if At != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aN:
	W = 0
	d = b
	cT = W
	cU = T
	cV = O
	fF = by
	cW = W
	cX = W
	cY = W
	cZ = W
	c0 = W
	c1 = W
	c2 = W
	c3 = W
	c4 = W
	c5 = W
	c6 = W
	c7 = W
	c8 = W
	c9 = W
	da = W
	db = W
	dc = Ar
	dd = e
	fG = gk
	bS = bY
	goto m
f8:
	Hb = m.Env.PyObject_GetAttr(m, l0, pW)
	a = m.M
	bZ = Hb
	goto f9
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bZ
	pY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < pY {
		pZ = bZ
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = pY + 1
	Hc = *(*int32)(unsafe.Add(a, uint32(b)+332))
	pZ = Hc
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = pZ
	gn = 0
	Hd = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[56])))
	Hf = m.Env.PyObject_VectorcallMethod(m, He, b+176, int32(-2147483646), gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Hf
	Hg = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn4894(m, Hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gn
	js = *(*int32)(unsafe.Add(a, uint32(b)+324))
	p0 = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < p0 {
		goto cv
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = p1
	if p1 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
cv:
	p2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = p2
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if p3 == p2 {
		it = gn
		goto w
	}
	Hh = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[42])))
	Y = Fn5264(m, p3, Hi)
	a = m.M
	if Y == 0 {
		it = gn
		goto w
	}
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eb
	Hj = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Hl = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[43])))
	bE = Fn5264(m, Hk, Hl)
	a = m.M
	if bE == eb {
		goto cw
	}
	Hm = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	Hn = m.G27
	if Hm == Hn {
		goto gj
	}
	ec = bE
	p8 = -2147483648
	p9 = af
gk:
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = qa
	Ho = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Ho
	Hp = Fn4931(m, ec, p9, p8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Hp
	Hq = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn4894(m, Hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = qa
	qb = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < qb {
		goto cx
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = qc
	if qc != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
cx:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if gp == 0 {
		goto cw
	}
	qd = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < qd {
		goto cy
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = qe
	if qe != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	jv = *(*int32)(unsafe.Add(a, uint32(b)+328))
	qf = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < qf {
		goto cz
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = qg
	if qg != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
cz:
	qh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = qh
	ed = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5255(m, ed, b+320, b+316, b+312)
	a = m.M
	Hr = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[57])))
	Hs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qj = *(*int32)(unsafe.Add(a, uint32(Hs)+72))
	if qj == qh {
		goto gl
	}
	Ht = m.T0[qj].(func(*base.Module, int32, int32) int32)(m, l0, qi)
	a = m.M
	aL = Ht
gm:
	if aL != 0 {
		goto gn
	}
	hN = 0
aO:
	Am = 0
	Dd = hN
	De = Am
	Df = Am
	goto bA
cw:
	Ap = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Ap {
		it = eb
		goto w
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Aq
	if Aq != 0 {
		it = eb
		goto w
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	aE = ah
	aF = eb
	aG = e
	aH = ea
	goto b
gj:
	jt = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	p4 = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < p4 {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(jt))) = p4 + 1
gp:
	p5 = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < p5 {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = p5 + 1
gq:
	p6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < p6 {
		goto cA
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = p7
	if p7 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cA:
	ec = ju
	p8 = 1
	p9 = b + 176
	goto gk
gl:
	Hu = m.Env.PyObject_GetAttr(m, l0, qi)
	a = m.M
	aL = Hu
	goto gm
gr:
	An = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < An {
		goto cB
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = Ao
	if Ao != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
cB:
	mZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mZ
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = mZ
	f3 = hM
	de = bK
	df = a0
	dg = bL
	dh = ab
	di = P
	dj = Q
	dk = R
	dl = K
	dm = L
	dn = D
	do = i
	dp = c
	dq = h
	dr = f
	ds = g
	dt = ah
	du = mZ
	dv = cP
	dw = bM
	goto ak
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aL
	qk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < qk {
		ql = aL
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = qk + 1
	Hv = *(*int32)(unsafe.Add(a, uint32(b)+324))
	ql = Hv
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ql
	jw = 0
	Hw = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[56])))
	Hy = m.Env.PyObject_VectorcallMethod(m, Hx, b+176, int32(-2147483646), jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Hy
	Hz = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn4894(m, Hz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = jw
	qm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < qm {
		goto cC
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = qn
	if qn != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cC:
	qo = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if qo == 0 {
		goto bB
	}
	HA = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[42])))
	ai = Fn5264(m, qo, HB)
	a = m.M
	if ai == 0 {
		goto bB
	}
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ee
	HC = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(b)+328))
	HE = *(*int32)(unsafe.Add(a, uint32(HC)+uint32(_consts[43])))
	ef = Fn5264(m, HD, HE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ef
	if ef == ee {
		goto cD
	}
	HF = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	HG = m.G27
	if HF == HG {
		goto gt
	}
	gq = -2147483648
	gr = af
aP:
	qt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = qt
	HH = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = HH
	HI = *(*int32)(unsafe.Add(a, uint32(b)+332))
	gs = Fn4931(m, HI, gr, gq)
	a = m.M
	HJ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn4894(m, HJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = qt
	jC = *(*int32)(unsafe.Add(a, uint32(b)+332))
	qu = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < qu {
		goto cE
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = qv
	if qv != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
cE:
	qw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = qw
	if gs == qw {
		goto cD
	}
	qx = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < qx {
		goto cF
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = qy
	if qy != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
cF:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+328))
	qz = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < qz {
		goto cG
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = qA
	if qA != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
cG:
	qB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = qB
	eg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5255(m, eg, b+308, b+304, b+300)
	a = m.M
	HK = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[58])))
	HL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qD = *(*int32)(unsafe.Add(a, uint32(HL)+72))
	if qD == qB {
		goto gu
	}
	HM = m.T0[qD].(func(*base.Module, int32, int32) int32)(m, l0, qC)
	a = m.M
	ao = HM
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ao
	if ao != 0 {
		goto gw
	}
	qE = 0
	qS = qE
	qT = qE
gx:
	V = 0
	j = V
	k = V
	l = V
	n = V
	o = V
	p = V
	q = V
	r = V
	s = V
	t = V
	u = V
	v = V
	w = V
	x = V
	y = V
	z = V
	F = qS
	G = 906
	H = V
	I = qT
	A = e
	goto a
cD:
	Ak = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Ak {
		hN = ee
		goto aO
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Al
	if Al != 0 {
		hN = ee
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	hN = ee
	goto aO
gt:
	jx = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	qp = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < qp {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(jx))) = qp + 1
gy:
	qq = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < qq {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(jy))) = qq + 1
gz:
	jz = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jy
	jA = 1
	jB = b + 176
	qr = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < qr {
		gq = jA
		gr = jB
		goto aP
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = qs
	if qs != 0 {
		gq = jA
		gr = jB
		goto aP
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
	gq = jA
	gr = jB
	goto aP
gu:
	HN = m.Env.PyObject_GetAttr(m, l0, qC)
	a = m.M
	ao = HN
	goto gv
gA:
	qU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = qU
	HW = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[59])))
	HX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qW = *(*int32)(unsafe.Add(a, uint32(HX)+72))
	if qW == qU {
		goto gB
	}
	HY = m.T0[qW].(func(*base.Module, int32, int32) int32)(m, l1, qV)
	a = m.M
	aM = HY
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aM
	qX = 908
	if aM != 0 {
		goto gD
	}
	h8 = qX
	h9 = 0
	goto x
gw:
	qF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qF {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = qF + 1
gE:
	HO = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[60])))
	HP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qH = *(*int32)(unsafe.Add(a, uint32(HP)+72))
	if qH == 0 {
		goto gF
	}
	HQ = m.T0[qH].(func(*base.Module, int32, int32) int32)(m, l1, qG)
	a = m.M
	gt = HQ
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gt
	if gt == 0 {
		jG = ao
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gt
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ao
	HS = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[61])))
	if b0 == 0 {
		jG = ao
		goto cH
	}
	qI = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < qI {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = qI + 1
gH:
	HT = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[62])))
	HV = m.Env.PyObject_VectorcallMethod(m, HU, b+176, int32(-2147483647), b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = HV
	qJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qJ {
		goto cI
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = qK
	if qK != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cI:
	jE = *(*int32)(unsafe.Add(a, uint32(b)+324))
	qL = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < qL {
		goto cJ
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = qM
	if qM != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	qN = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < qN {
		goto cK
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = qO
	if qO != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
cK:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+332))
	qP = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < qP {
		goto cL
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = qQ
	if qQ != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
cL:
	qR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = qR
	g = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if g != 0 {
		goto gA
	}
	jG = qR
cH:
	qS = jG
	qT = 0
	goto gx
gF:
	HR = m.Env.PyObject_GetAttr(m, l1, qG)
	a = m.M
	gt = HR
	goto gG
gB:
	HZ = m.Env.PyObject_GetAttr(m, l1, qV)
	a = m.M
	aM = HZ
	goto gC
gD:
	H0 = m.G22
	if aM == H0 {
		goto cM
	}
	H1 = m.G21
	if aM == H1 {
		goto cM
	}
	H2 = m.G5
	if aM != H2 {
		goto gI
	}
cM:
	H3 = m.G22
	gv = aM
	q0 = base.B2i32(aM != H3)
gJ:
	q1 = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < q1 {
		goto cN
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = q2
	if q2 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
cN:
	q3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = q3
	if q0&base.B2i32(l1 != T) != 0 {
		goto gK
	}
	jH = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = jH
	q4 = 909
	if jH == 0 {
		nz = q4
		goto az
	}
	H5 = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[63])))
	q5 = Fn5167(m, l1, H6, jH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = q5
	if q5 == 0 {
		nz = q4
		goto az
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+328))
	q6 = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < q6 {
		goto cO
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = q7
	if q7 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
cO:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = jJ
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jJ
	H7 = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[64])))
	H9 = m.G5
	jK = Fn5167(m, l1, H8, H9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jK
	if jK != 0 {
		sl = b + 332
		h = jK
		f = q8
		goto cP
	}
	Z = 0
	j = Z
	k = Z
	l = Z
	n = Z
	o = Z
	p = Z
	q = Z
	r = Z
	s = Z
	t = Z
	u = Z
	v = Z
	w = Z
	x = Z
	y = q8
	z = g
	F = Z
	G = 910
	H = Z
	I = jJ
	A = e
	goto a
gI:
	qY = 0
	qZ = m.Env.PyObject_IsTrue(m, aM)
	a = m.M
	if !(qY <= qZ) {
		gu = 0
		CM = gu
		CN = qY
		CO = gu
		CP = qX
		CQ = gu
		CR = gu
		goto bH
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	gv = H4
	q0 = base.B2i32(qZ == 0)
	goto gJ
cP:
	sm = 0
	*(*int32)(unsafe.Add(a, uint32(sl))) = sm
	Je = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[65])))
	Jf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	so = *(*int32)(unsafe.Add(a, uint32(Jf)+72))
	if so == sm {
		goto gL
	}
	Jg = m.T0[so].(func(*base.Module, int32, int32) int32)(m, l1, sn)
	a = m.M
	c = Jg
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	if c != 0 {
		goto gN
	}
	aa = 0
	j = aa
	k = aa
	l = aa
	n = aa
	o = aa
	p = aa
	q = aa
	r = aa
	s = aa
	t = aa
	u = aa
	v = aa
	w = aa
	x = h
	y = f
	z = g
	F = aa
	G = 937
	H = aa
	I = aa
	A = e
	goto a
gK:
	Ia = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[44])))
	Ib = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ra = *(*int32)(unsafe.Add(a, uint32(Ib)+72))
	if ra == 0 {
		goto gO
	}
	Ic = m.T0[ra].(func(*base.Module, int32, int32) int32)(m, l1, q9)
	a = m.M
	gw = Ic
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gw
	rb = 912
	if gw == 0 {
		nz = rb
		goto az
	}
	rc = 0
	Ie = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[63])))
	rd = m.Env.PySequence_Contains(m, gw, If)
	a = m.M
	if rc <= rd {
		goto gQ
	}
	eh = 0
	CS = eh
	CT = eh
	CU = rc
	CV = eh
	CW = rb
	CX = eh
	CY = eh
	goto bG
gO:
	Id = m.Env.PyObject_GetAttr(m, l1, q9)
	a = m.M
	gw = Id
	goto gP
gQ:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+332))
	re = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < re {
		goto cQ
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(jL))) = rf
	if rf != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, jL)
	a = m.M
cQ:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gx
	if rd != 0 {
		goto gR
	}
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ei
	gy = 923
	Ig = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[38])))
	ap = Fn4925(m, Ih)
	a = m.M
	if ap == ei {
		h8 = gy
		h9 = ei
		goto x
	}
	Ii = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[60])))
	Ij = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rh = *(*int32)(unsafe.Add(a, uint32(Ij)+72))
	if rh == 0 {
		goto gS
	}
	Ik = m.T0[rh].(func(*base.Module, int32, int32) int32)(m, l1, rg)
	a = m.M
	jM = Ik
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = jM
	if jM != 0 {
		goto gU
	}
	CI = 924
	goto bI
gR:
	gA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5255(m, gA, b+288, b+284, b+280)
	a = m.M
	Iu = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[66])))
	rm = Fn4925(m, Iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rm
	b1 = 928
	if rm == 0 {
		rp = b1
		goto gV
	}
	Iw = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[58])))
	Ix = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ro = *(*int32)(unsafe.Add(a, uint32(Ix)+72))
	if ro == 0 {
		goto gW
	}
	Iy = m.T0[ro].(func(*base.Module, int32, int32) int32)(m, l0, rn)
	a = m.M
	av = Iy
gX:
	if av != 0 {
		goto gY
	}
	rp = 930
gV:
	aA = 0
	aB = gx
	as = rp
	goto c
gS:
	Il = m.Env.PyObject_GetAttr(m, l1, rg)
	a = m.M
	jM = Il
	goto gT
gU:
	Im = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[60])))
	In = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rj = *(*int32)(unsafe.Add(a, uint32(In)+72))
	if rj == 0 {
		goto gZ
	}
	Io = m.T0[rj].(func(*base.Module, int32, int32) int32)(m, l1, ri)
	a = m.M
	bF = Io
g0:
	if bF == 0 {
		goto bJ
	}
	Iq = m.G1
	gz = m.Env.PyObject_Repr(m, bF)
	a = m.M
	if gz != 0 {
		goto g1
	}
	rk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rk
	cp = bF
	cq = 925
	cr = ap
	cs = rk
	goto g
gZ:
	Ip = m.Env.PyObject_GetAttr(m, l1, ri)
	a = m.M
	bF = Ip
	goto g0
g1:
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[67])))
	Is = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	It = m.G26
	if Is == It {
		*(*int32)(unsafe.Add(a, uint32(b)+296)) = gz
		goto bK
	}
	rl = Fn5267(m, gz, Ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rl
	if rl != 0 {
		goto bK
	}
	cp = bF
	cq = 925
	cr = ap
	cs = ei
	goto g
gY:
	IA = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[57])))
	IB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(IB)+72))
	if rr == 0 {
		goto g2
	}
	IC = m.T0[rr].(func(*base.Module, int32, int32) int32)(m, l0, rq)
	a = m.M
	jN = IC
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = jN
	if jN != 0 {
		goto g4
	}
	aA = av
	aB = gx
	as = 931
	goto c
gW:
	Iz = m.Env.PyObject_GetAttr(m, l0, rn)
	a = m.M
	av = Iz
	goto gX
g2:
	ID = m.Env.PyObject_GetAttr(m, l0, rq)
	a = m.M
	jN = ID
	goto g3
g4:
	IE = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[68])))
	aN = Fn4925(m, IF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aN
	if aN == 0 {
		aA = av
		aB = gx
		as = 932
		goto c
	}
	IG = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	IH = m.G27
	if IG == IH {
		goto g5
	}
	ej = aN
	jP = 0
	rw = -2147483647
	rx = af
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jP
	II = Fn4931(m, ej, rx, rw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = II
	Fn4894(m, jP)
	a = m.M
	ry = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < ry {
		goto cR
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = rz
	if rz != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
cR:
	rA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rA
	IJ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if IJ != 0 {
		goto g7
	}
	aA = av
	aB = rA
	as = 932
	goto c
g5:
	gB = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	jO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	rs = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < rs {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(jO))) = rs + 1
g8:
	rt = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < rt {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = rt + 1
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gB
	ru = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ru {
		goto cS
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = rv
	if rv != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cS:
	ej = gB
	jP = jO
	rw = 2
	rx = b + 176
	goto g6
g7:
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	IK = *(*int32)(unsafe.Add(a, uint32(jQ)+4))
	IL = m.G27
	if IK == IL {
		goto ha
	}
	cv = 0
	gC = -2147483647
	gD = bA
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cv
	IM = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = IM
	IN = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = IN
	IO = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bG
	if bG == 0 {
		aA = av
		aB = cv
		as = b1
		goto c
	}
	rF = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < rF {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = rF + 1
hb:
	IP = *(*int32)(unsafe.Add(a, uint32(b)+296))
	IQ = m.Env.PyObject_Vectorcall(m, IP, gD, gC, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = IQ
	Fn4894(m, cv)
	a = m.M
	rG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < rG {
		goto cT
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rH
	if rH != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cT:
	jV = *(*int32)(unsafe.Add(a, uint32(b)+324))
	rI = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < rI {
		goto cU
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = rJ
	if rJ != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	jW = *(*int32)(unsafe.Add(a, uint32(b)+328))
	rK = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < rK {
		goto cV
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = rL
	if rL != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	rM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < rM {
		goto cW
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = rN
	if rN != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cW:
	rO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rO
	jX = *(*int32)(unsafe.Add(a, uint32(b)+296))
	rP = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < rP {
		goto cX
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = rQ
	if rQ != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
cX:
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jY
	aO = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if aO == jY {
		aA = rO
		aB = jY
		as = b1
		goto c
	}
	rR = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	IR = m.G29
	if rR == IR {
		goto hc
	}
	IS = m.G28
	if rR != IS {
		goto hd
	}
	rS = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if rS != 2 {
		el = rS
		goto cY
	}
	rT = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(rT)))
	rU = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < rU {
		rV = rT
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(jZ))) = rU + 1
	IT = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	rV = IT
he:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jZ
	gE = *(*int32)(unsafe.Add(a, uint32(rV)+4))
	rW = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < rW {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(gE))) = rW + 1
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gE
	en = gE
cZ:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	r2 = *(*int32)(unsafe.Add(a, uint32(j2)))
	if r2 <= 1073741823 {
		goto hg
	}
	ep = b + 332
	eq = en
B:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(ep))) = er
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = er
	Ja = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = er
	Jb = *(*int32)(unsafe.Add(a, uint32(b)+288))
	Fn4894(m, Jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = er
	Jc = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn4894(m, Jc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = er
	Jd = *(*int32)(unsafe.Add(a, uint32(b)+280))
	Fn4894(m, Jd)
	a = m.M
	sl = b + 280
	h = eq
	f = Ja
	goto cP
ha:
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(jQ)+12))
	rB = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < rB {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = rB + 1
hh:
	rC = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < rC {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(jR))) = rC + 1
hi:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jR
	jT = 2
	jU = b + 176
	rD = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < rD {
		cv = ek
		gC = jT
		gD = jU
		goto aQ
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = rE
	if rE != 0 {
		cv = ek
		gC = jT
		gD = jU
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
	cv = ek
	gC = jT
	gD = jU
	goto aQ
c0:
	m.Env.X_Py_Dealloc(m, sk)
	a = m.M
	ep = si
	eq = sj
	goto B
hg:
	sg = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = sg
	sh = b + 332
	if sg != 0 {
		ep = sh
		eq = en
		goto B
	}
	si = sh
	sj = en
	sk = j2
	goto c0
hj:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	r5 = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < r5 {
		goto c1
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(j3))) = r6
	if r6 != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, j3)
	a = m.M
c1:
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = j4
	r7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	I1 = *(*int32)(unsafe.Add(a, uint32(r7)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(I1)+112))
	j6 = m.T0[j5].(func(*base.Module, int32) int32)(m, r7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = j6
	if j6 == j4 {
		r8 = j4
		goto hk
	}
	I2 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	eo = m.T0[j5].(func(*base.Module, int32) int32)(m, I2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eo
	if eo != 0 {
		goto hl
	}
	r8 = 1
hk:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	r9 = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < r9 {
		goto c2
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = sa
	if sa != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
c2:
	j8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = j8
	I3 = Fn5162(m)
	a = m.M
	if I3 != 0 {
		nk = j8
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = r8
	sb = m.G1
	if j6 != 0 {
		goto hm
	}
	sc = 27185
hn:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = sb + sc
	I4 = m.G17
	I5 = *(*int32)(unsafe.Add(a, uint32(I4)))
	I6 = m.Env.PyErr_Format(m, I5, sb+52540, b+160)
	a = m.M
	aA = j8
	aB = 0
	as = b1
	goto c
c3:
	r4 = 0
	aA = r4
	aB = r4
	as = b1
	goto c
hd:
	r3 = m.Env.PyObject_GetIter(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r3
	if r3 != 0 {
		goto hj
	}
	goto c3
ho:
	j1 = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = j1
	r0 = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < r0 {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(j1))) = r0 + 1
hp:
	em = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = em
	r1 = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < r1 {
		en = em
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = r1 + 1
	en = em
	goto cZ
cY:
	if el < 3 {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	IU = m.G1
	IV = m.G17
	IW = *(*int32)(unsafe.Add(a, uint32(IV)))
	IX = m.Env.PyErr_Format(m, IW, IU+122329, b+128)
	a = m.M
	goto c3
hc:
	rX = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if rX == 2 {
		goto ho
	}
	el = rX
	goto cY
hq:
	j0 = 0
	if el < j0 {
		nk = j0
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = el
	rY = m.G1
	if el == 1 {
		goto hr
	}
	rZ = 27185
hs:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = rY + rZ
	IY = m.G17
	IZ = *(*int32)(unsafe.Add(a, uint32(IY)))
	I0 = m.Env.PyErr_Format(m, IZ, rY+52540, b+144)
	a = m.M
	nk = j0
	goto aC
hr:
	rZ = 122704
	goto hs
hl:
	j9 = 0
	I7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	I8 = m.T0[j5].(func(*base.Module, int32) int32)(m, I7)
	a = m.M
	I9 = Fn5165(m, I8, 2)
	a = m.M
	if I9 < j9 {
		aA = j9
		aB = j9
		as = b1
		goto c
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b)+328))
	sd = *(*int32)(unsafe.Add(a, uint32(ka)))
	if sd <= 1073741823 {
		goto ht
	}
	ep = b + 328
	eq = eo
	goto B
hm:
	sc = 122704
	goto hn
ht:
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = se
	sf = b + 328
	if se == 0 {
		si = sf
		sj = eo
		sk = ka
		goto c0
	}
	ep = sf
	eq = eo
	goto B
gL:
	Jh = m.Env.PyObject_GetAttr(m, l1, sn)
	a = m.M
	c = Jh
	goto gM
gN:
	sp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = sp
	Ji = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[70])))
	Jj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sr = *(*int32)(unsafe.Add(a, uint32(Jj)+72))
	if sr == sp {
		goto hu
	}
	Jk = m.T0[sr].(func(*base.Module, int32, int32) int32)(m, c, sq)
	a = m.M
	i = Jk
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = i
	if i != 0 {
		goto hw
	}
	ad = 0
	j = ad
	k = ad
	l = ad
	n = ad
	o = ad
	p = ad
	q = ad
	r = ad
	s = ad
	t = ad
	u = ad
	v = ad
	w = c
	x = h
	y = f
	z = g
	F = ad
	G = 938
	H = ad
	I = ad
	A = e
	goto a
hu:
	Jl = m.Env.PyObject_GetAttr(m, c, sq)
	a = m.M
	i = Jl
	goto hv
hw:
	ss = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ss
	Jm = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[71])))
	Jn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	su = *(*int32)(unsafe.Add(a, uint32(Jn)+72))
	if su == ss {
		goto hx
	}
	Jo = m.T0[su].(func(*base.Module, int32, int32) int32)(m, c, st)
	a = m.M
	aP = Jo
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aP
	es = 939
	if aP == 0 {
		goto bQ
	}
	Jq = m.G22
	if aP == Jq {
		goto c4
	}
	Jr = m.G21
	if aP == Jr {
		goto c4
	}
	Js = m.G5
	if aP != Js {
		goto hz
	}
c4:
	Jt = m.G22
	gF = aP
	sx = base.B2i32(aP != Jt)
hA:
	sy = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < sy {
		goto c5
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = sz
	if sz != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
c5:
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kb
	if sx == kb {
		goto c6
	}
	Jv = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[72])))
	Jw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sB = *(*int32)(unsafe.Add(a, uint32(Jw)+72))
	if sB == 0 {
		goto hB
	}
	Jx = m.T0[sB].(func(*base.Module, int32, int32) int32)(m, c, sA)
	a = m.M
	aQ = Jx
hC:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aQ
	if aQ == 0 {
		ff = es
		goto o
	}
	Jz = m.G22
	if aQ == Jz {
		goto c7
	}
	JA = m.G21
	if aQ == JA {
		goto c7
	}
	JB = m.G5
	if aQ != JB {
		goto hD
	}
c7:
	JC = m.G22
	gG = aQ
	sE = base.B2i32(aQ != JC)
hE:
	sF = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < sF {
		goto c8
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = sG
	if sG != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
c8:
	sH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = sH
	if sE == sH {
		goto c6
	}
	JE = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[73])))
	JF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(JF)+72))
	if sJ == 0 {
		goto hF
	}
	JG = m.T0[sJ].(func(*base.Module, int32, int32) int32)(m, c, sI)
	a = m.M
	aR = JG
hG:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aR
	if aR == 0 {
		goto bQ
	}
	JI = m.G22
	if aR == JI {
		goto c9
	}
	JJ = m.G21
	if aR == JJ {
		goto c9
	}
	JK = m.G5
	if aR != JK {
		goto hH
	}
c9:
	JL = m.G22
	gH = aR
	sM = base.B2i32(aR != JL)
hI:
	sN = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < sN {
		goto da
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = sO
	if sO != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
da:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	if sM != 0 {
		goto db
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	JN = m.G1
	JO = *(*int32)(unsafe.Add(a, uint32(JN)+uint32(_consts[74])))
	sP = Fn4925(m, JO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = sP
	if sP != 0 {
		goto hJ
	}
	ff = 940
	goto o
hx:
	Jp = m.Env.PyObject_GetAttr(m, c, st)
	a = m.M
	aP = Jp
	goto hy
hz:
	sv = 0
	sw = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	if sw < sv {
		hZ = sv
		h0 = es
		goto y
	}
	Ju = *(*int32)(unsafe.Add(a, uint32(b)+296))
	gF = Ju
	sx = base.B2i32(sw == 0)
	goto hA
db:
	KA = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[75])))
	KB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tN = *(*int32)(unsafe.Add(a, uint32(KB)+72))
	if tN == 0 {
		goto hK
	}
	KC = m.T0[tN].(func(*base.Module, int32, int32) int32)(m, c, tM)
	a = m.M
	b5 = KC
hL:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = b5
	tO = 949
	if b5 == 0 {
		ff = tO
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = b5
	tP = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < tP {
		tQ = b5
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = tP + 1
	KE = *(*int32)(unsafe.Add(a, uint32(b)+332))
	tQ = KE
hM:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = tQ
	KF = m.G1
	KG = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[76])))
	KH = m.Env.PyObject_VectorcallMethod(m, KG, b+176, int32(-2147483647), gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = KH
	KI = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn4894(m, KI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gP
	kv = *(*int32)(unsafe.Add(a, uint32(b)+324))
	tR = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < tR {
		goto dc
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = tS
	if tS != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
dc:
	tT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = tT
	D = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if D == tT {
		ni = gP
		nj = tO
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	KJ = m.G5
	gQ = *(*int32)(unsafe.Add(a, uint32(KJ)))
	if 1073741823 < gQ {
		goto dd
	}
	KK = m.G5
	*(*int32)(unsafe.Add(a, uint32(KK))) = gQ + 1
	if gQ == 1073741823 {
		goto dd
	}
	KL = m.G5
	*(*int32)(unsafe.Add(a, uint32(KL))) = gQ + 2
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = g
	tU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < tU {
		tV = g
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = tU + 1
	KM = *(*int32)(unsafe.Add(a, uint32(b)+324))
	tV = KM
hN:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = tV
	tW = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = KN
	gR = 0
	KO = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[46])))
	KP = m.Env.PyObject_VectorcallMethod(m, KO, b+176, int32(-2147483646), gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = KP
	KQ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn4894(m, KQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gR
	tX = *(*int32)(unsafe.Add(a, uint32(b)+296))
	KR = m.G5
	tY = 953
	if tX == gR {
		nd = KR
		ne = gR
		nf = tY
		goto aE
	}
	tZ = 0
	KS = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(KS)+uint32(_consts[78])))
	t0 = Fn5158(m, tX, KT)
	a = m.M
	KU = m.G5
	if tZ <= t0 {
		goto hO
	}
	t1 = 0
	Bv = KU
	Bw = t1
	Bx = tY
	By = tZ
	Bz = t1
	goto bV
hB:
	Jy = m.Env.PyObject_GetAttr(m, c, sA)
	a = m.M
	aQ = Jy
	goto hC
hD:
	sC = 0
	sD = m.Env.PyObject_IsTrue(m, aQ)
	a = m.M
	if sD < sC {
		hZ = sC
		h0 = es
		goto y
	}
	JD = *(*int32)(unsafe.Add(a, uint32(b)+296))
	gG = JD
	sE = base.B2i32(sD == 0)
	goto hE
hF:
	JH = m.Env.PyObject_GetAttr(m, c, sI)
	a = m.M
	aR = JH
	goto hG
hH:
	sK = 0
	sL = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if sL < sK {
		ni = sK
		nj = es
		goto aD
	}
	JM = *(*int32)(unsafe.Add(a, uint32(b)+296))
	gH = JM
	sM = base.B2i32(sL == 0)
	goto hI
hJ:
	JP = m.G1
	JQ = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[79])))
	sQ = Fn4925(m, JQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = sQ
	sR = 941
	if sQ == 0 {
		ff = sR
		goto o
	}
	JR = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[71])))
	JS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sT = *(*int32)(unsafe.Add(a, uint32(JS)+72))
	if sT == 0 {
		goto hP
	}
	JT = m.T0[sT].(func(*base.Module, int32, int32) int32)(m, c, sS)
	a = m.M
	aj = JT
hQ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aj
	if aj != 0 {
		goto hR
	}
	ff = 942
	goto o
hP:
	JU = m.Env.PyObject_GetAttr(m, c, sS)
	a = m.M
	aj = JU
	goto hQ
hR:
	sU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < sU {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = sU + 1
hS:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gI
	JV = m.G1
	JW = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aj
	cw = m.Env.PyObject_VectorcallMethod(m, JW, b+176, int32(-2147483647), gI)
	a = m.M
	sV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < sV {
		goto aR
	}
	kc = sV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kc
	if kc != 0 {
		sX = kc
		goto hT
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	sW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < sW {
		goto aR
	}
	sX = sW
hT:
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = sY
	if sY != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	if cw == 0 {
		sZ = 0
		fb = gI
		fc = sZ
		fd = 942
		fe = sZ
		goto p
	}
	JX = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[72])))
	JY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s1 = *(*int32)(unsafe.Add(a, uint32(JY)+72))
	if s1 == 0 {
		goto hU
	}
	JZ = m.T0[s1].(func(*base.Module, int32, int32) int32)(m, c, s0)
	a = m.M
	aq = JZ
hV:
	if aq == 0 {
		BI = gI
		goto bS
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < s2 {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = s2 + 1
hW:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gJ
	J1 = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aq
	cx = m.Env.PyObject_VectorcallMethod(m, J2, b+176, int32(-2147483647), gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cx
	s3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < s3 {
		goto aS
	}
	kd = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kd
	if kd != 0 {
		s5 = kd
		goto hX
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	s4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < s4 {
		goto aS
	}
	s5 = s4
hX:
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = s6
	if s6 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aS:
	if cx == 0 {
		BI = gJ
		goto bS
	}
	J3 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(J3)+uint32(_consts[73])))
	J4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s8 = *(*int32)(unsafe.Add(a, uint32(J4)+72))
	if s8 == 0 {
		goto hY
	}
	J5 = m.T0[s8].(func(*base.Module, int32, int32) int32)(m, c, s7)
	a = m.M
	ar = J5
hZ:
	if ar == 0 {
		BH = gJ
		goto bT
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < s9 {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = s9 + 1
h0:
	ke = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ke
	J7 = m.G1
	J8 = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	et = m.Env.PyObject_VectorcallMethod(m, J8, b+176, int32(-2147483647), ke)
	a = m.M
	ta = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ta {
		goto aT
	}
	kf = ta + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kf
	if kf != 0 {
		tc = kf
		goto h1
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	tb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < tb {
		goto aT
	}
	tc = tb
h1:
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = td
	if td != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aT:
	if et == 0 {
		BH = ke
		goto bT
	}
	kg = *(*int32)(unsafe.Add(a, uint32(b)+324))
	J9 = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	Ka = m.G27
	if J9 == Ka {
		goto h2
	}
	ev = 0
	gK = -2147483645
	gL = bA
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cw
	Kb = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Kc = Fn4931(m, Kb, gL, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Kc
	Fn4894(m, ev)
	a = m.M
	ti = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ti {
		goto de
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = tj
	if tj != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
de:
	tk = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < tk {
		goto df
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = tl
	if tl != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	tm = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < tm {
		goto dg
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = tn
	if tn != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
dg:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+324))
	to = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < to {
		goto dh
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = tp
	if tp != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, kl)
	a = m.M
dh:
	km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = km
	Kd = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if Kd == km {
		ni = km
		nj = sR
		goto aD
	}
	tq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < tq {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = tq + 1
h3:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f
	Ke = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[80])))
	b3 = m.Env.PyObject_VectorcallMethod(m, Kf, b+176, int32(-2147483647), b2)
	a = m.M
	Fn4894(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b2
	cy = 946
	if b3 == b2 {
		hZ = b2
		h0 = cy
		goto y
	}
	Kg = m.G5
	if b3 != Kg {
		goto h4
	}
	Kh = m.G1
	Ki = m.G10
	Kj = *(*int32)(unsafe.Add(a, uint32(Ki)))
	m.Env.PyErr_SetString(m, Kj, Kh+61634)
	a = m.M
	Kk = m.G5
	fg = b2
	fh = cy
	fi = Kk
	goto n
hU:
	J0 = m.Env.PyObject_GetAttr(m, c, s0)
	a = m.M
	aq = J0
	goto hV
hY:
	J6 = m.Env.PyObject_GetAttr(m, c, s7)
	a = m.M
	ar = J6
	goto hZ
h2:
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(kg)+12))
	te = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < te {
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = te + 1
h5:
	tf = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < tf {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(kh))) = tf + 1
h6:
	ki = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = kh
	kj = 4
	kk = b + 176
	tg = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < tg {
		ev = eu
		gK = kj
		gL = kk
		goto aU
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = th
	if th != 0 {
		ev = eu
		gK = kj
		gL = kk
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ki)
	a = m.M
	ev = eu
	gK = kj
	gL = kk
	goto aU
h4:
	tr = m.Env.PySet_New(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = tr
	if tr == 0 {
		fg = b2
		fh = cy
		fi = b3
		goto n
	}
	ts = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ts {
		goto di
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = tt
	if tt != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
di:
	tu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < tu {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = tu + 1
h7:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = i
	Kl = m.G1
	Km = *(*int32)(unsafe.Add(a, uint32(Kl)+uint32(_consts[80])))
	b4 = m.Env.PyObject_VectorcallMethod(m, Km, b+176, int32(-2147483647), cz)
	a = m.M
	Fn4894(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cz
	if b4 == cz {
		hZ = cz
		h0 = cy
		goto y
	}
	Kn = m.G5
	if b4 == Kn {
		Ko = m.G1
		Kp = m.G10
		Kq = *(*int32)(unsafe.Add(a, uint32(Kp)))
		m.Env.PyErr_SetString(m, Kq, Ko+61634)
		a = m.M
		Kr = m.G5
		fg = cz
		fh = cy
		fi = Kr
		goto n
	}
	tv = 0
	Ks = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Kt = Fn5277(m, Ks, b4)
	a = m.M
	if !(tv <= Kt) {
		fb = tv
		fc = 0
		fd = cy
		fe = b4
		goto p
	}
	tw = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < tw {
		goto dj
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = tx
	if tx != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
dj:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Ku = *(*int32)(unsafe.Add(a, uint32(kn)+4))
	Kv = m.G27
	if Ku != Kv {
		ew = 0
		gM = -2147483646
		gN = af
		goto aV
	}
	cA = *(*int32)(unsafe.Add(a, uint32(kn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cA
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+8))
	ty = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ty {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ty + 1
h8:
	tz = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < tz {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(ko))) = tz + 1
h9:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ko
	kq = 3
	kr = b + 176
	tA = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < tA {
		ew = cA
		gM = kq
		gN = kr
		goto aV
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(kp))) = tB
	if tB != 0 {
		ew = cA
		gM = kq
		gN = kr
		goto aV
	}
	m.Env.X_Py_Dealloc(m, kp)
	a = m.M
	ew = cA
	gM = kq
	gN = kr
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ew
	Kw = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Kw
	Kx = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Kx
	Ky = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Kz = Fn4931(m, Ky, gN, gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Kz
	Fn4894(m, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	ks = *(*int32)(unsafe.Add(a, uint32(b)+328))
	tC = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < tC {
		goto dk
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = tD
	if tD != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	kt = *(*int32)(unsafe.Add(a, uint32(b)+324))
	tE = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < tE {
		goto dl
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = tF
	if tF != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	ku = *(*int32)(unsafe.Add(a, uint32(b)+332))
	tG = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < tG {
		goto dm
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(ku))) = tH
	if tH != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, ku)
	a = m.M
dm:
	tI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = tI
	gO = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if gO == 0 {
		tJ = 0
		fb = tI
		fc = tJ
		fd = 940
		fe = tJ
		goto p
	}
	tK = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < tK {
		goto dn
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = tL
	if tL != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	goto db
hK:
	KD = m.Env.PyObject_GetAttr(m, c, tM)
	a = m.M
	b5 = KD
	goto hL
hO:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+296))
	t2 = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < t2 {
		goto do
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(kw))) = t3
	if t3 != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
do:
	t4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = t4
	gS = m.G5
	if t0 != 0 {
		goto ia
	}
	kx = 0
	P = kx
	Q = kx
	R = kx
	K = gS
	L = gS
aW:
	li = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = li
	vy = 970
	if li == 0 {
		goto bZ
	}
	M5 = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(M5)+uint32(_consts[81])))
	vz = Fn5167(m, l1, M6, li)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = vz
	if vz == 0 {
		goto bZ
	}
	lj = *(*int32)(unsafe.Add(a, uint32(b)+332))
	vA = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < vA {
		goto dp
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = vB
	if vB != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = g7
	vC = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < vC {
		vD = g7
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(g7))) = vC + 1
	M7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	vD = M7
ib:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = vD
	vE = m.G1
	M8 = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = M8
	M9 = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[46])))
	vF = 0
	Na = m.Env.PyObject_VectorcallMethod(m, M9, b+176, int32(-2147483646), vF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Na
	Nb = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn4894(m, Nb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = vF
	lk = *(*int32)(unsafe.Add(a, uint32(b)+324))
	vG = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < vG {
		goto dq
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = vH
	if vH != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, lk)
	a = m.M
dq:
	ll = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ll
	ab = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if ab == ll {
		e3 = P
		e4 = Q
		e5 = R
		e6 = K
		e7 = L
		e8 = vy
		e9 = ll
		goto q
	}
	vI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = vI
	Nc = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[83])))
	Nd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	vK = *(*int32)(unsafe.Add(a, uint32(Nd)+72))
	if vK == vI {
		goto ic
	}
	Ne = m.T0[vK].(func(*base.Module, int32, int32) int32)(m, l1, vJ)
	a = m.M
	aT = Ne
id:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aT
	vL = 972
	if aT == 0 {
		A1 = vL
		goto b1
	}
	Ng = m.G22
	if aT == Ng {
		goto dr
	}
	Nh = m.G21
	if aT == Nh {
		goto dr
	}
	Ni = m.G5
	if aT != Ni {
		goto ie
	}
dr:
	Nj = m.G22
	g8 = aT
	vO = base.B2i32(aT != Nj)
ig:
	vP = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < vP {
		goto ds
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = vQ
	if vQ != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
ds:
	lm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = lm
	if vO != 0 {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l0
	vR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < vR {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = vR + 1
ii:
	vS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Nl = m.G9
	Nm = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[84])))
	if vS == Nl {
		goto ij
	}
	Nn = m.G33
	if vS != Nn {
		goto ik
	}
ij:
	No = Fn4930(m, f, vT)
	a = m.M
	g9 = No
il:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = g9
	aU = 973
	if g9 == 0 {
		A1 = aU
		goto b1
	}
	Nq = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Nq
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g9
	vU = m.G1
	Nr = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Nr
	eF = 0
	Ns = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[85])))
	Nt = m.Env.PyObject_VectorcallMethod(m, Ns, b+176, int32(-2147483644), eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Nt
	Nu = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn4894(m, Nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eF
	ln = *(*int32)(unsafe.Add(a, uint32(b)+328))
	vV = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < vV {
		goto dt
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(ln))) = vW
	if vW != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
dt:
	vX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = vX
	aV = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aV == vX {
		bN = eF
		bO = aU
		goto e
	}
	vY = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	Nv = m.G29
	if vY == Nv {
		goto im
	}
	Nw = m.G28
	if vY != Nw {
		goto in
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if vZ != 2 {
		eG = vZ
		goto du
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	lo = *(*int32)(unsafe.Add(a, uint32(v0)))
	v1 = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < v1 {
		v2 = v0
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(lo))) = v1 + 1
	Nx = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	v2 = Nx
io:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(v2)+4))
	v3 = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < v3 {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(lp))) = v3 + 1
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = lp
dv:
	lt = *(*int32)(unsafe.Add(a, uint32(b)+296))
	v9 = *(*int32)(unsafe.Add(a, uint32(lt)))
	if v9 <= 1073741823 {
		goto iq
	}
	eH = b + 296
C:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(eH))) = ha
	cB = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ha
	aW = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ha
	NO = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(NO)+uint32(_consts[86])))
	NP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	wt = *(*int32)(unsafe.Add(a, uint32(NP)+72))
	if wt == ha {
		goto ir
	}
	NQ = m.T0[wt].(func(*base.Module, int32, int32) int32)(m, l1, ws)
	a = m.M
	aX = NQ
is:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aX
	eI = 974
	if aX == 0 {
		goto b3
	}
	NS = m.G22
	if aX == NS {
		goto dw
	}
	NT = m.G21
	if aX == NT {
		goto dw
	}
	NU = m.G5
	if aX != NU {
		goto it
	}
dw:
	NV = m.G22
	hb = aX
	ww = base.B2i32(aX != NV)
iu:
	wx = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < wx {
		goto dx
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = wy
	if wy != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
dx:
	wz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = wz
	if ww != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aW
	wA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < wA {
		goto iv
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = wA + 1
iv:
	cC = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cC
	if cC == 0 {
		goto b3
	}
	NX = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = NX
	wB = m.G1
	NY = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = NY
	NZ = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	lB = 0
	N0 = m.Env.PyObject_VectorcallMethod(m, NZ, b+176, int32(-2147483645), lB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = N0
	N1 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn4894(m, N1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = lB
	wC = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < wC {
		goto dy
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = wD
	if wD != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
dy:
	wE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = wE
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if eJ == wE {
		cg = eI
		ch = lB
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eJ
	wF = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < wF {
		wG = eJ
		goto iw
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = wF + 1
	N2 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	wG = N2
iw:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = wG
	wH = m.G1
	N3 = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = N3
	lC = 0
	N4 = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[46])))
	N5 = m.Env.PyObject_VectorcallMethod(m, N4, b+176, int32(-2147483646), lC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = N5
	N6 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn4894(m, N6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(b)+328))
	wI = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < wI {
		goto dz
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = wJ
	if wJ != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
dz:
	wK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = wK
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if b9 == wK {
		cg = eI
		ch = lC
		goto i
	}
	N7 = m.G22
	if b9 == N7 {
		goto dA
	}
	N8 = m.G21
	if b9 == N8 {
		goto dA
	}
	N9 = m.G5
	if b9 != N9 {
		goto ix
	}
dA:
	Oa = m.G22
	hc = b9
	wN = base.B2i32(b9 != Oa)
iy:
	wO = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < wO {
		goto dB
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = wP
	if wP != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
dB:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cD
	if wN != 0 {
		goto aX
	}
	wQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = wQ
	Oc = m.G1
	Od = *(*int32)(unsafe.Add(a, uint32(Oc)+uint32(_consts[89])))
	wR = Fn4925(m, Od)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = wR
	wS = 980
	if wR == wQ {
		cg = wS
		ch = cD
		goto i
	}
	wT = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = wT
	if wT == 0 {
		e2 = cD
		goto r
	}
	Oe = m.G1
	Of = *(*int32)(unsafe.Add(a, uint32(Oe)+uint32(_consts[90])))
	bI = Fn4925(m, Of)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bI
	if bI == 0 {
		e2 = cD
		goto r
	}
	Og = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(Og)+uint32(_consts[91])))
	Oh = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	wV = *(*int32)(unsafe.Add(a, uint32(Oh)+72))
	if wV == 0 {
		goto iz
	}
	Oi = m.T0[wV].(func(*base.Module, int32, int32) int32)(m, bI, wU)
	a = m.M
	ay = Oi
iA:
	if ay == 0 {
		e2 = cD
		goto r
	}
	wW = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < wW {
		goto dC
	}
	wX = wW + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = wX
	if wX != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
dC:
	Ok = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(Ok)+uint32(_consts[86])))
	Ol = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	wZ = *(*int32)(unsafe.Add(a, uint32(Ol)+72))
	if wZ == 0 {
		goto iB
	}
	Om = m.T0[wZ].(func(*base.Module, int32, int32) int32)(m, l1, wY)
	a = m.M
	hd = Om
iC:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hd
	if hd != 0 {
		goto iD
	}
	m3 = ay
	m4 = 981
	m5 = cD
	m6 = 0
	goto aG
ia:
	ky = 0
	KV = m.G5
	if h == KV {
		P = ky
		Q = ky
		R = ky
		K = gS
		L = gS
		goto aW
	}
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gT
	KW = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[92])))
	t5 = Fn4925(m, KX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = t5
	KY = m.G5
	kz = 954
	if t5 == gT {
		nd = KY
		ne = gT
		nf = kz
		goto aE
	}
	KZ = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[93])))
	K0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t7 = *(*int32)(unsafe.Add(a, uint32(K0)+72))
	if t7 == 0 {
		goto iE
	}
	K1 = m.T0[t7].(func(*base.Module, int32, int32) int32)(m, h, t6)
	a = m.M
	kA = K1
iF:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = kA
	K3 = m.G5
	if kA == 0 {
		nd = K3
		ne = gT
		nf = kz
		goto aE
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)+332))
	K4 = *(*int32)(unsafe.Add(a, uint32(kB)+4))
	K5 = m.G27
	if K4 != K5 {
		gU = -2147483647
		gV = af
		goto aY
	}
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(kB)+8))
	t8 = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < t8 {
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(kC))) = t8 + 1
iG:
	t9 = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < t9 {
		goto iH
	}
	*(*int32)(unsafe.Add(a, uint32(kD))) = t9 + 1
iH:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = kD
	kF = 2
	kG = b + 176
	ua = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < ua {
		gU = kF
		gV = kG
		goto aY
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = ub
	if ub != 0 {
		gU = kF
		gV = kG
		goto aY
	}
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
	gU = kF
	gV = kG
aY:
	K6 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = K6
	K7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = K7
	K8 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	K9 = Fn4931(m, K8, gV, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = K9
	La = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn4894(m, La)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	kH = *(*int32)(unsafe.Add(a, uint32(b)+328))
	uc = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < uc {
		goto dD
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(kH))) = ud
	if ud != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, kH)
	a = m.M
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	kI = *(*int32)(unsafe.Add(a, uint32(b)+332))
	ue = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < ue {
		goto dE
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = uf
	if uf != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, kI)
	a = m.M
dE:
	ug = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ug
	ex = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Lb = m.G5
	if ex != 0 {
		goto iI
	}
	ey = 0
	BA = ey
	BB = ey
	BC = ug
	nh = Lb
	BD = ey
	BE = kz
	BF = ey
	BG = ey
	goto bU
iE:
	K2 = m.Env.PyObject_GetAttr(m, h, t6)
	a = m.M
	kA = K2
	goto iF
iI:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gW
	Lc = m.G9
	if ex == Lc {
		goto iJ
	}
	uh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = uh
	Ld = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[94])))
	ez = Fn4925(m, Le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ez
	Lf = m.G5
	kJ = 956
	if ez == uh {
		ci = ex
		cj = Lf
		ck = kJ
		cl = gW
		goto h
	}
	Lg = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	Lh = m.G27
	if Lg != Lh {
		gX = -2147483647
		gY = af
		goto aZ
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	ui = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < ui {
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(kK))) = ui + 1
iK:
	uj = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < uj {
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(kL))) = uj + 1
iL:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = kL
	kN = 2
	kO = b + 176
	uk = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < uk {
		gX = kN
		gY = kO
		goto aZ
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = ul
	if ul != 0 {
		gX = kN
		gY = kO
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
	gX = kN
	gY = kO
aZ:
	Li = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Li
	Lj = m.G1
	Lk = *(*int32)(unsafe.Add(a, uint32(Lj)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Lk
	Ll = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Lm = Fn4931(m, Ll, gY, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Lm
	Ln = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn4894(m, Ln)
	a = m.M
	um = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = um
	kP = *(*int32)(unsafe.Add(a, uint32(b)+328))
	un = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < un {
		goto dF
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = uo
	if uo != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
dF:
	up = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = up
	uq = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Lo = m.G5
	if uq == up {
		Bi = ex
		Bj = Lo
		Bk = um
		Bl = kJ
		goto bX
	}
	gZ = 0
	Fn4979(m, uq, gZ, gZ, gZ)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ur = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < ur {
		goto dG
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(kQ))) = us
	if us != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	Lp = m.G5
	ci = ex
	cj = Lp
	ck = kJ
	cl = gZ
	goto h
iJ:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l0
	ut = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ut {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ut + 1
iM:
	Lq = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(Lq)+uint32(_consts[93])))
	Lr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uv = *(*int32)(unsafe.Add(a, uint32(Lr)+72))
	if uv == 0 {
		goto iN
	}
	Ls = m.T0[uv].(func(*base.Module, int32, int32) int32)(m, h, uu)
	a = m.M
	g0 = Ls
iO:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = g0
	Lu = m.G5
	Lv = m.G9
	if g0 != 0 {
		goto iP
	}
	ci = Lv
	cj = Lu
	ck = 962
	cl = gW
	goto h
iN:
	Lt = m.Env.PyObject_GetAttr(m, h, uu)
	a = m.M
	g0 = Lt
	goto iO
iP:
	Lw = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Lw
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g0
	Lx = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Lx
	Ly = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(Ly)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eA
	if eA == 0 {
		goto iQ
	}
	uw = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < uw {
		ux = eA
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = uw + 1
	Lz = *(*int32)(unsafe.Add(a, uint32(b)+324))
	ux = Lz
iR:
	LA = m.G1
	LB = *(*int32)(unsafe.Add(a, uint32(LA)+uint32(_consts[97])))
	LC = m.Env.PyObject_VectorcallMethod(m, LB, b+176, int32(-2147483646), ux)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = LC
	LD = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn4894(m, LD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	kR = *(*int32)(unsafe.Add(a, uint32(b)+332))
	uy = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < uy {
		goto dH
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = uz
	if uz != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, kR)
	a = m.M
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	kS = *(*int32)(unsafe.Add(a, uint32(b)+324))
	uA = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < uA {
		goto dI
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = uB
	if uB != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aS != 0 {
		goto iS
	}
iQ:
	LE = m.G5
	LF = m.G9
	ci = LF
	cj = LE
	ck = 961
	cl = gW
	goto h
iS:
	uC = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	LG = m.G29
	if uC == LG {
		goto iT
	}
	LH = m.G28
	if uC != LH {
		goto iU
	}
	uD = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if uD != 2 {
		eB = uD
		goto dJ
	}
	uE = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	kT = *(*int32)(unsafe.Add(a, uint32(uE)))
	uF = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < uF {
		uG = uE
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(kT))) = uF + 1
	LI = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	uG = LI
iV:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(uG)+4))
	uH = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < uH {
		goto iW
	}
	*(*int32)(unsafe.Add(a, uint32(kU))) = uH + 1
iW:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = kU
dK:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+296))
	uO = *(*int32)(unsafe.Add(a, uint32(kY)))
	if uO <= 1073741823 {
		goto iX
	}
	eD = b + 296
D:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(eD))) = g2
	aw = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = g2
	Mk = m.G26
	Ml = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if aw == Mk {
		bH = Ml
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = l0
	u8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < u8 {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u8 + 1
iY:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l0
	k6 = 0
	Mm = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[98])))
	Mo = m.Env.PyObject_VectorcallMethod(m, Mn, b+176, int32(-2147483646), k6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Mo
	Mp = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn4894(m, Mp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = k6
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	va = m.G5
	Mq = m.G9
	if u9 != 0 {
		goto iZ
	}
	b6 = 0
	j = b6
	k = b6
	l = b6
	n = b6
	o = b6
	p = ax
	q = aw
	r = Mq
	s = va
	t = va
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = k6
	G = 966
	H = b6
	I = b6
	A = e
	goto a
dM:
	m.Env.X_Py_Dealloc(m, u7)
	a = m.M
	eD = u6
	goto D
iX:
	u4 = uO + -1
	*(*int32)(unsafe.Add(a, uint32(kY))) = u4
	u5 = b + 296
	if u4 != 0 {
		eD = u5
		goto D
	}
	u6 = u5
	u7 = kY
	goto dM
iU:
	uP = m.Env.PyObject_GetIter(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = uP
	LW = m.G5
	LX = m.G9
	g1 = 961
	if uP != 0 {
		goto i0
	}
	uQ = 0
	hS = LX
	hT = LW
	hU = uQ
	hV = g1
	hW = uQ
	goto z
i1:
	kW = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = kW
	uM = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < uM {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(kW))) = uM + 1
i2:
	kX = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = kX
	uN = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < uN {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(kX))) = uN + 1
	goto dK
dJ:
	if eB < 3 {
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	LJ = m.G1
	LK = m.G17
	LL = *(*int32)(unsafe.Add(a, uint32(LK)))
	LM = m.Env.PyErr_Format(m, LL, LJ+122329, b+80)
	a = m.M
	LN = m.G5
	LO = m.G9
	ci = LO
	cj = LN
	ck = 961
	cl = 0
	goto h
iT:
	uI = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if uI == 2 {
		goto i1
	}
	eB = uI
	goto dJ
i3:
	kV = 0
	LP = m.G5
	LQ = m.G9
	uJ = 961
	if eB < kV {
		ci = LQ
		cj = LP
		ck = uJ
		cl = kV
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eB
	uK = m.G1
	if eB == 1 {
		goto i4
	}
	uL = 27185
i5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = uK + uL
	LR = m.G17
	LS = *(*int32)(unsafe.Add(a, uint32(LR)))
	LT = m.Env.PyErr_Format(m, LS, uK+52540, b+96)
	a = m.M
	LU = m.G5
	LV = m.G9
	ci = LV
	cj = LU
	ck = uJ
	cl = kV
	goto h
i4:
	uL = 122704
	goto i5
i0:
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	uR = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < uR {
		goto dN
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(kZ))) = uS
	if uS != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, kZ)
	a = m.M
dN:
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k0
	uT = *(*int32)(unsafe.Add(a, uint32(b)+328))
	LY = *(*int32)(unsafe.Add(a, uint32(uT)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(LY)+112))
	k2 = m.T0[k1].(func(*base.Module, int32) int32)(m, uT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = k2
	if k2 == k0 {
		uV = k0
		goto i6
	}
	LZ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	uU = m.T0[k1].(func(*base.Module, int32) int32)(m, LZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = uU
	if uU != 0 {
		goto i7
	}
	uV = 1
i6:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	uW = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < uW {
		goto dO
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = uX
	if uX != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
dO:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k4
	L0 = m.G5
	L7 = m.G9
	L9 = Fn5162(m)
	a = m.M
	if L9 != 0 {
		Bi = L7
		Bj = L0
		Bk = k4
		Bl = g1
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = uV
	uY = m.G1
	if k2 != 0 {
		goto i8
	}
	uZ = 27185
i9:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = uY + uZ
	Ma = m.G17
	Mb = *(*int32)(unsafe.Add(a, uint32(Ma)))
	Mc = m.Env.PyErr_Format(m, Mb, uY+52540, b+112)
	a = m.M
	Md = m.G5
	Me = m.G9
	hS = Me
	hT = Md
	hU = k4
	hV = g1
	hW = 0
	goto z
i7:
	u0 = 0
	Mf = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Mg = m.T0[k1].(func(*base.Module, int32) int32)(m, Mf)
	a = m.M
	Mh = Fn5165(m, Mg, 2)
	a = m.M
	Mi = m.G5
	Mj = m.G9
	if u0 <= Mh {
		goto ja
	}
	eC = 0
	Bm = eC
	Bn = eC
	Bo = u0
	Bp = Mj
	nc = Mi
	Bq = eC
	Br = g1
	Bs = eC
	Bt = eC
	goto bW
i8:
	uZ = 122704
	goto i9
ja:
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	u1 = *(*int32)(unsafe.Add(a, uint32(k5)))
	if !(u1 <= 1073741823) {
		eD = b + 328
		goto D
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(k5))) = u2
	u3 = b + 328
	if u2 == 0 {
		u6 = u3
		u7 = k5
		goto dM
	}
	eD = u3
	goto D
dL:
	vd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = vd
	Mu = m.G1
	Mv = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[99])))
	eE = Fn4925(m, Mv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eE
	Mw = m.G5
	Mx = m.G9
	g3 = 967
	if eE == vd {
		e3 = ax
		e4 = aw
		e5 = Mx
		e6 = bH
		e7 = Mw
		e8 = g3
		e9 = g2
		goto q
	}
	My = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[100])))
	Mz = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	vf = *(*int32)(unsafe.Add(a, uint32(Mz)+72))
	if vf == 0 {
		goto jb
	}
	MA = m.T0[vf].(func(*base.Module, int32, int32) int32)(m, eE, ve)
	a = m.M
	k7 = MA
jc:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k7
	MC = m.G5
	MD = m.G9
	if k7 == 0 {
		e3 = ax
		e4 = aw
		e5 = MD
		e6 = bH
		e7 = MC
		e8 = g3
		e9 = g2
		goto q
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	vg = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < vg {
		goto dP
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(k8))) = vh
	if vh != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ME = *(*int32)(unsafe.Add(a, uint32(k9)+4))
	MF = m.G27
	if ME != MF {
		g4 = -2147483647
		g5 = af
		goto a0
	}
	la = *(*int32)(unsafe.Add(a, uint32(k9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(k9)+8))
	vi = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < vi {
		goto jd
	}
	*(*int32)(unsafe.Add(a, uint32(la))) = vi + 1
jd:
	vj = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < vj {
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(lb))) = vj + 1
je:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lb
	ld = 2
	le = b + 176
	vk = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < vk {
		g4 = ld
		g5 = le
		goto a0
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(lc))) = vl
	if vl != 0 {
		g4 = ld
		g5 = le
		goto a0
	}
	m.Env.X_Py_Dealloc(m, lc)
	a = m.M
	g4 = ld
	g5 = le
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ax
	MG = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = MG
	MH = *(*int32)(unsafe.Add(a, uint32(b)+328))
	MI = Fn4931(m, MH, g5, g4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = MI
	MJ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn4894(m, MJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	lf = *(*int32)(unsafe.Add(a, uint32(b)+328))
	vm = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < vm {
		goto dQ
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(lf))) = vn
	if vn != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, lf)
	a = m.M
dQ:
	lg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lg
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	MK = m.G5
	ML = m.G9
	if b7 == lg {
		e3 = ax
		e4 = aw
		e5 = ML
		e6 = bH
		e7 = MK
		e8 = g3
		e9 = lg
		goto q
	}
	MM = m.G22
	if b7 == MM {
		goto dR
	}
	MN = m.G21
	if b7 == MN {
		goto dR
	}
	MO = m.G5
	if b7 != MO {
		goto jf
	}
dR:
	MP = m.G22
	g6 = b7
	vq = base.B2i32(b7 != MP)
jg:
	vr = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < vr {
		goto dS
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = vs
	if vs != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
dS:
	vt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = vt
	MT = m.G5
	MU = m.G9
	if vq == vt {
		P = ax
		Q = aw
		R = MU
		K = bH
		L = MT
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l0
	vu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < vu {
		goto jh
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = vu + 1
jh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l0
	lh = 0
	MV = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(MV)+uint32(_consts[98])))
	MX = m.Env.PyObject_VectorcallMethod(m, MW, b+176, int32(-2147483646), lh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = MX
	MY = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn4894(m, MY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lh
	vv = *(*int32)(unsafe.Add(a, uint32(b)+296))
	MZ = m.G5
	M0 = m.G9
	if vv != 0 {
		goto ji
	}
	b8 = 0
	j = b8
	k = b8
	l = b8
	n = b8
	o = b8
	p = ax
	q = aw
	r = M0
	s = bH
	t = MZ
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = lh
	G = 968
	H = b8
	I = b8
	A = e
	goto a
iZ:
	Mr = m.G5
	vb = *(*int32)(unsafe.Add(a, uint32(Mr)))
	if 1073741823 < vb {
		goto dT
	}
	Ms = m.G5
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(Ms))) = vc
	if vc != 0 {
		goto dT
	}
	Mt = m.G5
	m.Env.X_Py_Dealloc(m, Mt)
	a = m.M
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	bH = u9
	goto dL
jb:
	MB = m.Env.PyObject_GetAttr(m, eE, ve)
	a = m.M
	k7 = MB
	goto jc
jf:
	vo = 0
	vp = m.Env.PyObject_IsTrue(m, b7)
	a = m.M
	MQ = m.G5
	MR = m.G9
	if vp < vo {
		e3 = ax
		e4 = aw
		e5 = MR
		e6 = bH
		e7 = MQ
		e8 = g3
		e9 = vo
		goto q
	}
	MS = *(*int32)(unsafe.Add(a, uint32(b)+296))
	g6 = MS
	vq = base.B2i32(vp == 0)
	goto jg
ji:
	M1 = m.G5
	vw = *(*int32)(unsafe.Add(a, uint32(M1)))
	if 1073741823 < vw {
		goto dU
	}
	M2 = m.G5
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(M2))) = vx
	if vx != 0 {
		goto dU
	}
	M3 = m.G5
	m.Env.X_Py_Dealloc(m, M3)
	a = m.M
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	M4 = m.G9
	P = ax
	Q = aw
	R = M4
	K = bH
	L = vv
	goto aW
ic:
	Nf = m.Env.PyObject_GetAttr(m, l1, vJ)
	a = m.M
	aT = Nf
	goto id
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l0
	zD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < zD {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = zD + 1
jj:
	QF = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(QF)+uint32(_consts[101])))
	QG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zF = *(*int32)(unsafe.Add(a, uint32(QG)+72))
	if zF == 0 {
		goto jk
	}
	QH = m.T0[zF].(func(*base.Module, int32, int32) int32)(m, c, zE)
	a = m.M
	a1 = QH
jl:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = a1
	zG = 1021
	if a1 != 0 {
		goto jm
	}
	mK = 0
	j = bK
	k = a0
	l = bL
	n = bM
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = mK
	G = zG
	H = mK
	I = mK
	A = e
	goto a
jn:
	O9 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(O9)+uint32(_consts[102])))
	Pa = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	x5 = *(*int32)(unsafe.Add(a, uint32(Pa)+72))
	if x5 == 0 {
		goto jo
	}
	Pb = m.T0[x5].(func(*base.Module, int32, int32) int32)(m, bJ, x4)
	a = m.M
	l8 = Pb
jp:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l8
	if l8 != 0 {
		goto jq
	}
	a2 = bJ
	a3 = x2
	a4 = lm
	a5 = 0
	goto d
a1:
	x3 = 0
	a2 = x3
	a3 = l6
	a4 = l7
	a5 = x3
	goto d
ie:
	vM = 0
	vN = m.Env.PyObject_IsTrue(m, aT)
	a = m.M
	if vN < vM {
		l6 = vL
		l7 = vM
		goto a1
	}
	Nk = *(*int32)(unsafe.Add(a, uint32(b)+296))
	g8 = Nk
	vO = base.B2i32(vN == 0)
	goto ig
ih:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	x2 = 997
	O7 = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(O7)+uint32(_consts[103])))
	bJ = Fn4925(m, O8)
	a = m.M
	if bJ != 0 {
		goto jn
	}
	l6 = x2
	l7 = lm
	goto a1
ik:
	Np = m.Env.PyObject_GetItem(m, f, vT)
	a = m.M
	g9 = Np
	goto il
dW:
	m.Env.X_Py_Dealloc(m, wr)
	a = m.M
	eH = wq
	goto C
iq:
	wo = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = wo
	wp = b + 296
	if wo != 0 {
		eH = wp
		goto C
	}
	wq = wp
	wr = lt
	goto dW
in:
	wa = m.Env.PyObject_GetIter(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = wa
	if wa == 0 {
		bN = eF
		bO = aU
		goto e
	}
	lu = *(*int32)(unsafe.Add(a, uint32(b)+296))
	wb = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < wb {
		goto dX
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = wc
	if wc != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
dX:
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = lv
	wd = *(*int32)(unsafe.Add(a, uint32(b)+332))
	NF = *(*int32)(unsafe.Add(a, uint32(wd)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(NF)+112))
	lx = m.T0[lw].(func(*base.Module, int32) int32)(m, wd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lx
	if lx == lv {
		wf = lv
		goto jr
	}
	NG = *(*int32)(unsafe.Add(a, uint32(b)+332))
	we = m.T0[lw].(func(*base.Module, int32) int32)(m, NG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = we
	if we != 0 {
		goto js
	}
	wf = 1
jr:
	ly = *(*int32)(unsafe.Add(a, uint32(b)+332))
	wg = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < wg {
		goto dY
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = wh
	if wh != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, ly)
	a = m.M
dY:
	lz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = lz
	NH = Fn5162(m)
	a = m.M
	if NH != 0 {
		bN = lz
		bO = aU
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wf
	wi = m.G1
	if lx != 0 {
		goto jt
	}
	wj = 27185
ju:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wi + wj
	NI = m.G17
	NJ = *(*int32)(unsafe.Add(a, uint32(NI)))
	NK = m.Env.PyErr_Format(m, NJ, wi+52540, b+64)
	a = m.M
	bN = lz
	bO = aU
	goto e
jv:
	lr = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lr
	v7 = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < v7 {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(lr))) = v7 + 1
jw:
	ls = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ls
	v8 = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < v8 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ls))) = v8 + 1
	goto dv
du:
	if eG < 3 {
		goto jx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	Ny = m.G1
	Nz = m.G17
	NA = *(*int32)(unsafe.Add(a, uint32(Nz)))
	NB = m.Env.PyErr_Format(m, NA, Ny+122329, b+32)
	a = m.M
	bN = eF
	bO = aU
	goto e
im:
	v4 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if v4 == 2 {
		goto jv
	}
	eG = v4
	goto du
jx:
	lq = 0
	if eG < lq {
		bN = lq
		bO = aU
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eG
	v5 = m.G1
	if eG == 1 {
		goto jy
	}
	v6 = 27185
jz:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v5 + v6
	NC = m.G17
	ND = *(*int32)(unsafe.Add(a, uint32(NC)))
	NE = m.Env.PyErr_Format(m, ND, v5+52540, b+48)
	a = m.M
	bN = lq
	bO = aU
	goto e
jy:
	v6 = 122704
	goto jz
js:
	wk = 0
	NL = *(*int32)(unsafe.Add(a, uint32(b)+332))
	NM = m.T0[lw].(func(*base.Module, int32) int32)(m, NL)
	a = m.M
	NN = Fn5165(m, NM, 2)
	a = m.M
	if NN < wk {
		l6 = aU
		l7 = wk
		goto a1
	}
	lA = *(*int32)(unsafe.Add(a, uint32(b)+332))
	wl = *(*int32)(unsafe.Add(a, uint32(lA)))
	if wl <= 1073741823 {
		goto jA
	}
	eH = b + 332
	goto C
jt:
	wj = 122704
	goto ju
jA:
	wm = wl + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = wm
	wn = b + 332
	if wm == 0 {
		wq = wn
		wr = lA
		goto dW
	}
	eH = wn
	goto C
ir:
	NR = m.Env.PyObject_GetAttr(m, l1, ws)
	a = m.M
	aX = NR
	goto is
it:
	wu = 0
	wv = m.Env.PyObject_IsTrue(m, aX)
	a = m.M
	if wv < wu {
		cg = eI
		ch = wu
		goto i
	}
	NW = *(*int32)(unsafe.Add(a, uint32(b)+296))
	hb = NW
	ww = base.B2i32(wv == 0)
	goto iu
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	OC = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[104])))
	eN = Fn4925(m, OD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eN
	xu = 984
	if eN != 0 {
		goto jB
	}
	hh = 0
	j = hh
	k = wz
	l = aW
	n = cB
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = hh
	G = xu
	H = hh
	I = hh
	A = e
	goto a
ix:
	wL = 0
	wM = m.Env.PyObject_IsTrue(m, b9)
	a = m.M
	if wM < wL {
		cg = eI
		ch = wL
		goto i
	}
	Ob = *(*int32)(unsafe.Add(a, uint32(b)+296))
	hc = Ob
	wN = base.B2i32(wM == 0)
	goto iy
iz:
	Oj = m.Env.PyObject_GetAttr(m, bI, wU)
	a = m.M
	ay = Oj
	goto iA
iB:
	On = m.Env.PyObject_GetAttr(m, l1, wY)
	a = m.M
	hd = On
	goto iC
iD:
	Oo = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	Op = m.G27
	if Oo == Op {
		goto jC
	}
	eK = ay
	lG = 0
	w4 = af
	w5 = -2147483647
jD:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hd
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = lG
	Oq = Fn4931(m, eK, w4, w5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Oq
	Fn4894(m, lG)
	a = m.M
	lH = *(*int32)(unsafe.Add(a, uint32(b)+244))
	w6 = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < w6 {
		goto dZ
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = w7
	if w7 != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, lH)
	a = m.M
dZ:
	w8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = w8
	w9 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < w9 {
		goto d0
	}
	xa = w9 + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = xa
	if xa != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
d0:
	xb = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if xb == 0 {
		e2 = w8
		goto r
	}
	Or = m.G1
	xc = 0
	eL = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Os = *(*int32)(unsafe.Add(a, uint32(Or)+uint32(_consts[88])))
	Ot = m.Env.PyDict_SetItem(m, eL, Os, xb)
	a = m.M
	if Ot < xc {
		e2 = xc
		goto r
	}
	lI = *(*int32)(unsafe.Add(a, uint32(b)+332))
	xd = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < xd {
		goto d1
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = xe
	if xe != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Ou = *(*int32)(unsafe.Add(a, uint32(lJ)+4))
	Ov = m.G27
	if Ou != Ov {
		he = -2147483647
		hf = af
		goto a2
	}
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(lJ)+8))
	xf = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < xf {
		goto jE
	}
	*(*int32)(unsafe.Add(a, uint32(lK))) = xf + 1
jE:
	xg = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < xg {
		goto jF
	}
	*(*int32)(unsafe.Add(a, uint32(lL))) = xg + 1
jF:
	lM = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = lL
	lN = 2
	lO = b + 176
	xh = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < xh {
		he = lN
		hf = lO
		goto a2
	}
	xi = xh + -1
	*(*int32)(unsafe.Add(a, uint32(lM))) = xi
	if xi != 0 {
		he = lN
		hf = lO
		goto a2
	}
	m.Env.X_Py_Dealloc(m, lM)
	a = m.M
	he = lN
	hf = lO
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aW
	Ow = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Ow
	Ox = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(Ox)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eM
	if eM == 0 {
		goto jG
	}
	xj = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < xj {
		xk = eM
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = xj + 1
	Oy = *(*int32)(unsafe.Add(a, uint32(b)+332))
	xk = Oy
jH:
	Oz = *(*int32)(unsafe.Add(a, uint32(b)+324))
	OA = m.Env.PyObject_Vectorcall(m, Oz, hf, he, xk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = OA
	OB = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn4894(m, OB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	xl = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < xl {
		goto d2
	}
	xm = xl + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = xm
	if xm != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	lP = *(*int32)(unsafe.Add(a, uint32(b)+332))
	xn = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < xn {
		goto d3
	}
	xo = xn + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = xo
	if xo != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	xp = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < xp {
		goto d4
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(lQ))) = xq
	if xq != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, lQ)
	a = m.M
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if hg != 0 {
		goto jI
	}
jG:
	xr = 0
	AX = xr
	AY = wS
	AZ = xr
	goto b2
jC:
	lE = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	lF = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	w0 = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < w0 {
		goto jJ
	}
	*(*int32)(unsafe.Add(a, uint32(lF))) = w0 + 1
jJ:
	w1 = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < w1 {
		goto jK
	}
	*(*int32)(unsafe.Add(a, uint32(lE))) = w1 + 1
jK:
	w2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < w2 {
		goto d5
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = w3
	if w3 != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
d5:
	eK = lE
	lG = lF
	w4 = b + 176
	w5 = 2
	goto jD
jI:
	xs = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < xs {
		goto d6
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = xt
	if xt != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	goto aX
jB:
	OE = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	OF = m.G27
	if OE != OF {
		hi = -2147483645
		hj = bA
		goto a3
	}
	lR = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = lR
	lS = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	xv = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < xv {
		goto jL
	}
	*(*int32)(unsafe.Add(a, uint32(lR))) = xv + 1
jL:
	xw = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < xw {
		goto jM
	}
	*(*int32)(unsafe.Add(a, uint32(lS))) = xw + 1
jM:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = lS
	lU = 4
	lV = b + 176
	xx = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < xx {
		hi = lU
		hj = lV
		goto a3
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(lT))) = xy
	if xy != 0 {
		hi = lU
		hj = lV
		goto a3
	}
	m.Env.X_Py_Dealloc(m, lT)
	a = m.M
	hi = lU
	hj = lV
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cB
	OG = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = OG
	OH = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(OH)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = OI
	OJ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	OK = Fn4931(m, OJ, hj, hi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = OK
	OL = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn4894(m, OL)
	a = m.M
	xz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = xz
	lW = *(*int32)(unsafe.Add(a, uint32(b)+332))
	xA = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < xA {
		goto d7
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = xB
	if xB != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, lW)
	a = m.M
d7:
	xC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = xC
	hk = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if hk == xC {
		cg = xu
		ch = xz
		goto i
	}
	xD = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < xD {
		goto d8
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = xE
	if xE != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
d8:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hl
	OM = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[103])))
	eO = Fn4925(m, ON)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eO
	lX = 985
	if eO == hl {
		goto b5
	}
	OO = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(OO)+uint32(_consts[107])))
	OP = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	xG = *(*int32)(unsafe.Add(a, uint32(OP)+72))
	if xG == 0 {
		goto jN
	}
	OQ = m.T0[xG].(func(*base.Module, int32, int32) int32)(m, eO, xF)
	a = m.M
	az = OQ
jO:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = az
	if az == 0 {
		goto b5
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b)+324))
	xH = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < xH {
		goto d9
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(lY))) = xI
	if xI != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, lY)
	a = m.M
d9:
	xJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = xJ
	OS = m.G1
	OT = *(*int32)(unsafe.Add(a, uint32(OS)+uint32(_consts[108])))
	OU = m.G5
	xK = Fn5167(m, l1, OT, OU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = xK
	if xK != 0 {
		goto jP
	}
	ho = 989
a4:
	x1 = 0
	AQ = x1
	AR = ho
	AS = x1
	AT = xJ
	goto b4
jN:
	OR = m.Env.PyObject_GetAttr(m, eO, xF)
	a = m.M
	az = OR
	goto jO
jP:
	OV = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(OV)+uint32(_consts[109])))
	OX = m.G5
	xL = Fn5167(m, l1, OW, OX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = xL
	if xL == 0 {
		ho = 991
		goto a4
	}
	OY = *(*int32)(unsafe.Add(a, uint32(az)+4))
	OZ = m.G27
	if OY == OZ {
		goto jQ
	}
	ca = az
	hm = -2147483646
	hn = bA
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l1
	O0 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = O0
	O1 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = O1
	O2 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = O2
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = g
	O3 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = O3
	O4 = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(O4)+uint32(_consts[110])))
	if cb == 0 {
		ho = lX
		goto a4
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < xQ {
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = xQ + 1
jR:
	O5 = m.Env.PyObject_Vectorcall(m, ca, hn, hm, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = O5
	O6 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn4894(m, O6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	xR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < xR {
		goto ea
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = xS
	if xS != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	xT = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < xT {
		goto eb
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = xU
	if xU != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	xV = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < xV {
		goto ec
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = xW
	if xW != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ec:
	xX = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < xX {
		goto ed
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = xY
	if xY != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ed:
	xZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = xZ
	x0 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if x0 != 0 {
		bK = xZ
		a0 = x0
		bL = aW
		bM = hk
		goto dV
	}
	ho = lX
	goto a4
jQ:
	lZ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = lZ
	cE = *(*int32)(unsafe.Add(a, uint32(az)+8))
	xM = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < xM {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(lZ))) = xM + 1
jS:
	xN = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < xN {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = xN + 1
jT:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cE
	l2 = 3
	l3 = b + 176
	xO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < xO {
		ca = cE
		hm = l2
		hn = l3
		goto a5
	}
	xP = xO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = xP
	if xP != 0 {
		ca = cE
		hm = l2
		hn = l3
		goto a5
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ca = cE
	hm = l2
	hn = l3
	goto a5
jo:
	Pc = m.Env.PyObject_GetAttr(m, bJ, x4)
	a = m.M
	l8 = Pc
	goto jp
jq:
	x6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < x6 {
		goto ee
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = x7
	if x7 != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ee:
	hp = 0
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == hp {
		e0 = hp
		e1 = hp
		goto s
	}
	l9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = l9
	Pd = m.G5
	if f == Pd {
		x8 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = x8 + 19817
		Pe = m.G4
		Pf = *(*int32)(unsafe.Add(a, uint32(Pe)))
		Pg = m.Env.PyErr_Format(m, Pf, x8+122409, b)
		a = m.M
		e0 = l9
		e1 = 0
		goto s
	}
	ma = 0
	Ph = m.G1
	Pi = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[111])))
	x9 = Fn5160(m, f, ma, Pi, b+240, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x9
	if x9 == ma {
		e0 = l9
		e1 = ma
		goto s
	}
	Pj = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn4894(m, Pj)
	a = m.M
	ya = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ya
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mb
	Pk = *(*int32)(unsafe.Add(a, uint32(b)+272))
	hq = mb
	yb = ya
	hr = mb
jU:
	Pl = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Pm = Fn5161(m, yb, Pl, b+292, b+332, b+244, Pk)
	a = m.M
	switch Pm + 1 {
	case 0:
		e0 = hq
		e1 = hr
		goto s
	case 1:
		goto jV
	default:
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn4894(m, hr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	mc = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn4894(m, hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = l0
	yc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < yc {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = yc + 1
jW:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hs
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l0
	Pn = m.G1
	Po = *(*int32)(unsafe.Add(a, uint32(Pn)+uint32(_consts[112])))
	md = 0
	cF = m.Env.PyObject_VectorcallMethod(m, Po, b+176, int32(-2147483644), md)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cF
	Pp = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn4894(m, Pp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = md
	if cF == md {
		goto b6
	}
	Pq = m.Env.PyDict_SetItem(m, ae, hs, cF)
	a = m.M
	if Pq != 0 {
		goto b6
	}
	yd = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < yd {
		goto ef
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ye
	if ye != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	Pr = *(*int32)(unsafe.Add(a, uint32(b)+324))
	hq = mc
	yb = Pr
	hr = hs
	goto jU
jV:
	me = *(*int32)(unsafe.Add(a, uint32(b)+324))
	yf = *(*int32)(unsafe.Add(a, uint32(me)))
	if 1073741823 < yf {
		goto eg
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(me))) = yg
	if yg != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, me)
	a = m.M
eg:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cc
	Fn4894(m, hr)
	a = m.M
	Fn4894(m, hq)
	a = m.M
	yh = m.Env.PyList_New(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = yh
	if yh == 0 {
		yi = 0
		Fn4894(m, yi)
		a = m.M
		a2 = ae
		a3 = 999
		a4 = cc
		a5 = yi
		goto d
	}
	yj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = yj
	Ps = m.G5
	if i == Ps {
		yk = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = yk + 22721
		Pt = m.G4
		Pu = *(*int32)(unsafe.Add(a, uint32(Pt)))
		Pv = m.Env.PyErr_Format(m, Pu, yk+122409, b+16)
		a = m.M
		AL = 1001
		goto b8
	}
	yl = 0
	Pw = m.G1
	Px = *(*int32)(unsafe.Add(a, uint32(Pw)+uint32(_consts[76])))
	ym = Fn5160(m, i, yl, Px, b+292, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ym
	yn = 1001
	if ym == yl {
		AL = yn
		goto b8
	}
	Py = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn4894(m, Py)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eP
	ht = 0
	Pz = *(*int32)(unsafe.Add(a, uint32(b)+272))
	hu = ht
jX:
	yo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = yo
	PA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	PB = Fn5161(m, eP, PA, b+240, yo, b+332, Pz)
	a = m.M
	switch PB + 1 {
	case 0:
		AM = hu
		AN = yn
		AO = ht
		goto b7
	case 1:
		goto jY
	default:
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn4894(m, hu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	yp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < yp {
		goto jZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = yp + 1
jZ:
	PC = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(PC)+uint32(_consts[72])))
	PD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yr = *(*int32)(unsafe.Add(a, uint32(PD)+72))
	if yr == 0 {
		goto j0
	}
	PE = m.T0[yr].(func(*base.Module, int32, int32) int32)(m, c, yq)
	a = m.M
	cG = PE
j1:
	if cG != 0 {
		goto j2
	}
	Fn4894(m, eQ)
	a = m.M
	a2 = ae
	a3 = 1000
	a4 = cc
	a5 = l0
	goto d
jY:
	yv = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < yv {
		goto eh
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = yw
	if yw != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
eh:
	Fn4894(m, hu)
	a = m.M
	PL = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(PL)+uint32(_consts[60])))
	PM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	yy = *(*int32)(unsafe.Add(a, uint32(PM)+72))
	if yy == 0 {
		goto j3
	}
	PN = m.T0[yy].(func(*base.Module, int32, int32) int32)(m, l1, yx)
	a = m.M
	cd = PN
j4:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cd
	if cd != 0 {
		goto j5
	}
	yz = 0
	a2 = ae
	a3 = 1005
	a4 = yz
	a5 = yz
	goto d
j6:
	Fn4894(m, eQ)
	a = m.M
	a2 = ae
	a3 = 999
	a4 = cc
	a5 = ht
	goto d
j0:
	PF = m.Env.PyObject_GetAttr(m, c, yq)
	a = m.M
	cG = PF
	goto j1
j2:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l0
	PG = m.G1
	PH = *(*int32)(unsafe.Add(a, uint32(PG)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cG
	PI = m.Env.PyObject_VectorcallMethod(m, PH, b+176, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = PI
	Fn4894(m, l0)
	a = m.M
	ys = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ys {
		goto ei
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = yt
	if yt != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
ei:
	yu = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if yu == 0 {
		Fn4894(m, eQ)
		a = m.M
		a2 = ae
		a3 = 1000
		a4 = cc
		a5 = ht
		goto d
	}
	PJ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	PK = Fn5278(m, PJ, yu)
	a = m.M
	if PK == 0 {
		hu = eQ
		goto jX
	}
	goto j6
j3:
	PO = m.Env.PyObject_GetAttr(m, l1, yx)
	a = m.M
	cd = PO
	goto j4
j5:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+328))
	PP = *(*int32)(unsafe.Add(a, uint32(mf)+4))
	PQ = m.G27
	if PP == PQ {
		goto j7
	}
	hv = -2147483647
	eR = 0
	hw = bA
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = L
	PR = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = PR
	PS = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eS
	if eS == 0 {
		yR = ae
		goto j8
	}
	yE = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < yE {
		yF = eS
		goto j9
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = yE + 1
	PT = *(*int32)(unsafe.Add(a, uint32(b)+332))
	yF = PT
j9:
	PU = *(*int32)(unsafe.Add(a, uint32(b)+328))
	PV = m.Env.PyObject_Vectorcall(m, PU, hw, hv, yF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = PV
	Fn4894(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	yG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < yG {
		goto ej
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = yH
	if yH != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ej:
	mk = *(*int32)(unsafe.Add(a, uint32(b)+324))
	yI = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < yI {
		goto ek
	}
	yJ = yI + -1
	*(*int32)(unsafe.Add(a, uint32(mk))) = yJ
	if yJ != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, mk)
	a = m.M
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	yK = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < yK {
		goto el
	}
	yL = yK + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = yL
	if yL != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
el:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	ml = *(*int32)(unsafe.Add(a, uint32(b)+332))
	yM = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < yM {
		goto em
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(ml))) = yN
	if yN != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, ml)
	a = m.M
em:
	yO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = yO
	mm = *(*int32)(unsafe.Add(a, uint32(b)+328))
	yP = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < yP {
		goto en
	}
	yQ = yP + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = yQ
	if yQ != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
en:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cI != 0 {
		goto ka
	}
	yR = yO
j8:
	m7 = yR
	m8 = 997
	m9 = 0
	goto aF
j7:
	cH = *(*int32)(unsafe.Add(a, uint32(mf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cH
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+8))
	yA = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < yA {
		goto kb
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = yA + 1
kb:
	yB = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < yB {
		goto kc
	}
	*(*int32)(unsafe.Add(a, uint32(mg))) = yB + 1
kc:
	mh = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mg
	mi = 2
	mj = b + 176
	yC = *(*int32)(unsafe.Add(a, uint32(mh)))
	if 1073741823 < yC {
		hv = mi
		eR = cH
		hw = mj
		goto a6
	}
	yD = yC + -1
	*(*int32)(unsafe.Add(a, uint32(mh))) = yD
	if yD != 0 {
		hv = mi
		eR = cH
		hw = mj
		goto a6
	}
	m.Env.X_Py_Dealloc(m, mh)
	a = m.M
	hv = mi
	eR = cH
	hw = mj
	goto a6
ka:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eT
	PW = m.G1
	PX = *(*int32)(unsafe.Add(a, uint32(PW)+uint32(_consts[115])))
	yS = Fn4925(m, PX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = yS
	if yS == eT {
		hP = eT
		goto A
	}
	PY = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(PY)+uint32(_consts[116])))
	PZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yU = *(*int32)(unsafe.Add(a, uint32(PZ)+72))
	if yU == 0 {
		goto kd
	}
	P0 = m.T0[yU].(func(*base.Module, int32, int32) int32)(m, c, yT)
	a = m.M
	aY = P0
ke:
	if aY == 0 {
		hP = eT
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aY
	yV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < yV {
		yW = aY
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = yV + 1
	P2 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	yW = P2
kf:
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hx
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = yW
	P3 = m.G1
	P4 = *(*int32)(unsafe.Add(a, uint32(P3)+uint32(_consts[76])))
	cJ = m.Env.PyObject_VectorcallMethod(m, P4, b+176, int32(-2147483647), hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cJ
	P5 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn4894(m, P5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hx
	yX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < yX {
		goto eo
	}
	yY = yX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = yY
	if yY != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
eo:
	if cJ == 0 {
		hP = hx
		goto A
	}
	mn = *(*int32)(unsafe.Add(a, uint32(b)+332))
	P6 = *(*int32)(unsafe.Add(a, uint32(mn)+4))
	P7 = m.G27
	if P6 != P7 {
		hy = -2147483646
		hz = af
		goto a7
	}
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(mn)+8))
	yZ = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < yZ {
		goto kg
	}
	*(*int32)(unsafe.Add(a, uint32(mo))) = yZ + 1
kg:
	y0 = *(*int32)(unsafe.Add(a, uint32(mp)))
	if 1073741823 < y0 {
		goto kh
	}
	*(*int32)(unsafe.Add(a, uint32(mp))) = y0 + 1
kh:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mp
	mr = 3
	ms = b + 176
	y1 = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < y1 {
		hy = mr
		hz = ms
		goto a7
	}
	y2 = y1 + -1
	*(*int32)(unsafe.Add(a, uint32(mq))) = y2
	if y2 != 0 {
		hy = mr
		hz = ms
		goto a7
	}
	m.Env.X_Py_Dealloc(m, mq)
	a = m.M
	hy = mr
	hz = ms
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cI
	P8 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = P8
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cJ
	P9 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Qa = Fn4931(m, P9, hz, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Qa
	Qb = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn4894(m, Qb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	y3 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < y3 {
		goto ep
	}
	y4 = y3 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = y4
	if y4 != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	mt = *(*int32)(unsafe.Add(a, uint32(b)+332))
	y5 = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < y5 {
		goto eq
	}
	y6 = y5 + -1
	*(*int32)(unsafe.Add(a, uint32(mt))) = y6
	if y6 != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, mt)
	a = m.M
eq:
	mu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mu
	cK = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cK == mu {
		hP = mu
		goto A
	}
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hA
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hA
	Qc = m.G1
	Qd = *(*int32)(unsafe.Add(a, uint32(Qc)+uint32(_consts[104])))
	aZ = Fn4925(m, Qd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aZ
	if aZ == hA {
		AJ = hA
		goto b9
	}
	Qe = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	Qf = m.G27
	if Qe == Qf {
		goto ki
	}
	hB = -2147483645
	ce = aZ
	hC = bA
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cK
	Qg = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Qg
	Qh = m.G1
	Qi = *(*int32)(unsafe.Add(a, uint32(Qh)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Qi
	Qj = Fn4931(m, ce, hC, hB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Qj
	Qk = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn4894(m, Qk)
	a = m.M
	zb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = zb
	zc = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < zc {
		goto er
	}
	zd = zc + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = zd
	if zd != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
er:
	ze = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ze
	hD = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if hD == ze {
		AJ = zb
		goto b9
	}
	zf = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < zf {
		goto es
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = zg
	if zg != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
es:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hE
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hE
	Ql = m.G1
	Qm = *(*int32)(unsafe.Add(a, uint32(Ql)+uint32(_consts[103])))
	eU = Fn4925(m, Qm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eU
	my = 1010
	if eU == hE {
		goto cb
	}
	Qn = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(Qn)+uint32(_consts[107])))
	Qo = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	zi = *(*int32)(unsafe.Add(a, uint32(Qo)+72))
	if zi == 0 {
		goto kj
	}
	Qp = m.T0[zi].(func(*base.Module, int32, int32) int32)(m, eU, zh)
	a = m.M
	mz = Qp
kk:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mz
	if mz == 0 {
		goto cb
	}
	mA = *(*int32)(unsafe.Add(a, uint32(b)+332))
	zj = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < zj {
		goto et
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(mA))) = zk
	if zk != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, mA)
	a = m.M
et:
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mB
	Qr = m.G1
	Qs = *(*int32)(unsafe.Add(a, uint32(Qr)+uint32(_consts[108])))
	Qt = m.G5
	zl = Fn5167(m, l1, Qs, Qt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = zl
	if zl != 0 {
		goto kl
	}
	hH = mB
	hI = 1014
a9:
	zC = 0
	AE = hH
	AF = hI
	AG = zC
	AH = zC
	goto ca
kd:
	P1 = m.Env.PyObject_GetAttr(m, c, yT)
	a = m.M
	aY = P1
	goto ke
ki:
	mv = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mv
	cL = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	y7 = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < y7 {
		goto km
	}
	*(*int32)(unsafe.Add(a, uint32(mv))) = y7 + 1
km:
	y8 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < y8 {
		goto kn
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = y8 + 1
kn:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cL
	mw = 4
	mx = b + 176
	y9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < y9 {
		hB = mw
		ce = cL
		hC = mx
		goto a8
	}
	za = y9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = za
	if za != 0 {
		hB = mw
		ce = cL
		hC = mx
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	hB = mw
	ce = cL
	hC = mx
	goto a8
kj:
	Qq = m.Env.PyObject_GetAttr(m, eU, zh)
	a = m.M
	mz = Qq
	goto kk
ko:
	bK = cI
	a0 = zB
	bL = 0
	bM = hD
	goto dV
kl:
	Qu = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(Qu)+uint32(_consts[109])))
	Qw = m.G5
	cM = Fn5167(m, l1, Qv, Qw)
	a = m.M
	if cM == 0 {
		hH = mB
		hI = 1016
		goto a9
	}
	mC = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Qx = *(*int32)(unsafe.Add(a, uint32(mC)+4))
	Qy = m.G27
	if Qx == Qy {
		goto kp
	}
	hF = -2147483646
	eV = 0
	hG = bA
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cM
	Qz = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Qz
	QA = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = QA
	QB = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(QB)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eW
	if eW != 0 {
		goto kq
	}
	hH = cM
	hI = my
	goto a9
kp:
	cN = *(*int32)(unsafe.Add(a, uint32(mC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cN
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+8))
	zm = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < zm {
		goto kr
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = zm + 1
kr:
	zn = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < zn {
		goto ks
	}
	*(*int32)(unsafe.Add(a, uint32(mD))) = zn + 1
ks:
	mE = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mD
	mF = 3
	mG = b + 176
	zo = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < zo {
		hF = mF
		eV = cN
		hG = mG
		goto ba
	}
	zp = zo + -1
	*(*int32)(unsafe.Add(a, uint32(mE))) = zp
	if zp != 0 {
		hF = mF
		eV = cN
		hG = mG
		goto ba
	}
	m.Env.X_Py_Dealloc(m, mE)
	a = m.M
	hF = mF
	eV = cN
	hG = mG
	goto ba
kq:
	zq = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < zq {
		zr = eW
		goto kt
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = zq + 1
	QC = *(*int32)(unsafe.Add(a, uint32(b)+324))
	zr = QC
kt:
	QD = *(*int32)(unsafe.Add(a, uint32(b)+328))
	QE = m.Env.PyObject_Vectorcall(m, QD, hG, hF, zr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = QE
	Fn4894(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	mH = *(*int32)(unsafe.Add(a, uint32(b)+332))
	zs = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < zs {
		goto eu
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = zt
	if zt != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	zu = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < zu {
		goto ev
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = zv
	if zv != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ev:
	mI = *(*int32)(unsafe.Add(a, uint32(b)+324))
	zw = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < zw {
		goto ew
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(mI))) = zx
	if zx != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, mI)
	a = m.M
ew:
	zy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = zy
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	zz = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < zz {
		goto ex
	}
	zA = zz + -1
	*(*int32)(unsafe.Add(a, uint32(mJ))) = zA
	if zA != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, mJ)
	a = m.M
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	zB = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if zB != 0 {
		goto ko
	}
	hH = zy
	hI = my
	goto a9
jk:
	QI = m.Env.PyObject_GetAttr(m, c, zE)
	a = m.M
	a1 = QI
	goto jl
jm:
	zH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < zH {
		goto ku
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = zH + 1
ku:
	zI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = zI
	QJ = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a1
	QL = m.Env.PyObject_VectorcallMethod(m, QK, b+176, int32(-2147483647), zI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = QL
	zJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < zJ {
		goto ey
	}
	zK = zJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = zK
	if zK != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ey:
	mL = *(*int32)(unsafe.Add(a, uint32(b)+332))
	zL = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < zL {
		goto ez
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(mL))) = zM
	if zM != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, mL)
	a = m.M
ez:
	mM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mM
	zN = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if zN == mM {
		AB = mM
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = zN
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a0
	QM = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = QM
	mN = 0
	QN = m.G1
	QO = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[118])))
	QP = m.Env.PyObject_VectorcallMethod(m, QO, b+176, int32(-2147483645), mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = QP
	QQ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn4894(m, QQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(b)+324))
	zO = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < zO {
		goto eA
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = zP
	if zP != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
eA:
	zQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = zQ
	cO = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cO == zQ {
		AB = mN
		goto cc
	}
	zR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < zR {
		goto eB
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = zS
	if zS != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
eB:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hJ
	QR = m.G1
	QS = *(*int32)(unsafe.Add(a, uint32(QR)+uint32(_consts[104])))
	eX = Fn4925(m, QS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eX
	if eX == hJ {
		Az = hJ
		goto cd
	}
	QT = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	QU = m.G27
	if QT != QU {
		hK = -2147483645
		hL = bA
		goto bb
	}
	mP = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = mP
	mQ = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	zT = *(*int32)(unsafe.Add(a, uint32(mP)))
	if 1073741823 < zT {
		goto kv
	}
	*(*int32)(unsafe.Add(a, uint32(mP))) = zT + 1
kv:
	zU = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < zU {
		goto kw
	}
	*(*int32)(unsafe.Add(a, uint32(mQ))) = zU + 1
kw:
	mR = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mQ
	mS = 4
	mT = b + 176
	zV = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < zV {
		hK = mS
		hL = mT
		goto bb
	}
	zW = zV + -1
	*(*int32)(unsafe.Add(a, uint32(mR))) = zW
	if zW != 0 {
		hK = mS
		hL = mT
		goto bb
	}
	m.Env.X_Py_Dealloc(m, mR)
	a = m.M
	hK = mS
	hL = mT
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cO
	QV = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = QV
	QW = m.G1
	QX = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = QX
	QY = *(*int32)(unsafe.Add(a, uint32(b)+328))
	QZ = Fn4931(m, QY, hL, hK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = QZ
	Q0 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn4894(m, Q0)
	a = m.M
	zX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = zX
	mU = *(*int32)(unsafe.Add(a, uint32(b)+328))
	zY = *(*int32)(unsafe.Add(a, uint32(mU)))
	if 1073741823 < zY {
		goto eC
	}
	zZ = zY + -1
	*(*int32)(unsafe.Add(a, uint32(mU))) = zZ
	if zZ != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, mU)
	a = m.M
eC:
	z0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = z0
	cP = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cP == z0 {
		Az = zX
		goto cd
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < z1 {
		goto eD
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = z2
	if z2 != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
eD:
	z3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = z3
	Q1 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(Q1)+uint32(_consts[34])))
	Q2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z5 = *(*int32)(unsafe.Add(a, uint32(Q2)+72))
	if z5 == z3 {
		goto kx
	}
	Q3 = m.T0[z5].(func(*base.Module, int32, int32) int32)(m, l0, z4)
	a = m.M
	cf = Q3
ky:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cf
	if cf != 0 {
		goto kz
	}
	mV = 0
	Ab = mV
	Ac = mV
	Ad = mV
kA:
	j = bK
	k = a0
	l = bL
	n = bM
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = Ab
	G = 1023
	H = Ac
	I = Ad
	A = cP
	goto a
kx:
	Q4 = m.Env.PyObject_GetAttr(m, l0, z4)
	a = m.M
	cf = Q4
	goto ky
kB:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	Ra = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Rb = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Rc = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn5258(m, eg, Ra, Rb, Rc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hM
	Rd = m.G1
	Re = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[33])))
	eY = Fn4980(m, ai, Re)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eY
	Ae = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Ae {
		goto eE
	}
	Af = Ae + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Af
	if Af != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
eE:
	if eY != 0 {
		goto kC
	}
	ia = bK
	ib = a0
	ic = bL
	id = bM
	ie = ab
	ig = P
	ih = Q
	ii = R
	ij = K
	ik = L
	il = D
	im = i
	in = c
	io = h
	ip = f
	iq = g
	ir = cP
	goto aw
kz:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cf
	z6 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < z6 {
		z7 = cf
		goto kD
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = z6 + 1
	Q5 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	z7 = Q5
kD:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = z7
	mW = 0
	Q6 = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[120])))
	Q8 = m.Env.PyObject_VectorcallMethod(m, Q7, b+176, int32(-2147483646), mW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Q8
	Q9 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn4894(m, Q9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(b)+324))
	z8 = *(*int32)(unsafe.Add(a, uint32(mX)))
	if 1073741823 < z8 {
		goto eF
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(mX))) = z9
	if z9 != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, mX)
	a = m.M
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if hM != 0 {
		goto kB
	}
	Aa = 0
	Ab = Aa
	Ac = mW
	Ad = Aa
	goto kA
kC:
	Ag = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < Ag {
		goto eG
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = Ah
	if Ah != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
eG:
	mY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = mY
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = mY
	Rf = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Rg = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Rh = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Fn5258(m, ed, Rf, Rg, Rh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hM
	Ri = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[33])))
	eZ = Fn4980(m, Y, Rj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eZ
	Ai = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741824 <= Ai {
		goto eH
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Aj
	if Aj != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
eH:
	if eZ != 0 {
		goto gr
	}
	d = b
	cT = bK
	cU = T
	cV = O
	fF = by
	cW = a0
	cX = bL
	cY = bM
	cZ = ab
	c0 = P
	c1 = Q
	c2 = R
	c3 = K
	c4 = L
	c5 = D
	c6 = i
	c7 = c
	c8 = h
	c9 = f
	da = g
	db = ah
	dc = mY
	dd = cP
	fG = ea
	bS = 0
	goto m
ft:
	RB = m.Env.PyObject_GetAttr(m, bP, B2)
	a = m.M
	a7 = RB
	goto fu
fv:
	B4 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < B4 {
		goto eI
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = B5
	if B5 != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
eI:
	RC = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	RD = m.G27
	if RC == RD {
		goto kE
	}
	co = a7
	h1 = -2147483647
	h2 = af
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cn
	RE = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = RE
	RF = Fn4931(m, co, h2, h1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = RF
	RG = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn4894(m, RG)
	a = m.M
	Ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Ca
	Cb = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < Cb {
		goto eJ
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = Cc
	if Cc != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
eJ:
	Cd = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if Cd == 0 {
		h3 = Ca
		goto aB
	}
	np = 0
	Fn4979(m, Cd, np, np, cn)
	a = m.M
	nq = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Ce = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < Ce {
		goto eK
	}
	Cf = Ce + -1
	*(*int32)(unsafe.Add(a, uint32(nq))) = Cf
	if Cf != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, nq)
	a = m.M
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	h3 = np
	goto aB
kE:
	nm = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = nm
	fj = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	B6 = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < B6 {
		goto kF
	}
	*(*int32)(unsafe.Add(a, uint32(nm))) = B6 + 1
kF:
	B7 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < B7 {
		goto kG
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = B7 + 1
kG:
	nn = 2
	no = b + 176
	B8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < B8 {
		co = fj
		h1 = nn
		h2 = no
		goto bc
	}
	B9 = B8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = B9
	if B9 != 0 {
		co = fj
		h1 = nn
		h2 = no
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	co = fj
	h1 = nn
	h2 = no
	goto bc
fp:
	nt = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = nt
	fl = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	Cq = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < Cq {
		goto kH
	}
	*(*int32)(unsafe.Add(a, uint32(nt))) = Cq + 1
kH:
	Cr = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < Cr {
		goto kI
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = Cr + 1
kI:
	nu = 1
	nv = b + 228
	Cs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < Cs {
		bQ = fl
		h5 = nu
		h6 = nv
		goto aA
	}
	Ct = Cs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = Ct
	if Ct != 0 {
		bQ = fl
		h5 = nu
		h6 = nv
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	bQ = fl
	h5 = nu
	h6 = nv
	goto aA
fq:
	Cu = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < Cu {
		Cv = fm
		goto kJ
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = Cu + 1
	R0 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Cv = R0
kJ:
	R1 = m.Env.PyObject_Vectorcall(m, bQ, h6, h5, Cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = R1
	R2 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn4894(m, R2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	nw = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Cw = *(*int32)(unsafe.Add(a, uint32(nw)))
	if 1073741823 < Cw {
		goto eL
	}
	Cx = Cw + -1
	*(*int32)(unsafe.Add(a, uint32(nw))) = Cx
	if Cx != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, nw)
	a = m.M
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	Cy = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < Cy {
		goto eM
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = Cz
	if Cz != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
eM:
	nx = *(*int32)(unsafe.Add(a, uint32(b)+296))
	CA = *(*int32)(unsafe.Add(a, uint32(nx)))
	if 1073741823 < CA {
		goto eN
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(nx))) = CB
	if CB != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, nx)
	a = m.M
eN:
	CC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = CC
	CD = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < CD {
		goto eO
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = CE
	if CE != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
eO:
	CF = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if CF == 0 {
		cp = CC
		cq = gy
		cr = 0
		cs = 0
		goto g
	}
	h7 = 0
	Fn4979(m, CF, h7, h7, h7)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(b)+332))
	CG = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < CG {
		goto eP
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(ny))) = CH
	if CH != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, ny)
	a = m.M
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	h8 = gy
	h9 = h7
	goto x
fo:
	So = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn4894(m, So)
	a = m.M
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cS
	Sp = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn4894(m, Sp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cS
	Sq = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn4894(m, Sq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cS
	Sr = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Ss = *(*int32)(unsafe.Add(a, uint32(b)+304))
	St = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn5258(m, eg, Sr, Ss, St)
	a = m.M
	Su = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn4894(m, Su)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cS
	Sv = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn4894(m, Sv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cS
	Sw = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Fn4894(m, Sw)
	a = m.M
	Sx = m.G1
	Sy = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[33])))
	fn = Fn4980(m, Y, Sy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fn
	C8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < C8 {
		goto eQ
	}
	C9 = C8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = C9
	if C9 != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
eQ:
	if fn == 0 {
		Dp = j
		Dq = k
		Dr = l
		Ds = n
		Dt = o
		Du = p
		Dv = q
		Dw = r
		Dx = s
		Dy = t
		Dz = u
		DA = v
		DB = w
		DC = x
		DD = y
		DE = z
		DF = cS
		DG = ea
		DH = A
		goto bv
	}
	Da = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < Da {
		goto eR
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = Db
	if Db != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	fo = j
	fp = k
	fq = l
	fr = n
	fs = o
	ft = p
	fu = q
	fv = r
	fw = s
	fx = t
	fy = u
	fz = v
	fA = w
	fB = x
	fC = y
	fD = z
	fE = A
	goto bt
fm:
	Sg = m.Env.PyObject_IsTrue(m, aC)
	a = m.M
	nC = Sg
	goto fn
fk:
	SM = m.Env.PyObject_IsTrue(m, a8)
	a = m.M
	nG = SM
	goto fl
fi:
	nJ = 0
	DK = *(*int32)(unsafe.Add(a, uint32(is)))
	if !(DK <= 1073741823) {
		fH = b
		fI = fo
		fJ = T
		fK = O
		fL = fp
		fM = fq
		fN = fr
		fO = fs
		fP = ft
		fQ = fu
		fR = fv
		fS = fw
		fT = fx
		fU = fy
		fV = fz
		fW = fA
		fX = fB
		fY = fC
		fZ = fD
		f0 = ah
		f1 = nJ
		f2 = fE
		goto v
	}
	DL = DK + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = DL
	if DL != 0 {
		fH = b
		fI = fo
		fJ = T
		fK = O
		fL = fp
		fM = fq
		fN = fr
		fO = fs
		fP = ft
		fQ = fu
		fR = fv
		fS = fw
		fT = fx
		fU = fy
		fV = fz
		fW = fA
		fX = fB
		fY = fC
		fZ = fD
		f0 = ah
		f1 = nJ
		f2 = fE
		goto v
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
	fH = b
	fI = fo
	fJ = T
	fK = O
	fL = fp
	fM = fq
	fN = fr
	fO = fs
	fP = ft
	fQ = fu
	fR = fv
	fS = fw
	fT = fx
	fU = fy
	fV = fz
	fW = fA
	fX = fB
	fY = fC
	fZ = fD
	f0 = ah
	f1 = nJ
	f2 = fE
	goto v
eS:
	ac = 0
	f3 = DX
	de = DY
	df = ac
	dg = ac
	dh = ac
	di = ac
	dj = ac
	dk = ac
	dl = ac
	dm = ac
	dn = ac
	do = ac
	dp = ac
	dq = ac
	dr = ac
	ds = ac
	dt = ac
	du = au
	dv = an
	dw = ac
	goto ak
fe:
	DW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < DW {
		goto kK
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = DW + 1
kK:
	DX = an
	DY = 0
	goto eS
ff:
	S6 = m.Env.PyObject_GetAttr(m, l0, DN)
	a = m.M
	a9 = S6
	goto fg
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = a9
	DQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < DQ {
		DR = a9
		goto kL
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = DQ + 1
	S7 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	DR = S7
kL:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = DR
	nK = 0
	S8 = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(S8)+uint32(_consts[120])))
	Ta = m.Env.PyObject_VectorcallMethod(m, S9, b+176, int32(-2147483646), nK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Ta
	Tb = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn4894(m, Tb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = nK
	DS = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < DS {
		goto eT
	}
	DT = DS + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = DT
	if DT != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
eT:
	DU = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if DU == 0 {
		aE = nK
		aF = au
		aG = an
		aH = DP
		goto b
	}
	DV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = DV
	DX = DU
	DY = DV
	goto eS
fd:
	Tp = *(*int32)(unsafe.Add(a, uint32(d)+296))
	Fn4894(m, Tp)
	a = m.M
	nP = 0
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = nP
	Tq = *(*int32)(unsafe.Add(a, uint32(d)+324))
	Fn4894(m, Tq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = nP
	Tr = *(*int32)(unsafe.Add(a, uint32(d)+328))
	Fn4894(m, Tr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = nP
	Fn5258(m, d2, bB, d3, bC)
	a = m.M
	fH = d
	fI = cT
	fJ = cU
	fK = cV
	fL = cW
	fM = cX
	fN = cY
	fO = cZ
	fP = c0
	fQ = c1
	fR = c2
	fS = c3
	fT = c4
	fU = c5
	fV = c6
	fW = c7
	fX = c8
	fY = c9
	fZ = da
	f0 = db
	f1 = dc
	f2 = dd
	goto v
fb:
	Tj = m.Env.PyObject_IsTrue(m, ba)
	a = m.M
	nN = Tj
	goto fc
fa:
	nR = m.G5
	*(*int32)(unsafe.Add(a, uint32(nR))) = Eu + 1
	dV = nR
	dW = fH
	bb = fI
	bc = fJ
	bd = fK
	be = nR
	bf = fL
	bg = fM
	bh = fN
	bi = fO
	bj = fP
	bk = fQ
	bl = fR
	bm = fS
	bn = fT
	bo = fU
	bp = fV
	bq = fW
	br = fX
	bs = fY
	bt = fZ
	bu = f0
	bv = f1
	bw = f2
	goto l
e9:
	EE = *(*int32)(unsafe.Add(a, uint32(iB)))
	if !(EE <= 1073741823) {
		dV = f3
		dW = b
		bb = de
		bc = T
		bd = O
		be = bD
		bf = df
		bg = dg
		bh = dw
		bi = dh
		bj = di
		bk = dj
		bl = dk
		bm = dl
		bn = dm
		bo = dn
		bp = do
		bq = dp
		br = dq
		bs = dr
		bt = ds
		bu = dt
		bv = du
		bw = dv
		goto l
	}
	EF = EE + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = EF
	if EF != 0 {
		dV = f3
		dW = b
		bb = de
		bc = T
		bd = O
		be = bD
		bf = df
		bg = dg
		bh = dw
		bi = dh
		bj = di
		bk = dj
		bl = dk
		bm = dl
		bn = dm
		bo = dn
		bp = do
		bq = dp
		br = dq
		bs = dr
		bt = ds
		bu = dt
		bv = du
		bw = dv
		goto l
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
	dV = f3
	dW = b
	bb = de
	bc = T
	bd = O
	be = bD
	bf = df
	bg = dg
	bh = dw
	bi = dh
	bj = di
	bk = dj
	bl = dk
	bm = dl
	bn = dm
	bo = dn
	bp = do
	bq = dp
	br = dq
	bs = dr
	bt = ds
	bu = dt
	bv = du
	bw = dv
	goto l
}
func Fn9783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cQ, b, aQ, cR, W, aR, as, aS, at, aT, au, cS, cT, av, aU, aw int32
	var aV, X, cU, cV, cW, ax, cX, cY, aW, ay, az, aX, cZ, aY, aZ, aA int32
	var D, E, c0, c1, c2, c3, a0, c4, a1, a2, g, c5, a3, c6, c7, i int32
	var a4, c8, c9, p, a5, aB, a6, a7, a8, da, a9, Y, ba, db, dc, dd int32
	var bb, bc, bd, c, Z, de, df, be, dg, bf, dh, bg, di, dj, h, dk int32
	var bh, dl, bi, aC, dm, dn, bj, do, dp, dq, dr, bk, aa, bl, bm, bn int32
	var bo, ds, bp, dt, bq, du, dv, j, br, dw, bs, dx, bt, dy, dz, bu int32
	var dA, dB, dC, dD, bv, bw, f, bx, by, dE, v, dF, ab, bz, dG, aD int32
	var bA, dH, bB, bC, w, dI, dJ, dK, dL, dM, ac, bD, bE, dN, G, aE int32
	var bF, aF, bG, bH, bI, bJ, H, bK, aG, aH, aI, dO, dP, aJ, bL, dQ int32
	var dR, I, dS, dT, J, bM, ad, q, bN, bO, dU, bP, dV, bQ, dW, dX int32
	var k, dY, dZ, d0, d1, bR, x, y, z, bS, bT, aK, bU, bV, bW, bX int32
	var d2, d3, d, bY, bZ, b0, d4, d5, b1, b2, d6, d7, e, K, aL, d8 int32
	var b3, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ae, b4, b5, aM int32
	var af, b6, A, ek, el, L, ag, b7, b8, em, en, N, b9, ca, cb, cc int32
	var aN, cd, ce, cf, eo, C, cg, ep, eq, ah, ch, ci, cj, ck, cl, cm int32
	var O, cn, aO, aP, ai, co, cp, cq, cr, cs, ct, cu, aj, ak, al, am int32
	var r, s, t, cv, cw, cx, l, n, o, cy, cz, cA, P, Q, R, S int32
	var cB, cC, cD, cE, cF, cG, B, u, an, cH, cI, ao, cJ, cK, T, ap int32
	var er, es, et, aq, cL, cM, ar, cN, cO, cP, U, V int32
	var eu int64
	var F float64
	_, _ = cW, et
	cQ = m.G0
	b = cQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cR
	eu = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eu
	if l3 == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
		goto y
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto z
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 45985
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 27185
	cU = m.G10
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, X+122245, b)
	a = m.M
h:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar == 0 {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cN {
		goto r
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cO
	if cO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
r:
	cP = m.G1
	Fn9731(m, cP+45955, 117, cP+3107)
	a = m.M
	U = 0
	V = b
i:
	m.G0 = V + 80
	return U
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aq == 0 {
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cL {
		goto h
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cM
	if cM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 45985
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 27185
	er = m.G10
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_Format(m, es, ap+122245, b+32)
	a = m.M
	goto g
Z:
	T = D + 2
	goto e
aa:
	T = D + 3
	goto e
j:
	c4 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[123])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a3 == 0 {
		goto ab
	}
	c6 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, g, a1)
	a = m.M
	i = c6
ac:
	if i == 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a4 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	p = m.Env.PyObject_VectorcallMethod(m, c9, b+64, int32(-2147483646), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto s
	}
	aB = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		a7 = aB
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto s
	}
	a7 = a6
ae:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if p == 0 {
		goto A
	}
	da = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(da)+84))
	if a9&268435456 == 0 {
		goto af
	}
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y != 0 {
		goto ag
	}
	cw = 126
ah:
	cx = 0
	l = cx
	n = cx
	o = cw
a:
	cy = m.G1
	Fn9731(m, cy+45955, o, cy+3107)
	a = m.M
	cz = l
	cA = n
ai:
	P = cz
	Q = 0
	R = b
	S = cA
aj:
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cB {
		goto B
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cC
	if cC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	if P == 0 {
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cD {
		goto t
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cE
	if cE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	if S == 0 {
		B = Q
		u = R
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cF {
		B = Q
		u = R
		goto k
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cG
	if cG != 0 {
		B = Q
		u = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	B = Q
	u = R
k:
	an = *(*int32)(unsafe.Add(a, uint32(u)+56))
	if an == 0 {
		goto u
	}
	cH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cH {
		goto u
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cI
	if cI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
u:
	ao = *(*int32)(unsafe.Add(a, uint32(u)+60))
	if ao == 0 {
		U = B
		V = u
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cJ {
		U = B
		V = u
		goto i
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cK
	if cK != 0 {
		U = B
		V = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	U = B
	V = u
	goto i
C:
	aW = (2 - l2) & 3
	if aW == 0 {
		aA = l2
		goto ak
	}
	ay = l2
	az = b + 56 + l2<<2
	aX = aW
al:
	cZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if cZ == 0 {
		T = ay
		goto e
	}
	aY = ay + 1
	aZ = aX + -1
	if aZ != 0 {
		ay = aY
		az = az + 4
		aX = aZ
		goto al
	}
	aA = aY
ak:
	if uint32(l2+1) < 3 {
		goto j
	}
	D = aA
	E = b + 56 + aA<<2
am:
	c0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if c0 == 0 {
		T = D
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if c1 != 0 {
		goto an
	}
	T = D + 1
	goto e
W:
	ax = 0
	cX = m.G1
	cY = Fn9773(m, l3, aR, b+64, ax, b+56, l2, W, cX+45985, ax)
	a = m.M
	if cY < ax {
		goto g
	}
	goto C
y:
	if l2 != 2 {
		goto Y
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aU {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aU + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aV {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aV + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto j
z:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aT {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aT + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = 0
	cS = m.G1
	cT = Fn9773(m, l3, aR, b+64, au, b+56, l2, W, cS+45985, au)
	a = m.M
	if cT < au {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto C
X:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aS + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	goto z
an:
	c2 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if c2 == 0 {
		goto Z
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if c3 == 0 {
		goto aa
	}
	a0 = D + 4
	if a0 != 2 {
		D = a0
		E = E + 16
		goto am
	}
	goto j
ab:
	c7 = m.Env.PyObject_GetAttr(m, g, a1)
	a = m.M
	i = c7
	goto ac
b:
	cv = m.G1
	Fn9731(m, cv+45955, t, cv+3107)
	a = m.M
	cz = r
	cA = s
	goto ai
l:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	r = aj
	s = al
	t = am
	goto b
m:
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if cr <= 1073741823 {
		goto as
	}
	r = c
	s = 0
	t = 135
	goto b
at:
	if ag <= 1073741823 {
		goto au
	}
	r = c
	s = d
	t = 138
	goto b
D:
	if 1073741823 < aO {
		r = c
		s = d
		t = ai
		goto b
	}
	co = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = co
	if co == 0 {
		aj = c
		ak = aP
		al = d
		am = ai
		goto l
	}
	r = c
	s = d
	t = ai
	goto b
av:
	aO = ce
	aP = c
	ai = 139
	goto D
f:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
aw:
	P = c
	Q = c
	R = b
	S = O
	goto aj
E:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto F
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	if bU != 0 {
		goto ax
	}
	O = 0
	goto f
d:
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if bS <= 1073741823 {
		goto ay
	}
	r = x
	s = 0
	t = z
	goto b
n:
	Z = 0
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[125])))
	be = m.Env.PySequence_Contains(m, c, df)
	a = m.M
	if Z <= be {
		goto az
	}
	l = c
	n = Z
	o = 132
	goto a
A:
	bd = m.G1
	Fn9731(m, bd+45955, 123, bd+3107)
	a = m.M
	B = 0
	u = b
	goto k
aA:
	x = ba
	y = Y
	z = 126
	goto d
af:
	if a9&536870912 == 0 {
		goto aB
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		c = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bb + 1
	c = p
	goto n
ag:
	ba = 0
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[125])))
	dd = m.Env.PyDict_SetItem(m, Y, dc, p)
	a = m.M
	if dd < ba {
		goto aA
	}
	c = Y
	goto n
aB:
	bc = m.Env.PyDict_New(m)
	a = m.M
	if bc != 0 {
		c = bc
		goto n
	}
	cw = 130
	goto ah
az:
	if be != 1 {
		goto o
	}
	dg = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[126])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bg == 0 {
		goto aC
	}
	di = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, c, bf)
	a = m.M
	h = di
aD:
	if h != 0 {
		goto aE
	}
	l = c
	n = Z
	o = 133
	goto a
o:
	ds = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[124])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bq == 0 {
		goto aF
	}
	du = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	j = du
aG:
	br = 135
	if j == 0 {
		l = c
		n = Z
		o = br
		goto a
	}
	dw = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[127])))
	dx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dx)+64))
	if bt == 0 {
		goto aH
	}
	dy = m.G1
	dz = m.Env.Py_EnterRecursiveCall(m, dy+12537)
	a = m.M
	if dz != 0 {
		goto m
	}
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, j, bs, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bu != 0 {
		f = bu
		goto G
	}
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA != 0 {
		goto m
	}
	dB = m.G1
	dC = m.G16
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+50997)
	a = m.M
	goto m
aC:
	dj = m.Env.PyObject_GetAttr(m, c, bf)
	a = m.M
	h = dj
	goto aD
aE:
	dk = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[128])))
	dl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dl)+64))
	if bi == 0 {
		goto aI
	}
	aC = 133
	dm = m.G1
	dn = m.Env.Py_EnterRecursiveCall(m, dm+12537)
	a = m.M
	if dn != 0 {
		x = c
		y = h
		z = aC
		goto d
	}
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, h, bh, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bj != 0 {
		aa = bj
		goto H
	}
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do != 0 {
		x = c
		y = h
		z = aC
		goto d
	}
	dp = m.G1
	dq = m.G16
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.Env.PyErr_SetString(m, dr, dp+50997)
	a = m.M
	x = c
	y = h
	z = aC
	goto d
H:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	bn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto o
aI:
	bk = m.Env.PyObject_Call(m, h, bh, int32(0))
	a = m.M
	if bk != 0 {
		aa = bk
		goto H
	}
	x = c
	y = h
	z = 133
	goto d
aF:
	dv = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	j = dv
	goto aG
G:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto J
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	dE = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[129])))
	dF = m.G5
	if v == dF {
		goto K
	}
	ab = 1
	if f == v {
		q = ab
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dG = m.G25
	if bz != dG {
		goto aJ
	}
	F = *(*float64)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 15 < uint32(aD) {
		goto aK
	}
	bA = 1
	dH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if base.F64_le(F, base.F64_convert_i32_s(dH*(bA-aD&3))) != 0 {
		q = bA
		goto c
	}
v:
	q = 0
c:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	if q != 0 {
		goto aL
	}
	O = 0
	goto f
aH:
	bv = 0
	bw = m.Env.PyObject_Call(m, j, bs, bv)
	a = m.M
	if bw == bv {
		goto m
	}
	f = bw
	goto G
M:
	x = c
	y = f
	z = 135
	goto d
p:
	q = base.B2i32(ad < 1)
	goto c
w:
	if J != 0 {
		goto aM
	}
	q = 1
	goto c
aN:
	dS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	J = dS - dT
	goto w
q:
	if I < 0 {
		goto M
	}
	q = I
	goto c
K:
	dQ = m.Env.PyObject_RichCompare(m, f, v, int32(1))
	a = m.M
	dR = Fn9784(m, dQ)
	a = m.M
	I = dR
	goto q
aJ:
	dN = m.G24
	if bz != dN {
		goto K
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if G != aE {
		goto aO
	}
	H = int32(uint32(G) >> 3)
aP:
	if H == 0 {
		q = ab
		goto c
	}
	if H == 1 {
		goto aN
	}
	bK = H<<2 + 8
	aG = H
	aH = f + bK
	aI = v + bK
aQ:
	dO = *(*int32)(unsafe.Add(a, uint32(aH)))
	dP = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = dO - dP
	if uint32(aG) < 2 {
		J = aJ
		goto w
	}
	bL = -4
	if aJ == 0 {
		aG = aG + -1
		aH = aH + bL
		aI = aI + bL
		goto aQ
	}
	J = aJ
	goto w
aK:
	if uint64(base.I64_reinterpret_f64(F)<<1) < 18437736874454810624 {
		goto aR
	}
	if base.F64_le(F, float64(0)) == 0 {
		goto v
	}
	q = ab
	goto c
aR:
	bB = aD & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto aS
	}
	bC = 1
	if uint32(bC) < uint32(bB) {
		goto v
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		q = bC
		goto c
	}
aT:
	w = m.Env.PyObject_RichCompare(m, f, v, int32(1))
	a = m.M
	if w == 0 {
		goto M
	}
	dI = m.G22
	if w == dI {
		goto N
	}
	dJ = m.G21
	if w == dJ {
		goto N
	}
	dK = m.G5
	if w != dK {
		goto aU
	}
N:
	dL = m.G22
	ac = base.B2i32(w == dL)
aV:
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		I = ac
		goto q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		I = ac
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	I = ac
	goto q
aS:
	if bB == 0 {
		q = ab
		goto c
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		goto v
	}
	goto aT
aU:
	dM = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	ac = dM
	goto aV
aO:
	bF = 3
	aF = G & bF
	bG = aE & bF
	if !(uint32(aF) <= uint32(bG)) {
		ad = -1
		goto p
	}
	if !(uint32(bG) <= uint32(aF)) {
		ad = 1
		goto p
	}
	bH = 3
	bI = int32(uint32(G) >> (uint(bH) % 32))
	bJ = (bI - int32(uint32(aE)>>(uint(bH)%32))) * (1 - aF)
	if bJ != 0 {
		ad = bJ
		goto p
	}
	H = bI
	goto aP
aM:
	if G&2 != 0 {
		goto aW
	}
	bM = J
aX:
	ad = bM
	goto p
aW:
	bM = 0 - J
	goto aX
aL:
	dU = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[130])))
	dV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bQ == 0 {
		goto aY
	}
	dW = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, g, bP)
	a = m.M
	k = dW
aZ:
	if k != 0 {
		goto a0
	}
	l = c
	n = 0
	o = br
	goto a
aY:
	dX = m.Env.PyObject_GetAttr(m, g, bP)
	a = m.M
	k = dX
	goto aZ
a0:
	dY = m.G22
	if k == dY {
		goto O
	}
	dZ = m.G21
	if k == dZ {
		goto O
	}
	d0 = m.G5
	if k != d0 {
		goto a1
	}
O:
	d1 = m.G22
	bU = base.B2i32(k == d1)
	goto E
a1:
	bR = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= bR {
		bU = bR
		goto E
	}
	x = c
	y = k
	z = 135
	goto d
ay:
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	aK = 0
	if bT == aK {
		aj = x
		ak = y
		al = aK
		am = z
		goto l
	}
	r = x
	s = aK
	t = z
	goto b
ax:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bX + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, d3, b+64, int32(-2147483646), int32(0))
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto P
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	if d == 0 {
		l = c
		n = 0
		o = 136
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+87)))
	if d4&16 != 0 {
		goto a3
	}
	d5 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[131])))
	b2 = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if b2 == 0 {
		goto a4
	}
	d6 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, d, b1)
	a = m.M
	e = d6
a5:
	K = 138
	if e == 0 {
		l = c
		n = d
		o = K
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d8 = m.G26
	if aL != d8 {
		goto a6
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b3 <= 1073741823 {
		goto a7
	}
	A = e
x:
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[132])))
	L = m.Env.PyUnicode_Concat(m, el, A)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if L == 0 {
		goto at
	}
	if 1073741823 < ag {
		goto Q
	}
	b7 = ag + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	em = m.G10
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	N = Fn9726(m, en, b+68, -2147483647, b8)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b9 {
		goto R
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ca
	if ca != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
R:
	if N == 0 {
		l = c
		n = d
		o = K
		goto a
	}
	Fn9785(m, N)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cb {
		l = c
		n = d
		o = K
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cc
	if cc != 0 {
		l = c
		n = d
		o = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	l = c
	n = d
	o = K
	goto a
a3:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		ce = aN
		goto a8
	}
	cd = aN + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	ce = cd
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cf = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eo
	C = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[133])))
	if C == 0 {
		goto av
	}
	cg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cg + 1
a9:
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[134])))
	ah = m.Env.PyObject_VectorcallMethod(m, eq, b+64, int32(-2147483647), C)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto S
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	cj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	if ah != 0 {
		goto ba
	}
	r = c
	s = d
	t = 139
	goto b
a4:
	d7 = m.Env.PyObject_GetAttr(m, d, b1)
	a = m.M
	e = d7
	goto a5
U:
	if 1073741823 < aM {
		A = af
		goto x
	}
	b6 = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		A = af
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	A = af
	goto x
a7:
	b5 = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	aM = b5
	af = e
	goto U
a6:
	d9 = m.G24
	if aL != d9 {
		goto bb
	}
	ea = m.G24
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+44))
	ec = m.T0[eb].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ae = ec
V:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae != 0 {
		aM = b4
		af = ae
		goto U
	}
	aO = b4
	aP = e
	ai = 138
	goto D
bb:
	ed = m.G25
	if aL == ed {
		ee = m.G25
		ef = *(*int32)(unsafe.Add(a, uint32(ee)+44))
		eg = m.T0[ef].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		ae = eg
		goto V
	}
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[135])))
	ej = m.Env.PyObject_Format(m, e, ei)
	a = m.M
	ae = ej
	goto V
ba:
	cl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cl {
		O = d
		goto f
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cm
	if cm != 0 {
		O = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	O = d
	goto f
au:
	cp = ag + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cp
	cq = 138
	if cp != 0 {
		r = c
		s = d
		t = cq
		goto b
	}
	aj = c
	ak = A
	al = d
	am = cq
	goto l
as:
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	ct = 135
	cu = 0
	if cs != 0 {
		r = c
		s = cu
		t = ct
		goto b
	}
	aj = c
	ak = j
	al = cu
	am = ct
	goto l
}
