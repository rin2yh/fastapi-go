//go:build !arm64 && !amd64

package p30

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p29"
	"unsafe"
)

func Fn3581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	rn = m.G10
	ro = m.G9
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
	Fn3496(m, p2+63215, gW, p2+2259)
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
	q1 = m.G16
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	q3 = m.Env.PyErr_GivenExceptionMatches(m, g4, q2)
	a = m.M
	if q3 == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	eg = Fn3510(m, ef)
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
	rf = m.G21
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
	rb = m.G16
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
	ej = Fn3510(m, ei)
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
	rr = m.G9
	if g == rr {
		goto a1
	}
	rs = m.G10
	if g == rs {
		goto a1
	}
	rt = m.G5
	if g != rt {
		goto dg
	}
a1:
	ru = m.G9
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
	rx = m.G28
	if rw == rx {
		goto dk
	}
	hY = 0
	ry = Fn3582(m, c+124)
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
	rN = m.G28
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
	iD = Fn3554(m, aQ, r3)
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
	s8 = m.G28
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
	jU = Fn3554(m, d, tn)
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
	tq = m.G28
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
	rF = m.G9
	if o == rF {
		goto bj
	}
	rG = m.G10
	if o == rG {
		goto bj
	}
	rH = m.G5
	if o != rH {
		goto dL
	}
bj:
	rI = m.G9
	ig = base.B2i32(o == rI)
	goto bh
a3:
	ib = 0
	rE = m.Env.PyObject_RichCompare(m, j, aP, int32(4))
	a = m.M
	ic = Fn3560(m, rE)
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
	rV = m.G29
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
	rR = m.G28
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
	sh = m.G12
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	sj = m.Env.PyErr_Format(m, si, sg+61493, c+80)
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
	r4 = m.G28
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
	sc = m.G29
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
	r8 = m.G28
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
	iX = Fn3560(m, sq)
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
	st = m.G28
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
	sB = m.G29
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
	sx = m.G28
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
	sP = m.G28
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
	sK = m.G12
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	sM = m.Env.PyErr_Format(m, sL, sJ+61493, c+96)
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
	sX = m.G29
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
	sT = m.G28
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
	jA = Fn3560(m, s5)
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
	tf = m.G29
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
	tb = m.G28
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
	b2 = Fn3578(m, e, d)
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
	uC = m.G28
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
	uw = m.G12
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	uy = m.Env.PyErr_Format(m, ux, uv+61493, c)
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
	tF = m.G29
	if b0 != tF {
		goto eS
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	tG = m.G29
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
	tx = m.G29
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
	tt = m.G28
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
	tC = m.G16
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	tE = m.Env.PyErr_GivenExceptionMatches(m, j7, tD)
	a = m.M
	if tE == 0 {
		goto bw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eY:
	j8 = Fn3510(m, eX)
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
	up = m.G9
	if Y == up {
		goto bB
	}
	uq = m.G10
	if Y == uq {
		goto bB
	}
	ur = m.G5
	if Y != ur {
		goto eZ
	}
bB:
	us = m.G9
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
	tO = m.G28
	if b0 != tO {
		goto e1
	}
	if d == h {
		goto d
	}
	ke = *(*int32)(unsafe.Add(a, uint32(h)+4))
	tP = m.G28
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
	tH = m.G28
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
	tJ = m.G9
	if W == tJ {
		goto bC
	}
	tK = m.G10
	if W == tK {
		goto bC
	}
	tL = m.G5
	if W != tL {
		goto e9
	}
bC:
	tM = m.G9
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
	tZ = m.G27
	if b0 != tZ {
		goto fb
	}
	if d == h {
		goto d
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t1 = m.G27
	if t0 != t1 {
		goto q
	}
	t2 = m.Env.PyUnicode_Equal(m, d, h)
	a = m.M
	k = base.B2i32(t2 == 0)
	goto a
e2:
	tS = m.G29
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
	tU = m.G9
	if X == tU {
		goto bD
	}
	tV = m.G10
	if X == tV {
		goto bD
	}
	tW = m.G5
	if X != tW {
		goto fh
	}
bD:
	tX = m.G9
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
	t3 = m.G35
	if b0 != t3 {
		goto fj
	}
	if d == h {
		goto d
	}
	ks = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t4 = m.G35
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
	ue = m.G36
	if b0 != ue {
		goto q
	}
	if d == h {
		goto d
	}
	kv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uf = m.G36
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
	t9 = m.G36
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
	uk = m.G35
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
	uM = m.G28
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
	uJ = m.G29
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
	uF = m.G28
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
	uT = m.G29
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
	uP = m.G28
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
	u5 = m.G28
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
	vn = m.G28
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
	vy = m.G28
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
	vW = m.G29
	if cb != vW {
		goto f1
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vX = m.G29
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
	wO = m.G28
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
	xr = m.G28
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
	xC = m.G28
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
	xR = m.G21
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
	F = Fn3502(m, cn, nl, nn)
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
	xY = m.G9
	if F == xY {
		goto b4
	}
	xZ = m.G10
	if F == xZ {
		goto b4
	}
	x0 = m.G5
	if F != x0 {
		goto gj
	}
b4:
	x1 = m.G9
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
	x7 = m.G28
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
	yi = m.G28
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
	yy = m.G21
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
	H = Fn3502(m, cs, n0, n1)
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
	yz = m.G9
	if H == yz {
		goto cf
	}
	yA = m.G10
	if H == yA {
		goto cf
	}
	yB = m.G5
	if H != yB {
		goto gv
	}
cf:
	yC = m.G9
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
	yI = m.G28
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
	yY = m.G28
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
	ze = m.G21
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
	gu = Fn3502(m, cy, oE, oF)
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
	vc = m.G29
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
	u8 = m.G28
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
	li = Fn3560(m, vk)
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
	ce = Fn3578(m, e, mt)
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
	w4 = m.G28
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
	w0 = m.G29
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
	vu = m.G29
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
	vq = m.G28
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
	vF = m.G29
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
	vB = m.G28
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
	vT = m.G12
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	vV = m.Env.PyErr_Format(m, vU, vS+61493, c+64)
	a = m.M
	goto cq
fY:
	lH = m.Env.PyErr_Occurred(m)
	a = m.M
	if lH == 0 {
		goto cv
	}
	vO = m.G16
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
	fD = Fn3510(m, fC)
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
	wG = m.G9
	if ac == wG {
		goto cw
	}
	wH = m.G10
	if ac == wH {
		goto cw
	}
	wI = m.G5
	if ac != wI {
		goto hf
	}
cw:
	wJ = m.G9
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
	v5 = m.G28
	if cb != v5 {
		goto hh
	}
	if l == n {
		q = 1
		goto c
	}
	lO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v6 = m.G28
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
	vY = m.G28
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
	v0 = m.G9
	if aa == v0 {
		goto cx
	}
	v1 = m.G10
	if aa == v1 {
		goto cx
	}
	v2 = m.G5
	if aa != v2 {
		goto hq
	}
cx:
	v3 = m.G9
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
	wg = m.G27
	if cb != wg {
		goto hs
	}
	if l != n {
		goto ht
	}
	q = 1
	goto c
hi:
	v9 = m.G29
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
	wb = m.G9
	if ab == wb {
		goto cy
	}
	wc = m.G10
	if ab == wc {
		goto cy
	}
	wd = m.G5
	if ab != wd {
		goto hx
	}
cy:
	we = m.G9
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
	wk = m.G35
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
	wi = m.G27
	if wh != wi {
		goto t
	}
	wj = m.Env.PyUnicode_Equal(m, l, n)
	a = m.M
	q = base.B2i32(wj != 0)
	goto c
hz:
	wv = m.G36
	if cb != wv {
		goto t
	}
	fO = 1
	if l == n {
		q = fO
		goto c
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ww = m.G36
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
	wl = m.G35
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
	wq = m.G36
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
	wB = m.G35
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
	wS = m.G16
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
	fW = Fn3510(m, fV)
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
	wW = m.G28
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
	xb = m.G29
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
	w7 = m.G28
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
	mO = Fn3560(m, xj)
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
	cB = Fn3578(m, e, d)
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
	zw = m.G28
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
	xo = m.G16
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	xq = m.Env.PyErr_GivenExceptionMatches(m, mV, xp)
	a = m.M
	if xq == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hN:
	mW = Fn3510(m, f9)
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
	xy = m.G29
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
	xu = m.G28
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
	xJ = m.G29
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
	xF = m.G28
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
	xV = m.G12
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	xX = m.Env.PyErr_Format(m, xW, xU+61493, c+16)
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
	x4 = m.G16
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
	nC = Fn3510(m, ge)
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
	ye = m.G29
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
	ya = m.G28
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
	yp = m.G29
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
	yl = m.G28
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
	yV = m.G12
	yW = *(*int32)(unsafe.Add(a, uint32(yV)))
	yX = m.Env.PyErr_Format(m, yW, yU+61493, c+32)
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
	yF = m.G16
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	yH = m.Env.PyErr_GivenExceptionMatches(m, of, yG)
	a = m.M
	if yH == 0 {
		goto cG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
im:
	og = Fn3510(m, gl)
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
	yP = m.G29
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
	yL = m.G28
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
	y5 = m.G29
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
	y1 = m.G28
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
	zs = m.G12
	zt = *(*int32)(unsafe.Add(a, uint32(zs)))
	zu = m.Env.PyErr_Format(m, zt, zr+61493, c+48)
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
	zf = m.G35
	bl = Fn3502(m, zf, de, -2147483647)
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
	zg = m.G28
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
	zn = m.G29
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
	zj = m.G28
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
	zD = m.G29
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
	zz = m.G28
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
func Fn4854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, cA, b, ag, ah, ai, aI, aj, aJ, ak, aK, al, aL, am, aM, cB int32
	var cC, aN, cD, F, aO, an, aP, cE, G, aQ, ao, aR, cF, H, aS, ap int32
	var aT, cG, aU, cH, aV, aq, cI, I, cJ, cK, cL, J, aW, aX, t, K int32
	var aY, aZ, L, a0, a1, a2, N, a3, a4, a5, a6, O, a7, ar, as, at int32
	var au, av, a8, cM, P, a9, aw, cN, Q, ba, ax, cO, R, bb, ay, cP int32
	var bc, cQ, bd, c, w, e, d, n, be, bf, bg, cR, u, cS, bh, bi int32
	var bj, cT, cU, cV, S, bk, bl, T, bm, bn, U, bo, bp, V, bq, br int32
	var bs, cW, bt, bu, cX, cY, cZ, c0, bv, c1, az, bw, c2, aA, c3, x int32
	var bx, by, c4, c5, c6, bz, y, bA, bB, f, c7, bC, bD, c8, c9, da int32
	var db, bE, dc, aB, bF, dd, aC, de, z, bG, bH, df, dg, dh, bI, A int32
	var bJ, bK, h, di, bL, bM, dj, dk, dl, dm, bN, dn, aD, do, aE, bO int32
	var dp, dq, W, bP, bQ, j, k, l, bR, dr, aF, ds, B, bS, bT, dt int32
	var du, dv, bU, i, dw, bV, dx, bW, dy, dz, g, X, bX, bY, dA, dB int32
	var Y, bZ, aG, b0, b1, b2, b3, b4, b5, b6, b7, dC, b8, dD, dE, b9 int32
	var dF, ca, dG, cb, dH, dI, dJ, dK, cc, cd, ce, cf, aH, cg, ch, v int32
	var o, p, q, r, ci, C, D, Z, aa, cj, ck, cl, cm, cn, co, ab int32
	var cp, cq, ac, cr, cs, ad, ct, cu, ae, cv, cw, af, cx, cy, E int32
	var cz, dL, dM, dN int64
	var dO, dP, dQ float64
	_, _, _ = cL, cS, cV
	s = 0
	cA = m.G0
	b = cA - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	ag = m.G1
	dL = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dN
	if l3 == s {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto i
	}
	if ah == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 80351
	cS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto X
	}
	bh = u + 5130
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	if l2 < 1 {
		goto Z
	}
	bi = 5
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	if l2 < 1 {
		goto ab
	}
	bj = u + 21920
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj
	cT = m.G12
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, u+104287, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if V == 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bq {
		goto m
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = br
	if br != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	bs = m.G1
	Fn4766(m, bs+75019, 225, bs+922)
	a = m.M
	E = 0
e:
	m.G0 = b + 128
	return E
D:
	cj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cj {
		goto E
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck
	if ck != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	cl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cl {
		goto F
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cm
	if cm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	if D == 0 {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cn {
		goto n
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = co
	if co != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab == 0 {
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cp {
		goto o
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cq
	if cq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac == 0 {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cr {
		goto p
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cs
	if cs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad == 0 {
		goto q
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ct {
		goto q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cu
	if cu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae == 0 {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		goto r
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cw
	if cw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af == 0 {
		E = C
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cx {
		E = C
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cy
	if cy != 0 {
		E = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	E = C
	goto e
a:
	ci = m.G1
	Fn4766(m, ci+75019, o, ci+922)
	a = m.M
	C = 0
	D = p
	Z = q
	aa = r
	goto D
G:
	o = 234
	p = c
	q = f
	r = d
	goto a
b:
	bR = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[22])))
	aF = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[26])))
	ds = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dr, aF, ds)
	a = m.M
	if B == 0 {
		goto ad
	}
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bS {
		i = B
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bS + 1
	i = B
H:
	dw = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[27])))
	dx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bW == 0 {
		goto ae
	}
	dy = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, i, bV)
	a = m.M
	g = dy
af:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if g == 0 {
		goto ag
	}
	if 1073741823 < X {
		goto I
	}
	bX = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bY + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	Y = m.Env.PyObject_VectorcallMethod(m, dB, b+96, int32(-2147483642), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bZ {
		goto s
	}
	aG = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		b1 = aG
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		goto s
	}
	b1 = b0
ai:
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if Y == 0 {
		goto t
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		goto J
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	if b4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[25])))
	b7 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[29])))
	dC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(dC)+76))
	if b8 == 0 {
		goto aj
	}
	dD = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, n, b7, b6)
	a = m.M
	b9 = dD
ak:
	if 0 <= b9 {
		goto al
	}
	v = 238
c:
	o = v
	p = k
	q = j
	r = l
	goto a
am:
	cW = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[21])))
	if e == bt {
		goto K
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cX = m.G28
	if bu != cX {
		goto an
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cY&-6 == 10 {
		goto ao
	}
	f = e
f:
	c7 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[21])))
	if d == bC {
		goto L
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = m.G28
	if bD != c8 {
		goto ap
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c9&-6 == 10 {
		goto aq
	}
	h = d
g:
	di = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[21])))
	if c == bL {
		goto M
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = m.G28
	if bM != dj {
		goto ar
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dk&-6 == 10 {
		goto as
	}
	j = f
	k = c
	l = h
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = be + 1
at:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bf + 1
au:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
av:
	cR = m.G5
	if w == cR {
		goto am
	}
	j = e
	k = c
	l = d
	goto b
x:
	t = 0
	switch l2 + -1 {
	case 0:
		ar = t
		as = s
		at = t
		au = t
		goto N
	case 1:
		a4 = s
		a5 = t
		a6 = t
		goto O
	case 2:
		a1 = s
		a2 = t
		goto P
	case 3:
		aZ = s
		goto Q
	case 4:
		goto aw
	default:
		goto W
	}
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aX
	if aX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
y:
	cB = m.G1
	cC = Fn4845(m, l3, l1+l2<<2, b+96, b+64, l2, ah, cB+80351)
	a = m.M
	if cC < 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aN != 0 {
		an = aN
		goto ax
	}
	cD = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[21])))
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aO + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	an = F
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP != 0 {
		ao = aP
		goto az
	}
	cE = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[21])))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aQ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	ao = G
az:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aR != 0 {
		ap = aR
		goto aB
	}
	cF = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[21])))
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aS {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aS + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	ap = H
aB:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aT != 0 {
		aq = aT
		goto aD
	}
	cG = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aU {
		goto aE
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aU + 1
aE:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	aq = aV
aD:
	if l2 != 0 {
		c = ap
		w = aq
		e = an
		d = ao
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cI != 0 {
		c = ap
		w = aq
		e = an
		d = ao
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 104833
	cJ = m.G12
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, I+104287, b+32)
	a = m.M
	goto i
z:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aM {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aM + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	goto y
A:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aL {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aL + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	goto z
B:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	goto A
C:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	goto B
V:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aI {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	goto C
N:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a8 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a8 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	if at != 0 {
		aw = at
		goto aL
	}
	cM = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[21])))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a9 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a9 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	aw = P
aL:
	if au != 0 {
		ax = au
		goto aN
	}
	cN = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[21])))
	ba = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ba {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ba + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	ax = Q
aN:
	if ar != 0 {
		ay = ar
		goto aP
	}
	cO = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[21])))
	bb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bb {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bb + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	ay = R
aP:
	if as != 0 {
		c = ay
		w = as
		e = aw
		d = ax
		goto h
	}
	cP = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < bc {
		goto aR
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bc + 1
aR:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	c = ay
	w = bd
	e = aw
	d = ax
	goto h
O:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a7 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a7 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	ar = a5
	as = a4
	at = O
	au = a6
	goto N
P:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a3 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	a4 = a1
	a5 = a2
	a6 = N
	goto O
Q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a0 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	a1 = aZ
	a2 = L
	goto P
aw:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aY {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aY + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	aZ = K
	goto Q
X:
	bh = u + 5883
	goto Y
Z:
	bi = 1
	goto aa
ab:
	bj = u + 104833
	goto ac
K:
	bw = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[22])))
	aA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[23])))
	c3 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, c2, aA, c3)
	a = m.M
	if x == 0 {
		goto aW
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		y = x
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bx + 1
	y = x
R:
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bA {
		f = y
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		f = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = y
	goto f
u:
	if az != 0 {
		goto K
	}
	f = e
	goto f
ao:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = base.B2i32(c1 == 1)
	goto u
an:
	cZ = m.G29
	if bu == cZ {
		dO = *(*float64)(unsafe.Add(a, uint32(e)+8))
		az = base.F64_eq(dO, float64(-1))
		goto u
	}
	c0 = m.Env.PyObject_RichCompare(m, e, bt, int32(2))
	a = m.M
	bv = Fn4855(m, c0)
	a = m.M
	if 0 <= bv {
		az = bv
		goto u
	}
	o = 231
	p = c
	q = e
	r = d
	goto a
aW:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto S
	}
	c4 = m.G16
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, by, c5)
	a = m.M
	if c6 != 0 {
		goto aX
	}
	o = 232
	p = c
	q = e
	r = d
	goto a
S:
	bz = Fn4790(m, aA)
	a = m.M
	if bz != 0 {
		y = bz
		goto R
	}
	o = 232
	p = c
	q = e
	r = d
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
L:
	bF = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[22])))
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[24])))
	de = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dd, aC, de)
	a = m.M
	if z == 0 {
		goto aY
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		A = z
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bG + 1
	A = z
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		h = A
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	if bK != 0 {
		h = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = A
	goto g
v:
	if aB != 0 {
		goto L
	}
	h = d
	goto g
aq:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = base.B2i32(dc == 1)
	goto v
ap:
	da = m.G29
	if bD == da {
		dP = *(*float64)(unsafe.Add(a, uint32(d)+8))
		aB = base.F64_eq(dP, float64(-1))
		goto v
	}
	db = m.Env.PyObject_RichCompare(m, d, bC, int32(2))
	a = m.M
	bE = Fn4855(m, db)
	a = m.M
	if 0 <= bE {
		aB = bE
		goto v
	}
	o = 233
	p = c
	q = f
	r = d
	goto a
aY:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aZ
	}
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bH, dg)
	a = m.M
	if dh == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bI = Fn4790(m, aC)
	a = m.M
	if bI == 0 {
		goto G
	}
	A = bI
	goto T
M:
	do = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[25])))
	bO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bO {
		W = aE
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bO + 1
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[25])))
	W = dq
a0:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		j = f
		k = W
		l = h
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		j = f
		k = W
		l = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = f
	k = W
	l = h
	goto b
w:
	if aD != 0 {
		goto M
	}
	j = f
	k = c
	l = h
	goto b
as:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = base.B2i32(dn == 1)
	goto w
ar:
	dl = m.G29
	if bM == dl {
		dQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
		aD = base.F64_eq(dQ, float64(-1))
		goto w
	}
	dm = m.Env.PyObject_RichCompare(m, c, bL, int32(2))
	a = m.M
	bN = Fn4855(m, dm)
	a = m.M
	if 0 <= bN {
		aD = bN
		goto w
	}
	o = 235
	p = c
	q = f
	r = h
	goto a
t:
	v = 237
	goto c
ad:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto a1
	}
	dt = m.G16
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_GivenExceptionMatches(m, bT, du)
	a = m.M
	if dv == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	bU = Fn4790(m, aF)
	a = m.M
	if bU == 0 {
		goto t
	}
	i = bU
	goto H
ae:
	dz = m.Env.PyObject_GetAttr(m, i, bV)
	a = m.M
	g = dz
	goto af
U:
	C = ch
	D = k
	Z = j
	aa = l
	goto D
ag:
	aH = 237
	if 1073741823 < X {
		v = aH
		goto c
	}
	cg = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		v = aH
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	v = aH
	goto c
aj:
	dE = m.Env.PyObject_SetAttr(m, n, b7, b6)
	a = m.M
	b9 = dE
	goto ak
al:
	dF = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[30])))
	dG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(dG)+76))
	if cb == 0 {
		goto a2
	}
	dH = m.G10
	dI = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, n, ca, dH)
	a = m.M
	cc = dI
a3:
	if 0 <= cc {
		goto a4
	}
	v = 239
	goto c
a2:
	dJ = m.G10
	dK = m.Env.PyObject_SetAttr(m, n, ca, dJ)
	a = m.M
	cc = dK
	goto a3
a4:
	cd = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ce {
		ch = cd
		goto U
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce + 1
	ch = cf
	goto U
}
func Fn8054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, rf, b, c, rg, rh, gC, dT, ri, rj, rk, rl, gD, dU, rm, gE int32
	var rn, ro, aH, dV, gF, gG, rp, rq, rr, gH, rs, rt, bf, gI, gJ, ru int32
	var rv, rw, gK, rx, ry, rz, gL, dW, rA, gM, rB, rC, aj, gN, gO, rD int32
	var gP, gQ, rE, rF, gR, gS, b1, gT, gU, dX, gV, gW, dY, gX, gY, rG int32
	var dZ, rH, bg, gZ, g0, rI, rJ, rK, g1, d0, d1, rL, rM, g2, b2, rN int32
	var g3, rO, rP, rQ, rR, rS, d2, rT, g4, g5, rU, rV, rW, rX, d3, rY int32
	var d4, aI, g6, g7, g8, g9, rZ, ha, r0, r1, r2, r3, hb, hc, r4, hd int32
	var r5, r6, b3, d5, he, r7, hf, r8, r9, sa, sb, d6, sc, hg, sd, se int32
	var sf, sg, sh, si, sj, aJ, sk, d7, d8, sl, hh, sm, hi, sn, so, sp int32
	var sq, hj, hk, b4, sr, ss, d9, ea, hl, hm, eb, ec, ed, hn, ho, b5 int32
	var b6, st, su, sv, hp, j, b7, hq, hr, ee, hs, ht, ef, hu, sw, sx int32
	var hv, hw, eg, hx, sy, hy, eh, hz, hA, bh, sz, sA, sB, sC, hB, hC int32
	var sD, sE, sF, ei, hD, ej, hE, hF, hG, y, hH, hI, sG, ek, el, hJ int32
	var sH, sI, hK, hL, hM, hN, sJ, b8, sK, sL, hO, hP, sM, sN, hQ, b9 int32
	var hR, ca, hS, sO, sP, bi, em, sQ, sR, en, eo, hT, hU, ep, eq, er int32
	var hV, hW, cb, cc, sS, sT, hX, Q, sU, hY, hZ, es, h0, h1, h2, sV int32
	var sW, ak, sX, sY, bj, sZ, s0, et, bk, h3, h4, eu, ev, ew, h5, h6 int32
	var bl, cd, ce, h7, s1, s2, ex, h8, h9, ia, ib, ic, ey, id, ie, s3 int32
	var s4, s5, s6, ez, bm, eA, ig, ih, s7, eB, W, s8, ii, bn, ij, cf int32
	var ik, s9, il, eC, eD, ta, im, in, tb, eE, tc, cg, io, ip, td, te int32
	var tf, iq, tg, ir, eF, th, is, ti, tj, H, eG, tk, tl, eH, bo, it int32
	var iu, eI, eJ, eK, iv, iw, z, ch, ci, tm, tn, to, tp, tq, al, ix int32
	var tr, ts, iy, iz, iA, iB, iC, iD, eL, iE, iF, aK, iG, tt, iH, eM int32
	var tu, tv, iI, cj, iJ, iK, tw, eN, iL, eO, iM, iN, iO, tx, ty, tz int32
	var ck, iP, iQ, iR, cl, aL, tA, iS, eP, tB, iT, tC, tD, iU, iV, eQ int32
	var iW, iX, iY, iZ, i0, i1, cm, i2, i3, i4, cn, i5, i6, tE, co, i7 int32
	var i8, D, E, i9, cp, ja, jb, bp, aM, jc, jd, je, cq, jf, jg, tF int32
	var jh, tG, tH, ji, jj, tI, tJ, jk, cr, jl, cs, jm, tK, tL, bq, eR int32
	var tM, tN, eS, eT, jn, jo, eU, eV, eW, jp, jq, ct, cu, tO, tP, jr int32
	var aN, tQ, js, jt, eX, ju, jv, jw, tR, tS, am, tT, tU, br, tV, tW int32
	var eY, bs, jx, jy, eZ, e0, e1, jz, jA, bt, cv, cw, jB, tX, tY, e2 int32
	var jC, jD, jE, jF, jG, e3, jH, jI, tZ, t0, t1, t2, e4, bu, e5, jJ int32
	var jK, t3, e6, X, t4, jL, cx, jM, e7, jN, t5, jO, w, e8, t6, jP int32
	var jQ, t7, e9, t8, cy, jR, jS, t9, ua, ub, jT, jU, aO, jV, jW, fa int32
	var uc, ud, bv, jX, ue, uf, fb, fc, jY, jZ, fd, fe, ff, j0, j1, cz int32
	var cA, cB, ug, uh, an, ui, fg, j2, j3, j4, uj, j5, fh, uk, j6, ul int32
	var um, j7, j8, j9, ka, un, kb, fi, uo, kc, up, uq, I, fj, ur, us int32
	var aP, fk, kd, ke, fl, fm, fn, kf, kg, A, cC, cD, ut, uu, uv, uw int32
	var Y, kh, ux, uy, ki, kj, kk, kl, km, kn, ko, fo, kp, kq, aQ, kr int32
	var uz, ks, fp, uA, uB, kt, cE, ku, kv, uC, fq, fr, kw, kx, fs, ky int32
	var kz, kA, kB, uD, uE, uF, cF, kC, kD, cG, ao, uG, kE, ft, uH, kF int32
	var uI, uJ, kG, kH, fu, kI, kJ, kK, kL, kM, cH, kN, kO, kP, cI, kQ int32
	var kR, cJ, kS, kT, r, p, B, kU, cK, kV, kW, kX, cL, kY, kZ, k0 int32
	var cM, k1, k2, k3, k4, k5, k6, uK, uL, fv, aR, aS, uM, k7, uN, uO int32
	var uP, k8, uQ, uR, uS, uT, Z, k9, la, lb, lc, ld, le, lf, uU, uV int32
	var uW, uX, uY, uZ, u0, lg, u1, J, ap, aa, u2, u3, u4, u5, u6, fw int32
	var lh, li, lj, u7, u8, u9, fx, R, lk, cN, va, cO, ll, lm, ln, lo int32
	var lp, lq, cP, lr, ls, lt, cQ, lu, lv, lw, lx, ly, lz, cR, vb, lA int32
	var cS, lB, lC, lD, lE, lF, lG, aq, vc, lH, vd, lI, ve, vf, vg, lJ int32
	var vh, vi, vj, vk, ab, lK, lL, lM, lN, lO, lP, lQ, vl, vm, vn, vo int32
	var cT, lR, lS, fy, fz, lT, cU, lU, lV, lW, cV, lX, lY, lZ, cW, l3 int32
	var l4, cX, l5, l6, l7, cY, l8, l9, cZ, ma, mb, fA, c0, mc, md, c1 int32
	var c2, aT, me, c3, mf, k, mg, vp, fB, vq, bw, mh, mi, vr, vs, vt int32
	var mj, n, vu, vv, vw, vx, mk, vy, ml, fC, mm, fD, fE, mn, mo, fF int32
	var mp, vz, bx, mq, fG, fH, mr, vA, ms, fI, aU, vB, vC, vD, c4, fJ int32
	var mt, fK, mu, vE, mv, fL, mw, vF, mx, by, fM, vG, c5, my, mz, aV int32
	var c6, vH, vI, c7, mA, mB, mC, mD, mE, mF, fN, mG, fO, mH, vJ, mI int32
	var vK, mJ, fP, vL, mK, vM, vN, ar, mL, mM, vO, vP, mN, mO, mP, mQ int32
	var c8, as, vQ, vR, S, vS, mR, fQ, vT, mS, vU, vV, at, vW, vX, c9 int32
	var fR, mT, mU, mV, mW, mX, aW, mY, da, mZ, vY, au, m0, bz, m1, m2 int32
	var m3, m4, m5, m6, bA, m7, m8, m9, fS, vZ, av, aw, na, nb, nc, nd int32
	var ne, nf, ng, bB, bC, nh, bD, bE, aX, aY, ni, nj, nk, nl, nm, nn int32
	var no, np, nq, nr, T, v0, v1, ns, nt, nu, fT, nv, bF, nw, fU, nx int32
	var aZ, bG, fV, fW, ny, nz, nA, nB, db, nC, nD, nE, nF, nG, nH, a0 int32
	var dc, dd, v2, v3, de, nI, nJ, nK, nL, nM, nN, bH, ac, ax, nO, df int32
	var v4, dg, dh, nP, nQ, nR, nS, bI, nT, nU, nV, nW, bJ, ad, nX, di int32
	var nY, nZ, n0, n1, n2, n3, v5, v6, fX, a1, a2, v7, n4, v8, v9, wa int32
	var n5, wb, wc, wd, we, ay, n6, n7, n8, n9, oa, ob, oc, wf, od, wg int32
	var wh, wi, wj, oe, wk, wl, wm, wn, K, a3, az, wo, wp, wq, wr, ws int32
	var fY, of, og, wt, wu, wv, fZ, ww, wx, wy, bK, oh, bL, oi, dj, oj int32
	var ok, ol, om, on, oo, dk, op, oq, or, dl, os, ot, ou, ov, ow, ox int32
	var dm, wz, oy, dn, do, oz, oA, oB, oC, oD, oE, F, wA, oF, wB, oG int32
	var wC, wD, wE, oH, wF, wG, wH, wI, ae, oI, oJ, oK, oL, oM, oN, oO int32
	var wJ, wK, wL, wM, dp, oP, oQ, f0, f1, oR, oS, oT, af, oU, dq, oV int32
	var oW, oX, dr, oY, oZ, o0, ds, o1, o2, o3, s, t, q, u, dt, o4 int32
	var o5, ag, C, d, L, du, o6, o7, f2, dv, o8, o9, dw, dx, a4, pa int32
	var dy, pb, l, pc, wN, f3, wO, bM, pd, pe, wP, wQ, wR, pf, N, a5 int32
	var x, a6, wS, pg, f4, wT, ph, wU, wV, dz, dA, pi, pj, o, wW, wX int32
	var wY, wZ, pk, w0, pl, f5, pm, f6, f7, pn, po, f8, pp, w1, bN, pq int32
	var f9, ga, pr, w2, ps, gb, a7, w3, w4, w5, dB, gc, pt, gd, pu, w6 int32
	var pv, ge, pw, w7, px, bO, gf, w8, dC, py, pz, a8, dD, w9, xa, dE int32
	var pA, pB, pC, pD, pE, pF, gg, pG, gh, pH, xb, pI, xc, pJ, gi, xd int32
	var pK, xe, xf, aA, pL, pM, xg, xh, pN, pO, pP, xi, xj, U, pQ, bP int32
	var xk, pR, gj, xl, pS, xm, xn, aB, xo, xp, dF, gk, pT, pU, pV, pW int32
	var bQ, dG, pX, pY, pZ, xq, aC, p0, bR, p1, p2, p3, p4, p5, p6, gl int32
	var p7, p8, bS, p9, qa, gm, xr, bT, bU, gn, gp, gq, bV, bW, qb, bX int32
	var a9, ba, qc, qd, dH, qe, qf, qg, qh, qi, qj, qk, ql, V, gr, xs int32
	var qm, qn, gs, qo, bY, qp, gt, qq, bb, bc, qr, gu, qs, qt, qu, qv int32
	var dI, qw, qx, qy, qz, qA, qB, bd, dJ, dK, xt, xu, dL, qC, qD, qE int32
	var qF, qG, qH, bZ, ah, aD, qI, dM, xv, dN, dO, qJ, qK, qL, qM, b0 int32
	var qN, qO, qP, qQ, qR, qS, qT, xw, qU, qV, xx, xy, xz, gv, gw, qW int32
	var qX, gx, f, g, e, h, i, dP, qY, qZ, ai, aE, G, O, aF, dQ int32
	var q0, q1, q2, q3, dR, q4, q5, dS, q6, q7, xA, q8, aG, be, P, xB int32
	var q9, ra int32
	var rb, gy, gz, rc, rd, gA, gB, re int64
	_, _, _, _, _, _, _ = sC, sF, vI, v3, xa, xu, xz
	v = 0
	rf = m.G0
	b = rf - 128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	rg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch rg {
	case 0:
		goto c6
	case 1:
		goto c7
	case 2:
		goto c8
	case 3:
		goto c9
	case 4:
		goto da
	case 5:
		goto db
	case 6:
		goto dc
	case 7:
		goto dd
	case 8:
		goto de
	default:
		q9 = b
		ra = v
	}
df:
	m.G0 = q9 + 128
	return ra
e:
	xB = *(*int32)(unsafe.Add(a, uint32(P)+124))
	q9 = P
	ra = xB
	goto df
h:
	*(*int32)(unsafe.Add(a, uint32(aG)+56)) = -1
	Fn7844(m, aG)
	a = m.M
	P = be
	goto e
g:
	dQ = *(*int32)(unsafe.Add(a, uint32(G)+116))
	if dQ == 0 {
		goto E
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < q0 {
		goto E
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = q1
	if q1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
E:
	if O == 0 {
		goto F
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < q2 {
		goto F
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = q3
	if q3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	dR = *(*int32)(unsafe.Add(a, uint32(G)+100))
	if dR == 0 {
		goto G
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < q4 {
		goto G
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = q5
	if q5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
G:
	dS = *(*int32)(unsafe.Add(a, uint32(G)+80))
	if dS == 0 {
		goto H
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < q6 {
		goto H
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = q7
	if q7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
H:
	xA = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	if xA == 0 {
		aG = ai
		be = G
		goto h
	}
	Fn8037(m, 0)
	a = m.M
	q8 = m.G1
	Fn7816(m, q8+41719, aF, q8+1028)
	a = m.M
	aG = ai
	be = G
	goto h
a:
	dP = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if dP == 0 {
		ai = f
		aE = g
		G = e
		O = h
		aF = i
		goto g
	}
	qY = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < qY {
		ai = f
		aE = g
		G = e
		O = h
		aF = i
		goto g
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = qZ
	if qZ != 0 {
		ai = f
		aE = g
		G = e
		O = h
		aF = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	ai = f
	aE = g
	G = e
	O = h
	aF = i
	goto g
I:
	ai = l0
	aE = l1
	G = b
	O = gx
	aF = 285
	goto g
w:
	gv = 285
	gw = 0
	qW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qW {
		f = l0
		g = l1
		e = b
		h = gw
		i = gv
		goto a
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = qX
	if qX != 0 {
		f = l0
		g = l1
		e = b
		h = gw
		i = gv
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = l0
	g = l1
	e = b
	h = gw
	i = gv
	goto a
bw:
	qQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < qQ {
		goto bx
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = qR
	if qR != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bx:
	qS = 285
	qT = 0
	xw = Fn8004(m)
	a = m.M
	if xw != 0 {
		f = l0
		g = l1
		e = b
		h = qT
		i = qS
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = qP
	qU = m.G1
	if el != 0 {
		goto dg
	}
	qV = 21920
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qU + qV
	xx = m.G22
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	xz = m.Env.PyErr_Format(m, xy, qU+45284, b+32)
	a = m.M
	f = l0
	g = l1
	e = b
	h = qT
	i = qS
	goto a
x:
	qI = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	dM = *(*int32)(unsafe.Add(a, uint32(qI)))
	xv = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(qI))) = xv
	dN = *(*int32)(unsafe.Add(a, uint32(d)+104))
	dO = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if dM == 0 {
		goto J
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < qJ {
		goto J
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = qK
	if qK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
J:
	if dO == 0 {
		goto K
	}
	qL = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < qL {
		goto K
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = qM
	if qM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
K:
	b0 = 0
	if dN == b0 {
		f = ag
		g = ah
		e = d
		h = b0
		i = aD
		goto a
	}
	qN = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < qN {
		f = ag
		g = ah
		e = d
		h = b0
		i = aD
		goto a
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = qO
	if qO != 0 {
		f = ag
		g = ah
		e = d
		h = b0
		i = aD
		goto a
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	f = ag
	g = ah
	e = d
	h = b0
	i = aD
	goto a
L:
	if l == o {
		dC = 1
		goto M
	}
	wW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	wX = *(*int32)(unsafe.Add(a, uint32(wW)+84))
	if -1 < wX {
		goto N
	}
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if wY&64 == 0 {
		goto N
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(wZ)+84))
	if -1 < pk {
		goto by
	}
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if w0&64 == 0 {
		goto by
	}
	pl = 1
	if l == o {
		bN = pl
		goto l
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if f5 == 0 {
		goto di
	}
	pm = *(*int32)(unsafe.Add(a, uint32(f5)+8))
	if 1 <= pm {
		goto dj
	}
	pq = 0
dk:
	dC = pq
M:
	py = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < py {
		goto bz
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = pz
	if pz != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bz:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+116))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if dD == 0 {
		goto bA
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(dD)+20))
	if w9 == a8 {
		goto bA
	}
	xa = m.Env.PyException_SetTraceback(m, dD, a8)
	a = m.M
bA:
	dE = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = dD
	if dE == 0 {
		goto O
	}
	pA = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < pA {
		goto O
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = pB
	if pB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
O:
	if l == 0 {
		goto P
	}
	pC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < pC {
		goto P
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = pD
	if pD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	if a8 == 0 {
		goto Q
	}
	pE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < pE {
		goto Q
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pF
	if pF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
Q:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = gg
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = gg
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = gg
	if dC != 0 {
		goto dl
	}
	ah = C
	aD = 288
	goto x
i:
	wS = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[31])))
	f4 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
	wT = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(wT)+72))
	if ph == 0 {
		goto dm
	}
	wU = m.T0[ph].(func(*base.Module, int32, int32) int32)(m, f4, pg)
	a = m.M
	dz = wU
dn:
	*(*int32)(unsafe.Add(a, uint32(x)+80)) = dz
	if dz != 0 {
		goto do
	}
	f = N
	g = a5
	e = x
	h = 0
	i = 317
	goto a
m:
	du = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if du == 0 {
		goto R
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < o6 {
		goto R
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = o7
	if o7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
R:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = f2
	dv = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if dv == f2 {
		goto S
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < o8 {
		goto S
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = o9
	if o9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
S:
	dw = *(*int32)(unsafe.Add(a, uint32(C)+88))
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = dx
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = dx
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = dx
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = dw
	if dw == dx {
		l = f2
		goto T
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = a4
	pa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pa {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = pa + 1
dp:
	dy = *(*int32)(unsafe.Add(a, uint32(dw)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = dy
	if dy == 0 {
		l = a4
		goto T
	}
	pb = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < pb {
		l = a4
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = pb + 1
	l = a4
T:
	pc = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[32])))
	f3 = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[33])))
	wO = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, wN, f3, wO)
	a = m.M
	if bM == 0 {
		goto dq
	}
	pd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < pd {
		o = bM
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = pd + 1
	o = bM
	goto L
b:
	dt = *(*int32)(unsafe.Add(a, uint32(q)+100))
	if dt == 0 {
		ag = s
		C = t
		d = q
		L = u
		goto m
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < o4 {
		ag = s
		C = t
		d = q
		L = u
		goto m
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = o5
	if o5 != 0 {
		ag = s
		C = t
		d = q
		L = u
		goto m
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	ag = s
	C = t
	d = q
	L = u
	goto m
bB:
	m.Env.X_Py_Dealloc(m, o3)
	a = m.M
	s = l0
	t = l1
	q = b
	u = c
	goto b
bC:
	dq = *(*int32)(unsafe.Add(a, uint32(af)+112))
	if dq == 0 {
		goto U
	}
	oV = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < oV {
		goto U
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = oW
	if oW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
U:
	oX = 0
	*(*int32)(unsafe.Add(a, uint32(af)+112)) = oX
	dr = *(*int32)(unsafe.Add(a, uint32(af)+108))
	if dr == oX {
		goto V
	}
	oY = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < oY {
		goto V
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = oZ
	if oZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
V:
	o0 = 0
	*(*int32)(unsafe.Add(a, uint32(af)+108)) = o0
	ds = *(*int32)(unsafe.Add(a, uint32(af)+104))
	if ds == o0 {
		goto W
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < o1 {
		goto W
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = o2
	if o2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(af)+104)) = 0
	N = oS
	a5 = oT
	x = af
	a6 = oU
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	oS = l0
	oT = l1
	af = b
	oU = c
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if 1073741823 < f1 {
		goto y
	}
	oR = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = oR
	if oR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
	goto y
n:
	if F == 0 {
		oS = l0
		oT = l1
		af = b
		oU = c
		goto bC
	}
	wA = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[34])))
	wB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	oG = *(*int32)(unsafe.Add(a, uint32(wB)+64))
	if oG != 0 {
		goto dr
	}
	wC = m.Env.PyObject_Call(m, F, oF, int32(0))
	a = m.M
	ae = wC
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	oI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < oI {
		goto bF
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = oJ
	if oJ != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bF:
	oK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oK
	if ae == oK {
		s = l0
		t = l1
		q = b
		u = c
		goto b
	}
	oL = Fn8045(m, l0, ae, b+124)
	a = m.M
	oM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < oM {
		goto bG
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = oN
	if oN != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if oL == 1 {
		goto ds
	}
	if oL != 0 {
		s = l0
		t = l1
		q = b
		u = c
		goto b
	}
	oO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	wJ = *(*int32)(unsafe.Add(a, uint32(oO)))
	f0 = oO
	f1 = wJ
	goto bD
dt:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dk == 0 {
		goto X
	}
	op = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < op {
		goto X
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = oq
	if oq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
X:
	or = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = or
	dl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dl == or {
		goto Y
	}
	os = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < os {
		goto Y
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = ot
	if ot != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
Y:
	ou = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ou
	if az == ou {
		goto Z
	}
	ov = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ov {
		goto Z
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ow
	if ow != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Z:
	ox = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dm = *(*int32)(unsafe.Add(a, uint32(ox)))
	wz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(ox))) = wz
	oy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = oy
	dn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	do = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dm == oy {
		goto aa
	}
	oz = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < oz {
		goto aa
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = oA
	if oA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
aa:
	if do == 0 {
		goto ab
	}
	oB = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < oB {
		goto ab
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = oC
	if oC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ab:
	if dn == 0 {
		F = a3
		goto n
	}
	oD = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < oD {
		F = a3
		goto n
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = oE
	if oE != 0 {
		F = a3
		goto n
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	F = a3
	goto n
bH:
	oi = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = oh
	if dj == 0 {
		goto ac
	}
	oj = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < oj {
		goto ac
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = ok
	if ok != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
ac:
	if bL == 0 {
		goto ad
	}
	ol = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ol {
		goto ad
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = om
	if om != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ad:
	if bK == 0 {
		s = l0
		t = l1
		q = b
		u = c
		goto b
	}
	on = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < on {
		s = l0
		t = l1
		q = b
		u = c
		goto b
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = oo
	if oo == 0 {
		o3 = bK
		goto bB
	}
	s = l0
	t = l1
	q = b
	u = c
	goto b
o:
	ww = *(*int32)(unsafe.Add(a, uint32(b)+88))
	wx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	wy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bK = wy
	oh = ww
	bL = wx
	goto bH
ae:
	wo = m.G9
	if K == wo {
		goto bI
	}
	wp = m.G10
	if K == wp {
		goto bI
	}
	wq = m.G5
	if K != wq {
		goto du
	}
bI:
	wr = m.G9
	fY = base.B2i32(K == wr)
dv:
	of = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < of {
		goto bJ
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = og
	if og != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bJ:
	if fY < 0 {
		goto o
	}
	if fY != 0 {
		goto dt
	}
	wt = m.Env.PyThreadState_Get(m)
	a = m.M
	wu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	wv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn7862(m, wt, wu, wv, az)
	a = m.M
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fZ
	goto o
p:
	nX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nX
	di = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if di == nX {
		goto af
	}
	nY = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < nY {
		goto af
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = nZ
	if nZ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
af:
	n0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n0
	if ad == n0 {
		goto ag
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < n1 {
		goto ag
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = n2
	if n2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	n3 = m.G1
	Fn7816(m, n3+41692, bJ, n3+1028)
	a = m.M
	Fn7817(m, l1, b+116, b+120, b+100)
	a = m.M
	v5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v5
	v6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v6
	fX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fX
	a1 = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if a1 == 0 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	v7 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	n4 = *(*int32)(unsafe.Add(a, uint32(v7)+64))
	if n4 != 0 {
		goto dw
	}
	v8 = m.Env.PyObject_Call(m, a2, a1, int32(0))
	a = m.M
	ay = v8
bK:
	n6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < n6 {
		goto bL
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = n7
	if n7 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	n8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < n8 {
		goto bM
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = n9
	if n9 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bM:
	if ay == 0 {
		goto o
	}
	oa = Fn8045(m, l0, ay, b+124)
	a = m.M
	ob = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ob {
		goto bN
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = oc
	if oc != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bN:
	if oa == 1 {
		goto dx
	}
	if oa != 0 {
		goto o
	}
	wf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	od = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = od
	K = wf
	a3 = od
	az = fX
	goto ae
bO:
	nW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nW
	bJ = nV
	ad = nW
	goto p
ah:
	nV = 289
	goto bO
c:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cX == 0 {
		goto ai
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < l5 {
		goto ai
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = l6
	if l6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ai:
	l7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l7
	cY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cY == l7 {
		goto aj
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < l8 {
		goto aj
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = l9
	if l9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aj:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cZ == 0 {
		goto ak
	}
	ma = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ma {
		goto ak
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = mb
	if mb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
ak:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fA
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c0 == fA {
		goto al
	}
	mc = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < mc {
		goto al
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = md
	if md != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
al:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c1
	if c1 == c2 {
		k = fA
		goto am
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	me = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < me {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = me + 1
dy:
	c3 = *(*int32)(unsafe.Add(a, uint32(c1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c3
	if c3 == 0 {
		k = aT
		goto am
	}
	mf = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < mf {
		k = aT
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = mf + 1
	k = aT
am:
	mg = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[32])))
	fB = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[33])))
	vq = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, vp, fB, vq)
	a = m.M
	if bw == 0 {
		goto dz
	}
	mh = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mh {
		n = bw
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = mh + 1
	n = bw
bP:
	if k == n {
		c5 = 1
		goto an
	}
	vu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vv = *(*int32)(unsafe.Add(a, uint32(vu)+84))
	if -1 < vv {
		goto ao
	}
	vw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if vw&64 == 0 {
		goto ao
	}
	vx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mk = *(*int32)(unsafe.Add(a, uint32(vx)+84))
	if -1 < mk {
		goto bQ
	}
	vy = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if vy&64 == 0 {
		goto bQ
	}
	ml = 1
	if k == n {
		bx = ml
		goto q
	}
	fC = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if fC == 0 {
		goto dA
	}
	mm = *(*int32)(unsafe.Add(a, uint32(fC)+8))
	if 1 <= mm {
		goto dB
	}
	mq = 0
dC:
	c5 = mq
an:
	my = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < my {
		goto bR
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mz
	if mz != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bR:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c6 == 0 {
		goto bS
	}
	vH = *(*int32)(unsafe.Add(a, uint32(c6)+20))
	if vH == aV {
		goto bS
	}
	vI = m.Env.PyException_SetTraceback(m, c6, aV)
	a = m.M
bS:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = c6
	if c7 == 0 {
		goto ap
	}
	mA = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < mA {
		goto ap
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = mB
	if mB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
ap:
	if k == 0 {
		goto aq
	}
	mC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < mC {
		goto aq
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = mD
	if mD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aq:
	if aV == 0 {
		goto ar
	}
	mE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < mE {
		goto ar
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = mF
	if mF != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ar:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fN
	if c5 != 0 {
		goto dD
	}
	ac = l1
	ax = 303
as:
	nO = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	df = *(*int32)(unsafe.Add(a, uint32(nO)))
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(nO))) = v4
	dg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if df == 0 {
		goto at
	}
	nP = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < nP {
		goto at
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = nQ
	if nQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
at:
	if dh == 0 {
		goto au
	}
	nR = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < nR {
		goto au
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = nS
	if nS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
au:
	bI = 0
	if dg == bI {
		f = l0
		g = ac
		e = b
		h = bI
		i = ax
		goto a
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < nT {
		f = l0
		g = ac
		e = b
		h = bI
		i = ax
		goto a
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = nU
	if nU != 0 {
		f = l0
		g = ac
		e = b
		h = bI
		i = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	f = l0
	g = ac
	e = b
	h = bI
	i = ax
	goto a
bT:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cU == 0 {
		goto av
	}
	lU = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < lU {
		goto av
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = lV
	if lV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
av:
	lW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lW
	cV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cV == lW {
		goto aw
	}
	lX = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < lX {
		goto aw
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = lY
	if lY != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aw:
	lZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lZ
	cW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cW == lZ {
		goto ax
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < l3 {
		goto ax
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = l4
	if l4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	N = l0
	a5 = l1
	x = b
	a6 = c
	goto i
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if 1073741823 < fz {
		goto z
	}
	lT = fz + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = lT
	if lT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
	goto z
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto bT
	}
	vc = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[34])))
	vd = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(vd)+64))
	if lI != 0 {
		goto dE
	}
	ve = m.Env.PyObject_Call(m, aq, lH, int32(0))
	a = m.M
	ab = ve
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	lK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lK {
		goto bW
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lL
	if lL != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bW:
	lM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lM
	if ab == lM {
		goto c
	}
	lN = Fn8045(m, l0, ab, b+124)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lO {
		goto bX
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lP
	if lP != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if lN == 1 {
		goto dF
	}
	if lN != 0 {
		goto c
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	vl = *(*int32)(unsafe.Add(a, uint32(lQ)))
	fy = lQ
	fz = vl
	goto bU
dG:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cP == 0 {
		goto ay
	}
	lr = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lr {
		goto ay
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ls
	if ls != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ay:
	lt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lt
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cQ == lt {
		goto az
	}
	lu = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lu {
		goto az
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lv
	if lv != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
az:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lw
	if ap == lw {
		goto aA
	}
	lx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lx {
		goto aA
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ly
	if ly != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aA:
	lz = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cR = *(*int32)(unsafe.Add(a, uint32(lz)))
	vb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(lz))) = vb
	lA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lA
	cS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cR == lA {
		goto aB
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lB {
		goto aB
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = lC
	if lC != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
aB:
	if aa == 0 {
		goto aC
	}
	lD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lD {
		goto aC
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lE
	if lE != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aC:
	if cS == 0 {
		goto r
	}
	lF = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < lF {
		goto r
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = lG
	if lG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
	goto r
j:
	lk = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cN = *(*int32)(unsafe.Add(a, uint32(lk)))
	va = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(lk))) = va
	cO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cN == 0 {
		goto aD
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ll {
		goto aD
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = lm
	if lm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aD:
	if R == 0 {
		goto aE
	}
	ln = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ln {
		goto aE
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = lo
	if lo != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aE:
	if cO == 0 {
		goto c
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < lp {
		goto c
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = lq
	if lq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	goto c
aF:
	u2 = m.G9
	if J == u2 {
		goto bY
	}
	u3 = m.G10
	if J == u3 {
		goto bY
	}
	u4 = m.G5
	if J != u4 {
		goto dH
	}
bY:
	u5 = m.G9
	fw = base.B2i32(J == u5)
dI:
	lh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lh {
		goto bZ
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = li
	if li != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bZ:
	lj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lj
	if fw < lj {
		R = aa
		goto j
	}
	if fw != 0 {
		goto dG
	}
	u7 = m.Env.PyThreadState_Get(m)
	a = m.M
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn7862(m, u7, u8, u9, ap)
	a = m.M
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fx
	R = aa
	goto j
d:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kU
	cK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cK == kU {
		goto aG
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < kV {
		goto aG
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = kW
	if kW != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aG:
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kX
	cL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cL == kX {
		goto aH
	}
	kY = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kY {
		goto aH
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kZ
	if kZ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aH:
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k0
	cM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cM == k0 {
		goto aI
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < k1 {
		goto aI
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = k2
	if k2 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aI:
	k3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k3
	if r == k3 {
		goto aJ
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < k4 {
		goto aJ
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = k5
	if k5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aJ:
	k6 = m.G1
	Fn7816(m, k6+41692, B, k6+1028)
	a = m.M
	Fn7817(m, l1, b+120, b+116, b+80)
	a = m.M
	uK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uK
	uL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uL
	fv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fv
	aR = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if aR == 0 {
		R = p
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	uM = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	k7 = *(*int32)(unsafe.Add(a, uint32(uM)+64))
	if k7 != 0 {
		goto dJ
	}
	uN = m.Env.PyObject_Call(m, aS, aR, int32(0))
	a = m.M
	Z = uN
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	k9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < k9 {
		goto b1
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = la
	if la != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	lb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < lb {
		goto b2
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = lc
	if lc != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
b2:
	if Z == 0 {
		R = p
		goto j
	}
	ld = Fn8045(m, l0, Z, b+124)
	a = m.M
	le = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < le {
		goto b3
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = lf
	if lf != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if ld == 1 {
		goto dK
	}
	if ld != 0 {
		R = p
		goto j
	}
	uU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	J = uU
	ap = fv
	aa = p
	goto aF
dL:
	cJ = 304
	if A == 0 {
		r = I
		p = w
		B = cJ
		goto d
	}
	kS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kS {
		r = I
		p = w
		B = cJ
		goto d
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kT
	if kT != 0 {
		r = I
		p = w
		B = cJ
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = I
	p = w
	B = cJ
	goto d
aK:
	uG = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[31])))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+44))
	uH = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(uH)+76))
	if kF == 0 {
		goto dM
	}
	uI = m.T0[kF].(func(*base.Module, int32, int32, int32) int32)(m, ft, kE, cG)
	a = m.M
	kG = uI
dN:
	kH = 0
	if kH <= kG {
		goto dO
	}
	r = kH
	p = ao
	B = 310
	goto d
b4:
	un = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[35])))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	uo = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(uo)+72))
	if kc == 0 {
		goto dP
	}
	up = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, fi, kb)
	a = m.M
	I = up
dQ:
	if I != 0 {
		goto dR
	}
	r = 0
	p = w
	B = 305
	goto d
dS:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fa
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[36])))
	bv = Fn7813(m, ud)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bv
	jX = 316
	if bv == fa {
		ai = l0
		aE = l1
		G = b
		O = fa
		aF = jX
		goto g
	}
	ue = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	uf = m.G21
	if ue == uf {
		goto dT
	}
	cz = b + 52
	cA = -2147483648
aL:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	ug = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ug
	uh = *(*int32)(unsafe.Add(a, uint32(b)+120))
	an = Fn7827(m, uh, cz, cA, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	ui = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn7793(m, ui)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cB
	fg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	j2 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < j2 {
		goto b5
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = j3
	if j3 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
b5:
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j4
	if an == j4 {
		ai = l0
		aE = l1
		G = b
		O = cB
		aF = jX
		goto g
	}
	uj = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[31])))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	uk = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(uk)+76))
	if j6 == 0 {
		goto dU
	}
	ul = m.T0[j6].(func(*base.Module, int32, int32, int32) int32)(m, fh, j5, an)
	a = m.M
	j7 = ul
dV:
	j8 = 0
	if j8 <= j7 {
		goto dW
	}
	f = l0
	g = l1
	e = b
	h = j8
	i = 316
	goto a
A:
	jV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jV {
		goto b6
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jW
	if jW != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto c
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e4
	jJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jJ {
		goto b7
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jK
	if jK != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	t3 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	e6 = t3
dX:
	X = *(*int32)(unsafe.Add(a, uint32(e6)))
	if X == 0 {
		goto dY
	}
	t4 = m.G5
	if X != t4 {
		goto dZ
	}
dY:
	jL = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	if jL != 0 {
		e6 = jL
		goto dX
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	jO = cx
	w = cx
	e8 = cx
d0:
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t6
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e8
	jP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jP
	jQ = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[32])))
	e9 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[37])))
	t8 = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	cy = m.Env.X_PyDict_GetItem_KnownHash(m, t7, e9, t8)
	a = m.M
	if cy == jP {
		goto d1
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jR {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = jR + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	goto b4
d3:
	tF = m.G1
	jh = 0
	tG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	tH = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[38])))
	ji = Fn8055(m, tG, tH)
	a = m.M
	if jh <= ji {
		goto d4
	}
	f = l0
	g = l1
	e = b
	h = jh
	i = 301
	goto a
b8:
	jf = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jf {
		s = l0
		t = l1
		q = b
		u = c
		goto b
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jg
	if jg != 0 {
		s = l0
		t = l1
		q = b
		u = c
		goto b
	}
	o3 = cq
	goto bB
B:
	jc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jc {
		goto b9
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jd
	if jd != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
b9:
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = je
	if bp == je {
		s = l0
		t = l1
		q = b
		u = c
		goto b
	}
	cq = bp
	goto b8
f:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i9
	cp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cp == i9 {
		bJ = D
		ad = E
		goto p
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ja {
		bJ = D
		ad = E
		goto p
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jb
	if jb != 0 {
		bJ = D
		ad = E
		goto p
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	bJ = D
	ad = E
	goto p
d5:
	co = 289
	if z == 0 {
		D = co
		E = H
		goto f
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < i7 {
		D = co
		E = H
		goto f
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = i8
	if i8 != 0 {
		D = co
		E = H
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	D = co
	E = H
	goto f
aN:
	tA = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[31])))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	tB = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(tB)+76))
	if iT == 0 {
		goto d6
	}
	tC = m.T0[iT].(func(*base.Module, int32, int32, int32) int32)(m, eP, iS, cl)
	a = m.M
	iU = tC
d7:
	iV = 0
	if iV <= iU {
		goto d8
	}
	D = 296
	E = iV
	goto f
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ez
	ig = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ig {
		goto ca
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ih
	if ih != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ca:
	s7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eB = s7
d9:
	W = *(*int32)(unsafe.Add(a, uint32(eB)))
	if W == 0 {
		goto ea
	}
	s8 = m.G5
	if W != s8 {
		goto eb
	}
ea:
	ii = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	if ii != 0 {
		eB = ii
		goto d9
	}
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	il = bn
	eC = bn
	eD = bn
ec:
	ta = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ta
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eD
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = im
	in = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[32])))
	eE = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[39])))
	tc = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	cg = m.Env.X_PyDict_GetItem_KnownHash(m, tb, eE, tc)
	a = m.M
	if cg == im {
		goto ed
	}
	io = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < io {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = io + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cg
ef:
	tg = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[35])))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	th = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	is = *(*int32)(unsafe.Add(a, uint32(th)+72))
	if is == 0 {
		goto eg
	}
	ti = m.T0[is].(func(*base.Module, int32, int32) int32)(m, eF, ir)
	a = m.M
	H = ti
eh:
	if H != 0 {
		goto ei
	}
	D = 290
	E = 0
	goto f
cb:
	sr = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	ss = m.G21
	if sr == ss {
		goto ej
	}
	b5 = b + 52
	b6 = -2147483647
aP:
	st = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = st
	su = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = su
	sv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hp = 0
	j = Fn7827(m, sv, b5, b6, hp)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b7 == hp {
		goto aQ
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hq {
		goto aQ
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hr
	if hr != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hs = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < hs {
		goto cc
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = ht
	if ht != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
cc:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ef
	if j == ef {
		gx = ef
		goto I
	}
	hu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sw = m.G31
	if hu == sw {
		goto ek
	}
	sx = m.G32
	if hu != sx {
		goto el
	}
	hv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hv != 2 {
		bh = hv
		goto cd
	}
	hw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < hx {
		hy = hw
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = hx + 1
	sy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hy = sy
em:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < hz {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = hz + 1
en:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eh
ce:
	hF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hF {
		goto C
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hG
	if hG == 0 {
		hM = j
		goto cf
	}
C:
	hN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hN
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = sJ
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b8
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[40])))
	hO = Fn8055(m, hN, sL)
	a = m.M
	if b8 <= hO {
		goto eo
	}
	f = l0
	g = l1
	e = b
	h = b8
	i = 286
	goto a
de:
	sm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hi
	sn = *(*int32)(unsafe.Add(a, uint32(c)+60))
	so = *(*int32)(unsafe.Add(a, uint32(c)+56))
	re = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = re
	sp = *(*int32)(unsafe.Add(a, uint32(c)+68))
	sq = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = re
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = sm
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = so
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = sn
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = sq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sp
	if l2 == hi {
		goto c
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hj < 1073741824 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto z
dd:
	sd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	se = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gB = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = gB
	sf = *(*int32)(unsafe.Add(a, uint32(c)+64))
	sg = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = gB
	sh = *(*int32)(unsafe.Add(a, uint32(c)+72))
	si = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = se
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = sd
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = sg
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = sf
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = si
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = sh
	sj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = sj
	sk = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sk
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aJ
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d8
	sl = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sl
	if l2 == aJ {
		R = d7
		goto j
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hh {
		J = l2
		ap = d8
		aa = d7
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = hh + 1
	J = l2
	ap = d8
	aa = d7
	goto aF
dc:
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hf
	r8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	r9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gA
	sa = *(*int32)(unsafe.Add(a, uint32(c)+68))
	sb = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gA
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	sc = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r7
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r9
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r8
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = sb
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = sa
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sc
	if l2 != 0 {
		goto eq
	}
	r = hf
	p = d6
	B = 310
	goto d
db:
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hd
	r5 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	r6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	rd = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = rd
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = rd
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r6
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b3
	if l2 == hd {
		aO = b3
		goto A
	}
	he = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < he {
		e4 = l2
		bu = d5
		e5 = b3
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = he + 1
	e4 = l2
	bu = d5
	e5 = b3
	goto aM
da:
	rZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ha
	r0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	r1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	rc = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = rc
	r2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	r3 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = rc
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = rZ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r2
	if l2 == ha {
		s = l0
		t = l1
		q = b
		u = c
		goto b
	}
	hb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hb < 1073741824 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto y
c9:
	rU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	rV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = gz
	rW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	rX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = gz
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	rY = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = rV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = rU
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = rX
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = rW
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rY
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d4
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g8
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aI
	if l2 == aI {
		bK = g8
		oh = g7
		bL = g6
		goto bH
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g9 {
		K = l2
		a3 = d4
		az = d3
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g9 + 1
	K = l2
	a3 = d4
	az = d3
	goto ae
c8:
	rO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	rP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gy = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = gy
	rQ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	rR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = gy
	rS = *(*int32)(unsafe.Add(a, uint32(c)+72))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = rP
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = rO
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = rQ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = rS
	rT = *(*int32)(unsafe.Add(a, uint32(c)+76))
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = g4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rT
	if l2 != 0 {
		goto es
	}
	D = 296
	E = g4
	goto f
c7:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	rL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	rb = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = rb
	rM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g2
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	rN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = rb
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = rL
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = rM
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rN
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	if l2 == g2 {
		bp = d1
		aM = b2
		goto B
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g3 {
		ez = l2
		bm = d1
		eA = b2
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g3 + 1
	ez = l2
	bm = d1
	eA = b2
	goto aO
c6:
	rh = m.G5
	if l2 == rh {
		goto et
	}
	gC = 272
	dT = 0
	if l2 == dT {
		f = l0
		g = l1
		e = b
		h = dT
		i = gC
		goto a
	}
	ri = m.G1
	rj = m.G12
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	m.Env.PyErr_SetString(m, rk, ri+57674)
	a = m.M
	f = l0
	g = l1
	e = b
	h = dT
	i = gC
	goto a
et:
	rl = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[31])))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	rm = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(rm)+72))
	if gE == 0 {
		goto eu
	}
	rn = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, dU, gD)
	a = m.M
	aH = rn
ev:
	dV = 0
	if aH != 0 {
		goto ew
	}
	f = l0
	g = l1
	e = b
	h = dV
	i = 279
	goto a
eu:
	ro = m.Env.PyObject_GetAttr(m, dU, gD)
	a = m.M
	aH = ro
	goto ev
ew:
	gF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gF {
		goto cg
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gG
	if gG != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cg:
	rp = m.G5
	if aH != rp {
		N = l0
		a5 = l1
		x = b
		a6 = c
		goto i
	}
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[41])))
	if rr == 0 {
		goto ex
	}
	gH = 280
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[42])))
	bf = Fn7813(m, rt)
	a = m.M
	if bf == 0 {
		f = l0
		g = l1
		e = b
		h = dV
		i = gH
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gI {
		goto ch
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gJ
	if gJ != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ch:
	ru = m.G5
	if bf == ru {
		rv = m.G1
		rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[43])))
		gK = 0
		rx = m.G40
		ry = *(*int32)(unsafe.Add(a, uint32(rx)))
		Fn7866(m, ry, rw, gK)
		a = m.M
		f = l0
		g = l1
		e = b
		h = gK
		i = gH
		goto a
	}
ex:
	rz = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[35])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	rA = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(rA)+72))
	if gM == 0 {
		goto ey
	}
	rB = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, dW, gL)
	a = m.M
	aj = rB
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	gN = 283
	if aj == 0 {
		f = l0
		g = l1
		e = b
		h = dV
		i = gN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	gO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gO {
		gP = aj
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = gO + 1
	rD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gP = rD
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gP
	gQ = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rE
	rF = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[45])))
	gR = 0
	gS = m.Env.PyObject_VectorcallMethod(m, rF, b+48, int32(-2147483646), gR)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b1 == gR {
		goto aR
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gT {
		goto aR
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gU
	if gU != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gV = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < gV {
		goto ci
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = gW
	if gW != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
ci:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dY
	if gS == dY {
		f = l0
		g = l1
		e = b
		h = dY
		i = gN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gS
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gX
	gY = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[32])))
	dZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[42])))
	rH = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, rG, dZ, rH)
	a = m.M
	if bg == gX {
		goto eB
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gZ {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gZ + 1
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bg
	b4 = bg
	goto cb
ey:
	rC = m.Env.PyObject_GetAttr(m, dW, gL)
	a = m.M
	aj = rC
	goto ez
eB:
	g0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g0 == 0 {
		goto cj
	}
	rI = m.G16
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = m.Env.PyErr_GivenExceptionMatches(m, g0, rJ)
	a = m.M
	if rK != 0 {
		goto eD
	}
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g1
	gx = g1
	goto I
cj:
	d0 = Fn7832(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d0
	if d0 != 0 {
		b4 = d0
		goto cb
	}
	gx = 0
	goto I
eD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cj
es:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l2
	g5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g5 {
		cl = l2
		aL = d2
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g5 + 1
	cl = l2
	aL = d2
	goto aN
er:
	hc = hb + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hc
	f0 = l2
	f1 = hc
	goto bD
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l2
	hg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hg {
		cG = l2
		ao = d6
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = hg + 1
	cG = l2
	ao = d6
	goto aK
ep:
	hk = hj + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hk
	fy = l2
	fz = hk
	goto bU
ej:
	d9 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < hl {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = hl + 1
eE:
	hm = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < hm {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = hm + 1
eF:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ea
	ec = 2
	ed = b + 48
	hn = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < hn {
		b5 = ed
		b6 = ec
		goto aP
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = ho
	if ho != 0 {
		b5 = ed
		b6 = ec
		goto aP
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
	b5 = ed
	b6 = ec
	goto aP
cf:
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
	goto C
el:
	y = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if y == 0 {
		goto w
	}
	hH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hH {
		goto ck
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hI
	if hI != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ck:
	sG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(sG)+112))
	el = m.T0[ek].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = el
	if el != 0 {
		goto eG
	}
	qP = 0
	goto bw
eH:
	ei = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ei
	hD = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < hD {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = hD + 1
eI:
	ej = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ej
	hE = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < hE {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = hE + 1
	goto ce
cd:
	if bh < 3 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	sz = m.G1
	sA = m.G22
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	sC = m.Env.PyErr_Format(m, sB, sz+104371, b)
	a = m.M
	goto w
ek:
	hA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hA == 2 {
		goto eH
	}
	bh = hA
	goto cd
eJ:
	if bh < 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh
	hB = m.G1
	if bh != 0 {
		goto eK
	}
	hC = 21920
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hB + hC
	sD = m.G22
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = m.Env.PyErr_Format(m, sE, hB+45284, b+16)
	a = m.M
	goto w
eK:
	hC = 104833
	goto eL
eG:
	hJ = m.T0[ek].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hJ
	if hJ == 0 {
		qP = 1
		goto bw
	}
	sH = m.T0[ek].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	sI = Fn8003(m, sH)
	a = m.M
	if !(0 <= sI) {
		f = l0
		g = l1
		e = b
		h = y
		i = 285
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hK {
		goto C
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hL
	if hL != 0 {
		goto C
	}
	hM = y
	goto cf
eo:
	if hO == 0 {
		goto d3
	}
	Fn7814(m, l1, b+112, b+108, b+104)
	a = m.M
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hP
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[46])))
	hQ = Fn7813(m, sN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hQ
	if hQ == hP {
		s = l0
		t = l1
		q = b
		u = c
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	hR = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hR {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = hR + 1
eM:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b9
	hS = -2147483647
	sO = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[47])))
	bi = m.Env.PyObject_VectorcallMethod(m, sP, b+48, hS, ca)
	a = m.M
	Fn7793(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	if bi == ca {
		ag = l0
		C = l1
		d = b
		L = c
		goto m
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+120))
	sQ = *(*int32)(unsafe.Add(a, uint32(em)+4))
	sR = m.G21
	if sQ == sR {
		goto eN
	}
	cb = b + 52
	cc = hS
aS:
	sS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sS
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	sT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hX = 0
	Q = Fn7827(m, sT, cb, cc, hX)
	a = m.M
	sU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn7793(m, sU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hY {
		goto cl
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hZ
	if hZ != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cl:
	es = *(*int32)(unsafe.Add(a, uint32(b)+120))
	h0 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < h0 {
		goto cm
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = h1
	if h1 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
cm:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h2
	if Q == h2 {
		s = l0
		t = l1
		q = b
		u = c
		goto b
	}
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[48])))
	ak = Fn8050(m, Q, sW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	if ak == 0 {
		cq = Q
		goto b8
	}
	sX = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[49])))
	bj = Fn8050(m, Q, sY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	if bj == 0 {
		bp = Q
		aM = ak
		goto B
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	s0 = m.G21
	if sZ == s0 {
		goto eO
	}
	bl = 0
	cd = b + 52
	ce = -2147483648
aT:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	s2 = Fn7827(m, s1, cd, ce, h7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s2
	Fn7793(m, bl)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(b)+116))
	h8 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < h8 {
		goto cn
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = h9
	if h9 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
cn:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ib == ia {
		bp = Q
		aM = ak
		goto B
	}
	ic = Fn8045(m, l0, ib, b+124)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(b)+120))
	id = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < id {
		goto co
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = ie
	if ie != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if ic == 1 {
		goto eP
	}
	if ic != 0 {
		bp = Q
		aM = ak
		goto B
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ez = s3
	bm = Q
	eA = ak
	goto aO
eN:
	en = *(*int32)(unsafe.Add(a, uint32(em)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(em)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < hT {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = hT + 1
eQ:
	hU = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < hU {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = hU + 1
eR:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eo
	eq = 2
	er = b + 48
	hV = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < hV {
		cb = er
		cc = eq
		goto aS
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = hW
	if hW != 0 {
		cb = er
		cc = eq
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
	cb = er
	cc = eq
	goto aS
eO:
	et = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < h3 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = h3 + 1
eS:
	h4 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < h4 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = h4 + 1
eT:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = et
	ev = 1
	ew = b + 48
	h5 = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < h5 {
		bl = bk
		cd = ew
		ce = ev
		goto aT
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = h6
	if h6 != 0 {
		bl = bk
		cd = ew
		ce = ev
		goto aT
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	bl = bk
	cd = ew
	ce = ev
	goto aT
eP:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Q
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = s4
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = s5
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ak
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = s6
	Fn7855(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = b
	goto e
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	ij = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ij {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ij + 1
eU:
	cf = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cf
	ik = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ik {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ik + 1
eV:
	s9 = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	il = W
	eC = cf
	eD = s9
	goto ec
ed:
	ip = m.Env.PyErr_Occurred(m)
	a = m.M
	if ip == 0 {
		goto eW
	}
	td = m.G16
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	tf = m.Env.PyErr_GivenExceptionMatches(m, ip, te)
	a = m.M
	if tf == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eW:
	iq = Fn7832(m, eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iq
	if iq == 0 {
		goto ah
	}
	goto ef
eg:
	tj = m.Env.PyObject_GetAttr(m, eF, ir)
	a = m.M
	H = tj
	goto eh
ei:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	tk = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	tl = m.G21
	if tk == tl {
		goto eX
	}
	z = 0
	ch = b + 48 | 4
	ci = -2147483646
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	tm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tm
	tn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = tn
	to = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = to
	tp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tp
	tq = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[50])))
	if al == 0 {
		goto d5
	}
	ix = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ix {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ix + 1
eY:
	tr = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ts = m.Env.PyObject_Vectorcall(m, tr, ch, ci, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ts
	if z == 0 {
		goto aV
	}
	iy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iy {
		goto aV
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iz
	if iz != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aV:
	iA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iA {
		goto cp
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iB
	if iB != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cp:
	iC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iC {
		goto cq
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iD
	if iD != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	iE = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < iE {
		goto cr
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = iF
	if iF != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
cr:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aK == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	iG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iG {
		iH = aK
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = iG + 1
	tt = *(*int32)(unsafe.Add(a, uint32(b)+120))
	iH = tt
eZ:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iH
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[51])))
	iI = m.Env.PyObject_VectorcallMethod(m, tv, b+48, int32(-2147483647), eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iI
	cj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cj == eM {
		eN = iI
		goto e0
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iJ {
		goto cs
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iK
	if iK != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
cs:
	tw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eN = tw
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if eN != 0 {
		goto e1
	}
	nV = 296
	goto bO
eX:
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	it = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < it {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = it + 1
e2:
	iu = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < iu {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = iu + 1
e3:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eH
	eJ = 3
	eK = b + 48
	iv = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < iv {
		z = bo
		ch = eK
		ci = eJ
		goto aU
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = iw
	if iw != 0 {
		z = bo
		ch = eK
		ci = eJ
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
	z = bo
	ch = eK
	ci = eJ
	goto aU
e1:
	iL = Fn8045(m, l0, eN, b+124)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	iM = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < iM {
		goto ct
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = iN
	if iN != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
ct:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iO
	if iL == 1 {
		goto e4
	}
	if iL != 0 {
		D = 296
		E = iO
		goto f
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iR
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cl = iR
	aL = eC
	goto aN
e4:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = eD
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = il
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eC
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eA
	tx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = tx
	ty = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ty
	tz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = tz
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ck == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	iP = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iP {
		goto aW
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iQ
	if iQ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	P = b
	goto e
d6:
	tD = m.Env.PyObject_SetAttr(m, eP, iS, cl)
	a = m.M
	iU = tD
	goto d7
d8:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	iW = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < iW {
		goto cu
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = iX
	if iX != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
cu:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iY
	if aL == iY {
		goto aX
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iZ {
		goto aX
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = i0
	if i0 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aX:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i1
	cm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cm == i1 {
		goto aY
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < i2 {
		goto aY
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = i3
	if i3 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aY:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i4
	cn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cn == i4 {
		goto aZ
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < i5 {
		goto aZ
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = i6
	if i6 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	tE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	F = tE
	goto n
d4:
	if ji == 0 {
		goto dS
	}
	Fn7814(m, l1, b+104, b+108, b+112)
	a = m.M
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jj
	tI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[46])))
	jk = Fn7813(m, tJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jk
	if jk == jj {
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jl = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jl {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = jl + 1
e5:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cr
	jm = -2147483647
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[47])))
	bq = m.Env.PyObject_VectorcallMethod(m, tL, b+48, jm, cs)
	a = m.M
	Fn7793(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cs
	if bq == cs {
		goto c
	}
	eR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	tM = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	tN = m.G21
	if tM == tN {
		goto e6
	}
	ct = b + 52
	cu = jm
a0:
	tO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tO
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	tP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	jr = 0
	aN = Fn7827(m, tP, ct, cu, jr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn7793(m, tQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < js {
		goto cv
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jt
	if jt != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cv:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ju = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < ju {
		goto cw
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = jv
	if jv != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
cw:
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jw
	if aN == jw {
		goto c
	}
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[48])))
	am = Fn8050(m, aN, tS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	if am == 0 {
		goto c
	}
	tT = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[49])))
	br = Fn8050(m, aN, tU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	if br == 0 {
		aO = am
		goto A
	}
	tV = *(*int32)(unsafe.Add(a, uint32(br)+4))
	tW = m.G21
	if tV == tW {
		goto e7
	}
	bt = 0
	cv = b + 52
	cw = -2147483648
a1:
	jB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt
	tX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	tY = Fn7827(m, tX, cv, cw, jB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tY
	Fn7793(m, bt)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jC = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < jC {
		goto cx
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = jD
	if jD != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
cx:
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if jF == jE {
		aO = am
		goto A
	}
	jG = Fn8045(m, l0, jF, b+124)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	jH = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < jH {
		goto cy
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = jI
	if jI != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if jG == 1 {
		goto e8
	}
	if jG != 0 {
		aO = am
		goto A
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e4 = tZ
	bu = aN
	e5 = am
	goto aM
e6:
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	jn = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < jn {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = jn + 1
e9:
	jo = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < jo {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = jo + 1
fa:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eT
	eV = 2
	eW = b + 48
	jp = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < jp {
		ct = eW
		cu = eV
		goto a0
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = jq
	if jq != 0 {
		ct = eW
		cu = eV
		goto a0
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
	ct = eW
	cu = eV
	goto a0
e7:
	eY = *(*int32)(unsafe.Add(a, uint32(br)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+12))
	jx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jx {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = jx + 1
fb:
	jy = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < jy {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = jy + 1
fc:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eY
	e0 = 1
	e1 = b + 48
	jz = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < jz {
		bt = bs
		cv = e1
		cw = e0
		goto a1
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = jA
	if jA != 0 {
		bt = bs
		cv = e1
		cw = e0
		goto a1
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
	bt = bs
	cv = e1
	cw = e0
	goto a1
e8:
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t0
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aN
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = t2
	Fn7855(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	P = b
	goto e
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	jM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jM {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = jM + 1
fd:
	e7 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < jN {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = jN + 1
fe:
	t5 = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	jO = X
	w = e7
	e8 = t5
	goto d0
d1:
	jS = m.Env.PyErr_Occurred(m)
	a = m.M
	if jS == 0 {
		goto cz
	}
	t9 = m.G16
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ub = m.Env.PyErr_GivenExceptionMatches(m, jS, ua)
	a = m.M
	if ub != 0 {
		goto ff
	}
	jT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jT
	r = jT
	p = w
	B = 304
	goto d
cz:
	jU = Fn7832(m, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jU
	if jU != 0 {
		goto b4
	}
	r = 0
	p = w
	B = 304
	goto d
ff:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cz
dT:
	fb = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < jY {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = jY + 1
fg:
	jZ = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < jZ {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = jZ + 1
fh:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fc
	fe = 1
	ff = b + 48
	j0 = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < j0 {
		cz = ff
		cA = fe
		goto aL
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = j1
	if j1 != 0 {
		cz = ff
		cA = fe
		goto aL
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	cz = ff
	cA = fe
	goto aL
dU:
	um = m.Env.PyObject_SetAttr(m, fh, j5, an)
	a = m.M
	j7 = um
	goto dV
dW:
	j9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < j9 {
		N = l0
		a5 = l1
		x = b
		a6 = c
		goto i
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ka
	if ka != 0 {
		N = l0
		a5 = l1
		x = b
		a6 = c
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	N = l0
	a5 = l1
	x = b
	a6 = c
	goto i
dP:
	uq = m.Env.PyObject_GetAttr(m, fi, kb)
	a = m.M
	I = uq
	goto dQ
dR:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ur = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	us = m.G21
	if ur == us {
		goto fi
	}
	A = 0
	cC = b + 48 | 4
	cD = -2147483646
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	ut = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ut
	uu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = uu
	uv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uv
	uw = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	if Y == 0 {
		goto dL
	}
	kh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kh {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = kh + 1
fj:
	ux = *(*int32)(unsafe.Add(a, uint32(b)+116))
	uy = m.Env.PyObject_Vectorcall(m, ux, cC, cD, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = uy
	if A == 0 {
		goto a3
	}
	ki = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ki {
		goto a3
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kj
	if kj != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	kk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kk {
		goto cA
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kl
	if kl != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cA:
	km = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < km {
		goto cB
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kn
	if kn != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cB:
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ko
	fo = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < kp {
		goto cC
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = kq
	if kq != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aQ != 0 {
		goto fk
	}
	r = ko
	p = w
	B = 304
	goto d
fi:
	aP = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	kd = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kd {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = kd + 1
fl:
	ke = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < ke {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = ke + 1
fm:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fk
	fm = 3
	fn = b + 48
	kf = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < kf {
		A = aP
		cC = fn
		cD = fm
		goto a2
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = kg
	if kg != 0 {
		A = aP
		cC = fn
		cD = fm
		goto a2
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
	A = aP
	cC = fn
	cD = fm
	goto a2
fk:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	kr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kr {
		ks = aQ
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kr + 1
	uz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ks = uz
fn:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ks
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[51])))
	kt = m.Env.PyObject_VectorcallMethod(m, uB, b+48, int32(-2147483647), fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kt
	cE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cE == fp {
		fq = kt
		goto fo
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ku {
		goto cD
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kv
	if kv != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cD:
	uC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fq = uC
fo:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fr
	kw = 310
	if fq == fr {
		r = fr
		p = w
		B = kw
		goto d
	}
	kx = Fn8045(m, l0, fq, b+124)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ky = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < ky {
		goto cE
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = kz
	if kz != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
cE:
	kA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kA
	if kx == 1 {
		goto fp
	}
	if kx != 0 {
		r = kA
		p = w
		B = kw
		goto d
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kB
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cG = kB
	ao = w
	goto aK
fp:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = e5
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e8
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jO
	uD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = uD
	uE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = uE
	uF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = uF
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cF == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	kC = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kC {
		goto a4
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kD
	if kD != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	P = b
	goto e
dM:
	uJ = m.Env.PyObject_SetAttr(m, ft, kE, cG)
	a = m.M
	kG = uJ
	goto dN
dO:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kI = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < kI {
		goto cF
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = kJ
	if kJ != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
cF:
	kK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kK
	if ao == kK {
		goto a5
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kL {
		goto a5
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kM
	if kM != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a5:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cH == 0 {
		goto a6
	}
	kN = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < kN {
		goto a6
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = kO
	if kO != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
a6:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kP
	cI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cI == kP {
		goto a7
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kQ {
		goto a7
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kR
	if kR != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto r
dJ:
	uO = m.G1
	uP = m.Env.Py_EnterRecursiveCall(m, uO+11065)
	a = m.M
	if uP != 0 {
		goto cG
	}
	k8 = m.T0[k7].(func(*base.Module, int32, int32, int32) int32)(m, aS, aR, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if k8 != 0 {
		Z = k8
		goto b0
	}
	uQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if uQ != 0 {
		goto cG
	}
	uR = m.G1
	uS = m.G19
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	m.Env.PyErr_SetString(m, uT, uR+43629)
	a = m.M
cG:
	Z = 0
	goto b0
dK:
	uV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = uV
	uW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = uW
	uX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = uX
	uY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = uY
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = uZ
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = u0
	lg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = lg
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fv
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = lg
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = u1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	P = b
	goto e
dH:
	u6 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	fw = u6
	goto dI
dE:
	vf = m.G1
	vg = m.Env.Py_EnterRecursiveCall(m, vf+11065)
	a = m.M
	if vg != 0 {
		goto cH
	}
	lJ = m.T0[lI].(func(*base.Module, int32, int32, int32) int32)(m, aq, lH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if lJ != 0 {
		ab = lJ
		goto bV
	}
	vh = m.Env.PyErr_Occurred(m)
	a = m.M
	if vh != 0 {
		goto cH
	}
	vi = m.G1
	vj = m.G19
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	m.Env.PyErr_SetString(m, vk, vi+43629)
	a = m.M
cH:
	ab = 0
	goto bV
dF:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	vm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = vm
	vn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = vn
	vo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = vo
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cT == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	lR = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lR {
		goto a8
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = lS
	if lS != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	P = b
	goto e
dz:
	mi = m.Env.PyErr_Occurred(m)
	a = m.M
	if mi == 0 {
		goto cI
	}
	vr = m.G16
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	vt = m.Env.PyErr_GivenExceptionMatches(m, mi, vs)
	a = m.M
	if vt != 0 {
		goto fq
	}
	ac = l1
	ax = 311
	goto as
cI:
	mj = Fn7832(m, fB)
	a = m.M
	if mj != 0 {
		n = mj
		goto bP
	}
	ac = l1
	ax = 311
	goto as
fq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cI
ao:
	vG = m.Env.PyErr_GivenExceptionMatches(m, k, n)
	a = m.M
	c5 = vG
	goto an
bQ:
	if mk&67108864 == 0 {
		goto ao
	}
	fG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= fG {
		goto fr
	}
	fM = 0
cJ:
	c5 = fM
	goto an
q:
	mq = bx
	goto dC
dA:
	fF = k
fs:
	if fF == 0 {
		goto ft
	}
	mp = *(*int32)(unsafe.Add(a, uint32(fF)+128))
	if mp != n {
		fF = mp
		goto fs
	}
	bx = ml
	goto q
dB:
	fD = fC + 16
	fE = mm + -1
fu:
	mn = *(*int32)(unsafe.Add(a, uint32(fD)))
	mo = base.B2i32(mn == n)
	if mn == n {
		bx = mo
		goto q
	}
	if fE != 0 {
		fD = fD + 4
		fE = fE + -1
		goto fu
	}
	bx = mo
	goto q
ft:
	vz = m.G18
	bx = base.B2i32(n == vz)
	goto q
fr:
	fH = n + 16
	mr = fG
fv:
	vA = *(*int32)(unsafe.Add(a, uint32(fH)))
	if k == vA {
		goto fw
	}
	ms = mr + -1
	if ms != 0 {
		fH = fH + 4
		mr = ms
		goto fv
	}
	fI = 0
fx:
	aU = *(*int32)(unsafe.Add(a, uint32(n+16+fI<<2)))
	vB = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	vC = *(*int32)(unsafe.Add(a, uint32(vB)+84))
	if -1 < vC {
		goto s
	}
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+87)))
	if vD&64 == 0 {
		goto s
	}
	c4 = 1
	if k == aU {
		by = c4
		goto t
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if fJ == 0 {
		goto fy
	}
	mt = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	if mt < 1 {
		goto s
	}
	fK = fJ + 16
	mu = mt
fz:
	vE = *(*int32)(unsafe.Add(a, uint32(fK)))
	if vE == aU {
		by = c4
		goto t
	}
	mv = mu + -1
	if mv == 0 {
		goto s
	}
	fK = fK + 4
	mu = mv
	goto fz
fw:
	fM = 1
	goto cJ
t:
	fM = by
	goto cJ
fA:
	by = 0
	goto t
s:
	mx = fI + 1
	if mx != fG {
		fI = mx
		goto fx
	}
	goto fA
fy:
	fL = k
fB:
	if fL == 0 {
		goto fC
	}
	mw = *(*int32)(unsafe.Add(a, uint32(fL)+128))
	if mw != aU {
		fL = mw
		goto fB
	}
	by = c4
	goto t
fC:
	vF = m.G18
	if aU == vF {
		by = c4
		goto t
	}
	goto s
dD:
	mG = m.G1
	Fn7816(m, mG+41692, 303, mG+1028)
	a = m.M
	Fn7817(m, l1, b+120, b+116, b+80)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	mH = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < mH {
		mI = fO
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = mH + 1
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	mI = vJ
fD:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = mI
	vK = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[53])))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	vL = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	mK = *(*int32)(unsafe.Add(a, uint32(vL)+72))
	if mK == 0 {
		goto fE
	}
	vM = m.T0[mK].(func(*base.Module, int32, int32) int32)(m, fP, mJ)
	a = m.M
	ar = vM
fF:
	mL = 312
	if ar != 0 {
		goto fG
	}
	av = mL
	aw = 0
k:
	na = 0
	nb = av
	nc = aw
fH:
	nd = na
	ne = nb
	nf = 0
	ng = nc
fI:
	bB = 0
	bC = nd
	nh = ne
	bD = nf
	bE = ng
fJ:
	aX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	if bE == aY {
		goto a9
	}
	ni = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ni {
		goto a9
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = nj
	if nj != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
a9:
	nk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nk
	if bD == nk {
		goto ba
	}
	nl = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < nl {
		goto ba
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = nm
	if nm != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ba:
	if bC == 0 {
		goto bb
	}
	nn = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < nn {
		goto bb
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = no
	if no != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bb:
	if bB == 0 {
		goto bc
	}
	np = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < np {
		goto bc
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = nq
	if nq != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bc:
	nr = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	T = *(*int32)(unsafe.Add(a, uint32(nr)))
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(nr))) = v0
	if T == 0 {
		goto fK
	}
	v1 = m.G5
	if T != v1 {
		goto fL
	}
fK:
	ns = 0
	if T == ns {
		goto bd
	}
	nt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < nt {
		goto bd
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = nu
	if nu != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bd:
	nx = 0
	aZ = nx
	bG = nx
	fV = ns
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fV
	Fn7817(m, aX, b+76, b+88, b+92)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ny = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < ny {
		goto cK
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = nz
	if nz != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
cK:
	nA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	db = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = fV
	if db == nA {
		goto be
	}
	nC = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < nC {
		goto be
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = nD
	if nD != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
be:
	if bG == 0 {
		goto bf
	}
	nE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < nE {
		goto bf
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = nF
	if nF != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bf:
	if aZ == 0 {
		goto bg
	}
	nG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < nG {
		goto bg
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = nH
	if nH != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bg:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dd == 0 {
		goto cL
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(dd)+20))
	if v2 == a0 {
		goto cL
	}
	v3 = m.Env.PyException_SetTraceback(m, dd, a0)
	a = m.M
cL:
	de = *(*int32)(unsafe.Add(a, uint32(aX)+88))
	*(*int32)(unsafe.Add(a, uint32(aX)+88)) = dd
	if de == 0 {
		goto bh
	}
	nI = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < nI {
		goto bh
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = nJ
	if nJ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bh:
	if dc == 0 {
		goto bi
	}
	nK = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < nK {
		goto bi
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = nL
	if nL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bi:
	if a0 == 0 {
		goto bj
	}
	nM = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < nM {
		goto bj
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = nN
	if nN != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bj:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bH
	ac = aX
	ax = nh
	goto as
fE:
	vN = m.Env.PyObject_GetAttr(m, fP, mJ)
	a = m.M
	ar = vN
	goto fF
fG:
	mM = 0
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[54])))
	mN = m.Env.PySequence_Contains(m, ar, vP)
	a = m.M
	if !(mM <= mN) {
		mO = 0
		bB = ar
		bC = mM
		nh = mL
		bD = mO
		bE = mO
		goto fJ
	}
	mP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mP {
		goto cM
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mQ
	if mQ != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cM:
	if mN != 1 {
		goto fN
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c8
	as = 313
	vQ = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[55])))
	S = Fn7813(m, vR)
	a = m.M
	if S == c8 {
		av = as
		aw = c8
		goto k
	}
	vS = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[56])))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	vT = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(vT)+72))
	if mS == 0 {
		goto fO
	}
	vU = m.T0[mS].(func(*base.Module, int32, int32) int32)(m, fQ, mR)
	a = m.M
	at = vU
fP:
	if at == 0 {
		na = S
		nb = as
		nc = c8
		goto fH
	}
	vW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	vX = m.G21
	if vW == vX {
		goto fQ
	}
	mX = b + 52
	aW = S
	mY = -2147483648
	da = 0
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	mZ = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vY
	au = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[58])))
	if au == 0 {
		nd = aW
		ne = as
		nf = at
		ng = da
		goto fI
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < m0 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = m0 + 1
fS:
	bz = m.Env.PyObject_Vectorcall(m, aW, mX, mY, au)
	a = m.M
	Fn7793(m, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	m1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < m1 {
		goto cN
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = m2
	if m2 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cN:
	m3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < m3 {
		goto cO
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = m4
	if m4 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cO:
	m5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < m5 {
		goto cP
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = m6
	if m6 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cP:
	bA = 0
	if bz == bA {
		av = as
		aw = bA
		goto k
	}
	m7 = 0
	Fn7866(m, bz, m7, m7)
	a = m.M
	m8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < m8 {
		av = as
		aw = bA
		goto k
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = m9
	if m9 != 0 {
		av = as
		aw = bA
		goto k
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	av = as
	aw = bA
	goto k
fN:
	fS = 0
	vZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn7866(m, vZ, fS, fS)
	a = m.M
	av = 314
	aw = fS
	goto k
fO:
	vV = m.Env.PyObject_GetAttr(m, fQ, mR)
	a = m.M
	at = vV
	goto fP
fQ:
	c9 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c9
	fR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	mT = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < mT {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = mT + 1
fT:
	mU = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < mU {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = mU + 1
fU:
	mV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mV {
		goto cQ
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = mW
	if mW != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
cQ:
	mX = b + 48
	aW = fR
	mY = 1
	da = c9
	goto fR
fL:
	fT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	nv = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < nv {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = nv + 1
fV:
	bF = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if bF != 0 {
		goto fW
	}
	fU = 0
cR:
	aZ = fU
	bG = fT
	fV = T
	goto fM
fW:
	nw = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < nw {
		fU = bF
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = nw + 1
	fU = bF
	goto cR
dw:
	v9 = m.G1
	wa = m.Env.Py_EnterRecursiveCall(m, v9+11065)
	a = m.M
	if wa != 0 {
		goto cS
	}
	n5 = m.T0[n4].(func(*base.Module, int32, int32, int32) int32)(m, a2, a1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if n5 != 0 {
		ay = n5
		goto bK
	}
	wb = m.Env.PyErr_Occurred(m)
	a = m.M
	if wb != 0 {
		goto cS
	}
	wc = m.G1
	wd = m.G19
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	m.Env.PyErr_SetString(m, we, wc+43629)
	a = m.M
cS:
	ay = 0
	goto bK
dx:
	wg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = wg
	wh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = wh
	wi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = wi
	wj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = wj
	oe = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = oe
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fX
	wk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = wk
	wl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = wl
	wm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = wm
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = oe
	wn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = wn
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	P = b
	goto e
du:
	ws = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	fY = ws
	goto dv
dr:
	wD = m.G1
	wE = m.Env.Py_EnterRecursiveCall(m, wD+11065)
	a = m.M
	if wE != 0 {
		goto cT
	}
	oH = m.T0[oG].(func(*base.Module, int32, int32, int32) int32)(m, F, oF, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if oH != 0 {
		ae = oH
		goto bE
	}
	wF = m.Env.PyErr_Occurred(m)
	a = m.M
	if wF != 0 {
		goto cT
	}
	wG = m.G1
	wH = m.G19
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	m.Env.PyErr_SetString(m, wI, wG+43629)
	a = m.M
cT:
	ae = 0
	goto bE
ds:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	wK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = wK
	wL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = wL
	wM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = wM
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dp == 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	oP = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < oP {
		goto bk
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = oQ
	if oQ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	P = b
	goto e
dq:
	pe = m.Env.PyErr_Occurred(m)
	a = m.M
	if pe == 0 {
		goto cU
	}
	wP = m.G16
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	wR = m.Env.PyErr_GivenExceptionMatches(m, pe, wQ)
	a = m.M
	if wR != 0 {
		goto fX
	}
	ah = C
	aD = 297
	goto x
cU:
	pf = Fn7832(m, f3)
	a = m.M
	if pf != 0 {
		o = pf
		goto L
	}
	ah = C
	aD = 297
	goto x
fX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cU
dm:
	wV = m.Env.PyObject_GetAttr(m, f4, pg)
	a = m.M
	dz = wV
	goto dn
do:
	dA = *(*int32)(unsafe.Add(a, uint32(x)+124))
	*(*int32)(unsafe.Add(a, uint32(x)+124)) = dz
	if dA == 0 {
		aG = N
		be = x
		goto h
	}
	pi = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < pi {
		aG = N
		be = x
		goto h
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = pj
	if pj != 0 {
		aG = N
		be = x
		goto h
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
	aG = N
	be = x
	goto h
N:
	w8 = m.Env.PyErr_GivenExceptionMatches(m, l, o)
	a = m.M
	dC = w8
	goto M
by:
	if pk&67108864 == 0 {
		goto N
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= f9 {
		goto fY
	}
	gf = 0
cV:
	dC = gf
	goto M
l:
	pq = bN
	goto dk
di:
	f8 = l
fZ:
	if f8 == 0 {
		goto f0
	}
	pp = *(*int32)(unsafe.Add(a, uint32(f8)+128))
	if pp != o {
		f8 = pp
		goto fZ
	}
	bN = pl
	goto l
dj:
	f6 = f5 + 16
	f7 = pm + -1
f1:
	pn = *(*int32)(unsafe.Add(a, uint32(f6)))
	po = base.B2i32(pn == o)
	if pn == o {
		bN = po
		goto l
	}
	if f7 != 0 {
		f6 = f6 + 4
		f7 = f7 + -1
		goto f1
	}
	bN = po
	goto l
f0:
	w1 = m.G18
	bN = base.B2i32(o == w1)
	goto l
fY:
	ga = o + 16
	pr = f9
f2:
	w2 = *(*int32)(unsafe.Add(a, uint32(ga)))
	if l == w2 {
		goto f3
	}
	ps = pr + -1
	if ps != 0 {
		ga = ga + 4
		pr = ps
		goto f2
	}
	gb = 0
f4:
	a7 = *(*int32)(unsafe.Add(a, uint32(o+16+gb<<2)))
	w3 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)+84))
	if -1 < w4 {
		goto u
	}
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+87)))
	if w5&64 == 0 {
		goto u
	}
	dB = 1
	if l == a7 {
		bO = dB
		goto v
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if gc == 0 {
		goto f5
	}
	pt = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	if pt < 1 {
		goto u
	}
	gd = gc + 16
	pu = pt
f6:
	w6 = *(*int32)(unsafe.Add(a, uint32(gd)))
	if w6 == a7 {
		bO = dB
		goto v
	}
	pv = pu + -1
	if pv == 0 {
		goto u
	}
	gd = gd + 4
	pu = pv
	goto f6
f3:
	gf = 1
	goto cV
v:
	gf = bO
	goto cV
f7:
	bO = 0
	goto v
u:
	px = gb + 1
	if px != f9 {
		gb = px
		goto f4
	}
	goto f7
f5:
	ge = l
f8:
	if ge == 0 {
		goto f9
	}
	pw = *(*int32)(unsafe.Add(a, uint32(ge)+128))
	if pw != a7 {
		ge = pw
		goto f8
	}
	bO = dB
	goto v
f9:
	w7 = m.G18
	if a7 == w7 {
		bO = dB
		goto v
	}
	goto u
dl:
	pG = m.G1
	Fn7816(m, pG+41692, 288, pG+1028)
	a = m.M
	Fn7817(m, C, d+116, d+120, d+100)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(d)+120))
	pH = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < pH {
		pI = gh
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = pH + 1
	xb = *(*int32)(unsafe.Add(a, uint32(d)+120))
	pI = xb
ga:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = pI
	xc = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[53])))
	gi = *(*int32)(unsafe.Add(a, uint32(L)+44))
	xd = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	pK = *(*int32)(unsafe.Add(a, uint32(xd)+72))
	if pK == 0 {
		goto gb
	}
	xe = m.T0[pK].(func(*base.Module, int32, int32) int32)(m, gi, pJ)
	a = m.M
	aA = xe
gc:
	pL = 298
	if aA != 0 {
		goto gd
	}
	bT = 0
	bU = pL
D:
	gn = 0
	gp = bT
	gq = bU
cW:
	bV = gn
	bW = gp
	qb = gq
	bX = 0
ge:
	a9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ba
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = ba
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ba
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = ba
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ba
	if bX == ba {
		goto bl
	}
	qc = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < qc {
		goto bl
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = qd
	if qd != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bl:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if dH == 0 {
		goto bm
	}
	qe = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < qe {
		goto bm
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = qf
	if qf != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bm:
	qg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = qg
	if bW == qg {
		goto bn
	}
	qh = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < qh {
		goto bn
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = qi
	if qi != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bn:
	if bV == 0 {
		goto bo
	}
	qj = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < qj {
		goto bo
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = qk
	if qk != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bo:
	ql = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	V = *(*int32)(unsafe.Add(a, uint32(ql)))
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(ql))) = gr
	if V == gr {
		goto gf
	}
	xs = m.G5
	if V != xs {
		goto gg
	}
gf:
	if V == 0 {
		goto bp
	}
	qm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < qm {
		goto bp
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = qn
	if qn != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bp:
	qq = 0
	bb = qq
	bc = qq
	qr = gr
gh:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bc
	Fn7817(m, a9, d+96, d+84, d+88)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(L)+20))
	qs = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < qs {
		goto cX
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = qt
	if qt != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
cX:
	qu = 0
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = qu
	qv = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	dI = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qr
	if dI == qu {
		goto bq
	}
	qw = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < qw {
		goto bq
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = qx
	if qx != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
bq:
	if bc == 0 {
		goto br
	}
	qy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < qy {
		goto br
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = qz
	if qz != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
br:
	if bb == 0 {
		goto bs
	}
	qA = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < qA {
		goto bs
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = qB
	if qB != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bs:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+88))
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+96))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if dK == 0 {
		goto cY
	}
	xt = *(*int32)(unsafe.Add(a, uint32(dK)+20))
	if xt == bd {
		goto cY
	}
	xu = m.Env.PyException_SetTraceback(m, dK, bd)
	a = m.M
cY:
	dL = *(*int32)(unsafe.Add(a, uint32(a9)+88))
	*(*int32)(unsafe.Add(a, uint32(a9)+88)) = dK
	if dL == 0 {
		goto bt
	}
	qC = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < qC {
		goto bt
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = qD
	if qD != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
bt:
	if dJ == 0 {
		goto bu
	}
	qE = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < qE {
		goto bu
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = qF
	if qF != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
bu:
	if bd == 0 {
		goto bv
	}
	qG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < qG {
		goto bv
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = qH
	if qH != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bv:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bZ
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bZ
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = bZ
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bZ
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bZ
	ah = a9
	aD = qb
	goto x
gb:
	xf = m.Env.PyObject_GetAttr(m, gi, pJ)
	a = m.M
	aA = xf
	goto gc
cZ:
	gn = pQ
	gp = 0
	gq = bP
	goto cW
gd:
	pM = 0
	xg = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[54])))
	pN = m.Env.PySequence_Contains(m, aA, xh)
	a = m.M
	if pN < pM {
		gn = aA
		gp = pM
		gq = pL
		goto cW
	}
	pO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < pO {
		goto c0
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = pP
	if pP != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c0:
	if pN != 1 {
		goto gi
	}
	xi = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[55])))
	U = Fn7813(m, xj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = U
	pQ = 0
	bP = 299
	if U == pQ {
		goto cZ
	}
	xk = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[56])))
	gj = *(*int32)(unsafe.Add(a, uint32(L)+20))
	xl = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	pS = *(*int32)(unsafe.Add(a, uint32(xl)+72))
	if pS == 0 {
		goto gj
	}
	xm = m.T0[pS].(func(*base.Module, int32, int32) int32)(m, gj, pR)
	a = m.M
	aB = xm
gk:
	if aB == 0 {
		goto cZ
	}
	xo = *(*int32)(unsafe.Add(a, uint32(U)+4))
	xp = m.G21
	if xo == xp {
		goto gl
	}
	bQ = U
	dG = 0
	pX = -2147483648
	pY = d + 52
gm:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dG
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aB
	pZ = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = xq
	aC = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[58])))
	if aC == 0 {
		p7 = aB
		p8 = dG
		goto gn
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < p0 {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = p0 + 1
gp:
	bR = m.Env.PyObject_Vectorcall(m, bQ, pY, pX, aC)
	a = m.M
	Fn7793(m, dG)
	a = m.M
	p1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < p1 {
		goto c1
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = p2
	if p2 != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
c1:
	p3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < p3 {
		goto c2
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = p4
	if p4 != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
c2:
	p5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < p5 {
		goto c3
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = p6
	if p6 != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
c3:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = gl
	if bR != 0 {
		goto gq
	}
	p7 = gl
	p8 = gl
gn:
	bV = 0
	bW = p7
	qb = bP
	bX = p8
	goto ge
gi:
	gm = 0
	xr = *(*int32)(unsafe.Add(a, uint32(L)+20))
	Fn7866(m, xr, gm, gm)
	a = m.M
	bT = gm
	bU = 300
	goto D
gj:
	xn = m.Env.PyObject_GetAttr(m, gj, pR)
	a = m.M
	aB = xn
	goto gk
gl:
	dF = *(*int32)(unsafe.Add(a, uint32(U)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(U)+12))
	pT = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < pT {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = pT + 1
gr:
	pU = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < pU {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = pU + 1
gs:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = dF
	pV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < pV {
		goto c4
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = pW
	if pW != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
c4:
	bQ = dF
	dG = gk
	pX = 1
	pY = d + 48
	goto gm
gq:
	bS = 0
	Fn7866(m, bR, bS, bS)
	a = m.M
	p9 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < p9 {
		bT = bS
		bU = bP
		goto D
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = qa
	if qa != 0 {
		bT = bS
		bU = bP
		goto D
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	bT = bS
	bU = bP
	goto D
gg:
	gs = *(*int32)(unsafe.Add(a, uint32(V)+4))
	qo = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < qo {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = qo + 1
gt:
	bY = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if bY != 0 {
		goto gu
	}
	gt = 0
c5:
	bb = gt
	bc = gs
	qr = V
	goto gh
gu:
	qp = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < qp {
		gt = bY
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = qp + 1
	gt = bY
	goto c5
dg:
	qV = 104833
	goto dh
}
func Fn12012(m *base.Module, l0 int32) int32 {
	a := m.M
	var oY, c, oZ, ff, o0, o1, o2, fg, fh, c7, c8, fi, fj, fk, fl, fm int32
	var fn, dU, o3, o4, o5, o6, dV, fo, dW, fp, o7, fq, dX, o8, dY, o9 int32
	var fr, dZ, fs, ft, d0, fu, fv, d1, C, bW, fw, fx, d2, pa, pb, bs int32
	var c9, aT, pc, pd, fy, fz, pe, fA, fB, d3, bX, pf, pg, d4, da, d5 int32
	var d6, db, dc, d7, d8, dd, d9, ph, pi, fC, fD, de, pj, df, fE, fF int32
	var pk, fG, fH, ea, dg, fI, fJ, fK, eb, ec, fL, fM, fN, fO, fP, ed int32
	var bt, pl, pm, pn, fQ, bu, po, fR, pp, fS, pq, fT, pr, fU, ps, fV int32
	var pt, pu, fW, bY, fX, fY, fZ, f0, pv, pw, f1, px, py, ee, pz, f2 int32
	var pA, pB, pC, ef, pD, pE, pF, pG, eg, pH, pI, f3, pJ, pK, pL, pM int32
	var pN, pO, pP, z, pQ, bZ, pR, pS, bv, f4, pT, pU, pV, f5, f6, b0 int32
	var pW, pX, bw, f7, pY, pZ, p0, f8, f9, b1, p1, p2, bx, ga, p3, p4 int32
	var p5, gb, gc, b2, p6, p7, by, gd, p8, p9, qa, ge, gf, b3, qb, qc int32
	var bz, gg, qd, qe, qf, gh, gi, b4, qg, qh, bA, gj, qi, qj, qk, gk int32
	var gl, b5, ql, qm, bB, gm, qn, qo, qp, gn, gp, b6, qq, qr, bC, gq int32
	var qs, qt, qu, gr, gs, bD, qv, qw, bE, gt, qx, qy, qz, gu, gv, dh int32
	var qA, qB, qC, qD, O, gw, gx, di, gy, bF, gz, qE, qF, qG, gA, gB int32
	var bG, gC, qH, qI, qJ, gD, gE, gF, gG, eh, qK, qL, gH, qM, aU, gI int32
	var qN, gJ, bH, gK, qO, qP, qQ, gL, gM, gN, gO, qR, qS, bI, gP, gQ int32
	var qT, qU, qV, gR, gS, gT, b7, qW, qX, qY, qZ, aV, q0, gU, q1, q2 int32
	var q3, gV, gW, gX, b8, q4, q5, q6, q7, aW, q8, gY, q9, ra, rb, gZ int32
	var g0, rc, g1, rd, re, g2, rf, rg, rh, ri, aX, g3, g4, rj, rk, rl int32
	var g5, g6, g7, b9, rm, rn, ro, rp, aY, rq, g8, rr, rs, rt, g9, ha int32
	var ei, dj, ru, hb, rv, rw, r, A, dk, rx, ry, bJ, hc, ca, rz, rA int32
	var rB, rC, aZ, rD, rE, a0, hd, he, hf, hg, rF, rG, rH, hh, rI, rJ int32
	var hi, hj, hk, hl, ej, hm, cb, rK, rL, rM, rN, Z, rO, rP, rQ, rR int32
	var hn, rS, rT, ho, hp, hq, hr, ek, hs, cc, rU, rV, rW, rX, T, rY int32
	var rZ, r0, r1, r2, ht, r3, r4, hu, hv, hw, hx, hy, r5, r6, r7, aa int32
	var r8, hz, hA, hB, hC, r9, sa, sb, hD, hE, hF, hG, sc, sd, ab, dl int32
	var el, se, sf, ac, sg, hH, sh, hI, si, sj, a1, hJ, hK, hL, hM, hN int32
	var em, hO, hP, y, cd, hQ, hR, hS, hT, hU, D, hV, hW, hX, hY, P int32
	var dm, en, hZ, sk, sl, j, eo, h0, sm, sn, h1, h2, h3, h4, h5, h6 int32
	var h7, h8, ep, U, h9, eq, ce, so, sp, sq, sr, bK, ss, ia, st, su int32
	var a2, ib, ic, sv, sw, sx, id, sy, sz, ie, ig, ih, ii, er, ij, cf int32
	var sA, sB, sC, sD, V, sE, sF, sG, sH, sI, ik, sJ, sK, il, im, in int32
	var io, es, ip, cg, sL, sM, sN, sO, ad, sP, sQ, sR, sS, iq, sT, sU int32
	var ir, is, it, iu, et, iv, ch, sV, sW, sX, sY, ae, sZ, s0, s1, s2 int32
	var iw, s3, s4, ix, iy, iz, iA, eu, iB, ci, s5, s6, s7, s8, W, s9 int32
	var ta, tb, tc, td, iC, te, tf, iD, iE, iF, iG, ev, ew, cj, tg, th int32
	var ti, tj, a3, tk, a4, iH, iI, tl, tm, tn, iJ, to, tp, iK, iL, iM int32
	var iN, ck, Q, iO, iP, tq, tr, ts, iQ, iR, tt, tu, tv, cl, tw, tx int32
	var ty, tz, af, tA, cm, a5, iS, iT, iU, tB, tC, tD, iV, tE, tF, iW int32
	var iX, iY, iZ, tG, tH, ag, tI, i0, i1, i2, i3, tJ, tK, tL, i4, i5 int32
	var i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, tM, tN, bL, jh, ji int32
	var x, jj, jk, jl, q, cn, jm, jn, s, jo, jp, jq, jr, js, jt, ex int32
	var co, ey, ju, tO, tP, i, jv, jw, tQ, tR, jx, jy, jz, t, jA, cp int32
	var tS, tT, tU, tV, ah, tW, tX, tY, tZ, jB, t0, t1, jC, jD, jE, jF int32
	var jG, t2, t3, ai, t4, jH, t5, jI, t6, t7, a6, jJ, jK, jL, cq, t8 int32
	var t9, ua, ub, a7, uc, ud, a8, jM, jN, jO, jP, ue, uf, ug, jQ, uh int32
	var ui, jR, jS, jT, jU, jV, cr, uj, uk, ul, um, aj, un, uo, up, uq int32
	var jW, ur, us, jX, jY, jZ, j0, j1, ut, uu, ak, uv, j2, uw, j3, ux int32
	var uy, a9, j4, j5, j6, cs, uz, uA, uB, uC, ba, j7, uD, uE, bb, j8 int32
	var j9, ka, kb, uF, uG, uH, kc, uI, uJ, kd, ke, kf, kg, uK, uL, al int32
	var ct, cu, cv, cw, cx, cy, uM, kh, ki, kj, kk, uN, uO, uP, kl, km int32
	var kn, ko, kp, kq, kr, ks, kt, cz, uQ, uR, uS, uT, am, uU, uV, ez int32
	var ku, kv, kw, uW, uX, uY, kx, ky, dn, uZ, kz, u0, u1, b, u2, u3 int32
	var kA, kB, kC, u4, u5, kD, kE, kF, cA, u6, u7, u8, u9, X, va, vb int32
	var eA, kG, vc, vd, ve, kH, vf, vg, kI, kJ, kK, kL, kM, cB, vh, vi int32
	var vj, vk, an, vl, vm, vn, vo, kN, vp, vq, kO, kP, kQ, kR, kS, cC int32
	var vr, vs, vt, vu, ao, vv, vw, vx, vy, kT, vz, vA, kU, kV, kW, kX int32
	var Y, kY, kZ, vB, vC, vD, vE, k0, cD, vF, vG, vH, vI, R, k1, vJ int32
	var vK, eB, k2, cE, vL, vM, vN, k3, vO, vP, k4, k5, k6, k7, eC, k8 int32
	var cF, vQ, vR, vS, vT, ap, vU, vV, vW, vX, k9, vY, vZ, la, lb, lc int32
	var ld, eD, eE, cG, v0, v1, v2, v3, bM, v4, le, v5, v6, bc, lf, lg int32
	var v7, v8, v9, lh, wa, wb, li, lj, lk, ll, eF, eG, cH, wc, wd, we int32
	var wf, bN, wg, lm, wh, wi, bd, ln, lo, wj, wk, wl, lp, wm, wn, lq int32
	var lr, ls, lt, eH, eI, cI, wo, wp, wq, wr, bO, ws, lu, wt, wu, be int32
	var lv, lw, wv, ww, wx, lx, wy, wz, ly, lz, lA, lB, eJ, eK, cJ, wA int32
	var wB, wC, wD, bP, wE, lC, wF, wG, bf, lD, lE, wH, wI, wJ, lF, wK int32
	var wL, lG, lH, lI, lJ, eL, eM, cK, wM, wN, wO, wP, bQ, wQ, lK, wR int32
	var wS, bg, lL, lM, wT, wU, wV, lN, wW, wX, lO, lP, lQ, lR, eN, lS int32
	var cL, wY, wZ, w0, w1, aq, w2, w3, w4, w5, lT, w6, w7, lU, lV, lW int32
	var lX, eO, lY, cM, w8, w9, xa, xb, ar, xc, xd, xe, xf, lZ, xg, xh int32
	var l1, l2, l3, l4, eP, l5, cN, xi, xj, xk, xl, as, xm, xn, xo, xp int32
	var l6, xq, xr, l7, l8, l9, ma, eQ, mb, cO, xs, xt, xu, xv, at, xw int32
	var xx, xy, xz, mc, xA, xB, md, me, mf, mg, eR, mh, cP, xC, xD, xE int32
	var xF, au, xG, xH, xI, xJ, mi, xK, xL, mj, mk, ml, mm, eS, mn, cQ int32
	var xM, xN, xO, xP, av, xQ, xR, xS, xT, mo, xU, xV, mp, mq, mr, ms int32
	var eT, mt, cR, xW, xX, xY, xZ, aw, x0, x1, x2, x3, mu, x4, x5, mv int32
	var mw, mx, my, eU, mz, cS, x6, x7, x8, x9, ax, ya, yb, yc, yd, mA int32
	var ye, yf, mB, mC, mD, mE, eV, mF, cT, yg, yh, yi, yj, ay, yk, yl int32
	var ym, yn, mG, yo, yp, mH, mI, mJ, mK, eW, mL, cU, yq, yr, ys, yt int32
	var az, yu, yv, yw, yx, mM, yy, yz, mN, mO, mP, mQ, eX, mR, cV, yA int32
	var yB, yC, yD, aA, yE, yF, yG, yH, mS, yI, yJ, mT, mU, mV, mW, eY int32
	var mX, cW, yK, yL, yM, yN, aB, yO, yP, yQ, yR, mY, yS, yT, mZ, m0 int32
	var m1, m2, eZ, m3, cX, yU, yV, yW, yX, aC, yY, yZ, y0, y1, m4, y2 int32
	var y3, m5, m6, m7, m8, e0, m9, cY, y4, y5, y6, y7, aD, y8, y9, za int32
	var zb, na, zc, zd, nb, nc, nd, ne, e1, nf, cZ, ze, zf, zg, zh, aE int32
	var zi, zj, zk, zl, ng, zm, zn, nh, ni, nj, nk, e2, nl, c0, zo, zp int32
	var zq, zr, aF, zs, zt, zu, zv, nm, zw, zx, nn, no, np, nq, zy, zz int32
	var nr, zA, zB, ns, bh, zC, zD, zE, nt, zF, zG, nu, nv, nw, nx, e3 int32
	var e4, c1, zH, zI, zJ, zK, bR, zL, ny, zM, zN, bi, nz, nA, zO, zP int32
	var zQ, nB, zR, zS, nC, nD, nE, nF, nG, zT, zU, nH, zV, bj, zW, nI int32
	var nJ, zX, zY, zZ, nK, nL, nM, nN, N, nO, do, nP, z0, z1, z2, nQ int32
	var nR, z3, z4, z5, nS, nT, z6, z7, z8, nU, nV, z9, Aa, Ab, nW, nX int32
	var f, g, h, nY, e5, e6, e7, nZ, n0, n1, n2, aG, aH, aI, n3, n4 int32
	var n5, n6, n7, dp, dq, dr, n8, n9, oa, ob, aJ, aK, aL, bk, bl, oc int32
	var od, oe, ds, dt, du, dv, e8, e9, fa, dw, of, og, oh, oi, oj, ok int32
	var bS, bT, bU, bV, ol, om, on, oo, op, oq, aM, aN, aO, aP, aQ, aR int32
	var aS, or, u, v, w, os, ot, ou, ov, ow, dx, dy, dz, dA, dB, dC int32
	var ox, dD, dE, dF, dG, dH, dI, dJ, dK, E, B, F, G, H, I, J int32
	var K, L, oy, oz, dL, dM, dN, dO, dP, dQ, dR, dS, oA, oB, c2, c3 int32
	var c4, c5, c6, bm, bn, oC, oD, oE, oF, k, l, n, o, p, oG, oH int32
	var bo, bp, bq, br, oI, oJ, oK, oL, oM, oN, oO, Ac, Ad, Ae, fb, fc int32
	var oP, oQ, oR, oS, S, d, e, Af, oT, Ag, Ah, fd, oU, dT, Ai, oV int32
	var oW, Aj, Ak, Al, Am, An, Ao, oX, fe int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o7, q0, q8, rq, rD, rE, rO, rY, rZ, r8, ss, sE, sF, sP, sZ, s9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ta, tk, tA, tI, tW, uc, ud, un, uD, uE, uM, uU, va, vl, vv, vJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vU, v4, wg, ws, wE, wQ, w2, xc, xm, xw, xG, xQ, x0, ya, yk, yu
	_, _, _, _, _, _, _, _ = yE, yO, yY, y8, zi, zs, zL, zW
	oY = m.G0
	c = oY - 256
	m.G0 = c
	oZ = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[59])))
	if ff == 0 {
		goto bH
	}
	if ff != l0 {
		goto bI
	}
	fe = 0
B:
	m.G0 = c + 256
	return fe
bH:
	fg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fg {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fg + 1
bJ:
	fh = m.G1
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[59]))) = l0
	c7 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[60]))) = c7
	c8 = 0
	if c7 == c8 {
		S = c8
		goto g
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < fi {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = fi + 1
bK:
	fj = m.G1
	fk = m.Env.PyImport_AddModuleRef(m, fj+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[61]))) = fk
	if fk == 0 {
		S = c8
		goto g
	}
	fl = m.G1
	fm = m.Env.PyImport_AddModuleRef(m, fl+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[62]))) = fm
	if fm == 0 {
		S = c8
		goto g
	}
	fn = 0
	dU = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[59])))
	o4 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[61])))
	o5 = m.Env.PyObject_SetAttrString(m, o3, dU+84169, o4)
	a = m.M
	if o5 < fn {
		S = fn
		goto g
	}
	o6 = m.G7
	dV = *(*int32)(unsafe.Add(a, uint32(o6)))
	if dV&-65536 == 51314688 {
		goto bL
	}
	fo = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(dV) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(dV)>>(uint(fo)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	dW = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dW + 46161
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dW + 46433
	fp = c + 48
	o7 = m.Env.PyOS_snprintf(m, fp, int32(200), dW+68343, c+fo)
	a = m.M
	fq = 1
	dX = 0
	o8 = m.Env.PyErr_WarnEx(m, dX, fp, fq)
	a = m.M
	if o8 < dX {
		d = fq
		e = dX
		goto a
	}
bL:
	dY = 0
	o9 = m.G1
	fr = m.Env.PyTuple_New(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[63]))) = fr
	if fr == dY {
		S = dY
		goto g
	}
	dZ = 0
	fs = m.G1
	ft = m.Env.PyBytes_FromStringAndSize(m, fs+104833, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[64]))) = ft
	if ft == dZ {
		S = dZ
		goto g
	}
	d0 = 0
	fu = m.G1
	fv = m.Env.PyUnicode_FromStringAndSize(m, fu+104833, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[65]))) = fv
	if fv == d0 {
		S = d0
		goto g
	}
	d1 = 0
	C = m.Env.PyBytes_FromStringAndSize(m, d1, int32(7160))
	a = m.M
	if C == d1 {
		d = 1
		e = d1
		goto a
	}
	bW = C + 16
	fw = 0
	fx = fw
	d2 = fw
bM:
	pa = m.G1
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(pa+659312+d2))))
	bs = fx
	c9 = pb | 65280
	aT = d2 + 1
bN:
	if c9&1 == 0 {
		goto bO
	}
	pc = m.G1
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(pc+659312+aT))))
	*(*uint8)(unsafe.Add(a, uint32(bW+bs))) = uint8(pd)
	fy = 1
	db = bs + fy
	dc = aT + fy
bP:
	if 7160 <= uint32(db) {
		goto bQ
	}
	if c9&512 == 0 {
		fx = db
		d2 = dc
		goto bM
	}
	bs = db
	c9 = int32(uint32(c9) >> 1)
	aT = dc
	goto bN
bI:
	o0 = m.G1
	o1 = m.G6
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	m.Env.PyErr_SetString(m, o2, o0+102514)
	a = m.M
	fe = -1
	goto B
h:
	An = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[59])))
	if Ao != 0 {
		goto bR
	}
	oX = -1
bS:
	fe = oX
	goto B
a:
	Af = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[59])))
	if oT == 0 {
		goto bT
	}
	Ag = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[60])))
	if e^1|base.B2i32(Ah == 0) != 0 {
		dT = oT
		goto bU
	}
	fd = m.G1
	Fn12032(m, fd+46156, d, fd+2742)
	a = m.M
	oU = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[59])))
	if oU == 0 {
		goto h
	}
	dT = oU
bU:
	Ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[59]))) = 0
	oV = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < oV {
		goto h
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = oW
	if oW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	goto h
g:
	d = 1
	e = S
	goto a
bQ:
	if dc != 4321 {
		goto bV
	}
	d7 = 0
	d8 = d7
	dd = d7
	d9 = d7
bW:
	ph = m.G1
	pi = int32(*(*uint16)(unsafe.Add(a, uint32(ph+658160+dd))))
	fC = pi & 4095
	fD = 0
	de = m.Env.PyUnicode_DecodeUTF8(m, bW+d8, fC, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = de
	if de == fD {
		df = de
		goto C
	}
	if uint32(d9) < 29 {
		df = de
		goto C
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	pj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	df = pj
C:
	if df != 0 {
		goto bX
	}
	fE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fE {
		goto D
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fF
	if fF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	S = 0
	goto g
bO:
	fz = aT + 2
	pe = m.G1
	fA = pe + 659312 + aT
	fB = int32(*(*int8)(unsafe.Add(a, uint32(fA))))
	d3 = fB & 255
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(fA+1))))
	if fB <= -1 {
		goto bY
	}
	d4 = fz
	da = bX
	d5 = d3
E:
	d6 = da + 3
	if d6 == 0 {
		goto bZ
	}
	base.MemoryCopy(m, bW+bs, bW+(bs-(d5+da))+-3, d6)
bZ:
	db = d6 + bs
	dc = d4
	goto bP
bY:
	if !(base.I32_extend8_s(bX) < 0) {
		d4 = fz
		da = bX & 31
		d5 = bX<<2&384 + d3
		goto E
	}
	pf = m.G1
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(pf+659312+aT+2))))
	d4 = aT + 3
	da = pg
	d5 = bX<<7&16256 + d3
	goto E
F:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = oR
	e = oS
	goto a
bV:
	Ac = m.G1
	Ad = m.G6
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	m.Env.PyErr_SetString(m, Ae, Ac+67512)
	a = m.M
	fb = 0
	fc = 1
	oP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < oP {
		d = fc
		e = fb
		goto a
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = oQ
	if oQ != 0 {
		d = fc
		e = fb
		goto a
	}
	oR = fc
	oS = fb
	goto F
b0:
	ea = fG
	dg = -172
b1:
	fI = m.G1
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(fI+659136+dg+172))))
	fK = m.Env.PyBytes_FromStringAndSize(m, bW+ea, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fI+981236+dg+1464))) = fK
	if fK != 0 {
		goto b2
	}
	eb = 0
	ec = 1
	fL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fL {
		d = ec
		e = eb
		goto a
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fM
	if fM == 0 {
		oR = ec
		oS = eb
		goto F
	}
	d = ec
	e = eb
	goto a
bX:
	pk = m.G1
	*(*int32)(unsafe.Add(a, uint32(pk+981236+dd+320))) = df
	fG = d8 + fC
	fH = d9 + 1
	if fH != 243 {
		d8 = fG
		dd = dd + 4
		d9 = fH
		goto bW
	}
	goto b0
b3:
	fO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fO {
		goto G
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fP
	if fP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	ed = 320
b4:
	bt = 0
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl+981236+ed)))
	pn = m.Env.PyObject_Hash(m, pm)
	a = m.M
	if pn == -1 {
		S = bt
		goto g
	}
	fQ = ed + 4
	if fQ != 1464 {
		ed = fQ
		goto b4
	}
	bu = 1
	po = m.G1
	fR = m.Env.PyLong_FromLong(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[66]))) = fR
	if fR == 0 {
		d = bu
		e = bt
		goto a
	}
	pp = m.G1
	fS = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[67]))) = fS
	if fS == 0 {
		d = bu
		e = bt
		goto a
	}
	pq = m.G1
	fT = m.Env.PyLong_FromLong(m, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[68]))) = fT
	if fT == 0 {
		d = bu
		e = bt
		goto a
	}
	pr = m.G1
	fU = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[69]))) = fU
	if fU == 0 {
		d = bu
		e = bt
		goto a
	}
	ps = m.G1
	fV = m.Env.PyLong_FromLong(m, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[70]))) = fV
	if fV == 0 {
		d = bu
		e = bt
		goto a
	}
	pt = m.Env.PyErr_Occurred(m)
	a = m.M
	if pt != 0 {
		goto e
	}
	pu = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = pu
	fW = 1
	bY = m.Env.PyTuple_Pack(m, fW, c)
	a = m.M
	if bY == 0 {
		goto b5
	}
	fX = m.G1
	fY = Fn12013(m, 0, fX+862752, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[71]))) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fZ {
		f1 = fY
		goto b6
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = f0
	if f0 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
b7:
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[71])))
	f1 = pw
b6:
	if f1 != 0 {
		goto H
	}
b5:
	px = m.Env.PyErr_Occurred(m)
	a = m.M
	if px == 0 {
		goto H
	}
	d = fW
	e = 1
	goto a
b2:
	fN = dg + 4
	if fN != 0 {
		ea = ea + fJ
		dg = fN
		goto b1
	}
	goto b3
e:
	oO = 1
	d = oO
	e = oO
	goto a
H:
	py = m.Env.PyErr_Occurred(m)
	a = m.M
	if py != 0 {
		goto e
	}
	ee = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[71])))
	f2 = Fn12013(m, pz, ee+862840, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[72]))) = f2
	if f2 != 0 {
		goto b8
	}
	pA = m.Env.PyErr_Occurred(m)
	a = m.M
	if pA != 0 {
		goto e
	}
b8:
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[73])))
	if pC == 0 {
		goto b9
	}
	ef = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[59])))
	pE = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[74])))
	pF = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[75])))
	pG = m.Env.PyObject_SetAttr(m, pD, pE, pF)
	a = m.M
	if pG < 0 {
		goto e
	}
b9:
	eg = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if eg == 0 {
		goto e
	}
	pH = m.G1
	pI = m.Env.PyDict_GetItemString(m, eg, pH+46161)
	a = m.M
	if pI != 0 {
		goto ca
	}
	f3 = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[59])))
	pK = m.Env.PyDict_SetItemString(m, eg, f3+46161, pJ)
	a = m.M
	if pK < 0 {
		goto e
	}
ca:
	pL = Fn12014(m)
	a = m.M
	if pL < 0 {
		goto e
	}
	pM = Fn12015(m)
	a = m.M
	if pM < 0 {
		goto e
	}
	pN = Fn12016(m)
	a = m.M
	if pN < 0 {
		goto e
	}
	pO = Fn12017(m)
	a = m.M
	if pO < 0 {
		goto e
	}
	pP = Fn12018(m)
	a = m.M
	if pP < 0 {
		goto e
	}
	z = 1
	pQ = Fn12019(m)
	a = m.M
	if pQ < 0 {
		S = z
		goto g
	}
	bZ = 0
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[76])))
	bv = Fn12020(m, pS, bZ, bZ, bZ, bZ)
	a = m.M
	if bv == 0 {
		d = 10
		e = z
		goto a
	}
	f4 = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[60])))
	pU = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[76])))
	pV = m.Env.PyDict_SetItem(m, pT, pU, bv)
	a = m.M
	if 0 <= pV {
		goto cb
	}
	u = 10
	v = bv
	w = bZ
d:
	os = u
	ot = v
	ou = w
	ov = 0
cc:
	ow = 0
	dx = os
	dy = ot
	dz = ow
	dA = ou
	dB = ow
	dC = ov
q:
	ox = 0
	dD = dx
	dE = dy
	dF = dz
	dG = dA
	dH = dB
	dI = dC
	dJ = ox
	dK = ox
r:
	E = dD
	B = dE
	F = dF
	G = dG
	H = dH
	I = 0
	J = dI
	K = dJ
	L = dK
f:
	oy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < oy {
		goto I
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = oz
	if oz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	if I == 0 {
		c2 = E
		c3 = F
		c4 = G
		c5 = H
		c6 = J
		bm = K
		bn = L
		goto s
	}
	dL = E
	dM = F
	dN = G
	dO = H
	dP = I
	dQ = J
	dR = K
	dS = L
cd:
	oA = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < oA {
		c2 = dL
		c3 = dM
		c4 = dN
		c5 = dO
		c6 = dQ
		bm = dR
		bn = dS
		goto s
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = oB
	if oB != 0 {
		c2 = dL
		c3 = dM
		c4 = dN
		c5 = dO
		c6 = dQ
		bm = dR
		bn = dS
		goto s
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	c2 = dL
	c3 = dM
	c4 = dN
	c5 = dO
	c6 = dQ
	bm = dR
	bn = dS
s:
	if bm == 0 {
		goto t
	}
	oC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oC {
		goto t
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = oD
	if oD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
t:
	if bn == 0 {
		goto u
	}
	oE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < oE {
		goto u
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = oF
	if oF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
u:
	if c5 == 0 {
		bo = c2
		bp = c3
		bq = c4
		br = c6
		goto v
	}
	k = c2
	l = c3
	n = c4
	o = c5
	p = c6
c:
	oG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < oG {
		bo = k
		bp = l
		bq = n
		br = p
		goto v
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = oH
	if oH != 0 {
		bo = k
		bp = l
		bq = n
		br = p
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bo = k
	bp = l
	bq = n
	br = p
v:
	if bp == 0 {
		goto w
	}
	oI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < oI {
		goto w
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = oJ
	if oJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
w:
	if br == 0 {
		goto x
	}
	oK = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < oK {
		goto x
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = oL
	if oL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
x:
	if bq == 0 {
		d = bo
		e = z
		goto a
	}
	oM = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < oM {
		d = bo
		e = z
		goto a
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = oN
	if oN != 0 {
		d = bo
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	d = bo
	e = z
	goto a
cb:
	f5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f5 {
		goto J
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f6
	if f6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
J:
	b0 = 0
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[77])))
	bw = Fn12020(m, pX, b0, b0, b0, b0)
	a = m.M
	if bw == 0 {
		d = 11
		e = z
		goto a
	}
	f7 = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[60])))
	pZ = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[77])))
	p0 = m.Env.PyDict_SetItem(m, pY, pZ, bw)
	a = m.M
	if !(0 <= p0) {
		u = 11
		v = bw
		w = b0
		goto d
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f8 {
		goto K
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f9
	if f9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
K:
	b1 = 0
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[78])))
	bx = Fn12020(m, p2, b1, b1, b1, b1)
	a = m.M
	if bx == 0 {
		d = 12
		e = z
		goto a
	}
	ga = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[60])))
	p4 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[78])))
	p5 = m.Env.PyDict_SetItem(m, p3, p4, bx)
	a = m.M
	if !(0 <= p5) {
		u = 12
		v = bx
		w = b1
		goto d
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gb {
		goto L
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gc
	if gc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
L:
	b2 = 0
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[79])))
	by = Fn12020(m, p7, b2, b2, b2, b2)
	a = m.M
	if by == 0 {
		d = 13
		e = z
		goto a
	}
	gd = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[60])))
	p9 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[79])))
	qa = m.Env.PyDict_SetItem(m, p8, p9, by)
	a = m.M
	if !(0 <= qa) {
		u = 13
		v = by
		w = b2
		goto d
	}
	ge = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ge {
		goto M
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gf
	if gf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
M:
	b3 = 0
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[80])))
	bz = Fn12020(m, qc, b3, b3, b3, b3)
	a = m.M
	if bz == 0 {
		d = 14
		e = z
		goto a
	}
	gg = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[60])))
	qe = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[80])))
	qf = m.Env.PyDict_SetItem(m, qd, qe, bz)
	a = m.M
	if !(0 <= qf) {
		u = 14
		v = bz
		w = b3
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gh {
		goto N
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gi
	if gi != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
N:
	b4 = 0
	qg = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[81])))
	bA = Fn12020(m, qh, b4, b4, b4, b4)
	a = m.M
	if bA == 0 {
		d = 15
		e = z
		goto a
	}
	gj = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[60])))
	qj = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[81])))
	qk = m.Env.PyDict_SetItem(m, qi, qj, bA)
	a = m.M
	if !(0 <= qk) {
		u = 15
		v = bA
		w = b4
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gk {
		goto O
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gl
	if gl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
O:
	b5 = 0
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[82])))
	bB = Fn12020(m, qm, b5, b5, b5, b5)
	a = m.M
	if bB == 0 {
		d = 16
		e = z
		goto a
	}
	gm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[60])))
	qo = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[82])))
	qp = m.Env.PyDict_SetItem(m, qn, qo, bB)
	a = m.M
	if !(0 <= qp) {
		u = 16
		v = bB
		w = b5
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gn {
		goto P
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gp
	if gp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
P:
	b6 = 0
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[83])))
	bC = Fn12020(m, qr, b6, b6, b6, b6)
	a = m.M
	if bC == 0 {
		d = 17
		e = z
		goto a
	}
	gq = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[60])))
	qt = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[83])))
	qu = m.Env.PyDict_SetItem(m, qs, qt, bC)
	a = m.M
	if !(0 <= qu) {
		u = 17
		v = bC
		w = b6
		goto d
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gr {
		goto Q
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gs
	if gs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
Q:
	bD = 0
	qv = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[84])))
	bE = Fn12020(m, qw, bD, bD, bD, bD)
	a = m.M
	if bE == 0 {
		d = 18
		e = z
		goto a
	}
	gt = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[60])))
	qy = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[84])))
	qz = m.Env.PyDict_SetItem(m, qx, qy, bE)
	a = m.M
	if !(0 <= qz) {
		u = 18
		v = bE
		w = bD
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gu {
		goto R
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gv
	if gv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
R:
	dh = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qA
	qB = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = qB
	qC = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[87])))
	qD = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[88])))
	O = Fn12020(m, qC, c+48, 2, qD, 1)
	a = m.M
	if O == 0 {
		d = 20
		e = 1
		goto a
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[86])))
	di = 20
	gy = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[85])))
	bF = Fn12021(m, O, gy)
	a = m.M
	if bF == 0 {
		u = di
		v = O
		w = bD
		goto d
	}
	gz = 0
	qE = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[60])))
	qG = m.Env.PyDict_SetItem(m, qF, gy, bF)
	a = m.M
	if qG < gz {
		bS = di
		bT = O
		bU = gz
		bV = bF
		goto m
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gA {
		goto S
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gB
	if gB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
S:
	bG = Fn12021(m, O, gx)
	a = m.M
	if bG == 0 {
		oj = di
		ok = O
		goto T
	}
	gC = 0
	qH = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[60])))
	qJ = m.Env.PyDict_SetItem(m, qI, gx, bG)
	a = m.M
	if qJ < gC {
		of = di
		og = O
		oh = bG
		oi = gC
		goto U
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gD {
		goto V
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gE
	if gE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
V:
	gF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gF {
		goto W
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gG
	if gG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	eh = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qK
	qL = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[90])))
	gH = 1
	qM = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[91])))
	aU = Fn12020(m, qL, c+48, gH, qM, gH)
	a = m.M
	if aU != 0 {
		goto ce
	}
	d = 21
	e = 1
	goto a
i:
	or = 0
	E = aM
	B = aN
	F = aO
	G = aP
	H = aQ
	I = aR
	J = aS
	K = or
	L = or
	goto f
X:
	oq = 0
	aM = ol
	aN = om
	aO = oq
	aP = on
	aQ = oq
	aR = oo
	aS = op
	goto i
m:
	ol = bS
	om = bT
	on = bU
	oo = bV
	op = 0
	goto X
T:
	u = oj
	v = ok
	w = 0
	goto d
U:
	ol = of
	om = og
	on = 0
	oo = oh
	op = oi
	goto X
ce:
	gI = 21
	qN = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[89])))
	bH = Fn12021(m, aU, gJ)
	a = m.M
	if bH == 0 {
		oj = gI
		ok = aU
		goto T
	}
	gK = 0
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[60])))
	qQ = m.Env.PyDict_SetItem(m, qP, gJ, bH)
	a = m.M
	if qQ < gK {
		of = gI
		og = aU
		oh = bH
		oi = gK
		goto U
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gL {
		goto Y
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gM
	if gM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
Y:
	gN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gN {
		goto Z
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gO
	if gO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Z:
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qS
	bI = Fn12022(m, c+48, 1)
	a = m.M
	if bI == 0 {
		d = 23
		e = 1
		goto a
	}
	gP = 0
	gQ = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[60])))
	qU = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[93])))
	qV = m.Env.PyDict_SetItem(m, qT, qU, bI)
	a = m.M
	if !(gP <= qV) {
		u = 23
		v = bI
		w = gP
		goto d
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gR {
		goto aa
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gS
	if gS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aa:
	gT = 0
	b7 = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[94])))
	qX = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[95])))
	qY = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[60])))
	qZ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[96])))
	aV = Fn12023(m, b7+862032, gT, qW, qX, qY, qZ)
	a = m.M
	if aV == 0 {
		d = 26
		e = 1
		goto a
	}
	q0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	gU = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[60])))
	q2 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[94])))
	q3 = m.Env.PyDict_SetItem(m, q1, q2, aV)
	a = m.M
	if !(0 <= q3) {
		u = 26
		v = aV
		w = gT
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gV {
		goto ab
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gW
	if gW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ab:
	gX = 0
	b8 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[97])))
	q5 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[95])))
	q6 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[60])))
	q7 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[98])))
	aW = Fn12023(m, b8+862048, gX, q4, q5, q6, q7)
	a = m.M
	if aW == 0 {
		d = 45
		e = 1
		goto a
	}
	q8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	gY = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[60])))
	ra = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[97])))
	rb = m.Env.PyDict_SetItem(m, q9, ra, aW)
	a = m.M
	if !(0 <= rb) {
		u = 45
		v = aW
		w = gX
		goto d
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gZ {
		goto ac
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = g0
	if g0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ac:
	rc = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[99])))
	rd = m.G11
	re = *(*int32)(unsafe.Add(a, uint32(rd)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(re)+72))
	if g2 == 0 {
		goto cf
	}
	rf = m.G11
	rg = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, rf, g1)
	a = m.M
	aX = rg
cg:
	if aX != 0 {
		goto ch
	}
	d = 72
	e = 1
	goto a
cf:
	rh = m.G11
	ri = m.Env.PyObject_GetAttr(m, rh, g1)
	a = m.M
	aX = ri
	goto cg
ch:
	g3 = 0
	g4 = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[60])))
	rk = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[100])))
	rl = m.Env.PyDict_SetItem(m, rj, rk, aX)
	a = m.M
	if !(g3 <= rl) {
		u = 72
		v = aX
		w = g3
		goto d
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < g5 {
		goto ad
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = g6
	if g6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ad:
	g7 = 0
	b9 = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[101])))
	rn = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[95])))
	ro = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[60])))
	rp = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[102])))
	aY = Fn12023(m, b9+862064, g7, rm, rn, ro, rp)
	a = m.M
	if aY == 0 {
		d = 76
		e = 1
		goto a
	}
	rq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	g8 = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[60])))
	rs = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[101])))
	rt = m.Env.PyDict_SetItem(m, rr, rs, aY)
	a = m.M
	if !(0 <= rt) {
		u = 76
		v = aY
		w = g7
		goto d
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < g9 {
		goto ae
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ha
	if ha != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ae:
	ei = 0
	dj = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[63])))
	hb = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[103])))
	rv = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[95])))
	rw = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[104])))
	r = Fn12024(m, ei, ru, hb, hb, rv, rw)
	a = m.M
	if r == 0 {
		d = 84
		e = 1
		goto a
	}
	A = m.Env.PyList_New(m, int32(0))
	a = m.M
	if A == 0 {
		u = 84
		v = r
		w = ei
		goto d
	}
	dk = 89
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[86])))
	bJ = Fn12025(m, ry)
	a = m.M
	if bJ == 0 {
		bS = dk
		bT = r
		bU = ei
		bV = A
		goto m
	}
	hc = 0
	ca = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[105])))
	rA = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[95])))
	rB = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[60])))
	rC = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[106])))
	aZ = Fn12023(m, ca+862080, hc, rz, rA, rB, rC)
	a = m.M
	if aZ != 0 {
		goto ci
	}
	ct = dk
	cu = r
	cv = hc
	cw = bJ
	cx = A
	cy = 0
n:
	aM = ct
	aN = cu
	aO = 0
	aP = cv
	aQ = cw
	aR = cx
	aS = cy
	goto i
y:
	dw = 0
	E = e8
	B = r
	F = dw
	G = dw
	H = dw
	I = A
	J = e9
	K = fa
	L = dw
	goto f
o:
	E = ds
	B = D
	F = dt
	G = du
	H = j
	I = P
	J = dv
	K = U
	L = 0
	goto f
af:
	ds = oc
	dt = 0
	du = od
	dv = oe
	goto o
k:
	oc = bk
	od = 0
	oe = bl
	goto af
j:
	ds = aJ
	dt = aK
	du = 0
	dv = aL
	goto o
ag:
	oc = oa
	od = ob
	oe = 0
	goto af
ah:
	n9 = 0
	E = ck
	B = D
	F = n9
	G = n9
	H = j
	I = P
	J = Q
	K = U
	L = iQ
	goto f
p:
	n8 = 0
	E = dp
	B = s
	F = dq
	G = n8
	H = q
	I = t
	J = i
	K = dr
	L = n8
	goto f
ai:
	n7 = 0
	E = n4
	B = s
	F = n5
	G = n7
	H = q
	I = t
	J = i
	K = n7
	L = n6
	goto f
cj:
	uM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	Fn12028(m, t, al)
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kh {
		goto aj
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ki
	if ki != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	kj = 0
	kk = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[60])))
	uO = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[107])))
	uP = m.Env.PyDict_SetItem(m, uN, uO, al)
	a = m.M
	if kj <= uP {
		goto ck
	}
	kl = 0
	dD = co
	dE = s
	dF = kj
	dG = kl
	dH = q
	dI = i
	dJ = al
	dK = kl
	goto r
ci:
	rD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	rE = m.Env.PyList_Append(m, A, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	a0 = Fn12026(m, bJ, c+52, -2147483647)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hd {
		goto ak
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = he
	if he != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ak:
	hf = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hf {
		goto al
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hg
	if hg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
al:
	if a0 == 0 {
		bS = dk
		bT = r
		bU = 0
		bV = A
		goto m
	}
	rF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	rG = m.G11
	rH = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[108])))
	if rF != rG {
		goto cl
	}
	rI = m.Env.PyDict_SetItem(m, r, hh, a0)
	a = m.M
	hi = rI
cm:
	hj = 0
	if hi < hj {
		e8 = dk
		e9 = hj
		fa = a0
		goto y
	}
	hk = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hk {
		goto am
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hl
	if hl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
am:
	ej = 0
	hm = 93
	cb = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[109])))
	rL = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[95])))
	rM = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[60])))
	rN = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[110])))
	Z = Fn12023(m, cb+862096, ej, rK, rL, rM, rN)
	a = m.M
	if Z == ej {
		bS = hm
		bT = r
		bU = ej
		bV = A
		goto m
	}
	rO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	rP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	rQ = m.G11
	rR = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[111])))
	if rP != rQ {
		goto cn
	}
	rS = m.Env.PyDict_SetItem(m, r, hn, Z)
	a = m.M
	ho = rS
co:
	hp = 0
	if ho < hp {
		e8 = hm
		e9 = hp
		fa = Z
		goto y
	}
	hq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hq {
		goto an
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hr
	if hr != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
an:
	ek = 0
	hs = 96
	cc = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[112])))
	rV = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[95])))
	rW = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[60])))
	rX = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[113])))
	T = Fn12023(m, cc+862112, ek, rU, rV, rW, rX)
	a = m.M
	if T == ek {
		bS = hs
		bT = r
		bU = ek
		bV = A
		goto m
	}
	rY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	rZ = m.Env.PyList_Append(m, A, T)
	a = m.M
	r0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	r1 = m.G11
	r2 = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[114])))
	if r0 != r1 {
		goto cp
	}
	r3 = m.Env.PyDict_SetItem(m, r, ht, T)
	a = m.M
	hu = r3
cq:
	hv = 0
	if hu < hv {
		e8 = hs
		e9 = hv
		fa = T
		goto y
	}
	hw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hw {
		goto ao
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hx
	if hx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ao:
	hy = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[63])))
	r6 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[103])))
	r7 = m.G8
	aa = Fn12027(m, r7, r6, r5, r)
	a = m.M
	if aa != 0 {
		goto cr
	}
	bS = 84
	bT = r
	bU = 0
	bV = A
	goto m
cl:
	rJ = m.Env.PyObject_SetItem(m, r, hh, a0)
	a = m.M
	hi = rJ
	goto cm
cn:
	rT = m.Env.PyObject_SetItem(m, r, hn, Z)
	a = m.M
	ho = rT
	goto co
cp:
	r4 = m.Env.PyObject_SetItem(m, r, ht, T)
	a = m.M
	hu = r4
	goto cq
cr:
	r8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	Fn12028(m, A, aa)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hz {
		goto ap
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hA
	if hA != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	hB = 0
	hC = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[60])))
	sa = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[103])))
	sb = m.Env.PyDict_SetItem(m, r9, sa, aa)
	a = m.M
	if hB <= sb {
		goto cs
	}
	hJ = 84
	hK = r
	hL = 0
	hM = hB
	hN = aa
ct:
	em = 0
	dD = hJ
	dE = hK
	dF = em
	dG = hL
	dH = em
	dI = hM
	dJ = hN
	dK = em
	goto r
cu:
	hO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hO {
		goto aq
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hP
	if hP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ab
	y = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if y != 0 {
		goto cv
	}
	cd = 0
	E = el
	B = ab
	F = cd
	G = dl
	H = cd
	I = a1
	J = cd
	K = cd
	L = cd
	goto f
cs:
	hD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hD {
		goto ar
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hE
	if hE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ar:
	hF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hF {
		goto as
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hG
	if hG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	sc = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[103])))
	ab = Fn12025(m, sd)
	a = m.M
	if ab == 0 {
		d = 101
		e = 1
		goto a
	}
	dl = 0
	el = 101
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[84])))
	ac = Fn12025(m, sf)
	a = m.M
	if ac == dl {
		u = el
		v = ab
		w = dl
		goto d
	}
	sg = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[115])))
	sh = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(sh)+72))
	if hI == 0 {
		goto cw
	}
	si = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, ac, hH)
	a = m.M
	a1 = si
cx:
	if a1 != 0 {
		goto cu
	}
	hJ = el
	hK = ab
	hL = dl
	hM = 0
	hN = ac
	goto ct
cw:
	sj = m.Env.PyObject_GetAttr(m, ac, hH)
	a = m.M
	a1 = sj
	goto cx
cv:
	hQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hQ {
		goto at
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hR
	if hR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
at:
	hS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hS {
		goto au
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hT
	if hT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
au:
	hU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hU {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hU + 1
cy:
	D = Fn12029(m, y)
	a = m.M
	if D != 0 {
		goto cz
	}
	hV = 0
	jp = 101
	jq = hV
	jr = y
	js = y
	jt = hV
cA:
	ex = 0
	dL = jp
	dM = ex
	dN = ex
	dO = jq
	dP = jr
	dQ = ex
	dR = js
	dS = jt
	goto cd
cB:
	co = 176
	ey = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[107])))
	tO = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[95])))
	tP = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[116])))
	i = Fn12024(m, s, q, ju, ju, tO, tP)
	a = m.M
	if i != 0 {
		goto cC
	}
	jv = 0
	ct = co
	cu = s
	cv = jv
	cw = q
	cx = x
	cy = jv
	goto n
cz:
	hW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hW {
		goto av
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hX
	if hX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	hY = 0
	P = Fn12030(m, D)
	a = m.M
	if P == 0 {
		dm = 0
		dD = 101
		dE = D
		dF = dm
		dG = hY
		dH = dm
		dI = dm
		dJ = y
		dK = dm
		goto r
	}
	en = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[117])))
	sk = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[95])))
	sl = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[118])))
	j = Fn12024(m, P, D, hZ, hZ, sk, sl)
	a = m.M
	if j != 0 {
		goto cD
	}
	eo = 0
	h2 = 101
	h3 = eo
	h4 = hY
	h5 = eo
	h6 = eo
cE:
	E = h2
	B = D
	F = h3
	G = h4
	H = h5
	I = P
	J = h6
	K = y
	L = 0
	goto f
aw:
	h7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h7 {
		goto ax
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h8
	if h8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	ep = 0
	U = m.Env.PyList_New(m, ep)
	a = m.M
	if U != 0 {
		goto cF
	}
	h9 = 0
	i4 = 101
	i5 = h9
	i6 = h9
	i7 = ep
cG:
	i8 = 0
	E = i4
	B = D
	F = i5
	G = i6
	H = j
	I = P
	J = i7
	K = i8
	L = i8
	goto f
cD:
	if D == y {
		goto aw
	}
	h0 = 0
	sm = m.G1
	sn = m.Env.PyDict_SetItemString(m, j, sm+84701, y)
	a = m.M
	if h0 <= sn {
		goto aw
	}
	h1 = 0
	h2 = 101
	h3 = h1
	h4 = h1
	h5 = j
	h6 = h0
	goto cE
cH:
	i9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < i9 {
		goto ay
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ja
	if ja != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ay:
	jb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jb {
		goto az
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jc
	if jc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
az:
	jd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jd {
		goto aA
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = je
	if je != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aA:
	jf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jf {
		goto aB
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jg
	if jg != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aB:
	tM = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[117])))
	bL = Fn12025(m, tN)
	a = m.M
	if bL != 0 {
		goto cI
	}
	d = 176
	e = 1
	goto a
cF:
	eq = 112
	ce = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[119])))
	sp = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[95])))
	sq = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[60])))
	sr = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[120])))
	bK = Fn12023(m, ce+862128, 1, so, sp, sq, sr)
	a = m.M
	if bK == 0 {
		bk = eq
		bl = ep
		goto k
	}
	ss = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bK
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ia
	st = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[121])))
	a2 = Fn12026(m, su, c+52, -2147483647)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ib {
		goto aC
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ic
	if ic != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aC:
	if a2 == 0 {
		bk = eq
		bl = ia
		goto k
	}
	sv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sw = m.G11
	sx = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[122])))
	if sv != sw {
		goto cJ
	}
	sy = m.Env.PyDict_SetItem(m, j, id, a2)
	a = m.M
	ie = sy
cK:
	ig = 0
	if ie < ig {
		aJ = eq
		aK = a2
		aL = ig
		goto j
	}
	ih = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ih {
		goto aD
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ii
	if ii != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aD:
	er = 0
	ij = 118
	cf = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[123])))
	sB = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[95])))
	sC = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[60])))
	sD = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[124])))
	V = Fn12023(m, cf+862144, er, sA, sB, sC, sD)
	a = m.M
	if V == er {
		bk = ij
		bl = er
		goto k
	}
	sE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	sF = m.Env.PyList_Append(m, U, V)
	a = m.M
	sG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sH = m.G11
	sI = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[125])))
	if sG != sH {
		goto cL
	}
	sJ = m.Env.PyDict_SetItem(m, j, ik, V)
	a = m.M
	il = sJ
cM:
	im = 0
	if il < im {
		aJ = ij
		aK = V
		aL = im
		goto j
	}
	in = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < in {
		goto aE
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = io
	if io != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aE:
	es = 0
	ip = 122
	cg = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[126])))
	sM = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[95])))
	sN = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[60])))
	sO = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[127])))
	ad = Fn12023(m, cg+862160, es, sL, sM, sN, sO)
	a = m.M
	if ad == es {
		bk = ip
		bl = es
		goto k
	}
	sP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	sQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sR = m.G11
	sS = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[128])))
	if sQ != sR {
		goto cN
	}
	sT = m.Env.PyDict_SetItem(m, j, iq, ad)
	a = m.M
	ir = sT
cO:
	is = 0
	if ir < is {
		aJ = ip
		aK = ad
		aL = is
		goto j
	}
	it = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < it {
		goto aF
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iu
	if iu != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aF:
	et = 0
	iv = 125
	ch = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[129])))
	sW = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[95])))
	sX = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[60])))
	sY = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[130])))
	ae = Fn12023(m, ch+862176, et, sV, sW, sX, sY)
	a = m.M
	if ae == et {
		bk = iv
		bl = et
		goto k
	}
	sZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	s0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s1 = m.G11
	s2 = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[131])))
	if s0 != s1 {
		goto cP
	}
	s3 = m.Env.PyDict_SetItem(m, j, iw, ae)
	a = m.M
	ix = s3
cQ:
	iy = 0
	if ix < iy {
		aJ = iv
		aK = ae
		aL = iy
		goto j
	}
	iz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iz {
		goto aG
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iA
	if iA != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aG:
	eu = 0
	iB = 135
	ci = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[132])))
	s6 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[95])))
	s7 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[60])))
	s8 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[133])))
	W = Fn12023(m, ci+862192, eu, s5, s6, s7, s8)
	a = m.M
	if W == eu {
		bk = iB
		bl = eu
		goto k
	}
	s9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	ta = m.Env.PyList_Append(m, U, W)
	a = m.M
	tb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tc = m.G11
	td = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[134])))
	if tb != tc {
		goto cR
	}
	te = m.Env.PyDict_SetItem(m, j, iC, W)
	a = m.M
	iD = te
cS:
	iE = 0
	if iD < iE {
		aJ = iB
		aK = W
		aL = iE
		goto j
	}
	iF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iF {
		goto aH
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iG
	if iG != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aH:
	ev = 0
	ew = 146
	cj = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[135])))
	th = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[95])))
	ti = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[60])))
	tj = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[136])))
	a3 = Fn12023(m, cj+862208, 2, tg, th, ti, tj)
	a = m.M
	if a3 == ev {
		bk = ew
		bl = ev
		goto k
	}
	tk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	a4 = Fn12031(m, a3)
	a = m.M
	if a4 == 0 {
		aJ = ew
		aK = a3
		aL = ev
		goto j
	}
	iH = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iH {
		goto aI
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iI
	if iI != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aI:
	tl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tm = m.G11
	tn = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[137])))
	if tl != tm {
		goto cT
	}
	to = m.Env.PyDict_SetItem(m, j, iJ, a4)
	a = m.M
	iK = to
cU:
	iL = 0
	if iL <= iK {
		goto cV
	}
	ds = ew
	dt = iL
	du = 0
	dv = a4
	goto o
cJ:
	sz = m.Env.PyObject_SetItem(m, j, id, a2)
	a = m.M
	ie = sz
	goto cK
cL:
	sK = m.Env.PyObject_SetItem(m, j, ik, V)
	a = m.M
	il = sK
	goto cM
cN:
	sU = m.Env.PyObject_SetItem(m, j, iq, ad)
	a = m.M
	ir = sU
	goto cO
cP:
	s4 = m.Env.PyObject_SetItem(m, j, iw, ae)
	a = m.M
	ix = s4
	goto cQ
cR:
	tf = m.Env.PyObject_SetItem(m, j, iC, W)
	a = m.M
	iD = tf
	goto cS
cT:
	tp = m.Env.PyObject_SetItem(m, j, iJ, a4)
	a = m.M
	iK = tp
	goto cU
cV:
	iM = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iM {
		goto aJ
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iN
	if iN != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aJ:
	ck = 165
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		oa = ck
		ob = 0
		goto ag
	}
	iO = 0
	iP = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[138])))
	tr = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[139])))
	ts = m.Env.PyDict_SetItem(m, Q, tq, tr)
	a = m.M
	if ts < iO {
		aJ = ck
		aK = iO
		aL = Q
		goto j
	}
	iQ = 0
	iR = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[140])))
	tu = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[139])))
	tv = m.Env.PyDict_SetItem(m, Q, tt, tu)
	a = m.M
	if tv < iQ {
		goto ah
	}
	cl = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[141])))
	tx = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[95])))
	ty = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[60])))
	tz = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[142])))
	af = Fn12023(m, cl+862224, 2, tw, tx, ty, tz)
	a = m.M
	if af == 0 {
		goto ah
	}
	tA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = Q
	cm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cm {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm + 1
	if cm == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	a5 = Fn12031(m, af)
	a = m.M
	if a5 == 0 {
		iS = 0
		ds = ck
		dt = af
		du = iS
		dv = iS
		goto o
	}
	iT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iT {
		goto aK
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iU
	if iU != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aK:
	tB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tC = m.G11
	tD = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[143])))
	if tB != tC {
		goto cW
	}
	tE = m.Env.PyDict_SetItem(m, j, iV, a5)
	a = m.M
	iW = tE
cX:
	iX = 0
	if iW < iX {
		aJ = ck
		aK = iX
		aL = a5
		goto j
	}
	iY = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iY {
		goto aL
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iZ
	if iZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aL:
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[117])))
	ag = Fn12027(m, P, tH, D, j)
	a = m.M
	if ag != 0 {
		goto cY
	}
	oa = 101
	ob = 0
	goto ag
cW:
	tF = m.Env.PyObject_SetItem(m, j, iV, a5)
	a = m.M
	iW = tF
	goto cX
cY:
	tI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	Fn12028(m, U, ag)
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i0 {
		goto aM
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i1
	if i1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	i2 = 0
	i3 = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[60])))
	tK = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[117])))
	tL = m.Env.PyDict_SetItem(m, tJ, tK, ag)
	a = m.M
	if i2 <= tL {
		goto cH
	}
	i4 = 101
	i5 = i2
	i6 = 0
	i7 = ag
	goto cG
cI:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bL
	jh = 0
	ji = 176
	x = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if x == 0 {
		os = ji
		ot = bL
		ou = 0
		ov = jh
		goto cc
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jj {
		goto aN
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jk
	if jk != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aN:
	jl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jl {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jl + 1
cZ:
	q = Fn12029(m, x)
	a = m.M
	if q == 0 {
		cn = 0
		E = ji
		B = x
		F = cn
		G = cn
		H = cn
		I = x
		J = jh
		K = cn
		L = cn
		goto f
	}
	jm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jm {
		goto aO
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jn
	if jn != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	s = Fn12030(m, q)
	a = m.M
	if s != 0 {
		goto cB
	}
	jo = 0
	jp = 176
	jq = q
	jr = x
	js = jo
	jt = jo
	goto cA
cC:
	if q == x {
		goto c0
	}
	jw = 0
	tQ = m.G1
	tR = m.Env.PyDict_SetItemString(m, i, tQ+84701, x)
	a = m.M
	if !(jw <= tR) {
		aM = co
		aN = s
		aO = jw
		aP = 0
		aQ = q
		aR = x
		aS = i
		goto i
	}
c0:
	jx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jx {
		goto aP
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jy
	if jy != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aP:
	jz = 0
	t = m.Env.PyList_New(m, jz)
	a = m.M
	if t == 0 {
		dx = co
		dy = s
		dz = jz
		dA = 0
		dB = q
		dC = i
		goto q
	}
	jA = 0
	cp = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[144])))
	tT = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[95])))
	tU = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[60])))
	tV = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[145])))
	ah = Fn12023(m, cp+862240, jA, tS, tT, tU, tV)
	a = m.M
	if ah == 0 {
		aM = 182
		aN = s
		aO = jA
		aP = 0
		aQ = q
		aR = t
		aS = i
		goto i
	}
	tW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	tX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	tY = m.G11
	tZ = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[125])))
	if tX != tY {
		goto c1
	}
	t0 = m.Env.PyDict_SetItem(m, i, jB, ah)
	a = m.M
	jC = t0
c2:
	jD = 0
	if jD <= jC {
		goto c3
	}
	dp = 182
	dq = jD
	dr = ah
	goto p
c1:
	t1 = m.Env.PyObject_SetItem(m, i, jB, ah)
	a = m.M
	jC = t1
	goto c2
c3:
	jE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jE {
		goto aQ
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jF
	if jF != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aQ:
	jG = 0
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[76])))
	ai = Fn12025(m, t3)
	a = m.M
	if ai == 0 {
		aM = 185
		aN = s
		aO = jG
		aP = 0
		aQ = q
		aR = t
		aS = i
		goto i
	}
	t4 = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[146])))
	t5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(t5)+72))
	if jI == 0 {
		goto c4
	}
	t6 = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, ai, jH)
	a = m.M
	a6 = t6
c5:
	if a6 != 0 {
		goto c6
	}
	n4 = 185
	n5 = jG
	n6 = ai
	goto ai
c4:
	t7 = m.Env.PyObject_GetAttr(m, ai, jH)
	a = m.M
	a6 = t7
	goto c5
c6:
	jJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jJ {
		goto aR
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jK
	if jK != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aR:
	jL = 0
	cq = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[147])))
	t9 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[95])))
	ua = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[60])))
	ub = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[148])))
	a7 = Fn12023(m, cq+862256, jL, t8, t9, ua, ub)
	a = m.M
	if a7 == 0 {
		aM = 185
		aN = s
		aO = jL
		aP = a6
		aQ = q
		aR = t
		aS = i
		goto i
	}
	uc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	ud = m.Env.PyList_Append(m, t, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	a8 = Fn12026(m, a6, c+52, -2147483647)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jM {
		goto aS
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jN
	if jN != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aS:
	jO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jO {
		goto aT
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jP
	if jP != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aT:
	if a8 == 0 {
		ct = 185
		cu = s
		cv = 0
		cw = q
		cx = t
		cy = i
		goto n
	}
	ue = *(*int32)(unsafe.Add(a, uint32(i)+4))
	uf = m.G11
	ug = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[149])))
	if ue != uf {
		goto c7
	}
	uh = m.Env.PyDict_SetItem(m, i, jQ, a8)
	a = m.M
	jR = uh
c8:
	jS = 0
	if jS <= jR {
		goto c9
	}
	dp = 185
	dq = jS
	dr = a8
	goto p
c7:
	ui = m.Env.PyObject_SetItem(m, i, jQ, a8)
	a = m.M
	jR = ui
	goto c8
c9:
	jT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jT {
		goto aU
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jU
	if jU != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aU:
	jV = 0
	cr = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[150])))
	uk = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[95])))
	ul = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[60])))
	um = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[151])))
	aj = Fn12023(m, cr+862272, jV, uj, uk, ul, um)
	a = m.M
	if aj == 0 {
		aM = 189
		aN = s
		aO = jV
		aP = 0
		aQ = q
		aR = t
		aS = i
		goto i
	}
	un = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	uo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	up = m.G11
	uq = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[128])))
	if uo != up {
		goto da
	}
	ur = m.Env.PyDict_SetItem(m, i, jW, aj)
	a = m.M
	jX = ur
db:
	jY = 0
	if jY <= jX {
		goto dc
	}
	dp = 189
	dq = jY
	dr = aj
	goto p
da:
	us = m.Env.PyObject_SetItem(m, i, jW, aj)
	a = m.M
	jX = us
	goto db
dc:
	jZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jZ {
		goto aV
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = j0
	if j0 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aV:
	j1 = 0
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[76])))
	ak = Fn12025(m, uu)
	a = m.M
	if ak == 0 {
		aM = 192
		aN = s
		aO = j1
		aP = 0
		aQ = q
		aR = t
		aS = i
		goto i
	}
	uv = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[146])))
	uw = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(uw)+72))
	if j3 == 0 {
		goto dd
	}
	ux = m.T0[j3].(func(*base.Module, int32, int32) int32)(m, ak, j2)
	a = m.M
	a9 = ux
de:
	if a9 != 0 {
		goto df
	}
	n4 = 192
	n5 = j1
	n6 = ak
	goto ai
dd:
	uy = m.Env.PyObject_GetAttr(m, ak, j2)
	a = m.M
	a9 = uy
	goto de
df:
	j4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < j4 {
		goto aW
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = j5
	if j5 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aW:
	j6 = 0
	cs = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[152])))
	uA = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[95])))
	uB = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[60])))
	uC = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[153])))
	ba = Fn12023(m, cs+862288, j6, uz, uA, uB, uC)
	a = m.M
	if ba == 0 {
		j7 = 0
		E = 192
		B = s
		F = a9
		G = j7
		H = q
		I = t
		J = i
		K = j7
		L = j6
		goto f
	}
	uD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	uE = m.Env.PyList_Append(m, t, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	bb = Fn12026(m, a9, c+52, -2147483647)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < j8 {
		goto aX
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = j9
	if j9 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aX:
	ka = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ka {
		goto aY
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kb
	if kb != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aY:
	if bb == 0 {
		ct = 192
		cu = s
		cv = 0
		cw = q
		cx = t
		cy = i
		goto n
	}
	uF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	uG = m.G11
	uH = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[154])))
	if uF != uG {
		goto dg
	}
	uI = m.Env.PyDict_SetItem(m, i, kc, bb)
	a = m.M
	kd = uI
dh:
	ke = 0
	if ke <= kd {
		goto di
	}
	dp = 192
	dq = ke
	dr = bb
	goto p
dg:
	uJ = m.Env.PyObject_SetItem(m, i, kc, bb)
	a = m.M
	kd = uJ
	goto dh
di:
	kf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kf {
		goto aZ
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kg
	if kg != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aZ:
	uK = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[107])))
	al = Fn12027(m, s, uL, q, i)
	a = m.M
	if al != 0 {
		goto cj
	}
	ct = co
	cu = s
	cv = 0
	cw = q
	cx = t
	cy = i
	goto n
ck:
	km = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < km {
		goto a0
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kn
	if kn != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a0:
	ko = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ko {
		goto a1
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kp
	if kp != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a1:
	kq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kq {
		goto a2
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kr
	if kr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a2:
	ks = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ks {
		goto a3
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kt
	if kt != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a3:
	cz = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[155])))
	uR = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[95])))
	uS = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[60])))
	uT = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[156])))
	am = Fn12023(m, cz+862304, 0, uQ, uR, uS, uT)
	a = m.M
	if am == 0 {
		d = 197
		e = 1
		goto a
	}
	uU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	uV = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = ez
	ku = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ku {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = ku + 1
dj:
	kv = 0
	kw = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[60])))
	uX = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[155])))
	uY = m.Env.PyDict_SetItem(m, uW, uX, am)
	a = m.M
	if kv <= uY {
		goto dk
	}
	aG = 197
	aH = kv
	aI = am
l:
	n3 = 0
	k = aG
	l = n3
	n = aH
	o = aI
	p = n3
	goto c
dk:
	kx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kx {
		goto a4
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ky
	if ky != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a4:
	dn = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[63])))
	kz = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[92])))
	u0 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[95])))
	u1 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[158])))
	b = Fn12024(m, 0, uZ, kz, kz, u0, u1)
	a = m.M
	if b == 0 {
		d = 207
		e = 1
		goto a
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u3 = m.G11
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[159])))
	kC = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[160])))
	if u2 != u3 {
		goto dl
	}
	u4 = m.Env.PyDict_SetItem(m, b, kC, kB)
	a = m.M
	kD = u4
dm:
	kE = 0
	if kE <= kD {
		goto dn
	}
	aG = 310
	aH = kE
	aI = b
	goto l
dl:
	u5 = m.Env.PyObject_SetItem(m, b, kC, kB)
	a = m.M
	kD = u5
	goto dm
dn:
	kF = 0
	cA = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[161])))
	u7 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[95])))
	u8 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[60])))
	u9 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[162])))
	X = Fn12023(m, cA+862320, kF, u6, u7, u8, u9)
	a = m.M
	if X == 0 {
		aG = 312
		aH = kF
		aI = b
		goto l
	}
	va = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	vb = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = eA
	kG = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < kG {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = kG + 1
do:
	vc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vd = m.G11
	ve = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[108])))
	if vc != vd {
		goto dp
	}
	vf = m.Env.PyDict_SetItem(m, b, kH, X)
	a = m.M
	kI = vf
dq:
	kJ = 0
	if kJ <= kI {
		goto dr
	}
	e5 = 312
	e6 = X
	e7 = kJ
a5:
	nZ = e5
	n0 = e6
	n1 = e7
	n2 = 0
ds:
	dx = nZ
	dy = n0
	dz = 0
	dA = n1
	dB = b
	dC = n2
	goto q
dp:
	vg = m.Env.PyObject_SetItem(m, b, kH, X)
	a = m.M
	kI = vg
	goto dq
dr:
	kK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kK {
		goto a6
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kL
	if kL != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a6:
	kM = 0
	cB = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[164])))
	vi = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[95])))
	vj = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[60])))
	vk = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[165])))
	an = Fn12023(m, cB+862336, kM, vh, vi, vj, vk)
	a = m.M
	if an == 0 {
		aG = 325
		aH = kM
		aI = b
		goto l
	}
	vl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	vm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vn = m.G11
	vo = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[166])))
	if vm != vn {
		goto dt
	}
	vp = m.Env.PyDict_SetItem(m, b, kN, an)
	a = m.M
	kO = vp
du:
	kP = 0
	if kP <= kO {
		goto dv
	}
	e5 = 325
	e6 = an
	e7 = kP
	goto a5
dt:
	vq = m.Env.PyObject_SetItem(m, b, kN, an)
	a = m.M
	kO = vq
	goto du
dv:
	kQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kQ {
		goto a7
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kR
	if kR != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a7:
	kS = 0
	cC = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[167])))
	vs = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[95])))
	vt = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[60])))
	vu = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[168])))
	ao = Fn12023(m, cC+862352, kS, vr, vs, vt, vu)
	a = m.M
	if ao == 0 {
		aG = 334
		aH = kS
		aI = b
		goto l
	}
	vv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	vw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vx = m.G11
	vy = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[169])))
	if vw != vx {
		goto dw
	}
	vz = m.Env.PyDict_SetItem(m, b, kT, ao)
	a = m.M
	kU = vz
dx:
	kV = 0
	if kV <= kU {
		goto dy
	}
	e5 = 334
	e6 = ao
	e7 = kV
	goto a5
dw:
	vA = m.Env.PyObject_SetItem(m, b, kT, ao)
	a = m.M
	kU = vA
	goto dx
dy:
	kW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kW {
		goto a8
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kX
	if kX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a8:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		aG = 337
		aH = 0
		aI = b
		goto l
	}
	kY = 0
	kZ = 337
	vB = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[170])))
	vD = m.G5
	vE = m.Env.PyDict_SetItem(m, Y, vC, vD)
	a = m.M
	if !(kY <= vE) {
		nZ = kZ
		n0 = Y
		n1 = 0
		n2 = kY
		goto ds
	}
	k0 = 0
	cD = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[171])))
	vG = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[95])))
	vH = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[60])))
	vI = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[172])))
	R = Fn12023(m, cD+862368, k0, vF, vG, vH, vI)
	a = m.M
	if R == 0 {
		k1 = 0
		dx = kZ
		dy = Y
		dz = k0
		dA = k1
		dB = b
		dC = k1
		goto q
	}
	vJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	vK = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = eB
	k2 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < k2 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = k2 + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(R)+68)) = Y
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cE {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE + 1
	if cE == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE
	if cE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	vL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vM = m.G11
	vN = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[174])))
	if vL != vM {
		goto dA
	}
	vO = m.Env.PyDict_SetItem(m, b, k3, R)
	a = m.M
	k4 = vO
dB:
	k5 = 0
	if k5 <= k4 {
		goto dC
	}
	k = 337
	l = 0
	n = k5
	o = b
	p = R
	goto c
dA:
	vP = m.Env.PyObject_SetItem(m, b, k3, R)
	a = m.M
	k4 = vP
	goto dB
dC:
	k6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < k6 {
		goto a9
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = k7
	if k7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a9:
	eC = 0
	k8 = 357
	cF = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[175])))
	vR = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[95])))
	vS = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[60])))
	vT = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[176])))
	ap = Fn12023(m, cF+862384, eC, vQ, vR, vS, vT)
	a = m.M
	if ap == eC {
		f = k8
		g = b
		h = eC
		goto b
	}
	vU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	vV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vW = m.G11
	vX = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[177])))
	if vV != vW {
		goto dD
	}
	vY = m.Env.PyDict_SetItem(m, b, k9, ap)
	a = m.M
	la = vY
dE:
	lb = 0
	if lb <= la {
		goto dF
	}
	k = k8
	l = lb
	n = 0
	o = b
	p = ap
	goto c
b:
	nY = 0
	k = f
	l = nY
	n = nY
	o = g
	p = h
	goto c
dD:
	vZ = m.Env.PyObject_SetItem(m, b, k9, ap)
	a = m.M
	la = vZ
	goto dE
dF:
	lc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lc {
		goto ba
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ld
	if ld != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ba:
	eD = 0
	eE = 360
	cG = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[178])))
	v1 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[95])))
	v2 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[60])))
	v3 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[179])))
	bM = Fn12023(m, cG+862400, eD, v0, v1, v2, v3)
	a = m.M
	if bM == eD {
		f = eE
		g = b
		h = eD
		goto b
	}
	v4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bM
	le = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = le
	v5 = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[180])))
	bc = Fn12026(m, v6, c+52, -2147483647)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < lf {
		goto bb
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = lg
	if lg != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bb:
	if bc == 0 {
		f = eE
		g = b
		h = le
		goto b
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v8 = m.G11
	v9 = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[181])))
	if v7 != v8 {
		goto dG
	}
	wa = m.Env.PyDict_SetItem(m, b, lh, bc)
	a = m.M
	li = wa
dH:
	lj = 0
	if lj <= li {
		goto dI
	}
	k = eE
	l = lj
	n = 0
	o = b
	p = bc
	goto c
dG:
	wb = m.Env.PyObject_SetItem(m, b, lh, bc)
	a = m.M
	li = wb
	goto dH
dI:
	lk = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lk {
		goto bc
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ll
	if ll != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bc:
	eF = 0
	eG = 364
	cH = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[182])))
	wd = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[95])))
	we = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[60])))
	wf = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[183])))
	bN = Fn12023(m, cH+862416, eF, wc, wd, we, wf)
	a = m.M
	if bN == eF {
		f = eG
		g = b
		h = eF
		goto b
	}
	wg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bN
	lm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lm
	wh = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[180])))
	bd = Fn12026(m, wi, c+52, -2147483647)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ln {
		goto bd
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = lo
	if lo != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bd:
	if bd == 0 {
		f = eG
		g = b
		h = lm
		goto b
	}
	wj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wk = m.G11
	wl = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[184])))
	if wj != wk {
		goto dJ
	}
	wm = m.Env.PyDict_SetItem(m, b, lp, bd)
	a = m.M
	lq = wm
dK:
	lr = 0
	if lr <= lq {
		goto dL
	}
	k = eG
	l = lr
	n = 0
	o = b
	p = bd
	goto c
dJ:
	wn = m.Env.PyObject_SetItem(m, b, lp, bd)
	a = m.M
	lq = wn
	goto dK
dL:
	ls = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ls {
		goto be
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lt
	if lt != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
be:
	eH = 0
	eI = 368
	cI = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[185])))
	wp = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[95])))
	wq = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[60])))
	wr = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[186])))
	bO = Fn12023(m, cI+862432, eH, wo, wp, wq, wr)
	a = m.M
	if bO == eH {
		f = eI
		g = b
		h = eH
		goto b
	}
	ws = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bO
	lu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lu
	wt = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[180])))
	be = Fn12026(m, wu, c+52, -2147483647)
	a = m.M
	lv = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < lv {
		goto bf
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = lw
	if lw != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bf:
	if be == 0 {
		f = eI
		g = b
		h = lu
		goto b
	}
	wv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ww = m.G11
	wx = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[187])))
	if wv != ww {
		goto dM
	}
	wy = m.Env.PyDict_SetItem(m, b, lx, be)
	a = m.M
	ly = wy
dN:
	lz = 0
	if lz <= ly {
		goto dO
	}
	k = eI
	l = lz
	n = 0
	o = b
	p = be
	goto c
dM:
	wz = m.Env.PyObject_SetItem(m, b, lx, be)
	a = m.M
	ly = wz
	goto dN
dO:
	lA = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lA {
		goto bg
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = lB
	if lB != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bg:
	eJ = 0
	eK = 372
	cJ = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[188])))
	wB = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[95])))
	wC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[60])))
	wD = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[189])))
	bP = Fn12023(m, cJ+862448, eJ, wA, wB, wC, wD)
	a = m.M
	if bP == eJ {
		f = eK
		g = b
		h = eJ
		goto b
	}
	wE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bP
	lC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lC
	wF = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[180])))
	bf = Fn12026(m, wG, c+52, -2147483647)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < lD {
		goto bh
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = lE
	if lE != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bh:
	if bf == 0 {
		f = eK
		g = b
		h = lC
		goto b
	}
	wH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wI = m.G11
	wJ = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[190])))
	if wH != wI {
		goto dP
	}
	wK = m.Env.PyDict_SetItem(m, b, lF, bf)
	a = m.M
	lG = wK
dQ:
	lH = 0
	if lH <= lG {
		goto dR
	}
	k = eK
	l = lH
	n = 0
	o = b
	p = bf
	goto c
dP:
	wL = m.Env.PyObject_SetItem(m, b, lF, bf)
	a = m.M
	lG = wL
	goto dQ
dR:
	lI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lI {
		goto bi
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = lJ
	if lJ != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bi:
	eL = 0
	eM = 376
	cK = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[191])))
	wN = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[95])))
	wO = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[60])))
	wP = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[192])))
	bQ = Fn12023(m, cK+862464, eL, wM, wN, wO, wP)
	a = m.M
	if bQ == eL {
		f = eM
		g = b
		h = eL
		goto b
	}
	wQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bQ
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lK
	wR = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[180])))
	bg = Fn12026(m, wS, c+52, -2147483647)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < lL {
		goto bj
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = lM
	if lM != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bj:
	if bg == 0 {
		f = eM
		g = b
		h = lK
		goto b
	}
	wT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wU = m.G11
	wV = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[193])))
	if wT != wU {
		goto dS
	}
	wW = m.Env.PyDict_SetItem(m, b, lN, bg)
	a = m.M
	lO = wW
dT:
	lP = 0
	if lP <= lO {
		goto dU
	}
	k = eM
	l = lP
	n = 0
	o = b
	p = bg
	goto c
dS:
	wX = m.Env.PyObject_SetItem(m, b, lN, bg)
	a = m.M
	lO = wX
	goto dT
dU:
	lQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < lQ {
		goto bk
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = lR
	if lR != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bk:
	eN = 0
	lS = 380
	cL = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[194])))
	wZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[95])))
	w0 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[60])))
	w1 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[195])))
	aq = Fn12023(m, cL+862480, eN, wY, wZ, w0, w1)
	a = m.M
	if aq == eN {
		f = lS
		g = b
		h = eN
		goto b
	}
	w2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w4 = m.G11
	w5 = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[196])))
	if w3 != w4 {
		goto dV
	}
	w6 = m.Env.PyDict_SetItem(m, b, lT, aq)
	a = m.M
	lU = w6
dW:
	lV = 0
	if lV <= lU {
		goto dX
	}
	k = lS
	l = lV
	n = 0
	o = b
	p = aq
	goto c
dV:
	w7 = m.Env.PyObject_SetItem(m, b, lT, aq)
	a = m.M
	lU = w7
	goto dW
dX:
	lW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lW {
		goto bl
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lX
	if lX != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bl:
	eO = 0
	lY = 385
	cM = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[197])))
	w9 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[95])))
	xa = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[60])))
	xb = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[198])))
	ar = Fn12023(m, cM+862496, eO, w8, w9, xa, xb)
	a = m.M
	if ar == eO {
		f = lY
		g = b
		h = eO
		goto b
	}
	xc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	xd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xe = m.G11
	xf = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[199])))
	if xd != xe {
		goto dY
	}
	xg = m.Env.PyDict_SetItem(m, b, lZ, ar)
	a = m.M
	l1 = xg
dZ:
	l2 = 0
	if l2 <= l1 {
		goto d0
	}
	k = lY
	l = l2
	n = 0
	o = b
	p = ar
	goto c
dY:
	xh = m.Env.PyObject_SetItem(m, b, lZ, ar)
	a = m.M
	l1 = xh
	goto dZ
d0:
	l3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < l3 {
		goto bm
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = l4
	if l4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bm:
	eP = 0
	l5 = 389
	cN = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[200])))
	xj = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[95])))
	xk = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[60])))
	xl = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[201])))
	as = Fn12023(m, cN+862512, eP, xi, xj, xk, xl)
	a = m.M
	if as == eP {
		f = l5
		g = b
		h = eP
		goto b
	}
	xm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	xn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xo = m.G11
	xp = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[202])))
	if xn != xo {
		goto d1
	}
	xq = m.Env.PyDict_SetItem(m, b, l6, as)
	a = m.M
	l7 = xq
d2:
	l8 = 0
	if l8 <= l7 {
		goto d3
	}
	k = l5
	l = l8
	n = 0
	o = b
	p = as
	goto c
d1:
	xr = m.Env.PyObject_SetItem(m, b, l6, as)
	a = m.M
	l7 = xr
	goto d2
d3:
	l9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < l9 {
		goto bn
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ma
	if ma != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bn:
	eQ = 0
	mb = 392
	cO = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[203])))
	xt = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[95])))
	xu = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[60])))
	xv = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[204])))
	at = Fn12023(m, cO+862528, eQ, xs, xt, xu, xv)
	a = m.M
	if at == eQ {
		f = mb
		g = b
		h = eQ
		goto b
	}
	xw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	xx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xy = m.G11
	xz = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[205])))
	if xx != xy {
		goto d4
	}
	xA = m.Env.PyDict_SetItem(m, b, mc, at)
	a = m.M
	md = xA
d5:
	me = 0
	if me <= md {
		goto d6
	}
	k = mb
	l = me
	n = 0
	o = b
	p = at
	goto c
d4:
	xB = m.Env.PyObject_SetItem(m, b, mc, at)
	a = m.M
	md = xB
	goto d5
d6:
	mf = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < mf {
		goto bo
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = mg
	if mg != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bo:
	eR = 0
	mh = 395
	cP = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[206])))
	xD = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[95])))
	xE = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[60])))
	xF = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[207])))
	au = Fn12023(m, cP+862544, eR, xC, xD, xE, xF)
	a = m.M
	if au == eR {
		f = mh
		g = b
		h = eR
		goto b
	}
	xG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	xH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xI = m.G11
	xJ = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[208])))
	if xH != xI {
		goto d7
	}
	xK = m.Env.PyDict_SetItem(m, b, mi, au)
	a = m.M
	mj = xK
d8:
	mk = 0
	if mk <= mj {
		goto d9
	}
	k = mh
	l = mk
	n = 0
	o = b
	p = au
	goto c
d7:
	xL = m.Env.PyObject_SetItem(m, b, mi, au)
	a = m.M
	mj = xL
	goto d8
d9:
	ml = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ml {
		goto bp
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mm
	if mm != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bp:
	eS = 0
	mn = 398
	cQ = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[209])))
	xN = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[95])))
	xO = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[60])))
	xP = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[210])))
	av = Fn12023(m, cQ+862560, eS, xM, xN, xO, xP)
	a = m.M
	if av == eS {
		f = mn
		g = b
		h = eS
		goto b
	}
	xQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	xR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xS = m.G11
	xT = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[211])))
	if xR != xS {
		goto ea
	}
	xU = m.Env.PyDict_SetItem(m, b, mo, av)
	a = m.M
	mp = xU
eb:
	mq = 0
	if mq <= mp {
		goto ec
	}
	k = mn
	l = mq
	n = 0
	o = b
	p = av
	goto c
ea:
	xV = m.Env.PyObject_SetItem(m, b, mo, av)
	a = m.M
	mp = xV
	goto eb
ec:
	mr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < mr {
		goto bq
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ms
	if ms != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bq:
	eT = 0
	mt = 401
	cR = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[212])))
	xX = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[95])))
	xY = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[60])))
	xZ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[213])))
	aw = Fn12023(m, cR+862576, eT, xW, xX, xY, xZ)
	a = m.M
	if aw == eT {
		f = mt
		g = b
		h = eT
		goto b
	}
	x0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	x1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x2 = m.G11
	x3 = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[214])))
	if x1 != x2 {
		goto ed
	}
	x4 = m.Env.PyDict_SetItem(m, b, mu, aw)
	a = m.M
	mv = x4
ee:
	mw = 0
	if mw <= mv {
		goto ef
	}
	k = mt
	l = mw
	n = 0
	o = b
	p = aw
	goto c
ed:
	x5 = m.Env.PyObject_SetItem(m, b, mu, aw)
	a = m.M
	mv = x5
	goto ee
ef:
	mx = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < mx {
		goto br
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = my
	if my != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
br:
	eU = 0
	mz = 404
	cS = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[215])))
	x7 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[95])))
	x8 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[60])))
	x9 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[216])))
	ax = Fn12023(m, cS+862592, eU, x6, x7, x8, x9)
	a = m.M
	if ax == eU {
		f = mz
		g = b
		h = eU
		goto b
	}
	ya = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	yb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yc = m.G11
	yd = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[217])))
	if yb != yc {
		goto eg
	}
	ye = m.Env.PyDict_SetItem(m, b, mA, ax)
	a = m.M
	mB = ye
eh:
	mC = 0
	if mC <= mB {
		goto ei
	}
	k = mz
	l = mC
	n = 0
	o = b
	p = ax
	goto c
eg:
	yf = m.Env.PyObject_SetItem(m, b, mA, ax)
	a = m.M
	mB = yf
	goto eh
ei:
	mD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mD {
		goto bs
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mE
	if mE != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bs:
	eV = 0
	mF = 410
	cT = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[218])))
	yh = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[95])))
	yi = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[60])))
	yj = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[219])))
	ay = Fn12023(m, cT+862608, eV, yg, yh, yi, yj)
	a = m.M
	if ay == eV {
		f = mF
		g = b
		h = eV
		goto b
	}
	yk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	yl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ym = m.G11
	yn = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[220])))
	if yl != ym {
		goto ej
	}
	yo = m.Env.PyDict_SetItem(m, b, mG, ay)
	a = m.M
	mH = yo
ek:
	mI = 0
	if mI <= mH {
		goto el
	}
	k = mF
	l = mI
	n = 0
	o = b
	p = ay
	goto c
ej:
	yp = m.Env.PyObject_SetItem(m, b, mG, ay)
	a = m.M
	mH = yp
	goto ek
el:
	mJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < mJ {
		goto bt
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = mK
	if mK != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bt:
	eW = 0
	mL = 413
	cU = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[221])))
	yr = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[95])))
	ys = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[60])))
	yt = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[222])))
	az = Fn12023(m, cU+862624, eW, yq, yr, ys, yt)
	a = m.M
	if az == eW {
		f = mL
		g = b
		h = eW
		goto b
	}
	yu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	yv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yw = m.G11
	yx = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[223])))
	if yv != yw {
		goto em
	}
	yy = m.Env.PyDict_SetItem(m, b, mM, az)
	a = m.M
	mN = yy
en:
	mO = 0
	if mO <= mN {
		goto eo
	}
	k = mL
	l = mO
	n = 0
	o = b
	p = az
	goto c
em:
	yz = m.Env.PyObject_SetItem(m, b, mM, az)
	a = m.M
	mN = yz
	goto en
eo:
	mP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < mP {
		goto bu
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = mQ
	if mQ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bu:
	eX = 0
	mR = 421
	cV = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[224])))
	yB = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[95])))
	yC = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[60])))
	yD = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[225])))
	aA = Fn12023(m, cV+862640, eX, yA, yB, yC, yD)
	a = m.M
	if aA == eX {
		f = mR
		g = b
		h = eX
		goto b
	}
	yE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	yF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yG = m.G11
	yH = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[90])))
	if yF != yG {
		goto ep
	}
	yI = m.Env.PyDict_SetItem(m, b, mS, aA)
	a = m.M
	mT = yI
eq:
	mU = 0
	if mU <= mT {
		goto er
	}
	k = mR
	l = mU
	n = 0
	o = b
	p = aA
	goto c
ep:
	yJ = m.Env.PyObject_SetItem(m, b, mS, aA)
	a = m.M
	mT = yJ
	goto eq
er:
	mV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mV {
		goto bv
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mW
	if mW != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bv:
	eY = 0
	mX = 430
	cW = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[226])))
	yL = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[95])))
	yM = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[60])))
	yN = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[227])))
	aB = Fn12023(m, cW+862656, eY, yK, yL, yM, yN)
	a = m.M
	if aB == eY {
		f = mX
		g = b
		h = eY
		goto b
	}
	yO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	yP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yQ = m.G11
	yR = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[228])))
	if yP != yQ {
		goto es
	}
	yS = m.Env.PyDict_SetItem(m, b, mY, aB)
	a = m.M
	mZ = yS
et:
	m0 = 0
	if m0 <= mZ {
		goto eu
	}
	k = mX
	l = m0
	n = 0
	o = b
	p = aB
	goto c
es:
	yT = m.Env.PyObject_SetItem(m, b, mY, aB)
	a = m.M
	mZ = yT
	goto et
eu:
	m1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < m1 {
		goto bw
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = m2
	if m2 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bw:
	eZ = 0
	m3 = 433
	cX = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[229])))
	yV = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[95])))
	yW = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[60])))
	yX = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[230])))
	aC = Fn12023(m, cX+862672, eZ, yU, yV, yW, yX)
	a = m.M
	if aC == eZ {
		f = m3
		g = b
		h = eZ
		goto b
	}
	yY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y0 = m.G11
	y1 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[231])))
	if yZ != y0 {
		goto ev
	}
	y2 = m.Env.PyDict_SetItem(m, b, m4, aC)
	a = m.M
	m5 = y2
ew:
	m6 = 0
	if m6 <= m5 {
		goto ex
	}
	k = m3
	l = m6
	n = 0
	o = b
	p = aC
	goto c
ev:
	y3 = m.Env.PyObject_SetItem(m, b, m4, aC)
	a = m.M
	m5 = y3
	goto ew
ex:
	m7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < m7 {
		goto bx
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = m8
	if m8 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bx:
	e0 = 0
	m9 = 436
	cY = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[232])))
	y5 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[95])))
	y6 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[60])))
	y7 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[233])))
	aD = Fn12023(m, cY+862688, e0, y4, y5, y6, y7)
	a = m.M
	if aD == e0 {
		f = m9
		g = b
		h = e0
		goto b
	}
	y8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	za = m.G11
	zb = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(zb)+uint32(_consts[234])))
	if y9 != za {
		goto ey
	}
	zc = m.Env.PyDict_SetItem(m, b, na, aD)
	a = m.M
	nb = zc
ez:
	nc = 0
	if nc <= nb {
		goto eA
	}
	k = m9
	l = nc
	n = 0
	o = b
	p = aD
	goto c
ey:
	zd = m.Env.PyObject_SetItem(m, b, na, aD)
	a = m.M
	nb = zd
	goto ez
eA:
	nd = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nd {
		goto by
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ne
	if ne != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
by:
	e1 = 0
	nf = 440
	cZ = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[235])))
	zf = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[95])))
	zg = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[60])))
	zh = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[236])))
	aE = Fn12023(m, cZ+862704, e1, ze, zf, zg, zh)
	a = m.M
	if aE == e1 {
		f = nf
		g = b
		h = e1
		goto b
	}
	zi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	zj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zk = m.G11
	zl = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[237])))
	if zj != zk {
		goto eB
	}
	zm = m.Env.PyDict_SetItem(m, b, ng, aE)
	a = m.M
	nh = zm
eC:
	ni = 0
	if ni <= nh {
		goto eD
	}
	k = nf
	l = ni
	n = 0
	o = b
	p = aE
	goto c
eB:
	zn = m.Env.PyObject_SetItem(m, b, ng, aE)
	a = m.M
	nh = zn
	goto eC
eD:
	nj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < nj {
		goto bz
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = nk
	if nk != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bz:
	e2 = 0
	nl = 443
	c0 = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[238])))
	zp = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[95])))
	zq = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[60])))
	zr = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[239])))
	aF = Fn12023(m, c0+862720, e2, zo, zp, zq, zr)
	a = m.M
	if aF == e2 {
		f = nl
		g = b
		h = e2
		goto b
	}
	zs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	zt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zu = m.G11
	zv = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[240])))
	if zt != zu {
		goto eE
	}
	zw = m.Env.PyDict_SetItem(m, b, nm, aF)
	a = m.M
	nn = zw
eF:
	no = 0
	if no <= nn {
		goto eG
	}
	k = nl
	l = no
	n = 0
	o = b
	p = aF
	goto c
eE:
	zx = m.Env.PyObject_SetItem(m, b, nm, aF)
	a = m.M
	nn = zx
	goto eF
eG:
	np = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < np {
		goto bA
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = nq
	if nq != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bA:
	zy = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[240])))
	nr = m.Env.PyObject_GetItem(m, b, zz)
	a = m.M
	if nr != 0 {
		bh = nr
		goto bB
	}
	zA = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	zB = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[240])))
	ns = Fn12025(m, zB)
	a = m.M
	if ns != 0 {
		bh = ns
		goto bB
	}
	aG = 447
	aH = 0
	aI = b
	goto l
bB:
	zC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zD = m.G11
	zE = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[241])))
	if zC != zD {
		goto eH
	}
	zF = m.Env.PyDict_SetItem(m, b, nt, bh)
	a = m.M
	nu = zF
eI:
	nv = 0
	if nv <= nu {
		goto eJ
	}
	k = 447
	l = 0
	n = nv
	o = b
	p = bh
	goto c
eH:
	zG = m.Env.PyObject_SetItem(m, b, nt, bh)
	a = m.M
	nu = zG
	goto eI
eJ:
	nw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < nw {
		goto bC
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = nx
	if nx != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bC:
	e3 = 0
	e4 = 449
	c1 = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[242])))
	zI = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[95])))
	zJ = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[60])))
	zK = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[243])))
	bR = Fn12023(m, c1+862736, e3, zH, zI, zJ, zK)
	a = m.M
	if bR == e3 {
		f = e4
		g = b
		h = e3
		goto b
	}
	zL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bR
	ny = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ny
	zM = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[180])))
	bi = Fn12026(m, zN, c+52, -2147483647)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nz {
		goto bD
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = nA
	if nA != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bD:
	if bi == 0 {
		f = e4
		g = b
		h = ny
		goto b
	}
	zO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zP = m.G11
	zQ = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[244])))
	if zO != zP {
		goto eK
	}
	zR = m.Env.PyDict_SetItem(m, b, nB, bi)
	a = m.M
	nC = zR
eL:
	nD = 0
	if nD <= nC {
		goto eM
	}
	k = e4
	l = nD
	n = 0
	o = b
	p = bi
	goto c
eK:
	zS = m.Env.PyObject_SetItem(m, b, nB, bi)
	a = m.M
	nC = zS
	goto eL
eM:
	nE = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < nE {
		goto bE
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = nF
	if nF != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bE:
	nG = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[63])))
	zU = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[92])))
	nH = 207
	zV = m.G8
	bj = Fn12027(m, zV, zU, zT, b)
	a = m.M
	if bj == 0 {
		aG = nH
		aH = 0
		aI = b
		goto l
	}
	zW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	nI = 0
	nJ = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[60])))
	zY = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[92])))
	zZ = m.Env.PyDict_SetItem(m, zX, zY, bj)
	a = m.M
	if !(nI <= zZ) {
		k = nH
		l = nI
		n = 0
		o = b
		p = bj
		goto c
	}
	nK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nK {
		goto bF
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = nL
	if nL != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bF:
	nM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < nM {
		goto bG
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = nN
	if nN != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bG:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		goto e
	}
	nO = 0
	do = 1
	nP = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[245])))
	z1 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[246])))
	z2 = m.Env.PyDict_SetItem(m, N, z0, z1)
	a = m.M
	if z2 < nO {
		f = do
		g = N
		h = nO
		goto b
	}
	nQ = 0
	nR = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[247])))
	z4 = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[248])))
	z5 = m.Env.PyDict_SetItem(m, N, z3, z4)
	a = m.M
	if z5 < nQ {
		f = do
		g = N
		h = nQ
		goto b
	}
	nS = 0
	nT = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[249])))
	z7 = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[250])))
	z8 = m.Env.PyDict_SetItem(m, N, z6, z7)
	a = m.M
	if z8 < nS {
		f = do
		g = N
		h = nS
		goto b
	}
	nU = 0
	nV = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[60])))
	Aa = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[251])))
	Ab = m.Env.PyDict_SetItem(m, z9, Aa, N)
	a = m.M
	if Ab < nU {
		f = do
		g = N
		h = nU
		goto b
	}
	nW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < nW {
		goto h
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = nX
	if nX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto h
bT:
	Aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if Aj != 0 {
		goto h
	}
	Ak = m.G1
	Al = m.G3
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	m.Env.PyErr_SetString(m, Am, Ak+46156)
	a = m.M
	goto h
bR:
	oX = 0
	goto bS
}
