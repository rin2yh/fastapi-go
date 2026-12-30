//go:build !arm64 && !amd64

package p23

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p22"
	"unsafe"
)

func Fn2714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g0, qX, c, g1, qY, ef, qZ, bH, g2, q0, g3, g4, q1, q2, q3, eg int32
	var q4, bI, eh, g5, q5, q6, g6, c9, q7, q8, aN, g7, g8, g9, q9, ei int32
	var ra, bJ, ha, hb, rb, rc, rd, hc, ej, hd, am, an, re, rf, da, ek int32
	var he, hf, hg, hh, bK, hi, hj, az, rg, aA, hk, db, hl, hm, hn, ho int32
	var hp, hq, hr, hs, aO, ht, rh, ri, hu, dc, hv, hw, ao, hx, hy, hz int32
	var hA, hB, hC, dd, hD, hE, ap, rj, el, hF, rk, rl, hG, de, rm, rn int32
	var ro, hH, df, o, D, r, s, t, hI, hJ, rp, rq, g, hK, hL, hM int32
	var em, hN, hO, hP, rr, rs, rt, ru, hQ, hR, hS, hT, hU, rv, u, hV int32
	var hW, hX, en, rw, rx, hY, ry, hZ, h0, j, h1, h2, rz, rA, aP, rB int32
	var eo, ep, bL, eq, h3, er, h4, h5, h6, h7, bM, h8, h9, es, et, eu int32
	var rC, rD, ev, ia, ib, rE, ic, rF, rG, rH, rI, id, ie, rJ, rK, ig int32
	var ih, rL, rM, ii, dg, ij, ik, il, im, in, io, ip, bN, iq, dh, ir int32
	var is, rN, rO, it, ew, rP, iu, iv, rQ, rR, rS, rT, rU, rV, rW, rX int32
	var iw, ix, rY, z, di, bO, iy, ex, rZ, r0, bP, r1, aQ, iz, iA, iB int32
	var iC, ey, r2, r3, iD, iE, iF, iG, r4, r5, iH, ez, r6, iI, iJ, r7 int32
	var r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj, iK, iL, sk, aB int32
	var iM, iN, i, sl, sm, aR, sn, eA, eB, bQ, eC, iO, eD, iP, iQ, iR int32
	var iS, bR, iT, iU, eE, eF, eG, so, sp, eH, iV, iW, sq, iX, sr, ss int32
	var bS, iY, dj, iZ, i0, st, su, i1, eI, sv, i2, i3, sw, sx, sy, sz int32
	var sA, sB, sC, sD, i4, i5, sE, A, i6, eJ, sF, sG, bT, sH, aS, i7 int32
	var i8, sI, sJ, sK, sL, sM, i9, ja, jb, jc, jd, sN, sO, je, jf, jg int32
	var jh, ji, jj, sP, sQ, jk, eK, sR, jl, jm, sS, sT, sU, sV, sW, sX int32
	var sY, sZ, jn, jo, s0, aq, jp, jq, jr, js, dk, dl, f, aT, U, dm int32
	var b, p, e, s1, s2, bU, eL, jt, eM, ju, jv, jw, jx, bV, jy, eN int32
	var eO, eP, s3, s4, eQ, jz, eR, s5, jA, s6, s7, bW, jB, dn, jC, jD int32
	var s8, s9, aU, eS, jE, jF, jG, ta, tb, tc, td, te, tf, tg, th, jH int32
	var jI, ti, aC, jJ, jK, eT, tj, jL, eU, tk, bX, tl, d, jM, jN, eV int32
	var jO, jP, jQ, jR, jS, V, jT, tm, tn, jU, jV, jW, jX, jY, to, tp int32
	var bY, jZ, j0, j1, tq, tr, aV, eW, j2, j3, j4, ts, tt, tu, tv, tw int32
	var tx, ty, tz, j5, tA, eX, tB, bZ, j6, j7, tC, tD, tE, j8, h, b0 int32
	var tF, j9, tG, tH, eY, ka, tI, eZ, kb, e0, W, tJ, tK, tL, tM, tN int32
	var do, kc, kd, tO, ke, tP, dp, e1, kf, kg, kh, ki, kj, b1, kk, kl int32
	var e2, e3, e4, tQ, tR, km, kn, tS, e5, ko, tT, e6, kp, e7, X, tU int32
	var tV, tW, tX, tY, dq, kq, kr, tZ, t0, t1, t2, t3, ks, t4, e8, e9 int32
	var t5, t6, t7, kt, t8, t9, fa, fb, ua, ub, ku, uc, ud, ue, kv, uf int32
	var fc, dr, ug, kw, uh, kx, ui, uj, uk, fd, ds, ul, ky, um, kz, un int32
	var uo, Y, up, uq, ur, us, ut, dt, kA, kB, fe, ff, ar, kC, uu, uv int32
	var uw, ux, uy, kD, kE, uz, uA, uB, k, kF, kG, kH, b2, kI, kJ, kK int32
	var uC, uD, aW, fg, kL, kM, kN, uE, uF, uG, uH, uI, uJ, uK, uL, kO int32
	var uM, uN, aX, fh, kP, kQ, kR, uO, uP, uQ, uR, uS, uT, uU, uV, kS int32
	var kT, uW, kU, kV, uX, aY, E, uY, uZ, u0, du, fi, kW, kX, kY, kZ int32
	var k0, b3, k1, fj, fk, fl, u1, u2, fm, k2, u3, u4, fn, aD, k3, k4 int32
	var k5, u5, u6, aZ, fo, k6, k7, k8, u7, u8, u9, va, vb, vc, vd, ve int32
	var k9, la, vf, a0, x, vg, vh, fp, b4, fq, lb, fr, lc, ld, le, lf int32
	var b5, lg, fs, ft, fu, vi, vj, fv, lh, fw, vk, li, vl, vm, b6, lj int32
	var dv, b7, lk, ll, fx, vn, vo, a1, fy, lm, ln, lo, vp, vq, vr, vs int32
	var vt, vu, vv, vw, lp, lq, vx, a2, Z, lr, vy, vz, a3, fz, ls, lt int32
	var lu, vA, vB, vC, vD, vE, vF, vG, vH, lv, lw, vI, aE, b8, lx, fA int32
	var vJ, fB, ly, vK, b9, vL, l, lz, lA, lB, lC, lD, lE, lF, vM, fC int32
	var vN, ca, lG, lH, vO, vP, vQ, lI, fD, vR, vS, vT, vU, vV, n, cb int32
	var vW, lJ, vX, vY, fE, lK, vZ, lL, aa, v0, v1, v2, v3, v4, dw, lM int32
	var lN, v5, lO, v6, dx, fF, lP, lQ, lR, lS, lT, cc, lU, lV, fG, fH int32
	var fI, v7, v8, lW, lX, v9, fJ, lY, wa, lZ, ab, wb, wc, wd, we, wf int32
	var dy, l3, l4, wg, wh, wi, wj, wk, l5, wl, fK, wm, wn, wo, fL, l6 int32
	var wp, wq, fM, wr, ws, l7, wt, fN, wu, wv, fO, l8, ww, dz, wx, l9 int32
	var wy, ma, wz, fP, wA, wB, dA, wC, mb, wD, mc, wE, fQ, wF, ac, wG int32
	var wH, wI, wJ, wK, dB, md, me, fR, fS, as, mf, wL, wM, q, mg, mh int32
	var mi, mj, wN, fT, wO, wP, a4, fU, mk, ml, wQ, fV, wR, cd, mm, mn int32
	var wS, wT, wU, mo, fW, mp, mq, wV, wW, wX, wY, wZ, w0, w1, w2, mr int32
	var ms, w3, a5, mt, mu, fX, ce, fY, mv, mw, mx, my, mz, w4, w5, a6 int32
	var fZ, mA, mB, mC, w6, w7, w8, w9, xa, xb, xc, xd, mD, mE, xe, a7 int32
	var f0, cf, mF, mG, y, xf, xg, f1, cg, f2, mH, f3, mI, mJ, mK, mL int32
	var ch, mM, f4, f5, f6, xh, xi, f7, mN, f8, xj, mO, xk, xl, ci, mP int32
	var dC, cj, mQ, mR, mS, mT, xm, f9, xn, ck, mU, mV, xo, xp, xq, mW int32
	var B, mX, xr, xs, a8, ga, mY, mZ, m0, xt, xu, xv, xw, xx, xy, xz int32
	var xA, m1, m2, xB, a9, aF, m3, xC, xD, ba, gb, m4, m5, m6, xE, xF int32
	var xG, xH, xI, xJ, xK, xL, m7, m8, xM, bb, ad, m9, gc, xN, na, xO int32
	var cl, xP, cm, nb, nc, nd, ne, nf, ng, xQ, xR, xS, xT, xU, xV, xW int32
	var xX, dD, gd, nh, ni, nj, nk, cn, nl, nm, nn, F, dE, no, np, nq int32
	var nr, ns, nt, G, xY, xZ, x0, x1, nu, nv, nw, nx, ny, nz, x2, ge int32
	var x3, co, nA, nB, x4, x5, x6, nC, v, nD, x7, x8, cp, gf, nE, nF int32
	var nG, x9, ya, yb, yc, yd, ye, yf, yg, nH, nI, yh, bc, nJ, yi, yj int32
	var bd, gg, nK, nL, nM, yk, yl, ym, yn, yo, yp, yq, yr, nN, nO, ys int32
	var be, ae, nP, gh, yt, yu, yv, cq, yw, cr, nQ, nR, gi, nS, nT, nU int32
	var nV, yx, yy, gj, gk, nW, nX, nY, nZ, cs, bf, n0, n1, H, n2, n3 int32
	var n4, n5, n6, n7, ct, yz, yA, yB, yC, n8, n9, oa, ob, oc, od, yD int32
	var gl, yE, cu, oe, of, yF, yG, yH, og, w, oh, yI, yJ, cv, gm, oi int32
	var oj, ok, yK, yL, yM, yN, yO, yP, yQ, yR, ol, om, yS, bg, yT, yU int32
	var yV, yW, yX, on, yY, yZ, bh, gn, oo, op, oq, y0, y1, y2, y3, y4 int32
	var y5, y6, y7, or, os, y8, bi, af, ot, gp, y9, gq, za, zb, cw, zc int32
	var cx, ou, ov, gr, ow, ox, oy, oz, zd, ze, gs, gt, oA, oB, oC, oD int32
	var bj, cy, oE, oF, gu, oG, oH, oI, oJ, oK, oL, bk, oM, zf, bl, oN int32
	var oO, gv, dF, cz, oP, oQ, oR, oS, oT, zg, zh, bm, gw, oU, oV, oW int32
	var zi, zj, zk, zl, zm, zn, zo, zp, zq, zr, zs, zt, zu, oX, oY, zv int32
	var bn, gx, cA, oZ, o0, o1, o2, o3, bo, bp, bq, br, o4, gy, gz, o5 int32
	var cB, o6, o7, o8, zw, zx, bs, gA, o9, pa, pb, zy, zz, zA, zB, zC int32
	var zD, zE, zF, pc, pd, zG, bt, gB, cC, pe, pf, aG, aH, aI, pg, bu int32
	var gC, cD, ph, pi, aJ, aK, aL, bv, gD, cE, pj, pk, cF, cG, bw, bx int32
	var pl, C, pm, cH, cI, cJ, cK, pn, po, pp, pq, pr, ps, pt, zH, zI int32
	var cL, gE, zJ, zK, dG, pu, pv, pw, px, py, pz, zL, gF, pA, zM, zN int32
	var dH, pB, pC, at, au, av, aw, ax, ay, ag, ah, ai, aj, ak, al, gG int32
	var I, J, K, L, N, O, P, Q, R, S, T, pD, gH, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, cM, cN, cO, cP, cQ, cR, cS, cT, gI, pE, pF int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, pG, pH, pI, pJ, pK, dQ int32
	var pL, pM, pN, pO, pP, pQ, pR, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, gU, gV, c4, by, dR, dS, dT, gW, dU, bz, bA, bB, dV, dW int32
	var dX, dY, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, gX, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, p3, p4, d8, d9, aM, ea, eb, ec, ed int32
	var ee, p5, p6, gY, gZ, bC, bD, bE, bF, bG, p7, p8, p9, qa, qb, qc int32
	var qd, qe, qf, qg int32
	var zO, zP, qh, qi, zQ, zR, qj, qk, zS, zT, ql, qm, zU, zV, qn, qo int64
	var zW, zX, qp, qq, zY, zZ, qr, qs, z0, z1, qt, qu, z2, z3, qv, qw int64
	var z4, z5, qx, qy, z6, z7, qz, qA, z8, z9, qB, qC, Aa, Ab, qD, qE int64
	var Ac, Ad, qF, qG, Ae, Af, qH, qI, Ag, Ah, qJ, qK, Ai, Aj, qL, qM int64
	var Ak, Al, qN, qO, Am, An, qP, qQ, Ao, Ap, qR, qS, Aq, Ar, qT, qU int64
	var As, At, qV, qW int64
	var Au, Av, Aw, Ax, Ay, Az, AA, AB, c5, c6, AC, AD, AE, AF, AG, AH float64
	var AI, c7, c8, AJ, AK, AL, AM, AN, AO, AP, AQ, AR, AS float64
	_, _, _, _, _, _, _ = sj, sM, uy, vV, xX, yX, zu
	g0 = 0
	qX = m.G0
	c = qX - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = g0
	g1 = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[0])))
	ef = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[1])))
	qZ = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, qY, ef, qZ)
	a = m.M
	if bH == g0 {
		goto cQ
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if g2 < 1073741824 {
		goto cR
	}
	q0 = m.G5
	if bH != q0 {
		goto Z
	}
aK:
	rj = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[2])))
	hF = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < hF {
		hG = el
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = hF + 1
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[2])))
	hG = rl
cS:
	de = c + 116
	rm = m.G5
	rn = m.G12
	ro = m.G11
	hH = base.B2i32(l2 == ro)
	df = 0
	o = hG
	D = df
	r = df
	s = df
	t = df
u:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l0
	hI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hI {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hI + 1
cT:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = hJ
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l0
	g = m.Env.PyObject_VectorcallMethod(m, rq, c+112, int32(-2147483647), hJ)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hK {
		goto aL
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hL
	if hL != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aL:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = hM
	if g != 0 {
		goto cU
	}
	em = 0
	I = c
	J = em
	K = s
	L = 124
	N = t
	O = hM
	P = em
	Q = em
	R = D
	S = r
	T = o
g:
	pD = 0
	c4 = I
	by = J
	dR = pD
	dS = K
	dT = pD
	gW = L
	dU = N
	bz = O
	bA = P
	bB = Q
	dV = R
	dW = S
	dX = T
aM:
	dY = *(*int32)(unsafe.Add(a, uint32(c4)+124))
	if dY == 0 {
		goto aa
	}
	pS = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < pS {
		goto aa
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = pT
	if pT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
aa:
	if bB == 0 {
		goto ab
	}
	pU = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < pU {
		goto ab
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = pV
	if pV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ab:
	if bz == 0 {
		goto ac
	}
	pW = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pW {
		goto ac
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = pX
	if pX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ac:
	if by == 0 {
		goto ad
	}
	pY = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < pY {
		goto ad
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pZ
	if pZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ad:
	if bA == 0 {
		goto ae
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < p0 {
		goto ae
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = p1
	if p1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ae:
	p2 = m.G1
	Fn2629(m, p2+53548, gW, p2+2013)
	a = m.M
	gX = 0
	if dT == gX {
		d8 = c4
		d9 = gX
		aM = dR
		ea = dS
		eb = dU
		ec = dV
		ed = dW
		ee = dX
		goto af
	}
	dZ = c4
	d0 = gX
	d1 = dR
	d2 = dS
	d3 = dT
	d4 = dU
	d5 = dV
	d6 = dW
	d7 = dX
cV:
	p3 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < p3 {
		d8 = dZ
		d9 = d0
		aM = d1
		ea = d2
		eb = d4
		ec = d5
		ed = d6
		ee = d7
		goto af
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = p4
	if p4 != 0 {
		d8 = dZ
		d9 = d0
		aM = d1
		ea = d2
		eb = d4
		ec = d5
		ed = d6
		ee = d7
		goto af
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
	d8 = dZ
	d9 = d0
	aM = d1
	ea = d2
	eb = d4
	ec = d5
	ed = d6
	ee = d7
af:
	if aM == 0 {
		goto ag
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < p5 {
		goto ag
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = p6
	if p6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ag:
	gY = d8
	gZ = d9
	bC = ec
	bD = ed
	bE = ee
	bF = ea
	bG = eb
aN:
	if bE == 0 {
		goto ah
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < p7 {
		goto ah
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = p8
	if p8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ah:
	if bF == 0 {
		goto ai
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < p9 {
		goto ai
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = qa
	if qa != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ai:
	if bG == 0 {
		goto aj
	}
	qb = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < qb {
		goto aj
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = qc
	if qc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aj:
	if bD == 0 {
		goto ak
	}
	qd = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < qd {
		goto ak
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = qe
	if qe != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ak:
	if bC == 0 {
		goto al
	}
	qf = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < qf {
		goto al
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = qg
	if qg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
al:
	m.G0 = gY + 128
	return gZ
am:
	c4 = gK
	by = gL
	dR = 0
	dS = gM
	dT = gN
	gW = gO
	dU = gP
	bz = gQ
	bA = gR
	bB = gS
	dV = gT
	dW = gU
	dX = gV
	goto aM
cW:
	gJ = 0
	gK = cU
	gL = gJ
	gM = cV
	gN = cW
	gO = cX
	gP = c3
	gQ = cY
	gR = gJ
	gS = gJ
	gT = c0
	gU = c1
	gV = c2
	goto am
aO:
	pP = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < pP {
		goto aP
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = pQ
	if pQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
aP:
	pR = 0
	gK = pG
	gL = pR
	gM = pN
	gN = pI
	gO = pJ
	gP = pO
	gQ = pK
	gR = 0
	gS = pR
	gT = pL
	gU = pH
	gV = pM
	goto am
Q:
	if cZ == 0 {
		goto cW
	}
	pG = cU
	pH = c1
	pI = cW
	pJ = cX
	pK = cY
	dQ = cZ
	pL = c0
	pM = c2
	pN = cV
	pO = c3
	goto aO
an:
	gI = 0
	pE = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < pE {
		cU = c
		cV = cN
		cW = gI
		cX = cO
		cY = cP
		cZ = cQ
		c0 = g
		c1 = cR
		c2 = cS
		c3 = cT
		goto Q
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = pF
	if pF != 0 {
		cU = c
		cV = cN
		cW = gI
		cX = cO
		cY = cP
		cZ = cQ
		c0 = g
		c1 = cR
		c2 = cS
		c3 = cT
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	cU = c
	cV = cN
	cW = gI
	cX = cO
	cY = cP
	cZ = cQ
	c0 = g
	c1 = cR
	c2 = cS
	c3 = cT
	goto Q
R:
	cM = dI
	cN = dO
	cO = dJ
	cP = dK
	cQ = dL
	cR = dM
	cS = dN
	cT = dP
	goto an
ao:
	dI = u
	dJ = 125
	dK = gH
	dL = 0
	dM = r
	dN = o
	dO = s
	dP = t
	goto R
aQ:
	ap = 0
	I = c
	J = ap
	K = hD
	L = hE
	N = ap
	O = ap
	P = ap
	Q = ap
	R = ap
	S = ap
	T = ap
	goto g
aR:
	hD = 0
	hE = 117
	goto aQ
Z:
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g6 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g6 + 1
cX:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = c9
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l0
	aN = m.Env.PyObject_VectorcallMethod(m, q8, c+112, int32(-2147483647), c9)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g7 {
		goto aS
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g8
	if g8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aS:
	if aN != 0 {
		goto cY
	}
	hD = c9
	hE = 118
	goto aQ
aT:
	if 1073741823 < eh {
		goto aU
	}
	g5 = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = g5
	if g5 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	q5 = m.G5
	if bI == q5 {
		goto aK
	}
	goto Z
cQ:
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 == 0 {
		goto cZ
	}
	q1 = m.G15
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	q3 = m.Env.PyErr_GivenExceptionMatches(m, g4, q2)
	a = m.M
	if q3 == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	eg = Fn2643(m, ef)
	a = m.M
	if eg == 0 {
		goto aR
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(eg)))
	bI = eg
	eh = q4
	goto aT
cR:
	g3 = g2 + 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = g3
	bI = bH
	eh = g3
	goto aT
aU:
	q6 = m.G5
	if bI == q6 {
		goto aK
	}
	goto Z
cY:
	g9 = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[0])))
	ei = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[1])))
	ra = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, q9, ei, ra)
	a = m.M
	if bJ == 0 {
		goto c0
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ha {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ha + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bJ
	an = bJ
c2:
	re = *(*int32)(unsafe.Add(a, uint32(an)+4))
	rf = m.G28
	if re == rf {
		goto c3
	}
	bK = an
	hi = c + 116
	hj = -2147483647
	az = 0
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = az
	rg = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[5])))
	if aA == 0 {
		hs = az
		goto c5
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hk {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = hk + 1
c6:
	db = m.Env.PyObject_Vectorcall(m, bK, hi, hj, aA)
	a = m.M
	if az == 0 {
		goto ap
	}
	hl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hl {
		goto ap
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hm
	if hm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ap:
	hn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hn {
		goto aV
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ho
	if ho != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aV:
	hp = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hp {
		goto aW
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hq
	if hq != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aW:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = hr
	if db != 0 {
		goto c7
	}
	hs = hr
c5:
	aO = 0
	cU = c
	cV = aO
	cW = aN
	cX = 119
	cY = aO
	cZ = hs
	c0 = aO
	c1 = aO
	c2 = aO
	c3 = aO
	goto Q
c0:
	hb = m.Env.PyErr_Occurred(m)
	a = m.M
	if hb == 0 {
		goto aX
	}
	rb = m.G15
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = m.Env.PyErr_GivenExceptionMatches(m, hb, rc)
	a = m.M
	if rd != 0 {
		goto c8
	}
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = hc
	hd = hc
c9:
	am = 0
	gK = c
	gL = am
	gM = hd
	gN = aN
	gO = 119
	gP = am
	gQ = am
	gR = am
	gS = am
	gT = am
	gU = am
	gV = am
	goto am
aX:
	ej = Fn2643(m, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ej
	if ej != 0 {
		an = ej
		goto c2
	}
	hd = c9
	goto c9
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
c3:
	da = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(an)+12))
	he = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < he {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = he + 1
da:
	hf = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < hf {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = hf + 1
db:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = da
	hg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hg {
		goto aY
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hh
	if hh != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aY:
	bK = da
	hi = c + 112
	hj = 2
	az = ek
	goto c4
c7:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l1
	ht = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ht {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ht + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = db
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l1
	hu = 0
	dc = m.Env.PyObject_VectorcallMethod(m, ri, c+112, int32(-2147483646), hu)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hv {
		goto aZ
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hw
	if hw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	if dc == 0 {
		ao = 0
		c4 = c
		by = ao
		dR = db
		dS = hu
		dT = aN
		gW = 120
		dU = ao
		bz = ao
		bA = ao
		bB = ao
		dV = ao
		dW = ao
		dX = ao
		goto aM
	}
	hx = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < hx {
		goto a0
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = hy
	if hy != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
a0:
	hz = m.G5
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < hA {
		hC = hz
		goto dd
	}
	hB = m.G5
	*(*int32)(unsafe.Add(a, uint32(hB))) = hA + 1
	hC = hB
dd:
	dd = 0
	dZ = c
	d0 = hC
	d1 = db
	d2 = dd
	d3 = aN
	d4 = dd
	d5 = dd
	d6 = dd
	d7 = 0
	goto cV
h:
	gG = 0
	I = c
	J = gG
	K = ag
	L = ah
	N = ai
	O = aj
	P = gG
	Q = gG
	R = g
	S = ak
	T = al
	goto g
de:
	ag = ax
	ah = at
	ai = ay
	aj = au
	ak = av
	al = aw
	goto h
cU:
	hN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hN {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hN + 1
df:
	if D == 0 {
		goto aq
	}
	hO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hO {
		goto aq
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hP
	if hP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	rr = m.G11
	if g == rr {
		goto a1
	}
	rs = m.G12
	if g == rs {
		goto a1
	}
	rt = m.G5
	if g != rt {
		goto dg
	}
a1:
	ru = m.G11
	hS = base.B2i32(g == ru)
dh:
	hT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hT {
		goto a2
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hU
	if hU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a2:
	if hS == 0 {
		goto di
	}
	rv = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[7])))
	hV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hV {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hV + 1
dj:
	hW = 0
	hX = m.Env.PyObject_Size(m, g)
	a = m.M
	if hX == -1 {
		gH = hW
		goto ao
	}
	en = m.Env.PyLong_FromSsize_t(m, hX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = en
	if en == 0 {
		gH = hW
		goto ao
	}
	rw = *(*int32)(unsafe.Add(a, uint32(en)+4))
	rx = m.G26
	if rw == rx {
		goto dk
	}
	hY = 0
	ry = Fn2715(m, c+124)
	a = m.M
	if ry < hY {
		gH = hY
		goto ao
	}
dk:
	if s == 0 {
		goto ar
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hZ {
		goto ar
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = h0
	if h0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ar:
	j = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if t == 0 {
		goto as
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h1 {
		goto as
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h2
	if h2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	rz = m.G5
	rA = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[7])))
	if j == rz {
		goto a3
	}
	rB = m.G5
	if aP == rB {
		goto a3
	}
	eo = 0
	ep = 1
	if j == aP {
		dk = eo
		dl = ep
		goto S
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if bL != eq {
		goto dl
	}
	bM = int32(uint32(bL) >> 3)
dm:
	if bM == 0 {
		dk = eo
		dl = ep
		goto S
	}
	if bM == 1 {
		goto dn
	}
	h8 = bM << 2
	h9 = 8
	es = bM
	et = j + h8 + h9
	eu = aP + h8 + h9
do:
	rC = *(*int32)(unsafe.Add(a, uint32(et)))
	rD = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = rC - rD
	if uint32(es) < 2 {
		bN = ev
		goto a4
	}
	ia = -4
	if ev == 0 {
		es = es + -1
		et = et + ia
		eu = eu + ia
		goto do
	}
	bN = ev
a4:
	if bN == 0 {
		dk = eo
		dl = ep
		goto S
	}
	if bL&2 != 0 {
		goto dp
	}
	iq = bN
dq:
	dh = iq
at:
	ir = base.B2i32(0 < dh)
dr:
	if ir == 0 {
		goto a5
	}
	is = *(*int32)(unsafe.Add(a, uint32(j)+4))
	rN = m.G26
	rO = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[8])))
	if is != rN {
		goto ds
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ew&1 == 0 {
		goto dt
	}
	rP = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	z = rP
v:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = z
	di = 126
	bO = 0
	if z == bO {
		ag = u
		ah = di
		ai = j
		aj = bO
		ak = r
		al = o
		goto h
	}
	iy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(iy)+56))
	if ex == 0 {
		goto a6
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	if rZ == 0 {
		goto a6
	}
	r0 = m.G5
	bP = m.Env.PySlice_New(m, z, j, r0)
	a = m.M
	if bP == 0 {
		ag = u
		ah = di
		ai = j
		aj = bO
		ak = r
		al = o
		goto h
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	aQ = m.T0[r1].(func(*base.Module, int32, int32) int32)(m, g, bP)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iz {
		goto a7
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iA
	if iA != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
a7:
	if aQ == 0 {
		ag = u
		ah = di
		ai = j
		aj = bO
		ak = r
		al = o
		goto h
	}
	iB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iB {
		goto a8
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iC
	if iC != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a8:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ey
	r2 = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[9])))
	iD = Fn2687(m, aQ, r3)
	a = m.M
	if ey <= iD {
		goto du
	}
	cM = aQ
	cN = u
	cO = 126
	cP = ey
	cQ = 0
	cR = r
	cS = o
	cT = j
	goto an
dg:
	hQ = 0
	hR = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if hQ <= hR {
		hS = hR
		goto dh
	}
	dI = g
	dJ = 124
	dK = hQ
	dL = 0
	dM = r
	dN = o
	dO = s
	dP = t
	goto R
i:
	goto de
n:
	dm = f + 8
	b = u
	p = r
	e = o
e:
	s1 = m.G5
	if f == s1 {
		goto a9
	}
	s2 = m.G5
	if b == s2 {
		goto a9
	}
	if b == f {
		goto T
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bU != eL {
		goto dv
	}
	bV = int32(uint32(bU) >> 3)
dw:
	if bV == 0 {
		goto T
	}
	if bV == 1 {
		goto dx
	}
	jy = bV << 2
	eN = bV
	eO = dm + jy
	eP = b + jy + 8
dy:
	s3 = *(*int32)(unsafe.Add(a, uint32(eP)))
	s4 = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = s3 - s4
	if uint32(eN) < 2 {
		bW = eQ
		goto ba
	}
	jz = -4
	if eQ == 0 {
		eN = eN + -1
		eO = eO + jz
		eP = eP + jz
		goto dy
	}
	bW = eQ
ba:
	if bW == 0 {
		goto T
	}
	if bU&2 != 0 {
		goto dz
	}
	jB = bW
dA:
	dn = jB
au:
	jC = int32(uint32(dn) >> 31)
dB:
	if jC == 0 {
		goto T
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s8 = m.G26
	s9 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[8])))
	if jD != s8 {
		goto dC
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eS&1 == 0 {
		goto dD
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jE {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = jE + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aU
	jJ = aU
dF:
	jK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(jK)+56))
	if eT == 0 {
		goto bb
	}
	tj = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	if tj == 0 {
		goto bb
	}
	jL = 134
	eU = 0
	tk = m.G5
	bX = m.Env.PySlice_New(m, b, jJ, tk)
	a = m.M
	if bX == eU {
		at = jL
		au = eU
		av = p
		aw = e
		ax = b
		ay = f
		goto i
	}
	tl = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	d = m.T0[tl].(func(*base.Module, int32, int32) int32)(m, g, bX)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jM {
		goto bc
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jN
	if jN != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bc:
	if d == 0 {
		at = jL
		au = eU
		av = p
		aw = e
		ax = b
		ay = f
		goto i
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jO = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < jO {
		goto bd
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = jP
	if jP != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bd:
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = jQ
	if p == jQ {
		goto av
	}
	jR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jR {
		goto av
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jS
	if jS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
av:
	V = 0
	jT = 135
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[10])))
	jU = Fn2687(m, d, tn)
	a = m.M
	if jU < V {
		C = jT
		goto f
	}
	if jU == 0 {
		goto be
	}
	if hH|(base.B2i32(l2 == rn)|base.B2i32(l2 == rm)) != 0 {
		jX = hH
		goto dG
	}
	jV = 0
	jW = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if jW < jV {
		bw = jT
		bx = jV
		goto o
	}
	jX = jW
dG:
	if jX == 0 {
		goto be
	}
	jY = 136
	to = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[11])))
	bY = m.Env.PyNumber_Add(m, e, tp)
	a = m.M
	if bY == 0 {
		C = jY
		goto f
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jZ {
		goto bf
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j0
	if j0 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bf:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tq = m.G26
	tr = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[8])))
	if j1 != tq {
		goto dH
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eW&1 == 0 {
		goto dI
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < j2 {
		cE = aV
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = j2 + 1
	cE = aV
bg:
	pj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < pj {
		b = cE
		p = d
		e = bY
		goto e
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = pk
	if pk != 0 {
		b = cE
		p = d
		e = bY
		goto e
	}
	cF = cE
	cG = bY
U:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	b = cF
	p = d
	e = cG
	goto e
S:
	f = j
	aT = dk
	U = dl
	goto n
bh:
	if ig == 0 {
		goto V
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ih {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ih + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = o
	rL = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l1
	ii = 0
	dg = m.Env.PyObject_VectorcallMethod(m, rM, c+112, int32(-2147483646), ii)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ij {
		goto bi
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ik
	if ik != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bi:
	if dg != 0 {
		goto dK
	}
	at = 151
	au = ii
	av = r
	aw = o
	ax = s
	ay = t
	goto i
dn:
	rJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	rK = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	bN = rJ - rK
	goto a4
di:
	rF = m.G11
	if o == rF {
		goto bj
	}
	rG = m.G12
	if o == rG {
		goto bj
	}
	rH = m.G5
	if o != rH {
		goto dL
	}
bj:
	rI = m.G11
	ig = base.B2i32(o == rI)
	goto bh
a3:
	ib = 0
	rE = m.Env.PyObject_RichCompare(m, j, aP, int32(4))
	a = m.M
	ic = Fn2693(m, rE)
	a = m.M
	if ib <= ic {
		ir = ic
		goto dr
	}
	ag = u
	ah = 126
	ai = j
	aj = ib
	ak = r
	al = o
	goto h
dl:
	h3 = 3
	er = bL & h3
	h4 = eq & h3
	if !(uint32(er) <= uint32(h4)) {
		dh = -1
		goto at
	}
	if !(uint32(h4) <= uint32(er)) {
		dh = 1
		goto at
	}
	h5 = 3
	h6 = int32(uint32(bL) >> (uint(h5) % 32))
	h7 = (h6 - int32(uint32(eq)>>(uint(h5)%32))) * (1 - er)
	if h7 != 0 {
		dh = h7
		goto at
	}
	bM = h6
	goto dm
dL:
	id = 0
	ie = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if id <= ie {
		ig = ie
		goto bh
	}
	at = 150
	au = id
	av = r
	aw = o
	ax = s
	ay = t
	goto i
V:
	in = m.G5
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < io {
		gY = c
		gZ = in
		bC = g
		bD = r
		bE = o
		bF = s
		bG = t
		goto aN
	}
	ip = m.G5
	*(*int32)(unsafe.Add(a, uint32(ip))) = io + 1
	gY = c
	gZ = ip
	bC = g
	bD = r
	bE = o
	bF = s
	bG = t
	goto aN
dK:
	il = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < il {
		goto V
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = im
	if im != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	goto V
dp:
	iq = 0 - bN
	goto dq
a5:
	dk = 0
	dl = 1
	goto S
dM:
	iw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if iu != 0 {
		goto dN
	}
	ix = iw
dO:
	rY = m.Env.PyLong_FromLong(m, ix+-1)
	a = m.M
	z = rY
	goto v
ds:
	rV = m.G27
	if is != rV {
		goto dP
	}
	Au = *(*float64)(unsafe.Add(a, uint32(j)+8))
	rW = m.Env.PyFloat_FromDouble(m, base.F64_add(Au, float64(-1)))
	a = m.M
	z = rW
	goto v
dt:
	iu = ew & 2
	iv = int32(uint32(ew) >> 3)
	if iv == 1 {
		goto dM
	}
	if iv != 2 {
		goto dQ
	}
	zO = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	zP = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	qh = zO<<30 | zP
	if iu != 0 {
		goto dR
	}
	qi = qh
dS:
	rQ = m.Env.PyLong_FromLongLong(m, qi+-1)
	a = m.M
	z = rQ
	goto v
dQ:
	rR = m.G26
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+48))
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+4))
	rU = m.T0[rT].(func(*base.Module, int32, int32) int32)(m, j, it)
	a = m.M
	z = rU
	goto v
dR:
	qi = 0 - qh
	goto dS
dP:
	rX = m.Env.PyNumber_Subtract(m, j, it)
	a = m.M
	z = rX
	goto v
dN:
	ix = 0 - iw
	goto dO
p:
	if aB != 0 {
		goto dT
	}
	ag = u
	ah = 127
	ai = j
	aj = 0
	ak = r
	al = o
	goto h
dU:
	iK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if iI != 0 {
		goto dV
	}
	iL = iK
dW:
	sk = m.Env.PyLong_FromLong(m, iL+-1)
	a = m.M
	aB = sk
	goto p
a6:
	sf = *(*int32)(unsafe.Add(a, uint32(iy)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = sf
	sg = m.G1
	sh = m.G13
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	sj = m.Env.PyErr_Format(m, si, sg+52105, c+80)
	a = m.M
	ag = u
	ah = di
	ai = j
	aj = bO
	ak = r
	al = o
	goto h
du:
	iE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iE {
		goto bk
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iF
	if iF != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bk:
	if iD == 0 {
		goto a5
	}
	iG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r4 = m.G26
	r5 = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[8])))
	if iG != r4 {
		goto dX
	}
	ez = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ez&1 == 0 {
		goto dY
	}
	r6 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	aB = r6
	goto p
dX:
	sc = m.G27
	if iG != sc {
		goto dZ
	}
	Av = *(*float64)(unsafe.Add(a, uint32(j)+8))
	sd = m.Env.PyFloat_FromDouble(m, base.F64_add(Av, float64(-1)))
	a = m.M
	aB = sd
	goto p
dY:
	iI = ez & 2
	iJ = int32(uint32(ez) >> 3)
	if iJ == 1 {
		goto dU
	}
	if iJ != 2 {
		goto d0
	}
	zQ = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	zR = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	qj = zQ<<30 | zR
	if iI != 0 {
		goto d1
	}
	qk = qj
d2:
	r7 = m.Env.PyLong_FromLongLong(m, qk+-1)
	a = m.M
	aB = r7
	goto p
d0:
	r8 = m.G26
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)+48))
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+4))
	sb = m.T0[sa].(func(*base.Module, int32, int32) int32)(m, j, iH)
	a = m.M
	aB = sb
	goto p
d1:
	qk = 0 - qj
	goto d2
dZ:
	se = m.Env.PyNumber_Subtract(m, j, iH)
	a = m.M
	aB = se
	goto p
dV:
	iL = 0 - iK
	goto dW
dT:
	iM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iM {
		goto bl
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iN
	if iN != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bl:
	i = aB
d3:
	sl = m.G5
	sm = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[7])))
	if i == sl {
		goto bm
	}
	sn = m.G5
	if aR == sn {
		goto bm
	}
	eA = 1
	eB = 0
	if i == aR {
		f = i
		aT = eA
		U = eB
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if bQ != eC {
		goto d4
	}
	bR = int32(uint32(bQ) >> 3)
d5:
	if bR == 0 {
		f = i
		aT = eA
		U = eB
		goto n
	}
	if bR == 1 {
		goto d6
	}
	iT = bR << 2
	iU = 8
	eE = bR
	eF = i + iT + iU
	eG = aR + iT + iU
d7:
	so = *(*int32)(unsafe.Add(a, uint32(eF)))
	sp = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = so - sp
	if uint32(eE) < 2 {
		bS = eH
		goto bn
	}
	iV = -4
	if eH == 0 {
		eE = eE + -1
		eF = eF + iV
		eG = eG + iV
		goto d7
	}
	bS = eH
bn:
	if bS == 0 {
		f = i
		aT = eA
		U = eB
		goto n
	}
	if bQ&2 != 0 {
		goto d8
	}
	iY = bS
d9:
	dj = iY
aw:
	iZ = base.B2i32(0 < dj)
ea:
	if iZ != 0 {
		goto eb
	}
	f = i
	aT = 1
	U = 0
	goto n
bo:
	ag = u
	ah = 129
	ai = i
	aj = js
	ak = r
	al = o
	goto h
ec:
	ag = u
	ah = jr
	ai = i
	aj = 0
	ak = r
	al = o
	goto h
d6:
	sr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ss = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	bS = sr - ss
	goto bn
bm:
	iW = 0
	sq = m.Env.PyObject_RichCompare(m, i, aR, int32(4))
	a = m.M
	iX = Fn2693(m, sq)
	a = m.M
	if iW <= iX {
		iZ = iX
		goto ea
	}
	js = iW
	goto bo
d4:
	iO = 3
	eD = bQ & iO
	iP = eC & iO
	if !(uint32(eD) <= uint32(iP)) {
		dj = -1
		goto aw
	}
	if !(uint32(iP) <= uint32(eD)) {
		dj = 1
		goto aw
	}
	iQ = 3
	iR = int32(uint32(bQ) >> (uint(iQ) % 32))
	iS = (iR - int32(uint32(eC)>>(uint(iQ)%32))) * (1 - eD)
	if iS != 0 {
		dj = iS
		goto aw
	}
	bR = iR
	goto d5
d8:
	iY = 0 - bS
	goto d9
eb:
	i0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	st = m.G26
	su = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[8])))
	if i0 != st {
		goto ed
	}
	eI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eI&1 == 0 {
		goto ee
	}
	sv = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	A = sv
w:
	if A != 0 {
		goto ef
	}
	jr = 129
eg:
	goto ec
eh:
	i4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if i2 != 0 {
		goto ei
	}
	i5 = i4
ej:
	sE = m.Env.PyLong_FromLong(m, i5+-1)
	a = m.M
	A = sE
	goto w
ed:
	sB = m.G27
	if i0 != sB {
		goto ek
	}
	Aw = *(*float64)(unsafe.Add(a, uint32(i)+8))
	sC = m.Env.PyFloat_FromDouble(m, base.F64_add(Aw, float64(-1)))
	a = m.M
	A = sC
	goto w
ee:
	i2 = eI & 2
	i3 = int32(uint32(eI) >> 3)
	if i3 == 1 {
		goto eh
	}
	if i3 != 2 {
		goto el
	}
	zS = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	zT = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	ql = zS<<30 | zT
	if i2 != 0 {
		goto em
	}
	qm = ql
en:
	sw = m.Env.PyLong_FromLongLong(m, qm+-1)
	a = m.M
	A = sw
	goto w
el:
	sx = m.G26
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+48))
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+4))
	sA = m.T0[sz].(func(*base.Module, int32, int32) int32)(m, i, i1)
	a = m.M
	A = sA
	goto w
em:
	qm = 0 - ql
	goto en
ek:
	sD = m.Env.PyNumber_Subtract(m, i, i1)
	a = m.M
	A = sD
	goto w
ei:
	i5 = 0 - i4
	goto ej
ef:
	i6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(i6)+56))
	if eJ == 0 {
		goto bp
	}
	sF = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if sF == 0 {
		goto bp
	}
	sG = m.G5
	bT = m.Env.PySlice_New(m, A, i, sG)
	a = m.M
	if bT == 0 {
		goto bq
	}
	sH = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	aS = m.T0[sH].(func(*base.Module, int32, int32) int32)(m, g, bT)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < i7 {
		goto br
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = i8
	if i8 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aS
	if aS != 0 {
		goto eo
	}
	ja = 0
ep:
	cM = A
	cN = u
	cO = 129
	cP = ja
	cQ = 0
	cR = r
	cS = o
	cT = i
	goto an
eo:
	jb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jb {
		goto bs
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jc
	if jc != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bs:
	jd = 0
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[12])))
	je = m.Env.PySequence_Contains(m, sO, aS)
	a = m.M
	if je < jd {
		js = jd
		goto bo
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jf {
		goto bt
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jg
	if jg != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bt:
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = jh
	ji = 1
	if je != ji {
		f = i
		aT = ji
		U = jh
		goto n
	}
	jj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sP = m.G26
	sQ = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[8])))
	if jj != sP {
		goto eq
	}
	eK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eK&1 == 0 {
		goto er
	}
	sR = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	aq = sR
x:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aq
	if aq != 0 {
		goto es
	}
	jr = 130
	goto eg
bq:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = i9
	ja = i9
	goto ep
bp:
	sI = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = sI
	sJ = m.G1
	sK = m.G13
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	sM = m.Env.PyErr_Format(m, sL, sJ+52105, c+96)
	a = m.M
	goto bq
et:
	jn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if jl != 0 {
		goto eu
	}
	jo = jn
ev:
	s0 = m.Env.PyLong_FromLong(m, jo+-1)
	a = m.M
	aq = s0
	goto x
eq:
	sX = m.G27
	if jj != sX {
		goto ew
	}
	Ax = *(*float64)(unsafe.Add(a, uint32(i)+8))
	sY = m.Env.PyFloat_FromDouble(m, base.F64_add(Ax, float64(-1)))
	a = m.M
	aq = sY
	goto x
er:
	jl = eK & 2
	jm = int32(uint32(eK) >> 3)
	if jm == 1 {
		goto et
	}
	if jm != 2 {
		goto ex
	}
	zU = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	zV = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	qn = zU<<30 | zV
	if jl != 0 {
		goto ey
	}
	qo = qn
ez:
	sS = m.Env.PyLong_FromLongLong(m, qo+-1)
	a = m.M
	aq = sS
	goto x
ex:
	sT = m.G26
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+48))
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+4))
	sW = m.T0[sV].(func(*base.Module, int32, int32) int32)(m, i, jk)
	a = m.M
	aq = sW
	goto x
ey:
	qo = 0 - qn
	goto ez
ew:
	sZ = m.Env.PyNumber_Subtract(m, i, jk)
	a = m.M
	aq = sZ
	goto x
eu:
	jo = 0 - jn
	goto ev
es:
	jp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jp {
		goto bu
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jq
	if jq != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	i = aq
	goto d3
T:
	if aT == 0 {
		o = e
		D = g
		r = p
		s = b
		t = f
		goto u
	}
	ps = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ps {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ps + 1
eA:
	pt = 148
	zH = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[9])))
	cL = m.Env.PyNumber_Add(m, e, zI)
	a = m.M
	if cL != 0 {
		goto eB
	}
	gE = 0
	I = c
	J = gE
	K = b
	L = pt
	N = f
	O = gE
	P = gE
	Q = l1
	R = g
	S = p
	T = e
	goto g
bv:
	I = c
	J = pn
	K = b
	L = po
	N = f
	O = pp
	P = pq
	Q = pr
	R = g
	S = d
	T = e
	goto g
y:
	pn = cH
	po = cI
	pp = cJ
	pq = cK
	pr = 0
	goto bv
f:
	pm = 0
	cH = pm
	cI = C
	cJ = pm
	cK = V
	goto y
eC:
	pl = 0
	cH = pl
	cI = bw
	cJ = bx
	cK = pl
	goto y
dx:
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bW = s6 - s7
	goto ba
a9:
	eR = 0
	s5 = m.Env.PyObject_RichCompare(m, b, f, eR)
	a = m.M
	jA = Fn2693(m, s5)
	a = m.M
	if eR <= jA {
		jC = jA
		goto dB
	}
	at = 133
	au = eR
	av = p
	aw = e
	ax = b
	ay = f
	goto i
dv:
	jt = 3
	eM = bU & jt
	ju = eL & jt
	if !(uint32(eM) <= uint32(ju)) {
		dn = -1
		goto au
	}
	if !(uint32(ju) <= uint32(eM)) {
		dn = 1
		goto au
	}
	jv = 3
	jw = int32(uint32(bU) >> (uint(jv) % 32))
	jx = (jw - int32(uint32(eL)>>(uint(jv)%32))) * (1 - eM)
	if jx != 0 {
		dn = jx
		goto au
	}
	bV = jw
	goto dw
dz:
	jB = 0 - bW
	goto dA
z:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aC
	if aC != 0 {
		jJ = aC
		goto dF
	}
	at = 134
	au = 0
	av = p
	aw = e
	ax = b
	ay = f
	goto i
eD:
	jH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if jF != 0 {
		goto eE
	}
	jI = jH
eF:
	ti = m.Env.PyLong_FromLong(m, jI+1)
	a = m.M
	aC = ti
	goto z
dC:
	tf = m.G27
	if jD != tf {
		goto eG
	}
	Ay = *(*float64)(unsafe.Add(a, uint32(b)+8))
	tg = m.Env.PyFloat_FromDouble(m, base.F64_add(Ay, float64(1)))
	a = m.M
	aC = tg
	goto z
dD:
	jF = eS & 2
	jG = int32(uint32(eS) >> 3)
	if jG == 1 {
		goto eD
	}
	if jG != 2 {
		goto eH
	}
	zW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	zX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qp = zW<<30 | zX
	if jF != 0 {
		goto eI
	}
	qq = qp
eJ:
	ta = m.Env.PyLong_FromLongLong(m, qq+1)
	a = m.M
	aC = ta
	goto z
eH:
	tb = m.G26
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+48))
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	te = m.T0[td].(func(*base.Module, int32, int32) int32)(m, b, aU)
	a = m.M
	aC = te
	goto z
eI:
	qq = 0 - qp
	goto eJ
eG:
	th = m.Env.PyNumber_Add(m, b, aU)
	a = m.M
	aC = th
	goto z
eE:
	jI = 0 - jH
	goto eF
o:
	goto eC
A:
	if bv != 0 {
		cE = bv
		goto bg
	}
	gD = 0
	I = c
	J = gD
	K = b
	L = jY
	N = f
	O = gD
	P = V
	Q = gD
	R = g
	S = d
	T = bY
	goto g
bw:
	C = 137
	goto f
j:
	dI = aJ
	dJ = aK
	dK = aL
	dL = 0
	dM = d
	dN = e
	dO = b
	dP = f
	goto R
ax:
	aJ = h
	aK = 137
	aL = 0
	goto j
a:
	kF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kF {
		goto bx
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = kG
	if kG != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bx:
	if k == 0 {
		goto eK
	}
	kH = 138
	b2 = Fn2711(m, e, d)
	a = m.M
	if b2 == 0 {
		C = kH
		goto f
	}
	kI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kI {
		goto by
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kJ
	if kJ != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
by:
	kK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uC = m.G26
	uD = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[8])))
	if kK != uC {
		goto eL
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fg&1 == 0 {
		goto eM
	}
	kL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kL {
		cD = aW
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = kL + 1
	cD = aW
bz:
	ph = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ph {
		b = cD
		p = d
		e = b2
		goto e
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = pi
	if pi != 0 {
		b = cD
		p = d
		e = b2
		goto e
	}
	cF = cD
	cG = b2
	goto U
eN:
	uA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	uB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = base.B2i32(uA-uB != 0)
	goto a
eO:
	kD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j3 != 0 {
		goto eP
	}
	kE = kD
eQ:
	uz = m.Env.PyLong_FromLong(m, kE+1)
	a = m.M
	bv = uz
	goto A
bb:
	uu = *(*int32)(unsafe.Add(a, uint32(jK)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = uu
	uv = m.G1
	uw = m.G13
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	uy = m.Env.PyErr_Format(m, ux, uv+52105, c)
	a = m.M
	at = 134
	au = 0
	av = p
	aw = e
	ax = b
	ay = f
	goto i
be:
	j5 = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[0])))
	eX = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[13])))
	tB = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, tA, eX, tB)
	a = m.M
	if bZ == 0 {
		goto eR
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < j6 {
		h = bZ
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = j6 + 1
	h = bZ
bA:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tF = m.G27
	if b0 != tF {
		goto eS
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	tG = m.G27
	if j9 != tG {
		goto eT
	}
	AA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	AB = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if base.F64_eq(AA, AB) != 0 {
		goto d
	}
	k = 1
	goto a
dH:
	tx = m.G27
	if j1 != tx {
		goto eU
	}
	Az = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ty = m.Env.PyFloat_FromDouble(m, base.F64_add(Az, float64(1)))
	a = m.M
	bv = ty
	goto A
dI:
	j3 = eW & 2
	j4 = int32(uint32(eW) >> 3)
	if j4 == 1 {
		goto eO
	}
	if j4 != 2 {
		goto eV
	}
	zY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	zZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qr = zY<<30 | zZ
	if j3 != 0 {
		goto eW
	}
	qs = qr
eX:
	ts = m.Env.PyLong_FromLongLong(m, qs+1)
	a = m.M
	bv = ts
	goto A
eV:
	tt = m.G26
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+48))
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	tw = m.T0[tv].(func(*base.Module, int32, int32) int32)(m, b, aV)
	a = m.M
	bv = tw
	goto A
eW:
	qs = 0 - qr
	goto eX
eU:
	tz = m.Env.PyNumber_Add(m, b, aV)
	a = m.M
	bv = tz
	goto A
eR:
	j7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j7 == 0 {
		goto eY
	}
	tC = m.G15
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	tE = m.Env.PyErr_GivenExceptionMatches(m, j7, tD)
	a = m.M
	if tE == 0 {
		goto bw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eY:
	j8 = Fn2643(m, eX)
	a = m.M
	if j8 == 0 {
		goto bw
	}
	h = j8
	goto bA
k:
	kC = 0
	if kC <= ar {
		k = ar
		goto a
	}
	aJ = h
	aK = 137
	aL = kC
	goto j
ay:
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
	ar = ff
	goto k
q:
	Y = m.Env.PyObject_RichCompare(m, d, h, int32(3))
	a = m.M
	if Y == 0 {
		goto ax
	}
	up = m.G11
	if Y == up {
		goto bB
	}
	uq = m.G12
	if Y == uq {
		goto bB
	}
	ur = m.G5
	if Y != ur {
		goto eZ
	}
bB:
	us = m.G11
	dt = base.B2i32(Y == us)
e0:
	kA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kA {
		ar = dt
		goto k
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kB
	if kB != 0 {
		ar = dt
		goto k
	}
	fe = Y
	ff = dt
	goto ay
d:
	k = 0
	goto a
eS:
	tO = m.G26
	if b0 != tO {
		goto e1
	}
	if d == h {
		goto d
	}
	ke = *(*int32)(unsafe.Add(a, uint32(h)+4))
	tP = m.G26
	if ke != tP {
		goto e2
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dp != e1 {
		goto e3
	}
	b1 = int32(uint32(dp) >> 3)
e4:
	if b1 != 0 {
		goto e5
	}
	k = 0
	goto a
eT:
	tH = m.G26
	if j9 != tH {
		goto q
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(eY) {
		goto e6
	}
	ka = 1
	tI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.F64_ne(c5, base.F64_convert_i32_s(tI*(ka-eY&3))) != 0 {
		k = ka
		goto a
	}
	goto d
e6:
	eZ = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c5)<<1) {
		k = eZ
		goto a
	}
	kb = eY & 3
	if base.F64_ge(c5, float64(0)) == 0 {
		goto e7
	}
	e0 = 1
	if uint32(e0) < uint32(kb) {
		k = e0
		goto a
	}
	if base.F64_lt(c5, float64(1.073741824e+09)) != 0 {
		k = e0
		goto a
	}
e8:
	W = m.Env.PyObject_RichCompare(m, d, h, int32(3))
	a = m.M
	if W == 0 {
		goto ax
	}
	tJ = m.G11
	if W == tJ {
		goto bC
	}
	tK = m.G12
	if W == tK {
		goto bC
	}
	tL = m.G5
	if W != tL {
		goto e9
	}
bC:
	tM = m.G11
	do = base.B2i32(W == tM)
fa:
	kc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kc {
		ar = do
		goto k
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kd
	if kd == 0 {
		fe = W
		ff = do
		goto ay
	}
	ar = do
	goto k
e7:
	if kb == 0 {
		k = eZ
		goto a
	}
	if base.F64_gt(c5, float64(-1.073741824e+09)) != 0 {
		k = eZ
		goto a
	}
	goto e8
e9:
	tN = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	do = tN
	goto fa
e1:
	tZ = m.G10
	if b0 != tZ {
		goto fb
	}
	if d == h {
		goto d
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t1 = m.G10
	if t0 != t1 {
		goto q
	}
	t2 = m.Env.PyUnicode_Equal(m, d, h)
	a = m.M
	k = base.B2i32(t2 == 0)
	goto a
e2:
	tS = m.G27
	if ke != tS {
		goto q
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(e5) {
		goto fc
	}
	ko = 1
	tT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(c6, base.F64_convert_i32_s(tT*(ko-e5&3))) != 0 {
		k = ko
		goto a
	}
	goto d
e3:
	kf = 3
	kg = dp & kf
	if kg != e1&kf {
		k = 1
		goto a
	}
	kh = 1
	ki = 3
	kj = int32(uint32(dp) >> (uint(ki) % 32))
	if base.B2i32(kj-int32(uint32(e1)>>(uint(ki)%32)) != 0)&base.B2i32(kg != kh) != 0 {
		k = kh
		goto a
	}
	b1 = kj
	goto e4
e5:
	if b1 == 1 {
		goto eN
	}
	kk = b1 << 2
	kl = 8
	e2 = b1
	e3 = d + kk + kl
	e4 = h + kk + kl
fd:
	tQ = *(*int32)(unsafe.Add(a, uint32(e3)))
	tR = *(*int32)(unsafe.Add(a, uint32(e4)))
	km = tQ - tR
	if uint32(e2) < 2 {
		goto fe
	}
	kn = -4
	if km == 0 {
		e2 = e2 + -1
		e3 = e3 + kn
		e4 = e4 + kn
		goto fd
	}
fe:
	k = base.B2i32(km != 0)
	goto a
fc:
	e6 = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c6)<<1) {
		k = e6
		goto a
	}
	kp = e5 & 3
	if base.F64_ge(c6, float64(0)) == 0 {
		goto ff
	}
	e7 = 1
	if uint32(e7) < uint32(kp) {
		k = e7
		goto a
	}
	if base.F64_lt(c6, float64(1.073741824e+09)) != 0 {
		k = e7
		goto a
	}
fg:
	X = m.Env.PyObject_RichCompare(m, d, h, int32(3))
	a = m.M
	if X == 0 {
		goto ax
	}
	tU = m.G11
	if X == tU {
		goto bD
	}
	tV = m.G12
	if X == tV {
		goto bD
	}
	tW = m.G5
	if X != tW {
		goto fh
	}
bD:
	tX = m.G11
	dq = base.B2i32(X == tX)
fi:
	kq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kq {
		ar = dq
		goto k
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kr
	if kr == 0 {
		fe = X
		ff = dq
		goto ay
	}
	ar = dq
	goto k
ff:
	if kp == 0 {
		k = e6
		goto a
	}
	if base.F64_gt(c6, float64(-1.073741824e+09)) != 0 {
		k = e6
		goto a
	}
	goto fg
fh:
	tY = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	dq = tY
	goto fi
fb:
	t3 = m.G32
	if b0 != t3 {
		goto fj
	}
	if d == h {
		goto d
	}
	ks = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t4 = m.G32
	if ks != t4 {
		goto fk
	}
	e8 = 1
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e9 != t5 {
		k = e8
		goto a
	}
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if t6 != t7 {
		k = e8
		goto a
	}
	if e9 == 1 {
		goto d
	}
	kt = 16
	t8 = m.Env.Memcmp(m, d+kt, h+kt, e9)
	a = m.M
	if t8 != 0 {
		k = e8
		goto a
	}
	goto d
fj:
	ue = m.G41
	if b0 != ue {
		goto q
	}
	if d == h {
		goto d
	}
	kv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uf = m.G41
	if kv != uf {
		goto fl
	}
	fc = 1
	dr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ug = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dr != ug {
		k = fc
		goto a
	}
	if dr == 0 {
		goto d
	}
	kw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(kw))))
	kx = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(kx))))
	if uh != ui {
		k = fc
		goto a
	}
	if dr == 1 {
		goto d
	}
	uj = m.Env.Memcmp(m, kw, kx, dr)
	a = m.M
	if uj == 0 {
		goto d
	}
	k = fc
	goto a
fk:
	t9 = m.G41
	if ks != t9 {
		goto q
	}
	fa = 1
	fb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ua = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fb != ua {
		k = fa
		goto a
	}
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ku = *(*int32)(unsafe.Add(a, uint32(h)+20))
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(ku))))
	if ub != uc {
		k = fa
		goto a
	}
	if fb == 1 {
		goto d
	}
	ud = m.Env.Memcmp(m, d+16, ku, fb)
	a = m.M
	if ud != 0 {
		k = fa
		goto a
	}
	goto d
fl:
	uk = m.G32
	if kv != uk {
		goto q
	}
	fd = 1
	ds = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ul = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ds != ul {
		k = fd
		goto a
	}
	if ds == 0 {
		goto d
	}
	ky = *(*int32)(unsafe.Add(a, uint32(d)+20))
	um = int32(*(*uint8)(unsafe.Add(a, uint32(ky))))
	kz = h + 16
	un = int32(*(*uint8)(unsafe.Add(a, uint32(kz))))
	if um != un {
		k = fd
		goto a
	}
	if ds == 1 {
		goto d
	}
	uo = m.Env.Memcmp(m, ky, kz, ds)
	a = m.M
	if uo != 0 {
		k = fd
		goto a
	}
	goto d
eZ:
	ut = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	dt = ut
	goto e0
eP:
	kE = 0 - kD
	goto eQ
B:
	if bu != 0 {
		cD = bu
		goto bz
	}
	gC = 0
	I = c
	J = gC
	K = b
	L = kH
	N = f
	O = gC
	P = V
	Q = gC
	R = g
	S = d
	T = b2
	goto g
az:
	uY = m.G5
	if E != uY {
		goto fm
	}
	uZ = m.G5
	if f == uZ {
		aD = U
		goto r
	}
fn:
	aD = 1
r:
	k3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < k3 {
		goto bE
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = k4
	if k4 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bE:
	if aD != 0 {
		goto fo
	}
	o = e
	D = g
	r = d
	s = b
	t = f
	goto u
C:
	if aY != 0 {
		E = aY
		goto az
	}
	C = 139
	goto f
fp:
	kU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if kQ != 0 {
		goto fq
	}
	kV = kU
fr:
	uX = m.Env.PyLong_FromLong(m, kV+1)
	a = m.M
	aY = uX
	goto C
fs:
	kS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if kM != 0 {
		goto ft
	}
	kT = kS
fu:
	uW = m.Env.PyLong_FromLong(m, kT+1)
	a = m.M
	bu = uW
	goto B
eK:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uM = m.G26
	uN = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[8])))
	if kO != uM {
		goto fv
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fh&1 == 0 {
		goto fw
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kP {
		E = aX
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = kP + 1
	E = aX
	goto az
eL:
	uJ = m.G27
	if kK != uJ {
		goto fx
	}
	AC = *(*float64)(unsafe.Add(a, uint32(b)+8))
	uK = m.Env.PyFloat_FromDouble(m, base.F64_add(AC, float64(1)))
	a = m.M
	bu = uK
	goto B
eM:
	kM = fg & 2
	kN = int32(uint32(fg) >> 3)
	if kN == 1 {
		goto fs
	}
	if kN != 2 {
		goto fy
	}
	z0 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	z1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qt = z0<<30 | z1
	if kM != 0 {
		goto fz
	}
	qu = qt
fA:
	uE = m.Env.PyLong_FromLongLong(m, qu+1)
	a = m.M
	bu = uE
	goto B
fy:
	uF = m.G26
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+48))
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = m.T0[uH].(func(*base.Module, int32, int32) int32)(m, b, aW)
	a = m.M
	bu = uI
	goto B
fz:
	qu = 0 - qt
	goto fA
fx:
	uL = m.Env.PyNumber_Add(m, b, aW)
	a = m.M
	bu = uL
	goto B
fv:
	uT = m.G27
	if kO != uT {
		goto fB
	}
	AD = *(*float64)(unsafe.Add(a, uint32(b)+8))
	uU = m.Env.PyFloat_FromDouble(m, base.F64_add(AD, float64(1)))
	a = m.M
	aY = uU
	goto C
fw:
	kQ = fh & 2
	kR = int32(uint32(fh) >> 3)
	if kR == 1 {
		goto fp
	}
	if kR != 2 {
		goto fC
	}
	z2 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	z3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qv = z2<<30 | z3
	if kQ != 0 {
		goto fD
	}
	qw = qv
fE:
	uO = m.Env.PyLong_FromLongLong(m, qw+1)
	a = m.M
	aY = uO
	goto C
fC:
	uP = m.G26
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)+48))
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	uS = m.T0[uR].(func(*base.Module, int32, int32) int32)(m, b, aX)
	a = m.M
	aY = uS
	goto C
fD:
	qw = 0 - qv
	goto fE
fB:
	uV = m.Env.PyNumber_Add(m, b, aX)
	a = m.M
	aY = uV
	goto C
ft:
	kT = 0 - kS
	goto fu
fq:
	kV = 0 - kU
	goto fr
fm:
	u0 = m.G5
	if f == u0 {
		goto fn
	}
	if E == f {
		aD = U
		goto r
	}
	du = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if du != fi {
		goto fF
	}
	b3 = int32(uint32(du) >> 3)
fG:
	if b3 == 0 {
		aD = U
		goto r
	}
	if b3 == 1 {
		goto fH
	}
	k1 = b3 << 2
	fj = b3
	fk = dm + k1
	fl = E + k1 + 8
fI:
	u1 = *(*int32)(unsafe.Add(a, uint32(fl)))
	u2 = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = u1 - u2
	if uint32(fj) < 2 {
		fn = fm
		goto bF
	}
	k2 = -4
	if fm == 0 {
		fj = fj + -1
		fk = fk + k2
		fl = fl + k2
		goto fI
	}
	fn = fm
bF:
	aD = U | base.B2i32(fn != 0)
	goto r
fF:
	kW = 3
	kX = du & kW
	if kX != fi&kW {
		aD = 1
		goto r
	}
	kY = 1
	kZ = 3
	k0 = int32(uint32(du) >> (uint(kZ) % 32))
	if base.B2i32(k0-int32(uint32(fi)>>(uint(kZ)%32)) != 0)&base.B2i32(kX != kY) != 0 {
		aD = kY
		goto r
	}
	b3 = k0
	goto fG
fH:
	u3 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	u4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fn = u3 - u4
	goto bF
fo:
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u5 = m.G26
	u6 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[8])))
	if k5 != u5 {
		goto fJ
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fo&1 == 0 {
		goto fK
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < k6 {
		x = aZ
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = k6 + 1
	x = aZ
bG:
	vg = m.G5
	if f == vg {
		goto bH
	}
	vh = m.G5
	if x == vh {
		goto bH
	}
	fp = 0
	if x == f {
		b7 = fp
		goto W
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b4 != fq {
		goto fL
	}
	b5 = int32(uint32(b4) >> 3)
fM:
	if b5 == 0 {
		b7 = fp
		goto W
	}
	if b5 == 1 {
		goto fN
	}
	lg = b5 << 2
	fs = b5
	ft = dm + lg
	fu = x + lg + 8
fO:
	vi = *(*int32)(unsafe.Add(a, uint32(fu)))
	vj = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = vi - vj
	if uint32(fs) < 2 {
		b6 = fv
		goto bI
	}
	lh = -4
	if fv == 0 {
		fs = fs + -1
		ft = ft + lh
		fu = fu + lh
		goto fO
	}
	b6 = fv
bI:
	if b6 == 0 {
		b7 = fp
		goto W
	}
	if b4&2 != 0 {
		goto fP
	}
	lj = b6
fQ:
	dv = lj
aA:
	b7 = int32(uint32(dv) >> 31)
W:
	lk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lk {
		goto bJ
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ll
	if ll != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bJ:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b7 == 0 {
		fT = fx
		goto fR
	}
	vn = m.G26
	vo = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[8])))
	if fx != vn {
		goto fS
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fy&1 == 0 {
		goto fT
	}
	lm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < lm {
		Z = a1
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = lm + 1
	Z = a1
bK:
	lr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vy = m.G26
	vz = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[14])))
	if lr != vy {
		goto fU
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fz&1 == 0 {
		goto fV
	}
	ls = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ls {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ls + 1
fW:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = a3
	b8 = a3
fX:
	lx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(lx)+56))
	if fA == 0 {
		goto bL
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	if vJ == 0 {
		goto bL
	}
	fB = 0
	ly = 141
	vK = m.G5
	b9 = m.Env.PySlice_New(m, Z, b8, vK)
	a = m.M
	if b9 == fB {
		aJ = Z
		aK = ly
		aL = fB
		goto j
	}
	vL = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	l = m.T0[vL].(func(*base.Module, int32, int32) int32)(m, g, b9)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < lz {
		goto bM
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = lA
	if lA != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bM:
	if l == 0 {
		aJ = Z
		aK = ly
		aL = fB
		goto j
	}
	lB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lB {
		goto bN
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = lC
	if lC != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bN:
	lD = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < lD {
		goto bO
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = lE
	if lE != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bO:
	lF = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[0])))
	fC = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[13])))
	vN = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, vM, fC, vN)
	a = m.M
	if ca == 0 {
		goto fY
	}
	lG = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < lG {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = lG + 1
fZ:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ca
	n = ca
f0:
	cb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vW = m.G27
	if cb != vW {
		goto f1
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vX = m.G27
	if lJ != vX {
		goto f2
	}
	AH = *(*float64)(unsafe.Add(a, uint32(l)+8))
	AI = *(*float64)(unsafe.Add(a, uint32(n)+8))
	if base.F64_ne(AH, AI) != 0 {
		goto b
	}
	q = 1
c:
	mg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mg {
		goto bP
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mh
	if mh != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bP:
	mi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mi {
		goto bQ
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mj
	if mj != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	if q != 0 {
		goto f3
	}
	wN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fT = wN
fR:
	wO = m.G26
	wP = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[14])))
	if fT != wO {
		goto f4
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fU&1 == 0 {
		goto f5
	}
	mk = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < mk {
		y = a4
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = mk + 1
	y = a4
bR:
	xf = m.G5
	if f == xf {
		goto bS
	}
	xg = m.G5
	if y == xg {
		goto bS
	}
	f1 = 0
	if y == f {
		cj = f1
		goto X
	}
	cg = *(*int32)(unsafe.Add(a, uint32(y)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cg != f2 {
		goto f6
	}
	ch = int32(uint32(cg) >> 3)
f7:
	if ch == 0 {
		cj = f1
		goto X
	}
	if ch == 1 {
		goto f8
	}
	mM = ch << 2
	f4 = ch
	f5 = dm + mM
	f6 = y + mM + 8
f9:
	xh = *(*int32)(unsafe.Add(a, uint32(f6)))
	xi = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = xh - xi
	if uint32(f4) < 2 {
		ci = f7
		goto bT
	}
	mN = -4
	if f7 == 0 {
		f4 = f4 + -1
		f5 = f5 + mN
		f6 = f6 + mN
		goto f9
	}
	ci = f7
bT:
	if ci == 0 {
		cj = f1
		goto X
	}
	if cg&2 != 0 {
		goto ga
	}
	mP = ci
gb:
	dC = mP
aB:
	cj = int32(uint32(dC) >> 31)
X:
	mQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < mQ {
		goto bU
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = mR
	if mR != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bU:
	if cj == 0 {
		goto aC
	}
	mS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = mS
	mT = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[0])))
	f9 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[15])))
	xn = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, xm, f9, xn)
	a = m.M
	if ck == mS {
		goto gc
	}
	mU = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < mU {
		B = ck
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = mU + 1
	B = ck
bV:
	mX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xr = m.G26
	xs = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[8])))
	if mX != xr {
		goto gd
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ga&1 == 0 {
		goto ge
	}
	mY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < mY {
		aF = a8
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = mY + 1
	aF = a8
bW:
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xC = m.G26
	xD = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[14])))
	if m3 != xC {
		goto gf
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gb&1 == 0 {
		goto gg
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < m4 {
		ad = ba
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = m4 + 1
	ad = ba
bX:
	m9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(m9)+56))
	if gc == 0 {
		goto bY
	}
	xN = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	if xN == 0 {
		goto bY
	}
	na = 143
	xO = m.G5
	cl = m.Env.PySlice_New(m, aF, ad, xO)
	a = m.M
	if cl == 0 {
		gy = na
		gz = ad
		goto aD
	}
	xP = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	cm = m.T0[xP].(func(*base.Module, int32, int32) int32)(m, g, cl)
	a = m.M
	nb = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < nb {
		goto bZ
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = nc
	if nc != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bZ:
	if cm == 0 {
		gy = na
		gz = ad
		goto aD
	}
	nd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < nd {
		goto b0
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ne
	if ne != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
b0:
	nf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < nf {
		goto b1
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ng
	if ng != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
b1:
	xQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	xR = m.G28
	if xQ == xR {
		goto gh
	}
	xS = *(*int32)(unsafe.Add(a, uint32(c)+124))
	cn = B
	nl = de
	nm = xS
	nn = -2147483647
gi:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = nm
	F = Fn2635(m, cn, nl, nn)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if dE == 0 {
		goto aE
	}
	no = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < no {
		goto aE
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = np
	if np != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	nq = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < nq {
		goto b2
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = nr
	if nr != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
b2:
	ns = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ns {
		goto b3
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = nt
	if nt != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
b3:
	G = 143
	if F == 0 {
		C = G
		goto f
	}
	xY = m.G11
	if F == xY {
		goto b4
	}
	xZ = m.G12
	if F == xZ {
		goto b4
	}
	x0 = m.G5
	if F != x0 {
		goto gj
	}
b4:
	x1 = m.G11
	nw = base.B2i32(F == x1)
gk:
	nx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < nx {
		goto b5
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ny
	if ny != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
b5:
	if nw == 0 {
		goto aC
	}
	nz = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[0])))
	ge = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[15])))
	x3 = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, x2, ge, x3)
	a = m.M
	if co == 0 {
		goto gl
	}
	nA = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < nA {
		v = co
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = nA + 1
	v = co
b6:
	nD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x7 = m.G26
	x8 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[14])))
	if nD != x7 {
		goto gm
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gf&1 == 0 {
		goto gn
	}
	nE = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < nE {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = nE + 1
gp:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cp
gq:
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yi = m.G26
	yj = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[16])))
	if nJ != yi {
		goto gr
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gg&1 == 0 {
		goto gs
	}
	nK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < nK {
		ae = bd
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = nK + 1
	ae = bd
b7:
	nP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(nP)+56))
	if gh == 0 {
		goto b8
	}
	yt = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	if yt == 0 {
		goto b8
	}
	yu = *(*int32)(unsafe.Add(a, uint32(c)+124))
	yv = m.G5
	cq = m.Env.PySlice_New(m, yu, ae, yv)
	a = m.M
	if cq == 0 {
		bo = v
		bp = G
		bq = ae
		br = V
		goto s
	}
	yw = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	cr = m.T0[yw].(func(*base.Module, int32, int32) int32)(m, g, cq)
	a = m.M
	nQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < nQ {
		goto b9
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = nR
	if nR != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
b9:
	if cr == 0 {
		bo = v
		bp = G
		bq = ae
		br = V
		goto s
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)+124))
	nS = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < nS {
		goto ca
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = nT
	if nT != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
ca:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	nU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < nU {
		goto cb
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = nV
	if nV != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cb:
	yx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	yy = m.G28
	if yx == yy {
		goto gt
	}
	cs = v
	bf = 0
	n0 = de
	n1 = -2147483647
gu:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cr
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bf
	H = Fn2635(m, cs, n0, n1)
	a = m.M
	if bf == 0 {
		goto aF
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < n2 {
		goto aF
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = n3
	if n3 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aF:
	n4 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < n4 {
		goto cc
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = n5
	if n5 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
cc:
	n6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < n6 {
		goto cd
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = n7
	if n7 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cd:
	ct = 0
	if H == ct {
		o1 = G
		goto ce
	}
	yz = m.G11
	if H == yz {
		goto cf
	}
	yA = m.G12
	if H == yA {
		goto cf
	}
	yB = m.G5
	if H != yB {
		goto gv
	}
cf:
	yC = m.G11
	oa = base.B2i32(H == yC)
gw:
	ob = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ob {
		goto cg
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = oc
	if oc != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cg:
	if oa == 0 {
		goto aC
	}
	od = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[0])))
	gl = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[17])))
	yE = *(*int32)(unsafe.Add(a, uint32(gl)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, yD, gl, yE)
	a = m.M
	if cu == 0 {
		goto gx
	}
	oe = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < oe {
		w = cu
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = oe + 1
	w = cu
ch:
	oh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yI = m.G26
	yJ = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[8])))
	if oh != yI {
		goto gy
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gm&1 == 0 {
		goto gz
	}
	oi = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < oi {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = oi + 1
gA:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cv
gB:
	on = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yY = m.G26
	yZ = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[16])))
	if on != yY {
		goto gC
	}
	gn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gn&1 == 0 {
		goto gD
	}
	oo = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < oo {
		af = bh
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = oo + 1
	af = bh
ci:
	ot = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(ot)+56))
	if gp == 0 {
		goto cj
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	if y9 == 0 {
		goto cj
	}
	gq = 144
	za = *(*int32)(unsafe.Add(a, uint32(c)+124))
	zb = m.G5
	cw = m.Env.PySlice_New(m, za, af, zb)
	a = m.M
	if cw == 0 {
		bo = ct
		bp = gq
		bq = w
		br = af
		goto s
	}
	zc = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	cx = m.T0[zc].(func(*base.Module, int32, int32) int32)(m, g, cw)
	a = m.M
	ou = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ou {
		goto ck
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = ov
	if ov != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ck:
	if cx == 0 {
		bo = ct
		bp = gq
		bq = w
		br = af
		goto s
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ow = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < ow {
		goto cl
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = ox
	if ox != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	oy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < oy {
		goto cm
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = oz
	if oz != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cm:
	zd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ze = m.G28
	if zd == ze {
		goto gE
	}
	bj = 0
	cy = w
	oE = de
	oF = -2147483647
gF:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bj
	gu = Fn2635(m, cy, oE, oF)
	a = m.M
	if bj == 0 {
		goto aG
	}
	oG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < oG {
		goto aG
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = oH
	if oH != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aG:
	oI = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < oI {
		goto cn
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = oJ
	if oJ != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cn:
	oK = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < oK {
		goto co
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = oL
	if oL != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
co:
	if gu != 0 {
		goto gG
	}
	bw = gq
	bx = 0
	goto o
cp:
	C = 141
	goto f
D:
	if a0 == 0 {
		goto cp
	}
	x = a0
	goto bG
gH:
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k7 != 0 {
		goto gI
	}
	la = k9
gJ:
	vf = m.Env.PyLong_FromLong(m, la+1)
	a = m.M
	a0 = vf
	goto D
fJ:
	vc = m.G27
	if k5 != vc {
		goto gK
	}
	AE = *(*float64)(unsafe.Add(a, uint32(b)+8))
	vd = m.Env.PyFloat_FromDouble(m, base.F64_add(AE, float64(1)))
	a = m.M
	a0 = vd
	goto D
fK:
	k7 = fo & 2
	k8 = int32(uint32(fo) >> 3)
	if k8 == 1 {
		goto gH
	}
	if k8 != 2 {
		goto gL
	}
	z4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	z5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qx = z4<<30 | z5
	if k7 != 0 {
		goto gM
	}
	qy = qx
gN:
	u7 = m.Env.PyLong_FromLongLong(m, qy+1)
	a = m.M
	a0 = u7
	goto D
gL:
	u8 = m.G26
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+48))
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	vb = m.T0[va].(func(*base.Module, int32, int32) int32)(m, b, aZ)
	a = m.M
	a0 = vb
	goto D
gM:
	qy = 0 - qx
	goto gN
gK:
	ve = m.Env.PyNumber_Add(m, b, aZ)
	a = m.M
	a0 = ve
	goto D
gI:
	la = 0 - k9
	goto gJ
fN:
	vl = *(*int32)(unsafe.Add(a, uint32(x)+12))
	vm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b6 = vl - vm
	goto bI
bH:
	fw = 0
	vk = m.Env.PyObject_RichCompare(m, x, f, fw)
	a = m.M
	li = Fn2693(m, vk)
	a = m.M
	if fw <= li {
		b7 = li
		goto W
	}
	aJ = x
	aK = 141
	aL = fw
	goto j
fL:
	lb = 3
	fr = b4 & lb
	lc = fq & lb
	if !(uint32(fr) <= uint32(lc)) {
		dv = -1
		goto aA
	}
	if !(uint32(lc) <= uint32(fr)) {
		dv = 1
		goto aA
	}
	ld = 3
	le = int32(uint32(b4) >> (uint(ld) % 32))
	lf = (le - int32(uint32(fq)>>(uint(ld)%32))) * (1 - fr)
	if lf != 0 {
		dv = lf
		goto aA
	}
	b5 = le
	goto fM
fP:
	lj = 0 - b6
	goto fQ
cq:
	aJ = Z
	aK = 141
	aL = 0
	goto j
l:
	pg = 0
	pn = pg
	po = aG
	pp = aH
	pq = pg
	pr = aI
	goto bv
Y:
	aG = 141
	aH = 0
	aI = l
	goto l
aH:
	C = 143
	goto f
cr:
	mu = 142
	fX = 0
	ce = Fn2711(m, e, mt)
	a = m.M
	if ce == fX {
		bw = mu
		bx = fX
		goto o
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+124))
	mv = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < mv {
		goto cs
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = mw
	if mw != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	mx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mx {
		goto ct
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = my
	if my != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ct:
	mz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w4 = m.G26
	w5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[14])))
	if mz != w4 {
		goto gO
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fZ&1 == 0 {
		goto gP
	}
	mA = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < mA {
		cf = a6
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = mA + 1
	cf = a6
cu:
	mF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mF {
		b = cf
		p = d
		e = ce
		goto e
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = mG
	if mG != 0 {
		b = cf
		p = d
		e = ce
		goto e
	}
	cF = cf
	cG = ce
	goto U
E:
	if a5 != 0 {
		y = a5
		goto bR
	}
	goto aH
gQ:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if mp != 0 {
		goto gR
	}
	ms = mr
gS:
	w3 = m.Env.PyLong_FromLong(m, ms+2)
	a = m.M
	a5 = w3
	goto E
f4:
	w0 = m.G27
	if fT != w0 {
		goto gT
	}
	AJ = *(*float64)(unsafe.Add(a, uint32(b)+8))
	w1 = m.Env.PyFloat_FromDouble(m, base.F64_add(AJ, float64(2)))
	a = m.M
	a5 = w1
	goto E
f5:
	mp = fU & 2
	mq = int32(uint32(fU) >> 3)
	if mq == 1 {
		goto gQ
	}
	if mq != 2 {
		goto gU
	}
	Aa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	Ab = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qD = Aa<<30 | Ab
	if mp != 0 {
		goto gV
	}
	qE = qD
gW:
	wV = m.Env.PyLong_FromLongLong(m, qE+2)
	a = m.M
	a5 = wV
	goto E
f3:
	ml = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[0])))
	fV = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[13])))
	wR = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, wQ, fV, wR)
	a = m.M
	if cd == 0 {
		goto gX
	}
	mm = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < mm {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = mm + 1
gY:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cd
	mt = cd
	goto cr
F:
	if a2 == 0 {
		goto cp
	}
	Z = a2
	goto bK
gZ:
	lp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ln != 0 {
		goto g0
	}
	lq = lp
g1:
	vx = m.Env.PyLong_FromLong(m, lq+1)
	a = m.M
	a2 = vx
	goto F
fS:
	vu = m.G27
	if fx != vu {
		goto g2
	}
	AF = *(*float64)(unsafe.Add(a, uint32(b)+8))
	vv = m.Env.PyFloat_FromDouble(m, base.F64_add(AF, float64(1)))
	a = m.M
	a2 = vv
	goto F
fT:
	ln = fy & 2
	lo = int32(uint32(fy) >> 3)
	if lo == 1 {
		goto gZ
	}
	if lo != 2 {
		goto g3
	}
	z6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	z7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qz = z6<<30 | z7
	if ln != 0 {
		goto g4
	}
	qA = qz
g5:
	vp = m.Env.PyLong_FromLongLong(m, qA+1)
	a = m.M
	a2 = vp
	goto F
g3:
	vq = m.G26
	vr = *(*int32)(unsafe.Add(a, uint32(vq)+48))
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	vt = m.T0[vs].(func(*base.Module, int32, int32) int32)(m, b, a1)
	a = m.M
	a2 = vt
	goto F
g4:
	qA = 0 - qz
	goto g5
g2:
	vw = m.Env.PyNumber_Add(m, b, a1)
	a = m.M
	a2 = vw
	goto F
g0:
	lq = 0 - lp
	goto g1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aE
	if aE == 0 {
		goto cq
	}
	b8 = aE
	goto fX
g6:
	lv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if lt != 0 {
		goto g7
	}
	lw = lv
g8:
	vI = m.Env.PyLong_FromLong(m, lw+2)
	a = m.M
	aE = vI
	goto G
fU:
	vF = m.G27
	if lr != vF {
		goto g9
	}
	AG = *(*float64)(unsafe.Add(a, uint32(b)+8))
	vG = m.Env.PyFloat_FromDouble(m, base.F64_add(AG, float64(2)))
	a = m.M
	aE = vG
	goto G
fV:
	lt = fz & 2
	lu = int32(uint32(fz) >> 3)
	if lu == 1 {
		goto g6
	}
	if lu != 2 {
		goto ha
	}
	z8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	z9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qB = z8<<30 | z9
	if lt != 0 {
		goto hb
	}
	qC = qB
hc:
	vA = m.Env.PyLong_FromLongLong(m, qC+2)
	a = m.M
	aE = vA
	goto G
ha:
	vB = m.G26
	vC = *(*int32)(unsafe.Add(a, uint32(vB)+48))
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	vE = m.T0[vD].(func(*base.Module, int32, int32) int32)(m, b, a3)
	a = m.M
	aE = vE
	goto G
hb:
	qC = 0 - qB
	goto hc
g9:
	vH = m.Env.PyNumber_Add(m, b, a3)
	a = m.M
	aE = vH
	goto G
g7:
	lw = 0 - lv
	goto g8
bL:
	vR = *(*int32)(unsafe.Add(a, uint32(lx)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = vR
	vS = m.G1
	vT = m.G13
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	vV = m.Env.PyErr_Format(m, vU, vS+52105, c+64)
	a = m.M
	goto cq
fY:
	lH = m.Env.PyErr_Occurred(m)
	a = m.M
	if lH == 0 {
		goto cv
	}
	vO = m.G15
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	vQ = m.Env.PyErr_GivenExceptionMatches(m, lH, vP)
	a = m.M
	if vQ != 0 {
		goto hd
	}
	lI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = lI
	aG = 141
	aH = lI
	aI = l
	goto l
cv:
	fD = Fn2643(m, fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = fD
	if fD != 0 {
		n = fD
		goto f0
	}
	goto Y
hd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cv
he:
	wL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	wM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	q = base.B2i32(wL-wM == 0)
	goto c
m:
	mf = 0
	if mf <= as {
		q = as
		goto c
	}
	aG = 141
	aH = mf
	aI = l
	goto l
aI:
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
	as = fR
	goto m
t:
	ac = m.Env.PyObject_RichCompare(m, l, n, int32(2))
	a = m.M
	if ac == 0 {
		goto Y
	}
	wG = m.G11
	if ac == wG {
		goto cw
	}
	wH = m.G12
	if ac == wH {
		goto cw
	}
	wI = m.G5
	if ac != wI {
		goto hf
	}
cw:
	wJ = m.G11
	dB = base.B2i32(ac == wJ)
hg:
	md = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < md {
		as = dB
		goto m
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = me
	if me != 0 {
		as = dB
		goto m
	}
	fR = dB
	fS = ac
	goto aI
b:
	q = 0
	goto c
f1:
	v5 = m.G26
	if cb != v5 {
		goto hh
	}
	if l == n {
		q = 1
		goto c
	}
	lO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v6 = m.G26
	if lO != v6 {
		goto hi
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dx != fF {
		goto hj
	}
	cc = int32(uint32(dx) >> 3)
hk:
	if cc == 0 {
		q = 1
		goto c
	}
	if cc == 1 {
		goto he
	}
	lU = cc << 2
	lV = 8
	fG = l + lU + lV
	fH = cc
	fI = n + lU + lV
hl:
	v7 = *(*int32)(unsafe.Add(a, uint32(fG)))
	v8 = *(*int32)(unsafe.Add(a, uint32(fI)))
	lW = v7 - v8
	if uint32(fH) < 2 {
		goto hm
	}
	lX = -4
	if lW == 0 {
		fG = fG + lX
		fH = fH + -1
		fI = fI + lX
		goto hl
	}
hm:
	q = base.B2i32(lW == 0)
	goto c
f2:
	vY = m.G26
	if lJ != vY {
		goto t
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 15 < uint32(fE) {
		goto hn
	}
	lK = 1
	vZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if base.F64_eq(c7, base.F64_convert_i32_s(vZ*(lK-fE&3))) != 0 {
		q = lK
		goto c
	}
	goto b
hn:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c7)<<1) {
		goto b
	}
	lL = fE & 3
	if base.F64_ge(c7, float64(0)) == 0 {
		goto ho
	}
	if 1 < uint32(lL) {
		goto b
	}
	if base.F64_lt(c7, float64(1.073741824e+09)) != 0 {
		goto b
	}
hp:
	aa = m.Env.PyObject_RichCompare(m, l, n, int32(2))
	a = m.M
	if aa == 0 {
		goto Y
	}
	v0 = m.G11
	if aa == v0 {
		goto cx
	}
	v1 = m.G12
	if aa == v1 {
		goto cx
	}
	v2 = m.G5
	if aa != v2 {
		goto hq
	}
cx:
	v3 = m.G11
	dw = base.B2i32(aa == v3)
hr:
	lM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lM {
		as = dw
		goto m
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lN
	if lN == 0 {
		fR = dw
		fS = aa
		goto aI
	}
	as = dw
	goto m
ho:
	if lL == 0 {
		goto b
	}
	if base.F64_gt(c7, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto hp
hq:
	v4 = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	dw = v4
	goto hr
hh:
	wg = m.G10
	if cb != wg {
		goto hs
	}
	if l != n {
		goto ht
	}
	q = 1
	goto c
hi:
	v9 = m.G27
	if lO != v9 {
		goto t
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(n)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 15 < uint32(fJ) {
		goto hu
	}
	lY = 1
	wa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if base.F64_eq(c8, base.F64_convert_i32_s(wa*(lY-fJ&3))) != 0 {
		q = lY
		goto c
	}
	goto b
hj:
	lP = 3
	lQ = dx & lP
	if lQ != fF&lP {
		q = 0
		goto c
	}
	lR = 0
	lS = 3
	lT = int32(uint32(dx) >> (uint(lS) % 32))
	if base.B2i32(lT-int32(uint32(fF)>>(uint(lS)%32)) != lR)&base.B2i32(lQ != 1) != 0 {
		q = lR
		goto c
	}
	cc = lT
	goto hk
hu:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c8)<<1) {
		goto b
	}
	lZ = fJ & 3
	if base.F64_ge(c8, float64(0)) == 0 {
		goto hv
	}
	if 1 < uint32(lZ) {
		goto b
	}
	if base.F64_lt(c8, float64(1.073741824e+09)) != 0 {
		goto b
	}
hw:
	ab = m.Env.PyObject_RichCompare(m, l, n, int32(2))
	a = m.M
	if ab == 0 {
		goto Y
	}
	wb = m.G11
	if ab == wb {
		goto cy
	}
	wc = m.G12
	if ab == wc {
		goto cy
	}
	wd = m.G5
	if ab != wd {
		goto hx
	}
cy:
	we = m.G11
	dy = base.B2i32(ab == we)
hy:
	l3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < l3 {
		as = dy
		goto m
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = l4
	if l4 == 0 {
		fR = dy
		fS = ab
		goto aI
	}
	as = dy
	goto m
hv:
	if lZ == 0 {
		goto b
	}
	if base.F64_gt(c8, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto hw
hx:
	wf = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	dy = wf
	goto hy
hs:
	wk = m.G32
	if cb != wk {
		goto hz
	}
	if l != n {
		goto hA
	}
	q = 1
	goto c
ht:
	wh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	wi = m.G10
	if wh != wi {
		goto t
	}
	wj = m.Env.PyUnicode_Equal(m, l, n)
	a = m.M
	q = base.B2i32(wj != 0)
	goto c
hz:
	wv = m.G41
	if cb != wv {
		goto t
	}
	fO = 1
	if l == n {
		q = fO
		goto c
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ww = m.G41
	if l8 != ww {
		goto hB
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	wx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dz != wx {
		goto b
	}
	if dz == 0 {
		q = fO
		goto c
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	wy = int32(*(*uint8)(unsafe.Add(a, uint32(l9))))
	ma = *(*int32)(unsafe.Add(a, uint32(n)+20))
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(ma))))
	if wy != wz {
		goto b
	}
	fP = 1
	if dz == fP {
		q = fP
		goto c
	}
	wA = m.Env.Memcmp(m, l9, ma, dz)
	a = m.M
	if wA != 0 {
		goto b
	}
	q = fP
	goto c
hA:
	l5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	wl = m.G32
	if l5 != wl {
		goto hC
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	wm = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fK != wm {
		goto b
	}
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if wn != wo {
		goto b
	}
	fL = 1
	if fK == fL {
		q = fL
		goto c
	}
	l6 = 16
	wp = m.Env.Memcmp(m, l+l6, n+l6, fK)
	a = m.M
	if wp == 0 {
		q = fL
		goto c
	}
	goto b
hC:
	wq = m.G41
	if l5 != wq {
		goto t
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	wr = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fM != wr {
		goto b
	}
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	l7 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	if ws != wt {
		goto b
	}
	fN = 1
	if fM == fN {
		q = fN
		goto c
	}
	wu = m.Env.Memcmp(m, l+16, l7, fM)
	a = m.M
	if wu == 0 {
		q = fN
		goto c
	}
	goto b
hB:
	wB = m.G32
	if l8 != wB {
		goto t
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	wC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dA != wC {
		goto b
	}
	if dA == 0 {
		q = fO
		goto c
	}
	mb = *(*int32)(unsafe.Add(a, uint32(l)+20))
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(mb))))
	mc = n + 16
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(mc))))
	if wD != wE {
		goto b
	}
	fQ = 1
	if dA == fQ {
		q = fQ
		goto c
	}
	wF = m.Env.Memcmp(m, mb, mc, dA)
	a = m.M
	if wF == 0 {
		q = fQ
		goto c
	}
	goto b
hf:
	wK = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	dB = wK
	goto hg
gX:
	mn = m.Env.PyErr_Occurred(m)
	a = m.M
	if mn == 0 {
		goto cz
	}
	wS = m.G15
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	wU = m.Env.PyErr_GivenExceptionMatches(m, mn, wT)
	a = m.M
	if wU != 0 {
		goto hD
	}
	mo = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = mo
	bw = 142
	bx = mo
	goto o
cz:
	fW = Fn2643(m, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = fW
	if fW != 0 {
		mt = fW
		goto cr
	}
	bw = 142
	bx = 0
	goto o
hD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cz
gU:
	wW = m.G26
	wX = *(*int32)(unsafe.Add(a, uint32(wW)+48))
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	wZ = m.T0[wY].(func(*base.Module, int32, int32) int32)(m, b, a4)
	a = m.M
	a5 = wZ
	goto E
gV:
	qE = 0 - qD
	goto gW
gT:
	w2 = m.Env.PyNumber_Add(m, b, a4)
	a = m.M
	a5 = w2
	goto E
gR:
	ms = 0 - mr
	goto gS
H:
	if a7 != 0 {
		cf = a7
		goto cu
	}
	f0 = 0
	I = c
	J = f0
	K = b
	L = mu
	N = f
	O = fX
	P = f0
	Q = f0
	R = g
	S = d
	T = ce
	goto g
hE:
	mD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if mB != 0 {
		goto hF
	}
	mE = mD
hG:
	xe = m.Env.PyLong_FromLong(m, mE+2)
	a = m.M
	a7 = xe
	goto H
gO:
	xb = m.G27
	if mz != xb {
		goto hH
	}
	AK = *(*float64)(unsafe.Add(a, uint32(b)+8))
	xc = m.Env.PyFloat_FromDouble(m, base.F64_add(AK, float64(2)))
	a = m.M
	a7 = xc
	goto H
gP:
	mB = fZ & 2
	mC = int32(uint32(fZ) >> 3)
	if mC == 1 {
		goto hE
	}
	if mC != 2 {
		goto hI
	}
	Ac = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	Ad = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qF = Ac<<30 | Ad
	if mB != 0 {
		goto hJ
	}
	qG = qF
hK:
	w6 = m.Env.PyLong_FromLongLong(m, qG+2)
	a = m.M
	a7 = w6
	goto H
hI:
	w7 = m.G26
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)+48))
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	xa = m.T0[w9].(func(*base.Module, int32, int32) int32)(m, b, a6)
	a = m.M
	a7 = xa
	goto H
hJ:
	qG = 0 - qF
	goto hK
hH:
	xd = m.Env.PyNumber_Add(m, b, a6)
	a = m.M
	a7 = xd
	goto H
hF:
	mE = 0 - mD
	goto hG
f8:
	xk = *(*int32)(unsafe.Add(a, uint32(y)+12))
	xl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ci = xk - xl
	goto bT
bS:
	f8 = 0
	xj = m.Env.PyObject_RichCompare(m, y, f, f8)
	a = m.M
	mO = Fn2693(m, xj)
	a = m.M
	if f8 <= mO {
		cj = mO
		goto X
	}
	aG = 143
	aH = f8
	aI = y
	goto l
f6:
	mH = 3
	f3 = cg & mH
	mI = f2 & mH
	if !(uint32(f3) <= uint32(mI)) {
		dC = -1
		goto aB
	}
	if !(uint32(mI) <= uint32(f3)) {
		dC = 1
		goto aB
	}
	mJ = 3
	mK = int32(uint32(cg) >> (uint(mJ) % 32))
	mL = (mK - int32(uint32(f2)>>(uint(mJ)%32))) * (1 - f3)
	if mL != 0 {
		dC = mL
		goto aB
	}
	ch = mK
	goto f7
ga:
	mP = 0 - ci
	goto gb
aC:
	o5 = 146
	cB = Fn2711(m, e, d)
	a = m.M
	if cB == 0 {
		C = o5
		goto f
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o6 {
		goto cA
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o7
	if o7 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cA:
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zw = m.G26
	zx = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[8])))
	if o8 != zw {
		goto hL
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gA&1 == 0 {
		goto hM
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < o9 {
		cC = bs
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = o9 + 1
	cC = bs
cB:
	pe = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < pe {
		b = cC
		p = d
		e = cB
		goto e
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = pf
	if pf != 0 {
		b = cC
		p = d
		e = cB
		goto e
	}
	cF = cC
	cG = cB
	goto U
gc:
	mV = m.Env.PyErr_Occurred(m)
	a = m.M
	if mV == 0 {
		goto hN
	}
	xo = m.G15
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	xq = m.Env.PyErr_GivenExceptionMatches(m, mV, xp)
	a = m.M
	if xq == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hN:
	mW = Fn2643(m, f9)
	a = m.M
	if mW == 0 {
		goto aH
	}
	B = mW
	goto bV
I:
	if a9 != 0 {
		aF = a9
		goto bW
	}
	aJ = B
	aK = 143
	aL = 0
	goto j
hO:
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if mZ != 0 {
		goto hP
	}
	m2 = m1
hQ:
	xB = m.Env.PyLong_FromLong(m, m2+1)
	a = m.M
	a9 = xB
	goto I
gd:
	xy = m.G27
	if mX != xy {
		goto hR
	}
	AL = *(*float64)(unsafe.Add(a, uint32(b)+8))
	xz = m.Env.PyFloat_FromDouble(m, base.F64_add(AL, float64(1)))
	a = m.M
	a9 = xz
	goto I
ge:
	mZ = ga & 2
	m0 = int32(uint32(ga) >> 3)
	if m0 == 1 {
		goto hO
	}
	if m0 != 2 {
		goto hS
	}
	Ae = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	Af = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qH = Ae<<30 | Af
	if mZ != 0 {
		goto hT
	}
	qI = qH
hU:
	xt = m.Env.PyLong_FromLongLong(m, qI+1)
	a = m.M
	a9 = xt
	goto I
hS:
	xu = m.G26
	xv = *(*int32)(unsafe.Add(a, uint32(xu)+48))
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	xx = m.T0[xw].(func(*base.Module, int32, int32) int32)(m, b, a8)
	a = m.M
	a9 = xx
	goto I
hT:
	qI = 0 - qH
	goto hU
hR:
	xA = m.Env.PyNumber_Add(m, b, a8)
	a = m.M
	a9 = xA
	goto I
hP:
	m2 = 0 - m1
	goto hQ
aD:
	dI = B
	dJ = gy
	dK = gz
	dL = aF
	dM = d
	dN = e
	dO = b
	dP = f
	goto R
cC:
	gy = 143
	gz = o4
	goto aD
J:
	if bb != 0 {
		ad = bb
		goto bX
	}
	o4 = 0
	goto cC
hV:
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if m5 != 0 {
		goto hW
	}
	m8 = m7
hX:
	xM = m.Env.PyLong_FromLong(m, m8+2)
	a = m.M
	bb = xM
	goto J
gf:
	xJ = m.G27
	if m3 != xJ {
		goto hY
	}
	AM = *(*float64)(unsafe.Add(a, uint32(b)+8))
	xK = m.Env.PyFloat_FromDouble(m, base.F64_add(AM, float64(2)))
	a = m.M
	bb = xK
	goto J
gg:
	m5 = gb & 2
	m6 = int32(uint32(gb) >> 3)
	if m6 == 1 {
		goto hV
	}
	if m6 != 2 {
		goto hZ
	}
	Ag = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	Ah = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qJ = Ag<<30 | Ah
	if m5 != 0 {
		goto h0
	}
	qK = qJ
h1:
	xE = m.Env.PyLong_FromLongLong(m, qK+2)
	a = m.M
	bb = xE
	goto J
hZ:
	xF = m.G26
	xG = *(*int32)(unsafe.Add(a, uint32(xF)+48))
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	xI = m.T0[xH].(func(*base.Module, int32, int32) int32)(m, b, ba)
	a = m.M
	bb = xI
	goto J
h0:
	qK = 0 - qJ
	goto h1
hY:
	xL = m.Env.PyNumber_Add(m, b, ba)
	a = m.M
	bb = xL
	goto J
hW:
	m8 = 0 - m7
	goto hX
gh:
	dD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dD
	gd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	nh = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < nh {
		goto h2
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = nh + 1
h2:
	ni = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < ni {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = ni + 1
h3:
	nj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < nj {
		goto cD
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = nk
	if nk != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cD:
	cn = gd
	nl = c + 112
	nm = dD
	nn = 2
	goto gi
bY:
	xT = *(*int32)(unsafe.Add(a, uint32(m9)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = xT
	xU = m.G1
	xV = m.G13
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	xX = m.Env.PyErr_Format(m, xW, xU+52105, c+16)
	a = m.M
	o4 = ad
	goto cC
gj:
	nu = 0
	nv = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if nv < nu {
		aG = G
		aH = nu
		aI = F
		goto l
	}
	nw = nv
	goto gk
gl:
	nB = m.Env.PyErr_Occurred(m)
	a = m.M
	if nB == 0 {
		goto h4
	}
	x4 = m.G15
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	x6 = m.Env.PyErr_GivenExceptionMatches(m, nB, x5)
	a = m.M
	if x6 == 0 {
		C = G
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
h4:
	nC = Fn2643(m, ge)
	a = m.M
	if nC == 0 {
		C = G
		goto f
	}
	v = nC
	goto b6
cE:
	cH = v
	cI = G
	cJ = 0
	cK = V
	goto y
K:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bc
	if bc == 0 {
		goto cE
	}
	goto gq
h5:
	nH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if nF != 0 {
		goto h6
	}
	nI = nH
h7:
	yh = m.Env.PyLong_FromLong(m, nI+2)
	a = m.M
	bc = yh
	goto K
gm:
	ye = m.G27
	if nD != ye {
		goto h8
	}
	AN = *(*float64)(unsafe.Add(a, uint32(b)+8))
	yf = m.Env.PyFloat_FromDouble(m, base.F64_add(AN, float64(2)))
	a = m.M
	bc = yf
	goto K
gn:
	nF = gf & 2
	nG = int32(uint32(gf) >> 3)
	if nG == 1 {
		goto h5
	}
	if nG != 2 {
		goto h9
	}
	Ai = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	Aj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qL = Ai<<30 | Aj
	if nF != 0 {
		goto ia
	}
	qM = qL
ib:
	x9 = m.Env.PyLong_FromLongLong(m, qM+2)
	a = m.M
	bc = x9
	goto K
h9:
	ya = m.G26
	yb = *(*int32)(unsafe.Add(a, uint32(ya)+48))
	yc = *(*int32)(unsafe.Add(a, uint32(yb)))
	yd = m.T0[yc].(func(*base.Module, int32, int32) int32)(m, b, cp)
	a = m.M
	bc = yd
	goto K
ia:
	qM = 0 - qL
	goto ib
h8:
	yg = m.Env.PyNumber_Add(m, b, cp)
	a = m.M
	bc = yg
	goto K
h6:
	nI = 0 - nH
	goto h7
L:
	if be == 0 {
		goto cE
	}
	ae = be
	goto b7
ic:
	nN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if nL != 0 {
		goto id
	}
	nO = nN
ie:
	ys = m.Env.PyLong_FromLong(m, nO+3)
	a = m.M
	be = ys
	goto L
gr:
	yp = m.G27
	if nJ != yp {
		goto ig
	}
	AO = *(*float64)(unsafe.Add(a, uint32(b)+8))
	yq = m.Env.PyFloat_FromDouble(m, base.F64_add(AO, float64(3)))
	a = m.M
	be = yq
	goto L
gs:
	nL = gg & 2
	nM = int32(uint32(gg) >> 3)
	if nM == 1 {
		goto ic
	}
	if nM != 2 {
		goto ih
	}
	Ak = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	Al = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qN = Ak<<30 | Al
	if nL != 0 {
		goto ii
	}
	qO = qN
ij:
	yk = m.Env.PyLong_FromLongLong(m, qO+3)
	a = m.M
	be = yk
	goto L
ih:
	yl = m.G26
	ym = *(*int32)(unsafe.Add(a, uint32(yl)+48))
	yn = *(*int32)(unsafe.Add(a, uint32(ym)))
	yo = m.T0[yn].(func(*base.Module, int32, int32) int32)(m, b, bd)
	a = m.M
	be = yo
	goto L
ii:
	qO = 0 - qN
	goto ij
ig:
	yr = m.Env.PyNumber_Add(m, b, bd)
	a = m.M
	be = yr
	goto L
id:
	nO = 0 - nN
	goto ie
s:
	cH = bo
	cI = bp
	cJ = bq
	cK = br
	goto y
cF:
	cH = ct
	cI = o2
	cJ = o3
	cK = 0
	goto y
ce:
	o2 = o1
	o3 = 0
	goto cF
cG:
	o1 = 144
	goto ce
cH:
	o2 = 144
	o3 = w
	goto cF
b8:
	yT = *(*int32)(unsafe.Add(a, uint32(nP)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = yT
	yU = m.G1
	yV = m.G13
	yW = *(*int32)(unsafe.Add(a, uint32(yV)))
	yX = m.Env.PyErr_Format(m, yW, yU+52105, c+32)
	a = m.M
	bo = v
	bp = G
	bq = ae
	br = V
	goto s
gt:
	gj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(v)+12))
	nW = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < nW {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = nW + 1
ik:
	nX = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < nX {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = nX + 1
il:
	nY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < nY {
		goto cI
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = nZ
	if nZ != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
cI:
	cs = gj
	bf = gk
	n0 = c + 112
	n1 = 2
	goto gu
gv:
	n8 = 0
	n9 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if n9 < n8 {
		aG = G
		aH = n8
		aI = H
		goto l
	}
	oa = n9
	goto gw
gx:
	of = m.Env.PyErr_Occurred(m)
	a = m.M
	if of == 0 {
		goto im
	}
	yF = m.G15
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	yH = m.Env.PyErr_GivenExceptionMatches(m, of, yG)
	a = m.M
	if yH == 0 {
		goto cG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
im:
	og = Fn2643(m, gl)
	a = m.M
	if og == 0 {
		goto cG
	}
	w = og
	goto ch
M:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bg
	if bg != 0 {
		goto gB
	}
	goto cH
in:
	ol = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if oj != 0 {
		goto io
	}
	om = ol
ip:
	yS = m.Env.PyLong_FromLong(m, om+1)
	a = m.M
	bg = yS
	goto M
gy:
	yP = m.G27
	if oh != yP {
		goto iq
	}
	AP = *(*float64)(unsafe.Add(a, uint32(b)+8))
	yQ = m.Env.PyFloat_FromDouble(m, base.F64_add(AP, float64(1)))
	a = m.M
	bg = yQ
	goto M
gz:
	oj = gm & 2
	ok = int32(uint32(gm) >> 3)
	if ok == 1 {
		goto in
	}
	if ok != 2 {
		goto ir
	}
	Am = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	An = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qP = Am<<30 | An
	if oj != 0 {
		goto is
	}
	qQ = qP
it:
	yK = m.Env.PyLong_FromLongLong(m, qQ+1)
	a = m.M
	bg = yK
	goto M
ir:
	yL = m.G26
	yM = *(*int32)(unsafe.Add(a, uint32(yL)+48))
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	yO = m.T0[yN].(func(*base.Module, int32, int32) int32)(m, b, cv)
	a = m.M
	bg = yO
	goto M
is:
	qQ = 0 - qP
	goto it
iq:
	yR = m.Env.PyNumber_Add(m, b, cv)
	a = m.M
	bg = yR
	goto M
io:
	om = 0 - ol
	goto ip
N:
	if bi == 0 {
		goto cH
	}
	af = bi
	goto ci
iu:
	or = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if op != 0 {
		goto iv
	}
	os = or
iw:
	y8 = m.Env.PyLong_FromLong(m, os+3)
	a = m.M
	bi = y8
	goto N
gC:
	y5 = m.G27
	if on != y5 {
		goto ix
	}
	AQ = *(*float64)(unsafe.Add(a, uint32(b)+8))
	y6 = m.Env.PyFloat_FromDouble(m, base.F64_add(AQ, float64(3)))
	a = m.M
	bi = y6
	goto N
gD:
	op = gn & 2
	oq = int32(uint32(gn) >> 3)
	if oq == 1 {
		goto iu
	}
	if oq != 2 {
		goto iy
	}
	Ao = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	Ap = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qR = Ao<<30 | Ap
	if op != 0 {
		goto iz
	}
	qS = qR
iA:
	y0 = m.Env.PyLong_FromLongLong(m, qS+3)
	a = m.M
	bi = y0
	goto N
iy:
	y1 = m.G26
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)+48))
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)))
	y4 = m.T0[y3].(func(*base.Module, int32, int32) int32)(m, b, bh)
	a = m.M
	bi = y4
	goto N
iz:
	qS = 0 - qR
	goto iA
ix:
	y7 = m.Env.PyNumber_Add(m, b, bh)
	a = m.M
	bi = y7
	goto N
iv:
	os = 0 - or
	goto iw
aJ:
	oZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < oZ {
		b = cA
		p = d
		e = cz
		goto e
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o0
	if o0 != 0 {
		b = cA
		p = d
		e = cz
		goto e
	}
	cF = cA
	cG = cz
	goto U
O:
	if bn != 0 {
		cA = bn
		goto aJ
	}
	gx = 0
	I = c
	J = gx
	K = b
	L = gv
	N = f
	O = dF
	P = gx
	Q = gx
	R = g
	S = d
	T = cz
	goto g
iB:
	oX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if oV != 0 {
		goto iC
	}
	oY = oX
iD:
	zv = m.Env.PyLong_FromLong(m, oY+3)
	a = m.M
	bn = zv
	goto O
cj:
	zq = *(*int32)(unsafe.Add(a, uint32(ot)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = zq
	zr = m.G1
	zs = m.G13
	zt = *(*int32)(unsafe.Add(a, uint32(zs)))
	zu = m.Env.PyErr_Format(m, zt, zr+52105, c+48)
	a = m.M
	bo = ct
	bp = 144
	bq = w
	br = af
	goto s
gE:
	gs = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(w)+12))
	oA = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < oA {
		goto iE
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = oA + 1
iE:
	oB = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < oB {
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = oB + 1
iF:
	oC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < oC {
		goto cJ
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = oD
	if oD != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cJ:
	bj = gt
	cy = gs
	oE = c + 112
	oF = 2
	goto gF
gG:
	bk = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if bk == 0 {
		oM = 0
		pG = c
		pH = d
		pI = oM
		pJ = 144
		pK = oM
		dQ = gu
		pL = g
		pM = e
		pN = b
		pO = f
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = gu
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	zf = m.G32
	bl = Fn2635(m, zf, de, -2147483647)
	a = m.M
	oN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < oN {
		goto cK
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = oO
	if oO != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cK:
	gv = 144
	dF = 0
	if bl == dF {
		bw = gv
		bx = dF
		goto o
	}
	cz = m.Env.PyNumber_Add(m, e, bl)
	a = m.M
	if cz == 0 {
		aG = gv
		aH = dF
		aI = bl
		goto l
	}
	oP = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oP {
		goto cL
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = oQ
	if oQ != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cL:
	oR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < oR {
		goto cM
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = oS
	if oS != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cM:
	oT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zg = m.G26
	zh = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[16])))
	if oT != zg {
		goto iG
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gw&1 == 0 {
		goto iH
	}
	oU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oU {
		cA = bm
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = oU + 1
	cA = bm
	goto aJ
iG:
	zn = m.G27
	if oT != zn {
		goto iI
	}
	AR = *(*float64)(unsafe.Add(a, uint32(b)+8))
	zo = m.Env.PyFloat_FromDouble(m, base.F64_add(AR, float64(3)))
	a = m.M
	bn = zo
	goto O
iH:
	oV = gw & 2
	oW = int32(uint32(gw) >> 3)
	if oW == 1 {
		goto iB
	}
	if oW != 2 {
		goto iJ
	}
	Aq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	Ar = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qT = Aq<<30 | Ar
	if oV != 0 {
		goto iK
	}
	qU = qT
iL:
	zi = m.Env.PyLong_FromLongLong(m, qU+3)
	a = m.M
	bn = zi
	goto O
iJ:
	zj = m.G26
	zk = *(*int32)(unsafe.Add(a, uint32(zj)+48))
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	zm = m.T0[zl].(func(*base.Module, int32, int32) int32)(m, b, bm)
	a = m.M
	bn = zm
	goto O
iK:
	qU = 0 - qT
	goto iL
iI:
	zp = m.Env.PyNumber_Add(m, b, bm)
	a = m.M
	bn = zp
	goto O
iC:
	oY = 0 - oX
	goto iD
P:
	if bt != 0 {
		cC = bt
		goto cB
	}
	gB = 0
	I = c
	J = gB
	K = b
	L = o5
	N = f
	O = gB
	P = V
	Q = gB
	R = g
	S = d
	T = cB
	goto g
iM:
	pc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if pa != 0 {
		goto iN
	}
	pd = pc
iO:
	zG = m.Env.PyLong_FromLong(m, pd+1)
	a = m.M
	bt = zG
	goto P
hL:
	zD = m.G27
	if o8 != zD {
		goto iP
	}
	AS = *(*float64)(unsafe.Add(a, uint32(b)+8))
	zE = m.Env.PyFloat_FromDouble(m, base.F64_add(AS, float64(1)))
	a = m.M
	bt = zE
	goto P
hM:
	pa = gA & 2
	pb = int32(uint32(gA) >> 3)
	if pb == 1 {
		goto iM
	}
	if pb != 2 {
		goto iQ
	}
	As = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	At = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qV = As<<30 | At
	if pa != 0 {
		goto iR
	}
	qW = qV
iS:
	zy = m.Env.PyLong_FromLongLong(m, qW+1)
	a = m.M
	bt = zy
	goto P
iQ:
	zz = m.G26
	zA = *(*int32)(unsafe.Add(a, uint32(zz)+48))
	zB = *(*int32)(unsafe.Add(a, uint32(zA)))
	zC = m.T0[zB].(func(*base.Module, int32, int32) int32)(m, b, bs)
	a = m.M
	bt = zC
	goto P
iR:
	qW = 0 - qV
	goto iS
iP:
	zF = m.Env.PyNumber_Add(m, b, bs)
	a = m.M
	bt = zF
	goto P
iN:
	pd = 0 - pc
	goto iO
eB:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cL
	zJ = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l1
	dG = m.Env.PyObject_VectorcallMethod(m, zK, c+112, int32(-2147483646), int32(0))
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < pu {
		goto cN
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = pv
	if pv != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
cN:
	pw = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < pw {
		goto cO
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = px
	if px != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
cO:
	if dG == 0 {
		at = pt
		au = 0
		av = p
		aw = e
		ax = b
		ay = f
		goto i
	}
	py = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < py {
		goto cP
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = pz
	if pz != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
cP:
	zL = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[2])))
	pA = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < pA {
		dH = gF
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(gF))) = pA + 1
	zM = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[2])))
	dH = zN
iT:
	pB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < pB {
		o = dH
		D = g
		r = p
		s = b
		t = f
		goto u
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = pC
	if pC != 0 {
		o = dH
		D = g
		r = p
		s = b
		t = f
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = dH
	D = g
	r = p
	s = b
	t = f
	goto u
}
func Fn2950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bL, sf, b, sg, sh, is, cS, si, sj, sk, sl, cT, dG, cj, it, iu int32
	var sm, cU, sn, iv, so, sp, sq, sr, ss, eH, iw, st, cV, su, ix, sv int32
	var sw, sx, sy, sz, eI, iy, sA, eJ, iz, sB, sC, eK, sD, sE, sF, sG int32
	var sH, iA, iB, iC, iD, sI, eL, iE, sJ, sK, sL, eM, iF, sM, sN, eN int32
	var sO, sP, sQ, sR, sS, iG, iH, iI, iJ, iK, dH, sT, sU, sV, sW, cW int32
	var dI, ck, iL, iM, sX, iN, sY, iO, sZ, s0, c, s1, iP, iQ, s2, s3 int32
	var s4, s5, iR, s6, iS, eO, s7, cX, s8, iT, iU, s9, eP, ta, cY, iV int32
	var iW, tb, tc, td, iX, am, iY, te, tf, eQ, eR, iZ, i0, eS, eT, eU int32
	var i1, i2, dJ, dK, i3, cZ, tg, n, i4, i5, eV, i6, i7, eW, eX, c0 int32
	var th, i8, ti, tj, tk, eY, tl, tm, tn, i9, to, tp, tq, ja, tr, c1 int32
	var eZ, ts, jb, e0, jc, jd, je, jf, c2, jg, e1, e2, e3, tt, tu, e4 int32
	var jh, tv, e5, tw, tx, ty, ji, tz, tA, tB, tC, tD, jj, tE, jk, tF int32
	var tG, jl, tH, jm, tI, tJ, tK, tL, tM, jn, tN, tO, tP, tQ, jo, tR int32
	var tS, tT, tU, tV, jp, jq, jr, v, tW, c3, js, jt, tX, tY, cl, ju int32
	var s, jv, jw, tZ, t0, dL, e6, jx, jy, jz, jA, c4, jB, jC, jD, t1 int32
	var jE, dM, jF, jG, e7, jH, jI, jJ, jK, i, t2, t3, e8, jL, jM, jN int32
	var t4, t5, t6, t7, e9, t8, t9, jO, ua, ub, dN, jP, fa, fb, fc, jQ int32
	var uc, ud, cm, jR, jS, fd, jT, jU, fe, jV, jW, jX, jY, ue, t, ff int32
	var cn, jZ, j0, uf, ug, j1, j2, j3, j4, uh, dO, j5, ui, c5, j6, uj int32
	var uk, an, a6, fg, j7, ul, um, a7, un, uo, co, up, uq, fh, fi, j8 int32
	var j9, ka, kb, c6, fj, kc, kd, ur, ke, kf, kg, kh, ki, w, us, ut int32
	var uu, uv, kj, kk, uw, ux, fk, cp, dP, kl, uy, uz, km, kn, ko, fl int32
	var uA, uB, kp, dQ, uC, uD, fm, uE, uF, kq, fn, dR, bM, uG, uH, cq int32
	var kr, ks, c7, kt, ku, kv, kw, C, kx, ky, kz, kA, fo, uI, uJ, cr int32
	var fp, kB, kC, fq, fr, fs, kD, kE, c8, dS, dT, uK, uL, kF, kG, ft int32
	var kH, kI, fu, g, uM, uN, fv, uO, uP, kJ, fw, kK, kL, c9, d, uQ int32
	var uR, fx, uS, uT, kM, fy, kN, kO, fz, uU, uV, fA, fB, uW, e, fC int32
	var kP, kQ, fD, fE, kR, kS, kT, kU, cs, kV, uX, uY, kW, D, kX, kY int32
	var k, fF, uZ, u0, fG, u1, u2, l, fH, kZ, k0, ao, bk, k1, a8, k2 int32
	var r, u, A, k3, p, k4, k5, k6, k7, bN, ap, E, k8, u3, u4, fI int32
	var fJ, k9, la, fK, fL, fM, lb, lc, dU, dV, ld, u5, u6, aq, dW, le int32
	var lf, fN, lg, lh, dX, li, lj, lk, u7, u8, u9, va, fO, vb, vc, vd int32
	var ve, h, ll, lm, ln, lo, vf, fP, vg, da, lp, lq, vh, vi, vj, fQ int32
	var fR, dY, vk, vl, fS, fT, lr, ls, fU, fV, fW, lt, lu, dZ, d0, db int32
	var vm, L, lv, lw, fX, lx, ly, dc, fY, lz, vn, vo, fZ, f0, f1, vp int32
	var vq, f2, vr, vs, dd, vt, vu, f3, f4, lA, lB, j, lC, lD, de, vv int32
	var f5, bO, vw, lE, f6, lF, f7, lG, vx, bP, bQ, bR, lH, vy, f8, vz int32
	var d1, lI, lJ, vA, vB, vC, lK, lL, lM, vD, f9, vE, vF, vG, vH, vI int32
	var vJ, vK, bl, ga, ct, lN, lO, cu, lP, lQ, gb, cv, lR, lS, cw, lT int32
	var lU, gc, vL, vM, gd, df, lV, lW, ge, gf, gg, lX, lY, bm, d2, d3 int32
	var vN, vO, lZ, l3, l4, l5, gh, l6, l7, gi, f, l8, l9, ma, mb, mc int32
	var md, me, mf, mg, mh, mi, vP, vQ, mj, mk, ml, mm, vR, vS, gj, gk int32
	var mn, mo, gl, gm, gn, mp, mq, d4, d5, mr, ms, vT, q, gp, mt, mu int32
	var mv, dg, mw, vU, vV, mx, my, mz, mA, mB, vW, vX, cx, gq, vY, vZ int32
	var mC, mD, mE, gr, v0, aM, gs, mF, mG, bS, v1, v2, mH, mI, v3, v4 int32
	var cy, dh, gt, mJ, mK, gu, v5, v6, gv, gw, mL, mM, gx, gy, gz, mN int32
	var mO, d6, d7, v7, v8, bn, v9, mP, mQ, gA, mR, mS, gB, gC, wa, wb int32
	var a9, gD, wc, wd, gE, gF, di, gG, mT, mU, we, wf, gH, dj, mV, mW int32
	var gI, gJ, mX, mY, bT, d8, d9, mZ, bo, m0, m1, m2, m3, m4, gK, gL int32
	var wg, wh, ba, gM, wi, wj, m5, wk, wl, gN, gO, m6, m7, m8, m9, na int32
	var dk, gP, nb, ea, cz, nc, nd, ne, nf, gQ, wm, wn, bb, gR, ng, wo int32
	var wp, dl, nh, gS, ni, nj, wq, wr, gT, dm, nk, nl, gU, gV, nm, nn int32
	var eb, bU, ec, no, cA, np, nq, nr, ns, nt, gW, nu, nv, nw, nx, ny int32
	var x, y, F, z, nz, cB, cC, nA, nB, nC, cD, nD, nE, cE, nF, nG int32
	var ar, nH, nI, nJ, nK, nL, ws, wt, bc, nM, wu, wv, ed, gX, nN, nO int32
	var nP, nQ, dn, gY, nR, nS, as, nT, nU, nV, nW, nX, nY, nZ, n0, n1 int32
	var ww, n2, do, wx, wy, bd, n3, wz, wA, n4, wB, wC, gZ, g0, n5, n6 int32
	var n7, n8, g1, dp, n9, oa, ee, g2, ob, oc, od, oe, g3, cF, g4, of int32
	var og, g5, wD, wE, aN, g6, wF, wG, oh, dq, g7, oi, oj, wH, wI, g8 int32
	var dr, ok, ol, g9, ha, om, on, ef, bV, eg, oo, cG, op, oq, or, os int32
	var aO, ot, ou, ov, ow, wJ, hb, wK, ox, cH, hc, oy, oz, cI, oA, oB int32
	var oC, oD, oE, oF, oG, oH, oI, oJ, hd, oK, oL, wL, wM, wN, he, ds int32
	var hf, hg, hh, hi, hj, hk, wO, wP, wQ, wR, oM, oN, oO, oP, oQ, oR int32
	var oS, oT, oU, oV, oW, oX, hl, oY, oZ, o0, o1, o2, o3, o4, o5, hm int32
	var eh, ei, hn, ho, bp, wS, ej, wT, wU, wV, wW, wX, o6, hp, o7, o8 int32
	var hq, o9, pa, pb, wY, aP, aQ, aR, aS, N, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, pc, pd, pe, ek, pf, pg, ph, hr, o, be int32
	var dt, wZ, hs, bW, w0, pi, ht, pj, hu, pk, w1, bX, G, H, pl, w2 int32
	var hv, w3, el, pm, pn, w4, w5, w6, po, pp, w7, hw, w8, em, pq, pr int32
	var w9, xa, xb, ps, pt, xc, xd, du, dv, pu, pv, hx, hy, pw, px, bY int32
	var bq, en, eo, py, dw, pz, pA, pB, pC, cJ, xe, xf, hz, dx, pD, pE int32
	var hA, hB, pF, pG, br, ep, eq, xg, bZ, pH, pI, pJ, pK, hC, pL, pM int32
	var pN, pO, er, pP, b0, xh, xi, es, hD, pQ, pR, pS, pT, cK, dy, pU int32
	var pV, xj, xk, pW, pX, hE, pY, pZ, p0, p1, bf, p2, xl, xm, cL, hF int32
	var p3, p4, p5, xn, xo, xp, xq, xr, xs, xt, xu, p6, p7, xv, b1, p8 int32
	var hG, p9, qa, qb, qc, hH, qd, qe, cM, qf, qg, qh, qi, qj, qk, ql int32
	var qm, qn, hI, qo, qp, et, qq, qr, qs, eu, qt, qu, qv, ev, qw, qx int32
	var qy, qz, xw, b2, bs, xx, qA, xy, xz, xA, xB, xC, hJ, qB, hK, qC int32
	var xD, qD, hL, qE, xE, xF, hM, qF, hN, qG, qH, hO, qI, qJ, qK, ew int32
	var qL, qM, qN, ex, qO, qP, qQ, qR, qS, qT, qU, qV, ey, qW, qX, qY int32
	var qZ, ez, dz, q0, q1, q2, q3, q4, xG, xH, cN, hP, q5, q6, q7, xI int32
	var xJ, xK, xL, xM, xN, xO, xP, q8, q9, xQ, b3, ra, rb, rc, rd, re int32
	var dA, eA, eB, at, hQ, hR, hS, hT, hU, O, au, av, hV, rf, cO, cP int32
	var rg, bg, bh, bi, hW, P, Q, R, S, T, U, rh, ri, rj, rk, rl int32
	var rm, rn, hX, hY, hZ, h0, h1, h2, h3, h4, bj, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, h5, h6, h7, h8 int32
	var h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ro int32
	var I, J, B, aw, K, a5, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, eC, rp, rq, rr, rs, rt, ru, eD, rv, rw, eE int32
	var rx, ry, rz, rA, rB, ip, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, rC, rD, eF, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, eG, rE, rF, rG, rH, rI int32
	var rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY int32
	var rZ, r0, r1, r2, r3, r4, r5, r6, r7, dB, dC int32
	var xR, xS, xT, xU, xV, iq, xW, ir, xX, xY, xZ, cQ, cR, x0, x1, x2 float64
	var r8, dD, x3, r9, dE, x4, sa, dF, x5, x6, x7, x8 float64
	var x9, ya, sb, sc, yb, yc, sd, se int64
	_, _ = wN, wR
	bL = 0
	sf = m.G0
	b = sf - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bL
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[18])))
	is = Fn2888(m, l1, sh)
	a = m.M
	if bL <= is {
		goto c7
	}
	rg = 812
c8:
	bg = bL
	bh = rg
	bi = 0
i:
	hW = 0
	P = bg
	Q = bh
	R = bi
	S = hW
	T = hW
	U = hW
c:
	rh = P
	ri = Q
	rj = R
	rk = S
	rl = T
	rm = U
	rn = 0
c9:
	hX = rh
	hY = ri
	hZ = rj
	h0 = rk
	h1 = rl
	h2 = rm
	h3 = rn
	h4 = 0
aU:
	bj = 0
	V = hX
	W = hY
	X = hZ
	Y = bj
	Z = h0
	aa = bj
	ab = h1
	ac = h2
	ad = h3
	ae = h4
	af = bj
	ag = bj
	ah = bj
	ai = bj
	aj = bj
	ak = bj
	al = bj
d:
	h5 = 0
	h6 = b
	h7 = V
	h8 = W
	h9 = X
	ia = Y
	ib = Z
	ic = aa
	id = ab
	ie = ac
	ig = ad
	ih = ae
	ii = af
	ij = ag
	ik = ah
	il = ai
	im = aj
	in = ak
	io = al
aV:
	ro = 0
	I = h5
	J = ro
	B = h6
	aw = h7
	K = ro
	a5 = h8
	ax = h9
	ay = ia
	az = ib
	aA = ic
	aB = id
	aC = ie
	aD = ig
	aE = ih
	aF = ii
	aG = ij
	aH = ik
	aI = il
	aJ = im
	aK = in
	aL = io
h:
	eC = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if eC == 0 {
		goto D
	}
	rp = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < rp {
		goto D
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = rq
	if rq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
D:
	if I == 0 {
		goto E
	}
	rr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < rr {
		goto E
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = rs
	if rs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	if J == 0 {
		goto F
	}
	rt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < rt {
		goto F
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ru
	if ru != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	eD = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if eD == 0 {
		goto G
	}
	rv = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < rv {
		goto G
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = rw
	if rw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
G:
	eE = *(*int32)(unsafe.Add(a, uint32(B)+36))
	if eE == 0 {
		goto H
	}
	rx = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < rx {
		goto H
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = ry
	if ry != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
H:
	if K == 0 {
		goto I
	}
	rz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < rz {
		goto I
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = rA
	if rA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	rB = m.G1
	Fn2755(m, rB+43888, a5, rB+1948)
	a = m.M
	ip = 0
	if ax == ip {
		eF = B
		b4 = aw
		b5 = ay
		b6 = az
		b7 = aA
		b8 = aB
		b9 = aC
		ca = aD
		cb = aE
		cc = aF
		cd = aG
		ce = aH
		cf = aI
		cg = aJ
		ch = aK
		ci = aL
		eG = ip
		goto J
	}
	bt = B
	bu = aw
	bv = ax
	bw = ay
	bx = az
	by = aA
	bz = aB
	bA = aC
	bB = aD
	bC = aE
	bD = aF
	bE = aG
	bF = aH
	bG = aI
	bH = aJ
	bI = aK
	bJ = aL
	bK = ip
n:
	rC = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < rC {
		eF = bt
		b4 = bu
		b5 = bw
		b6 = bx
		b7 = by
		b8 = bz
		b9 = bA
		ca = bB
		cb = bC
		cc = bD
		cd = bE
		ce = bF
		cf = bG
		cg = bH
		ch = bI
		ci = bJ
		eG = bK
		goto J
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = rD
	if rD != 0 {
		eF = bt
		b4 = bu
		b5 = bw
		b6 = bx
		b7 = by
		b8 = bz
		b9 = bA
		ca = bB
		cb = bC
		cc = bD
		cd = bE
		ce = bF
		cf = bG
		cg = bH
		ch = bI
		ci = bJ
		eG = bK
		goto J
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	eF = bt
	b4 = bu
	b5 = bw
	b6 = bx
	b7 = by
	b8 = bz
	b9 = bA
	ca = bB
	cb = bC
	cc = bD
	cd = bE
	ce = bF
	cf = bG
	cg = bH
	ch = bI
	ci = bJ
	eG = bK
J:
	if b4 == 0 {
		goto K
	}
	rE = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < rE {
		goto K
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = rF
	if rF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
K:
	if b6 == 0 {
		goto L
	}
	rG = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < rG {
		goto L
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = rH
	if rH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
L:
	if b8 == 0 {
		goto M
	}
	rI = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < rI {
		goto M
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = rJ
	if rJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
M:
	if b9 == 0 {
		goto N
	}
	rK = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < rK {
		goto N
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = rL
	if rL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
N:
	if ca == 0 {
		goto O
	}
	rM = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < rM {
		goto O
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = rN
	if rN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
O:
	if cb == 0 {
		goto P
	}
	rO = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < rO {
		goto P
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = rP
	if rP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
P:
	if cc == 0 {
		goto Q
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < rQ {
		goto Q
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = rR
	if rR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
Q:
	if b5 == 0 {
		goto R
	}
	rS = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < rS {
		goto R
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = rT
	if rT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
R:
	if b7 == 0 {
		goto S
	}
	rU = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < rU {
		goto S
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = rV
	if rV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
S:
	if cd == 0 {
		goto T
	}
	rW = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < rW {
		goto T
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = rX
	if rX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
T:
	if ce == 0 {
		goto U
	}
	rY = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < rY {
		goto U
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = rZ
	if rZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
U:
	if cf == 0 {
		goto V
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < r0 {
		goto V
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = r1
	if r1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
V:
	if cg == 0 {
		goto W
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < r2 {
		goto W
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = r3
	if r3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
W:
	if ch == 0 {
		goto X
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < r4 {
		goto X
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = r5
	if r5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
X:
	if ci == 0 {
		goto Y
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < r6 {
		goto Y
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = r7
	if r7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
Y:
	dB = eG
	dC = eF
u:
	m.G0 = dC + 48
	return dB
c7:
	if is == 0 {
		goto da
	}
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cS
	si = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = sj
	sk = m.G38
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	cT = Fn2741(m, sl, b+28, -2147483647)
	a = m.M
	Fn2728(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cS
	dG = 813
	if cT == cS {
		cO = dG
		cP = cS
		goto m
	}
	cj = 0
	Fn2788(m, cT, cj, cj, cj)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < it {
		cO = dG
		cP = cj
		goto m
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = iu
	if iu != 0 {
		cO = dG
		cP = cj
		goto m
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	bg = 0
	bh = dG
	bi = cj
	goto i
m:
	bg = 0
	bh = cO
	bi = cP
	goto i
da:
	sm = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[20])))
	sn = m.G5
	if cU == sn {
		goto aW
	}
	iv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	so = m.G27
	if iv != so {
		goto db
	}
	xR = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	xS = *(*float64)(unsafe.Add(a, uint32(cU)+8))
	if base.F64_le(xR, xS) == 0 {
		goto aX
	}
o:
	sA = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[20])))
	if l2 == eJ {
		goto dc
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	sB = m.G27
	if iz != sB {
		goto dd
	}
	xV = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	iq = xV
aY:
	iD = base.F64_eq(iq, float64(0))
de:
	if iD == 0 {
		goto df
	}
dc:
	sI = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[18])))
	iE = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < iE {
		dB = eL
		dC = b
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = iE + 1
	sJ = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[18])))
	dB = sK
	dC = b
	goto u
aZ:
	bg = 0
	bh = 814
	bi = rf
	goto i
a0:
	sX = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[21])))
	sY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(sY)+72))
	if iO == 0 {
		goto dg
	}
	sZ = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, l0, iN)
	a = m.M
	c = sZ
dh:
	if c != 0 {
		goto di
	}
	rg = 821
	goto c8
aX:
	st = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[22])))
	su = m.G5
	if cV == su {
		goto a1
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	sv = m.G27
	if ix != sv {
		goto dj
	}
	xT = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	xU = *(*float64)(unsafe.Add(a, uint32(cV)+8))
	if base.F64_ge(xT, xU) != 0 {
		goto o
	}
	goto a0
a2:
	iw = 0
	if eH < iw {
		rf = iw
		goto aZ
	}
	if eH != 0 {
		goto o
	}
	goto aX
aW:
	sr = m.Env.PyObject_RichCompare(m, l2, cU, int32(1))
	a = m.M
	ss = Fn2846(m, sr)
	a = m.M
	eH = ss
	goto a2
db:
	sp = m.G26
	if iv != sp {
		goto aW
	}
	if l2 == cU {
		goto o
	}
	sq = Fn2912(m, l2, cU)
	a = m.M
	eH = sq
	goto a2
a3:
	iy = 0
	if eI < iy {
		rf = iy
		goto aZ
	}
	if eI == 0 {
		goto a0
	}
	goto o
a1:
	sy = m.Env.PyObject_RichCompare(m, l2, cV, int32(5))
	a = m.M
	sz = Fn2846(m, sy)
	a = m.M
	eI = sz
	goto a3
dj:
	sw = m.G26
	if ix != sw {
		goto a1
	}
	if l2 == cV {
		goto o
	}
	sx = Fn2875(m, l2, cV)
	a = m.M
	eI = sx
	goto a3
df:
	sL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[22])))
	if l2 == eM {
		goto dk
	}
	iF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	sM = m.G27
	if iF != sM {
		goto dl
	}
	xW = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	ir = xW
a4:
	iJ = base.F64_eq(ir, float64(1))
dm:
	if iJ == 0 {
		goto dn
	}
dk:
	iK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iK {
		dB = l1
		dC = b
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = iK + 1
	dB = l1
	dC = b
	goto u
a5:
	iB = 0
	iC = Fn2846(m, iA)
	a = m.M
	if iB <= iC {
		iD = iC
		goto de
	}
	bg = 0
	bh = 815
	bi = iB
	goto i
do:
	sH = m.Env.PyObject_RichCompare(m, l2, eJ, int32(2))
	a = m.M
	iA = sH
	goto a5
dp:
	sE = m.G27
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+100))
	sG = m.T0[sF].(func(*base.Module, int32, int32, int32) int32)(m, eJ, l2, 2)
	a = m.M
	iA = sG
	goto a5
dd:
	sC = m.G26
	if iz != sC {
		goto do
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eK&1 != 0 {
		iq = float64(0)
		goto aY
	}
	if 15 < uint32(eK) {
		goto dp
	}
	sD = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	iq = base.F64_convert_i32_s(sD * (1 - eK&2))
	goto aY
dn:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dH
	sT = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = sU
	sV = m.G38
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	cW = Fn2741(m, sW, b+28, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dH
	dI = 819
	if cW == dH {
		cO = dI
		cP = dH
		goto m
	}
	ck = 0
	Fn2788(m, cW, ck, ck, ck)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < iL {
		cO = dI
		cP = ck
		goto m
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = iM
	if iM != 0 {
		cO = dI
		cP = ck
		goto m
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	bg = 0
	bh = dI
	bi = ck
	goto i
a6:
	iH = 0
	iI = Fn2846(m, iG)
	a = m.M
	if iH <= iI {
		iJ = iI
		goto dm
	}
	bg = 0
	bh = 817
	bi = iH
	goto i
dq:
	sS = m.Env.PyObject_RichCompare(m, l2, eM, int32(2))
	a = m.M
	iG = sS
	goto a6
dr:
	sP = m.G27
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)+100))
	sR = m.T0[sQ].(func(*base.Module, int32, int32, int32) int32)(m, eM, l2, 2)
	a = m.M
	iG = sR
	goto a6
dl:
	sN = m.G26
	if iF != sN {
		goto dq
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eN&1 != 0 {
		ir = float64(0)
		goto a4
	}
	if 15 < uint32(eN) {
		goto dr
	}
	sO = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ir = base.F64_convert_i32_s(sO * (1 - eN&2))
	goto a4
dg:
	s0 = m.Env.PyObject_GetAttr(m, l0, iN)
	a = m.M
	c = s0
	goto dh
di:
	s1 = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[24])))
	if l1 == iP {
		goto a7
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s2 = m.G26
	if iQ != s2 {
		goto ds
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s3&-6 != 8 {
		goto dt
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eO = base.B2i32(s4 == 1)
a8:
	if eO != 0 {
		goto a7
	}
dt:
	s7 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[25])))
	s8 = m.G5
	if cX != s8 {
		goto du
	}
dv:
	t2 = m.Env.PyObject_RichCompare(m, l2, cX, int32(4))
	a = m.M
	t3 = Fn2846(m, t2)
	a = m.M
	e8 = t3
dw:
	jL = 0
	if jL <= e8 {
		goto dx
	}
	au = 828
	av = jL
e:
	hV = 0
	P = hV
	Q = au
	R = c
	S = av
	T = hV
	U = hV
	goto c
Z:
	O = 0
	h5 = hQ
	h6 = b
	h7 = hR
	h8 = hS
	h9 = c
	ia = O
	ib = hT
	ic = O
	id = hU
	ie = O
	ig = O
	ih = O
	ii = O
	ij = O
	ik = O
	il = O
	im = O
	in = O
	io = O
	goto aV
a9:
	if ph == 0 {
		goto dy
	}
	hr = b + 28
	o = an
	be = a6
p:
	dt = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	wZ = *(*int32)(unsafe.Add(a, uint32(dt)+92))
	hs = wZ
dz:
	bW = *(*int32)(unsafe.Add(a, uint32(hs)))
	if bW == 0 {
		goto dA
	}
	w0 = m.G5
	if bW != w0 {
		goto dB
	}
dA:
	pi = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	if pi != 0 {
		hs = pi
		goto dz
	}
	ht = 0
	bX = ht
	G = ht
	H = ht
dC:
	pl = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[26])))
	hv = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[27])))
	w3 = *(*int32)(unsafe.Add(a, uint32(hv)+12))
	el = m.Env.X_PyDict_GetItem_KnownHash(m, w2, hv, w3)
	a = m.M
	if el == 0 {
		goto dD
	}
	pm = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < pm {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = pm + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = el
dF:
	pp = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[26])))
	hw = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[28])))
	w8 = *(*int32)(unsafe.Add(a, uint32(hw)+12))
	em = m.Env.X_PyDict_GetItem_KnownHash(m, w7, hw, w8)
	a = m.M
	if em == 0 {
		goto dG
	}
	pq = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < pq {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = pq + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = em
dI:
	pt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pt {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = pt + 1
dJ:
	xc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xd = m.G28
	if xc == xd {
		goto dK
	}
	bY = c
	bq = 0
	en = -2147483648
	eo = hr
aa:
	py = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = py
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq
	dw = Fn2741(m, bY, eo, en)
	a = m.M
	if bq == py {
		goto ab
	}
	pz = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < pz {
		goto ab
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = pA
	if pA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ab:
	pB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < pB {
		goto ba
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = pC
	if pC != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ba:
	if dw == 0 {
		goto j
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xe = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	xf = m.G28
	if xe == xf {
		goto dL
	}
	br = 0
	ep = -2147483647
	eq = hr
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = br
	xg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bZ = Fn2741(m, xg, eq, ep)
	a = m.M
	if br == 0 {
		goto ad
	}
	pH = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < pH {
		goto ad
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = pI
	if pI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ad:
	pJ = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < pJ {
		goto bb
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = pK
	if pK != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bb:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pL = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < pL {
		goto bc
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = pM
	if pM != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
bc:
	pN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pN
	if bZ == pN {
		goto j
	}
	pO = m.Env.PyNumber_TrueDivide(m, bZ, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pO
	er = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if pO == 0 {
		goto dM
	}
	if 1073741823 < er {
		goto bd
	}
	pP = er + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = pP
	if pP != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bd:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	xh = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	xi = m.G28
	if xh == xi {
		goto dN
	}
	cK = 0
	dy = b0
	pU = -2147483647
	pV = hr
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cK
	xj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = xj
	xk = Fn2741(m, dy, pV, pU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = xk
	if cK == 0 {
		goto ae
	}
	pW = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < pW {
		goto ae
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = pX
	if pX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ae:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pY = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < pY {
		goto be
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = pZ
	if pZ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	p0 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < p0 {
		goto bf
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = p1
	if p1 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bf:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bf == 0 {
		goto k
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	xl = m.G26
	xm = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[24])))
	if p2 != xl {
		goto dP
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if hF&1 == 0 {
		goto dQ
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < p3 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = p3 + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cL
	p8 = cL
dS:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	p9 = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < p9 {
		goto bg
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = qa
	if qa != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
bg:
	qb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qb
	qc = Fn2852(m, be, p8, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qc
	if qc == qb {
		goto j
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qd = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < qd {
		goto bh
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = qe
	if qe != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	qf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < qf {
		goto bi
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = qg
	if qg != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bi:
	qh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qh
	if G == qh {
		goto af
	}
	qi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qi {
		goto af
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qj
	if qj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	if bX == 0 {
		goto ag
	}
	qk = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < qk {
		goto ag
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ql
	if ql != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ag:
	if H == 0 {
		goto ah
	}
	qm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < qm {
		goto ah
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = qn
	if qn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ah:
	hI = 0
	qo = Fn2923(m, cM, l1)
	a = m.M
	if hI <= qo {
		goto dT
	}
	P = o
	Q = 844
	R = c
	S = cM
	T = w
	U = hI
	goto c
bj:
	pg = 0
	P = pg
	Q = 854
	R = c
	S = fu
	T = pg
	U = g
	goto c
v:
	pf = 0
	rh = pf
	ri = 855
	rj = c
	rk = ek
	rl = pf
	rm = g
	rn = d
	goto c9
bk:
	hX = 0
	hY = 857
	hZ = c
	h0 = fF
	h1 = k
	h2 = g
	h3 = d
	h4 = e
	goto aU
bl:
	V = 0
	W = 862
	X = c
	Y = aq
	Z = dX
	aa = ap
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = E
	ah = a8
	ai = A
	aj = u
	ak = r
	al = p
	goto d
f:
	pc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < pc {
		goto bm
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = pd
	if pd != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bm:
	pe = 0
	I = aP
	J = pe
	B = b
	aw = bL
	K = aQ
	a5 = aR
	ax = c
	ay = aS
	az = pe
	aA = a4
	aB = aT
	aC = aU
	aD = aV
	aE = aW
	aF = aX
	aG = a0
	aH = aY
	aI = a3
	aJ = a2
	aK = a1
	aL = aZ
	goto h
dU:
	kx = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < kx {
		goto bn
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ky
	if ky != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bn:
	kz = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kz {
		goto bo
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = kA
	if kA != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bo:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	uI = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	uJ = m.G28
	if uI == uJ {
		goto dV
	}
	c8 = 0
	dS = b + 28
	dT = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c7
	uK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	uL = Fn2741(m, uK, dS, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uL
	Fn2728(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	kF = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < kF {
		goto bp
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = kG
	if kG != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bp:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+36))
	kH = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < kH {
		goto bq
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = kI
	if kI != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
bq:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fu
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if g != 0 {
		goto dW
	}
	au = 853
	av = fu
	goto e
br:
	C = 0
	aP = kt
	aQ = ku
	aR = kv
	aS = C
	N = kw
	aT = C
	aU = C
	aV = C
	aW = C
	aX = C
	aY = C
	aZ = C
	a0 = C
	a1 = C
	a2 = C
	a3 = C
	a4 = C
	goto f
aj:
	ff = 0
	cn = Fn2881(m, l1, l2, ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cn
	jZ = 831
	if cn == ff {
		au = jZ
		av = ff
		goto e
	}
	j0 = 0
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[29])))
	j1 = Fn2944(m, cn, ug)
	a = m.M
	if j1 < j0 {
		au = jZ
		av = j0
		goto e
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < j2 {
		goto bs
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = j3
	if j3 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bs:
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j4
	if j1 == j4 {
		goto dX
	}
	uh = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[18])))
	j5 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if j5 <= 1073741823 {
		goto dY
	}
	an = dO
	a6 = dO
bt:
	fg = 835
	j7 = 0
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[28])))
	a7 = Fn2740(m, um)
	a = m.M
	if a7 != 0 {
		goto dZ
	}
	P = an
	Q = fg
	R = c
	S = a6
	T = j7
	U = 0
	goto c
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	cm = m.Env.PyObject_VectorcallMethod(m, ud, b+24, int32(-2147483645), int32(0))
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jR {
		goto bu
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = jS
	if jS != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bu:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jT = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < jT {
		goto bv
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = jU
	if jU != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
bv:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fe
	if cm == fe {
		au = jP
		av = fe
		goto e
	}
	jV = Fn2882(m, l1, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jV
	if jV != 0 {
		goto d1
	}
	jW = 0
	kt = jW
	ku = jW
	kv = 829
	kw = cm
	goto br
ak:
	jQ = 0
	hQ = fa
	hR = fb
	hS = fc
	hT = jQ
	hU = jQ
	goto Z
bw:
	jM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jM {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jM + 1
d2:
	jN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t4 = m.G27
	t5 = m.G1
	if jN != t4 {
		goto d3
	}
	x2 = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	dD = x2
w:
	ub = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), dD))
	a = m.M
	dN = ub
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dN
	jP = 829
	if dN != 0 {
		goto d0
	}
	fa = l0
	fb = bL
	fc = jP
	goto ak
bx:
	bg = 0
	bh = 825
	bi = c
	goto i
by:
	jv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jv {
		goto bz
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jw
	if jw != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bz:
	tZ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	t0 = m.G28
	if tZ == t0 {
		goto d5
	}
	c4 = am
	jB = b + 28
	jC = 0
	jD = -2147483647
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jC
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t1
	jE = Fn2741(m, c4, jB, jD)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dM == 0 {
		goto al
	}
	jF = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jF {
		goto al
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = jG
	if jG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jH = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < jH {
		goto bA
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = jI
	if jI != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jJ {
		goto bB
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jK
	if jK != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bB:
	i = 0
	if jE != 0 {
		bt = b
		bu = i
		bv = c
		bw = i
		bx = i
		by = i
		bz = i
		bA = i
		bB = i
		bC = i
		bD = i
		bE = i
		bF = i
		bG = i
		bH = i
		bI = i
		bJ = i
		bK = jE
		goto n
	}
	I = i
	J = i
	B = b
	aw = i
	K = i
	a5 = eX
	ax = c
	ay = i
	az = i
	aA = i
	aB = i
	aC = i
	aD = i
	aE = i
	aF = i
	aG = i
	aH = i
	aI = i
	aJ = i
	aK = i
	aL = i
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	goto by
am:
	ju = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ju {
		s = cl
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = ju + 1
	s = cl
	goto a
x:
	tY = m.G12
	cl = tY
	goto am
bC:
	tX = m.G11
	if jt < 0 {
		cl = tX
		goto am
	}
	goto x
an:
	if c3 == 0 {
		goto x
	}
	if c1&2 != 0 {
		goto d7
	}
	js = c3
d8:
	jt = js
	goto bC
b:
	tW = m.G12
	s = tW
	goto a
bD:
	v = 0
	I = am
	J = n
	B = b
	aw = jr
	K = v
	a5 = eX
	ax = c
	ay = v
	az = v
	aA = v
	aB = v
	aC = v
	aD = v
	aE = v
	aF = v
	aG = v
	aH = v
	aI = v
	aJ = v
	aK = v
	aL = v
	goto h
g:
	jp = 0
	jq = m.Env.PyObject_RichCompare(m, n, l2, jp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jq
	if jq != 0 {
		goto by
	}
	jr = jp
	goto bD
d9:
	tU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	tV = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c3 = tU - tV
	goto an
du:
	jo = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tR = m.G27
	if jo != tR {
		goto ea
	}
	x0 = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	x1 = *(*float64)(unsafe.Add(a, uint32(cX)+8))
	if base.F64_gt(x0, x1) != 0 {
		goto bw
	}
	goto aj
a7:
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iT
	iU = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[26])))
	eP = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[31])))
	ta = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	cY = m.Env.X_PyDict_GetItem_KnownHash(m, s9, eP, ta)
	a = m.M
	if cY == iT {
		goto eb
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < iV {
		am = cY
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = iV + 1
	am = cY
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iY {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iY + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	te = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tf = m.G28
	if te == tf {
		goto ed
	}
	dJ = b + 28
	dK = -2147483648
ao:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i3
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cZ
	tg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	n = Fn2741(m, tg, dJ, dK)
	a = m.M
	if cZ == i3 {
		goto ap
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < i4 {
		goto ap
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = i5
	if i5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	i6 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < i6 {
		goto bF
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = i7
	if i7 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bF:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eW
	eX = 825
	if n == eW {
		fa = am
		fb = eW
		fc = eX
		goto ak
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	th = m.G27
	if c0 != th {
		goto ee
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ti = m.G27
	if i8 != ti {
		goto ef
	}
	xY = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	xZ = *(*float64)(unsafe.Add(a, uint32(n)+8))
	tj = m.G11
	if base.F64_lt(xZ, xY) == 0 {
		goto b
	}
	s = tj
	goto a
ds:
	s5 = m.G27
	if iQ == s5 {
		xX = *(*float64)(unsafe.Add(a, uint32(l1)+8))
		eO = base.F64_eq(xX, float64(1))
		goto a8
	}
	iR = 0
	s6 = m.Env.PyObject_RichCompare(m, l1, iP, int32(2))
	a = m.M
	iS = Fn2846(m, s6)
	a = m.M
	if iR <= iS {
		eO = iS
		goto a8
	}
	au = 824
	av = iR
	goto e
eb:
	iW = m.Env.PyErr_Occurred(m)
	a = m.M
	if iW == 0 {
		goto eg
	}
	tb = m.G15
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	td = m.Env.PyErr_GivenExceptionMatches(m, iW, tc)
	a = m.M
	if td == 0 {
		goto bx
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eg:
	iX = Fn2758(m, eP)
	a = m.M
	if iX == 0 {
		goto bx
	}
	am = iX
	goto bE
ed:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < iZ {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = iZ + 1
eh:
	i0 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < i0 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = i0 + 1
ei:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eR
	eT = 1
	eU = b + 24
	i1 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < i1 {
		dJ = eU
		dK = eT
		goto ao
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = i2
	if i2 != 0 {
		dJ = eU
		dK = eT
		goto ao
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	dJ = eU
	dK = eT
	goto ao
ee:
	tq = m.G26
	if c0 != tq {
		goto ej
	}
	if n == l2 {
		goto b
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tr = m.G26
	if ja != tr {
		goto ek
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c1 != eZ {
		goto el
	}
	c2 = int32(uint32(c1) >> 3)
em:
	if c2 == 0 {
		goto x
	}
	if c2 == 1 {
		goto d9
	}
	jg = c2<<2 + 8
	e1 = l2 + jg
	e2 = n + jg
	e3 = c2
en:
	tt = *(*int32)(unsafe.Add(a, uint32(e2)))
	tu = *(*int32)(unsafe.Add(a, uint32(e1)))
	e4 = tt - tu
	if uint32(e3) < 2 {
		c3 = e4
		goto an
	}
	jh = -4
	if e4 == 0 {
		e1 = e1 + jh
		e2 = e2 + jh
		e3 = e3 + -1
		goto en
	}
	c3 = e4
	goto an
ef:
	tk = m.G26
	if i8 != tk {
		goto g
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(n)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 15 < uint32(eY) {
		goto eo
	}
	tl = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	tm = m.G11
	if base.F64_lt(cQ, base.F64_convert_i32_s(tl*(1-eY&3))) == 0 {
		goto b
	}
	s = tm
	goto a
eo:
	if uint64(base.I64_reinterpret_f64(cQ)<<1) < 18437736874454810624 {
		goto ep
	}
	tn = m.G11
	if base.F64_lt(cQ, float64(0)) == 0 {
		goto b
	}
	s = tn
	goto a
ep:
	i9 = eY & 3
	if base.F64_ge(cQ, float64(0)) == 0 {
		goto eq
	}
	if 1 < uint32(i9) {
		goto b
	}
	to = m.G11
	if base.F64_lt(cQ, float64(1.073741824e+09)) == 0 {
		goto g
	}
	s = to
	goto a
eq:
	tp = m.G11
	if i9 == 0 {
		s = tp
		goto a
	}
	if base.F64_gt(cQ, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
ej:
	tB = m.G10
	if c0 != tB {
		goto er
	}
	if n == l2 {
		goto b
	}
	tC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tD = m.G10
	if tC != tD {
		goto g
	}
	jj = m.Env.PyUnicode_Compare(m, n, l2)
	a = m.M
	if jj != -1 {
		goto bG
	}
	tE = m.Env.PyErr_Occurred(m)
	a = m.M
	if tE == 0 {
		goto bG
	}
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jk
	jr = jk
	goto bD
ek:
	tv = m.G27
	if ja != tv {
		goto g
	}
	cR = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 15 < uint32(e5) {
		goto es
	}
	tw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	tx = m.G11
	if base.F64_gt(cR, base.F64_convert_i32_s(tw*(1-e5&3))) != 0 {
		s = tx
		goto a
	}
	goto b
el:
	ts = m.G11
	jb = 3
	e0 = c1 & jb
	jc = eZ & jb
	if uint32(jc) < uint32(e0) {
		cl = ts
		goto am
	}
	if uint32(e0) < uint32(jc) {
		goto x
	}
	jd = 3
	je = int32(uint32(c1) >> (uint(jd) % 32))
	jf = (je - int32(uint32(eZ)>>(uint(jd)%32))) * (1 - e0)
	if jf != 0 {
		jt = jf
		goto bC
	}
	c2 = je
	goto em
es:
	if uint64(base.I64_reinterpret_f64(cR)<<1) < 18437736874454810624 {
		goto et
	}
	ty = m.G11
	if base.F64_gt(cR, float64(0)) == 0 {
		goto b
	}
	s = ty
	goto a
et:
	ji = e5 & 3
	if base.F64_ge(cR, float64(0)) == 0 {
		goto eu
	}
	tz = m.G11
	if 1 < uint32(ji) {
		s = tz
		goto a
	}
	if base.F64_lt(cR, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto g
eu:
	if ji == 0 {
		goto b
	}
	tA = m.G11
	if base.F64_gt(cR, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	s = tA
	goto a
er:
	tH = m.G32
	if c0 != tH {
		goto ev
	}
	if n == l2 {
		goto b
	}
	jm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tI = m.G32
	if jm != tI {
		goto ew
	}
	tJ = Fn2951(m, n, l2)
	a = m.M
	s = tJ
	goto a
bG:
	tF = m.G12
	tG = m.G11
	if jj < 0 {
		goto ex
	}
	jl = tF
ey:
	s = jl
	goto a
ex:
	jl = tG
	goto ey
ev:
	tM = m.G41
	if c0 != tM {
		goto g
	}
	if n == l2 {
		goto b
	}
	jn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tN = m.G41
	if jn != tN {
		goto ez
	}
	tO = Fn2953(m, n, l2)
	a = m.M
	s = tO
	goto a
ew:
	tK = m.G41
	if jm != tK {
		goto g
	}
	tL = Fn2952(m, n, l2)
	a = m.M
	s = tL
	goto a
ez:
	tP = m.G32
	if jn != tP {
		goto g
	}
	tQ = Fn2954(m, n, l2)
	a = m.M
	s = tQ
	goto a
ea:
	tS = m.G26
	if jo != tS {
		goto dv
	}
	if l2 == cX {
		goto aj
	}
	tT = Fn2924(m, l2, cX)
	a = m.M
	e8 = tT
	goto dw
d7:
	js = 0 - c3
	goto d8
d5:
	dL = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dL
	e6 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < jx {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = jx + 1
eA:
	jy = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < jy {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = jy + 1
eB:
	jz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jz {
		goto bH
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jA
	if jA != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bH:
	c4 = e6
	jB = b + 24
	jC = dL
	jD = 2
	goto d6
dx:
	if e8 == 0 {
		goto aj
	}
	goto bw
d3:
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[22])))
	t7 = m.G26
	if jN != t7 {
		goto eC
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e9&1 != 0 {
		dD = float64(0)
		goto w
	}
	if 15 < uint32(e9) {
		goto eD
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dD = base.F64_convert_i32_s(t8 * (1 - e9&2))
	goto w
eC:
	ua = m.Env.PyNumber_Subtract(m, t6, l2)
	a = m.M
	dN = ua
	goto d4
eD:
	r8 = m.Env.PyLong_AsDouble(m, l2)
	a = m.M
	if base.F64_ne(r8, float64(-1)) != 0 {
		dD = r8
		goto w
	}
	t9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if t9 == 0 {
		dD = float64(-1)
		goto w
	}
	jO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jO
	fa = l0
	fb = jO
	fc = 829
	goto ak
d1:
	jX = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jX {
		goto bI
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jY
	if jY != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bI:
	ue = *(*int32)(unsafe.Add(a, uint32(b)+36))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	bt = b
	bu = t
	bv = c
	bw = t
	bx = t
	by = t
	bz = t
	bA = t
	bB = t
	bC = t
	bD = t
	bE = t
	bF = t
	bG = t
	bH = t
	bI = t
	bJ = t
	bK = ue
	goto n
dX:
	uw = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[32])))
	if ux == 0 {
		goto bJ
	}
	fk = 0
	cp = Fn2881(m, l1, l2, fk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cp
	dP = 850
	if cp == fk {
		au = dP
		av = fk
		goto e
	}
	kl = 0
	uy = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[29])))
	km = Fn2945(m, cp, uz)
	a = m.M
	if km < kl {
		au = dP
		av = kl
		goto e
	}
	kn = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kn {
		goto bK
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ko
	if ko != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bK:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fl
	if km == fl {
		goto eE
	}
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[25])))
	kp = Fn2920(m, l2, uB)
	a = m.M
	if kp < 0 {
		au = dP
		av = fl
		goto e
	}
	if kp != 0 {
		goto bJ
	}
eE:
	dQ = 0
	uC = m.G50
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	Fn2788(m, uD, dQ, dQ, dQ)
	a = m.M
	bg = dQ
	bh = dP
	bi = c
	goto i
dY:
	*(*int32)(unsafe.Add(a, uint32(dO))) = j5 + 1
	ui = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[18])))
	j6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if !(j6 <= 1073741823) {
		an = c5
		a6 = c5
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = j6 + 1
	uj = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[18])))
	an = c5
	a6 = uk
	goto bt
dZ:
	un = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[22])))
	co = Fn2929(m, uo, l2, float64(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = co
	if co == 0 {
		hQ = a7
		hR = an
		hS = fg
		hT = a6
		hU = j7
		goto Z
	}
	up = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	uq = m.G28
	if up == uq {
		goto eF
	}
	c6 = a7
	fj = 0
	kc = b + 28
	kd = -2147483647
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = co
	ur = Fn2741(m, c6, kc, kd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ur
	Fn2728(m, fj)
	a = m.M
	ke = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ke {
		goto bL
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = kf
	if kf != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bL:
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kh {
		goto bM
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = ki
	if ki != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bM:
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if w != 0 {
		goto eH
	}
	P = an
	Q = fg
	R = c
	S = a6
	T = 0
	U = kg
	goto c
eF:
	fh = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	j8 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < j8 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = j8 + 1
eI:
	j9 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < j9 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = j9 + 1
eJ:
	ka = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ka {
		goto bN
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kb
	if kb != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bN:
	c6 = fh
	fj = fi
	kc = b + 24
	kd = 2
	goto eG
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	us = m.G11
	if w == us {
		goto bO
	}
	ut = m.G12
	if w == ut {
		goto bO
	}
	uu = m.G5
	if w != uu {
		goto eK
	}
bO:
	uv = m.G11
	ph = base.B2i32(w == uv)
	goto a9
eK:
	kj = 0
	kk = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if kj <= kk {
		ph = kk
		goto a9
	}
	P = an
	Q = 836
	R = c
	S = a6
	T = w
	U = kj
	goto c
bJ:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fm
	uE = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[33])))
	kq = Fn2740(m, uF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kq
	fn = 853
	if kq == fm {
		au = fn
		av = fm
		goto e
	}
	dR = 0
	bM = Fn2881(m, l1, l2, dR)
	a = m.M
	if bM == dR {
		au = fn
		av = dR
		goto e
	}
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[22])))
	cq = Fn2929(m, uH, l2, float64(1))
	a = m.M
	if cq == 0 {
		kr = 0
		hQ = bM
		hR = kr
		hS = fn
		hT = dR
		hU = kr
		goto Z
	}
	ks = 0
	c7 = Fn2881(m, bM, cq, ks)
	a = m.M
	if c7 != 0 {
		goto dU
	}
	kt = bM
	ku = ks
	kv = 853
	kw = cq
	goto br
dV:
	cr = *(*int32)(unsafe.Add(a, uint32(fo)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cr
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+8))
	kB = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < kB {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = kB + 1
eL:
	kC = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < kC {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = kC + 1
eM:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fp
	fr = 2
	fs = b + 24
	kD = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < kD {
		c8 = cr
		dS = fs
		dT = fr
		goto ai
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = kE
	if kE != 0 {
		c8 = cr
		dS = fs
		dT = fr
		goto ai
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
	c8 = cr
	dS = fs
	dT = fr
	goto ai
dW:
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[34])))
	fv = Fn2937(m, uN, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fv
	if fv == 0 {
		goto bj
	}
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[35])))
	kJ = Fn2743(m, uP, fv, float64(1.15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kJ
	if kJ == 0 {
		goto bj
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kK = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < kK {
		goto bP
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = kL
	if kL != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
bP:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c9
	d = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c9
	uQ = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[36])))
	fx = Fn2937(m, uR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fx
	if fx == c9 {
		ek = c9
		goto v
	}
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[37])))
	kM = Fn2743(m, uT, fx, float64(-0.0873))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kM
	if kM == 0 {
		ek = c9
		goto v
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+36))
	kN = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < kN {
		goto bQ
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = kO
	if kO != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
bQ:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fz
	uU = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[38])))
	fA = Fn2937(m, uV, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fA
	if fA == fz {
		ek = fz
		goto v
	}
	fB = 0
	uW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e = Fn2852(m, uW, fA, fB)
	a = m.M
	if e == fB {
		ek = fB
		goto v
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kP = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < kP {
		goto bR
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = kQ
	if kQ != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
bR:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	kR = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < kR {
		goto bS
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = kS
	if kS != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
bS:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kT
	kU = 856
	cs = Fn2881(m, l1, l2, kT)
	a = m.M
	if cs == 0 {
		kV = 0
		hX = kV
		hY = kU
		hZ = c
		h0 = fD
		h1 = kV
		h2 = g
		h3 = d
		h4 = e
		goto aU
	}
	uX = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[25])))
	kW = Fn2919(m, cs, uY, float64(0.5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kW
	if kW == 0 {
		D = 0
		I = D
		J = D
		B = b
		aw = D
		K = cs
		a5 = kU
		ax = c
		ay = D
		az = fD
		aA = D
		aB = D
		aC = g
		aD = d
		aE = e
		aF = D
		aG = D
		aH = D
		aI = D
		aJ = D
		aK = D
		aL = D
		goto h
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kX {
		goto bT
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kY
	if kY != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bT:
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fF
	uZ = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[39])))
	fG = Fn2941(m, u0, d, float64(4.2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fG
	if fG == fF {
		goto bk
	}
	u1 = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[40])))
	l = Fn2929(m, u2, fG, float64(0.92))
	a = m.M
	if l == 0 {
		goto bk
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	kZ = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < kZ {
		goto bU
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = k0
	if k0 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
bU:
	ao = b + 28
	bk = 0
	k1 = bk
	a8 = bk
	k2 = bk
	r = bk
	u = bk
	A = bk
	k3 = bk
	p = bk
	k4 = 1
eN:
	k5 = k1
	k6 = k2
	k7 = k3
eO:
	bN = k5
	ap = k7
	E = k6
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k8 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k8 + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	u3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u4 = m.G28
	if u3 == u4 {
		goto eQ
	}
	dU = -2147483648
	dV = ao
aq:
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ld
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u5
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aq = Fn2741(m, u6, dV, dU)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dW == ld {
		goto ar
	}
	le = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < le {
		goto ar
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = lf
	if lf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lg = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < lg {
		goto bW
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = lh
	if lh != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
bW:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dX
	if aq != 0 {
		goto eR
	}
	fZ = 861
	f0 = bN
	f1 = dX
bX:
	V = 0
	W = fZ
	X = c
	Y = f0
	Z = f1
	aa = ap
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = E
	ah = a8
	ai = A
	aj = u
	ak = r
	al = p
	goto d
eS:
	Fn2851(m, de, bQ, bP, bR)
	a = m.M
	V = 0
	W = 865
	X = c
	Y = h
	Z = dc
	aa = j
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = E
	ah = a8
	ai = A
	aj = u
	ak = r
	al = p
	goto d
l:
	Fn2728(m, bp)
	a = m.M
	wS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2728(m, wS)
	a = m.M
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ej
	wT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2728(m, wT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ej
	wU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2728(m, wU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ej
	wV = m.G51
	wW = *(*int32)(unsafe.Add(a, uint32(wV)))
	wX = Fn2857(m, de, wW)
	a = m.M
	if wX == ej {
		goto eS
	}
	o6 = m.G1
	Fn2755(m, o6+43888, 865, o6+1948)
	a = m.M
	Fn2850(m, de, b+36, b+40, b+44)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	o7 = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < o7 {
		goto bY
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = o8
	if o8 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	hq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	o9 = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < o9 {
		goto bZ
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = pa
	if pa != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
bZ:
	pb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pb
	wY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2728(m, wY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pb
	Fn2851(m, de, bQ, bP, bR)
	a = m.M
	k5 = h
	k6 = E
	k7 = j
	goto eO
as:
	V = 0
	W = hn
	X = c
	Y = h
	Z = ho
	aa = j
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = f
	ah = a8
	ai = A
	aj = u
	ak = r
	al = p
	goto d
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	mm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mm {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mm + 1
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	vR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vS = m.G28
	if vR == vS {
		goto eV
	}
	d4 = -2147483648
	d5 = ao
at:
	mr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ms
	vT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = Fn2741(m, vT, d5, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	Fn2728(m, ms)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mr
	gp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	mt = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < mt {
		goto b0
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = mu
	if mu != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
b0:
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mv
	if q != 0 {
		goto eW
	}
	hn = 871
	ho = mv
	goto as
eQ:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k9 = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < k9 {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = k9 + 1
eX:
	la = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < la {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = la + 1
eY:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fJ
	fL = 1
	fM = b + 24
	lb = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < lb {
		dU = fL
		dV = fM
		goto aq
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = lc
	if lc != 0 {
		dU = fL
		dV = fM
		goto aq
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
	dU = fL
	dV = fM
	goto aq
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f3
	if f3 != 0 {
		goto eZ
	}
	f4 = 0
	I = f4
	J = f4
	B = b
	aw = f4
	K = L
	a5 = fY
	ax = c
	ay = h
	az = dc
	aA = ap
	aB = k
	aC = g
	aD = d
	aE = e
	aF = l
	aG = E
	aH = a8
	aI = A
	aJ = u
	aK = r
	aL = p
	goto h
q:
	vu = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(0.5), dF))
	a = m.M
	f3 = vu
	goto b1
e0:
	vp = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[25])))
	vq = m.G26
	if lz != vq {
		goto e1
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if f2&1 == 0 {
		goto e2
	}
	dF = float64(0)
	goto q
eR:
	if bN == 0 {
		goto au
	}
	li = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < li {
		goto au
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = lj
	if lj != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
au:
	lk = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	u7 = m.G27
	u8 = m.G1
	if lk != u7 {
		goto e3
	}
	x3 = *(*float64)(unsafe.Add(a, uint32(aq)+8))
	dE = x3
y:
	ve = m.Env.PyFloat_FromDouble(m, base.F64_add(dE, float64(-0.5)))
	a = m.M
	h = ve
e4:
	if h == 0 {
		goto bl
	}
	ll = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ll {
		goto b2
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lm
	if lm != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
b2:
	ln = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ln
	lo = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[26])))
	fP = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[41])))
	vg = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	da = m.Env.X_PyDict_GetItem_KnownHash(m, vf, fP, vg)
	a = m.M
	if da == ln {
		goto e5
	}
	lp = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < lp {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = lp + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = da
	dY = da
e7:
	vk = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	vl = m.G28
	if vk != vl {
		dZ = -2147483647
		d0 = ao
		goto av
	}
	fS = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < lr {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = lr + 1
e8:
	ls = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < ls {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = ls + 1
e9:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fT
	fV = 2
	fW = b + 24
	lt = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < lt {
		dZ = fV
		d0 = fW
		goto av
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = lu
	if lu != 0 {
		dZ = fV
		d0 = fW
		goto av
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
	dZ = fV
	d0 = fW
av:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	db = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = db
	vm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	L = Fn2741(m, vm, d0, dZ)
	a = m.M
	if db == 0 {
		goto aw
	}
	lv = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < lv {
		goto aw
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = lw
	if lw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	lx = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < lx {
		goto b3
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = ly
	if ly != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
b3:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dc
	fY = 863
	if L == dc {
		fZ = fY
		f0 = h
		f1 = dc
		goto bX
	}
	lz = *(*int32)(unsafe.Add(a, uint32(L)+4))
	vn = m.G27
	vo = m.G1
	if lz != vn {
		goto e0
	}
	x4 = *(*float64)(unsafe.Add(a, uint32(L)+8))
	dF = x4
	goto q
e3:
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[25])))
	va = m.G26
	if lk != va {
		goto fa
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if fO&1 == 0 {
		goto fb
	}
	dE = float64(0)
	goto y
fc:
	dE = float64(-1)
	goto y
fa:
	vd = m.Env.PyNumber_InPlaceSubtract(m, aq, u9)
	a = m.M
	h = vd
	goto e4
fb:
	if !(15 < uint32(fO)) {
		vb = *(*int32)(unsafe.Add(a, uint32(aq)+12))
		dE = base.F64_convert_i32_s(vb * (1 - fO&2))
		goto y
	}
	r9 = m.Env.PyLong_AsDouble(m, aq)
	a = m.M
	if base.F64_ne(r9, float64(-1)) != 0 {
		dE = r9
		goto y
	}
	vc = m.Env.PyErr_Occurred(m)
	a = m.M
	if vc == 0 {
		goto fc
	}
	goto bl
e5:
	lq = m.Env.PyErr_Occurred(m)
	a = m.M
	if lq == 0 {
		goto b4
	}
	vh = m.G15
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	vj = m.Env.PyErr_GivenExceptionMatches(m, lq, vi)
	a = m.M
	if vj != 0 {
		goto fd
	}
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fQ
	V = fQ
	W = 863
	X = c
	Y = h
	Z = fQ
	aa = ap
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = E
	ah = a8
	ai = A
	aj = u
	ak = r
	al = p
	goto d
b4:
	fR = Fn2758(m, fP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fR
	if fR != 0 {
		dY = fR
		goto e7
	}
	fZ = 863
	f0 = h
	f1 = dX
	goto bX
fd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b4
e1:
	vt = m.Env.PyNumber_Subtract(m, vp, L)
	a = m.M
	f3 = vt
	goto b1
e2:
	if !(15 < uint32(f2)) {
		vr = *(*int32)(unsafe.Add(a, uint32(L)+12))
		dF = base.F64_convert_i32_s(vr * (1 - f2&2))
		goto q
	}
	sa = m.Env.PyLong_AsDouble(m, L)
	a = m.M
	if base.F64_ne(sa, float64(-1)) != 0 {
		dF = sa
		goto q
	}
	vs = m.Env.PyErr_Occurred(m)
	a = m.M
	if vs == 0 {
		dF = float64(-1)
		goto q
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dd
	I = dd
	J = dd
	B = b
	aw = dd
	K = L
	a5 = fY
	ax = c
	ay = h
	az = dd
	aA = ap
	aB = k
	aC = g
	aD = d
	aE = e
	aF = l
	aG = E
	aH = a8
	aI = A
	aJ = u
	aK = r
	aL = p
	goto h
eZ:
	lA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lA {
		goto b5
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lB
	if lB != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
b5:
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ap == 0 {
		goto ax
	}
	lC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lC {
		goto ax
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lD
	if lD != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	de = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	vv = *(*int32)(unsafe.Add(a, uint32(de)+92))
	f5 = vv
fe:
	bO = *(*int32)(unsafe.Add(a, uint32(f5)))
	if bO == 0 {
		goto ff
	}
	vw = m.G5
	if bO != vw {
		goto fg
	}
ff:
	lE = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	if lE != 0 {
		f5 = lE
		goto fe
	}
	f6 = 0
	bP = f6
	bQ = f6
	bR = f6
fh:
	lH = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[26])))
	f8 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[27])))
	vz = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	d1 = m.Env.X_PyDict_GetItem_KnownHash(m, vy, f8, vz)
	a = m.M
	if d1 == 0 {
		goto fi
	}
	lI = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < lI {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = lI + 1
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d1
fk:
	vD = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[42])))
	vE = m.G5
	if f9 == vE {
		goto fl
	}
	vF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	vG = m.G27
	if vF != vG {
		goto fm
	}
	x5 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	x6 = *(*float64)(unsafe.Add(a, uint32(f9)+8))
	vH = m.Env.PyFloat_FromDouble(m, base.F64_mul(x5, x6))
	a = m.M
	bl = vH
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	ga = 0
	if bl == ga {
		bp = ga
		goto l
	}
	ct = m.Env.PyNumber_TrueDivide(m, bl, j)
	a = m.M
	if ct == 0 {
		bp = ga
		goto l
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lN {
		goto b7
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lO
	if lO != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
b7:
	cu = Fn2852(m, ct, d, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cu
	if cu != 0 {
		goto fn
	}
	bp = ct
	goto l
fg:
	lF = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < lF {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = lF + 1
fo:
	f7 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < lG {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = lG + 1
fp:
	vx = m.Env.PyException_GetTraceback(m, bO)
	a = m.M
	bP = bO
	bQ = f7
	bR = vx
	goto fh
fi:
	lJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lJ == 0 {
		goto b8
	}
	vA = m.G15
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	vC = m.Env.PyErr_GivenExceptionMatches(m, lJ, vB)
	a = m.M
	if vC != 0 {
		goto fq
	}
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lK
	bp = lK
	goto l
b8:
	lL = Fn2758(m, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lL
	lM = 0
	if lL == lM {
		bp = lM
		goto l
	}
	goto fk
fq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b8
fl:
	vJ = m.G5
	vK = m.Env.PyNumber_Multiply(m, vJ, e)
	a = m.M
	bl = vK
	goto b6
fm:
	vI = Fn2883(m, f9, e, 0)
	a = m.M
	bl = vI
	goto b6
fn:
	lP = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < lP {
		goto b9
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = lQ
	if lQ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
b9:
	gb = 0
	cv = Fn2881(m, cu, h, gb)
	a = m.M
	if cv == gb {
		bp = gb
		goto l
	}
	lR = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lR {
		goto ca
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lS
	if lS != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ca:
	cw = Fn2852(m, cv, k, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cw
	if cw == 0 {
		bp = cv
		goto l
	}
	lT = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lT {
		goto cb
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = lU
	if lU != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
cb:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	vL = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	vM = m.G28
	if vL == vM {
		goto fr
	}
	bm = 0
	d2 = -2147483647
	d3 = ao
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bm
	vN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	vO = Fn2741(m, vN, d3, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = vO
	if bm == 0 {
		goto az
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lZ {
		goto az
	}
	l3 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = l3
	if l3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
az:
	l4 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < l4 {
		goto cc
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = l5
	if l5 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	gh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l6 = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < l6 {
		goto cd
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = l7
	if l7 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
cd:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gi
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if f == gi {
		bp = gi
		goto l
	}
	if E == 0 {
		goto aA
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < l8 {
		goto aA
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = l9
	if l9 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aA:
	ma = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ma
	if bQ == ma {
		goto aB
	}
	mb = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < mb {
		goto aB
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = mc
	if mc != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aB:
	if bP == 0 {
		goto aC
	}
	md = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < md {
		goto aC
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = me
	if me != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aC:
	if bR == 0 {
		goto aD
	}
	mf = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < mf {
		goto aD
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = mg
	if mg != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aD:
	mh = 0
	mi = 869
	vP = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[18])))
	mj = Fn2888(m, f, vQ)
	a = m.M
	if mj < mh {
		hn = mi
		ho = mh
		goto as
	}
	if mj != 0 {
		bN = h
		ap = j
		E = f
		goto bV
	}
	mk = 0
	ml = Fn2923(m, f, l1)
	a = m.M
	if ml < mk {
		hn = mi
		ho = mk
		goto as
	}
	if ml != 0 {
		bN = h
		ap = j
		E = f
		goto bV
	}
	goto eT
fr:
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	df = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	lV = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < lV {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = lV + 1
fs:
	lW = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < lW {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = lW + 1
ft:
	ge = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gd
	gf = 2
	gg = b + 24
	lX = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < lX {
		bm = df
		d2 = gf
		d3 = gg
		goto ay
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = lY
	if lY != 0 {
		bm = df
		d2 = gf
		d3 = gg
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
	bm = df
	d2 = gf
	d3 = gg
	goto ay
eV:
	gj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mn = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < mn {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = mn + 1
fu:
	mo = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < mo {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = mo + 1
fv:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gk
	gm = 1
	gn = b + 24
	mp = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < mp {
		d4 = gm
		d5 = gn
		goto at
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = mq
	if mq != 0 {
		d4 = gm
		d5 = gn
		goto at
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
	d4 = gm
	d5 = gn
	goto at
eW:
	Fn2728(m, a8)
	a = m.M
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dg
	mw = 875
	vU = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[43])))
	mx = Fn2945(m, j, vV)
	a = m.M
	if mx < dg {
		eh = mw
		ei = dg
		goto z
	}
	if mx == 0 {
		goto ce
	}
	my = 0
	mz = Fn2931(m, q, l)
	a = m.M
	if my <= mz {
		goto fw
	}
	mA = 0
	h5 = my
	h6 = b
	h7 = mA
	h8 = mw
	h9 = c
	ia = h
	ib = mA
	ic = j
	id = k
	ie = g
	ig = d
	ih = e
	ii = l
	ij = f
	ik = q
	il = A
	im = u
	in = r
	io = p
	goto aV
z:
	V = 0
	W = eh
	X = c
	Y = h
	Z = ei
	aa = j
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = f
	ah = q
	ai = A
	aj = u
	ak = r
	al = p
	goto d
cf:
	bt = b
	bu = 0
	bv = c
	bw = h
	bx = 0
	by = j
	bz = k
	bA = g
	bB = d
	bC = e
	bD = l
	bE = f
	bF = q
	bG = A
	bH = u
	bI = r
	bJ = p
	bK = f
	goto n
ce:
	if k4&1 == 0 {
		goto fx
	}
	vW = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[44])))
	cx = Fn2941(m, vX, d, float64(5.1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cx
	gq = 879
	if cx == 0 {
		eh = gq
		ei = dg
		goto z
	}
	vY = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[45])))
	mC = Fn2743(m, vZ, cx, float64(2.83))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mC
	if mC == 0 {
		eh = gq
		ei = dg
		goto z
	}
	mD = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < mD {
		goto cg
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = mE
	if mE != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cg:
	gr = 0
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aM = Fn2881(m, v0, g, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM
	if aM == gr {
		eh = gq
		ei = gr
		goto z
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b)+36))
	mF = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < mF {
		goto ch
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = mG
	if mG != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
ch:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS
	Fn2728(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bS
	v1 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[46])))
	mH = Fn2740(m, v2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mH
	mI = 880
	if mH == bS {
		hm = bS
		goto aE
	}
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[22])))
	cy = Fn2929(m, v4, l2, float64(1))
	a = m.M
	if cy == 0 {
		hm = bS
		goto aE
	}
	dh = m.Env.PyNumber_TrueDivide(m, l2, cy)
	a = m.M
	if dh != 0 {
		goto fy
	}
	gt = 0
	I = gt
	J = gt
	B = b
	aw = gt
	K = cy
	a5 = mI
	ax = c
	ay = h
	az = bS
	aA = j
	aB = k
	aC = g
	aD = d
	aE = e
	aF = l
	aG = f
	aH = q
	aI = aM
	aJ = u
	aK = r
	aL = p
	goto h
fw:
	if mz == 0 {
		goto ce
	}
	mB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mB {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = mB + 1
	goto cf
aE:
	V = 0
	W = mI
	X = c
	Y = h
	Z = hm
	aa = j
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = f
	ah = q
	ai = aM
	aj = u
	ak = r
	al = p
	goto d
ci:
	V = o3
	W = o4
	X = c
	Y = h
	Z = o5
	aa = j
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = f
	ah = q
	ai = aM
	aj = bn
	ak = r
	al = p
	goto d
cj:
	aP = 0
	aQ = o2
	aR = 881
	aS = h
	N = a9
	aT = k
	aU = g
	aV = d
	aW = e
	aX = l
	aY = q
	aZ = p
	a0 = f
	a1 = r
	a2 = bn
	a3 = aM
	a4 = j
	goto f
ck:
	V = oZ
	W = o0
	X = c
	Y = h
	Z = o1
	aa = j
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = f
	ah = q
	ai = aM
	aj = bn
	ak = bo
	al = p
	goto d
cl:
	oZ = 0
	o0 = gL
	o1 = oY
	goto ck
cm:
	hl = 0
	I = hl
	J = hl
	B = b
	aw = hl
	K = oV
	a5 = oW
	ax = c
	ay = h
	az = oX
	aA = j
	aB = k
	aC = g
	aD = d
	aE = e
	aF = l
	aG = f
	aH = q
	aI = aM
	aJ = bn
	aK = bo
	aL = p
	goto h
cn:
	oU = 0
	oZ = oU
	o0 = oT
	o1 = oU
	goto ck
co:
	oS = 0
	aP = oS
	aQ = oS
	aR = 888
	aS = h
	N = oR
	aT = k
	aU = g
	aV = d
	aW = e
	aX = l
	aY = q
	aZ = z
	a0 = f
	a1 = x
	a2 = y
	a3 = F
	a4 = j
	goto f
cp:
	oQ = 0
	I = oQ
	J = oQ
	B = b
	aw = oM
	K = oN
	a5 = oO
	ax = c
	ay = h
	az = oP
	aA = j
	aB = k
	aC = g
	aD = d
	aE = e
	aF = l
	aG = f
	aH = q
	aI = F
	aJ = y
	aK = x
	aL = z
	goto h
aF:
	*(*int32)(unsafe.Add(a, uint32(b))) = hg
	wO = m.G1
	wP = m.G42
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	wR = m.Env.PyErr_Format(m, wQ, wO+6390, b)
	a = m.M
	aP = 0
	aQ = hh
	aR = 889
	aS = h
	N = as
	aT = k
	aU = g
	aV = d
	aW = e
	aX = l
	aY = ar
	aZ = hi
	a0 = f
	a1 = hj
	a2 = hk
	a3 = F
	a4 = j
	goto f
aG:
	aP = cF
	aQ = hf
	aR = do
	aS = h
	N = as
	aT = k
	aU = g
	aV = d
	aW = e
	aX = l
	aY = ar
	aZ = z
	a0 = f
	a1 = x
	a2 = y
	a3 = F
	a4 = j
	goto f
aH:
	hf = 0
	goto aG
r:
	aP = 0
	aQ = ds
	aR = do
	aS = h
	N = as
	aT = k
	aU = g
	aV = d
	aW = e
	aX = l
	aY = ar
	aZ = z
	a0 = f
	a1 = x
	a2 = y
	a3 = F
	a4 = j
	goto f
cq:
	bt = b
	bu = 0
	bv = c
	bw = h
	bx = 0
	by = j
	bz = k
	bA = g
	bB = d
	bC = e
	bD = l
	bE = f
	bF = ar
	bG = F
	bH = y
	bI = x
	bJ = z
	bK = f
	goto n
fz:
	oL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = oL + 62204
	wL = m.G42
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	wN = m.Env.PyErr_Format(m, wM, oL+6390, b+16)
	a = m.M
	he = 0
	V = he
	W = 888
	X = c
	Y = h
	Z = he
	aa = j
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = f
	ah = q
	ai = he
	aj = u
	ak = r
	al = p
	goto d
cr:
	nz = 0
	cB = Fn2881(m, j, j, nz)
	a = m.M
	if cB != 0 {
		goto fA
	}
	nY = 0
	nZ = 888
	n0 = nz
	n1 = q
fB:
	V = nY
	W = nZ
	X = c
	Y = h
	Z = n0
	aa = j
	ab = k
	ac = g
	ad = d
	ae = e
	af = l
	ag = f
	ah = n1
	ai = F
	aj = y
	ak = x
	al = z
	goto d
fx:
	if A == 0 {
		goto fz
	}
	x = r
	y = u
	F = A
	z = p
	goto cr
fy:
	mJ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < mJ {
		goto cs
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = mK
	if mK != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cs:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v5 = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	v6 = m.G28
	if v5 != v6 {
		d6 = -2147483647
		d7 = ao
		goto aI
	}
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(gu)+8))
	mL = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < mL {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = mL + 1
fC:
	mM = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < mM {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = mM + 1
fD:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gw
	gy = 2
	gz = b + 24
	mN = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < mN {
		d6 = gy
		d7 = gz
		goto aI
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = mO
	if mO != 0 {
		d6 = gy
		d7 = gz
		goto aI
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
	d6 = gy
	d7 = gz
aI:
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dh
	v8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bn = Fn2741(m, v8, d7, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bn
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2728(m, v9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	mP = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < mP {
		goto ct
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = mQ
	if mQ != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
ct:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mR = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < mR {
		goto cu
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = mS
	if mS != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
cu:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gB
	if bn == gB {
		hm = gB
		goto aE
	}
	Fn2728(m, u)
	a = m.M
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gC
	wa = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[27])))
	a9 = Fn2740(m, wb)
	a = m.M
	if a9 == 0 {
		o3 = 0
		o4 = 881
		o5 = gC
		goto ci
	}
	gD = 0
	wc = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[24])))
	gE = Fn2892(m, l1, wd, 1, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gE
	if gE == gD {
		o2 = gD
		goto cj
	}
	gF = 0
	di = Fn2881(m, gE, l2, gF)
	a = m.M
	if di == gF {
		o2 = gF
		goto cj
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	mT = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < mT {
		goto cv
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = mU
	if mU != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	we = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	wf = m.G28
	if we == wf {
		goto fE
	}
	bT = a9
	d8 = -2147483647
	d9 = ao
aJ:
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mZ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = di
	bo = Fn2741(m, bT, d9, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bo
	Fn2728(m, mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	m0 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < m0 {
		goto cw
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = m1
	if m1 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
cw:
	m2 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < m2 {
		goto cx
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = m3
	if m3 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
cx:
	if bo != 0 {
		goto fF
	}
	m4 = 0
	o3 = m4
	o4 = 881
	o5 = m4
	goto ci
fE:
	gH = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gH
	dj = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	mV = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < mV {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(gH))) = mV + 1
fG:
	mW = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < mW {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = mW + 1
fH:
	gI = 2
	gJ = b + 24
	mX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < mX {
		bT = dj
		d8 = gI
		d9 = gJ
		goto aJ
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = mY
	if mY != 0 {
		bT = dj
		d8 = gI
		d9 = gJ
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	bT = dj
	d8 = gI
	d9 = gJ
	goto aJ
fF:
	Fn2728(m, r)
	a = m.M
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gK
	gL = 882
	wg = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[47])))
	ba = Fn2740(m, wh)
	a = m.M
	if ba == gK {
		oY = gK
		goto cl
	}
	gM = 0
	wi = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[24])))
	m5 = Fn2892(m, bo, wj, 1, gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = m5
	if m5 == gM {
		oV = ba
		oW = gL
		oX = gM
		goto cm
	}
	wk = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	wl = m.G28
	if wk == wl {
		goto fI
	}
	na = -2147483647
	dk = ba
	gP = 0
	nb = ao
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gP
	ea = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ea
	cz = Fn2741(m, dk, nb, na)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cz
	Fn2728(m, gP)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < nc {
		goto cy
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = nd
	if nd != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ne = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ne {
		goto cz
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = nf
	if nf != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
cz:
	if cz == 0 {
		oT = gL
		goto cn
	}
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gQ
	wm = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[47])))
	bb = Fn2740(m, wn)
	a = m.M
	if bb == gQ {
		oY = gQ
		goto cl
	}
	gR = Fn2882(m, l1, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gR
	if gR != 0 {
		goto fK
	}
	nh = 0
fL:
	aP = 0
	aQ = nh
	aR = 882
	aS = h
	N = bb
	aT = k
	aU = g
	aV = d
	aW = e
	aX = l
	aY = q
	aZ = p
	a0 = f
	a1 = bo
	a2 = bn
	a3 = aM
	a4 = j
	goto f
fI:
	gN = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	m6 = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < m6 {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(gO))) = m6 + 1
fM:
	m7 = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < m7 {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(gN))) = m7 + 1
fN:
	m8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < m8 {
		goto cA
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = m9
	if m9 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
cA:
	na = 2
	dk = gN
	gP = gO
	nb = b + 24
	goto fJ
fO:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ni = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < ni {
		goto cB
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = nj
	if nj != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	wq = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	wr = m.G28
	if wq == wr {
		goto fP
	}
	eb = -2147483647
	bU = bb
	ec = ao
aK:
	no = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = no
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dl
	cA = Fn2741(m, bU, ec, eb)
	a = m.M
	Fn2728(m, no)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	np = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < np {
		goto cC
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = nq
	if nq != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
cC:
	nr = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < nr {
		goto cD
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ns
	if ns != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cD:
	nt = 882
	if cA == 0 {
		oT = nt
		goto cn
	}
	gW = 0
	nu = Fn2852(m, cz, cA, gW)
	a = m.M
	if nu == gW {
		oV = cA
		oW = nt
		oX = gW
		goto cm
	}
	nv = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < nv {
		goto cE
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = nw
	if nw != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	nx = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < nx {
		goto cF
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = ny
	if ny != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cF:
	Fn2728(m, p)
	a = m.M
	x = bo
	y = bn
	F = aM
	z = nu
	goto cr
fK:
	ng = 0
	wo = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[24])))
	dl = Fn2892(m, gR, wp, 1, ng)
	a = m.M
	if dl != 0 {
		goto fO
	}
	nh = ng
	goto fL
fP:
	gT = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gT
	dm = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	nk = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < nk {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = nk + 1
fQ:
	nl = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < nl {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = nl + 1
fR:
	gU = 2
	gV = b + 24
	nm = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < nm {
		eb = gU
		bU = dm
		ec = gV
		goto aK
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = nn
	if nn != 0 {
		eb = gU
		bU = dm
		ec = gV
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	eb = gU
	bU = dm
	ec = gV
	goto aK
fS:
	ww = m.G1
	if z != 0 {
		goto fT
	}
	n2 = 0
	hg = ww + 39090
	hh = n2
	hi = n2
	hj = x
	hk = y
	goto aF
fA:
	cC = m.Env.PyNumber_TrueDivide(m, e, cB)
	a = m.M
	if cC == 0 {
		oR = cB
		goto co
	}
	nA = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < nA {
		goto cG
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = nB
	if nB != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cG:
	nC = 0
	cD = Fn2852(m, cC, d, nC)
	a = m.M
	if cD == 0 {
		oM = 0
		oN = cC
		oO = 888
		oP = nC
		goto cp
	}
	nD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < nD {
		goto cH
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = nE
	if nE != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cH:
	cE = m.Env.PyNumber_TrueDivide(m, F, cD)
	a = m.M
	if cE == 0 {
		oR = cD
		goto co
	}
	nF = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < nF {
		goto cI
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = nG
	if nG != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cI:
	ar = Fn2881(m, q, cE, 1)
	a = m.M
	if ar == 0 {
		nH = 0
		oM = nH
		oN = cE
		oO = 888
		oP = nH
		goto cp
	}
	nI = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < nI {
		goto cJ
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = nJ
	if nJ != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cJ:
	nK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nK {
		goto cK
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = nL
	if nL != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cK:
	ws = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[46])))
	bc = Fn2740(m, wt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc
	if bc != 0 {
		goto fU
	}
	nM = 0
	nW = nM
	nX = nM
fV:
	nY = nW
	nZ = 889
	n0 = nX
	n1 = ar
	goto fB
fU:
	wu = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	wv = m.G28
	if wu == wv {
		goto fW
	}
	dn = bc
	gY = 0
	nR = -2147483647
	nS = ao
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gY
	as = Fn2741(m, dn, nS, nR)
	a = m.M
	Fn2728(m, gY)
	a = m.M
	nT = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < nT {
		goto cL
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = nU
	if nU != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
cL:
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nV
	if as != 0 {
		goto fS
	}
	nW = 0
	nX = nV
	goto fV
fW:
	ed = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	nN = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < nN {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(gX))) = nN + 1
fY:
	nO = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < nO {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = nO + 1
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ed
	nP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nP {
		goto cM
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nQ
	if nQ != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cM:
	dn = ed
	gY = gX
	nR = 2
	nS = b + 24
	goto fX
fT:
	do = 889
	wx = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[47])))
	bd = Fn2740(m, wy)
	a = m.M
	if bd == 0 {
		ds = 0
		goto r
	}
	n3 = 0
	wz = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[24])))
	n4 = Fn2892(m, f, wA, 1, n3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n4
	if n4 == 0 {
		aP = bd
		aQ = n3
		aR = do
		aS = h
		N = as
		aT = k
		aU = g
		aV = d
		aW = e
		aX = l
		aY = ar
		aZ = z
		a0 = f
		a1 = x
		a2 = y
		a3 = F
		a4 = j
		goto f
	}
	wB = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	wC = m.G28
	if wB == wC {
		goto f0
	}
	g1 = 0
	dp = bd
	n9 = -2147483647
	oa = ao
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g1
	ee = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ee
	g2 = Fn2741(m, dp, oa, n9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g2
	Fn2728(m, g1)
	a = m.M
	ob = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < ob {
		goto cN
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = oc
	if oc != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	od = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < od {
		goto cO
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = oe
	if oe != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
cO:
	g3 = 0
	if g2 == g3 {
		ds = g3
		goto r
	}
	cF = Fn2882(m, z, g2)
	a = m.M
	if cF == 0 {
		ds = g3
		goto r
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	of = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < of {
		goto cP
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = og
	if og != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
cP:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g5
	wD = m.G1
	wE = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[47])))
	aN = Fn2740(m, wE)
	a = m.M
	if aN == g5 {
		goto aH
	}
	g6 = Fn2882(m, l1, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g6
	if g6 == 0 {
		hf = aN
		goto aG
	}
	wF = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[24])))
	oh = 0
	dq = Fn2892(m, g6, wG, 1, oh)
	a = m.M
	if dq == oh {
		hf = aN
		goto aG
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	oi = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < oi {
		goto cQ
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = oj
	if oj != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	wH = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	wI = m.G28
	if wH == wI {
		goto f2
	}
	ef = -2147483647
	bV = aN
	eg = ao
aL:
	oo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = oo
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dq
	cG = Fn2741(m, bV, eg, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cG
	Fn2728(m, oo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	op = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < op {
		goto cR
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = oq
	if oq != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
cR:
	or = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < or {
		goto cS
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = os
	if os != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cS:
	if cG == 0 {
		goto aH
	}
	aO = Fn2882(m, cF, cG)
	a = m.M
	if aO == 0 {
		goto aH
	}
	ot = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ot {
		goto cT
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ou
	if ou != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cT:
	ov = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ov {
		goto cU
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = ow
	if ow != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	wJ = m.G1
	if x != 0 {
		goto f3
	}
	hg = wJ + 35649
	hh = aO
	hi = z
	hj = 0
	hk = y
	goto aF
f0:
	gZ = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	n5 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < n5 {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = n5 + 1
f4:
	n6 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < n6 {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = n6 + 1
f5:
	n7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < n7 {
		goto cV
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = n8
	if n8 != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cV:
	g1 = g0
	dp = gZ
	n9 = 2
	oa = b + 24
	goto f1
f2:
	g8 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g8
	dr = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ok = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < ok {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = ok + 1
f6:
	ol = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < ol {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = ol + 1
f7:
	g9 = 2
	ha = b + 24
	om = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < om {
		ef = g9
		bV = dr
		eg = ha
		goto aL
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = on
	if on != 0 {
		ef = g9
		bV = dr
		eg = ha
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ef = g9
	bV = dr
	eg = ha
	goto aL
f3:
	hb = Fn2882(m, f, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hb
	if hb == 0 {
		ds = aO
		goto r
	}
	wK = m.G1
	if y == 0 {
		hg = wK + 28806
		hh = aO
		hi = z
		hj = x
		hk = 0
		goto aF
	}
	ox = 0
	cH = Fn2881(m, hb, y, ox)
	a = m.M
	if cH == 0 {
		aP = ox
		aQ = aO
		aR = do
		aS = h
		N = as
		aT = k
		aU = g
		aV = d
		aW = e
		aX = l
		aY = ar
		aZ = z
		a0 = f
		a1 = x
		a2 = y
		a3 = F
		a4 = j
		goto f
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oy = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < oy {
		goto cW
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = oz
	if oz != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
cW:
	cI = Fn2852(m, aO, cH, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cI
	if cI == 0 {
		aP = cH
		aQ = aO
		aR = do
		aS = h
		N = as
		aT = k
		aU = g
		aV = d
		aW = e
		aX = l
		aY = ar
		aZ = z
		a0 = f
		a1 = x
		a2 = y
		a3 = F
		a4 = j
		goto f
	}
	oA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < oA {
		goto cX
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = oB
	if oB != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cX:
	oC = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < oC {
		goto cY
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = oD
	if oD != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cY:
	oE = 0
	oF = Fn2931(m, as, cI)
	a = m.M
	if oF < oE {
		ds = oE
		goto r
	}
	oG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < oG {
		goto cZ
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = oH
	if oH != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cZ:
	oI = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < oI {
		goto c0
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = oJ
	if oJ != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
c0:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hd
	if oF == hd {
		k1 = h
		a8 = ar
		k2 = f
		r = x
		u = y
		A = F
		k3 = j
		p = z
		k4 = hd
		goto eN
	}
	oK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < oK {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = oK + 1
	goto cq
A:
	at = 0
	bt = b
	bu = dA
	bv = c
	bw = at
	bx = eA
	by = at
	bz = w
	bA = eB
	bB = at
	bC = at
	bD = at
	bE = at
	bF = at
	bG = at
	bH = at
	bI = at
	bJ = at
	bK = dA
	goto n
dy:
	rd = 0
	re = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < re {
		dA = an
		eA = a6
		eB = rd
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = re + 1
	dA = an
	eA = a6
	eB = rd
	goto A
dB:
	pj = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < pj {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = pj + 1
f8:
	hu = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < pk {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(hu))) = pk + 1
f9:
	w1 = m.Env.PyException_GetTraceback(m, bW)
	a = m.M
	bX = bW
	G = hu
	H = w1
	goto dC
dT:
	if qo == 0 {
		goto ga
	}
	q2 = 0
	q3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if q3 <= 1073741823 {
		goto gb
	}
	dA = o
	eA = cM
	eB = q2
	goto A
k:
	qs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qs
	eu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if eu == qs {
		goto aM
	}
	qt = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < qt {
		goto aM
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = qu
	if qu != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
aM:
	qv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = qv
	ev = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ev == qv {
		goto aN
	}
	qw = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < qw {
		goto aN
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = qx
	if qx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
aN:
	qy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qy
	qz = *(*int32)(unsafe.Add(a, uint32(dt)+88))
	xw = m.G38
	if qz == qy {
		goto B
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(qz)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(xw)))
	if b2 == bs {
		goto aO
	}
	xx = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	qA = *(*int32)(unsafe.Add(a, uint32(xx)+84))
	if qA&67108864 == 0 {
		goto gc
	}
	xy = Fn2849(m, b2, bs)
	a = m.M
	hM = xy
c1:
	if hM == 0 {
		goto B
	}
aO:
	qF = m.G1
	Fn2755(m, qF+43888, 840, qF+1948)
	a = m.M
	Fn2850(m, dt, b+36, b+44, b+40)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	qG = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < qG {
		goto c2
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = qH
	if qH != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	hO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qI = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < qI {
		goto c3
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = qJ
	if qJ != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
c3:
	qK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qK
	ew = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ew == qK {
		goto aP
	}
	qL = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < qL {
		goto aP
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = qM
	if qM != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
aP:
	qN = *(*int32)(unsafe.Add(a, uint32(dt)+92))
	ex = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = bX
	qO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = qO
	if ex == qO {
		goto aQ
	}
	qP = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < qP {
		goto aQ
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = qQ
	if qQ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
aQ:
	if G == 0 {
		goto aR
	}
	qR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qR {
		goto aR
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qS
	if qS != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aR:
	if H == 0 {
		goto p
	}
	qT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < qT {
		goto p
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = qU
	if qU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto p
dD:
	pn = m.Env.PyErr_Occurred(m)
	a = m.M
	if pn == 0 {
		goto gd
	}
	w4 = m.G15
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	w6 = m.Env.PyErr_GivenExceptionMatches(m, pn, w5)
	a = m.M
	if w6 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gd:
	po = Fn2758(m, hv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = po
	if po == 0 {
		goto k
	}
	goto dF
j:
	et = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if et == 0 {
		goto k
	}
	qq = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < qq {
		goto k
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = qr
	if qr != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
	goto k
dG:
	pr = m.Env.PyErr_Occurred(m)
	a = m.M
	if pr == 0 {
		goto c4
	}
	w9 = m.G15
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	xb = m.Env.PyErr_GivenExceptionMatches(m, pr, xa)
	a = m.M
	if xb != 0 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto j
c4:
	ps = Fn2758(m, hw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ps
	if ps == 0 {
		goto j
	}
	goto dI
ge:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c4
dK:
	du = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	pu = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < pu {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = pu + 1
gf:
	pv = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < pv {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = pv + 1
gg:
	hx = 1
	hy = b + 24
	pw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pw {
		bY = du
		bq = dv
		en = hx
		eo = hy
		goto aa
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = px
	if px != 0 {
		bY = du
		bq = dv
		en = hx
		eo = hy
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bY = du
	bq = dv
	en = hx
	eo = hy
	goto aa
dL:
	hz = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	pD = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < pD {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = pD + 1
gh:
	pE = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < pE {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(hz))) = pE + 1
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hz
	hA = 2
	hB = b + 24
	pF = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < pF {
		br = dx
		ep = hA
		eq = hB
		goto ac
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = pG
	if pG != 0 {
		br = dx
		ep = hA
		eq = hB
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	br = dx
	ep = hA
	eq = hB
	goto ac
dM:
	if 1073741823 < er {
		goto j
	}
	qp = er + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = qp
	if qp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	goto j
dN:
	es = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	pQ = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < pQ {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(hD))) = pQ + 1
gj:
	pR = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < pR {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = pR + 1
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = es
	pS = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < pS {
		goto c5
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = pT
	if pT != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
c5:
	cK = hD
	dy = es
	pU = 2
	pV = b + 24
	goto dO
s:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1
	if b1 == 0 {
		goto k
	}
	p8 = b1
	goto dS
gl:
	p6 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if p4 != 0 {
		goto gm
	}
	p7 = p6
gn:
	xv = m.Env.PyLong_FromLong(m, p7+1)
	a = m.M
	b1 = xv
	goto s
dP:
	xs = m.G27
	if p2 != xs {
		goto gp
	}
	x7 = *(*float64)(unsafe.Add(a, uint32(bf)+8))
	xt = m.Env.PyFloat_FromDouble(m, base.F64_add(x7, float64(1)))
	a = m.M
	b1 = xt
	goto s
dQ:
	p4 = hF & 2
	p5 = int32(uint32(hF) >> 3)
	if p5 == 1 {
		goto gl
	}
	if p5 != 2 {
		goto gq
	}
	x9 = int64(*(*uint32)(unsafe.Add(a, uint32(bf)+16)))
	ya = int64(*(*uint32)(unsafe.Add(a, uint32(bf)+12)))
	sb = x9<<30 | ya
	if p4 != 0 {
		goto gr
	}
	sc = sb
gs:
	xn = m.Env.PyLong_FromLongLong(m, sc+1)
	a = m.M
	b1 = xn
	goto s
gq:
	xo = m.G26
	xp = *(*int32)(unsafe.Add(a, uint32(xo)+48))
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	xr = m.T0[xq].(func(*base.Module, int32, int32) int32)(m, bf, cL)
	a = m.M
	b1 = xr
	goto s
gr:
	sc = 0 - sb
	goto gs
gp:
	xu = m.Env.PyNumber_Add(m, bf, cL)
	a = m.M
	b1 = xu
	goto s
gm:
	p7 = 0 - p6
	goto gn
B:
	qV = *(*int32)(unsafe.Add(a, uint32(dt)+92))
	ey = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = bX
	if ey == 0 {
		goto aS
	}
	qW = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < qW {
		goto aS
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = qX
	if qX != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
aS:
	if G == 0 {
		goto aT
	}
	qY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qY {
		goto aT
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qZ
	if qZ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aT:
	ez = 840
	dz = 0
	if H == dz {
		P = o
		Q = ez
		R = c
		S = be
		T = w
		U = dz
		goto c
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < q0 {
		P = o
		Q = ez
		R = c
		S = be
		T = w
		U = dz
		goto c
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = q1
	if q1 != 0 {
		P = o
		Q = ez
		R = c
		S = be
		T = w
		U = dz
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	P = o
	Q = ez
	R = c
	S = be
	T = w
	U = dz
	goto c
gc:
	xz = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	xA = *(*int32)(unsafe.Add(a, uint32(xz)+84))
	if -1 < xA {
		goto C
	}
	if -1 < qA {
		goto C
	}
	xB = *(*int32)(unsafe.Add(a, uint32(b2)+84))
	if xB&1073741824 == 0 {
		goto C
	}
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+87)))
	if xC&64 == 0 {
		goto C
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b2)+172))
	if hJ == 0 {
		goto gt
	}
	qB = *(*int32)(unsafe.Add(a, uint32(hJ)+8))
	if qB < 1 {
		goto B
	}
	hK = hJ + 16
	qC = qB
gu:
	xD = *(*int32)(unsafe.Add(a, uint32(hK)))
	if xD == bs {
		goto aO
	}
	qD = qC + -1
	if qD == 0 {
		goto B
	}
	hK = hK + 4
	qC = qD
	goto gu
C:
	xF = m.Env.PyErr_GivenExceptionMatches(m, b2, bs)
	a = m.M
	hM = xF
	goto c1
gt:
	hL = b2
gv:
	if hL == 0 {
		goto gw
	}
	qE = *(*int32)(unsafe.Add(a, uint32(hL)+128))
	if qE != bs {
		hL = qE
		goto gv
	}
	goto aO
gw:
	xE = m.G18
	hM = base.B2i32(bs == xE)
	goto c1
ga:
	q4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	xG = m.G26
	xH = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[24])))
	if q4 != xG {
		goto gx
	}
	hP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if hP&1 == 0 {
		goto gy
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < q5 {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = q5 + 1
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cN
	ra = cN
gA:
	rb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < rb {
		goto c6
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = rc
	if rc != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o = ra
	be = cM
	goto p
gb:
	*(*int32)(unsafe.Add(a, uint32(o))) = q3 + 1
	dA = o
	eA = cM
	eB = q2
	goto A
t:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b3
	if b3 != 0 {
		ra = b3
		goto gA
	}
	P = o
	Q = 846
	R = c
	S = cM
	T = w
	U = hI
	goto c
gB:
	q8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if q6 != 0 {
		goto gC
	}
	q9 = q8
gD:
	xQ = m.Env.PyLong_FromLong(m, q9+1)
	a = m.M
	b3 = xQ
	goto t
gx:
	xN = m.G27
	if q4 != xN {
		goto gE
	}
	x8 = *(*float64)(unsafe.Add(a, uint32(o)+8))
	xO = m.Env.PyFloat_FromDouble(m, base.F64_add(x8, float64(1)))
	a = m.M
	b3 = xO
	goto t
gy:
	q6 = hP & 2
	q7 = int32(uint32(hP) >> 3)
	if q7 == 1 {
		goto gB
	}
	if q7 != 2 {
		goto gF
	}
	yb = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	yc = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	sd = yb<<30 | yc
	if q6 != 0 {
		goto gG
	}
	se = sd
gH:
	xI = m.Env.PyLong_FromLongLong(m, se+1)
	a = m.M
	b3 = xI
	goto t
gF:
	xJ = m.G26
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)+48))
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	xM = m.T0[xL].(func(*base.Module, int32, int32) int32)(m, o, cN)
	a = m.M
	b3 = xM
	goto t
gG:
	se = 0 - sd
	goto gH
gE:
	xP = m.Env.PyNumber_InPlaceAdd(m, o, cN)
	a = m.M
	b3 = xP
	goto t
gC:
	q9 = 0 - q8
	goto gD
}
func Fn3655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, q8, c, hi, q9, eB, ra, b0, hj, hk, rb, rc, rd, eC, eD, hl int32
	var aX, re, hm, rf, hn, rg, rh, W, ho, hp, hq, ri, rj, eE, eF, hr int32
	var hs, ht, hu, bv, b1, hv, hw, rk, rl, hx, rm, hy, hz, hA, hB, c1 int32
	var hC, hD, hE, hF, rn, eG, ro, b2, hG, hH, rp, rq, rr, hI, X, rs int32
	var rt, eH, eI, hJ, hK, hL, hM, b3, bw, hN, hO, hP, ru, hQ, hR, hS int32
	var hT, hU, aY, rv, rw, rx, ry, z, hV, rz, hW, c2, hX, hY, eJ, c3 int32
	var rA, rB, A, rC, c4, hZ, b4, rD, rE, rF, eK, h0, rG, rH, h1, rI int32
	var rJ, rK, rL, rM, rN, eL, eM, h2, h3, h4, h5, eN, h6, b5, h7, rO int32
	var rP, eO, h8, h9, ia, ib, ic, id, c5, eP, ie, ig, ih, rQ, c6, ii int32
	var rR, b6, ij, rS, rT, eQ, c7, ik, aw, aZ, il, im, in, rU, io, b7 int32
	var u, ip, c8, eR, f, b8, b, rV, iq, b9, ca, v, r, rW, rX, rY int32
	var rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, ir, r9, sa, d, is, it int32
	var iu, eS, iv, sb, g, iw, ix, ax, iy, sc, sd, bx, eT, iz, iA, iB int32
	var se, sf, sg, sh, si, sj, sk, sl, iC, iD, sm, by, eU, eV, iE, iF int32
	var a0, sn, eW, a1, so, iG, eX, iH, eY, iI, sp, a2, n, s, iJ, sq int32
	var eZ, sr, cb, iK, iL, ss, st, su, e0, ay, sv, sw, c9, e1, iM, iN int32
	var iO, iP, cc, bz, iQ, iR, iS, i, iT, iU, iV, iW, iX, iY, iZ, i0 int32
	var i1, sx, e2, sy, cd, i2, i3, sz, sA, sB, i4, Y, sC, i5, sD, i6 int32
	var sE, sF, B, da, i7, i8, i9, sG, ja, sH, jb, sI, sJ, bA, sK, sL int32
	var db, e3, jc, jd, je, jf, jg, ce, jh, ji, jj, C, dc, jk, jl, jm int32
	var jn, jo, jp, bB, sM, sN, sO, sP, jq, jr, e4, e5, sQ, a3, az, sR int32
	var js, sS, sT, sU, sV, sW, e6, jt, e7, ju, sX, jv, e8, jw, sY, sZ int32
	var e9, jx, jy, dd, jz, jA, jB, de, jC, jD, jE, jF, jG, jH, jI, jJ int32
	var jK, jL, df, s0, s1, aA, s2, jM, s3, jN, s4, s5, a4, jO, jP, jQ int32
	var jR, jS, s6, jT, s7, jU, s8, s9, fa, ta, jV, jW, fb, dg, jX, a5 int32
	var tb, tc, Z, td, fc, te, jY, tf, tg, th, ti, a6, tj, tk, cf, cg int32
	var jZ, j0, fd, fe, j1, j2, ch, dh, a7, di, ci, j3, j4, j5, j6, j7 int32
	var bC, j8, j9, ka, tl, ff, tm, cj, kb, kc, tn, to, tp, kd, w, tq int32
	var tr, ts, tt, ke, kf, kg, kh, ki, tu, kj, kk, tv, tw, tx, kl, ty int32
	var km, fg, tz, kn, tA, ko, tB, tC, fh, kp, kq, bD, kr, ks, kt, ku int32
	var kv, kw, kx, ky, fi, fj, h, e, kz, fk, kA, kB, fl, kC, kD, tD int32
	var tE, tF, tG, kE, kF, kG, kH, kI, kJ, tH, fm, tI, ck, kK, kL, tJ int32
	var tK, tL, kM, aa, tM, tN, fn, cl, kN, kO, fo, fp, kP, kQ, a8, dj int32
	var dk, tO, kR, tP, dl, kS, kT, kU, kV, kW, a9, tQ, tR, tS, tT, kX int32
	var kY, tU, dm, kZ, k0, k1, k2, tV, fq, tW, cm, k3, k4, tX, tY, tZ int32
	var dn, fr, fs, do, t0, k5, t1, k6, t2, t3, o, bE, ft, k7, k8, fu int32
	var k9, t4, fv, t5, cn, la, lb, t6, t7, t8, lc, ab, t9, ld, ua, le int32
	var ub, uc, ac, lf, lg, ud, ue, bF, co, lh, li, fw, fx, lj, lk, ba int32
	var dp, dq, dr, ll, uf, ds, lm, ln, lo, lp, lq, ug, uh, ui, cp, cq int32
	var lr, ls, fy, fz, lt, lu, aB, bb, dt, du, uj, lv, uk, lw, lx, fA int32
	var ly, lz, lA, lB, lC, dv, lD, lE, fB, fC, fD, ul, lF, dw, fE, um int32
	var un, uo, lG, lH, up, uq, cr, dx, bc, ur, lI, lJ, bd, us, lK, lL int32
	var ut, uu, lM, lN, j, lO, uv, lP, lQ, lR, be, fF, lS, lT, fG, uw int32
	var aC, fH, ux, fI, fJ, lU, lV, lW, lX, cs, lY, lZ, fK, uy, l, dy int32
	var l3, l4, l5, l6, fL, l7, l8, ct, uz, fM, bf, uA, l9, fN, ma, fO int32
	var mb, uB, cu, cv, cw, cx, uC, fP, bg, uD, mc, fQ, md, fR, me, uE int32
	var bh, dz, bi, mf, fS, uF, mg, dA, fT, uG, uH, uI, mh, mi, uJ, uK int32
	var x, dB, mj, mk, dC, uL, ml, mm, bj, uM, mn, mo, fU, uN, uO, fV int32
	var mp, mq, mr, uP, uQ, dD, uR, ms, mt, bk, mu, mv, mw, dE, uS, fW int32
	var mx, uT, fX, cy, my, mz, fY, fZ, f0, mA, mB, aD, dF, dG, f1, uU int32
	var uV, mC, mD, f2, mE, mF, mG, mH, mI, mJ, cz, k, uW, uX, aE, mK int32
	var uY, uZ, u0, u1, dH, mL, u2, mM, dI, mN, mO, f3, p, u3, u4, mP int32
	var u5, u6, aF, u7, mQ, u8, mR, u9, va, bG, mS, mT, f4, vb, vc, f5 int32
	var cA, mU, mV, f6, f7, f8, mW, mX, cB, dJ, dK, vd, ve, mY, mZ, f9 int32
	var m0, m1, ga, dL, m2, m3, m4, vf, vg, vh, dM, m5, vi, vj, D, vk int32
	var vl, vm, vn, m6, m7, vo, vp, m8, m9, na, nb, nc, nd, vq, vr, E int32
	var vs, vt, vu, vv, ne, nf, ng, nh, ni, nj, vw, vx, F, vy, vz, vA int32
	var vB, nk, nl, vC, vD, aG, gb, vE, vF, vG, vH, nm, nn, vI, dN, no int32
	var np, nq, dO, vJ, vK, nr, vL, vM, ns, dP, vN, vO, ad, nt, nu, nv int32
	var nw, nx, gc, ny, gd, nz, nA, nB, nC, ge, vP, vQ, gf, cC, nD, nE int32
	var gg, gh, gi, nF, nG, cD, dQ, dR, dS, vR, vS, nH, nI, nJ, gj, nK int32
	var nL, dT, dU, nM, nN, nO, gk, gl, gm, nP, nQ, nR, G, gn, vT, vU int32
	var cE, vV, vW, gp, gq, nS, nT, gr, gs, gt, nU, nV, dV, dW, vX, vY int32
	var nW, dX, vZ, gu, nX, nY, nZ, n0, n1, n2, v0, v1, v2, v3, aH, v4 int32
	var v5, dY, cF, n3, dZ, n4, bH, n5, n6, v6, v7, cG, v8, n7, n8, v9 int32
	var wa, gv, d0, n9, oa, ob, wb, wc, wd, we, wf, aI, oc, wg, wh, wi int32
	var wj, d1, od, wk, oe, d2, of, og, q, wl, wm, aJ, wn, wo, wp, gw int32
	var cH, oh, oi, gx, gy, oj, ok, bl, d3, d4, wq, gz, wr, ws, ol, om int32
	var d5, on, oo, op, wt, wu, wv, oq, H, ww, wx, cI, gA, or, d6, os int32
	var ot, ou, wy, wz, cJ, wA, wB, ov, ow, wC, wD, gB, d7, ox, oy, oz int32
	var cK, oA, wE, wF, wG, cL, oB, wH, wI, cM, oC, oD, oE, oF, oG, gC int32
	var wJ, wK, d8, oH, oI, oJ, oK, d9, wL, I, wM, wN, ea, gD, oL, eb int32
	var oM, ec, oN, oO, wO, wP, cN, wQ, wR, oP, oQ, wS, wT, gE, ed, oR int32
	var oS, oT, oU, oV, bm, wU, wV, wW, gF, wX, wY, ae, oW, wZ, w0, gG int32
	var bI, oX, oY, gH, gI, oZ, o0, ee, bn, ef, w1, gJ, w2, w3, o1, o2 int32
	var eg, eh, o3, o4, ei, w4, w5, w6, bJ, bK, bL, bM, bN, w7, w8, w9 int32
	var bo, bp, o5, aK, aL, aM, aN, xa, ej, xb, xc, o6, xd, gK, xe, cO int32
	var ek, J, o7, o8, o9, pa, xf, xg, xh, xi, xj, gL, pb, pc, pd, xk int32
	var xl, xm, gM, xn, xo, xp, xq, gN, xr, xs, xt, xu, cP, pe, xv, xw int32
	var cQ, pf, pg, ph, pi, pj, pk, xx, xy, el, pl, pm, pn, po, cR, cS int32
	var em, pp, pq, cT, gO, pr, en, ps, pt, pu, pv, pw, eo, px, py, pz int32
	var pA, xz, pB, aO, K, xA, pC, xB, xC, xD, xE, xF, pD, gP, pE, gQ int32
	var gR, pF, pG, gS, pH, xG, cU, pI, xH, gT, pJ, bq, pK, ep, xI, xJ int32
	var aP, xK, pL, xL, pM, xM, xN, y, pN, pO, pP, xO, xP, eq, L, pQ int32
	var gU, pR, pS, pT, xQ, xR, xS, xT, pU, pV, pW, pX, pY, gV, xU, pZ int32
	var xV, xW, xX, xY, xZ, x0, x1, x2, x3, x4, x5, er, br, cV, x6, x7 int32
	var cW, p0, p1, gW, x8, x9, cX, p2, p3, cY, p4, p5, ya, yb, yc, es int32
	var aQ, aR, gX, gY, gZ, p6, p7, p8, p9, et, bs, qa, qb, yd, ye, yf int32
	var yg, yh, yi, bO, g0, qc, eu, qd, qe, qf, qg, qh, qi, yj, bt, yk int32
	var yl, qj, ym, g1, yn, cZ, af, qk, ql, qm, qn, yo, yp, yq, yr, ys int32
	var g2, qo, qp, yt, yu, yv, g3, g4, g5, qq, yw, g6, yx, bP, bQ, qr int32
	var aS, aT, qs, g7, ev, ew, c0, qt, g8, g9, qu, ag, ah, ai, aj, ak int32
	var al, qv, ex, qw, qx, qy, qz, qA, qB, qC, ha, hb, hc, hd, he, hf int32
	var hg, N, O, P, Q, R, S, T, U, V, qD, qE, qF, hh, qG, aU int32
	var aV, aW, bu, am, an, bR, ao, bS, ap, bT, bU, bV, bW, bX, ey, qH int32
	var qI, qJ, qK, ez, qL, qM, qN, qO, eA, qP, qQ, qR, qS, qT, bY, bZ int32
	var aq, ar, as, at, au, av, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3 int32
	var q4, q5 int32
	var yy, yz, q6, q7 int64
	var yA, yB float64
	_ = rL
	t = 0
	q8 = m.G0
	c = q8 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	hi = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[48])))
	eB = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[49])))
	ra = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, q9, eB, ra)
	a = m.M
	if b0 == t {
		goto c2
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hj {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = hj + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b0
	aX = b0
c4:
	re = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[50])))
	rf = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(rf)+72))
	if hn == 0 {
		goto c5
	}
	rg = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, aX, hm)
	a = m.M
	W = rg
c6:
	ho = 290
	if W == 0 {
		hh = ho
		goto A
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hp {
		goto aQ
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hq
	if hq != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	ri = *(*int32)(unsafe.Add(a, uint32(W)+4))
	rj = m.G28
	if ri == rj {
		goto c7
	}
	bv = 0
	b1 = W
	hv = -2147483645
	hw = c + 16 | 4
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = rl
	hx = 0
	rm = Fn3502(m, b1, hw, hv, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = rm
	if bv == hx {
		goto B
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hy {
		goto B
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hz
	if hz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
B:
	hA = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hA {
		goto aR
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hB
	if hB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aR:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if c1 == 0 {
		hh = ho
		goto A
	}
	hC = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < hC {
		goto aS
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = hD
	if hD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aS:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = hE
	hF = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[48])))
	eG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[52])))
	ro = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	b2 = m.Env.X_PyDict_GetItem_KnownHash(m, rn, eG, ro)
	a = m.M
	if b2 == hE {
		goto c9
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hG {
		X = b2
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = hG + 1
	X = b2
aT:
	rs = *(*int32)(unsafe.Add(a, uint32(X)+4))
	rt = m.G28
	if rs == rt {
		goto da
	}
	b3 = X
	bw = 0
	hN = -2147483646
	hO = c + 20
db:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bw
	hP = 0
	ru = Fn3502(m, b3, hO, hN, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ru
	if bw == hP {
		goto C
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hQ {
		goto C
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hR
	if hR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
C:
	hS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hS {
		goto aU
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hT
	if hT != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aU:
	hU = 292
	aY = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aY == 0 {
		hh = hU
		goto A
	}
	rv = m.G11
	if aY == rv {
		goto aV
	}
	rw = m.G12
	if aY == rw {
		goto aV
	}
	rx = m.G5
	if aY != rx {
		goto dc
	}
aV:
	ry = m.G11
	hW = base.B2i32(aY != ry)
	c2 = aY
dd:
	hX = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < hX {
		goto aW
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = hY
	if hY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aW:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = eJ
	if hW != 0 {
		goto de
	}
	c3 = 293
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[53])))
	A = Fn3481(m, rB)
	a = m.M
	if A == 0 {
		qE = eJ
		goto aX
	}
	rC = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[54])))
	hZ = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hZ {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = hZ + 1
df:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c4
	b4 = 0
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[55])))
	rF = m.Env.PyObject_VectorcallMethod(m, rE, c+16, int32(-2147483645), b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = rF
	Fn3459(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = b4
	eK = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if eK == b4 {
		aU = b4
		aV = c3
		aW = A
		goto d
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	rG = m.G10
	if h0 == rG {
		goto aY
	}
	rH = m.G5
	if eK == rH {
		goto aY
	}
	h1 = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(h0)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = h1 + 18771
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = rI
	rJ = m.G13
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rL = m.Env.PyErr_Format(m, rK, h1+18399, c)
	a = m.M
	aU = b4
	aV = c3
	aW = A
d:
	bu = 0
	am = c
	an = bu
	bR = bu
	ao = aU
	bS = aV
	ap = aW
	bT = bu
	bU = bu
	bV = bu
	bW = bu
	bX = bu
j:
	ey = *(*int32)(unsafe.Add(a, uint32(am)+76))
	if ey == 0 {
		goto D
	}
	qH = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < qH {
		goto D
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = qI
	if qI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
D:
	if an == 0 {
		goto E
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < qJ {
		goto E
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = qK
	if qK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
E:
	ez = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if ez == 0 {
		goto F
	}
	qL = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < qL {
		goto F
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = qM
	if qM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
F:
	if ap == 0 {
		goto G
	}
	qN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < qN {
		goto G
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = qO
	if qO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
G:
	eA = *(*int32)(unsafe.Add(a, uint32(am)+68))
	if eA == 0 {
		goto H
	}
	qP = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < qP {
		goto H
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = qQ
	if qQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
H:
	if ao == 0 {
		goto I
	}
	qR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qR {
		goto I
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = qS
	if qS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
I:
	qT = m.G1
	Fn3477(m, qT+50650, bS, qT+1979)
	a = m.M
	bY = 0
	bZ = am
	aq = bR
	ar = bT
	as = bU
	at = bV
	au = bW
	av = bX
k:
	if av == 0 {
		goto J
	}
	qU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < qU {
		goto J
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = qV
	if qV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
J:
	if ar == 0 {
		goto K
	}
	qW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qW {
		goto K
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = qX
	if qX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
K:
	if as == 0 {
		goto L
	}
	qY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < qY {
		goto L
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = qZ
	if qZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
L:
	if au == 0 {
		goto M
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < q0 {
		goto M
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = q1
	if q1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
M:
	if aq == 0 {
		goto N
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < q2 {
		goto N
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = q3
	if q3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
N:
	if at == 0 {
		goto O
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < q4 {
		goto O
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = q5
	if q5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
O:
	m.G0 = bZ + 80
	return bY
c2:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto aZ
	}
	rb = m.G15
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = m.Env.PyErr_GivenExceptionMatches(m, hk, rc)
	a = m.M
	if rd != 0 {
		goto dg
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eC
	aU = eC
	aV = 290
	aW = eC
	goto d
aZ:
	eD = Fn3501(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eD
	if eD != 0 {
		aX = eD
		goto c4
	}
	hl = 0
	aU = hl
	aV = 290
	aW = hl
	goto d
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
c5:
	rh = m.Env.PyObject_GetAttr(m, aX, hm)
	a = m.M
	W = rh
	goto c6
A:
	qG = 0
	aU = qG
	aV = hh
	aW = qG
	goto d
c7:
	eE = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(W)+12))
	hr = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < hr {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = hr + 1
dh:
	hs = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < hs {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = hs + 1
di:
	ht = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ht {
		goto a0
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hu
	if hu != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a0:
	bv = eF
	b1 = eE
	hv = 4
	hw = c + 16
	goto c8
a1:
	qF = 0
	aU = qF
	aV = 292
	aW = qF
	goto d
c9:
	hH = m.Env.PyErr_Occurred(m)
	a = m.M
	if hH == 0 {
		goto dj
	}
	rp = m.G15
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	rr = m.Env.PyErr_GivenExceptionMatches(m, hH, rq)
	a = m.M
	if rr == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	hI = Fn3501(m, eG)
	a = m.M
	if hI == 0 {
		goto a1
	}
	X = hI
	goto aT
da:
	eH = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(X)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < hJ {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = hJ + 1
dk:
	hK = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < hK {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = hK + 1
dl:
	hL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hL {
		goto a2
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hM
	if hM != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a2:
	b3 = eH
	bw = eI
	hN = 3
	hO = c + 16
	goto db
dc:
	z = 0
	hV = m.Env.PyObject_IsTrue(m, aY)
	a = m.M
	if hV < z {
		am = c
		an = z
		bR = z
		ao = z
		bS = hU
		ap = z
		bT = z
		bU = z
		bV = z
		bW = z
		bX = z
		goto j
	}
	rz = *(*int32)(unsafe.Add(a, uint32(c)+76))
	hW = base.B2i32(hV == 0)
	c2 = rz
	goto dd
aX:
	aU = qE
	aV = c3
	aW = 0
	goto d
de:
	rQ = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[56])))
	ii = *(*int32)(unsafe.Add(a, uint32(c6)))
	if ii <= 1073741823 {
		goto dm
	}
	eQ = c6
	c7 = c6
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = eQ
	ik = 296
	aw = m.Env.PyList_New(m, int32(2))
	a = m.M
	if aw != 0 {
		goto dn
	}
	aZ = 0
	am = c
	an = aZ
	bR = aZ
	ao = eJ
	bS = ik
	ap = aZ
	bT = aZ
	bU = aZ
	bV = aZ
	bW = aZ
	bX = c7
	goto j
aY:
	rM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	rN = m.G28
	if rM == rN {
		goto do
	}
	eN = 0
	h6 = c + 20
	b5 = A
	h7 = -2147483647
dp:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eN
	rO = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = rO
	rP = Fn3502(m, b5, h6, h7, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = rP
	Fn3459(m, eN)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(c)+72))
	h8 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < h8 {
		goto a4
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = h9
	if h9 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
a4:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ib {
		goto a5
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ic
	if ic != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
a5:
	id = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if id == 0 {
		qE = ia
		goto aX
	}
	c5 = 0
	Fn3531(m, id, c5, c5, c5)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ie = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < ie {
		goto a6
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = ig
	if ig != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
a6:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ih
	aU = c5
	aV = c3
	aW = ih
	goto d
do:
	eL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < h2 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = h2 + 1
dq:
	h3 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < h3 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = h3 + 1
dr:
	h4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < h4 {
		goto a7
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = h5
	if h5 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a7:
	eN = eM
	h6 = c + 16
	b5 = eL
	h7 = 2
	goto dp
dm:
	*(*int32)(unsafe.Add(a, uint32(c6))) = ii + 1
	rR = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[56])))
	ij = *(*int32)(unsafe.Add(a, uint32(b6)))
	if !(ij <= 1073741823) {
		eQ = b6
		c7 = b6
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ij + 1
	rS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[56])))
	eQ = rT
	c7 = b6
	goto a3
dn:
	il = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < il {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = il + 1
ds:
	im = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(im))) = l0
	in = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < in {
		io = im
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = in + 1
	rU = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	io = rU
dt:
	*(*int32)(unsafe.Add(a, uint32(io)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aw
	b7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b7 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b7 + 1
	if b7 == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b7
	if b7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
P:
	u = c + 20
	ip = c + 16 | 4
	c8 = 0
	eR = l0
	f = l1
	b8 = l2
	b = c
	rV = ik
	iq = c8
	b9 = c8
	ca = c8
	v = c8
	r = c7
	rW = u
	rX = u
	rY = u
	rZ = u
	r0 = u
	r1 = u
	r2 = u
	r3 = u
	r4 = ip
	r5 = u
	r6 = u
	r7 = ip
	r8 = u
	ir = 1
du:
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+12))
	d = *(*int32)(unsafe.Add(a, uint32(sa+iq<<2)))
	is = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < is {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = is + 1
dv:
	if ca == 0 {
		goto Q
	}
	it = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < it {
		goto Q
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iu
	if iu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
Q:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iv = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < iv {
		g = eS
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = iv + 1
	sb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = sb
dw:
	if b9 == 0 {
		goto R
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < iw {
		goto R
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ix
	if ix != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
R:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iy = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	sc = m.G26
	sd = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[57])))
	if iy != sc {
		goto dx
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if eT&1 == 0 {
		goto dy
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < iz {
		eU = bx
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = iz + 1
	eU = bx
a8:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iE = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < iE {
		goto a9
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = iF
	if iF != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eU
	a0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	eW = sn
dz:
	a1 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if a1 == 0 {
		goto dA
	}
	so = m.G5
	if a1 != so {
		goto dB
	}
dA:
	iG = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	if iG != 0 {
		eW = iG
		goto dz
	}
	eX = 0
	a2 = eX
	n = eX
	s = eX
dC:
	iJ = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[48])))
	eZ = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[58])))
	sr = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	cb = m.Env.X_PyDict_GetItem_KnownHash(m, sq, eZ, sr)
	a = m.M
	if cb == 0 {
		goto dD
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iK {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = iK + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb
	ay = cb
dF:
	sv = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	sw = m.G28
	if sv == sw {
		goto dG
	}
	cc = ay
	bz = 0
	iQ = rW
	iR = -2147483647
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bz
	iS = 0
	i = Fn3502(m, cc, iQ, iR, iS)
	a = m.M
	if bz == iS {
		goto S
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iT {
		goto S
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = iU
	if iU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
S:
	iV = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < iV {
		goto ba
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iW
	if iW != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ba:
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iX
	if i == iX {
		goto T
	}
	if v == 0 {
		goto U
	}
	iY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iY {
		goto U
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iZ
	if iZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i0
	i1 = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[48])))
	e2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[59])))
	sy = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, sx, e2, sy)
	a = m.M
	if cd == i0 {
		goto dI
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < i2 {
		Y = cd
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = i2 + 1
	Y = cd
bb:
	sC = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[60])))
	sD = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(sD)+72))
	if i6 == 0 {
		goto dJ
	}
	sE = m.T0[i6].(func(*base.Module, int32, int32) int32)(m, Y, i5)
	a = m.M
	B = sE
dK:
	da = 304
	if B != 0 {
		goto dL
	}
	i7 = 0
	ag = Y
	ah = i7
	ai = i7
	aj = i
	ak = d
	al = da
b:
	qv = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	ex = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = a2
	if ex == 0 {
		goto V
	}
	qw = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < qw {
		goto V
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = qx
	if qx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
V:
	if n == 0 {
		goto W
	}
	qy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qy {
		goto W
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = qz
	if qz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	qA = 0
	if s == qA {
		goto X
	}
	qB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < qB {
		goto X
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = qC
	if qC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	am = b
	an = ag
	bR = 0
	ao = ah
	bS = al
	ap = ai
	bT = g
	bU = ak
	bV = qA
	bW = aj
	bX = r
	goto j
a:
	qD = 0
	am = N
	an = O
	bR = qD
	ao = P
	bS = Q
	ap = R
	bT = S
	bU = T
	bV = qD
	bW = U
	bX = V
	goto j
Y:
	hg = 0
	N = ha
	O = hg
	P = hg
	Q = hb
	R = hg
	S = hc
	T = hd
	U = he
	V = hf
	goto a
Z:
	qu = 0
	ag = qu
	ah = g8
	ai = qu
	aj = i
	ak = d
	al = g9
	goto b
bc:
	g8 = 0
	g9 = 304
	goto Z
l:
	qt = 0
	ag = qt
	ah = qt
	ai = bB
	aj = i
	ak = d
	al = c0
	goto b
s:
	ag = 0
	ah = ev
	ai = ew
	aj = i
	ak = a5
	al = 306
	goto b
aa:
	ev = g7
	ew = 0
	goto s
bd:
	c0 = 307
	goto l
dM:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kA = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < kA {
		goto be
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = kB
	if kB != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kC = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < kC {
		goto bf
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = kD
	if kD != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	tD = m.G11
	if b8 == tD {
		goto bg
	}
	tE = m.G12
	if b8 == tE {
		goto bg
	}
	tF = m.G5
	if b8 != tF {
		goto dN
	}
bg:
	tG = m.G11
	kH = base.B2i32(b8 == tG)
dO:
	if kH != 0 {
		goto bh
	}
	kI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kI
	kJ = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[48])))
	fm = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[61])))
	tI = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, tH, fm, tI)
	a = m.M
	if ck == kI {
		goto dP
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kK {
		aa = ck
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = kK + 1
	aa = ck
bi:
	tM = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	tN = m.G28
	if tM == tN {
		goto dQ
	}
	a8 = aa
	dj = -2147483647
	dk = rZ
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eR
	tO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = tO
	kR = 0
	tP = Fn3502(m, a8, dk, dj, kR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = tP
	dl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dl == kR {
		goto ac
	}
	kS = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < kS {
		goto ac
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = kT
	if kT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	kU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kU {
		goto bj
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kV
	if kV != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bj:
	kW = 310
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a9 == 0 {
		ha = b
		hb = kW
		hc = g
		hd = d
		he = h
		hf = e
		goto Y
	}
	tQ = m.G11
	if a9 == tQ {
		goto bk
	}
	tR = m.G12
	if a9 == tR {
		goto bk
	}
	tS = m.G5
	if a9 != tS {
		goto dR
	}
bk:
	tT = m.G11
	dm = a9
	kZ = base.B2i32(a9 != tT)
dS:
	k0 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < k0 {
		goto bl
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = k1
	if k1 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if kZ != 0 {
		goto bh
	}
	k2 = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[48])))
	fq = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[62])))
	tW = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, tV, fq, tW)
	a = m.M
	if cm == 0 {
		goto dT
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < k3 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = k3 + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cm
	do = cm
dV:
	t0 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[63])))
	t1 = *(*int32)(unsafe.Add(a, uint32(do)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(t1)+72))
	if k6 == 0 {
		goto dW
	}
	t2 = m.T0[k6].(func(*base.Module, int32, int32) int32)(m, do, k5)
	a = m.M
	o = t2
dX:
	bE = 311
	if o == 0 {
		ha = b
		hb = bE
		hc = g
		hd = d
		he = h
		hf = e
		goto Y
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k7 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < k7 {
		goto bm
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = k8
	if k8 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
bm:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fu
	k9 = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[48])))
	fv = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[62])))
	t5 = *(*int32)(unsafe.Add(a, uint32(fv)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, t4, fv, t5)
	a = m.M
	if cn == fu {
		goto dY
	}
	la = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < la {
		ab = cn
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = la + 1
	ab = cn
bn:
	t9 = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[64])))
	ua = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	le = *(*int32)(unsafe.Add(a, uint32(ua)+72))
	if le == 0 {
		goto dZ
	}
	ub = m.T0[le].(func(*base.Module, int32, int32) int32)(m, ab, ld)
	a = m.M
	ac = ub
d0:
	if ac != 0 {
		goto d1
	}
	N = b
	O = ab
	P = o
	Q = bE
	R = 0
	S = g
	T = d
	U = h
	V = e
	goto a
m:
	if by == 0 {
		ha = b
		hb = rV
		hc = g
		hd = d
		he = v
		hf = r
		goto Y
	}
	eU = by
	goto a8
d2:
	iC = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if iA != 0 {
		goto d3
	}
	iD = iC
d4:
	sm = m.Env.PyLong_FromLong(m, iD+1)
	a = m.M
	by = sm
	goto m
dx:
	sj = m.G27
	if iy != sj {
		goto d5
	}
	yA = *(*float64)(unsafe.Add(a, uint32(ax)+8))
	sk = m.Env.PyFloat_FromDouble(m, base.F64_add(yA, float64(1)))
	a = m.M
	by = sk
	goto m
dy:
	iA = eT & 2
	iB = int32(uint32(eT) >> 3)
	if iB == 1 {
		goto d2
	}
	if iB != 2 {
		goto d6
	}
	yy = int64(*(*uint32)(unsafe.Add(a, uint32(ax)+16)))
	yz = int64(*(*uint32)(unsafe.Add(a, uint32(ax)+12)))
	q6 = yy<<30 | yz
	if iA != 0 {
		goto d7
	}
	q7 = q6
d8:
	se = m.Env.PyLong_FromLongLong(m, q7+1)
	a = m.M
	by = se
	goto m
d6:
	sf = m.G26
	sg = *(*int32)(unsafe.Add(a, uint32(sf)+48))
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	si = m.T0[sh].(func(*base.Module, int32, int32) int32)(m, ax, bx)
	a = m.M
	by = si
	goto m
d7:
	q7 = 0 - q6
	goto d8
d5:
	sl = m.Env.PyNumber_Add(m, ax, bx)
	a = m.M
	by = sl
	goto m
d3:
	iD = 0 - iC
	goto d4
dB:
	iH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iH {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = iH + 1
d9:
	eY = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < iI {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = iI + 1
ea:
	sp = m.Env.PyException_GetTraceback(m, a1)
	a = m.M
	a2 = a1
	n = eY
	s = sp
	goto dC
n:
	kz = 1
	if ir&kz != 0 {
		iq = kz
		b9 = g
		ca = d
		v = h
		r = e
		ir = 0
		goto du
	}
	goto dM
ad:
	h = fi
	e = fj
	goto n
bo:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	fi = kx
	fj = ky
	goto ad
bp:
	jK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jK {
		goto bq
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jL
	if jL != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bq:
	if jJ == 0 {
		goto eb
	}
	df = 305
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[62])))
	aA = Fn3481(m, s1)
	a = m.M
	if aA == 0 {
		c0 = df
		goto l
	}
	s2 = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[65])))
	s3 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(s3)+72))
	if jN == 0 {
		goto ec
	}
	s4 = m.T0[jN].(func(*base.Module, int32, int32) int32)(m, aA, jM)
	a = m.M
	a4 = s4
ed:
	if a4 != 0 {
		goto ee
	}
	ag = 0
	ah = aA
	ai = bB
	aj = i
	ak = d
	al = df
	goto b
T:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)+88))
	sQ = m.G54
	if e5 == e4 {
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	az = *(*int32)(unsafe.Add(a, uint32(sQ)))
	if a3 != az {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+88)) = 0
	dd = e5
eg:
	jz = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < jz {
		goto ae
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = jA
	if jA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
ae:
	jB = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	de = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = a2
	if de == 0 {
		goto af
	}
	jC = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < jC {
		goto af
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = jD
	if jD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
af:
	if n == 0 {
		goto ag
	}
	jE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jE {
		goto ag
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jF
	if jF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	if s == 0 {
		h = v
		e = r
		goto n
	}
	jG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jG {
		h = v
		e = r
		goto n
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jH
	if jH == 0 {
		kx = v
		ky = r
		goto bo
	}
	h = v
	e = r
	goto n
dD:
	iL = m.Env.PyErr_Occurred(m)
	a = m.M
	if iL == 0 {
		goto eh
	}
	ss = m.G15
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	su = m.Env.PyErr_GivenExceptionMatches(m, iL, st)
	a = m.M
	if su == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eh:
	e0 = Fn3501(m, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e0
	if e0 == 0 {
		goto T
	}
	ay = e0
	goto dF
dG:
	c9 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < iM {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = iM + 1
ei:
	iN = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < iN {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = iN + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	iO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iO {
		goto br
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iP
	if iP != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
br:
	cc = c9
	bz = e1
	iQ = b + 16
	iR = 2
	goto dH
dI:
	i3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i3 == 0 {
		goto ek
	}
	sz = m.G15
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	sB = m.Env.PyErr_GivenExceptionMatches(m, i3, sA)
	a = m.M
	if sB == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ek:
	i4 = Fn3501(m, e2)
	a = m.M
	if i4 == 0 {
		goto bc
	}
	Y = i4
	goto bb
dJ:
	sF = m.Env.PyObject_GetAttr(m, Y, i5)
	a = m.M
	B = sF
	goto dK
dL:
	i8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < i8 {
		goto bs
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = i9
	if i9 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bs:
	sG = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[66])))
	sH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(sH)+72))
	if jb == 0 {
		goto el
	}
	sI = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, i, ja)
	a = m.M
	bA = sI
em:
	if bA == 0 {
		g8 = B
		g9 = da
		goto Z
	}
	sK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	sL = m.G28
	if sK == sL {
		goto en
	}
	jg = 0
	ce = B
	jh = -2147483647
	ji = rX
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jg
	jj = 0
	C = Fn3502(m, ce, ji, jh, jj)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dc == jj {
		goto ah
	}
	jk = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < jk {
		goto ah
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = jl
	if jl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	jm = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < jm {
		goto bt
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = jn
	if jn != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bt:
	jo = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jo {
		goto bu
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jp
	if jp != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bu:
	bB = 0
	if C == bB {
		c0 = da
		goto l
	}
	sM = m.G11
	if C == sM {
		goto bv
	}
	sN = m.G12
	if C == sN {
		goto bv
	}
	sO = m.G5
	if C != sO {
		goto ep
	}
bv:
	sP = m.G11
	jJ = base.B2i32(C == sP)
	goto bp
el:
	sJ = m.Env.PyObject_GetAttr(m, i, ja)
	a = m.M
	bA = sJ
	goto em
en:
	db = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db
	e3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < jc {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = jc + 1
eq:
	jd = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < jd {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = jd + 1
er:
	je = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < je {
		goto bw
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jf
	if jf != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bw:
	jg = db
	ce = e3
	jh = 2
	ji = b + 16
	goto eo
ep:
	jq = 0
	jr = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if jq <= jr {
		jJ = jr
		goto bp
	}
	ag = 0
	ah = jq
	ai = C
	aj = i
	ak = d
	al = da
	goto b
t:
	jI = 0
	ag = jI
	ah = e4
	ai = jI
	aj = v
	ak = d
	al = 298
	goto b
ef:
	sR = *(*int32)(unsafe.Add(a, uint32(az)+4))
	js = *(*int32)(unsafe.Add(a, uint32(sR)+84))
	if js&67108864 == 0 {
		goto es
	}
	sS = Fn3499(m, a3, az)
	a = m.M
	e9 = sS
bx:
	if e9 == 0 {
		goto t
	}
by:
	jx = *(*int32)(unsafe.Add(a, uint32(a0)+88))
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+88)) = jy
	if jx == jy {
		goto ae
	}
	dd = jx
	goto eg
es:
	sT = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+84))
	if -1 < sU {
		goto u
	}
	if -1 < js {
		goto u
	}
	sV = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if sV&1073741824 == 0 {
		goto u
	}
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if sW&64 == 0 {
		goto u
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a3)+172))
	if e6 == 0 {
		goto et
	}
	jt = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	if jt < 1 {
		goto t
	}
	e7 = e6 + 16
	ju = jt
eu:
	sX = *(*int32)(unsafe.Add(a, uint32(e7)))
	if sX == az {
		goto by
	}
	jv = ju + -1
	if jv == 0 {
		goto t
	}
	e7 = e7 + 4
	ju = jv
	goto eu
u:
	sZ = m.Env.PyErr_GivenExceptionMatches(m, a3, az)
	a = m.M
	e9 = sZ
	goto bx
et:
	e8 = a3
ev:
	if e8 == 0 {
		goto ew
	}
	jw = *(*int32)(unsafe.Add(a, uint32(e8)+128))
	if jw != az {
		e8 = jw
		goto ev
	}
	goto by
ew:
	sY = m.G18
	e9 = base.B2i32(az == sY)
	goto bx
eb:
	ka = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[48])))
	ff = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[67])))
	tm = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	cj = m.Env.X_PyDict_GetItem_KnownHash(m, tl, ff, tm)
	a = m.M
	if cj == 0 {
		goto ex
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kb {
		w = cj
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = kb + 1
	w = cj
bz:
	tq = m.G11
	if w == tq {
		goto bA
	}
	tr = m.G12
	if w == tr {
		goto bA
	}
	ts = m.G5
	if w != ts {
		goto ey
	}
bA:
	tt = m.G11
	kg = base.B2i32(w == tt)
ez:
	kh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kh {
		goto bB
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ki
	if ki != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bB:
	if kg == 0 {
		bD = r
		goto ai
	}
	tu = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[56])))
	if g == kj {
		goto eA
	}
	kk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	tv = m.G26
	if kk != tv {
		goto eB
	}
	tw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fg = tw & 1
bC:
	if fg == 0 {
		bD = r
		goto ai
	}
eA:
	tz = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[68])))
	tA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(tA)+72))
	if ko == 0 {
		goto eC
	}
	tB = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, i, kn)
	a = m.M
	fh = tB
eD:
	if fh != 0 {
		goto eE
	}
	c0 = 308
	goto l
ec:
	s5 = m.Env.PyObject_GetAttr(m, aA, jM)
	a = m.M
	a4 = s5
	goto ed
ee:
	jO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jO {
		goto bD
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jP
	if jP != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bD:
	jQ = m.Env.PyObject_IsInstance(m, d, a4)
	a = m.M
	if jQ == -1 {
		ag = a4
		ah = 0
		ai = bB
		aj = i
		ak = d
		al = df
		goto b
	}
	jR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jR {
		goto bE
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jS
	if jS != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bE:
	if jQ == 0 {
		goto eF
	}
	s6 = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[69])))
	s7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(s7)+72))
	if jU == 0 {
		goto eG
	}
	s8 = m.T0[jU].(func(*base.Module, int32, int32) int32)(m, d, jT)
	a = m.M
	fa = s8
eH:
	if fa == 0 {
		c0 = df
		goto l
	}
	ta = *(*int32)(unsafe.Add(a, uint32(d)))
	fb = ta
	dg = fa
eI:
	if 1073741823 < fb {
		a5 = dg
		goto aj
	}
	jX = fb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jX
	if jX != 0 {
		a5 = dg
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a5 = dg
aj:
	tb = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[70])))
	Z = Fn3481(m, tc)
	a = m.M
	if Z != 0 {
		goto eJ
	}
	ev = 0
	ew = bB
	goto s
eF:
	jV = *(*int32)(unsafe.Add(a, uint32(d)))
	if jV <= 1073741823 {
		goto eK
	}
	a5 = d
	goto aj
eG:
	s9 = m.Env.PyObject_GetAttr(m, d, jT)
	a = m.M
	fa = s9
	goto eH
eK:
	jW = jV + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = jW
	fb = jW
	dg = d
	goto eI
eJ:
	td = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[71])))
	te = m.G5
	if fc == te {
		goto eL
	}
	jY = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	tf = *(*int32)(unsafe.Add(a, uint32(jY)+84))
	tg = m.G10
	if jY == tg {
		goto bF
	}
	if tf&268435456 == 0 {
		goto bF
	}
eL:
	th = m.Env.PyNumber_Remainder(m, fc, a5)
	a = m.M
	a6 = th
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	if a6 == 0 {
		ev = Z
		ew = bB
		goto s
	}
	tj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	tk = m.G28
	if tj == tk {
		goto eN
	}
	ch = 0
	dh = -2147483647
	a7 = Z
	di = rY
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a6
	ci = Fn3502(m, a7, di, dh, 0)
	a = m.M
	Fn3459(m, ch)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < j3 {
		goto bG
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = j4
	if j4 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bG:
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < j6 {
		goto bH
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = j7
	if j7 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bH:
	if ci == 0 {
		g7 = j5
		goto aa
	}
	bC = 0
	Fn3531(m, ci, bC, bC, bC)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < j8 {
		g7 = bC
		goto aa
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = j9
	if j9 != 0 {
		g7 = bC
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	ev = bC
	ew = 0
	goto s
bF:
	ti = m.Env.PyUnicode_Format(m, fc, a5)
	a = m.M
	a6 = ti
	goto eM
eN:
	cf = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jZ {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = jZ + 1
eO:
	j0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < j0 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = j0 + 1
eP:
	fd = 2
	fe = b + 16
	j1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < j1 {
		ch = cg
		dh = fd
		a7 = cf
		di = fe
		goto ak
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = j2
	if j2 != 0 {
		ch = cg
		dh = fd
		a7 = cf
		di = fe
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	ch = cg
	dh = fd
	a7 = cf
	di = fe
	goto ak
ex:
	kc = m.Env.PyErr_Occurred(m)
	a = m.M
	if kc == 0 {
		goto eQ
	}
	tn = m.G15
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	tp = m.Env.PyErr_GivenExceptionMatches(m, kc, to)
	a = m.M
	if tp == 0 {
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eQ:
	kd = Fn3501(m, ff)
	a = m.M
	if kd == 0 {
		goto bd
	}
	w = kd
	goto bz
ey:
	ke = 0
	kf = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if ke <= kf {
		kg = kf
		goto ez
	}
	ag = 0
	ah = ke
	ai = w
	aj = i
	ak = d
	al = 307
	goto b
ai:
	if n == 0 {
		goto al
	}
	kr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kr {
		goto al
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ks
	if ks != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	if a2 == 0 {
		goto am
	}
	kt = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kt {
		goto am
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ku
	if ku != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
am:
	if s == 0 {
		fi = i
		fj = bD
		goto ad
	}
	kv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kv {
		fi = i
		fj = bD
		goto ad
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kw
	if kw != 0 {
		h = i
		e = bD
		goto n
	}
	kx = i
	ky = bD
	goto bo
eB:
	tx = m.G27
	if kk == tx {
		yB = *(*float64)(unsafe.Add(a, uint32(g)+8))
		fg = base.F64_eq(yB, float64(0))
		goto bC
	}
	kl = 0
	ty = m.Env.PyObject_RichCompare(m, g, kj, int32(2))
	a = m.M
	km = Fn3618(m, ty)
	a = m.M
	if kl <= km {
		fg = km
		goto bC
	}
	g8 = kl
	g9 = 307
	goto Z
eC:
	tC = m.Env.PyObject_GetAttr(m, i, kn)
	a = m.M
	fh = tC
	goto eD
eE:
	kp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kp {
		goto bI
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kq
	if kq != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bI:
	bD = fh
	goto ai
dN:
	kE = 0
	kF = m.Env.PyObject_IsTrue(m, b8)
	a = m.M
	if kE <= kF {
		kH = kF
		goto dO
	}
	kG = 0
	N = b
	O = kG
	P = kE
	Q = 310
	R = kG
	S = g
	T = d
	U = h
	V = e
	goto a
c:
	qs = 0
	N = b
	O = qs
	P = aS
	Q = aT
	R = qs
	S = g
	T = d
	U = h
	V = e
	goto a
o:
	qr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < qr {
		bY = f
		bZ = b
		aq = bP
		ar = g
		as = d
		at = bQ
		au = h
		av = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = qr + 1
	bY = f
	bZ = b
	aq = bP
	ar = g
	as = d
	at = bQ
	au = h
	av = e
	goto k
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	fD = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ul
	lF = b + 20
	dw = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[73])))
	fE = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	um = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[74])))
	if fE != um {
		goto eR
	}
	lG = 24
eS:
	lH = *(*int32)(unsafe.Add(a, uint32(dw+lG)))
	if lH == 0 {
		goto bJ
	}
	up = m.T0[lH].(func(*base.Module, int32, int32, int32, int32) int32)(m, dw, lF, -2147483646, 0)
	a = m.M
	cr = up
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cr
	dx = 0
	bc = 313
	if cr == dx {
		aS = dx
		aT = bc
		goto c
	}
	ur = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[75])))
	bd = m.Env.X_PyType_Lookup(m, lI, lJ)
	a = m.M
	if bd == 0 {
		goto eU
	}
	us = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(us)+136))
	if lK != 0 {
		goto eV
	}
	lL = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lL {
		j = bd
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = lL + 1
	j = bd
bK:
	lO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lO
	uv = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[76])))
	be = m.Env.X_PyType_Lookup(m, lQ, lR)
	a = m.M
	if be == lO {
		goto eW
	}
	fF = *(*int32)(unsafe.Add(a, uint32(be)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(fF)+136))
	if lS != 0 {
		goto eX
	}
	lT = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lT {
		aC = be
		fH = fF
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = lT + 1
	aC = be
	fH = fF
bL:
	ux = m.G28
	if fH == ux {
		goto eY
	}
	cs = aC
	lY = -2147483648
	lZ = r2
eZ:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fK
	uy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = uy
	l = Fn3502(m, cs, lZ, lY, fK)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dy == fK {
		goto an
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < l3 {
		goto an
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = l4
	if l4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	l5 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < l5 {
		goto bM
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = l6
	if l6 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bM:
	if l == 0 {
		goto ao
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l7 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < l7 {
		goto bN
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = l8
	if l8 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ct = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	uz = *(*int32)(unsafe.Add(a, uint32(ct)+92))
	fM = uz
e0:
	bf = *(*int32)(unsafe.Add(a, uint32(fM)))
	if bf == 0 {
		goto e1
	}
	uA = m.G5
	if bf != uA {
		goto e2
	}
e1:
	l9 = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	if l9 != 0 {
		fM = l9
		goto e0
	}
	fN = 0
	cu = fN
	cv = fN
	cw = fN
e3:
	cx = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	uC = *(*int32)(unsafe.Add(a, uint32(cx)+92))
	fP = uC
e4:
	bg = *(*int32)(unsafe.Add(a, uint32(fP)))
	if bg == 0 {
		goto e5
	}
	uD = m.G5
	if bg != uD {
		goto e6
	}
e5:
	mc = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	if mc != 0 {
		fP = mc
		goto e4
	}
	fQ = 0
	bh = fQ
	dz = fQ
	bi = fQ
e7:
	mf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mf
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mf
	fS = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = uF
	mg = b + 20
	dA = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[73])))
	fT = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	uG = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[74])))
	if fT != uG {
		goto e8
	}
	mh = 24
e9:
	mi = *(*int32)(unsafe.Add(a, uint32(dA+mh)))
	if mi == 0 {
		goto bO
	}
	uJ = m.T0[mi].(func(*base.Module, int32, int32, int32, int32) int32)(m, dA, mg, -2147483646, 0)
	a = m.M
	x = uJ
fa:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dB == 0 {
		goto ap
	}
	mj = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < mj {
		goto ap
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = mk
	if mk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
ap:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dC
	if x == dC {
		cT = dC
		gO = dC
		goto fb
	}
	uL = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mm = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[75])))
	bj = m.Env.X_PyType_Lookup(m, ml, mm)
	a = m.M
	if bj == 0 {
		goto fc
	}
	uM = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(uM)+136))
	if mn != 0 {
		goto fd
	}
	mo = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mo {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = mo + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	dD = bj
ff:
	uR = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mt = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[76])))
	bk = m.Env.X_PyType_Lookup(m, ms, mt)
	a = m.M
	if bk == 0 {
		goto fg
	}
	mu = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+136))
	if mv != 0 {
		goto fh
	}
	mw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mw {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = mw + 1
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	fW = bk
	mx = mu
fj:
	uT = m.G28
	if mx == uT {
		goto fk
	}
	aD = 0
	dF = r3
	dG = -2147483648
aq:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	uU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uV = Fn3502(m, uU, dF, dG, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = uV
	if aD == f1 {
		goto ar
	}
	mC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < mC {
		goto ar
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = mD
	if mD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ar:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mE = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < mE {
		goto bP
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = mF
	if mF != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
bP:
	mG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if mH == mG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < mI {
		goto bQ
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mJ
	if mJ != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bQ:
	cz = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3475(m, cz, b+60, b+56, b+52)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	uW = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[78])))
	aE = Fn3481(m, uX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	mK = 317
	if aE != 0 {
		goto fl
	}
	bo = 0
	bp = mK
h:
	o5 = 0
	aK = bo
	aL = o5
	aM = o5
	aN = bp
e:
	xa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3459(m, xa)
	a = m.M
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ej
	Fn3459(m, aL)
	a = m.M
	Fn3459(m, aK)
	a = m.M
	Fn3459(m, ej)
	a = m.M
	xb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3459(m, xb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ej
	Fn3459(m, aM)
	a = m.M
	xc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3459(m, xc)
	a = m.M
	o6 = m.G1
	Fn3477(m, o6+50650, aN, o6+1979)
	a = m.M
	Fn3478(m, cz, b+72, b+68, b+76)
	a = m.M
	xd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = xd
	gK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gK
	xe = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = xe
	cO = m.Env.PyTuple_FromArray(m, b+16, int32(3))
	a = m.M
	if cO == ej {
		goto at
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+64))
	J = Fn3494(m, ek, cO, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	o7 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < o7 {
		goto bR
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = o8
	if o8 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	o9 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < o9 {
		goto bS
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = pa
	if pa != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bS:
	if J == 0 {
		goto at
	}
	xf = m.G11
	if J == xf {
		goto bT
	}
	xg = m.G12
	if J == xg {
		goto bT
	}
	xh = m.G5
	if J != xh {
		goto fm
	}
bT:
	xi = m.G11
	gL = base.B2i32(J == xi)
fn:
	pb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pb {
		goto bU
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pc
	if pc != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bU:
	pd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pd
	if gL < pd {
		goto at
	}
	if gL != 0 {
		goto fo
	}
	xk = m.Env.PyThreadState_Get(m)
	a = m.M
	xl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	xm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3522(m, xk, xl, gK, xm)
	a = m.M
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gM
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gM
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gM
at:
	xn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	xo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3479(m, cz, xn, xo, xp)
	a = m.M
	cR = 0
	cS = k
v:
	em = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if em == 0 {
		goto au
	}
	pp = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < pp {
		goto au
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = pq
	if pq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
au:
	cT = cR
	gO = cS
fb:
	pr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pr
	en = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if en == pr {
		goto av
	}
	ps = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < ps {
		goto av
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = pt
	if pt != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
av:
	pu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pu
	if cT == pu {
		goto aw
	}
	pv = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < pv {
		goto aw
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = pw
	if pw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
aw:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if eo == 0 {
		goto ax
	}
	px = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < px {
		goto ax
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = py
	if py != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
ax:
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pz
	pA = *(*int32)(unsafe.Add(a, uint32(cx)+88))
	xz = m.G61
	pB = 315
	if pA == pz {
		g0 = pB
		goto bV
	}
	aO = *(*int32)(unsafe.Add(a, uint32(pA)+4))
	K = *(*int32)(unsafe.Add(a, uint32(xz)))
	if aO == K {
		goto fp
	}
	xA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	pC = *(*int32)(unsafe.Add(a, uint32(xA)+84))
	if pC&67108864 == 0 {
		goto fq
	}
	xB = Fn3499(m, aO, K)
	a = m.M
	gT = xB
bW:
	if gT == 0 {
		g0 = pB
		goto bV
	}
fp:
	pJ = m.G1
	Fn3477(m, pJ+50650, 315, pJ+1979)
	a = m.M
	Fn3478(m, cx, b+76, b+68, b+72)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	pK = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < pK {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = pK + 1
fr:
	ep = 348
	xI = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[62])))
	aP = Fn3481(m, xJ)
	a = m.M
	if aP != 0 {
		goto fs
	}
	aQ = ep
	aR = 0
f:
	gX = 0
	gY = aQ
	gZ = aR
bX:
	p6 = gX
	p7 = gY
	p8 = gZ
	p9 = 0
ft:
	et = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs
	Fn3459(m, p6)
	a = m.M
	Fn3459(m, p8)
	a = m.M
	Fn3459(m, bs)
	a = m.M
	Fn3459(m, p9)
	a = m.M
	Fn3626(m, et, b+60, b+40, b+44)
	a = m.M
	Fn3478(m, et, b+64, b+52, b+56)
	a = m.M
	qa = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < qa {
		goto bY
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = qb
	if qb != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bY:
	yd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ye = *(*int32)(unsafe.Add(a, uint32(b)+40))
	yf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3479(m, et, yd, ye, yf)
	a = m.M
	yg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	yh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	yi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3522(m, et, yg, yh, yi)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bO
	g0 = p7
bV:
	qc = *(*int32)(unsafe.Add(a, uint32(cx)+92))
	eu = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = dz
	if eu == 0 {
		goto ay
	}
	qd = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < qd {
		goto ay
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = qe
	if qe != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
ay:
	if bi == 0 {
		goto az
	}
	qf = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < qf {
		goto az
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = qg
	if qg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
az:
	if bh == 0 {
		goto aA
	}
	qh = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < qh {
		goto aA
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = qi
	if qi != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aA:
	yj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3459(m, yj)
	a = m.M
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	Fn3459(m, bt)
	a = m.M
	Fn3459(m, bt)
	a = m.M
	yk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3459(m, yk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	Fn3459(m, bt)
	a = m.M
	yl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3459(m, yl)
	a = m.M
	qj = m.G1
	Fn3477(m, qj+50650, g0, qj+1979)
	a = m.M
	Fn3478(m, ct, b+72, b+68, b+76)
	a = m.M
	ym = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ym
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g1
	yn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = yn
	cZ = m.Env.PyTuple_FromArray(m, b+16, int32(3))
	a = m.M
	if cZ == bt {
		goto aB
	}
	af = Fn3494(m, j, cZ, 0)
	a = m.M
	qk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qk {
		goto bZ
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ql
	if ql != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bZ:
	qm = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < qm {
		goto b0
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = qn
	if qn != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
b0:
	if af == 0 {
		goto aB
	}
	yo = m.G11
	if af == yo {
		goto b1
	}
	yp = m.G12
	if af == yp {
		goto b1
	}
	yq = m.G5
	if af != yq {
		goto fu
	}
b1:
	yr = m.G11
	g2 = base.B2i32(af == yr)
fv:
	qo = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < qo {
		goto b2
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = qp
	if qp != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
b2:
	if g2 < 0 {
		goto aB
	}
	if g2 != 0 {
		goto fw
	}
	yt = m.Env.PyThreadState_Get(m)
	a = m.M
	yu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	yv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3522(m, yt, yu, g1, yv)
	a = m.M
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g3
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g3
aB:
	Fn3479(m, ct, cw, cv, cu)
	a = m.M
	g4 = bt
	g5 = gO
b3:
	qq = 0
	am = b
	an = qq
	bR = l
	ao = g4
	bS = bc
	ap = qq
	bT = g
	bU = d
	bV = g5
	bW = h
	bX = e
	goto j
b4:
	fC = 0
	N = b
	O = fC
	P = fC
	Q = 310
	R = fC
	S = g
	T = d
	U = h
	V = e
	goto a
dP:
	kL = m.Env.PyErr_Occurred(m)
	a = m.M
	if kL == 0 {
		goto fx
	}
	tJ = m.G15
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	tL = m.Env.PyErr_GivenExceptionMatches(m, kL, tK)
	a = m.M
	if tL == 0 {
		goto b4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fx:
	kM = Fn3501(m, fm)
	a = m.M
	if kM == 0 {
		goto b4
	}
	aa = kM
	goto bi
dQ:
	fn = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fn
	cl = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < kN {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = kN + 1
fy:
	kO = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kO {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = kO + 1
fz:
	fo = 2
	fp = b + 16
	kP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kP {
		a8 = cl
		dj = fo
		dk = fp
		goto ab
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kQ
	if kQ != 0 {
		a8 = cl
		dj = fo
		dk = fp
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	a8 = cl
	dj = fo
	dk = fp
	goto ab
dR:
	kX = 0
	kY = m.Env.PyObject_IsTrue(m, a9)
	a = m.M
	if kY < kX {
		aS = kX
		aT = kW
		goto c
	}
	tU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dm = tU
	kZ = base.B2i32(kY == 0)
	goto dS
dT:
	k4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k4 == 0 {
		goto b5
	}
	tX = m.G15
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = m.Env.PyErr_GivenExceptionMatches(m, k4, tY)
	a = m.M
	if tZ != 0 {
		goto fA
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dn
	N = b
	O = dn
	P = dn
	Q = 311
	R = dn
	S = g
	T = d
	U = h
	V = e
	goto a
b5:
	fr = Fn3501(m, fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fr
	if fr != 0 {
		do = fr
		goto dV
	}
	fs = 0
	N = b
	O = fs
	P = fs
	Q = 311
	R = fs
	S = g
	T = d
	U = h
	V = e
	goto a
fA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b5
dW:
	t3 = m.Env.PyObject_GetAttr(m, do, k5)
	a = m.M
	o = t3
	goto dX
dY:
	lb = m.Env.PyErr_Occurred(m)
	a = m.M
	if lb == 0 {
		goto fB
	}
	t6 = m.G15
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	t8 = m.Env.PyErr_GivenExceptionMatches(m, lb, t7)
	a = m.M
	if t8 == 0 {
		aS = o
		aT = bE
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fB:
	lc = Fn3501(m, fv)
	a = m.M
	if lc == 0 {
		aS = o
		aT = bE
		goto c
	}
	ab = lc
	goto bn
dZ:
	uc = m.Env.PyObject_GetAttr(m, ab, ld)
	a = m.M
	ac = uc
	goto d0
d1:
	lf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lf {
		goto b6
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lg
	if lg != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b6:
	ud = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ue = m.G28
	if ud == ue {
		goto fC
	}
	ba = ac
	dp = -2147483647
	dq = 0
	dr = r0
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dq
	ll = 0
	uf = Fn3502(m, ba, dr, dp, ll)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uf
	ds = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ds == ll {
		goto aD
	}
	lm = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < lm {
		goto aD
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = ln
	if ln != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aD:
	lo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lp {
		goto b7
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lq
	if lq != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
b7:
	ug = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ug != 0 {
		goto fD
	}
	N = b
	O = 0
	P = o
	Q = bE
	R = lo
	S = g
	T = d
	U = h
	V = e
	goto a
fC:
	bF = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	co = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	lh = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < lh {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = lh + 1
fE:
	li = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < li {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = li + 1
fF:
	fw = 2
	fx = b + 16
	lj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < lj {
		ba = co
		dp = fw
		dq = bF
		dr = fx
		goto aC
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = lk
	if lk != 0 {
		ba = co
		dp = fw
		dq = bF
		dr = fx
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	ba = co
	dp = fw
	dq = bF
	dr = fx
	goto aC
fD:
	uh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ui = m.G28
	if uh == ui {
		goto fG
	}
	aB = 0
	bb = o
	dt = -2147483646
	du = r1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	uj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = uj
	lv = 0
	uk = Fn3502(m, bb, du, dt, lv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = uk
	if aB == lv {
		goto aF
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lw {
		goto aF
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lx
	if lx != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aF:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ly = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < ly {
		goto b8
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = lz
	if lz != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
b8:
	lA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lB {
		goto b9
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lC
	if lC != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
b9:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dv == 0 {
		aS = lA
		aT = bE
		goto c
	}
	lD = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < lD {
		goto ca
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = lE
	if lE != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
ca:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fB
	bP = fB
	bQ = fB
	goto o
fG:
	cp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	lr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < lr {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = lr + 1
fH:
	ls = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ls {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = ls + 1
fI:
	fy = 3
	fz = b + 16
	lt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lt {
		aB = cq
		bb = cp
		dt = fy
		du = fz
		goto aE
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lu
	if lu != 0 {
		aB = cq
		bb = cp
		dt = fy
		du = fz
		goto aE
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aB = cq
	bb = cp
	dt = fy
	du = fz
	goto aE
bJ:
	uq = m.Env.PyObject_VectorcallDict(m, dw, lF, int32(-2147483646), int32(0))
	a = m.M
	cr = uq
	goto eT
eR:
	un = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+85)))
	if un&8 == 0 {
		goto bJ
	}
	uo = *(*int32)(unsafe.Add(a, uint32(fE)+28))
	lG = uo
	goto eS
eV:
	lN = m.T0[lK].(func(*base.Module, int32, int32, int32) int32)(m, bd, cr, lI)
	a = m.M
	if lN == 0 {
		aS = dx
		aT = bc
		goto c
	}
	j = lN
	goto bK
eU:
	ut = m.G4
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	m.Env.PyErr_SetObject(m, uu, lJ)
	a = m.M
	lM = 0
	N = b
	O = lM
	P = dx
	Q = bc
	R = lM
	S = g
	T = d
	U = h
	V = e
	goto a
fw:
	yw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3459(m, yw)
	a = m.M
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g6
	Fn3459(m, g1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g6
	yx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3459(m, yx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g6
	Fn3479(m, ct, cw, cv, cu)
	a = m.M
	bP = l
	bQ = gO
	goto o
cb:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cP == 0 {
		goto fJ
	}
	pe = 0
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[79])))
	cQ = Fn3494(m, cP, xw, pe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cQ
	pf = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < pf {
		goto cc
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = pg
	if pg != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
cc:
	ph = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ph
	if cQ == ph {
		cR = pe
		cS = k
		goto v
	}
	pi = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < pi {
		goto cd
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = pj
	if pj != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
fJ:
	Fn3459(m, bi)
	a = m.M
	Fn3459(m, dz)
	a = m.M
	Fn3459(m, bh)
	a = m.M
	Fn3459(m, cw)
	a = m.M
	Fn3459(m, cv)
	a = m.M
	Fn3459(m, cu)
	a = m.M
	pk = 0
	xx = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[79])))
	el = Fn3494(m, j, xy, pk)
	a = m.M
	pl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < pl {
		goto ce
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = pm
	if pm != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ce:
	if el == 0 {
		g4 = pk
		g5 = k
		goto b3
	}
	pn = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < pn {
		bP = l
		bQ = k
		goto o
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = po
	if po != 0 {
		bP = l
		bQ = k
		goto o
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	bP = l
	bQ = k
	goto o
i:
	w7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	w9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	Fn3479(m, bK, w7, w8, w9)
	a = m.M
	bo = bJ
	bp = bN
	goto h
w:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gF
	wX = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[80])))
	ae = Fn3481(m, wY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	oW = 344
	if ae == gF {
		bo = gF
		bp = oW
		goto h
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	w0 = m.G28
	if wZ == w0 {
		goto fK
	}
	ee = -2147483646
	bn = ae
	ef = r8
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	w1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w1
	gJ = 0
	w2 = Fn3502(m, bn, ef, ee, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w2
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3459(m, w3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gJ
	o1 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < o1 {
		goto cf
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = o2
	if o2 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cf:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if eh == eg {
		aK = gJ
		aL = eg
		aM = eg
		aN = oW
		goto e
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < o3 {
		goto cg
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = o4
	if o4 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
cg:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ei
	w4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3459(m, w4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ei
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3459(m, w5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ei
	w6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3459(m, w6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	goto cb
g:
	wU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	wV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3479(m, bm, wU, wV, wW)
	a = m.M
	goto w
ch:
	m.Env.X_Py_Dealloc(m, oU)
	a = m.M
	bm = oV
	goto g
x:
	wL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3459(m, wL)
	a = m.M
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	Fn3459(m, d9)
	a = m.M
	Fn3459(m, I)
	a = m.M
	Fn3459(m, I)
	a = m.M
	wM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3459(m, wM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	wN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3459(m, wN)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ea
	if ea == I {
		ec = I
		goto ci
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gD
	oL = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < oL {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = oL + 1
fL:
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+20))
	if eb == 0 {
		ec = I
		goto ci
	}
	oM = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < oM {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = oM + 1
fM:
	ec = eb
ci:
	oN = b + 40
	oO = b + 48
	wO = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[81])))
	cN = Fn3481(m, wP)
	a = m.M
	if cN != 0 {
		goto fN
	}
	bJ = ec
	bK = p
	bL = oN
	bM = oO
	bN = 321
	goto i
p:
	wE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	wF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3479(m, cz, wE, wF, wG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	cL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cL == 0 {
		goto fO
	}
	oB = 0
	wH = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[79])))
	cM = Fn3494(m, cL, wI, oB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cM
	oC = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < oC {
		goto cj
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = oD
	if oD != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
cj:
	oE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oE
	if cM == oE {
		cR = oB
		cS = k
		goto v
	}
	oF = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < oF {
		goto ck
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = oG
	if oG != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
fO:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gC
	Fn3479(m, cx, bi, dz, bh)
	a = m.M
	Fn3479(m, ct, cw, cv, cu)
	a = m.M
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[79])))
	d8 = Fn3494(m, j, wK, gC)
	a = m.M
	oH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < oH {
		goto cl
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = oI
	if oI != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cl:
	if d8 == 0 {
		g4 = gC
		g5 = k
		goto b3
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < oJ {
		bY = f
		bZ = b
		aq = l
		ar = g
		as = d
		at = k
		au = h
		av = e
		goto k
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = oK
	if oK != 0 {
		bY = f
		bZ = b
		aq = l
		ar = g
		as = d
		at = k
		au = h
		av = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	bY = f
	bZ = b
	aq = l
	ar = g
	as = d
	at = k
	au = h
	av = e
	goto k
q:
	oA = 0
	aK = oA
	aL = m5
	aM = oA
	aN = cK
	goto e
cm:
	nQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < nQ {
		goto cn
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = nR
	if nR != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cn:
	if nP == 0 {
		goto co
	}
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3475(m, G, b+40, b+44, b+48)
	a = m.M
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gn
	vT = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[82])))
	cE = Fn3481(m, vU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cE
	if cE == gn {
		goto cp
	}
	vV = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	vW = m.G28
	if vV != vW {
		dV = -2147483646
		dW = r5
		goto aH
	}
	gp = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	nS = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < nS {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = nS + 1
fP:
	nT = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < nT {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(gq))) = nT + 1
fQ:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gq
	gs = 3
	gt = b + 16
	nU = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < nU {
		dV = gs
		dW = gt
		goto aH
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = nV
	if nV != 0 {
		dV = gs
		dW = gt
		goto aH
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
	dV = gs
	dW = gt
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	vX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = vX
	vY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nW = 0
	dX = Fn3502(m, vY, dW, dV, nW)
	a = m.M
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3459(m, vZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nW
	gu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nX = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < nX {
		goto cq
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = nY
	if nY != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
cq:
	nZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nZ
	if dX == nZ {
		goto cp
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < n0 {
		goto cr
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = n1
	if n1 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
cr:
	n2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n2 {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n2 + 1
fR:
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3479(m, G, v0, v1, v2)
	a = m.M
	goto p
aI:
	aK = gk
	aL = 0
	aM = gl
	aN = gm
	goto e
cs:
	nc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < nc {
		goto ct
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = nd
	if nd != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ct:
	if nb != 0 {
		goto fS
	}
	vq = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[83])))
	E = Fn3481(m, vr)
	a = m.M
	if E == 0 {
		cK = dM
		goto q
	}
	vs = m.G11
	if E == vs {
		goto cu
	}
	vt = m.G12
	if E == vt {
		goto cu
	}
	vu = m.G5
	if E != vu {
		goto fT
	}
cu:
	vv = m.G11
	ng = base.B2i32(E == vv)
fU:
	nh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < nh {
		goto cv
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ni
	if ni != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cv:
	if ng == 0 {
		goto fV
	}
fS:
	nj = 326
	vw = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[83])))
	F = Fn3481(m, vx)
	a = m.M
	if F == 0 {
		cK = nj
		goto q
	}
	vy = m.G11
	if F == vy {
		goto cw
	}
	vz = m.G12
	if F == vz {
		goto cw
	}
	vA = m.G5
	if F != vA {
		goto fW
	}
cw:
	vB = m.G11
	nP = base.B2i32(F == vB)
	goto cm
y:
	na = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = na
	cR = x
	cS = na
	goto v
fc:
	uP = m.G4
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	m.Env.PyErr_SetObject(m, uQ, mm)
	a = m.M
	goto y
ao:
	fV = 0
	mp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < mp {
		aS = fV
		aT = bc
		goto c
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = mq
	if mq != 0 {
		aS = fV
		aT = bc
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	mr = 0
	N = b
	O = mr
	P = fV
	Q = bc
	R = mr
	S = g
	T = d
	U = h
	V = e
	goto a
eW:
	uN = m.G4
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	m.Env.PyErr_SetObject(m, uO, lR)
	a = m.M
	goto ao
eX:
	fG = m.T0[lS].(func(*base.Module, int32, int32, int32) int32)(m, be, lP, lQ)
	a = m.M
	if fG == 0 {
		goto ao
	}
	uw = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	aC = fG
	fH = uw
	goto bL
eY:
	fI = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	lU = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < lU {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = lU + 1
fX:
	lV = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < lV {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = lV + 1
fY:
	lW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lW {
		goto cx
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lX
	if lX != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cx:
	cs = fJ
	lY = 1
	lZ = b + 16
	goto eZ
e2:
	ma = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ma {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ma + 1
fZ:
	fO = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < mb {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = mb + 1
f0:
	uB = m.Env.PyException_GetTraceback(m, bf)
	a = m.M
	cu = uB
	cv = bf
	cw = fO
	goto e3
e6:
	md = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < md {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = md + 1
f1:
	fR = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	me = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < me {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = me + 1
f2:
	uE = m.Env.PyException_GetTraceback(m, bg)
	a = m.M
	bh = uE
	dz = bg
	bi = fR
	goto e7
bO:
	uK = m.Env.PyObject_VectorcallDict(m, dA, mg, int32(-2147483646), int32(0))
	a = m.M
	x = uK
	goto fa
e8:
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+85)))
	if uH&8 == 0 {
		goto bO
	}
	uI = *(*int32)(unsafe.Add(a, uint32(fT)+28))
	mh = uI
	goto e9
fd:
	fU = m.T0[mn].(func(*base.Module, int32, int32, int32) int32)(m, bj, x, ml)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fU
	if fU != 0 {
		dD = fU
		goto ff
	}
	cR = x
	cS = 0
	goto v
as:
	m8 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < m8 {
		goto y
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = m9
	if m9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	goto y
fg:
	vo = m.G4
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	m.Env.PyErr_SetObject(m, vp, mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto as
fh:
	dE = m.T0[mv].(func(*base.Module, int32, int32, int32) int32)(m, bk, x, ms)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dE
	if dE == 0 {
		goto as
	}
	uS = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	fW = dE
	mx = uS
	goto fj
fk:
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	my = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < my {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = my + 1
f3:
	mz = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < mz {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = mz + 1
f4:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fX
	fZ = 1
	f0 = b + 16
	mA = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < mA {
		aD = cy
		dF = f0
		dG = fZ
		goto aq
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = mB
	if mB != 0 {
		aD = cy
		dF = f0
		dG = fZ
		goto aq
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
	aD = cy
	dF = f0
	dG = fZ
	goto aq
fl:
	uY = m.G11
	if aE == uY {
		goto cy
	}
	uZ = m.G12
	if aE == uZ {
		goto cy
	}
	u0 = m.G5
	if aE != u0 {
		goto f5
	}
cy:
	u1 = m.G11
	mM = base.B2i32(aE != u1)
	dI = aE
f6:
	mN = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < mN {
		goto cz
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = mO
	if mO != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
cz:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f3
	if mM != 0 {
		goto f7
	}
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3475(m, p, b+48, b+44, b+40)
	a = m.M
	u3 = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[84])))
	mP = Fn3481(m, u4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mP
	if mP == 0 {
		d9 = f3
		goto x
	}
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[85])))
	aF = Fn3481(m, u6)
	a = m.M
	if aF == 0 {
		d9 = f3
		goto x
	}
	u7 = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[86])))
	u8 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(u8)+72))
	if mR == 0 {
		goto f8
	}
	u9 = m.T0[mR].(func(*base.Module, int32, int32) int32)(m, aF, mQ)
	a = m.M
	bG = u9
f9:
	if bG != 0 {
		goto ga
	}
	d9 = aF
	goto x
f5:
	dH = 0
	mL = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	if mL < dH {
		aK = dH
		aL = dH
		aM = dH
		aN = mK
		goto e
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mM = base.B2i32(mL == 0)
	dI = u2
	goto f6
f7:
	dM = 324
	m5 = 0
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[87])))
	D = Fn3481(m, vj)
	a = m.M
	if D == m5 {
		cK = dM
		goto q
	}
	vk = m.G11
	if D == vk {
		goto cA
	}
	vl = m.G12
	if D == vl {
		goto cA
	}
	vm = m.G5
	if D != vm {
		goto gb
	}
cA:
	vn = m.G11
	nb = base.B2i32(D == vn)
	goto cs
f8:
	va = m.Env.PyObject_GetAttr(m, aF, mQ)
	a = m.M
	bG = va
	goto f9
ga:
	mS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < mS {
		goto cB
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = mT
	if mT != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cB:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	vb = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	vc = m.G28
	if vb != vc {
		cB = 0
		dJ = -2147483645
		dK = r4
		goto aJ
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	mU = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mU {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = mU + 1
gc:
	mV = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < mV {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = mV + 1
gd:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f5
	f7 = 4
	f8 = b + 16
	mW = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < mW {
		cB = cA
		dJ = f7
		dK = f8
		goto aJ
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = mX
	if mX != 0 {
		cB = cA
		dJ = f7
		dK = f8
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
	cB = cA
	dJ = f7
	dK = f8
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bG
	vd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ve = Fn3502(m, vd, dK, dJ, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ve
	Fn3459(m, cB)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < mY {
		goto cC
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = mZ
	if mZ != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cC:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m0 = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < m0 {
		goto cD
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = m1
	if m1 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
cD:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ga
	dL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dL == ga {
		d9 = ga
		goto x
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < m2 {
		goto cE
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = m3
	if m3 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	m4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < m4 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = m4 + 1
ge:
	vf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	vg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	vh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3479(m, p, vf, vg, vh)
	a = m.M
	goto p
gb:
	m6 = 0
	m7 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if m6 <= m7 {
		nb = m7
		goto cs
	}
	gk = D
	gl = m6
	gm = dM
	goto aI
fV:
	vC = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[67])))
	aG = Fn3481(m, vD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	gb = 340
	if aG == 0 {
		cK = gb
		goto q
	}
	vE = m.G11
	if aG == vE {
		goto cF
	}
	vF = m.G12
	if aG == vF {
		goto cF
	}
	vG = m.G5
	if aG != vG {
		goto gf
	}
cF:
	vH = m.G11
	dN = aG
	no = base.B2i32(aG != vH)
gg:
	np = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < np {
		goto cG
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = nq
	if nq != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
cG:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dO
	if no != 0 {
		goto w
	}
	vJ = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[56])))
	nr = Fn3656(m, e, vK)
	a = m.M
	if nr < 0 {
		bo = dO
		bp = gb
		goto h
	}
	if nr == 0 {
		goto w
	}
	vL = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[88])))
	ns = Fn3481(m, vM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ns
	dP = 341
	if ns == 0 {
		bo = dO
		bp = dP
		goto h
	}
	vN = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[89])))
	ad = Fn3481(m, vO)
	a = m.M
	if ad == 0 {
		bo = dO
		bp = dP
		goto h
	}
	nt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nt {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = nt + 1
gh:
	nu = 0
	nv = Fn3633(m, ad, e)
	a = m.M
	if nu <= nv {
		goto gi
	}
	aK = nu
	aL = e
	aM = ad
	aN = dP
	goto e
fT:
	ne = 0
	nf = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if nf < ne {
		gk = E
		gl = ne
		gm = dM
		goto aI
	}
	ng = nf
	goto fU
fW:
	nk = 0
	nl = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if nk <= nl {
		nP = nl
		goto cm
	}
	gk = F
	gl = nk
	gm = nj
	goto aI
gf:
	nm = 0
	nn = m.Env.PyObject_IsTrue(m, aG)
	a = m.M
	if nn < nm {
		bo = nm
		bp = gb
		goto h
	}
	vI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dN = vI
	no = base.B2i32(nn == 0)
	goto gg
gi:
	if nv == 0 {
		goto gj
	}
	nw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if nw < 1073741824 {
		gc = ad
		ny = nw
		goto cH
	}
	gd = ad
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gd
	nz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nz {
		goto cJ
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = nA
	if nA != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cJ:
	nB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < nB {
		goto cK
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = nC
	if nC != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cK:
	ge = *(*int32)(unsafe.Add(a, uint32(b)+76))
	vP = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	vQ = m.G28
	if vP != vQ {
		cD = 0
		dQ = -2147483645
		dR = r7
		goto aK
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	nD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < nD {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = nD + 1
gk:
	nE = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < nE {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = nE + 1
gl:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gf
	gh = 4
	gi = b + 16
	nF = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < nF {
		cD = cC
		dQ = gh
		dR = gi
		goto aK
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = nG
	if nG != 0 {
		cD = cC
		dQ = gh
		dR = gi
		goto aK
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
	cD = cC
	dQ = gh
	dR = gi
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cD
	dS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dS
	vR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	vS = Fn3502(m, vR, dR, dQ, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vS
	Fn3459(m, cD)
	a = m.M
	nH = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < nH {
		goto cL
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = nI
	if nI != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
cL:
	nJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nJ
	gj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nK = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < nK {
		goto cM
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = nL
	if nL != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
cM:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dU == dT {
		aK = nJ
		aL = dT
		aM = dT
		aN = dP
		goto e
	}
	nM = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < nM {
		goto cN
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = nN
	if nN != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	nO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < nO {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = nO + 1
	goto p
cH:
	*(*int32)(unsafe.Add(a, uint32(gc))) = ny + 1
	gd = gc
	goto cI
gj:
	nx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nx {
		gd = e
		goto cI
	}
	gc = e
	ny = nx
	goto cH
co:
	we = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[87])))
	aI = Fn3481(m, wf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	oc = 332
	if aI == 0 {
		cK = oc
		goto q
	}
	wg = m.G11
	if aI == wg {
		goto cO
	}
	wh = m.G12
	if aI == wh {
		goto cO
	}
	wi = m.G5
	if aI != wi {
		goto gm
	}
cO:
	wj = m.G11
	oe = base.B2i32(aI != wj)
	d2 = aI
gn:
	of = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < of {
		goto cP
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = og
	if og != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if oe != 0 {
		goto w
	}
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3475(m, q, b+48, b+44, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	wl = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[90])))
	aJ = Fn3481(m, wm)
	a = m.M
	if aJ != 0 {
		goto gp
	}
	wn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	oq = wn
gq:
	Fn3459(m, oq)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	Fn3459(m, H)
	a = m.M
	Fn3459(m, H)
	a = m.M
	ww = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3459(m, ww)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	Fn3459(m, H)
	a = m.M
	wx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3459(m, wx)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	if cI == H {
		goto aL
	}
	gA = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gA
	or = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < or {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = or + 1
gr:
	d6 = *(*int32)(unsafe.Add(a, uint32(cI)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d6
	if d6 == 0 {
		goto aL
	}
	os = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < os {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = os + 1
aL:
	ot = b + 40
	ou = b + 48
	wy = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[81])))
	cJ = Fn3481(m, wz)
	a = m.M
	if cJ != 0 {
		goto gs
	}
	bJ = cI
	bK = q
	bL = ot
	bM = ou
	bN = 336
	goto i
cp:
	v3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3459(m, v3)
	a = m.M
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	Fn3459(m, aH)
	a = m.M
	Fn3459(m, aH)
	a = m.M
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3459(m, v4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	v5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3459(m, v5)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(G)+88))
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dY
	if dY == aH {
		bH = gn
		goto aM
	}
	cF = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	n3 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < n3 {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = n3 + 1
gt:
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dZ
	if dZ == 0 {
		bH = cF
		goto aM
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < n4 {
		bH = cF
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = n4 + 1
	bH = cF
aM:
	n5 = b + 48
	n6 = b + 40
	v6 = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[81])))
	cG = Fn3481(m, v7)
	a = m.M
	if cG == 0 {
		bJ = bH
		bK = G
		bL = n5
		bM = n6
		bN = 330
		goto i
	}
	v8 = Fn3521(m, bH, cG)
	a = m.M
	n7 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < n7 {
		goto cQ
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = n8
	if n8 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cQ:
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	wa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3522(m, G, bH, v9, wa)
	a = m.M
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gv
	if v8 == 0 {
		bJ = gv
		bK = G
		bL = n5
		bM = n6
		bN = 328
		goto i
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(G)+88))
	n9 = 0
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = n9
	if d0 == n9 {
		goto aN
	}
	oa = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < oa {
		goto aN
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = ob
	if ob != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
aN:
	wb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	wc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3479(m, G, wb, wc, wd)
	a = m.M
	goto co
gm:
	d1 = 0
	od = m.Env.PyObject_IsTrue(m, aI)
	a = m.M
	if od < d1 {
		aK = d1
		aL = d1
		aM = d1
		aN = oc
		goto e
	}
	wk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	oe = base.B2i32(od == 0)
	d2 = wk
	goto gn
gp:
	wo = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	wp = m.G28
	if wo == wp {
		goto gu
	}
	bl = aJ
	d3 = -2147483646
	d4 = r6
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	wq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = wq
	gz = 0
	wr = Fn3502(m, bl, d4, d3, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = wr
	ws = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3459(m, ws)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gz
	ol = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ol {
		goto cR
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = om
	if om != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cR:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d5 == 0 {
		oq = gz
		goto gq
	}
	on = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < on {
		goto cS
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = oo
	if oo != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	op = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < op {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = op + 1
gv:
	Fn3459(m, 0)
	a = m.M
	wt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	wu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3479(m, q, wt, wu, wv)
	a = m.M
	goto p
gu:
	gw = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gw
	cH = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	oh = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < oh {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = oh + 1
gw:
	oi = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < oi {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = oi + 1
gx:
	gx = 3
	gy = b + 16
	oj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < oj {
		bl = cH
		d3 = gx
		d4 = gy
		goto aO
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ok
	if ok != 0 {
		bl = cH
		d3 = gx
		d4 = gy
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	bl = cH
	d3 = gx
	d4 = gy
	goto aO
gs:
	wA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	wB = Fn3521(m, wA, cJ)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ov {
		goto cT
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ow
	if ow != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
cT:
	wC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	wD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3522(m, q, wC, cI, wD)
	a = m.M
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gB
	if wB == 0 {
		bJ = gB
		bK = q
		bL = ot
		bM = ou
		bN = 334
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+88))
	ox = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = ox
	if d7 == ox {
		bm = q
		goto g
	}
	oy = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < oy {
		bm = q
		goto g
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = oz
	if oz == 0 {
		oU = d7
		oV = q
		goto ch
	}
	bm = q
	goto g
fN:
	wQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	wR = Fn3521(m, wQ, cN)
	a = m.M
	oP = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < oP {
		goto cU
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = oQ
	if oQ != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
cU:
	wS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	wT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3522(m, p, wS, wT, ec)
	a = m.M
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gE
	if wR == 0 {
		bJ = gE
		bK = p
		bL = oN
		bM = oO
		bN = 319
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(p)+88))
	oR = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = oR
	if ed == oR {
		bm = p
		goto g
	}
	oS = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < oS {
		bm = p
		goto g
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = oT
	if oT != 0 {
		bm = p
		goto g
	}
	oU = ed
	oV = p
	goto ch
fK:
	gG = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gG
	bI = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	oX = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < oX {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(gG))) = oX + 1
gy:
	oY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < oY {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = oY + 1
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	gH = 3
	gI = b + 16
	oZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < oZ {
		ee = gH
		bn = bI
		ef = gI
		goto aG
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = o0
	if o0 != 0 {
		ee = gH
		bn = bI
		ef = gI
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ee = gH
	bn = bI
	ef = gI
	goto aG
fo:
	xq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3459(m, xq)
	a = m.M
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gN
	Fn3459(m, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gN
	xr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3459(m, xr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gN
	xs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	xt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3479(m, cz, xs, xt, xu)
	a = m.M
	goto cb
fm:
	xj = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	gL = xj
	goto fn
fq:
	xC = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	xD = *(*int32)(unsafe.Add(a, uint32(xC)+84))
	if -1 < xD {
		goto z
	}
	if -1 < pC {
		goto z
	}
	xE = *(*int32)(unsafe.Add(a, uint32(aO)+84))
	if xE&1073741824 == 0 {
		goto z
	}
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if xF&64 == 0 {
		goto z
	}
	pD = 1
	if aO == K {
		cU = pD
		goto r
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aO)+172))
	if gP == 0 {
		goto gA
	}
	pE = *(*int32)(unsafe.Add(a, uint32(gP)+8))
	if 1 <= pE {
		goto gB
	}
	pI = 0
gC:
	gT = pI
	goto bW
z:
	xH = m.Env.PyErr_GivenExceptionMatches(m, aO, K)
	a = m.M
	gT = xH
	goto bW
r:
	pI = cU
	goto gC
gA:
	gS = aO
gD:
	if gS == 0 {
		goto gE
	}
	pH = *(*int32)(unsafe.Add(a, uint32(gS)+128))
	if pH != K {
		gS = pH
		goto gD
	}
	cU = pD
	goto r
gB:
	gQ = gP + 16
	gR = pE + -1
gF:
	pF = *(*int32)(unsafe.Add(a, uint32(gQ)))
	pG = base.B2i32(pF == K)
	if pF == K {
		cU = pG
		goto r
	}
	if gR != 0 {
		gQ = gQ + 4
		gR = gR + -1
		goto gF
	}
	cU = pG
	goto r
gE:
	xG = m.G18
	cU = base.B2i32(K == xG)
	goto r
fs:
	xK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[69])))
	xL = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	pM = *(*int32)(unsafe.Add(a, uint32(xL)+72))
	if pM == 0 {
		goto gG
	}
	xM = m.T0[pM].(func(*base.Module, int32, int32) int32)(m, aP, pL)
	a = m.M
	y = xM
gH:
	if y != 0 {
		goto gI
	}
	gX = aP
	gY = ep
	gZ = 0
	goto bX
gG:
	xN = m.Env.PyObject_GetAttr(m, aP, pL)
	a = m.M
	y = xN
	goto gH
gI:
	pN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < pN {
		goto cV
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = pO
	if pO != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cV:
	pP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < pP {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = pP + 1
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	xO = m.G1
	xP = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	eq = 0
	L = m.Env.PyObject_VectorcallMethod(m, xP, b+16, int32(-2147483646), eq)
	a = m.M
	pQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < pQ {
		goto aP
	}
	gU = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gU
	if gU != 0 {
		pS = gU
		goto gK
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	pR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < pR {
		goto aP
	}
	pS = pR
gK:
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = pT
	if pT != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aP:
	if L == 0 {
		aQ = ep
		aR = eq
		goto f
	}
	xQ = m.G11
	if L == xQ {
		goto cW
	}
	xR = m.G12
	if L == xR {
		goto cW
	}
	xS = m.G5
	if L != xS {
		goto gL
	}
cW:
	xT = m.G11
	pW = base.B2i32(L == xT)
gM:
	pX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < pX {
		goto cX
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = pY
	if pY != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
cX:
	if pW != 0 {
		goto gN
	}
	gV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	xU = m.G10
	if gV != xU {
		goto gO
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < pZ {
		br = f
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = pZ + 1
	br = f
cY:
	cV = 349
	x6 = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[92])))
	cW = m.Env.PyUnicode_Concat(m, x7, br)
	a = m.M
	if cW != 0 {
		goto gP
	}
	p6 = 0
	p7 = cV
	p8 = eq
	p9 = br
	goto ft
gL:
	pU = 0
	pV = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if pU <= pV {
		pW = pV
		goto gM
	}
	gX = pU
	gY = ep
	gZ = L
	goto bX
gN:
	ya = m.Env.PyThreadState_Get(m)
	a = m.M
	yb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	yc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3522(m, ya, yb, bq, yc)
	a = m.M
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = es
	aQ = 351
	aR = es
	goto f
gO:
	xV = m.G26
	if gV != xV {
		goto gQ
	}
	xW = m.G26
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+44))
	xY = m.T0[xX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	er = xY
cZ:
	if er == 0 {
		aQ = 349
		aR = eq
		goto f
	}
	br = er
	goto cY
gQ:
	xZ = m.G27
	if gV == xZ {
		x0 = m.G27
		x1 = *(*int32)(unsafe.Add(a, uint32(x0)+44))
		x2 = m.T0[x1].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		er = x2
		goto cZ
	}
	x3 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[93])))
	x5 = m.Env.PyObject_Format(m, f, x4)
	a = m.M
	er = x5
	goto cZ
gP:
	p0 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < p0 {
		goto c0
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = p1
	if p1 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
c0:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cW
	x8 = m.G62
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)))
	cX = Fn3502(m, x9, b+20, -2147483647, gW)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < p2 {
		goto c1
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = p3
	if p3 != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
c1:
	if cX == 0 {
		aQ = cV
		aR = gW
		goto f
	}
	cY = 0
	Fn3531(m, cX, cY, cY, bq)
	a = m.M
	p4 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < p4 {
		aQ = cV
		aR = cY
		goto f
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = p5
	if p5 != 0 {
		aQ = cV
		aR = cY
		goto f
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	aQ = cV
	aR = cY
	goto f
fu:
	ys = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	g2 = ys
	goto fv
}
func Fn4894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b5, b, b6, ab, ac, aB, ad, b7, b8, q, J, b9, ca, cb, K int32
	var aC, v, aD, j, L, cc, cd, ce, aE, aF, cf, aG, cg, aH, ch, ci int32
	var e, aI, aJ, cj, ck, aK, aL, aM, N, cl, aN, ae, af, aO, cm, O int32
	var ag, P, Q, aP, R, d, w, aQ, r, h, i, cn, co, aR, cp, ah int32
	var aS, ai, aT, aU, aj, ak, aV, aW, cq, cr, cs, al, aX, aY, aZ, a0 int32
	var a1, a2, a3, c, a4, ct, cu, a5, a6, S, a7, cv, a8, am, a9, ba int32
	var x, cw, cx, cy, cz, an, bb, bc, cA, cB, cC, T, bd, ao, be, bf int32
	var bg, ap, y, z, bh, bi, g, bj, bk, cD, aq, s, A, bl, cE, cF int32
	var bm, bn, bo, bp, bq, f, t, br, bs, bt, bu, bv, bw, cG, cH, u int32
	var bx, by, bz, ar, cI, as, cJ, at, bA, bB, U, au, bC, bD, bE, cK int32
	var bF, bG, cL, cM, cN, V, bH, bI, bJ, bK, W, X, Y, Z, B, av int32
	var aw, ax, ay, az, bL, bM, C, D, E, F, G, bN, bO, k, l, n int32
	var o, p, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var H, aa, b3, b4, I int32
	var cO int64
	_, _, _, _, _ = cb, ce, cz, cC, cN
	aA = 0
	b5 = m.G0
	b = b5 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	b6 = m.G1
	cO = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cO
	if l3 == aA {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto a
	}
	if ab == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 10487
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 89434
	cc = m.G13
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, L+88888, b+48)
	a = m.M
a:
	b1 = m.G1
	Fn4649(m, b1+10454, 552, b1+1526)
	a = m.M
	I = 0
c:
	m.G0 = b + 112
	return I
v:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa == 0 {
		I = H
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b3 {
		I = H
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4
	if b4 != 0 {
		I = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	I = H
	goto c
b:
	b2 = m.G1
	Fn4649(m, b2+10454, 553, b2+1526)
	a = m.M
	H = aD
	goto v
P:
	cf = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[95])))
	cg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aH == 0 {
		goto Q
	}
	ch = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, v, aG)
	a = m.M
	e = ch
R:
	if e != 0 {
		goto S
	}
	aI = 0
	ae = aI
	af = aI
w:
	aO = 0
	k = ae
	l = af
	n = 0
	o = aO
	p = aO
d:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto x
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if k == 0 {
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bV {
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bW
	if bW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto l
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bY
	if bY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if o == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
T:
	if q == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
m:
	aD = 0
	j = m.Env.PyList_New(m, aD)
	a = m.M
	if j != 0 {
		goto P
	}
	goto b
t:
	if l2 != 1 {
		goto O
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aC + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	v = K
	goto m
u:
	ad = 0
	b7 = m.G1
	b8 = Fn4767(m, l3, l1+l2<<2, b+104, ad, b+100, l2, ab, b7+10487, ad)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b8 < ad {
		goto T
	}
	if l2 != 0 {
		v = q
		goto m
	}
	if q != 0 {
		v = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J + 10487
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J + 89434
	b9 = m.G13
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, J+88888, b+80)
	a = m.M
	goto a
N:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	goto u
Q:
	ci = m.Env.PyObject_GetAttr(m, v, aG)
	a = m.M
	e = ci
	goto R
e:
	aQ = 0
	r = R
	h = aQ
	i = aQ
W:
	if w != 0 {
		goto X
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G20
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cn != co {
		goto Y
	}
	if aR <= r {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(cp+r<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aS < 1073741824 {
		aU = aS
		aj = ah
		goto y
	}
	ak = ah
z:
	a3 = r + 1
	c = ak
Z:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = m.G21
	if a4 == ct {
		goto aa
	}
	cu = m.G20
	if a4 != cu {
		goto ab
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 != 2 {
		x = a5
		goto A
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a7 {
		a8 = a6
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a7 + 1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = cv
ac:
	am = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a9 <= 1073741823 {
		bf = S
		bg = a9
		ap = am
		goto B
	}
	y = S
	z = am
C:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		f = y
		t = z
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi == 0 {
		bo = y
		bp = c
		bq = z
		goto D
	}
	f = y
	t = z
g:
	if h == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto n
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if i == 0 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bv + 1
ad:
	bw = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	u = m.Env.PyObject_VectorcallMethod(m, cH, b+104, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bz = 0
	if u != 0 {
		goto ae
	}
	ar = 0
	B = f
	av = ar
	aw = bz
	ax = ar
	ay = ar
	az = t
F:
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto G
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	C = av
	D = az
	E = aw
	F = ax
	G = ay
af:
	if D == 0 {
		k = C
		l = d
		n = E
		o = F
		p = G
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		k = C
		l = d
		n = E
		o = F
		p = G
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		k = C
		l = d
		n = E
		o = F
		p = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	k = C
	l = d
	n = E
	o = F
	p = G
	goto d
H:
	if 1073741823 < ag {
		R = O
		d = P
		w = Q
		goto e
	}
	aP = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		R = O
		d = P
		w = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	R = O
	d = P
	w = Q
	goto e
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	O = -1
	ag = cm
	P = N
	Q = aN
	goto H
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = m.G20
	if aJ == cj {
		goto ah
	}
	ck = m.G21
	if aJ != ck {
		goto ai
	}
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK <= 1073741823 {
		goto aj
	}
	R = 0
	d = e
	w = 0
	goto e
ai:
	N = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if N != 0 {
		goto ak
	}
	ae = e
	af = 0
	goto w
aj:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	aM = 0
	O = aM
	ag = aL
	P = e
	Q = aM
	goto H
ak:
	cl = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cl)+112))
	if aN != 0 {
		goto ag
	}
	ae = e
	af = N
	goto w
p:
	if h == 0 {
		C = W
		D = i
		E = X
		F = Y
		G = Z
		goto af
	}
	B = h
	av = W
	aw = X
	ax = Y
	ay = Z
	az = i
	goto F
I:
	W = 0
	X = bI
	Y = bJ
	Z = bK
	goto p
h:
	bH = 0
	W = c
	X = bH
	Y = bH
	Z = V
	goto p
al:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	cK = Fn4776(m)
	a = m.M
	if cK != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC
	bF = m.G1
	if s != 0 {
		goto an
	}
	bG = 18628
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bF + bG
	cL = m.G38
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, bF+37992, b+32)
	a = m.M
am:
	bI = s
	bJ = 0
	bK = 0
	goto I
f:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto K
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if h == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if i == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto r
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	H = j
	goto v
X:
	aV = m.T0[w].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aV != 0 {
		a3 = r
		c = aV
		goto Z
	}
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto f
	}
	cq = m.G37
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = Fn4684(m, aW, cr)
	a = m.M
	if cs != 0 {
		goto ap
	}
	al = 0
	bI = al
	bJ = al
	bK = al
	goto I
y:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU + 1
	ak = aj
	goto z
Y:
	if aR <= r {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+16+r<<2)))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aT {
		ak = ai
		goto z
	}
	aU = aT
	aj = ai
	goto y
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
L:
	goto al
D:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	f = bo
	t = bq
	goto g
ab:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if g != 0 {
		goto aq
	}
	V = 0
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bg + 1
	y = bf
	z = ap
	goto C
ar:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bd {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bd + 1
as:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741824 <= be {
		y = T
		z = ao
		goto C
	}
	bf = T
	bg = be
	ap = ao
	goto B
A:
	if x < 3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cw = m.G1
	cx = m.G38
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, cw+88972, b)
	a = m.M
	V = 0
	goto h
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba == 2 {
		goto ar
	}
	x = ba
	goto A
at:
	an = 0
	if x < an {
		V = an
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	bb = m.G1
	if x == 1 {
		goto au
	}
	bc = 18628
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb + bc
	cA = m.G38
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, bb+37992, b+16)
	a = m.M
	V = an
	goto h
au:
	bc = 89434
	goto av
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cD)+112))
	s = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if s == 0 {
		bC = 0
		goto L
	}
	A = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if A == 0 {
		bC = 1
		goto L
	}
	bl = 0
	cE = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cF = Fn4773(m, cE, 2)
	a = m.M
	if !(bl <= cF) {
		W = bl
		X = s
		Y = g
		Z = A
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		f = s
		t = A
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		f = s
		t = A
		goto g
	}
	bo = s
	bp = g
	bq = A
	goto D
ae:
	cI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cI <= as {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(cJ+as<<2))) = u
	U = 0
s:
	au = 0
	if U == au {
		r = a3
		h = f
		i = t
		goto W
	}
	B = f
	av = u
	aw = bz
	ax = au
	ay = au
	az = t
	goto F
aw:
	at = m.Env.PyList_Append(m, j, u)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bA {
		U = at
		goto s
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bB
	if bB != 0 {
		U = at
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	U = at
	goto s
an:
	bG = 89434
	goto ao
}
