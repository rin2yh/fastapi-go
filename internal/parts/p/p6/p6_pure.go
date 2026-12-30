//go:build !arm64 && !amd64

package p6

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p5"
	"math"
	"unsafe"
)

func Fn266(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cH, k1, b, eP, eQ, k2, eR, k3, cI, k4, k5, k6, eS, k7, aG, k8 int32
	var k9, eT, eU, eV, bA, eW, la, c, C, bB, s, t, bC, bD, bE, r int32
	var an, l, bF, bG, D, eX, o, eY, lb, bH, k, lc, ao, ld, cJ, bI int32
	var eZ, e0, bJ, e1, e2, e3, le, cK, e4, aH, lf, e5, e6, F, aI, e7 int32
	var e8, e9, lg, lh, li, cL, fa, cM, lj, lk, ll, lm, cN, ln, bK, lo int32
	var lp, lq, lr, ls, fb, lt, fc, u, lu, lv, cO, lw, cP, fd, lx, cQ int32
	var fe, cR, ff, fg, ly, lz, fh, ap, lA, lB, lC, bL, lD, p, lE, lF int32
	var lG, lH, lI, lJ, lK, fi, lL, lM, fj, lN, bM, W, bN, fk, cS, fl int32
	var cT, fm, fn, fo, fp, lO, bO, fq, fr, fs, ft, lP, fu, lQ, lR, cU int32
	var lS, lT, aJ, cV, fv, lU, fw, cW, lV, lW, lX, lY, lZ, fx, l3, l4 int32
	var l5, fy, l6, l7, cX, l8, l9, ma, fz, mb, mc, X, md, me, mf, fA int32
	var mg, mh, n, mi, mj, fB, fC, bb, cY, mk, fD, cZ, ml, mm, mn, fE int32
	var mo, mp, fF, bP, fG, c0, mq, bc, fH, fI, fJ, c1, fK, fL, mr, ms int32
	var fM, mt, mu, c2, mv, bd, fN, fO, fP, c3, fQ, fR, mw, mx, my, c4 int32
	var fS, fT, mz, bQ, mA, aR, mB, mC, fU, mD, mE, mF, mG, c5, mH, mI int32
	var bR, mJ, mK, mL, bS, mM, aS, mN, mO, fV, mP, mQ, mR, mS, mT, mU int32
	var mV, fW, bT, mW, aT, mX, mY, fX, mZ, m0, bU, bV, m1, aU, m2, m3 int32
	var fY, m4, m5, m6, m7, bW, m8, aV, m9, na, fZ, nb, nc, f0, c6, nd int32
	var ne, nf, f1, ng, nh, f2, bX, f3, c7, ni, be, f4, f5, f6, c8, f7 int32
	var f8, nj, nk, f9, nl, nm, c9, nn, bf, ga, gb, gc, da, gd, ge, no int32
	var np, nq, db, gf, gg, nr, dc, ns, nt, nu, gh, nv, nw, gi, bY, gj int32
	var dd, nx, bg, gk, gl, gm, de, gn, gp, ny, nz, gq, nA, nB, df, nC int32
	var bh, gr, gs, gt, dg, gu, gv, nD, nE, nF, dh, gw, gx, nG, di, nH int32
	var gy, bZ, nI, aW, nJ, nK, gz, nL, nM, dj, nN, nO, nP, gA, nQ, nR int32
	var b0, gB, gC, nS, nT, nU, dk, nV, nW, nX, gD, nY, nZ, gE, b1, gF int32
	var dl, n0, bi, gG, gH, gI, dm, gJ, gK, n1, n2, gL, n3, n4, dn, n5 int32
	var bj, gM, gN, gO, do, gP, gQ, n6, n7, n8, dp, gR, gS, n9, b2, oa int32
	var aX, ob, oc, gT, od, bk, Y, b3, oe, aY, of, og, gU, oh, oi, Z int32
	var oj, gV, b4, gW, ok, dq, ol, gX, om, on, dr, gY, gZ, oo, op, ds int32
	var oq, or, os, g0, ot, ou, b5, ov, aZ, ow, ox, g1, oy, oz, dt, oA int32
	var oB, oC, g2, oD, oE, du, oF, oG, oH, g3, oI, oJ, dv, oK, oL, oM int32
	var g4, oN, b6, oO, a0, oP, oQ, g5, oR, b7, oS, a1, oT, oU, g6, oV int32
	var dw, oW, oX, oY, g7, oZ, b8, o0, a2, o1, o2, g8, o3, b9, o4, a3 int32
	var o5, o6, g9, o7, ca, o8, a4, o9, pa, ha, pb, pc, pd, hb, pe, pf int32
	var hc, cb, hd, dx, pg, bl, he, hf, hg, dy, hh, hi, ph, pi, hj, pj int32
	var pk, dz, pl, bm, hk, hl, hm, dA, hn, ho, pm, pn, po, dB, hp, hq int32
	var pp, pq, pr, hr, ps, pt, hs, cc, ht, dC, pu, bn, hu, hv, hw, dD int32
	var hx, hy, pv, pw, hz, px, py, dE, pz, bo, hA, hB, hC, dF, hD, hE int32
	var pA, pB, pC, dG, hF, hG, pD, aK, hH, hI, hJ, hK, hL, pE, pF, aL int32
	var pG, cd, hM, hN, hO, pH, hP, dH, hQ, ce, dI, G, pI, pJ, cf, hR int32
	var dJ, pK, bp, hS, hT, hU, dK, hV, hW, pL, pM, hX, pN, pO, dL, pP int32
	var bq, hY, hZ, h0, dM, h1, h2, pQ, pR, pS, h3, dN, h4, pT, cg, dO int32
	var pU, a5, h5, h6, h7, h8, ch, h9, dP, pV, br, ia, ib, ic, dQ, id int32
	var ie, pW, pX, ig, pY, pZ, dR, p0, bs, ih, ii, ij, dS, ik, il, p1 int32
	var p2, p3, im, dT, in, p4, io, ip, a6, iq, dU, p5, p6, p7, ir, p8 int32
	var is, it, p9, E, dV, qa, ci, qb, qc, qd, qe, qf, cj, iu, qg, iv int32
	var v, qh, qi, qj, dW, qk, ql, qm, iw, qn, qo, qp, ck, qq, qr, qs int32
	var qt, qu, qv, qw, cl, qx, qy, qz, qA, qB, ix, qC, iy, w, qD, iz int32
	var qE, iA, qF, iB, qG, iC, qH, iD, x, qI, qJ, iE, qK, iF, qL, qM int32
	var qN, cm, qO, qP, qQ, qR, qS, iG, qT, iH, y, qU, iI, iJ, qV, iK int32
	var iL, iM, iN, dX, qW, qX, qY, iO, qZ, q0, z, iP, dY, q1, q2, aM int32
	var dZ, iQ, q3, iR, d0, iS, q4, q5, q6, q7, q8, q9, ra, rb, rc, cn int32
	var co, rd, re, rf, rg, rh, cp, iT, ri, iU, A, rj, rk, H, rl, iV int32
	var iW, d1, rm, iX, iY, rn, iZ, i0, aa, cq, i1, ro, d2, rp, i2, rq int32
	var rr, d3, i3, i4, rs, cr, rt, a7, ru, rv, i5, rw, rx, i6, ry, rz int32
	var rA, d4, rB, cs, rC, rD, rE, rF, rG, i7, rH, i8, B, rI, rJ, i9 int32
	var rK, ja, rL, ct, jb, jc, jd, je, d5, rM, rN, rO, jf, rP, rQ, cu int32
	var rR, a8, rS, rT, jg, rU, cv, rV, a9, rW, rX, jh, rY, d6, rZ, r0 int32
	var r1, ji, r2, r3, d7, r4, r5, r6, jj, r7, d8, r8, r9, sa, jk, sb int32
	var sc, q, d9, sd, se, sf, jl, sg, jm, jn, jo, jp, cw, ba, ea, sh int32
	var si, aN, eb, jq, sj, jr, ec, sk, sl, sm, sn, so, ed, cx, js, ee int32
	var sp, sq, cy, I, sr, ef, jt, ju, cz, ss, st, eg, eh, ei, ej, cA int32
	var su, jv, ek, sv, aO, el, jw, em, jx, sw, jy, en, eo, sx, sy, sz int32
	var sA, sB, jz, sC, jA, jB, sD, jC, jD, jE, sE, cB, ep, eq, er, cC int32
	var sF, jF, es, sG, aP, et, jG, eu, jH, sH, jI, ev, ew, sI, sJ, sK int32
	var sL, sM, jJ, sN, jK, jL, sO, jM, jN, jO, jP, jQ, ex, ey, jR, jS int32
	var jT, jU, jV, ez, jW, jX, eA, jY, jZ, eB, j0, sP, sQ, sR, j1, j2 int32
	var j3, eC, eD, j4, j5, j6, sS, j7, j8, j9, bt, sT, eE, ka, kb, eF int32
	var kc, kd, ke, kf, sU, kg, sV, sW, kh, ki, aQ, kj, kk, eG, kl, sX int32
	var sY, sZ, km, kn, ko, eH, eI, kp, kq, kr, s0, ks, kt, ku, bu, s1 int32
	var eJ, kv, kw, eK, kx, ky, kz, kA, s2, kB, kC, eL, s3, s4, kD, aq int32
	var s5, s6, s7, s8 int32
	var bv, kE, kF, ab, kG, kH, bw, d, e, f, g, h, i, j, ac, ar int64
	var ad, cD, ae, as, af, at, J, cE, au, cF, ag, av, ah, aw, K, ax int64
	var ai, ay, aj, az, L, aA, ak, aB, al, aC, N, aD, bx, by, O, P int64
	var Q, R, S, T, U, aE, V, am, aF, kI, kJ, eM, kK, bz, s9, ta int64
	var tb, tc, td, te, tf, tg, th, ti, tj, tk, kL, cG, kM, kN, tl, kO int64
	var tm, kP, kQ, tn, to, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz int64
	var tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP int64
	var tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2, t3, t4, t5 int64
	var t6, t7, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh, ui, uj, uk, ul int64
	var um, un, uo, up, uq, ur, us, ut, uu, uv, uw, ux, uy, uz, uA, uB int64
	var uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR int64
	var uS, uT, uU, uV, uW, uX, uY, uZ, u0, u1, u2, u3, u4, kR, u5, u6 int64
	var u7, u8, u9, va, vb, vc, vd, ve, vf, vg, vh, vi, vj, vk, vl, vm int64
	var vn, vo, vp, vq, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB, vC int64
	var vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM, vN, vO, vP, vQ, vR, vS int64
	var vT, vU, vV, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6, v7, v8 int64
	var v9, wa, wb, wc, wd, we, wf, wg, wh, wi, wj, wk, wl, wm, wn, wo int64
	var wp, wq, wr, ws, wt, wu, wv, ww, wx, wy, wz, wA, wB, wC, wD, wE int64
	var wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO, wP, wQ, wR, wS, wT, wU int64
	var wV, wW, wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6, eN, w7, w8, w9 int64
	var xa, xb, xc, xd, xe, xf, xg, xh, xi, xj, xk, xl, xm, xn, eO, xo int64
	var xp, xq, xr, xs, xt, xu, xv, xw, xx, xy, xz, xA, xB, xC, xD, xE int64
	var xF, xG, xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU int64
	var xV, xW, xX, xY, xZ, x0, kS, kT, kU, kV, x1, x2, x3, x4, x5, x6 int64
	var x7, x8, kW, kX, kY, kZ, x9, ya, yb, yc, yd, ye, yf, yg, yh, yi int64
	var yj, yk, yl, ym, yn, yo, yp, yq, yr, ys, yt, yu, yv, yw, yx, yy int64
	var yz, yA, yB, yC, yD, yE, yF, yG, yH, yI, yJ, yK, yL, yM, yN, yO int64
	var yP, yQ, yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0, y1, y2, y3, y4 int64
	var y5, y6, y7, y8, y9, za, zb, zc, zd, ze, zf, zg, zh, zi, zj, zk int64
	var zl, zm, zn, zo, zp, zq, zr, zs, zt, zu, zv, zw, k0 int64
	_, _, _, _, _ = ln, lM, pG, rB, sr
	cH = 0
	k1 = m.G0
	b = k1 - 496
	m.G0 = b
	eP = m.Env.PyList_New(m, cH)
	a = m.M
	if eP == cH {
		goto aB
	}
	eQ = m.Env.PyDict_New(m)
	a = m.M
	if eQ == 0 {
		goto aC
	}
	k2 = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[0])))
	if eR != 0 {
		cI = eR
		goto aD
	}
	k3 = Fn267(m)
	a = m.M
	cI = k3
aD:
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(cI)))
	eS = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[1])))
	if eS != 0 {
		aG = eS
		goto aE
	}
	k7 = Fn268(m)
	a = m.M
	aG = k7
aE:
	k8 = *(*int32)(unsafe.Add(a, uint32(k5)+12))
	k9 = m.T0[k8].(func(*base.Module, int32) int32)(m, k6)
	a = m.M
	bv = *(*int64)(unsafe.Add(a, uint32(aG+8)))
	kE = *(*int64)(unsafe.Add(a, uint32(aG)+56))
	kF = *(*int64)(unsafe.Add(a, uint32(aG)+32))
	ab = *(*int64)(unsafe.Add(a, uint32(aG)))
	kG = *(*int64)(unsafe.Add(a, uint32(aG)+48))
	kH = *(*int64)(unsafe.Add(a, uint32(aG)+40))
	eT = m.Env.Malloc(m, int32(4616))
	a = m.M
	if eT == 0 {
		goto aF
	}
	eU = eT + 4096
	base.MemoryFill(m, eU, int32(255), int32(520))
	eV = m.Env.Malloc(m, int32(2048))
	a = m.M
	if eV == 0 {
		goto aG
	}
	bA = m.Env.Malloc(m, int32(768))
	a = m.M
	if bA == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 64
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 256
	bw = bv ^ base.I64_extend_i32_u(k9)
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	i = 4278190080
	j = 8
	ac = -6364136223846793006
	ar = (bw<<(uint(d)%64) | bw&e<<(uint(f)%64) | (bw&g<<(uint(h)%64) | bw&i<<(uint(j)%64)) | (int64(uint64(bv)>>(uint(j)%64))&i | int64(uint64(bv)>>(uint(h)%64))&g | (int64(uint64(bv)>>(uint(f)%64))&e | int64(uint64(bv)>>(uint(d)%64))))) * ac
	ad = 3278503208170049880
	cD = ar<<(uint(d)%64) | ar&e<<(uint(f)%64) | (ar&g<<(uint(h)%64) | ar&i<<(uint(j)%64)) | (int64(uint64(ar)>>(uint(j)%64))&i | int64(uint64(ar)>>(uint(h)%64))&g | (int64(uint64(ar)>>(uint(f)%64))&e | int64(uint64(ar)>>(uint(d)%64)))) ^ bw*ad
	ae = cD ^ kE
	as = (ae<<(uint(d)%64) | ae&e<<(uint(f)%64) | (ae&g<<(uint(h)%64) | ae&i<<(uint(j)%64)) | (int64(uint64(ae)>>(uint(j)%64))&i | int64(uint64(ae)>>(uint(h)%64))&g | (int64(uint64(ae)>>(uint(f)%64))&e | int64(uint64(ae)>>(uint(d)%64))))) * ac
	af = ae*ad ^ (as<<(uint(d)%64) | as&e<<(uint(f)%64) | (as&g<<(uint(h)%64) | as&i<<(uint(j)%64)) | (int64(uint64(as)>>(uint(j)%64))&i | int64(uint64(as)>>(uint(h)%64))&g | (int64(uint64(as)>>(uint(f)%64))&e | int64(uint64(as)>>(uint(d)%64))))) ^ kF
	at = (af<<(uint(d)%64) | af&e<<(uint(f)%64) | (af&g<<(uint(h)%64) | af&i<<(uint(j)%64)) | (int64(uint64(af)>>(uint(j)%64))&i | int64(uint64(af)>>(uint(h)%64))&g | (int64(uint64(af)>>(uint(f)%64))&e | int64(uint64(af)>>(uint(d)%64))))) * ac
	J = at<<(uint(d)%64) | at&e<<(uint(f)%64) | (at&g<<(uint(h)%64) | at&i<<(uint(j)%64)) | (int64(uint64(at)>>(uint(j)%64))&i | int64(uint64(at)>>(uint(h)%64))&g | (int64(uint64(at)>>(uint(f)%64))&e | int64(uint64(at)>>(uint(d)%64)))) ^ af*ad
	cE = ab ^ -1
	au = (J<<(uint(d)%64) | J&e<<(uint(f)%64) | (J&g<<(uint(h)%64) | J&i<<(uint(j)%64)) | (int64(uint64(J)>>(uint(j)%64))&i | int64(uint64(J)>>(uint(h)%64))&g | (int64(uint64(J)>>(uint(f)%64))&e | int64(uint64(J)>>(uint(d)%64))))) * cE
	cF = ab<<(uint(d)%64) | ab&e<<(uint(f)%64) | (ab&g<<(uint(h)%64) | ab&i<<(uint(j)%64)) | (int64(uint64(ab)>>(uint(j)%64))&i | int64(uint64(ab)>>(uint(h)%64))&g | (int64(uint64(ab)>>(uint(f)%64))&e | int64(uint64(ab)>>(uint(d)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_rotl(au<<(uint(d)%64)|au&e<<(uint(f)%64)|(au&g<<(uint(h)%64)|au&i<<(uint(j)%64))|(int64(uint64(au)>>(uint(j)%64))&i|int64(uint64(au)>>(uint(h)%64))&g|(int64(uint64(au)>>(uint(f)%64))&e|int64(uint64(au)>>(uint(d)%64))))^J*cF, J)
	ag = cD ^ kG
	av = (ag<<(uint(d)%64) | ag&e<<(uint(f)%64) | (ag&g<<(uint(h)%64) | ag&i<<(uint(j)%64)) | (int64(uint64(ag)>>(uint(j)%64))&i | int64(uint64(ag)>>(uint(h)%64))&g | (int64(uint64(ag)>>(uint(f)%64))&e | int64(uint64(ag)>>(uint(d)%64))))) * ac
	ah = ag*ad ^ (av<<(uint(d)%64) | av&e<<(uint(f)%64) | (av&g<<(uint(h)%64) | av&i<<(uint(j)%64)) | (int64(uint64(av)>>(uint(j)%64))&i | int64(uint64(av)>>(uint(h)%64))&g | (int64(uint64(av)>>(uint(f)%64))&e | int64(uint64(av)>>(uint(d)%64))))) ^ kH
	aw = (ah<<(uint(d)%64) | ah&e<<(uint(f)%64) | (ah&g<<(uint(h)%64) | ah&i<<(uint(j)%64)) | (int64(uint64(ah)>>(uint(j)%64))&i | int64(uint64(ah)>>(uint(h)%64))&g | (int64(uint64(ah)>>(uint(f)%64))&e | int64(uint64(ah)>>(uint(d)%64))))) * ac
	K = aw<<(uint(d)%64) | aw&e<<(uint(f)%64) | (aw&g<<(uint(h)%64) | aw&i<<(uint(j)%64)) | (int64(uint64(aw)>>(uint(j)%64))&i | int64(uint64(aw)>>(uint(h)%64))&g | (int64(uint64(aw)>>(uint(f)%64))&e | int64(uint64(aw)>>(uint(d)%64)))) ^ ah*ad
	ax = (K<<(uint(d)%64) | K&e<<(uint(f)%64) | (K&g<<(uint(h)%64) | K&i<<(uint(j)%64)) | (int64(uint64(K)>>(uint(j)%64))&i | int64(uint64(K)>>(uint(h)%64))&g | (int64(uint64(K)>>(uint(f)%64))&e | int64(uint64(K)>>(uint(d)%64))))) * cE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_rotl(ax<<(uint(d)%64)|ax&e<<(uint(f)%64)|(ax&g<<(uint(h)%64)|ax&i<<(uint(j)%64))|(int64(uint64(ax)>>(uint(j)%64))&i|int64(uint64(ax)>>(uint(h)%64))&g|(int64(uint64(ax)>>(uint(f)%64))&e|int64(uint64(ax)>>(uint(d)%64))))^K*cF, K)
	ai = cD ^ kH
	ay = (ai<<(uint(d)%64) | ai&e<<(uint(f)%64) | (ai&g<<(uint(h)%64) | ai&i<<(uint(j)%64)) | (int64(uint64(ai)>>(uint(j)%64))&i | int64(uint64(ai)>>(uint(h)%64))&g | (int64(uint64(ai)>>(uint(f)%64))&e | int64(uint64(ai)>>(uint(d)%64))))) * ac
	aj = ai*ad ^ (ay<<(uint(d)%64) | ay&e<<(uint(f)%64) | (ay&g<<(uint(h)%64) | ay&i<<(uint(j)%64)) | (int64(uint64(ay)>>(uint(j)%64))&i | int64(uint64(ay)>>(uint(h)%64))&g | (int64(uint64(ay)>>(uint(f)%64))&e | int64(uint64(ay)>>(uint(d)%64))))) ^ kE
	az = (aj<<(uint(d)%64) | aj&e<<(uint(f)%64) | (aj&g<<(uint(h)%64) | aj&i<<(uint(j)%64)) | (int64(uint64(aj)>>(uint(j)%64))&i | int64(uint64(aj)>>(uint(h)%64))&g | (int64(uint64(aj)>>(uint(f)%64))&e | int64(uint64(aj)>>(uint(d)%64))))) * ac
	L = az<<(uint(d)%64) | az&e<<(uint(f)%64) | (az&g<<(uint(h)%64) | az&i<<(uint(j)%64)) | (int64(uint64(az)>>(uint(j)%64))&i | int64(uint64(az)>>(uint(h)%64))&g | (int64(uint64(az)>>(uint(f)%64))&e | int64(uint64(az)>>(uint(d)%64)))) ^ aj*ad
	aA = (L<<(uint(d)%64) | L&e<<(uint(f)%64) | (L&g<<(uint(h)%64) | L&i<<(uint(j)%64)) | (int64(uint64(L)>>(uint(j)%64))&i | int64(uint64(L)>>(uint(h)%64))&g | (int64(uint64(L)>>(uint(f)%64))&e | int64(uint64(L)>>(uint(d)%64))))) * cE
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_rotl(aA<<(uint(d)%64)|aA&e<<(uint(f)%64)|(aA&g<<(uint(h)%64)|aA&i<<(uint(j)%64))|(int64(uint64(aA)>>(uint(j)%64))&i|int64(uint64(aA)>>(uint(h)%64))&g|(int64(uint64(aA)>>(uint(f)%64))&e|int64(uint64(aA)>>(uint(d)%64))))^L*cF, L)
	ak = cD ^ kF
	aB = (ak<<(uint(d)%64) | ak&e<<(uint(f)%64) | (ak&g<<(uint(h)%64) | ak&i<<(uint(j)%64)) | (int64(uint64(ak)>>(uint(j)%64))&i | int64(uint64(ak)>>(uint(h)%64))&g | (int64(uint64(ak)>>(uint(f)%64))&e | int64(uint64(ak)>>(uint(d)%64))))) * ac
	al = ak*ad ^ (aB<<(uint(d)%64) | aB&e<<(uint(f)%64) | (aB&g<<(uint(h)%64) | aB&i<<(uint(j)%64)) | (int64(uint64(aB)>>(uint(j)%64))&i | int64(uint64(aB)>>(uint(h)%64))&g | (int64(uint64(aB)>>(uint(f)%64))&e | int64(uint64(aB)>>(uint(d)%64))))) ^ kG
	aC = (al<<(uint(d)%64) | al&e<<(uint(f)%64) | (al&g<<(uint(h)%64) | al&i<<(uint(j)%64)) | (int64(uint64(al)>>(uint(j)%64))&i | int64(uint64(al)>>(uint(h)%64))&g | (int64(uint64(al)>>(uint(f)%64))&e | int64(uint64(al)>>(uint(d)%64))))) * ac
	N = aC<<(uint(d)%64) | aC&e<<(uint(f)%64) | (aC&g<<(uint(h)%64) | aC&i<<(uint(j)%64)) | (int64(uint64(aC)>>(uint(j)%64))&i | int64(uint64(aC)>>(uint(h)%64))&g | (int64(uint64(aC)>>(uint(f)%64))&e | int64(uint64(aC)>>(uint(d)%64)))) ^ al*ad
	aD = (N<<(uint(d)%64) | N&e<<(uint(f)%64) | (N&g<<(uint(h)%64) | N&i<<(uint(j)%64)) | (int64(uint64(N)>>(uint(j)%64))&i | int64(uint64(N)>>(uint(h)%64))&g | (int64(uint64(N)>>(uint(f)%64))&e | int64(uint64(N)>>(uint(d)%64))))) * cE
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(aD<<(uint(d)%64)|aD&e<<(uint(f)%64)|(aD&g<<(uint(h)%64)|aD&i<<(uint(j)%64))|(int64(uint64(aD)>>(uint(j)%64))&i|int64(uint64(aD)>>(uint(h)%64))&g|(int64(uint64(aD)>>(uint(f)%64))&e|int64(uint64(aD)>>(uint(d)%64))))^N*cF, N)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 1924145349119
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eU
	eW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < eW {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eW + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = l1
	la = 0
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(la)
	c = b + 376
	C = b + 456
	bB = b + 336
	s = b + 334
	t = b + 454
	bC = b + 148
	bD = b + 380
	bE = b + 192
	r = b + 188
	an = b + 220
	l = b + 144
	bF = b + 68
	bG = b + 80
	D = b + 92
	eX = 1
	o = cH
aJ:
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eY
	lb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bH = lb + eY*12
	k = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if lc&1 == 0 {
		goto aK
	}
	ao = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+1)))
	if ld&1 != 0 {
		goto aL
	}
h:
	kg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(kg) <= uint32(k) {
		goto aM
	}
	sV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(sV+k<<3)+4)) = sW
	kh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kh {
		aQ = o
		goto e
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ki
	if ki != 0 {
		aQ = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aQ = o
e:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if kj != 0 {
		eX = kj
		o = aQ
		goto aJ
	}
	kk = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = kk
	zw = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(zw, int64(32))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eG == kk {
		goto w
	}
	kl = eG << 3
	if kl+eG == -17 {
		goto w
	}
	sX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.Env.Free(m, sX-kl+-8)
	a = m.M
w:
	sY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if sY == 0 {
		goto aN
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.Env.Free(m, sZ)
	a = m.M
aN:
	km = *(*int32)(unsafe.Add(a, uint32(b)+84))
	kn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if kn == 0 {
		goto aO
	}
	ko = kn
	eH = km
aP:
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	kp = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < kp {
		goto x
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = kq
	if kq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
x:
	kr = ko + -1
	if kr != 0 {
		ko = kr
		eH = eH + 4
		goto aP
	}
aO:
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s0 == 0 {
		goto aQ
	}
	m.Env.Free(m, km)
	a = m.M
aQ:
	ks = *(*int32)(unsafe.Add(a, uint32(b)+96))
	kt = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if kt == 0 {
		goto aR
	}
	ku = kt
	bu = ks
aS:
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if s1 != 0 {
		goto aT
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	kv = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < kv {
		goto l
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kw
	if kw == 0 {
		kz = eJ
		goto y
	}
l:
	kA = ku + -1
	if kA != 0 {
		ku = kA
		bu = bu + 12
		goto aS
	}
aR:
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if s2 == 0 {
		eL = b
		goto z
	}
	kB = b
	kC = ks
aU:
	m.Env.Free(m, kC)
	a = m.M
	eL = kB
z:
	m.G0 = eL + 496
	return
aB:
	s8 = m.G1
	Fn167(m, s8+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	s7 = m.G1
	Fn167(m, s7+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn2748(m, 4616, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn194(m, 4, 2048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn194(m, 4, 768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	s3 = m.G1
	s4 = m.G0
	kD = 32
	aq = s4 - kD
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = kg
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = k
	s5 = m.G2
	k0 = base.I64_extend_i32_u(s5+kD) << 32
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = k0 | base.I64_extend_i32_u(aq+8)
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = k0 | base.I64_extend_i32_u(aq+12)
	s6 = m.G1
	Fn217(m, s6+1375, aq+16, s3+494948)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	zs = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = zs
	zt = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = zt
	zu = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = zu
	zv = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = zv
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ez = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jW = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < jW {
		goto A
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = jX
	if jX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
A:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jY = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < jY {
		goto B
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = jZ
	if jZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
B:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eB == 0 {
		goto C
	}
	j0 = eB << 3
	if j0+eB == -17 {
		goto C
	}
	sP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.Env.Free(m, sP-j0+-8)
	a = m.M
C:
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if sQ == 0 {
		goto aV
	}
	sR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.Env.Free(m, sR)
	a = m.M
aV:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if j2 == 0 {
		goto aW
	}
	j3 = j2
	eC = j1
aX:
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	j4 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < j4 {
		goto D
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = j5
	if j5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
D:
	j6 = j3 + -1
	if j6 != 0 {
		j3 = j6
		eC = eC + 4
		goto aX
	}
aW:
	sS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if sS == 0 {
		goto aY
	}
	m.Env.Free(m, j1)
	a = m.M
aY:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j8 == 0 {
		goto aZ
	}
	j9 = j8
	bt = j7
a0:
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if sT != 0 {
		goto a1
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	ka = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < ka {
		goto n
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = kb
	if kb == 0 {
		ke = eE
		goto E
	}
n:
	kf = j9 + -1
	if kf != 0 {
		j9 = kf
		bt = bt + 12
		goto a0
	}
aZ:
	sU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if sU != 0 {
		kB = b
		kC = j7
		goto aU
	}
	eL = b
	goto z
i:
	zo = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = zp
	zq = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = zq
	zr = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = zr
	goto m
o:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+100))
	sh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ea != sh {
		goto F
	}
	si = m.G0
	aN = si - 16
	m.G0 = aN
	eb = 4
	jq = *(*int32)(unsafe.Add(a, uint32(D)))
	sj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jr = jq << 1
	if uint32(eb) < uint32(jr) {
		goto a2
	}
	ec = eb
a3:
	Fn259(m, aN+eb, jq, sj, ec, 4, 12)
	a = m.M
	sk = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if sk != 1 {
		goto a4
	}
	sl = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	sm = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Fn257(m, sl, sm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	cw = 1
	ba = q
	goto o
p:
	jo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jo {
		goto i
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jp
	if jp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto i
s:
	jm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jm {
		goto p
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jn
	if jn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto p
d:
	Fn284(m, b+184)
	a = m.M
	goto s
G:
	sg = *(*int32)(unsafe.Add(a, uint32(jl)))
	Fn282(m, b+368, b+184, k, sg)
	a = m.M
	zg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if zg != 1 {
		goto a5
	}
	zh = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = zh
	zi = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = zi
	zj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l))) = zk
	goto d
a6:
	se = m.G1
	sf = Fn272(m, se+501016, b+448)
	a = m.M
	jl = sf
	goto G
a:
	zc = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = zc
	zd = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = zd
	ze = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ze
	zf = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l))) = zf
	goto d
b:
	d9 = m.G1
	zb = *(*int64)(unsafe.Add(a, uint32(d9)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = zb
	sd = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if sd != 2 {
		goto a6
	}
	jl = d9 + 501020
	goto G
j:
	d8 = m.G1
	y6 = *(*int64)(unsafe.Add(a, uint32(d8)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = y6
	r8 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if r8 != 2 {
		goto a7
	}
	jk = d8 + 502604
a8:
	sb = *(*int32)(unsafe.Add(a, uint32(jk)))
	Fn282(m, b+368, b+184, k, sb)
	a = m.M
	sc = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if sc == 0 {
		q = o
		goto b
	}
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y8
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y9
	za = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = za
	goto a
q:
	d6 = m.G1
	yV = *(*int64)(unsafe.Add(a, uint32(d6)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = yV
	rZ = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if rZ != 2 {
		goto a9
	}
	ji = d6 + 502636
ba:
	r2 = *(*int32)(unsafe.Add(a, uint32(ji)))
	Fn282(m, b+368, b+184, k, r2)
	a = m.M
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if r3 == 0 {
		goto bb
	}
	yW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = yW
	yX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = yY
	yZ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = yZ
	goto a
H:
	d5 = m.G1
	yE = *(*int64)(unsafe.Add(a, uint32(d5)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = yE
	rM = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if rM != 2 {
		goto bc
	}
	jf = d5 + 502796
bd:
	rP = *(*int32)(unsafe.Add(a, uint32(jf)))
	Fn282(m, b+368, b+184, k, rP)
	a = m.M
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if rQ == 0 {
		goto be
	}
	yF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = yF
	yG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = yG
	yH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = yH
	yI = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = yI
	goto a
bf:
	yA = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = yA
	yB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = yB
	yC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = yC
	yD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = yD
	goto a
bg:
	dX = m.G1
	xR = *(*int64)(unsafe.Add(a, uint32(dX)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = xR
	qW = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if qW != 2 {
		goto bh
	}
	iO = dX + 501036
bi:
	qZ = *(*int32)(unsafe.Add(a, uint32(iO)))
	Fn273(m, b+368, k, qZ)
	a = m.M
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if q0 == 0 {
		goto bj
	}
	xS = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l))) = xV
	goto d
bk:
	xN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = xN
	xO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = xO
	xP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = xQ
	goto a
aL:
	dU = m.G1
	wL = *(*int64)(unsafe.Add(a, uint32(dU)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = wL
	p5 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 495
	if p5 != 2 {
		goto bl
	}
	ir = dU + 500956
bm:
	p8 = *(*int32)(unsafe.Add(a, uint32(ir)))
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = is
	it = m.Env.PyDict_GetItemRef(m, ao, p8, b+448)
	a = m.M
	if it < is {
		goto bn
	}
	if it == 0 {
		goto h
	}
	p9 = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if p9 == E {
		goto f
	}
	dV = m.G1
	wM = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = wM
	qa = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 495
	if qa != 2 {
		goto bo
	}
	dW = dV + 500972
bp:
	qk = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ql = m.G14
	if qk == ql {
		goto bq
	}
	qm = m.G14
	iw = *(*int32)(unsafe.Add(a, uint32(qm)))
	if 1073741823 < iw {
		goto br
	}
	qn = m.G14
	*(*int32)(unsafe.Add(a, uint32(qn))) = iw + 1
br:
	qo = *(*int32)(unsafe.Add(a, uint32(dW)))
	qp = m.Env.PySequence_Contains(m, E, qo)
	a = m.M
	switch qp {
	case 0:
		iz = 0
		goto I
	case 1:
		goto bs
	default:
	}
	ck = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if ck == 0 {
		goto bt
	}
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	qs = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[16])))
	if qs == 2 {
		goto bu
	}
	Fn187(m, b+495)
	a = m.M
bu:
	qt = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[17])))
	if qr != qu {
		goto bv
	}
	Fn193(m, ck)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	by = bx ^ base.I64_extend_i32_u(k)
	O = 56
	P = 65280
	Q = 40
	R = 16711680
	S = 24
	T = 4278190080
	U = 8
	aE = (by<<(uint(O)%64) | by&P<<(uint(Q)%64) | (by&R<<(uint(S)%64) | by&T<<(uint(U)%64)) | (int64(uint64(bx)>>(uint(U)%64))&T | int64(uint64(bx)>>(uint(S)%64))&R | (int64(uint64(bx)>>(uint(Q)%64))&P | int64(uint64(bx)>>(uint(O)%64))))) * -6364136223846793006
	V = aE<<(uint(O)%64) | aE&P<<(uint(Q)%64) | (aE&R<<(uint(S)%64) | aE&T<<(uint(U)%64)) | (int64(uint64(aE)>>(uint(U)%64))&T | int64(uint64(aE)>>(uint(S)%64))&R | (int64(uint64(aE)>>(uint(Q)%64))&P | int64(uint64(aE)>>(uint(O)%64)))) ^ by*3278503208170049880
	am = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aF = (V<<(uint(O)%64) | V&P<<(uint(Q)%64) | (V&R<<(uint(S)%64) | V&T<<(uint(U)%64)) | (int64(uint64(V)>>(uint(U)%64))&T | int64(uint64(V)>>(uint(S)%64))&R | (int64(uint64(V)>>(uint(Q)%64))&P | int64(uint64(V)>>(uint(O)%64))))) * (am ^ -1)
	kI = base.I64_rotl(aF<<(uint(O)%64)|aF&P<<(uint(Q)%64)|(aF&R<<(uint(S)%64)|aF&T<<(uint(U)%64))|(int64(uint64(aF)>>(uint(U)%64))&T|int64(uint64(aF)>>(uint(S)%64))&R|(int64(uint64(aF)>>(uint(Q)%64))&P|int64(uint64(aF)>>(uint(O)%64))))^V*(am<<(uint(O)%64)|am&P<<(uint(Q)%64)|(am&R<<(uint(S)%64)|am&T<<(uint(U)%64))|(int64(uint64(am)>>(uint(U)%64))&T|int64(uint64(am)>>(uint(S)%64))&R|(int64(uint64(am)>>(uint(Q)%64))&P|int64(uint64(am)>>(uint(O)%64))))), V)
	kJ = int64(uint64(kI) >> 25)
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eZ = base.I32_wrap_i64(kI)
	e0 = bI & eZ
	bJ = e0
	e1 = 0
bw:
	eM = *(*int64)(unsafe.Add(a, uint32(cJ+bJ)))
	kK = eM ^ kJ&127*72340172838076673
	bz = (kK ^ -1) & (kK + -72340172838076673) & -9187201950435737472
bx:
	if bz == 0 {
		goto by
	}
	e2 = 3
	e3 = cJ - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bz)))>>(uint(e2)%32))+bJ)&bI<<(uint(e2)%32)
	le = *(*int32)(unsafe.Add(a, uint32(e3+-8)))
	if le != k {
		bz = (bz + -1) & bz
		goto bx
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e3+-4)))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(e4) <= uint32(cK) {
		goto bz
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	lf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e5 = lf + cK<<3
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	if e6 == -1 {
		goto bA
	}
	F = e6
bB:
	aI = *(*int32)(unsafe.Add(a, uint32(e5)))
	if uint32(F) < uint32(aI) {
		goto J
	}
	if uint32(aH) < uint32(F) {
		goto J
	}
	e7 = 0
	if aI == F {
		cR = e7
		goto K
	}
	e8 = 2
	e9 = aI << (uint(e8) % 32)
	lg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	lh = m.G15
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	cL = lg + e9
	fa = F<<(uint(e8)%32) - e9
	cM = li
bC:
	if 1073741823 < cM {
		goto bD
	}
	lj = m.G15
	*(*int32)(unsafe.Add(a, uint32(lj))) = cM + 1
bD:
	lk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ll = *(*int32)(unsafe.Add(a, uint32(cL)))
	lm = m.G15
	cN = m.Env.PyDict_SetItem(m, lk, ll, lm)
	a = m.M
	ln = base.B2i32(-1 < cN)
	if -1 < cN {
		goto L
	}
	bK = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bK == 0 {
		goto bE
	}
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	lq = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[16])))
	if lq == 2 {
		goto bF
	}
	Fn187(m, b+495)
	a = m.M
bF:
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[17])))
	if lp == ls {
		goto bG
	}
	fb = 0
	lt = m.G0
	fc = 48
	u = lt - fc
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = bK
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(fb)
	*(*uint8)(unsafe.Add(a, uint32(u)+36)) = uint8(fb)
	lu = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+47)) = uint8(lu)
	Fn3039(m, u+36, u+47)
	a = m.M
	s9 = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = tc
	m.G0 = u + fc
	td = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = td
	te = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = tg
L:
	lv = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < cO {
		cQ = cO
		goto M
	}
	lw = m.G15
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = cP
	if cP != 0 {
		cQ = cP
		goto M
	}
	fd = m.G15
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	lx = *(*int32)(unsafe.Add(a, uint32(fd)))
	cQ = lx
M:
	if -1 < cN {
		goto bH
	}
	th = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l))) = tk
	cR = 1
K:
	ff = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ff {
		goto N
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fg
	if fg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	if cR == 0 {
		aQ = o
		goto e
	}
	goto i
bI:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if lL != 0 {
		bM = bI
		W = cJ
		bN = e0
		goto bJ
	}
	lM = Fn269(m, b+8, b+24)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	lN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bM = fj
	W = lN
	bN = fj & eZ
bJ:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	tl = *(*int64)(unsafe.Add(a, uint32(W+bN)))
	kO = tl & -9187201950435737472
	if kO != 0 {
		fm = bN
		kQ = kO
		goto bK
	}
	cS = 8
	fl = bN
bL:
	cT = (fl + cS) & bM
	tm = *(*int64)(unsafe.Add(a, uint32(W+cT)))
	kP = tm & -9187201950435737472
	if kP == 0 {
		cS = cS + 8
		fl = cT
		goto bL
	}
	fm = cT
	kQ = kP
bK:
	fn = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(kQ)))>>3) + fm) & bM
	fo = int32(*(*int8)(unsafe.Add(a, uint32(W+fn))))
	if fo < 0 {
		bO = fn
		fq = fo
		goto bM
	}
	tn = *(*int64)(unsafe.Add(a, uint32(W)))
	fp = int32(uint32(base.I32_wrap_i64(base.I64_ctz(tn&-9187201950435737472))) >> 3)
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(W+fp))))
	bO = fp
	fq = lO
bM:
	fr = base.I32_wrap_i64(kJ) & 127
	*(*uint8)(unsafe.Add(a, uint32(W+bO))) = uint8(fr)
	fs = -8
	*(*uint8)(unsafe.Add(a, uint32(W+(bO+fs)&bM+8))) = uint8(fr)
	ft = W - bO<<3
	*(*int32)(unsafe.Add(a, uint32(ft+-4))) = fk
	*(*int32)(unsafe.Add(a, uint32(ft+fs))) = k
	lP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fu = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lP + fu
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lQ - fq&fu
	lR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cU != lS {
		goto O
	}
	lT = m.G0
	aJ = lT - 16
	m.G0 = aJ
	cV = 4
	fv = *(*int32)(unsafe.Add(a, uint32(bF)))
	lU = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	fw = fv << 1
	if uint32(cV) < uint32(fw) {
		goto bN
	}
	cW = cV
bO:
	Fn3157(m, aJ+cV, fv, lU, cW, 4, 8)
	a = m.M
	lV = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if lV != 1 {
		goto bP
	}
	lW = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	lX = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Fn257(m, lW, lX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	if eM&(eM<<1)&-9187201950435737472 != 0 {
		goto bQ
	}
	fi = e1 + 8
	bJ = (bJ + fi) & bI
	e1 = fi
	goto bw
bG:
	Fn193(m, bK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	lC = m.G1
	bL = lC + 494980
	lD = m.G0
	p = lD - 32
	m.G0 = p
	if uint32(aH) < uint32(aI) {
		goto bR
	}
	if uint32(aH) < uint32(F) {
		goto bS
	}
	lE = m.G2
	cG = base.I64_extend_i32_u(lE+32) << 32
	if uint32(aI) <= uint32(F) {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = F
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = cG | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = cG | base.I64_extend_i32_u(p+8)
	lF = m.G1
	Fn217(m, lF+1206, p+16, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	ly = m.G1
	lz = m.G0
	fh = 32
	ap = lz - fh
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = e4
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = cK
	lA = m.G2
	kL = base.I64_extend_i32_u(lA+fh) << 32
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = kL | base.I64_extend_i32_u(ap+8)
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = kL | base.I64_extend_i32_u(ap+12)
	lB = m.G1
	Fn217(m, lB+1375, ap+16, ly+494964)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	F = aH
	goto bB
bU:
	cR = e7
	goto K
bE:
	Fn189(m, b+296)
	a = m.M
	goto L
bH:
	fe = fa + -4
	if fe != 0 {
		cL = cL + 4
		fa = fe
		cM = cQ
		goto bC
	}
	goto bU
bT:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aH
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = cG | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = cG | base.I64_extend_i32_u(p+8)
	lK = m.G1
	Fn217(m, lK+1881, p+16, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aH
	lI = m.G2
	kN = base.I64_extend_i32_u(lI+32) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = kN | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = kN | base.I64_extend_i32_u(p+8)
	lJ = m.G1
	Fn217(m, lJ+1881, p+16, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aH
	lG = m.G2
	kM = base.I64_extend_i32_u(lG+32) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = kM | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = kM | base.I64_extend_i32_u(p+8)
	lH = m.G1
	Fn217(m, lH+1824, p+16, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	goto bI
O:
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fx = lZ + cU<<3
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = lR
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cU + 1
	l3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if l4&32 != 0 {
		goto bV
	}
	l5 = m.G14
	fy = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741824 <= fy {
		goto bW
	}
	l6 = m.G14
	*(*int32)(unsafe.Add(a, uint32(l6))) = fy + 1
bW:
	l7 = m.G14
	Fn271(m, l, k, l7)
	a = m.M
	goto i
bN:
	cW = fw
	goto bO
bP:
	lY = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	*(*int32)(unsafe.Add(a, uint32(bF))) = cW
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = lY
	m.G0 = aJ + 16
	goto O
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	cX = m.G1
	to = *(*int64)(unsafe.Add(a, uint32(cX)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = to
	l8 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if l8 != 2 {
		goto bX
	}
	fz = cX + 500988
bY:
	mb = *(*int32)(unsafe.Add(a, uint32(fz)))
	Fn273(m, b+368, k, mb)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if mc == 0 {
		goto bZ
	}
	tp = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l))) = ts
	goto p
bX:
	l9 = m.G1
	ma = Fn272(m, l9+500984, b+448)
	a = m.M
	fz = ma
	goto bY
bZ:
	X = *(*int32)(unsafe.Add(a, uint32(b)+372))
	md = *(*int32)(unsafe.Add(a, uint32(X)+4))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(md)+87)))
	if me&16 != 0 {
		goto b0
	}
	mf = m.G6
	fA = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < fA {
		goto b1
	}
	mg = m.G6
	*(*int32)(unsafe.Add(a, uint32(mg))) = fA + 1
b1:
	mh = m.G6
	Fn274(m, l, X, mh)
	a = m.M
	goto s
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 0
	n = m.Env.PyUnicode_AsUTF8AndSize(m, X, b+448)
	a = m.M
	if n == 0 {
		Fn239(m, b+376)
		a = m.M
		tt = *(*int64)(unsafe.Add(a, uint32(bD)))
		*(*int64)(unsafe.Add(a, uint32(bC))) = tt
		tu = *(*int64)(unsafe.Add(a, uint32(bD)+8))
		*(*int64)(unsafe.Add(a, uint32(bC)+8)) = tu
		tv = *(*int64)(unsafe.Add(a, uint32(bD)+16))
		*(*int64)(unsafe.Add(a, uint32(bC)+16)) = tv
		mi = *(*int32)(unsafe.Add(a, uint32(bD)+24))
		*(*int32)(unsafe.Add(a, uint32(bC)+24)) = mi
		mj = *(*int32)(unsafe.Add(a, uint32(b)+376))
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = mj
		goto s
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+448))
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fC
	if fB != 14 {
		goto b2
	}
	tw = *(*int64)(unsafe.Add(a, uint32(n)))
	bb = n + 6
	tx = *(*int64)(unsafe.Add(a, uint32(bb)))
	if tw^7598814394216506724|(tx^7378429103968315764) == 0 {
		goto bg
	}
	ty = *(*int64)(unsafe.Add(a, uint32(n)))
	tz = *(*int64)(unsafe.Add(a, uint32(bb)))
	if base.B2i32(ty^3274802119968781162|(tz^7957693916049845618) == 0) == 0 {
		goto b3
	}
	cY = m.G1
	tA = *(*int64)(unsafe.Add(a, uint32(cY)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = tA
	mk = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 495
	if mk != 2 {
		goto b4
	}
	gh = cY + 502748
b5:
	nv = *(*int32)(unsafe.Add(a, uint32(gh)))
	Fn273(m, b+368, k, nv)
	a = m.M
	nw = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if nw != 0 {
		goto b6
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+372))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(bY) < 9 {
		goto b7
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if gj != bY {
		gq = gj
		goto P
	}
	dd = b + 184
	nx = m.G0
	bg = nx - 16
	m.G0 = bg
	gk = *(*int32)(unsafe.Add(a, uint32(dd)+36))
	if uint32(gk) < 9 {
		gm = gk
		goto b8
	}
	gl = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if gl < 0 {
		goto b9
	}
	gm = gl
b8:
	Fn295(m, bg+8, dd, int32(1)<<(uint(32-base.I32_clz(gm))%32))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if de == -1 {
		goto ca
	}
	if de != 0 {
		goto cb
	}
	gn = m.G1
	Fn296(m, gn+202154, 17, gn+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	hJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hJ {
		goto Q
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hK
	if hK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
Q:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+332))
	pE = *(*int32)(unsafe.Add(a, uint32(b)+328))
	pF = *(*int32)(unsafe.Add(a, uint32(bB)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = pF
	wA = *(*int64)(unsafe.Add(a, uint32(bB)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(c))) = wC
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = pE
	aL = *(*int32)(unsafe.Add(a, uint32(b)+364))
	pG = base.B2i32(8 < uint32(aL))
	if 8 < uint32(aL) {
		goto cd
	}
	cd = aL
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = cd
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = hM
	if 8 < uint32(aL) {
		goto cf
	}
	hN = hM
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hN
	if 8 < uint32(aL) {
		goto ch
	}
	hO = hL
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = hO
	if cd == 0 {
		iq = o
		goto R
	}
	pH = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if 8 < uint32(aL) {
		goto cj
	}
	hP = b + 372
ck:
	dH = hP
	hQ = 0
	ce = o
cl:
	dI = hQ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dI
	G = *(*int32)(unsafe.Add(a, uint32(dH)))
	pI = *(*int32)(unsafe.Add(a, uint32(G)+4))
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(pI)+87)))
	if pJ&4 != 0 {
		goto cm
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(cf) < 9 {
		goto cn
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if hR != cf {
		hX = hR
		goto S
	}
	dJ = b + 184
	pK = m.G0
	bp = pK - 16
	m.G0 = bp
	hS = *(*int32)(unsafe.Add(a, uint32(dJ)+36))
	if uint32(hS) < 9 {
		hU = hS
		goto co
	}
	hT = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if hT < 0 {
		goto cp
	}
	hU = hT
co:
	Fn295(m, bp+8, dJ, int32(1)<<(uint(32-base.I32_clz(hU))%32))
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if dK == -1 {
		goto cq
	}
	if dK != 0 {
		goto cr
	}
	hV = m.G1
	Fn296(m, hV+202154, 17, hV+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn284(m, b+328)
	a = m.M
	goto a
cs:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+372))
	Fn281(m, b+448, b+328, aK)
	a = m.M
	wv = *(*int64)(unsafe.Add(a, uint32(b)+448))
	if wv != 1 {
		goto cc
	}
	ww = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = wz
	hH = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hH {
		goto r
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hI
	if hI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto r
T:
	ps = *(*int32)(unsafe.Add(a, uint32(hr)))
	Fn273(m, b+368, k, ps)
	a = m.M
	pt = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if pt != 0 {
		goto ct
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b)+372))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(cc) < 9 {
		goto cu
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ht != cc {
		hz = ht
		goto U
	}
	dC = b + 184
	pu = m.G0
	bn = pu - 16
	m.G0 = bn
	hu = *(*int32)(unsafe.Add(a, uint32(dC)+36))
	if uint32(hu) < 9 {
		hw = hu
		goto cv
	}
	hv = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if hv < 0 {
		goto cw
	}
	hw = hv
cv:
	Fn295(m, bn+8, dC, int32(1)<<(uint(32-base.I32_clz(hw))%32))
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if dD == -1 {
		goto cx
	}
	if dD != 0 {
		goto cy
	}
	hx = m.G1
	Fn296(m, hx+202154, 17, hx+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	pq = m.G1
	pr = Fn272(m, pq+502728, b+368)
	a = m.M
	hr = pr
	goto T
cA:
	wn = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = wq
	goto a
V:
	pe = *(*int32)(unsafe.Add(a, uint32(hb)))
	Fn273(m, b+368, k, pe)
	a = m.M
	pf = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if pf != 0 {
		goto cB
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+372))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(cb) < 9 {
		goto cC
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if hd != cb {
		hj = hd
		goto W
	}
	dx = b + 184
	pg = m.G0
	bl = pg - 16
	m.G0 = bl
	he = *(*int32)(unsafe.Add(a, uint32(dx)+36))
	if uint32(he) < 9 {
		hg = he
		goto cD
	}
	hf = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	if hf < 0 {
		goto cE
	}
	hg = hf
cD:
	Fn295(m, bl+8, dx, int32(1)<<(uint(32-base.I32_clz(hg))%32))
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if dy == -1 {
		goto cF
	}
	if dy != 0 {
		goto cG
	}
	hh = m.G1
	Fn296(m, hh+202154, 17, hh+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	pc = m.G1
	pd = Fn272(m, pc+502776, b+368)
	a = m.M
	hb = pd
	goto V
b6:
	wf = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = wi
	goto a
cI:
	ca = m.G1
	o8 = m.G0
	a4 = o8 - 16
	m.G0 = a4
	v9 = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(a4)+4)) = v9
	o9 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a4 + 15
	if o9 != 2 {
		goto cJ
	}
	ha = ca + 502860
cK:
	m.G0 = a4 + 16
	pb = *(*int32)(unsafe.Add(a, uint32(ha)))
	Fn277(m, b+368, b+184, k, pb)
	a = m.M
	wa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if wa != 1 {
		q = o
		goto b
	}
	wb = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = wd
	we = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = we
	goto a
cL:
	b8 = m.G1
	o0 = m.G0
	a2 = o0 - 16
	m.G0 = a2
	vX = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(a2)+4)) = vX
	o1 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a2 + 15
	if o1 != 2 {
		goto cM
	}
	g8 = b8 + 502892
cN:
	m.G0 = a2 + 16
	o3 = *(*int32)(unsafe.Add(a, uint32(g8)))
	Fn282(m, b+368, b+184, k, o3)
	a = m.M
	vY = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if vY != 1 {
		goto cO
	}
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v2
	goto a
cP:
	dw = m.G1
	vR = *(*int64)(unsafe.Add(a, uint32(dw)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = vR
	oW = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if oW != 2 {
		goto cQ
	}
	g7 = dw + 502988
cR:
	oZ = *(*int32)(unsafe.Add(a, uint32(g7)))
	Fn282(m, b+368, b+184, k, oZ)
	a = m.M
	vS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if vS != 1 {
		q = o
		goto b
	}
	vT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = vW
	goto a
cS:
	b7 = m.G1
	oS = m.G0
	a1 = oS - 16
	m.G0 = a1
	vL = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(a1)+4)) = vL
	oT = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a1 + 15
	if oT != 2 {
		goto cT
	}
	g6 = b7 + 503020
cU:
	m.G0 = a1 + 16
	oV = *(*int32)(unsafe.Add(a, uint32(g6)))
	Fn282(m, b+368, b+184, k, oV)
	a = m.M
	vM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if vM != 1 {
		q = o
		goto b
	}
	vN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = vQ
	goto a
cV:
	du = m.G1
	vu = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = vu
	oF = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if oF != 2 {
		goto cW
	}
	g3 = du + 503036
cX:
	oI = *(*int32)(unsafe.Add(a, uint32(g3)))
	Fn282(m, b+368, b+184, k, oI)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if oJ == 0 {
		goto cY
	}
	vv = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = vy
	goto a
c:
	dt = m.G1
	vp = *(*int64)(unsafe.Add(a, uint32(dt)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = vp
	oA = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if oA != 2 {
		goto cZ
	}
	g2 = dt + 503084
c0:
	oD = *(*int32)(unsafe.Add(a, uint32(g2)))
	Fn282(m, b+368, b+184, k, oD)
	a = m.M
	oE = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if oE == 0 {
		q = o
		goto b
	}
	vq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = vq
	vr = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = vt
	goto a
c1:
	vn = *(*int64)(unsafe.Add(a, uint32(n)))
	vo = *(*int64)(unsafe.Add(a, uint32(f0)))
	if vn^7957695015192261990|(vo^8097879461177749353) == 0 {
		goto cV
	}
	goto c
c2:
	vg = *(*int64)(unsafe.Add(a, uint32(n)))
	vh = *(*int64)(unsafe.Add(a, uint32(bb)))
	if vg^7957695015192261990|(vh^7955997335093079663) != 0 {
		goto c
	}
	b5 = m.G1
	ov = m.G0
	aZ = ov - 16
	m.G0 = aZ
	vi = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(aZ)+4)) = vi
	ow = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aZ + 15
	if ow != 2 {
		goto c3
	}
	g1 = b5 + 503004
c4:
	m.G0 = aZ + 16
	oy = *(*int32)(unsafe.Add(a, uint32(g1)))
	Fn282(m, b+368, b+184, k, oy)
	a = m.M
	oz = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if oz == 0 {
		goto cS
	}
	vj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = vm
	goto a
c5:
	u9 = *(*int64)(unsafe.Add(a, uint32(n)))
	va = *(*int64)(unsafe.Add(a, uint32(n+7)))
	if u9^7957695015192261990|(va^7310027630754016622) != 0 {
		goto c
	}
	ds = m.G1
	vb = *(*int64)(unsafe.Add(a, uint32(ds)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = vb
	oq = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if oq != 2 {
		goto c6
	}
	g0 = ds + 502972
c7:
	ot = *(*int32)(unsafe.Add(a, uint32(g0)))
	Fn282(m, b+368, b+184, k, ot)
	a = m.M
	ou = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if ou == 0 {
		goto cP
	}
	vc = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = vf
	goto a
c8:
	uY = *(*int64)(unsafe.Add(a, uint32(n)))
	uZ = *(*int64)(unsafe.Add(a, uint32(bb)))
	if uY^7234316424186785635|(uZ^7236270204637766757) != 0 {
		goto c2
	}
	bk = b + 368
	Y = b + 184
	b3 = m.G1
	oe = m.G0
	aY = oe - 16
	m.G0 = aY
	u0 = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(aY)+4)) = u0
	of = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aY + 15
	if of != 2 {
		goto c9
	}
	gU = b3 + 502956
da:
	m.G0 = aY + 16
	oh = *(*int32)(unsafe.Add(a, uint32(gU)))
	oi = m.G0
	Z = oi - 48
	m.G0 = Z
	Fn273(m, Z+8, k, oh)
	a = m.M
	oj = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if oj != 1 {
		goto db
	}
	u1 = *(*int64)(unsafe.Add(a, uint32(Z)+40))
	*(*int64)(unsafe.Add(a, uint32(bk)+32)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(Z)+32))
	*(*int64)(unsafe.Add(a, uint32(bk)+24)) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(Z)+24))
	*(*int64)(unsafe.Add(a, uint32(bk)+16)) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = u4
	kR = 1
dc:
	*(*int64)(unsafe.Add(a, uint32(bk))) = kR
	m.G0 = Z + 48
	op = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if op == 0 {
		q = o
		goto b
	}
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u8
	goto a
dd:
	nU = *(*int32)(unsafe.Add(a, uint32(n)))
	if nU != 1819042147 {
		goto c
	}
	dk = m.G1
	uR = *(*int64)(unsafe.Add(a, uint32(dk)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = uR
	nV = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 495
	if nV != 2 {
		goto de
	}
	gD = dk + 502924
df:
	nY = *(*int32)(unsafe.Add(a, uint32(gD)))
	Fn273(m, b+368, k, nY)
	a = m.M
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if nZ != 0 {
		goto bk
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)+372))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(b1) < 9 {
		goto dg
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if gF != b1 {
		gL = gF
		goto X
	}
	dl = b + 184
	n0 = m.G0
	bi = n0 - 16
	m.G0 = bi
	gG = *(*int32)(unsafe.Add(a, uint32(dl)+36))
	if uint32(gG) < 9 {
		gI = gG
		goto dh
	}
	gH = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	if gH < 0 {
		goto di
	}
	gI = gH
dh:
	Fn295(m, bi+8, dl, int32(1)<<(uint(32-base.I32_clz(gI))%32))
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if dm == -1 {
		goto dj
	}
	if dm != 0 {
		goto dk
	}
	gJ = m.G1
	Fn296(m, gJ+202154, 17, gJ+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	uL = *(*int64)(unsafe.Add(a, uint32(n)))
	uM = int64(*(*uint32)(unsafe.Add(a, uint32(bU))))
	if uL^8389754676633367137|(uM^863382899) != 0 {
		goto c
	}
	Fn278(m, b+368, b+184, b+180)
	a = m.M
	nT = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if nT == 0 {
		q = o
		goto b
	}
	uN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = uQ
	goto a
dm:
	uA = *(*int64)(unsafe.Add(a, uint32(n)))
	uB = *(*int64)(unsafe.Add(a, uint32(fD)))
	if uA^8463439508957651310|(uB^7308339945078088805) != 0 {
		goto c
	}
	dj = m.G1
	uC = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = uC
	nN = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 495
	if nN != 2 {
		goto dn
	}
	gA = dj + 502876
do:
	nQ = *(*int32)(unsafe.Add(a, uint32(gA)))
	Fn273(m, b+368, k, nQ)
	a = m.M
	nR = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if nR != 1 {
		goto dp
	}
	uD = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(C))) = uG
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 1
t:
	nS = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if nS == 0 {
		q = o
		goto b
	}
	uH = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = uK
	goto a
b3:
	ut = *(*int64)(unsafe.Add(a, uint32(n)))
	uu = *(*int64)(unsafe.Add(a, uint32(bb)))
	if ut^8314045561195225444|(uu^8315740998662845281) != 0 {
		goto c8
	}
	bZ = m.G1
	nI = m.G0
	aW = nI - 16
	m.G0 = aW
	uv = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(aW)+4)) = uv
	nJ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aW + 15
	if nJ != 2 {
		goto dq
	}
	gz = bZ + 502844
dr:
	m.G0 = aW + 16
	nL = *(*int32)(unsafe.Add(a, uint32(gz)))
	Fn279(m, b+368, b+184, k, nL)
	a = m.M
	nM = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if nM == 0 {
		goto cI
	}
	uw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = uz
	goto a
ds:
	up = *(*int64)(unsafe.Add(a, uint32(n)))
	gy = n + 8
	uq = int64(*(*uint16)(unsafe.Add(a, uint32(gy))))
	if up^7594316253778375270|(uq^29795) == 0 {
		goto q
	}
	ur = *(*int64)(unsafe.Add(a, uint32(n)))
	us = int64(*(*uint16)(unsafe.Add(a, uint32(gy))))
	if ur^7594244780875348340|(us^29795) == 0 {
		goto H
	}
	goto c
dt:
	un = *(*int64)(unsafe.Add(a, uint32(n)))
	uo = int64(*(*uint32)(unsafe.Add(a, uint32(bU))))
	if un^7594807765187719021|(uo^1935961189) != 0 {
		goto dl
	}
	goto H
b4:
	nt = m.G1
	nu = Fn272(m, nt+502744, b+368)
	a = m.M
	gh = nu
	goto b5
b2:
	switch fB + -3 {
	case 0:
		goto du
	case 1:
		goto dv
	case 2:
		goto dw
	default:
		goto c
	case 4:
		goto dx
	case 6:
		goto dy
	case 7:
		goto ds
	case 8:
		goto dz
	case 9:
		goto dA
	case 10:
	case 12:
		goto c5
	}
	ui = *(*int64)(unsafe.Add(a, uint32(n)))
	f0 = n + 5
	uj = *(*int64)(unsafe.Add(a, uint32(f0)))
	if ui^8299415510143492460|(uj^8386662871394889074) != 0 {
		goto c1
	}
	c6 = m.G1
	uk = *(*int64)(unsafe.Add(a, uint32(c6)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = uk
	nd = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 495
	if nd != 2 {
		goto dB
	}
	f1 = c6 + 502716
dC:
	ng = *(*int32)(unsafe.Add(a, uint32(f1)))
	Fn273(m, b+368, k, ng)
	a = m.M
	nh = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if nh != 0 {
		goto cA
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(bX) < 9 {
		goto dD
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if f3 != bX {
		f9 = f3
		goto Y
	}
	c7 = b + 184
	ni = m.G0
	be = ni - 16
	m.G0 = be
	f4 = *(*int32)(unsafe.Add(a, uint32(c7)+36))
	if uint32(f4) < 9 {
		f6 = f4
		goto dE
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if f5 < 0 {
		goto dF
	}
	f6 = f5
dE:
	Fn295(m, be+8, c7, int32(1)<<(uint(32-base.I32_clz(f6))%32))
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if c8 == -1 {
		goto dG
	}
	if c8 != 0 {
		goto dH
	}
	f7 = m.G1
	Fn296(m, f7+202154, 17, f7+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	m6 = *(*int32)(unsafe.Add(a, uint32(n)))
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if m6^1767991395|(m7^110) != 0 {
		goto c
	}
	bW = m.G1
	m8 = m.G0
	aV = m8 - 16
	m.G0 = aV
	ud = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(aV)+4)) = ud
	m9 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aV + 15
	if m9 != 2 {
		goto dJ
	}
	fZ = bW + 502700
dK:
	m.G0 = aV + 16
	nb = *(*int32)(unsafe.Add(a, uint32(fZ)))
	Fn277(m, b+368, b+184, k, nb)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if nc == 0 {
		q = o
		goto b
	}
	ue = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = uh
	goto a
dA:
	t4 = *(*int64)(unsafe.Add(a, uint32(n)))
	bU = n + 8
	t5 = int64(*(*uint32)(unsafe.Add(a, uint32(bU))))
	if t4^3270850771379581551|(t5^1952672100) == 0 {
		goto q
	}
	t6 = *(*int64)(unsafe.Add(a, uint32(n)))
	t7 = int64(*(*uint32)(unsafe.Add(a, uint32(bU))))
	if t6^8443515263078850932|(t7^1852795246) != 0 {
		goto dt
	}
	bV = m.G1
	m1 = m.G0
	aU = m1 - 16
	m.G0 = aU
	t8 = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(aU)+4)) = t8
	m2 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aU + 15
	if m2 != 2 {
		goto dL
	}
	fY = bV + 502684
dM:
	m.G0 = aU + 16
	m4 = *(*int32)(unsafe.Add(a, uint32(fY)))
	Fn280(m, b+368, b+184, k, m4)
	a = m.M
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if m5 == 0 {
		q = o
		goto b
	}
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = uc
	goto a
dN:
	mU = *(*int32)(unsafe.Add(a, uint32(n)))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if mU^1869180533|(mV^110) != 0 {
		goto dI
	}
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fW
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fW
	bT = m.G1
	mW = m.G0
	aT = mW - 16
	m.G0 = aT
	tZ = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(aT)+4)) = tZ
	mX = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aT + 15
	if mX != 2 {
		goto dO
	}
	fX = bT + 502668
dP:
	m.G0 = aT + 16
	mZ = *(*int32)(unsafe.Add(a, uint32(fX)))
	Fn273(m, b+368, k, mZ)
	a = m.M
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if m0 == 0 {
		goto cs
	}
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t3
	goto r
dx:
	mS = *(*int32)(unsafe.Add(a, uint32(n)))
	mT = *(*int32)(unsafe.Add(a, uint32(n+3)))
	if mS^1853189987|(mT^1919251566) == 0 {
		goto q
	}
	goto c
dQ:
	mR = *(*int32)(unsafe.Add(a, uint32(n)))
	if mR != 1952672100 {
		goto dd
	}
	goto q
dw:
	mI = *(*int32)(unsafe.Add(a, uint32(n)))
	bR = n + 4
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if mI^1970365796|(mJ^101) == 0 {
		goto j
	}
	mK = *(*int32)(unsafe.Add(a, uint32(n)))
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if mK^1819309428|(mL^101) != 0 {
		goto dN
	}
	bS = m.G1
	mM = m.G0
	aS = mM - 16
	m.G0 = aS
	tU = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(aS)+4)) = tU
	mN = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aS + 15
	if mN != 2 {
		goto dR
	}
	fV = bS + 502620
dS:
	m.G0 = aS + 16
	mP = *(*int32)(unsafe.Add(a, uint32(fV)))
	Fn279(m, b+368, b+184, k, mP)
	a = m.M
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if mQ == 0 {
		q = o
		goto b
	}
	tV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = tY
	goto a
dy:
	tK = *(*int64)(unsafe.Add(a, uint32(n)))
	c5 = n + 8
	tL = int64(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if tK^7310308002277323366|(tL^116) == 0 {
		goto j
	}
	tM = *(*int64)(unsafe.Add(a, uint32(n)))
	tN = int64(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if tM^8031151179464336743|(tN^114) == 0 {
		goto j
	}
	tO = *(*int64)(unsafe.Add(a, uint32(n)))
	tP = int64(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if tO^8389754676633367137|(tP^115) != 0 {
		goto c
	}
	Fn278(m, b+368, b+184, b+180)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if mH == 0 {
		goto cL
	}
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = tT
	goto a
du:
	mF = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if (mF^25971|(mG^116))&65535 == 0 {
		goto j
	}
	goto c
dv:
	mE = *(*int32)(unsafe.Add(a, uint32(n)))
	if mE != 1953720684 {
		goto dQ
	}
	goto j
dz:
	tB = *(*int64)(unsafe.Add(a, uint32(n)))
	fD = n + 3
	tC = *(*int64)(unsafe.Add(a, uint32(fD)))
	if tB^7598814394216506724|(tC^8317708060515200617) != 0 {
		goto dm
	}
	cZ = m.G1
	tD = *(*int64)(unsafe.Add(a, uint32(cZ)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = tD
	ml = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 495
	if ml != 2 {
		goto dT
	}
	fE = cZ + 502588
dU:
	mo = *(*int32)(unsafe.Add(a, uint32(fE)))
	Fn273(m, b+368, k, mo)
	a = m.M
	mp = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if mp != 0 {
		goto bf
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+372))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(bP) < 9 {
		goto dV
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if fG != bP {
		fM = fG
		goto Z
	}
	c0 = b + 184
	mq = m.G0
	bc = mq - 16
	m.G0 = bc
	fH = *(*int32)(unsafe.Add(a, uint32(c0)+36))
	if uint32(fH) < 9 {
		fJ = fH
		goto dW
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if fI < 0 {
		goto dX
	}
	fJ = fI
dW:
	Fn295(m, bc+8, c0, int32(1)<<(uint(32-base.I32_clz(fJ))%32))
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if c1 == -1 {
		goto dY
	}
	if c1 != 0 {
		goto dZ
	}
	fK = m.G1
	Fn296(m, fK+202154, 17, fK+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	mm = m.G1
	mn = Fn272(m, mm+502584, b+368)
	a = m.M
	fE = mn
	goto dU
aa:
	bQ = m.G1
	mA = m.G0
	aR = mA - 16
	m.G0 = aR
	tE = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(aR)+4)) = tE
	mB = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aR + 15
	if mB != 2 {
		goto d0
	}
	fU = bQ + 502764
d1:
	m.G0 = aR + 16
	mD = *(*int32)(unsafe.Add(a, uint32(fU)))
	Fn277(m, b+368, b+184, k, mD)
	a = m.M
	tF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if tF != 1 {
		q = o
		goto b
	}
	tG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = tJ
	goto a
dV:
	if bP != 8 {
		c4 = an
		fS = bP
		fT = r
		goto ab
	}
	c2 = b + 184
	mv = m.G0
	bd = mv - 16
	m.G0 = bd
	fN = *(*int32)(unsafe.Add(a, uint32(c2)+36))
	if uint32(fN) < 9 {
		fP = fN
		goto d2
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if fO < 0 {
		goto d3
	}
	fP = fO
d2:
	Fn295(m, bd+8, c2, int32(1)<<(uint(32-base.I32_clz(fP))%32))
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if c3 == -1 {
		goto d4
	}
	if c3 != 0 {
		goto d5
	}
	fQ = m.G1
	Fn296(m, fQ+202154, 17, fQ+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	mt = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(mt+fM<<2))) = fF
	mu = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = mu + 1
	goto aa
d6:
	ms = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fM = ms
	goto Z
dZ:
	mr = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	Fn194(m, c1, mr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	fL = m.G1
	Fn191(m, fL+202154, 17, fL+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	m.G0 = bc + 16
	goto d6
ab:
	*(*int32)(unsafe.Add(a, uint32(fT+fS<<2))) = fF
	mz = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = mz + 1
	goto aa
d7:
	mx = *(*int32)(unsafe.Add(a, uint32(b)+188))
	my = *(*int32)(unsafe.Add(a, uint32(b)+192))
	c4 = r
	fS = mx
	fT = my
	goto ab
d5:
	mw = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Fn194(m, c3, mw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	fR = m.G1
	Fn191(m, fR+202154, 17, fR+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	m.G0 = bd + 16
	goto d7
d0:
	mC = Fn272(m, bQ+502760, aR)
	a = m.M
	fU = mC
	goto d1
dR:
	mO = Fn272(m, bS+502616, aS)
	a = m.M
	fV = mO
	goto dS
dO:
	mY = Fn272(m, bT+502664, aT)
	a = m.M
	fX = mY
	goto dP
dL:
	m3 = Fn272(m, bV+502680, aU)
	a = m.M
	fY = m3
	goto dM
dJ:
	na = Fn272(m, bW+502696, aV)
	a = m.M
	fZ = na
	goto dK
dB:
	ne = m.G1
	nf = Fn272(m, ne+502712, b+368)
	a = m.M
	f1 = nf
	goto dC
ac:
	dc = m.G1
	ul = *(*int64)(unsafe.Add(a, uint32(dc)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = ul
	ns = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 495
	if ns != 2 {
		goto cz
	}
	hr = dc + 502732
	goto T
dD:
	if bX != 8 {
		db = an
		gf = bX
		gg = r
		goto ad
	}
	c9 = b + 184
	nn = m.G0
	bf = nn - 16
	m.G0 = bf
	ga = *(*int32)(unsafe.Add(a, uint32(c9)+36))
	if uint32(ga) < 9 {
		gc = ga
		goto d8
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if gb < 0 {
		goto d9
	}
	gc = gb
d8:
	Fn295(m, bf+8, c9, int32(1)<<(uint(32-base.I32_clz(gc))%32))
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if da == -1 {
		goto ea
	}
	if da != 0 {
		goto eb
	}
	gd = m.G1
	Fn296(m, gd+202154, 17, gd+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	nl = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(nl+f9<<2))) = f2
	nm = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = nm + 1
	goto ac
ec:
	nk = *(*int32)(unsafe.Add(a, uint32(b)+188))
	f9 = nk
	goto Y
dH:
	nj = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Fn194(m, c8, nj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	f8 = m.G1
	Fn191(m, f8+202154, 17, f8+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	m.G0 = be + 16
	goto ec
ad:
	*(*int32)(unsafe.Add(a, uint32(gg+gf<<2))) = f2
	nr = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = nr + 1
	goto ac
ed:
	np = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	db = r
	gf = np
	gg = nq
	goto ad
eb:
	no = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Fn194(m, da, no)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	ge = m.G1
	Fn191(m, ge+202154, 17, ge+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	m.G0 = bf + 16
	goto ed
ae:
	di = m.G1
	um = *(*int64)(unsafe.Add(a, uint32(di)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = um
	nH = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 495
	if nH != 2 {
		goto cH
	}
	hb = di + 502780
	goto V
b7:
	if bY != 8 {
		dh = an
		gw = bY
		gx = r
		goto af
	}
	df = b + 184
	nC = m.G0
	bh = nC - 16
	m.G0 = bh
	gr = *(*int32)(unsafe.Add(a, uint32(df)+36))
	if uint32(gr) < 9 {
		gt = gr
		goto ee
	}
	gs = *(*int32)(unsafe.Add(a, uint32(df)+4))
	if gs < 0 {
		goto ef
	}
	gt = gs
ee:
	Fn295(m, bh+8, df, int32(1)<<(uint(32-base.I32_clz(gt))%32))
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if dg == -1 {
		goto eg
	}
	if dg != 0 {
		goto eh
	}
	gu = m.G1
	Fn296(m, gu+202154, 17, gu+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	nA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(nA+gq<<2))) = gi
	nB = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = nB + 1
	goto ae
ei:
	nz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	gq = nz
	goto P
cb:
	ny = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	Fn194(m, de, ny)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	gp = m.G1
	Fn191(m, gp+202154, 17, gp+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	m.G0 = bg + 16
	goto ei
af:
	*(*int32)(unsafe.Add(a, uint32(gx+gw<<2))) = gi
	nG = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = nG + 1
	goto ae
ej:
	nE = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nF = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dh = r
	gw = nE
	gx = nF
	goto af
eh:
	nD = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	Fn194(m, dg, nD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	gv = m.G1
	Fn191(m, gv+202154, 17, gv+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	m.G0 = bh + 16
	goto ej
dq:
	nK = Fn272(m, bZ+502840, aW)
	a = m.M
	gz = nK
	goto dr
dn:
	nO = m.G1
	nP = Fn272(m, nO+502872, b+368)
	a = m.M
	gA = nP
	goto do
dp:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	Fn281(m, b+448, b+184, b0)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gB {
		goto t
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gC
	if gC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto t
de:
	nW = m.G1
	nX = Fn272(m, nW+502920, b+368)
	a = m.M
	gD = nX
	goto df
ag:
	b2 = m.G1
	oa = m.G0
	aX = oa - 16
	m.G0 = aX
	uS = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(aX)+4)) = uS
	ob = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aX + 15
	if ob != 2 {
		goto ek
	}
	gT = b2 + 502940
el:
	m.G0 = aX + 16
	od = *(*int32)(unsafe.Add(a, uint32(gT)))
	Fn282(m, b+368, b+184, k, od)
	a = m.M
	uT = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if uT != 1 {
		q = o
		goto b
	}
	uU = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = uX
	goto a
dg:
	if b1 != 8 {
		dp = an
		gR = b1
		gS = r
		goto ah
	}
	dn = b + 184
	n5 = m.G0
	bj = n5 - 16
	m.G0 = bj
	gM = *(*int32)(unsafe.Add(a, uint32(dn)+36))
	if uint32(gM) < 9 {
		gO = gM
		goto em
	}
	gN = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	if gN < 0 {
		goto en
	}
	gO = gN
em:
	Fn295(m, bj+8, dn, int32(1)<<(uint(32-base.I32_clz(gO))%32))
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if do == -1 {
		goto eo
	}
	if do != 0 {
		goto ep
	}
	gP = m.G1
	Fn296(m, gP+202154, 17, gP+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(n3+gL<<2))) = gE
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = n4 + 1
	goto ag
eq:
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	gL = n2
	goto X
dk:
	n1 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	Fn194(m, dm, n1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
di:
	gK = m.G1
	Fn191(m, gK+202154, 17, gK+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	m.G0 = bi + 16
	goto eq
ah:
	*(*int32)(unsafe.Add(a, uint32(gS+gR<<2))) = gE
	n9 = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = n9 + 1
	goto ag
er:
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dp = r
	gR = n7
	gS = n8
	goto ah
ep:
	n6 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	Fn194(m, do, n6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
en:
	gQ = m.G1
	Fn191(m, gQ+202154, 17, gQ+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	m.G0 = bj + 16
	goto er
ek:
	oc = Fn272(m, b2+502936, aX)
	a = m.M
	gT = oc
	goto el
c9:
	og = Fn272(m, b3+502952, aY)
	a = m.M
	gU = og
	goto da
db:
	gV = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(Y)+36))
	if uint32(b4) < 9 {
		goto es
	}
	gW = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if gW != b4 {
		dq = gW
		goto et
	}
	Fn275(m, Y)
	a = m.M
	ok = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dq = ok
et:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = dq + 1
	ol = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(ol+dq<<2))) = gV
eu:
	kR = 0
	goto dc
es:
	gX = b + 188
	if b4 == 8 {
		goto ev
	}
	dr = b + 220
	gY = b4
	gZ = gX
ew:
	*(*int32)(unsafe.Add(a, uint32(gZ+gY<<2))) = gV
	oo = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = oo + 1
	goto eu
ev:
	Fn275(m, Y)
	a = m.M
	om = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	on = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dr = gX
	gY = om
	gZ = on
	goto ew
c6:
	or = m.G1
	os = Fn272(m, or+502968, b+448)
	a = m.M
	g0 = os
	goto c7
c3:
	ox = Fn272(m, b5+503000, aZ)
	a = m.M
	g1 = ox
	goto c4
cZ:
	oB = m.G1
	oC = Fn272(m, oB+503080, b+448)
	a = m.M
	g2 = oC
	goto c0
cW:
	oG = m.G1
	oH = Fn272(m, oG+503032, b+448)
	a = m.M
	g3 = oH
	goto cX
cY:
	dv = m.G1
	vz = *(*int64)(unsafe.Add(a, uint32(dv)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = vz
	oK = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if oK != 2 {
		goto ex
	}
	g4 = dv + 503052
ey:
	oN = *(*int32)(unsafe.Add(a, uint32(g4)))
	Fn282(m, b+368, b+184, k, oN)
	a = m.M
	vA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if vA != 1 {
		goto ez
	}
	vB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = vE
	goto a
ex:
	oL = m.G1
	oM = Fn272(m, oL+503048, b+448)
	a = m.M
	g4 = oM
	goto ey
ez:
	b6 = m.G1
	oO = m.G0
	a0 = oO - 16
	m.G0 = a0
	vF = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(a0)+4)) = vF
	oP = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a0 + 15
	if oP != 2 {
		goto eA
	}
	g5 = b6 + 503068
eB:
	m.G0 = a0 + 16
	oR = *(*int32)(unsafe.Add(a, uint32(g5)))
	Fn282(m, b+368, b+184, k, oR)
	a = m.M
	vG = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if vG != 1 {
		q = o
		goto b
	}
	vH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = vK
	goto a
eA:
	oQ = Fn272(m, b6+503064, a0)
	a = m.M
	g5 = oQ
	goto eB
cT:
	oU = Fn272(m, b7+503016, a1)
	a = m.M
	g6 = oU
	goto cU
cQ:
	oX = m.G1
	oY = Fn272(m, oX+502984, b+448)
	a = m.M
	g7 = oY
	goto cR
cM:
	o2 = Fn272(m, b8+502888, a2)
	a = m.M
	g8 = o2
	goto cN
cO:
	b9 = m.G1
	o4 = m.G0
	a3 = o4 - 16
	m.G0 = a3
	v3 = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(a3)+4)) = v3
	o5 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a3 + 15
	if o5 != 2 {
		goto eC
	}
	g9 = b9 + 502908
eD:
	m.G0 = a3 + 16
	o7 = *(*int32)(unsafe.Add(a, uint32(g9)))
	Fn282(m, b+368, b+184, k, o7)
	a = m.M
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if v4 != 1 {
		q = o
		goto b
	}
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v8
	goto a
eC:
	o6 = Fn272(m, b9+502904, a3)
	a = m.M
	g9 = o6
	goto eD
cJ:
	pa = Fn272(m, ca+502856, a4)
	a = m.M
	ha = pa
	goto cK
cB:
	wj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = wm
	goto a
cC:
	if cb != 8 {
		dB = an
		hp = cb
		hq = r
		goto ai
	}
	dz = b + 184
	pl = m.G0
	bm = pl - 16
	m.G0 = bm
	hk = *(*int32)(unsafe.Add(a, uint32(dz)+36))
	if uint32(hk) < 9 {
		hm = hk
		goto eE
	}
	hl = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	if hl < 0 {
		goto eF
	}
	hm = hl
eE:
	Fn295(m, bm+8, dz, int32(1)<<(uint(32-base.I32_clz(hm))%32))
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if dA == -1 {
		goto eG
	}
	if dA != 0 {
		goto eH
	}
	hn = m.G1
	Fn296(m, hn+202154, 17, hn+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(pj+hj<<2))) = hc
	pk = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = pk + 1
	q = o
	goto b
eI:
	pi = *(*int32)(unsafe.Add(a, uint32(b)+188))
	hj = pi
	goto W
cG:
	ph = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	Fn194(m, dy, ph)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	hi = m.G1
	Fn191(m, hi+202154, 17, hi+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	m.G0 = bl + 16
	goto eI
ai:
	*(*int32)(unsafe.Add(a, uint32(hq+hp<<2))) = hc
	pp = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = pp + 1
	q = o
	goto b
eJ:
	pn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	po = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dB = r
	hp = pn
	hq = po
	goto ai
eH:
	pm = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	Fn194(m, dA, pm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	ho = m.G1
	Fn191(m, ho+202154, 17, ho+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	m.G0 = bm + 16
	goto eJ
ct:
	wr = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = wu
	goto a
cu:
	if cc != 8 {
		dG = an
		hF = cc
		hG = r
		goto aj
	}
	dE = b + 184
	pz = m.G0
	bo = pz - 16
	m.G0 = bo
	hA = *(*int32)(unsafe.Add(a, uint32(dE)+36))
	if uint32(hA) < 9 {
		hC = hA
		goto eK
	}
	hB = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if hB < 0 {
		goto eL
	}
	hC = hB
eK:
	Fn295(m, bo+8, dE, int32(1)<<(uint(32-base.I32_clz(hC))%32))
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if dF == -1 {
		goto eM
	}
	if dF != 0 {
		goto eN
	}
	hD = m.G1
	Fn296(m, hD+202154, 17, hD+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	px = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(px+hz<<2))) = hs
	py = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = py + 1
	q = o
	goto b
eO:
	pw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	hz = pw
	goto U
cy:
	pv = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	Fn194(m, dD, pv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	hy = m.G1
	Fn191(m, hy+202154, 17, hy+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	m.G0 = bn + 16
	goto eO
aj:
	*(*int32)(unsafe.Add(a, uint32(hG+hF<<2))) = hs
	pD = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = pD + 1
	q = o
	goto b
eP:
	pB = *(*int32)(unsafe.Add(a, uint32(b)+188))
	pC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dG = r
	hF = pB
	hG = pC
	goto aj
eN:
	pA = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	Fn194(m, dF, pA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eL:
	hE = m.G1
	Fn191(m, hE+202154, 17, hE+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	m.G0 = bo + 16
	goto eP
cd:
	cd = hL
	goto ce
cf:
	hN = aL
	goto cg
ch:
	hO = 0
	goto ci
R:
	Fn287(m, b+368)
	a = m.M
	q = iq
	goto b
cj:
	hP = pH
	goto ck
eQ:
	iq = a6
	goto R
k:
	if cd != dI {
		dH = dH + 4
		hQ = dI
		ce = a6
		goto cl
	}
	goto eQ
cm:
	cg = Fn285(m, 0)
	a = m.M
	dO = m.Env.PyObject_GetItem(m, G, cg)
	a = m.M
	if dO != 0 {
		a5 = dO
		goto eR
	}
	Fn286(m, b+448)
	a = m.M
	pU = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if pU == 0 {
		goto eS
	}
	wD = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = wG
eT:
	a5 = ce
eR:
	h5 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < h5 {
		goto ak
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = h6
	if h6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ak:
	if dO != 0 {
		goto eU
	}
	wH = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = wK
	h7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < h7 {
		goto al
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = h8
	if h8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	Fn287(m, b+368)
	a = m.M
	goto a
cn:
	if cf != 8 {
		h3 = cf
		dN = an
		h4 = r
		goto am
	}
	dL = b + 184
	pP = m.G0
	bq = pP - 16
	m.G0 = bq
	hY = *(*int32)(unsafe.Add(a, uint32(dL)+36))
	if uint32(hY) < 9 {
		h0 = hY
		goto eV
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	if hZ < 0 {
		goto eW
	}
	h0 = hZ
eV:
	Fn295(m, bq+8, dL, int32(1)<<(uint(32-base.I32_clz(h0))%32))
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if dM == -1 {
		goto eX
	}
	if dM != 0 {
		goto eY
	}
	h1 = m.G1
	Fn296(m, h1+202154, 17, h1+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	pN = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(pN+hX<<2))) = G
	pO = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = pO + 1
	a6 = ce
	goto k
eZ:
	pM = *(*int32)(unsafe.Add(a, uint32(b)+188))
	hX = pM
	goto S
cr:
	pL = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	Fn194(m, dK, pL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	hW = m.G1
	Fn191(m, hW+202154, 17, hW+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	m.G0 = bp + 16
	goto eZ
am:
	*(*int32)(unsafe.Add(a, uint32(h4+h3<<2))) = G
	pT = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = pT + 1
	a6 = ce
	goto k
e0:
	pR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	pS = *(*int32)(unsafe.Add(a, uint32(b)+192))
	h3 = pR
	dN = r
	h4 = pS
	goto am
eY:
	pQ = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	Fn194(m, dM, pQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eW:
	h2 = m.G1
	Fn191(m, h2+202154, 17, h2+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eX:
	m.G0 = bq + 16
	goto e0
eS:
	Fn189(m, b+416)
	a = m.M
	goto eT
eU:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(ch) < 9 {
		goto e1
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if h9 != ch {
		ig = h9
		goto an
	}
	dP = b + 184
	pV = m.G0
	br = pV - 16
	m.G0 = br
	ia = *(*int32)(unsafe.Add(a, uint32(dP)+36))
	if uint32(ia) < 9 {
		ic = ia
		goto e2
	}
	ib = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if ib < 0 {
		goto e3
	}
	ic = ib
e2:
	Fn295(m, br+8, dP, int32(1)<<(uint(32-base.I32_clz(ic))%32))
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if dQ == -1 {
		goto e4
	}
	if dQ != 0 {
		goto e5
	}
	id = m.G1
	Fn296(m, id+202154, 17, id+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	io = *(*int32)(unsafe.Add(a, uint32(G)))
	if io <= 1073741823 {
		goto e6
	}
	a6 = a5
	goto k
e1:
	if ch != 8 {
		im = ch
		dT = an
		in = r
		goto ap
	}
	dR = b + 184
	p0 = m.G0
	bs = p0 - 16
	m.G0 = bs
	ih = *(*int32)(unsafe.Add(a, uint32(dR)+36))
	if uint32(ih) < 9 {
		ij = ih
		goto e7
	}
	ii = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	if ii < 0 {
		goto e8
	}
	ij = ii
e7:
	Fn295(m, bs+8, dR, int32(1)<<(uint(32-base.I32_clz(ij))%32))
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if dS == -1 {
		goto e9
	}
	if dS != 0 {
		goto fa
	}
	ik = m.G1
	Fn296(m, ik+202154, 17, ik+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	pY = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(pY+ig<<2))) = a5
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = pZ + 1
	goto ao
fb:
	pX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ig = pX
	goto an
e5:
	pW = *(*int32)(unsafe.Add(a, uint32(br)+12))
	Fn194(m, dQ, pW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	ie = m.G1
	Fn191(m, ie+202154, 17, ie+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	m.G0 = br + 16
	goto fb
ap:
	*(*int32)(unsafe.Add(a, uint32(in+im<<2))) = a5
	p4 = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = p4 + 1
	goto ao
fc:
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	im = p2
	dT = r
	in = p3
	goto ap
fa:
	p1 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	Fn194(m, dS, p1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e8:
	il = m.G1
	Fn191(m, il+202154, 17, il+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	m.G0 = bs + 16
	goto fc
e6:
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ip
	if ip != 0 {
		a6 = a5
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	a6 = a5
	goto k
bl:
	p6 = m.G1
	p7 = Fn272(m, p6+500952, b+368)
	a = m.M
	ir = p7
	goto bm
u:
	iM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iM {
		goto h
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iN
	if iN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto h
fd:
	Fn193(m, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fe:
	Fn193(m, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ff:
	Fn193(m, ci)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = xJ
	xK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = xM
	iK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iK {
		goto m
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iL
	if iL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto m
f:
	iI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iI {
		goto ar
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iJ
	if iJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	qV = m.G15
	if E == qV {
		goto h
	}
	goto aq
bo:
	qi = m.G1
	qj = Fn272(m, qi+500968, b+368)
	a = m.M
	dW = qj
	goto bp
bn:
	ci = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if ci == 0 {
		goto fg
	}
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	qd = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[16])))
	if qd == 2 {
		goto fh
	}
	Fn187(m, b+495)
	a = m.M
fh:
	qe = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[17])))
	if qc == qf {
		goto ff
	}
	cj = b + 376
	iu = 0
	qg = m.G0
	iv = 48
	v = qg - iv
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = ci
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(iu)
	*(*uint8)(unsafe.Add(a, uint32(v)+36)) = uint8(iu)
	qh = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+47)) = uint8(qh)
	Fn3039(m, v+36, v+47)
	a = m.M
	wN = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(cj)+24)) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(cj)+16)) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(cj)+8)) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(cj))) = wQ
	m.G0 = v + iv
	wR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = wS
	wT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = wU
fi:
	wV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = wY
	goto aq
fg:
	Fn189(m, b+256)
	a = m.M
	goto fi
as:
	qM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	qN = m.Env.PyList_Append(m, qM, ao)
	a = m.M
	if -1 < qN {
		goto u
	}
	cm = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cm == 0 {
		goto fj
	}
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	qQ = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[16])))
	if qQ == 2 {
		goto fk
	}
	Fn187(m, b+495)
	a = m.M
fk:
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[17])))
	if qP == qS {
		goto fd
	}
	iG = 0
	qT = m.G0
	iH = 48
	y = qT - iH
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = cm
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(iG)
	*(*uint8)(unsafe.Add(a, uint32(y)+36)) = uint8(iG)
	qU = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+47)) = uint8(qU)
	Fn3039(m, y+36, y+47)
	a = m.M
	xx = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = xA
	m.G0 = y + iH
	xB = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = xE
fl:
	xF = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = xI
	goto f
at:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = eO
	xo = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = xp
	xq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(t))) = xq
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = eO
	xr = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = xr
	xs = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(s))) = xt
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eO
	xu = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = xw
	qJ = m.G14
	iE = *(*int32)(unsafe.Add(a, uint32(qJ)))
	if 1073741823 < iE {
		goto f
	}
	qK = m.G14
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(qK))) = iF
	if iF != 0 {
		goto f
	}
	qL = m.G14
	m.Env.X_Py_Dealloc(m, qL)
	a = m.M
	goto f
bv:
	iC = 0
	qH = m.G0
	iD = 48
	x = qH - iD
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = ck
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(iC)
	*(*uint8)(unsafe.Add(a, uint32(x)+36)) = uint8(iC)
	qI = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+47)) = uint8(qI)
	Fn3039(m, x+36, x+47)
	a = m.M
	xg = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = xj
	m.G0 = x + iD
	xk = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = xl
	xm = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = xn
	goto at
I:
	qE = m.G14
	iA = *(*int32)(unsafe.Add(a, uint32(qE)))
	if 1073741823 < iA {
		goto au
	}
	qF = m.G14
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(qF))) = iB
	if iB != 0 {
		goto au
	}
	qG = m.G14
	m.Env.X_Py_Dealloc(m, qG)
	a = m.M
au:
	if iz != 0 {
		goto as
	}
	goto u
bs:
	iz = 1
	goto I
bq:
	qv = *(*int32)(unsafe.Add(a, uint32(dW)))
	qw = m.Env.PyDict_Contains(m, E, qv)
	a = m.M
	switch qw {
	case 0:
		goto u
	case 1:
		goto as
	default:
	}
	cl = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cl == 0 {
		goto fm
	}
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	qz = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[16])))
	if qz == 2 {
		goto fn
	}
	Fn187(m, b+495)
	a = m.M
fn:
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[17])))
	if qy == qB {
		goto fe
	}
	ix = 0
	qC = m.G0
	iy = 48
	w = qC - iy
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = cl
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(ix)
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(ix)
	qD = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+47)) = uint8(qD)
	Fn3039(m, w+36, w+47)
	a = m.M
	wZ = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w0
	w1 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = w2
	m.G0 = w + iy
	w3 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w6
fo:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = eN
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(t))) = w9
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = eN
	xa = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = xb
	xc = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(s))) = xc
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eN
	xd = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = xd
	xe = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = xf
	goto f
bt:
	Fn189(m, b+136)
	a = m.M
	goto at
fm:
	Fn189(m, b+136)
	a = m.M
	goto fo
fj:
	Fn189(m, b+184)
	a = m.M
	goto fl
bh:
	qX = m.G1
	qY = Fn272(m, qX+501032, b+448)
	a = m.M
	iO = qY
	goto bi
bj:
	z = *(*int32)(unsafe.Add(a, uint32(b)+372))
	iP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iP {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = iP + 1
fp:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dY != q1 {
		goto av
	}
	q2 = m.G0
	aM = q2 - 16
	m.G0 = aM
	dZ = 4
	iQ = *(*int32)(unsafe.Add(a, uint32(bG)))
	q3 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	iR = iQ << 1
	if uint32(dZ) < uint32(iR) {
		goto fq
	}
	d0 = dZ
fr:
	iS = 4
	Fn259(m, aM+dZ, iQ, q3, d0, iS, iS)
	a = m.M
	q4 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if q4 != 1 {
		goto fs
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	q6 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Fn257(m, q5, q6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(q8+dY<<2))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dY + 1
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ra = m.Env.PyDict_Contains(m, q9, z)
	a = m.M
	switch ra {
	case 0:
		goto ft
	case 1:
		goto fu
	default:
	}
	Fn286(m, b+368)
	a = m.M
	xW = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if xW != 1 {
		goto fv
	}
	xX = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x0
fw:
	kS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+262)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+270)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+278)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+286)) = kV
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = kV
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = kU
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = kT
	*(*int64)(unsafe.Add(a, uint32(l))) = kS
g:
	jd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jd {
		goto d
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = je
	if je != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
fq:
	d0 = iR
	goto fr
fs:
	q7 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	*(*int32)(unsafe.Add(a, uint32(bG))) = d0
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = q7
	m.G0 = aM + 16
	goto av
aw:
	jb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jb {
		cw = ct
		ba = o
		goto o
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jc
	if jc != 0 {
		cw = ct
		ba = o
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	cw = ct
	ba = o
	goto o
fx:
	Fn193(m, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fy:
	Fn193(m, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fu:
	rx = m.G15
	i6 = *(*int32)(unsafe.Add(a, uint32(rx)))
	if 1073741824 <= i6 {
		goto fz
	}
	ry = m.G15
	*(*int32)(unsafe.Add(a, uint32(ry))) = i6 + 1
fz:
	rz = *(*int32)(unsafe.Add(a, uint32(b)+64))
	rA = m.G15
	d4 = m.Env.PyDict_SetItem(m, rz, z, rA)
	a = m.M
	rB = base.B2i32(-1 < d4)
	if -1 < d4 {
		goto fA
	}
	cs = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cs == 0 {
		goto fB
	}
	rC = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	rE = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[16])))
	if rE == 2 {
		goto fC
	}
	Fn187(m, b+495)
	a = m.M
fC:
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[17])))
	if rD == rG {
		goto fx
	}
	i7 = 0
	rH = m.G0
	i8 = 48
	B = rH - i8
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = cs
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(i7)
	*(*uint8)(unsafe.Add(a, uint32(B)+36)) = uint8(i7)
	rI = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+47)) = uint8(rI)
	Fn3039(m, B+36, B+47)
	a = m.M
	yk = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = yk
	yl = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = yl
	ym = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ym
	yn = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = yn
	m.G0 = B + i8
	yo = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = yo
	yp = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = yr
fD:
	ys = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = yv
fA:
	rJ = m.G15
	i9 = *(*int32)(unsafe.Add(a, uint32(rJ)))
	if 1073741823 < i9 {
		goto ax
	}
	rK = m.G15
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(rK))) = ja
	if ja != 0 {
		goto ax
	}
	rL = m.G15
	m.Env.X_Py_Dealloc(m, rL)
	a = m.M
ax:
	if -1 < d4 {
		goto fE
	}
	yw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l))) = yz
	goto g
ft:
	rb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 0
	cn = m.Env.PyDict_GetItemRef(m, rc, z, b+416)
	a = m.M
	if -1 < cn {
		goto fF
	}
	co = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if co == 0 {
		goto fG
	}
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(co)+4))
	rf = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[16])))
	if rf == 2 {
		goto fH
	}
	Fn187(m, b+495)
	a = m.M
fH:
	rg = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[17])))
	if re == rh {
		goto fy
	}
	cp = b + 376
	iT = 0
	ri = m.G0
	iU = 48
	A = ri - iU
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = co
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(iT)
	*(*uint8)(unsafe.Add(a, uint32(A)+36)) = uint8(iT)
	rj = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+47)) = uint8(rj)
	Fn3039(m, A+36, A+47)
	a = m.M
	x1 = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(cp)+24)) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(cp)+16)) = x2
	x3 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(cp)+8)) = x3
	x4 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(cp))) = x4
	m.G0 = A + iU
	x5 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x5
	x6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x7
	x8 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x8
fI:
	kW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kZ
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = kZ
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = kY
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = kX
	*(*int64)(unsafe.Add(a, uint32(l))) = kW
	goto g
fv:
	Fn189(m, b+448)
	a = m.M
	goto fw
fF:
	rk = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if cn != 0 {
		goto fJ
	}
	H = 0
fK:
	if cn == 0 {
		goto fL
	}
	rl = m.G15
	if H != rl {
		goto fM
	}
fL:
	iV = 4
	iW = Fn289(m, iV, iV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iW))) = z
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+172)) = uint8(d1)
	rm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = rm + 494996
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iW
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(d1)
	if cn == d1 {
		goto d
	}
	iX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iX {
		goto d
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iY
	if iY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
fG:
	Fn189(m, b+448)
	a = m.M
	goto fI
fJ:
	H = rk
	goto fK
fM:
	rn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn290(m, b+368, rn, z, k)
	a = m.M
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if x9 != 1 {
		goto fN
	}
	ya = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ya
	yb = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = yb
	yc = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l))) = yd
	iZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iZ {
		goto g
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = i0
	if i0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto g
fN:
	aa = b + 184
	cq = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	if uint32(cq) < 9 {
		goto fO
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if i1 != cq {
		d2 = i1
		goto fP
	}
	Fn275(m, aa)
	a = m.M
	ro = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	d2 = ro
fP:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = d2 + 1
	rp = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(rp+d2<<2))) = H
fQ:
	cr = m.G1
	rt = m.G0
	a7 = rt - 16
	m.G0 = a7
	ye = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(a7)+4)) = ye
	ru = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a7 + 15
	if ru != 2 {
		goto fR
	}
	i5 = cr + 501004
fS:
	m.G0 = a7 + 16
	rw = *(*int32)(unsafe.Add(a, uint32(i5)))
	Fn282(m, b+368, b+184, k, rw)
	a = m.M
	yf = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if yf != 1 {
		goto fT
	}
	yg = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = yh
	yi = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l))) = yj
	goto g
fO:
	i2 = b + 188
	if cq == 8 {
		goto fU
	}
	d3 = b + 220
	i3 = cq
	i4 = i2
fV:
	*(*int32)(unsafe.Add(a, uint32(i4+i3<<2))) = H
	rs = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = rs + 1
	goto fQ
fU:
	Fn275(m, aa)
	a = m.M
	rq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	d3 = i2
	i3 = rq
	i4 = rr
	goto fV
fR:
	rv = Fn272(m, cr+501000, a7)
	a = m.M
	i5 = rv
	goto fS
fT:
	ct = 1
	goto aw
fB:
	Fn189(m, b+448)
	a = m.M
	goto fD
fE:
	ct = 0
	goto aw
bc:
	rN = m.G1
	rO = Fn272(m, rN+502792, b+448)
	a = m.M
	jf = rO
	goto bd
be:
	cu = m.G1
	rR = m.G0
	a8 = rR - 16
	m.G0 = a8
	yJ = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(a8)+4)) = yJ
	rS = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a8 + 15
	if rS != 2 {
		goto fW
	}
	jg = cu + 502812
fX:
	m.G0 = a8 + 16
	rU = *(*int32)(unsafe.Add(a, uint32(jg)))
	Fn279(m, b+368, b+184, k, rU)
	a = m.M
	yK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if yK != 1 {
		goto fY
	}
	yL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = yL
	yM = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = yM
	yN = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = yO
	goto a
fW:
	rT = Fn272(m, cu+502808, a8)
	a = m.M
	jg = rT
	goto fX
fY:
	cv = m.G1
	rV = m.G0
	a9 = rV - 16
	m.G0 = a9
	yP = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(a9)+4)) = yP
	rW = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(a9))) = a9 + 15
	if rW != 2 {
		goto fZ
	}
	jh = cv + 502828
f0:
	m.G0 = a9 + 16
	rY = *(*int32)(unsafe.Add(a, uint32(jh)))
	Fn280(m, b+368, b+184, k, rY)
	a = m.M
	yQ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if yQ != 1 {
		q = o
		goto b
	}
	yR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = yR
	yS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = yU
	goto a
fZ:
	rX = Fn272(m, cv+502824, a9)
	a = m.M
	jh = rX
	goto f0
a9:
	r0 = m.G1
	r1 = Fn272(m, r0+502632, b+448)
	a = m.M
	ji = r1
	goto ba
bb:
	d7 = m.G1
	y0 = *(*int64)(unsafe.Add(a, uint32(d7)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = y0
	r4 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 495
	if r4 != 2 {
		goto f1
	}
	jj = d7 + 502652
f2:
	r7 = *(*int32)(unsafe.Add(a, uint32(jj)))
	Fn282(m, b+368, b+184, k, r7)
	a = m.M
	y1 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if y1 != 1 {
		q = o
		goto b
	}
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y3
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y5
	goto a
f1:
	r5 = m.G1
	r6 = Fn272(m, r5+502648, b+448)
	a = m.M
	jj = r6
	goto f2
a7:
	r9 = m.G1
	sa = Fn272(m, r9+502600, b+448)
	a = m.M
	jk = sa
	goto a8
F:
	so = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ed = ea * 12
	cx = so + ed
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = fk
	*(*uint8)(unsafe.Add(a, uint32(cx)+1)) = uint8(cw)
	js = 1
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(js)
	ee = ea + js
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ee
	zl = *(*int64)(unsafe.Add(a, uint32(bE)))
	*(*int64)(unsafe.Add(a, uint32(c))) = zl
	zm = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(bE)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = zn
	sp = *(*int32)(unsafe.Add(a, uint32(bE)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = sq
	cy = *(*int32)(unsafe.Add(a, uint32(b)+188))
	I = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sr = base.B2i32(8 < uint32(I))
	if 8 < uint32(I) {
		goto f3
	}
	ef = I
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ef
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = jt
	if 8 < uint32(I) {
		goto f5
	}
	ju = jt
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ju
	if 8 < uint32(I) {
		goto f7
	}
	cz = cy
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = cz
	if ef == 0 {
		goto v
	}
	if uint32(I) < 9 {
		goto f9
	}
	ss = *(*int32)(unsafe.Add(a, uint32(b)+376))
	st = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eg = ed + 16
	eh = ss + cy<<2 + -4
	ei = cy + -1
	ej = ee
	cA = st
ga:
	su = *(*int32)(unsafe.Add(a, uint32(eh)))
	if ej != cA {
		jz = cA
		goto ay
	}
	jv = ei + 1
	if jv != 0 {
		goto gb
	}
	ek = -1
gc:
	sv = m.G0
	aO = sv - 16
	m.G0 = aO
	el = ek + cA
	if uint32(ek) <= uint32(el) {
		goto gd
	}
	jw = 0
	Fn257(m, jw, jw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ge:
	goto F
a2:
	ec = jr
	goto a3
a4:
	sn = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = ec
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = sn
	m.G0 = aN + 16
	goto ge
f3:
	ef = cy
	goto f4
f5:
	ju = I
	goto f6
f7:
	cz = 0
	goto f8
v:
	if uint32(I) < 9 {
		goto gf
	}
	jP = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if cz == 0 {
		goto gg
	}
	jQ = cz
	ex = jP
gh:
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	jR = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < jR {
		goto az
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = jS
	if jS != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
az:
	jT = jQ + -1
	if jT != 0 {
		jQ = jT
		ex = ex + 4
		goto gh
	}
gg:
	m.Env.Free(m, jP)
	a = m.M
gf:
	jU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jU {
		aQ = ba
		goto e
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jV
	if jV != 0 {
		aQ = ba
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aQ = ba
	goto e
f9:
	sE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cB = I + -1
	ep = ed + 16
	eq = b + 368 + I<<2
	er = ee
	cC = sE
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = cB
	sF = *(*int32)(unsafe.Add(a, uint32(eq)))
	if er != cC {
		jJ = cC
		goto aA
	}
	jF = cB + 1
	if jF != 0 {
		goto gj
	}
	es = -1
gk:
	sG = m.G0
	aP = sG - 16
	m.G0 = aP
	et = es + cC
	if uint32(es) <= uint32(et) {
		goto gl
	}
	jG = 0
	Fn257(m, jG, jG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = 0
	goto v
ay:
	sC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	jA = sC + eg
	*(*int32)(unsafe.Add(a, uint32(jA))) = su
	jB = -4
	sD = 0
	*(*uint8)(unsafe.Add(a, uint32(jA+jB))) = uint8(sD)
	jC = ej + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jC
	jD = -1
	jE = ei + jD
	if jE != jD {
		eg = eg + 12
		eh = eh + jB
		ei = jE
		ej = jC
		cA = jz
		goto ga
	}
	goto gm
gb:
	ek = jv
	goto gc
gn:
	sB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	jz = sB
	goto ay
gd:
	em = 4
	jx = *(*int32)(unsafe.Add(a, uint32(D)))
	sw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jy = jx << 1
	if uint32(el) < uint32(jy) {
		goto gp
	}
	en = el
gq:
	if uint32(en) < uint32(em) {
		goto gr
	}
	eo = en
gs:
	Fn259(m, aO+em, jx, sw, eo, 4, 12)
	a = m.M
	sx = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if sx != 1 {
		goto gt
	}
	sy = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	sz = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Fn257(m, sy, sz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gp:
	en = jy
	goto gq
gr:
	eo = em
	goto gs
gt:
	sA = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = eo
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = sA
	m.G0 = aO + 16
	goto gn
aA:
	sN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	jK = sN + ep
	*(*int32)(unsafe.Add(a, uint32(jK))) = sF
	jL = -4
	sO = 0
	*(*uint8)(unsafe.Add(a, uint32(jK+jL))) = uint8(sO)
	jM = er + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jM
	jN = -1
	jO = cB + jN
	if jO != jN {
		cB = jO
		ep = ep + 12
		eq = eq + jL
		er = jM
		cC = jJ
		goto gi
	}
	goto v
gj:
	es = jF
	goto gk
gu:
	sM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	jJ = sM
	goto aA
gl:
	eu = 4
	jH = *(*int32)(unsafe.Add(a, uint32(D)))
	sH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jI = jH << 1
	if uint32(et) < uint32(jI) {
		goto gv
	}
	ev = et
gw:
	if uint32(ev) < uint32(eu) {
		goto gx
	}
	ew = ev
gy:
	Fn259(m, aP+eu, jH, sH, ew, 4, 12)
	a = m.M
	sI = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if sI != 1 {
		goto gz
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	sK = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	Fn257(m, sJ, sK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gv:
	ev = jI
	goto gw
gx:
	ew = eu
	goto gy
gz:
	sL = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = ew
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = sL
	m.G0 = aP + 16
	goto gu
E:
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
	goto n
a1:
	eF = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	kc = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < kc {
		goto n
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = kd
	if kd != 0 {
		goto n
	}
	ke = eF
	goto E
y:
	m.Env.X_Py_Dealloc(m, kz)
	a = m.M
	goto l
aT:
	eK = *(*int32)(unsafe.Add(a, uint32(bu+8)))
	kx = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < kx {
		goto l
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = ky
	if ky != 0 {
		goto l
	}
	kz = eK
	goto y
}
func Fn622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ug, b, g9, c, uh, ui, uj, uk, ul, um, un, uo, cg, bN, be, ha int32
	var up, hb, uq, ur, us, ut, uu, uv, uw, dC, bO, bf, hc, ux, hd, uy int32
	var uz, uA, uB, uC, he, hf, uD, uE, uF, uG, uH, bP, dD, uI, bg, uJ int32
	var hg, uK, uL, uM, uN, hh, hi, dE, uO, dF, uP, uQ, aq, uR, uS, uT int32
	var hj, hk, uU, hl, uV, uW, uX, uY, uZ, u0, dG, hm, u1, dH, u2, dI int32
	var dJ, u3, u4, ar, u5, u6, u7, hn, ho, u8, hp, u9, va, vb, vc, dK int32
	var vd, dL, ve, vf, as, vg, vh, vi, hq, hr, vj, hs, vk, vl, vm, vn int32
	var dM, ht, vo, dN, vp, hu, hv, vq, vr, vs, dO, hw, vt, dP, vu, hx int32
	var dQ, dR, vv, vw, at, vx, vy, vz, hy, hz, vA, hA, vB, vC, hB, vD int32
	var vE, vF, vG, dS, hC, vH, dT, vI, hD, dU, bh, hE, vJ, vK, hF, hG int32
	var hH, dV, vL, vM, au, vN, vO, vP, hI, hJ, vQ, hK, vR, vS, hL, dW int32
	var bi, hM, vT, vU, hN, hO, hP, dX, vV, vW, av, vX, vY, vZ, hQ, hR int32
	var v0, hS, v1, v2, ch, v3, v4, v5, hT, v6, dY, v7, v8, aw, v9, wa int32
	var wb, hU, hV, wc, hW, wd, we, hX, wf, hY, wg, wh, wi, wj, wk, hZ int32
	var wl, h0, wm, bQ, wn, wo, wp, h1, wq, dZ, wr, ws, ax, wt, wu, wv int32
	var h2, h3, ww, h4, wx, wy, h5, wz, h6, wA, wB, wC, h7, wD, h8, wE int32
	var d0, wF, wG, l, wH, d1, wI, Q, h9, d2, wJ, wK, ay, wL, wM, wN int32
	var ia, ib, wO, ic, wP, id, ie, wQ, ig, ih, d3, wR, d4, wS, wT, az int32
	var wU, wV, wW, ii, ij, wX, ik, wY, wZ, w0, d5, w1, il, w2, aA, w3 int32
	var w4, w5, im, in, w6, io, w7, w8, w9, xa, d6, xb, xc, n, xd, d7 int32
	var xe, R, ip, d8, xf, xg, aB, xh, xi, xj, iq, ir, xk, is, xl, it int32
	var iu, xm, iv, iw, i, xn, xo, xp, ix, xq, d9, xr, xs, xt, aC, xu int32
	var xv, xw, iy, iz, xx, iA, xy, xz, iB, xA, iC, xB, xC, iD, xD, ci int32
	var xE, cj, iE, xF, xG, iF, xH, iG, xI, xJ, xK, xL, iH, iI, ea, xM int32
	var xN, iJ, xO, aD, xP, xQ, xR, iK, iL, xS, iM, xT, xU, xV, ck, cl int32
	var iN, aE, iO, xW, xX, xY, xZ, iP, x0, eb, x1, x2, x3, aF, x4, x5 int32
	var x6, iQ, iR, x7, iS, x8, x9, iT, ya, iU, yb, yc, iV, yd, iW, aG int32
	var ye, ec, yf, C, iX, iY, yg, yh, yi, yj, yk, yl, ym, iZ, yn, yo int32
	var ed, i0, i1, i2, i3, i4, i5, ee, i6, i7, yp, yq, i8, yr, i9, ys int32
	var bR, ja, yt, yu, yv, yw, jb, yx, ef, yy, yz, yA, aH, yB, yC, yD int32
	var jc, jd, yE, je, yF, yG, jf, yH, jg, yI, yJ, jh, yK, aI, yL, eg int32
	var yM, D, ji, jj, yN, yO, yP, yQ, yR, yS, yT, jk, yU, yV, eh, jl int32
	var jm, jn, jo, jp, jq, ei, jr, js, yW, yX, jt, yY, ju, yZ, w, y0 int32
	var ej, y1, y2, y3, y4, y5, jv, S, jw, ek, y6, jx, y7, aJ, y8, y9 int32
	var za, jy, jz, zb, jA, zc, jB, jC, jD, jE, zd, jF, ze, cm, cn, jG int32
	var zf, jH, jI, E, zg, zh, zi, jJ, zj, el, zk, zl, zm, aK, zn, zo int32
	var zp, jK, jL, zq, jM, zr, zs, jN, zt, jO, zu, zv, jP, zw, zx, jQ int32
	var em, zy, jR, co, jS, zz, en, zA, zB, I, jT, eo, jU, zC, zD, zE int32
	var zF, ep, jV, jW, zG, zH, zI, zJ, zK, jX, zL, zM, zN, zO, zP, zQ int32
	var jY, cp, eq, jZ, aL, zR, zS, zT, zU, T, zV, er, j0, zW, es, zX int32
	var zY, zZ, j1, z0, z1, z2, z3, z4, z5, j2, z6, z7, z8, z9, Aa, et int32
	var j3, j4, j5, j6, eu, j7, j8, Ab, Ac, ev, j9, ka, kb, kc, Ad, kd int32
	var Ae, ke, Af, U, Ag, Ah, Ai, kf, Aj, kg, Ak, cq, kh, Al, Am, An int32
	var Ao, bS, Ap, Aq, Ar, ew, As, At, Au, aM, Av, Aw, Ax, ki, kj, Ay int32
	var kk, Az, AA, AB, d, AC, kl, km, kn, AD, AE, ex, ko, kp, ey, kq int32
	var V, kr, ez, ks, AF, J, kt, AG, AH, AI, aN, AJ, AK, AL, AM, AN int32
	var AO, AP, AQ, AR, ku, AS, AT, AU, AV, AW, AX, kv, cr, eA, kw, aO int32
	var AY, AZ, A0, A1, W, A2, eB, kx, A3, eC, A4, A5, A6, ky, A7, A8 int32
	var A9, Ba, Bb, Bc, kz, Bd, Be, Bf, Bg, Bh, eD, kA, kB, kC, kD, Bi int32
	var Bj, eE, kE, kF, kG, kH, kI, kJ, kK, kL, kM, Bk, Bl, o, Bm, Bn int32
	var kN, kO, eF, Bo, Bp, kP, Bq, aP, Br, Bs, Bt, kQ, kR, Bu, kS, Bv int32
	var Bw, e, Bx, kT, kU, kV, kW, kX, By, Bz, eG, kY, kZ, eH, k0, X int32
	var k1, eI, k2, BA, K, k3, BB, BC, BD, aQ, BE, BF, BG, BH, BI, BJ int32
	var BK, BL, BM, k4, BN, BO, BP, BQ, BR, BS, k5, cs, eJ, k6, aR, BT int32
	var BU, BV, BW, Y, BX, eK, k7, BY, eL, BZ, B0, B1, k8, B2, B3, B4 int32
	var B5, B6, B7, k9, B8, B9, Ca, Cb, Cc, eM, la, lb, lc, ld, Cd, Ce int32
	var eN, le, lf, lg, lh, li, lj, lk, ll, lm, Cf, Cg, ct, Ch, Ci, ln int32
	var eO, Cj, Ck, lo, Cl, aS, Cm, Cn, Co, lp, lq, Cp, lr, Cq, Cr, Cs int32
	var Ct, eP, ls, Cu, bT, eQ, Cv, lt, cu, lu, Cw, eR, Cx, Cy, L, lv int32
	var eS, lw, Cz, CA, CB, CC, eT, lx, ly, CD, CE, CF, CG, CH, lz, CI int32
	var CJ, CK, CL, CM, CN, lA, cv, eU, lB, aT, CO, CP, CQ, CR, Z, CS int32
	var eV, lC, CT, eW, CU, CV, CW, lD, CX, CY, CZ, C0, C1, C2, lE, C3 int32
	var C4, C5, C6, C7, eX, lF, lG, lH, lI, eY, lJ, lK, C8, C9, eZ, lL int32
	var lM, lN, lO, Da, lP, Db, lQ, Dc, aa, Dd, De, lR, Df, e0, Dg, Dh int32
	var cw, lS, Di, Dj, Dk, Dl, Dm, Dn, lT, lU, Do, Dp, Dq, e1, Dr, Ds int32
	var Dt, cx, cy, Du, bU, Dv, lV, Dw, Dx, lW, Dy, Dz, e2, DA, DB, DC int32
	var lX, bV, DD, lY, DE, DF, lZ, DG, DH, DI, l5, bj, l6, DJ, l7, DK int32
	var l8, l9, ma, DL, DM, e3, DN, DO, DP, mb, mc, DQ, md, ab, DR, bk int32
	var me, DS, DT, DU, DV, mf, DW, bl, mg, mh, DX, mi, mj, mk, ml, bW int32
	var mm, DY, DZ, D0, cz, mn, D1, D2, D3, D4, cA, mo, mp, mq, mr, D5 int32
	var D6, bm, e4, D7, D8, D9, Ea, ms, mt, Eb, Ec, Ed, Ee, N, Ef, Eg int32
	var Eh, Ei, Ej, Ek, El, Em, mu, mv, En, Eo, Ep, mw, mx, k, Eq, Er int32
	var my, Es, Et, Eu, e5, cB, Ev, aU, e6, mz, mA, Ew, mB, mC, e7, e8 int32
	var Ex, Ey, Ez, EA, EB, e9, EC, ED, fa, EE, EF, EG, EH, EI, cC, EJ int32
	var EK, mD, EL, EM, fb, mE, ac, mF, mG, fc, O, mH, aV, g, mI, mJ int32
	var EN, EO, EP, bX, cD, mK, EQ, mL, ER, ES, mM, ET, EU, EV, EW, mN int32
	var EX, EY, mO, EZ, F, fd, fe, mP, cE, mQ, E0, r, bn, mR, mS, mT int32
	var E1, E2, E3, E4, E5, E6, E7, E8, E9, Fa, h, Fb, Fc, Fd, ff, mU int32
	var Fe, Ff, mV, Fg, mW, Fh, mX, mY, mZ, Fi, Fj, Fk, cF, m0, m1, aW int32
	var aX, m2, Fl, Fm, m3, m4, m5, Fn, m6, Fo, Fp, m7, m8, m9, na, nb int32
	var Fq, Fr, nc, nd, ne, aY, Fs, ad, Ft, fg, nf, Fu, fh, Fv, Fw, Fx int32
	var ng, Fy, Fz, FA, FB, FC, FD, nh, FE, ni, nj, FF, FG, nk, nl, fi int32
	var nm, nn, no, np, cG, cH, nq, nr, ns, nt, cI, nu, nv, FH, FI, nw int32
	var ae, FJ, FK, t, x, y, FL, FM, nx, ny, fj, nz, nA, nB, nC, nD int32
	var nE, bY, bo, nF, nG, FN, af, FO, nH, FP, ag, FQ, fk, FR, G, nI int32
	var nJ, FS, FT, FU, FV, FW, FX, FY, fl, nK, FZ, fm, F0, nL, F1, bp int32
	var F2, nM, F3, F4, fn, F5, F6, F7, ah, F8, nN, F9, Ga, fo, Gb, Gc int32
	var Gd, aZ, Ge, Gf, Gg, nO, nP, Gh, nQ, Gi, Gj, nR, nS, nT, fp, nU int32
	var nV, fq, nW, Gk, Gl, Gm, cJ, nX, nY, cK, nZ, Gn, Go, Gp, Gq, n0 int32
	var Gr, fr, Gs, Gt, a0, Gu, Gv, Gw, n1, n2, Gx, n3, Gy, Gz, n4, GA int32
	var n5, GB, fs, GC, n6, GD, GE, GF, GG, n7, GH, n8, GI, cL, GJ, GK int32
	var GL, n9, GM, ft, GN, GO, GP, a1, GQ, GR, GS, oa, ob, GT, oc, GU int32
	var GV, od, GW, oe, GX, GY, of, GZ, G3, og, G7, G8, oh, G9, oi, Ha int32
	var fu, P, Hb, bq, cM, oj, Hc, ok, ol, om, on, Hd, He, oo, op, fv int32
	var fw, Hf, fx, Hg, fy, oq, or, Hh, Hi, Hj, os, Hk, ot, Hl, Hm, Hn int32
	var Ho, Hp, cN, bZ, b0, fz, Hq, Hr, a2, Hs, Ht, Hu, ou, ov, Hv, ow int32
	var Hw, Hx, cO, Hy, br, Hz, HA, ox, HB, HC, cP, oy, oz, oA, HD, a3 int32
	var bs, oB, HE, HF, HG, HH, fA, HI, HJ, HK, HL, HM, oC, oD, HN, HO int32
	var oE, HP, HQ, HR, fB, HS, HT, HU, HV, ai, fC, oF, oG, HW, oH, oI int32
	var oJ, oK, oL, oM, HX, HY, oN, fD, oO, HZ, oP, oQ, oR, oS, H0, fE int32
	var cQ, oT, H1, H2, oU, H3, fF, oV, H4, cR, b1, H5, cS, oW, H6, cT int32
	var H7, fG, cU, H8, oX, H9, oY, oZ, fH, Ia, Ib, Ic, a4, Id, Ie, If int32
	var o0, o1, Ig, o2, Ih, Ii, Ij, b2, z, Ik, Il, Im, o3, o4, o5, fI int32
	var o6, In, o7, o8, o9, Io, b3, pa, pb, Ip, pc, pd, pe, Iq, cV, fJ int32
	var pf, pg, fK, ph, Ir, aj, fL, pi, Is, It, pj, bt, pk, Iu, pl, Iv int32
	var pm, pn, po, Iw, cW, pp, Ix, pq, Iy, cX, Iz, IA, IB, pr, fM, ps int32
	var cY, IC, pt, ID, cZ, IE, pu, IF, pv, IG, IH, fN, fO, II, IJ, pw int32
	var IK, px, IL, fP, py, IM, IN, pz, bu, pA, IO, pB, IP, pC, pD, pE int32
	var IQ, IR, pF, IS, c0, IT, pG, IU, pH, IV, pI, pJ, IW, IX, pK, ak int32
	var IY, IZ, pL, bv, pM, I0, pN, I1, pO, pP, pQ, I2, I3, I4, fQ, fR int32
	var I5, I6, fS, I7, I8, I9, Ja, Jb, Jc, Jd, Je, Jf, pR, pS, pT, Jg int32
	var u, Jh, Ji, fT, Jj, Jk, pU, c1, Jl, Jm, Jn, Jo, pV, fU, Jp, Jq int32
	var Jr, pW, bw, c2, Js, Jt, Ju, pX, pY, pZ, Jv, p0, Jw, Jx, p1, bx int32
	var c3, Jy, Jz, JA, p2, c4, b4, JB, JC, p3, p4, p5, JD, fV, JE, c5 int32
	var JF, a5, fW, p6, JG, p7, fX, JH, JI, JJ, JK, JL, b5, JM, by, bz int32
	var p8, a6, JN, fY, JO, JP, b6, JQ, fZ, p9, qa, JR, JS, f0, JT, H int32
	var qb, qc, JU, a7, JV, bA, f1, qd, JW, JX, JY, qe, qf, f2, JZ, qg int32
	var b7, qh, qi, f3, f4, f5, f6, al, f7, qj, J0, J1, J2, c6, qk, J3 int32
	var f8, J4, c7, J5, J6, ql, f9, qm, c8, J7, qn, ga, gb, J8, J9, qo int32
	var Ka, gc, qp, Kb, Kc, Kd, qq, Ke, c9, Kf, qr, Kg, qs, Kh, da, Ki int32
	var qt, Kj, qu, gd, qv, Kk, v, Kl, Km, ge, Kn, Ko, qw, qx, qy, Kp int32
	var qz, qA, Kq, bB, qB, Kr, qC, Ks, qD, qE, qF, Kt, Ku, Kv, gf, Kw int32
	var Kx, qG, b8, p, s, qH, gg, q, db, dc, dd, qI, Ky, Kz, gh, KA int32
	var KB, gi, qJ, qK, KC, de, gj, qL, KD, gk, KE, gl, KF, gm, b9, df int32
	var KG, qM, ca, KH, qN, dg, KI, j, KJ, KK, qO, qP, KL, KM, qQ, KN int32
	var gn, KO, KP, KQ, KR, qR, KS, bC, qS, KT, qT, KU, qU, qV, qW, KV int32
	var KW, KX, KY, KZ, K0, K1, gp, qX, qY, K2, a8, gq, qZ, q0, K3, q1 int32
	var q2, gr, gs, K4, K5, K6, K7, K8, gt, K9, La, Lb, Lc, Ld, Le, Lf int32
	var Lg, Lh, Li, Lj, Lk, Ll, Lm, Ln, gu, q3, q4, Lo, a9, gv, q5, q6 int32
	var Lp, q7, q8, gw, gx, Lq, Lr, Ls, Lt, Lu, gy, Lv, A, Lw, Lx, Ly int32
	var q9, Lz, LA, LB, LC, LD, ra, rb, LE, LF, LG, LH, LI, LJ, LK, LL int32
	var LM, LN, LO, rc, rd, re, LP, bD, rf, LQ, rg, LR, rh, ri, rj, rk int32
	var gz, bE, rl, LS, LT, rm, rn, ro, LU, LV, LW, rp, LX, gA, LY, LZ int32
	var ba, L0, L7, Ma, rq, rr, Mb, rs, Mc, Md, rt, dh, Me, Mf, ru, bF int32
	var di, Mg, Mh, Mi, rv, rw, rx, Mj, ry, Mk, Ml, rz, bG, dj, Mm, Mn int32
	var Mo, rA, am, rB, gB, Mp, Mq, bb, Mr, Ms, Mt, rC, rD, Mu, rE, Mv int32
	var rF, rG, Mw, rH, Mx, My, rI, rJ, Mz, MA, rK, cb, MB, MC, rL, bH int32
	var dk, MD, rM, ME, MF, rN, rO, rP, MG, rQ, MH, MI, rR, bI, dl, MJ int32
	var rS, MK, ML, rT, an, rU, gC, MM, MN, bc, MO, MP, MQ, rV, rW, MR int32
	var rX, MS, rY, rZ, MT, r0, r1, MU, MV, bJ, MW, cc, gD, gE, MX, MY int32
	var MZ, M0, r2, r3, M1, M2, cd, ce, M3, M4, M5, M6, M7, M8, M9, dm int32
	var Na, Nb, r4, r5, dn, r6, r7, gF, r8, r9, sa, sb, gG, Nc, sc, sd int32
	var Nd, Ne, Nf, Ng, Nh, Ni, Nj, do, se, sf, sg, bK, sh, Nk, si, Nl int32
	var sj, sk, sl, Nm, Nn, No, Np, sm, bL, sn, Nq, so, Nr, sp, sq, sr int32
	var Ns, Nt, ss, Nu, Nv, Nw, st, su, gH, gI, sv, Nx, sw, Ny, sx, Nz int32
	var NA, NB, NC, dp, sy, sz, dq, sA, sB, sC, sD, sE, bM, sF, ND, sG int32
	var NE, sH, sI, sJ, NF, NG, NH, NI, NJ, gJ, sK, sL, sM, sN, sO, sP int32
	var sQ, sR, gK, NK, gL, sS, sT, sU, NL, gM, sV, sW, sX, sY, sZ, s0 int32
	var gN, NM, gO, s1, NN, s2, s3, s4, ao, gP, s5, NO, NP, s6, s7, NQ int32
	var NR, NS, NT, NU, NV, NW, NX, NY, NZ, N0, s8, N1, N2, gQ, s9, ta int32
	var tb, tc, dr, ds, td, te, tf, tg, gR, th, ti, tj, tk, N3, N4, N5 int32
	var bd, ap, gS, tl, N6, N7, tm, tn, N8, N9, Oa, Ob, Oc, Od, Oe, Of int32
	var Og, Oh, Oi, to, Oj, Ok, gT, tp, tq, tr, ts, gU, tt, tu, tv, gV int32
	var tw, tx, gW, dt, ty, gX, gY, Ol, gZ, tz, Om, On, Oo, Op, Oq, Or int32
	var Os, Ot, Ou, Ov, Ow, tA, Ox, Oy, g0, tB, tC, tD, tE, g1, tF, tG int32
	var tH, tI, tJ, Oz, g2, tK, OA, OB, OC, OD, OE, g3, OF, tL, du, dv int32
	var dw, OG, tM, tN, dx, dy, dz, OH, tO int32
	var OI, OJ, OK, OL, OM, ON, OO, OP, OQ, OR, OS, OT, OU, OV, OW, OX int64
	var OY, OZ, O0, O1, O2, O3, O4, O5, O6, O7, O8, O9, Pa, Pb, Pc, Pd int64
	var Pe, Pf, Pg, Ph, Pi, Pj, Pk, Pl, Pm, Pn, Po, Pp, Pq, Pr, Ps, Pt int64
	var Pu, Pv, Pw, tP, Px, Py, Pz, PA, PB, PC, tQ, PD, tR, PE, PF, PG int64
	var PH, tS, PI, PJ, PK, tT, PL, PM, PN, PO, tU, PP, PQ, PR, tV, PS int64
	var tW, PT, PU, PV, PW, PX, PY, PZ, P0, P1, P2, P3, tX, P4, P5, P6 int64
	var P7, tY, P8, P9, Qa, Qb, Qc, Qd, Qe, Qf, Qg, Qh, Qi, Qj, Qk, Ql int64
	var Qm, tZ, Qn, Qo, Qp, Qq, Qr, Qs, Qt, Qu, Qv, Qw, Qx, Qy, Qz, t0 int64
	var QA, QB, QC, QD, QE, QF, QG, QH, QI, QJ, QK, QL, QM, QN, QO, t1 int64
	var QP, QQ, QR, QS, QT, QU, QV, t2, QW, QX, QY, QZ, Q0, Q1, Q2, Q3 int64
	var Q4, Q5, Q6, Q7, t3, Q8, Q9, Ra, Rb, Rc, Rd, Re, Rf, Rg, Rh, Ri int64
	var Rj, Rk, Rl, Rm, Rn, Ro, Rp, Rq, Rr, Rs, Rt, Ru, Rv, Rw, Rx, Ry int64
	var Rz, RA, RB, RC, RD, RE, RF, RG, RH, RI, RJ, RK, RL, RM, RN, RO int64
	var RP, RQ, RR, RS, RT, RU, RV, RW, RX, RY, RZ, R0, R1, R2, R3, t4 int64
	var t5, t6, R4, R5, R6, R7, R8, R9, Sa, Sb, Sc, Sd, Se, Sf, Sg, t7 int64
	var Sh, Si, Sj, Sk, t8, Sl, Sm, Sn, So, Sp, t9, Sq, Sr, Ss, St, Su int64
	var Sv, Sw, Sx, g4, Sy, Sz, SA, ua, SB, SC, SD, SE, SF, SG, SH, SI int64
	var g5, SJ, SK, SL, SM, SN, SO, SP, SQ, SR, SS, ST, SU, SV, SW, SX int64
	var SY, SZ, S0, S1, S2, S3, S4, S5, S6, S7, S8, g6, ub, g7, dA, uc int64
	var g8, dB, S9, Ta, Tb, Tc, Td, Te, Tf, Tg, Th, Ti, Tj, Tk, Tl, ud int64
	var Tm, Tn, To, Tp, Tq, Tr, Ts, Tt, Tu, Tv, Tw, Tx, Ty, Tz, TA, TB int64
	var TC, TD, TE, TF, TG, TH, TI, ue, TJ, TK, TL, TM, TN, TO, TP, TQ int64
	var TR, TS, TT, TU, TV, TW, TX, TY, TZ, B, f, T1, uf, T2, T3, T4 int64
	var T5, T6, T7, T8, T9, Ua, Ub, Uc, Ud, Ue, Uf, Ug, Uh, Ui, Uj, Uk int64
	var Ul, Um, Un, Uo, Up, Uq, Ur, Us, Ut, Uu, Uv, Uw, Ux, Uy, Uz, UA int64
	var UB, UC, UD, UE, UF, UG, UH, UI, UJ, UK, UL, UM, UN, UO, UP, UQ int64
	var UR, US, UT, UU, UV, UW, UX, UY, UZ, U0, U1, U2, U3, U4, U5, U6 int64
	var U7, U8, U9, Va, Vb, Vc, Vd, Ve, Vf, Vg, Vh, Vi, Vj, Vk, Vl, Vm int64
	var Vn, Vo, Vp, Vq, Vr, Vs, Vt, Vu, Vv, Vw, Vx, Vy, Vz int64
	var cf float64
	_, _, _, _, _ = IE, IT, Kf, Ki, M2
	ug = m.G0
	b = ug - 480
	m.G0 = b
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	c = l1
cH:
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch uh {
	default:
	case 1:
		goto cI
	case 2:
		goto cJ
	case 3:
		goto cK
	case 4:
		goto cL
	case 5:
		goto cM
	case 6:
		goto cN
	case 7:
		goto cO
	case 8:
		goto cP
	case 9:
		goto cQ
	case 10:
		goto cR
	case 11:
		goto cS
	case 12:
		goto cT
	case 13:
		goto cU
	case 14:
		goto cV
	case 15:
		goto cW
	case 16:
		goto cX
	case 17:
		goto cY
	case 18:
		goto cZ
	case 19:
		goto c0
	case 20:
		goto c1
	case 21:
		goto c2
	case 22:
		goto c3
	case 23:
		goto c4
	case 24:
		goto c5
	case 25:
		goto c6
	case 26:
		goto c7
	case 27:
		goto c8
	case 28:
		goto c9
	case 29:
		goto da
	case 30:
		goto db
	case 31:
		goto dc
	case 32:
		goto dd
	case 33:
		goto de
	case 34:
		goto df
	case 35:
		goto dg
	case 36:
		goto dh
	case 37:
		goto di
	case 38:
		goto dj
	case 39:
		goto dk
	case 40:
		goto dl
	case 41:
		goto dm
	case 42:
		goto dn
	case 43:
		goto do
	case 44:
		goto dp
	case 45:
		goto dq
	case 46:
		goto dr
	case 47:
		goto ds
	case 48:
		goto dt
	}
	Fn529(m, b+432, c+4, l2, l4)
	a = m.M
	ui = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if ui != 1 {
		goto du
	}
	OI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = OI
	OJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = OJ
	OK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = OK
	OL = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = OL
	uj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	uk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn530(m, b+248, b+64, uj, uk, l4)
	a = m.M
	ul = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ul == 0 {
		goto dv
	}
	OM = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = OM
	ON = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ON
	OO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = OO
	OP = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = OP
	Fn623(m, b+232, b+392)
	a = m.M
	um = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = um
	OQ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = OQ
a:
	m.G0 = b + 480
	return
l:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = un
	Vz = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = dx
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = dy
	OH = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = OH + 44
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Vz
	tO = b + 392
	Fn724(m, l0, dz+8, tO, l3, l4)
	a = m.M
	Fn367(m, b+248)
	a = m.M
	Fn402(m, tO)
	a = m.M
	goto a
x:
	if bN != 0 {
		goto dw
	}
	dx = 0
	dy = be
	dz = cg
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = uv
	Vy = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = du
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = dv
	OG = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = OG + 44
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Vy
	tM = b + 392
	Fn724(m, l0, dw+8, tM, l3, l4)
	a = m.M
	Fn367(m, b+248)
	a = m.M
	Fn402(m, tM)
	a = m.M
	goto a
y:
	if bO != 0 {
		goto dx
	}
	du = 0
	dv = bf
	dw = dC
	goto m
z:
	OF = *(*int32)(unsafe.Add(a, uint32(g3)))
	c = OF + 8
	goto cH
g:
	OD = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if OD == -1 {
		goto dy
	}
	OE = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = OE
	Vx = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Vx
	goto a
n:
	OA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn622(m, b+248, OA+8, l2, l3, l4)
	a = m.M
	OB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if OB == -1 {
		goto dz
	}
	OC = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = OC
	Vw = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Vw
	goto g
ad:
	Fn335(m, b+248)
	a = m.M
	goto a
ae:
	Fn633(m, b+248)
	a = m.M
	goto a
af:
	Fn637(m, b+248)
	a = m.M
	goto a
A:
	if ci == 0 {
		goto ag
	}
	tv = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < tv {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = tv + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = xE
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 1
	gV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gV {
		tx = gV
		goto dA
	}
	tw = gV + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = tw
	tx = tw
dA:
	gW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gW == 0 {
		g2 = tx
		goto ah
	}
	dt = b + 256
	ty = 0
	gX = ty
	gY = ty
dB:
	Ol = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(Ol+gX)))
	tz = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < tz {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = tz + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gZ
	Fn520(m, b+248, b+392, gY)
	a = m.M
	Om = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Om == 0 {
		goto dD
	}
	Vo = *(*int64)(unsafe.Add(a, uint32(dt)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Vo
	Vp = *(*int64)(unsafe.Add(a, uint32(dt)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Vp
	Vq = *(*int64)(unsafe.Add(a, uint32(dt)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Vq
	Vr = *(*int64)(unsafe.Add(a, uint32(dt)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Vr
	Fn623(m, b+64, b+432)
	a = m.M
	Vs = *(*int64)(unsafe.Add(a, uint32(b)+64))
	On = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = On
	*(*int64)(unsafe.Add(a, uint32(l0))) = Vs
dE:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	tB = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < tB {
		goto ai
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = tC
	if tC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
ai:
	tD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < tD {
		goto aj
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = tE
	if tE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	Fn411(m, b+392)
	a = m.M
	goto a
B:
	if ck == 0 {
		goto ak
	}
	tj = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < tj {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = tj + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iH
	tk = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tk
	N3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn410(m, b+248, N3)
	a = m.M
	N4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if N4 != tk {
		goto dF
	}
	U2 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = U2
	U3 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = U3
	U4 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = U4
	U5 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = U5
	Fn623(m, b+392, b+432)
	a = m.M
	U6 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	N5 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N5
	*(*int64)(unsafe.Add(a, uint32(l0))) = U6
	Fn411(m, b+64)
	a = m.M
	goto a
C:
	if cm == 0 {
		goto al
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < s2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = s2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c + 8
	s3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s3
	s4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < s4 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = s4 + 1
dG:
	ao = b + 256
	gP = 0
dH:
	Fn297(m, b+248, w)
	a = m.M
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if s5 == 2 {
		goto dI
	}
	NO = *(*int32)(unsafe.Add(a, uint32(b)+252))
	UK = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = UK
	UL = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = UL
	UM = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = UM
	UN = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = UN
	if s5&1 == 0 {
		goto dJ
	}
	UO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = UO
	UP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = UP
	UQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = UQ
	UR = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = UR
	Fn623(m, b+432, b+248)
	a = m.M
	US = *(*int64)(unsafe.Add(a, uint32(b)+432))
	NP = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = NP
	*(*int64)(unsafe.Add(a, uint32(l0))) = US
D:
	tb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < tb {
		goto am
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = tc
	if tc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	Fn411(m, b+64)
	a = m.M
	goto a
dK:
	UF = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = UF
	UG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = UG
	UH = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = UH
	UI = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = UI
	Fn623(m, b+392, b+432)
	a = m.M
	UJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	NN = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = NN
	*(*int64)(unsafe.Add(a, uint32(l0))) = UJ
	goto a
o:
	sY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < sY {
		goto an
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = sZ
	if sZ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
an:
	s0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= s0 {
		goto a
	}
	gN = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gN
	if gN != 0 {
		gO = gN
		goto dL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	NM = *(*int32)(unsafe.Add(a, uint32(d)))
	gO = NM
dL:
	if 1073741823 < gO {
		goto a
	}
	s1 = gO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s1
	if s1 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
ao:
	if 1073741823 < gM {
		goto ap
	}
	sV = gM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = sV
	if sV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	UE = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = UE
	Fn733(m, l0, b+248)
	a = m.M
	sW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < sW {
		goto a
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = sX
	if sX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
dM:
	NL = *(*int32)(unsafe.Add(a, uint32(d)))
	gM = NL
	goto ao
p:
	sP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < sP {
		goto aq
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = sQ
	if sQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	sR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= sR {
		goto E
	}
	gK = sR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gK
	if gK != 0 {
		gL = gK
		goto dN
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	NK = *(*int32)(unsafe.Add(a, uint32(e)))
	gL = NK
dN:
	if 1073741823 < gL {
		goto E
	}
	sS = gL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = sS
	if sS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	sT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < sT {
		goto a
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = sU
	if sU != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
ar:
	if 1073741823 < gJ {
		goto as
	}
	sK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = sK
	if sK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	UD = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = UD
	Fn733(m, l0, b+248)
	a = m.M
	sL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < sL {
		goto at
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = sM
	if sM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	sN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < sN {
		goto a
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = sO
	if sO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
dO:
	NJ = *(*int32)(unsafe.Add(a, uint32(e)))
	gJ = NJ
	goto ar
b:
	NH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if NH == -1 {
		goto dP
	}
	NI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = NI
	UC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = UC
	goto a
F:
	sE = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bM = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	sF = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < sF {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = sF + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bM
	ND = Fn318(m, sE, l2, b+392)
	a = m.M
	sG = ND & 255
	if sG != 39 {
		sH = sG
		goto dR
	}
	NE = Fn319(m, sE, l2)
	a = m.M
	sH = NE & 255
dR:
	sI = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < sI {
		goto au
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = sJ
	if sJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
au:
	Fn726(m, b+248, sH, l2, l3, l4)
	a = m.M
	NF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if NF == -1 {
		goto dS
	}
	NG = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = NG
	UB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = UB
	goto b
G:
	gI = *(*int32)(unsafe.Add(a, uint32(cx)))
	sv = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < sv {
		sw = gI
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(gI))) = sv + 1
	Nx = *(*int32)(unsafe.Add(a, uint32(cx)))
	sw = Nx
dT:
	Ny = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = sw
	sx = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < sx {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = sx + 1
dU:
	Nz = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = cy
	NA = *(*int32)(unsafe.Add(a, uint32(gH)))
	Fn622(m, b+248, NA+8, b+232, l3, l4)
	a = m.M
	NB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if NB == -1 {
		goto dV
	}
	NC = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = NC
	UA = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = UA
dW:
	dp = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = Nz
	if dp == 0 {
		goto H
	}
	sy = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < sy {
		goto H
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = sz
	if sz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
H:
	dq = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = Ny
	if dq == 0 {
		goto I
	}
	sA = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < sA {
		goto I
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = sB
	if sB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
I:
	sC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < sC {
		goto b
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = sD
	if sD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	goto b
av:
	gH = c + 20
	goto G
J:
	if D7 == 0 {
		goto b
	}
	if e4 == 0 {
		goto dX
	}
	ss = *(*int32)(unsafe.Add(a, uint32(bm)))
	if ss == 0 {
		goto dY
	}
	m.T0[ss].(func(*base.Module, int32))(m, e4)
	a = m.M
dY:
	Nu = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if Nu == 0 {
		goto b
	}
	m.Env.Free(m, e4)
	a = m.M
	goto b
K:
	sm = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bL = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	sn = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < sn {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = sn + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bL
	Nq = Fn318(m, sm, l2, b+248)
	a = m.M
	so = Nq & 255
	if so != 39 {
		sp = so
		goto d0
	}
	Nr = Fn319(m, sm, l2)
	a = m.M
	sp = Nr & 255
d0:
	sq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < sq {
		goto aw
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = sr
	if sr != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aw:
	Fn726(m, b+248, sp, l2, l3, l4)
	a = m.M
	Ns = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Ns == -1 {
		goto d1
	}
	Nt = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Nt
	Uz = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Uz
	goto J
d:
	No = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if No == -1 {
		goto d2
	}
	Np = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Np
	Uy = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Uy
	goto a
L:
	sg = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bK = *(*int32)(unsafe.Add(a, uint32(N)+4))
	sh = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < sh {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = sh + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bK
	Nk = Fn318(m, sg, l2, b+392)
	a = m.M
	si = Nk & 255
	if si != 39 {
		sj = si
		goto d4
	}
	Nl = Fn319(m, sg, l2)
	a = m.M
	sj = Nl & 255
d4:
	sk = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < sk {
		goto ax
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = sl
	if sl != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ax:
	Fn726(m, b+248, sj, l2, l3, l4)
	a = m.M
	Nm = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Nm == -1 {
		goto d5
	}
	Nn = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Nn
	Ux = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Ux
	goto d
e:
	do = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = mx
	if do == 0 {
		goto d
	}
	se = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < se {
		goto d
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = sf
	if sf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	goto d
ay:
	Nc = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Nc == 0 {
		goto az
	}
	sc = *(*int32)(unsafe.Add(a, uint32(k)+92))
	if uint32(sc) <= uint32(gG) {
		goto az
	}
	sd = b + 248
	Nd = *(*int32)(unsafe.Add(a, uint32(l2)))
	Ne = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Fn581(m, sd, sc, gG, Nd, Ne)
	a = m.M
	Fn626(m, b+48, sd)
	a = m.M
	goto e
aA:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	r8 = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < r8 {
		goto aB
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = r9
	if r9 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
aB:
	sa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < sa {
		goto e
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = sb
	if sb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto e
q:
	Fn686(m, b+200)
	a = m.M
	goto aA
d6:
	Uq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Uq
	Ur = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Ur
	Us = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Us
	Ut = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Ut
	Fn626(m, b+48, b+392)
	a = m.M
	goto e
d7:
	M7 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	M8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Fn580(m, b+248, M7, M8, N)
	a = m.M
	M9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if M9 != 0 {
		goto d8
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dm
	Fn622(m, b+248, k+8, b+64, l3, l4)
	a = m.M
	Na = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Na == -1 {
		goto d9
	}
	Nb = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Nb
	Ul = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Ul
ea:
	r4 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < r4 {
		goto e
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = r5
	if r5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	goto e
da:
	rK = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(l2)))
	MB = int32(*(*uint8)(unsafe.Add(a, uint32(rK)+uint32(_consts[80]))))
	if MB != 3 {
		goto eb
	}
	rN = rK + 511776
ec:
	rO = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	rP = *(*int32)(unsafe.Add(a, uint32(rN)))
	if rO == rP {
		goto aC
	}
	MG = m.Env.PyType_IsSubtype(m, rO, rP)
	a = m.M
	if MG != 0 {
		goto aC
	}
	rQ = m.G1
	MH = int32(*(*uint8)(unsafe.Add(a, uint32(rQ)+uint32(_consts[80]))))
	if MH != 3 {
		goto ed
	}
	rT = rQ + 511776
ee:
	an = *(*int32)(unsafe.Add(a, uint32(rT)))
	rU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rU {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = rU + 1
ef:
	gC = b + 248
	MM = m.G1
	MN = m.G0
	bc = MN - 16
	m.G0 = bc
	MO = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	MP = m.G15
	if cb == MP {
		goto eg
	}
	MQ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if MQ&255 != 0 {
		goto eh
	}
	if MO != 0 {
		goto ei
	}
	rV = 0
ej:
	Fn594(m, l4+144, rV, MM+42339, 3, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gC))) = -1
aD:
	m.G0 = bc + 16
	MS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if MS != -1 {
		goto ek
	}
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	rY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rY {
		goto a
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = rZ
	if rZ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto a
db:
	rt = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(l2)))
	Me = int32(*(*uint8)(unsafe.Add(a, uint32(rt)+uint32(_consts[81]))))
	if Me != 3 {
		goto el
	}
	rv = rt + 513256
em:
	rw = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	rx = *(*int32)(unsafe.Add(a, uint32(rv)))
	if rw == rx {
		goto aE
	}
	Mj = m.Env.PyType_IsSubtype(m, rw, rx)
	a = m.M
	if Mj != 0 {
		goto aE
	}
	ry = m.G1
	Mk = int32(*(*uint8)(unsafe.Add(a, uint32(ry)+uint32(_consts[81]))))
	if Mk != 3 {
		goto en
	}
	rA = ry + 513256
eo:
	am = *(*int32)(unsafe.Add(a, uint32(rA)))
	rB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < rB {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = rB + 1
ep:
	gB = b + 248
	Mp = m.G1
	Mq = m.G0
	bb = Mq - 16
	m.G0 = bb
	Mr = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Ms = m.G15
	if dh == Ms {
		goto eq
	}
	Mt = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Mt&255 != 0 {
		goto er
	}
	if Mr != 0 {
		goto es
	}
	rC = 0
et:
	Fn594(m, l4+144, rC, Mp+43233, 14, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gB))) = -1
aF:
	m.G0 = bb + 16
	Mv = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Mv != -1 {
		goto eu
	}
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	rF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < rF {
		goto a
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = rG
	if rG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto a
dc:
	rk = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	gz = *(*int32)(unsafe.Add(a, uint32(l2)))
	bE = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	rl = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < rl {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = rl + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bE
	LS = Fn535(m, rk, l2, b+248, 33)
	a = m.M
	if LS&255 != 2 {
		rm = 0
		goto ew
	}
	LT = Fn319(m, rk, l2)
	a = m.M
	rm = base.B2i32(LT&255 != 33)
ew:
	rn = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < rn {
		goto aG
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ro
	if ro != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aG:
	if rm != 0 {
		goto ex
	}
	Fn392(m, b+248, l2)
	a = m.M
	LU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if LU == 0 {
		goto ey
	}
	Ud = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Ud
	Ue = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Ue
	Uf = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Uf
	Ug = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Ug
	Fn623(m, b+392, b+432)
	a = m.M
	Uh = *(*int64)(unsafe.Add(a, uint32(b)+392))
	LV = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = LV
	*(*int64)(unsafe.Add(a, uint32(l0))) = Uh
	goto a
dd:
	re = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	LP = *(*int32)(unsafe.Add(a, uint32(l2)))
	bD = *(*int32)(unsafe.Add(a, uint32(LP)+4))
	rf = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < rf {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = rf + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bD
	LQ = Fn318(m, re, l2, b+248)
	a = m.M
	rg = LQ & 255
	if rg != 39 {
		rh = rg
		goto eA
	}
	LR = Fn319(m, re, l2)
	a = m.M
	rh = LR & 255
eA:
	ri = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ri {
		goto aH
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = rj
	if rj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aH:
	Fn726(m, l0, rh, l2, l3, l4)
	a = m.M
	goto a
de:
	La = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	switch La {
	case 0, 2:
		goto eB
	default:
	}
	Lb = *(*int32)(unsafe.Add(a, uint32(l2)))
	Lc = m.G15
	if Lb == Lc {
		goto eC
	}
eB:
	Ld = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Le = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Lf = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn567(m, b+64, Ld, Le, Lf)
	a = m.M
	Lg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Lg == -1 {
		goto eD
	}
	Lh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = Lh
	T5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T5
	Li = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(Li+33)<<32 | base.I64_extend_i32_u(b+432)
	Lj = m.G1
	Fn214(m, b+248, Lj+3861, b+392)
	a = m.M
	Lk = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if Lk == 0 {
		goto eE
	}
	Ll = *(*int32)(unsafe.Add(a, uint32(b)+436))
	m.Env.Free(m, Ll)
	a = m.M
eE:
	Lm = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Lm
	T6 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T6
	goto a
df:
	KV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch KV {
	case 0, 2:
		goto eF
	default:
	}
	KW = *(*int32)(unsafe.Add(a, uint32(l2)))
	KX = m.G15
	if KW == KX {
		goto eG
	}
eF:
	KY = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn746(m, b+248, KY, l3)
	a = m.M
	KZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if KZ == -1 {
		goto eH
	}
	K0 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K0
	T4 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T4
	goto a
dg:
	if g9&1 != 0 {
		goto eI
	}
	g3 = c + 12
	goto z
dh:
	Kt = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+196)))
	if Kt != 0 {
		goto eJ
	}
	Ku = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn724(m, l0, Ku+8, l2, l3, l4)
	a = m.M
	goto a
di:
	if g9&1 != 0 {
		goto eK
	}
	g3 = c + 16
	goto z
dj:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	qh = 1
	if uint32(qh) < uint32(b7) {
		goto eL
	}
	qi = qh
eM:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(qi)
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f5 = f4 << 2
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f4 == f3 {
		goto aI
	}
	al = b + 152
	f7 = f6
	qj = f5
eN:
	J0 = *(*int32)(unsafe.Add(a, uint32(f7)))
	Fn522(m, b+144, J0+8, l2, l4)
	a = m.M
	J1 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if J1 != 0 {
		goto eO
	}
	J2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	qw = J2
	qx = b7
eP:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(qx)
	qy = b + 248
	Fn560(m, qy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = qw
	TU = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	Kp = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Kp + 44
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = TU
	qz = b + 432
	Fn721(m, l0, qz, l3, l4)
	a = m.M
	Fn367(m, qy)
	a = m.M
	Fn402(m, qz)
	a = m.M
	goto a
dk:
	Ij = *(*int32)(unsafe.Add(a, uint32(c+16)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = Fn554(m, Ij, b2)
	a = m.M
	if z == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = z
	Ik = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Il = *(*int32)(unsafe.Add(a, uint32(c+24)))
	Fn555(m, b+248, Ik, Il, b+432)
	a = m.M
	Im = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Im == 0 {
		goto eQ
	}
	Ta = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Ta
	Tb = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Tb
	Tc = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Tc
	Td = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Td
	o3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < o3 {
		goto s
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = o4
	if o4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	Tu = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Tu
	Tv = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Tv
	Tw = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Tw
	Tx = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Tx
	pS = b + 432
	pT = 0
	Jg = m.G0
	u = Jg - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = pT
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967296
	Jh = m.G1
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = Jh + 518148
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = u
	Ji = Fn438(m, b+248, u+12)
	a = m.M
	if Ji == pT {
		goto eR
	}
	fT = m.G1
	Fn223(m, fT+461977, 55, u+31, fT+495508, fT+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	fB = *(*int32)(unsafe.Add(a, uint32(l2)))
	HS = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Fn553(m, b+248, c+4, fB, HS)
	a = m.M
	S3 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if S3 != 1 {
		goto eS
	}
	S4 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S4
	S5 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = S5
	S6 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S6
	S7 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = S7
	Fn623(m, b+392, b+432)
	a = m.M
	HT = *(*int32)(unsafe.Add(a, uint32(b)+392))
	S8 = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = S8
	*(*int32)(unsafe.Add(a, uint32(l0))) = HT
	goto a
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 13
	fA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fA + 55250
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fA + 55263
	HI = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b + 392
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 479
	if HI != 2 {
		goto eT
	}
	HJ = m.G1
	oC = HJ + 604600
eU:
	oD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if oD == 0 {
		goto eV
	}
	HN = *(*int32)(unsafe.Add(a, uint32(l2)))
	HO = *(*int32)(unsafe.Add(a, uint32(oC)))
	if HN != HO {
		goto eW
	}
eV:
	oE = b + 248
	HP = m.G1
	Fn655(m, oE, HP+42720, 37)
	a = m.M
	Fn656(m, b+432, oE)
	a = m.M
	HQ = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = HQ
	SX = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = SX
	goto a
dn:
	a3 = m.Env.Malloc(m, int32(38))
	a = m.M
	if a3 == 0 {
		goto eX
	}
	bs = m.G1
	SR = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(a3)+30)) = SR
	SS = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(a3)+24)) = SS
	ST = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(a3)+16)) = ST
	SU = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = SU
	SV = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(a3))) = SV
	oB = 38
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = oB
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = oB
	HE = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(HE+33)<<32 | base.I64_extend_i32_u(b+248)
	Fn214(m, b+432, bs+3861, b+392)
	a = m.M
	HF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if HF == 0 {
		goto eY
	}
	HG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	m.Env.Free(m, HG)
	a = m.M
eY:
	HH = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = HH
	SW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = SW
	goto a
do:
	Hp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(l2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < b0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0 + 1
	if b0 == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
M:
	if bZ == Hp {
		goto eZ
	}
	fz = b + 248
	Hq = m.G1
	Hr = m.G0
	a2 = Hr - 16
	m.G0 = a2
	Hs = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Ht = m.G15
	if cN == Ht {
		goto e0
	}
	Hu = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Hu&255 != 0 {
		goto e1
	}
	if Hs != 0 {
		goto e2
	}
	ou = 0
e3:
	Fn594(m, l4+144, ou, Hq+43846, 4, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fz))) = -1
aJ:
	m.G0 = a2 + 16
	Hw = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Hw == -1 {
		goto e4
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Hx
	SK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = SK
	goto a
dp:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P == -1 {
		goto N
	}
	Hb = *(*int32)(unsafe.Add(a, uint32(P)))
	bq = Hb
e5:
	if bq == 0 {
		goto N
	}
	if bq <= -1 {
		goto e6
	}
	cM = *(*int32)(unsafe.Add(a, uint32(P)))
	if cM == bq {
		goto e7
	}
	oj = cM
e8:
	*(*int32)(unsafe.Add(a, uint32(P))) = oj
	if cM != bq {
		bq = cM
		goto e5
	}
	Hc = int32(*(*uint8)(unsafe.Add(a, uint32(P)+12)))
	if Hc != 3 {
		goto N
	}
	ok = *(*int32)(unsafe.Add(a, uint32(l2)))
	ol = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ol == -1 {
		goto e9
	}
	om = 8
fa:
	on = ol + om
	Hd = Fn344(m, l4, ok, on)
	a = m.M
	if Hd == 0 {
		goto fb
	}
	He = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	oo = He + 1
	op = 255
	if uint32(oo) < uint32(op) {
		goto fc
	}
	fv = op
fd:
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(fv)
	if uint32(fv) < 50 {
		goto fe
	}
	fw = m.Env.Malloc(m, int32(8))
	a = m.M
	if fw == 0 {
		goto ff
	}
	Hf = m.G1
	*(*int32)(unsafe.Add(a, uint32(fw))) = Hf + 54767
	fy = fw
	oq = 36
fg:
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = oq
	or = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+276)) = uint8(or)
	Hh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Hh + 493680
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = or
	Fn623(m, b+432, b+248)
	a = m.M
	SJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	Hi = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Hi
	*(*int64)(unsafe.Add(a, uint32(l0))) = SJ
fh:
	ot = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ot + -1
	if ot != 1 {
		goto a
	}
	Fn551(m, P)
	a = m.M
	goto a
dq:
	cL = *(*int32)(unsafe.Add(a, uint32(l2)))
	GJ = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	GK = int32(*(*uint8)(unsafe.Add(a, uint32(GJ)+87)))
	if GK&4 != 0 {
		goto fi
	}
	GL = m.G16
	n9 = *(*int32)(unsafe.Add(a, uint32(GL)))
	if 1073741823 < n9 {
		goto fj
	}
	GM = m.G16
	*(*int32)(unsafe.Add(a, uint32(GM))) = n9 + 1
fj:
	ft = b + 248
	GN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	GO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	GP = m.G0
	a1 = GP - 16
	m.G0 = a1
	GQ = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	GR = m.G15
	if cL == GR {
		goto fk
	}
	GS = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if GS&255 != 0 {
		goto fl
	}
	if GQ != 0 {
		goto fm
	}
	oa = 0
fn:
	Fn594(m, l4+144, oa, GN, GO, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ft))) = -1
aK:
	m.G0 = a1 + 16
	GU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if GU != -1 {
		goto fo
	}
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	GV = m.G16
	od = *(*int32)(unsafe.Add(a, uint32(GV)))
	if 1073741823 < od {
		goto a
	}
	GW = m.G16
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(GW))) = oe
	if oe != 0 {
		goto a
	}
	GX = m.G16
	m.Env.X_Py_Dealloc(m, GX)
	a = m.M
	goto a
dr:
	cK = *(*int32)(unsafe.Add(a, uint32(l2)))
	nZ = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	Gn = m.G24
	if nZ == Gn {
		goto aL
	}
	Go = m.G24
	Gp = m.Env.PyType_IsSubtype(m, nZ, Go)
	a = m.M
	if Gp != 0 {
		goto aL
	}
	Gq = m.G24
	n0 = *(*int32)(unsafe.Add(a, uint32(Gq)))
	if 1073741823 < n0 {
		goto fp
	}
	Gr = m.G24
	*(*int32)(unsafe.Add(a, uint32(Gr))) = n0 + 1
fp:
	fr = b + 248
	Gs = m.G1
	Gt = m.G0
	a0 = Gt - 16
	m.G0 = a0
	Gu = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Gv = m.G15
	if cK == Gv {
		goto fq
	}
	Gw = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Gw&255 != 0 {
		goto fr
	}
	if Gu != 0 {
		goto fs
	}
	n1 = 0
ft:
	Fn594(m, l4+144, n1, Gs+53006, 7, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fr))) = -1
aM:
	m.G0 = a0 + 16
	Gy = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Gy != -1 {
		goto fu
	}
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	Gz = m.G24
	n4 = *(*int32)(unsafe.Add(a, uint32(Gz)))
	if 1073741823 < n4 {
		goto a
	}
	GA = m.G24
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(GA))) = n5
	if n5 != 0 {
		goto a
	}
	GB = m.G24
	m.Env.X_Py_Dealloc(m, GB)
	a = m.M
	goto a
ds:
	fq = *(*int32)(unsafe.Add(a, uint32(l2)))
	nW = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < nW {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = nW + 1
fv:
	Gk = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = fq
	Fn722(m, b+248, c+8, l2, l4, l3)
	a = m.M
	Gl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Gl == -1 {
		goto fw
	}
	Gm = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Gm
	Sy = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Sy
fx:
	cJ = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = Gk
	if cJ == 0 {
		goto a
	}
	nX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < nX {
		goto a
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = nY
	if nY != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	goto a
dt:
	F4 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	fn = *(*int32)(unsafe.Add(a, uint32(l2)))
	F5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Fn549(m, b+248, F4, fn, F5)
	a = m.M
	F6 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if F6 != 1 {
		goto fy
	}
	Sl = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Sl
	Sm = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Sm
	Sn = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Sn
	So = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = So
	Fn623(m, b+392, b+432)
	a = m.M
	Sp = *(*int64)(unsafe.Add(a, uint32(b)+392))
	F7 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F7
	*(*int64)(unsafe.Add(a, uint32(l0))) = Sp
	goto a
fz:
	nL = m.G1
	F1 = m.G0
	bp = F1 - 16
	m.G0 = bp
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(bp))) = nL + 51197
	F2 = m.G2
	nM = 8
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = base.I64_extend_i32_u(F2+nM)<<32 | base.I64_extend_i32_u(bp)
	F3 = m.G1
	Fn217(m, F3+3861, bp+nM, nL+495700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fA:
	FY = *(*int32)(unsafe.Add(a, uint32(l3)))
	fl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(FY-fl) {
		fm = fl
		goto fB
	}
	nK = 1
	Fn255(m, l3, fl, 4, nK, nK)
	a = m.M
	FZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fm = FZ
fB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fm + 4
	F0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(F0+fm))) = 1819047278
	goto a
fC:
	FW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	FX = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	Fn741(m, l0, FW, bQ+16, FX, l3)
	a = m.M
	goto a
fD:
	FV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Fn740(m, l0, FV, l2, l3)
	a = m.M
	goto a
fE:
	FU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Fn739(m, l0, FU, b+8|4, l3)
	a = m.M
	goto a
fF:
	FT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Fn738(m, l0, FT, l2, l3)
	a = m.M
	goto a
fG:
	*(*int32)(unsafe.Add(a, uint32(cj))) = iE + 1
	goto A
fH:
	*(*int32)(unsafe.Add(a, uint32(cl))) = iN + 1
	goto B
fI:
	Sh = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Sh
	Si = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Si
	Sj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Sj
	Sk = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Sk
	fk = m.G1
	FR = m.G0
	G = FR - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(G))) = fk + 475994
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = fk + 492800
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b + 432
	nI = m.G2
	t8 = 32
	nJ = 8
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = base.I64_extend_i32_u(nI+28)<<(uint(t8)%64) | base.I64_extend_i32_u(G+nJ)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = base.I64_extend_i32_u(nI+nJ)<<(uint(t8)%64) | base.I64_extend_i32_u(G)
	FS = m.G1
	Fn217(m, FS+3518, G+16, fk+494848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	*(*int32)(unsafe.Add(a, uint32(cn))) = jG + 1
	goto C
fK:
	nH = m.G1
	FP = m.G0
	ag = FP - 32
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = nH + 50868
	FQ = 1
	*(*uint16)(unsafe.Add(a, uint32(ag)+28)) = uint16(FQ)
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = nH + 495604
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = ag + 12
	Fn2772(m, ag+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	nG = m.G1
	FN = m.G0
	af = FN - 32
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = nG + 50868
	FO = 1
	*(*uint16)(unsafe.Add(a, uint32(af)+28)) = uint16(FO)
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = nG + 495604
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = af + 12
	Fn2772(m, af+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	Ee = *(*int32)(unsafe.Add(a, uint32(c+28)))
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	Ef = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Fn571(m, b+432, Ee, N, Ef)
	a = m.M
	Eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+432)))
	if Eg != 1 {
		goto fM
	}
	RR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = RR
	RS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = RS
	RT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = RT
	RU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = RU
	Fn626(m, b+48, b+248)
	a = m.M
	goto d
c8:
	De = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if De != 0 {
		goto fN
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if lR == 0 {
		goto fO
	}
	Df = *(*int32)(unsafe.Add(a, uint32(c+16)))
	e0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn583(m, b+432, Df, e0, lR)
	a = m.M
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+432)))
	if Dg == 0 {
		goto fP
	}
	Ra = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Ra
	Rb = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Rb
	Rc = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Rc
	Rd = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Rd
	Fn626(m, b+64, b+248)
	a = m.M
	goto b
c7:
	Fn587(m, b+248, l2)
	a = m.M
	Cf = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Cf != 1 {
		goto fQ
	}
	QR = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = QR
	QS = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = QS
	QT = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = QT
	QU = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = QU
	Fn623(m, b+392, b+432)
	a = m.M
	QV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Cg = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Cg
	*(*int64)(unsafe.Add(a, uint32(l0))) = QV
	goto a
c6:
	Fn588(m, b+248, l2)
	a = m.M
	Bk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Bk != 1 {
		goto fR
	}
	Qp = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Qp
	Qq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Qq
	Qr = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Qr
	Qs = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Qs
	Fn623(m, b+392, b+432)
	a = m.M
	Qt = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Bl = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Bl
	*(*int64)(unsafe.Add(a, uint32(l0))) = Qt
	goto a
c5:
	cq = *(*int32)(unsafe.Add(a, uint32(l2)))
	kh = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	Al = m.G27
	if kh == Al {
		goto aN
	}
	Am = m.G27
	An = m.Env.PyType_IsSubtype(m, kh, Am)
	a = m.M
	if An != 0 {
		goto aN
	}
	Ao = m.G27
	bS = *(*int32)(unsafe.Add(a, uint32(Ao)))
	if 1073741823 < bS {
		goto O
	}
	Ap = m.G27
	*(*int32)(unsafe.Add(a, uint32(Ap))) = bS + 1
	if bS == 1073741823 {
		goto O
	}
	Aq = m.G27
	*(*int32)(unsafe.Add(a, uint32(Aq))) = bS
	if bS != 0 {
		goto O
	}
	Ar = m.G27
	m.Env.X_Py_Dealloc(m, Ar)
	a = m.M
O:
	ew = b + 248
	As = *(*int32)(unsafe.Add(a, uint32(c+8)))
	At = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Au = m.G0
	aM = Au - 16
	m.G0 = aM
	Av = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Aw = m.G15
	if cq == Aw {
		goto fS
	}
	Ax = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Ax&255 != 0 {
		goto fT
	}
	if Av != 0 {
		goto fU
	}
	ki = 0
fV:
	Fn594(m, l4+144, ki, As, At, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew))) = -1
aO:
	m.G0 = aM + 16
	Az = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Az == -1 {
		goto fW
	}
	AA = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = AA
	P7 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P7
	goto a
c4:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	zg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(zg)+87)))
	if zh&32 != 0 {
		goto fX
	}
	zi = m.G14
	jJ = *(*int32)(unsafe.Add(a, uint32(zi)))
	if 1073741823 < jJ {
		goto fY
	}
	zj = m.G14
	*(*int32)(unsafe.Add(a, uint32(zj))) = jJ + 1
fY:
	el = b + 248
	zk = *(*int32)(unsafe.Add(a, uint32(c+8)))
	zl = *(*int32)(unsafe.Add(a, uint32(c+12)))
	zm = m.G0
	aK = zm - 16
	m.G0 = aK
	zn = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	zo = m.G15
	if E == zo {
		goto fZ
	}
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if zp&255 != 0 {
		goto f0
	}
	if zn != 0 {
		goto f1
	}
	jK = 0
f2:
	Fn594(m, l4+144, jK, zk, zl, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(el))) = -1
aP:
	m.G0 = aK + 16
	zr = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if zr != -1 {
		goto f3
	}
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	zs = m.G14
	jN = *(*int32)(unsafe.Add(a, uint32(zs)))
	if 1073741823 < jN {
		goto a
	}
	zt = m.G14
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(zt))) = jO
	if jO != 0 {
		goto a
	}
	zu = m.G14
	m.Env.X_Py_Dealloc(m, zu)
	a = m.M
	goto a
c3:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	y0 = m.Env.PyIter_Check(m, w)
	a = m.M
	if 0 < y0 {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 15
	ej = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej + 202508
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ej + 43446
	y1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b + 392
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 479
	if y1 != 2 {
		goto f5
	}
	y2 = m.G1
	jv = y2 + 604884
f6:
	S = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jw {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = jw + 1
f7:
	ek = b + 248
	y6 = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(l2)))
	y7 = m.G0
	aJ = y7 - 16
	m.G0 = aJ
	y8 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	y9 = m.G15
	if jx == y9 {
		goto f8
	}
	za = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if za&255 != 0 {
		goto f9
	}
	if y8 != 0 {
		goto ga
	}
	jy = 0
gb:
	Fn594(m, l4+144, jy, y6+52888, 9, jx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek))) = -1
aQ:
	m.G0 = aJ + 16
	zc = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if zc != -1 {
		goto gc
	}
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jB {
		goto a
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jC
	if jC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto a
c2:
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	ja = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	yt = m.G23
	if ja == yt {
		goto aR
	}
	yu = m.G23
	yv = m.Env.PyType_IsSubtype(m, ja, yu)
	a = m.M
	if yv != 0 {
		goto aR
	}
	yw = m.G23
	jb = *(*int32)(unsafe.Add(a, uint32(yw)))
	if 1073741823 < jb {
		goto gd
	}
	yx = m.G23
	*(*int32)(unsafe.Add(a, uint32(yx))) = jb + 1
gd:
	ef = b + 248
	yy = *(*int32)(unsafe.Add(a, uint32(c+8)))
	yz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	yA = m.G0
	aH = yA - 16
	m.G0 = aH
	yB = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	yC = m.G15
	if bR == yC {
		goto ge
	}
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if yD&255 != 0 {
		goto gf
	}
	if yB != 0 {
		goto gg
	}
	jc = 0
gh:
	Fn594(m, l4+144, jc, yy, yz, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ef))) = -1
aS:
	m.G0 = aH + 16
	yF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if yF != -1 {
		goto gi
	}
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	yG = m.G23
	jf = *(*int32)(unsafe.Add(a, uint32(yG)))
	if 1073741823 < jf {
		goto a
	}
	yH = m.G23
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(yH))) = jg
	if jg != 0 {
		goto a
	}
	yI = m.G23
	m.Env.X_Py_Dealloc(m, yI)
	a = m.M
	goto a
c1:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	iO = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	xW = m.G22
	if iO == xW {
		goto aT
	}
	xX = m.G22
	xY = m.Env.PyType_IsSubtype(m, iO, xX)
	a = m.M
	if xY != 0 {
		goto aT
	}
	xZ = m.G22
	iP = *(*int32)(unsafe.Add(a, uint32(xZ)))
	if 1073741823 < iP {
		goto gj
	}
	x0 = m.G22
	*(*int32)(unsafe.Add(a, uint32(x0))) = iP + 1
gj:
	eb = b + 248
	x1 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	x2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	x3 = m.G0
	aF = x3 - 16
	m.G0 = aF
	x4 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	x5 = m.G15
	if aE == x5 {
		goto gk
	}
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if x6&255 != 0 {
		goto gl
	}
	if x4 != 0 {
		goto gm
	}
	iQ = 0
gn:
	Fn594(m, l4+144, iQ, x1, x2, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eb))) = -1
aU:
	m.G0 = aF + 16
	x8 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if x8 != -1 {
		goto gp
	}
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	x9 = m.G22
	iT = *(*int32)(unsafe.Add(a, uint32(x9)))
	if 1073741823 < iT {
		goto a
	}
	ya = m.G22
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(ya))) = iU
	if iU != 0 {
		goto a
	}
	yb = m.G22
	m.Env.X_Py_Dealloc(m, yb)
	a = m.M
	goto a
c0:
	Fn540(m, b+248, l2)
	a = m.M
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if xJ != 1 {
		goto gq
	}
	Py = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Py
	Pz = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Pz
	PA = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = PA
	PB = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = PB
	Fn623(m, b+392, b+432)
	a = m.M
	PC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	xK = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = xK
	*(*int64)(unsafe.Add(a, uint32(l0))) = PC
	goto a
cZ:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	xn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(xn)+87)))
	if xo&2 != 0 {
		goto gr
	}
	xp = m.G5
	ix = *(*int32)(unsafe.Add(a, uint32(xp)))
	if 1073741823 < ix {
		goto gs
	}
	xq = m.G5
	*(*int32)(unsafe.Add(a, uint32(xq))) = ix + 1
gs:
	d9 = b + 248
	xr = *(*int32)(unsafe.Add(a, uint32(c+8)))
	xs = *(*int32)(unsafe.Add(a, uint32(c+12)))
	xt = m.G0
	aC = xt - 16
	m.G0 = aC
	xu = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	xv = m.G15
	if i == xv {
		goto gt
	}
	xw = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if xw&255 != 0 {
		goto gu
	}
	if xu != 0 {
		goto gv
	}
	iy = 0
gw:
	Fn594(m, l4+144, iy, xr, xs, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d9))) = -1
aV:
	m.G0 = aC + 16
	xy = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if xy != -1 {
		goto gx
	}
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	xz = m.G5
	iB = *(*int32)(unsafe.Add(a, uint32(xz)))
	if 1073741823 < iB {
		goto a
	}
	xA = m.G5
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(xA))) = iC
	if iC != 0 {
		goto a
	}
	xB = m.G5
	m.Env.X_Py_Dealloc(m, xB)
	a = m.M
	goto a
cY:
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	xb = Fn340(m, d6)
	a = m.M
	if xb != 0 {
		goto fF
	}
	xc = m.G0
	n = xc - 80
	m.G0 = n
	Fn450(m, n+8)
	a = m.M
	xd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if xd != 1 {
		goto gy
	}
	Ps = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+72)) = Ps
	Pt = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+64)) = Pt
	Pu = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = Pu
	Pv = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = Pv
	d7 = m.G1
	Fn223(m, d7+206064, 33, n+48, d7+525636, d7+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	Fn539(m, b+248, l2)
	a = m.M
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if w0 != 1 {
		goto gz
	}
	d5 = b + 432
	w1 = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(l2)))
	w2 = m.G0
	aA = w2 - 16
	m.G0 = aA
	w3 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	w4 = m.G15
	if il == w4 {
		goto gA
	}
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if w5&255 != 0 {
		goto gB
	}
	if w3 != 0 {
		goto gC
	}
	im = 0
gD:
	Fn594(m, l4+144, im, w1+52871, 4, il)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5))) = -1
aW:
	m.G0 = aA + 16
	w7 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if w7 == -1 {
		goto gE
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w8
	Pr = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pr
	Fn637(m, b+248)
	a = m.M
	goto a
cW:
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn385(m, b+8, d3)
	a = m.M
	wR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if wR != 1 {
		goto fE
	}
	d4 = b + 248
	wS = m.G1
	wT = m.G0
	az = wT - 16
	m.G0 = az
	wU = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	wV = m.G15
	if d3 == wV {
		goto gF
	}
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if wW&255 != 0 {
		goto gG
	}
	if wU != 0 {
		goto gH
	}
	ii = 0
gI:
	Fn594(m, l4+144, ii, wS+52862, 9, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4))) = -1
aX:
	m.G0 = az + 16
	wY = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if wY != -1 {
		goto gJ
	}
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	Fn538(m, b+8)
	a = m.M
	goto a
cV:
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	wF = Fn338(m, d0)
	a = m.M
	if wF != 0 {
		goto fD
	}
	wG = m.G0
	l = wG - 80
	m.G0 = l
	Fn450(m, l+8)
	a = m.M
	wH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if wH != 1 {
		goto gK
	}
	Pl = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+72)) = Pl
	Pm = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+64)) = Pm
	Pn = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = Pn
	Po = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = Po
	d1 = m.G1
	Fn223(m, d1+206064, 33, l+48, d1+525636, d1+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	wn = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(wn)+87)))
	if wo&8 != 0 {
		goto fC
	}
	wp = m.G25
	h1 = *(*int32)(unsafe.Add(a, uint32(wp)))
	if 1073741823 < h1 {
		goto gL
	}
	wq = m.G25
	*(*int32)(unsafe.Add(a, uint32(wq))) = h1 + 1
gL:
	dZ = b + 248
	wr = m.G1
	ws = m.G0
	ax = ws - 16
	m.G0 = ax
	wt = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	wu = m.G15
	if bQ == wu {
		goto gM
	}
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if wv&255 != 0 {
		goto gN
	}
	if wt != 0 {
		goto gO
	}
	h2 = 0
gP:
	Fn594(m, l4+144, h2, wr+461677, 5, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ))) = -1
aY:
	m.G0 = ax + 16
	wx = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if wx != -1 {
		goto gQ
	}
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	wy = m.G25
	h5 = *(*int32)(unsafe.Add(a, uint32(wy)))
	if 1073741823 < h5 {
		goto a
	}
	wz = m.G25
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(wz))) = h6
	if h6 != 0 {
		goto a
	}
	wA = m.G25
	m.Env.X_Py_Dealloc(m, wA)
	a = m.M
	goto a
cT:
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	v3 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(v3)+87)))
	if v4&16 != 0 {
		goto gR
	}
	v5 = m.G6
	hT = *(*int32)(unsafe.Add(a, uint32(v5)))
	if 1073741823 < hT {
		goto gS
	}
	v6 = m.G6
	*(*int32)(unsafe.Add(a, uint32(v6))) = hT + 1
gS:
	dY = b + 248
	v7 = m.G1
	v8 = m.G0
	aw = v8 - 16
	m.G0 = aw
	v9 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	wa = m.G15
	if ch == wa {
		goto gT
	}
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if wb&255 != 0 {
		goto gU
	}
	if v9 != 0 {
		goto gV
	}
	hU = 0
gW:
	Fn594(m, l4+144, hU, v7+52851, 3, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY))) = -1
aZ:
	m.G0 = aw + 16
	wd = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if wd != -1 {
		goto gX
	}
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	we = m.G6
	hX = *(*int32)(unsafe.Add(a, uint32(we)))
	if 1073741823 < hX {
		goto a
	}
	wf = m.G6
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(wf))) = hY
	if hY != 0 {
		goto a
	}
	wg = m.G6
	m.Env.X_Py_Dealloc(m, wg)
	a = m.M
	goto a
cS:
	hL = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	dW = *(*int32)(unsafe.Add(a, uint32(l2)))
	bi = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hM {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = hM + 1
gY:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bi
	vT = Fn535(m, hL, l2, b+248, 7)
	a = m.M
	if vT&255 != 2 {
		hN = 0
		goto gZ
	}
	vU = Fn319(m, hL, l2)
	a = m.M
	hN = base.B2i32(vU&255 != 7)
gZ:
	hO = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hO {
		goto a0
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hP
	if hP != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a0:
	if hN != 0 {
		goto g0
	}
	Fn726(m, l0, 7, l2, l3, l4)
	a = m.M
	goto a
cR:
	hD = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	dU = *(*int32)(unsafe.Add(a, uint32(l2)))
	bh = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hE {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = hE + 1
g1:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bh
	vJ = Fn535(m, hD, l2, b+248, 6)
	a = m.M
	if vJ&255 != 2 {
		hF = 0
		goto g2
	}
	vK = Fn319(m, hD, l2)
	a = m.M
	hF = base.B2i32(vK&255 != 6)
g2:
	hG = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hG {
		goto a1
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hH
	if hH != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a1:
	if hF != 0 {
		goto g3
	}
	Fn726(m, l0, 6, l2, l3, l4)
	a = m.M
	goto a
cQ:
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn353(m, b+248, dQ)
	a = m.M
	Pe = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if Pe != 1 {
		goto g4
	}
	dR = b + 432
	vv = m.G1
	vw = m.G0
	at = vw - 16
	m.G0 = at
	vx = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	vy = m.G15
	if dQ == vy {
		goto g5
	}
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if vz&255 != 0 {
		goto g6
	}
	if vx != 0 {
		goto g7
	}
	hy = 0
g8:
	Fn594(m, l4+144, hy, vv+203292, 5, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR))) = -1
a2:
	m.G0 = at + 16
	vB = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if vB == -1 {
		goto g9
	}
	vC = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vC
	Pf = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pf
	Fn633(m, b+248)
	a = m.M
	goto a
cP:
	dK = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn314(m, b+248, dK)
	a = m.M
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+248)))
	if vd != 1 {
		goto ha
	}
	dL = b + 432
	ve = m.G1
	vf = m.G0
	as = vf - 16
	m.G0 = as
	vg = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	vh = m.G15
	if dK == vh {
		goto hb
	}
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if vi&255 != 0 {
		goto hc
	}
	if vg != 0 {
		goto hd
	}
	hq = 0
he:
	Fn594(m, l4+144, hq, ve+205062, 4, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL))) = -1
a3:
	m.G0 = as + 16
	vk = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if vk == -1 {
		goto hf
	}
	vl = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vl
	Pd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pd
	Fn335(m, b+248)
	a = m.M
	goto a
cO:
	dI = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn346(m, b+248, dI)
	a = m.M
	Pb = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if Pb != 1 {
		goto hg
	}
	dJ = b + 432
	u3 = m.G1
	u4 = m.G0
	ar = u4 - 16
	m.G0 = ar
	u5 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	u6 = m.G15
	if dI == u6 {
		goto hh
	}
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if u7&255 != 0 {
		goto hi
	}
	if u5 != 0 {
		goto hj
	}
	hn = 0
hk:
	Fn594(m, l4+144, hn, u3+203457, 3, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ))) = -1
a4:
	m.G0 = ar + 16
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if u9 != -1 {
		goto hl
	}
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	Fn348(m, b+248)
	a = m.M
	goto a
cN:
	uX = *(*int32)(unsafe.Add(a, uint32(l2)))
	uY = m.G15
	if uX == uY {
		goto hm
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn724(m, l0, uZ+8, l2, l3, l4)
	a = m.M
	goto a
cM:
	dE = *(*int32)(unsafe.Add(a, uint32(l2)))
	uO = m.G15
	if dE == uO {
		goto fA
	}
	dF = b + 248
	uP = m.G1
	uQ = m.G0
	aq = uQ - 16
	m.G0 = aq
	uR = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	uS = m.G15
	if dE == uS {
		goto hn
	}
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if uT&255 != 0 {
		goto ho
	}
	if uR != 0 {
		goto hp
	}
	hj = 0
hq:
	Fn594(m, l4+144, hj, uP+203212, 4, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF))) = -1
a5:
	m.G0 = aq + 16
	uV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if uV == -1 {
		goto hr
	}
	uW = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uW
	Pa = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pa
	goto a
cL:
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if uB == 1 {
		goto n
	}
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+200)))
	if he == 2 {
		goto hs
	}
	hf = he
ht:
	if hf&1 == 0 {
		goto n
	}
	uD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uE = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn533(m, b+104, uD, uE)
	a = m.M
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if uF != 1 {
		goto hu
	}
	O1 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O1
	O2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O2
	O3 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O3
	O4 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O4
	Fn626(m, b+392, b+248)
	a = m.M
	goto g
cK:
	uA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g3 = uA + 64
	goto z
cJ:
	Fn722(m, b+248, c+8, l2, l4, l3)
	a = m.M
	uy = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if uy == -1 {
		goto hv
	}
	uz = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uz
	O0 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O0
	goto a
cI:
	Fn531(m, b+432, c+4, l2, l4)
	a = m.M
	uq = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if uq != 1 {
		goto hw
	}
	OR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = OR
	OS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = OS
	OT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = OT
	OU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = OU
	ur = *(*int32)(unsafe.Add(a, uint32(c)+20))
	us = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn530(m, b+248, b+64, ur, us, l4)
	a = m.M
	ut = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ut == 0 {
		goto hx
	}
	OV = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = OV
	OW = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = OW
	OX = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = OX
	OY = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = OY
	Fn623(m, b+232, b+392)
	a = m.M
	uu = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uu
	OZ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = OZ
	goto a
dv:
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	goto a
du:
	un = *(*int32)(unsafe.Add(a, uint32(b)+440))
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+436)))
	if uo != 0 {
		goto hy
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cg == 0 {
		goto fz
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	be = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if be == 0 {
		goto x
	}
	ha = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741824 <= ha {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ha + 1
	goto x
hy:
	up = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hb = 0
	dx = hb
	dy = hb
	dz = up
	goto l
hx:
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	goto a
hw:
	uv = *(*int32)(unsafe.Add(a, uint32(b)+440))
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+436)))
	if uw != 0 {
		goto hz
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bO = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	bf = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if bf == 0 {
		goto y
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741824 <= hc {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = hc + 1
	goto y
hz:
	ux = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hd = 0
	du = hd
	dv = hd
	dw = ux
	goto m
hv:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
hs:
	hf = uC
	goto ht
hu:
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if uG != 1 {
		goto n
	}
	Fn451(m, b+248, l2)
	a = m.M
	uH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if uH == 1 {
		O5 = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = O5
		O6 = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = O6
		O7 = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = O7
		O8 = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = O8
		Fn626(m, b+392, b+432)
		a = m.M
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bP == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bP
	dD = b + 392
	uI = m.G0
	bg = uI - 16
	m.G0 = bg
	uJ = *(*int32)(unsafe.Add(a, uint32(l4)+204))
	hg = *(*int32)(unsafe.Add(a, uint32(b+248)))
	uK = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = uK
	uL = *(*int32)(unsafe.Add(a, uint32(hg)+64))
	Fn622(m, bg+4, uL+8, l2, l3, l4)
	a = m.M
	uM = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if uM == -1 {
		goto hA
	}
	uN = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = uN
	O9 = *(*int64)(unsafe.Add(a, uint32(bg)+4))
	*(*int64)(unsafe.Add(a, uint32(dD))) = O9
hB:
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = uJ
	m.G0 = bg + 16
	hh = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hh {
		goto g
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hi
	if hi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto g
hA:
	*(*int32)(unsafe.Add(a, uint32(dD))) = -1
	goto hB
hn:
	*(*int32)(unsafe.Add(a, uint32(dF))) = -1
	goto a5
ho:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 40
	hk = m.G1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hk + 54873
	uU = m.G2
	hl = 8
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = base.I64_extend_i32_u(uU+hl)<<32 | base.I64_extend_i32_u(aq)
	Fn214(m, dF, hk+3861, aq+hl)
	a = m.M
	goto a5
hp:
	hj = l4 + 212
	goto hq
hr:
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	goto a
hm:
	u0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	dG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(u0-dG) {
		dH = dG
		goto hC
	}
	hm = 1
	Fn255(m, l3, dG, 4, hm, hm)
	a = m.M
	u1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dH = u1
hC:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = dH + 4
	u2 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(u2+dH))) = 1819047278
	goto a
hl:
	vc = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vc
	Pc = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pc
	Fn348(m, b+248)
	a = m.M
	goto a
hg:
	va = *(*int32)(unsafe.Add(a, uint32(b)+260))
	vb = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn695(m, l0, b+256, l3)
	a = m.M
	if vb < 1 {
		goto a
	}
	m.Env.Free(m, va)
	a = m.M
	goto a
hh:
	*(*int32)(unsafe.Add(a, uint32(dJ))) = -1
	goto a4
hi:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 40
	ho = m.G1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ho + 54873
	u8 = m.G2
	hp = 8
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = base.I64_extend_i32_u(u8+hp)<<32 | base.I64_extend_i32_u(ar)
	Fn214(m, dJ, ho+3861, ar+hp)
	a = m.M
	goto a4
hj:
	hn = l4 + 212
	goto hk
hf:
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	goto ad
ha:
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+249)))
	if vm != 0 {
		goto hD
	}
	vn = *(*int32)(unsafe.Add(a, uint32(l3)))
	dM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 4 < uint32(vn-dM) {
		dN = dM
		goto hE
	}
	ht = 1
	Fn255(m, l3, dM, 5, ht, ht)
	a = m.M
	vo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dN = vo
hE:
	vp = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	hu = vp + dN
	hv = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(hu))) = vq
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(a, uint32(hu)+4)) = uint8(vr)
	hx = dN + 5
hF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = hx
	goto ad
hb:
	*(*int32)(unsafe.Add(a, uint32(dL))) = -1
	goto a3
hc:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 40
	hr = m.G1
	*(*int32)(unsafe.Add(a, uint32(as))) = hr + 54873
	vj = m.G2
	hs = 8
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = base.I64_extend_i32_u(vj+hs)<<32 | base.I64_extend_i32_u(as)
	Fn214(m, dL, hr+3861, as+hs)
	a = m.M
	goto a3
hd:
	hq = l4 + 212
	goto he
hD:
	vs = *(*int32)(unsafe.Add(a, uint32(l3)))
	dO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(vs-dO) {
		dP = dO
		goto hG
	}
	hw = 1
	Fn255(m, l3, dO, 4, hw, hw)
	a = m.M
	vt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dP = vt
hG:
	vu = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(vu+dP))) = 1702195828
	hx = dP + 4
	goto hF
g9:
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	goto ae
g4:
	cf = *(*float64)(unsafe.Add(a, uint32(b)+256))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if base.F64_ne(cf, cf) != 0 {
		goto hH
	}
	if base.F64_eq(base.F64_abs(cf), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto hI
	}
a6:
	Fn762(m, l0, l3, cf)
	a = m.M
t:
	goto ae
g5:
	*(*int32)(unsafe.Add(a, uint32(dR))) = -1
	goto a2
g6:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 40
	hz = m.G1
	*(*int32)(unsafe.Add(a, uint32(at))) = hz + 54873
	vA = m.G2
	hA = 8
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = base.I64_extend_i32_u(vA+hA)<<32 | base.I64_extend_i32_u(at)
	Fn214(m, dR, hz+3861, at+hA)
	a = m.M
	goto a2
g7:
	hy = l4 + 212
	goto g8
a7:
	vG = *(*int32)(unsafe.Add(a, uint32(l3)))
	dS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(vG-dS) {
		dT = dS
		goto hJ
	}
	hC = 1
	Fn255(m, l3, dS, 4, hC, hC)
	a = m.M
	vH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dT = vH
hJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = dT + 4
	vI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(vI+dT))) = 1819047278
	goto t
hK:
	if -1 < base.I64_reinterpret_f64(cf) {
		goto hL
	}
	vE = m.G1
	Fn745(m, l0, l3, vE+42092, 9)
	a = m.M
	goto t
hM:
	vD = m.G1
	Fn745(m, l0, l3, vD+75225, 3)
	a = m.M
	goto t
hI:
	switch hB & 255 {
	default:
		goto a7
	case 1:
		goto a6
	case 2:
		goto hK
	}
hH:
	switch hB & 255 {
	default:
		goto a7
	case 1:
		goto a6
	case 2:
		goto hM
	}
hL:
	vF = m.G1
	Fn745(m, l0, l3, vF+42101, 8)
	a = m.M
	goto t
g3:
	dV = b + 248
	vL = m.G1
	vM = m.G0
	au = vM - 16
	m.G0 = au
	vN = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	vO = m.G15
	if dU == vO {
		goto hN
	}
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if vP&255 != 0 {
		goto hO
	}
	if vN != 0 {
		goto hP
	}
	hI = 0
hQ:
	Fn594(m, l4+144, hI, vL+203044, 7, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV))) = -1
a8:
	m.G0 = au + 16
	vR = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if vR == -1 {
		goto hR
	}
	vS = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vS
	Pg = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pg
	goto a
hN:
	*(*int32)(unsafe.Add(a, uint32(dV))) = -1
	goto a8
hO:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = 40
	hJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(au))) = hJ + 54873
	vQ = m.G2
	hK = 8
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = base.I64_extend_i32_u(vQ+hK)<<32 | base.I64_extend_i32_u(au)
	Fn214(m, dV, hJ+3861, au+hK)
	a = m.M
	goto a8
hP:
	hI = l4 + 212
	goto hQ
hR:
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	goto a
g0:
	dX = b + 248
	vV = m.G1
	vW = m.G0
	av = vW - 16
	m.G0 = av
	vX = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	vY = m.G15
	if dW == vY {
		goto hS
	}
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if vZ&255 != 0 {
		goto hT
	}
	if vX != 0 {
		goto hU
	}
	hQ = 0
hV:
	Fn594(m, l4+144, hQ, vV+52843, 8, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX))) = -1
a9:
	m.G0 = av + 16
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if v1 == -1 {
		goto hW
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v2
	Ph = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ph
	goto a
hS:
	*(*int32)(unsafe.Add(a, uint32(dX))) = -1
	goto a9
hT:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 40
	hR = m.G1
	*(*int32)(unsafe.Add(a, uint32(av))) = hR + 54873
	v0 = m.G2
	hS = 8
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = base.I64_extend_i32_u(v0+hS)<<32 | base.I64_extend_i32_u(av)
	Fn214(m, dX, hR+3861, av+hS)
	a = m.M
	goto a9
hU:
	hQ = l4 + 212
	goto hV
hW:
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	goto a
gX:
	wj = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = wj
	Pj = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pj
	wk = m.G6
	hZ = *(*int32)(unsafe.Add(a, uint32(wk)))
	if 1073741823 < hZ {
		goto a
	}
	wl = m.G6
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(wl))) = h0
	if h0 != 0 {
		goto a
	}
	wm = m.G6
	m.Env.X_Py_Dealloc(m, wm)
	a = m.M
	goto a
gR:
	Fn727(m, b+248, l3, ch)
	a = m.M
	wh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if wh == -1 {
		goto hX
	}
	wi = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = wi
	Pi = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pi
	goto a
gT:
	*(*int32)(unsafe.Add(a, uint32(dY))) = -1
	goto aZ
gU:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 40
	hV = m.G1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hV + 54873
	wc = m.G2
	hW = 8
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = base.I64_extend_i32_u(wc+hW)<<32 | base.I64_extend_i32_u(aw)
	Fn214(m, dY, hV+3861, aw+hW)
	a = m.M
	goto aZ
gV:
	hU = l4 + 212
	goto gW
hX:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
gM:
	*(*int32)(unsafe.Add(a, uint32(dZ))) = -1
	goto aY
gN:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 40
	h3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(ax))) = h3 + 54873
	ww = m.G2
	h4 = 8
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = base.I64_extend_i32_u(ww+h4)<<32 | base.I64_extend_i32_u(ax)
	Fn214(m, dZ, h3+3861, ax+h4)
	a = m.M
	goto aY
gO:
	h2 = l4 + 212
	goto gP
gQ:
	wB = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = wB
	Pk = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pk
	wC = m.G25
	h7 = *(*int32)(unsafe.Add(a, uint32(wC)))
	if 1073741823 < h7 {
		goto a
	}
	wD = m.G25
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(wD))) = h8
	if h8 != 0 {
		goto a
	}
	wE = m.G25
	m.Env.X_Py_Dealloc(m, wE)
	a = m.M
	goto a
ba:
	d2 = b + 248
	wJ = m.G1
	wK = m.G0
	ay = wK - 16
	m.G0 = ay
	wL = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	wM = m.G15
	if d0 == wM {
		goto hY
	}
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if wN&255 != 0 {
		goto hZ
	}
	if wL != 0 {
		goto h0
	}
	ia = 0
h1:
	Fn594(m, l4+144, ia, wJ+52854, 8, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2))) = -1
bb:
	m.G0 = ay + 16
	wP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if wP != -1 {
		goto h2
	}
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < id {
		goto a
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ie
	if ie != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto a
h3:
	Q = *(*int32)(unsafe.Add(a, uint32(wI)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < h9 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = h9 + 1
	goto ba
gK:
	wI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.G0 = l + 80
	goto h3
hY:
	*(*int32)(unsafe.Add(a, uint32(d2))) = -1
	goto bb
hZ:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 40
	ib = m.G1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ib + 54873
	wO = m.G2
	ic = 8
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = base.I64_extend_i32_u(wO+ic)<<32 | base.I64_extend_i32_u(ay)
	Fn214(m, d2, ib+3861, ay+ic)
	a = m.M
	goto bb
h0:
	ia = l4 + 212
	goto h1
h2:
	wQ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = wQ
	Pp = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pp
	ig = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ig {
		goto a
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ih
	if ih != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto a
gF:
	*(*int32)(unsafe.Add(a, uint32(d4))) = -1
	goto aX
gG:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 40
	ij = m.G1
	*(*int32)(unsafe.Add(a, uint32(az))) = ij + 54873
	wX = m.G2
	ik = 8
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = base.I64_extend_i32_u(wX+ik)<<32 | base.I64_extend_i32_u(az)
	Fn214(m, d4, ij+3861, az+ik)
	a = m.M
	goto aX
gH:
	ii = l4 + 212
	goto gI
gJ:
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = wZ
	Pq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pq
	Fn538(m, b+8)
	a = m.M
	goto a
gE:
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	goto af
gz:
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	xa = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn728(m, l0, w9, xa, l3)
	a = m.M
	goto af
gA:
	*(*int32)(unsafe.Add(a, uint32(d5))) = -1
	goto aW
gB:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = 40
	in = m.G1
	*(*int32)(unsafe.Add(a, uint32(aA))) = in + 54873
	w6 = m.G2
	io = 8
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = base.I64_extend_i32_u(w6+io)<<32 | base.I64_extend_i32_u(aA)
	Fn214(m, d5, in+3861, aA+io)
	a = m.M
	goto aW
gC:
	im = l4 + 212
	goto gD
bc:
	d8 = b + 248
	xf = m.G1
	xg = m.G0
	aB = xg - 16
	m.G0 = aB
	xh = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	xi = m.G15
	if d6 == xi {
		goto h4
	}
	xj = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if xj&255 != 0 {
		goto h5
	}
	if xh != 0 {
		goto h6
	}
	iq = 0
h7:
	Fn594(m, l4+144, iq, xf+51170, 4, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8))) = -1
bd:
	m.G0 = aB + 16
	xl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if xl != -1 {
		goto h8
	}
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < it {
		goto a
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iu
	if iu != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto a
h9:
	R = *(*int32)(unsafe.Add(a, uint32(xe)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ip {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ip + 1
	goto bc
gy:
	xe = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.G0 = n + 80
	goto h9
h4:
	*(*int32)(unsafe.Add(a, uint32(d8))) = -1
	goto bd
h5:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 40
	ir = m.G1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ir + 54873
	xk = m.G2
	is = 8
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = base.I64_extend_i32_u(xk+is)<<32 | base.I64_extend_i32_u(aB)
	Fn214(m, d8, ir+3861, aB+is)
	a = m.M
	goto bd
h6:
	iq = l4 + 212
	goto h7
h8:
	xm = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = xm
	Pw = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pw
	iv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iv {
		goto a
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iw
	if iw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto a
gx:
	xF = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = xF
	Px = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Px
	xG = m.G5
	iF = *(*int32)(unsafe.Add(a, uint32(xG)))
	if 1073741823 < iF {
		goto a
	}
	xH = m.G5
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(xH))) = iG
	if iG != 0 {
		goto a
	}
	xI = m.G5
	m.Env.X_Py_Dealloc(m, xI)
	a = m.M
	goto a
gr:
	xC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn729(m, b+248, l3, 1, xC)
	a = m.M
	tP = *(*int64)(unsafe.Add(a, uint32(b)+252))
	iD = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if iD == -1 {
		goto ia
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = tP
	*(*int32)(unsafe.Add(a, uint32(l0))) = iD
	goto a
gt:
	*(*int32)(unsafe.Add(a, uint32(d9))) = -1
	goto aV
gu:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = 40
	iz = m.G1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iz + 54873
	xx = m.G2
	iA = 8
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = base.I64_extend_i32_u(xx+iA)<<32 | base.I64_extend_i32_u(aC)
	Fn214(m, d9, iz+3861, aC+iA)
	a = m.M
	goto aV
gv:
	iy = l4 + 212
	goto gw
ia:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = tP
	xD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	xE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if cj == 0 {
		goto A
	}
	iE = *(*int32)(unsafe.Add(a, uint32(cj)))
	if iE < 1073741824 {
		goto fG
	}
	goto A
gq:
	xL = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if xL == 2 {
		goto ib
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn729(m, b+248, l3, 1, iH)
	a = m.M
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+252))
	iI = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if iI != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = tQ
		*(*int32)(unsafe.Add(a, uint32(l0))) = iI
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = tQ
	xV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	cl = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if cl == 0 {
		goto B
	}
	iN = *(*int32)(unsafe.Add(a, uint32(cl)))
	if iN < 1073741824 {
		goto fH
	}
	goto B
ib:
	ea = b + 248
	xM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	xN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	iJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	xO = m.G0
	aD = xO - 16
	m.G0 = aD
	xP = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	xQ = m.G15
	if iJ == xQ {
		goto ic
	}
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if xR&255 != 0 {
		goto id
	}
	if xP != 0 {
		goto ie
	}
	iK = 0
ig:
	Fn594(m, l4+144, iK, xM, xN, iJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ea))) = -1
be:
	m.G0 = aD + 16
	xT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if xT == -1 {
		goto ih
	}
	xU = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = xU
	PD = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = PD
	goto a
ic:
	*(*int32)(unsafe.Add(a, uint32(ea))) = -1
	goto be
id:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = 40
	iL = m.G1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iL + 54873
	xS = m.G2
	iM = 8
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = base.I64_extend_i32_u(xS+iM)<<32 | base.I64_extend_i32_u(aD)
	Fn214(m, ea, iL+3861, aD+iM)
	a = m.M
	goto be
ie:
	iK = l4 + 212
	goto ig
ih:
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	goto a
gp:
	yp = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = yp
	PK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = PK
	yq = m.G22
	i8 = *(*int32)(unsafe.Add(a, uint32(yq)))
	if 1073741823 < i8 {
		goto a
	}
	yr = m.G22
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(yr))) = i9
	if i9 != 0 {
		goto a
	}
	ys = m.G22
	m.Env.X_Py_Dealloc(m, ys)
	a = m.M
	goto a
aT:
	yc = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	Fn729(m, b+248, l3, 1, yc)
	a = m.M
	tR = *(*int64)(unsafe.Add(a, uint32(b)+252))
	iV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if iV == -1 {
		goto ii
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = tR
	*(*int32)(unsafe.Add(a, uint32(l0))) = iV
	goto a
gk:
	*(*int32)(unsafe.Add(a, uint32(eb))) = -1
	goto aU
gl:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = 40
	iR = m.G1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iR + 54873
	x7 = m.G2
	iS = 8
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = base.I64_extend_i32_u(x7+iS)<<32 | base.I64_extend_i32_u(aF)
	Fn214(m, eb, iR+3861, aF+iS)
	a = m.M
	goto aU
gm:
	iQ = l4 + 212
	goto gn
ii:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = tR
	yd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iW {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = iW + 1
ij:
	aG = Fn365(m, aE)
	a = m.M
P:
	Fn297(m, b+248, aG)
	a = m.M
	ye = *(*int32)(unsafe.Add(a, uint32(b)+248))
	switch ye {
	case 0:
		goto ik
	default:
	case 2:
		goto il
	}
	PE = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = PE
	PF = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = PF
	PG = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = PG
	PH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = PH
	ec = m.G1
	yf = m.G0
	C = yf - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(C))) = ec + 206343
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ec + 525636
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = b + 432
	iX = m.G2
	tS = 32
	iY = 8
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = base.I64_extend_i32_u(iX+28)<<(uint(tS)%64) | base.I64_extend_i32_u(C+iY)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = base.I64_extend_i32_u(iX+iY)<<(uint(tS)%64) | base.I64_extend_i32_u(C)
	yg = m.G1
	Fn217(m, yg+3518, C+16, ec+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
im:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+64))
	i6 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < i6 {
		goto P
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = i7
	if i7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
	goto P
il:
	i4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < i4 {
		goto bf
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = i5
	if i5 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bf:
	PJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = PJ
	Fn731(m, l0, b+248)
	a = m.M
	goto a
ik:
	yh = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = yh
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if yi != 1 {
		iZ = yd
		goto in
	}
	yj = m.G1
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(yj)+uint32(_consts[91]))))
	if yk == 3 {
		goto io
	}
	Fn406(m)
	a = m.M
io:
	yl = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[92])))
	iZ = ym
in:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = iZ + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 64
	Fn730(m, b+432, b+392, b+248)
	a = m.M
	yn = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if yn == -1 {
		goto im
	}
	yo = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = yo
	PI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = PI
	ed = *(*int32)(unsafe.Add(a, uint32(b)+64))
	i0 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < i0 {
		goto bg
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = i1
	if i1 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
bg:
	i2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < i2 {
		goto a
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = i3
	if i3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto a
gi:
	yW = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = yW
	PR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = PR
	yX = m.G23
	jt = *(*int32)(unsafe.Add(a, uint32(yX)))
	if 1073741823 < jt {
		goto a
	}
	yY = m.G23
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(yY))) = ju
	if ju != 0 {
		goto a
	}
	yZ = m.G23
	m.Env.X_Py_Dealloc(m, yZ)
	a = m.M
	goto a
aR:
	yJ = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	Fn729(m, b+248, l3, 1, yJ)
	a = m.M
	tT = *(*int64)(unsafe.Add(a, uint32(b)+252))
	jh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if jh == -1 {
		goto ip
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = tT
	*(*int32)(unsafe.Add(a, uint32(l0))) = jh
	goto a
ge:
	*(*int32)(unsafe.Add(a, uint32(ef))) = -1
	goto aS
gf:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = 40
	jd = m.G1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jd + 54873
	yE = m.G2
	je = 8
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = base.I64_extend_i32_u(yE+je)<<32 | base.I64_extend_i32_u(aH)
	Fn214(m, ef, jd+3861, aH+je)
	a = m.M
	goto aS
gg:
	jc = l4 + 212
	goto gh
ip:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = tT
	yK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aI = Fn370(m, bR)
	a = m.M
Q:
	Fn297(m, b+248, aI)
	a = m.M
	yL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	switch yL {
	case 0:
		goto iq
	default:
	case 2:
		goto ir
	}
	PL = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = PL
	PM = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = PM
	PN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = PN
	PO = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = PO
	eg = m.G1
	yM = m.G0
	D = yM - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(D))) = eg + 206377
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = eg + 525636
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b + 432
	ji = m.G2
	tU = 32
	jj = 8
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = base.I64_extend_i32_u(ji+28)<<(uint(tU)%64) | base.I64_extend_i32_u(D+jj)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = base.I64_extend_i32_u(ji+jj)<<(uint(tU)%64) | base.I64_extend_i32_u(D)
	yN = m.G1
	Fn217(m, yN+3518, D+16, eg+526596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
is:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jr = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < jr {
		goto Q
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = js
	if js != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
	goto Q
ir:
	jp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jp {
		goto bh
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jq
	if jq != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bh:
	PQ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = PQ
	Fn731(m, l0, b+248)
	a = m.M
	goto a
iq:
	yO = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = yO
	yP = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if yP != 1 {
		jk = yK
		goto it
	}
	yQ = m.G1
	yR = int32(*(*uint8)(unsafe.Add(a, uint32(yQ)+uint32(_consts[91]))))
	if yR == 3 {
		goto iu
	}
	Fn406(m)
	a = m.M
iu:
	yS = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[92])))
	jk = yT
it:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = jk + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 64
	Fn730(m, b+432, b+392, b+248)
	a = m.M
	yU = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if yU == -1 {
		goto is
	}
	yV = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = yV
	PP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = PP
	eh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jl = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < jl {
		goto bi
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = jm
	if jm != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bi:
	jn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jn {
		goto a
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jo
	if jo != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto a
gc:
	zf = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = zf
	PS = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = PS
	jH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jH {
		goto a
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jI
	if jI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto a
f4:
	Fn372(m, b+248, w)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(b)+248))
	jE = 1
	zd = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if jD != jE {
		goto iv
	}
	Fn637(m, b+248)
	a = m.M
iv:
	Fn729(m, b+248, l3, jD^jE, zd)
	a = m.M
	tV = *(*int64)(unsafe.Add(a, uint32(b)+252))
	jF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if jF == -1 {
		goto iw
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = tV
	*(*int32)(unsafe.Add(a, uint32(l0))) = jF
	goto a
f5:
	y3 = m.G1
	Fn449(m, b+248, y3+604880, b+432)
	a = m.M
	y4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if y4 != 0 {
		goto fI
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	jv = y5
	goto f6
f8:
	*(*int32)(unsafe.Add(a, uint32(ek))) = -1
	goto aQ
f9:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = 40
	jz = m.G1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jz + 54873
	zb = m.G2
	jA = 8
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = base.I64_extend_i32_u(zb+jA)<<32 | base.I64_extend_i32_u(aJ)
	Fn214(m, ek, jz+3861, aJ+jA)
	a = m.M
	goto aQ
ga:
	jy = l4 + 212
	goto gb
iw:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = tV
	ze = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	cn = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if cn == 0 {
		goto C
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cn)))
	if jG < 1073741824 {
		goto fJ
	}
	goto C
f3:
	Ah = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ah
	P6 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P6
	Ai = m.G14
	kf = *(*int32)(unsafe.Add(a, uint32(Ai)))
	if 1073741823 < kf {
		goto a
	}
	Aj = m.G14
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(Aj))) = kg
	if kg != 0 {
		goto a
	}
	Ak = m.G14
	m.Env.X_Py_Dealloc(m, Ak)
	a = m.M
	goto a
fX:
	zv = *(*int32)(unsafe.Add(a, uint32(E)+8))
	Fn732(m, b+248, l3, zv)
	a = m.M
	tW = *(*int64)(unsafe.Add(a, uint32(b)+252))
	jP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if jP == -1 {
		goto ix
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = tW
	*(*int32)(unsafe.Add(a, uint32(l0))) = jP
	goto a
fZ:
	*(*int32)(unsafe.Add(a, uint32(el))) = -1
	goto aP
f0:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 40
	jL = m.G1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jL + 54873
	zq = m.G2
	jM = 8
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = base.I64_extend_i32_u(zq+jM)<<32 | base.I64_extend_i32_u(aK)
	Fn214(m, el, jL+3861, aK+jM)
	a = m.M
	goto aP
f1:
	jK = l4 + 212
	goto f2
ix:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = tW
	zw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	zx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jQ {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = jQ + 1
iy:
	em = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	zy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if em != zy {
		goto bj
	}
	jR = b + 248 | 4
	co = b + 256
	jS = E
iz:
	zz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if zz == -1 {
		goto fK
	}
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = en
	zA = m.Env.PyDict_Next(m, jS, b+68, b+432, b+248)
	a = m.M
	if zA == en {
		goto iA
	}
	zB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = zB + -1
	I = *(*int32)(unsafe.Add(a, uint32(b)+432))
	jT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jT {
		goto iB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = jT + 1
iB:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+248))
	jU = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < jU {
		goto iC
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = jU + 1
iC:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eo
	zC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	zD = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Fn545(m, b+248, zC, zD, b+196, l4)
	a = m.M
	zE = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if zE == 0 {
		goto iD
	}
	PT = *(*int64)(unsafe.Add(a, uint32(co)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = PT
	PU = *(*int64)(unsafe.Add(a, uint32(co)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = PU
	PV = *(*int64)(unsafe.Add(a, uint32(co)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = PV
	PW = *(*int64)(unsafe.Add(a, uint32(co)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = PW
	Fn623(m, b+392, b+432)
	a = m.M
	PX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	zF = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = zF
	*(*int64)(unsafe.Add(a, uint32(l0))) = PX
iE:
	et = *(*int32)(unsafe.Add(a, uint32(b)+184))
	j3 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < j3 {
		goto bk
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = j4
	if j4 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
bk:
	j5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < j5 {
		goto bl
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = j6
	if j6 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bl:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	j7 = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < j7 {
		goto a
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = j8
	if j8 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	goto a
bj:
	ke = m.G1
	Af = m.G0
	U = Af - 32
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ke + 50908
	Ag = 1
	*(*uint16)(unsafe.Add(a, uint32(U)+28)) = uint16(Ag)
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = ke + 495620
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = U + 12
	Fn2772(m, U+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iF:
	goto bj
bm:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+184))
	j9 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < j9 {
		goto bn
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = ka
	if ka != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
bn:
	kb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kb {
		goto bo
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kc
	if kc != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bo:
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kd = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Ae = *(*int32)(unsafe.Add(a, uint32(kd)+8))
	if Ad == Ae {
		jS = kd
		goto iz
	}
	goto iF
iG:
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if Ab < 1 {
		goto iH
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.Env.Free(m, Ac)
	a = m.M
iH:
	Fn367(m, b+392)
	a = m.M
	goto bm
iD:
	zG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if zG != 1 {
		goto bm
	}
	zH = *(*int32)(unsafe.Add(a, uint32(b)+256))
	PZ = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	zI = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = zI
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = zH
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = PZ
	zJ = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = zJ + 44
	Fn546(m, b+248, zw+8, b+196, l4)
	a = m.M
	zK = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if zK != 1 {
		goto iI
	}
	P0 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P0
	P1 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = P1
	P2 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = P2
	P3 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = P3
	Fn623(m, b+232, b+432)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = jX
	tX = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = tX
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jX
	*(*int64)(unsafe.Add(a, uint32(l0))) = tX
bp:
	Fn367(m, b+392)
	a = m.M
	goto iE
iA:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jV = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < jV {
		goto bq
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = jW
	if jW != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bq:
	PY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = PY
	Fn733(m, l0, b+248)
	a = m.M
	goto a
iI:
	P4 = *(*int64)(unsafe.Add(a, uint32(jR)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P4
	zL = *(*int32)(unsafe.Add(a, uint32(jR)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = zL
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if zM != 1 {
		jY = zx
		goto iJ
	}
	zN = m.G1
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(zN)+uint32(_consts[91]))))
	if zO == 3 {
		goto iK
	}
	Fn406(m)
	a = m.M
iK:
	zP = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[92])))
	jY = zQ
iJ:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = jY + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 184
	cp = b + 432
	eq = b + 48
	jZ = b + 200
	aL = b + 248
	zR = *(*int32)(unsafe.Add(a, uint32(jZ)+4))
	zS = *(*int32)(unsafe.Add(a, uint32(jZ)+8))
	Fn774(m, cp, eq, zR, zS)
	a = m.M
	zT = *(*int32)(unsafe.Add(a, uint32(cp)))
	if zT != -1 {
		goto br
	}
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	if zU == 1 {
		goto iL
	}
	T = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	zV = *(*int32)(unsafe.Add(a, uint32(T)))
	er = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if 1 < uint32(zV-er) {
		es = er
		goto iM
	}
	j0 = 1
	Fn255(m, T, er, 2, j0, j0)
	a = m.M
	zW = *(*int32)(unsafe.Add(a, uint32(T)+8))
	es = zW
iM:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = es + 2
	zX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	zY = 8250
	*(*uint16)(unsafe.Add(a, uint32(zX+es))) = uint16(zY)
	zZ = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if zZ != 0 {
		goto iN
	}
	j1 = -1
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = j1
	z0 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	z1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	z2 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Fn622(m, cp, z0, z1, T, z2)
	a = m.M
	z3 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = z3 + 1
	z4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if z4 != j1 {
		goto br
	}
	z5 = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+24)) = uint8(z5)
br:
	z7 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if z7 == -1 {
		goto iG
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z8
	P5 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P5
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if z9 < 1 {
		goto bp
	}
	Aa = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.Env.Free(m, Aa)
	a = m.M
	goto bp
iN:
	z6 = m.G1
	Fn768(m, z6+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iL:
	j2 = m.G1
	Fn296(m, j2+211340, 40, j2+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn644(m, b+248, cq)
	a = m.M
	AB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if AB != 0 {
		goto dK
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+252))
	AC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn732(m, b+248, l3, AC)
	a = m.M
	tY = *(*int64)(unsafe.Add(a, uint32(b)+252))
	kl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if kl == -1 {
		goto iO
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = tY
	*(*int32)(unsafe.Add(a, uint32(l0))) = kl
	km = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < km {
		goto a
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kn
	if kn != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
fS:
	*(*int32)(unsafe.Add(a, uint32(ew))) = -1
	goto aO
fT:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 40
	kj = m.G1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kj + 54873
	Ay = m.G2
	kk = 8
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = base.I64_extend_i32_u(Ay+kk)<<32 | base.I64_extend_i32_u(aM)
	Fn214(m, ew, kj+3861, aM+kk)
	a = m.M
	goto aO
fU:
	ki = l4 + 212
	goto fV
fW:
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	goto a
iO:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = tY
	AD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	AE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ex {
		kp = ex
		goto iP
	}
	ko = ex + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ko
	kp = ko
iP:
	ey = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ey == 0 {
		gM = kp
		goto ao
	}
	kq = b + 248 | 4
	V = b + 256
	kr = 0
	ez = kr
	ks = kr
iQ:
	AF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(AF+ez)))
	kt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kt {
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = kt + 1
iR:
	Fn645(m, b+248, J)
	a = m.M
	AG = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if AG == 1 {
		P8 = *(*int64)(unsafe.Add(a, uint32(V)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = P8
		P9 = *(*int64)(unsafe.Add(a, uint32(V)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = P9
		Qa = *(*int64)(unsafe.Add(a, uint32(V)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = Qa
		Qb = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = Qb
		Fn623(m, b+392, b+432)
		a = m.M
		Qc = *(*int64)(unsafe.Add(a, uint32(b)+392))
		AH = *(*int32)(unsafe.Add(a, uint32(b)+400))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = AH
		*(*int64)(unsafe.Add(a, uint32(l0))) = Qc
		goto o
	}
	AI = *(*int32)(unsafe.Add(a, uint32(b)+256))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AI
	AJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	AK = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Fn545(m, b+248, AJ, AK, b+184, l4)
	a = m.M
	AL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if AL != 1 {
		goto iS
	}
	Qd = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Qd
	Qe = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Qe
	Qf = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Qf
	Qg = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Qg
	Fn623(m, b+392, b+432)
	a = m.M
	Qh = *(*int64)(unsafe.Add(a, uint32(b)+392))
	AM = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = AM
	*(*int64)(unsafe.Add(a, uint32(l0))) = Qh
iT:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kA = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < kA {
		goto bs
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = kB
	if kB != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
bs:
	kC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kC {
		goto o
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kD
	if kD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto o
bt:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kE = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < kE {
		goto bu
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = kF
	if kF != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
bu:
	kG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kG {
		goto bv
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kH
	if kH != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bv:
	kI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kI {
		goto bw
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kJ
	if kJ != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bw:
	kK = ks + 1
	kL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(ey) < uint32(kL) {
		goto iU
	}
	kM = kL
iV:
	if uint32(kM) <= uint32(kK) {
		goto dM
	}
	ez = ez + 4
	ks = kK
	goto iQ
iW:
	Bi = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if Bi < 1 {
		goto iX
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(b)+220))
	m.Env.Free(m, Bj)
	a = m.M
iX:
	Fn367(m, b+392)
	a = m.M
	goto bt
iS:
	AN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if AN != 1 {
		goto bt
	}
	AO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Qi = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	AP = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = AP
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = AO
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Qi
	AQ = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = AQ + 44
	Fn546(m, b+248, AD+8, b+184, l4)
	a = m.M
	AR = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if AR != 1 {
		goto iY
	}
	Qj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Qj
	Qk = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Qk
	Ql = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Ql
	Qm = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Qm
	Fn623(m, b+64, b+432)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ku
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = tZ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ku
	*(*int64)(unsafe.Add(a, uint32(l0))) = tZ
bx:
	Fn367(m, b+392)
	a = m.M
	goto iT
iY:
	Qn = *(*int64)(unsafe.Add(a, uint32(kq)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Qn
	AS = *(*int32)(unsafe.Add(a, uint32(kq)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = AS
	AT = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if AT != 1 {
		kv = AE
		goto iZ
	}
	AU = m.G1
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(AU)+uint32(_consts[91]))))
	if AV == 3 {
		goto i0
	}
	Fn406(m)
	a = m.M
i0:
	AW = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[92])))
	kv = AX
iZ:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kv + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 48
	cr = b + 432
	eA = b + 200
	kw = b + 216
	aO = b + 248
	AY = *(*int32)(unsafe.Add(a, uint32(kw)+4))
	AZ = *(*int32)(unsafe.Add(a, uint32(kw)+8))
	Fn774(m, cr, eA, AY, AZ)
	a = m.M
	A0 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if A0 != -1 {
		goto by
	}
	A1 = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if A1 == 1 {
		goto i1
	}
	W = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	A2 = *(*int32)(unsafe.Add(a, uint32(W)))
	eB = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if 1 < uint32(A2-eB) {
		eC = eB
		goto i2
	}
	kx = 1
	Fn255(m, W, eB, 2, kx, kx)
	a = m.M
	A3 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eC = A3
i2:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = eC + 2
	A4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	A5 = 8250
	*(*uint16)(unsafe.Add(a, uint32(A4+eC))) = uint16(A5)
	A6 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if A6 != 0 {
		goto i3
	}
	ky = -1
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = ky
	A7 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	A8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	A9 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Fn622(m, cr, A7, A8, W, A9)
	a = m.M
	Ba = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = Ba + 1
	Bb = *(*int32)(unsafe.Add(a, uint32(cr)))
	if Bb != ky {
		goto by
	}
	Bc = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+24)) = uint8(Bc)
by:
	Be = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if Be == -1 {
		goto iW
	}
	Bf = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Bf
	Qo = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Qo
	Bg = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if Bg < 1 {
		goto bx
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	m.Env.Free(m, Bh)
	a = m.M
	goto bx
i3:
	Bd = m.G1
	Fn768(m, Bd+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i1:
	kz = m.G1
	Fn296(m, kz+211340, 40, kz+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iU:
	kM = ey
	goto iV
fR:
	o = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if o == 0 {
		goto i4
	}
	Fn644(m, b+248, o)
	a = m.M
	Bm = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Bm == 0 {
		goto i5
	}
	Qu = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Qu
	Qv = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Qv
	Qw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Qw
	Qx = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Qx
	Fn623(m, b+392, b+432)
	a = m.M
	Qy = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Bn = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Bn
	*(*int64)(unsafe.Add(a, uint32(l0))) = Qy
	kN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kN {
		goto a
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kO
	if kO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
i5:
	e = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn732(m, b+248, l3, Bx)
	a = m.M
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+252))
	kT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if kT == -1 {
		goto i6
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = t0
	*(*int32)(unsafe.Add(a, uint32(l0))) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kU {
		goto bz
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kV
	if kV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bz:
	kW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kW {
		goto a
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kX
	if kX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
i4:
	eF = b + 248
	Bo = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Bp = *(*int32)(unsafe.Add(a, uint32(c+12)))
	kP = *(*int32)(unsafe.Add(a, uint32(l2)))
	Bq = m.G0
	aP = Bq - 16
	m.G0 = aP
	Br = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Bs = m.G15
	if kP == Bs {
		goto i7
	}
	Bt = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Bt&255 != 0 {
		goto i8
	}
	if Br != 0 {
		goto i9
	}
	kQ = 0
ja:
	Fn594(m, l4+144, kQ, Bo, Bp, kP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF))) = -1
bA:
	m.G0 = aP + 16
	Bv = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Bv == -1 {
		goto jb
	}
	Bw = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Bw
	Qz = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Qz
	goto a
i7:
	*(*int32)(unsafe.Add(a, uint32(eF))) = -1
	goto bA
i8:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = 40
	kR = m.G1
	*(*int32)(unsafe.Add(a, uint32(aP))) = kR + 54873
	Bu = m.G2
	kS = 8
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = base.I64_extend_i32_u(Bu+kS)<<32 | base.I64_extend_i32_u(aP)
	Fn214(m, eF, kR+3861, aP+kS)
	a = m.M
	goto bA
i9:
	kQ = l4 + 212
	goto ja
jb:
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	goto a
i6:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t0
	By = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Bz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eG {
		kZ = eG
		goto jc
	}
	kY = eG + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = kY
	kZ = kY
jc:
	eH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eH == 0 {
		gJ = kZ
		goto ar
	}
	k0 = b + 248 | 4
	X = b + 256
	k1 = 0
	eI = k1
	k2 = k1
jd:
	BA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(BA+eI)))
	k3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < k3 {
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = k3 + 1
je:
	Fn645(m, b+248, K)
	a = m.M
	BB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if BB == 1 {
		QA = *(*int64)(unsafe.Add(a, uint32(X)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = QA
		QB = *(*int64)(unsafe.Add(a, uint32(X)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = QB
		QC = *(*int64)(unsafe.Add(a, uint32(X)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = QC
		QD = *(*int64)(unsafe.Add(a, uint32(X)))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = QD
		Fn623(m, b+392, b+432)
		a = m.M
		QE = *(*int64)(unsafe.Add(a, uint32(b)+392))
		BC = *(*int32)(unsafe.Add(a, uint32(b)+400))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = BC
		*(*int64)(unsafe.Add(a, uint32(l0))) = QE
		goto p
	}
	BD = *(*int32)(unsafe.Add(a, uint32(b)+256))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = BD
	BE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	BF = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Fn545(m, b+248, BE, BF, b+184, l4)
	a = m.M
	BG = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if BG != 1 {
		goto jf
	}
	QF = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = QF
	QG = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = QG
	QH = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = QH
	QI = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = QI
	Fn623(m, b+392, b+432)
	a = m.M
	QJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	BH = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = BH
	*(*int64)(unsafe.Add(a, uint32(l0))) = QJ
jg:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	la = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < la {
		goto bB
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = lb
	if lb != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bB:
	lc = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < lc {
		goto p
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ld
	if ld != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto p
bC:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	le = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < le {
		goto bD
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = lf
	if lf != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
bD:
	lg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < lg {
		goto bE
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lh
	if lh != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bE:
	li = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < li {
		goto bF
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lj
	if lj != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bF:
	lk = k2 + 1
	ll = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(eH) < uint32(ll) {
		goto jh
	}
	lm = ll
ji:
	if uint32(lm) <= uint32(lk) {
		goto dO
	}
	eI = eI + 4
	k2 = lk
	goto jd
jj:
	Cd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if Cd < 1 {
		goto jk
	}
	Ce = *(*int32)(unsafe.Add(a, uint32(b)+220))
	m.Env.Free(m, Ce)
	a = m.M
jk:
	Fn367(m, b+392)
	a = m.M
	goto bC
jf:
	BI = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if BI != 1 {
		goto bC
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	QK = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	BK = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = BK
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = BJ
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = QK
	BL = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = BL + 44
	Fn546(m, b+248, By+8, b+184, l4)
	a = m.M
	BM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if BM != 1 {
		goto jl
	}
	QL = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = QL
	QM = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = QM
	QN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = QN
	QO = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = QO
	Fn623(m, b+64, b+432)
	a = m.M
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = k4
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k4
	*(*int64)(unsafe.Add(a, uint32(l0))) = t1
bG:
	Fn367(m, b+392)
	a = m.M
	goto jg
jl:
	QP = *(*int64)(unsafe.Add(a, uint32(k0)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = QP
	BN = *(*int32)(unsafe.Add(a, uint32(k0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = BN
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if BO != 1 {
		k5 = Bz
		goto jm
	}
	BP = m.G1
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(BP)+uint32(_consts[91]))))
	if BQ == 3 {
		goto jn
	}
	Fn406(m)
	a = m.M
jn:
	BR = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[92])))
	k5 = BS
jm:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = k5 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 48
	cs = b + 432
	eJ = b + 200
	k6 = b + 216
	aR = b + 248
	BT = *(*int32)(unsafe.Add(a, uint32(k6)+4))
	BU = *(*int32)(unsafe.Add(a, uint32(k6)+8))
	Fn774(m, cs, eJ, BT, BU)
	a = m.M
	BV = *(*int32)(unsafe.Add(a, uint32(cs)))
	if BV != -1 {
		goto bH
	}
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	if BW == 1 {
		goto jo
	}
	Y = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	BX = *(*int32)(unsafe.Add(a, uint32(Y)))
	eK = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if 1 < uint32(BX-eK) {
		eL = eK
		goto jp
	}
	k7 = 1
	Fn255(m, Y, eK, 2, k7, k7)
	a = m.M
	BY = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eL = BY
jp:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = eL + 2
	BZ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	B0 = 8250
	*(*uint16)(unsafe.Add(a, uint32(BZ+eL))) = uint16(B0)
	B1 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if B1 != 0 {
		goto jq
	}
	k8 = -1
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = k8
	B2 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	B3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	B4 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	Fn622(m, cs, B2, B3, Y, B4)
	a = m.M
	B5 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = B5 + 1
	B6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if B6 != k8 {
		goto bH
	}
	B7 = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+24)) = uint8(B7)
bH:
	B9 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if B9 == -1 {
		goto jj
	}
	Ca = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ca
	QQ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = QQ
	Cb = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if Cb < 1 {
		goto bG
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(b)+220))
	m.Env.Free(m, Cc)
	a = m.M
	goto bG
jq:
	B8 = m.G1
	Fn768(m, B8+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jo:
	k9 = m.G1
	Fn296(m, k9+211340, 40, k9+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jh:
	lm = eH
	goto ji
fQ:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct == 0 {
		goto jr
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(ct)))
	Ci = *(*int32)(unsafe.Add(a, uint32(Ch)+8))
	Fn732(m, b+248, l3, Ci)
	a = m.M
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+252))
	ln = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ln != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = t2
		*(*int32)(unsafe.Add(a, uint32(l0))) = ln
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t2
	Cs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Ct = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eP = *(*int32)(unsafe.Add(a, uint32(ct)))
	ls = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < ls {
		bT = eP
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = ls + 1
	Cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	bT = Cu
js:
	eQ = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	Cv = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if eQ != Cv {
		goto bI
	}
	lt = b + 248 | 4
	cu = b + 256
	lu = bT
jt:
	Cw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Cw == -1 {
		goto fL
	}
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eR
	Cx = m.Env.PyDict_Next(m, lu, b+68, b+432, b+248)
	a = m.M
	if Cx == eR {
		goto ju
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Cy + -1
	L = *(*int32)(unsafe.Add(a, uint32(b)+432))
	lv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lv {
		goto jv
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = lv + 1
jv:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	lw = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < lw {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = lw + 1
jw:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eS
	Cz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	CA = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Fn545(m, b+248, Cz, CA, b+196, l4)
	a = m.M
	CB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if CB == 0 {
		goto jx
	}
	QX = *(*int64)(unsafe.Add(a, uint32(cu)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = QX
	QY = *(*int64)(unsafe.Add(a, uint32(cu)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = QY
	QZ = *(*int64)(unsafe.Add(a, uint32(cu)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = QZ
	Q0 = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Q0
	Fn623(m, b+392, b+432)
	a = m.M
	Q1 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	CC = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = CC
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q1
jy:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	lF = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < lF {
		goto bJ
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = lG
	if lG != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
bJ:
	lH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lH {
		goto bK
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lI
	if lI != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bK:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	lJ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < lJ {
		goto a
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = lK
	if lK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
	goto a
jr:
	eO = b + 248
	Cj = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Ck = *(*int32)(unsafe.Add(a, uint32(c+12)))
	lo = *(*int32)(unsafe.Add(a, uint32(l2)))
	Cl = m.G0
	aS = Cl - 16
	m.G0 = aS
	Cm = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Cn = m.G15
	if lo == Cn {
		goto jz
	}
	Co = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Co&255 != 0 {
		goto jA
	}
	if Cm != 0 {
		goto jB
	}
	lp = 0
jC:
	Fn594(m, l4+144, lp, Cj, Ck, lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eO))) = -1
bL:
	m.G0 = aS + 16
	Cq = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Cq == -1 {
		goto jD
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Cr
	QW = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = QW
	goto a
jz:
	*(*int32)(unsafe.Add(a, uint32(eO))) = -1
	goto bL
jA:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 40
	lq = m.G1
	*(*int32)(unsafe.Add(a, uint32(aS))) = lq + 54873
	Cp = m.G2
	lr = 8
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = base.I64_extend_i32_u(Cp+lr)<<32 | base.I64_extend_i32_u(aS)
	Fn214(m, eO, lq+3861, aS+lr)
	a = m.M
	goto bL
jB:
	lp = l4 + 212
	goto jC
jD:
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	goto a
bI:
	lQ = m.G1
	Dc = m.G0
	aa = Dc - 32
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = lQ + 50908
	Dd = 1
	*(*uint16)(unsafe.Add(a, uint32(aa)+28)) = uint16(Dd)
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = lQ + 495620
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = aa + 12
	Fn2772(m, aa+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jE:
	goto bI
bM:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	lL = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < lL {
		goto bN
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = lM
	if lM != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
bN:
	lN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lN {
		goto bO
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lO
	if lO != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bO:
	Da = *(*int32)(unsafe.Add(a, uint32(b)+72))
	lP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Db = *(*int32)(unsafe.Add(a, uint32(lP)+8))
	if Da == Db {
		lu = lP
		goto jt
	}
	goto jE
jF:
	C8 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if C8 < 1 {
		goto jG
	}
	C9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.Env.Free(m, C9)
	a = m.M
jG:
	Fn367(m, b+392)
	a = m.M
	goto bM
jx:
	CD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if CD != 1 {
		goto bM
	}
	CE = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Q3 = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	CF = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = CF
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = CE
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Q3
	CG = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = CG + 44
	Fn546(m, b+248, Cs+8, b+196, l4)
	a = m.M
	CH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if CH != 1 {
		goto jH
	}
	Q4 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q4
	Q5 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Q5
	Q6 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q6
	Q7 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Q7
	Fn623(m, b+232, b+432)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = lz
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = lz
	*(*int64)(unsafe.Add(a, uint32(l0))) = t3
bP:
	Fn367(m, b+392)
	a = m.M
	goto jy
ju:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	lx = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < lx {
		goto bQ
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = ly
	if ly != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
bQ:
	Q2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q2
	Fn733(m, l0, b+248)
	a = m.M
	goto a
jH:
	Q8 = *(*int64)(unsafe.Add(a, uint32(lt)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q8
	CI = *(*int32)(unsafe.Add(a, uint32(lt)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = CI
	CJ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if CJ != 1 {
		lA = Ct
		goto jI
	}
	CK = m.G1
	CL = int32(*(*uint8)(unsafe.Add(a, uint32(CK)+uint32(_consts[91]))))
	if CL == 3 {
		goto jJ
	}
	Fn406(m)
	a = m.M
jJ:
	CM = m.G1
	CN = *(*int32)(unsafe.Add(a, uint32(CM)+uint32(_consts[92])))
	lA = CN
jI:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = lA + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 184
	cv = b + 432
	eU = b + 48
	lB = b + 200
	aT = b + 248
	CO = *(*int32)(unsafe.Add(a, uint32(lB)+4))
	CP = *(*int32)(unsafe.Add(a, uint32(lB)+8))
	Fn774(m, cv, eU, CO, CP)
	a = m.M
	CQ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if CQ != -1 {
		goto bR
	}
	CR = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	if CR == 1 {
		goto jK
	}
	Z = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	CS = *(*int32)(unsafe.Add(a, uint32(Z)))
	eV = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if 1 < uint32(CS-eV) {
		eW = eV
		goto jL
	}
	lC = 1
	Fn255(m, Z, eV, 2, lC, lC)
	a = m.M
	CT = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eW = CT
jL:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = eW + 2
	CU = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	CV = 8250
	*(*uint16)(unsafe.Add(a, uint32(CU+eW))) = uint16(CV)
	CW = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if CW != 0 {
		goto jM
	}
	lD = -1
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = lD
	CX = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	CY = *(*int32)(unsafe.Add(a, uint32(aT)))
	CZ = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	Fn622(m, cv, CX, CY, Z, CZ)
	a = m.M
	C0 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = C0 + 1
	C1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if C1 != lD {
		goto bR
	}
	C2 = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+24)) = uint8(C2)
bR:
	C4 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if C4 == -1 {
		goto jF
	}
	C5 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C5
	Q9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q9
	C6 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if C6 < 1 {
		goto bP
	}
	C7 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.Env.Free(m, C7)
	a = m.M
	goto bP
jM:
	C3 = m.G1
	Fn768(m, C3+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jK:
	lE = m.G1
	Fn296(m, lE+211340, 40, lE+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jN:
	D5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+464))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	D7 = *(*int32)(unsafe.Add(a, uint32(b)+456))
	D8 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	D9 = m.G15
	if bV == D9 {
		goto K
	}
	Ea = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Ea != 0 {
		goto jO
	}
	if D8 != 0 {
		goto jP
	}
	ms = 0
jQ:
	Fn594(m, l4+144, ms, D6, D5, bV)
	a = m.M
	goto K
bS:
	DY = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	DZ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+192)))
	Fn586(m, b+248, DY, bW, mm, DZ)
	a = m.M
	D0 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if D0 == 0 {
		goto jR
	}
	RL = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = RL
	RM = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = RM
	RN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = RN
	RO = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = RO
	Fn626(m, b+64, b+392)
	a = m.M
	goto b
bT:
	RD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = RD
	RE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = RE
	RF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = RF
	RG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = RG
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 1
	ab = b + 440
	DR = m.G4
	bk = *(*int32)(unsafe.Add(a, uint32(DR)))
	me = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < me {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = me + 1
jS:
	DS = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+28)))
	if DS == 3 {
		goto jT
	}
	DT = Fn615(m, ab)
	a = m.M
	mf = DT
jU:
	DW = *(*int32)(unsafe.Add(a, uint32(mf)))
	bl = *(*int32)(unsafe.Add(a, uint32(DW)+4))
	mg = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mg {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = mg + 1
jV:
	DX = m.Env.PyErr_GivenExceptionMatches(m, bl, bk)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mi {
		goto bU
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = mj
	if mj != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bU:
	mk = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mk {
		goto bV
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ml
	if ml != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bV:
	if DX != 0 {
		goto jN
	}
	RH = *(*int64)(unsafe.Add(a, uint32(ab)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = RH
	RI = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = RI
	RJ = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = RJ
	RK = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = RK
	Fn626(m, b+64, b+248)
	a = m.M
	goto b
jW:
	Fn189(m, b+392)
	a = m.M
	goto bT
fP:
	DE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+433)))
	if DE != 0 {
		goto jX
	}
	DF = m.G15
	if e0 == DF {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 40
	lZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lZ + 54873
	DG = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(DG+8)<<32 | base.I64_extend_i32_u(b+232)
	Fn214(m, b+248, lZ+3861, b+392)
	a = m.M
	DH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if DH == -1 {
		goto bW
	}
	DI = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = DI
	Rv = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Rv
	goto b
fO:
	e2 = m.G1
	Rp = *(*int64)(unsafe.Add(a, uint32(e2)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = Rp
	DA = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 479
	if DA != 2 {
		goto jY
	}
	lX = e2 + 501596
jZ:
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	DD = *(*int32)(unsafe.Add(a, uint32(lX)))
	lY = m.Env.PyObject_GetAttr(m, bV, DD)
	a = m.M
	if lY != 0 {
		bW = bV
		mm = lY
		goto bS
	}
	Fn286(m, b+248)
	a = m.M
	Rq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if Rq != 1 {
		goto jW
	}
	Rr = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Rr
	Rs = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Rs
	Rt = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Rt
	Ru = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Ru
	goto bT
fN:
	Dh = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cw = *(*int32)(unsafe.Add(a, uint32(l2)))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Fn584(m, b+432, Dh, cw, lS)
	a = m.M
	Di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+432)))
	if Di == 1 {
		Re = *(*int64)(unsafe.Add(a, uint32(b)+464))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = Re
		Rf = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = Rf
		Rg = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = Rg
		Rh = *(*int64)(unsafe.Add(a, uint32(b)+440))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = Rh
		Fn626(m, b+64, b+248)
		a = m.M
		goto b
	}
	Dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+433)))
	if Dj != 0 {
		goto j0
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Dl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Dm = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Dn = m.G15
	if cw == Dn {
		goto F
	}
	if lS&255 != 0 {
		goto j1
	}
	if Dm != 0 {
		goto j2
	}
	lT = 0
j3:
	Fn594(m, l4+144, lT, Dl, Dk, cw)
	a = m.M
	goto F
j0:
	e1 = m.G1
	Rj = *(*int64)(unsafe.Add(a, uint32(e1)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = Rj
	Dr = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 479
	if Dr != 2 {
		goto j4
	}
	cx = e1 + 503260
j5:
	cy = *(*int32)(unsafe.Add(a, uint32(l2)))
	Du = *(*int32)(unsafe.Add(a, uint32(cx)))
	bU = m.Env.PyObject_GetAttr(m, cy, Du)
	a = m.M
	if bU != 0 {
		goto j6
	}
	Fn286(m, b+248)
	a = m.M
	Rk = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if Rk != 1 {
		goto j7
	}
	Rl = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Rl
	Rm = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Rm
	Rn = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Rn
	Ro = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Ro
j8:
	Fn626(m, b+64, b+392)
	a = m.M
	goto b
j1:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 40
	lU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lU + 54873
	Do = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(Do+8)<<32 | base.I64_extend_i32_u(b+232)
	Fn214(m, b+248, lU+3861, b+392)
	a = m.M
	Dp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Dp == -1 {
		goto F
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Dq
	Ri = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Ri
	goto b
j2:
	lT = l4 + 212
	goto j3
j4:
	Ds = m.G1
	Dt = Fn272(m, Ds+503256, b+248)
	a = m.M
	cx = Dt
	goto j5
j6:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bU
	Dv = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Dv == 0 {
		goto av
	}
	lV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Dw = int32(*(*uint8)(unsafe.Add(a, uint32(lV)+8)))
	if 1 < uint32(Dw) {
		goto j9
	}
	Dx = int32(*(*uint8)(unsafe.Add(a, uint32(lV)+48)))
	if Dx != 0 {
		goto av
	}
j9:
	lW = m.G1
	Dy = int32(*(*uint8)(unsafe.Add(a, uint32(lW)+uint32(_consts[91]))))
	if Dy == 3 {
		gH = lW + 604704
		goto G
	}
	Dz = m.G1
	Fn406(m)
	a = m.M
	gH = Dz + 604704
	goto G
j7:
	Fn189(m, b+392)
	a = m.M
	goto j8
jY:
	DB = m.G1
	DC = Fn272(m, DB+501592, b+248)
	a = m.M
	lX = DC
	goto jZ
jX:
	e3 = m.G1
	Rx = *(*int64)(unsafe.Add(a, uint32(e3)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = Rx
	DN = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 479
	if DN != 2 {
		goto ka
	}
	mb = e3 + 501612
kb:
	mc = *(*int32)(unsafe.Add(a, uint32(l2)))
	DQ = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyObject_GetAttr(m, mc, DQ)
	a = m.M
	if md != 0 {
		bW = mc
		mm = md
		goto bS
	}
	Fn286(m, b+248)
	a = m.M
	Ry = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if Ry != 1 {
		goto kc
	}
	Rz = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Rz
	RA = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = RA
	RB = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = RB
	RC = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = RC
kd:
	Fn626(m, b+64, b+392)
	a = m.M
	goto b
bW:
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bj = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	l6 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < l6 {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = l6 + 1
ke:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bj
	DJ = Fn318(m, l5, l2, b+392)
	a = m.M
	l7 = DJ & 255
	if l7 != 39 {
		l8 = l7
		goto kf
	}
	DK = Fn319(m, l5, l2)
	a = m.M
	l8 = DK & 255
kf:
	l9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < l9 {
		goto bX
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ma
	if ma != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bX:
	Fn726(m, b+248, l8, l2, l3, l4)
	a = m.M
	DL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if DL != -1 {
		DM = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = DM
		Rw = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = Rw
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto b
ka:
	DO = m.G1
	DP = Fn272(m, DO+501608, b+248)
	a = m.M
	mb = DP
	goto kb
kc:
	Fn189(m, b+392)
	a = m.M
	goto kd
bY:
	mh = m.G1
	Fn296(m, mh+211340, 40, mh+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jT:
	DU = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if DU != 1 {
		goto bY
	}
	DV = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if DV != 0 {
		goto bY
	}
	mf = b + 464
	goto jU
jR:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cz
	mn = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < mn {
		goto kg
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = mn + 1
kg:
	D1 = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = bW
	D2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn622(m, b+248, D2+8, b+232, l3, l4)
	a = m.M
	D3 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if D3 == -1 {
		goto kh
	}
	D4 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D4
	RP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = RP
ki:
	cA = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = D1
	if cA == 0 {
		goto R
	}
	mo = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mo {
		goto R
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = mp
	if mp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
R:
	mq = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < mq {
		goto b
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = mr
	if mr != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	goto b
kh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto ki
jO:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 40
	mt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = mt + 54873
	Eb = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(Eb+8)<<32 | base.I64_extend_i32_u(b+232)
	Fn214(m, b+248, mt+3861, b+392)
	a = m.M
	Ec = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Ec == -1 {
		goto K
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ed
	RQ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = RQ
	goto J
jP:
	ms = l4 + 212
	goto jQ
fM:
	Eh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+433)))
	if Eh != 0 {
		goto kj
	}
	Ei = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Ej = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Ek = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	El = m.G15
	if N == El {
		goto L
	}
	Em = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Em != 0 {
		goto kk
	}
	if Ek != 0 {
		goto kl
	}
	mu = 0
km:
	Fn594(m, l4+144, mu, Ej, Ei, N)
	a = m.M
	goto L
kj:
	mw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < mw {
		goto kn
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = mw + 1
kn:
	mx = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = N
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Eq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if Eq != 2 {
		goto d7
	}
	Er = *(*int32)(unsafe.Add(a, uint32(c)+8))
	my = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Es = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(Es)
	Et = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = Et + 1
	Eu = *(*int32)(unsafe.Add(a, uint32(l3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Eu != e5 {
		e9 = e5
		goto bZ
	}
	cB = 1
	Ev = m.G0
	aU = Ev - 16
	m.G0 = aU
	e6 = cB + e5
	if uint32(cB) <= uint32(e6) {
		goto ko
	}
	mz = 0
	Fn257(m, mz, mz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 40
	mv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mv + 54873
	En = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(En+8)<<32 | base.I64_extend_i32_u(b+64)
	Fn214(m, b+248, mv+3861, b+392)
	a = m.M
	Eo = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Eo == -1 {
		goto L
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ep
	RV = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = RV
	goto d
kl:
	mu = l4 + 212
	goto km
bZ:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = e9 + 1
	EC = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ED = 123
	*(*uint8)(unsafe.Add(a, uint32(EC+e9))) = uint8(ED)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(l3)<<32 | 256
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 7
	fa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fa + 55263
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fa + 55250
	EE = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = b + 232
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b + 479
	if EE != 2 {
		goto kp
	}
	EF = m.G1
	cC = EF + 604600
kq:
	EJ = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if EJ == 0 {
		goto b0
	}
	EK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if EK&1 != 0 {
		goto b0
	}
	fb = k + 88
b1:
	mE = k + 16
	if my != 0 {
		goto kr
	}
	gG = 0
	goto ay
ks:
	EB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	e9 = EB
	goto bZ
ko:
	mA = *(*int32)(unsafe.Add(a, uint32(l3)))
	Ew = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	mB = 8
	mC = mA << 1
	if uint32(e6) < uint32(mC) {
		goto kt
	}
	e7 = e6
ku:
	if uint32(e7) < uint32(mB) {
		goto kv
	}
	e8 = e7
kw:
	Fn259(m, aU+4, mA, Ew, e8, cB, cB)
	a = m.M
	Ex = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if Ex != 1 {
		goto kx
	}
	Ey = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	Ez = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Fn257(m, Ey, Ez)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kt:
	e7 = mC
	goto ku
kv:
	e8 = mB
	goto kw
kx:
	EA = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = e8
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = EA
	m.G0 = aU + 16
	goto ks
kp:
	EG = m.G1
	Fn453(m, b+248, EG+604596, b+392)
	a = m.M
	EH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if EH != 0 {
		goto d6
	}
	EI = *(*int32)(unsafe.Add(a, uint32(b)+252))
	cC = EI
	goto kq
b0:
	mD = m.G1
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(mD)+uint32(_consts[91]))))
	if EL == 3 {
		fb = mD + 604704
		goto b1
	}
	EM = m.G1
	Fn406(m)
	a = m.M
	fb = EM + 604704
	goto b1
kr:
	ac = b + 392 | 4
	mF = k + 76
	mG = 0
	fc = Er
	O = mG
	mH = my << 2
	aV = mG
ky:
	g = *(*int32)(unsafe.Add(a, uint32(fc)))
	mI = m.Env.PyObject_GetAttr(m, N, g)
	a = m.M
	if mI != 0 {
		goto kz
	}
	Fn286(m, b+248)
	a = m.M
	RW = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if RW != 1 {
		goto kA
	}
	RX = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = RX
	RY = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = RY
	RZ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = RZ
	R0 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R0
kB:
	t4 = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t6
	mM = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mM
	ET = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = mM
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = t6
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = t5
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = t4
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ET
	Fn626(m, b+48, b+248)
	a = m.M
	goto e
j:
	nF = mH + -4
	if nF == 0 {
		gG = bo
		goto ay
	}
	fc = fc + 4
	O = bY
	mH = nF
	aV = bo
	goto ky
b2:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bY = nD
	bo = nE
	goto j
f:
	FL = m.G1
	FM = *(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[99])))
	if 0 < FM {
		goto kC
	}
	Fn224(m, t)
	a = m.M
S:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+196))
	nz = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < nz {
		goto b3
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = nA
	if nA != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
b3:
	nB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nB {
		bY = x
		bo = y
		goto j
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nC
	if nC != 0 {
		bY = x
		bo = y
		goto j
	}
	nD = x
	nE = y
	goto b2
kD:
	FH = m.G1
	FI = m.G0
	nw = 32
	ae = FI - nw
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = mQ
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cE
	FJ = m.G2
	t7 = base.I64_extend_i32_u(FJ+nw) << 32
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = t7 | base.I64_extend_i32_u(ae+8)
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = t7 | base.I64_extend_i32_u(ae+12)
	FK = m.G1
	Fn217(m, FK+1375, ae+16, FH+494544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kE:
	aW = mR + 1
	aX = aV + E1
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if m2 == 0 {
		goto kF
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fm = *(*int32)(unsafe.Add(a, uint32(b)+256))
	m3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= m3 {
		goto kG
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = m3 + 1
kG:
	m4 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = m4
	m5 = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = m5 + 54
	Se = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = Fl
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = Fm
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = m5 + 44
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Se
	Fn = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+32)))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+199)))
	Fo = *(*int32)(unsafe.Add(a, uint32(bn)))
	Fp = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Fp + 8
	m7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = m7
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 196
	if Fo != 0 {
		goto kH
	}
	m8 = 20
kI:
	if m6 == 2 {
		goto kJ
	}
	m9 = m6
kK:
	if m9&1 != 0 {
		goto kL
	}
	na = 20
kM:
	nb = bn + na
	Fq = *(*int32)(unsafe.Add(a, uint32(nb)+4))
	Fr = *(*int32)(unsafe.Add(a, uint32(nb)+8))
	Fn736(m, b+232, b+184, Fq, Fr)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if nc != -1 {
		nj = nc
		goto kN
	}
	nd = b + 232
	ne = b + 184
	aY = b + 248
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(ne))))
	if Fs == 1 {
		goto kO
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ne)+4))
	Ft = *(*int32)(unsafe.Add(a, uint32(ad)))
	fg = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if 1 < uint32(Ft-fg) {
		fh = fg
		goto kP
	}
	nf = 1
	Fn255(m, ad, fg, 2, nf, nf)
	a = m.M
	Fu = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fh = Fu
kP:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = fh + 2
	Fv = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	Fw = 8250
	*(*uint16)(unsafe.Add(a, uint32(Fv+fh))) = uint16(Fw)
	Fx = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if Fx != 0 {
		goto kQ
	}
	ng = -1
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = ng
	Fy = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	Fz = *(*int32)(unsafe.Add(a, uint32(aY)))
	FA = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Fn622(m, nd, Fy, Fz, ad, FA)
	a = m.M
	FB = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = FB + 1
	FC = *(*int32)(unsafe.Add(a, uint32(nd)))
	if FC != ng {
		goto kR
	}
	FD = 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+24)) = uint8(FD)
kR:
	ni = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ni == -1 {
		goto kS
	}
	nj = ni
kN:
	Sf = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = Sf
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nj
	Fn367(m, b+392)
	a = m.M
	Fn578(m, b+216)
	a = m.M
	goto q
kT:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = F
	E7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+108)))
	if E7 == 2 {
		goto kU
	}
	E8 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if E8 != 1 {
		t = F
		x = O
		y = aV
		goto f
	}
	E9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fa = m.G0
	h = Fa - 64
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b + 200
	Fb = m.G2
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(Fb+46)<<32 | base.I64_extend_i32_u(h+12)
	Fc = m.G1
	Fn214(m, h+52, Fc+30066, h+16)
	a = m.M
	Fd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(Fd)))
	mU = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < mU {
		mV = ff
		goto kV
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = mU + 1
	Fe = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)))
	mV = Ff
kV:
	Fg = *(*int32)(unsafe.Add(a, uint32(E9+4)))
	Fn775(m, h+32, Fg)
	a = m.M
	mW = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = mW
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = mW
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = mV
	Sc = *(*int64)(unsafe.Add(a, uint32(h)+52))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = Sc
	Fh = *(*int32)(unsafe.Add(a, uint32(h)+60))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Fh
	mX = h + 16
	Fn548(m, b+248, mX)
	a = m.M
	Fn422(m, mX)
	a = m.M
	m.G0 = h + 64
	Fn626(m, b+48, b+248)
	a = m.M
	goto q
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = mT
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mS
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = r
	E1 = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+33)))
	E2 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	E3 = *(*int32)(unsafe.Add(a, uint32(k+20)))
	E4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	E5 = *(*int32)(unsafe.Add(a, uint32(cC)))
	Fn574(m, b+248, E2, E3, b+192, E4, bn, l4, E5)
	a = m.M
	E6 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if E6 == 0 {
		goto kE
	}
	R8 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	R9 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = R9
	Sa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Sa
	Sb = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Sb
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R8
	Fn626(m, b+48, b+392)
	a = m.M
	goto q
b5:
	EU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	EV = int32(*(*uint8)(unsafe.Add(a, uint32(EU)+87)))
	if EV&16 != 0 {
		goto kW
	}
	EW = m.G6
	mN = *(*int32)(unsafe.Add(a, uint32(EW)))
	if 1073741823 < mN {
		goto kX
	}
	EX = m.G6
	*(*int32)(unsafe.Add(a, uint32(EX))) = mN + 1
kX:
	EY = m.G6
	Fn274(m, b+256, g, EY)
	a = m.M
kY:
	R4 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	R5 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = R5
	R6 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R6
	R7 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = R7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R4
	Fn626(m, b+48, b+392)
	a = m.M
	goto aA
kA:
	Fn189(m, b+392)
	a = m.M
	goto kB
kz:
	mJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mJ {
		goto kZ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = mJ + 1
kZ:
	EN = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = EN
	R1 = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R1
	R2 = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R2
	R3 = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R3
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mI
	EO = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if uint32(EO) <= uint32(O) {
		goto b5
	}
	EP = *(*int32)(unsafe.Add(a, uint32(mF)))
	bX = EP + O*36
	cD = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	if cD != g {
		goto b5
	}
	mK = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741824 <= mK {
		mL = cD
		goto k0
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = mK + 1
	EQ = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	mL = EQ
k0:
	ER = *(*int32)(unsafe.Add(a, uint32(bX)+28))
	ES = *(*int32)(unsafe.Add(a, uint32(bX)+24))
	r = mL
	bn = bX
	mR = O
	mS = ES
	mT = ER
	goto b4
k1:
	F = *(*int32)(unsafe.Add(a, uint32(b)+252))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+256))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+260))
	mP = Fn573(m, k+24, fd, fe)
	a = m.M
	if mP == 0 {
		goto kT
	}
	cE = *(*int32)(unsafe.Add(a, uint32(mP)))
	mQ = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if uint32(mQ) <= uint32(cE) {
		goto kD
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(mF)))
	r = F
	bn = E0 + cE*36
	mR = cE
	mS = fd
	mT = fe
	goto b4
kW:
	mO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mO {
		goto k2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = mO + 1
k2:
	Fn572(m, b+248, g)
	a = m.M
	EZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if EZ == 0 {
		goto k1
	}
	goto kY
kU:
	mY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741824 <= mY {
		goto k3
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = mY + 1
k3:
	mZ = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = mZ
	Fi = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = Fi + 54
	Fn735(m, b+248, mE, b+200, b+196, l4, cC, fb, b+184)
	a = m.M
	Fj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Fj != -1 {
		Fk = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = Fk
		Sd = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = Sd
		Fn578(m, b+392)
		a = m.M
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = mZ
	if cF == 0 {
		t = F
		x = O
		y = aV
		goto f
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < m0 {
		t = F
		x = O
		y = aV
		goto f
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = m1
	if m1 != 0 {
		t = F
		x = O
		y = aV
		goto f
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	t = F
	x = O
	y = aV
	goto f
kS:
	cG = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	cH = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	Sg = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = Sg
	if cH == 0 {
		goto T
	}
	nq = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < nq {
		goto T
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = nr
	if nr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
T:
	if cG == 0 {
		goto U
	}
	ns = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ns {
		goto U
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = nt
	if nt != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
U:
	cI = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = m4
	if cI == 0 {
		t = r
		x = aW
		y = aX
		goto f
	}
	nu = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < nu {
		t = r
		x = aW
		y = aX
		goto f
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = nv
	if nv != 0 {
		t = r
		x = aW
		y = aX
		goto f
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	t = r
	x = aW
	y = aX
	goto f
kF:
	FF = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[99])))
	if 0 < FG {
		goto k4
	}
	Fn224(m, r)
	a = m.M
V:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+196))
	nm = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < nm {
		goto b6
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = nn
	if nn != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
b6:
	no = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < no {
		bY = aW
		bo = aX
		goto j
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = np
	if np == 0 {
		nD = aW
		nE = aX
		goto b2
	}
	bY = aW
	bo = aX
	goto j
kH:
	m8 = m7
	goto kI
kJ:
	m9 = Fn
	goto kK
kL:
	na = m8
	goto kM
kQ:
	FE = m.G1
	Fn768(m, FE+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kO:
	nh = m.G1
	Fn296(m, nh+211340, 40, nh+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k4:
	nk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < nk {
		goto V
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = nl
	if nl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto V
kC:
	nx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nx {
		goto S
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ny
	if ny != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto S
fy:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ah == 0 {
		goto k5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ah
	F8 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	Fn729(m, b+248, l3, 1, F8)
	a = m.M
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+252))
	nN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if nN != -1 {
		fp = nN
		g4 = t9
		goto b7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t9
	Fn742(m, b+248, c+4, b+232, l4, b+64)
	a = m.M
	F9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if F9 != 1 {
		goto k6
	}
	Sq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Sq
	Sr = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Sr
	Ss = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Ss
	St = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = St
	Fn623(m, b+392, b+432)
	a = m.M
	Su = *(*int64)(unsafe.Add(a, uint32(b)+396))
	Ga = *(*int32)(unsafe.Add(a, uint32(b)+392))
	fp = Ga
	g4 = Su
b7:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g4
	*(*int32)(unsafe.Add(a, uint32(l0))) = fp
	nU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < nU {
		goto a
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = nV
	if nV != 0 {
		goto a
	}
k7:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto a
k6:
	nR = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if nR == -1 {
		goto k8
	}
	Sw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	fp = nR
	g4 = Sw
	goto b7
k5:
	fo = b + 248
	Gb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Gc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Gd = m.G0
	aZ = Gd - 16
	m.G0 = aZ
	Ge = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Gf = m.G15
	if fn == Gf {
		goto k9
	}
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Gg&255 != 0 {
		goto la
	}
	if Ge != 0 {
		goto lb
	}
	nO = 0
lc:
	Fn594(m, l4+144, nO, Gb, Gc, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fo))) = -1
b8:
	m.G0 = aZ + 16
	Gi = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Gi == -1 {
		goto ld
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Gj
	Sv = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Sv
	goto a
k9:
	*(*int32)(unsafe.Add(a, uint32(fo))) = -1
	goto b8
la:
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 40
	nP = m.G1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = nP + 54873
	Gh = m.G2
	nQ = 8
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = base.I64_extend_i32_u(Gh+nQ)<<32 | base.I64_extend_i32_u(aZ)
	Fn214(m, fo, nP+3861, aZ+nQ)
	a = m.M
	goto b8
lb:
	nO = l4 + 212
	goto lc
ld:
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	goto a
k8:
	Sx = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Sx
	Fn731(m, l0, b+248)
	a = m.M
	nS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < nS {
		goto a
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = nT
	if nT != 0 {
		goto a
	}
	goto k7
fw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto fx
fu:
	GF = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = GF
	SA = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = SA
	GG = m.G24
	n7 = *(*int32)(unsafe.Add(a, uint32(GG)))
	if 1073741823 < n7 {
		goto a
	}
	GH = m.G24
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(GH))) = n8
	if n8 != 0 {
		goto a
	}
	GI = m.G24
	m.Env.X_Py_Dealloc(m, GI)
	a = m.M
	goto a
aL:
	Fn394(m, b+432, cK)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(b)+436))
	GC = *(*int32)(unsafe.Add(a, uint32(b)+440))
	Fn743(m, b+248, l3, fs, GC)
	a = m.M
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if n6 == -1 {
		goto le
	}
	Sz = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Sz
	*(*int32)(unsafe.Add(a, uint32(l0))) = n6
	GD = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if GD == 0 {
		goto a
	}
	m.Env.Free(m, fs)
	a = m.M
	goto a
fq:
	*(*int32)(unsafe.Add(a, uint32(fr))) = -1
	goto aM
fr:
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = 40
	n2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a0))) = n2 + 54873
	Gx = m.G2
	n3 = 8
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = base.I64_extend_i32_u(Gx+n3)<<32 | base.I64_extend_i32_u(a0)
	Fn214(m, fr, n2+3861, a0+n3)
	a = m.M
	goto aM
fs:
	n1 = l4 + 212
	goto ft
le:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	GE = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if GE == 0 {
		goto a
	}
	m.Env.Free(m, fs)
	a = m.M
	goto a
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g5
	*(*int32)(unsafe.Add(a, uint32(l0))) = fu
	goto a
fo:
	G7 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G7
	SI = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = SI
	G8 = m.G16
	oh = *(*int32)(unsafe.Add(a, uint32(G8)))
	if 1073741823 < oh {
		goto a
	}
	G9 = m.G16
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(G9))) = oi
	if oi != 0 {
		goto a
	}
	Ha = m.G16
	m.Env.X_Py_Dealloc(m, Ha)
	a = m.M
	goto a
fi:
	GY = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	Fn729(m, b+248, l3, 1, GY)
	a = m.M
	ua = *(*int64)(unsafe.Add(a, uint32(b)+252))
	of = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if of != -1 {
		fu = of
		g5 = ua
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ua
	Fn744(m, b+248, c+4, l2, l4, b+64)
	a = m.M
	GZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if GZ != 1 {
		goto lf
	}
	SB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = SB
	SC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = SC
	SD = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = SD
	SE = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = SE
	Fn623(m, b+392, b+432)
	a = m.M
	SF = *(*int64)(unsafe.Add(a, uint32(b)+396))
	G3 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	fu = G3
	g5 = SF
	goto W
fk:
	*(*int32)(unsafe.Add(a, uint32(ft))) = -1
	goto aK
fl:
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = 40
	ob = m.G1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ob + 54873
	GT = m.G2
	oc = 8
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = base.I64_extend_i32_u(GT+oc)<<32 | base.I64_extend_i32_u(a1)
	Fn214(m, ft, ob+3861, a1+oc)
	a = m.M
	goto aK
fm:
	oa = l4 + 212
	goto fn
lf:
	og = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if og != -1 {
		SG = *(*int64)(unsafe.Add(a, uint32(b)+256))
		fu = og
		g5 = SG
		goto W
	}
	SH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = SH
	Fn731(m, l0, b+248)
	a = m.M
	goto a
N:
	Hn = m.G1
	Ho = m.G1
	Fn296(m, Ho+76355, 43, Hn+494672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lg:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ff:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e6:
	Hl = m.G1
	Hm = m.G1
	Fn217(m, Hm+69374, 41, Hl+502176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e7:
	oj = bq + 1
	goto e8
fe:
	Hj = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Fn622(m, l0, Hj+8, l2, l3, l4)
	a = m.M
	os = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	Hk = os - base.B2i32(os != 0)
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(Hk)
	Fn417(m, l4, ok, on)
	a = m.M
	goto fh
fb:
	fx = m.Env.Malloc(m, int32(8))
	a = m.M
	if fx == 0 {
		goto lg
	}
	Hg = m.G1
	*(*int32)(unsafe.Add(a, uint32(fx))) = Hg + 43110
	fy = fx
	oq = 41
	goto fg
e9:
	om = 0
	goto fa
fc:
	fv = oo
	goto fd
eZ:
	cO = m.G1
	Hy = m.G0
	br = Hy - 16
	m.G0 = br
	SL = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(br)+4)) = SL
	Hz = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(br))) = br + 15
	if Hz != 2 {
		goto lh
	}
	ox = cO + 511180
li:
	m.G0 = br + 16
	HB = *(*int32)(unsafe.Add(a, uint32(ox)))
	Fn389(m, b+248, cN, HB)
	a = m.M
	HC = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if HC != 0 {
		goto lj
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cP
	oy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oy == 0 {
		goto lk
	}
	Fn724(m, l0, oy+8, b+64, l3, l4)
	a = m.M
ll:
	oz = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < oz {
		goto a
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = oA
	if oA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	goto a
e0:
	*(*int32)(unsafe.Add(a, uint32(fz))) = -1
	goto aJ
e1:
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = 40
	ov = m.G1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ov + 54873
	Hv = m.G2
	ow = 8
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = base.I64_extend_i32_u(Hv+ow)<<32 | base.I64_extend_i32_u(a2)
	Fn214(m, fz, ov+3861, a2+ow)
	a = m.M
	goto aJ
e2:
	ou = l4 + 212
	goto e3
e4:
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	goto a
lh:
	HA = Fn272(m, cO+511176, br)
	a = m.M
	ox = HA
	goto li
lj:
	SM = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = SM
	SN = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = SN
	SO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = SO
	SP = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = SP
	Fn623(m, b+392, b+432)
	a = m.M
	SQ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	HD = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = HD
	*(*int64)(unsafe.Add(a, uint32(l0))) = SQ
	goto a
lk:
	Fn721(m, l0, b+64, l3, l4)
	a = m.M
	goto ll
eX:
	Fn194(m, 1, 38)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lm:
	SY = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = SY
	SZ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = SZ
	S0 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S0
	S1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = S1
	Fn623(m, b+248, b+432)
	a = m.M
	S2 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	HR = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = HR
	*(*int64)(unsafe.Add(a, uint32(l0))) = S2
	goto a
eT:
	HK = m.G1
	Fn453(m, b+248, HK+604596, b+432)
	a = m.M
	HL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if HL != 0 {
		goto lm
	}
	HM = *(*int32)(unsafe.Add(a, uint32(b)+252))
	oC = HM
	goto eU
eW:
	Fn724(m, l0, oD+8, l2, l3, l4)
	a = m.M
	goto a
eS:
	HU = *(*int32)(unsafe.Add(a, uint32(b)+256))
	switch HU {
	default:
	case 1:
		goto ln
	case 2:
		goto lo
	case 3:
		goto lp
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	HV = m.G0
	ai = HV - 48
	m.G0 = ai
	ub = g6 >> 63
	g7 = g6 ^ ub - ub
	if uint64(g7) < 10000 {
		fD = 20
		dB = g7
		goto lq
	}
	fC = 20
	dA = g7
lr:
	oF = ai + 8 + fC
	oG = -4
	HW = m.G1
	oH = HW + 489912
	uc = 10000
	g8 = base.I64_div_u_s(dA, uc)
	oI = base.I32_wrap_i64(dA - g8*uc)
	oJ = 65535
	oK = 100
	oL = base.I32_div_u_s(oI&oJ, oK)
	oM = 1
	HX = int32(*(*uint16)(unsafe.Add(a, uint32(oH+oL<<(uint(oM)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(oF+oG))) = uint16(HX)
	HY = int32(*(*uint16)(unsafe.Add(a, uint32(oH+(oI-oL*oK)&oJ<<(uint(oM)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(oF+-2))) = uint16(HY)
	oN = fC + oG
	if 99999999 < uint64(dA) {
		fC = oN
		dA = g8
		goto lr
	}
	fD = oN
	dB = g8
lq:
	if 99 < uint64(dB) {
		goto ls
	}
	fE = fD
	cQ = base.I32_wrap_i64(dB)
lt:
	if uint32(cQ) < 10 {
		goto lu
	}
	oT = fE + -2
	H1 = m.G1
	H2 = int32(*(*uint16)(unsafe.Add(a, uint32(H1+489912+cQ<<1))))
	*(*uint16)(unsafe.Add(a, uint32(ai+8+oT))) = uint16(H2)
	fF = oT
lv:
	if -1 < g6 {
		cR = fF
		goto lw
	}
	oV = fF + -1
	H4 = 45
	*(*uint8)(unsafe.Add(a, uint32(ai+8+oV))) = uint8(H4)
	cR = oV
lw:
	b1 = 20 - cR
	H5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	cS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(b1) <= uint32(H5-cS) {
		goto lx
	}
	oW = 1
	Fn255(m, l3, cS, b1, oW, oW)
	a = m.M
	H6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cT = H6
ly:
	if b1 == 0 {
		fG = cT
		goto b9
	}
	H7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, H7+cT, ai+8+cR, b1)
	fG = cT
b9:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fG + b1
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = ai + 48
	goto a
lp:
	fH = b + 248
	Ia = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Ib = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Ic = m.G0
	a4 = Ic - 16
	m.G0 = a4
	Id = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Ie = m.G15
	if fB == Ie {
		goto lz
	}
	If = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if If&255 != 0 {
		goto lA
	}
	if Id != 0 {
		goto lB
	}
	o0 = 0
lC:
	Fn594(m, l4+144, o0, Ia, Ib, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fH))) = -1
ca:
	m.G0 = a4 + 16
	Ih = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Ih == -1 {
		goto lD
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ii
	S9 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S9
	goto a
lo:
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	goto a
ln:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn426(m, b+248, cU)
	a = m.M
	H8 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	oX = *(*int32)(unsafe.Add(a, uint32(b)+252))
	H9 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn745(m, l0, l3, oX, H9)
	a = m.M
	if H8 < 1 {
		goto lE
	}
	m.Env.Free(m, oX)
	a = m.M
lE:
	oY = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < oY {
		goto a
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = oZ
	if oZ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	goto a
ls:
	oO = fD + -2
	HZ = m.G1
	oP = base.I32_wrap_i64(dB)
	oQ = 65535
	oR = 100
	oS = base.I32_div_u_s(oP&oQ, oR)
	H0 = int32(*(*uint16)(unsafe.Add(a, uint32(HZ+489912+(oP-oS*oR)&oQ<<1))))
	*(*uint16)(unsafe.Add(a, uint32(ai+8+oO))) = uint16(H0)
	fE = oO
	cQ = oS
	goto lt
lu:
	oU = fE + -1
	H3 = cQ | 48
	*(*uint8)(unsafe.Add(a, uint32(ai+8+oU))) = uint8(H3)
	fF = oU
	goto lv
lx:
	if cR == 20 {
		fG = cS
		goto b9
	}
	cT = cS
	goto ly
lz:
	*(*int32)(unsafe.Add(a, uint32(fH))) = -1
	goto ca
lA:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = 40
	o1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a4))) = o1 + 54873
	Ig = m.G2
	o2 = 8
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = base.I64_extend_i32_u(Ig+o2)<<32 | base.I64_extend_i32_u(a4)
	Fn214(m, fH, o1+3861, a4+o2)
	a = m.M
	goto ca
lB:
	o0 = l4 + 212
	goto lC
lD:
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = f2
	TJ = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	JZ = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = JZ + 44
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = TJ
	qg = b + 432
	Fn721(m, l0, qg, l3, l4)
	a = m.M
	Fn367(m, b+248)
	a = m.M
	Fn402(m, qg)
	a = m.M
	goto a
h:
	JV = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if JV == 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+456))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if f1 == 0 {
		goto lF
	}
	qd = *(*int32)(unsafe.Add(a, uint32(bA)))
	if qd == 0 {
		goto lG
	}
	m.T0[qd].(func(*base.Module, int32))(m, f1)
	a = m.M
lG:
	JW = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if JW == 0 {
		goto i
	}
	m.Env.Free(m, f1)
	a = m.M
i:
	if a7 != 0 {
		f2 = a7
		goto X
	}
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	goto a
lH:
	pU = m.G1
	c1 = b + 432
	Jl = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+28)))
	if Jl == 3 {
		goto lI
	}
	Jm = Fn615(m, c1)
	a = m.M
	fU = Jm
lJ:
	Jp = *(*int32)(unsafe.Add(a, uint32(fU)))
	Jq = int32(*(*uint8)(unsafe.Add(a, uint32(pU)+uint32(_consts[102]))))
	if Jq != 3 {
		goto lK
	}
	pX = pU + 514284
lL:
	pY = *(*int32)(unsafe.Add(a, uint32(Jp)+4))
	pZ = *(*int32)(unsafe.Add(a, uint32(pX)))
	if pY == pZ {
		goto cb
	}
	Jv = m.Env.PyType_IsSubtype(m, pY, pZ)
	a = m.M
	if Jv != 0 {
		goto cb
	}
	p0 = m.G1
	Jw = int32(*(*uint8)(unsafe.Add(a, uint32(p0)+uint32(_consts[102]))))
	if Jw != 3 {
		goto lM
	}
	p2 = p0 + 514284
lN:
	c4 = *(*int32)(unsafe.Add(a, uint32(p2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < b4 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = b4 + 1
	if b4 == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = b4
	if b4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 4294967296
	JB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = JB + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b + 216
	JC = Fn438(m, b+432, b+232)
	a = m.M
	if JC != 0 {
		goto lO
	}
	TA = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = TA
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = p3
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = 0
	p4 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = p4
	if p3 == p4 {
		goto lP
	}
	p5 = 0
lQ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = p5
	JD = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+156)))
	if JD != 0 {
		goto lR
	}
	Fn422(m, b+248)
	a = m.M
	a7 = 0
	goto h
cc:
	I2 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if I2 == 0 {
		goto lS
	}
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(b3)
	Tm = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Tm
	Tn = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Tn
	To = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = To
	Tp = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Tp
	if b3 != 0 {
		goto cd
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fQ = I4
	fR = I3 << 2
lT:
	if fR == 0 {
		goto lU
	}
	I5 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	I6 = Fn556(m, I5+8)
	a = m.M
	if I6 == 0 {
		fQ = fQ + 4
		fR = fR + -4
		goto lT
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	I7 = *(*int32)(unsafe.Add(a, uint32(o7)))
	I8 = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(I8)
	I9 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if I9 != 0 {
		goto lV
	}
	Fn452(m, b+248, I7+8, l2, l4)
	a = m.M
lW:
	Jd = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Jd != 0 {
		goto lX
	}
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(fS)
	Je = *(*int32)(unsafe.Add(a, uint32(b)+252))
	a7 = Je
	goto h
lY:
	pL = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bv = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	pM = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < pM {
		goto lZ
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = pM + 1
lZ:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bv
	I0 = Fn318(m, pL, l2, b+232)
	a = m.M
	pN = I0 & 255
	if pN != 39 {
		pO = pN
		goto l0
	}
	I1 = Fn319(m, pL, l2)
	a = m.M
	pO = I1 & 255
l0:
	pP = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < pP {
		goto ce
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = pQ
	if pQ != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ce:
	Fn320(m, b+248, pO, l2, l4)
	a = m.M
	goto cc
l1:
	IW = m.G1
	IX = m.G0
	pK = 32
	ak = IX - pK
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = o6
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = fI
	IY = m.G2
	ud = base.I64_extend_i32_u(IY+pK) << 32
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = ud | base.I64_extend_i32_u(ak+8)
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = ud | base.I64_extend_i32_u(ak+12)
	IZ = m.G1
	Fn217(m, IZ+1375, ak+16, IW+493392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if pe != 0 {
		cV = pe
		goto l2
	}
	Fn557(m, b2, l4)
	a = m.M
	Iq = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	cV = Iq
l2:
	fJ = cV & 255
	pf = 1
	if uint32(pf) < uint32(fJ) {
		goto l3
	}
	pg = pf
l4:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(pg)
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fK
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fK
	ph = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ph == fK {
		goto l5
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = b + 400
	fL = Ir
	pi = ph << 2
l6:
	Is = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Is != 0 {
		goto l7
	}
	It = *(*int32)(unsafe.Add(a, uint32(fL)))
	Fn452(m, b+392, It+8, l2, l4)
	a = m.M
l8:
	Iw = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if Iw == 0 {
		goto l9
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if uint32(cW) < 5 {
		goto ma
	}
	pp = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if pp != cW {
		pq = pp
		goto mb
	}
	Fn558(m, b+248)
	a = m.M
	Ix = *(*int32)(unsafe.Add(a, uint32(b)+252))
	pq = Ix
mb:
	Iy = *(*int32)(unsafe.Add(a, uint32(b)+256))
	cX = Iy + pq<<5
	Te = *(*int64)(unsafe.Add(a, uint32(aj)+24))
	*(*int64)(unsafe.Add(a, uint32(cX)+24)) = Te
	Tf = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	*(*int64)(unsafe.Add(a, uint32(cX)+16)) = Tf
	Tg = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(cX)+8)) = Tg
	Th = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(cX))) = Th
	Iz = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Iz + 1
mc:
	pt = pi + -4
	if pt != 0 {
		fL = fL + 4
		pi = pt
		goto l6
	}
l5:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(cV)
	if fJ == 0 {
		goto md
	}
	ID = *(*int32)(unsafe.Add(a, uint32(b)+256))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+384))
	IE = base.B2i32(4 < uint32(cZ))
	if 4 < uint32(cZ) {
		goto me
	}
	pu = b + 256
mf:
	IF = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if 4 < uint32(cZ) {
		goto mg
	}
	pv = cZ
mh:
	Fn559(m, b+72, pu, pv)
	a = m.M
	Fn560(m, b+248)
	a = m.M
	goto s
eQ:
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if o5 == 0 {
		goto mi
	}
	fI = *(*int32)(unsafe.Add(a, uint32(o5)))
	o6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(o6) <= uint32(fI) {
		goto l1
	}
	In = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o7 = In + fI<<2
	o8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < o8 {
		goto cf
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = o9
	if o9 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cf:
	Io = *(*int32)(unsafe.Add(a, uint32(o7)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	pa = 1
	if uint32(pa) < uint32(b3) {
		goto mj
	}
	pb = pa
mk:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(pb)
	Ip = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Ip != 0 {
		goto lY
	}
	Fn452(m, b+248, Io+8, l2, l4)
	a = m.M
	goto cc
mi:
	pc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < pc {
		goto r
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = pd
	if pd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto r
mj:
	pb = b3
	goto mk
l3:
	pg = fJ
	goto l4
cg:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(pJ)
	Fn560(m, b+248)
	a = m.M
	f2 = pI
	goto X
l9:
	IV = *(*int32)(unsafe.Add(a, uint32(b)+396))
	pI = IV
	pJ = cV
	goto cg
l7:
	pj = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bt = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < pk {
		goto ml
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = pk + 1
ml:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bt
	Iu = Fn318(m, pj, l2, b+432)
	a = m.M
	pl = Iu & 255
	if pl != 39 {
		pm = pl
		goto mm
	}
	Iv = Fn319(m, pj, l2)
	a = m.M
	pm = Iv & 255
mm:
	pn = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < pn {
		goto ch
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = po
	if po != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ch:
	Fn320(m, b+392, pm, l2, l4)
	a = m.M
	goto l8
ma:
	if cW != 4 {
		pr = cW
		fM = b + 384
		ps = b + 256
		goto mn
	}
	Fn558(m, b+248)
	a = m.M
	IA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	IB = *(*int32)(unsafe.Add(a, uint32(b)+256))
	pr = IA
	fM = b + 248 | 4
	ps = IB
mn:
	cY = ps + pr<<5
	Ti = *(*int64)(unsafe.Add(a, uint32(aj)+24))
	*(*int64)(unsafe.Add(a, uint32(cY)+24)) = Ti
	Tj = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	*(*int64)(unsafe.Add(a, uint32(cY)+16)) = Tj
	Tk = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(cY)+8)) = Tk
	Tl = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(cY))) = Tl
	IC = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = IC + 1
	goto mc
md:
	IG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	IH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fN = IG << 2
	fO = IH
mo:
	if fN == 0 {
		goto ci
	}
	II = *(*int32)(unsafe.Add(a, uint32(fO)))
	IJ = Fn556(m, II+8)
	a = m.M
	if IJ == 0 {
		fN = fN + -4
		fO = fO + 4
		goto mo
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	IK = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(IK)
	px = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if px == 0 {
		goto cj
	}
	IL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fP = IL
	py = px << 2
mp:
	IM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if IM != 0 {
		goto mq
	}
	IN = *(*int32)(unsafe.Add(a, uint32(fP)))
	Fn452(m, b+432, IN+8, l2, l4)
	a = m.M
mr:
	IQ = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if IQ != 0 {
		goto ms
	}
	IR = *(*int32)(unsafe.Add(a, uint32(b)+436))
	pI = IR
	pJ = pw
	goto cg
me:
	pu = ID
	goto mf
mg:
	pv = IF
	goto mh
ci:
	IS = *(*int32)(unsafe.Add(a, uint32(b)+256))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	IT = base.B2i32(4 < uint32(c0))
	if 4 < uint32(c0) {
		goto mt
	}
	pG = b + 256
mu:
	IU = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if 4 < uint32(c0) {
		goto mv
	}
	pH = c0
mw:
	Fn562(m, l4, pG, pH)
	a = m.M
	Fn560(m, b+248)
	a = m.M
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	goto a
cj:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(pw)
	goto ci
mq:
	pz = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bu = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	pA = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < pA {
		goto mx
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = pA + 1
mx:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bu
	IO = Fn318(m, pz, l2, b+232)
	a = m.M
	pB = IO & 255
	if pB != 39 {
		pC = pB
		goto my
	}
	IP = Fn319(m, pz, l2)
	a = m.M
	pC = IP & 255
my:
	pD = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < pD {
		goto ck
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = pE
	if pE != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ck:
	Fn320(m, b+432, pC, l2, l4)
	a = m.M
	goto mr
ms:
	Fn561(m, b+432)
	a = m.M
	pF = py + -4
	if pF != 0 {
		fP = fP + 4
		py = pF
		goto mp
	}
	goto cj
mt:
	pG = IS
	goto mu
mv:
	pH = IU
	goto mw
cd:
	Tq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Tq
	Tr = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Tr
	Ts = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Ts
	Tt = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Tt
	goto s
cl:
	if pR&255 == 0 {
		goto lH
	}
	goto cd
lS:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(b3)
	Jf = *(*int32)(unsafe.Add(a, uint32(b)+252))
	f2 = Jf
	goto X
lV:
	Jb = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Jc = Fn334(m, Jb, l2)
	a = m.M
	Fn320(m, b+248, Jc&255, l2, l4)
	a = m.M
	goto lW
lU:
	Ja = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	pR = Ja
	goto cl
lX:
	Fn561(m, b+248)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(fS)
	pR = fS
	goto cl
mz:
	Fn656(m, b+392, b+432)
	a = m.M
	Jk = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Jk
	Tz = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Tz
	Fn659(m, b+248)
	a = m.M
	goto a
eR:
	Jj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(pS)+8)) = Jj
	Ty = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(pS))) = Ty
	m.G0 = u + 32
	goto mz
lI:
	Jn = *(*int32)(unsafe.Add(a, uint32(c1)+16))
	if Jn != 1 {
		goto mA
	}
	Jo = *(*int32)(unsafe.Add(a, uint32(c1)+20))
	if Jo == 0 {
		fU = b + 456
		goto lJ
	}
mA:
	pV = m.G1
	Fn296(m, pV+211340, 40, pV+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lO:
	f0 = m.G1
	JT = m.G0
	H = JT - 32
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(H))) = f0 + 461977
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = f0 + 495508
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b + 479
	qb = m.G2
	ue = 32
	qc = 8
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = base.I64_extend_i32_u(qb+28)<<(uint(ue)%64) | base.I64_extend_i32_u(H+qc)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = base.I64_extend_i32_u(qb+qc)<<(uint(ue)%64) | base.I64_extend_i32_u(H)
	JU = m.G1
	Fn217(m, JU+3518, H+16, f0+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mB:
	JS = m.G1
	Fn225(m, b+256, JS+41898, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mC:
	JR = m.G1
	Fn225(m, b+256, JR+41898, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lK:
	Jr = m.G0
	pW = 16
	bw = Jr - pW
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = 0
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = c2 + 514988
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = c2 + 68004
	Js = m.G2
	Fn196(m, b+248, c2+514244, Js+20, c2+41898, 36, bw+4)
	a = m.M
	m.G0 = bw + pW
	Jt = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Jt != 0 {
		goto mC
	}
	Ju = *(*int32)(unsafe.Add(a, uint32(b)+252))
	pX = Ju
	goto lL
cb:
	by = l4 + 144
	bz = *(*int32)(unsafe.Add(a, uint32(fU)))
	p8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < p8 {
		goto mD
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = p8 + 1
mD:
	a6 = b + 248
	Fn526(m, a6, bz+36)
	a = m.M
	JN = int32(*(*uint8)(unsafe.Add(a, uint32(by)+12)))
	if JN != 0 {
		goto mE
	}
	Fn422(m, a6)
	a = m.M
mF:
	fZ = 0
	p9 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < p9 {
		a7 = fZ
		goto h
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = qa
	if qa != 0 {
		a7 = fZ
		goto h
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	a7 = fZ
	goto h
lM:
	Jx = m.G0
	p1 = 16
	bx = Jx - p1
	m.G0 = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = 0
	c3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = c3 + 514988
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = c3 + 68004
	Jy = m.G2
	Fn196(m, b+248, c3+514244, Jy+20, c3+41898, 36, bx+4)
	a = m.M
	m.G0 = bx + p1
	Jz = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Jz != 0 {
		goto mB
	}
	JA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	p2 = JA
	goto lN
lP:
	p5 = 2
	goto lQ
lR:
	fV = *(*int32)(unsafe.Add(a, uint32(l4)+152))
	JE = *(*int32)(unsafe.Add(a, uint32(l4)+144))
	if fV != JE {
		goto cm
	}
	c5 = l4 + 144
	JF = m.G0
	a5 = JF - 16
	m.G0 = a5
	fW = 4
	p6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	JG = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	p7 = p6 << 1
	if uint32(fW) < uint32(p7) {
		goto mG
	}
	fX = fW
mH:
	Fn259(m, a5+fW, p6, JG, fX, 4, 36)
	a = m.M
	JH = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if JH != 1 {
		goto mI
	}
	JI = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	JJ = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Fn257(m, JI, JJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	*(*int32)(unsafe.Add(a, uint32(l4)+152)) = fV + 1
	JL = *(*int32)(unsafe.Add(a, uint32(l4)+148))
	b5 = JL + fV*36
	TB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b5))) = TB
	TC = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = TC
	TD = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b5)+16)) = TD
	TE = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b5)+24)) = TE
	JM = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(b5)+32)) = JM
	a7 = 0
	goto h
mG:
	fX = p7
	goto mH
mI:
	JK = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(c5))) = fX
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = JK
	m.G0 = a5 + 16
	goto cm
mE:
	fY = *(*int32)(unsafe.Add(a, uint32(by)+8))
	JO = *(*int32)(unsafe.Add(a, uint32(by)))
	if fY != JO {
		goto mJ
	}
	Fn550(m, by)
	a = m.M
mJ:
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = fY + 1
	JP = *(*int32)(unsafe.Add(a, uint32(by)+4))
	b6 = JP + fY*36
	TF = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(b6))) = TF
	TG = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	*(*int64)(unsafe.Add(a, uint32(b6)+8)) = TG
	TH = *(*int64)(unsafe.Add(a, uint32(a6)+16))
	*(*int64)(unsafe.Add(a, uint32(b6)+16)) = TH
	TI = *(*int64)(unsafe.Add(a, uint32(a6)+24))
	*(*int64)(unsafe.Add(a, uint32(b6)+24)) = TI
	JQ = *(*int32)(unsafe.Add(a, uint32(a6)+32))
	*(*int32)(unsafe.Add(a, uint32(b6)+32)) = JQ
	goto mF
lF:
	JX = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[99])))
	if !(0 < JY) {
		Fn224(m, bA)
		a = m.M
		goto i
	}
	qe = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < qe {
		goto i
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = qf
	if qf != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto i
eL:
	qi = b7
	goto eM
aI:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(b7)
	if b7 != 0 {
		goto mK
	}
	ga = f5
	gb = f6
mL:
	if ga == 0 {
		goto cn
	}
	J8 = *(*int32)(unsafe.Add(a, uint32(gb)))
	J9 = Fn556(m, J8+8)
	a = m.M
	if J9 == 0 {
		ga = ga + -4
		gb = gb + 4
		goto mL
	}
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Ka = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(Ka)
	if f4 == 0 {
		goto co
	}
	gc = f6
	qp = f5
mM:
	Kb = *(*int32)(unsafe.Add(a, uint32(gc)))
	Fn522(m, b+432, Kb+8, l2, l4)
	a = m.M
	Kc = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if Kc != 0 {
		goto mN
	}
	Kd = *(*int32)(unsafe.Add(a, uint32(b)+436))
	qw = Kd
	qx = qo
	goto eP
eO:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if uint32(c6) < 5 {
		goto mO
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if qk != c6 {
		f8 = qk
		goto mP
	}
	Fn558(m, b+248)
	a = m.M
	J3 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	f8 = J3
mP:
	J4 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	c7 = J4 + f8<<5
	TK = *(*int64)(unsafe.Add(a, uint32(al)+24))
	*(*int64)(unsafe.Add(a, uint32(c7)+24)) = TK
	TL = *(*int64)(unsafe.Add(a, uint32(al)+16))
	*(*int64)(unsafe.Add(a, uint32(c7)+16)) = TL
	TM = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(c7)+8)) = TM
	TN = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(c7))) = TN
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f8 + 1
mQ:
	qn = qj + -4
	if qn != 0 {
		f7 = f7 + 4
		qj = qn
		goto eN
	}
	goto aI
mO:
	if c6 != 4 {
		ql = c6
		f9 = b + 384
		qm = b + 256
		goto mR
	}
	Fn558(m, b+248)
	a = m.M
	J5 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	J6 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ql = J5
	f9 = b + 248 | 4
	qm = J6
mR:
	c8 = qm + ql<<5
	TO = *(*int64)(unsafe.Add(a, uint32(al)+24))
	*(*int64)(unsafe.Add(a, uint32(c8)+24)) = TO
	TP = *(*int64)(unsafe.Add(a, uint32(al)+16))
	*(*int64)(unsafe.Add(a, uint32(c8)+16)) = TP
	TQ = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(c8)+8)) = TQ
	TR = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(c8))) = TR
	J7 = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = J7 + 1
	goto mQ
mK:
	Kh = *(*int32)(unsafe.Add(a, uint32(b)+256))
	da = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Ki = base.B2i32(4 < uint32(da))
	if 4 < uint32(da) {
		goto mS
	}
	qt = b + 256
mT:
	Kj = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if 4 < uint32(da) {
		goto mU
	}
	qu = da
mV:
	Fn559(m, b+432, qt, qu)
	a = m.M
	gd = b + 248
	Fn560(m, gd)
	a = m.M
	qv = 0
	Kk = m.G0
	v = Kk - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = qv
	*(*int64)(unsafe.Add(a, uint32(v))) = 4294967296
	Kl = m.G1
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Kl + 518148
	*(*int64)(unsafe.Add(a, uint32(v)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = v
	Km = Fn438(m, b+432, v+12)
	a = m.M
	if Km == qv {
		goto mW
	}
	ge = m.G1
	Fn223(m, ge+461977, 55, v+31, ge+495508, ge+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	Ke = *(*int32)(unsafe.Add(a, uint32(b)+256))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Kf = base.B2i32(4 < uint32(c9))
	if 4 < uint32(c9) {
		goto mX
	}
	qr = b + 256
mY:
	Kg = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if 4 < uint32(c9) {
		goto mZ
	}
	qs = c9
m0:
	Fn562(m, l4, qr, qs)
	a = m.M
	Fn560(m, b+248)
	a = m.M
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	goto a
co:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(qo)
	goto cn
mN:
	Fn561(m, b+432)
	a = m.M
	qq = qp + -4
	if qq != 0 {
		gc = gc + 4
		qp = qq
		goto mM
	}
	goto co
mX:
	qr = Ke
	goto mY
mZ:
	qs = Kg
	goto m0
mS:
	qt = Kh
	goto mT
mU:
	qu = Kj
	goto mV
m1:
	Fn656(m, b+392, b+248)
	a = m.M
	Ko = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ko
	TT = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = TT
	Fn659(m, b+432)
	a = m.M
	goto a
mW:
	Kn = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(gd)+8)) = Kn
	TS = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(gd))) = TS
	m.G0 = v + 32
	goto m1
eK:
	qA = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Kq = *(*int32)(unsafe.Add(a, uint32(l2)))
	bB = *(*int32)(unsafe.Add(a, uint32(Kq)+4))
	qB = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < qB {
		goto m2
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = qB + 1
m2:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bB
	Kr = Fn318(m, qA, l2, b+248)
	a = m.M
	qC = Kr & 255
	if qC != 39 {
		qD = qC
		goto m3
	}
	Ks = Fn319(m, qA, l2)
	a = m.M
	qD = Ks & 255
m3:
	qE = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < qE {
		goto cp
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = qF
	if qF != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cp:
	Fn726(m, l0, qD, l2, l3, l4)
	a = m.M
	goto a
eJ:
	Kv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gf = 0
	Fn566(m, b+248, l2, Kv+8, l4, gf, b, gf, gf)
	a = m.M
	Kw = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Kw == 1 {
		TV = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = TV
		TW = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = TW
		TX = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = TX
		TY = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = TY
		Fn623(m, b+392, b+432)
		a = m.M
		TZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
		Kx = *(*int32)(unsafe.Add(a, uint32(b)+400))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Kx
		*(*int64)(unsafe.Add(a, uint32(l0))) = TZ
		goto a
	}
	qG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	b8 = b + 392
	p = *(*int32)(unsafe.Add(a, uint32(b)+256))
	s = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if s == 0 {
		goto cq
	}
	qH = s + -7
	if uint32(s) < uint32(qH) {
		goto m4
	}
	gg = qH
m5:
	q = 0
m6:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(p+q))))
	dc = base.I32_extend8_s(db)
	if dc < 0 {
		goto m7
	}
	if ((p+3)&-4-p-q)&3 != 0 {
		goto m8
	}
	if uint32(gg) <= uint32(q) {
		b9 = q
		goto cr
	}
	dd = q
m9:
	qI = p + dd
	Ky = *(*int32)(unsafe.Add(a, uint32(qI+4)))
	Kz = *(*int32)(unsafe.Add(a, uint32(qI)))
	if (Ky|Kz)&-2139062144 != 0 {
		b9 = dd
		goto cr
	}
	gh = dd + 8
	if uint32(gh) < uint32(gg) {
		dd = gh
		goto m9
	}
	b9 = gh
cr:
	if uint32(s) <= uint32(b9) {
		ca = b9
		goto u
	}
	df = b9
na:
	KG = int32(*(*int8)(unsafe.Add(a, uint32(p+df))))
	if KG < 0 {
		ca = df
		goto u
	}
	qM = df + 1
	if s != qM {
		df = qM
		goto na
	}
cq:
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
nb:
	KH = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if KH != 1 {
		goto nc
	}
	T1 = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T1
	qN = b + 248
	dg = b + 64
	KI = m.G0
	j = KI - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4294967296
	KJ = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+4)))
	if KJ != 1 {
		goto nd
	}
	KK = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+5)))
	*(*uint8)(unsafe.Add(a, uint32(j)+23)) = uint8(KK)
	qO = m.G2
	uf = 32
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = base.I64_extend_i32_u(qO+32)<<(uint(uf)%64) | base.I64_extend_i32_u(dg)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(qO+64)<<(uint(uf)%64) | base.I64_extend_i32_u(j+23)
	qP = m.G1
	KL = Fn306(m, j+8, qP+518148, qP+594, j+24)
	a = m.M
	if KL != 0 {
		goto cs
	}
ne:
	KO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(qN)+8)) = KO
	T2 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(qN))) = T2
	m.G0 = j + 48
	Fn656(m, b+432, b+248)
	a = m.M
	KP = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = KP
	T3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T3
	if qG == 0 {
		goto a
	}
	m.Env.Free(m, p)
	a = m.M
	goto a
m4:
	gg = 0
	goto m5
u:
	if uint32(ca) < uint32(s) {
		q = ca
		goto m6
	}
	goto cq
m8:
	ca = q + 1
	goto u
m7:
	B = 1103806595072
	KA = m.G1
	KB = int32(*(*uint8)(unsafe.Add(a, uint32(KA+76402+db))))
	switch KB + -2 {
	case 0:
		goto nf
	case 1:
		goto ng
	case 2:
		goto nh
	default:
		f = B
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b8)+4)) = f | base.I64_extend_i32_u(q)
	*(*int32)(unsafe.Add(a, uint32(b8))) = 1
	goto nb
Z:
	ca = gm + 1
	goto u
v:
	gl = q + 2
	if uint32(s) <= uint32(gl) {
		f = 0
		goto c
	}
	KF = int32(*(*int8)(unsafe.Add(a, uint32(p+gl))))
	if KF <= -65 {
		gm = gl
		goto Z
	}
	f = 2203318222848
	goto c
ni:
	gj = int32(*(*int8)(unsafe.Add(a, uint32(p+qK))))
	switch db + -240 {
	case 0:
		goto nj
	default:
	case 4:
		goto nk
	}
	if 2 < uint32((dc+15)&255) {
		f = B
		goto c
	}
	if gj < -64 {
		goto aa
	}
	f = B
	goto c
nl:
	de = int32(*(*int8)(unsafe.Add(a, uint32(p+qJ))))
	switch db + -224 {
	case 0:
		goto nm
	default:
	case 13:
		goto nn
	}
	if uint32((dc+31)&255) < 12 {
		goto no
	}
	if dc&-2 != -18 {
		f = B
		goto c
	}
	if de < -64 {
		goto v
	}
	f = B
	goto c
np:
	KC = int32(*(*int8)(unsafe.Add(a, uint32(p+gi))))
	if -65 < KC {
		f = B
		goto c
	}
	gm = gi
	goto Z
nh:
	qK = q + 1
	if uint32(qK) < uint32(s) {
		goto ni
	}
	f = 0
	goto c
ng:
	qJ = q + 1
	if uint32(qJ) < uint32(s) {
		goto nl
	}
	f = 0
	goto c
nf:
	gi = q + 1
	if uint32(gi) < uint32(s) {
		goto np
	}
	f = 0
	goto c
nn:
	if -97 < de {
		f = B
		goto c
	}
	goto v
nm:
	if de&-32 == -96 {
		goto v
	}
	f = B
	goto c
no:
	if de < -64 {
		goto v
	}
	f = B
	goto c
aa:
	qL = q + 2
	if uint32(qL) < uint32(s) {
		goto nq
	}
	f = 0
	goto c
nk:
	if -113 < gj {
		f = B
		goto c
	}
	goto aa
nj:
	if uint32((gj+112)&255) < 48 {
		goto aa
	}
	f = B
	goto c
nq:
	KD = int32(*(*int8)(unsafe.Add(a, uint32(p+qL))))
	if !(KD <= -65) {
		f = 2203318222848
		goto c
	}
	gk = q + 3
	if uint32(s) <= uint32(gk) {
		f = 0
		goto c
	}
	KE = int32(*(*int8)(unsafe.Add(a, uint32(p+gk))))
	if KE < -64 {
		gm = gk
		goto Z
	}
	f = 3302829850624
	goto c
nc:
	KQ = *(*int32)(unsafe.Add(a, uint32(b)+396))
	KR = *(*int32)(unsafe.Add(a, uint32(b)+400))
	Fn745(m, l0, l3, KQ, KR)
	a = m.M
	if qG == 0 {
		goto a
	}
	m.Env.Free(m, p)
	a = m.M
	goto a
cs:
	gn = m.G1
	Fn223(m, gn+461977, 55, j+47, gn+495508, gn+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nd:
	KM = m.G2
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(KM+32)<<32 | base.I64_extend_i32_u(dg)
	qQ = m.G1
	KN = Fn306(m, j+8, qQ+518148, qQ+643, j+24)
	a = m.M
	if KN == 0 {
		goto ne
	}
	goto cs
eI:
	qR = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	KS = *(*int32)(unsafe.Add(a, uint32(l2)))
	bC = *(*int32)(unsafe.Add(a, uint32(KS)+4))
	qS = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < qS {
		goto nr
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = qS + 1
nr:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bC
	KT = Fn318(m, qR, l2, b+248)
	a = m.M
	qT = KT & 255
	if qT != 39 {
		qU = qT
		goto ns
	}
	KU = Fn319(m, qR, l2)
	a = m.M
	qU = KU & 255
ns:
	qV = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < qV {
		goto ct
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = qW
	if qW != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ct:
	Fn726(m, l0, qU, l2, l3, l4)
	a = m.M
	goto a
eH:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
eG:
	K1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	gp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(K1-gp) {
		gt = gp
		goto cu
	}
	qX = 4
	qY = 1
	K2 = m.G0
	a8 = K2 - 16
	m.G0 = a8
	gq = qX + gp
	if uint32(qX) <= uint32(gq) {
		goto nt
	}
	qZ = 0
	Fn257(m, qZ, qZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = gt + 4
	K9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(K9+gt))) = 1819047278
	goto a
nu:
	K8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gt = K8
	goto cu
nt:
	q0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	K3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	q1 = 8
	q2 = q0 << 1
	if uint32(gq) < uint32(q2) {
		goto nv
	}
	gr = gq
nw:
	if uint32(gr) < uint32(q1) {
		goto nx
	}
	gs = gr
ny:
	Fn259(m, a8+4, q0, K3, gs, qY, qY)
	a = m.M
	K4 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if K4 != 1 {
		goto nz
	}
	K5 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	K6 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Fn257(m, K5, K6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nv:
	gr = q2
	goto nw
nx:
	gs = q1
	goto ny
nz:
	K7 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = gs
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = K7
	m.G0 = a8 + 16
	goto nu
eD:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Lw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Lx = int32(*(*uint8)(unsafe.Add(a, uint32(Lw)+87)))
	if Lx&16 != 0 {
		goto nA
	}
	Ly = m.G6
	q9 = *(*int32)(unsafe.Add(a, uint32(Ly)))
	if 1073741823 < q9 {
		goto nB
	}
	Lz = m.G6
	*(*int32)(unsafe.Add(a, uint32(Lz))) = q9 + 1
nB:
	LA = m.G6
	Fn662(m, b+248, A, LA)
	a = m.M
	T7 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	LB = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = LB
	*(*int64)(unsafe.Add(a, uint32(l0))) = T7
	LC = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(LC)+uint32(_consts[99])))
	if 0 < LD {
		goto nC
	}
	Fn224(m, A)
	a = m.M
	goto a
eC:
	Ln = *(*int32)(unsafe.Add(a, uint32(l3)))
	gu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(Ln-gu) {
		gy = gu
		goto cv
	}
	q3 = 4
	q4 = 1
	Lo = m.G0
	a9 = Lo - 16
	m.G0 = a9
	gv = q3 + gu
	if uint32(q3) <= uint32(gv) {
		goto nD
	}
	q5 = 0
	Fn257(m, q5, q5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = gy + 4
	Lv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(Lv+gy))) = 1819047278
	goto a
nE:
	Lu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gy = Lu
	goto cv
nD:
	q6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	Lp = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	q7 = 8
	q8 = q6 << 1
	if uint32(gv) < uint32(q8) {
		goto nF
	}
	gw = gv
nG:
	if uint32(gw) < uint32(q7) {
		goto nH
	}
	gx = gw
nI:
	Fn259(m, a9+4, q6, Lp, gx, q4, q4)
	a = m.M
	Lq = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if Lq != 1 {
		goto nJ
	}
	Lr = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	Ls = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	Fn257(m, Lr, Ls)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nF:
	gw = q8
	goto nG
nH:
	gx = q7
	goto nI
nJ:
	Lt = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = gx
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = Lt
	m.G0 = a9 + 16
	goto nE
nA:
	Fn356(m, b+248, A)
	a = m.M
	LE = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if LE != 1 {
		goto nK
	}
	LF = *(*int32)(unsafe.Add(a, uint32(b)+256))
	LG = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = LG
	T8 = *(*int64)(unsafe.Add(a, uint32(b)+276))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = T8
	T9 = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = T9
	Ua = *(*int64)(unsafe.Add(a, uint32(b)+260))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = Ua
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = LF
	Fn626(m, b+392, b+432)
	a = m.M
cw:
	LL = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if LL == -1 {
		goto nL
	}
	LM = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = LM
	Uc = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Uc
nM:
	LN = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[99])))
	if 0 < LO {
		goto nN
	}
	Fn224(m, A)
	a = m.M
	goto a
nC:
	ra = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ra {
		goto a
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = rb
	if rb != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto a
nK:
	LH = *(*int32)(unsafe.Add(a, uint32(b)+252))
	LI = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn745(m, b+248, l3, LH, LI)
	a = m.M
	LJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if LJ != -1 {
		LK = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(b)+400)) = LK
		Ub = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = Ub
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = -1
	goto cw
nL:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto nM
nN:
	rc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < rc {
		goto a
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = rd
	if rd != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto a
ex:
	gA = b + 248
	LY = m.G1
	LZ = m.G0
	ba = LZ - 16
	m.G0 = ba
	L0 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	L7 = m.G15
	if gz == L7 {
		goto nO
	}
	Ma = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Ma&255 != 0 {
		goto nP
	}
	if L0 != 0 {
		goto nQ
	}
	rq = 0
nR:
	Fn594(m, l4+144, rq, LY+43161, 4, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA))) = -1
cx:
	m.G0 = ba + 16
	Mc = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Mc == -1 {
		goto nS
	}
	Md = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Md
	Ui = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ui
	goto a
ey:
	LW = *(*int32)(unsafe.Add(a, uint32(b)+252))
	rp = *(*int32)(unsafe.Add(a, uint32(b)+256))
	LX = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn745(m, l0, l3, rp, LX)
	a = m.M
	if LW == 0 {
		goto a
	}
	m.Env.Free(m, rp)
	a = m.M
	goto a
nO:
	*(*int32)(unsafe.Add(a, uint32(gA))) = -1
	goto cx
nP:
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = 40
	rr = m.G1
	*(*int32)(unsafe.Add(a, uint32(ba))) = rr + 54873
	Mb = m.G2
	rs = 8
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = base.I64_extend_i32_u(Mb+rs)<<32 | base.I64_extend_i32_u(ba)
	Fn214(m, gA, rr+3861, ba+rs)
	a = m.M
	goto cx
nQ:
	rq = l4 + 212
	goto nR
nS:
	Fn721(m, l0, l2, l3, l4)
	a = m.M
	goto a
nT:
	MA = m.G1
	Fn225(m, b+256, MA+41782, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nU:
	Mz = m.G1
	Fn225(m, b+256, Mz+41782, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
el:
	Mf = m.G0
	ru = 16
	bF = Mf - ru
	m.G0 = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = 0
	di = m.G1
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = di + 514228
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = di + 68004
	Mg = m.G2
	Fn196(m, b+248, di+513216, Mg+2, di+41782, 12, bF+4)
	a = m.M
	m.G0 = bF + ru
	Mh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Mh != 0 {
		goto nU
	}
	Mi = *(*int32)(unsafe.Add(a, uint32(b)+252))
	rv = Mi
	goto em
eu:
	My = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = My
	Uj = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Uj
	rI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < rI {
		goto a
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = rJ
	if rJ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto a
aE:
	Fn568(m, b+248, dh+8)
	a = m.M
	Mw = *(*int32)(unsafe.Add(a, uint32(b)+248))
	rH = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Mx = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn745(m, l0, l3, rH, Mx)
	a = m.M
	if Mw < 1 {
		goto a
	}
	m.Env.Free(m, rH)
	a = m.M
	goto a
en:
	Ml = m.G0
	rz = 16
	bG = Ml - rz
	m.G0 = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = 0
	dj = m.G1
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = dj + 514228
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = dj + 68004
	Mm = m.G2
	Fn196(m, b+248, dj+513216, Mm+2, dj+41782, 12, bG+4)
	a = m.M
	m.G0 = bG + rz
	Mn = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Mn != 0 {
		goto nT
	}
	Mo = *(*int32)(unsafe.Add(a, uint32(b)+252))
	rA = Mo
	goto eo
eq:
	*(*int32)(unsafe.Add(a, uint32(gB))) = -1
	goto aF
er:
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = 40
	rD = m.G1
	*(*int32)(unsafe.Add(a, uint32(bb))) = rD + 54873
	Mu = m.G2
	rE = 8
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = base.I64_extend_i32_u(Mu+rE)<<32 | base.I64_extend_i32_u(bb)
	Fn214(m, gB, rD+3861, bb+rE)
	a = m.M
	goto aF
es:
	rC = l4 + 212
	goto et
aC:
	bJ = cb + 8
	MW = m.G0
	cc = MW - 16
	m.G0 = cc
	gD = 24
	gE = 20
	MX = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+88)))
	if MX != 1 {
		cd = gD
		ce = gE
		goto w
	}
	Fn569(m, cc+8, bJ)
	a = m.M
	MY = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	if MY != 1 {
		cd = gD
		ce = gE
		goto w
	}
	MZ = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	M0 = int32(*(*uint8)(unsafe.Add(a, uint32(MZ))))
	if M0 != 47 {
		cd = gD
		ce = gE
		goto w
	}
	r2 = 80
	r3 = 76
	M1 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+84)))
	if M1 == 3 {
		cd = r2
		ce = r3
		goto w
	}
	M2 = Fn570(m, cb+80, bJ)
	a = m.M
	cd = r2
	ce = r3
w:
	M3 = *(*int32)(unsafe.Add(a, uint32(bJ+cd)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = M3
	M4 = *(*int32)(unsafe.Add(a, uint32(bJ+ce)))
	*(*int32)(unsafe.Add(a, uint32(b))) = M4
	m.G0 = cc + 16
	M5 = *(*int32)(unsafe.Add(a, uint32(b)))
	M6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn745(m, l0, l3, M5, M6)
	a = m.M
	goto a
nV:
	MV = m.G1
	Fn225(m, b+256, MV+41794, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nW:
	MU = m.G1
	Fn225(m, b+256, MU+41794, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	MC = m.G0
	rL = 16
	bH = MC - rL
	m.G0 = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = 0
	dk = m.G1
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = dk + 512628
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = dk + 68004
	MD = m.G2
	rM = 4
	Fn196(m, b+248, dk+511736, MD+rM, dk+41794, 3, bH+rM)
	a = m.M
	m.G0 = bH + rL
	ME = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ME != 0 {
		goto nW
	}
	MF = *(*int32)(unsafe.Add(a, uint32(b)+252))
	rN = MF
	goto ec
ed:
	MI = m.G0
	rR = 16
	bI = MI - rR
	m.G0 = bI
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = 0
	dl = m.G1
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = dl + 512628
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = dl + 68004
	MJ = m.G2
	rS = 4
	Fn196(m, b+248, dl+511736, MJ+rS, dl+41794, 3, bI+rS)
	a = m.M
	m.G0 = bI + rR
	MK = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if MK != 0 {
		goto nV
	}
	ML = *(*int32)(unsafe.Add(a, uint32(b)+252))
	rT = ML
	goto ee
eg:
	*(*int32)(unsafe.Add(a, uint32(gC))) = -1
	goto aD
eh:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = 40
	rW = m.G1
	*(*int32)(unsafe.Add(a, uint32(bc))) = rW + 54873
	MR = m.G2
	rX = 8
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = base.I64_extend_i32_u(MR+rX)<<32 | base.I64_extend_i32_u(bc)
	Fn214(m, gC, rW+3861, bc+rX)
	a = m.M
	goto aD
ei:
	rV = l4 + 212
	goto ej
ek:
	MT = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = MT
	Uk = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Uk
	r0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < r0 {
		goto a
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = r1
	if r1 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto a
d8:
	Um = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Um
	Un = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Un
	Uo = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Uo
	Up = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Up
	Fn626(m, b+48, b+392)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = mx
	if dn == 0 {
		goto d
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < r6 {
		goto d
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = r7
	if r7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	goto d
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	goto ea
az:
	Nf = *(*int32)(unsafe.Add(a, uint32(k)+96))
	if Nf == -1 {
		goto nX
	}
	Fn747(m, b+248, k+96, l2, b+184, mE, l4, cC)
	a = m.M
	Ng = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Ng != -1 {
		Nh = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = Nh
		Uu = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = Uu
		goto e
	}
nX:
	Uv = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Uv
	Fn733(m, b+248, b+392)
	a = m.M
	Ni = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Ni != -1 {
		Nj = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = Nj
		Uw = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = Uw
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	goto e
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	goto d
d2:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto J
dX:
	Nv = m.G1
	Nw = *(*int32)(unsafe.Add(a, uint32(Nv)+uint32(_consts[99])))
	if !(0 < Nw) {
		Fn224(m, bm)
		a = m.M
		goto b
	}
	st = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < st {
		goto b
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = su
	if su != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto b
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto dW
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto b
dP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
k:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+200))
	th = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < th {
		goto cy
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = ti
	if ti != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
cy:
	gP = gP + 1
	goto dH
nY:
	dr = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	ds = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	U1 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = U1
	if ds == 0 {
		goto ab
	}
	td = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < td {
		goto ab
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = te
	if te != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
ab:
	if dr == 0 {
		goto k
	}
	tf = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < tf {
		goto k
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = tg
	if tg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	goto k
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = NO
	Fn520(m, b+248, b+64, gP)
	a = m.M
	NQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if NQ != 1 {
		goto nZ
	}
	UU = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = UU
	UV = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = UV
	UW = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = UW
	UX = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = UX
	Fn623(m, b+232, b+432)
	a = m.M
	UY = *(*int64)(unsafe.Add(a, uint32(b)+232))
	NR = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = NR
	*(*int64)(unsafe.Add(a, uint32(l0))) = UY
n0:
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	s9 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < s9 {
		goto D
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = ta
	if ta != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
	goto D
dI:
	s6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < s6 {
		goto cz
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = s7
	if s7 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cz:
	UT = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = UT
	Fn731(m, l0, b+248)
	a = m.M
	Fn411(m, b+64)
	a = m.M
	goto a
nZ:
	NS = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if NS != 1 {
		goto k
	}
	NT = *(*int32)(unsafe.Add(a, uint32(b)+256))
	UZ = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	NU = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = NU
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = NT
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = UZ
	NV = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = NV + 44
	NW = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if NW != 1 {
		s8 = ze
		goto n1
	}
	NX = m.G1
	NY = int32(*(*uint8)(unsafe.Add(a, uint32(NX)+uint32(_consts[91]))))
	if NY == 3 {
		goto n2
	}
	Fn406(m)
	a = m.M
n2:
	NZ = m.G1
	N0 = *(*int32)(unsafe.Add(a, uint32(NZ)+uint32(_consts[92])))
	s8 = N0
n1:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = s8 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 200
	Fn730(m, b+232, b+216, b+248)
	a = m.M
	N1 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if N1 == -1 {
		goto nY
	}
	N2 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N2
	U0 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U0
	Fn367(m, b+432)
	a = m.M
	goto n0
dF:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ap = b + 256
	gS = 0
n3:
	Fn297(m, b+248, bd)
	a = m.M
	tl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if tl == 2 {
		goto n4
	}
	N6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	U7 = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = U7
	U8 = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U8
	U9 = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = U9
	Va = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Va
	if tl&1 == 0 {
		goto n5
	}
	Vb = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Vb
	Vc = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Vc
	Vd = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Vd
	Ve = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Ve
	Fn623(m, b+432, b+248)
	a = m.M
	Vf = *(*int64)(unsafe.Add(a, uint32(b)+432))
	N7 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N7
	*(*int64)(unsafe.Add(a, uint32(l0))) = Vf
ac:
	tr = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < tr {
		goto cA
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ts
	if ts != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cA:
	Fn411(m, b+64)
	a = m.M
	goto a
cB:
	gU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	tt = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < tt {
		goto cC
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = tu
	if tu != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
cC:
	gS = gS + 1
	goto n3
n6:
	Fn367(m, b+432)
	a = m.M
	goto cB
n5:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = N6
	Fn520(m, b+248, b+64, gS)
	a = m.M
	N8 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if N8 != 1 {
		goto n7
	}
	Vh = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Vh
	Vi = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Vi
	Vj = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Vj
	Vk = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Vk
	Fn623(m, b+232, b+432)
	a = m.M
	Vl = *(*int64)(unsafe.Add(a, uint32(b)+232))
	N9 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N9
	*(*int64)(unsafe.Add(a, uint32(l0))) = Vl
n8:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	tp = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < tp {
		goto ac
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = tq
	if tq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
	goto ac
n4:
	tm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < tm {
		goto cD
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = tn
	if tn != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cD:
	Vg = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Vg
	Fn731(m, l0, b+248)
	a = m.M
	Fn411(m, b+64)
	a = m.M
	goto a
n7:
	Oa = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if Oa != 1 {
		goto cB
	}
	Ob = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Vm = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	Oc = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = Oc
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = Ob
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Vm
	Od = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = Od + 44
	Oe = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Oe != 1 {
		to = xV
		goto n9
	}
	Of = m.G1
	Og = int32(*(*uint8)(unsafe.Add(a, uint32(Of)+uint32(_consts[91]))))
	if Og == 3 {
		goto oa
	}
	Fn406(m)
	a = m.M
oa:
	Oh = m.G1
	Oi = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[92])))
	to = Oi
n9:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = to + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 200
	Fn730(m, b+232, b+216, b+248)
	a = m.M
	Oj = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Oj == -1 {
		goto n6
	}
	Ok = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ok
	Vn = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Vn
	Fn367(m, b+432)
	a = m.M
	goto n8
ah:
	if 1073741823 < g2 {
		goto cE
	}
	tK = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = tK
	if tK != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cE:
	Vv = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Vv
	Fn731(m, l0, b+248)
	a = m.M
	Fn411(m, b+392)
	a = m.M
	goto a
ob:
	Oz = *(*int32)(unsafe.Add(a, uint32(i)))
	g2 = Oz
	goto ah
cF:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	tF = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < tF {
		goto cG
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = tG
	if tG != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
cG:
	tH = gY + 1
	tI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(gW) < uint32(tI) {
		goto oc
	}
	tJ = tI
od:
	if uint32(tH) < uint32(tJ) {
		gX = gX + 4
		gY = tH
		goto dB
	}
	goto ob
oe:
	Fn367(m, b+432)
	a = m.M
	goto cF
dD:
	Oo = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if Oo != 1 {
		goto cF
	}
	Op = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Vt = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	Oq = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = Oq
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = Op
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Vt
	Or = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = Or + 44
	Os = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Os != 1 {
		tA = xD
		goto of
	}
	Ot = m.G1
	Ou = int32(*(*uint8)(unsafe.Add(a, uint32(Ot)+uint32(_consts[91]))))
	if Ou == 3 {
		goto og
	}
	Fn406(m)
	a = m.M
og:
	Ov = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(Ov)+uint32(_consts[92])))
	tA = Ow
of:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = tA + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 216
	Fn730(m, b+64, b+232, b+248)
	a = m.M
	Ox = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Ox == -1 {
		goto oe
	}
	Oy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Oy
	Vu = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Vu
	Fn367(m, b+432)
	a = m.M
	goto dE
oc:
	tJ = gW
	goto od
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = -1
	goto g
dy:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
dx:
	tL = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < tL {
		du = bO
		dv = bf
		dw = dC
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = tL + 1
	du = bO
	dv = bf
	dw = dC
	goto m
dw:
	tN = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < tN {
		dx = bN
		dy = be
		dz = cg
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = tN + 1
	dx = bN
	dy = be
	dz = cg
	goto l
}
func Fn1738(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, ey, b, ez, cz, eA, bP, eB, eC, eD, cA, eE, aS, bQ, eF, eG int32
	var cB, eH, bR, eI, eJ, eK, cC, eL, aT, cD, eM, eN, A, bS, y, cE int32
	var eO, cF, r, bT, bi, L, bU, bV, N, bj, bW, bX, aU, aV, aW, eP int32
	var eQ, z, eR, bk, eS, aX, bY, cG, eT, cH, bZ, cI, eU, eV, eW, eX int32
	var eY, cJ, eZ, e0, bl, e1, a2, b0, e2, bm, cK, e3, e4, e5, e6, cL int32
	var e7, cM, t, e8, cN, cO, cP, cQ, cR, cS, cT, cU, e9, b1, b2, aY int32
	var b3, b4, s, cV, fa, fb, fc, a3, fd, fe, ff, B, cW, a4, cX, fg int32
	var a5, fh, cY, al, cZ, c0, bn, fi, fj, fk, fl, fm, fn, fo, fp, bo int32
	var fq, c1, fr, bp, b5, fs, a6, c2, bq, ft, c3, fu, fv, fw, c4, fx int32
	var c5, u, fy, c6, br, c7, c8, c9, da, db, dc, b6, fz, bs, fA, fB int32
	var fC, fD, fE, dd, fF, de, v, fG, fH, fI, fJ, O, bt, a0, df, dg int32
	var dh, fK, fL, fM, di, dj, b7, dk, fN, dl, b8, fO, bu, fP, aZ, b9 int32
	var dm, fQ, dn, ca, fR, fS, fT, fU, do, dp, dq, dr, fV, ds, w, fW int32
	var fX, a1, cb, dt, fY, fZ, f0, du, dv, f1, f2, f3, a7, cc, f4, bv int32
	var f5, f6, f7, f8, f9, dw, ga, dx, x, gb, dy, dz, gc, gd, am, an int32
	var ao, ap, aq, ar, cd, dA, dB, a8, bw, a9, bx, by, bz, dC, ge, gf int32
	var gg, ce, dD, dE, dF, dG, dH, cf, gh, bA, gi, dI, dJ, dK, gj, dL int32
	var dM, cg, dN, gk, bB, gl, dO, dP, dQ, gm, dR, dS, ch, dT, ci, cj int32
	var ck, dU, dV, cl, dW, dX, cm, dY, dZ, gn, gp, d0, d1, gq, cn, d2 int32
	var gr, d3, co, bC, cp, d4, d5, cq, bD, d6, gs, cr, d7, bE, bF, d8 int32
	var d9, cs, ea, bG, gt, ct, cu, gu, ba, gv, gw, eb, ec, bb, ed, ee int32
	var ef, cv, gx, bH, gy, eg, eh, ei, ej, gz, bc, gA, gB, ek, el, bd int32
	var gC int32
	var gD, gE, be, bf, c, d, e, f, g, h, i, P, as, Q, bI, em int64
	var R, at, en, S, au, C, T, bJ, av, bK, eo, U, aw, ep, V, ax int64
	var D, ay, W, az, X, aA, E, aB, Y, aC, Z, aD, F, aE, gF, gG int64
	var bg, bh, j, k, l, n, o, p, q, aa, aF, ab, bL, eq, ac, aG int64
	var er, ad, aH, G, ae, bM, aI, bN, es, af, aJ, et, ag, aK, H, aL int64
	var ah, aM, ai, aN, I, aO, aj, aP, ak, aQ, J, aR, gH, gI, gJ, gK int64
	var gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int64
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, eu, ha, hb, hc, hd, he, hf int64
	var hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv int64
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL int64
	var hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, cw int64
	var h1, ev, ew, bO, h2, h3, h4, h5, h6, h7, h8, h9, ia, cx, cy, ex int64
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il int64
	_, _, _ = e2, fz, f4
	K = 0
	ey = m.G0
	b = ey - 384
	m.G0 = b
	ez = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[0])))
	if cz != 0 {
		bP = cz
		goto E
	}
	eA = Fn267(m)
	a = m.M
	bP = eA
E:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(bP)))
	cA = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[1])))
	if cA != 0 {
		aS = cA
		goto F
	}
	eE = Fn268(m)
	a = m.M
	aS = eE
F:
	bQ = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	eG = m.T0[eF].(func(*base.Module, int32) int32)(m, eD)
	a = m.M
	gD = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b))) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gE
	be = *(*int64)(unsafe.Add(a, uint32(aS+8)))
	bf = be ^ base.I64_extend_i32_u(eG)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	P = -6364136223846793006
	as = (bf<<(uint(c)%64) | bf&d<<(uint(e)%64) | (bf&f<<(uint(g)%64) | bf&h<<(uint(i)%64)) | (int64(uint64(be)>>(uint(i)%64))&h | int64(uint64(be)>>(uint(g)%64))&f | (int64(uint64(be)>>(uint(e)%64))&d | int64(uint64(be)>>(uint(c)%64))))) * P
	Q = 3278503208170049880
	bI = as<<(uint(c)%64) | as&d<<(uint(e)%64) | (as&f<<(uint(g)%64) | as&h<<(uint(i)%64)) | (int64(uint64(as)>>(uint(i)%64))&h | int64(uint64(as)>>(uint(g)%64))&f | (int64(uint64(as)>>(uint(e)%64))&d | int64(uint64(as)>>(uint(c)%64)))) ^ bf*Q
	em = *(*int64)(unsafe.Add(a, uint32(aS)+56))
	R = bI ^ em
	at = (R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64))))) * P
	en = *(*int64)(unsafe.Add(a, uint32(aS)+32))
	S = R*Q ^ (at<<(uint(c)%64) | at&d<<(uint(e)%64) | (at&f<<(uint(g)%64) | at&h<<(uint(i)%64)) | (int64(uint64(at)>>(uint(i)%64))&h | int64(uint64(at)>>(uint(g)%64))&f | (int64(uint64(at)>>(uint(e)%64))&d | int64(uint64(at)>>(uint(c)%64))))) ^ en
	au = (S<<(uint(c)%64) | S&d<<(uint(e)%64) | (S&f<<(uint(g)%64) | S&h<<(uint(i)%64)) | (int64(uint64(S)>>(uint(i)%64))&h | int64(uint64(S)>>(uint(g)%64))&f | (int64(uint64(S)>>(uint(e)%64))&d | int64(uint64(S)>>(uint(c)%64))))) * P
	C = au<<(uint(c)%64) | au&d<<(uint(e)%64) | (au&f<<(uint(g)%64) | au&h<<(uint(i)%64)) | (int64(uint64(au)>>(uint(i)%64))&h | int64(uint64(au)>>(uint(g)%64))&f | (int64(uint64(au)>>(uint(e)%64))&d | int64(uint64(au)>>(uint(c)%64)))) ^ S*Q
	T = *(*int64)(unsafe.Add(a, uint32(aS)))
	bJ = T ^ -1
	av = (C<<(uint(c)%64) | C&d<<(uint(e)%64) | (C&f<<(uint(g)%64) | C&h<<(uint(i)%64)) | (int64(uint64(C)>>(uint(i)%64))&h | int64(uint64(C)>>(uint(g)%64))&f | (int64(uint64(C)>>(uint(e)%64))&d | int64(uint64(C)>>(uint(c)%64))))) * bJ
	bK = T<<(uint(c)%64) | T&d<<(uint(e)%64) | (T&f<<(uint(g)%64) | T&h<<(uint(i)%64)) | (int64(uint64(T)>>(uint(i)%64))&h | int64(uint64(T)>>(uint(g)%64))&f | (int64(uint64(T)>>(uint(e)%64))&d | int64(uint64(T)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_rotl(av<<(uint(c)%64)|av&d<<(uint(e)%64)|(av&f<<(uint(g)%64)|av&h<<(uint(i)%64))|(int64(uint64(av)>>(uint(i)%64))&h|int64(uint64(av)>>(uint(g)%64))&f|(int64(uint64(av)>>(uint(e)%64))&d|int64(uint64(av)>>(uint(c)%64))))^C*bK, C)
	eo = *(*int64)(unsafe.Add(a, uint32(aS)+48))
	U = bI ^ eo
	aw = (U<<(uint(c)%64) | U&d<<(uint(e)%64) | (U&f<<(uint(g)%64) | U&h<<(uint(i)%64)) | (int64(uint64(U)>>(uint(i)%64))&h | int64(uint64(U)>>(uint(g)%64))&f | (int64(uint64(U)>>(uint(e)%64))&d | int64(uint64(U)>>(uint(c)%64))))) * P
	ep = *(*int64)(unsafe.Add(a, uint32(aS)+40))
	V = U*Q ^ (aw<<(uint(c)%64) | aw&d<<(uint(e)%64) | (aw&f<<(uint(g)%64) | aw&h<<(uint(i)%64)) | (int64(uint64(aw)>>(uint(i)%64))&h | int64(uint64(aw)>>(uint(g)%64))&f | (int64(uint64(aw)>>(uint(e)%64))&d | int64(uint64(aw)>>(uint(c)%64))))) ^ ep
	ax = (V<<(uint(c)%64) | V&d<<(uint(e)%64) | (V&f<<(uint(g)%64) | V&h<<(uint(i)%64)) | (int64(uint64(V)>>(uint(i)%64))&h | int64(uint64(V)>>(uint(g)%64))&f | (int64(uint64(V)>>(uint(e)%64))&d | int64(uint64(V)>>(uint(c)%64))))) * P
	D = ax<<(uint(c)%64) | ax&d<<(uint(e)%64) | (ax&f<<(uint(g)%64) | ax&h<<(uint(i)%64)) | (int64(uint64(ax)>>(uint(i)%64))&h | int64(uint64(ax)>>(uint(g)%64))&f | (int64(uint64(ax)>>(uint(e)%64))&d | int64(uint64(ax)>>(uint(c)%64)))) ^ V*Q
	ay = (D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))) * bJ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_rotl(ay<<(uint(c)%64)|ay&d<<(uint(e)%64)|(ay&f<<(uint(g)%64)|ay&h<<(uint(i)%64))|(int64(uint64(ay)>>(uint(i)%64))&h|int64(uint64(ay)>>(uint(g)%64))&f|(int64(uint64(ay)>>(uint(e)%64))&d|int64(uint64(ay)>>(uint(c)%64))))^D*bK, D)
	W = bI ^ ep
	az = (W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(W)>>(uint(i)%64))&h | int64(uint64(W)>>(uint(g)%64))&f | (int64(uint64(W)>>(uint(e)%64))&d | int64(uint64(W)>>(uint(c)%64))))) * P
	X = em ^ (W*Q ^ (az<<(uint(c)%64) | az&d<<(uint(e)%64) | (az&f<<(uint(g)%64) | az&h<<(uint(i)%64)) | (int64(uint64(az)>>(uint(i)%64))&h | int64(uint64(az)>>(uint(g)%64))&f | (int64(uint64(az)>>(uint(e)%64))&d | int64(uint64(az)>>(uint(c)%64))))))
	aA = (X<<(uint(c)%64) | X&d<<(uint(e)%64) | (X&f<<(uint(g)%64) | X&h<<(uint(i)%64)) | (int64(uint64(X)>>(uint(i)%64))&h | int64(uint64(X)>>(uint(g)%64))&f | (int64(uint64(X)>>(uint(e)%64))&d | int64(uint64(X)>>(uint(c)%64))))) * P
	E = aA<<(uint(c)%64) | aA&d<<(uint(e)%64) | (aA&f<<(uint(g)%64) | aA&h<<(uint(i)%64)) | (int64(uint64(aA)>>(uint(i)%64))&h | int64(uint64(aA)>>(uint(g)%64))&f | (int64(uint64(aA)>>(uint(e)%64))&d | int64(uint64(aA)>>(uint(c)%64)))) ^ X*Q
	aB = (E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))) * bJ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(aB<<(uint(c)%64)|aB&d<<(uint(e)%64)|(aB&f<<(uint(g)%64)|aB&h<<(uint(i)%64))|(int64(uint64(aB)>>(uint(i)%64))&h|int64(uint64(aB)>>(uint(g)%64))&f|(int64(uint64(aB)>>(uint(e)%64))&d|int64(uint64(aB)>>(uint(c)%64))))^E*bK, E)
	Y = bI ^ en
	aC = (Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64))))) * P
	Z = eo ^ (Y*Q ^ (aC<<(uint(c)%64) | aC&d<<(uint(e)%64) | (aC&f<<(uint(g)%64) | aC&h<<(uint(i)%64)) | (int64(uint64(aC)>>(uint(i)%64))&h | int64(uint64(aC)>>(uint(g)%64))&f | (int64(uint64(aC)>>(uint(e)%64))&d | int64(uint64(aC)>>(uint(c)%64))))))
	aD = (Z<<(uint(c)%64) | Z&d<<(uint(e)%64) | (Z&f<<(uint(g)%64) | Z&h<<(uint(i)%64)) | (int64(uint64(Z)>>(uint(i)%64))&h | int64(uint64(Z)>>(uint(g)%64))&f | (int64(uint64(Z)>>(uint(e)%64))&d | int64(uint64(Z)>>(uint(c)%64))))) * P
	F = aD<<(uint(c)%64) | aD&d<<(uint(e)%64) | (aD&f<<(uint(g)%64) | aD&h<<(uint(i)%64)) | (int64(uint64(aD)>>(uint(i)%64))&h | int64(uint64(aD)>>(uint(g)%64))&f | (int64(uint64(aD)>>(uint(e)%64))&d | int64(uint64(aD)>>(uint(c)%64)))) ^ Z*Q
	aE = (F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))) * bJ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_rotl(aE<<(uint(c)%64)|aE&d<<(uint(e)%64)|(aE&f<<(uint(g)%64)|aE&h<<(uint(i)%64))|(int64(uint64(aE)>>(uint(i)%64))&h|int64(uint64(aE)>>(uint(g)%64))&f|(int64(uint64(aE)>>(uint(e)%64))&d|int64(uint64(aE)>>(uint(c)%64))))^F*bK, F)
	cB = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[0])))
	if cB != 0 {
		bR = cB
		goto G
	}
	eH = Fn267(m)
	a = m.M
	bR = eH
G:
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(bR)))
	cC = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[1])))
	if cC != 0 {
		aT = cC
		goto H
	}
	eL = Fn268(m)
	a = m.M
	aT = eL
H:
	cD = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	eN = m.T0[eM].(func(*base.Module, int32) int32)(m, eK)
	a = m.M
	gF = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gG
	bg = *(*int64)(unsafe.Add(a, uint32(aT+8)))
	bh = bg ^ base.I64_extend_i32_u(eN)
	j = 56
	k = 65280
	l = 40
	n = 16711680
	o = 24
	p = 4278190080
	q = 8
	aa = -6364136223846793006
	aF = (bh<<(uint(j)%64) | bh&k<<(uint(l)%64) | (bh&n<<(uint(o)%64) | bh&p<<(uint(q)%64)) | (int64(uint64(bg)>>(uint(q)%64))&p | int64(uint64(bg)>>(uint(o)%64))&n | (int64(uint64(bg)>>(uint(l)%64))&k | int64(uint64(bg)>>(uint(j)%64))))) * aa
	ab = 3278503208170049880
	bL = aF<<(uint(j)%64) | aF&k<<(uint(l)%64) | (aF&n<<(uint(o)%64) | aF&p<<(uint(q)%64)) | (int64(uint64(aF)>>(uint(q)%64))&p | int64(uint64(aF)>>(uint(o)%64))&n | (int64(uint64(aF)>>(uint(l)%64))&k | int64(uint64(aF)>>(uint(j)%64)))) ^ bh*ab
	eq = *(*int64)(unsafe.Add(a, uint32(aT)+56))
	ac = bL ^ eq
	aG = (ac<<(uint(j)%64) | ac&k<<(uint(l)%64) | (ac&n<<(uint(o)%64) | ac&p<<(uint(q)%64)) | (int64(uint64(ac)>>(uint(q)%64))&p | int64(uint64(ac)>>(uint(o)%64))&n | (int64(uint64(ac)>>(uint(l)%64))&k | int64(uint64(ac)>>(uint(j)%64))))) * aa
	er = *(*int64)(unsafe.Add(a, uint32(aT)+32))
	ad = ac*ab ^ (aG<<(uint(j)%64) | aG&k<<(uint(l)%64) | (aG&n<<(uint(o)%64) | aG&p<<(uint(q)%64)) | (int64(uint64(aG)>>(uint(q)%64))&p | int64(uint64(aG)>>(uint(o)%64))&n | (int64(uint64(aG)>>(uint(l)%64))&k | int64(uint64(aG)>>(uint(j)%64))))) ^ er
	aH = (ad<<(uint(j)%64) | ad&k<<(uint(l)%64) | (ad&n<<(uint(o)%64) | ad&p<<(uint(q)%64)) | (int64(uint64(ad)>>(uint(q)%64))&p | int64(uint64(ad)>>(uint(o)%64))&n | (int64(uint64(ad)>>(uint(l)%64))&k | int64(uint64(ad)>>(uint(j)%64))))) * aa
	G = aH<<(uint(j)%64) | aH&k<<(uint(l)%64) | (aH&n<<(uint(o)%64) | aH&p<<(uint(q)%64)) | (int64(uint64(aH)>>(uint(q)%64))&p | int64(uint64(aH)>>(uint(o)%64))&n | (int64(uint64(aH)>>(uint(l)%64))&k | int64(uint64(aH)>>(uint(j)%64)))) ^ ad*ab
	ae = *(*int64)(unsafe.Add(a, uint32(aT)))
	bM = ae ^ -1
	aI = (G<<(uint(j)%64) | G&k<<(uint(l)%64) | (G&n<<(uint(o)%64) | G&p<<(uint(q)%64)) | (int64(uint64(G)>>(uint(q)%64))&p | int64(uint64(G)>>(uint(o)%64))&n | (int64(uint64(G)>>(uint(l)%64))&k | int64(uint64(G)>>(uint(j)%64))))) * bM
	bN = ae<<(uint(j)%64) | ae&k<<(uint(l)%64) | (ae&n<<(uint(o)%64) | ae&p<<(uint(q)%64)) | (int64(uint64(ae)>>(uint(q)%64))&p | int64(uint64(ae)>>(uint(o)%64))&n | (int64(uint64(ae)>>(uint(l)%64))&k | int64(uint64(ae)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_rotl(aI<<(uint(j)%64)|aI&k<<(uint(l)%64)|(aI&n<<(uint(o)%64)|aI&p<<(uint(q)%64))|(int64(uint64(aI)>>(uint(q)%64))&p|int64(uint64(aI)>>(uint(o)%64))&n|(int64(uint64(aI)>>(uint(l)%64))&k|int64(uint64(aI)>>(uint(j)%64))))^G*bN, G)
	es = *(*int64)(unsafe.Add(a, uint32(aT)+48))
	af = bL ^ es
	aJ = (af<<(uint(j)%64) | af&k<<(uint(l)%64) | (af&n<<(uint(o)%64) | af&p<<(uint(q)%64)) | (int64(uint64(af)>>(uint(q)%64))&p | int64(uint64(af)>>(uint(o)%64))&n | (int64(uint64(af)>>(uint(l)%64))&k | int64(uint64(af)>>(uint(j)%64))))) * aa
	et = *(*int64)(unsafe.Add(a, uint32(aT)+40))
	ag = af*ab ^ (aJ<<(uint(j)%64) | aJ&k<<(uint(l)%64) | (aJ&n<<(uint(o)%64) | aJ&p<<(uint(q)%64)) | (int64(uint64(aJ)>>(uint(q)%64))&p | int64(uint64(aJ)>>(uint(o)%64))&n | (int64(uint64(aJ)>>(uint(l)%64))&k | int64(uint64(aJ)>>(uint(j)%64))))) ^ et
	aK = (ag<<(uint(j)%64) | ag&k<<(uint(l)%64) | (ag&n<<(uint(o)%64) | ag&p<<(uint(q)%64)) | (int64(uint64(ag)>>(uint(q)%64))&p | int64(uint64(ag)>>(uint(o)%64))&n | (int64(uint64(ag)>>(uint(l)%64))&k | int64(uint64(ag)>>(uint(j)%64))))) * aa
	H = aK<<(uint(j)%64) | aK&k<<(uint(l)%64) | (aK&n<<(uint(o)%64) | aK&p<<(uint(q)%64)) | (int64(uint64(aK)>>(uint(q)%64))&p | int64(uint64(aK)>>(uint(o)%64))&n | (int64(uint64(aK)>>(uint(l)%64))&k | int64(uint64(aK)>>(uint(j)%64)))) ^ ag*ab
	aL = (H<<(uint(j)%64) | H&k<<(uint(l)%64) | (H&n<<(uint(o)%64) | H&p<<(uint(q)%64)) | (int64(uint64(H)>>(uint(q)%64))&p | int64(uint64(H)>>(uint(o)%64))&n | (int64(uint64(H)>>(uint(l)%64))&k | int64(uint64(H)>>(uint(j)%64))))) * bM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_rotl(aL<<(uint(j)%64)|aL&k<<(uint(l)%64)|(aL&n<<(uint(o)%64)|aL&p<<(uint(q)%64))|(int64(uint64(aL)>>(uint(q)%64))&p|int64(uint64(aL)>>(uint(o)%64))&n|(int64(uint64(aL)>>(uint(l)%64))&k|int64(uint64(aL)>>(uint(j)%64))))^H*bN, H)
	ah = bL ^ et
	aM = (ah<<(uint(j)%64) | ah&k<<(uint(l)%64) | (ah&n<<(uint(o)%64) | ah&p<<(uint(q)%64)) | (int64(uint64(ah)>>(uint(q)%64))&p | int64(uint64(ah)>>(uint(o)%64))&n | (int64(uint64(ah)>>(uint(l)%64))&k | int64(uint64(ah)>>(uint(j)%64))))) * aa
	ai = eq ^ (ah*ab ^ (aM<<(uint(j)%64) | aM&k<<(uint(l)%64) | (aM&n<<(uint(o)%64) | aM&p<<(uint(q)%64)) | (int64(uint64(aM)>>(uint(q)%64))&p | int64(uint64(aM)>>(uint(o)%64))&n | (int64(uint64(aM)>>(uint(l)%64))&k | int64(uint64(aM)>>(uint(j)%64))))))
	aN = (ai<<(uint(j)%64) | ai&k<<(uint(l)%64) | (ai&n<<(uint(o)%64) | ai&p<<(uint(q)%64)) | (int64(uint64(ai)>>(uint(q)%64))&p | int64(uint64(ai)>>(uint(o)%64))&n | (int64(uint64(ai)>>(uint(l)%64))&k | int64(uint64(ai)>>(uint(j)%64))))) * aa
	I = aN<<(uint(j)%64) | aN&k<<(uint(l)%64) | (aN&n<<(uint(o)%64) | aN&p<<(uint(q)%64)) | (int64(uint64(aN)>>(uint(q)%64))&p | int64(uint64(aN)>>(uint(o)%64))&n | (int64(uint64(aN)>>(uint(l)%64))&k | int64(uint64(aN)>>(uint(j)%64)))) ^ ai*ab
	aO = (I<<(uint(j)%64) | I&k<<(uint(l)%64) | (I&n<<(uint(o)%64) | I&p<<(uint(q)%64)) | (int64(uint64(I)>>(uint(q)%64))&p | int64(uint64(I)>>(uint(o)%64))&n | (int64(uint64(I)>>(uint(l)%64))&k | int64(uint64(I)>>(uint(j)%64))))) * bM
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_rotl(aO<<(uint(j)%64)|aO&k<<(uint(l)%64)|(aO&n<<(uint(o)%64)|aO&p<<(uint(q)%64))|(int64(uint64(aO)>>(uint(q)%64))&p|int64(uint64(aO)>>(uint(o)%64))&n|(int64(uint64(aO)>>(uint(l)%64))&k|int64(uint64(aO)>>(uint(j)%64))))^I*bN, I)
	aj = bL ^ er
	aP = (aj<<(uint(j)%64) | aj&k<<(uint(l)%64) | (aj&n<<(uint(o)%64) | aj&p<<(uint(q)%64)) | (int64(uint64(aj)>>(uint(q)%64))&p | int64(uint64(aj)>>(uint(o)%64))&n | (int64(uint64(aj)>>(uint(l)%64))&k | int64(uint64(aj)>>(uint(j)%64))))) * aa
	ak = es ^ (aj*ab ^ (aP<<(uint(j)%64) | aP&k<<(uint(l)%64) | (aP&n<<(uint(o)%64) | aP&p<<(uint(q)%64)) | (int64(uint64(aP)>>(uint(q)%64))&p | int64(uint64(aP)>>(uint(o)%64))&n | (int64(uint64(aP)>>(uint(l)%64))&k | int64(uint64(aP)>>(uint(j)%64))))))
	aQ = (ak<<(uint(j)%64) | ak&k<<(uint(l)%64) | (ak&n<<(uint(o)%64) | ak&p<<(uint(q)%64)) | (int64(uint64(ak)>>(uint(q)%64))&p | int64(uint64(ak)>>(uint(o)%64))&n | (int64(uint64(ak)>>(uint(l)%64))&k | int64(uint64(ak)>>(uint(j)%64))))) * aa
	J = aQ<<(uint(j)%64) | aQ&k<<(uint(l)%64) | (aQ&n<<(uint(o)%64) | aQ&p<<(uint(q)%64)) | (int64(uint64(aQ)>>(uint(q)%64))&p | int64(uint64(aQ)>>(uint(o)%64))&n | (int64(uint64(aQ)>>(uint(l)%64))&k | int64(uint64(aQ)>>(uint(j)%64)))) ^ ak*ab
	aR = (J<<(uint(j)%64) | J&k<<(uint(l)%64) | (J&n<<(uint(o)%64) | J&p<<(uint(q)%64)) | (int64(uint64(J)>>(uint(q)%64))&p | int64(uint64(J)>>(uint(o)%64))&n | (int64(uint64(J)>>(uint(l)%64))&k | int64(uint64(J)>>(uint(j)%64))))) * bM
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_rotl(aR<<(uint(j)%64)|aR&k<<(uint(l)%64)|(aR&n<<(uint(o)%64)|aR&p<<(uint(q)%64))|(int64(uint64(aR)>>(uint(q)%64))&p|int64(uint64(aR)>>(uint(o)%64))&n|(int64(uint64(aR)>>(uint(l)%64))&k|int64(uint64(aR)>>(uint(j)%64))))^J*bN, J)
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		goto I
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 17179869184
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == bS {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 17179869184
	gH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gI
	cE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cE != eO {
		goto K
	}
	cF = 0
	d3 = bS
	co = cF
	bC = cF
	cp = K
	d4 = K
	d5 = K
L:
	Fn1797(m, b+120)
	a = m.M
	if bC == 1 {
		cq = bC
		goto p
	}
	if co == 1 {
		cq = bC
		goto p
	}
	cq = 2
p:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gs != 0 {
		goto M
	}
	cr = 0
	if bD != 0 {
		goto N
	}
	bE = cr
i:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if d9 != 0 {
		goto O
	}
	cs = 0
	if bF == cs {
		goto q
	}
	ea = bF << 4
	if ea+bF == -25 {
		goto q
	}
	m.Env.Free(m, d8-ea+-16)
	a = m.M
	ct = cs
	cu = cp
r:
	gu = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if gu == 0 {
		goto P
	}
	bb = A
e:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+100))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if d3 == 0 {
		goto Q
	}
	ej = ed
	ex = cx
R:
	gz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if gz == 0 {
		goto S
	}
	bd = y
f:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = gC
	ib = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = ib
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bE
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(l0))) = cq
	ic = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ih
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = d9
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cu
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ct
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bb
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = ex
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = ej
	ii = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = il
j:
	m.G0 = b + 384
	return
g:
	Fn1797(m, b+120)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dG == 0 {
		goto T
	}
	dH = dG
	cf = dF
U:
	gh = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(cf)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[99])))
	if 0 < gi {
		goto V
	}
	Fn224(m, bA)
	a = m.M
k:
	dK = dH + -1
	if dK != 0 {
		dH = dK
		cf = cf + 4
		goto U
	}
T:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if gj == 0 {
		goto W
	}
	m.Env.Free(m, dF)
	a = m.M
W:
	dL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dL {
		goto s
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dM
	if dM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if L == 0 {
		goto X
	}
	cg = N
	dN = L
Y:
	gk = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(cg)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[99])))
	if 0 < gl {
		goto Z
	}
	Fn224(m, bB)
	a = m.M
l:
	dQ = dN + -1
	if dQ != 0 {
		cg = cg + 8
		dN = dQ
		goto Y
	}
X:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if gm == 0 {
		goto aa
	}
	m.Env.Free(m, N)
	a = m.M
aa:
	dR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dR {
		goto t
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dS
	if dS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ch == 0 {
		goto u
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dT == 0 {
		goto ab
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+48))
	h0 = *(*int64)(unsafe.Add(a, uint32(ci)))
	cj = ci
	ck = ci + 8
	dU = dT
	cw = (h0 ^ -1) & -9187201950435737472
ac:
	if cw != 0 {
		cm = cj
		dY = ck
		bO = cw
		goto ad
	}
	dV = cj
	cl = ck
ae:
	dW = cl + 8
	dX = dV + -128
	h1 = *(*int64)(unsafe.Add(a, uint32(cl)))
	ev = -9187201950435737472
	ew = h1 & ev
	if ew == ev {
		dV = dX
		cl = dW
		goto ae
	}
	cm = dX
	dY = dW
	bO = ew ^ -9187201950435737472
ad:
	dZ = cm - base.I32_wrap_i64(base.I64_ctz(bO))<<1&240
	gn = *(*int32)(unsafe.Add(a, uint32(dZ+-16)))
	if gn == 0 {
		goto af
	}
	gp = *(*int32)(unsafe.Add(a, uint32(dZ+-12)))
	m.Env.Free(m, gp)
	a = m.M
af:
	d0 = dU + -1
	if d0 != 0 {
		cj = cm
		ck = dY
		dU = d0
		cw = (bO + -1) & bO
		goto ac
	}
ab:
	d1 = ch << 4
	if d1+ch == -25 {
		goto u
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.Env.Free(m, gq-d1+-16)
	a = m.M
u:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cn == 0 {
		goto j
	}
	d2 = cn << 4
	if d2+cn == -25 {
		goto j
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b)))
	m.Env.Free(m, gr-d2+-16)
	a = m.M
	goto j
d:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dD = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dD {
		goto g
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = dE
	if dE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	goto g
I:
	gg = m.G1
	Fn167(m, gg+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	gf = m.G1
	Fn167(m, gf+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	r = b + 336
	bT = 0
	bi = cE
	L = bT
	bU = bT
	bV = bT
	N = 4
	bj = K
	bW = K
	bX = K
	aU = K
	aV = K
	aW = K
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bi + 8
	eP = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eQ
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z != eR {
		goto v
	}
	bk = b + 108
	eS = m.G0
	aX = eS - 16
	m.G0 = aX
	bY = 4
	cG = *(*int32)(unsafe.Add(a, uint32(bk)))
	eT = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	cH = cG << 1
	if uint32(bY) < uint32(cH) {
		goto ah
	}
	bZ = bY
ai:
	cI = 4
	Fn3040(m, aX+bY, cG, eT, bZ, cI, cI)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if eU != 1 {
		goto aj
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	Fn257(m, eV, eW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(eY+z<<2))) = eP
	cJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z + cJ
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn1697(m, b+288, eZ, cJ)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if e0 != -1 {
		goto ak
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+292)))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a2 = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(z))
	a = m.M
	if a2 == 0 {
		goto al
	}
	b0 = m.Env.PyDict_SetItem(m, y, e1, a2)
	a = m.M
	e2 = base.B2i32(-1 < b0)
	if -1 < b0 {
		cO = bj
		goto am
	}
	bm = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bm == 0 {
		goto an
	}
	cK = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[16])))
	if e4 == 2 {
		goto ao
	}
	Fn187(m, b+383)
	a = m.M
ao:
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[17])))
	if e3 == e6 {
		goto ap
	}
	cL = 0
	e7 = m.G0
	cM = 48
	t = e7 - cM
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(cL)
	*(*uint8)(unsafe.Add(a, uint32(t)+36)) = uint8(cL)
	e8 = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+47)) = uint8(e8)
	Fn3039(m, t+36, t+47)
	a = m.M
	gJ = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = gM
	m.G0 = t + cM
	gN = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gQ
	cN = cK
aq:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gU
	cO = cN
am:
	cP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
w:
	if -1 < b0 {
		goto ar
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gY
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
ah:
	bZ = cH
	goto ai
aj:
	eX = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bZ
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = eX
	m.G0 = aX + 16
	goto v
x:
	s = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fa = m.G30
	if cV == fa {
		goto as
	}
	fb = m.G6
	if cV == fb {
		goto at
	}
	fc = m.G6
	a3 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < a3 {
		goto m
	}
	fd = m.G6
	*(*int32)(unsafe.Add(a, uint32(fd))) = a3 + 1
	if a3 == 1073741823 {
		goto m
	}
	fe = m.G6
	*(*int32)(unsafe.Add(a, uint32(fe))) = a3
	if a3 != 0 {
		goto m
	}
	ff = m.G6
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
m:
	B = m.Env.Malloc(m, int32(72))
	a = m.M
	if B == 0 {
		goto au
	}
	cW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cW + 1
av:
	a4 = m.G1
	gZ = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(r))) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = g3
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = s
	cX = -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cX
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(B)+48)) = g9
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4294967296
	Fn1261(m, b+144)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a5 = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(z))
	a = m.M
	if a5 != 0 {
		goto aw
	}
	fh = m.G1
	Fn167(m, fh+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn1261(m, b+288)
	a = m.M
	b1 = bU
	b2 = bV
	aY = bj
	b3 = bW
	b4 = bX
	goto x
ap:
	Fn193(m, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	e9 = m.G1
	Fn167(m, e9+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn189(m, b+144)
	a = m.M
	cN = bj
	goto aq
ar:
	if bl != 0 {
		goto ax
	}
	cR = bV
ay:
	if bl != 0 {
		goto az
	}
	cS = bW
aA:
	if bl != 0 {
		goto aB
	}
	cT = 1
aC:
	if bl != 0 {
		goto aD
	}
	cU = z
aE:
	b1 = cT
	b2 = cR
	aY = cO
	b3 = cS
	b4 = cU
	goto x
ax:
	cR = 1
	goto ay
az:
	cS = z
	goto aA
aB:
	cT = bU
	goto aC
aD:
	cU = bX
	goto aE
h:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dC == ge {
		d3 = a8
		co = b1
		bC = b2
		cp = a9
		d4 = b3
		d5 = b4
		goto L
	}
	bi = dC
	L = a8
	bU = b1
	bV = b2
	N = bw
	bj = a9
	bW = b3
	bX = b4
	aU = bx
	aV = by
	aW = bz
	goto ag
a:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dA = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dA {
		a8 = am
		bw = an
		a9 = ao
		bx = ap
		by = aq
		bz = ar
		goto h
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = dB
	if dB != 0 {
		a8 = am
		bw = an
		a9 = ao
		bx = ap
		by = aq
		bz = ar
		goto h
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	a8 = am
	bw = an
	a9 = ao
	bx = ap
	by = aq
	bz = ar
	goto h
aF:
	Fn193(m, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	gd = m.G1
	Fn167(m, gd+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn193(m, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn193(m, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	gc = m.G1
	Fn167(m, gc+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn194(m, 1, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn1702(m, b, eu, z)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a7 = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(z))
	a = m.M
	if a7 == 0 {
		goto aG
	}
	cc = m.Env.PyDict_SetItem(m, y, f3, a7)
	a = m.M
	f4 = base.B2i32(-1 < cc)
	if -1 < cc {
		goto aM
	}
	bv = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bv == 0 {
		goto aN
	}
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[16])))
	if f7 == 2 {
		goto aO
	}
	Fn187(m, b+383)
	a = m.M
aO:
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[17])))
	if f6 == f9 {
		goto aF
	}
	dw = 0
	ga = m.G0
	dx = 48
	x = ga - dx
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = bv
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(dw)
	*(*uint8)(unsafe.Add(a, uint32(x)+36)) = uint8(dw)
	gb = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+47)) = uint8(gb)
	Fn3039(m, x+36, x+47)
	a = m.M
	hK = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = hN
	m.G0 = x + dx
	hO = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hR
aP:
	hS = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hV
aM:
	dy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dy {
		goto z
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dz
	if dz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
z:
	if -1 < cc {
		am = L
		an = N
		ao = aY
		ap = aU
		aq = aV
		ar = aW
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
aQ:
	dr = 0
	fV = m.G0
	ds = 48
	w = fV - ds
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = bn
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(dr)
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(dr)
	fW = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+47)) = uint8(fW)
	Fn3039(m, w+36, w+47)
	a = m.M
	hC = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = hF
	m.G0 = w + ds
	fX = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if fX == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if cb == 0 {
		goto aR
	}
	dt = *(*int32)(unsafe.Add(a, uint32(a1)))
	if dt == 0 {
		goto aS
	}
	m.T0[dt].(func(*base.Module, int32))(m, cb)
	a = m.M
aS:
	fY = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if fY == 0 {
		goto b
	}
	m.Env.Free(m, cb)
	a = m.M
b:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn1701(m, b+328, A, f1, z)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if f2 == 0 {
		a8 = L
		bw = N
		a9 = aY
		bx = aU
		by = aV
		bz = aW
		goto h
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto g
aw:
	b6 = m.Env.PyDict_SetItem(m, A, fg, a5)
	a = m.M
	fz = base.B2i32(-1 < b6)
	if -1 < b6 {
		O = aU
		bt = aV
		a0 = aW
		goto aT
	}
	bs = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bs == 0 {
		goto aU
	}
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[16])))
	if fC == 2 {
		goto aV
	}
	Fn187(m, b+383)
	a = m.M
aV:
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[17])))
	if fB == fE {
		goto aH
	}
	dd = 0
	fF = m.G0
	de = 48
	v = fF - de
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = bs
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(dd)
	*(*uint8)(unsafe.Add(a, uint32(v)+36)) = uint8(dd)
	fG = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+47)) = uint8(fG)
	Fn3039(m, v+36, v+47)
	a = m.M
	hu = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = hx
	m.G0 = v + de
	hy = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hB
aW:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+304))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+308))
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+312))
	O = fJ
	bt = fH
	a0 = fI
aT:
	df = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < df {
		goto A
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dg
	if dg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
A:
	if -1 < b6 {
		am = L
		an = N
		ao = aY
		ap = O
		aq = bt
		ar = a0
		goto a
	}
	if bt == 0 {
		goto c
	}
	if a0 == 0 {
		goto aX
	}
	dh = *(*int32)(unsafe.Add(a, uint32(O)))
	if dh == 0 {
		goto aY
	}
	m.T0[dh].(func(*base.Module, int32))(m, a0)
	a = m.M
aY:
	fK = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if fK == 0 {
		goto c
	}
	m.Env.Free(m, a0)
	a = m.M
c:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dk = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dk {
		dl = b7
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dk + 1
	fN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dl = fN
aZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b8 != fO {
		goto B
	}
	bu = b + 96
	fP = m.G0
	aZ = fP - 16
	m.G0 = aZ
	b9 = 4
	dm = *(*int32)(unsafe.Add(a, uint32(bu)))
	fQ = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	dn = dm << 1
	if uint32(b9) < uint32(dn) {
		goto a0
	}
	ca = b9
a1:
	Fn259(m, aZ+b9, dm, fQ, ca, 4, 8)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if fR != 1 {
		goto a2
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	Fn257(m, fS, fT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	db = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < db {
		goto d
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dc
	if dc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = al
	Fn1699(m, b+48, b+328, z)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a6 = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(z))
	a = m.M
	if a6 == 0 {
		goto aJ
	}
	c2 = m.Env.PyDict_SetItem(m, y, fs, a6)
	a = m.M
	if -1 < c2 {
		br = aY
		goto a3
	}
	bq = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bq == 0 {
		goto a4
	}
	ft = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[16])))
	if fu == 2 {
		goto a5
	}
	Fn187(m, b+383)
	a = m.M
a5:
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[17])))
	if c3 == fw {
		goto aI
	}
	c4 = 0
	fx = m.G0
	c5 = 48
	u = fx - c5
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = bq
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(c4)
	*(*uint8)(unsafe.Add(a, uint32(u)+36)) = uint8(c4)
	fy = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+47)) = uint8(fy)
	Fn3039(m, u+36, u+47)
	a = m.M
	he = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = hh
	m.G0 = u + c5
	hi = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hl
	c6 = c3
a6:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hp
	br = c6
a3:
	c7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < c7 {
		goto D
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = c8
	if c8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
D:
	if c2 < 0 {
		goto a7
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c9 {
		am = L
		an = N
		ao = br
		ap = aU
		aq = aV
		ar = aW
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = da
	if da != 0 {
		am = L
		an = N
		ao = br
		ap = aU
		aq = aV
		ar = aW
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	am = L
	an = N
	ao = br
	ap = aU
	aq = aV
	ar = aW
	goto a
a8:
	bp = m.Env.Malloc(m, al)
	a = m.M
	if bp == 0 {
		goto aK
	}
	if al == 0 {
		b5 = bp
		goto n
	}
	base.MemoryCopy(m, bp, cZ, al)
	b5 = bp
	goto n
a9:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+340))
	ha = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hc
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c0
	fo = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(fo+291)<<32 | base.I64_extend_i32_u(b+140)
	fp = m.G1
	Fn214(m, b+328, fp+1430, b+184)
	a = m.M
	bo = m.Env.Malloc(m, int32(12))
	a = m.M
	if bo == 0 {
		goto aL
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = fq
	hd = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(bo))) = hd
	Fn1261(m, b+288)
	a = m.M
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(c1)
	fr = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fr + 493616
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c1
	goto C
as:
	eu = m.Env.PyLong_AsLongLong(m, s)
	a = m.M
	if eu != -1 {
		goto y
	}
	bn = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bn == 0 {
		goto y
	}
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[16])))
	if fk == 2 {
		goto ba
	}
	Fn187(m, b+383)
	a = m.M
ba:
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[17])))
	if fj != fm {
		goto aQ
	}
	Fn193(m, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cY {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cY + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = -4294967297
	Fn1265(m, b+328, s)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+336))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if c0 != -1 {
		goto a9
	}
	if al != 0 {
		goto a8
	}
	b5 = 1
	goto n
a4:
	Fn189(m, b+288)
	a = m.M
	c6 = aY
	goto a6
a7:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ht
	goto C
aU:
	Fn189(m, b+288)
	a = m.M
	goto aW
aX:
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[99])))
	if !(0 < fM) {
		Fn224(m, O)
		a = m.M
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < di {
		goto c
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dj
	if dj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
B:
	do = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dp = do + b8<<3
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(dp))) = dl
	dq = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dq
	am = dq
	an = do
	ao = aY
	ap = O
	aq = bt
	ar = a0
	goto a
a0:
	ca = dn
	goto a1
a2:
	fU = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	*(*int32)(unsafe.Add(a, uint32(bu))) = ca
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = fU
	m.G0 = aZ + 16
	goto B
aR:
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[99])))
	if !(0 < f0) {
		Fn224(m, a1)
		a = m.M
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < du {
		goto b
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dv
	if dv != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto b
aN:
	Fn189(m, b+288)
	a = m.M
	goto aP
V:
	dI = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dI {
		goto k
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = dJ
	if dJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto k
Z:
	dO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dO {
		goto l
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dP
	if dP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto l
M:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h6
	bE = d6
	goto i
N:
	d7 = bD << 4
	if d7+bD == -25 {
		bE = cr
		goto i
	}
	m.Env.Free(m, d6-d7+-16)
	a = m.M
	bE = cr
	goto i
q:
	ct = cs
	cu = cp
	goto r
O:
	bG = b + 64
	h7 = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(bG)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(bG)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ia
	gt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ct = d8
	cu = gt
	goto r
P:
	ba = 0
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[99])))
	if !(ba < gw) {
		Fn224(m, A)
		a = m.M
		bb = ba
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eb {
		bb = ba
		goto e
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ec
	if ec != 0 {
		bb = ba
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	bb = ba
	goto e
Q:
	ee = base.I32_wrap_i64(cx)
	cy = int64(uint64(cx) >> 32)
	if cy == 0 {
		goto bc
	}
	ef = base.I32_wrap_i64(cy)
	cv = ee
bd:
	gx = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(cv)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[99])))
	if 0 < gy {
		goto be
	}
	Fn224(m, bH)
	a = m.M
o:
	ei = ef + -1
	if ei != 0 {
		ef = ei
		cv = cv + 8
		goto bd
	}
bc:
	if ed == 0 {
		goto bf
	}
	m.Env.Free(m, ee)
	a = m.M
bf:
	ej = -1
	ex = cy
	goto R
be:
	eg = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eg {
		goto o
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = eh
	if eh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	goto o
S:
	bc = 0
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[99])))
	if !(bc < gB) {
		Fn224(m, y)
		a = m.M
		bd = bc
		goto f
	}
	ek = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ek {
		bd = bc
		goto f
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = el
	if el != 0 {
		bd = bc
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	bd = bc
	goto f
}
func Fn2775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e int32
	if l2 == -1 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	if c != 0 {
		return 1
	}
a:
	if l3 == 0 {
		return 0
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l0, l3, l4)
	a = m.M
	return e
}
