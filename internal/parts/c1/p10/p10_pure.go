//go:build !arm64 && !amd64

package p10

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p9"
	"unsafe"
)

func Fn4003(m *base.Module, l0 int32) int32 {
	a := m.M
	var qf, b, qg, fv, qh, qi, qj, fw, fx, dl, dW, fy, fz, fA, fB, fC int32
	var fD, dX, qk, ql, qm, qn, dY, fE, dZ, fF, qo, fG, d0, qp, fH, qq int32
	var fI, fJ, fK, fL, fM, fN, fO, d1, V, cv, fP, fQ, d2, qr, qs, bA int32
	var dm, a9, qt, qu, fR, fS, qv, fT, fU, d3, cw, qw, qx, d4, dn, d5 int32
	var d6, do, dp, d7, dq, d8, d9, qy, qz, fV, fW, dr, qA, ds, fX, fY int32
	var qB, fZ, f0, qC, ar, f1, qD, f2, qE, f3, qF, f4, qG, f5, qH, f6 int32
	var qI, f7, qJ, f8, qK, f9, qL, ga, gb, gc, ea, eb, ec, qM, qN, qO int32
	var gd, qP, ge, qQ, gf, gg, qR, cx, cy, gh, gi, gj, gk, gl, qS, gm int32
	var qT, qU, qV, qW, gn, cz, gp, gq, gr, gs, qX, qY, gt, qZ, q0, ed int32
	var q1, gu, q2, q3, q4, ee, q5, q6, q7, q8, ef, q9, ra, gv, rb, rc int32
	var aE, eg, rd, re, rf, rg, cA, rh, ri, rj, rk, rl, B, dt, gw, gx int32
	var gy, aR, gz, bB, gA, rm, rn, ro, gB, gC, bC, gD, rp, rq, rr, gE int32
	var gF, bD, gG, rs, rt, ru, gH, gI, bE, gJ, rv, rw, rx, gK, gL, gM int32
	var gN, du, ry, rz, rA, gO, rB, W, eh, gP, gQ, bF, gR, bG, gS, rC int32
	var rD, rE, gT, gU, bH, gV, rF, rG, rH, gW, gX, bI, gY, rI, rJ, rK int32
	var gZ, g0, g1, g2, ei, rL, rM, rN, as, g3, g4, dv, g5, bJ, g6, rO int32
	var rP, rQ, g7, g8, bK, g9, rR, rS, rT, ha, hb, hc, hd, he, rU, hf int32
	var rV, ba, hg, rW, hh, bL, hi, rX, rY, rZ, hj, hk, hl, hm, hn, r0 int32
	var ej, r1, bb, ho, r2, hp, bM, hq, r3, r4, r5, hr, hs, ht, hu, ek int32
	var r6, r7, X, el, hv, hw, bN, hx, bO, hy, r8, r9, sa, hz, hA, bP int32
	var hB, sb, sc, sd, hC, hD, bQ, hE, se, sf, sg, hF, hG, hH, hI, hJ int32
	var sh, em, si, bc, hK, sj, hL, bR, hM, sk, sl, sm, hN, hO, hP, hQ int32
	var en, sn, so, sp, at, hR, hS, dw, hT, bS, hU, sq, sr, ss, hV, hW int32
	var bT, hX, st, su, sv, hY, hZ, h0, h1, h2, sw, h3, sx, bd, h4, sy int32
	var sz, bU, h5, h6, sA, sB, sC, h7, h8, h9, ia, ib, sD, ic, sE, be int32
	var id, sF, ie, bV, ig, sG, sH, sI, ih, ii, ij, ik, il, sJ, dx, sK int32
	var bf, im, sL, in, bW, io, sM, sN, sO, ip, iq, ir, is, eo, sP, C int32
	var dy, it, iu, iv, aS, iw, bX, ix, sQ, sR, sS, iy, iz, bY, iA, sT int32
	var sU, sV, iB, iC, bZ, iD, sW, sX, sY, iE, iF, b0, iG, sZ, s0, s1 int32
	var iH, iI, iJ, iK, ep, s2, s3, s4, au, iL, iM, dz, iN, b1, iO, s5 int32
	var s6, s7, iP, iQ, b2, iR, s8, s9, ta, iS, iT, iU, iV, iW, tb, eq int32
	var tc, bg, iX, td, iY, b3, iZ, te, tf, tg, i0, i1, i2, i3, i4, th int32
	var av, i5, i6, dA, i7, b4, i8, ti, tj, tk, i9, ja, b5, jb, tl, tm int32
	var tn, jc, jd, je, jf, jg, to, aw, tp, bh, jh, tq, ji, b6, jj, tr int32
	var ts, tt, jk, jl, jm, jn, jo, tu, tv, cB, jp, tw, tx, cC, jq, jr int32
	var js, jt, ty, tz, tA, aT, ju, dB, jv, tB, tC, tD, jw, jx, jy, tE int32
	var tF, ax, tG, tH, tI, tJ, jz, jA, jB, jC, jD, tK, tL, ay, tM, tN int32
	var tO, tP, jE, jF, jG, jH, jI, er, tQ, tR, ae, es, jJ, jK, cD, jL int32
	var b7, jM, tS, tT, tU, jN, jO, b8, jP, tV, tW, tX, jQ, jR, b9, jS int32
	var tY, tZ, t0, jT, jU, jV, jW, et, t1, t2, Y, eu, jX, jY, ca, jZ int32
	var cb, j0, t3, t4, t5, j1, j2, cc, j3, t6, t7, t8, j4, j5, cd, j6 int32
	var t9, ua, ub, j7, j8, j9, ka, kb, kc, i, az, uc, ud, ue, kd, uf int32
	var ug, uh, ke, ui, uj, uk, kf, ul, um, un, kg, uo, up, uq, kh, ur int32
	var us, ut, ki, uu, uv, uw, kj, ux, uy, uz, kk, uA, uB, uC, ev, uD int32
	var uE, uF, uG, uH, kl, km, kn, uI, ew, dC, ko, aU, ex, kp, uJ, uK int32
	var uL, kq, kr, uM, uN, ce, z, ks, kt, ku, cE, k, ey, kv, kw, l int32
	var uO, uP, uQ, uR, u, ez, kx, uS, uT, o, uU, uV, ky, kz, j, aA int32
	var kA, uW, uX, uY, kB, uZ, u0, u1, kC, u2, u3, u4, kD, u5, u6, u7 int32
	var kE, u8, u9, va, kF, vb, vc, vd, kG, ve, vf, vg, kH, vh, vi, vj int32
	var kI, vk, vl, vm, vn, vo, vp, kJ, vq, vr, kK, kL, kM, vs, vt, bi int32
	var vu, kN, vv, vw, vx, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, A int32
	var eA, dD, vy, kY, vz, vA, h, af, kZ, k0, vB, vC, vD, k1, k2, vE int32
	var vF, vG, k3, k4, vH, vI, vJ, k5, k6, vK, vL, vM, k7, k8, vN, vO int32
	var vP, vQ, vR, vS, k9, vT, vU, la, lb, lc, ld, vV, vW, vX, le, vY int32
	var vZ, v0, v1, lf, lg, v2, v3, v4, lh, v5, v6, v7, v8, li, lj, v9 int32
	var wa, wb, lk, wc, wd, we, wf, ll, lm, wg, wh, wi, ln, wj, wk, wl int32
	var wm, lo, lp, wn, wo, wp, lq, wq, wr, ws, wt, lr, ls, lt, wu, wv int32
	var eB, ww, aB, wx, eC, wy, wz, cf, wA, dE, wB, bj, lu, cF, lv, lw int32
	var lx, ly, eD, cg, lz, lA, lB, lC, wC, wD, wE, lD, lE, lF, lG, lH int32
	var lI, dF, eE, wF, lJ, wG, e, D, lK, lL, wH, wI, wJ, lM, lN, wK int32
	var wL, wM, lO, lP, wN, wO, wP, lQ, lR, wQ, wR, wS, lS, lT, wT, wU int32
	var wV, lU, lV, wW, wX, wY, lW, lX, wZ, w0, w1, lY, lZ, w2, w3, w4 int32
	var l1, l2, w5, w6, w7, w8, w9, xa, l3, xb, xc, l4, l5, l6, l7, xd int32
	var xe, xf, l8, xg, xh, xi, xj, l9, ma, xk, xl, xm, mb, xn, xo, xp int32
	var xq, mc, md, xr, xs, xt, me, xu, xv, xw, xx, mf, mg, xy, xz, xA int32
	var mh, xB, xC, xD, xE, mi, eF, xF, xG, bk, xH, xI, ch, mj, xJ, bl int32
	var mk, bm, ml, mm, mn, mo, mp, mq, mr, ms, mt, xK, xL, xM, mu, xN int32
	var xO, mv, mw, mx, my, xP, xQ, mz, mA, mB, xR, xS, mC, eG, dG, xT int32
	var xU, ci, xV, xW, dH, xX, bn, mD, bo, mE, mF, mG, mH, xY, xZ, x0 int32
	var mI, x1, x2, mJ, mK, mL, mM, mN, x3, x4, eH, x5, aC, eI, x6, eJ int32
	var x7, x8, cj, x9, eK, ya, bp, mO, cG, mP, mQ, mR, mS, mT, mU, eL int32
	var ck, mV, mW, mX, mY, yb, yc, yd, mZ, m0, m1, m2, m3, m4, m5, ye int32
	var yf, aV, yg, m6, yh, m7, yi, yj, cl, m8, m9, na, yk, yl, cm, nb int32
	var nc, nd, ne, ym, yn, yo, nf, ng, nh, yp, yq, cH, cn, ni, nj, nk int32
	var nl, yr, ys, yt, nm, nn, ag, no, eM, np, yu, yv, yw, eN, nq, yx int32
	var yy, yz, cI, yA, yB, yC, yD, aF, yE, yF, eO, nr, cJ, ns, nt, yG int32
	var yH, yI, nu, nv, ah, nw, eP, nx, yJ, yK, yL, eQ, ny, yM, yN, yO int32
	var cK, yP, yQ, yR, yS, aG, yT, yU, eR, nz, cL, nA, nB, yV, yW, yX int32
	var nC, nD, ai, nE, eS, nF, yY, yZ, y0, eT, nG, y1, y2, y3, cM, y4 int32
	var y5, y6, y7, aW, y8, cN, nH, nI, y9, za, zb, nJ, nK, aj, nL, eU int32
	var nM, zc, zd, ze, eV, nN, zf, zg, zh, cO, zi, zj, zk, zl, aX, zm int32
	var cP, nO, nP, zn, zo, zp, nQ, nR, ak, nS, eW, nT, zq, zr, zs, eX int32
	var nU, zt, zu, zv, cQ, zw, zx, zy, zz, aY, zA, cR, nV, nW, zB, zC int32
	var zD, nX, nY, S, eY, nZ, zE, zF, zG, zH, T, n0, dI, n1, zI, zJ int32
	var zK, n2, n3, zL, zM, zN, eZ, n4, zO, zP, zQ, cS, zR, zS, zT, zU int32
	var aH, zV, n5, n6, n7, n8, n9, oa, ob, oc, zW, zX, zY, od, oe, zZ int32
	var z0, al, co, R, of, og, oh, z1, z2, z3, oi, oj, z4, z5, z6, ok int32
	var ol, z7, z8, z9, e0, om, Aa, Ab, Ac, cT, Ad, Ae, Af, Ag, bq, Ah int32
	var cU, on, cp, oo, op, oq, or, os, ot, Ai, Aj, Ak, ou, ov, Z, ow int32
	var dJ, ox, Al, Am, An, oy, oz, Ao, Ap, Aq, e1, oA, Ar, As, At, cV int32
	var Au, Av, Aw, Ax, aZ, Ay, cW, oB, oC, Az, AA, AB, oD, oE, U, oF int32
	var AC, AD, AE, AF, E, oG, cX, oH, AG, AH, AI, oI, oJ, AJ, AK, AL int32
	var oK, oL, AM, AN, AO, e2, oM, AP, AQ, AR, cY, AS, AT, AU, AV, aI int32
	var AW, oN, oO, oP, oQ, oR, oS, oT, oU, AX, AY, AZ, oV, oW, oX, v int32
	var dK, A0, A1, A2, oY, A3, A4, A5, oZ, A6, A7, A8, e3, A9, Ba, Bb int32
	var Bc, Bd, o0, o1, o2, Be, e4, dL, o3, a0, o4, o5, Bf, Bg, Bh, o6 int32
	var o7, am, o8, e5, o9, Bi, Bj, Bk, e6, pa, Bl, Bm, Bn, cZ, Bo, Bp int32
	var Bq, Br, a1, Bs, c0, pb, pc, Bt, Bu, Bv, pd, pe, cq, pf, pg, Bw int32
	var Bx, By, ph, pi, e7, a2, a3, a4, aa, ab, ac, ad, pj, cr, cs, ct int32
	var pk, a5, a6, a7, a8, w, x, y, pl, aD, pm, pn, po, pp, pq, pr int32
	var ps, dM, dN, dO, dP, dQ, pt, pu, cu, e8, e9, pv, pw, px, py, pz int32
	var c1, c2, c3, c4, c5, pA, pB, F, G, H, aJ, aK, aL, aM, pC, pD int32
	var pE, pF, pG, pH, fa, fb, fc, fd, c6, I, J, K, L, pI, N, O int32
	var P, Q, pJ, f, g, aN, aO, aP, pK, pL, pM, pN, pO, p, q, r int32
	var n, s, t, pP, pQ, fe, ff, fg, fh, fi, c7, aQ, br, bs, bt, bu int32
	var bv, bw, pR, pS, fj, fk, fl, fm, fn, fo, c8, c9, da, db, dc, dd int32
	var pT, pU, de, df, dg, dh, bx, pV, pW, an, ao, ap, aq, pX, pY, di int32
	var dj, dk, dR, dS, dT, pZ, p0, by, bz, dU, p1, p2, p3, fp, fq, p4 int32
	var p5, Bz, BA, BB, fr, fs, p6, p7, p8, p9, c, d, BC, qa, BD, BE int32
	var ft, qb, dV, BF, qc, qd, BG, BH, BI, BJ, BK, BL, qe, fu int32
	var BM, BN, BO, BP, BQ, BR int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = qo, vu, wx, x6, yE, yT, y8, zm, zA, zV, Ah, Ay, AW, Bs
	qf = m.G0
	b = qf - 256
	m.G0 = b
	qg = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[0])))
	if fv == 0 {
		goto ce
	}
	if fv != l0 {
		goto cf
	}
	fu = 0
O:
	m.G0 = b + 256
	return fu
ce:
	fw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fw {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fw + 1
cg:
	fx = m.G1
	*(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[0]))) = l0
	dl = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[1]))) = dl
	dW = 0
	if dl != 0 {
		goto ch
	}
	c = dW
	d = 1
a:
	BC = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[0])))
	if qa == 0 {
		goto ci
	}
	BD = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[1])))
	if c^1|base.B2i32(BE == 0) != 0 {
		dV = qa
		goto cj
	}
	ft = m.G1
	Fn4018(m, ft+48365, d, ft+2956)
	a = m.M
	qb = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[0])))
	if qb == 0 {
		goto o
	}
	dV = qb
cj:
	BF = m.G1
	*(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[0]))) = 0
	qc = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < qc {
		goto o
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = qd
	if qd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
o:
	BK = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[0])))
	if BL != 0 {
		goto ck
	}
	qe = -1
cl:
	fu = qe
	goto O
cf:
	qh = m.G1
	qi = m.G6
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	m.Env.PyErr_SetString(m, qj, qh+92576)
	a = m.M
	fu = -1
	goto O
ch:
	fy = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < fy {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = fy + 1
cm:
	fz = m.G1
	fA = m.Env.PyImport_AddModuleRef(m, fz+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[2]))) = fA
	if fA == 0 {
		c = dW
		d = 1
		goto a
	}
	fB = m.G1
	fC = m.Env.PyImport_AddModuleRef(m, fB+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[3]))) = fC
	if fC == 0 {
		c = dW
		d = 1
		goto a
	}
	fD = 0
	dX = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[0])))
	ql = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[2])))
	qm = m.Env.PyObject_SetAttrString(m, qk, dX+76223, ql)
	a = m.M
	if !(fD <= qm) {
		c = fD
		d = 1
		goto a
	}
	qn = m.G7
	dY = *(*int32)(unsafe.Add(a, uint32(qn)))
	if dY&-65536 == 51314688 {
		goto cn
	}
	fE = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(dY) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(dY)>>(uint(fE)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	dZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dZ + 48370
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dZ + 49329
	fF = b + 48
	qo = m.Env.PyOS_snprintf(m, fF, int32(200), dZ+66380, b+fE)
	a = m.M
	fG = 1
	d0 = 0
	qp = m.Env.PyErr_WarnEx(m, d0, fF, fG)
	a = m.M
	if qp < d0 {
		c = d0
		d = fG
		goto a
	}
cn:
	fH = 0
	qq = m.G1
	fI = m.Env.PyTuple_New(m, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[4]))) = fI
	if fI == 0 {
		c = fH
		d = 1
		goto a
	}
	fJ = 0
	fK = m.G1
	fL = m.Env.PyBytes_FromStringAndSize(m, fK+95378, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[5]))) = fL
	if fL == 0 {
		c = fJ
		d = 1
		goto a
	}
	fM = 0
	fN = m.G1
	fO = m.Env.PyUnicode_FromStringAndSize(m, fN+95378, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[6]))) = fO
	if fO == 0 {
		c = fM
		d = 1
		goto a
	}
	d1 = 0
	V = m.Env.PyBytes_FromStringAndSize(m, d1, int32(5376))
	a = m.M
	if V == d1 {
		c = d1
		d = 1
		goto a
	}
	cv = V + 16
	fP = 0
	fQ = fP
	d2 = fP
co:
	qr = m.G1
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(qr+214672+d2))))
	bA = fQ
	dm = qs | 65280
	a9 = d2 + 1
cp:
	if dm&1 == 0 {
		goto cq
	}
	qt = m.G1
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(qt+214672+a9))))
	*(*uint8)(unsafe.Add(a, uint32(cv+bA))) = uint8(qu)
	fR = 1
	do = bA + fR
	dp = a9 + fR
cr:
	if 5376 <= uint32(do) {
		goto cs
	}
	if dm&512 == 0 {
		fQ = do
		d2 = dp
		goto co
	}
	bA = do
	dm = int32(uint32(dm) >> 1)
	a9 = dp
	goto cp
cs:
	if dp != 3291 {
		goto ct
	}
	d7 = 0
	dq = d7
	d8 = d7
	d9 = d7
cu:
	qy = m.G1
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(qy+213728+dq))))
	fV = qz & 511
	fW = 0
	dr = m.Env.PyUnicode_DecodeUTF8(m, cv+d8, fV, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dr
	if dr == fW {
		ds = dr
		goto P
	}
	if uint32(d9) < 56 {
		ds = dr
		goto P
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	qA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ds = qA
P:
	if ds != 0 {
		goto cv
	}
	fX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fX {
		goto Q
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fY
	if fY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Q:
	c = 0
	d = 1
	goto a
cq:
	fS = a9 + 2
	qv = m.G1
	fT = qv + 214672 + a9
	fU = int32(*(*int8)(unsafe.Add(a, uint32(fT))))
	d3 = fU & 255
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(fT+1))))
	if fU <= -1 {
		goto cw
	}
	d4 = fS
	dn = cw
	d5 = d3
R:
	d6 = dn + 3
	if d6 == 0 {
		goto cx
	}
	base.MemoryCopy(m, cv+bA, cv+(bA-(d5+dn))+-3, d6)
cx:
	do = d6 + bA
	dp = d4
	goto cr
cw:
	if !(base.I32_extend8_s(cw) < 0) {
		d4 = fS
		dn = cw & 31
		d5 = cw<<2&384 + d3
		goto R
	}
	qw = m.G1
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(qw+214672+a9+2))))
	d4 = a9 + 3
	dn = qx
	d5 = cw<<7&16256 + d3
	goto R
S:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	c = p8
	d = p9
	goto a
ct:
	Bz = m.G1
	BA = m.G6
	BB = *(*int32)(unsafe.Add(a, uint32(BA)))
	m.Env.PyErr_SetString(m, BB, Bz+64509)
	a = m.M
	fr = 1
	fs = 0
	p6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < p6 {
		c = fs
		d = fr
		goto a
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = p7
	if p7 != 0 {
		c = fs
		d = fr
		goto a
	}
	p8 = fs
	p9 = fr
	goto S
cy:
	qC = m.G1
	ar = cv + fZ
	f1 = m.Env.PyBytes_FromStringAndSize(m, ar, int32(172))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[7]))) = f1
	if f1 == 0 {
		goto j
	}
	qD = m.G1
	f2 = m.Env.PyBytes_FromStringAndSize(m, ar+172, int32(68))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[8]))) = f2
	if f2 == 0 {
		goto j
	}
	qE = m.G1
	f3 = m.Env.PyBytes_FromStringAndSize(m, ar+240, int32(157))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[9]))) = f3
	if f3 == 0 {
		goto j
	}
	qF = m.G1
	f4 = m.Env.PyBytes_FromStringAndSize(m, ar+397, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[10]))) = f4
	if f4 == 0 {
		goto j
	}
	qG = m.G1
	f5 = m.Env.PyBytes_FromStringAndSize(m, ar+429, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[11]))) = f5
	if f5 == 0 {
		goto j
	}
	qH = m.G1
	f6 = m.Env.PyBytes_FromStringAndSize(m, ar+445, int32(39))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[12]))) = f6
	if f6 == 0 {
		goto j
	}
	qI = m.G1
	f7 = m.Env.PyBytes_FromStringAndSize(m, ar+484, int32(49))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[13]))) = f7
	if f7 == 0 {
		goto j
	}
	qJ = m.G1
	f8 = m.Env.PyBytes_FromStringAndSize(m, ar+533, int32(40))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[14]))) = f8
	if f8 == 0 {
		goto j
	}
	qK = m.G1
	f9 = m.Env.PyBytes_FromStringAndSize(m, ar+573, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[15]))) = f9
	if f9 == 0 {
		goto j
	}
	qL = m.G1
	ga = m.Env.PyBytes_FromStringAndSize(m, ar+606, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[16]))) = ga
	if ga == 0 {
		goto j
	}
	gb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gb {
		goto T
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gc
	if gc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	ea = 184
cz:
	eb = 1
	ec = 0
	qM = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(qM+846116+ea)))
	qO = m.Env.PyObject_Hash(m, qN)
	a = m.M
	if qO == -1 {
		c = ec
		d = eb
		goto a
	}
	gd = ea + 4
	if gd != 1156 {
		ea = gd
		goto cz
	}
	qP = m.G1
	ge = m.Env.PyLong_FromLong(m, int32(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[17]))) = ge
	if ge == 0 {
		c = ec
		d = eb
		goto a
	}
	qQ = m.G1
	gf = m.Env.PyLong_FromLong(m, int32(1001))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[18]))) = gf
	if gf == 0 {
		c = ec
		d = eb
		goto a
	}
	gg = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if gg == 0 {
		goto w
	}
	qR = m.G1
	cx = m.Env.PyUnicode_FromStringAndSize(m, qR+82819, int32(9))
	a = m.M
	if cx == 0 {
		goto w
	}
	cy = m.Env.PyObject_GetItem(m, gg, cx)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gh {
		goto U
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = gi
	if gi != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
U:
	if cy == 0 {
		goto w
	}
	gj = m.Env.PyObject_IsTrue(m, cy)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < gk {
		goto V
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = gl
	if gl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
V:
	if gj == -1 {
		goto w
	}
	qS = m.G1
	*(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[19]))) = gj
cA:
	qV = m.Env.PyErr_Occurred(m)
	a = m.M
	if qV != 0 {
		goto h
	}
	qW = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = qW
	gn = 1
	cz = m.Env.PyTuple_Pack(m, gn, b)
	a = m.M
	if cz == 0 {
		goto cB
	}
	gp = m.G1
	gq = Fn4004(m, 0, gp+694080, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[20]))) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < gr {
		gt = gq
		goto cC
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = gs
	if gs != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cD:
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[20])))
	gt = qY
cC:
	if gt != 0 {
		goto W
	}
cB:
	qZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if qZ == 0 {
		goto W
	}
	c = gn
	d = 1
	goto a
cv:
	qB = m.G1
	*(*int32)(unsafe.Add(a, uint32(qB+846116+dq+184))) = ds
	fZ = d8 + fV
	f0 = d9 + 1
	if f0 != 233 {
		dq = dq + 4
		d8 = fZ
		d9 = f0
		goto cu
	}
	goto cy
j:
	fp = 1
	fq = 0
	p4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < p4 {
		c = fq
		d = fp
		goto a
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = p5
	if p5 == 0 {
		p8 = fq
		p9 = fp
		goto S
	}
	c = fq
	d = fp
	goto a
w:
	gm = 1
	qT = m.G1
	*(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[19]))) = gm
	qU = m.Env.PyErr_Occurred(m)
	a = m.M
	if qU == 0 {
		goto cA
	}
	c = gm
	d = 1
	goto a
h:
	p3 = 1
	c = p3
	d = p3
	goto a
W:
	q0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q0 != 0 {
		goto h
	}
	ed = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[20])))
	gu = Fn4004(m, q1, ed+694168, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[21]))) = gu
	if gu != 0 {
		goto cE
	}
	q2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q2 != 0 {
		goto h
	}
cE:
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[22])))
	if q4 == 0 {
		goto cF
	}
	ee = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[0])))
	q6 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[23])))
	q7 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[24])))
	q8 = m.Env.PyObject_SetAttr(m, q5, q6, q7)
	a = m.M
	if q8 < 0 {
		goto h
	}
cF:
	ef = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ef == 0 {
		goto h
	}
	q9 = m.G1
	ra = m.Env.PyDict_GetItemString(m, ef, q9+48370)
	a = m.M
	if ra != 0 {
		goto cG
	}
	gv = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[0])))
	rc = m.Env.PyDict_SetItemString(m, ef, gv+48370, rb)
	a = m.M
	if rc < 0 {
		goto h
	}
cG:
	aE = m.G1
	eg = m.G9
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[25]))) = eg
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[26]))) = eg
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[27]))) = eg
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[28]))) = aE + 847224
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[29]))) = aE + 847072
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[30]))) = aE + 846984
	rd = Fn4005(m)
	a = m.M
	if rd < 0 {
		goto h
	}
	re = Fn4006(m)
	a = m.M
	if re < 0 {
		goto h
	}
	rf = Fn4007(m)
	a = m.M
	if rf < 0 {
		goto h
	}
	rg = Fn4008(m)
	a = m.M
	if rg < 0 {
		goto h
	}
	cA = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rh
	ri = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ri
	rj = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rj
	rk = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = rk
	rl = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[35])))
	B = Fn4009(m, rl, b+48, 4)
	a = m.M
	if B == 0 {
		goto h
	}
	dt = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[34])))
	gx = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[33])))
	gy = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[32])))
	aR = 1
	gz = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[31])))
	bB = Fn4010(m, B, gz)
	a = m.M
	if bB == 0 {
		f = aR
		g = B
		goto b
	}
	gA = 0
	rm = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[1])))
	ro = m.Env.PyDict_SetItem(m, rn, gz, bB)
	a = m.M
	if ro < gA {
		N = bB
		O = aR
		P = gA
		Q = B
		goto e
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gB {
		goto X
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gC
	if gC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
X:
	bC = Fn4010(m, B, gy)
	a = m.M
	if bC == 0 {
		f = aR
		g = B
		goto b
	}
	gD = 0
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[1])))
	rr = m.Env.PyDict_SetItem(m, rq, gy, bC)
	a = m.M
	if rr < gD {
		N = bC
		O = aR
		P = gD
		Q = B
		goto e
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gE {
		goto Y
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gF
	if gF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
Y:
	bD = Fn4010(m, B, gx)
	a = m.M
	if bD == 0 {
		f = aR
		g = B
		goto b
	}
	gG = 0
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[1])))
	ru = m.Env.PyDict_SetItem(m, rt, gx, bD)
	a = m.M
	if ru < gG {
		N = bD
		O = aR
		P = gG
		Q = B
		goto e
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gH {
		goto Z
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gI
	if gI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
Z:
	bE = Fn4010(m, B, gw)
	a = m.M
	if bE == 0 {
		f = aR
		g = B
		goto b
	}
	gJ = 0
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[1])))
	rx = m.Env.PyDict_SetItem(m, rw, gw, bE)
	a = m.M
	if rx < gJ {
		I = bE
		J = aR
		K = B
		L = gJ
		goto f
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gK {
		goto aa
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gL
	if gL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aa:
	gM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gM {
		goto ab
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gN
	if gN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	du = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ry
	rz = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rz
	rA = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rA
	gO = 1
	rB = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[39])))
	W = Fn4009(m, rB, b+48, 3)
	a = m.M
	if W != 0 {
		goto cH
	}
	c = gO
	d = 2
	goto a
x:
	dU = 1
	if bz == 0 {
		c = dU
		d = by
		goto a
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < p1 {
		c = dU
		d = by
		goto a
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = p2
	if p2 != 0 {
		c = dU
		d = by
		goto a
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	c = dU
	d = by
	goto a
ac:
	pZ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < pZ {
		by = dR
		bz = dT
		goto x
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = p0
	if p0 != 0 {
		by = dR
		bz = dT
		goto x
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	by = dR
	bz = dT
	goto x
y:
	if dj == 0 {
		by = di
		bz = dk
		goto x
	}
	dR = di
	dS = dj
	dT = dk
	goto ac
l:
	pX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < pX {
		di = an
		dj = ao
		dk = aq
		goto y
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = pY
	if pY != 0 {
		di = an
		dj = ao
		dk = aq
		goto y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	di = an
	dj = ao
	dk = aq
	goto y
z:
	if bx == 0 {
		goto B
	}
	pV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < pV {
		goto B
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pW
	if pW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
B:
	if dg == 0 {
		di = de
		dj = df
		dk = dh
		goto y
	}
	an = de
	ao = df
	ap = dg
	aq = dh
	goto l
C:
	pT = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < pT {
		de = c8
		df = c9
		dg = da
		dh = dc
		bx = dd
		goto z
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = pU
	if pU != 0 {
		de = c8
		df = c9
		dg = da
		dh = dc
		bx = dd
		goto z
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	de = c8
	df = c9
	dg = da
	dh = dc
	bx = dd
	goto z
ad:
	if fm == 0 {
		de = fj
		df = fk
		dg = fl
		dh = fn
		bx = fo
		goto z
	}
	c8 = fj
	c9 = fk
	da = fl
	db = fm
	dc = fn
	dd = fo
	goto C
r:
	pR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < pR {
		goto ae
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = pS
	if pS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ae:
	fj = br
	fk = bs
	fl = bt
	fm = bu
	fn = bv
	fo = bw
	goto ad
af:
	c7 = 0
	if fe == c7 {
		fj = ff
		fk = c7
		fl = fg
		fm = fh
		fn = c7
		fo = fi
		goto ad
	}
	aQ = fe
	br = ff
	bs = c7
	bt = fg
	bu = fh
	bv = c7
	bw = fi
	goto r
c:
	pP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < pP {
		goto ag
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = pQ
	if pQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	fe = p
	ff = q
	fg = r
	fh = t
	fi = s
	goto af
ah:
	pO = 0
	p = pO
	q = pK
	r = pL
	n = pM
	s = pN
	t = pO
	goto c
m:
	pK = aN
	pL = aO
	pM = aP
	pN = 0
	goto ah
b:
	aN = f
	aO = 0
	aP = g
	goto m
e:
	pJ = 0
	p = N
	q = O
	r = P
	n = Q
	s = pJ
	t = pJ
	goto c
f:
	pI = 0
	p = I
	q = J
	r = pI
	n = K
	s = L
	t = pI
	goto c
cH:
	eh = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[38])))
	gQ = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[37])))
	bF = 2
	gR = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[36])))
	bG = Fn4010(m, W, gR)
	a = m.M
	if bG == 0 {
		f = bF
		g = W
		goto b
	}
	gS = 0
	rC = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[1])))
	rE = m.Env.PyDict_SetItem(m, rD, gR, bG)
	a = m.M
	if rE < gS {
		N = bG
		O = bF
		P = gS
		Q = W
		goto e
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gT {
		goto ai
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gU
	if gU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ai:
	bH = Fn4010(m, W, gQ)
	a = m.M
	if bH == 0 {
		f = bF
		g = W
		goto b
	}
	gV = 0
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[1])))
	rH = m.Env.PyDict_SetItem(m, rG, gQ, bH)
	a = m.M
	if rH < gV {
		N = bH
		O = bF
		P = gV
		Q = W
		goto e
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gW {
		goto aj
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gX
	if gX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aj:
	bI = Fn4010(m, W, gP)
	a = m.M
	if bI == 0 {
		f = bF
		g = W
		goto b
	}
	gY = 0
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[1])))
	rK = m.Env.PyDict_SetItem(m, rJ, gP, bI)
	a = m.M
	if rK < gY {
		I = bI
		J = bF
		K = W
		L = gY
		goto f
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gZ {
		goto ak
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = g0
	if g0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ak:
	g1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g1 {
		goto al
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g2
	if g2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	ei = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rL
	rM = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rM
	rN = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[42])))
	as = Fn4009(m, rN, b+48, 2)
	a = m.M
	if as == 0 {
		c = gO
		d = 3
		goto a
	}
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[41])))
	dv = 3
	g5 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[40])))
	bJ = Fn4010(m, as, g5)
	a = m.M
	if bJ == 0 {
		f = dv
		g = as
		goto b
	}
	g6 = 0
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[1])))
	rQ = m.Env.PyDict_SetItem(m, rP, g5, bJ)
	a = m.M
	if rQ < g6 {
		N = bJ
		O = dv
		P = g6
		Q = as
		goto e
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g7 {
		goto am
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g8
	if g8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
am:
	bK = Fn4010(m, as, g4)
	a = m.M
	if bK == 0 {
		f = dv
		g = as
		goto b
	}
	g9 = 0
	rR = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[1])))
	rT = m.Env.PyDict_SetItem(m, rS, g4, bK)
	a = m.M
	if rT < g9 {
		I = bK
		J = dv
		K = as
		L = g9
		goto f
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ha {
		goto an
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hb
	if hb != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
an:
	hc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hc {
		goto ao
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hd
	if hd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ao:
	he = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rU
	hf = 1
	rV = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[44])))
	ba = Fn4009(m, rV, b+48, hf)
	a = m.M
	if ba == 0 {
		c = hf
		d = 4
		goto a
	}
	hg = 4
	rW = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[43])))
	bL = Fn4010(m, ba, hh)
	a = m.M
	if bL == 0 {
		f = hg
		g = ba
		goto b
	}
	hi = 0
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[1])))
	rZ = m.Env.PyDict_SetItem(m, rY, hh, bL)
	a = m.M
	if rZ < hi {
		I = bL
		J = hg
		K = ba
		L = hi
		goto f
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hj {
		goto ap
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hk
	if hk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ap:
	hl = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hl {
		goto aq
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hm
	if hm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aq:
	hn = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r0
	ej = 1
	r1 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[46])))
	bb = Fn4009(m, r1, b+48, ej)
	a = m.M
	if bb == 0 {
		c = ej
		d = 5
		goto a
	}
	ho = 5
	r2 = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[45])))
	bM = Fn4010(m, bb, hp)
	a = m.M
	if bM == 0 {
		f = ho
		g = bb
		goto b
	}
	hq = 0
	r3 = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[1])))
	r5 = m.Env.PyDict_SetItem(m, r4, hp, bM)
	a = m.M
	if r5 < hq {
		I = bM
		J = ho
		K = bb
		L = hq
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hr {
		goto ar
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hs
	if hs != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ar:
	ht = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ht {
		goto as
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hu
	if hu != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
as:
	ek = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r6
	BM = *(*int64)(unsafe.Add(a, uint32(ek)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = BM
	r7 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[49])))
	X = Fn4009(m, r7, b+48, 3)
	a = m.M
	if X == 0 {
		c = ej
		d = 6
		goto a
	}
	el = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[50])))
	hw = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[48])))
	bN = 6
	hx = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[47])))
	bO = Fn4010(m, X, hx)
	a = m.M
	if bO == 0 {
		f = bN
		g = X
		goto b
	}
	hy = 0
	r8 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[1])))
	sa = m.Env.PyDict_SetItem(m, r9, hx, bO)
	a = m.M
	if sa < hy {
		N = bO
		O = bN
		P = hy
		Q = X
		goto e
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hz {
		goto at
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hA
	if hA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
at:
	bP = Fn4010(m, X, hw)
	a = m.M
	if bP == 0 {
		f = bN
		g = X
		goto b
	}
	hB = 0
	sb = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[1])))
	sd = m.Env.PyDict_SetItem(m, sc, hw, bP)
	a = m.M
	if sd < hB {
		N = bP
		O = bN
		P = hB
		Q = X
		goto e
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hC {
		goto au
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hD
	if hD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
au:
	bQ = Fn4010(m, X, hv)
	a = m.M
	if bQ == 0 {
		f = bN
		g = X
		goto b
	}
	hE = 0
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[1])))
	sg = m.Env.PyDict_SetItem(m, sf, hv, bQ)
	a = m.M
	if sg < hE {
		I = bQ
		J = bN
		K = X
		L = hE
		goto f
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hF {
		goto av
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hG
	if hG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
av:
	hH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hH {
		goto aw
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hI
	if hI != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aw:
	hJ = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sh
	em = 1
	si = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[52])))
	bc = Fn4009(m, si, b+48, em)
	a = m.M
	if bc == 0 {
		c = em
		d = 8
		goto a
	}
	hK = 8
	sj = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[51])))
	bR = Fn4010(m, bc, hL)
	a = m.M
	if bR == 0 {
		f = hK
		g = bc
		goto b
	}
	hM = 0
	sk = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[1])))
	sm = m.Env.PyDict_SetItem(m, sl, hL, bR)
	a = m.M
	if sm < hM {
		I = bR
		J = hK
		K = bc
		L = hM
		goto f
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hN {
		goto ax
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hO
	if hO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ax:
	hP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hP {
		goto ay
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hQ
	if hQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ay:
	en = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sn
	so = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = so
	sp = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[55])))
	at = Fn4009(m, sp, b+48, 2)
	a = m.M
	if at == 0 {
		c = em
		d = 9
		goto a
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[54])))
	dw = 9
	hT = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[53])))
	bS = Fn4010(m, at, hT)
	a = m.M
	if bS == 0 {
		f = dw
		g = at
		goto b
	}
	hU = 0
	sq = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[1])))
	ss = m.Env.PyDict_SetItem(m, sr, hT, bS)
	a = m.M
	if ss < hU {
		N = bS
		O = dw
		P = hU
		Q = at
		goto e
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hV {
		goto az
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hW
	if hW != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
az:
	bT = Fn4010(m, at, hS)
	a = m.M
	if bT == 0 {
		f = dw
		g = at
		goto b
	}
	hX = 0
	st = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[1])))
	sv = m.Env.PyDict_SetItem(m, su, hS, bT)
	a = m.M
	if sv < hX {
		I = bT
		J = dw
		K = at
		L = hX
		goto f
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hY {
		goto aA
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hZ
	if hZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aA:
	h0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < h0 {
		goto aB
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = h1
	if h1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aB:
	h2 = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sw
	h3 = 1
	sx = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[57])))
	bd = Fn4009(m, sx, b+48, h3)
	a = m.M
	if bd == 0 {
		c = h3
		d = 10
		goto a
	}
	h4 = 10
	sy = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[56])))
	bU = Fn4010(m, bd, sz)
	a = m.M
	if bU == 0 {
		f = h4
		g = bd
		goto b
	}
	h5 = 0
	h6 = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[1])))
	sB = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[58])))
	sC = m.Env.PyDict_SetItem(m, sA, sB, bU)
	a = m.M
	if sC < h5 {
		I = bU
		J = h4
		K = bd
		L = h5
		goto f
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < h7 {
		goto aC
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = h8
	if h8 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aC:
	h9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < h9 {
		goto aD
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ia
	if ia != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aD:
	ib = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sD
	ic = 1
	sE = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[60])))
	be = Fn4009(m, sE, b+48, ic)
	a = m.M
	if be == 0 {
		c = ic
		d = 11
		goto a
	}
	id = 11
	sF = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[59])))
	bV = Fn4010(m, be, ie)
	a = m.M
	if bV == 0 {
		f = id
		g = be
		goto b
	}
	ig = 0
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[1])))
	sI = m.Env.PyDict_SetItem(m, sH, ie, bV)
	a = m.M
	if sI < ig {
		I = bV
		J = id
		K = be
		L = ig
		goto f
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ih {
		goto aE
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ii
	if ii != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aE:
	ij = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ij {
		goto aF
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ik
	if ik != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aF:
	il = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sJ
	dx = 1
	sK = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[62])))
	bf = Fn4009(m, sK, b+48, dx)
	a = m.M
	if bf == 0 {
		c = dx
		d = 12
		goto a
	}
	im = 12
	sL = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[61])))
	bW = Fn4010(m, bf, in)
	a = m.M
	if bW == 0 {
		f = im
		g = bf
		goto b
	}
	io = 0
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[1])))
	sO = m.Env.PyDict_SetItem(m, sN, in, bW)
	a = m.M
	if sO < io {
		I = bW
		J = im
		K = bf
		L = io
		goto f
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ip {
		goto aG
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iq
	if iq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aG:
	ir = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ir {
		goto aH
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = is
	if is != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aH:
	eo = m.G1
	BN = *(*int64)(unsafe.Add(a, uint32(eo)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = BN
	BO = *(*int64)(unsafe.Add(a, uint32(eo)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = BO
	sP = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[65])))
	C = Fn4009(m, sP, b+48, 4)
	a = m.M
	if C == 0 {
		c = dx
		d = 13
		goto a
	}
	dy = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[66])))
	iu = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[64])))
	iv = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[67])))
	aS = 13
	iw = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[63])))
	bX = Fn4010(m, C, iw)
	a = m.M
	if bX == 0 {
		f = aS
		g = C
		goto b
	}
	ix = 0
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[1])))
	sS = m.Env.PyDict_SetItem(m, sR, iw, bX)
	a = m.M
	if sS < ix {
		N = bX
		O = aS
		P = ix
		Q = C
		goto e
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iy {
		goto aI
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iz
	if iz != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aI:
	bY = Fn4010(m, C, iv)
	a = m.M
	if bY == 0 {
		f = aS
		g = C
		goto b
	}
	iA = 0
	sT = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[1])))
	sV = m.Env.PyDict_SetItem(m, sU, iv, bY)
	a = m.M
	if sV < iA {
		N = bY
		O = aS
		P = iA
		Q = C
		goto e
	}
	iB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iB {
		goto aJ
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iC
	if iC != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aJ:
	bZ = Fn4010(m, C, iu)
	a = m.M
	if bZ == 0 {
		f = aS
		g = C
		goto b
	}
	iD = 0
	sW = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[1])))
	sY = m.Env.PyDict_SetItem(m, sX, iu, bZ)
	a = m.M
	if sY < iD {
		N = bZ
		O = aS
		P = iD
		Q = C
		goto e
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iE {
		goto aK
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iF
	if iF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aK:
	b0 = Fn4010(m, C, it)
	a = m.M
	if b0 == 0 {
		f = aS
		g = C
		goto b
	}
	iG = 0
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[1])))
	s1 = m.Env.PyDict_SetItem(m, s0, it, b0)
	a = m.M
	if s1 < iG {
		I = b0
		J = aS
		K = C
		L = iG
		goto f
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iH {
		goto aL
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iI
	if iI != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aL:
	iJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iJ {
		goto aM
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iK
	if iK != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	ep = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s2
	s3 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s3
	s4 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[70])))
	au = Fn4009(m, s4, b+48, 2)
	a = m.M
	if au == 0 {
		c = dx
		d = 14
		goto a
	}
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[69])))
	dz = 14
	iN = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[68])))
	b1 = Fn4010(m, au, iN)
	a = m.M
	if b1 == 0 {
		f = dz
		g = au
		goto b
	}
	iO = 0
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[1])))
	s7 = m.Env.PyDict_SetItem(m, s6, iN, b1)
	a = m.M
	if s7 < iO {
		N = b1
		O = dz
		P = iO
		Q = au
		goto e
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iP {
		goto aN
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iQ
	if iQ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aN:
	b2 = Fn4010(m, au, iM)
	a = m.M
	if b2 == 0 {
		f = dz
		g = au
		goto b
	}
	iR = 0
	s8 = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[1])))
	ta = m.Env.PyDict_SetItem(m, s9, iM, b2)
	a = m.M
	if ta < iR {
		I = b2
		J = dz
		K = au
		L = iR
		goto f
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iS {
		goto aO
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iT
	if iT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aO:
	iU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iU {
		goto aP
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iV
	if iV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aP:
	iW = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tb
	eq = 1
	tc = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[72])))
	bg = Fn4009(m, tc, b+48, eq)
	a = m.M
	if bg == 0 {
		c = eq
		d = 15
		goto a
	}
	iX = 15
	td = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[71])))
	b3 = Fn4010(m, bg, iY)
	a = m.M
	if b3 == 0 {
		f = iX
		g = bg
		goto b
	}
	iZ = 0
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[1])))
	tg = m.Env.PyDict_SetItem(m, tf, iY, b3)
	a = m.M
	if tg < iZ {
		I = b3
		J = iX
		K = bg
		L = iZ
		goto f
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < i0 {
		goto aQ
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = i1
	if i1 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aQ:
	i2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < i2 {
		goto aR
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = i3
	if i3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aR:
	i4 = m.G1
	BP = *(*int64)(unsafe.Add(a, uint32(i4)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = BP
	th = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[74])))
	av = Fn4009(m, th, b+48, 2)
	a = m.M
	if av == 0 {
		c = eq
		d = 16
		goto a
	}
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[75])))
	dA = 16
	i7 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[73])))
	b4 = Fn4010(m, av, i7)
	a = m.M
	if b4 == 0 {
		f = dA
		g = av
		goto b
	}
	i8 = 0
	ti = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[1])))
	tk = m.Env.PyDict_SetItem(m, tj, i7, b4)
	a = m.M
	if tk < i8 {
		N = b4
		O = dA
		P = i8
		Q = av
		goto e
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i9 {
		goto aS
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ja
	if ja != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aS:
	b5 = Fn4010(m, av, i6)
	a = m.M
	if b5 == 0 {
		f = dA
		g = av
		goto b
	}
	jb = 0
	tl = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[1])))
	tn = m.Env.PyDict_SetItem(m, tm, i6, b5)
	a = m.M
	if tn < jb {
		I = b5
		J = dA
		K = av
		L = jb
		goto f
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jc {
		goto aT
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jd
	if jd != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aT:
	je = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < je {
		goto aU
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jf
	if jf != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aU:
	jg = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = to
	aw = 1
	tp = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[77])))
	bh = Fn4009(m, tp, b+48, aw)
	a = m.M
	if bh == 0 {
		c = aw
		d = 17
		goto a
	}
	jh = 17
	tq = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[76])))
	b6 = Fn4010(m, bh, ji)
	a = m.M
	if b6 == 0 {
		f = jh
		g = bh
		goto b
	}
	jj = 0
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[1])))
	tt = m.Env.PyDict_SetItem(m, ts, ji, b6)
	a = m.M
	if tt < jj {
		I = b6
		J = jh
		K = bh
		L = jj
		goto f
	}
	jk = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jk {
		goto aV
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jl
	if jl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aV:
	jm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jm {
		goto aW
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jn
	if jn != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aW:
	jo = 20
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[43])))
	cB = Fn4011(m, tv)
	a = m.M
	if cB == 0 {
		c = aw
		d = jo
		goto a
	}
	jp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jp
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tx
	cC = Fn4012(m, cB, b+52, -2147483647, jp)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jq {
		goto aX
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jr
	if jr != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aX:
	if cC == 0 {
		c = aw
		d = jo
		goto a
	}
	js = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < js {
		goto aY
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jt
	if jt != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aY:
	ty = m.G5
	tz = m.G11
	tA = m.G12
	if cC == ty {
		goto cI
	}
	aT = tz
cJ:
	ju = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ju {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ju + 1
cK:
	dB = 0
	jv = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[1])))
	tC = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[79])))
	tD = m.Env.PyDict_SetItem(m, tB, tC, aT)
	a = m.M
	if dB <= tD {
		goto cL
	}
	aN = 20
	aO = dB
	aP = aT
	goto m
cI:
	aT = tA
	goto cJ
cL:
	jw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jw {
		goto aZ
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jx
	if jx != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aZ:
	jy = 21
	tE = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[47])))
	ax = Fn4011(m, tF)
	a = m.M
	if ax == 0 {
		c = aw
		d = jy
		goto a
	}
	tG = m.G12
	if ax == tG {
		goto a0
	}
	tH = m.G11
	if ax == tH {
		goto a0
	}
	tI = m.G5
	if ax != tI {
		goto cM
	}
a0:
	tJ = m.G12
	jB = base.B2i32(ax == tJ)
cN:
	jC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jC {
		goto a1
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jD
	if jD != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a1:
	if jB != 0 {
		goto cO
	}
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[79])))
	ay = Fn4011(m, tL)
	a = m.M
	if ay == 0 {
		c = aw
		d = jy
		goto a
	}
	tM = m.G12
	if ay == tM {
		goto a2
	}
	tN = m.G11
	if ay == tN {
		goto a2
	}
	tO = m.G5
	if ay != tO {
		goto cP
	}
a2:
	tP = m.G12
	jG = base.B2i32(ay == tP)
cQ:
	jH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jH {
		goto a3
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jI
	if jI != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a3:
	if jG == 0 {
		goto cR
	}
cO:
	er = m.G1
	BQ = *(*int64)(unsafe.Add(a, uint32(er)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = BQ
	tQ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tQ
	tR = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[82])))
	ae = Fn4009(m, tR, b+48, 3)
	a = m.M
	if ae != 0 {
		goto cS
	}
	c = aw
	d = 22
	goto a
a4:
	c6 = 0
	if fd == c6 {
		fe = fa
		ff = fb
		fg = fc
		fh = c6
		fi = c6
		goto af
	}
	p = fa
	q = fb
	r = fc
	n = fd
	s = c6
	t = c6
	goto c
a5:
	fa = pG
	fb = 21
	fc = 0
	fd = pH
	goto a4
cM:
	jz = 0
	jA = m.Env.PyObject_IsTrue(m, ax)
	a = m.M
	if jA < jz {
		pG = jz
		pH = ax
		goto a5
	}
	jB = jA
	goto cN
a6:
	pF = 0
	p = pF
	q = cD
	r = pD
	n = ae
	s = pF
	t = pE
	goto c
n:
	pC = 0
	p = pC
	q = aJ
	r = pC
	n = aK
	s = aL
	t = aM
	goto c
u:
	kc = 0
	i = m.Env.PySet_New(m, kc)
	a = m.M
	if i != 0 {
		goto cT
	}
	c = aw
	d = 28
	goto a
a7:
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
	goto u
cR:
	et = m.G1
	BR = *(*int64)(unsafe.Add(a, uint32(et)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = BR
	t1 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t1
	t2 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[83])))
	Y = Fn4009(m, t2, b+48, 3)
	a = m.M
	if Y != 0 {
		goto cU
	}
	c = aw
	d = 24
	goto a
cP:
	jE = 0
	jF = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if jF < jE {
		pG = jE
		pH = ay
		goto a5
	}
	jG = jF
	goto cQ
cS:
	es = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[81])))
	jK = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[84])))
	cD = 22
	jL = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[80])))
	b7 = Fn4010(m, ae, jL)
	a = m.M
	if b7 == 0 {
		aN = cD
		aO = dB
		aP = ae
		goto m
	}
	jM = 0
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[1])))
	tU = m.Env.PyDict_SetItem(m, tT, jL, b7)
	a = m.M
	if tU < jM {
		pD = jM
		pE = b7
		goto a6
	}
	jN = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jN {
		goto a8
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jO
	if jO != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
a8:
	b8 = Fn4010(m, ae, jK)
	a = m.M
	if b8 == 0 {
		f = cD
		g = ae
		goto b
	}
	jP = 0
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[1])))
	tX = m.Env.PyDict_SetItem(m, tW, jK, b8)
	a = m.M
	if tX < jP {
		pD = jP
		pE = b8
		goto a6
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jQ {
		goto a9
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jR
	if jR != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
a9:
	b9 = Fn4010(m, ae, jJ)
	a = m.M
	if b9 == 0 {
		f = cD
		g = ae
		goto b
	}
	jS = 0
	tY = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[1])))
	t0 = m.Env.PyDict_SetItem(m, tZ, jJ, b9)
	a = m.M
	if t0 < jS {
		aJ = cD
		aK = ae
		aL = jS
		aM = b9
		goto n
	}
	jT = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jT {
		goto ba
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jU
	if jU != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ba:
	jV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jV {
		goto u
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jW
	if jW == 0 {
		kb = ae
		goto a7
	}
	goto u
cU:
	eu = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[81])))
	jY = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[84])))
	ca = 24
	jZ = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[80])))
	cb = Fn4010(m, Y, jZ)
	a = m.M
	if cb == 0 {
		aN = ca
		aO = dB
		aP = Y
		goto m
	}
	j0 = 0
	t3 = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[1])))
	t5 = m.Env.PyDict_SetItem(m, t4, jZ, cb)
	a = m.M
	if t5 < j0 {
		aJ = ca
		aK = Y
		aL = j0
		aM = cb
		goto n
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < j1 {
		goto bb
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = j2
	if j2 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bb:
	cc = Fn4010(m, Y, jY)
	a = m.M
	if cc == 0 {
		f = ca
		g = Y
		goto b
	}
	j3 = 0
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[1])))
	t8 = m.Env.PyDict_SetItem(m, t7, jY, cc)
	a = m.M
	if t8 < j3 {
		aJ = ca
		aK = Y
		aL = j3
		aM = cc
		goto n
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < j4 {
		goto bc
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = j5
	if j5 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bc:
	cd = Fn4010(m, Y, jX)
	a = m.M
	if cd == 0 {
		f = ca
		g = Y
		goto b
	}
	j6 = 0
	t9 = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[1])))
	ub = m.Env.PyDict_SetItem(m, ua, jX, cd)
	a = m.M
	if ub < j6 {
		aJ = ca
		aK = Y
		aL = j6
		aM = cd
		goto n
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < j7 {
		goto bd
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = j8
	if j8 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bd:
	j9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < j9 {
		goto u
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ka
	if ka != 0 {
		goto u
	}
	kb = Y
	goto a7
cT:
	az = 28
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[85])))
	ue = m.Env.PySet_Add(m, i, ud)
	a = m.M
	if ue < 0 {
		F = az
		G = i
		H = kc
		goto g
	}
	kd = 0
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[86])))
	uh = m.Env.PySet_Add(m, i, ug)
	a = m.M
	if uh < kd {
		F = az
		G = i
		H = kd
		goto g
	}
	ke = 0
	ui = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[87])))
	uk = m.Env.PySet_Add(m, i, uj)
	a = m.M
	if uk < ke {
		F = az
		G = i
		H = ke
		goto g
	}
	kf = 0
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[88])))
	un = m.Env.PySet_Add(m, i, um)
	a = m.M
	if un < kf {
		F = az
		G = i
		H = kf
		goto g
	}
	kg = 0
	uo = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[89])))
	uq = m.Env.PySet_Add(m, i, up)
	a = m.M
	if uq < kg {
		F = az
		G = i
		H = kg
		goto g
	}
	kh = 0
	ur = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[90])))
	ut = m.Env.PySet_Add(m, i, us)
	a = m.M
	if ut < kh {
		F = az
		G = i
		H = kh
		goto g
	}
	ki = 0
	uu = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[91])))
	uw = m.Env.PySet_Add(m, i, uv)
	a = m.M
	if uw < ki {
		F = az
		G = i
		H = ki
		goto g
	}
	kj = 0
	ux = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[92])))
	uz = m.Env.PySet_Add(m, i, uy)
	a = m.M
	if uz < kj {
		F = az
		G = i
		H = kj
		goto g
	}
	kk = 0
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[93])))
	uC = m.Env.PySet_Add(m, i, uB)
	a = m.M
	if uC < kk {
		F = az
		G = i
		H = kk
		goto g
	}
	ev = 0
	uD = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[94])))
	uF = m.Env.PySet_Add(m, i, uE)
	a = m.M
	if uF < ev {
		aN = az
		aO = ev
		aP = i
		goto m
	}
	uG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	uH = m.G48
	if uG != uH {
		goto cV
	}
	kl = *(*int32)(unsafe.Add(a, uint32(i)))
	if kl <= 1073741823 {
		goto cW
	}
	aU = i
D:
	ex = 0
	kp = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[1])))
	uK = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[95])))
	uL = m.Env.PyDict_SetItem(m, uJ, uK, aU)
	a = m.M
	if ex <= uL {
		goto cX
	}
	aa = 26
	ab = 0
	ac = aU
	ad = ex
i:
	pj = 0
	c8 = aa
	c9 = ab
	da = pj
	db = ac
	dc = ad
	dd = pj
	goto C
g:
	pK = F
	pL = 0
	pM = G
	pN = H
	goto ah
be:
	if 1073741823 < ew {
		aU = dC
		goto D
	}
	ko = ew + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ko
	if ko != 0 {
		aU = dC
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aU = dC
	goto D
cV:
	kn = m.Env.PyFrozenSet_New(m, i)
	a = m.M
	if kn != 0 {
		goto cY
	}
	aN = 26
	aO = ev
	aP = i
	goto m
cW:
	km = kl + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = km
	ew = km
	dC = i
	goto be
cY:
	uI = *(*int32)(unsafe.Add(a, uint32(i)))
	ew = uI
	dC = kn
	goto be
bf:
	pB = 0
	p = k
	q = cE
	r = pB
	n = z
	s = pB
	t = l
	goto c
v:
	pA = 0
	aQ = c1
	br = c2
	bs = pA
	bt = c3
	bu = c4
	bv = pA
	bw = c5
	goto r
bg:
	c1 = k
	c2 = 42
	c3 = o
	c4 = l
	c5 = u
	goto v
bh:
	aQ = h
	br = 96
	bs = pw
	bt = px
	bu = py
	bv = 0
	bw = pz
	goto r
E:
	pv = 0
	pw = pv
	px = pv
	py = e8
	pz = e9
	goto bh
s:
	e8 = af
	e9 = cu
	goto E
bi:
	c1 = h
	c2 = eC
	c3 = 0
	c4 = aB
	c5 = pu
	goto v
A:
	pt = 0
	aQ = dM
	br = dN
	bs = dO
	bt = pt
	bu = dP
	bv = pt
	bw = dQ
	goto r
bj:
	aQ = e
	br = 125
	bs = pp
	bt = pq
	bu = pr
	bv = 0
	bw = ps
	goto r
bk:
	po = 0
	pp = po
	pq = po
	pr = pm
	ps = pn
	goto bj
k:
	pm = D
	pn = aD
	goto bk
d:
	pl = 0
	c1 = w
	c2 = x
	c3 = pl
	c4 = y
	c5 = pl
	goto v
p:
	dM = a5
	dN = a6
	dO = a7
	dP = a8
	dQ = 0
	goto A
t:
	pk = 0
	dM = cr
	dN = cs
	dO = ct
	dP = pk
	dQ = pk
	goto A
cX:
	kq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kq {
		goto bl
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kr
	if kr != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bl:
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[76])))
	ce = Fn4011(m, uN)
	a = m.M
	if ce == 0 {
		c = aw
		d = 42
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ce
	z = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if z == 0 {
		aa = 42
		ab = 0
		ac = ce
		ad = ex
		goto i
	}
	ks = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ks {
		goto bm
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kt
	if kt != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bm:
	ku = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ku {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ku + 1
cZ:
	cE = 42
	k = Fn4013(m, z)
	a = m.M
	if k == 0 {
		ey = 0
		p = ey
		q = cE
		r = ey
		n = z
		s = ey
		t = z
		goto c
	}
	kv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kv {
		goto bn
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kw
	if kw != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bn:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		N = k
		O = cE
		P = 0
		Q = z
		goto e
	}
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[96])))
	uQ = m.G11
	uR = m.Env.PyDict_SetItem(m, l, uP, uQ)
	a = m.M
	if uR < 0 {
		goto bf
	}
	u = Fn4014(m, k, l)
	a = m.M
	if u == 0 {
		goto bf
	}
	ez = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[97])))
	uS = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[98])))
	uT = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[99])))
	o = Fn4015(m, u, k, kx, kx, l, uS, uT)
	a = m.M
	if o == 0 {
		p = k
		q = cE
		r = 0
		n = z
		s = u
		t = l
		goto c
	}
	if k == z {
		goto c0
	}
	uU = m.G1
	uV = m.Env.PyDict_SetItemString(m, o, uU+76538, z)
	a = m.M
	if !(0 <= uV) {
		p = k
		q = cE
		r = o
		n = z
		s = u
		t = l
		goto c
	}
c0:
	ky = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ky {
		goto bo
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kz
	if kz != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bo:
	j = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if j == 0 {
		goto bg
	}
	aA = 42
	kA = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[100])))
	uX = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[101])))
	uY = m.Env.PyDict_SetItem(m, j, uW, uX)
	a = m.M
	if !(0 <= uY) {
		p = k
		q = aA
		r = o
		n = j
		s = u
		t = l
		goto c
	}
	kB = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[102])))
	u0 = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[103])))
	u1 = m.Env.PyDict_SetItem(m, j, uZ, u0)
	a = m.M
	if !(0 <= u1) {
		p = k
		q = aA
		r = o
		n = j
		s = u
		t = l
		goto c
	}
	kC = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[104])))
	u3 = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[105])))
	u4 = m.Env.PyDict_SetItem(m, j, u2, u3)
	a = m.M
	if !(0 <= u4) {
		p = k
		q = aA
		r = o
		n = j
		s = u
		t = l
		goto c
	}
	kD = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[106])))
	u6 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[107])))
	u7 = m.Env.PyDict_SetItem(m, j, u5, u6)
	a = m.M
	if !(0 <= u7) {
		p = k
		q = aA
		r = o
		n = j
		s = u
		t = l
		goto c
	}
	kE = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[108])))
	u9 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[109])))
	va = m.Env.PyDict_SetItem(m, j, u8, u9)
	a = m.M
	if !(0 <= va) {
		p = k
		q = aA
		r = o
		n = j
		s = u
		t = l
		goto c
	}
	kF = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[110])))
	vc = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[111])))
	vd = m.Env.PyDict_SetItem(m, j, vb, vc)
	a = m.M
	if !(0 <= vd) {
		p = k
		q = aA
		r = o
		n = j
		s = u
		t = l
		goto c
	}
	kG = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[112])))
	vf = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[113])))
	vg = m.Env.PyDict_SetItem(m, j, ve, vf)
	a = m.M
	if !(0 <= vg) {
		p = k
		q = aA
		r = o
		n = j
		s = u
		t = l
		goto c
	}
	kH = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[114])))
	vi = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[115])))
	vj = m.Env.PyDict_SetItem(m, j, vh, vi)
	a = m.M
	if !(0 <= vj) {
		p = k
		q = aA
		r = o
		n = j
		s = u
		t = l
		goto c
	}
	kI = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[116])))
	vl = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[117])))
	vm = m.Env.PyDict_SetItem(m, j, vk, vl)
	a = m.M
	if !(0 <= vm) {
		p = k
		q = aA
		r = o
		n = j
		s = u
		t = l
		goto c
	}
	vn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	vo = m.G9
	vp = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[118])))
	if vn != vo {
		goto c1
	}
	vq = m.Env.PyDict_SetItem(m, o, kJ, j)
	a = m.M
	kK = vq
c2:
	if 0 <= kK {
		goto c3
	}
	p = k
	q = aA
	r = o
	n = j
	s = u
	t = l
	goto c
c1:
	vr = m.Env.PyObject_SetItem(m, o, kJ, j)
	a = m.M
	kK = vr
	goto c2
c3:
	kL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kL {
		goto bp
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kM
	if kM != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bp:
	vs = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[97])))
	bi = Fn4016(m, u, vt, k, o, l)
	a = m.M
	if bi == 0 {
		goto bg
	}
	vu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	kN = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[1])))
	vw = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[97])))
	vx = m.Env.PyDict_SetItem(m, vv, vw, bi)
	a = m.M
	if !(0 <= vx) {
		p = k
		q = 42
		r = o
		n = bi
		s = u
		t = l
		goto c
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kO {
		goto bq
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kP
	if kP != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bq:
	kQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kQ {
		goto br
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kR
	if kR != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
br:
	kS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kS {
		goto bs
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kT
	if kT != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bs:
	kU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kU {
		goto bt
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kV
	if kV != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bt:
	kW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kW {
		goto bu
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kX
	if kX != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bu:
	A = 1
	eA = 0
	dD = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[4])))
	kY = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[119])))
	vz = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[98])))
	vA = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[120])))
	h = Fn4015(m, eA, vy, kY, kY, eA, vz, vA)
	a = m.M
	if h == 0 {
		c = A
		d = 96
		goto a
	}
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		e8 = eA
		e9 = 0
		goto E
	}
	kZ = 0
	k0 = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[121])))
	vC = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[122])))
	vD = m.Env.PyDict_SetItem(m, af, vB, vC)
	a = m.M
	if vD < kZ {
		cu = kZ
		goto s
	}
	k1 = 0
	k2 = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[123])))
	vF = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[124])))
	vG = m.Env.PyDict_SetItem(m, af, vE, vF)
	a = m.M
	if vG < k1 {
		cu = k1
		goto s
	}
	k3 = 0
	k4 = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[125])))
	vI = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[126])))
	vJ = m.Env.PyDict_SetItem(m, af, vH, vI)
	a = m.M
	if vJ < k3 {
		cu = k3
		goto s
	}
	k5 = 0
	k6 = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[127])))
	vL = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[128])))
	vM = m.Env.PyDict_SetItem(m, af, vK, vL)
	a = m.M
	if vM < k5 {
		cu = k5
		goto s
	}
	k7 = 0
	k8 = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[129])))
	vO = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[130])))
	vP = m.Env.PyDict_SetItem(m, af, vN, vO)
	a = m.M
	if vP < k7 {
		cu = k7
		goto s
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	vR = m.G9
	vS = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[118])))
	if vQ != vR {
		goto c4
	}
	vT = m.Env.PyDict_SetItem(m, h, k9, af)
	a = m.M
	la = vT
c5:
	lb = 0
	if la < lb {
		cu = lb
		goto s
	}
	lc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < lc {
		goto bv
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ld
	if ld != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bv:
	vV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	vW = m.G9
	vX = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[121])))
	if vV != vW {
		goto c6
	}
	vY = m.G5
	vZ = m.Env.PyDict_SetItem(m, h, le, vY)
	a = m.M
	lf = vZ
c7:
	lg = 0
	if lg <= lf {
		goto c8
	}
	w = h
	x = 104
	y = lg
	goto d
c4:
	vU = m.Env.PyObject_SetItem(m, h, k9, af)
	a = m.M
	la = vU
	goto c5
c6:
	v0 = m.G5
	v1 = m.Env.PyObject_SetItem(m, h, le, v0)
	a = m.M
	lf = v1
	goto c7
c8:
	v2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v3 = m.G9
	v4 = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[123])))
	if v2 != v3 {
		goto c9
	}
	v5 = m.G5
	v6 = m.Env.PyDict_SetItem(m, h, lh, v5)
	a = m.M
	li = v6
da:
	lj = 0
	if lj <= li {
		goto db
	}
	w = h
	x = 107
	y = lj
	goto d
c9:
	v7 = m.G5
	v8 = m.Env.PyObject_SetItem(m, h, lh, v7)
	a = m.M
	li = v8
	goto da
db:
	v9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wa = m.G9
	wb = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[125])))
	if v9 != wa {
		goto dc
	}
	wc = m.G5
	wd = m.Env.PyDict_SetItem(m, h, lk, wc)
	a = m.M
	ll = wd
dd:
	lm = 0
	if lm <= ll {
		goto de
	}
	w = h
	x = 111
	y = lm
	goto d
dc:
	we = m.G5
	wf = m.Env.PyObject_SetItem(m, h, lk, we)
	a = m.M
	ll = wf
	goto dd
de:
	wg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wh = m.G9
	wi = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[127])))
	if wg != wh {
		goto df
	}
	wj = m.G5
	wk = m.Env.PyDict_SetItem(m, h, ln, wj)
	a = m.M
	lo = wk
dg:
	lp = 0
	if lp <= lo {
		goto dh
	}
	w = h
	x = 114
	y = lp
	goto d
df:
	wl = m.G5
	wm = m.Env.PyObject_SetItem(m, h, ln, wl)
	a = m.M
	lo = wm
	goto dg
dh:
	wn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wo = m.G9
	wp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[129])))
	if wn != wo {
		goto di
	}
	wq = m.G5
	wr = m.Env.PyDict_SetItem(m, h, lq, wq)
	a = m.M
	lr = wr
dj:
	ls = 0
	if ls <= lr {
		goto dk
	}
	w = h
	x = 118
	y = ls
	goto d
di:
	ws = m.G5
	wt = m.Env.PyObject_SetItem(m, h, lq, ws)
	a = m.M
	lr = wt
	goto dj
dk:
	lt = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[4])))
	wv = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[119])))
	eB = 0
	ww = m.G8
	aB = Fn4016(m, ww, wv, wu, h, eB)
	a = m.M
	if aB == 0 {
		e8 = 0
		e9 = eB
		goto E
	}
	wx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	eC = 95
	wy = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[40])))
	cf = Fn4011(m, wz)
	a = m.M
	if cf == 0 {
		pu = eB
		goto bi
	}
	wA = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wA
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dE
	wB = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[131])))
	if bj == dE {
		dM = h
		dN = eC
		dO = cf
		dP = aB
		dQ = dE
		goto A
	}
	lu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lu {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = lu + 1
dl:
	cF = m.Env.PyObject_Vectorcall(m, cf, b+52, int32(-2147483648), bj)
	a = m.M
	lv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lv {
		goto bw
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lw
	if lw != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bw:
	lx = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < lx {
		goto bx
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ly
	if ly != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bx:
	if cF == 0 {
		dM = h
		dN = eC
		dO = 0
		dP = aB
		dQ = dE
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eD
	cg = Fn4012(m, cF, b+52, -2147483647, eD)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < lz {
		goto by
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = lA
	if lA != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
by:
	if cg == 0 {
		pu = eD
		goto bi
	}
	lB = 0
	lC = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[1])))
	wD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[119])))
	wE = m.Env.PyDict_SetItem(m, wC, wD, cg)
	a = m.M
	if !(lB <= wE) {
		pw = lB
		px = 0
		py = aB
		pz = cg
		goto bh
	}
	lD = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < lD {
		goto bz
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = lE
	if lE != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bz:
	lF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lF {
		goto bA
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lG
	if lG != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bA:
	lH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lH {
		goto bB
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lI
	if lI != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bB:
	dF = 0
	eE = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[4])))
	lJ = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[132])))
	wG = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[98])))
	e = Fn4015(m, dF, wF, lJ, lJ, dF, wG, dF)
	a = m.M
	if e == 0 {
		c = A
		d = 125
		goto a
	}
	D = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if D == 0 {
		pm = dF
		pn = 0
		goto bk
	}
	lK = 0
	lL = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[133])))
	wI = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[134])))
	wJ = m.Env.PyDict_SetItem(m, D, wH, wI)
	a = m.M
	if wJ < lK {
		aD = lK
		goto k
	}
	lM = 0
	lN = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[135])))
	wL = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[136])))
	wM = m.Env.PyDict_SetItem(m, D, wK, wL)
	a = m.M
	if wM < lM {
		aD = lM
		goto k
	}
	lO = 0
	lP = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[137])))
	wO = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[138])))
	wP = m.Env.PyDict_SetItem(m, D, wN, wO)
	a = m.M
	if wP < lO {
		aD = lO
		goto k
	}
	lQ = 0
	lR = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[139])))
	wR = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[140])))
	wS = m.Env.PyDict_SetItem(m, D, wQ, wR)
	a = m.M
	if wS < lQ {
		aD = lQ
		goto k
	}
	lS = 0
	lT = m.G1
	wT = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[141])))
	wU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[142])))
	wV = m.Env.PyDict_SetItem(m, D, wT, wU)
	a = m.M
	if wV < lS {
		aD = lS
		goto k
	}
	lU = 0
	lV = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[143])))
	wX = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[144])))
	wY = m.Env.PyDict_SetItem(m, D, wW, wX)
	a = m.M
	if wY < lU {
		aD = lU
		goto k
	}
	lW = 0
	lX = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[145])))
	w0 = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[146])))
	w1 = m.Env.PyDict_SetItem(m, D, wZ, w0)
	a = m.M
	if w1 < lW {
		aD = lW
		goto k
	}
	lY = 0
	lZ = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[147])))
	w3 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[136])))
	w4 = m.Env.PyDict_SetItem(m, D, w2, w3)
	a = m.M
	if w4 < lY {
		aD = lY
		goto k
	}
	l1 = 0
	l2 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[148])))
	w6 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[149])))
	w7 = m.Env.PyDict_SetItem(m, D, w5, w6)
	a = m.M
	if w7 < l1 {
		aD = l1
		goto k
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w9 = m.G9
	xa = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[118])))
	if w8 != w9 {
		goto dm
	}
	xb = m.Env.PyDict_SetItem(m, e, l3, D)
	a = m.M
	l4 = xb
dn:
	l5 = 0
	if l4 < l5 {
		aD = l5
		goto k
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < l6 {
		goto bC
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = l7
	if l7 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bC:
	xd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	xe = m.G9
	xf = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[137])))
	if xd != xe {
		goto do
	}
	xg = m.G5
	xh = m.Env.PyDict_SetItem(m, e, l8, xg)
	a = m.M
	l9 = xh
dp:
	ma = 0
	if ma <= l9 {
		goto dq
	}
	w = e
	x = 128
	y = ma
	goto d
dm:
	xc = m.Env.PyObject_SetItem(m, e, l3, D)
	a = m.M
	l4 = xc
	goto dn
do:
	xi = m.G5
	xj = m.Env.PyObject_SetItem(m, e, l8, xi)
	a = m.M
	l9 = xj
	goto dp
dq:
	xk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	xl = m.G9
	xm = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[139])))
	if xk != xl {
		goto dr
	}
	xn = m.G5
	xo = m.Env.PyDict_SetItem(m, e, mb, xn)
	a = m.M
	mc = xo
ds:
	md = 0
	if md <= mc {
		goto dt
	}
	w = e
	x = 129
	y = md
	goto d
dr:
	xp = m.G5
	xq = m.Env.PyObject_SetItem(m, e, mb, xp)
	a = m.M
	mc = xq
	goto ds
dt:
	xr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	xs = m.G9
	xt = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[141])))
	if xr != xs {
		goto du
	}
	xu = m.G5
	xv = m.Env.PyDict_SetItem(m, e, me, xu)
	a = m.M
	mf = xv
dv:
	mg = 0
	if mg <= mf {
		goto dw
	}
	w = e
	x = 130
	y = mg
	goto d
du:
	xw = m.G5
	xx = m.Env.PyObject_SetItem(m, e, me, xw)
	a = m.M
	mf = xx
	goto dv
dw:
	xy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	xz = m.G9
	xA = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[143])))
	if xy != xz {
		goto dx
	}
	xB = m.G5
	xC = m.Env.PyDict_SetItem(m, e, mh, xB)
	a = m.M
	mi = xC
dy:
	eF = 0
	if eF <= mi {
		goto dz
	}
	w = e
	x = 131
	y = eF
	goto d
dx:
	xD = m.G5
	xE = m.Env.PyObject_SetItem(m, e, mh, xD)
	a = m.M
	mi = xE
	goto dy
dz:
	xF = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[41])))
	bk = Fn4011(m, xG)
	a = m.M
	if bk == 0 {
		w = e
		x = 132
		y = eF
		goto d
	}
	xH = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[119])))
	ch = Fn4011(m, xI)
	a = m.M
	if ch == 0 {
		N = e
		O = 132
		P = 0
		Q = bk
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	mj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mj
	xJ = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[150])))
	if bl == mj {
		ms = ch
		mt = bk
		goto dA
	}
	mk = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mk {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = mk + 1
dB:
	bm = m.Env.PyObject_Vectorcall(m, bk, b+52, int32(-2147483648), bl)
	a = m.M
	ml = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ml {
		goto bD
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = mm
	if mm != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bD:
	mn = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mn {
		goto bE
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = mo
	if mo != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bE:
	mp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mp {
		goto bF
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = mq
	if mq != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bF:
	if bm != 0 {
		goto dC
	}
	mr = 0
	ms = mr
	mt = mr
dA:
	fa = e
	fb = 132
	fc = ms
	fd = mt
	goto a4
dC:
	xK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	xL = m.G9
	xM = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[145])))
	if xK != xL {
		goto dD
	}
	xN = m.Env.PyDict_SetItem(m, e, mu, bm)
	a = m.M
	mv = xN
dE:
	mw = 0
	if mw <= mv {
		goto dF
	}
	c1 = e
	c2 = 132
	c3 = 0
	c4 = bm
	c5 = mw
	goto v
dD:
	xO = m.Env.PyObject_SetItem(m, e, mu, bm)
	a = m.M
	mv = xO
	goto dE
dF:
	mx = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < mx {
		goto bG
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = my
	if my != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bG:
	xP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	xQ = m.G9
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[151])))
	mB = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[147])))
	if xP != xQ {
		goto dG
	}
	xR = m.Env.PyDict_SetItem(m, e, mB, mA)
	a = m.M
	mC = xR
dH:
	eG = 0
	if eG <= mC {
		goto dI
	}
	w = e
	x = 133
	y = eG
	goto d
dG:
	xS = m.Env.PyObject_SetItem(m, e, mB, mA)
	a = m.M
	mC = xS
	goto dH
dI:
	dG = 134
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[41])))
	ci = Fn4011(m, xU)
	a = m.M
	if ci == 0 {
		w = e
		x = dG
		y = eG
		goto d
	}
	xV = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xV
	xW = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xW
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dH
	xX = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[152])))
	if bn == dH {
		a5 = e
		a6 = dG
		a7 = ci
		a8 = dH
		goto p
	}
	mD = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < mD {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = mD + 1
dJ:
	bo = m.Env.PyObject_Vectorcall(m, ci, b+52, int32(-2147483648), bn)
	a = m.M
	mE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < mE {
		goto bH
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = mF
	if mF != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bH:
	mG = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < mG {
		goto bI
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = mH
	if mH != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bI:
	if bo == 0 {
		a5 = e
		a6 = dG
		a7 = 0
		a8 = dH
		goto p
	}
	xY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	xZ = m.G9
	x0 = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[148])))
	if xY != xZ {
		goto dK
	}
	x1 = m.Env.PyDict_SetItem(m, e, mI, bo)
	a = m.M
	mJ = x1
dL:
	mK = 0
	if mK <= mJ {
		goto dM
	}
	c1 = e
	c2 = dG
	c3 = 0
	c4 = bo
	c5 = mK
	goto v
dK:
	x2 = m.Env.PyObject_SetItem(m, e, mI, bo)
	a = m.M
	mJ = x2
	goto dL
dM:
	mL = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mL {
		goto bJ
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = mM
	if mM != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bJ:
	mN = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[4])))
	x4 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[132])))
	eH = 0
	x5 = m.G8
	aC = Fn4016(m, x5, x4, x3, e, eH)
	a = m.M
	if aC == 0 {
		eI = 0
		pp = eH
		pq = eI
		pr = eI
		ps = eI
		goto bj
	}
	x6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	eJ = 124
	x7 = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[40])))
	cj = Fn4011(m, x8)
	a = m.M
	if cj == 0 {
		a5 = e
		a6 = eJ
		a7 = eH
		a8 = aC
		goto p
	}
	x9 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x9
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eK
	ya = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[131])))
	if bp == eK {
		mT = cj
		goto dN
	}
	mO = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mO {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = mO + 1
dO:
	cG = m.Env.PyObject_Vectorcall(m, cj, b+52, int32(-2147483648), bp)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mP {
		goto bK
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = mQ
	if mQ != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bK:
	mR = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < mR {
		goto bL
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = mS
	if mS != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bL:
	if cG != 0 {
		goto dP
	}
	mT = 0
dN:
	mU = 0
	aQ = e
	br = eJ
	bs = mU
	bt = mU
	bu = aC
	bv = mT
	bw = eK
	goto r
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eL
	ck = Fn4012(m, cG, b+52, -2147483647, eL)
	a = m.M
	mV = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < mV {
		goto bM
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = mW
	if mW != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bM:
	if ck == 0 {
		a5 = e
		a6 = eJ
		a7 = eL
		a8 = aC
		goto p
	}
	mX = 0
	mY = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[1])))
	yc = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[132])))
	yd = m.Env.PyDict_SetItem(m, yb, yc, ck)
	a = m.M
	if !(mX <= yd) {
		mZ = 0
		aQ = e
		br = 125
		bs = ck
		bt = mZ
		bu = aC
		bv = mX
		bw = mZ
		goto r
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < m0 {
		goto bN
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = m1
	if m1 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bN:
	m2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < m2 {
		goto bO
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = m3
	if m3 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bO:
	m4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < m4 {
		goto bP
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = m5
	if m5 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bP:
	ye = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[58])))
	aV = Fn4011(m, yf)
	a = m.M
	if aV == 0 {
		c = A
		d = 137
		goto a
	}
	yg = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[153])))
	yh = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	m7 = *(*int32)(unsafe.Add(a, uint32(yh)+72))
	if m7 == 0 {
		goto dQ
	}
	yi = m.T0[m7].(func(*base.Module, int32, int32) int32)(m, aV, m6)
	a = m.M
	cl = yi
dR:
	if cl != 0 {
		goto dS
	}
	dR = 137
	dS = aV
	dT = 0
	goto ac
dQ:
	yj = m.Env.PyObject_GetAttr(m, aV, m6)
	a = m.M
	cl = yj
	goto dR
dS:
	m8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < m8 {
		goto bQ
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = m9
	if m9 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bQ:
	na = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = na
	yk = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yl
	cm = Fn4012(m, cl, b+52, -2147483647, na)
	a = m.M
	nb = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < nb {
		goto bR
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = nc
	if nc != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bR:
	if cm == 0 {
		c = A
		d = 137
		goto a
	}
	nd = 0
	ne = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[1])))
	yn = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[155])))
	yo = m.Env.PyDict_SetItem(m, ym, yn, cm)
	a = m.M
	if !(nd <= yo) {
		w = cm
		x = 137
		y = nd
		goto d
	}
	nf = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < nf {
		goto bS
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ng
	if ng != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bS:
	nh = 138
	yp = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[38])))
	cH = Fn4011(m, yq)
	a = m.M
	if cH == 0 {
		c = A
		d = nh
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	cn = Fn4012(m, cH, b+52, -2147483648, 0)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ni {
		goto bT
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = nj
	if nj != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bT:
	if cn == 0 {
		c = A
		d = nh
		goto a
	}
	nk = 0
	nl = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[1])))
	ys = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[156])))
	yt = m.Env.PyDict_SetItem(m, yr, ys, cn)
	a = m.M
	if !(nk <= yt) {
		w = cn
		x = 138
		y = nk
		goto d
	}
	nm = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < nm {
		goto bU
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = nn
	if nn != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bU:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		c = A
		d = 141
		goto a
	}
	no = 0
	eM = 141
	np = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[56])))
	yv = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[157])))
	yw = m.Env.PyDict_SetItem(m, ag, yu, yv)
	a = m.M
	if yw < no {
		w = ag
		x = eM
		y = no
		goto d
	}
	eN = 0
	nq = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[158])))
	yy = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[159])))
	yz = m.Env.PyDict_SetItem(m, ag, yx, yy)
	a = m.M
	if yz < eN {
		cr = ag
		cs = eM
		ct = eN
		goto t
	}
	cI = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[160])))
	yB = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[98])))
	yC = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[1])))
	yD = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[161])))
	aF = Fn4017(m, cI+693920, yA, yB, yC, yD)
	a = m.M
	if aF == 0 {
		cr = ag
		cs = eM
		ct = eN
		goto t
	}
	yE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	yF = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(aF)+64)) = eO
	nr = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < nr {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = nr + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = ag
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cJ {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cJ + 1
	if cJ == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cJ
	if cJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
F:
	ns = 0
	nt = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[1])))
	yH = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[160])))
	yI = m.Env.PyDict_SetItem(m, yG, yH, aF)
	a = m.M
	if !(ns <= yI) {
		aa = 141
		ab = 0
		ac = aF
		ad = ns
		goto i
	}
	nu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < nu {
		goto bV
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = nv
	if nv != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bV:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		c = A
		d = 146
		goto a
	}
	nw = 0
	eP = 146
	nx = m.G1
	yJ = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[56])))
	yK = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[157])))
	yL = m.Env.PyDict_SetItem(m, ah, yJ, yK)
	a = m.M
	if yL < nw {
		a2 = eP
		a3 = ah
		a4 = nw
		goto q
	}
	eQ = 0
	ny = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[158])))
	yN = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[146])))
	yO = m.Env.PyDict_SetItem(m, ah, yM, yN)
	a = m.M
	if yO < eQ {
		a2 = eP
		a3 = ah
		a4 = eQ
		goto q
	}
	cK = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[163])))
	yQ = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[98])))
	yR = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[1])))
	yS = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[164])))
	aG = Fn4017(m, cK+693936, yP, yQ, yR, yS)
	a = m.M
	if aG == 0 {
		a2 = eP
		a3 = ah
		a4 = eQ
		goto q
	}
	yT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	yU = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(aG)+64)) = eR
	nz = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < nz {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = nz + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(aG)+76)) = ah
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cL {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cL + 1
	if cL == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cL
	if cL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	nA = 0
	nB = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[1])))
	yW = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[163])))
	yX = m.Env.PyDict_SetItem(m, yV, yW, aG)
	a = m.M
	if nA <= yX {
		goto dV
	}
	w = aG
	x = 146
	y = nA
	goto d
q:
	aa = a2
	ab = 0
	ac = a3
	ad = a4
	goto i
dV:
	nC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < nC {
		goto bW
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = nD
	if nD != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bW:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		c = A
		d = 158
		goto a
	}
	nE = 0
	eS = 158
	nF = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[165])))
	yZ = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[166])))
	y0 = m.Env.PyDict_SetItem(m, ai, yY, yZ)
	a = m.M
	if y0 < nE {
		w = ai
		x = eS
		y = nE
		goto d
	}
	eT = 0
	nG = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[158])))
	y2 = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[167])))
	y3 = m.Env.PyDict_SetItem(m, ai, y1, y2)
	a = m.M
	if y3 < eT {
		cr = ai
		cs = eS
		ct = eT
		goto t
	}
	cM = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[168])))
	y5 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[98])))
	y6 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[1])))
	y7 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[169])))
	aW = Fn4017(m, cM+693952, y4, y5, y6, y7)
	a = m.M
	if aW == 0 {
		cr = ai
		cs = eS
		ct = eT
		goto t
	}
	y8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = ai
	cN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cN {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN + 1
	if cN == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
H:
	nH = 0
	nI = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[1])))
	za = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[168])))
	zb = m.Env.PyDict_SetItem(m, y9, za, aW)
	a = m.M
	if !(nH <= zb) {
		aa = 158
		ab = 0
		ac = aW
		ad = nH
		goto i
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nJ {
		goto bX
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nK
	if nK != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bX:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		c = A
		d = 184
		goto a
	}
	nL = 0
	eU = 184
	nM = m.G1
	zc = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[165])))
	zd = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[170])))
	ze = m.Env.PyDict_SetItem(m, aj, zc, zd)
	a = m.M
	if ze < nL {
		a2 = eU
		a3 = aj
		a4 = nL
		goto q
	}
	eV = 0
	nN = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[158])))
	zg = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[136])))
	zh = m.Env.PyDict_SetItem(m, aj, zf, zg)
	a = m.M
	if zh < eV {
		a2 = eU
		a3 = aj
		a4 = eV
		goto q
	}
	cO = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[171])))
	zj = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[98])))
	zk = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[1])))
	zl = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[172])))
	aX = Fn4017(m, cO+693968, zi, zj, zk, zl)
	a = m.M
	if aX == 0 {
		a2 = eU
		a3 = aj
		a4 = eV
		goto q
	}
	zm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+76)) = aj
	cP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cP {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cP + 1
	if cP == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cP
	if cP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
I:
	nO = 0
	nP = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[1])))
	zo = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[171])))
	zp = m.Env.PyDict_SetItem(m, zn, zo, aX)
	a = m.M
	if !(nO <= zp) {
		w = aX
		x = 184
		y = nO
		goto d
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nQ {
		goto bY
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nR
	if nR != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bY:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		c = A
		d = 193
		goto a
	}
	nS = 0
	eW = 193
	nT = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[165])))
	zr = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[170])))
	zs = m.Env.PyDict_SetItem(m, ak, zq, zr)
	a = m.M
	if zs < nS {
		w = ak
		x = eW
		y = nS
		goto d
	}
	eX = 0
	nU = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[158])))
	zu = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[173])))
	zv = m.Env.PyDict_SetItem(m, ak, zt, zu)
	a = m.M
	if zv < eX {
		cr = ak
		cs = eW
		ct = eX
		goto t
	}
	cQ = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[174])))
	zx = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[98])))
	zy = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[1])))
	zz = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[175])))
	aY = Fn4017(m, cQ+693984, zw, zx, zy, zz)
	a = m.M
	if aY == 0 {
		cr = ak
		cs = eW
		ct = eX
		goto t
	}
	zA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = ak
	cR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cR {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cR + 1
	if cR == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cR
	if cR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
J:
	nV = 0
	nW = m.G1
	zB = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[1])))
	zC = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[174])))
	zD = m.Env.PyDict_SetItem(m, zB, zC, aY)
	a = m.M
	if !(nV <= zD) {
		aa = 193
		ab = 0
		ac = aY
		ad = nV
		goto i
	}
	nX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < nX {
		goto bZ
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = nY
	if nY != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bZ:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		c = A
		d = 197
		goto a
	}
	eY = 0
	nZ = 197
	zE = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[176])))
	zG = m.G5
	zH = m.Env.PyDict_SetItem(m, S, zF, zG)
	a = m.M
	if zH < eY {
		a2 = nZ
		a3 = S
		a4 = eY
		goto q
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		a2 = nZ
		a3 = S
		a4 = eY
		goto q
	}
	n0 = 0
	dI = 197
	n1 = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[177])))
	zJ = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[136])))
	zK = m.Env.PyDict_SetItem(m, T, zI, zJ)
	a = m.M
	if zK < n0 {
		a5 = T
		a6 = dI
		a7 = n0
		a8 = S
		goto p
	}
	n2 = 0
	n3 = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[176])))
	zM = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[178])))
	zN = m.Env.PyDict_SetItem(m, T, zL, zM)
	a = m.M
	if zN < n2 {
		a5 = T
		a6 = dI
		a7 = n2
		a8 = S
		goto p
	}
	eZ = 0
	n4 = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[158])))
	zP = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[179])))
	zQ = m.Env.PyDict_SetItem(m, T, zO, zP)
	a = m.M
	if zQ < eZ {
		a5 = T
		a6 = dI
		a7 = eZ
		a8 = S
		goto p
	}
	cS = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[180])))
	zS = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[98])))
	zT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[1])))
	zU = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[181])))
	aH = Fn4017(m, cS+694000, zR, zS, zT, zU)
	a = m.M
	if aH == 0 {
		a5 = T
		a6 = dI
		a7 = eZ
		a8 = S
		goto p
	}
	zV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+68)) = S
	n5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < n5 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = n5 + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(aH)+76)) = T
	n6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < n6 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = n6 + 1
dX:
	n7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < n7 {
		goto b0
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = n8
	if n8 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
b0:
	n9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < n9 {
		goto b1
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = oa
	if oa != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
b1:
	ob = 0
	oc = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[1])))
	zX = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[180])))
	zY = m.Env.PyDict_SetItem(m, zW, zX, aH)
	a = m.M
	if !(ob <= zY) {
		aN = 197
		aO = ob
		aP = aH
		goto m
	}
	od = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < od {
		goto b2
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = oe
	if oe != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
b2:
	zZ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[37])))
	al = Fn4011(m, z0)
	a = m.M
	if al == 0 {
		c = A
		d = 208
		goto a
	}
	co = 208
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		of = 0
		aa = co
		ab = of
		ac = al
		ad = of
		goto i
	}
	og = 0
	oh = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[182])))
	z2 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[132])))
	z3 = m.Env.PyDict_SetItem(m, R, z1, z2)
	a = m.M
	if z3 < og {
		aa = co
		ab = R
		ac = al
		ad = og
		goto i
	}
	oi = 0
	oj = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[177])))
	z5 = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[136])))
	z6 = m.Env.PyDict_SetItem(m, R, z4, z5)
	a = m.M
	if z6 < oi {
		aa = co
		ab = R
		ac = al
		ad = oi
		goto i
	}
	ok = 0
	ol = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[176])))
	z8 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[178])))
	z9 = m.Env.PyDict_SetItem(m, R, z7, z8)
	a = m.M
	if z9 < ok {
		aa = co
		ab = R
		ac = al
		ad = ok
		goto i
	}
	e0 = 0
	om = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[158])))
	Ab = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[183])))
	Ac = m.Env.PyDict_SetItem(m, R, Aa, Ab)
	a = m.M
	if Ac < e0 {
		aa = co
		ab = R
		ac = al
		ad = e0
		goto i
	}
	cT = m.G1
	Ad = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[184])))
	Ae = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[98])))
	Af = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[1])))
	Ag = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[185])))
	bq = Fn4017(m, cT+694016, Ad, Ae, Af, Ag)
	a = m.M
	if bq == 0 {
		aa = co
		ab = R
		ac = al
		ad = e0
		goto i
	}
	Ah = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+76)) = R
	cU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cU {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cU + 1
	if cU == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cU
	if cU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	on = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = on
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	cp = Fn4012(m, al, b+52, -2147483647, on)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < oo {
		goto b3
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = op
	if op != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
b3:
	oq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oq {
		goto b4
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = or
	if or != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
b4:
	if cp == 0 {
		c = A
		d = 208
		goto a
	}
	os = 0
	ot = m.G1
	Ai = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[1])))
	Aj = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[184])))
	Ak = m.Env.PyDict_SetItem(m, Ai, Aj, cp)
	a = m.M
	if !(os <= Ak) {
		aN = 208
		aO = os
		aP = cp
		goto m
	}
	ou = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ou {
		goto b5
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ov
	if ov != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
b5:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		c = A
		d = 247
		goto a
	}
	ow = 0
	dJ = 247
	ox = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[176])))
	Am = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[186])))
	An = m.Env.PyDict_SetItem(m, Z, Al, Am)
	a = m.M
	if An < ow {
		F = dJ
		G = Z
		H = ow
		goto g
	}
	oy = 0
	oz = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[187])))
	Ap = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[188])))
	Aq = m.Env.PyDict_SetItem(m, Z, Ao, Ap)
	a = m.M
	if Aq < oy {
		F = dJ
		G = Z
		H = oy
		goto g
	}
	e1 = 0
	oA = m.G1
	Ar = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[158])))
	As = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[50])))
	At = m.Env.PyDict_SetItem(m, Z, Ar, As)
	a = m.M
	if At < e1 {
		F = dJ
		G = Z
		H = e1
		goto g
	}
	cV = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[189])))
	Av = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[98])))
	Aw = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[1])))
	Ax = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[190])))
	aZ = Fn4017(m, cV+694032, Au, Av, Aw, Ax)
	a = m.M
	if aZ == 0 {
		F = dJ
		G = Z
		H = e1
		goto g
	}
	Ay = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+76)) = Z
	cW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cW {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cW + 1
	if cW == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cW
	if cW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
L:
	oB = 0
	oC = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[1])))
	AA = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[189])))
	AB = m.Env.PyDict_SetItem(m, Az, AA, aZ)
	a = m.M
	if !(oB <= AB) {
		aa = 247
		ab = 0
		ac = aZ
		ad = oB
		goto i
	}
	oD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < oD {
		goto b6
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = oE
	if oE != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
b6:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		c = A
		d = 254
		goto a
	}
	oF = 0
	AC = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[191])))
	AE = m.G11
	AF = m.Env.PyDict_SetItem(m, U, AD, AE)
	a = m.M
	if AF < oF {
		goto b7
	}
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		goto b7
	}
	oG = 0
	cX = 254
	oH = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[192])))
	AH = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[193])))
	AI = m.Env.PyDict_SetItem(m, E, AG, AH)
	a = m.M
	if AI < oG {
		aJ = cX
		aK = E
		aL = oG
		aM = U
		goto n
	}
	oI = 0
	oJ = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[194])))
	AK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[142])))
	AL = m.Env.PyDict_SetItem(m, E, AJ, AK)
	a = m.M
	if AL < oI {
		aJ = cX
		aK = E
		aL = oI
		aM = U
		goto n
	}
	oK = 0
	oL = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[191])))
	AN = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[173])))
	AO = m.Env.PyDict_SetItem(m, E, AM, AN)
	a = m.M
	if AO < oK {
		aJ = cX
		aK = E
		aL = oK
		aM = U
		goto n
	}
	e2 = 0
	oM = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[158])))
	AQ = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[167])))
	AR = m.Env.PyDict_SetItem(m, E, AP, AQ)
	a = m.M
	if AR < e2 {
		aJ = cX
		aK = E
		aL = e2
		aM = U
		goto n
	}
	cY = m.G1
	AS = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[195])))
	AT = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[98])))
	AU = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[1])))
	AV = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[196])))
	aI = Fn4017(m, cY+694048, AS, AT, AU, AV)
	a = m.M
	if aI == 0 {
		aJ = cX
		aK = E
		aL = e2
		aM = U
		goto n
	}
	AW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+68)) = U
	oN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < oN {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = oN + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(aI)+76)) = E
	oO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < oO {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = oO + 1
dZ:
	oP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < oP {
		goto b8
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = oQ
	if oQ != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
b8:
	oR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < oR {
		goto b9
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = oS
	if oS != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
b9:
	oT = 0
	oU = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[1])))
	AY = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[195])))
	AZ = m.Env.PyDict_SetItem(m, AX, AY, aI)
	a = m.M
	if oT <= AZ {
		goto d0
	}
	an = 254
	ao = 0
	ap = aI
	aq = oT
	goto l
b7:
	e7 = 0
	c8 = 254
	c9 = e7
	da = e7
	db = U
	dc = oF
	dd = e7
	goto C
d0:
	oV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < oV {
		goto ca
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = oW
	if oW != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ca:
	oX = 0
	v = m.Env.PySet_New(m, oX)
	a = m.M
	if v == 0 {
		c = A
		d = 276
		goto a
	}
	dK = 276
	A0 = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[197])))
	A2 = m.Env.PySet_Add(m, v, A1)
	a = m.M
	if !(0 <= A2) {
		an = dK
		ao = 0
		ap = v
		aq = oX
		goto l
	}
	oY = 0
	A3 = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[198])))
	A5 = m.Env.PySet_Add(m, v, A4)
	a = m.M
	if !(oY <= A5) {
		an = dK
		ao = 0
		ap = v
		aq = oY
		goto l
	}
	oZ = 0
	A6 = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[199])))
	A8 = m.Env.PySet_Add(m, v, A7)
	a = m.M
	if !(oZ <= A8) {
		an = dK
		ao = 0
		ap = v
		aq = oZ
		goto l
	}
	e3 = 0
	A9 = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[200])))
	Bb = m.Env.PySet_Add(m, v, Ba)
	a = m.M
	if !(e3 <= Bb) {
		an = dK
		ao = 0
		ap = v
		aq = e3
		goto l
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Bd = m.G48
	if Bc != Bd {
		goto d1
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if o0 <= 1073741823 {
		goto d2
	}
	a0 = v
M:
	o4 = 0
	o5 = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[1])))
	Bg = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[201])))
	Bh = m.Env.PyDict_SetItem(m, Bf, Bg, a0)
	a = m.M
	if o4 <= Bh {
		goto d3
	}
	aN = 274
	aO = o4
	aP = a0
	goto m
cb:
	if 1073741823 < e4 {
		a0 = dL
		goto M
	}
	o3 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = o3
	if o3 != 0 {
		a0 = dL
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	a0 = dL
	goto M
d1:
	o2 = m.Env.PyFrozenSet_New(m, v)
	a = m.M
	if o2 != 0 {
		goto d4
	}
	an = 274
	ao = 0
	ap = v
	aq = e3
	goto l
d2:
	o1 = o0 + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = o1
	e4 = o1
	dL = v
	goto cb
d4:
	Be = *(*int32)(unsafe.Add(a, uint32(v)))
	e4 = Be
	dL = o2
	goto cb
d3:
	o6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < o6 {
		goto cc
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = o7
	if o7 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cc:
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		c = A
		d = 284
		goto a
	}
	o8 = 0
	e5 = 284
	o9 = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[202])))
	Bj = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[50])))
	Bk = m.Env.PyDict_SetItem(m, am, Bi, Bj)
	a = m.M
	if Bk < o8 {
		F = e5
		G = am
		H = o8
		goto g
	}
	e6 = 0
	pa = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[158])))
	Bm = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[173])))
	Bn = m.Env.PyDict_SetItem(m, am, Bl, Bm)
	a = m.M
	if Bn < e6 {
		F = e5
		G = am
		H = e6
		goto g
	}
	cZ = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[203])))
	Bp = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[98])))
	Bq = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[1])))
	Br = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[204])))
	a1 = Fn4017(m, cZ+694064, Bo, Bp, Bq, Br)
	a = m.M
	if a1 == 0 {
		F = e5
		G = am
		H = e6
		goto g
	}
	Bs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+76)) = am
	c0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c0 + 1
	if c0 == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c0
	if c0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
N:
	pb = 0
	pc = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[1])))
	Bu = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[203])))
	Bv = m.Env.PyDict_SetItem(m, Bt, Bu, a1)
	a = m.M
	if !(pb <= Bv) {
		an = 284
		ao = 0
		ap = a1
		aq = pb
		goto l
	}
	pd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < pd {
		goto cd
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = pe
	if pe != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cd:
	cq = m.Env.PyDict_New(m)
	a = m.M
	if cq == 0 {
		goto h
	}
	pf = 0
	pg = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[1])))
	Bx = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[205])))
	By = m.Env.PyDict_SetItem(m, Bw, Bx, cq)
	a = m.M
	if !(pf <= By) {
		an = 1
		ao = 0
		ap = cq
		aq = pf
		goto l
	}
	ph = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ph {
		goto o
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = pi
	if pi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	goto o
ci:
	BG = m.Env.PyErr_Occurred(m)
	a = m.M
	if BG != 0 {
		goto o
	}
	BH = m.G1
	BI = m.G3
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)))
	m.Env.PyErr_SetString(m, BJ, BH+48365)
	a = m.M
	goto o
ck:
	qe = 0
	goto cl
}
func Fn6266(m *base.Module, l0 int32) int32 {
	a := m.M
	var dN, EW, b, EX, kw, EY, EZ, E0, kx, ky, fp, do, kz, kA, kB, kC int32
	var kD, kE, ge, E1, E2, E3, E4, gf, gg, kF, E5, gh, E6, gi, E7, kG int32
	var gj, kH, kI, gk, kJ, kK, gl, ai, dO, kL, kM, gm, E8, E9, dp, fq int32
	var cv, Fa, Fb, kN, kO, Fc, kP, kQ, gn, dP, Fd, Fe, gp, gq, fr, gr int32
	var fs, ft, gs, gt, fu, gu, Ff, Fg, kR, kS, fv, Fh, fw, kT, kU, Fi int32
	var kV, kW, gv, fx, kX, Fj, kY, kZ, gw, k0, k1, k2, k3, k4, gx, Fk int32
	var Fl, Fm, k5, Fn, dQ, fy, gy, Fo, Fp, Fq, Fr, Fs, gz, Ft, k6, dq int32
	var k7, k8, Fu, dR, dS, k9, la, lb, lc, ld, Fv, le, Fw, Fx, Fy, Fz int32
	var lf, dT, lg, lh, li, lj, FA, FB, lk, FC, FD, gA, ll, FE, lm, FF int32
	var FG, FH, ln, gB, FI, FJ, FK, FL, gC, FM, FN, lo, lp, FO, FP, lq int32
	var FQ, lr, FR, ls, FS, FT, lt, lu, FU, lv, FV, lw, FW, lx, FX, ly int32
	var FY, lz, FZ, gD, F0, F1, cw, lA, lB, F2, F3, F4, lC, lD, gE, F5 int32
	var F6, cx, lE, lF, F7, F8, F9, lG, lH, gF, Ga, Gb, cy, lI, lJ, Gc int32
	var Gd, Ge, lK, lL, gG, Gf, Gg, cz, lM, lN, Gh, Gi, Gj, lO, lP, gH int32
	var Gk, Gl, cA, lQ, lR, Gm, Gn, Go, lS, lT, gI, Gp, Gq, cB, lU, lV int32
	var Gr, Gs, Gt, lW, lX, gJ, Gu, Gv, cC, lY, lZ, Gw, Gx, Gy, l1, l2 int32
	var gK, Gz, GA, cD, l3, l4, GB, GC, GD, l5, l6, gL, GE, GF, cE, l7 int32
	var l8, GG, GH, GI, l9, ma, mb, GJ, au, GK, br, gM, GL, mc, gN, md int32
	var me, GM, GN, GO, gO, mf, mg, mh, mi, mj, O, GP, GQ, GR, GS, GT int32
	var GU, GV, GW, GX, GY, GZ, Ha, Hb, Hc, Hd, He, Hf, Hg, dr, mk, ml int32
	var Hh, Hi, Hj, mm, mn, mo, gP, Hk, Hl, Hm, Hn, mp, gQ, Ho, Hp, Hq int32
	var Hr, mq, gR, Hs, Ht, Hu, Hv, mr, gS, Hw, Hx, Hy, Hz, ms, gT, HA int32
	var HB, HC, HD, fz, gU, HE, HF, HG, HH, HI, aC, mt, mu, fA, HJ, HK int32
	var bs, mv, mw, mx, HL, my, HM, mz, HN, HO, aU, mA, mB, HP, mC, HQ int32
	var mD, HR, HS, ds, mE, mF, HT, HU, HV, mG, fB, HW, mH, mI, mJ, mK int32
	var mL, mM, fC, bt, fD, HX, HY, bu, HZ, mN, H0, mO, H1, H2, gV, mP int32
	var mQ, H3, mR, gW, H4, mS, H5, H6, bv, mT, gX, mU, mV, gY, H7, mW int32
	var H8, H9, Ia, Ib, Ic, Id, mX, mY, mZ, Ie, If, cF, gZ, m0, Ig, m1 int32
	var g0, g1, m2, m3, Ih, Ii, dU, m4, Ij, m5, Ik, m6, Il, Im, fE, In int32
	var Io, Ip, g2, m7, m8, m9, na, nb, g3, Iq, nc, nd, ne, nf, Ir, Is int32
	var It, ng, nh, ni, fF, g4, Iu, Iv, Iw, Ix, nj, g5, Iy, Iz, IA, IB int32
	var nk, g6, IC, ID, IE, IF, g7, g8, IG, IH, II, IJ, IK, IL, dV, IM int32
	var nl, IN, nm, IO, IP, dt, g9, ha, nn, no, fG, IQ, IR, bw, np, nq int32
	var IS, nr, IT, ns, IU, IV, cG, nt, nu, nv, nw, IW, IX, IY, nx, ny int32
	var IZ, I0, bx, I1, nz, I2, nA, I3, I4, hb, nB, nC, nD, I5, I6, I7 int32
	var by, hc, nE, nF, I8, nG, I9, nH, Ja, Jb, hd, nI, nJ, nK, cH, nL int32
	var Jc, Jd, Je, Jf, he, nM, nN, nO, Jg, Jh, bz, Ji, nP, Jj, nQ, Jk int32
	var Jl, du, nR, nS, hf, Jm, Jn, nT, nU, nV, Jo, hg, nW, nX, Jp, Jq int32
	var Jr, hh, nY, nZ, n0, fH, Js, Jt, bA, Ju, n1, Jv, n2, Jw, Jx, dv int32
	var n3, n4, hi, Jy, Jz, n5, n6, n7, JA, hj, dW, n8, JB, JC, JD, hk int32
	var n9, oa, hl, hm, fI, fJ, JE, JF, JG, JH, ob, JI, JJ, JK, JL, oc int32
	var JM, JN, JO, dX, od, JP, JQ, JR, JS, hn, oe, of, og, dY, JT, JU int32
	var JV, JW, ho, JX, JY, oh, hp, oi, JZ, oj, ok, ol, J0, J1, J2, hq int32
	var om, on, oo, hr, hs, op, J3, J4, J5, oq, or, J6, J7, J8, J9, ht int32
	var dZ, Ka, Kb, Kc, Kd, bB, Ke, hu, os, hv, ot, ou, hw, ov, Kf, Kg int32
	var Kh, ow, ox, Ki, Kj, bC, Kk, oy, Kl, oz, Km, Kn, hx, oA, oB, Ko int32
	var oC, hy, Kp, oD, Kq, Kr, cI, hz, oE, oF, fK, oG, oH, oI, oJ, cJ int32
	var oK, av, oL, oM, dw, aV, oN, oO, oP, oQ, Ks, aD, hA, oR, Kt, Ku int32
	var Kv, fL, oS, oT, fM, d0, Kw, Kx, Ky, Kz, hB, KA, KB, KC, KD, oU int32
	var oV, KE, KF, oW, oX, hC, oY, oZ, hD, KG, KH, hE, KI, o0, o1, KJ int32
	var KK, KL, KM, hF, o2, o3, o4, o5, o6, o7, o8, o9, pa, d1, KN, KO int32
	var KP, KQ, cK, KR, pb, pc, KS, KT, KU, pd, pe, pf, d2, KV, KW, KX int32
	var KY, aK, KZ, fN, K0, K1, pg, K2, K3, ph, K4, K5, pi, pj, K6, K7 int32
	var K8, pk, pl, pm, d3, K9, La, Lb, Lc, aL, Ld, fO, Le, Lf, pn, Lg int32
	var Lh, po, Li, Lj, pp, pq, Lk, Ll, Lm, pr, ps, pt, Ln, Lo, bD, hG int32
	var Lp, pu, Lq, pv, Lr, Ls, cL, pw, px, py, S, pz, pA, pB, q, pC int32
	var pD, aW, r, pE, hH, pF, pG, Lt, hI, pH, Lu, Lv, pI, pJ, pK, s int32
	var pL, hJ, d4, Lw, Lx, Ly, Lz, aX, LA, LB, hK, pM, hL, LC, LD, LE int32
	var pN, LF, LG, pO, pP, pQ, pR, pS, hM, d5, LH, LI, LJ, LK, bE, LL int32
	var hN, LM, LN, LO, pT, LP, LQ, pU, pV, pW, pX, hO, bF, pY, pZ, LR int32
	var LS, LT, LU, hP, d6, LV, LW, LX, LY, aY, LZ, d7, hQ, L0, L3, L4 int32
	var p0, L6, Ma, p1, p2, p3, p4, hR, d8, Mb, Mc, Md, Me, bG, Mf, hS int32
	var Mg, Mh, Mi, p5, Mj, Mk, p6, p7, p8, p9, hT, d9, Ml, Mm, Mn, Mo int32
	var bH, Mp, hU, Mq, Mr, Ms, qa, Mt, Mu, qb, qc, qd, qe, hV, ea, Mv int32
	var Mw, Mx, My, aZ, Mz, MA, hW, MB, MC, MD, qf, ME, MF, qg, qh, qi int32
	var qj, hX, eb, MG, MH, MI, MJ, a0, MK, ML, hY, MM, MN, MO, qk, MP int32
	var MQ, ql, qm, qn, qo, hZ, ec, MR, MS, MT, MU, bI, MV, h0, MW, MX int32
	var MY, qp, MZ, M0, qq, qr, qs, qt, h1, ed, M1, M2, M3, M4, bJ, M5 int32
	var h2, M6, M7, M8, qu, M9, Na, qv, qw, qx, qy, h3, ee, Nb, Nc, Nd int32
	var Ne, a1, Nf, Ng, h4, qz, h5, Nh, Ni, Nj, qA, Nk, Nl, qB, qC, qD int32
	var qE, ef, qF, Nm, Nn, No, Np, bK, Nq, h6, Nr, Ns, Nt, qG, Nu, Nv int32
	var qH, qI, qJ, qK, eg, qL, Nw, Nx, Ny, Nz, bL, NA, h7, NB, NC, ND int32
	var qM, NE, NF, qN, qO, qP, qQ, eh, qR, NG, NH, NI, NJ, bM, NK, h8 int32
	var NL, NM, NN, qS, NO, NP, qT, qU, qV, qW, ei, qX, NQ, NR, NS, NT int32
	var bN, NU, h9, NV, NW, NX, qY, NY, NZ, qZ, q0, q1, q2, ej, q3, N0 int32
	var N1, N2, N3, a2, N4, N5, ia, q4, ib, N6, N7, N8, q5, N9, Oa, q6 int32
	var q7, q8, q9, ek, ra, Ob, Oc, Od, Oe, bO, Of, ic, Og, Oh, Oi, rb int32
	var Oj, Ok, rc, rd, re, rf, el, rg, Ol, Om, On, Oo, bP, Op, id, Oq int32
	var Or, Os, rh, Ot, Ou, ri, rj, rk, rl, em, rm, Ov, Ow, Ox, Oy, bQ int32
	var Oz, ie, OA, OB, OC, rn, OD, OE, ro, rp, rq, rr, en, rs, OF, OG int32
	var OH, OI, a3, OJ, OK, ig, rt, ih, OL, OM, ON, ru, OO, OP, rv, rw int32
	var rx, ry, eo, rz, OQ, OR, OS, OT, a4, OU, OV, ii, rA, ij, OW, OX int32
	var OY, rB, OZ, O0, rC, rD, rE, rF, ep, rG, O1, O2, O3, O4, aM, O5 int32
	var O6, O7, ik, rH, il, O8, O9, Pa, rI, Pb, Pc, rJ, rK, rL, rM, eq int32
	var rN, Pd, Pe, Pf, Pg, bR, Ph, im, Pi, Pj, Pk, rO, Pl, Pm, rP, rQ int32
	var rR, rS, er, rT, Pn, Po, Pp, Pq, bS, Pr, in, Ps, Pt, Pu, rU, Pv int32
	var Pw, rV, rW, rX, rY, es, rZ, Px, Py, Pz, PA, bT, PB, io, PC, PD int32
	var PE, r0, PF, PG, r1, r2, r3, r4, et, r5, PH, PI, PJ, PK, a5, PL int32
	var PM, ip, r6, iq, PN, PO, PP, r7, PQ, PR, r8, r9, sa, sb, eu, sc int32
	var PS, PT, PU, PV, bU, PW, ir, PX, PY, PZ, sd, P0, P1, se, sf, sg int32
	var sh, ev, si, P2, P3, P4, P5, bV, P6, is, P7, P8, P9, sj, Qa, Qb int32
	var sk, sl, sm, sn, ew, so, Qc, Qd, Qe, Qf, bW, Qg, it, Qh, Qi, Qj int32
	var sp, Qk, Ql, sq, sr, ss, st, ex, su, Qm, Qn, Qo, Qp, bX, Qq, iu int32
	var Qr, Qs, Qt, sv, Qu, Qv, sw, sx, sy, sz, ey, sA, Qw, Qx, Qy, Qz int32
	var bY, QA, iv, QB, QC, QD, sB, QE, QF, sC, sD, sE, QG, QH, QI, bZ int32
	var sF, QJ, sG, sH, sI, QK, QL, QM, sJ, sK, sL, iw, sM, sN, sO, sP int32
	var sQ, sR, sS, ez, QN, QO, QP, QQ, cM, QR, sT, QS, QT, QU, sU, sV int32
	var sW, ix, QV, sX, QW, c, iy, QX, QY, sY, sZ, s0, QZ, Q0, s1, s2 int32
	var Q1, Q2, s3, s4, s5, Q3, Q4, s6, iz, Q5, Q6, cN, Q7, Q8, Q9, s7 int32
	var Ra, Rb, s8, s9, ta, tb, Rc, Rd, cO, Re, Rf, Rg, tc, Rh, Ri, td int32
	var te, tf, tg, Rj, Rk, th, ti, tj, Rl, Rm, tk, tl, Rn, Ro, tm, tn int32
	var to, Rp, Rq, tp, tq, iA, eA, Rr, Rs, Rt, Ru, dx, iB, Rv, Rw, Rx int32
	var Ry, tr, cP, Rz, ts, tt, iC, RA, RB, RC, tu, RD, RE, tv, tw, tx int32
	var ty, iD, eB, RF, RG, RH, RI, iE, tz, RJ, tA, RK, RL, RM, cQ, iF int32
	var tB, tC, tD, RN, RO, RP, tE, RQ, RR, tF, tG, tH, tI, tJ, t, eC int32
	var RS, RT, RU, RV, ab, RW, RX, RY, tK, tL, fP, RZ, R0, eD, R1, tM int32
	var R2, tN, R3, R4, iG, iH, tO, tP, R5, R6, R7, R8, R9, tQ, Sa, Sb int32
	var tR, tS, tT, tU, eE, Sc, Sd, Se, Sf, a6, Sg, Sh, iI, tV, Si, Sj int32
	var Sk, tW, Sl, Sm, tX, tY, tZ, t0, t1, eF, Sn, So, Sp, Sq, b0, Sr int32
	var Ss, St, Su, t2, Sv, Sw, t3, t4, t5, t6, t7, eG, Sx, Sy, Sz, SA int32
	var b1, SB, SC, SD, SE, t8, SF, SG, t9, ua, ub, uc, ud, eH, SH, SI int32
	var SJ, SK, b2, SL, SM, SN, SO, ue, SP, SQ, uf, ug, uh, ui, uj, eI int32
	var SR, SS, ST, SU, b3, SV, SW, SX, SY, uk, SZ, S0, ul, um, un, uo int32
	var up, eJ, S1, S2, S3, S4, b4, S5, S6, S7, S8, uq, S9, Ta, ur, us int32
	var ut, uu, uv, eK, Tb, Tc, Td, Te, b5, Tf, Tg, Th, Ti, uw, Tj, Tk int32
	var ux, uy, uz, uA, uB, eL, Tl, Tm, Tn, To, b6, Tp, Tq, Tr, Ts, uC int32
	var Tt, Tu, uD, uE, uF, uG, uH, eM, Tv, Tw, Tx, Ty, b7, Tz, TA, TB int32
	var TC, uI, TD, TE, uJ, uK, uL, uM, uN, eN, TF, TG, TH, TI, b8, TJ int32
	var TK, TL, TM, uO, TN, TO, uP, uQ, uR, uS, uT, eO, TP, TQ, TR, TS int32
	var b9, TT, TU, TV, TW, uU, TX, TY, uV, uW, uX, uY, uZ, eP, TZ, T1 int32
	var T2, T3, a7, T4, T5, iJ, u0, T6, T7, T8, u1, T9, Ua, u2, u3, u4 int32
	var u5, u6, eQ, Ub, Uc, Ud, Ue, a8, Uf, Ug, iK, u7, Uh, Ui, Uj, u8 int32
	var Uk, Ul, u9, va, vb, vc, vd, eR, Um, Un, Uo, Up, ca, Uq, Ur, Us int32
	var Ut, ve, Uu, Uv, vf, vg, vh, vi, vj, eS, Uw, Ux, Uy, Uz, cb, UA int32
	var UB, UC, UD, vk, UE, UF, vl, vm, vn, vo, vp, eT, UG, UH, UI, UJ int32
	var cc, UK, UL, UM, UN, vq, UO, UP, vr, vs, vt, vu, vv, eU, UQ, UR int32
	var US, UT, cd, UU, UV, UW, UX, vw, UY, UZ, vx, vy, vz, vA, vB, eV int32
	var U0, U1, U2, U3, ce, U4, U5, U6, U7, vC, U8, U9, vD, vE, vF, vG int32
	var a9, vH, Va, Vb, Vc, Vd, eW, vI, Ve, Vf, Vg, Vh, aN, Vi, Vj, iL int32
	var vJ, eX, Vk, Vl, Vm, vK, Vn, Vo, vL, vM, vN, vO, eY, Vp, Vq, Vr int32
	var Vs, aw, iM, Vt, Vu, Vv, vP, vQ, vR, Vw, Vx, Vy, Vz, VA, vS, VB int32
	var VC, vT, vU, vV, vW, eZ, VD, VE, VF, VG, cf, iN, VH, VI, VJ, VK int32
	var vX, VL, VM, vY, vZ, v0, v1, e0, VN, VO, VP, VQ, cg, iO, VR, VS int32
	var VT, VU, v2, VV, VW, v3, v4, v5, v6, v7, VX, VY, VZ, cR, v8, v9 int32
	var wa, wb, wc, V0, wd, V1, V2, V3, we, wf, wg, wh, wi, dy, fQ, V4 int32
	var V5, dz, wj, V6, V7, V8, wk, wl, ba, V9, Wa, dA, Q, wm, wn, wo int32
	var wp, Z, wq, wr, ax, iP, ws, Wb, Wc, iQ, Wd, We, wt, wu, ac, Wf int32
	var Wg, cS, iR, Wh, Wi, Wj, wv, Wk, Wl, ww, wx, wy, e1, Wm, Wn, Wo int32
	var Wp, ay, Wq, Wr, Ws, wz, wA, Wt, Wu, ch, Wv, wB, Ww, wC, Wx, Wy int32
	var iS, wD, wE, Wz, WA, iT, WB, WC, WD, wF, WE, WF, wG, wH, wI, e2 int32
	var WG, WH, WI, WJ, bb, WK, WL, iU, WM, WN, WO, wJ, WP, WQ, wK, wL int32
	var wM, WR, WS, WT, ci, cT, cU, WU, wN, wO, wP, wQ, WV, WW, WX, wR int32
	var wS, iV, wT, wU, wV, wW, wX, wY, wZ, iW, WY, WZ, dB, W0, W1, W2 int32
	var w0, w1, W3, iX, W4, W5, W6, W7, W8, w2, fR, w3, w4, w5, W9, Xa int32
	var Xb, Xc, Xd, iY, T, w6, w7, fS, w8, w9, Xe, aO, xa, Xf, xb, Xg int32
	var xc, bc, Xh, Xi, Xj, xd, xe, Xk, Xl, Xm, cV, xf, Xn, xg, xh, Xo int32
	var Xp, Xq, xi, xj, xk, xl, xm, xn, iZ, xo, xp, Xr, Xs, i0, xq, ad int32
	var xr, i1, xs, xt, xu, Xt, xv, aj, xw, xx, xy, i2, xz, xA, xB, i3 int32
	var xC, xD, xE, xF, Xu, bd, xG, Xv, Xw, xH, xI, Xx, xJ, Xy, Xz, cW int32
	var XA, xK, XB, XC, XD, xL, xM, xN, xO, i4, xP, xQ, xR, xS, xT, XE int32
	var XF, dC, xU, xV, xW, xX, cX, xY, xZ, aE, x0, x1, i5, cj, x2, x3 int32
	var x4, XG, cY, i6, XH, XI, XJ, fT, x5, x6, x7, XK, XL, i7, XM, x8 int32
	var XN, XO, XP, XQ, i8, x9, ya, yb, yc, yd, ye, yf, yg, XR, XS, dD int32
	var yh, U, yi, yj, yk, ak, yl, ym, yn, aP, yo, yp, yq, XT, yr, i9 int32
	var ja, XU, XV, ys, yt, e3, XW, XX, XY, XZ, ck, X0, jb, X1, X2, X3 int32
	var yu, X4, X5, yv, yw, yx, X6, X7, X8, cZ, X9, yy, Ya, Yb, Yc, yz int32
	var yA, jc, yB, yC, yD, yE, yF, yG, Yd, Ye, dE, yH, jd, V, yI, yJ int32
	var yK, yL, yM, yN, yO, yP, fU, yQ, yR, Yf, aQ, yS, Yg, yT, Yh, yU int32
	var be, Yi, Yj, Yk, yV, yW, Yl, Ym, Yn, c0, yX, Yo, yY, yZ, Yp, Yq int32
	var Yr, y0, y1, y2, y3, y4, y5, je, y6, y7, Ys, Yt, jf, y8, ae, y9 int32
	var jg, za, zb, zc, Yu, zd, al, ze, zf, zg, jh, zh, zi, zj, ji, zk int32
	var zl, zm, zn, Yv, bf, zo, Yw, Yx, zp, zq, Yy, zr, Yz, YA, c1, YB int32
	var zs, YC, YD, YE, zt, zu, zv, zw, jj, zx, zy, zz, zA, zB, YF, YG int32
	var dF, zC, zD, zE, zF, c2, zG, zH, aa, zI, zJ, jk, az, zK, zL, YH int32
	var I, jl, YI, YJ, YK, fV, zM, zN, jm, e4, YL, YM, YN, YO, jn, YP int32
	var YQ, YR, jo, zO, YS, YT, YU, zP, zQ, YV, YW, zR, jp, zS, zT, jq int32
	var e5, YX, YY, YZ, Y0, jr, Y1, Y2, Y3, Y4, zU, zV, Y5, Y6, zW, js int32
	var zX, zY, zZ, z0, z1, jt, Y7, z2, Y8, Y9, e6, z3, Za, Zb, Zc, z4 int32
	var Zd, Ze, z5, z6, ju, z7, z8, z9, Zf, Zg, jv, Zh, Aa, Zi, Zj, Zk int32
	var Zl, jw, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai, Zm, Zn, dG, Aj, W, Ak int32
	var Al, Am, aA, An, Ao, Ap, bg, Aq, Ar, As, Zo, At, jx, jy, Zp, Zq int32
	var Au, Av, Zr, Zs, Zt, c3, Zu, Aw, Zv, Zw, Zx, Ax, Ay, jz, Az, AA int32
	var AB, AC, AD, AE, Zy, Zz, dH, AF, jA, X, AG, AH, AI, AJ, AK, AL int32
	var AM, AN, fW, AO, AP, ZA, aR, AQ, ZB, AR, ZC, AS, bh, ZD, ZE, ZF int32
	var AT, AU, ZG, ZH, ZI, c4, AV, ZJ, AW, AX, ZK, ZL, ZM, AY, AZ, A0 int32
	var A1, A2, A3, jB, A4, A5, ZN, ZO, jC, A6, af, A7, jD, A8, A9, Ba int32
	var ZP, Bb, am, Bc, Bd, Be, jE, Bf, Bg, Bh, jF, Bi, Bj, Bk, Bl, ZQ int32
	var bi, Bm, ZR, ZS, Bn, Bo, ZT, Bp, ZU, ZV, c5, ZW, Bq, ZX, ZY, ZZ int32
	var Br, Bs, Bt, Bu, jG, Bv, Bw, Bx, By, Bz, Z0, Z1, dI, BA, BB, BC int32
	var BD, c6, BE, BF, aF, BG, BH, jH, cl, BI, BJ, BK, Z2, c7, jI, Z3 int32
	var Z4, Z5, fX, BL, BM, BN, Z6, Z7, jJ, Z8, BO, Z9, aaa, aab, aac, jK int32
	var BP, BQ, BR, BS, BT, BU, BV, BW, aad, aae, dJ, BX, Y, BY, BZ, B0 int32
	var an, B1, B2, B3, aS, B4, B5, B6, aaf, B7, jL, jM, aag, aah, B8, B9 int32
	var e7, aai, aaj, aak, aal, cm, aam, jN, aan, aao, aap, Ca, aaq, aar, Cb, Cc int32
	var Cd, aas, aat, aau, c8, jO, aav, Ce, aaw, aax, aay, Cf, Cg, jP, Ch, Ci int32
	var Cj, Ck, Cl, Cm, aaz, aaA, dK, Cn, jQ, R, Co, Cp, Cq, Cr, fY, jR int32
	var Cs, Ct, aaB, aT, Cu, aaC, Cv, aaD, Cw, aB, aaE, aaF, aaG, Cx, Cy, Cz int32
	var e8, aaH, aaI, aaJ, aaK, cn, aaL, aaM, aaN, aaO, CA, aaP, aaQ, CB, CC, CD int32
	var CE, aaR, aaS, aaT, c9, aaU, CF, CG, aaV, aaW, aaX, CH, CI, CJ, CK, CL int32
	var CM, jS, CN, CO, aaY, aaZ, jT, aa0, aa1, ag, CP, jU, CQ, CR, CS, aa2 int32
	var CT, ah, CU, CV, CW, jV, CX, CY, CZ, jW, C0, C1, C2, C3, aa3, ao int32
	var C4, aa4, aa5, C5, C6, C7, e9, aa6, aa7, aa8, aa9, co, aba, abb, abc, abd int32
	var C8, abe, abf, C9, Da, Db, abg, Dc, abh, abi, da, abj, Dd, abk, abl, abm int32
	var De, Df, Dg, Dh, jX, Di, Dj, Dk, Dl, abn, abo, dL, Dm, abp, abq, abr int32
	var Dn, Do, dM, Dp, Dq, Dr, abs, abt, abu, Ds, Dt, Du, jY, Dv, Dw, Dx int32
	var Dy, Dz, DA, DB, DC, DD, DE, DF, DG, DH, DI, DJ, DK, DL, DM, DN int32
	var DO, jZ, j0, db, dc, DP, j1, fZ, j2, j3, j4, DQ, DR, DS, DT, DU int32
	var DV, DW, DX, DY, DZ, D0, j5, j6, j7, j8, D1, dd, de, df, dg, dh int32
	var di, abv, abw, abx, D2, fa, fb, fc, j9, ka, kb, D3, E, F, G, H int32
	var D4, y, z, A, D5, D6, D7, D8, J, D9, bj, bk, Ea, Eb, Ec, Ed int32
	var Ee, Ef, kc, Eg, Eh, Ei, kd, Ej, Ek, El, Em, En, Eo, Ep, ke, fd int32
	var fe, Eq, kf, kg, ff, fg, fh, Er, kh, f0, f1, f2, f3, Es, Et, Eu int32
	var Ev, bl, bm, Ew, ki, aby, Ex, Ey, kj, kk, kl, km, kn, ko, bn, bo int32
	var bp, K, L, N, u, v, w, x, Ez, d, e, f, g, h, i, EA int32
	var EB, ap, fi, fj, kp, kq, kr, EC, abz, abA, abB, ks, ED, EE, EF, f4 int32
	var f5, aq, ar, B, C, D, aG, aH, aI, aJ, EG, j, k, l, n, o int32
	var p, f6, EH, EI, cp, cq, cr, cs, ct, cu, EJ, EK, fk, fl, fm, fn int32
	var fo, f7, f8, f9, ga, gb, gc, EL, EM, dj, dk, dl, dm, dn, EN, EO int32
	var EP, EQ, as, P, at, abC, ER, abD, abE, kt, ES, gd, abF, ET, EU, abG int32
	var abH, abI, abJ, bq, abK, abL, EV, ku, kv int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = E5, Ia, JX, Ke, KA, KI, KR, KZ, Ld, LA, LL, LZ, Mf, Mp, Mz, MA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = MK, ML, MV, M5, Nf, Nq, NA, NK, NU, N4, Of, Op, Oz, OJ, OU, O5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = O6, Ph, Pr, PB, PL, PW, P6, Qg, Qq, QA, QJ, QR, Rv, RJ, RW, Sg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Sr, SB, SL, SV, S5, Tf, Tp, Tz, TJ, TT, T4, Uf, Uq, UA, UK, UU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = U4, Vi, Vt, VH, VR, V0, Wq, WK, WL, WU, Xn, XA, XM, X0, X9, Yo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = YB, YP, Y1, Zh, Zu, ZJ, ZW, Z8, aam, aav, aaL, aaU, aba, abj
	dN = 0
	EW = m.G0
	b = EW - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	EX = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[206])))
	if kw == dN {
		goto eE
	}
	if kw == l0 {
		ku = b
		kv = dN
		goto V
	}
	EY = m.G1
	EZ = m.G6
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)))
	m.Env.PyErr_SetString(m, E0, EY+87924)
	a = m.M
	ku = b
	kv = -1
V:
	m.G0 = ku + 304
	return kv
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0
	kx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kx {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kx + 1
eF:
	ky = m.G1
	*(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[206]))) = l0
	fp = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[207]))) = fp
	do = 1
	if fp == 0 {
		goto B
	}
	kz = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < kz {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = kz + 1
eG:
	kA = m.G1
	kB = m.Env.PyImport_AddModuleRef(m, kA+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[208]))) = kB
	if kB == 0 {
		goto B
	}
	kC = m.G1
	kD = m.Env.PyImport_AddModuleRef(m, kC+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[209]))) = kD
	if kD == 0 {
		goto B
	}
	kE = 0
	ge = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[206])))
	E2 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[208])))
	E3 = m.Env.PyObject_SetAttrString(m, E1, ge+76223, E2)
	a = m.M
	if E3 < kE {
		aq = kE
		ar = do
		goto i
	}
	E4 = m.G7
	gf = *(*int32)(unsafe.Add(a, uint32(E4)))
	if gf&-65536 == 51314688 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = int32(uint32(gf) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32(gf)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 64424509443
	gg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gg + 9561
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gg + 49329
	kF = b + 96
	E5 = m.Env.PyOS_snprintf(m, kF, int32(200), gg+66380, b+32)
	a = m.M
	gh = 0
	E6 = m.Env.PyErr_WarnEx(m, gh, kF, int32(1))
	a = m.M
	if gh <= E6 {
		goto W
	}
	fi = gh
	fj = 0
x:
	kp = fi
	kq = 0
	kr = fj
X:
	EC = 0
	j = kp
	k = kq
	l = EC
	n = 1
	o = kr
	p = EC
b:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if f6 == 0 {
		goto C
	}
	EH = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < EH {
		goto C
	}
	EI = EH + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = EI
	if EI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
C:
	if o == 0 {
		fk = j
		fl = k
		fm = l
		fn = n
		fo = p
		goto D
	}
	cp = j
	cq = k
	cr = l
	cs = n
	ct = o
	cu = p
t:
	EJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < EJ {
		fk = cp
		fl = cq
		fm = cr
		fn = cs
		fo = cu
		goto D
	}
	EK = EJ + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = EK
	if EK != 0 {
		fk = cp
		fl = cq
		fm = cr
		fn = cs
		fo = cu
		goto D
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	fk = cp
	fl = cq
	fm = cr
	fn = cs
	fo = cu
D:
	if fl == 0 {
		dj = fk
		dk = b
		dl = fm
		dm = fn
		dn = fo
		goto E
	}
	f7 = fk
	f8 = b
	f9 = fl
	ga = fm
	gb = fn
	gc = fo
eH:
	EL = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < EL {
		dj = f7
		dk = f8
		dl = ga
		dm = gb
		dn = gc
		goto E
	}
	EM = EL + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = EM
	if EM != 0 {
		dj = f7
		dk = f8
		dl = ga
		dm = gb
		dn = gc
		goto E
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
	dj = f7
	dk = f8
	dl = ga
	dm = gb
	dn = gc
E:
	if dn == 0 {
		goto F
	}
	EN = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < EN {
		goto F
	}
	EO = EN + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = EO
	if EO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
F:
	if dl == 0 {
		as = dj
		P = dk
		at = dm
		goto k
	}
	EP = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < EP {
		as = dj
		P = dk
		at = dm
		goto k
	}
	EQ = EP + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = EQ
	if EQ != 0 {
		as = dj
		P = dk
		at = dm
		goto k
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	as = dj
	P = dk
	at = dm
k:
	abC = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(abC)+uint32(_consts[206])))
	if ER == 0 {
		goto eI
	}
	abD = m.G1
	abE = *(*int32)(unsafe.Add(a, uint32(abD)+uint32(_consts[207])))
	if as^1|base.B2i32(abE == 0) != 0 {
		gd = ER
		goto eJ
	}
	kt = m.G1
	Fn6298(m, kt+9556, at, kt+1266)
	a = m.M
	ES = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[206])))
	if ES == 0 {
		bq = P
		goto o
	}
	gd = ES
eJ:
	abF = m.G1
	*(*int32)(unsafe.Add(a, uint32(abF)+uint32(_consts[206]))) = 0
	ET = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < ET {
		bq = P
		goto o
	}
	EU = ET + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = EU
	if EU != 0 {
		bq = P
		goto o
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
	bq = P
o:
	abK = m.G1
	abL = *(*int32)(unsafe.Add(a, uint32(abK)+uint32(_consts[206])))
	if abL != 0 {
		goto eK
	}
	EV = -1
eL:
	ku = bq
	kv = EV
	goto V
l:
	EG = 0
	j = aG
	k = aH
	l = EG
	n = aI
	o = aJ
	p = EG
	goto b
e:
	aG = B
	aH = 0
	aI = C
	aJ = D
	goto l
i:
	B = aq
	C = ar
	D = 0
	goto e
B:
	aq = 0
	ar = do
	goto i
y:
	aq = 0
	ar = 1
	goto i
z:
	B = f4
	C = f5
	D = 0
	goto e
Y:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aq = 0
	ar = EF
	goto i
eM:
	abz = m.G1
	abA = m.G6
	abB = *(*int32)(unsafe.Add(a, uint32(abA)))
	m.Env.PyErr_SetString(m, abB, abz+64509)
	a = m.M
	ks = 1
	ED = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ED {
		f4 = 0
		f5 = ks
		goto z
	}
	EE = ED + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = EE
	if EE != 0 {
		f4 = 0
		f5 = ks
		goto z
	}
	EF = ks
	goto Y
W:
	gi = 0
	E7 = m.G1
	kG = m.Env.PyTuple_New(m, gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E7)+uint32(_consts[210]))) = kG
	if kG == gi {
		aq = gi
		ar = do
		goto i
	}
	gj = 0
	kH = m.G1
	kI = m.Env.PyBytes_FromStringAndSize(m, kH+95378, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[211]))) = kI
	if kI == gj {
		aq = gj
		ar = do
		goto i
	}
	gk = 0
	kJ = m.G1
	kK = m.Env.PyUnicode_FromStringAndSize(m, kJ+95378, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[212]))) = kK
	if kK == gk {
		aq = gk
		ar = do
		goto i
	}
	gl = 0
	ai = m.Env.PyBytes_FromStringAndSize(m, gl, int32(12908))
	a = m.M
	if ai == gl {
		aq = gl
		ar = do
		goto i
	}
	dO = ai + 16
	kL = 0
	kM = kL
	gm = kL
eN:
	E8 = m.G1
	E9 = int32(*(*uint8)(unsafe.Add(a, uint32(E8+342144+gm))))
	dp = kM
	fq = E9 | 65280
	cv = gm + 1
eO:
	if fq&1 == 0 {
		goto eP
	}
	Fa = m.G1
	Fb = int32(*(*uint8)(unsafe.Add(a, uint32(Fa+342144+cv))))
	*(*uint8)(unsafe.Add(a, uint32(dO+dp))) = uint8(Fb)
	kN = 1
	fs = dp + kN
	ft = cv + kN
eQ:
	if 12908 <= uint32(fs) {
		goto eR
	}
	if fq&512 == 0 {
		kM = fs
		gm = ft
		goto eN
	}
	dp = fs
	fq = int32(uint32(fq) >> 1)
	cv = ft
	goto eO
eR:
	if ft != 8687 {
		goto eM
	}
	gs = 0
	gt = gs
	fu = gs
	gu = gs
eS:
	Ff = m.G1
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(Ff+339888+fu))))
	kR = Fg & 127
	kS = 0
	fv = m.Env.PyUnicode_DecodeUTF8(m, dO+gt, kR, kS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fv
	if fv == kS {
		fw = fv
		goto Z
	}
	if uint32(gu) < 75 {
		fw = fv
		goto Z
	}
	m.Env.PyUnicode_InternInPlace(m, b+96)
	a = m.M
	Fh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fw = Fh
Z:
	if fw != 0 {
		goto eT
	}
	kT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kT {
		goto y
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kU
	if kU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto y
eP:
	kO = cv + 2
	Fc = m.G1
	kP = Fc + 342144 + cv
	kQ = int32(*(*int8)(unsafe.Add(a, uint32(kP))))
	gn = kQ & 255
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(kP+1))))
	if kQ <= -1 {
		goto eU
	}
	gp = kO
	gq = gn
	fr = dP
aa:
	gr = fr + 3
	if gr == 0 {
		goto eV
	}
	base.MemoryCopy(m, dO+dp, dO+(dp-(gq+fr))+-3, gr)
eV:
	fs = gr + dp
	ft = gp
	goto eQ
eU:
	if !(base.I32_extend8_s(dP) < 0) {
		gp = kO
		gq = dP<<2&384 + gn
		fr = dP & 31
		goto aa
	}
	Fd = m.G1
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(Fd+342144+cv+2))))
	gp = cv + 3
	gq = dP<<7&16256 + gn
	fr = Fe
	goto aa
eW:
	gv = kV
	fx = -344
eX:
	kX = m.G1
	Fj = int32(*(*uint16)(unsafe.Add(a, uint32(kX+341792+fx+344))))
	kY = Fj & 511
	kZ = m.Env.PyBytes_FromStringAndSize(m, dO+gv, kY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kX+882980+fx+2720))) = kZ
	if kZ != 0 {
		goto eY
	}
	gw = 1
	k0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < k0 {
		f4 = 0
		f5 = gw
		goto z
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = k1
	if k1 != 0 {
		f4 = 0
		f5 = gw
		goto z
	}
	EF = gw
	goto Y
eT:
	Fi = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fi+882980+fu+484))) = fw
	kV = gt + kR
	kW = gu + 1
	if kW != 473 {
		gt = kV
		fu = fu + 4
		gu = kW
		goto eS
	}
	goto eW
eZ:
	k3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < k3 {
		goto ab
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = k4
	if k4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ab:
	gx = 484
e0:
	Fk = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(Fk+882980+gx)))
	Fm = m.Env.PyObject_Hash(m, Fl)
	a = m.M
	if Fm == -1 {
		goto y
	}
	k5 = gx + 4
	if k5 != 2720 {
		gx = k5
		goto e0
	}
	Fn = m.G1
	dQ = 0
	fy = -60
	gy = Fn + 350824
e1:
	if 8 < uint32(dQ) {
		goto e2
	}
	Fo = m.G1
	Fp = int32(*(*int8)(unsafe.Add(a, uint32(Fo+350832+dQ))))
	gz = Fp
ac:
	Ft = m.G1
	k6 = m.Env.PyLong_FromLong(m, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ft+882980+fy+2780))) = k6
	dq = 0
	if k6 == dq {
		goto e3
	}
	k7 = fy + 4
	if k7 == 0 {
		goto e4
	}
	dQ = dQ + 1
	fy = k7
	gy = gy + 2
	goto e1
eY:
	k2 = fx + 4
	if k2 != 0 {
		gv = gv + kY
		fx = k2
		goto eX
	}
	goto eZ
e4:
	k8 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if k8 == 0 {
		goto A
	}
	Fu = m.G1
	dR = m.Env.PyUnicode_FromStringAndSize(m, Fu+82819, int32(9))
	a = m.M
	if dR == 0 {
		goto A
	}
	dS = m.Env.PyObject_GetItem(m, k8, dR)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < k9 {
		goto ad
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = la
	if la != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
ad:
	if dS == 0 {
		goto A
	}
	lb = m.Env.PyObject_IsTrue(m, dS)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < lc {
		goto ae
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = ld
	if ld != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
ae:
	if lb == -1 {
		goto A
	}
	Fv = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fv)+uint32(_consts[213]))) = lb
e5:
	Fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fy != 0 {
		ap = dq
		goto j
	}
	Fz = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Fz
	lf = 1
	dT = m.Env.PyTuple_Pack(m, lf, b+16)
	a = m.M
	if dT == 0 {
		goto e6
	}
	lg = m.G1
	lh = Fn6267(m, 0, lg+730240, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[214]))) = lh
	li = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < li {
		lk = lh
		goto e7
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = lj
	if lj != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
e8:
	FA = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[214])))
	lk = FB
e7:
	if lk != 0 {
		goto e9
	}
e6:
	FC = m.Env.PyErr_Occurred(m)
	a = m.M
	if FC != 0 {
		fi = lf
		fj = dq
		goto x
	}
e9:
	FD = m.Env.PyErr_Occurred(m)
	a = m.M
	if FD != 0 {
		ap = dq
		goto j
	}
	gA = m.G1
	ll = 0
	FE = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[214])))
	lm = Fn6267(m, FE, gA+730328, ll)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[215]))) = lm
	if lm != 0 {
		goto fa
	}
	FF = m.Env.PyErr_Occurred(m)
	a = m.M
	if FF != 0 {
		ap = ll
		goto j
	}
fa:
	FG = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[216])))
	if FH == 0 {
		goto fb
	}
	ln = 0
	gB = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[206])))
	FJ = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[217])))
	FK = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[218])))
	FL = m.Env.PyObject_SetAttr(m, FI, FJ, FK)
	a = m.M
	if FL < ln {
		ap = ln
		goto j
	}
fb:
	gC = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if gC != 0 {
		goto fc
	}
	fi = 1
	fj = 0
	goto x
e3:
	B = 0
	C = 1
	D = dq
	goto e
e2:
	if !(12 < uint32(dQ)) {
		Fq = int32(*(*int16)(unsafe.Add(a, uint32(gy))))
		gz = Fq
		goto ac
	}
	Fr = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr+350852+fy+8)))
	gz = Fs
	goto ac
A:
	le = 1
	Fw = m.G1
	*(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[213]))) = le
	Fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fx != 0 {
		fi = le
		fj = dq
		goto x
	}
	goto e5
j:
	fi = 1
	fj = ap
	goto x
fc:
	FM = m.G1
	FN = m.Env.PyDict_GetItemString(m, gC, FM+9561)
	a = m.M
	if FN != 0 {
		goto fd
	}
	lo = 0
	lp = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[206])))
	FP = m.Env.PyDict_SetItemString(m, gC, lp+9561, FO)
	a = m.M
	if FP < lo {
		ap = lo
		goto j
	}
fd:
	lq = 0
	FQ = Fn6268(m)
	a = m.M
	if FQ < lq {
		ap = lq
		goto j
	}
	lr = 0
	FR = Fn6269(m)
	a = m.M
	if FR < lr {
		ap = lr
		goto j
	}
	ls = 0
	FS = Fn6270(m)
	a = m.M
	if FS < ls {
		ap = ls
		goto j
	}
	FT = m.G1
	lt = m.G5
	*(*int32)(unsafe.Add(a, uint32(FT)+uint32(_consts[219]))) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < lu {
		goto fe
	}
	FU = m.G5
	*(*int32)(unsafe.Add(a, uint32(FU))) = lu + 1
fe:
	lv = 0
	FV = Fn6271(m)
	a = m.M
	if FV < lv {
		ap = lv
		goto j
	}
	lw = 0
	FW = Fn6272(m)
	a = m.M
	if FW < lw {
		ap = lw
		goto j
	}
	lx = 0
	FX = Fn6273(m)
	a = m.M
	if FX < lx {
		ap = lx
		goto j
	}
	ly = 0
	FY = Fn6274(m)
	a = m.M
	if FY < ly {
		ap = ly
		goto j
	}
	lz = 0
	FZ = Fn6275(m)
	a = m.M
	if FZ < lz {
		ap = lz
		goto j
	}
	gD = 0
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[220])))
	cw = Fn6276(m, F1, gD, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cw
	if cw == 0 {
		B = 1
		C = 71
		D = gD
		goto e
	}
	lA = 0
	lB = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[207])))
	F3 = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[221])))
	F4 = m.Env.PyDict_SetItem(m, F2, F3, cw)
	a = m.M
	if lA <= F4 {
		goto ff
	}
	K = 71
	L = lA
	N = cw
h:
	u = 0
	v = K
	w = L
	x = N
c:
	Ez = 0
	d = u
	e = Ez
	f = v
	g = w
	h = Ez
	i = x
a:
	EA = *(*int32)(unsafe.Add(a, uint32(i)))
	if EA <= 1073741823 {
		goto fg
	}
	j = 1
	k = d
	l = e
	n = f
	o = g
	p = h
	goto b
ff:
	lC = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lC {
		goto af
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lD
	if lD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
af:
	gE = 0
	F5 = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[222])))
	cx = Fn6276(m, F6, gE, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	if cx == 0 {
		B = 1
		C = 72
		D = gE
		goto e
	}
	lE = 0
	lF = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[207])))
	F8 = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[221])))
	F9 = m.Env.PyDict_SetItem(m, F7, F8, cx)
	a = m.M
	if !(lE <= F9) {
		K = 72
		L = lE
		N = cx
		goto h
	}
	lG = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lG {
		goto ag
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = lH
	if lH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ag:
	gF = 0
	Ga = m.G1
	Gb = *(*int32)(unsafe.Add(a, uint32(Ga)+uint32(_consts[223])))
	cy = Fn6276(m, Gb, gF, gF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cy
	if cy == 0 {
		B = 1
		C = 73
		D = gF
		goto e
	}
	lI = 0
	lJ = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[207])))
	Gd = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[223])))
	Ge = m.Env.PyDict_SetItem(m, Gc, Gd, cy)
	a = m.M
	if !(lI <= Ge) {
		K = 73
		L = lI
		N = cy
		goto h
	}
	lK = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < lK {
		goto ah
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = lL
	if lL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ah:
	gG = 0
	Gf = m.G1
	Gg = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[224])))
	cz = Fn6276(m, Gg, gG, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cz
	if cz == 0 {
		B = 1
		C = 74
		D = gG
		goto e
	}
	lM = 0
	lN = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[207])))
	Gi = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[224])))
	Gj = m.Env.PyDict_SetItem(m, Gh, Gi, cz)
	a = m.M
	if !(lM <= Gj) {
		K = 74
		L = lM
		N = cz
		goto h
	}
	lO = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < lO {
		goto ai
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = lP
	if lP != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ai:
	gH = 0
	Gk = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[225])))
	cA = Fn6276(m, Gl, gH, gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cA
	if cA == 0 {
		B = 1
		C = 75
		D = gH
		goto e
	}
	lQ = 0
	lR = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[207])))
	Gn = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[225])))
	Go = m.Env.PyDict_SetItem(m, Gm, Gn, cA)
	a = m.M
	if !(lQ <= Go) {
		K = 75
		L = lQ
		N = cA
		goto h
	}
	lS = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < lS {
		goto aj
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = lT
	if lT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aj:
	gI = 0
	Gp = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[226])))
	cB = Fn6276(m, Gq, gI, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	if cB == 0 {
		B = 1
		C = 76
		D = gI
		goto e
	}
	lU = 0
	lV = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[207])))
	Gs = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[226])))
	Gt = m.Env.PyDict_SetItem(m, Gr, Gs, cB)
	a = m.M
	if !(lU <= Gt) {
		K = 76
		L = lU
		N = cB
		goto h
	}
	lW = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < lW {
		goto ak
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = lX
	if lX != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
ak:
	gJ = 0
	Gu = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[227])))
	cC = Fn6276(m, Gv, gJ, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cC
	if cC == 0 {
		B = 1
		C = 77
		D = gJ
		goto e
	}
	lY = 0
	lZ = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[207])))
	Gx = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[227])))
	Gy = m.Env.PyDict_SetItem(m, Gw, Gx, cC)
	a = m.M
	if !(lY <= Gy) {
		K = 77
		L = lY
		N = cC
		goto h
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < l1 {
		goto al
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = l2
	if l2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
al:
	gK = 0
	Gz = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[228])))
	cD = Fn6276(m, GA, gK, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cD
	if cD == 0 {
		B = 1
		C = 78
		D = gK
		goto e
	}
	l3 = 0
	l4 = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[207])))
	GC = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[228])))
	GD = m.Env.PyDict_SetItem(m, GB, GC, cD)
	a = m.M
	if !(l3 <= GD) {
		K = 78
		L = l3
		N = cD
		goto h
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < l5 {
		goto am
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = l6
	if l6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
am:
	gL = 0
	GE = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(GE)+uint32(_consts[229])))
	cE = Fn6276(m, GF, gL, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cE
	if cE == 0 {
		B = 1
		C = 79
		D = gL
		goto e
	}
	l7 = 0
	l8 = m.G1
	GG = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[207])))
	GH = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[230])))
	GI = m.Env.PyDict_SetItem(m, GG, GH, cE)
	a = m.M
	if !(l7 <= GI) {
		K = 79
		L = l7
		N = cE
		goto h
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < l9 {
		goto an
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = ma
	if ma != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
an:
	mb = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = GJ
	au = 1
	GK = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[232])))
	br = Fn6276(m, GK, b+96, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = br
	if br == 0 {
		aq = au
		ar = 80
		goto i
	}
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gM
	GL = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(GL)+uint32(_consts[231])))
	gN = Fn6277(m, br, mc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gN
	md = 80
	if gN == gM {
		bn = gM
		bo = md
		bp = br
		goto m
	}
	me = 0
	GM = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[207])))
	GO = m.Env.PyDict_SetItem(m, GN, mc, gN)
	a = m.M
	if GO < me {
		bn = me
		bo = md
		bp = br
		goto m
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	mf = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < mf {
		goto ao
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = mg
	if mg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
ao:
	mh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mi {
		goto ap
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mj
	if mj != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ap:
	O = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = GP
	GQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = GQ
	GR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = GR
	GS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = GS
	GT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = GT
	GU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = GU
	GV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = GV
	GW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = GW
	GX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = GX
	GY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = GY
	GZ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = GZ
	Ha = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Ha
	Hb = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Hb
	Hc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Hc
	Hd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Hd
	He = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = He
	Hf = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Hf
	Hg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Hg
	dr = Fn6278(m, b+96, 18)
	a = m.M
	if dr != 0 {
		goto fh
	}
	B = au
	C = 84
	D = mh
	goto e
m:
	u = bn
	v = bo
	w = 0
	x = bp
	goto c
fh:
	mk = 0
	ml = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[207])))
	Hi = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[251])))
	Hj = m.Env.PyDict_SetItem(m, Hh, Hi, dr)
	a = m.M
	if !(mk <= Hj) {
		K = 84
		L = mk
		N = dr
		goto h
	}
	mm = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < mm {
		goto aq
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = mn
	if mn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aq:
	mo = 0
	gP = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[207])))
	Hl = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[252])))
	Hm = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[253])))
	Hn = m.Env.PyDict_SetItem(m, Hk, Hl, Hm)
	a = m.M
	if !(mo <= Hn) {
		B = au
		C = 92
		D = mo
		goto e
	}
	mp = 0
	gQ = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[207])))
	Hp = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[254])))
	Hq = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[255])))
	Hr = m.Env.PyDict_SetItem(m, Ho, Hp, Hq)
	a = m.M
	if !(mp <= Hr) {
		B = au
		C = 93
		D = mp
		goto e
	}
	mq = 0
	gR = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[207])))
	Ht = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[256])))
	Hu = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[257])))
	Hv = m.Env.PyDict_SetItem(m, Hs, Ht, Hu)
	a = m.M
	if !(mq <= Hv) {
		B = au
		C = 95
		D = mq
		goto e
	}
	mr = 0
	gS = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[207])))
	Hx = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[258])))
	Hy = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[259])))
	Hz = m.Env.PyDict_SetItem(m, Hw, Hx, Hy)
	a = m.M
	if !(mr <= Hz) {
		B = au
		C = 98
		D = mr
		goto e
	}
	ms = 0
	gT = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[207])))
	HB = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[260])))
	HC = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[261])))
	HD = m.Env.PyDict_SetItem(m, HA, HB, HC)
	a = m.M
	if !(ms <= HD) {
		B = au
		C = 99
		D = ms
		goto e
	}
	fz = 0
	gU = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[207])))
	HF = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[262])))
	HG = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[263])))
	HH = m.Env.PyDict_SetItem(m, HE, HF, HG)
	a = m.M
	if fz <= HH {
		goto fi
	}
	mv = 100
	mw = 0
fj:
	mx = 0
	j = au
	k = mx
	l = fz
	n = mv
	o = mw
	p = mx
	goto b
fk:
	HL = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[264])))
	HM = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(HM)+72))
	if mz == 0 {
		goto fl
	}
	HN = m.T0[mz].(func(*base.Module, int32, int32) int32)(m, bs, my)
	a = m.M
	aU = HN
fm:
	if aU != 0 {
		goto fn
	}
	j = au
	k = bs
	l = fz
	n = fA
	o = aC
	p = 0
	goto b
fi:
	HI = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[207])))
	mt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mt {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = mt + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	mu = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mu {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = mu + 1
fp:
	fA = 104
	HJ = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[224])))
	bs = Fn6279(m, HK)
	a = m.M
	if bs != 0 {
		goto fk
	}
	mv = fA
	mw = aC
	goto fj
fl:
	HO = m.Env.PyObject_GetAttr(m, bs, my)
	a = m.M
	aU = HO
	goto fm
fn:
	mA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < mA {
		goto ar
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = mB
	if mB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ar:
	HP = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[265])))
	HQ = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	mD = *(*int32)(unsafe.Add(a, uint32(HQ)+72))
	if mD == 0 {
		goto fq
	}
	HR = m.T0[mD].(func(*base.Module, int32, int32) int32)(m, aU, mC)
	a = m.M
	ds = HR
fr:
	if ds != 0 {
		goto fs
	}
	j = au
	k = 0
	l = fz
	n = fA
	o = aC
	p = aU
	goto b
fq:
	HS = m.Env.PyObject_GetAttr(m, aU, mC)
	a = m.M
	ds = HS
	goto fr
fs:
	mE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < mE {
		goto as
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = mF
	if mF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
as:
	HT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = HT
	HU = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ds
	mG = 0
	fB = m.Env.PyObject_VectorcallMethod(m, HV, b+96, int32(-2147483646), mG)
	a = m.M
	HW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn6265(m, HW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < mH {
		goto at
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = mI
	if mI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
at:
	mJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mJ {
		goto au
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mK
	if mK != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
au:
	if fB == 0 {
		aq = au
		ar = fA
		goto i
	}
	mL = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < mL {
		goto av
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = mM
	if mM != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
av:
	fC = 0
	bt = m.Env.PyDict_New(m)
	a = m.M
	if bt == fC {
		bl = fC
		bm = fC
		goto p
	}
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fD
	HX = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[224])))
	bu = Fn6279(m, HY)
	a = m.M
	if bu != 0 {
		goto ft
	}
	bl = 0
	bm = fD
p:
	Ew = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[219])))
	aby = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[219]))) = aby
	Ex = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < Ex {
		goto aw
	}
	Ey = Ex + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = Ey
	if Ey != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ki)
	a = m.M
aw:
	kj = bl
	kk = fC
	kl = 108
	km = bm
	kn = 0
	ko = bt
fu:
	if ko == 0 {
		j = 1
		k = kj
		l = kk
		n = kl
		o = km
		p = kn
		goto b
	}
	d = kj
	e = kk
	f = kl
	g = km
	h = kn
	i = ko
	goto a
ft:
	HZ = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[264])))
	H0 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	mO = *(*int32)(unsafe.Add(a, uint32(H0)+72))
	if mO == 0 {
		goto fv
	}
	H1 = m.T0[mO].(func(*base.Module, int32, int32) int32)(m, bu, mN)
	a = m.M
	gV = H1
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gV
	if gV == 0 {
		bl = bu
		bm = fD
		goto p
	}
	mP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < mP {
		goto ax
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = mQ
	if mQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ax:
	H3 = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[265])))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H4 = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(H4)+72))
	if mS == 0 {
		goto fx
	}
	H5 = m.T0[mS].(func(*base.Module, int32, int32) int32)(m, gW, mR)
	a = m.M
	bv = H5
fy:
	mT = 0
	if bv == mT {
		bl = mT
		bm = fD
		goto p
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	mU = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < mU {
		goto ay
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = mV
	if mV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
ay:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gY
	H7 = m.G5
	if bv != H7 {
		goto fz
	}
	mW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = mW + 20412
	H8 = m.G4
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)))
	Ia = m.Env.PyErr_Format(m, H9, mW+95018, b)
	a = m.M
	Ib = m.G5
	bl = Ib
	bm = gY
	goto p
fv:
	H2 = m.Env.PyObject_GetAttr(m, bu, mN)
	a = m.M
	gV = H2
	goto fw
fx:
	H6 = m.Env.PyObject_GetAttr(m, gW, mR)
	a = m.M
	bv = H6
	goto fy
fz:
	Ic = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[267])))
	mX = Fn6280(m, bv, Id, b+80, b+76)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mX
	if mX == 0 {
		bl = bv
		bm = gY
		goto p
	}
	mY = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mY {
		goto az
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mZ
	if mZ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
az:
	Ie = *(*int32)(unsafe.Add(a, uint32(b)+76))
	If = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gZ = 0
G:
	m0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = m0
	Ig = Fn6281(m, cF, If, b+88, m0, b+84, Ie)
	a = m.M
	switch Ig + 1 {
	case 0:
		bl = gZ
		bm = cF
		goto p
	case 1:
		goto fA
	default:
	}
	m1 = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[219])))
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[219]))) = g1
	m2 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < m2 {
		dU = g1
		goto aA
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = m3
	if m3 != 0 {
		dU = g1
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
	Ih = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[219])))
	dU = Ii
aA:
	m4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = m4
	Ij = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[268])))
	Ik = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	m6 = *(*int32)(unsafe.Add(a, uint32(Ik)+72))
	if m6 == m4 {
		goto fB
	}
	Il = m.T0[m6].(func(*base.Module, int32, int32) int32)(m, dU, m5)
	a = m.M
	fE = Il
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fE
	if fE == 0 {
		bl = gZ
		bm = cF
		goto p
	}
	In = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[219])))
	Ip = m.Env.PyDict_SetItem(m, bt, Io, fE)
	a = m.M
	if Ip != 0 {
		bl = gZ
		bm = cF
		goto p
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m7 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < m7 {
		goto G
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = m8
	if m8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
	goto G
fA:
	m9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < m9 {
		goto aB
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = na
	if na != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
aB:
	nb = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[219])))
	Iq = m.G5
	*(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[219]))) = Iq
	nc = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < nc {
		goto aC
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = nd
	if nd != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
aC:
	ne = 0
	nf = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[207])))
	Is = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[250])))
	It = m.Env.PyDict_SetItem(m, Ir, Is, bt)
	a = m.M
	if ne <= It {
		goto fD
	}
	K = 108
	L = ne
	N = bt
	goto h
fB:
	Im = m.Env.PyObject_GetAttr(m, dU, m5)
	a = m.M
	fE = Im
	goto fC
fD:
	ng = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ng {
		goto aD
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = nh
	if nh != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aD:
	ni = 0
	fF = 1
	g4 = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[207])))
	Iv = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[269])))
	Iw = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[270])))
	Ix = m.Env.PyDict_SetItem(m, Iu, Iv, Iw)
	a = m.M
	if !(ni <= Ix) {
		B = fF
		C = 111
		D = ni
		goto e
	}
	nj = 0
	g5 = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[207])))
	Iz = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[271])))
	IA = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[272])))
	IB = m.Env.PyDict_SetItem(m, Iy, Iz, IA)
	a = m.M
	if !(nj <= IB) {
		B = fF
		C = 112
		D = nj
		goto e
	}
	nk = 0
	g6 = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[207])))
	ID = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[273])))
	IE = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[272])))
	IF = m.Env.PyDict_SetItem(m, IC, ID, IE)
	a = m.M
	if !(nk <= IF) {
		B = fF
		C = 119
		D = nk
		goto e
	}
	g7 = 0
	g8 = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[207])))
	IH = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[274])))
	II = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[275])))
	IJ = m.Env.PyDict_SetItem(m, IG, IH, II)
	a = m.M
	if !(g7 <= IJ) {
		B = fF
		C = 123
		D = g7
		goto e
	}
	IK = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[226])))
	dV = Fn6279(m, IL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dV
	if dV == 0 {
		as = 1
		P = b
		at = 151
		goto k
	}
	IM = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[276])))
	IN = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(IN)+72))
	if nm == 0 {
		goto fE
	}
	IO = m.T0[nm].(func(*base.Module, int32, int32) int32)(m, dV, nl)
	a = m.M
	dt = IO
fF:
	g9 = 1
	if dt != 0 {
		goto fG
	}
	Et = 0
	Eu = g7
fH:
	Ev = 0
	j = g9
	k = Et
	l = Ev
	n = 151
	o = Eu
	p = Ev
	goto b
fE:
	IP = m.Env.PyObject_GetAttr(m, dV, nl)
	a = m.M
	dt = IP
	goto fF
fG:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nn = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < nn {
		goto aE
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = no
	if no != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
aE:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fG
	IQ = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = IR
	bw = Fn6282(m, dt, b+100, -2147483647, fG)
	a = m.M
	np = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < np {
		goto aF
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = nq
	if nq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
aF:
	if bw == 0 {
		Et = fG
		Eu = 0
		goto fH
	}
	IS = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[278])))
	IT = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ns = *(*int32)(unsafe.Add(a, uint32(IT)+72))
	if ns == 0 {
		goto fI
	}
	IU = m.T0[ns].(func(*base.Module, int32, int32) int32)(m, bw, nr)
	a = m.M
	cG = IU
fJ:
	if cG != 0 {
		goto fK
	}
	K = 151
	L = 0
	N = bw
	goto h
fI:
	IV = m.Env.PyObject_GetAttr(m, bw, nr)
	a = m.M
	cG = IV
	goto fJ
fK:
	nt = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < nt {
		goto aG
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = nu
	if nu != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aG:
	nv = 0
	nw = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[207])))
	IX = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[279])))
	IY = m.Env.PyDict_SetItem(m, IW, IX, cG)
	a = m.M
	if !(nv <= IY) {
		aG = g9
		aH = cG
		aI = 151
		aJ = nv
		goto l
	}
	nx = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < nx {
		goto aH
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = ny
	if ny != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aH:
	IZ = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[226])))
	bx = Fn6279(m, I0)
	a = m.M
	if bx == 0 {
		aq = g9
		ar = 152
		goto i
	}
	I1 = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[276])))
	I2 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	nA = *(*int32)(unsafe.Add(a, uint32(I2)+72))
	if nA == 0 {
		goto fL
	}
	I3 = m.T0[nA].(func(*base.Module, int32, int32) int32)(m, bx, nz)
	a = m.M
	hb = I3
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hb
	if hb != 0 {
		goto fN
	}
	f0 = 1
	f1 = 0
	f2 = 152
	f3 = bx
H:
	Es = 0
	cp = f0
	cq = f1
	cr = Es
	cs = f2
	ct = f3
	cu = Es
	goto t
fL:
	I4 = m.Env.PyObject_GetAttr(m, bx, nz)
	a = m.M
	hb = I4
	goto fM
fN:
	nB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < nB {
		goto aI
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = nC
	if nC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aI:
	nD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nD
	I5 = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I6
	I7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	by = Fn6282(m, I7, b+100, -2147483647, nD)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nE = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < nE {
		goto aJ
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = nF
	if nF != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if by == 0 {
		as = 1
		P = b
		at = 152
		goto k
	}
	I8 = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[281])))
	I9 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(I9)+72))
	if nH == 0 {
		goto fO
	}
	Ja = m.T0[nH].(func(*base.Module, int32, int32) int32)(m, by, nG)
	a = m.M
	hd = Ja
fP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hd
	if hd != 0 {
		goto fQ
	}
	j9 = 1
	ka = by
	kb = 152
aK:
	D3 = 0
	f7 = j9
	f8 = b
	f9 = ka
	ga = D3
	gb = kb
	gc = D3
	goto eH
fO:
	Jb = m.Env.PyObject_GetAttr(m, by, nG)
	a = m.M
	hd = Jb
	goto fP
aL:
	kh = 0
	j = cH
	k = Er
	l = kh
	n = 159
	o = kh
	p = kh
	goto b
u:
	aG = ff
	aH = fg
	aI = fh
	aJ = 0
	goto l
I:
	kg = 0
	j = hs
	k = kf
	l = kg
	n = 187
	o = kg
	p = kg
	goto b
v:
	Eq = 0
	aG = fd
	aH = Eq
	aI = fe
	aJ = Eq
	goto l
J:
	d = aD
	e = ke
	f = oN
	g = av
	h = 0
	i = aV
	goto a
aM:
	d = aD
	e = Ep
	f = 201
	g = av
	h = 0
	i = aV
	goto a
aN:
	Eo = 0
	j = dw
	k = Em
	l = Eo
	n = 224
	o = En
	p = Eo
	goto b
aO:
	El = 0
	j = dw
	k = Ej
	l = El
	n = 244
	o = Ek
	p = El
	goto b
K:
	Ej = kd
	Ek = aK
	goto aO
aP:
	Ei = 0
	j = dw
	k = Eg
	l = Ei
	n = 258
	o = Eh
	p = Ei
	goto b
L:
	Eg = kc
	Eh = aL
	goto aP
aQ:
	Ef = 0
	d = Ef
	e = 0
	f = 265
	g = Ed
	h = Ef
	i = Ee
	goto a
aR:
	d = q
	e = Eb
	f = 265
	g = Ec
	h = 0
	i = r
	goto a
aS:
	Eb = Ea
	Ec = S
	goto aR
n:
	d = q
	e = bj
	f = bk
	g = s
	h = 0
	i = r
	goto a
aT:
	d = q
	e = D9
	f = hO
	g = s
	h = bF
	i = r
	goto a
g:
	u = q
	v = J
	w = s
	x = r
	goto c
aU:
	D8 = 0
	j = aW
	k = D6
	l = D8
	n = 856
	o = D7
	p = D8
	goto b
d:
	D5 = 0
	j = y
	k = c
	l = D5
	n = z
	o = D5
	p = A
	goto b
f:
	D4 = 0
	d = E
	e = D4
	f = F
	g = D4
	h = G
	i = H
	goto a
fQ:
	nI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < nI {
		goto aV
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = nJ
	if nJ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aV:
	nK = 0
	cH = 1
	nL = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[207])))
	Jd = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[282])))
	Je = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Jf = m.Env.PyDict_SetItem(m, Jc, Jd, Je)
	a = m.M
	if !(nK <= Jf) {
		B = cH
		C = 152
		D = nK
		goto e
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nM = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < nM {
		goto aW
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = nN
	if nN != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
aW:
	nO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nO
	Jg = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[226])))
	bz = Fn6279(m, Jh)
	a = m.M
	if bz == 0 {
		B = cH
		C = 159
		D = nO
		goto e
	}
	Ji = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[276])))
	Jj = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(Jj)+72))
	if nQ == 0 {
		goto fR
	}
	Jk = m.T0[nQ].(func(*base.Module, int32, int32) int32)(m, bz, nP)
	a = m.M
	du = Jk
fS:
	if du != 0 {
		goto fT
	}
	K = 159
	L = 0
	N = bz
	goto h
fR:
	Jl = m.Env.PyObject_GetAttr(m, bz, nP)
	a = m.M
	du = Jl
	goto fS
fT:
	nR = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < nR {
		goto aX
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = nS
	if nS != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aX:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hf
	Jm = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Jn
	nT = Fn6282(m, du, b+100, -2147483647, hf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < nU {
		hg = nT
		goto fU
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = nV
	if nV != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
fV:
	Jo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hg = Jo
fU:
	if hg == 0 {
		Er = hf
		goto aL
	}
	nW = 0
	nX = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[207])))
	Jq = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[284])))
	Jr = m.Env.PyDict_SetItem(m, Jp, Jq, hg)
	a = m.M
	if Jr < nW {
		Er = nW
		goto aL
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nY = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < nY {
		goto aY
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = nZ
	if nZ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
aY:
	n0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n0
	fH = 166
	Js = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[226])))
	bA = Fn6279(m, Jt)
	a = m.M
	if bA == n0 {
		aq = cH
		ar = fH
		goto i
	}
	Ju = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[276])))
	Jv = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	n2 = *(*int32)(unsafe.Add(a, uint32(Jv)+72))
	if n2 == 0 {
		goto fW
	}
	Jw = m.T0[n2].(func(*base.Module, int32, int32) int32)(m, bA, n1)
	a = m.M
	dv = Jw
fX:
	if dv == 0 {
		ff = cH
		fg = bA
		fh = fH
		goto u
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < n3 {
		goto aZ
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = n4
	if n4 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aZ:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hi
	Jy = m.G1
	Jz = *(*int32)(unsafe.Add(a, uint32(Jy)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Jz
	n5 = Fn6282(m, dv, b+100, -2147483647, hi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n5
	n6 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < n6 {
		hj = n5
		goto fY
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = n7
	if n7 != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
fZ:
	JA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hj = JA
fY:
	if hj == 0 {
		ff = cH
		fg = hi
		fh = fH
		goto u
	}
	dW = 0
	n8 = m.G1
	JB = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[207])))
	JC = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[286])))
	JD = m.Env.PyDict_SetItem(m, JB, JC, hj)
	a = m.M
	if JD < dW {
		j = cH
		k = dW
		l = dW
		n = fH
		o = dW
		p = dW
		goto b
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	n9 = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < n9 {
		goto a0
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = oa
	if oa != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
a0:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hl
	hm = m.Env.PySet_New(m, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hm
	if hm != 0 {
		goto f0
	}
	as = 1
	P = b
	at = 170
	goto k
fW:
	Jx = m.Env.PyObject_GetAttr(m, bA, n1)
	a = m.M
	dv = Jx
	goto fX
f0:
	fI = 170
	fJ = 1
	JE = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[287])))
	JG = m.Env.PySet_Add(m, hm, JF)
	a = m.M
	if JG < 0 {
		ff = fJ
		fg = hl
		fh = fI
		goto u
	}
	JH = m.G1
	ob = 0
	JI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	JJ = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[288])))
	JK = m.Env.PySet_Add(m, JI, JJ)
	a = m.M
	if JK < ob {
		ff = fJ
		fg = ob
		fh = fI
		goto u
	}
	JL = m.G1
	oc = 0
	JM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	JN = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[289])))
	JO = m.Env.PySet_Add(m, JM, JN)
	a = m.M
	if JO < oc {
		ff = fJ
		fg = oc
		fh = fI
		goto u
	}
	dX = 0
	od = m.G1
	JP = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[207])))
	JQ = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[290])))
	JR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	JS = m.Env.PyDict_SetItem(m, JP, JQ, JR)
	a = m.M
	if JS < dX {
		j = fJ
		k = dX
		l = dX
		n = fI
		o = dX
		p = dX
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	oe = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < oe {
		goto a1
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = of
	if of != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
a1:
	og = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = og
	dY = m.G1
	JT = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[291])))
	JU = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[292])))
	JV = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[207])))
	JW = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[293])))
	ho = Fn6283(m, dY+729120, og, JT, JU, JV, JW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ho
	if ho == 0 {
		as = 1
		P = b
		at = 173
		goto k
	}
	JX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ho)
	a = m.M
	JY = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hp = *(*int32)(unsafe.Add(a, uint32(JY)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(oh)+64)) = hp
	oi = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < oi {
		oj = oh
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(hp))) = oi + 1
	JZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	oj = JZ
f1:
	ok = 0
	ol = m.G1
	J0 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[207])))
	J1 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[291])))
	J2 = m.Env.PyDict_SetItem(m, J0, J1, oj)
	a = m.M
	if !(ok <= J2) {
		B = 1
		C = 173
		D = ok
		goto e
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	om = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < om {
		goto a2
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = on
	if on != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
a2:
	oo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oo
	hr = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hr
	if hr == 0 {
		as = 1
		P = b
		at = 187
		goto k
	}
	hs = 1
	op = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[295])))
	J4 = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[296])))
	J5 = m.Env.PyDict_SetItem(m, hr, J3, J4)
	a = m.M
	if J5 < 0 {
		kf = oo
		goto I
	}
	oq = m.G1
	or = 0
	J6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J7 = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[297])))
	J8 = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[296])))
	J9 = m.Env.PyDict_SetItem(m, J6, J7, J8)
	a = m.M
	if J9 < or {
		kf = or
		goto I
	}
	ht = 0
	dZ = m.G1
	Ka = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[298])))
	Kb = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[292])))
	Kc = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[207])))
	Kd = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[299])))
	bB = Fn6283(m, dZ+729136, ht, Ka, Kb, Kc, Kd)
	a = m.M
	if bB == ht {
		kf = ht
		goto I
	}
	Ke = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(bB)+76)) = hu
	os = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < os {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(hu))) = os + 1
	hv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ot = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < ot {
		goto M
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = ou
	if ou != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
M:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hw
	ov = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[207])))
	Kg = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[298])))
	Kh = m.Env.PyDict_SetItem(m, Kf, Kg, bB)
	a = m.M
	if !(hw <= Kh) {
		K = 187
		L = hw
		N = bB
		goto h
	}
	ow = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ow {
		goto a3
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ox
	if ox != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
a3:
	Ki = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[221])))
	bC = Fn6279(m, Kj)
	a = m.M
	if bC == 0 {
		aq = hs
		ar = 195
		goto i
	}
	Kk = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[300])))
	Kl = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	oz = *(*int32)(unsafe.Add(a, uint32(Kl)+72))
	if oz == 0 {
		goto f2
	}
	Km = m.T0[oz].(func(*base.Module, int32, int32) int32)(m, bC, oy)
	a = m.M
	hx = Km
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hx
	if hx != 0 {
		goto f4
	}
	K = 195
	L = 0
	N = bC
	goto h
f2:
	Kn = m.Env.PyObject_GetAttr(m, bC, oy)
	a = m.M
	hx = Kn
	goto f3
f4:
	oA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < oA {
		goto a4
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = oB
	if oB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
a4:
	Ko = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(Ko)+uint32(_consts[301])))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Kp = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	oD = *(*int32)(unsafe.Add(a, uint32(Kp)+72))
	if oD == 0 {
		goto f5
	}
	Kq = m.T0[oD].(func(*base.Module, int32, int32) int32)(m, hy, oC)
	a = m.M
	cI = Kq
f6:
	if cI != 0 {
		goto f7
	}
	fd = hs
	fe = 195
	goto v
f5:
	Kr = m.Env.PyObject_GetAttr(m, hy, oC)
	a = m.M
	cI = Kr
	goto f6
f7:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	oE = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < oE {
		goto a5
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = oF
	if oF != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
a5:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	oG = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oG
	oH = 195
	if oG == fK {
		bn = fK
		bo = oH
		bp = cI
		goto m
	}
	oI = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < oI {
		goto a6
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = oJ
	if oJ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
a6:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	oK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < oK {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = oK + 1
f8:
	av = Fn6284(m, cJ)
	a = m.M
	if av == 0 {
		bn = fK
		bo = oH
		bp = cJ
		goto m
	}
	oL = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < oL {
		goto a7
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = oM
	if oM != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
a7:
	dw = 1
	aV = Fn6285(m, av)
	a = m.M
	if aV == 0 {
		aG = dw
		aH = 0
		aI = 195
		aJ = av
		goto l
	}
	oN = 195
	oO = 0
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[302])))
	Ks = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[292])))
	aD = Fn6286(m, aV, av, oQ, oQ, Ks, oO)
	a = m.M
	if aD == 0 {
		u = oO
		v = oN
		w = av
		x = aV
		goto c
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if av == hA {
		fL = hA
		goto f9
	}
	oR = 0
	Kt = m.G1
	Ku = m.Env.PyDict_SetItemString(m, aD, Kt+76538, hA)
	a = m.M
	if Ku < oR {
		ke = oR
		goto J
	}
	Kv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fL = Kv
f9:
	oS = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < oS {
		goto a8
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = oT
	if oT != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
a8:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fM
	d0 = m.G1
	Kw = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[303])))
	Kx = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[292])))
	Ky = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[207])))
	Kz = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[304])))
	hB = Fn6283(m, d0+729152, fM, Kw, Kx, Ky, Kz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hB
	if hB == fM {
		Ep = fM
		goto aM
	}
	KA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hB)
	a = m.M
	KB = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	KC = m.G9
	KD = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[305])))
	oV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if KB != KC {
		goto ga
	}
	KE = m.Env.PyDict_SetItem(m, aD, oU, oV)
	a = m.M
	oW = KE
gb:
	oX = 0
	if oW < oX {
		Ep = oX
		goto aM
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	oY = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < oY {
		goto a9
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = oZ
	if oZ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
a9:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hD
	KG = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[302])))
	hE = Fn6287(m, aV, KH, av, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hE
	if hE == hD {
		ke = hD
		goto J
	}
	KI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hE)
	a = m.M
	o0 = 0
	o1 = m.G1
	KJ = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[207])))
	KK = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[302])))
	KL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	KM = m.Env.PyDict_SetItem(m, KJ, KK, KL)
	a = m.M
	if KM < o0 {
		ke = o0
		goto J
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o2 = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < o2 {
		goto ba
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = o3
	if o3 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	o4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < o4 {
		goto bb
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = o5
	if o5 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bb:
	o6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < o6 {
		goto bc
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = o7
	if o7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bc:
	o8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < o8 {
		goto bd
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = o9
	if o9 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bd:
	pa = 0
	d1 = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[306])))
	KO = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[292])))
	KP = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[207])))
	KQ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[307])))
	cK = Fn6283(m, d1+729168, pa, KN, KO, KP, KQ)
	a = m.M
	if cK != 0 {
		goto gc
	}
	Em = pa
	En = 0
	goto aN
ga:
	KF = m.Env.PyObject_SetItem(m, aD, oU, oV)
	a = m.M
	oW = KF
	goto gb
gc:
	KR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cK)
	a = m.M
	pb = 0
	pc = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[207])))
	KT = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[306])))
	KU = m.Env.PyDict_SetItem(m, KS, KT, cK)
	a = m.M
	if !(pb <= KU) {
		Em = pb
		En = cK
		goto aN
	}
	pd = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < pd {
		goto be
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = pe
	if pe != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
be:
	pf = 0
	d2 = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[308])))
	KW = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[292])))
	KX = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[207])))
	KY = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[309])))
	aK = Fn6283(m, d2+729184, pf, KV, KW, KX, KY)
	a = m.M
	if aK == 0 {
		Ej = pf
		Ek = 0
		goto aO
	}
	KZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	fN = 0
	K0 = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[310])))
	pg = m.Env.PyObject_CallObject(m, K1, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+56)) = pg
	if pg == fN {
		kd = fN
		goto K
	}
	K2 = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(K2)+uint32(_consts[302])))
	ph = Fn6279(m, K3)
	a = m.M
	if ph == 0 {
		kd = fN
		goto K
	}
	K4 = *(*int32)(unsafe.Add(a, uint32(aK)+56))
	*(*int32)(unsafe.Add(a, uint32(K4)+8)) = ph
	K5 = m.G2
	*(*int32)(unsafe.Add(a, uint32(aK)+72)) = K5 + 3380
	pi = 0
	pj = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[207])))
	K7 = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[308])))
	K8 = m.Env.PyDict_SetItem(m, K6, K7, aK)
	a = m.M
	if K8 < pi {
		kd = pi
		goto K
	}
	pk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < pk {
		goto bf
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = pl
	if pl != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bf:
	pm = 0
	d3 = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[311])))
	La = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[292])))
	Lb = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[207])))
	Lc = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[312])))
	aL = Fn6283(m, d3+729200, pm, K9, La, Lb, Lc)
	a = m.M
	if aL == 0 {
		Eg = pm
		Eh = 0
		goto aP
	}
	Ld = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	fO = 0
	Le = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[310])))
	pn = m.Env.PyObject_CallObject(m, Lf, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+56)) = pn
	if pn == fO {
		kc = fO
		goto L
	}
	Lg = m.G1
	Lh = *(*int32)(unsafe.Add(a, uint32(Lg)+uint32(_consts[302])))
	po = Fn6279(m, Lh)
	a = m.M
	if po == 0 {
		kc = fO
		goto L
	}
	Li = *(*int32)(unsafe.Add(a, uint32(aL)+56))
	*(*int32)(unsafe.Add(a, uint32(Li)+8)) = po
	Lj = m.G2
	*(*int32)(unsafe.Add(a, uint32(aL)+72)) = Lj + 3381
	pp = 0
	pq = m.G1
	Lk = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[207])))
	Ll = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[311])))
	Lm = m.Env.PyDict_SetItem(m, Lk, Ll, aL)
	a = m.M
	if Lm < pp {
		kc = pp
		goto L
	}
	pr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < pr {
		goto bg
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ps
	if ps != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bg:
	pt = 0
	Ln = m.G1
	Lo = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[225])))
	bD = Fn6279(m, Lo)
	a = m.M
	if bD == 0 {
		hG = 0
		j = dw
		k = pt
		l = hG
		n = 265
		o = hG
		p = hG
		goto b
	}
	Lp = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(Lp)+uint32(_consts[313])))
	Lq = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	pv = *(*int32)(unsafe.Add(a, uint32(Lq)+72))
	if pv == 0 {
		goto gd
	}
	Lr = m.T0[pv].(func(*base.Module, int32, int32) int32)(m, bD, pu)
	a = m.M
	cL = Lr
ge:
	if cL != 0 {
		goto gf
	}
	pw = 0
	j = dw
	k = pt
	l = pw
	n = 265
	o = bD
	p = pw
	goto b
gd:
	Ls = m.Env.PyObject_GetAttr(m, bD, pu)
	a = m.M
	cL = Ls
	goto ge
gf:
	px = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < px {
		goto bh
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = py
	if py != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cL
	S = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if S == 0 {
		Ed = 0
		Ee = cL
		goto aQ
	}
	pz = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < pz {
		goto bi
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = pA
	if pA != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
bi:
	pB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < pB {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = pB + 1
gg:
	q = Fn6284(m, S)
	a = m.M
	if q == 0 {
		Ed = S
		Ee = S
		goto aQ
	}
	pC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < pC {
		goto bj
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = pD
	if pD != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bj:
	aW = 1
	r = Fn6285(m, q)
	a = m.M
	if r == 0 {
		pE = 0
		j = aW
		k = q
		l = pE
		n = 265
		o = S
		p = pE
		goto b
	}
	hH = 0
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[233])))
	Lt = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[292])))
	hI = Fn6286(m, r, q, pG, pG, Lt, hH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hI
	if hI == hH {
		Ea = hH
		goto aS
	}
	if q == S {
		goto gh
	}
	pH = 0
	Lu = m.G1
	Lv = m.Env.PyDict_SetItemString(m, hI, Lu+76538, S)
	a = m.M
	if Lv < pH {
		Ea = pH
		goto aS
	}
gh:
	pI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < pI {
		goto bk
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = pJ
	if pJ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bk:
	pK = 0
	s = m.Env.PyList_New(m, pK)
	a = m.M
	if s == 0 {
		Eb = pK
		Ec = 0
		goto aR
	}
	pL = 274
	hJ = 0
	d4 = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[314])))
	Lx = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[292])))
	Ly = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[207])))
	Lz = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[315])))
	aX = Fn6283(m, d4+729216, hJ, Lw, Lx, Ly, Lz)
	a = m.M
	if aX == hJ {
		bj = hJ
		bk = pL
		goto n
	}
	LA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	LB = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(aX)+64)) = hK
	pM = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < pM {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = pM + 1
gi:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	LC = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	LD = m.G9
	LE = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(LE)+uint32(_consts[317])))
	if LC != LD {
		goto gj
	}
	LF = m.Env.PyDict_SetItem(m, hL, pN, aX)
	a = m.M
	pO = LF
gk:
	pP = 0
	if pP <= pO {
		goto gl
	}
	d = q
	e = pP
	f = pL
	g = s
	h = aX
	i = r
	goto a
gj:
	LG = m.Env.PyObject_SetItem(m, hL, pN, aX)
	a = m.M
	pO = LG
	goto gk
gl:
	pQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < pQ {
		goto bl
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = pR
	if pR != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bl:
	pS = 305
	hM = 0
	d5 = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[318])))
	LI = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[292])))
	LJ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[207])))
	LK = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[319])))
	bE = Fn6283(m, d5+729232, hM, LH, LI, LJ, LK)
	a = m.M
	if bE == hM {
		bj = hM
		bk = pS
		goto n
	}
	LL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	LM = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	LN = m.G9
	LO = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(LO)+uint32(_consts[320])))
	if LM != LN {
		goto gm
	}
	LP = m.Env.PyDict_SetItem(m, hN, pT, bE)
	a = m.M
	pU = LP
gn:
	pV = 0
	if pV <= pU {
		goto gp
	}
	d = q
	e = pV
	f = pS
	g = s
	h = bE
	i = r
	goto a
gm:
	LQ = m.Env.PyObject_SetItem(m, hN, pT, bE)
	a = m.M
	pU = LQ
	goto gn
gp:
	pW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < pW {
		goto bm
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = pX
	if pX != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bm:
	hO = 338
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		pY = 0
		d = q
		e = pY
		f = hO
		g = s
		h = pY
		i = r
		goto a
	}
	pZ = 0
	LR = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(LR)+uint32(_consts[321])))
	LT = m.G5
	LU = m.Env.PyDict_SetItem(m, bF, LS, LT)
	a = m.M
	if LU < pZ {
		D9 = pZ
		goto aT
	}
	hP = 0
	d6 = m.G1
	LV = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[322])))
	LW = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[292])))
	LX = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[207])))
	LY = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[323])))
	aY = Fn6283(m, d6+729248, hP, LV, LW, LX, LY)
	a = m.M
	if aY == hP {
		D9 = hP
		goto aT
	}
	LZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+68)) = bF
	d7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d7 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d7 + 1
	if d7 == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d7
	if d7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
N:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L0 = *(*int32)(unsafe.Add(a, uint32(hQ)+4))
	L3 = m.G9
	L4 = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(L4)+uint32(_consts[324])))
	if L0 != L3 {
		goto gq
	}
	L6 = m.Env.PyDict_SetItem(m, hQ, p0, aY)
	a = m.M
	p1 = L6
gr:
	if 0 <= p1 {
		goto gs
	}
	d = q
	e = aY
	f = hO
	g = s
	h = 0
	i = r
	goto a
gq:
	Ma = m.Env.PyObject_SetItem(m, hQ, p0, aY)
	a = m.M
	p1 = Ma
	goto gr
gs:
	p2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < p2 {
		goto bn
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = p3
	if p3 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bn:
	p4 = 420
	hR = 0
	d8 = m.G1
	Mb = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[325])))
	Mc = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[292])))
	Md = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[207])))
	Me = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[326])))
	bG = Fn6283(m, d8+729264, hR, Mb, Mc, Md, Me)
	a = m.M
	if bG == hR {
		bj = hR
		bk = p4
		goto n
	}
	Mf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Mg = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	Mh = m.G9
	Mi = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[327])))
	if Mg != Mh {
		goto gt
	}
	Mj = m.Env.PyDict_SetItem(m, hS, p5, bG)
	a = m.M
	p6 = Mj
gu:
	if 0 <= p6 {
		goto gv
	}
	d = q
	e = bG
	f = p4
	g = s
	h = 0
	i = r
	goto a
gt:
	Mk = m.Env.PyObject_SetItem(m, hS, p5, bG)
	a = m.M
	p6 = Mk
	goto gu
gv:
	p7 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < p7 {
		goto bo
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = p8
	if p8 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bo:
	p9 = 449
	hT = 0
	d9 = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[328])))
	Mm = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[292])))
	Mn = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[207])))
	Mo = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[329])))
	bH = Fn6283(m, d9+729280, hT, Ml, Mm, Mn, Mo)
	a = m.M
	if bH == hT {
		bj = hT
		bk = p9
		goto n
	}
	Mp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Mq = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	Mr = m.G9
	Ms = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[330])))
	if Mq != Mr {
		goto gw
	}
	Mt = m.Env.PyDict_SetItem(m, hU, qa, bH)
	a = m.M
	qb = Mt
gx:
	if 0 <= qb {
		goto gy
	}
	d = q
	e = bH
	f = p9
	g = s
	h = 0
	i = r
	goto a
gw:
	Mu = m.Env.PyObject_SetItem(m, hU, qa, bH)
	a = m.M
	qb = Mu
	goto gx
gy:
	qc = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < qc {
		goto bp
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = qd
	if qd != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bp:
	qe = 454
	hV = 0
	ea = m.G1
	Mv = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[331])))
	Mw = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[292])))
	Mx = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[207])))
	My = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[332])))
	aZ = Fn6283(m, ea+729296, hV, Mv, Mw, Mx, My)
	a = m.M
	if aZ == hV {
		bj = hV
		bk = qe
		goto n
	}
	Mz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	MA = m.Env.PyList_Append(m, s, aZ)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	MB = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	MC = m.G9
	MD = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(MD)+uint32(_consts[333])))
	if MB != MC {
		goto gz
	}
	ME = m.Env.PyDict_SetItem(m, hW, qf, aZ)
	a = m.M
	qg = ME
gA:
	if 0 <= qg {
		goto gB
	}
	d = q
	e = aZ
	f = qe
	g = s
	h = 0
	i = r
	goto a
gz:
	MF = m.Env.PyObject_SetItem(m, hW, qf, aZ)
	a = m.M
	qg = MF
	goto gA
gB:
	qh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < qh {
		goto bq
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = qi
	if qi != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bq:
	qj = 466
	hX = 0
	eb = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[334])))
	MH = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[292])))
	MI = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[207])))
	MJ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[335])))
	a0 = Fn6283(m, eb+729312, hX, MG, MH, MI, MJ)
	a = m.M
	if a0 == hX {
		bj = hX
		bk = qj
		goto n
	}
	MK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	ML = m.Env.PyList_Append(m, s, a0)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	MM = *(*int32)(unsafe.Add(a, uint32(hY)+4))
	MN = m.G9
	MO = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(MO)+uint32(_consts[336])))
	if MM != MN {
		goto gC
	}
	MP = m.Env.PyDict_SetItem(m, hY, qk, a0)
	a = m.M
	ql = MP
gD:
	if 0 <= ql {
		goto gE
	}
	d = q
	e = a0
	f = qj
	g = s
	h = 0
	i = r
	goto a
gC:
	MQ = m.Env.PyObject_SetItem(m, hY, qk, a0)
	a = m.M
	ql = MQ
	goto gD
gE:
	qm = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < qm {
		goto br
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = qn
	if qn != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
br:
	qo = 471
	hZ = 0
	ec = m.G1
	MR = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[337])))
	MS = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[292])))
	MT = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[207])))
	MU = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[338])))
	bI = Fn6283(m, ec+729328, hZ, MR, MS, MT, MU)
	a = m.M
	if bI == hZ {
		bj = hZ
		bk = qo
		goto n
	}
	MV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	MW = *(*int32)(unsafe.Add(a, uint32(h0)+4))
	MX = m.G9
	MY = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(MY)+uint32(_consts[339])))
	if MW != MX {
		goto gF
	}
	MZ = m.Env.PyDict_SetItem(m, h0, qp, bI)
	a = m.M
	qq = MZ
gG:
	if 0 <= qq {
		goto gH
	}
	d = q
	e = bI
	f = qo
	g = s
	h = 0
	i = r
	goto a
gF:
	M0 = m.Env.PyObject_SetItem(m, h0, qp, bI)
	a = m.M
	qq = M0
	goto gG
gH:
	qr = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < qr {
		goto bs
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = qs
	if qs != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bs:
	qt = 477
	h1 = 0
	ed = m.G1
	M1 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[340])))
	M2 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[292])))
	M3 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[207])))
	M4 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[341])))
	bJ = Fn6283(m, ed+729344, h1, M1, M2, M3, M4)
	a = m.M
	if bJ == h1 {
		bj = h1
		bk = qt
		goto n
	}
	M5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	M6 = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	M7 = m.G9
	M8 = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(M8)+uint32(_consts[342])))
	if M6 != M7 {
		goto gI
	}
	M9 = m.Env.PyDict_SetItem(m, h2, qu, bJ)
	a = m.M
	qv = M9
gJ:
	if 0 <= qv {
		goto gK
	}
	d = q
	e = bJ
	f = qt
	g = s
	h = 0
	i = r
	goto a
gI:
	Na = m.Env.PyObject_SetItem(m, h2, qu, bJ)
	a = m.M
	qv = Na
	goto gJ
gK:
	qw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < qw {
		goto bt
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = qx
	if qx != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bt:
	qy = 487
	h3 = 0
	ee = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[343])))
	Nc = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[292])))
	Nd = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[207])))
	Ne = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[344])))
	a1 = Fn6283(m, ee+729360, h3, Nb, Nc, Nd, Ne)
	a = m.M
	if a1 == h3 {
		bj = h3
		bk = qy
		goto n
	}
	Nf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	Ng = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(Ng)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(a1)+64)) = h4
	qz = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < qz {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(h4))) = qz + 1
gL:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Nh = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	Ni = m.G9
	Nj = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(Nj)+uint32(_consts[346])))
	if Nh != Ni {
		goto gM
	}
	Nk = m.Env.PyDict_SetItem(m, h5, qA, a1)
	a = m.M
	qB = Nk
gN:
	if 0 <= qB {
		goto gO
	}
	d = q
	e = a1
	f = qy
	g = s
	h = 0
	i = r
	goto a
gM:
	Nl = m.Env.PyObject_SetItem(m, h5, qA, a1)
	a = m.M
	qB = Nl
	goto gN
gO:
	qC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < qC {
		goto bu
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = qD
	if qD != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bu:
	qE = 527
	ef = m.G1
	qF = 0
	Nm = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[347])))
	Nn = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[292])))
	No = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[207])))
	Np = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[348])))
	bK = Fn6283(m, ef+729376, qF, Nm, Nn, No, Np)
	a = m.M
	if bK == qF {
		J = qE
		goto g
	}
	Nq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Nr = *(*int32)(unsafe.Add(a, uint32(h6)+4))
	Ns = m.G9
	Nt = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[349])))
	if Nr != Ns {
		goto gP
	}
	Nu = m.Env.PyDict_SetItem(m, h6, qG, bK)
	a = m.M
	qH = Nu
gQ:
	if 0 <= qH {
		goto gR
	}
	d = q
	e = bK
	f = qE
	g = s
	h = 0
	i = r
	goto a
gP:
	Nv = m.Env.PyObject_SetItem(m, h6, qG, bK)
	a = m.M
	qH = Nv
	goto gQ
gR:
	qI = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < qI {
		goto bv
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = qJ
	if qJ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bv:
	qK = 561
	eg = m.G1
	qL = 0
	Nw = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[350])))
	Nx = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[292])))
	Ny = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[207])))
	Nz = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[351])))
	bL = Fn6283(m, eg+729392, qL, Nw, Nx, Ny, Nz)
	a = m.M
	if bL == qL {
		J = qK
		goto g
	}
	NA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	NB = *(*int32)(unsafe.Add(a, uint32(h7)+4))
	NC = m.G9
	ND = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(ND)+uint32(_consts[352])))
	if NB != NC {
		goto gS
	}
	NE = m.Env.PyDict_SetItem(m, h7, qM, bL)
	a = m.M
	qN = NE
gT:
	if 0 <= qN {
		goto gU
	}
	d = q
	e = bL
	f = qK
	g = s
	h = 0
	i = r
	goto a
gS:
	NF = m.Env.PyObject_SetItem(m, h7, qM, bL)
	a = m.M
	qN = NF
	goto gT
gU:
	qO = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < qO {
		goto bw
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = qP
	if qP != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bw:
	qQ = 577
	eh = m.G1
	qR = 0
	NG = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[353])))
	NH = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[292])))
	NI = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[207])))
	NJ = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[354])))
	bM = Fn6283(m, eh+729408, qR, NG, NH, NI, NJ)
	a = m.M
	if bM == qR {
		J = qQ
		goto g
	}
	NK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	NL = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	NM = m.G9
	NN = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(NN)+uint32(_consts[355])))
	if NL != NM {
		goto gV
	}
	NO = m.Env.PyDict_SetItem(m, h8, qS, bM)
	a = m.M
	qT = NO
gW:
	if 0 <= qT {
		goto gX
	}
	d = q
	e = bM
	f = qQ
	g = s
	h = 0
	i = r
	goto a
gV:
	NP = m.Env.PyObject_SetItem(m, h8, qS, bM)
	a = m.M
	qT = NP
	goto gW
gX:
	qU = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < qU {
		goto bx
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = qV
	if qV != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bx:
	qW = 602
	ei = m.G1
	qX = 0
	NQ = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[356])))
	NR = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[292])))
	NS = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[207])))
	NT = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[357])))
	bN = Fn6283(m, ei+729424, qX, NQ, NR, NS, NT)
	a = m.M
	if bN == qX {
		J = qW
		goto g
	}
	NU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	NV = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	NW = m.G9
	NX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(NX)+uint32(_consts[358])))
	if NV != NW {
		goto gY
	}
	NY = m.Env.PyDict_SetItem(m, h9, qY, bN)
	a = m.M
	qZ = NY
gZ:
	if 0 <= qZ {
		goto g0
	}
	d = q
	e = bN
	f = qW
	g = s
	h = 0
	i = r
	goto a
gY:
	NZ = m.Env.PyObject_SetItem(m, h9, qY, bN)
	a = m.M
	qZ = NZ
	goto gZ
g0:
	q0 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < q0 {
		goto by
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = q1
	if q1 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
by:
	q2 = 626
	ej = m.G1
	q3 = 0
	N0 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[359])))
	N1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[292])))
	N2 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[207])))
	N3 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[360])))
	a2 = Fn6283(m, ej+729440, q3, N0, N1, N2, N3)
	a = m.M
	if a2 == q3 {
		J = q2
		goto g
	}
	N4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	N5 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(N5)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(a2)+64)) = ia
	q4 = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < q4 {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(ia))) = q4 + 1
g1:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N6 = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	N7 = m.G9
	N8 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(N8)+uint32(_consts[361])))
	if N6 != N7 {
		goto g2
	}
	N9 = m.Env.PyDict_SetItem(m, ib, q5, a2)
	a = m.M
	q6 = N9
g3:
	if 0 <= q6 {
		goto g4
	}
	d = q
	e = a2
	f = q2
	g = s
	h = 0
	i = r
	goto a
g2:
	Oa = m.Env.PyObject_SetItem(m, ib, q5, a2)
	a = m.M
	q6 = Oa
	goto g3
g4:
	q7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < q7 {
		goto bz
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = q8
	if q8 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bz:
	q9 = 646
	ek = m.G1
	ra = 0
	Ob = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[362])))
	Oc = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[292])))
	Od = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[207])))
	Oe = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[363])))
	bO = Fn6283(m, ek+729456, ra, Ob, Oc, Od, Oe)
	a = m.M
	if bO == ra {
		J = q9
		goto g
	}
	Of = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Og = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	Oh = m.G9
	Oi = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(Oi)+uint32(_consts[364])))
	if Og != Oh {
		goto g5
	}
	Oj = m.Env.PyDict_SetItem(m, ic, rb, bO)
	a = m.M
	rc = Oj
g6:
	if 0 <= rc {
		goto g7
	}
	d = q
	e = bO
	f = q9
	g = s
	h = 0
	i = r
	goto a
g5:
	Ok = m.Env.PyObject_SetItem(m, ic, rb, bO)
	a = m.M
	rc = Ok
	goto g6
g7:
	rd = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < rd {
		goto bA
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = re
	if re != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bA:
	rf = 670
	el = m.G1
	rg = 0
	Ol = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[365])))
	Om = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[292])))
	On = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[207])))
	Oo = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[366])))
	bP = Fn6283(m, el+729472, rg, Ol, Om, On, Oo)
	a = m.M
	if bP == rg {
		J = rf
		goto g
	}
	Op = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Oq = *(*int32)(unsafe.Add(a, uint32(id)+4))
	Or = m.G9
	Os = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(Os)+uint32(_consts[367])))
	if Oq != Or {
		goto g8
	}
	Ot = m.Env.PyDict_SetItem(m, id, rh, bP)
	a = m.M
	ri = Ot
g9:
	if 0 <= ri {
		goto ha
	}
	d = q
	e = bP
	f = rf
	g = s
	h = 0
	i = r
	goto a
g8:
	Ou = m.Env.PyObject_SetItem(m, id, rh, bP)
	a = m.M
	ri = Ou
	goto g9
ha:
	rj = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < rj {
		goto bB
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = rk
	if rk != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bB:
	rl = 697
	em = m.G1
	rm = 0
	Ov = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[368])))
	Ow = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[292])))
	Ox = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[207])))
	Oy = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[369])))
	bQ = Fn6283(m, em+729488, rm, Ov, Ow, Ox, Oy)
	a = m.M
	if bQ == rm {
		J = rl
		goto g
	}
	Oz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(b)+84))
	OA = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	OB = m.G9
	OC = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[370])))
	if OA != OB {
		goto hb
	}
	OD = m.Env.PyDict_SetItem(m, ie, rn, bQ)
	a = m.M
	ro = OD
hc:
	if 0 <= ro {
		goto hd
	}
	d = q
	e = bQ
	f = rl
	g = s
	h = 0
	i = r
	goto a
hb:
	OE = m.Env.PyObject_SetItem(m, ie, rn, bQ)
	a = m.M
	ro = OE
	goto hc
hd:
	rp = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < rp {
		goto bC
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = rq
	if rq != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bC:
	rr = 705
	en = m.G1
	rs = 0
	OF = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[371])))
	OG = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[292])))
	OH = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[207])))
	OI = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[372])))
	a3 = Fn6283(m, en+729504, rs, OF, OG, OH, OI)
	a = m.M
	if a3 == rs {
		J = rr
		goto g
	}
	OJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	OK = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(a3)+64)) = ig
	rt = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < rt {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = rt + 1
he:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+84))
	OL = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	OM = m.G9
	ON = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(ON)+uint32(_consts[374])))
	if OL != OM {
		goto hf
	}
	OO = m.Env.PyDict_SetItem(m, ih, ru, a3)
	a = m.M
	rv = OO
hg:
	if 0 <= rv {
		goto hh
	}
	d = q
	e = a3
	f = rr
	g = s
	h = 0
	i = r
	goto a
hf:
	OP = m.Env.PyObject_SetItem(m, ih, ru, a3)
	a = m.M
	rv = OP
	goto hg
hh:
	rw = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < rw {
		goto bD
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = rx
	if rx != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bD:
	ry = 724
	eo = m.G1
	rz = 0
	OQ = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[375])))
	OR = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[292])))
	OS = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[207])))
	OT = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[376])))
	a4 = Fn6283(m, eo+729520, rz, OQ, OR, OS, OT)
	a = m.M
	if a4 == rz {
		J = ry
		goto g
	}
	OU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	OV = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(OV)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(a4)+64)) = ii
	rA = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < rA {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(ii))) = rA + 1
hi:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+84))
	OW = *(*int32)(unsafe.Add(a, uint32(ij)+4))
	OX = m.G9
	OY = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(OY)+uint32(_consts[377])))
	if OW != OX {
		goto hj
	}
	OZ = m.Env.PyDict_SetItem(m, ij, rB, a4)
	a = m.M
	rC = OZ
hk:
	if 0 <= rC {
		goto hl
	}
	d = q
	e = a4
	f = ry
	g = s
	h = 0
	i = r
	goto a
hj:
	O0 = m.Env.PyObject_SetItem(m, ij, rB, a4)
	a = m.M
	rC = O0
	goto hk
hl:
	rD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < rD {
		goto bE
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = rE
	if rE != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bE:
	rF = 733
	ep = m.G1
	rG = 0
	O1 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[378])))
	O2 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[292])))
	O3 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[207])))
	O4 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[379])))
	aM = Fn6283(m, ep+729536, rG, O1, O2, O3, O4)
	a = m.M
	if aM == rG {
		J = rF
		goto g
	}
	O5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	O6 = m.Env.PyList_Append(m, s, aM)
	a = m.M
	O7 = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(O7)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(aM)+64)) = ik
	rH = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < rH {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(ik))) = rH + 1
hm:
	il = *(*int32)(unsafe.Add(a, uint32(b)+84))
	O8 = *(*int32)(unsafe.Add(a, uint32(il)+4))
	O9 = m.G9
	Pa = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(Pa)+uint32(_consts[380])))
	if O8 != O9 {
		goto hn
	}
	Pb = m.Env.PyDict_SetItem(m, il, rI, aM)
	a = m.M
	rJ = Pb
ho:
	if 0 <= rJ {
		goto hp
	}
	d = q
	e = aM
	f = rF
	g = s
	h = 0
	i = r
	goto a
hn:
	Pc = m.Env.PyObject_SetItem(m, il, rI, aM)
	a = m.M
	rJ = Pc
	goto ho
hp:
	rK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < rK {
		goto bF
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = rL
	if rL != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bF:
	rM = 750
	eq = m.G1
	rN = 0
	Pd = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[381])))
	Pe = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[292])))
	Pf = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[207])))
	Pg = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[382])))
	bR = Fn6283(m, eq+729552, rN, Pd, Pe, Pf, Pg)
	a = m.M
	if bR == rN {
		J = rM
		goto g
	}
	Ph = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Pi = *(*int32)(unsafe.Add(a, uint32(im)+4))
	Pj = m.G9
	Pk = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(Pk)+uint32(_consts[383])))
	if Pi != Pj {
		goto hq
	}
	Pl = m.Env.PyDict_SetItem(m, im, rO, bR)
	a = m.M
	rP = Pl
hr:
	if 0 <= rP {
		goto hs
	}
	d = q
	e = bR
	f = rM
	g = s
	h = 0
	i = r
	goto a
hq:
	Pm = m.Env.PyObject_SetItem(m, im, rO, bR)
	a = m.M
	rP = Pm
	goto hr
hs:
	rQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < rQ {
		goto bG
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = rR
	if rR != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bG:
	rS = 764
	er = m.G1
	rT = 0
	Pn = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[384])))
	Po = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[292])))
	Pp = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[207])))
	Pq = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[385])))
	bS = Fn6283(m, er+729568, rT, Pn, Po, Pp, Pq)
	a = m.M
	if bS == rT {
		J = rS
		goto g
	}
	Pr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ps = *(*int32)(unsafe.Add(a, uint32(in)+4))
	Pt = m.G9
	Pu = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[386])))
	if Ps != Pt {
		goto ht
	}
	Pv = m.Env.PyDict_SetItem(m, in, rU, bS)
	a = m.M
	rV = Pv
hu:
	if 0 <= rV {
		goto hv
	}
	d = q
	e = bS
	f = rS
	g = s
	h = 0
	i = r
	goto a
ht:
	Pw = m.Env.PyObject_SetItem(m, in, rU, bS)
	a = m.M
	rV = Pw
	goto hu
hv:
	rW = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < rW {
		goto bH
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = rX
	if rX != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bH:
	rY = 777
	es = m.G1
	rZ = 0
	Px = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[387])))
	Py = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[292])))
	Pz = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[207])))
	PA = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[388])))
	bT = Fn6283(m, es+729584, rZ, Px, Py, Pz, PA)
	a = m.M
	if bT == rZ {
		J = rY
		goto g
	}
	PB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(b)+84))
	PC = *(*int32)(unsafe.Add(a, uint32(io)+4))
	PD = m.G9
	PE = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(PE)+uint32(_consts[389])))
	if PC != PD {
		goto hw
	}
	PF = m.Env.PyDict_SetItem(m, io, r0, bT)
	a = m.M
	r1 = PF
hx:
	if 0 <= r1 {
		goto hy
	}
	d = q
	e = bT
	f = rY
	g = s
	h = 0
	i = r
	goto a
hw:
	PG = m.Env.PyObject_SetItem(m, io, r0, bT)
	a = m.M
	r1 = PG
	goto hx
hy:
	r2 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < r2 {
		goto bI
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = r3
	if r3 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bI:
	r4 = 780
	et = m.G1
	r5 = 0
	PH = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[390])))
	PI = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[292])))
	PJ = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[207])))
	PK = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[391])))
	a5 = Fn6283(m, et+729600, r5, PH, PI, PJ, PK)
	a = m.M
	if a5 == r5 {
		J = r4
		goto g
	}
	PL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	PM = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(PM)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(a5)+64)) = ip
	r6 = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < r6 {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(ip))) = r6 + 1
hz:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	PN = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	PO = m.G9
	PP = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(PP)+uint32(_consts[392])))
	if PN != PO {
		goto hA
	}
	PQ = m.Env.PyDict_SetItem(m, iq, r7, a5)
	a = m.M
	r8 = PQ
hB:
	if 0 <= r8 {
		goto hC
	}
	d = q
	e = a5
	f = r4
	g = s
	h = 0
	i = r
	goto a
hA:
	PR = m.Env.PyObject_SetItem(m, iq, r7, a5)
	a = m.M
	r8 = PR
	goto hB
hC:
	r9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < r9 {
		goto bJ
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = sa
	if sa != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bJ:
	sb = 800
	eu = m.G1
	sc = 0
	PS = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[393])))
	PT = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[292])))
	PU = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[207])))
	PV = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[394])))
	bU = Fn6283(m, eu+729616, sc, PS, PT, PU, PV)
	a = m.M
	if bU == sc {
		J = sb
		goto g
	}
	PW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(b)+84))
	PX = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	PY = m.G9
	PZ = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(PZ)+uint32(_consts[395])))
	if PX != PY {
		goto hD
	}
	P0 = m.Env.PyDict_SetItem(m, ir, sd, bU)
	a = m.M
	se = P0
hE:
	if 0 <= se {
		goto hF
	}
	d = q
	e = bU
	f = sb
	g = s
	h = 0
	i = r
	goto a
hD:
	P1 = m.Env.PyObject_SetItem(m, ir, sd, bU)
	a = m.M
	se = P1
	goto hE
hF:
	sf = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < sf {
		goto bK
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = sg
	if sg != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bK:
	sh = 808
	ev = m.G1
	si = 0
	P2 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[396])))
	P3 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[292])))
	P4 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[207])))
	P5 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[397])))
	bV = Fn6283(m, ev+729632, si, P2, P3, P4, P5)
	a = m.M
	if bV == si {
		J = sh
		goto g
	}
	P6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(b)+84))
	P7 = *(*int32)(unsafe.Add(a, uint32(is)+4))
	P8 = m.G9
	P9 = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[398])))
	if P7 != P8 {
		goto hG
	}
	Qa = m.Env.PyDict_SetItem(m, is, sj, bV)
	a = m.M
	sk = Qa
hH:
	if 0 <= sk {
		goto hI
	}
	d = q
	e = bV
	f = sh
	g = s
	h = 0
	i = r
	goto a
hG:
	Qb = m.Env.PyObject_SetItem(m, is, sj, bV)
	a = m.M
	sk = Qb
	goto hH
hI:
	sl = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < sl {
		goto bL
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = sm
	if sm != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bL:
	sn = 813
	ew = m.G1
	so = 0
	Qc = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[399])))
	Qd = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[292])))
	Qe = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[207])))
	Qf = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[400])))
	bW = Fn6283(m, ew+729648, so, Qc, Qd, Qe, Qf)
	a = m.M
	if bW == so {
		J = sn
		goto g
	}
	Qg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Qh = *(*int32)(unsafe.Add(a, uint32(it)+4))
	Qi = m.G9
	Qj = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(Qj)+uint32(_consts[401])))
	if Qh != Qi {
		goto hJ
	}
	Qk = m.Env.PyDict_SetItem(m, it, sp, bW)
	a = m.M
	sq = Qk
hK:
	if 0 <= sq {
		goto hL
	}
	d = q
	e = bW
	f = sn
	g = s
	h = 0
	i = r
	goto a
hJ:
	Ql = m.Env.PyObject_SetItem(m, it, sp, bW)
	a = m.M
	sq = Ql
	goto hK
hL:
	sr = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < sr {
		goto bM
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ss
	if ss != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bM:
	st = 836
	ex = m.G1
	su = 0
	Qm = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[402])))
	Qn = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[292])))
	Qo = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[207])))
	Qp = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[403])))
	bX = Fn6283(m, ex+729664, su, Qm, Qn, Qo, Qp)
	a = m.M
	if bX == su {
		J = st
		goto g
	}
	Qq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Qr = *(*int32)(unsafe.Add(a, uint32(iu)+4))
	Qs = m.G9
	Qt = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(Qt)+uint32(_consts[404])))
	if Qr != Qs {
		goto hM
	}
	Qu = m.Env.PyDict_SetItem(m, iu, sv, bX)
	a = m.M
	sw = Qu
hN:
	if 0 <= sw {
		goto hO
	}
	d = q
	e = bX
	f = st
	g = s
	h = 0
	i = r
	goto a
hM:
	Qv = m.Env.PyObject_SetItem(m, iu, sv, bX)
	a = m.M
	sw = Qv
	goto hN
hO:
	sx = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < sx {
		goto bN
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = sy
	if sy != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bN:
	sz = 848
	ey = m.G1
	sA = 0
	Qw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[405])))
	Qx = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[292])))
	Qy = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[207])))
	Qz = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[406])))
	bY = Fn6283(m, ey+729680, sA, Qw, Qx, Qy, Qz)
	a = m.M
	if bY == sA {
		J = sz
		goto g
	}
	QA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	QB = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	QC = m.G9
	QD = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(QD)+uint32(_consts[407])))
	if QB != QC {
		goto hP
	}
	QE = m.Env.PyDict_SetItem(m, iv, sB, bY)
	a = m.M
	sC = QE
hQ:
	if 0 <= sC {
		goto hR
	}
	d = q
	e = bY
	f = sz
	g = s
	h = 0
	i = r
	goto a
hP:
	QF = m.Env.PyObject_SetItem(m, iv, sB, bY)
	a = m.M
	sC = QF
	goto hQ
hR:
	sD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < sD {
		goto bO
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = sE
	if sE != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bO:
	QG = m.G1
	QH = *(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[233])))
	QI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bZ = Fn6287(m, r, QH, q, QI)
	a = m.M
	if bZ == 0 {
		sF = 0
		d = q
		e = sF
		f = 265
		g = s
		h = sF
		i = r
		goto a
	}
	QJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	Fn6290(m, s, bZ)
	a = m.M
	sG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < sG {
		goto bP
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = sH
	if sH != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bP:
	sI = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[207])))
	QL = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[233])))
	QM = m.Env.PyDict_SetItem(m, QK, QL, bZ)
	a = m.M
	if !(0 <= QM) {
		sJ = 0
		d = q
		e = bZ
		f = 265
		g = sJ
		h = sJ
		i = r
		goto a
	}
	sK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < sK {
		goto bQ
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = sL
	if sL != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bQ:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	sM = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < sM {
		goto bR
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = sN
	if sN != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	sO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < sO {
		goto bS
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = sP
	if sP != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bS:
	sQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < sQ {
		goto bT
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = sR
	if sR != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bT:
	sS = 0
	ez = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[408])))
	QO = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[292])))
	QP = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[207])))
	QQ = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[409])))
	cM = Fn6283(m, ez+729696, sS, QN, QO, QP, QQ)
	a = m.M
	if cM == 0 {
		D6 = sS
		D7 = 0
		goto aU
	}
	QR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cM)
	a = m.M
	sT = m.G1
	QS = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[207])))
	QT = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[408])))
	QU = m.Env.PyDict_SetItem(m, QS, QT, cM)
	a = m.M
	if !(0 <= QU) {
		D6 = cM
		D7 = 0
		goto aU
	}
	sU = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < sU {
		goto bU
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = sV
	if sV != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bU:
	sW = 0
	ix = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[210])))
	sX = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[234])))
	QW = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[292])))
	c = Fn6286(m, sW, QV, sX, sX, QW, sW)
	a = m.M
	if c != 0 {
		goto hS
	}
	iy = 0
	v9 = aW
	wa = iy
	wb = iy
	wc = iy
hT:
	j = v9
	k = wa
	l = 0
	n = 869
	o = wb
	p = wc
	goto b
w:
	u = fa
	v = fb
	w = 0
	x = fc
	goto c
bV:
	D2 = 0
	j = t
	k = c
	l = aw
	n = 1395
	o = D2
	p = D2
	goto b
hU:
	V0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cR)
	a = m.M
	wd = m.G1
	V1 = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[207])))
	V2 = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[234])))
	V3 = m.Env.PyDict_SetItem(m, V1, V2, cR)
	a = m.M
	if 0 <= V3 {
		goto hV
	}
	we = 0
	j = t
	k = c
	l = cR
	n = 869
	o = we
	p = we
	goto b
hS:
	QX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	QY = m.G9
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[410])))
	s0 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[411])))
	if QX != QY {
		goto hW
	}
	QZ = m.Env.PyDict_SetItem(m, c, s0, sZ)
	a = m.M
	s1 = QZ
hX:
	s2 = 0
	if s2 <= s1 {
		goto hY
	}
	y = aW
	z = 871
	A = s2
	goto d
hW:
	Q0 = m.Env.PyObject_SetItem(m, c, s0, sZ)
	a = m.M
	s1 = Q0
	goto hX
hY:
	Q1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q2 = m.G9
	s3 = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[412])))
	s5 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[413])))
	if Q1 != Q2 {
		goto hZ
	}
	Q3 = m.Env.PyDict_SetItem(m, c, s5, s4)
	a = m.M
	s6 = Q3
h0:
	iz = 0
	if iz <= s6 {
		goto h1
	}
	y = aW
	z = 872
	A = iz
	goto d
hZ:
	Q4 = m.Env.PyObject_SetItem(m, c, s5, s4)
	a = m.M
	s6 = Q4
	goto h0
h1:
	Q5 = m.G1
	Q6 = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[233])))
	cN = Fn6279(m, Q6)
	a = m.M
	if cN == 0 {
		y = aW
		z = 874
		A = iz
		goto d
	}
	Q7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q8 = m.G9
	Q9 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(Q9)+uint32(_consts[414])))
	if Q7 != Q8 {
		goto h2
	}
	Ra = m.Env.PyDict_SetItem(m, c, s7, cN)
	a = m.M
	s8 = Ra
h3:
	s9 = 0
	if s9 <= s8 {
		goto h4
	}
	E = c
	F = 874
	G = s9
	H = cN
	goto f
h2:
	Rb = m.Env.PyObject_SetItem(m, c, s7, cN)
	a = m.M
	s8 = Rb
	goto h3
h4:
	ta = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ta {
		goto bW
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = tb
	if tb != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
bW:
	Rc = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[252])))
	cO = Fn6279(m, Rd)
	a = m.M
	if cO == 0 {
		y = aW
		z = 875
		A = 0
		goto d
	}
	Re = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Rf = m.G9
	Rg = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(Rg)+uint32(_consts[415])))
	if Re != Rf {
		goto h5
	}
	Rh = m.Env.PyDict_SetItem(m, c, tc, cO)
	a = m.M
	td = Rh
h6:
	te = 0
	if te <= td {
		goto h7
	}
	E = c
	F = 875
	G = te
	H = cO
	goto f
h5:
	Ri = m.Env.PyObject_SetItem(m, c, tc, cO)
	a = m.M
	td = Ri
	goto h6
h7:
	tf = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < tf {
		goto bX
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = tg
	if tg != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bX:
	Rj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Rk = m.G9
	th = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[416])))
	tj = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[417])))
	if Rj != Rk {
		goto h8
	}
	Rl = m.Env.PyDict_SetItem(m, c, tj, ti)
	a = m.M
	tk = Rl
h9:
	tl = 0
	if tl <= tk {
		goto ia
	}
	y = aW
	z = 876
	A = tl
	goto d
h8:
	Rm = m.Env.PyObject_SetItem(m, c, tj, ti)
	a = m.M
	tk = Rm
	goto h9
ia:
	Rn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ro = m.G9
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[418])))
	to = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[419])))
	if Rn != Ro {
		goto ib
	}
	Rp = m.Env.PyDict_SetItem(m, c, to, tn)
	a = m.M
	tp = Rp
ic:
	tq = 0
	if tq <= tp {
		goto id
	}
	y = aW
	z = 877
	A = tq
	goto d
ib:
	Rq = m.Env.PyObject_SetItem(m, c, to, tn)
	a = m.M
	tp = Rq
	goto ic
id:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	iA = 1
	eA = m.G1
	Rr = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[420])))
	Rs = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[292])))
	Rt = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[207])))
	Ru = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[421])))
	dx = Fn6283(m, eA+729712, iA, Rr, Rs, Rt, Ru)
	a = m.M
	if dx == 0 {
		iB = 0
		j = iA
		k = c
		l = iB
		n = 879
		o = iB
		p = iB
		goto b
	}
	Rv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dx
	Rw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Rw
	Rx = m.G1
	Ry = *(*int32)(unsafe.Add(a, uint32(Rx)+uint32(_consts[422])))
	tr = 0
	cP = Fn6282(m, Ry, b+100, -2147483647, tr)
	a = m.M
	Rz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn6265(m, Rz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tr
	ts = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ts {
		goto bY
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = tt
	if tt != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bY:
	if cP == 0 {
		iC = 0
		j = iA
		k = c
		l = iC
		n = 879
		o = iC
		p = iC
		goto b
	}
	RA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	RB = m.G9
	RC = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[423])))
	if RA != RB {
		goto ie
	}
	RD = m.Env.PyDict_SetItem(m, c, tu, cP)
	a = m.M
	tv = RD
ig:
	tw = 0
	if tw <= tv {
		goto ih
	}
	E = c
	F = 879
	G = tw
	H = cP
	goto f
ie:
	RE = m.Env.PyObject_SetItem(m, c, tu, cP)
	a = m.M
	tv = RE
	goto ig
ih:
	tx = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < tx {
		goto bZ
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ty
	if ty != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bZ:
	iD = 1
	eB = m.G1
	RF = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[424])))
	RG = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[292])))
	RH = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[207])))
	RI = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[425])))
	iE = Fn6283(m, eB+729728, iD, RF, RG, RH, RI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iE
	tz = 885
	if iE == 0 {
		j9 = iD
		ka = c
		kb = tz
		goto aK
	}
	RJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iE)
	a = m.M
	tA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = tA
	RK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = RK
	RL = m.G1
	RM = *(*int32)(unsafe.Add(a, uint32(RL)+uint32(_consts[422])))
	cQ = Fn6282(m, RM, b+100, -2147483647, tA)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	tB = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < tB {
		goto b0
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = tC
	if tC != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
b0:
	tD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tD
	if cQ == tD {
		j9 = iD
		ka = c
		kb = tz
		goto aK
	}
	RN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	RO = m.G9
	RP = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(RP)+uint32(_consts[426])))
	if RN != RO {
		goto ii
	}
	RQ = m.Env.PyDict_SetItem(m, c, tE, cQ)
	a = m.M
	tF = RQ
ij:
	tG = 0
	if tG <= tF {
		goto ik
	}
	E = c
	F = 885
	G = tG
	H = cQ
	goto f
ii:
	RR = m.Env.PyObject_SetItem(m, c, tE, cQ)
	a = m.M
	tF = RR
	goto ij
ik:
	tH = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < tH {
		goto b1
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = tI
	if tI != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
b1:
	tJ = 0
	t = 1
	eC = m.G1
	RS = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[427])))
	RT = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[292])))
	RU = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[207])))
	RV = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[428])))
	ab = Fn6283(m, eC+729744, tJ, RS, RT, RU, RV)
	a = m.M
	if ab == 0 {
		y = t
		z = 917
		A = tJ
		goto d
	}
	RW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	RX = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[310])))
	tK = 0
	tL = m.Env.PyObject_CallObject(m, RY, tK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = tL
	fP = 917
	if tL == tK {
		bn = c
		bo = fP
		bp = ab
		goto m
	}
	RZ = m.G1
	R0 = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[227])))
	eD = Fn6279(m, R0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eD
	if eD == 0 {
		bn = c
		bo = fP
		bp = ab
		goto m
	}
	R1 = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(R1)+uint32(_consts[429])))
	R2 = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	tN = *(*int32)(unsafe.Add(a, uint32(R2)+72))
	if tN == 0 {
		goto il
	}
	R3 = m.T0[tN].(func(*base.Module, int32, int32) int32)(m, eD, tM)
	a = m.M
	iG = R3
im:
	if iG == 0 {
		bn = c
		bo = fP
		bp = ab
		goto m
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	tO = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < tO {
		goto b2
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = tP
	if tP != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
b2:
	R5 = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	*(*int32)(unsafe.Add(a, uint32(R5)+8)) = iG
	R6 = m.G2
	*(*int32)(unsafe.Add(a, uint32(ab)+72)) = R6 + 3382
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	R7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R8 = m.G9
	R9 = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(R9)+uint32(_consts[317])))
	if R7 != R8 {
		goto in
	}
	Sa = m.Env.PyDict_SetItem(m, c, tQ, ab)
	a = m.M
	tR = Sa
io:
	if tR < 0 {
		bn = c
		bo = fP
		bp = ab
		goto m
	}
	tS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < tS {
		goto b3
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = tT
	if tT != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b3:
	tU = 0
	eE = m.G1
	Sc = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[430])))
	Sd = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[292])))
	Se = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[207])))
	Sf = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[431])))
	a6 = Fn6283(m, eE+729760, tU, Sc, Sd, Se, Sf)
	a = m.M
	if a6 != 0 {
		goto ip
	}
	y = t
	z = 941
	A = tU
	goto d
il:
	R4 = m.Env.PyObject_GetAttr(m, eD, tM)
	a = m.M
	iG = R4
	goto im
in:
	Sb = m.Env.PyObject_SetItem(m, c, tQ, ab)
	a = m.M
	tR = Sb
	goto io
ip:
	Sg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	Sh = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(Sh)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(a6)+64)) = iI
	tV = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < tV {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(iI))) = tV + 1
iq:
	Si = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Sj = m.G9
	Sk = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(Sk)+uint32(_consts[433])))
	if Si != Sj {
		goto ir
	}
	Sl = m.Env.PyDict_SetItem(m, c, tW, a6)
	a = m.M
	tX = Sl
is:
	tY = 0
	if tY <= tX {
		goto it
	}
	E = c
	F = 941
	G = tY
	H = a6
	goto f
ir:
	Sm = m.Env.PyObject_SetItem(m, c, tW, a6)
	a = m.M
	tX = Sm
	goto is
it:
	tZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < tZ {
		goto b4
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = t0
	if t0 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
b4:
	t1 = 0
	eF = m.G1
	Sn = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[434])))
	So = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[292])))
	Sp = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[207])))
	Sq = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[435])))
	b0 = Fn6283(m, eF+729776, t1, Sn, So, Sp, Sq)
	a = m.M
	if b0 == 0 {
		y = t
		z = 977
		A = t1
		goto d
	}
	Sr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	Ss = *(*int32)(unsafe.Add(a, uint32(c)+4))
	St = m.G9
	Su = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(Su)+uint32(_consts[436])))
	if Ss != St {
		goto iu
	}
	Sv = m.Env.PyDict_SetItem(m, c, t2, b0)
	a = m.M
	t3 = Sv
iv:
	t4 = 0
	if t4 <= t3 {
		goto iw
	}
	E = c
	F = 977
	G = t4
	H = b0
	goto f
iu:
	Sw = m.Env.PyObject_SetItem(m, c, t2, b0)
	a = m.M
	t3 = Sw
	goto iv
iw:
	t5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < t5 {
		goto b5
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = t6
	if t6 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
b5:
	t7 = 0
	eG = m.G1
	Sx = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[437])))
	Sy = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[292])))
	Sz = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[207])))
	SA = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[438])))
	b1 = Fn6283(m, eG+729792, t7, Sx, Sy, Sz, SA)
	a = m.M
	if b1 == 0 {
		y = t
		z = 997
		A = t7
		goto d
	}
	SB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	SC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	SD = m.G9
	SE = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[439])))
	if SC != SD {
		goto ix
	}
	SF = m.Env.PyDict_SetItem(m, c, t8, b1)
	a = m.M
	t9 = SF
iy:
	ua = 0
	if ua <= t9 {
		goto iz
	}
	E = c
	F = 997
	G = ua
	H = b1
	goto f
ix:
	SG = m.Env.PyObject_SetItem(m, c, t8, b1)
	a = m.M
	t9 = SG
	goto iy
iz:
	ub = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ub {
		goto b6
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = uc
	if uc != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
b6:
	ud = 0
	eH = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[440])))
	SI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[292])))
	SJ = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[207])))
	SK = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[441])))
	b2 = Fn6283(m, eH+729808, ud, SH, SI, SJ, SK)
	a = m.M
	if b2 == 0 {
		y = t
		z = 1000
		A = ud
		goto d
	}
	SL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	SM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	SN = m.G9
	SO = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(SO)+uint32(_consts[442])))
	if SM != SN {
		goto iA
	}
	SP = m.Env.PyDict_SetItem(m, c, ue, b2)
	a = m.M
	uf = SP
iB:
	ug = 0
	if ug <= uf {
		goto iC
	}
	E = c
	F = 1000
	G = ug
	H = b2
	goto f
iA:
	SQ = m.Env.PyObject_SetItem(m, c, ue, b2)
	a = m.M
	uf = SQ
	goto iB
iC:
	uh = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < uh {
		goto b7
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = ui
	if ui != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
b7:
	uj = 0
	eI = m.G1
	SR = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[443])))
	SS = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[292])))
	ST = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[207])))
	SU = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[444])))
	b3 = Fn6283(m, eI+729824, uj, SR, SS, ST, SU)
	a = m.M
	if b3 == 0 {
		y = t
		z = 1005
		A = uj
		goto d
	}
	SV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	SW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	SX = m.G9
	SY = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(SY)+uint32(_consts[445])))
	if SW != SX {
		goto iD
	}
	SZ = m.Env.PyDict_SetItem(m, c, uk, b3)
	a = m.M
	ul = SZ
iE:
	um = 0
	if um <= ul {
		goto iF
	}
	E = c
	F = 1005
	G = um
	H = b3
	goto f
iD:
	S0 = m.Env.PyObject_SetItem(m, c, uk, b3)
	a = m.M
	ul = S0
	goto iE
iF:
	un = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < un {
		goto b8
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = uo
	if uo != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
b8:
	up = 0
	eJ = m.G1
	S1 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[446])))
	S2 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[292])))
	S3 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[207])))
	S4 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[447])))
	b4 = Fn6283(m, eJ+729840, up, S1, S2, S3, S4)
	a = m.M
	if b4 == 0 {
		y = t
		z = 1046
		A = up
		goto d
	}
	S5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	S6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S7 = m.G9
	S8 = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(S8)+uint32(_consts[448])))
	if S6 != S7 {
		goto iG
	}
	S9 = m.Env.PyDict_SetItem(m, c, uq, b4)
	a = m.M
	ur = S9
iH:
	us = 0
	if us <= ur {
		goto iI
	}
	E = c
	F = 1046
	G = us
	H = b4
	goto f
iG:
	Ta = m.Env.PyObject_SetItem(m, c, uq, b4)
	a = m.M
	ur = Ta
	goto iH
iI:
	ut = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ut {
		goto b9
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = uu
	if uu != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
b9:
	uv = 0
	eK = m.G1
	Tb = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[449])))
	Tc = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[292])))
	Td = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[207])))
	Te = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[450])))
	b5 = Fn6283(m, eK+729856, uv, Tb, Tc, Td, Te)
	a = m.M
	if b5 == 0 {
		y = t
		z = 1060
		A = uv
		goto d
	}
	Tf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	Tg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Th = m.G9
	Ti = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(Ti)+uint32(_consts[451])))
	if Tg != Th {
		goto iJ
	}
	Tj = m.Env.PyDict_SetItem(m, c, uw, b5)
	a = m.M
	ux = Tj
iK:
	uy = 0
	if uy <= ux {
		goto iL
	}
	E = c
	F = 1060
	G = uy
	H = b5
	goto f
iJ:
	Tk = m.Env.PyObject_SetItem(m, c, uw, b5)
	a = m.M
	ux = Tk
	goto iK
iL:
	uz = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < uz {
		goto ca
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = uA
	if uA != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ca:
	uB = 0
	eL = m.G1
	Tl = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[452])))
	Tm = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[292])))
	Tn = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[207])))
	To = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[453])))
	b6 = Fn6283(m, eL+729872, uB, Tl, Tm, Tn, To)
	a = m.M
	if b6 == 0 {
		y = t
		z = 1075
		A = uB
		goto d
	}
	Tp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	Tq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Tr = m.G9
	Ts = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(Ts)+uint32(_consts[333])))
	if Tq != Tr {
		goto iM
	}
	Tt = m.Env.PyDict_SetItem(m, c, uC, b6)
	a = m.M
	uD = Tt
iN:
	uE = 0
	if uE <= uD {
		goto iO
	}
	E = c
	F = 1075
	G = uE
	H = b6
	goto f
iM:
	Tu = m.Env.PyObject_SetItem(m, c, uC, b6)
	a = m.M
	uD = Tu
	goto iN
iO:
	uF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < uF {
		goto cb
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = uG
	if uG != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
cb:
	uH = 0
	eM = m.G1
	Tv = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[454])))
	Tw = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[292])))
	Tx = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[207])))
	Ty = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[455])))
	b7 = Fn6283(m, eM+729888, uH, Tv, Tw, Tx, Ty)
	a = m.M
	if b7 == 0 {
		y = t
		z = 1089
		A = uH
		goto d
	}
	Tz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	TA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	TB = m.G9
	TC = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(TC)+uint32(_consts[456])))
	if TA != TB {
		goto iP
	}
	TD = m.Env.PyDict_SetItem(m, c, uI, b7)
	a = m.M
	uJ = TD
iQ:
	uK = 0
	if uK <= uJ {
		goto iR
	}
	E = c
	F = 1089
	G = uK
	H = b7
	goto f
iP:
	TE = m.Env.PyObject_SetItem(m, c, uI, b7)
	a = m.M
	uJ = TE
	goto iQ
iR:
	uL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < uL {
		goto cc
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = uM
	if uM != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
cc:
	uN = 0
	eN = m.G1
	TF = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[457])))
	TG = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[292])))
	TH = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[207])))
	TI = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[458])))
	b8 = Fn6283(m, eN+729904, uN, TF, TG, TH, TI)
	a = m.M
	if b8 == 0 {
		y = t
		z = 1126
		A = uN
		goto d
	}
	TJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	TK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	TL = m.G9
	TM = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(TM)+uint32(_consts[459])))
	if TK != TL {
		goto iS
	}
	TN = m.Env.PyDict_SetItem(m, c, uO, b8)
	a = m.M
	uP = TN
iT:
	uQ = 0
	if uQ <= uP {
		goto iU
	}
	E = c
	F = 1126
	G = uQ
	H = b8
	goto f
iS:
	TO = m.Env.PyObject_SetItem(m, c, uO, b8)
	a = m.M
	uP = TO
	goto iT
iU:
	uR = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < uR {
		goto cd
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = uS
	if uS != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cd:
	uT = 0
	eO = m.G1
	TP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[460])))
	TQ = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[292])))
	TR = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[207])))
	TS = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[461])))
	b9 = Fn6283(m, eO+729920, uT, TP, TQ, TR, TS)
	a = m.M
	if b9 == 0 {
		y = t
		z = 1133
		A = uT
		goto d
	}
	TT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	TU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	TV = m.G9
	TW = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(TW)+uint32(_consts[462])))
	if TU != TV {
		goto iV
	}
	TX = m.Env.PyDict_SetItem(m, c, uU, b9)
	a = m.M
	uV = TX
iW:
	uW = 0
	if uW <= uV {
		goto iX
	}
	E = c
	F = 1133
	G = uW
	H = b9
	goto f
iV:
	TY = m.Env.PyObject_SetItem(m, c, uU, b9)
	a = m.M
	uV = TY
	goto iW
iX:
	uX = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < uX {
		goto ce
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = uY
	if uY != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ce:
	uZ = 0
	eP = m.G1
	TZ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[463])))
	T1 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[292])))
	T2 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[207])))
	T3 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[464])))
	a7 = Fn6283(m, eP+729936, uZ, TZ, T1, T2, T3)
	a = m.M
	if a7 == 0 {
		y = t
		z = 1144
		A = uZ
		goto d
	}
	T4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	T5 = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(T5)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(a7)+64)) = iJ
	u0 = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < u0 {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(iJ))) = u0 + 1
iY:
	T6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T7 = m.G9
	T8 = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(T8)+uint32(_consts[466])))
	if T6 != T7 {
		goto iZ
	}
	T9 = m.Env.PyDict_SetItem(m, c, u1, a7)
	a = m.M
	u2 = T9
i0:
	u3 = 0
	if u3 <= u2 {
		goto i1
	}
	E = c
	F = 1144
	G = u3
	H = a7
	goto f
iZ:
	Ua = m.Env.PyObject_SetItem(m, c, u1, a7)
	a = m.M
	u2 = Ua
	goto i0
i1:
	u4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < u4 {
		goto cf
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = u5
	if u5 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cf:
	u6 = 0
	eQ = m.G1
	Ub = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[467])))
	Uc = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[292])))
	Ud = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[207])))
	Ue = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[468])))
	a8 = Fn6283(m, eQ+729952, u6, Ub, Uc, Ud, Ue)
	a = m.M
	if a8 == 0 {
		y = t
		z = 1198
		A = u6
		goto d
	}
	Uf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	Ug = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(Ug)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(a8)+64)) = iK
	u7 = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < u7 {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = u7 + 1
i2:
	Uh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ui = m.G9
	Uj = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[470])))
	if Uh != Ui {
		goto i3
	}
	Uk = m.Env.PyDict_SetItem(m, c, u8, a8)
	a = m.M
	u9 = Uk
i4:
	va = 0
	if va <= u9 {
		goto i5
	}
	E = c
	F = 1198
	G = va
	H = a8
	goto f
i3:
	Ul = m.Env.PyObject_SetItem(m, c, u8, a8)
	a = m.M
	u9 = Ul
	goto i4
i5:
	vb = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < vb {
		goto cg
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = vc
	if vc != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
cg:
	vd = 0
	eR = m.G1
	Um = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[471])))
	Un = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[292])))
	Uo = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[207])))
	Up = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[472])))
	ca = Fn6283(m, eR+729968, vd, Um, Un, Uo, Up)
	a = m.M
	if ca == 0 {
		y = t
		z = 1325
		A = vd
		goto d
	}
	Uq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	Ur = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Us = m.G9
	Ut = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[473])))
	if Ur != Us {
		goto i6
	}
	Uu = m.Env.PyDict_SetItem(m, c, ve, ca)
	a = m.M
	vf = Uu
i7:
	vg = 0
	if vg <= vf {
		goto i8
	}
	E = c
	F = 1325
	G = vg
	H = ca
	goto f
i6:
	Uv = m.Env.PyObject_SetItem(m, c, ve, ca)
	a = m.M
	vf = Uv
	goto i7
i8:
	vh = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < vh {
		goto ch
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = vi
	if vi != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ch:
	vj = 0
	eS = m.G1
	Uw = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[474])))
	Ux = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[292])))
	Uy = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[207])))
	Uz = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[475])))
	cb = Fn6283(m, eS+729984, vj, Uw, Ux, Uy, Uz)
	a = m.M
	if cb == 0 {
		y = t
		z = 1329
		A = vj
		goto d
	}
	UA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	UB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	UC = m.G9
	UD = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(UD)+uint32(_consts[476])))
	if UB != UC {
		goto i9
	}
	UE = m.Env.PyDict_SetItem(m, c, vk, cb)
	a = m.M
	vl = UE
ja:
	vm = 0
	if vm <= vl {
		goto jb
	}
	E = c
	F = 1329
	G = vm
	H = cb
	goto f
i9:
	UF = m.Env.PyObject_SetItem(m, c, vk, cb)
	a = m.M
	vl = UF
	goto ja
jb:
	vn = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < vn {
		goto ci
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = vo
	if vo != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ci:
	vp = 0
	eT = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[477])))
	UH = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[292])))
	UI = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[207])))
	UJ = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[478])))
	cc = Fn6283(m, eT+730000, vp, UG, UH, UI, UJ)
	a = m.M
	if cc == 0 {
		y = t
		z = 1338
		A = vp
		goto d
	}
	UK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cc)
	a = m.M
	UL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	UM = m.G9
	UN = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(UN)+uint32(_consts[479])))
	if UL != UM {
		goto jc
	}
	UO = m.Env.PyDict_SetItem(m, c, vq, cc)
	a = m.M
	vr = UO
jd:
	vs = 0
	if vs <= vr {
		goto je
	}
	E = c
	F = 1338
	G = vs
	H = cc
	goto f
jc:
	UP = m.Env.PyObject_SetItem(m, c, vq, cc)
	a = m.M
	vr = UP
	goto jd
je:
	vt = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < vt {
		goto cj
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = vu
	if vu != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
cj:
	vv = 0
	eU = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[480])))
	UR = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[292])))
	US = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[207])))
	UT = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[481])))
	cd = Fn6283(m, eU+730016, vv, UQ, UR, US, UT)
	a = m.M
	if cd == 0 {
		y = t
		z = 1346
		A = vv
		goto d
	}
	UU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	UV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	UW = m.G9
	UX = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[482])))
	if UV != UW {
		goto jf
	}
	UY = m.Env.PyDict_SetItem(m, c, vw, cd)
	a = m.M
	vx = UY
jg:
	vy = 0
	if vy <= vx {
		goto jh
	}
	E = c
	F = 1346
	G = vy
	H = cd
	goto f
jf:
	UZ = m.Env.PyObject_SetItem(m, c, vw, cd)
	a = m.M
	vx = UZ
	goto jg
jh:
	vz = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < vz {
		goto ck
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = vA
	if vA != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ck:
	vB = 0
	eV = m.G1
	U0 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[483])))
	U1 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[292])))
	U2 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[207])))
	U3 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[484])))
	ce = Fn6283(m, eV+730032, vB, U0, U1, U2, U3)
	a = m.M
	if ce == 0 {
		y = t
		z = 1354
		A = vB
		goto d
	}
	U4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	U5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U6 = m.G9
	U7 = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(U7)+uint32(_consts[485])))
	if U5 != U6 {
		goto ji
	}
	U8 = m.Env.PyDict_SetItem(m, c, vC, ce)
	a = m.M
	vD = U8
jj:
	vE = 0
	if vE <= vD {
		goto jk
	}
	E = c
	F = 1354
	G = vE
	H = ce
	goto f
ji:
	U9 = m.Env.PyObject_SetItem(m, c, vC, ce)
	a = m.M
	vD = U9
	goto jj
jk:
	vF = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < vF {
		goto cl
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = vG
	if vG != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
cl:
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		y = t
		z = 1382
		A = 0
		goto d
	}
	vH = 1382
	Va = m.G1
	Vb = *(*int32)(unsafe.Add(a, uint32(Va)+uint32(_consts[486])))
	Vc = m.G11
	Vd = m.Env.PyDict_SetItem(m, a9, Vb, Vc)
	a = m.M
	if Vd < 0 {
		bn = c
		bo = vH
		bp = a9
		goto m
	}
	eW = m.G1
	vI = 0
	Ve = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[487])))
	Vf = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[292])))
	Vg = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[207])))
	Vh = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[488])))
	aN = Fn6283(m, eW+730048, vI, Ve, Vf, Vg, Vh)
	a = m.M
	if aN == vI {
		fa = c
		fb = vH
		fc = a9
		goto w
	}
	Vi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	Vj = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(Vj)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(aN)+64)) = iL
	vJ = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < vJ {
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(iL))) = vJ + 1
jl:
	*(*int32)(unsafe.Add(a, uint32(aN)+68)) = a9
	eX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eX {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eX + 1
	if eX == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eX
	if eX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
O:
	Vk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Vl = m.G9
	Vm = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(Vm)+uint32(_consts[489])))
	if Vk != Vl {
		goto jm
	}
	Vn = m.Env.PyDict_SetItem(m, c, vK, aN)
	a = m.M
	vL = Vn
jn:
	vM = 0
	if vM <= vL {
		goto jo
	}
	j = t
	k = c
	l = aN
	n = 1382
	o = 0
	p = vM
	goto b
jm:
	Vo = m.Env.PyObject_SetItem(m, c, vK, aN)
	a = m.M
	vL = Vo
	goto jn
jo:
	vN = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < vN {
		goto cm
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = vO
	if vO != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cm:
	eY = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[490])))
	Vq = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[292])))
	Vr = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[207])))
	Vs = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[491])))
	aw = Fn6283(m, eY+730064, 0, Vp, Vq, Vr, Vs)
	a = m.M
	if aw == 0 {
		iM = 0
		j = t
		k = c
		l = iM
		n = 1395
		o = iM
		p = iM
		goto b
	}
	Vt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	Vu = m.G1
	Vv = *(*int32)(unsafe.Add(a, uint32(Vu)+uint32(_consts[310])))
	vP = 0
	vQ = m.Env.PyObject_CallObject(m, Vv, vP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+56)) = vQ
	if vQ == vP {
		goto bV
	}
	vR = m.Env.PyDict_New(m)
	a = m.M
	if vR == 0 {
		goto bV
	}
	Vw = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	*(*int32)(unsafe.Add(a, uint32(Vw)+8)) = vR
	Vx = m.G2
	*(*int32)(unsafe.Add(a, uint32(aw)+72)) = Vx + 3383
	Vy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Vz = m.G9
	VA = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(VA)+uint32(_consts[492])))
	if Vy != Vz {
		goto jp
	}
	VB = m.Env.PyDict_SetItem(m, c, vS, aw)
	a = m.M
	vT = VB
jq:
	if 0 <= vT {
		goto jr
	}
	vU = 0
	j = t
	k = c
	l = aw
	n = 1395
	o = vU
	p = vU
	goto b
jp:
	VC = m.Env.PyObject_SetItem(m, c, vS, aw)
	a = m.M
	vT = VC
	goto jq
jr:
	vV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < vV {
		goto cn
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = vW
	if vW != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cn:
	eZ = m.G1
	VD = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[493])))
	VE = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[292])))
	VF = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[207])))
	VG = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[494])))
	cf = Fn6283(m, eZ+730080, 0, VD, VE, VF, VG)
	a = m.M
	if cf == 0 {
		iN = 0
		j = t
		k = c
		l = iN
		n = 1400
		o = iN
		p = iN
		goto b
	}
	VH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cf)
	a = m.M
	VI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	VJ = m.G9
	VK = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[495])))
	if VI != VJ {
		goto js
	}
	VL = m.Env.PyDict_SetItem(m, c, vX, cf)
	a = m.M
	vY = VL
jt:
	if 0 <= vY {
		goto ju
	}
	vZ = 0
	j = t
	k = c
	l = cf
	n = 1400
	o = vZ
	p = vZ
	goto b
js:
	VM = m.Env.PyObject_SetItem(m, c, vX, cf)
	a = m.M
	vY = VM
	goto jt
ju:
	v0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < v0 {
		goto co
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = v1
	if v1 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
co:
	e0 = m.G1
	VN = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[496])))
	VO = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[292])))
	VP = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[207])))
	VQ = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[497])))
	cg = Fn6283(m, e0+730096, 0, VN, VO, VP, VQ)
	a = m.M
	if cg == 0 {
		iO = 0
		j = t
		k = c
		l = iO
		n = 1446
		o = iO
		p = iO
		goto b
	}
	VR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cg)
	a = m.M
	VS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	VT = m.G9
	VU = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(VU)+uint32(_consts[498])))
	if VS != VT {
		goto jv
	}
	VV = m.Env.PyDict_SetItem(m, c, v2, cg)
	a = m.M
	v3 = VV
jw:
	if 0 <= v3 {
		goto jx
	}
	v4 = 0
	j = t
	k = c
	l = cg
	n = 1446
	o = v4
	p = v4
	goto b
jv:
	VW = m.Env.PyObject_SetItem(m, c, v2, cg)
	a = m.M
	v3 = VW
	goto jw
jx:
	v5 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < v5 {
		goto cp
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = v6
	if v6 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
cp:
	v7 = m.G1
	VX = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[210])))
	VY = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[234])))
	VZ = m.G8
	cR = Fn6287(m, VZ, VY, VX, c)
	a = m.M
	if cR != 0 {
		goto hU
	}
	v8 = 0
	v9 = t
	wa = c
	wb = v8
	wc = v8
	goto hT
hV:
	wf = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < wf {
		goto cq
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = wg
	if wg != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
cq:
	wh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < wh {
		goto cr
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = wi
	if wi != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cr:
	dy = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6293(m, dy, b+92, b+72, b+68)
	a = m.M
	fQ = 0
	V4 = m.G1
	V5 = *(*int32)(unsafe.Add(a, uint32(V4)+uint32(_consts[499])))
	dz = Fn6276(m, V5, fQ, fQ)
	a = m.M
	if dz == fQ {
		goto cs
	}
	wj = m.G1
	V6 = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[207])))
	V7 = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[499])))
	V8 = m.Env.PyDict_SetItem(m, V6, V7, dz)
	a = m.M
	if V8 < 0 {
		goto cs
	}
	wk = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < wk {
		goto ct
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = wl
	if wl != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
ct:
	ba = 1516
	V9 = m.G1
	Wa = *(*int32)(unsafe.Add(a, uint32(V9)+uint32(_consts[234])))
	dA = Fn6279(m, Wa)
	a = m.M
	if dA != 0 {
		goto jy
	}
	j3 = 0
	j4 = ba
cu:
	DQ = 0
	j5 = DQ
	j6 = j3
	j7 = j4
	j8 = DQ
cv:
	D1 = 0
	dd = j5
	de = j6
	df = j7
	dg = D1
	dh = j8
	di = D1
r:
	abv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	abw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	abx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6297(m, dy, abv, abw, abx)
	a = m.M
	kj = dd
	kk = de
	kl = df
	km = dg
	kn = dh
	ko = di
	goto fu
cw:
	dd = DW
	de = DX
	df = DY
	dg = 0
	dh = DZ
	di = D0
	goto r
cx:
	DV = 0
	DW = DV
	DX = DS
	DY = DT
	DZ = DV
	D0 = DU
	goto cw
cy:
	dd = ax
	de = ac
	df = DR
	dg = ay
	dh = 0
	di = Z
	goto r
cz:
	DR = 1521
	goto cy
cA:
	Xc = m.G15
	Xd = *(*int32)(unsafe.Add(a, uint32(Xc)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Xd
	iY = 1
	T = m.Env.PyTuple_FromArray(m, b+96, iY)
	a = m.M
	if T != 0 {
		goto jz
	}
	fd = iY
	fe = 1548
	goto v
cs:
	W6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn6265(m, W6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Fn6265(m, dz)
	a = m.M
	W7 = m.G3
	W8 = *(*int32)(unsafe.Add(a, uint32(W7)))
	w2 = Fn6296(m, dy, W8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w2
	if w2 != 0 {
		goto jA
	}
	j3 = fQ
	j4 = 1512
	goto cu
jy:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dA
	Q = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if Q == 0 {
		wm = 0
		j5 = dA
		j6 = wm
		j7 = ba
		j8 = wm
		goto cv
	}
	wn = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < wn {
		goto cB
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = wo
	if wo != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
cB:
	wp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < wp {
		goto jB
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = wp + 1
jB:
	Z = Fn6284(m, Q)
	a = m.M
	if Z == 0 {
		j5 = Q
		j6 = Q
		j7 = ba
		j8 = 0
		goto cv
	}
	wq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < wq {
		goto cC
	}
	wr = wq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = wr
	if wr != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cC:
	ax = Fn6285(m, Z)
	a = m.M
	if ax == 0 {
		DS = Q
		DT = ba
		DU = Z
		goto cx
	}
	iP = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[500])))
	Wb = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[292])))
	Wc = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[501])))
	iQ = Fn6286(m, ax, Z, ws, ws, Wb, Wc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iQ
	if iQ == 0 {
		cT = Q
		cU = ba
		goto s
	}
	if Z == Q {
		goto jC
	}
	Wd = m.G1
	We = m.Env.PyDict_SetItemString(m, iQ, Wd+76538, Q)
	a = m.M
	if We < 0 {
		cT = Q
		cU = ba
		goto s
	}
jC:
	wt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < wt {
		goto cD
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = wu
	if wu != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cD:
	ac = m.Env.PyList_New(m, int32(0))
	a = m.M
	if ac != 0 {
		goto jD
	}
	cT = 0
	cU = ba
s:
	DW = ax
	DX = cT
	DY = cU
	DZ = 0
	D0 = Z
	goto cw
jE:
	WU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	Fn6290(m, ac, ci)
	a = m.M
	wN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < wN {
		goto cE
	}
	wO = wN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = wO
	if wO != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cE:
	wP = 0
	wQ = m.G1
	WV = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[207])))
	WW = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[500])))
	WX = m.Env.PyDict_SetItem(m, WV, WW, ci)
	a = m.M
	if wP <= WX {
		goto jF
	}
	dd = ax
	de = wP
	df = ba
	dg = ci
	dh = 0
	di = Z
	goto r
jD:
	Wf = m.G1
	Wg = *(*int32)(unsafe.Add(a, uint32(Wf)+uint32(_consts[254])))
	cS = Fn6279(m, Wg)
	a = m.M
	if cS == 0 {
		cT = ac
		cU = 1519
		goto s
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Wh = *(*int32)(unsafe.Add(a, uint32(iR)+4))
	Wi = m.G9
	Wj = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(Wj)+uint32(_consts[415])))
	if Wh != Wi {
		goto jG
	}
	Wk = m.Env.PyDict_SetItem(m, iR, wv, cS)
	a = m.M
	ww = Wk
jH:
	if 0 <= ww {
		goto jI
	}
	dd = ax
	de = ac
	df = 1519
	dg = cS
	dh = 0
	di = Z
	goto r
jG:
	Wl = m.Env.PyObject_SetItem(m, iR, wv, cS)
	a = m.M
	ww = Wl
	goto jH
jI:
	wx = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < wx {
		goto cF
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = wy
	if wy != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
cF:
	e1 = m.G1
	Wm = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[502])))
	Wn = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[292])))
	Wo = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[207])))
	Wp = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[503])))
	ay = Fn6283(m, e1+730112, 0, Wm, Wn, Wo, Wp)
	a = m.M
	if ay == 0 {
		cT = ac
		cU = 1521
		goto s
	}
	Wq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	Wr = m.G1
	Ws = *(*int32)(unsafe.Add(a, uint32(Wr)+uint32(_consts[310])))
	wz = 0
	wA = m.Env.PyObject_CallObject(m, Ws, wz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+56)) = wA
	if wA == wz {
		goto cz
	}
	Wt = m.G1
	Wu = *(*int32)(unsafe.Add(a, uint32(Wt)+uint32(_consts[227])))
	ch = Fn6279(m, Wu)
	a = m.M
	if ch == 0 {
		DR = 1522
		goto cy
	}
	Wv = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(Wv)+uint32(_consts[429])))
	Ww = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	wC = *(*int32)(unsafe.Add(a, uint32(Ww)+72))
	if wC == 0 {
		goto jJ
	}
	Wx = m.T0[wC].(func(*base.Module, int32, int32) int32)(m, ch, wB)
	a = m.M
	iS = Wx
jK:
	if iS != 0 {
		goto jL
	}
	dd = ax
	de = ac
	df = 1522
	dg = ay
	dh = ch
	di = Z
	goto r
jJ:
	Wy = m.Env.PyObject_GetAttr(m, ch, wB)
	a = m.M
	iS = Wy
	goto jK
jL:
	wD = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < wD {
		goto cG
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = wE
	if wE != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cG:
	Wz = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	*(*int32)(unsafe.Add(a, uint32(Wz)+8)) = iS
	WA = m.G2
	*(*int32)(unsafe.Add(a, uint32(ay)+72)) = WA + 3384
	iT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	WB = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	WC = m.G9
	WD = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[317])))
	if WB != WC {
		goto jM
	}
	WE = m.Env.PyDict_SetItem(m, iT, wF, ay)
	a = m.M
	wG = WE
jN:
	if wG < 0 {
		goto cz
	}
	wH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < wH {
		goto cH
	}
	wI = wH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = wI
	if wI != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cH:
	e2 = m.G1
	WG = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[504])))
	WH = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[292])))
	WI = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[207])))
	WJ = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[505])))
	bb = Fn6283(m, e2+730128, 0, WG, WH, WI, WJ)
	a = m.M
	if bb != 0 {
		goto jO
	}
	cT = ac
	cU = 1533
	goto s
jM:
	WF = m.Env.PyObject_SetItem(m, iT, wF, ay)
	a = m.M
	wG = WF
	goto jN
jO:
	WK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	WL = m.Env.PyList_Append(m, ac, bb)
	a = m.M
	iU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	WM = *(*int32)(unsafe.Add(a, uint32(iU)+4))
	WN = m.G9
	WO = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(WO)+uint32(_consts[451])))
	if WM != WN {
		goto jP
	}
	WP = m.Env.PyDict_SetItem(m, iU, wJ, bb)
	a = m.M
	wK = WP
jQ:
	if 0 <= wK {
		goto jR
	}
	dd = ax
	de = ac
	df = 1533
	dg = bb
	dh = 0
	di = Z
	goto r
jP:
	WQ = m.Env.PyObject_SetItem(m, iU, wJ, bb)
	a = m.M
	wK = WQ
	goto jQ
jR:
	wL = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < wL {
		goto cI
	}
	wM = wL + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = wM
	if wM != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cI:
	WR = m.G1
	WS = *(*int32)(unsafe.Add(a, uint32(WR)+uint32(_consts[500])))
	WT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ci = Fn6287(m, ax, WS, Z, WT)
	a = m.M
	if ci != 0 {
		goto jE
	}
	cT = ac
	cU = ba
	goto s
jF:
	wR = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < wR {
		goto cJ
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = wS
	if wS != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
cJ:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	wT = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < wT {
		goto cK
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = wU
	if wU != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	wV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < wV {
		goto cL
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = wW
	if wW != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
cL:
	wX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < wX {
		goto cM
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = wY
	if wY != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cM:
	wZ = 1546
	iW = 0
	WY = m.G1
	WZ = *(*int32)(unsafe.Add(a, uint32(WY)+uint32(_consts[251])))
	dB = Fn6279(m, WZ)
	a = m.M
	if dB == iW {
		j3 = iW
		j4 = wZ
		goto cu
	}
	W0 = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[500])))
	W2 = Fn6295(m, dB, W1)
	a = m.M
	if W2 == -1 {
		DS = iW
		DT = wZ
		DU = dB
		goto cx
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < w0 {
		goto cN
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = w1
	if w1 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
cN:
	W3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn6265(m, W3)
	a = m.M
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iX
	W4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6265(m, W4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iX
	W5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6265(m, W5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iX
	goto cA
jA:
	fR = *(*int32)(unsafe.Add(a, uint32(dy)+88))
	w3 = 0
	*(*int32)(unsafe.Add(a, uint32(dy)+88)) = w3
	if fR == w3 {
		goto P
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < w4 {
		goto P
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = w5
	if w5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
P:
	W9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Xa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Xb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6297(m, dy, W9, Xa, Xb)
	a = m.M
	goto cA
jz:
	w6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < w6 {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = w6 + 1
jS:
	w7 = Fn6284(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w7
	fS = 1548
	if w7 == 0 {
		j1 = fS
		fZ = T
		goto Q
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < w8 {
		goto cO
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = w9
	if w9 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cO:
	Xe = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aO = Fn6285(m, Xe)
	a = m.M
	if aO == 0 {
		db = fS
		dc = T
		goto q
	}
	xa = m.G1
	Xf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[235])))
	Xg = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[292])))
	xc = 0
	bc = Fn6286(m, aO, Xf, xb, xb, Xg, xc)
	a = m.M
	if bc == xc {
		fa = aO
		fb = fS
		fc = T
		goto w
	}
	Xh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Xh == T {
		goto cP
	}
	Xi = m.G1
	Xj = m.Env.PyDict_SetItemString(m, bc, Xi+76538, T)
	a = m.M
	if 0 <= Xj {
		goto cP
	}
	u = aO
	v = fS
	w = bc
	x = T
	goto c
Q:
	j2 = 0
	d = fZ
	e = j2
	f = j1
	g = j2
	h = j2
	i = fZ
	goto a
q:
	DP = 0
	u = DP
	v = db
	w = DP
	x = dc
	goto c
cP:
	xd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < xd {
		goto cQ
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = xe
	if xe != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cQ:
	Xk = m.G1
	Xl = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[235])))
	Xm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cV = Fn6287(m, aO, Xl, Xm, bc)
	a = m.M
	if cV == 0 {
		xf = 0
		j = iY
		k = aO
		l = xf
		n = 1548
		o = bc
		p = xf
		goto b
	}
	Xn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cV)
	a = m.M
	xg = 0
	xh = m.G1
	Xo = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[207])))
	Xp = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[235])))
	Xq = m.Env.PyDict_SetItem(m, Xo, Xp, cV)
	a = m.M
	if !(xg <= Xq) {
		d = aO
		e = 0
		f = 1548
		g = bc
		h = xg
		i = cV
		goto a
	}
	xi = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < xi {
		goto cR
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = xj
	if xj != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
cR:
	xk = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < xk {
		goto cS
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = xl
	if xl != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cS:
	xm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < xm {
		goto cT
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = xn
	if xn != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cT:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xo = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < xo {
		goto cU
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = xp
	if xp != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Xr = m.G1
	Xs = *(*int32)(unsafe.Add(a, uint32(Xr)+uint32(_consts[235])))
	i0 = Fn6279(m, Xs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i0
	if i0 == 0 {
		as = 1
		P = b
		at = 1553
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i0
	xq = 1
	ad = m.Env.PyTuple_FromArray(m, b+96, xq)
	a = m.M
	if ad != 0 {
		goto jT
	}
	xr = 0
	xw = xr
	xx = xr
jU:
	xy = 0
	j = xq
	k = xw
	l = xy
	n = 1553
	o = xx
	p = xy
	goto b
jV:
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xz = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < xz {
		goto cV
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = xA
	if xA != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
cV:
	xB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xB
	i3 = Fn6285(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i3
	if i3 != 0 {
		goto jW
	}
	cp = 1
	cq = ad
	cr = 0
	cs = 1553
	ct = aj
	cu = xB
	goto t
jT:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xs = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < xs {
		goto cW
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = xt
	if xt != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	xu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < xu {
		xv = ad
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = xu + 1
	Xt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xv = Xt
jX:
	aj = Fn6284(m, xv)
	a = m.M
	if aj != 0 {
		goto jV
	}
	xw = ad
	xx = 0
	goto jU
jW:
	xC = 0
	xD = 1
	xE = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[236])))
	Xu = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[292])))
	bd = Fn6286(m, i3, aj, xF, xF, Xu, xC)
	a = m.M
	if bd == 0 {
		j = xD
		k = ad
		l = 0
		n = 1553
		o = aj
		p = xC
		goto b
	}
	if aj == ad {
		goto jY
	}
	xG = 0
	Xv = m.G1
	Xw = m.Env.PyDict_SetItemString(m, bd, Xv+76538, ad)
	a = m.M
	if !(xG <= Xw) {
		d = ad
		e = 0
		f = 1553
		g = aj
		h = xG
		i = bd
		goto a
	}
jY:
	xH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < xH {
		goto cX
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = xI
	if xI != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cX:
	Xx = m.G1
	xJ = 1553
	Xy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Xz = *(*int32)(unsafe.Add(a, uint32(Xx)+uint32(_consts[236])))
	cW = Fn6287(m, Xy, Xz, aj, bd)
	a = m.M
	if cW == 0 {
		u = 0
		v = xJ
		w = aj
		x = bd
		goto c
	}
	XA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cW)
	a = m.M
	xK = m.G1
	XB = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[207])))
	XC = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[236])))
	XD = m.Env.PyDict_SetItem(m, XB, XC, cW)
	a = m.M
	if !(0 <= XD) {
		u = cW
		v = xJ
		w = aj
		x = bd
		goto c
	}
	xL = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < xL {
		goto cY
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = xM
	if xM != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
cY:
	xN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < xN {
		goto cZ
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = xO
	if xO != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cZ:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xP = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < xP {
		goto c0
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = xQ
	if xQ != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
c0:
	xR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xR
	xS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < xS {
		goto c1
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = xT
	if xT != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
c1:
	XE = m.G1
	XF = *(*int32)(unsafe.Add(a, uint32(XE)+uint32(_consts[235])))
	dC = Fn6279(m, XF)
	a = m.M
	if dC == 0 {
		aG = xD
		aH = xR
		aI = 1556
		aJ = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dC
	xU = 1
	xV = m.Env.PyTuple_FromArray(m, b+96, xU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xV
	if xV == 0 {
		f0 = xU
		f1 = 0
		f2 = 1556
		f3 = dC
		goto H
	}
	xW = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < xW {
		goto c2
	}
	xX = xW + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = xX
	if xX != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
c2:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < xY {
		goto jZ
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = xY + 1
jZ:
	xZ = 1
	aE = Fn6284(m, cX)
	a = m.M
	if aE == 0 {
		aG = xZ
		aH = 0
		aI = 1556
		aJ = cX
		goto l
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < x0 {
		goto c3
	}
	x1 = x0 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = x1
	if x1 != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
c3:
	i5 = 1556
	cj = Fn6285(m, aE)
	a = m.M
	if cj == 0 {
		db = i5
		dc = aE
		goto q
	}
	x2 = 0
	x3 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[241])))
	XG = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[292])))
	cY = Fn6286(m, cj, aE, x4, x4, XG, x2)
	a = m.M
	if cY == 0 {
		u = x2
		v = i5
		w = cj
		x = aE
		goto c
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aE == i6 {
		fT = i6
		goto j0
	}
	XH = m.G1
	XI = m.Env.PyDict_SetItemString(m, cY, XH+76538, i6)
	a = m.M
	if XI < 0 {
		goto R
	}
	XJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fT = XJ
j0:
	x5 = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < x5 {
		goto c4
	}
	x6 = x5 + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = x6
	if x6 != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
c4:
	x7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x7
	XK = m.G1
	XL = *(*int32)(unsafe.Add(a, uint32(XK)+uint32(_consts[241])))
	i7 = Fn6287(m, cj, XL, aE, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i7
	if i7 == x7 {
		goto R
	}
	XM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i7)
	a = m.M
	x8 = m.G1
	XN = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[207])))
	XO = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[241])))
	XP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	XQ = m.Env.PyDict_SetItem(m, XN, XO, XP)
	a = m.M
	if XQ < 0 {
		goto R
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	x9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < x9 {
		goto c5
	}
	ya = x9 + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = ya
	if ya != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	yb = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < yb {
		goto c6
	}
	yc = yb + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = yc
	if yc != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
c6:
	yd = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < yd {
		goto c7
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ye
	if ye != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
c7:
	yf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < yf {
		goto c8
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = yg
	if yg != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
c8:
	XR = m.G1
	XS = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[235])))
	dD = Fn6279(m, XS)
	a = m.M
	if dD != 0 {
		goto j1
	}
	fd = xZ
	fe = 1559
	goto v
R:
	u = cY
	v = i5
	w = cj
	x = aE
	goto c
j1:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dD
	yh = 1559
	U = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if U == 0 {
		jZ = yh
		j0 = dD
		goto S
	}
	yi = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < yi {
		goto c9
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = yj
	if yj != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
c9:
	yk = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < yk {
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = yk + 1
j2:
	ak = Fn6284(m, U)
	a = m.M
	if ak != 0 {
		goto j3
	}
	K = yh
	L = U
	N = U
	goto h
S:
	K = jZ
	L = 0
	N = j0
	goto h
j3:
	yl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < yl {
		goto da
	}
	ym = yl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ym
	if ym != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
da:
	yn = 1
	aP = Fn6285(m, ak)
	a = m.M
	if aP == 0 {
		yo = 0
		j = yn
		k = ak
		l = yo
		n = 1559
		o = U
		p = yo
		goto b
	}
	yp = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[237])))
	XT = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[292])))
	yr = 0
	i9 = Fn6286(m, aP, ak, yq, yq, XT, yr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i9
	ja = 1559
	if i9 == yr {
		goto db
	}
	if ak == U {
		goto j4
	}
	XU = m.G1
	XV = m.Env.PyDict_SetItemString(m, i9, XU+76538, U)
	a = m.M
	if XV < 0 {
		goto db
	}
j4:
	ys = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ys {
		goto dc
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = yt
	if yt != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
dc:
	e3 = m.G1
	XW = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[506])))
	XX = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[292])))
	XY = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[207])))
	XZ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[507])))
	ck = Fn6283(m, e3+730144, 0, XW, XX, XY, XZ)
	a = m.M
	if ck != 0 {
		goto j5
	}
	DN = 0
j6:
	DO = 0
	d = ak
	e = DO
	f = 1560
	g = DN
	h = DO
	i = aP
	goto a
db:
	u = ak
	v = ja
	w = U
	x = aP
	goto c
j5:
	X0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	X1 = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	X2 = m.G9
	X3 = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(X3)+uint32(_consts[317])))
	if X1 != X2 {
		goto j7
	}
	X4 = m.Env.PyDict_SetItem(m, jb, yu, ck)
	a = m.M
	yv = X4
j8:
	if 0 <= yv {
		goto j9
	}
	DN = ck
	goto j6
j7:
	X5 = m.Env.PyObject_SetItem(m, jb, yu, ck)
	a = m.M
	yv = X5
	goto j8
j9:
	yw = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < yw {
		goto dd
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = yx
	if yx != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
dd:
	X6 = m.G1
	X7 = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[237])))
	X8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cZ = Fn6287(m, aP, X7, ak, X8)
	a = m.M
	if cZ == 0 {
		DK = ak
		DL = ja
		DM = aP
		goto de
	}
	X9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cZ)
	a = m.M
	yy = m.G1
	Ya = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[207])))
	Yb = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[237])))
	Yc = m.Env.PyDict_SetItem(m, Ya, Yb, cZ)
	a = m.M
	if 0 <= Yc {
		goto ka
	}
	u = ak
	v = ja
	w = cZ
	x = aP
	goto c
de:
	E = DK
	F = DL
	G = 0
	H = DM
	goto f
ka:
	yz = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < yz {
		goto df
	}
	yA = yz + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = yA
	if yA != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
df:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	yB = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < yB {
		goto dg
	}
	yC = yB + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = yC
	if yC != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	yD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < yD {
		goto dh
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = yE
	if yE != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
dh:
	yF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < yF {
		goto di
	}
	yG = yF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = yG
	if yG != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
di:
	Yd = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[235])))
	dE = Fn6279(m, Ye)
	a = m.M
	if dE != 0 {
		goto kb
	}
	yH = 0
	yI = yn
	yJ = yH
	yK = yH
kc:
	yL = 0
	j = yI
	k = yJ
	l = yL
	n = 1564
	o = yK
	p = yL
	goto b
kd:
	yM = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < yM {
		goto dj
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = yN
	if yN != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
dj:
	yO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < yO {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = yO + 1
ke:
	yP = Fn6284(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = yP
	fU = 1564
	if yP == 0 {
		j1 = fU
		fZ = V
		goto Q
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < yQ {
		goto dk
	}
	yR = yQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = yR
	if yR != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
dk:
	Yf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aQ = Fn6285(m, Yf)
	a = m.M
	if aQ == 0 {
		db = fU
		dc = V
		goto q
	}
	yS = m.G1
	Yg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	yT = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[238])))
	Yh = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[292])))
	yU = 0
	be = Fn6286(m, aQ, Yg, yT, yT, Yh, yU)
	a = m.M
	if be == yU {
		fa = aQ
		fb = fU
		fc = V
		goto w
	}
	Yi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Yi == V {
		goto dl
	}
	Yj = m.G1
	Yk = m.Env.PyDict_SetItemString(m, be, Yj+76538, V)
	a = m.M
	if 0 <= Yk {
		goto dl
	}
	u = aQ
	v = fU
	w = be
	x = V
	goto c
kb:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dE
	jd = 1
	V = m.Env.PyTuple_FromArray(m, b+96, jd)
	a = m.M
	if V != 0 {
		goto kd
	}
	yI = jd
	yJ = dE
	yK = 0
	goto kc
dl:
	yV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < yV {
		goto dm
	}
	yW = yV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = yW
	if yW != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
dm:
	Yl = m.G1
	Ym = *(*int32)(unsafe.Add(a, uint32(Yl)+uint32(_consts[238])))
	Yn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c0 = Fn6287(m, aQ, Ym, Yn, be)
	a = m.M
	if c0 == 0 {
		yX = 0
		j = jd
		k = aQ
		l = yX
		n = 1564
		o = be
		p = yX
		goto b
	}
	Yo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c0)
	a = m.M
	yY = 0
	yZ = m.G1
	Yp = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[207])))
	Yq = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[238])))
	Yr = m.Env.PyDict_SetItem(m, Yp, Yq, c0)
	a = m.M
	if !(yY <= Yr) {
		d = aQ
		e = 0
		f = 1564
		g = be
		h = yY
		i = c0
		goto a
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < y0 {
		goto dn
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = y1
	if y1 != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
dn:
	y2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < y2 {
		goto do
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = y3
	if y3 != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
do:
	y4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < y4 {
		goto dp
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = y5
	if y5 != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
dp:
	je = *(*int32)(unsafe.Add(a, uint32(b)+84))
	y6 = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < y6 {
		goto dq
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = y7
	if y7 != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Ys = m.G1
	Yt = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[235])))
	jf = Fn6279(m, Yt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jf
	if jf == 0 {
		as = 1
		P = b
		at = 1567
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jf
	y8 = 1
	ae = m.Env.PyTuple_FromArray(m, b+96, y8)
	a = m.M
	if ae != 0 {
		goto kf
	}
	y9 = 0
	ze = y9
	zf = y9
kg:
	zg = 0
	j = y8
	k = ze
	l = zg
	n = 1567
	o = zf
	p = zg
	goto b
kh:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	zh = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < zh {
		goto dr
	}
	zi = zh + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = zi
	if zi != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
dr:
	zj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zj
	ji = Fn6285(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ji
	if ji != 0 {
		goto ki
	}
	cp = 1
	cq = ae
	cr = 0
	cs = 1567
	ct = al
	cu = zj
	goto t
kf:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	za = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < za {
		goto ds
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = zb
	if zb != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	zc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < zc {
		zd = ae
		goto kj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = zc + 1
	Yu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	zd = Yu
kj:
	al = Fn6284(m, zd)
	a = m.M
	if al != 0 {
		goto kh
	}
	ze = ae
	zf = 0
	goto kg
ki:
	zk = 0
	zl = 1
	zm = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[239])))
	Yv = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[292])))
	bf = Fn6286(m, ji, al, zn, zn, Yv, zk)
	a = m.M
	if bf == 0 {
		j = zl
		k = ae
		l = 0
		n = 1567
		o = al
		p = zk
		goto b
	}
	if al == ae {
		goto kk
	}
	zo = 0
	Yw = m.G1
	Yx = m.Env.PyDict_SetItemString(m, bf, Yw+76538, ae)
	a = m.M
	if !(zo <= Yx) {
		d = ae
		e = 0
		f = 1567
		g = al
		h = zo
		i = bf
		goto a
	}
kk:
	zp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < zp {
		goto dt
	}
	zq = zp + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = zq
	if zq != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
dt:
	Yy = m.G1
	zr = 1567
	Yz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	YA = *(*int32)(unsafe.Add(a, uint32(Yy)+uint32(_consts[239])))
	c1 = Fn6287(m, Yz, YA, al, bf)
	a = m.M
	if c1 == 0 {
		u = 0
		v = zr
		w = al
		x = bf
		goto c
	}
	YB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c1)
	a = m.M
	zs = m.G1
	YC = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[207])))
	YD = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[239])))
	YE = m.Env.PyDict_SetItem(m, YC, YD, c1)
	a = m.M
	if !(0 <= YE) {
		u = c1
		v = zr
		w = al
		x = bf
		goto c
	}
	zt = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < zt {
		goto du
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = zu
	if zu != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
du:
	zv = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < zv {
		goto dv
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = zw
	if zw != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
dv:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	zx = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < zx {
		goto dw
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = zy
	if zy != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
dw:
	zz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zz
	zA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < zA {
		goto dx
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = zB
	if zB != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
dx:
	YF = m.G1
	YG = *(*int32)(unsafe.Add(a, uint32(YF)+uint32(_consts[235])))
	dF = Fn6279(m, YG)
	a = m.M
	if dF == 0 {
		aG = zl
		aH = zz
		aI = 1570
		aJ = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dF
	zC = 1
	zD = m.Env.PyTuple_FromArray(m, b+96, zC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zD
	if zD == 0 {
		f0 = zC
		f1 = 0
		f2 = 1570
		f3 = dF
		goto H
	}
	zE = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < zE {
		goto dy
	}
	zF = zE + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = zF
	if zF != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
dy:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	zG = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < zG {
		goto kl
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = zG + 1
kl:
	zH = 1
	aa = Fn6284(m, c2)
	a = m.M
	if aa == 0 {
		aG = zH
		aH = 0
		aI = 1570
		aJ = c2
		goto l
	}
	zI = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < zI {
		goto dz
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = zJ
	if zJ != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
dz:
	jk = 1570
	az = Fn6285(m, aa)
	a = m.M
	if az == 0 {
		db = jk
		dc = aa
		goto q
	}
	zK = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[240])))
	YH = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[292])))
	I = Fn6286(m, az, aa, zL, zL, YH, 0)
	a = m.M
	if I == 0 {
		K = jk
		L = az
		N = aa
		goto h
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa == jl {
		fV = jl
		goto km
	}
	YI = m.G1
	YJ = m.Env.PyDict_SetItemString(m, I, YI+76538, jl)
	a = m.M
	if YJ < 0 {
		goto T
	}
	YK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fV = YK
km:
	zM = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < zM {
		goto dA
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = zN
	if zN != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
dA:
	jm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jm
	e4 = m.G1
	YL = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[508])))
	YM = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[292])))
	YN = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[207])))
	YO = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[509])))
	jn = Fn6283(m, e4+730160, jm, YL, YM, YN, YO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jn
	if jn == jm {
		goto dB
	}
	YP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jn)
	a = m.M
	YQ = m.G1
	YR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jo = *(*int32)(unsafe.Add(a, uint32(YQ)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(YR)+64)) = jo
	zO = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < zO {
		goto kn
	}
	*(*int32)(unsafe.Add(a, uint32(jo))) = zO + 1
kn:
	YS = *(*int32)(unsafe.Add(a, uint32(I)+4))
	YT = m.G9
	YU = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(YU)+uint32(_consts[317])))
	zQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if YS != YT {
		goto ko
	}
	YV = m.Env.PyDict_SetItem(m, I, zP, zQ)
	a = m.M
	zR = YV
kp:
	if zR < 0 {
		goto dB
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	zS = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < zS {
		goto dC
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(jp))) = zT
	if zT != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
dC:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jq
	e5 = m.G1
	YX = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[510])))
	YY = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[292])))
	YZ = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[207])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[511])))
	jr = Fn6283(m, e5+730176, jq, YX, YY, YZ, Y0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jr
	if jr == jq {
		goto dD
	}
	Y1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jr)
	a = m.M
	Y2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Y3 = m.G9
	Y4 = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(Y4)+uint32(_consts[512])))
	zV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y2 != Y3 {
		goto kq
	}
	Y5 = m.Env.PyDict_SetItem(m, I, zU, zV)
	a = m.M
	zW = Y5
kr:
	if zW < 0 {
		goto dD
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)+84))
	zX = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < zX {
		goto dE
	}
	zY = zX + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = zY
	if zY != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
dE:
	zZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zZ
	z0 = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[513])))
	jt = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[514])))
	Y7 = *(*int32)(unsafe.Add(a, uint32(jt)+4))
	z2 = *(*int32)(unsafe.Add(a, uint32(Y7)+72))
	if z2 == zZ {
		goto ks
	}
	Y8 = m.T0[z2].(func(*base.Module, int32, int32) int32)(m, jt, z1)
	a = m.M
	e6 = Y8
kt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e6
	if e6 != 0 {
		goto ku
	}
	z3 = 0
	d = I
	e = z3
	f = 1582
	g = az
	h = z3
	i = aa
	goto a
T:
	u = I
	v = jk
	w = az
	x = aa
	goto c
dB:
	DJ = 0
	d = I
	e = DJ
	f = 1571
	g = az
	h = DJ
	i = aa
	goto a
ko:
	YW = m.Env.PyObject_SetItem(m, I, zP, zQ)
	a = m.M
	zR = YW
	goto kp
dD:
	DI = 0
	d = I
	e = DI
	f = 1575
	g = az
	h = DI
	i = aa
	goto a
kq:
	Y6 = m.Env.PyObject_SetItem(m, I, zU, zV)
	a = m.M
	zW = Y6
	goto kr
ks:
	Y9 = m.Env.PyObject_GetAttr(m, jt, z1)
	a = m.M
	e6 = Y9
	goto kt
ku:
	Za = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Zb = m.G9
	Zc = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(Zc)+uint32(_consts[513])))
	if Za != Zb {
		goto kv
	}
	Zd = m.Env.PyDict_SetItem(m, I, z4, e6)
	a = m.M
	z5 = Zd
kw:
	if 0 <= z5 {
		goto kx
	}
	z6 = 0
	d = I
	e = z6
	f = 1582
	g = az
	h = z6
	i = aa
	goto a
kv:
	Ze = m.Env.PyObject_SetItem(m, I, z4, e6)
	a = m.M
	z5 = Ze
	goto kw
kx:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+84))
	z7 = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < z7 {
		goto dF
	}
	z8 = z7 + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = z8
	if z8 != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
dF:
	z9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z9
	Zf = m.G1
	Zg = *(*int32)(unsafe.Add(a, uint32(Zf)+uint32(_consts[240])))
	jv = Fn6287(m, az, Zg, aa, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jv
	if jv == z9 {
		goto T
	}
	Zh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jv)
	a = m.M
	Aa = m.G1
	Zi = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[207])))
	Zj = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[240])))
	Zk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Zl = m.Env.PyDict_SetItem(m, Zi, Zj, Zk)
	a = m.M
	if Zl < 0 {
		goto T
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ab = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < Ab {
		goto dG
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = Ac
	if Ac != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Ad {
		goto dH
	}
	Ae = Ad + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = Ae
	if Ae != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
dH:
	Af = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < Af {
		goto dI
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = Ag
	if Ag != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
dI:
	Ah = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < Ah {
		goto dJ
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = Ai
	if Ai != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
dJ:
	Zm = m.G1
	Zn = *(*int32)(unsafe.Add(a, uint32(Zm)+uint32(_consts[235])))
	dG = Fn6279(m, Zn)
	a = m.M
	if dG == 0 {
		fd = zH
		fe = 1584
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dG
	Aj = 1584
	W = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if W == 0 {
		jZ = Aj
		j0 = dG
		goto S
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < Ak {
		goto dK
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = Al
	if Al != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
dK:
	Am = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < Am {
		goto ky
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = Am + 1
ky:
	aA = Fn6284(m, W)
	a = m.M
	if aA == 0 {
		K = Aj
		L = W
		N = W
		goto h
	}
	An = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < An {
		goto dL
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = Ao
	if Ao != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
dL:
	Ap = 1
	bg = Fn6285(m, aA)
	a = m.M
	if bg == 0 {
		Aq = 0
		j = Ap
		k = aA
		l = Aq
		n = 1584
		o = W
		p = Aq
		goto b
	}
	Ar = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[242])))
	Zo = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[292])))
	At = 0
	jx = Fn6286(m, bg, aA, As, As, Zo, At)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jx
	jy = 1584
	if jx == At {
		goto dM
	}
	if aA == W {
		goto kz
	}
	Zp = m.G1
	Zq = m.Env.PyDict_SetItemString(m, jx, Zp+76538, W)
	a = m.M
	if Zq < 0 {
		goto dM
	}
kz:
	Au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < Au {
		goto dN
	}
	Av = Au + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = Av
	if Av != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
dN:
	Zr = m.G1
	Zs = *(*int32)(unsafe.Add(a, uint32(Zr)+uint32(_consts[242])))
	Zt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c3 = Fn6287(m, bg, Zs, aA, Zt)
	a = m.M
	if c3 == 0 {
		DK = aA
		DL = jy
		DM = bg
		goto de
	}
	Zu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c3)
	a = m.M
	Aw = m.G1
	Zv = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[207])))
	Zw = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[242])))
	Zx = m.Env.PyDict_SetItem(m, Zv, Zw, c3)
	a = m.M
	if 0 <= Zx {
		goto kA
	}
	u = aA
	v = jy
	w = c3
	x = bg
	goto c
dM:
	u = aA
	v = jy
	w = W
	x = bg
	goto c
kA:
	Ax = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < Ax {
		goto dO
	}
	Ay = Ax + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = Ay
	if Ay != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
dO:
	jz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Az = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < Az {
		goto dP
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = AA
	if AA != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	AB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < AB {
		goto dQ
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = AC
	if AC != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
dQ:
	AD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < AD {
		goto dR
	}
	AE = AD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = AE
	if AE != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
dR:
	Zy = m.G1
	Zz = *(*int32)(unsafe.Add(a, uint32(Zy)+uint32(_consts[242])))
	dH = Fn6279(m, Zz)
	a = m.M
	if dH != 0 {
		goto kB
	}
	AF = 0
	AG = Ap
	AH = AF
	AI = AF
kC:
	AJ = 0
	j = AG
	k = AH
	l = AJ
	n = 1587
	o = AI
	p = AJ
	goto b
kD:
	AK = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < AK {
		goto dS
	}
	AL = AK + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = AL
	if AL != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
dS:
	AM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < AM {
		goto kE
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = AM + 1
kE:
	AN = Fn6284(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = AN
	fW = 1587
	if AN == 0 {
		j1 = fW
		fZ = X
		goto Q
	}
	AO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < AO {
		goto dT
	}
	AP = AO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = AP
	if AP != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
dT:
	ZA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aR = Fn6285(m, ZA)
	a = m.M
	if aR == 0 {
		db = fW
		dc = X
		goto q
	}
	AQ = m.G1
	ZB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[243])))
	ZC = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[292])))
	AS = 0
	bh = Fn6286(m, aR, ZB, AR, AR, ZC, AS)
	a = m.M
	if bh == AS {
		fa = aR
		fb = fW
		fc = X
		goto w
	}
	ZD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ZD == X {
		goto dU
	}
	ZE = m.G1
	ZF = m.Env.PyDict_SetItemString(m, bh, ZE+76538, X)
	a = m.M
	if 0 <= ZF {
		goto dU
	}
	u = aR
	v = fW
	w = bh
	x = X
	goto c
kB:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dH
	jA = 1
	X = m.Env.PyTuple_FromArray(m, b+96, jA)
	a = m.M
	if X != 0 {
		goto kD
	}
	AG = jA
	AH = dH
	AI = 0
	goto kC
dU:
	AT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < AT {
		goto dV
	}
	AU = AT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = AU
	if AU != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
dV:
	ZG = m.G1
	ZH = *(*int32)(unsafe.Add(a, uint32(ZG)+uint32(_consts[243])))
	ZI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c4 = Fn6287(m, aR, ZH, ZI, bh)
	a = m.M
	if c4 == 0 {
		AV = 0
		j = jA
		k = aR
		l = AV
		n = 1587
		o = bh
		p = AV
		goto b
	}
	ZJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
	a = m.M
	AW = 0
	AX = m.G1
	ZK = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[207])))
	ZL = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[243])))
	ZM = m.Env.PyDict_SetItem(m, ZK, ZL, c4)
	a = m.M
	if !(AW <= ZM) {
		d = aR
		e = 0
		f = 1587
		g = bh
		h = AW
		i = c4
		goto a
	}
	AY = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < AY {
		goto dW
	}
	AZ = AY + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = AZ
	if AZ != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
dW:
	A0 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < A0 {
		goto dX
	}
	A1 = A0 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = A1
	if A1 != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
dX:
	A2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < A2 {
		goto dY
	}
	A3 = A2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = A3
	if A3 != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
dY:
	jB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	A4 = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < A4 {
		goto dZ
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = A5
	if A5 != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ZN = m.G1
	ZO = *(*int32)(unsafe.Add(a, uint32(ZN)+uint32(_consts[242])))
	jC = Fn6279(m, ZO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jC
	if jC == 0 {
		as = 1
		P = b
		at = 1590
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jC
	A6 = 1
	af = m.Env.PyTuple_FromArray(m, b+96, A6)
	a = m.M
	if af != 0 {
		goto kF
	}
	A7 = 0
	Bc = A7
	Bd = A7
kG:
	Be = 0
	j = A6
	k = Bc
	l = Be
	n = 1590
	o = Bd
	p = Be
	goto b
kH:
	jE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Bf = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < Bf {
		goto d0
	}
	Bg = Bf + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = Bg
	if Bg != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
d0:
	Bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Bh
	jF = Fn6285(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jF
	if jF != 0 {
		goto kI
	}
	cp = 1
	cq = af
	cr = 0
	cs = 1590
	ct = am
	cu = Bh
	goto t
kF:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	A8 = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < A8 {
		goto d1
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = A9
	if A9 != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	Ba = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < Ba {
		Bb = af
		goto kJ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = Ba + 1
	ZP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Bb = ZP
kJ:
	am = Fn6284(m, Bb)
	a = m.M
	if am != 0 {
		goto kH
	}
	Bc = af
	Bd = 0
	goto kG
kI:
	Bi = 0
	Bj = 1
	Bk = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[244])))
	ZQ = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[292])))
	bi = Fn6286(m, jF, am, Bl, Bl, ZQ, Bi)
	a = m.M
	if bi == 0 {
		j = Bj
		k = af
		l = Bi
		n = 1590
		o = am
		p = 0
		goto b
	}
	if am == af {
		goto kK
	}
	Bm = 0
	ZR = m.G1
	ZS = m.Env.PyDict_SetItemString(m, bi, ZR+76538, af)
	a = m.M
	if !(Bm <= ZS) {
		d = af
		e = Bm
		f = 1590
		g = am
		h = 0
		i = bi
		goto a
	}
kK:
	Bn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < Bn {
		goto d2
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = Bo
	if Bo != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
d2:
	ZT = m.G1
	Bp = 1590
	ZU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ZV = *(*int32)(unsafe.Add(a, uint32(ZT)+uint32(_consts[244])))
	c5 = Fn6287(m, ZU, ZV, am, bi)
	a = m.M
	if c5 == 0 {
		u = 0
		v = Bp
		w = am
		x = bi
		goto c
	}
	ZW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c5)
	a = m.M
	Bq = m.G1
	ZX = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[207])))
	ZY = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[244])))
	ZZ = m.Env.PyDict_SetItem(m, ZX, ZY, c5)
	a = m.M
	if !(0 <= ZZ) {
		u = c5
		v = Bp
		w = am
		x = bi
		goto c
	}
	Br = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < Br {
		goto d3
	}
	Bs = Br + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = Bs
	if Bs != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
d3:
	Bt = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Bt {
		goto d4
	}
	Bu = Bt + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = Bu
	if Bu != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
d4:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Bv = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < Bv {
		goto d5
	}
	Bw = Bv + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = Bw
	if Bw != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
d5:
	Bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Bx
	By = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < By {
		goto d6
	}
	Bz = By + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = Bz
	if Bz != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
d6:
	Z0 = m.G1
	Z1 = *(*int32)(unsafe.Add(a, uint32(Z0)+uint32(_consts[242])))
	dI = Fn6279(m, Z1)
	a = m.M
	if dI == 0 {
		aG = Bj
		aH = Bx
		aI = 1593
		aJ = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dI
	BA = 1
	BB = m.Env.PyTuple_FromArray(m, b+96, BA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = BB
	if BB == 0 {
		f0 = BA
		f1 = 0
		f2 = 1593
		f3 = dI
		goto H
	}
	BC = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < BC {
		goto d7
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = BD
	if BD != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
d7:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	BE = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < BE {
		goto kL
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = BE + 1
kL:
	BF = 1
	aF = Fn6284(m, c6)
	a = m.M
	if aF == 0 {
		aG = BF
		aH = 0
		aI = 1593
		aJ = c6
		goto l
	}
	BG = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < BG {
		goto d8
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = BH
	if BH != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
d8:
	jH = 1593
	cl = Fn6285(m, aF)
	a = m.M
	if cl == 0 {
		db = jH
		dc = aF
		goto q
	}
	BI = 0
	BJ = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[245])))
	Z2 = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[292])))
	c7 = Fn6286(m, cl, aF, BK, BK, Z2, BI)
	a = m.M
	if c7 == 0 {
		u = BI
		v = jH
		w = cl
		x = aF
		goto c
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aF == jI {
		fX = jI
		goto kM
	}
	Z3 = m.G1
	Z4 = m.Env.PyDict_SetItemString(m, c7, Z3+76538, jI)
	a = m.M
	if Z4 < 0 {
		goto U
	}
	Z5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fX = Z5
kM:
	BL = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < BL {
		goto d9
	}
	BM = BL + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = BM
	if BM != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
d9:
	BN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = BN
	Z6 = m.G1
	Z7 = *(*int32)(unsafe.Add(a, uint32(Z6)+uint32(_consts[245])))
	jJ = Fn6287(m, cl, Z7, aF, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jJ
	if jJ == BN {
		goto U
	}
	Z8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jJ)
	a = m.M
	BO = m.G1
	Z9 = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[207])))
	aaa = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[245])))
	aab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aac = m.Env.PyDict_SetItem(m, Z9, aaa, aab)
	a = m.M
	if aac < 0 {
		goto U
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	BP = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < BP {
		goto ea
	}
	BQ = BP + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = BQ
	if BQ != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	BR = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < BR {
		goto eb
	}
	BS = BR + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = BS
	if BS != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
eb:
	BT = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < BT {
		goto ec
	}
	BU = BT + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = BU
	if BU != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ec:
	BV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < BV {
		goto ed
	}
	BW = BV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = BW
	if BW != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ed:
	aad = m.G1
	aae = *(*int32)(unsafe.Add(a, uint32(aad)+uint32(_consts[235])))
	dJ = Fn6279(m, aae)
	a = m.M
	if dJ != 0 {
		goto kN
	}
	fd = BF
	fe = 1596
	goto v
U:
	u = c7
	v = jH
	w = cl
	x = aF
	goto c
kN:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dJ
	BX = 1596
	Y = m.Env.PyTuple_FromArray(m, b+96, int32(1))
	a = m.M
	if Y == 0 {
		jZ = BX
		j0 = dJ
		goto S
	}
	BY = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < BY {
		goto ee
	}
	BZ = BY + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = BZ
	if BZ != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
ee:
	B0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < B0 {
		goto kO
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = B0 + 1
kO:
	an = Fn6284(m, Y)
	a = m.M
	if an == 0 {
		K = BX
		L = Y
		N = Y
		goto h
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < B1 {
		goto ef
	}
	B2 = B1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = B2
	if B2 != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ef:
	B3 = 1
	aS = Fn6285(m, an)
	a = m.M
	if aS == 0 {
		B4 = 0
		j = B3
		k = an
		l = B4
		n = 1596
		o = Y
		p = B4
		goto b
	}
	B5 = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[246])))
	aaf = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[292])))
	B7 = 0
	jL = Fn6286(m, aS, an, B6, B6, aaf, B7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jL
	jM = 1596
	if jL == B7 {
		goto eg
	}
	if an == Y {
		goto kP
	}
	aag = m.G1
	aah = m.Env.PyDict_SetItemString(m, jL, aag+76538, Y)
	a = m.M
	if aah < 0 {
		goto eg
	}
kP:
	B8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < B8 {
		goto eh
	}
	B9 = B8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = B9
	if B9 != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
eh:
	e7 = m.G1
	aai = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[515])))
	aaj = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[292])))
	aak = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[207])))
	aal = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[516])))
	cm = Fn6283(m, e7+730192, 0, aai, aaj, aak, aal)
	a = m.M
	if cm != 0 {
		goto kQ
	}
	DG = 0
kR:
	DH = 0
	d = an
	e = DH
	f = 1597
	g = DG
	h = DH
	i = aS
	goto a
eg:
	u = an
	v = jM
	w = Y
	x = aS
	goto c
kQ:
	aam = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aan = *(*int32)(unsafe.Add(a, uint32(jN)+4))
	aao = m.G9
	aap = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(aap)+uint32(_consts[317])))
	if aan != aao {
		goto kS
	}
	aaq = m.Env.PyDict_SetItem(m, jN, Ca, cm)
	a = m.M
	Cb = aaq
kT:
	if 0 <= Cb {
		goto kU
	}
	DG = cm
	goto kR
kS:
	aar = m.Env.PyObject_SetItem(m, jN, Ca, cm)
	a = m.M
	Cb = aar
	goto kT
kU:
	Cc = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < Cc {
		goto ei
	}
	Cd = Cc + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = Cd
	if Cd != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ei:
	aas = m.G1
	aat = *(*int32)(unsafe.Add(a, uint32(aas)+uint32(_consts[246])))
	aau = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c8 = Fn6287(m, aS, aat, an, aau)
	a = m.M
	if c8 == 0 {
		jO = 0
		d = an
		e = jO
		f = jM
		g = jO
		h = jO
		i = aS
		goto a
	}
	aav = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c8)
	a = m.M
	Ce = m.G1
	aaw = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[207])))
	aax = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[246])))
	aay = m.Env.PyDict_SetItem(m, aaw, aax, c8)
	a = m.M
	if !(0 <= aay) {
		u = an
		v = jM
		w = c8
		x = aS
		goto c
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < Cf {
		goto ej
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = Cg
	if Cg != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
ej:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ch = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < Ch {
		goto ek
	}
	Ci = Ch + -1
	*(*int32)(unsafe.Add(a, uint32(jP))) = Ci
	if Ci != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, jP)
	a = m.M
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Cj = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Cj {
		goto el
	}
	Ck = Cj + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = Ck
	if Ck != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
el:
	Cl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < Cl {
		goto em
	}
	Cm = Cl + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = Cm
	if Cm != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
em:
	aaz = m.G1
	aaA = *(*int32)(unsafe.Add(a, uint32(aaz)+uint32(_consts[235])))
	dK = Fn6279(m, aaA)
	a = m.M
	if dK != 0 {
		goto kV
	}
	Cn = 0
	DC = B3
	DD = Cn
	DE = Cn
kW:
	DF = 0
	j = DC
	k = DD
	l = DF
	n = 1603
	o = DE
	p = DF
	goto b
kV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dK
	jQ = 1
	R = m.Env.PyTuple_FromArray(m, b+96, jQ)
	a = m.M
	if R == 0 {
		DC = jQ
		DD = dK
		DE = 0
		goto kW
	}
	Co = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < Co {
		goto en
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = Cp
	if Cp != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
en:
	Cq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Cq {
		goto kX
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = Cq + 1
kX:
	Cr = Fn6284(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Cr
	fY = 1603
	if Cr == 0 {
		jR = 0
		d = R
		e = jR
		f = fY
		g = jR
		h = jR
		i = R
		goto a
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Cs {
		goto eo
	}
	Ct = Cs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = Ct
	if Ct != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
eo:
	aaB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aT = Fn6285(m, aaB)
	a = m.M
	if aT == 0 {
		db = fY
		dc = R
		goto q
	}
	Cu = m.G1
	aaC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[247])))
	aaD = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[292])))
	Cw = 0
	aB = Fn6286(m, aT, aaC, Cv, Cv, aaD, Cw)
	a = m.M
	if aB == Cw {
		fa = aT
		fb = fY
		fc = R
		goto w
	}
	aaE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aaE == R {
		goto kY
	}
	aaF = m.G1
	aaG = m.Env.PyDict_SetItemString(m, aB, aaF+76538, R)
	a = m.M
	if !(0 <= aaG) {
		u = aT
		v = fY
		w = aB
		x = R
		goto c
	}
kY:
	Cx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Cx {
		goto ep
	}
	Cy = Cx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = Cy
	if Cy != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ep:
	Cz = 0
	e8 = m.G1
	aaH = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[517])))
	aaI = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[292])))
	aaJ = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[207])))
	aaK = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[518])))
	cn = Fn6283(m, e8+730208, Cz, aaH, aaI, aaJ, aaK)
	a = m.M
	if cn != 0 {
		goto kZ
	}
	DA = Cz
	DB = 1604
k0:
	j = jQ
	k = aT
	l = DA
	n = DB
	o = aB
	p = 0
	goto b
kZ:
	aaL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
	a = m.M
	aaM = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aaN = m.G9
	aaO = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(aaO)+uint32(_consts[317])))
	if aaM != aaN {
		goto k1
	}
	aaP = m.Env.PyDict_SetItem(m, aB, CA, cn)
	a = m.M
	CB = aaP
k2:
	CC = 0
	if CC <= CB {
		goto k3
	}
	Dx = CC
	Dy = 1604
	Dz = cn
k4:
	d = aT
	e = Dx
	f = Dy
	g = aB
	h = 0
	i = Dz
	goto a
k1:
	aaQ = m.Env.PyObject_SetItem(m, aB, CA, cn)
	a = m.M
	CB = aaQ
	goto k2
k3:
	CD = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < CD {
		goto eq
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = CE
	if CE != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
eq:
	aaR = m.G1
	aaS = *(*int32)(unsafe.Add(a, uint32(aaR)+uint32(_consts[247])))
	aaT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c9 = Fn6287(m, aT, aaS, aaT, aB)
	a = m.M
	if c9 == 0 {
		DA = 0
		DB = 1603
		goto k0
	}
	aaU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c9)
	a = m.M
	CF = 0
	CG = m.G1
	aaV = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[207])))
	aaW = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[247])))
	aaX = m.Env.PyDict_SetItem(m, aaV, aaW, c9)
	a = m.M
	if !(CF <= aaX) {
		Dx = CF
		Dy = 1603
		Dz = c9
		goto k4
	}
	CH = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < CH {
		goto er
	}
	CI = CH + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = CI
	if CI != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
er:
	CJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < CJ {
		goto es
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = CK
	if CK != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
es:
	CL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < CL {
		goto et
	}
	CM = CL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = CM
	if CM != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
et:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	CN = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < CN {
		goto eu
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = CO
	if CO != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aaY = m.G1
	aaZ = *(*int32)(unsafe.Add(a, uint32(aaY)+uint32(_consts[246])))
	jT = Fn6279(m, aaZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jT
	if jT == 0 {
		as = 1
		P = b
		at = 1608
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jT
	aa0 = m.G71
	aa1 = *(*int32)(unsafe.Add(a, uint32(aa0)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa1
	ag = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if ag != 0 {
		goto k5
	}
	CP = 0
	CU = CP
	CV = CP
k6:
	CW = 0
	j = 1
	k = CU
	l = CW
	n = 1608
	o = CV
	p = CW
	goto b
k7:
	jV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	CX = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < CX {
		goto ev
	}
	CY = CX + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = CY
	if CY != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
ev:
	CZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = CZ
	jW = Fn6285(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jW
	if jW != 0 {
		goto k8
	}
	cp = 1
	cq = ag
	cr = CZ
	cs = 1608
	ct = ah
	cu = 0
	goto t
k5:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	CQ = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < CQ {
		goto ew
	}
	CR = CQ + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = CR
	if CR != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	CS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < CS {
		CT = ag
		goto k9
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = CS + 1
	aa2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	CT = aa2
k9:
	ah = Fn6284(m, CT)
	a = m.M
	if ah != 0 {
		goto k7
	}
	CU = ag
	CV = 0
	goto k6
k8:
	C0 = 0
	C1 = 1
	C2 = m.G1
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[248])))
	aa3 = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[292])))
	ao = Fn6286(m, jW, ah, C3, C3, aa3, C0)
	a = m.M
	if ao == 0 {
		j = C1
		k = ag
		l = C0
		n = 1608
		o = ah
		p = 0
		goto b
	}
	if ah == ag {
		goto la
	}
	C4 = 0
	aa4 = m.G1
	aa5 = m.Env.PyDict_SetItemString(m, ao, aa4+76538, ag)
	a = m.M
	if !(C4 <= aa5) {
		d = ag
		e = C4
		f = 1608
		g = ah
		h = 0
		i = ao
		goto a
	}
la:
	C5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < C5 {
		goto ex
	}
	C6 = C5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = C6
	if C6 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ex:
	C7 = 0
	e9 = m.G1
	aa6 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[519])))
	aa7 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[292])))
	aa8 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[207])))
	aa9 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[520])))
	co = Fn6283(m, e9+730224, C7, aa6, aa7, aa8, aa9)
	a = m.M
	if co != 0 {
		goto lb
	}
	Dv = C7
lc:
	Dw = 0
	d = Dv
	e = Dw
	f = 1609
	g = ah
	h = Dw
	i = ao
	goto a
lb:
	aba = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	abb = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	abc = m.G9
	abd = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(abd)+uint32(_consts[317])))
	if abb != abc {
		goto ld
	}
	abe = m.Env.PyDict_SetItem(m, ao, C8, co)
	a = m.M
	C9 = abe
le:
	if 0 <= C9 {
		goto lf
	}
	Dv = co
	goto lc
ld:
	abf = m.Env.PyObject_SetItem(m, ao, C8, co)
	a = m.M
	C9 = abf
	goto le
lf:
	Da = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < Da {
		goto ey
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = Db
	if Db != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
ey:
	abg = m.G1
	Dc = 1608
	abh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	abi = *(*int32)(unsafe.Add(a, uint32(abg)+uint32(_consts[248])))
	da = Fn6287(m, abh, abi, ah, ao)
	a = m.M
	if da == 0 {
		u = 0
		v = Dc
		w = ah
		x = ao
		goto c
	}
	abj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, da)
	a = m.M
	Dd = m.G1
	abk = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[207])))
	abl = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[248])))
	abm = m.Env.PyDict_SetItem(m, abk, abl, da)
	a = m.M
	if !(0 <= abm) {
		u = da
		v = Dc
		w = ah
		x = ao
		goto c
	}
	De = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < De {
		goto ez
	}
	Df = De + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = Df
	if Df != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
ez:
	Dg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < Dg {
		goto eA
	}
	Dh = Dg + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = Dh
	if Dh != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
eA:
	jX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Di = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < Di {
		goto eB
	}
	Dj = Di + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = Dj
	if Dj != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Dk = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < Dk {
		goto eC
	}
	Dl = Dk + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = Dl
	if Dl != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
eC:
	abn = m.G1
	abo = *(*int32)(unsafe.Add(a, uint32(abn)+uint32(_consts[235])))
	dL = Fn6279(m, abo)
	a = m.M
	if dL != 0 {
		goto lg
	}
	Du = 0
lh:
	jY = 0
	j = C1
	k = jY
	l = jY
	n = 1614
	o = Du
	p = jY
	goto b
lg:
	Dm = m.G1
	abp = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[207])))
	abq = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[249])))
	abr = m.Env.PyDict_SetItem(m, abp, abq, dL)
	a = m.M
	if !(0 <= abr) {
		Du = dL
		goto lh
	}
	Dn = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < Dn {
		goto eD
	}
	Do = Dn + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = Do
	if Do != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
eD:
	dM = m.Env.PyDict_New(m)
	a = m.M
	if dM == 0 {
		Dp = 0
		kp = 1
		kq = Dp
		kr = Dp
		goto X
	}
	Dq = 0
	Dr = m.G1
	abs = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[207])))
	abt = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[521])))
	abu = m.Env.PyDict_SetItem(m, abs, abt, dM)
	a = m.M
	if !(Dq <= abu) {
		kp = 1
		kq = Dq
		kr = dM
		goto X
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < Ds {
		bq = b
		goto o
	}
	Dt = Ds + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = Dt
	if Dt != 0 {
		bq = b
		goto o
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
	bq = b
	goto o
fg:
	EB = EA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = EB
	if EB != 0 {
		j = 1
		k = d
		l = e
		n = f
		o = g
		p = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = 1
	k = d
	l = e
	n = f
	o = g
	p = h
	goto b
eI:
	abG = m.Env.PyErr_Occurred(m)
	a = m.M
	if abG != 0 {
		bq = P
		goto o
	}
	abH = m.G1
	abI = m.G3
	abJ = *(*int32)(unsafe.Add(a, uint32(abI)))
	m.Env.PyErr_SetString(m, abJ, abH+9556)
	a = m.M
	bq = P
	goto o
eK:
	EV = 0
	goto eL
}
func Fn6968(m *base.Module) int32 {
	a := m.M
	var B, b, l, C, n, D, o, E, F, G, H, I, J, e, K, p int32
	var L, q, N, O, P, Q, R, S, f, T, r, U, s, V, W, X int32
	var Y, Z, aa, g, ab, t, ac, u, ad, ae, af, ag, ah, ai, h, aj int32
	var v, ak, w, al, am, an, ao, ap, aq, i, ar, x, as, y, at, au int32
	var av, aw, ax, ay, j, az, z, aA, A, aB, aC, aD, aE, aF, aG, c int32
	var k, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = D, I, L, R, U, Z, ac, ah, ak, ap, as, ax, aA, aF
	B = m.G0
	b = B - 112
	m.G0 = b
	l = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[522])))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[523])))
	D = m.Env.PyObject_GetOptionalAttr(m, C, n, b+108)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[524]))) = o
		K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[522])))
		p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[525])))
		L = m.Env.PyObject_GetOptionalAttr(m, K, p, b+108)
		a = m.M
		q = *(*int32)(unsafe.Add(a, uint32(b)+108))
		if q != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[526]))) = q
			T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[522])))
			r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[527])))
			U = m.Env.PyObject_GetOptionalAttr(m, T, r, b+108)
			a = m.M
			s = *(*int32)(unsafe.Add(a, uint32(b)+108))
			if s != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[528]))) = s
				ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[522])))
				t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[529])))
				ac = m.Env.PyObject_GetOptionalAttr(m, ab, t, b+108)
				a = m.M
				u = *(*int32)(unsafe.Add(a, uint32(b)+108))
				if u != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[530]))) = u
					aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[522])))
					v = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[531])))
					ak = m.Env.PyObject_GetOptionalAttr(m, aj, v, b+108)
					a = m.M
					w = *(*int32)(unsafe.Add(a, uint32(b)+108))
					if w != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[532]))) = w
						ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[522])))
						x = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[533])))
						as = m.Env.PyObject_GetOptionalAttr(m, ar, x, b+108)
						a = m.M
						y = *(*int32)(unsafe.Add(a, uint32(b)+108))
						if y != 0 {
							j = m.G1
							*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[534]))) = y
							az = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[522])))
							z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[535])))
							aA = m.Env.PyObject_GetOptionalAttr(m, az, z, b+108)
							a = m.M
							A = *(*int32)(unsafe.Add(a, uint32(b)+108))
							if A != 0 {
								c = m.G1
								k = m.G9
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[536]))) = k
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[537]))) = k
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[538]))) = k
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[539]))) = A
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[540]))) = c + 892088
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[541]))) = c + 891820
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[542]))) = c + 891556
								d = 0
							} else {
								aB = m.Env.PyErr_Occurred(m)
								a = m.M
								if aB != 0 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
									aC = m.G1
									aD = m.G16
									aE = *(*int32)(unsafe.Add(a, uint32(aD)))
									aF = m.Env.PyErr_Format(m, aE, aC+64208, b+96)
									a = m.M
								}
								aG = m.G1
								*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[539]))) = 0
								d = -1
							}
						} else {
							at = m.Env.PyErr_Occurred(m)
							a = m.M
							if at != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
								au = m.G1
								av = m.G16
								aw = *(*int32)(unsafe.Add(a, uint32(av)))
								ax = m.Env.PyErr_Format(m, aw, au+64208, b+80)
								a = m.M
							}
							ay = m.G1
							*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[534]))) = 0
							d = -1
						}
					} else {
						al = m.Env.PyErr_Occurred(m)
						a = m.M
						if al != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
							am = m.G1
							an = m.G16
							ao = *(*int32)(unsafe.Add(a, uint32(an)))
							ap = m.Env.PyErr_Format(m, ao, am+64208, b+64)
							a = m.M
						}
						aq = m.G1
						*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[532]))) = 0
						d = -1
					}
				} else {
					ad = m.Env.PyErr_Occurred(m)
					a = m.M
					if ad != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
						ae = m.G1
						af = m.G16
						ag = *(*int32)(unsafe.Add(a, uint32(af)))
						ah = m.Env.PyErr_Format(m, ag, ae+64208, b+48)
						a = m.M
					}
					ai = m.G1
					*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[530]))) = 0
					d = -1
				}
			} else {
				V = m.Env.PyErr_Occurred(m)
				a = m.M
				if V != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
					W = m.G1
					X = m.G16
					Y = *(*int32)(unsafe.Add(a, uint32(X)))
					Z = m.Env.PyErr_Format(m, Y, W+64208, b+32)
					a = m.M
				}
				aa = m.G1
				*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[528]))) = 0
				d = -1
			}
		} else {
			N = m.Env.PyErr_Occurred(m)
			a = m.M
			if N != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
				O = m.G1
				P = m.G16
				Q = *(*int32)(unsafe.Add(a, uint32(P)))
				R = m.Env.PyErr_Format(m, Q, O+64208, b+16)
				a = m.M
			}
			S = m.G1
			*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[526]))) = 0
			d = -1
		}
	} else {
		E = m.Env.PyErr_Occurred(m)
		a = m.M
		if E != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			F = m.G1
			G = m.G16
			H = *(*int32)(unsafe.Add(a, uint32(G)))
			I = m.Env.PyErr_Format(m, H, F+64208, b)
			a = m.M
		}
		J = m.G1
		*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[524]))) = 0
		d = -1
	}
	m.G0 = b + 112
	return d
}
