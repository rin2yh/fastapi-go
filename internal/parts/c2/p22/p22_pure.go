//go:build !arm64 && !amd64

package p22

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p21"
	"unsafe"
)

func Fn280(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn1912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dk = *(*int32)(unsafe.Add(a, uint32(jH+799444+jI<<2)+1928))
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
	vP = m.G22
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
	c = Fn1776(m, dl, jV, jW)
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
	Fn1782(m, ve+55419, F, ve+798)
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
	d = Fn1780(m, dm+667056, j6, vW, f, vX, vY, vZ)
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
	v6 = m.G22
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
	bm = Fn1776(m, dp, kf, kg)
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
	wa = m.G13
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	wc = m.Env.PyErr_Format(m, wb, v9+52717, b)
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
	v2 = m.G17
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	v4 = m.Env.PyErr_GivenExceptionMatches(m, j9, v3)
	a = m.M
	if v4 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dR:
	ka = Fn1785(m, gJ)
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
	L = Fn1776(m, wg, b+276, -2147483647)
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
	wh = m.G37
	if kt == wh {
		goto dV
	}
	wi = m.G32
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
	wm = m.G37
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
	Co = Fn1914(m)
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
	ut = 21106
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = us + ut
	Cp = m.G26
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)))
	Cr = m.Env.PyErr_Format(m, Cq, us+41674, b+160)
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
	Fn1760(m, t9)
	a = m.M
	Fn1760(m, ub)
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
	Fn1760(m, t1)
	a = m.M
	Fn1760(m, t0)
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
	Fn1760(m, tT)
	a = m.M
	Fn1760(m, tU)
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
	Fn1760(m, tQ)
	a = m.M
	Fn1760(m, tR)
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
	Fn1760(m, tO)
	a = m.M
	Fn1760(m, tN)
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
	Fn1760(m, tK)
	a = m.M
	Fn1760(m, tL)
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
	yS = m.G22
	if yR == yS {
		goto eg
	}
	b2 = an
	bu = 0
	ox = -2147483647
	oy = kB
eh:
	yT = m.G11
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
	aC = Fn1773(m, ws)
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
	wo = m.G27
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	wq = Fn1806(m, kH, wp)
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
	wu = m.G22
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
	ww = m.G12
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
	Fn1760(m, ev)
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
	wy = m.G32
	if kY == wy {
		goto ev
	}
	wz = m.G37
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
	yu = Fn1914(m)
	a = m.M
	if yu != 0 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = n2
	n5 = m.G1
	if bp != 0 {
		goto eD
	}
	n6 = 21106
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n5 + n6
	yv = m.G26
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	yx = m.Env.PyErr_Format(m, yw, n5+41674, b+256)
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
	wC = m.G26
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	wE = m.Env.PyErr_Format(m, wD, wB+104471, b+224)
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
	k7 = 21106
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = k6 + k7
	wF = m.G26
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	wH = m.Env.PyErr_Format(m, wG, k6+41674, b+240)
	a = m.M
	bJ = h
	bK = k5
	bL = g
	bM = j
	bN = q
	bO = gX
	goto d
eK:
	k7 = 104795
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
	wK = Fn1913(m, wJ)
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
	xT = m.G12
	if l2 == xT {
		goto bX
	}
	xU = m.G11
	if l2 == xU {
		goto bX
	}
	xV = m.G5
	if l2 != xV {
		goto ft
	}
bX:
	xW = m.G12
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
	Fn1760(m, c)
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
	yq = Fn1914(m)
	a = m.M
	if yq != 0 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = nN
	nQ = m.G1
	if bq != 0 {
		goto fz
	}
	nR = 21106
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = nQ + nR
	yr = m.G26
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	yt = m.Env.PyErr_Format(m, ys, nQ+41674, b+208)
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
	xX = m.G12
	if i == xX {
		goto b1
	}
	xY = m.G11
	if i == xY {
		goto b1
	}
	xZ = m.G5
	if i != xZ {
		goto fB
	}
b1:
	x0 = m.G12
	m0 = base.B2i32(i == x0)
fC:
	m1 = 0
	if m0 == m1 {
		bs = m1
		bt = mX
		goto x
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	x1 = m.G37
	if m2 == x1 {
		goto fD
	}
	x2 = m.G32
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
	x5 = m.G37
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
	ya = m.G32
	if nh == ya {
		goto fI
	}
	yb = m.G37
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
	Fn1760(m, af)
	a = m.M
	Fn1760(m, ag)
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
	x7 = m.G27
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	x9 = Fn1806(m, ne, x8)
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
	ye = m.G26
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	yg = m.Env.PyErr_Format(m, yf, yd+104471, b+176)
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
	nq = 21106
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = np + nq
	yh = m.G26
	yi = *(*int32)(unsafe.Add(a, uint32(yh)))
	yj = m.Env.PyErr_Format(m, yi, np+41674, b+192)
	a = m.M
	hg = hc
	hh = no
	goto am
fT:
	nq = 104795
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
	ym = Fn1913(m, yl)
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
	nR = 104795
	goto fA
eD:
	n6 = 104795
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
	b1 = Fn1780(m, dB+667072, hq, yP, hq, yO, yN, yM)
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
	yH = m.G17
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
	os = Fn1785(m, hp)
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
	yW = m.G32
	if oM == yW {
		goto fZ
	}
	yX = m.G37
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
	y0 = m.G26
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	y2 = m.Env.PyErr_Format(m, y1, yZ+104471, b+128)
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
	oV = 21106
f7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = oU + oV
	y5 = m.G26
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	y7 = m.Env.PyErr_Format(m, y6, oU+41674, b+144)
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
	oV = 104795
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
	zc = Fn1913(m, zb)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pl + 14935
	zq = m.G4
	zr = *(*int32)(unsafe.Add(a, uint32(zq)))
	zs = m.Env.PyErr_Format(m, zr, pl+104551, b+16)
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
	zt = m.G10
	zu = m.G1
	if hK == zt {
		goto gc
	}
	pm = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[27])))
	pn = m.G38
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
	zC = Fn1915(m, bx, zB, b+316, b+300, b+304, hN)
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
	dJ = Fn1916(m, d)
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
	zx = m.G32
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
	zy = m.G37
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
	Fn1760(m, by)
	a = m.M
	Fn1760(m, bz)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p4 + 14935
	zS = m.G4
	zT = *(*int32)(unsafe.Add(a, uint32(zS)))
	zU = m.Env.PyErr_Format(m, zT, p4+104551, b+32)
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
	bB = Fn1917(m, aG, zW, b+316, b+308)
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
	z0 = Fn1915(m, bB, zZ, b+312, b+296, b+304, zY)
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
	dK = Fn1916(m, d)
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
	Fn1760(m, bC)
	a = m.M
	Fn1760(m, bD)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qC + 14935
	Ag = m.G4
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)))
	Ai = m.Env.PyErr_Format(m, Ah, qC+104551, b+48)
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
	aJ = Fn1917(m, aI, Ak, b+312, b+308)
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
	Am = Fn1915(m, aJ, Al, b+316, b+300, b+304, qG)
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
	Fn1760(m, hT)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn1760(m, hT)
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
	dL = Fn1916(m, d)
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
	Fn1760(m, ai)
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
	As = Fn1915(m, aJ, Ar, b+316, b+300, b+304, qG)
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
	Fn1760(m, dN)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn1760(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	qN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qN {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = qN + 1
gF:
	dP = Fn1916(m, d)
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
	Fn1760(m, G)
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
	Fn1760(m, qT)
	a = m.M
	Fn1760(m, qV)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = re + 14935
	AI = m.G4
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	AK = m.Env.PyErr_Format(m, AJ, re+104551, b+64)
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
	aO = Fn1917(m, aN, AM, b+316, b+308)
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
	AO = Fn1915(m, aO, AN, b+312, b+296, b+304, ri)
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
	Fn1760(m, h3)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn1760(m, h3)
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
	dQ = Fn1916(m, d)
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
	Fn1760(m, aj)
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
	AU = Fn1915(m, aO, AT, b+312, b+296, b+304, ri)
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
	Fn1760(m, dR)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn1760(m, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	rp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < rp {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = rp + 1
gT:
	dU = Fn1916(m, d)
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
	Fn1760(m, H)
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
	Fn1760(m, rv)
	a = m.M
	Fn1760(m, rx)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = rQ + 14935
	Ba = m.G4
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)))
	Bc = m.Env.PyErr_Format(m, Bb, rQ+104551, b+80)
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
	aT = Fn1917(m, aS, Be, b+312, b+308)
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
	Bg = Fn1915(m, aT, Bf, b+316, b+300, b+304, rU)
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
	Fn1760(m, id)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn1760(m, id)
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
	dV = Fn1916(m, d)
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
	Fn1760(m, ak)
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
	Bm = Fn1915(m, aT, Bl, b+316, b+300, b+304, rU)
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
	Fn1760(m, dW)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn1760(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	r1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < r1 {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = r1 + 1
g7:
	dZ = Fn1916(m, d)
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
	Fn1760(m, I)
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
	Fn1760(m, r7)
	a = m.M
	Fn1760(m, r9)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ss + 14935
	BC = m.G4
	BD = *(*int32)(unsafe.Add(a, uint32(BC)))
	BE = m.Env.PyErr_Format(m, BD, ss+104551, b+96)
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
	aY = Fn1917(m, aX, BG, b+316, b+308)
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
	BI = Fn1915(m, aY, BH, b+312, b+296, b+304, sw)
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
	Fn1760(m, io)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn1760(m, io)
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
	d0 = Fn1916(m, d)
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
	Fn1760(m, al)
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
	BO = Fn1915(m, aY, BN, b+312, b+296, b+304, sw)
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
	Fn1760(m, d2)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn1760(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	sD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < sD {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = sD + 1
hl:
	d4 = Fn1916(m, d)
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
	Fn1760(m, J)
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
	Fn1760(m, sJ)
	a = m.M
	Fn1760(m, sL)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s4 + 14935
	B4 = m.G4
	B5 = *(*int32)(unsafe.Add(a, uint32(B4)))
	B6 = m.Env.PyErr_Format(m, B5, s4+104551, b+112)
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
	a3 = Fn1917(m, a2, B8, b+312, b+308)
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
	Ca = Fn1915(m, a3, B9, b+316, b+300, b+304, s8)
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
	Fn1760(m, iy)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn1760(m, iy)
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
	d5 = Fn1916(m, d)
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
	Fn1760(m, am)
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
	Cg = Fn1915(m, a3, Cf, b+316, b+300, b+304, s8)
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
	Fn1760(m, d6)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn1760(m, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	tf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < tf {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = tf + 1
hz:
	d9 = Fn1916(m, d)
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
	Fn1760(m, K)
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
	Fn1760(m, tl)
	a = m.M
	Fn1760(m, tn)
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
	ut = 104795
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
func Fn2828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, He, b, o4, o5, o6, Hf, jw, Hg, e1, o7, o8, Hh, Hi, Hj, o9 int32
	var jx, f2, Hk, Hl, jy, jz, pa, pb, jA, jB, jC, pc, pd, f3, f4, pe int32
	var Hm, Hn, Ho, f5, pf, pg, jD, ph, pi, pj, aq, jE, E, jF, pk, Hp int32
	var jG, Hq, e2, pl, pm, Hr, Hs, Ht, pn, jH, f6, Hu, po, Hv, pp, Hw int32
	var Hx, jI, pq, jJ, pr, ps, jK, Hy, Hz, jL, jM, pt, pu, jN, jO, jP int32
	var pv, pw, f7, f8, HA, HB, HC, f9, px, py, pz, jQ, pA, pB, a3, ga int32
	var gb, H, pC, HD, pD, HE, pE, HF, HG, bB, pF, pG, HH, pH, HI, HJ int32
	var pI, HK, gc, pJ, pK, jR, pL, pM, e3, jS, HL, pN, pO, bC, HM, pP int32
	var pQ, HN, HO, pR, J, pS, HP, pT, pU, pV, bD, pW, pX, pY, gd, HQ int32
	var jT, pZ, HR, jU, jV, p0, p1, jW, jX, jY, p2, p3, ge, gf, p4, HS int32
	var HT, HU, gg, p5, p6, jZ, p7, p8, p9, gh, qa, qb, j0, qc, qd, qe int32
	var a4, bk, qf, e4, HV, j1, bE, HW, qg, j2, qh, j3, qi, HX, e5, aw int32
	var ax, HY, qj, HZ, qk, H0, H1, bF, gi, ql, H2, qm, H3, e6, qn, H4 int32
	var qo, H5, H6, H7, gj, qp, qq, j4, qr, qs, j5, qt, qu, qv, j6, H8 int32
	var qw, qx, bG, H9, qy, qz, Ia, Ib, qA, Ic, Id, j7, qB, qC, ag, qD int32
	var Ie, qE, qF, qG, bH, qH, qI, qJ, gk, If, j8, qK, Ig, j9, ka, qL int32
	var qM, kb, kc, kd, qN, qO, gl, gm, qP, Ih, Ii, Ij, gn, qQ, qR, ke int32
	var qS, qT, qU, qV, kf, qW, qX, e7, Ik, kg, bI, Il, qY, kh, qZ, ki int32
	var q0, Im, bl, e8, bm, bf, q1, In, q2, Io, Ip, e9, gp, Iq, Ir, kj int32
	var kk, q3, q4, kl, km, kn, q5, q6, gq, gr, Is, It, Iu, Iv, q7, ko int32
	var q8, q9, ar, kp, ra, rb, rc, rd, Y, re, Iw, rf, rg, rh, d, Ix int32
	var Iy, bn, kq, Iz, IA, IB, IC, ri, rj, ID, rk, gs, rl, rm, rn, IE int32
	var ro, kr, IF, rp, IG, IH, gt, rq, II, IJ, rr, ks, kt, rs, rt, fa int32
	var ru, IK, IL, fb, gu, IM, IN, ku, kv, rv, rw, kw, kx, ky, rx, ry int32
	var gv, gw, IO, kz, IP, IQ, fc, rz, IR, rA, IS, IT, IU, kA, rB, rC int32
	var kB, rD, rE, rF, rG, kC, kD, rH, rI, rJ, cY, rK, IV, IW, fd, IX int32
	var IY, kE, kF, rL, rM, kG, kH, kI, rN, rO, gx, gy, IZ, I0, I1, I2 int32
	var I3, I4, kJ, rP, rQ, rR, rS, gz, I5, I6, I7, I8, cZ, I9, Ja, Jb int32
	var Jc, Jd, Je, gA, rT, rU, rV, Jf, rW, Jg, Jh, Ji, Jj, Jk, a5, Jl int32
	var rX, Jm, rY, Jn, Jo, bJ, kK, rZ, Jp, r0, kL, Jq, Jr, Js, Jt, kM int32
	var r1, r2, r3, r4, Ju, Jv, fe, r5, Jw, Jx, Jy, ff, Jz, JA, kN, kO int32
	var r6, r7, kP, kQ, kR, r8, r9, gB, gC, sa, JB, JC, JD, JE, kS, sb int32
	var sc, sd, gD, se, sf, kT, sg, sh, si, fg, JF, sj, JG, sk, JH, JI int32
	var c0, sl, JJ, sm, JK, sn, JL, JM, gE, JN, JO, fh, so, JP, sp, JQ int32
	var JR, JS, JT, kU, sq, sr, kV, ss, st, kW, su, sv, F, K, sw, JU int32
	var sx, JV, sy, JW, JX, g, sz, T, G, W, gF, JY, JZ, fi, J0, sA int32
	var J1, sB, J2, J3, kX, kY, sC, sD, kZ, J4, J5, k0, k1, sE, sF, k2 int32
	var k3, k4, sG, sH, gG, gH, J6, J7, J8, fj, sI, J9, sJ, Ka, Kb, Kc int32
	var k5, sK, sL, k6, sM, sN, c, sO, sP, Kd, sQ, Ke, sR, Kf, Kg, gI int32
	var sS, Kh, k7, Ki, Kj, Kk, Kl, k8, sT, sU, sV, gJ, sW, sX, sY, Km int32
	var sZ, Kn, s0, Ko, Kp, c1, s1, s2, Kq, s3, Kr, s4, Ks, Kt, k9, la int32
	var s5, s6, Ku, c2, Kv, Kw, Kx, s7, s8, Ky, s9, gK, ta, tb, gL, tc int32
	var Kz, KA, fk, lb, KB, KC, lc, ld, td, te, le, lf, lg, tf, tg, gM int32
	var gN, KD, KE, KF, fl, th, KG, ti, KH, KI, KJ, lh, tj, tk, li, tl int32
	var tm, tn, gO, gP, to, tp, tq, I, gQ, tr, KK, KL, fm, KM, ts, KN int32
	var tt, KO, KP, lj, lk, tu, tv, tw, KQ, tx, KR, ty, KS, KT, ll, lm int32
	var KU, KV, ln, lo, tz, tA, lp, lq, lr, tB, tC, gR, gS, KW, KX, KY int32
	var fn, tD, KZ, tE, K0, K1, K2, ls, tF, tG, lt, tH, tI, lu, tJ, tK int32
	var U, K3, fo, K4, K5, K6, K7, K8, K9, La, tL, lv, tM, Lb, c3, tN int32
	var Lc, Ld, bo, Le, tO, Lf, tP, Lg, Lh, bg, tQ, tR, Li, Lj, lw, fp int32
	var tS, tT, lx, ly, tU, tV, gT, gU, bK, Lk, Ll, Lm, tW, tX, tY, tZ int32
	var lz, t0, t1, gV, c4, Ln, Lo, Lp, t2, t3, Lq, Lr, Ls, Lt, Lu, Lv int32
	var c5, t4, Lw, Lx, Ly, ab, c6, Lz, LA, LB, L, ak, lA, LC, t5, LD int32
	var LE, LF, LG, LH, LI, t6, t7, t8, t9, al, LJ, ua, bL, Z, ac, ah int32
	var ai, ub, ay, LK, LL, LM, bh, uc, lB, ud, LN, LO, fq, LP, ue, LQ int32
	var uf, LR, LS, bM, lC, ug, uh, LT, LU, fr, ui, LV, uj, LW, LX, LY int32
	var LZ, uk, ul, lD, um, un, uo, h, up, fs, L0, L2, bi, L9, uq, Ma int32
	var ur, Mb, Mc, lE, Md, Me, lF, ft, us, ut, lG, lH, uu, uv, bN, gW int32
	var gX, Mf, Mg, Mh, Mi, lI, uw, ux, uy, uz, lJ, Mj, uA, Mk, uB, Ml int32
	var Mm, uC, uD, uE, lK, uF, uG, fu, uH, Mn, uI, Mo, uJ, Mp, Mq, bO int32
	var uK, Mr, Ms, uL, uM, uN, lL, uO, Mt, uP, Mu, uQ, Mv, Mw, bP, uR int32
	var Mx, My, uS, uT, uU, Mz, MA, gY, uV, uW, lM, c7, uX, MB, uY, MC int32
	var uZ, MD, ME, gZ, lN, c8, MF, MG, u0, lO, u1, u2, MH, MI, MJ, u3 int32
	var MK, u4, ML, MM, bQ, u5, u6, MN, u7, u8, g0, MO, u9, MP, va, MQ int32
	var MR, vb, vc, g1, lP, vd, ve, MS, MT, vf, MU, vg, MV, vh, MW, MX int32
	var lQ, lR, MY, MZ, lS, fv, vi, vj, lT, lU, lV, vk, vl, g2, fw, g3 int32
	var M0, M1, M2, lW, vm, vn, lX, vo, vp, fx, g4, vq, vr, vs, M3, fy int32
	var vt, M4, vu, M5, M6, M7, M8, lY, vv, vw, vx, vy, vz, M9, lZ, vA int32
	var vB, Na, l3, vC, vD, g5, Nb, l4, vE, vF, l5, vG, vH, vI, Nc, Nd int32
	var Ne, vJ, g6, l6, vK, vL, l7, fz, fA, a6, Nf, Ng, fB, vM, g7, Nh int32
	var Ni, fC, Nj, vN, Nk, vO, Nl, Nm, l8, l9, vP, vQ, vR, ma, vS, vT int32
	var mb, vU, vV, vW, vX, Nn, c9, No, Np, Nq, as, vY, Nr, g8, vZ, v0 int32
	var Ns, Nt, Nu, g9, v1, Nv, v2, Nw, v3, Nx, Ny, ha, v4, mc, Nz, fD int32
	var v5, NA, NB, NC, md, bR, me, v6, v7, v8, mf, v9, wa, mg, wb, wc int32
	var wd, we, ND, da, NE, NF, NG, a7, wf, NH, hb, wg, wh, wi, mh, hc int32
	var NI, wj, NJ, NK, NL, NM, NN, NO, wk, wl, hd, he, hf, hg, wm, wn int32
	var wo, wp, wq, wr, ws, mi, wt, wu, wv, ww, wx, wy, mj, NP, NQ, mk int32
	var ml, wz, wA, mm, mn, mo, wB, wC, hh, hi, NR, NS, NT, NU, NV, NW int32
	var NX, mp, wD, wE, mq, wF, wG, wH, hj, wI, wJ, wK, at, au, NY, mr int32
	var wL, NZ, N0, az, N1, wM, N2, wN, N3, N4, fE, N5, N6, N7, ms, mt int32
	var wO, wP, mu, mv, mw, wQ, wR, hk, hl, N8, N9, Oa, Ob, hm, mx, wS int32
	var wT, wU, aA, Oc, wV, Od, Oe, wW, wX, my, wY, Of, mz, mA, wZ, Og int32
	var w0, mB, w1, w2, fF, Oh, Oi, Oj, Ok, mC, Ol, w3, w4, Om, On, Oo int32
	var mD, w5, mE, w6, mF, w7, mG, w8, w9, Op, ao, mH, xa, xb, xc, Oq int32
	var hn, xd, Or, xe, Os, xf, Ot, xg, Ou, Ov, Ow, xh, xi, xj, aj, fG int32
	var ap, am, Ox, Oy, Oz, xk, OA, xl, OB, xm, xn, xo, xp, xq, OC, OD int32
	var xr, xs, xt, OE, OF, OG, xu, OH, mI, xv, OI, OJ, fH, xw, xx, xy int32
	var fI, xz, xA, xB, ho, OK, OL, fJ, OM, xC, ON, xD, OO, xE, OP, OQ int32
	var mJ, OR, mK, xF, xG, mL, OS, OT, mM, mN, xH, xI, mO, mP, mQ, xJ int32
	var xK, hp, hq, OU, OV, OW, OX, mR, xL, xM, mS, bS, OY, OZ, O0, O1 int32
	var O2, xN, xO, O3, hr, O4, xP, hs, xQ, xR, O5, O6, mT, xS, O7, O8 int32
	var fK, xT, xU, xV, mU, O9, Pa, Pb, mV, bp, Pc, Pd, mW, fL, xW, xX int32
	var mX, mY, xY, xZ, bT, ht, hu, Pe, Pf, Pg, x0, x1, x2, x3, Ph, Pi int32
	var mZ, Pj, Pk, Pl, Pm, m0, x4, x5, x6, Pn, hv, Po, x7, Pp, x8, Pq int32
	var f, V, Pr, Ps, Pt, Pu, x9, ya, yb, m1, Pv, Pw, fM, Px, yc, Py int32
	var yd, Pz, PA, aB, m2, ye, yf, yg, PB, yh, PC, yi, PD, PE, hw, m3 int32
	var yj, PF, hx, yk, PG, PH, PI, yl, m4, ym, yn, yo, m5, yp, PJ, PK int32
	var PL, yq, yr, ys, yt, m6, yu, yv, PM, PN, m7, fN, yw, yx, m8, m9 int32
	var yy, yz, hy, bU, hz, PO, PP, PQ, PR, PS, PT, na, yA, yB, yC, yD int32
	var yE, hA, yF, yG, PU, yH, PV, yI, PW, PX, db, nb, PY, yJ, PZ, yK int32
	var P0, P1, e, nc, yL, yM, hB, yN, yO, P2, yP, P3, P4, yQ, hC, yR int32
	var P5, P6, yS, nd, yT, yU, yV, yW, P7, yX, yY, yZ, hD, P8, P9, y0 int32
	var Qa, Qb, fO, hE, Qc, y1, Qd, y2, Qe, y3, Qf, ne, nf, y4, y5, y6 int32
	var Qg, y7, Qh, y8, Qi, Qj, hF, y9, Qk, hG, za, Ql, Qm, Qn, zb, ng int32
	var zc, zd, ze, nh, zf, Qo, Qp, Qq, zg, zh, zi, zj, ni, zk, zl, zm int32
	var Qr, Qs, zn, nj, Qt, Qu, nk, fP, zo, zp, nl, nm, nn, zq, zr, dc int32
	var hH, hI, Qv, Qw, Qx, bq, zs, Qy, Qz, no, zt, zu, np, zv, zw, zx int32
	var zy, zz, nq, zA, zB, zC, hJ, zD, zE, hK, QA, QB, br, fQ, QC, zF int32
	var QD, zG, QE, QF, nr, zH, zI, ns, QG, QH, nt, nu, zJ, zK, nv, nw int32
	var nx, zL, zM, hL, hM, QI, QJ, QK, QL, ny, zN, zO, nz, bV, QM, QN int32
	var QO, QP, zP, zQ, QQ, hN, zR, zS, zT, nA, QR, QS, zU, hO, QT, QU int32
	var fR, hP, QV, zV, QW, zW, QX, QY, a8, nB, zX, zY, zZ, QZ, z0, Q0 int32
	var z1, Q1, Q2, hQ, nC, Q3, hR, z2, Q4, Q5, Q6, z3, nD, z4, z5, z6 int32
	var nE, z7, Q7, Q8, Q9, z8, z9, Aa, Ab, nF, Ac, Ad, hS, Ra, Rb, Ae int32
	var Rc, Rd, nG, dd, Af, Ag, nH, nI, Ah, Ai, bW, hT, hU, Re, Rf, Rg int32
	var Rh, bX, Aj, Ri, Rj, nJ, Ak, Al, nK, Am, An, Ao, Ap, Aq, Ar, As int32
	var hV, At, Au, Av, Aw, Ax, aa, nL, Ay, Rk, Rl, bs, Rm, Az, Rn, AA int32
	var Ro, Rp, nM, AB, AC, fS, aC, AD, Rq, AE, Rr, AF, Rs, Rt, fT, nN int32
	var Ru, AG, Rv, Rw, Rx, nO, Ry, Rz, AH, nP, AI, AJ, AK, RA, RB, RC int32
	var hW, AL, RD, RE, RF, hX, AM, RG, AN, RH, AO, RI, RJ, de, RK, RL int32
	var RM, AP, RN, RO, AQ, AR, AS, RP, nQ, AT, AU, AV, nR, RQ, RR, df int32
	var nS, AW, AX, nT, nU, nV, AY, AZ, fU, hY, hZ, RS, fV, A0, RT, A1 int32
	var RU, RV, A2, A3, nW, A4, A5, A6, nX, A7, A8, bt, A9, Ba, RW, Bb int32
	var RX, Bc, RY, RZ, av, nY, nZ, Bd, n0, R0, R1, Be, Bf, n1, Bg, Bh int32
	var Bi, R2, n2, Bj, R3, n3, R4, R5, R6, R7, n4, Bk, Bl, Bm, dg, n5 int32
	var R8, R9, Bn, Sa, Bo, Sb, Bp, Sc, Sd, bj, Bq, Br, Se, Sf, dh, Bs int32
	var Bt, n6, Bu, Bv, Bw, n7, Sg, Sh, n8, n9, Bx, By, oa, ob, oc, Bz int32
	var BA, h0, h1, Si, Sj, Sk, Sl, Sm, Sn, BB, BC, od, BD, BE, BF, di int32
	var BG, BH, BI, So, BJ, Sp, BK, Sq, Sr, a9, BL, BM, BN, Ss, BO, St int32
	var Su, BP, Sv, Sw, BQ, BR, oe, of, og, BS, BT, Sx, Sy, Sz, fW, SA int32
	var SB, fX, BU, BV, BW, BX, BY, BZ, h2, oh, ba, bb, h3, h4, B0, bY int32
	var bZ, B1, B2, B3, B4, B5, oi, h5, h6, h7, h8, B6, b0, b1, b2, b3 int32
	var b4, b5, oj, ok, ol, om, on, oo, op, oq, or, B7, B8, B9, Ca, bu int32
	var bv, bw, bx, by, bz, Cb, os, ot, Cc, Cd, SC, Ce, SD, SE, SF, SG int32
	var SH, ou, SI, h9, ia, ov, ow, ox, Cf, Cg, Ch, Ci, Cj, Ck, ib, oy int32
	var oz, oA, oB, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs, Ct, dj, ic, Cu, Cv int32
	var Cw, Cx, Cy, b6, oC, oD, Cz, CA, fY, fZ, CB, CC, CD, CE, CF, CG int32
	var CH, CI, CJ, CK, CL, CM, CN, CO, CP, CQ, b7, oE, oF, oG, oH, CR int32
	var oI, oJ, CS, CT, CU, CV, CW, CX, CY, CZ, C0, C1, C2, C3, b8, C4 int32
	var C5, C6, C7, C8, C9, Da, Db, Dc, Dd, De, Df, Dg, Dh, Di, Dj, bc int32
	var Dk, Dl, Dm, Dn, Do, Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, Dx, Dy, Dz int32
	var DA, DB, oK, DC, DD, id, DE, DF, DG, DH, DI, DJ, an, DK, DL, ad int32
	var i, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, O, P, Q, SJ, b9, SK, SL, SM, SN, SO, DM int32
	var SP, oL, SQ, oM, ie, bd, DN, DO, oN, DP, DQ, DR, SR, SS, ST, SU int32
	var SV, oO, DS, DT, DU, SW, SX, SY, oP, SZ, S0, S1, S2, oQ, S3, S4 int32
	var S5, S6, S7, S8, ig, DV, DW, S9, DX, DY, DZ, D0, D1, D2, ae, dk int32
	var dl, D3, D4, D5, D6, D7, D8, D9, Ea, Eb, Ec, Ed, Ee, af, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, f0, Ta, bA, Tb, Tc, Td, Te, Tf, Ef, Tg int32
	var oR, Th, oS, be, Eg, Eh, oT, Ei, Ej, Ek, Ti, Tj, Tk, Tl, Tm, oU int32
	var El, Em, En, Tn, To, Tp, oV, Tq, Tr, oW, Ts, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, Tt, Eo, Tu, Ep, Tv, Tw, Tx, Eq, Ty, Tz, TA, TB, dK int32
	var Er, Es, TC, Et, TD, Eu, Ev, R, ih, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, Ew, ii, Ex, Ey, Ez, EA, EB, EC, TE, TF, ij, ED, EE, EF, EG int32
	var TG, EH, TH, EI, TI, TJ, TK, EJ, TL, TM, TN, TO, d9, EK, EL, EM int32
	var EN, f1, oX, oY, S, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, ik, EO int32
	var EP, EQ, il, ER, ES, ET, im, EU, EV, EW, in, EX, EY, io, EZ, E0 int32
	var E1, ip, E2, E3, E4, E5, TP, ea, TQ, iq, TR, E6, TS, TT, TU, E7 int32
	var TV, TW, TX, TY, a2, E8, E9, oZ, Fa, Fb, Fc, TZ, T1, T2, T3, T4 int32
	var o0, Fd, Fe, T5, T6, T7, o1, ir, Ff, Fg, Fh, Fi, Fj, Fk, is, Fl int32
	var Fm, Fn, Fo, it, Fp, Fq, Fr, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA int32
	var FB, FC, FD, FE, FF, FG, FH, FI, FJ, FK, FL, FM, FN, FO, FP, FQ int32
	var FR, FS, FT, FU, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, FV, FW, FX int32
	var iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ int32
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, FY, iX, FZ int32
	var F0, F1, F2, F3, F4, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, cX, N int32
	var iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd int32
	var je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, F5, F6, jr int32
	var F7, F8, js, F9, Ga, jt, Gb, Gc, ju, Gd, Ge, jv, Gf, Gg, Gh, o2 int32
	var eA, eB, o3, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, Gi, Gj, Gk, Gl int32
	var Gm, Gn, Go, Gp, Gq, Gr, Gs, Gt, Gu, Gv, Gw, Gx, Gy, Gz, GA, GB int32
	var GC, GD, GE, GF, GG, GH, GI, GJ, GK, GL, GM, GN, GO, GP, GQ, GR int32
	var GS, GT, GU, GV, GW, GX, GY, GZ, G2, G3, G6, G7, G8, G9, Ha, Hb int32
	var Hc, Hd int32
	_, _, _, _, _ = LF, Ok, Oo, Rx, SH
	X = 0
	He = m.G0
	b = He - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = X
	o4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o4 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o4 + 1
e0:
	o5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = o5
	o6 = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[29])))
	jw = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[30])))
	Hg = *(*int32)(unsafe.Add(a, uint32(jw)+12))
	e1 = m.Env.X_PyDict_GetItem_KnownHash(m, Hf, jw, Hg)
	a = m.M
	if e1 == o5 {
		goto e1
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < o7 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = o7 + 1
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e1
	f2 = e1
e3:
	Hk = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	Hl = m.G22
	if Hk == Hl {
		goto e4
	}
	f3 = b + 132
	f4 = -2147483648
y:
	pe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = pe
	Hm = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Hm
	Hn = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Ho = Fn2447(m, Hn, f3, f4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Ho
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if f5 == pe {
		goto z
	}
	pf = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < pf {
		goto z
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = pg
	if pg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ph = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < ph {
		goto bp
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = pi
	if pi != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
bp:
	pj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = pj
	aq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if aq != 0 {
		goto e5
	}
	jE = pj
bq:
	E = 0
	iY = l1
	iZ = E
	i0 = jE
	i1 = E
	i2 = E
	i3 = 1500
	i4 = E
	i5 = E
	i6 = E
	i7 = E
	i8 = E
	i9 = E
	ja = E
	jb = E
	jc = E
	jd = E
	je = E
	jf = E
	jg = E
	jh = E
	ji = E
	jj = E
	jk = E
	jl = E
	jm = E
	jn = E
	jo = E
	jp = E
A:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if jq == 0 {
		goto B
	}
	F5 = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < F5 {
		goto B
	}
	F6 = F5 + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = F6
	if F6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
B:
	jr = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if jr == 0 {
		goto C
	}
	F7 = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < F7 {
		goto C
	}
	F8 = F7 + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = F8
	if F8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
C:
	js = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if js == 0 {
		goto D
	}
	F9 = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < F9 {
		goto D
	}
	Ga = F9 + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = Ga
	if Ga != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
D:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if jt == 0 {
		goto E
	}
	Gb = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < Gb {
		goto E
	}
	Gc = Gb + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = Gc
	if Gc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
E:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ju == 0 {
		goto F
	}
	Gd = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < Gd {
		goto F
	}
	Ge = Gd + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = Ge
	if Ge != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
F:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if jv == 0 {
		goto G
	}
	Gf = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < Gf {
		goto G
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = Gg
	if Gg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
G:
	Gh = m.G1
	Fn2460(m, Gh+61173, i3, Gh+2690)
	a = m.M
	o2 = 0
	eA = iY
	eB = iZ
	o3 = b
	eC = i0
	eD = i1
	eE = i2
	eF = i4
	eG = i5
	eH = i6
	eI = i7
	eJ = i8
	eK = i9
	eL = ja
	eM = jb
	eN = jc
	eO = jd
	eP = je
	eQ = jf
	eR = jg
	eS = jh
	eT = ji
	eU = jj
	eV = jk
	eW = jl
	eX = jm
	eY = jn
	eZ = jo
	e0 = jp
br:
	if eE == 0 {
		goto H
	}
	Gi = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < Gi {
		goto H
	}
	Gj = Gi + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = Gj
	if Gj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
H:
	if eD == 0 {
		goto I
	}
	Gk = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < Gk {
		goto I
	}
	Gl = Gk + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = Gl
	if Gl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
I:
	if e0 == 0 {
		goto J
	}
	Gm = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < Gm {
		goto J
	}
	Gn = Gm + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = Gn
	if Gn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
J:
	if eZ == 0 {
		goto K
	}
	Go = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < Go {
		goto K
	}
	Gp = Go + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = Gp
	if Gp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
K:
	if eB == 0 {
		goto L
	}
	Gq = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < Gq {
		goto L
	}
	Gr = Gq + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = Gr
	if Gr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
L:
	if eY == 0 {
		goto M
	}
	Gs = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < Gs {
		goto M
	}
	Gt = Gs + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = Gt
	if Gt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
M:
	if eX == 0 {
		goto N
	}
	Gu = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < Gu {
		goto N
	}
	Gv = Gu + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = Gv
	if Gv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
N:
	if eW == 0 {
		goto O
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < Gw {
		goto O
	}
	Gx = Gw + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = Gx
	if Gx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
O:
	if eV == 0 {
		goto P
	}
	Gy = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < Gy {
		goto P
	}
	Gz = Gy + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = Gz
	if Gz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
P:
	if eU == 0 {
		goto Q
	}
	GA = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < GA {
		goto Q
	}
	GB = GA + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = GB
	if GB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
Q:
	if eT == 0 {
		goto R
	}
	GC = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < GC {
		goto R
	}
	GD = GC + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = GD
	if GD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
R:
	if eS == 0 {
		goto S
	}
	GE = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < GE {
		goto S
	}
	GF = GE + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = GF
	if GF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
S:
	if eR == 0 {
		goto T
	}
	GG = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < GG {
		goto T
	}
	GH = GG + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = GH
	if GH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
T:
	if eQ == 0 {
		goto U
	}
	GI = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < GI {
		goto U
	}
	GJ = GI + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = GJ
	if GJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
U:
	if eP == 0 {
		goto V
	}
	GK = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < GK {
		goto V
	}
	GL = GK + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = GL
	if GL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
V:
	if eO == 0 {
		goto W
	}
	GM = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < GM {
		goto W
	}
	GN = GM + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = GN
	if GN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
W:
	if eN == 0 {
		goto X
	}
	GO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < GO {
		goto X
	}
	GP = GO + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = GP
	if GP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
X:
	if eM == 0 {
		goto Y
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < GQ {
		goto Y
	}
	GR = GQ + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = GR
	if GR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
Y:
	if eL == 0 {
		goto Z
	}
	GS = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < GS {
		goto Z
	}
	GT = GS + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = GT
	if GT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
Z:
	if eK == 0 {
		goto aa
	}
	GU = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < GU {
		goto aa
	}
	GV = GU + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = GV
	if GV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
aa:
	if eJ == 0 {
		goto ab
	}
	GW = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < GW {
		goto ab
	}
	GX = GW + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = GX
	if GX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
ab:
	if eI == 0 {
		goto ac
	}
	GY = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < GY {
		goto ac
	}
	GZ = GY + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = GZ
	if GZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
ac:
	if eH == 0 {
		goto ad
	}
	G2 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < G2 {
		goto ad
	}
	G3 = G2 + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = G3
	if G3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
ad:
	if eG == 0 {
		goto ae
	}
	G6 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < G6 {
		goto ae
	}
	G7 = G6 + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = G7
	if G7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
ae:
	if eF == 0 {
		goto af
	}
	G8 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < G8 {
		goto af
	}
	G9 = G8 + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = G9
	if G9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
af:
	if eC == 0 {
		goto ag
	}
	Ha = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < Ha {
		goto ag
	}
	Hb = Ha + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = Hb
	if Hb != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
ag:
	if eA == 0 {
		goto ah
	}
	Hc = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < Hc {
		goto ah
	}
	Hd = Hc + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = Hd
	if Hd != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
ah:
	m.G0 = o3 + 256
	return o2
e5:
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jF
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = jF
	pk = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[29])))
	jG = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[31])))
	Hq = *(*int32)(unsafe.Add(a, uint32(jG)+12))
	e2 = m.Env.X_PyDict_GetItem_KnownHash(m, Hp, jG, Hq)
	a = m.M
	if e2 == jF {
		goto e6
	}
	pl = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < pl {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = pl + 1
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e2
	f6 = e2
e8:
	Hu = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[32])))
	Hv = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(Hv)+72))
	if pp == 0 {
		goto e9
	}
	Hw = m.T0[pp].(func(*base.Module, int32, int32) int32)(m, f6, po)
	a = m.M
	jI = Hw
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = jI
	pq = 1502
	if jI != 0 {
		goto fb
	}
	ga = 0
	gb = pq
ai:
	H = 0
	iY = l1
	iZ = H
	i0 = ga
	i1 = H
	i2 = aq
	i3 = gb
	i4 = H
	i5 = H
	i6 = H
	i7 = H
	i8 = H
	i9 = H
	ja = H
	jb = H
	jc = H
	jd = H
	je = H
	jf = H
	jg = H
	jh = H
	ji = H
	jj = H
	jk = H
	jl = H
	jm = H
	jn = H
	jo = H
	jp = H
	goto A
e1:
	o8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o8 == 0 {
		goto bs
	}
	Hh = m.G17
	Hi = *(*int32)(unsafe.Add(a, uint32(Hh)))
	Hj = m.Env.PyErr_GivenExceptionMatches(m, o8, Hi)
	a = m.M
	if Hj != 0 {
		goto fc
	}
	o9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = o9
	jE = o9
	goto bq
bs:
	jx = Fn2463(m, jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jx
	if jx != 0 {
		f2 = jx
		goto e3
	}
	jE = 0
	goto bq
fc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bs
e4:
	jy = *(*int32)(unsafe.Add(a, uint32(f2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(f2)+8))
	pa = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < pa {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(jy))) = pa + 1
fd:
	pb = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < pb {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(jz))) = pb + 1
fe:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jz
	jB = 1
	jC = b + 128
	pc = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < pc {
		f3 = jC
		f4 = jB
		goto y
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = pd
	if pd != 0 {
		f3 = jC
		f4 = jB
		goto y
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
	f3 = jC
	f4 = jB
	goto y
ff:
	pC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = pC
	HD = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[33])))
	HE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pE = *(*int32)(unsafe.Add(a, uint32(HE)+72))
	if pE == pC {
		goto fg
	}
	HF = m.T0[pE].(func(*base.Module, int32, int32) int32)(m, l0, pD)
	a = m.M
	bB = HF
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bB
	pF = 1504
	if bB != 0 {
		goto fi
	}
	cX = 0
e:
	N = 0
	iY = l1
	iZ = N
	i0 = cX
	i1 = a3
	i2 = aq
	i3 = pF
	i4 = N
	i5 = N
	i6 = N
	i7 = N
	i8 = N
	i9 = N
	ja = N
	jb = N
	jc = N
	jd = N
	je = N
	jf = N
	jg = N
	jh = N
	ji = N
	jj = N
	jk = N
	jl = N
	jm = N
	jn = N
	jo = N
	jp = N
	goto A
e6:
	pm = m.Env.PyErr_Occurred(m)
	a = m.M
	if pm == 0 {
		goto bt
	}
	Hr = m.G17
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)))
	Ht = m.Env.PyErr_GivenExceptionMatches(m, pm, Hs)
	a = m.M
	if Ht != 0 {
		goto fj
	}
	pn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = pn
	ga = pn
	gb = 1502
	goto ai
bt:
	jH = Fn2463(m, jG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jH
	if jH != 0 {
		f6 = jH
		goto e8
	}
	ga = 0
	gb = 1502
	goto ai
fj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
e9:
	Hx = m.Env.PyObject_GetAttr(m, f6, po)
	a = m.M
	jI = Hx
	goto fa
fb:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	pr = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < pr {
		goto bu
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = ps
	if ps != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	jK = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Hy = *(*int32)(unsafe.Add(a, uint32(jK)+4))
	Hz = m.G22
	if Hy == Hz {
		goto fk
	}
	f7 = b + 132
	f8 = -2147483646
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l1
	HA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = HA
	HB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	HC = Fn2447(m, HB, f7, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = HC
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if f9 == 0 {
		goto ak
	}
	px = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < px {
		goto ak
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = py
	if py != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
ak:
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = pz
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	pA = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < pA {
		goto bv
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = pB
	if pB != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if a3 != 0 {
		goto ff
	}
	ga = pz
	gb = pq
	goto ai
fk:
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(jK)+8))
	pt = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < pt {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(jL))) = pt + 1
fl:
	pu = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < pu {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(jM))) = pu + 1
fm:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = jM
	jO = 3
	jP = b + 128
	pv = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < pv {
		f7 = jP
		f8 = jO
		goto aj
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = pw
	if pw != 0 {
		f7 = jP
		f8 = jO
		goto aj
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
	f7 = jP
	f8 = jO
	goto aj
fg:
	HG = m.Env.PyObject_GetAttr(m, l0, pD)
	a = m.M
	bB = HG
	goto fh
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bB
	pG = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < pG {
		pH = bB
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = pG + 1
	HH = *(*int32)(unsafe.Add(a, uint32(b)+240))
	pH = HH
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = pH
	HI = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[34])))
	pI = 0
	HK = m.Env.PyObject_VectorcallMethod(m, HJ, b+128, int32(-2147483646), pI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = HK
	gc = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if gc == pI {
		goto al
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < pJ {
		goto al
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = pK
	if pK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	jR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	pL = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < pL {
		goto bw
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = pM
	if pM != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
bw:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e3
	jS = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if jS == e3 {
		cX = e3
		goto e
	}
	HL = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(jS)+4))
	pO = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[35])))
	bC = m.Env.X_PyType_Lookup(m, pN, pO)
	a = m.M
	if bC == 0 {
		goto fo
	}
	HM = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	pP = *(*int32)(unsafe.Add(a, uint32(HM)+136))
	if pP != 0 {
		goto fp
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < pQ {
		J = bC
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = pQ + 1
	J = bC
bx:
	pS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = pS
	HP = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(b)+252))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+4))
	pV = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[36])))
	bD = m.Env.X_PyType_Lookup(m, pU, pV)
	a = m.M
	if bD == pS {
		goto fq
	}
	pW = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+136))
	if pX != 0 {
		goto fr
	}
	pY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < pY {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = pY + 1
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bD
	jT = bD
	pZ = pW
ft:
	HR = m.G22
	if pZ == HR {
		goto fu
	}
	ge = b + 132
	gf = -2147483648
am:
	p4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p4
	HS = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = HS
	HT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	HU = Fn2447(m, HT, ge, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = HU
	gg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if gg == p4 {
		goto an
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < p5 {
		goto an
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = p6
	if p6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	p7 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < p7 {
		goto by
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = p8
	if p8 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
by:
	p9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = p9
	gh = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if gh == p9 {
		goto ao
	}
	qa = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < qa {
		goto bz
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = qb
	if qb != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	qc = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < qc {
		goto bA
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(j0))) = qd
	if qd != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, j0)
	a = m.M
bA:
	qe = 4
	a4 = b + 132
	bk = b + 84
	qf = b + 80 | qe
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	e4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	HV = *(*int32)(unsafe.Add(a, uint32(e4)+92))
	j1 = HV
fv:
	bE = *(*int32)(unsafe.Add(a, uint32(j1)))
	if bE == 0 {
		goto fw
	}
	HW = m.G5
	if bE != HW {
		goto fx
	}
fw:
	qg = *(*int32)(unsafe.Add(a, uint32(j1)+4))
	if qg != 0 {
		j1 = qg
		goto fv
	}
	j2 = 0
	e5 = j2
	aw = j2
	ax = j2
fy:
	HY = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[37])))
	HZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qk = *(*int32)(unsafe.Add(a, uint32(HZ)+72))
	if qk == 0 {
		goto fz
	}
	H0 = m.T0[qk].(func(*base.Module, int32, int32) int32)(m, l0, qj)
	a = m.M
	bF = H0
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bF
	gi = 0
	if bF == gi {
		f1 = gi
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bF
	ql = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ql {
		qm = bF
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ql + 1
	H2 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	qm = H2
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = qm
	H3 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = e6
	if e6 == 0 {
		f1 = gi
		goto j
	}
	qn = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < qn {
		qo = e6
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = qn + 1
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	qo = H4
fC:
	H5 = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[39])))
	H7 = m.Env.PyObject_VectorcallMethod(m, H6, b+128, int32(-2147483647), qo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = H7
	gj = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if gj == 0 {
		goto ap
	}
	qp = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < qp {
		goto ap
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = qq
	if qq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	qr = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < qr {
		goto bB
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = qs
	if qs != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, j4)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	qt = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < qt {
		goto bC
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = qu
	if qu != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
bC:
	qv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = qv
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if j6 == qv {
		f1 = gi
		goto j
	}
	H8 = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	qx = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[35])))
	bG = m.Env.X_PyType_Lookup(m, qw, qx)
	a = m.M
	if bG == 0 {
		goto fD
	}
	H9 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	qy = *(*int32)(unsafe.Add(a, uint32(H9)+136))
	if qy != 0 {
		goto fE
	}
	qz = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < qz {
		ag = bG
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = qz + 1
	ag = bG
bD:
	qD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = qD
	Ie = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(b)+252))
	qF = *(*int32)(unsafe.Add(a, uint32(qE)+4))
	qG = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[36])))
	bH = m.Env.X_PyType_Lookup(m, qF, qG)
	a = m.M
	if bH == qD {
		goto fF
	}
	qH = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+136))
	if qI != 0 {
		goto fG
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < qJ {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = qJ + 1
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bH
	j8 = bH
	qK = qH
fI:
	Ig = m.G22
	if qK == Ig {
		goto fJ
	}
	gl = -2147483648
	gm = a4
aq:
	qP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = qP
	Ih = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Ih
	Ii = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Ij = Fn2447(m, Ii, gm, gl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Ij
	gn = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if gn == qP {
		goto ar
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < qQ {
		goto ar
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = qR
	if qR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	ke = *(*int32)(unsafe.Add(a, uint32(b)+244))
	qS = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < qS {
		goto bE
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = qT
	if qT != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
bE:
	qU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = qU
	qV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if qV == qU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = qV
	kf = *(*int32)(unsafe.Add(a, uint32(b)+252))
	qW = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < qW {
		goto bF
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = qX
	if qX != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	e7 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Ik = *(*int32)(unsafe.Add(a, uint32(e7)+92))
	kg = Ik
fK:
	bI = *(*int32)(unsafe.Add(a, uint32(kg)))
	if bI == 0 {
		goto fL
	}
	Il = m.G5
	if bI != Il {
		goto fM
	}
fL:
	qY = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	if qY != 0 {
		kg = qY
		goto fK
	}
	kh = 0
	bl = kh
	e8 = kh
	bm = kh
fN:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+244))
	q1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = q1
	In = m.G5
	if bf == In {
		goto fO
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < q2 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = q2 + 1
fP:
	R = 0
	ih = bf
	dL = l1
	dM = R
	dN = R
	dO = R
	dP = R
	dQ = R
	dR = R
	dS = R
	dT = R
	dU = R
	dV = R
	dW = R
	dX = R
	dY = R
	dZ = R
	d0 = R
	d1 = R
	d2 = R
	d3 = R
	d4 = R
	d5 = R
	d6 = R
	d7 = R
	d8 = q1
fQ:
	Ew = *(*int32)(unsafe.Add(a, uint32(e7)+92))
	ii = *(*int32)(unsafe.Add(a, uint32(Ew)))
	*(*int32)(unsafe.Add(a, uint32(Ew))) = e8
	if ii == 0 {
		goto at
	}
	Ex = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < Ex {
		goto at
	}
	Ey = Ex + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = Ey
	if Ey != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
at:
	if bl == 0 {
		goto au
	}
	Ez = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Ez {
		goto au
	}
	EA = Ez + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = EA
	if EA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
au:
	if bm == 0 {
		goto av
	}
	EB = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < EB {
		goto av
	}
	EC = EB + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = EC
	if EC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
av:
	TE = m.G1
	TF = *(*int32)(unsafe.Add(a, uint32(TE)+uint32(_consts[40])))
	ij = Fn2496(m, ag, TF)
	a = m.M
	ED = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ED {
		goto bG
	}
	EE = ED + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = EE
	if EE != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bG:
	if ij == 0 {
		aD = dL
		aE = dM
		aF = dN
		aG = dO
		aH = dP
		aI = dQ
		aJ = dR
		aK = dS
		aL = dT
		aM = dU
		aN = dV
		aO = dW
		aP = dX
		aQ = dY
		aR = dZ
		aS = d0
		aT = d1
		aU = d2
		aV = d3
		aW = d4
		aX = d5
		aY = d6
		aZ = d7
		a0 = bf
		a1 = d8
		goto o
	}
	EF = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < EF {
		goto bH
	}
	EG = EF + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = EG
	if EG != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
bH:
	Fn2774(m, e4, ax, e5, aw)
	a = m.M
	TG = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(TG)+uint32(_consts[40])))
	TH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	EI = *(*int32)(unsafe.Add(a, uint32(TH)+64))
	if EI != 0 {
		goto fR
	}
	TI = m.Env.PyObject_Call(m, J, EH, int32(0))
	a = m.M
	d9 = TI
bI:
	EK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < EK {
		goto bJ
	}
	EL = EK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = EL
	if EL != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bJ:
	if d9 == 0 {
		eb = dL
		ec = dM
		ed = dN
		ee = dO
		ef = dP
		eg = dQ
		eh = dR
		ei = dS
		ej = dT
		ek = dU
		el = dV
		em = dW
		en = dX
		eo = dY
		ep = dZ
		eq = d0
		er = d1
		es = d2
		et = d3
		eu = d4
		ev = d5
		ew = d6
		ex = d7
		ey = bf
		ez = d8
		goto f
	}
	EM = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < EM {
		iu = ih
		iv = dL
		iw = dM
		ix = b
		iy = a3
		iz = aq
		iA = dN
		iB = dO
		iC = dP
		iD = dQ
		iE = dR
		iF = dS
		iG = dT
		iH = dU
		iI = dV
		iJ = dW
		iK = dX
		iL = dY
		iM = dZ
		iN = d0
		iO = d1
		iP = d2
		iQ = d3
		iR = d4
		iS = d5
		iT = d6
		iU = d7
		iV = bf
		iW = d8
		goto p
	}
	EN = EM + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = EN
	if EN != 0 {
		iu = ih
		iv = dL
		iw = dM
		ix = b
		iy = a3
		iz = aq
		iA = dN
		iB = dO
		iC = dP
		iD = dQ
		iE = dR
		iF = dS
		iG = dT
		iH = dU
		iI = dV
		iJ = dW
		iK = dX
		iL = dY
		iM = dZ
		iN = d0
		iO = d1
		iP = d2
		iQ = d3
		iR = d4
		iS = d5
		iT = d6
		iU = d7
		iV = bf
		iW = d8
		goto p
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	o2 = ih
	eA = dL
	eB = dM
	o3 = b
	eC = d8
	eD = a3
	eE = aq
	eF = dN
	eG = dO
	eH = dP
	eI = dQ
	eJ = dR
	eK = dS
	eL = dT
	eM = dU
	eN = dV
	eO = dW
	eP = dX
	eQ = dY
	eR = dZ
	eS = d0
	eT = d1
	eU = d2
	eV = d3
	eW = d4
	eX = d5
	eY = d6
	eZ = d7
	e0 = bf
	goto br
fp:
	pR = m.T0[pP].(func(*base.Module, int32, int32, int32) int32)(m, bC, jS, pN)
	a = m.M
	if pR == 0 {
		cX = e3
		goto e
	}
	J = pR
	goto bx
fo:
	HN = m.G4
	HO = *(*int32)(unsafe.Add(a, uint32(HN)))
	m.Env.PyErr_SetObject(m, HO, pO)
	a = m.M
	cX = e3
	goto e
f:
	iY = eb
	iZ = ec
	i0 = ez
	i1 = a3
	i2 = aq
	i3 = pF
	i4 = ed
	i5 = ee
	i6 = ef
	i7 = eg
	i8 = eh
	i9 = ei
	ja = ej
	jb = ek
	jc = el
	jd = em
	je = en
	jf = eo
	jg = ep
	jh = eq
	ji = er
	jj = es
	jk = et
	jl = eu
	jm = ev
	jn = ew
	jo = ex
	jp = ey
	goto A
q:
	FY = *(*int32)(unsafe.Add(a, uint32(e4)+92))
	iX = *(*int32)(unsafe.Add(a, uint32(FY)))
	*(*int32)(unsafe.Add(a, uint32(FY))) = e5
	if iX == 0 {
		goto aw
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < FZ {
		goto aw
	}
	F0 = FZ + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = F0
	if F0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
aw:
	if ax == 0 {
		goto ax
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < F1 {
		goto ax
	}
	F2 = F1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = F2
	if F2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ax:
	if aw == 0 {
		eb = aD
		ec = aE
		ed = aF
		ee = aG
		ef = aH
		eg = aI
		eh = aJ
		ei = aK
		ej = aL
		ek = aM
		el = aN
		em = aO
		en = aP
		eo = aQ
		ep = aR
		eq = aS
		er = aT
		es = aU
		et = aV
		eu = aW
		ev = aX
		ew = aY
		ex = aZ
		ey = a0
		ez = a1
		goto f
	}
	F3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < F3 {
		eb = aD
		ec = aE
		ed = aF
		ee = aG
		ef = aH
		eg = aI
		eh = aJ
		ei = aK
		ej = aL
		ek = aM
		el = aN
		em = aO
		en = aP
		eo = aQ
		ep = aR
		eq = aS
		er = aT
		es = aU
		et = aV
		eu = aW
		ev = aX
		ew = aY
		ex = aZ
		ey = a0
		ez = a1
		goto f
	}
	F4 = F3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = F4
	if F4 != 0 {
		eb = aD
		ec = aE
		ed = aF
		ee = aG
		ef = aH
		eg = aI
		eh = aJ
		ei = aK
		ej = aL
		ek = aM
		el = aN
		em = aO
		en = aP
		eo = aQ
		ep = aR
		eq = aS
		er = aT
		es = aU
		et = aV
		eu = aW
		ev = aX
		ew = aY
		ex = aZ
		ey = a0
		ez = a1
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	eb = aD
	ec = aE
	ed = aF
	ee = aG
	ef = aH
	eg = aI
	eh = aJ
	ei = aK
	ej = aL
	ek = aM
	el = aN
	em = aO
	en = aP
	eo = aQ
	ep = aR
	eq = aS
	er = aT
	es = aU
	et = aV
	eu = aW
	ev = aX
	ew = aY
	ex = aZ
	ey = a0
	ez = a1
	goto f
p:
	o2 = iu
	eA = iv
	eB = iw
	o3 = ix
	eC = iW
	eD = iy
	eE = iz
	eF = iA
	eG = iB
	eH = iC
	eI = iD
	eJ = iE
	eK = iF
	eL = iG
	eM = iH
	eN = iI
	eO = iJ
	eP = iK
	eQ = iL
	eR = iM
	eS = iN
	eT = iO
	eU = iP
	eV = iQ
	eW = iR
	eX = iS
	eY = iT
	eZ = iU
	e0 = iV
	goto br
g:
	FV = m.G5
	FW = *(*int32)(unsafe.Add(a, uint32(FV)))
	if 1073741823 < FW {
		iu = FV
		iv = cy
		iw = cz
		ix = b
		iy = a3
		iz = aq
		iA = cA
		iB = cB
		iC = cC
		iD = cD
		iE = cE
		iF = cF
		iG = cG
		iH = cH
		iI = cI
		iJ = cJ
		iK = cK
		iL = cL
		iM = cM
		iN = cN
		iO = cO
		iP = cP
		iQ = cQ
		iR = cR
		iS = cS
		iT = cT
		iU = cU
		iV = cV
		iW = cW
		goto p
	}
	FX = m.G5
	*(*int32)(unsafe.Add(a, uint32(FX))) = FW + 1
	iu = FX
	iv = cy
	iw = cz
	ix = b
	iy = a3
	iz = aq
	iA = cA
	iB = cB
	iC = cC
	iD = cD
	iE = cE
	iF = cF
	iG = cG
	iH = cH
	iI = cI
	iJ = cJ
	iK = cK
	iL = cL
	iM = cM
	iN = cN
	iO = cO
	iP = cP
	iQ = cQ
	iR = cR
	iS = cS
	iT = cT
	iU = cU
	iV = cV
	iW = cW
	goto p
bK:
	m.Env.X_Py_Dealloc(m, FT)
	a = m.M
	cy = Fv
	cz = Fw
	cA = Fx
	cB = Fy
	cC = Fz
	cD = FA
	cE = FB
	cF = FC
	cG = FD
	cH = FE
	cI = FF
	cJ = FG
	cK = FH
	cL = FI
	cM = FJ
	cN = FK
	cO = FL
	cP = FM
	cQ = FN
	cR = FO
	cS = FP
	cT = FQ
	cU = FR
	cV = FS
	cW = FU
	goto g
o:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ik == 0 {
		goto ay
	}
	EO = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < EO {
		goto ay
	}
	EP = EO + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = EP
	if EP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
ay:
	EQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = EQ
	il = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if il == EQ {
		goto az
	}
	ER = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < ER {
		goto az
	}
	ES = ER + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = ES
	if ES != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
az:
	ET = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ET
	im = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if im == ET {
		goto aA
	}
	EU = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < EU {
		goto aA
	}
	EV = EU + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = EV
	if EV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
aA:
	EW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = EW
	in = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if in == EW {
		goto aB
	}
	EX = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < EX {
		goto aB
	}
	EY = EX + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = EY
	if EY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
aB:
	io = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if io == 0 {
		goto aC
	}
	EZ = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < EZ {
		goto aC
	}
	E0 = EZ + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = E0
	if E0 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
aC:
	E1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = E1
	ip = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ip == E1 {
		goto aD
	}
	E2 = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < E2 {
		goto aD
	}
	E3 = E2 + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = E3
	if E3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
aD:
	E4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = E4
	E5 = m.G1
	Fn2460(m, E5+61173, 1505, E5+2690)
	a = m.M
	Fn2770(m, e4, b+252, b+204, b+240)
	a = m.M
	TP = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = TP
	ea = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ea
	TQ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = TQ
	iq = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = iq
	if iq == E4 {
		goto q
	}
	TR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	E6 = *(*int32)(unsafe.Add(a, uint32(TR)+64))
	if E6 != 0 {
		goto fS
	}
	TS = m.Env.PyObject_Call(m, J, iq, int32(0))
	a = m.M
	a2 = TS
bL:
	E8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < E8 {
		goto bM
	}
	E9 = E8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = E9
	if E9 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bM:
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fa = *(*int32)(unsafe.Add(a, uint32(oZ)))
	if 1073741823 < Fa {
		goto bN
	}
	Fb = Fa + -1
	*(*int32)(unsafe.Add(a, uint32(oZ))) = Fb
	if Fb != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, oZ)
	a = m.M
bN:
	Fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Fc
	if a2 == Fc {
		goto q
	}
	TZ = m.G12
	if a2 == TZ {
		goto bO
	}
	T1 = m.G11
	if a2 == T1 {
		goto bO
	}
	T2 = m.G5
	if a2 != T2 {
		goto fT
	}
bO:
	T3 = m.G12
	o0 = base.B2i32(a2 == T3)
fU:
	Fd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < Fd {
		goto bP
	}
	Fe = Fd + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = Fe
	if Fe != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bP:
	if o0 < 0 {
		goto q
	}
	if o0 != 0 {
		goto fV
	}
	T5 = m.Env.PyThreadState_Get(m)
	a = m.M
	T6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	T7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn2485(m, T5, T6, ea, T7)
	a = m.M
	o1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o1
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = o1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = o1
	goto q
aE:
	S = 0
	aD = l1
	aE = S
	aF = oX
	aG = S
	aH = S
	aI = S
	aJ = S
	aK = S
	aL = S
	aM = S
	aN = S
	aO = S
	aP = S
	aQ = S
	aR = S
	aS = S
	aT = S
	aU = S
	aV = S
	aW = S
	aX = S
	aY = S
	aZ = S
	a0 = S
	a1 = oY
	goto o
j:
	oX = 0
	oY = f1
	goto aE
ao:
	j7 = 0
	qB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < qB {
		cX = j7
		goto e
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = qC
	if qC != 0 {
		cX = j7
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	cX = j7
	goto e
fq:
	Ic = m.G4
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)))
	m.Env.PyErr_SetObject(m, Id, pV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	goto ao
fr:
	gd = m.T0[pX].(func(*base.Module, int32, int32, int32) int32)(m, bD, pT, pU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gd
	if gd == 0 {
		goto ao
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	jT = gd
	pZ = HQ
	goto ft
fu:
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(jT)+8))
	p0 = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < p0 {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(jU))) = p0 + 1
fW:
	p1 = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < p1 {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(jV))) = p1 + 1
fX:
	jW = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jV
	jX = 1
	jY = b + 128
	p2 = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < p2 {
		ge = jY
		gf = jX
		goto am
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = p3
	if p3 != 0 {
		ge = jY
		gf = jX
		goto am
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
	ge = jY
	gf = jX
	goto am
fx:
	qh = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < qh {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = qh + 1
fY:
	j3 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	qi = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < qi {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(j3))) = qi + 1
fZ:
	HX = m.Env.PyException_GetTraceback(m, bE)
	a = m.M
	e5 = bE
	aw = HX
	ax = j3
	goto fy
fz:
	H1 = m.Env.PyObject_GetAttr(m, l0, qj)
	a = m.M
	bF = H1
	goto fA
fE:
	qA = m.T0[qy].(func(*base.Module, int32, int32, int32) int32)(m, bG, j6, qw)
	a = m.M
	if qA != 0 {
		ag = qA
		goto bD
	}
	f1 = 0
	goto j
fD:
	Ia = m.G4
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia)))
	m.Env.PyErr_SetObject(m, Ib, qx)
	a = m.M
	f1 = 0
	goto j
r:
	Fn2410(m, ax)
	a = m.M
	Fn2410(m, e5)
	a = m.M
	Fn2410(m, aw)
	a = m.M
	Tt = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(Tt)+uint32(_consts[40])))
	Tu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Ep = *(*int32)(unsafe.Add(a, uint32(Tu)+64))
	if Ep != 0 {
		goto f0
	}
	Tv = m.Env.PyObject_Call(m, J, Eo, int32(0))
	a = m.M
	dK = Tv
bQ:
	Er = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Er {
		goto bR
	}
	Es = Er + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = Es
	if Es != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bR:
	TC = m.G5
	if dK == 0 {
		eb = ca
		ec = cb
		ed = cc
		ee = cd
		ef = ce
		eg = cf
		eh = cg
		ei = ch
		ej = ci
		ek = cj
		el = ck
		em = cl
		en = cm
		eo = cn
		ep = co
		eq = cp
		er = cq
		es = cr
		et = cs
		eu = ct
		ev = cu
		ew = cv
		ex = cw
		ey = TC
		ez = cx
		goto f
	}
	Et = *(*int32)(unsafe.Add(a, uint32(dK)))
	TD = m.G5
	if 1073741823 < Et {
		cy = ca
		cz = cb
		cA = cc
		cB = cd
		cC = ce
		cD = cf
		cE = cg
		cF = ch
		cG = ci
		cH = cj
		cI = ck
		cJ = cl
		cK = cm
		cL = cn
		cM = co
		cN = cp
		cO = cq
		cP = cr
		cQ = cs
		cR = ct
		cS = cu
		cT = cv
		cU = cw
		cV = TD
		cW = cx
		goto g
	}
	Eu = Et + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = Eu
	Ev = m.G5
	if Eu != 0 {
		cy = ca
		cz = cb
		cA = cc
		cB = cd
		cC = ce
		cD = cf
		cE = cg
		cF = ch
		cG = ci
		cH = cj
		cI = ck
		cJ = cl
		cK = cm
		cL = cn
		cM = co
		cN = cp
		cO = cq
		cP = cr
		cQ = cs
		cR = ct
		cS = cu
		cT = cv
		cU = cw
		cV = Ev
		cW = cx
		goto g
	}
	Fv = ca
	Fw = cb
	Fx = cc
	Fy = cd
	Fz = ce
	FA = cf
	FB = cg
	FC = ch
	FD = ci
	FE = cj
	FF = ck
	FG = cl
	FH = cm
	FI = cn
	FJ = co
	FK = cp
	FL = cq
	FM = cr
	FN = cs
	FO = ct
	FP = cu
	FQ = cv
	FR = cw
	FS = Ev
	FT = dK
	FU = cx
	goto bK
k:
	Ta = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn2410(m, Ta)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bA
	Tb = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn2410(m, Tb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bA
	Tc = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn2410(m, Tc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bA
	Td = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, Td)
	a = m.M
	Fn2410(m, bA)
	a = m.M
	Te = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2410(m, Te)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bA
	Fn2410(m, bA)
	a = m.M
	Tf = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn2410(m, Tf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bA
	Ef = m.G1
	Fn2460(m, Ef+61173, f0, Ef+2690)
	a = m.M
	Fn2770(m, e7, b+240, b+204, b+252)
	a = m.M
	Tg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Tg
	oR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oR
	Th = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Th
	oS = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = oS
	if oS == bA {
		goto aF
	}
	be = Fn2496(m, ag, oS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = be
	Eg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < Eg {
		goto bS
	}
	Eh = Eg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = Eh
	if Eh != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bS:
	oT = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Ei = *(*int32)(unsafe.Add(a, uint32(oT)))
	if 1073741823 < Ei {
		goto bT
	}
	Ej = Ei + -1
	*(*int32)(unsafe.Add(a, uint32(oT))) = Ej
	if Ej != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, oT)
	a = m.M
bT:
	Ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Ek
	if be == Ek {
		goto aF
	}
	Ti = m.G12
	if be == Ti {
		goto bU
	}
	Tj = m.G11
	if be == Tj {
		goto bU
	}
	Tk = m.G5
	if be != Tk {
		goto f1
	}
bU:
	Tl = m.G12
	oU = base.B2i32(be == Tl)
f2:
	El = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < El {
		goto bV
	}
	Em = El + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Em
	if Em != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bV:
	En = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = En
	if oU < En {
		goto aF
	}
	if oU != 0 {
		goto f3
	}
	Tn = m.Env.PyThreadState_Get(m)
	a = m.M
	To = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Tp = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn2485(m, Tn, To, oR, Tp)
	a = m.M
	oV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oV
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = oV
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = oV
aF:
	Fn2774(m, e7, bl, e8, bm)
	a = m.M
	Tq = m.G5
	aD = dm
	aE = dn
	aF = do
	aG = dp
	aH = dq
	aI = dr
	aJ = ds
	aK = dt
	aL = du
	aM = dv
	aN = dw
	aO = dx
	aP = dy
	aQ = dz
	aR = dA
	aS = dB
	aT = dC
	aU = dD
	aV = dE
	aW = dF
	aX = dG
	aY = dH
	aZ = dI
	a0 = Tq
	a1 = dJ
	goto o
bW:
	af = 0
	dm = d
	dn = af
	do = Ea
	dp = Eb
	dq = Ec
	dr = af
	ds = af
	dt = af
	du = af
	dv = af
	dw = af
	dx = af
	dy = af
	dz = af
	dA = af
	dB = af
	dC = af
	dD = af
	dE = af
	dF = af
	dG = af
	dH = af
	dI = ar
	dJ = Ed
	f0 = Ee
	goto k
bX:
	Ea = D6
	Eb = D7
	Ec = 0
	Ed = D8
	Ee = D9
	goto bW
bY:
	D5 = 0
	D6 = D5
	D7 = D4
	D8 = D5
	D9 = kq
	goto bX
h:
	D3 = 0
	D6 = D3
	D7 = D3
	D8 = dk
	D9 = dl
	goto bX
bZ:
	ae = 0
	dm = d
	dn = a5
	do = D0
	dp = D1
	dq = ae
	dr = ae
	ds = ae
	dt = ae
	du = ae
	dv = ae
	dw = ae
	dx = ae
	dy = ae
	dz = ae
	dA = ae
	dB = ae
	dC = ae
	dD = ae
	dE = ae
	dF = ae
	dG = ae
	dH = ae
	dI = ar
	dJ = D2
	f0 = kK
	goto k
b0:
	DZ = 0
	D0 = DZ
	D1 = kL
	D2 = DZ
	goto bZ
a:
	SJ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn2410(m, SJ)
	a = m.M
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b9
	SK = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn2410(m, SK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b9
	SL = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn2410(m, SL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b9
	SM = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, SM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b9
	Fn2410(m, Q)
	a = m.M
	SN = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2410(m, SN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b9
	Fn2410(m, P)
	a = m.M
	SO = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn2410(m, SO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b9
	DM = m.G1
	Fn2460(m, DM+61173, O, DM+2690)
	a = m.M
	Fn2770(m, fg, b+252, b+204, b+240)
	a = m.M
	SP = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = SP
	oL = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oL
	SQ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = SQ
	oM = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = oM
	if oM == b9 {
		goto aG
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bd = Fn2496(m, ie, oM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bd
	DN = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < DN {
		goto b1
	}
	DO = DN + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = DO
	if DO != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	oN = *(*int32)(unsafe.Add(a, uint32(b)+220))
	DP = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < DP {
		goto b2
	}
	DQ = DP + -1
	*(*int32)(unsafe.Add(a, uint32(oN))) = DQ
	if DQ != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, oN)
	a = m.M
b2:
	DR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = DR
	if bd == DR {
		goto aG
	}
	SR = m.G12
	if bd == SR {
		goto b3
	}
	SS = m.G11
	if bd == SS {
		goto b3
	}
	ST = m.G5
	if bd != ST {
		goto f4
	}
b3:
	SU = m.G12
	oO = base.B2i32(bd == SU)
f5:
	DS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < DS {
		goto b4
	}
	DT = DS + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = DT
	if DT != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
b4:
	DU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = DU
	if oO < DU {
		goto aG
	}
	if oO != 0 {
		goto f6
	}
	SW = m.Env.PyThreadState_Get(m)
	a = m.M
	SX = *(*int32)(unsafe.Add(a, uint32(b)+252))
	SY = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn2485(m, SW, SX, oL, SY)
	a = m.M
	oP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oP
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = oP
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = oP
aG:
	SZ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	S0 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	S1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn2774(m, fg, SZ, S0, S1)
	a = m.M
	dm = d
	dn = a5
	do = i
	dp = j
	dq = k
	dr = l
	ds = n
	dt = o
	du = p
	dv = q
	dw = r
	dx = s
	dy = t
	dz = u
	dA = v
	dB = w
	dC = x
	dD = y
	dE = z
	dF = A
	dG = B
	dH = C
	dI = ar
	dJ = D
	f0 = kK
	goto k
b5:
	ad = 0
	i = ad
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
	w = ad
	x = ad
	y = ad
	z = ad
	A = G
	B = g
	C = F
	D = ad
	O = 1534
	P = DK
	Q = DL
	goto a
b6:
	DK = 0
	DL = gF
	goto b5
b7:
	an = 0
	i = DE
	j = DF
	k = an
	l = an
	n = an
	o = an
	p = an
	q = an
	r = an
	s = an
	t = an
	u = an
	v = an
	w = an
	x = an
	y = an
	z = c
	A = G
	B = g
	C = F
	D = DG
	O = DH
	P = DI
	Q = DJ
	goto a
b8:
	id = 0
	DE = id
	DF = DC
	DG = id
	DH = DD
	DI = id
	DJ = id
	goto b7
b9:
	oK = 0
	DE = oK
	DF = oK
	DG = oK
	DH = Dz
	DI = DA
	DJ = DB
	goto b7
ca:
	Dz = s2
	DA = 0
	DB = s1
	goto b9
cb:
	i = Dk
	j = Dl
	k = Dm
	l = Dn
	n = Do
	o = Dp
	p = Dq
	q = Dr
	r = Ds
	s = Dt
	t = Du
	u = lB
	v = bh
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = Dv
	O = Dw
	P = Dx
	Q = Dy
	goto a
cc:
	bc = 0
	Dk = bc
	Dl = bc
	Dm = bc
	Dn = bc
	Do = bc
	Dp = bc
	Dq = bc
	Dr = bc
	Ds = bc
	Dt = Z
	Du = ac
	Dv = bc
	Dw = Di
	Dx = bL
	Dy = Dj
	goto cb
cd:
	Di = 1550
	Dj = 0
	goto cc
ce:
	Dk = C4
	Dl = C5
	Dm = C6
	Dn = C7
	Do = C8
	Dp = C9
	Dq = Da
	Dr = Db
	Ds = Dc
	Dt = Dd
	Du = h
	Dv = De
	Dw = Df
	Dx = Dg
	Dy = Dh
	goto cb
cf:
	b8 = 0
	C4 = CY
	C5 = CZ
	C6 = b8
	C7 = b8
	C8 = b8
	C9 = b8
	Da = b8
	Db = b8
	Dc = b8
	Dd = Z
	De = C0
	Df = C1
	Dg = C2
	Dh = C3
	goto ce
cg:
	CX = 0
	CY = CT
	CZ = CX
	C0 = CX
	C1 = CU
	C2 = CV
	C3 = CW
	goto cf
aH:
	CS = 0
	CT = oI
	CU = oJ
	CV = CS
	CW = CS
	goto cg
ch:
	oI = fs
	oJ = 1551
	goto aH
ci:
	oI = fu
	oJ = 1554
	goto aH
aI:
	CR = 0
	CY = CR
	CZ = oE
	C0 = CR
	C1 = oF
	C2 = oG
	C3 = oH
	goto cf
cj:
	b7 = 0
	C4 = CL
	C5 = CM
	C6 = b7
	C7 = b7
	C8 = b7
	C9 = b7
	Da = b7
	Db = b7
	Dc = b7
	Dd = c7
	De = CN
	Df = CO
	Dg = CP
	Dh = CQ
	goto ce
ck:
	CL = CG
	CM = 0
	CN = CH
	CO = CI
	CP = CJ
	CQ = CK
	goto cj
cl:
	CG = 0
	CH = CC
	CI = CD
	CJ = CE
	CK = CF
	goto ck
l:
	CB = 0
	CC = CB
	CD = fY
	CE = CB
	CF = fZ
	goto cl
cm:
	CA = 0
	CC = u7
	CD = Cz
	CE = CA
	CF = CA
	goto cl
aJ:
	fY = 1565
	fZ = oD
	goto l
aK:
	fY = 1567
	fZ = oC
	goto l
cn:
	b6 = 0
	i = Cu
	j = Cv
	k = b6
	l = b6
	n = b6
	o = b6
	p = b6
	q = b6
	r = b6
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = Cw
	O = 1572
	P = Cx
	Q = Cy
	goto a
co:
	ic = 0
	Cu = ic
	Cv = ic
	Cw = ic
	Cx = ic
	Cy = vE
	goto cn
cp:
	dj = 0
	i = Cp
	j = dj
	k = dj
	l = dj
	n = dj
	o = dj
	p = dj
	q = fB
	r = fz
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = Cq
	O = Cr
	P = Cs
	Q = Ct
	goto a
cq:
	Co = 0
	Cp = Co
	Cq = Co
	Cr = Cl
	Cs = Cm
	Ct = Cn
	goto cp
cr:
	Cl = 1574
	Cm = 0
	Cn = g7
	goto cq
aL:
	Cp = oy
	Cq = 0
	Cr = oz
	Cs = oA
	Ct = oB
	goto cp
cs:
	oy = v4
	oz = mc
	oA = 0
	oB = as
	goto aL
ct:
	ib = 0
	i = Cg
	j = ib
	k = ib
	l = ib
	n = ib
	o = Ch
	p = az
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = Ci
	O = 1584
	P = Cj
	Q = Ck
	goto a
aM:
	Cf = 0
	Cg = Cf
	Ch = ov
	Ci = Cf
	Cj = ow
	Ck = ox
	goto ct
s:
	ov = h9
	ow = ia
	ox = 0
	goto aM
aN:
	SI = m.G5
	ov = SI
	ow = ou
	ox = 0
	goto aM
aO:
	Cc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < Cc {
		goto cu
	}
	Cd = Cc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = Cd
	if Cd != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cu:
	SC = m.G5
	Ce = 0
	SD = Fn2678(m)
	a = m.M
	if SD != 0 {
		h9 = SC
		ia = Ce
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ot
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = os
	SE = m.G1
	SF = m.G26
	SG = *(*int32)(unsafe.Add(a, uint32(SF)))
	SH = m.Env.PyErr_Format(m, SG, SE+41674, b+64)
	a = m.M
	ou = Ce
	goto aN
c:
	Cb = 0
	i = Cb
	j = Cb
	k = am
	l = ap
	n = aj
	o = bu
	p = bv
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = bw
	O = bx
	P = by
	Q = bz
	goto a
cv:
	bu = B7
	bv = az
	bw = 0
	bx = B8
	by = B9
	bz = Ca
	goto c
cw:
	if xu == 0 {
		goto f7
	}
	OH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(OH)+uint32(_consts[41])))
	xv = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < xv {
		fH = mI
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(mI))) = xv + 1
	OI = m.G1
	OJ = *(*int32)(unsafe.Add(a, uint32(OI)+uint32(_consts[41])))
	fH = OJ
f8:
	xw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < xw {
		goto cx
	}
	xx = xw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = xx
	if xx != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cx:
	xy = m.G5
	fI = *(*int32)(unsafe.Add(a, uint32(xy)))
	if 1073741823 < fI {
		f = xy
		V = fH
		goto m
	}
	xz = m.G5
	*(*int32)(unsafe.Add(a, uint32(xz))) = fI + 1
	if fI == 1073741823 {
		f = xz
		V = fH
		goto m
	}
	xA = m.G5
	*(*int32)(unsafe.Add(a, uint32(xA))) = fI
	if fI != 0 {
		f = xA
		V = fH
		goto m
	}
	xB = m.G5
	m.Env.X_Py_Dealloc(m, xB)
	a = m.M
	f = xB
	V = fH
m:
	Pr = m.G12
	if am == Pr {
		goto cy
	}
	Ps = m.G11
	if am == Ps {
		goto cy
	}
	Pt = m.G5
	if am != Pt {
		goto f9
	}
cy:
	Pu = m.G12
	yb = base.B2i32(am == Pu)
ga:
	if yb == 0 {
		goto cz
	}
	m1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = m1
	Pv = m.G1
	Pw = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[42])))
	fM = Fn2441(m, Pw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fM
	if fM == m1 {
		goto cA
	}
	Px = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(Px)+uint32(_consts[43])))
	Py = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	yd = *(*int32)(unsafe.Add(a, uint32(Py)+72))
	if yd == 0 {
		goto gb
	}
	Pz = m.T0[yd].(func(*base.Module, int32, int32) int32)(m, fM, yc)
	a = m.M
	aB = Pz
gc:
	if aB == 0 {
		goto cA
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ye = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < ye {
		goto cB
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(m2))) = yf
	if yf != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, m2)
	a = m.M
cB:
	yg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = yg
	PB = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(PB)+uint32(_consts[44])))
	PC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	yi = *(*int32)(unsafe.Add(a, uint32(PC)+72))
	if yi == yg {
		goto gd
	}
	PD = m.T0[yi].(func(*base.Module, int32, int32) int32)(m, d, yh)
	a = m.M
	hw = PD
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hw
	m3 = 0
	yj = 1594
	if hw == m3 {
		oi = m3
		goto cC
	}
	PF = m.G1
	hx = m.Env.PyObject_Repr(m, hw)
	a = m.M
	if hx != 0 {
		goto gf
	}
	yk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = yk
	oi = yk
cC:
	b0 = f
	b1 = V
	b2 = 0
	b3 = yj
	b4 = aB
	b5 = oi
i:
	oj = 0
	ok = b0
	ol = b1
	om = b2
	on = b3
	oo = b4
	op = b5
cD:
	i = oj
	j = 0
	k = am
	l = ap
	n = aj
	o = ok
	p = ol
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = om
	O = on
	P = oo
	Q = op
	goto a
cE:
	oX = xr
	oY = 0
	goto aE
gg:
	OE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	OF = *(*int32)(unsafe.Add(a, uint32(b)+232))
	OG = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn2774(m, cY, OE, OF, OG)
	a = m.M
	dk = cZ
	dl = 1523
	goto h
as:
	xr = 0
	xs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < xs {
		goto cE
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = xt
	if xt != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	oX = xr
	oY = 0
	goto aE
fF:
	OC = m.G4
	OD = *(*int32)(unsafe.Add(a, uint32(OC)))
	m.Env.PyErr_SetObject(m, OD, qG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	goto as
fG:
	gk = m.T0[qI].(func(*base.Module, int32, int32, int32) int32)(m, bH, qE, qF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gk
	if gk == 0 {
		goto as
	}
	If = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	j8 = gk
	qK = If
	goto fI
fJ:
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(j8)+8))
	qL = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < qL {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(j9))) = qL + 1
gh:
	qM = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < qM {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(ka))) = qM + 1
gi:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ka
	kc = 1
	kd = b + 128
	qN = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < qN {
		gl = kc
		gm = kd
		goto aq
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = qO
	if qO != 0 {
		gl = kc
		gm = kd
		goto aq
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
	gl = kc
	gm = kd
	goto aq
fM:
	qZ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < qZ {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = qZ + 1
gj:
	ki = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	q0 = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < q0 {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(ki))) = q0 + 1
gk:
	Im = m.Env.PyException_GetTraceback(m, bI)
	a = m.M
	bl = ki
	e8 = bI
	bm = Im
	goto fN
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	Io = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[45])))
	e9 = Fn2441(m, Ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e9
	if e9 != 0 {
		goto gl
	}
	gp = 0
	ra = gp
	rb = gp
	rc = gp
	rd = gp
gm:
	Y = 0
	dm = l1
	dn = Y
	do = ra
	dp = rb
	dq = rc
	dr = Y
	ds = Y
	dt = Y
	du = Y
	dv = Y
	dw = Y
	dx = Y
	dy = Y
	dz = Y
	dA = Y
	dB = Y
	dC = Y
	dD = Y
	dE = Y
	dF = Y
	dG = Y
	dH = Y
	dI = Y
	dJ = rd
	f0 = 1510
	goto k
gn:
	re = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = re
	Iw = m.G5
	if l2 == Iw {
		d = l1
		goto gp
	}
	rf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < rf {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = rf + 1
gq:
	rg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < rg {
		goto cF
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = rh
	if rh != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
cF:
	d = l2
gp:
	Ix = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[46])))
	bn = Fn2441(m, Iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bn
	kq = 1514
	if bn == 0 {
		D4 = re
		goto bY
	}
	Iz = m.G12
	if bn == Iz {
		goto cG
	}
	IA = m.G11
	if bn == IA {
		goto cG
	}
	IB = m.G5
	if bn != IB {
		goto gr
	}
cG:
	IC = m.G12
	rk = base.B2i32(bn != IC)
	gs = bn
gs:
	rl = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < rl {
		goto cH
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = rm
	if rm != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
cH:
	rn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = rn
	if rk == rn {
		goto cI
	}
	IE = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[47])))
	kr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	IF = *(*int32)(unsafe.Add(a, uint32(kr)+4))
	rp = *(*int32)(unsafe.Add(a, uint32(IF)+72))
	if rp == 0 {
		goto gt
	}
	IG = m.T0[rp].(func(*base.Module, int32, int32) int32)(m, kr, ro)
	a = m.M
	gt = IG
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gt
	if gt != 0 {
		goto gv
	}
	dk = 0
	dl = kq
	goto h
gl:
	Iq = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	Ir = m.G22
	if Iq != Ir {
		gq = -2147483647
		gr = a4
		goto aP
	}
	kj = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	q3 = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < q3 {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(kj))) = q3 + 1
gw:
	q4 = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < q4 {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(kk))) = q4 + 1
gx:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = kk
	km = 2
	kn = b + 128
	q5 = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < q5 {
		gq = km
		gr = kn
		goto aP
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = q6
	if q6 != 0 {
		gq = km
		gr = kn
		goto aP
	}
	m.Env.X_Py_Dealloc(m, kl)
	a = m.M
	gq = km
	gr = kn
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l1
	Is = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Is
	It = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Iu = Fn2447(m, It, gr, gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Iu
	Iv = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn2410(m, Iv)
	a = m.M
	q7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = q7
	ko = *(*int32)(unsafe.Add(a, uint32(b)+248))
	q8 = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < q8 {
		goto cJ
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = q9
	if q9 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if ar != 0 {
		goto gn
	}
	kp = 0
	ra = kp
	rb = kp
	rc = q7
	rd = kp
	goto gm
gr:
	ri = 0
	rj = m.Env.PyObject_IsTrue(m, bn)
	a = m.M
	if rj < ri {
		D4 = ri
		goto bY
	}
	ID = *(*int32)(unsafe.Add(a, uint32(b)+244))
	rk = base.B2i32(rj == 0)
	gs = ID
	goto gs
cI:
	cY = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2771(m, cY, b+236, b+232, b+228)
	a = m.M
	rK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = rK
	IV = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[48])))
	fd = Fn2441(m, IW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fd
	if fd == rK {
		goto cK
	}
	IX = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	IY = m.G22
	if IX != IY {
		gx = -2147483646
		gy = a4
		goto aQ
	}
	kE = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	rL = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < rL {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(kE))) = rL + 1
gy:
	rM = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < rM {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(kF))) = rM + 1
gz:
	kG = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kF
	kH = 3
	kI = b + 128
	rN = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < rN {
		gx = kH
		gy = kI
		goto aQ
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(kG))) = rO
	if rO != 0 {
		gx = kH
		gy = kI
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, kG)
	a = m.M
	gx = kH
	gy = kI
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	IZ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = IZ
	I0 = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I1
	I2 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	I3 = Fn2447(m, I2, gy, gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = I3
	I4 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn2410(m, I4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	rP = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < rP {
		goto cL
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = rQ
	if rQ != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
cL:
	rR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = rR
	rS = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if rS == rR {
		goto cK
	}
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gz
	I5 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn2410(m, I5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gz
	I6 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn2410(m, I6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gz
	I7 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn2410(m, I7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gz
	a5 = rS
gA:
	Jl = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[50])))
	Jm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rY = *(*int32)(unsafe.Add(a, uint32(Jm)+72))
	if rY == 0 {
		goto gB
	}
	Jn = m.T0[rY].(func(*base.Module, int32, int32) int32)(m, l0, rX)
	a = m.M
	bJ = Jn
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bJ
	kK = 1527
	if bJ != 0 {
		goto gD
	}
	xp = 0
gE:
	xq = 0
	D0 = xq
	D1 = xq
	D2 = xp
	goto bZ
gt:
	IH = m.Env.PyObject_GetAttr(m, kr, ro)
	a = m.M
	gt = IH
	goto gu
gv:
	rq = 0
	II = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[51])))
	rr = Fn2674(m, gt, IJ)
	a = m.M
	if !(rq <= rr) {
		ks = 0
		Ea = ks
		Eb = ks
		Ec = rq
		Ed = ks
		Ee = kq
		goto bW
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b)+244))
	rs = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < rs {
		goto cM
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = rt
	if rt != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
cM:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fa
	if rr == fa {
		goto cI
	}
	ru = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ru
	IK = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[52])))
	fb = Fn2441(m, IL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fb
	gu = 1515
	if fb == ru {
		dk = fa
		dl = gu
		goto h
	}
	IM = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	IN = m.G22
	if IM != IN {
		gv = -2147483647
		gw = a4
		goto aR
	}
	ku = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	rv = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < rv {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(ku))) = rv + 1
gF:
	rw = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < rw {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(kv))) = rw + 1
gG:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kv
	kx = 2
	ky = b + 128
	rx = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < rx {
		gv = kx
		gw = ky
		goto aR
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(kw))) = ry
	if ry != 0 {
		gv = kx
		gw = ky
		goto aR
	}
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
	gv = kx
	gw = ky
aR:
	IO = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = IO
	kz = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = IP
	IQ = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = IQ
	fc = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fc
	if fc == 0 {
		dk = fa
		dl = gu
		goto h
	}
	rz = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < rz {
		rA = fc
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = rz + 1
	IR = *(*int32)(unsafe.Add(a, uint32(b)+240))
	rA = IR
gH:
	IS = *(*int32)(unsafe.Add(a, uint32(b)+252))
	IT = m.Env.PyObject_Vectorcall(m, IS, gw, gv, rA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = IT
	IU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn2410(m, IU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	kA = *(*int32)(unsafe.Add(a, uint32(b)+240))
	rB = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < rB {
		goto cN
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(kA))) = rC
	if rC != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, kA)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	kB = *(*int32)(unsafe.Add(a, uint32(b)+252))
	rD = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < rD {
		goto cO
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = rE
	if rE != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
cO:
	rF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = rF
	rG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if rG == rF {
		dk = fa
		dl = gu
		goto h
	}
	kC = 0
	Fn2495(m, rG, kC, kC, kC)
	a = m.M
	kD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	rH = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < rH {
		goto cP
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(kD))) = rI
	if rI != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
cP:
	rJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = rJ
	dk = rJ
	dl = gu
	goto h
cK:
	I8 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn2410(m, I8)
	a = m.M
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cZ
	I9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn2410(m, I9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cZ
	Ja = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2410(m, Ja)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cZ
	Jb = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn2410(m, Jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cZ
	Jc = m.G4
	Jd = *(*int32)(unsafe.Add(a, uint32(Jc)))
	Je = Fn2772(m, cY, Jd)
	a = m.M
	if Je == cZ {
		goto gg
	}
	gA = *(*int32)(unsafe.Add(a, uint32(cY)+88))
	rT = 0
	*(*int32)(unsafe.Add(a, uint32(cY)+88)) = rT
	if gA == rT {
		goto aS
	}
	rU = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < rU {
		goto aS
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = rV
	if rV != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
aS:
	Jf = m.G5
	rW = *(*int32)(unsafe.Add(a, uint32(Jf)))
	if 1073741823 < rW {
		goto gI
	}
	Jg = m.G5
	*(*int32)(unsafe.Add(a, uint32(Jg))) = rW + 1
gI:
	Jh = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Ji = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Jj = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn2774(m, cY, Jh, Ji, Jj)
	a = m.M
	Jk = m.G5
	a5 = Jk
	goto gA
gB:
	Jo = m.Env.PyObject_GetAttr(m, l0, rX)
	a = m.M
	bJ = Jo
	goto gC
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bJ
	rZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < rZ {
		r0 = bJ
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = rZ + 1
	Jp = *(*int32)(unsafe.Add(a, uint32(b)+240))
	r0 = Jp
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r0
	kL = 0
	Jq = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[34])))
	Js = m.Env.PyObject_VectorcallMethod(m, Jr, b+128, int32(-2147483646), kL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Js
	Jt = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn2410(m, Jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(b)+252))
	r1 = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < r1 {
		goto cQ
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = r2
	if r2 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
cQ:
	r3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = r3
	r4 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if r4 == r3 {
		goto b0
	}
	Ju = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[35])))
	fe = Fn2780(m, r4, Jv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fe
	if fe == 0 {
		goto b0
	}
	r5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = r5
	Jw = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Jy = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[36])))
	ff = Fn2780(m, Jx, Jy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ff
	if ff == r5 {
		goto cR
	}
	Jz = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	JA = m.G22
	if Jz == JA {
		goto gK
	}
	gB = -2147483648
	gC = a4
aT:
	sa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = sa
	JB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = JB
	JC = *(*int32)(unsafe.Add(a, uint32(b)+248))
	JD = Fn2447(m, JC, gC, gB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = JD
	JE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn2410(m, JE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = sa
	kS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	sb = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < sb {
		goto cS
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = sc
	if sc != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
cS:
	sd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = sd
	gD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if gD == sd {
		goto cR
	}
	se = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < se {
		goto cT
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = sf
	if sf != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	kT = *(*int32)(unsafe.Add(a, uint32(b)+244))
	sg = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < sg {
		goto cU
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = sh
	if sh != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
cU:
	si = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = si
	fg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2771(m, fg, b+232, b+236, b+224)
	a = m.M
	JF = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[56])))
	JG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sk = *(*int32)(unsafe.Add(a, uint32(JG)+72))
	if sk == si {
		goto gL
	}
	JH = m.T0[sk].(func(*base.Module, int32, int32) int32)(m, l0, sj)
	a = m.M
	c0 = JH
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c0
	if c0 == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c0
	sl = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < sl {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = sl + 1
gN:
	JJ = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[44])))
	JK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sn = *(*int32)(unsafe.Add(a, uint32(JK)+72))
	if sn == 0 {
		goto gO
	}
	JL = m.T0[sn].(func(*base.Module, int32, int32) int32)(m, d, sm)
	a = m.M
	gE = JL
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gE
	if gE == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gE
	JN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = JN
	JO = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(JO)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fh
	if fh == 0 {
		goto aU
	}
	so = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < so {
		sp = fh
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = so + 1
	JP = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sp = JP
gQ:
	JQ = m.G1
	JR = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[58])))
	JS = m.Env.PyObject_VectorcallMethod(m, JR, b+128, int32(-2147483647), sp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = JS
	JT = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn2410(m, JT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	kU = *(*int32)(unsafe.Add(a, uint32(b)+240))
	sq = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < sq {
		goto cV
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = sr
	if sr != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	kV = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ss = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < ss {
		goto cW
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(kV))) = st
	if st != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, kV)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	kW = *(*int32)(unsafe.Add(a, uint32(b)+248))
	su = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < su {
		goto cX
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(kW))) = sv
	if sv != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, kW)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if F != 0 {
		goto gR
	}
aU:
	K = 0
	i = K
	j = K
	k = K
	l = K
	n = K
	o = K
	p = K
	q = K
	r = K
	s = K
	t = K
	u = K
	v = K
	w = K
	x = K
	y = K
	z = K
	A = K
	B = K
	C = K
	D = K
	O = 1528
	P = K
	Q = K
	goto a
cR:
	xm = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < xm {
		goto cY
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = xn
	if xn != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
cY:
	xo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = xo
	xp = xo
	goto gE
gK:
	kN = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(ff)+8))
	r6 = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < r6 {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(kN))) = r6 + 1
gS:
	r7 = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < r7 {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(kO))) = r7 + 1
gT:
	kP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = kO
	kQ = 1
	kR = b + 128
	r8 = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < r8 {
		gB = kQ
		gC = kR
		goto aT
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = r9
	if r9 != 0 {
		gB = kQ
		gC = kR
		goto aT
	}
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
	gB = kQ
	gC = kR
	goto aT
gL:
	JI = m.Env.PyObject_GetAttr(m, l0, sj)
	a = m.M
	c0 = JI
	goto gM
gR:
	sw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = sw
	JU = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[59])))
	JV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sy = *(*int32)(unsafe.Add(a, uint32(JV)+72))
	if sy == sw {
		goto gU
	}
	JW = m.T0[sy].(func(*base.Module, int32, int32) int32)(m, d, sx)
	a = m.M
	g = JW
gV:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = g
	sz = 0
	if g != 0 {
		goto gW
	}
	T = 0
	i = T
	j = T
	k = T
	l = T
	n = T
	o = T
	p = T
	q = T
	r = T
	s = T
	t = T
	u = T
	v = T
	w = T
	x = T
	y = T
	z = T
	A = T
	B = T
	C = F
	D = T
	O = 1530
	P = sz
	Q = T
	goto a
gO:
	JM = m.Env.PyObject_GetAttr(m, d, sm)
	a = m.M
	gE = JM
	goto gP
gU:
	JX = m.Env.PyObject_GetAttr(m, d, sx)
	a = m.M
	g = JX
	goto gV
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	G = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = G
	if G == 0 {
		W = 0
		i = W
		j = W
		k = W
		l = W
		n = W
		o = W
		p = W
		q = W
		r = W
		s = W
		t = W
		u = W
		v = W
		w = W
		x = W
		y = W
		z = W
		A = W
		B = g
		C = F
		D = W
		O = 1532
		P = sz
		Q = W
		goto a
	}
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gF
	JY = m.G1
	JZ = *(*int32)(unsafe.Add(a, uint32(JY)+uint32(_consts[60])))
	fi = Fn2441(m, JZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fi
	if fi == gF {
		goto b6
	}
	J0 = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(J0)+uint32(_consts[61])))
	J1 = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	sB = *(*int32)(unsafe.Add(a, uint32(J1)+72))
	if sB == 0 {
		goto gX
	}
	J2 = m.T0[sB].(func(*base.Module, int32, int32) int32)(m, fi, sA)
	a = m.M
	kX = J2
gY:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kX
	if kX == 0 {
		goto b6
	}
	kY = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sC = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < sC {
		goto cZ
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(kY))) = sD
	if sD != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, kY)
	a = m.M
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	J4 = *(*int32)(unsafe.Add(a, uint32(kZ)+4))
	J5 = m.G22
	if J4 != J5 {
		gG = -2147483647
		gH = a4
		goto aV
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(kZ)+8))
	sE = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < sE {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(k0))) = sE + 1
gZ:
	sF = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < sF {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(k1))) = sF + 1
g0:
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = k1
	k3 = 2
	k4 = b + 128
	sG = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < sG {
		gG = k3
		gH = k4
		goto aV
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(k2))) = sH
	if sH != 0 {
		gG = k3
		gH = k4
		goto aV
	}
	m.Env.X_Py_Dealloc(m, k2)
	a = m.M
	gG = k3
	gH = k4
aV:
	J6 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = J6
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	J7 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J7
	J8 = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fj
	if fj == 0 {
		goto g1
	}
	sI = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < sI {
		sJ = fj
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = sI + 1
	J9 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sJ = J9
g2:
	Ka = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Kb = m.Env.PyObject_Vectorcall(m, Ka, gH, gG, sJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Kb
	Kc = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn2410(m, Kc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sK = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < sK {
		goto c0
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(k5))) = sL
	if sL != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, k5)
	a = m.M
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	sM = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < sM {
		goto c1
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = sN
	if sN != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c != 0 {
		goto g3
	}
g1:
	sO = 0
	DK = sO
	DL = sO
	goto b5
gX:
	J3 = m.Env.PyObject_GetAttr(m, fi, sA)
	a = m.M
	kX = J3
	goto gY
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c
	sP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < sP {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = sP + 1
g4:
	Kd = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[56])))
	Ke = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sR = *(*int32)(unsafe.Add(a, uint32(Ke)+72))
	if sR == 0 {
		goto g5
	}
	Kf = m.T0[sR].(func(*base.Module, int32, int32) int32)(m, l0, sQ)
	a = m.M
	gI = Kf
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gI
	sS = 1535
	if gI != 0 {
		goto g7
	}
	gO = sS
	gP = 0
aW:
	Dz = gO
	DA = gP
	DB = 0
	goto b9
g5:
	Kg = m.Env.PyObject_GetAttr(m, l0, sQ)
	a = m.M
	gI = Kg
	goto g6
aX:
	gQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2771(m, gQ, b+216, b+212, b+208)
	a = m.M
	tr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = tr
	KK = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[63])))
	fm = Fn2441(m, KL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fm
	if fm == tr {
		goto t
	}
	KM = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(KM)+uint32(_consts[64])))
	KN = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	tt = *(*int32)(unsafe.Add(a, uint32(KN)+72))
	if tt == 0 {
		goto g8
	}
	KO = m.T0[tt].(func(*base.Module, int32, int32) int32)(m, fm, ts)
	a = m.M
	lj = KO
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lj
	if lj == 0 {
		goto t
	}
	lk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	tu = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < tu {
		goto c2
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = tv
	if tv != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, lk)
	a = m.M
c2:
	tw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = tw
	KQ = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[65])))
	KR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ty = *(*int32)(unsafe.Add(a, uint32(KR)+72))
	if ty == tw {
		goto ha
	}
	KS = m.T0[ty].(func(*base.Module, int32, int32) int32)(m, l0, tx)
	a = m.M
	ll = KS
hb:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ll
	if ll == 0 {
		goto t
	}
	lm = *(*int32)(unsafe.Add(a, uint32(b)+244))
	KU = *(*int32)(unsafe.Add(a, uint32(lm)+4))
	KV = m.G22
	if KU != KV {
		gR = -2147483647
		gS = a4
		goto aY
	}
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ln
	lo = *(*int32)(unsafe.Add(a, uint32(lm)+8))
	tz = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < tz {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(ln))) = tz + 1
hc:
	tA = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < tA {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(lo))) = tA + 1
hd:
	lp = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lo
	lq = 2
	lr = b + 128
	tB = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < tB {
		gR = lq
		gS = lr
		goto aY
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(lp))) = tC
	if tC != 0 {
		gR = lq
		gS = lr
		goto aY
	}
	m.Env.X_Py_Dealloc(m, lp)
	a = m.M
	gR = lq
	gS = lr
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	KW = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = KW
	KX = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = KX
	KY = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fn
	if fn == 0 {
		goto t
	}
	tD = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < tD {
		tE = fn
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = tD + 1
	KZ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	tE = KZ
he:
	K0 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	K1 = m.Env.PyObject_Vectorcall(m, K0, gS, gR, tE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = K1
	K2 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn2410(m, K2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	ls = *(*int32)(unsafe.Add(a, uint32(b)+248))
	tF = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < tF {
		goto c3
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = tG
	if tG != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, ls)
	a = m.M
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	lt = *(*int32)(unsafe.Add(a, uint32(b)+252))
	tH = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < tH {
		goto c4
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = tI
	if tI != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	lu = *(*int32)(unsafe.Add(a, uint32(b)+244))
	tJ = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < tJ {
		goto c5
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = tK
	if tK != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if U != 0 {
		goto hf
	}
t:
	K3 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn2410(m, K3)
	a = m.M
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fo
	K4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn2410(m, K4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fo
	K5 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn2410(m, K5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fo
	K6 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2410(m, K6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fo
	K7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn2410(m, K7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fo
	K8 = m.G14
	K9 = *(*int32)(unsafe.Add(a, uint32(K8)))
	La = Fn2772(m, gQ, K9)
	a = m.M
	if La != 0 {
		goto hg
	}
	t4 = 1543
hh:
	Lw = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Lx = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Ly = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn2774(m, gQ, Lw, Lx, Ly)
	a = m.M
	ab = 0
	i = ab
	j = ab
	k = ab
	l = ab
	n = ab
	o = ab
	p = ab
	q = ab
	r = ab
	s = ab
	t = ab
	u = ab
	v = ab
	w = ab
	x = ab
	y = I
	z = c
	A = G
	B = g
	C = F
	D = ab
	O = t4
	P = ab
	Q = ab
	goto a
hi:
	to = m.G5
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	if 1073741823 < tp {
		I = to
		goto aX
	}
	tq = m.G5
	*(*int32)(unsafe.Add(a, uint32(tq))) = tp + 1
	I = tq
	goto aX
hj:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	I = tn
	goto aX
g7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gI
	Kh = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Kh
	k7 = 0
	Ki = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[67])))
	Kk = m.Env.PyObject_VectorcallMethod(m, Kj, b+128, int32(-2147483646), k7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Kk
	Kl = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn2410(m, Kl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sT = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < sT {
		goto c6
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(k8))) = sU
	if sU != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
c6:
	sV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = sV
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if gJ == sV {
		DC = k7
		DD = sS
		goto b8
	}
	sW = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < sW {
		goto c7
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = sX
	if sX != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
c7:
	sY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = sY
	Km = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[56])))
	Kn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s0 = *(*int32)(unsafe.Add(a, uint32(Kn)+72))
	if s0 == sY {
		goto hk
	}
	Ko = m.T0[s0].(func(*base.Module, int32, int32) int32)(m, l0, sZ)
	a = m.M
	c1 = Ko
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c1
	s1 = 0
	s2 = 1537
	if c1 == s1 {
		goto ca
	}
	Kq = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(Kq)+uint32(_consts[68])))
	Kr = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	s4 = *(*int32)(unsafe.Add(a, uint32(Kr)+72))
	if s4 == 0 {
		goto hm
	}
	Ks = m.T0[s4].(func(*base.Module, int32, int32) int32)(m, c1, s3)
	a = m.M
	k9 = Ks
hn:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = k9
	if k9 == 0 {
		goto ca
	}
	la = *(*int32)(unsafe.Add(a, uint32(b)+244))
	s5 = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < s5 {
		goto c8
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(la))) = s6
	if s6 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	Ku = m.G12
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if Ku == c2 {
		goto c9
	}
	Kv = m.G11
	if c2 == Kv {
		goto c9
	}
	Kw = m.G5
	if c2 != Kw {
		goto ho
	}
c9:
	Kx = m.G12
	s9 = base.B2i32(c2 != Kx)
	gK = c2
hp:
	ta = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < ta {
		goto da
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = tb
	if tb != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
da:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gL
	if s9 != 0 {
		goto hi
	}
	tc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = tc
	Kz = m.G1
	KA = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[69])))
	fk = Fn2441(m, KA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fk
	lb = 1538
	if fk == tc {
		gO = lb
		gP = gL
		goto aW
	}
	KB = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	KC = m.G22
	if KB != KC {
		gM = -2147483647
		gN = a4
		goto aZ
	}
	lc = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	td = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < td {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(lc))) = td + 1
hq:
	te = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < te {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(ld))) = te + 1
hr:
	le = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ld
	lf = 2
	lg = b + 128
	tf = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < tf {
		gM = lf
		gN = lg
		goto aZ
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(le))) = tg
	if tg != 0 {
		gM = lf
		gN = lg
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, le)
	a = m.M
	gM = lf
	gN = lg
aZ:
	KD = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = KD
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	KE = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = KE
	KF = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fl
	if fl == 0 {
		gO = lb
		gP = gL
		goto aW
	}
	th = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < th {
		ti = fl
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = th + 1
	KG = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ti = KG
hs:
	KH = *(*int32)(unsafe.Add(a, uint32(b)+240))
	KI = m.Env.PyObject_Vectorcall(m, KH, gN, gM, ti)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = KI
	KJ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2410(m, KJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	lh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	tj = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < tj {
		goto db
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(lh))) = tk
	if tk != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, lh)
	a = m.M
db:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	li = *(*int32)(unsafe.Add(a, uint32(b)+240))
	tl = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < tl {
		goto dc
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(li))) = tm
	if tm != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, li)
	a = m.M
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	tn = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if tn != 0 {
		goto hj
	}
	gO = lb
	gP = gL
	goto aW
hk:
	Kp = m.Env.PyObject_GetAttr(m, l0, sZ)
	a = m.M
	c1 = Kp
	goto hl
hm:
	Kt = m.Env.PyObject_GetAttr(m, c1, s3)
	a = m.M
	k9 = Kt
	goto hn
ho:
	s7 = 0
	s8 = m.Env.PyObject_IsTrue(m, c2)
	a = m.M
	if s8 < s7 {
		DC = s7
		DD = s2
		goto b8
	}
	Ky = *(*int32)(unsafe.Add(a, uint32(b)+220))
	s9 = base.B2i32(s8 == 0)
	gK = Ky
	goto hp
hf:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c6
	Lz = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn2410(m, Lz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c6
	LA = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn2410(m, LA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c6
	LB = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn2410(m, LB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c6
	L = m.Env.PyList_New(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = L
	if L != 0 {
		goto ht
	}
	ak = 0
	i = ak
	j = ak
	k = ak
	l = ak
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
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = ak
	O = 1547
	P = c6
	Q = ak
	goto a
g8:
	KP = m.Env.PyObject_GetAttr(m, fm, ts)
	a = m.M
	lj = KP
	goto g9
ha:
	KT = m.Env.PyObject_GetAttr(m, l0, tx)
	a = m.M
	ll = KT
	goto hb
hg:
	tL = m.G1
	Fn2460(m, tL+61173, 1543, tL+2690)
	a = m.M
	Fn2770(m, gQ, b+220, b+244, b+252)
	a = m.M
	lv = *(*int32)(unsafe.Add(a, uint32(b)+244))
	tM = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < tM {
		c3 = lv
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(lv))) = tM + 1
	Lb = *(*int32)(unsafe.Add(a, uint32(b)+244))
	c3 = Lb
hu:
	tN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = tN
	Lc = m.G1
	Ld = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[71])))
	bo = Fn2441(m, Ld)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bo
	if bo == tN {
		goto a0
	}
	Le = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[72])))
	Lf = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	tP = *(*int32)(unsafe.Add(a, uint32(Lf)+72))
	if tP == 0 {
		goto hv
	}
	Lg = m.T0[tP].(func(*base.Module, int32, int32) int32)(m, bo, tO)
	a = m.M
	bg = Lg
hw:
	if bg == 0 {
		goto a0
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < tQ {
		goto dd
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = tR
	if tR != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	Li = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Lj = m.G22
	if Li == Lj {
		goto hx
	}
	gT = -2147483647
	gU = a4
	bK = bg
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c3
	Lk = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Lk
	Ll = Fn2447(m, bK, gU, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Ll
	Lm = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn2410(m, Lm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	tW = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < tW {
		goto de
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = tX
	if tX != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
de:
	tY = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if tY == 0 {
		goto a0
	}
	tZ = 0
	Fn2495(m, tY, tZ, tZ, c3)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(b)+248))
	t0 = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < t0 {
		goto df
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = t1
	if t1 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
a0:
	gV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c4
	Ln = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn2410(m, Ln)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c4
	Lo = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, Lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c4
	Fn2410(m, c4)
	a = m.M
	Lp = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn2410(m, Lp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c4
	Fn2773(m, gV, b+184, b+180, b+176)
	a = m.M
	Fn2770(m, gV, b+196, b+192, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c4
	t2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < t2 {
		goto dg
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = t3
	if t3 != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
dg:
	Lq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Lr = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Ls = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn2774(m, gV, Lq, Lr, Ls)
	a = m.M
	Lt = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Lu = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Lv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn2485(m, gV, Lt, Lu, Lv)
	a = m.M
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c5
	t4 = 1545
	goto hh
hv:
	Lh = m.Env.PyObject_GetAttr(m, bo, tO)
	a = m.M
	bg = Lh
	goto hw
hx:
	lw = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = lw
	fp = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	tS = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < tS {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(lw))) = tS + 1
hy:
	tT = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < tT {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = tT + 1
hz:
	lx = 2
	ly = b + 128
	tU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < tU {
		gT = lx
		gU = ly
		bK = fp
		goto a1
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = tV
	if tV != 0 {
		gT = lx
		gU = ly
		bK = fp
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	gT = lx
	gU = ly
	bK = fp
	goto a1
ht:
	lA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lA
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = lA
	LC = m.G5
	if U != LC {
		goto hA
	}
	t5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t5 + 14935
	LD = m.G4
	LE = *(*int32)(unsafe.Add(a, uint32(LD)))
	LF = m.Env.PyErr_Format(m, LE, t5+104551, b)
	a = m.M
	LG = m.G5
	t8 = LG
	t9 = 1549
hB:
	al = 0
	i = al
	j = al
	k = al
	l = al
	n = al
	o = al
	p = al
	q = al
	r = al
	s = al
	t = al
	u = al
	v = al
	w = L
	x = t8
	y = I
	z = c
	A = G
	B = g
	C = F
	D = al
	O = t9
	P = lA
	Q = al
	goto a
hC:
	LJ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn2410(m, LJ)
	a = m.M
	ua = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ua
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bL
	Z = bL
	ac = bL
	ah = bL
	ai = bL
	ub = ua
hD:
	ay = 0
	LK = *(*int32)(unsafe.Add(a, uint32(b)+168))
	LL = *(*int32)(unsafe.Add(a, uint32(b)+200))
	LM = Fn2677(m, ub, LK, b+172, b+244, b+220, LL)
	a = m.M
	switch LM + 1 {
	case 0:
		i = ay
		j = ay
		k = ay
		l = ay
		n = ay
		o = ay
		p = ay
		q = ay
		r = ay
		s = Z
		t = ac
		u = ah
		v = ai
		w = L
		x = U
		y = I
		z = c
		A = G
		B = g
		C = F
		D = ay
		O = t7
		P = bL
		Q = ay
		goto a
	case 1:
		goto hE
	default:
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2410(m, ai)
	a = m.M
	uc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = uc
	lB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn2410(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = uc
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aq
	ud = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ud {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ud + 1
hF:
	LN = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[73])))
	fq = Fn2441(m, LO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fq
	if fq == 0 {
		goto cd
	}
	LP = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[74])))
	LQ = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	uf = *(*int32)(unsafe.Add(a, uint32(LQ)+72))
	if uf == 0 {
		goto hG
	}
	LR = m.T0[uf].(func(*base.Module, int32, int32) int32)(m, fq, ue)
	a = m.M
	bM = LR
hH:
	if bM == 0 {
		goto cd
	}
	lC = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ug = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < ug {
		goto dh
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(lC))) = uh
	if uh != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lB
	LT = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = LT
	LU = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(LU)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fr
	if fr == 0 {
		up = bM
		goto hI
	}
	ui = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < ui {
		uj = fr
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = ui + 1
	LV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	uj = LV
hJ:
	LW = m.G1
	LX = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[76])))
	LY = m.Env.PyObject_VectorcallMethod(m, LX, b+128, int32(-2147483646), uj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = LY
	LZ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2410(m, LZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	uk = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < uk {
		goto di
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ul
	if ul != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
di:
	lD = *(*int32)(unsafe.Add(a, uint32(b)+248))
	um = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < um {
		goto dj
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = un
	if un != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
dj:
	uo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = uo
	h = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if h != 0 {
		goto hK
	}
	up = uo
hI:
	Di = 1550
	Dj = up
	goto cc
hA:
	LH = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(LH)+uint32(_consts[77])))
	t6 = Fn2676(m, U, 0, LI, b+168, b+200)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = t6
	t7 = 1549
	if t6 != 0 {
		goto hC
	}
	t8 = U
	t9 = t7
	goto hB
hE:
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	vC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < vC {
		goto dk
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = vD
	if vD != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
dk:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = g5
	Nb = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if Nb == g5 {
		at = g5
		au = g5
		goto dl
	}
	l4 = Fn2829(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = l4
	vE = 0
	if l4 == vE {
		goto co
	}
	vF = Fn2825(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = vF
	if vF == 0 {
		goto co
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	vG = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < vG {
		goto dm
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = vH
	if vH != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
dm:
	vI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = vI
	Nc = m.G1
	Nd = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[78])))
	Ne = *(*int32)(unsafe.Add(a, uint32(b)+220))
	vJ = m.Env.PyUnicode_Join(m, Nd, Ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = vJ
	if vJ != 0 {
		goto hL
	}
	g6 = 0
	Cu = g6
	Cv = vI
	Cw = g6
	Cx = g6
	Cy = g6
	goto cn
hG:
	LS = m.Env.PyObject_GetAttr(m, fq, ue)
	a = m.M
	bM = LS
	goto hH
hK:
	Fn2410(m, ac)
	a = m.M
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fs
	L0 = m.G1
	L2 = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[79])))
	bi = Fn2441(m, L2)
	a = m.M
	if bi == fs {
		goto ch
	}
	L9 = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(L9)+uint32(_consts[80])))
	Ma = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ur = *(*int32)(unsafe.Add(a, uint32(Ma)+72))
	if ur == 0 {
		goto hM
	}
	Mb = m.T0[ur].(func(*base.Module, int32, int32) int32)(m, h, uq)
	a = m.M
	lE = Mb
hN:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lE
	if lE != 0 {
		goto hO
	}
	CT = fs
	CU = 1551
	CV = 0
	CW = bi
	goto cg
hM:
	Mc = m.Env.PyObject_GetAttr(m, h, uq)
	a = m.M
	lE = Mc
	goto hN
hO:
	Md = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	Me = m.G22
	if Md == Me {
		goto hP
	}
	bN = bi
	gW = a4
	gX = -2147483646
a2:
	Mf = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Mf
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ar
	Mg = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Mg
	Mh = Fn2447(m, bN, gW, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Mh
	Mi = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn2410(m, Mi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	lI = *(*int32)(unsafe.Add(a, uint32(b)+244))
	uw = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < uw {
		goto dn
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = ux
	if ux != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	uy = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < uy {
		goto do
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = uz
	if uz != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
do:
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if lJ == 0 {
		goto ch
	}
	Mj = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[80])))
	Mk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uB = *(*int32)(unsafe.Add(a, uint32(Mk)+76))
	if uB == 0 {
		goto hQ
	}
	Ml = m.T0[uB].(func(*base.Module, int32, int32, int32) int32)(m, h, uA, lJ)
	a = m.M
	uC = Ml
hR:
	uD = 0
	if uD <= uC {
		goto hS
	}
	uE = 0
	oE = uD
	oF = 1551
	oG = uE
	oH = uE
	goto aI
hP:
	lF = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = lF
	ft = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	us = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < us {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(lF))) = us + 1
hT:
	ut = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < ut {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = ut + 1
hU:
	lG = 3
	lH = b + 128
	uu = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < uu {
		bN = ft
		gW = lH
		gX = lG
		goto a2
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = uv
	if uv != 0 {
		bN = ft
		gW = lH
		gX = lG
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	bN = ft
	gW = lH
	gX = lG
	goto a2
hQ:
	Mm = m.Env.PyObject_SetAttr(m, h, uA, lJ)
	a = m.M
	uC = Mm
	goto hR
hS:
	lK = *(*int32)(unsafe.Add(a, uint32(b)+220))
	uF = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < uF {
		goto dp
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = uG
	if uG != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, lK)
	a = m.M
dp:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fu
	uH = m.Env.PySequence_Contains(m, g, bh)
	a = m.M
	if uH < fu {
		goto ci
	}
	if uH == 1 {
		goto dq
	}
	Mn = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[81])))
	Mo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uJ = *(*int32)(unsafe.Add(a, uint32(Mo)+72))
	if uJ == 0 {
		goto hV
	}
	Mp = m.T0[uJ].(func(*base.Module, int32, int32) int32)(m, h, uI)
	a = m.M
	bO = Mp
hW:
	if bO == 0 {
		goto ci
	}
	uK = 0
	Mr = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[82])))
	uL = m.Env.PySequence_Contains(m, bO, Ms)
	a = m.M
	if uK <= uL {
		goto hX
	}
	oE = uK
	oF = 1554
	oG = 0
	oH = bO
	goto aI
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c7
	Fn2410(m, Z)
	a = m.M
	uX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = uX
	MB = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[81])))
	MC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uZ = *(*int32)(unsafe.Add(a, uint32(MC)+72))
	if uZ == uX {
		goto hY
	}
	MD = m.T0[uZ].(func(*base.Module, int32, int32) int32)(m, h, uY)
	a = m.M
	gZ = MD
hZ:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gZ
	if gZ != 0 {
		goto h0
	}
	lN = 0
	CG = fu
	CH = lN
	CI = 1556
	CJ = lN
	CK = lN
	goto ck
dr:
	*(*int32)(unsafe.Add(a, uint32(lM))) = uW + 1
	c7 = lM
	goto a3
dq:
	Mt = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[81])))
	Mu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uQ = *(*int32)(unsafe.Add(a, uint32(Mu)+72))
	if uQ == 0 {
		goto h1
	}
	Mv = m.T0[uQ].(func(*base.Module, int32, int32) int32)(m, h, uP)
	a = m.M
	bP = Mv
h2:
	if bP != 0 {
		goto h3
	}
	oI = fu
	oJ = 1555
	goto aH
hV:
	Mq = m.Env.PyObject_GetAttr(m, h, uI)
	a = m.M
	bO = Mq
	goto hW
hX:
	uM = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < uM {
		goto ds
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = uN
	if uN != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ds:
	if uL == 1 {
		goto dq
	}
	lL = m.G11
	uO = *(*int32)(unsafe.Add(a, uint32(lL)))
	if uO < 1073741824 {
		uW = uO
		lM = lL
		goto dr
	}
	c7 = lL
	goto a3
h1:
	Mw = m.Env.PyObject_GetAttr(m, h, uP)
	a = m.M
	bP = Mw
	goto h2
h3:
	uR = 0
	Mx = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[83])))
	uS = m.Env.PySequence_Contains(m, bP, My)
	a = m.M
	if !(uR <= uS) {
		oE = uR
		oF = 1555
		oG = 0
		oH = bP
		goto aI
	}
	uT = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < uT {
		goto dt
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = uU
	if uU != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
dt:
	Mz = m.G12
	MA = m.G11
	if uS != 0 {
		goto h4
	}
	gY = Mz
h5:
	uV = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < uV {
		c7 = gY
		goto a3
	}
	uW = uV
	lM = gY
	goto dr
h4:
	gY = MA
	goto h5
hY:
	ME = m.Env.PyObject_GetAttr(m, h, uY)
	a = m.M
	gZ = ME
	goto hZ
h0:
	c8 = 0
	MF = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(MF)+uint32(_consts[84])))
	u0 = m.Env.PySequence_Contains(m, gZ, MG)
	a = m.M
	if !(c8 <= u0) {
		fY = 1556
		fZ = c8
		goto l
	}
	lO = *(*int32)(unsafe.Add(a, uint32(b)+220))
	u1 = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < u1 {
		goto du
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(lO))) = u2
	if u2 != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
du:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	if u0 != 1 {
		goto h6
	}
	MH = Fn2789(m, L, bh)
	a = m.M
	if MH == -1 {
		fY = 1557
		fZ = c8
		goto l
	}
h6:
	MI = m.G5
	if I == MI {
		goto u
	}
	MJ = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[85])))
	MK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	u4 = *(*int32)(unsafe.Add(a, uint32(MK)+72))
	if u4 == 0 {
		goto h7
	}
	ML = m.T0[u4].(func(*base.Module, int32, int32) int32)(m, h, u3)
	a = m.M
	bQ = ML
h8:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bQ
	if bQ != 0 {
		goto h9
	}
	fY = 1561
	fZ = c8
	goto l
u:
	MS = m.G1
	MT = *(*int32)(unsafe.Add(a, uint32(MS)+uint32(_consts[86])))
	vf = Fn2441(m, MT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = vf
	if vf == 0 {
		oD = c8
		goto aJ
	}
	MU = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(MU)+uint32(_consts[56])))
	MV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vh = *(*int32)(unsafe.Add(a, uint32(MV)+72))
	if vh == 0 {
		goto ia
	}
	MW = m.T0[vh].(func(*base.Module, int32, int32) int32)(m, l0, vg)
	a = m.M
	lQ = MW
ib:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = lQ
	if lQ == 0 {
		oD = c8
		goto aJ
	}
	lR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	MY = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	MZ = m.G22
	if MY == MZ {
		goto ic
	}
	g2 = b + 128 | qe
	fw = 0
	g3 = -2147483645
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bh
	M0 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = M0
	M1 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	M2 = Fn2447(m, M1, g2, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = M2
	Fn2410(m, fw)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(b)+248))
	vm = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < vm {
		goto dv
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = vn
	if vn != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, lW)
	a = m.M
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	lX = *(*int32)(unsafe.Add(a, uint32(b)+244))
	vo = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < vo {
		goto dw
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(lX))) = vp
	if vp != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, lX)
	a = m.M
dw:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fx
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if g4 == fx {
		oD = fx
		goto aJ
	}
	vq = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < vq {
		goto dx
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = vr
	if vr != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = l0
	vs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < vs {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = vs + 1
id:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l0
	M3 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(M3)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fy
	if fy == 0 {
		oC = fx
		goto aK
	}
	vt = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < vt {
		vu = fy
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = vt + 1
	M4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	vu = M4
ie:
	M5 = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(M5)+uint32(_consts[88])))
	M7 = m.Env.PyObject_VectorcallMethod(m, M6, b+128, int32(-2147483644), vu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = M7
	M8 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2410(m, M8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	lY = *(*int32)(unsafe.Add(a, uint32(b)+248))
	vv = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < vv {
		goto dy
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(lY))) = vw
	if vw != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, lY)
	a = m.M
dy:
	vx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = vx
	vy = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if vy == vx {
		oC = fx
		goto aK
	}
	vz = 0
	M9 = m.Env.PyDict_SetItem(m, G, bh, vy)
	a = m.M
	if M9 < vz {
		oC = vz
		goto aK
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	vA = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < vA {
		goto dz
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = vB
	if vB != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, lZ)
	a = m.M
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	Na = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Z = c7
	ac = h
	ah = lB
	ai = bh
	ub = Na
	goto hD
h7:
	MM = m.Env.PyObject_GetAttr(m, h, u3)
	a = m.M
	bQ = MM
	goto h8
h9:
	u5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < u5 {
		goto dA
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = u6
	if u6 != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	MN = m.G5
	if bQ != MN {
		goto u
	}
	u7 = 0
	u8 = m.Env.PySequence_Contains(m, I, bh)
	a = m.M
	if !(u7 <= u8) {
		Cz = 1562
		goto cm
	}
	if u8 != 1 {
		goto u
	}
	g0 = Fn2444(m, I, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g0
	if g0 == 0 {
		Cz = 1564
		goto cm
	}
	MO = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(MO)+uint32(_consts[85])))
	MP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	va = *(*int32)(unsafe.Add(a, uint32(MP)+76))
	if va == 0 {
		goto ig
	}
	MQ = m.T0[va].(func(*base.Module, int32, int32, int32) int32)(m, h, u9, g0)
	a = m.M
	vb = MQ
ih:
	vc = 0
	if vc <= vb {
		goto ii
	}
	g1 = 0
	CL = g1
	CM = vc
	CN = g1
	CO = 1564
	CP = g1
	CQ = g1
	goto cj
ig:
	MR = m.Env.PyObject_SetAttr(m, h, u9, g0)
	a = m.M
	vb = MR
	goto ih
ii:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+220))
	vd = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < vd {
		goto dB
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = ve
	if ve != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	goto u
ia:
	MX = m.Env.PyObject_GetAttr(m, l0, vg)
	a = m.M
	lQ = MX
	goto ib
ic:
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(lR)+12))
	vi = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < vi {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = vi + 1
ij:
	vj = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < vj {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(lS))) = vj + 1
ik:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lS
	lU = 4
	lV = b + 128
	vk = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < vk {
		g2 = lV
		fw = fv
		g3 = lU
		goto a4
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(lT))) = vl
	if vl != 0 {
		g2 = lV
		fw = fv
		g3 = lU
		goto a4
	}
	m.Env.X_Py_Dealloc(m, lT)
	a = m.M
	g2 = lV
	fw = fv
	g3 = lU
	goto a4
dl:
	NY = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(NY)+uint32(_consts[89])))
	wL = *(*int32)(unsafe.Add(a, uint32(mr)))
	if 1073741823 < wL {
		az = mr
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(mr))) = wL + 1
	NZ = m.G1
	N0 = *(*int32)(unsafe.Add(a, uint32(NZ)+uint32(_consts[89])))
	az = N0
il:
	N1 = m.G5
	wM = *(*int32)(unsafe.Add(a, uint32(N1)))
	if 1073741823 < wM {
		goto im
	}
	N2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(N2))) = wM + 1
im:
	wN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = wN
	N3 = m.G1
	N4 = *(*int32)(unsafe.Add(a, uint32(N3)+uint32(_consts[90])))
	fE = Fn2441(m, N4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fE
	N5 = m.G5
	if fE != 0 {
		goto in
	}
	ov = N5
	ow = 0
	ox = wN
	goto aM
hL:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	vK = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < vK {
		goto dC
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = vL
	if vL != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
dC:
	l7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l7
	fz = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = l7
	fA = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fA
	if fA == -1 {
		a6 = 0
		i = a6
		j = a6
		k = a6
		l = a6
		n = a6
		o = a6
		p = a6
		q = a6
		r = fz
		s = Z
		t = ac
		u = ah
		v = ai
		w = L
		x = U
		y = I
		z = c
		A = G
		B = g
		C = F
		D = a6
		O = 1573
		P = l7
		Q = a6
		goto a
	}
	Nf = m.G12
	Ng = m.G11
	if fA < 2 {
		goto io
	}
	fB = Nf
ip:
	vM = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < vM {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = vM + 1
iq:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g7
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = g7
	Nh = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(Nh)+uint32(_consts[42])))
	fC = Fn2441(m, Ni)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fC
	if fC == g7 {
		goto cr
	}
	Nj = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(Nj)+uint32(_consts[43])))
	Nk = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	vO = *(*int32)(unsafe.Add(a, uint32(Nk)+72))
	if vO == 0 {
		goto ir
	}
	Nl = m.T0[vO].(func(*base.Module, int32, int32) int32)(m, fC, vN)
	a = m.M
	l8 = Nl
is:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = l8
	if l8 == 0 {
		goto cr
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	vP = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < vP {
		goto dD
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(l9))) = vQ
	if vQ != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, l9)
	a = m.M
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	if fA < 2 {
		goto it
	}
	vR = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[91])))
	vS = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741824 <= vS {
		c9 = ma
		goto dE
	}
	vV = vS
	vW = ma
	vX = vR + 811808
iu:
	*(*int32)(unsafe.Add(a, uint32(vW))) = vV + 1
	Nn = *(*int32)(unsafe.Add(a, uint32(vX)))
	c9 = Nn
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c9
	No = m.G5
	if c9 != No {
		as = c9
		goto iv
	}
	Np = m.G1
	Nq = *(*int32)(unsafe.Add(a, uint32(Np)+uint32(_consts[92])))
	as = Nq
iv:
	vY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < vY {
		g8 = c9
		goto iw
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = vY + 1
	Nr = *(*int32)(unsafe.Add(a, uint32(b)+248))
	g8 = Nr
iw:
	vZ = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < vZ {
		goto dF
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = v0
	if v0 != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	Ns = m.G5
	if fz != Ns {
		g9 = fz
		goto ix
	}
	Nt = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[92])))
	g9 = Nu
ix:
	v1 = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < v1 {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = v1 + 1
iy:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = g9
	Nv = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(Nv)+uint32(_consts[44])))
	Nw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v3 = *(*int32)(unsafe.Add(a, uint32(Nw)+72))
	if v3 == 0 {
		goto iz
	}
	Nx = m.T0[v3].(func(*base.Module, int32, int32) int32)(m, d, v2)
	a = m.M
	ha = Nx
iA:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ha
	v4 = 0
	mc = 1575
	if ha == v4 {
		goto cs
	}
	Nz = m.G1
	fD = m.Env.PyObject_Repr(m, ha)
	a = m.M
	if fD != 0 {
		goto iB
	}
	v5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = v5
	Cl = mc
	Cm = v5
	Cn = as
	goto cq
io:
	fB = Ng
	goto ip
ir:
	Nm = m.Env.PyObject_GetAttr(m, fC, vN)
	a = m.M
	l8 = Nm
	goto is
it:
	vT = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[93])))
	vU = *(*int32)(unsafe.Add(a, uint32(mb)))
	if 1073741823 < vU {
		c9 = mb
		goto dE
	}
	vV = vU
	vW = mb
	vX = vT + 807480
	goto iu
iz:
	Ny = m.Env.PyObject_GetAttr(m, d, v2)
	a = m.M
	ha = Ny
	goto iA
iB:
	NA = *(*int32)(unsafe.Add(a, uint32(Nz)+uint32(_consts[94])))
	NB = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	NC = m.G25
	if NB != NC {
		goto iC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fD
	bR = fD
iD:
	me = *(*int32)(unsafe.Add(a, uint32(b)+240))
	v6 = *(*int32)(unsafe.Add(a, uint32(me)))
	if 1073741823 < v6 {
		goto dG
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(me))) = v7
	if v7 != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, me)
	a = m.M
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	if fA < 2 {
		goto iE
	}
	v8 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[95])))
	v9 = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741824 <= v9 {
		da = mf
		goto dH
	}
	wc = mf
	wd = v9
	we = v8 + 810060
iF:
	*(*int32)(unsafe.Add(a, uint32(wc))) = wd + 1
	ND = *(*int32)(unsafe.Add(a, uint32(we)))
	da = ND
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = da
	NE = m.G5
	if da != NE {
		a7 = da
		goto iG
	}
	NF = m.G1
	NG = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[92])))
	a7 = NG
iG:
	wf = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < wf {
		hb = da
		goto iH
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = wf + 1
	NH = *(*int32)(unsafe.Add(a, uint32(b)+240))
	hb = NH
iH:
	wg = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < wg {
		goto dI
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = wh
	if wh != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
dI:
	wi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = wi
	mh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = mh
	hc = m.G1
	NI = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = NI
	wj = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = wj
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = wj
	NJ = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = NJ
	NK = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = NK
	NL = *(*int32)(unsafe.Add(a, uint32(mh)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
	NM = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bR
	NN = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a7
	NO = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	wk = NN + (NM + NL) + NO + 133
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = wk
	wl = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	hd = 25
	he = 31
	hf = 2
	hg = 7
	wm = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	wn = *(*int32)(unsafe.Add(a, uint32(mh)+16))
	wo = *(*int32)(unsafe.Add(a, uint32(as)+16))
	wp = wl<<(uint(hd)%32)>>(uint(he)%32) + int32(uint32(wl)>>(uint(hf)%32))&hg | (wm<<(uint(hd)%32)>>(uint(he)%32) + int32(uint32(wm)>>(uint(hf)%32))&hg | (wn<<(uint(hd)%32)>>(uint(he)%32) + int32(uint32(wn)>>(uint(hf)%32))&hg | (wo<<(uint(hd)%32)>>(uint(he)%32) + int32(uint32(wo)>>(uint(hf)%32))&hg)))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = wp
	wq = Fn2671(m, b+128, 9, wk, wp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = wq
	if wq != 0 {
		goto iI
	}
	oy = wi
	oz = mc
	oA = a7
	oB = as
	goto aL
iC:
	md = Fn2783(m, fD, NA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = md
	if md == 0 {
		goto cs
	}
	bR = md
	goto iD
iE:
	wa = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[100])))
	wb = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < wb {
		da = mg
		goto dH
	}
	wc = mg
	wd = wb
	we = wa + 811064
	goto iF
iI:
	wr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < wr {
		goto dJ
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ws
	if ws != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
dJ:
	mi = *(*int32)(unsafe.Add(a, uint32(b)+248))
	wt = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < wt {
		goto dK
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(mi))) = wu
	if wu != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, mi)
	a = m.M
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	wv = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < wv {
		goto dL
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ww
	if ww != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	wx = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < wx {
		goto dM
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = wy
	if wy != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dM:
	mj = *(*int32)(unsafe.Add(a, uint32(b)+244))
	NP = *(*int32)(unsafe.Add(a, uint32(mj)+4))
	NQ = m.G22
	if NP != NQ {
		hh = -2147483646
		hi = bk
		goto a5
	}
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(mj)+8))
	wz = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < wz {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(mk))) = wz + 1
iJ:
	wA = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < wA {
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(ml))) = wA + 1
iK:
	mm = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ml
	mn = 3
	mo = b + 80
	wB = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < wB {
		hh = mn
		hi = mo
		goto a5
	}
	wC = wB + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = wC
	if wC != 0 {
		hh = mn
		hi = mo
		goto a5
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
	hh = mn
	hi = mo
a5:
	NR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = NR
	NS = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = NS
	NT = m.G57
	NU = *(*int32)(unsafe.Add(a, uint32(NT)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = NU
	NV = *(*int32)(unsafe.Add(a, uint32(b)+244))
	NW = Fn2447(m, NV, hi, hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = NW
	NX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn2410(m, NX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	mp = *(*int32)(unsafe.Add(a, uint32(b)+240))
	wD = *(*int32)(unsafe.Add(a, uint32(mp)))
	if 1073741823 < wD {
		goto dN
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(mp))) = wE
	if wE != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, mp)
	a = m.M
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	mq = *(*int32)(unsafe.Add(a, uint32(b)+244))
	wF = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < wF {
		goto dO
	}
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(mq))) = wG
	if wG != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, mq)
	a = m.M
dO:
	wH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = wH
	hj = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if hj == 0 {
		wI = 0
		oy = wH
		oz = 1574
		oA = wI
		oB = wI
		goto aL
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < wJ {
		goto dP
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = wK
	if wK != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	at = fB
	au = fz
	goto dl
in:
	N6 = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	N7 = m.G22
	if N6 != N7 {
		hk = -2147483647
		hl = bk
		goto a6
	}
	ms = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	wO = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < wO {
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(ms))) = wO + 1
iL:
	wP = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < wP {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(mt))) = wP + 1
iM:
	mu = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mt
	mv = 2
	mw = b + 80
	wQ = *(*int32)(unsafe.Add(a, uint32(mu)))
	if 1073741823 < wQ {
		hk = mv
		hl = mw
		goto a6
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(mu))) = wR
	if wR != 0 {
		hk = mv
		hl = mw
		goto a6
	}
	m.Env.X_Py_Dealloc(m, mu)
	a = m.M
	hk = mv
	hl = mw
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	N8 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N8
	N9 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Oa = Fn2447(m, N9, hl, hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Oa
	Ob = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2410(m, Ob)
	a = m.M
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hm
	mx = *(*int32)(unsafe.Add(a, uint32(b)+240))
	wS = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < wS {
		goto dQ
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(mx))) = wT
	if wT != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, mx)
	a = m.M
dQ:
	wU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = wU
	aA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Oc = m.G5
	if aA == wU {
		h9 = Oc
		ia = hm
		goto s
	}
	wV = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	Od = m.G32
	if wV == Od {
		goto iN
	}
	Oe = m.G37
	if wV != Oe {
		goto iO
	}
	wW = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if wW != 3 {
		fF = wW
		goto dR
	}
	wX = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	my = *(*int32)(unsafe.Add(a, uint32(wX)))
	wY = *(*int32)(unsafe.Add(a, uint32(my)))
	if 1073741823 < wY {
		mz = wX
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(my))) = wY + 1
	Of = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	mz = Of
iP:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = my
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+4))
	wZ = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < wZ {
		w0 = mz
		goto iQ
	}
	*(*int32)(unsafe.Add(a, uint32(mA))) = wZ + 1
	Og = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	w0 = Og
iQ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(w0)+8))
	w1 = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < w1 {
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(mB))) = w1 + 1
iR:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mB
dS:
	mG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	w8 = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < w8 {
		goto dT
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(mG))) = w9
	if w9 != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, mG)
	a = m.M
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
a7:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+240))
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fG
	ap = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fG
	am = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fG
	Ox = m.G5
	Oy = m.G11
	Oz = m.G12
	xk = base.B2i32(aj == Oz) | (base.B2i32(aj == Oy) | base.B2i32(aj == Ox))
	if xk != 1 {
		goto iS
	}
	OA = m.G12
	xu = base.B2i32(aj == OA)
	goto cw
iO:
	Op = m.G5
	ao = m.Env.PyObject_GetIter(m, aA)
	a = m.M
	if ao == 0 {
		h9 = Op
		ia = hm
		goto s
	}
	mH = *(*int32)(unsafe.Add(a, uint32(b)+252))
	xa = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < xa {
		goto dU
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = xb
	if xb != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
dU:
	xc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = xc
	Oq = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(Oq)+112))
	xd = m.T0[hn].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = xd
	Or = m.G1
	if xd != 0 {
		goto iT
	}
	os = Or + 21106
	ot = xc
	goto aO
iU:
	mD = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mD
	w5 = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < w5 {
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(mD))) = w5 + 1
iV:
	mE = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mE
	w6 = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < w6 {
		goto iW
	}
	*(*int32)(unsafe.Add(a, uint32(mE))) = w6 + 1
iW:
	mF = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mF
	w7 = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < w7 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(mF))) = w7 + 1
	goto dS
dR:
	if fF < 4 {
		goto iX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	Oh = m.G1
	Oi = m.G26
	Oj = *(*int32)(unsafe.Add(a, uint32(Oi)))
	Ok = m.Env.PyErr_Format(m, Oj, Oh+104471, b+32)
	a = m.M
	ou = hm
	goto aN
iN:
	w2 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if w2 == 3 {
		goto iU
	}
	fF = w2
	goto dR
iX:
	mC = 0
	Ol = m.G5
	if fF < mC {
		h9 = Ol
		ia = mC
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fF
	w3 = m.G1
	if fF == 1 {
		goto iY
	}
	w4 = 21106
iZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w3 + w4
	Om = m.G26
	On = *(*int32)(unsafe.Add(a, uint32(Om)))
	Oo = m.Env.PyErr_Format(m, On, w3+41674, b+48)
	a = m.M
	ou = mC
	goto aN
iY:
	w4 = 104795
	goto iZ
iT:
	xe = m.T0[hn].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = xe
	Os = m.G1
	if xe == 0 {
		os = Os + 104795
		ot = 1
		goto aO
	}
	xf = m.T0[hn].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = xf
	Ot = m.G1
	if xf == 0 {
		os = Ot + 21106
		ot = 2
		goto aO
	}
	xg = 0
	Ou = m.T0[hn].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	Ov = Fn2681(m, Ou, 3)
	a = m.M
	Ow = m.G5
	if !(xg <= Ov) {
		xh = 0
		Cg = xg
		Ch = Ow
		Ci = xh
		Cj = ao
		Ck = xh
		goto ct
	}
	xi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < xi {
		goto a7
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = xj
	if xj != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto a7
iS:
	xl = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	OB = m.G5
	if 0 <= xl {
		xu = xl
		goto cw
	}
	B7 = OB
	B8 = 1585
	B9 = fG
	Ca = 0
	goto cv
a8:
	B7 = oq
	B8 = xC
	B9 = 0
	Ca = or
	goto cv
v:
	B6 = 0
	b0 = h5
	b1 = h6
	b2 = B6
	b3 = h7
	b4 = B6
	b5 = h8
	goto i
f7:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ho
	OK = m.G1
	OL = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[101])))
	fJ = Fn2441(m, OL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fJ
	OM = m.G5
	xC = 1588
	if fJ == ho {
		oq = OM
		or = ho
		goto a8
	}
	ON = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(ON)+uint32(_consts[102])))
	OO = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	xE = *(*int32)(unsafe.Add(a, uint32(OO)+72))
	if xE == 0 {
		goto i0
	}
	OP = m.T0[xE].(func(*base.Module, int32, int32) int32)(m, fJ, xD)
	a = m.M
	mJ = OP
i1:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mJ
	OR = m.G5
	if mJ == 0 {
		oq = OR
		or = ho
		goto a8
	}
	mK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	xF = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < xF {
		goto dV
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(mK))) = xG
	if xG != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, mK)
	a = m.M
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	mL = *(*int32)(unsafe.Add(a, uint32(b)+240))
	OS = *(*int32)(unsafe.Add(a, uint32(mL)+4))
	OT = m.G22
	if OS != OT {
		hp = -2147483647
		hq = bk
		goto a9
	}
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(mL)+8))
	xH = *(*int32)(unsafe.Add(a, uint32(mM)))
	if 1073741823 < xH {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(mM))) = xH + 1
i2:
	xI = *(*int32)(unsafe.Add(a, uint32(mN)))
	if 1073741823 < xI {
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(mN))) = xI + 1
i3:
	mO = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mN
	mP = 2
	mQ = b + 80
	xJ = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < xJ {
		hp = mP
		hq = mQ
		goto a9
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = xK
	if xK != 0 {
		hp = mP
		hq = mQ
		goto a9
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
	hp = mP
	hq = mQ
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	OU = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = OU
	OV = *(*int32)(unsafe.Add(a, uint32(b)+240))
	OW = Fn2447(m, OV, hq, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = OW
	OX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn2410(m, OX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	mR = *(*int32)(unsafe.Add(a, uint32(b)+240))
	xL = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < xL {
		goto dW
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(mR))) = xM
	if xM != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, mR)
	a = m.M
dW:
	mS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mS
	bS = *(*int32)(unsafe.Add(a, uint32(b)+252))
	OY = m.G5
	if bS == mS {
		oq = OY
		or = mS
		goto a8
	}
	OZ = m.G12
	if bS == OZ {
		goto dX
	}
	O0 = m.G11
	if bS == O0 {
		goto dX
	}
	O1 = m.G5
	if bS != O1 {
		goto i4
	}
dX:
	O2 = m.G12
	xP = base.B2i32(bS != O2)
	hs = bS
i5:
	xQ = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < xQ {
		goto dY
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = xR
	if xR != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	O5 = m.G5
	if xP != 0 {
		goto i6
	}
	f = O5
	V = az
	goto m
i0:
	OQ = m.Env.PyObject_GetAttr(m, fJ, xD)
	a = m.M
	mJ = OQ
	goto i1
i4:
	xN = 0
	xO = m.Env.PyObject_IsTrue(m, bS)
	a = m.M
	O3 = m.G5
	if !(xN <= xO) {
		hr = 0
		i = xN
		j = hr
		k = am
		l = ap
		n = aj
		o = O3
		p = az
		q = at
		r = au
		s = Z
		t = ac
		u = ah
		v = ai
		w = L
		x = U
		y = I
		z = c
		A = G
		B = g
		C = F
		D = hr
		O = xC
		P = hr
		Q = hr
		goto a
	}
	O4 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	xP = base.B2i32(xO == 0)
	hs = O4
	goto i5
i6:
	O6 = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(O6)+uint32(_consts[103])))
	xS = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < xS {
		fK = mT
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(mT))) = xS + 1
	O7 = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(O7)+uint32(_consts[103])))
	fK = O8
i7:
	xT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < xT {
		goto dZ
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = xU
	if xU != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l0
	xV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < xV {
		goto i8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = xV + 1
i8:
	mU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mU
	O9 = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(O9)+uint32(_consts[79])))
	Pb = m.G5
	mV = 1590
	bp = Fn2441(m, Pa)
	a = m.M
	if bp == mU {
		h5 = Pb
		h6 = fK
		h7 = mV
		h8 = mU
		goto v
	}
	Pc = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	Pd = m.G22
	if Pc == Pd {
		goto i9
	}
	bT = bp
	ht = -2147483646
	hu = bk
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	Pe = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Pe
	Pf = Fn2447(m, bT, hu, ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Pf
	Pg = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2410(m, Pg)
	a = m.M
	x0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = x0
	x1 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < x1 {
		goto d0
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = x2
	if x2 != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
d0:
	x3 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Ph = m.G5
	if x3 == 0 {
		h5 = Ph
		h6 = fK
		h7 = mV
		h8 = x0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x3
	Pi = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Pi
	mZ = 0
	Pj = m.G1
	Pk = *(*int32)(unsafe.Add(a, uint32(Pj)+uint32(_consts[104])))
	Pl = m.Env.PyObject_VectorcallMethod(m, Pk, b+80, int32(-2147483646), mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Pl
	Pm = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn2410(m, Pm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	x4 = *(*int32)(unsafe.Add(a, uint32(m0)))
	if 1073741823 < x4 {
		goto d1
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(m0))) = x5
	if x5 != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, m0)
	a = m.M
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	x6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Pn = m.G5
	if x6 != 0 {
		goto ja
	}
	hv = 0
	i = mZ
	j = hv
	k = am
	l = ap
	n = aj
	o = Pn
	p = fK
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = hv
	O = mV
	P = hv
	Q = hv
	goto a
i9:
	mW = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mW
	fL = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	xW = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < xW {
		goto jb
	}
	*(*int32)(unsafe.Add(a, uint32(mW))) = xW + 1
jb:
	xX = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < xX {
		goto jc
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = xX + 1
jc:
	mX = 3
	mY = b + 80
	xY = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < xY {
		bT = fL
		ht = mX
		hu = mY
		goto ba
	}
	xZ = xY + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = xZ
	if xZ != 0 {
		bT = fL
		ht = mX
		hu = mY
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	bT = fL
	ht = mX
	hu = mY
	goto ba
ja:
	Po = m.G5
	x7 = *(*int32)(unsafe.Add(a, uint32(Po)))
	if 1073741823 < x7 {
		goto d2
	}
	Pp = m.G5
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(Pp))) = x8
	if x8 != 0 {
		goto d2
	}
	Pq = m.G5
	m.Env.X_Py_Dealloc(m, Pq)
	a = m.M
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	f = x6
	V = fK
	goto m
f9:
	x9 = 0
	ya = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	if x9 <= ya {
		yb = ya
		goto ga
	}
	h5 = f
	h6 = V
	h7 = 1592
	h8 = x9
	goto v
cA:
	h5 = f
	h6 = V
	h7 = 1593
	h8 = m1
	goto v
d3:
	B5 = 0
	oj = B2
	ok = f
	ol = V
	om = B5
	on = B3
	oo = B4
	op = B5
	goto cD
cz:
	PU = m.G1
	yH = *(*int32)(unsafe.Add(a, uint32(PU)+uint32(_consts[56])))
	PV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	yI = *(*int32)(unsafe.Add(a, uint32(PV)+72))
	if yI == 0 {
		goto jd
	}
	PW = m.T0[yI].(func(*base.Module, int32, int32) int32)(m, l0, yH)
	a = m.M
	db = PW
je:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = db
	nb = 1599
	if db == 0 {
		goto d4
	}
	PY = m.G1
	yJ = *(*int32)(unsafe.Add(a, uint32(PY)+uint32(_consts[105])))
	PZ = *(*int32)(unsafe.Add(a, uint32(db)+4))
	yK = *(*int32)(unsafe.Add(a, uint32(PZ)+72))
	if yK == 0 {
		goto jf
	}
	P0 = m.T0[yK].(func(*base.Module, int32, int32) int32)(m, db, yJ)
	a = m.M
	e = P0
jg:
	if e == 0 {
		goto d4
	}
	nc = *(*int32)(unsafe.Add(a, uint32(b)+252))
	yL = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < yL {
		goto d5
	}
	yM = yL + -1
	*(*int32)(unsafe.Add(a, uint32(nc))) = yM
	if yM != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, nc)
	a = m.M
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hB {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hB + 1
	if hB == 1073741823 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hB + 2
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	yN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < yN {
		goto d7
	}
	yO = yN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = yO
	if yO != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d7:
	P2 = m.G1
	yP = 0
	P3 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	P4 = *(*int32)(unsafe.Add(a, uint32(P2)+uint32(_consts[103])))
	yQ = Fn2674(m, P3, P4)
	a = m.M
	if yQ < yP {
		bY = nb
		bZ = yP
		goto d
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if yQ != 0 {
		goto jh
	}
	yR = 0
	P5 = m.G1
	P6 = *(*int32)(unsafe.Add(a, uint32(P5)+uint32(_consts[41])))
	yS = Fn2674(m, hC, P6)
	a = m.M
	if yS < yR {
		h3 = yR
		h4 = nb
		goto w
	}
	nd = *(*int32)(unsafe.Add(a, uint32(b)+252))
	yT = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < yT {
		goto d8
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(nd))) = yU
	if yU != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, nd)
	a = m.M
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	if yS != 0 {
		goto d9
	}
	aa = V
n:
	nL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nL
	Ay = 1615
	Rk = m.G1
	Rl = *(*int32)(unsafe.Add(a, uint32(Rk)+uint32(_consts[106])))
	bs = Fn2441(m, Rl)
	a = m.M
	if bs != 0 {
		goto ji
	}
	bu = f
	bv = aa
	bw = e
	bx = Ay
	by = 0
	bz = nL
	goto c
gb:
	PA = m.Env.PyObject_GetAttr(m, fM, yc)
	a = m.M
	aB = PA
	goto gc
gd:
	PE = m.Env.PyObject_GetAttr(m, d, yh)
	a = m.M
	hw = PE
	goto ge
gf:
	PG = *(*int32)(unsafe.Add(a, uint32(PF)+uint32(_consts[94])))
	PH = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	PI = m.G25
	if PH != PI {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hx
jk:
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ym = *(*int32)(unsafe.Add(a, uint32(m4)))
	if 1073741823 < ym {
		goto ea
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(m4))) = yn
	if yn != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, m4)
	a = m.M
ea:
	yo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = yo
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = m5
	yp = m.G1
	PJ = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = PJ
	PK = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = PK
	PL = *(*int32)(unsafe.Add(a, uint32(m5)+8))
	yq = PL + 142
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yq
	yr = *(*int32)(unsafe.Add(a, uint32(m5)+16))
	ys = yr<<25>>31 + int32(uint32(yr)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ys
	yt = Fn2671(m, b+116, 3, yq, ys)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = yt
	if yt != 0 {
		goto jl
	}
	B2 = yo
	B3 = yj
	B4 = aB
	goto d3
jj:
	yl = Fn2783(m, hx, PG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = yl
	if yl == 0 {
		oi = m3
		goto cC
	}
	goto jk
jl:
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	yu = *(*int32)(unsafe.Add(a, uint32(m6)))
	if 1073741823 < yu {
		goto eb
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(m6))) = yv
	if yv != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, m6)
	a = m.M
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	PM = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	PN = m.G22
	if PM == PN {
		goto jm
	}
	hy = -2147483646
	bU = aB
	hz = bk
bb:
	PO = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = PO
	PP = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = PP
	PQ = m.G57
	PR = *(*int32)(unsafe.Add(a, uint32(PQ)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = PR
	PS = Fn2447(m, bU, hz, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = PS
	PT = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn2410(m, PT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	na = *(*int32)(unsafe.Add(a, uint32(b)+240))
	yA = *(*int32)(unsafe.Add(a, uint32(na)))
	if 1073741823 < yA {
		goto ec
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(na))) = yB
	if yB != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, na)
	a = m.M
ec:
	yC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = yC
	yD = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < yD {
		goto ed
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = yE
	if yE != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ed:
	hA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if hA != 0 {
		goto jn
	}
	B2 = yC
	B3 = 1593
	B4 = 0
	goto d3
jm:
	m7 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = m7
	fN = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	yw = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < yw {
		goto jo
	}
	*(*int32)(unsafe.Add(a, uint32(m7))) = yw + 1
jo:
	yx = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < yx {
		goto jp
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = yx + 1
jp:
	m8 = 3
	m9 = b + 80
	yy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < yy {
		hy = m8
		bU = fN
		hz = m9
		goto bb
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = yz
	if yz != 0 {
		hy = m8
		bU = fN
		hz = m9
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	hy = m8
	bU = fN
	hz = m9
	goto bb
jn:
	yF = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < yF {
		goto ee
	}
	yG = yF + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = yG
	if yG != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	goto cz
jd:
	PX = m.Env.PyObject_GetAttr(m, l0, yH)
	a = m.M
	db = PX
	goto je
d4:
	B1 = 0
	b0 = f
	b1 = V
	b2 = B1
	b3 = nb
	b4 = fG
	b5 = B1
	goto i
jf:
	P1 = m.Env.PyObject_GetAttr(m, db, yJ)
	a = m.M
	e = P1
	goto jg
d:
	b0 = f
	b1 = V
	b2 = e
	b3 = bY
	b4 = 0
	b5 = bZ
	goto i
w:
	B0 = 0
	oj = h3
	ok = f
	ol = V
	om = e
	on = h4
	oo = B0
	op = B0
	goto cD
ef:
	b0 = f
	b1 = V
	b2 = e
	b3 = 1602
	b4 = 0
	b5 = y9
	goto i
b:
	b0 = f
	b1 = V
	b2 = e
	b3 = ba
	b4 = bb
	b5 = 0
	goto i
bc:
	b0 = f
	b1 = V
	b2 = e
	b3 = 1608
	b4 = 0
	b5 = oh
	goto i
d9:
	if xk == 0 {
		goto jq
	}
	P7 = m.G12
	yZ = base.B2i32(aj == P7)
jr:
	if yZ == 0 {
		goto eg
	}
	hD = 0
	P8 = m.G1
	P9 = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[103])))
	y0 = Fn2674(m, e, P9)
	a = m.M
	if y0 < hD {
		y3 = hD
		goto eh
	}
	if y0 == 0 {
		goto eg
	}
	Qa = m.G1
	Qb = *(*int32)(unsafe.Add(a, uint32(Qa)+uint32(_consts[42])))
	fO = Fn2441(m, Qb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fO
	hE = 1601
	if fO == 0 {
		ba = hE
		bb = hD
		goto b
	}
	Qc = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(Qc)+uint32(_consts[43])))
	Qd = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	y2 = *(*int32)(unsafe.Add(a, uint32(Qd)+72))
	if y2 == 0 {
		goto js
	}
	Qe = m.T0[y2].(func(*base.Module, int32, int32) int32)(m, fO, y1)
	a = m.M
	ne = Qe
jt:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ne
	if ne == 0 {
		ba = hE
		bb = hD
		goto b
	}
	nf = *(*int32)(unsafe.Add(a, uint32(b)+240))
	y4 = *(*int32)(unsafe.Add(a, uint32(nf)))
	if 1073741823 < y4 {
		goto ei
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(nf))) = y5
	if y5 != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, nf)
	a = m.M
ei:
	y6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = y6
	Qg = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[109])))
	Qh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y8 = *(*int32)(unsafe.Add(a, uint32(Qh)+72))
	if y8 == y6 {
		goto ju
	}
	Qi = m.T0[y8].(func(*base.Module, int32, int32) int32)(m, d, y7)
	a = m.M
	hF = Qi
jv:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hF
	y9 = 0
	if hF == y9 {
		goto ef
	}
	Qk = m.G1
	hG = m.Env.PyObject_Repr(m, hF)
	a = m.M
	if hG != 0 {
		goto jw
	}
	za = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = za
	ba = 1602
	bb = za
	goto b
jh:
	yV = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < yV {
		goto ej
	}
	yW = yV + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = yW
	if yW != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	goto d9
eg:
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hK
	QA = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(QA)+uint32(_consts[101])))
	br = Fn2441(m, QB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = br
	fQ = 1606
	if br == hK {
		bY = fQ
		bZ = hK
		goto d
	}
	QC = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(QC)+uint32(_consts[102])))
	QD = *(*int32)(unsafe.Add(a, uint32(br)+4))
	zG = *(*int32)(unsafe.Add(a, uint32(QD)+72))
	if zG == 0 {
		goto jx
	}
	QE = m.T0[zG].(func(*base.Module, int32, int32) int32)(m, br, zF)
	a = m.M
	nr = QE
jy:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nr
	if nr == 0 {
		bY = fQ
		bZ = hK
		goto d
	}
	zH = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < zH {
		goto ek
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = zI
	if zI != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	ns = *(*int32)(unsafe.Add(a, uint32(b)+244))
	QG = *(*int32)(unsafe.Add(a, uint32(ns)+4))
	QH = m.G22
	if QG != QH {
		hL = -2147483647
		hM = bk
		goto bd
	}
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = nt
	nu = *(*int32)(unsafe.Add(a, uint32(ns)+8))
	zJ = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < zJ {
		goto jz
	}
	*(*int32)(unsafe.Add(a, uint32(nt))) = zJ + 1
jz:
	zK = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < zK {
		goto jA
	}
	*(*int32)(unsafe.Add(a, uint32(nu))) = zK + 1
jA:
	nv = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nu
	nw = 2
	nx = b + 80
	zL = *(*int32)(unsafe.Add(a, uint32(nv)))
	if 1073741823 < zL {
		hL = nw
		hM = nx
		goto bd
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(nv))) = zM
	if zM != 0 {
		hL = nw
		hM = nx
		goto bd
	}
	m.Env.X_Py_Dealloc(m, nv)
	a = m.M
	hL = nw
	hM = nx
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	QI = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = QI
	QJ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	QK = Fn2447(m, QJ, hM, hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = QK
	QL = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn2410(m, QL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	ny = *(*int32)(unsafe.Add(a, uint32(b)+244))
	zN = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < zN {
		goto el
	}
	zO = zN + -1
	*(*int32)(unsafe.Add(a, uint32(ny))) = zO
	if zO != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, ny)
	a = m.M
el:
	nz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nz
	bV = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bV == nz {
		bY = fQ
		bZ = nz
		goto d
	}
	QM = m.G12
	if bV == QM {
		goto em
	}
	QN = m.G11
	if bV == QN {
		goto em
	}
	QO = m.G5
	if bV != QO {
		goto jB
	}
em:
	QP = m.G12
	hN = bV
	zR = base.B2i32(bV != QP)
jC:
	zS = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < zS {
		goto en
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = zT
	if zT != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
en:
	nA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = nA
	if zR == nA {
		goto eo
	}
	QR = m.G1
	QS = *(*int32)(unsafe.Add(a, uint32(QR)+uint32(_consts[41])))
	zU = Fn2674(m, e, QS)
	a = m.M
	if zU < 0 {
		h3 = nA
		h4 = fQ
		goto w
	}
	if zU == 0 {
		goto eo
	}
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hO
	QT = m.G1
	QU = *(*int32)(unsafe.Add(a, uint32(QT)+uint32(_consts[42])))
	fR = Fn2441(m, QU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fR
	hP = 1607
	if fR == hO {
		bY = hP
		bZ = hO
		goto d
	}
	QV = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[43])))
	QW = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	zW = *(*int32)(unsafe.Add(a, uint32(QW)+72))
	if zW == 0 {
		goto jD
	}
	QX = m.T0[zW].(func(*base.Module, int32, int32) int32)(m, fR, zV)
	a = m.M
	a8 = QX
jE:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a8
	if a8 == 0 {
		bY = hP
		bZ = hO
		goto d
	}
	nB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	zX = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741823 < zX {
		goto ep
	}
	zY = zX + -1
	*(*int32)(unsafe.Add(a, uint32(nB))) = zY
	if zY != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, nB)
	a = m.M
ep:
	zZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = zZ
	QZ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(QZ)+uint32(_consts[109])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z1 = *(*int32)(unsafe.Add(a, uint32(Q0)+72))
	if z1 == zZ {
		goto jF
	}
	Q1 = m.T0[z1].(func(*base.Module, int32, int32) int32)(m, d, z0)
	a = m.M
	hQ = Q1
jG:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hQ
	nC = 0
	if hQ == nC {
		oh = nC
		goto bc
	}
	Q3 = m.G1
	hR = m.Env.PyObject_Repr(m, hQ)
	a = m.M
	if hR != 0 {
		goto jH
	}
	z2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = z2
	oh = z2
	goto bc
js:
	Qf = m.Env.PyObject_GetAttr(m, fO, y1)
	a = m.M
	ne = Qf
	goto jt
eh:
	ba = 1600
	bb = y3
	goto b
jq:
	yX = 0
	yY = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if yY < yX {
		y3 = yX
		goto eh
	}
	yZ = yY
	goto jr
ju:
	Qj = m.Env.PyObject_GetAttr(m, d, y7)
	a = m.M
	hF = Qj
	goto jv
jw:
	Ql = *(*int32)(unsafe.Add(a, uint32(Qk)+uint32(_consts[94])))
	Qm = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	Qn = m.G25
	if Qm != Qn {
		goto jI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hG
jJ:
	ng = *(*int32)(unsafe.Add(a, uint32(b)+240))
	zc = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < zc {
		goto eq
	}
	zd = zc + -1
	*(*int32)(unsafe.Add(a, uint32(ng))) = zd
	if zd != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, ng)
	a = m.M
eq:
	ze = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ze
	nh = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nh
	zf = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Qo
	Qp = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Qp
	Qq = *(*int32)(unsafe.Add(a, uint32(nh)+8))
	zg = Qq + 123
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = zg
	zh = *(*int32)(unsafe.Add(a, uint32(nh)+16))
	zi = zh<<25>>31 + int32(uint32(zh)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = zi
	zj = Fn2671(m, b+116, 3, zg, zi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = zj
	if zj != 0 {
		goto jK
	}
	h3 = ze
	h4 = 1602
	goto w
jI:
	zb = Fn2783(m, hG, Ql)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = zb
	if zb == 0 {
		goto ef
	}
	goto jJ
jK:
	ni = *(*int32)(unsafe.Add(a, uint32(b)+244))
	zk = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < zk {
		goto er
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(ni))) = zl
	if zl != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, ni)
	a = m.M
er:
	zm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = zm
	Qr = m.G1
	Qs = *(*int32)(unsafe.Add(a, uint32(Qr)+uint32(_consts[112])))
	zn = Fn2441(m, Qs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = zn
	if zn == 0 {
		ba = 1604
		bb = zm
		goto b
	}
	nj = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Qt = *(*int32)(unsafe.Add(a, uint32(nj)+4))
	Qu = m.G22
	if Qt == Qu {
		goto jL
	}
	dc = 0
	hH = -2147483647
	hI = bk
be:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dc
	Qv = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Qv
	Qw = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Qw
	Qx = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(Qx)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bq
	if bq != 0 {
		goto jM
	}
	ba = hE
	bb = dc
	goto b
jL:
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(nj)+12))
	zo = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < zo {
		goto jN
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = zo + 1
jN:
	zp = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < zp {
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(nk))) = zp + 1
jO:
	nl = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = nk
	nm = 2
	nn = b + 80
	zq = *(*int32)(unsafe.Add(a, uint32(nl)))
	if 1073741823 < zq {
		dc = fP
		hH = nm
		hI = nn
		goto be
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(nl))) = zr
	if zr != 0 {
		dc = fP
		hH = nm
		hI = nn
		goto be
	}
	m.Env.X_Py_Dealloc(m, nl)
	a = m.M
	dc = fP
	hH = nm
	hI = nn
	goto be
jM:
	zs = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < zs {
		goto jP
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = zs + 1
jP:
	Qy = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Qz = m.Env.PyObject_Vectorcall(m, Qy, hI, hH, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Qz
	Fn2410(m, dc)
	a = m.M
	no = *(*int32)(unsafe.Add(a, uint32(b)+240))
	zt = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < zt {
		goto es
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(no))) = zu
	if zu != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, no)
	a = m.M
es:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	np = *(*int32)(unsafe.Add(a, uint32(b)+244))
	zv = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < zv {
		goto et
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(np))) = zw
	if zw != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, np)
	a = m.M
et:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	zx = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < zx {
		goto eu
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = zy
	if zy != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
eu:
	zz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = zz
	nq = *(*int32)(unsafe.Add(a, uint32(b)+220))
	zA = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < zA {
		goto ev
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(nq))) = zB
	if zB != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, nq)
	a = m.M
ev:
	zC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = zC
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if hJ == zC {
		ba = hE
		bb = zz
		goto b
	}
	zD = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < zD {
		goto ew
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = zE
	if zE != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	aa = V
	goto n
jx:
	QF = m.Env.PyObject_GetAttr(m, br, zF)
	a = m.M
	nr = QF
	goto jy
jB:
	zP = 0
	zQ = m.Env.PyObject_IsTrue(m, bV)
	a = m.M
	if zQ < zP {
		bY = fQ
		bZ = zP
		goto d
	}
	QQ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	hN = QQ
	zR = base.B2i32(zQ == 0)
	goto jC
eo:
	Av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Av {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Av + 1
jQ:
	Aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < Aw {
		aa = e
		goto n
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = Ax
	if Ax != 0 {
		aa = e
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	aa = e
	goto n
jD:
	QY = m.Env.PyObject_GetAttr(m, fR, zV)
	a = m.M
	a8 = QY
	goto jE
jF:
	Q2 = m.Env.PyObject_GetAttr(m, d, z0)
	a = m.M
	hQ = Q2
	goto jG
jH:
	Q4 = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[94])))
	Q5 = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	Q6 = m.G25
	if Q5 != Q6 {
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hR
jS:
	nD = *(*int32)(unsafe.Add(a, uint32(b)+220))
	z4 = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < z4 {
		goto ex
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(nD))) = z5
	if z5 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, nD)
	a = m.M
ex:
	z6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = z6
	nE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nE
	z7 = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q7
	Q8 = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q8
	Q9 = *(*int32)(unsafe.Add(a, uint32(nE)+8))
	z8 = Q9 + 133
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z8
	z9 = *(*int32)(unsafe.Add(a, uint32(nE)+16))
	Aa = z9<<25>>31 + int32(uint32(z9)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Aa
	Ab = Fn2671(m, b+116, 3, z8, Aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Ab
	if Ab != 0 {
		goto jT
	}
	h3 = z6
	h4 = 1608
	goto w
jR:
	z3 = Fn2783(m, hR, Q4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = z3
	if z3 == 0 {
		oh = nC
		goto bc
	}
	goto jS
jT:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Ac = *(*int32)(unsafe.Add(a, uint32(nF)))
	if 1073741823 < Ac {
		goto ey
	}
	Ad = Ac + -1
	*(*int32)(unsafe.Add(a, uint32(nF))) = Ad
	if Ad != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, nF)
	a = m.M
ey:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hS
	Ra = m.G1
	Rb = *(*int32)(unsafe.Add(a, uint32(Ra)+uint32(_consts[112])))
	Ae = Fn2441(m, Rb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Ae
	if Ae == 0 {
		ba = 1610
		bb = hS
		goto b
	}
	Rc = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	Rd = m.G22
	if Rc == Rd {
		goto jU
	}
	bW = a8
	hT = -2147483647
	hU = bk
bf:
	Re = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Re
	Rf = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Rf
	Rg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Rg
	Rh = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(Rh)+uint32(_consts[113])))
	if bX == 0 {
		ba = hP
		bb = hS
		goto b
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < Aj {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = Aj + 1
jV:
	Ri = m.Env.PyObject_Vectorcall(m, bW, hU, hT, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Ri
	Rj = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2410(m, Rj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Ak = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if 1073741823 < Ak {
		goto ez
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(nJ))) = Al
	if Al != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, nJ)
	a = m.M
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	nK = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Am = *(*int32)(unsafe.Add(a, uint32(nK)))
	if 1073741823 < Am {
		goto eA
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(nK))) = An
	if An != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, nK)
	a = m.M
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	Ao = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < Ao {
		goto eB
	}
	Ap = Ao + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = Ap
	if Ap != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
eB:
	Aq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < Aq {
		goto eC
	}
	Ar = Aq + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = Ar
	if Ar != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
eC:
	As = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = As
	hV = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if hV == As {
		ba = hP
		bb = hS
		goto b
	}
	At = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < At {
		goto eD
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = Au
	if Au != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	aa = V
	goto n
jU:
	nG = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nG
	dd = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	Af = *(*int32)(unsafe.Add(a, uint32(nG)))
	if 1073741823 < Af {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(nG))) = Af + 1
jW:
	Ag = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < Ag {
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = Ag + 1
jX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dd
	nH = 2
	nI = b + 80
	Ah = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Ah {
		bW = dd
		hT = nH
		hU = nI
		goto bf
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Ai
	if Ai != 0 {
		bW = dd
		hT = nH
		hU = nI
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	bW = dd
	hT = nH
	hU = nI
	goto bf
ji:
	Rm = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[115])))
	Rn = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	AA = *(*int32)(unsafe.Add(a, uint32(Rn)+72))
	if AA == 0 {
		goto jY
	}
	Ro = m.T0[AA].(func(*base.Module, int32, int32) int32)(m, bs, Az)
	a = m.M
	nM = Ro
jZ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = nM
	if nM != 0 {
		goto j0
	}
	bu = f
	bv = aa
	bw = e
	bx = Ay
	by = bs
	bz = nL
	goto c
jY:
	Rp = m.Env.PyObject_GetAttr(m, bs, Az)
	a = m.M
	nM = Rp
	goto jZ
j0:
	AB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < AB {
		goto eE
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = AC
	if AC != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
eE:
	fS = 0
	aC = m.Env.PyList_New(m, fS)
	a = m.M
	if aC == 0 {
		Fn2410(m, 0)
		a = m.M
		bu = f
		bv = aa
		bw = e
		bx = 1618
		by = aC
		bz = fS
		goto c
	}
	AD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = AD
	Rq = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(Rq)+uint32(_consts[116])))
	Rr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AF = *(*int32)(unsafe.Add(a, uint32(Rr)+72))
	if AF == AD {
		goto j1
	}
	Rs = m.T0[AF].(func(*base.Module, int32, int32) int32)(m, c, AE)
	a = m.M
	fT = Rs
j2:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fT
	nN = 0
	if fT == nN {
		h2 = nN
		goto bg
	}
	Ru = m.G5
	if fT != Ru {
		goto j3
	}
	AG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = AG + 17717
	Rv = m.G4
	Rw = *(*int32)(unsafe.Add(a, uint32(Rv)))
	Rx = m.Env.PyErr_Format(m, Rw, AG+104551, b+16)
	a = m.M
	h2 = nN
bg:
	Fn2410(m, h2)
	a = m.M
	bu = f
	bv = aa
	bw = e
	bx = 1620
	by = aC
	bz = fS
	goto c
j1:
	Rt = m.Env.PyObject_GetAttr(m, c, AE)
	a = m.M
	fT = Rt
	goto j2
j3:
	nO = 0
	Ry = m.G1
	Rz = *(*int32)(unsafe.Add(a, uint32(Ry)+uint32(_consts[117])))
	AH = Fn2676(m, fT, nO, Rz, b+172, b+200)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = AH
	if AH == nO {
		h2 = nO
		goto bg
	}
	nP = *(*int32)(unsafe.Add(a, uint32(b)+244))
	AI = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 1073741823 < AI {
		goto eF
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(nP))) = AJ
	if AJ != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, nP)
	a = m.M
eF:
	AK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = AK
	RA = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn2410(m, RA)
	a = m.M
	RB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = RB
	RC = *(*int32)(unsafe.Add(a, uint32(b)+200))
	hW = AK
j4:
	AL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = AL
	RD = *(*int32)(unsafe.Add(a, uint32(b)+220))
	RE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	RF = Fn2677(m, RD, RE, b+168, AL, b+248, RC)
	a = m.M
	switch RF + 1 {
	case 0:
		h2 = hW
		goto bg
	case 1:
		goto j5
	default:
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn2410(m, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = l0
	AM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < AM {
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = AM + 1
j6:
	RG = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(RG)+uint32(_consts[118])))
	RH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AO = *(*int32)(unsafe.Add(a, uint32(RH)+72))
	if AO == 0 {
		goto j7
	}
	RI = m.T0[AO].(func(*base.Module, int32, int32) int32)(m, c, AN)
	a = m.M
	de = RI
j8:
	if de == 0 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hX
	RK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = RK
	RL = m.G1
	RM = *(*int32)(unsafe.Add(a, uint32(RL)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = de
	AP = 0
	RN = m.Env.PyObject_VectorcallMethod(m, RM, b+80, int32(-2147483645), AP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = RN
	RO = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2410(m, RO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = AP
	AQ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < AQ {
		goto eH
	}
	AR = AQ + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = AR
	if AR != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
eH:
	AS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if AS == 0 {
		goto eG
	}
	RP = Fn2794(m, aC, AS)
	a = m.M
	if RP == 0 {
		hW = hX
		goto j4
	}
	Fn2410(m, hX)
	a = m.M
	bu = f
	bv = aa
	bw = e
	bx = 1618
	by = aC
	bz = fS
	goto c
eG:
	Fn2410(m, hX)
	a = m.M
	bu = f
	bv = aa
	bw = e
	bx = 1619
	by = aC
	bz = fS
	goto c
j5:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	AT = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if 1073741823 < AT {
		goto eI
	}
	AU = AT + -1
	*(*int32)(unsafe.Add(a, uint32(nQ))) = AU
	if AU != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, nQ)
	a = m.M
eI:
	AV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = AV
	Fn2410(m, hW)
	a = m.M
	nR = *(*int32)(unsafe.Add(a, uint32(b)+240))
	RQ = *(*int32)(unsafe.Add(a, uint32(nR)+4))
	RR = m.G22
	if RQ != RR {
		fU = AV
		hY = -2147483647
		hZ = qf
		goto bh
	}
	df = *(*int32)(unsafe.Add(a, uint32(nR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = df
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+8))
	AW = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < AW {
		goto j9
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = AW + 1
j9:
	AX = *(*int32)(unsafe.Add(a, uint32(nS)))
	if 1073741823 < AX {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(nS))) = AX + 1
ka:
	nT = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = nS
	nU = 2
	nV = b + 80
	AY = *(*int32)(unsafe.Add(a, uint32(nT)))
	if 1073741823 < AY {
		fU = df
		hY = nU
		hZ = nV
		goto bh
	}
	AZ = AY + -1
	*(*int32)(unsafe.Add(a, uint32(nT))) = AZ
	if AZ != 0 {
		fU = df
		hY = nU
		hZ = nV
		goto bh
	}
	m.Env.X_Py_Dealloc(m, nT)
	a = m.M
	fU = df
	hY = nU
	hZ = nV
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fU
	RS = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(RS)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fV
	if fV == 0 {
		A9 = aC
		goto kb
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < A0 {
		A1 = fV
		goto kc
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = A0 + 1
	RT = *(*int32)(unsafe.Add(a, uint32(b)+220))
	A1 = RT
kc:
	RU = *(*int32)(unsafe.Add(a, uint32(b)+240))
	RV = m.Env.PyObject_Vectorcall(m, RU, hZ, hY, A1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = RV
	Fn2410(m, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	A2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < A2 {
		goto eJ
	}
	A3 = A2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = A3
	if A3 != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
eJ:
	nW = *(*int32)(unsafe.Add(a, uint32(b)+220))
	A4 = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < A4 {
		goto eK
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(nW))) = A5
	if A5 != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, nW)
	a = m.M
eK:
	A6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A6
	nX = *(*int32)(unsafe.Add(a, uint32(b)+240))
	A7 = *(*int32)(unsafe.Add(a, uint32(nX)))
	if 1073741823 < A7 {
		goto eL
	}
	A8 = A7 + -1
	*(*int32)(unsafe.Add(a, uint32(nX))) = A8
	if A8 != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, nX)
	a = m.M
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bt != 0 {
		goto kd
	}
	A9 = A6
kb:
	bu = f
	bv = aa
	bw = e
	bx = 1615
	by = A9
	bz = 0
	goto c
j7:
	RJ = m.Env.PyObject_GetAttr(m, c, AN)
	a = m.M
	de = RJ
	goto j8
kd:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l0
	Ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Ba {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Ba + 1
ke:
	RW = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[121])))
	RX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bc = *(*int32)(unsafe.Add(a, uint32(RX)+72))
	if Bc == 0 {
		goto kf
	}
	RY = m.T0[Bc].(func(*base.Module, int32, int32) int32)(m, c, Bb)
	a = m.M
	av = RY
kg:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = av
	nY = 1628
	if av != 0 {
		goto kh
	}
	nZ = 0
	i = nZ
	j = bt
	k = am
	l = ap
	n = aj
	o = f
	p = aa
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = e
	O = nY
	P = nZ
	Q = nZ
	goto a
kf:
	RZ = m.Env.PyObject_GetAttr(m, c, Bb)
	a = m.M
	av = RZ
	goto kg
kh:
	Bd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < Bd {
		goto ki
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = Bd + 1
ki:
	n0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n0
	R0 = m.G1
	R1 = *(*int32)(unsafe.Add(a, uint32(R0)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	Be = m.Env.PyObject_VectorcallMethod(m, R1, b+80, int32(-2147483647), n0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Be
	Bf = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < Bf {
		n2 = Be
		goto kj
	}
	n1 = Bf + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = n1
	if n1 != 0 {
		Bh = n1
		goto kk
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	Bg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < Bg {
		goto eM
	}
	Bh = Bg
kk:
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = Bi
	if Bi != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
eM:
	R2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	n2 = R2
kj:
	Bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Bj
	if n2 == Bj {
		of = n0
		og = nY
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	R3 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R3
	n3 = 0
	R4 = m.G1
	R5 = *(*int32)(unsafe.Add(a, uint32(R4)+uint32(_consts[122])))
	R6 = m.Env.PyObject_VectorcallMethod(m, R5, b+80, int32(-2147483645), n3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = R6
	R7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn2410(m, R7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Bk = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < Bk {
		goto eN
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(n4))) = Bl
	if Bl != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, n4)
	a = m.M
eN:
	Bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Bm
	dg = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dg == Bm {
		of = n3
		og = nY
		goto bi
	}
	n5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = n5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = n5
	R8 = m.G1
	R9 = *(*int32)(unsafe.Add(a, uint32(R8)+uint32(_consts[123])))
	Bn = Fn2441(m, R9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Bn
	if Bn == n5 {
		goto x
	}
	Sa = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(Sa)+uint32(_consts[124])))
	Sb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bp = *(*int32)(unsafe.Add(a, uint32(Sb)+72))
	if Bp == 0 {
		goto kl
	}
	Sc = m.T0[Bp].(func(*base.Module, int32, int32) int32)(m, c, Bo)
	a = m.M
	bj = Sc
km:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bj
	if bj == 0 {
		goto x
	}
	Bq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Bq {
		goto kn
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = Bq + 1
kn:
	Br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Br
	Se = m.G1
	Sf = *(*int32)(unsafe.Add(a, uint32(Se)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	dh = m.Env.PyObject_VectorcallMethod(m, Sf, b+80, int32(-2147483647), Br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dh
	Bs = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Bs {
		goto eO
	}
	Bt = Bs + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = Bt
	if Bt != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
eO:
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Bu = *(*int32)(unsafe.Add(a, uint32(n6)))
	if 1073741823 < Bu {
		goto eP
	}
	Bv = Bu + -1
	*(*int32)(unsafe.Add(a, uint32(n6))) = Bv
	if Bv != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, n6)
	a = m.M
eP:
	Bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Bw
	if dh == Bw {
		goto x
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Sg = *(*int32)(unsafe.Add(a, uint32(n7)+4))
	Sh = m.G22
	if Sg != Sh {
		h0 = -2147483645
		h1 = qf
		goto bj
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = n8
	n9 = *(*int32)(unsafe.Add(a, uint32(n7)+8))
	Bx = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < Bx {
		goto ko
	}
	*(*int32)(unsafe.Add(a, uint32(n8))) = Bx + 1
ko:
	By = *(*int32)(unsafe.Add(a, uint32(n9)))
	if 1073741823 < By {
		goto kp
	}
	*(*int32)(unsafe.Add(a, uint32(n9))) = By + 1
kp:
	oa = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = n9
	ob = 4
	oc = b + 80
	Bz = *(*int32)(unsafe.Add(a, uint32(oa)))
	if 1073741823 < Bz {
		h0 = ob
		h1 = oc
		goto bj
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(oa))) = BA
	if BA != 0 {
		h0 = ob
		h1 = oc
		goto bj
	}
	m.Env.X_Py_Dealloc(m, oa)
	a = m.M
	h0 = ob
	h1 = oc
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dg
	Si = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Si
	Sj = m.G1
	Sk = *(*int32)(unsafe.Add(a, uint32(Sj)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Sk
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dh
	Sl = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Sm = Fn2447(m, Sl, h1, h0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Sm
	Sn = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn2410(m, Sn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	BB = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < BB {
		goto eQ
	}
	BC = BB + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = BC
	if BC != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	od = *(*int32)(unsafe.Add(a, uint32(b)+240))
	BD = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741823 < BD {
		goto eR
	}
	BE = BD + -1
	*(*int32)(unsafe.Add(a, uint32(od))) = BE
	if BE != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, od)
	a = m.M
eR:
	BF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = BF
	di = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if di == BF {
		goto x
	}
	BG = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < BG {
		goto eS
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = BH
	if BH != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
eS:
	BI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = BI
	So = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(So)+uint32(_consts[37])))
	Sp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	BK = *(*int32)(unsafe.Add(a, uint32(Sp)+72))
	if BK == BI {
		goto kq
	}
	Sq = m.T0[BK].(func(*base.Module, int32, int32) int32)(m, l0, BJ)
	a = m.M
	a9 = Sq
kr:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a9
	BL = 1630
	if a9 != 0 {
		goto ks
	}
	BM = 0
	i = di
	j = bt
	k = am
	l = ap
	n = aj
	o = f
	p = aa
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = e
	O = BL
	P = BM
	Q = BM
	goto a
x:
	BZ = 0
	i = dg
	j = bt
	k = am
	l = ap
	n = aj
	o = f
	p = aa
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = e
	O = 1629
	P = BZ
	Q = BZ
	goto a
kt:
	BT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = BT
	Sx = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Sy = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Sz = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn2774(m, fg, Sx, Sy, Sz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = oe
	fW = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if fW == BT {
		goto ku
	}
	SA = m.G1
	SB = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[40])))
	fX = Fn2496(m, fW, SB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fX
	BU = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < BU {
		goto eT
	}
	BV = BU + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = BV
	if BV != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
eT:
	BW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = BW
	if fX == BW {
		dm = d
		dn = a5
		do = di
		dp = bt
		dq = am
		dr = ap
		ds = aj
		dt = f
		du = aa
		dv = at
		dw = au
		dx = Z
		dy = ac
		dz = ah
		dA = ai
		dB = L
		dC = U
		dD = I
		dE = c
		dF = G
		dG = g
		dH = F
		dI = ar
		dJ = e
		f0 = kK
		goto k
	}
	BX = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < BX {
		goto eU
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = BY
	if BY != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
ku:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	ih = oe
	dL = d
	dM = a5
	dN = di
	dO = bt
	dP = am
	dQ = ap
	dR = aj
	dS = f
	dT = aa
	dU = at
	dV = au
	dW = Z
	dX = ac
	dY = ah
	dZ = ai
	d0 = L
	d1 = U
	d2 = I
	d3 = c
	d4 = G
	d5 = g
	d6 = F
	d7 = ar
	d8 = e
	goto fQ
bi:
	BS = 0
	i = of
	j = bt
	k = am
	l = ap
	n = aj
	o = f
	p = aa
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = e
	O = og
	P = BS
	Q = BS
	goto a
kl:
	Sd = m.Env.PyObject_GetAttr(m, c, Bo)
	a = m.M
	bj = Sd
	goto km
kq:
	Sr = m.Env.PyObject_GetAttr(m, l0, BJ)
	a = m.M
	a9 = Sr
	goto kr
ks:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a9
	BN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < BN {
		BO = a9
		goto kv
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = BN + 1
	Ss = *(*int32)(unsafe.Add(a, uint32(b)+240))
	BO = Ss
kv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = BO
	St = m.G1
	Su = *(*int32)(unsafe.Add(a, uint32(St)+uint32(_consts[126])))
	BP = 0
	Sv = m.Env.PyObject_VectorcallMethod(m, Su, b+80, int32(-2147483646), BP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Sv
	Sw = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn2410(m, Sw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = BP
	BQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < BQ {
		goto eV
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = BR
	if BR != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	oe = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if oe != 0 {
		goto kt
	}
	of = di
	og = BL
	goto bi
f6:
	S2 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn2410(m, S2)
	a = m.M
	oQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = oQ
	Fn2410(m, oL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oQ
	S3 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn2410(m, S3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = oQ
	S4 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	S5 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	S6 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn2774(m, fg, S4, S5, S6)
	a = m.M
	Fn2410(m, bl)
	a = m.M
	Fn2410(m, e8)
	a = m.M
	Fn2410(m, bm)
	a = m.M
	S7 = m.G1
	S8 = *(*int32)(unsafe.Add(a, uint32(S7)+uint32(_consts[40])))
	ig = Fn2496(m, ag, S8)
	a = m.M
	DV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < DV {
		goto eW
	}
	DW = DV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = DW
	if DW != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
eW:
	S9 = m.G5
	if ig == 0 {
		aD = d
		aE = a5
		aF = i
		aG = j
		aH = k
		aI = l
		aJ = n
		aK = o
		aL = p
		aM = q
		aN = r
		aO = s
		aP = t
		aQ = u
		aR = v
		aS = w
		aT = x
		aU = y
		aV = z
		aW = A
		aX = B
		aY = C
		aZ = ar
		a0 = S9
		a1 = D
		goto o
	}
	DX = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < DX {
		ca = d
		cb = a5
		cc = i
		cd = j
		ce = k
		cf = l
		cg = n
		ch = o
		ci = p
		cj = q
		ck = r
		cl = s
		cm = t
		cn = u
		co = v
		cp = w
		cq = x
		cr = y
		cs = z
		ct = A
		cu = B
		cv = C
		cw = ar
		cx = D
		goto r
	}
	DY = DX + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = DY
	if DY != 0 {
		ca = d
		cb = a5
		cc = i
		cd = j
		ce = k
		cf = l
		cg = n
		ch = o
		ci = p
		cj = q
		ck = r
		cl = s
		cm = t
		cn = u
		co = v
		cp = w
		cq = x
		cr = y
		cs = z
		ct = A
		cu = B
		cv = C
		cw = ar
		cx = D
		goto r
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
	ca = d
	cb = a5
	cc = i
	cd = j
	ce = k
	cf = l
	cg = n
	ch = o
	ci = p
	cj = q
	ck = r
	cl = s
	cm = t
	cn = u
	co = v
	cp = w
	cq = x
	cr = y
	cs = z
	ct = A
	cu = B
	cv = C
	cw = ar
	cx = D
	goto r
f4:
	SV = m.Env.PyObject_IsTrue(m, bd)
	a = m.M
	oO = SV
	goto f5
f3:
	Tr = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn2410(m, Tr)
	a = m.M
	oW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = oW
	Fn2410(m, oR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oW
	Ts = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn2410(m, Ts)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = oW
	Fn2774(m, e7, bl, e8, bm)
	a = m.M
	ca = dm
	cb = dn
	cc = do
	cd = dp
	ce = dq
	cf = dr
	cg = ds
	ch = dt
	ci = du
	cj = dv
	ck = dw
	cl = dx
	cm = dy
	cn = dz
	co = dA
	cp = dB
	cq = dC
	cr = dD
	cs = dE
	ct = dF
	cu = dG
	cv = dH
	cw = dI
	cx = dJ
	goto r
f1:
	Tm = m.Env.PyObject_IsTrue(m, be)
	a = m.M
	oU = Tm
	goto f2
f0:
	Tw = m.G1
	Tx = m.Env.Py_EnterRecursiveCall(m, Tw+8445)
	a = m.M
	if Tx != 0 {
		goto eX
	}
	Eq = m.T0[Ep].(func(*base.Module, int32, int32, int32) int32)(m, J, Eo, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Eq != 0 {
		dK = Eq
		goto bQ
	}
	Ty = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ty != 0 {
		goto eX
	}
	Tz = m.G1
	TA = m.G18
	TB = *(*int32)(unsafe.Add(a, uint32(TA)))
	m.Env.PyErr_SetString(m, TB, Tz+40250)
	a = m.M
eX:
	dK = 0
	goto bQ
fR:
	TJ = m.G1
	TK = m.Env.Py_EnterRecursiveCall(m, TJ+8445)
	a = m.M
	if TK != 0 {
		goto eY
	}
	EJ = m.T0[EI].(func(*base.Module, int32, int32, int32) int32)(m, J, EH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if EJ != 0 {
		d9 = EJ
		goto bI
	}
	TL = m.Env.PyErr_Occurred(m)
	a = m.M
	if TL != 0 {
		goto eY
	}
	TM = m.G1
	TN = m.G18
	TO = *(*int32)(unsafe.Add(a, uint32(TN)))
	m.Env.PyErr_SetString(m, TO, TM+40250)
	a = m.M
eY:
	d9 = 0
	goto bI
fS:
	TT = m.G1
	TU = m.Env.Py_EnterRecursiveCall(m, TT+8445)
	a = m.M
	if TU != 0 {
		goto eZ
	}
	E7 = m.T0[E6].(func(*base.Module, int32, int32, int32) int32)(m, J, iq, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if E7 != 0 {
		a2 = E7
		goto bL
	}
	TV = m.Env.PyErr_Occurred(m)
	a = m.M
	if TV != 0 {
		goto eZ
	}
	TW = m.G1
	TX = m.G18
	TY = *(*int32)(unsafe.Add(a, uint32(TX)))
	m.Env.PyErr_SetString(m, TY, TW+40250)
	a = m.M
eZ:
	a2 = 0
	goto bL
fT:
	T4 = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	o0 = T4
	goto fU
fV:
	ir = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ir == 0 {
		goto bk
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < Ff {
		goto bk
	}
	Fg = Ff + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = Fg
	if Fg != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
bk:
	Fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Fh
	if ea == Fh {
		goto bl
	}
	Fi = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < Fi {
		goto bl
	}
	Fj = Fi + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = Fj
	if Fj != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bl:
	Fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Fk
	is = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if is == Fk {
		goto bm
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < Fl {
		goto bm
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = Fm
	if Fm != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
bm:
	Fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Fn
	Fo = *(*int32)(unsafe.Add(a, uint32(e4)+92))
	it = *(*int32)(unsafe.Add(a, uint32(Fo)))
	*(*int32)(unsafe.Add(a, uint32(Fo))) = e5
	if it == Fn {
		goto bn
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < Fp {
		goto bn
	}
	Fq = Fp + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = Fq
	if Fq != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
bn:
	if ax == 0 {
		goto bo
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Fr {
		goto bo
	}
	Fs = Fr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = Fs
	if Fs != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bo:
	if aw == 0 {
		cy = aD
		cz = aE
		cA = aF
		cB = aG
		cC = aH
		cD = aI
		cE = aJ
		cF = aK
		cG = aL
		cH = aM
		cI = aN
		cJ = aO
		cK = aP
		cL = aQ
		cM = aR
		cN = aS
		cO = aT
		cP = aU
		cQ = aV
		cR = aW
		cS = aX
		cT = aY
		cU = aZ
		cV = a0
		cW = a1
		goto g
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < Ft {
		cy = aD
		cz = aE
		cA = aF
		cB = aG
		cC = aH
		cD = aI
		cE = aJ
		cF = aK
		cG = aL
		cH = aM
		cI = aN
		cJ = aO
		cK = aP
		cL = aQ
		cM = aR
		cN = aS
		cO = aT
		cP = aU
		cQ = aV
		cR = aW
		cS = aX
		cT = aY
		cU = aZ
		cV = a0
		cW = a1
		goto g
	}
	Fu = Ft + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = Fu
	if Fu != 0 {
		cy = aD
		cz = aE
		cA = aF
		cB = aG
		cC = aH
		cD = aI
		cE = aJ
		cF = aK
		cG = aL
		cH = aM
		cI = aN
		cJ = aO
		cK = aP
		cL = aQ
		cM = aR
		cN = aS
		cO = aT
		cP = aU
		cQ = aV
		cR = aW
		cS = aX
		cT = aY
		cU = aZ
		cV = a0
		cW = a1
		goto g
	}
	Fv = aD
	Fw = aE
	Fx = aF
	Fy = aG
	Fz = aH
	FA = aI
	FB = aJ
	FC = aK
	FD = aL
	FE = aM
	FF = aN
	FG = aO
	FH = aP
	FI = aQ
	FJ = aR
	FK = aS
	FL = aT
	FM = aU
	FN = aV
	FO = aW
	FP = aX
	FQ = aY
	FR = aZ
	FS = a0
	FT = aw
	FU = a1
	goto bK
}
func Fn4383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c4, b, a4, c5, W, a5, au, a6, av, a7, c6, c7, aw, a8, ax, a9 int32
	var X, c8, c9, da, db, dc, ba, ay, az, bb, dd, bc, bd, aA, z, A int32
	var de, df, dg, dh, be, d, c, aB, bf, H, di, aC, u, dj, bg, aD int32
	var bh, aE, bi, dk, aF, j, k, I, dl, bj, dm, dn, aG, do, bk, l int32
	var dp, dq, dr, ds, dt, Y, bl, bm, du, bn, dv, J, aH, bo, aI, bp int32
	var bq, br, bs, K, bt, aJ, aK, aL, dw, dx, aM, bu, dy, aN, dz, bv int32
	var n, dA, dB, dC, dD, dE, Z, bw, bx, dF, dG, dH, by, dI, dJ, bz int32
	var dK, aa, aO, ab, dL, dM, aP, bA, dN, ac, bB, dO, dP, dQ, bC, dR int32
	var dS, dT, dU, o, dV, dW, dX, dY, dZ, ad, bD, bE, aQ, aR, r, d0 int32
	var d1, L, bF, ae, B, bG, d2, aS, d3, N, bH, bI, d4, d5, d6, bJ int32
	var f, h, bK, d7, aT, d8, O, bL, bM, d9, ea, eb, bN, p, ec, ed int32
	var aU, aV, bO, bP, bQ, bR, P, bS, C, bT, v, bU, bV, bW, bX, ee int32
	var ef, eg, af, bY, eh, ei, ag, aW, bZ, b0, b1, b2, b3, aX, b4, Q int32
	var ej, ek, D, b5, b6, b7, b8, ah, aY, b9, ca, g, cb, cc, cd, ce int32
	var cf, ai, cg, ch, q, w, ci, el, x, s, em, cj, en, eo, ep, eq int32
	var er, aZ, ck, a0, cl, es, cm, a1, cn, et, eu, a2, co, a3, ev, cp int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, aj, y, R, eH, eI int32
	var S, cq, cr, cs, eJ, eK, T, ct, cu, E, cv, cw, e, i, cx, ak int32
	var cy, cz, cA, cB, cC, cD, al, cE, cF, am, cG, cH, an, cI, cJ, cK int32
	var cL, cM, cN, cO, ao, cP, cQ, cR, cS, cT, cU, t, ap, cV, cW, aq int32
	var cX, cY, U, ar, eL, eM, eN, as, cZ, c0, at, c1, c2, c3, V int32
	var eO int64
	var eP, eQ, F, G float64
	_, _ = da, eN
	c4 = m.G0
	b = c4 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5
	eO = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eO
	if l3 == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto j
	}
	if W == 0 {
		goto G
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto H
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 30992
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 21106
	c8 = m.G13
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, X+104387, b)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 0 {
		goto r
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c1 {
		goto r
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c2
	if c2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
r:
	c3 = m.G1
	Fn4242(m, c3+30961, 294, c3+919)
	a = m.M
	V = 0
l:
	m.G0 = b + 96
	return V
j:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 30992
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 21106
	eL = m.G13
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, ar+104387, b+32)
	a = m.M
	goto j
ag:
	U = z + 2
	goto i
ah:
	U = z + 3
	goto i
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	bf = b + 76
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aC = di
ai:
	u = *(*int32)(unsafe.Add(a, uint32(aC)))
	if u == 0 {
		goto aj
	}
	dj = m.G5
	if u != dj {
		goto ak
	}
aj:
	bg = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bg != 0 {
		aC = bg
		goto ai
	}
	aD = 0
	aF = aD
	j = aD
	k = aD
al:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dl = m.G23
	if I != dl {
		goto am
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = m.G23
	if bj != dm {
		goto an
	}
	eP = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eQ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_le(eP, eQ) != 0 {
		goto a
	}
b:
	bG = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[129])))
	aS = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[130])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d2, aS, d3)
	a = m.M
	if N == 0 {
		goto ao
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bH {
		f = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bH + 1
	f = N
I:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto e
	}
	bK = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[129])))
	aT = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[131])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d7, aT, d8)
	a = m.M
	if O == 0 {
		goto ap
	}
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		p = O
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bL + 1
	p = O
J:
	ec = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ed = m.G22
	if ec == ed {
		goto aq
	}
	P = p
	bS = bf
	C = 0
	bT = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	v = Fn4239(m, P, bS, bT)
	a = m.M
	if C == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		goto K
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	if bX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	if v == 0 {
		goto e
	}
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[132])))
	eg = m.Env.PyDict_SetItem(m, h, ef, v)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if eg < 0 {
		goto as
	}
	if 1073741823 < af {
		goto L
	}
	bY = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	eh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ei = m.G22
	if eh == ei {
		goto at
	}
	b3 = -2147483646
	aX = 0
	b4 = bf
	Q = f
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	D = Fn4239(m, Q, b4, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	Fn4225(m, aX)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto M
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b7 {
		goto N
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b8
	if b8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	ah = 297
	if D == 0 {
		g = ah
		goto c
	}
	aY = 0
	Fn4275(m, D, aY, aY, aY)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b9 {
		g = ah
		goto c
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ca
	if ca != 0 {
		g = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	g = ah
c:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cb
	q = g
n:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	ci = *(*int32)(unsafe.Add(a, uint32(H)+88))
	el = m.G13
	if ci == w {
		e = w
		i = q
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	s = *(*int32)(unsafe.Add(a, uint32(el)))
	if x == s {
		goto t
	}
	em = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(em)+84))
	if cj&67108864 == 0 {
		goto av
	}
	en = Fn4339(m, x, s)
	a = m.M
	a2 = en
O:
	if a2 == 0 {
		e = w
		i = q
		goto d
	}
t:
	co = m.G1
	Fn4242(m, co+30961, q, co+919)
	a = m.M
	Fn4340(m, H, b+92, b+88, b+84)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ev = m.G25
	if a3 != ev {
		goto aw
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		y = c
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cp + 1
	y = c
P:
	R = 300
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[134])))
	S = m.Env.PyUnicode_Concat(m, eI, y)
	a = m.M
	if S != 0 {
		goto ax
	}
	e = y
	i = R
d:
	cx = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aF
	if ak == 0 {
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cy {
		goto u
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cz
	if cz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cA {
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	if cB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if k == 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if al == 0 {
		goto x
	}
	cE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cE {
		goto x
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cF
	if cF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cG {
		goto y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cH
	if cH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an == 0 {
		goto z
	}
	cI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cI {
		goto z
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cJ
	if cJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	if e == 0 {
		goto A
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto A
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	if cL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	cM = m.G1
	Fn4242(m, cM+30961, i, cM+919)
	a = m.M
	t = 0
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ap == 0 {
		goto B
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cV {
		goto B
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cW
	if cW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aq == 0 {
		V = t
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cX {
		V = t
		goto l
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cY
	if cY != 0 {
		V = t
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	V = t
	goto l
Q:
	ba = (2 - l2) & 3
	if ba == 0 {
		aA = l2
		goto ay
	}
	ay = l2
	az = b + 64 + l2<<2
	bb = ba
az:
	dd = *(*int32)(unsafe.Add(a, uint32(az)))
	if dd == 0 {
		U = ay
		goto i
	}
	bc = ay + 1
	bd = bb + -1
	if bd != 0 {
		ay = bc
		az = az + 4
		bb = bd
		goto az
	}
	aA = bc
ay:
	if uint32(l2+1) < 3 {
		goto m
	}
	z = aA
	A = b + 64 + aA<<2
aA:
	de = *(*int32)(unsafe.Add(a, uint32(A)))
	if de == 0 {
		U = z
		goto i
	}
	df = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if df != 0 {
		goto aB
	}
	U = z + 1
	goto i
ad:
	db = m.G1
	dc = Fn4333(m, l3, a5, b+72, b+64, l2, W, db+30992)
	a = m.M
	if dc < 0 {
		goto j
	}
	goto Q
G:
	if l2 != 2 {
		goto af
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a9 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a9 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	goto m
H:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a7 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	c6 = m.G1
	c7 = Fn4333(m, l3, a5, b+72, b+64, l2, W, c6+30992)
	a = m.M
	if c7 < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto Q
ae:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	goto H
aB:
	dg = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dg == 0 {
		goto ag
	}
	dh = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if dh == 0 {
		goto ah
	}
	be = z + 4
	if be != 2 {
		z = be
		A = A + 16
		goto aA
	}
	goto m
ak:
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bh + 1
aG:
	aE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bi {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bi + 1
aH:
	dk = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	aF = u
	j = aE
	k = dk
	goto al
a:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cN + 1
aI:
	cO = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aF
	if ao == 0 {
		goto C
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cP {
		goto C
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cQ
	if cQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
C:
	if j == 0 {
		goto D
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto D
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cS
	if cS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if k == 0 {
		t = c
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		t = c
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		t = c
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = c
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cf
	ai = 297
	if h == cf {
		q = ai
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cg {
		q = ai
		goto n
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ch
	if ch != 0 {
		q = ai
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = ai
	goto n
as:
	if 1073741823 < af {
		goto e
	}
	cc = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cc
	if cc != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
g:
	if B != 0 {
		goto a
	}
	goto b
p:
	B = base.B2i32(ae < 1)
	goto g
E:
	if L == 0 {
		goto a
	}
	if J&2 != 0 {
		goto aJ
	}
	bF = L
aK:
	ae = bF
	goto p
aL:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = d0 - d1
	goto E
S:
	B = base.B2i32(by < 1)
	goto g
f:
	if 0 <= r {
		B = r
		goto g
	}
	g = 296
	goto c
F:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	r = aR
	goto f
h:
	o = m.Env.PyObject_RichCompare(m, c, d, int32(1))
	a = m.M
	if o != 0 {
		goto aM
	}
	g = 296
	goto c
am:
	du = m.G24
	if I != du {
		goto aN
	}
	if c == d {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dv = m.G24
	if bn != dv {
		goto aO
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J != aH {
		goto aP
	}
	K = int32(uint32(J) >> 3)
aQ:
	if K == 0 {
		goto a
	}
	if K == 1 {
		goto aL
	}
	bt = K<<2 + 8
	aJ = K
	aK = c + bt
	aL = d + bt
aR:
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	dx = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = dw - dx
	if uint32(aJ) < 2 {
		L = aM
		goto E
	}
	bu = -4
	if aM == 0 {
		aJ = aJ + -1
		aK = aK + bu
		aL = aL + bu
		goto aR
	}
	L = aM
	goto E
an:
	dn = m.G24
	if bj != dn {
		goto h
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aG) {
		goto aS
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_le(F, base.F64_convert_i32_s(do*(1-aG&3))) != 0 {
		goto a
	}
	goto b
aS:
	if uint64(base.I64_reinterpret_f64(F)<<1) < 18437736874454810624 {
		goto aT
	}
	if base.F64_le(F, float64(0)) != 0 {
		goto a
	}
	goto b
aT:
	bk = aG & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto aU
	}
	if 1 < uint32(bk) {
		goto b
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		goto a
	}
aV:
	l = m.Env.PyObject_RichCompare(m, c, d, int32(1))
	a = m.M
	if l != 0 {
		goto aW
	}
	g = 296
	goto c
aU:
	if bk == 0 {
		goto a
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto aV
aW:
	dp = m.G12
	if l == dp {
		goto T
	}
	dq = m.G11
	if l == dq {
		goto T
	}
	dr = m.G5
	if l != dr {
		goto aX
	}
T:
	ds = m.G12
	Y = base.B2i32(l == ds)
aY:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		r = Y
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm == 0 {
		aQ = l
		aR = Y
		goto F
	}
	r = Y
	goto f
aX:
	dt = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	Y = dt
	goto aY
aN:
	dF = m.G25
	if I != dF {
		goto aZ
	}
	if c == d {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = m.G25
	if dG != dH {
		goto h
	}
	by = m.Env.PyUnicode_Compare(m, c, d)
	a = m.M
	if by != -1 {
		goto S
	}
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto S
	}
	g = 296
	goto c
aO:
	dy = m.G23
	if bn != dy {
		goto h
	}
	G = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aN) {
		goto a0
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ge(G, base.F64_convert_i32_s(dz*(1-aN&3))) != 0 {
		goto a
	}
	goto b
aP:
	bo = 3
	aI = J & bo
	bp = aH & bo
	if !(uint32(aI) <= uint32(bp)) {
		ae = -1
		goto p
	}
	if !(uint32(bp) <= uint32(aI)) {
		ae = 1
		goto p
	}
	bq = 3
	br = int32(uint32(J) >> (uint(bq) % 32))
	bs = (br - int32(uint32(aH)>>(uint(bq)%32))) * (1 - aI)
	if bs != 0 {
		ae = bs
		goto p
	}
	K = br
	goto aQ
a0:
	if uint64(base.I64_reinterpret_f64(G)<<1) < 18437736874454810624 {
		goto a1
	}
	if base.F64_ge(G, float64(0)) != 0 {
		goto a
	}
	goto b
a1:
	bv = aN & 3
	if base.F64_ge(G, float64(0)) == 0 {
		goto a2
	}
	if 1 < uint32(bv) {
		goto a
	}
	if base.F64_lt(G, float64(1.073741824e+09)) != 0 {
		goto b
	}
a3:
	n = m.Env.PyObject_RichCompare(m, c, d, int32(1))
	a = m.M
	if n != 0 {
		goto a4
	}
	g = 296
	goto c
a2:
	if bv == 0 {
		goto b
	}
	if base.F64_gt(G, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto a3
a4:
	dA = m.G12
	if n == dA {
		goto U
	}
	dB = m.G11
	if n == dB {
		goto U
	}
	dC = m.G5
	if n != dC {
		goto a5
	}
U:
	dD = m.G12
	Z = base.B2i32(n == dD)
a6:
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		r = Z
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx == 0 {
		aQ = n
		aR = Z
		goto F
	}
	r = Z
	goto f
a5:
	dE = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	Z = dE
	goto a6
aZ:
	dJ = m.G39
	if I != dJ {
		goto a7
	}
	if c == d {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = m.G39
	if bz != dK {
		goto a8
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aa < aO {
		goto a9
	}
	ab = aO
ba:
	if ab != 0 {
		goto bb
	}
	if aa == 0 {
		goto a
	}
	goto b
a7:
	dQ = m.G40
	if I != dQ {
		goto h
	}
	if c == d {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dR = m.G40
	if bC != dR {
		goto bc
	}
	dS = Fn4385(m, c, d)
	a = m.M
	B = dS
	goto g
a8:
	dO = m.G40
	if bz != dO {
		goto h
	}
	dP = Fn4384(m, c, d)
	a = m.M
	B = dP
	goto g
bb:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aP = dL - dM
	if ab < 2 {
		ac = aP
		goto V
	}
	if aP != 0 {
		ac = aP
		goto V
	}
	bA = 16
	dN = m.Env.Memcmp(m, c+bA, d+bA, ab)
	a = m.M
	ac = dN
V:
	if ac != 0 {
		goto bd
	}
	bB = aa - aO
be:
	if 1 <= bB {
		goto b
	}
	goto a
a9:
	ab = aa
	goto ba
bd:
	bB = ac
	goto be
bc:
	dT = m.G39
	if bC != dT {
		goto h
	}
	dU = Fn4386(m, c, d)
	a = m.M
	B = dU
	goto g
aM:
	dV = m.G12
	if o == dV {
		goto W
	}
	dW = m.G11
	if o == dW {
		goto W
	}
	dX = m.G5
	if o != dX {
		goto bf
	}
W:
	dY = m.G12
	ad = base.B2i32(o == dY)
bg:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		r = ad
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		r = ad
		goto f
	}
	aQ = o
	aR = ad
	goto F
bf:
	dZ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	ad = dZ
	goto bg
aJ:
	bF = 0 - L
	goto aK
ao:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto X
	}
	d4 = m.G17
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bI, d5)
	a = m.M
	if d6 != 0 {
		goto bh
	}
	g = 297
	goto c
X:
	bJ = Fn4249(m, aS)
	a = m.M
	if bJ != 0 {
		f = bJ
		goto I
	}
	g = 297
	goto c
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
ap:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto bi
	}
	d9 = m.G17
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bM, ea)
	a = m.M
	if eb == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	bN = Fn4249(m, aT)
	a = m.M
	if bN == 0 {
		goto e
	}
	p = bN
	goto J
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bO {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bO + 1
bj:
	bP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bP {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bP + 1
bk:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto Y
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	P = aU
	bS = b + 72
	C = aV
	bT = 2
	goto ar
at:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bZ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bZ + 1
bl:
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b0 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto Z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	b3 = 3
	aX = aW
	b4 = b + 72
	Q = ag
	goto au
av:
	eo = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+84))
	if -1 < ep {
		goto q
	}
	if -1 < cj {
		goto q
	}
	eq = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if eq&1073741824 == 0 {
		goto q
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if er&64 == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if aZ == 0 {
		goto bn
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if ck < 1 {
		e = w
		i = q
		goto d
	}
	a0 = aZ + 16
	cl = ck
bo:
	es = *(*int32)(unsafe.Add(a, uint32(a0)))
	if es == s {
		goto t
	}
	cm = cl + -1
	if cm == 0 {
		e = w
		i = q
		goto d
	}
	a0 = a0 + 4
	cl = cm
	goto bo
q:
	eu = m.Env.PyErr_GivenExceptionMatches(m, x, s)
	a = m.M
	a2 = eu
	goto O
bn:
	a1 = x
bp:
	if a1 == 0 {
		goto bq
	}
	cn = *(*int32)(unsafe.Add(a, uint32(a1)+128))
	if cn != s {
		a1 = cn
		goto bp
	}
	goto t
bq:
	et = m.G19
	a2 = base.B2i32(s == et)
	goto O
aw:
	ew = m.G24
	if a3 != ew {
		goto br
	}
	ex = m.G24
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+44))
	ez = m.T0[ey].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aj = ez
aa:
	if aj == 0 {
		e = w
		i = 300
		goto d
	}
	y = aj
	goto P
br:
	eA = m.G23
	if a3 == eA {
		eB = m.G23
		eC = *(*int32)(unsafe.Add(a, uint32(eB)+44))
		eD = m.T0[eC].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aj = eD
		goto aa
	}
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[135])))
	eG = m.Env.PyObject_Format(m, c, eF)
	a = m.M
	aj = eG
	goto aa
ax:
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cq {
		goto ab
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cr
	if cr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	eJ = m.G13
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	T = Fn4239(m, eK, b+76, -2147483647)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ct {
		goto ac
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cu
	if cu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	if T == 0 {
		e = cs
		i = R
		goto d
	}
	E = 0
	Fn4275(m, T, E, E, E)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cv {
		e = E
		i = R
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if cw != 0 {
		e = E
		i = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	e = E
	i = R
	goto d
}
