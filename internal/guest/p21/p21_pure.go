//go:build !arm64 && !amd64

package p21

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p20"
	"math"
	"unsafe"
)

func Fn4904(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b < 0 {
	} else {
		Fn12440(m)
		a = m.M
		c = Fn12344(m, b)
		a = m.M
		if c != 0 {
			*(*int32)(unsafe.Add(a, _consts[1])) = c
		} else {
		}
		*(*int32)(unsafe.Add(a, _consts[0])) = -1
	}
	return
}
func Fn9139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var mE, b, mF, da, eY, eZ, mG, ap, db, e0, e1, mH, e2, e3, dc, dd int32
	var mI, mJ, mK, mL, mM, de, mN, e4, e5, e6, e7, mO, df, bo, mP, mQ int32
	var mR, e8, mS, mT, e9, mU, dg, mV, mW, fa, fb, mX, d, mY, mZ, m0 int32
	var m1, fc, fd, m2, bp, m3, m4, fe, ff, m5, e, m6, m7, m8, m9, fg int32
	var fh, na, fi, dh, fj, di, dj, fk, fl, fm, dk, fn, nb, fo, dl, dm int32
	var fp, fq, nc, f, nd, ne, nf, ng, fr, fs, nh, D, ni, nj, ft, fu int32
	var nk, g, nl, nm, nn, no, fv, fw, np, I, nq, nr, fx, fy, ns, h int32
	var nt, nu, nv, nw, fz, fA, nx, W, dn, fB, do, dp, fC, fD, fE, dq int32
	var fF, ny, fG, dr, ds, fH, fI, nz, i, nA, nB, nC, nD, fJ, fK, nE int32
	var X, dt, fL, du, dv, fM, fN, fO, dw, fP, nF, fQ, dx, dy, fR, fS int32
	var nG, j, nH, nI, nJ, nK, fT, fU, nL, fV, dz, nM, nN, fW, bq, nO int32
	var nP, nQ, nR, az, fX, fY, nS, nT, nU, nV, br, fZ, nW, f0, E, nX int32
	var ag, nY, nZ, f1, f2, n0, k, n1, n2, n3, n4, f3, f4, n5, O, dA int32
	var f5, dB, dC, f6, f7, f8, dD, f9, n6, ga, dE, dF, gb, aA, gc, bs int32
	var gd, ge, dG, n7, n8, Y, n9, gf, oa, ob, J, gg, gh, oc, gi, od int32
	var gj, oe, gk, of, gl, og, oh, gm, aB, gn, oi, l, oj, ok, ol, om int32
	var gp, gq, on, gr, oo, op, F, oq, or, aC, gs, os, n, ot, ou, ov int32
	var ow, gt, gu, ox, gv, oy, oz, G, oA, oB, aD, gw, oC, o, oD, oE int32
	var oF, oG, gx, gy, oH, gz, oI, oJ, H, oK, oL, aE, gA, oM, p, oN int32
	var oO, oP, oQ, gB, gC, oR, oS, a3, dH, oT, aF, oU, gD, oV, oW, oX int32
	var oY, gE, gF, aG, oZ, aH, o0, P, gG, gH, bt, o1, gI, gJ, gK, gL int32
	var bu, o2, gM, o3, o4, o5, o6, o7, gN, o8, o9, aq, gO, gP, pa, pb int32
	var pc, pd, gQ, pe, pf, C, pg, dI, bv, ph, pi, pj, aI, bw, gR, pk int32
	var pl, gS, aJ, gT, bx, gU, gV, gW, aK, pm, w, pn, po, pp, gX, gY int32
	var pq, pr, gZ, g0, g1, g2, ps, pt, pu, g3, pv, pw, ar, g4, g5, px int32
	var py, pz, pA, g6, pB, pC, a4, pD, dJ, by, pE, pF, pG, dK, pH, g7 int32
	var pI, Z, pJ, g8, pK, pL, K, g9, ha, pM, hb, pN, hc, pO, hd, pP int32
	var he, pQ, pR, hf, aL, hg, pS, q, pT, pU, pV, pW, hh, hi, pX, pY int32
	var pZ, p0, hj, p1, p2, as, hk, hl, p3, p4, p5, p6, hm, p7, p8, a5 int32
	var p9, dL, bz, qa, qb, qc, aM, bA, hn, a6, qd, s, a7, ho, hp, qe int32
	var qf, qg, qh, qi, hq, hr, hs, ht, qj, qk, bB, dM, hu, dN, dO, hv int32
	var hw, hx, dP, hy, ql, hz, dQ, dR, hA, hB, qm, r, qn, qo, qp, qq int32
	var hC, hD, qr, qs, at, qt, qu, qv, qw, t, qx, qy, qz, hE, qA, dS int32
	var hF, aN, qB, bC, hG, qC, bD, qD, dT, hH, qE, qF, qG, qH, qI, dU int32
	var hI, qJ, dV, qK, hJ, qL, qM, qN, qO, dW, hK, qP, dX, qQ, hL, au int32
	var dY, qR, bE, qS, a8, bF, qT, qU, qV, a9, qW, hM, qX, dZ, hN, qY int32
	var d0, qZ, hO, hP, q0, d1, bG, q1, q2, q3, q4, q5, q6, q7, q8, q9 int32
	var ra, rb, rc, d2, rd, hQ, re, rf, rg, rh, ri, hR, hS, bH, bI, hT int32
	var hU, hV, bJ, bK, hW, rj, hX, hY, rk, L, ah, bL, rl, rm, rn, bM int32
	var hZ, h0, aa, h1, ro, y, h2, bN, rp, rq, rr, rs, bO, rt, ru, rv int32
	var Q, h3, h4, rw, rx, ry, d3, h5, h6, h7, h8, d4, h9, ia, rz, ib int32
	var rA, N, ic, ai, bP, rB, rC, rD, bQ, id, ie, ab, ig, rE, z, ih int32
	var bR, rF, rG, rH, rI, bS, rJ, rK, rL, R, ii, ij, rM, rN, rO, d5 int32
	var ik, il, im, in, d6, io, ip, aO, bT, iq, rP, ir, bU, bV, is, it int32
	var iu, d7, rQ, rR, rS, iv, d8, rT, rU, aj, rV, aP, d9, bW, rW, rX int32
	var rY, bX, iw, rZ, ix, r0, iy, r1, r2, r3, iz, ea, r4, r5, r6, eb int32
	var bY, r7, av, ec, iA, iB, r8, iC, iD, ed, ee, r9, sa, sb, sc, sd int32
	var ef, se, sf, sg, sh, si, sj, bZ, sk, sl, sm, sn, iE, so, eg, sp int32
	var sq, ac, iF, ad, iG, sr, eh, iH, iI, iJ, x, ba, ss, ei, st, su int32
	var sv, ej, ek, sw, el, b0, iK, sx, aQ, sy, sz, em, iL, b1, iM, iN int32
	var sA, sB, sC, iO, en, eo, ep, iP, aR, sD, eq, sE, er, sF, sG, sH int32
	var sI, sJ, iQ, iR, sK, sL, sM, iS, sN, iT, b2, es, sO, iU, iV, sP int32
	var u, sQ, sR, iW, sS, sT, sU, ak, sV, et, iX, sW, eu, sX, sY, sZ int32
	var s0, s1, s2, s3, b3, b4, iY, iZ, i0, i1, i2, i3, i4, i5, ev, i6 int32
	var i7, s4, s5, b5, b6, i8, i9, ja, jb, jc, jd, je, jf, s6, jg, s7 int32
	var s8, al, s9, ta, tb, tc, td, te, tf, tg, th, ti, tj, aS, b7, jh int32
	var tk, b8, tl, b9, ji, tm, aT, jj, tn, jk, to, jl, jm, jn, jo, jp int32
	var jq, ca, cb, jr, tp, tq, js, tr, jt, ts, c, tt, tu, tv, tw, ju int32
	var ew, aU, cc, jv, tx, ty, bb, tz, tA, v, bc, jw, jx, tB, tC, tD int32
	var tE, tF, jy, jz, tG, tH, jA, aV, tI, tJ, aW, jB, cd, tK, tL, tM int32
	var ce, jC, tN, tO, cf, cg, tP, ch, jD, tQ, aX, jE, tR, jF, tS, jG int32
	var jH, jI, jJ, jK, tT, tU, aY, jL, jM, ci, jN, ex, jO, aw, cj, ey int32
	var tV, ck, jP, jQ, jR, jS, ez, tW, cl, tX, tY, tZ, t0, t1, jT, t2 int32
	var t3, S, t4, T, t5, U, t6, am, t7, t8, V, t9, jU, eA, aZ, ua int32
	var a0, jV, cm, ub, uc, ud, cn, jW, ue, uf, bd, co, jX, jY, cp, jZ int32
	var j0, ug, cq, cr, j1, j2, j3, j4, ax, an, eB, ae, j5, uh, A, j6 int32
	var cs, ui, uj, uk, ul, ct, um, j7, un, uo, j8, j9, be, cu, ka, kb int32
	var cv, kc, kd, up, cw, cx, ke, kf, kg, kh, uq, ur, us, ut, uu, uv int32
	var uw, eC, ki, kj, kk, kl, bf, cy, km, kn, cz, ko, kp, ux, cA, cB int32
	var kq, kr, ks, kt, eD, ku, kv, kw, kx, ky, a1, uy, a2, kz, cC, uz int32
	var uA, uB, cD, kA, uC, uD, bg, cE, kB, kC, cF, kD, kE, uE, cG, cH int32
	var kF, kG, kH, kI, ay, ao, eE, af, kJ, uF, B, kK, cI, uG, uH, uI int32
	var uJ, cJ, uK, kL, uL, uM, kM, kN, bh, cK, kO, kP, cL, kQ, kR, uN int32
	var cM, cN, kS, kT, kU, kV, uO, uP, uQ, uR, uS, uT, uU, eF, kW, kX int32
	var kY, kZ, bi, cO, k0, k1, cP, k2, k3, uV, cQ, cR, k4, k5, k6, k7 int32
	var eG, k8, k9, la, eH, lb, lc, ld, cS, eI, eJ, eK, le, uW, uX, uY int32
	var uZ, u0, u1, u2, eL, lf, lg, lh, li, bj, cT, lj, lk, cU, ll, lm int32
	var u3, cV, cW, ln, lo, lp, lq, eM, lr, ls, lt, u4, eN, lu, bk, cX int32
	var lv, lw, cY, lx, ly, u5, cZ, c0, lz, lA, lB, lC, lD, eO, lE, lF int32
	var eP, c1, lG, eQ, eR, u6, eS, lH, u7, u8, u9, va, vb, vc, vd, eT int32
	var lI, lJ, lK, lL, bl, c2, lM, lN, c3, lO, lP, ve, c4, c5, lQ, lR int32
	var lS, lT, eU, lU, lV, lW, lX, lY, vf, eV, lZ, bm, c6, l5, l6, c7 int32
	var l7, l8, vg, c8, c9, l9, ma, mb, mc, vh, vi, vj, md, me, vk, vl int32
	var vm, vn, vo, vp, vq, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB int64
	var vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM, vN, vO, vP, mf, vQ int64
	var vR, vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6 int64
	var v7, v8, v9, wa, wb, wc, wd, we, wf, wg, wh, wi, wj, wk, wl, wm int64
	var wn, wo, mg, wp, wq, wr, ws, wt, wu, wv, ww, wx, wy, wz, mh, wA int64
	var wB, wC, wD, wE, wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO, mi, wP int64
	var wQ, wR, wS, wT, wU, wV, wW, wX, wY, wZ, w0, w1, w2, w3, w4, w5 int64
	var w6, mj, w7, w8, w9, xa, xb, mk, ml, mm, xc, xd, xe, xf, xg, xh int64
	var xi, xj, xk, xl, xm, xn, xo, xp, xq, xr, mn, xs, xt, mo, xu, xv int64
	var xw, xx, xy, xz, xA, xB, xC, xD, xE, xF, xG, xH, xI, xJ, mp, xK int64
	var xL, xM, mq, mr, xN, xO, xP, xQ, xR, xS, xT, xU, xV, ms, xW, xX int64
	var xY, xZ, x0, x1, eW, x2, x3, x4, x5, x6, x7, x8, x9, ya, yb, mt int64
	var mu, mv, yc, yd, ye, yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, yp int64
	var yq, yr, ys, mw, yt, mx, yu, yv, yw, yx, my, yy, yz, yA, yB, mz int64
	var mA, yC, yD, yE, yF, yG, yH, yI, yJ, yK, yL, yM, yN, yO, yP, yQ int64
	var yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0, y1, y2, y3, y4, y5, y6 int64
	var y7, y8, y9, za, zb, zc, zd, ze, zf, zg, zh, zi, mB, zj, zk, zl int64
	var zm, zn, zo, zp, zq, zr, zs, zt, zu, zv, zw, zx, zy, zz, zA, zB int64
	var zC, zD, zE, zF, zG, zH, zI, zJ, zK, zL, zM, zN, zO, zP, zQ, zR int64
	var zS, zT, zU, zV, zW, zX, zY, zZ, z0, z1, z2, z3, z4, z5, z6, z7 int64
	var z8, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai, Aj, Ak, Al, Am, An int64
	var Ao, Ap int64
	var mC, Aq, bn, mD, Ar, eX, As float64
	_, _, _, _, _ = o5, ps, pY, qL, sl
	mE = m.G0
	b = mE - 336
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1, 2:
		goto b4
	case 3:
		goto b5
	case 4, 5:
		goto b6
	case 6, 7:
		goto b7
	case 8, 9:
		goto b8
	case 10:
		goto b9
	case 11:
		goto ca
	case 12:
		goto cb
	case 13:
		goto cc
	case 14:
		goto cd
	case 15:
		goto ce
	case 16:
		goto cf
	case 17, 20:
		goto cg
	case 18:
		goto ch
	case 19:
		goto ci
	case 21:
		goto cj
	case 22:
		goto ck
	case 23:
		goto cl
	case 24:
		goto cm
	case 25, 26, 31, 35, 36, 37, 38:
		goto cn
	case 27:
		goto co
	case 28:
		goto cp
	case 29:
		goto cq
	case 30:
		goto cr
	case 32:
		goto cs
	case 33:
		goto ct
	case 34:
		goto cu
	case 39:
		goto cv
	}
	mF = *(*int32)(unsafe.Add(a, uint32(l3)))
	da = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(mF-da) {
		de = da
		goto au
	}
	eY = 4
	eZ = 1
	mG = m.G0
	ap = mG - 16
	m.G0 = ap
	db = eY + da
	if uint32(eY) <= uint32(db) {
		goto cw
	}
	e0 = 0
	Fn8633(m, e0, e0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 336
	return
b:
	vk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if vk == -1 {
		goto cx
	}
	vl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vl
	Ap = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ap
	goto a
av:
	Fn2144(m, C)
	a = m.M
	goto b
cy:
	Al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Al
	Am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Am
	An = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = An
	Ao = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Ao
	Fn9002(m, b+64, b+128)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < md {
		goto b
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = me
	if me != 0 {
		goto b
	}
	goto av
cz:
	Ag = *(*int64)(unsafe.Add(a, uint32(at)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Ag
	Ah = *(*int64)(unsafe.Add(a, uint32(at)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Ah
	Ai = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Ai
	Aj = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Aj
	Fn8999(m, b+64, b+128)
	a = m.M
	vj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vj
	Ak = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ak
	goto a
cA:
	Ab = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Ab
	Ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Ac
	Ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Ad
	Ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Ae
	Fn8999(m, b+64, b+128)
	a = m.M
	vi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vi
	Af = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Af
	goto a
cB:
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z8
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z9
	Aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Aa
	Fn8999(m, b+64, b+128)
	a = m.M
	vh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	As = *(*float64)(unsafe.Add(a, uint32(b)+68))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = As
	*(*int32)(unsafe.Add(a, uint32(l0))) = vh
	goto a
v:
	if bH == 0 {
		goto aw
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < lD {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = lD + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 335
	eO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eO {
		lF = eO
		goto cC
	}
	lE = eO + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = lE
	lF = lE
cC:
	eP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if eP == 0 {
		eV = lF
		goto ax
	}
	c1 = b + 296
	lG = 0
	eQ = lG
	eR = lG
cD:
	u6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(u6+eQ)))
	lH = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < lH {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = lH + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eS
	Fn8790(m, b+288, b+64, eR)
	a = m.M
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if u7 != 1 {
		goto cF
	}
	zZ = *(*int64)(unsafe.Add(a, uint32(c1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = zZ
	z0 = *(*int64)(unsafe.Add(a, uint32(c1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z0
	z1 = *(*int64)(unsafe.Add(a, uint32(c1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z1
	z2 = *(*int64)(unsafe.Add(a, uint32(c1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z2
	Fn8999(m, b+32, b+128)
	a = m.M
	z3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u8
	*(*int64)(unsafe.Add(a, uint32(l0))) = z3
cG:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+232))
	lI = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < lI {
		goto ay
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = lJ
	if lJ != 0 {
		goto ay
	}
	Fn2144(m, eT)
	a = m.M
ay:
	lK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lK {
		goto az
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lL
	if lL != 0 {
		goto az
	}
	Fn2144(m, D)
	a = m.M
az:
	bl = b + 64
	c2 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if c2 == 0 {
		goto w
	}
	lM = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < lM {
		goto w
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = lN
	if lN != 0 {
		goto w
	}
	Fn2144(m, c2)
	a = m.M
w:
	c3 = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	if c3 == 0 {
		goto x
	}
	lO = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < lO {
		goto x
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = lP
	if lP != 0 {
		goto x
	}
	Fn2144(m, c3)
	a = m.M
x:
	ve = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if ve == 0 {
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	c5 = *(*int32)(unsafe.Add(a, uint32(bl)+24))
	if c5 == 0 {
		goto y
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < lQ {
		goto y
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = lR
	if lR != 0 {
		goto y
	}
	Fn2144(m, c5)
	a = m.M
y:
	if c4 == 0 {
		goto d
	}
	lS = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < lS {
		goto d
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = lT
	if lT != 0 {
		goto d
	}
	Fn2144(m, c4)
	a = m.M
d:
	goto a
z:
	if bJ == 0 {
		goto aA
	}
	la = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < la {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = la + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 335
	eH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eH {
		lc = eH
		goto cH
	}
	lb = eH + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = lb
	lc = lb
cH:
	ld = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if ld == 0 {
		eN = lc
		goto aB
	}
	cS = b + 296
	eI = 0
	eJ = I + 16
cI:
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	le = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < le {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = le + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eK
	Fn8790(m, b+288, b+64, eI)
	a = m.M
	uW = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if uW != 1 {
		goto cK
	}
	zR = *(*int64)(unsafe.Add(a, uint32(cS)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = zR
	zS = *(*int64)(unsafe.Add(a, uint32(cS)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = zS
	zT = *(*int64)(unsafe.Add(a, uint32(cS)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = zT
	zU = *(*int64)(unsafe.Add(a, uint32(cS)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = zU
	Fn8999(m, b+32, b+128)
	a = m.M
	zV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	uX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uX
	*(*int64)(unsafe.Add(a, uint32(l0))) = zV
cL:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+232))
	lf = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < lf {
		goto aC
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = lg
	if lg != 0 {
		goto aC
	}
	Fn2144(m, eL)
	a = m.M
aC:
	lh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lh {
		goto aD
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = li
	if li != 0 {
		goto aD
	}
	Fn2144(m, I)
	a = m.M
aD:
	bj = b + 64
	cT = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if cT == 0 {
		goto A
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lj {
		goto A
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = lk
	if lk != 0 {
		goto A
	}
	Fn2144(m, cT)
	a = m.M
A:
	cU = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if cU == 0 {
		goto B
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ll {
		goto B
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = lm
	if lm != 0 {
		goto B
	}
	Fn2144(m, cU)
	a = m.M
B:
	u3 = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	if u3 == 0 {
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bj)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(bj)+24))
	if cW == 0 {
		goto C
	}
	ln = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ln {
		goto C
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = lo
	if lo != 0 {
		goto C
	}
	Fn2144(m, cW)
	a = m.M
C:
	if cV == 0 {
		goto e
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < lp {
		goto e
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = lq
	if lq != 0 {
		goto e
	}
	Fn2144(m, cV)
	a = m.M
e:
	goto a
D:
	if bU == 0 {
		goto aE
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kx {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = kx + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ky
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 335
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	a1 = b + 288
	uy = m.G0
	a2 = uy - 48
	m.G0 = a2
	kz = Fn571(m, fV)
	a = m.M
	if kz == ky {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = kz
	kA = 0
cN:
	*(*int32)(unsafe.Add(a, uint32(a1))) = kA
	m.G0 = a2 + 48
	uC = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if uC != 1 {
		goto cO
	}
	zn = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = zn
	zo = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = zp
	zq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = zq
	Fn8999(m, b+64, b+128)
	a = m.M
	zr = *(*int64)(unsafe.Add(a, uint32(b)+64))
	uD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uD
	*(*int64)(unsafe.Add(a, uint32(l0))) = zr
	bg = b + 32
	cE = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if cE == 0 {
		goto E
	}
	kB = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kB {
		goto E
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kC
	if kC != 0 {
		goto E
	}
	Fn2144(m, cE)
	a = m.M
E:
	cF = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if cF == 0 {
		goto F
	}
	kD = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kD {
		goto F
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kE
	if kE != 0 {
		goto F
	}
	Fn2144(m, cF)
	a = m.M
F:
	uE = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	if uE == 0 {
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bg)+28))
	cH = *(*int32)(unsafe.Add(a, uint32(bg)+24))
	if cH == 0 {
		goto G
	}
	kF = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < kF {
		goto G
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = kG
	if kG != 0 {
		goto G
	}
	Fn2144(m, cH)
	a = m.M
G:
	if cG == 0 {
		goto f
	}
	kH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kH {
		goto f
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = kI
	if kI != 0 {
		goto f
	}
	Fn2144(m, cG)
	a = m.M
f:
	goto a
cP:
	zf = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = zf
	zg = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = zg
	zh = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = zh
	zi = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = zi
	Fn8999(m, b+64, b+128)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kw
	mB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mB
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kw
	*(*int64)(unsafe.Add(a, uint32(l0))) = mB
	goto a
H:
	if ca == 0 {
		goto aF
	}
	jU = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jU {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = jU + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 335
	aZ = b + 288
	ua = m.G0
	a0 = ua - 48
	m.G0 = a0
	jV = Fn571(m, dK)
	a = m.M
	if jV == eA {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = jV
	jW = 0
cR:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jW
	m.G0 = a0 + 48
	ue = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ue != 1 {
		goto cS
	}
	yL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = yL
	yM = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = yM
	yN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = yO
	Fn8999(m, b+64, b+128)
	a = m.M
	yP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	uf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uf
	*(*int64)(unsafe.Add(a, uint32(l0))) = yP
	bd = b + 32
	co = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if co == 0 {
		goto I
	}
	jX = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jX {
		goto I
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jY
	if jY != 0 {
		goto I
	}
	Fn2144(m, co)
	a = m.M
I:
	cp = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if cp == 0 {
		goto J
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jZ {
		goto J
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = j0
	if j0 != 0 {
		goto J
	}
	Fn2144(m, cp)
	a = m.M
J:
	ug = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	if ug == 0 {
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bd)+28))
	cr = *(*int32)(unsafe.Add(a, uint32(bd)+24))
	if cr == 0 {
		goto K
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < j1 {
		goto K
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = j2
	if j2 != 0 {
		goto K
	}
	Fn2144(m, cr)
	a = m.M
K:
	if cq == 0 {
		goto g
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < j3 {
		goto g
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = j4
	if j4 != 0 {
		goto g
	}
	Fn2144(m, cq)
	a = m.M
g:
	goto a
cT:
	yC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = yC
	yD = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = yD
	yE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = yF
	Fn8999(m, b+64, b+128)
	a = m.M
	yG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t9
	*(*int64)(unsafe.Add(a, uint32(l0))) = yG
	goto a
cU:
	*(*int32)(unsafe.Add(a, uint32(cb))) = jr + 1
	goto H
cV:
	t8 = m.G0
	V = t8 - 32
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(V))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = b + 335
	mA = 32
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(mA)%64) | base.I64_extend_i32_u(V+8)
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(mA)%64) | base.I64_extend_i32_u(V)
	Fn8594(m, 16780435, V+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	Fn8594(m, 19779544, 81, 19615888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	t6 = m.G0
	am = t6 - 32
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 19590479
	t7 = 1
	*(*uint16)(unsafe.Add(a, uint32(am)+28)) = uint16(t7)
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = am + 12
	Fn11145(m, am+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	*(*int32)(unsafe.Add(a, uint32(bV))) = is + 1
	goto D
cZ:
	*(*int32)(unsafe.Add(a, uint32(bK))) = hW + 1
	goto z
c0:
	*(*int32)(unsafe.Add(a, uint32(bI))) = hT + 1
	goto v
c1:
	yy = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = yA
	yB = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = yB
	t5 = m.G0
	U = t5 - 32
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(U))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = b + 128
	mz = 32
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(mz)%64) | base.I64_extend_i32_u(U+8)
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(mz)%64) | base.I64_extend_i32_u(U)
	Fn8594(m, 16780435, U+16, 19582296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	yu = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = yv
	yw = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = yx
	t4 = m.G0
	T = t4 - 32
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(T))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = b + 128
	my = 32
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(my)%64) | base.I64_extend_i32_u(T+8)
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(my)%64) | base.I64_extend_i32_u(T)
	Fn8594(m, 16780435, T+16, 19608896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	Fn8570(m, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	t3 = m.G0
	S = t3 - 32
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(S))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = b + 335
	mx = 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(mx)%64) | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(mx)%64) | base.I64_extend_i32_u(S)
	Fn8594(m, 16780435, S+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	jA = *(*int32)(unsafe.Add(a, uint32(l4)+184))
	if jA == 0 {
		goto c5
	}
	aV = b + 288
	tI = *(*int32)(unsafe.Add(a, uint32(l2)))
	tJ = m.G0
	aW = tJ - 48
	m.G0 = aW
	jB = Fn862(m, jA, tI)
	a = m.M
	if jB == 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = jB
	jC = 0
c7:
	*(*int32)(unsafe.Add(a, uint32(aV))) = jC
	m.G0 = aW + 48
	tN = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if tN == 0 {
		goto c8
	}
	yo = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = yo
	yp = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = yr
	Fn8999(m, b+64, b+128)
	a = m.M
	ys = *(*int64)(unsafe.Add(a, uint32(b)+64))
	tO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = tO
	*(*int64)(unsafe.Add(a, uint32(l0))) = ys
	goto a
cn:
	bb = b + 288
	tz = *(*int32)(unsafe.Add(a, uint32(l2)))
	tA = m.G0
	v = tA - 112
	m.G0 = v
	bc = Fn2152(m, tz)
	a = m.M
	if bc != 0 {
		goto c9
	}
	jw = v + 80
	Fn8616(m, jw)
	a = m.M
	Fn9002(m, bb, jw)
	a = m.M
L:
	m.G0 = v + 112
	tG = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if tG == -1 {
		goto da
	}
	tH = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = tH
	yj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = yj
	goto a
aG:
	jt = b + 128
	ts = m.G0
	c = ts - 80
	m.G0 = c
	mD = Fn973(m, bB)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = mD
	Ar = Fn975(m, bB)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = Ar
	mu = base.I64_extend_i32_u(int32(4649)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = mu | base.I64_extend_i32_u(c+16)
	Fn8591(m, c+24, 16897629, c+56)
	a = m.M
	if base.F64_eq(mD, float64(0)) != 0 {
		goto db
	}
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 1
	eX = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if base.F64_ne(eX, eX) != 0 {
		goto dc
	}
	if base.I64_reinterpret_f64(eX) < 0 {
		goto dd
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 19630216
dd:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = mu | base.I64_extend_i32_u(c+8)
	mv = 32
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_u(int32(4631))<<(uint(mv)%64) | base.I64_extend_i32_u(c+24)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = base.I64_extend_i32_u(int32(4606))<<(uint(mv)%64) | base.I64_extend_i32_u(c+36)
	Fn8591(m, c+44, 16777216, c+56)
	a = m.M
	tt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if tt == 0 {
		goto de
	}
	tu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn12725(m, tu)
	a = m.M
de:
	tv = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = tv
	yc = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = yc
db:
	tw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(jt)+8)) = tw
	yd = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(jt))) = yd
	m.G0 = c + 80
	ju = b + 288
	ew = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aU != 0 {
		goto df
	}
	Fn9121(m, ju, l3, 1, 0)
	a = m.M
dg:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if jv == -1 {
		goto dh
	}
	ye = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ye
	*(*int32)(unsafe.Add(a, uint32(l0))) = jv
	tx = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if tx == 0 {
		goto a
	}
	Fn12726(m, ew)
	a = m.M
	goto a
ct:
	Fn8768(m, b+288, l2)
	a = m.M
	tp = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if tp != 0 {
		goto cT
	}
	tq = *(*int32)(unsafe.Add(a, uint32(b)+292))
	js = *(*int32)(unsafe.Add(a, uint32(b)+296))
	tr = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn9121(m, l0, l3, js, tr)
	a = m.M
	if tq == 0 {
		goto a
	}
	Fn12726(m, js)
	a = m.M
	goto a
di:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
dj:
	Fn9105(m, b+288, l3, 0, b)
	a = m.M
	mt = *(*int64)(unsafe.Add(a, uint32(b)+292))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if jq == -1 {
		goto dk
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = mt
	*(*int32)(unsafe.Add(a, uint32(l0))) = jq
	goto a
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	b8 = b + 128
	tl = m.G0
	b9 = tl - 16
	m.G0 = b9
	ji = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	tm = *(*int32)(unsafe.Add(a, uint32(b8)))
	aT = *(*int32)(unsafe.Add(a, uint32(tm)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jj {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = jj + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = aT
	tn = Fn8694(m, ji, b8, b9+12)
	a = m.M
	jk = tn & 255
	if jk != 39 {
		jl = jk
		goto dn
	}
	to = Fn8695(m, ji, b8)
	a = m.M
	jl = to & 255
dn:
	jm = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jm {
		goto aH
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jn
	if jn != 0 {
		goto aH
	}
	Fn2144(m, aT)
	a = m.M
aH:
	Fn9102(m, l0, jl, b8, l3, l4)
	a = m.M
	m.G0 = b9 + 16
	jo = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jo {
		goto a
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jp
	if jp != 0 {
		goto a
	}
	Fn2144(m, a4)
	a = m.M
	goto a
aI:
	Fn8999(m, b+288, b+168)
	a = m.M
	yb = *(*int64)(unsafe.Add(a, uint32(b)+288))
	tk = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = tk
	*(*int64)(unsafe.Add(a, uint32(l0))) = yb
	goto a
do:
	aS = b + 168
	b7 = Fn12722(m, 8)
	a = m.M
	if b7 != 0 {
		goto dp
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
cm:
	td = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn8761(m, b+288, td)
	a = m.M
	te = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if te != 0 {
		goto cP
	}
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+305)))
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(tf)
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+307)))
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(tg)
	ya = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ya
	th = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = th
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(ti)
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+205)))
	Fn9115(m, l0, tj, b+16, l3)
	a = m.M
	goto a
dr:
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+204)))
	Fn9114(m, l0, tc, l2, l3)
	a = m.M
	goto a
ds:
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+204)))
	Fn9104(m, l0, tb, l2, l3)
	a = m.M
	goto a
dt:
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+204)))
	Fn9116(m, l0, ta, l2, l3)
	a = m.M
	goto a
du:
	iz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iz {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = iz + 1
dv:
	ea = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	r4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(r4)
	r5 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = r5 + 1
	r6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	eb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r6 != eb {
		ef = eb
		goto aJ
	}
	bY = 1
	r7 = m.G0
	av = r7 - 16
	m.G0 = av
	ec = bY + eb
	if uint32(bY) <= uint32(ec) {
		goto dw
	}
	iA = 0
	Fn8633(m, iA, iA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	aj = b + 288
	rV = m.G0
	aP = rV - 48
	m.G0 = aP
	d9 = Fn584(m, dG)
	a = m.M
	if d9 != 0 {
		goto dy
	}
	bW = Fn4125(m)
	a = m.M
	if bW == 0 {
		goto dz
	}
	rW = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	rX = *(*int32)(unsafe.Add(a, _consts[2]))
	if rX == 2 {
		goto dA
	}
	Fn8564(m, aP+47)
	a = m.M
dA:
	rY = *(*int32)(unsafe.Add(a, _consts[3]))
	if rW == rY {
		goto dB
	}
	Fn8565(m, aP+8, bW)
	a = m.M
dC:
	bX = aP + 8
	xO = *(*int64)(unsafe.Add(a, uint32(bX)+24))
	*(*int64)(unsafe.Add(a, uint32(aj)+32)) = xO
	xP = *(*int64)(unsafe.Add(a, uint32(bX)+16))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(bX)+8))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = xQ
	xR = *(*int64)(unsafe.Add(a, uint32(bX)))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = xR
	ix = 1
dD:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ix
	m.G0 = aP + 48
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if r0 != 1 {
		goto dE
	}
	xS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = xV
	Fn8999(m, b+64, b+128)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iy
	ms = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ms
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iy
	*(*int64)(unsafe.Add(a, uint32(l0))) = ms
	goto a
aK:
	it = b + 288 | 4
	iu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iu {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = iu + 1
dF:
	if O == 0 {
		goto dG
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if d7 == 20193232 {
		goto M
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(d7+84)))
	if rQ&536870912 != 0 {
		goto M
	}
	rR = Fn2627(m, d7, 20193232)
	a = m.M
	if rR != 0 {
		goto M
	}
dG:
	Fn4147(m, 16960634, 4611)
	a = m.M
	iv = -1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = O
	d8 = *(*int32)(unsafe.Add(a, uint32(it)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d8
	mr = *(*int64)(unsafe.Add(a, uint32(it)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mr
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mr
	Fn9210(m, b+128, b+288, l4, l3)
	a = m.M
	rT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if rT == -1 {
		goto dI
	}
	rU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = rU
	xN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xN
	goto a
dJ:
	Fn9105(m, b+288, l3, 1, dz)
	a = m.M
	mq = *(*int64)(unsafe.Add(a, uint32(b)+292))
	ir = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ir == -1 {
		goto dK
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = mq
	*(*int32)(unsafe.Add(a, uint32(l0))) = ir
	goto a
aL:
	Fn8999(m, b+288, b+256)
	a = m.M
	xM = *(*int64)(unsafe.Add(a, uint32(b)+288))
	rP = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = rP
	*(*int64)(unsafe.Add(a, uint32(l0))) = xM
	goto a
dL:
	aO = b + 256
	bT = Fn12722(m, 8)
	a = m.M
	if bT != 0 {
		goto dM
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	rz = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Fn9105(m, b+288, l3, 1, rz)
	a = m.M
	mo = *(*int64)(unsafe.Add(a, uint32(b)+292))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ib == -1 {
		goto dN
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = mo
	*(*int32)(unsafe.Add(a, uint32(l0))) = ib
	Fn8743(m, b+64)
	a = m.M
	goto a
aN:
	rj = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn9105(m, b+288, l3, 1, rj)
	a = m.M
	mm = *(*int64)(unsafe.Add(a, uint32(b)+292))
	hX = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if hX == -1 {
		goto dO
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = mm
	*(*int32)(unsafe.Add(a, uint32(l0))) = hX
	Fn8743(m, b+64)
	a = m.M
	goto a
dP:
	hU = *(*int32)(unsafe.Add(a, uint32(I)+8))
	Fn9105(m, b+288, l3, 1, hU)
	a = m.M
	ml = *(*int64)(unsafe.Add(a, uint32(b)+292))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if hV == -1 {
		goto dQ
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ml
	*(*int32)(unsafe.Add(a, uint32(l0))) = hV
	goto a
dR:
	hR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	Fn9105(m, b+288, l3, 1, hR)
	a = m.M
	mk = *(*int64)(unsafe.Add(a, uint32(b)+292))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if hS == -1 {
		goto dS
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = mk
	*(*int32)(unsafe.Add(a, uint32(l0))) = hS
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = l4 + 206
	d2 = b + 288
	rd = *(*int32)(unsafe.Add(a, uint32(d2)))
	hQ = *(*int32)(unsafe.Add(a, uint32(rd)))
	re = Fn642(m, hQ)
	a = m.M
	rf = Fn641(m, hQ)
	a = m.M
	rg = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(rg))))
	ri = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	Fn9117(m, l0, rh, re, rf, ri)
	a = m.M
	goto a
dT:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+206)))
	rc = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	Fn9117(m, l0, rb, bp+16, rc, l3)
	a = m.M
	goto a
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	hO = Fn3114(m, dg, b+128)
	a = m.M
	if hO != 0 {
		goto dV
	}
	hP = b + 296
	q0 = m.G0
	d1 = q0 - 16
	m.G0 = d1
	bG = Fn4125(m)
	a = m.M
	if bG == 0 {
		goto dW
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	q2 = *(*int32)(unsafe.Add(a, _consts[2]))
	if q2 == 2 {
		goto dX
	}
	Fn8564(m, d1+15)
	a = m.M
dX:
	q3 = *(*int32)(unsafe.Add(a, _consts[3]))
	if q1 == q3 {
		goto dY
	}
	Fn8565(m, hP, bG)
	a = m.M
dZ:
	m.G0 = d1 + 16
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q5
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+316))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = w9
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q4
	Fn9002(m, b+64, b+128)
	a = m.M
aP:
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q9 == -1 {
		goto d0
	}
	ra = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ra
	xb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xb
	goto a
b6:
	au = b + 288
	dY = *(*int32)(unsafe.Add(a, uint32(l2)))
	qR = m.G0
	bE = qR - 48
	m.G0 = bE
	qS = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if qS == 20182860 {
		goto d1
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < a8 {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = a8 + 1
	if a8 == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = a8
	if a8 != 0 {
		goto N
	}
	Fn2144(m, 20182860)
	a = m.M
N:
	mC = Fn1341(m, dY)
	a = m.M
	if base.F64_eq(mC, float64(-1)) != 0 {
		goto d2
	}
d3:
	*(*float64)(unsafe.Add(a, uint32(au)+8)) = mC
d4:
	mj = 0
d5:
	*(*int64)(unsafe.Add(a, uint32(au))) = mj
	m.G0 = bE + 48
	qW = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if qW != 0 {
		goto cB
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+296))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+207)))
	if base.F64_ne(bn, bn) != 0 {
		goto d6
	}
	if base.F64_eq(base.F64_abs(bn), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto d7
	}
aQ:
	Fn9138(m, l0, l3, bn)
	a = m.M
h:
	goto a
b5:
	qF = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn8690(m, b+288, qF)
	a = m.M
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if qG != 0 {
		goto cA
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+289)))
	if qH != 0 {
		goto d8
	}
	qI = *(*int32)(unsafe.Add(a, uint32(l3)))
	dU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 4 < uint32(qI-dU) {
		dV = dU
		goto d9
	}
	hI = 1
	Fn8631(m, l3, dU, 5, hI, hI)
	a = m.M
	qJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dV = qJ
d9:
	qK = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	hJ = qK + dV
	qL = 0
	qM = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = qM
	qN = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(hJ)+4)) = uint8(qN)
	hL = dV + 5
ea:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = hL
	goto a
b4:
	qs = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn8722(m, b+288, qs)
	a = m.M
	at = b + 296
	qt = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if qt != 0 {
		goto cz
	}
	qu = *(*int32)(unsafe.Add(a, uint32(b)+300))
	qv = *(*int32)(unsafe.Add(a, uint32(b)+296))
	qw = m.G0
	t = qw - 48
	m.G0 = t
	qx = *(*int32)(unsafe.Add(a, uint32(at)))
	if qx == -1 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(t)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = t + 16
	qy = Fn9135(m, at, t+28)
	a = m.M
	if qy != 0 {
		goto ec
	}
	qz = *(*int32)(unsafe.Add(a, uint32(t)+16))
	hE = *(*int32)(unsafe.Add(a, uint32(t)+20))
	qA = *(*int32)(unsafe.Add(a, uint32(t)+24))
	Fn9136(m, t+4, hE, qA)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if hF == -1 {
		goto ed
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	qB = *(*int32)(unsafe.Add(a, uint32(l3)))
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(aN) <= uint32(qB-bC) {
		goto ee
	}
	hG = 1
	Fn8631(m, l3, bC, aN, hG, hG)
	a = m.M
	qC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bD = qC
ef:
	if aN == 0 {
		dT = bD
		goto aR
	}
	qD = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, qD+bD, dS, aN)
	dT = bD
aR:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = dT + aN
	if hF == 0 {
		goto eg
	}
	Fn12725(m, dS)
	a = m.M
eg:
	if qz == 0 {
		goto aS
	}
	Fn12725(m, hE)
	a = m.M
aS:
	m.G0 = t + 48
	if qv < 1 {
		goto a
	}
	Fn12726(m, qu)
	a = m.M
	goto a
cu:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	dM = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if dM == 20158236 {
		goto aG
	}
	hu = 20158236
	dN = *(*int32)(unsafe.Add(a, uint32(dM+172)))
	if dN != 0 {
		goto eh
	}
	dO = dM
ei:
	if dO != hu {
		goto ej
	}
	dR = 1
aT:
	if dR != 0 {
		goto aG
	}
	hA = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < hA {
		goto ek
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = hA + 1
ek:
	hB = 20158236
	qm = m.G0
	r = qm - 64
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = hB
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = r + 28
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 12
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = r + 8
	qn = Fn9156(m, r+16, r+40)
	a = m.M
	if qn != 0 {
		goto el
	}
	qo = *(*int32)(unsafe.Add(a, uint32(r)+36))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = qo
	wZ = *(*int64)(unsafe.Add(a, uint32(r)+28))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = wZ
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(r+16)
	Fn8591(m, b+288, 16780778, r+40)
	a = m.M
	qp = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if qp == 0 {
		goto em
	}
	qq = *(*int32)(unsafe.Add(a, uint32(r)+20))
	Fn12725(m, qq)
	a = m.M
em:
	hC = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < hC {
		goto aU
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, _consts[7])) = hD
	if hD != 0 {
		goto aU
	}
	Fn2144(m, hB)
	a = m.M
aU:
	m.G0 = r + 64
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	qr = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = qr
	*(*int64)(unsafe.Add(a, uint32(l0))) = w0
	goto a
cs:
	pY = 0
	wN = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = wN
	pZ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if pZ == 2 {
		hm = 20507252
		goto en
	}
	p0 = 20507248
	hj = b + 288
	p1 = 0
	p2 = m.G0
	as = p2 - 32
	m.G0 = as
	hk = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = p1
	hl = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = hl
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = hk
	p3 = *(*int32)(unsafe.Add(a, uint32(hj)+8))
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = p3
	wO = *(*int64)(unsafe.Add(a, uint32(hj)))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = wO
	p4 = *(*int32)(unsafe.Add(a, _consts[9]))
	if p4 != 2 {
		goto eo
	}
	Fn4273(m, hl)
	a = m.M
	p5 = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = hk
	p6 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if p6 == p5 {
		goto aV
	}
	Fn8563(m)
	a = m.M
aV:
	m.G0 = as + 32
	hm = 20507252
en:
	p7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	p8 = *(*int32)(unsafe.Add(a, uint32(hm)))
	a5 = Fn2167(m, p7, p8)
	a = m.M
	if a5 != 0 {
		goto ep
	}
	p9 = m.G0
	dL = p9 - 16
	m.G0 = dL
	bz = Fn4125(m)
	a = m.M
	if bz == 0 {
		mi = 0
		goto eq
	}
	qa = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	qb = *(*int32)(unsafe.Add(a, _consts[2]))
	if qb == 2 {
		goto er
	}
	Fn8564(m, dL+15)
	a = m.M
er:
	qc = *(*int32)(unsafe.Add(a, _consts[3]))
	if qa == qc {
		goto es
	}
	Fn8565(m, b+296, bz)
	a = m.M
	mi = 1
eq:
	*(*int64)(unsafe.Add(a, uint32(b+288))) = mi
	m.G0 = dL + 16
	wP = *(*int64)(unsafe.Add(a, uint32(b)+288))
	if wP != 1 {
		goto et
	}
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = wQ
	wR = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = wS
	wT = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = wT
eu:
	Fn9002(m, b+64, b+128)
	a = m.M
O:
	qj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if qj == -1 {
		goto di
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = qk
	wY = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = wY
	goto a
cr:
	dK = *(*int32)(unsafe.Add(a, uint32(l2)))
	pH = *(*int32)(unsafe.Add(a, uint32(dK+4)))
	g7 = *(*int32)(unsafe.Add(a, uint32(pH+112)))
	if 0 < base.B2i32(g7 != 0)&base.B2i32(g7 != 50) {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 19582288
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19759534
	pI = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 335
	if pI != 2 {
		goto ev
	}
	hf = 20539684
ew:
	aL = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hg {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = hg + 1
ex:
	pS = m.G0
	q = pS - 64
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = q + 28
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = q + 8
	pT = Fn9156(m, q+16, q+40)
	a = m.M
	if pT != 0 {
		goto ey
	}
	pU = *(*int32)(unsafe.Add(a, uint32(q)+36))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = pU
	wL = *(*int64)(unsafe.Add(a, uint32(q)+28))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = wL
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(q+16)
	Fn8591(m, b+288, 16780778, q+40)
	a = m.M
	pV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if pV == 0 {
		goto ez
	}
	pW = *(*int32)(unsafe.Add(a, uint32(q)+20))
	Fn12725(m, pW)
	a = m.M
ez:
	hh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hh {
		goto aW
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hi
	if hi != 0 {
		goto aW
	}
	Fn2144(m, aL)
	a = m.M
aW:
	m.G0 = q + 64
	wM = *(*int64)(unsafe.Add(a, uint32(b)+288))
	pX = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = pX
	*(*int64)(unsafe.Add(a, uint32(l0))) = wM
	goto a
cq:
	ps = 0
	wy = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = wy
	pt = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if pt == 2 {
		g6 = 20507396
		goto eA
	}
	pu = 20507392
	g3 = b + 288
	pv = 0
	pw = m.G0
	ar = pw - 32
	m.G0 = ar
	g4 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = pv
	g5 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = g5
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = g4
	px = *(*int32)(unsafe.Add(a, uint32(g3)+8))
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = px
	wz = *(*int64)(unsafe.Add(a, uint32(g3)))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = wz
	py = *(*int32)(unsafe.Add(a, _consts[14]))
	if py != 2 {
		goto eB
	}
	Fn4273(m, g5)
	a = m.M
	pz = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = g4
	pA = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if pA == pz {
		goto aX
	}
	Fn8563(m)
	a = m.M
aX:
	m.G0 = ar + 32
	g6 = 20507396
eA:
	pB = *(*int32)(unsafe.Add(a, uint32(l2)))
	pC = *(*int32)(unsafe.Add(a, uint32(g6)))
	a4 = Fn2167(m, pB, pC)
	a = m.M
	if a4 != 0 {
		goto dl
	}
	pD = m.G0
	dJ = pD - 16
	m.G0 = dJ
	by = Fn4125(m)
	a = m.M
	if by == 0 {
		mh = 0
		goto eC
	}
	pE = *(*int32)(unsafe.Add(a, uint32(by)+4))
	pF = *(*int32)(unsafe.Add(a, _consts[2]))
	if pF == 2 {
		goto eD
	}
	Fn8564(m, dJ+15)
	a = m.M
eD:
	pG = *(*int32)(unsafe.Add(a, _consts[3]))
	if pE == pG {
		goto eE
	}
	Fn8565(m, b+296, by)
	a = m.M
	mh = 1
eC:
	*(*int64)(unsafe.Add(a, uint32(b+288))) = mh
	m.G0 = dJ + 16
	wA = *(*int64)(unsafe.Add(a, uint32(b)+288))
	if wA != 1 {
		goto do
	}
	wB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = wE
	goto aI
cp:
	o5 = 0
	wn = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = wn
	o6 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if o6 == 2 {
		gQ = 20507380
		goto eF
	}
	o7 = 20507376
	gN = b + 288
	o8 = 0
	o9 = m.G0
	aq = o9 - 32
	m.G0 = aq
	gO = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = o8
	gP = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = gP
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = gO
	pa = *(*int32)(unsafe.Add(a, uint32(gN)+8))
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = pa
	wo = *(*int64)(unsafe.Add(a, uint32(gN)))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = wo
	pb = *(*int32)(unsafe.Add(a, _consts[16]))
	if pb != 2 {
		goto eG
	}
	Fn4273(m, gP)
	a = m.M
	pc = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = gO
	pd = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if pd == pc {
		goto aY
	}
	Fn8563(m)
	a = m.M
aY:
	m.G0 = aq + 32
	gQ = 20507380
eF:
	pe = *(*int32)(unsafe.Add(a, uint32(l2)))
	pf = *(*int32)(unsafe.Add(a, uint32(gQ)))
	C = Fn2167(m, pe, pf)
	a = m.M
	if C != 0 {
		goto eH
	}
	pg = m.G0
	dI = pg - 16
	m.G0 = dI
	bv = Fn4125(m)
	a = m.M
	if bv == 0 {
		mg = 0
		goto eI
	}
	ph = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	pi = *(*int32)(unsafe.Add(a, _consts[2]))
	if pi == 2 {
		goto eJ
	}
	Fn8564(m, dI+15)
	a = m.M
eJ:
	pj = *(*int32)(unsafe.Add(a, _consts[3]))
	if ph == pj {
		goto eK
	}
	Fn8565(m, b+296, bv)
	a = m.M
	mg = 1
eI:
	*(*int64)(unsafe.Add(a, uint32(b+288))) = mg
	m.G0 = dI + 16
	wp = *(*int64)(unsafe.Add(a, uint32(b)+288))
	if wp != 1 {
		goto eL
	}
	wq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = wt
eM:
	Fn9002(m, b+64, b+200)
	a = m.M
	goto b
co:
	Fn8827(m, b+288, l2)
	a = m.M
	oS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if oS != 1 {
		goto eN
	}
	wg = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = wj
	Fn9002(m, b+64, b+128)
	a = m.M
i:
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if o3 == -1 {
		goto dq
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o4
	wm = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = wm
	goto a
cl:
	gz = *(*int32)(unsafe.Add(a, uint32(l2)))
	oI = Fn8716(m, gz)
	a = m.M
	if oI != 0 {
		goto dr
	}
	oJ = m.G0
	H = oJ - 80
	m.G0 = H
	Fn8826(m, H+8)
	a = m.M
	oK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if oK != 1 {
		goto eO
	}
	wa = *(*int64)(unsafe.Add(a, uint32(H)+40))
	*(*int64)(unsafe.Add(a, uint32(H)+72)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(H)+32))
	*(*int64)(unsafe.Add(a, uint32(H)+64)) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+56)) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+48)) = wd
	Fn8600(m, 19765580, 33, H+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	gv = *(*int32)(unsafe.Add(a, uint32(l2)))
	oy = Fn8715(m, gv)
	a = m.M
	if oy != 0 {
		goto ds
	}
	oz = m.G0
	G = oz - 80
	m.G0 = G
	Fn8826(m, G+8)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if oA != 1 {
		goto eP
	}
	v4 = *(*int64)(unsafe.Add(a, uint32(G)+40))
	*(*int64)(unsafe.Add(a, uint32(G)+72)) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(G)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+64)) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+56)) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+48)) = v7
	Fn8600(m, 19765580, 33, G+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	gr = *(*int32)(unsafe.Add(a, uint32(l2)))
	oo = Fn8714(m, gr)
	a = m.M
	if oo != 0 {
		goto dt
	}
	op = m.G0
	F = op - 80
	m.G0 = F
	Fn8826(m, F+8)
	a = m.M
	oq = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if oq != 1 {
		goto eQ
	}
	vY = *(*int64)(unsafe.Add(a, uint32(F)+40))
	*(*int64)(unsafe.Add(a, uint32(F)+72)) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(F)+32))
	*(*int64)(unsafe.Add(a, uint32(F)+64)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+56)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = v1
	Fn8600(m, 19765580, 33, F+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	dG = *(*int32)(unsafe.Add(a, uint32(l2)))
	n7 = Fn8824(m, dG)
	a = m.M
	if n7 != 0 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 19608888
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19759534
	n8 = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 335
	if n8 != 2 {
		goto eR
	}
	gm = 20539704
eS:
	aB = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gn {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = gn + 1
eT:
	oi = m.G0
	l = oi - 64
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = l + 28
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = l + 8
	oj = Fn9156(m, l+16, l+40)
	a = m.M
	if oj != 0 {
		goto eU
	}
	ok = *(*int32)(unsafe.Add(a, uint32(l)+36))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ok
	vW = *(*int64)(unsafe.Add(a, uint32(l)+28))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = vW
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(l+16)
	Fn8591(m, b+288, 16780778, l+40)
	a = m.M
	ol = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ol == 0 {
		goto eV
	}
	om = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Fn12725(m, om)
	a = m.M
eV:
	gp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gp {
		goto aZ
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gq
	if gq != 0 {
		goto aZ
	}
	Fn2144(m, aB)
	a = m.M
aZ:
	m.G0 = l + 64
	vX = *(*int64)(unsafe.Add(a, uint32(b)+288))
	on = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = on
	*(*int64)(unsafe.Add(a, uint32(l0))) = vX
	goto a
ch:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	dA = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if dA == 20193232 {
		goto aK
	}
	f5 = 20193232
	dB = *(*int32)(unsafe.Add(a, uint32(dA+172)))
	if dB != 0 {
		goto eW
	}
	dC = dA
eX:
	if dC != f5 {
		goto eY
	}
	dF = 1
a0:
	if dF != 0 {
		goto aK
	}
	gb = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < gb {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = gb + 1
eZ:
	aA = b + 296
	gc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gc {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = gc + 1
e0:
	bs = Fn12722(m, 8)
	a = m.M
	if bs != 0 {
		goto e1
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	nY = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(nY)+87)))
	if nZ&32 != 0 {
		goto du
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < f1 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = f1 + 1
e2:
	f2 = 20190240
	n0 = m.G0
	k = n0 - 64
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f2
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = k + 28
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = k + 8
	n1 = Fn9156(m, k+16, k+40)
	a = m.M
	if n1 != 0 {
		goto e3
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = n2
	vK = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = vK
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(k+16)
	Fn8591(m, b+288, 16780778, k+40)
	a = m.M
	n3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if n3 == 0 {
		goto e4
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	Fn12725(m, n4)
	a = m.M
e4:
	f3 = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < f3 {
		goto a1
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = f4
	if f4 != 0 {
		goto a1
	}
	Fn2144(m, f2)
	a = m.M
a1:
	m.G0 = k + 64
	vL = *(*int64)(unsafe.Add(a, uint32(b)+288))
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n5
	*(*int64)(unsafe.Add(a, uint32(l0))) = vL
	goto a
cf:
	fV = *(*int32)(unsafe.Add(a, uint32(l2)))
	dz = Fn501(m, fV)
	a = m.M
	if -1 < dz {
		goto dJ
	}
	nM = 0
	nN = *(*int32)(unsafe.Add(a, _consts[20]))
	fW = nN + 88
	bq = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = nM
	if bq == 0 {
		goto dL
	}
	nO = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	nP = *(*int32)(unsafe.Add(a, _consts[2]))
	if nP == 2 {
		goto e5
	}
	nQ = 0
	nR = m.G0
	az = nR - 16
	m.G0 = az
	fX = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = nQ
	fY = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = fY
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = fX
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = b + 335
	nS = *(*int32)(unsafe.Add(a, _consts[2]))
	if nS != 2 {
		goto e6
	}
	Fn4273(m, fY)
	a = m.M
	nT = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = fX
	nU = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if nU == nT {
		goto a2
	}
	Fn8563(m)
	a = m.M
a2:
	m.G0 = az + 16
e5:
	nV = *(*int32)(unsafe.Add(a, _consts[3]))
	if nO == nV {
		goto c3
	}
	br = b + 256
	fZ = 0
	nW = m.G0
	f0 = 48
	E = nW - f0
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = bq
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(fZ)
	*(*uint8)(unsafe.Add(a, uint32(E)+36)) = uint8(fZ)
	nX = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+47)) = uint8(nX)
	Fn11411(m, E+36, E+47)
	a = m.M
	vG = *(*int64)(unsafe.Add(a, uint32(E)+32))
	*(*int64)(unsafe.Add(a, uint32(br)+24)) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(br)+16)) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(br))) = vJ
	m.G0 = E + f0
	goto aL
ce:
	vD = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = vD
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	dt = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if dt == 20214160 {
		goto aM
	}
	fL = 20214160
	du = *(*int32)(unsafe.Add(a, uint32(dt+172)))
	if du != 0 {
		goto e7
	}
	dv = dt
e8:
	if dv != fL {
		goto e9
	}
	dy = 1
a3:
	if dy != 0 {
		goto aM
	}
	fR = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < fR {
		goto fa
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = fR + 1
fa:
	fS = 20214160
	nG = m.G0
	j = nG - 64
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = fS
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = j + 28
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = j + 8
	nH = Fn9156(m, j+16, j+40)
	a = m.M
	if nH != 0 {
		goto fb
	}
	nI = *(*int32)(unsafe.Add(a, uint32(j)+36))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = nI
	vE = *(*int64)(unsafe.Add(a, uint32(j)+28))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = vE
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(j+16)
	Fn8591(m, b+288, 16780778, j+40)
	a = m.M
	nJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if nJ == 0 {
		goto fc
	}
	nK = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Fn12725(m, nK)
	a = m.M
fc:
	fT = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < fT {
		goto a4
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, _consts[21])) = fU
	if fU != 0 {
		goto a4
	}
	Fn2144(m, fS)
	a = m.M
a4:
	m.G0 = j + 64
	vF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	nL = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nL
	*(*int64)(unsafe.Add(a, uint32(l0))) = vF
	Fn8743(m, b+64)
	a = m.M
	goto a
cd:
	vA = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = vA
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	dn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if dn == 20213584 {
		goto aN
	}
	fB = 20213584
	do = *(*int32)(unsafe.Add(a, uint32(dn+172)))
	if do != 0 {
		goto fd
	}
	dp = dn
fe:
	if dp != fB {
		goto ff
	}
	ds = 1
a5:
	if ds != 0 {
		goto aN
	}
	fH = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < fH {
		goto fg
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = fH + 1
fg:
	fI = 20213584
	nz = m.G0
	i = nz - 64
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = fI
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = i + 28
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = i + 8
	nA = Fn9156(m, i+16, i+40)
	a = m.M
	if nA != 0 {
		goto fh
	}
	nB = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = nB
	vB = *(*int64)(unsafe.Add(a, uint32(i)+28))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = vB
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(i+16)
	Fn8591(m, b+288, 16780778, i+40)
	a = m.M
	nC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if nC == 0 {
		goto fi
	}
	nD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	Fn12725(m, nD)
	a = m.M
fi:
	fJ = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < fJ {
		goto a6
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, _consts[22])) = fK
	if fK != 0 {
		goto a6
	}
	Fn2144(m, fI)
	a = m.M
a6:
	m.G0 = i + 64
	vC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	nE = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nE
	*(*int64)(unsafe.Add(a, uint32(l0))) = vC
	Fn8743(m, b+64)
	a = m.M
	goto a
cc:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	nq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(nq)+87)))
	if nr&4 != 0 {
		goto dP
	}
	fx = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < fx {
		goto fj
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = fx + 1
fj:
	fy = 20216096
	ns = m.G0
	h = ns - 64
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fy
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = h + 28
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = h + 8
	nt = Fn9156(m, h+16, h+40)
	a = m.M
	if nt != 0 {
		goto fk
	}
	nu = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = nu
	vy = *(*int64)(unsafe.Add(a, uint32(h)+28))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = vy
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(h+16)
	Fn8591(m, b+288, 16780778, h+40)
	a = m.M
	nv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if nv == 0 {
		goto fl
	}
	nw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Fn12725(m, nw)
	a = m.M
fl:
	fz = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < fz {
		goto a7
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = fA
	if fA != 0 {
		goto a7
	}
	Fn2144(m, fy)
	a = m.M
a7:
	m.G0 = h + 64
	vz = *(*int64)(unsafe.Add(a, uint32(b)+288))
	nx = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nx
	*(*int64)(unsafe.Add(a, uint32(l0))) = vz
	goto a
cb:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	ni = *(*int32)(unsafe.Add(a, uint32(D)+4))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(ni)+87)))
	if nj&2 != 0 {
		goto dR
	}
	ft = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1073741823 < ft {
		goto fm
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = ft + 1
fm:
	fu = 20187664
	nk = m.G0
	g = nk - 64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = g + 28
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = g + 8
	nl = Fn9156(m, g+16, g+40)
	a = m.M
	if nl != 0 {
		goto fn
	}
	nm = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = nm
	vw = *(*int64)(unsafe.Add(a, uint32(g)+28))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = vw
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(g+16)
	Fn8591(m, b+288, 16780778, g+40)
	a = m.M
	nn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if nn == 0 {
		goto fo
	}
	no = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Fn12725(m, no)
	a = m.M
fo:
	fv = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1073741823 < fv {
		goto a8
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, _consts[24])) = fw
	if fw != 0 {
		goto a8
	}
	Fn2144(m, fu)
	a = m.M
a8:
	m.G0 = g + 64
	vx = *(*int64)(unsafe.Add(a, uint32(b)+288))
	np = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = np
	*(*int64)(unsafe.Add(a, uint32(l0))) = vx
	goto a
ca:
	fi = *(*int32)(unsafe.Add(a, uint32(l2)))
	dh = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	if dh == 20152128 {
		goto aO
	}
	fj = 20152128
	di = *(*int32)(unsafe.Add(a, uint32(dh+172)))
	if di != 0 {
		goto fp
	}
	dj = dh
fq:
	if dj != fj {
		goto fr
	}
	dm = 1
a9:
	if dm != 0 {
		goto aO
	}
	fp = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < fp {
		goto fs
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = fp + 1
fs:
	fq = 20152128
	nc = m.G0
	f = nc - 64
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fq
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fi
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = f + 28
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = f + 8
	nd = Fn9156(m, f+16, f+40)
	a = m.M
	if nd != 0 {
		goto ft
	}
	ne = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ne
	vu = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = vu
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(f+16)
	Fn8591(m, b+288, 16780778, f+40)
	a = m.M
	nf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if nf == 0 {
		goto fu
	}
	ng = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Fn12725(m, ng)
	a = m.M
fu:
	fr = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < fr {
		goto ba
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, _consts[25])) = fs
	if fs != 0 {
		goto ba
	}
	Fn2144(m, fq)
	a = m.M
ba:
	m.G0 = f + 64
	vv = *(*int64)(unsafe.Add(a, uint32(b)+288))
	nh = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nh
	*(*int64)(unsafe.Add(a, uint32(l0))) = vv
	goto a
b9:
	bp = *(*int32)(unsafe.Add(a, uint32(l2)))
	m3 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(m3)+87)))
	if m4&8 != 0 {
		goto dT
	}
	fe = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < fe {
		goto fv
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = fe + 1
fv:
	ff = 20154224
	m5 = m.G0
	e = m5 - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ff
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = e + 28
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = e + 8
	m6 = Fn9156(m, e+16, e+40)
	a = m.M
	if m6 != 0 {
		goto fw
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = m7
	vs = *(*int64)(unsafe.Add(a, uint32(e)+28))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = vs
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(e+16)
	Fn8591(m, b+288, 16780778, e+40)
	a = m.M
	m8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if m8 == 0 {
		goto fx
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn12725(m, m9)
	a = m.M
fx:
	fg = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < fg {
		goto bb
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, _consts[26])) = fh
	if fh != 0 {
		goto bb
	}
	Fn2144(m, ff)
	a = m.M
bb:
	m.G0 = e + 64
	vt = *(*int64)(unsafe.Add(a, uint32(b)+288))
	na = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = na
	*(*int64)(unsafe.Add(a, uint32(l0))) = vt
	goto a
b8:
	dg = *(*int32)(unsafe.Add(a, uint32(l2)))
	mV = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(mV)+87)))
	if mW&16 != 0 {
		goto dU
	}
	fa = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < fa {
		goto fy
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = fa + 1
fy:
	fb = 20225472
	mX = m.G0
	d = mX - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fb
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = d + 28
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 8
	mY = Fn9156(m, d+16, d+40)
	a = m.M
	if mY != 0 {
		goto fz
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = mZ
	vq = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = vq
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(d+16)
	Fn8591(m, b+288, 16780778, d+40)
	a = m.M
	m0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if m0 == 0 {
		goto fA
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn12725(m, m1)
	a = m.M
fA:
	fc = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < fc {
		goto bc
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, _consts[27])) = fd
	if fd != 0 {
		goto bc
	}
	Fn2144(m, fb)
	a = m.M
bc:
	m.G0 = d + 64
	vr = *(*int64)(unsafe.Add(a, uint32(b)+288))
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = m2
	*(*int64)(unsafe.Add(a, uint32(l0))) = vr
	goto a
b7:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	e5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	e6 = Fn2152(m, e5)
	a = m.M
	if e6 != 0 {
		goto fB
	}
	e7 = b + 296
	mO = m.G0
	df = mO - 16
	m.G0 = df
	bo = Fn4125(m)
	a = m.M
	if bo == 0 {
		goto fC
	}
	mP = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	mQ = *(*int32)(unsafe.Add(a, _consts[2]))
	if mQ == 2 {
		goto fD
	}
	Fn8564(m, df+15)
	a = m.M
fD:
	mR = *(*int32)(unsafe.Add(a, _consts[3]))
	if mP == mR {
		goto fE
	}
	Fn8565(m, e7, bo)
	a = m.M
fF:
	m.G0 = df + 16
	vm = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = vp
	e8 = 1
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e8
	mS = Fn8801(m, e5, b+128, b+64, 19618064)
	a = m.M
	if mS != 0 {
		goto c4
	}
	mT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9121(m, l0, l3, e9, mU)
	a = m.M
	if mT == 0 {
		goto a
	}
	Fn12726(m, e9)
	a = m.M
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = de + 4
	mN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(mN+de))) = 1819047278
	goto a
fH:
	mM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	de = mM
	goto au
cw:
	e1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	mH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	e2 = 8
	e3 = e1 << 1
	if uint32(db) < uint32(e3) {
		goto fI
	}
	dc = db
fJ:
	if uint32(dc) < uint32(e2) {
		goto fK
	}
	dd = dc
fL:
	Fn8635(m, ap+4, e1, mH, dd, eZ, eZ)
	a = m.M
	mI = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if mI != 1 {
		goto fM
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	mK = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	Fn8633(m, mJ, mK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fI:
	dc = e3
	goto fJ
fK:
	dd = e2
	goto fL
fM:
	mL = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dd
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = mL
	m.G0 = ap + 16
	goto fH
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e6
	e8 = e4
	goto fG
fE:
	Fn8570(m, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fC:
	Fn8566(m, e7)
	a = m.M
	goto fF
fz:
	Fn8600(m, 20089860, 55, d+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fw:
	Fn8600(m, 20089860, 55, e+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dm = dl
	goto a9
fp:
	fl = 0
	fm = *(*int32)(unsafe.Add(a, uint32(di+8)))
	if fm < 1 {
		dl = fl
		goto P
	}
	dk = di + 16
	fn = fm
fN:
	nb = *(*int32)(unsafe.Add(a, uint32(dk)))
	if nb == fj {
		goto fO
	}
	fo = fn + -1
	if fo == 0 {
		dl = fl
		goto P
	}
	dk = dk + 4
	fn = fo
	goto fN
fP:
	dl = 0
	goto P
fr:
	fk = *(*int32)(unsafe.Add(a, uint32(dj+128)))
	if fk != 0 {
		dj = fk
		goto fq
	}
	goto fP
fO:
	dm = 1
	goto a9
ft:
	Fn8600(m, 20089860, 55, f+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fn:
	Fn8600(m, 20089860, 55, g+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fk:
	Fn8600(m, 20089860, 55, h+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ds = dr
	goto a5
fd:
	fD = 0
	fE = *(*int32)(unsafe.Add(a, uint32(do+8)))
	if fE < 1 {
		dr = fD
		goto Q
	}
	dq = do + 16
	fF = fE
fQ:
	ny = *(*int32)(unsafe.Add(a, uint32(dq)))
	if ny == fB {
		goto fR
	}
	fG = fF + -1
	if fG == 0 {
		dr = fD
		goto Q
	}
	dq = dq + 4
	fF = fG
	goto fQ
fS:
	dr = 0
	goto Q
ff:
	fC = *(*int32)(unsafe.Add(a, uint32(dp+128)))
	if fC != 0 {
		dp = fC
		goto fe
	}
	goto fS
fR:
	ds = 1
	goto a5
fh:
	Fn8600(m, 20089860, 55, i+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	dy = dx
	goto a3
e7:
	fN = 0
	fO = *(*int32)(unsafe.Add(a, uint32(du+8)))
	if fO < 1 {
		dx = fN
		goto R
	}
	dw = du + 16
	fP = fO
fT:
	nF = *(*int32)(unsafe.Add(a, uint32(dw)))
	if nF == fL {
		goto fU
	}
	fQ = fP + -1
	if fQ == 0 {
		dx = fN
		goto R
	}
	dw = dw + 4
	fP = fQ
	goto fT
fV:
	dx = 0
	goto R
e9:
	fM = *(*int32)(unsafe.Add(a, uint32(dv+128)))
	if fM != 0 {
		dv = fM
		goto e8
	}
	goto fV
fU:
	dy = 1
	goto a3
fb:
	Fn8600(m, 20089860, 55, j+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e6:
	Fn11406(m, az+4)
	a = m.M
	goto a2
e3:
	Fn8600(m, 20089860, 55, k+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	dF = dE
	goto a0
eW:
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(dB+8)))
	if f8 < 1 {
		dE = f7
		goto S
	}
	dD = dB + 16
	f9 = f8
fW:
	n6 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if n6 == f5 {
		goto fX
	}
	ga = f9 + -1
	if ga == 0 {
		dE = f7
		goto S
	}
	dD = dD + 4
	f9 = ga
	goto fW
fY:
	dE = 0
	goto S
eY:
	f6 = *(*int32)(unsafe.Add(a, uint32(dC+128)))
	if f6 != 0 {
		dC = f6
		goto eX
	}
	goto fY
fX:
	dF = 1
	goto a0
fZ:
	vM = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = vP
	Fn8999(m, b+64, b+128)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ge
	mf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mf
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ge
	*(*int64)(unsafe.Add(a, uint32(l0))) = mf
	goto a
e1:
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 20193232
	*(*int32)(unsafe.Add(a, uint32(bs))) = O
	gd = 0
	*(*uint8)(unsafe.Add(a, uint32(aA)+28)) = uint8(gd)
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = bs
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(gd)
	goto fZ
eR:
	Y = b + 288
	n9 = 20539700
	gf = b + 128
	oa = 0
	ob = m.G0
	J = ob - 64
	m.G0 = J
	gg = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = oa
	gh = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = gh
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = gg
	vQ = *(*int64)(unsafe.Add(a, uint32(gf)))
	*(*int64)(unsafe.Add(a, uint32(J))) = vQ
	oc = *(*int32)(unsafe.Add(a, uint32(gf)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = oc
	gi = 20539704
	od = *(*int32)(unsafe.Add(a, _consts[17]))
	if od != 2 {
		goto f0
	}
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = gj
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = gi
	Fn4273(m, gh)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[10])) = gg
	oe = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if oe == gj {
		goto T
	}
	Fn8563(m)
	a = m.M
T:
	m.G0 = J + 64
	og = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if og != 0 {
		goto c2
	}
	oh = *(*int32)(unsafe.Add(a, uint32(b)+292))
	gm = oh
	goto eS
f0:
	Fn9145(m, J+24, n9, J)
	a = m.M
	vR = *(*int64)(unsafe.Add(a, uint32(J)+24))
	if vR == 1 {
		vS = *(*int64)(unsafe.Add(a, uint32(J)+56))
		*(*int64)(unsafe.Add(a, uint32(Y)+32)) = vS
		vT = *(*int64)(unsafe.Add(a, uint32(J)+48))
		*(*int64)(unsafe.Add(a, uint32(Y)+24)) = vT
		vU = *(*int64)(unsafe.Add(a, uint32(J)+40))
		*(*int64)(unsafe.Add(a, uint32(Y)+16)) = vU
		vV = *(*int64)(unsafe.Add(a, uint32(J)+32))
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = vV
		*(*int32)(unsafe.Add(a, uint32(Y))) = 1
		goto T
	}
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = gk
	of = *(*int32)(unsafe.Add(a, _consts[28]))
	if of != 0 {
		goto f1
	}
	gl = gk
f2:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = gl
	goto T
f1:
	gl = gi
	goto f2
eU:
	Fn8600(m, 20089860, 55, l+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	os = m.G0
	n = os - 64
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = gr
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = n + 28
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = n + 8
	ot = Fn9156(m, n+16, n+40)
	a = m.M
	if ot != 0 {
		goto f3
	}
	ou = *(*int32)(unsafe.Add(a, uint32(n)+36))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ou
	v2 = *(*int64)(unsafe.Add(a, uint32(n)+28))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = v2
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(n+16)
	Fn8591(m, b+288, 16780778, n+40)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ov == 0 {
		goto f4
	}
	ow = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Fn12725(m, ow)
	a = m.M
f4:
	gt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gt {
		goto be
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gu
	if gu != 0 {
		goto be
	}
	Fn2144(m, aC)
	a = m.M
be:
	m.G0 = n + 64
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	ox = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ox
	*(*int64)(unsafe.Add(a, uint32(l0))) = v3
	goto a
f5:
	aC = *(*int32)(unsafe.Add(a, uint32(or)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gs {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = gs + 1
	goto bd
eQ:
	or = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.G0 = F + 80
	goto f5
f3:
	Fn8600(m, 20089860, 55, n+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	oC = m.G0
	o = oC - 64
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = gv
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = o + 28
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = o + 8
	oD = Fn9156(m, o+16, o+40)
	a = m.M
	if oD != 0 {
		goto f6
	}
	oE = *(*int32)(unsafe.Add(a, uint32(o)+36))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = oE
	v8 = *(*int64)(unsafe.Add(a, uint32(o)+28))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = v8
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(o+16)
	Fn8591(m, b+288, 16780778, o+40)
	a = m.M
	oF = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if oF == 0 {
		goto f7
	}
	oG = *(*int32)(unsafe.Add(a, uint32(o)+20))
	Fn12725(m, oG)
	a = m.M
f7:
	gx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gx {
		goto bg
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gy
	if gy != 0 {
		goto bg
	}
	Fn2144(m, aD)
	a = m.M
bg:
	m.G0 = o + 64
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	oH = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = oH
	*(*int64)(unsafe.Add(a, uint32(l0))) = v9
	goto a
f8:
	aD = *(*int32)(unsafe.Add(a, uint32(oB)))
	gw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gw {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = gw + 1
	goto bf
eP:
	oB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	m.G0 = G + 80
	goto f8
f6:
	Fn8600(m, 20089860, 55, o+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	oM = m.G0
	p = oM - 64
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = gz
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = p + 28
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = p + 8
	oN = Fn9156(m, p+16, p+40)
	a = m.M
	if oN != 0 {
		goto f9
	}
	oO = *(*int32)(unsafe.Add(a, uint32(p)+36))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = oO
	we = *(*int64)(unsafe.Add(a, uint32(p)+28))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = we
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(p+16)
	Fn8591(m, b+288, 16780778, p+40)
	a = m.M
	oP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if oP == 0 {
		goto ga
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	Fn12725(m, oQ)
	a = m.M
ga:
	gB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gB {
		goto bi
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gC
	if gC != 0 {
		goto bi
	}
	Fn2144(m, aE)
	a = m.M
bi:
	m.G0 = p + 64
	wf = *(*int64)(unsafe.Add(a, uint32(b)+288))
	oR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = oR
	*(*int64)(unsafe.Add(a, uint32(l0))) = wf
	goto a
gb:
	aE = *(*int32)(unsafe.Add(a, uint32(oL)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gA {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = gA + 1
	goto bh
eO:
	oL = *(*int32)(unsafe.Add(a, uint32(H)+12))
	m.G0 = H + 80
	goto gb
f9:
	Fn8600(m, 20089860, 55, p+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if a3 == 0 {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a3
	dH = b + 64
	oT = m.G0
	aF = oT - 16
	m.G0 = aF
	oU = *(*int32)(unsafe.Add(a, uint32(l4)+204))
	gD = *(*int32)(unsafe.Add(a, uint32(b+288)))
	oV = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(gD)+64))
	Fn8998(m, aF+4, oW+8, l2, l3, l4)
	a = m.M
	oX = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if oX == -1 {
		goto gd
	}
	oY = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(dH)+8)) = oY
	wk = *(*int64)(unsafe.Add(a, uint32(aF)+4))
	*(*int64)(unsafe.Add(a, uint32(dH))) = wk
ge:
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = oU
	m.G0 = aF + 16
	gE = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gE {
		goto i
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gF
	if gF != 0 {
		goto i
	}
	Fn2144(m, a3)
	a = m.M
	goto i
gc:
	aG = b + 288
	oZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = *(*int32)(unsafe.Add(a, uint32(oZ+4)))
	o0 = m.G0
	P = o0 - 32
	m.G0 = P
	gG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gG {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gG + 1
gf:
	gH = P + 12
	Fn8725(m, gH, aH)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = base.I64_extend_i32_u(int32(4641))<<32 | base.I64_extend_i32_u(gH)
	Fn8591(m, P, 16779855, P+24)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(P)+16))
	o1 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	switch o1 + 1 {
	case 0:
		goto gg
	case 1:
		goto j
	default:
	}
	Fn12725(m, bt)
	a = m.M
j:
	gK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gK {
		goto bj
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gL
	if gL != 0 {
		goto bj
	}
	Fn2144(m, aH)
	a = m.M
bj:
	bu = Fn12722(m, 12)
	a = m.M
	if bu != 0 {
		goto gh
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gd:
	*(*int32)(unsafe.Add(a, uint32(dH))) = -1
	goto ge
gi:
	Fn9002(m, b+64, b+288)
	a = m.M
	goto i
gg:
	gI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gI {
		goto j
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gJ
	if gJ != 0 {
		goto j
	}
	Fn2144(m, bt)
	a = m.M
	goto j
gh:
	o2 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = o2
	wl = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(bu))) = wl
	gM = 0
	*(*uint8)(unsafe.Add(a, uint32(aG)+28)) = uint8(gM)
	*(*int32)(unsafe.Add(a, uint32(aG)+24)) = 19577732
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = bu
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(gM)
	m.G0 = P + 32
	goto gi
eG:
	Fn8670(m, o7, aq+8)
	a = m.M
	goto aY
eH:
	pk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(pk)+87)))
	if pl&32 != 0 {
		goto gj
	}
	gS = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741824 <= gS {
		goto gk
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = gS + 1
gk:
	aJ = b + 288
	gT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gT {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gT + 1
gl:
	bx = Fn12722(m, 8)
	a = m.M
	if bx == 0 {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(bx))) = C
	gU = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ)+28)) = uint8(gU)
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(gU)
	gV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gV {
		goto bk
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gW
	if gW != 0 {
		goto bk
	}
	Fn2144(m, C)
	a = m.M
bk:
	Fn9002(m, b+64, b+288)
	a = m.M
	goto b
eK:
	Fn8570(m, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eL:
	aI = b + 200
	bw = Fn12722(m, 8)
	a = m.M
	if bw != 0 {
		goto gn
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gp:
	goto eM
gn:
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bw))) = 19765396
	gR = 0
	*(*uint8)(unsafe.Add(a, uint32(aI)+28)) = uint8(gR)
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(gR)
	goto gp
gj:
	aK = b + 288
	pm = m.G0
	w = pm - 80
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = 6
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 19598768
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 11
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 19598757
	pn = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = w + 8
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = w + 79
	if pn != 2 {
		goto gq
	}
	gX = 20539524
gr:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = gX
	gY = 0
gs:
	*(*int32)(unsafe.Add(a, uint32(aK))) = gY
	m.G0 = w + 80
	pq = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if pq != 0 {
		goto cy
	}
	pr = *(*int32)(unsafe.Add(a, uint32(b)+292))
	gZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gZ {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gZ + 1
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = pr
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = C
	g0 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g0
	Fn9207(m, b+64, b+288, l4, l3)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g1 {
		goto b
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g2
	if g2 != 0 {
		goto b
	}
	goto av
gm:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gu:
	wu = *(*int64)(unsafe.Add(a, uint32(w)+56))
	*(*int64)(unsafe.Add(a, uint32(aK)+32)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(w)+48))
	*(*int64)(unsafe.Add(a, uint32(aK)+24)) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(aK)+16)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = wx
	gY = 1
	goto gs
gq:
	Fn8829(m, w+24, 20539520, w+64)
	a = m.M
	po = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if po != 0 {
		goto gu
	}
	pp = *(*int32)(unsafe.Add(a, uint32(w)+28))
	gX = pp
	goto gr
eB:
	Fn8670(m, pu, ar+8)
	a = m.M
	goto aX
eE:
	Fn8570(m, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	Z = b + 288
	pJ = 20539680
	g8 = b + 128
	pK = 0
	pL = m.G0
	K = pL - 64
	m.G0 = K
	g9 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = pK
	ha = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = ha
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = g9
	wF = *(*int64)(unsafe.Add(a, uint32(g8)))
	*(*int64)(unsafe.Add(a, uint32(K))) = wF
	pM = *(*int32)(unsafe.Add(a, uint32(g8)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = pM
	hb = 20539684
	pN = *(*int32)(unsafe.Add(a, _consts[12]))
	if pN != 2 {
		goto gv
	}
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = hc
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = hb
	Fn4273(m, ha)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[10])) = g9
	pO = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if pO == hc {
		goto U
	}
	Fn8563(m)
	a = m.M
U:
	m.G0 = K + 64
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if pQ != 0 {
		goto c1
	}
	pR = *(*int32)(unsafe.Add(a, uint32(b)+292))
	hf = pR
	goto ew
gv:
	Fn9145(m, K+24, pJ, K)
	a = m.M
	wG = *(*int64)(unsafe.Add(a, uint32(K)+24))
	if wG == 1 {
		wH = *(*int64)(unsafe.Add(a, uint32(K)+56))
		*(*int64)(unsafe.Add(a, uint32(Z)+32)) = wH
		wI = *(*int64)(unsafe.Add(a, uint32(K)+48))
		*(*int64)(unsafe.Add(a, uint32(Z)+24)) = wI
		wJ = *(*int64)(unsafe.Add(a, uint32(K)+40))
		*(*int64)(unsafe.Add(a, uint32(Z)+16)) = wJ
		wK = *(*int64)(unsafe.Add(a, uint32(K)+32))
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = wK
		*(*int32)(unsafe.Add(a, uint32(Z))) = 1
		goto U
	}
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = hd
	pP = *(*int32)(unsafe.Add(a, _consts[30]))
	if pP != 0 {
		goto gw
	}
	he = hd
gx:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = he
	goto U
gw:
	he = hb
	goto gx
ey:
	Fn8600(m, 20089860, 55, q+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	Fn8670(m, p0, as+8)
	a = m.M
	goto aV
ep:
	a6 = b + 64
	qd = m.G0
	s = qd - 112
	m.G0 = s
	a7 = Fn2152(m, a5)
	a = m.M
	if a7 != 0 {
		goto gy
	}
	ho = s + 80
	Fn8616(m, ho)
	a = m.M
	Fn9002(m, a6, ho)
	a = m.M
V:
	m.G0 = s + 112
	hs = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hs {
		goto O
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ht
	if ht != 0 {
		goto O
	}
	Fn2144(m, a5)
	a = m.M
	goto O
es:
	Fn8570(m, bz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
et:
	aM = b + 128
	bA = Fn12722(m, 8)
	a = m.M
	if bA != 0 {
		goto gz
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gA:
	goto eu
gz:
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bA))) = 19765396
	hn = 0
	*(*uint8)(unsafe.Add(a, uint32(aM)+28)) = uint8(hn)
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(hn)
	goto gA
gy:
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = 0
	hp = Fn3114(m, a7, s+40)
	a = m.M
	if hp != 0 {
		goto gB
	}
	Fn8616(m, s+8)
	a = m.M
	qe = *(*int32)(unsafe.Add(a, uint32(s)+8))
	qf = *(*int32)(unsafe.Add(a, uint32(s)+36))
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = qf
	wU = *(*int64)(unsafe.Add(a, uint32(s)+28))
	*(*int64)(unsafe.Add(a, uint32(s)+60)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(s)+20))
	*(*int64)(unsafe.Add(a, uint32(s)+52)) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(s)+12))
	*(*int64)(unsafe.Add(a, uint32(s)+44)) = wW
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = qe
	Fn9002(m, a6, s+40)
	a = m.M
bl:
	hq = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hq {
		goto V
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hr
	if hr != 0 {
		goto V
	}
	Fn2144(m, a7)
	a = m.M
	goto V
gB:
	qg = *(*int32)(unsafe.Add(a, uint32(s)+40))
	Fn9121(m, s, l3, hp, qg)
	a = m.M
	qh = *(*int32)(unsafe.Add(a, uint32(s)))
	if qh != -1 {
		qi = *(*int32)(unsafe.Add(a, uint32(s)+8))
		*(*int32)(unsafe.Add(a, uint32(a6)+8)) = qi
		wX = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(a6))) = wX
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = -1
	goto bl
W:
	dR = dQ
	goto aT
eh:
	hw = 0
	hx = *(*int32)(unsafe.Add(a, uint32(dN+8)))
	if hx < 1 {
		dQ = hw
		goto W
	}
	dP = dN + 16
	hy = hx
gC:
	ql = *(*int32)(unsafe.Add(a, uint32(dP)))
	if ql == hu {
		goto gD
	}
	hz = hy + -1
	if hz == 0 {
		dQ = hw
		goto W
	}
	dP = dP + 4
	hy = hz
	goto gC
gE:
	dQ = 0
	goto W
ej:
	hv = *(*int32)(unsafe.Add(a, uint32(dO+128)))
	if hv != 0 {
		dO = hv
		goto ei
	}
	goto gE
gD:
	dR = 1
	goto aT
el:
	Fn8600(m, 20089860, 55, r+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	hH = t + 28
	Fn9137(m, hH, dS)
	a = m.M
	w2 = *(*int64)(unsafe.Add(a, uint32(t)+28))
	qE = *(*int32)(unsafe.Add(a, uint32(t)+36))
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = qE
	*(*int64)(unsafe.Add(a, uint32(t)+28)) = w2
	Fn8600(m, 19579088, 14, hH, 19579072, 19579104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	Fn8600(m, 20089860, 55, t+47, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	w1 = *(*int64)(unsafe.Add(a, uint32(at)+8))
	Fn9093(m, l0, l3, w1)
	a = m.M
	goto aS
ee:
	if aN == 0 {
		dT = bC
		goto aR
	}
	bD = bC
	goto ef
d8:
	qO = *(*int32)(unsafe.Add(a, uint32(l3)))
	dW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(qO-dW) {
		dX = dW
		goto gF
	}
	hK = 1
	Fn8631(m, l3, dW, 4, hK, hK)
	a = m.M
	qP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dX = qP
gF:
	qQ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(qQ+dX))) = 1702195828
	hL = dX + 4
	goto ea
d2:
	bF = Fn4125(m)
	a = m.M
	if bF == 0 {
		goto d3
	}
	qT = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	qU = *(*int32)(unsafe.Add(a, _consts[2]))
	if qU == 2 {
		goto gG
	}
	Fn8564(m, bE+47)
	a = m.M
gG:
	qV = *(*int32)(unsafe.Add(a, _consts[3]))
	if qT != qV {
		goto gH
	}
	Fn8570(m, bF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	Aq = *(*float64)(unsafe.Add(a, uint32(dY)+8))
	*(*float64)(unsafe.Add(a, uint32(au)+8)) = Aq
	goto d4
gH:
	a9 = bE + 8
	Fn8565(m, a9, bF)
	a = m.M
	w3 = *(*int64)(unsafe.Add(a, uint32(a9)+24))
	*(*int64)(unsafe.Add(a, uint32(au)+32)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(a9)+16))
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = w6
	mj = 1
	goto d5
bm:
	qX = *(*int32)(unsafe.Add(a, uint32(l3)))
	dZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(qX-dZ) {
		d0 = dZ
		goto gI
	}
	hN = 1
	Fn8631(m, l3, dZ, 4, hN, hN)
	a = m.M
	qY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	d0 = qY
gI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d0 + 4
	qZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(qZ+d0))) = 1819047278
	goto h
gJ:
	if -1 < base.I64_reinterpret_f64(bn) {
		goto gK
	}
	Fn9121(m, l0, l3, 19580168, 9)
	a = m.M
	goto h
gL:
	Fn9121(m, l0, l3, 19630217, 3)
	a = m.M
	goto h
d7:
	switch hM & 255 {
	default:
		goto bm
	case 1:
		goto aQ
	case 2:
		goto gJ
	}
d6:
	switch hM & 255 {
	default:
		goto bm
	case 1:
		goto aQ
	case 2:
		goto gL
	}
gK:
	Fn9121(m, l0, l3, 19580177, 8)
	a = m.M
	goto h
dV:
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn9121(m, b+288, l3, hO, q6)
	a = m.M
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if q7 == -1 {
		goto gM
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q8
	xa = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = xa
	goto aP
dY:
	Fn8570(m, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	Fn8566(m, hP)
	a = m.M
	goto dZ
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto aP
d0:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
dS:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mk
	bH = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	bI = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if bI == 0 {
		goto v
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bI)))
	if hT < 1073741824 {
		goto c0
	}
	goto v
dQ:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ml
	bJ = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	bK = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if bK == 0 {
		goto z
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bK)))
	if hW < 1073741824 {
		goto cZ
	}
	goto z
dO:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mm
	hY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hY {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = hY + 1
gN:
	rk = m.G0
	L = rk - 80
	m.G0 = L
	ah = Fn571(m, W)
	a = m.M
	if ah != 0 {
		goto gO
	}
	bL = Fn4125(m)
	a = m.M
	if bL == 0 {
		goto gP
	}
	rl = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	rm = *(*int32)(unsafe.Add(a, _consts[2]))
	if rm == 2 {
		goto gQ
	}
	Fn8564(m, L+79)
	a = m.M
gQ:
	rn = *(*int32)(unsafe.Add(a, _consts[3]))
	if rl == rn {
		goto gR
	}
	Fn8565(m, L+40, bL)
	a = m.M
gS:
	bM = L + 40
	xc = *(*int64)(unsafe.Add(a, uint32(bM)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(bM)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = xd
	xe = *(*int64)(unsafe.Add(a, uint32(bM)+8))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(L))) = xf
	Fn8600(m, 19764688, 29, L, 19763416, 19764720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aa = b + 288
	h1 = 0
	ro = m.G0
	y = ro - 96
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h1
	h2 = Fn597(m, ah, y+8)
	a = m.M
	if h2 < h1 {
		goto gT
	}
	if h2 != 0 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 2
bn:
	m.G0 = y + 96
	ru = *(*int32)(unsafe.Add(a, uint32(b)+288))
	switch ru {
	case 0:
		goto gV
	default:
	case 2:
		goto gW
	}
	xo = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = xp
	xq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = xr
	rv = m.G0
	Q = rv - 32
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(Q))) = 19765996
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = b + 128
	mn = 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(mn)%64) | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(mn)%64) | base.I64_extend_i32_u(Q)
	Fn8594(m, 16780435, Q+16, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gR:
	Fn8570(m, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gO:
	hZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hZ {
		goto bo
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = h0
	if h0 != 0 {
		goto bo
	}
	Fn2144(m, W)
	a = m.M
bo:
	m.G0 = L + 80
	goto k
gP:
	Fn8566(m, L+40)
	a = m.M
	goto gS
bp:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1
	bO = y + 56
	xg = *(*int64)(unsafe.Add(a, uint32(bO)))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(y)+12))
	*(*int64)(unsafe.Add(a, uint32(aa)+4)) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(y)+20))
	*(*int64)(unsafe.Add(a, uint32(aa)+12)) = xj
	xk = *(*int64)(unsafe.Add(a, uint32(bO)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(y)+28))
	*(*int64)(unsafe.Add(a, uint32(aa)+20)) = xl
	xm = *(*int64)(unsafe.Add(a, uint32(bO)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(y)+36))
	*(*int64)(unsafe.Add(a, uint32(aa)+28)) = xn
	rt = *(*int32)(unsafe.Add(a, uint32(y)+44))
	*(*int32)(unsafe.Add(a, uint32(aa)+36)) = rt
	goto bn
gX:
	Fn8566(m, y+56)
	a = m.M
	goto bp
gY:
	Fn8565(m, y+56, bN)
	a = m.M
	goto bp
gU:
	rs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = rs
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	goto bn
gT:
	bN = Fn4125(m)
	a = m.M
	if bN == 0 {
		goto gX
	}
	rp = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	rq = *(*int32)(unsafe.Add(a, _consts[2]))
	if rq == 2 {
		goto gZ
	}
	Fn8564(m, y+95)
	a = m.M
gZ:
	rr = *(*int32)(unsafe.Add(a, _consts[3]))
	if rp != rr {
		goto gY
	}
	Fn8570(m, bN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gV:
	rw = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = rw
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 112
	Fn9209(m, b+288, b+32, b+128)
	a = m.M
	rx = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if rx == -1 {
		goto g0
	}
	ry = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ry
	xt = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xt
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	h5 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < h5 {
		goto bq
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = h6
	if h6 != 0 {
		goto bq
	}
	Fn2144(m, d3)
	a = m.M
bq:
	h7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < h7 {
		goto br
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = h8
	if h8 != 0 {
		goto br
	}
	Fn2144(m, ah)
	a = m.M
br:
	Fn8743(m, b+64)
	a = m.M
	goto a
gW:
	h3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < h3 {
		goto bs
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = h4
	if h4 != 0 {
		goto bs
	}
	Fn2144(m, ah)
	a = m.M
bs:
	xs = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = xs
	Fn9107(m, l0, b+288)
	a = m.M
	Fn8743(m, b+64)
	a = m.M
	goto a
g0:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	h9 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < h9 {
		goto k
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = ia
	if ia != 0 {
		goto k
	}
	Fn2144(m, d4)
	a = m.M
	goto k
dN:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mo
	rA = m.G0
	N = rA - 80
	m.G0 = N
	ic = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ic {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ic + 1
g1:
	ai = Fn571(m, X)
	a = m.M
	if ai != 0 {
		goto g2
	}
	bP = Fn4125(m)
	a = m.M
	if bP == 0 {
		goto g3
	}
	rB = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	rC = *(*int32)(unsafe.Add(a, _consts[2]))
	if rC == 2 {
		goto g4
	}
	Fn8564(m, N+79)
	a = m.M
g4:
	rD = *(*int32)(unsafe.Add(a, _consts[3]))
	if rB == rD {
		goto g5
	}
	Fn8565(m, N+40, bP)
	a = m.M
g6:
	bQ = N + 40
	xu = *(*int64)(unsafe.Add(a, uint32(bQ)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(bQ)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(bQ)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(bQ)))
	*(*int64)(unsafe.Add(a, uint32(N))) = xx
	Fn8600(m, 19764736, 35, N, 19763416, 19764772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ab = b + 288
	ig = 0
	rE = m.G0
	z = rE - 96
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ig
	ih = Fn597(m, ai, z+8)
	a = m.M
	if ih < ig {
		goto g7
	}
	if ih != 0 {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 2
bt:
	m.G0 = z + 96
	rK = *(*int32)(unsafe.Add(a, uint32(b)+288))
	switch rK {
	case 0:
		goto g9
	default:
	case 2:
		goto ha
	}
	xG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = xJ
	rL = m.G0
	R = rL - 32
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(R))) = 19766048
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b + 128
	mp = 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(mp)%64) | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(mp)%64) | base.I64_extend_i32_u(R)
	Fn8594(m, 16780435, R+16, 19766088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g5:
	Fn8570(m, bP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g2:
	id = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < id {
		goto bu
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ie
	if ie != 0 {
		goto bu
	}
	Fn2144(m, X)
	a = m.M
bu:
	m.G0 = N + 80
	goto l
g3:
	Fn8566(m, N+40)
	a = m.M
	goto g6
bv:
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	bS = z + 56
	xy = *(*int64)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(z)+12))
	*(*int64)(unsafe.Add(a, uint32(ab)+4)) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(bS)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(z)+20))
	*(*int64)(unsafe.Add(a, uint32(ab)+12)) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(bS)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(z)+28))
	*(*int64)(unsafe.Add(a, uint32(ab)+20)) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(bS)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(z)+36))
	*(*int64)(unsafe.Add(a, uint32(ab)+28)) = xF
	rJ = *(*int32)(unsafe.Add(a, uint32(z)+44))
	*(*int32)(unsafe.Add(a, uint32(ab)+36)) = rJ
	goto bt
hb:
	Fn8566(m, z+56)
	a = m.M
	goto bv
hc:
	Fn8565(m, z+56, bR)
	a = m.M
	goto bv
g8:
	rI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = rI
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	goto bt
g7:
	bR = Fn4125(m)
	a = m.M
	if bR == 0 {
		goto hb
	}
	rF = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	rG = *(*int32)(unsafe.Add(a, _consts[2]))
	if rG == 2 {
		goto hd
	}
	Fn8564(m, z+95)
	a = m.M
hd:
	rH = *(*int32)(unsafe.Add(a, _consts[3]))
	if rF != rH {
		goto hc
	}
	Fn8570(m, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g9:
	rM = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = rM
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 112
	Fn9209(m, b+288, b+32, b+128)
	a = m.M
	rN = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if rN == -1 {
		goto he
	}
	rO = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = rO
	xL = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xL
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ik = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < ik {
		goto bw
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = il
	if il != 0 {
		goto bw
	}
	Fn2144(m, d5)
	a = m.M
bw:
	im = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < im {
		goto bx
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = in
	if in != 0 {
		goto bx
	}
	Fn2144(m, ai)
	a = m.M
bx:
	Fn8743(m, b+64)
	a = m.M
	goto a
ha:
	ii = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ii {
		goto by
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ij
	if ij != 0 {
		goto by
	}
	Fn2144(m, ai)
	a = m.M
by:
	xK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = xK
	Fn9107(m, l0, b+288)
	a = m.M
	Fn8743(m, b+64)
	a = m.M
	goto a
he:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	io = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < io {
		goto l
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = ip
	if ip != 0 {
		goto l
	}
	Fn2144(m, d6)
	a = m.M
	goto l
dM:
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bT))) = 19765396
	iq = 0
	*(*uint8)(unsafe.Add(a, uint32(aO)+28)) = uint8(iq)
	*(*int32)(unsafe.Add(a, uint32(aO)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = bT
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(iq)
	goto aL
dK:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mq
	bU = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	bV = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if bV == 0 {
		goto D
	}
	is = *(*int32)(unsafe.Add(a, uint32(bV)))
	if is < 1073741824 {
		goto cY
	}
	goto D
M:
	rS = *(*int32)(unsafe.Add(a, uint32(O+8)))
	iv = rS
	goto dH
dI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
dB:
	Fn8570(m, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = iw
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = d9
	rZ = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = rZ
	ix = iw
	goto dD
dz:
	Fn8566(m, aP+8)
	a = m.M
	goto dC
dE:
	xW = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b))) = xW
	r1 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r1
	Fn9211(m, b+288, b, l4, l3)
	a = m.M
	r2 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if r2 != -1 {
		r3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r3
		xX = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(l0))) = xX
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
aJ:
	se = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	sf = 123
	*(*uint8)(unsafe.Add(a, uint32(se+ef))) = uint8(sf)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ef + 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = base.I64_extend_i32_u(l3)<<32 | 256
	sg = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if sg == 3 {
		goto bz
	}
	sh = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	switch sh {
	default:
	case 2:
		goto hf
	case 3:
		goto bz
	}
	si = 0
	sj = 2
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(sj)
	bZ = Fn12722(m, 112)
	a = m.M
	if bZ == si {
		goto hg
	}
	sk = 32
	*(*uint8)(unsafe.Add(a, uint32(bZ)+8)) = uint8(sk)
	*(*int64)(unsafe.Add(a, uint32(bZ))) = 4294967297
	sl = 0
	sm = 3
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(sm)
	*(*int32)(unsafe.Add(a, _consts[32])) = bZ
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	sn = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if ea != sn {
		goto bA
	}
	iE = ag
hh:
	so = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if so == -1 {
		goto cX
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eg
	sp = Fn1785(m, iE, b+68, b+128, b+288, eg)
	a = m.M
	if sp == 0 {
		goto hi
	}
	sq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sq + -1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+128))
	iF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iF {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = iF + 1
hj:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+288))
	iG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iG {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = iG + 1
hk:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	Fn8830(m, b+288, b+244, l4)
	a = m.M
	sr = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if sr != 1 {
		goto hl
	}
	xY = *(*int64)(unsafe.Add(a, uint32(b)+296))
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = xY
	Fn9002(m, b+32, b+128)
	a = m.M
m:
	i2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < i2 {
		goto bB
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = i3
	if i3 != 0 {
		goto bB
	}
	Fn2144(m, ad)
	a = m.M
bB:
	i4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < i4 {
		goto bC
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = i5
	if i5 != 0 {
		goto bC
	}
	Fn2144(m, ac)
	a = m.M
bC:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+64))
	i6 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < i6 {
		goto bD
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = i7
	if i7 != 0 {
		goto bD
	}
	Fn2144(m, ev)
	a = m.M
bD:
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if s4 == -1 {
		goto n
	}
hm:
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s5
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x9
	goto a
hn:
	sd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ef = sd
	goto aJ
dw:
	iB = *(*int32)(unsafe.Add(a, uint32(l3)))
	r8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iC = 8
	iD = iB << 1
	if uint32(ec) < uint32(iD) {
		goto ho
	}
	ed = ec
hp:
	if uint32(ed) < uint32(iC) {
		goto hq
	}
	ee = ed
hr:
	Fn8635(m, av+4, iB, r8, ee, bY, bY)
	a = m.M
	r9 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if r9 != 1 {
		goto hs
	}
	sa = *(*int32)(unsafe.Add(a, uint32(av)+8))
	sb = *(*int32)(unsafe.Add(a, uint32(av)+12))
	Fn8633(m, sa, sb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ho:
	ed = iD
	goto hp
hq:
	ee = iC
	goto hr
hs:
	sc = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ee
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = sc
	m.G0 = av + 16
	goto hn
hf:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hg:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
bA:
	s8 = m.G0
	al = s8 - 32
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = 19590536
	s9 = 1
	*(*uint16)(unsafe.Add(a, uint32(al)+28)) = uint16(s9)
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = al + 12
	Fn11145(m, al+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ht:
	goto bA
c:
	jc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jc {
		goto bE
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jd
	if jd != 0 {
		goto bE
	}
	Fn2144(m, ad)
	a = m.M
bE:
	je = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < je {
		goto bF
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jf
	if jf != 0 {
		goto bF
	}
	Fn2144(m, ac)
	a = m.M
bF:
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	s7 = *(*int32)(unsafe.Add(a, uint32(jg)+8))
	if s6 == s7 {
		iE = jg
		goto hh
	}
	goto ht
hu:
	b5 = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = iS
	b6 = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = iT
	if b6 == 0 {
		goto X
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < i8 {
		goto X
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = i9
	if i9 != 0 {
		goto X
	}
	Fn2144(m, b6)
	a = m.M
X:
	if b5 == 0 {
		goto c
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ja {
		goto c
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jb
	if jb != 0 {
		goto c
	}
	Fn2144(m, b5)
	a = m.M
	goto c
hl:
	sL = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if sL != 1 {
		goto c
	}
	sM = *(*int32)(unsafe.Add(a, uint32(b)+296))
	iS = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	sN = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = sN
	iT = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = sM
	b2 = b + 288
	es = b + 232
	sO = *(*int32)(unsafe.Add(a, _consts[32]))
	iU = 8
	iV = sO + iU
	sP = m.G0
	u = sP - 80
	m.G0 = u
	Fn9148(m, u+iU, iV, b+244, l4)
	a = m.M
	sQ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if sQ != 1 {
		goto hv
	}
	x3 = *(*int64)(unsafe.Add(a, uint32(u)+16))
	x4 = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(u)+72)) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+64)) = x5
	x6 = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = x6
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = x3
	Fn9002(m, b2, u+48)
	a = m.M
bG:
	m.G0 = u + 80
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if s2 == -1 {
		goto hu
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s3
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x8
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = iS
	b4 = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = iT
	if b4 == 0 {
		goto Y
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iY {
		goto Y
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iZ
	if iZ != 0 {
		goto Y
	}
	Fn2144(m, b4)
	a = m.M
Y:
	if b3 == 0 {
		goto m
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < i0 {
		goto m
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = i1
	if i1 != 0 {
		goto m
	}
	Fn2144(m, b3)
	a = m.M
	goto m
hi:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	iH = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < iH {
		goto bH
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = iI
	if iI != 0 {
		goto bH
	}
	Fn2144(m, eh)
	a = m.M
bH:
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if iJ&1 != 0 {
		goto cW
	}
	if iJ&65280 == 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ba = x + 12
	ss = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	ei = ss + -1
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = ei
	st = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+12)))
	if st != 0 {
		goto hw
	}
	su = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aR = su
Z:
	sD = *(*int32)(unsafe.Add(a, uint32(x)))
	if sD != aR {
		er = aR
		goto hx
	}
	eq = 1
	Fn8631(m, x, aR, eq, eq, eq)
	a = m.M
	sE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	er = sE
hx:
	sF = 255
	*(*uint8)(unsafe.Add(a, uint32(b+112))) = uint8(sF)
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = er + 1
	sG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	sH = 125
	*(*uint8)(unsafe.Add(a, uint32(sG+er))) = uint8(sH)
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if sI == 255 {
		goto n
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 128
	sJ = Fn9132(m, b+64, b+288)
	a = m.M
	if sJ != 0 {
		goto cV
	}
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+132))
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if eW&255 != 3 {
		goto hy
	}
	iR = base.I32_wrap_i64(int64(uint64(eW) >> 32))
	sK = *(*int32)(unsafe.Add(a, uint32(iR)+12))
	m.T0[sK].(func(*base.Module, int32))(m, iR)
	a = m.M
hy:
	if iQ == -1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = x2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iQ
	goto hm
hw:
	sv = *(*int32)(unsafe.Add(a, uint32(x)))
	ej = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if sv != ej {
		el = ej
		goto hz
	}
	ek = 1
	Fn8631(m, x, ej, ek, ek, ek)
	a = m.M
	sw = *(*int32)(unsafe.Add(a, uint32(x)+8))
	el = sw
hz:
	b0 = el + 1
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b0
	iK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	sx = 10
	*(*uint8)(unsafe.Add(a, uint32(iK+el))) = uint8(sx)
	if ei == 0 {
		aR = b0
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if aQ == 0 {
		aR = b0
		goto Z
	}
	sy = *(*int32)(unsafe.Add(a, uint32(ba)))
	sz = *(*int32)(unsafe.Add(a, uint32(x)))
	em = sz
	iL = ei
	b1 = b0
	iM = iK
hA:
	if uint32(aQ) <= uint32(em-b1) {
		iO = em
		en = b1
		eo = iM
		goto hB
	}
	iN = 1
	Fn8631(m, x, b1, aQ, iN, iN)
	a = m.M
	sA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	sB = *(*int32)(unsafe.Add(a, uint32(x)))
	sC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	iO = sB
	en = sC
	eo = sA
hB:
	if aQ == 0 {
		goto hC
	}
	base.MemoryCopy(m, eo+en, sy, aQ)
hC:
	ep = en + aQ
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ep
	iP = iL + -1
	if iP != 0 {
		em = iO
		iL = iP
		b1 = ep
		iM = eo
		goto hA
	}
	aR = ep
	goto Z
hD:
	Fn8672(m, 19779544, 40, 19580748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hv:
	sR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	sS = *(*int32)(unsafe.Add(a, uint32(u)+20))
	Fn9150(m, u+8, es, iW, sS)
	a = m.M
	sT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if sT != -1 {
		goto hE
	}
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if sU == 1 {
		goto hD
	}
	ak = *(*int32)(unsafe.Add(a, uint32(es)+4))
	sV = *(*int32)(unsafe.Add(a, uint32(ak)))
	et = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if 1 < uint32(sV-et) {
		eu = et
		goto hF
	}
	iX = 1
	Fn8631(m, ak, et, 2, iX, iX)
	a = m.M
	sW = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	eu = sW
hF:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = eu + 2
	sX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	sY = 8250
	*(*uint16)(unsafe.Add(a, uint32(sX+eu))) = uint16(sY)
	Fn8998(m, u+8, iV, b+112, ak, l4)
	a = m.M
	sZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if sZ == -1 {
		goto hG
	}
hE:
	s0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = s0
	x7 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b2))) = x7
hH:
	if 4294967293 < uint32(sR+-1) {
		goto bG
	}
	Fn12725(m, iW)
	a = m.M
	goto bG
hG:
	*(*int32)(unsafe.Add(a, uint32(b2))) = -1
	s1 = 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+24)) = uint8(s1)
	goto hH
dp:
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(b7))) = 19765396
	jh = 0
	*(*uint8)(unsafe.Add(a, uint32(aS)+28)) = uint8(jh)
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = b7
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(jh)
	goto aI
dk:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mt
	ca = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	cb = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if cb == 0 {
		goto H
	}
	jr = *(*int32)(unsafe.Add(a, uint32(cb)))
	if jr < 1073741824 {
		goto cU
	}
	goto H
df:
	cc = Fn12722(m, aU)
	a = m.M
	if cc == 0 {
		goto hI
	}
	if aU == 0 {
		goto hJ
	}
	base.MemoryCopy(m, cc, ew, aU)
hJ:
	Fn9121(m, ju, l3, cc, aU)
	a = m.M
	Fn12725(m, cc)
	a = m.M
	goto dg
hI:
	Fn8633(m, 1, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ty = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ty == 0 {
		goto a
	}
	Fn12726(m, ew)
	a = m.M
	goto a
c9:
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = 0
	jx = Fn3114(m, bc, v+40)
	a = m.M
	if jx != 0 {
		goto hK
	}
	Fn8616(m, v+8)
	a = m.M
	tB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	tC = *(*int32)(unsafe.Add(a, uint32(v)+36))
	*(*int32)(unsafe.Add(a, uint32(v)+68)) = tC
	yf = *(*int64)(unsafe.Add(a, uint32(v)+28))
	*(*int64)(unsafe.Add(a, uint32(v)+60)) = yf
	yg = *(*int64)(unsafe.Add(a, uint32(v)+20))
	*(*int64)(unsafe.Add(a, uint32(v)+52)) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(v)+12))
	*(*int64)(unsafe.Add(a, uint32(v)+44)) = yh
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = tB
	Fn9002(m, bb, v+40)
	a = m.M
bI:
	jy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < jy {
		goto L
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = jz
	if jz != 0 {
		goto L
	}
	Fn2144(m, bc)
	a = m.M
	goto L
hK:
	tD = *(*int32)(unsafe.Add(a, uint32(v)+40))
	Fn9121(m, v, l3, jx, tD)
	a = m.M
	tE = *(*int32)(unsafe.Add(a, uint32(v)))
	if tE != -1 {
		tF = *(*int32)(unsafe.Add(a, uint32(v)+8))
		*(*int32)(unsafe.Add(a, uint32(bb)+8)) = tF
		yi = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(bb))) = yi
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = -1
	goto bI
da:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
c5:
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+197)))
	if tT != 0 {
		goto hL
	}
	tU = *(*int32)(unsafe.Add(a, uint32(l2)))
	aY = *(*int32)(unsafe.Add(a, uint32(tU)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741824 <= jL {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = jL + 1
hM:
	jM = b + 128
	Fn8725(m, jM, aY)
	a = m.M
	mw = 32
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(int32(4641))<<(uint(mw)%64) | base.I64_extend_i32_u(jM)
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = base.I64_extend_i32_u(int32(4606))<<(uint(mw)%64) | base.I64_extend_i32_u(int32(19598976))
	ci = b + 100
	jN = 16779854
	ex = b + 288
	jO = 1
	if ex&jO == 0 {
		goto hN
	}
	aw = int32(uint32(ex) >> 1)
	if aw == 0 {
		ey = jO
		goto bJ
	}
	cj = Fn12722(m, aw)
	a = m.M
	if cj == 0 {
		goto hO
	}
	if aw == 0 {
		ey = cj
		goto bJ
	}
	base.MemoryCopy(m, cj, jN, aw)
	ey = cj
bJ:
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(ci))) = aw
hP:
	tV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+132))
	switch tV + 1 {
	case 0:
		goto hQ
	case 1:
		goto o
	default:
	}
	Fn12725(m, ck)
	a = m.M
o:
	jR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jR {
		goto bK
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jS
	if jS != 0 {
		goto bK
	}
	Fn2144(m, aY)
	a = m.M
bK:
	ez = b + 100
	tW = m.G0
	cl = tW - 16
	m.G0 = cl
	*(*int64)(unsafe.Add(a, uint32(cl)+8)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(ez)
	Fn8591(m, b+288, 16780778, cl+8)
	a = m.M
	tX = *(*int32)(unsafe.Add(a, uint32(ez)))
	if tX == 0 {
		goto hR
	}
	tY = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	Fn12725(m, tY)
	a = m.M
hR:
	m.G0 = cl + 16
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = tZ
	yt = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = yt
	goto a
hS:
	Fn8570(m, cd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	cd = Fn4125(m)
	a = m.M
	if cd == 0 {
		goto hT
	}
	tK = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	tL = *(*int32)(unsafe.Add(a, _consts[2]))
	if tL == 2 {
		goto hU
	}
	Fn8564(m, aW+47)
	a = m.M
hU:
	tM = *(*int32)(unsafe.Add(a, _consts[3]))
	if tK == tM {
		goto hS
	}
	Fn8565(m, aW+8, cd)
	a = m.M
hV:
	ce = aW + 8
	yk = *(*int64)(unsafe.Add(a, uint32(ce)+24))
	*(*int64)(unsafe.Add(a, uint32(aV)+32)) = yk
	yl = *(*int64)(unsafe.Add(a, uint32(ce)+16))
	*(*int64)(unsafe.Add(a, uint32(aV)+24)) = yl
	ym = *(*int64)(unsafe.Add(a, uint32(ce)+8))
	*(*int64)(unsafe.Add(a, uint32(aV)+16)) = ym
	yn = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = yn
	jC = 1
	goto c7
hT:
	Fn8566(m, aW+8)
	a = m.M
	goto hV
c8:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cf
	cg = b + 32
	tP = m.G0
	ch = tP - 16
	m.G0 = ch
	jD = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	tQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	aX = *(*int32)(unsafe.Add(a, uint32(tQ)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jE {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = jE + 1
hW:
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = aX
	tR = Fn8694(m, jD, cg, ch+12)
	a = m.M
	jF = tR & 255
	if jF != 39 {
		jG = jF
		goto hX
	}
	tS = Fn8695(m, jD, cg)
	a = m.M
	jG = tS & 255
hX:
	jH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jH {
		goto bL
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jI
	if jI != 0 {
		goto bL
	}
	Fn2144(m, aX)
	a = m.M
bL:
	Fn9102(m, l0, jG, cg, l3, l4)
	a = m.M
	m.G0 = ch + 16
	jJ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jJ {
		goto a
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jK
	if jK != 0 {
		goto a
	}
	Fn2144(m, cf)
	a = m.M
	goto a
hL:
	t0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn8773(m, b+288, t0)
	a = m.M
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	jT = *(*int32)(unsafe.Add(a, uint32(b)+292))
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn9121(m, l0, l3, jT, t2)
	a = m.M
	if t1 < 1 {
		goto a
	}
	Fn12726(m, jT)
	a = m.M
	goto a
hO:
	Fn8633(m, 1, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hN:
	Fn8591(m, ci, jN, ex)
	a = m.M
	goto hP
hQ:
	jP = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jP {
		goto o
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jQ
	if jQ != 0 {
		goto o
	}
	Fn2144(m, ck)
	a = m.M
	goto o
hY:
	Fn8570(m, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	cm = Fn4125(m)
	a = m.M
	if cm == 0 {
		goto hZ
	}
	ub = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	uc = *(*int32)(unsafe.Add(a, _consts[2]))
	if uc == 2 {
		goto h0
	}
	Fn8564(m, a0+47)
	a = m.M
h0:
	ud = *(*int32)(unsafe.Add(a, _consts[3]))
	if ub == ud {
		goto hY
	}
	Fn8565(m, a0+8, cm)
	a = m.M
h1:
	cn = a0 + 8
	yH = *(*int64)(unsafe.Add(a, uint32(cn)+24))
	*(*int64)(unsafe.Add(a, uint32(aZ)+32)) = yH
	yI = *(*int64)(unsafe.Add(a, uint32(cn)+16))
	*(*int64)(unsafe.Add(a, uint32(aZ)+24)) = yI
	yJ = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = yK
	jW = 1
	goto cR
hZ:
	Fn8566(m, a0+8)
	a = m.M
	goto h1
cS:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+292))
	an = b + 296
	eB = 0
h2:
	ae = b + 288
	j5 = 0
	uh = m.G0
	A = uh - 96
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j5
	j6 = Fn597(m, ax, A+8)
	a = m.M
	if j6 < j5 {
		goto h3
	}
	if j6 != 0 {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 2
bM:
	m.G0 = A + 96
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if j7 == 2 {
		goto h5
	}
	un = *(*int32)(unsafe.Add(a, uint32(b)+292))
	yY = *(*int64)(unsafe.Add(a, uint32(an)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = yY
	yZ = *(*int64)(unsafe.Add(a, uint32(an)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = yZ
	y0 = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y0
	y1 = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y1
	if j7&1 == 0 {
		goto h6
	}
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y3
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y5
	Fn8999(m, b+128, b+288)
	a = m.M
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	uo = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uo
	*(*int64)(unsafe.Add(a, uint32(l0))) = y6
aa:
	kk = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kk {
		goto bN
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kl
	if kl != 0 {
		goto bN
	}
	Fn2144(m, ax)
	a = m.M
bN:
	bf = b + 32
	cy = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if cy == 0 {
		goto ab
	}
	km = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < km {
		goto ab
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kn
	if kn != 0 {
		goto ab
	}
	Fn2144(m, cy)
	a = m.M
ab:
	cz = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	if cz == 0 {
		goto ac
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ko {
		goto ac
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kp
	if kp != 0 {
		goto ac
	}
	Fn2144(m, cz)
	a = m.M
ac:
	ux = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if ux == 0 {
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(bf)+28))
	cB = *(*int32)(unsafe.Add(a, uint32(bf)+24))
	if cB == 0 {
		goto ad
	}
	kq = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < kq {
		goto ad
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = kr
	if kr != 0 {
		goto ad
	}
	Fn2144(m, cB)
	a = m.M
ad:
	if cA == 0 {
		goto p
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ks {
		goto p
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = kt
	if kt != 0 {
		goto p
	}
	Fn2144(m, cA)
	a = m.M
p:
	goto a
bO:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1
	ct = A + 56
	yQ = *(*int64)(unsafe.Add(a, uint32(ct)))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = yQ
	yR = *(*int64)(unsafe.Add(a, uint32(A)+12))
	*(*int64)(unsafe.Add(a, uint32(ae)+4)) = yR
	yS = *(*int64)(unsafe.Add(a, uint32(ct)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(A)+20))
	*(*int64)(unsafe.Add(a, uint32(ae)+12)) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(ct)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = yU
	yV = *(*int64)(unsafe.Add(a, uint32(A)+28))
	*(*int64)(unsafe.Add(a, uint32(ae)+20)) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(ct)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = yW
	yX = *(*int64)(unsafe.Add(a, uint32(A)+36))
	*(*int64)(unsafe.Add(a, uint32(ae)+28)) = yX
	um = *(*int32)(unsafe.Add(a, uint32(A)+44))
	*(*int32)(unsafe.Add(a, uint32(ae)+36)) = um
	goto bM
h7:
	Fn8566(m, A+56)
	a = m.M
	goto bO
h8:
	Fn8565(m, A+56, cs)
	a = m.M
	goto bO
h4:
	ul = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ul
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	goto bM
h3:
	cs = Fn4125(m)
	a = m.M
	if cs == 0 {
		goto h7
	}
	ui = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	uj = *(*int32)(unsafe.Add(a, _consts[2]))
	if uj == 2 {
		goto h9
	}
	Fn8564(m, A+95)
	a = m.M
h9:
	uk = *(*int32)(unsafe.Add(a, _consts[3]))
	if ui != uk {
		goto h8
	}
	Fn8570(m, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ku = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < ku {
		goto bQ
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = kv
	if kv != 0 {
		goto bQ
	}
	Fn2144(m, eD)
	a = m.M
bQ:
	eB = eB + 1
	goto h2
ia:
	Fn8743(m, b+288)
	a = m.M
	goto bP
h6:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = un
	Fn8790(m, b+288, b+32, eB)
	a = m.M
	uq = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if uq != 1 {
		goto ib
	}
	y8 = *(*int64)(unsafe.Add(a, uint32(an)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y8
	y9 = *(*int64)(unsafe.Add(a, uint32(an)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y9
	za = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = za
	zb = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = zb
	Fn8999(m, b+112, b+128)
	a = m.M
	zc = *(*int64)(unsafe.Add(a, uint32(b)+112))
	ur = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ur
	*(*int64)(unsafe.Add(a, uint32(l0))) = zc
ic:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ki = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < ki {
		goto aa
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = kj
	if kj != 0 {
		goto aa
	}
	Fn2144(m, eC)
	a = m.M
	goto aa
h5:
	j8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < j8 {
		goto bR
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = j9
	if j9 != 0 {
		goto bR
	}
	Fn2144(m, ax)
	a = m.M
bR:
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y7
	Fn9107(m, l0, b+288)
	a = m.M
	be = b + 32
	cu = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if cu == 0 {
		goto ae
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ka {
		goto ae
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kb
	if kb != 0 {
		goto ae
	}
	Fn2144(m, cu)
	a = m.M
ae:
	cv = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if cv == 0 {
		goto af
	}
	kc = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kc {
		goto af
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kd
	if kd != 0 {
		goto af
	}
	Fn2144(m, cv)
	a = m.M
af:
	up = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if up == 0 {
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(be)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(be)+24))
	if cx == 0 {
		goto ag
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ke {
		goto ag
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kf
	if kf != 0 {
		goto ag
	}
	Fn2144(m, cx)
	a = m.M
ag:
	if cw == 0 {
		goto q
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < kg {
		goto q
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kh
	if kh != 0 {
		goto q
	}
	Fn2144(m, cw)
	a = m.M
q:
	goto a
ib:
	us = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if us != 1 {
		goto bP
	}
	ut = *(*int32)(unsafe.Add(a, uint32(b)+296))
	zd = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	uu = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = uu
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = ut
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = zd
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 244
	Fn9209(m, b+128, b+232, b+112)
	a = m.M
	uv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if uv == -1 {
		goto ia
	}
	uw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uw
	ze = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ze
	Fn8743(m, b+288)
	a = m.M
	goto ic
id:
	Fn8570(m, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	cC = Fn4125(m)
	a = m.M
	if cC == 0 {
		goto ie
	}
	uz = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	uA = *(*int32)(unsafe.Add(a, _consts[2]))
	if uA == 2 {
		goto ig
	}
	Fn8564(m, a2+47)
	a = m.M
ig:
	uB = *(*int32)(unsafe.Add(a, _consts[3]))
	if uz == uB {
		goto id
	}
	Fn8565(m, a2+8, cC)
	a = m.M
ih:
	cD = a2 + 8
	zj = *(*int64)(unsafe.Add(a, uint32(cD)+24))
	*(*int64)(unsafe.Add(a, uint32(a1)+32)) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(cD)+16))
	*(*int64)(unsafe.Add(a, uint32(a1)+24)) = zk
	zl = *(*int64)(unsafe.Add(a, uint32(cD)+8))
	*(*int64)(unsafe.Add(a, uint32(a1)+16)) = zl
	zm = *(*int64)(unsafe.Add(a, uint32(cD)))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = zm
	kA = 1
	goto cN
ie:
	Fn8566(m, a2+8)
	a = m.M
	goto ih
cO:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ao = b + 296
	eE = 0
ii:
	af = b + 288
	kJ = 0
	uF = m.G0
	B = uF - 96
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = kJ
	kK = Fn597(m, ay, B+8)
	a = m.M
	if kK < kJ {
		goto ij
	}
	if kK != 0 {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 2
bS:
	m.G0 = B + 96
	kL = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if kL == 2 {
		goto il
	}
	uL = *(*int32)(unsafe.Add(a, uint32(b)+292))
	zA = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = zA
	zB = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = zB
	zC = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = zC
	zD = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = zD
	if kL&1 == 0 {
		goto im
	}
	zE = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = zF
	zG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = zG
	zH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = zH
	Fn8999(m, b+128, b+288)
	a = m.M
	zI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	uM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uM
	*(*int64)(unsafe.Add(a, uint32(l0))) = zI
ah:
	kY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kY {
		goto bT
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kZ
	if kZ != 0 {
		goto bT
	}
	Fn2144(m, ay)
	a = m.M
bT:
	bi = b + 32
	cO = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if cO == 0 {
		goto ai
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < k0 {
		goto ai
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = k1
	if k1 != 0 {
		goto ai
	}
	Fn2144(m, cO)
	a = m.M
ai:
	cP = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	if cP == 0 {
		goto aj
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < k2 {
		goto aj
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = k3
	if k3 != 0 {
		goto aj
	}
	Fn2144(m, cP)
	a = m.M
aj:
	uV = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	if uV == 0 {
		goto r
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(bi)+24))
	if cR == 0 {
		goto ak
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < k4 {
		goto ak
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = k5
	if k5 != 0 {
		goto ak
	}
	Fn2144(m, cR)
	a = m.M
ak:
	if cQ == 0 {
		goto r
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < k6 {
		goto r
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = k7
	if k7 != 0 {
		goto r
	}
	Fn2144(m, cQ)
	a = m.M
r:
	goto a
bU:
	*(*int32)(unsafe.Add(a, uint32(af))) = 1
	cJ = B + 56
	zs = *(*int64)(unsafe.Add(a, uint32(cJ)))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = zs
	zt = *(*int64)(unsafe.Add(a, uint32(B)+12))
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = zt
	zu = *(*int64)(unsafe.Add(a, uint32(cJ)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = zu
	zv = *(*int64)(unsafe.Add(a, uint32(B)+20))
	*(*int64)(unsafe.Add(a, uint32(af)+12)) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(cJ)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = zw
	zx = *(*int64)(unsafe.Add(a, uint32(B)+28))
	*(*int64)(unsafe.Add(a, uint32(af)+20)) = zx
	zy = *(*int64)(unsafe.Add(a, uint32(cJ)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = zy
	zz = *(*int64)(unsafe.Add(a, uint32(B)+36))
	*(*int64)(unsafe.Add(a, uint32(af)+28)) = zz
	uK = *(*int32)(unsafe.Add(a, uint32(B)+44))
	*(*int32)(unsafe.Add(a, uint32(af)+36)) = uK
	goto bS
in:
	Fn8566(m, B+56)
	a = m.M
	goto bU
io:
	Fn8565(m, B+56, cI)
	a = m.M
	goto bU
ik:
	uJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = uJ
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	goto bS
ij:
	cI = Fn4125(m)
	a = m.M
	if cI == 0 {
		goto in
	}
	uG = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	uH = *(*int32)(unsafe.Add(a, _consts[2]))
	if uH == 2 {
		goto ip
	}
	Fn8564(m, B+95)
	a = m.M
ip:
	uI = *(*int32)(unsafe.Add(a, _consts[3]))
	if uG != uI {
		goto io
	}
	Fn8570(m, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	k8 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < k8 {
		goto bW
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = k9
	if k9 != 0 {
		goto bW
	}
	Fn2144(m, eG)
	a = m.M
bW:
	eE = eE + 1
	goto ii
iq:
	Fn8743(m, b+288)
	a = m.M
	goto bV
im:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = uL
	Fn8790(m, b+288, b+32, eE)
	a = m.M
	uO = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if uO != 1 {
		goto ir
	}
	zK = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = zK
	zL = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = zL
	zM = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = zM
	zN = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = zN
	Fn8999(m, b+112, b+128)
	a = m.M
	zO = *(*int64)(unsafe.Add(a, uint32(b)+112))
	uP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uP
	*(*int64)(unsafe.Add(a, uint32(l0))) = zO
is:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	kW = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < kW {
		goto ah
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = kX
	if kX != 0 {
		goto ah
	}
	Fn2144(m, eF)
	a = m.M
	goto ah
il:
	kM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kM {
		goto bX
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kN
	if kN != 0 {
		goto bX
	}
	Fn2144(m, ay)
	a = m.M
bX:
	zJ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = zJ
	Fn9107(m, l0, b+288)
	a = m.M
	bh = b + 32
	cK = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if cK == 0 {
		goto al
	}
	kO = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < kO {
		goto al
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = kP
	if kP != 0 {
		goto al
	}
	Fn2144(m, cK)
	a = m.M
al:
	cL = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	if cL == 0 {
		goto am
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kQ {
		goto am
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kR
	if kR != 0 {
		goto am
	}
	Fn2144(m, cL)
	a = m.M
am:
	uN = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	if uN == 0 {
		goto s
	}
	cM = *(*int32)(unsafe.Add(a, uint32(bh)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(bh)+24))
	if cN == 0 {
		goto an
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kS {
		goto an
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = kT
	if kT != 0 {
		goto an
	}
	Fn2144(m, cN)
	a = m.M
an:
	if cM == 0 {
		goto s
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kU {
		goto s
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kV
	if kV != 0 {
		goto s
	}
	Fn2144(m, cM)
	a = m.M
s:
	goto a
ir:
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if uQ != 1 {
		goto bV
	}
	uR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	zP = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	uS = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = uS
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = uR
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = zP
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 244
	Fn9209(m, b+128, b+232, b+112)
	a = m.M
	uT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if uT == -1 {
		goto iq
	}
	uU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uU
	zQ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = zQ
	Fn8743(m, b+288)
	a = m.M
	goto is
aB:
	if 1073741823 < eN {
		goto bY
	}
	lu = eN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = lu
	if lu != 0 {
		goto bY
	}
	Fn2144(m, I)
	a = m.M
bY:
	zY = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = zY
	Fn9107(m, l0, b+288)
	a = m.M
	bk = b + 64
	cX = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if cX == 0 {
		goto ao
	}
	lv = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lv {
		goto ao
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = lw
	if lw != 0 {
		goto ao
	}
	Fn2144(m, cX)
	a = m.M
ao:
	cY = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if cY == 0 {
		goto ap
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < lx {
		goto ap
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = ly
	if ly != 0 {
		goto ap
	}
	Fn2144(m, cY)
	a = m.M
ap:
	u5 = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if u5 == 0 {
		goto t
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bk)+28))
	c0 = *(*int32)(unsafe.Add(a, uint32(bk)+24))
	if c0 == 0 {
		goto aq
	}
	lz = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < lz {
		goto aq
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = lA
	if lA != 0 {
		goto aq
	}
	Fn2144(m, c0)
	a = m.M
aq:
	if cZ == 0 {
		goto t
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < lB {
		goto t
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lC
	if lC != 0 {
		goto t
	}
	Fn2144(m, cZ)
	a = m.M
t:
	goto a
it:
	u4 = *(*int32)(unsafe.Add(a, uint32(I)))
	eN = u4
	goto aB
bZ:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	lr = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < lr {
		goto b0
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = ls
	if ls != 0 {
		goto b0
	}
	Fn2144(m, eM)
	a = m.M
b0:
	lt = eI + 1
	if ld != lt {
		eI = lt
		eJ = eJ + 4
		goto cI
	}
	goto it
iu:
	Fn8743(m, b+288)
	a = m.M
	goto bZ
cK:
	uY = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if uY != 1 {
		goto bZ
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	zW = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = u0
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = uZ
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = zW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 232
	Fn9209(m, b+128, b+112, b+32)
	a = m.M
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if u1 == -1 {
		goto iu
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u2
	zX = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = zX
	Fn8743(m, b+288)
	a = m.M
	goto cL
ax:
	if 1073741823 < eV {
		goto b1
	}
	lZ = eV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lZ
	if lZ != 0 {
		goto b1
	}
	Fn2144(m, D)
	a = m.M
b1:
	z6 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = z6
	Fn9107(m, l0, b+288)
	a = m.M
	bm = b + 64
	c6 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	if c6 == 0 {
		goto ar
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < l5 {
		goto ar
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = l6
	if l6 != 0 {
		goto ar
	}
	Fn2144(m, c6)
	a = m.M
ar:
	c7 = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	if c7 == 0 {
		goto as
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < l7 {
		goto as
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = l8
	if l8 != 0 {
		goto as
	}
	Fn2144(m, c7)
	a = m.M
as:
	vg = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	if vg == 0 {
		goto u
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	c9 = *(*int32)(unsafe.Add(a, uint32(bm)+24))
	if c9 == 0 {
		goto at
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < l9 {
		goto at
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ma
	if ma != 0 {
		goto at
	}
	Fn2144(m, c9)
	a = m.M
at:
	if c8 == 0 {
		goto u
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < mb {
		goto u
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = mc
	if mc != 0 {
		goto u
	}
	Fn2144(m, c8)
	a = m.M
u:
	goto a
iv:
	vf = *(*int32)(unsafe.Add(a, uint32(D)))
	eV = vf
	goto ax
b2:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+232))
	lU = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < lU {
		goto b3
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = lV
	if lV != 0 {
		goto b3
	}
	Fn2144(m, eU)
	a = m.M
b3:
	lW = eR + 1
	lX = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(eP) < uint32(lX) {
		goto iw
	}
	lY = lX
ix:
	if uint32(lW) < uint32(lY) {
		eQ = eQ + 4
		eR = lW
		goto cD
	}
	goto iv
iy:
	Fn8743(m, b+288)
	a = m.M
	goto b2
cF:
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if u9 != 1 {
		goto b2
	}
	va = *(*int32)(unsafe.Add(a, uint32(b)+296))
	z4 = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	vb = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = vb
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = va
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 232
	Fn9209(m, b+128, b+112, b+32)
	a = m.M
	vc = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if vc == -1 {
		goto iy
	}
	vd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vd
	z5 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z5
	Fn8743(m, b+288)
	a = m.M
	goto cG
iw:
	lY = eP
	goto ix
cx:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
}
func Fn9596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var mE, b, mF, da, eY, eZ, mG, ap, db, e0, e1, mH, e2, e3, dc, dd int32
	var mI, mJ, mK, mL, mM, de, mN, e4, e5, e6, e7, mO, df, bo, mP, mQ int32
	var mR, e8, mS, mT, e9, mU, dg, mV, mW, fa, fb, mX, d, mY, mZ, m0 int32
	var m1, fc, fd, m2, bp, m3, m4, fe, ff, m5, e, m6, m7, m8, m9, fg int32
	var fh, na, fi, dh, fj, di, dj, fk, fl, fm, dk, fn, nb, fo, dl, dm int32
	var fp, fq, nc, f, nd, ne, nf, ng, fr, fs, nh, D, ni, nj, ft, fu int32
	var nk, g, nl, nm, nn, no, fv, fw, np, I, nq, nr, fx, fy, ns, h int32
	var nt, nu, nv, nw, fz, fA, nx, W, dn, fB, do, dp, fC, fD, fE, dq int32
	var fF, ny, fG, dr, ds, fH, fI, nz, i, nA, nB, nC, nD, fJ, fK, nE int32
	var X, dt, fL, du, dv, fM, fN, fO, dw, fP, nF, fQ, dx, dy, fR, fS int32
	var nG, j, nH, nI, nJ, nK, fT, fU, nL, fV, dz, nM, nN, fW, bq, nO int32
	var nP, nQ, nR, az, fX, fY, nS, nT, nU, nV, br, fZ, nW, f0, E, nX int32
	var ag, nY, nZ, f1, f2, n0, k, n1, n2, n3, n4, f3, f4, n5, O, dA int32
	var f5, dB, dC, f6, f7, f8, dD, f9, n6, ga, dE, dF, gb, aA, gc, bs int32
	var gd, ge, dG, n7, n8, Y, n9, gf, oa, ob, J, gg, gh, oc, gi, od int32
	var gj, oe, gk, of, gl, og, oh, gm, aB, gn, oi, l, oj, ok, ol, om int32
	var gp, gq, on, gr, oo, op, F, oq, or, aC, gs, os, n, ot, ou, ov int32
	var ow, gt, gu, ox, gv, oy, oz, G, oA, oB, aD, gw, oC, o, oD, oE int32
	var oF, oG, gx, gy, oH, gz, oI, oJ, H, oK, oL, aE, gA, oM, p, oN int32
	var oO, oP, oQ, gB, gC, oR, oS, a3, dH, oT, aF, oU, gD, oV, oW, oX int32
	var oY, gE, gF, aG, oZ, aH, o0, P, gG, gH, bt, o1, gI, gJ, gK, gL int32
	var bu, o2, gM, o3, o4, o5, o6, o7, gN, o8, o9, aq, gO, gP, pa, pb int32
	var pc, pd, gQ, pe, pf, C, pg, dI, bv, ph, pi, pj, aI, bw, gR, pk int32
	var pl, gS, aJ, gT, bx, gU, gV, gW, aK, pm, w, pn, po, pp, gX, gY int32
	var pq, pr, gZ, g0, g1, g2, ps, pt, pu, g3, pv, pw, ar, g4, g5, px int32
	var py, pz, pA, g6, pB, pC, a4, pD, dJ, by, pE, pF, pG, dK, pH, g7 int32
	var pI, Z, pJ, g8, pK, pL, K, g9, ha, pM, hb, pN, hc, pO, hd, pP int32
	var he, pQ, pR, hf, aL, hg, pS, q, pT, pU, pV, pW, hh, hi, pX, pY int32
	var pZ, p0, hj, p1, p2, as, hk, hl, p3, p4, p5, p6, hm, p7, p8, a5 int32
	var p9, dL, bz, qa, qb, qc, aM, bA, hn, a6, qd, s, a7, ho, hp, qe int32
	var qf, qg, qh, qi, hq, hr, hs, ht, qj, qk, bB, dM, hu, dN, dO, hv int32
	var hw, hx, dP, hy, ql, hz, dQ, dR, hA, hB, qm, r, qn, qo, qp, qq int32
	var hC, hD, qr, qs, at, qt, qu, qv, qw, t, qx, qy, qz, hE, qA, dS int32
	var hF, aN, qB, bC, hG, qC, bD, qD, dT, hH, qE, qF, qG, qH, qI, dU int32
	var hI, qJ, dV, qK, hJ, qL, qM, qN, qO, dW, hK, qP, dX, qQ, hL, au int32
	var dY, qR, bE, qS, a8, bF, qT, qU, qV, a9, qW, hM, qX, dZ, hN, qY int32
	var d0, qZ, hO, hP, q0, d1, bG, q1, q2, q3, q4, q5, q6, q7, q8, q9 int32
	var ra, rb, rc, d2, rd, hQ, re, rf, rg, rh, ri, hR, hS, bH, bI, hT int32
	var hU, hV, bJ, bK, hW, rj, hX, hY, rk, L, ah, bL, rl, rm, rn, bM int32
	var hZ, h0, aa, h1, ro, y, h2, bN, rp, rq, rr, rs, bO, rt, ru, rv int32
	var Q, h3, h4, rw, rx, ry, d3, h5, h6, h7, h8, d4, h9, ia, rz, ib int32
	var rA, N, ic, ai, bP, rB, rC, rD, bQ, id, ie, ab, ig, rE, z, ih int32
	var bR, rF, rG, rH, rI, bS, rJ, rK, rL, R, ii, ij, rM, rN, rO, d5 int32
	var ik, il, im, in, d6, io, ip, aO, bT, iq, rP, ir, bU, bV, is, it int32
	var iu, d7, rQ, rR, rS, iv, d8, rT, rU, aj, rV, aP, d9, bW, rW, rX int32
	var rY, bX, iw, rZ, ix, r0, iy, r1, r2, r3, iz, ea, r4, r5, r6, eb int32
	var bY, r7, av, ec, iA, iB, r8, iC, iD, ed, ee, r9, sa, sb, sc, sd int32
	var ef, se, sf, sg, sh, si, sj, bZ, sk, sl, sm, sn, iE, so, eg, sp int32
	var sq, ac, iF, ad, iG, sr, eh, iH, iI, iJ, x, ba, ss, ei, st, su int32
	var sv, ej, ek, sw, el, b0, iK, sx, aQ, sy, sz, em, iL, b1, iM, iN int32
	var sA, sB, sC, iO, en, eo, ep, iP, aR, sD, eq, sE, er, sF, sG, sH int32
	var sI, sJ, iQ, iR, sK, sL, sM, iS, sN, iT, b2, es, sO, iU, iV, sP int32
	var u, sQ, sR, iW, sS, sT, sU, ak, sV, et, iX, sW, eu, sX, sY, sZ int32
	var s0, s1, s2, s3, b3, b4, iY, iZ, i0, i1, i2, i3, i4, i5, ev, i6 int32
	var i7, s4, s5, b5, b6, i8, i9, ja, jb, jc, jd, je, jf, s6, jg, s7 int32
	var s8, al, s9, ta, tb, tc, td, te, tf, tg, th, ti, tj, aS, b7, jh int32
	var tk, b8, tl, b9, ji, tm, aT, jj, tn, jk, to, jl, jm, jn, jo, jp int32
	var jq, ca, cb, jr, tp, tq, js, tr, jt, ts, c, tt, tu, tv, tw, ju int32
	var ew, aU, cc, jv, tx, ty, bb, tz, tA, v, bc, jw, jx, tB, tC, tD int32
	var tE, tF, jy, jz, tG, tH, jA, aV, tI, tJ, aW, jB, cd, tK, tL, tM int32
	var ce, jC, tN, tO, cf, cg, tP, ch, jD, tQ, aX, jE, tR, jF, tS, jG int32
	var jH, jI, jJ, jK, tT, tU, aY, jL, jM, ci, jN, ex, jO, aw, cj, ey int32
	var tV, ck, jP, jQ, jR, jS, ez, tW, cl, tX, tY, tZ, t0, t1, jT, t2 int32
	var t3, S, t4, T, t5, U, t6, am, t7, t8, V, t9, jU, eA, aZ, ua int32
	var a0, jV, cm, ub, uc, ud, cn, jW, ue, uf, bd, co, jX, jY, cp, jZ int32
	var j0, ug, cq, cr, j1, j2, j3, j4, ax, an, eB, ae, j5, uh, A, j6 int32
	var cs, ui, uj, uk, ul, ct, um, j7, un, uo, j8, j9, be, cu, ka, kb int32
	var cv, kc, kd, up, cw, cx, ke, kf, kg, kh, uq, ur, us, ut, uu, uv int32
	var uw, eC, ki, kj, kk, kl, bf, cy, km, kn, cz, ko, kp, ux, cA, cB int32
	var kq, kr, ks, kt, eD, ku, kv, kw, kx, ky, a1, uy, a2, kz, cC, uz int32
	var uA, uB, cD, kA, uC, uD, bg, cE, kB, kC, cF, kD, kE, uE, cG, cH int32
	var kF, kG, kH, kI, ay, ao, eE, af, kJ, uF, B, kK, cI, uG, uH, uI int32
	var uJ, cJ, uK, kL, uL, uM, kM, kN, bh, cK, kO, kP, cL, kQ, kR, uN int32
	var cM, cN, kS, kT, kU, kV, uO, uP, uQ, uR, uS, uT, uU, eF, kW, kX int32
	var kY, kZ, bi, cO, k0, k1, cP, k2, k3, uV, cQ, cR, k4, k5, k6, k7 int32
	var eG, k8, k9, la, eH, lb, lc, ld, cS, eI, eJ, eK, le, uW, uX, uY int32
	var uZ, u0, u1, u2, eL, lf, lg, lh, li, bj, cT, lj, lk, cU, ll, lm int32
	var u3, cV, cW, ln, lo, lp, lq, eM, lr, ls, lt, u4, eN, lu, bk, cX int32
	var lv, lw, cY, lx, ly, u5, cZ, c0, lz, lA, lB, lC, lD, eO, lE, lF int32
	var eP, c1, lG, eQ, eR, u6, eS, lH, u7, u8, u9, va, vb, vc, vd, eT int32
	var lI, lJ, lK, lL, bl, c2, lM, lN, c3, lO, lP, ve, c4, c5, lQ, lR int32
	var lS, lT, eU, lU, lV, lW, lX, lY, vf, eV, lZ, bm, c6, l5, l6, c7 int32
	var l7, l8, vg, c8, c9, l9, ma, mb, mc, vh, vi, vj, md, me, vk, vl int32
	var vm, vn, vo, vp, vq, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB int64
	var vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM, vN, vO, vP, mf, vQ int64
	var vR, vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6 int64
	var v7, v8, v9, wa, wb, wc, wd, we, wf, wg, wh, wi, wj, wk, wl, wm int64
	var wn, wo, mg, wp, wq, wr, ws, wt, wu, wv, ww, wx, wy, wz, mh, wA int64
	var wB, wC, wD, wE, wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO, mi, wP int64
	var wQ, wR, wS, wT, wU, wV, wW, wX, wY, wZ, w0, w1, w2, w3, w4, w5 int64
	var w6, mj, w7, w8, w9, xa, xb, mk, ml, mm, xc, xd, xe, xf, xg, xh int64
	var xi, xj, xk, xl, xm, xn, xo, xp, xq, xr, mn, xs, xt, mo, xu, xv int64
	var xw, xx, xy, xz, xA, xB, xC, xD, xE, xF, xG, xH, xI, xJ, mp, xK int64
	var xL, xM, mq, mr, xN, xO, xP, xQ, xR, xS, xT, xU, xV, ms, xW, xX int64
	var xY, xZ, x0, x1, eW, x2, x3, x4, x5, x6, x7, x8, x9, ya, yb, mt int64
	var mu, mv, yc, yd, ye, yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, yp int64
	var yq, yr, ys, mw, yt, mx, yu, yv, yw, yx, my, yy, yz, yA, yB, mz int64
	var mA, yC, yD, yE, yF, yG, yH, yI, yJ, yK, yL, yM, yN, yO, yP, yQ int64
	var yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0, y1, y2, y3, y4, y5, y6 int64
	var y7, y8, y9, za, zb, zc, zd, ze, zf, zg, zh, zi, mB, zj, zk, zl int64
	var zm, zn, zo, zp, zq, zr, zs, zt, zu, zv, zw, zx, zy, zz, zA, zB int64
	var zC, zD, zE, zF, zG, zH, zI, zJ, zK, zL, zM, zN, zO, zP, zQ, zR int64
	var zS, zT, zU, zV, zW, zX, zY, zZ, z0, z1, z2, z3, z4, z5, z6, z7 int64
	var z8, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai, Aj, Ak, Al, Am, An int64
	var Ao, Ap int64
	var mC, Aq, bn, mD, Ar, eX, As float64
	_, _, _, _, _ = o5, ps, pY, qL, sl
	mE = m.G0
	b = mE - 336
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1, 2:
		goto b4
	case 3:
		goto b5
	case 4, 5:
		goto b6
	case 6, 7:
		goto b7
	case 8, 9:
		goto b8
	case 10:
		goto b9
	case 11:
		goto ca
	case 12:
		goto cb
	case 13:
		goto cc
	case 14:
		goto cd
	case 15:
		goto ce
	case 16:
		goto cf
	case 17, 20:
		goto cg
	case 18:
		goto ch
	case 19:
		goto ci
	case 21:
		goto cj
	case 22:
		goto ck
	case 23:
		goto cl
	case 24:
		goto cm
	case 25, 26, 31, 35, 36, 37, 38:
		goto cn
	case 27:
		goto co
	case 28:
		goto cp
	case 29:
		goto cq
	case 30:
		goto cr
	case 32:
		goto cs
	case 33:
		goto ct
	case 34:
		goto cu
	case 39:
		goto cv
	}
	mF = *(*int32)(unsafe.Add(a, uint32(l3)))
	da = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(mF-da) {
		de = da
		goto au
	}
	eY = 4
	eZ = 1
	mG = m.G0
	ap = mG - 16
	m.G0 = ap
	db = eY + da
	if uint32(eY) <= uint32(db) {
		goto cw
	}
	e0 = 0
	Fn8633(m, e0, e0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 336
	return
b:
	vk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if vk == -1 {
		goto cx
	}
	vl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vl
	Ap = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ap
	goto a
av:
	Fn2144(m, C)
	a = m.M
	goto b
cy:
	Al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Al
	Am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Am
	An = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = An
	Ao = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Ao
	Fn9002(m, b+64, b+128)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < md {
		goto b
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = me
	if me != 0 {
		goto b
	}
	goto av
cz:
	Ag = *(*int64)(unsafe.Add(a, uint32(at)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Ag
	Ah = *(*int64)(unsafe.Add(a, uint32(at)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Ah
	Ai = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Ai
	Aj = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Aj
	Fn8999(m, b+64, b+128)
	a = m.M
	vj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vj
	Ak = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ak
	goto a
cA:
	Ab = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Ab
	Ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Ac
	Ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Ad
	Ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Ae
	Fn8999(m, b+64, b+128)
	a = m.M
	vi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vi
	Af = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Af
	goto a
cB:
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z8
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z9
	Aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Aa
	Fn8999(m, b+64, b+128)
	a = m.M
	vh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	As = *(*float64)(unsafe.Add(a, uint32(b)+68))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = As
	*(*int32)(unsafe.Add(a, uint32(l0))) = vh
	goto a
v:
	if bH == 0 {
		goto aw
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < lD {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = lD + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 335
	eO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eO {
		lF = eO
		goto cC
	}
	lE = eO + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = lE
	lF = lE
cC:
	eP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if eP == 0 {
		eV = lF
		goto ax
	}
	c1 = b + 296
	lG = 0
	eQ = lG
	eR = lG
cD:
	u6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(u6+eQ)))
	lH = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < lH {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = lH + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eS
	Fn8790(m, b+288, b+64, eR)
	a = m.M
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if u7 != 1 {
		goto cF
	}
	zZ = *(*int64)(unsafe.Add(a, uint32(c1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = zZ
	z0 = *(*int64)(unsafe.Add(a, uint32(c1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z0
	z1 = *(*int64)(unsafe.Add(a, uint32(c1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z1
	z2 = *(*int64)(unsafe.Add(a, uint32(c1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z2
	Fn8999(m, b+32, b+128)
	a = m.M
	z3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u8
	*(*int64)(unsafe.Add(a, uint32(l0))) = z3
cG:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+232))
	lI = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < lI {
		goto ay
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = lJ
	if lJ != 0 {
		goto ay
	}
	Fn2144(m, eT)
	a = m.M
ay:
	lK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lK {
		goto az
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lL
	if lL != 0 {
		goto az
	}
	Fn2144(m, D)
	a = m.M
az:
	bl = b + 64
	c2 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if c2 == 0 {
		goto w
	}
	lM = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < lM {
		goto w
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = lN
	if lN != 0 {
		goto w
	}
	Fn2144(m, c2)
	a = m.M
w:
	c3 = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	if c3 == 0 {
		goto x
	}
	lO = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < lO {
		goto x
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = lP
	if lP != 0 {
		goto x
	}
	Fn2144(m, c3)
	a = m.M
x:
	ve = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if ve == 0 {
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	c5 = *(*int32)(unsafe.Add(a, uint32(bl)+24))
	if c5 == 0 {
		goto y
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < lQ {
		goto y
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = lR
	if lR != 0 {
		goto y
	}
	Fn2144(m, c5)
	a = m.M
y:
	if c4 == 0 {
		goto d
	}
	lS = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < lS {
		goto d
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = lT
	if lT != 0 {
		goto d
	}
	Fn2144(m, c4)
	a = m.M
d:
	goto a
z:
	if bJ == 0 {
		goto aA
	}
	la = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < la {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = la + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 335
	eH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eH {
		lc = eH
		goto cH
	}
	lb = eH + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = lb
	lc = lb
cH:
	ld = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if ld == 0 {
		eN = lc
		goto aB
	}
	cS = b + 296
	eI = 0
	eJ = I + 16
cI:
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	le = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < le {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = le + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eK
	Fn8790(m, b+288, b+64, eI)
	a = m.M
	uW = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if uW != 1 {
		goto cK
	}
	zR = *(*int64)(unsafe.Add(a, uint32(cS)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = zR
	zS = *(*int64)(unsafe.Add(a, uint32(cS)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = zS
	zT = *(*int64)(unsafe.Add(a, uint32(cS)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = zT
	zU = *(*int64)(unsafe.Add(a, uint32(cS)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = zU
	Fn8999(m, b+32, b+128)
	a = m.M
	zV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	uX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uX
	*(*int64)(unsafe.Add(a, uint32(l0))) = zV
cL:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+232))
	lf = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < lf {
		goto aC
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = lg
	if lg != 0 {
		goto aC
	}
	Fn2144(m, eL)
	a = m.M
aC:
	lh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lh {
		goto aD
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = li
	if li != 0 {
		goto aD
	}
	Fn2144(m, I)
	a = m.M
aD:
	bj = b + 64
	cT = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if cT == 0 {
		goto A
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lj {
		goto A
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = lk
	if lk != 0 {
		goto A
	}
	Fn2144(m, cT)
	a = m.M
A:
	cU = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if cU == 0 {
		goto B
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ll {
		goto B
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = lm
	if lm != 0 {
		goto B
	}
	Fn2144(m, cU)
	a = m.M
B:
	u3 = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	if u3 == 0 {
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bj)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(bj)+24))
	if cW == 0 {
		goto C
	}
	ln = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ln {
		goto C
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = lo
	if lo != 0 {
		goto C
	}
	Fn2144(m, cW)
	a = m.M
C:
	if cV == 0 {
		goto e
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < lp {
		goto e
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = lq
	if lq != 0 {
		goto e
	}
	Fn2144(m, cV)
	a = m.M
e:
	goto a
D:
	if bU == 0 {
		goto aE
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kx {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = kx + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ky
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 335
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	a1 = b + 288
	uy = m.G0
	a2 = uy - 48
	m.G0 = a2
	kz = Fn571(m, fV)
	a = m.M
	if kz == ky {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = kz
	kA = 0
cN:
	*(*int32)(unsafe.Add(a, uint32(a1))) = kA
	m.G0 = a2 + 48
	uC = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if uC != 1 {
		goto cO
	}
	zn = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = zn
	zo = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = zp
	zq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = zq
	Fn8999(m, b+64, b+128)
	a = m.M
	zr = *(*int64)(unsafe.Add(a, uint32(b)+64))
	uD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uD
	*(*int64)(unsafe.Add(a, uint32(l0))) = zr
	bg = b + 32
	cE = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if cE == 0 {
		goto E
	}
	kB = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kB {
		goto E
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kC
	if kC != 0 {
		goto E
	}
	Fn2144(m, cE)
	a = m.M
E:
	cF = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if cF == 0 {
		goto F
	}
	kD = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kD {
		goto F
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kE
	if kE != 0 {
		goto F
	}
	Fn2144(m, cF)
	a = m.M
F:
	uE = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	if uE == 0 {
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bg)+28))
	cH = *(*int32)(unsafe.Add(a, uint32(bg)+24))
	if cH == 0 {
		goto G
	}
	kF = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < kF {
		goto G
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = kG
	if kG != 0 {
		goto G
	}
	Fn2144(m, cH)
	a = m.M
G:
	if cG == 0 {
		goto f
	}
	kH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kH {
		goto f
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = kI
	if kI != 0 {
		goto f
	}
	Fn2144(m, cG)
	a = m.M
f:
	goto a
cP:
	zf = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = zf
	zg = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = zg
	zh = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = zh
	zi = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = zi
	Fn8999(m, b+64, b+128)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kw
	mB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mB
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kw
	*(*int64)(unsafe.Add(a, uint32(l0))) = mB
	goto a
H:
	if ca == 0 {
		goto aF
	}
	jU = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jU {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = jU + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 335
	aZ = b + 288
	ua = m.G0
	a0 = ua - 48
	m.G0 = a0
	jV = Fn571(m, dK)
	a = m.M
	if jV == eA {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = jV
	jW = 0
cR:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jW
	m.G0 = a0 + 48
	ue = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ue != 1 {
		goto cS
	}
	yL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = yL
	yM = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = yM
	yN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = yO
	Fn8999(m, b+64, b+128)
	a = m.M
	yP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	uf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uf
	*(*int64)(unsafe.Add(a, uint32(l0))) = yP
	bd = b + 32
	co = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if co == 0 {
		goto I
	}
	jX = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jX {
		goto I
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jY
	if jY != 0 {
		goto I
	}
	Fn2144(m, co)
	a = m.M
I:
	cp = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if cp == 0 {
		goto J
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jZ {
		goto J
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = j0
	if j0 != 0 {
		goto J
	}
	Fn2144(m, cp)
	a = m.M
J:
	ug = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	if ug == 0 {
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bd)+28))
	cr = *(*int32)(unsafe.Add(a, uint32(bd)+24))
	if cr == 0 {
		goto K
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < j1 {
		goto K
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = j2
	if j2 != 0 {
		goto K
	}
	Fn2144(m, cr)
	a = m.M
K:
	if cq == 0 {
		goto g
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < j3 {
		goto g
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = j4
	if j4 != 0 {
		goto g
	}
	Fn2144(m, cq)
	a = m.M
g:
	goto a
cT:
	yC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = yC
	yD = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = yD
	yE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = yF
	Fn8999(m, b+64, b+128)
	a = m.M
	yG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t9
	*(*int64)(unsafe.Add(a, uint32(l0))) = yG
	goto a
cU:
	*(*int32)(unsafe.Add(a, uint32(cb))) = jr + 1
	goto H
cV:
	t8 = m.G0
	V = t8 - 32
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(V))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = b + 335
	mA = 32
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(mA)%64) | base.I64_extend_i32_u(V+8)
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(mA)%64) | base.I64_extend_i32_u(V)
	Fn8594(m, 16780435, V+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	Fn8594(m, 19779544, 81, 19615888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	t6 = m.G0
	am = t6 - 32
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 19590479
	t7 = 1
	*(*uint16)(unsafe.Add(a, uint32(am)+28)) = uint16(t7)
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = am + 12
	Fn11145(m, am+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	*(*int32)(unsafe.Add(a, uint32(bV))) = is + 1
	goto D
cZ:
	*(*int32)(unsafe.Add(a, uint32(bK))) = hW + 1
	goto z
c0:
	*(*int32)(unsafe.Add(a, uint32(bI))) = hT + 1
	goto v
c1:
	yy = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = yA
	yB = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = yB
	t5 = m.G0
	U = t5 - 32
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(U))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = b + 128
	mz = 32
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(mz)%64) | base.I64_extend_i32_u(U+8)
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(mz)%64) | base.I64_extend_i32_u(U)
	Fn8594(m, 16780435, U+16, 19582296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	yu = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = yv
	yw = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = yx
	t4 = m.G0
	T = t4 - 32
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(T))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = b + 128
	my = 32
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(my)%64) | base.I64_extend_i32_u(T+8)
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(my)%64) | base.I64_extend_i32_u(T)
	Fn8594(m, 16780435, T+16, 19608896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	Fn8570(m, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	t3 = m.G0
	S = t3 - 32
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(S))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = b + 335
	mx = 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(mx)%64) | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(mx)%64) | base.I64_extend_i32_u(S)
	Fn8594(m, 16780435, S+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	jA = *(*int32)(unsafe.Add(a, uint32(l4)+184))
	if jA == 0 {
		goto c5
	}
	aV = b + 288
	tI = *(*int32)(unsafe.Add(a, uint32(l2)))
	tJ = m.G0
	aW = tJ - 48
	m.G0 = aW
	jB = Fn862(m, jA, tI)
	a = m.M
	if jB == 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = jB
	jC = 0
c7:
	*(*int32)(unsafe.Add(a, uint32(aV))) = jC
	m.G0 = aW + 48
	tN = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if tN == 0 {
		goto c8
	}
	yo = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = yo
	yp = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = yr
	Fn8999(m, b+64, b+128)
	a = m.M
	ys = *(*int64)(unsafe.Add(a, uint32(b)+64))
	tO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = tO
	*(*int64)(unsafe.Add(a, uint32(l0))) = ys
	goto a
cn:
	bb = b + 288
	tz = *(*int32)(unsafe.Add(a, uint32(l2)))
	tA = m.G0
	v = tA - 112
	m.G0 = v
	bc = Fn2152(m, tz)
	a = m.M
	if bc != 0 {
		goto c9
	}
	jw = v + 80
	Fn8616(m, jw)
	a = m.M
	Fn9002(m, bb, jw)
	a = m.M
L:
	m.G0 = v + 112
	tG = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if tG == -1 {
		goto da
	}
	tH = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = tH
	yj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = yj
	goto a
aG:
	jt = b + 128
	ts = m.G0
	c = ts - 80
	m.G0 = c
	mD = Fn973(m, bB)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = mD
	Ar = Fn975(m, bB)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = Ar
	mu = base.I64_extend_i32_u(int32(4649)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = mu | base.I64_extend_i32_u(c+16)
	Fn8591(m, c+24, 16897629, c+56)
	a = m.M
	if base.F64_eq(mD, float64(0)) != 0 {
		goto db
	}
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 1
	eX = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if base.F64_ne(eX, eX) != 0 {
		goto dc
	}
	if base.I64_reinterpret_f64(eX) < 0 {
		goto dd
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 19630216
dd:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = mu | base.I64_extend_i32_u(c+8)
	mv = 32
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_u(int32(4631))<<(uint(mv)%64) | base.I64_extend_i32_u(c+24)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = base.I64_extend_i32_u(int32(4606))<<(uint(mv)%64) | base.I64_extend_i32_u(c+36)
	Fn8591(m, c+44, 16777216, c+56)
	a = m.M
	tt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if tt == 0 {
		goto de
	}
	tu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn12725(m, tu)
	a = m.M
de:
	tv = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = tv
	yc = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = yc
db:
	tw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(jt)+8)) = tw
	yd = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(jt))) = yd
	m.G0 = c + 80
	ju = b + 288
	ew = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aU != 0 {
		goto df
	}
	Fn9094(m, ju, l3, 1, 0)
	a = m.M
dg:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if jv == -1 {
		goto dh
	}
	ye = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ye
	*(*int32)(unsafe.Add(a, uint32(l0))) = jv
	tx = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if tx == 0 {
		goto a
	}
	Fn12726(m, ew)
	a = m.M
	goto a
ct:
	Fn8768(m, b+288, l2)
	a = m.M
	tp = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if tp != 0 {
		goto cT
	}
	tq = *(*int32)(unsafe.Add(a, uint32(b)+292))
	js = *(*int32)(unsafe.Add(a, uint32(b)+296))
	tr = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn9094(m, l0, l3, js, tr)
	a = m.M
	if tq == 0 {
		goto a
	}
	Fn12726(m, js)
	a = m.M
	goto a
di:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
dj:
	Fn9077(m, b+288, l3, 0, b)
	a = m.M
	mt = *(*int64)(unsafe.Add(a, uint32(b)+292))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if jq == -1 {
		goto dk
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = mt
	*(*int32)(unsafe.Add(a, uint32(l0))) = jq
	goto a
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	b8 = b + 128
	tl = m.G0
	b9 = tl - 16
	m.G0 = b9
	ji = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	tm = *(*int32)(unsafe.Add(a, uint32(b8)))
	aT = *(*int32)(unsafe.Add(a, uint32(tm)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jj {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = jj + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = aT
	tn = Fn8694(m, ji, b8, b9+12)
	a = m.M
	jk = tn & 255
	if jk != 39 {
		jl = jk
		goto dn
	}
	to = Fn8695(m, ji, b8)
	a = m.M
	jl = to & 255
dn:
	jm = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jm {
		goto aH
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jn
	if jn != 0 {
		goto aH
	}
	Fn2144(m, aT)
	a = m.M
aH:
	Fn9074(m, l0, jl, b8, l3, l4)
	a = m.M
	m.G0 = b9 + 16
	jo = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jo {
		goto a
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jp
	if jp != 0 {
		goto a
	}
	Fn2144(m, a4)
	a = m.M
	goto a
aI:
	Fn8999(m, b+288, b+168)
	a = m.M
	yb = *(*int64)(unsafe.Add(a, uint32(b)+288))
	tk = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = tk
	*(*int64)(unsafe.Add(a, uint32(l0))) = yb
	goto a
do:
	aS = b + 168
	b7 = Fn12722(m, 8)
	a = m.M
	if b7 != 0 {
		goto dp
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
cm:
	td = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn8761(m, b+288, td)
	a = m.M
	te = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if te != 0 {
		goto cP
	}
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+305)))
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(tf)
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+307)))
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(tg)
	ya = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ya
	th = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = th
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(ti)
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+205)))
	Fn9087(m, l0, tj, b+16, l3)
	a = m.M
	goto a
dr:
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+204)))
	Fn9086(m, l0, tc, l2, l3)
	a = m.M
	goto a
ds:
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+204)))
	Fn9076(m, l0, tb, l2, l3)
	a = m.M
	goto a
dt:
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+204)))
	Fn9088(m, l0, ta, l2, l3)
	a = m.M
	goto a
du:
	iz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iz {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = iz + 1
dv:
	ea = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	r4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(r4)
	r5 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = r5 + 1
	r6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	eb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r6 != eb {
		ef = eb
		goto aJ
	}
	bY = 1
	r7 = m.G0
	av = r7 - 16
	m.G0 = av
	ec = bY + eb
	if uint32(bY) <= uint32(ec) {
		goto dw
	}
	iA = 0
	Fn8633(m, iA, iA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	aj = b + 288
	rV = m.G0
	aP = rV - 48
	m.G0 = aP
	d9 = Fn584(m, dG)
	a = m.M
	if d9 != 0 {
		goto dy
	}
	bW = Fn4125(m)
	a = m.M
	if bW == 0 {
		goto dz
	}
	rW = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	rX = *(*int32)(unsafe.Add(a, _consts[2]))
	if rX == 2 {
		goto dA
	}
	Fn8564(m, aP+47)
	a = m.M
dA:
	rY = *(*int32)(unsafe.Add(a, _consts[3]))
	if rW == rY {
		goto dB
	}
	Fn8565(m, aP+8, bW)
	a = m.M
dC:
	bX = aP + 8
	xO = *(*int64)(unsafe.Add(a, uint32(bX)+24))
	*(*int64)(unsafe.Add(a, uint32(aj)+32)) = xO
	xP = *(*int64)(unsafe.Add(a, uint32(bX)+16))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(bX)+8))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = xQ
	xR = *(*int64)(unsafe.Add(a, uint32(bX)))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = xR
	ix = 1
dD:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ix
	m.G0 = aP + 48
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if r0 != 1 {
		goto dE
	}
	xS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = xV
	Fn8999(m, b+64, b+128)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iy
	ms = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ms
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iy
	*(*int64)(unsafe.Add(a, uint32(l0))) = ms
	goto a
aK:
	it = b + 288 | 4
	iu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iu {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = iu + 1
dF:
	if O == 0 {
		goto dG
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if d7 == 20193232 {
		goto M
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(d7+84)))
	if rQ&536870912 != 0 {
		goto M
	}
	rR = Fn2627(m, d7, 20193232)
	a = m.M
	if rR != 0 {
		goto M
	}
dG:
	Fn4147(m, 16960634, 4611)
	a = m.M
	iv = -1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = O
	d8 = *(*int32)(unsafe.Add(a, uint32(it)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d8
	mr = *(*int64)(unsafe.Add(a, uint32(it)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mr
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mr
	Fn9601(m, b+128, b+288, l4, l3)
	a = m.M
	rT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if rT == -1 {
		goto dI
	}
	rU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = rU
	xN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xN
	goto a
dJ:
	Fn9077(m, b+288, l3, 1, dz)
	a = m.M
	mq = *(*int64)(unsafe.Add(a, uint32(b)+292))
	ir = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ir == -1 {
		goto dK
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = mq
	*(*int32)(unsafe.Add(a, uint32(l0))) = ir
	goto a
aL:
	Fn8999(m, b+288, b+256)
	a = m.M
	xM = *(*int64)(unsafe.Add(a, uint32(b)+288))
	rP = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = rP
	*(*int64)(unsafe.Add(a, uint32(l0))) = xM
	goto a
dL:
	aO = b + 256
	bT = Fn12722(m, 8)
	a = m.M
	if bT != 0 {
		goto dM
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	rz = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Fn9077(m, b+288, l3, 1, rz)
	a = m.M
	mo = *(*int64)(unsafe.Add(a, uint32(b)+292))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ib == -1 {
		goto dN
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = mo
	*(*int32)(unsafe.Add(a, uint32(l0))) = ib
	Fn8743(m, b+64)
	a = m.M
	goto a
aN:
	rj = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn9077(m, b+288, l3, 1, rj)
	a = m.M
	mm = *(*int64)(unsafe.Add(a, uint32(b)+292))
	hX = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if hX == -1 {
		goto dO
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = mm
	*(*int32)(unsafe.Add(a, uint32(l0))) = hX
	Fn8743(m, b+64)
	a = m.M
	goto a
dP:
	hU = *(*int32)(unsafe.Add(a, uint32(I)+8))
	Fn9077(m, b+288, l3, 1, hU)
	a = m.M
	ml = *(*int64)(unsafe.Add(a, uint32(b)+292))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if hV == -1 {
		goto dQ
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ml
	*(*int32)(unsafe.Add(a, uint32(l0))) = hV
	goto a
dR:
	hR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	Fn9077(m, b+288, l3, 1, hR)
	a = m.M
	mk = *(*int64)(unsafe.Add(a, uint32(b)+292))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if hS == -1 {
		goto dS
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = mk
	*(*int32)(unsafe.Add(a, uint32(l0))) = hS
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = l4 + 206
	d2 = b + 288
	rd = *(*int32)(unsafe.Add(a, uint32(d2)))
	hQ = *(*int32)(unsafe.Add(a, uint32(rd)))
	re = Fn642(m, hQ)
	a = m.M
	rf = Fn641(m, hQ)
	a = m.M
	rg = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(rg))))
	ri = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	Fn9089(m, l0, rh, re, rf, ri)
	a = m.M
	goto a
dT:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+206)))
	rc = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	Fn9089(m, l0, rb, bp+16, rc, l3)
	a = m.M
	goto a
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	hO = Fn3114(m, dg, b+128)
	a = m.M
	if hO != 0 {
		goto dV
	}
	hP = b + 296
	q0 = m.G0
	d1 = q0 - 16
	m.G0 = d1
	bG = Fn4125(m)
	a = m.M
	if bG == 0 {
		goto dW
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	q2 = *(*int32)(unsafe.Add(a, _consts[2]))
	if q2 == 2 {
		goto dX
	}
	Fn8564(m, d1+15)
	a = m.M
dX:
	q3 = *(*int32)(unsafe.Add(a, _consts[3]))
	if q1 == q3 {
		goto dY
	}
	Fn8565(m, hP, bG)
	a = m.M
dZ:
	m.G0 = d1 + 16
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q5
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+316))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = w9
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q4
	Fn9002(m, b+64, b+128)
	a = m.M
aP:
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q9 == -1 {
		goto d0
	}
	ra = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ra
	xb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xb
	goto a
b6:
	au = b + 288
	dY = *(*int32)(unsafe.Add(a, uint32(l2)))
	qR = m.G0
	bE = qR - 48
	m.G0 = bE
	qS = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if qS == 20182860 {
		goto d1
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < a8 {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = a8 + 1
	if a8 == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = a8
	if a8 != 0 {
		goto N
	}
	Fn2144(m, 20182860)
	a = m.M
N:
	mC = Fn1341(m, dY)
	a = m.M
	if base.F64_eq(mC, float64(-1)) != 0 {
		goto d2
	}
d3:
	*(*float64)(unsafe.Add(a, uint32(au)+8)) = mC
d4:
	mj = 0
d5:
	*(*int64)(unsafe.Add(a, uint32(au))) = mj
	m.G0 = bE + 48
	qW = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if qW != 0 {
		goto cB
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+296))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+207)))
	if base.F64_ne(bn, bn) != 0 {
		goto d6
	}
	if base.F64_eq(base.F64_abs(bn), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto d7
	}
aQ:
	Fn9138(m, l0, l3, bn)
	a = m.M
h:
	goto a
b5:
	qF = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn8690(m, b+288, qF)
	a = m.M
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if qG != 0 {
		goto cA
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+289)))
	if qH != 0 {
		goto d8
	}
	qI = *(*int32)(unsafe.Add(a, uint32(l3)))
	dU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 4 < uint32(qI-dU) {
		dV = dU
		goto d9
	}
	hI = 1
	Fn8631(m, l3, dU, 5, hI, hI)
	a = m.M
	qJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dV = qJ
d9:
	qK = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	hJ = qK + dV
	qL = 0
	qM = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = qM
	qN = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(hJ)+4)) = uint8(qN)
	hL = dV + 5
ea:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = hL
	goto a
b4:
	qs = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn8722(m, b+288, qs)
	a = m.M
	at = b + 296
	qt = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if qt != 0 {
		goto cz
	}
	qu = *(*int32)(unsafe.Add(a, uint32(b)+300))
	qv = *(*int32)(unsafe.Add(a, uint32(b)+296))
	qw = m.G0
	t = qw - 48
	m.G0 = t
	qx = *(*int32)(unsafe.Add(a, uint32(at)))
	if qx == -1 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(t)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = t + 16
	qy = Fn9135(m, at, t+28)
	a = m.M
	if qy != 0 {
		goto ec
	}
	qz = *(*int32)(unsafe.Add(a, uint32(t)+16))
	hE = *(*int32)(unsafe.Add(a, uint32(t)+20))
	qA = *(*int32)(unsafe.Add(a, uint32(t)+24))
	Fn9136(m, t+4, hE, qA)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if hF == -1 {
		goto ed
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	qB = *(*int32)(unsafe.Add(a, uint32(l3)))
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(aN) <= uint32(qB-bC) {
		goto ee
	}
	hG = 1
	Fn8631(m, l3, bC, aN, hG, hG)
	a = m.M
	qC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bD = qC
ef:
	if aN == 0 {
		dT = bD
		goto aR
	}
	qD = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, qD+bD, dS, aN)
	dT = bD
aR:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = dT + aN
	if hF == 0 {
		goto eg
	}
	Fn12725(m, dS)
	a = m.M
eg:
	if qz == 0 {
		goto aS
	}
	Fn12725(m, hE)
	a = m.M
aS:
	m.G0 = t + 48
	if qv < 1 {
		goto a
	}
	Fn12726(m, qu)
	a = m.M
	goto a
cu:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	dM = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if dM == 20158236 {
		goto aG
	}
	hu = 20158236
	dN = *(*int32)(unsafe.Add(a, uint32(dM+172)))
	if dN != 0 {
		goto eh
	}
	dO = dM
ei:
	if dO != hu {
		goto ej
	}
	dR = 1
aT:
	if dR != 0 {
		goto aG
	}
	hA = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < hA {
		goto ek
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = hA + 1
ek:
	hB = 20158236
	qm = m.G0
	r = qm - 64
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = hB
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = r + 28
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 12
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = r + 8
	qn = Fn9156(m, r+16, r+40)
	a = m.M
	if qn != 0 {
		goto el
	}
	qo = *(*int32)(unsafe.Add(a, uint32(r)+36))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = qo
	wZ = *(*int64)(unsafe.Add(a, uint32(r)+28))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = wZ
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(r+16)
	Fn8591(m, b+288, 16780778, r+40)
	a = m.M
	qp = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if qp == 0 {
		goto em
	}
	qq = *(*int32)(unsafe.Add(a, uint32(r)+20))
	Fn12725(m, qq)
	a = m.M
em:
	hC = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < hC {
		goto aU
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, _consts[7])) = hD
	if hD != 0 {
		goto aU
	}
	Fn2144(m, hB)
	a = m.M
aU:
	m.G0 = r + 64
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	qr = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = qr
	*(*int64)(unsafe.Add(a, uint32(l0))) = w0
	goto a
cs:
	pY = 0
	wN = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = wN
	pZ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if pZ == 2 {
		hm = 20507252
		goto en
	}
	p0 = 20507248
	hj = b + 288
	p1 = 0
	p2 = m.G0
	as = p2 - 32
	m.G0 = as
	hk = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = p1
	hl = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = hl
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = hk
	p3 = *(*int32)(unsafe.Add(a, uint32(hj)+8))
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = p3
	wO = *(*int64)(unsafe.Add(a, uint32(hj)))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = wO
	p4 = *(*int32)(unsafe.Add(a, _consts[9]))
	if p4 != 2 {
		goto eo
	}
	Fn4273(m, hl)
	a = m.M
	p5 = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = hk
	p6 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if p6 == p5 {
		goto aV
	}
	Fn8563(m)
	a = m.M
aV:
	m.G0 = as + 32
	hm = 20507252
en:
	p7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	p8 = *(*int32)(unsafe.Add(a, uint32(hm)))
	a5 = Fn2167(m, p7, p8)
	a = m.M
	if a5 != 0 {
		goto ep
	}
	p9 = m.G0
	dL = p9 - 16
	m.G0 = dL
	bz = Fn4125(m)
	a = m.M
	if bz == 0 {
		mi = 0
		goto eq
	}
	qa = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	qb = *(*int32)(unsafe.Add(a, _consts[2]))
	if qb == 2 {
		goto er
	}
	Fn8564(m, dL+15)
	a = m.M
er:
	qc = *(*int32)(unsafe.Add(a, _consts[3]))
	if qa == qc {
		goto es
	}
	Fn8565(m, b+296, bz)
	a = m.M
	mi = 1
eq:
	*(*int64)(unsafe.Add(a, uint32(b+288))) = mi
	m.G0 = dL + 16
	wP = *(*int64)(unsafe.Add(a, uint32(b)+288))
	if wP != 1 {
		goto et
	}
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = wQ
	wR = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = wS
	wT = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = wT
eu:
	Fn9002(m, b+64, b+128)
	a = m.M
O:
	qj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if qj == -1 {
		goto di
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = qk
	wY = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = wY
	goto a
cr:
	dK = *(*int32)(unsafe.Add(a, uint32(l2)))
	pH = *(*int32)(unsafe.Add(a, uint32(dK+4)))
	g7 = *(*int32)(unsafe.Add(a, uint32(pH+112)))
	if 0 < base.B2i32(g7 != 0)&base.B2i32(g7 != 50) {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 19582288
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19759534
	pI = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 335
	if pI != 2 {
		goto ev
	}
	hf = 20539684
ew:
	aL = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hg {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = hg + 1
ex:
	pS = m.G0
	q = pS - 64
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = q + 28
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = q + 8
	pT = Fn9156(m, q+16, q+40)
	a = m.M
	if pT != 0 {
		goto ey
	}
	pU = *(*int32)(unsafe.Add(a, uint32(q)+36))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = pU
	wL = *(*int64)(unsafe.Add(a, uint32(q)+28))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = wL
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(q+16)
	Fn8591(m, b+288, 16780778, q+40)
	a = m.M
	pV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if pV == 0 {
		goto ez
	}
	pW = *(*int32)(unsafe.Add(a, uint32(q)+20))
	Fn12725(m, pW)
	a = m.M
ez:
	hh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hh {
		goto aW
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hi
	if hi != 0 {
		goto aW
	}
	Fn2144(m, aL)
	a = m.M
aW:
	m.G0 = q + 64
	wM = *(*int64)(unsafe.Add(a, uint32(b)+288))
	pX = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = pX
	*(*int64)(unsafe.Add(a, uint32(l0))) = wM
	goto a
cq:
	ps = 0
	wy = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = wy
	pt = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if pt == 2 {
		g6 = 20507396
		goto eA
	}
	pu = 20507392
	g3 = b + 288
	pv = 0
	pw = m.G0
	ar = pw - 32
	m.G0 = ar
	g4 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = pv
	g5 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = g5
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = g4
	px = *(*int32)(unsafe.Add(a, uint32(g3)+8))
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = px
	wz = *(*int64)(unsafe.Add(a, uint32(g3)))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = wz
	py = *(*int32)(unsafe.Add(a, _consts[14]))
	if py != 2 {
		goto eB
	}
	Fn4273(m, g5)
	a = m.M
	pz = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = g4
	pA = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if pA == pz {
		goto aX
	}
	Fn8563(m)
	a = m.M
aX:
	m.G0 = ar + 32
	g6 = 20507396
eA:
	pB = *(*int32)(unsafe.Add(a, uint32(l2)))
	pC = *(*int32)(unsafe.Add(a, uint32(g6)))
	a4 = Fn2167(m, pB, pC)
	a = m.M
	if a4 != 0 {
		goto dl
	}
	pD = m.G0
	dJ = pD - 16
	m.G0 = dJ
	by = Fn4125(m)
	a = m.M
	if by == 0 {
		mh = 0
		goto eC
	}
	pE = *(*int32)(unsafe.Add(a, uint32(by)+4))
	pF = *(*int32)(unsafe.Add(a, _consts[2]))
	if pF == 2 {
		goto eD
	}
	Fn8564(m, dJ+15)
	a = m.M
eD:
	pG = *(*int32)(unsafe.Add(a, _consts[3]))
	if pE == pG {
		goto eE
	}
	Fn8565(m, b+296, by)
	a = m.M
	mh = 1
eC:
	*(*int64)(unsafe.Add(a, uint32(b+288))) = mh
	m.G0 = dJ + 16
	wA = *(*int64)(unsafe.Add(a, uint32(b)+288))
	if wA != 1 {
		goto do
	}
	wB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = wE
	goto aI
cp:
	o5 = 0
	wn = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = wn
	o6 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if o6 == 2 {
		gQ = 20507380
		goto eF
	}
	o7 = 20507376
	gN = b + 288
	o8 = 0
	o9 = m.G0
	aq = o9 - 32
	m.G0 = aq
	gO = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = o8
	gP = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = gP
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = gO
	pa = *(*int32)(unsafe.Add(a, uint32(gN)+8))
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = pa
	wo = *(*int64)(unsafe.Add(a, uint32(gN)))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = wo
	pb = *(*int32)(unsafe.Add(a, _consts[16]))
	if pb != 2 {
		goto eG
	}
	Fn4273(m, gP)
	a = m.M
	pc = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = gO
	pd = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if pd == pc {
		goto aY
	}
	Fn8563(m)
	a = m.M
aY:
	m.G0 = aq + 32
	gQ = 20507380
eF:
	pe = *(*int32)(unsafe.Add(a, uint32(l2)))
	pf = *(*int32)(unsafe.Add(a, uint32(gQ)))
	C = Fn2167(m, pe, pf)
	a = m.M
	if C != 0 {
		goto eH
	}
	pg = m.G0
	dI = pg - 16
	m.G0 = dI
	bv = Fn4125(m)
	a = m.M
	if bv == 0 {
		mg = 0
		goto eI
	}
	ph = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	pi = *(*int32)(unsafe.Add(a, _consts[2]))
	if pi == 2 {
		goto eJ
	}
	Fn8564(m, dI+15)
	a = m.M
eJ:
	pj = *(*int32)(unsafe.Add(a, _consts[3]))
	if ph == pj {
		goto eK
	}
	Fn8565(m, b+296, bv)
	a = m.M
	mg = 1
eI:
	*(*int64)(unsafe.Add(a, uint32(b+288))) = mg
	m.G0 = dI + 16
	wp = *(*int64)(unsafe.Add(a, uint32(b)+288))
	if wp != 1 {
		goto eL
	}
	wq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = wt
eM:
	Fn9002(m, b+64, b+200)
	a = m.M
	goto b
co:
	Fn8827(m, b+288, l2)
	a = m.M
	oS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if oS != 1 {
		goto eN
	}
	wg = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = wj
	Fn9002(m, b+64, b+128)
	a = m.M
i:
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if o3 == -1 {
		goto dq
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o4
	wm = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = wm
	goto a
cl:
	gz = *(*int32)(unsafe.Add(a, uint32(l2)))
	oI = Fn8716(m, gz)
	a = m.M
	if oI != 0 {
		goto dr
	}
	oJ = m.G0
	H = oJ - 80
	m.G0 = H
	Fn8826(m, H+8)
	a = m.M
	oK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if oK != 1 {
		goto eO
	}
	wa = *(*int64)(unsafe.Add(a, uint32(H)+40))
	*(*int64)(unsafe.Add(a, uint32(H)+72)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(H)+32))
	*(*int64)(unsafe.Add(a, uint32(H)+64)) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+56)) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+48)) = wd
	Fn8600(m, 19765580, 33, H+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	gv = *(*int32)(unsafe.Add(a, uint32(l2)))
	oy = Fn8715(m, gv)
	a = m.M
	if oy != 0 {
		goto ds
	}
	oz = m.G0
	G = oz - 80
	m.G0 = G
	Fn8826(m, G+8)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if oA != 1 {
		goto eP
	}
	v4 = *(*int64)(unsafe.Add(a, uint32(G)+40))
	*(*int64)(unsafe.Add(a, uint32(G)+72)) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(G)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+64)) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+56)) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+48)) = v7
	Fn8600(m, 19765580, 33, G+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	gr = *(*int32)(unsafe.Add(a, uint32(l2)))
	oo = Fn8714(m, gr)
	a = m.M
	if oo != 0 {
		goto dt
	}
	op = m.G0
	F = op - 80
	m.G0 = F
	Fn8826(m, F+8)
	a = m.M
	oq = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if oq != 1 {
		goto eQ
	}
	vY = *(*int64)(unsafe.Add(a, uint32(F)+40))
	*(*int64)(unsafe.Add(a, uint32(F)+72)) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(F)+32))
	*(*int64)(unsafe.Add(a, uint32(F)+64)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+56)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = v1
	Fn8600(m, 19765580, 33, F+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	dG = *(*int32)(unsafe.Add(a, uint32(l2)))
	n7 = Fn8824(m, dG)
	a = m.M
	if n7 != 0 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 19608888
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19759534
	n8 = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 335
	if n8 != 2 {
		goto eR
	}
	gm = 20539704
eS:
	aB = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gn {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = gn + 1
eT:
	oi = m.G0
	l = oi - 64
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = l + 28
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = l + 8
	oj = Fn9156(m, l+16, l+40)
	a = m.M
	if oj != 0 {
		goto eU
	}
	ok = *(*int32)(unsafe.Add(a, uint32(l)+36))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ok
	vW = *(*int64)(unsafe.Add(a, uint32(l)+28))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = vW
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(l+16)
	Fn8591(m, b+288, 16780778, l+40)
	a = m.M
	ol = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ol == 0 {
		goto eV
	}
	om = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Fn12725(m, om)
	a = m.M
eV:
	gp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gp {
		goto aZ
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gq
	if gq != 0 {
		goto aZ
	}
	Fn2144(m, aB)
	a = m.M
aZ:
	m.G0 = l + 64
	vX = *(*int64)(unsafe.Add(a, uint32(b)+288))
	on = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = on
	*(*int64)(unsafe.Add(a, uint32(l0))) = vX
	goto a
ch:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	dA = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if dA == 20193232 {
		goto aK
	}
	f5 = 20193232
	dB = *(*int32)(unsafe.Add(a, uint32(dA+172)))
	if dB != 0 {
		goto eW
	}
	dC = dA
eX:
	if dC != f5 {
		goto eY
	}
	dF = 1
a0:
	if dF != 0 {
		goto aK
	}
	gb = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < gb {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = gb + 1
eZ:
	aA = b + 296
	gc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gc {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = gc + 1
e0:
	bs = Fn12722(m, 8)
	a = m.M
	if bs != 0 {
		goto e1
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	nY = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(nY)+87)))
	if nZ&32 != 0 {
		goto du
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < f1 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = f1 + 1
e2:
	f2 = 20190240
	n0 = m.G0
	k = n0 - 64
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f2
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = k + 28
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = k + 8
	n1 = Fn9156(m, k+16, k+40)
	a = m.M
	if n1 != 0 {
		goto e3
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = n2
	vK = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = vK
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(k+16)
	Fn8591(m, b+288, 16780778, k+40)
	a = m.M
	n3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if n3 == 0 {
		goto e4
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	Fn12725(m, n4)
	a = m.M
e4:
	f3 = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < f3 {
		goto a1
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = f4
	if f4 != 0 {
		goto a1
	}
	Fn2144(m, f2)
	a = m.M
a1:
	m.G0 = k + 64
	vL = *(*int64)(unsafe.Add(a, uint32(b)+288))
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n5
	*(*int64)(unsafe.Add(a, uint32(l0))) = vL
	goto a
cf:
	fV = *(*int32)(unsafe.Add(a, uint32(l2)))
	dz = Fn501(m, fV)
	a = m.M
	if -1 < dz {
		goto dJ
	}
	nM = 0
	nN = *(*int32)(unsafe.Add(a, _consts[20]))
	fW = nN + 88
	bq = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = nM
	if bq == 0 {
		goto dL
	}
	nO = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	nP = *(*int32)(unsafe.Add(a, _consts[2]))
	if nP == 2 {
		goto e5
	}
	nQ = 0
	nR = m.G0
	az = nR - 16
	m.G0 = az
	fX = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = nQ
	fY = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = fY
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = fX
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = b + 335
	nS = *(*int32)(unsafe.Add(a, _consts[2]))
	if nS != 2 {
		goto e6
	}
	Fn4273(m, fY)
	a = m.M
	nT = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = fX
	nU = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if nU == nT {
		goto a2
	}
	Fn8563(m)
	a = m.M
a2:
	m.G0 = az + 16
e5:
	nV = *(*int32)(unsafe.Add(a, _consts[3]))
	if nO == nV {
		goto c3
	}
	br = b + 256
	fZ = 0
	nW = m.G0
	f0 = 48
	E = nW - f0
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = bq
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(fZ)
	*(*uint8)(unsafe.Add(a, uint32(E)+36)) = uint8(fZ)
	nX = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+47)) = uint8(nX)
	Fn11411(m, E+36, E+47)
	a = m.M
	vG = *(*int64)(unsafe.Add(a, uint32(E)+32))
	*(*int64)(unsafe.Add(a, uint32(br)+24)) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(br)+16)) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(br))) = vJ
	m.G0 = E + f0
	goto aL
ce:
	vD = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = vD
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	dt = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if dt == 20214160 {
		goto aM
	}
	fL = 20214160
	du = *(*int32)(unsafe.Add(a, uint32(dt+172)))
	if du != 0 {
		goto e7
	}
	dv = dt
e8:
	if dv != fL {
		goto e9
	}
	dy = 1
a3:
	if dy != 0 {
		goto aM
	}
	fR = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < fR {
		goto fa
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = fR + 1
fa:
	fS = 20214160
	nG = m.G0
	j = nG - 64
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = fS
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = j + 28
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = j + 8
	nH = Fn9156(m, j+16, j+40)
	a = m.M
	if nH != 0 {
		goto fb
	}
	nI = *(*int32)(unsafe.Add(a, uint32(j)+36))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = nI
	vE = *(*int64)(unsafe.Add(a, uint32(j)+28))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = vE
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(j+16)
	Fn8591(m, b+288, 16780778, j+40)
	a = m.M
	nJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if nJ == 0 {
		goto fc
	}
	nK = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Fn12725(m, nK)
	a = m.M
fc:
	fT = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < fT {
		goto a4
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, _consts[21])) = fU
	if fU != 0 {
		goto a4
	}
	Fn2144(m, fS)
	a = m.M
a4:
	m.G0 = j + 64
	vF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	nL = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nL
	*(*int64)(unsafe.Add(a, uint32(l0))) = vF
	Fn8743(m, b+64)
	a = m.M
	goto a
cd:
	vA = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = vA
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	dn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if dn == 20213584 {
		goto aN
	}
	fB = 20213584
	do = *(*int32)(unsafe.Add(a, uint32(dn+172)))
	if do != 0 {
		goto fd
	}
	dp = dn
fe:
	if dp != fB {
		goto ff
	}
	ds = 1
a5:
	if ds != 0 {
		goto aN
	}
	fH = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < fH {
		goto fg
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = fH + 1
fg:
	fI = 20213584
	nz = m.G0
	i = nz - 64
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = fI
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = i + 28
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = i + 8
	nA = Fn9156(m, i+16, i+40)
	a = m.M
	if nA != 0 {
		goto fh
	}
	nB = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = nB
	vB = *(*int64)(unsafe.Add(a, uint32(i)+28))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = vB
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(i+16)
	Fn8591(m, b+288, 16780778, i+40)
	a = m.M
	nC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if nC == 0 {
		goto fi
	}
	nD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	Fn12725(m, nD)
	a = m.M
fi:
	fJ = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < fJ {
		goto a6
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, _consts[22])) = fK
	if fK != 0 {
		goto a6
	}
	Fn2144(m, fI)
	a = m.M
a6:
	m.G0 = i + 64
	vC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	nE = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nE
	*(*int64)(unsafe.Add(a, uint32(l0))) = vC
	Fn8743(m, b+64)
	a = m.M
	goto a
cc:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	nq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(nq)+87)))
	if nr&4 != 0 {
		goto dP
	}
	fx = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < fx {
		goto fj
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = fx + 1
fj:
	fy = 20216096
	ns = m.G0
	h = ns - 64
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fy
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = h + 28
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = h + 8
	nt = Fn9156(m, h+16, h+40)
	a = m.M
	if nt != 0 {
		goto fk
	}
	nu = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = nu
	vy = *(*int64)(unsafe.Add(a, uint32(h)+28))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = vy
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(h+16)
	Fn8591(m, b+288, 16780778, h+40)
	a = m.M
	nv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if nv == 0 {
		goto fl
	}
	nw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Fn12725(m, nw)
	a = m.M
fl:
	fz = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < fz {
		goto a7
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = fA
	if fA != 0 {
		goto a7
	}
	Fn2144(m, fy)
	a = m.M
a7:
	m.G0 = h + 64
	vz = *(*int64)(unsafe.Add(a, uint32(b)+288))
	nx = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nx
	*(*int64)(unsafe.Add(a, uint32(l0))) = vz
	goto a
cb:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	ni = *(*int32)(unsafe.Add(a, uint32(D)+4))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(ni)+87)))
	if nj&2 != 0 {
		goto dR
	}
	ft = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1073741823 < ft {
		goto fm
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = ft + 1
fm:
	fu = 20187664
	nk = m.G0
	g = nk - 64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = g + 28
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = g + 8
	nl = Fn9156(m, g+16, g+40)
	a = m.M
	if nl != 0 {
		goto fn
	}
	nm = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = nm
	vw = *(*int64)(unsafe.Add(a, uint32(g)+28))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = vw
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(g+16)
	Fn8591(m, b+288, 16780778, g+40)
	a = m.M
	nn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if nn == 0 {
		goto fo
	}
	no = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Fn12725(m, no)
	a = m.M
fo:
	fv = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1073741823 < fv {
		goto a8
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, _consts[24])) = fw
	if fw != 0 {
		goto a8
	}
	Fn2144(m, fu)
	a = m.M
a8:
	m.G0 = g + 64
	vx = *(*int64)(unsafe.Add(a, uint32(b)+288))
	np = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = np
	*(*int64)(unsafe.Add(a, uint32(l0))) = vx
	goto a
ca:
	fi = *(*int32)(unsafe.Add(a, uint32(l2)))
	dh = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	if dh == 20152128 {
		goto aO
	}
	fj = 20152128
	di = *(*int32)(unsafe.Add(a, uint32(dh+172)))
	if di != 0 {
		goto fp
	}
	dj = dh
fq:
	if dj != fj {
		goto fr
	}
	dm = 1
a9:
	if dm != 0 {
		goto aO
	}
	fp = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < fp {
		goto fs
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = fp + 1
fs:
	fq = 20152128
	nc = m.G0
	f = nc - 64
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fq
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fi
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = f + 28
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = f + 8
	nd = Fn9156(m, f+16, f+40)
	a = m.M
	if nd != 0 {
		goto ft
	}
	ne = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ne
	vu = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = vu
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(f+16)
	Fn8591(m, b+288, 16780778, f+40)
	a = m.M
	nf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if nf == 0 {
		goto fu
	}
	ng = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Fn12725(m, ng)
	a = m.M
fu:
	fr = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < fr {
		goto ba
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, _consts[25])) = fs
	if fs != 0 {
		goto ba
	}
	Fn2144(m, fq)
	a = m.M
ba:
	m.G0 = f + 64
	vv = *(*int64)(unsafe.Add(a, uint32(b)+288))
	nh = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nh
	*(*int64)(unsafe.Add(a, uint32(l0))) = vv
	goto a
b9:
	bp = *(*int32)(unsafe.Add(a, uint32(l2)))
	m3 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(m3)+87)))
	if m4&8 != 0 {
		goto dT
	}
	fe = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < fe {
		goto fv
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = fe + 1
fv:
	ff = 20154224
	m5 = m.G0
	e = m5 - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ff
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = e + 28
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = e + 8
	m6 = Fn9156(m, e+16, e+40)
	a = m.M
	if m6 != 0 {
		goto fw
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = m7
	vs = *(*int64)(unsafe.Add(a, uint32(e)+28))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = vs
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(e+16)
	Fn8591(m, b+288, 16780778, e+40)
	a = m.M
	m8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if m8 == 0 {
		goto fx
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn12725(m, m9)
	a = m.M
fx:
	fg = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < fg {
		goto bb
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, _consts[26])) = fh
	if fh != 0 {
		goto bb
	}
	Fn2144(m, ff)
	a = m.M
bb:
	m.G0 = e + 64
	vt = *(*int64)(unsafe.Add(a, uint32(b)+288))
	na = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = na
	*(*int64)(unsafe.Add(a, uint32(l0))) = vt
	goto a
b8:
	dg = *(*int32)(unsafe.Add(a, uint32(l2)))
	mV = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(mV)+87)))
	if mW&16 != 0 {
		goto dU
	}
	fa = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < fa {
		goto fy
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = fa + 1
fy:
	fb = 20225472
	mX = m.G0
	d = mX - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fb
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = d + 28
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 8
	mY = Fn9156(m, d+16, d+40)
	a = m.M
	if mY != 0 {
		goto fz
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = mZ
	vq = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = vq
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(d+16)
	Fn8591(m, b+288, 16780778, d+40)
	a = m.M
	m0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if m0 == 0 {
		goto fA
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn12725(m, m1)
	a = m.M
fA:
	fc = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < fc {
		goto bc
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, _consts[27])) = fd
	if fd != 0 {
		goto bc
	}
	Fn2144(m, fb)
	a = m.M
bc:
	m.G0 = d + 64
	vr = *(*int64)(unsafe.Add(a, uint32(b)+288))
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = m2
	*(*int64)(unsafe.Add(a, uint32(l0))) = vr
	goto a
b7:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	e5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	e6 = Fn2152(m, e5)
	a = m.M
	if e6 != 0 {
		goto fB
	}
	e7 = b + 296
	mO = m.G0
	df = mO - 16
	m.G0 = df
	bo = Fn4125(m)
	a = m.M
	if bo == 0 {
		goto fC
	}
	mP = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	mQ = *(*int32)(unsafe.Add(a, _consts[2]))
	if mQ == 2 {
		goto fD
	}
	Fn8564(m, df+15)
	a = m.M
fD:
	mR = *(*int32)(unsafe.Add(a, _consts[3]))
	if mP == mR {
		goto fE
	}
	Fn8565(m, e7, bo)
	a = m.M
fF:
	m.G0 = df + 16
	vm = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = vp
	e8 = 1
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e8
	mS = Fn8801(m, e5, b+128, b+64, 19618064)
	a = m.M
	if mS != 0 {
		goto c4
	}
	mT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9094(m, l0, l3, e9, mU)
	a = m.M
	if mT == 0 {
		goto a
	}
	Fn12726(m, e9)
	a = m.M
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = de + 4
	mN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(mN+de))) = 1819047278
	goto a
fH:
	mM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	de = mM
	goto au
cw:
	e1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	mH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	e2 = 8
	e3 = e1 << 1
	if uint32(db) < uint32(e3) {
		goto fI
	}
	dc = db
fJ:
	if uint32(dc) < uint32(e2) {
		goto fK
	}
	dd = dc
fL:
	Fn8635(m, ap+4, e1, mH, dd, eZ, eZ)
	a = m.M
	mI = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if mI != 1 {
		goto fM
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	mK = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	Fn8633(m, mJ, mK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fI:
	dc = e3
	goto fJ
fK:
	dd = e2
	goto fL
fM:
	mL = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dd
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = mL
	m.G0 = ap + 16
	goto fH
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e6
	e8 = e4
	goto fG
fE:
	Fn8570(m, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fC:
	Fn8566(m, e7)
	a = m.M
	goto fF
fz:
	Fn8600(m, 20089860, 55, d+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fw:
	Fn8600(m, 20089860, 55, e+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dm = dl
	goto a9
fp:
	fl = 0
	fm = *(*int32)(unsafe.Add(a, uint32(di+8)))
	if fm < 1 {
		dl = fl
		goto P
	}
	dk = di + 16
	fn = fm
fN:
	nb = *(*int32)(unsafe.Add(a, uint32(dk)))
	if nb == fj {
		goto fO
	}
	fo = fn + -1
	if fo == 0 {
		dl = fl
		goto P
	}
	dk = dk + 4
	fn = fo
	goto fN
fP:
	dl = 0
	goto P
fr:
	fk = *(*int32)(unsafe.Add(a, uint32(dj+128)))
	if fk != 0 {
		dj = fk
		goto fq
	}
	goto fP
fO:
	dm = 1
	goto a9
ft:
	Fn8600(m, 20089860, 55, f+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fn:
	Fn8600(m, 20089860, 55, g+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fk:
	Fn8600(m, 20089860, 55, h+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ds = dr
	goto a5
fd:
	fD = 0
	fE = *(*int32)(unsafe.Add(a, uint32(do+8)))
	if fE < 1 {
		dr = fD
		goto Q
	}
	dq = do + 16
	fF = fE
fQ:
	ny = *(*int32)(unsafe.Add(a, uint32(dq)))
	if ny == fB {
		goto fR
	}
	fG = fF + -1
	if fG == 0 {
		dr = fD
		goto Q
	}
	dq = dq + 4
	fF = fG
	goto fQ
fS:
	dr = 0
	goto Q
ff:
	fC = *(*int32)(unsafe.Add(a, uint32(dp+128)))
	if fC != 0 {
		dp = fC
		goto fe
	}
	goto fS
fR:
	ds = 1
	goto a5
fh:
	Fn8600(m, 20089860, 55, i+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	dy = dx
	goto a3
e7:
	fN = 0
	fO = *(*int32)(unsafe.Add(a, uint32(du+8)))
	if fO < 1 {
		dx = fN
		goto R
	}
	dw = du + 16
	fP = fO
fT:
	nF = *(*int32)(unsafe.Add(a, uint32(dw)))
	if nF == fL {
		goto fU
	}
	fQ = fP + -1
	if fQ == 0 {
		dx = fN
		goto R
	}
	dw = dw + 4
	fP = fQ
	goto fT
fV:
	dx = 0
	goto R
e9:
	fM = *(*int32)(unsafe.Add(a, uint32(dv+128)))
	if fM != 0 {
		dv = fM
		goto e8
	}
	goto fV
fU:
	dy = 1
	goto a3
fb:
	Fn8600(m, 20089860, 55, j+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e6:
	Fn11406(m, az+4)
	a = m.M
	goto a2
e3:
	Fn8600(m, 20089860, 55, k+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	dF = dE
	goto a0
eW:
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(dB+8)))
	if f8 < 1 {
		dE = f7
		goto S
	}
	dD = dB + 16
	f9 = f8
fW:
	n6 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if n6 == f5 {
		goto fX
	}
	ga = f9 + -1
	if ga == 0 {
		dE = f7
		goto S
	}
	dD = dD + 4
	f9 = ga
	goto fW
fY:
	dE = 0
	goto S
eY:
	f6 = *(*int32)(unsafe.Add(a, uint32(dC+128)))
	if f6 != 0 {
		dC = f6
		goto eX
	}
	goto fY
fX:
	dF = 1
	goto a0
fZ:
	vM = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = vP
	Fn8999(m, b+64, b+128)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ge
	mf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mf
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ge
	*(*int64)(unsafe.Add(a, uint32(l0))) = mf
	goto a
e1:
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 20193232
	*(*int32)(unsafe.Add(a, uint32(bs))) = O
	gd = 0
	*(*uint8)(unsafe.Add(a, uint32(aA)+28)) = uint8(gd)
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = bs
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(gd)
	goto fZ
eR:
	Y = b + 288
	n9 = 20539700
	gf = b + 128
	oa = 0
	ob = m.G0
	J = ob - 64
	m.G0 = J
	gg = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = oa
	gh = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = gh
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = gg
	vQ = *(*int64)(unsafe.Add(a, uint32(gf)))
	*(*int64)(unsafe.Add(a, uint32(J))) = vQ
	oc = *(*int32)(unsafe.Add(a, uint32(gf)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = oc
	gi = 20539704
	od = *(*int32)(unsafe.Add(a, _consts[17]))
	if od != 2 {
		goto f0
	}
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = gj
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = gi
	Fn4273(m, gh)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[10])) = gg
	oe = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if oe == gj {
		goto T
	}
	Fn8563(m)
	a = m.M
T:
	m.G0 = J + 64
	og = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if og != 0 {
		goto c2
	}
	oh = *(*int32)(unsafe.Add(a, uint32(b)+292))
	gm = oh
	goto eS
f0:
	Fn9145(m, J+24, n9, J)
	a = m.M
	vR = *(*int64)(unsafe.Add(a, uint32(J)+24))
	if vR == 1 {
		vS = *(*int64)(unsafe.Add(a, uint32(J)+56))
		*(*int64)(unsafe.Add(a, uint32(Y)+32)) = vS
		vT = *(*int64)(unsafe.Add(a, uint32(J)+48))
		*(*int64)(unsafe.Add(a, uint32(Y)+24)) = vT
		vU = *(*int64)(unsafe.Add(a, uint32(J)+40))
		*(*int64)(unsafe.Add(a, uint32(Y)+16)) = vU
		vV = *(*int64)(unsafe.Add(a, uint32(J)+32))
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = vV
		*(*int32)(unsafe.Add(a, uint32(Y))) = 1
		goto T
	}
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = gk
	of = *(*int32)(unsafe.Add(a, _consts[28]))
	if of != 0 {
		goto f1
	}
	gl = gk
f2:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = gl
	goto T
f1:
	gl = gi
	goto f2
eU:
	Fn8600(m, 20089860, 55, l+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	os = m.G0
	n = os - 64
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = gr
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = n + 28
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = n + 8
	ot = Fn9156(m, n+16, n+40)
	a = m.M
	if ot != 0 {
		goto f3
	}
	ou = *(*int32)(unsafe.Add(a, uint32(n)+36))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ou
	v2 = *(*int64)(unsafe.Add(a, uint32(n)+28))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = v2
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(n+16)
	Fn8591(m, b+288, 16780778, n+40)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ov == 0 {
		goto f4
	}
	ow = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Fn12725(m, ow)
	a = m.M
f4:
	gt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gt {
		goto be
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gu
	if gu != 0 {
		goto be
	}
	Fn2144(m, aC)
	a = m.M
be:
	m.G0 = n + 64
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	ox = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ox
	*(*int64)(unsafe.Add(a, uint32(l0))) = v3
	goto a
f5:
	aC = *(*int32)(unsafe.Add(a, uint32(or)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gs {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = gs + 1
	goto bd
eQ:
	or = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.G0 = F + 80
	goto f5
f3:
	Fn8600(m, 20089860, 55, n+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	oC = m.G0
	o = oC - 64
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = gv
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = o + 28
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = o + 8
	oD = Fn9156(m, o+16, o+40)
	a = m.M
	if oD != 0 {
		goto f6
	}
	oE = *(*int32)(unsafe.Add(a, uint32(o)+36))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = oE
	v8 = *(*int64)(unsafe.Add(a, uint32(o)+28))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = v8
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(o+16)
	Fn8591(m, b+288, 16780778, o+40)
	a = m.M
	oF = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if oF == 0 {
		goto f7
	}
	oG = *(*int32)(unsafe.Add(a, uint32(o)+20))
	Fn12725(m, oG)
	a = m.M
f7:
	gx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gx {
		goto bg
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gy
	if gy != 0 {
		goto bg
	}
	Fn2144(m, aD)
	a = m.M
bg:
	m.G0 = o + 64
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	oH = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = oH
	*(*int64)(unsafe.Add(a, uint32(l0))) = v9
	goto a
f8:
	aD = *(*int32)(unsafe.Add(a, uint32(oB)))
	gw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gw {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = gw + 1
	goto bf
eP:
	oB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	m.G0 = G + 80
	goto f8
f6:
	Fn8600(m, 20089860, 55, o+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	oM = m.G0
	p = oM - 64
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = gz
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = p + 28
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = p + 8
	oN = Fn9156(m, p+16, p+40)
	a = m.M
	if oN != 0 {
		goto f9
	}
	oO = *(*int32)(unsafe.Add(a, uint32(p)+36))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = oO
	we = *(*int64)(unsafe.Add(a, uint32(p)+28))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = we
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(p+16)
	Fn8591(m, b+288, 16780778, p+40)
	a = m.M
	oP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if oP == 0 {
		goto ga
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	Fn12725(m, oQ)
	a = m.M
ga:
	gB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gB {
		goto bi
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gC
	if gC != 0 {
		goto bi
	}
	Fn2144(m, aE)
	a = m.M
bi:
	m.G0 = p + 64
	wf = *(*int64)(unsafe.Add(a, uint32(b)+288))
	oR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = oR
	*(*int64)(unsafe.Add(a, uint32(l0))) = wf
	goto a
gb:
	aE = *(*int32)(unsafe.Add(a, uint32(oL)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gA {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = gA + 1
	goto bh
eO:
	oL = *(*int32)(unsafe.Add(a, uint32(H)+12))
	m.G0 = H + 80
	goto gb
f9:
	Fn8600(m, 20089860, 55, p+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if a3 == 0 {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a3
	dH = b + 64
	oT = m.G0
	aF = oT - 16
	m.G0 = aF
	oU = *(*int32)(unsafe.Add(a, uint32(l4)+204))
	gD = *(*int32)(unsafe.Add(a, uint32(b+288)))
	oV = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(gD)+64))
	Fn8997(m, aF+4, oW+8, l2, l3, l4)
	a = m.M
	oX = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if oX == -1 {
		goto gd
	}
	oY = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(dH)+8)) = oY
	wk = *(*int64)(unsafe.Add(a, uint32(aF)+4))
	*(*int64)(unsafe.Add(a, uint32(dH))) = wk
ge:
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = oU
	m.G0 = aF + 16
	gE = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gE {
		goto i
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gF
	if gF != 0 {
		goto i
	}
	Fn2144(m, a3)
	a = m.M
	goto i
gc:
	aG = b + 288
	oZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = *(*int32)(unsafe.Add(a, uint32(oZ+4)))
	o0 = m.G0
	P = o0 - 32
	m.G0 = P
	gG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gG {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gG + 1
gf:
	gH = P + 12
	Fn8725(m, gH, aH)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = base.I64_extend_i32_u(int32(4641))<<32 | base.I64_extend_i32_u(gH)
	Fn8591(m, P, 16779855, P+24)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(P)+16))
	o1 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	switch o1 + 1 {
	case 0:
		goto gg
	case 1:
		goto j
	default:
	}
	Fn12725(m, bt)
	a = m.M
j:
	gK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gK {
		goto bj
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gL
	if gL != 0 {
		goto bj
	}
	Fn2144(m, aH)
	a = m.M
bj:
	bu = Fn12722(m, 12)
	a = m.M
	if bu != 0 {
		goto gh
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gd:
	*(*int32)(unsafe.Add(a, uint32(dH))) = -1
	goto ge
gi:
	Fn9002(m, b+64, b+288)
	a = m.M
	goto i
gg:
	gI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gI {
		goto j
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gJ
	if gJ != 0 {
		goto j
	}
	Fn2144(m, bt)
	a = m.M
	goto j
gh:
	o2 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = o2
	wl = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(bu))) = wl
	gM = 0
	*(*uint8)(unsafe.Add(a, uint32(aG)+28)) = uint8(gM)
	*(*int32)(unsafe.Add(a, uint32(aG)+24)) = 19577732
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = bu
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(gM)
	m.G0 = P + 32
	goto gi
eG:
	Fn8670(m, o7, aq+8)
	a = m.M
	goto aY
eH:
	pk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(pk)+87)))
	if pl&32 != 0 {
		goto gj
	}
	gS = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741824 <= gS {
		goto gk
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = gS + 1
gk:
	aJ = b + 288
	gT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gT {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gT + 1
gl:
	bx = Fn12722(m, 8)
	a = m.M
	if bx == 0 {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(bx))) = C
	gU = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ)+28)) = uint8(gU)
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(gU)
	gV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gV {
		goto bk
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gW
	if gW != 0 {
		goto bk
	}
	Fn2144(m, C)
	a = m.M
bk:
	Fn9002(m, b+64, b+288)
	a = m.M
	goto b
eK:
	Fn8570(m, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eL:
	aI = b + 200
	bw = Fn12722(m, 8)
	a = m.M
	if bw != 0 {
		goto gn
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gp:
	goto eM
gn:
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bw))) = 19765396
	gR = 0
	*(*uint8)(unsafe.Add(a, uint32(aI)+28)) = uint8(gR)
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(gR)
	goto gp
gj:
	aK = b + 288
	pm = m.G0
	w = pm - 80
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = 6
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 19598768
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 11
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 19598757
	pn = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = w + 8
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = w + 79
	if pn != 2 {
		goto gq
	}
	gX = 20539524
gr:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = gX
	gY = 0
gs:
	*(*int32)(unsafe.Add(a, uint32(aK))) = gY
	m.G0 = w + 80
	pq = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if pq != 0 {
		goto cy
	}
	pr = *(*int32)(unsafe.Add(a, uint32(b)+292))
	gZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gZ {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gZ + 1
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = pr
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = C
	g0 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g0
	Fn9598(m, b+64, b+288, l4, l3)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g1 {
		goto b
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g2
	if g2 != 0 {
		goto b
	}
	goto av
gm:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gu:
	wu = *(*int64)(unsafe.Add(a, uint32(w)+56))
	*(*int64)(unsafe.Add(a, uint32(aK)+32)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(w)+48))
	*(*int64)(unsafe.Add(a, uint32(aK)+24)) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(aK)+16)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = wx
	gY = 1
	goto gs
gq:
	Fn8829(m, w+24, 20539520, w+64)
	a = m.M
	po = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if po != 0 {
		goto gu
	}
	pp = *(*int32)(unsafe.Add(a, uint32(w)+28))
	gX = pp
	goto gr
eB:
	Fn8670(m, pu, ar+8)
	a = m.M
	goto aX
eE:
	Fn8570(m, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	Z = b + 288
	pJ = 20539680
	g8 = b + 128
	pK = 0
	pL = m.G0
	K = pL - 64
	m.G0 = K
	g9 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = pK
	ha = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = ha
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = g9
	wF = *(*int64)(unsafe.Add(a, uint32(g8)))
	*(*int64)(unsafe.Add(a, uint32(K))) = wF
	pM = *(*int32)(unsafe.Add(a, uint32(g8)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = pM
	hb = 20539684
	pN = *(*int32)(unsafe.Add(a, _consts[12]))
	if pN != 2 {
		goto gv
	}
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = hc
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = hb
	Fn4273(m, ha)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[10])) = g9
	pO = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if pO == hc {
		goto U
	}
	Fn8563(m)
	a = m.M
U:
	m.G0 = K + 64
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if pQ != 0 {
		goto c1
	}
	pR = *(*int32)(unsafe.Add(a, uint32(b)+292))
	hf = pR
	goto ew
gv:
	Fn9145(m, K+24, pJ, K)
	a = m.M
	wG = *(*int64)(unsafe.Add(a, uint32(K)+24))
	if wG == 1 {
		wH = *(*int64)(unsafe.Add(a, uint32(K)+56))
		*(*int64)(unsafe.Add(a, uint32(Z)+32)) = wH
		wI = *(*int64)(unsafe.Add(a, uint32(K)+48))
		*(*int64)(unsafe.Add(a, uint32(Z)+24)) = wI
		wJ = *(*int64)(unsafe.Add(a, uint32(K)+40))
		*(*int64)(unsafe.Add(a, uint32(Z)+16)) = wJ
		wK = *(*int64)(unsafe.Add(a, uint32(K)+32))
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = wK
		*(*int32)(unsafe.Add(a, uint32(Z))) = 1
		goto U
	}
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = hd
	pP = *(*int32)(unsafe.Add(a, _consts[30]))
	if pP != 0 {
		goto gw
	}
	he = hd
gx:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = he
	goto U
gw:
	he = hb
	goto gx
ey:
	Fn8600(m, 20089860, 55, q+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	Fn8670(m, p0, as+8)
	a = m.M
	goto aV
ep:
	a6 = b + 64
	qd = m.G0
	s = qd - 112
	m.G0 = s
	a7 = Fn2152(m, a5)
	a = m.M
	if a7 != 0 {
		goto gy
	}
	ho = s + 80
	Fn8616(m, ho)
	a = m.M
	Fn9002(m, a6, ho)
	a = m.M
V:
	m.G0 = s + 112
	hs = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hs {
		goto O
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ht
	if ht != 0 {
		goto O
	}
	Fn2144(m, a5)
	a = m.M
	goto O
es:
	Fn8570(m, bz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
et:
	aM = b + 128
	bA = Fn12722(m, 8)
	a = m.M
	if bA != 0 {
		goto gz
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gA:
	goto eu
gz:
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bA))) = 19765396
	hn = 0
	*(*uint8)(unsafe.Add(a, uint32(aM)+28)) = uint8(hn)
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(hn)
	goto gA
gy:
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = 0
	hp = Fn3114(m, a7, s+40)
	a = m.M
	if hp != 0 {
		goto gB
	}
	Fn8616(m, s+8)
	a = m.M
	qe = *(*int32)(unsafe.Add(a, uint32(s)+8))
	qf = *(*int32)(unsafe.Add(a, uint32(s)+36))
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = qf
	wU = *(*int64)(unsafe.Add(a, uint32(s)+28))
	*(*int64)(unsafe.Add(a, uint32(s)+60)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(s)+20))
	*(*int64)(unsafe.Add(a, uint32(s)+52)) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(s)+12))
	*(*int64)(unsafe.Add(a, uint32(s)+44)) = wW
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = qe
	Fn9002(m, a6, s+40)
	a = m.M
bl:
	hq = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hq {
		goto V
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hr
	if hr != 0 {
		goto V
	}
	Fn2144(m, a7)
	a = m.M
	goto V
gB:
	qg = *(*int32)(unsafe.Add(a, uint32(s)+40))
	Fn9094(m, s, l3, hp, qg)
	a = m.M
	qh = *(*int32)(unsafe.Add(a, uint32(s)))
	if qh != -1 {
		qi = *(*int32)(unsafe.Add(a, uint32(s)+8))
		*(*int32)(unsafe.Add(a, uint32(a6)+8)) = qi
		wX = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(a6))) = wX
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = -1
	goto bl
W:
	dR = dQ
	goto aT
eh:
	hw = 0
	hx = *(*int32)(unsafe.Add(a, uint32(dN+8)))
	if hx < 1 {
		dQ = hw
		goto W
	}
	dP = dN + 16
	hy = hx
gC:
	ql = *(*int32)(unsafe.Add(a, uint32(dP)))
	if ql == hu {
		goto gD
	}
	hz = hy + -1
	if hz == 0 {
		dQ = hw
		goto W
	}
	dP = dP + 4
	hy = hz
	goto gC
gE:
	dQ = 0
	goto W
ej:
	hv = *(*int32)(unsafe.Add(a, uint32(dO+128)))
	if hv != 0 {
		dO = hv
		goto ei
	}
	goto gE
gD:
	dR = 1
	goto aT
el:
	Fn8600(m, 20089860, 55, r+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	hH = t + 28
	Fn9137(m, hH, dS)
	a = m.M
	w2 = *(*int64)(unsafe.Add(a, uint32(t)+28))
	qE = *(*int32)(unsafe.Add(a, uint32(t)+36))
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = qE
	*(*int64)(unsafe.Add(a, uint32(t)+28)) = w2
	Fn8600(m, 19579088, 14, hH, 19579072, 19579104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	Fn8600(m, 20089860, 55, t+47, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	w1 = *(*int64)(unsafe.Add(a, uint32(at)+8))
	Fn9093(m, l0, l3, w1)
	a = m.M
	goto aS
ee:
	if aN == 0 {
		dT = bC
		goto aR
	}
	bD = bC
	goto ef
d8:
	qO = *(*int32)(unsafe.Add(a, uint32(l3)))
	dW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(qO-dW) {
		dX = dW
		goto gF
	}
	hK = 1
	Fn8631(m, l3, dW, 4, hK, hK)
	a = m.M
	qP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dX = qP
gF:
	qQ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(qQ+dX))) = 1702195828
	hL = dX + 4
	goto ea
d2:
	bF = Fn4125(m)
	a = m.M
	if bF == 0 {
		goto d3
	}
	qT = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	qU = *(*int32)(unsafe.Add(a, _consts[2]))
	if qU == 2 {
		goto gG
	}
	Fn8564(m, bE+47)
	a = m.M
gG:
	qV = *(*int32)(unsafe.Add(a, _consts[3]))
	if qT != qV {
		goto gH
	}
	Fn8570(m, bF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	Aq = *(*float64)(unsafe.Add(a, uint32(dY)+8))
	*(*float64)(unsafe.Add(a, uint32(au)+8)) = Aq
	goto d4
gH:
	a9 = bE + 8
	Fn8565(m, a9, bF)
	a = m.M
	w3 = *(*int64)(unsafe.Add(a, uint32(a9)+24))
	*(*int64)(unsafe.Add(a, uint32(au)+32)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(a9)+16))
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = w6
	mj = 1
	goto d5
bm:
	qX = *(*int32)(unsafe.Add(a, uint32(l3)))
	dZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(qX-dZ) {
		d0 = dZ
		goto gI
	}
	hN = 1
	Fn8631(m, l3, dZ, 4, hN, hN)
	a = m.M
	qY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	d0 = qY
gI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d0 + 4
	qZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(qZ+d0))) = 1819047278
	goto h
gJ:
	if -1 < base.I64_reinterpret_f64(bn) {
		goto gK
	}
	Fn9094(m, l0, l3, 19580168, 9)
	a = m.M
	goto h
gL:
	Fn9094(m, l0, l3, 19630217, 3)
	a = m.M
	goto h
d7:
	switch hM & 255 {
	default:
		goto bm
	case 1:
		goto aQ
	case 2:
		goto gJ
	}
d6:
	switch hM & 255 {
	default:
		goto bm
	case 1:
		goto aQ
	case 2:
		goto gL
	}
gK:
	Fn9094(m, l0, l3, 19580177, 8)
	a = m.M
	goto h
dV:
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn9094(m, b+288, l3, hO, q6)
	a = m.M
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if q7 == -1 {
		goto gM
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q8
	xa = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = xa
	goto aP
dY:
	Fn8570(m, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	Fn8566(m, hP)
	a = m.M
	goto dZ
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto aP
d0:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
dS:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mk
	bH = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	bI = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if bI == 0 {
		goto v
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bI)))
	if hT < 1073741824 {
		goto c0
	}
	goto v
dQ:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ml
	bJ = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	bK = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if bK == 0 {
		goto z
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bK)))
	if hW < 1073741824 {
		goto cZ
	}
	goto z
dO:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mm
	hY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hY {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = hY + 1
gN:
	rk = m.G0
	L = rk - 80
	m.G0 = L
	ah = Fn571(m, W)
	a = m.M
	if ah != 0 {
		goto gO
	}
	bL = Fn4125(m)
	a = m.M
	if bL == 0 {
		goto gP
	}
	rl = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	rm = *(*int32)(unsafe.Add(a, _consts[2]))
	if rm == 2 {
		goto gQ
	}
	Fn8564(m, L+79)
	a = m.M
gQ:
	rn = *(*int32)(unsafe.Add(a, _consts[3]))
	if rl == rn {
		goto gR
	}
	Fn8565(m, L+40, bL)
	a = m.M
gS:
	bM = L + 40
	xc = *(*int64)(unsafe.Add(a, uint32(bM)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(bM)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = xd
	xe = *(*int64)(unsafe.Add(a, uint32(bM)+8))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(L))) = xf
	Fn8600(m, 19764688, 29, L, 19763416, 19764720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aa = b + 288
	h1 = 0
	ro = m.G0
	y = ro - 96
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h1
	h2 = Fn597(m, ah, y+8)
	a = m.M
	if h2 < h1 {
		goto gT
	}
	if h2 != 0 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 2
bn:
	m.G0 = y + 96
	ru = *(*int32)(unsafe.Add(a, uint32(b)+288))
	switch ru {
	case 0:
		goto gV
	default:
	case 2:
		goto gW
	}
	xo = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = xp
	xq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = xr
	rv = m.G0
	Q = rv - 32
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(Q))) = 19765996
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = b + 128
	mn = 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(mn)%64) | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(mn)%64) | base.I64_extend_i32_u(Q)
	Fn8594(m, 16780435, Q+16, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gR:
	Fn8570(m, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gO:
	hZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hZ {
		goto bo
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = h0
	if h0 != 0 {
		goto bo
	}
	Fn2144(m, W)
	a = m.M
bo:
	m.G0 = L + 80
	goto k
gP:
	Fn8566(m, L+40)
	a = m.M
	goto gS
bp:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1
	bO = y + 56
	xg = *(*int64)(unsafe.Add(a, uint32(bO)))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(y)+12))
	*(*int64)(unsafe.Add(a, uint32(aa)+4)) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(y)+20))
	*(*int64)(unsafe.Add(a, uint32(aa)+12)) = xj
	xk = *(*int64)(unsafe.Add(a, uint32(bO)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(y)+28))
	*(*int64)(unsafe.Add(a, uint32(aa)+20)) = xl
	xm = *(*int64)(unsafe.Add(a, uint32(bO)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(y)+36))
	*(*int64)(unsafe.Add(a, uint32(aa)+28)) = xn
	rt = *(*int32)(unsafe.Add(a, uint32(y)+44))
	*(*int32)(unsafe.Add(a, uint32(aa)+36)) = rt
	goto bn
gX:
	Fn8566(m, y+56)
	a = m.M
	goto bp
gY:
	Fn8565(m, y+56, bN)
	a = m.M
	goto bp
gU:
	rs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = rs
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	goto bn
gT:
	bN = Fn4125(m)
	a = m.M
	if bN == 0 {
		goto gX
	}
	rp = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	rq = *(*int32)(unsafe.Add(a, _consts[2]))
	if rq == 2 {
		goto gZ
	}
	Fn8564(m, y+95)
	a = m.M
gZ:
	rr = *(*int32)(unsafe.Add(a, _consts[3]))
	if rp != rr {
		goto gY
	}
	Fn8570(m, bN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gV:
	rw = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = rw
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 112
	Fn9600(m, b+288, b+32, b+128)
	a = m.M
	rx = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if rx == -1 {
		goto g0
	}
	ry = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ry
	xt = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xt
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	h5 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < h5 {
		goto bq
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = h6
	if h6 != 0 {
		goto bq
	}
	Fn2144(m, d3)
	a = m.M
bq:
	h7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < h7 {
		goto br
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = h8
	if h8 != 0 {
		goto br
	}
	Fn2144(m, ah)
	a = m.M
br:
	Fn8743(m, b+64)
	a = m.M
	goto a
gW:
	h3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < h3 {
		goto bs
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = h4
	if h4 != 0 {
		goto bs
	}
	Fn2144(m, ah)
	a = m.M
bs:
	xs = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = xs
	Fn9079(m, l0, b+288)
	a = m.M
	Fn8743(m, b+64)
	a = m.M
	goto a
g0:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	h9 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < h9 {
		goto k
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = ia
	if ia != 0 {
		goto k
	}
	Fn2144(m, d4)
	a = m.M
	goto k
dN:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mo
	rA = m.G0
	N = rA - 80
	m.G0 = N
	ic = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ic {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ic + 1
g1:
	ai = Fn571(m, X)
	a = m.M
	if ai != 0 {
		goto g2
	}
	bP = Fn4125(m)
	a = m.M
	if bP == 0 {
		goto g3
	}
	rB = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	rC = *(*int32)(unsafe.Add(a, _consts[2]))
	if rC == 2 {
		goto g4
	}
	Fn8564(m, N+79)
	a = m.M
g4:
	rD = *(*int32)(unsafe.Add(a, _consts[3]))
	if rB == rD {
		goto g5
	}
	Fn8565(m, N+40, bP)
	a = m.M
g6:
	bQ = N + 40
	xu = *(*int64)(unsafe.Add(a, uint32(bQ)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(bQ)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(bQ)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(bQ)))
	*(*int64)(unsafe.Add(a, uint32(N))) = xx
	Fn8600(m, 19764736, 35, N, 19763416, 19764772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ab = b + 288
	ig = 0
	rE = m.G0
	z = rE - 96
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ig
	ih = Fn597(m, ai, z+8)
	a = m.M
	if ih < ig {
		goto g7
	}
	if ih != 0 {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 2
bt:
	m.G0 = z + 96
	rK = *(*int32)(unsafe.Add(a, uint32(b)+288))
	switch rK {
	case 0:
		goto g9
	default:
	case 2:
		goto ha
	}
	xG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = xJ
	rL = m.G0
	R = rL - 32
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(R))) = 19766048
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b + 128
	mp = 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(mp)%64) | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(mp)%64) | base.I64_extend_i32_u(R)
	Fn8594(m, 16780435, R+16, 19766088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g5:
	Fn8570(m, bP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g2:
	id = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < id {
		goto bu
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ie
	if ie != 0 {
		goto bu
	}
	Fn2144(m, X)
	a = m.M
bu:
	m.G0 = N + 80
	goto l
g3:
	Fn8566(m, N+40)
	a = m.M
	goto g6
bv:
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	bS = z + 56
	xy = *(*int64)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(z)+12))
	*(*int64)(unsafe.Add(a, uint32(ab)+4)) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(bS)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(z)+20))
	*(*int64)(unsafe.Add(a, uint32(ab)+12)) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(bS)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(z)+28))
	*(*int64)(unsafe.Add(a, uint32(ab)+20)) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(bS)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(z)+36))
	*(*int64)(unsafe.Add(a, uint32(ab)+28)) = xF
	rJ = *(*int32)(unsafe.Add(a, uint32(z)+44))
	*(*int32)(unsafe.Add(a, uint32(ab)+36)) = rJ
	goto bt
hb:
	Fn8566(m, z+56)
	a = m.M
	goto bv
hc:
	Fn8565(m, z+56, bR)
	a = m.M
	goto bv
g8:
	rI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = rI
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	goto bt
g7:
	bR = Fn4125(m)
	a = m.M
	if bR == 0 {
		goto hb
	}
	rF = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	rG = *(*int32)(unsafe.Add(a, _consts[2]))
	if rG == 2 {
		goto hd
	}
	Fn8564(m, z+95)
	a = m.M
hd:
	rH = *(*int32)(unsafe.Add(a, _consts[3]))
	if rF != rH {
		goto hc
	}
	Fn8570(m, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g9:
	rM = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = rM
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 112
	Fn9600(m, b+288, b+32, b+128)
	a = m.M
	rN = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if rN == -1 {
		goto he
	}
	rO = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = rO
	xL = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xL
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ik = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < ik {
		goto bw
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = il
	if il != 0 {
		goto bw
	}
	Fn2144(m, d5)
	a = m.M
bw:
	im = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < im {
		goto bx
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = in
	if in != 0 {
		goto bx
	}
	Fn2144(m, ai)
	a = m.M
bx:
	Fn8743(m, b+64)
	a = m.M
	goto a
ha:
	ii = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ii {
		goto by
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ij
	if ij != 0 {
		goto by
	}
	Fn2144(m, ai)
	a = m.M
by:
	xK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = xK
	Fn9079(m, l0, b+288)
	a = m.M
	Fn8743(m, b+64)
	a = m.M
	goto a
he:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	io = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < io {
		goto l
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = ip
	if ip != 0 {
		goto l
	}
	Fn2144(m, d6)
	a = m.M
	goto l
dM:
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bT))) = 19765396
	iq = 0
	*(*uint8)(unsafe.Add(a, uint32(aO)+28)) = uint8(iq)
	*(*int32)(unsafe.Add(a, uint32(aO)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = bT
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(iq)
	goto aL
dK:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mq
	bU = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	bV = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if bV == 0 {
		goto D
	}
	is = *(*int32)(unsafe.Add(a, uint32(bV)))
	if is < 1073741824 {
		goto cY
	}
	goto D
M:
	rS = *(*int32)(unsafe.Add(a, uint32(O+8)))
	iv = rS
	goto dH
dI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
dB:
	Fn8570(m, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = iw
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = d9
	rZ = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = rZ
	ix = iw
	goto dD
dz:
	Fn8566(m, aP+8)
	a = m.M
	goto dC
dE:
	xW = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b))) = xW
	r1 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r1
	Fn9602(m, b+288, b, l4, l3)
	a = m.M
	r2 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if r2 != -1 {
		r3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r3
		xX = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(l0))) = xX
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
aJ:
	se = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	sf = 123
	*(*uint8)(unsafe.Add(a, uint32(se+ef))) = uint8(sf)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ef + 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = base.I64_extend_i32_u(l3)<<32 | 256
	sg = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if sg == 3 {
		goto bz
	}
	sh = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	switch sh {
	default:
	case 2:
		goto hf
	case 3:
		goto bz
	}
	si = 0
	sj = 2
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(sj)
	bZ = Fn12722(m, 112)
	a = m.M
	if bZ == si {
		goto hg
	}
	sk = 32
	*(*uint8)(unsafe.Add(a, uint32(bZ)+8)) = uint8(sk)
	*(*int64)(unsafe.Add(a, uint32(bZ))) = 4294967297
	sl = 0
	sm = 3
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(sm)
	*(*int32)(unsafe.Add(a, _consts[32])) = bZ
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	sn = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if ea != sn {
		goto bA
	}
	iE = ag
hh:
	so = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if so == -1 {
		goto cX
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eg
	sp = Fn1785(m, iE, b+68, b+128, b+288, eg)
	a = m.M
	if sp == 0 {
		goto hi
	}
	sq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sq + -1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+128))
	iF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iF {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = iF + 1
hj:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+288))
	iG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iG {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = iG + 1
hk:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	Fn8830(m, b+288, b+244, l4)
	a = m.M
	sr = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if sr != 1 {
		goto hl
	}
	xY = *(*int64)(unsafe.Add(a, uint32(b)+296))
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = xY
	Fn9002(m, b+32, b+128)
	a = m.M
m:
	i2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < i2 {
		goto bB
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = i3
	if i3 != 0 {
		goto bB
	}
	Fn2144(m, ad)
	a = m.M
bB:
	i4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < i4 {
		goto bC
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = i5
	if i5 != 0 {
		goto bC
	}
	Fn2144(m, ac)
	a = m.M
bC:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+64))
	i6 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < i6 {
		goto bD
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = i7
	if i7 != 0 {
		goto bD
	}
	Fn2144(m, ev)
	a = m.M
bD:
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if s4 == -1 {
		goto n
	}
hm:
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s5
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x9
	goto a
hn:
	sd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ef = sd
	goto aJ
dw:
	iB = *(*int32)(unsafe.Add(a, uint32(l3)))
	r8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iC = 8
	iD = iB << 1
	if uint32(ec) < uint32(iD) {
		goto ho
	}
	ed = ec
hp:
	if uint32(ed) < uint32(iC) {
		goto hq
	}
	ee = ed
hr:
	Fn8635(m, av+4, iB, r8, ee, bY, bY)
	a = m.M
	r9 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if r9 != 1 {
		goto hs
	}
	sa = *(*int32)(unsafe.Add(a, uint32(av)+8))
	sb = *(*int32)(unsafe.Add(a, uint32(av)+12))
	Fn8633(m, sa, sb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ho:
	ed = iD
	goto hp
hq:
	ee = iC
	goto hr
hs:
	sc = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ee
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = sc
	m.G0 = av + 16
	goto hn
hf:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hg:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
bA:
	s8 = m.G0
	al = s8 - 32
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = 19590536
	s9 = 1
	*(*uint16)(unsafe.Add(a, uint32(al)+28)) = uint16(s9)
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = al + 12
	Fn11145(m, al+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ht:
	goto bA
c:
	jc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jc {
		goto bE
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jd
	if jd != 0 {
		goto bE
	}
	Fn2144(m, ad)
	a = m.M
bE:
	je = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < je {
		goto bF
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jf
	if jf != 0 {
		goto bF
	}
	Fn2144(m, ac)
	a = m.M
bF:
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	s7 = *(*int32)(unsafe.Add(a, uint32(jg)+8))
	if s6 == s7 {
		iE = jg
		goto hh
	}
	goto ht
hu:
	b5 = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = iS
	b6 = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = iT
	if b6 == 0 {
		goto X
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < i8 {
		goto X
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = i9
	if i9 != 0 {
		goto X
	}
	Fn2144(m, b6)
	a = m.M
X:
	if b5 == 0 {
		goto c
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ja {
		goto c
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jb
	if jb != 0 {
		goto c
	}
	Fn2144(m, b5)
	a = m.M
	goto c
hl:
	sL = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if sL != 1 {
		goto c
	}
	sM = *(*int32)(unsafe.Add(a, uint32(b)+296))
	iS = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	sN = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = sN
	iT = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = sM
	b2 = b + 288
	es = b + 232
	sO = *(*int32)(unsafe.Add(a, _consts[32]))
	iU = 8
	iV = sO + iU
	sP = m.G0
	u = sP - 80
	m.G0 = u
	Fn9148(m, u+iU, iV, b+244, l4)
	a = m.M
	sQ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if sQ != 1 {
		goto hv
	}
	x3 = *(*int64)(unsafe.Add(a, uint32(u)+16))
	x4 = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(u)+72)) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+64)) = x5
	x6 = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = x6
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = x3
	Fn9002(m, b2, u+48)
	a = m.M
bG:
	m.G0 = u + 80
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if s2 == -1 {
		goto hu
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s3
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x8
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = iS
	b4 = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = iT
	if b4 == 0 {
		goto Y
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iY {
		goto Y
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iZ
	if iZ != 0 {
		goto Y
	}
	Fn2144(m, b4)
	a = m.M
Y:
	if b3 == 0 {
		goto m
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < i0 {
		goto m
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = i1
	if i1 != 0 {
		goto m
	}
	Fn2144(m, b3)
	a = m.M
	goto m
hi:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	iH = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < iH {
		goto bH
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = iI
	if iI != 0 {
		goto bH
	}
	Fn2144(m, eh)
	a = m.M
bH:
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if iJ&1 != 0 {
		goto cW
	}
	if iJ&65280 == 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ba = x + 12
	ss = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	ei = ss + -1
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = ei
	st = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+12)))
	if st != 0 {
		goto hw
	}
	su = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aR = su
Z:
	sD = *(*int32)(unsafe.Add(a, uint32(x)))
	if sD != aR {
		er = aR
		goto hx
	}
	eq = 1
	Fn8631(m, x, aR, eq, eq, eq)
	a = m.M
	sE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	er = sE
hx:
	sF = 255
	*(*uint8)(unsafe.Add(a, uint32(b+112))) = uint8(sF)
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = er + 1
	sG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	sH = 125
	*(*uint8)(unsafe.Add(a, uint32(sG+er))) = uint8(sH)
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if sI == 255 {
		goto n
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 128
	sJ = Fn9132(m, b+64, b+288)
	a = m.M
	if sJ != 0 {
		goto cV
	}
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+132))
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if eW&255 != 3 {
		goto hy
	}
	iR = base.I32_wrap_i64(int64(uint64(eW) >> 32))
	sK = *(*int32)(unsafe.Add(a, uint32(iR)+12))
	m.T0[sK].(func(*base.Module, int32))(m, iR)
	a = m.M
hy:
	if iQ == -1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = x2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iQ
	goto hm
hw:
	sv = *(*int32)(unsafe.Add(a, uint32(x)))
	ej = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if sv != ej {
		el = ej
		goto hz
	}
	ek = 1
	Fn8631(m, x, ej, ek, ek, ek)
	a = m.M
	sw = *(*int32)(unsafe.Add(a, uint32(x)+8))
	el = sw
hz:
	b0 = el + 1
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b0
	iK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	sx = 10
	*(*uint8)(unsafe.Add(a, uint32(iK+el))) = uint8(sx)
	if ei == 0 {
		aR = b0
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if aQ == 0 {
		aR = b0
		goto Z
	}
	sy = *(*int32)(unsafe.Add(a, uint32(ba)))
	sz = *(*int32)(unsafe.Add(a, uint32(x)))
	em = sz
	iL = ei
	b1 = b0
	iM = iK
hA:
	if uint32(aQ) <= uint32(em-b1) {
		iO = em
		en = b1
		eo = iM
		goto hB
	}
	iN = 1
	Fn8631(m, x, b1, aQ, iN, iN)
	a = m.M
	sA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	sB = *(*int32)(unsafe.Add(a, uint32(x)))
	sC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	iO = sB
	en = sC
	eo = sA
hB:
	if aQ == 0 {
		goto hC
	}
	base.MemoryCopy(m, eo+en, sy, aQ)
hC:
	ep = en + aQ
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ep
	iP = iL + -1
	if iP != 0 {
		em = iO
		iL = iP
		b1 = ep
		iM = eo
		goto hA
	}
	aR = ep
	goto Z
hD:
	Fn8672(m, 19779544, 40, 19580748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hv:
	sR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	sS = *(*int32)(unsafe.Add(a, uint32(u)+20))
	Fn9597(m, u+8, es, iW, sS)
	a = m.M
	sT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if sT != -1 {
		goto hE
	}
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if sU == 1 {
		goto hD
	}
	ak = *(*int32)(unsafe.Add(a, uint32(es)+4))
	sV = *(*int32)(unsafe.Add(a, uint32(ak)))
	et = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if 1 < uint32(sV-et) {
		eu = et
		goto hF
	}
	iX = 1
	Fn8631(m, ak, et, 2, iX, iX)
	a = m.M
	sW = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	eu = sW
hF:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = eu + 2
	sX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	sY = 8250
	*(*uint16)(unsafe.Add(a, uint32(sX+eu))) = uint16(sY)
	Fn8997(m, u+8, iV, b+112, ak, l4)
	a = m.M
	sZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if sZ == -1 {
		goto hG
	}
hE:
	s0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = s0
	x7 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b2))) = x7
hH:
	if 4294967293 < uint32(sR+-1) {
		goto bG
	}
	Fn12725(m, iW)
	a = m.M
	goto bG
hG:
	*(*int32)(unsafe.Add(a, uint32(b2))) = -1
	s1 = 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+24)) = uint8(s1)
	goto hH
dp:
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(b7))) = 19765396
	jh = 0
	*(*uint8)(unsafe.Add(a, uint32(aS)+28)) = uint8(jh)
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = b7
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(jh)
	goto aI
dk:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mt
	ca = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	cb = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if cb == 0 {
		goto H
	}
	jr = *(*int32)(unsafe.Add(a, uint32(cb)))
	if jr < 1073741824 {
		goto cU
	}
	goto H
df:
	cc = Fn12722(m, aU)
	a = m.M
	if cc == 0 {
		goto hI
	}
	if aU == 0 {
		goto hJ
	}
	base.MemoryCopy(m, cc, ew, aU)
hJ:
	Fn9094(m, ju, l3, cc, aU)
	a = m.M
	Fn12725(m, cc)
	a = m.M
	goto dg
hI:
	Fn8633(m, 1, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ty = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ty == 0 {
		goto a
	}
	Fn12726(m, ew)
	a = m.M
	goto a
c9:
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = 0
	jx = Fn3114(m, bc, v+40)
	a = m.M
	if jx != 0 {
		goto hK
	}
	Fn8616(m, v+8)
	a = m.M
	tB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	tC = *(*int32)(unsafe.Add(a, uint32(v)+36))
	*(*int32)(unsafe.Add(a, uint32(v)+68)) = tC
	yf = *(*int64)(unsafe.Add(a, uint32(v)+28))
	*(*int64)(unsafe.Add(a, uint32(v)+60)) = yf
	yg = *(*int64)(unsafe.Add(a, uint32(v)+20))
	*(*int64)(unsafe.Add(a, uint32(v)+52)) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(v)+12))
	*(*int64)(unsafe.Add(a, uint32(v)+44)) = yh
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = tB
	Fn9002(m, bb, v+40)
	a = m.M
bI:
	jy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < jy {
		goto L
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = jz
	if jz != 0 {
		goto L
	}
	Fn2144(m, bc)
	a = m.M
	goto L
hK:
	tD = *(*int32)(unsafe.Add(a, uint32(v)+40))
	Fn9094(m, v, l3, jx, tD)
	a = m.M
	tE = *(*int32)(unsafe.Add(a, uint32(v)))
	if tE != -1 {
		tF = *(*int32)(unsafe.Add(a, uint32(v)+8))
		*(*int32)(unsafe.Add(a, uint32(bb)+8)) = tF
		yi = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(bb))) = yi
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = -1
	goto bI
da:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
c5:
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+197)))
	if tT != 0 {
		goto hL
	}
	tU = *(*int32)(unsafe.Add(a, uint32(l2)))
	aY = *(*int32)(unsafe.Add(a, uint32(tU)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741824 <= jL {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = jL + 1
hM:
	jM = b + 128
	Fn8725(m, jM, aY)
	a = m.M
	mw = 32
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(int32(4641))<<(uint(mw)%64) | base.I64_extend_i32_u(jM)
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = base.I64_extend_i32_u(int32(4606))<<(uint(mw)%64) | base.I64_extend_i32_u(int32(19598976))
	ci = b + 100
	jN = 16779854
	ex = b + 288
	jO = 1
	if ex&jO == 0 {
		goto hN
	}
	aw = int32(uint32(ex) >> 1)
	if aw == 0 {
		ey = jO
		goto bJ
	}
	cj = Fn12722(m, aw)
	a = m.M
	if cj == 0 {
		goto hO
	}
	if aw == 0 {
		ey = cj
		goto bJ
	}
	base.MemoryCopy(m, cj, jN, aw)
	ey = cj
bJ:
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(ci))) = aw
hP:
	tV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+132))
	switch tV + 1 {
	case 0:
		goto hQ
	case 1:
		goto o
	default:
	}
	Fn12725(m, ck)
	a = m.M
o:
	jR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jR {
		goto bK
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jS
	if jS != 0 {
		goto bK
	}
	Fn2144(m, aY)
	a = m.M
bK:
	ez = b + 100
	tW = m.G0
	cl = tW - 16
	m.G0 = cl
	*(*int64)(unsafe.Add(a, uint32(cl)+8)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(ez)
	Fn8591(m, b+288, 16780778, cl+8)
	a = m.M
	tX = *(*int32)(unsafe.Add(a, uint32(ez)))
	if tX == 0 {
		goto hR
	}
	tY = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	Fn12725(m, tY)
	a = m.M
hR:
	m.G0 = cl + 16
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = tZ
	yt = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = yt
	goto a
hS:
	Fn8570(m, cd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	cd = Fn4125(m)
	a = m.M
	if cd == 0 {
		goto hT
	}
	tK = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	tL = *(*int32)(unsafe.Add(a, _consts[2]))
	if tL == 2 {
		goto hU
	}
	Fn8564(m, aW+47)
	a = m.M
hU:
	tM = *(*int32)(unsafe.Add(a, _consts[3]))
	if tK == tM {
		goto hS
	}
	Fn8565(m, aW+8, cd)
	a = m.M
hV:
	ce = aW + 8
	yk = *(*int64)(unsafe.Add(a, uint32(ce)+24))
	*(*int64)(unsafe.Add(a, uint32(aV)+32)) = yk
	yl = *(*int64)(unsafe.Add(a, uint32(ce)+16))
	*(*int64)(unsafe.Add(a, uint32(aV)+24)) = yl
	ym = *(*int64)(unsafe.Add(a, uint32(ce)+8))
	*(*int64)(unsafe.Add(a, uint32(aV)+16)) = ym
	yn = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = yn
	jC = 1
	goto c7
hT:
	Fn8566(m, aW+8)
	a = m.M
	goto hV
c8:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cf
	cg = b + 32
	tP = m.G0
	ch = tP - 16
	m.G0 = ch
	jD = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	tQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	aX = *(*int32)(unsafe.Add(a, uint32(tQ)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jE {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = jE + 1
hW:
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = aX
	tR = Fn8694(m, jD, cg, ch+12)
	a = m.M
	jF = tR & 255
	if jF != 39 {
		jG = jF
		goto hX
	}
	tS = Fn8695(m, jD, cg)
	a = m.M
	jG = tS & 255
hX:
	jH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jH {
		goto bL
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jI
	if jI != 0 {
		goto bL
	}
	Fn2144(m, aX)
	a = m.M
bL:
	Fn9074(m, l0, jG, cg, l3, l4)
	a = m.M
	m.G0 = ch + 16
	jJ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jJ {
		goto a
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jK
	if jK != 0 {
		goto a
	}
	Fn2144(m, cf)
	a = m.M
	goto a
hL:
	t0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn8773(m, b+288, t0)
	a = m.M
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	jT = *(*int32)(unsafe.Add(a, uint32(b)+292))
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn9094(m, l0, l3, jT, t2)
	a = m.M
	if t1 < 1 {
		goto a
	}
	Fn12726(m, jT)
	a = m.M
	goto a
hO:
	Fn8633(m, 1, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hN:
	Fn8591(m, ci, jN, ex)
	a = m.M
	goto hP
hQ:
	jP = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jP {
		goto o
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jQ
	if jQ != 0 {
		goto o
	}
	Fn2144(m, ck)
	a = m.M
	goto o
hY:
	Fn8570(m, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	cm = Fn4125(m)
	a = m.M
	if cm == 0 {
		goto hZ
	}
	ub = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	uc = *(*int32)(unsafe.Add(a, _consts[2]))
	if uc == 2 {
		goto h0
	}
	Fn8564(m, a0+47)
	a = m.M
h0:
	ud = *(*int32)(unsafe.Add(a, _consts[3]))
	if ub == ud {
		goto hY
	}
	Fn8565(m, a0+8, cm)
	a = m.M
h1:
	cn = a0 + 8
	yH = *(*int64)(unsafe.Add(a, uint32(cn)+24))
	*(*int64)(unsafe.Add(a, uint32(aZ)+32)) = yH
	yI = *(*int64)(unsafe.Add(a, uint32(cn)+16))
	*(*int64)(unsafe.Add(a, uint32(aZ)+24)) = yI
	yJ = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = yK
	jW = 1
	goto cR
hZ:
	Fn8566(m, a0+8)
	a = m.M
	goto h1
cS:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+292))
	an = b + 296
	eB = 0
h2:
	ae = b + 288
	j5 = 0
	uh = m.G0
	A = uh - 96
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j5
	j6 = Fn597(m, ax, A+8)
	a = m.M
	if j6 < j5 {
		goto h3
	}
	if j6 != 0 {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 2
bM:
	m.G0 = A + 96
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if j7 == 2 {
		goto h5
	}
	un = *(*int32)(unsafe.Add(a, uint32(b)+292))
	yY = *(*int64)(unsafe.Add(a, uint32(an)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = yY
	yZ = *(*int64)(unsafe.Add(a, uint32(an)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = yZ
	y0 = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y0
	y1 = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y1
	if j7&1 == 0 {
		goto h6
	}
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y3
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y5
	Fn8999(m, b+128, b+288)
	a = m.M
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	uo = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uo
	*(*int64)(unsafe.Add(a, uint32(l0))) = y6
aa:
	kk = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kk {
		goto bN
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kl
	if kl != 0 {
		goto bN
	}
	Fn2144(m, ax)
	a = m.M
bN:
	bf = b + 32
	cy = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if cy == 0 {
		goto ab
	}
	km = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < km {
		goto ab
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kn
	if kn != 0 {
		goto ab
	}
	Fn2144(m, cy)
	a = m.M
ab:
	cz = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	if cz == 0 {
		goto ac
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ko {
		goto ac
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kp
	if kp != 0 {
		goto ac
	}
	Fn2144(m, cz)
	a = m.M
ac:
	ux = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if ux == 0 {
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(bf)+28))
	cB = *(*int32)(unsafe.Add(a, uint32(bf)+24))
	if cB == 0 {
		goto ad
	}
	kq = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < kq {
		goto ad
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = kr
	if kr != 0 {
		goto ad
	}
	Fn2144(m, cB)
	a = m.M
ad:
	if cA == 0 {
		goto p
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ks {
		goto p
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = kt
	if kt != 0 {
		goto p
	}
	Fn2144(m, cA)
	a = m.M
p:
	goto a
bO:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1
	ct = A + 56
	yQ = *(*int64)(unsafe.Add(a, uint32(ct)))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = yQ
	yR = *(*int64)(unsafe.Add(a, uint32(A)+12))
	*(*int64)(unsafe.Add(a, uint32(ae)+4)) = yR
	yS = *(*int64)(unsafe.Add(a, uint32(ct)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(A)+20))
	*(*int64)(unsafe.Add(a, uint32(ae)+12)) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(ct)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = yU
	yV = *(*int64)(unsafe.Add(a, uint32(A)+28))
	*(*int64)(unsafe.Add(a, uint32(ae)+20)) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(ct)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = yW
	yX = *(*int64)(unsafe.Add(a, uint32(A)+36))
	*(*int64)(unsafe.Add(a, uint32(ae)+28)) = yX
	um = *(*int32)(unsafe.Add(a, uint32(A)+44))
	*(*int32)(unsafe.Add(a, uint32(ae)+36)) = um
	goto bM
h7:
	Fn8566(m, A+56)
	a = m.M
	goto bO
h8:
	Fn8565(m, A+56, cs)
	a = m.M
	goto bO
h4:
	ul = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ul
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	goto bM
h3:
	cs = Fn4125(m)
	a = m.M
	if cs == 0 {
		goto h7
	}
	ui = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	uj = *(*int32)(unsafe.Add(a, _consts[2]))
	if uj == 2 {
		goto h9
	}
	Fn8564(m, A+95)
	a = m.M
h9:
	uk = *(*int32)(unsafe.Add(a, _consts[3]))
	if ui != uk {
		goto h8
	}
	Fn8570(m, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ku = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < ku {
		goto bQ
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = kv
	if kv != 0 {
		goto bQ
	}
	Fn2144(m, eD)
	a = m.M
bQ:
	eB = eB + 1
	goto h2
ia:
	Fn8743(m, b+288)
	a = m.M
	goto bP
h6:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = un
	Fn8790(m, b+288, b+32, eB)
	a = m.M
	uq = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if uq != 1 {
		goto ib
	}
	y8 = *(*int64)(unsafe.Add(a, uint32(an)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y8
	y9 = *(*int64)(unsafe.Add(a, uint32(an)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y9
	za = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = za
	zb = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = zb
	Fn8999(m, b+112, b+128)
	a = m.M
	zc = *(*int64)(unsafe.Add(a, uint32(b)+112))
	ur = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ur
	*(*int64)(unsafe.Add(a, uint32(l0))) = zc
ic:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ki = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < ki {
		goto aa
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = kj
	if kj != 0 {
		goto aa
	}
	Fn2144(m, eC)
	a = m.M
	goto aa
h5:
	j8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < j8 {
		goto bR
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = j9
	if j9 != 0 {
		goto bR
	}
	Fn2144(m, ax)
	a = m.M
bR:
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y7
	Fn9079(m, l0, b+288)
	a = m.M
	be = b + 32
	cu = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if cu == 0 {
		goto ae
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ka {
		goto ae
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kb
	if kb != 0 {
		goto ae
	}
	Fn2144(m, cu)
	a = m.M
ae:
	cv = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if cv == 0 {
		goto af
	}
	kc = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kc {
		goto af
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kd
	if kd != 0 {
		goto af
	}
	Fn2144(m, cv)
	a = m.M
af:
	up = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if up == 0 {
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(be)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(be)+24))
	if cx == 0 {
		goto ag
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ke {
		goto ag
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kf
	if kf != 0 {
		goto ag
	}
	Fn2144(m, cx)
	a = m.M
ag:
	if cw == 0 {
		goto q
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < kg {
		goto q
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kh
	if kh != 0 {
		goto q
	}
	Fn2144(m, cw)
	a = m.M
q:
	goto a
ib:
	us = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if us != 1 {
		goto bP
	}
	ut = *(*int32)(unsafe.Add(a, uint32(b)+296))
	zd = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	uu = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = uu
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = ut
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = zd
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 244
	Fn9600(m, b+128, b+232, b+112)
	a = m.M
	uv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if uv == -1 {
		goto ia
	}
	uw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uw
	ze = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ze
	Fn8743(m, b+288)
	a = m.M
	goto ic
id:
	Fn8570(m, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	cC = Fn4125(m)
	a = m.M
	if cC == 0 {
		goto ie
	}
	uz = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	uA = *(*int32)(unsafe.Add(a, _consts[2]))
	if uA == 2 {
		goto ig
	}
	Fn8564(m, a2+47)
	a = m.M
ig:
	uB = *(*int32)(unsafe.Add(a, _consts[3]))
	if uz == uB {
		goto id
	}
	Fn8565(m, a2+8, cC)
	a = m.M
ih:
	cD = a2 + 8
	zj = *(*int64)(unsafe.Add(a, uint32(cD)+24))
	*(*int64)(unsafe.Add(a, uint32(a1)+32)) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(cD)+16))
	*(*int64)(unsafe.Add(a, uint32(a1)+24)) = zk
	zl = *(*int64)(unsafe.Add(a, uint32(cD)+8))
	*(*int64)(unsafe.Add(a, uint32(a1)+16)) = zl
	zm = *(*int64)(unsafe.Add(a, uint32(cD)))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = zm
	kA = 1
	goto cN
ie:
	Fn8566(m, a2+8)
	a = m.M
	goto ih
cO:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ao = b + 296
	eE = 0
ii:
	af = b + 288
	kJ = 0
	uF = m.G0
	B = uF - 96
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = kJ
	kK = Fn597(m, ay, B+8)
	a = m.M
	if kK < kJ {
		goto ij
	}
	if kK != 0 {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 2
bS:
	m.G0 = B + 96
	kL = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if kL == 2 {
		goto il
	}
	uL = *(*int32)(unsafe.Add(a, uint32(b)+292))
	zA = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = zA
	zB = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = zB
	zC = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = zC
	zD = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = zD
	if kL&1 == 0 {
		goto im
	}
	zE = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = zF
	zG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = zG
	zH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = zH
	Fn8999(m, b+128, b+288)
	a = m.M
	zI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	uM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uM
	*(*int64)(unsafe.Add(a, uint32(l0))) = zI
ah:
	kY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kY {
		goto bT
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kZ
	if kZ != 0 {
		goto bT
	}
	Fn2144(m, ay)
	a = m.M
bT:
	bi = b + 32
	cO = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if cO == 0 {
		goto ai
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < k0 {
		goto ai
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = k1
	if k1 != 0 {
		goto ai
	}
	Fn2144(m, cO)
	a = m.M
ai:
	cP = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	if cP == 0 {
		goto aj
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < k2 {
		goto aj
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = k3
	if k3 != 0 {
		goto aj
	}
	Fn2144(m, cP)
	a = m.M
aj:
	uV = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	if uV == 0 {
		goto r
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(bi)+24))
	if cR == 0 {
		goto ak
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < k4 {
		goto ak
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = k5
	if k5 != 0 {
		goto ak
	}
	Fn2144(m, cR)
	a = m.M
ak:
	if cQ == 0 {
		goto r
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < k6 {
		goto r
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = k7
	if k7 != 0 {
		goto r
	}
	Fn2144(m, cQ)
	a = m.M
r:
	goto a
bU:
	*(*int32)(unsafe.Add(a, uint32(af))) = 1
	cJ = B + 56
	zs = *(*int64)(unsafe.Add(a, uint32(cJ)))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = zs
	zt = *(*int64)(unsafe.Add(a, uint32(B)+12))
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = zt
	zu = *(*int64)(unsafe.Add(a, uint32(cJ)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = zu
	zv = *(*int64)(unsafe.Add(a, uint32(B)+20))
	*(*int64)(unsafe.Add(a, uint32(af)+12)) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(cJ)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = zw
	zx = *(*int64)(unsafe.Add(a, uint32(B)+28))
	*(*int64)(unsafe.Add(a, uint32(af)+20)) = zx
	zy = *(*int64)(unsafe.Add(a, uint32(cJ)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = zy
	zz = *(*int64)(unsafe.Add(a, uint32(B)+36))
	*(*int64)(unsafe.Add(a, uint32(af)+28)) = zz
	uK = *(*int32)(unsafe.Add(a, uint32(B)+44))
	*(*int32)(unsafe.Add(a, uint32(af)+36)) = uK
	goto bS
in:
	Fn8566(m, B+56)
	a = m.M
	goto bU
io:
	Fn8565(m, B+56, cI)
	a = m.M
	goto bU
ik:
	uJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = uJ
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	goto bS
ij:
	cI = Fn4125(m)
	a = m.M
	if cI == 0 {
		goto in
	}
	uG = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	uH = *(*int32)(unsafe.Add(a, _consts[2]))
	if uH == 2 {
		goto ip
	}
	Fn8564(m, B+95)
	a = m.M
ip:
	uI = *(*int32)(unsafe.Add(a, _consts[3]))
	if uG != uI {
		goto io
	}
	Fn8570(m, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	k8 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < k8 {
		goto bW
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = k9
	if k9 != 0 {
		goto bW
	}
	Fn2144(m, eG)
	a = m.M
bW:
	eE = eE + 1
	goto ii
iq:
	Fn8743(m, b+288)
	a = m.M
	goto bV
im:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = uL
	Fn8790(m, b+288, b+32, eE)
	a = m.M
	uO = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if uO != 1 {
		goto ir
	}
	zK = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = zK
	zL = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = zL
	zM = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = zM
	zN = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = zN
	Fn8999(m, b+112, b+128)
	a = m.M
	zO = *(*int64)(unsafe.Add(a, uint32(b)+112))
	uP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uP
	*(*int64)(unsafe.Add(a, uint32(l0))) = zO
is:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	kW = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < kW {
		goto ah
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = kX
	if kX != 0 {
		goto ah
	}
	Fn2144(m, eF)
	a = m.M
	goto ah
il:
	kM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kM {
		goto bX
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kN
	if kN != 0 {
		goto bX
	}
	Fn2144(m, ay)
	a = m.M
bX:
	zJ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = zJ
	Fn9079(m, l0, b+288)
	a = m.M
	bh = b + 32
	cK = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if cK == 0 {
		goto al
	}
	kO = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < kO {
		goto al
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = kP
	if kP != 0 {
		goto al
	}
	Fn2144(m, cK)
	a = m.M
al:
	cL = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	if cL == 0 {
		goto am
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kQ {
		goto am
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kR
	if kR != 0 {
		goto am
	}
	Fn2144(m, cL)
	a = m.M
am:
	uN = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	if uN == 0 {
		goto s
	}
	cM = *(*int32)(unsafe.Add(a, uint32(bh)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(bh)+24))
	if cN == 0 {
		goto an
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kS {
		goto an
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = kT
	if kT != 0 {
		goto an
	}
	Fn2144(m, cN)
	a = m.M
an:
	if cM == 0 {
		goto s
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kU {
		goto s
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kV
	if kV != 0 {
		goto s
	}
	Fn2144(m, cM)
	a = m.M
s:
	goto a
ir:
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if uQ != 1 {
		goto bV
	}
	uR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	zP = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	uS = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = uS
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = uR
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = zP
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 244
	Fn9600(m, b+128, b+232, b+112)
	a = m.M
	uT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if uT == -1 {
		goto iq
	}
	uU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uU
	zQ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = zQ
	Fn8743(m, b+288)
	a = m.M
	goto is
aB:
	if 1073741823 < eN {
		goto bY
	}
	lu = eN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = lu
	if lu != 0 {
		goto bY
	}
	Fn2144(m, I)
	a = m.M
bY:
	zY = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = zY
	Fn9079(m, l0, b+288)
	a = m.M
	bk = b + 64
	cX = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if cX == 0 {
		goto ao
	}
	lv = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lv {
		goto ao
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = lw
	if lw != 0 {
		goto ao
	}
	Fn2144(m, cX)
	a = m.M
ao:
	cY = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if cY == 0 {
		goto ap
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < lx {
		goto ap
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = ly
	if ly != 0 {
		goto ap
	}
	Fn2144(m, cY)
	a = m.M
ap:
	u5 = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if u5 == 0 {
		goto t
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bk)+28))
	c0 = *(*int32)(unsafe.Add(a, uint32(bk)+24))
	if c0 == 0 {
		goto aq
	}
	lz = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < lz {
		goto aq
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = lA
	if lA != 0 {
		goto aq
	}
	Fn2144(m, c0)
	a = m.M
aq:
	if cZ == 0 {
		goto t
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < lB {
		goto t
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lC
	if lC != 0 {
		goto t
	}
	Fn2144(m, cZ)
	a = m.M
t:
	goto a
it:
	u4 = *(*int32)(unsafe.Add(a, uint32(I)))
	eN = u4
	goto aB
bZ:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	lr = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < lr {
		goto b0
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = ls
	if ls != 0 {
		goto b0
	}
	Fn2144(m, eM)
	a = m.M
b0:
	lt = eI + 1
	if ld != lt {
		eI = lt
		eJ = eJ + 4
		goto cI
	}
	goto it
iu:
	Fn8743(m, b+288)
	a = m.M
	goto bZ
cK:
	uY = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if uY != 1 {
		goto bZ
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	zW = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = u0
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = uZ
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = zW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 232
	Fn9600(m, b+128, b+112, b+32)
	a = m.M
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if u1 == -1 {
		goto iu
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u2
	zX = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = zX
	Fn8743(m, b+288)
	a = m.M
	goto cL
ax:
	if 1073741823 < eV {
		goto b1
	}
	lZ = eV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lZ
	if lZ != 0 {
		goto b1
	}
	Fn2144(m, D)
	a = m.M
b1:
	z6 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = z6
	Fn9079(m, l0, b+288)
	a = m.M
	bm = b + 64
	c6 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	if c6 == 0 {
		goto ar
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < l5 {
		goto ar
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = l6
	if l6 != 0 {
		goto ar
	}
	Fn2144(m, c6)
	a = m.M
ar:
	c7 = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	if c7 == 0 {
		goto as
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < l7 {
		goto as
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = l8
	if l8 != 0 {
		goto as
	}
	Fn2144(m, c7)
	a = m.M
as:
	vg = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	if vg == 0 {
		goto u
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	c9 = *(*int32)(unsafe.Add(a, uint32(bm)+24))
	if c9 == 0 {
		goto at
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < l9 {
		goto at
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ma
	if ma != 0 {
		goto at
	}
	Fn2144(m, c9)
	a = m.M
at:
	if c8 == 0 {
		goto u
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < mb {
		goto u
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = mc
	if mc != 0 {
		goto u
	}
	Fn2144(m, c8)
	a = m.M
u:
	goto a
iv:
	vf = *(*int32)(unsafe.Add(a, uint32(D)))
	eV = vf
	goto ax
b2:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+232))
	lU = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < lU {
		goto b3
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = lV
	if lV != 0 {
		goto b3
	}
	Fn2144(m, eU)
	a = m.M
b3:
	lW = eR + 1
	lX = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(eP) < uint32(lX) {
		goto iw
	}
	lY = lX
ix:
	if uint32(lW) < uint32(lY) {
		eQ = eQ + 4
		eR = lW
		goto cD
	}
	goto iv
iy:
	Fn8743(m, b+288)
	a = m.M
	goto b2
cF:
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if u9 != 1 {
		goto b2
	}
	va = *(*int32)(unsafe.Add(a, uint32(b)+296))
	z4 = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	vb = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = vb
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = va
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 232
	Fn9600(m, b+128, b+112, b+32)
	a = m.M
	vc = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if vc == -1 {
		goto iy
	}
	vd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vd
	z5 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z5
	Fn8743(m, b+288)
	a = m.M
	goto cG
iw:
	lY = eP
	goto ix
cx:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
}
func Fn9606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var pm, b, pn, dS, gS, gT, po, au, dT, gU, gV, pp, gW, gX, dU, dV int32
	var pq, pr, ps, pt, pu, dW, pv, gY, gZ, g0, g1, pw, dX, bJ, px, py int32
	var pz, g2, pA, pB, g3, pC, dY, pD, pE, g4, g5, pF, d, pG, pH, pI int32
	var pJ, g6, g7, pK, bK, pL, pM, g8, g9, pN, e, pO, pP, pQ, pR, ha int32
	var hb, pS, hc, dZ, hd, d0, d1, he, hf, hg, d2, hh, pT, hi, d3, d4 int32
	var hj, hk, pU, f, pV, pW, pX, pY, hl, hm, pZ, C, p0, p1, hn, ho int32
	var p2, g, p3, p4, p5, p6, hp, hq, p7, I, p8, p9, hr, hs, qa, h int32
	var qb, qc, qd, qe, ht, hu, qf, V, d5, hv, d6, d7, hw, hx, hy, d8 int32
	var hz, qg, hA, d9, ea, hB, hC, qh, i, qi, qj, qk, ql, hD, hE, qm int32
	var W, eb, hF, ec, ed, hG, hH, hI, ee, hJ, qn, hK, ef, eg, hL, hM int32
	var qo, j, qp, qq, qr, qs, hN, hO, qt, hP, eh, qu, qv, hQ, bL, qw int32
	var qx, qy, qz, aL, hR, hS, qA, qB, qC, qD, bM, hT, qE, hU, D, qF int32
	var ag, qG, qH, hV, hW, qI, k, qJ, qK, qL, qM, hX, hY, qN, O, ei int32
	var hZ, ej, ek, h0, h1, h2, el, h3, qO, h4, em, en, h5, aM, h6, bN int32
	var h7, h8, eo, qP, qQ, X, qR, h9, qS, qT, J, ia, ib, qU, ic, qV int32
	var id, qW, ie, qX, ig, qY, qZ, ih, aN, ii, q0, l, q1, q2, q3, q4 int32
	var ij, ik, q5, il, q6, q7, E, q8, q9, aO, im, ra, n, rb, rc, rd int32
	var re, in, io, rf, ip, rg, rh, F, ri, rj, aP, iq, rk, o, rl, rm int32
	var rn, ro, ir, is, rp, it, rq, rr, G, rs, rt, aQ, iu, ru, p, rv int32
	var rw, rx, ry, iv, iw, rz, rA, bp, ep, rB, aR, rC, ix, rD, rE, rF int32
	var rG, iy, iz, aS, rH, aT, rI, P, iA, iB, bO, rJ, iC, iD, iE, iF int32
	var bP, rK, iG, rL, rM, rN, rO, rP, iH, rQ, rR, av, iI, iJ, rS, rT int32
	var rU, rV, iK, rW, rX, B, rY, eq, bQ, rZ, r0, r1, aU, bR, iL, r2 int32
	var r3, iM, aV, iN, bS, iO, iP, iQ, aW, r4, w, r5, r6, r7, iR, iS int32
	var r8, r9, iT, iU, iV, iW, sa, sb, sc, iX, sd, se, aw, iY, iZ, sf int32
	var sg, sh, si, i0, sj, sk, bq, sl, er, bT, sm, sn, so, es, sp, i1 int32
	var sq, Y, sr, i2, ss, st, K, i3, i4, su, i5, sv, i6, sw, i7, sx int32
	var i8, sy, sz, i9, aX, ja, sA, q, sB, sC, sD, sE, jb, jc, sF, sG int32
	var sH, sI, jd, sJ, sK, ax, je, jf, sL, sM, sN, sO, jg, sP, sQ, br int32
	var sR, et, bU, sS, sT, sU, aY, bV, jh, bs, sV, s, bt, ji, jj, sW int32
	var sX, sY, sZ, s0, jk, jl, jm, jn, s1, s2, bW, eu, jo, ev, ew, jp int32
	var jq, jr, ex, js, s3, jt, ey, ez, ju, jv, s4, r, s5, s6, s7, s8 int32
	var jw, jx, s9, ta, ay, tb, tc, td, te, t, tf, tg, th, jy, ti, eA int32
	var jz, aZ, tj, bX, jA, tk, bY, tl, eB, jB, tm, tn, to, tp, tq, eC int32
	var jC, tr, eD, ts, jD, tt, tu, tv, tw, eE, jE, tx, eF, ty, jF, az int32
	var eG, tz, bZ, tA, bu, b0, tB, tC, tD, bv, tE, jG, tF, eH, jH, tG int32
	var eI, tH, jI, jJ, tI, eJ, b1, tJ, tK, tL, tM, tN, tO, tP, tQ, tR int32
	var tS, tT, tU, eK, tV, jK, tW, tX, tY, tZ, t0, b2, jL, t1, eL, eM int32
	var t2, eN, jM, b3, jN, t3, t4, eO, t5, t6, eP, jO, t7, jP, t8, jQ int32
	var b4, b5, jR, b6, jS, t9, eQ, eR, ua, eS, jT, b7, jU, ub, uc, eT int32
	var ud, ue, eU, jV, uf, jW, ug, jX, b8, b9, jY, ca, uh, ui, eV, eW int32
	var uj, eX, jZ, cb, j0, uk, ul, eY, um, un, eZ, j1, uo, j2, up, j3 int32
	var j4, uq, L, ah, cc, ur, us, ut, cd, j5, j6, Z, j7, uu, x, j8 int32
	var ce, uv, uw, ux, uy, cf, uz, uA, uB, Q, j9, ka, e0, uC, uD, a0 int32
	var uE, e1, e2, uF, e3, uG, uH, uI, cg, ai, uJ, ch, uK, aA, uL, uM int32
	var e4, e5, uN, e6, uO, uP, uQ, uR, uS, kb, e7, uT, a1, kc, uU, kd int32
	var uV, ke, kf, kg, uW, uX, uY, uZ, u0, e8, kh, ki, kj, kk, e9, kl int32
	var km, ci, u1, u2, fa, fb, u3, fc, kn, cj, ko, u4, u5, fd, u6, u7 int32
	var fe, kp, u8, kq, u9, kr, va, N, ks, aj, ck, vb, vc, vd, cl, kt int32
	var ku, aa, kv, ve, y, kw, cm, vf, vg, vh, vi, cn, vj, vk, vl, R int32
	var kx, ky, ff, vm, vn, a2, vo, fg, fh, vp, fi, vq, vr, vs, co, ak int32
	var vt, cp, vu, aB, vv, vw, fj, fk, vx, fl, vy, vz, vA, vB, vC, kz int32
	var fm, vD, a3, kA, vE, kB, vF, kC, kD, kE, vG, vH, vI, vJ, vK, fn int32
	var kF, kG, kH, kI, fo, kJ, kK, a4, cq, kL, vL, cr, vM, fp, fq, vN int32
	var fr, kM, cs, kN, vO, vP, fs, vQ, vR, ft, kO, vS, kP, vT, kQ, ct int32
	var cu, kR, kS, kT, fu, vU, vV, vW, kU, fv, vX, vY, al, vZ, a5, fw int32
	var cv, v0, v1, v2, cw, kV, v3, kW, v4, kX, v5, v6, v7, kY, fx, v8 int32
	var fy, cx, v9, aC, fz, kZ, k0, wa, k1, k2, fA, fB, wb, wc, wd, we int32
	var wf, fC, wg, wh, wi, wj, wk, wl, cy, wm, wn, wo, wp, k3, wq, fD int32
	var wr, ws, ab, k4, ac, k5, wt, fE, k6, k7, k8, ad, wu, fF, cz, wv int32
	var aD, fG, k9, la, ww, lb, lc, fH, fI, wx, wy, wz, wA, wB, fJ, wC int32
	var wD, wE, wF, ld, wG, le, cA, cB, wH, lf, lg, wI, u, wJ, wK, wL int32
	var lh, wM, H, wN, wO, fK, fL, wP, fM, wQ, wR, wS, wT, wU, fN, fO int32
	var wV, fP, wW, wX, wY, wZ, w0, w1, cC, cD, li, lj, lk, ll, lm, ln int32
	var lo, lp, fQ, lq, lr, w2, w3, cE, cF, ls, lt, lu, lv, lw, lx, ly int32
	var lz, w4, lA, w5, w6, am, w7, w8, w9, xa, xb, xc, xd, xe, xf, xg int32
	var xh, a6, cG, lB, xi, cH, xj, cI, lC, xk, a7, lD, xl, lE, xm, lF int32
	var lG, lH, lI, lJ, cJ, xn, fR, fS, xo, fT, lK, xp, xq, xr, lL, cK int32
	var cL, lM, xs, xt, lN, xu, lO, xv, c, xw, xx, xy, xz, lP, fU, a8 int32
	var cM, lQ, xA, xB, bw, xC, xD, v, bx, lR, lS, xE, xF, xG, xH, xI int32
	var lT, lU, xJ, xK, lV, a9, xL, xM, ba, lW, cN, xN, xO, xP, cO, lX int32
	var xQ, xR, cP, cQ, xS, cR, lY, xT, bb, lZ, xU, l5, xV, l6, l7, l8 int32
	var l9, ma, xW, xX, bc, mb, mc, cS, md, fV, me, aE, cT, fW, xY, cU int32
	var mf, mg, mh, mi, fX, xZ, cV, x0, x1, x2, x3, x4, mj, x5, x6, S int32
	var x7, T, x8, U, x9, an, ya, yb, mk, fY, bd, yc, be, ml, cW, yd int32
	var ye, yf, cX, mm, yg, yh, by, cY, mn, mo, cZ, mp, mq, yi, c0, c1 int32
	var mr, ms, mt, mu, aF, ao, fZ, ae, mv, yj, z, mw, c2, yk, yl, ym int32
	var yn, c3, yo, mx, yp, yq, my, mz, f0, yr, ys, bf, yt, f1, f2, yu int32
	var f3, yv, yw, bz, c4, mA, mB, c5, mC, mD, yx, c6, c7, mE, mF, mG int32
	var mH, yy, yz, yA, yB, yC, c8, ap, yD, c9, yE, aG, yF, yG, f4, f5 int32
	var yH, f6, yI, yJ, yK, yL, yM, mI, f7, yN, bg, mJ, yO, mK, yP, mL int32
	var mM, mN, yQ, yR, yS, yT, yU, f8, mO, mP, mQ, mR, bA, da, mS, mT int32
	var db, mU, mV, yV, dc, dd, mW, mX, mY, mZ, f9, m0, m1, m2, m3, m4 int32
	var bh, yW, bi, m5, de, yX, yY, yZ, df, m6, y0, y1, bB, dg, m7, m8 int32
	var dh, m9, na, y2, di, dj, nb, nc, nd, ne, aH, aq, ga, af, nf, y3 int32
	var A, ng, dk, y4, y5, y6, y7, dl, y8, nh, y9, za, ni, nj, gb, zb int32
	var zc, bj, zd, gc, gd, ze, ge, zf, zg, bC, dm, nk, nl, dn, nm, nn int32
	var zh, do, dp, no, np, nq, nr, zi, zj, zk, zl, zm, dq, ar, zn, dr int32
	var zo, aI, zp, zq, gf, gg, zr, gh, zs, zt, zu, zv, zw, ns, gi, zx int32
	var bk, nt, zy, nu, zz, nv, nw, nx, zA, zB, zC, zD, zE, gj, ny, nz int32
	var nA, nB, bD, ds, nC, nD, dt, nE, nF, zF, du, dv, nG, nH, nI, nJ int32
	var gk, nK, nL, nM, gl, nN, nO, nP, dw, gm, gn, gp, nQ, zG, zH, zI int32
	var zJ, zK, dx, as, zL, dy, zM, aJ, zN, zO, gq, gr, zP, gs, zQ, zR int32
	var zS, zT, zU, nR, gt, zV, bl, nS, zW, nT, zX, nU, nV, nW, zY, zZ int32
	var z0, z1, z2, gu, nX, nY, nZ, n0, bE, dz, n1, n2, dA, n3, n4, z3 int32
	var dB, dC, n5, n6, n7, n8, gv, n9, oa, ob, z4, gw, oc, gx, z5, z6 int32
	var bm, z7, gy, gz, z8, gA, z9, Aa, bF, dD, od, oe, dE, of, og, Ab int32
	var dF, dG, oh, oi, oj, ok, ol, gB, om, on, gC, dH, oo, gD, gE, Ac int32
	var gF, op, Ad, Ae, Af, Ag, Ah, dI, at, Ai, dJ, Aj, aK, Ak, Al, gG int32
	var gH, Am, gI, An, Ao, Ap, Aq, Ar, oq, gJ, As, bn, or, At, os, Au int32
	var ot, ou, ov, Av, Aw, Ax, Ay, Az, gK, ow, ox, oy, oz, bG, dK, oA int32
	var oB, dL, oC, oD, AA, dM, dN, oE, oF, oG, oH, gL, oI, oJ, oK, oL int32
	var oM, AB, gM, oN, gN, AC, AD, bo, AE, gO, gP, AF, gQ, AG, AH, bH int32
	var dO, oO, oP, dP, oQ, oR, AI, dQ, dR, oS, oT, oU, oV, AJ, AK, AL int32
	var oW, oX, AM, AN int32
	var AO, AP, AQ, AR, AS, AT, AU, AV, AW, AX, AY, AZ, A0, A1, A2, A3 int64
	var A4, A5, A6, A7, A8, A9, Ba, Bb, Bc, Bd, Be, Bf, Bg, Bh, oY, Bi int64
	var Bj, Bk, Bl, Bm, Bn, Bo, Bp, Bq, Br, Bs, Bt, Bu, Bv, Bw, Bx, By int64
	var Bz, BA, BB, BC, BD, BE, BF, BG, BH, BI, BJ, BK, BL, BM, BN, BO int64
	var BP, BQ, oZ, BR, BS, BT, BU, BV, BW, BX, BY, BZ, B0, B1, o0, B2 int64
	var B3, B4, B5, B6, B7, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, o1, Ch int64
	var Ci, Cj, Ck, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs, Ct, Cu, Cv, Cw, Cx int64
	var Cy, o2, Cz, CA, CB, CC, CD, o3, o4, o5, CE, CF, CG, CH, CI, CJ int64
	var CK, CL, CM, CN, CO, CP, CQ, CR, CS, CT, o6, CU, CV, o7, CW, CX int64
	var CY, CZ, C0, C1, C2, C3, C4, C5, C6, C7, C8, C9, Da, Db, o8, Dc int64
	var Dd, De, o9, pa, Df, Dg, Dh, Di, Dj, Dk, Dl, Dm, Dn, pb, Do, Dp int64
	var Dq, Dr, Ds, Dt, Du, Dv, Dw, Dx, Dy, Dz, DA, DB, DC, pc, pd, pe int64
	var DD, DE, DF, DG, DH, DI, DJ, DK, DL, DM, DN, DO, DP, DQ, DR, DS int64
	var DT, pf, DU, pg, DV, DW, DX, DY, ph, DZ, D0, D1, D2, pi, D3, D4 int64
	var D5, D6, D7, D8, D9, Ea, Eb, Ec, Ed, Ee, Ef, Eg, Eh, Ei, Ej, Ek int64
	var El, Em, En, Eo, Ep, Eq, Er, Es, Et, Eu, Ev, Ew, Ex, Ey, Ez, EA int64
	var EB, EC, ED, EE, EF, EG, EH, EI, EJ, pj, EK, EL, EM, EN, EO, EP int64
	var EQ, ER, ES, ET, EU, EV, EW, EX, EY, EZ, E0, E1, E2, E3, E4, E5 int64
	var E6, E7, E8, E9, Fa, Fb, Fc, Fd, Fe, Ff, Fg, Fh, Fi, Fj, Fk, Fl int64
	var Fm, Fn, Fo, Fp, Fq, Fr, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA, FB int64
	var FC, FD, FE, FF, FG, FH, FI, FJ, FK, FL, FM, FN, FO, FP, FQ int64
	var pk, FR, bI, pl, FS, gR, FT float64
	_, _, _, _, _ = rN, sa, sG, tt, wn
	pm = m.G0
	b = pm - 336
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1, 2:
		goto ca
	case 3:
		goto cb
	case 4, 5:
		goto cc
	case 6, 7:
		goto cd
	case 8, 9:
		goto ce
	case 10:
		goto cf
	case 11:
		goto cg
	case 12:
		goto ch
	case 13:
		goto ci
	case 14:
		goto cj
	case 15:
		goto ck
	case 16:
		goto cl
	case 17, 20:
		goto cm
	case 18:
		goto cn
	case 19:
		goto co
	case 21:
		goto cp
	case 22:
		goto cq
	case 23:
		goto cr
	case 24:
		goto cs
	case 25, 26, 31, 35, 36, 37, 38:
		goto ct
	case 27:
		goto cu
	case 28:
		goto cv
	case 29:
		goto cw
	case 30:
		goto cx
	case 32:
		goto cy
	case 33:
		goto cz
	case 34:
		goto cA
	case 39:
		goto cB
	}
	pn = *(*int32)(unsafe.Add(a, uint32(l3)))
	dS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(pn-dS) {
		dW = dS
		goto at
	}
	gS = 4
	gT = 1
	po = m.G0
	au = po - 16
	m.G0 = au
	dT = gS + dS
	if uint32(gS) <= uint32(dT) {
		goto cC
	}
	gU = 0
	Fn8633(m, gU, gU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 336
	return
b:
	AM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if AM == -1 {
		goto cD
	}
	AN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = AN
	FQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = FQ
	goto a
au:
	Fn2144(m, B)
	a = m.M
	goto b
cE:
	FM = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = FM
	FN = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = FN
	FO = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = FO
	FP = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = FP
	Fn9002(m, b+72, b+136)
	a = m.M
	oW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < oW {
		goto b
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = oX
	if oX != 0 {
		goto b
	}
	goto au
cF:
	FH = *(*int64)(unsafe.Add(a, uint32(ay)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = FH
	FI = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = FI
	FJ = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = FJ
	FK = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = FK
	Fn8999(m, b+72, b+136)
	a = m.M
	AL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = AL
	FL = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = FL
	goto a
cG:
	FC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = FC
	FD = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = FD
	FE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = FE
	FF = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = FF
	Fn8999(m, b+72, b+136)
	a = m.M
	AK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = AK
	FG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = FG
	goto a
cH:
	Fy = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Fy
	Fz = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Fz
	FA = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = FA
	FB = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = FB
	Fn8999(m, b+72, b+136)
	a = m.M
	AJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	FT = *(*float64)(unsafe.Add(a, uint32(b)+76))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = FT
	*(*int32)(unsafe.Add(a, uint32(l0))) = AJ
	goto a
u:
	if b4 == 0 {
		goto av
	}
	ol = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ol {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = ol + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 335
	gB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gB {
		on = gB
		goto cI
	}
	om = gB + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = om
	on = om
cI:
	gC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if gC == 0 {
		gM = on
		goto aw
	}
	dH = b + 296
	oo = 0
	gD = oo
	gE = oo
cJ:
	Ac = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(Ac+gD)))
	op = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < op {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(gF))) = op + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gF
	Fn8790(m, b+288, b+72, gE)
	a = m.M
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if Ad != 1 {
		goto cL
	}
	Fq = *(*int64)(unsafe.Add(a, uint32(dH)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Fq
	Fr = *(*int64)(unsafe.Add(a, uint32(dH)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Fr
	Fs = *(*int64)(unsafe.Add(a, uint32(dH)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Fs
	Ft = *(*int64)(unsafe.Add(a, uint32(dH)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Ft
	Fn8999(m, b+40, b+136)
	a = m.M
	Fu = *(*int64)(unsafe.Add(a, uint32(b)+40))
	Ae = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = Fu
cM:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ow = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < ow {
		goto ax
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = ox
	if ox != 0 {
		goto ax
	}
	Fn2144(m, gK)
	a = m.M
ax:
	oy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < oy {
		goto ay
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = oz
	if oz != 0 {
		goto ay
	}
	Fn2144(m, C)
	a = m.M
ay:
	bG = b + 72
	dK = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	if dK == 0 {
		goto v
	}
	oA = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < oA {
		goto v
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = oB
	if oB != 0 {
		goto v
	}
	Fn2144(m, dK)
	a = m.M
v:
	dL = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	if dL == 0 {
		goto w
	}
	oC = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < oC {
		goto w
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = oD
	if oD != 0 {
		goto w
	}
	Fn2144(m, dL)
	a = m.M
w:
	AA = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	if AA == 0 {
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bG)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(bG)+24))
	if dN == 0 {
		goto x
	}
	oE = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < oE {
		goto x
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = oF
	if oF != 0 {
		goto x
	}
	Fn2144(m, dN)
	a = m.M
x:
	if dM == 0 {
		goto d
	}
	oG = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < oG {
		goto d
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = oH
	if oH != 0 {
		goto d
	}
	Fn2144(m, dM)
	a = m.M
d:
	goto a
y:
	if b8 == 0 {
		goto az
	}
	nM = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < nM {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = nM + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jS
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 335
	gl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gl {
		nO = gl
		goto cN
	}
	nN = gl + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = nN
	nO = nN
cN:
	nP = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if nP == 0 {
		gw = nO
		goto aA
	}
	dw = b + 296
	gm = 0
	gn = I + 16
cO:
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	nQ = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < nQ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = nQ + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gp
	Fn8790(m, b+288, b+72, gm)
	a = m.M
	zG = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if zG != 1 {
		goto cQ
	}
	Fi = *(*int64)(unsafe.Add(a, uint32(dw)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Fi
	Fj = *(*int64)(unsafe.Add(a, uint32(dw)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Fj
	Fk = *(*int64)(unsafe.Add(a, uint32(dw)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Fk
	Fl = *(*int64)(unsafe.Add(a, uint32(dw)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Fl
	Fn8999(m, b+40, b+136)
	a = m.M
	Fm = *(*int64)(unsafe.Add(a, uint32(b)+40))
	zH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = zH
	*(*int64)(unsafe.Add(a, uint32(l0))) = Fm
cR:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	nX = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < nX {
		goto aB
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = nY
	if nY != 0 {
		goto aB
	}
	Fn2144(m, gu)
	a = m.M
aB:
	nZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < nZ {
		goto aC
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = n0
	if n0 != 0 {
		goto aC
	}
	Fn2144(m, I)
	a = m.M
aC:
	bE = b + 72
	dz = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if dz == 0 {
		goto z
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < n1 {
		goto z
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = n2
	if n2 != 0 {
		goto z
	}
	Fn2144(m, dz)
	a = m.M
z:
	dA = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if dA == 0 {
		goto A
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < n3 {
		goto A
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = n4
	if n4 != 0 {
		goto A
	}
	Fn2144(m, dA)
	a = m.M
A:
	z3 = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	if z3 == 0 {
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bE)+28))
	dC = *(*int32)(unsafe.Add(a, uint32(bE)+24))
	if dC == 0 {
		goto B
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < n5 {
		goto B
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = n6
	if n6 != 0 {
		goto B
	}
	Fn2144(m, dC)
	a = m.M
B:
	if dB == 0 {
		goto e
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < n7 {
		goto e
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = n8
	if n8 != 0 {
		goto e
	}
	Fn2144(m, dB)
	a = m.M
e:
	goto a
C:
	if ct == 0 {
		goto aD
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < m3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = m3 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cu
	m4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 335
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bh = b + 288
	yW = m.G0
	bi = yW - 48
	m.G0 = bi
	m5 = Fn571(m, hP)
	a = m.M
	if m5 == m4 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = m5
	m6 = 0
cT:
	*(*int32)(unsafe.Add(a, uint32(bh))) = m6
	m.G0 = bi + 48
	y0 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if y0 != 1 {
		goto cU
	}
	EO = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = EO
	EP = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = EP
	EQ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = EQ
	ER = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ER
	Fn8999(m, b+72, b+136)
	a = m.M
	ES = *(*int64)(unsafe.Add(a, uint32(b)+72))
	y1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y1
	*(*int64)(unsafe.Add(a, uint32(l0))) = ES
	bB = b + 40
	dg = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if dg == 0 {
		goto D
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < m7 {
		goto D
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = m8
	if m8 != 0 {
		goto D
	}
	Fn2144(m, dg)
	a = m.M
D:
	dh = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if dh == 0 {
		goto E
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < m9 {
		goto E
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = na
	if na != 0 {
		goto E
	}
	Fn2144(m, dh)
	a = m.M
E:
	y2 = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	if y2 == 0 {
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(bB)+28))
	dj = *(*int32)(unsafe.Add(a, uint32(bB)+24))
	if dj == 0 {
		goto F
	}
	nb = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < nb {
		goto F
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = nc
	if nc != 0 {
		goto F
	}
	Fn2144(m, dj)
	a = m.M
F:
	if di == 0 {
		goto f
	}
	nd = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < nd {
		goto f
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = ne
	if ne != 0 {
		goto f
	}
	Fn2144(m, di)
	a = m.M
f:
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
cV:
	EG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = EG
	EH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = EH
	EI = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = EI
	EJ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = EJ
	Fn8999(m, b+72, b+136)
	a = m.M
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m2
	pj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = pj
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = m2
	*(*int64)(unsafe.Add(a, uint32(l0))) = pj
	goto a
H:
	if cK == 0 {
		goto aE
	}
	mk = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < mk {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = mk + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 335
	bd = b + 288
	yc = m.G0
	be = yc - 48
	m.G0 = be
	ml = Fn571(m, es)
	a = m.M
	if ml == fY {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ml
	mm = 0
cX:
	*(*int32)(unsafe.Add(a, uint32(bd))) = mm
	m.G0 = be + 48
	yg = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if yg != 1 {
		goto cY
	}
	Ec = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Ec
	Ed = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Ed
	Ee = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Ee
	Ef = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Ef
	Fn8999(m, b+72, b+136)
	a = m.M
	Eg = *(*int64)(unsafe.Add(a, uint32(b)+72))
	yh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = yh
	*(*int64)(unsafe.Add(a, uint32(l0))) = Eg
	by = b + 40
	cY = *(*int32)(unsafe.Add(a, uint32(by)+12))
	if cY == 0 {
		goto I
	}
	mn = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < mn {
		goto I
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = mo
	if mo != 0 {
		goto I
	}
	Fn2144(m, cY)
	a = m.M
I:
	cZ = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if cZ == 0 {
		goto J
	}
	mp = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < mp {
		goto J
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = mq
	if mq != 0 {
		goto J
	}
	Fn2144(m, cZ)
	a = m.M
J:
	yi = *(*int32)(unsafe.Add(a, uint32(by)+20))
	if yi == 0 {
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(by)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(by)+24))
	if c1 == 0 {
		goto K
	}
	mr = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < mr {
		goto K
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = ms
	if ms != 0 {
		goto K
	}
	Fn2144(m, c1)
	a = m.M
K:
	if c0 == 0 {
		goto g
	}
	mt = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < mt {
		goto g
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = mu
	if mu != 0 {
		goto g
	}
	Fn2144(m, c0)
	a = m.M
g:
	goto a
cZ:
	D3 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D3
	D4 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D4
	D5 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D5
	D6 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D6
	Fn8999(m, b+72, b+136)
	a = m.M
	D7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	yb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = yb
	*(*int64)(unsafe.Add(a, uint32(l0))) = D7
	goto a
c0:
	*(*int32)(unsafe.Add(a, uint32(cL))) = lM + 1
	goto H
c1:
	Fn8594(m, 19779544, 81, 19615888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	x9 = m.G0
	an = x9 - 32
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = 19590479
	ya = 1
	*(*uint16)(unsafe.Add(a, uint32(an)+28)) = uint16(ya)
	*(*int32)(unsafe.Add(a, uint32(an)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = an + 12
	Fn11145(m, an+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	*(*int32)(unsafe.Add(a, uint32(cu))) = kR + 1
	goto C
c4:
	*(*int32)(unsafe.Add(a, uint32(b9))) = jY + 1
	goto y
c5:
	*(*int32)(unsafe.Add(a, uint32(b5))) = jR + 1
	goto u
c6:
	DZ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = DZ
	D0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D0
	D1 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D1
	D2 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D2
	x8 = m.G0
	U = x8 - 32
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(U))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = b + 136
	pi = 32
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(pi)%64) | base.I64_extend_i32_u(U+8)
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(pi)%64) | base.I64_extend_i32_u(U)
	Fn8594(m, 16780435, U+16, 19582296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	DV = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = DV
	DW = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = DW
	DX = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = DX
	DY = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = DY
	x7 = m.G0
	T = x7 - 32
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(T))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = b + 136
	ph = 32
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ph)%64) | base.I64_extend_i32_u(T+8)
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ph)%64) | base.I64_extend_i32_u(T)
	Fn8594(m, 16780435, T+16, 19608896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	Fn8570(m, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	x6 = m.G0
	S = x6 - 32
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(S))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = b + 335
	pg = 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(pg)%64) | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(pg)%64) | base.I64_extend_i32_u(S)
	Fn8594(m, 16780435, S+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	lV = *(*int32)(unsafe.Add(a, uint32(l4)+184))
	if lV == 0 {
		goto da
	}
	a9 = b + 288
	xL = *(*int32)(unsafe.Add(a, uint32(l2)))
	xM = m.G0
	ba = xM - 48
	m.G0 = ba
	lW = Fn862(m, lV, xL)
	a = m.M
	if lW == 0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = lW
	lX = 0
dc:
	*(*int32)(unsafe.Add(a, uint32(a9))) = lX
	m.G0 = ba + 48
	xQ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if xQ == 0 {
		goto dd
	}
	DP = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = DP
	DQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = DQ
	DR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = DR
	DS = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = DS
	Fn8999(m, b+72, b+136)
	a = m.M
	DT = *(*int64)(unsafe.Add(a, uint32(b)+72))
	xR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = xR
	*(*int64)(unsafe.Add(a, uint32(l0))) = DT
	goto a
ct:
	bw = b + 288
	xC = *(*int32)(unsafe.Add(a, uint32(l2)))
	xD = m.G0
	v = xD - 112
	m.G0 = v
	bx = Fn2152(m, xC)
	a = m.M
	if bx != 0 {
		goto de
	}
	lR = v + 80
	Fn8616(m, lR)
	a = m.M
	Fn9002(m, bw, lR)
	a = m.M
L:
	m.G0 = v + 112
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if xJ == -1 {
		goto df
	}
	xK = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = xK
	DK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = DK
	goto a
aF:
	lO = b + 136
	xv = m.G0
	c = xv - 80
	m.G0 = c
	pl = Fn973(m, bW)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = pl
	FS = Fn975(m, bW)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = FS
	pd = base.I64_extend_i32_u(int32(4649)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = pd | base.I64_extend_i32_u(c+16)
	Fn8591(m, c+24, 16897629, c+56)
	a = m.M
	if base.F64_eq(pl, float64(0)) != 0 {
		goto dg
	}
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 1
	gR = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if base.F64_ne(gR, gR) != 0 {
		goto dh
	}
	if base.I64_reinterpret_f64(gR) < 0 {
		goto di
	}
dh:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 19630216
di:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = pd | base.I64_extend_i32_u(c+8)
	pe = 32
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_u(int32(4631))<<(uint(pe)%64) | base.I64_extend_i32_u(c+24)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = base.I64_extend_i32_u(int32(4606))<<(uint(pe)%64) | base.I64_extend_i32_u(c+36)
	Fn8591(m, c+44, 16777216, c+56)
	a = m.M
	xw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if xw == 0 {
		goto dj
	}
	xx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn12725(m, xx)
	a = m.M
dj:
	xy = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = xy
	DD = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = DD
dg:
	xz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(lO)+8)) = xz
	DE = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(lO))) = DE
	m.G0 = c + 80
	lP = b + 288
	fU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a8 != 0 {
		goto dk
	}
	Fn9052(m, lP, l3, 1, 0)
	a = m.M
dl:
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if lQ == -1 {
		goto dm
	}
	DF = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = DF
	*(*int32)(unsafe.Add(a, uint32(l0))) = lQ
	xA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if xA == 0 {
		goto a
	}
	Fn12726(m, fU)
	a = m.M
	goto a
cz:
	Fn8768(m, b+288, l2)
	a = m.M
	xs = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if xs != 0 {
		goto cZ
	}
	xt = *(*int32)(unsafe.Add(a, uint32(b)+292))
	lN = *(*int32)(unsafe.Add(a, uint32(b)+296))
	xu = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn9052(m, l0, l3, lN, xu)
	a = m.M
	if xt == 0 {
		goto a
	}
	Fn12726(m, lN)
	a = m.M
	goto a
dn:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
do:
	cJ = b + 288
	xn = *(*int32)(unsafe.Add(a, uint32(l3)))
	fR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if xn != fR {
		fT = fR
		goto dp
	}
	fS = 1
	Fn8631(m, l3, fR, fS, fS, fS)
	a = m.M
	xo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fT = xo
dp:
	lK = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fT + lK
	xp = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	xq = 91
	*(*uint8)(unsafe.Add(a, uint32(xp+fT))) = uint8(xq)
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(cJ)+5)) = uint8(lK)
	xr = 0
	*(*uint8)(unsafe.Add(a, uint32(cJ)+4)) = uint8(xr)
	*(*int32)(unsafe.Add(a, uint32(cJ))) = -1
	pc = *(*int64)(unsafe.Add(a, uint32(b)+292))
	lL = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if lL == -1 {
		goto dq
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = pc
	*(*int32)(unsafe.Add(a, uint32(l0))) = lL
	goto a
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	cH = b + 136
	xj = m.G0
	cI = xj - 16
	m.G0 = cI
	lC = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	xk = *(*int32)(unsafe.Add(a, uint32(cH)))
	a7 = *(*int32)(unsafe.Add(a, uint32(xk)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lD {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = lD + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = a7
	xl = Fn8694(m, lC, cH, cI+12)
	a = m.M
	lE = xl & 255
	if lE != 39 {
		lF = lE
		goto dt
	}
	xm = Fn8695(m, lC, cH)
	a = m.M
	lF = xm & 255
dt:
	lG = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lG {
		goto aG
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lH
	if lH != 0 {
		goto aG
	}
	Fn2144(m, a7)
	a = m.M
aG:
	Fn9047(m, l0, lF, cH, l3, l4)
	a = m.M
	m.G0 = cI + 16
	lI = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lI {
		goto a
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = lJ
	if lJ != 0 {
		goto a
	}
	Fn2144(m, bq)
	a = m.M
	goto a
aH:
	Fn8999(m, b+288, b+176)
	a = m.M
	DC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	xi = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = xi
	*(*int64)(unsafe.Add(a, uint32(l0))) = DC
	goto a
du:
	a6 = b + 176
	cG = Fn12722(m, 8)
	a = m.M
	if cG != 0 {
		goto dv
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
cs:
	xb = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn8761(m, b+288, xb)
	a = m.M
	xc = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if xc != 0 {
		goto cV
	}
	xd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+305)))
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(xd)
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+307)))
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(xe)
	DB = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = DB
	xf = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = xf
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(xg)
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+205)))
	Fn9055(m, l0, xh, b+16, l3)
	a = m.M
	goto a
dx:
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+204)))
	Fn9054(m, l0, xa, l2, l3)
	a = m.M
	goto a
dy:
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+204)))
	Fn9049(m, l0, w9, l2, l3)
	a = m.M
	goto a
dz:
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+204)))
	Fn9056(m, l0, w8, l2, l3)
	a = m.M
	goto a
dA:
	kY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kY {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = kY + 1
dB:
	fx = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	v8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	fy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v8 != fy {
		fC = fy
		goto aI
	}
	cx = 1
	v9 = m.G0
	aC = v9 - 16
	m.G0 = aC
	fz = cx + fy
	if uint32(cx) <= uint32(fz) {
		goto dC
	}
	kZ = 0
	Fn8633(m, kZ, kZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	al = b + 288
	vZ = m.G0
	a5 = vZ - 48
	m.G0 = a5
	fw = Fn584(m, eo)
	a = m.M
	if fw != 0 {
		goto dE
	}
	cv = Fn4125(m)
	a = m.M
	if cv == 0 {
		goto dF
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	v1 = *(*int32)(unsafe.Add(a, _consts[2]))
	if v1 == 2 {
		goto dG
	}
	Fn8564(m, a5+47)
	a = m.M
dG:
	v2 = *(*int32)(unsafe.Add(a, _consts[3]))
	if v0 == v2 {
		goto dH
	}
	Fn8565(m, a5+8, cv)
	a = m.M
dI:
	cw = a5 + 8
	Dg = *(*int64)(unsafe.Add(a, uint32(cw)+24))
	*(*int64)(unsafe.Add(a, uint32(al)+32)) = Dg
	Dh = *(*int64)(unsafe.Add(a, uint32(cw)+16))
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = Dh
	Di = *(*int64)(unsafe.Add(a, uint32(cw)+8))
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = Di
	Dj = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = Dj
	kW = 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(al))) = kW
	m.G0 = a5 + 48
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if v4 != 1 {
		goto dK
	}
	Dk = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Dk
	Dl = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Dl
	Dm = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Dm
	Dn = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Dn
	Fn8999(m, b+72, b+136)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kX
	pb = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = pb
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kX
	*(*int64)(unsafe.Add(a, uint32(l0))) = pb
	goto a
aJ:
	kS = b + 288 | 4
	kT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kT {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = kT + 1
dL:
	if O == 0 {
		goto dM
	}
	fu = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if fu == 20193232 {
		goto M
	}
	vU = *(*int32)(unsafe.Add(a, uint32(fu+84)))
	if vU&536870912 != 0 {
		goto M
	}
	vV = Fn2627(m, fu, 20193232)
	a = m.M
	if vV != 0 {
		goto M
	}
dM:
	Fn4147(m, 16960634, 4611)
	a = m.M
	kU = -1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = kU
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = O
	fv = *(*int32)(unsafe.Add(a, uint32(kS)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fv
	pa = *(*int64)(unsafe.Add(a, uint32(kS)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = pa
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = pa
	Fn9610(m, b+136, b+288, l4, l3)
	a = m.M
	vX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if vX == -1 {
		goto dO
	}
	vY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vY
	Df = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Df
	goto a
dP:
	cr = b + 288
	vM = *(*int32)(unsafe.Add(a, uint32(l3)))
	fp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if vM != fp {
		fr = fp
		goto dQ
	}
	fq = 1
	Fn8631(m, l3, fp, fq, fq, fq)
	a = m.M
	vN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fr = vN
dQ:
	kM = 1
	cs = fr + kM
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cs
	kN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	vO = 91
	*(*uint8)(unsafe.Add(a, uint32(kN+fr))) = uint8(vO)
	if eh != 0 {
		kP = kM
		goto dR
	}
	vP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if vP != cs {
		ft = cs
		kO = kN
		goto dS
	}
	fs = 1
	Fn8631(m, l3, cs, fs, fs, fs)
	a = m.M
	vQ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	vR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ft = vR
	kO = vQ
dS:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ft + 1
	vS = 93
	*(*uint8)(unsafe.Add(a, uint32(kO+ft))) = uint8(vS)
	kP = 0
dR:
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(cr)+5)) = uint8(kP)
	vT = 0
	*(*uint8)(unsafe.Add(a, uint32(cr)+4)) = uint8(vT)
	*(*int32)(unsafe.Add(a, uint32(cr))) = -1
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+292))
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if kQ == -1 {
		goto dT
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = o9
	*(*int32)(unsafe.Add(a, uint32(l0))) = kQ
	goto a
aK:
	Fn8999(m, b+288, b+256)
	a = m.M
	De = *(*int64)(unsafe.Add(a, uint32(b)+288))
	vL = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vL
	*(*int64)(unsafe.Add(a, uint32(l0))) = De
	goto a
dU:
	a4 = b + 256
	cq = Fn12722(m, 8)
	a = m.M
	if cq != 0 {
		goto dV
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	ci = b + 288
	u1 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	u2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	fa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u2 != fa {
		fc = fa
		goto dW
	}
	fb = 1
	Fn8631(m, l3, fa, fb, fb, fb)
	a = m.M
	u3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fc = u3
dW:
	kn = 1
	cj = fc + kn
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cj
	ko = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	u4 = 91
	*(*uint8)(unsafe.Add(a, uint32(ko+fc))) = uint8(u4)
	if u1 != 0 {
		kq = kn
		goto dX
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if u5 != cj {
		fe = cj
		kp = ko
		goto dY
	}
	fd = 1
	Fn8631(m, l3, cj, fd, fd, fd)
	a = m.M
	u6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	u7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fe = u7
	kp = u6
dY:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fe + 1
	u8 = 93
	*(*uint8)(unsafe.Add(a, uint32(kp+fe))) = uint8(u8)
	kq = 0
dX:
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(ci)+5)) = uint8(kq)
	u9 = 0
	*(*uint8)(unsafe.Add(a, uint32(ci)+4)) = uint8(u9)
	*(*int32)(unsafe.Add(a, uint32(ci))) = -1
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+292))
	kr = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if kr == -1 {
		goto dZ
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = o7
	*(*int32)(unsafe.Add(a, uint32(l0))) = kr
	Fn8743(m, b+72)
	a = m.M
	goto a
aM:
	ca = b + 288
	uh = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ui = *(*int32)(unsafe.Add(a, uint32(l3)))
	eV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ui != eV {
		eX = eV
		goto d0
	}
	eW = 1
	Fn8631(m, l3, eV, eW, eW, eW)
	a = m.M
	uj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eX = uj
d0:
	jZ = 1
	cb = eX + jZ
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cb
	j0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	uk = 91
	*(*uint8)(unsafe.Add(a, uint32(j0+eX))) = uint8(uk)
	if uh != 0 {
		j2 = jZ
		goto d1
	}
	ul = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ul != cb {
		eZ = cb
		j1 = j0
		goto d2
	}
	eY = 1
	Fn8631(m, l3, cb, eY, eY, eY)
	a = m.M
	um = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	un = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eZ = un
	j1 = um
d2:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = eZ + 1
	uo = 93
	*(*uint8)(unsafe.Add(a, uint32(j1+eZ))) = uint8(uo)
	j2 = 0
d1:
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(ca)+5)) = uint8(j2)
	up = 0
	*(*uint8)(unsafe.Add(a, uint32(ca)+4)) = uint8(up)
	*(*int32)(unsafe.Add(a, uint32(ca))) = -1
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+292))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if j3 == -1 {
		goto d3
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = o5
	*(*int32)(unsafe.Add(a, uint32(l0))) = j3
	Fn8743(m, b+72)
	a = m.M
	goto a
d4:
	b6 = b + 288
	jS = *(*int32)(unsafe.Add(a, uint32(I)+8))
	t9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	eQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t9 != eQ {
		eS = eQ
		goto d5
	}
	eR = 1
	Fn8631(m, l3, eQ, eR, eR, eR)
	a = m.M
	ua = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eS = ua
d5:
	jT = 1
	b7 = eS + jT
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = b7
	jU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ub = 91
	*(*uint8)(unsafe.Add(a, uint32(jU+eS))) = uint8(ub)
	if jS != 0 {
		jW = jT
		goto d6
	}
	uc = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uc != b7 {
		eU = b7
		jV = jU
		goto d7
	}
	eT = 1
	Fn8631(m, l3, b7, eT, eT, eT)
	a = m.M
	ud = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ue = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eU = ue
	jV = ud
d7:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = eU + 1
	uf = 93
	*(*uint8)(unsafe.Add(a, uint32(jV+eU))) = uint8(uf)
	jW = 0
d6:
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(b6)+5)) = uint8(jW)
	ug = 0
	*(*uint8)(unsafe.Add(a, uint32(b6)+4)) = uint8(ug)
	*(*int32)(unsafe.Add(a, uint32(b6))) = -1
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+292))
	jX = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if jX == -1 {
		goto d8
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = o4
	*(*int32)(unsafe.Add(a, uint32(l0))) = jX
	goto a
d9:
	b2 = b + 288
	jL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	t1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	eL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t1 != eL {
		eN = eL
		goto ea
	}
	eM = 1
	Fn8631(m, l3, eL, eM, eM, eM)
	a = m.M
	t2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eN = t2
ea:
	jM = 1
	b3 = eN + jM
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = b3
	jN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	t3 = 91
	*(*uint8)(unsafe.Add(a, uint32(jN+eN))) = uint8(t3)
	if jL != 0 {
		jP = jM
		goto eb
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t4 != b3 {
		eP = b3
		jO = jN
		goto ec
	}
	eO = 1
	Fn8631(m, l3, b3, eO, eO, eO)
	a = m.M
	t5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	t6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eP = t6
	jO = t5
ec:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = eP + 1
	t7 = 93
	*(*uint8)(unsafe.Add(a, uint32(jO+eP))) = uint8(t7)
	jP = 0
eb:
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(b2)+5)) = uint8(jP)
	t8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b2)+4)) = uint8(t8)
	*(*int32)(unsafe.Add(a, uint32(b2))) = -1
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+292))
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if jQ == -1 {
		goto ed
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = o3
	*(*int32)(unsafe.Add(a, uint32(l0))) = jQ
	goto a
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = l4 + 206
	eK = b + 288
	tV = *(*int32)(unsafe.Add(a, uint32(eK)))
	jK = *(*int32)(unsafe.Add(a, uint32(tV)))
	tW = Fn642(m, jK)
	a = m.M
	tX = Fn641(m, jK)
	a = m.M
	tY = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(tY))))
	t0 = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	Fn9057(m, l0, tZ, tW, tX, t0)
	a = m.M
	goto a
ee:
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+206)))
	tU = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	Fn9057(m, l0, tT, bK+16, tU, l3)
	a = m.M
	goto a
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	jI = Fn3114(m, dY, b+136)
	a = m.M
	if jI != 0 {
		goto eg
	}
	jJ = b + 296
	tI = m.G0
	eJ = tI - 16
	m.G0 = eJ
	b1 = Fn4125(m)
	a = m.M
	if b1 == 0 {
		goto eh
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	tK = *(*int32)(unsafe.Add(a, _consts[2]))
	if tK == 2 {
		goto ei
	}
	Fn8564(m, eJ+15)
	a = m.M
ei:
	tL = *(*int32)(unsafe.Add(a, _consts[3]))
	if tJ == tL {
		goto ej
	}
	Fn8565(m, jJ, b1)
	a = m.M
ek:
	m.G0 = eJ + 16
	tM = *(*int32)(unsafe.Add(a, uint32(b)+296))
	tN = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = tN
	Cz = *(*int64)(unsafe.Add(a, uint32(b)+316))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = Cz
	CA = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = CA
	CB = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = CB
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = tM
	Fn9002(m, b+72, b+136)
	a = m.M
aO:
	tR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if tR == -1 {
		goto el
	}
	tS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = tS
	CD = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = CD
	goto a
cc:
	az = b + 288
	eG = *(*int32)(unsafe.Add(a, uint32(l2)))
	tz = m.G0
	bZ = tz - 48
	m.G0 = bZ
	tA = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	if tA == 20182860 {
		goto em
	}
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < bu {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = bu + 1
	if bu == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = bu
	if bu != 0 {
		goto N
	}
	Fn2144(m, 20182860)
	a = m.M
N:
	pk = Fn1341(m, eG)
	a = m.M
	if base.F64_eq(pk, float64(-1)) != 0 {
		goto en
	}
eo:
	*(*float64)(unsafe.Add(a, uint32(az)+8)) = pk
ep:
	o2 = 0
eq:
	*(*int64)(unsafe.Add(a, uint32(az))) = o2
	m.G0 = bZ + 48
	tE = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if tE != 0 {
		goto cH
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+296))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+207)))
	if base.F64_ne(bI, bI) != 0 {
		goto er
	}
	if base.F64_eq(base.F64_abs(bI), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto es
	}
aP:
	Fn9605(m, l0, l3, bI)
	a = m.M
h:
	goto a
cb:
	tn = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn8690(m, b+288, tn)
	a = m.M
	to = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if to != 0 {
		goto cG
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+289)))
	if tp != 0 {
		goto et
	}
	tq = *(*int32)(unsafe.Add(a, uint32(l3)))
	eC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 4 < uint32(tq-eC) {
		eD = eC
		goto eu
	}
	jC = 1
	Fn8631(m, l3, eC, 5, jC, jC)
	a = m.M
	tr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eD = tr
eu:
	ts = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	jD = ts + eD
	tt = 0
	tu = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(jD))) = tu
	tv = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(jD)+4)) = uint8(tv)
	jF = eD + 5
ev:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = jF
	goto a
ca:
	ta = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn8722(m, b+288, ta)
	a = m.M
	ay = b + 296
	tb = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if tb != 0 {
		goto cF
	}
	tc = *(*int32)(unsafe.Add(a, uint32(b)+300))
	td = *(*int32)(unsafe.Add(a, uint32(b)+296))
	te = m.G0
	t = te - 48
	m.G0 = t
	tf = *(*int32)(unsafe.Add(a, uint32(ay)))
	if tf == -1 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(t)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = t + 16
	tg = Fn9135(m, ay, t+28)
	a = m.M
	if tg != 0 {
		goto ex
	}
	th = *(*int32)(unsafe.Add(a, uint32(t)+16))
	jy = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ti = *(*int32)(unsafe.Add(a, uint32(t)+24))
	Fn9136(m, t+4, jy, ti)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if jz == -1 {
		goto ey
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	tj = *(*int32)(unsafe.Add(a, uint32(l3)))
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(aZ) <= uint32(tj-bX) {
		goto ez
	}
	jA = 1
	Fn8631(m, l3, bX, aZ, jA, jA)
	a = m.M
	tk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bY = tk
eA:
	if aZ == 0 {
		eB = bY
		goto aQ
	}
	tl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, tl+bY, eA, aZ)
	eB = bY
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = eB + aZ
	if jz == 0 {
		goto eB
	}
	Fn12725(m, eA)
	a = m.M
eB:
	if th == 0 {
		goto aR
	}
	Fn12725(m, jy)
	a = m.M
aR:
	m.G0 = t + 48
	if td < 1 {
		goto a
	}
	Fn12726(m, tc)
	a = m.M
	goto a
cA:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)))
	eu = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if eu == 20158236 {
		goto aF
	}
	jo = 20158236
	ev = *(*int32)(unsafe.Add(a, uint32(eu+172)))
	if ev != 0 {
		goto eC
	}
	ew = eu
eD:
	if ew != jo {
		goto eE
	}
	ez = 1
aS:
	if ez != 0 {
		goto aF
	}
	ju = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < ju {
		goto eF
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = ju + 1
eF:
	jv = 20158236
	s4 = m.G0
	r = s4 - 64
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = jv
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = r + 28
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 12
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = r + 8
	s5 = Fn9156(m, r+16, r+40)
	a = m.M
	if s5 != 0 {
		goto eG
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(r)+36))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = s6
	Cr = *(*int64)(unsafe.Add(a, uint32(r)+28))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = Cr
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(r+16)
	Fn8591(m, b+288, 16780778, r+40)
	a = m.M
	s7 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if s7 == 0 {
		goto eH
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	Fn12725(m, s8)
	a = m.M
eH:
	jw = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < jw {
		goto aT
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, _consts[7])) = jx
	if jx != 0 {
		goto aT
	}
	Fn2144(m, jv)
	a = m.M
aT:
	m.G0 = r + 64
	Cs = *(*int64)(unsafe.Add(a, uint32(b)+288))
	s9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s9
	*(*int64)(unsafe.Add(a, uint32(l0))) = Cs
	goto a
cy:
	sG = 0
	Cf = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = Cf
	sH = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if sH == 2 {
		jg = 20507252
		goto eI
	}
	sI = 20507248
	jd = b + 288
	sJ = 0
	sK = m.G0
	ax = sK - 32
	m.G0 = ax
	je = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = sJ
	jf = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = jf
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = je
	sL = *(*int32)(unsafe.Add(a, uint32(jd)+8))
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = sL
	Cg = *(*int64)(unsafe.Add(a, uint32(jd)))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = Cg
	sM = *(*int32)(unsafe.Add(a, _consts[9]))
	if sM != 2 {
		goto eJ
	}
	Fn4273(m, jf)
	a = m.M
	sN = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = je
	sO = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if sO == sN {
		goto aU
	}
	Fn8563(m)
	a = m.M
aU:
	m.G0 = ax + 32
	jg = 20507252
eI:
	sP = *(*int32)(unsafe.Add(a, uint32(l2)))
	sQ = *(*int32)(unsafe.Add(a, uint32(jg)))
	br = Fn2167(m, sP, sQ)
	a = m.M
	if br != 0 {
		goto eK
	}
	sR = m.G0
	et = sR - 16
	m.G0 = et
	bU = Fn4125(m)
	a = m.M
	if bU == 0 {
		o1 = 0
		goto eL
	}
	sS = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	sT = *(*int32)(unsafe.Add(a, _consts[2]))
	if sT == 2 {
		goto eM
	}
	Fn8564(m, et+15)
	a = m.M
eM:
	sU = *(*int32)(unsafe.Add(a, _consts[3]))
	if sS == sU {
		goto eN
	}
	Fn8565(m, b+296, bU)
	a = m.M
	o1 = 1
eL:
	*(*int64)(unsafe.Add(a, uint32(b+288))) = o1
	m.G0 = et + 16
	Ch = *(*int64)(unsafe.Add(a, uint32(b)+288))
	if Ch != 1 {
		goto eO
	}
	Ci = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Ci
	Cj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Cj
	Ck = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Ck
	Cl = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Cl
eP:
	Fn9002(m, b+72, b+136)
	a = m.M
O:
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s1 == -1 {
		goto dn
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s2
	Cq = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Cq
	goto a
cx:
	es = *(*int32)(unsafe.Add(a, uint32(l2)))
	sp = *(*int32)(unsafe.Add(a, uint32(es+4)))
	i1 = *(*int32)(unsafe.Add(a, uint32(sp+112)))
	if 0 < base.B2i32(i1 != 0)&base.B2i32(i1 != 50) {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 19582288
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19759534
	sq = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 335
	if sq != 2 {
		goto eQ
	}
	i9 = 20539684
eR:
	aX = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ja {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ja + 1
eS:
	sA = m.G0
	q = sA - 64
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = es
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = q + 28
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = q + 8
	sB = Fn9156(m, q+16, q+40)
	a = m.M
	if sB != 0 {
		goto eT
	}
	sC = *(*int32)(unsafe.Add(a, uint32(q)+36))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = sC
	Cd = *(*int64)(unsafe.Add(a, uint32(q)+28))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = Cd
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(q+16)
	Fn8591(m, b+288, 16780778, q+40)
	a = m.M
	sD = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if sD == 0 {
		goto eU
	}
	sE = *(*int32)(unsafe.Add(a, uint32(q)+20))
	Fn12725(m, sE)
	a = m.M
eU:
	jb = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jb {
		goto aV
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jc
	if jc != 0 {
		goto aV
	}
	Fn2144(m, aX)
	a = m.M
aV:
	m.G0 = q + 64
	Ce = *(*int64)(unsafe.Add(a, uint32(b)+288))
	sF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = sF
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ce
	goto a
cw:
	sa = 0
	B0 = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = B0
	sb = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if sb == 2 {
		i0 = 20507396
		goto eV
	}
	sc = 20507392
	iX = b + 288
	sd = 0
	se = m.G0
	aw = se - 32
	m.G0 = aw
	iY = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = sd
	iZ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+24)) = iZ
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = iY
	sf = *(*int32)(unsafe.Add(a, uint32(iX)+8))
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = sf
	B1 = *(*int64)(unsafe.Add(a, uint32(iX)))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = B1
	sg = *(*int32)(unsafe.Add(a, _consts[14]))
	if sg != 2 {
		goto eW
	}
	Fn4273(m, iZ)
	a = m.M
	sh = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = iY
	si = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if si == sh {
		goto aW
	}
	Fn8563(m)
	a = m.M
aW:
	m.G0 = aw + 32
	i0 = 20507396
eV:
	sj = *(*int32)(unsafe.Add(a, uint32(l2)))
	sk = *(*int32)(unsafe.Add(a, uint32(i0)))
	bq = Fn2167(m, sj, sk)
	a = m.M
	if bq != 0 {
		goto dr
	}
	sl = m.G0
	er = sl - 16
	m.G0 = er
	bT = Fn4125(m)
	a = m.M
	if bT == 0 {
		o0 = 0
		goto eX
	}
	sm = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	sn = *(*int32)(unsafe.Add(a, _consts[2]))
	if sn == 2 {
		goto eY
	}
	Fn8564(m, er+15)
	a = m.M
eY:
	so = *(*int32)(unsafe.Add(a, _consts[3]))
	if sm == so {
		goto eZ
	}
	Fn8565(m, b+296, bT)
	a = m.M
	o0 = 1
eX:
	*(*int64)(unsafe.Add(a, uint32(b+288))) = o0
	m.G0 = er + 16
	B2 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	if B2 != 1 {
		goto du
	}
	B3 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B3
	B4 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B4
	B5 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B5
	B6 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B6
	goto aH
cv:
	rN = 0
	BP = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = BP
	rO = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if rO == 2 {
		iK = 20507380
		goto e0
	}
	rP = 20507376
	iH = b + 288
	rQ = 0
	rR = m.G0
	av = rR - 32
	m.G0 = av
	iI = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = rQ
	iJ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = iJ
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = iI
	rS = *(*int32)(unsafe.Add(a, uint32(iH)+8))
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = rS
	BQ = *(*int64)(unsafe.Add(a, uint32(iH)))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = BQ
	rT = *(*int32)(unsafe.Add(a, _consts[16]))
	if rT != 2 {
		goto e1
	}
	Fn4273(m, iJ)
	a = m.M
	rU = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = iI
	rV = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if rV == rU {
		goto aX
	}
	Fn8563(m)
	a = m.M
aX:
	m.G0 = av + 32
	iK = 20507380
e0:
	rW = *(*int32)(unsafe.Add(a, uint32(l2)))
	rX = *(*int32)(unsafe.Add(a, uint32(iK)))
	B = Fn2167(m, rW, rX)
	a = m.M
	if B != 0 {
		goto e2
	}
	rY = m.G0
	eq = rY - 16
	m.G0 = eq
	bQ = Fn4125(m)
	a = m.M
	if bQ == 0 {
		oZ = 0
		goto e3
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	r0 = *(*int32)(unsafe.Add(a, _consts[2]))
	if r0 == 2 {
		goto e4
	}
	Fn8564(m, eq+15)
	a = m.M
e4:
	r1 = *(*int32)(unsafe.Add(a, _consts[3]))
	if rZ == r1 {
		goto e5
	}
	Fn8565(m, b+296, bQ)
	a = m.M
	oZ = 1
e3:
	*(*int64)(unsafe.Add(a, uint32(b+288))) = oZ
	m.G0 = eq + 16
	BR = *(*int64)(unsafe.Add(a, uint32(b)+288))
	if BR != 1 {
		goto e6
	}
	BS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = BS
	BT = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = BT
	BU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = BU
	BV = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = BV
e7:
	Fn9002(m, b+72, b+208)
	a = m.M
	goto b
cu:
	Fn8827(m, b+288, l2)
	a = m.M
	rA = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if rA != 1 {
		goto e8
	}
	BI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = BI
	BJ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = BJ
	BK = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = BK
	BL = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = BL
	Fn9002(m, b+72, b+136)
	a = m.M
i:
	rL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if rL == -1 {
		goto dw
	}
	rM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = rM
	BO = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = BO
	goto a
cr:
	it = *(*int32)(unsafe.Add(a, uint32(l2)))
	rq = Fn8716(m, it)
	a = m.M
	if rq != 0 {
		goto dx
	}
	rr = m.G0
	G = rr - 80
	m.G0 = G
	Fn8826(m, G+8)
	a = m.M
	rs = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if rs != 1 {
		goto e9
	}
	BC = *(*int64)(unsafe.Add(a, uint32(G)+40))
	*(*int64)(unsafe.Add(a, uint32(G)+72)) = BC
	BD = *(*int64)(unsafe.Add(a, uint32(G)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+64)) = BD
	BE = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+56)) = BE
	BF = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+48)) = BF
	Fn8600(m, 19765580, 33, G+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	ip = *(*int32)(unsafe.Add(a, uint32(l2)))
	rg = Fn8715(m, ip)
	a = m.M
	if rg != 0 {
		goto dy
	}
	rh = m.G0
	F = rh - 80
	m.G0 = F
	Fn8826(m, F+8)
	a = m.M
	ri = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ri != 1 {
		goto fa
	}
	Bw = *(*int64)(unsafe.Add(a, uint32(F)+40))
	*(*int64)(unsafe.Add(a, uint32(F)+72)) = Bw
	Bx = *(*int64)(unsafe.Add(a, uint32(F)+32))
	*(*int64)(unsafe.Add(a, uint32(F)+64)) = Bx
	By = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+56)) = By
	Bz = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = Bz
	Fn8600(m, 19765580, 33, F+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	il = *(*int32)(unsafe.Add(a, uint32(l2)))
	q6 = Fn8714(m, il)
	a = m.M
	if q6 != 0 {
		goto dz
	}
	q7 = m.G0
	E = q7 - 80
	m.G0 = E
	Fn8826(m, E+8)
	a = m.M
	q8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if q8 != 1 {
		goto fb
	}
	Bq = *(*int64)(unsafe.Add(a, uint32(E)+40))
	*(*int64)(unsafe.Add(a, uint32(E)+72)) = Bq
	Br = *(*int64)(unsafe.Add(a, uint32(E)+32))
	*(*int64)(unsafe.Add(a, uint32(E)+64)) = Br
	Bs = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+56)) = Bs
	Bt = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+48)) = Bt
	Fn8600(m, 19765580, 33, E+48, 19763416, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
co:
	eo = *(*int32)(unsafe.Add(a, uint32(l2)))
	qP = Fn8824(m, eo)
	a = m.M
	if qP != 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 19608888
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19759534
	qQ = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 335
	if qQ != 2 {
		goto fc
	}
	ih = 20539704
fd:
	aN = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ii {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ii + 1
fe:
	q0 = m.G0
	l = q0 - 64
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = l + 28
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = l + 8
	q1 = Fn9156(m, l+16, l+40)
	a = m.M
	if q1 != 0 {
		goto ff
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = q2
	Bo = *(*int64)(unsafe.Add(a, uint32(l)+28))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = Bo
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(l+16)
	Fn8591(m, b+288, 16780778, l+40)
	a = m.M
	q3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if q3 == 0 {
		goto fg
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Fn12725(m, q4)
	a = m.M
fg:
	ij = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ij {
		goto aY
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ik
	if ik != 0 {
		goto aY
	}
	Fn2144(m, aN)
	a = m.M
aY:
	m.G0 = l + 64
	Bp = *(*int64)(unsafe.Add(a, uint32(b)+288))
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q5
	*(*int64)(unsafe.Add(a, uint32(l0))) = Bp
	goto a
cn:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	ei = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if ei == 20193232 {
		goto aJ
	}
	hZ = 20193232
	ej = *(*int32)(unsafe.Add(a, uint32(ei+172)))
	if ej != 0 {
		goto fh
	}
	ek = ei
fi:
	if ek != hZ {
		goto fj
	}
	en = 1
aZ:
	if en != 0 {
		goto aJ
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < h5 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = h5 + 1
fk:
	aM = b + 296
	h6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h6 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = h6 + 1
fl:
	bN = Fn12722(m, 8)
	a = m.M
	if bN != 0 {
		goto fm
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	qG = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(qG)+87)))
	if qH&32 != 0 {
		goto dA
	}
	hV = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < hV {
		goto fn
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = hV + 1
fn:
	hW = 20190240
	qI = m.G0
	k = qI - 64
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hW
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = k + 28
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = k + 8
	qJ = Fn9156(m, k+16, k+40)
	a = m.M
	if qJ != 0 {
		goto fo
	}
	qK = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = qK
	Bc = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = Bc
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(k+16)
	Fn8591(m, b+288, 16780778, k+40)
	a = m.M
	qL = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if qL == 0 {
		goto fp
	}
	qM = *(*int32)(unsafe.Add(a, uint32(k)+20))
	Fn12725(m, qM)
	a = m.M
fp:
	hX = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < hX {
		goto a0
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = hY
	if hY != 0 {
		goto a0
	}
	Fn2144(m, hW)
	a = m.M
a0:
	m.G0 = k + 64
	Bd = *(*int64)(unsafe.Add(a, uint32(b)+288))
	qN = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = qN
	*(*int64)(unsafe.Add(a, uint32(l0))) = Bd
	goto a
cl:
	hP = *(*int32)(unsafe.Add(a, uint32(l2)))
	eh = Fn501(m, hP)
	a = m.M
	if -1 < eh {
		goto dP
	}
	qu = 0
	qv = *(*int32)(unsafe.Add(a, _consts[20]))
	hQ = qv + 88
	bL = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = qu
	if bL == 0 {
		goto dU
	}
	qw = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	qx = *(*int32)(unsafe.Add(a, _consts[2]))
	if qx == 2 {
		goto fq
	}
	qy = 0
	qz = m.G0
	aL = qz - 16
	m.G0 = aL
	hR = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = qy
	hS = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = hS
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = hR
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = b + 335
	qA = *(*int32)(unsafe.Add(a, _consts[2]))
	if qA != 2 {
		goto fr
	}
	Fn4273(m, hS)
	a = m.M
	qB = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = hR
	qC = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if qC == qB {
		goto a1
	}
	Fn8563(m)
	a = m.M
a1:
	m.G0 = aL + 16
fq:
	qD = *(*int32)(unsafe.Add(a, _consts[3]))
	if qw == qD {
		goto c8
	}
	bM = b + 256
	hT = 0
	qE = m.G0
	hU = 48
	D = qE - hU
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = bL
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(hT)
	*(*uint8)(unsafe.Add(a, uint32(D)+36)) = uint8(hT)
	qF = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+47)) = uint8(qF)
	Fn11411(m, D+36, D+47)
	a = m.M
	A8 = *(*int64)(unsafe.Add(a, uint32(D)+32))
	*(*int64)(unsafe.Add(a, uint32(bM)+24)) = A8
	A9 = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(bM)+16)) = A9
	Ba = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = Ba
	Bb = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(bM))) = Bb
	m.G0 = D + hU
	goto aK
ck:
	A5 = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A5
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	eb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if eb == 20214160 {
		goto aL
	}
	hF = 20214160
	ec = *(*int32)(unsafe.Add(a, uint32(eb+172)))
	if ec != 0 {
		goto fs
	}
	ed = eb
ft:
	if ed != hF {
		goto fu
	}
	eg = 1
a2:
	if eg != 0 {
		goto aL
	}
	hL = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < hL {
		goto fv
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = hL + 1
fv:
	hM = 20214160
	qo = m.G0
	j = qo - 64
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = hM
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = j + 28
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = j + 8
	qp = Fn9156(m, j+16, j+40)
	a = m.M
	if qp != 0 {
		goto fw
	}
	qq = *(*int32)(unsafe.Add(a, uint32(j)+36))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = qq
	A6 = *(*int64)(unsafe.Add(a, uint32(j)+28))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = A6
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(j+16)
	Fn8591(m, b+288, 16780778, j+40)
	a = m.M
	qr = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if qr == 0 {
		goto fx
	}
	qs = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Fn12725(m, qs)
	a = m.M
fx:
	hN = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < hN {
		goto a3
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, _consts[21])) = hO
	if hO != 0 {
		goto a3
	}
	Fn2144(m, hM)
	a = m.M
a3:
	m.G0 = j + 64
	A7 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	qt = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = qt
	*(*int64)(unsafe.Add(a, uint32(l0))) = A7
	Fn8743(m, b+72)
	a = m.M
	goto a
cj:
	A2 = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A2
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	d5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if d5 == 20213584 {
		goto aM
	}
	hv = 20213584
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+172)))
	if d6 != 0 {
		goto fy
	}
	d7 = d5
fz:
	if d7 != hv {
		goto fA
	}
	ea = 1
a4:
	if ea != 0 {
		goto aM
	}
	hB = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < hB {
		goto fB
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = hB + 1
fB:
	hC = 20213584
	qh = m.G0
	i = qh - 64
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = hC
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = i + 28
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = i + 8
	qi = Fn9156(m, i+16, i+40)
	a = m.M
	if qi != 0 {
		goto fC
	}
	qj = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = qj
	A3 = *(*int64)(unsafe.Add(a, uint32(i)+28))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = A3
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(i+16)
	Fn8591(m, b+288, 16780778, i+40)
	a = m.M
	qk = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if qk == 0 {
		goto fD
	}
	ql = *(*int32)(unsafe.Add(a, uint32(i)+20))
	Fn12725(m, ql)
	a = m.M
fD:
	hD = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < hD {
		goto a5
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, _consts[22])) = hE
	if hE != 0 {
		goto a5
	}
	Fn2144(m, hC)
	a = m.M
a5:
	m.G0 = i + 64
	A4 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	qm = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = qm
	*(*int64)(unsafe.Add(a, uint32(l0))) = A4
	Fn8743(m, b+72)
	a = m.M
	goto a
ci:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	p8 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(p8)+87)))
	if p9&4 != 0 {
		goto d4
	}
	hr = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < hr {
		goto fE
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = hr + 1
fE:
	hs = 20216096
	qa = m.G0
	h = qa - 64
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = hs
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = h + 28
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = h + 8
	qb = Fn9156(m, h+16, h+40)
	a = m.M
	if qb != 0 {
		goto fF
	}
	qc = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = qc
	A0 = *(*int64)(unsafe.Add(a, uint32(h)+28))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = A0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(h+16)
	Fn8591(m, b+288, 16780778, h+40)
	a = m.M
	qd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if qd == 0 {
		goto fG
	}
	qe = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Fn12725(m, qe)
	a = m.M
fG:
	ht = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < ht {
		goto a6
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = hu
	if hu != 0 {
		goto a6
	}
	Fn2144(m, hs)
	a = m.M
a6:
	m.G0 = h + 64
	A1 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	qf = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = qf
	*(*int64)(unsafe.Add(a, uint32(l0))) = A1
	goto a
ch:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	p0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(p0)+87)))
	if p1&2 != 0 {
		goto d9
	}
	hn = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1073741823 < hn {
		goto fH
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = hn + 1
fH:
	ho = 20187664
	p2 = m.G0
	g = p2 - 64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ho
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = g + 28
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = g + 8
	p3 = Fn9156(m, g+16, g+40)
	a = m.M
	if p3 != 0 {
		goto fI
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = p4
	AY = *(*int64)(unsafe.Add(a, uint32(g)+28))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = AY
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(g+16)
	Fn8591(m, b+288, 16780778, g+40)
	a = m.M
	p5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if p5 == 0 {
		goto fJ
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Fn12725(m, p6)
	a = m.M
fJ:
	hp = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1073741823 < hp {
		goto a7
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, _consts[24])) = hq
	if hq != 0 {
		goto a7
	}
	Fn2144(m, ho)
	a = m.M
a7:
	m.G0 = g + 64
	AZ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p7
	*(*int64)(unsafe.Add(a, uint32(l0))) = AZ
	goto a
cg:
	hc = *(*int32)(unsafe.Add(a, uint32(l2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	if dZ == 20152128 {
		goto aN
	}
	hd = 20152128
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+172)))
	if d0 != 0 {
		goto fK
	}
	d1 = dZ
fL:
	if d1 != hd {
		goto fM
	}
	d4 = 1
a8:
	if d4 != 0 {
		goto aN
	}
	hj = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < hj {
		goto fN
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = hj + 1
fN:
	hk = 20152128
	pU = m.G0
	f = pU - 64
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = hk
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = hc
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = f + 28
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = f + 8
	pV = Fn9156(m, f+16, f+40)
	a = m.M
	if pV != 0 {
		goto fO
	}
	pW = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = pW
	AW = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = AW
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(f+16)
	Fn8591(m, b+288, 16780778, f+40)
	a = m.M
	pX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if pX == 0 {
		goto fP
	}
	pY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Fn12725(m, pY)
	a = m.M
fP:
	hl = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < hl {
		goto a9
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, _consts[25])) = hm
	if hm != 0 {
		goto a9
	}
	Fn2144(m, hk)
	a = m.M
a9:
	m.G0 = f + 64
	AX = *(*int64)(unsafe.Add(a, uint32(b)+288))
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = pZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = AX
	goto a
cf:
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	pL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(pL)+87)))
	if pM&8 != 0 {
		goto ee
	}
	g8 = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < g8 {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = g8 + 1
fQ:
	g9 = 20154224
	pN = m.G0
	e = pN - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g9
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = e + 28
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = e + 8
	pO = Fn9156(m, e+16, e+40)
	a = m.M
	if pO != 0 {
		goto fR
	}
	pP = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = pP
	AU = *(*int64)(unsafe.Add(a, uint32(e)+28))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = AU
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(e+16)
	Fn8591(m, b+288, 16780778, e+40)
	a = m.M
	pQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if pQ == 0 {
		goto fS
	}
	pR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn12725(m, pR)
	a = m.M
fS:
	ha = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < ha {
		goto ba
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, _consts[26])) = hb
	if hb != 0 {
		goto ba
	}
	Fn2144(m, g9)
	a = m.M
ba:
	m.G0 = e + 64
	AV = *(*int64)(unsafe.Add(a, uint32(b)+288))
	pS = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = pS
	*(*int64)(unsafe.Add(a, uint32(l0))) = AV
	goto a
ce:
	dY = *(*int32)(unsafe.Add(a, uint32(l2)))
	pD = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(pD)+87)))
	if pE&16 != 0 {
		goto ef
	}
	g4 = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < g4 {
		goto fT
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = g4 + 1
fT:
	g5 = 20225472
	pF = m.G0
	d = pF - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dY
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = d + 28
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 8
	pG = Fn9156(m, d+16, d+40)
	a = m.M
	if pG != 0 {
		goto fU
	}
	pH = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = pH
	AS = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = AS
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(d+16)
	Fn8591(m, b+288, 16780778, d+40)
	a = m.M
	pI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if pI == 0 {
		goto fV
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn12725(m, pJ)
	a = m.M
fV:
	g6 = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < g6 {
		goto bb
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, _consts[27])) = g7
	if g7 != 0 {
		goto bb
	}
	Fn2144(m, g5)
	a = m.M
bb:
	m.G0 = d + 64
	AT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	pK = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = pK
	*(*int64)(unsafe.Add(a, uint32(l0))) = AT
	goto a
cd:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 4294967296
	gZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	g0 = Fn2152(m, gZ)
	a = m.M
	if g0 != 0 {
		goto fW
	}
	g1 = b + 296
	pw = m.G0
	dX = pw - 16
	m.G0 = dX
	bJ = Fn4125(m)
	a = m.M
	if bJ == 0 {
		goto fX
	}
	px = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	py = *(*int32)(unsafe.Add(a, _consts[2]))
	if py == 2 {
		goto fY
	}
	Fn8564(m, dX+15)
	a = m.M
fY:
	pz = *(*int32)(unsafe.Add(a, _consts[3]))
	if px == pz {
		goto fZ
	}
	Fn8565(m, g1, bJ)
	a = m.M
f0:
	m.G0 = dX + 16
	AO = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = AO
	AP = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = AP
	AQ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = AQ
	AR = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = AR
	g2 = 1
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g2
	pA = Fn8801(m, gZ, b+136, b+72, 19618064)
	a = m.M
	if pA != 0 {
		goto c9
	}
	pB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9052(m, l0, l3, g3, pC)
	a = m.M
	if pB == 0 {
		goto a
	}
	Fn12726(m, g3)
	a = m.M
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = dW + 4
	pv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(pv+dW))) = 1819047278
	goto a
f2:
	pu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dW = pu
	goto at
cC:
	gV = *(*int32)(unsafe.Add(a, uint32(l3)))
	pp = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gW = 8
	gX = gV << 1
	if uint32(dT) < uint32(gX) {
		goto f3
	}
	dU = dT
f4:
	if uint32(dU) < uint32(gW) {
		goto f5
	}
	dV = dU
f6:
	Fn8635(m, au+4, gV, pp, dV, gT, gT)
	a = m.M
	pq = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if pq != 1 {
		goto f7
	}
	pr = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ps = *(*int32)(unsafe.Add(a, uint32(au)+12))
	Fn8633(m, pr, ps)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f3:
	dU = gX
	goto f4
f5:
	dV = gW
	goto f6
f7:
	pt = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dV
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = pt
	m.G0 = au + 16
	goto f2
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g0
	g2 = gY
	goto f1
fZ:
	Fn8570(m, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fX:
	Fn8566(m, g1)
	a = m.M
	goto f0
fU:
	Fn8600(m, 20089860, 55, d+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fR:
	Fn8600(m, 20089860, 55, e+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	d4 = d3
	goto a8
fK:
	hf = 0
	hg = *(*int32)(unsafe.Add(a, uint32(d0+8)))
	if hg < 1 {
		d3 = hf
		goto P
	}
	d2 = d0 + 16
	hh = hg
f8:
	pT = *(*int32)(unsafe.Add(a, uint32(d2)))
	if pT == hd {
		goto f9
	}
	hi = hh + -1
	if hi == 0 {
		d3 = hf
		goto P
	}
	d2 = d2 + 4
	hh = hi
	goto f8
ga:
	d3 = 0
	goto P
fM:
	he = *(*int32)(unsafe.Add(a, uint32(d1+128)))
	if he != 0 {
		d1 = he
		goto fL
	}
	goto ga
f9:
	d4 = 1
	goto a8
fO:
	Fn8600(m, 20089860, 55, f+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fI:
	Fn8600(m, 20089860, 55, g+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fF:
	Fn8600(m, 20089860, 55, h+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ea = d9
	goto a4
fy:
	hx = 0
	hy = *(*int32)(unsafe.Add(a, uint32(d6+8)))
	if hy < 1 {
		d9 = hx
		goto Q
	}
	d8 = d6 + 16
	hz = hy
gb:
	qg = *(*int32)(unsafe.Add(a, uint32(d8)))
	if qg == hv {
		goto gc
	}
	hA = hz + -1
	if hA == 0 {
		d9 = hx
		goto Q
	}
	d8 = d8 + 4
	hz = hA
	goto gb
gd:
	d9 = 0
	goto Q
fA:
	hw = *(*int32)(unsafe.Add(a, uint32(d7+128)))
	if hw != 0 {
		d7 = hw
		goto fz
	}
	goto gd
gc:
	ea = 1
	goto a4
fC:
	Fn8600(m, 20089860, 55, i+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	eg = ef
	goto a2
fs:
	hH = 0
	hI = *(*int32)(unsafe.Add(a, uint32(ec+8)))
	if hI < 1 {
		ef = hH
		goto R
	}
	ee = ec + 16
	hJ = hI
ge:
	qn = *(*int32)(unsafe.Add(a, uint32(ee)))
	if qn == hF {
		goto gf
	}
	hK = hJ + -1
	if hK == 0 {
		ef = hH
		goto R
	}
	ee = ee + 4
	hJ = hK
	goto ge
gg:
	ef = 0
	goto R
fu:
	hG = *(*int32)(unsafe.Add(a, uint32(ed+128)))
	if hG != 0 {
		ed = hG
		goto ft
	}
	goto gg
gf:
	eg = 1
	goto a2
fw:
	Fn8600(m, 20089860, 55, j+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fr:
	Fn11406(m, aL+4)
	a = m.M
	goto a1
fo:
	Fn8600(m, 20089860, 55, k+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	en = em
	goto aZ
fh:
	h1 = 0
	h2 = *(*int32)(unsafe.Add(a, uint32(ej+8)))
	if h2 < 1 {
		em = h1
		goto S
	}
	el = ej + 16
	h3 = h2
gh:
	qO = *(*int32)(unsafe.Add(a, uint32(el)))
	if qO == hZ {
		goto gi
	}
	h4 = h3 + -1
	if h4 == 0 {
		em = h1
		goto S
	}
	el = el + 4
	h3 = h4
	goto gh
gj:
	em = 0
	goto S
fj:
	h0 = *(*int32)(unsafe.Add(a, uint32(ek+128)))
	if h0 != 0 {
		ek = h0
		goto fi
	}
	goto gj
gi:
	en = 1
	goto aZ
gk:
	Be = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Be
	Bf = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Bf
	Bg = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Bg
	Bh = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Bh
	Fn8999(m, b+72, b+136)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h8
	oY = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = oY
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h8
	*(*int64)(unsafe.Add(a, uint32(l0))) = oY
	goto a
fm:
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = 20193232
	*(*int32)(unsafe.Add(a, uint32(bN))) = O
	h7 = 0
	*(*uint8)(unsafe.Add(a, uint32(aM)+28)) = uint8(h7)
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = bN
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(h7)
	goto gk
fc:
	X = b + 288
	qR = 20539700
	h9 = b + 136
	qS = 0
	qT = m.G0
	J = qT - 64
	m.G0 = J
	ia = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = qS
	ib = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ib
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ia
	Bi = *(*int64)(unsafe.Add(a, uint32(h9)))
	*(*int64)(unsafe.Add(a, uint32(J))) = Bi
	qU = *(*int32)(unsafe.Add(a, uint32(h9)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = qU
	ic = 20539704
	qV = *(*int32)(unsafe.Add(a, _consts[17]))
	if qV != 2 {
		goto gl
	}
	id = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = id
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ic
	Fn4273(m, ib)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[10])) = ia
	qW = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if qW == id {
		goto T
	}
	Fn8563(m)
	a = m.M
T:
	m.G0 = J + 64
	qY = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if qY != 0 {
		goto c7
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ih = qZ
	goto fd
gl:
	Fn9145(m, J+24, qR, J)
	a = m.M
	Bj = *(*int64)(unsafe.Add(a, uint32(J)+24))
	if Bj == 1 {
		Bk = *(*int64)(unsafe.Add(a, uint32(J)+56))
		*(*int64)(unsafe.Add(a, uint32(X)+32)) = Bk
		Bl = *(*int64)(unsafe.Add(a, uint32(J)+48))
		*(*int64)(unsafe.Add(a, uint32(X)+24)) = Bl
		Bm = *(*int64)(unsafe.Add(a, uint32(J)+40))
		*(*int64)(unsafe.Add(a, uint32(X)+16)) = Bm
		Bn = *(*int64)(unsafe.Add(a, uint32(J)+32))
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = Bn
		*(*int32)(unsafe.Add(a, uint32(X))) = 1
		goto T
	}
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = ie
	qX = *(*int32)(unsafe.Add(a, _consts[28]))
	if qX != 0 {
		goto gm
	}
	ig = ie
gn:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ig
	goto T
gm:
	ig = ic
	goto gn
ff:
	Fn8600(m, 20089860, 55, l+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	ra = m.G0
	n = ra - 64
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = il
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = n + 28
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = n + 8
	rb = Fn9156(m, n+16, n+40)
	a = m.M
	if rb != 0 {
		goto gp
	}
	rc = *(*int32)(unsafe.Add(a, uint32(n)+36))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = rc
	Bu = *(*int64)(unsafe.Add(a, uint32(n)+28))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = Bu
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(n+16)
	Fn8591(m, b+288, 16780778, n+40)
	a = m.M
	rd = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if rd == 0 {
		goto gq
	}
	re = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Fn12725(m, re)
	a = m.M
gq:
	in = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < in {
		goto bd
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = io
	if io != 0 {
		goto bd
	}
	Fn2144(m, aO)
	a = m.M
bd:
	m.G0 = n + 64
	Bv = *(*int64)(unsafe.Add(a, uint32(b)+288))
	rf = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = rf
	*(*int64)(unsafe.Add(a, uint32(l0))) = Bv
	goto a
gr:
	aO = *(*int32)(unsafe.Add(a, uint32(q9)+4))
	im = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < im {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = im + 1
	goto bc
fb:
	q9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.G0 = E + 80
	goto gr
gp:
	Fn8600(m, 20089860, 55, n+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	rk = m.G0
	o = rk - 64
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ip
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = o + 28
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = o + 8
	rl = Fn9156(m, o+16, o+40)
	a = m.M
	if rl != 0 {
		goto gs
	}
	rm = *(*int32)(unsafe.Add(a, uint32(o)+36))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = rm
	BA = *(*int64)(unsafe.Add(a, uint32(o)+28))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = BA
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(o+16)
	Fn8591(m, b+288, 16780778, o+40)
	a = m.M
	rn = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if rn == 0 {
		goto gt
	}
	ro = *(*int32)(unsafe.Add(a, uint32(o)+20))
	Fn12725(m, ro)
	a = m.M
gt:
	ir = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ir {
		goto bf
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = is
	if is != 0 {
		goto bf
	}
	Fn2144(m, aP)
	a = m.M
bf:
	m.G0 = o + 64
	BB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	rp = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = rp
	*(*int64)(unsafe.Add(a, uint32(l0))) = BB
	goto a
gu:
	aP = *(*int32)(unsafe.Add(a, uint32(rj)))
	iq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iq {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = iq + 1
	goto be
fa:
	rj = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.G0 = F + 80
	goto gu
gs:
	Fn8600(m, 20089860, 55, o+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	ru = m.G0
	p = ru - 64
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = it
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = p + 28
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = p + 8
	rv = Fn9156(m, p+16, p+40)
	a = m.M
	if rv != 0 {
		goto gv
	}
	rw = *(*int32)(unsafe.Add(a, uint32(p)+36))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = rw
	BG = *(*int64)(unsafe.Add(a, uint32(p)+28))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = BG
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(p+16)
	Fn8591(m, b+288, 16780778, p+40)
	a = m.M
	rx = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if rx == 0 {
		goto gw
	}
	ry = *(*int32)(unsafe.Add(a, uint32(p)+20))
	Fn12725(m, ry)
	a = m.M
gw:
	iv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iv {
		goto bh
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iw
	if iw != 0 {
		goto bh
	}
	Fn2144(m, aQ)
	a = m.M
bh:
	m.G0 = p + 64
	BH = *(*int64)(unsafe.Add(a, uint32(b)+288))
	rz = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = rz
	*(*int64)(unsafe.Add(a, uint32(l0))) = BH
	goto a
gx:
	aQ = *(*int32)(unsafe.Add(a, uint32(rt)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iu {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iu + 1
	goto bg
e9:
	rt = *(*int32)(unsafe.Add(a, uint32(G)+12))
	m.G0 = G + 80
	goto gx
gv:
	Fn8600(m, 20089860, 55, p+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e8:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bp == 0 {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bp
	ep = b + 72
	rB = m.G0
	aR = rB - 16
	m.G0 = aR
	rC = *(*int32)(unsafe.Add(a, uint32(l4)+204))
	ix = *(*int32)(unsafe.Add(a, uint32(b+288)))
	rD = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = rD
	rE = *(*int32)(unsafe.Add(a, uint32(ix)+64))
	Fn8996(m, aR+4, rE+8, l2, l3, l4)
	a = m.M
	rF = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if rF == -1 {
		goto gz
	}
	rG = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(ep)+8)) = rG
	BM = *(*int64)(unsafe.Add(a, uint32(aR)+4))
	*(*int64)(unsafe.Add(a, uint32(ep))) = BM
gA:
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = rC
	m.G0 = aR + 16
	iy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iy {
		goto i
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = iz
	if iz != 0 {
		goto i
	}
	Fn2144(m, bp)
	a = m.M
	goto i
gy:
	aS = b + 288
	rH = *(*int32)(unsafe.Add(a, uint32(l2)))
	aT = *(*int32)(unsafe.Add(a, uint32(rH+4)))
	rI = m.G0
	P = rI - 32
	m.G0 = P
	iA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iA {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = iA + 1
gB:
	iB = P + 12
	Fn8725(m, iB, aT)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = base.I64_extend_i32_u(int32(4641))<<32 | base.I64_extend_i32_u(iB)
	Fn8591(m, P, 16779855, P+24)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(P)+16))
	rJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	switch rJ + 1 {
	case 0:
		goto gC
	case 1:
		goto j
	default:
	}
	Fn12725(m, bO)
	a = m.M
j:
	iE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iE {
		goto bi
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iF
	if iF != 0 {
		goto bi
	}
	Fn2144(m, aT)
	a = m.M
bi:
	bP = Fn12722(m, 12)
	a = m.M
	if bP != 0 {
		goto gD
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gz:
	*(*int32)(unsafe.Add(a, uint32(ep))) = -1
	goto gA
gE:
	Fn9002(m, b+72, b+288)
	a = m.M
	goto i
gC:
	iC = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < iC {
		goto j
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = iD
	if iD != 0 {
		goto j
	}
	Fn2144(m, bO)
	a = m.M
	goto j
gD:
	rK = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = rK
	BN = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(bP))) = BN
	iG = 0
	*(*uint8)(unsafe.Add(a, uint32(aS)+28)) = uint8(iG)
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = 19577732
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = bP
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(iG)
	m.G0 = P + 32
	goto gE
e1:
	Fn8670(m, rP, av+8)
	a = m.M
	goto aX
e2:
	r2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(r2)+87)))
	if r3&32 != 0 {
		goto gF
	}
	iM = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741824 <= iM {
		goto gG
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = iM + 1
gG:
	aV = b + 288
	iN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iN {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = iN + 1
gH:
	bS = Fn12722(m, 8)
	a = m.M
	if bS == 0 {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(bS))) = B
	iO = 0
	*(*uint8)(unsafe.Add(a, uint32(aV)+28)) = uint8(iO)
	*(*int32)(unsafe.Add(a, uint32(aV)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = bS
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(iO)
	iP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iP {
		goto bj
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iQ
	if iQ != 0 {
		goto bj
	}
	Fn2144(m, B)
	a = m.M
bj:
	Fn9002(m, b+72, b+288)
	a = m.M
	goto b
e5:
	Fn8570(m, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e6:
	aU = b + 208
	bR = Fn12722(m, 8)
	a = m.M
	if bR != 0 {
		goto gJ
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gK:
	goto e7
gJ:
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bR))) = 19765396
	iL = 0
	*(*uint8)(unsafe.Add(a, uint32(aU)+28)) = uint8(iL)
	*(*int32)(unsafe.Add(a, uint32(aU)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(iL)
	goto gK
gF:
	aW = b + 288
	r4 = m.G0
	w = r4 - 80
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = 6
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 19598768
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 11
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 19598757
	r5 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = w + 8
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = w + 79
	if r5 != 2 {
		goto gL
	}
	iR = 20539524
gM:
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = iR
	iS = 0
gN:
	*(*int32)(unsafe.Add(a, uint32(aW))) = iS
	m.G0 = w + 80
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if r8 != 0 {
		goto cE
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	iT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iT {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = iT + 1
gO:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = r9
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = B
	iU = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iU
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iU
	Fn9607(m, b+72, b+288, l4, l3)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iV {
		goto b
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iW
	if iW != 0 {
		goto b
	}
	goto au
gI:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gP:
	BW = *(*int64)(unsafe.Add(a, uint32(w)+56))
	*(*int64)(unsafe.Add(a, uint32(aW)+32)) = BW
	BX = *(*int64)(unsafe.Add(a, uint32(w)+48))
	*(*int64)(unsafe.Add(a, uint32(aW)+24)) = BX
	BY = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = BY
	BZ = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = BZ
	iS = 1
	goto gN
gL:
	Fn8829(m, w+24, 20539520, w+64)
	a = m.M
	r6 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if r6 != 0 {
		goto gP
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	iR = r7
	goto gM
eW:
	Fn8670(m, sc, aw+8)
	a = m.M
	goto aW
eZ:
	Fn8570(m, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eQ:
	Y = b + 288
	sr = 20539680
	i2 = b + 136
	ss = 0
	st = m.G0
	K = st - 64
	m.G0 = K
	i3 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = ss
	i4 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = i4
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = i3
	B7 = *(*int64)(unsafe.Add(a, uint32(i2)))
	*(*int64)(unsafe.Add(a, uint32(K))) = B7
	su = *(*int32)(unsafe.Add(a, uint32(i2)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = su
	i5 = 20539684
	sv = *(*int32)(unsafe.Add(a, _consts[12]))
	if sv != 2 {
		goto gQ
	}
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = i6
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = i5
	Fn4273(m, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[10])) = i3
	sw = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if sw == i6 {
		goto U
	}
	Fn8563(m)
	a = m.M
U:
	m.G0 = K + 64
	sy = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if sy != 0 {
		goto c6
	}
	sz = *(*int32)(unsafe.Add(a, uint32(b)+292))
	i9 = sz
	goto eR
gQ:
	Fn9145(m, K+24, sr, K)
	a = m.M
	B8 = *(*int64)(unsafe.Add(a, uint32(K)+24))
	if B8 == 1 {
		B9 = *(*int64)(unsafe.Add(a, uint32(K)+56))
		*(*int64)(unsafe.Add(a, uint32(Y)+32)) = B9
		Ca = *(*int64)(unsafe.Add(a, uint32(K)+48))
		*(*int64)(unsafe.Add(a, uint32(Y)+24)) = Ca
		Cb = *(*int64)(unsafe.Add(a, uint32(K)+40))
		*(*int64)(unsafe.Add(a, uint32(Y)+16)) = Cb
		Cc = *(*int64)(unsafe.Add(a, uint32(K)+32))
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = Cc
		*(*int32)(unsafe.Add(a, uint32(Y))) = 1
		goto U
	}
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = i7
	sx = *(*int32)(unsafe.Add(a, _consts[30]))
	if sx != 0 {
		goto gR
	}
	i8 = i7
gS:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = i8
	goto U
gR:
	i8 = i5
	goto gS
eT:
	Fn8600(m, 20089860, 55, q+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	Fn8670(m, sI, ax+8)
	a = m.M
	goto aU
eK:
	bs = b + 72
	sV = m.G0
	s = sV - 112
	m.G0 = s
	bt = Fn2152(m, br)
	a = m.M
	if bt != 0 {
		goto gT
	}
	ji = s + 80
	Fn8616(m, ji)
	a = m.M
	Fn9002(m, bs, ji)
	a = m.M
V:
	m.G0 = s + 112
	jm = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jm {
		goto O
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jn
	if jn != 0 {
		goto O
	}
	Fn2144(m, br)
	a = m.M
	goto O
eN:
	Fn8570(m, bU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	aY = b + 136
	bV = Fn12722(m, 8)
	a = m.M
	if bV != 0 {
		goto gU
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gV:
	goto eP
gU:
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bV))) = 19765396
	jh = 0
	*(*uint8)(unsafe.Add(a, uint32(aY)+28)) = uint8(jh)
	*(*int32)(unsafe.Add(a, uint32(aY)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = bV
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(jh)
	goto gV
gT:
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = 0
	jj = Fn3114(m, bt, s+40)
	a = m.M
	if jj != 0 {
		goto gW
	}
	Fn8616(m, s+8)
	a = m.M
	sW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	sX = *(*int32)(unsafe.Add(a, uint32(s)+36))
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = sX
	Cm = *(*int64)(unsafe.Add(a, uint32(s)+28))
	*(*int64)(unsafe.Add(a, uint32(s)+60)) = Cm
	Cn = *(*int64)(unsafe.Add(a, uint32(s)+20))
	*(*int64)(unsafe.Add(a, uint32(s)+52)) = Cn
	Co = *(*int64)(unsafe.Add(a, uint32(s)+12))
	*(*int64)(unsafe.Add(a, uint32(s)+44)) = Co
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = sW
	Fn9002(m, bs, s+40)
	a = m.M
bk:
	jk = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jk {
		goto V
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jl
	if jl != 0 {
		goto V
	}
	Fn2144(m, bt)
	a = m.M
	goto V
gW:
	sY = *(*int32)(unsafe.Add(a, uint32(s)+40))
	Fn9052(m, s, l3, jj, sY)
	a = m.M
	sZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if sZ != -1 {
		s0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
		*(*int32)(unsafe.Add(a, uint32(bs)+8)) = s0
		Cp = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(bs))) = Cp
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = -1
	goto bk
W:
	ez = ey
	goto aS
eC:
	jq = 0
	jr = *(*int32)(unsafe.Add(a, uint32(ev+8)))
	if jr < 1 {
		ey = jq
		goto W
	}
	ex = ev + 16
	js = jr
gX:
	s3 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if s3 == jo {
		goto gY
	}
	jt = js + -1
	if jt == 0 {
		ey = jq
		goto W
	}
	ex = ex + 4
	js = jt
	goto gX
gZ:
	ey = 0
	goto W
eE:
	jp = *(*int32)(unsafe.Add(a, uint32(ew+128)))
	if jp != 0 {
		ew = jp
		goto eD
	}
	goto gZ
gY:
	ez = 1
	goto aS
eG:
	Fn8600(m, 20089860, 55, r+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	jB = t + 28
	Fn9137(m, jB, eA)
	a = m.M
	Cu = *(*int64)(unsafe.Add(a, uint32(t)+28))
	tm = *(*int32)(unsafe.Add(a, uint32(t)+36))
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = tm
	*(*int64)(unsafe.Add(a, uint32(t)+28)) = Cu
	Fn8600(m, 19579088, 14, jB, 19579072, 19579104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	Fn8600(m, 20089860, 55, t+47, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	Ct = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	Fn9033(m, l0, l3, Ct)
	a = m.M
	goto aR
ez:
	if aZ == 0 {
		eB = bX
		goto aQ
	}
	bY = bX
	goto eA
et:
	tw = *(*int32)(unsafe.Add(a, uint32(l3)))
	eE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(tw-eE) {
		eF = eE
		goto g0
	}
	jE = 1
	Fn8631(m, l3, eE, 4, jE, jE)
	a = m.M
	tx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eF = tx
g0:
	ty = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(ty+eF))) = 1702195828
	jF = eF + 4
	goto ev
en:
	b0 = Fn4125(m)
	a = m.M
	if b0 == 0 {
		goto eo
	}
	tB = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	tC = *(*int32)(unsafe.Add(a, _consts[2]))
	if tC == 2 {
		goto g1
	}
	Fn8564(m, bZ+47)
	a = m.M
g1:
	tD = *(*int32)(unsafe.Add(a, _consts[3]))
	if tB != tD {
		goto g2
	}
	Fn8570(m, b0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
em:
	FR = *(*float64)(unsafe.Add(a, uint32(eG)+8))
	*(*float64)(unsafe.Add(a, uint32(az)+8)) = FR
	goto ep
g2:
	bv = bZ + 8
	Fn8565(m, bv, b0)
	a = m.M
	Cv = *(*int64)(unsafe.Add(a, uint32(bv)+24))
	*(*int64)(unsafe.Add(a, uint32(az)+32)) = Cv
	Cw = *(*int64)(unsafe.Add(a, uint32(bv)+16))
	*(*int64)(unsafe.Add(a, uint32(az)+24)) = Cw
	Cx = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	*(*int64)(unsafe.Add(a, uint32(az)+16)) = Cx
	Cy = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = Cy
	o2 = 1
	goto eq
bl:
	tF = *(*int32)(unsafe.Add(a, uint32(l3)))
	eH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(tF-eH) {
		eI = eH
		goto g3
	}
	jH = 1
	Fn8631(m, l3, eH, 4, jH, jH)
	a = m.M
	tG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eI = tG
g3:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = eI + 4
	tH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(tH+eI))) = 1819047278
	goto h
g4:
	if -1 < base.I64_reinterpret_f64(bI) {
		goto g5
	}
	Fn9052(m, l0, l3, 19580168, 9)
	a = m.M
	goto h
g6:
	Fn9052(m, l0, l3, 19630217, 3)
	a = m.M
	goto h
es:
	switch jG & 255 {
	default:
		goto bl
	case 1:
		goto aP
	case 2:
		goto g4
	}
er:
	switch jG & 255 {
	default:
		goto bl
	case 1:
		goto aP
	case 2:
		goto g6
	}
g5:
	Fn9052(m, l0, l3, 19580177, 8)
	a = m.M
	goto h
eg:
	tO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn9052(m, b+288, l3, jI, tO)
	a = m.M
	tP = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if tP == -1 {
		goto g7
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tQ
	CC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = CC
	goto aO
ej:
	Fn8570(m, b1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	Fn8566(m, jJ)
	a = m.M
	goto ek
g7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	goto aO
el:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
ed:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o3
	b4 = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	b5 = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if b5 == 0 {
		goto u
	}
	jR = *(*int32)(unsafe.Add(a, uint32(b5)))
	if jR < 1073741824 {
		goto c5
	}
	goto u
d8:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o4
	b8 = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	b9 = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if b9 == 0 {
		goto y
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b9)))
	if jY < 1073741824 {
		goto c4
	}
	goto y
d3:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o5
	j4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < j4 {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = j4 + 1
g8:
	uq = m.G0
	L = uq - 80
	m.G0 = L
	ah = Fn571(m, V)
	a = m.M
	if ah != 0 {
		goto g9
	}
	cc = Fn4125(m)
	a = m.M
	if cc == 0 {
		goto ha
	}
	ur = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	us = *(*int32)(unsafe.Add(a, _consts[2]))
	if us == 2 {
		goto hb
	}
	Fn8564(m, L+79)
	a = m.M
hb:
	ut = *(*int32)(unsafe.Add(a, _consts[3]))
	if ur == ut {
		goto hc
	}
	Fn8565(m, L+40, cc)
	a = m.M
hd:
	cd = L + 40
	CE = *(*int64)(unsafe.Add(a, uint32(cd)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = CE
	CF = *(*int64)(unsafe.Add(a, uint32(cd)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = CF
	CG = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = CG
	CH = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(L))) = CH
	Fn8600(m, 19764688, 29, L, 19763416, 19764720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Z = b + 288
	j7 = 0
	uu = m.G0
	x = uu - 96
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = j7
	j8 = Fn597(m, ah, x+8)
	a = m.M
	if j8 < j7 {
		goto he
	}
	if j8 != 0 {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 2
bm:
	m.G0 = x + 96
	uA = *(*int32)(unsafe.Add(a, uint32(b)+288))
	switch uA {
	case 0:
		goto hg
	default:
	case 2:
		goto hh
	}
	CQ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = CQ
	CR = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = CR
	CS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = CS
	CT = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = CT
	uB = m.G0
	Q = uB - 32
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(Q))) = 19765996
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = b + 136
	o6 = 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(o6)%64) | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(o6)%64) | base.I64_extend_i32_u(Q)
	Fn8594(m, 16780435, Q+16, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hc:
	Fn8570(m, cc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g9:
	j5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < j5 {
		goto bn
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = j6
	if j6 != 0 {
		goto bn
	}
	Fn2144(m, V)
	a = m.M
bn:
	m.G0 = L + 80
	goto k
ha:
	Fn8566(m, L+40)
	a = m.M
	goto hd
bo:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	cf = x + 56
	CI = *(*int64)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = CI
	CJ = *(*int64)(unsafe.Add(a, uint32(x)+12))
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = CJ
	CK = *(*int64)(unsafe.Add(a, uint32(cf)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = CK
	CL = *(*int64)(unsafe.Add(a, uint32(x)+20))
	*(*int64)(unsafe.Add(a, uint32(Z)+12)) = CL
	CM = *(*int64)(unsafe.Add(a, uint32(cf)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = CM
	CN = *(*int64)(unsafe.Add(a, uint32(x)+28))
	*(*int64)(unsafe.Add(a, uint32(Z)+20)) = CN
	CO = *(*int64)(unsafe.Add(a, uint32(cf)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = CO
	CP = *(*int64)(unsafe.Add(a, uint32(x)+36))
	*(*int64)(unsafe.Add(a, uint32(Z)+28)) = CP
	uz = *(*int32)(unsafe.Add(a, uint32(x)+44))
	*(*int32)(unsafe.Add(a, uint32(Z)+36)) = uz
	goto bm
hi:
	Fn8566(m, x+56)
	a = m.M
	goto bo
hj:
	Fn8565(m, x+56, ce)
	a = m.M
	goto bo
hf:
	uy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = uy
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	goto bm
he:
	ce = Fn4125(m)
	a = m.M
	if ce == 0 {
		goto hi
	}
	uv = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	uw = *(*int32)(unsafe.Add(a, _consts[2]))
	if uw == 2 {
		goto hk
	}
	Fn8564(m, x+95)
	a = m.M
hk:
	ux = *(*int32)(unsafe.Add(a, _consts[3]))
	if uv != ux {
		goto hj
	}
	Fn8570(m, ce)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hg:
	uI = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = uI
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 120
	cg = b + 40
	ai = b + 136
	uJ = m.G0
	ch = uJ - 16
	m.G0 = ch
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if uK == 1 {
		goto hl
	}
	aA = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+1)))
	if uL == 1 {
		goto hm
	}
	uM = *(*int32)(unsafe.Add(a, uint32(aA)))
	e4 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if uM != e4 {
		e6 = e4
		goto hn
	}
	e5 = 1
	Fn8631(m, aA, e4, e5, e5, e5)
	a = m.M
	uN = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	e6 = uN
hn:
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = e6 + 1
	uO = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	uP = 44
	*(*uint8)(unsafe.Add(a, uint32(uO+e6))) = uint8(uP)
hm:
	uQ = 2
	*(*uint8)(unsafe.Add(a, uint32(cg)+1)) = uint8(uQ)
	uR = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if uR != 0 {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = -1
	uS = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	kb = *(*int32)(unsafe.Add(a, uint32(uS)+180))
	e7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	uT = *(*int32)(unsafe.Add(a, uint32(e7)))
	a1 = *(*int32)(unsafe.Add(a, uint32(uT)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kc {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = kc + 1
hp:
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = a1
	uU = Fn8694(m, kb, e7, ch+12)
	a = m.M
	kd = uU & 255
	if kd != 39 {
		ke = kd
		goto hq
	}
	uV = Fn8695(m, kb, e7)
	a = m.M
	ke = uV & 255
hq:
	kf = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kf {
		goto bp
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kg
	if kg != 0 {
		goto bp
	}
	Fn2144(m, a1)
	a = m.M
bp:
	uW = *(*int32)(unsafe.Add(a, uint32(ai)))
	uX = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	Fn9047(m, b+288, ke, uW, aA, uX)
	a = m.M
	uY = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = uY + 1
	m.G0 = ch + 16
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if uZ == -1 {
		goto hr
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u0
	CV = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = CV
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kh = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < kh {
		goto bq
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = ki
	if ki != 0 {
		goto bq
	}
	Fn2144(m, e8)
	a = m.M
bq:
	kj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kj {
		goto br
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kk
	if kk != 0 {
		goto br
	}
	Fn2144(m, ah)
	a = m.M
br:
	Fn8743(m, b+72)
	a = m.M
	goto a
hh:
	j9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < j9 {
		goto bs
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ka
	if ka != 0 {
		goto bs
	}
	Fn2144(m, ah)
	a = m.M
bs:
	CU = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = CU
	e0 = b + 288
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	if uC == 1 {
		goto hs
	}
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+1)))
	if uD == 0 {
		goto ht
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	uE = *(*int32)(unsafe.Add(a, uint32(a0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if uE != e1 {
		e3 = e1
		goto hu
	}
	e2 = 1
	Fn8631(m, a0, e1, e2, e2, e2)
	a = m.M
	uF = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	e3 = uF
hu:
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = e3 + 1
	uG = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	uH = 93
	*(*uint8)(unsafe.Add(a, uint32(uG+e3))) = uint8(uH)
ht:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn8743(m, b+72)
	a = m.M
	goto a
hs:
	Fn8672(m, 19779544, 40, 19613216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ho:
	Fn9144(m, 19581200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hl:
	Fn8672(m, 19779544, 40, 19580572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hr:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kl = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < kl {
		goto k
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = km
	if km != 0 {
		goto k
	}
	Fn2144(m, e9)
	a = m.M
	goto k
dZ:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o7
	va = m.G0
	N = va - 80
	m.G0 = N
	ks = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ks {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ks + 1
hv:
	aj = Fn571(m, W)
	a = m.M
	if aj != 0 {
		goto hw
	}
	ck = Fn4125(m)
	a = m.M
	if ck == 0 {
		goto hx
	}
	vb = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	vc = *(*int32)(unsafe.Add(a, _consts[2]))
	if vc == 2 {
		goto hy
	}
	Fn8564(m, N+79)
	a = m.M
hy:
	vd = *(*int32)(unsafe.Add(a, _consts[3]))
	if vb == vd {
		goto hz
	}
	Fn8565(m, N+40, ck)
	a = m.M
hA:
	cl = N + 40
	CW = *(*int64)(unsafe.Add(a, uint32(cl)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = CW
	CX = *(*int64)(unsafe.Add(a, uint32(cl)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = CX
	CY = *(*int64)(unsafe.Add(a, uint32(cl)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = CY
	CZ = *(*int64)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(N))) = CZ
	Fn8600(m, 19764736, 35, N, 19763416, 19764772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aa = b + 288
	kv = 0
	ve = m.G0
	y = ve - 96
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = kv
	kw = Fn597(m, aj, y+8)
	a = m.M
	if kw < kv {
		goto hB
	}
	if kw != 0 {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 2
bt:
	m.G0 = y + 96
	vk = *(*int32)(unsafe.Add(a, uint32(b)+288))
	switch vk {
	case 0:
		goto hD
	default:
	case 2:
		goto hE
	}
	C8 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C8
	C9 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C9
	Da = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Da
	Db = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Db
	vl = m.G0
	R = vl - 32
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(R))) = 19766048
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b + 136
	o8 = 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(o8)%64) | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(o8)%64) | base.I64_extend_i32_u(R)
	Fn8594(m, 16780435, R+16, 19766088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hz:
	Fn8570(m, ck)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hw:
	kt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kt {
		goto bu
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ku
	if ku != 0 {
		goto bu
	}
	Fn2144(m, W)
	a = m.M
bu:
	m.G0 = N + 80
	goto l
hx:
	Fn8566(m, N+40)
	a = m.M
	goto hA
bv:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1
	cn = y + 56
	C0 = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = C0
	C1 = *(*int64)(unsafe.Add(a, uint32(y)+12))
	*(*int64)(unsafe.Add(a, uint32(aa)+4)) = C1
	C2 = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = C2
	C3 = *(*int64)(unsafe.Add(a, uint32(y)+20))
	*(*int64)(unsafe.Add(a, uint32(aa)+12)) = C3
	C4 = *(*int64)(unsafe.Add(a, uint32(cn)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = C4
	C5 = *(*int64)(unsafe.Add(a, uint32(y)+28))
	*(*int64)(unsafe.Add(a, uint32(aa)+20)) = C5
	C6 = *(*int64)(unsafe.Add(a, uint32(cn)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = C6
	C7 = *(*int64)(unsafe.Add(a, uint32(y)+36))
	*(*int64)(unsafe.Add(a, uint32(aa)+28)) = C7
	vj = *(*int32)(unsafe.Add(a, uint32(y)+44))
	*(*int32)(unsafe.Add(a, uint32(aa)+36)) = vj
	goto bt
hF:
	Fn8566(m, y+56)
	a = m.M
	goto bv
hG:
	Fn8565(m, y+56, cm)
	a = m.M
	goto bv
hC:
	vi = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = vi
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	goto bt
hB:
	cm = Fn4125(m)
	a = m.M
	if cm == 0 {
		goto hF
	}
	vf = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	vg = *(*int32)(unsafe.Add(a, _consts[2]))
	if vg == 2 {
		goto hH
	}
	Fn8564(m, y+95)
	a = m.M
hH:
	vh = *(*int32)(unsafe.Add(a, _consts[3]))
	if vf != vh {
		goto hG
	}
	Fn8570(m, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hD:
	vs = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = vs
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 120
	co = b + 40
	ak = b + 136
	vt = m.G0
	cp = vt - 16
	m.G0 = cp
	vu = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if vu == 1 {
		goto hI
	}
	aB = *(*int32)(unsafe.Add(a, uint32(co)+4))
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(co)+1)))
	if vv == 1 {
		goto hJ
	}
	vw = *(*int32)(unsafe.Add(a, uint32(aB)))
	fj = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if vw != fj {
		fl = fj
		goto hK
	}
	fk = 1
	Fn8631(m, aB, fj, fk, fk, fk)
	a = m.M
	vx = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	fl = vx
hK:
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = fl + 1
	vy = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	vz = 44
	*(*uint8)(unsafe.Add(a, uint32(vy+fl))) = uint8(vz)
hJ:
	vA = 2
	*(*uint8)(unsafe.Add(a, uint32(co)+1)) = uint8(vA)
	vB = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if vB != 0 {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = -1
	vC = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(vC)+180))
	fm = *(*int32)(unsafe.Add(a, uint32(ak)))
	vD = *(*int32)(unsafe.Add(a, uint32(fm)))
	a3 = *(*int32)(unsafe.Add(a, uint32(vD)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kA {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = kA + 1
hM:
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = a3
	vE = Fn8694(m, kz, fm, cp+12)
	a = m.M
	kB = vE & 255
	if kB != 39 {
		kC = kB
		goto hN
	}
	vF = Fn8695(m, kz, fm)
	a = m.M
	kC = vF & 255
hN:
	kD = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kD {
		goto bw
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kE
	if kE != 0 {
		goto bw
	}
	Fn2144(m, a3)
	a = m.M
bw:
	vG = *(*int32)(unsafe.Add(a, uint32(ak)))
	vH = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	Fn9047(m, b+288, kC, vG, aB, vH)
	a = m.M
	vI = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = vI + 1
	m.G0 = cp + 16
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if vJ == -1 {
		goto hO
	}
	vK = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vK
	Dd = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Dd
	fn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kF = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < kF {
		goto bx
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = kG
	if kG != 0 {
		goto bx
	}
	Fn2144(m, fn)
	a = m.M
bx:
	kH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kH {
		goto by
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kI
	if kI != 0 {
		goto by
	}
	Fn2144(m, aj)
	a = m.M
by:
	Fn8743(m, b+72)
	a = m.M
	goto a
hE:
	kx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kx {
		goto bz
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ky
	if ky != 0 {
		goto bz
	}
	Fn2144(m, aj)
	a = m.M
bz:
	Dc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Dc
	ff = b + 288
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	if vm == 1 {
		goto hP
	}
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+1)))
	if vn == 0 {
		goto hQ
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	vo = *(*int32)(unsafe.Add(a, uint32(a2)))
	fg = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if vo != fg {
		fi = fg
		goto hR
	}
	fh = 1
	Fn8631(m, a2, fg, fh, fh, fh)
	a = m.M
	vp = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	fi = vp
hR:
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = fi + 1
	vq = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	vr = 93
	*(*uint8)(unsafe.Add(a, uint32(vq+fi))) = uint8(vr)
hQ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn8743(m, b+72)
	a = m.M
	goto a
hP:
	Fn8672(m, 19779544, 40, 19613216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hL:
	Fn9144(m, 19581200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hI:
	Fn8672(m, 19779544, 40, 19580572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hO:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kJ = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < kJ {
		goto l
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = kK
	if kK != 0 {
		goto l
	}
	Fn2144(m, fo)
	a = m.M
	goto l
dV:
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(cq))) = 19765396
	kL = 0
	*(*uint8)(unsafe.Add(a, uint32(a4)+28)) = uint8(kL)
	*(*int32)(unsafe.Add(a, uint32(a4)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = cq
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(kL)
	goto aK
dT:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o9
	ct = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	cu = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if cu == 0 {
		goto C
	}
	kR = *(*int32)(unsafe.Add(a, uint32(cu)))
	if kR < 1073741824 {
		goto c3
	}
	goto C
M:
	vW = *(*int32)(unsafe.Add(a, uint32(O+8)))
	kU = vW
	goto dN
dO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
dH:
	Fn8570(m, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = kV
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = fw
	v3 = *(*int32)(unsafe.Add(a, uint32(fw)+8))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = v3
	kW = kV
	goto dJ
dF:
	Fn8566(m, a5+8)
	a = m.M
	goto dI
dK:
	Do = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b))) = Do
	v5 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v5
	Fn9611(m, b+288, b, l4, l3)
	a = m.M
	v6 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if v6 != -1 {
		v7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v7
		Dp = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Dp
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
aI:
	wg = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	wh = 123
	*(*uint8)(unsafe.Add(a, uint32(wg+fC))) = uint8(wh)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fC + 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(l3)<<32 | 256
	wi = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if wi == 3 {
		goto bA
	}
	wj = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	switch wj {
	default:
	case 2:
		goto hS
	case 3:
		goto bA
	}
	wk = 0
	wl = 2
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(wl)
	cy = Fn12722(m, 112)
	a = m.M
	if cy == wk {
		goto hT
	}
	wm = 32
	*(*uint8)(unsafe.Add(a, uint32(cy)+8)) = uint8(wm)
	*(*int64)(unsafe.Add(a, uint32(cy))) = 4294967297
	wn = 0
	wo = 3
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(wo)
	*(*int32)(unsafe.Add(a, _consts[32])) = cy
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	wp = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if fx != wp {
		goto bB
	}
	k3 = ag
hU:
	wq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if wq == -1 {
		goto c2
	}
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fD
	wr = Fn1785(m, k3, b+76, b+136, b+288, fD)
	a = m.M
	if wr == 0 {
		goto hV
	}
	ws = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ws + -1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+136))
	k4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < k4 {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = k4 + 1
hW:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+288))
	k5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < k5 {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = k5 + 1
hX:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	Fn8830(m, b+288, b+244, l4)
	a = m.M
	wt = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if wt != 1 {
		goto hY
	}
	Dq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	Dr = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Dr
	Ds = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Ds
	Dt = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Dt
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Dq
	Fn9002(m, b+40, b+136)
	a = m.M
m:
	lm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < lm {
		goto bC
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ln
	if ln != 0 {
		goto bC
	}
	Fn2144(m, ac)
	a = m.M
bC:
	lo = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lo {
		goto bD
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lp
	if lp != 0 {
		goto bD
	}
	Fn2144(m, ab)
	a = m.M
bD:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	lq = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < lq {
		goto bE
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = lr
	if lr != 0 {
		goto bE
	}
	Fn2144(m, fQ)
	a = m.M
bE:
	w2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if w2 == -1 {
		goto G
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w3
	DA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = DA
	goto a
hZ:
	wf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fC = wf
	goto aI
dC:
	k0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	wa = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	k1 = 8
	k2 = k0 << 1
	if uint32(fz) < uint32(k2) {
		goto h0
	}
	fA = fz
h1:
	if uint32(fA) < uint32(k1) {
		goto h2
	}
	fB = fA
h3:
	Fn8635(m, aC+4, k0, wa, fB, cx, cx)
	a = m.M
	wb = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if wb != 1 {
		goto h4
	}
	wc = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	wd = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	Fn8633(m, wc, wd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h0:
	fA = k2
	goto h1
h2:
	fB = k1
	goto h3
h4:
	we = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = fB
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = we
	m.G0 = aC + 16
	goto hZ
hS:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hT:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	w6 = m.G0
	am = w6 - 32
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 19590536
	w7 = 1
	*(*uint16)(unsafe.Add(a, uint32(am)+28)) = uint16(w7)
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = am + 12
	Fn11145(m, am+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h5:
	goto bB
c:
	lw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < lw {
		goto bF
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = lx
	if lx != 0 {
		goto bF
	}
	Fn2144(m, ac)
	a = m.M
bF:
	ly = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ly {
		goto bG
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lz
	if lz != 0 {
		goto bG
	}
	Fn2144(m, ab)
	a = m.M
bG:
	w4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	lA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	w5 = *(*int32)(unsafe.Add(a, uint32(lA)+8))
	if w4 == w5 {
		k3 = lA
		goto hU
	}
	goto h5
h6:
	cE = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = ld
	cF = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = le
	if cF == 0 {
		goto X
	}
	ls = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ls {
		goto X
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = lt
	if lt != 0 {
		goto X
	}
	Fn2144(m, cF)
	a = m.M
X:
	if cE == 0 {
		goto c
	}
	lu = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < lu {
		goto c
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = lv
	if lv != 0 {
		goto c
	}
	Fn2144(m, cE)
	a = m.M
	goto c
hY:
	wE = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if wE != 1 {
		goto c
	}
	wF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ld = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	wG = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = wG
	le = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = wF
	cA = b + 288
	cB = b + 120
	wH = *(*int32)(unsafe.Add(a, _consts[32]))
	lf = 8
	lg = wH + lf
	wI = m.G0
	u = wI - 80
	m.G0 = u
	Fn9148(m, u+lf, lg, b+244, l4)
	a = m.M
	wJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if wJ != 1 {
		goto h7
	}
	Du = *(*int64)(unsafe.Add(a, uint32(u)+16))
	Dv = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(u)+72)) = Dv
	Dw = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+64)) = Dw
	Dx = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = Dx
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = Du
	Fn9002(m, cA, u+48)
	a = m.M
bH:
	m.G0 = u + 80
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if w0 == -1 {
		goto h6
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w1
	Dz = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Dz
	cC = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = ld
	cD = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = le
	if cD == 0 {
		goto Y
	}
	li = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < li {
		goto Y
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = lj
	if lj != 0 {
		goto Y
	}
	Fn2144(m, cD)
	a = m.M
Y:
	if cC == 0 {
		goto m
	}
	lk = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < lk {
		goto m
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = ll
	if ll != 0 {
		goto m
	}
	Fn2144(m, cC)
	a = m.M
	goto m
hV:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k6 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < k6 {
		goto bI
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = k7
	if k7 != 0 {
		goto bI
	}
	Fn2144(m, fE)
	a = m.M
bI:
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if k8&1 != 0 {
		goto c1
	}
	if k8&65280 == 0 {
		goto G
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	wu = *(*int32)(unsafe.Add(a, uint32(ad)))
	fF = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if wu != fF {
		fJ = fF
		goto bJ
	}
	cz = 1
	wv = m.G0
	aD = wv - 16
	m.G0 = aD
	fG = cz + fF
	if uint32(cz) <= uint32(fG) {
		goto h8
	}
	k9 = 0
	Fn8633(m, k9, k9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = fJ + 1
	wC = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	wD = 125
	*(*uint8)(unsafe.Add(a, uint32(wC+fJ))) = uint8(wD)
	goto G
h9:
	wB = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fJ = wB
	goto bJ
h8:
	la = *(*int32)(unsafe.Add(a, uint32(ad)))
	ww = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	lb = 8
	lc = la << 1
	if uint32(fG) < uint32(lc) {
		goto ia
	}
	fH = fG
ib:
	if uint32(fH) < uint32(lb) {
		goto ic
	}
	fI = fH
id:
	Fn8635(m, aD+4, la, ww, fI, cz, cz)
	a = m.M
	wx = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if wx != 1 {
		goto ie
	}
	wy = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	wz = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	Fn8633(m, wy, wz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ia:
	fH = lc
	goto ib
ic:
	fI = lb
	goto id
ie:
	wA = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	*(*int32)(unsafe.Add(a, uint32(ad))) = fI
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = wA
	m.G0 = aD + 16
	goto h9
ig:
	Fn8672(m, 19779544, 40, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h7:
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if wK == 1 {
		goto ig
	}
	wL = *(*int32)(unsafe.Add(a, uint32(u)+20))
	lh = *(*int32)(unsafe.Add(a, uint32(u)+16))
	wM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	H = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+1)))
	if wN == 1 {
		goto ih
	}
	wO = *(*int32)(unsafe.Add(a, uint32(H)))
	fK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if wO != fK {
		fM = fK
		goto ii
	}
	fL = 1
	Fn8631(m, H, fK, fL, fL, fL)
	a = m.M
	wP = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fM = wP
ii:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = fM + 1
	wQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	wR = 44
	*(*uint8)(unsafe.Add(a, uint32(wQ+fM))) = uint8(wR)
ih:
	wS = 2
	*(*uint8)(unsafe.Add(a, uint32(cB)+1)) = uint8(wS)
	Fn9052(m, u+8, H, lh, wL)
	a = m.M
	wT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if wT != -1 {
		goto ij
	}
	wU = *(*int32)(unsafe.Add(a, uint32(H)))
	fN = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if wU != fN {
		fP = fN
		goto ik
	}
	fO = 1
	Fn8631(m, H, fN, fO, fO, fO)
	a = m.M
	wV = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fP = wV
ik:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = fP + 1
	wW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	wX = 58
	*(*uint8)(unsafe.Add(a, uint32(wW+fP))) = uint8(wX)
	Fn8996(m, u+8, lg, b+32, H, l4)
	a = m.M
	wY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if wY == -1 {
		goto il
	}
ij:
	wZ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = wZ
	Dy = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(cA))) = Dy
im:
	if 4294967293 < uint32(wM+-1) {
		goto bH
	}
	Fn12725(m, lh)
	a = m.M
	goto bH
il:
	*(*int32)(unsafe.Add(a, uint32(cA))) = -1
	goto im
dv:
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(cG))) = 19765396
	lB = 0
	*(*uint8)(unsafe.Add(a, uint32(a6)+28)) = uint8(lB)
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = cG
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(lB)
	goto aH
dq:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = pc
	cK = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	cL = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if cL == 0 {
		goto H
	}
	lM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if lM < 1073741824 {
		goto c0
	}
	goto H
dk:
	cM = Fn12722(m, a8)
	a = m.M
	if cM == 0 {
		goto in
	}
	if a8 == 0 {
		goto io
	}
	base.MemoryCopy(m, cM, fU, a8)
io:
	Fn9052(m, lP, l3, cM, a8)
	a = m.M
	Fn12725(m, cM)
	a = m.M
	goto dl
in:
	Fn8633(m, 1, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	xB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if xB == 0 {
		goto a
	}
	Fn12726(m, fU)
	a = m.M
	goto a
de:
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = 0
	lS = Fn3114(m, bx, v+40)
	a = m.M
	if lS != 0 {
		goto ip
	}
	Fn8616(m, v+8)
	a = m.M
	xE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	xF = *(*int32)(unsafe.Add(a, uint32(v)+36))
	*(*int32)(unsafe.Add(a, uint32(v)+68)) = xF
	DG = *(*int64)(unsafe.Add(a, uint32(v)+28))
	*(*int64)(unsafe.Add(a, uint32(v)+60)) = DG
	DH = *(*int64)(unsafe.Add(a, uint32(v)+20))
	*(*int64)(unsafe.Add(a, uint32(v)+52)) = DH
	DI = *(*int64)(unsafe.Add(a, uint32(v)+12))
	*(*int64)(unsafe.Add(a, uint32(v)+44)) = DI
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = xE
	Fn9002(m, bw, v+40)
	a = m.M
bK:
	lT = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < lT {
		goto L
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = lU
	if lU != 0 {
		goto L
	}
	Fn2144(m, bx)
	a = m.M
	goto L
ip:
	xG = *(*int32)(unsafe.Add(a, uint32(v)+40))
	Fn9052(m, v, l3, lS, xG)
	a = m.M
	xH = *(*int32)(unsafe.Add(a, uint32(v)))
	if xH != -1 {
		xI = *(*int32)(unsafe.Add(a, uint32(v)+8))
		*(*int32)(unsafe.Add(a, uint32(bw)+8)) = xI
		DJ = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(bw))) = DJ
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = -1
	goto bK
df:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
da:
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+197)))
	if xW != 0 {
		goto iq
	}
	xX = *(*int32)(unsafe.Add(a, uint32(l2)))
	bc = *(*int32)(unsafe.Add(a, uint32(xX)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741824 <= mb {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = mb + 1
ir:
	mc = b + 136
	Fn8725(m, mc, bc)
	a = m.M
	pf = 32
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(int32(4641))<<(uint(pf)%64) | base.I64_extend_i32_u(mc)
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = base.I64_extend_i32_u(int32(4606))<<(uint(pf)%64) | base.I64_extend_i32_u(int32(19598976))
	cS = b + 108
	md = 16779854
	fV = b + 288
	me = 1
	if fV&me == 0 {
		goto is
	}
	aE = int32(uint32(fV) >> 1)
	if aE == 0 {
		fW = me
		goto bL
	}
	cT = Fn12722(m, aE)
	a = m.M
	if cT == 0 {
		goto it
	}
	if aE == 0 {
		fW = cT
		goto bL
	}
	base.MemoryCopy(m, cT, md, aE)
	fW = cT
bL:
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = fW
	*(*int32)(unsafe.Add(a, uint32(cS))) = aE
iu:
	xY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	switch xY + 1 {
	case 0:
		goto iv
	case 1:
		goto n
	default:
	}
	Fn12725(m, cU)
	a = m.M
n:
	mh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < mh {
		goto bM
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = mi
	if mi != 0 {
		goto bM
	}
	Fn2144(m, bc)
	a = m.M
bM:
	fX = b + 108
	xZ = m.G0
	cV = xZ - 16
	m.G0 = cV
	*(*int64)(unsafe.Add(a, uint32(cV)+8)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(fX)
	Fn8591(m, b+288, 16780778, cV+8)
	a = m.M
	x0 = *(*int32)(unsafe.Add(a, uint32(fX)))
	if x0 == 0 {
		goto iw
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	Fn12725(m, x1)
	a = m.M
iw:
	m.G0 = cV + 16
	x2 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x2
	DU = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = DU
	goto a
ix:
	Fn8570(m, cN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
db:
	cN = Fn4125(m)
	a = m.M
	if cN == 0 {
		goto iy
	}
	xN = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	xO = *(*int32)(unsafe.Add(a, _consts[2]))
	if xO == 2 {
		goto iz
	}
	Fn8564(m, ba+47)
	a = m.M
iz:
	xP = *(*int32)(unsafe.Add(a, _consts[3]))
	if xN == xP {
		goto ix
	}
	Fn8565(m, ba+8, cN)
	a = m.M
iA:
	cO = ba + 8
	DL = *(*int64)(unsafe.Add(a, uint32(cO)+24))
	*(*int64)(unsafe.Add(a, uint32(a9)+32)) = DL
	DM = *(*int64)(unsafe.Add(a, uint32(cO)+16))
	*(*int64)(unsafe.Add(a, uint32(a9)+24)) = DM
	DN = *(*int64)(unsafe.Add(a, uint32(cO)+8))
	*(*int64)(unsafe.Add(a, uint32(a9)+16)) = DN
	DO = *(*int64)(unsafe.Add(a, uint32(cO)))
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = DO
	lX = 1
	goto dc
iy:
	Fn8566(m, ba+8)
	a = m.M
	goto iA
dd:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cP
	cQ = b + 40
	xS = m.G0
	cR = xS - 16
	m.G0 = cR
	lY = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	xT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	bb = *(*int32)(unsafe.Add(a, uint32(xT)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lZ {
		goto iB
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = lZ + 1
iB:
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = bb
	xU = Fn8694(m, lY, cQ, cR+12)
	a = m.M
	l5 = xU & 255
	if l5 != 39 {
		l6 = l5
		goto iC
	}
	xV = Fn8695(m, lY, cQ)
	a = m.M
	l6 = xV & 255
iC:
	l7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < l7 {
		goto bN
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = l8
	if l8 != 0 {
		goto bN
	}
	Fn2144(m, bb)
	a = m.M
bN:
	Fn9047(m, l0, l6, cQ, l3, l4)
	a = m.M
	m.G0 = cR + 16
	l9 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < l9 {
		goto a
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ma
	if ma != 0 {
		goto a
	}
	Fn2144(m, cP)
	a = m.M
	goto a
iq:
	x3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn8773(m, b+288, x3)
	a = m.M
	x4 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	mj = *(*int32)(unsafe.Add(a, uint32(b)+292))
	x5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn9052(m, l0, l3, mj, x5)
	a = m.M
	if x4 < 1 {
		goto a
	}
	Fn12726(m, mj)
	a = m.M
	goto a
it:
	Fn8633(m, 1, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
is:
	Fn8591(m, cS, md, fV)
	a = m.M
	goto iu
iv:
	mf = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < mf {
		goto n
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = mg
	if mg != 0 {
		goto n
	}
	Fn2144(m, cU)
	a = m.M
	goto n
iD:
	Fn8570(m, cW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	cW = Fn4125(m)
	a = m.M
	if cW == 0 {
		goto iE
	}
	yd = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	ye = *(*int32)(unsafe.Add(a, _consts[2]))
	if ye == 2 {
		goto iF
	}
	Fn8564(m, be+47)
	a = m.M
iF:
	yf = *(*int32)(unsafe.Add(a, _consts[3]))
	if yd == yf {
		goto iD
	}
	Fn8565(m, be+8, cW)
	a = m.M
iG:
	cX = be + 8
	D8 = *(*int64)(unsafe.Add(a, uint32(cX)+24))
	*(*int64)(unsafe.Add(a, uint32(bd)+32)) = D8
	D9 = *(*int64)(unsafe.Add(a, uint32(cX)+16))
	*(*int64)(unsafe.Add(a, uint32(bd)+24)) = D9
	Ea = *(*int64)(unsafe.Add(a, uint32(cX)+8))
	*(*int64)(unsafe.Add(a, uint32(bd)+16)) = Ea
	Eb = *(*int64)(unsafe.Add(a, uint32(cX)))
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = Eb
	mm = 1
	goto cX
iE:
	Fn8566(m, be+8)
	a = m.M
	goto iG
cY:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ao = b + 296
	fZ = 0
iH:
	ae = b + 288
	mv = 0
	yj = m.G0
	z = yj - 96
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = mv
	mw = Fn597(m, aF, z+8)
	a = m.M
	if mw < mv {
		goto iI
	}
	if mw != 0 {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 2
bO:
	m.G0 = z + 96
	mx = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if mx == 2 {
		goto iK
	}
	yp = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Ep = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Ep
	Eq = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Eq
	Er = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Er
	Es = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Es
	if mx&1 == 0 {
		goto iL
	}
	Et = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Et
	Eu = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Eu
	Ev = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Ev
	Ew = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Ew
	Fn8999(m, b+136, b+288)
	a = m.M
	Ex = *(*int64)(unsafe.Add(a, uint32(b)+136))
	yq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = yq
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ex
Z:
	mQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < mQ {
		goto bP
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = mR
	if mR != 0 {
		goto bP
	}
	Fn2144(m, aF)
	a = m.M
bP:
	bA = b + 40
	da = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if da == 0 {
		goto aa
	}
	mS = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < mS {
		goto aa
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = mT
	if mT != 0 {
		goto aa
	}
	Fn2144(m, da)
	a = m.M
aa:
	db = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	if db == 0 {
		goto ab
	}
	mU = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < mU {
		goto ab
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = mV
	if mV != 0 {
		goto ab
	}
	Fn2144(m, db)
	a = m.M
ab:
	yV = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	if yV == 0 {
		goto o
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bA)+28))
	dd = *(*int32)(unsafe.Add(a, uint32(bA)+24))
	if dd == 0 {
		goto ac
	}
	mW = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < mW {
		goto ac
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = mX
	if mX != 0 {
		goto ac
	}
	Fn2144(m, dd)
	a = m.M
ac:
	if dc == 0 {
		goto o
	}
	mY = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < mY {
		goto o
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = mZ
	if mZ != 0 {
		goto o
	}
	Fn2144(m, dc)
	a = m.M
o:
	goto a
bQ:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1
	c3 = z + 56
	Eh = *(*int64)(unsafe.Add(a, uint32(c3)))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = Eh
	Ei = *(*int64)(unsafe.Add(a, uint32(z)+12))
	*(*int64)(unsafe.Add(a, uint32(ae)+4)) = Ei
	Ej = *(*int64)(unsafe.Add(a, uint32(c3)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = Ej
	Ek = *(*int64)(unsafe.Add(a, uint32(z)+20))
	*(*int64)(unsafe.Add(a, uint32(ae)+12)) = Ek
	El = *(*int64)(unsafe.Add(a, uint32(c3)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = El
	Em = *(*int64)(unsafe.Add(a, uint32(z)+28))
	*(*int64)(unsafe.Add(a, uint32(ae)+20)) = Em
	En = *(*int64)(unsafe.Add(a, uint32(c3)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = En
	Eo = *(*int64)(unsafe.Add(a, uint32(z)+36))
	*(*int64)(unsafe.Add(a, uint32(ae)+28)) = Eo
	yo = *(*int32)(unsafe.Add(a, uint32(z)+44))
	*(*int32)(unsafe.Add(a, uint32(ae)+36)) = yo
	goto bO
iM:
	Fn8566(m, z+56)
	a = m.M
	goto bQ
iN:
	Fn8565(m, z+56, c2)
	a = m.M
	goto bQ
iJ:
	yn = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = yn
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	goto bO
iI:
	c2 = Fn4125(m)
	a = m.M
	if c2 == 0 {
		goto iM
	}
	yk = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	yl = *(*int32)(unsafe.Add(a, _consts[2]))
	if yl == 2 {
		goto iO
	}
	Fn8564(m, z+95)
	a = m.M
iO:
	ym = *(*int32)(unsafe.Add(a, _consts[3]))
	if yk != ym {
		goto iN
	}
	Fn8570(m, c2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	m0 = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < m0 {
		goto bS
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = m1
	if m1 != 0 {
		goto bS
	}
	Fn2144(m, f9)
	a = m.M
bS:
	fZ = fZ + 1
	goto iH
iP:
	Fn8743(m, b+288)
	a = m.M
	goto bR
iL:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = yp
	Fn8790(m, b+288, b+40, fZ)
	a = m.M
	yy = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if yy != 1 {
		goto iQ
	}
	Ez = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Ez
	EA = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = EA
	EB = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = EB
	EC = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = EC
	Fn8999(m, b+120, b+136)
	a = m.M
	ED = *(*int64)(unsafe.Add(a, uint32(b)+120))
	yz = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = yz
	*(*int64)(unsafe.Add(a, uint32(l0))) = ED
iR:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	mO = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < mO {
		goto Z
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = mP
	if mP != 0 {
		goto Z
	}
	Fn2144(m, f8)
	a = m.M
	goto Z
iK:
	my = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < my {
		goto bT
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = mz
	if mz != 0 {
		goto bT
	}
	Fn2144(m, aF)
	a = m.M
bT:
	Ey = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Ey
	f0 = b + 288
	yr = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	if yr == 1 {
		goto iS
	}
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(f0)+1)))
	if ys == 0 {
		goto iT
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	yt = *(*int32)(unsafe.Add(a, uint32(bf)))
	f1 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if yt != f1 {
		f3 = f1
		goto iU
	}
	f2 = 1
	Fn8631(m, bf, f1, f2, f2, f2)
	a = m.M
	yu = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	f3 = yu
iU:
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = f3 + 1
	yv = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	yw = 93
	*(*uint8)(unsafe.Add(a, uint32(yv+f3))) = uint8(yw)
iT:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bz = b + 40
	c4 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	if c4 == 0 {
		goto ad
	}
	mA = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < mA {
		goto ad
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = mB
	if mB != 0 {
		goto ad
	}
	Fn2144(m, c4)
	a = m.M
ad:
	c5 = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if c5 == 0 {
		goto ae
	}
	mC = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < mC {
		goto ae
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = mD
	if mD != 0 {
		goto ae
	}
	Fn2144(m, c5)
	a = m.M
ae:
	yx = *(*int32)(unsafe.Add(a, uint32(bz)+20))
	if yx == 0 {
		goto p
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bz)+28))
	c7 = *(*int32)(unsafe.Add(a, uint32(bz)+24))
	if c7 == 0 {
		goto af
	}
	mE = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < mE {
		goto af
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = mF
	if mF != 0 {
		goto af
	}
	Fn2144(m, c7)
	a = m.M
af:
	if c6 == 0 {
		goto p
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < mG {
		goto p
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = mH
	if mH != 0 {
		goto p
	}
	Fn2144(m, c6)
	a = m.M
p:
	goto a
iS:
	Fn8672(m, 19779544, 40, 19613216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iQ:
	yA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if yA != 1 {
		goto bR
	}
	yB = *(*int32)(unsafe.Add(a, uint32(b)+296))
	EE = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	yC = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = yC
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = yB
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = EE
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 244
	c8 = b + 32
	ap = b + 120
	yD = m.G0
	c9 = yD - 16
	m.G0 = c9
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if yE == 1 {
		goto iV
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+1)))
	if yF == 1 {
		goto iW
	}
	yG = *(*int32)(unsafe.Add(a, uint32(aG)))
	f4 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if yG != f4 {
		f6 = f4
		goto iX
	}
	f5 = 1
	Fn8631(m, aG, f4, f5, f5, f5)
	a = m.M
	yH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	f6 = yH
iX:
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = f6 + 1
	yI = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	yJ = 44
	*(*uint8)(unsafe.Add(a, uint32(yI+f6))) = uint8(yJ)
iW:
	yK = 2
	*(*uint8)(unsafe.Add(a, uint32(c8)+1)) = uint8(yK)
	yL = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if yL != 0 {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = -1
	yM = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	mI = *(*int32)(unsafe.Add(a, uint32(yM)+180))
	f7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	yN = *(*int32)(unsafe.Add(a, uint32(f7)))
	bg = *(*int32)(unsafe.Add(a, uint32(yN)+4))
	mJ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mJ {
		goto iZ
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = mJ + 1
iZ:
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = bg
	yO = Fn8694(m, mI, f7, c9+12)
	a = m.M
	mK = yO & 255
	if mK != 39 {
		mL = mK
		goto i0
	}
	yP = Fn8695(m, mI, f7)
	a = m.M
	mL = yP & 255
i0:
	mM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mM {
		goto bU
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = mN
	if mN != 0 {
		goto bU
	}
	Fn2144(m, bg)
	a = m.M
bU:
	yQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	yR = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	Fn9047(m, b+136, mL, yQ, aG, yR)
	a = m.M
	yS = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = yS + 1
	m.G0 = c9 + 16
	yT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if yT == -1 {
		goto iP
	}
	yU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = yU
	EF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = EF
	Fn8743(m, b+288)
	a = m.M
	goto iR
iY:
	Fn9144(m, 19581200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iV:
	Fn8672(m, 19779544, 40, 19580572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i1:
	Fn8570(m, de)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	de = Fn4125(m)
	a = m.M
	if de == 0 {
		goto i2
	}
	yX = *(*int32)(unsafe.Add(a, uint32(de)+4))
	yY = *(*int32)(unsafe.Add(a, _consts[2]))
	if yY == 2 {
		goto i3
	}
	Fn8564(m, bi+47)
	a = m.M
i3:
	yZ = *(*int32)(unsafe.Add(a, _consts[3]))
	if yX == yZ {
		goto i1
	}
	Fn8565(m, bi+8, de)
	a = m.M
i4:
	df = bi + 8
	EK = *(*int64)(unsafe.Add(a, uint32(df)+24))
	*(*int64)(unsafe.Add(a, uint32(bh)+32)) = EK
	EL = *(*int64)(unsafe.Add(a, uint32(df)+16))
	*(*int64)(unsafe.Add(a, uint32(bh)+24)) = EL
	EM = *(*int64)(unsafe.Add(a, uint32(df)+8))
	*(*int64)(unsafe.Add(a, uint32(bh)+16)) = EM
	EN = *(*int64)(unsafe.Add(a, uint32(df)))
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = EN
	m6 = 1
	goto cT
i2:
	Fn8566(m, bi+8)
	a = m.M
	goto i4
cU:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+292))
	aq = b + 296
	ga = 0
i5:
	af = b + 288
	nf = 0
	y3 = m.G0
	A = y3 - 96
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = nf
	ng = Fn597(m, aH, A+8)
	a = m.M
	if ng < nf {
		goto i6
	}
	if ng != 0 {
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 2
bV:
	m.G0 = A + 96
	nh = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if nh == 2 {
		goto i8
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	E1 = *(*int64)(unsafe.Add(a, uint32(aq)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E1
	E2 = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E2
	E3 = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E3
	E4 = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E4
	if nh&1 == 0 {
		goto i9
	}
	E5 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E5
	E6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = E6
	E7 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E7
	E8 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E8
	Fn8999(m, b+136, b+288)
	a = m.M
	E9 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	za = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = za
	*(*int64)(unsafe.Add(a, uint32(l0))) = E9
ag:
	nA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < nA {
		goto bW
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = nB
	if nB != 0 {
		goto bW
	}
	Fn2144(m, aH)
	a = m.M
bW:
	bD = b + 40
	ds = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	if ds == 0 {
		goto ah
	}
	nC = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < nC {
		goto ah
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = nD
	if nD != 0 {
		goto ah
	}
	Fn2144(m, ds)
	a = m.M
ah:
	dt = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	if dt == 0 {
		goto ai
	}
	nE = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < nE {
		goto ai
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = nF
	if nF != 0 {
		goto ai
	}
	Fn2144(m, dt)
	a = m.M
ai:
	zF = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	if zF == 0 {
		goto q
	}
	du = *(*int32)(unsafe.Add(a, uint32(bD)+28))
	dv = *(*int32)(unsafe.Add(a, uint32(bD)+24))
	if dv == 0 {
		goto aj
	}
	nG = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < nG {
		goto aj
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = nH
	if nH != 0 {
		goto aj
	}
	Fn2144(m, dv)
	a = m.M
aj:
	if du == 0 {
		goto q
	}
	nI = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < nI {
		goto q
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = nJ
	if nJ != 0 {
		goto q
	}
	Fn2144(m, du)
	a = m.M
q:
	goto a
bX:
	*(*int32)(unsafe.Add(a, uint32(af))) = 1
	dl = A + 56
	ET = *(*int64)(unsafe.Add(a, uint32(dl)))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = ET
	EU = *(*int64)(unsafe.Add(a, uint32(A)+12))
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = EU
	EV = *(*int64)(unsafe.Add(a, uint32(dl)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = EV
	EW = *(*int64)(unsafe.Add(a, uint32(A)+20))
	*(*int64)(unsafe.Add(a, uint32(af)+12)) = EW
	EX = *(*int64)(unsafe.Add(a, uint32(dl)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = EX
	EY = *(*int64)(unsafe.Add(a, uint32(A)+28))
	*(*int64)(unsafe.Add(a, uint32(af)+20)) = EY
	EZ = *(*int64)(unsafe.Add(a, uint32(dl)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = EZ
	E0 = *(*int64)(unsafe.Add(a, uint32(A)+36))
	*(*int64)(unsafe.Add(a, uint32(af)+28)) = E0
	y8 = *(*int32)(unsafe.Add(a, uint32(A)+44))
	*(*int32)(unsafe.Add(a, uint32(af)+36)) = y8
	goto bV
ja:
	Fn8566(m, A+56)
	a = m.M
	goto bX
jb:
	Fn8565(m, A+56, dk)
	a = m.M
	goto bX
i7:
	y7 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = y7
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	goto bV
i6:
	dk = Fn4125(m)
	a = m.M
	if dk == 0 {
		goto ja
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	y5 = *(*int32)(unsafe.Add(a, _consts[2]))
	if y5 == 2 {
		goto jc
	}
	Fn8564(m, A+95)
	a = m.M
jc:
	y6 = *(*int32)(unsafe.Add(a, _consts[3]))
	if y4 != y6 {
		goto jb
	}
	Fn8570(m, dk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+244))
	nK = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < nK {
		goto bZ
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = nL
	if nL != 0 {
		goto bZ
	}
	Fn2144(m, gk)
	a = m.M
bZ:
	ga = ga + 1
	goto i5
jd:
	Fn8743(m, b+288)
	a = m.M
	goto bY
i9:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = y9
	Fn8790(m, b+288, b+40, ga)
	a = m.M
	zi = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if zi != 1 {
		goto je
	}
	Fb = *(*int64)(unsafe.Add(a, uint32(aq)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Fb
	Fc = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Fc
	Fd = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Fd
	Fe = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Fe
	Fn8999(m, b+120, b+136)
	a = m.M
	Ff = *(*int64)(unsafe.Add(a, uint32(b)+120))
	zj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = zj
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ff
jf:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ny = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < ny {
		goto ag
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = nz
	if nz != 0 {
		goto ag
	}
	Fn2144(m, gj)
	a = m.M
	goto ag
i8:
	ni = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ni {
		goto b0
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = nj
	if nj != 0 {
		goto b0
	}
	Fn2144(m, aH)
	a = m.M
b0:
	Fa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Fa
	gb = b + 288
	zb = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	if zb == 1 {
		goto jg
	}
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+1)))
	if zc == 0 {
		goto jh
	}
	bj = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	zd = *(*int32)(unsafe.Add(a, uint32(bj)))
	gc = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if zd != gc {
		ge = gc
		goto ji
	}
	gd = 1
	Fn8631(m, bj, gc, gd, gd, gd)
	a = m.M
	ze = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	ge = ze
ji:
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = ge + 1
	zf = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	zg = 93
	*(*uint8)(unsafe.Add(a, uint32(zf+ge))) = uint8(zg)
jh:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bC = b + 40
	dm = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if dm == 0 {
		goto ak
	}
	nk = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < nk {
		goto ak
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = nl
	if nl != 0 {
		goto ak
	}
	Fn2144(m, dm)
	a = m.M
ak:
	dn = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if dn == 0 {
		goto al
	}
	nm = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < nm {
		goto al
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = nn
	if nn != 0 {
		goto al
	}
	Fn2144(m, dn)
	a = m.M
al:
	zh = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	if zh == 0 {
		goto r
	}
	do = *(*int32)(unsafe.Add(a, uint32(bC)+28))
	dp = *(*int32)(unsafe.Add(a, uint32(bC)+24))
	if dp == 0 {
		goto am
	}
	no = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < no {
		goto am
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = np
	if np != 0 {
		goto am
	}
	Fn2144(m, dp)
	a = m.M
am:
	if do == 0 {
		goto r
	}
	nq = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < nq {
		goto r
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = nr
	if nr != 0 {
		goto r
	}
	Fn2144(m, do)
	a = m.M
r:
	goto a
jg:
	Fn8672(m, 19779544, 40, 19613216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
je:
	zk = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if zk != 1 {
		goto bY
	}
	zl = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fg = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	zm = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = zm
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = zl
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Fg
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 244
	dq = b + 32
	ar = b + 120
	zn = m.G0
	dr = zn - 16
	m.G0 = dr
	zo = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if zo == 1 {
		goto jj
	}
	aI = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+1)))
	if zp == 1 {
		goto jk
	}
	zq = *(*int32)(unsafe.Add(a, uint32(aI)))
	gf = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if zq != gf {
		gh = gf
		goto jl
	}
	gg = 1
	Fn8631(m, aI, gf, gg, gg, gg)
	a = m.M
	zr = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	gh = zr
jl:
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = gh + 1
	zs = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	zt = 44
	*(*uint8)(unsafe.Add(a, uint32(zs+gh))) = uint8(zt)
jk:
	zu = 2
	*(*uint8)(unsafe.Add(a, uint32(dq)+1)) = uint8(zu)
	zv = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if zv != 0 {
		goto jm
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = -1
	zw = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	ns = *(*int32)(unsafe.Add(a, uint32(zw)+180))
	gi = *(*int32)(unsafe.Add(a, uint32(ar)))
	zx = *(*int32)(unsafe.Add(a, uint32(gi)))
	bk = *(*int32)(unsafe.Add(a, uint32(zx)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < nt {
		goto jn
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = nt + 1
jn:
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = bk
	zy = Fn8694(m, ns, gi, dr+12)
	a = m.M
	nu = zy & 255
	if nu != 39 {
		nv = nu
		goto jo
	}
	zz = Fn8695(m, ns, gi)
	a = m.M
	nv = zz & 255
jo:
	nw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < nw {
		goto b1
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = nx
	if nx != 0 {
		goto b1
	}
	Fn2144(m, bk)
	a = m.M
b1:
	zA = *(*int32)(unsafe.Add(a, uint32(ar)))
	zB = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	Fn9047(m, b+136, nv, zA, aI, zB)
	a = m.M
	zC = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = zC + 1
	m.G0 = dr + 16
	zD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if zD == -1 {
		goto jd
	}
	zE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = zE
	Fh = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Fh
	Fn8743(m, b+288)
	a = m.M
	goto jf
jm:
	Fn9144(m, 19581200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jj:
	Fn8672(m, 19779544, 40, 19580572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	if 1073741823 < gw {
		goto b2
	}
	oc = gw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = oc
	if oc != 0 {
		goto b2
	}
	Fn2144(m, I)
	a = m.M
b2:
	Fp = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Fp
	gx = b + 288
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(gx))))
	if z5 == 1 {
		goto jp
	}
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(gx)+1)))
	if z6 == 0 {
		goto jq
	}
	bm = *(*int32)(unsafe.Add(a, uint32(gx)+4))
	z7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	gy = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if z7 != gy {
		gA = gy
		goto jr
	}
	gz = 1
	Fn8631(m, bm, gy, gz, gz, gz)
	a = m.M
	z8 = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	gA = z8
jr:
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = gA + 1
	z9 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	Aa = 93
	*(*uint8)(unsafe.Add(a, uint32(z9+gA))) = uint8(Aa)
jq:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bF = b + 72
	dD = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	if dD == 0 {
		goto an
	}
	od = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < od {
		goto an
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = oe
	if oe != 0 {
		goto an
	}
	Fn2144(m, dD)
	a = m.M
an:
	dE = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	if dE == 0 {
		goto ao
	}
	of = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < of {
		goto ao
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = og
	if og != 0 {
		goto ao
	}
	Fn2144(m, dE)
	a = m.M
ao:
	Ab = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	if Ab == 0 {
		goto s
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bF)+28))
	dG = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	if dG == 0 {
		goto ap
	}
	oh = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < oh {
		goto ap
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = oi
	if oi != 0 {
		goto ap
	}
	Fn2144(m, dG)
	a = m.M
ap:
	if dF == 0 {
		goto s
	}
	oj = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < oj {
		goto s
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = ok
	if ok != 0 {
		goto s
	}
	Fn2144(m, dF)
	a = m.M
s:
	goto a
js:
	z4 = *(*int32)(unsafe.Add(a, uint32(I)))
	gw = z4
	goto aA
b3:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n9 = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < n9 {
		goto b4
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = oa
	if oa != 0 {
		goto b4
	}
	Fn2144(m, gv)
	a = m.M
b4:
	ob = gm + 1
	if nP != ob {
		gm = ob
		gn = gn + 4
		goto cO
	}
	goto js
jt:
	Fn8743(m, b+288)
	a = m.M
	goto b3
cQ:
	zI = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if zI != 1 {
		goto b3
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	zK = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = zK
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = zJ
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Fn
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 32
	dx = b + 120
	as = b + 40
	zL = m.G0
	dy = zL - 16
	m.G0 = dy
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if zM == 1 {
		goto ju
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	zN = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+1)))
	if zN == 1 {
		goto jv
	}
	zO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	gq = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if zO != gq {
		gs = gq
		goto jw
	}
	gr = 1
	Fn8631(m, aJ, gq, gr, gr, gr)
	a = m.M
	zP = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	gs = zP
jw:
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = gs + 1
	zQ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	zR = 44
	*(*uint8)(unsafe.Add(a, uint32(zQ+gs))) = uint8(zR)
jv:
	zS = 2
	*(*uint8)(unsafe.Add(a, uint32(dx)+1)) = uint8(zS)
	zT = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if zT != 0 {
		goto jx
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = -1
	zU = *(*int32)(unsafe.Add(a, uint32(as)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(zU)+180))
	gt = *(*int32)(unsafe.Add(a, uint32(as)))
	zV = *(*int32)(unsafe.Add(a, uint32(gt)))
	bl = *(*int32)(unsafe.Add(a, uint32(zV)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < nS {
		goto jy
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = nS + 1
jy:
	*(*int32)(unsafe.Add(a, uint32(dy)+12)) = bl
	zW = Fn8694(m, nR, gt, dy+12)
	a = m.M
	nT = zW & 255
	if nT != 39 {
		nU = nT
		goto jz
	}
	zX = Fn8695(m, nR, gt)
	a = m.M
	nU = zX & 255
jz:
	nV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < nV {
		goto b5
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = nW
	if nW != 0 {
		goto b5
	}
	Fn2144(m, bl)
	a = m.M
b5:
	zY = *(*int32)(unsafe.Add(a, uint32(as)))
	zZ = *(*int32)(unsafe.Add(a, uint32(as)+8))
	Fn9047(m, b+136, nU, zY, aJ, zZ)
	a = m.M
	z0 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = z0 + 1
	m.G0 = dy + 16
	z1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if z1 == -1 {
		goto jt
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z2
	Fo = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Fo
	Fn8743(m, b+288)
	a = m.M
	goto cR
jx:
	Fn9144(m, 19581200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ju:
	Fn8672(m, 19779544, 40, 19580572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jp:
	Fn8672(m, 19779544, 40, 19613216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	if 1073741823 < gM {
		goto b6
	}
	oN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = oN
	if oN != 0 {
		goto b6
	}
	Fn2144(m, C)
	a = m.M
b6:
	Fx = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Fx
	gN = b + 288
	AC = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	if AC == 1 {
		goto jA
	}
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(gN)+1)))
	if AD == 0 {
		goto jB
	}
	bo = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	AE = *(*int32)(unsafe.Add(a, uint32(bo)))
	gO = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if AE != gO {
		gQ = gO
		goto jC
	}
	gP = 1
	Fn8631(m, bo, gO, gP, gP, gP)
	a = m.M
	AF = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	gQ = AF
jC:
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = gQ + 1
	AG = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	AH = 93
	*(*uint8)(unsafe.Add(a, uint32(AG+gQ))) = uint8(AH)
jB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bH = b + 72
	dO = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	if dO == 0 {
		goto aq
	}
	oO = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < oO {
		goto aq
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = oP
	if oP != 0 {
		goto aq
	}
	Fn2144(m, dO)
	a = m.M
aq:
	dP = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	if dP == 0 {
		goto ar
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < oQ {
		goto ar
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = oR
	if oR != 0 {
		goto ar
	}
	Fn2144(m, dP)
	a = m.M
ar:
	AI = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	if AI == 0 {
		goto t
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bH)+28))
	dR = *(*int32)(unsafe.Add(a, uint32(bH)+24))
	if dR == 0 {
		goto as
	}
	oS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < oS {
		goto as
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = oT
	if oT != 0 {
		goto as
	}
	Fn2144(m, dR)
	a = m.M
as:
	if dQ == 0 {
		goto t
	}
	oU = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < oU {
		goto t
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = oV
	if oV != 0 {
		goto t
	}
	Fn2144(m, dQ)
	a = m.M
t:
	goto a
jD:
	AB = *(*int32)(unsafe.Add(a, uint32(C)))
	gM = AB
	goto aw
b7:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	oI = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < oI {
		goto b8
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = oJ
	if oJ != 0 {
		goto b8
	}
	Fn2144(m, gL)
	a = m.M
b8:
	oK = gE + 1
	oL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(gC) < uint32(oL) {
		goto jE
	}
	oM = oL
jF:
	if uint32(oK) < uint32(oM) {
		gD = gD + 4
		gE = oK
		goto cJ
	}
	goto jD
jG:
	Fn8743(m, b+288)
	a = m.M
	goto b7
cL:
	Af = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if Af != 1 {
		goto b7
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fv = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	Ah = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = Ah
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = Ag
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Fv
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 32
	dI = b + 120
	at = b + 40
	Ai = m.G0
	dJ = Ai - 16
	m.G0 = dJ
	Aj = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if Aj == 1 {
		goto jH
	}
	aK = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	Ak = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+1)))
	if Ak == 1 {
		goto jI
	}
	Al = *(*int32)(unsafe.Add(a, uint32(aK)))
	gG = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if Al != gG {
		gI = gG
		goto jJ
	}
	gH = 1
	Fn8631(m, aK, gG, gH, gH, gH)
	a = m.M
	Am = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	gI = Am
jJ:
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = gI + 1
	An = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	Ao = 44
	*(*uint8)(unsafe.Add(a, uint32(An+gI))) = uint8(Ao)
jI:
	Ap = 2
	*(*uint8)(unsafe.Add(a, uint32(dI)+1)) = uint8(Ap)
	Aq = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if Aq != 0 {
		goto jK
	}
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = -1
	Ar = *(*int32)(unsafe.Add(a, uint32(at)+8))
	oq = *(*int32)(unsafe.Add(a, uint32(Ar)+180))
	gJ = *(*int32)(unsafe.Add(a, uint32(at)))
	As = *(*int32)(unsafe.Add(a, uint32(gJ)))
	bn = *(*int32)(unsafe.Add(a, uint32(As)+4))
	or = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < or {
		goto jL
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = or + 1
jL:
	*(*int32)(unsafe.Add(a, uint32(dJ)+12)) = bn
	At = Fn8694(m, oq, gJ, dJ+12)
	a = m.M
	os = At & 255
	if os != 39 {
		ot = os
		goto jM
	}
	Au = Fn8695(m, oq, gJ)
	a = m.M
	ot = Au & 255
jM:
	ou = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ou {
		goto b9
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ov
	if ov != 0 {
		goto b9
	}
	Fn2144(m, bn)
	a = m.M
b9:
	Av = *(*int32)(unsafe.Add(a, uint32(at)))
	Aw = *(*int32)(unsafe.Add(a, uint32(at)+8))
	Fn9047(m, b+136, ot, Av, aK, Aw)
	a = m.M
	Ax = *(*int32)(unsafe.Add(a, uint32(at)+4))
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = Ax + 1
	m.G0 = dJ + 16
	Ay = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Ay == -1 {
		goto jG
	}
	Az = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Az
	Fw = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Fw
	Fn8743(m, b+288)
	a = m.M
	goto cM
jK:
	Fn9144(m, 19581200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jH:
	Fn8672(m, 19779544, 40, 19580572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jE:
	oM = gC
	goto jF
jA:
	Fn8672(m, 19779544, 40, 19613216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
}
func Fn10546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var og, oh, e, oi, dt, r, gs, gt, oj, ok, bQ, ol, bR, bS, du, gu int32
	var aH, gv, om, dv, dw, dx, dy, gw, dz, gx, gy, on, gz, dA, bT, dB int32
	var bU, gA, gB, gC, gD, bV, bW, oo, op, gE, aj, gF, gG, gH, gI, gJ int32
	var dC, gK, oq, gL, or, aI, os, gM, dD, ot, gN, dE, gO, bX, dF, gP int32
	var dG, gQ, gR, gS, aJ, gT, ou, ov, bY, ow, ox, gU, gV, gW, oy, gX int32
	var gY, gZ, bZ, oz, g0, b0, bg, g1, oA, dH, oB, oC, g2, oD, aK, oE int32
	var oF, g3, bh, oG, by, oH, oI, g4, g5, g6, bi, g7, b1, g8, aL, oJ int32
	var oK, oL, dI, g9, ha, hb, hc, s, hd, he, oM, oN, b2, oO, b3, b4 int32
	var dJ, hf, aM, hg, oP, dK, dL, dM, dN, hh, dO, hi, hj, oQ, hk, hl int32
	var hm, hn, ho, d, D, R, b, oR, E, hp, oS, b5, b6, n, oT, hq int32
	var aN, oU, w, H, bz, y, hr, oV, hs, ht, dP, hu, hv, hw, hx, oW int32
	var hy, hz, hA, dQ, b7, b8, dR, hB, oX, ak, hC, oY, dS, dT, dU, oZ int32
	var o0, dV, dW, dX, hD, hE, hF, hG, hH, dY, hI, hJ, hK, hL, dZ, al int32
	var bj, hM, hN, o1, o2, hO, o3, o4, d0, d1, d2, o5, o6, d3, d4, d5 int32
	var hP, hQ, hR, hS, hT, d6, hU, hV, hW, o7, hX, o8, o9, b9, hY, S int32
	var bA, hZ, pa, h0, d7, pb, h1, d8, d9, pc, pd, pe, h2, h3, h4, h5 int32
	var am, ea, an, bk, h6, h7, pf, pg, h8, ph, pi, h9, eb, ec, pj, pk int32
	var pl, ia, ib, pm, pn, ic, id, po, ca, ie, F, ed, ig, o, G, pp int32
	var pq, pr, ps, pt, pu, pv, ee, pw, px, py, pz, pA, ef, pB, cb, pC int32
	var aO, eg, ih, pD, ii, eh, ij, pE, pF, pG, pH, pI, pJ, ik, bB, pK int32
	var cc, cd, pL, aP, ei, il, ej, im, pM, in, ek, el, pN, pO, pP, pQ int32
	var pR, pS, pT, io, em, ip, en, eo, iq, ir, is, ce, it, iu, pU, pV int32
	var iv, iw, ix, pW, iy, pX, pY, iz, iA, iB, ep, pZ, iC, p0, eq, p1 int32
	var cf, p2, aQ, er, iD, p3, iE, es, iF, p4, p5, p6, p7, p8, p9, iG int32
	var bC, qa, cg, ch, qb, aR, et, iH, eu, iI, qc, iJ, ev, ew, qd, qe int32
	var qf, qg, qh, qi, qj, iK, ex, iL, ey, ez, iM, iN, iO, eA, qk, aS int32
	var eB, iP, ql, iQ, eC, qm, qn, qo, qp, qq, iR, ci, iS, cj, iT, eD int32
	var iU, qr, qs, iV, iW, iX, iY, qt, t, iZ, i0, qu, qv, ck, qw, cl int32
	var cm, eE, i1, aT, i2, qx, eF, eG, eH, eI, i3, eJ, i4, q, qy, i5 int32
	var i6, qz, qA, cn, qB, co, cp, eK, i7, aU, i8, qC, eL, eM, eN, eO int32
	var i9, eP, ja, jb, jc, qD, qE, eQ, qF, cq, qG, aV, eR, jd, qH, je int32
	var eS, qI, qJ, qK, qL, qM, jf, bD, bl, cr, qN, bm, jg, qO, cs, qP int32
	var qQ, qR, ct, jh, ji, jj, jk, qS, qT, qU, qV, jl, bE, qW, cu, cv int32
	var qX, aW, eT, jm, eU, jn, qY, jo, eV, eW, qZ, q0, q1, q2, q3, q4 int32
	var q5, jp, eX, jq, eY, eZ, jr, js, jt, cw, ju, jv, q6, q7, jw, jx int32
	var jy, q8, q9, bF, e0, ra, u, jz, jA, rb, rc, cx, rd, cy, cz, e1 int32
	var jB, aX, jC, re, e2, e3, e4, e5, jD, e6, jE, jF, jG, rf, rg, rh int32
	var e7, ri, cA, rj, aY, e8, jH, rk, jI, e9, rl, rm, rn, ro, rp, jJ int32
	var jK, rq, fa, rr, rs, p, jL, z, jM, jN, rt, fb, jO, jP, cB, jQ int32
	var jR, jS, ru, rv, bG, cC, rw, bn, rx, cD, ry, rz, rA, cE, jT, jU int32
	var jV, jW, rB, jX, jY, rC, jZ, bH, rD, cF, cG, rE, aZ, fc, j0, fd int32
	var j1, rF, j2, fe, ff, rG, rH, rI, rJ, rK, rL, rM, j3, fg, j4, fh int32
	var fi, j5, j6, j7, j8, j9, ka, fj, rN, a0, fk, kb, rO, kc, fl, rP int32
	var rQ, rR, rS, rT, kd, cH, ke, cI, kf, fm, kg, rU, rV, kh, ki, kj int32
	var kk, kl, km, kn, ko, rW, ao, rX, kp, cJ, rY, kq, kr, C, ks, kt int32
	var rZ, ku, ap, r0, a1, kv, kw, kx, fn, r1, ky, cK, r2, r3, cL, kz int32
	var kA, kB, kC, fo, r4, a2, fp, kD, r5, kE, fq, r6, r7, r8, r9, sa int32
	var cM, kF, bo, kG, kH, kI, kJ, kK, sb, fr, sc, cN, sd, a3, fs, kL int32
	var se, kM, ft, sf, sg, sh, si, fu, sj, kN, fv, cO, kO, fw, sk, a4 int32
	var kP, kQ, sl, sm, cP, sn, so, kR, kS, kT, sp, sq, kU, kV, kW, kX int32
	var sr, kY, ss, st, su, sv, sw, a5, kZ, k0, bI, bp, sx, bq, k1, sy int32
	var cQ, sz, sA, sB, cR, k2, k3, k4, k5, sC, k6, sD, fx, sE, cS, sF int32
	var a6, fy, k7, sG, k8, fz, k9, sH, sI, sJ, sK, sL, sM, sN, sO, la int32
	var sP, sQ, lb, lc, ld, v, le, lf, sR, sS, cT, sT, cU, cV, fA, lg int32
	var a7, lh, sU, fB, fC, fD, fE, li, fF, lj, sV, fG, sW, cW, sX, a8 int32
	var fH, lk, sY, ll, fI, sZ, s0, s1, s2, s3, lm, s4, s5, cX, cY, s6 int32
	var s7, ln, aq, lo, lp, lq, lr, ls, fJ, lt, s8, lu, s9, T, ta, U int32
	var tb, tc, lv, td, I, fK, te, tf, tg, th, fL, ti, tj, lw, cZ, tk int32
	var tl, tm, tn, br, lx, ly, to, tp, tq, tr, c0, lz, ts, lA, A, tt int32
	var bs, c1, lB, tu, tv, c2, tw, lC, lD, tx, ty, lE, lF, tz, lG, bJ int32
	var tA, c3, c4, tB, a9, fM, lH, fN, lI, tC, lJ, fO, fP, tD, tE, tF int32
	var tG, tH, tI, tJ, lK, fQ, lL, fR, fS, lM, lN, tK, tL, c5, lO, lP int32
	var lQ, lR, fT, tM, ba, fU, lS, tN, lT, fV, tO, tP, tQ, tR, tS, c6 int32
	var lU, bt, lV, lW, c7, lX, lY, lZ, l4, l5, l6, l7, l8, tT, l9, bK int32
	var tU, c8, c9, tV, bb, fW, ma, fX, mb, tW, mc, fY, fZ, tX, tY, tZ int32
	var t0, t1, t2, t3, md, f0, me, f1, f2, mf, mg, mh, da, mi, mj, t4 int32
	var t5, mk, ml, mm, V, t6, t7, mn, t8, J, f3, t9, ua, ub, uc, f4 int32
	var ud, ue, mo, db, uf, ug, uh, ui, bu, mp, mq, uj, uk, ul, um, dc int32
	var mr, un, ms, B, uo, bv, dd, mt, up, uq, de, ur, mu, mv, us, ut int32
	var mw, mx, my, x, c, mz, bc, f5, mA, mB, mC, mD, mE, df, mF, uu int32
	var uv, uw, mG, bL, mH, mI, ar, ux, K, uy, uz, bw, mJ, dg, f6, bx int32
	var f7, uA, dh, uB, bd, f8, mK, uC, mL, f9, uD, uE, uF, uG, uH, mM int32
	var mN, ga, mO, uI, uJ, uK, mP, mQ, mR, mS, gb, mT, di, uL, uM, mU int32
	var mV, mW, uN, mX, mY, mZ, gc, m0, uO, L, uP, gd, bM, ge, m1, gf int32
	var gg, dj, gh, uQ, m2, gi, gj, m3, uR, m4, m5, m6, uS, m7, uT, m8 int32
	var uU, dk, uV, m9, uW, uX, gk, na, nb, nc, be, nd, uY, uZ, dl, u0 int32
	var u1, ne, nf, ng, u2, nh, ni, nj, nk, gl, nl, nm, u3, as, u4, nn int32
	var no, np, dm, W, gm, gn, bN, nq, gp, nr, gq, ns, nt, nu, bf, nv int32
	var u5, u6, dn, u7, u8, nw, nx, ny, u9, nz, nA, X, nB, nC, gr, nD int32
	var do, va, vb, nE, nF, nG, vc, at int32
	var vd, ve, vf, vg, vh, vi, bO, bP, f, g, h, i, j, k, l, Y int64
	var au, Z, dp, nH, aa, av, nI, ab, aw, N, ac, dq, ax, dr, nJ, ad int64
	var ay, nK, ae, az, O, aA, af, aB, ag, aC, P, aD, ah, aE, ai, aF int64
	var Q, aG, vj, vk, nL, vl, vm, vn, vo, vp, vq, vr, vs, vt, vu, vv int64
	var vw, vx, vy, vz, vA, vB, ds, vC, vD, vE, vF, vG, nM, nN, nO, nP int64
	var nQ, vH, vI, vJ, vK, vL, nR, vM, nS, nT, nU, nV, vN, vO, vP, vQ int64
	var vR, vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6 int64
	var v7, v8, nW, v9, nX, nY, nZ, n0, wa, wb, wc, wd, we, wf, wg, wh int64
	var wi, wj, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, wu, wv, ww, wx int64
	var wy, wz, wA, wB, wC, wD, wE, wF, wG, wH, wI, wJ, wK, wL, wM, wN int64
	var wO, wP, wQ, wR, wS, wT, wU, wV, n1, n2, n3, n4, n5, wW, wX, wY int64
	var wZ, w0, w1, w2, w3, w4, w5, w6, w7, w8, w9, xa, xb, xc, xd, xe int64
	var xf, xg, xh, xi, xj, xk, xl, n6, xm, xn, xo, xp, xq, xr, xs, xt int64
	var xu, xv, xw, xx, xy, xz, xA, xB, xC, n7, xD, xE, xF, xG, xH, xI int64
	var xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY int64
	var xZ, x0, x1, x2, n8, n9, oa, ob, x3, x4, x5, x6, oc, od, oe, of int64
	var x7, x8, x9, ya int64
	var yb, yc, yd, ye, yf, yg float64
	_, _, _, _, _, _, _, _, _, _ = on, oH, oQ, rf, sb, sM, sN, sO, uw, uy
	og = 0
	oh = m.G0
	e = oh - 576
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(og)
	oi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if oi == -2147483641 {
		goto bb
	}
	dt = Fn12723(m, 72)
	a = m.M
	if dt == 0 {
		goto bc
	}
	r = e + 344
	gs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gs < 0 {
		goto bd
	}
	gt = 3
be:
	switch gt {
	default:
	case 1:
		goto bf
	case 2:
		goto bg
	case 3:
		goto bh
	case 4:
		goto bi
	case 5:
		goto bj
	case 6:
		goto bk
	case 7:
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = -2147483648
e:
	gy = e + 416
	Fn10560(m, gy, e+344)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+472)) = -1
	on = 0
	ve = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(e)+432)) = ve
	vf = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(e)+440)) = vf
	vg = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(e)+448)) = vg
	vh = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(e)+456)) = vh
	vi = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(e)+464)) = vi
	gz = 72
	base.MemoryCopy(m, dt, gy, gz)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dt
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 4294967296
	dA = Fn12723(m, gz)
	a = m.M
	if dA != 0 {
		goto bm
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = at + 576
	return
n:
	nB = *(*int32)(unsafe.Add(a, uint32(X)+296))
	nC = *(*int32)(unsafe.Add(a, uint32(X)+300))
	if nC == 0 {
		goto bn
	}
	gr = nB
	nD = nC
bo:
	do = *(*int32)(unsafe.Add(a, uint32(gr)))
	va = 0
	vb = *(*int32)(unsafe.Add(a, _consts[10]))
	if va < vb {
		goto bp
	}
	Fn8601(m, do)
	a = m.M
w:
	nG = nD + -1
	if nG != 0 {
		gr = gr + 4
		nD = nG
		goto bo
	}
bn:
	vc = *(*int32)(unsafe.Add(a, uint32(X)+292))
	if vc == 0 {
		at = X
		goto d
	}
	Fn12726(m, nB)
	a = m.M
	at = X
	goto d
G:
	hk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if hk == 0 {
		x = l0
		c = e
		mz = bT
		bc = aI
		f5 = b0
		goto H
	}
	hl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hm = 1
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	ho = *(*int32)(unsafe.Add(a, uint32(bT)))
	d = l0
	D = l2
	R = l3
	b = e
	oR = bT
	E = aI
	hp = bZ
	oS = b0
	b5 = e + 496
	b6 = e + 536
	n = hl
	oT = hl + hk*76
	hq = bZ & hm
	aN = hn
	oU = base.B2i32(uint32(hm) < uint32(bZ)) & hn
	w = e + 472
	H = e + 432
	bz = e + 176 | 4
	y = e + 360
	hr = e + 236
	oV = e + 156
	hs = ho
	ht = ho + 12
bq:
	dP = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uint32(dP) < 2 {
		goto br
	}
	hu = n + 32
	hv = 0
	hw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hx = base.B2i32(hq == hv) & base.B2i32(hw != hv)
	if uint32(hp) < 2 {
		S = hu
		bA = hx
		goto p
	}
	oW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dQ = hw
	b7 = hu
	b8 = hx
	dR = oW
bs:
	if dQ == 0 {
		S = b7
		bA = b8
		goto p
	}
	hB = *(*int32)(unsafe.Add(a, uint32(hs+16)))
	if hB == 0 {
		S = b7
		bA = b8
		goto p
	}
	oX = *(*int32)(unsafe.Add(a, uint32(ht)))
	ak = dR
bt:
	hC = ak + 24
	oY = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	dT = hB << 5
bu:
	dU = oX + dT
	oZ = *(*int32)(unsafe.Add(a, uint32(dU+-24)))
	if oZ != dS {
		goto bv
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(dU+-28)))
	dV = 0
	if dS == dV {
		dY = dV
		goto I
	}
	dW = o0
	dX = oY
	hD = dS
bw:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if hE != hF {
		goto bx
	}
	hG = 1
	hH = hD + -1
	if hH != 0 {
		dW = dW + hG
		dX = dX + hG
		hD = hH
		goto bw
	}
	dY = dV
I:
	if dY == 0 {
		goto by
	}
bv:
	hI = dT + -32
	if hI != 0 {
		dT = hI
		goto bu
	}
f:
	if hC != dR+dQ*24 {
		ak = hC
		goto bt
	}
	S = b7
	bA = b8
p:
	if bA != 0 {
		goto J
	}
	hZ = b + 416
	pa = *(*int32)(unsafe.Add(a, uint32(ht)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hs+16)))
	d7 = 0
	if h0 == d7 {
		F = d7
		goto c
	}
	pb = *(*int32)(unsafe.Add(a, uint32(S)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(S)+20))
	d8 = h0 << 5
bz:
	d9 = pa + d8
	pc = *(*int32)(unsafe.Add(a, uint32(d9+-24)))
	if pc != h1 {
		goto bA
	}
	pd = *(*int32)(unsafe.Add(a, uint32(d9+-28)))
	pe = Fn12675(m, pd, pb, h1)
	a = m.M
	if pe == 0 {
		goto bB
	}
bA:
	h2 = d8 + -32
	if h2 != 0 {
		d8 = h2
		goto bz
	}
	F = d7
c:
	*(*int32)(unsafe.Add(a, uint32(hZ))) = -1
	*(*int32)(unsafe.Add(a, uint32(hZ)+4)) = F
	ed = *(*int32)(unsafe.Add(a, uint32(b)+420))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if ig != -1 {
		goto bC
	}
	if ed == 0 {
		goto J
	}
	o = ed
	G = S
K:
	pp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if pp == 0 {
		goto bD
	}
	pq = *(*int32)(unsafe.Add(a, uint32(G+16)))
	pr = *(*int32)(unsafe.Add(a, uint32(G+20)))
	Fn10336(m, b+64, pq, pr)
	a = m.M
bD:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(n)+72)))
	switch ps {
	default:
	case 2:
		goto bE
	case 3:
		goto bF
	case 4:
		goto bG
	case 5:
		goto bH
	}
	pt = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn10249(m, b+176, pt+8, o, R)
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(b)+176))
	switch pu + 1 {
	case 0:
		goto bI
	case 1:
		goto bJ
	default:
	}
	vx = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = vy
	vz = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(d))) = vB
b:
	nn = b
	no = 1
	np = E
bK:
	dm = 0
	W = nn
	gm = 1
	gn = no
	bN = np
L:
	if gm == 0 {
		goto x
	}
	nq = *(*int32)(unsafe.Add(a, uint32(W)+64))
	if nq == 0 {
		goto x
	}
	gp = *(*int32)(unsafe.Add(a, uint32(W)+68))
	if gp == 0 {
		goto x
	}
	nr = gp << 3
	if nr+gp != -17 {
		Fn12726(m, nq-nr+-8)
		a = m.M
	}
x:
	gq = W + 52
	ns = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(gq)+8))
	if nt == 0 {
		goto bL
	}
	nu = nt
	bf = ns
bM:
	Fn9357(m, bf+16)
	a = m.M
	nv = bf + 56
	u5 = *(*int32)(unsafe.Add(a, uint32(nv)))
	if u5 == -1 {
		goto bN
	}
	Fn9358(m, nv)
	a = m.M
bN:
	u6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if u6 != -1 {
		goto bO
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	u7 = 0
	u8 = *(*int32)(unsafe.Add(a, _consts[10]))
	if u7 < u8 {
		goto bP
	}
	Fn8601(m, dn)
	a = m.M
q:
	ny = nu + -1
	if ny != 0 {
		nu = ny
		bf = bf + 72
		goto bM
	}
bL:
	u9 = *(*int32)(unsafe.Add(a, uint32(gq)))
	if u9 == 0 {
		goto bQ
	}
	Fn12725(m, ns)
	a = m.M
bQ:
	if gn == 0 {
		goto y
	}
	nz = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < nz {
		goto y
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = nA
	if nA != 0 {
		goto y
	}
	Fn2144(m, bN)
	a = m.M
	if dm == 0 {
		X = W
		goto n
	}
	at = W
	goto d
bR:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 0
	goto G
bS:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	Fn8571(m, 4, bU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	s = e + 344
	hd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hd < 0 {
		goto bV
	}
	he = 3
bW:
	switch he {
	default:
	case 1:
		goto bX
	case 2:
		goto bY
	case 3:
		goto bZ
	case 4:
		goto b0
	case 5:
		goto b1
	case 6:
		goto b2
	case 7:
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = -2147483648
g:
	hj = e + 416
	Fn10560(m, hj, e+344)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+472)) = -1
	oQ = 0
	vs = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(e)+432)) = vs
	vt = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(e)+440)) = vt
	vu = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(e)+448)) = vu
	vv = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(e)+456)) = vv
	vw = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(e)+464)) = vw
	base.MemoryCopy(m, dA, hj, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dA
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	Fn9637(m, e+8)
	a = m.M
	at = e
	goto d
bb:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	bT = l2 + 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bT
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 1073741823 < uint32(dB) {
		goto M
	}
	bU = dB << 2
	if 2147483645 <= uint32(bU) {
		goto M
	}
	if bU != 0 {
		goto b4
	}
	gB = 0
	gC = 4
b5:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = gD
	*(*int32)(unsafe.Add(a, uint32(e)+296)) = gC
	*(*int32)(unsafe.Add(a, uint32(e)+292)) = gB
	bV = *(*int32)(unsafe.Add(a, _consts[43]))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[44])))
	if bW == gD {
		goto b6
	}
	oo = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[44]))) = oo
	op = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[45]))) = op + -1
	Fn2197(m, bW)
	a = m.M
	aj = bW
b7:
	gF = 0
	gG = *(*int32)(unsafe.Add(a, _consts[43]))
	gH = *(*int32)(unsafe.Add(a, uint32(gG+3836)))
	gI = gH + 4
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	dC = aj + -8
	*(*int32)(unsafe.Add(a, uint32(gJ))) = dC
	gK = aj + -4
	oq = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gJ | oq&3
	*(*int32)(unsafe.Add(a, uint32(aj+28))) = gF
	*(*int32)(unsafe.Add(a, uint32(aj+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(aj+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = gF
	gL = gG + 3824
	or = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = or + 1
	*(*int32)(unsafe.Add(a, uint32(dC))) = gH
	*(*int32)(unsafe.Add(a, uint32(gI))) = dC
	aI = aj
b8:
	if aI == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = 34359738368
	os = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if gM == 2 {
		goto b9
	}
	dD = gM
ca:
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if gN == 2 {
		goto cb
	}
	dE = gN
cc:
	if dE&3 == 2 {
		goto N
	}
	gO = 1
	if dE&gO != 0 {
		goto N
	}
	if dD&1 != 0 {
		bZ = gO
		goto O
	}
	bX = Fn12723(m, 8)
	a = m.M
	if bX == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = 73
	*(*int32)(unsafe.Add(a, uint32(bX))) = 19593827
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(dF)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bX
	gP = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = gP
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(dF)
	*(*int32)(unsafe.Add(a, uint32(l0))) = gP
	dG = e + 52
	gQ = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	if gR == dF {
		goto cd
	}
	gS = gR
	aJ = gQ
ce:
	Fn9357(m, aJ+16)
	a = m.M
	gT = aJ + 56
	ou = *(*int32)(unsafe.Add(a, uint32(gT)))
	if ou == -1 {
		goto cf
	}
	Fn9358(m, gT)
	a = m.M
cf:
	ov = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if ov != -1 {
		goto cg
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	ow = 0
	ox = *(*int32)(unsafe.Add(a, _consts[10]))
	if ow < ox {
		goto ch
	}
	Fn8601(m, bY)
	a = m.M
r:
	gW = gS + -1
	if gW != 0 {
		gS = gW
		aJ = aJ + 72
		goto ce
	}
cd:
	oy = *(*int32)(unsafe.Add(a, uint32(dG)))
	if oy == 0 {
		goto ci
	}
	Fn12725(m, gQ)
	a = m.M
ci:
	gX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gX {
		X = e
		goto n
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gY
	if gY != 0 {
		X = e
		goto n
	}
	Fn2144(m, aI)
	a = m.M
	X = e
	goto n
cj:
	*(*int32)(unsafe.Add(a, uint32(r))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = dy
	goto e
P:
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	Fn8633(m, 1, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	Fn8633(m, 4, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	dz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = gx + 1
	if gx < 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = dz
	goto e
bk:
	dy = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = gw + 1
	if 0 <= gw {
		goto cj
	}
	goto P
bj:
	gu = -1
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	om = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if om != gu {
		goto cm
	}
	dw = gv
	dx = gu
Q:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(r))) = -2147483643
	goto e
bi:
	*(*int32)(unsafe.Add(a, uint32(r))) = -2147483644
	yb = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = yb
	goto e
bh:
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bQ != 0 {
		goto cn
	}
	du = 4
R:
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(ok)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(r))) = bQ
	goto e
bg:
	*(*int32)(unsafe.Add(a, uint32(r))) = -2147483646
	vd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = vd
	goto e
bf:
	*(*int32)(unsafe.Add(a, uint32(r))) = -2147483647
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(oj)
	goto e
bd:
	gt = gs ^ -2147483648
	goto be
cn:
	ol = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bR = bQ << 2
	bS = Fn12722(m, bR)
	a = m.M
	if bS == 0 {
		goto cl
	}
	if bR == 0 {
		du = bS
		goto R
	}
	base.MemoryCopy(m, bS, ol, bR)
	du = bS
	goto R
cm:
	if aH == 0 {
		dw = 1
		dx = 0
		goto Q
	}
	dv = Fn12722(m, aH)
	a = m.M
	if dv == 0 {
		goto ck
	}
	if aH == 0 {
		goto co
	}
	base.MemoryCopy(m, dv, gv, aH)
co:
	dw = dv
	dx = aH
	goto Q
b4:
	gA = Fn12723(m, bU)
	a = m.M
	if gA == 0 {
		goto bU
	}
	gB = dB
	gC = gA
	goto b5
b6:
	gE = Fn4220(m, 20190240)
	a = m.M
	if gE != 0 {
		aj = gE
		goto b7
	}
	Fn1777(m, 20193444)
	a = m.M
	aI = 0
	goto b8
b9:
	dD = os
	goto ca
O:
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	if g0 == 255 {
		goto cp
	}
	b0 = g0
cq:
	if b0&255 == 2 {
		goto bR
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g1 = *(*int32)(unsafe.Add(a, _consts[46]))
	if g1 != 0 {
		dH = g1
		goto cr
	}
	oA = Fn8643(m)
	a = m.M
	dH = oA
cr:
	oB = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	oC = *(*int32)(unsafe.Add(a, uint32(dH)))
	g2 = *(*int32)(unsafe.Add(a, _consts[47]))
	if g2 != 0 {
		aK = g2
		goto cs
	}
	oD = Fn8644(m)
	a = m.M
	aK = oD
cs:
	oE = *(*int32)(unsafe.Add(a, uint32(oB)+12))
	oF = m.T0[oE].(func(*base.Module, int32) int32)(m, oC)
	a = m.M
	g3 = 8
	bO = *(*int64)(unsafe.Add(a, uint32(aK+g3)))
	bP = bO ^ base.I64_extend_i32_u(oF)
	f = 56
	g = 65280
	h = 40
	i = 16711680
	j = 24
	k = 4278190080
	l = 8
	Y = -6364136223846793006
	au = (bP<<(uint(f)%64) | bP&g<<(uint(h)%64) | (bP&i<<(uint(j)%64) | bP&k<<(uint(l)%64)) | (int64(uint64(bO)>>(uint(l)%64))&k | int64(uint64(bO)>>(uint(j)%64))&i | (int64(uint64(bO)>>(uint(h)%64))&g | int64(uint64(bO)>>(uint(f)%64))))) * Y
	Z = 3278503208170049880
	dp = au<<(uint(f)%64) | au&g<<(uint(h)%64) | (au&i<<(uint(j)%64) | au&k<<(uint(l)%64)) | (int64(uint64(au)>>(uint(l)%64))&k | int64(uint64(au)>>(uint(j)%64))&i | (int64(uint64(au)>>(uint(h)%64))&g | int64(uint64(au)>>(uint(f)%64)))) ^ bP*Z
	nH = *(*int64)(unsafe.Add(a, uint32(aK)+56))
	aa = dp ^ nH
	av = (aa<<(uint(f)%64) | aa&g<<(uint(h)%64) | (aa&i<<(uint(j)%64) | aa&k<<(uint(l)%64)) | (int64(uint64(aa)>>(uint(l)%64))&k | int64(uint64(aa)>>(uint(j)%64))&i | (int64(uint64(aa)>>(uint(h)%64))&g | int64(uint64(aa)>>(uint(f)%64))))) * Y
	nI = *(*int64)(unsafe.Add(a, uint32(aK)+32))
	ab = aa*Z ^ (av<<(uint(f)%64) | av&g<<(uint(h)%64) | (av&i<<(uint(j)%64) | av&k<<(uint(l)%64)) | (int64(uint64(av)>>(uint(l)%64))&k | int64(uint64(av)>>(uint(j)%64))&i | (int64(uint64(av)>>(uint(h)%64))&g | int64(uint64(av)>>(uint(f)%64))))) ^ nI
	aw = (ab<<(uint(f)%64) | ab&g<<(uint(h)%64) | (ab&i<<(uint(j)%64) | ab&k<<(uint(l)%64)) | (int64(uint64(ab)>>(uint(l)%64))&k | int64(uint64(ab)>>(uint(j)%64))&i | (int64(uint64(ab)>>(uint(h)%64))&g | int64(uint64(ab)>>(uint(f)%64))))) * Y
	N = aw<<(uint(f)%64) | aw&g<<(uint(h)%64) | (aw&i<<(uint(j)%64) | aw&k<<(uint(l)%64)) | (int64(uint64(aw)>>(uint(l)%64))&k | int64(uint64(aw)>>(uint(j)%64))&i | (int64(uint64(aw)>>(uint(h)%64))&g | int64(uint64(aw)>>(uint(f)%64)))) ^ ab*Z
	ac = *(*int64)(unsafe.Add(a, uint32(aK)))
	dq = ac ^ -1
	ax = (N<<(uint(f)%64) | N&g<<(uint(h)%64) | (N&i<<(uint(j)%64) | N&k<<(uint(l)%64)) | (int64(uint64(N)>>(uint(l)%64))&k | int64(uint64(N)>>(uint(j)%64))&i | (int64(uint64(N)>>(uint(h)%64))&g | int64(uint64(N)>>(uint(f)%64))))) * dq
	dr = ac<<(uint(f)%64) | ac&g<<(uint(h)%64) | (ac&i<<(uint(j)%64) | ac&k<<(uint(l)%64)) | (int64(uint64(ac)>>(uint(l)%64))&k | int64(uint64(ac)>>(uint(j)%64))&i | (int64(uint64(ac)>>(uint(h)%64))&g | int64(uint64(ac)>>(uint(f)%64))))
	*(*int64)(unsafe.Add(a, uint32(e)+456)) = base.I64_rotl(ax<<(uint(f)%64)|ax&g<<(uint(h)%64)|(ax&i<<(uint(j)%64)|ax&k<<(uint(l)%64))|(int64(uint64(ax)>>(uint(l)%64))&k|int64(uint64(ax)>>(uint(j)%64))&i|(int64(uint64(ax)>>(uint(h)%64))&g|int64(uint64(ax)>>(uint(f)%64))))^N*dr, N)
	nJ = *(*int64)(unsafe.Add(a, uint32(aK)+48))
	ad = dp ^ nJ
	ay = (ad<<(uint(f)%64) | ad&g<<(uint(h)%64) | (ad&i<<(uint(j)%64) | ad&k<<(uint(l)%64)) | (int64(uint64(ad)>>(uint(l)%64))&k | int64(uint64(ad)>>(uint(j)%64))&i | (int64(uint64(ad)>>(uint(h)%64))&g | int64(uint64(ad)>>(uint(f)%64))))) * Y
	nK = *(*int64)(unsafe.Add(a, uint32(aK)+40))
	ae = ad*Z ^ (ay<<(uint(f)%64) | ay&g<<(uint(h)%64) | (ay&i<<(uint(j)%64) | ay&k<<(uint(l)%64)) | (int64(uint64(ay)>>(uint(l)%64))&k | int64(uint64(ay)>>(uint(j)%64))&i | (int64(uint64(ay)>>(uint(h)%64))&g | int64(uint64(ay)>>(uint(f)%64))))) ^ nK
	az = (ae<<(uint(f)%64) | ae&g<<(uint(h)%64) | (ae&i<<(uint(j)%64) | ae&k<<(uint(l)%64)) | (int64(uint64(ae)>>(uint(l)%64))&k | int64(uint64(ae)>>(uint(j)%64))&i | (int64(uint64(ae)>>(uint(h)%64))&g | int64(uint64(ae)>>(uint(f)%64))))) * Y
	O = az<<(uint(f)%64) | az&g<<(uint(h)%64) | (az&i<<(uint(j)%64) | az&k<<(uint(l)%64)) | (int64(uint64(az)>>(uint(l)%64))&k | int64(uint64(az)>>(uint(j)%64))&i | (int64(uint64(az)>>(uint(h)%64))&g | int64(uint64(az)>>(uint(f)%64)))) ^ ae*Z
	aA = (O<<(uint(f)%64) | O&g<<(uint(h)%64) | (O&i<<(uint(j)%64) | O&k<<(uint(l)%64)) | (int64(uint64(O)>>(uint(l)%64))&k | int64(uint64(O)>>(uint(j)%64))&i | (int64(uint64(O)>>(uint(h)%64))&g | int64(uint64(O)>>(uint(f)%64))))) * dq
	*(*int64)(unsafe.Add(a, uint32(e)+448)) = base.I64_rotl(aA<<(uint(f)%64)|aA&g<<(uint(h)%64)|(aA&i<<(uint(j)%64)|aA&k<<(uint(l)%64))|(int64(uint64(aA)>>(uint(l)%64))&k|int64(uint64(aA)>>(uint(j)%64))&i|(int64(uint64(aA)>>(uint(h)%64))&g|int64(uint64(aA)>>(uint(f)%64))))^O*dr, O)
	af = dp ^ nK
	aB = (af<<(uint(f)%64) | af&g<<(uint(h)%64) | (af&i<<(uint(j)%64) | af&k<<(uint(l)%64)) | (int64(uint64(af)>>(uint(l)%64))&k | int64(uint64(af)>>(uint(j)%64))&i | (int64(uint64(af)>>(uint(h)%64))&g | int64(uint64(af)>>(uint(f)%64))))) * Y
	ag = nH ^ (af*Z ^ (aB<<(uint(f)%64) | aB&g<<(uint(h)%64) | (aB&i<<(uint(j)%64) | aB&k<<(uint(l)%64)) | (int64(uint64(aB)>>(uint(l)%64))&k | int64(uint64(aB)>>(uint(j)%64))&i | (int64(uint64(aB)>>(uint(h)%64))&g | int64(uint64(aB)>>(uint(f)%64))))))
	aC = (ag<<(uint(f)%64) | ag&g<<(uint(h)%64) | (ag&i<<(uint(j)%64) | ag&k<<(uint(l)%64)) | (int64(uint64(ag)>>(uint(l)%64))&k | int64(uint64(ag)>>(uint(j)%64))&i | (int64(uint64(ag)>>(uint(h)%64))&g | int64(uint64(ag)>>(uint(f)%64))))) * Y
	P = aC<<(uint(f)%64) | aC&g<<(uint(h)%64) | (aC&i<<(uint(j)%64) | aC&k<<(uint(l)%64)) | (int64(uint64(aC)>>(uint(l)%64))&k | int64(uint64(aC)>>(uint(j)%64))&i | (int64(uint64(aC)>>(uint(h)%64))&g | int64(uint64(aC)>>(uint(f)%64)))) ^ ag*Z
	aD = (P<<(uint(f)%64) | P&g<<(uint(h)%64) | (P&i<<(uint(j)%64) | P&k<<(uint(l)%64)) | (int64(uint64(P)>>(uint(l)%64))&k | int64(uint64(P)>>(uint(j)%64))&i | (int64(uint64(P)>>(uint(h)%64))&g | int64(uint64(P)>>(uint(f)%64))))) * dq
	*(*int64)(unsafe.Add(a, uint32(e)+440)) = base.I64_rotl(aD<<(uint(f)%64)|aD&g<<(uint(h)%64)|(aD&i<<(uint(j)%64)|aD&k<<(uint(l)%64))|(int64(uint64(aD)>>(uint(l)%64))&k|int64(uint64(aD)>>(uint(j)%64))&i|(int64(uint64(aD)>>(uint(h)%64))&g|int64(uint64(aD)>>(uint(f)%64))))^P*dr, P)
	ah = dp ^ nI
	aE = (ah<<(uint(f)%64) | ah&g<<(uint(h)%64) | (ah&i<<(uint(j)%64) | ah&k<<(uint(l)%64)) | (int64(uint64(ah)>>(uint(l)%64))&k | int64(uint64(ah)>>(uint(j)%64))&i | (int64(uint64(ah)>>(uint(h)%64))&g | int64(uint64(ah)>>(uint(f)%64))))) * Y
	ai = nJ ^ (ah*Z ^ (aE<<(uint(f)%64) | aE&g<<(uint(h)%64) | (aE&i<<(uint(j)%64) | aE&k<<(uint(l)%64)) | (int64(uint64(aE)>>(uint(l)%64))&k | int64(uint64(aE)>>(uint(j)%64))&i | (int64(uint64(aE)>>(uint(h)%64))&g | int64(uint64(aE)>>(uint(f)%64))))))
	aF = (ai<<(uint(f)%64) | ai&g<<(uint(h)%64) | (ai&i<<(uint(j)%64) | ai&k<<(uint(l)%64)) | (int64(uint64(ai)>>(uint(l)%64))&k | int64(uint64(ai)>>(uint(j)%64))&i | (int64(uint64(ai)>>(uint(h)%64))&g | int64(uint64(ai)>>(uint(f)%64))))) * Y
	Q = aF<<(uint(f)%64) | aF&g<<(uint(h)%64) | (aF&i<<(uint(j)%64) | aF&k<<(uint(l)%64)) | (int64(uint64(aF)>>(uint(l)%64))&k | int64(uint64(aF)>>(uint(j)%64))&i | (int64(uint64(aF)>>(uint(h)%64))&g | int64(uint64(aF)>>(uint(f)%64)))) ^ ai*Z
	aG = (Q<<(uint(f)%64) | Q&g<<(uint(h)%64) | (Q&i<<(uint(j)%64) | Q&k<<(uint(l)%64)) | (int64(uint64(Q)>>(uint(l)%64))&k | int64(uint64(Q)>>(uint(j)%64))&i | (int64(uint64(Q)>>(uint(h)%64))&g | int64(uint64(Q)>>(uint(f)%64))))) * dq
	*(*int64)(unsafe.Add(a, uint32(e)+432)) = base.I64_rotl(aG<<(uint(f)%64)|aG&g<<(uint(h)%64)|(aG&i<<(uint(j)%64)|aG&k<<(uint(l)%64))|(int64(uint64(aG)>>(uint(l)%64))&k|int64(uint64(aG)>>(uint(j)%64))&i|(int64(uint64(aG)>>(uint(h)%64))&g|int64(uint64(aG)>>(uint(f)%64))))^Q*dr, Q)
	bh = e + 416
	oG = m.G0
	by = oG - 16
	m.G0 = by
	if bg != 0 {
		goto ct
	}
	oH = 0
	vj = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = vj
	vk = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(bh))) = vk
cu:
	m.G0 = by + 16
	vl = *(*int64)(unsafe.Add(a, uint32(e)+456))
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(e)+448))
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(e)+440))
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(e)+432))
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(e)+424))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(e)+416))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = vq
	goto G
N:
	if dD&1 != 0 {
		goto cv
	}
	gZ = 2
cw:
	bZ = gZ
	goto O
cb:
	dE = ot
	goto cc
cg:
	Fn9645(m, aJ)
	a = m.M
	goto r
ch:
	gU = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gU {
		goto r
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gV
	if gV != 0 {
		goto r
	}
	Fn2144(m, bY)
	a = m.M
	goto r
cv:
	gZ = 3
	goto cw
cp:
	b0 = oz
	goto cq
ct:
	if uint32(bg) < 15 {
		goto cx
	}
	if 536870911 < uint32(bg) {
		goto cy
	}
	oI = base.I32_div_u_s(bg<<3, int32(7))
	bi = int32(1) << (uint(32-base.I32_clz(oI+-1)) % 32)
cz:
	nL = base.I64_extend_i32_u(g3) * base.I64_extend_i32_u(bi)
	if base.I32_wrap_i64(int64(uint64(nL)>>32)) != 0 {
		goto s
	}
	g7 = base.I32_wrap_i64(nL)
	if 4294967288 < uint32(g7) {
		goto s
	}
	b1 = bi + 8
	g8 = (g7 + 7) & -8
	aL = b1 + g8
	if uint32(aL) < uint32(b1) {
		goto s
	}
	if 2147483640 < uint32(aL) {
		goto s
	}
	if aL != 0 {
		goto cA
	}
	g9 = 8
cB:
	ha = g9 + g8
	if b1 == 0 {
		goto cC
	}
	base.MemoryFill(m, ha, int32(255), b1)
cC:
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = 0
	hb = bi + -1
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = hb
	*(*int32)(unsafe.Add(a, uint32(bh))) = ha
	if uint32(bi) < 9 {
		goto cD
	}
	hc = int32(uint32(bi)>>3) * 7
cE:
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = hc
	goto cu
s:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	g4 = 4
	g5 = 8
	if uint32(bg) < uint32(g4) {
		goto cF
	}
	g6 = bg&g5 + g5
cG:
	bi = g6
	goto cz
cF:
	g6 = g4
	goto cG
cA:
	if 7 < uint32(aL) {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = 0
	oJ = Fn12730(m, by+12, 8, aL)
	a = m.M
	if oJ != 0 {
		goto cI
	}
	oK = *(*int32)(unsafe.Add(a, uint32(by)+12))
	dI = oK
cJ:
	if dI != 0 {
		g9 = dI
		goto cB
	}
cI:
	Fn8571(m, 8, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	oL = Fn12722(m, aL)
	a = m.M
	dI = oL
	goto cJ
cD:
	hc = hb
	goto cE
cK:
	*(*int32)(unsafe.Add(a, uint32(s))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = dN
	goto g
S:
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	Fn8633(m, 1, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	Fn8633(m, 4, b3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	dO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = hi + 1
	if hi < 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = dO
	goto g
b2:
	dN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = hh + 1
	if 0 <= hh {
		goto cK
	}
	goto S
b1:
	hf = -1
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	oP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if oP != hf {
		goto cN
	}
	dL = hg
	dM = hf
T:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(s))) = -2147483643
	goto g
b0:
	*(*int32)(unsafe.Add(a, uint32(s))) = -2147483644
	yc = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = yc
	goto g
bZ:
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b2 != 0 {
		goto cO
	}
	dJ = 4
U:
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(oN)
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	goto g
bY:
	*(*int32)(unsafe.Add(a, uint32(s))) = -2147483646
	vr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = vr
	goto g
bX:
	*(*int32)(unsafe.Add(a, uint32(s))) = -2147483647
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(oM)
	goto g
bV:
	he = hd ^ -2147483648
	goto bW
cO:
	oO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b3 = b2 << 2
	b4 = Fn12722(m, b3)
	a = m.M
	if b4 == 0 {
		goto cM
	}
	if b3 == 0 {
		dJ = b4
		goto U
	}
	base.MemoryCopy(m, b4, oO, b3)
	dJ = b4
	goto U
cN:
	if aM == 0 {
		dL = 1
		dM = 0
		goto T
	}
	dK = Fn12722(m, aM)
	a = m.M
	if dK == 0 {
		goto cL
	}
	if aM == 0 {
		goto cP
	}
	base.MemoryCopy(m, dK, hg, aM)
cP:
	dL = dK
	dM = aM
	goto T
V:
	u3 = m.G0
	as = u3 - 32
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = 19590536
	u4 = 1
	*(*uint16)(unsafe.Add(a, uint32(as)+28)) = uint16(u4)
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = as + 12
	Fn11145(m, as+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	nl = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < nl {
		goto b
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = nm
	if nm != 0 {
		goto b
	}
	Fn2144(m, gl)
	a = m.M
	goto b
W:
	nh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nh {
		goto X
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ni
	if ni != 0 {
		goto X
	}
	Fn2144(m, z)
	a = m.M
X:
	nj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nj {
		goto l
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = nk
	if nk != 0 {
		goto l
	}
	Fn2144(m, p)
	a = m.M
	goto l
t:
	uJ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uJ == 0 {
		goto cQ
	}
	uK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = uK
	x2 = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = x2
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	mP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < mP {
		goto Y
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = mQ
	if mQ != 0 {
		goto Y
	}
	Fn2144(m, bc)
	a = m.M
Y:
	mR = *(*int32)(unsafe.Add(a, uint32(c)+296))
	mS = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if mS == 0 {
		goto cR
	}
	gb = mR
	mT = mS
cS:
	di = *(*int32)(unsafe.Add(a, uint32(gb)))
	uL = 0
	uM = *(*int32)(unsafe.Add(a, _consts[10]))
	if uL < uM {
		goto cT
	}
	Fn8601(m, di)
	a = m.M
z:
	mW = mT + -1
	if mW != 0 {
		gb = gb + 4
		mT = mW
		goto cS
	}
cR:
	uN = *(*int32)(unsafe.Add(a, uint32(c)+292))
	if uN == 0 {
		at = c
		goto d
	}
	Fn12726(m, mR)
	a = m.M
	at = c
	goto d
A:
	ga = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if ga == 0 {
		goto t
	}
	mO = ga << 3
	if mO+ga == -17 {
		goto t
	}
	uI = *(*int32)(unsafe.Add(a, uint32(c)+344))
	Fn12726(m, uI-mO+-8)
	a = m.M
	goto t
cU:
	Fn8570(m, db)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	mA = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if mA == 0 {
		goto t
	}
	xP = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = xQ
	xR = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = xU
	*(*uint8)(unsafe.Add(a, uint32(c)+396)) = uint8(f5)
	mB = *(*int32)(unsafe.Add(a, uint32(mz)))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = c + 52
	if mC == 0 {
		goto A
	}
	mD = mC << 5
	mE = *(*int32)(unsafe.Add(a, uint32(mB)+12))
	if f5&255 == 1 {
		goto cV
	}
	df = mE + 4
	mF = mD
cW:
	uu = *(*int32)(unsafe.Add(a, uint32(df)))
	uv = *(*int32)(unsafe.Add(a, uint32(df+4)))
	uw = Fn10344(m, c+344, uu, uv)
	a = m.M
	mG = mF + -32
	if mG != 0 {
		df = df + 32
		mF = mG
		goto cW
	}
	goto A
cX:
	x = d
	c = b
	mz = oR
	bc = E
	f5 = oS
	goto H
a:
	my = n + 76
	if my != oT {
		n = my
		goto bq
	}
	goto cX
cY:
	V = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = V
	t6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(t6)+87)))
	if t7&32 != 0 {
		goto cZ
	}
	mn = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < mn {
		goto c0
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = mn + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = V
	t8 = m.G0
	J = t8 - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(J))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 19576592
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = b + 416
	n7 = 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(n7)%64) | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(n7)%64) | base.I64_extend_i32_u(J)
	Fn8594(m, 16780435, J+16, 19576608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	tT = *(*int32)(unsafe.Add(a, uint32(b)+180))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	tU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(bK) <= uint32(tU-c8) {
		goto c2
	}
	c9 = b + 52
	tV = m.G0
	bb = tV - 16
	m.G0 = bb
	fW = bK + c8
	if uint32(bK) <= uint32(fW) {
		goto c3
	}
	ma = 0
	Fn8633(m, ma, ma)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	st = int32(*(*uint8)(unsafe.Add(a, uint32(n)+72)))
	switch st {
	case 0, 1, 3:
		goto c4
	default:
		goto a
	case 5:
		goto c5
	}
c6:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(d))) = wN
	goto b
bG:
	q8 = *(*int32)(unsafe.Add(a, uint32(o)))
	q9 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	bF = Fn10569(m, q8, q9)
	a = m.M
	if bF == 0 {
		goto c8
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bF
	ra = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if e0 == ra {
		goto c9
	}
	goto V
da:
	vU = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(d))) = vY
	goto b
db:
	qV = *(*int32)(unsafe.Add(a, uint32(b)+180))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+188))
	qW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(bE) <= uint32(qW-cu) {
		goto dc
	}
	cv = b + 52
	qX = m.G0
	aW = qX - 16
	m.G0 = aW
	eT = bE + cu
	if uint32(bE) <= uint32(eT) {
		goto dd
	}
	jm = 0
	Fn8633(m, jm, jm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	vR = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(b)+436))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(b)+444))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = vT
	qT = *(*int32)(unsafe.Add(a, uint32(b)+452))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = qT
	qU = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = qU
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(d))) = ig
	goto b
br:
	hy = n + 32
	hz = 0
	hA = base.B2i32(hq == hz) & base.B2i32(dP != hz)
	if uint32(hp) < 2 {
		S = hy
		bA = hA
		goto p
	}
	dQ = dP
	b7 = hy
	b8 = hA
	dR = n + 4
	goto bs
by:
	hJ = dU + -16
	hK = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if hK != 0 {
		goto de
	}
	o = hJ
	G = ak
	goto K
bx:
	dY = hE - hF
	goto I
de:
	hL = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dZ = hJ
	al = hL
df:
	bj = *(*int32)(unsafe.Add(a, uint32(dZ+4)))
	hM = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if hM < 0 {
		goto dg
	}
	hN = 3
dh:
	switch hN + -6 {
	case 0:
		goto di
	case 1:
		goto dj
	default:
		goto f
	}
dk:
	o = b9
	G = ak
	goto K
B:
	hY = al + 16
	if hY != hL+hK<<4 {
		dZ = b9
		al = hY
		goto df
	}
	goto dk
dl:
	hX = *(*int32)(unsafe.Add(a, uint32(al)+4))
	o8 = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if uint32(o8) <= uint32(hX) {
		goto f
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	b9 = o9 + hX<<4
	goto B
dm:
	hV = *(*int32)(unsafe.Add(a, uint32(al)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if uint32(hW) <= uint32(hV+-1) {
		goto f
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	b9 = o7 + (hW-hV)<<4
	goto B
dj:
	o2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if o2 != 0 {
		goto f
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if hO == 0 {
		goto f
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	o4 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	d1 = hO << 5
dn:
	d2 = o3 + d1
	o5 = *(*int32)(unsafe.Add(a, uint32(d2+-24)))
	if o5 != d0 {
		goto do
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(d2+-28)))
	d3 = 0
	if d0 == d3 {
		d6 = d3
		goto Z
	}
	d4 = o6
	d5 = o4
	hP = d0
dp:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	if hQ != hR {
		goto dq
	}
	hS = 1
	hT = hP + -1
	if hT != 0 {
		d4 = d4 + hS
		d5 = d5 + hS
		hP = hT
		goto dp
	}
	d6 = d3
Z:
	if d6 == 0 {
		goto dr
	}
do:
	hU = d1 + -32
	if hU != 0 {
		d1 = hU
		goto dn
	}
	goto f
di:
	o1 = *(*int32)(unsafe.Add(a, uint32(al)))
	switch o1 {
	default:
		goto f
	case 1:
		goto dl
	case 2:
		goto dm
	}
dg:
	hN = hM ^ -2147483648
	goto dh
dr:
	b9 = d2 + -16
	goto B
dq:
	d6 = hQ - hR
	goto Z
bB:
	h3 = d9 + -16
	h4 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if h4 == 0 {
		F = h3
		goto c
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	am = h5
	ea = h3
ds:
	an = 0
	bk = *(*int32)(unsafe.Add(a, uint32(ea+4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if h6 < an {
		goto dt
	}
	h7 = 3
du:
	switch h7 + -6 {
	case 0:
		goto dv
	case 1:
		goto dw
	default:
		F = an
		goto c
	}
dx:
	F = ca
	goto c
C:
	ie = am + 16
	if ie != h5+h4<<4 {
		am = ie
		ea = ca
		goto ds
	}
	goto dx
dy:
	ic = *(*int32)(unsafe.Add(a, uint32(am)+4))
	id = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if uint32(id) <= uint32(ic+-1) {
		F = an
		goto c
	}
	po = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ca = po + (id-ic)<<4
	goto C
dz:
	ib = *(*int32)(unsafe.Add(a, uint32(am)+4))
	pm = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if uint32(pm) <= uint32(ib) {
		F = an
		goto c
	}
	pn = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ca = pn + ib<<4
	goto C
dw:
	pg = *(*int32)(unsafe.Add(a, uint32(am)))
	if pg != 0 {
		F = an
		goto c
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if h8 == 0 {
		F = an
		goto c
	}
	ph = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	pi = *(*int32)(unsafe.Add(a, uint32(am)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	eb = h8 << 5
dA:
	ec = ph + eb
	pj = *(*int32)(unsafe.Add(a, uint32(ec+-24)))
	if pj != h9 {
		goto dB
	}
	pk = *(*int32)(unsafe.Add(a, uint32(ec+-28)))
	pl = Fn12675(m, pk, pi, h9)
	a = m.M
	if pl == 0 {
		goto dC
	}
dB:
	ia = eb + -32
	if ia != 0 {
		eb = ia
		goto dA
	}
	F = an
	goto c
dv:
	pf = *(*int32)(unsafe.Add(a, uint32(am)))
	switch pf {
	default:
		F = an
		goto c
	case 1:
		goto dz
	case 2:
		goto dy
	}
dt:
	h7 = h6 ^ -2147483648
	goto du
dC:
	ca = ec + -16
	goto C
dD:
	bD = b + 416
	bl = *(*int32)(unsafe.Add(a, uint32(n)+56))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+180))
	qN = m.G0
	bm = qN - 48
	m.G0 = bm
	jg = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jg {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = jg + 1
dE:
	qO = Fn1807(m, E, bl, cr)
	a = m.M
	if -1 < qO {
		nR = 0
		goto dF
	}
	cs = Fn4125(m)
	a = m.M
	if cs == 0 {
		goto dG
	}
	qP = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	qQ = *(*int32)(unsafe.Add(a, _consts[2]))
	if qQ == 2 {
		goto dH
	}
	Fn8564(m, bm+47)
	a = m.M
dH:
	qR = *(*int32)(unsafe.Add(a, _consts[3]))
	if qP == qR {
		goto dI
	}
	Fn8565(m, bm+8, cs)
	a = m.M
dJ:
	ct = bm + 8
	vI = *(*int64)(unsafe.Add(a, uint32(ct)+24))
	*(*int64)(unsafe.Add(a, uint32(bD)+32)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(ct)+16))
	*(*int64)(unsafe.Add(a, uint32(bD)+24)) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(ct)+8))
	*(*int64)(unsafe.Add(a, uint32(bD)+16)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(ct)))
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = vL
	nR = 1
dF:
	*(*int64)(unsafe.Add(a, uint32(bD))) = nR
	jh = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jh {
		goto aa
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ji
	if ji != 0 {
		goto aa
	}
	Fn2144(m, cr)
	a = m.M
aa:
	jj = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jj {
		goto ab
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jk
	if jk != 0 {
		goto ab
	}
	Fn2144(m, bl)
	a = m.M
ab:
	m.G0 = bm + 48
	vM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if vM != 1 {
		goto a
	}
	nS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = nV
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = nV
	vN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = vN
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = nU
	vO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = vO
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = nT
	vP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = vP
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = nS
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = vQ
	qS = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = qS
	goto b
dK:
	t = b + 344
	iZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if iZ < 0 {
		goto dL
	}
	i0 = 3
dM:
	switch i0 {
	default:
	case 1:
		goto dN
	case 2:
		goto dO
	case 3:
		goto dP
	case 4:
		goto dQ
	case 5:
		goto dR
	case 6:
		goto dS
	case 7:
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483648
h:
	q = b + 416
	Fn10560(m, q, b+344)
	a = m.M
	qy = 0
	nM = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = nM
	nN = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = nN
	nO = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = nO
	nP = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = nP
	nQ = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(H))) = nQ
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = -1
	base.MemoryCopy(m, ee, q, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 1
	i5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if i5 < qy {
		goto dU
	}
	i6 = 3
dV:
	switch i6 {
	default:
	case 1:
		goto dW
	case 2:
		goto dX
	case 3:
		goto dY
	case 4:
		goto dZ
	case 5:
		goto d0
	case 6:
		goto d1
	case 7:
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = -2147483648
i:
	jb = b + 344
	jc = b + 416
	Fn10560(m, jb, jc)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = nM
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = nN
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = nO
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = nP
	*(*int64)(unsafe.Add(a, uint32(y))) = nQ
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = -1
	qD = *(*int32)(unsafe.Add(a, uint32(n)+60))
	qE = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn10339(m, jc, G, jb, aN&1, qD, qE)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	qF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eQ != qF {
		goto ac
	}
	cq = b + 52
	qG = m.G0
	aV = qG - 16
	m.G0 = aV
	eR = 4
	jd = *(*int32)(unsafe.Add(a, uint32(cq)))
	qH = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	je = jd << 1
	if uint32(eR) < uint32(je) {
		goto d3
	}
	eS = eR
d4:
	Fn8635(m, aV+eR, jd, qH, eS, 8, 72)
	a = m.M
	qI = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if qI != 1 {
		goto d5
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	qK = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Fn8633(m, qJ, qK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	pW = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(pW)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -1
	iy = o + 4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iy
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(R)+38)))
	if pX != 2 {
		goto d7
	}
	pY = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+38)) = uint8(pY)
d7:
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+16))
	if iA == 0 {
		goto a
	}
	iB = *(*int32)(unsafe.Add(a, uint32(iz)+12))
	ds = 0
	ep = iB
d8:
	pZ = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn10249(m, b+176, pZ+8, ep, R)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	switch iC + 1 {
	case 0:
		goto d9
	case 1:
		goto ea
	default:
	}
	qt = *(*int32)(unsafe.Add(a, uint32(bz)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = qt
	vC = *(*int64)(unsafe.Add(a, uint32(bz)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(bz)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = vF
	*(*int32)(unsafe.Add(a, uint32(d))) = iC
	goto b
bJ:
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+188))
	pK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(bB) <= uint32(pK-cc) {
		goto eb
	}
	cd = b + 52
	pL = m.G0
	aP = pL - 16
	m.G0 = aP
	ei = bB + cc
	if uint32(bB) <= uint32(ei) {
		goto ec
	}
	il = 0
	Fn8633(m, il, il)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	pA = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+300))
	pB = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if ef != pB {
		goto ad
	}
	cb = b + 292
	pC = m.G0
	aO = pC - 16
	m.G0 = aO
	eg = 4
	ih = *(*int32)(unsafe.Add(a, uint32(cb)))
	pD = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	ii = ih << 1
	if uint32(eg) < uint32(ii) {
		goto ed
	}
	eh = eg
ee:
	ij = 4
	Fn11412(m, aO+eg, ih, pD, eh, ij, ij)
	a = m.M
	pE = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if pE != 1 {
		goto ef
	}
	pF = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	pG = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Fn8633(m, pF, pG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	py = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn10249(m, b+176, py+8, o, R)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(b)+176))
	switch pz + 1 {
	case 0:
		goto cY
	case 1:
		goto c1
	default:
		goto c7
	}
bF:
	pw = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn10249(m, b+176, pw+8, o, R)
	a = m.M
	px = *(*int32)(unsafe.Add(a, uint32(b)+176))
	switch px + 1 {
	case 0:
		goto dD
	case 1:
		goto db
	default:
		goto da
	}
bE:
	pv = *(*int32)(unsafe.Add(a, uint32(o)))
	if pv == -2147483642 {
		goto d6
	}
	ee = Fn12723(m, 72)
	a = m.M
	if ee != 0 {
		goto dK
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	pI = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(pI+ef<<2))) = pA
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ef + 1
	goto a
ed:
	eh = ii
	goto ee
ef:
	pH = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(cb))) = eh
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = pH
	m.G0 = aO + 16
	goto ad
ae:
	if pJ != 0 {
		Fn12726(m, ik)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ix
	goto a
af:
	ip = 72
	en = io + em*ip
	eo = ik
	iq = em
	ir = bB * ip
eg:
	is = b + 416
	ce = 72
	base.MemoryCopy(m, is, eo, ce)
	it = b + 344
	iu = 1
	pU = *(*int32)(unsafe.Add(a, uint32(n)+60))
	pV = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn10339(m, it, G, is, aN&iu, pU, pV)
	a = m.M
	base.MemoryCopy(m, en, it, ce)
	iv = iq + iu
	iw = ir + -72
	if iw != 0 {
		en = en + ce
		eo = eo + ce
		iq = iv
		ir = iw
		goto eg
	}
	ix = iv
	goto ae
eb:
	if bB == 0 {
		ix = cc
		goto ae
	}
	pT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	io = pT
	em = cc
	goto af
eh:
	pR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	io = pR
	em = pS
	goto af
ec:
	ej = 4
	im = *(*int32)(unsafe.Add(a, uint32(cd)))
	pM = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	in = im << 1
	if uint32(ei) < uint32(in) {
		goto ei
	}
	ek = ei
ej:
	if uint32(ek) < uint32(ej) {
		goto ek
	}
	el = ek
el:
	Fn8635(m, aP+ej, im, pM, el, 8, 72)
	a = m.M
	pN = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if pN != 1 {
		goto em
	}
	pO = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	pP = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	Fn8633(m, pO, pP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	ek = in
	goto ej
ek:
	el = ej
	goto el
em:
	pQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	*(*int32)(unsafe.Add(a, uint32(cd))) = el
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = pQ
	m.G0 = aP + 16
	goto eh
ag:
	iY = ep + 16
	if iY != iB+iA<<4 {
		ds = ds + 1
		ep = iY
		goto d8
	}
	goto a
ea:
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	iG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	qa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(bC) <= uint32(qa-cg) {
		goto en
	}
	ch = b + 52
	qb = m.G0
	aR = qb - 16
	m.G0 = aR
	et = bC + cg
	if uint32(bC) <= uint32(et) {
		goto eo
	}
	iH = 0
	Fn8633(m, iH, iH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+300))
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if eq != p1 {
		goto ah
	}
	cf = b + 292
	p2 = m.G0
	aQ = p2 - 16
	m.G0 = aQ
	er = 4
	iD = *(*int32)(unsafe.Add(a, uint32(cf)))
	p3 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	iE = iD << 1
	if uint32(er) < uint32(iE) {
		goto ep
	}
	es = er
eq:
	iF = 4
	Fn11412(m, aQ+er, iD, p3, es, iF, iF)
	a = m.M
	p4 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if p4 != 1 {
		goto er
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	p6 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Fn8633(m, p5, p6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(p8+eq<<2))) = p0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eq + 1
	goto ag
ep:
	es = iE
	goto eq
er:
	p7 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	*(*int32)(unsafe.Add(a, uint32(cf))) = es
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = p7
	m.G0 = aQ + 16
	goto ah
ai:
	if p9 != 0 {
		Fn12726(m, iG)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iX
	goto ag
aj:
	iL = 72
	ey = iK + ex*iL
	ez = iG
	iM = ex
	iN = bC * iL
es:
	base.MemoryCopy(m, b+416, ez, int32(72))
	iO = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if iO == -1 {
		goto et
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if eA != iO {
		goto ak
	}
	qk = m.G0
	aS = qk - 16
	m.G0 = aS
	eB = 4
	iP = *(*int32)(unsafe.Add(a, uint32(w)))
	ql = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iQ = iP << 1
	if uint32(eB) < uint32(iQ) {
		goto eu
	}
	eC = eB
ev:
	Fn8635(m, aS+eB, iP, ql, eC, 8, 16)
	a = m.M
	qm = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if qm != 1 {
		goto ew
	}
	qn = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	qo = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Fn8633(m, qn, qo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
en:
	if bC == 0 {
		iX = cg
		goto ai
	}
	qj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iK = qj
	ex = cg
	goto aj
ex:
	qh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qi = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iK = qh
	ex = qi
	goto aj
eo:
	eu = 4
	iI = *(*int32)(unsafe.Add(a, uint32(ch)))
	qc = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	iJ = iI << 1
	if uint32(et) < uint32(iJ) {
		goto ey
	}
	ev = et
ez:
	if uint32(ev) < uint32(eu) {
		goto eA
	}
	ew = ev
eB:
	Fn8635(m, aR+eu, iI, qc, ew, 8, 72)
	a = m.M
	qd = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if qd != 1 {
		goto eC
	}
	qe = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	qf = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	Fn8633(m, qe, qf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	ev = iJ
	goto ez
eA:
	ew = eu
	goto eB
eC:
	qg = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ew
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = qg
	m.G0 = aR + 16
	goto ex
eD:
	iX = iV
	goto ai
al:
	cj = 72
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = iS
	iT = b + 344
	eD = b + 416
	base.MemoryCopy(m, iT, eD, cj)
	iU = 1
	qr = *(*int32)(unsafe.Add(a, uint32(n)+60))
	qs = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn10339(m, eD, G, iT, aN&iU, qr, qs)
	a = m.M
	base.MemoryCopy(m, ey, eD, cj)
	iV = iM + iU
	iW = iN + -72
	if iW != 0 {
		ey = ey + cj
		ez = ez + cj
		iM = iV
		iN = iW
		goto es
	}
	goto eD
et:
	ci = Fn12723(m, 48)
	a = m.M
	if ci == 0 {
		goto c6
	}
	*(*int64)(unsafe.Add(a, uint32(ci)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(ci))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 3
	iS = 1
	goto al
ak:
	qq = *(*int32)(unsafe.Add(a, uint32(b)+476))
	iR = qq + eA<<4
	*(*int64)(unsafe.Add(a, uint32(iR)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(iR))) = 2
	iS = eA + 1
	goto al
eu:
	eC = iQ
	goto ev
ew:
	qp = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = eC
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = qp
	m.G0 = aS + 16
	goto ak
eE:
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = eI
	goto h
am:
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	Fn8633(m, 1, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	Fn8633(m, 4, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	eJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = i4 + 1
	if i4 < 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = eJ
	goto h
dS:
	eI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = i3 + 1
	if 0 <= i3 {
		goto eE
	}
	goto am
dR:
	i1 = -1
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	i2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	qx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if qx != i1 {
		goto eH
	}
	eG = i2
	eH = i1
an:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = eH
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483643
	goto h
dQ:
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483644
	yd = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(t)+8)) = yd
	goto h
dP:
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	ck = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ck != 0 {
		goto eI
	}
	eE = 4
ao:
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(qv)
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = eE
	*(*int32)(unsafe.Add(a, uint32(t))) = ck
	goto h
dO:
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483646
	vG = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = vG
	goto h
dN:
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483647
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(qu)
	goto h
dL:
	i0 = iZ ^ -2147483648
	goto dM
eI:
	qw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cl = ck << 2
	cm = Fn12722(m, cl)
	a = m.M
	if cm == 0 {
		goto eG
	}
	if cl == 0 {
		eE = cm
		goto ao
	}
	base.MemoryCopy(m, cm, qw, cl)
	eE = cm
	goto ao
eH:
	if aT == 0 {
		eG = 1
		eH = 0
		goto an
	}
	eF = Fn12722(m, aT)
	a = m.M
	if eF == 0 {
		goto eF
	}
	if aT == 0 {
		goto eJ
	}
	base.MemoryCopy(m, eF, i2, aT)
eJ:
	eG = eF
	eH = aT
	goto an
eK:
	*(*int32)(unsafe.Add(a, uint32(q))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = eO
	goto i
ap:
	base.Wasm_trap_unreachable()
	for {
	}
eL:
	Fn8633(m, 1, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	Fn8633(m, 4, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	eP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = ja + 1
	if ja < 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = eP
	goto i
d1:
	eO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = i9 + 1
	if 0 <= i9 {
		goto eK
	}
	goto ap
d0:
	i7 = -1
	aU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	qC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if qC != i7 {
		goto eN
	}
	eM = i8
	eN = i7
aq:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = eM
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = eN
	*(*int32)(unsafe.Add(a, uint32(q))) = -2147483643
	goto i
dZ:
	*(*int32)(unsafe.Add(a, uint32(q))) = -2147483644
	ye = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = ye
	goto i
dY:
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cn != 0 {
		goto eO
	}
	eK = 4
ar:
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(qA)
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	goto i
dX:
	*(*int32)(unsafe.Add(a, uint32(q))) = -2147483646
	vH = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = vH
	goto i
dW:
	*(*int32)(unsafe.Add(a, uint32(q))) = -2147483647
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(qz)
	goto i
dU:
	i6 = i5 ^ -2147483648
	goto dV
eO:
	qB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	co = cn << 2
	cp = Fn12722(m, co)
	a = m.M
	if cp == 0 {
		goto eM
	}
	if co == 0 {
		eK = cp
		goto ar
	}
	base.MemoryCopy(m, cp, qB, co)
	eK = cp
	goto ar
eN:
	if aU == 0 {
		eM = 1
		eN = 0
		goto aq
	}
	eL = Fn12722(m, aU)
	a = m.M
	if eL == 0 {
		goto eL
	}
	if aU == 0 {
		goto eP
	}
	base.MemoryCopy(m, eL, i8, aU)
eP:
	eM = eL
	eN = aU
	goto aq
ac:
	qM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jf = 72
	base.MemoryCopy(m, qM+eQ*jf, b+416, jf)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eQ + 1
	Fn9637(m, b+112)
	a = m.M
	goto a
d3:
	eS = je
	goto d4
d5:
	qL = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(cq))) = eS
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = qL
	m.G0 = aV + 16
	goto ac
dI:
	Fn8570(m, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	Fn8566(m, bm+8)
	a = m.M
	goto dJ
as:
	if qV != 0 {
		Fn12726(m, jl)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jy
	goto a
at:
	jq = 72
	eY = jp + eX*jq
	eZ = jl
	jr = eX
	js = bE * jq
eQ:
	jt = b + 416
	cw = 72
	base.MemoryCopy(m, jt, eZ, cw)
	ju = b + 344
	jv = 1
	q6 = *(*int32)(unsafe.Add(a, uint32(n)+60))
	q7 = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn10339(m, ju, G, jt, aN&jv, q6, q7)
	a = m.M
	base.MemoryCopy(m, eY, ju, cw)
	jw = jr + jv
	jx = js + -72
	if jx != 0 {
		eY = eY + cw
		eZ = eZ + cw
		jr = jw
		js = jx
		goto eQ
	}
	jy = jw
	goto as
dc:
	if bE == 0 {
		jy = cu
		goto as
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jp = q5
	eX = cu
	goto at
eR:
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jp = q3
	eX = q4
	goto at
dd:
	eU = 4
	jn = *(*int32)(unsafe.Add(a, uint32(cv)))
	qY = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	jo = jn << 1
	if uint32(eT) < uint32(jo) {
		goto eS
	}
	eV = eT
eT:
	if uint32(eV) < uint32(eU) {
		goto eU
	}
	eW = eV
eV:
	Fn8635(m, aW+eU, jn, qY, eW, 8, 72)
	a = m.M
	qZ = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if qZ != 1 {
		goto eW
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	q1 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Fn8633(m, q0, q1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	eV = jo
	goto eT
eU:
	eW = eU
	goto eV
eW:
	q2 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(cv))) = eW
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = q2
	m.G0 = aW + 16
	goto eR
c9:
	jK = bF
eX:
	rq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if rq == -1 {
		goto eY
	}
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fa
	rr = Fn1785(m, jK, oV, b+344, b+416, fa)
	a = m.M
	if rr == 0 {
		goto eZ
	}
	rs = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = rs + -1
	p = *(*int32)(unsafe.Add(a, uint32(b)+344))
	jL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jL {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jL + 1
e0:
	z = *(*int32)(unsafe.Add(a, uint32(b)+416))
	jM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jM {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = jM + 1
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	jN = 1
	Fn10343(m, b+304, b+168, jN, 0)
	a = m.M
	rt = *(*int32)(unsafe.Add(a, uint32(b)+304))
	switch rt + jN {
	case 0:
		goto e2
	case 1:
		goto e3
	default:
	}
	wE = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(d))) = wI
	goto W
c8:
	u = b + 416
	jz = *(*int32)(unsafe.Add(a, uint32(o)))
	if jz < 0 {
		goto e4
	}
	jA = 3
e5:
	switch jA {
	default:
	case 1:
		goto e6
	case 2:
		goto e7
	case 3:
		goto e8
	case 4:
		goto e9
	case 5:
		goto fa
	case 6:
		goto fb
	case 7:
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = -2147483648
j:
	jF = b + 344
	jG = b + 416
	Fn10560(m, jF, jG)
	a = m.M
	rf = 0
	v0 = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = v0
	v1 = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = v1
	v2 = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = v2
	v3 = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = v3
	v4 = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(y))) = v4
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = -1
	rg = *(*int32)(unsafe.Add(a, uint32(n)+60))
	rh = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn10339(m, jG, G, jF, aN&1, rg, rh)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ri = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if e7 != ri {
		goto au
	}
	cA = b + 52
	rj = m.G0
	aY = rj - 16
	m.G0 = aY
	e8 = 4
	jH = *(*int32)(unsafe.Add(a, uint32(cA)))
	rk = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	jI = jH << 1
	if uint32(e8) < uint32(jI) {
		goto fd
	}
	e9 = e8
fe:
	Fn8635(m, aY+e8, jH, rk, e9, 8, 72)
	a = m.M
	rl = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if rl != 1 {
		goto ff
	}
	rm = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	rn = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Fn8633(m, rm, rn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fg:
	*(*int32)(unsafe.Add(a, uint32(u))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e5
	goto j
av:
	base.Wasm_trap_unreachable()
	for {
	}
fh:
	Fn8633(m, 1, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fi:
	Fn8633(m, 4, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fc:
	e6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = jE + 1
	if jE < 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e6
	goto j
fb:
	e5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = jD + 1
	if 0 <= jD {
		goto fg
	}
	goto av
fa:
	jB = -1
	aX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	jC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	re = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if re != jB {
		goto fj
	}
	e3 = jC
	e4 = jB
aw:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e4
	*(*int32)(unsafe.Add(a, uint32(u))) = -2147483643
	goto j
e9:
	*(*int32)(unsafe.Add(a, uint32(u))) = -2147483644
	yf = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = yf
	goto j
e8:
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	cx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cx != 0 {
		goto fk
	}
	e1 = 4
ax:
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(rc)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e1
	*(*int32)(unsafe.Add(a, uint32(u))) = cx
	goto j
e7:
	*(*int32)(unsafe.Add(a, uint32(u))) = -2147483646
	vZ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = vZ
	goto j
e6:
	*(*int32)(unsafe.Add(a, uint32(u))) = -2147483647
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(rb)
	goto j
e4:
	jA = jz ^ -2147483648
	goto e5
fk:
	rd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cy = cx << 2
	cz = Fn12722(m, cy)
	a = m.M
	if cz == 0 {
		goto fi
	}
	if cy == 0 {
		e1 = cz
		goto ax
	}
	base.MemoryCopy(m, cz, rd, cy)
	e1 = cz
	goto ax
fj:
	if aX == 0 {
		e3 = 1
		e4 = 0
		goto aw
	}
	e2 = Fn12722(m, aX)
	a = m.M
	if e2 == 0 {
		goto fh
	}
	if aX == 0 {
		goto fl
	}
	base.MemoryCopy(m, e2, jC, aX)
fl:
	e3 = e2
	e4 = aX
	goto aw
au:
	rp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jJ = 72
	base.MemoryCopy(m, rp+e7*jJ, b+416, jJ)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e7 + 1
	goto a
fd:
	e9 = jI
	goto fe
ff:
	ro = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	*(*int32)(unsafe.Add(a, uint32(cA))) = e9
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = ro
	m.G0 = aY + 16
	goto au
m:
	sr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	kY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ss = *(*int32)(unsafe.Add(a, uint32(kY)+8))
	if sr != ss {
		goto V
	}
	jK = kY
	goto eX
ay:
	Fn2144(m, p)
	a = m.M
	goto m
D:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fv
	cO = b + 112
	kO = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	sk = base.I32_div_u_s(kO-fw, int32(72))
	if kO == fw {
		goto fm
	}
	a4 = fw
	kP = sk
fn:
	Fn9357(m, a4+16)
	a = m.M
	kQ = a4 + 56
	sl = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if sl == -1 {
		goto fo
	}
	Fn9358(m, kQ)
	a = m.M
fo:
	sm = *(*int32)(unsafe.Add(a, uint32(a4)))
	if sm != -1 {
		goto fp
	}
	cP = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	sn = 0
	so = *(*int32)(unsafe.Add(a, _consts[10]))
	if sn < so {
		goto fq
	}
	Fn8601(m, cP)
	a = m.M
u:
	kT = kP + -1
	if kT != 0 {
		a4 = a4 + 72
		kP = kT
		goto fn
	}
fm:
	sp = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	if sp == 0 {
		goto fr
	}
	sq = *(*int32)(unsafe.Add(a, uint32(cO)))
	Fn12725(m, sq)
	a = m.M
fr:
	kU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kU {
		goto az
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kV
	if kV != 0 {
		goto az
	}
	Fn2144(m, z)
	a = m.M
az:
	kW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kW {
		goto m
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kX
	if kX != 0 {
		goto m
	}
	goto ay
fs:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ft:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fu:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+316))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+312))
	rY = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = rY
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cJ
	kq = kp * 72
	kr = cJ + kq
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kr
	if kp == 0 {
		fv = cJ
		goto D
	}
	C = cJ
	ks = kq
fv:
	kt = *(*int32)(unsafe.Add(a, uint32(C+56)))
	if kt == -2 {
		goto fw
	}
	wn = *(*int64)(unsafe.Add(a, uint32(C+60)))
	*(*int64)(unsafe.Add(a, uint32(hr))) = wn
	rZ = *(*int32)(unsafe.Add(a, uint32(C+68)))
	*(*int32)(unsafe.Add(a, uint32(hr)+8)) = rZ
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = kt
	wo = *(*int64)(unsafe.Add(a, uint32(C)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(C)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = wu
	ku = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= ku {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ku + 1
fx:
	ap = b + 176
	r0 = m.G0
	a1 = r0 - 16
	m.G0 = a1
	Fn9690(m, a1, p)
	a = m.M
	kv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kv {
		goto aA
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kw
	if kw != 0 {
		goto aA
	}
	Fn2144(m, p)
	a = m.M
aA:
	kx = *(*int32)(unsafe.Add(a, uint32(ap)+56))
	if kx == -1 {
		goto fy
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ap)+64))
	if fn != kx {
		goto fz
	}
	Fn10260(m, b+232)
	a = m.M
fz:
	*(*int32)(unsafe.Add(a, uint32(ap)+64)) = fn + 1
	r1 = *(*int32)(unsafe.Add(a, uint32(ap)+60))
	ky = r1 + fn<<4
	wv = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(ky))) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	*(*int64)(unsafe.Add(a, uint32(ky)+8)) = ww
fA:
	base.MemoryCopy(m, b+416, ap, int32(72))
	m.G0 = a1 + 16
	r2 = 0
	r3 = *(*int32)(unsafe.Add(a, _consts[10]))
	if r3 <= r2 {
		goto ft
	}
	cL = *(*int32)(unsafe.Add(a, uint32(n)+56))
	kz = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kz {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = kz + 1
fB:
	kA = *(*int32)(unsafe.Add(a, uint32(n)+64))
	kB = *(*int32)(unsafe.Add(a, uint32(n)+60))
	kC = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if kC == -1 {
		goto fC
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if fo != kC {
		goto aB
	}
	r4 = m.G0
	a2 = r4 - 16
	m.G0 = a2
	fp = 4
	kD = *(*int32)(unsafe.Add(a, uint32(w)))
	r5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kE = kD << 1
	if uint32(fp) < uint32(kE) {
		goto fD
	}
	fq = fp
fE:
	Fn8635(m, a2+fp, kD, r5, fq, 8, 16)
	a = m.M
	r6 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if r6 != 1 {
		goto fF
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	r8 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Fn8633(m, r7, r8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fG:
	wi = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(d))) = wm
	goto W
eY:
	rW = m.G0
	ao = rW - 32
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 19590479
	rX = 1
	*(*uint16)(unsafe.Add(a, uint32(ao)+28)) = uint16(rX)
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = ao + 12
	Fn11145(m, ao+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+312))
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if jQ == -2 {
		goto fH
	}
	if !(jQ < 1) {
		Fn12726(m, cB)
		a = m.M
	}
E:
	ru = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn10267(m, b+176, ru+8, b+172, R)
	a = m.M
	rv = *(*int32)(unsafe.Add(a, uint32(b)+176))
	switch rv + 1 {
	case 0:
		goto fI
	case 1:
		goto fJ
	default:
		goto fG
	}
eZ:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	jO = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < jO {
		goto a
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = jP
	if jP != 0 {
		goto a
	}
	Fn2144(m, fb)
	a = m.M
	goto a
fH:
	jR = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jR {
		goto E
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jS
	if jS != 0 {
		goto E
	}
	Fn2144(m, cB)
	a = m.M
	goto E
aC:
	kl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kl {
		goto aD
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = km
	if km != 0 {
		goto aD
	}
	Fn2144(m, z)
	a = m.M
aD:
	if kk == 0 {
		goto m
	}
	kn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kn {
		goto m
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ko
	if ko != 0 {
		goto m
	}
	goto ay
fK:
	kk = 0
	goto aC
fJ:
	rC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+188))
	rD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(bH) <= uint32(rD-cF) {
		goto fL
	}
	cG = b + 52
	rE = m.G0
	aZ = rE - 16
	m.G0 = aZ
	fc = bH + cF
	if uint32(bH) <= uint32(fc) {
		goto fM
	}
	j0 = 0
	Fn8633(m, j0, j0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fI:
	bG = b + 416
	cC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	rw = m.G0
	bn = rw - 48
	m.G0 = bn
	rx = Fn1807(m, E, p, cC)
	a = m.M
	if -1 < rx {
		nW = 0
		goto fN
	}
	cD = Fn4125(m)
	a = m.M
	if cD == 0 {
		goto fO
	}
	ry = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	rz = *(*int32)(unsafe.Add(a, _consts[2]))
	if rz == 2 {
		goto fP
	}
	Fn8564(m, bn+47)
	a = m.M
fP:
	rA = *(*int32)(unsafe.Add(a, _consts[3]))
	if ry == rA {
		goto fQ
	}
	Fn8565(m, bn+8, cD)
	a = m.M
fR:
	cE = bn + 8
	v5 = *(*int64)(unsafe.Add(a, uint32(cE)+24))
	*(*int64)(unsafe.Add(a, uint32(bG)+32)) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(cE)+16))
	*(*int64)(unsafe.Add(a, uint32(bG)+24)) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(cE)+8))
	*(*int64)(unsafe.Add(a, uint32(bG)+16)) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(cE)))
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = v8
	nW = 1
fN:
	*(*int64)(unsafe.Add(a, uint32(bG))) = nW
	jT = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jT {
		goto aE
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jU
	if jU != 0 {
		goto aE
	}
	Fn2144(m, cC)
	a = m.M
aE:
	jV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jV {
		goto aF
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jW
	if jW != 0 {
		goto aF
	}
	Fn2144(m, p)
	a = m.M
aF:
	m.G0 = bn + 48
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if v9 != 1 {
		goto fK
	}
	nX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n0
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = n0
	wa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = wa
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = nZ
	wb = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = wb
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = nY
	wc = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = wc
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = nX
	wd = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = wd
	rB = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = rB
	jX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jX {
		goto l
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jY
	if jY != 0 {
		goto l
	}
	Fn2144(m, z)
	a = m.M
	goto l
fQ:
	Fn8570(m, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fO:
	Fn8566(m, bn+8)
	a = m.M
	goto fR
aG:
	if rC != 0 {
		Fn12726(m, jZ)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kj
	kk = 1
	goto aC
aH:
	j4 = 72
	fh = jZ
	fi = j3 + fg*j4
	j5 = fg
	j6 = bH * j4
fS:
	base.MemoryCopy(m, b+416, fh, int32(72))
	j7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < j7 {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = j7 + 1
fT:
	Fn9690(m, b+344, p)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < j8 {
		goto aI
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = j9
	if j9 != 0 {
		goto aI
	}
	Fn2144(m, p)
	a = m.M
aI:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if ka == -1 {
		goto fU
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if fj != ka {
		goto aJ
	}
	rN = m.G0
	a0 = rN - 16
	m.G0 = a0
	fk = 4
	kb = *(*int32)(unsafe.Add(a, uint32(w)))
	rO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kc = kb << 1
	if uint32(fk) < uint32(kc) {
		goto fV
	}
	fl = fk
fW:
	Fn8635(m, a0+fk, kb, rO, fl, 8, 16)
	a = m.M
	rP = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if rP != 1 {
		goto fX
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	rR = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Fn8633(m, rQ, rR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	if bH == 0 {
		kj = cF
		goto aG
	}
	rM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j3 = rM
	fg = cF
	goto aH
fY:
	rK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j3 = rK
	fg = rL
	goto aH
fM:
	fd = 4
	j1 = *(*int32)(unsafe.Add(a, uint32(cG)))
	rF = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	j2 = j1 << 1
	if uint32(fc) < uint32(j2) {
		goto fZ
	}
	fe = fc
f0:
	if uint32(fe) < uint32(fd) {
		goto f1
	}
	ff = fe
f2:
	Fn8635(m, aZ+fd, j1, rF, ff, 8, 72)
	a = m.M
	rG = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if rG != 1 {
		goto f3
	}
	rH = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	rI = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	Fn8633(m, rH, rI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fZ:
	fe = j2
	goto f0
f1:
	ff = fd
	goto f2
f3:
	rJ = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	*(*int32)(unsafe.Add(a, uint32(cG))) = ff
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = rJ
	m.G0 = aZ + 16
	goto fY
f4:
	kj = kh
	goto aG
aK:
	cI = 72
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ke
	kf = b + 344
	fm = b + 416
	base.MemoryCopy(m, kf, fm, cI)
	kg = 1
	rU = *(*int32)(unsafe.Add(a, uint32(n)+60))
	rV = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn10339(m, fm, G, kf, aN&kg, rU, rV)
	a = m.M
	base.MemoryCopy(m, fi, fm, cI)
	kh = j5 + kg
	ki = j6 + -72
	if ki != 0 {
		fh = fh + cI
		fi = fi + cI
		j5 = kh
		j6 = ki
		goto fS
	}
	goto f4
fU:
	cH = Fn12723(m, 48)
	a = m.M
	if cH == 0 {
		goto fu
	}
	wg = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(cH)+8)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(cH))) = wh
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 3
	ke = 1
	goto aK
aJ:
	rT = *(*int32)(unsafe.Add(a, uint32(b)+476))
	kd = rT + fj<<4
	we = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(kd))) = we
	wf = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(kd)+8)) = wf
	ke = fj + 1
	goto aK
fV:
	fl = kc
	goto fW
fX:
	rS = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = fl
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = rS
	m.G0 = a0 + 16
	goto aJ
f5:
	fv = kr
	goto D
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = kH
	kI = b + 344
	kJ = b + 416
	kK = 72
	base.MemoryCopy(m, kI, kJ, kK)
	Fn9357(m, y)
	a = m.M
	sb = 0
	wz = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = wz
	wA = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = wA
	wB = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = wB
	wC = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = wC
	wD = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(y))) = wD
	base.MemoryCopy(m, kJ, kI, kK)
	fr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	sc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fr != sc {
		goto aM
	}
	cN = b + 52
	sd = m.G0
	a3 = sd - 16
	m.G0 = a3
	fs = 4
	kL = *(*int32)(unsafe.Add(a, uint32(cN)))
	se = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	kM = kL << 1
	if uint32(fs) < uint32(kM) {
		goto f6
	}
	ft = fs
f7:
	Fn8635(m, a3+fs, kL, se, ft, 8, 72)
	a = m.M
	sf = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if sf != 1 {
		goto f8
	}
	sg = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	sh = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Fn8633(m, sg, sh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fC:
	bo = Fn12723(m, 48)
	a = m.M
	if bo == 0 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = kA
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = kB
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = cL
	kG = 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = kG
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 3
	kH = kG
	goto aL
fw:
	fv = C + 72
	goto D
f9:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fy:
	cK = Fn12722(m, 48)
	a = m.M
	if cK == 0 {
		goto f9
	}
	wx = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	*(*int64)(unsafe.Add(a, uint32(cK)+8)) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(cK))) = wy
	*(*int32)(unsafe.Add(a, uint32(ap)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(ap)+60)) = cK
	*(*int32)(unsafe.Add(a, uint32(ap)+56)) = 3
	goto fA
aB:
	sa = *(*int32)(unsafe.Add(a, uint32(b)+476))
	cM = sa + fo<<4
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = kA
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = kB
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = cL
	kF = 1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kF
	kH = fo + kF
	goto aL
fD:
	fq = kE
	goto fE
fF:
	r9 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = fq
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r9
	m.G0 = a2 + 16
	goto aB
aM:
	fu = 72
	sj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	base.MemoryCopy(m, sj+fr*fu, b+416, fu)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fr + 1
	kN = ks + -72
	if kN != 0 {
		C = C + fu
		ks = kN
		goto fv
	}
	goto f5
f6:
	ft = kM
	goto f7
f8:
	si = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	*(*int32)(unsafe.Add(a, uint32(cN))) = ft
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = si
	m.G0 = a3 + 16
	goto aM
fp:
	Fn9645(m, a4)
	a = m.M
	goto u
fq:
	kR = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < kR {
		goto u
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = kS
	if kS != 0 {
		goto u
	}
	Fn2144(m, cP)
	a = m.M
	goto u
c5:
	s4 = *(*int32)(unsafe.Add(a, uint32(n)+68))
	s5 = 0
	cX = *(*int32)(unsafe.Add(a, _consts[43]))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[44])))
	if cY == s5 {
		goto ga
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[44]))) = s6
	s7 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[45]))) = s7 + -1
	Fn2197(m, cY)
	a = m.M
	aq = cY
gb:
	lo = 0
	lp = *(*int32)(unsafe.Add(a, _consts[43]))
	lq = *(*int32)(unsafe.Add(a, uint32(lp+3836)))
	lr = lq + 4
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	fJ = aq + -8
	*(*int32)(unsafe.Add(a, uint32(ls))) = fJ
	lt = aq + -4
	s8 = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = ls | s8&3
	*(*int32)(unsafe.Add(a, uint32(aq+28))) = lo
	*(*int32)(unsafe.Add(a, uint32(aq+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(aq+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = lo
	lu = lp + 3824
	s9 = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = s9 + 1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = lq
	*(*int32)(unsafe.Add(a, uint32(lr))) = fJ
	T = aq
gc:
	if T == 0 {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	Fn10267(m, b+176, s4+8, b+112, R)
	a = m.M
	ta = *(*int32)(unsafe.Add(a, uint32(b)+176))
	switch ta + 1 {
	case 0:
		goto ge
	case 1:
		goto gf
	default:
	}
	xy = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(d))) = xC
gg:
	l7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < l7 {
		goto b
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = l8
	if l8 != 0 {
		goto b
	}
	Fn2144(m, T)
	a = m.M
	goto b
c4:
	su = *(*int32)(unsafe.Add(a, uint32(n)+68))
	sv = *(*int32)(unsafe.Add(a, uint32(n)+60))
	sw = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn10341(m, b+416, su+8, sv, sw, R)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if kZ != -1 {
		wO = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = wO
		wP = *(*int64)(unsafe.Add(a, uint32(b)+440))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = wP
		wQ = *(*int64)(unsafe.Add(a, uint32(b)+432))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = wQ
		wR = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = wR
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = a5
		*(*int32)(unsafe.Add(a, uint32(d))) = kZ
		goto b
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+72)))
	if a5 == 0 {
		goto gh
	}
	if uint32(k0) < 2 {
		goto gi
	}
	bI = b + 416
	bp = *(*int32)(unsafe.Add(a, uint32(n)+56))
	sx = m.G0
	bq = sx - 48
	m.G0 = bq
	k1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < k1 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = k1 + 1
gj:
	sy = Fn1807(m, E, bp, a5)
	a = m.M
	if -1 < sy {
		n1 = 0
		goto gk
	}
	cQ = Fn4125(m)
	a = m.M
	if cQ == 0 {
		goto gl
	}
	sz = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	sA = *(*int32)(unsafe.Add(a, _consts[2]))
	if sA == 2 {
		goto gm
	}
	Fn8564(m, bq+47)
	a = m.M
gm:
	sB = *(*int32)(unsafe.Add(a, _consts[3]))
	if sz == sB {
		goto gn
	}
	Fn8565(m, bq+8, cQ)
	a = m.M
gp:
	cR = bq + 8
	wS = *(*int64)(unsafe.Add(a, uint32(cR)+24))
	*(*int64)(unsafe.Add(a, uint32(bI)+32)) = wS
	wT = *(*int64)(unsafe.Add(a, uint32(cR)+16))
	*(*int64)(unsafe.Add(a, uint32(bI)+24)) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(cR)+8))
	*(*int64)(unsafe.Add(a, uint32(bI)+16)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = wV
	n1 = 1
gk:
	*(*int64)(unsafe.Add(a, uint32(bI))) = n1
	k2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < k2 {
		goto aN
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = k3
	if k3 != 0 {
		goto aN
	}
	Fn2144(m, a5)
	a = m.M
aN:
	k4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < k4 {
		goto aO
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = k5
	if k5 != 0 {
		goto aO
	}
	Fn2144(m, bp)
	a = m.M
aO:
	m.G0 = bq + 48
	sC = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if sC == 0 {
		goto a
	}
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n5
	k6 = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k6
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = n5
	wW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = wW
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = n4
	wX = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = wX
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = n3
	wY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = wY
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = n2
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = wZ
	sD = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = sD
	nn = b
	no = k6
	np = E
	goto bK
gh:
	switch k0 {
	case 0:
		goto gq
	case 1:
		goto gr
	default:
	case 3:
		goto gs
	}
	Fn8594(m, 19779544, 81, 19576744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gi:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+300))
	sE = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if fx != sE {
		goto aP
	}
	cS = b + 292
	sF = m.G0
	a6 = sF - 16
	m.G0 = a6
	fy = 4
	k7 = *(*int32)(unsafe.Add(a, uint32(cS)))
	sG = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	k8 = k7 << 1
	if uint32(fy) < uint32(k8) {
		goto gt
	}
	fz = fy
gu:
	k9 = 4
	Fn11412(m, a6+fy, k7, sG, fz, k9, k9)
	a = m.M
	sH = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if sH != 1 {
		goto gv
	}
	sI = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	sJ = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Fn8633(m, sI, sJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gn:
	Fn8570(m, cQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gl:
	Fn8566(m, bq+8)
	a = m.M
	goto gp
aP:
	sL = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(sL+fx<<2))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fx + 1
	goto a
gt:
	fz = k8
	goto gu
gv:
	sK = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(cS))) = fz
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = sK
	m.G0 = a6 + 16
	goto aP
F:
	if oU == 0 {
		goto gw
	}
	la = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uint32(la) < 2 {
		goto gx
	}
	sP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	sQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	lb = sQ
	lc = sP
gy:
	if lc != 0 {
		ld = lb
		goto gz
	}
gw:
	ld = n + 32
gz:
	Fn10342(m, b+176, ld)
	a = m.M
	v = b + 344
	le = *(*int32)(unsafe.Add(a, uint32(D)))
	if le < 0 {
		goto gA
	}
	lf = 3
gB:
	switch lf {
	default:
	case 1:
		goto gC
	case 2:
		goto gD
	case 3:
		goto gE
	case 4:
		goto gF
	case 5:
		goto gG
	case 6:
		goto gH
	case 7:
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483648
k:
	Fn10560(m, b+416, b+344)
	a = m.M
	xg = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = xj
	xk = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(H))) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(w))) = xl
	sV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = sV
	fG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	sW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fG != sW {
		goto aQ
	}
	cW = b + 52
	sX = m.G0
	a8 = sX - 16
	m.G0 = a8
	fH = 4
	lk = *(*int32)(unsafe.Add(a, uint32(cW)))
	sY = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	ll = lk << 1
	if uint32(fH) < uint32(ll) {
		goto gJ
	}
	fI = fH
gK:
	Fn8635(m, a8+fH, lk, sY, fI, 8, 72)
	a = m.M
	sZ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if sZ != 1 {
		goto gL
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	s1 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Fn8633(m, s0, s1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gq:
	sO = 0
	xa = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = xa
	xb = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = xb
	xc = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = xc
	xd = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = xd
	xe = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = xe
	goto F
gr:
	sN = 0
	w5 = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w5
	w6 = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w6
	w7 = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w7
	w8 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w8
	w9 = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w9
	goto F
gs:
	sM = 0
	w0 = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w0
	w1 = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w1
	w2 = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w2
	w3 = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w3
	w4 = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w4
	goto F
gx:
	lb = n + 4
	lc = la
	goto gy
gM:
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = fE
	goto k
aR:
	base.Wasm_trap_unreachable()
	for {
	}
gN:
	Fn8633(m, 1, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gO:
	Fn8633(m, 4, cU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gI:
	fF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = lj + 1
	if lj < 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = fF
	goto k
gH:
	fE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	li = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = li + 1
	if 0 <= li {
		goto gM
	}
	goto aR
gG:
	lg = -1
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	lh = *(*int32)(unsafe.Add(a, uint32(D)+8))
	sU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if sU != lg {
		goto gP
	}
	fC = lh
	fD = lg
aS:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = fC
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = fD
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483643
	goto k
gF:
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483644
	yg = *(*float64)(unsafe.Add(a, uint32(D)+8))
	*(*float64)(unsafe.Add(a, uint32(v)+8)) = yg
	goto k
gE:
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(D)+12)))
	cT = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if cT != 0 {
		goto gQ
	}
	fA = 4
aT:
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(sS)
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = fA
	*(*int32)(unsafe.Add(a, uint32(v))) = cT
	goto k
gD:
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483646
	xf = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = xf
	goto k
gC:
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483647
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(sR)
	goto k
gA:
	lf = le ^ -2147483648
	goto gB
gQ:
	sT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cU = cT << 2
	cV = Fn12722(m, cU)
	a = m.M
	if cV == 0 {
		goto gO
	}
	if cU == 0 {
		fA = cV
		goto aT
	}
	base.MemoryCopy(m, cV, sT, cU)
	fA = cV
	goto aT
gP:
	if a7 == 0 {
		fC = 1
		fD = 0
		goto aS
	}
	fB = Fn12722(m, a7)
	a = m.M
	if fB == 0 {
		goto gN
	}
	if a7 == 0 {
		goto gR
	}
	base.MemoryCopy(m, fB, lh, a7)
gR:
	fC = fB
	fD = a7
	goto aS
aQ:
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lm = 72
	base.MemoryCopy(m, s3+fG*lm, b+416, lm)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fG + 1
	goto a
gJ:
	fI = ll
	goto gK
gL:
	s2 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(cW))) = fI
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = s2
	m.G0 = a8 + 16
	goto aQ
gS:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gT:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gU:
	Fn8570(m, cZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gd:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ga:
	ln = Fn4220(m, 20190240)
	a = m.M
	if ln != 0 {
		aq = ln
		goto gb
	}
	Fn1777(m, 20193444)
	a = m.M
	T = 0
	goto gc
o:
	l5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < l5 {
		goto a
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = l6
	if l6 != 0 {
		goto a
	}
	Fn2144(m, T)
	a = m.M
	goto a
gf:
	tz = *(*int32)(unsafe.Add(a, uint32(b)+180))
	lG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	tA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(bJ) <= uint32(tA-c3) {
		goto gV
	}
	c4 = b + 52
	tB = m.G0
	a9 = tB - 16
	m.G0 = a9
	fM = bJ + c3
	if uint32(bJ) <= uint32(fM) {
		goto gW
	}
	lH = 0
	Fn8633(m, lH, lH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ge:
	U = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = U
	tb = *(*int32)(unsafe.Add(a, uint32(U)+4))
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(tb)+87)))
	if tc&32 != 0 {
		goto gX
	}
	lv = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < lv {
		goto gY
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = lv + 1
gY:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = U
	td = m.G0
	I = td - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(I))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 19576592
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b + 416
	n6 = 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(n6)%64) | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(n6)%64) | base.I64_extend_i32_u(I)
	Fn8594(m, 16780435, I+16, 19576760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gX:
	if E == 0 {
		goto aU
	}
	fK = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if U == 0 {
		goto gZ
	}
	te = *(*int32)(unsafe.Add(a, uint32(fK+84)))
	if te&536870912 != 0 {
		goto g0
	}
gZ:
	if fK == 20193232 {
		goto g1
	}
	tf = Fn2627(m, fK, 20193232)
	a = m.M
	if tf == 0 {
		goto aU
	}
g1:
	tg = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn4116(m, tg, 16792923)
	a = m.M
	fL = -1
aV:
	if -1 < fL {
		goto g2
	}
	ti = 0
	tj = *(*int32)(unsafe.Add(a, _consts[20]))
	lw = tj + 88
	cZ = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ti
	if cZ == 0 {
		goto g3
	}
	tk = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	tl = *(*int32)(unsafe.Add(a, _consts[2]))
	if tl == 2 {
		goto g4
	}
	tm = 0
	tn = m.G0
	br = tn - 16
	m.G0 = br
	lx = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = tm
	ly = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = ly
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = lx
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = b + 575
	to = *(*int32)(unsafe.Add(a, _consts[2]))
	if to != 2 {
		goto g5
	}
	Fn4273(m, ly)
	a = m.M
	tp = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = lx
	tq = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if tq == tp {
		goto aW
	}
	Fn8563(m)
	a = m.M
aW:
	m.G0 = br + 16
g4:
	tr = *(*int32)(unsafe.Add(a, _consts[3]))
	if tk == tr {
		goto gU
	}
	c0 = b + 536
	lz = 0
	ts = m.G0
	lA = 48
	A = ts - lA
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = cZ
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(lz)
	*(*uint8)(unsafe.Add(a, uint32(A)+36)) = uint8(lz)
	tt = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+47)) = uint8(tt)
	Fn11411(m, A+36, A+47)
	a = m.M
	xm = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(c0)+24)) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(c0)+16)) = xn
	xo = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(c0)+8)) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c0))) = xp
	m.G0 = A + lA
g6:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	xq = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = xr
	xs = *(*int64)(unsafe.Add(a, uint32(b6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = xt
	xu = *(*int64)(unsafe.Add(a, uint32(b6)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(b6)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = xx
	tu = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = tu
	tv = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(b+344)))
	tw = *(*int32)(unsafe.Add(a, _consts[10]))
	if tv < tw {
		goto g7
	}
	Fn8601(m, c2)
	a = m.M
g8:
	goto gg
g2:
	tx = 0
	ty = *(*int32)(unsafe.Add(a, _consts[10]))
	if tx < ty {
		goto g9
	}
	Fn8601(m, U)
	a = m.M
	goto o
g0:
	th = Fn1825(m, E, U, 1, 0)
	a = m.M
	fL = th
	goto aV
aU:
	Fn4147(m, 16960634, 4369)
	a = m.M
	fL = -1
	goto aV
g3:
	bs = b + 536
	c1 = Fn12722(m, 8)
	a = m.M
	if c1 != 0 {
		goto ha
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g5:
	Fn11406(m, br+4)
	a = m.M
	goto aW
ha:
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(c1))) = 19765396
	lB = 0
	*(*uint8)(unsafe.Add(a, uint32(bs)+28)) = uint8(lB)
	*(*int32)(unsafe.Add(a, uint32(bs)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bs)+20)) = c1
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(lB)
	goto g6
g7:
	lC = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < lC {
		goto aX
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = lD
	if lD != 0 {
		goto aX
	}
	Fn2144(m, c2)
	a = m.M
aX:
	goto g8
g9:
	lE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lE {
		goto o
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lF
	if lF != 0 {
		goto o
	}
	Fn2144(m, U)
	a = m.M
	goto o
aY:
	if tz != 0 {
		Fn12726(m, lG)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l4
	goto o
aZ:
	lL = 72
	fR = lG
	fS = lK + fQ*lL
	lM = fQ
	lN = bJ * lL
hb:
	base.MemoryCopy(m, b+416, fR, int32(72))
	tK = 0
	tL = *(*int32)(unsafe.Add(a, _consts[10]))
	if tL <= tK {
		goto gT
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+56))
	lO = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < lO {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = lO + 1
hc:
	lP = *(*int32)(unsafe.Add(a, uint32(n)+64))
	lQ = *(*int32)(unsafe.Add(a, uint32(n)+60))
	lR = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if lR == -1 {
		goto hd
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if fT != lR {
		goto a0
	}
	tM = m.G0
	ba = tM - 16
	m.G0 = ba
	fU = 4
	lS = *(*int32)(unsafe.Add(a, uint32(w)))
	tN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	lT = lS << 1
	if uint32(fU) < uint32(lT) {
		goto he
	}
	fV = fU
hf:
	Fn8635(m, ba+fU, lS, tN, fV, 8, 16)
	a = m.M
	tO = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if tO != 1 {
		goto hg
	}
	tP = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	tQ = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Fn8633(m, tP, tQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gV:
	if bJ == 0 {
		l4 = c3
		goto aY
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lK = tJ
	fQ = c3
	goto aZ
hh:
	tH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lK = tH
	fQ = tI
	goto aZ
gW:
	fN = 4
	lI = *(*int32)(unsafe.Add(a, uint32(c4)))
	tC = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	lJ = lI << 1
	if uint32(fM) < uint32(lJ) {
		goto hi
	}
	fO = fM
hj:
	if uint32(fO) < uint32(fN) {
		goto hk
	}
	fP = fO
hl:
	Fn8635(m, a9+fN, lI, tC, fP, 8, 72)
	a = m.M
	tD = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if tD != 1 {
		goto hm
	}
	tE = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	tF = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	Fn8633(m, tE, tF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hi:
	fO = lJ
	goto hj
hk:
	fP = fN
	goto hl
hm:
	tG = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	*(*int32)(unsafe.Add(a, uint32(c4))) = fP
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = tG
	m.G0 = a9 + 16
	goto hh
hn:
	l4 = lY
	goto aY
a1:
	c7 = 72
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = lW
	lX = b + 344
	base.MemoryCopy(m, lX, b+416, c7)
	base.MemoryCopy(m, fS, lX, c7)
	lY = lM + 1
	lZ = lN + -72
	if lZ != 0 {
		fR = fR + c7
		fS = fS + c7
		lM = lY
		lN = lZ
		goto hb
	}
	goto hn
hd:
	bt = Fn12723(m, 48)
	a = m.M
	if bt == 0 {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = lP
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = lQ
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = c5
	lV = 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = lV
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 3
	lW = lV
	goto a1
a0:
	tS = *(*int32)(unsafe.Add(a, uint32(b)+476))
	c6 = tS + fT<<4
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = lP
	*(*int32)(unsafe.Add(a, uint32(c6)+8)) = lQ
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = c5
	lU = 1
	*(*int32)(unsafe.Add(a, uint32(c6))) = lU
	lW = fT + lU
	goto a1
he:
	fV = lT
	goto hf
hg:
	tR = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = fV
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = tR
	m.G0 = ba + 16
	goto a0
a2:
	if tT != 0 {
		Fn12726(m, l9)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mm
	goto a
a3:
	me = 72
	f1 = md + f0*me
	f2 = l9
	mf = f0
	mg = bK * me
ho:
	mh = b + 416
	da = 72
	base.MemoryCopy(m, mh, f2, da)
	mi = b + 344
	mj = 1
	t4 = *(*int32)(unsafe.Add(a, uint32(n)+60))
	t5 = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn10339(m, mi, G, mh, aN&mj, t4, t5)
	a = m.M
	base.MemoryCopy(m, f1, mi, da)
	mk = mf + mj
	ml = mg + -72
	if ml != 0 {
		f1 = f1 + da
		f2 = f2 + da
		mf = mk
		mg = ml
		goto ho
	}
	mm = mk
	goto a2
c2:
	if bK == 0 {
		mm = c8
		goto a2
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	md = t3
	f0 = c8
	goto a3
hp:
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	md = t1
	f0 = t2
	goto a3
c3:
	fX = 4
	mb = *(*int32)(unsafe.Add(a, uint32(c9)))
	tW = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	mc = mb << 1
	if uint32(fW) < uint32(mc) {
		goto hq
	}
	fY = fW
hr:
	if uint32(fY) < uint32(fX) {
		goto hs
	}
	fZ = fY
ht:
	Fn8635(m, bb+fX, mb, tW, fZ, 8, 72)
	a = m.M
	tX = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if tX != 1 {
		goto hu
	}
	tY = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	tZ = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Fn8633(m, tY, tZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hq:
	fY = mc
	goto hr
hs:
	fZ = fX
	goto ht
hu:
	t0 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	*(*int32)(unsafe.Add(a, uint32(c9))) = fZ
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = t0
	m.G0 = bb + 16
	goto hp
cZ:
	if E == 0 {
		goto a4
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if V == 0 {
		goto hv
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(f3+84)))
	if t9&536870912 != 0 {
		goto hw
	}
hv:
	if f3 == 20193232 {
		goto hx
	}
	ua = Fn2627(m, f3, 20193232)
	a = m.M
	if ua == 0 {
		goto a4
	}
hx:
	ub = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn4116(m, ub, 16792923)
	a = m.M
	f4 = -1
a5:
	if -1 < f4 {
		goto hy
	}
	ud = 0
	ue = *(*int32)(unsafe.Add(a, _consts[20]))
	mo = ue + 88
	db = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = ud
	if db == 0 {
		goto hz
	}
	uf = *(*int32)(unsafe.Add(a, uint32(db)+4))
	ug = *(*int32)(unsafe.Add(a, _consts[2]))
	if ug == 2 {
		goto hA
	}
	uh = 0
	ui = m.G0
	bu = ui - 16
	m.G0 = bu
	mp = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = uh
	mq = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = mq
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = mp
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = b + 575
	uj = *(*int32)(unsafe.Add(a, _consts[2]))
	if uj != 2 {
		goto hB
	}
	Fn4273(m, mq)
	a = m.M
	uk = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = mp
	ul = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if ul == uk {
		goto a6
	}
	Fn8563(m)
	a = m.M
a6:
	m.G0 = bu + 16
hA:
	um = *(*int32)(unsafe.Add(a, _consts[3]))
	if uf == um {
		goto cU
	}
	dc = b + 496
	mr = 0
	un = m.G0
	ms = 48
	B = un - ms
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = db
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(mr)
	*(*uint8)(unsafe.Add(a, uint32(B)+36)) = uint8(mr)
	uo = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+47)) = uint8(uo)
	Fn11411(m, B+36, B+47)
	a = m.M
	xD = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(dc)+24)) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(dc)+16)) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(dc)+8)) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(dc))) = xG
	m.G0 = B + ms
hC:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	xH = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(b5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = xJ
	xK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(b5)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b5)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = xN
	xO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = xO
	up = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = up
	uq = 0
	de = *(*int32)(unsafe.Add(a, uint32(b+344)))
	ur = *(*int32)(unsafe.Add(a, _consts[10]))
	if uq < ur {
		goto hD
	}
	Fn8601(m, de)
	a = m.M
hE:
	goto b
hy:
	us = 0
	ut = *(*int32)(unsafe.Add(a, _consts[10]))
	if us < ut {
		goto hF
	}
	Fn8601(m, V)
	a = m.M
	goto a
hw:
	uc = Fn1825(m, E, V, 1, 0)
	a = m.M
	f4 = uc
	goto a5
a4:
	Fn4147(m, 16960634, 4369)
	a = m.M
	f4 = -1
	goto a5
hz:
	bv = b + 496
	dd = Fn12722(m, 8)
	a = m.M
	if dd != 0 {
		goto hG
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hB:
	Fn11406(m, bu+4)
	a = m.M
	goto a6
hG:
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(dd))) = 19765396
	mt = 0
	*(*uint8)(unsafe.Add(a, uint32(bv)+28)) = uint8(mt)
	*(*int32)(unsafe.Add(a, uint32(bv)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bv)+20)) = dd
	*(*int32)(unsafe.Add(a, uint32(bv)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(mt)
	goto hC
hD:
	mu = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < mu {
		goto a7
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = mv
	if mv != 0 {
		goto a7
	}
	Fn2144(m, de)
	a = m.M
a7:
	goto hE
hF:
	mw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mw {
		goto a
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = mx
	if mx != 0 {
		goto a
	}
	Fn2144(m, V)
	a = m.M
	goto a
cV:
	bL = mE + 16
	mH = mD
hH:
	mI = *(*int32)(unsafe.Add(a, uint32(bL+-12)))
	ar = *(*int32)(unsafe.Add(a, uint32(bL+-8)))
	ux = Fn10344(m, c+344, mI, ar)
	a = m.M
	if ux != 0 {
		goto a8
	}
	K = c + 416
	uy = 19576960
	uz = m.G0
	bw = uz - 32
	m.G0 = bw
	mJ = bw + 16
	Fn10559(m, mJ, bL)
	a = m.M
	Fn10560(m, bw, mJ)
	a = m.M
	if ar != 0 {
		goto hI
	}
	f6 = 1
a9:
	bx = Fn12722(m, 48)
	a = m.M
	if bx == 0 {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = f6
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(K)+60)) = bx
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = 3
	xV = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(K))) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = xW
	xX = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = xX
	xY = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = xY
	xZ = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = xZ
	x0 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(K)+40)) = x0
	x1 = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(K)+48)) = x1
	m.G0 = bw + 32
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	uA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if f7 != uA {
		goto ba
	}
	dh = c + 52
	uB = m.G0
	bd = uB - 16
	m.G0 = bd
	f8 = 4
	mK = *(*int32)(unsafe.Add(a, uint32(dh)))
	uC = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	mL = mK << 1
	if uint32(f8) < uint32(mL) {
		goto hK
	}
	f9 = f8
hL:
	Fn8635(m, bd+f8, mK, uC, f9, 8, 72)
	a = m.M
	uD = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if uD != 1 {
		goto hM
	}
	uE = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	uF = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Fn8633(m, uE, uF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	mN = mH + -32
	if mN == 0 {
		goto A
	}
	bL = bL + 32
	mH = mN
	goto hH
hJ:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hN:
	Fn8633(m, 1, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hI:
	dg = Fn12722(m, ar)
	a = m.M
	if dg == 0 {
		goto hN
	}
	if ar == 0 {
		f6 = dg
		goto a9
	}
	base.MemoryCopy(m, dg, mI, ar)
	f6 = dg
	goto a9
ba:
	uH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	mM = 72
	base.MemoryCopy(m, uH+f7*mM, c+416, mM)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f7 + 1
	goto a8
hK:
	f9 = mL
	goto hL
hM:
	uG = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(dh))) = f9
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = uG
	m.G0 = bd + 16
	goto ba
cQ:
	mX = 0
	mY = base.B2i32(mA == mX)
	mZ = c + 416
	gc = c + 292
	m0 = 19576776
	uO = m.G0
	L = uO - 48
	m.G0 = L
	uP = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = bM
	ge = Fn2567(m, bM)
	a = m.M
	if ge == mX {
		goto hO
	}
	if bM == 0 {
		goto hP
	}
	m1 = bM << 2
	gf = m1
	gg = ge + 16
	dj = 0
	gh = gd
hQ:
	if gf != 0 {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = dj
	m4 = dj
hS:
	if bM != m4 {
		goto hT
	}
hP:
	m5 = 0
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m5
	*(*int32)(unsafe.Add(a, uint32(mZ)+4)) = ge
	if uP == m5 {
		goto hU
	}
	Fn12725(m, gd)
	a = m.M
hU:
	m.G0 = L + 48
	m6 = 1
	uS = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if uS != m6 {
		goto hV
	}
	n8 = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = ob
	m7 = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = m7
	*(*int64)(unsafe.Add(a, uint32(c)+420)) = ob
	x3 = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = x3
	*(*int64)(unsafe.Add(a, uint32(c)+428)) = oa
	x4 = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = x4
	*(*int64)(unsafe.Add(a, uint32(c)+436)) = n9
	x5 = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(x)+20)) = x5
	*(*int64)(unsafe.Add(a, uint32(c)+444)) = n8
	x6 = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(x)+28)) = x6
	uT = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = uT
	dm = m6
	W = c
	gm = mY
	gn = m7
	bN = bc
	goto L
cT:
	mU = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < mU {
		goto z
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = mV
	if mV != 0 {
		goto z
	}
	Fn2144(m, di)
	a = m.M
	goto z
hT:
	Fn8840(m, L, L+4, 19579554, 223, m0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hO:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hW:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = gi
	if gj == gd+m1 {
		m4 = gi
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 0
	uR = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = uR
	Fn8859(m, L+8)
	a = m.M
	Fn8594(m, 19579444, 221, m0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hR:
	uQ = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = uQ
	m2 = 4
	gi = dj + 1
	gj = gh + m2
	m3 = gf + -4
	if m3 != 0 {
		gf = m3
		gg = gg + m2
		dj = gi
		gh = gj
		goto hQ
	}
	goto hW
hV:
	m8 = c + 344
	uU = *(*int32)(unsafe.Add(a, uint32(c)+420))
	dk = Fn2567(m, 2)
	a = m.M
	if dk != 0 {
		goto hX
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hY:
	uV = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if uV != 1 {
		goto hZ
	}
	oc = *(*int64)(unsafe.Add(a, uint32(c)+376))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = of
	m9 = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = m9
	*(*int64)(unsafe.Add(a, uint32(c)+420)) = of
	x7 = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = x7
	*(*int64)(unsafe.Add(a, uint32(c)+428)) = oe
	x8 = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = x8
	*(*int64)(unsafe.Add(a, uint32(c)+436)) = od
	x9 = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(x)+20)) = x9
	*(*int64)(unsafe.Add(a, uint32(c)+444)) = oc
	ya = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(x)+28)) = ya
	uW = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = uW
	dm = m9
	W = c
	gm = mY
	gn = 0
	bN = bc
	goto L
hX:
	*(*int32)(unsafe.Add(a, uint32(dk)+20)) = bc
	*(*int32)(unsafe.Add(a, uint32(dk)+16)) = uU
	*(*int32)(unsafe.Add(a, uint32(m8)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(m8))) = 0
	goto hY
hZ:
	uX = *(*int32)(unsafe.Add(a, uint32(c)+348))
	*(*int32)(unsafe.Add(a, uint32(x))) = -1
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = uX
	gk = c + 52
	na = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(gk)+8))
	if nb == 0 {
		goto h0
	}
	nc = nb
	be = na
h1:
	Fn9357(m, be+16)
	a = m.M
	nd = be + 56
	uY = *(*int32)(unsafe.Add(a, uint32(nd)))
	if uY == -1 {
		goto h2
	}
	Fn9358(m, nd)
	a = m.M
h2:
	uZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if uZ != -1 {
		goto h3
	}
	dl = *(*int32)(unsafe.Add(a, uint32(be+4)))
	u0 = 0
	u1 = *(*int32)(unsafe.Add(a, _consts[10]))
	if u0 < u1 {
		goto h4
	}
	Fn8601(m, dl)
	a = m.M
v:
	ng = nc + -1
	if ng != 0 {
		nc = ng
		be = be + 72
		goto h1
	}
h0:
	u2 = *(*int32)(unsafe.Add(a, uint32(gk)))
	if u2 == 0 {
		goto h5
	}
	Fn12725(m, na)
	a = m.M
h5:
	at = c
	goto d
h3:
	Fn9645(m, be)
	a = m.M
	goto v
h4:
	ne = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ne {
		goto v
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = nf
	if nf != 0 {
		goto v
	}
	Fn2144(m, dl)
	a = m.M
	goto v
bO:
	Fn9645(m, bf)
	a = m.M
	goto q
bP:
	nw = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < nw {
		goto q
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = nx
	if nx != 0 {
		goto q
	}
	Fn2144(m, dn)
	a = m.M
	goto q
y:
	if dm != 0 {
		at = W
		goto d
	}
	X = W
	goto n
bp:
	nE = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < nE {
		goto w
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = nF
	if nF != 0 {
		goto w
	}
	Fn2144(m, do)
	a = m.M
	goto w
}
func Fn10841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, lC, b, n, A, ev, gB, ew, gC, lD, gD, lE, B, C, gE, gF int32
	var lF, gG, aS, lG, cN, ex, J, gH, gI, gJ, gK, gL, gM, gN, lH, ey int32
	var lI, ez, gO, lJ, aT, lK, lL, gP, bn, lM, bZ, lN, lO, gQ, gR, gS int32
	var bo, gT, cO, gU, aU, lP, lQ, lR, eA, gV, gW, gX, gY, lS, gZ, eB int32
	var lT, g0, eC, g1, cP, cQ, g2, g3, W, g4, g5, g6, eD, cR, g7, l int32
	var cS, b0, b1, p, b2, eE, g8, g9, ha, hb, lU, hc, hd, he, eF, bp int32
	var bq, eG, eH, eI, aV, eJ, K, hf, eK, lV, aW, eL, lW, lX, lY, hg int32
	var hh, br, lZ, hi, hj, l4, hk, l5, hl, hm, l6, hn, ho, hp, l7, b3 int32
	var hq, hr, hs, cT, cU, bs, l8, l9, ht, ma, mb, hu, bt, mc, md, me int32
	var mf, bu, hv, hw, mg, mh, mi, mj, hx, mk, hy, u, ml, bv, cV, hz int32
	var cW, eM, cX, eN, mm, mn, t, eO, aX, bw, b4, eP, eQ, mo, mp, b5 int32
	var mq, cY, hA, mr, cZ, c0, ms, mt, b6, mu, hB, c1, hC, hD, eR, eS int32
	var bx, mv, c2, c3, mw, mx, b7, my, hE, c4, eT, hF, hG, eU, c5, eV int32
	var by, aY, c6, mz, mA, hH, c7, mB, mC, mD, mE, bz, hI, hJ, mF, mG int32
	var mH, mI, hK, mJ, hL, v, mK, bA, c8, hM, mL, mM, mN, hN, mO, c9 int32
	var bB, mP, mQ, da, b8, D, b9, mR, mS, hO, hP, z, aZ, ax, hQ, hR int32
	var hS, mT, mU, mV, eW, hT, hU, db, a0, a1, a2, a3, hV, hW, hX, hY int32
	var eX, eY, eZ, hZ, bC, ay, x, X, az, a4, a5, mW, E, bD, h0, h1 int32
	var e0, mX, h2, bE, mY, mZ, m0, dc, h3, h4, dd, m1, m2, e1, bF, e2 int32
	var h5, h6, h7, h8, e3, m3, h9, ia, e4, ib, m4, m5, m6, m7, m8, m9 int32
	var na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np int32
	var nq, ic, id, ie, ig, ih, ii, ij, ik, de, e5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, fe, df, F, ff, fg, a6, a7, ca, a8, cb, il, im, nr int32
	var ns, fh, in, nt, io, a9, nu, bG, nv, fi, nw, dg, nx, ba, fj, ip int32
	var ny, iq, fk, ir, nz, nA, nB, nC, nD, is, it, cc, nE, dh, di, nF int32
	var bb, fl, iu, fm, iv, nG, iw, fn, fo, nH, nI, nJ, nK, nL, nM, nN int32
	var ix, fp, iy, fq, fr, iz, iA, iB, dj, iC, iD, nO, nP, iE, iF, fs int32
	var bH, bI, dk, iG, iH, dl, iI, nQ, nR, cd, ce, cf, cg, ch, ci, cj int32
	var dm, iJ, iK, dn, iL, iM, bJ, bK, bL, bM, bN, bO, bP, bQ, iN, nS int32
	var nT, nU, iO, iP, ft, nV, do, nW, bc, fu, iQ, nX, iR, fv, iS, nY int32
	var nZ, n0, n1, n2, iT, n3, n4, iU, iV, n5, dp, bR, n6, dq, dr, n7 int32
	var bd, fw, iW, fx, iX, n8, iY, fy, fz, n9, oa, ob, oc, od, ds, iZ int32
	var oe, fA, of, og, oh, oi, oj, ok, ol, om, on, i0, i1, oo, fB, op int32
	var dt, oq, be, fC, i2, or, i3, fD, os, ot, ou, ov, ow, L, ox, N int32
	var O, Y, Z, P, aa, fE, i4, du, dv, dw, i5, i6, i7, i8, i9, Q int32
	var bS, ja, jb, jc, jd, oy, fF, oz, oA, ab, je, bT, jf, ck, oB, s int32
	var oC, oD, cl, G, cm, oE, oF, jg, k, bU, dx, oG, oH, fG, fH, fI int32
	var fJ, fK, fL, fM, jh, ji, r, aA, bV, oI, oJ, cn, co, cp, cq, cr int32
	var cs, ct, dy, jj, fN, jk, jl, fO, jm, q, jn, oK, cu, oL, jo, jp int32
	var jq, oM, oN, jr, dz, cv, dA, oO, oP, fP, fQ, fR, fS, fT, fU, fV int32
	var js, jt, dB, ju, oQ, jv, jw, cw, oR, fW, oS, dC, oT, bf, fX, jx int32
	var oU, jy, fY, oV, oW, oX, oY, oZ, H, jz, dD, jA, jB, dE, jC, jD int32
	var jE, jF, jG, jH, jI, o0, o1, o2, o3, o4, dF, o5, jJ, jK, jL, jM int32
	var cx, o6, o7, fZ, o8, dG, o9, bg, f0, jN, pa, jO, f1, pb, pc, pd int32
	var pe, jP, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, f2, jQ, jR, f3, jS, pf, pg, ph, aB int32
	var pi, pj, f4, dS, jT, f5, pk, bh, jU, jV, pl, pm, dT, pn, po, jW int32
	var jX, jY, pp, pq, dU, jZ, j0, j1, j2, j3, cy, pr, j4, ps, pt, aC int32
	var pu, pv, R, j5, j6, f6, f7, f8, f9, j7, j8, ga, j9, ka, pw, px int32
	var py, dV, dW, dX, dY, gb, kb, kc, kd, ke, gc, kf, dZ, pz, pA, kg int32
	var kh, ki, gd, pB, pC, pD, pE, ge, kj, kk, kl, bi, km, pF, pG, d0 int32
	var pH, pI, kn, ko, kp, pJ, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz int32
	var kA, kB, kC, kD, pK, pL, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var gf, kE, pM, d1, d2, d3, aD, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, ee, gg, kF, kG, kH, bj, kI, pN, pO, ef, pP, pQ, kJ, kK, kL int32
	var pR, kM, kN, gh, kO, eg, pS, pT, kP, kQ, kR, pU, o, gi, eh, j int32
	var aE, ei, gj, gk, gl, gm, ej, ek, el, pV, pW, kS, kT, pX, pY, pZ int32
	var kU, gn, kV, p0, S, p1, gp, cJ, gq, kW, gr, gs, em, gt, p2, kX int32
	var gu, gv, kY, p3, kZ, k0, p4, p5, en, p6, p7, gw, p8, p9, k1, eo int32
	var qa, qb, qc, qd, bW, k2, k3, qe, qf, qg, qh, ep, k4, qi, k5, w int32
	var qj, bX, eq, k6, k7, k8, er, k9, la, bk int32
	var qk, lb, lc, ld, le, lf, ql, lg, lh, li, lj, lk, cK, cL, c, d int64
	var e, f, g, h, i, am, aF, an, es, ll, ao, aG, lm, ap, aH, T int64
	var aq, et, aI, eu, ln, ar, aJ, lo, as, aK, U, aL, at, aM, au, aN int64
	var V, aO, av, aP, aw, aQ, I, aR, qm, qn, lp, qo, qp, qq, qr, qs int64
	var qt, qu, qv, qw, qx, qy, qz, qA, qB, bY, gx, lq, qC, bl, lr, ls int64
	var gy, lt, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ int64
	var qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6 int64
	var q7, lu, gz, cM, bm, lv, q8, q9, ra, rb, rc, rd, re, rf, rg, rh int64
	var ri, rj, rk, rl, rm, rn, ro, rp, lw, rq, rr, rs, rt, ru, rv, rw int64
	var rx, ry, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM int64
	var rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2 int64
	var r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si int64
	var sj, sk, sl, sm, sn, so, lx, gA, ly, lz, lA, lB, sp, sq, sr, ss int64
	var st, su, sv, sw, sx, sy, sz, sA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = lD, lN, l6, l8, mu, my, mR, mS, oo, oE, oF, oL, oR
	y = 0
	lC = m.G0
	b = lC - 528
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(y)
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = Fn12723(m, 72)
	a = m.M
	if A == 0 {
		goto aQ
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ev {
		ew = ev
		goto aR
	}
	gB = ev + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = gB
	ew = gB
aR:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = n
	gC = -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gC
	qk = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = qk
	lD = 0
	lb = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = lb
	lc = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = lc
	ld = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = ld
	le = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = le
	lf = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(A)+48)) = lf
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lf
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = le
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ld
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lb
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	gD = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gD
	lE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if lE != gD {
		goto aS
	}
	if 1073741824 <= ew {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ew + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B != 0 {
		goto aU
	}
	gL = 4
aV:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gM
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gL
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 34359738368
	gN = *(*int32)(unsafe.Add(a, _consts[46]))
	if gN != 0 {
		ey = gN
		goto aW
	}
	lH = Fn8643(m)
	a = m.M
	ey = lH
aW:
	lI = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	gO = *(*int32)(unsafe.Add(a, _consts[47]))
	if gO != 0 {
		aT = gO
		goto aX
	}
	lJ = Fn8644(m)
	a = m.M
	aT = lJ
aX:
	lK = *(*int32)(unsafe.Add(a, uint32(lI)+12))
	lL = m.T0[lK].(func(*base.Module, int32) int32)(m, ez)
	a = m.M
	gP = 8
	cK = *(*int64)(unsafe.Add(a, uint32(aT+gP)))
	cL = cK ^ base.I64_extend_i32_u(lL)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	am = -6364136223846793006
	aF = (cL<<(uint(c)%64) | cL&d<<(uint(e)%64) | (cL&f<<(uint(g)%64) | cL&h<<(uint(i)%64)) | (int64(uint64(cK)>>(uint(i)%64))&h | int64(uint64(cK)>>(uint(g)%64))&f | (int64(uint64(cK)>>(uint(e)%64))&d | int64(uint64(cK)>>(uint(c)%64))))) * am
	an = 3278503208170049880
	es = aF<<(uint(c)%64) | aF&d<<(uint(e)%64) | (aF&f<<(uint(g)%64) | aF&h<<(uint(i)%64)) | (int64(uint64(aF)>>(uint(i)%64))&h | int64(uint64(aF)>>(uint(g)%64))&f | (int64(uint64(aF)>>(uint(e)%64))&d | int64(uint64(aF)>>(uint(c)%64)))) ^ cL*an
	ll = *(*int64)(unsafe.Add(a, uint32(aT)+56))
	ao = es ^ ll
	aG = (ao<<(uint(c)%64) | ao&d<<(uint(e)%64) | (ao&f<<(uint(g)%64) | ao&h<<(uint(i)%64)) | (int64(uint64(ao)>>(uint(i)%64))&h | int64(uint64(ao)>>(uint(g)%64))&f | (int64(uint64(ao)>>(uint(e)%64))&d | int64(uint64(ao)>>(uint(c)%64))))) * am
	lm = *(*int64)(unsafe.Add(a, uint32(aT)+32))
	ap = ao*an ^ (aG<<(uint(c)%64) | aG&d<<(uint(e)%64) | (aG&f<<(uint(g)%64) | aG&h<<(uint(i)%64)) | (int64(uint64(aG)>>(uint(i)%64))&h | int64(uint64(aG)>>(uint(g)%64))&f | (int64(uint64(aG)>>(uint(e)%64))&d | int64(uint64(aG)>>(uint(c)%64))))) ^ lm
	aH = (ap<<(uint(c)%64) | ap&d<<(uint(e)%64) | (ap&f<<(uint(g)%64) | ap&h<<(uint(i)%64)) | (int64(uint64(ap)>>(uint(i)%64))&h | int64(uint64(ap)>>(uint(g)%64))&f | (int64(uint64(ap)>>(uint(e)%64))&d | int64(uint64(ap)>>(uint(c)%64))))) * am
	T = aH<<(uint(c)%64) | aH&d<<(uint(e)%64) | (aH&f<<(uint(g)%64) | aH&h<<(uint(i)%64)) | (int64(uint64(aH)>>(uint(i)%64))&h | int64(uint64(aH)>>(uint(g)%64))&f | (int64(uint64(aH)>>(uint(e)%64))&d | int64(uint64(aH)>>(uint(c)%64)))) ^ ap*an
	aq = *(*int64)(unsafe.Add(a, uint32(aT)))
	et = aq ^ -1
	aI = (T<<(uint(c)%64) | T&d<<(uint(e)%64) | (T&f<<(uint(g)%64) | T&h<<(uint(i)%64)) | (int64(uint64(T)>>(uint(i)%64))&h | int64(uint64(T)>>(uint(g)%64))&f | (int64(uint64(T)>>(uint(e)%64))&d | int64(uint64(T)>>(uint(c)%64))))) * et
	eu = aq<<(uint(c)%64) | aq&d<<(uint(e)%64) | (aq&f<<(uint(g)%64) | aq&h<<(uint(i)%64)) | (int64(uint64(aq)>>(uint(i)%64))&h | int64(uint64(aq)>>(uint(g)%64))&f | (int64(uint64(aq)>>(uint(e)%64))&d | int64(uint64(aq)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = base.I64_rotl(aI<<(uint(c)%64)|aI&d<<(uint(e)%64)|(aI&f<<(uint(g)%64)|aI&h<<(uint(i)%64))|(int64(uint64(aI)>>(uint(i)%64))&h|int64(uint64(aI)>>(uint(g)%64))&f|(int64(uint64(aI)>>(uint(e)%64))&d|int64(uint64(aI)>>(uint(c)%64))))^T*eu, T)
	ln = *(*int64)(unsafe.Add(a, uint32(aT)+48))
	ar = es ^ ln
	aJ = (ar<<(uint(c)%64) | ar&d<<(uint(e)%64) | (ar&f<<(uint(g)%64) | ar&h<<(uint(i)%64)) | (int64(uint64(ar)>>(uint(i)%64))&h | int64(uint64(ar)>>(uint(g)%64))&f | (int64(uint64(ar)>>(uint(e)%64))&d | int64(uint64(ar)>>(uint(c)%64))))) * am
	lo = *(*int64)(unsafe.Add(a, uint32(aT)+40))
	as = ar*an ^ (aJ<<(uint(c)%64) | aJ&d<<(uint(e)%64) | (aJ&f<<(uint(g)%64) | aJ&h<<(uint(i)%64)) | (int64(uint64(aJ)>>(uint(i)%64))&h | int64(uint64(aJ)>>(uint(g)%64))&f | (int64(uint64(aJ)>>(uint(e)%64))&d | int64(uint64(aJ)>>(uint(c)%64))))) ^ lo
	aK = (as<<(uint(c)%64) | as&d<<(uint(e)%64) | (as&f<<(uint(g)%64) | as&h<<(uint(i)%64)) | (int64(uint64(as)>>(uint(i)%64))&h | int64(uint64(as)>>(uint(g)%64))&f | (int64(uint64(as)>>(uint(e)%64))&d | int64(uint64(as)>>(uint(c)%64))))) * am
	U = aK<<(uint(c)%64) | aK&d<<(uint(e)%64) | (aK&f<<(uint(g)%64) | aK&h<<(uint(i)%64)) | (int64(uint64(aK)>>(uint(i)%64))&h | int64(uint64(aK)>>(uint(g)%64))&f | (int64(uint64(aK)>>(uint(e)%64))&d | int64(uint64(aK)>>(uint(c)%64)))) ^ as*an
	aL = (U<<(uint(c)%64) | U&d<<(uint(e)%64) | (U&f<<(uint(g)%64) | U&h<<(uint(i)%64)) | (int64(uint64(U)>>(uint(i)%64))&h | int64(uint64(U)>>(uint(g)%64))&f | (int64(uint64(U)>>(uint(e)%64))&d | int64(uint64(U)>>(uint(c)%64))))) * et
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = base.I64_rotl(aL<<(uint(c)%64)|aL&d<<(uint(e)%64)|(aL&f<<(uint(g)%64)|aL&h<<(uint(i)%64))|(int64(uint64(aL)>>(uint(i)%64))&h|int64(uint64(aL)>>(uint(g)%64))&f|(int64(uint64(aL)>>(uint(e)%64))&d|int64(uint64(aL)>>(uint(c)%64))))^U*eu, U)
	at = es ^ lo
	aM = (at<<(uint(c)%64) | at&d<<(uint(e)%64) | (at&f<<(uint(g)%64) | at&h<<(uint(i)%64)) | (int64(uint64(at)>>(uint(i)%64))&h | int64(uint64(at)>>(uint(g)%64))&f | (int64(uint64(at)>>(uint(e)%64))&d | int64(uint64(at)>>(uint(c)%64))))) * am
	au = ll ^ (at*an ^ (aM<<(uint(c)%64) | aM&d<<(uint(e)%64) | (aM&f<<(uint(g)%64) | aM&h<<(uint(i)%64)) | (int64(uint64(aM)>>(uint(i)%64))&h | int64(uint64(aM)>>(uint(g)%64))&f | (int64(uint64(aM)>>(uint(e)%64))&d | int64(uint64(aM)>>(uint(c)%64))))))
	aN = (au<<(uint(c)%64) | au&d<<(uint(e)%64) | (au&f<<(uint(g)%64) | au&h<<(uint(i)%64)) | (int64(uint64(au)>>(uint(i)%64))&h | int64(uint64(au)>>(uint(g)%64))&f | (int64(uint64(au)>>(uint(e)%64))&d | int64(uint64(au)>>(uint(c)%64))))) * am
	V = aN<<(uint(c)%64) | aN&d<<(uint(e)%64) | (aN&f<<(uint(g)%64) | aN&h<<(uint(i)%64)) | (int64(uint64(aN)>>(uint(i)%64))&h | int64(uint64(aN)>>(uint(g)%64))&f | (int64(uint64(aN)>>(uint(e)%64))&d | int64(uint64(aN)>>(uint(c)%64)))) ^ au*an
	aO = (V<<(uint(c)%64) | V&d<<(uint(e)%64) | (V&f<<(uint(g)%64) | V&h<<(uint(i)%64)) | (int64(uint64(V)>>(uint(i)%64))&h | int64(uint64(V)>>(uint(g)%64))&f | (int64(uint64(V)>>(uint(e)%64))&d | int64(uint64(V)>>(uint(c)%64))))) * et
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = base.I64_rotl(aO<<(uint(c)%64)|aO&d<<(uint(e)%64)|(aO&f<<(uint(g)%64)|aO&h<<(uint(i)%64))|(int64(uint64(aO)>>(uint(i)%64))&h|int64(uint64(aO)>>(uint(g)%64))&f|(int64(uint64(aO)>>(uint(e)%64))&d|int64(uint64(aO)>>(uint(c)%64))))^V*eu, V)
	av = es ^ lm
	aP = (av<<(uint(c)%64) | av&d<<(uint(e)%64) | (av&f<<(uint(g)%64) | av&h<<(uint(i)%64)) | (int64(uint64(av)>>(uint(i)%64))&h | int64(uint64(av)>>(uint(g)%64))&f | (int64(uint64(av)>>(uint(e)%64))&d | int64(uint64(av)>>(uint(c)%64))))) * am
	aw = ln ^ (av*an ^ (aP<<(uint(c)%64) | aP&d<<(uint(e)%64) | (aP&f<<(uint(g)%64) | aP&h<<(uint(i)%64)) | (int64(uint64(aP)>>(uint(i)%64))&h | int64(uint64(aP)>>(uint(g)%64))&f | (int64(uint64(aP)>>(uint(e)%64))&d | int64(uint64(aP)>>(uint(c)%64))))))
	aQ = (aw<<(uint(c)%64) | aw&d<<(uint(e)%64) | (aw&f<<(uint(g)%64) | aw&h<<(uint(i)%64)) | (int64(uint64(aw)>>(uint(i)%64))&h | int64(uint64(aw)>>(uint(g)%64))&f | (int64(uint64(aw)>>(uint(e)%64))&d | int64(uint64(aw)>>(uint(c)%64))))) * am
	I = aQ<<(uint(c)%64) | aQ&d<<(uint(e)%64) | (aQ&f<<(uint(g)%64) | aQ&h<<(uint(i)%64)) | (int64(uint64(aQ)>>(uint(i)%64))&h | int64(uint64(aQ)>>(uint(g)%64))&f | (int64(uint64(aQ)>>(uint(e)%64))&d | int64(uint64(aQ)>>(uint(c)%64)))) ^ aw*an
	aR = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * et
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = base.I64_rotl(aR<<(uint(c)%64)|aR&d<<(uint(e)%64)|(aR&f<<(uint(g)%64)|aR&h<<(uint(i)%64))|(int64(uint64(aR)>>(uint(i)%64))&h|int64(uint64(aR)>>(uint(g)%64))&f|(int64(uint64(aR)>>(uint(e)%64))&d|int64(uint64(aR)>>(uint(c)%64))))^I*eu, I)
	bn = b + 392
	lM = m.G0
	bZ = lM - 16
	m.G0 = bZ
	if B != 0 {
		goto aY
	}
	lN = 0
	qm = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = qm
	qn = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(bn))) = qn
aZ:
	m.G0 = bZ + 16
	qo = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = qt
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if gZ == 2 {
		goto a0
	}
	eB = gZ
a1:
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if g0 == 2 {
		goto a2
	}
	eC = g0
a3:
	if eC&3 == 2 {
		goto N
	}
	g1 = 1
	if eC&g1 != 0 {
		goto N
	}
	if eB&1 != 0 {
		W = g1
		goto O
	}
	cP = Fn12723(m, 8)
	a = m.M
	if cP == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = 73
	*(*int32)(unsafe.Add(a, uint32(cP))) = 19593827
	cQ = 0
	g2 = 1
	cz = cQ
	cA = g2
	cB = cP
	cC = cQ
	cD = 19578088
	cE = cQ
	cF = cQ
	cG = g2
	cH = y
	cI = y
P:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if gf == 0 {
		d1 = l0
		d2 = l1
		d3 = l3
		aD = b
		d4 = n
		d5 = cz
		d6 = cA
		d7 = cB
		d8 = cC
		d9 = cD
		ea = cE
		eb = cF
		ec = cG
		ed = cH
		ee = cI
		goto s
	}
	kE = gf << 3
	if kE+gf == -17 {
		d1 = l0
		d2 = l1
		d3 = l3
		aD = b
		d4 = n
		d5 = cz
		d6 = cA
		d7 = cB
		d8 = cC
		d9 = cD
		ea = cE
		eb = cF
		ec = cG
		ed = cH
		ee = cI
		goto s
	}
	pM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn12726(m, pM-kE+-8)
	a = m.M
	d1 = l0
	d2 = l1
	d3 = l3
	aD = b
	d4 = n
	d5 = cz
	d6 = cA
	d7 = cB
	d8 = cC
	d9 = cD
	ea = cE
	eb = cF
	ec = cG
	ed = cH
	ee = cI
s:
	gg = aD + 116
	kF = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	if kG == 0 {
		goto a5
	}
	kH = kG
	bj = kF
a6:
	Fn9357(m, bj+16)
	a = m.M
	kI = bj + 56
	pN = *(*int32)(unsafe.Add(a, uint32(kI)))
	if pN == -1 {
		goto a7
	}
	Fn9358(m, kI)
	a = m.M
a7:
	pO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if pO != -1 {
		goto a8
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	pP = 0
	pQ = *(*int32)(unsafe.Add(a, _consts[10]))
	if pP < pQ {
		goto a9
	}
	Fn8601(m, ef)
	a = m.M
g:
	kL = kH + -1
	if kL != 0 {
		kH = kL
		bj = bj + 72
		goto a6
	}
a5:
	pR = *(*int32)(unsafe.Add(a, uint32(gg)))
	if pR == 0 {
		goto ba
	}
	Fn12725(m, kF)
	a = m.M
ba:
	kM = *(*int32)(unsafe.Add(a, uint32(aD)+108))
	kN = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	if kN == 0 {
		goto bb
	}
	gh = kM
	kO = kN
bc:
	eg = *(*int32)(unsafe.Add(a, uint32(gh)))
	pS = 0
	pT = *(*int32)(unsafe.Add(a, _consts[10]))
	if pS < pT {
		goto bd
	}
	Fn8601(m, eg)
	a = m.M
t:
	kR = kO + -1
	if kR != 0 {
		gh = gh + 4
		kO = kR
		goto bc
	}
bb:
	pU = *(*int32)(unsafe.Add(a, uint32(aD)+104))
	if pU != 0 {
		Fn12726(m, kM)
		a = m.M
	}
	o = d1
	gi = d2
	eh = d3
	j = aD
	aE = d4
	gA = base.I64_extend_i32_u(eb)<<32 | base.I64_extend_i32_u(ea)
	ei = d5
	gj = d6
	gk = d7
	gl = d8
	gm = d9
	ej = ec
	ek = ed
	el = ee
Q:
	if ej == -1 {
		goto be
	}
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+90)))
	*(*uint8)(unsafe.Add(a, uint32(o)+39)) = uint8(pV)
	pW = int32(*(*uint16)(unsafe.Add(a, uint32(j)+88)))
	*(*uint16)(unsafe.Add(a, uint32(o)+37)) = uint16(pW)
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(gl)
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = gm
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = gk
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = gj
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = gA
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ei
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(o))) = ej
	kS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kS {
		bk = j
		goto e
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kT
	if kT == 0 {
		goto R
	}
	bk = j
e:
	Fn9637(m, bk+8)
	a = m.M
	m.G0 = bk + 528
	return
bf:
	Fn8570(m, eo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	rk = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = rp
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 116
	i8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i8 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = i8 + 1
bg:
	i9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = i9
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = i9
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = n
	lw = 32
	Q = b + 400
	bS = b + 408
	ja = b + 292
	jb = n
	jc = i4
	jd = i6
bh:
	oy = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if oy == -1 {
		goto bi
	}
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fF
	oz = Fn1785(m, jb, ja, b+320, b+392, fF)
	a = m.M
	if oz == 0 {
		goto bj
	}
	oA = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = oA + -1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+320))
	je = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < je {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = je + 1
bk:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+392))
	jf = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jf {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = jf + 1
bl:
	ck = b + 392
	oB = m.G0
	s = oB - 48
	m.G0 = s
	oC = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(oC)+87)))
	if oD&16 != 0 {
		goto bm
	}
	cl = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741824 <= cl {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = cl + 1
	if cl == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = cl
	if cl != 0 {
		goto u
	}
	Fn2144(m, 20225472)
	a = m.M
u:
	G = Fn12722(m, 72)
	a = m.M
	if G == 0 {
		goto bn
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cm < 1073741824 {
		goto bo
	}
	oE = 0
	rq = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = rq
	rr = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = rr
	rs = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = rs
	rt = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = rt
	ru = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ru
v:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ab
	jg = -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jg
	rA = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(G)+48)) = rF
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = jg
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(ck))) = 4294967296
bp:
	m.G0 = s + 48
	k = *(*int32)(unsafe.Add(a, uint32(b)+400))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+396))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if dx == -1 {
		goto bq
	}
	oG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+429)))
	*(*uint16)(unsafe.Add(a, uint32(b)+468)) = uint16(oG)
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+431)))
	*(*uint8)(unsafe.Add(a, uint32(b)+470)) = uint8(oH)
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+428)))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+424))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+420))
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+416))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+412))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+408))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+404))
	jh = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jh {
		ac = k
		ad = fJ
		ae = fI
		af = fG
		ag = fH
		ah = fL
		ai = fK
		aj = dx
		ak = bU
		al = fM
		goto b
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ji
	if ji == 0 {
		dH = bT
		dI = k
		dJ = fJ
		dK = fI
		dL = fG
		dM = fH
		dN = fL
		dO = fK
		dP = dx
		dQ = bU
		dR = fM
		goto h
	}
	ac = k
	ad = fJ
	ae = fI
	af = fG
	ag = fH
	ah = fL
	ai = fK
	aj = dx
	ak = bU
	al = fM
b:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	jQ = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < jQ {
		goto T
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = jR
	if jR != 0 {
		goto T
	}
	Fn2144(m, f2)
	a = m.M
T:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if f3 == 0 {
		goto br
	}
	jS = f3 << 3
	if jS+f3 != -17 {
		j5 = jS
		j6 = ac
		f6 = ad
		f7 = ae
		f8 = af
		f9 = ag
		j7 = ah
		j8 = ai
		ga = aj
		j9 = ak
		ka = al
		goto U
	}
br:
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+470)))
	*(*uint8)(unsafe.Add(a, uint32(b)+394)) = uint8(pf)
	pg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+468)))
	*(*uint16)(unsafe.Add(a, uint32(b)+392)) = uint16(pg)
	ku = ac
	kv = ad
	kw = ae
	kx = af
	ky = ag
	kz = ah
	kA = ai
	kB = aj
	kC = ak
	kD = al
bs:
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+394)))
	*(*uint8)(unsafe.Add(a, uint32(b)+90)) = uint8(pK)
	pL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+392)))
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(pL)
	d1 = l0
	d2 = l1
	d3 = l3
	aD = b
	d4 = n
	d5 = ku
	d6 = kv
	d7 = kw
	d8 = kx
	d9 = ky
	ea = kz
	eb = kA
	ec = kB
	ed = kC
	ee = kD
	goto s
aQ:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	Fn8571(m, 4, gJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	Fn8571(m, 1, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	gJ = B << 2
	gK = Fn12723(m, gJ)
	a = m.M
	if gK == 0 {
		goto bu
	}
	gL = gK
	goto aV
aS:
	C = Fn12723(m, 72)
	a = m.M
	if C == 0 {
		goto bt
	}
	gE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gE {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gE + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = n
	gF = -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gF
	ql = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ql
	lF = 0
	lg = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = lg
	lh = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = lh
	li = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = li
	lj = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = lj
	lk = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(C)+48)) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = li
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lh
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lg
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	gG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aS == lF {
		ex = gG
		goto V
	}
	lG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cN = Fn12723(m, aS)
	a = m.M
	if cN == 0 {
		goto bv
	}
	if aS == 0 {
		ex = cN
		goto V
	}
	base.MemoryCopy(m, cN, lG, aS)
	ex = cN
V:
	J = Fn12723(m, 72)
	a = m.M
	if J == 0 {
		goto bw
	}
	gH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gH {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gH + 1
by:
	gI = -1
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = gI
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = aS
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = ex
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = -2147483632
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(J))) = gI
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	Fn9637(m, b+48)
	a = m.M
	bk = b
	goto e
aY:
	if uint32(B) < 15 {
		goto bz
	}
	if 536870911 < uint32(B) {
		goto bA
	}
	lO = base.I32_div_u_s(B<<3, int32(7))
	bo = int32(1) << (uint(32-base.I32_clz(lO+-1)) % 32)
bB:
	lp = base.I64_extend_i32_u(gP) * base.I64_extend_i32_u(bo)
	if base.I32_wrap_i64(int64(uint64(lp)>>32)) != 0 {
		goto i
	}
	gT = base.I32_wrap_i64(lp)
	if 4294967288 < uint32(gT) {
		goto i
	}
	cO = bo + 8
	gU = (gT + 7) & -8
	aU = cO + gU
	if uint32(aU) < uint32(cO) {
		goto i
	}
	if 2147483640 < uint32(aU) {
		goto i
	}
	if aU != 0 {
		goto bC
	}
	gV = 8
bD:
	gW = gV + gU
	if cO == 0 {
		goto bE
	}
	base.MemoryFill(m, gW, int32(255), cO)
bE:
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = 0
	gX = bo + -1
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = gX
	*(*int32)(unsafe.Add(a, uint32(bn))) = gW
	if uint32(bo) < 9 {
		goto bF
	}
	gY = int32(uint32(bo)>>3) * 7
bG:
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = gY
	goto aZ
i:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	gQ = 4
	gR = 8
	if uint32(B) < uint32(gQ) {
		goto bH
	}
	gS = B&gR + gR
bI:
	bo = gS
	goto bB
bH:
	gS = gQ
	goto bI
bC:
	if 7 < uint32(aU) {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = 0
	lP = Fn12730(m, bZ+12, 8, aU)
	a = m.M
	if lP != 0 {
		goto bK
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	eA = lQ
bL:
	if eA != 0 {
		gV = eA
		goto bD
	}
bK:
	Fn8571(m, 8, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	lR = Fn12722(m, aU)
	a = m.M
	eA = lR
	goto bL
bF:
	gY = gX
	goto bG
a0:
	eB = lS
	goto a1
O:
	if B == 0 {
		i4 = ez
		du = y
		dv = y
		dw = y
		i5 = y
		i6 = y
		i7 = y
		goto S
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g5 = 1
	g6 = W & g5
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	cR = b + 429
	g7 = b + 221
	l = b + 400
	cS = ez
	b0 = y
	b1 = y
	p = g4
	b2 = y
bM:
	eE = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if uint32(eE) < 2 {
		goto bN
	}
	g8 = p + 32
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hb = base.B2i32(g6 == g9) & base.B2i32(ha != g9)
	if uint32(W) < 2 {
		bC = cS
		ay = b0
		x = g8
		X = hb
		az = b1
		a4 = b2
		goto j
	}
	lU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	eF = ha
	bp = g8
	bq = hb
	eG = lU
bO:
	if eF == 0 {
		bC = cS
		ay = b0
		x = bp
		X = bq
		az = b1
		a4 = b2
		goto j
	}
	eH = b0
	eI = b1
	aV = eG
	eJ = b2
bP:
	K = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hf {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = hf + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	eK = b + 320
	lV = m.G0
	aW = lV - 16
	m.G0 = aW
	eL = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if eL == 20193232 {
		goto w
	}
	lW = *(*int32)(unsafe.Add(a, uint32(eL+84)))
	if lW&536870912 != 0 {
		goto w
	}
	lX = Fn2627(m, eL, 20193232)
	a = m.M
	if lX != 0 {
		goto w
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK))) = 0
	bs = -1
W:
	m.G0 = aW + 16
	l8 = base.B2i32(bs < 0)
	if bs < 0 {
		goto bR
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if bs != 0 {
		goto bS
	}
	ht = 0
bT:
	cW = ht
X:
	eM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eM {
		eN = eM
		goto Y
	}
	cX = eM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cX
	if cX != 0 {
		eN = cX
		goto Y
	}
	Fn2144(m, K)
	a = m.M
	eN = cX
Y:
	if bs < 0 {
		goto bU
	}
	if cW == 0 {
		hY = eN
		eX = eH
		eY = eI
		eZ = eJ
		goto Z
	}
	mm = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	mn = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	t = cW
	eO = mm << 4
	aX = mn
	bw = eH
	b4 = eI
	eP = eJ
bV:
	if eO == 0 {
		goto bW
	}
	eQ = 0
	mo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(mo)+87)))
	if mp&16 != 0 {
		a0 = eQ
		a1 = bw
		a2 = b4
		a3 = eP
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < b5 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = b5 + 1
	if b5 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = b5
	if b5 != 0 {
		goto x
	}
	Fn2144(m, 20225472)
	a = m.M
x:
	mq = *(*int32)(unsafe.Add(a, uint32(aX)))
	switch mq {
	default:
	case 1:
		goto bX
	case 2:
		goto bY
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	hA = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hA {
		aY = cY
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = hA + 1
	aY = cY
y:
	c6 = Fn504(m, t, aY)
	a = m.M
	if c6 != 0 {
		z = bw
		aZ = b4
		ax = eP
		goto aa
	}
	mz = 0
	mA = *(*int32)(unsafe.Add(a, _consts[20]))
	hH = mA + 88
	c7 = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = mz
	if c7 == 0 {
		goto bZ
	}
	mB = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	mC = *(*int32)(unsafe.Add(a, _consts[2]))
	if mC == 2 {
		goto b0
	}
	mD = 0
	mE = m.G0
	bz = mE - 16
	m.G0 = bz
	hI = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = mD
	hJ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = hJ
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = hI
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = b + 527
	mF = *(*int32)(unsafe.Add(a, _consts[2]))
	if mF != 2 {
		goto b1
	}
	Fn4273(m, hJ)
	a = m.M
	mG = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = hI
	mH = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if mH == mG {
		goto ab
	}
	Fn8563(m)
	a = m.M
ab:
	m.G0 = bz + 16
b0:
	mI = *(*int32)(unsafe.Add(a, _consts[3]))
	if mB != mI {
		goto b2
	}
	Fn8570(m, c7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if eB&1 != 0 {
		goto b3
	}
	g3 = 2
b4:
	W = g3
	goto O
a2:
	eC = lT
	goto a3
b3:
	g3 = 3
	goto b4
a:
	fE = p + 72
	if fE != g4+B*72 {
		cS = N
		b0 = O
		b1 = P
		p = fE
		b2 = aa
		goto bM
	}
	i4 = N
	du = O
	dv = Y
	dw = Z
	i5 = P
	i6 = fE
	i7 = eD
	goto S
z:
	nS = *(*int32)(unsafe.Add(a, uint32(p)+68))
	nT = *(*int32)(unsafe.Add(a, uint32(p)+60))
	nU = *(*int32)(unsafe.Add(a, uint32(p)+64))
	Fn10341(m, b+320, nS+8, nT, nU, l3)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(b)+320))
	switch iO + 1 {
	case 0:
		goto b5
	case 1:
		goto b6
	default:
	}
	of = int32(*(*uint16)(unsafe.Add(a, uint32(b)+357)))
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(of)
	og = int32(*(*uint8)(unsafe.Add(a, uint32(b)+359)))
	*(*uint8)(unsafe.Add(a, uint32(b)+90)) = uint8(og)
	lv = *(*int64)(unsafe.Add(a, uint32(b)+336))
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+356)))
	oi = *(*int32)(unsafe.Add(a, uint32(b)+352))
	oj = *(*int32)(unsafe.Add(a, uint32(b)+348))
	ok = *(*int32)(unsafe.Add(a, uint32(b)+344))
	ol = *(*int32)(unsafe.Add(a, uint32(b)+332))
	om = *(*int32)(unsafe.Add(a, uint32(b)+328))
	on = *(*int32)(unsafe.Add(a, uint32(b)+324))
	cz = om
	cA = ok
	cB = oj
	cC = oh
	cD = oi
	cE = base.I32_wrap_i64(lv)
	cF = base.I32_wrap_i64(int64(uint64(lv) >> 32))
	cG = iO
	cH = on
	cI = ol
	goto P
ac:
	Fn2144(m, F)
	a = m.M
	N = bH
	O = bI
	Y = a6
	Z = a7
	P = a8
	aa = a9
	goto a
b7:
	if 1073741823 < dl {
		N = bH
		O = bI
		Y = a6
		Z = a7
		P = a8
		aa = a9
		goto a
	}
	iN = dl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iN
	if iN != 0 {
		N = bH
		O = bI
		Y = a6
		Z = a7
		P = a8
		aa = a9
		goto a
	}
	goto ac
d:
	cz = bJ
	cA = bK
	cB = bL
	cC = bM
	cD = bN
	cE = base.I32_wrap_i64(bm)
	cF = base.I32_wrap_i64(int64(uint64(bm) >> 32))
	cG = bO
	cH = bP
	cI = bQ
	goto P
A:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(df)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+498)) = uint8(il)
	im = int32(*(*uint16)(unsafe.Add(a, uint32(df))))
	*(*uint16)(unsafe.Add(a, uint32(b)+496)) = uint16(im)
	*(*uint8)(unsafe.Add(a, uint32(b)+290)) = uint8(il)
	*(*uint16)(unsafe.Add(a, uint32(b)+288)) = uint16(im)
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ca
	nr = *(*int32)(unsafe.Add(a, uint32(cb+16)))
	ns = *(*int32)(unsafe.Add(a, uint32(cb+20)))
	Fn10336(m, b+128, nr, ns)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(p)+56))
	in = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < in {
		io = fh
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = in + 1
	nt = *(*int32)(unsafe.Add(a, uint32(p)+56))
	io = nt
b8:
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = io
	nu = *(*int32)(unsafe.Add(a, uint32(p)+68))
	Fn10252(m, b+192, nu+8, b+304, l3)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+192))
	switch bG + 1 {
	case 0:
		goto b9
	case 1:
		goto ca
	default:
	}
	nQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+229)))
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(nQ)
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+231)))
	*(*uint8)(unsafe.Add(a, uint32(b)+90)) = uint8(nR)
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+228)))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+224))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+220))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+216))
	cM = *(*int64)(unsafe.Add(a, uint32(b)+208))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+196))
	dm = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = a9
	if dm == 0 {
		goto B
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < iJ {
		goto B
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = iK
	if iK != 0 {
		goto B
	}
	Fn2144(m, dm)
	a = m.M
B:
	dn = *(*int32)(unsafe.Add(a, uint32(F)))
	if ca != 0 {
		goto cb
	}
	if 1073741823 < dn {
		bm = cM
		bJ = ci
		bK = cg
		bL = cf
		bM = cd
		bN = ce
		bO = bG
		bP = cj
		bQ = ch
		goto d
	}
	iL = dn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iL
	if iL == 0 {
		goto ad
	}
	bm = cM
	bJ = ci
	bK = cg
	bL = cf
	bM = cd
	bN = ce
	bO = bG
	bP = cj
	bQ = ch
	goto d
C:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(de)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+498)) = uint8(fd)
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(de))))
	*(*uint16)(unsafe.Add(a, uint32(b)+496)) = uint16(fe)
	*(*uint8)(unsafe.Add(a, uint32(b)+290)) = uint8(fd)
	*(*uint16)(unsafe.Add(a, uint32(b)+288)) = uint16(fe)
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(fe)
	*(*uint8)(unsafe.Add(a, uint32(b)+90)) = uint8(fd)
	bm = gz
	bJ = e5
	bK = e6
	bL = e7
	bM = e8
	bN = e9
	bO = fa
	bP = fb
	bQ = fc
	goto d
ae:
	de = ic
	gz = lu
	e5 = id
	e6 = ie
	e7 = ig
	e8 = ih
	e9 = ii
	fa = ij
	fb = p
	fc = ik
	goto C
bU:
	nj = int32(*(*uint16)(unsafe.Add(a, uint32(g7))))
	*(*uint16)(unsafe.Add(a, uint32(b)+288)) = uint16(nj)
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+290)) = uint8(nk)
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+220)))
	nm = *(*int32)(unsafe.Add(a, uint32(b)+216))
	nn = *(*int32)(unsafe.Add(a, uint32(b)+212))
	no = *(*int32)(unsafe.Add(a, uint32(b)+208))
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	np = *(*int32)(unsafe.Add(a, uint32(b)+196))
	nq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ic = b + 288
	lu = q7
	id = nq
	ie = no
	ig = nn
	ih = nl
	ii = nm
	ij = 1
	ik = np
	goto ae
j:
	if X != 0 {
		goto z
	}
	a5 = b + 392
	mW = m.G0
	E = mW - 64
	m.G0 = E
	bD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < h0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = h0 + 1
cc:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = h1
	e0 = Fn1799(m, n, bD, E+12)
	a = m.M
	if e0 < h1 {
		goto cd
	}
	mX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if e0 != 0 {
		goto ce
	}
	h2 = 0
cf:
	dc = h2
af:
	h3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < h3 {
		goto ag
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = h4
	if h4 != 0 {
		goto ag
	}
	Fn2144(m, bD)
	a = m.M
ag:
	if -1 < e0 {
		goto cg
	}
	dd = E + 24
	q1 = *(*int64)(unsafe.Add(a, uint32(dd)+24))
	*(*int64)(unsafe.Add(a, uint32(a5)+32)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(dd)+16))
	*(*int64)(unsafe.Add(a, uint32(a5)+24)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(dd)+8))
	*(*int64)(unsafe.Add(a, uint32(a5)+16)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(dd)))
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = q4
	e3 = 1
ah:
	*(*int32)(unsafe.Add(a, uint32(a5))) = e3
	m.G0 = E + 64
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if m3 != 0 {
		goto ch
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if h9 == 0 {
		goto z
	}
	Fn10251(m, b+392, h9)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(b)+400))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if ib != -1 {
		goto ci
	}
	if e4 == 2 {
		goto z
	}
	df = b + 304
	F = ia
	ff = bC
	fg = ay
	a6 = x
	a7 = X
	ca = e4
	a8 = az
	cb = x
	goto A
bN:
	hc = p + 32
	hd = 0
	he = base.B2i32(g6 == hd) & base.B2i32(eE != hd)
	if uint32(W) < 2 {
		bC = cS
		ay = b0
		x = hc
		X = he
		az = b1
		a4 = b2
		goto j
	}
	eF = eE
	bp = hc
	bq = he
	eG = p + 4
	goto bO
cj:
	bC = hY
	ay = eX
	x = bp
	X = bq
	az = eY
	a4 = eZ
	goto j
bR:
	ma = 0
	mb = *(*int32)(unsafe.Add(a, _consts[20]))
	hu = mb + 88
	bt = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = ma
	if bt == 0 {
		goto ck
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	md = *(*int32)(unsafe.Add(a, _consts[2]))
	if md == 2 {
		goto cl
	}
	me = 0
	mf = m.G0
	bu = mf - 16
	m.G0 = bu
	hv = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = me
	hw = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = hw
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = hv
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = b + 527
	mg = *(*int32)(unsafe.Add(a, _consts[2]))
	if mg != 2 {
		goto cm
	}
	Fn4273(m, hw)
	a = m.M
	mh = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = hv
	mi = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if mi == mh {
		goto ai
	}
	Fn8563(m)
	a = m.M
ai:
	m.G0 = bu + 16
cl:
	mj = *(*int32)(unsafe.Add(a, _consts[3]))
	if mc == mj {
		goto cn
	}
	hx = 0
	mk = m.G0
	hy = 48
	u = mk - hy
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = bt
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(hx)
	*(*uint8)(unsafe.Add(a, uint32(u)+36)) = uint8(hx)
	ml = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+47)) = uint8(ml)
	Fn11411(m, u+36, u+47)
	a = m.M
	qu = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = qx
	m.G0 = u + hy
	qy = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = qB
	cW = bt
	goto X
w:
	lY = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if lY != 20225472 {
		goto co
	}
	hg = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if hg != -1 {
		hp = hg
		goto aj
	}
co:
	hh = Fn2165(m, K)
	a = m.M
	if hh != -1 {
		hp = hh
		goto aj
	}
	br = Fn4125(m)
	a = m.M
	lZ = *(*int32)(unsafe.Add(a, uint32(br+4)))
	hi = *(*int32)(unsafe.Add(a, _consts[75]))
	if lZ == hi {
		goto cp
	}
	Fn4105(m, br)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(eK))) = 0
	bs = -1
	goto W
aj:
	l7 = Fn1781(m, n, K, hp, aW+12)
	a = m.M
	if l7 != -3 {
		goto cq
	}
	cT = 0
	cU = -1
E:
	*(*int32)(unsafe.Add(a, uint32(eK))) = cT
	bs = cU
	goto W
cp:
	hj = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if hj != 20193232 {
		goto cr
	}
	hl = 17036955
	hm = hi
cs:
	*(*int32)(unsafe.Add(a, uint32(aW))) = K
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = br
	l6 = Fn4103(m, hm, hl, aW)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hn {
		goto D
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ho
	if ho != 0 {
		goto D
	}
	Fn2144(m, br)
	a = m.M
	goto D
cr:
	l4 = Fn2627(m, hj, 20193232)
	a = m.M
	if l4 != 0 {
		goto ct
	}
	hk = 17036996
cu:
	l5 = *(*int32)(unsafe.Add(a, _consts[75]))
	hl = hk
	hm = l5
	goto cs
ct:
	hk = 17036955
	goto cu
cq:
	b3 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if b3 == 0 {
		hq = 0
		cT = hq
		cU = hq
		goto E
	}
	hr = 1
	hs = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hs {
		cT = b3
		cU = hr
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = hs + 1
	cT = b3
	cU = hr
	goto E
bS:
	ht = l9
	goto bT
cn:
	Fn8570(m, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	bv = b + 192
	cV = Fn12722(m, 8)
	a = m.M
	if cV != 0 {
		goto cv
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	Fn11406(m, bu+4)
	a = m.M
	goto ai
cw:
	cW = bt
	goto X
cv:
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(cV))) = 19765396
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(bv)+28)) = uint8(hz)
	*(*int32)(unsafe.Add(a, uint32(bv)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bv)+20)) = cV
	*(*int32)(unsafe.Add(a, uint32(bv)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(hz)
	goto cw
Z:
	hZ = aV + 24
	if hZ != eG+eF*24 {
		eH = eX
		eI = eY
		aV = hZ
		eJ = eZ
		goto bP
	}
	goto cj
cx:
	hY = hX
	eX = a1
	eY = a2
	eZ = a3
	goto Z
c:
	hV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hV {
		goto ak
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hW
	if hW != 0 {
		goto ak
	}
	Fn2144(m, t)
	a = m.M
ak:
	hX = aX + 16
	if a0 != 0 {
		t = a0
		eO = eO + -16
		aX = hX
		bw = a1
		b4 = a2
		eP = a3
		goto bV
	}
	goto cx
aa:
	hQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hQ {
		goto al
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hR
	if hR != 0 {
		goto al
	}
	Fn2144(m, aY)
	a = m.M
al:
	if c6 == 0 {
		goto cy
	}
	a0 = c6
	a1 = z
	a2 = aZ
	a3 = ax
	goto c
cz:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	hN = b + 288
	mO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(mO)+84))
	if c9&268435456 == 0 {
		goto cB
	}
	df = hN
	F = t
	ff = aX
	fg = bw
	a6 = bp
	a7 = bq
	ca = 0
	a8 = b4
	cb = aV
	goto A
bY:
	qC = int64(*(*uint32)(unsafe.Add(a, uint32(aX+4))))
	bl = 0 - qC
	if 1029 < uint64(bl+5) {
		goto cC
	}
	by = base.I32_wrap_i64(bl)<<4 + 20252432
k:
	if by == 0 {
		goto cA
	}
	aY = by
	goto y
bX:
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(aX+4))))
	if 1024 < uint64(bY) {
		goto cD
	}
	bx = base.I32_wrap_i64(bY)<<4 + 20252432
l:
	if bx != 0 {
		aY = bx
		goto y
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	if 1073741823 < uint64(bY) {
		goto cE
	}
	mr = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[43]))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[86])))
	if c0 == mr {
		goto cF
	}
	ms = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[86]))) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[87]))) = mt + -1
	Fn2197(m, c0)
	a = m.M
	c1 = c0
cG:
	*(*int32)(unsafe.Add(a, uint32(c1+12))) = base.I32_wrap_i64(bY)
	hC = 8
	*(*int32)(unsafe.Add(a, uint32(c1+hC))) = hC
	bx = c1
	goto l
cE:
	if uint64(bY) < 1152921504606846976 {
		goto cH
	}
	hD = 3
cI:
	eR = Fn1646(m, hD)
	a = m.M
	if eR != 0 {
		goto cJ
	}
	bx = 0
	goto l
cF:
	b6 = Fn2372(m, 16)
	a = m.M
	if b6 == 0 {
		mu = Fn4137(m)
		a = m.M
		bx = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b6+4))) = 20189268
	hB = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < hB {
		goto cK
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = hB + 1
cK:
	Fn2197(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6+8))) = 1
	c1 = b6
	goto cG
cJ:
	gx = bY
	eS = eR + 12
cL:
	*(*int32)(unsafe.Add(a, uint32(eS))) = base.I32_wrap_i64(gx) & 1073741823
	lq = int64(uint64(gx) >> 30)
	if lq != 0 {
		gx = lq
		eS = eS + 4
		goto cL
	}
	bx = eR
	goto l
cH:
	hD = 2
	goto cI
cC:
	if 2147483646 < uint64(bl+1073741823) {
		goto cM
	}
	mv = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[43]))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[86])))
	if c3 == mv {
		goto cN
	}
	mw = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[86]))) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[87]))) = mx + -1
	Fn2197(m, c3)
	a = m.M
	c4 = c3
cO:
	eT = base.I32_wrap_i64(bl)
	hF = eT >> 31
	*(*int32)(unsafe.Add(a, uint32(c4+12))) = eT ^ hF - hF
	hG = 8
	*(*int32)(unsafe.Add(a, uint32(c4+hG))) = int32(uint32(eT)>>30)&2 | hG
	by = c4
	goto k
cM:
	lr = bl >> 63
	ls = bl ^ lr - lr
	if uint64(ls) < 1152921504606846976 {
		goto cP
	}
	eU = 3
cQ:
	c5 = Fn1646(m, eU)
	a = m.M
	if c5 != 0 {
		goto cR
	}
	by = 0
	goto k
cN:
	b7 = Fn2372(m, 16)
	a = m.M
	if b7 == 0 {
		my = Fn4137(m)
		a = m.M
		by = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b7+4))) = 20189268
	hE = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < hE {
		goto cS
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = hE + 1
cS:
	Fn2197(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7+8))) = 1
	c4 = b7
	goto cO
cR:
	*(*int32)(unsafe.Add(a, uint32(c5+8))) = eU<<3 | base.I32_wrap_i64(int64(uint64(bl)>>62))&2
	eV = c5 + 12
	gy = ls
cT:
	*(*int32)(unsafe.Add(a, uint32(eV))) = base.I32_wrap_i64(gy) & 1073741823
	lt = int64(uint64(gy) >> 30)
	if lt != 0 {
		eV = eV + 4
		gy = lt
		goto cT
	}
	by = c5
	goto k
cP:
	eU = 2
	goto cQ
am:
	mL = *(*int32)(unsafe.Add(a, uint32(b)+336))
	mM = *(*int32)(unsafe.Add(a, uint32(b)+340))
	mN = *(*int32)(unsafe.Add(a, uint32(b)+344))
	z = mN
	aZ = mL
	ax = mM
	goto aa
bZ:
	bA = b + 320
	c8 = Fn12722(m, 8)
	a = m.M
	if c8 != 0 {
		goto cU
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	Fn11406(m, bz+4)
	a = m.M
	goto ab
b2:
	hK = 0
	mJ = m.G0
	hL = 48
	v = mJ - hL
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = c7
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(hK)
	*(*uint8)(unsafe.Add(a, uint32(v)+36)) = uint8(hK)
	mK = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+47)) = uint8(mK)
	Fn11411(m, v+36, v+47)
	a = m.M
	qD = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = qG
	m.G0 = v + hL
	qH = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = qK
	goto am
cU:
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(c8))) = 19765396
	hM = 0
	*(*uint8)(unsafe.Add(a, uint32(bA)+28)) = uint8(hM)
	*(*int32)(unsafe.Add(a, uint32(bA)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bA)+20)) = c8
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(hM)
	goto am
cB:
	bB = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < bB {
		da = c9
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = bB + 1
	if bB == 1073741823 {
		da = c9
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = bB
	if bB != 0 {
		da = c9
		goto F
	}
	Fn2144(m, 20225472)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+84))
	da = mQ
F:
	if da&536870912 != 0 {
		df = hN
		F = t
		ff = bB
		fg = bw
		a6 = bp
		a7 = bq
		ca = 1
		a8 = b4
		cb = aV
		goto A
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < b8 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = b8 + 1
	if b8 == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = b8
	if b8 != 0 {
		goto G
	}
	Fn2144(m, 20190240)
	a = m.M
G:
	D = Fn12723(m, 72)
	a = m.M
	if D == 0 {
		goto cz
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if b9 < 1073741824 {
		goto cV
	}
	mR = 0
	qL = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = qL
	qM = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = qM
	qN = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = qN
	qO = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = qO
	qP = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(l))) = qP
H:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = t
	hO = -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hO
	qV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(D)+48)) = q0
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = hO
	hP = 1
	de = b + 288
	gz = I
	e5 = D
	e6 = W
	e7 = bw
	e8 = bp
	e9 = bq
	fa = 0
	fb = hP
	fc = hP
	goto C
cV:
	*(*int32)(unsafe.Add(a, uint32(t))) = b9 + 1
	mS = 0
	qQ = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(l))) = qQ
	qR = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = qR
	qS = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = qS
	qT = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = qT
	qU = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = qU
	if b9 == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b9
	if b9 != 0 {
		goto H
	}
	Fn2144(m, t)
	a = m.M
	goto H
cy:
	if aZ == 0 {
		a0 = c6
		a1 = z
		a2 = aZ
		a3 = ax
		goto c
	}
	if ax == 0 {
		goto cW
	}
	hS = *(*int32)(unsafe.Add(a, uint32(z)))
	if hS == 0 {
		goto cX
	}
	m.T0[hS].(func(*base.Module, int32))(m, ax)
	a = m.M
cX:
	mT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if mT == 0 {
		a0 = eQ
		a1 = z
		a2 = aZ
		a3 = ax
		goto c
	}
	Fn12726(m, ax)
	a = m.M
	a0 = eQ
	a1 = z
	a2 = aZ
	a3 = ax
	goto c
cW:
	mU = 0
	mV = *(*int32)(unsafe.Add(a, _consts[10]))
	if mU < mV {
		goto cY
	}
	Fn8601(m, z)
	a = m.M
	db = 0
I:
	a0 = 0
	a1 = z
	a2 = aZ
	a3 = db
	goto c
cY:
	eW = 0
	hT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hT {
		db = eW
		goto I
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hU
	if hU != 0 {
		db = eW
		goto I
	}
	Fn2144(m, z)
	a = m.M
	db = eW
	goto I
cd:
	bE = Fn4125(m)
	a = m.M
	if bE == 0 {
		goto cZ
	}
	mY = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	mZ = *(*int32)(unsafe.Add(a, _consts[2]))
	if mZ == 2 {
		goto c0
	}
	Fn8564(m, E+63)
	a = m.M
c0:
	m0 = *(*int32)(unsafe.Add(a, _consts[3]))
	if mY == m0 {
		goto c1
	}
	Fn8565(m, E+24, bE)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = 1
	dc = bE
	goto af
ce:
	h2 = mX
	goto cf
c1:
	Fn8570(m, bE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = 0
	Fn8566(m, E+24)
	a = m.M
	dc = bE
	goto af
cg:
	if dc == 0 {
		goto c2
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	m2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e1 = m2
	bF = dc
	e2 = m1 << 4
c3:
	if e2 == 0 {
		goto c4
	}
	h5 = Fn8993(m, e1, bF)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < h6 {
		goto an
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = h7
	if h7 != 0 {
		goto an
	}
	Fn2144(m, bF)
	a = m.M
an:
	if h5 != 0 {
		e1 = e1 + 16
		bF = h5
		e2 = e2 + -16
		goto c3
	}
c2:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = h8
	e3 = h8
	goto ah
c4:
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = bF
	e3 = 0
	goto ah
ci:
	nc = int32(*(*uint16)(unsafe.Add(a, uint32(cR))))
	*(*uint16)(unsafe.Add(a, uint32(b)+304)) = uint16(nc)
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+306)) = uint8(nd)
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(b)+428)))
	nf = *(*int32)(unsafe.Add(a, uint32(b)+424))
	ng = *(*int32)(unsafe.Add(a, uint32(b)+420))
	nh = *(*int32)(unsafe.Add(a, uint32(b)+416))
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	ni = *(*int32)(unsafe.Add(a, uint32(b)+404))
	de = b + 304
	gz = q6
	e5 = ia
	e6 = nh
	e7 = ng
	e8 = ne
	e9 = nf
	fa = ib
	fb = e4
	fc = ni
	goto C
ch:
	m4 = int32(*(*uint16)(unsafe.Add(a, uint32(cR))))
	*(*uint16)(unsafe.Add(a, uint32(b)+304)) = uint16(m4)
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+306)) = uint8(m5)
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+428)))
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	na = *(*int32)(unsafe.Add(a, uint32(b)+404))
	nb = *(*int32)(unsafe.Add(a, uint32(b)+400))
	ic = b + 304
	lu = q5
	id = nb
	ie = m9
	ig = m8
	ih = m6
	ii = m7
	ij = 1
	ik = na
	goto ae
ao:
	dk = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = a9
	if dk == 0 {
		goto J
	}
	iG = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < iG {
		goto J
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = iH
	if iH != 0 {
		goto J
	}
	Fn2144(m, dk)
	a = m.M
J:
	dl = *(*int32)(unsafe.Add(a, uint32(F)))
	if ca != 0 {
		goto b7
	}
	if 1073741823 < dl {
		N = bH
		O = bI
		Y = a6
		Z = a7
		P = a8
		aa = a9
		goto a
	}
	iI = dl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iI
	if iI != 0 {
		N = bH
		O = bI
		Y = a6
		Z = a7
		P = a8
		aa = a9
		goto a
	}
	goto ac
ca:
	is = *(*int32)(unsafe.Add(a, uint32(b)+196))
	it = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+204))
	nE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(cc) <= uint32(nE-dh) {
		goto c5
	}
	di = b + 116
	nF = m.G0
	bb = nF - 16
	m.G0 = bb
	fl = cc + dh
	if uint32(cc) <= uint32(fl) {
		goto c6
	}
	iu = 0
	Fn8633(m, iu, iu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	nv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	nw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if fi != nw {
		goto ap
	}
	dg = b + 104
	nx = m.G0
	ba = nx - 16
	m.G0 = ba
	fj = 4
	ip = *(*int32)(unsafe.Add(a, uint32(dg)))
	ny = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	iq = ip << 1
	if uint32(fj) < uint32(iq) {
		goto c7
	}
	fk = fj
c8:
	ir = 4
	Fn11412(m, ba+fj, ip, ny, fk, ir, ir)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if nz != 1 {
		goto c9
	}
	nA = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	nB = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Fn8633(m, nA, nB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	nD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(nD+fi<<2))) = nv
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fi + 1
	bH = ff
	bI = fg
	goto ao
c7:
	fk = iq
	goto c8
c9:
	nC = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	*(*int32)(unsafe.Add(a, uint32(dg))) = fk
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = nC
	m.G0 = ba + 16
	goto ap
aq:
	if is != 0 {
		Fn12726(m, it)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fs
	bH = fs
	bI = is
	goto ao
ar:
	iy = 72
	fq = ix + fp*iy
	fr = it
	iz = fp
	iA = cc * iy
da:
	iB = b + 392
	dj = 72
	base.MemoryCopy(m, iB, fr, dj)
	iC = b + 320
	iD = 1
	nO = *(*int32)(unsafe.Add(a, uint32(p)+60))
	nP = *(*int32)(unsafe.Add(a, uint32(p)+64))
	Fn10339(m, iC, cb, iB, eD&iD, nO, nP)
	a = m.M
	base.MemoryCopy(m, fq, iC, dj)
	iE = iz + iD
	iF = iA + -72
	if iF != 0 {
		fq = fq + dj
		fr = fr + dj
		iz = iE
		iA = iF
		goto da
	}
	fs = iE
	goto aq
c5:
	if cc == 0 {
		fs = dh
		goto aq
	}
	nN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ix = nN
	fp = dh
	goto ar
db:
	nL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	nM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ix = nL
	fp = nM
	goto ar
c6:
	fm = 4
	iv = *(*int32)(unsafe.Add(a, uint32(di)))
	nG = *(*int32)(unsafe.Add(a, uint32(di)+4))
	iw = iv << 1
	if uint32(fl) < uint32(iw) {
		goto dc
	}
	fn = fl
dd:
	if uint32(fn) < uint32(fm) {
		goto de
	}
	fo = fn
df:
	Fn8635(m, bb+fm, iv, nG, fo, 8, 72)
	a = m.M
	nH = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if nH != 1 {
		goto dg
	}
	nI = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	nJ = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Fn8633(m, nI, nJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	fn = iw
	goto dd
de:
	fo = fm
	goto df
dg:
	nK = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	*(*int32)(unsafe.Add(a, uint32(di))) = fo
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = nK
	m.G0 = bb + 16
	goto db
ad:
	Fn2144(m, F)
	a = m.M
	bm = cM
	bJ = ci
	bK = cg
	bL = cf
	bM = cd
	bN = ce
	bO = bG
	bP = cj
	bQ = ch
	goto d
cb:
	if 1073741823 < dn {
		bm = cM
		bJ = ci
		bK = cg
		bL = cf
		bM = cd
		bN = ce
		bO = bG
		bP = cj
		bQ = ch
		goto d
	}
	iM = dn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iM
	if iM != 0 {
		bm = cM
		bJ = ci
		bK = cg
		bL = cf
		bM = cd
		bN = ce
		bO = bG
		bP = cj
		bQ = ch
		goto d
	}
	goto ad
as:
	Fn10342(m, b+176, i0)
	a = m.M
	i1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i1 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = i1 + 1
dh:
	oo = 0
	q8 = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = q8
	q9 = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = q9
	ra = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ra
	rb = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = rb
	rc = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(l))) = rc
	fB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	op = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if fB != op {
		goto at
	}
	dt = b + 116
	oq = m.G0
	be = oq - 16
	m.G0 = be
	fC = 4
	i2 = *(*int32)(unsafe.Add(a, uint32(dt)))
	or = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	i3 = i2 << 1
	if uint32(fC) < uint32(i3) {
		goto di
	}
	fD = fC
dj:
	Fn8635(m, be+fC, i2, or, fD, 8, 72)
	a = m.M
	os = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if os != 1 {
		goto dk
	}
	ot = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ou = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Fn8633(m, ot, ou)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	i0 = x
	goto as
b6:
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+328))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+332))
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(bR) <= uint32(n6-dq) {
		goto dl
	}
	dr = b + 116
	n7 = m.G0
	bd = n7 - 16
	m.G0 = bd
	fw = bR + dq
	if uint32(bR) <= uint32(fw) {
		goto dm
	}
	iW = 0
	Fn8633(m, iW, iW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	iP = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if iP == 0 {
		goto dn
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+112))
	nV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ft != nV {
		goto av
	}
	do = b + 104
	nW = m.G0
	bc = nW - 16
	m.G0 = bc
	fu = 4
	iQ = *(*int32)(unsafe.Add(a, uint32(do)))
	nX = *(*int32)(unsafe.Add(a, uint32(do)+4))
	iR = iQ << 1
	if uint32(fu) < uint32(iR) {
		goto do
	}
	fv = fu
dp:
	iS = 4
	Fn11412(m, bc+fu, iQ, nX, fv, iS, iS)
	a = m.M
	nY = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if nY != 1 {
		goto dq
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	n0 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	Fn8633(m, nZ, n0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	if base.B2i32(uint32(g5) < uint32(W))&eD == 0 {
		goto au
	}
	iT = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if uint32(iT) < 2 {
		goto dr
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	n4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	iU = n3
	iV = n4
ds:
	if iU == 0 {
		goto au
	}
	i0 = iV
	goto as
av:
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(n2+ft<<2))) = iP
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ft + 1
	N = bC
	O = ay
	Y = x
	Z = X
	P = az
	aa = a4
	goto a
do:
	fv = iR
	goto dp
dq:
	n1 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	*(*int32)(unsafe.Add(a, uint32(do))) = fv
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = n1
	m.G0 = bc + 16
	goto av
dr:
	iU = iT
	iV = p + 4
	goto ds
K:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fA + bR
	if n5 == 0 {
		N = dp
		O = ay
		Y = x
		Z = X
		P = az
		aa = a4
		goto a
	}
	Fn12726(m, dp)
	a = m.M
	N = dp
	O = ay
	Y = x
	Z = X
	P = az
	aa = a4
	goto a
aw:
	iZ = bR * 72
	if iZ == 0 {
		fA = ds
		goto K
	}
	oe = *(*int32)(unsafe.Add(a, uint32(b)+120))
	base.MemoryCopy(m, oe+ds*72, dp, iZ)
	fA = ds
	goto K
dl:
	if bR == 0 {
		fA = dq
		goto K
	}
	ds = dq
	goto aw
dt:
	od = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ds = od
	goto aw
dm:
	fx = 4
	iX = *(*int32)(unsafe.Add(a, uint32(dr)))
	n8 = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	iY = iX << 1
	if uint32(fw) < uint32(iY) {
		goto du
	}
	fy = fw
dv:
	if uint32(fy) < uint32(fx) {
		goto dw
	}
	fz = fy
dx:
	Fn8635(m, bd+fx, iX, n8, fz, 8, 72)
	a = m.M
	n9 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if n9 != 1 {
		goto dy
	}
	oa = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	ob = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Fn8633(m, oa, ob)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
du:
	fy = iY
	goto dv
dw:
	fz = fx
	goto dx
dy:
	oc = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(dr))) = fz
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = oc
	m.G0 = bd + 16
	goto dt
at:
	ow = *(*int32)(unsafe.Add(a, uint32(b)+120))
	L = ow + fB*72
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(L))) = -1
	rd = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(L)+56)) = re
	ox = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = ox
	rf = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(L)+40)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(L)+48)) = rj
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fB + 1
	N = bC
	O = ay
	Y = x
	Z = X
	P = az
	aa = a4
	goto a
di:
	fD = i3
	goto dj
dk:
	ov = *(*int32)(unsafe.Add(a, uint32(be)+8))
	*(*int32)(unsafe.Add(a, uint32(dt))) = fD
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = ov
	m.G0 = be + 16
	goto at
L:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gb == 0 {
		goto dz
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ke = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ke == 0 {
		goto dA
	}
	gc = kd
	kf = ke
dB:
	dZ = *(*int32)(unsafe.Add(a, uint32(gc)))
	pz = 0
	pA = *(*int32)(unsafe.Add(a, _consts[10]))
	if pz < pA {
		goto dC
	}
	Fn8601(m, dZ)
	a = m.M
M:
	ki = kf + -1
	if ki != 0 {
		gc = gc + 4
		kf = ki
		goto dB
	}
dA:
	gd = 0
	pB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if pB == gd {
		kq = kb
		kr = gd
		ks = kc
		kt = gb
		goto ax
	}
	Fn12726(m, kd)
	a = m.M
	o = l0
	gi = l1
	eh = l3
	j = b
	aE = n
	gA = 0
	ei = kb
	gj = dV
	gk = dW
	gl = dX
	gm = dY
	ej = gd
	ek = kc
	el = gb
	goto Q
U:
	pw = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn12726(m, pw-j5+-8)
	a = m.M
	px = int32(*(*uint8)(unsafe.Add(a, uint32(b)+470)))
	*(*uint8)(unsafe.Add(a, uint32(b)+394)) = uint8(px)
	py = int32(*(*uint16)(unsafe.Add(a, uint32(b)+468)))
	*(*uint16)(unsafe.Add(a, uint32(b)+392)) = uint16(py)
	if ga != -1 {
		ku = j6
		kv = f6
		kw = f7
		kx = f8
		ky = f9
		kz = j7
		kA = j8
		kB = ga
		kC = j9
		kD = ka
		goto bs
	}
	dV = f6
	dW = f7
	dX = f8
	dY = f9
	goto L
ay:
	pv = m.G0
	R = pv - 32
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(R))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b + 527
	lx = 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(lx)%64) | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(lx)%64) | base.I64_extend_i32_u(R)
	Fn8594(m, 16780435, R+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	pt = m.G0
	aC = pt - 32
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = 19590536
	pu = 1
	*(*uint16)(unsafe.Add(a, uint32(aC)+28)) = uint16(pu)
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = aC + 12
	Fn11145(m, aC+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	pr = *(*int32)(unsafe.Add(a, uint32(b)+296))
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	ps = *(*int32)(unsafe.Add(a, uint32(j4)+8))
	if pr == ps {
		jb = j4
		jc = k
		jd = cy
		goto bh
	}
	goto dD
az:
	Fn2144(m, k)
	a = m.M
	cy = j3
	goto f
aA:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	f4 = 72
	base.MemoryCopy(m, pj+fZ*f4, b+320, f4)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fZ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jp
	dS = b + 304
	jT = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	pk = base.I32_div_u_s(jT-f5, f4)
	if jT == f5 {
		goto dE
	}
	bh = f5
	jU = pk
dF:
	Fn9357(m, bh+16)
	a = m.M
	jV = bh + 56
	pl = *(*int32)(unsafe.Add(a, uint32(jV)))
	if pl == -1 {
		goto dG
	}
	Fn9358(m, jV)
	a = m.M
dG:
	pm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if pm != -1 {
		goto dH
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	pn = 0
	po = *(*int32)(unsafe.Add(a, _consts[10]))
	if pn < po {
		goto dI
	}
	Fn8601(m, dT)
	a = m.M
m:
	jY = jU + -1
	if jY != 0 {
		bh = bh + 72
		jU = jY
		goto dF
	}
dE:
	pp = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	if pp == 0 {
		goto dJ
	}
	pq = *(*int32)(unsafe.Add(a, uint32(dS)))
	Fn12725(m, pq)
	a = m.M
dJ:
	dU = *(*int32)(unsafe.Add(a, uint32(r)))
	if aA != 0 {
		goto dK
	}
	if 1073741823 < dU {
		goto n
	}
	jZ = dU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jZ
	if jZ == 0 {
		goto aB
	}
n:
	j1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < j1 {
		cy = cu
		goto f
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = j2
	if j2 != 0 {
		cy = cu
		goto f
	}
	j3 = cu
	goto az
dL:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	ph = m.G0
	aB = ph - 32
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = 19590479
	pi = 1
	*(*uint16)(unsafe.Add(a, uint32(aB)+28)) = uint16(pi)
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = aB + 12
	Fn11145(m, aB+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2144(m, dH)
	a = m.M
	ac = dI
	ad = dJ
	ae = dK
	af = dL
	ag = dM
	ah = dN
	ai = dO
	aj = dP
	ak = dQ
	al = dR
	goto b
dO:
	jP = dy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jP
	if jP != 0 {
		ac = r
		ad = cq
		ae = cp
		af = cn
		ag = co
		ah = cs
		ai = cr
		aj = bV
		ak = aA
		al = ct
		goto b
	}
	dH = k
	dI = r
	dJ = cq
	dK = cp
	dL = cn
	dM = co
	dN = cs
	dO = cr
	dP = bV
	dQ = aA
	dR = ct
	goto h
dP:
	if bU != 1 {
		goto dQ
	}
	q = Fn12723(m, 72)
	a = m.M
	if q == 0 {
		goto dN
	}
	jn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jn {
		cu = bU
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jn + 1
	oK = *(*int32)(unsafe.Add(a, uint32(q)+68))
	cu = oK
dR:
	oL = 0
	rG = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(Q))) = rG
	rH = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = rH
	rI = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = rI
	rJ = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = rJ
	rK = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(Q)+32)) = rK
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	jo = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jo
	rL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = rQ
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = jo
	jp = q + 72
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = jp
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	rR = *(*int64)(unsafe.Add(a, uint32(q)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = rX
	jq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jq {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jq + 1
dS:
	Fn8725(m, b+472, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = 4294967296
	oM = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if oM == -1 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = b + 472
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = base.I64_extend_i32_u(int32(4644))<<(uint(lw)%64) | base.I64_extend_i32_u(b+512)
	oN = Fn8682(m, b+484, 19618064, 16780778, b+496)
	a = m.M
	if oN == 0 {
		goto aC
	}
	goto ay
bj:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+288))
	jk = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < jk {
		goto aD
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = jl
	if jl != 0 {
		goto aD
	}
	Fn2144(m, fN)
	a = m.M
aD:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if fO == 0 {
		dV = W
		dW = du
		dX = dv
		dY = dw
		goto L
	}
	jm = fO << 3
	if jm+fO == -17 {
		dV = W
		dW = du
		dX = dv
		dY = dw
		goto L
	}
	j5 = jm
	j6 = jc
	f6 = W
	f7 = du
	f8 = dv
	f9 = dw
	j7 = ja
	j8 = i5
	ga = -1
	j9 = jd
	ka = i7
	goto U
bn:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(ck))) = 4294967295
	goto bp
bo:
	*(*int32)(unsafe.Add(a, uint32(ab))) = cm + 1
	oF = 0
	rv = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = rv
	rw = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = rw
	rx = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = rx
	ry = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = ry
	rz = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = rz
	if cm == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cm
	if cm != 0 {
		goto v
	}
	Fn2144(m, ab)
	a = m.M
	goto v
bq:
	Fn10251(m, b+392, bT)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+400))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+396))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if bV == -1 {
		goto dP
	}
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+429)))
	*(*uint16)(unsafe.Add(a, uint32(b)+468)) = uint16(oI)
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+431)))
	*(*uint8)(unsafe.Add(a, uint32(b)+470)) = uint8(oJ)
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+428)))
	co = *(*int32)(unsafe.Add(a, uint32(b)+424))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+420))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+416))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+412))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+408))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+404))
	dy = *(*int32)(unsafe.Add(a, uint32(k)))
	if bU != 0 {
		goto dU
	}
	if 1073741823 < dy {
		goto aE
	}
	jj = dy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jj
	if jj == 0 {
		dH = k
		dI = r
		dJ = cq
		dK = cp
		dL = cn
		dM = co
		dN = cs
		dO = cr
		dP = bV
		dQ = aA
		dR = ct
		goto h
	}
	ac = r
	ad = cq
	ae = cp
	af = cn
	ag = co
	ah = cs
	ai = cr
	aj = bV
	ak = aA
	al = ct
	goto b
aE:
	ac = r
	ad = cq
	ae = cp
	af = cn
	ag = co
	ah = cs
	ai = cr
	aj = bV
	ak = aA
	al = ct
	goto b
dU:
	if dy <= 1073741823 {
		goto dO
	}
	goto aE
aC:
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = o4
	sb = *(*int64)(unsafe.Add(a, uint32(b)+484))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = sb
	dF = *(*int32)(unsafe.Add(a, uint32(b)+476))
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+472))
	switch o5 + 1 {
	case 0:
		goto dV
	case 1:
		goto o
	default:
	}
	Fn12726(m, dF)
	a = m.M
o:
	jL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jL {
		goto aF
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jM
	if jM != 0 {
		goto aF
	}
	Fn2144(m, k)
	a = m.M
aF:
	cx = Fn12723(m, 48)
	a = m.M
	if cx == 0 {
		goto dL
	}
	o6 = 0
	*(*int32)(unsafe.Add(a, uint32(cx))) = o6
	sc = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(cx)+4)) = sc
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = o7
	sd = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = sj
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 3
	Fn9357(m, bS)
	a = m.M
	sk = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(bS)+32)) = sk
	sl = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(bS)+24)) = sl
	sm = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(bS)+16)) = sm
	sn = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = sn
	so = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(bS))) = so
	base.MemoryCopy(m, b+320, b+392, int32(72))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if fZ != o8 {
		goto aA
	}
	dG = b + 116
	o9 = m.G0
	bg = o9 - 16
	m.G0 = bg
	f0 = 4
	jN = *(*int32)(unsafe.Add(a, uint32(dG)))
	pa = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	jO = jN << 1
	if uint32(f0) < uint32(jO) {
		goto dW
	}
	f1 = f0
dX:
	Fn8635(m, bg+f0, jN, pa, f1, 8, 72)
	a = m.M
	pb = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if pb != 1 {
		goto dY
	}
	pc = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	pd = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	Fn8633(m, pc, pd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	Fn8802(m, b+496, o0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = base.I64_extend_i32_u(int32(4645))<<(uint(lw)%64) | base.I64_extend_i32_u(b+496)
	o1 = Fn8682(m, b+484, 19618064, 16780778, b+512)
	a = m.M
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if !(o2 < 1) {
		o3 = *(*int32)(unsafe.Add(a, uint32(b)+500))
		Fn12726(m, o3)
		a = m.M
	}
	if o1 != 0 {
		goto ay
	}
	goto aC
dQ:
	jr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jr {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jr + 1
dZ:
	Fn9641(m, b+392, k)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(b)+400))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+396))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if dA == -1 {
		goto d0
	}
	oO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+429)))
	*(*uint16)(unsafe.Add(a, uint32(b)+468)) = uint16(oO)
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+431)))
	*(*uint8)(unsafe.Add(a, uint32(b)+470)) = uint8(oP)
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+428)))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+424))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+420))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+416))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+412))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+408))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+404))
	js = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < js {
		goto aG
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jt
	if jt != 0 {
		goto aG
	}
	Fn2144(m, k)
	a = m.M
aG:
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	if aA != 0 {
		goto d1
	}
	if 1073741823 < dB {
		goto p
	}
	ju = dB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ju
	if ju == 0 {
		goto aH
	}
p:
	jH = *(*int32)(unsafe.Add(a, uint32(k)))
	if jH <= 1073741823 {
		goto d2
	}
	ac = dz
	ad = fS
	ae = fR
	af = fP
	ag = fQ
	ah = fU
	ai = fT
	aj = dA
	ak = cv
	al = fV
	goto b
aH:
	Fn2144(m, r)
	a = m.M
	goto p
d1:
	if 1073741823 < dB {
		goto p
	}
	jG = dB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jG
	if jG != 0 {
		goto p
	}
	goto aH
d0:
	oQ = Fn10344(m, b+192, cv, dz)
	a = m.M
	if oQ != 0 {
		dD = cv
		goto aI
	}
	jv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jv {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jv + 1
d3:
	jw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jw {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = jw + 1
d4:
	Fn10898(m, b+320, 0, k)
	a = m.M
	cw = Fn12723(m, 48)
	a = m.M
	if cw == 0 {
		goto dM
	}
	rY = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(cw)+8)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(cw))) = rZ
	oR = 0
	r0 = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(Q)+32)) = r0
	r1 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = r1
	r2 = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = r2
	r3 = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = r3
	r4 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(Q))) = r4
	fW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	oS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if fW != oS {
		goto aJ
	}
	dC = b + 116
	oT = m.G0
	bf = oT - 16
	m.G0 = bf
	fX = 4
	jx = *(*int32)(unsafe.Add(a, uint32(dC)))
	oU = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	jy = jx << 1
	if uint32(fX) < uint32(jy) {
		goto d5
	}
	fY = fX
d6:
	Fn8635(m, bf+fX, jx, oU, fY, 8, 72)
	a = m.M
	oV = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if oV != 1 {
		goto d7
	}
	oW = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	oX = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Fn8633(m, oW, oX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	jA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jA {
		goto aK
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jB
	if jB != 0 {
		goto aK
	}
	Fn2144(m, k)
	a = m.M
aK:
	dE = *(*int32)(unsafe.Add(a, uint32(r)))
	if aA != 0 {
		goto d8
	}
	if 1073741823 < dE {
		goto q
	}
	jC = dE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jC
	if jC == 0 {
		goto aL
	}
q:
	jE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jE {
		cy = dD
		goto f
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jF
	if jF != 0 {
		cy = dD
		goto f
	}
	j3 = dD
	goto az
aJ:
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	H = oZ + fW*72
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(H))) = -1
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = r5
	jz = 1
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = jz
	*(*int32)(unsafe.Add(a, uint32(H)+60)) = cw
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = 3
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(H)+40)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(H)+48)) = sa
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fW + jz
	dD = cw
	goto aI
d5:
	fY = jy
	goto d6
d7:
	oY = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(dC))) = fY
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = oY
	m.G0 = bf + 16
	goto aJ
aL:
	Fn2144(m, r)
	a = m.M
	goto q
d8:
	if 1073741823 < dE {
		goto q
	}
	jD = dE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jD
	if jD != 0 {
		goto q
	}
	goto aL
d2:
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jI
	if jI == 0 {
		dH = k
		dI = dz
		dJ = fS
		dK = fR
		dL = fP
		dM = fQ
		dN = fU
		dO = fT
		dP = dA
		dQ = cv
		dR = fV
		goto h
	}
	ac = dz
	ad = fS
	ae = fR
	af = fP
	ag = fQ
	ah = fU
	ai = fT
	aj = dA
	ak = cv
	al = fV
	goto b
dV:
	jJ = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < jJ {
		goto o
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = jK
	if jK != 0 {
		goto o
	}
	Fn2144(m, dF)
	a = m.M
	goto o
dW:
	f1 = jO
	goto dX
dY:
	pe = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(dG))) = f1
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = pe
	m.G0 = bg + 16
	goto aA
dH:
	Fn9645(m, bh)
	a = m.M
	goto m
dI:
	jW = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < jW {
		goto m
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = jX
	if jX != 0 {
		goto m
	}
	Fn2144(m, dT)
	a = m.M
	goto m
aB:
	Fn2144(m, r)
	a = m.M
	goto n
dK:
	if 1073741823 < dU {
		goto n
	}
	j0 = dU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = j0
	if j0 != 0 {
		goto n
	}
	goto aB
ax:
	o = l0
	gi = l1
	eh = l3
	j = b
	aE = n
	gA = 0
	ei = kq
	gj = dV
	gk = dW
	gl = dX
	gm = dY
	ej = kr
	ek = ks
	el = kt
	goto Q
dz:
	pC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	pD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	pE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ge = b + 116
	kj = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(ge)+8))
	if kk == 0 {
		goto d9
	}
	kl = kk
	bi = kj
ea:
	Fn9357(m, bi+16)
	a = m.M
	km = bi + 56
	pF = *(*int32)(unsafe.Add(a, uint32(km)))
	if pF == -1 {
		goto eb
	}
	Fn9358(m, km)
	a = m.M
eb:
	pG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if pG != -1 {
		goto ec
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	pH = 0
	pI = *(*int32)(unsafe.Add(a, _consts[10]))
	if pH < pI {
		goto ed
	}
	Fn8601(m, d0)
	a = m.M
r:
	kp = kl + -1
	if kp != 0 {
		kl = kp
		bi = bi + 72
		goto ea
	}
d9:
	pJ = *(*int32)(unsafe.Add(a, uint32(ge)))
	if pJ == 0 {
		goto ee
	}
	Fn12725(m, kj)
	a = m.M
ee:
	kq = pD
	kr = -1
	ks = pE
	kt = pC
	goto ax
dC:
	kg = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < kg {
		goto M
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = kh
	if kh != 0 {
		goto M
	}
	Fn2144(m, dZ)
	a = m.M
	goto M
ec:
	Fn9645(m, bi)
	a = m.M
	goto r
ed:
	kn = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < kn {
		goto r
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = ko
	if ko != 0 {
		goto r
	}
	Fn2144(m, d0)
	a = m.M
	goto r
a8:
	Fn9645(m, bj)
	a = m.M
	goto g
a9:
	kJ = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < kJ {
		goto g
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = kK
	if kK != 0 {
		goto g
	}
	Fn2144(m, ef)
	a = m.M
	goto g
bd:
	kP = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < kP {
		goto t
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = kQ
	if kQ != 0 {
		goto t
	}
	Fn2144(m, eg)
	a = m.M
	goto t
R:
	Fn2144(m, aE)
	a = m.M
	bk = j
	goto e
be:
	*(*int32)(unsafe.Add(a, uint32(j)+100)) = el
	*(*int32)(unsafe.Add(a, uint32(j)+96)) = ei
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = ek
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+38)))
	if pX != 2 {
		goto ef
	}
	pY = 1
	*(*uint8)(unsafe.Add(a, uint32(eh)+38)) = uint8(pY)
ef:
	pZ = *(*int32)(unsafe.Add(a, uint32(gi)+24))
	kU = j + 392
	gn = j + 92
	kV = 19576036
	p0 = m.G0
	S = p0 - 48
	m.G0 = S
	p1 = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	*(*int32)(unsafe.Add(a, uint32(S))) = cJ
	gq = Fn2567(m, cJ)
	a = m.M
	if gq == 0 {
		goto eg
	}
	if cJ == 0 {
		goto eh
	}
	kW = cJ << 2
	gr = kW
	gs = gq + 16
	em = 0
	gt = gp
ei:
	if gr != 0 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = em
	kZ = em
ek:
	if cJ != kZ {
		goto el
	}
eh:
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(kU))) = k0
	*(*int32)(unsafe.Add(a, uint32(kU)+4)) = gq
	if p1 == k0 {
		goto em
	}
	Fn12725(m, gp)
	a = m.M
em:
	m.G0 = S + 48
	p4 = *(*int32)(unsafe.Add(a, uint32(j)+392))
	if p4 != 1 {
		goto en
	}
	ly = *(*int64)(unsafe.Add(a, uint32(j)+424))
	*(*int64)(unsafe.Add(a, uint32(j)+344)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(j)+416))
	*(*int64)(unsafe.Add(a, uint32(j)+336)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(j)+408))
	*(*int64)(unsafe.Add(a, uint32(j)+328)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(j)+400))
	*(*int64)(unsafe.Add(a, uint32(j)+320)) = lB
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+396)) = lB
	sp = *(*int64)(unsafe.Add(a, uint32(j)+392))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = sp
	*(*int64)(unsafe.Add(a, uint32(j)+404)) = lA
	sq = *(*int64)(unsafe.Add(a, uint32(j)+400))
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = sq
	*(*int64)(unsafe.Add(a, uint32(j)+412)) = lz
	sr = *(*int64)(unsafe.Add(a, uint32(j)+408))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = sr
	*(*int64)(unsafe.Add(a, uint32(j)+420)) = ly
	ss = *(*int64)(unsafe.Add(a, uint32(j)+416))
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = ss
	p5 = *(*int32)(unsafe.Add(a, uint32(j)+424))
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = p5
aM:
	k9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < k9 {
		bk = j
		goto e
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = la
	if la != 0 {
		bk = j
		goto e
	}
	goto R
el:
	Fn8840(m, S, S+4, 19579554, 223, kV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = gu
	if gv == gp+kW {
		kZ = gu
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	p3 = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = p3
	Fn8859(m, S+8)
	a = m.M
	Fn8594(m, 19579444, 221, kV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	p2 = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = p2
	kX = 4
	gu = em + 1
	gv = gt + kX
	kY = gr + -4
	if kY != 0 {
		gr = kY
		gs = gs + kX
		em = gu
		gt = gv
		goto ei
	}
	goto eo
en:
	en = *(*int32)(unsafe.Add(a, uint32(j)+396))
	p6 = 0
	p7 = *(*int32)(unsafe.Add(a, _consts[20]))
	gw = Fn860(m, p7, pZ, en, p6)
	a = m.M
	if gw != 0 {
		goto aN
	}
	p8 = 0
	p9 = *(*int32)(unsafe.Add(a, _consts[20]))
	k1 = p9 + 88
	eo = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = p8
	if eo == 0 {
		goto ep
	}
	qa = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	qb = *(*int32)(unsafe.Add(a, _consts[2]))
	if qb == 2 {
		goto eq
	}
	qc = 0
	qd = m.G0
	bW = qd - 16
	m.G0 = bW
	k2 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = qc
	k3 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = k3
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = k2
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = j + 527
	qe = *(*int32)(unsafe.Add(a, _consts[2]))
	if qe != 2 {
		goto er
	}
	Fn4273(m, k3)
	a = m.M
	qf = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = k2
	qg = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if qg == qf {
		goto aO
	}
	Fn8563(m)
	a = m.M
aO:
	m.G0 = bW + 16
eq:
	qh = *(*int32)(unsafe.Add(a, _consts[3]))
	if qa == qh {
		goto bf
	}
	ep = j + 256
	k4 = 0
	qi = m.G0
	k5 = 48
	w = qi - k5
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = eo
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(k4)
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(k4)
	qj = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+47)) = uint8(qj)
	Fn11411(m, w+36, w+47)
	a = m.M
	st = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(ep)+24)) = st
	su = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(ep)+16)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(ep)+8)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(ep))) = sw
	m.G0 = w + k5
aN:
	k7 = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < k7 {
		goto aP
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = k8
	if k8 != 0 {
		goto aP
	}
	Fn2144(m, en)
	a = m.M
aP:
	if gw != 0 {
		goto es
	}
	er = j + 256
	sx = *(*int64)(unsafe.Add(a, uint32(er)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+416)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(er)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+408)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(er)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+400)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(er)))
	*(*int64)(unsafe.Add(a, uint32(j)+392)) = sA
	Fn10417(m, o, j+392, aE)
	a = m.M
	goto aM
ep:
	bX = j + 256
	eq = Fn12722(m, 8)
	a = m.M
	if eq != 0 {
		goto et
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
er:
	Fn11406(m, bW+4)
	a = m.M
	goto aO
et:
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(eq))) = 19765396
	k6 = 0
	*(*uint8)(unsafe.Add(a, uint32(bX)+28)) = uint8(k6)
	*(*int32)(unsafe.Add(a, uint32(bX)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bX)+20)) = eq
	*(*int32)(unsafe.Add(a, uint32(bX)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bX)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(k6)
	goto aN
es:
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = gw
	goto aM
}
