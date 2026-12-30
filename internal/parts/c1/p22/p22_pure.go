//go:build !arm64 && !amd64

package p22

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p21"
	"unsafe"
)

func Fn2124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ep, sn, b, g2, so, eq, sp, ct, g3, g4, sq, sr, ss, g5, er, g6 int32
	var cu, dg, st, su, es, cv, g7, g8, et, eu, ev, g9, ha, am, dh, di int32
	var sv, bi, hb, sw, f, hc, hd, he, hf, ew, hg, hh, hi, hj, cw, sx int32
	var sy, sz, sA, hk, hl, hm, hn, ex, b0, ho, bj, hp, hq, dj, hr, sB int32
	var sC, sD, sE, hs, ht, hu, hv, ey, bk, hw, hx, hy, sF, S, ez, hz int32
	var hA, eA, hB, hC, hD, hE, sG, eB, sH, cx, hF, hG, sI, sJ, sK, hH int32
	var eC, aW, sL, sM, eD, dk, hI, hJ, hK, hL, hM, hN, hO, sN, hP, an int32
	var dl, hQ, hR, eE, hS, hT, hU, eF, s, hV, hW, sO, eG, sP, cy, hX int32
	var hY, sQ, sR, sS, hZ, eH, dm, sT, sU, b1, eI, h0, h1, eJ, eK, eL int32
	var h2, h3, dn, aX, do, sV, h4, T, h5, h6, eM, eN, h7, h8, eO, t int32
	var sW, h9, sX, ia, sY, sZ, o, w, ib, s0, ic, s1, s2, s3, s4, id int32
	var s5, s6, ie, s7, ig, ih, ii, ij, bl, ik, il, s8, s9, eP, eQ, im int32
	var in, ta, dp, dq, cz, eR, eS, eT, eU, z, bm, io, ip, dr, iq, ds int32
	var bn, k, c, d, eV, eW, eX, U, ao, ap, bo, tb, n, ir, is, it int32
	var u, iu, iv, eY, iw, tc, eZ, td, cA, ix, iy, te, tf, tg, iz, E int32
	var th, iA, ti, iB, tj, tk, aY, e0, tl, iC, tm, iD, tn, to, bp, iE int32
	var tp, tq, e1, cB, iF, iG, e2, e3, iH, iI, aZ, dt, du, tr, ts, bq int32
	var iJ, tt, dv, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, e, e4, iU int32
	var iV, iW, iX, iY, tu, cC, tv, tw, e5, tx, ty, tz, tA, iZ, i0, i1 int32
	var i2, i3, aq, tB, tC, tD, tE, tF, e6, i4, i5, i6, i7, tG, i8, tH int32
	var i9, tI, tJ, br, bs, cD, ja, jb, tK, tL, jc, tM, jd, tN, tO, ar int32
	var tP, je, tQ, jf, tR, tS, x, jg, jh, tT, cE, tU, tV, e7, tW, tX int32
	var tY, as, tZ, t0, t1, t2, t3, e8, ji, jj, jk, e9, t4, cF, jl, jm int32
	var t5, jn, fa, t6, jo, t7, t8, bt, jp, t9, ua, p, jq, jr, b2, fb int32
	var ub, uc, F, fc, ud, js, ue, uf, ug, uh, ui, uj, uk, ul, um, un int32
	var uo, dw, up, jt, uq, ju, ur, us, bu, a0, jv, jw, ut, uu, uv, uw int32
	var jx, ux, jy, uy, uz, at, dx, uA, jz, uB, jA, uC, uD, G, jB, jC int32
	var uE, uF, uG, uH, jD, jE, jF, jG, jH, uI, fd, uJ, cG, jI, jJ, uK int32
	var uL, uM, jK, V, uN, jL, uO, jM, uP, uQ, bv, uR, uS, dy, fe, jN int32
	var jO, jP, jQ, b3, jR, jS, jT, uT, bw, jU, uU, dz, jV, jW, jX, jY int32
	var jZ, j0, j1, j2, bx, j3, j4, j5, j6, uV, uW, uX, uY, j7, j8, uZ int32
	var j9, dA, ka, kb, u0, kc, u1, kd, u2, ke, u3, u4, by, ff, dB, kf int32
	var kg, u5, u6, cH, kh, u7, u8, u9, fg, va, ki, vb, kj, vc, vd, b4 int32
	var kk, kl, km, ve, dC, vf, vg, vh, kn, vi, ko, vj, vk, au, H, b5 int32
	var vl, kp, vm, kq, vn, vo, fh, kr, ks, kt, vp, fi, vq, cI, ku, kv int32
	var vr, vs, vt, kw, av, vu, kx, vv, ky, vw, vx, bz, kz, kA, vy, kB int32
	var fj, kC, kD, kE, kF, vz, kG, vA, kH, vB, vC, v, fk, vD, kI, vE int32
	var kJ, vF, vG, a1, vH, vI, kK, dD, kL, vJ, kM, vK, vL, vM, kN, dE int32
	var kO, kP, kQ, kR, kS, fl, kT, kU, kV, vN, fm, vO, cJ, kW, kX, vP int32
	var vQ, vR, kY, W, vS, kZ, vT, k0, vU, vV, bA, fn, vW, vX, fo, fp int32
	var k1, k2, k3, k4, bB, b6, k5, k6, vY, cK, k7, vZ, k8, k9, la, lb int32
	var fq, lc, ld, le, lf, dF, fr, fs, ft, fu, fv, lg, lh, dG, dH, dI int32
	var li, lj, v0, v1, cL, fw, lk, ll, b7, v2, v3, lm, ln, fx, lo, lp int32
	var lq, dJ, v4, v5, lr, ls, v6, fy, v7, dK, lt, lu, v8, v9, wa, lv int32
	var lw, wb, lx, wc, ly, wd, we, b8, fz, fA, wf, wg, b9, fB, lz, lA int32
	var fC, fD, fE, lB, lC, a2, dL, dM, wh, lD, X, lE, lF, lG, lH, fF int32
	var lI, lJ, bC, wi, wj, wk, wl, lK, lL, lM, lN, lO, lP, lQ, lR, wm int32
	var fG, wn, cM, lS, lT, wo, wp, wq, lU, Y, wr, lV, ws, lW, wt, wu int32
	var dN, fH, wv, ww, fI, cN, lX, lY, fJ, fK, lZ, l8, bD, dO, dP, wx int32
	var l9, Z, dQ, ma, mb, fL, mc, md, me, mf, wy, wz, wA, wB, mg, mh int32
	var mi, mj, mk, ml, mm, wC, fM, wD, cO, mn, mo, wE, wF, wG, mp, fN int32
	var a3, wH, wI, dR, fO, mq, mr, ms, mt, mu, mv, bE, mw, wJ, cP, mx int32
	var wK, my, A, mz, mA, fP, mB, mC, fQ, mD, mE, mF, mG, mH, wL, cQ int32
	var wM, wN, fR, wO, wP, wQ, mI, aw, wR, wS, wT, wU, wV, fS, mJ, mK int32
	var mL, wW, cR, mM, mN, wX, mO, wY, mP, wZ, w0, ax, bF, dS, w1, mQ int32
	var w2, mR, w3, w4, B, cS, cT, cU, mS, mT, mU, w5, cV, w6, w7, fT int32
	var w8, w9, xa, ay, xb, xc, xd, xe, xf, fU, mV, mW, mX, fV, xg, cW int32
	var mY, mZ, m0, xh, xi, xj, m1, xk, m2, xl, xm, I, fW, xn, xo, xp int32
	var xq, m3, m4, m5, m6, m7, m8, xr, xs, fX, xt, m9, xu, na, xv, xw int32
	var bG, nb, nc, xx, xy, C, nd, ne, cX, xz, xA, nf, cY, fY, xB, ng int32
	var xC, xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM, dT, az, nh, xN, xO int32
	var xP, ni, cZ, nj, nk, fZ, xQ, xR, xS, ca, f0, nl, nm, f1, f2, f3 int32
	var nn, no, c0, dU, dV, xT, np, c1, nq, nr, f4, ns, nt, f5, cb, nu int32
	var nv, c2, c3, c4, bH, bI, bJ, f6, nw, nx, xU, ny, xV, nz, xW, xX int32
	var a4, f7, nA, xY, f8, xZ, c5, nB, nC, x0, x1, x2, nD, f9, dW, x3 int32
	var nE, x4, nF, x5, x6, bK, ga, nG, nH, nI, nJ, nK, nL, nM, nN, x7 int32
	var nO, x8, nP, x9, ya, aA, c6, gb, yb, nQ, yc, nR, yd, ye, J, nS int32
	var nT, yf, yg, yh, yi, nU, nV, nW, nX, nY, nZ, yj, n0, yk, n1, yl int32
	var ym, aB, gc, yn, n2, yo, n3, yp, yq, y, n4, n5, yr, ys, yt, n6 int32
	var n7, n8, yu, gd, dX, n9, cc, oa, ob, l, yv, oc, yw, od, yx, yy int32
	var aC, aD, oe, yz, of, yA, og, yB, yC, aa, oh, oi, oj, ok, ol, yD int32
	var om, yE, on, yF, yG, bL, oo, op, yH, ge, yI, c7, oq, or, yJ, yK int32
	var yL, os, aE, yM, ot, yN, ou, yO, yP, gf, ov, ow, yQ, ox, oy, oz int32
	var gg, oA, oB, oC, oD, yR, gh, yS, c8, oE, oF, yT, yU, yV, oG, aF int32
	var yW, yX, gi, gj, oH, oI, oJ, oK, oL, bM, oM, cd, yY, c9, oN, yZ int32
	var oO, oP, gk, oQ, oR, oS, oT, oU, oV, oW, oX, gl, oY, oZ, q, o0 int32
	var y0, gm, y1, da, o1, o2, y2, y3, y4, o3, gn, a5, y5, o4, y6, o5 int32
	var y7, y8, aG, o6, y9, o7, za, o8, zb, zc, K, gp, o9, pa, zd, pb int32
	var ze, pc, zf, zg, aH, pd, pe, pf, pg, ph, pi, pj, zh, pk, zi, pl int32
	var zj, zk, aI, gq, pm, pn, zl, po, zm, pp, zn, zo, aJ, pq, pr, zp int32
	var ps, zq, pt, zr, zs, bN, pu, pv, pw, zt, zu, dY, gr, px, py, pz int32
	var pA, pB, bO, pC, pD, zv, bP, pE, zw, pF, pG, pH, pI, pJ, pK, pL int32
	var pM, pN, pO, gs, pP, pQ, db, ab, pR, pS, pT, pU, pV, pW, pX, zx int32
	var pY, zy, pZ, zz, zA, ac, gt, zB, zC, p0, dZ, p1, zD, p2, zE, zF int32
	var zG, p3, d0, p4, p5, p6, p7, p8, p9, qa, qb, gu, qc, qd, gv, gw int32
	var gx, gy, ce, cf, cg, qe, qf, qg, qh, d1, qi, qj, qk, ql, qm, gz int32
	var gA, qn, qo, qp, qq, gB, gC, gD, qr, gE, gF, gG, gH, d2, d3, d4 int32
	var d5, d6, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, ad, gI, zH int32
	var qD, zI, zJ, zK, zL, zM, zN, zO, zP, zQ, zR, zS, d7, gJ, gK, gL int32
	var gM, gN, gO, gP, gQ, aK, gR, zT, zU, zV, qE, zW, zX, qF, qG, qH int32
	var qI, qJ, qK, qL, qM, qN, qO, zY, zZ, dc, dd, qP, qQ, gS, gT, qR int32
	var qS, de, d8, bQ, d9, z0, ch, gU, qT, qU, qV, qW, qX, ea, qY, qZ int32
	var q0, eb, ec, ed, ee, ef, eg, q1, q2, q3, q4, q5, q6, q7, q8, q9 int32
	var ra, rb, rc, rd, re, rf, rg, rh, ri, rj, gV, gW, gX, rk, rl, rm int32
	var rn, ro, rp, g, h, i, j, gY, ae, af, ag, ah, ai, aj, ak, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, eh, ei, ej, ek, el, em, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, df, r, rq, rr, rs, rt, ru int32
	var rv, rw, D, aL, L, N, aM, O, P, al, bh, Q, R, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, en, rx, ry, rz, rA, eo, rB, rC, rD, rE int32
	var rF, rG, rH, rI, rJ, rK, rL, rM, rN, z1, rO, rP, rQ, gZ, g0, rR int32
	var rS, rT, rU, rV, rW, rX, rY, rZ, r0, ci, cj, g1, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, r1, r2, r3, r4, r5, r6, r7, r8, r9, sa, sb int32
	var sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm int32
	_ = s3
	ep = 0
	sn = m.G0
	b = sn - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ep
	g2 = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[0])))
	eq = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[1])))
	sp = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, so, eq, sp)
	a = m.M
	if ct == ep {
		goto de
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < g3 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = g3 + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ct
	dg = ct
dg:
	st = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	su = m.G21
	if st == su {
		goto dh
	}
	am = 0
	dh = b + 16 | 4
	di = -2147483648
z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	sv = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[2])))
	if bi == 0 {
		hj = am
		goto di
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hb {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = hb + 1
dj:
	sw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = m.Env.PyObject_Vectorcall(m, sw, dh, di, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	if am == 0 {
		goto A
	}
	hc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hc {
		goto A
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hd
	if hd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	he = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < he {
		goto aI
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hf
	if hf != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aI:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hg = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < hg {
		goto aJ
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = hh
	if hh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
aJ:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hi
	if f != 0 {
		goto dk
	}
	hj = hi
di:
	cw = 0
	rq = cw
	rr = cw
	rs = cw
	rt = hj
	ru = 400
	rv = cw
	rw = cw
dl:
	D = 0
	aL = D
	L = rq
	N = rr
	aM = D
	O = rs
	P = rt
	al = D
	bh = ru
	Q = rv
	R = rw
	aN = D
	aO = D
	aP = D
	aQ = D
	aR = D
	aS = D
	aT = D
	aU = D
	aV = D
c:
	en = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if en == 0 {
		goto B
	}
	rx = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < rx {
		goto B
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = ry
	if ry != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
B:
	if P == 0 {
		goto C
	}
	rz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rz {
		goto C
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = rA
	if rA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eo == 0 {
		goto D
	}
	rB = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < rB {
		goto D
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = rC
	if rC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
D:
	if R == 0 {
		goto E
	}
	rD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < rD {
		goto E
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = rE
	if rE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
E:
	if N == 0 {
		goto F
	}
	rF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < rF {
		goto F
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = rG
	if rG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	if L == 0 {
		goto G
	}
	rH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < rH {
		goto G
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = rI
	if rI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	if Q == 0 {
		goto H
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < rJ {
		goto H
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = rK
	if rK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	if O == 0 {
		goto I
	}
	rL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < rL {
		goto I
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = rM
	if rM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	rN = m.G1
	Fn1806(m, rN+9648, bh, rN+2056)
	a = m.M
	if al != 0 {
		goto dm
	}
	ci = aL
	cj = aM
	g1 = 0
	ck = aN
	cl = aO
	cm = aP
	cn = aQ
	co = aR
	cp = aS
	cq = aT
	cr = aU
	cs = aV
aK:
	if cl == 0 {
		goto J
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < r1 {
		goto J
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = r2
	if r2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
J:
	if ci == 0 {
		goto K
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < r3 {
		goto K
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = r4
	if r4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
K:
	if ck == 0 {
		goto L
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < r5 {
		goto L
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = r6
	if r6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
L:
	if cj == 0 {
		goto M
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < r7 {
		goto M
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = r8
	if r8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
M:
	if cs == 0 {
		goto N
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < r9 {
		goto N
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = sa
	if sa != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
N:
	if cr == 0 {
		goto O
	}
	sb = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < sb {
		goto O
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = sc
	if sc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
O:
	if cq == 0 {
		goto P
	}
	sd = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < sd {
		goto P
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = se
	if se != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
P:
	if cp == 0 {
		goto Q
	}
	sf = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < sf {
		goto Q
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = sg
	if sg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
Q:
	if co == 0 {
		goto R
	}
	sh = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < sh {
		goto R
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = si
	if si != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
R:
	if cn == 0 {
		goto S
	}
	sj = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < sj {
		goto S
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = sk
	if sk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
S:
	if cm == 0 {
		goto T
	}
	sl = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < sl {
		goto T
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = sm
	if sm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
T:
	m.G0 = b + 64
	return g1
aL:
	if 1073741823 < gZ {
		goto aM
	}
	r0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = r0
	if r0 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
aM:
	ci = rO
	cj = rQ
	g1 = rP
	ck = rR
	cl = rS
	cm = rT
	cn = rU
	co = rV
	cp = rW
	cq = rX
	cr = rY
	cs = rZ
	goto aK
de:
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 == 0 {
		goto aN
	}
	sq = m.G15
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ss = m.Env.PyErr_GivenExceptionMatches(m, g4, sr)
	a = m.M
	if ss != 0 {
		goto dn
	}
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g5
	g6 = g5
do:
	cu = 0
	rq = cu
	rr = cu
	rs = g6
	rt = cu
	ru = 400
	rv = cu
	rw = cu
	goto dl
aN:
	er = Fn1813(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	if er != 0 {
		dg = er
		goto dg
	}
	g6 = 0
	goto do
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
dh:
	es = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < g7 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = g7 + 1
dp:
	g8 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < g8 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = g8 + 1
dq:
	et = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = es
	eu = 1
	ev = b + 16
	g9 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < g9 {
		am = cv
		dh = ev
		di = eu
		goto z
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = ha
	if ha != 0 {
		am = cv
		dh = ev
		di = eu
		goto z
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
	am = cv
	dh = ev
	di = eu
	goto z
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	sx = m.G12
	if l4 == sx {
		goto aO
	}
	sy = m.G11
	if l4 == sy {
		goto aO
	}
	sz = m.G5
	if l4 != sz {
		goto dr
	}
aO:
	sA = m.G12
	hm = base.B2i32(l4 == sA)
ds:
	if hm == 0 {
		goto dt
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < hn {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = hn + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l4
	hr = l4
dv:
	sB = m.G12
	if l3 == sB {
		goto aP
	}
	sC = m.G11
	if l3 == sC {
		goto aP
	}
	sD = m.G5
	if l3 != sD {
		goto dw
	}
aP:
	sE = m.G12
	hu = base.B2i32(l3 == sE)
dx:
	if hu == 0 {
		goto dy
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < hv {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = hv + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
U:
	sF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = Fn2100(m, hr, sF)
	a = m.M
	if S != 0 {
		goto dA
	}
	df = 0
k:
	r = 0
	aL = r
	L = r
	N = r
	aM = r
	O = df
	P = r
	al = f
	bh = 410
	Q = r
	R = r
	aN = r
	aO = r
	aP = r
	aQ = r
	aR = r
	aS = r
	aT = r
	aU = r
	aV = r
	goto c
dr:
	hk = 0
	hl = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if hl < hk {
		df = hk
		goto k
	}
	hm = hl
	goto ds
dt:
	ex = 0
	b0 = m.Env.PyList_New(m, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b0
	if b0 == ex {
		df = ex
		goto k
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b0)))
	if ho < 1073741824 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b0
	dj = b0
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hr = dj
	goto dv
dB:
	*(*int32)(unsafe.Add(a, uint32(b0))) = ho + 1
	bj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	hp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hp {
		dj = bj
		goto V
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hq
	if hq != 0 {
		dj = bj
		goto V
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	dj = bj
	goto V
dw:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if ht < hs {
		df = hs
		goto k
	}
	hu = ht
	goto dx
dy:
	ey = 0
	bk = m.Env.PyList_New(m, ey)
	a = m.M
	if bk == ey {
		df = ey
		goto k
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hw {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = hw + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	hx = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hx {
		goto U
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hy
	if hy != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto U
dA:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hz = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < hz {
		goto aQ
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = hA
	if hA != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
aQ:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hB = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < hB {
		goto aR
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = hC
	if hC != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
aR:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hD
	hE = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[0])))
	eB = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[3])))
	sH = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	cx = m.Env.X_PyDict_GetItem_KnownHash(m, sG, eB, sH)
	a = m.M
	if cx == hD {
		goto dD
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hF {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = hF + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cx
	aW = cx
dF:
	sL = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	sM = m.G21
	if sL == sM {
		goto dG
	}
	hM = -2147483647
	hN = b + 20
	hO = aW
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	sN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = sN
	hP = 0
	an = Fn1802(m, hO, hN, hM, hP)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dl == hP {
		goto W
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hQ {
		goto W
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = hR
	if hR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	eE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hS = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < hS {
		goto aS
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = hT
	if hT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
aS:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hU
	if an != 0 {
		goto dI
	}
	eF = hU
aT:
	s = 0
	aL = s
	L = s
	N = s
	aM = s
	O = eF
	P = s
	al = f
	bh = 411
	Q = s
	R = s
	aN = s
	aO = S
	aP = s
	aQ = s
	aR = s
	aS = s
	aT = s
	aU = s
	aV = s
	goto c
dI:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hV
	hW = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[0])))
	eG = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[4])))
	sP = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	cy = m.Env.X_PyDict_GetItem_KnownHash(m, sO, eG, sP)
	a = m.M
	if cy == hV {
		goto dJ
	}
	hX = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < hX {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = hX + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cy
	dm = cy
dL:
	sT = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	sU = m.G21
	if sT == sU {
		goto dM
	}
	dn = -2147483647
	aX = 0
	do = b + 20
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	sV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h4 = 0
	T = Fn1802(m, sV, do, dn, h4)
	a = m.M
	if aX == h4 {
		goto Y
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < h5 {
		goto Y
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = h6
	if h6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Y:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h7 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < h7 {
		goto aU
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = h8
	if h8 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if T != 0 {
		goto dN
	}
	eO = eM
aV:
	t = 0
	aL = an
	L = t
	N = t
	aM = t
	O = eO
	P = t
	al = f
	bh = 412
	Q = t
	R = t
	aN = t
	aO = S
	aP = t
	aQ = t
	aR = t
	aS = t
	aT = t
	aU = t
	aV = t
	goto c
dD:
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		goto aW
	}
	sI = m.G15
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.Env.PyErr_GivenExceptionMatches(m, hG, sJ)
	a = m.M
	if sK != 0 {
		goto dO
	}
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hH
	eF = hH
	goto aT
aW:
	eC = Fn1813(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eC
	if eC != 0 {
		aW = eC
		goto dF
	}
	eF = 0
	goto aT
dO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
dG:
	eD = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eD
	dk = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < hI {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = hI + 1
dP:
	hJ = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < hJ {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = hJ + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dk
	hK = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hK {
		goto aX
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hL
	if hL != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aX:
	hM = 2
	hN = b + 16
	hO = dk
	goto dH
dN:
	sW = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[5])))
	sX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(sX)+72))
	if ia == 0 {
		goto dR
	}
	sY = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, T, h9)
	a = m.M
	o = sY
dS:
	if o != 0 {
		goto dT
	}
	w = 0
	aL = an
	L = w
	N = w
	aM = w
	O = eM
	P = w
	al = f
	bh = 413
	Q = w
	R = w
	aN = T
	aO = S
	aP = w
	aQ = w
	aR = w
	aS = w
	aT = w
	aU = w
	aV = w
	goto c
dJ:
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY == 0 {
		goto aY
	}
	sQ = m.G15
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	sS = m.Env.PyErr_GivenExceptionMatches(m, hY, sR)
	a = m.M
	if sS != 0 {
		goto dU
	}
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hZ
	eO = hZ
	goto aV
aY:
	eH = Fn1813(m, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eH
	if eH != 0 {
		dm = eH
		goto dL
	}
	eO = 0
	goto aV
dU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
dM:
	b1 = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b1
	eI = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < h0 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = h0 + 1
dV:
	h1 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < h1 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = h1 + 1
dW:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eI
	eK = 2
	eL = b + 16
	h2 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < h2 {
		dn = eK
		aX = b1
		do = eL
		goto X
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = h3
	if h3 != 0 {
		dn = eK
		aX = b1
		do = eL
		goto X
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	dn = eK
	aX = b1
	do = eL
	goto X
dR:
	sZ = m.Env.PyObject_GetAttr(m, T, h9)
	a = m.M
	o = sZ
	goto dS
dT:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ib
	s0 = m.G5
	if o != s0 {
		goto dX
	}
	ic = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ic + 18391
	s1 = m.G4
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	s3 = m.Env.PyErr_Format(m, s2, ic+95018, b)
	a = m.M
	s4 = m.G5
	eT = s4
	eU = ib
aZ:
	z = 0
	aL = an
	L = z
	N = z
	aM = eT
	O = z
	P = z
	al = f
	bh = 414
	Q = eU
	R = z
	aN = T
	aO = S
	aP = z
	aQ = z
	aR = z
	aS = z
	aT = z
	aU = z
	aV = z
	goto c
a0:
	dr = b + 16 | 4
	iq = b + 12
	ds = b + 20
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn
	k = bn
	c = bn
	d = bn
	eV = bn
	eW = bn
	eX = bn
a1:
	U = eV
	ao = eW
	ap = eX
a2:
	bo = 0
	tb = Fn2103(m, bm, io, b+52, b+56, b+60, ip)
	a = m.M
	switch tb + 1 {
	case 0:
		aL = an
		L = bo
		N = bo
		aM = o
		O = bo
		P = bo
		al = f
		bh = 414
		Q = bo
		R = bm
		aN = T
		aO = S
		aP = k
		aQ = c
		aR = d
		aS = bo
		aT = U
		aU = ao
		aV = ap
		goto c
	case 1:
		goto dY
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ap == 0 {
		goto Z
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ir {
		goto Z
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = is
	if is != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Z:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = it
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao == it {
		goto aa
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iu {
		goto aa
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iv
	if iv != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eY
	iw = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[0])))
	eZ = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[6])))
	td = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	cA = m.Env.X_PyDict_GetItem_KnownHash(m, tc, eZ, td)
	a = m.M
	if cA == eY {
		goto dZ
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ix {
		E = cA
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ix + 1
	E = cA
a3:
	th = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[7])))
	ti = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(ti)+72))
	if iB == 0 {
		goto d0
	}
	tj = m.T0[iB].(func(*base.Module, int32, int32) int32)(m, u, iA)
	a = m.M
	aY = tj
d1:
	if aY != 0 {
		goto d2
	}
	e0 = 0
	ei = e0
	ej = e0
	ek = E
	el = 417
	em = e0
ab:
	a6 = ei
	a7 = ej
	a8 = bo
	a9 = ek
	ba = el
	bb = em
	bc = k
	bd = c
	be = d
	bf = 0
	bg = U
d:
	aL = an
	L = a6
	N = a7
	aM = o
	O = a8
	P = a9
	al = f
	bh = ba
	Q = bb
	R = bm
	aN = T
	aO = S
	aP = bc
	aQ = bd
	aR = be
	aS = bf
	aT = bg
	aU = u
	aV = n
	goto c
a4:
	bm = bl
	io = 0
	ip = ij
	goto a0
dX:
	id = *(*int32)(unsafe.Add(a, uint32(o)+4))
	s5 = m.G9
	s6 = m.G1
	if id == s5 {
		goto d3
	}
	ie = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[8])))
	s7 = m.G32
	if id != s7 {
		goto d4
	}
d3:
	ig = m.Env.PyDict_Size(m, o)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(o)))
	if ih <= 1073741823 {
		goto d5
	}
	cz = o
	eR = ig
	eS = 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cz
	if cz != 0 {
		bm = cz
		io = eR
		ip = eS
		goto a0
	}
	eT = o
	eU = 0
	goto aZ
d4:
	if ie == 0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	ij = 0
	bl = m.Env.PyObject_VectorcallMethod(m, ie, b+16, int32(-2147483647), ij)
	a = m.M
	if bl != 0 {
		goto d7
	}
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ik
	eT = o
	eU = ik
	goto aZ
d5:
	ii = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ih + ii
	cz = o
	eR = ig
	eS = ii
	goto a5
l:
	cz = dp
	eR = dq
	eS = 0
	goto a5
d6:
	ta = m.Env.PyObject_GetIter(m, o)
	a = m.M
	dp = ta
	dq = 0
	goto l
d7:
	il = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	s8 = m.G31
	if il == s8 {
		goto a4
	}
	s9 = m.G30
	if il == s9 {
		goto a4
	}
	eP = m.Env.PyObject_GetIter(m, bl)
	a = m.M
	eQ = 0
	im = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < im {
		dp = eP
		dq = eQ
		goto l
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = in
	if in != 0 {
		dp = eP
		dq = eQ
		goto l
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	dp = eP
	dq = eQ
	goto l
a6:
	eh = 0
	ei = eh
	ej = eh
	ek = eh
	el = 415
	em = eh
	goto ab
e:
	a6 = bR
	a7 = bS
	a8 = bT
	a9 = bU
	ba = bV
	bb = bW
	bc = bX
	bd = bY
	be = bZ
	bf = 0
	bg = e
	goto d
b:
	bR = ae
	bS = af
	bT = ag
	bU = 0
	bV = ah
	bW = ai
	bX = k
	bY = aj
	bZ = ak
	goto e
a:
	gY = 0
	ae = gY
	af = gY
	ag = gY
	ah = g
	ai = h
	aj = i
	ak = j
	goto b
a7:
	g = rp
	h = 0
	i = c
	j = d
	goto a
a8:
	ro = 0
	bR = ro
	bS = ro
	bT = rk
	bU = rl
	bV = rm
	bW = rn
	bX = k
	bY = c
	bZ = d
	goto e
ac:
	rk = 0
	rl = gV
	rm = gW
	rn = gX
	goto a8
a9:
	a6 = rc
	a7 = rd
	a8 = re
	a9 = 0
	ba = rf
	bb = rg
	bc = k
	bd = rh
	be = ri
	bf = rj
	bg = e
	goto d
ba:
	rc = q5
	rd = 0
	re = q6
	rf = q7
	rg = q8
	rh = q9
	ri = ra
	rj = rb
	goto a9
bb:
	q4 = 0
	q5 = q1
	q6 = q4
	q7 = q2
	q8 = q4
	q9 = c
	ra = d
	rb = q3
	goto ba
m:
	q5 = 0
	q6 = eb
	q7 = ec
	q8 = ed
	q9 = ee
	ra = ef
	rb = eg
	goto ba
ad:
	gR = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = zT
	zU = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = zU
	zV = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = zV
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	qE = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	zW = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	zX = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	qF = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	qG = 25
	qH = 31
	qI = 2
	qJ = 7
	qK = Fn2126(m, b+16, 5, zW+zX+76, qF<<(uint(qG)%32)>>(uint(qH)%32)+int32(uint32(qF)>>(uint(qI)%32))&qJ|(qE<<(uint(qG)%32)>>(uint(qH)%32)+int32(uint32(qE)>>(uint(qI)%32))&qJ))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qK
	if qK != 0 {
		goto d8
	}
	a6 = ad
	a7 = aK
	a8 = 0
	a9 = b2
	ba = 426
	bb = F
	bc = k
	bd = c
	be = d
	bf = p
	bg = e
	goto d
ae:
	a6 = gJ
	a7 = 0
	a8 = gK
	a9 = gL
	ba = gM
	bb = gN
	bc = k
	bd = gO
	be = gP
	bf = gQ
	bg = e
	goto d
af:
	gI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	zH = m.G20
	if gI != zH {
		goto d9
	}
	qD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qD {
		aK = n
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = qD + 1
	aK = n
	goto ad
bc:
	gJ = 0
	gK = qw
	gL = qx
	gM = qy
	gN = qz
	gO = qA
	gP = qB
	gQ = qC
	goto ae
bd:
	qw = 0
	qx = qs
	qy = qt
	qz = qu
	qA = c
	qB = d
	qC = qv
	goto bc
be:
	g = 434
	h = bC
	i = c
	j = d
	goto a
n:
	bR = d2
	bS = d3
	bT = d4
	bU = 0
	bV = d5
	bW = d6
	bX = k
	bY = c
	bZ = bH
	goto e
ag:
	d2 = gE
	d3 = 0
	d4 = gF
	d5 = gG
	d6 = gH
	goto n
ah:
	qr = 0
	gE = gC
	gF = qr
	gG = gD
	gH = qr
	goto ag
ai:
	gE = gB
	gF = 0
	gG = f7
	gH = a4
	goto ag
bf:
	qq = 0
	d2 = c6
	d3 = qo
	d4 = qq
	d5 = qp
	d6 = qq
	goto n
aj:
	qn = 0
	eb = qn
	ec = gz
	ed = qn
	ee = gA
	ef = l
	eg = aD
	goto m
bg:
	a6 = qi
	a7 = qj
	a8 = qk
	a9 = 0
	ba = ql
	bb = qm
	bc = k
	bd = aa
	be = l
	bf = aD
	bg = e
	goto d
bh:
	d1 = 0
	qi = d1
	qj = d1
	qk = d1
	ql = qh
	qm = d1
	goto bg
bi:
	qi = 0
	qj = bL
	qk = qf
	ql = oo
	qm = qg
	goto bg
ak:
	qe = 0
	qf = qe
	qg = qe
	goto bi
ea:
	qh = 451
	goto bh
bj:
	goto ea
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	k = ce
	c = cf
	d = cg
	eV = e
	eW = u
	eX = n
	goto a1
al:
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
	ce = gw
	cf = gx
	cg = gy
	goto g
eb:
	zh = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[12])))
	zi = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	pl = *(*int32)(unsafe.Add(a, uint32(zi)+72))
	if pl == 0 {
		goto ec
	}
	zj = m.T0[pl].(func(*base.Module, int32, int32) int32)(m, aH, pk)
	a = m.M
	aI = zj
ed:
	if aI != 0 {
		goto ee
	}
	gq = 0
	a6 = gq
	a7 = aH
	a8 = gq
	a9 = K
	ba = pd
	bb = gq
	bc = k
	bd = q
	be = l
	bf = aD
	bg = e
	goto d
bk:
	pj = 0
	qw = pj
	qx = pe
	qy = pf
	qz = pj
	qA = pg
	qB = ph
	qC = pi
	goto bc
ef:
	if d == 0 {
		goto am
	}
	nw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nw {
		goto am
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nx
	if nx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	xU = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[13])))
	xV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nz = *(*int32)(unsafe.Add(a, uint32(xV)+72))
	if nz == 0 {
		goto eg
	}
	xW = m.T0[nz].(func(*base.Module, int32, int32) int32)(m, e, ny)
	a = m.M
	a4 = xW
eh:
	f7 = 446
	if a4 == 0 {
		gC = c4
		gD = f7
		goto ah
	}
	nA = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[0])))
	f8 = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[14])))
	xZ = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	c5 = m.Env.X_PyDict_GetItem_KnownHash(m, xY, f8, xZ)
	a = m.M
	if c5 == 0 {
		goto ei
	}
	nB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < nB {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = nB + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c5
	dW = c5
ek:
	x3 = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[15])))
	x4 = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	nF = *(*int32)(unsafe.Add(a, uint32(x4)+72))
	if nF == 0 {
		goto el
	}
	x5 = m.T0[nF].(func(*base.Module, int32, int32) int32)(m, dW, nE)
	a = m.M
	bK = x5
em:
	if bK == 0 {
		gB = c4
		goto ai
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nG = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < nG {
		goto bl
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = nH
	if nH != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
bl:
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nI
	nJ = m.Env.PyObject_IsInstance(m, a4, bK)
	a = m.M
	if nJ != -1 {
		goto en
	}
	d2 = nI
	d3 = bK
	d4 = 0
	d5 = f7
	d6 = a4
	goto n
f:
	f6 = 0
	ae = bI
	af = f6
	ag = f6
	ah = bJ
	ai = f6
	aj = c
	ak = d
	goto b
an:
	c4 = 0
	bH = m.Env.PyList_New(m, c4)
	a = m.M
	if bH != 0 {
		goto ef
	}
	bI = c4
	bJ = 445
	goto f
eo:
	mT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mT {
		goto bm
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mU
	if mU != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bm:
	w5 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[16])))
	w6 = m.G5
	if cV != w6 {
		goto ep
	}
	w7 = m.G5
	if B != w7 {
		goto o
	}
	cW = 1
p:
	mY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < mY {
		goto bn
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = mZ
	if mZ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bn:
	m0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m0
	if cW == m0 {
		goto an
	}
	xh = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[17])))
	if xi == 0 {
		goto bo
	}
	xj = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[18])))
	xk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(xk)+72))
	if m2 == 0 {
		goto eq
	}
	xl = m.T0[m2].(func(*base.Module, int32, int32) int32)(m, f, m1)
	a = m.M
	I = xl
er:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	fW = 439
	if I == 0 {
		bI = bF
		bJ = fW
		goto f
	}
	xn = m.G12
	if I == xn {
		goto bp
	}
	xo = m.G11
	if I == xo {
		goto bp
	}
	xp = m.G5
	if I != xp {
		goto es
	}
bp:
	xq = m.G12
	m5 = base.B2i32(I == xq)
et:
	m6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < m6 {
		goto bq
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = m7
	if m7 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bq:
	m8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m8
	if m5 != 0 {
		goto bo
	}
	xr = m.G51
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	fX = 0
	Fn1840(m, xs, fX, fX, fX)
	a = m.M
	g = fW
	h = m8
	i = c
	j = d
	goto a
h:
	mS = 0
	ae = cS
	af = mS
	ag = mS
	ah = cT
	ai = cU
	aj = c
	ak = d
	goto b
br:
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lr
	ls = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[0])))
	fy = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[19])))
	v7 = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	dK = m.Env.X_PyDict_GetItem_KnownHash(m, v6, fy, v7)
	a = m.M
	if dK == lr {
		goto eu
	}
	lt = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < lt {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = lt + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dK
ew:
	wb = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[18])))
	wc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(wc)+72))
	if ly == 0 {
		goto ex
	}
	wd = m.T0[ly].(func(*base.Module, int32, int32) int32)(m, f, lx)
	a = m.M
	b8 = wd
ey:
	fz = 433
	if b8 == 0 {
		g = fz
		h = a0
		i = c
		j = d
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wf = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	wg = m.G21
	if wf == wg {
		goto ez
	}
	a2 = 0
	dL = ds
	dM = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	wh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lD = 0
	X = Fn1802(m, wh, dL, dM, lD)
	a = m.M
	if a2 == lD {
		goto ap
	}
	lE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lE {
		goto ap
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lF
	if lF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	lG = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < lG {
		goto bs
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = lH
	if lH != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bs:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lI = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < lI {
		goto bt
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = lJ
	if lJ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
bt:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bC
	if X == bC {
		g = fz
		h = bC
		i = c
		j = d
		goto a
	}
	wi = m.G12
	if X == wi {
		goto bu
	}
	wj = m.G11
	if X == wj {
		goto bu
	}
	wk = m.G5
	if X != wk {
		goto eA
	}
bu:
	wl = m.G12
	lN = base.B2i32(X == wl)
eB:
	lO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lO {
		goto bv
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lP
	if lP != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bv:
	if lN != 0 {
		goto eC
	}
	lQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lQ
	lR = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[0])))
	fG = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[20])))
	wn = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, wm, fG, wn)
	a = m.M
	if cM == lQ {
		goto eD
	}
	lS = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < lS {
		Y = cM
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = lS + 1
	Y = cM
bw:
	wr = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[18])))
	ws = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(ws)+72))
	if lW == 0 {
		goto eE
	}
	wt = m.T0[lW].(func(*base.Module, int32, int32) int32)(m, f, lV)
	a = m.M
	dN = wt
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dN
	fH = 434
	if dN == 0 {
		gV = Y
		gW = fH
		gX = bC
		goto ac
	}
	wv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ww = m.G21
	if wv == ww {
		goto eG
	}
	bD = Y
	dO = -2147483647
	dP = ds
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dN
	wx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = wx
	l9 = 0
	Z = Fn1802(m, bD, dP, dO, l9)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dQ == l9 {
		goto ar
	}
	ma = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < ma {
		goto ar
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = mb
	if mb != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mc = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < mc {
		goto bx
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = md
	if md != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	me = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < me {
		goto by
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = mf
	if mf != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
by:
	if Z == 0 {
		g = fH
		h = bC
		i = c
		j = d
		goto a
	}
	wy = m.G12
	if Z == wy {
		goto bz
	}
	wz = m.G11
	if Z == wz {
		goto bz
	}
	wA = m.G5
	if Z != wA {
		goto eH
	}
bz:
	wB = m.G12
	mj = base.B2i32(Z == wB)
eI:
	mk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mk {
		goto bA
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ml
	if ml != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bA:
	if mj == 0 {
		goto an
	}
eC:
	mm = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[0])))
	fM = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[21])))
	wD = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	cO = m.Env.X_PyDict_GetItem_KnownHash(m, wC, fM, wD)
	a = m.M
	if cO == 0 {
		goto eJ
	}
	mn = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < mn {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = mn + 1
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cO
	a3 = cO
eL:
	wH = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	wI = m.G21
	if wH == wI {
		goto eM
	}
	mu = a3
	mv = -2147483648
	bE = 0
	mw = ds
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE
	wJ = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cP
	if cP == 0 {
		mG = bE
		goto eO
	}
	mx = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < mx {
		my = cP
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = mx + 1
	wK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	my = wK
eP:
	A = m.Env.PyObject_Vectorcall(m, mu, mw, mv, my)
	a = m.M
	if bE == 0 {
		goto as
	}
	mz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < mz {
		goto as
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = mA
	if mA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
as:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mB = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < mB {
		goto bB
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = mC
	if mC != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mD = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < mD {
		goto bC
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = mE
	if mE != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
bC:
	mF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mF
	if A != 0 {
		goto eQ
	}
	mG = mF
eO:
	mH = 0
	rk = mH
	rl = mG
	rm = 436
	rn = mH
	goto a8
bD:
	lp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lp {
		goto bE
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lq
	if lq != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bE:
	if lo != 0 {
		goto br
	}
	dJ = 0
	v4 = m.G51
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	Fn1840(m, v5, dJ, dJ, dJ)
	a = m.M
	g = dx
	h = dJ
	i = c
	j = d
	goto a
at:
	g = 464
	h = fx
	i = c
	j = d
	goto a
bF:
	g = 470
	h = ff
	i = c
	j = d
	goto a
bG:
	v0 = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[23])))
	cL = m.Env.PyUnicode_Concat(m, v1, lj)
	a = m.M
	if cL == 0 {
		goto bF
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lk = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < lk {
		goto bH
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = ll
	if ll != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
bH:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7
	v2 = m.G51
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	Fn1840(m, v3, cL, b7, b7)
	a = m.M
	lm = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lm {
		g = dB
		h = b7
		i = c
		j = d
		goto a
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ln
	if ln != 0 {
		g = dB
		h = b7
		i = c
		j = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	g = dB
	h = b7
	i = c
	j = d
	goto a
q:
	li = 0
	ae = li
	af = dG
	ag = li
	ah = dH
	ai = dI
	aj = c
	ak = d
	goto b
eR:
	if kc == 0 {
		goto bI
	}
	va = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[24])))
	vb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(vb)+72))
	if kj == 0 {
		goto eS
	}
	vc = m.T0[kj].(func(*base.Module, int32, int32) int32)(m, e, ki)
	a = m.M
	b4 = vc
eT:
	kk = 473
	if b4 == 0 {
		rp = kk
		goto a7
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < kl {
		goto bJ
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = km
	if km != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bJ:
	ve = m.G5
	if b4 != ve {
		goto bI
	}
	dC = 0
	vf = m.G51
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	Fn1840(m, vg, dC, dC, dC)
	a = m.M
	g = kk
	h = dC
	i = c
	j = d
	goto a
eU:
	u6 = m.G1
	cH = m.Env.PyObject_Repr(m, n)
	a = m.M
	if cH != 0 {
		goto eV
	}
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kh
	g = 470
	h = kh
	i = c
	j = d
	goto a
bK:
	up = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[13])))
	uq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(uq)+72))
	if ju == 0 {
		goto eW
	}
	ur = m.T0[ju].(func(*base.Module, int32, int32) int32)(m, e, jt)
	a = m.M
	bu = ur
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bu
	a0 = 0
	if bu != 0 {
		goto eY
	}
	g = 429
	h = a0
	i = c
	j = d
	goto a
r:
	tG = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[13])))
	tH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(tH)+72))
	if i9 == 0 {
		goto eZ
	}
	tI = m.T0[i9].(func(*base.Module, int32, int32) int32)(m, e, i8)
	a = m.M
	br = tI
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	bs = 0
	cD = 422
	if br == bs {
		g = cD
		h = bs
		i = c
		j = d
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ja {
		goto bL
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jb
	if jb != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	tK = m.G5
	if br == tK {
		goto e1
	}
	tL = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[13])))
	tM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(tM)+72))
	if jd == 0 {
		goto e2
	}
	tN = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, e, jc)
	a = m.M
	ar = tN
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	if ar == 0 {
		g = cD
		h = bs
		i = c
		j = d
		goto a
	}
	tP = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[25])))
	tQ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(tQ)+72))
	if jf == 0 {
		goto e4
	}
	tR = m.T0[jf].(func(*base.Module, int32, int32) int32)(m, ar, je)
	a = m.M
	x = tR
e5:
	if x == 0 {
		g = cD
		h = bs
		i = c
		j = d
		goto a
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jg {
		goto bM
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jh
	if jh != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	tT = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[26])))
	tU = m.G5
	if cE != tU {
		goto e6
	}
	tV = m.G5
	if x != tV {
		goto s
	}
	cF = 0
t:
	jl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jl {
		goto bN
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jm
	if jm != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bN:
	if cF == 0 {
		goto bK
	}
e1:
	t5 = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[27])))
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t6 = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(t6)+72))
	if jo == 0 {
		goto e7
	}
	t7 = m.T0[jo].(func(*base.Module, int32, int32) int32)(m, fa, jn)
	a = m.M
	bt = t7
e8:
	jp = 424
	if bt == 0 {
		g = jp
		h = bs
		i = c
		j = d
		goto a
	}
	t9 = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[27])))
	p = Fn2104(m, l1, ua, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	if p == 0 {
		gV = bt
		gW = jp
		gX = bs
		goto ac
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jq {
		goto bO
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jr
	if jr != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bO:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	fb = 425
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[28])))
	F = Fn1801(m, uc)
	a = m.M
	if F == b2 {
		pe = b2
		pf = fb
		pg = c
		ph = d
		pi = p
		goto bk
	}
	fc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ud = m.G20
	if fc != ud {
		goto e9
	}
	js = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < js {
		ad = p
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = js + 1
	ad = p
	goto af
bP:
	if i7 == 0 {
		goto bK
	}
	goto r
u:
	i3 = 421
	aq = m.Env.PyObject_RichCompare(m, l6, cC, int32(2))
	a = m.M
	if aq == 0 {
		rp = i3
		goto a7
	}
	tB = m.G12
	if aq == tB {
		goto bQ
	}
	tC = m.G11
	if aq == tC {
		goto bQ
	}
	tD = m.G5
	if aq != tD {
		goto fa
	}
bQ:
	tE = m.G12
	e6 = base.B2i32(aq == tE)
fb:
	i4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < i4 {
		goto bR
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = i5
	if i5 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bR:
	i6 = 0
	if e6 < i6 {
		bI = i6
		bJ = i3
		goto f
	}
	i7 = e6
	goto bP
dY:
	iZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iZ {
		goto bS
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = i0
	if i0 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bS:
	i1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if i1 <= 1073741823 {
		goto fc
	}
	ci = an
	cj = o
	g1 = f
	ck = T
	cl = S
	cm = k
	cn = c
	co = d
	cp = 0
	cq = U
	cr = ao
	cs = ap
	goto aK
dZ:
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy == 0 {
		goto fd
	}
	te = m.G15
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	tg = m.Env.PyErr_GivenExceptionMatches(m, iy, tf)
	a = m.M
	if tg == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fd:
	iz = Fn1813(m, eZ)
	a = m.M
	if iz == 0 {
		goto a6
	}
	E = iz
	goto a3
d0:
	tk = m.Env.PyObject_GetAttr(m, u, iA)
	a = m.M
	aY = tk
	goto d1
d2:
	tl = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[29])))
	tm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(tm)+72))
	if iD == 0 {
		goto fe
	}
	tn = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, u, iC)
	a = m.M
	bp = tn
ff:
	if bp != 0 {
		goto fg
	}
	iE = 0
	ei = iE
	ej = aY
	ek = E
	el = 418
	em = iE
	goto ab
fe:
	to = m.Env.PyObject_GetAttr(m, u, iC)
	a = m.M
	bp = to
	goto ff
fg:
	tp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	tq = m.G21
	if tp == tq {
		goto fh
	}
	aZ = E
	dt = -2147483648
	du = dr
au:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	tr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = tr
	ts = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[30])))
	if bq != 0 {
		goto fi
	}
	iU = bp
	iV = aY
	iW = aZ
fj:
	ei = iU
	ej = iV
	ek = iW
	el = 415
	em = 0
	goto ab
fh:
	e1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e1
	cB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < iF {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = iF + 1
fk:
	iG = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iG {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = iG + 1
fl:
	e2 = 1
	e3 = b + 16
	iH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iH {
		aZ = cB
		dt = e2
		du = e3
		goto au
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iI
	if iI != 0 {
		aZ = cB
		dt = e2
		du = e3
		goto au
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aZ = cB
	dt = e2
	du = e3
	goto au
fm:
	if U == 0 {
		goto av
	}
	iX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iX {
		goto av
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iY
	if iY != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	tu = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[26])))
	tv = m.G5
	if cC != tv {
		goto fn
	}
	tw = m.G5
	if l6 != tw {
		goto u
	}
	goto r
fi:
	iJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iJ {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = iJ + 1
fo:
	tt = m.Env.PyObject_Vectorcall(m, aZ, du, dt, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = tt
	dv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dv == 0 {
		goto aw
	}
	iK = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < iK {
		goto aw
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = iL
	if iL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	iM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iM {
		goto bT
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iN
	if iN != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bT:
	iO = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iO {
		goto bU
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = iP
	if iP != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bU:
	iQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iQ {
		goto bV
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = iR
	if iR != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bV:
	iS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iS {
		goto bW
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iT
	if iT != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bW:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if e != 0 {
		goto fm
	}
	e4 = 0
	iU = e4
	iV = e4
	iW = e4
	goto fj
fn:
	e5 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	tx = m.G33
	if e5 == tx {
		goto u
	}
	ty = m.G34
	if e5 != ty {
		goto fp
	}
	if l6 == cC {
		goto r
	}
	goto u
fp:
	tz = m.G20
	if e5 != tz {
		goto u
	}
	if l6 == cC {
		goto r
	}
	tA = m.Env.PyUnicode_Equal(m, l6, cC)
	a = m.M
	i7 = base.B2i32(tA != 0)
	goto bP
fc:
	i2 = i1 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = i2
	rO = an
	rP = f
	rQ = o
	gZ = i2
	g0 = f
	rR = T
	rS = S
	rT = k
	rU = c
	rV = d
	rW = 0
	rX = U
	rY = ao
	rZ = ap
	goto aL
fa:
	tF = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	e6 = tF
	goto fb
eZ:
	tJ = m.Env.PyObject_GetAttr(m, e, i8)
	a = m.M
	br = tJ
	goto e0
e2:
	tO = m.Env.PyObject_GetAttr(m, e, jc)
	a = m.M
	ar = tO
	goto e3
e4:
	tS = m.Env.PyObject_GetAttr(m, ar, je)
	a = m.M
	x = tS
	goto e5
fq:
	t4 = m.Env.PyUnicode_Equal(m, x, cE)
	a = m.M
	cF = base.B2i32(t4 == 0)
	goto t
s:
	as = m.Env.PyObject_RichCompare(m, x, cE, int32(3))
	a = m.M
	if as == 0 {
		gV = x
		gW = cD
		gX = bs
		goto ac
	}
	tZ = m.G12
	if as == tZ {
		goto bX
	}
	t0 = m.G11
	if as == t0 {
		goto bX
	}
	t1 = m.G5
	if as != t1 {
		goto fr
	}
bX:
	t2 = m.G12
	e8 = base.B2i32(as == t2)
fs:
	ji = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ji {
		goto bY
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jj
	if jj != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bY:
	jk = 0
	if jk <= e8 {
		cF = e8
		goto t
	}
	e9 = 0
	bR = jk
	bS = e9
	bT = e9
	bU = x
	bV = cD
	bW = e9
	bX = k
	bY = c
	bZ = d
	goto e
e6:
	e7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tW = m.G33
	if e7 == tW {
		goto s
	}
	tX = m.G34
	if e7 != tX {
		goto ft
	}
	if x != cE {
		goto s
	}
	cF = 0
	goto t
ft:
	tY = m.G20
	if e7 != tY {
		goto s
	}
	if x != cE {
		goto fq
	}
	cF = 0
	goto t
fr:
	t3 = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	e8 = t3
	goto fs
e7:
	t8 = m.Env.PyObject_GetAttr(m, fa, jn)
	a = m.M
	bt = t8
	goto e8
e9:
	ue = m.G34
	if fc != ue {
		goto fu
	}
	uf = m.G34
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+44))
	uh = m.T0[ug].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	dw = uh
bZ:
	if dw != 0 {
		ad = dw
		goto af
	}
	qs = b2
	qt = 426
	qu = F
	qv = p
	goto bd
fu:
	ui = m.G33
	if fc == ui {
		uj = m.G33
		uk = *(*int32)(unsafe.Add(a, uint32(uj)+44))
		ul = m.T0[uk].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		dw = ul
		goto bZ
	}
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[31])))
	uo = m.Env.PyObject_Format(m, p, un)
	a = m.M
	dw = uo
	goto bZ
eW:
	us = m.Env.PyObject_GetAttr(m, e, jt)
	a = m.M
	bu = us
	goto eX
eY:
	jv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jv {
		goto b0
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jw
	if jw != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
b0:
	ut = m.G5
	if bu == ut {
		goto fv
	}
	uu = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[17])))
	if uv == 0 {
		goto br
	}
	uw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[13])))
	ux = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(ux)+72))
	if jy == 0 {
		goto fw
	}
	uy = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, e, jx)
	a = m.M
	at = uy
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	dx = 430
	if at == 0 {
		g = dx
		h = a0
		i = c
		j = d
		goto a
	}
	uA = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[32])))
	uB = *(*int32)(unsafe.Add(a, uint32(at)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(uB)+72))
	if jA == 0 {
		goto fy
	}
	uC = m.T0[jA].(func(*base.Module, int32, int32) int32)(m, at, jz)
	a = m.M
	G = uC
fz:
	if G == 0 {
		g = dx
		h = a0
		i = c
		j = d
		goto a
	}
	jB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jB {
		goto b1
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jC
	if jC != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	uE = m.G12
	if G == uE {
		goto b2
	}
	uF = m.G11
	if G == uF {
		goto b2
	}
	uG = m.G5
	if G != uG {
		goto fA
	}
b2:
	uH = m.G12
	lo = base.B2i32(G == uH)
	goto bD
fv:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jG
	jH = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[0])))
	fd = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[33])))
	uJ = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	cG = m.Env.X_PyDict_GetItem_KnownHash(m, uI, fd, uJ)
	a = m.M
	if cG == jG {
		goto fB
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jI {
		V = cG
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = jI + 1
	V = cG
b3:
	uN = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[34])))
	uO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(uO)+72))
	if jM == 0 {
		goto fC
	}
	uP = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, e, jL)
	a = m.M
	bv = uP
fD:
	if bv != 0 {
		goto fE
	}
	dG = V
	dH = 466
	dI = a0
	goto q
fw:
	uz = m.Env.PyObject_GetAttr(m, e, jx)
	a = m.M
	at = uz
	goto fx
fy:
	uD = m.Env.PyObject_GetAttr(m, at, jz)
	a = m.M
	G = uD
	goto fz
fA:
	jD = 0
	jE = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if jD <= jE {
		lo = jE
		goto bD
	}
	jF = 0
	ae = jD
	af = jF
	ag = jF
	ah = dx
	ai = G
	aj = c
	ak = d
	goto b
fB:
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ == 0 {
		goto fF
	}
	uK = m.G15
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	uM = m.Env.PyErr_GivenExceptionMatches(m, jJ, uL)
	a = m.M
	if uM == 0 {
		fx = a0
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fF:
	jK = Fn1813(m, fd)
	a = m.M
	if jK == 0 {
		fx = a0
		goto at
	}
	V = jK
	goto b3
fC:
	uQ = m.Env.PyObject_GetAttr(m, e, jL)
	a = m.M
	bv = uQ
	goto fD
fE:
	uR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	uS = m.G21
	if uR == uS {
		goto fG
	}
	b3 = V
	jR = -2147483648
	jS = 0
	jT = dr
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jS
	uT = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[35])))
	if bw != 0 {
		goto fI
	}
	j4 = b3
	j5 = bv
fJ:
	j6 = 0
	ae = j6
	af = j4
	ag = j5
	ah = 464
	ai = j6
	aj = c
	ak = d
	goto b
fG:
	dy = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dy
	fe = *(*int32)(unsafe.Add(a, uint32(V)+8))
	jN = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < jN {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = jN + 1
fK:
	jO = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < jO {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = jO + 1
fL:
	jP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jP {
		goto b4
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jQ
	if jQ != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
b4:
	b3 = fe
	jR = 1
	jS = dy
	jT = b + 16
	goto fH
fM:
	uV = m.G12
	if bx == uV {
		goto b5
	}
	uW = m.G11
	if bx == uW {
		goto b5
	}
	uX = m.G5
	if bx != uX {
		goto fN
	}
b5:
	uY = m.G12
	j9 = base.B2i32(bx != uY)
	dA = bx
fO:
	ka = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < ka {
		goto b6
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = kb
	if kb != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	u0 = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[17])))
	if j9 != 0 {
		goto eR
	}
	if kc == 0 {
		U = e
		ao = u
		ap = n
		goto a2
	}
	u1 = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[24])))
	u2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(u2)+72))
	if ke == 0 {
		goto fP
	}
	u3 = m.T0[ke].(func(*base.Module, int32, int32) int32)(m, e, kd)
	a = m.M
	by = u3
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = by
	ff = 0
	dB = 469
	if by == ff {
		g = dB
		h = ff
		i = c
		j = d
		goto a
	}
	kf = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kf {
		goto b7
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = kg
	if kg != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	u5 = m.G5
	if by == u5 {
		U = e
		ao = u
		ap = n
		goto a2
	}
	goto eU
fI:
	jU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jU {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = jU + 1
fR:
	uU = m.Env.PyObject_Vectorcall(m, b3, jT, jR, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uU
	dz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dz == 0 {
		goto ax
	}
	jV = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < jV {
		goto ax
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = jW
	if jW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	jX = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jX {
		goto b8
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jY
	if jY != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
b8:
	jZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jZ {
		goto b9
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = j0
	if j0 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
b9:
	j1 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < j1 {
		goto ca
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = j2
	if j2 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ca:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bx != 0 {
		goto fM
	}
	j3 = 0
	j4 = j3
	j5 = j3
	goto fJ
fN:
	j7 = 0
	j8 = m.Env.PyObject_IsTrue(m, bx)
	a = m.M
	if j8 < j7 {
		fx = j7
		goto at
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j9 = base.B2i32(j8 == 0)
	dA = uZ
	goto fO
fP:
	u4 = m.Env.PyObject_GetAttr(m, e, kd)
	a = m.M
	by = u4
	goto fQ
eV:
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[31])))
	u8 = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	u9 = m.G20
	if u8 == u9 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = cH
		lj = cH
		goto bG
	}
	fg = Fn2125(m, cH, u7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fg
	if fg != 0 {
		lj = fg
		goto bG
	}
	goto bF
bI:
	vh = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[24])))
	vi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(vi)+72))
	if ko == 0 {
		goto fS
	}
	vj = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, e, kn)
	a = m.M
	au = vj
fT:
	H = 0
	b5 = 474
	if au == H {
		g = b5
		h = H
		i = c
		j = d
		goto a
	}
	vl = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[36])))
	vm = *(*int32)(unsafe.Add(a, uint32(au)+4))
	kq = *(*int32)(unsafe.Add(a, uint32(vm)+72))
	if kq == 0 {
		goto fU
	}
	vn = m.T0[kq].(func(*base.Module, int32, int32) int32)(m, au, kp)
	a = m.M
	fh = vn
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fh
	if fh == 0 {
		dG = au
		dH = b5
		dI = H
		goto q
	}
	kr = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < kr {
		goto cb
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ks
	if ks != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cb:
	kt = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[0])))
	fi = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[14])))
	vq = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	cI = m.Env.X_PyDict_GetItem_KnownHash(m, vp, fi, vq)
	a = m.M
	if cI == 0 {
		goto fW
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ku {
		av = cI
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ku + 1
	av = cI
cc:
	vu = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[37])))
	vv = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(vv)+72))
	if ky == 0 {
		goto fX
	}
	vw = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, av, kx)
	a = m.M
	bz = vw
fY:
	if bz == 0 {
		dG = av
		dH = b5
		dI = H
		goto q
	}
	kz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kz {
		goto cd
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kA
	if kA != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cd:
	vy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kB = m.Env.PyObject_IsInstance(m, vy, bz)
	a = m.M
	if kB == -1 {
		cS = bz
		cT = b5
		cU = H
		goto h
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kC = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < kC {
		goto ce
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = kD
	if kD != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	kE = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kE {
		goto cf
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = kF
	if kF != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cf:
	if kB == 0 {
		goto fZ
	}
	vz = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[38])))
	vA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(vA)+72))
	if kH == 0 {
		goto f0
	}
	vB = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, f, kG)
	a = m.M
	v = vB
f1:
	fk = 475
	if v == 0 {
		g = fk
		h = H
		i = c
		j = d
		goto a
	}
	vD = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[24])))
	vE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(vE)+72))
	if kJ == 0 {
		goto f2
	}
	vF = m.T0[kJ].(func(*base.Module, int32, int32) int32)(m, e, kI)
	a = m.M
	a1 = vF
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	if a1 == 0 {
		cS = v
		cT = fk
		cU = H
		goto h
	}
	vH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	vI = m.G30
	if vH != vI {
		goto f4
	}
	kK = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if kK <= dD {
		goto cg
	}
	if dD <= kK>>1 {
		goto cg
	}
	kL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kL {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = kL + 1
f5:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dD + 1
	vJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(vJ+dD<<2))) = a1
v:
	kR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kR {
		goto ch
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kS
	if kS != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ch:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kT = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < kT {
		ce = k
		cf = c
		cg = d
		goto g
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = kU
	if kU == 0 {
		gv = fl
		gw = k
		gx = c
		gy = d
		goto al
	}
	ce = k
	cf = c
	cg = d
	goto g
eS:
	vd = m.Env.PyObject_GetAttr(m, e, ki)
	a = m.M
	b4 = vd
	goto eT
fS:
	vk = m.Env.PyObject_GetAttr(m, e, kn)
	a = m.M
	au = vk
	goto fT
fU:
	vo = m.Env.PyObject_GetAttr(m, au, kp)
	a = m.M
	fh = vo
	goto fV
fW:
	kv = m.Env.PyErr_Occurred(m)
	a = m.M
	if kv == 0 {
		goto f6
	}
	vr = m.G15
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	vt = m.Env.PyErr_GivenExceptionMatches(m, kv, vs)
	a = m.M
	if vt == 0 {
		g = b5
		h = H
		i = c
		j = d
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f6:
	kw = Fn1813(m, fi)
	a = m.M
	if kw == 0 {
		g = b5
		h = H
		i = c
		j = d
		goto a
	}
	av = kw
	goto cc
fX:
	vx = m.Env.PyObject_GetAttr(m, av, kx)
	a = m.M
	bz = vx
	goto fY
ci:
	g = 477
	h = H
	i = c
	j = d
	goto a
f7:
	lg = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < lg {
		ce = k
		cf = c
		cg = d
		goto g
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = lh
	if lh != 0 {
		ce = k
		cf = c
		cg = d
		goto g
	}
	gv = dF
	gw = k
	gx = c
	gy = d
	goto al
ay:
	ae = fs
	af = ft
	ag = fu
	ah = fv
	ai = 0
	aj = c
	ak = d
	goto b
fZ:
	kV = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[0])))
	fm = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[39])))
	vO = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	cJ = m.Env.X_PyDict_GetItem_KnownHash(m, vN, fm, vO)
	a = m.M
	if cJ == 0 {
		goto f8
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kW {
		W = cJ
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kW + 1
	W = cJ
cj:
	vS = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[24])))
	vT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(vT)+72))
	if k0 == 0 {
		goto f9
	}
	vU = m.T0[k0].(func(*base.Module, int32, int32) int32)(m, e, kZ)
	a = m.M
	bA = vU
ga:
	fn = 477
	if bA == 0 {
		dG = W
		dH = fn
		dI = H
		goto q
	}
	vW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	vX = m.G21
	if vW == vX {
		goto gb
	}
	bB = 0
	b6 = W
	k5 = -2147483648
	k6 = ds
gc:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bB
	vY = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cK
	if cK != 0 {
		goto gd
	}
	fs = bB
	ft = b6
	fu = bA
	fv = fn
	goto ay
f0:
	vC = m.Env.PyObject_GetAttr(m, f, kG)
	a = m.M
	v = vC
	goto f1
f2:
	vG = m.Env.PyObject_GetAttr(m, e, kI)
	a = m.M
	a1 = vG
	goto f3
ge:
	kP = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < kP {
		goto v
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = kQ
	if kQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	goto v
ck:
	fs = v
	ft = kO
	fu = 0
	fv = fk
	goto ay
f4:
	vL = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	kN = 0
	dE = m.Env.PyObject_VectorcallMethod(m, vM, b+16, int32(-2147483646), kN)
	a = m.M
	if dE != 0 {
		goto ge
	}
	kO = kN
	goto ck
cg:
	kM = 0
	vK = m.Env.PyList_Append(m, v, a1)
	a = m.M
	if vK < kM {
		kO = kM
		goto ck
	}
	goto v
f8:
	kX = m.Env.PyErr_Occurred(m)
	a = m.M
	if kX == 0 {
		goto gf
	}
	vP = m.G15
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	vR = m.Env.PyErr_GivenExceptionMatches(m, kX, vQ)
	a = m.M
	if vR == 0 {
		goto ci
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gf:
	kY = Fn1813(m, fm)
	a = m.M
	if kY == 0 {
		goto ci
	}
	W = kY
	goto cj
f9:
	vV = m.Env.PyObject_GetAttr(m, e, kZ)
	a = m.M
	bA = vV
	goto ga
gb:
	fo = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(W)+12))
	k1 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < k1 {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = k1 + 1
gg:
	k2 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < k2 {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = k2 + 1
gh:
	k3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < k3 {
		goto cl
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = k4
	if k4 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cl:
	bB = fp
	b6 = fo
	k5 = 1
	k6 = b + 16
	goto gc
gd:
	k7 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < k7 {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = k7 + 1
gi:
	vZ = m.Env.PyObject_Vectorcall(m, b6, k6, k5, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vZ
	if bB == 0 {
		goto az
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < k8 {
		goto az
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = k9
	if k9 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
az:
	la = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < la {
		goto cm
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = lb
	if lb != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cm:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lc = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < lc {
		goto cn
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = ld
	if ld != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	le = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < le {
		goto co
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = lf
	if lf != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
co:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dF != 0 {
		goto f7
	}
	fr = 0
	fs = fr
	ft = fr
	fu = fr
	fv = fn
	goto ay
eu:
	lu = m.Env.PyErr_Occurred(m)
	a = m.M
	if lu == 0 {
		goto cp
	}
	v8 = m.G15
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	wa = m.Env.PyErr_GivenExceptionMatches(m, lu, v9)
	a = m.M
	if wa != 0 {
		goto gj
	}
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lv
	g = 433
	h = lv
	i = c
	j = d
	goto a
cp:
	lw = Fn1813(m, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lw
	if lw != 0 {
		goto ew
	}
	g = 433
	h = a0
	i = c
	j = d
	goto a
gj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cp
ex:
	we = m.Env.PyObject_GetAttr(m, f, lx)
	a = m.M
	b8 = we
	goto ey
ez:
	b9 = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b9
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < lz {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = lz + 1
gk:
	lA = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < lA {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = lA + 1
gl:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fB
	fD = 2
	fE = b + 16
	lB = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < lB {
		a2 = b9
		dL = fE
		dM = fD
		goto ao
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = lC
	if lC != 0 {
		a2 = b9
		dL = fE
		dM = fD
		goto ao
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
	a2 = b9
	dL = fE
	dM = fD
	goto ao
eA:
	lK = 0
	lL = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if lK <= lL {
		lN = lL
		goto eB
	}
	lM = 0
	ae = lK
	af = lM
	ag = lM
	ah = fz
	ai = X
	aj = c
	ak = d
	goto b
eD:
	lT = m.Env.PyErr_Occurred(m)
	a = m.M
	if lT == 0 {
		goto gm
	}
	wo = m.G15
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	wq = m.Env.PyErr_GivenExceptionMatches(m, lT, wp)
	a = m.M
	if wq == 0 {
		goto be
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gm:
	lU = Fn1813(m, fG)
	a = m.M
	if lU == 0 {
		goto be
	}
	Y = lU
	goto bw
eE:
	wu = m.Env.PyObject_GetAttr(m, f, lV)
	a = m.M
	dN = wu
	goto eF
eG:
	fI = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fI
	cN = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	lX = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < lX {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = lX + 1
gn:
	lY = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lY {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = lY + 1
gp:
	fJ = 2
	fK = b + 16
	lZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lZ {
		bD = cN
		dO = fJ
		dP = fK
		goto aq
	}
	l8 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = l8
	if l8 != 0 {
		bD = cN
		dO = fJ
		dP = fK
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	bD = cN
	dO = fJ
	dP = fK
	goto aq
eH:
	mg = 0
	mh = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if mg <= mh {
		mj = mh
		goto eI
	}
	mi = 0
	ae = mg
	af = mi
	ag = mi
	ah = fH
	ai = Z
	aj = c
	ak = d
	goto b
eJ:
	mo = m.Env.PyErr_Occurred(m)
	a = m.M
	if mo == 0 {
		goto cq
	}
	wE = m.G15
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	wG = m.Env.PyErr_GivenExceptionMatches(m, mo, wF)
	a = m.M
	if wG != 0 {
		goto gq
	}
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mp
	g = 436
	h = mp
	i = c
	j = d
	goto a
cq:
	fN = Fn1813(m, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fN
	if fN != 0 {
		a3 = fN
		goto eL
	}
	g = 436
	h = bC
	i = c
	j = d
	goto a
gq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cq
eM:
	dR = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	mq = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < mq {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = mq + 1
gr:
	mr = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < mr {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = mr + 1
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dR
	ms = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ms {
		goto cr
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = mt
	if mt != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cr:
	mu = dR
	mv = 1
	bE = fO
	mw = b + 16
	goto eN
eQ:
	wL = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[42])))
	wM = m.G5
	if cQ != wM {
		goto gt
	}
	wN = m.G5
	if A != wN {
		goto w
	}
	cR = 1
x:
	mM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < mM {
		goto cs
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = mN
	if mN != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cs:
	if cR == 0 {
		goto an
	}
	wX = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[13])))
	wY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mP = *(*int32)(unsafe.Add(a, uint32(wY)+72))
	if mP == 0 {
		goto gu
	}
	wZ = m.T0[mP].(func(*base.Module, int32, int32) int32)(m, e, mO)
	a = m.M
	ax = wZ
gv:
	bF = 0
	dS = 437
	if ax == bF {
		bI = bF
		bJ = dS
		goto f
	}
	w1 = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[25])))
	w2 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(w2)+72))
	if mR == 0 {
		goto gw
	}
	w3 = m.T0[mR].(func(*base.Module, int32, int32) int32)(m, ax, mQ)
	a = m.M
	B = w3
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	if B != 0 {
		goto eo
	}
	cS = bF
	cT = dS
	cU = ax
	goto h
gy:
	wW = m.Env.PyUnicode_Equal(m, A, cQ)
	a = m.M
	cR = base.B2i32(wW != 0)
	goto x
w:
	mI = 436
	aw = m.Env.PyObject_RichCompare(m, A, cQ, int32(2))
	a = m.M
	if aw != 0 {
		goto gz
	}
	cS = 0
	cT = mI
	cU = A
	goto h
gt:
	fR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	wO = m.G33
	if fR == wO {
		goto w
	}
	wP = m.G34
	if fR != wP {
		goto gA
	}
	if A != cQ {
		goto w
	}
	cR = 1
	goto x
gA:
	wQ = m.G20
	if fR != wQ {
		goto w
	}
	if A != cQ {
		goto gy
	}
	cR = 1
	goto x
gz:
	wR = m.G12
	if aw == wR {
		goto ct
	}
	wS = m.G11
	if aw == wS {
		goto ct
	}
	wT = m.G5
	if aw != wT {
		goto gB
	}
ct:
	wU = m.G12
	fS = base.B2i32(aw == wU)
gC:
	mJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < mJ {
		goto cu
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = mK
	if mK != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cu:
	mL = 0
	if mL <= fS {
		cR = fS
		goto x
	}
	cS = mL
	cT = mI
	cU = A
	goto h
gB:
	wV = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	fS = wV
	goto gC
gu:
	w0 = m.Env.PyObject_GetAttr(m, e, mO)
	a = m.M
	ax = w0
	goto gv
gw:
	w4 = m.Env.PyObject_GetAttr(m, ax, mQ)
	a = m.M
	B = w4
	goto gx
gD:
	xg = m.Env.PyUnicode_Equal(m, B, cV)
	a = m.M
	cW = base.B2i32(xg != 0)
	goto p
o:
	ay = m.Env.PyObject_RichCompare(m, B, cV, int32(2))
	a = m.M
	if ay == 0 {
		bI = bF
		bJ = dS
		goto f
	}
	xb = m.G12
	if ay == xb {
		goto cv
	}
	xc = m.G11
	if ay == xc {
		goto cv
	}
	xd = m.G5
	if ay != xd {
		goto gE
	}
cv:
	xe = m.G12
	fU = base.B2i32(ay == xe)
gF:
	mV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < mV {
		goto cw
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = mW
	if mW != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cw:
	mX = 0
	if mX <= fU {
		cW = fU
		goto p
	}
	fV = 0
	ae = fV
	af = mX
	ag = fV
	ah = dS
	ai = fV
	aj = c
	ak = d
	goto b
ep:
	fT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	w8 = m.G33
	if fT == w8 {
		goto o
	}
	w9 = m.G34
	if fT != w9 {
		goto gG
	}
	if B != cV {
		goto o
	}
	cW = 1
	goto p
gG:
	xa = m.G20
	if fT != xa {
		goto o
	}
	if B != cV {
		goto gD
	}
	cW = 1
	goto p
gE:
	xf = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	fU = xf
	goto gF
bo:
	xt = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[18])))
	xu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	na = *(*int32)(unsafe.Add(a, uint32(xu)+72))
	if na == 0 {
		goto gH
	}
	xv = m.T0[na].(func(*base.Module, int32, int32) int32)(m, f, m9)
	a = m.M
	bG = xv
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bG
	nb = 440
	if bG == 0 {
		bI = bF
		bJ = nb
		goto f
	}
	nc = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[27])))
	xy = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[43])))
	C = Fn2104(m, bG, xx, xy)
	a = m.M
	if C == 0 {
		bI = bF
		bJ = nb
		goto f
	}
	nd = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < nd {
		goto cx
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ne
	if ne != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cx:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cX
	xz = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[28])))
	nf = Fn1801(m, xA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nf
	cY = 441
	if nf == cX {
		c2 = cY
		c3 = cX
		goto i
	}
	fY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	xB = m.G20
	if fY != xB {
		goto gJ
	}
	ng = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ng {
		az = C
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ng + 1
	az = C
cy:
	nh = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = xN
	xO = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = xO
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	xP = *(*int32)(unsafe.Add(a, uint32(az)+8))
	ni = *(*int32)(unsafe.Add(a, uint32(az)+16))
	cZ = Fn2126(m, b+16, 3, xP+99, ni<<25>>31+int32(uint32(ni)>>2)&7)
	a = m.M
	if cZ != 0 {
		goto gK
	}
	qs = az
	qt = 442
	qu = cX
	qv = C
	goto bd
eq:
	xm = m.Env.PyObject_GetAttr(m, f, m1)
	a = m.M
	I = xm
	goto er
es:
	m3 = 0
	m4 = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if m4 < m3 {
		g = fW
		h = m3
		i = c
		j = d
		goto a
	}
	m5 = m4
	goto et
gH:
	xw = m.Env.PyObject_GetAttr(m, f, m9)
	a = m.M
	bG = xw
	goto gI
i:
	eb = 0
	ec = c2
	ed = c3
	ee = c
	ef = d
	eg = C
	goto m
gJ:
	xC = m.G34
	if fY != xC {
		goto gL
	}
	xD = m.G34
	xE = *(*int32)(unsafe.Add(a, uint32(xD)+44))
	xF = m.T0[xE].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	dT = xF
cz:
	if dT != 0 {
		az = dT
		goto cy
	}
	c2 = 442
	c3 = cX
	goto i
gL:
	xG = m.G33
	if fY == xG {
		xH = m.G33
		xI = *(*int32)(unsafe.Add(a, uint32(xH)+44))
		xJ = m.T0[xI].(func(*base.Module, int32) int32)(m, C)
		a = m.M
		dT = xJ
		goto cz
	}
	xK = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[31])))
	xM = m.Env.PyObject_Format(m, C, xL)
	a = m.M
	dT = xM
	goto cz
gK:
	nj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nj {
		goto cA
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = nk
	if nk != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cA:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xQ = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	xR = m.G21
	if xQ == xR {
		goto gM
	}
	xS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c0 = xS
	dU = -2147483647
	dV = iq
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cZ
	xT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	np = 0
	c1 = Fn1802(m, xT, dV, dU, np)
	a = m.M
	Fn1763(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < nq {
		goto cB
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nr
	if nr != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
cB:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ns = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < ns {
		goto cC
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = nt
	if nt != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
cC:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f5
	if c1 == f5 {
		q1 = f5
		q2 = cY
		q3 = C
		goto bb
	}
	cb = 0
	Fn1840(m, c1, cb, cb, cb)
	a = m.M
	nu = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < nu {
		c2 = cY
		c3 = cb
		goto i
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = nv
	if nv != 0 {
		c2 = cY
		c3 = cb
		goto i
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	c2 = cY
	c3 = cb
	goto i
gM:
	ca = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ca
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+8))
	nl = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < nl {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = nl + 1
gN:
	nm = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < nm {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = nm + 1
gO:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f0
	f2 = 2
	f3 = b + 8
	nn = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < nn {
		c0 = ca
		dU = f2
		dV = f3
		goto aA
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = no
	if no != 0 {
		c0 = ca
		dU = f2
		dV = f3
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
	c0 = ca
	dU = f2
	dV = f3
	goto aA
eg:
	xX = m.Env.PyObject_GetAttr(m, e, ny)
	a = m.M
	a4 = xX
	goto eh
ei:
	nC = m.Env.PyErr_Occurred(m)
	a = m.M
	if nC == 0 {
		goto cD
	}
	x0 = m.G15
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)))
	x2 = m.Env.PyErr_GivenExceptionMatches(m, nC, x1)
	a = m.M
	if x2 != 0 {
		goto gP
	}
	nD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nD
	gB = nD
	goto ai
cD:
	f9 = Fn1813(m, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f9
	if f9 == 0 {
		gB = c4
		goto ai
	}
	dW = f9
	goto ek
gP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cD
el:
	x6 = m.Env.PyObject_GetAttr(m, dW, nE)
	a = m.M
	bK = x6
	goto em
en:
	nK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < nK {
		goto cE
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = nL
	if nL != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cE:
	nM = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < nM {
		goto cF
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = nN
	if nN != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cF:
	if nJ != 0 {
		goto gQ
	}
	l = bH
y:
	yv = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[13])))
	yw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	od = *(*int32)(unsafe.Add(a, uint32(yw)+72))
	if od == 0 {
		goto gR
	}
	yx = m.T0[od].(func(*base.Module, int32, int32) int32)(m, e, oc)
	a = m.M
	aC = yx
gS:
	aD = 0
	oe = 449
	if aC == aD {
		gz = oe
		gA = c
		goto aj
	}
	yz = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[46])))
	yA = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	og = *(*int32)(unsafe.Add(a, uint32(yA)+72))
	if og == 0 {
		goto gT
	}
	yB = m.T0[og].(func(*base.Module, int32, int32) int32)(m, aC, of)
	a = m.M
	aa = yB
gU:
	if aa != 0 {
		goto gV
	}
	eb = 0
	ec = oe
	ed = aC
	ee = c
	ef = l
	eg = aD
	goto m
gQ:
	x7 = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[13])))
	x8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(x8)+72))
	if nP == 0 {
		goto gW
	}
	x9 = m.T0[nP].(func(*base.Module, int32, int32) int32)(m, e, nO)
	a = m.M
	aA = x9
gX:
	c6 = 0
	gb = 447
	if aA == c6 {
		gC = c6
		gD = gb
		goto ah
	}
	yb = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[47])))
	yc = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	nR = *(*int32)(unsafe.Add(a, uint32(yc)+72))
	if nR == 0 {
		goto gY
	}
	yd = m.T0[nR].(func(*base.Module, int32, int32) int32)(m, aA, nQ)
	a = m.M
	J = yd
gZ:
	if J == 0 {
		qo = aA
		qp = gb
		goto bf
	}
	nS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < nS {
		goto cG
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = nT
	if nT != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cG:
	yf = m.G12
	if J == yf {
		goto cH
	}
	yg = m.G11
	if J == yg {
		goto cH
	}
	yh = m.G5
	if J != yh {
		goto g0
	}
cH:
	yi = m.G12
	nX = base.B2i32(J == yi)
g1:
	nY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < nY {
		goto cI
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = nZ
	if nZ != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cI:
	if nX != 0 {
		goto g2
	}
	l = bH
	goto y
gW:
	ya = m.Env.PyObject_GetAttr(m, e, nO)
	a = m.M
	aA = ya
	goto gX
gY:
	ye = m.Env.PyObject_GetAttr(m, aA, nQ)
	a = m.M
	J = ye
	goto gZ
g0:
	nU = 0
	nV = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if nU <= nV {
		nX = nV
		goto g1
	}
	nW = 0
	d2 = nW
	d3 = nU
	d4 = nW
	d5 = gb
	d6 = J
	goto n
g2:
	yj = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[13])))
	yk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(yk)+72))
	if n1 == 0 {
		goto g3
	}
	yl = m.T0[n1].(func(*base.Module, int32, int32) int32)(m, e, n0)
	a = m.M
	aB = yl
g4:
	gc = 448
	if aB == 0 {
		gC = c6
		gD = gc
		goto ah
	}
	yn = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[47])))
	yo = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	n3 = *(*int32)(unsafe.Add(a, uint32(yo)+72))
	if n3 == 0 {
		goto g5
	}
	yp = m.T0[n3].(func(*base.Module, int32, int32) int32)(m, aB, n2)
	a = m.M
	y = yp
g6:
	if y != 0 {
		goto g7
	}
	gE = c6
	gF = 0
	gG = gc
	gH = aB
	goto ag
g3:
	ym = m.Env.PyObject_GetAttr(m, e, n0)
	a = m.M
	aB = ym
	goto g4
g5:
	yq = m.Env.PyObject_GetAttr(m, aB, n2)
	a = m.M
	y = yq
	goto g6
g7:
	n4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < n4 {
		goto cJ
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = n5
	if n5 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cJ:
	yr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ys = m.G30
	if yr != ys {
		goto cK
	}
	yt = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, y)
	a = m.M
	if yt == 0 {
		goto cK
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if n6 <= 1073741823 {
		goto g8
	}
	cc = y
aB:
	oa = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < oa {
		l = cc
		goto y
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ob
	if ob != 0 {
		l = cc
		goto y
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	l = cc
	goto y
cL:
	if 1073741823 < gd {
		cc = dX
		goto aB
	}
	n9 = gd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = n9
	if n9 != 0 {
		cc = dX
		goto aB
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	cc = dX
	goto aB
cK:
	n8 = m.Env.PySequence_List(m, y)
	a = m.M
	if n8 == 0 {
		qo = y
		qp = gc
		goto bf
	}
	yu = *(*int32)(unsafe.Add(a, uint32(y)))
	gd = yu
	dX = n8
	goto cL
g8:
	n7 = n6 + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = n7
	gd = n7
	dX = y
	goto cL
gR:
	yy = m.Env.PyObject_GetAttr(m, e, oc)
	a = m.M
	aC = yy
	goto gS
gT:
	yC = m.Env.PyObject_GetAttr(m, aC, of)
	a = m.M
	aa = yC
	goto gU
gV:
	oh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < oh {
		goto cM
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = oi
	if oi != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cM:
	if c == 0 {
		goto aC
	}
	oj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oj {
		goto aC
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ok
	if ok != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	ol = m.G5
	if aa == ol {
		q = ol
		goto aD
	}
	yD = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[29])))
	yE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	on = *(*int32)(unsafe.Add(a, uint32(yE)+72))
	if on == 0 {
		goto g9
	}
	yF = m.T0[on].(func(*base.Module, int32, int32) int32)(m, u, om)
	a = m.M
	bL = yF
ha:
	oo = 450
	if bL == 0 {
		qh = oo
		goto bh
	}
	op = m.G1
	yH = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[0])))
	ge = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[14])))
	yI = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	c7 = m.Env.X_PyDict_GetItem_KnownHash(m, yH, ge, yI)
	a = m.M
	if c7 == 0 {
		goto hb
	}
	oq = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < oq {
		aE = c7
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = oq + 1
	aE = c7
cN:
	yM = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[48])))
	yN = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ou = *(*int32)(unsafe.Add(a, uint32(yN)+72))
	if ou == 0 {
		goto hc
	}
	yO = m.T0[ou].(func(*base.Module, int32, int32) int32)(m, aE, ot)
	a = m.M
	gf = yO
hd:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gf
	if gf != 0 {
		goto he
	}
	qf = 0
	qg = aE
	goto bi
aD:
	o0 = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[0])))
	gm = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[49])))
	y1 = *(*int32)(unsafe.Add(a, uint32(gm)+12))
	da = m.Env.X_PyDict_GetItem_KnownHash(m, y0, gm, y1)
	a = m.M
	if da == 0 {
		goto hf
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < o1 {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = o1 + 1
hg:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = da
	a5 = da
hh:
	y5 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[13])))
	y6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(y6)+72))
	if o5 == 0 {
		goto hi
	}
	y7 = m.T0[o5].(func(*base.Module, int32, int32) int32)(m, e, o4)
	a = m.M
	aG = y7
hj:
	o6 = 454
	if aG == 0 {
		gz = o6
		gA = q
		goto aj
	}
	y9 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[32])))
	za = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	o8 = *(*int32)(unsafe.Add(a, uint32(za)+72))
	if o8 == 0 {
		goto hk
	}
	zb = m.T0[o8].(func(*base.Module, int32, int32) int32)(m, aG, o7)
	a = m.M
	K = zb
hl:
	if K != 0 {
		goto hm
	}
	gp = 0
	rc = gp
	rd = aG
	re = gp
	rf = o6
	rg = gp
	rh = q
	ri = l
	rj = aD
	goto a9
g9:
	yG = m.Env.PyObject_GetAttr(m, u, om)
	a = m.M
	bL = yG
	goto ha
hb:
	or = m.Env.PyErr_Occurred(m)
	a = m.M
	if or == 0 {
		goto hn
	}
	yJ = m.G15
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)))
	yL = m.Env.PyErr_GivenExceptionMatches(m, or, yK)
	a = m.M
	if yL == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hn:
	os = Fn1813(m, ge)
	a = m.M
	if os == 0 {
		goto ak
	}
	aE = os
	goto cN
hc:
	yP = m.Env.PyObject_GetAttr(m, aE, ot)
	a = m.M
	gf = yP
	goto hd
he:
	ov = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ov {
		goto cO
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ow
	if ow != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cO:
	yQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ox = m.Env.PyObject_IsInstance(m, bL, yQ)
	a = m.M
	if ox == -1 {
		goto ak
	}
	oy = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < oy {
		goto cP
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = oz
	if oz != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cP:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oA = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < oA {
		goto cQ
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = oB
	if oB != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
cQ:
	oC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oC
	if ox != oC {
		q = aa
		goto aD
	}
	oD = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[0])))
	gh = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[50])))
	yS = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	c8 = m.Env.X_PyDict_GetItem_KnownHash(m, yR, gh, yS)
	a = m.M
	if c8 == 0 {
		goto ho
	}
	oE = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < oE {
		aF = c8
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = oE + 1
	aF = c8
cR:
	yW = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	yX = m.G21
	if yW == yX {
		goto hp
	}
	oL = -2147483648
	bM = 0
	oM = dr
	cd = aF
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bM
	yY = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c9
	if c9 == 0 {
		oW = bM
		oX = cd
		goto hr
	}
	oN = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < oN {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = oN + 1
hs:
	yZ = m.Env.PyObject_Vectorcall(m, cd, oM, oL, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yZ
	if bM == 0 {
		goto aE
	}
	oO = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < oO {
		goto aE
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = oP
	if oP != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aE:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	oQ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < oQ {
		goto cS
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = oR
	if oR != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	oS = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < oS {
		goto cT
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = oT
	if oT != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
cT:
	oU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if oU != 0 {
		goto ht
	}
	oV = 0
	oW = oV
	oX = oV
hr:
	gl = 0
	bR = gl
	bS = oW
	bT = gl
	bU = gl
	bV = 451
	bW = oX
	bX = k
	bY = aa
	bZ = l
	goto e
ho:
	oF = m.Env.PyErr_Occurred(m)
	a = m.M
	if oF == 0 {
		goto hu
	}
	yT = m.G15
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	yV = m.Env.PyErr_GivenExceptionMatches(m, oF, yU)
	a = m.M
	if yV == 0 {
		goto bj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hu:
	oG = Fn1813(m, gh)
	a = m.M
	if oG == 0 {
		goto bj
	}
	aF = oG
	goto cR
hp:
	gi = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	oH = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < oH {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = oH + 1
hv:
	oI = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < oI {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = oI + 1
hw:
	oJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < oJ {
		goto cU
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = oK
	if oK != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cU:
	oL = 1
	bM = gj
	oM = b + 16
	cd = gi
	goto hq
ht:
	oY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < oY {
		goto cV
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = oZ
	if oZ != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	q = oU
	goto aD
hf:
	o2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o2 == 0 {
		goto cW
	}
	y2 = m.G15
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)))
	y4 = m.Env.PyErr_GivenExceptionMatches(m, o2, y3)
	a = m.M
	if y4 != 0 {
		goto hx
	}
	o3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o3
	g = 452
	h = o3
	i = q
	j = l
	goto a
cW:
	gn = Fn1813(m, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gn
	if gn != 0 {
		a5 = gn
		goto hh
	}
	gz = 452
	gA = q
	goto aj
hx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cW
hi:
	y8 = m.Env.PyObject_GetAttr(m, e, o4)
	a = m.M
	aG = y8
	goto hj
hk:
	zc = m.Env.PyObject_GetAttr(m, aG, o7)
	a = m.M
	K = zc
	goto hl
hm:
	o9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < o9 {
		goto cX
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = pa
	if pa != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cX:
	zd = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[13])))
	ze = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pc = *(*int32)(unsafe.Add(a, uint32(ze)+72))
	if pc == 0 {
		goto hy
	}
	zf = m.T0[pc].(func(*base.Module, int32, int32) int32)(m, e, pb)
	a = m.M
	aH = zf
hz:
	pd = 458
	if aH != 0 {
		goto eb
	}
	pe = K
	pf = pd
	pg = q
	ph = l
	pi = aD
	goto bk
hy:
	zg = m.Env.PyObject_GetAttr(m, e, pb)
	a = m.M
	aH = zg
	goto hz
ec:
	zk = m.Env.PyObject_GetAttr(m, aH, pk)
	a = m.M
	aI = zk
	goto ed
ee:
	pm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < pm {
		goto cY
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = pn
	if pn != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cY:
	zl = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[13])))
	zm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(zm)+72))
	if pp == 0 {
		goto hA
	}
	zn = m.T0[pp].(func(*base.Module, int32, int32) int32)(m, e, po)
	a = m.M
	aJ = zn
hB:
	pq = 459
	if aJ != 0 {
		goto hC
	}
	pr = 0
	gJ = aI
	gK = pr
	gL = K
	gM = pq
	gN = pr
	gO = q
	gP = l
	gQ = aD
	goto ae
hA:
	zo = m.Env.PyObject_GetAttr(m, e, po)
	a = m.M
	aJ = zo
	goto hB
hC:
	zp = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[25])))
	zq = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(zq)+72))
	if pt == 0 {
		goto hD
	}
	zr = m.T0[pt].(func(*base.Module, int32, int32) int32)(m, aJ, ps)
	a = m.M
	bN = zr
hE:
	if bN != 0 {
		goto hF
	}
	pu = 0
	a6 = aI
	a7 = aJ
	a8 = pu
	a9 = K
	ba = pq
	bb = pu
	bc = k
	bd = q
	be = l
	bf = aD
	bg = e
	goto d
hD:
	zs = m.Env.PyObject_GetAttr(m, aJ, ps)
	a = m.M
	bN = zs
	goto hE
hF:
	pv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < pv {
		goto cZ
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = pw
	if pw != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cZ:
	zt = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	zu = m.G21
	if zt == zu {
		goto hG
	}
	pB = a5
	bO = 0
	pC = dr
	pD = -2147483648
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bO
	zv = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[52])))
	if bP != 0 {
		goto hI
	}
	pR = aI
	pS = bN
	pT = K
	pU = bO
hJ:
	bR = pR
	bS = 0
	bT = pS
	bU = pT
	bV = 452
	bW = pU
	bX = k
	bY = q
	bZ = l
	goto e
hG:
	dY = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	px = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < px {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(gr))) = px + 1
hK:
	py = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < py {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = py + 1
hL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dY
	pz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pz {
		goto c0
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pA
	if pA != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
c0:
	pB = dY
	bO = gr
	pC = b + 16
	pD = 1
	goto hH
hM:
	if k == 0 {
		goto aF
	}
	pV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < pV {
		goto aF
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = pW
	if pW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aF:
	pX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pX
	zx = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[53])))
	zy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	pZ = *(*int32)(unsafe.Add(a, uint32(zy)+72))
	if pZ == pX {
		goto hN
	}
	zz = m.T0[pZ].(func(*base.Module, int32, int32) int32)(m, f, pY)
	a = m.M
	ac = zz
hO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	if ac != 0 {
		goto hP
	}
	gt = 0
	p6 = gt
	p7 = gt
	p8 = gt
hQ:
	p9 = 0
	bR = p6
	bS = p9
	bT = p7
	bU = p9
	bV = 462
	bW = p8
	bX = ab
	bY = q
	bZ = l
	goto e
hI:
	pE = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < pE {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = pE + 1
hR:
	zw = m.Env.PyObject_Vectorcall(m, pB, pC, pD, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zw
	if bO == 0 {
		goto aG
	}
	pF = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < pF {
		goto aG
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = pG
	if pG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aG:
	pH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pH {
		goto c1
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pI
	if pI != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
c1:
	pJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < pJ {
		goto c2
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = pK
	if pK != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
c2:
	pL = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < pL {
		goto c3
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = pM
	if pM != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
c3:
	pN = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < pN {
		goto c4
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = pO
	if pO != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
c4:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	pP = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < pP {
		goto c5
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = pQ
	if pQ != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
c5:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = db
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab != 0 {
		goto hM
	}
	pR = db
	pS = db
	pT = db
	pU = db
	goto hJ
hN:
	zA = m.Env.PyObject_GetAttr(m, f, pY)
	a = m.M
	ac = zA
	goto hO
j:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qc = *(*int32)(unsafe.Add(a, uint32(gu)))
	if qc <= 1073741823 {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	k = ab
	c = q
	d = l
	eV = e
	eW = u
	eX = n
	goto a1
hT:
	qa = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < qa {
		goto j
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = qb
	if qb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
	goto j
hP:
	zB = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	zC = m.G30
	if zB != zC {
		goto hU
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if p0 <= dZ {
		goto c6
	}
	if dZ <= p0>>1 {
		goto c6
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < p1 {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = p1 + 1
hV:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = dZ + 1
	zD = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(zD+dZ<<2))) = ab
	goto j
c7:
	p5 = 0
	p6 = p4
	p7 = p5
	p8 = p5
	goto hQ
hU:
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	p3 = 0
	d0 = m.Env.PyObject_VectorcallMethod(m, zG, b+16, int32(-2147483646), p3)
	a = m.M
	if d0 != 0 {
		goto hT
	}
	p4 = p3
	goto c7
c6:
	p2 = 0
	zE = m.Env.PyList_Append(m, ac, ab)
	a = m.M
	if zE < p2 {
		p4 = p2
		goto c7
	}
	goto j
hS:
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = qd
	if qd != 0 {
		ce = ab
		cf = q
		cg = l
		goto g
	}
	gv = gu
	gw = ab
	gx = q
	gy = l
	goto al
d9:
	zI = m.G34
	if gI != zI {
		goto hW
	}
	zJ = m.G34
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)+44))
	zL = m.T0[zK].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	d7 = zL
c8:
	if d7 != 0 {
		aK = d7
		goto ad
	}
	gJ = ad
	gK = 0
	gL = b2
	gM = 426
	gN = F
	gO = c
	gP = d
	gQ = p
	goto ae
hW:
	zM = m.G33
	if gI == zM {
		zN = m.G33
		zO = *(*int32)(unsafe.Add(a, uint32(zN)+44))
		zP = m.T0[zO].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		d7 = zP
		goto c8
	}
	zQ = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[31])))
	zS = m.Env.PyObject_Format(m, n, zR)
	a = m.M
	d7 = zS
	goto c8
d8:
	qL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < qL {
		goto c9
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = qM
	if qM != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
c9:
	qN = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < qN {
		goto da
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = qO
	if qO != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
da:
	zY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	zZ = m.G21
	if zY == zZ {
		goto hX
	}
	de = 0
	d8 = -2147483647
	bQ = F
	d9 = iq
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = de
	z0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z0
	ch = Fn1802(m, bQ, d9, d8, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ch
	Fn1763(m, de)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qT = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < qT {
		goto db
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = qU
	if qU != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
db:
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qV
	qW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < qW {
		goto dc
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qX
	if qX != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
dc:
	if ch == 0 {
		q1 = qV
		q2 = fb
		q3 = p
		goto bb
	}
	ea = 0
	Fn1840(m, ch, ea, ea, ea)
	a = m.M
	qY = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < qY {
		goto dd
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = qZ
	if qZ != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
dd:
	q0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q0
	eb = ea
	ec = fb
	ed = q0
	ee = c
	ef = d
	eg = p
	goto m
hX:
	dc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	qP = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < qP {
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = qP + 1
hY:
	qQ = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < qQ {
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = qQ + 1
hZ:
	gS = 2
	gT = b + 8
	qR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < qR {
		de = dd
		d8 = gS
		bQ = dc
		d9 = gT
		goto aH
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = qS
	if qS != 0 {
		de = dd
		d8 = gS
		bQ = dc
		d9 = gT
		goto aH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	de = dd
	d8 = gS
	bQ = dc
	d9 = gT
	goto aH
dm:
	z1 = *(*int32)(unsafe.Add(a, uint32(al)))
	rO = aL
	rP = 0
	rQ = aM
	gZ = z1
	g0 = al
	rR = aN
	rS = aO
	rT = aP
	rU = aQ
	rV = aR
	rW = aS
	rX = aT
	rY = aU
	rZ = aV
	goto aL
}
func Fn2207(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, nk, b, nl, fF, nm, nn, no, fG, fH, aG, t, fI, fJ, fK, fL int32
	var fM, fN, bA, np, nq, nr, ns, bB, fO, bC, fP, nt, bD, nu, fQ, bE int32
	var nv, fR, bF, fS, fT, bG, fU, fV, bH, l, aa, fW, fX, bI, nw, nx int32
	var O, aH, A, ny, nz, fY, fZ, nA, f0, f1, bJ, ab, nB, nC, bK, aI int32
	var bL, bM, aJ, aK, bN, aL, bO, bP, nD, nE, f2, f3, aM, nF, aN, f4 int32
	var f5, nG, f6, f7, nH, u, f8, nI, f9, nJ, ga, nK, gb, nL, gc, nM int32
	var gd, nN, ge, nO, gf, gg, gh, bQ, gi, nP, nQ, nR, gj, bR, nS, gk int32
	var ac, nT, gl, nU, ad, ae, gm, gn, gp, gq, gr, nV, gs, nW, nX, nY int32
	var gt, af, gu, gv, gw, gx, nZ, n0, gy, n1, n2, n3, n4, gz, bS, n5 int32
	var n6, n7, n8, gA, bT, n9, oa, gB, gC, ob, oc, gD, od, gE, oe, gF int32
	var of, gG, og, P, oh, oi, aO, gH, v, gI, oj, ok, ol, bU, gJ, gK int32
	var Q, om, on, aP, gL, gM, gN, oo, op, oq, bV, gO, gP, ag, gQ, or int32
	var aQ, ah, gR, gS, gT, bW, gU, os, ot, ou, bX, gV, gW, gX, ov, bY int32
	var bZ, ow, ox, oy, b0, gY, gZ, b1, b2, g0, g1, b3, g2, oz, aR, oA int32
	var aS, b4, oB, g3, b5, b6, oC, oD, oE, b7, g4, g5, b8, b9, g6, g7 int32
	var ca, g8, oF, aT, oG, aU, cb, oH, g9, cc, cd, oI, oJ, oK, ce, ha int32
	var hb, cf, cg, hc, hd, ch, he, oL, o, oM, aV, ci, oN, hf, cj, hg int32
	var oO, oP, oQ, ck, hh, hi, hj, cl, hk, hl, cm, aW, oR, cn, co, cp int32
	var cq, oS, hm, cr, oT, oU, oV, cs, hn, ho, hp, ct, hq, hr, ai, cu int32
	var oW, oX, oY, aX, aj, hs, ht, hu, cv, hv, oZ, o0, o1, cw, hw, hx int32
	var hy, o2, cx, cy, o3, o4, o5, cz, hz, hA, cA, cB, hB, hC, cC, hD int32
	var o6, aY, o7, aZ, cD, o8, hE, cE, cF, o9, pa, pb, cG, hF, hG, cH int32
	var cI, hH, hI, cJ, hJ, pc, s, pd, a0, cK, pe, hK, cL, hL, pf, pg int32
	var ph, cM, hM, hN, cN, cO, hO, hP, cP, hQ, pi, a1, ak, hR, hS, hT int32
	var cQ, hU, pj, pk, pl, cR, hV, hW, hX, pm, cS, cT, pn, po, pp, cU int32
	var hY, hZ, cV, cW, h0, h1, cX, h2, pq, a2, pr, a3, cY, ps, h3, cZ int32
	var c0, pt, pu, pv, c1, h4, h5, c2, c3, h6, h7, c4, h8, pw, a4, px int32
	var a5, c5, py, h9, c6, c7, pz, pA, pB, c8, ia, ib, c9, da, ic, id int32
	var db, ie, pC, a6, pD, a7, dc, pE, ig, dd, de, pF, pG, pH, df, ih int32
	var ii, dg, dh, ij, ik, di, il, pI, a8, pJ, a9, dj, pK, im, dk, dl int32
	var pL, pM, pN, dm, in, io, dn, do, ip, iq, dp, ir, pO, k, pP, ba int32
	var dq, pQ, is, dr, it, pR, pS, pT, ds, iu, iv, dt, du, iw, ix, dv int32
	var dw, pU, pV, pW, bb, al, iy, iz, iA, dx, iB, pX, pY, pZ, dy, iC int32
	var iD, iE, p0, dz, iF, p1, p2, p3, dA, iG, iH, dB, dC, iI, iJ, dD int32
	var iK, p4, bc, am, iL, iM, iN, dE, iO, p5, p6, p7, dF, iP, iQ, iR int32
	var p8, dG, dH, p9, qa, qb, dI, iS, iT, dJ, dK, iU, iV, dL, iW, qc int32
	var bd, qd, be, dM, qe, iX, dN, dO, qf, qg, qh, dP, iY, iZ, dQ, dR int32
	var i0, i1, bf, qi, qj, R, qk, ql, bg, an, i2, i3, i4, dS, i5, qm int32
	var qn, qo, dT, i6, i7, i8, qp, dU, dV, qq, qr, qs, dW, i9, ja, dX int32
	var jb, jc, bh, ao, jd, qt, qu, dY, qv, je, dZ, qw, qx, qy, d0, jf int32
	var jg, d1, jh, ji, bi, qz, qA, qB, qC, bj, qD, qE, qF, qG, bk, d2 int32
	var qH, qI, B, jj, qJ, qK, C, qL, jk, qM, qN, qO, jl, jm, jn, jo int32
	var qP, d3, qQ, qR, qS, qT, qU, ap, jp, qV, qW, jq, D, qX, qY, qZ int32
	var d4, jr, q0, q1, q2, d5, js, jt, ju, jv, bl, q3, q4, q5, d6, E int32
	var q6, q7, q8, q9, ra, bm, d7, rb, rc, F, jw, rd, re, G, rf, jx int32
	var rg, rh, ri, jy, jz, jA, jB, rj, d8, rk, rl, rm, rn, ro, d9, jC int32
	var H, bn, jD, rp, rq, rr, jE, ea, rs, rt, ru, rv, aq, rw, rx, ry int32
	var rz, eb, rA, rB, ec, jF, ed, jG, jH, ee, jI, rC, rD, rE, rF, ef int32
	var jJ, jK, jL, eg, eh, jM, jN, rG, rH, rI, jO, ei, rJ, rK, rL, rM int32
	var ar, rN, rO, rP, rQ, ej, rR, rS, ek, jP, el, jQ, jR, em, jS, rT int32
	var rU, rV, rW, en, jT, jU, jV, jW, as, rX, rY, rZ, r0, eo, g, h int32
	var ep, eq, jX, r1, jY, r2, r3, r4, r5, er, jZ, j0, j1, r6, r7, es int32
	var j2, r8, r9, sa, et, j3, j4, j5, sb, sc, eu, j6, sd, se, sf, ev int32
	var j7, j8, ew, sg, sh, at, si, j9, sj, ka, sk, sl, I, ex, kb, kc int32
	var kd, sm, sn, ey, ke, so, sp, kf, kg, kh, ez, ki, kj, kk, sq, sr int32
	var au, ss, kl, st, km, su, sv, J, eA, kn, ko, kp, sw, sx, eB, kq int32
	var sy, sz, kr, ks, kt, eC, ku, kv, kw, sA, sB, av, sC, kx, sD, ky int32
	var sE, sF, K, eD, kz, kA, kB, sG, sH, eE, kC, sI, sJ, kD, kE, kF int32
	var eF, kG, kH, kI, sK, sL, aw, sM, kJ, sN, kK, sO, sP, L, eG, kL int32
	var kM, kN, ax, sQ, sR, sS, sT, eH, sU, kO, sV, sW, sX, kP, kQ, eI int32
	var eJ, kR, kS, sY, sZ, kT, s0, s1, S, kU, s2, s3, s4, eK, kV, kW int32
	var eL, kX, kY, s5, s6, T, ay, s7, s8, s9, ta, eM, tb, kZ, tc, td int32
	var te, k0, k1, eN, eO, k2, k3, k4, tf, tg, th, ti, tj, tk, eP, k5 int32
	var tl, tm, tn, eQ, k6, k7, k8, to, tp, eR, k9, tq, tr, ts, eS, la int32
	var lb, lc, tt, tu, eT, ld, tv, tw, tx, eU, le, lf, lg, ty, tz, eV int32
	var lh, tA, tB, tC, eW, li, lj, lk, tD, tE, eX, ll, tF, tG, tH, eY int32
	var lm, ln, lo, tI, tJ, eZ, lp, tK, tL, tM, e0, lq, lr, ls, tN, tO int32
	var e1, lt, tP, tQ, tR, e2, lu, lv, lw, tS, tT, e3, lx, tU, tV, tW int32
	var e4, ly, lz, lA, tX, tY, e5, lB, tZ, t0, t1, e6, lC, lD, lE, t2 int32
	var t3, e7, lF, t4, t5, t6, e8, lG, lH, e9, t7, t8, lI, az, t9, ua int32
	var ub, uc, N, ud, lJ, ue, uf, ug, fa, lK, lL, lM, lN, lO, uh, ui int32
	var U, fb, uj, uk, ul, lP, lQ, um, un, V, lR, uo, up, uq, lS, lT int32
	var bo, ur, us, ut, uu, uv, uw, W, fc, ux, uy, uz, lU, lV, uA, uB int32
	var X, fd, uC, uD, uE, lW, lX, uF, uG, Y, lY, uH, uI, uJ, lZ, l1 int32
	var fe, l2, uK, uL, uM, uN, ff, l3, l4, l5, fg, l6, i, bp, l7, uO int32
	var uP, uQ, l8, fh, uR, uS, uT, uU, aA, uV, uW, uX, uY, w, uZ, fi int32
	var l9, fj, ma, mb, fk, mc, u0, u1, u2, md, me, bq, u3, u4, mf, br int32
	var u5, u6, aB, u7, u8, Z, u9, mg, mh, fl, mi, mj, mk, fm, ml, va int32
	var vb, vc, mm, mn, j, n, mo, mp, vd, ve, vf, mq, mr, vg, vh, vi int32
	var ms, mt, vj, vk, vl, mu, mv, vm, vn, vo, mw, mx, vp, vq, vr, my int32
	var mz, vs, vt, vu, mA, mB, vv, vw, vx, mC, mD, vy, vz, vA, mE, mF int32
	var vB, vC, vD, fn, mG, vE, vF, vG, aC, vH, vI, vJ, vK, fo, vL, vM int32
	var mH, fp, mI, vN, mJ, aD, bs, mK, vO, vP, vQ, vR, fq, mL, mM, fr int32
	var fs, mN, mO, vS, vT, vU, mP, mQ, vV, vW, vX, vY, ft, mR, mS, bt int32
	var bu, mT, fu, fv, fw, vZ, v0, v1, mU, fx, fy, fz, v2, v3, v4, p int32
	var fA, fB, mV, mW, mX, mY, mZ, m0, v5, v6, v7, fC, m1, m2, m3, bv int32
	var q, r, m4, c, d, e, f, bw, m5, m6, x, aE, y, aF, bx, m7 int32
	var m8, by, m9, na, nb, nc, nd, ne, v8, nf, v9, wa, fD, ng, bz, wb int32
	var nh, ni, wc, wd, we, wf, wg, wh, nj, fE int32
	var wi, wj, wk, wl, wm, wn, wo, wp, wq int64
	_, _, _, _, _, _, _, _, _, _, _ = nt, qL, rf, rA, rR, r1, sU, tb, ud, uZ, vL
	z = 0
	nk = m.G0
	b = nk - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	nl = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[54])))
	if fF == z {
		goto bw
	}
	if fF == l0 {
		fE = z
		goto w
	}
	nm = m.G1
	nn = m.G6
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	m.Env.PyErr_SetString(m, no, nm+88995)
	a = m.M
	fE = -1
w:
	m.G0 = b + 272
	return fE
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	fG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fG {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fG + 1
bx:
	fH = m.G1
	*(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[54]))) = l0
	aG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[55]))) = aG
	t = 1
	if aG == 0 {
		bv = t
		goto f
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fI {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fI + 1
by:
	fJ = m.G1
	fK = m.Env.PyImport_AddModuleRef(m, fJ+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[56]))) = fK
	if fK == 0 {
		bv = t
		goto f
	}
	fL = m.G1
	fM = m.Env.PyImport_AddModuleRef(m, fL+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[57]))) = fM
	if fM == 0 {
		bv = t
		goto f
	}
	fN = 0
	bA = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[54])))
	nq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[56])))
	nr = m.Env.PyObject_SetAttrString(m, np, bA+76223, nq)
	a = m.M
	if nr < fN {
		q = fN
		r = t
		goto c
	}
	ns = m.G7
	bB = *(*int32)(unsafe.Add(a, uint32(ns)))
	if bB&-65536 == 51314688 {
		goto x
	}
	fO = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bB) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bB)>>(uint(fO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bC + 16692
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bC + 49329
	fP = b + 64
	nt = m.Env.PyOS_snprintf(m, fP, int32(200), bC+66380, b+fO)
	a = m.M
	bD = 0
	nu = m.Env.PyErr_WarnEx(m, bD, fP, int32(1))
	a = m.M
	if bD <= nu {
		goto x
	}
	fQ = 0
	c = bD
	d = 1
	e = fQ
	f = fQ
a:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bw == 0 {
		x = c
		aE = d
		y = e
		aF = f
		goto g
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < m5 {
		x = c
		aE = d
		y = e
		aF = f
		goto g
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = m6
	if m6 != 0 {
		x = c
		aE = d
		y = e
		aF = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	x = c
	aE = d
	y = e
	aF = f
g:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bx == 0 {
		goto j
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < m7 {
		goto j
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = m8
	if m8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
j:
	by = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if by == 0 {
		goto k
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < m9 {
		goto k
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = na
	if na != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	nb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nb {
		goto l
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nc
	if nc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if x == 0 {
		goto m
	}
	nd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < nd {
		goto m
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ne
	if ne != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	v8 = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[54])))
	if nf == 0 {
		goto bz
	}
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[55])))
	if aF^1|base.B2i32(wa == 0) != 0 {
		bz = nf
		goto bA
	}
	fD = m.G1
	Fn2217(m, fD+16687, aE, fD+1688)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[54])))
	if ng == 0 {
		goto d
	}
	bz = ng
bA:
	wb = m.G1
	*(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[54]))) = 0
	nh = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < nh {
		goto d
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ni
	if ni != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
d:
	wg = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[54])))
	if wh != 0 {
		goto bB
	}
	nj = -1
bC:
	fE = nj
	goto w
c:
	m4 = 0
	c = q
	d = r
	e = m4
	f = m4
	goto a
f:
	q = 0
	r = bv
	goto c
x:
	bE = 0
	nv = m.G1
	fR = m.Env.PyTuple_New(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[58]))) = fR
	if fR == bE {
		q = bE
		r = t
		goto c
	}
	bF = 0
	fS = m.G1
	fT = m.Env.PyBytes_FromStringAndSize(m, fS+95378, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[59]))) = fT
	if fT == bF {
		q = bF
		r = t
		goto c
	}
	bG = 0
	fU = m.G1
	fV = m.Env.PyUnicode_FromStringAndSize(m, fU+95378, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[60]))) = fV
	if fV == bG {
		q = bG
		r = t
		goto c
	}
	bH = 0
	l = m.Env.PyBytes_FromStringAndSize(m, bH, int32(5271))
	a = m.M
	if l == bH {
		q = bH
		r = t
		goto c
	}
	aa = l + 16
	fW = 0
	fX = fW
	bI = fW
bD:
	nw = m.G1
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(nw+152256+bI))))
	O = fX
	aH = nx | 65280
	A = bI + 1
bE:
	if aH&1 == 0 {
		goto bF
	}
	ny = m.G1
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(ny+152256+A))))
	*(*uint8)(unsafe.Add(a, uint32(aa+O))) = uint8(nz)
	fY = 1
	aJ = O + fY
	aK = A + fY
bG:
	if 5271 <= uint32(aJ) {
		goto bH
	}
	if aH&512 == 0 {
		fX = aJ
		bI = aK
		goto bD
	}
	O = aJ
	aH = int32(uint32(aH) >> 1)
	A = aK
	goto bE
bH:
	if aK != 3068 {
		goto bI
	}
	bN = 0
	aL = bN
	bO = bN
	bP = bN
bJ:
	nD = m.G1
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(nD+151648+aL))))
	f2 = nE & 511
	f3 = 0
	aM = m.Env.PyUnicode_DecodeUTF8(m, aa+bO, f2, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	if aM == f3 {
		aN = aM
		goto y
	}
	if uint32(bP) < 20 {
		aN = aM
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = nF
y:
	if aN != 0 {
		goto bK
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f4 {
		goto z
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f5
	if f5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	q = 0
	r = 1
	goto c
bF:
	fZ = A + 2
	nA = m.G1
	f0 = nA + 152256 + A
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(f0))))
	bJ = f1 & 255
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f0+1))))
	if f1 <= -1 {
		goto bL
	}
	bK = fZ
	aI = ab
	bL = bJ
A:
	bM = aI + 3
	if bM == 0 {
		goto bM
	}
	base.MemoryCopy(m, aa+O, aa+(O-(bL+aI))+-3, bM)
bM:
	aJ = bM + O
	aK = bK
	goto bG
bL:
	if !(base.I32_extend8_s(ab) < 0) {
		bK = fZ
		aI = ab & 31
		bL = ab<<2&384 + bJ
		goto A
	}
	nB = m.G1
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(nB+152256+A+2))))
	bK = A + 3
	aI = nC
	bL = ab<<7&16256 + bJ
	goto A
B:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = 0
	r = m3
	goto c
bI:
	v5 = m.G1
	v6 = m.G6
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	m.Env.PyErr_SetString(m, v7, v5+64509)
	a = m.M
	fC = 1
	m1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < m1 {
		q = 0
		r = fC
		goto c
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = m2
	if m2 != 0 {
		q = 0
		r = fC
		goto c
	}
	m3 = fC
	goto B
bN:
	nH = m.G1
	u = aa + f6
	f8 = m.Env.PyBytes_FromStringAndSize(m, u, int32(1002))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[61]))) = f8
	if f8 == 0 {
		goto e
	}
	nI = m.G1
	f9 = m.Env.PyBytes_FromStringAndSize(m, u+1002, int32(47))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[62]))) = f9
	if f9 == 0 {
		goto e
	}
	nJ = m.G1
	ga = m.Env.PyBytes_FromStringAndSize(m, u+1049, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[63]))) = ga
	if ga == 0 {
		goto e
	}
	nK = m.G1
	gb = m.Env.PyBytes_FromStringAndSize(m, u+1055, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[64]))) = gb
	if gb == 0 {
		goto e
	}
	nL = m.G1
	gc = m.Env.PyBytes_FromStringAndSize(m, u+1063, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[65]))) = gc
	if gc == 0 {
		goto e
	}
	nM = m.G1
	gd = m.Env.PyBytes_FromStringAndSize(m, u+1069, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[66]))) = gd
	if gd == 0 {
		goto e
	}
	nN = m.G1
	ge = m.Env.PyBytes_FromStringAndSize(m, u+1077, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[67]))) = ge
	if ge == 0 {
		goto e
	}
	nO = m.G1
	gf = m.Env.PyBytes_FromStringAndSize(m, u+1094, int32(57))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[68]))) = gf
	if gf == 0 {
		goto e
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gg {
		goto C
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gh
	if gh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	bQ = 136
bO:
	gi = 1
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP+831316+bQ)))
	nR = m.Env.PyObject_Hash(m, nQ)
	a = m.M
	if nR == -1 {
		bv = gi
		goto f
	}
	gj = bQ + 4
	if gj != 764 {
		bQ = gj
		goto bO
	}
	bR = 0
	nS = m.G1
	gk = m.Env.PyLong_FromLong(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[69]))) = gk
	if gk == bR {
		q = bR
		r = gi
		goto c
	}
	ac = 0
	nT = m.Env.PyErr_Occurred(m)
	a = m.M
	if nT != 0 {
		p = ac
		goto b
	}
	gl = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if gl == 0 {
		goto h
	}
	nU = m.G1
	ad = m.Env.PyUnicode_FromStringAndSize(m, nU+82819, int32(9))
	a = m.M
	if ad == 0 {
		goto h
	}
	ae = m.Env.PyObject_GetItem(m, gl, ad)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gm {
		goto D
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gn
	if gn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
D:
	if ae == 0 {
		goto h
	}
	gp = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gq {
		goto E
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gr
	if gr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	if gp == -1 {
		goto h
	}
	nV = m.G1
	*(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[70]))) = gp
bP:
	nY = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = nY
	gt = 1
	af = m.Env.PyTuple_Pack(m, gt, b)
	a = m.M
	if af == 0 {
		goto bQ
	}
	gu = m.G1
	gv = Fn2208(m, 0, gu+666448, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[71]))) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gw {
		gy = gv
		goto bR
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gx
	if gx != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bS:
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[71])))
	gy = n0
bR:
	if gy != 0 {
		goto bT
	}
bQ:
	n1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n1 != 0 {
		fA = ac
		fB = gt
		goto n
	}
bT:
	n2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n2 != 0 {
		p = ac
		goto b
	}
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[72])))
	if n4 == 0 {
		goto F
	}
	gz = 0
	bS = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[54])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[73])))
	n7 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[74])))
	n8 = m.Env.PyObject_SetAttr(m, n5, n6, n7)
	a = m.M
	if gz <= n8 {
		goto F
	}
	gA = 1
	c = 0
	d = gA
	e = gz
	f = gA
	goto a
bK:
	nG = m.G1
	*(*int32)(unsafe.Add(a, uint32(nG+831316+aL+136))) = aN
	f6 = bO + f2
	f7 = bP + 1
	if f7 != 149 {
		aL = aL + 4
		bO = f6
		bP = f7
		goto bJ
	}
	goto bN
e:
	mV = 1
	mW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mW {
		mZ = 0
		goto bU
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mX
	mY = 0
	if mX == mY {
		m3 = mV
		goto B
	}
	mZ = mY
bU:
	m0 = 0
	c = m0
	d = mV
	e = mZ
	f = m0
	goto a
n:
	c = fA
	d = fB
	e = 0
	f = 1
	goto a
b:
	fA = p
	fB = 1
	goto n
h:
	gs = 1
	nW = m.G1
	*(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[70]))) = gs
	nX = m.Env.PyErr_Occurred(m)
	a = m.M
	if nX != 0 {
		fA = ac
		fB = gs
		goto n
	}
	goto bP
F:
	bT = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bT == 0 {
		p = ac
		goto b
	}
	n9 = m.G1
	oa = m.Env.PyDict_GetItemString(m, bT, n9+16692)
	a = m.M
	if oa != 0 {
		goto bV
	}
	gB = 0
	gC = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[54])))
	oc = m.Env.PyDict_SetItemString(m, bT, gC+16692, ob)
	a = m.M
	if oc < gB {
		p = gB
		goto b
	}
bV:
	gD = 0
	od = Fn2209(m)
	a = m.M
	if od < gD {
		p = gD
		goto b
	}
	gE = 0
	oe = Fn2210(m)
	a = m.M
	if oe < gE {
		p = gE
		goto b
	}
	gF = 0
	of = Fn2211(m)
	a = m.M
	if of < gF {
		p = gF
		goto b
	}
	gG = 0
	og = Fn2212(m)
	a = m.M
	if og < gG {
		p = gG
		goto b
	}
	P = 0
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[75])))
	aO = Fn2213(m, oi, P, P, P, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	if aO == P {
		p = P
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	gH = 0
	v = 1
	gI = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[55])))
	ok = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[75])))
	ol = m.Env.PyDict_SetItem(m, oj, ok, aO)
	a = m.M
	if !(gH <= ol) {
		c = gH
		d = 1
		e = 0
		f = v
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gJ {
		goto G
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gK
	if gK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
G:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[76])))
	aP = Fn2213(m, on, Q, Q, Q, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	gL = 2
	if aP == 0 {
		c = Q
		d = gL
		e = 0
		f = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	gM = 0
	gN = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[55])))
	op = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[76])))
	oq = m.Env.PyDict_SetItem(m, oo, op, aP)
	a = m.M
	if !(gM <= oq) {
		c = 0
		d = gL
		e = gM
		f = v
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gO = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gO {
		goto H
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gP
	if gP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
H:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	gQ = m.G1
	wi = *(*int64)(unsafe.Add(a, uint32(gQ)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wi
	or = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[78])))
	aQ = Fn2213(m, or, b+64, 2, ag, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	ah = 3
	if aQ == 0 {
		c = ag
		d = ah
		e = 0
		f = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[79])))
	gT = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[77])))
	bW = Fn2214(m, aQ, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW
	if bW == 0 {
		c = ag
		d = ah
		e = 0
		f = v
		goto a
	}
	gU = 0
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[55])))
	ou = m.Env.PyDict_SetItem(m, ot, gT, bW)
	a = m.M
	if !(gU <= ou) {
		c = gU
		d = ah
		e = 0
		f = v
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gV = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gV {
		goto I
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gW
	if gW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
I:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gX
	ov = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bY = Fn2214(m, ov, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bY
	if bY == 0 {
		c = gX
		d = ah
		e = 0
		f = v
		goto a
	}
	bZ = 0
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[55])))
	oy = m.Env.PyDict_SetItem(m, ox, gS, bY)
	a = m.M
	if oy < bZ {
		c = bZ
		d = ah
		e = bZ
		f = v
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gY {
		goto J
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gZ
	if gZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
J:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g0 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < g0 {
		goto K
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = g1
	if g1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
K:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3
	g2 = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oz
	aR = 1
	oA = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[81])))
	aS = Fn2213(m, oA, b+64, aR, b3, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	b4 = 4
	if aS == 0 {
		c = b1
		d = b4
		e = 0
		f = aR
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	oB = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[80])))
	b5 = Fn2214(m, aS, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b5
	if b5 == 0 {
		c = b1
		d = b4
		e = 0
		f = aR
		goto a
	}
	b6 = 0
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[55])))
	oE = m.Env.PyDict_SetItem(m, oD, g3, b5)
	a = m.M
	if oE < b6 {
		c = b6
		d = b4
		e = b6
		f = aR
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	g4 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < g4 {
		goto L
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = g5
	if g5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
L:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < g6 {
		goto M
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = g7
	if g7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
M:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	g8 = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oF
	aT = 1
	oG = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[83])))
	aU = Fn2213(m, oG, b+64, aT, ca, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	cb = 5
	if aU == 0 {
		c = b8
		d = cb
		e = 0
		f = aT
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	oH = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[82])))
	cc = Fn2214(m, aU, g9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc
	if cc == 0 {
		c = b8
		d = cb
		e = 0
		f = aT
		goto a
	}
	cd = 0
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[55])))
	oK = m.Env.PyDict_SetItem(m, oJ, g9, cc)
	a = m.M
	if oK < cd {
		c = cd
		d = cb
		e = cd
		f = aT
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ha = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ha {
		goto N
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hb
	if hb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
N:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hc = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hc {
		goto O
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hd
	if hd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
O:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ch
	he = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oL
	o = 1
	oM = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[85])))
	aV = Fn2213(m, oM, b+64, o, ch, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	ci = 6
	if aV == 0 {
		c = cf
		d = ci
		e = 0
		f = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	oN = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[84])))
	cj = Fn2214(m, aV, hf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	if cj == 0 {
		c = cf
		d = ci
		e = 0
		f = o
		goto a
	}
	hg = 0
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[55])))
	oQ = m.Env.PyDict_SetItem(m, oP, hf, cj)
	a = m.M
	if !(hg <= oQ) {
		c = 0
		d = ci
		e = hg
		f = o
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hh = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hh {
		goto P
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hi
	if hi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
P:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hj
	cl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hk = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hk {
		goto Q
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hl
	if hl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
Q:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cm
	aW = m.G1
	wj = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = wl
	oR = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[89])))
	cn = Fn2213(m, oR, b+64, 6, cm, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cn
	co = 7
	if cn == 0 {
		c = hj
		d = co
		e = 0
		f = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cn
	cp = m.G1
	wm = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = wo
	cq = 0
bW:
	oS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hm = *(*int32)(unsafe.Add(a, uint32(b+64+cq)))
	cr = Fn2214(m, oS, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cr
	if cr == 0 {
		ep = co
		eq = o
		goto o
	}
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[55])))
	oV = m.Env.PyDict_SetItem(m, oU, hm, cr)
	a = m.M
	if oV < 0 {
		ep = co
		eq = o
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hn = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hn {
		goto R
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ho
	if ho != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hp = cq + 4
	if hp != 24 {
		cq = hp
		goto bW
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hq = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hq {
		goto S
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hr
	if hr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
S:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	cu = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[92])))
	aX = Fn2213(m, oY, b+64, 2, ai, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	aj = 15
	if aX != 0 {
		goto bX
	}
	c = ai
	d = aj
	e = 0
	f = o
	goto a
p:
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2221(m, ao, v2, v3, v4)
	a = m.M
	c = fx
	d = fy
	e = fz
	f = 1
	goto a
T:
	fx = bj
	fy = mU
	fz = 0
	goto p
q:
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2221(m, ap, vZ, v0, v1)
	a = m.M
	c = fu
	d = fv
	e = fw
	f = 1
	goto a
U:
	fu = E
	fv = mT
	fw = 0
	goto q
i:
	x = 0
	aE = bt
	y = bu
	aF = 1
	goto g
bY:
	r1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eo)
	a = m.M
	jY = 0
	r2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r4 = m.G35
	r5 = m.Env.PyDict_SetItem(m, r3, r4, r2)
	a = m.M
	if jY <= r5 {
		goto bZ
	}
	c = 0
	d = h
	e = jY
	f = g
	goto a
o:
	jX = 0
	c = jX
	d = ep
	e = jX
	f = eq
	goto a
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[91])))
	hu = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[90])))
	cv = Fn2214(m, aX, hu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	if cv == 0 {
		c = ai
		d = aj
		e = 0
		f = o
		goto a
	}
	hv = 0
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[55])))
	o1 = m.Env.PyDict_SetItem(m, o0, hu, cv)
	a = m.M
	if !(hv <= o1) {
		c = hv
		d = aj
		e = 0
		f = o
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hw = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hw {
		goto V
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = hx
	if hx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
V:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hy
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cx = Fn2214(m, o2, ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cx
	if cx == 0 {
		c = hy
		d = aj
		e = 0
		f = o
		goto a
	}
	cy = 0
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[55])))
	o5 = m.Env.PyDict_SetItem(m, o4, ht, cx)
	a = m.M
	if o5 < cy {
		c = cy
		d = aj
		e = cy
		f = o
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hz = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < hz {
		goto W
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = hA
	if hA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
W:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hB = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hB {
		goto X
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = hC
	if hC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
X:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC
	hD = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o6
	aY = 1
	o7 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[94])))
	aZ = Fn2213(m, o7, b+64, aY, cC, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	cD = 16
	if aZ == 0 {
		c = cA
		d = cD
		e = 0
		f = aY
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	o8 = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[93])))
	cE = Fn2214(m, aZ, hE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cE
	if cE == 0 {
		c = cA
		d = cD
		e = 0
		f = aY
		goto a
	}
	cF = 0
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[55])))
	pb = m.Env.PyDict_SetItem(m, pa, hE, cE)
	a = m.M
	if pb < cF {
		c = cF
		d = cD
		e = cF
		f = aY
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hF = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < hF {
		goto Y
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = hG
	if hG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
Y:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hH = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < hH {
		goto Z
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = hI
	if hI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
Z:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cJ
	hJ = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pc
	s = 1
	pd = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[96])))
	a0 = Fn2213(m, pd, b+64, s, cJ, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	cK = 17
	if a0 == 0 {
		c = cH
		d = cK
		e = 0
		f = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	pe = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[95])))
	cL = Fn2214(m, a0, hK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	if cL == 0 {
		c = cH
		d = cK
		e = 0
		f = s
		goto a
	}
	hL = 0
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[55])))
	ph = m.Env.PyDict_SetItem(m, pg, hK, cL)
	a = m.M
	if !(hL <= ph) {
		c = 0
		d = cK
		e = hL
		f = s
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hM = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hM {
		goto aa
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = hN
	if hN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aa:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hO = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hO {
		goto ab
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = hP
	if hP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
ab:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cP
	hQ = m.G1
	wp = *(*int64)(unsafe.Add(a, uint32(hQ)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wp
	pi = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[98])))
	a1 = Fn2213(m, pi, b+64, 2, cP, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	ak = 18
	if a1 == 0 {
		c = cN
		d = ak
		e = 0
		f = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[99])))
	hT = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[97])))
	cQ = Fn2214(m, a1, hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cQ
	if cQ == 0 {
		c = cN
		d = ak
		e = 0
		f = s
		goto a
	}
	hU = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[55])))
	pl = m.Env.PyDict_SetItem(m, pk, hT, cQ)
	a = m.M
	if !(hU <= pl) {
		c = hU
		d = ak
		e = 0
		f = s
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hV = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hV {
		goto ac
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = hW
	if hW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ac:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hX
	pm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cS = Fn2214(m, pm, hS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cS
	if cS == 0 {
		c = hX
		d = ak
		e = 0
		f = s
		goto a
	}
	cT = 0
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[55])))
	pp = m.Env.PyDict_SetItem(m, po, hS, cS)
	a = m.M
	if pp < cT {
		c = cT
		d = ak
		e = cT
		f = s
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hY = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hY {
		goto ad
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = hZ
	if hZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
ad:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h0 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < h0 {
		goto ae
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = h1
	if h1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ae:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cX
	h2 = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pq
	a2 = 1
	pr = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[101])))
	a3 = Fn2213(m, pr, b+64, a2, cX, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	cY = 19
	if a3 == 0 {
		c = cV
		d = cY
		e = 0
		f = a2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	ps = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[100])))
	cZ = Fn2214(m, a3, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cZ
	if cZ == 0 {
		c = cV
		d = cY
		e = 0
		f = a2
		goto a
	}
	c0 = 0
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[55])))
	pv = m.Env.PyDict_SetItem(m, pu, h3, cZ)
	a = m.M
	if pv < c0 {
		c = c0
		d = cY
		e = c0
		f = a2
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h4 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < h4 {
		goto af
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = h5
	if h5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
af:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h6 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < h6 {
		goto ag
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = h7
	if h7 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
ag:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c4
	h8 = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pw
	a4 = 1
	px = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[103])))
	a5 = Fn2213(m, px, b+64, a4, c4, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	c5 = 21
	if a5 == 0 {
		c = c2
		d = c5
		e = 0
		f = a4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	py = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[102])))
	c6 = Fn2214(m, a5, h9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c6
	if c6 == 0 {
		c = c2
		d = c5
		e = 0
		f = a4
		goto a
	}
	c7 = 0
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[55])))
	pB = m.Env.PyDict_SetItem(m, pA, h9, c6)
	a = m.M
	if pB < c7 {
		c = c7
		d = c5
		e = c7
		f = a4
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ia = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < ia {
		goto ah
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = ib
	if ib != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
ah:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ic = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ic {
		goto ai
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = id
	if id != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
ai:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = db
	ie = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pC
	a6 = 1
	pD = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[105])))
	a7 = Fn2213(m, pD, b+64, a6, db, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	dc = 22
	if a7 == 0 {
		c = c9
		d = dc
		e = 0
		f = a6
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	pE = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[104])))
	dd = Fn2214(m, a7, ig)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dd
	if dd == 0 {
		c = c9
		d = dc
		e = 0
		f = a6
		goto a
	}
	de = 0
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[55])))
	pH = m.Env.PyDict_SetItem(m, pG, ig, dd)
	a = m.M
	if pH < de {
		c = de
		d = dc
		e = de
		f = a6
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ih = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ih {
		goto aj
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = ii
	if ii != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aj:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ij = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < ij {
		goto ak
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = ik
	if ik != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
ak:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = di
	il = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pI
	a8 = 1
	pJ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[107])))
	a9 = Fn2213(m, pJ, b+64, a8, di, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	dj = 23
	if a9 == 0 {
		c = dg
		d = dj
		e = 0
		f = a8
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	pK = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[106])))
	dk = Fn2214(m, a9, im)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dk
	if dk == 0 {
		c = dg
		d = dj
		e = 0
		f = a8
		goto a
	}
	dl = 0
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[55])))
	pN = m.Env.PyDict_SetItem(m, pM, im, dk)
	a = m.M
	if pN < dl {
		c = dl
		d = dj
		e = dl
		f = a8
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	in = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < in {
		goto al
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = io
	if io != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
al:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ip = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ip {
		goto am
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = iq
	if iq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
am:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dp
	ir = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pO
	k = 1
	pP = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[109])))
	ba = Fn2213(m, pP, b+64, k, dp, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	dq = 24
	if ba == 0 {
		c = dn
		d = dq
		e = 0
		f = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	pQ = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[108])))
	dr = Fn2214(m, ba, is)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dr
	if dr == 0 {
		c = dn
		d = dq
		e = 0
		f = k
		goto a
	}
	it = 0
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[55])))
	pT = m.Env.PyDict_SetItem(m, pS, is, dr)
	a = m.M
	if !(it <= pT) {
		c = 0
		d = dq
		e = it
		f = k
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iu = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < iu {
		goto an
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = iv
	if iv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
an:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iw = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < iw {
		goto ao
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = ix
	if ix != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
ao:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dv
	dw = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pU
	pV = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[112])))
	bb = Fn2213(m, pW, b+64, 2, dv, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	al = 25
	if bb == 0 {
		c = dt
		d = al
		e = 0
		f = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bb
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[111])))
	iA = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[110])))
	dx = Fn2214(m, bb, iA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dx
	if dx == 0 {
		c = dt
		d = al
		e = 0
		f = k
		goto a
	}
	iB = 0
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[55])))
	pZ = m.Env.PyDict_SetItem(m, pY, iA, dx)
	a = m.M
	if !(iB <= pZ) {
		c = iB
		d = al
		e = 0
		f = k
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iC = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < iC {
		goto ap
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = iD
	if iD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
ap:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iE
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dz = Fn2214(m, p0, iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dz
	if dz == 0 {
		c = iE
		d = al
		e = 0
		f = k
		goto a
	}
	iF = 0
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[55])))
	p3 = m.Env.PyDict_SetItem(m, p2, iz, dz)
	a = m.M
	if !(iF <= p3) {
		c = 0
		d = al
		e = iF
		f = k
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iG = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < iG {
		goto aq
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = iH
	if iH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
aq:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iI = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < iI {
		goto ar
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = iJ
	if iJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
ar:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dD
	iK = m.G1
	wq = *(*int64)(unsafe.Add(a, uint32(iK)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wq
	p4 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[114])))
	bc = Fn2213(m, p4, b+64, 2, dD, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	am = 26
	if bc == 0 {
		c = dB
		d = am
		e = 0
		f = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bc
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[115])))
	iN = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[113])))
	dE = Fn2214(m, bc, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dE
	if dE == 0 {
		c = dB
		d = am
		e = 0
		f = k
		goto a
	}
	iO = 0
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[55])))
	p7 = m.Env.PyDict_SetItem(m, p6, iN, dE)
	a = m.M
	if !(iO <= p7) {
		c = 0
		d = am
		e = iO
		f = k
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iP = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < iP {
		goto as
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = iQ
	if iQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
as:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iR
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dG = Fn2214(m, p8, iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dG
	if dG == 0 {
		c = 0
		d = am
		e = iR
		f = k
		goto a
	}
	dH = 0
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[55])))
	qb = m.Env.PyDict_SetItem(m, qa, iM, dG)
	a = m.M
	if qb < dH {
		c = dH
		d = am
		e = dH
		f = k
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iS = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < iS {
		goto at
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = iT
	if iT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
at:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iU = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < iU {
		goto au
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = iV
	if iV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
au:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dL
	iW = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qc
	bd = 1
	qd = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[117])))
	be = Fn2213(m, qd, b+64, bd, dL, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	dM = 27
	if be == 0 {
		c = dJ
		d = dM
		e = 0
		f = bd
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = be
	qe = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[116])))
	dN = Fn2214(m, be, iX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dN
	if dN == 0 {
		c = dJ
		d = dM
		e = 0
		f = bd
		goto a
	}
	dO = 0
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[55])))
	qh = m.Env.PyDict_SetItem(m, qg, iX, dN)
	a = m.M
	if qh < dO {
		c = dO
		d = dM
		e = dO
		f = bd
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iY = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < iY {
		goto av
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = iZ
	if iZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
av:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i0 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < i0 {
		goto aw
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = i1
	if i1 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bf = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qi
	qj = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qj
	R = 1
	qk = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[120])))
	ql = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[121])))
	bg = Fn2213(m, qk, b+64, 2, ql, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	an = 29
	if bg == 0 {
		c = dQ
		d = an
		e = 0
		f = R
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[119])))
	i4 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[118])))
	dS = Fn2214(m, bg, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	if dS == 0 {
		c = dQ
		d = an
		e = 0
		f = R
		goto a
	}
	i5 = 0
	qm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[55])))
	qo = m.Env.PyDict_SetItem(m, qn, i4, dS)
	a = m.M
	if !(i5 <= qo) {
		c = 0
		d = an
		e = i5
		f = R
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i6 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < i6 {
		goto ax
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = i7
	if i7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
ax:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i8
	qp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dU = Fn2214(m, qp, i3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dU
	if dU == 0 {
		c = 0
		d = an
		e = i8
		f = R
		goto a
	}
	dV = 0
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[55])))
	qs = m.Env.PyDict_SetItem(m, qr, i3, dU)
	a = m.M
	if qs < dV {
		c = dV
		d = an
		e = dV
		f = R
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i9 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < i9 {
		goto ay
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = ja
	if ja != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jb = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < jb {
		goto az
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = jc
	if jc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
az:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	ao = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2215(m, ao, b+60, b+48, b+44)
	a = m.M
	jd = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qt
	qu = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[123])))
	dY = Fn2213(m, qu, b+64, 1, bh, bh)
	a = m.M
	if dY == bh {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dY
	qv = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[122])))
	dZ = Fn2214(m, dY, je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dZ
	if dZ == 0 {
		goto r
	}
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[55])))
	qy = m.Env.PyDict_SetItem(m, qx, je, dZ)
	a = m.M
	if qy < 0 {
		goto r
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jf = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < jf {
		goto aA
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = jg
	if jg != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jh = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jh {
		goto aB
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = ji
	if ji != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
aB:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	qz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2206(m, qz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	qA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn2206(m, qA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi
	qB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2206(m, qB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi
b0:
	ap = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2215(m, ap, b+44, b+48, b+60)
	a = m.M
	jp = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qV
	qW = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[124])))
	jq = 0
	D = Fn2213(m, qW, b+64, 1, jq, jq)
	a = m.M
	if D != 0 {
		goto b1
	}
	qX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d6 = qX
aC:
	E = 0
	Fn2206(m, E)
	a = m.M
	Fn2206(m, E)
	a = m.M
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2206(m, q6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2206(m, q7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	Fn2206(m, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	q8 = m.G3
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ra = Fn2216(m, ap, q9)
	a = m.M
	if ra != 0 {
		goto b2
	}
	mT = 45
	goto U
r:
	qC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2206(m, qC)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bj
	qD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2206(m, qD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	qE = m.G3
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	qG = Fn2216(m, ao, qF)
	a = m.M
	if qG == 0 {
		mU = 36
		goto T
	}
	bk = m.G1
	Fn2217(m, bk+16692, 36, bk+1688)
	a = m.M
	Fn2218(m, ao, b+56, b+52, b+40)
	a = m.M
	d2 = 39
	qH = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[122])))
	qI = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[125])))
	B = Fn2219(m, qH, qI)
	a = m.M
	if B == 0 {
		mU = d2
		goto T
	}
	jj = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[122])))
	qK = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[58])))
	C = Fn2220(m, qJ, qK, B)
	a = m.M
	if C == 0 {
		fx = bj
		fy = d2
		fz = B
		goto p
	}
	qL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	jk = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[55])))
	qN = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[122])))
	qO = m.Env.PyDict_SetItem(m, qM, qN, C)
	a = m.M
	if !(0 <= qO) {
		fx = C
		fy = d2
		fz = B
		goto p
	}
	jl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jl {
		goto aD
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jm
	if jm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aD:
	jn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jn {
		goto aE
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jo
	if jo != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	qP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2206(m, qP)
	a = m.M
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d3
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2206(m, qQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d3
	qR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2206(m, qR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d3
	qS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	qT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2221(m, ao, qS, qT, qU)
	a = m.M
	goto b0
aF:
	d9 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d9
	if d9 != 0 {
		goto b3
	}
	bt = 53
	bu = 0
	goto i
b1:
	qY = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[122])))
	d4 = Fn2214(m, D, qZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d4
	if d4 == 0 {
		d6 = D
		goto aC
	}
	jr = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[55])))
	q1 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[126])))
	q2 = m.Env.PyDict_SetItem(m, q0, q1, d4)
	a = m.M
	if q2 < 0 {
		d6 = D
		goto aC
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	js = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < js {
		goto aG
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = jt
	if jt != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ju = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ju {
		goto aH
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jv
	if jv != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aH:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bl
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2206(m, q3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn2206(m, q4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2206(m, q5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	goto aF
b2:
	bm = m.G1
	Fn2217(m, bm+16692, 45, bm+1688)
	a = m.M
	Fn2218(m, ap, b+40, b+52, b+56)
	a = m.M
	d7 = 48
	rb = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[126])))
	rc = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[125])))
	F = Fn2219(m, rb, rc)
	a = m.M
	if F == 0 {
		mT = d7
		goto U
	}
	jw = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[126])))
	re = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[58])))
	G = Fn2220(m, rd, re, F)
	a = m.M
	if G == 0 {
		fu = E
		fv = d7
		fw = F
		goto q
	}
	rf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	jx = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[55])))
	rh = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[126])))
	ri = m.Env.PyDict_SetItem(m, rg, rh, G)
	a = m.M
	if !(0 <= ri) {
		fu = G
		fv = d7
		fw = F
		goto q
	}
	jy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jy {
		goto aI
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jz
	if jz != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aI:
	jA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jA {
		goto aJ
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jB
	if jB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aJ:
	rj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2206(m, rj)
	a = m.M
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d8
	rk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2206(m, rk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8
	rl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2206(m, rl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d8
	rm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ro = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2221(m, ap, rm, rn, ro)
	a = m.M
	goto aF
b3:
	jC = 0
	H = 1
	bn = 53
	jD = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[127])))
	rq = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[128])))
	rr = m.Env.PyDict_SetItem(m, d9, rp, rq)
	a = m.M
	if !(jC <= rr) {
		c = 0
		d = bn
		e = jC
		f = H
		goto a
	}
	jE = m.G1
	ea = 0
	rs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rt = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[129])))
	ru = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[130])))
	rv = m.Env.PyDict_SetItem(m, rs, rt, ru)
	a = m.M
	if !(ea <= rv) {
		c = ea
		d = bn
		e = 0
		f = H
		goto a
	}
	aq = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[131])))
	rx = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[125])))
	ry = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[55])))
	rz = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[132])))
	eb = Fn2222(m, aq+666320, rw, rx, ry, rz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eb
	if eb == 0 {
		c = ea
		d = bn
		e = 0
		f = H
		goto a
	}
	rA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eb)
	a = m.M
	rB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(rB)+76)) = ec
	jF = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < jF {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = jF + 1
	ed = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jG = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < jG {
		goto s
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = jH
	if jH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
s:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ee
	jI = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[55])))
	rD = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[131])))
	rE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rF = m.Env.PyDict_SetItem(m, rC, rD, rE)
	a = m.M
	if !(ee <= rF) {
		c = 0
		d = bn
		e = ee
		f = H
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jJ = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < jJ {
		goto aK
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = jK
	if jK != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
aK:
	jL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jL
	eg = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eg
	eh = 59
	if eg == 0 {
		c = 0
		d = eh
		e = jL
		f = H
		goto a
	}
	jM = 0
	jN = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[133])))
	rH = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[82])))
	rI = m.Env.PyDict_SetItem(m, eg, rG, rH)
	a = m.M
	if !(jM <= rI) {
		c = 0
		d = eh
		e = jM
		f = H
		goto a
	}
	jO = m.G1
	ei = 0
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rK = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[129])))
	rL = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[134])))
	rM = m.Env.PyDict_SetItem(m, rJ, rK, rL)
	a = m.M
	if rM < ei {
		c = ei
		d = eh
		e = ei
		f = H
		goto a
	}
	ar = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[135])))
	rO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[125])))
	rP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[55])))
	rQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[136])))
	ej = Fn2222(m, ar+666336, rN, rO, rP, rQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ej
	if ej == 0 {
		bt = 59
		bu = 0
		goto i
	}
	rR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ej)
	a = m.M
	rS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(rS)+76)) = ek
	jP = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < jP {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = jP + 1
	el = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jQ = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < jQ {
		goto t
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = jR
	if jR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
t:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = em
	jS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[55])))
	rU = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[135])))
	rV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rW = m.Env.PyDict_SetItem(m, rT, rU, rV)
	a = m.M
	if !(em <= rW) {
		c = em
		d = 59
		e = 0
		f = 1
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jT = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < jT {
		goto aL
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = jU
	if jU != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
aL:
	jV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jV
	jW = m.Env.X_PyDict_NewPresized(m, int32(27))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jW
	if jW == 0 {
		bt = 85
		bu = jV
		goto i
	}
	as = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[137])))
	rY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[125])))
	rZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[55])))
	r0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[138])))
	eo = Fn2222(m, as+666352, rX, rY, rZ, r0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eo
	g = 1
	h = 85
	if eo != 0 {
		goto bY
	}
	ep = h
	eq = g
	goto o
bZ:
	er = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jZ = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < jZ {
		goto aM
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = j0
	if j0 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
aM:
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j1
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[122])))
	es = Fn2223(m, r7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = es
	if es == 0 {
		c = j1
		d = 86
		e = 0
		f = g
		goto a
	}
	j2 = 0
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r9 = m.G20
	sa = m.Env.PyDict_SetItem(m, r8, es, r9)
	a = m.M
	if !(j2 <= sa) {
		c = 0
		d = h
		e = j2
		f = g
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j3 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < j3 {
		goto aN
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = j4
	if j4 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
aN:
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j5
	sb = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[126])))
	eu = Fn2223(m, sc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eu
	if eu == 0 {
		c = j5
		d = 87
		e = 0
		f = g
		goto a
	}
	j6 = 0
	sd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	se = m.G20
	sf = m.Env.PyDict_SetItem(m, sd, eu, se)
	a = m.M
	if !(j6 <= sf) {
		c = 0
		d = h
		e = j6
		f = g
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j7 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < j7 {
		goto aO
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = j8
	if j8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
aO:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ew
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[76])))
	at = Fn2223(m, sh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	if at == ew {
		goto aP
	}
	si = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[139])))
	sj = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(sj)+72))
	if ka == 0 {
		goto b4
	}
	sk = m.T0[ka].(func(*base.Module, int32, int32) int32)(m, at, j9)
	a = m.M
	I = sk
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	if I == 0 {
		goto aP
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kb = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < kb {
		goto aQ
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = kc
	if kc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
aQ:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kd
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[131])))
	ey = Fn2223(m, sn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ey
	if ey != 0 {
		goto b6
	}
	c = 0
	d = 88
	e = kd
	f = g
	goto a
aP:
	c = ew
	d = 88
	e = 0
	f = g
	goto a
b4:
	sl = m.Env.PyObject_GetAttr(m, at, j9)
	a = m.M
	I = sl
	goto b5
b6:
	ke = 0
	so = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sp = m.Env.PyDict_SetItem(m, so, I, ey)
	a = m.M
	if !(ke <= sp) {
		c = 0
		d = h
		e = ke
		f = g
		goto a
	}
	kf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kf {
		goto aR
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kg
	if kg != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aR:
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kh
	ez = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ki = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ki {
		goto aS
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = kj
	if kj != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
aS:
	kk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kk
	sq = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[76])))
	au = Fn2223(m, sr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	if au == kk {
		goto aT
	}
	ss = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[76])))
	st = *(*int32)(unsafe.Add(a, uint32(au)+4))
	km = *(*int32)(unsafe.Add(a, uint32(st)+72))
	if km == 0 {
		goto b7
	}
	su = m.T0[km].(func(*base.Module, int32, int32) int32)(m, au, kl)
	a = m.M
	J = su
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	if J == 0 {
		goto aT
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kn = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < kn {
		goto aU
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = ko
	if ko != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
aU:
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kp
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[131])))
	eB = Fn2223(m, sx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eB
	if eB != 0 {
		goto b9
	}
	c = 0
	d = 89
	e = kp
	f = g
	goto a
aT:
	c = kh
	d = 89
	e = 0
	f = g
	goto a
b7:
	sv = m.Env.PyObject_GetAttr(m, au, kl)
	a = m.M
	J = sv
	goto b8
b9:
	kq = 0
	sy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sz = m.Env.PyDict_SetItem(m, sy, J, eB)
	a = m.M
	if !(kq <= sz) {
		c = 0
		d = h
		e = kq
		f = g
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kr {
		goto aV
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ks
	if ks != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aV:
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kt
	eC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ku = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < ku {
		goto aW
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = kv
	if kv != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
aW:
	kw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kw
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[76])))
	av = Fn2223(m, sB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	if av == kw {
		goto aX
	}
	sC = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[140])))
	sD = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(sD)+72))
	if ky == 0 {
		goto ca
	}
	sE = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, av, kx)
	a = m.M
	K = sE
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	if K == 0 {
		goto aX
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kz = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < kz {
		goto aY
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = kA
	if kA != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
aY:
	kB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kB
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[131])))
	eE = Fn2223(m, sH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eE
	if eE != 0 {
		goto cc
	}
	c = 0
	d = 90
	e = kB
	f = g
	goto a
aX:
	c = kt
	d = 90
	e = 0
	f = g
	goto a
ca:
	sF = m.Env.PyObject_GetAttr(m, av, kx)
	a = m.M
	K = sF
	goto cb
cc:
	kC = 0
	sI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sJ = m.Env.PyDict_SetItem(m, sI, K, eE)
	a = m.M
	if !(kC <= sJ) {
		c = 0
		d = h
		e = kC
		f = g
		goto a
	}
	kD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kD {
		goto aZ
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kE
	if kE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aZ:
	kF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kF
	eF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kG = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < kG {
		goto a0
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = kH
	if kH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
a0:
	kI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kI
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[76])))
	aw = Fn2223(m, sL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	if aw == kI {
		goto a1
	}
	sM = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[141])))
	sN = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(sN)+72))
	if kK == 0 {
		goto cd
	}
	sO = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, aw, kJ)
	a = m.M
	L = sO
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	if L == 0 {
		goto a1
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kL = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < kL {
		goto a2
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = kM
	if kM != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
a2:
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kN
	ax = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[137])))
	sR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[125])))
	sS = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[55])))
	sT = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[142])))
	eH = Fn2222(m, ax+666368, sQ, sR, sS, sT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eH
	if eH != 0 {
		goto cf
	}
	c = 0
	d = 91
	e = kN
	f = g
	goto a
a1:
	c = kF
	d = 91
	e = 0
	f = g
	goto a
cd:
	sP = m.Env.PyObject_GetAttr(m, aw, kJ)
	a = m.M
	L = sP
	goto ce
cf:
	sU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eH)
	a = m.M
	kO = 0
	sV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	sX = m.Env.PyDict_SetItem(m, sV, L, sW)
	a = m.M
	if !(kO <= sX) {
		c = 0
		d = h
		e = kO
		f = g
		goto a
	}
	kP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kP {
		goto a3
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kQ
	if kQ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a3:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kR = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < kR {
		goto a4
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kS
	if kS != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[82])))
	kT = Fn2223(m, sZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kT
	if kT == 0 {
		c = eI
		d = 92
		e = 0
		f = g
		goto a
	}
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[135])))
	S = Fn2223(m, s1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	if S == 0 {
		c = eI
		d = 92
		e = 0
		f = g
		goto a
	}
	kU = 0
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	s4 = m.Env.PyDict_SetItem(m, s2, s3, S)
	a = m.M
	if !(kU <= s4) {
		c = 0
		d = h
		e = kU
		f = g
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kV = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < kV {
		goto a5
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = kW
	if kW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
a5:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eL
	kX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kX {
		goto a6
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = kY
	if kY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a6:
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[84])))
	T = Fn2223(m, s6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	if T == 0 {
		c = eL
		d = 93
		e = 0
		f = g
		goto a
	}
	ay = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[137])))
	s8 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[125])))
	s9 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[55])))
	ta = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[143])))
	eM = Fn2222(m, ay+666384, s7, s8, s9, ta)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eM
	if eM == 0 {
		c = eL
		d = 93
		e = 0
		f = g
		goto a
	}
	tb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eM)
	a = m.M
	kZ = 0
	tc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	td = *(*int32)(unsafe.Add(a, uint32(b)+52))
	te = m.Env.PyDict_SetItem(m, tc, T, td)
	a = m.M
	if !(kZ <= te) {
		c = 0
		d = h
		e = kZ
		f = g
		goto a
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < k0 {
		goto a7
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = k1
	if k1 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a7:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k2 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < k2 {
		goto a8
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = k3
	if k3 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
a8:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k4
	tf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tg = m.G30
	th = m.G48
	ti = m.Env.PyDict_SetItem(m, tf, th, tg)
	a = m.M
	if !(k4 <= ti) {
		c = eN
		d = h
		e = 0
		f = g
		goto a
	}
	tj = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[79])))
	eP = Fn2223(m, tk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eP
	if eP == 0 {
		c = eN
		d = 95
		e = 0
		f = g
		goto a
	}
	k5 = 0
	tl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tm = m.G30
	tn = m.Env.PyDict_SetItem(m, tl, eP, tm)
	a = m.M
	if !(k5 <= tn) {
		c = 0
		d = h
		e = k5
		f = g
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k6 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < k6 {
		goto a9
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = k7
	if k7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
a9:
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k8
	to = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[95])))
	eR = Fn2223(m, tp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR
	if eR == 0 {
		c = k8
		d = 96
		e = 0
		f = g
		goto a
	}
	k9 = 0
	tq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tr = m.G30
	ts = m.Env.PyDict_SetItem(m, tq, eR, tr)
	a = m.M
	if !(k9 <= ts) {
		c = 0
		d = h
		e = k9
		f = g
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	la = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < la {
		goto ba
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = lb
	if lb != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
ba:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lc
	tt = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[86])))
	eT = Fn2223(m, tu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eT
	if eT == 0 {
		c = lc
		d = 97
		e = 0
		f = g
		goto a
	}
	ld = 0
	tv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tw = m.G20
	tx = m.Env.PyDict_SetItem(m, tv, eT, tw)
	a = m.M
	if !(ld <= tx) {
		c = 0
		d = h
		e = ld
		f = g
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	le = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < le {
		goto bb
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = lf
	if lf != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
bb:
	lg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lg
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[144])))
	eV = Fn2223(m, tz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eV
	if eV == 0 {
		c = lg
		d = 98
		e = 0
		f = g
		goto a
	}
	lh = 0
	tA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tB = m.G20
	tC = m.Env.PyDict_SetItem(m, tA, eV, tB)
	a = m.M
	if !(lh <= tC) {
		c = 0
		d = h
		e = lh
		f = g
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	li = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < li {
		goto bc
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = lj
	if lj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
bc:
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lk
	tD = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[87])))
	eX = Fn2223(m, tE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eX
	if eX == 0 {
		c = lk
		d = 99
		e = 0
		f = g
		goto a
	}
	ll = 0
	tF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tG = m.G20
	tH = m.Env.PyDict_SetItem(m, tF, eX, tG)
	a = m.M
	if !(ll <= tH) {
		c = 0
		d = h
		e = ll
		f = g
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lm = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < lm {
		goto bd
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = ln
	if ln != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
bd:
	lo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lo
	tI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[145])))
	eZ = Fn2223(m, tJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eZ
	if eZ == 0 {
		c = lo
		d = 100
		e = 0
		f = g
		goto a
	}
	lp = 0
	tK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tL = m.G20
	tM = m.Env.PyDict_SetItem(m, tK, eZ, tL)
	a = m.M
	if !(lp <= tM) {
		c = 0
		d = h
		e = lp
		f = g
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lq = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < lq {
		goto be
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = lr
	if lr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
be:
	ls = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ls
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[88])))
	e1 = Fn2223(m, tO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e1
	if e1 == 0 {
		c = ls
		d = 101
		e = 0
		f = g
		goto a
	}
	lt = 0
	tP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tQ = m.G20
	tR = m.Env.PyDict_SetItem(m, tP, e1, tQ)
	a = m.M
	if !(lt <= tR) {
		c = 0
		d = h
		e = lt
		f = g
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lu = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < lu {
		goto bf
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = lv
	if lv != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
bf:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lw
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[146])))
	e3 = Fn2223(m, tT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e3
	if e3 == 0 {
		c = lw
		d = 102
		e = 0
		f = g
		goto a
	}
	lx = 0
	tU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tV = m.G20
	tW = m.Env.PyDict_SetItem(m, tU, e3, tV)
	a = m.M
	if !(lx <= tW) {
		c = 0
		d = h
		e = lx
		f = g
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ly = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < ly {
		goto bg
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = lz
	if lz != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
bg:
	lA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lA
	tX = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[111])))
	e5 = Fn2223(m, tY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e5
	if e5 == 0 {
		c = lA
		d = 103
		e = 0
		f = g
		goto a
	}
	lB = 0
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t0 = m.G20
	t1 = m.Env.PyDict_SetItem(m, tZ, e5, t0)
	a = m.M
	if !(lB <= t1) {
		c = 0
		d = h
		e = lB
		f = g
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lC = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < lC {
		goto bh
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = lD
	if lD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
bh:
	lE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lE
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[90])))
	e7 = Fn2223(m, t3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e7
	if e7 == 0 {
		c = lE
		d = 104
		e = 0
		f = g
		goto a
	}
	lF = 0
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t5 = m.G20
	t6 = m.Env.PyDict_SetItem(m, t4, e7, t5)
	a = m.M
	if !(lF <= t6) {
		c = 0
		d = h
		e = lF
		f = g
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lG = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < lG {
		goto bi
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = lH
	if lH != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
bi:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e9
	t7 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[93])))
	lI = Fn2223(m, t8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lI
	if lI == 0 {
		c = e9
		d = 105
		e = 0
		f = g
		goto a
	}
	az = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[137])))
	ua = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[125])))
	ub = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[55])))
	uc = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[147])))
	N = Fn2222(m, az+666400, t9, ua, ub, uc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	if N == 0 {
		c = e9
		d = 105
		e = 0
		f = g
		goto a
	}
	ud = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	lJ = 0
	ue = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ug = m.Env.PyDict_SetItem(m, ue, uf, N)
	a = m.M
	if !(lJ <= ug) {
		c = 0
		d = h
		e = lJ
		f = g
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lK = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < lK {
		goto bj
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = lL
	if lL != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
bj:
	lM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lN {
		goto bk
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lO
	if lO != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bk:
	uh = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[113])))
	U = Fn2223(m, ui)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	if U == 0 {
		c = lM
		d = 106
		e = 0
		f = g
		goto a
	}
	fb = 0
	uj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uk = m.G20
	ul = m.Env.PyDict_SetItem(m, uj, U, uk)
	a = m.M
	if !(fb <= ul) {
		c = fb
		d = h
		e = 0
		f = g
		goto a
	}
	lP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lP {
		goto bl
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lQ
	if lQ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bl:
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[115])))
	V = Fn2223(m, un)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	if V == 0 {
		c = fb
		d = 107
		e = 0
		f = g
		goto a
	}
	lR = 0
	uo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	up = m.G20
	uq = m.Env.PyDict_SetItem(m, uo, V, up)
	a = m.M
	if !(lR <= uq) {
		c = 0
		d = h
		e = lR
		f = g
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lS {
		goto bm
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lT
	if lT != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bm:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	ur = *(*int32)(unsafe.Add(a, uint32(b)+56))
	us = m.G30
	ut = m.G47
	uu = m.Env.PyDict_SetItem(m, ur, ut, us)
	a = m.M
	if !(bo <= uu) {
		c = bo
		d = h
		e = 0
		f = g
		goto a
	}
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[100])))
	W = Fn2223(m, uw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	if W == 0 {
		c = bo
		d = 109
		e = 0
		f = g
		goto a
	}
	fc = 0
	ux = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uy = m.G20
	uz = m.Env.PyDict_SetItem(m, ux, W, uy)
	a = m.M
	if !(fc <= uz) {
		c = fc
		d = h
		e = 0
		f = g
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lU {
		goto bn
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lV
	if lV != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bn:
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[118])))
	X = Fn2223(m, uB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	if X == 0 {
		c = fc
		d = 110
		e = 0
		f = g
		goto a
	}
	fd = 0
	uC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uD = m.G20
	uE = m.Env.PyDict_SetItem(m, uC, X, uD)
	a = m.M
	if !(fd <= uE) {
		c = fd
		d = h
		e = 0
		f = g
		goto a
	}
	lW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lW {
		goto bo
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lX
	if lX != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bo:
	uF = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[110])))
	Y = Fn2223(m, uG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	if Y == 0 {
		c = fd
		d = 111
		e = 0
		f = g
		goto a
	}
	lY = 0
	uH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uI = m.G20
	uJ = m.Env.PyDict_SetItem(m, uH, Y, uI)
	a = m.M
	if !(lY <= uJ) {
		c = 0
		d = h
		e = lY
		f = g
		goto a
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lZ {
		goto bp
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = l1
	if l1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bp:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fe
	l2 = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[55])))
	uL = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[148])))
	uM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uN = m.Env.PyDict_SetItem(m, uK, uL, uM)
	a = m.M
	if !(fe <= uN) {
		c = fe
		d = 84
		e = 0
		f = g
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l3 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < l3 {
		goto bq
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = l4
	if l4 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
bq:
	l5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	fg = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fg
	if fg == 0 {
		bt = 115
		bu = l5
		goto i
	}
	l6 = 0
	i = 1
	bp = 115
	l7 = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[149])))
	uP = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[150])))
	uQ = m.Env.PyDict_SetItem(m, fg, uO, uP)
	a = m.M
	if !(l6 <= uQ) {
		c = 0
		d = bp
		e = l6
		f = i
		goto a
	}
	l8 = m.G1
	fh = 0
	uR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uS = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[129])))
	uT = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[151])))
	uU = m.Env.PyDict_SetItem(m, uR, uS, uT)
	a = m.M
	if !(fh <= uU) {
		c = fh
		d = bp
		e = 0
		f = i
		goto a
	}
	aA = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[152])))
	uW = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[125])))
	uX = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[55])))
	uY = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[153])))
	w = Fn2222(m, aA+666416, uV, uW, uX, uY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	if w == 0 {
		c = fh
		d = bp
		e = 0
		f = i
		goto a
	}
	uZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = fi
	l9 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < l9 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = l9 + 1
	fj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ma = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < ma {
		goto u
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = mb
	if mb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
u:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fk
	mc = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[55])))
	u1 = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[152])))
	u2 = m.Env.PyDict_SetItem(m, u0, u1, w)
	a = m.M
	if !(fk <= u2) {
		c = 0
		d = bp
		e = fk
		f = i
		goto a
	}
	md = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < md {
		goto br
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = me
	if me != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
br:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	u3 = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[152])))
	mf = Fn2223(m, u4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mf
	br = 126
	if mf == 0 {
		c = bq
		d = br
		e = 0
		f = i
		goto a
	}
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[148])))
	aB = Fn2223(m, u6)
	a = m.M
	if aB == 0 {
		c = bq
		d = br
		e = 0
		f = i
		goto a
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Z = Fn2224(m, u8, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2206(m, u9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	mg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mg {
		goto bs
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mh
	if mh != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bs:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mi = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < mi {
		goto bt
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = mj
	if mj != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
bt:
	mk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mk
	if Z == 0 {
		c = 0
		d = br
		e = mk
		f = i
		goto a
	}
	fm = 0
	ml = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[55])))
	vb = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[154])))
	vc = m.Env.PyDict_SetItem(m, va, vb, Z)
	a = m.M
	if !(fm <= vc) {
		c = fm
		d = br
		e = 0
		f = i
		goto a
	}
	mm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mm {
		goto bu
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mn
	if mn != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bu:
	j = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	n = 129
	if j == 0 {
		c = fm
		d = n
		e = 0
		f = i
		goto a
	}
	mo = 0
	mp = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[155])))
	ve = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[156])))
	vf = m.Env.PyDict_SetItem(m, j, vd, ve)
	a = m.M
	if !(mo <= vf) {
		c = 0
		d = n
		e = mo
		f = i
		goto a
	}
	mq = 0
	mr = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[157])))
	vh = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[158])))
	vi = m.Env.PyDict_SetItem(m, j, vg, vh)
	a = m.M
	if !(mq <= vi) {
		c = 0
		d = n
		e = mq
		f = i
		goto a
	}
	ms = 0
	mt = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[159])))
	vk = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[160])))
	vl = m.Env.PyDict_SetItem(m, j, vj, vk)
	a = m.M
	if !(ms <= vl) {
		c = 0
		d = n
		e = ms
		f = i
		goto a
	}
	mu = 0
	mv = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[161])))
	vn = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[162])))
	vo = m.Env.PyDict_SetItem(m, j, vm, vn)
	a = m.M
	if !(mu <= vo) {
		c = 0
		d = n
		e = mu
		f = i
		goto a
	}
	mw = 0
	mx = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[163])))
	vq = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[164])))
	vr = m.Env.PyDict_SetItem(m, j, vp, vq)
	a = m.M
	if !(mw <= vr) {
		c = 0
		d = n
		e = mw
		f = i
		goto a
	}
	my = 0
	mz = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[165])))
	vt = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[166])))
	vu = m.Env.PyDict_SetItem(m, j, vs, vt)
	a = m.M
	if !(my <= vu) {
		c = 0
		d = n
		e = my
		f = i
		goto a
	}
	mA = 0
	mB = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[167])))
	vw = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[168])))
	vx = m.Env.PyDict_SetItem(m, j, vv, vw)
	a = m.M
	if !(mA <= vx) {
		c = 0
		d = n
		e = mA
		f = i
		goto a
	}
	mC = 0
	mD = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[169])))
	vz = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[170])))
	vA = m.Env.PyDict_SetItem(m, j, vy, vz)
	a = m.M
	if !(mC <= vA) {
		c = 0
		d = n
		e = mC
		f = i
		goto a
	}
	mE = 0
	mF = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[171])))
	vC = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[172])))
	vD = m.Env.PyDict_SetItem(m, j, vB, vC)
	a = m.M
	if !(mE <= vD) {
		c = 0
		d = n
		e = mE
		f = i
		goto a
	}
	fn = 0
	mG = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[129])))
	vF = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[99])))
	vG = m.Env.PyDict_SetItem(m, j, vE, vF)
	a = m.M
	if !(fn <= vG) {
		c = fn
		d = n
		e = 0
		f = i
		goto a
	}
	aC = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[173])))
	vI = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[125])))
	vJ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[55])))
	vK = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[174])))
	fo = Fn2222(m, aC+666432, vH, vI, vJ, vK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fo
	if fo == 0 {
		c = fn
		d = n
		e = 0
		f = i
		goto a
	}
	vL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
	a = m.M
	vM = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fp = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(mH)+64)) = fp
	mI = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < mI {
		mJ = mH
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = mI + 1
	vN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mJ = vN
cg:
	*(*int32)(unsafe.Add(a, uint32(mJ)+76)) = j
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aD + 1
	if aD == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bs
	mK = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[55])))
	vP = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[173])))
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	vR = m.Env.PyDict_SetItem(m, vO, vP, vQ)
	a = m.M
	if vR < bs {
		c = bs
		d = n
		e = bs
		f = i
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mL = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < mL {
		goto bv
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = mM
	if mM != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
bv:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fr
	fs = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fs
	if fs == fr {
		p = fr
		goto b
	}
	mN = 0
	mO = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[176])))
	vT = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[177])))
	vU = m.Env.PyDict_SetItem(m, fs, vS, vT)
	a = m.M
	if vU < mN {
		p = mN
		goto b
	}
	mP = 0
	mQ = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[55])))
	vW = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[178])))
	vX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	vY = m.Env.PyDict_SetItem(m, vV, vW, vX)
	a = m.M
	if vY < mP {
		p = mP
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mR = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < mR {
		goto d
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = mS
	if mS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
	goto d
bz:
	wc = m.Env.PyErr_Occurred(m)
	a = m.M
	if wc != 0 {
		goto d
	}
	wd = m.G1
	we = m.G3
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	m.Env.PyErr_SetString(m, wf, wd+16687)
	a = m.M
	goto d
bB:
	nj = 0
	goto bC
}
func Fn2298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var j, p7, b, g6, g7, g8, p8, p9, qa, qb, g9, ha, hb, dw, hc, bv int32
	var hd, qc, bw, he, hf, qd, qe, c, b0, hg, qf, qg, qh, qi, hh, hi int32
	var hj, hk, hl, qj, hm, hn, dx, ho, hp, hq, hr, qk, ql, qm, qn, R int32
	var hs, qo, qp, dy, dz, ht, hu, dA, dB, hv, hw, b1, b2, qq, b3, qr int32
	var b4, hx, hy, hz, hA, hB, hC, hD, hE, qs, hF, qt, qu, qv, qw, dC int32
	var qx, qy, hG, hH, qz, dD, aq, hI, qA, hJ, hK, hL, qB, qC, dE, dF int32
	var hM, hN, qD, ar, bc, hO, b5, hP, hQ, qE, dG, as, at, G, qF, qG int32
	var qH, au, hR, hS, hT, J, hU, hV, k, qI, hW, qJ, qK, dH, dI, hX int32
	var hY, dJ, dK, dL, hZ, h0, b6, b7, qL, qM, qN, b8, h1, h2, h3, dM int32
	var h4, h5, b9, ca, dN, h6, h7, dO, h8, h9, f, g, ia, ib, qO, qP int32
	var qQ, qR, qS, dP, ic, id, d, ie, ig, qT, qU, qV, qW, qX, dQ, ih int32
	var ii, ij, e, ik, qY, dR, qZ, bx, il, im, q0, q1, q2, in, dS, io int32
	var ip, dT, iq, ir, is, it, iu, q3, by, iv, q4, iw, q5, q6, q7, cb int32
	var ix, iy, dU, iz, iA, bz, iB, dV, iC, q8, dW, q9, bA, iD, iE, ra int32
	var rb, rc, iF, dX, iG, iH, iI, rd, dY, re, bB, iJ, iK, rf, rg, rh int32
	var iL, dZ, iM, cc, ri, iN, rj, iO, rk, rl, d0, d1, d2, iP, iQ, d3 int32
	var rm, rn, d4, d5, iR, iS, d6, d7, d8, iT, iU, cd, ce, ro, rp, rq int32
	var cf, iV, iW, iX, d9, iY, iZ, i0, av, rr, rs, rt, ru, i1, i2, rv int32
	var cg, i3, i4, i5, rw, rx, ry, rz, ea, rA, rB, i6, i7, rC, eb, rD int32
	var bC, i8, i9, rE, rF, rG, ja, ec, jb, jc, rH, ed, rI, bD, jd, je int32
	var rJ, rK, rL, jf, ee, jg, jh, ji, ef, jj, jk, ch, rM, jl, rN, jm int32
	var rO, rP, ci, jn, rQ, rR, eg, jo, jp, eh, jq, jr, js, rS, rT, jt int32
	var ei, rU, ej, ju, rV, rW, bE, ek, jv, rX, rY, rZ, jw, r0, el, jx int32
	var jy, em, r1, r2, en, jz, jA, eo, jB, jC, cj, jD, jE, jF, bd, jG int32
	var jH, jI, jJ, r3, r4, H, jK, jL, ck, r5, r6, r7, r8, jM, jN, ep int32
	var jO, jP, bF, aw, r9, eq, jQ, jR, er, jS, jT, sa, jU, jV, ax, sb int32
	var es, jW, et, jX, jY, sc, jZ, j0, ab, eu, sd, j1, se, sf, sg, sh int32
	var si, j2, j3, j4, sj, j5, be, j6, j7, j8, j9, ka, kb, S, Z, cl int32
	var cm, bf, sk, sl, sm, T, kc, cn, kd, ke, kf, sn, so, kg, sp, kh int32
	var ki, sq, co, sr, ss, st, ay, su, sv, sw, sx, kj, kk, sy, cp, kl int32
	var km, kn, ko, sz, kp, kq, sA, bg, kr, ks, kt, ev, sB, sC, bG, sD int32
	var sE, ew, ex, ku, kv, ey, ez, eA, kw, kx, cq, cr, sF, sG, ac, ky int32
	var sH, sI, sJ, kz, kA, eB, kB, kC, cs, kD, ct, sK, sL, aa, sM, sN int32
	var eC, bh, kE, kF, eD, eE, kG, kH, az, cu, cv, sO, sP, bH, kI, sQ int32
	var kJ, sR, sS, eF, kK, kL, kM, kN, cw, bI, eG, sT, cx, cy, sU, eH int32
	var kO, kP, kQ, kR, sV, sW, kS, eI, kT, sX, sY, kU, eJ, sZ, s0, s1 int32
	var s2, kV, s3, s4, s5, s6, s7, s8, s9, ta, tb, eK, kW, kX, eL, kY int32
	var kZ, tc, td, eM, k0, eN, k1, k2, eO, k3, k4, k5, U, k6, te, tf int32
	var k7, k8, eP, k9, tg, la, eQ, th, cz, cA, bJ, ti, tj, lb, cB, tk int32
	var eR, lc, eS, ld, le, eT, cC, tl, eU, eV, lf, tm, tn, to, eW, eX int32
	var lg, lh, li, lj, eY, cD, tp, tq, bK, tr, ts, eZ, bL, lk, ll, e0 int32
	var e1, e2, lm, ln, bi, cE, cF, tt, aA, lo, tu, tv, lp, lq, e3, lr int32
	var ls, lt, lu, lv, lw, tw, e4, lx, ly, lz, bM, lA, tx, lB, e5, lC int32
	var lD, cG, cH, ty, tz, e6, e7, tA, lE, e8, lF, lG, e9, tB, tC, fa int32
	var fb, lH, lI, fc, fd, fe, lJ, lK, cI, cJ, tD, tE, tF, tG, ff, lL int32
	var lM, fg, lN, lO, lP, tH, tI, cK, fh, tJ, lQ, tK, tL, tM, tN, tO int32
	var lR, fi, lS, lT, lU, cL, tP, tQ, tR, ad, ae, N, tS, tT, tU, V int32
	var I, bN, tV, lV, tW, tX, fj, fk, lW, lX, fl, fm, fn, lY, lZ, cM int32
	var cN, tY, tZ, t0, t1, l9, fo, ma, mb, mc, fp, md, fq, me, mf, mg int32
	var fr, mh, mi, cO, t2, t3, bO, fs, t4, t5, ft, fu, mj, mk, fv, fw int32
	var fx, ml, mm, cP, cQ, t6, t7, t8, t9, mn, fy, mo, mp, mq, aB, ua int32
	var ub, uc, ud, mr, ms, ue, cR, mt, mu, mv, cS, mw, uf, ug, mx, fz int32
	var uh, bP, my, ui, uj, uk, fA, bQ, cT, ul, um, un, mz, bR, uo, up int32
	var uq, ur, bj, us, ut, uu, uv, uw, ux, mA, mB, fB, mC, uy, O, aC int32
	var uz, cU, fC, uA, uB, uC, uD, mD, fD, uE, uF, uG, mE, mF, fE, mG int32
	var uH, bk, mH, mI, uI, mJ, cV, uJ, uK, bS, mK, mL, bl, fF, cW, mM int32
	var mN, uL, uM, uN, uO, uP, uQ, bm, mO, mP, uR, uS, uT, fG, fH, cX int32
	var K, uU, uV, uW, uX, uY, uZ, u0, u1, u2, mQ, mR, u3, u4, u5, cY int32
	var u6, u7, u8, mS, mT, u9, fI, va, vb, vc, vd, ve, fJ, cZ, fK, vf int32
	var vg, bT, vh, vi, fL, fM, mU, mV, fN, fO, fP, mW, mX, c0, c1, vj int32
	var vk, af, mY, vl, fQ, vm, mZ, m0, fR, m1, m2, m3, m4, c2, m5, vn int32
	var vo, vp, m6, m7, m8, bn, fS, m9, na, fT, vq, vr, fU, fV, nb, nc int32
	var fW, fX, fY, nd, ne, c3, c4, vs, vt, vu, vv, nf, ng, nh, fZ, ni int32
	var nj, nk, nl, nm, f0, nn, no, np, ag, ah, f1, nq, nr, ns, nt, nu int32
	var f2, c5, bo, nv, nw, nx, ny, nz, nA, nB, nC, nD, f3, f4, nE, nF int32
	var nG, nH, nI, f5, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, W, c6, c7 int32
	var c8, X, P, bp, bq, nS, f6, c9, vw, nT, vx, nU, vy, vz, f7, nV int32
	var f8, nW, nX, f9, vA, vB, ga, gb, nY, nZ, gc, gd, ge, n0, n1, da int32
	var db, vC, vD, vE, dc, n2, n3, n4, gf, n5, n6, n7, br, gg, n8, vF int32
	var gh, vG, bU, n9, oa, vH, vI, vJ, ob, gi, dd, vK, vL, gj, gk, oc int32
	var od, gl, gm, gn, oe, of, de, df, vM, vN, bV, og, vO, oh, vP, vQ int32
	var dg, oi, oj, gp, ok, ol, gq, om, on, oo, op, oq, h, i, or, os int32
	var ot, gr, gs, gt, dh, vR, vS, gu, gv, ou, ov, gw, gx, gy, ow, ox int32
	var di, dj, vT, vU, bW, oy, vV, oz, vW, vX, dk, oA, oB, gz, oC, oD int32
	var gA, oE, oF, oG, oH, oI, oJ, gB, oK, Q, gC, gD, gE, gF, Y, dl int32
	var dm, dn, bX, do, dp, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV int32
	var oW, oX, oY, oZ, o0, o1, o2, o3, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, aD, gR, gS, gT, gU, gV, gW, ai, aj, ak, al, am, an int32
	var ao, o4, o5, o6, o7, o8, o9, pa, pb, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, pc, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, bs int32
	var bt, bu, pd, pe, pf, pg, ph, pi, L, pj, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, dq, pk int32
	var pl, dr, pm, pn, ds, po, pp, dt, pq, pr, du, ps, pt, dv, pu, pv int32
	var pw, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH int32
	var pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX int32
	var pY, pZ, p0, bY, ba, bb, bZ, ap, p1, p2, p3, p4, p5, p6 int32
	_, _, _ = qv, sg, tM
	j = 0
	p7 = m.G0
	b = p7 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	g6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g6 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g6 + 1
ci:
	g7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g7 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g7 + 1
cj:
	g8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < g8 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = g8 + 1
ck:
	p8 = m.G12
	if l7 == p8 {
		goto ar
	}
	p9 = m.G11
	if l7 == p9 {
		goto ar
	}
	qa = m.G5
	if l7 != qa {
		goto cl
	}
ar:
	qb = m.G12
	hb = base.B2i32(l7 == qb)
cm:
	if hb == 0 {
		goto cn
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l7)))
	if dw <= 1073741823 {
		goto co
	}
	c = l7
	b0 = dw
as:
	if 1073741823 < b0 {
		goto at
	}
	hg = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = hg
	if hg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	qf = m.G12
	if c == qf {
		goto au
	}
	qg = m.G11
	if c == qg {
		goto au
	}
	qh = m.G5
	if c != qh {
		goto cp
	}
au:
	qi = m.G12
	hj = base.B2i32(c == qi)
cq:
	if hj != 0 {
		goto cr
	}
	hk = 0
	f = hk
	g = hk
cs:
	ia = m.G5
	if l1 == ia {
		d = ia
		goto j
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qO = m.G47
	if ib != qO {
		goto ct
	}
	d = l1
j:
	ie = m.G5
	if l2 == ie {
		e = ie
		goto k
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qT = m.G47
	if ig != qT {
		goto cu
	}
	e = l2
k:
	ik = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[55])))
	dR = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[108])))
	qZ = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, qY, dR, qZ)
	a = m.M
	if bx == 0 {
		goto cv
	}
	il = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < il {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = il + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	io = bx
cx:
	ip = m.Env.PyObject_IsInstance(m, l0, io)
	a = m.M
	if ip == -1 {
		goto av
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+172))
	iq = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < iq {
		goto aw
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = ir
	if ir != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
aw:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = is
	if ip == is {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l0
	it = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < it {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = it + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	iu = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q3
	by = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	if by == 0 {
		goto cA
	}
	iv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iv {
		iw = by
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = iv + 1
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	iw = q4
cB:
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[181])))
	q7 = m.Env.PyObject_VectorcallMethod(m, q6, b+48, int32(-2147483647), iw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q7
	cb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cb == 0 {
		goto r
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ix {
		goto r
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iy
	if iy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	iz = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < iz {
		goto ax
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = iA
	if iA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bz != 0 {
		goto cC
	}
cA:
	gR = d
	gS = e
	gT = 0
	gU = 244
	gV = f
	gW = g
ay:
	ai = gR
	aj = gS
	ak = gT
	al = gU
	am = gV
	an = 0
	ao = gW
c:
	o4 = ai
	o5 = aj
	o6 = ak
	o7 = al
	o8 = am
	o9 = 0
	pa = an
	pb = ao
cD:
	gX = o4
	gY = o5
	gZ = o6
	g0 = o7
	g1 = o8
	g2 = o9
	g3 = pa
	g4 = pb
	g5 = 0
az:
	pc = 0
	aE = gX
	aF = gY
	aG = gZ
	aH = g0
	aI = g1
	aJ = g2
	aK = g3
	aL = g4
	aM = g5
	aN = pc
	aO = pc
f:
	aP = 0
	n = aE
	o = aF
	p = c
	q = aG
	r = aH
	s = aI
	t = aJ
	u = aK
	v = aL
	w = aM
	x = aN
	y = aO
	z = aP
	A = aP
	B = aP
	C = aP
	D = aP
	E = aP
	F = aP
b:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dq == 0 {
		goto s
	}
	pk = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < pk {
		goto s
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = pl
	if pl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
s:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dr == 0 {
		goto t
	}
	pm = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < pm {
		goto t
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = pn
	if pn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
t:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ds == 0 {
		goto u
	}
	po = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < po {
		goto u
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = pp
	if pp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
u:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dt == 0 {
		goto v
	}
	pq = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < pq {
		goto v
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = pr
	if pr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
v:
	du = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if du == 0 {
		goto w
	}
	ps = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < ps {
		goto w
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = pt
	if pt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
w:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dv == 0 {
		goto x
	}
	pu = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < pu {
		goto x
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = pv
	if pv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
x:
	pw = m.G1
	Fn2217(m, pw+37891, r, pw+1688)
	a = m.M
	aQ = 0
	aR = n
	aS = o
	aT = b
	aU = p
	aV = q
	aW = s
	aX = t
	aY = u
	aZ = v
	a0 = w
	a1 = x
	a2 = y
	a3 = z
	a4 = A
	a5 = B
	a6 = C
	a7 = D
	a8 = E
	a9 = F
y:
	if aZ == 0 {
		goto z
	}
	px = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < px {
		goto z
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = py
	if py != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
z:
	if aW == 0 {
		goto A
	}
	pz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < pz {
		goto A
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = pA
	if pA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
A:
	if a9 == 0 {
		goto B
	}
	pB = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pB {
		goto B
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pC
	if pC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
B:
	if a8 == 0 {
		goto C
	}
	pD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < pD {
		goto C
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pE
	if pE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
C:
	if a7 == 0 {
		goto D
	}
	pF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < pF {
		goto D
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = pG
	if pG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
D:
	if a6 == 0 {
		goto E
	}
	pH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pH {
		goto E
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pI
	if pI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
E:
	if a5 == 0 {
		goto F
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pJ {
		goto F
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pK
	if pK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
F:
	if a4 == 0 {
		goto G
	}
	pL = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pL {
		goto G
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pM
	if pM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
G:
	if a3 == 0 {
		goto H
	}
	pN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < pN {
		goto H
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = pO
	if pO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
H:
	if a2 == 0 {
		goto I
	}
	pP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < pP {
		goto I
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = pQ
	if pQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
I:
	if a1 == 0 {
		goto J
	}
	pR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < pR {
		goto J
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = pS
	if pS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
J:
	if a0 == 0 {
		goto K
	}
	pT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < pT {
		goto K
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = pU
	if pU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
K:
	if aX == 0 {
		goto L
	}
	pV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < pV {
		goto L
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = pW
	if pW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
L:
	if aY == 0 {
		goto M
	}
	pX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < pX {
		goto M
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = pY
	if pY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
M:
	if aV == 0 {
		bY = aQ
		ba = aR
		bb = aS
		bZ = aT
		ap = aU
		goto l
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < pZ {
		bY = aQ
		ba = aR
		bb = aS
		bZ = aT
		ap = aU
		goto l
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = p0
	if p0 != 0 {
		bY = aQ
		ba = aR
		bb = aS
		bZ = aT
		ap = aU
		goto l
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	bY = aQ
	ba = aR
	bb = aS
	bZ = aT
	ap = aU
l:
	p1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < p1 {
		goto aA
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = p2
	if p2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aA:
	p3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < p3 {
		goto aB
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = p4
	if p4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aB:
	if ap == 0 {
		goto N
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < p5 {
		goto N
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = p6
	if p6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
N:
	m.G0 = bZ + 176
	return bY
aC:
	l = 0
	n = l1
	o = l2
	p = l7
	q = pj
	r = 231
	s = l
	t = l
	u = l
	v = l
	w = l
	x = l
	y = l
	z = l
	A = l
	B = l
	C = l
	D = l
	E = l
	F = l
	goto b
cl:
	g9 = 0
	ha = m.Env.PyObject_IsTrue(m, l7)
	a = m.M
	if ha < g9 {
		pj = g9
		goto aC
	}
	hb = ha
	goto cm
cn:
	bv = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bv
	if bv != 0 {
		goto cE
	}
	pj = 0
	goto aC
co:
	hc = dw + 1
	*(*int32)(unsafe.Add(a, uint32(l7))) = hc
	c = l7
	b0 = hc
	goto as
cE:
	hd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hd {
		bw = bv
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = hd + 1
	qc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bw = qc
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bw
	he = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < he {
		goto aD
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hf
	if hf != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	qd = *(*int32)(unsafe.Add(a, uint32(l7)))
	qe = *(*int32)(unsafe.Add(a, uint32(b)+172))
	c = qe
	b0 = qd
	goto as
aE:
	L = 0
	n = l1
	o = l2
	p = pe
	q = pf
	r = pg
	s = L
	t = ph
	u = pi
	v = L
	w = L
	x = L
	y = L
	z = L
	A = L
	B = L
	C = L
	D = L
	E = L
	F = L
	goto b
g:
	pd = 0
	pe = bs
	pf = bt
	pg = bu
	ph = pd
	pi = pd
	goto aE
cp:
	hh = 0
	hi = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if hh <= hi {
		hj = hi
		goto cq
	}
	bs = c
	bt = hh
	bu = 232
	goto g
O:
	aD = 0
	aQ = gG
	aR = gH
	aS = gI
	aT = b
	aU = c
	aV = gJ
	aW = gK
	aX = gL
	aY = gM
	aZ = gN
	a0 = gO
	a1 = gP
	a2 = gQ
	a3 = aD
	a4 = aD
	a5 = aD
	a6 = aD
	a7 = aD
	a8 = aD
	a9 = aD
	goto y
aF:
	o3 = 0
	gG = oU
	gH = oV
	gI = oW
	gJ = oX
	gK = oY
	gL = oZ
	gM = o0
	gN = o1
	gO = o2
	gP = o3
	gQ = o3
	goto O
aG:
	oU = oM
	oV = oN
	oW = oO
	oX = oP
	oY = oQ
	oZ = oR
	o0 = oS
	o1 = oT
	o2 = 0
	goto aF
m:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bX
	oL = 0
	oM = dl
	oN = dm
	oO = dn
	oP = bX
	oQ = do
	oR = oL
	oS = oL
	oT = dp
	goto aG
cr:
	hl = 0
	qj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hm = m.Env.PySequence_Contains(m, c, qj)
	a = m.M
	if !(hl <= hm) {
		bs = c
		bt = hl
		bu = 233
		goto g
	}
	if hm != 1 {
		goto cG
	}
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hn
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+52))
	hq = *(*int32)(unsafe.Add(a, uint32(ho)+56))
	if hq == hn {
		goto aH
	}
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	if hr == 0 {
		goto aH
	}
	qk = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, c, dx)
	a = m.M
	R = qk
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = R
	hs = 234
	if R != 0 {
		goto cH
	}
	bs = c
	bt = 0
	bu = hs
	goto g
cG:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hE
	qs = m.G5
	if c != qs {
		goto cI
	}
	hF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hF + 18391
	qt = m.G4
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = m.Env.PyErr_Format(m, qu, hF+95018, b+32)
	a = m.M
	qw = m.G5
	bs = qw
	bt = hE
	bu = 236
	goto g
aH:
	if hp == 0 {
		goto cJ
	}
	ql = *(*int32)(unsafe.Add(a, uint32(hp)+12))
	if ql != 0 {
		qm = Fn2287(m, c, dx)
		a = m.M
		R = qm
		goto aI
	}
cJ:
	qn = Fn2288(m, c, dx)
	a = m.M
	R = qn
	goto aI
cH:
	qo = *(*int32)(unsafe.Add(a, uint32(R)+4))
	qp = m.G21
	if qo == qp {
		goto cK
	}
	b1 = b + 52
	b2 = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	qq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qq
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	qr = Fn2224(m, b3, b1, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qr
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b4 == 0 {
		goto Q
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hx {
		goto Q
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hy
	if hy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
Q:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hA {
		goto aJ
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hB
	if hB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	hC = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if hC != 0 {
		goto cL
	}
	hD = 0
	pe = c
	pf = hD
	pg = hs
	ph = hz
	pi = hD
	goto aE
cK:
	dy = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < ht {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = ht + 1
cM:
	hu = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hu {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = hu + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dz
	dA = 2
	dB = b + 48
	hv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hv {
		b1 = dB
		b2 = dA
		goto P
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hw
	if hw != 0 {
		b1 = dB
		b2 = dA
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	b1 = dB
	b2 = dA
	goto P
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	bY = hC
	ba = l1
	bb = l2
	bZ = b
	ap = c
	goto l
cI:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qx = m.G9
	qy = m.G1
	if dC == qx {
		goto cO
	}
	hG = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[182])))
	hH = m.G32
	qz = base.B2i32(dC == hH)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = qz
	if dC == hH {
		goto aK
	}
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dD
	if hG == dD {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, hG, b+48, int32(-2147483647), int32(0))
	a = m.M
	if aq != 0 {
		goto cQ
	}
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hI
	bs = c
	bt = hI
	bu = 236
	goto g
aL:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b5 == 0 {
		goto R
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hP {
		goto R
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = hQ
	if hQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
R:
	qE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qE
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dG
	as = dG
	at = dG
cR:
	G = 0
	qF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	qG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	qH = Fn2286(m, qF, qG, b+160, b+164, b+168, hO)
	a = m.M
	switch qH + 1 {
	case 0:
		n = l1
		o = l2
		p = c
		q = G
		r = 236
		s = as
		t = G
		u = G
		v = at
		w = G
		x = G
		y = G
		z = G
		A = G
		B = G
		C = G
		D = G
		E = G
		F = G
		goto b
	case 1:
		goto cS
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if at == 0 {
		goto S
	}
	hR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hR {
		goto S
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hS
	if hS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
S:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hT
	J = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if as == hT {
		goto T
	}
	hU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hU {
		goto T
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hV
	if hV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
T:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	qI = m.Env.PyObject_IsInstance(m, l0, au)
	a = m.M
	switch qI + 1 {
	case 0:
		n = l1
		o = l2
		p = c
		q = k
		r = 237
		s = J
		t = k
		u = k
		v = au
		w = k
		x = k
		y = k
		z = k
		A = k
		B = k
		C = k
		D = k
		E = k
		F = k
		goto b
	case 1:
		as = J
		at = au
		goto cR
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hW {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = hW + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	qJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	qK = m.G21
	if qJ != qK {
		b6 = -2147483647
		b7 = b + 52
		goto U
	}
	dH = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < hX {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = hX + 1
cU:
	hY = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < hY {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = hY + 1
cV:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dI
	dK = 2
	dL = b + 48
	hZ = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < hZ {
		b6 = dK
		b7 = dL
		goto U
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = h0
	if h0 != 0 {
		b6 = dK
		b7 = dL
		goto U
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	b6 = dK
	b7 = dL
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	qL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qL
	qM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	qN = Fn2224(m, qM, b7, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = qN
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b8 == 0 {
		goto V
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < h1 {
		goto V
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = h2
	if h2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
V:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h3
	dM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	h4 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < h4 {
		goto aM
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = h5
	if h5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b9 != 0 {
		goto cW
	}
	gR = l1
	gS = l2
	gT = h3
	gU = 238
	gV = J
	gW = au
	goto ay
h:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ar
	if ar != 0 {
		hO = bc
		goto aL
	}
	bs = c
	bt = 0
	bu = 236
	goto g
cP:
	qD = m.Env.PyObject_GetIter(m, c)
	a = m.M
	ar = qD
	bc = dD
	goto h
cQ:
	hL = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	qB = m.G31
	if hL == qB {
		goto cX
	}
	qC = m.G30
	if hL != qC {
		goto cY
	}
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aq
	hO = 0
	goto aL
aK:
	qA = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = qA
	hJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hJ {
		ar = c
		bc = 1
		goto h
	}
	hK = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = hJ + hK
	ar = c
	bc = hK
	goto h
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	goto aK
cY:
	dE = m.Env.PyObject_GetIter(m, aq)
	a = m.M
	dF = 0
	hM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hM {
		ar = dE
		bc = dF
		goto h
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hN
	if hN != 0 {
		ar = dE
		bc = dF
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ar = dE
	bc = dF
	goto h
cS:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	h8 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < h8 {
		goto aN
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = h9
	if h9 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	f = as
	g = at
	goto cs
cW:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ca
	dN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	h6 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < h6 {
		dl = b9
		dm = l1
		dn = l2
		bX = ca
		do = J
		dp = au
		goto m
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = h7
	if h7 != 0 {
		dl = b9
		dm = l1
		dn = l2
		bX = ca
		do = J
		dp = au
		goto m
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	dl = b9
	dm = l1
	dn = l2
	bX = ca
	do = J
	dp = au
	goto m
ct:
	qP = m.G47
	qQ = m.Env.PyType_IsSubtype(m, ib, qP)
	a = m.M
	if qQ != 0 {
		d = l1
		goto j
	}
	qR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(qR)+87)))
	if qS&32 != 0 {
		d = l1
		goto j
	}
	dP = m.Env.PySet_New(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dP
	if dP == 0 {
		gR = l1
		gS = l2
		gT = 0
		gU = 240
		gV = f
		gW = g
		goto ay
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ic {
		goto aO
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = id
	if id != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	d = dP
	goto j
cu:
	qU = m.G47
	qV = m.Env.PyType_IsSubtype(m, ig, qU)
	a = m.M
	if qV != 0 {
		e = l2
		goto k
	}
	qW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(qW)+87)))
	if qX&32 != 0 {
		e = l2
		goto k
	}
	dQ = m.Env.PySet_New(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dQ
	if dQ == 0 {
		ih = 0
		ai = d
		aj = l2
		ak = ih
		al = 242
		am = f
		an = ih
		ao = g
		goto c
	}
	ii = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ii {
		goto aP
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ij
	if ij != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	e = dQ
	goto k
W:
	Y = 0
	n = d
	o = e
	p = c
	q = gC
	r = gD
	s = f
	t = Y
	u = gE
	v = g
	w = Y
	x = Y
	y = Y
	z = Y
	A = Y
	B = Y
	C = Y
	D = Y
	E = Y
	F = gF
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gB
	Q = 0
	aQ = oJ
	aR = d
	aS = e
	aT = b
	aU = c
	aV = Q
	aW = f
	aX = Q
	aY = gB
	aZ = g
	a0 = Q
	a1 = Q
	a2 = Q
	a3 = Q
	a4 = Q
	a5 = Q
	a6 = Q
	a7 = Q
	a8 = Q
	a9 = oK
	goto y
aR:
	vR = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	vS = m.G21
	if vR == vS {
		goto cZ
	}
	di = b + 48 | 4
	dj = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	vT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vT
	vU = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bW
	if bW == 0 {
		goto c0
	}
	oy = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < oy {
		oz = bW
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = oy + 1
	vV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oz = vV
c1:
	vW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	vX = m.Env.PyObject_Vectorcall(m, vW, di, dj, oz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vX
	dk = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dk == 0 {
		goto Y
	}
	oA = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < oA {
		goto Y
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = oB
	if oB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oC = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < oC {
		goto aS
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = oD
	if oD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	oE = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < oE {
		goto aT
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = oF
	if oF != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
aT:
	oG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if oH != 0 {
		oJ = oH
		gB = oG
		oK = bz
		goto aQ
	}
c0:
	oI = 0
	gC = oI
	gD = 253
	gE = oI
	gF = bz
	goto W
Z:
	gC = 0
	gD = gr
	gE = gs
	gF = gt
	goto W
cy:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iH
	iI = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[55])))
	dY = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[75])))
	re = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, rd, dY, re)
	a = m.M
	if bB == iH {
		goto c2
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iJ {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = iJ + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bB
	cc = bB
c4:
	ri = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[184])))
	rj = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(rj)+72))
	if iO == 0 {
		goto c5
	}
	rk = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, cc, iN)
	a = m.M
	d0 = rk
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d0
	d1 = 259
	if d0 == 0 {
		os = d1
		goto aU
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	iP = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < iP {
		goto aV
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = iQ
	if iQ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	rm = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	rn = m.G21
	if rm == rn {
		goto c7
	}
	cd = b + 52
	ce = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	ro = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ro
	rp = *(*int32)(unsafe.Add(a, uint32(b)+148))
	rq = Fn2224(m, rp, cd, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = rq
	cf = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cf == 0 {
		goto ab
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < iV {
		goto ab
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iW
	if iW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ab:
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iX
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	iY = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iY {
		goto aW
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = iZ
	if iZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
aW:
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i0
	av = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if av == i0 {
		h = d1
		i = iX
		goto a
	}
	rr = m.G12
	if av == rr {
		goto aX
	}
	rs = m.G11
	if av == rs {
		goto aX
	}
	rt = m.G5
	if av != rt {
		goto c8
	}
aX:
	ru = m.G12
	cg = av
	i3 = base.B2i32(av != ru)
c9:
	i4 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < i4 {
		goto aY
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = i5
	if i5 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if i3 != 0 {
		goto da
	}
	rw = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[70])))
	if rx == 0 {
		goto aZ
	}
	ry = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+84))
	if -1 < rz {
		goto aZ
	}
	ea = 0
	rA = m.G51
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	Fn2299(m, rB, ea)
	a = m.M
	ai = d
	aj = e
	ak = ea
	al = 260
	am = f
	an = ea
	ao = g
	goto c
cC:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dV
	iC = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[55])))
	dW = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[173])))
	q9 = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, q8, dW, q9)
	a = m.M
	if bA == dV {
		goto db
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iD {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = iD + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bA
	dh = bA
	goto aR
a0:
	ai = d
	aj = e
	ak = 0
	al = 243
	am = f
	an = iB
	ao = g
	goto c
av:
	iB = 0
	goto a0
cv:
	im = m.Env.PyErr_Occurred(m)
	a = m.M
	if im == 0 {
		goto a1
	}
	q0 = m.G15
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q2 = m.Env.PyErr_GivenExceptionMatches(m, im, q1)
	a = m.M
	if q2 != 0 {
		goto dd
	}
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = in
	iB = in
	goto a0
a1:
	dS = Fn2232(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dS
	if dS == 0 {
		goto av
	}
	io = dS
	goto cx
dd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
db:
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE == 0 {
		goto a2
	}
	ra = m.G15
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	rc = m.Env.PyErr_GivenExceptionMatches(m, iE, rb)
	a = m.M
	if rc != 0 {
		goto de
	}
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iF
	iG = iF
df:
	gr = 253
	gs = iG
	gt = bz
	goto Z
a2:
	dX = Fn2232(m, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dX
	if dX != 0 {
		dh = dX
		goto aR
	}
	iG = 0
	goto df
de:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
c2:
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK == 0 {
		goto a3
	}
	rf = m.G15
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	rh = m.Env.PyErr_GivenExceptionMatches(m, iK, rg)
	a = m.M
	if rh != 0 {
		goto dg
	}
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iL
	iM = iL
dh:
	ai = d
	aj = e
	ak = 0
	al = 259
	am = f
	an = iM
	ao = g
	goto c
a3:
	dZ = Fn2232(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dZ
	if dZ != 0 {
		cc = dZ
		goto c4
	}
	iM = 0
	goto dh
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
c5:
	rl = m.Env.PyObject_GetAttr(m, cc, iN)
	a = m.M
	d0 = rl
	goto c6
aU:
	ot = 0
	ai = d
	aj = e
	ak = ot
	al = os
	am = f
	an = ot
	ao = g
	goto c
c7:
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < iR {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = iR + 1
di:
	iS = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < iS {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = iS + 1
dj:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d5
	d7 = 2
	d8 = b + 48
	iT = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < iT {
		cd = d8
		ce = d7
		goto aa
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = iU
	if iU != 0 {
		cd = d8
		ce = d7
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	cd = d8
	ce = d7
	goto aa
a:
	or = 0
	o4 = d
	o5 = e
	o6 = or
	o7 = h
	o8 = f
	o9 = i
	pa = or
	pb = g
	goto cD
c8:
	i1 = 0
	i2 = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	if i2 < i1 {
		h = d1
		i = i1
		goto a
	}
	rv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cg = rv
	i3 = base.B2i32(i2 == 0)
	goto c9
a4:
	vw = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[185])))
	vx = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(vx)+72))
	if nU == 0 {
		goto dk
	}
	vy = m.T0[nU].(func(*base.Module, int32, int32) int32)(m, c9, nT)
	a = m.M
	f7 = vy
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f7
	nV = 261
	if f7 == 0 {
		os = nV
		goto aU
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	nW = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < nW {
		goto a5
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = nX
	if nX != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vA = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	vB = m.G21
	if vA == vB {
		goto dm
	}
	da = b + 52
	db = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	vC = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vC
	vD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vE = Fn2224(m, vD, da, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vE
	dc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dc == 0 {
		goto ad
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < n2 {
		goto ad
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = n3
	if n3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
ad:
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n4
	gf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	n5 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < n5 {
		goto a6
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = n6
	if n6 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
a6:
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n7
	br = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if br == n7 {
		h = nV
		i = n4
		goto a
	}
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gg
	n8 = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[55])))
	gh = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[173])))
	vG = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, vF, gh, vG)
	a = m.M
	if bU == gg {
		goto dn
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < n9 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = n9 + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bU
	dd = bU
dp:
	vK = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	vL = m.G21
	if vK == vL {
		goto dq
	}
	de = b + 48 | 4
	df = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = br
	vM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vM
	vN = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bV
	if bV == 0 {
		goto dr
	}
	og = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < og {
		oh = bV
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = og + 1
	vO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	oh = vO
ds:
	vP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	vQ = m.Env.PyObject_Vectorcall(m, vP, de, df, oh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vQ
	dg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dg == 0 {
		goto af
	}
	oi = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < oi {
		goto af
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = oj
	if oj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gp = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ok = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < ok {
		goto a7
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = ol
	if ol != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	gq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	om = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < om {
		goto a8
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = on
	if on != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
a8:
	oo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if op != 0 {
		oJ = op
		gB = oo
		oK = br
		goto aQ
	}
dr:
	oq = 0
	gC = oq
	gD = 262
	gE = oq
	gF = br
	goto W
da:
	jc = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[55])))
	ed = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[84])))
	rI = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, rH, ed, rI)
	a = m.M
	if bD == 0 {
		goto dt
	}
	jd = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jd {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = jd + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bD
	jh = bD
dv:
	ji = m.Env.PyObject_IsInstance(m, l0, jh)
	a = m.M
	if ji != -1 {
		goto dw
	}
	h = 273
	i = 0
	goto a
aZ:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i6
	i7 = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[55])))
	eb = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[75])))
	rD = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, rC, eb, rD)
	a = m.M
	if bC == i6 {
		goto dx
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < i8 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = i8 + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bC
	c9 = bC
	goto a4
dx:
	i9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i9 == 0 {
		goto a9
	}
	rE = m.G15
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = m.Env.PyErr_GivenExceptionMatches(m, i9, rF)
	a = m.M
	if rG != 0 {
		goto dz
	}
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ja
	jb = ja
dA:
	ai = d
	aj = e
	ak = 0
	al = 261
	am = f
	an = jb
	ao = g
	goto c
a9:
	ec = Fn2232(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ec
	if ec != 0 {
		c9 = ec
		goto a4
	}
	jb = 0
	goto dA
dz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
dt:
	je = m.Env.PyErr_Occurred(m)
	a = m.M
	if je == 0 {
		goto ba
	}
	rJ = m.G15
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rL = m.Env.PyErr_GivenExceptionMatches(m, je, rK)
	a = m.M
	if rL != 0 {
		goto dB
	}
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jf
	jg = jf
dC:
	ai = d
	aj = e
	ak = 0
	al = 273
	am = f
	an = jg
	ao = g
	goto c
ba:
	ee = Fn2232(m, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ee
	if ee != 0 {
		jh = ee
		goto dv
	}
	jg = 0
	goto dC
dB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ba
dw:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jj = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < jj {
		goto bb
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = jk
	if jk != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bb:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ch
	if ji == ch {
		goto dD
	}
	rM = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[187])))
	rN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(rN)+72))
	if jm == 0 {
		goto dE
	}
	rO = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, l0, jl)
	a = m.M
	ci = rO
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ci
	jn = 0
	if ci != 0 {
		goto dG
	}
	h = 274
	i = jn
	goto a
ag:
	dl = f6
	dm = d
	dn = e
	bX = 0
	do = f
	dp = g
	goto m
i:
	nS = 0
	oM = bp
	oN = d
	oO = e
	oP = nS
	oQ = f
	oR = bq
	oS = nS
	oT = g
	goto aG
dD:
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[91])))
	eg = Fn2223(m, rR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eg
	jo = 275
	if eg == 0 {
		h = jo
		i = ch
		goto a
	}
	jp = m.Env.PyObject_IsInstance(m, l0, eg)
	a = m.M
	if jp == -1 {
		h = jo
		i = ch
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jq = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < jq {
		goto bc
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = jr
	if jr != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bc:
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = js
	if jp == js {
		goto dH
	}
	rS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rT = m.G20
	if rS != rT {
		goto dI
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jt {
		f6 = l0
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jt + 1
	f6 = l0
	goto ag
dE:
	rP = m.Env.PyObject_GetAttr(m, l0, jl)
	a = m.M
	ci = rP
	goto dF
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	bp = ci
	bq = jn
	goto i
dH:
	rU = m.G5
	ej = *(*int32)(unsafe.Add(a, uint32(rU)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < ju {
		bE = ej
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = ju + 1
	rV = m.G5
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+4))
	bE = rW
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bE
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(ek)+84))
	if jv&268435456 != 0 {
		bd = bE
		goto n
	}
	rX = m.G33
	if ek == rX {
		bd = bE
		goto n
	}
	if jv&16777216 != 0 {
		bd = bE
		goto n
	}
	rY = m.G33
	rZ = m.Env.PyType_IsSubtype(m, ek, rY)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if rZ != 0 {
		bd = jw
		goto n
	}
	r0 = m.Env.PyObject_IsInstance(m, l0, jw)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jx = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < jx {
		goto bd
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = jy
	if jy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
bd:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = em
	if r0 != 0 {
		goto be
	}
	r1 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[116])))
	en = Fn2223(m, r2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = en
	jz = 279
	if en == 0 {
		h = jz
		i = em
		goto a
	}
	jA = m.Env.PyObject_IsInstance(m, l0, en)
	a = m.M
	if jA == -1 {
		h = jz
		i = em
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jB = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < jB {
		goto bf
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = jC
	if jC != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bf:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cj
	if jA == cj {
		goto dK
	}
	jD = m.G5
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < jE {
		bp = jD
		bq = cj
		goto i
	}
	jF = m.G5
	*(*int32)(unsafe.Add(a, uint32(jF))) = jE + 1
	bp = jF
	bq = cj
	goto i
dI:
	ei = m.Env.PyObject_Str(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ei
	if ei != 0 {
		f6 = ei
		goto ag
	}
	h = 276
	i = 0
	goto a
dK:
	r3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(r3)+87)))
	if r4&32 == 0 {
		goto dL
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = H
	jK = 0
	if H != 0 {
		goto dM
	}
	h = 282
	i = jK
	goto a
be:
	jI = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jJ {
		bp = l0
		bq = jI
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jJ + 1
	bp = l0
	bq = jI
	goto i
n:
	jG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jG {
		goto bg
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jH
	if jH != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto be
bh:
	P = 0
	n = d
	o = e
	p = c
	q = P
	r = 283
	s = f
	t = jK
	u = P
	v = g
	w = P
	x = P
	y = P
	z = P
	A = P
	B = P
	C = P
	D = P
	E = H
	F = P
	goto b
o:
	X = 0
	n = d
	o = e
	p = c
	q = X
	r = c6
	s = f
	t = c7
	u = X
	v = g
	w = X
	x = X
	y = X
	z = X
	A = X
	B = X
	C = X
	D = c8
	E = H
	F = X
	goto b
bi:
	W = 0
	n = d
	o = e
	p = c
	q = W
	r = 287
	s = f
	t = bF
	u = W
	v = g
	w = W
	x = W
	y = W
	z = W
	A = W
	B = W
	C = W
	D = ax
	E = H
	F = W
	goto b
bj:
	n = d
	o = e
	p = c
	q = nJ
	r = nK
	s = f
	t = nL
	u = nM
	v = g
	w = nN
	x = nO
	y = nP
	z = nQ
	A = nR
	B = cn
	C = T
	D = ab
	E = H
	F = 0
	goto b
bk:
	f5 = 0
	nJ = nF
	nK = nG
	nL = nH
	nM = nI
	nN = f5
	nO = f5
	nP = f5
	nQ = S
	nR = Z
	goto bj
ah:
	nE = 0
	nF = nE
	nG = f3
	nH = f4
	nI = nE
	goto bk
bl:
	f3 = 293
	f4 = nD
	goto ah
bm:
	nJ = nv
	nK = nw
	nL = nx
	nM = ny
	nN = nz
	nO = nA
	nP = nB
	nQ = nC
	nR = cs
	goto bj
bn:
	bo = 0
	aQ = H
	aR = d
	aS = e
	aT = b
	aU = c
	aV = bo
	aW = f
	aX = kQ
	aY = bo
	aZ = g
	a0 = bo
	a1 = bo
	a2 = bo
	a3 = S
	a4 = Z
	a5 = cl
	a6 = cm
	a7 = ab
	a8 = H
	a9 = bo
	goto y
bo:
	c5 = 0
	aE = d
	aF = e
	aG = c5
	aH = 320
	aI = f
	aJ = k9
	aK = c5
	aL = g
	aM = c5
	aN = c5
	aO = U
	goto f
bp:
	f2 = 0
	aE = d
	aF = e
	aG = nt
	aH = nu
	aI = f
	aJ = f2
	aK = f2
	aL = g
	aM = f2
	aN = cD
	aO = U
	goto f
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nr
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ns
	nt = ns
	nu = nq
	goto bp
dN:
	lA = 0
	tx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lB = m.Env.PySequence_Contains(m, eM, tx)
	a = m.M
	if lB < lA {
		h = k0
		i = lA
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	lC = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < lC {
		goto br
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = lD
	if lD != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
br:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cG
	if lB != 1 {
		goto dO
	}
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cH
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[148])))
	e6 = Fn2223(m, tz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e6
	e7 = 337
	if e6 == cH {
		h = e7
		i = cH
		goto a
	}
	tA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lE = Fn2293(m, e6, tA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lE
	if lE == 0 {
		h = e7
		i = cH
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	lF = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < lF {
		goto bs
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = lG
	if lG != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tB = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	tC = m.G21
	if tB == tC {
		goto dP
	}
	cI = b + 52
	cJ = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	tD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tD
	tE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tF = Fn2224(m, tE, cI, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tF
	tG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2206(m, tG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lL = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < lL {
		goto bt
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = lM
	if lM != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
bt:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fg
	lN = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if lN == fg {
		h = e7
		i = fg
		goto a
	}
	lO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lO
	bp = lN
	bq = lO
	goto i
dQ:
	bM = 0
	nv = bM
	nw = 316
	nx = eG
	ny = bM
	nz = bM
	nA = bM
	nB = bM
	nC = cw
	goto bm
dL:
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[95])))
	kS = Fn2223(m, sW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kS
	eI = 0
	kT = 318
	if kS == eI {
		h = kT
		i = eI
		goto a
	}
	sX = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[79])))
	kU = Fn2223(m, sY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kU
	if kU == 0 {
		h = kT
		i = eI
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sZ = *(*int32)(unsafe.Add(a, uint32(eJ)+84))
	s0 = m.G47
	if eJ == s0 {
		goto d
	}
	if sZ&33554432 != 0 {
		goto d
	}
	s1 = m.G47
	s2 = m.Env.PyType_IsSubtype(m, eJ, s1)
	a = m.M
	if s2 != 0 {
		goto d
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s3 = m.G48
	if kV == s3 {
		goto d
	}
	s4 = m.G48
	s5 = m.Env.PyType_IsSubtype(m, kV, s4)
	a = m.M
	if s5 != 0 {
		goto d
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	s7 = m.Env.PyObject_IsInstance(m, l0, s6)
	a = m.M
	if s7 != 0 {
		goto d
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(s8)+87)))
	if s9&4 != 0 {
		goto d
	}
	ta = *(*int32)(unsafe.Add(a, uint32(b)+168))
	tb = m.Env.PyObject_IsInstance(m, l0, ta)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(b)+168))
	kW = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < kW {
		goto bu
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = kX
	if kX != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kY = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < kY {
		goto bv
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = kZ
	if kZ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if tb != 0 {
		goto bw
	}
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[148])))
	eM = Fn2223(m, td)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eM
	k0 = 336
	if eM != 0 {
		goto dN
	}
	h = k0
	i = 0
	goto a
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l0
	jL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jL {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jL + 1
dR:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[188])))
	r7 = m.Env.PyObject_VectorcallMethod(m, r6, b+48, int32(-2147483647), ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = r7
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2206(m, r8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ck
	jM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if jM == ck {
		goto bh
	}
	jN = m.Env.PySet_New(m, jM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jN
	if jN == 0 {
		goto bh
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jO = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < jO {
		goto bx
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = jP
	if jP != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bx:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bF
	aw = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bF
	r9 = m.G5
	if d != r9 {
		goto dS
	}
	ax = aw
dT:
	sb = m.G5
	if e != sb {
		goto dU
	}
	ab = ax
dV:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eu
	sd = m.G5
	if l0 != sd {
		goto dW
	}
	j1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j1 + 18391
	se = m.G4
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	sg = m.Env.PyErr_Format(m, sf, j1+95018, b+16)
	a = m.M
	c6 = 288
	c7 = eu
	c8 = ab
	goto o
dS:
	eq = m.Env.PySet_New(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eq
	jQ = 285
	if eq == 0 {
		c6 = jQ
		c7 = bF
		c8 = aw
		goto o
	}
	jR = m.Env.PyNumber_InPlaceAnd(m, aw, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jR
	if jR == 0 {
		c6 = jQ
		c7 = bF
		c8 = aw
		goto o
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jS = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < jS {
		goto by
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = jT
	if jT != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	sa = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jU {
		goto bz
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jV
	if jV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ax = sa
	goto dT
dU:
	es = m.Env.PySet_New(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = es
	if es == 0 {
		goto bi
	}
	jW = m.Env.PyNumber_InPlaceSubtract(m, ax, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jW
	if jW == 0 {
		goto bi
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jX = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < jX {
		goto bA
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = jY
	if jY != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	sc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jZ {
		goto bB
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = j0
	if j0 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ab = sc
	goto dV
dW:
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[182])))
	j2 = Fn2289(m, l0, si, b+160, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j2
	j3 = 288
	if j2 == 0 {
		c6 = j3
		c7 = eu
		c8 = ab
		goto o
	}
	j4 = b + 48 | 4
	sj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2206(m, sj)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j5
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = be
	j6 = m.G5
	j7 = m.G11
	j8 = m.G12
	j9 = base.B2i32(l6 == j8)
	ka = base.B2i32(l8 == j8)
	kb = j5
	S = be
	Z = be
	cl = be
	cm = be
dX:
	bf = 0
	sk = *(*int32)(unsafe.Add(a, uint32(b)+160))
	sl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	sm = Fn2286(m, kb, sk, b+156, b+172, b+168, sl)
	a = m.M
	switch sm + 1 {
	case 0:
		n = d
		o = e
		p = c
		q = be
		r = j3
		s = f
		t = bf
		u = bf
		v = g
		w = bf
		x = bf
		y = bf
		z = S
		A = Z
		B = cl
		C = cm
		D = ab
		E = H
		F = bf
		goto b
	case 1:
		goto dY
	default:
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2206(m, cm)
	a = m.M
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kc
	cn = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2206(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kc
	if ka|(base.B2i32(l8 == j7)|base.B2i32(l8 == j6)) != 0 {
		kf = ka
		goto bC
	}
	kd = 0
	ke = m.Env.PyObject_IsTrue(m, l8)
	a = m.M
	if kd <= ke {
		kf = ke
		goto bC
	}
	f3 = 291
	f4 = kd
	goto ah
dY:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kO = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < kO {
		goto bD
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = kP
	if kP != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
bD:
	kQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kR {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = kR + 1
	goto bn
bC:
	if kf == 0 {
		goto bE
	}
	sn = *(*int32)(unsafe.Add(a, uint32(T)+4))
	so = int32(*(*uint8)(unsafe.Add(a, uint32(sn)+87)))
	if so&16 == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	kg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kg {
		kh = T
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = kg + 1
	sp = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kh = sp
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kh
	ki = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sq
	co = 0
	sr = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[190])))
	ss = m.Env.PyObject_VectorcallMethod(m, sr, b+48, int32(-2147483646), co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ss
	st = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2206(m, st)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = co
	ay = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ay == co {
		nD = co
		goto bl
	}
	su = m.G12
	if ay == su {
		goto bF
	}
	sv = m.G11
	if ay == sv {
		goto bF
	}
	sw = m.G5
	if ay != sw {
		goto d0
	}
bF:
	sx = m.G12
	cp = ay
	kl = base.B2i32(ay != sx)
d1:
	km = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < km {
		goto bG
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = kn
	if kn != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bG:
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ko
	if kl == ko {
		cx = S
		cy = Z
		goto p
	}
bE:
	sz = m.G5
	if cn != sz {
		goto bH
	}
	if j9|(base.B2i32(l6 == j7)|base.B2i32(l6 == j6)) != 0 {
		kr = j9
		goto bI
	}
	kp = 0
	kq = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	sA = m.G5
	if kp <= kq {
		kr = kq
		goto bI
	}
	bg = 0
	n = d
	o = e
	p = c
	q = bg
	r = 295
	s = f
	t = kp
	u = bg
	v = g
	w = bg
	x = bg
	y = bg
	z = S
	A = Z
	B = sA
	C = T
	D = ab
	E = H
	F = bg
	goto b
p:
	sU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kb = sU
	S = cx
	Z = cy
	cl = cn
	cm = T
	goto dX
d0:
	kj = 0
	kk = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if kk < kj {
		nD = kj
		goto bl
	}
	sy = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cp = sy
	kl = base.B2i32(kk == 0)
	goto d1
bH:
	ks = 0
	kt = m.Env.PySequence_Contains(m, ab, T)
	a = m.M
	if ks <= kt {
		goto d2
	}
	f3 = 296
	f4 = ks
	goto ah
bI:
	if kr != 0 {
		cx = S
		cy = Z
		goto p
	}
	goto bH
d2:
	if kt != 1 {
		cx = S
		cy = Z
		goto p
	}
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ev
	sB = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[173])))
	bG = Fn2223(m, sC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bG
	if bG == ev {
		goto bJ
	}
	sD = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	sE = m.G21
	if sD != sE {
		cq = -2147483647
		cr = j4
		goto aj
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ku {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = ku + 1
d3:
	kv = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < kv {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = kv + 1
d4:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ex
	ez = 2
	eA = b + 48
	kw = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < kw {
		cq = ez
		cr = eA
		goto aj
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = kx
	if kx != 0 {
		cq = ez
		cr = eA
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	cq = ez
	cr = eA
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	sF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sF
	sG = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ac
	if ac == 0 {
		goto bJ
	}
	ky = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ky {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ky + 1
d5:
	sH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	sI = m.Env.PyObject_Vectorcall(m, sH, cr, cq, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = sI
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2206(m, sJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	kz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kz {
		goto bK
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kA
	if kA != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kB = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < kB {
		goto bL
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = kC
	if kC != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cs != 0 {
		goto d6
	}
bJ:
	kD = 0
	nF = kD
	nG = 298
	nH = kD
	nI = ev
	goto bk
d6:
	Fn2206(m, Z)
	a = m.M
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ct
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[173])))
	aa = Fn2223(m, sL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	if aa == ct {
		goto bM
	}
	sM = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	sN = m.G21
	if sM == sN {
		goto d7
	}
	az = aa
	cu = -2147483647
	cv = j4
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	sO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sO
	sP = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bH
	if bH == 0 {
		goto bM
	}
	kI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < kI {
		kJ = bH
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = kI + 1
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kJ = sQ
d8:
	sR = m.Env.PyObject_Vectorcall(m, az, cv, cu, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = sR
	sS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2206(m, sS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	eF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kK = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < kK {
		goto bN
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = kL
	if kL != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	kM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kM {
		goto bO
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kN
	if kN != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cw != 0 {
		goto d9
	}
bM:
	bI = 0
	nv = bI
	nw = 307
	nx = bI
	ny = ct
	nz = bI
	nA = bI
	nB = bI
	nC = S
	goto bm
d9:
	Fn2206(m, S)
	a = m.M
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eG
	sT = m.Env.PyDict_SetItem(m, H, cs, cw)
	a = m.M
	if sT < eG {
		goto dQ
	}
	cx = cw
	cy = cs
	goto p
d7:
	eC = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eC
	bh = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	kE = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < kE {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = kE + 1
ea:
	kF = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kF {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = kF + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	eD = 2
	eE = b + 48
	kG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kG {
		az = bh
		cu = eD
		cv = eE
		goto ak
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kH
	if kH != 0 {
		az = bh
		cu = eD
		cv = eE
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	az = bh
	cu = eD
	cv = eE
	goto ak
bw:
	k5 = 0
	U = m.Env.PyList_New(m, k5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	if U != 0 {
		goto ec
	}
	h = 319
	i = k5
	goto a
d:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	k1 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < k1 {
		goto bP
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = k2
	if k2 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	k3 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < k3 {
		goto bQ
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = k4
	if k4 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto bw
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	te = m.G30
	if k6 == te {
		goto ed
	}
	tf = m.G31
	if k6 != tf {
		goto ee
	}
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l0
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k7 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k7 + 1
ef:
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = k8
	eQ = k8
eg:
	th = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cz = th
	cA = 0
eh:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if eQ != 0 {
		goto ei
	}
	ti = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	tj = m.G30
	lb = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ti != tj {
		goto ej
	}
	if lb <= cB {
		goto bR
	}
	tk = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(tk+cB<<2)))
	lc = *(*int32)(unsafe.Add(a, uint32(eR)))
	if lc < 1073741824 {
		le = lc
		eT = eR
		goto bS
	}
	cC = eR
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cC
	tl = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = tl + 1
	cD = cC
ek:
	Fn2206(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[173])))
	bK = Fn2223(m, tq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bK
	if bK != 0 {
		goto el
	}
	nq = 322
	nr = cz
	goto bq
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -1
	eP = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eP
	k9 = 0
	if eP == k9 {
		goto bo
	}
	tg = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	la = *(*int32)(unsafe.Add(a, uint32(tg)+112))
	if la == 0 {
		goto bo
	}
	eQ = la
	goto eg
al:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	lg = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < lg {
		goto bU
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = lh
	if lh != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
bU:
	li = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lj {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = lj + 1
em:
	eY = 0
	gG = U
	gH = d
	gI = e
	gJ = eY
	gK = f
	gL = li
	gM = eY
	gN = g
	gO = eY
	gP = cA
	gQ = U
	goto O
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	goto al
ei:
	eU = m.T0[eQ].(func(*base.Module, int32) int32)(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eU
	if eU != 0 {
		cD = eU
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cz
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eV
	lf = m.Env.PyErr_Occurred(m)
	a = m.M
	if lf == eV {
		goto al
	}
	tm = m.G25
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = Fn2266(m, lf, tn)
	a = m.M
	if to != 0 {
		goto en
	}
	eW = 0
	aE = d
	aF = e
	aG = eW
	aH = 320
	aI = f
	aJ = eV
	aK = eW
	aL = g
	aM = eW
	aN = cA
	aO = U
	goto f
bS:
	*(*int32)(unsafe.Add(a, uint32(eT))) = le + 1
	cC = eT
	goto bT
ej:
	if lb <= cB {
		goto bR
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bJ+cB<<2+16)))
	ld = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < ld {
		cC = eS
		goto bT
	}
	le = ld
	eT = eS
	goto bS
en:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
el:
	tr = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	ts = m.G21
	if tr == ts {
		goto eo
	}
	bi = 0
	cE = -2147483647
	cF = b + 48 | 4
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi
	tt = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[186])))
	if aA == 0 {
		lv = bi
		goto ep
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lo {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = lo + 1
eq:
	tu = *(*int32)(unsafe.Add(a, uint32(b)+172))
	tv = m.Env.PyObject_Vectorcall(m, tu, cF, cE, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tv
	Fn2206(m, bi)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lp {
		goto bV
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lq
	if lq != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bV:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	lr = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < lr {
		goto bW
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = ls
	if ls != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
bW:
	lt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if lu != 0 {
		goto er
	}
	lv = lt
ep:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lw
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lv
	nt = lw
	nu = 322
	goto bp
eo:
	eZ = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	lk = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < lk {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = lk + 1
es:
	ll = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < ll {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ll + 1
et:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eZ
	e1 = 2
	e2 = b + 48
	lm = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < lm {
		bi = bL
		cE = e1
		cF = e2
		goto am
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = ln
	if ln != 0 {
		bi = bL
		cE = e1
		cF = e2
		goto am
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
	bi = bL
	cE = e1
	cF = e2
	goto am
er:
	tw = Fn2300(m, U, lu)
	a = m.M
	if tw == -1 {
		nq = 321
		nr = 0
		goto bq
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lx = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < lx {
		goto bX
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = ly
	if ly != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
bX:
	lz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lz
	cz = lz
	cA = cD
	goto eh
dO:
	lP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lP
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[154])))
	cK = Fn2223(m, tI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cK
	fh = 338
	if cK == lP {
		h = fh
		i = cG
		goto a
	}
	tJ = m.G5
	if cK != tJ {
		goto eu
	}
	lQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = lQ + 18391
	tK = m.G4
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	tM = m.Env.PyErr_Format(m, tL, lQ+95018, b)
	a = m.M
	h = fh
	i = cG
	goto a
dP:
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < lH {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = lH + 1
ev:
	lI = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < lI {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = lI + 1
ew:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fb
	fd = 2
	fe = b + 48
	lJ = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < lJ {
		cI = fe
		cJ = fd
		goto ai
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = lK
	if lK != 0 {
		cI = fe
		cJ = fd
		goto ai
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
	cI = fe
	cJ = fd
	goto ai
eu:
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[182])))
	lR = Fn2289(m, cK, tO, b+156, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lR
	if lR == 0 {
		h = fh
		i = cG
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lS = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < lS {
		goto bY
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = lT
	if lT != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
bY:
	lU = b + 52
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cL
	tP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2206(m, tP)
	a = m.M
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tQ
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cL
	tR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ad = cL
	ae = cL
ex:
	N = 0
	tS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	tT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	tU = Fn2286(m, tS, tT, b+160, b+168, b+164, tR)
	a = m.M
	switch tU + 1 {
	case 0:
		n = d
		o = e
		p = c
		q = N
		r = 338
		s = f
		t = ad
		u = N
		v = g
		w = ae
		x = N
		y = N
		z = N
		A = N
		B = N
		C = N
		D = N
		E = N
		F = N
		goto b
	case 1:
		goto ey
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2206(m, ae)
	a = m.M
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	bN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2206(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = I
	tV = m.Env.PyObject_IsInstance(m, l0, bN)
	a = m.M
	switch tV + 1 {
	case 0:
		n = d
		o = e
		p = c
		q = I
		r = 339
		s = f
		t = bN
		u = I
		v = g
		w = V
		x = I
		y = I
		z = I
		A = I
		B = I
		C = I
		D = I
		E = I
		F = I
		goto b
	case 1:
		ad = bN
		ae = V
		goto ex
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	lV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lV {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = lV + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	tW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	tX = m.G21
	if tW != tX {
		cM = -2147483647
		cN = lU
		goto an
	}
	fj = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(V)+8))
	lW = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < lW {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = lW + 1
eA:
	lX = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < lX {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = lX + 1
eB:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fk
	fm = 2
	fn = b + 48
	lY = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < lY {
		cM = fm
		cN = fn
		goto an
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = lZ
	if lZ != 0 {
		cM = fm
		cN = fn
		goto an
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
	cM = fm
	cN = fn
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	tY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tY
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	t0 = Fn2224(m, tZ, cN, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t0
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2206(m, t1)
	a = m.M
	l9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l9
	fo = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ma = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < ma {
		goto bZ
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = mb
	if mb != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	mc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if mc != 0 {
		goto eC
	}
	fp = 0
	aE = d
	aF = e
	aG = fp
	aH = 340
	aI = f
	aJ = bN
	aK = fp
	aL = g
	aM = V
	aN = l9
	aO = fp
	goto f
ey:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+148))
	mh = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < mh {
		goto b0
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = mi
	if mi != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
b0:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cO
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[119])))
	bO = Fn2223(m, t3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bO
	fs = 341
	if bO == cO {
		ag = fs
		ah = cO
		goto e
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	t5 = m.G21
	if t4 != t5 {
		cP = -2147483647
		cQ = lU
		goto ao
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	mj = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < mj {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = mj + 1
eD:
	mk = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < mk {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = mk + 1
eE:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fu
	fw = 2
	fx = b + 48
	ml = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < ml {
		cP = fw
		cQ = fx
		goto ao
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = mm
	if mm != 0 {
		cP = fw
		cQ = fx
		goto ao
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
	cP = fw
	cQ = fx
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t6
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	t8 = Fn2224(m, t7, cQ, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t8
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2206(m, t9)
	a = m.M
	mn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mn
	fy = *(*int32)(unsafe.Add(a, uint32(b)+172))
	mo = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < mo {
		goto b1
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = mp
	if mp != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
b1:
	mq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = mq
	aB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aB == mq {
		ag = fs
		ah = mn
		goto e
	}
	ua = m.G12
	if aB == ua {
		goto b2
	}
	ub = m.G11
	if aB == ub {
		goto b2
	}
	uc = m.G5
	if aB != uc {
		goto eF
	}
b2:
	ud = m.G12
	cR = aB
	mt = base.B2i32(aB != ud)
eG:
	mu = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < mu {
		goto b3
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = mv
	if mv != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
b3:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cS
	if mt != 0 {
		goto eH
	}
	mw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = mw
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[104])))
	mx = Fn2223(m, ug)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mx
	fz = 342
	if mx == mw {
		ag = fz
		ah = cS
		goto e
	}
	uh = m.G1
	bP = m.Env.PyObject_Repr(m, l0)
	a = m.M
	if bP != 0 {
		goto eI
	}
	my = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = my
	ag = 344
	ah = my
e:
	f1 = 0
	aE = d
	aF = e
	aG = f1
	aH = ag
	aI = f
	aJ = ad
	aK = f1
	aL = g
	aM = ae
	aN = ah
	aO = f1
	goto f
eC:
	md = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = md
	fq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	me = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < me {
		goto b4
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = mf
	if mf != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
b4:
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mg
	oU = mc
	oV = d
	oW = e
	oX = md
	oY = f
	oZ = bN
	o0 = mg
	o1 = g
	o2 = V
	goto aF
eF:
	mr = 0
	ms = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	if ms < mr {
		ag = fs
		ah = mr
		goto e
	}
	ue = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cR = ue
	mt = base.B2i32(ms == 0)
	goto eG
b5:
	m5 = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vn
	vo = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vo
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2
	vp = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	m6 = vp + 80
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(c2)+16))
	m8 = m7<<25>>31 + int32(uint32(m7)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = m8
	bn = Fn2303(m, b+48, m6, m8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bn
	if bn != 0 {
		goto eJ
	}
	ag = 343
	ah = cS
	goto e
eH:
	bQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2215(m, bQ, b+140, b+136, b+132)
	a = m.M
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cT
	ul = m.G9
	um = Fn2224(m, ul, b+52, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = um
	un = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2206(m, un)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cT
	mz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if mz == cT {
		goto eK
	}
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bR
	uo = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn2206(m, uo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	up = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn2206(m, up)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
	uq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn2206(m, uq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	fJ = bR
	cZ = mz
eL:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fK
	vf = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[173])))
	bT = Fn2223(m, vg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bT
	if bT == fK {
		goto b6
	}
	vh = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	vi = m.G21
	if vh != vi {
		c0 = -2147483647
		c1 = b + 48 | 4
		goto ap
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	mU = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < mU {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = mU + 1
eM:
	mV = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < mV {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = mV + 1
eN:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fM
	fO = 2
	fP = b + 48
	mW = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < mW {
		c0 = fO
		c1 = fP
		goto ap
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = mX
	if mX != 0 {
		c0 = fO
		c1 = fP
		goto ap
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
	c0 = fO
	c1 = fP
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cZ
	vj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vj
	vk = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	if af == 0 {
		goto b6
	}
	mY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mY {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = mY + 1
eO:
	vl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fQ = m.Env.PyObject_Vectorcall(m, vl, c1, c0, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fQ
	vm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2206(m, vm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	mZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mZ {
		goto b7
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = m0
	if m0 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(b)+148))
	m1 = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < m1 {
		goto b8
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = m2
	if m2 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
b8:
	m3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = m3
	if fQ != 0 {
		goto eP
	}
b6:
	aE = d
	aF = e
	aG = fJ
	aH = 356
	aI = f
	aJ = ad
	aK = cZ
	aL = g
	aM = ae
	aN = fK
	aO = 0
	goto f
eI:
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[60])))
	uj = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	uk = m.G20
	if uj == uk {
		*(*int32)(unsafe.Add(a, uint32(b)+168)) = bP
		c2 = bP
		goto b5
	}
	fA = Fn2301(m, bP, ui)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fA
	if fA != 0 {
		c2 = fA
		goto b5
	}
	ag = 344
	ah = cS
	goto e
eK:
	ur = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2206(m, ur)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bj
	us = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2206(m, us)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bj
	ut = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn2206(m, ut)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bj
	uu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2206(m, uu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	uv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2206(m, uv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bj
	uw = m.G15
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	mA = Fn2216(m, bQ, ux)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mA
	if mA != 0 {
		goto eQ
	}
	mQ = 0
	mR = 347
eR:
	u3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn2221(m, bQ, u3, u4, u5)
	a = m.M
	gX = d
	gY = e
	gZ = mQ
	g0 = mR
	g1 = f
	g2 = ad
	g3 = bj
	g4 = g
	g5 = ae
	goto az
eS:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cY
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn2206(m, u6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cY
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn2206(m, u7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cY
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn2206(m, u8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	mS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mS {
		goto b9
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mT
	if mT != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b9:
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2206(m, u9)
	a = m.M
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fI
	va = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2206(m, va)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fI
	vb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn2206(m, vb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fI
	vc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	vd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ve = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn2221(m, bQ, vc, vd, ve)
	a = m.M
	fJ = aC
	cZ = mD
	goto eL
eQ:
	mB = m.G1
	Fn2217(m, mB+37891, 347, mB+1688)
	a = m.M
	Fn2218(m, bQ, b+148, b+164, b+144)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	mC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < mC {
		O = fB
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = mC + 1
	uy = *(*int32)(unsafe.Add(a, uint32(b)+164))
	O = uy
eT:
	aC = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aC
	if aC != 0 {
		goto eU
	}
	fG = 349
	fH = O
ca:
	cX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	uU = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2206(m, uU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = K
	uV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2206(m, uV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	Fn2206(m, K)
	a = m.M
	uW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2206(m, uW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = K
	Fn2302(m, cX, b+92, b+96, b+100)
	a = m.M
	Fn2218(m, cX, b+120, b+124, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = K
	Fn2206(m, fH)
	a = m.M
	uX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	uY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2221(m, cX, uX, uY, uZ)
	a = m.M
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn2267(m, cX, u0, u1, u2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	mQ = aC
	mR = fG
	goto eR
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	uz = Fn2300(m, aC, O)
	a = m.M
	if uz == -1 {
		fG = 350
		fH = O
		goto ca
	}
	cU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2215(m, cU, b+128, b+124, b+120)
	a = m.M
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fC
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[194])))
	uC = Fn2224(m, uB, b+52, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = uC
	uD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2206(m, uD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fC
	mD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if mD != 0 {
		goto eS
	}
	fD = 0
	Fn2206(m, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fD
	uE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2206(m, uE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fD
	uF = m.G15
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	mE = Fn2216(m, cU, uG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mE
	if mE != 0 {
		goto eV
	}
	mO = 352
	mP = O
eW:
	uR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	uS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	uT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn2221(m, cU, uR, uS, uT)
	a = m.M
	fG = mO
	fH = mP
	goto ca
eV:
	mF = m.G1
	Fn2217(m, mF+37891, 352, mF+1688)
	a = m.M
	Fn2218(m, cU, b+172, b+168, b+116)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	mG = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < mG {
		bk = fE
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = mG + 1
	uH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bk = uH
eX:
	mH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mH {
		goto cb
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mI
	if mI != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cb:
	uI = Fn2300(m, aC, bk)
	a = m.M
	if uI != -1 {
		goto eY
	}
	bl = 354
q:
	fF = 0
	cW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fF
	Fn2206(m, fF)
	a = m.M
	Fn2302(m, cW, b+100, b+96, b+92)
	a = m.M
	Fn2218(m, cW, b+112, b+108, b+104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bl
	mM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mM {
		goto cc
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = mN
	if mN != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cc:
	uL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	uM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	uN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2221(m, cW, uL, uM, uN)
	a = m.M
	uO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	uP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2267(m, cW, uO, uP, uQ)
	a = m.M
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bm
	mO = bl
	mP = fF
	goto eW
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mJ
	cV = 355
	uJ = m.G24
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	bS = Fn2224(m, uK, b+52, -2147483647)
	a = m.M
	if bS == mJ {
		bl = cV
		goto q
	}
	Fn2299(m, bS, bk)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < mK {
		bl = cV
		goto q
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = mL
	if mL != 0 {
		bl = cV
		goto q
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	bl = cV
	goto q
eP:
	m4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = m4
	gG = fQ
	gH = d
	gI = e
	gJ = fJ
	gK = f
	gL = ad
	gM = cZ
	gN = g
	gO = ae
	gP = m4
	gQ = m3
	goto O
eJ:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	m9 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < m9 {
		goto cd
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = na
	if na != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vq = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	vr = m.G21
	if vq != vr {
		c3 = -2147483647
		c4 = b + 44
		goto aq
	}
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(fT)+8))
	nb = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < nb {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = nb + 1
eZ:
	nc = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < nc {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = nc + 1
e0:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fV
	fX = 2
	fY = b + 40
	nd = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < nd {
		c3 = fX
		c4 = fY
		goto aq
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = ne
	if ne != 0 {
		c3 = fX
		c4 = fY
		goto aq
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
	c3 = fX
	c4 = fY
aq:
	vs = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vs
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bn
	vt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vu = Fn2224(m, vt, c4, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = vu
	vv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2206(m, vv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	nf = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nf {
		goto ce
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ng
	if ng != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ce:
	nh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = nh
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ni = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < ni {
		goto cf
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = nj
	if nj != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
cf:
	nk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if nl == nk {
		ag = fz
		ah = nh
		goto e
	}
	nm = 0
	Fn2299(m, nl, nm)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	nn = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < nn {
		goto cg
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = no
	if no != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
cg:
	np = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = np
	gX = d
	gY = e
	gZ = nm
	g0 = fz
	g1 = f
	g2 = ad
	g3 = np
	g4 = g
	g5 = ae
	goto az
dk:
	vz = m.Env.PyObject_GetAttr(m, c9, nT)
	a = m.M
	f7 = vz
	goto dl
dm:
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(f9)+8))
	nY = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < nY {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = nY + 1
e1:
	nZ = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < nZ {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = nZ + 1
e2:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gb
	gd = 2
	ge = b + 48
	n0 = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < n0 {
		da = ge
		db = gd
		goto ac
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = n1
	if n1 != 0 {
		da = ge
		db = gd
		goto ac
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
	da = ge
	db = gd
	goto ac
dn:
	oa = m.Env.PyErr_Occurred(m)
	a = m.M
	if oa == 0 {
		goto ch
	}
	vH = m.G15
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	vJ = m.Env.PyErr_GivenExceptionMatches(m, oa, vI)
	a = m.M
	if vJ != 0 {
		goto e3
	}
	ob = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ob
	gr = 262
	gs = ob
	gt = br
	goto Z
ch:
	gi = Fn2232(m, gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gi
	if gi != 0 {
		dd = gi
		goto dp
	}
	gr = 262
	gs = 0
	gt = br
	goto Z
e3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ch
dq:
	gj = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	oc = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < oc {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = oc + 1
e4:
	od = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < od {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = od + 1
e5:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gk
	gm = 2
	gn = b + 48
	oe = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < oe {
		de = gn
		df = gm
		goto ae
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = of
	if of != 0 {
		de = gn
		df = gm
		goto ae
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
	de = gn
	df = gm
	goto ae
cZ:
	gu = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	ou = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < ou {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = ou + 1
e6:
	ov = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < ov {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = ov + 1
e7:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gv
	gx = 2
	gy = b + 48
	ow = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < ow {
		di = gy
		dj = gx
		goto X
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = ox
	if ox != 0 {
		di = gy
		dj = gx
		goto X
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
	di = gy
	dj = gx
	goto X
}
func Fn3303(m *base.Module, l0 int32) int32 {
	a := m.M
	var d5, b, d6, bg, d7, d8, d9, bh, bi, aj, ax, bj, bk, bl, bm, bn int32
	var bo, ay, ea, eb, ec, ed, az, bp, aA, bq, ee, br, aB, ef, bs, eg int32
	var bt, bu, bv, bw, aC, bx, by, aD, ak, aE, aF, bz, eh, bA, bB, al int32
	var ei, am, ej, bC, aG, ek, el, em, bD, en, eo, aH, ep, eq, er, es int32
	var aI, et, eu, bE, ev, ew, aJ, ex, ey, ez, r, bF, eA, bG, L, eB int32
	var eC, eD, bH, bI, bJ, bK, aK, eE, k, eF, eG, s, bL, eH, bM, N int32
	var eI, eJ, eK, bN, bO, bP, bQ, aL, eL, eM, eN, t, bR, eO, bS, O int32
	var eP, eQ, eR, bT, bU, bV, bW, aM, eS, eT, eU, u, bX, eV, bY, P int32
	var eW, eX, eY, bZ, b0, b1, b2, aN, eZ, e0, e1, v, b3, e2, b4, Q int32
	var e3, e4, e5, b5, b6, b7, b8, aO, e6, e7, e8, w, b9, e9, ca, R int32
	var fa, fb, fc, cb, cc, cd, ce, aP, fd, fe, ff, x, cf, fg, cg, S int32
	var fh, fi, fj, ch, ci, cj, ck, aQ, fk, fl, fm, y, cl, fn, cm, T int32
	var fo, fp, fq, cn, co, cp, cq, aR, fr, fs, ft, z, cr, fu, cs, U int32
	var fv, fw, fx, ct, cu, cv, cw, aS, fy, fz, fA, A, cx, fB, cy, V int32
	var fC, fD, fE, cz, cA, cB, cC, aT, fF, fG, fH, B, cD, fI, cE, W int32
	var fJ, fK, fL, cF, cG, cH, cI, aU, fM, fN, fO, C, cJ, fP, cK, X int32
	var fQ, fR, fS, cL, cM, cN, cO, aV, fT, fU, fV, D, cP, fW, cQ, Y int32
	var fX, fY, fZ, cR, cS, cT, cU, aW, f0, f1, f2, E, cV, f3, cW, Z int32
	var f4, f5, f6, cX, cY, cZ, c0, aX, f7, f8, f9, F, c1, ga, c2, aa int32
	var gb, gc, gd, c3, c4, c5, c6, ab, c7, c8, ge, gf, gg, c9, da, i int32
	var j, e, h, f, db, dc, an, dd, de, df, d, c, gh, gi, gj, gk int32
	var gl, ae, af, gm, ao, dg, gn, ap, aY, ag, aZ, a0, a1, gp, gq, gr int32
	var gs, gt, dh, di, a2, dj, gu, aq, dk, o, a3, G, dl, n, dm, dn int32
	var a4, do, dp, dq, dr, ds, dt, gv, gw, du, dv, dw, ac, g, ad, ar int32
	var dx, dy, dz, dA, dB, dC, gx, H, as, dD, dE, gy, p, dF, gz, at int32
	var a5, ah, a6, a7, a8, gA, dG, dH, ai, a9, gB, ba, dI, dJ, dK, I int32
	var gC, gD, dL, bb, bc, gE, q, au, bd, av, dM, dN, be, J, dO, dP int32
	var dQ, dR, dS, gF, gG, dT, gH, dU, dV, l, gI, gJ, dW, K, gK, dX int32
	var dY, dZ, d0, d1, gL, aw, gM, d2, d3, gN, gO, d4, bf int32
	var gP, gQ, gR, gS, gT int64
	_, _, _ = ee, gw, gK
	d5 = m.G0
	b = d5 - 240
	m.G0 = b
	d6 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[195])))
	if bg == 0 {
		goto ab
	}
	if bg != l0 {
		goto ac
	}
	bf = 0
n:
	m.G0 = b + 240
	return bf
ab:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bh {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bh + 1
ad:
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[195]))) = l0
	aj = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[196]))) = aj
	ax = 0
	if aj != 0 {
		goto ae
	}
	d = ax
	c = 1
a:
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[195])))
	if gi == 0 {
		goto af
	}
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[196])))
	if d^1|base.B2i32(gk == 0) != 0 {
		goto e
	}
	gl = m.G1
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[197])))
	if af == 0 {
		goto h
	}
	gm = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[198])))
	if ao < 1 {
		goto o
	}
	dg = ao + -1
	gn = *(*int32)(unsafe.Add(a, uint32(af+dg<<3)+4))
	if gn < c {
		goto h
	}
	if ao == 1 {
		goto o
	}
	ap = 0
	aY = dg
ag:
	ag = int32(uint32(aY-ap)>>1) + ap
	aZ = *(*int32)(unsafe.Add(a, uint32(af+ag<<3)+4))
	if c < aZ {
		a0 = ap
		a1 = ag
		goto ah
	}
	if c <= aZ {
		a2 = ag
		goto ai
	}
	a0 = ag + 1
	a1 = aY
ah:
	if a0 < a1 {
		ap = a0
		aY = a1
		goto ag
	}
	dh = ag
	di = aZ
aj:
	a2 = dh + base.B2i32(di < c)
ai:
	if ao <= a2 {
		goto h
	}
	dj = af + a2<<3
	gu = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if gu != c {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dk {
		l = aq
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dk + 1
	l = aq
d:
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[196])))
	dW = 0
	K = m.Env.PyFrame_New(m, ae, l, gJ, dW)
	a = m.M
	if K == dW {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = c
	gK = m.Env.PyTraceBack_Here(m, K)
	a = m.M
ak:
	dX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dX {
		goto p
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dY
	if dY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if K == 0 {
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dZ {
		goto e
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d0
	if d0 != 0 {
		goto e
	}
	d1 = K
al:
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
e:
	gL = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[195])))
	if aw == 0 {
		goto f
	}
	gM = m.G1
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[195]))) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d2 {
		goto f
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d3
	if d3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
f:
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[195])))
	if gO != 0 {
		goto am
	}
	d4 = -1
an:
	bf = d4
	goto n
ac:
	d7 = m.G1
	d8 = m.G6
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	m.Env.PyErr_SetString(m, d9, d7+86847)
	a = m.M
	bf = -1
	goto n
ae:
	bj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bj {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bj + 1
ao:
	bk = m.G1
	bl = m.Env.PyImport_AddModuleRef(m, bk+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[199]))) = bl
	if bl == 0 {
		d = ax
		c = 1
		goto a
	}
	bm = m.G1
	bn = m.Env.PyImport_AddModuleRef(m, bm+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[200]))) = bn
	if bn == 0 {
		d = ax
		c = 1
		goto a
	}
	bo = 0
	ay = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[195])))
	eb = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[199])))
	ec = m.Env.PyObject_SetAttrString(m, ea, ay+76223, eb)
	a = m.M
	if !(bo <= ec) {
		d = bo
		c = 1
		goto a
	}
	ed = m.G7
	az = *(*int32)(unsafe.Add(a, uint32(ed)))
	if az&-65536 == 51314688 {
		goto ap
	}
	bp = 16
	*(*int32)(unsafe.Add(a, uint32(b+bp))) = int32(uint32(az) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(az)>>(uint(bp)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA + 46
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 49329
	bq = b + 32
	ee = m.Env.PyOS_snprintf(m, bq, int32(200), aA+66380, b)
	a = m.M
	br = 1
	aB = 0
	ef = m.Env.PyErr_WarnEx(m, aB, bq, br)
	a = m.M
	if ef < aB {
		d = aB
		c = br
		goto a
	}
ap:
	bs = 0
	eg = m.G1
	bt = m.Env.PyTuple_New(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[201]))) = bt
	if bt == 0 {
		d = bs
		c = 1
		goto a
	}
	bu = 0
	bv = m.G1
	bw = m.Env.PyBytes_FromStringAndSize(m, bv+95378, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[202]))) = bw
	if bw == 0 {
		d = bu
		c = 1
		goto a
	}
	aC = 0
	bx = m.G1
	by = m.Env.PyUnicode_FromStringAndSize(m, bx+95378, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[203]))) = by
	if by == aC {
		d = aC
		c = 1
		goto a
	}
	aD = 0
	ak = aD
	aE = aD
	aF = aD
aq:
	bz = m.G1
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(bz+194256+ak))))
	bA = eh & 31
	bB = 0
	al = m.Env.PyUnicode_DecodeUTF8(m, bz+194384+aE, bA, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	if al == bB {
		am = al
		goto q
	}
	if uint32(aF) < 6 {
		am = al
		goto q
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(b)+32))
	am = ei
q:
	if am == 0 {
		goto r
	}
	ej = m.G1
	*(*int32)(unsafe.Add(a, uint32(ej+841556+ak+24))) = am
	bC = aF + 1
	if bC != 32 {
		ak = ak + 4
		aE = aE + bA
		aF = bC
		goto aq
	}
	aG = 24
ar:
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek+841556+aG)))
	em = m.Env.PyObject_Hash(m, el)
	a = m.M
	if em == -1 {
		goto r
	}
	bD = aG + 4
	if bD != 152 {
		aG = bD
		goto ar
	}
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[204])))
	if eo == 0 {
		goto as
	}
	aH = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[195])))
	eq = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[205])))
	er = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[206])))
	es = m.Env.PyObject_SetAttr(m, ep, eq, er)
	a = m.M
	if es < 0 {
		goto g
	}
as:
	aI = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aI == 0 {
		goto g
	}
	et = m.G1
	eu = m.Env.PyDict_GetItemString(m, aI, et+46)
	a = m.M
	if eu != 0 {
		goto at
	}
	bE = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[195])))
	ew = m.Env.PyDict_SetItemString(m, aI, bE+46, ev)
	a = m.M
	if ew < 0 {
		goto g
	}
at:
	aJ = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[208])))
	ez = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[209])))
	r = Fn3304(m, ey, b+32, ez)
	a = m.M
	if r == 0 {
		goto g
	}
	bF = 1
	eA = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[207])))
	L = Fn3305(m, r, bG)
	a = m.M
	if L == 0 {
		i = bF
		j = r
		goto c
	}
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[196])))
	eD = m.Env.PyDict_SetItem(m, eC, bG, L)
	a = m.M
	if eD < 0 {
		e = bF
		h = r
		f = L
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto s
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	aK = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eE
	k = 1
	eF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[208])))
	eG = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[209])))
	s = Fn3304(m, eF, b+32, eG)
	a = m.M
	if s != 0 {
		goto au
	}
	d = k
	c = 2
	goto a
r:
	d = 0
	c = 1
	goto a
g:
	df = 1
	d = df
	c = df
	goto a
b:
	db = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < db {
		goto u
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dc
	if dc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	an = 1
	if f == 0 {
		d = an
		c = e
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dd {
		d = an
		c = e
		goto a
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = de
	if de != 0 {
		d = an
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = an
	c = e
	goto a
c:
	e = i
	h = j
	f = 0
	goto b
au:
	bL = 2
	eH = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[210])))
	N = Fn3305(m, s, bM)
	a = m.M
	if N == 0 {
		i = bL
		j = s
		goto c
	}
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[196])))
	eK = m.Env.PyDict_SetItem(m, eJ, bM, N)
	a = m.M
	if eK < 0 {
		e = bL
		h = s
		f = N
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bN {
		goto v
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bO
	if bO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
v:
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bP {
		goto w
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ
	if bQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aL = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[208])))
	eN = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[209])))
	t = Fn3304(m, eM, b+32, eN)
	a = m.M
	if t == 0 {
		d = k
		c = 3
		goto a
	}
	bR = 3
	eO = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[211])))
	O = Fn3305(m, t, bS)
	a = m.M
	if O == 0 {
		i = bR
		j = t
		goto c
	}
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[196])))
	eR = m.Env.PyDict_SetItem(m, eQ, bS, O)
	a = m.M
	if eR < 0 {
		e = bR
		h = t
		f = O
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto x
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bU
	if bU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
x:
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bV {
		goto y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bW
	if bW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	aM = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[213])))
	eU = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[214])))
	u = Fn3304(m, eT, b+32, eU)
	a = m.M
	if u == 0 {
		d = k
		c = 4
		goto a
	}
	bX = 4
	eV = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[212])))
	P = Fn3305(m, u, bY)
	a = m.M
	if P == 0 {
		i = bX
		j = u
		goto c
	}
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[196])))
	eY = m.Env.PyDict_SetItem(m, eX, bY, P)
	a = m.M
	if eY < 0 {
		e = bX
		h = u
		f = P
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bZ {
		goto z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b0
	if b0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b1 {
		goto A
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	if b2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	aN = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[213])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[214])))
	v = Fn3304(m, e0, b+32, e1)
	a = m.M
	if v == 0 {
		d = k
		c = 5
		goto a
	}
	b3 = 5
	e2 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[215])))
	Q = Fn3305(m, v, b4)
	a = m.M
	if Q == 0 {
		i = b3
		j = v
		goto c
	}
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[196])))
	e5 = m.Env.PyDict_SetItem(m, e4, b4, Q)
	a = m.M
	if e5 < 0 {
		e = b3
		h = v
		f = Q
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b5 {
		goto B
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b6
	if b6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
B:
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b7 {
		goto C
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b8
	if b8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	aO = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[213])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[214])))
	w = Fn3304(m, e7, b+32, e8)
	a = m.M
	if w == 0 {
		d = k
		c = 6
		goto a
	}
	b9 = 6
	e9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[216])))
	R = Fn3305(m, w, ca)
	a = m.M
	if R == 0 {
		i = b9
		j = w
		goto c
	}
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[196])))
	fc = m.Env.PyDict_SetItem(m, fb, ca, R)
	a = m.M
	if fc < 0 {
		e = b9
		h = w
		f = R
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cb {
		goto D
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cc
	if cc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		goto E
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	aP = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[213])))
	ff = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[214])))
	x = Fn3304(m, fe, b+32, ff)
	a = m.M
	if x == 0 {
		d = k
		c = 7
		goto a
	}
	cf = 7
	fg = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[217])))
	S = Fn3305(m, x, cg)
	a = m.M
	if S == 0 {
		i = cf
		j = x
		goto c
	}
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[196])))
	fj = m.Env.PyDict_SetItem(m, fi, cg, S)
	a = m.M
	if fj < 0 {
		e = cf
		h = x
		f = S
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ch {
		goto F
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ci
	if ci != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cj {
		goto G
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ck
	if ck != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	aQ = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[213])))
	fm = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[214])))
	y = Fn3304(m, fl, b+32, fm)
	a = m.M
	if y == 0 {
		d = k
		c = 8
		goto a
	}
	cl = 8
	fn = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[218])))
	T = Fn3305(m, y, cm)
	a = m.M
	if T == 0 {
		i = cl
		j = y
		goto c
	}
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[196])))
	fq = m.Env.PyDict_SetItem(m, fp, cm, T)
	a = m.M
	if fq < 0 {
		e = cl
		h = y
		f = T
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cn {
		goto H
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = co
	if co != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
H:
	cp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cp {
		goto I
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cq
	if cq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	aR = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[220])))
	ft = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[221])))
	z = Fn3304(m, fs, b+32, ft)
	a = m.M
	if z == 0 {
		d = k
		c = 9
		goto a
	}
	cr = 9
	fu = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[219])))
	U = Fn3305(m, z, cs)
	a = m.M
	if U == 0 {
		i = cr
		j = z
		goto c
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[196])))
	fx = m.Env.PyDict_SetItem(m, fw, cs, U)
	a = m.M
	if fx < 0 {
		e = cr
		h = z
		f = U
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto J
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	if cu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cv {
		goto K
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cw
	if cw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	aS = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[220])))
	fA = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[221])))
	A = Fn3304(m, fz, b+32, fA)
	a = m.M
	if A == 0 {
		d = k
		c = 10
		goto a
	}
	cx = 10
	fB = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[222])))
	V = Fn3305(m, A, cy)
	a = m.M
	if V == 0 {
		i = cx
		j = A
		goto c
	}
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[196])))
	fE = m.Env.PyDict_SetItem(m, fD, cy, V)
	a = m.M
	if fE < 0 {
		e = cx
		h = A
		f = V
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cz {
		goto L
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cA
	if cA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	cB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cB {
		goto M
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cC
	if cC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	aT = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[220])))
	fH = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[221])))
	B = Fn3304(m, fG, b+32, fH)
	a = m.M
	if B == 0 {
		d = k
		c = 11
		goto a
	}
	cD = 11
	fI = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[223])))
	W = Fn3305(m, B, cE)
	a = m.M
	if W == 0 {
		i = cD
		j = B
		goto c
	}
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[196])))
	fL = m.Env.PyDict_SetItem(m, fK, cE, W)
	a = m.M
	if fL < 0 {
		e = cD
		h = B
		f = W
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		goto N
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cG
	if cG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	cH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cH {
		goto O
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cI
	if cI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	aU = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[220])))
	fO = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[221])))
	C = Fn3304(m, fN, b+32, fO)
	a = m.M
	if C == 0 {
		d = k
		c = 12
		goto a
	}
	cJ = 12
	fP = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[224])))
	X = Fn3305(m, C, cK)
	a = m.M
	if X == 0 {
		i = cJ
		j = C
		goto c
	}
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[196])))
	fS = m.Env.PyDict_SetItem(m, fR, cK, X)
	a = m.M
	if fS < 0 {
		e = cJ
		h = C
		f = X
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cL {
		goto P
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cM
	if cM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
P:
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		goto Q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Q:
	aV = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[220])))
	fV = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[221])))
	D = Fn3304(m, fU, b+32, fV)
	a = m.M
	if D == 0 {
		d = k
		c = 13
		goto a
	}
	cP = 13
	fW = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[225])))
	Y = Fn3305(m, D, cQ)
	a = m.M
	if Y == 0 {
		i = cP
		j = D
		goto c
	}
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[196])))
	fZ = m.Env.PyDict_SetItem(m, fY, cQ, Y)
	a = m.M
	if fZ < 0 {
		e = cP
		h = D
		f = Y
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cR {
		goto R
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cS
	if cS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
R:
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		goto S
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cU
	if cU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	aW = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[220])))
	f2 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[221])))
	E = Fn3304(m, f1, b+32, f2)
	a = m.M
	if E == 0 {
		d = k
		c = 14
		goto a
	}
	cV = 14
	f3 = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[226])))
	Z = Fn3305(m, E, cW)
	a = m.M
	if Z == 0 {
		i = cV
		j = E
		goto c
	}
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[196])))
	f6 = m.Env.PyDict_SetItem(m, f5, cW, Z)
	a = m.M
	if f6 < 0 {
		e = cV
		h = E
		f = Z
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cX {
		goto T
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cY
	if cY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
T:
	cZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cZ {
		goto U
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c0
	if c0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	aX = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[228])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[229])))
	F = Fn3304(m, f8, b+32, f9)
	a = m.M
	if F == 0 {
		d = k
		c = 15
		goto a
	}
	c1 = 15
	ga = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[227])))
	aa = Fn3305(m, F, c2)
	a = m.M
	if aa == 0 {
		i = c1
		j = F
		goto c
	}
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[196])))
	gd = m.Env.PyDict_SetItem(m, gc, c2, aa)
	a = m.M
	if gd < 0 {
		e = c1
		h = F
		f = aa
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c3 {
		goto V
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c4
	if c4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	c5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c5 {
		goto W
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c6
	if c6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		goto g
	}
	c7 = 0
	c8 = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[196])))
	gf = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[230])))
	gg = m.Env.PyDict_SetItem(m, ge, gf, ab)
	a = m.M
	if !(c7 <= gg) {
		e = 1
		h = ab
		f = c7
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c9 {
		goto f
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = da
	if da != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+88)) = a3
	if o == a3 {
		goto av
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dl {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dl + 1
aw:
	n = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if n == 0 {
		goto X
	}
	dm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dm {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dm + 1
X:
	dn = m.G1
	a4 = m.Env.PyCode_NewEmpty(m, dn+3459, dn+41, c)
	a = m.M
	if a4 != 0 {
		goto ax
	}
	do = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < do {
		goto Y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dp
	if dp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Y:
	dq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dq {
		goto Z
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dr
	if dr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	if n == 0 {
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		goto e
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dt
	if dt == 0 {
		d1 = n
		goto al
	}
	goto e
o:
	gt = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dh = 0
	di = gt
	goto aj
af:
	gp = m.Env.PyErr_Occurred(m)
	a = m.M
	if gp != 0 {
		goto f
	}
	gq = m.G1
	gr = m.G3
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	m.Env.PyErr_SetString(m, gs, gq+41)
	a = m.M
	goto f
i:
	ar = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	*(*int32)(unsafe.Add(a, uint32(ae)+88)) = o
	if ar == 0 {
		goto j
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dx {
		goto j
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dy
	if dy != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
j:
	if ad == 0 {
		goto k
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dz {
		goto k
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dA
	if dA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	if ac == 0 {
		goto l
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dB {
		goto l
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dC
	if dC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
l:
	gx = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[197])))
	if H != 0 {
		goto ay
	}
	as = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if as == 0 {
		l = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(as))) = g
	dD = m.G1
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[197]))) = as
	*(*int64)(unsafe.Add(a, uint32(dD)+uint32(_consts[198]))) = 274877906945
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dE {
		l = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dE + 1
	l = g
	goto d
av:
	du = 0
	dv = m.G1
	dw = m.Env.PyCode_NewEmpty(m, dv+3459, dv+41, c)
	a = m.M
	if dw == du {
		goto e
	}
	ac = du
	g = dw
	ad = a3
	goto i
ax:
	gv = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if gv == n {
		ac = n
		g = a4
		ad = G
		goto i
	}
	gw = m.Env.PyException_SetTraceback(m, o, n)
	a = m.M
	ac = n
	g = a4
	ad = G
	goto i
ay:
	gy = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[198])))
	if p < 1 {
		goto aa
	}
	dF = p + -1
	gz = *(*int32)(unsafe.Add(a, uint32(H+dF<<3)+4))
	if gz < c {
		I = p
		goto m
	}
	if p == 1 {
		goto aa
	}
	at = 0
	a5 = dF
az:
	ah = int32(uint32(a5-at)>>1) + at
	a6 = *(*int32)(unsafe.Add(a, uint32(H+ah<<3)+4))
	if c < a6 {
		a7 = at
		a8 = ah
		goto aA
	}
	if c <= a6 {
		ai = ah
		goto aB
	}
	a7 = ah + 1
	a8 = a5
aA:
	if a7 < a8 {
		at = a7
		a5 = a8
		goto az
	}
	dG = ah
	dH = a6
aC:
	ai = dG + base.B2i32(dH < c)
aB:
	if p <= ai {
		I = ai
		goto m
	}
	a9 = H + ai<<3
	gB = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if gB != c {
		I = ai
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = g
	dI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dI {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dI + 1
aD:
	dJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dJ {
		l = g
		goto d
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dK
	if dK != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	l = g
	goto d
m:
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[231])))
	if p != gD {
		q = p
		au = H
		goto aE
	}
	dL = p + 64
	bb = m.Env.PyMem_Realloc(m, H, dL<<3)
	a = m.M
	if bb == 0 {
		l = g
		goto d
	}
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[231]))) = dL
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[197]))) = bb
	gE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[198])))
	q = gE
	au = bb
aE:
	if q <= I {
		dT = q
		goto aF
	}
	bd = (q - I) & 3
	if bd == 0 {
		be = q
		goto aG
	}
	av = q<<3 + au + -8
	dM = bd
aH:
	gP = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(av+8))) = gP
	dN = dM + -1
	if dN != 0 {
		av = av + -8
		dM = dN
		goto aH
	}
	be = q - bd
aG:
	if 4294967292 < uint32(I-q) {
		goto aI
	}
	J = be<<3 + au + -32
	dO = be
aJ:
	dP = J + 24
	gQ = *(*int64)(unsafe.Add(a, uint32(dP)))
	*(*int64)(unsafe.Add(a, uint32(J+32))) = gQ
	dQ = J + 16
	gR = *(*int64)(unsafe.Add(a, uint32(dQ)))
	dR = J + 8
	gS = *(*int64)(unsafe.Add(a, uint32(dR)))
	*(*int64)(unsafe.Add(a, uint32(dQ))) = gS
	*(*int64)(unsafe.Add(a, uint32(dP))) = gR
	gT = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(dR))) = gT
	dS = dO + -4
	if I < dS {
		J = J + -32
		dO = dS
		goto aJ
	}
aI:
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[198])))
	dT = gG
aF:
	gH = m.G1
	*(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[198]))) = dT + 1
	dU = au + I<<3
	*(*int32)(unsafe.Add(a, uint32(dU))) = g
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = c
	dV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dV {
		l = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dV + 1
	l = g
	goto d
aa:
	gA = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dG = 0
	dH = gA
	goto aC
am:
	d4 = 0
	goto an
}
