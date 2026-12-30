//go:build !arm64 && !amd64

package p24

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p23"
	"unsafe"
)

func Fn595(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c <= b {
		goto a
	}
	if b <= c>>1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e+b<<2))) = l1
	return 0
a:
	f = m.Env.PyList_Append(m, l0, l1)
	a = m.M
	return f
}
func Fn2980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var iw, s2, b, e, ix, iy, s3, ga, s4, cI, iz, iA, s5, s6, s7, iB int32
	var aZ, s8, iC, s9, iD, ta, tb, cJ, ae, iE, iF, tc, iG, td, iH, te int32
	var tf, eT, cK, aw, ax, iI, tg, gb, th, cL, iJ, iK, ti, tj, tk, iL int32
	var a0, tl, iM, tm, iN, tn, to, cM, af, iO, iP, tp, iQ, tq, iR, tr int32
	var ts, eU, eV, aI, ay, iS, tt, gc, tu, cN, iT, iU, tv, tw, tx, iV int32
	var a1, ty, iW, tz, iX, tA, tB, cO, ab, iY, iZ, tC, i0, tD, i1, tE int32
	var tF, eW, gd, a2, ag, i2, tG, ge, tH, cP, i3, i4, tI, tJ, tK, i5 int32
	var a3, tL, i6, tM, i7, tN, tO, cQ, ah, i8, i9, tP, ja, tQ, jb, tR int32
	var tS, eX, jc, eY, eZ, e0, e1, e2, e3, e4, az, cR, aA, c, ai, e5 int32
	var gf, jd, je, tT, aF, cS, aB, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, aS, aT, gg, tU, x, jf, jg, tV, tW, jh, ji, e6, jj int32
	var tX, jk, gh, jl, jm, cT, tY, tZ, t0, t1, gi, jn, jo, jp, t2, t3 int32
	var t4, e7, jq, gj, jr, js, gk, jt, cU, cV, ju, jv, jw, aJ, jx, jy int32
	var t5, gl, b6, cW, jz, t6, t7, jA, jB, jC, jD, jE, g, d, jF, jG int32
	var jH, jI, jJ, t8, t9, jK, jL, jM, jN, jO, e8, ua, jP, gm, e9, h int32
	var jQ, jR, fa, fb, fc, aG, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var bn, bP, ub, uc, jS, ud, gn, jT, gp, jU, gq, jV, gr, jW, jX, ue int32
	var uf, ug, jY, jZ, uh, ui, f, cX, j0, j1, uj, j2, uk, j3, ul, um int32
	var bQ, gs, gt, un, uo, up, uq, j4, ur, us, j5, aU, j6, j7, ut, uu int32
	var uv, uw, j8, j9, ka, kb, kc, kd, ux, gu, uy, cY, ke, kf, uz, uA int32
	var uB, kg, bg, uC, uD, gv, gw, kh, ki, kj, kk, cZ, b7, kl, km, l int32
	var kn, ko, kp, kq, gx, kr, ks, uE, gy, kt, uF, ku, uG, kv, uH, uI int32
	var bh, kw, uJ, kx, uK, ky, uL, uM, b8, kz, kA, kB, kC, gz, kD, uN int32
	var kE, uO, kF, uP, uQ, aL, gA, kG, kH, uR, uS, aV, kI, gB, kJ, kK int32
	var kL, uT, uU, uV, uW, kM, kN, kO, kP, kQ, uX, uY, fd, kR, gC, fe int32
	var n, kS, kT, kU, uZ, gD, u0, c0, kV, kW, u1, u2, u3, kX, aW, b9 int32
	var gE, kY, u4, u5, u6, gF, gG, kZ, k0, k1, k2, ca, k3, c1, k4, aM int32
	var k5, k6, k7, k8, k9, la, c2, lb, u7, u8, lc, ld, le, ff, u9, lf int32
	var lg, lh, va, gH, fg, fh, fi, li, o, fj, c3, vb, vc, lj, bo, at int32
	var X, Y, v, t, r, q, aN, aX, vd, ve, lk, vf, gI, ll, gJ, lm int32
	var ln, gK, gL, lo, lp, vg, vh, vi, lq, lr, gM, p, ls, lt, vj, lu int32
	var vk, lv, vl, vm, j, lw, lx, ly, vn, gN, vo, c4, lz, lA, vp, vq int32
	var vr, lB, bi, vs, lC, vt, lD, vu, vv, k, gO, lE, lF, c5, vw, lG int32
	var vx, vy, vz, gP, vA, vB, lH, vC, vD, lI, vE, fk, gQ, lJ, lK, lL int32
	var lM, c6, vF, lN, gR, gS, gT, vG, vH, gU, lO, vI, gV, vJ, vK, lP int32
	var vL, vM, vN, vO, vP, vQ, vR, lQ, vS, vT, lR, vU, gW, vV, vW, vX int32
	var vY, vZ, v0, v1, gX, v2, v3, lS, v4, v5, v6, v7, v8, v9, lT, wa int32
	var fl, wb, lU, lV, wc, wd, we, wf, wg, wh, wi, fm, wj, lW, wk, wl int32
	var lX, wm, wn, wo, wp, wq, wr, ws, lY, gY, wt, wu, cb, lZ, i, l4 int32
	var l5, wv, ww, wx, wy, l6, l7, l8, bR, l9, wz, ma, wA, mb, wB, wC int32
	var bS, wD, wE, wF, wG, mc, wH, wI, md, me, mf, bp, mg, mh, wJ, wK int32
	var wL, mi, mj, bq, mk, ml, c7, gZ, u, mm, mn, mo, wM, g0, wN, c8 int32
	var mp, mq, wO, wP, wQ, mr, bj, wR, wS, g1, g2, ms, mt, mu, mv, cc int32
	var mw, bT, mx, wT, bU, my, cd, mz, mA, mB, mC, mD, mE, mF, mG, mH int32
	var g3, au, mI, mJ, mK, wU, wV, mL, mM, fn, mN, wW, mO, g4, mP, mQ int32
	var c9, wX, wY, wZ, w0, g5, mR, mS, mT, w1, w2, w3, fo, mU, g6, mV int32
	var mW, mX, g7, da, db, mY, mZ, g8, aK, m0, m1, w4, g9, bV, dc, m2 int32
	var w5, w6, m3, m4, m5, m6, m7, Z, aa, m8, m9, na, nb, nc, w7, ha int32
	var w8, dd, nd, ne, w9, xa, xb, nf, bk, xc, xd, hb, hc, ng, nh, ni int32
	var nj, ce, nk, bW, nl, xe, bX, nm, ac, nn, no, np, nq, nr, ns, nt int32
	var nu, nv, nw, nx, ny, de, s, hd, xf, xg, xh, xi, nz, xj, nA, xk int32
	var xl, bY, nB, xm, xn, xo, nC, nD, xp, nE, xq, nF, xr, xs, aO, he int32
	var nG, nH, xt, xu, ad, nI, hf, nJ, nK, nL, xv, xw, xx, xy, nM, nN int32
	var nO, bZ, nP, nQ, nR, nS, xz, xA, df, nT, aY, nU, xB, xC, xD, nV int32
	var nW, nX, xE, xF, xG, nY, nZ, xH, n0, xI, n1, xJ, xK, aP, n2, br int32
	var xL, xM, xN, xO, n3, n4, n5, n6, n7, n8, xP, n9, xQ, oa, xR, xS int32
	var b0, ob, oc, xT, xU, xV, od, oe, of, xW, xX, xY, xZ, og, x0, x1 int32
	var oh, aH, oi, oj, x2, x3, x4, x5, ok, x6, x7, ol, aQ, om, on, x8 int32
	var x9, ya, yb, oo, op, oq, yc, or, yd, hg, ye, dg, os, ot, yf, yg int32
	var yh, ou, bl, yi, yj, hh, hi, ov, ow, ox, oy, dh, cf, oz, oA, cg int32
	var oB, oC, oD, oE, oF, oG, yk, yl, ym, oH, oI, yn, hj, yo, di, oJ int32
	var oK, oL, yp, yq, yr, hk, ys, dj, hl, oM, oN, yt, hm, yu, dk, oO int32
	var oP, yv, yw, yx, oQ, bm, yy, yz, hn, ho, oR, oS, oT, oU, dl, ch int32
	var oV, oW, ci, oX, oY, oZ, o0, o1, o2, yA, yB, yC, o3, o4, o5, yD int32
	var yE, yF, yG, o6, yH, yI, o7, aR, o8, hp, yJ, yK, o9, pa, pb, dm int32
	var b1, pc, pd, pe, yL, yM, yN, yO, pf, fp, pg, yP, yQ, ph, aC, pi int32
	var pj, dn, hq, fq, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu, pv int32
	var pw, px, py, pz, pA, pB, pC, pD, cj, ck, pE, pF, hr, hs, pG, pH int32
	var ht, hu, do, dp, dq, dr, ds, dt, pI, pJ, pK, yR, pL, pM, yS, yT int32
	var yU, pN, fr, fs, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG int32
	var hH, hI, hJ, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, hK, hL, hM int32
	var pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc, hN int32
	var hO, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr int32
	var qs, qt, qu, qv, qw, qx, qy, hP, hQ, hR, hS, hT, hU, hV, hW, hX int32
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu int32
	var qz, qA, qB, qC, yV, qD, qE, yW, yX, yY, qF, qG, qH, qI, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, qJ, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, qK, qL, qM, qN, qO, iv int32
	var qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4 int32
	var q5, q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj, rk int32
	var rl, rm, rn, ro, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, rp, y, z, A, B int32
	var C, w, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, rq, rr, ft, fu, fv, fw, fx, fy, fz, fA, fB int32
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, rs int32
	var rt, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, ea, aD, aE, av, ru, rv, rw, rx, ry int32
	var rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO int32
	var rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, eb int32
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er int32
	var es, et, eu, ev, ew, ex, r4, r5, fR, fS, b2, fT, b3, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, b4, b5, r6, r7 int32
	var r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn int32
	var so, sp, sq, sr, ss, st, su, sv, ey, ez, eA, f9, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, sw, sx, sy, sz, sA, sB int32
	var sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR int32
	var sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, eP, eQ int32
	var yZ, y0, eR, eS float64
	_, _, _, _, _, _ = t1, t4, w0, w3, yU, yY
	iw = 0
	s2 = m.G0
	b = s2 - 128
	m.G0 = b
	e = m.Env.PyList_New(m, iw)
	a = m.M
	if e != 0 {
		goto cs
	}
	ix = m.G1
	Fn2863(m, ix+16590, 168, ix+2139)
	a = m.M
	eP = b
	eQ = iw
m:
	m.G0 = eP + 128
	return eQ
cs:
	iy = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[0])))
	ga = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[1])))
	s4 = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	cI = m.Env.X_PyDict_GetItem_KnownHash(m, s3, ga, s4)
	a = m.M
	if cI == 0 {
		goto ct
	}
	iz = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < iz {
		aZ = cI
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = iz + 1
	aZ = cI
ay:
	s8 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[2])))
	s9 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(s9)+72))
	if iD == 0 {
		goto cu
	}
	ta = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, aZ, iC)
	a = m.M
	cJ = ta
cv:
	if cJ != 0 {
		goto cw
	}
	ae = 0
	hP = ae
	hQ = b
	hR = e
	hS = aZ
	hT = ae
	hU = 170
	hV = ae
	hW = ae
	hX = ae
	hY = ae
	hZ = ae
	h0 = ae
	h1 = ae
	h2 = ae
	h3 = ae
	h4 = ae
	h5 = ae
	h6 = ae
	h7 = ae
	h8 = ae
az:
	h9 = hP
	ia = hQ
	ib = hR
	ic = hS
	id = hT
	ie = hU
	ig = hV
	ih = hW
	ii = hX
	ij = hY
	ik = hZ
	il = h0
	im = h1
	in = h2
	io = h3
	ip = h4
	iq = h5
	ir = h6
	is = h7
	it = h8
	iu = 0
aA:
	qz = 0
	cl = h9
	cm = ia
	cn = qz
	co = ib
	cp = qz
	cq = ic
	cr = id
	cs = ie
	ct = ig
	cu = ih
	cv = ii
	cw = ij
	cx = ik
	cy = il
	cz = im
	cA = in
	cB = io
	cC = ip
	cD = iq
	cE = ir
	cF = is
	cG = it
	cH = iu
i:
	qJ = 0
	y = cl
	z = cm
	A = cn
	B = co
	C = cp
	w = cq
	D = cr
	E = cs
	F = ct
	G = cu
	H = cv
	I = cw
	J = cx
	K = cy
	L = cz
	N = cA
	O = cB
	P = cC
	Q = cD
	R = cE
	S = cF
	T = cG
	U = qJ
	V = qJ
	W = cH
c:
	rq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < rq {
		goto aB
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = rr
	if rr != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	if D == 0 {
		dO = y
		dP = z
		dQ = A
		dR = B
		dS = C
		dT = E
		dU = F
		dV = G
		dW = H
		dX = I
		dY = J
		dZ = K
		d0 = L
		d1 = N
		d2 = O
		d3 = P
		d4 = Q
		d5 = R
		d6 = S
		d7 = T
		d8 = U
		d9 = V
		ea = W
		goto u
	}
	ft = y
	fu = z
	fv = A
	fw = B
	fx = C
	fy = D
	fz = E
	fA = F
	fB = G
	fC = H
	fD = I
	fE = J
	fF = K
	fG = L
	fH = N
	fI = O
	fJ = P
	fK = Q
	fL = R
	fM = S
	fN = T
	fO = U
	fP = V
	fQ = W
cx:
	rs = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < rs {
		dO = ft
		dP = fu
		dQ = fv
		dR = fw
		dS = fx
		dT = fz
		dU = fA
		dV = fB
		dW = fC
		dX = fD
		dY = fE
		dZ = fF
		d0 = fG
		d1 = fH
		d2 = fI
		d3 = fJ
		d4 = fK
		d5 = fL
		d6 = fM
		d7 = fN
		d8 = fO
		d9 = fP
		ea = fQ
		goto u
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = rt
	if rt != 0 {
		dO = ft
		dP = fu
		dQ = fv
		dR = fw
		dS = fx
		dT = fz
		dU = fA
		dV = fB
		dW = fC
		dX = fD
		dY = fE
		dZ = fF
		d0 = fG
		d1 = fH
		d2 = fI
		d3 = fJ
		d4 = fK
		d5 = fL
		d6 = fM
		d7 = fN
		d8 = fO
		d9 = fP
		ea = fQ
		goto u
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
	dO = ft
	dP = fu
	dQ = fv
	dR = fw
	dS = fx
	dT = fz
	dU = fA
	dV = fB
	dW = fC
	dX = fD
	dY = fE
	dZ = fF
	d0 = fG
	d1 = fH
	d2 = fI
	d3 = fJ
	d4 = fK
	d5 = fL
	d6 = fM
	d7 = fN
	d8 = fO
	d9 = fP
	ea = fQ
u:
	if ea == 0 {
		fR = dO
		fS = dP
		b2 = dQ
		fT = dR
		b3 = dS
		fU = dT
		fV = dU
		fW = dV
		fX = dW
		fY = dX
		fZ = dY
		f0 = dZ
		f1 = d0
		f2 = d1
		f3 = d2
		f4 = d3
		f5 = d4
		f6 = d5
		f7 = d6
		f8 = d7
		b4 = d8
		b5 = d9
		goto v
	}
	eb = dO
	ec = dP
	ed = dQ
	ee = dR
	ef = dS
	eg = dT
	eh = dU
	ei = dV
	ej = dW
	ek = dX
	el = dY
	em = dZ
	en = d0
	eo = d1
	ep = d2
	eq = d3
	er = d4
	es = d5
	et = d6
	eu = d7
	ev = d8
	ew = d9
	ex = ea
aC:
	r4 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < r4 {
		fR = eb
		fS = ec
		b2 = ed
		fT = ee
		b3 = ef
		fU = eg
		fV = eh
		fW = ei
		fX = ej
		fY = ek
		fZ = el
		f0 = em
		f1 = en
		f2 = eo
		f3 = ep
		f4 = eq
		f5 = er
		f6 = es
		f7 = et
		f8 = eu
		b4 = ev
		b5 = ew
		goto v
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = r5
	if r5 != 0 {
		fR = eb
		fS = ec
		b2 = ed
		fT = ee
		b3 = ef
		fU = eg
		fV = eh
		fW = ei
		fX = ej
		fY = ek
		fZ = el
		f0 = em
		f1 = en
		f2 = eo
		f3 = ep
		f4 = eq
		f5 = er
		f6 = es
		f7 = et
		f8 = eu
		b4 = ev
		b5 = ew
		goto v
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
	fR = eb
	fS = ec
	b2 = ed
	fT = ee
	b3 = ef
	fU = eg
	fV = eh
	fW = ei
	fX = ej
	fY = ek
	fZ = el
	f0 = em
	f1 = en
	f2 = eo
	f3 = ep
	f4 = eq
	f5 = er
	f6 = es
	f7 = et
	f8 = eu
	b4 = ev
	b5 = ew
v:
	if b2 == 0 {
		goto w
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < r6 {
		goto w
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = r7
	if r7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
w:
	if b3 == 0 {
		goto x
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < r8 {
		goto x
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = r9
	if r9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
x:
	if b5 == 0 {
		goto y
	}
	sa = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < sa {
		goto y
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = sb
	if sb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
y:
	if b4 == 0 {
		goto z
	}
	sc = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < sc {
		goto z
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = sd
	if sd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
z:
	se = m.G1
	Fn2863(m, se+16590, fU, se+2139)
	a = m.M
	sf = fR
	sg = fS
	sh = fT
	si = fV
	sj = fW
	sk = fX
	sl = fY
	sm = fZ
	sn = f0
	so = f1
	sp = f2
	sq = f3
	sr = f4
	ss = f5
	st = f6
	su = f7
	sv = f8
cy:
	ey = sf
	ez = sg
	eA = 0
	f9 = sh
	eB = si
	eC = sj
	eD = sk
	eE = sl
	eF = sm
	eG = sn
	eH = so
	eI = sp
	eJ = sq
	eK = sr
	eL = ss
	eM = st
	eN = su
	eO = sv
cz:
	sw = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < sw {
		goto aD
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = sx
	if sx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
aD:
	if eB == 0 {
		goto A
	}
	sy = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < sy {
		goto A
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = sz
	if sz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
A:
	if eC == 0 {
		goto B
	}
	sA = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < sA {
		goto B
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = sB
	if sB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
B:
	if eD == 0 {
		goto C
	}
	sC = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < sC {
		goto C
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = sD
	if sD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
C:
	if ey == 0 {
		goto D
	}
	sE = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < sE {
		goto D
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = sF
	if sF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
D:
	if eE == 0 {
		goto E
	}
	sG = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < sG {
		goto E
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = sH
	if sH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
E:
	if eF == 0 {
		goto F
	}
	sI = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < sI {
		goto F
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = sJ
	if sJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
F:
	if eG == 0 {
		goto G
	}
	sK = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < sK {
		goto G
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = sL
	if sL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
G:
	if eH == 0 {
		goto H
	}
	sM = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < sM {
		goto H
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = sN
	if sN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
H:
	if eI == 0 {
		goto I
	}
	sO = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < sO {
		goto I
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = sP
	if sP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
I:
	if eJ == 0 {
		goto J
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < sQ {
		goto J
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = sR
	if sR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
J:
	if eK == 0 {
		goto K
	}
	sS = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < sS {
		goto K
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = sT
	if sT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
K:
	if eL == 0 {
		goto L
	}
	sU = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < sU {
		goto L
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = sV
	if sV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
L:
	if eM == 0 {
		goto M
	}
	sW = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < sW {
		goto M
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = sX
	if sX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
M:
	if eN == 0 {
		goto N
	}
	sY = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < sY {
		goto N
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = sZ
	if sZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
N:
	if eO == 0 {
		eP = ez
		eQ = eA
		goto m
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < s0 {
		eP = ez
		eQ = eA
		goto m
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = s1
	if s1 != 0 {
		eP = ez
		eQ = eA
		goto m
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
	eP = ez
	eQ = eA
	goto m
aE:
	r3 = 0
	eb = rL
	ec = b
	ed = rM
	ee = e
	ef = rN
	eg = rO
	eh = rP
	ei = rQ
	ej = rR
	ek = rS
	el = rT
	em = rU
	en = rV
	eo = rW
	ep = rX
	eq = rY
	er = rZ
	es = r0
	et = r1
	eu = r2
	ev = r3
	ew = r3
	ex = aw
	goto aC
aF:
	rL = ru
	rM = rv
	rN = 0
	rO = rw
	rP = rx
	rQ = ry
	rR = rz
	rS = rA
	rT = rB
	rU = rC
	rV = rD
	rW = rE
	rX = rF
	rY = rG
	rZ = rH
	r0 = rI
	r1 = rJ
	r2 = rK
	goto aE
aG:
	av = 0
	ru = av
	rv = av
	rw = 171
	rx = av
	ry = av
	rz = av
	rA = av
	rB = av
	rC = av
	rD = av
	rE = av
	rF = av
	rG = av
	rH = av
	rI = av
	rJ = av
	rK = av
	goto aF
aH:
	aE = 0
	ru = aE
	rv = aI
	rw = 172
	rx = aE
	ry = aE
	rz = aE
	rA = aE
	rB = aE
	rC = aE
	rD = aE
	rE = aE
	rF = aE
	rG = aE
	rH = aE
	rI = aE
	rJ = aE
	rK = aE
	goto aF
aI:
	aD = 0
	rL = aD
	rM = aI
	rN = a2
	rO = 173
	rP = aD
	rQ = aD
	rR = aD
	rS = aD
	rT = aD
	rU = aD
	rV = aD
	rW = aD
	rX = aD
	rY = aD
	rZ = aD
	r0 = aD
	r1 = aD
	r2 = aD
	goto aE
e:
	rp = 0
	y = bs
	z = bt
	A = bu
	B = bv
	C = rp
	w = bw
	D = bx
	E = by
	F = bz
	G = bA
	H = bB
	I = bC
	J = bD
	K = bE
	L = bF
	N = bG
	O = bH
	P = bI
	Q = bJ
	R = bK
	S = bL
	T = bM
	U = rp
	V = bN
	W = bO
	goto c
aJ:
	bs = q3
	bt = q4
	bu = 0
	bv = q5
	bw = q6
	bx = q7
	by = q8
	bz = q9
	bA = ra
	bB = rb
	bC = rc
	bD = rd
	bE = re
	bF = rf
	bG = rg
	bH = rh
	bI = ri
	bJ = rj
	bK = rk
	bL = rl
	bM = rm
	bN = rn
	bO = ro
	goto e
aK:
	q3 = qK
	q4 = qL
	q5 = qM
	q6 = iv
	q7 = qN
	q8 = qO
	q9 = iv
	ra = qP
	rb = qQ
	rc = q2
	rd = q1
	re = q0
	rf = qZ
	rg = qR
	rh = qS
	ri = qT
	rj = qU
	rk = qV
	rl = qW
	rm = qX
	rn = qY
	ro = 0
	goto aJ
j:
	qK = dv
	qL = du
	qM = dw
	qN = dx
	qO = dy
	iv = dz
	qP = dA
	qQ = dB
	qR = dC
	qS = dD
	qT = dE
	qU = dF
	qV = dG
	qW = dH
	qX = dI
	qY = dJ
	qZ = dK
	q0 = dL
	q1 = dM
	q2 = dN
	goto aK
aL:
	cl = a4
	cm = b
	cn = qG
	co = e
	cp = b6
	cq = c
	cr = qH
	cs = jw
	ct = c
	cu = aT
	cv = aS
	cw = bf
	cx = be
	cy = bd
	cz = bc
	cA = a5
	cB = a6
	cC = a7
	cD = a8
	cE = a9
	cF = ba
	cG = bb
	cH = qI
	goto i
aM:
	qB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < qB {
		goto aN
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = qC
	if qC != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aN:
	yV = Fn2964(m)
	a = m.M
	if yV != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qA
	qD = m.G1
	if b6 != 0 {
		goto cB
	}
	qE = 24961
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qD + qE
	yW = m.G24
	yX = *(*int32)(unsafe.Add(a, uint32(yW)))
	yY = m.Env.PyErr_Format(m, yX, qD+48057, b+80)
	a = m.M
cA:
	qF = 0
	qG = qF
	qH = 0
	qI = qF
	goto aL
aO:
	du = b
	dv = qk
	dw = e
	dx = ql
	dy = qm
	dz = c
	dA = d
	dB = g
	dC = qn
	dD = qo
	dE = qp
	dF = qq
	dG = qr
	dH = qs
	dI = qt
	dJ = qu
	dK = qv
	dL = qw
	dM = qx
	dN = qy
	goto j
aP:
	qK = f
	qL = b
	qM = e
	qN = gt
	qO = qj
	iv = c
	qP = d
	qQ = g
	qR = ak
	qS = al
	qT = am
	qU = an
	qV = ao
	qW = ap
	qX = aq
	qY = h
	qZ = ar
	q0 = as
	q1 = aj
	q2 = aG
	goto aK
aQ:
	qj = 179
	goto aP
aR:
	qi = 0
	bs = f
	bt = b
	bu = gx
	bv = e
	bw = c
	bx = qi
	by = qf
	bz = c
	bA = d
	bB = g
	bC = qg
	bD = qh
	bE = as
	bF = ar
	bG = ak
	bH = al
	bI = am
	bJ = an
	bK = ao
	bL = ap
	bM = aq
	bN = h
	bO = qi
	goto e
aS:
	qf = qd
	qg = qe
	qh = aj
	goto aR
O:
	qd = hO
	qe = l
	goto aS
aT:
	qf = 185
	qg = l
	qh = n
	goto aR
aU:
	hN = 0
	y = f
	z = b
	A = hN
	B = e
	C = hN
	w = c
	D = p3
	E = 185
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p4
	L = p5
	N = p6
	O = p7
	P = p8
	Q = p9
	R = qa
	S = qb
	T = qc
	U = c2
	V = h
	W = hN
	goto c
aV:
	p2 = 0
	y = f
	z = b
	A = p2
	B = e
	C = p2
	w = c
	D = o
	E = pY
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = pZ
	N = p0
	O = X
	P = Y
	Q = v
	R = t
	S = r
	T = q
	U = c2
	V = h
	W = p1
	goto c
P:
	pY = hK
	pZ = hL
	p0 = hM
	p1 = 0
	goto aV
aW:
	hK = 187
	hL = j
	hM = at
	goto P
aX:
	pX = 0
	y = f
	z = b
	A = pW
	B = e
	C = pX
	w = c
	D = o
	E = gO
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = at
	O = X
	P = Y
	Q = v
	R = t
	S = r
	T = q
	U = c2
	V = h
	W = pX
	goto c
aY:
	hK = 192
	hL = j
	hM = u
	goto P
aZ:
	y = f
	z = b
	A = pP
	B = e
	C = pQ
	w = c
	D = o
	E = pR
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = u
	O = pS
	P = pT
	Q = pU
	R = t
	S = r
	T = q
	U = 0
	V = h
	W = pV
	goto c
Q:
	pO = 0
	y = f
	z = b
	A = pO
	B = e
	C = hv
	w = c
	D = hw
	E = hx
	F = c
	G = d
	H = g
	I = hy
	J = hz
	K = hA
	L = hB
	N = hC
	O = hD
	P = hE
	Q = hF
	R = hG
	S = hH
	T = hI
	U = pO
	V = h
	W = hJ
	goto c
n:
	bs = f
	bt = b
	bu = au
	bv = e
	bw = c
	bx = o
	by = fr
	bz = c
	bA = d
	bB = g
	bC = l
	bD = n
	bE = p
	bF = j
	bG = u
	bH = X
	bI = Y
	bJ = v
	bK = t
	bL = r
	bM = q
	bN = h
	bO = fs
	goto e
a0:
	pJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < pJ {
		goto a1
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = pK
	if pK != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a1:
	yR = Fn2964(m)
	a = m.M
	if yR != 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = pI
	pL = m.G1
	if bV != 0 {
		goto cE
	}
	pM = 24961
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pL + pM
	yS = m.G24
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	yU = m.Env.PyErr_Format(m, yT, pL+48057, b+32)
	a = m.M
cD:
	pN = 0
	y = f
	z = b
	A = pN
	B = e
	C = bV
	w = c
	D = o
	E = g8
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = u
	O = X
	P = Y
	Q = v
	R = t
	S = r
	T = q
	U = pN
	V = h
	W = 0
	goto c
k:
	q3 = f
	q4 = b
	q5 = e
	q6 = c
	q7 = o
	q8 = do
	q9 = c
	ra = d
	rb = g
	rc = l
	rd = n
	re = p
	rf = j
	rg = u
	rh = Z
	ri = aa
	rj = dp
	rk = dq
	rl = dr
	rm = ds
	rn = h
	ro = dt
	goto aJ
a2:
	do = 195
	dp = v
	dq = t
	dr = r
	ds = q
	dt = 0
	goto k
R:
	bs = f
	bt = b
	bu = s
	bv = e
	bw = c
	bx = o
	by = ht
	bz = c
	bA = d
	bB = g
	bC = l
	bD = n
	bE = p
	bF = j
	bG = u
	bH = Z
	bI = aa
	bJ = ac
	bK = t
	bL = r
	bM = q
	bN = h
	bO = hu
	goto e
a3:
	y = f
	z = b
	A = s
	B = e
	C = pG
	w = c
	D = o
	E = 206
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = u
	O = Z
	P = aa
	Q = ac
	R = t
	S = r
	T = q
	U = 0
	V = h
	W = pH
	goto c
S:
	pG = 0
	pH = hs
	goto a3
T:
	do = hr
	dp = ac
	dq = s
	dr = r
	ds = q
	dt = br
	goto k
a4:
	hv = pE
	hw = o
	hx = pF
	hy = l
	hz = n
	hA = p
	hB = j
	hC = u
	hD = Z
	hE = aa
	hF = ac
	hG = s
	hH = aH
	hI = aQ
	hJ = 0
	goto Q
h:
	do = cj
	dp = ac
	dq = s
	dr = aH
	ds = aQ
	dt = ck
	goto k
a5:
	cj = 214
	ck = br
	goto h
a6:
	cj = pD
	ck = 0
	goto h
a7:
	pC = 0
	y = f
	z = b
	A = pB
	B = e
	C = pz
	w = c
	D = o
	E = pA
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = u
	O = Z
	P = aa
	Q = ac
	R = s
	S = aH
	T = aQ
	U = pC
	V = h
	W = pC
	goto c
a8:
	cj = 215
	ck = br
	goto h
a9:
	cj = 216
	ck = br
	goto h
ba:
	if 1073741823 < hq {
		goto bb
	}
	px = hq + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = px
	if px != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
bb:
	py = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < py {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = py + 1
cG:
	ey = pj
	ez = pi
	eA = dn
	f9 = dn
	eB = fq
	eC = pw
	eD = pv
	eE = pu
	eF = pt
	eG = ps
	eH = pr
	eI = pk
	eJ = pl
	eK = pm
	eL = pn
	eM = po
	eN = pp
	eO = pq
	goto cz
bc:
	ph = m.G1
	Fn2863(m, ph+16590, 170, ph+2139)
	a = m.M
	aC = 0
	sf = aC
	sg = b
	sh = e
	si = aC
	sj = aC
	sk = aC
	sl = aC
	sm = aC
	sn = aC
	so = aC
	sp = aC
	sq = aC
	sr = aC
	ss = aC
	st = aC
	su = aC
	sv = aC
	goto cy
ct:
	iA = m.Env.PyErr_Occurred(m)
	a = m.M
	if iA == 0 {
		goto cH
	}
	s5 = m.G15
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = m.Env.PyErr_GivenExceptionMatches(m, iA, s6)
	a = m.M
	if s7 == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	iB = Fn2866(m, ga)
	a = m.M
	if iB == 0 {
		goto bc
	}
	aZ = iB
	goto ay
cu:
	tb = m.Env.PyObject_GetAttr(m, aZ, iC)
	a = m.M
	cJ = tb
	goto cv
cw:
	iE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iE {
		goto bd
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iF
	if iF != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bd:
	tc = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[3])))
	td = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(td)+72))
	if iH == 0 {
		goto cI
	}
	te = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, l0, iG)
	a = m.M
	eT = te
cJ:
	if eT != 0 {
		goto cK
	}
	cK = 0
	eY = cK
	eZ = cK
	e0 = cJ
	e1 = 170
	e2 = cK
	e3 = cK
	e4 = cK
U:
	az = 0
	ft = az
	fu = b
	fv = eY
	fw = e
	fx = eZ
	fy = e0
	fz = e1
	fA = az
	fB = az
	fC = az
	fD = az
	fE = az
	fF = az
	fG = az
	fH = az
	fI = az
	fJ = az
	fK = az
	fL = az
	fM = az
	fN = az
	fO = e2
	fP = e3
	fQ = e4
	goto cx
cI:
	tf = m.Env.PyObject_GetAttr(m, l0, iG)
	a = m.M
	eT = tf
	goto cJ
cL:
	cR = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cR != 0 {
		goto cM
	}
	aA = 0
	cl = aA
	cm = b
	cn = aI
	co = e
	cp = a2
	cq = eX
	cr = cQ
	cs = 173
	ct = aA
	cu = aA
	cv = aA
	cw = aA
	cx = aA
	cy = aA
	cz = aA
	cA = aA
	cB = aA
	cC = aA
	cD = aA
	cE = aA
	cF = aA
	cG = aA
	cH = aw
	goto i
cK:
	aw = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aw == 0 {
		ax = 0
		hP = ax
		hQ = b
		hR = e
		hS = eT
		hT = cJ
		hU = 170
		hV = ax
		hW = ax
		hX = ax
		hY = ax
		hZ = ax
		h0 = ax
		h1 = ax
		h2 = ax
		h3 = ax
		h4 = ax
		h5 = ax
		h6 = ax
		h7 = ax
		h8 = ax
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = eT
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = cJ
	iI = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[0])))
	gb = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[1])))
	th = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	cL = m.Env.X_PyDict_GetItem_KnownHash(m, tg, gb, th)
	a = m.M
	if cL == 0 {
		goto cN
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < iJ {
		a0 = cL
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = iJ + 1
	a0 = cL
be:
	tl = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[4])))
	tm = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(tm)+72))
	if iN == 0 {
		goto cO
	}
	tn = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, a0, iM)
	a = m.M
	cM = tn
cP:
	if cM != 0 {
		goto cQ
	}
	af = 0
	h9 = af
	ia = b
	ib = e
	ic = a0
	id = af
	ie = 171
	ig = af
	ih = af
	ii = af
	ij = af
	ik = af
	il = af
	im = af
	in = af
	io = af
	ip = af
	iq = af
	ir = af
	is = af
	it = af
	iu = aw
	goto aA
cN:
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK == 0 {
		goto cR
	}
	ti = m.G15
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	tk = m.Env.PyErr_GivenExceptionMatches(m, iK, tj)
	a = m.M
	if tk == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	iL = Fn2866(m, gb)
	a = m.M
	if iL == 0 {
		goto aG
	}
	a0 = iL
	goto be
cO:
	to = m.Env.PyObject_GetAttr(m, a0, iM)
	a = m.M
	cM = to
	goto cP
cQ:
	iO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iO {
		goto bf
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iP
	if iP != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bf:
	tp = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[5])))
	tq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(tq)+72))
	if iR == 0 {
		goto cS
	}
	tr = m.T0[iR].(func(*base.Module, int32, int32) int32)(m, l0, iQ)
	a = m.M
	eU = tr
cT:
	if eU != 0 {
		goto cU
	}
	eV = 0
	eY = eV
	eZ = eV
	e0 = cM
	e1 = 171
	e2 = eV
	e3 = eV
	e4 = aw
	goto U
cS:
	ts = m.Env.PyObject_GetAttr(m, l0, iQ)
	a = m.M
	eU = ts
	goto cT
cU:
	aI = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aI == 0 {
		ay = 0
		h9 = ay
		ia = b
		ib = e
		ic = eU
		id = cM
		ie = 171
		ig = ay
		ih = ay
		ii = ay
		ij = ay
		ik = ay
		il = ay
		im = ay
		in = ay
		io = ay
		ip = ay
		iq = ay
		ir = ay
		is = ay
		it = ay
		iu = aw
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = eU
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = cM
	iS = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[0])))
	gc = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[1])))
	tu = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, tt, gc, tu)
	a = m.M
	if cN == 0 {
		goto cV
	}
	iT = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < iT {
		a1 = cN
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = iT + 1
	a1 = cN
bg:
	ty = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[6])))
	tz = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(tz)+72))
	if iX == 0 {
		goto cW
	}
	tA = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, a1, iW)
	a = m.M
	cO = tA
cX:
	if cO != 0 {
		goto cY
	}
	ab = 0
	cl = ab
	cm = b
	cn = aI
	co = e
	cp = ab
	cq = a1
	cr = ab
	cs = 172
	ct = ab
	cu = ab
	cv = ab
	cw = ab
	cx = ab
	cy = ab
	cz = ab
	cA = ab
	cB = ab
	cC = ab
	cD = ab
	cE = ab
	cF = ab
	cG = ab
	cH = aw
	goto i
cV:
	iU = m.Env.PyErr_Occurred(m)
	a = m.M
	if iU == 0 {
		goto cZ
	}
	tv = m.G15
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = m.Env.PyErr_GivenExceptionMatches(m, iU, tw)
	a = m.M
	if tx == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	iV = Fn2866(m, gc)
	a = m.M
	if iV == 0 {
		goto aH
	}
	a1 = iV
	goto bg
cW:
	tB = m.Env.PyObject_GetAttr(m, a1, iW)
	a = m.M
	cO = tB
	goto cX
cY:
	iY = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iY {
		goto bh
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iZ
	if iZ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bh:
	tC = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[7])))
	tD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(tD)+72))
	if i1 == 0 {
		goto c0
	}
	tE = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, l0, i0)
	a = m.M
	eW = tE
c1:
	if eW != 0 {
		goto c2
	}
	gd = 0
	eY = aI
	eZ = gd
	e0 = cO
	e1 = 172
	e2 = gd
	e3 = gd
	e4 = aw
	goto U
c0:
	tF = m.Env.PyObject_GetAttr(m, l0, i0)
	a = m.M
	eW = tF
	goto c1
c2:
	a2 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a2 == 0 {
		ag = 0
		cl = ag
		cm = b
		cn = aI
		co = e
		cp = ag
		cq = eW
		cr = cO
		cs = 172
		ct = ag
		cu = ag
		cv = ag
		cw = ag
		cx = ag
		cy = ag
		cz = ag
		cA = ag
		cB = ag
		cC = ag
		cD = ag
		cE = ag
		cF = ag
		cG = ag
		cH = aw
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+20)) = eW
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = cO
	i2 = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[0])))
	ge = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[1])))
	tH = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	cP = m.Env.X_PyDict_GetItem_KnownHash(m, tG, ge, tH)
	a = m.M
	if cP == 0 {
		goto c3
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < i3 {
		a3 = cP
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = i3 + 1
	a3 = cP
bi:
	tL = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[8])))
	tM = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(tM)+72))
	if i7 == 0 {
		goto c4
	}
	tN = m.T0[i7].(func(*base.Module, int32, int32) int32)(m, a3, i6)
	a = m.M
	cQ = tN
c5:
	if cQ != 0 {
		goto c6
	}
	ah = 0
	cl = ah
	cm = b
	cn = aI
	co = e
	cp = a2
	cq = a3
	cr = ah
	cs = 173
	ct = ah
	cu = ah
	cv = ah
	cw = ah
	cx = ah
	cy = ah
	cz = ah
	cA = ah
	cB = ah
	cC = ah
	cD = ah
	cE = ah
	cF = ah
	cG = ah
	cH = aw
	goto i
c3:
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 == 0 {
		goto c7
	}
	tI = m.G15
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = m.Env.PyErr_GivenExceptionMatches(m, i4, tJ)
	a = m.M
	if tK == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c7:
	i5 = Fn2866(m, ge)
	a = m.M
	if i5 == 0 {
		goto aI
	}
	a3 = i5
	goto bi
c4:
	tO = m.Env.PyObject_GetAttr(m, a3, i6)
	a = m.M
	cQ = tO
	goto c5
c6:
	i8 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < i8 {
		goto bj
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = i9
	if i9 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bj:
	tP = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[9])))
	tQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(tQ)+72))
	if jb == 0 {
		goto c8
	}
	tR = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, l0, ja)
	a = m.M
	eX = tR
c9:
	if eX != 0 {
		goto cL
	}
	jc = 0
	eY = aI
	eZ = a2
	e0 = cQ
	e1 = 173
	e2 = jc
	e3 = jc
	e4 = aw
	goto U
c8:
	tS = m.Env.PyObject_GetAttr(m, l0, ja)
	a = m.M
	eX = tS
	goto c9
cM:
	*(*int32)(unsafe.Add(a, uint32(cR)+20)) = eX
	*(*int32)(unsafe.Add(a, uint32(cR)+16)) = cQ
	c = m.Env.PyList_New(m, int32(4))
	a = m.M
	if c == 0 {
		ai = 0
		eb = ai
		ec = b
		ed = aI
		ee = e
		ef = a2
		eg = 169
		eh = ai
		ei = ai
		ej = ai
		ek = ai
		el = ai
		em = ai
		en = ai
		eo = ai
		ep = ai
		eq = ai
		er = ai
		es = ai
		et = ai
		eu = ai
		ev = ai
		ew = cR
		ex = aw
		goto aC
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e5)+12)) = cR
	*(*int32)(unsafe.Add(a, uint32(e5)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(e5))) = aw
	gf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gf {
		je = gf
		goto da
	}
	jd = gf + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = jd
	je = jd
da:
	tT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(1 <= tT) {
		aF = 0
		pi = b
		pj = aF
		dn = e
		hq = je
		fq = c
		pk = aF
		pl = aF
		pm = aF
		pn = aF
		po = aF
		pp = aF
		pq = aF
		pr = aF
		ps = aF
		pt = aF
		pu = aF
		pv = aF
		pw = aF
		goto ba
	}
	cS = b + 100
	aB = 0
	a4 = aB
	a5 = aB
	a6 = aB
	a7 = aB
	a8 = aB
	a9 = aB
	ba = aB
	bb = aB
	bc = aB
	bd = aB
	be = aB
	bf = aB
	aS = aB
	aT = aB
	gg = aB
db:
	tU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(tU+gg<<2)))
	jf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jf {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jf + 1
dc:
	jg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tV = m.G31
	if jg == tV {
		goto dd
	}
	tW = m.G30
	if jg != tW {
		goto de
	}
	jh = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if jh != 2 {
		cT = jh
		goto bk
	}
	ji = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(ji)))
	jj = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < jj {
		jk = ji
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = jj + 1
	tX = *(*int32)(unsafe.Add(a, uint32(x)+12))
	jk = tX
df:
	gh = *(*int32)(unsafe.Add(a, uint32(jk)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(gh)))
	if jl <= 1073741823 {
		js = jl
		gk = gh
		jt = e6
		goto bl
	}
	cU = gh
	cV = e6
bm:
	ju = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ju {
		g = cU
		d = cV
		goto o
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jv
	if jv == 0 {
		jC = x
		jD = cU
		jE = cV
		goto bn
	}
	g = cU
	d = cV
o:
	if aT == 0 {
		goto V
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jF {
		goto V
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jG
	if jG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
V:
	if aS == 0 {
		goto W
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jH {
		goto W
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jI
	if jI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
W:
	jJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t8 = m.G30
	if jJ == t8 {
		goto dg
	}
	t9 = m.G31
	if jJ != t9 {
		goto dh
	}
dg:
	jK = 0
	jL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jL {
		gm = jK
		e9 = jK
		h = g
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = jL + 1
	jM = 0
	gm = jM
	e9 = jM
	h = g
bo:
	jQ = gg + 1
	jR = 16
	fa = d + jR
	fb = a4
	fc = gm
	aG = bf
	aj = be
	ak = a5
	al = a6
	am = a7
	an = a8
	ao = a9
	ap = ba
	aq = bb
	ar = bc
	as = bd
X:
	bn = fb
	bP = fc
di:
	if e9 != 0 {
		goto dj
	}
	ub = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uc = m.G30
	jS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ub != uc {
		goto dk
	}
	if jS <= bP {
		goto p
	}
	ud = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(ud+bP<<2)))
	jT = *(*int32)(unsafe.Add(a, uint32(gn)))
	if jT < 1073741824 {
		gq = gn
		jV = jT
		goto bp
	}
	gr = gn
bq:
	f = gr
	cX = bP + 1
dl:
	if bn == 0 {
		goto Y
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < j0 {
		goto Y
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = j1
	if j1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
Y:
	uj = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[10])))
	uk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(uk)+72))
	if j3 == 0 {
		goto dm
	}
	ul = m.T0[j3].(func(*base.Module, int32, int32) int32)(m, f, j2)
	a = m.M
	bQ = ul
dn:
	gs = 177
	gt = 0
	if bQ == gt {
		qj = gs
		goto aP
	}
	un = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[11])))
	up = m.Env.PyObject_GetOptionalAttr(m, bQ, uo, b+96)
	a = m.M
	if up != 0 {
		goto do
	}
	uq = m.G12
	j4 = *(*int32)(unsafe.Add(a, uint32(uq)))
	if 1073741823 < j4 {
		goto dp
	}
	ur = m.G12
	*(*int32)(unsafe.Add(a, uint32(ur))) = j4 + 1
dp:
	us = m.G12
	aU = us
dq:
	j6 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < j6 {
		goto br
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = j7
	if j7 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
br:
	ut = m.G12
	if aU == ut {
		goto bs
	}
	uu = m.G11
	if aU == uu {
		goto bs
	}
	uv = m.G5
	if aU != uv {
		goto dr
	}
bs:
	uw = m.G12
	ka = base.B2i32(aU == uw)
ds:
	kb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kb {
		goto bt
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kc
	if kc != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bt:
	if ka == 0 {
		bn = f
		bP = cX
		goto di
	}
	kd = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[0])))
	gu = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[12])))
	uy = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	cY = m.Env.X_PyDict_GetItem_KnownHash(m, ux, gu, uy)
	a = m.M
	if cY == 0 {
		goto dt
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ke {
		bg = cY
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = ke + 1
	bg = cY
bu:
	uC = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	uD = m.G21
	if uC == uD {
		goto du
	}
	cZ = bg
	b7 = 0
	kl = cS
	km = -2147483647
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b7
	l = Fn2861(m, cZ, kl, km)
	a = m.M
	if b7 == 0 {
		goto Z
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kn {
		goto Z
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ko
	if ko != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
Z:
	kp = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kp {
		goto bv
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kq
	if kq != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bv:
	gx = 0
	if l != 0 {
		goto dw
	}
	qd = 179
	qe = aG
	goto aS
dx:
	cj = 219
	ck = br
	goto h
bn:
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
	g = jD
	d = jE
	goto o
de:
	jw = 175
	aJ = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if aJ != 0 {
		goto dy
	}
	du = b
	dv = a4
	dw = e
	dx = 0
	dy = jw
	dz = c
	dA = aT
	dB = aS
	dC = a5
	dD = a6
	dE = a7
	dF = a8
	dG = a9
	dH = ba
	dI = bb
	dJ = x
	dK = bc
	dL = bd
	dM = be
	dN = bf
	goto j
bl:
	*(*int32)(unsafe.Add(a, uint32(gk))) = js + 1
	cU = gk
	cV = jt
	goto bm
dz:
	e7 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	jq = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < jq {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = jq + 1
dA:
	gj = *(*int32)(unsafe.Add(a, uint32(x)+20))
	jr = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741824 <= jr {
		cU = gj
		cV = e7
		goto bm
	}
	js = jr
	gk = gj
	jt = e7
	goto bl
bk:
	if cT < 3 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	tY = m.G1
	tZ = m.G24
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	t1 = m.Env.PyErr_Format(m, t0, tY+94881, b+48)
	a = m.M
	du = b
	dv = a4
	dw = e
	dx = 0
	dy = 175
	dz = c
	dA = aT
	dB = aS
	dC = a5
	dD = a6
	dE = a7
	dF = a8
	dG = a9
	dH = ba
	dI = bb
	dJ = x
	dK = bc
	dL = bd
	dM = be
	dN = bf
	goto j
dd:
	jm = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if jm == 2 {
		goto dz
	}
	cT = jm
	goto bk
dB:
	gi = 0
	jn = 175
	if cT < gi {
		du = b
		dv = a4
		dw = e
		dx = gi
		dy = jn
		dz = c
		dA = aT
		dB = aS
		dC = a5
		dD = a6
		dE = a7
		dF = a8
		dG = a9
		dH = ba
		dI = bb
		dJ = x
		dK = bc
		dL = bd
		dM = be
		dN = bf
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cT
	jo = m.G1
	if cT == 1 {
		goto dC
	}
	jp = 24961
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jo + jp
	t2 = m.G24
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	t4 = m.Env.PyErr_Format(m, t3, jo+48057, b+64)
	a = m.M
	du = b
	dv = a4
	dw = e
	dx = gi
	dy = jn
	dz = c
	dA = aT
	dB = aS
	dC = a5
	dD = a6
	dE = a7
	dF = a8
	dG = a9
	dH = ba
	dI = bb
	dJ = x
	dK = bc
	dL = bd
	dM = be
	dN = bf
	goto j
dC:
	jp = 95378
	goto dD
dy:
	jx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jx {
		goto bw
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jy
	if jy != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bw:
	t5 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(t5)+112))
	b6 = m.T0[gl].(func(*base.Module, int32) int32)(m, aJ)
	a = m.M
	if b6 == 0 {
		qA = 0
		goto aM
	}
	cW = m.T0[gl].(func(*base.Module, int32) int32)(m, aJ)
	a = m.M
	if cW == 0 {
		qA = 1
		goto aM
	}
	jz = 0
	t6 = m.T0[gl].(func(*base.Module, int32) int32)(m, aJ)
	a = m.M
	t7 = Fn2961(m, t6, 2)
	a = m.M
	if !(jz <= t7) {
		qG = cW
		qH = jz
		qI = aJ
		goto aL
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jA {
		g = cW
		d = b6
		goto o
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jB
	if jB != 0 {
		g = cW
		d = b6
		goto o
	}
	jC = aJ
	jD = cW
	jE = b6
	goto bn
dh:
	jN = 176
	jO = 0
	e8 = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if e8 == 0 {
		hP = a4
		hQ = b
		hR = e
		hS = c
		hT = jO
		hU = jN
		hV = c
		hW = d
		hX = g
		hY = bf
		hZ = be
		h0 = bd
		h1 = bc
		h2 = a5
		h3 = a6
		h4 = a7
		h5 = a8
		h6 = a9
		h7 = ba
		h8 = bb
		goto az
	}
	ua = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(ua)+112))
	if jP == 0 {
		qk = a4
		ql = jO
		qm = jN
		qn = a5
		qo = a6
		qp = a7
		qq = a8
		qr = a9
		qs = ba
		qt = bb
		qu = e8
		qv = bc
		qw = bd
		qx = be
		qy = bf
		goto aO
	}
	gm = -1
	e9 = jP
	h = e8
	goto bo
p:
	jY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jY {
		goto bx
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jZ
	if jZ != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bx:
	uh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jQ < uh {
		a4 = bn
		a5 = ak
		a6 = al
		a7 = am
		a8 = an
		a9 = ao
		ba = ap
		bb = aq
		bc = ar
		bd = as
		be = aj
		bf = aG
		aS = g
		aT = d
		gg = jQ
		goto db
	}
	ui = *(*int32)(unsafe.Add(a, uint32(c)))
	pi = b
	pj = bn
	dn = e
	hq = ui
	fq = c
	pk = ak
	pl = al
	pm = am
	pn = an
	po = ao
	pp = ap
	pq = aq
	pr = ar
	ps = as
	pt = aj
	pu = aG
	pv = g
	pw = d
	goto ba
dj:
	jW = m.T0[e9].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if jW != 0 {
		f = jW
		cX = bP
		goto dl
	}
	jX = m.Env.PyErr_Occurred(m)
	a = m.M
	if jX == 0 {
		goto p
	}
	ue = m.G25
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	ug = Fn2885(m, jX, uf)
	a = m.M
	if ug != 0 {
		goto dE
	}
	qk = bn
	ql = 0
	qm = 176
	qn = ak
	qo = al
	qp = am
	qq = an
	qr = ao
	qs = ap
	qt = aq
	qu = h
	qv = ar
	qw = as
	qx = aj
	qy = aG
	goto aO
bp:
	*(*int32)(unsafe.Add(a, uint32(gq))) = jV + 1
	gr = gq
	goto bq
dk:
	if jS <= bP {
		goto p
	}
	gp = *(*int32)(unsafe.Add(a, uint32(h+jR+bP<<2)))
	jU = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < jU {
		gr = gp
		goto bq
	}
	gq = gp
	jV = jU
	goto bp
dE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
dm:
	um = m.Env.PyObject_GetAttr(m, f, j2)
	a = m.M
	bQ = um
	goto dn
do:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if j5 != 0 {
		aU = j5
		goto dq
	}
	bs = f
	bt = b
	bu = bQ
	bv = e
	bw = c
	bx = gt
	by = gs
	bz = c
	bA = d
	bB = g
	bC = aG
	bD = aj
	bE = as
	bF = ar
	bG = ak
	bH = al
	bI = am
	bJ = an
	bK = ao
	bL = ap
	bM = aq
	bN = h
	bO = 0
	goto e
dr:
	j8 = 0
	j9 = m.Env.PyObject_IsTrue(m, aU)
	a = m.M
	if j8 <= j9 {
		ka = j9
		goto ds
	}
	hv = aU
	hw = 0
	hx = gs
	hy = aG
	hz = aj
	hA = as
	hB = ar
	hC = ak
	hD = al
	hE = am
	hF = an
	hG = ao
	hH = ap
	hI = aq
	hJ = j8
	goto Q
dt:
	kf = m.Env.PyErr_Occurred(m)
	a = m.M
	if kf == 0 {
		goto dF
	}
	uz = m.G15
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	uB = m.Env.PyErr_GivenExceptionMatches(m, kf, uA)
	a = m.M
	if uB == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dF:
	kg = Fn2866(m, gu)
	a = m.M
	if kg == 0 {
		goto aQ
	}
	bg = kg
	goto bu
du:
	gv = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < kh {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = kh + 1
dG:
	ki = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < ki {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = ki + 1
dH:
	kj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kj {
		goto by
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = kk
	if kk != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
by:
	cZ = gv
	b7 = gw
	kl = b + 96
	km = 2
	goto dv
dw:
	if aG == 0 {
		goto aa
	}
	kr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kr {
		goto aa
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ks
	if ks != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aa:
	uE = m.G5
	if l != uE {
		goto dI
	}
	gy = m.G11
	kt = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741824 <= kt {
		n = gy
		goto ab
	}
	gC = kt
	fe = gy
bz:
	*(*int32)(unsafe.Add(a, uint32(fe))) = gC + 1
	n = fe
ab:
	if aj == 0 {
		goto ac
	}
	kS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kS {
		goto ac
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kT
	if kT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ac:
	kU = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[0])))
	gD = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[13])))
	u0 = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	c0 = m.Env.X_PyDict_GetItem_KnownHash(m, uZ, gD, u0)
	a = m.M
	if c0 == 0 {
		goto dJ
	}
	kV = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < kV {
		aW = c0
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = kV + 1
	aW = c0
bA:
	b9 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b9 != 0 {
		goto dK
	}
	gE = 0
	y = f
	z = b
	A = gx
	B = e
	C = gE
	w = c
	D = aW
	E = 185
	F = c
	G = d
	H = g
	I = l
	J = n
	K = as
	L = ar
	N = ak
	O = al
	P = am
	Q = an
	R = ao
	S = ap
	T = aq
	U = gE
	V = h
	W = gE
	goto c
dI:
	uF = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[10])))
	uG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(uG)+72))
	if kv == 0 {
		goto dL
	}
	uH = m.T0[kv].(func(*base.Module, int32, int32) int32)(m, f, ku)
	a = m.M
	bh = uH
dM:
	kw = 182
	if bh == 0 {
		hO = kw
		goto O
	}
	uJ = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[14])))
	uK = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(uK)+72))
	if ky == 0 {
		goto dN
	}
	uL = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, bh, kx)
	a = m.M
	b8 = uL
dO:
	if b8 != 0 {
		goto dP
	}
	bs = f
	bt = b
	bu = gx
	bv = e
	bw = c
	bx = 0
	by = kw
	bz = c
	bA = d
	bB = g
	bC = l
	bD = aj
	bE = as
	bF = ar
	bG = ak
	bH = al
	bI = am
	bJ = an
	bK = ao
	bL = ap
	bM = aq
	bN = h
	bO = bh
	goto e
dL:
	uI = m.Env.PyObject_GetAttr(m, f, ku)
	a = m.M
	bh = uI
	goto dM
dN:
	uM = m.Env.PyObject_GetAttr(m, bh, kx)
	a = m.M
	b8 = uM
	goto dO
dP:
	kz = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kz {
		goto bB
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kA
	if kA != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bB:
	kB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kB {
		goto bC
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kC
	if kC != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bC:
	if b8 != l {
		goto dQ
	}
	gz = m.G11
	kD = *(*int32)(unsafe.Add(a, uint32(gz)))
	if kD < 1073741824 {
		gC = kD
		fe = gz
		goto bz
	}
	n = gz
	goto ab
dQ:
	uN = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[10])))
	uO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(uO)+72))
	if kF == 0 {
		goto dR
	}
	uP = m.T0[kF].(func(*base.Module, int32, int32) int32)(m, f, kE)
	a = m.M
	aL = uP
dS:
	gA = 183
	if aL == 0 {
		hO = gA
		goto O
	}
	kG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kG {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = kG + 1
dT:
	kH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kH
	uR = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aV = m.Env.PyObject_VectorcallMethod(m, uS, b+96, int32(-2147483647), kH)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kI {
		goto ad
	}
	gB = kI + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gB
	if gB != 0 {
		kK = gB
		goto dU
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	kJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kJ {
		goto ad
	}
	kK = kJ
dU:
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kL
	if kL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ad:
	if aV == 0 {
		hO = gA
		goto O
	}
	uT = m.G12
	if aV == uT {
		goto bD
	}
	uU = m.G11
	if aV == uU {
		goto bD
	}
	uV = m.G5
	if aV != uV {
		goto dV
	}
bD:
	uW = m.G12
	kO = base.B2i32(aV == uW)
dW:
	kP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kP {
		goto bE
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kQ
	if kQ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bE:
	uX = m.G12
	uY = m.G11
	if kO != 0 {
		goto dX
	}
	fd = uX
dY:
	kR = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < kR {
		n = fd
		goto ab
	}
	gC = kR
	fe = fd
	goto bz
dR:
	uQ = m.Env.PyObject_GetAttr(m, f, kE)
	a = m.M
	aL = uQ
	goto dS
dV:
	kM = 0
	kN = m.Env.PyObject_IsTrue(m, aV)
	a = m.M
	if kM <= kN {
		kO = kN
		goto dW
	}
	bs = f
	bt = b
	bu = aV
	bv = e
	bw = c
	bx = kM
	by = gA
	bz = c
	bA = d
	bB = g
	bC = l
	bD = aj
	bE = as
	bF = ar
	bG = ak
	bH = al
	bI = am
	bJ = an
	bK = ao
	bL = ap
	bM = aq
	bN = h
	bO = 0
	goto e
dX:
	fd = uY
	goto dY
dJ:
	kW = m.Env.PyErr_Occurred(m)
	a = m.M
	if kW == 0 {
		goto dZ
	}
	u1 = m.G15
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	u3 = m.Env.PyErr_GivenExceptionMatches(m, kW, u2)
	a = m.M
	if u3 == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	kX = Fn2866(m, gD)
	a = m.M
	if kX == 0 {
		goto aT
	}
	aW = kX
	goto bA
dK:
	kY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kY {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = kY + 1
d0:
	u4 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	*(*int32)(unsafe.Add(a, uint32(u4))) = f
	u5 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	u6 = m.G21
	if u5 == u6 {
		goto d1
	}
	ca = 0
	k3 = -2147483647
	c1 = aW
	k4 = cS
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ca
	aM = Fn2861(m, c1, k4, k3)
	a = m.M
	if ca == 0 {
		goto ae
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < k5 {
		goto ae
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = k6
	if k6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ae:
	k7 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < k7 {
		goto bF
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = k8
	if k8 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bF:
	k9 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < k9 {
		goto bG
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = la
	if la != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bG:
	c2 = 0
	if aM != 0 {
		goto d3
	}
	p3 = 0
	p4 = as
	p5 = ar
	p6 = ak
	p7 = al
	p8 = am
	p9 = an
	qa = ao
	qb = ap
	qc = aq
	goto aU
d1:
	gF = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < kZ {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(gG))) = kZ + 1
d4:
	k0 = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < k0 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(gF))) = k0 + 1
d5:
	k1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < k1 {
		goto bH
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = k2
	if k2 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bH:
	ca = gG
	k3 = 2
	c1 = gF
	k4 = b + 96
	goto d2
d3:
	lb = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	u7 = m.G30
	if lb == u7 {
		goto d6
	}
	u8 = m.G31
	if lb != u8 {
		goto d7
	}
d6:
	lc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if lc <= 1073741823 {
		goto d8
	}
	o = aM
	fj = 0
	c3 = 0
af:
	vb = m.G11
	vc = m.G12
	lj = base.B2i32(n == vc)
	bo = fj
	at = ak
	X = al
	Y = am
	v = an
	t = ao
	r = ap
	q = aq
	aN = ar
	aX = as
bI:
	if c3 != 0 {
		goto d9
	}
	vd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ve = m.G30
	lk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if vd != ve {
		goto ea
	}
	if lk <= bo {
		goto q
	}
	vf = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(vf+bo<<2)))
	ll = *(*int32)(unsafe.Add(a, uint32(gI)))
	if ll < 1073741824 {
		ln = ll
		gK = gI
		goto bJ
	}
	gL = gI
bK:
	gM = bo + 1
	p = gL
eb:
	if aX == 0 {
		goto ag
	}
	ls = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ls {
		goto ag
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = lt
	if lt != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ag:
	vj = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[10])))
	vk = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lv = *(*int32)(unsafe.Add(a, uint32(vk)+72))
	if lv == 0 {
		goto ec
	}
	vl = m.T0[lv].(func(*base.Module, int32, int32) int32)(m, p, lu)
	a = m.M
	j = vl
ed:
	if j != 0 {
		goto ee
	}
	hK = 186
	hL = aN
	hM = at
	goto P
bL:
	if 1073741823 < gH {
		o = fg
		fj = fh
		c3 = fi
		goto af
	}
	li = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = li
	if li != 0 {
		o = fg
		fj = fh
		c3 = fi
		goto af
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	o = fg
	fj = fh
	c3 = fi
	goto af
d7:
	ff = m.Env.PyObject_GetIter(m, aM)
	a = m.M
	if ff != 0 {
		goto ef
	}
	lg = 0
eg:
	lh = 0
	y = f
	z = b
	A = lh
	B = e
	C = aM
	w = c
	D = lg
	E = 185
	F = c
	G = d
	H = g
	I = l
	J = n
	K = as
	L = ar
	N = ak
	O = al
	P = am
	Q = an
	R = ao
	S = ap
	T = aq
	U = c2
	V = h
	W = lh
	goto c
d8:
	ld = lc + 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ld
	le = 0
	gH = ld
	fg = aM
	fh = le
	fi = le
	goto bL
eh:
	va = *(*int32)(unsafe.Add(a, uint32(aM)))
	gH = va
	fg = ff
	fh = -1
	fi = lf
	goto bL
ef:
	u9 = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(u9)+112))
	if lf != 0 {
		goto eh
	}
	lg = ff
	goto eg
q:
	lq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lq {
		fb = f
		fc = cX
		aG = l
		aj = n
		ak = at
		al = X
		am = Y
		an = v
		ao = t
		ap = r
		aq = q
		ar = aN
		as = aX
		goto X
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lr
	if lr != 0 {
		fb = f
		fc = cX
		aG = l
		aj = n
		ak = at
		al = X
		am = Y
		an = v
		ao = t
		ap = r
		aq = q
		ar = aN
		as = aX
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	fb = f
	fc = cX
	aG = l
	aj = n
	ak = at
	al = X
	am = Y
	an = v
	ao = t
	ap = r
	aq = q
	ar = aN
	as = aX
	goto X
d9:
	lo = m.T0[c3].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if lo != 0 {
		gM = bo
		p = lo
		goto eb
	}
	lp = m.Env.PyErr_Occurred(m)
	a = m.M
	if lp == 0 {
		goto q
	}
	vg = m.G25
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	vi = Fn2885(m, lp, vh)
	a = m.M
	if vi != 0 {
		goto ei
	}
	p3 = o
	p4 = aX
	p5 = aN
	p6 = at
	p7 = X
	p8 = Y
	p9 = v
	qa = t
	qb = r
	qc = q
	goto aU
bJ:
	*(*int32)(unsafe.Add(a, uint32(gK))) = ln + 1
	gL = gK
	goto bK
ea:
	if lk <= bo {
		goto q
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(o+16+bo<<2)))
	lm = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < lm {
		gL = gJ
		goto bK
	}
	ln = lm
	gK = gJ
	goto bJ
ei:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
ec:
	vm = m.Env.PyObject_GetAttr(m, p, lu)
	a = m.M
	j = vm
	goto ed
ee:
	if aN == 0 {
		goto ah
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lw {
		goto ah
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lx
	if lx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ah:
	ly = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[0])))
	gN = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[1])))
	vo = *(*int32)(unsafe.Add(a, uint32(gN)+12))
	c4 = m.Env.X_PyDict_GetItem_KnownHash(m, vn, gN, vo)
	a = m.M
	if c4 == 0 {
		goto ej
	}
	lz = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < lz {
		bi = c4
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = lz + 1
	bi = c4
bM:
	vs = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[6])))
	vt = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(vt)+72))
	if lD == 0 {
		goto ek
	}
	vu = m.T0[lD].(func(*base.Module, int32, int32) int32)(m, bi, lC)
	a = m.M
	k = vu
el:
	gO = 187
	if k != 0 {
		goto em
	}
	pY = gO
	pZ = j
	p0 = at
	p1 = bi
	goto aV
ej:
	lA = m.Env.PyErr_Occurred(m)
	a = m.M
	if lA == 0 {
		goto en
	}
	vp = m.G15
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	vr = m.Env.PyErr_GivenExceptionMatches(m, lA, vq)
	a = m.M
	if vr == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
en:
	lB = Fn2866(m, gN)
	a = m.M
	if lB == 0 {
		goto aW
	}
	bi = lB
	goto bM
ek:
	vv = m.Env.PyObject_GetAttr(m, bi, lC)
	a = m.M
	k = vv
	goto el
em:
	lE = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < lE {
		goto bN
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = lF
	if lF != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bN:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	vw = m.G33
	if c5 != vw {
		goto eo
	}
	lG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vx = m.G33
	if lG != vx {
		goto ep
	}
	yZ = *(*float64)(unsafe.Add(a, uint32(k)+8))
	y0 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	vy = m.G12
	if base.F64_ne(y0, yZ) != 0 {
		goto a
	}
	i = vy
b:
	l4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < l4 {
		goto bO
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l5
	if l5 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bO:
	wv = m.G12
	if i == wv {
		goto bP
	}
	ww = m.G11
	if i == ww {
		goto bP
	}
	wx = m.G5
	if i != wx {
		goto eq
	}
bP:
	wy = m.G12
	l8 = base.B2i32(i == wy)
er:
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if l8 == 0 {
		goto es
	}
	if 1073741823 < bR {
		goto bQ
	}
	l9 = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = l9
	if l9 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bQ:
	wz = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[10])))
	wA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(wA)+72))
	if mb == 0 {
		goto et
	}
	wB = m.T0[mb].(func(*base.Module, int32, int32) int32)(m, f, ma)
	a = m.M
	bS = wB
eu:
	if bS != 0 {
		goto ev
	}
	me = 0
ew:
	mf = 0
	y = f
	z = b
	A = mf
	B = e
	C = mf
	w = c
	D = o
	E = 190
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = at
	O = X
	P = Y
	Q = v
	R = t
	S = r
	T = q
	U = c2
	V = h
	W = me
	goto c
ai:
	lZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < lZ {
		i = cb
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = lZ + 1
	i = cb
	goto b
aj:
	wu = m.G11
	cb = wu
	goto ai
ak:
	wt = m.G12
	if gY == 0 {
		cb = wt
		goto ai
	}
	goto aj
d:
	lY = m.Env.PyObject_RichCompare(m, d, k, int32(2))
	a = m.M
	if lY != 0 {
		i = lY
		goto b
	}
	pW = k
	goto aX
ex:
	wr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ws = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gY = wr - ws
	goto ak
a:
	wq = m.G11
	i = wq
	goto b
eo:
	vC = m.G34
	if c5 != vC {
		goto ey
	}
	vD = m.G12
	if d == k {
		i = vD
		goto b
	}
	lI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vE = m.G34
	if lI != vE {
		goto ez
	}
	fk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fk != gQ {
		goto eA
	}
	c6 = int32(uint32(fk) >> 3)
eB:
	vF = m.G12
	if c6 == 0 {
		cb = vF
		goto ai
	}
	if c6 == 1 {
		goto ex
	}
	lN = c6 << 2
	gR = c6
	gS = d + 8 + lN
	gT = k + lN + 8
eC:
	vG = *(*int32)(unsafe.Add(a, uint32(gS)))
	vH = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = vG - vH
	if uint32(gR) < 2 {
		gY = gU
		goto ak
	}
	lO = -4
	if gU == 0 {
		gR = gR + -1
		gS = gS + lO
		gT = gT + lO
		goto eC
	}
	gY = gU
	goto ak
ep:
	vz = m.G34
	if lG != vz {
		goto d
	}
	eR = *(*float64)(unsafe.Add(a, uint32(d)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(gP) {
		goto eD
	}
	vA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	vB = m.G12
	if base.F64_ne(eR, base.F64_convert_i32_s(vA*(1-gP&3))) != 0 {
		goto a
	}
	i = vB
	goto b
eD:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(eR)<<1) {
		goto a
	}
	lH = gP & 3
	if base.F64_ge(eR, float64(0)) == 0 {
		goto eE
	}
	if 1 < uint32(lH) {
		goto a
	}
	if base.F64_lt(eR, float64(1.073741824e+09)) == 0 {
		goto d
	}
	goto a
eE:
	if lH == 0 {
		goto a
	}
	if base.F64_gt(eR, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	goto a
ey:
	vL = m.G20
	if c5 != vL {
		goto eF
	}
	vM = m.G12
	if d == k {
		i = vM
		goto b
	}
	vN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vO = m.G20
	if vN != vO {
		goto d
	}
	vP = m.G11
	vQ = m.G12
	vR = m.Env.PyUnicode_Equal(m, d, k)
	a = m.M
	if vR != 0 {
		goto eG
	}
	lQ = vP
eH:
	i = lQ
	goto b
ez:
	vI = m.G33
	if lI != vI {
		goto d
	}
	eS = *(*float64)(unsafe.Add(a, uint32(k)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(gV) {
		goto eI
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	vK = m.G12
	if base.F64_ne(eS, base.F64_convert_i32_s(vJ*(1-gV&3))) != 0 {
		goto a
	}
	i = vK
	goto b
eA:
	lJ = 3
	lK = fk & lJ
	if lK != gQ&lJ {
		goto aj
	}
	lL = 3
	lM = int32(uint32(fk) >> (uint(lL) % 32))
	if base.B2i32(lM-int32(uint32(gQ)>>(uint(lL)%32)) != 0)&base.B2i32(lK != 1) != 0 {
		goto aj
	}
	c6 = lM
	goto eB
eI:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(eS)<<1) {
		goto a
	}
	lP = gV & 3
	if base.F64_ge(eS, float64(0)) == 0 {
		goto eJ
	}
	if 1 < uint32(lP) {
		goto a
	}
	if base.F64_lt(eS, float64(1.073741824e+09)) != 0 {
		goto a
	}
	goto d
eJ:
	if lP == 0 {
		goto a
	}
	if base.F64_gt(eS, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	goto a
eF:
	vS = m.G35
	if c5 != vS {
		goto eK
	}
	vT = m.G12
	if d == k {
		i = vT
		goto b
	}
	lR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vU = m.G35
	if lR != vU {
		goto eL
	}
	gW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	vV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gW != vV {
		goto a
	}
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if vW != vX {
		goto a
	}
	vY = m.G12
	if gW == 1 {
		i = vY
		goto b
	}
	vZ = m.G12
	v0 = m.Env.Memcmp(m, fa, k+16, gW)
	a = m.M
	if v0 != 0 {
		goto a
	}
	i = vZ
	goto b
eG:
	lQ = vQ
	goto eH
eK:
	v8 = m.G36
	if c5 != v8 {
		goto d
	}
	v9 = m.G12
	if d == k {
		i = v9
		goto b
	}
	lT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	wa = m.G36
	if lT != wa {
		goto eM
	}
	fl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	wb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fl != wb {
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, uint32(k)+20))
	lV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	wc = m.G12
	if fl == 0 {
		i = wc
		goto b
	}
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(lV))))
	we = int32(*(*uint8)(unsafe.Add(a, uint32(lU))))
	if wd != we {
		goto a
	}
	wf = m.G12
	if fl == 1 {
		i = wf
		goto b
	}
	wg = m.G12
	wh = m.Env.Memcmp(m, lV, lU, fl)
	a = m.M
	if wh != 0 {
		goto a
	}
	i = wg
	goto b
eL:
	v1 = m.G36
	if lR != v1 {
		goto d
	}
	gX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gX != v2 {
		goto a
	}
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	lS = *(*int32)(unsafe.Add(a, uint32(k)+20))
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(lS))))
	if v3 != v4 {
		goto a
	}
	v5 = m.G12
	if gX == 1 {
		i = v5
		goto b
	}
	v6 = m.G12
	v7 = m.Env.Memcmp(m, fa, lS, gX)
	a = m.M
	if v7 != 0 {
		goto a
	}
	i = v6
	goto b
eM:
	wi = m.G35
	if lT != wi {
		goto d
	}
	fm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	wj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fm != wj {
		goto a
	}
	lW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	wk = m.G12
	if fm == 0 {
		i = wk
		goto b
	}
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(lW))))
	lX = k + 16
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(lX))))
	if wl != wm {
		goto a
	}
	wn = m.G12
	if fm == 1 {
		i = wn
		goto b
	}
	wo = m.G12
	wp = m.Env.Memcmp(m, lW, lX, fm)
	a = m.M
	if wp == 0 {
		i = wo
		goto b
	}
	goto a
eq:
	l6 = 0
	l7 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if l6 <= l7 {
		l8 = l7
		goto er
	}
	bs = f
	bt = b
	bu = l6
	bv = e
	bw = c
	bx = o
	by = gO
	bz = c
	bA = d
	bB = g
	bC = l
	bD = n
	bE = p
	bF = j
	bG = at
	bH = X
	bI = Y
	bJ = v
	bK = t
	bL = r
	bM = q
	bN = h
	bO = i
	goto e
f:
	if at == 0 {
		goto al
	}
	mm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < mm {
		goto al
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = mn
	if mn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
al:
	mo = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[0])))
	g0 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[16])))
	wN = *(*int32)(unsafe.Add(a, uint32(g0)+12))
	c8 = m.Env.X_PyDict_GetItem_KnownHash(m, wM, g0, wN)
	a = m.M
	if c8 == 0 {
		goto eN
	}
	mp = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < mp {
		bj = c8
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = mp + 1
	bj = c8
bR:
	wR = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	wS = m.G21
	if wR == wS {
		goto eO
	}
	cc = bj
	mw = -2147483647
	bT = 0
	mx = cS
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	wT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[17])))
	if bU == 0 {
		mG = cc
		mH = bT
		goto eQ
	}
	my = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < my {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = my + 1
eR:
	cd = m.Env.PyObject_Vectorcall(m, cc, mx, mw, bU)
	a = m.M
	if bT == 0 {
		goto am
	}
	mz = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < mz {
		goto am
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = mA
	if mA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
am:
	mB = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < mB {
		goto bS
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = mC
	if mC != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bS:
	mD = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < mD {
		goto bT
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = mE
	if mE != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bT:
	if cd != 0 {
		goto eS
	}
	mF = 0
	mG = mF
	mH = mF
eQ:
	pP = mG
	pQ = 0
	pR = 192
	pS = X
	pT = Y
	pU = v
	pV = mH
	goto aZ
bU:
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
	u = gZ
	goto f
bV:
	mg = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < mg {
		goto bW
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = mh
	if mh != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bW:
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[18])))
	wL = m.Env.PyObject_GetOptionalAttr(m, j, wK, b+96)
	a = m.M
	if wL != 0 {
		goto eT
	}
	mi = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mi {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = mi + 1
eU:
	bq = bp
eV:
	mk = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mk {
		goto bX
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ml
	if ml != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bX:
	c7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c7 {
		u = bq
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = c7 + 1
	if c7 == 1073741823 {
		u = bq
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = c7
	if c7 != 0 {
		u = bq
		goto f
	}
	gZ = bq
	goto bU
ev:
	wD = m.G1
	wE = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[18])))
	wF = m.Env.PyObject_GetOptionalAttr(m, bS, wE, b+96)
	a = m.M
	if wF != 0 {
		goto eW
	}
	wG = m.G12
	mc = *(*int32)(unsafe.Add(a, uint32(wG)))
	if 1073741823 < mc {
		goto eX
	}
	wH = m.G12
	*(*int32)(unsafe.Add(a, uint32(wH))) = mc + 1
eX:
	wI = m.G12
	bp = wI
	goto bV
es:
	if 1073741823 < bR {
		u = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bR + 1
	if bR == 1073741823 {
		u = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bR
	if bR == 0 {
		gZ = i
		goto bU
	}
	u = i
	goto f
et:
	wC = m.Env.PyObject_GetAttr(m, f, ma)
	a = m.M
	bS = wC
	goto eu
eW:
	md = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if md != 0 {
		bp = md
		goto bV
	}
	me = bS
	goto ew
eT:
	mj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if mj == 0 {
		pW = bp
		goto aX
	}
	bq = mj
	goto eV
eN:
	mq = m.Env.PyErr_Occurred(m)
	a = m.M
	if mq == 0 {
		goto eY
	}
	wO = m.G15
	wP = *(*int32)(unsafe.Add(a, uint32(wO)))
	wQ = m.Env.PyErr_GivenExceptionMatches(m, mq, wP)
	a = m.M
	if wQ == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eY:
	mr = Fn2866(m, g0)
	a = m.M
	if mr == 0 {
		goto aY
	}
	bj = mr
	goto bR
eO:
	g1 = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ms = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < ms {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(g2))) = ms + 1
eZ:
	mt = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < mt {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = mt + 1
e0:
	mu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mu {
		goto bY
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = mv
	if mv != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bY:
	cc = g1
	mw = 2
	bT = g2
	mx = b + 96
	goto eP
eS:
	g3 = 0
	au = Fn2981(m, cd, g3, g3)
	a = m.M
	if au == 0 {
		hv = cd
		hw = o
		hx = 194
		hy = l
		hz = n
		hA = p
		hB = j
		hC = u
		hD = X
		hE = Y
		hF = v
		hG = t
		hH = r
		hI = q
		hJ = g3
		goto Q
	}
	mI = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < mI {
		goto bZ
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = mJ
	if mJ != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bZ:
	mK = *(*int32)(unsafe.Add(a, uint32(au)+4))
	wU = m.G31
	if mK == wU {
		goto e1
	}
	wV = m.G30
	if mK != wV {
		goto e2
	}
	mL = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if mL != 2 {
		c9 = mL
		goto b0
	}
	mM = *(*int32)(unsafe.Add(a, uint32(au)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(mM)))
	mN = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < mN {
		mO = mM
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = mN + 1
	wW = *(*int32)(unsafe.Add(a, uint32(au)+12))
	mO = wW
e3:
	g4 = *(*int32)(unsafe.Add(a, uint32(mO)+4))
	mP = *(*int32)(unsafe.Add(a, uint32(g4)))
	if mP <= 1073741823 {
		mW = mP
		mX = fn
		g7 = g4
		goto b1
	}
	da = fn
	db = g4
b2:
	mY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mY {
		Z = da
		aa = db
		goto r
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mZ
	if mZ == 0 {
		m5 = au
		m6 = da
		m7 = db
		goto b3
	}
	Z = da
	aa = db
r:
	if X == 0 {
		goto an
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < m8 {
		goto an
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = m9
	if m9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
an:
	if Y == 0 {
		goto ao
	}
	na = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < na {
		goto ao
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = nb
	if nb != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ao:
	nc = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[0])))
	ha = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[19])))
	w8 = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	dd = m.Env.X_PyDict_GetItem_KnownHash(m, w7, ha, w8)
	a = m.M
	if dd == 0 {
		goto e4
	}
	nd = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < nd {
		bk = dd
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = nd + 1
	bk = dd
b4:
	xc = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	xd = m.G21
	if xc == xd {
		goto e5
	}
	ce = bk
	nk = -2147483648
	bW = 0
	nl = b + 96 | 4
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bW
	xe = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[20])))
	if bX != 0 {
		goto e7
	}
	nu = ce
	nv = bW
e8:
	nw = 0
	y = f
	z = b
	A = nw
	B = e
	C = nu
	w = c
	D = o
	E = 195
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = u
	O = Z
	P = aa
	Q = v
	R = t
	S = r
	T = q
	U = nv
	V = h
	W = nw
	goto c
b3:
	m.Env.X_Py_Dealloc(m, m5)
	a = m.M
	Z = m6
	aa = m7
	goto r
e2:
	g8 = 192
	aK = m.Env.PyObject_GetIter(m, au)
	a = m.M
	if aK != 0 {
		goto e9
	}
	fr = g8
	fs = 0
	goto n
b1:
	*(*int32)(unsafe.Add(a, uint32(g7))) = mW + 1
	da = mX
	db = g7
	goto b2
fa:
	fo = *(*int32)(unsafe.Add(a, uint32(au)+16))
	mU = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < mU {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = mU + 1
fb:
	g6 = *(*int32)(unsafe.Add(a, uint32(au)+20))
	mV = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741824 <= mV {
		da = fo
		db = g6
		goto b2
	}
	mW = mV
	mX = fo
	g7 = g6
	goto b1
b0:
	if c9 < 3 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	wX = m.G1
	wY = m.G24
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)))
	w0 = m.Env.PyErr_Format(m, wZ, wX+94881, b)
	a = m.M
	fr = 192
	fs = 0
	goto n
e1:
	mQ = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if mQ == 2 {
		goto fa
	}
	c9 = mQ
	goto b0
fc:
	g5 = 0
	mR = 192
	if c9 < g5 {
		fr = mR
		fs = g5
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c9
	mS = m.G1
	if c9 == 1 {
		goto fd
	}
	mT = 24961
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mS + mT
	w1 = m.G24
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	w3 = m.Env.PyErr_Format(m, w2, mS+48057, b+16)
	a = m.M
	fr = mR
	fs = g5
	goto n
fd:
	mT = 95378
	goto fe
e9:
	m0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < m0 {
		goto b5
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = m1
	if m1 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
b5:
	w4 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(w4)+112))
	bV = m.T0[g9].(func(*base.Module, int32) int32)(m, aK)
	a = m.M
	if bV == 0 {
		pI = 0
		goto a0
	}
	dc = m.T0[g9].(func(*base.Module, int32) int32)(m, aK)
	a = m.M
	if dc == 0 {
		pI = 1
		goto a0
	}
	m2 = 0
	w5 = m.T0[g9].(func(*base.Module, int32) int32)(m, aK)
	a = m.M
	w6 = Fn2961(m, w5, 2)
	a = m.M
	if !(m2 <= w6) {
		y = f
		z = b
		A = m2
		B = e
		C = bV
		w = c
		D = o
		E = g8
		F = c
		G = d
		H = g
		I = l
		J = n
		K = p
		L = j
		N = u
		O = X
		P = Y
		Q = v
		R = t
		S = r
		T = q
		U = dc
		V = h
		W = aK
		goto c
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < m3 {
		Z = bV
		aa = dc
		goto r
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = m4
	if m4 != 0 {
		Z = bV
		aa = dc
		goto r
	}
	m5 = aK
	m6 = bV
	m7 = dc
	goto b3
e4:
	ne = m.Env.PyErr_Occurred(m)
	a = m.M
	if ne == 0 {
		goto ff
	}
	w9 = m.G15
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	xb = m.Env.PyErr_GivenExceptionMatches(m, ne, xa)
	a = m.M
	if xb == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ff:
	nf = Fn2866(m, ha)
	a = m.M
	if nf == 0 {
		goto a2
	}
	bk = nf
	goto b4
e5:
	hb = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ng = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < ng {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = ng + 1
fg:
	nh = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < nh {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = nh + 1
fh:
	ni = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ni {
		goto b6
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = nj
	if nj != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
b6:
	ce = hb
	nk = 1
	bW = hc
	nl = b + 96
	goto e6
fi:
	if v == 0 {
		goto ap
	}
	nx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < nx {
		goto ap
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ny
	if ny != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	de = 204
	s = m.Env.PyDict_New(m)
	a = m.M
	if s != 0 {
		goto fj
	}
	do = de
	dp = ac
	dq = t
	dr = r
	ds = q
	dt = 0
	goto k
e7:
	nm = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < nm {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = nm + 1
fk:
	ac = m.Env.PyObject_Vectorcall(m, ce, nl, nk, bX)
	a = m.M
	if bW == 0 {
		goto aq
	}
	nn = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < nn {
		goto aq
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = no
	if no != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aq:
	np = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < np {
		goto b7
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = nq
	if nq != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
b7:
	nr = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < nr {
		goto b8
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ns
	if ns != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
b8:
	if ac != 0 {
		goto fi
	}
	nt = 0
	nu = nt
	nv = nt
	goto e8
fj:
	hd = 0
	xf = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[21])))
	xh = m.Env.PyDict_SetItem(m, s, xg, aa)
	a = m.M
	if xh < hd {
		ht = de
		hu = hd
		goto R
	}
	xi = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[22])))
	xj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nA = *(*int32)(unsafe.Add(a, uint32(xj)+72))
	if nA == 0 {
		goto fl
	}
	xk = m.T0[nA].(func(*base.Module, int32, int32) int32)(m, d, nz)
	a = m.M
	bY = xk
fm:
	if bY != 0 {
		goto fn
	}
	ht = 205
	hu = hd
	goto R
fl:
	xl = m.Env.PyObject_GetAttr(m, d, nz)
	a = m.M
	bY = xl
	goto fm
fn:
	nB = 0
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[23])))
	xo = m.Env.PyDict_SetItem(m, s, xn, bY)
	a = m.M
	if !(nB <= xo) {
		pP = s
		pQ = bY
		pR = de
		pS = Z
		pT = aa
		pU = ac
		pV = nB
		goto aZ
	}
	nC = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < nC {
		goto b9
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = nD
	if nD != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
b9:
	xp = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[10])))
	xq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nF = *(*int32)(unsafe.Add(a, uint32(xq)+72))
	if nF == 0 {
		goto fo
	}
	xr = m.T0[nF].(func(*base.Module, int32, int32) int32)(m, p, nE)
	a = m.M
	aO = xr
fp:
	he = 0
	if aO == he {
		hs = he
		goto S
	}
	nG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < nG {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = nG + 1
fq:
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nH
	xt = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	ad = m.Env.PyObject_VectorcallMethod(m, xu, b+96, int32(-2147483647), nH)
	a = m.M
	nI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < nI {
		goto ar
	}
	hf = nI + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hf
	if hf != 0 {
		nK = hf
		goto fr
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	nJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < nJ {
		goto ar
	}
	nK = nJ
fr:
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = nL
	if nL != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ar:
	if ad == 0 {
		hs = he
		goto S
	}
	xv = m.G12
	if ad == xv {
		goto ca
	}
	xw = m.G11
	if ad == xw {
		goto ca
	}
	xx = m.G5
	if ad != xx {
		goto fs
	}
ca:
	xy = m.G12
	nO = base.B2i32(ad == xy)
ft:
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if nO == 0 {
		goto fu
	}
	if 1073741823 < bZ {
		goto cb
	}
	nP = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = nP
	if nP != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cb:
	if lj|base.B2i32(n == vb) != 0 {
		nS = lj
		goto fv
	}
	nQ = 0
	nR = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if nR < nQ {
		hs = nQ
		goto S
	}
	nS = nR
fv:
	xz = m.G12
	xA = m.G11
	if nS != 0 {
		goto fw
	}
	df = xz
fx:
	nT = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < nT {
		aY = df
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = nT + 1
	aY = df
l:
	nU = 0
	xB = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[24])))
	xD = m.Env.PyDict_SetItem(m, s, xC, aY)
	a = m.M
	if nU <= xD {
		goto fy
	}
	y = f
	z = b
	A = s
	B = e
	C = aY
	w = c
	D = o
	E = de
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = u
	O = Z
	P = aa
	Q = ac
	R = t
	S = r
	T = q
	U = 0
	V = h
	W = nU
	goto c
fo:
	xs = m.Env.PyObject_GetAttr(m, p, nE)
	a = m.M
	aO = xs
	goto fp
fs:
	nM = 0
	nN = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if nM <= nN {
		nO = nN
		goto ft
	}
	pG = nM
	pH = ad
	goto a3
fu:
	if 1073741823 < bZ {
		aY = ad
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bZ + 1
	if bZ == 1073741823 {
		aY = ad
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bZ
	if bZ != 0 {
		aY = ad
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	aY = ad
	goto l
fw:
	df = xA
	goto fx
fy:
	nV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < nV {
		goto cc
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = nW
	if nW != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cc:
	nX = 0
	xE = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[25])))
	xG = m.Env.PyDict_SetItem(m, s, xF, ac)
	a = m.M
	if xG < nX {
		ht = de
		hu = nX
		goto R
	}
	if t == 0 {
		goto as
	}
	nY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nY {
		goto as
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = nZ
	if nZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
as:
	xH = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[26])))
	xI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(xI)+72))
	if n1 == 0 {
		goto fz
	}
	xJ = m.T0[n1].(func(*base.Module, int32, int32) int32)(m, j, n0)
	a = m.M
	aP = xJ
fA:
	n2 = 209
	br = 0
	if aP == br {
		hr = n2
		goto T
	}
	xL = m.G12
	if aP == xL {
		goto cd
	}
	xM = m.G11
	if aP == xM {
		goto cd
	}
	xN = m.G5
	if aP != xN {
		goto fB
	}
cd:
	xO = m.G12
	n6 = base.B2i32(aP == xO)
fC:
	n7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < n7 {
		goto ce
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = n8
	if n8 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ce:
	if n6 == 0 {
		goto s
	}
	xP = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[26])))
	xQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	oa = *(*int32)(unsafe.Add(a, uint32(xQ)+72))
	if oa == 0 {
		goto fD
	}
	xR = m.T0[oa].(func(*base.Module, int32, int32) int32)(m, j, n9)
	a = m.M
	b0 = xR
fE:
	ob = 210
	if b0 == 0 {
		hr = ob
		goto T
	}
	oc = 0
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[26])))
	xV = m.Env.PyDict_SetItem(m, s, xU, b0)
	a = m.M
	if oc <= xV {
		goto fF
	}
	od = 0
	y = f
	z = b
	A = b0
	B = e
	C = oc
	w = c
	D = o
	E = ob
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = u
	O = Z
	P = aa
	Q = ac
	R = s
	S = r
	T = q
	U = od
	V = h
	W = od
	goto c
fz:
	xK = m.Env.PyObject_GetAttr(m, j, n0)
	a = m.M
	aP = xK
	goto fA
fB:
	n3 = 0
	n4 = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	if n3 <= n4 {
		n6 = n4
		goto fC
	}
	n5 = 0
	y = f
	z = b
	A = aP
	B = e
	C = n3
	w = c
	D = o
	E = n2
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = u
	O = Z
	P = aa
	Q = ac
	R = s
	S = r
	T = q
	U = n5
	V = h
	W = n5
	goto c
s:
	xW = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[27])))
	xY = m.Env.PyObject_GetOptionalAttr(m, j, xX, b+96)
	a = m.M
	if xY != 0 {
		goto fG
	}
	xZ = m.G5
	og = *(*int32)(unsafe.Add(a, uint32(xZ)))
	if 1073741823 < og {
		goto fH
	}
	x0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(x0))) = og + 1
fH:
	x1 = m.G5
	aH = x1
fI:
	if r == 0 {
		goto at
	}
	oi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < oi {
		goto at
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = oj
	if oj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	x2 = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[28])))
	x4 = m.Env.PyObject_GetOptionalAttr(m, j, x3, b+96)
	a = m.M
	if x4 != 0 {
		goto fJ
	}
	x5 = m.G5
	ok = *(*int32)(unsafe.Add(a, uint32(x5)))
	if 1073741823 < ok {
		goto fK
	}
	x6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(x6))) = ok + 1
fK:
	x7 = m.G5
	aQ = x7
fL:
	if q == 0 {
		goto au
	}
	om = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < om {
		goto au
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = on
	if on != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	x8 = m.G12
	if aH == x8 {
		goto cf
	}
	x9 = m.G11
	if aH == x9 {
		goto cf
	}
	ya = m.G5
	if aH != ya {
		goto fM
	}
cf:
	yb = m.G12
	oq = base.B2i32(aH == yb)
fN:
	yc = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[0])))
	if oq == 0 {
		goto fO
	}
	yd = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[29])))
	ye = *(*int32)(unsafe.Add(a, uint32(hg)+12))
	dg = m.Env.X_PyDict_GetItem_KnownHash(m, or, hg, ye)
	a = m.M
	if dg == 0 {
		goto fP
	}
	os = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < os {
		bl = dg
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = os + 1
	bl = dg
cg:
	yi = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	yj = m.G21
	if yi == yj {
		goto fQ
	}
	dh = bl
	cf = 0
	oz = -2147483647
	oA = cS
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cf
	cg = Fn2861(m, dh, oA, oz)
	a = m.M
	if cf == 0 {
		goto av
	}
	oB = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < oB {
		goto av
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = oC
	if oC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
av:
	oD = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < oD {
		goto ch
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = oE
	if oE != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
ch:
	oF = 214
	if cg == 0 {
		pD = oF
		goto a6
	}
	oG = 0
	yk = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[30])))
	ym = m.Env.PyDict_SetItem(m, s, yl, cg)
	a = m.M
	if ym < oG {
		pz = oG
		pA = oF
		pB = cg
		goto a7
	}
	oH = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < oH {
		goto g
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = oI
	if oI == 0 {
		o5 = cg
		goto ci
	}
g:
	yD = m.G1
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[31])))
	yF = m.Env.PyObject_GetOptionalAttr(m, j, yE, b+96)
	a = m.M
	if yF != 0 {
		goto fS
	}
	yG = m.G5
	o6 = *(*int32)(unsafe.Add(a, uint32(yG)))
	if 1073741823 < o6 {
		goto fT
	}
	yH = m.G5
	*(*int32)(unsafe.Add(a, uint32(yH))) = o6 + 1
fT:
	yI = m.G5
	dm = 0
	b1 = yI
t:
	pc = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < pc {
		goto cj
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = pd
	if pd != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
cj:
	if dm == 0 {
		goto ck
	}
	pe = 0
	yL = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[31])))
	yN = m.G12
	yO = m.Env.PyDict_SetItem(m, s, yM, yN)
	a = m.M
	if pe <= yO {
		goto ck
	}
	pE = pe
	pF = 218
	goto a4
fD:
	xS = m.Env.PyObject_GetAttr(m, j, n9)
	a = m.M
	b0 = xS
	goto fE
fF:
	oe = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < oe {
		goto s
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = of
	if of != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto s
fG:
	oh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if oh != 0 {
		aH = oh
		goto fI
	}
	hr = 211
	goto T
fJ:
	ol = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ol != 0 {
		aQ = ol
		goto fL
	}
	do = 212
	dp = ac
	dq = s
	dr = aH
	ds = q
	dt = br
	goto k
fM:
	oo = 0
	op = m.Env.PyObject_IsTrue(m, aH)
	a = m.M
	if oo <= op {
		oq = op
		goto fN
	}
	pE = oo
	pF = 213
	goto a4
ci:
	m.Env.X_Py_Dealloc(m, o5)
	a = m.M
	goto g
fO:
	yn = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[32])))
	yo = *(*int32)(unsafe.Add(a, uint32(hj)+12))
	di = m.Env.X_PyDict_GetItem_KnownHash(m, or, hj, yo)
	a = m.M
	if di == 0 {
		goto fU
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(di)))
	if oJ < 1073741824 {
		goto fV
	}
	if aQ != di {
		goto aw
	}
	goto g
fP:
	ot = m.Env.PyErr_Occurred(m)
	a = m.M
	if ot == 0 {
		goto fW
	}
	yf = m.G15
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	yh = m.Env.PyErr_GivenExceptionMatches(m, ot, yg)
	a = m.M
	if yh == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fW:
	ou = Fn2866(m, hg)
	a = m.M
	if ou == 0 {
		goto a5
	}
	bl = ou
	goto cg
fQ:
	hh = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ov = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < ov {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(hi))) = ov + 1
fX:
	ow = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < ow {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(hh))) = ow + 1
fY:
	ox = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ox {
		goto cl
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = oy
	if oy != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cl:
	dh = hh
	cf = hi
	oz = 2
	oA = b + 96
	goto fR
aw:
	oN = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[0])))
	hm = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[29])))
	yu = *(*int32)(unsafe.Add(a, uint32(hm)+12))
	dk = m.Env.X_PyDict_GetItem_KnownHash(m, yt, hm, yu)
	a = m.M
	if dk == 0 {
		goto fZ
	}
	oO = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < oO {
		bm = dk
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = oO + 1
	bm = dk
cm:
	yy = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	yz = m.G21
	if yy == yz {
		goto f0
	}
	dl = bm
	ch = 0
	oV = -2147483647
	oW = cS
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ch
	ci = Fn2861(m, dl, oW, oV)
	a = m.M
	if ch == 0 {
		goto ax
	}
	oX = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < oX {
		goto ax
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = oY
	if oY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
ax:
	oZ = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < oZ {
		goto cn
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = o0
	if o0 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
cn:
	o1 = 216
	if ci == 0 {
		pD = o1
		goto a6
	}
	o2 = 0
	yA = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[28])))
	yC = m.Env.PyDict_SetItem(m, s, yB, ci)
	a = m.M
	if yC < o2 {
		pz = o2
		pA = o1
		pB = ci
		goto a7
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < o3 {
		goto g
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = o4
	if o4 != 0 {
		goto g
	}
	o5 = ci
	goto ci
co:
	if 1073741823 < hl {
		goto cp
	}
	oM = hl + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = oM
	if oM != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	if aQ != dj {
		goto aw
	}
	goto g
fU:
	oL = m.Env.PyErr_Occurred(m)
	a = m.M
	if oL == 0 {
		goto f2
	}
	yp = m.G15
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	yr = m.Env.PyErr_GivenExceptionMatches(m, oL, yq)
	a = m.M
	if yr == 0 {
		goto a8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f2:
	hk = Fn2866(m, hj)
	a = m.M
	if hk == 0 {
		goto a8
	}
	ys = *(*int32)(unsafe.Add(a, uint32(hk)))
	dj = hk
	hl = ys
	goto co
fV:
	oK = oJ + 1
	*(*int32)(unsafe.Add(a, uint32(di))) = oK
	dj = di
	hl = oK
	goto co
cp:
	if aQ == dj {
		goto g
	}
	goto aw
fZ:
	oP = m.Env.PyErr_Occurred(m)
	a = m.M
	if oP == 0 {
		goto f3
	}
	yv = m.G15
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	yx = m.Env.PyErr_GivenExceptionMatches(m, oP, yw)
	a = m.M
	if yx == 0 {
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f3:
	oQ = Fn2866(m, hm)
	a = m.M
	if oQ == 0 {
		goto a9
	}
	bm = oQ
	goto cm
f0:
	hn = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	oR = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < oR {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(ho))) = oR + 1
f4:
	oS = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < oS {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(hn))) = oS + 1
f5:
	oT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oT {
		goto cq
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = oU
	if oU != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cq:
	dl = hn
	ch = ho
	oV = 2
	oW = b + 96
	goto f1
fS:
	o7 = 217
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aR == 0 {
		cj = o7
		ck = br
		goto h
	}
	o8 = m.G12
	hp = base.B2i32(aR == o8)
	if aR == o8 {
		dm = hp
		b1 = aR
		goto t
	}
	yJ = m.G11
	if aR == yJ {
		dm = hp
		b1 = aR
		goto t
	}
	yK = m.G5
	if aR == yK {
		dm = hp
		b1 = aR
		goto t
	}
	o9 = 0
	pa = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if o9 <= pa {
		dm = pa
		b1 = aR
		goto t
	}
	pb = 0
	y = f
	z = b
	A = aR
	B = e
	C = o9
	w = c
	D = o
	E = o7
	F = c
	G = d
	H = g
	I = l
	J = n
	K = p
	L = j
	N = u
	O = Z
	P = aa
	Q = ac
	R = s
	S = aH
	T = aQ
	U = pb
	V = h
	W = pb
	goto c
ck:
	pf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if pf <= fp {
		goto cr
	}
	if fp <= pf>>1 {
		goto cr
	}
	pg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < pg {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = pg + 1
f6:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fp + 1
	yP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(yP+fp<<2))) = s
	bo = gM
	at = u
	X = Z
	Y = aa
	v = ac
	t = s
	r = aH
	q = aQ
	aN = j
	aX = p
	goto bI
cr:
	yQ = m.Env.PyList_Append(m, e, s)
	a = m.M
	if yQ != -1 {
		bo = gM
		at = u
		X = Z
		Y = aa
		v = ac
		t = s
		r = aH
		q = aQ
		aN = j
		aX = p
		goto bI
	}
	goto dx
cE:
	pM = 95378
	goto cF
cB:
	qE = 95378
	goto cC
}
func Fn2998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	a := m.M
	var o, ti, b, c, Y, jg, tj, tk, tl, jh, tm, tn, to, tp, tq, tr int32
	var ts, ji, jj, jk, jl, tt, tu, tv, tw, tx, ty, tz, jm, jn, jo, jp int32
	var tA, tB, tC, tD, tE, tF, tG, jq, jr, js, jt, tH, tI, tJ, tK, tL int32
	var tM, tN, ju, jv, jw, jx, tO, tP, tQ, tR, tS, tT, tU, jy, jz, jA int32
	var jB, tV, tW, tX, d, jC, tY, tZ, t0, jD, t1, t2, t3, t4, t5, t6 int32
	var t7, jE, jF, jG, jH, t8, t9, ua, hu, e, g, aq, h, as, gv, i int32
	var aw, jI, ub, hv, uc, eU, jJ, jK, ud, ue, uf, jL, ax, hw, hx, bo int32
	var ay, ug, uh, ui, jM, uj, jN, jO, jP, jQ, hy, aT, eV, ak, uk, ul int32
	var um, jR, jS, jT, az, un, hz, gw, jU, bp, eW, aA, jV, jW, jX, jY int32
	var uo, up, hA, hB, jZ, j0, j1, j2, dM, j3, eX, j4, j, j5, j6, j7 int32
	var j8, j9, ka, hC, kb, uq, hD, ur, eY, kc, kd, us, ut, uu, ke, aL int32
	var kf, dN, hE, uv, uw, hF, hG, kg, kh, ki, kj, dO, kk, cK, kl, ux int32
	var cL, km, l, kn, ko, kp, kq, kr, ks, kt, ku, hH, kv, kw, kx, at int32
	var ky, uy, hI, uz, eZ, kz, kA, uA, uB, uC, kB, aU, uD, uE, hJ, hK int32
	var kC, kD, kE, kF, dP, e0, kG, kH, k, kI, kJ, kK, kL, hL, kM, uF int32
	var hM, uG, e1, kN, kO, uH, uI, uJ, kP, aV, uK, uL, hN, hO, kQ, kR int32
	var kS, kT, dQ, cM, kU, kV, uM, cN, kW, al, kX, kY, kZ, k0, k1, k2 int32
	var k3, k4, k5, k6, uN, uO, k7, k8, gx, k9, uP, la, hP, lb, lc, e2 int32
	var uQ, uR, uS, uT, hQ, ld, le, lf, uU, uV, uW, gy, lg, hR, lh, li int32
	var hS, lj, e3, e4, lk, ll, aB, lm, ln, uX, hT, cO, e5, lo, uY, uZ int32
	var aM, lp, lq, lr, ls, lt, f, n, u0, u1, bq, u2, lu, u3, lv, u4 int32
	var u5, aW, lw, lx, ly, lz, lA, lB, br, lC, lD, u6, u7, hU, hV, lE int32
	var lF, lG, lH, e6, hW, lI, lJ, aC, lK, lL, lM, u8, u9, lN, lO, lP int32
	var lQ, lR, gz, va, lS, e7, vb, gA, hX, gB, gC, lT, gD, U, e8, hY int32
	var hZ, e9, aE, p, ag, q, ah, ai, vc, vd, lU, ve, h0, lV, h1, lW int32
	var lX, h2, h3, lY, lZ, vf, vg, vh, ma, mb, mc, vi, vj, bs, vk, md int32
	var vl, me, vm, vn, aN, dR, mf, mg, vo, mh, mi, mj, mk, h4, aX, fa int32
	var aY, vp, vq, h5, h6, ml, mm, mn, mo, mp, fb, h7, mq, aD, mr, ms int32
	var mt, mu, mv, vr, vs, mw, mx, my, gE, mz, vt, mA, vu, gF, h8, gG int32
	var gH, mB, Q, gI, fc, mC, R, r, aF, S, s, t, vv, vw, mD, vx int32
	var h9, mE, ia, mF, mG, ib, ic, mH, mI, vy, vz, vA, mJ, mK, mL, vB int32
	var vC, vD, vE, mM, mN, fd, bt, gJ, ar, mO, vF, fe, mP, vG, mQ, mR int32
	var id, mS, vH, cP, mT, dS, vI, mU, mV, mW, vJ, mX, mY, mZ, m0, vK int32
	var vL, vM, m1, m2, vN, vO, vP, vQ, vR, vS, vT, vU, vV, vW, vX, vY int32
	var vZ, v0, v1, m3, m4, v2, v3, v4, v5, v6, v7, v8, m5, m6, v9, wa int32
	var wb, wc, wd, aG, we, wf, cQ, dT, wg, wh, dU, m7, m8, m9, na, wi int32
	var wj, ie, ig, nb, nc, nd, ne, nf, dV, gK, ng, nh, wk, cR, ni, nj int32
	var nk, nl, nm, nn, no, np, ih, nq, nr, ns, nt, gL, gM, gN, V, dW int32
	var wl, wm, bu, wn, wo, ii, ij, nu, nv, nw, nx, ff, ik, ny, nz, T int32
	var nA, nB, nC, nD, wp, wq, wr, bv, ws, wt, il, im, nE, nF, nG, nH int32
	var nI, nJ, cS, fg, wu, cT, nK, W, nL, nM, nN, nO, in, nP, wv, ww int32
	var nQ, nR, gO, nS, wx, io, gP, nT, wy, nU, ip, nV, nW, fh, wz, wA int32
	var wB, wC, nX, nY, nZ, wD, wE, wF, gQ, n0, gR, n1, iq, n2, n3, ir int32
	var n4, n5, fi, fj, fk, n6, n7, au, n8, n9, wG, wH, gS, dX, oa, wI int32
	var dY, wJ, fl, ob, wK, wL, oc, od, oe, of, og, oh, Z, aa, ab, wM int32
	var wN, wO, wP, oi, oj, cU, ok, ol, wQ, om, wR, on, wS, wT, bw, oo int32
	var dZ, wU, aO, op, oq, or, os, ot, ou, wV, wW, gT, ov, is, ow, ox int32
	var oy, oz, oA, wX, wY, wZ, w0, oB, oC, oD, d0, w1, w2, w3, aP, oE int32
	var oF, oG, oH, w4, w5, gU, oI, it, oJ, oK, oL, oM, oN, w6, w7, w8 int32
	var w9, oO, oP, oQ, oR, oS, xa, xb, gV, oT, oU, cV, cW, oV, iu, iv int32
	var iw, oW, oX, xc, xd, xe, xf, xg, oY, oZ, o0, o1, o2, o3, o4, o5 int32
	var o6, o7, o8, o9, d1, am, xh, xi, bx, xj, xk, ix, iy, pa, pb, pc int32
	var pd, fm, pe, iz, pf, X, pg, ph, pi, pj, xl, xm, xn, by, xo, xp int32
	var iA, iB, pk, pl, pm, pn, po, gW, pp, d2, xq, cX, pq, ac, pr, ps int32
	var pt, pu, pv, pw, px, py, pz, xr, xs, pA, pB, gX, pC, xt, iC, gY int32
	var pD, xu, pE, iD, pF, pG, fn, xv, xw, xx, xy, iE, pH, pI, pJ, xz int32
	var xA, xB, gZ, pK, g0, pL, iF, pM, pN, pO, pP, iG, fo, fp, fq, pQ int32
	var pR, av, pS, pT, xC, pU, xD, g1, d3, xE, d4, xF, fr, pV, xG, xH int32
	var pW, pX, pY, pZ, p0, p1, ad, ae, af, xI, xJ, xK, xL, p2, p3, p4 int32
	var p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, xM, qh, xN, qi int32
	var xO, xP, bz, d5, qj, xQ, aQ, g2, qk, ql, qm, qn, qo, xR, xS, g3 int32
	var qp, iH, qq, qr, qs, qt, qu, xT, xU, xV, xW, qv, qw, qx, qy, qz int32
	var qA, qB, qC, qD, qE, qF, qG, qH, qI, d6, xX, xY, xZ, aR, qJ, qK int32
	var qL, qM, x0, x1, g4, qN, iI, qO, qP, qQ, qR, qS, x2, x3, x4, x5 int32
	var qT, qU, qV, qW, qX, x6, x7, g5, qY, qZ, d7, d8, q0, q1, q2, q3 int32
	var q4, q5, q6, q7, q8, q9, iJ, iK, iL, ra, rb, x8, x9, ya, yb, yc int32
	var iM, iN, iO, rc, rd, re, rf, rg, rh, ri, rj, rk, iP, rl, rm, rn int32
	var ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, cY, ry, rz, rA, yd, rB int32
	var rC, ye, yf, yg, iQ, iR, rD, rE, rF, rG, rH, rI, d9, rJ, rK, rL int32
	var rM, bA, bB, rN, aZ, aS, rO, aH, rP, rQ, rR, rS, rT, rU, rV, rW int32
	var rX, rY, rZ, r0, r1, r2, iS, aI, iT, iU, ap, r3, an, aJ, aK, ao int32
	var r4, aj, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8 int32
	var i9, ja, jb, jc, jd, je, jf, r5, r6, r7, r8, r9, sa, sb, sc, sd int32
	var se, sf, sg, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr, ss, g6 int32
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm int32
	var hn, ho, hp, hq, hr, ea, hs, ht, st, su, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, sv, sw, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, sx, sy, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, sz, sA int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq int32
	var er, es, et, eu, ev, ew, ex, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, sB, sC int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, sD, sE, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, sF, gc, gd, ge, gf, gg, gh, sG, sH, gi, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, sI, sJ, sK, sL, sM, sN, sO, sP int32
	var sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5 int32
	var s6, s7, s8, s9, ta, tb, tc, td, te, tf, tg, th int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = uT, uW, wC, wF, wU, w3, xg, xy, xB, xQ, xZ, yc, yg
	o = 0
	ti = m.G0
	b = ti - 176
	m.G0 = b
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto cz
	}
	Y = 0
	u = Y
	v = Y
	w = Y
	x = Y
	y = Y
	z = Y
	A = b
	B = o
	C = Y
	D = 594
	E = Y
	F = Y
	G = Y
	H = Y
	I = Y
	J = Y
	K = Y
	L = Y
	N = Y
	O = Y
	P = Y
a:
	sF = m.G1
	Fn2863(m, sF+48282, D, sF+2139)
	a = m.M
	gc = u
	gd = v
	ge = w
	gf = x
	gg = y
	gh = z
	sG = A
	sH = B
	gi = C
	gj = E
	gk = F
	gl = G
	gm = H
	gn = I
	gp = J
	gq = K
	gr = L
	gs = N
	gt = O
	gu = P
cA:
	if gi == 0 {
		goto C
	}
	sI = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < sI {
		goto C
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = sJ
	if sJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
C:
	if gg == 0 {
		goto D
	}
	sK = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < sK {
		goto D
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = sL
	if sL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
D:
	if gu == 0 {
		goto E
	}
	sM = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < sM {
		goto E
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = sN
	if sN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
E:
	if gt == 0 {
		goto F
	}
	sO = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < sO {
		goto F
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = sP
	if sP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
F:
	if gs == 0 {
		goto G
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < sQ {
		goto G
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = sR
	if sR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
G:
	if gr == 0 {
		goto H
	}
	sS = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < sS {
		goto H
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = sT
	if sT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
H:
	if gq == 0 {
		goto I
	}
	sU = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < sU {
		goto I
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = sV
	if sV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
I:
	if gp == 0 {
		goto J
	}
	sW = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < sW {
		goto J
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = sX
	if sX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
J:
	if gn == 0 {
		goto K
	}
	sY = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < sY {
		goto K
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = sZ
	if sZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
K:
	if gm == 0 {
		goto L
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < s0 {
		goto L
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = s1
	if s1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
L:
	if gl == 0 {
		goto M
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < s2 {
		goto M
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = s3
	if s3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
M:
	if gh == 0 {
		goto N
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < s4 {
		goto N
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = s5
	if s5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
N:
	if gd == 0 {
		goto O
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < s6 {
		goto O
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = s7
	if s7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
O:
	if gk == 0 {
		goto P
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < s8 {
		goto P
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = s9
	if s9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
P:
	if gj == 0 {
		goto Q
	}
	ta = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < ta {
		goto Q
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = tb
	if tb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
Q:
	if ge == 0 {
		goto R
	}
	tc = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < tc {
		goto R
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = td
	if td != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
R:
	if gf == 0 {
		goto S
	}
	te = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < te {
		goto S
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = tf
	if tf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
S:
	if gc == 0 {
		goto T
	}
	tg = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < tg {
		goto T
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = th
	if th != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
T:
	m.G0 = sG + 176
	return sH
cz:
	jg = 0
	tj = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[33])))
	tl = m.Env.PyDict_SetItem(m, c, tk, l0)
	a = m.M
	if tl < jg {
		r4 = jg
		goto ao
	}
	jh = 0
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[34])))
	to = m.Env.PyDict_SetItem(m, c, tn, l1)
	a = m.M
	if to < jh {
		r4 = jh
		goto ao
	}
	tp = m.G12
	if l3 == tp {
		goto ap
	}
	tq = m.G11
	if l3 == tq {
		goto ap
	}
	tr = m.G5
	if l3 != tr {
		goto cB
	}
ap:
	ts = m.G12
	jk = base.B2i32(l3 == ts)
cC:
	if jk == 0 {
		goto aq
	}
	jl = 0
	tt = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[35])))
	tv = m.Env.PyDict_SetItem(m, c, tu, l3)
	a = m.M
	if jl <= tv {
		goto aq
	}
	aJ = jl
	aK = 596
b:
	ao = 0
	u = aJ
	v = ao
	w = ao
	x = ao
	y = ao
	z = ao
	A = b
	B = o
	C = c
	D = aK
	E = ao
	F = ao
	G = ao
	H = ao
	I = ao
	J = ao
	K = ao
	L = ao
	N = ao
	O = ao
	P = ao
	goto a
e:
	sD = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < sD {
		u = co
		v = cp
		w = cr
		x = cs
		y = ct
		z = cu
		A = cv
		B = cw
		C = cx
		D = cy
		E = cz
		F = cA
		G = cB
		H = cC
		I = cD
		J = cE
		K = cF
		L = cG
		N = cH
		O = cI
		P = cJ
		goto a
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = sE
	if sE != 0 {
		u = co
		v = cp
		w = cr
		x = cs
		y = ct
		z = cu
		A = cv
		B = cw
		C = cx
		D = cy
		E = cz
		F = cA
		G = cB
		H = cC
		I = cD
		J = cE
		K = cF
		L = cG
		N = cH
		O = cI
		P = cJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	u = co
	v = cp
	w = cr
	x = cs
	y = ct
	z = cu
	A = cv
	B = cw
	C = cx
	D = cy
	E = cz
	F = cA
	G = cB
	H = cC
	I = cD
	J = cE
	K = cF
	L = cG
	N = cH
	O = cI
	P = cJ
	goto a
j:
	if eA == 0 {
		u = ey
		v = ez
		w = eB
		x = eC
		y = eD
		z = eE
		A = eF
		B = eG
		C = eH
		D = eI
		E = eJ
		F = eK
		G = eL
		H = eM
		I = eN
		J = eO
		K = eP
		L = eQ
		N = eR
		O = eS
		P = eT
		goto a
	}
	co = ey
	cp = ez
	cq = eA
	cr = eB
	cs = eC
	ct = eD
	cu = eE
	cv = eF
	cw = eG
	cx = eH
	cy = eI
	cz = eJ
	cA = eK
	cB = eL
	cC = eM
	cD = eN
	cE = eO
	cF = eP
	cG = eQ
	cH = eR
	cI = eS
	cJ = eT
	goto e
U:
	sB = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < sB {
		ey = fP
		ez = fQ
		eA = fS
		eB = fT
		eC = fU
		eD = fV
		eE = fW
		eF = fX
		eG = fY
		eH = fZ
		eI = f0
		eJ = f1
		eK = f2
		eL = f3
		eM = f4
		eN = f5
		eO = f6
		eP = f7
		eQ = f8
		eR = f9
		eS = ga
		eT = gb
		goto j
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = sC
	if sC != 0 {
		ey = fP
		ez = fQ
		eA = fS
		eB = fT
		eC = fU
		eD = fV
		eE = fW
		eF = fX
		eG = fY
		eH = fZ
		eI = f0
		eJ = f1
		eK = f2
		eL = f3
		eM = f4
		eN = f5
		eO = f6
		eP = f7
		eQ = f8
		eR = f9
		eS = ga
		eT = gb
		goto j
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
	ey = fP
	ez = fQ
	eA = fS
	eB = fT
	eC = fU
	eD = fV
	eE = fW
	eF = fX
	eG = fY
	eH = fZ
	eI = f0
	eJ = f1
	eK = f2
	eL = f3
	eM = f4
	eN = f5
	eO = f6
	eP = f7
	eQ = f8
	eR = f9
	eS = ga
	eT = gb
	goto j
k:
	if ed == 0 {
		ey = eb
		ez = ec
		eA = ee
		eB = ef
		eC = eg
		eD = eh
		eE = ei
		eF = ej
		eG = ek
		eH = el
		eI = em
		eJ = en
		eK = eo
		eL = ep
		eM = eq
		eN = er
		eO = es
		eP = et
		eQ = eu
		eR = ev
		eS = ew
		eT = ex
		goto j
	}
	fP = eb
	fQ = ec
	fR = ed
	fS = ee
	fT = ef
	fU = eg
	fV = eh
	fW = ei
	fX = ej
	fY = ek
	fZ = el
	f0 = em
	f1 = en
	f2 = eo
	f3 = ep
	f4 = eq
	f5 = er
	f6 = es
	f7 = et
	f8 = eu
	f9 = ev
	ga = ew
	gb = ex
	goto U
f:
	sz = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < sz {
		eb = b0
		ec = b1
		ed = b3
		ee = b4
		ef = b5
		eg = b6
		eh = b7
		ei = b8
		ej = b9
		ek = ca
		el = cb
		em = cc
		en = cd
		eo = ce
		ep = cf
		eq = cg
		er = ch
		es = ci
		et = cj
		eu = ck
		ev = cl
		ew = cm
		ex = cn
		goto k
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = sA
	if sA != 0 {
		eb = b0
		ec = b1
		ed = b3
		ee = b4
		ef = b5
		eg = b6
		eh = b7
		ei = b8
		ej = b9
		ek = ca
		el = cb
		em = cc
		en = cd
		eo = ce
		ep = cf
		eq = cg
		er = ch
		es = ci
		et = cj
		eu = ck
		ev = cl
		ew = cm
		ex = cn
		goto k
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	eb = b0
	ec = b1
	ed = b3
	ee = b4
	ef = b5
	eg = b6
	eh = b7
	ei = b8
	ej = b9
	ek = ca
	el = cb
	em = cc
	en = cd
	eo = ce
	ep = cf
	eq = cg
	er = ch
	es = ci
	et = cj
	eu = ck
	ev = cl
	ew = cm
	ex = cn
	goto k
c:
	if a2 == 0 {
		eb = a0
		ec = a1
		ed = a3
		ee = a4
		ef = a5
		eg = a6
		eh = a7
		ei = a8
		ej = a9
		ek = ba
		el = bb
		em = bc
		en = bd
		eo = be
		ep = bf
		eq = bg
		er = bh
		es = bi
		et = bj
		eu = bk
		ev = bl
		ew = bm
		ex = bn
		goto k
	}
	b0 = a0
	b1 = a1
	b2 = a2
	b3 = a3
	b4 = a4
	b5 = a5
	b6 = a6
	b7 = a7
	b8 = a8
	b9 = a9
	ca = ba
	cb = bb
	cc = bc
	cd = bd
	ce = be
	cf = bf
	cg = bg
	ch = bh
	ci = bi
	cj = bj
	ck = bk
	cl = bl
	cm = bm
	cn = bn
	goto f
l:
	sx = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < sx {
		a0 = dn
		a1 = do
		a2 = dp
		a3 = dq
		a4 = dr
		a5 = ds
		a6 = du
		a7 = dv
		a8 = dw
		a9 = dx
		ba = dy
		bb = dz
		bc = dA
		bd = dB
		be = dC
		bf = dD
		bg = dE
		bh = dF
		bi = dG
		bj = dH
		bk = dI
		bl = dJ
		bm = dK
		bn = dL
		goto c
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = sy
	if sy != 0 {
		a0 = dn
		a1 = do
		a2 = dp
		a3 = dq
		a4 = dr
		a5 = ds
		a6 = du
		a7 = dv
		a8 = dw
		a9 = dx
		ba = dy
		bb = dz
		bc = dA
		bd = dB
		be = dC
		bf = dD
		bg = dE
		bh = dF
		bi = dG
		bj = dH
		bk = dI
		bl = dJ
		bm = dK
		bn = dL
		goto c
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	a0 = dn
	a1 = do
	a2 = dp
	a3 = dq
	a4 = dr
	a5 = ds
	a6 = du
	a7 = dv
	a8 = dw
	a9 = dx
	ba = dy
	bb = dz
	bc = dA
	bd = dB
	be = dC
	bf = dD
	bg = dE
	bh = dF
	bi = dG
	bj = dH
	bk = dI
	bl = dJ
	bm = dK
	bn = dL
	goto c
q:
	if fy == 0 {
		a0 = fs
		a1 = ft
		a2 = fu
		a3 = fv
		a4 = fw
		a5 = fx
		a6 = fz
		a7 = fA
		a8 = fB
		a9 = b
		ba = o
		bb = fC
		bc = fD
		bd = fE
		be = fF
		bf = fG
		bg = fH
		bh = fI
		bi = fJ
		bj = fK
		bk = fL
		bl = fM
		bm = fN
		bn = fO
		goto c
	}
	dn = fs
	do = ft
	dp = fu
	dq = fv
	dr = fw
	ds = fx
	dt = fy
	du = fz
	dv = fA
	dw = fB
	dx = b
	dy = o
	dz = fC
	dA = fD
	dB = fE
	dC = fF
	dD = fG
	dE = fH
	dF = fI
	dG = fJ
	dH = fK
	dI = fL
	dJ = fM
	dK = fN
	dL = fO
	goto l
g:
	sv = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < sv {
		fs = bC
		ft = bD
		fu = bE
		fv = bF
		fw = bG
		fx = bH
		fy = bI
		fz = bJ
		fA = bK
		fB = bL
		fC = bM
		fD = bN
		fE = bO
		fF = bP
		fG = bQ
		fH = bR
		fI = bS
		fJ = bT
		fK = bU
		fL = bV
		fM = bW
		fN = bX
		fO = bY
		goto q
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = sw
	if sw != 0 {
		fs = bC
		ft = bD
		fu = bE
		fv = bF
		fw = bG
		fx = bH
		fy = bI
		fz = bJ
		fA = bK
		fB = bL
		fC = bM
		fD = bN
		fE = bO
		fF = bP
		fG = bQ
		fH = bR
		fI = bS
		fJ = bT
		fK = bU
		fL = bV
		fM = bW
		fN = bX
		fO = bY
		goto q
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	fs = bC
	ft = bD
	fu = bE
	fv = bF
	fw = bG
	fx = bH
	fy = bI
	fz = bJ
	fA = bK
	fB = bL
	fC = bM
	fD = bN
	fE = bO
	fF = bP
	fG = bQ
	fH = bR
	fI = bS
	fJ = bT
	fK = bU
	fL = bV
	fM = bW
	fN = bX
	fO = bY
	goto q
h:
	if dm == 0 {
		fs = cZ
		ft = c0
		fu = c1
		fv = c2
		fw = c3
		fx = c4
		fy = c5
		fz = c6
		fA = c7
		fB = c8
		fC = c9
		fD = da
		fE = db
		fF = dc
		fG = dd
		fH = de
		fI = df
		fJ = dg
		fK = dh
		fL = di
		fM = dj
		fN = dk
		fO = dl
		goto q
	}
	bC = cZ
	bD = c0
	bE = c1
	bF = c2
	bG = c3
	bH = c4
	bI = c5
	bJ = c6
	bK = c7
	bL = c8
	bM = c9
	bN = da
	bO = db
	bP = dc
	bQ = dd
	bR = de
	bS = df
	bT = dg
	bU = dh
	bV = di
	bW = dj
	bX = dk
	bY = dl
	bZ = dm
	goto g
r:
	st = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < st {
		goto ar
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = su
	if su != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
ar:
	cZ = ht
	c0 = g6
	c1 = g7
	c2 = hs
	c3 = hq
	c4 = g9
	c5 = g8
	c6 = ha
	c7 = hp
	c8 = hb
	c9 = ho
	da = hc
	db = hd
	dc = he
	dd = hf
	de = hg
	df = hh
	dg = hi
	dh = hj
	di = hk
	dj = hl
	dk = hm
	dl = hn
	dm = hr
	goto h
as:
	ss = 0
	g6 = r5
	g7 = r6
	g8 = r7
	g9 = r8
	ha = r9
	hb = sa
	hc = sb
	hd = sc
	he = sd
	hf = se
	hg = sf
	hh = sg
	hi = sh
	hj = si
	hk = sj
	hl = sk
	hm = sl
	hn = sm
	ho = sn
	hp = so
	hq = ss
	hr = sp
	ea = sq
	hs = ss
	ht = sr
	goto r
V:
	jf = 0
	r5 = iV
	r6 = jf
	r7 = jf
	r8 = iW
	r9 = iX
	sa = iY
	sb = iZ
	sc = i0
	sd = i1
	se = i2
	sf = i3
	sg = i4
	sh = i5
	si = i6
	sj = i7
	sk = i8
	sl = i9
	sm = ja
	sn = jb
	so = jc
	sp = jf
	sq = jd
	sr = je
	goto as
ao:
	aj = 0
	iV = aj
	iW = aj
	iX = aj
	iY = aj
	iZ = 594
	i0 = aj
	i1 = aj
	i2 = aj
	i3 = aj
	i4 = aj
	i5 = aj
	i6 = aj
	i7 = aj
	i8 = aj
	i9 = aj
	ja = aj
	jb = r4
	jc = aj
	jd = c
	je = aj
	goto V
cB:
	ji = 0
	jj = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if ji <= jj {
		jk = jj
		goto cC
	}
	aJ = ji
	aK = 595
	goto b
aq:
	tw = m.G12
	if l4 == tw {
		goto at
	}
	tx = m.G11
	if l4 == tx {
		goto at
	}
	ty = m.G5
	if l4 != ty {
		goto cD
	}
at:
	tz = m.G12
	jo = base.B2i32(l4 == tz)
cE:
	if jo == 0 {
		goto au
	}
	jp = 0
	tA = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[26])))
	tC = m.Env.PyDict_SetItem(m, c, tB, l4)
	a = m.M
	if jp <= tC {
		goto au
	}
	aJ = jp
	aK = 598
	goto b
cD:
	jm = 0
	jn = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if jm <= jn {
		jo = jn
		goto cE
	}
	aJ = jm
	aK = 597
	goto b
au:
	tD = m.G12
	if l9 == tD {
		goto av
	}
	tE = m.G11
	if l9 == tE {
		goto av
	}
	tF = m.G5
	if l9 != tF {
		goto cF
	}
av:
	tG = m.G12
	js = base.B2i32(l9 == tG)
cG:
	if js == 0 {
		goto aw
	}
	jt = 0
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[36])))
	tJ = m.Env.PyDict_SetItem(m, c, tI, l9)
	a = m.M
	if jt <= tJ {
		goto aw
	}
	aJ = jt
	aK = 600
	goto b
cF:
	jq = 0
	jr = m.Env.PyObject_IsTrue(m, l9)
	a = m.M
	if jq <= jr {
		js = jr
		goto cG
	}
	aJ = jq
	aK = 599
	goto b
aw:
	tK = m.G12
	if l10 == tK {
		goto ax
	}
	tL = m.G11
	if l10 == tL {
		goto ax
	}
	tM = m.G5
	if l10 != tM {
		goto cH
	}
ax:
	tN = m.G12
	jw = base.B2i32(l10 == tN)
cI:
	if jw == 0 {
		goto ay
	}
	jx = 0
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[37])))
	tQ = m.Env.PyDict_SetItem(m, c, tP, l10)
	a = m.M
	if jx <= tQ {
		goto ay
	}
	aJ = jx
	aK = 602
	goto b
cH:
	ju = 0
	jv = m.Env.PyObject_IsTrue(m, l10)
	a = m.M
	if ju <= jv {
		jw = jv
		goto cI
	}
	aJ = ju
	aK = 601
	goto b
ay:
	tR = m.G12
	if l11 == tR {
		goto az
	}
	tS = m.G11
	if l11 == tS {
		goto az
	}
	tT = m.G5
	if l11 != tT {
		goto cJ
	}
az:
	tU = m.G12
	jA = base.B2i32(l11 == tU)
cK:
	if jA == 0 {
		goto aA
	}
	jB = 0
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[38])))
	tX = m.Env.PyDict_SetItem(m, c, tW, l11)
	a = m.M
	if jB <= tX {
		goto aA
	}
	aJ = jB
	aK = 604
	goto b
cJ:
	jy = 0
	jz = m.Env.PyObject_IsTrue(m, l11)
	a = m.M
	if jy <= jz {
		jA = jz
		goto cK
	}
	aJ = jy
	aK = 603
	goto b
aA:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		aJ = 0
		aK = 605
		goto b
	}
	jC = 0
	tY = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[39])))
	t0 = m.Env.PyDict_SetItem(m, d, tZ, l2)
	a = m.M
	if t0 < jC {
		r3 = jC
		goto aB
	}
	jD = 0
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[40])))
	t3 = m.Env.PyDict_SetItem(m, d, t2, c)
	a = m.M
	if t3 < jD {
		r3 = jD
		goto aB
	}
	t4 = m.G12
	if l8 == t4 {
		goto aC
	}
	t5 = m.G11
	if l8 == t5 {
		goto aC
	}
	t6 = m.G5
	if l8 != t6 {
		goto cL
	}
aC:
	t7 = m.G12
	jG = base.B2i32(l8 == t7)
cM:
	if jG == 0 {
		goto aD
	}
	jH = 0
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[41])))
	ua = m.Env.PyDict_SetItem(m, d, t9, l8)
	a = m.M
	if jH <= ua {
		goto aD
	}
	iT = jH
	iU = 607
aE:
	ap = 0
	u = iT
	v = ap
	w = ap
	x = ap
	y = d
	z = ap
	A = b
	B = o
	C = c
	D = iU
	E = ap
	F = ap
	G = ap
	H = ap
	I = ap
	J = ap
	K = ap
	L = ap
	N = ap
	O = ap
	P = ap
	goto a
aB:
	an = 0
	iV = an
	iW = an
	iX = an
	iY = an
	iZ = 605
	i0 = an
	i1 = an
	i2 = an
	i3 = an
	i4 = an
	i5 = an
	i6 = an
	i7 = an
	i8 = an
	i9 = an
	ja = an
	jb = c
	jc = r3
	jd = d
	je = an
	goto V
cL:
	jE = 0
	jF = m.Env.PyObject_IsTrue(m, l8)
	a = m.M
	if jE <= jF {
		jG = jF
		goto cM
	}
	iT = jE
	iU = 606
	goto aE
aD:
	hu = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		iT = hu
		iU = 608
		goto aE
	}
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		aq = 0
		u = hu
		v = aq
		w = aq
		x = aq
		y = d
		z = aq
		A = b
		B = o
		C = c
		D = 609
		E = aq
		F = aq
		G = aq
		H = aq
		I = aq
		J = aq
		K = aq
		L = aq
		N = aq
		O = aq
		P = e
		goto a
	}
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		as = 0
		u = hu
		v = as
		w = as
		x = as
		y = d
		z = as
		A = b
		B = o
		C = c
		D = 610
		E = as
		F = as
		G = as
		H = as
		I = as
		J = as
		K = as
		L = as
		N = as
		O = g
		P = e
		goto a
	}
	gv = 0
	i = m.Env.PySet_New(m, gv)
	a = m.M
	if i == 0 {
		aw = 0
		u = aw
		v = aw
		w = aw
		x = gv
		y = d
		z = aw
		A = b
		B = o
		C = c
		D = 611
		E = aw
		F = aw
		G = aw
		H = aw
		I = aw
		J = aw
		K = aw
		L = aw
		N = h
		O = g
		P = e
		goto a
	}
	jI = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[0])))
	hv = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[42])))
	uc = *(*int32)(unsafe.Add(a, uint32(hv)+12))
	eU = m.Env.X_PyDict_GetItem_KnownHash(m, ub, hv, uc)
	a = m.M
	if eU == 0 {
		goto cN
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < jJ {
		ax = eU
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = jJ + 1
	ax = eU
aF:
	hw = 612
	hx = 0
	bo = m.Env.PySequence_List(m, l5)
	a = m.M
	if bo != 0 {
		goto cO
	}
	ay = 0
	rP = ay
	rQ = ay
	rR = ay
	rS = ay
	rT = ay
	rU = ay
	rV = ay
	rW = ay
	rX = ay
	rY = ay
	rZ = ay
	r0 = ay
	r1 = hx
cP:
	r2 = 0
	dn = rP
	do = rQ
	dp = rR
	dq = r2
	dr = r2
	ds = rS
	dt = ax
	du = rT
	dv = d
	dw = rU
	dx = b
	dy = o
	dz = c
	dA = hw
	dB = rV
	dC = rW
	dD = rX
	dE = rY
	dF = rZ
	dG = r0
	dH = r1
	dI = i
	dJ = h
	dK = g
	dL = e
	goto l
W:
	aI = 0
	u = aI
	v = aI
	w = aI
	x = iS
	y = d
	z = aI
	A = b
	B = o
	C = c
	D = 612
	E = aI
	F = aI
	G = aI
	H = aI
	I = aI
	J = aI
	K = aI
	L = i
	N = h
	O = g
	P = e
	goto a
cN:
	jK = m.Env.PyErr_Occurred(m)
	a = m.M
	if jK == 0 {
		goto cQ
	}
	ud = m.G15
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	uf = m.Env.PyErr_GivenExceptionMatches(m, jK, ue)
	a = m.M
	if uf == 0 {
		iS = gv
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	jL = Fn2866(m, hv)
	a = m.M
	if jL == 0 {
		iS = gv
		goto W
	}
	ax = jL
	goto aF
cO:
	ug = m.G5
	uh = m.G11
	ui = m.G12
	jM = base.B2i32(l6 == ui) | (base.B2i32(l6 == uh) | base.B2i32(l6 == ug))
	if jM != 1 {
		goto cR
	}
	uj = m.G12
	jP = base.B2i32(l6 == uj)
cS:
	if jP == 0 {
		goto cT
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < jQ {
		ak = l6
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = jQ + 1
	ak = l6
m:
	uk = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	ul = m.G30
	if uk != ul {
		goto aG
	}
	um = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, ak)
	a = m.M
	if um == 0 {
		goto aG
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if jR <= 1073741823 {
		goto cU
	}
	bp = ak
X:
	eW = m.Env.PyNumber_Add(m, bo, bp)
	a = m.M
	if eW != 0 {
		goto cV
	}
	aA = 0
	dn = aA
	do = aA
	dp = bo
	dq = aA
	dr = bp
	ds = aA
	dt = ax
	du = aA
	dv = d
	dw = aA
	dx = b
	dy = o
	dz = c
	dA = hw
	dB = aA
	dC = aA
	dD = aA
	dE = aA
	dF = aA
	dG = aA
	dH = hx
	dI = i
	dJ = h
	dK = g
	dL = e
	goto l
aH:
	aH = 0
	rP = aH
	rQ = aH
	rR = bo
	rS = aH
	rT = aH
	rU = aH
	rV = aH
	rW = aH
	rX = aH
	rY = aH
	rZ = aH
	r0 = rO
	r1 = aH
	goto cP
cR:
	jN = 0
	jO = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if jO < jN {
		rO = jN
		goto aH
	}
	jP = jO
	goto cS
cT:
	hy = 0
	aT = m.Env.PyList_New(m, hy)
	a = m.M
	if aT == hy {
		rO = hy
		goto aH
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eV {
		ak = aT
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eV + 1
	if eV == 1073741823 {
		ak = aT
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eV
	if eV != 0 {
		ak = aT
		goto m
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	ak = aT
	goto m
aI:
	if 1073741823 < hz {
		bp = gw
		goto X
	}
	jU = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jU
	if jU != 0 {
		bp = gw
		goto X
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	bp = gw
	goto X
aG:
	jT = m.Env.PySequence_List(m, ak)
	a = m.M
	if jT != 0 {
		goto cW
	}
	az = 0
	dn = az
	do = az
	dp = bo
	dq = ak
	dr = az
	ds = az
	dt = ax
	du = az
	dv = d
	dw = az
	dx = b
	dy = o
	dz = c
	dA = hw
	dB = az
	dC = az
	dD = az
	dE = az
	dF = az
	dG = az
	dH = hx
	dI = i
	dJ = h
	dK = g
	dL = e
	goto l
cU:
	jS = jR + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jS
	hz = jS
	gw = ak
	goto aI
cW:
	un = *(*int32)(unsafe.Add(a, uint32(ak)))
	hz = un
	gw = jT
	goto aI
cV:
	jV = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jV {
		goto aJ
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jW
	if jW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aJ:
	jX = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jX {
		goto aK
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jY
	if jY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aK:
	uo = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	up = m.G21
	if uo == up {
		goto cX
	}
	dM = 0
	j3 = b + 148
	eX = ax
	j4 = -2147483647
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dM
	j = Fn2861(m, eX, j3, j4)
	a = m.M
	if dM == 0 {
		goto Y
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < j5 {
		goto Y
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = j6
	if j6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
Y:
	j7 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < j7 {
		goto aL
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = j8
	if j8 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
aL:
	j9 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < j9 {
		goto aM
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = ka
	if ka != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
aM:
	hC = 0
	if j == hC {
		iS = hC
		goto W
	}
	kb = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[0])))
	hD = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[43])))
	ur = *(*int32)(unsafe.Add(a, uint32(hD)+12))
	eY = m.Env.X_PyDict_GetItem_KnownHash(m, uq, hD, ur)
	a = m.M
	if eY == 0 {
		goto cZ
	}
	kc = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < kc {
		aL = eY
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = kc + 1
	aL = eY
aN:
	kf = 0
	dN = m.Env.PySet_New(m, kf)
	a = m.M
	if dN != 0 {
		goto c0
	}
	hE = 0
	lw = aL
	lx = 613
	ly = hE
	lz = hE
	lA = hE
	lB = kf
c1:
	br = 0
	fP = br
	fQ = br
	fR = lw
	fS = br
	fT = br
	fU = br
	fV = d
	fW = br
	fX = b
	fY = o
	fZ = c
	f0 = lx
	f1 = br
	f2 = br
	f3 = ly
	f4 = lz
	f5 = lA
	f6 = lB
	f7 = j
	f8 = i
	f9 = h
	ga = g
	gb = e
	goto U
cX:
	hA = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < jZ {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = jZ + 1
c2:
	j0 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < j0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(hA))) = j0 + 1
c3:
	j1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < j1 {
		goto aO
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = j2
	if j2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aO:
	dM = hB
	j3 = b + 144
	eX = hA
	j4 = 2
	goto cY
aP:
	aS = 0
	u = aS
	v = aS
	w = aS
	x = hC
	y = d
	z = aS
	A = b
	B = o
	C = c
	D = 613
	E = aS
	F = aS
	G = aS
	H = aS
	I = aS
	J = aS
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
cZ:
	kd = m.Env.PyErr_Occurred(m)
	a = m.M
	if kd == 0 {
		goto c4
	}
	us = m.G15
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	uu = m.Env.PyErr_GivenExceptionMatches(m, kd, ut)
	a = m.M
	if uu == 0 {
		goto aP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	ke = Fn2866(m, hD)
	a = m.M
	if ke == 0 {
		goto aP
	}
	aL = ke
	goto aN
aQ:
	aZ = 0
	u = aZ
	v = aZ
	w = aZ
	x = rN
	y = d
	z = aZ
	A = b
	B = o
	C = c
	D = 614
	E = aZ
	F = aZ
	G = aZ
	H = aZ
	I = aZ
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
aR:
	rN = 0
	goto aQ
aS:
	bB = 0
	u = bB
	v = bB
	w = bB
	x = hL
	y = d
	z = bB
	A = b
	B = o
	C = c
	D = 615
	E = bB
	F = bB
	G = bB
	H = bB
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
aT:
	bA = 0
	eb = rJ
	ec = bA
	ed = rK
	ee = rL
	ef = bA
	eg = bA
	eh = d
	ei = bA
	ej = b
	ek = o
	el = c
	em = rM
	en = bA
	eo = bA
	ep = bA
	eq = bA
	er = k
	es = l
	et = j
	eu = i
	ev = h
	ew = g
	ex = e
	goto k
aU:
	d9 = 0
	iV = d9
	iW = d9
	iX = d9
	iY = rE
	iZ = rF
	i0 = d9
	i1 = d9
	i2 = rG
	i3 = rH
	i4 = k
	i5 = l
	i6 = j
	i7 = i
	i8 = h
	i9 = g
	ja = e
	jb = c
	jc = d
	jd = rI
	je = d9
	goto V
Z:
	rD = 0
	rE = rD
	rF = iQ
	rG = rD
	rH = iR
	rI = al
	goto aU
aV:
	rz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < rz {
		goto aW
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = rA
	if rA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aW:
	yd = Fn2964(m)
	a = m.M
	if yd != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ry
	rB = m.G1
	if cO != 0 {
		goto c6
	}
	rC = 24961
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = rB + rC
	ye = m.G24
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	yg = m.Env.PyErr_Format(m, yf, rB+48057, b+128)
	a = m.M
c5:
	rJ = 0
	rK = cO
	rL = 0
	rM = 615
	goto aT
aX:
	cY = 0
	u = cY
	v = cY
	w = cY
	x = cY
	y = d
	z = cY
	A = b
	B = o
	C = c
	D = 620
	E = cY
	F = cY
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
c8:
	lC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lC {
		goto aY
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = lD
	if lD != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aY:
	u6 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	u7 = m.G21
	if u6 == u7 {
		goto c9
	}
	e6 = aW
	hW = 0
	lI = b + 148
	lJ = -2147483647
da:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hW
	aC = Fn2861(m, e6, lI, lJ)
	a = m.M
	Fn2844(m, hW)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < lK {
		goto aZ
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = lL
	if lL != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
aZ:
	if aC == 0 {
		goto aX
	}
	lM = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	u8 = m.G30
	if lM == u8 {
		goto db
	}
	u9 = m.G31
	if lM != u9 {
		goto dc
	}
db:
	lN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if lN <= 1073741823 {
		goto dd
	}
	gD = 0
	U = aC
	e8 = 0
aa:
	hY = b + 148
	hZ = b + 144 | 4
	e9 = 0
	aE = gD
	p = e9
	ag = e9
	q = e9
	ah = e9
	ai = e9
n:
	if e8 != 0 {
		goto de
	}
	vc = *(*int32)(unsafe.Add(a, uint32(U)+4))
	vd = m.G30
	lU = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if vc != vd {
		goto df
	}
	if lU <= aE {
		goto s
	}
	ve = *(*int32)(unsafe.Add(a, uint32(U)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(ve+aE<<2)))
	lV = *(*int32)(unsafe.Add(a, uint32(h0)))
	if lV < 1073741824 {
		lX = lV
		h2 = h0
		goto a0
	}
	h3 = h0
a1:
	d1 = aE + 1
	am = h3
dg:
	Fn2844(m, q)
	a = m.M
	xh = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[44])))
	bx = Fn2858(m, xi)
	a = m.M
	if bx != 0 {
		goto dh
	}
	pj = 0
di:
	co = 0
	cp = p
	cq = U
	cr = ag
	cs = pj
	ct = d
	cu = am
	cv = b
	cw = o
	cx = c
	cy = 621
	cz = ah
	cA = ai
	cB = f
	cC = n
	cD = k
	cE = l
	cF = j
	cG = i
	cH = h
	cI = g
	cJ = e
	goto e
c0:
	uv = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	uw = m.G21
	if uv == uw {
		goto dj
	}
	dO = aL
	kk = b + 148
	cK = 0
	kl = -2147483647
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cK
	ux = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[45])))
	if cL == 0 {
		kv = dO
		kw = cK
		kx = dN
		goto dl
	}
	km = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < km {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = km + 1
dm:
	l = m.Env.PyObject_Vectorcall(m, dO, kk, kl, cL)
	a = m.M
	if cK == 0 {
		goto ab
	}
	kn = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < kn {
		goto ab
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ko
	if ko != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ab:
	kp = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < kp {
		goto a2
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = kq
	if kq != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
a2:
	kr = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kr {
		goto a3
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ks
	if ks != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
a3:
	kt = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < kt {
		goto a4
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = ku
	if ku != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
a4:
	if l != 0 {
		goto dn
	}
	hH = 0
	kv = hH
	kw = hH
	kx = hH
dl:
	at = 0
	cZ = at
	c0 = at
	c1 = at
	c2 = kv
	c3 = at
	c4 = at
	c5 = kw
	c6 = at
	c7 = d
	c8 = at
	c9 = c
	da = 613
	db = at
	dc = at
	dd = at
	de = at
	df = at
	dg = at
	dh = j
	di = i
	dj = h
	dk = g
	dl = e
	dm = kx
	goto h
dj:
	hF = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	kg = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < kg {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(hG))) = kg + 1
do:
	kh = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < kh {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(hF))) = kh + 1
dp:
	ki = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ki {
		goto a5
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kj
	if kj != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a5:
	dO = hF
	kk = b + 144
	cK = hG
	kl = 2
	goto dk
dn:
	ky = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[0])))
	hI = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[46])))
	uz = *(*int32)(unsafe.Add(a, uint32(hI)+12))
	eZ = m.Env.X_PyDict_GetItem_KnownHash(m, uy, hI, uz)
	a = m.M
	if eZ == 0 {
		goto dq
	}
	kz = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < kz {
		aU = eZ
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = kz + 1
	aU = eZ
a6:
	uD = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	uE = m.G21
	if uD == uE {
		goto dr
	}
	dP = 0
	e0 = aU
	kG = b + 148
	kH = -2147483647
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dP
	k = Fn2861(m, e0, kG, kH)
	a = m.M
	if dP == 0 {
		goto ac
	}
	kI = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < kI {
		goto ac
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = kJ
	if kJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
ac:
	kK = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < kK {
		goto a7
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = kL
	if kL != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
a7:
	hL = 0
	if k == hL {
		rN = hL
		goto aQ
	}
	kM = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[0])))
	hM = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[47])))
	uG = *(*int32)(unsafe.Add(a, uint32(hM)+12))
	e1 = m.Env.X_PyDict_GetItem_KnownHash(m, uF, hM, uG)
	a = m.M
	if e1 == 0 {
		goto dt
	}
	kN = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < kN {
		aV = e1
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = kN + 1
	aV = e1
a8:
	uK = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	uL = m.G21
	if uK == uL {
		goto du
	}
	dQ = aV
	cM = 0
	kU = b + 144 | 4
	kV = -2147483648
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l12
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cM
	uM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[48])))
	if cN == 0 {
		k4 = dQ
		k5 = cM
		goto dw
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kW {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = kW + 1
dx:
	al = m.Env.PyObject_Vectorcall(m, dQ, kU, kV, cN)
	a = m.M
	if cM == 0 {
		goto ad
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kX {
		goto ad
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kY
	if kY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ad:
	kZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kZ {
		goto a9
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = k0
	if k0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
a9:
	k1 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < k1 {
		goto ba
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = k2
	if k2 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
ba:
	if al != 0 {
		goto dy
	}
	k3 = 0
	k4 = k3
	k5 = k3
dw:
	rJ = 0
	rK = k4
	rL = k5
	rM = 615
	goto aT
dq:
	kA = m.Env.PyErr_Occurred(m)
	a = m.M
	if kA == 0 {
		goto dz
	}
	uA = m.G15
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = m.Env.PyErr_GivenExceptionMatches(m, kA, uB)
	a = m.M
	if uC == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dz:
	kB = Fn2866(m, hI)
	a = m.M
	if kB == 0 {
		goto aR
	}
	aU = kB
	goto a6
dr:
	hJ = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	kC = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < kC {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = kC + 1
dA:
	kD = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < kD {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(hJ))) = kD + 1
dB:
	kE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kE {
		goto bb
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kF
	if kF != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bb:
	dP = hK
	e0 = hJ
	kG = b + 144
	kH = 2
	goto ds
dt:
	kO = m.Env.PyErr_Occurred(m)
	a = m.M
	if kO == 0 {
		goto dC
	}
	uH = m.G15
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	uJ = m.Env.PyErr_GivenExceptionMatches(m, kO, uI)
	a = m.M
	if uJ == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dC:
	kP = Fn2866(m, hM)
	a = m.M
	if kP == 0 {
		goto aS
	}
	aV = kP
	goto a8
du:
	hN = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	kQ = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < kQ {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = kQ + 1
dD:
	kR = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < kR {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(hN))) = kR + 1
dE:
	kS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kS {
		goto bc
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kT
	if kT != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bc:
	dQ = hN
	cM = hO
	kU = b + 144
	kV = 1
	goto dv
dy:
	k6 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	uN = m.G31
	if k6 == uN {
		goto dF
	}
	uO = m.G30
	if k6 != uO {
		goto dG
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if k7 != 2 {
		e2 = k7
		goto bd
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < k9 {
		la = k8
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = k9 + 1
	uP = *(*int32)(unsafe.Add(a, uint32(al)+12))
	la = uP
dH:
	hP = *(*int32)(unsafe.Add(a, uint32(la)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(hP)))
	if lb <= 1073741823 {
		li = lb
		hS = hP
		lj = gx
		goto be
	}
	e3 = hP
	e4 = gx
bf:
	lk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lk {
		f = e3
		n = e4
		goto t
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ll
	if ll == 0 {
		lr = e3
		ls = e4
		lt = al
		goto bg
	}
	f = e3
	n = e4
t:
	u0 = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[49])))
	bq = Fn2858(m, u1)
	a = m.M
	if bq == 0 {
		goto aX
	}
	u2 = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[50])))
	u3 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	lv = *(*int32)(unsafe.Add(a, uint32(u3)+72))
	if lv == 0 {
		goto dI
	}
	u4 = m.T0[lv].(func(*base.Module, int32, int32) int32)(m, bq, lu)
	a = m.M
	aW = u4
dJ:
	if aW != 0 {
		goto c8
	}
	lw = bq
	lx = 620
	ly = f
	lz = n
	lA = k
	lB = l
	goto c1
bg:
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
	f = lr
	n = ls
	goto t
dK:
	lm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lm {
		goto bh
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ln
	if ln != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bh:
	uX = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(uX)+112))
	cO = m.T0[hT].(func(*base.Module, int32) int32)(m, aB)
	a = m.M
	if cO != 0 {
		goto dL
	}
	ry = 0
	goto aV
bi:
	iQ = 615
	iR = 0
	goto Z
dG:
	aB = m.Env.PyObject_GetIter(m, al)
	a = m.M
	if aB != 0 {
		goto dK
	}
	goto bi
be:
	*(*int32)(unsafe.Add(a, uint32(hS))) = li + 1
	e3 = hS
	e4 = lj
	goto bf
dM:
	gy = *(*int32)(unsafe.Add(a, uint32(al)+16))
	lg = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < lg {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = lg + 1
dN:
	hR = *(*int32)(unsafe.Add(a, uint32(al)+20))
	lh = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741824 <= lh {
		e3 = hR
		e4 = gy
		goto bf
	}
	li = lh
	hS = hR
	lj = gy
	goto be
bd:
	if e2 < 3 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	uQ = m.G1
	uR = m.G24
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	uT = m.Env.PyErr_Format(m, uS, uQ+94881, b+96)
	a = m.M
	goto bi
dF:
	lc = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if lc == 2 {
		goto dM
	}
	e2 = lc
	goto bd
dO:
	hQ = 0
	ld = 615
	if e2 < hQ {
		iQ = ld
		iR = hQ
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e2
	le = m.G1
	if e2 == 1 {
		goto dP
	}
	lf = 24961
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = le + lf
	uU = m.G24
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	uW = m.Env.PyErr_Format(m, uV, le+48057, b+112)
	a = m.M
	iQ = ld
	iR = hQ
	goto Z
dP:
	lf = 95378
	goto dQ
dL:
	e5 = m.T0[hT].(func(*base.Module, int32) int32)(m, aB)
	a = m.M
	if e5 == 0 {
		ry = 1
		goto aV
	}
	lo = 0
	uY = m.T0[hT].(func(*base.Module, int32) int32)(m, aB)
	a = m.M
	uZ = Fn2961(m, uY, 2)
	a = m.M
	if !(lo <= uZ) {
		aM = 0
		bC = aM
		bD = aM
		bE = lo
		bF = cO
		bG = aB
		bH = aM
		bI = aM
		bJ = aM
		bK = d
		bL = aM
		bM = c
		bN = 615
		bO = aM
		bP = aM
		bQ = aM
		bR = aM
		bS = k
		bT = l
		bU = j
		bV = i
		bW = h
		bX = g
		bY = e
		bZ = e5
		goto g
	}
	lp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lp {
		f = e5
		n = cO
		goto t
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lq
	if lq != 0 {
		f = e5
		n = cO
		goto t
	}
	lr = e5
	ls = cO
	lt = aB
	goto bg
dI:
	u5 = m.Env.PyObject_GetAttr(m, bq, lu)
	a = m.M
	aW = u5
	goto dJ
c9:
	hU = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < lE {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(hV))) = lE + 1
dR:
	lF = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < lF {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(hU))) = lF + 1
dS:
	lG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < lG {
		goto bj
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = lH
	if lH != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bj:
	e6 = hU
	hW = hV
	lI = b + 144
	lJ = 2
	goto da
bk:
	rx = 0
	g6 = rl
	g7 = rx
	g8 = rm
	g9 = ro
	ha = rp
	hb = rq
	hc = rr
	hd = rs
	he = rt
	hf = f
	hg = n
	hh = k
	hi = l
	hj = j
	hk = i
	hl = h
	hm = g
	hn = e
	ho = c
	hp = d
	hq = rn
	hr = ru
	ea = rv
	hs = rx
	ht = rw
	goto r
bl:
	iP = 0
	rl = rc
	rm = iP
	rn = rd
	ro = re
	rp = rf
	rq = rg
	rr = rh
	rs = ri
	rt = rj
	ru = iP
	rv = rk
	rw = iP
	goto bk
bm:
	if 1073741823 < hX {
		gD = gA
		U = gB
		e8 = gC
		goto aa
	}
	lT = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lT
	if lT != 0 {
		gD = gA
		U = gB
		e8 = gC
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	gD = gA
	U = gB
	e8 = gC
	goto aa
dc:
	lQ = 620
	lR = 0
	gz = m.Env.PyObject_GetIter(m, aC)
	a = m.M
	if gz != 0 {
		goto dT
	}
	rE = lR
	rF = lQ
	rG = f
	rH = n
	rI = aC
	goto aU
dd:
	lO = lN + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lO
	lP = 0
	gA = lP
	hX = lO
	gB = aC
	gC = lP
	goto bm
dT:
	va = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(va)+112))
	if lS == 0 {
		e7 = 0
		rc = e7
		rd = gz
		re = e7
		rf = e7
		rg = lR
		rh = lQ
		ri = e7
		rj = e7
		rk = aC
		goto bl
	}
	vb = *(*int32)(unsafe.Add(a, uint32(aC)))
	gA = -1
	hX = vb
	gB = gz
	gC = lS
	goto bm
ae:
	rc = X
	rd = U
	re = ag
	rf = iN
	rg = am
	rh = iO
	ri = ah
	rj = ai
	rk = ac
	goto bl
af:
	ra = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ra {
		goto bn
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rb
	if rb != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bn:
	x8 = Fn2964(m)
	a = m.M
	if x8 != 0 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iJ
	x9 = m.G1
	ya = m.G24
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	yc = m.Env.PyErr_Format(m, yb, x9+48057, b+32)
	a = m.M
dU:
	iM = 0
	cZ = iM
	c0 = X
	c1 = iM
	c2 = iM
	c3 = U
	c4 = ag
	c5 = iK
	c6 = 0
	c7 = d
	c8 = am
	c9 = c
	da = 623
	db = ah
	dc = ai
	dd = f
	de = n
	df = k
	dg = l
	dh = j
	di = i
	dj = h
	dk = g
	dl = e
	dm = d3
	goto h
bo:
	bC = q0
	bD = X
	bE = q1
	bF = q2
	bG = U
	bH = q3
	bI = q4
	bJ = q5
	bK = d
	bL = am
	bM = c
	bN = q6
	bO = q7
	bP = q8
	bQ = f
	bR = n
	bS = k
	bT = l
	bU = j
	bV = i
	bW = h
	bX = g
	bY = e
	bZ = q9
	goto g
i:
	ey = 0
	ez = X
	eA = U
	eB = af
	eC = d7
	eD = d
	eE = am
	eF = b
	eG = o
	eH = c
	eI = d8
	eJ = ae
	eK = ad
	eL = f
	eM = n
	eN = k
	eO = l
	eP = j
	eQ = i
	eR = h
	eS = g
	eT = e
	goto j
bp:
	d7 = 0
	d8 = 631
	goto i
dV:
	d7 = 0
	d8 = 633
	goto i
bq:
	if qI == 0 {
		goto u
	}
	d6 = m.Env.PyDict_New(m)
	a = m.M
	if d6 == 0 {
		goto br
	}
	xX = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[51])))
	xZ = m.Env.PyDict_SetDefaultRef(m, e, xY, d6, b+144)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aR != 0 {
		goto dW
	}
	qJ = 0
	fP = qJ
	fQ = X
	fR = d6
	fS = U
	fT = af
	fU = qJ
	fV = d
	fW = am
	fX = b
	fY = o
	fZ = c
	f0 = 633
	f1 = ae
	f2 = ad
	f3 = f
	f4 = n
	f5 = k
	f6 = l
	f7 = j
	f8 = i
	f9 = h
	ga = g
	gb = e
	goto U
bs:
	qH = 0
	dn = qx
	do = qy
	dp = qH
	dq = qH
	dr = qz
	ds = qA
	dt = qB
	du = qC
	dv = d
	dw = qD
	dx = b
	dy = o
	dz = c
	dA = qE
	dB = qF
	dC = qG
	dD = f
	dE = n
	dF = k
	dG = l
	dH = j
	dI = i
	dJ = h
	dK = g
	dL = e
	goto l
bt:
	if qg == 0 {
		goto v
	}
	xM = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[52])))
	xN = *(*int32)(unsafe.Add(a, uint32(X)+4))
	qi = *(*int32)(unsafe.Add(a, uint32(xN)+72))
	if qi == 0 {
		goto dX
	}
	xO = m.T0[qi].(func(*base.Module, int32, int32) int32)(m, X, qh)
	a = m.M
	bz = xO
dY:
	if bz == 0 {
		goto bp
	}
	d5 = m.Env.PyDict_New(m)
	a = m.M
	if d5 != 0 {
		goto dZ
	}
	qj = 0
	qx = qj
	qy = X
	qz = U
	qA = af
	qB = bz
	qC = qj
	qD = am
	qE = 631
	qF = ae
	qG = ad
	goto bs
bu:
	qf = 0
	cZ = p4
	c0 = p5
	c1 = qf
	c2 = p6
	c3 = p7
	c4 = p8
	c5 = qf
	c6 = p9
	c7 = d
	c8 = qa
	c9 = c
	da = qb
	db = qc
	dc = qd
	dd = f
	de = n
	df = k
	dg = l
	dh = j
	di = i
	dj = h
	dk = g
	dl = e
	dm = qe
	goto h
s:
	mb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mb {
		goto bv
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = mc
	if mc != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bv:
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[49])))
	bs = Fn2858(m, vj)
	a = m.M
	if bs == 0 {
		goto bw
	}
	vk = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[50])))
	vl = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	me = *(*int32)(unsafe.Add(a, uint32(vl)+72))
	if me == 0 {
		goto d0
	}
	vm = m.T0[me].(func(*base.Module, int32, int32) int32)(m, bs, md)
	a = m.M
	aN = vm
d1:
	if aN != 0 {
		goto d2
	}
	dR = 0
	bC = dR
	bD = p
	bE = dR
	bF = dR
	bG = dR
	bH = ag
	bI = dR
	bJ = dR
	bK = d
	bL = q
	bM = c
	bN = 636
	bO = ah
	bP = ai
	bQ = f
	bR = n
	bS = k
	bT = l
	bU = j
	bV = i
	bW = h
	bX = g
	bY = e
	bZ = bs
	goto g
de:
	lY = m.T0[e8].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	if lY != 0 {
		d1 = aE
		am = lY
		goto dg
	}
	lZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lZ == 0 {
		goto s
	}
	vf = m.G25
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	vh = Fn2885(m, lZ, vg)
	a = m.M
	if vh != 0 {
		goto d3
	}
	ma = 0
	co = ma
	cp = p
	cq = U
	cr = ag
	cs = ma
	ct = d
	cu = q
	cv = b
	cw = o
	cx = c
	cy = 620
	cz = ah
	cA = ai
	cB = f
	cC = n
	cD = k
	cE = l
	cF = j
	cG = i
	cH = h
	cI = g
	cJ = e
	goto e
a0:
	*(*int32)(unsafe.Add(a, uint32(h2))) = lX + 1
	h3 = h2
	goto a1
df:
	if lU <= aE {
		goto s
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(U+16+aE<<2)))
	lW = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < lW {
		h3 = h1
		goto a1
	}
	lX = lW
	h2 = h1
	goto a0
d3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
bw:
	o9 = 0
	u = o9
	v = p
	w = ag
	x = o9
	y = d
	z = q
	A = b
	B = o
	C = c
	D = 636
	E = ah
	F = ai
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
d0:
	vn = m.Env.PyObject_GetAttr(m, bs, md)
	a = m.M
	aN = vn
	goto d1
d2:
	mf = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < mf {
		goto bx
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = mg
	if mg != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bx:
	if jM == 0 {
		goto d4
	}
	vo = m.G12
	mj = base.B2i32(l6 == vo)
d5:
	if mj == 0 {
		goto d6
	}
	mk = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < mk {
		aY = l6
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = mk + 1
	aY = l6
o:
	vp = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	vq = m.G21
	if vp == vq {
		goto d7
	}
	mp = -2147483647
	fb = aN
	h7 = 0
	mq = hY
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h7
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aY
	aD = Fn2861(m, fb, mq, mp)
	a = m.M
	Fn2844(m, h7)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mr {
		goto by
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ms
	if ms != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
by:
	mt = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < mt {
		goto bz
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = mu
	if mu != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
bz:
	if aD == 0 {
		goto bw
	}
	mv = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	vr = m.G30
	if mv == vr {
		goto d9
	}
	vs = m.G31
	if mv != vs {
		goto ea
	}
d9:
	mw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if mw <= 1073741823 {
		goto eb
	}
	Q = aD
	gI = 0
	fc = 0
ag:
	mC = 0
	R = mC
	r = ag
	aF = gI
	S = mC
	s = ah
	t = ai
p:
	if fc != 0 {
		goto ec
	}
	vv = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	vw = m.G30
	mD = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if vv != vw {
		goto ed
	}
	if mD <= aF {
		goto w
	}
	vx = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	h9 = *(*int32)(unsafe.Add(a, uint32(vx+aF<<2)))
	mE = *(*int32)(unsafe.Add(a, uint32(h9)))
	if mE < 1073741824 {
		mG = mE
		ib = h9
		goto bA
	}
	ic = h9
bB:
	V = ic
	dW = aF + 1
ee:
	Fn2844(m, S)
	a = m.M
	wl = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[44])))
	bu = Fn2858(m, wm)
	a = m.M
	if bu != 0 {
		goto ef
	}
	nD = 0
eg:
	b0 = R
	b1 = p
	b2 = Q
	b3 = 0
	b4 = nD
	b5 = r
	b6 = V
	b7 = d
	b8 = q
	b9 = b
	ca = o
	cb = c
	cc = 637
	cd = s
	ce = t
	cf = f
	cg = n
	ch = k
	ci = l
	cj = j
	ck = i
	cl = h
	cm = g
	cn = e
	goto f
bC:
	o8 = 0
	b0 = o8
	b1 = p
	b2 = o4
	b3 = o5
	b4 = o6
	b5 = ag
	b6 = o8
	b7 = d
	b8 = q
	b9 = b
	ca = o
	cb = c
	cc = o7
	cd = ah
	ce = ai
	cf = f
	cg = n
	ch = k
	ci = l
	cj = j
	ck = i
	cl = h
	cm = g
	cn = e
	goto f
bD:
	o4 = aN
	o5 = 0
	o6 = o3
	o7 = 636
	goto bC
d4:
	mh = 0
	mi = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if mi < mh {
		o3 = mh
		goto bD
	}
	mj = mi
	goto d5
d6:
	h4 = 0
	aX = m.Env.PyList_New(m, h4)
	a = m.M
	if aX == h4 {
		o3 = h4
		goto bD
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fa {
		aY = aX
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fa + 1
	if fa == 1073741823 {
		aY = aX
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fa
	if fa != 0 {
		aY = aX
		goto o
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aY = aX
	goto o
d7:
	h5 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	ml = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < ml {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(h6))) = ml + 1
eh:
	mm = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < mm {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(h5))) = mm + 1
ei:
	mn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < mn {
		goto bE
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = mo
	if mo != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bE:
	mp = 2
	fb = h5
	h7 = h6
	mq = b + 144
	goto d8
bF:
	if 1073741823 < h8 {
		Q = gF
		gI = gG
		fc = gH
		goto ag
	}
	mB = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = mB
	if mB != 0 {
		Q = gF
		gI = gG
		fc = gH
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	Q = gF
	gI = gG
	fc = gH
	goto ag
ea:
	gE = m.Env.PyObject_GetIter(m, aD)
	a = m.M
	if gE != 0 {
		goto ej
	}
	mz = 0
	co = mz
	cp = p
	cq = aD
	cr = ag
	cs = mz
	ct = d
	cu = q
	cv = b
	cw = o
	cx = c
	cy = 636
	cz = ah
	cA = ai
	cB = f
	cC = n
	cD = k
	cE = l
	cF = j
	cG = i
	cH = h
	cI = g
	cJ = e
	goto e
eb:
	mx = mw + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = mx
	my = 0
	gF = aD
	h8 = mx
	gG = my
	gH = my
	goto bF
ej:
	vt = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(vt)+112))
	if mA == 0 {
		o4 = gE
		o5 = 0
		o6 = aD
		o7 = 636
		goto bC
	}
	vu = *(*int32)(unsafe.Add(a, uint32(aD)))
	gF = gE
	h8 = vu
	gG = -1
	gH = mA
	goto bF
bG:
	o2 = 0
	a0 = T
	a1 = p
	a2 = Q
	a3 = o2
	a4 = o2
	a5 = oY
	a6 = V
	a7 = d
	a8 = q
	a9 = b
	ba = o
	bb = c
	bc = oZ
	bd = o0
	be = o1
	bf = f
	bg = n
	bh = k
	bi = l
	bj = j
	bk = i
	bl = h
	bm = g
	bn = e
	goto c
bH:
	a0 = T
	a1 = p
	a2 = Q
	a3 = nX
	a4 = W
	a5 = r
	a6 = V
	a7 = d
	a8 = q
	a9 = b
	ba = o
	bb = c
	bc = in
	bd = s
	be = t
	bf = f
	bg = n
	bh = k
	bi = l
	bj = j
	bk = i
	bl = h
	bm = g
	bn = e
	goto c
ah:
	oW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < oW {
		goto bI
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = oX
	if oX != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bI:
	xc = Fn2964(m)
	a = m.M
	if xc != 0 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iu
	xd = m.G1
	xe = m.G24
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	xg = m.Env.PyErr_Format(m, xf, xd+48057, b+80)
	a = m.M
ek:
	cZ = T
	c0 = p
	c1 = Q
	c2 = iw
	c3 = 0
	c4 = r
	c5 = 0
	c6 = V
	c7 = d
	c8 = q
	c9 = c
	da = 639
	db = s
	dc = t
	dd = f
	de = n
	df = k
	dg = l
	dh = j
	di = i
	dj = h
	dk = g
	dl = e
	dm = dX
	goto h
bJ:
	oY = Z
	oZ = oV
	o0 = aa
	o1 = ab
	goto bG
el:
	a0 = T
	a1 = p
	a2 = Q
	a3 = cV
	a4 = 0
	a5 = Z
	a6 = V
	a7 = d
	a8 = q
	a9 = b
	ba = o
	bb = c
	bc = cW
	bd = aa
	be = ab
	bf = f
	bg = n
	bh = k
	bi = l
	bj = j
	bk = i
	bl = h
	bm = g
	bn = e
	goto c
w:
	mK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mK {
		goto bK
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = mL
	if mL != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bK:
	vB = m.G12
	if f == vB {
		goto bL
	}
	vC = m.G11
	if f == vC {
		goto bL
	}
	vD = m.G5
	if f != vD {
		goto em
	}
bL:
	vE = m.G12
	mN = base.B2i32(f == vE)
en:
	if mN == 0 {
		goto x
	}
	fd = 0
	bt = m.Env.PyDict_New(m)
	a = m.M
	if bt == fd {
		gL = fd
		gM = fd
		gN = fd
		goto ai
	}
	gJ = 0
	ar = m.Env.PySequence_List(m, f)
	a = m.M
	if ar == gJ {
		gL = gJ
		gM = gJ
		gN = gJ
		goto ai
	}
	mO = 0
	vF = m.Env.PyList_Sort(m, ar)
	a = m.M
	if mO <= vF {
		goto eo
	}
	gL = 0
	gM = ar
	gN = mO
ai:
	Fn2844(m, gL)
	a = m.M
	cZ = R
	c0 = p
	c1 = bt
	c2 = 0
	c3 = gM
	c4 = r
	c5 = fd
	c6 = S
	c7 = d
	c8 = q
	c9 = c
	da = 653
	db = s
	dc = t
	dd = f
	de = n
	df = k
	dg = l
	dh = j
	di = i
	dj = h
	dk = g
	dl = e
	dm = gN
	goto h
ec:
	mH = m.T0[fc].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if mH != 0 {
		V = mH
		dW = aF
		goto ee
	}
	mI = m.Env.PyErr_Occurred(m)
	a = m.M
	if mI == 0 {
		goto w
	}
	vy = m.G25
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	vA = Fn2885(m, mI, vz)
	a = m.M
	if vA != 0 {
		goto ep
	}
	mJ = 0
	b0 = R
	b1 = p
	b2 = Q
	b3 = mJ
	b4 = mJ
	b5 = r
	b6 = S
	b7 = d
	b8 = q
	b9 = b
	ca = o
	cb = c
	cc = 636
	cd = s
	ce = t
	cf = f
	cg = n
	ch = k
	ci = l
	cj = j
	ck = i
	cl = h
	cm = g
	cn = e
	goto f
bA:
	*(*int32)(unsafe.Add(a, uint32(ib))) = mG + 1
	ic = ib
	goto bB
ed:
	if mD <= aF {
		goto w
	}
	ia = *(*int32)(unsafe.Add(a, uint32(Q+16+aF<<2)))
	mF = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < mF {
		ic = ia
		goto bB
	}
	mG = mF
	ib = ia
	goto bA
ep:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
em:
	mM = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= mM {
		mN = mM
		goto en
	}
	u = R
	v = p
	w = r
	x = S
	y = d
	z = q
	A = b
	B = o
	C = c
	D = 652
	E = s
	F = t
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
bM:
	gL = cP
	gM = nt
	gN = ar
	goto ai
x:
	vN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if vN == 0 {
		goto bN
	}
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[53])))
	vQ = m.Env.PyDict_SetItem(m, d, vP, e)
	a = m.M
	if 0 <= vQ {
		goto bN
	}
	u = R
	v = p
	w = r
	x = S
	y = d
	z = q
	A = b
	B = o
	C = c
	D = 655
	E = s
	F = t
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
eo:
	fe = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fe {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fe + 1
	if fe == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fe
	if fe != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aj:
	mP = 0
	vG = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if vG < 1 {
		mX = mP
		goto bO
	}
	mQ = 0
	mR = mP
	id = mQ
	mS = mQ
eq:
	vH = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(vH+id)))
	mT = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < mT {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = mT + 1
er:
	Fn2844(m, mR)
	a = m.M
	dS = Fn2999(m, f, cP)
	a = m.M
	if dS != 0 {
		goto es
	}
	nt = 0
	goto bM
bO:
	mY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mY {
		goto bP
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mZ
	if mZ != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bP:
	Fn2844(m, mX)
	a = m.M
	m0 = 0
	vK = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[54])))
	vM = m.Env.PyDict_SetItem(m, e, vL, bt)
	a = m.M
	if m0 <= vM {
		goto et
	}
	b0 = R
	b1 = p
	b2 = bt
	b3 = 0
	b4 = m0
	b5 = r
	b6 = S
	b7 = d
	b8 = q
	b9 = b
	ca = o
	cb = c
	cc = 653
	cd = s
	ce = t
	cf = f
	cg = n
	ch = k
	ci = l
	cj = j
	ck = i
	cl = h
	cm = g
	cn = e
	goto f
eu:
	mX = cP
	goto bO
es:
	vI = m.Env.PyDict_SetItem(m, bt, cP, dS)
	a = m.M
	if vI != 0 {
		nt = dS
		goto bM
	}
	mU = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < mU {
		goto bQ
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = mV
	if mV != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bQ:
	mW = mS + 1
	vJ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if mW < vJ {
		mR = cP
		id = id + 4
		mS = mW
		goto eq
	}
	goto eu
et:
	m1 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < m1 {
		goto x
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = m2
	if m2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	goto x
bN:
	vR = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[55])))
	vT = m.Env.PyDict_SetItem(m, d, vS, g)
	a = m.M
	if !(0 <= vT) {
		u = R
		v = p
		w = r
		x = S
		y = d
		z = q
		A = b
		B = o
		C = c
		D = 656
		E = s
		F = t
		G = f
		H = n
		I = k
		J = l
		K = j
		L = i
		N = h
		O = g
		P = e
		goto a
	}
	vU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if vU == 0 {
		goto ev
	}
	vV = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[56])))
	vX = m.Env.PyDict_SetItem(m, d, vW, h)
	a = m.M
	if !(0 <= vX) {
		u = R
		v = p
		w = r
		x = S
		y = d
		z = q
		A = b
		B = o
		C = c
		D = 658
		E = s
		F = t
		G = f
		H = n
		I = k
		J = l
		K = j
		L = i
		N = h
		O = g
		P = e
		goto a
	}
ev:
	vY = m.G12
	if l7 == vY {
		goto bR
	}
	vZ = m.G11
	if l7 == vZ {
		goto bR
	}
	v0 = m.G5
	if l7 != v0 {
		goto ew
	}
bR:
	v1 = m.G12
	m4 = base.B2i32(l7 == v1)
ex:
	if m4 == 0 {
		goto bS
	}
	v2 = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[57])))
	v4 = m.Env.PyDict_SetItem(m, d, v3, l7)
	a = m.M
	if 0 <= v4 {
		goto bS
	}
	u = R
	v = p
	w = r
	x = S
	y = d
	z = q
	A = b
	B = o
	C = c
	D = 660
	E = s
	F = t
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
ew:
	m3 = m.Env.PyObject_IsTrue(m, l7)
	a = m.M
	if 0 <= m3 {
		m4 = m3
		goto ex
	}
	u = R
	v = p
	w = r
	x = S
	y = d
	z = q
	A = b
	B = o
	C = c
	D = 659
	E = s
	F = t
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
bS:
	v5 = m.G12
	if l13 == v5 {
		goto bT
	}
	v6 = m.G11
	if l13 == v6 {
		goto bT
	}
	v7 = m.G5
	if l13 != v7 {
		goto ey
	}
bT:
	v8 = m.G12
	m6 = base.B2i32(l13 == v8)
ez:
	if m6 == 0 {
		goto bU
	}
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[58])))
	wb = m.Env.PyDict_SetItem(m, d, wa, l13)
	a = m.M
	if 0 <= wb {
		goto bU
	}
	u = R
	v = p
	w = r
	x = S
	y = d
	z = q
	A = b
	B = o
	C = c
	D = 662
	E = s
	F = t
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
ey:
	m5 = m.Env.PyObject_IsTrue(m, l13)
	a = m.M
	if 0 <= m5 {
		m6 = m5
		goto ez
	}
	u = R
	v = p
	w = r
	x = S
	y = d
	z = q
	A = b
	B = o
	C = c
	D = 661
	E = s
	F = t
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
bU:
	wc = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[29])))
	aG = Fn2858(m, wd)
	a = m.M
	if aG == 0 {
		u = R
		v = p
		w = r
		x = S
		y = d
		z = q
		A = b
		B = o
		C = c
		D = 663
		E = s
		F = t
		G = f
		H = n
		I = k
		J = l
		K = j
		L = i
		N = h
		O = g
		P = e
		goto a
	}
	we = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[59])))
	cQ = Fn2858(m, wf)
	a = m.M
	if cQ == 0 {
		co = R
		cp = p
		cq = aG
		cr = r
		cs = S
		ct = d
		cu = q
		cv = b
		cw = o
		cx = c
		cy = 663
		cz = s
		cA = t
		cB = f
		cC = n
		cD = k
		cE = l
		cF = j
		cG = i
		cH = h
		cI = g
		cJ = e
		goto e
	}
	dT = m.Env.PyDict_Copy(m, d)
	a = m.M
	if dT == 0 {
		qx = R
		qy = p
		qz = aG
		qA = r
		qB = cQ
		qC = S
		qD = q
		qE = 663
		qF = s
		qG = t
		goto bs
	}
	wg = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[60])))
	dU = Fn2897(m, cQ, wh, dT)
	a = m.M
	if dU == 0 {
		rl = p
		rm = cQ
		rn = aG
		ro = r
		rp = S
		rq = q
		rr = 663
		rs = s
		rt = t
		ru = 0
		rv = dT
		rw = R
		goto bk
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < m7 {
		goto bV
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = m8
	if m8 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bV:
	m9 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < m9 {
		goto bW
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = na
	if na != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bW:
	wi = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	wj = m.G21
	if wi == wj {
		goto eA
	}
	nf = -2147483647
	dV = aG
	gK = 0
	ng = hZ
eB:
	nh = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nh
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = nh
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gK
	wk = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[61])))
	if cR == 0 {
		nq = dU
		nr = dV
		ns = gK
		goto eC
	}
	ni = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ni {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ni + 1
eD:
	nj = m.Env.PyObject_Vectorcall(m, dV, ng, nf, cR)
	a = m.M
	Fn2844(m, gK)
	a = m.M
	nk = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < nk {
		goto bX
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = nl
	if nl != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
bX:
	nm = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < nm {
		goto bY
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = nn
	if nn != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bY:
	no = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < no {
		goto bZ
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = np
	if np != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bZ:
	if nj != 0 {
		goto eE
	}
	ih = 0
	nq = ih
	nr = ih
	ns = ih
eC:
	p4 = R
	p5 = p
	p6 = nq
	p7 = nr
	p8 = r
	p9 = S
	qa = q
	qb = 663
	qc = s
	qd = t
	qe = ns
	goto bu
eA:
	ie = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	nb = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < nb {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = nb + 1
eF:
	nc = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < nc {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(ie))) = nc + 1
eG:
	nd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < nd {
		goto b0
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ne
	if ne != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
b0:
	nf = 2
	dV = ie
	gK = ig
	ng = b + 144
	goto eB
eE:
	gc = R
	gd = p
	ge = r
	gf = S
	gg = d
	gh = q
	sG = b
	sH = nj
	gi = c
	gj = s
	gk = t
	gl = f
	gm = n
	gn = k
	gp = l
	gq = j
	gr = i
	gs = h
	gt = g
	gu = e
	goto cA
eH:
	Fn2844(m, R)
	a = m.M
	wp = m.G5
	if T == wp {
		R = T
		aF = dW
		S = V
		goto p
	}
	wq = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[62])))
	bv = Fn2858(m, wr)
	a = m.M
	if bv != 0 {
		goto eI
	}
	b0 = T
	b1 = p
	b2 = Q
	b3 = 0
	b4 = nC
	b5 = r
	b6 = V
	b7 = d
	b8 = q
	b9 = b
	ca = o
	cb = c
	cc = 639
	cd = s
	ce = t
	cf = f
	cg = n
	ch = k
	ci = l
	cj = j
	ck = i
	cl = h
	cm = g
	cn = e
	goto f
ef:
	wn = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	wo = m.G21
	if wn == wo {
		goto eJ
	}
	ff = bu
	ik = 0
	ny = -2147483647
	nz = hY
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ik
	T = Fn2861(m, ff, nz, ny)
	a = m.M
	Fn2844(m, ik)
	a = m.M
	nA = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < nA {
		goto b1
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = nB
	if nB != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
b1:
	nC = 0
	if T != 0 {
		goto eH
	}
	nD = nC
	goto eg
eJ:
	ii = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	nu = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < nu {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = nu + 1
eL:
	nv = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < nv {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(ii))) = nv + 1
eM:
	nw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < nw {
		goto b2
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = nx
	if nx != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
b2:
	ff = ii
	ik = ij
	ny = 2
	nz = b + 144
	goto eK
eI:
	ws = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	wt = m.G21
	if ws == wt {
		goto eN
	}
	nI = -2147483648
	nJ = hZ
	cS = bv
	fg = 0
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l12
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fg
	wu = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[63])))
	if cT == 0 {
		goto eP
	}
	nK = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < nK {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = nK + 1
eQ:
	W = m.Env.PyObject_Vectorcall(m, cS, nJ, nI, cT)
	a = m.M
	Fn2844(m, fg)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < nL {
		goto b3
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = nM
	if nM != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
b3:
	nN = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < nN {
		goto b4
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = nO
	if nO != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
b4:
	in = 639
	if W == 0 {
		oY = r
		oZ = in
		o0 = s
		o1 = t
		goto bG
	}
	nP = *(*int32)(unsafe.Add(a, uint32(W)+4))
	wv = m.G31
	if nP == wv {
		goto eR
	}
	ww = m.G30
	if nP != ww {
		goto eS
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if nQ != 3 {
		fh = nQ
		goto b5
	}
	nR = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(nR)))
	nS = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < nS {
		io = nR
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(gO))) = nS + 1
	wx = *(*int32)(unsafe.Add(a, uint32(W)+12))
	io = wx
eT:
	gP = *(*int32)(unsafe.Add(a, uint32(io)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < nT {
		nU = io
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = nT + 1
	wy = *(*int32)(unsafe.Add(a, uint32(W)+12))
	nU = wy
eU:
	ip = *(*int32)(unsafe.Add(a, uint32(nU)+8))
	nV = *(*int32)(unsafe.Add(a, uint32(ip)))
	if nV <= 1073741823 {
		n3 = nV
		ir = ip
		n4 = gP
		n5 = gO
		goto b6
	}
	fi = ip
	fj = gP
	fk = gO
b7:
	n6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < n6 {
		Z = fi
		aa = fj
		ab = fk
		goto y
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = n7
	if n7 == 0 {
		oe = W
		of = fi
		og = fj
		oh = fk
		goto b8
	}
	Z = fi
	aa = fj
	ab = fk
y:
	Fn2844(m, t)
	a = m.M
	Fn2844(m, s)
	a = m.M
	Fn2844(m, r)
	a = m.M
	wM = m.G12
	if ab == wM {
		goto b9
	}
	wN = m.G11
	if ab == wN {
		goto b9
	}
	wO = m.G5
	if ab != wO {
		goto eV
	}
b9:
	wP = m.G12
	ol = base.B2i32(ab == wP)
eW:
	if ol == 0 {
		goto z
	}
	wQ = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[52])))
	wR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	on = *(*int32)(unsafe.Add(a, uint32(wR)+72))
	if on == 0 {
		goto eX
	}
	wS = m.T0[on].(func(*base.Module, int32, int32) int32)(m, T, om)
	a = m.M
	bw = wS
eY:
	oo = 647
	if bw == 0 {
		oV = oo
		goto bJ
	}
	dZ = m.Env.PyDict_New(m)
	a = m.M
	if dZ == 0 {
		cV = bw
		cW = oo
		goto d
	}
	wU = m.Env.PyDict_SetDefaultRef(m, h, bw, dZ, b+144)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aO != 0 {
		goto eZ
	}
	op = 0
	bC = T
	bD = p
	bE = Q
	bF = bw
	bG = op
	bH = Z
	bI = op
	bJ = V
	bK = d
	bL = q
	bM = c
	bN = 647
	bO = aa
	bP = ab
	bQ = f
	bR = n
	bS = k
	bT = l
	bU = j
	bV = i
	bW = h
	bX = g
	bY = e
	bZ = dZ
	goto g
eN:
	il = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	im = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	nE = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < nE {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = nE + 1
e0:
	nF = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < nF {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(il))) = nF + 1
e1:
	nG = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < nG {
		goto ca
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = nH
	if nH != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ca:
	nI = 1
	nJ = b + 144
	cS = il
	fg = im
	goto eO
d:
	goto el
eP:
	cU = 0
	ok = 639
	if fg == cU {
		bC = T
		bD = p
		bE = Q
		bF = cU
		bG = cU
		bH = r
		bI = cU
		bJ = V
		bK = d
		bL = q
		bM = c
		bN = ok
		bO = s
		bP = t
		bQ = f
		bR = n
		bS = k
		bT = l
		bU = j
		bV = i
		bW = h
		bX = g
		bY = e
		bZ = cS
		goto g
	}
	g6 = p
	g7 = Q
	g8 = cU
	g9 = r
	ha = V
	hb = q
	hc = ok
	hd = s
	he = t
	hf = f
	hg = n
	hh = k
	hi = l
	hj = j
	hk = i
	hl = h
	hm = g
	hn = e
	ho = c
	hp = d
	hq = cU
	hr = cS
	ea = fg
	hs = cU
	ht = T
	goto r
b8:
	m.Env.X_Py_Dealloc(m, oe)
	a = m.M
	Z = of
	aa = og
	ab = oh
	goto y
e2:
	n8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < n8 {
		goto cb
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = n9
	if n9 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cb:
	wG = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(wH)+112))
	dX = m.T0[gS].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	if dX != 0 {
		goto e3
	}
	oa = 0
	iu = wG + 24961
	iv = oa
	iw = oa
	goto ah
cc:
	a0 = T
	a1 = p
	a2 = Q
	a3 = 0
	a4 = W
	a5 = r
	a6 = V
	a7 = d
	a8 = q
	a9 = b
	ba = o
	bb = c
	bc = in
	bd = s
	be = t
	bf = f
	bg = n
	bh = k
	bi = l
	bj = j
	bk = i
	bl = h
	bm = g
	bn = e
	goto c
eS:
	au = m.Env.PyObject_GetIter(m, W)
	a = m.M
	if au != 0 {
		goto e2
	}
	goto cc
b6:
	*(*int32)(unsafe.Add(a, uint32(ir))) = n3 + 1
	fi = ir
	fj = n4
	fk = n5
	goto b7
e4:
	gQ = *(*int32)(unsafe.Add(a, uint32(W)+16))
	n0 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < n0 {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = n0 + 1
e5:
	gR = *(*int32)(unsafe.Add(a, uint32(W)+20))
	n1 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < n1 {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = n1 + 1
e6:
	iq = *(*int32)(unsafe.Add(a, uint32(W)+24))
	n2 = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741824 <= n2 {
		fi = iq
		fj = gR
		fk = gQ
		goto b7
	}
	n3 = n2
	ir = iq
	n4 = gR
	n5 = gQ
	goto b6
b5:
	if fh < 4 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	wz = m.G1
	wA = m.G24
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	wC = m.Env.PyErr_Format(m, wB, wz+94881, b+48)
	a = m.M
	goto cc
eR:
	nW = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if nW == 3 {
		goto e4
	}
	fh = nW
	goto b5
e7:
	nX = 0
	if fh < nX {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fh
	nY = m.G1
	if fh == 1 {
		goto e8
	}
	nZ = 24961
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nY + nZ
	wD = m.G24
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	wF = m.Env.PyErr_Format(m, wE, nY+48057, b+64)
	a = m.M
	goto bH
e8:
	nZ = 95378
	goto e9
e3:
	wI = m.G1
	dY = m.T0[gS].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	if dY == 0 {
		iu = wI + 95378
		iv = 1
		iw = 0
		goto ah
	}
	wJ = m.G1
	fl = m.T0[gS].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	if fl == 0 {
		iu = wJ + 24961
		iv = 2
		iw = dY
		goto ah
	}
	ob = 0
	wK = m.T0[gS].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	wL = Fn2961(m, wK, 3)
	a = m.M
	if !(ob <= wL) {
		g6 = p
		g7 = Q
		g8 = au
		g9 = r
		ha = V
		hb = q
		hc = 639
		hd = s
		he = t
		hf = f
		hg = n
		hh = k
		hi = l
		hj = j
		hk = i
		hl = h
		hm = g
		hn = e
		ho = c
		hp = d
		hq = ob
		hr = dX
		ea = fl
		hs = dY
		ht = T
		goto r
	}
	oc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < oc {
		Z = fl
		aa = dY
		ab = dX
		goto y
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = od
	if od != 0 {
		Z = fl
		aa = dY
		ab = dX
		goto y
	}
	oe = au
	of = fl
	og = dY
	oh = dX
	goto b8
eV:
	oi = 0
	oj = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if oi <= oj {
		ol = oj
		goto eW
	}
	cV = oi
	cW = 646
	goto d
z:
	wX = m.G12
	if aa == wX {
		goto cd
	}
	wY = m.G11
	if aa == wY {
		goto cd
	}
	wZ = m.G5
	if aa != wZ {
		goto fa
	}
cd:
	w0 = m.G12
	oD = base.B2i32(aa == w0)
fb:
	if oD == 0 {
		goto A
	}
	d0 = m.Env.PyDict_New(m)
	a = m.M
	if d0 != 0 {
		goto fc
	}
	oV = 649
	goto bJ
eX:
	wT = m.Env.PyObject_GetAttr(m, T, om)
	a = m.M
	bw = wT
	goto eY
eZ:
	oq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < oq {
		goto ce
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = or
	if or != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ce:
	os = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < os {
		goto cf
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ot
	if ot != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
cf:
	ou = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ou {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ou + 1
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	wV = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aO
	gT = m.Env.PyObject_VectorcallMethod(m, wW, b+144, int32(-2147483646), int32(0))
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ov {
		goto ak
	}
	is = ov + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = is
	if is != 0 {
		ox = is
		goto fe
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ow {
		goto ak
	}
	ox = ow
fe:
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = oy
	if oy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ak:
	if gT == 0 {
		cV = 0
		cW = 647
		goto d
	}
	oz = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < oz {
		goto z
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = oA
	if oA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
	goto z
fa:
	oB = 0
	oC = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if oB <= oC {
		oD = oC
		goto fb
	}
	cV = oB
	cW = 648
	goto d
A:
	w6 = m.G12
	if Z == w6 {
		goto cg
	}
	w7 = m.G11
	if Z == w7 {
		goto cg
	}
	w8 = m.G5
	if Z != w8 {
		goto ff
	}
cg:
	w9 = m.G12
	oQ = base.B2i32(Z == w9)
fg:
	if oQ == 0 {
		R = T
		r = Z
		aF = dW
		S = V
		s = aa
		t = ab
		goto p
	}
	oR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < oR {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = oR + 1
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	oS = 0
	xa = m.G1
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[64])))
	gV = m.Env.PyObject_VectorcallMethod(m, xb, b+144, int32(-2147483646), oS)
	a = m.M
	Fn2844(m, f)
	a = m.M
	if gV != 0 {
		goto fi
	}
	cV = oS
	cW = 651
	goto d
fc:
	w1 = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[51])))
	w3 = m.Env.PyDict_SetDefaultRef(m, e, w2, d0, b+144)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aP == 0 {
		oE = 0
		r5 = p
		r6 = Q
		r7 = oE
		r8 = Z
		r9 = V
		sa = q
		sb = 649
		sc = aa
		sd = ab
		se = f
		sf = n
		sg = k
		sh = l
		si = j
		sj = i
		sk = h
		sl = g
		sm = e
		sn = c
		so = d
		sp = oE
		sq = d0
		sr = T
		goto as
	}
	oF = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < oF {
		goto ch
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = oG
	if oG != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
ch:
	oH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < oH {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = oH + 1
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	w4 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	gU = m.Env.PyObject_VectorcallMethod(m, w5, b+144, int32(-2147483646), int32(0))
	a = m.M
	oI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < oI {
		goto al
	}
	it = oI + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = it
	if it != 0 {
		oK = it
		goto fk
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < oJ {
		goto al
	}
	oK = oJ
fk:
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = oL
	if oL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
al:
	if gU == 0 {
		cV = 0
		cW = 649
		goto d
	}
	oM = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < oM {
		goto A
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = oN
	if oN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
	goto A
ff:
	oO = 0
	oP = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if oO <= oP {
		oQ = oP
		goto fg
	}
	cV = oO
	cW = 650
	goto d
fi:
	oT = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < oT {
		R = T
		r = Z
		aF = dW
		S = V
		s = aa
		t = ab
		goto p
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = oU
	if oU != 0 {
		R = T
		r = Z
		aF = dW
		S = V
		s = aa
		t = ab
		goto p
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
	R = T
	r = Z
	aF = dW
	S = V
	s = aa
	t = ab
	goto p
fl:
	Fn2844(m, p)
	a = m.M
	xl = m.G5
	if X == xl {
		aE = d1
		p = X
		q = am
		goto n
	}
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[62])))
	by = Fn2858(m, xn)
	a = m.M
	if by != 0 {
		goto fm
	}
	co = 0
	cp = X
	cq = U
	cr = ag
	cs = pi
	ct = d
	cu = am
	cv = b
	cw = o
	cx = c
	cy = 623
	cz = ah
	cA = ai
	cB = f
	cC = n
	cD = k
	cE = l
	cF = j
	cG = i
	cH = h
	cI = g
	cJ = e
	goto e
dh:
	xj = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	xk = m.G21
	if xj == xk {
		goto fn
	}
	fm = bx
	pe = hY
	iz = 0
	pf = -2147483647
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iz
	X = Fn2861(m, fm, pe, pf)
	a = m.M
	Fn2844(m, iz)
	a = m.M
	pg = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < pg {
		goto ci
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = ph
	if ph != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
ci:
	pi = 0
	if X != 0 {
		goto fl
	}
	pj = pi
	goto di
fn:
	ix = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	pa = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < pa {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(iy))) = pa + 1
fp:
	pb = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < pb {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = pb + 1
fq:
	pc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < pc {
		goto cj
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pd
	if pd != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cj:
	fm = ix
	pe = b + 144
	iz = iy
	pf = 2
	goto fo
fm:
	xo = *(*int32)(unsafe.Add(a, uint32(by)+4))
	xp = m.G21
	if xo == xp {
		goto fr
	}
	po = hZ
	gW = 0
	pp = -2147483648
	d2 = by
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l12
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gW
	xq = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[63])))
	if cX == 0 {
		pw = gW
		px = d2
		goto ft
	}
	pq = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < pq {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = pq + 1
fu:
	ac = m.Env.PyObject_Vectorcall(m, d2, po, pp, cX)
	a = m.M
	Fn2844(m, gW)
	a = m.M
	pr = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < pr {
		goto ck
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ps
	if ps != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ck:
	pt = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < pt {
		goto cl
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = pu
	if pu != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
cl:
	if ac != 0 {
		goto fv
	}
	pv = 0
	pw = pv
	px = pv
ft:
	py = 0
	p4 = py
	p5 = X
	p6 = pw
	p7 = U
	p8 = ag
	p9 = py
	qa = am
	qb = 623
	qc = ah
	qd = ai
	qe = px
	goto bu
fr:
	iA = *(*int32)(unsafe.Add(a, uint32(by)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(by)+12))
	pk = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < pk {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(iB))) = pk + 1
fw:
	pl = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < pl {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(iA))) = pl + 1
fx:
	pm = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < pm {
		goto cm
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pn
	if pn != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cm:
	po = b + 144
	gW = iB
	pp = 1
	d2 = iA
	goto fs
fv:
	pz = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	xr = m.G31
	if pz == xr {
		goto fy
	}
	xs = m.G30
	if pz != xs {
		goto fz
	}
	pA = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if pA != 3 {
		fn = pA
		goto cn
	}
	pB = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(pB)))
	pC = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < pC {
		iC = pB
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(gX))) = pC + 1
	xt = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	iC = xt
fA:
	gY = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	pD = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < pD {
		pE = iC
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(gY))) = pD + 1
	xu = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	pE = xu
fB:
	iD = *(*int32)(unsafe.Add(a, uint32(pE)+8))
	pF = *(*int32)(unsafe.Add(a, uint32(iD)))
	if pF <= 1073741823 {
		pN = pF
		pO = gX
		pP = gY
		iG = iD
		goto co
	}
	fo = gX
	fp = gY
	fq = iD
cp:
	pQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < pQ {
		ad = fo
		ae = fp
		af = fq
		goto B
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = pR
	if pR == 0 {
		pY = ac
		pZ = fo
		p0 = fp
		p1 = fq
		goto cq
	}
	ad = fo
	ae = fp
	af = fq
B:
	Fn2844(m, ai)
	a = m.M
	Fn2844(m, ah)
	a = m.M
	Fn2844(m, ag)
	a = m.M
	xI = m.G12
	if ad == xI {
		goto cr
	}
	xJ = m.G11
	if ad == xJ {
		goto cr
	}
	xK = m.G5
	if ad != xK {
		goto fC
	}
cr:
	xL = m.G12
	qg = base.B2i32(ad == xL)
	goto bt
cq:
	m.Env.X_Py_Dealloc(m, pY)
	a = m.M
	ad = pZ
	ae = p0
	af = p1
	goto B
fD:
	pS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < pS {
		goto cs
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = pT
	if pT != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cs:
	xC = m.G1
	pU = 0
	xD = *(*int32)(unsafe.Add(a, uint32(av)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(xD)+112))
	d3 = m.T0[g1].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	if d3 != 0 {
		goto fE
	}
	iJ = xC + 24961
	iK = pU
	iL = 0
	goto af
ct:
	iN = 0
	iO = 623
	goto ae
fz:
	av = m.Env.PyObject_GetIter(m, ac)
	a = m.M
	if av != 0 {
		goto fD
	}
	goto ct
co:
	*(*int32)(unsafe.Add(a, uint32(iG))) = pN + 1
	fo = pO
	fp = pP
	fq = iG
	goto cp
fF:
	gZ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	pK = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < pK {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = pK + 1
fG:
	g0 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	pL = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < pL {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = pL + 1
fH:
	iF = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	pM = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741824 <= pM {
		fo = gZ
		fp = g0
		fq = iF
		goto cp
	}
	pN = pM
	pO = gZ
	pP = g0
	iG = iF
	goto co
cn:
	if fn < 4 {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	xv = m.G1
	xw = m.G24
	xx = *(*int32)(unsafe.Add(a, uint32(xw)))
	xy = m.Env.PyErr_Format(m, xx, xv+94881, b)
	a = m.M
	goto ct
fy:
	pG = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if pG == 3 {
		goto fF
	}
	fn = pG
	goto cn
fI:
	iE = 0
	pH = 623
	if fn < iE {
		iN = iE
		iO = pH
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fn
	pI = m.G1
	if fn == 1 {
		goto fJ
	}
	pJ = 24961
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pI + pJ
	xz = m.G24
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	xB = m.Env.PyErr_Format(m, xA, pI+48057, b+16)
	a = m.M
	iN = iE
	iO = pH
	goto ae
fJ:
	pJ = 95378
	goto fK
fE:
	xE = m.G1
	d4 = m.T0[g1].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	if d4 == 0 {
		iJ = xE + 95378
		iK = pU
		iL = 1
		goto af
	}
	xF = m.G1
	fr = m.T0[g1].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	if fr == 0 {
		iJ = xF + 24961
		iK = d4
		iL = 2
		goto af
	}
	pV = 0
	xG = m.T0[g1].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	xH = Fn2961(m, xG, 3)
	a = m.M
	if !(pV <= xH) {
		q0 = 0
		q1 = av
		q2 = fr
		q3 = ag
		q4 = d4
		q5 = pV
		q6 = 623
		q7 = ah
		q8 = ai
		q9 = d3
		goto bo
	}
	pW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < pW {
		ad = d3
		ae = d4
		af = fr
		goto B
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = pX
	if pX != 0 {
		ad = d3
		ae = d4
		af = fr
		goto B
	}
	pY = av
	pZ = d3
	p0 = d4
	p1 = fr
	goto cq
fC:
	p2 = 0
	p3 = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if p2 <= p3 {
		qg = p3
		goto bt
	}
	d7 = p2
	d8 = 630
	goto i
v:
	xT = m.G12
	if ae == xT {
		goto cu
	}
	xU = m.G11
	if ae == xU {
		goto cu
	}
	xV = m.G5
	if ae != xV {
		goto fL
	}
cu:
	xW = m.G12
	qI = base.B2i32(ae == xW)
	goto bq
dX:
	xP = m.Env.PyObject_GetAttr(m, X, qh)
	a = m.M
	bz = xP
	goto dY
dZ:
	xQ = m.Env.PyDict_SetDefaultRef(m, g, bz, d5, b+144)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aQ == 0 {
		g2 = 0
		q0 = g2
		q1 = g2
		q2 = g2
		q3 = af
		q4 = bz
		q5 = g2
		q6 = 631
		q7 = ae
		q8 = ad
		q9 = d5
		goto bo
	}
	qk = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < qk {
		goto cv
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ql
	if ql != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cv:
	qm = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < qm {
		goto cw
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = qn
	if qn != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
cw:
	qo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qo {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = qo + 1
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ad
	xR = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
	g3 = m.Env.PyObject_VectorcallMethod(m, xS, b+144, int32(-2147483646), int32(0))
	a = m.M
	qp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qp {
		goto am
	}
	iH = qp + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iH
	if iH != 0 {
		qr = iH
		goto fN
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	qq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qq {
		goto am
	}
	qr = qq
fN:
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = qs
	if qs != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
am:
	if g3 == 0 {
		goto bp
	}
	qt = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < qt {
		goto v
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = qu
	if qu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
	goto v
fL:
	qv = 0
	qw = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if qv <= qw {
		qI = qw
		goto bq
	}
	d7 = qv
	d8 = 632
	goto i
br:
	goto dV
u:
	x2 = m.G12
	if af == x2 {
		goto cx
	}
	x3 = m.G11
	if af == x3 {
		goto cx
	}
	x4 = m.G5
	if af != x4 {
		goto fO
	}
cx:
	x5 = m.G12
	qV = base.B2i32(af == x5)
fP:
	if qV == 0 {
		aE = d1
		p = X
		ag = af
		q = am
		ah = ae
		ai = ad
		goto n
	}
	qW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < qW {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = qW + 1
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	qX = 0
	x6 = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[64])))
	g5 = m.Env.PyObject_VectorcallMethod(m, x7, b+144, int32(-2147483646), qX)
	a = m.M
	Fn2844(m, f)
	a = m.M
	if g5 != 0 {
		goto fR
	}
	d7 = qX
	d8 = 635
	goto i
dW:
	qK = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < qK {
		goto cy
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = qL
	if qL != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
cy:
	qM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < qM {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = qM + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ae
	x0 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	g4 = m.Env.PyObject_VectorcallMethod(m, x1, b+144, int32(-2147483646), int32(0))
	a = m.M
	qN = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < qN {
		goto an
	}
	iI = qN + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iI
	if iI != 0 {
		qP = iI
		goto fT
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	qO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < qO {
		goto an
	}
	qP = qO
fT:
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = qQ
	if qQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
an:
	if g4 == 0 {
		goto br
	}
	qR = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < qR {
		goto u
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = qS
	if qS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
	goto u
fO:
	qT = 0
	qU = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	if qT <= qU {
		qV = qU
		goto fP
	}
	d7 = qT
	d8 = 634
	goto i
fR:
	qY = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < qY {
		aE = d1
		p = X
		ag = af
		q = am
		ah = ae
		ai = ad
		goto n
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = qZ
	if qZ != 0 {
		aE = d1
		p = X
		ag = af
		q = am
		ah = ae
		ai = ad
		goto n
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
	aE = d1
	p = X
	ag = af
	q = am
	ah = ae
	ai = ad
	goto n
c6:
	rC = 95378
	goto c7
}
func Fn4441(m *base.Module, l0 int32) int32 {
	a := m.M
	var kX, b, kY, dD, kZ, k0, k1, dE, dF, ca, cv, dG, dH, dI, dJ, dK int32
	var dL, cw, k2, k3, k4, k5, cx, dM, cy, dN, k6, dO, cz, k7, dP, k8 int32
	var dQ, dR, dS, dT, dU, dV, dW, cA, I, bx, dX, dY, cB, k9, la, a3 int32
	var cb, aL, lb, lc, dZ, d0, ld, d1, d2, cC, by, le, lf, cD, cc, cE int32
	var cF, cd, ce, cG, cH, cf, cI, lg, lh, d3, d4, cg, li, ch, d5, d6 int32
	var lj, d7, d8, cJ, ci, d9, lk, ea, eb, cK, cL, ec, ed, ee, ef, eg int32
	var cM, ab, ac, ll, lm, ln, eh, lo, ei, lp, ej, lq, ek, lr, el, ls int32
	var em, lt, en, lu, eo, lv, ep, lw, eq, bz, er, es, et, eu, lx, ly int32
	var cN, lz, lA, lB, ev, ew, ex, ey, ez, eA, eB, lC, lD, lE, lF, cO int32
	var lG, eC, lH, lI, lJ, cP, lK, lL, lM, lN, cQ, lO, lP, eD, lQ, lR int32
	var lS, lT, lU, lV, lW, lX, lY, lZ, l1, l2, l3, l4, l5, l6, l7, l8 int32
	var l9, ma, mb, eE, a4, eF, eG, mc, md, me, eH, eI, cR, mf, mg, a5 int32
	var eJ, mh, mi, mj, eK, eL, cS, mk, ml, a6, eM, mm, mn, mo, eN, eO int32
	var cT, mp, mq, a7, eP, mr, ms, mt, eQ, eR, cU, mu, mv, a8, eS, mw int32
	var mx, my, eT, eU, cV, mz, mA, a9, eV, mB, mC, mD, eW, eX, cW, mE int32
	var mF, ba, eY, mG, mH, mI, eZ, e0, cX, mJ, mK, bb, e1, mL, mM, mN int32
	var e2, e3, cY, mO, mP, bc, e4, mQ, mR, mS, e5, e6, cZ, mT, mU, bd int32
	var e7, mV, mW, mX, e8, e9, cj, mY, mZ, m0, be, c0, m1, m2, c1, fa int32
	var bf, m3, m4, m5, fb, fc, fd, fe, ff, c2, m6, m7, bg, fg, m8, m9 int32
	var na, fh, fi, c3, nb, nc, bh, fj, nd, ne, nf, fk, fl, c4, ng, nh int32
	var bi, fm, ni, nj, nk, fn, fo, c5, nl, nm, bj, fp, nn, no, np, fq int32
	var fr, c6, nq, nr, bk, fs, ns, nt, nu, ft, fu, c7, nv, nw, bl, fv int32
	var nx, ny, nz, fw, fx, c8, nA, nB, bm, fy, nC, nD, nE, fz, fA, c9 int32
	var nF, nG, bn, fB, nH, nI, nJ, fC, fD, nK, nL, ah, nM, fE, nN, fF int32
	var nO, nP, bo, fG, fH, fI, fJ, nQ, nR, bp, fK, fL, fM, fN, nS, nT int32
	var nU, fO, fP, bA, fQ, nV, nW, nX, nY, ai, nZ, n0, da, fR, fS, fT int32
	var n1, n2, n3, fU, fV, db, dc, n4, fW, n5, v, fX, bB, dd, n6, n7 int32
	var n8, n9, aj, oa, ob, oc, od, fY, oe, of, fZ, f0, f1, f2, ck, f3 int32
	var bC, og, oh, oi, oj, ad, ok, ol, de, f4, om, on, oo, f5, op, oq int32
	var f6, f7, f8, f9, cl, ga, bD, or, os, ot, ou, ak, ov, ow, ox, oy int32
	var gb, oz, oA, gc, gd, ge, gf, gg, oB, oC, gh, oD, aM, gi, oE, gj int32
	var gk, oF, oG, oH, gl, gm, gn, gp, oI, oJ, al, oK, gq, oL, gr, oM int32
	var oN, aN, gs, gt, gu, F, gv, gw, gx, cm, t, gy, gz, B, df, gA int32
	var gB, oO, h, gC, oP, oQ, gD, gE, gF, H, cn, gG, bE, oR, oS, oT int32
	var oU, ae, oV, oW, oX, oY, oZ, gH, o0, o1, gI, gJ, gK, co, gL, bF int32
	var o2, o3, o4, o5, am, o6, o7, o8, o9, gM, pa, pb, gN, gO, gP, cp int32
	var gQ, bG, pc, pd, pe, pf, an, pg, ph, pi, pj, gR, pk, pl, gS, gT int32
	var gU, cq, gV, bH, pm, pn, po, pp, ao, pq, pr, ps, pt, gW, pu, pv int32
	var gX, gY, gZ, pw, px, ap, py, g0, g1, g2, pz, pA, pB, g3, g4, g5 int32
	var g6, g7, g8, g9, ha, aq, dg, bI, pC, pD, pE, pF, aO, pG, hb, pH int32
	var pI, pJ, hc, hd, dh, di, pK, he, pL, V, hf, bJ, dj, pM, pN, pO int32
	var pP, ar, pQ, pR, pS, pT, hg, pU, pV, hh, hi, hj, hk, hl, pW, pX int32
	var hm, pY, aP, pZ, hn, ho, p0, p1, p2, hp, hq, hr, hs, dk, dl, p3 int32
	var ht, p4, f, hu, bK, dm, p5, p6, p7, p8, as, p9, qa, qb, qc, hv int32
	var qd, qe, hw, hx, hy, hz, hA, cr, bL, qf, qg, qh, qi, at, qj, qk int32
	var ql, qm, hB, qn, qo, hC, hD, hE, hF, hG, dn, bM, qp, qq, qr, qs int32
	var au, qt, qu, qv, qw, hH, qx, qy, hI, hJ, hK, hL, hM, do, bN, qz int32
	var qA, qB, qC, av, qD, qE, qF, qG, hN, qH, qI, hO, hP, hQ, hR, hS int32
	var dp, bO, qJ, qK, qL, qM, aw, qN, qO, qP, qQ, hT, qR, qS, hU, hV int32
	var hW, hX, hY, qT, qU, hZ, qV, aQ, qW, h0, h1, qX, qY, qZ, h2, h3 int32
	var h4, h5, q0, q1, ax, q2, h6, q3, h7, q4, q5, bq, h8, h9, ia, ib int32
	var q6, q7, br, ic, id, ie, ig, q8, q9, ra, ih, ii, rb, rc, ay, rd int32
	var ij, re, ik, rf, rg, bs, il, im, in, rh, ri, bt, io, ip, iq, ir int32
	var rj, rk, rl, is, it, bu, bP, iu, rm, rn, ro, iv, iw, ix, rp, rq int32
	var W, G, iy, cs, P, iz, iA, X, dq, iB, rr, rs, af, rt, ru, iC int32
	var iD, rv, rw, aR, rx, iE, ry, rz, rA, iF, iG, iH, iI, iJ, iK, iL int32
	var iM, bQ, rB, rC, rD, rE, aS, rF, iN, rG, rH, rI, iO, iP, u, bR int32
	var rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY int32
	var rZ, r0, bv, dr, r1, r2, r3, iQ, iR, r4, r5, az, r6, iS, r7, iT int32
	var r8, r9, aT, iU, iV, sa, sb, sc, iW, iX, iY, sd, se, sf, iZ, i0 int32
	var i, sg, sh, aA, si, i1, sj, i2, sk, sl, aU, i3, i4, ds, sm, sn int32
	var so, i5, i6, sp, sq, aB, sr, i7, ss, i8, st, su, aV, i9, ja, sv int32
	var sw, sx, jb, jc, sy, sz, aC, sA, jd, sB, je, sC, sD, aW, jf, jg int32
	var dt, sE, sF, sG, jh, ji, sH, sI, aD, sJ, jj, sK, jk, sL, sM, aX int32
	var jl, jm, sN, sO, sP, jn, jo, sQ, sR, aE, sS, jp, sT, jq, sU, sV int32
	var aY, jr, js, du, sW, sX, sY, jt, ju, sZ, s0, aF, s1, jv, s2, jw int32
	var s3, s4, aZ, jx, jy, s5, s6, s7, jz, jA, jB, s8, s9, ta, jC, jD int32
	var jE, dv, tb, jF, tc, g, bS, jG, td, te, tf, tg, aG, th, ti, tj int32
	var tk, jH, tl, tm, jI, jJ, jK, bT, jL, tn, to, tp, tq, aH, tr, ts int32
	var tt, tu, jM, tv, tw, jN, jO, jP, bU, jQ, tx, ty, tz, tA, aI, tB int32
	var tC, tD, tE, jR, tF, tG, jS, jT, jU, bV, jV, tH, tI, tJ, tK, aJ int32
	var tL, tM, tN, tO, jW, tP, tQ, jX, jY, jZ, bW, j0, tR, tS, tT, tU int32
	var aK, tV, tW, tX, tY, j1, tZ, t0, j2, j3, j4, j5, t1, t2, t3, a0 int32
	var t4, j6, t5, t6, t7, j7, j8, j9, ka, kb, t8, t9, ua, ub, bX, kc int32
	var uc, ud, ue, uf, a1, ug, kd, uh, ui, uj, ke, kf, bY, kg, uk, ul int32
	var um, un, a2, uo, kh, up, uq, ur, ki, kj, kk, us, ut, bZ, ct, kl int32
	var km, kn, ko, bw, kp, uu, uv, uw, kq, kr, ks, kt, ku, kv, kw, kx int32
	var ky, kz, kA, kB, kC, Y, Z, aa, kD, dw, dx, j, k, l, n, kE int32
	var J, Q, R, S, T, U, kF, kG, w, x, y, z, A, kH, kI, b0 int32
	var b1, b2, b3, K, L, N, O, kJ, kK, b4, b5, b6, C, D, E, kL int32
	var kM, b7, b8, b9, o, p, q, kN, kO, r, s, kP, ux, uy, uz, dy int32
	var dz, kQ, kR, c, d, e, uA, kS, uB, uC, dA, kT, cu, uD, kU, kV int32
	var uE, uF, uG, uH, ag, uI, uJ, kW, dB, dC int32
	var uK, uL int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k6, nZ, oa, ok, ov, oE, oV, oW, o6, pg, pq, py, pG, pQ, pZ, p9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qj, qt, qD, qN, qW, rx, rF, th, tr, tB, tL, tV, t4, ug, uo
	kX = m.G0
	b = kX - 256
	m.G0 = b
	kY = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[65])))
	if dD == 0 {
		goto bi
	}
	if dD != l0 {
		goto bj
	}
	dB = 0
	dC = b
p:
	m.G0 = dC + 256
	return dB
bi:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dE {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dE + 1
bk:
	dF = m.G1
	*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[65]))) = l0
	ca = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[66]))) = ca
	cv = 0
	if ca != 0 {
		goto bl
	}
	c = b
	d = cv
	e = 1
a:
	uA = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[65])))
	if kS == 0 {
		goto bm
	}
	uB = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[66])))
	if d^1|base.B2i32(uC == 0) != 0 {
		cu = kS
		goto bn
	}
	dA = m.G1
	Fn4470(m, dA+7541, e, dA+1187)
	a = m.M
	kT = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[65])))
	if kT == 0 {
		ag = c
		goto k
	}
	cu = kT
bn:
	uD = m.G1
	*(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[65]))) = 0
	kU = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kU {
		ag = c
		goto k
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kV
	if kV != 0 {
		ag = c
		goto k
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	ag = c
k:
	uI = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[65])))
	if uJ != 0 {
		goto bo
	}
	kW = -1
bp:
	dB = kW
	dC = ag
	goto p
bj:
	kZ = m.G1
	k0 = m.G6
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	m.Env.PyErr_SetString(m, k1, kZ+87753)
	a = m.M
	dB = -1
	dC = b
	goto p
bl:
	dG = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dG {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dG + 1
bq:
	dH = m.G1
	dI = m.Env.PyImport_AddModuleRef(m, dH+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[67]))) = dI
	if dI == 0 {
		c = b
		d = cv
		e = 1
		goto a
	}
	dJ = m.G1
	dK = m.Env.PyImport_AddModuleRef(m, dJ+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[68]))) = dK
	if dK == 0 {
		c = b
		d = cv
		e = 1
		goto a
	}
	dL = 0
	cw = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[65])))
	k3 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[67])))
	k4 = m.Env.PyObject_SetAttrString(m, k2, cw+76223, k3)
	a = m.M
	if !(dL <= k4) {
		c = b
		d = dL
		e = 1
		goto a
	}
	k5 = m.G7
	cx = *(*int32)(unsafe.Add(a, uint32(k5)))
	if cx&-65536 == 51314688 {
		goto br
	}
	dM = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cx) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cx)>>(uint(dM)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cy + 7546
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cy + 49329
	dN = b + 48
	k6 = m.Env.PyOS_snprintf(m, dN, int32(200), cy+66380, b+dM)
	a = m.M
	dO = 1
	cz = 0
	k7 = m.Env.PyErr_WarnEx(m, cz, dN, dO)
	a = m.M
	if k7 < cz {
		c = b
		d = cz
		e = dO
		goto a
	}
br:
	dP = 0
	k8 = m.G1
	dQ = m.Env.PyTuple_New(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[69]))) = dQ
	if dQ == 0 {
		c = b
		d = dP
		e = 1
		goto a
	}
	dR = 0
	dS = m.G1
	dT = m.Env.PyBytes_FromStringAndSize(m, dS+95378, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[70]))) = dT
	if dT == 0 {
		c = b
		d = dR
		e = 1
		goto a
	}
	dU = 0
	dV = m.G1
	dW = m.Env.PyUnicode_FromStringAndSize(m, dV+95378, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[71]))) = dW
	if dW == 0 {
		c = b
		d = dU
		e = 1
		goto a
	}
	cA = 0
	I = m.Env.PyBytes_FromStringAndSize(m, cA, int32(4889))
	a = m.M
	if I == cA {
		c = b
		d = cA
		e = 1
		goto a
	}
	bx = I + 16
	dX = 0
	dY = dX
	cB = dX
bs:
	k9 = m.G1
	la = int32(*(*uint8)(unsafe.Add(a, uint32(k9+228576+cB))))
	a3 = dY
	cb = la | 65280
	aL = cB + 1
bt:
	if cb&1 == 0 {
		goto bu
	}
	lb = m.G1
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(lb+228576+aL))))
	*(*uint8)(unsafe.Add(a, uint32(bx+a3))) = uint8(lc)
	dZ = 1
	cd = a3 + dZ
	ce = aL + dZ
bv:
	if 4889 <= uint32(cd) {
		goto bw
	}
	if cb&512 == 0 {
		dY = cd
		cB = ce
		goto bs
	}
	a3 = cd
	cb = int32(uint32(cb) >> 1)
	aL = ce
	goto bt
bw:
	if ce != 3711 {
		goto bx
	}
	cG = 0
	cH = cG
	cf = cG
	cI = cG
by:
	lg = m.G1
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(lg+227056+cf))))
	d3 = lh & 63
	d4 = 0
	cg = m.Env.PyUnicode_DecodeUTF8(m, bx+cH, d3, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cg
	if cg == d4 {
		ch = cg
		goto q
	}
	if uint32(cI) < 21 {
		ch = cg
		goto q
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	li = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ch = li
q:
	if ch != 0 {
		goto bz
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d5 {
		goto r
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d6
	if d6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	c = b
	d = 0
	e = 1
	goto a
bu:
	d0 = aL + 2
	ld = m.G1
	d1 = ld + 228576 + aL
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(d1))))
	cC = d2 & 255
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d1+1))))
	if d2 <= -1 {
		goto bA
	}
	cD = d0
	cc = by
	cE = cC
s:
	cF = cc + 3
	if cF == 0 {
		goto bB
	}
	base.MemoryCopy(m, bx+a3, bx+(a3-(cE+cc))+-3, cF)
bB:
	cd = cF + a3
	ce = cD
	goto bv
bA:
	if !(base.I32_extend8_s(by) < 0) {
		cD = d0
		cc = by & 31
		cE = by<<2&384 + cC
		goto s
	}
	le = m.G1
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(le+228576+aL+2))))
	cD = aL + 3
	cc = lf
	cE = by<<7&16256 + cC
	goto s
bx:
	ux = m.G1
	uy = m.G6
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	m.Env.PyErr_SetString(m, uz, ux+64509)
	a = m.M
	dy = 1
	dz = 0
	kQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kQ {
		c = b
		d = dz
		e = dy
		goto a
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kR
	if kR != 0 {
		c = b
		d = dz
		e = dy
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = b
	d = dz
	e = dy
	goto a
bC:
	cJ = d7
	ci = -132
bD:
	d9 = m.G1
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(d9+228432+ci+132))))
	ea = lk & 511
	eb = m.Env.PyBytes_FromStringAndSize(m, bx+cJ, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d9+850452+ci+1856))) = eb
	if eb != 0 {
		goto bE
	}
	cK = 1
	cL = 0
	ec = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ec {
		c = b
		d = cL
		e = cK
		goto a
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ed
	if ed != 0 {
		c = b
		d = cL
		e = cK
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = b
	d = cL
	e = cK
	goto a
bz:
	lj = m.G1
	*(*int32)(unsafe.Add(a, uint32(lj+850452+cf+356))) = ch
	d7 = cH + d3
	d8 = cI + 1
	if d8 != 342 {
		cH = d7
		cf = cf + 4
		cI = d8
		goto by
	}
	goto bC
bF:
	ef = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ef {
		goto t
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eg
	if eg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	cM = 356
bG:
	ab = 1
	ac = 0
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll+850452+cM)))
	ln = m.Env.PyObject_Hash(m, lm)
	a = m.M
	if ln == -1 {
		c = b
		d = ac
		e = ab
		goto a
	}
	eh = cM + 4
	if eh != 1856 {
		cM = eh
		goto bG
	}
	lo = m.G1
	ei = m.Env.PyFloat_FromDouble(m, float64(0.01))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[72]))) = ei
	if ei == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	lp = m.G1
	ej = m.Env.PyFloat_FromDouble(m, float64(0.999))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[73]))) = ej
	if ej == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	lq = m.G1
	ek = m.Env.PyLong_FromLongLong(m, int64(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[74]))) = ek
	if ek == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	lr = m.G1
	el = m.Env.PyLong_FromLongLong(m, int64(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[75]))) = el
	if el == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	ls = m.G1
	em = m.Env.PyLong_FromLongLong(m, int64(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[76]))) = em
	if em == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	lt = m.G1
	en = m.Env.PyLong_FromLongLong(m, int64(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[77]))) = en
	if en == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	lu = m.G1
	eo = m.Env.PyLong_FromLongLong(m, int64(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[78]))) = eo
	if eo == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	lv = m.G1
	ep = m.Env.PyLong_FromLongLong(m, int64(4294967295))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[79]))) = ep
	if ep == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	lw = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = lw
	eq = 1
	bz = m.Env.PyTuple_Pack(m, eq, b)
	a = m.M
	if bz == 0 {
		goto bH
	}
	er = m.G1
	es = Fn4442(m, 0, er+701088, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[80]))) = es
	et = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < et {
		cN = es
		goto bI
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eu
	if eu != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bJ:
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[80])))
	cN = ly
bI:
	if cN != 0 {
		ev = cN
		goto u
	}
bH:
	lz = m.Env.PyErr_Occurred(m)
	a = m.M
	if lz == 0 {
		goto bK
	}
	c = b
	d = eq
	e = 1
	goto a
bE:
	ee = ci + 4
	if ee != 0 {
		cJ = cJ + ea
		ci = ee
		goto bD
	}
	goto bF
u:
	ew = m.G1
	ex = 0
	ey = Fn4442(m, ev, ew+701176, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[81]))) = ey
	if ey == ex {
		goto bL
	}
	ez = m.G1
	eA = 0
	eB = Fn4442(m, eA, ez+701196, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[82]))) = eB
	if eB != 0 {
		goto bM
	}
bL:
	lC = m.Env.PyErr_Occurred(m)
	a = m.M
	if lC != 0 {
		goto c
	}
bM:
	lD = m.Env.PyErr_Occurred(m)
	a = m.M
	if lD != 0 {
		goto c
	}
	lE = m.Env.PyErr_Occurred(m)
	a = m.M
	if lE != 0 {
		goto c
	}
	lF = m.Env.PyErr_Occurred(m)
	a = m.M
	if lF != 0 {
		goto c
	}
	cO = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[80])))
	eC = Fn4442(m, lG, cO+701760, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[83]))) = eC
	if eC != 0 {
		goto bN
	}
	lH = m.Env.PyErr_Occurred(m)
	a = m.M
	if lH != 0 {
		goto c
	}
bN:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[84])))
	if lJ == 0 {
		goto bO
	}
	cP = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[65])))
	lL = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[85])))
	lM = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[86])))
	lN = m.Env.PyObject_SetAttr(m, lK, lL, lM)
	a = m.M
	if lN < 0 {
		goto c
	}
bO:
	cQ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cQ == 0 {
		goto c
	}
	lO = m.G1
	lP = m.Env.PyDict_GetItemString(m, cQ, lO+7546)
	a = m.M
	if lP != 0 {
		goto bP
	}
	eD = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[65])))
	lR = m.Env.PyDict_SetItemString(m, cQ, eD+7546, lQ)
	a = m.M
	if lR < 0 {
		goto c
	}
bP:
	lS = Fn4443(m)
	a = m.M
	if lS < 0 {
		goto c
	}
	lT = Fn4444(m)
	a = m.M
	if lT < 0 {
		goto c
	}
	lU = Fn4445(m)
	a = m.M
	if lU < 0 {
		goto c
	}
	lV = Fn4446(m)
	a = m.M
	if lV < 0 {
		goto c
	}
	lW = Fn4447(m)
	a = m.M
	if lW < 0 {
		goto c
	}
	lX = Fn4448(m)
	a = m.M
	if lX < 0 {
		goto c
	}
	lY = Fn4449(m)
	a = m.M
	if lY < 0 {
		goto c
	}
	lZ = Fn4450(m)
	a = m.M
	if lZ < 0 {
		goto c
	}
	l1 = Fn4451(m)
	a = m.M
	if l1 < 0 {
		goto c
	}
	l2 = Fn4452(m)
	a = m.M
	if l2 < 0 {
		goto c
	}
	l3 = Fn4453(m)
	a = m.M
	if l3 < 0 {
		goto c
	}
	l4 = Fn4454(m)
	a = m.M
	if l4 < 0 {
		goto c
	}
	l5 = Fn4455(m)
	a = m.M
	if l5 < 0 {
		goto c
	}
	l6 = Fn4456(m)
	a = m.M
	if l6 < 0 {
		goto c
	}
	l7 = Fn4457(m)
	a = m.M
	if l7 < 0 {
		goto c
	}
	l8 = Fn4458(m)
	a = m.M
	if l8 < 0 {
		goto c
	}
	l9 = Fn4459(m)
	a = m.M
	if l9 < 0 {
		goto c
	}
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[87])))
	eE = 0
	a4 = Fn4460(m, mb, eE, eE)
	a = m.M
	if a4 != 0 {
		goto bQ
	}
	r = b
	s = 10
d:
	c = r
	d = 1
	e = s
	goto a
bK:
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[80])))
	ev = lB
	goto u
c:
	kP = 1
	c = b
	d = kP
	e = kP
	goto a
bQ:
	eF = 0
	eG = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[66])))
	md = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[87])))
	me = m.Env.PyDict_SetItem(m, mc, md, a4)
	a = m.M
	if eF <= me {
		goto bR
	}
	j = a4
	k = 10
	l = eF
	n = 0
b:
	kE = 0
	J = j
	Q = k
	R = l
	S = kE
	T = kE
	U = n
h:
	kF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kF {
		goto v
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kG
	if kG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	if S == 0 {
		b0 = Q
		b1 = R
		b2 = T
		b3 = U
		goto l
	}
	w = Q
	x = R
	y = S
	z = T
	A = U
f:
	kH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kH {
		b0 = w
		b1 = x
		b2 = z
		b3 = A
		goto l
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kI
	if kI != 0 {
		b0 = w
		b1 = x
		b2 = z
		b3 = A
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	b0 = w
	b1 = x
	b2 = z
	b3 = A
l:
	if b2 == 0 {
		b4 = b0
		b5 = b1
		b6 = b3
		goto m
	}
	K = b0
	L = b1
	N = b2
	O = b3
i:
	kJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kJ {
		b4 = K
		b5 = L
		b6 = O
		goto m
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kK
	if kK != 0 {
		b4 = K
		b5 = L
		b6 = O
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	b4 = K
	b5 = L
	b6 = O
m:
	if b6 == 0 {
		b7 = b
		b8 = b4
		b9 = b5
		goto n
	}
	C = b4
	D = b5
	E = b6
g:
	kL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kL {
		b7 = b
		b8 = C
		b9 = D
		goto n
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kM
	if kM != 0 {
		b7 = b
		b8 = C
		b9 = D
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	b7 = b
	b8 = C
	b9 = D
n:
	if b9 == 0 {
		r = b7
		s = b8
		goto d
	}
	o = b7
	p = b8
	q = b9
e:
	kN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kN {
		r = o
		s = p
		goto d
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kO
	if kO != 0 {
		r = o
		s = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = o
	s = p
	goto d
w:
	r = b
	s = 32
	goto d
bR:
	eH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eH {
		goto x
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eI
	if eI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
x:
	cR = 0
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[88])))
	a5 = Fn4460(m, mg, cR, cR)
	a = m.M
	if a5 == 0 {
		r = b
		s = 11
		goto d
	}
	eJ = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[66])))
	mi = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[88])))
	mj = m.Env.PyDict_SetItem(m, mh, mi, a5)
	a = m.M
	if !(0 <= mj) {
		j = a5
		k = 11
		l = cR
		n = 0
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eK {
		goto y
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eL
	if eL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
y:
	cS = 0
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[89])))
	a6 = Fn4460(m, ml, cS, cS)
	a = m.M
	if a6 == 0 {
		r = b
		s = 12
		goto d
	}
	eM = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[66])))
	mn = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[89])))
	mo = m.Env.PyDict_SetItem(m, mm, mn, a6)
	a = m.M
	if !(0 <= mo) {
		j = a6
		k = 12
		l = cS
		n = 0
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eN {
		goto z
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eO
	if eO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
z:
	cT = 0
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[90])))
	a7 = Fn4460(m, mq, cT, cT)
	a = m.M
	if a7 == 0 {
		r = b
		s = 13
		goto d
	}
	eP = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[66])))
	ms = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[90])))
	mt = m.Env.PyDict_SetItem(m, mr, ms, a7)
	a = m.M
	if !(0 <= mt) {
		j = a7
		k = 13
		l = cT
		n = 0
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eQ {
		goto A
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eR
	if eR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
A:
	cU = 0
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[91])))
	a8 = Fn4460(m, mv, cU, cU)
	a = m.M
	if a8 == 0 {
		r = b
		s = 14
		goto d
	}
	eS = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[66])))
	mx = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[91])))
	my = m.Env.PyDict_SetItem(m, mw, mx, a8)
	a = m.M
	if !(0 <= my) {
		j = a8
		k = 14
		l = cU
		n = 0
		goto b
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eT {
		goto B
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eU
	if eU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
B:
	cV = 0
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[92])))
	a9 = Fn4460(m, mA, cV, cV)
	a = m.M
	if a9 == 0 {
		r = b
		s = 15
		goto d
	}
	eV = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[66])))
	mC = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[92])))
	mD = m.Env.PyDict_SetItem(m, mB, mC, a9)
	a = m.M
	if !(0 <= mD) {
		j = a9
		k = 15
		l = cV
		n = 0
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eW {
		goto C
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eX
	if eX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
C:
	cW = 0
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[93])))
	ba = Fn4460(m, mF, cW, cW)
	a = m.M
	if ba == 0 {
		r = b
		s = 16
		goto d
	}
	eY = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[66])))
	mH = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[93])))
	mI = m.Env.PyDict_SetItem(m, mG, mH, ba)
	a = m.M
	if !(0 <= mI) {
		j = ba
		k = 16
		l = cW
		n = 0
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eZ {
		goto D
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e0
	if e0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
D:
	cX = 0
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[94])))
	bb = Fn4460(m, mK, cX, cX)
	a = m.M
	if bb == 0 {
		r = b
		s = 17
		goto d
	}
	e1 = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[66])))
	mM = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[94])))
	mN = m.Env.PyDict_SetItem(m, mL, mM, bb)
	a = m.M
	if !(0 <= mN) {
		j = bb
		k = 17
		l = cX
		n = 0
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e2 {
		goto E
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e3
	if e3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
E:
	cY = 0
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[95])))
	bc = Fn4460(m, mP, cY, cY)
	a = m.M
	if bc == 0 {
		r = b
		s = 18
		goto d
	}
	e4 = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[66])))
	mR = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[95])))
	mS = m.Env.PyDict_SetItem(m, mQ, mR, bc)
	a = m.M
	if !(0 <= mS) {
		j = bc
		k = 18
		l = cY
		n = 0
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e5 {
		goto F
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e6
	if e6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
F:
	cZ = 0
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[96])))
	bd = Fn4460(m, mU, cZ, cZ)
	a = m.M
	if bd == 0 {
		r = b
		s = 19
		goto d
	}
	e7 = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[66])))
	mW = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[96])))
	mX = m.Env.PyDict_SetItem(m, mV, mW, bd)
	a = m.M
	if !(0 <= mX) {
		j = bd
		k = 19
		l = cZ
		n = 0
		goto b
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e8 {
		goto G
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e9
	if e9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
G:
	cj = m.G1
	uK = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = uK
	mY = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[100])))
	be = Fn4460(m, m0, b+48, 4)
	a = m.M
	if be == 0 {
		r = b
		s = 21
		goto d
	}
	c0 = m.G1
	uL = *(*int64)(unsafe.Add(a, uint32(c0)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = uL
	m1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = m1
	m2 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m2
	c1 = 0
bS:
	fa = *(*int32)(unsafe.Add(a, uint32(b+48+c1)))
	bf = Fn4461(m, be, fa)
	a = m.M
	if bf == 0 {
		goto H
	}
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[66])))
	m5 = m.Env.PyDict_SetItem(m, m4, fa, bf)
	a = m.M
	if m5 < 0 {
		goto H
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fb {
		goto I
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fc
	if fc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
I:
	fd = c1 + 4
	if fd != 16 {
		c1 = fd
		goto bS
	}
	fe = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fe {
		goto J
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ff
	if ff != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
J:
	c2 = 0
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[101])))
	bg = Fn4460(m, m7, c2, c2)
	a = m.M
	if bg != 0 {
		goto bT
	}
	r = b
	s = 23
	goto d
o:
	j = v
	k = dw
	l = dx
	n = 0
	goto b
j:
	kD = 0
	w = Y
	x = kD
	y = Z
	z = aa
	A = kD
	goto f
K:
	Y = kB
	Z = kC
	aa = 0
	goto j
L:
	J = kw
	Q = kx
	R = ky
	S = kz
	T = 0
	U = kA
	goto h
M:
	kw = ks
	kx = kt
	ky = ku
	kz = kv
	kA = 0
	goto L
H:
	ks = be
	kt = 21
	ku = 0
	kv = bf
	goto M
bT:
	fg = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[66])))
	m9 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[101])))
	na = m.Env.PyDict_SetItem(m, m8, m9, bg)
	a = m.M
	if !(0 <= na) {
		j = bg
		k = 23
		l = c2
		n = 0
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fh {
		goto N
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fi
	if fi != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
N:
	c3 = 0
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[102])))
	bh = Fn4460(m, nc, c3, c3)
	a = m.M
	if bh == 0 {
		r = b
		s = 24
		goto d
	}
	fj = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[66])))
	ne = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[102])))
	nf = m.Env.PyDict_SetItem(m, nd, ne, bh)
	a = m.M
	if !(0 <= nf) {
		j = bh
		k = 24
		l = c3
		n = 0
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fk {
		goto O
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fl
	if fl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
O:
	c4 = 0
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[103])))
	bi = Fn4460(m, nh, c4, c4)
	a = m.M
	if bi == 0 {
		r = b
		s = 25
		goto d
	}
	fm = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[66])))
	nj = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[102])))
	nk = m.Env.PyDict_SetItem(m, ni, nj, bi)
	a = m.M
	if !(0 <= nk) {
		j = bi
		k = 25
		l = c4
		n = 0
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fn {
		goto P
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fo
	if fo != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
P:
	c5 = 0
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[104])))
	bj = Fn4460(m, nm, c5, c5)
	a = m.M
	if bj == 0 {
		r = b
		s = 26
		goto d
	}
	fp = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[66])))
	no = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[102])))
	np = m.Env.PyDict_SetItem(m, nn, no, bj)
	a = m.M
	if !(0 <= np) {
		j = bj
		k = 26
		l = c5
		n = 0
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fq {
		goto Q
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fr
	if fr != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
Q:
	c6 = 0
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[105])))
	bk = Fn4460(m, nr, c6, c6)
	a = m.M
	if bk == 0 {
		r = b
		s = 27
		goto d
	}
	fs = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[66])))
	nt = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[102])))
	nu = m.Env.PyDict_SetItem(m, ns, nt, bk)
	a = m.M
	if !(0 <= nu) {
		j = bk
		k = 27
		l = c6
		n = 0
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ft {
		goto R
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fu
	if fu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
R:
	c7 = 0
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[106])))
	bl = Fn4460(m, nw, c7, c7)
	a = m.M
	if bl == 0 {
		r = b
		s = 28
		goto d
	}
	fv = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[66])))
	ny = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[106])))
	nz = m.Env.PyDict_SetItem(m, nx, ny, bl)
	a = m.M
	if !(0 <= nz) {
		j = bl
		k = 28
		l = c7
		n = 0
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fw {
		goto S
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fx
	if fx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
S:
	c8 = 0
	nA = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[107])))
	bm = Fn4460(m, nB, c8, c8)
	a = m.M
	if bm == 0 {
		r = b
		s = 29
		goto d
	}
	fy = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[66])))
	nD = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[107])))
	nE = m.Env.PyDict_SetItem(m, nC, nD, bm)
	a = m.M
	if !(0 <= nE) {
		j = bm
		k = 29
		l = c8
		n = 0
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fz {
		goto T
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fA
	if fA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
T:
	c9 = 0
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[108])))
	bn = Fn4460(m, nG, c9, c9)
	a = m.M
	if bn == 0 {
		r = b
		s = 30
		goto d
	}
	fB = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[66])))
	nI = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[109])))
	nJ = m.Env.PyDict_SetItem(m, nH, nI, bn)
	a = m.M
	if !(0 <= nJ) {
		j = bn
		k = 30
		l = c9
		n = 0
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fC {
		goto U
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fD
	if fD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
U:
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[93])))
	ah = Fn4462(m, nL)
	a = m.M
	if ah == 0 {
		goto w
	}
	nM = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[110])))
	nN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(nN)+72))
	if fF == 0 {
		goto bU
	}
	nO = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, ah, fE)
	a = m.M
	bo = nO
bV:
	if bo != 0 {
		goto bW
	}
	fG = 0
	K = 32
	L = fG
	N = ah
	O = fG
	goto i
bU:
	nP = m.Env.PyObject_GetAttr(m, ah, fE)
	a = m.M
	bo = nP
	goto bV
bW:
	fH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fH {
		goto V
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fI
	if fI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fJ
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nR
	bp = Fn4463(m, bo, b+52, -2147483647, fJ)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fK {
		goto W
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fL
	if fL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
W:
	if bp == 0 {
		goto w
	}
	fM = 0
	fN = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[66])))
	nT = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[112])))
	nU = m.Env.PyDict_SetItem(m, nS, nT, bp)
	a = m.M
	if !(fM <= nU) {
		j = bp
		k = 32
		l = fM
		n = 0
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fO {
		goto X
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fP
	if fP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
X:
	bA = m.G1
	fQ = 0
	nV = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[113])))
	nW = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[114])))
	nX = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[66])))
	nY = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[115])))
	ai = Fn4464(m, bA+700720, fQ, nV, fQ, nW, nX, nY)
	a = m.M
	if ai == 0 {
		r = b
		s = 35
		goto d
	}
	nZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	n0 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(ai)+64)) = da
	fR = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fR {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fR + 1
bX:
	fS = 0
	fT = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[66])))
	n2 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[113])))
	n3 = m.Env.PyDict_SetItem(m, n1, n2, ai)
	a = m.M
	if !(fS <= n3) {
		j = ai
		k = 35
		l = fS
		n = 0
		goto b
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fU {
		goto Y
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fV
	if fV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Y:
	db = 0
	dc = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[69])))
	fW = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[117])))
	n5 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[114])))
	v = Fn4465(m, db, n4, fW, fW, n5, db)
	a = m.M
	if v == 0 {
		r = b
		s = 40
		goto d
	}
	fX = 41
	bB = m.G1
	dd = 0
	n6 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[118])))
	n7 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[114])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[66])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[119])))
	aj = Fn4464(m, bB+700736, dd, n6, dd, n7, n8, n9)
	a = m.M
	if aj == dd {
		dw = fX
		dx = db
		goto o
	}
	oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	ob = *(*int32)(unsafe.Add(a, uint32(v)+4))
	oc = m.G9
	od = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[120])))
	if ob != oc {
		goto bY
	}
	oe = m.Env.PyDict_SetItem(m, v, fY, aj)
	a = m.M
	fZ = oe
bZ:
	f0 = 0
	if fZ < f0 {
		j = v
		k = fX
		l = f0
		n = aj
		goto b
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f1 {
		goto Z
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f2
	if f2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Z:
	ck = 0
	f3 = 44
	bC = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[121])))
	oh = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[114])))
	oi = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[66])))
	oj = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[122])))
	ad = Fn4464(m, bC+700752, ck, og, ck, oh, oi, oj)
	a = m.M
	if ad == ck {
		dw = f3
		dx = ck
		goto o
	}
	ok = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	ol = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = de
	f4 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < f4 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = f4 + 1
b0:
	om = *(*int32)(unsafe.Add(a, uint32(v)+4))
	on = m.G9
	oo = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[124])))
	if om != on {
		goto b1
	}
	op = m.Env.PyDict_SetItem(m, v, f5, ad)
	a = m.M
	f6 = op
b2:
	f7 = 0
	if f6 < f7 {
		j = v
		k = f3
		l = f7
		n = ad
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f8 {
		goto aa
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f9
	if f9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aa:
	cl = 0
	ga = 60
	bD = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[125])))
	os = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[114])))
	ot = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[66])))
	ou = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[126])))
	ak = Fn4464(m, bD+700768, cl, or, cl, os, ot, ou)
	a = m.M
	if ak == cl {
		dw = ga
		dx = cl
		goto o
	}
	ov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ox = m.G9
	oy = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[127])))
	if ow != ox {
		goto b3
	}
	oz = m.Env.PyDict_SetItem(m, v, gb, ak)
	a = m.M
	gc = oz
b4:
	gd = 0
	if gc < gd {
		j = v
		k = ga
		l = gd
		n = ak
		goto b
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ge {
		goto ab
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gf
	if gf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ab:
	gg = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[69])))
	oC = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[117])))
	gh = 40
	oD = m.G8
	aM = Fn4466(m, oD, oC, oB, v)
	a = m.M
	if aM != 0 {
		goto b5
	}
	gi = 0
	j = v
	k = gh
	l = gi
	n = gi
	goto b
bY:
	of = m.Env.PyObject_SetItem(m, v, fY, aj)
	a = m.M
	fZ = of
	goto bZ
b1:
	oq = m.Env.PyObject_SetItem(m, v, f5, ad)
	a = m.M
	f6 = oq
	goto b2
b3:
	oA = m.Env.PyObject_SetItem(m, v, gb, ak)
	a = m.M
	gc = oA
	goto b4
b5:
	oE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	gj = 0
	gk = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[66])))
	oG = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[117])))
	oH = m.Env.PyDict_SetItem(m, oF, oG, aM)
	a = m.M
	if oH < gj {
		j = v
		k = gh
		l = gj
		n = aM
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gl {
		goto ac
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gm
	if gm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ac:
	gn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gn {
		goto ad
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gp
	if gp != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[87])))
	al = Fn4462(m, oJ)
	a = m.M
	if al == 0 {
		r = b
		s = 64
		goto d
	}
	oK = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[128])))
	oL = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(oL)+72))
	if gr == 0 {
		goto b6
	}
	oM = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, al, gq)
	a = m.M
	aN = oM
b7:
	if aN != 0 {
		goto b8
	}
	gs = 0
	j = al
	k = 64
	l = gs
	n = gs
	goto b
b6:
	oN = m.Env.PyObject_GetAttr(m, al, gq)
	a = m.M
	aN = oN
	goto b7
b8:
	gt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gt {
		goto ae
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gu
	if gu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	F = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if F == 0 {
		C = 64
		D = 0
		E = aN
		goto g
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gv {
		goto af
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gw
	if gw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
af:
	gx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gx {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gx + 1
b9:
	cm = 64
	t = Fn4467(m, F)
	a = m.M
	if t == 0 {
		j = F
		k = cm
		l = 0
		n = F
		goto b
	}
	gy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gy {
		goto ag
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gz
	if gz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ag:
	B = Fn4468(m, t)
	a = m.M
	if B == 0 {
		ks = F
		kt = cm
		ku = 0
		kv = t
		goto M
	}
	df = 0
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[129])))
	oO = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[114])))
	h = Fn4465(m, B, t, gB, gB, oO, df)
	a = m.M
	if h == df {
		kw = F
		kx = cm
		ky = df
		kz = t
		kA = B
		goto L
	}
	if t == F {
		goto ca
	}
	gC = 0
	oP = m.G1
	oQ = m.Env.PyDict_SetItemString(m, h, oP+76538, F)
	a = m.M
	if oQ < gC {
		J = F
		Q = cm
		R = gC
		S = t
		T = h
		U = B
		goto h
	}
ca:
	gD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gD {
		goto ah
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gE
	if gE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ah:
	gF = 0
	H = m.Env.PyList_New(m, gF)
	a = m.M
	if H == 0 {
		w = 64
		x = gF
		y = t
		z = h
		A = B
		goto f
	}
	cn = 0
	gG = 65
	bE = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[130])))
	oS = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[114])))
	oT = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[66])))
	oU = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[131])))
	ae = Fn4464(m, bE+700784, cn, oR, cn, oS, oT, oU)
	a = m.M
	if ae == cn {
		J = H
		Q = gG
		R = cn
		S = t
		T = h
		U = B
		goto h
	}
	oV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	oW = m.Env.PyList_Append(m, H, ae)
	a = m.M
	oX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	oY = m.G9
	oZ = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[120])))
	if oX != oY {
		goto cb
	}
	o0 = m.Env.PyDict_SetItem(m, h, gH, ae)
	a = m.M
	gI = o0
cc:
	if 0 <= gI {
		goto cd
	}
	J = H
	Q = gG
	R = ae
	S = t
	T = h
	U = B
	goto h
cb:
	o1 = m.Env.PyObject_SetItem(m, h, gH, ae)
	a = m.M
	gI = o1
	goto cc
cd:
	gJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gJ {
		goto ai
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gK
	if gK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ai:
	co = 0
	gL = 70
	bF = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[132])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[114])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[66])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[133])))
	am = Fn4464(m, bF+700800, co, o2, co, o3, o4, o5)
	a = m.M
	if am == co {
		J = H
		Q = gL
		R = co
		S = t
		T = h
		U = B
		goto h
	}
	o6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	o7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o8 = m.G9
	o9 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[134])))
	if o7 != o8 {
		goto ce
	}
	pa = m.Env.PyDict_SetItem(m, h, gM, am)
	a = m.M
	gN = pa
cf:
	if 0 <= gN {
		goto cg
	}
	J = H
	Q = gL
	R = am
	S = t
	T = h
	U = B
	goto h
ce:
	pb = m.Env.PyObject_SetItem(m, h, gM, am)
	a = m.M
	gN = pb
	goto cf
cg:
	gO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gO {
		goto aj
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gP
	if gP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aj:
	cp = 0
	gQ = 74
	bG = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[135])))
	pd = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[114])))
	pe = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[66])))
	pf = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[136])))
	an = Fn4464(m, bG+700816, cp, pc, cp, pd, pe, pf)
	a = m.M
	if an == cp {
		J = H
		Q = gQ
		R = cp
		S = t
		T = h
		U = B
		goto h
	}
	pg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	ph = *(*int32)(unsafe.Add(a, uint32(h)+4))
	pi = m.G9
	pj = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[137])))
	if ph != pi {
		goto ch
	}
	pk = m.Env.PyDict_SetItem(m, h, gR, an)
	a = m.M
	gS = pk
ci:
	if 0 <= gS {
		goto cj
	}
	J = H
	Q = gQ
	R = an
	S = t
	T = h
	U = B
	goto h
ch:
	pl = m.Env.PyObject_SetItem(m, h, gR, an)
	a = m.M
	gS = pl
	goto ci
cj:
	gT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gT {
		goto ak
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gU
	if gU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ak:
	cq = 0
	gV = 77
	bH = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[138])))
	pn = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[114])))
	po = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[66])))
	pp = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[139])))
	ao = Fn4464(m, bH+700832, cq, pm, cq, pn, po, pp)
	a = m.M
	if ao == cq {
		J = H
		Q = gV
		R = cq
		S = t
		T = h
		U = B
		goto h
	}
	pq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	pr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ps = m.G9
	pt = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[140])))
	if pr != ps {
		goto ck
	}
	pu = m.Env.PyDict_SetItem(m, h, gW, ao)
	a = m.M
	gX = pu
cl:
	if 0 <= gX {
		goto cm
	}
	J = H
	Q = gV
	R = ao
	S = t
	T = h
	U = B
	goto h
ck:
	pv = m.Env.PyObject_SetItem(m, h, gW, ao)
	a = m.M
	gX = pv
	goto cl
cm:
	gY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gY {
		goto al
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gZ
	if gZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
al:
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[129])))
	ap = Fn4466(m, B, px, t, h)
	a = m.M
	if ap == 0 {
		J = H
		Q = 64
		R = 0
		S = t
		T = h
		U = B
		goto h
	}
	py = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	Fn4469(m, H, ap)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g0 {
		goto am
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g1
	if g1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
am:
	g2 = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[66])))
	pA = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[129])))
	pB = m.Env.PyDict_SetItem(m, pz, pA, ap)
	a = m.M
	if !(0 <= pB) {
		w = 64
		x = ap
		y = t
		z = h
		A = B
		goto f
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g3 {
		goto an
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g4
	if g4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
an:
	g5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g5 {
		goto ao
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g6
	if g6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	g7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g7 {
		goto ap
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g8
	if g8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	g9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g9 {
		goto aq
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ha
	if ha != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	aq = 1
	dg = 0
	bI = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[141])))
	pD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[114])))
	pE = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[66])))
	pF = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[142])))
	aO = Fn4464(m, bI+700848, dg, pC, dg, pD, pE, pF)
	a = m.M
	if aO == 0 {
		c = b
		d = aq
		e = 87
		goto a
	}
	pG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	hb = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[66])))
	pI = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[141])))
	pJ = m.Env.PyDict_SetItem(m, pH, pI, aO)
	a = m.M
	if !(0 <= pJ) {
		Y = 87
		Z = aO
		aa = dg
		goto j
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hc {
		goto ar
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hd
	if hd != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ar:
	dh = 0
	di = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[69])))
	he = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[143])))
	pL = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[114])))
	V = Fn4465(m, dh, pK, he, he, pL, dh)
	a = m.M
	if V == 0 {
		c = b
		d = aq
		e = 97
		goto a
	}
	hf = 98
	bJ = m.G1
	dj = 0
	pM = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[144])))
	pN = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[114])))
	pO = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[66])))
	pP = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[145])))
	ar = Fn4464(m, bJ+700864, dj, pM, dj, pN, pO, pP)
	a = m.M
	if ar == dj {
		Y = hf
		Z = V
		aa = dh
		goto j
	}
	pQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	pR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pS = m.G9
	pT = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[120])))
	if pR != pS {
		goto cn
	}
	pU = m.Env.PyDict_SetItem(m, V, hg, ar)
	a = m.M
	hh = pU
co:
	hi = 0
	if hi <= hh {
		goto cp
	}
	w = hf
	x = 0
	y = V
	z = hi
	A = ar
	goto f
cn:
	pV = m.Env.PyObject_SetItem(m, V, hg, ar)
	a = m.M
	hh = pV
	goto co
cp:
	hj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hj {
		goto as
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hk
	if hk != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
as:
	hl = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[69])))
	pX = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[143])))
	hm = 97
	pY = m.G8
	aP = Fn4466(m, pY, pX, pW, V)
	a = m.M
	if aP == 0 {
		kB = hm
		kC = V
		goto K
	}
	pZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	hn = 0
	ho = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[66])))
	p1 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[143])))
	p2 = m.Env.PyDict_SetItem(m, p0, p1, aP)
	a = m.M
	if !(hn <= p2) {
		w = hm
		x = 0
		y = V
		z = hn
		A = aP
		goto f
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hp {
		goto at
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hq
	if hq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
at:
	hr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hr {
		goto au
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hs
	if hs != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
au:
	dk = 0
	dl = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[69])))
	ht = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[146])))
	p4 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[114])))
	f = Fn4465(m, dk, p3, ht, ht, p4, dk)
	a = m.M
	if f == 0 {
		c = b
		d = aq
		e = 103
		goto a
	}
	hu = 104
	bK = m.G1
	dm = 0
	p5 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[147])))
	p6 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[114])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[66])))
	p8 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[148])))
	as = Fn4464(m, bK+700880, dm, p5, dm, p6, p7, p8)
	a = m.M
	if as == dm {
		Y = hu
		Z = f
		aa = dk
		goto j
	}
	p9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	qa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qb = m.G9
	qc = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[120])))
	if qa != qb {
		goto cq
	}
	qd = m.Env.PyDict_SetItem(m, f, hv, as)
	a = m.M
	hw = qd
cr:
	hx = 0
	if hx <= hw {
		goto cs
	}
	w = hu
	x = 0
	y = f
	z = hx
	A = as
	goto f
cq:
	qe = m.Env.PyObject_SetItem(m, f, hv, as)
	a = m.M
	hw = qe
	goto cr
cs:
	hy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hy {
		goto av
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hz
	if hz != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
av:
	hA = 111
	cr = 0
	bL = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[149])))
	qg = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[114])))
	qh = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[66])))
	qi = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[150])))
	at = Fn4464(m, bL+700896, cr, qf, cr, qg, qh, qi)
	a = m.M
	if at == cr {
		Y = hA
		Z = f
		aa = cr
		goto j
	}
	qj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	qk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ql = m.G9
	qm = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[151])))
	if qk != ql {
		goto ct
	}
	qn = m.Env.PyDict_SetItem(m, f, hB, at)
	a = m.M
	hC = qn
cu:
	hD = 0
	if hD <= hC {
		goto cv
	}
	w = hA
	x = 0
	y = f
	z = hD
	A = at
	goto f
ct:
	qo = m.Env.PyObject_SetItem(m, f, hB, at)
	a = m.M
	hC = qo
	goto cu
cv:
	hE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hE {
		goto aw
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hF
	if hF != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aw:
	hG = 135
	dn = 0
	bM = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[152])))
	qq = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[114])))
	qr = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[66])))
	qs = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[153])))
	au = Fn4464(m, bM+700912, 8, qp, dn, qq, qr, qs)
	a = m.M
	if au == dn {
		Y = hG
		Z = f
		aa = dn
		goto j
	}
	qt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	qu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qv = m.G9
	qw = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[154])))
	if qu != qv {
		goto cw
	}
	qx = m.Env.PyDict_SetItem(m, f, hH, au)
	a = m.M
	hI = qx
cx:
	hJ = 0
	if hJ <= hI {
		goto cy
	}
	w = hG
	x = 0
	y = f
	z = hJ
	A = au
	goto f
cw:
	qy = m.Env.PyObject_SetItem(m, f, hH, au)
	a = m.M
	hI = qy
	goto cx
cy:
	hK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hK {
		goto ax
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hL
	if hL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ax:
	hM = 191
	do = 0
	bN = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[155])))
	qA = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[114])))
	qB = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[66])))
	qC = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[156])))
	av = Fn4464(m, bN+700928, 8, qz, do, qA, qB, qC)
	a = m.M
	if av == do {
		Y = hM
		Z = f
		aa = do
		goto j
	}
	qD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	qE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qF = m.G9
	qG = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[157])))
	if qE != qF {
		goto cz
	}
	qH = m.Env.PyDict_SetItem(m, f, hN, av)
	a = m.M
	hO = qH
cA:
	hP = 0
	if hP <= hO {
		goto cB
	}
	w = hM
	x = 0
	y = f
	z = hP
	A = av
	goto f
cz:
	qI = m.Env.PyObject_SetItem(m, f, hN, av)
	a = m.M
	hO = qI
	goto cA
cB:
	hQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hQ {
		goto ay
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hR
	if hR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ay:
	hS = 226
	dp = 0
	bO = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[158])))
	qK = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[114])))
	qL = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[66])))
	qM = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[159])))
	aw = Fn4464(m, bO+700944, 8, qJ, dp, qK, qL, qM)
	a = m.M
	if aw == dp {
		Y = hS
		Z = f
		aa = dp
		goto j
	}
	qN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	qO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qP = m.G9
	qQ = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[160])))
	if qO != qP {
		goto cC
	}
	qR = m.Env.PyDict_SetItem(m, f, hT, aw)
	a = m.M
	hU = qR
cD:
	hV = 0
	if hV <= hU {
		goto cE
	}
	w = hS
	x = 0
	y = f
	z = hV
	A = aw
	goto f
cC:
	qS = m.Env.PyObject_SetItem(m, f, hT, aw)
	a = m.M
	hU = qS
	goto cD
cE:
	hW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hW {
		goto az
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hX
	if hX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
az:
	hY = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[69])))
	qU = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[146])))
	hZ = 103
	qV = m.G8
	aQ = Fn4466(m, qV, qU, qT, f)
	a = m.M
	if aQ == 0 {
		kB = hZ
		kC = f
		goto K
	}
	qW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	h0 = 0
	h1 = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[66])))
	qY = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[146])))
	qZ = m.Env.PyDict_SetItem(m, qX, qY, aQ)
	a = m.M
	if !(h0 <= qZ) {
		w = hZ
		x = 0
		y = f
		z = h0
		A = aQ
		goto f
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < h2 {
		goto aA
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h3
	if h3 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aA:
	h4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < h4 {
		goto aB
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = h5
	if h5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	q0 = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[88])))
	ax = Fn4462(m, q1)
	a = m.M
	if ax == 0 {
		c = b
		d = aq
		e = 240
		goto a
	}
	q2 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[161])))
	q3 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(q3)+72))
	if h7 == 0 {
		goto cF
	}
	q4 = m.T0[h7].(func(*base.Module, int32, int32) int32)(m, ax, h6)
	a = m.M
	bq = q4
cG:
	if bq != 0 {
		goto cH
	}
	h8 = 0
	K = 240
	L = h8
	N = ax
	O = h8
	goto i
cF:
	q5 = m.Env.PyObject_GetAttr(m, ax, h6)
	a = m.M
	bq = q5
	goto cG
cH:
	h9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < h9 {
		goto aC
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ia
	if ia != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aC:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ib
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q7
	br = Fn4463(m, bq, b+52, -2147483647, ib)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ic {
		goto aD
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = id
	if id != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aD:
	if br == 0 {
		c = b
		d = aq
		e = 240
		goto a
	}
	ie = 0
	ig = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[66])))
	q9 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[163])))
	ra = m.Env.PyDict_SetItem(m, q8, q9, br)
	a = m.M
	if !(ie <= ra) {
		Y = 240
		Z = br
		aa = ie
		goto j
	}
	ih = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ih {
		goto aE
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ii
	if ii != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aE:
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[90])))
	ay = Fn4462(m, rc)
	a = m.M
	if ay == 0 {
		c = b
		d = aq
		e = 241
		goto a
	}
	rd = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[164])))
	re = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(re)+72))
	if ik == 0 {
		goto cI
	}
	rf = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, ay, ij)
	a = m.M
	bs = rf
cJ:
	if bs != 0 {
		goto cK
	}
	C = 241
	D = 0
	E = ay
	goto g
cI:
	rg = m.Env.PyObject_GetAttr(m, ay, ij)
	a = m.M
	bs = rg
	goto cJ
cK:
	il = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < il {
		goto aF
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = im
	if im != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aF:
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = in
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ri
	bt = Fn4463(m, bs, b+52, -2147483647, in)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < io {
		goto aG
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ip
	if ip != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aG:
	if bt == 0 {
		c = b
		d = aq
		e = 241
		goto a
	}
	iq = 0
	ir = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[66])))
	rk = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[165])))
	rl = m.Env.PyDict_SetItem(m, rj, rk, bt)
	a = m.M
	if !(iq <= rl) {
		Y = 241
		Z = bt
		aa = iq
		goto j
	}
	is = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < is {
		goto aH
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = it
	if it != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aH:
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu == 0 {
		c = b
		d = aq
		e = 242
		goto a
	}
	bP = 0
	iu = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[66])))
	rn = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[166])))
	ro = m.Env.PyDict_SetItem(m, rm, rn, bu)
	a = m.M
	if !(bP <= ro) {
		iv = 0
		w = 242
		x = iv
		y = bu
		z = iv
		A = bP
		goto f
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iw {
		goto aI
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ix
	if ix != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aI:
	rp = m.G15
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rq
	W = 1
	G = m.Env.PyTuple_FromArray(m, b+48, W)
	a = m.M
	if G == 0 {
		c = b
		d = W
		e = 245
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iy {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = iy + 1
cL:
	cs = 245
	P = Fn4467(m, G)
	a = m.M
	if P == 0 {
		w = cs
		x = 0
		y = G
		z = G
		A = bP
		goto f
	}
	iz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iz {
		goto aJ
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iA
	if iA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aJ:
	X = Fn4468(m, P)
	a = m.M
	if X == 0 {
		w = cs
		x = P
		y = G
		z = 0
		A = bP
		goto f
	}
	dq = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[167])))
	rr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[114])))
	rs = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[168])))
	af = Fn4465(m, X, P, iB, iB, rr, rs)
	a = m.M
	if af == 0 {
		w = cs
		x = P
		y = G
		z = X
		A = bP
		goto f
	}
	if P == G {
		goto cM
	}
	rt = m.G1
	ru = m.Env.PyDict_SetItemString(m, af, rt+76538, G)
	a = m.M
	if !(0 <= ru) {
		w = cs
		x = P
		y = G
		z = X
		A = af
		goto f
	}
cM:
	iC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iC {
		goto aK
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iD
	if iD != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aK:
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[167])))
	aR = Fn4466(m, X, rw, P, af)
	a = m.M
	if aR == 0 {
		K = 245
		L = P
		N = X
		O = af
		goto i
	}
	rx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	iE = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[66])))
	rz = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[167])))
	rA = m.Env.PyDict_SetItem(m, ry, rz, aR)
	a = m.M
	if !(0 <= rA) {
		w = 245
		x = P
		y = aR
		z = X
		A = af
		goto f
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iF {
		goto aL
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iG
	if iG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aL:
	iH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iH {
		goto aM
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iI
	if iI != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aM:
	iJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iJ {
		goto aN
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iK
	if iK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	iL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iL {
		goto aO
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iM
	if iM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aO:
	bQ = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[169])))
	rC = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[114])))
	rD = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[66])))
	rE = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[170])))
	aS = Fn4464(m, bQ+700960, 8, rB, 0, rC, rD, rE)
	a = m.M
	if aS == 0 {
		c = b
		d = W
		e = 249
		goto a
	}
	rF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	iN = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[66])))
	rH = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[169])))
	rI = m.Env.PyDict_SetItem(m, rG, rH, aS)
	a = m.M
	if !(0 <= rI) {
		o = b
		p = 249
		q = aS
		goto e
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iO {
		goto aP
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iP
	if iP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aP:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		c = b
		d = W
		e = 269
		goto a
	}
	bR = 269
	rJ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[171])))
	rL = m.G20
	rM = m.Env.PyDict_SetItem(m, u, rK, rL)
	a = m.M
	if rM < 0 {
		o = b
		p = bR
		q = u
		goto e
	}
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[172])))
	rP = m.G34
	rQ = m.Env.PyDict_SetItem(m, u, rO, rP)
	a = m.M
	if rQ < 0 {
		o = b
		p = bR
		q = u
		goto e
	}
	rR = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[173])))
	rT = m.G33
	rU = m.Env.PyDict_SetItem(m, u, rS, rT)
	a = m.M
	if rU < 0 {
		o = b
		p = bR
		q = u
		goto e
	}
	rV = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[174])))
	rX = m.G43
	rY = m.Env.PyDict_SetItem(m, u, rW, rX)
	a = m.M
	if rY < 0 {
		o = b
		p = bR
		q = u
		goto e
	}
	rZ = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[175])))
	bv = Fn4462(m, r0)
	a = m.M
	if bv == 0 {
		o = b
		p = bR
		q = u
		goto e
	}
	dr = 0
	r1 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[176])))
	r3 = m.Env.PyDict_SetItem(m, u, r2, bv)
	a = m.M
	if !(dr <= r3) {
		K = 269
		L = u
		N = bv
		O = dr
		goto i
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iQ {
		goto aQ
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iR
	if iR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aQ:
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[106])))
	az = Fn4462(m, r5)
	a = m.M
	if az == 0 {
		o = b
		p = 270
		q = u
		goto e
	}
	r6 = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[177])))
	r7 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(r7)+72))
	if iT == 0 {
		goto cN
	}
	r8 = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, az, iS)
	a = m.M
	aT = r8
cO:
	if aT != 0 {
		goto cP
	}
	K = 270
	L = u
	N = az
	O = dr
	goto i
cN:
	r9 = m.Env.PyObject_GetAttr(m, az, iS)
	a = m.M
	aT = r9
	goto cO
cP:
	iU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iU {
		goto aR
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iV
	if iV != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aR:
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[178])))
	sc = m.Env.PyDict_SetItem(m, u, sb, aT)
	a = m.M
	if !(0 <= sc) {
		C = 269
		D = u
		E = aT
		goto g
	}
	iW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iW {
		goto aS
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iX
	if iX != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aS:
	iY = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[66])))
	se = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[179])))
	sf = m.Env.PyDict_SetItem(m, sd, se, u)
	a = m.M
	if !(0 <= sf) {
		o = b
		p = 268
		q = u
		goto e
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iZ {
		goto aT
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = i0
	if i0 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aT:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		c = b
		d = W
		e = 273
		goto a
	}
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[102])))
	aA = Fn4462(m, sh)
	a = m.M
	if aA == 0 {
		o = b
		p = 273
		q = i
		goto e
	}
	si = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[180])))
	sj = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(sj)+72))
	if i2 == 0 {
		goto cQ
	}
	sk = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, aA, i1)
	a = m.M
	aU = sk
cR:
	if aU != 0 {
		goto cS
	}
	C = 273
	D = i
	E = aA
	goto g
cQ:
	sl = m.Env.PyObject_GetAttr(m, aA, i1)
	a = m.M
	aU = sl
	goto cR
cS:
	i3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i3 {
		goto aU
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i4
	if i4 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aU:
	ds = 0
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[181])))
	so = m.Env.PyDict_SetItem(m, i, sn, aU)
	a = m.M
	if !(ds <= so) {
		K = 273
		L = i
		N = aU
		O = ds
		goto i
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < i5 {
		goto aV
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = i6
	if i6 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aV:
	sp = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[102])))
	aB = Fn4462(m, sq)
	a = m.M
	if aB == 0 {
		o = b
		p = 273
		q = i
		goto e
	}
	sr = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[182])))
	ss = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(ss)+72))
	if i8 == 0 {
		goto cT
	}
	st = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, aB, i7)
	a = m.M
	aV = st
cU:
	if aV != 0 {
		goto cV
	}
	K = 273
	L = i
	N = aB
	O = ds
	goto i
cT:
	su = m.Env.PyObject_GetAttr(m, aB, i7)
	a = m.M
	aV = su
	goto cU
cV:
	i9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < i9 {
		goto aW
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ja
	if ja != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aW:
	sv = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[183])))
	sx = m.Env.PyDict_SetItem(m, i, sw, aV)
	a = m.M
	if !(0 <= sx) {
		C = 273
		D = i
		E = aV
		goto g
	}
	jb = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jb {
		goto aX
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jc
	if jc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aX:
	sy = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[102])))
	aC = Fn4462(m, sz)
	a = m.M
	if aC == 0 {
		o = b
		p = 273
		q = i
		goto e
	}
	sA = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[184])))
	sB = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	je = *(*int32)(unsafe.Add(a, uint32(sB)+72))
	if je == 0 {
		goto cW
	}
	sC = m.T0[je].(func(*base.Module, int32, int32) int32)(m, aC, jd)
	a = m.M
	aW = sC
cX:
	if aW != 0 {
		goto cY
	}
	C = 273
	D = i
	E = aC
	goto g
cW:
	sD = m.Env.PyObject_GetAttr(m, aC, jd)
	a = m.M
	aW = sD
	goto cX
cY:
	jf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jf {
		goto aY
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jg
	if jg != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aY:
	dt = 0
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[185])))
	sG = m.Env.PyDict_SetItem(m, i, sF, aW)
	a = m.M
	if !(dt <= sG) {
		K = 273
		L = i
		N = aW
		O = dt
		goto i
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jh {
		goto aZ
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ji
	if ji != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aZ:
	sH = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[102])))
	aD = Fn4462(m, sI)
	a = m.M
	if aD == 0 {
		o = b
		p = 274
		q = i
		goto e
	}
	sJ = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[186])))
	sK = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(sK)+72))
	if jk == 0 {
		goto cZ
	}
	sL = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, aD, jj)
	a = m.M
	aX = sL
c0:
	if aX != 0 {
		goto c1
	}
	K = 274
	L = i
	N = aD
	O = dt
	goto i
cZ:
	sM = m.Env.PyObject_GetAttr(m, aD, jj)
	a = m.M
	aX = sM
	goto c0
c1:
	jl = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jl {
		goto a0
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jm
	if jm != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a0:
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[187])))
	sP = m.Env.PyDict_SetItem(m, i, sO, aX)
	a = m.M
	if !(0 <= sP) {
		C = 273
		D = i
		E = aX
		goto g
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jn {
		goto a1
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jo
	if jo != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a1:
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[102])))
	aE = Fn4462(m, sR)
	a = m.M
	if aE == 0 {
		o = b
		p = 274
		q = i
		goto e
	}
	sS = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[188])))
	sT = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(sT)+72))
	if jq == 0 {
		goto c2
	}
	sU = m.T0[jq].(func(*base.Module, int32, int32) int32)(m, aE, jp)
	a = m.M
	aY = sU
c3:
	if aY != 0 {
		goto c4
	}
	C = 274
	D = i
	E = aE
	goto g
c2:
	sV = m.Env.PyObject_GetAttr(m, aE, jp)
	a = m.M
	aY = sV
	goto c3
c4:
	jr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jr {
		goto a2
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = js
	if js != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a2:
	du = 0
	sW = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[189])))
	sY = m.Env.PyDict_SetItem(m, i, sX, aY)
	a = m.M
	if !(du <= sY) {
		K = 273
		L = i
		N = aY
		O = du
		goto i
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jt {
		goto a3
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ju
	if ju != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a3:
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[102])))
	aF = Fn4462(m, s0)
	a = m.M
	if aF == 0 {
		o = b
		p = 274
		q = i
		goto e
	}
	s1 = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[190])))
	s2 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(s2)+72))
	if jw == 0 {
		goto c5
	}
	s3 = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, aF, jv)
	a = m.M
	aZ = s3
c6:
	if aZ != 0 {
		goto c7
	}
	K = 274
	L = i
	N = aF
	O = du
	goto i
c5:
	s4 = m.Env.PyObject_GetAttr(m, aF, jv)
	a = m.M
	aZ = s4
	goto c6
c7:
	jx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jx {
		goto a4
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jy
	if jy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a4:
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[191])))
	s7 = m.Env.PyDict_SetItem(m, i, s6, aZ)
	a = m.M
	if !(0 <= s7) {
		C = 273
		D = i
		E = aZ
		goto g
	}
	jz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jz {
		goto a5
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jA
	if jA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a5:
	jB = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[66])))
	s9 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[192])))
	ta = m.Env.PyDict_SetItem(m, s8, s9, i)
	a = m.M
	if !(0 <= ta) {
		o = b
		p = 272
		q = i
		goto e
	}
	jC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jC {
		goto a6
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jD
	if jD != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a6:
	jE = 0
	dv = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[69])))
	jF = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[193])))
	tc = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[114])))
	g = Fn4465(m, jE, tb, jF, jF, tc, jE)
	a = m.M
	if g == 0 {
		c = b
		d = W
		e = 278
		goto a
	}
	bS = m.G1
	jG = 0
	td = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[194])))
	te = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[114])))
	tf = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[66])))
	tg = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[195])))
	aG = Fn4464(m, bS+700976, jG, td, jG, te, tf, tg)
	a = m.M
	if aG == 0 {
		o = b
		p = 279
		q = g
		goto e
	}
	th = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	ti = *(*int32)(unsafe.Add(a, uint32(g)+4))
	tj = m.G9
	tk = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[120])))
	if ti != tj {
		goto c8
	}
	tl = m.Env.PyDict_SetItem(m, g, jH, aG)
	a = m.M
	jI = tl
c9:
	if 0 <= jI {
		goto da
	}
	C = 279
	D = g
	E = aG
	goto g
c8:
	tm = m.Env.PyObject_SetItem(m, g, jH, aG)
	a = m.M
	jI = tm
	goto c9
da:
	jJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jJ {
		goto a7
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jK
	if jK != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a7:
	bT = m.G1
	jL = 0
	tn = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[196])))
	to = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[114])))
	tp = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[66])))
	tq = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[197])))
	aH = Fn4464(m, bT+700992, jL, tn, jL, to, tp, tq)
	a = m.M
	if aH == 0 {
		o = b
		p = 284
		q = g
		goto e
	}
	tr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	ts = *(*int32)(unsafe.Add(a, uint32(g)+4))
	tt = m.G9
	tu = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[198])))
	if ts != tt {
		goto db
	}
	tv = m.Env.PyDict_SetItem(m, g, jM, aH)
	a = m.M
	jN = tv
dc:
	if 0 <= jN {
		goto dd
	}
	C = 284
	D = g
	E = aH
	goto g
db:
	tw = m.Env.PyObject_SetItem(m, g, jM, aH)
	a = m.M
	jN = tw
	goto dc
dd:
	jO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jO {
		goto a8
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jP
	if jP != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a8:
	bU = m.G1
	jQ = 0
	tx = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[199])))
	ty = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[114])))
	tz = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[66])))
	tA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[200])))
	aI = Fn4464(m, bU+701008, jQ, tx, jQ, ty, tz, tA)
	a = m.M
	if aI == 0 {
		o = b
		p = 298
		q = g
		goto e
	}
	tB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	tC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	tD = m.G9
	tE = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[201])))
	if tC != tD {
		goto de
	}
	tF = m.Env.PyDict_SetItem(m, g, jR, aI)
	a = m.M
	jS = tF
df:
	if 0 <= jS {
		goto dg
	}
	C = 298
	D = g
	E = aI
	goto g
de:
	tG = m.Env.PyObject_SetItem(m, g, jR, aI)
	a = m.M
	jS = tG
	goto df
dg:
	jT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jT {
		goto a9
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jU
	if jU != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a9:
	bV = m.G1
	jV = 0
	tH = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[202])))
	tI = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[114])))
	tJ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[66])))
	tK = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[203])))
	aJ = Fn4464(m, bV+701024, jV, tH, jV, tI, tJ, tK)
	a = m.M
	if aJ == 0 {
		o = b
		p = 312
		q = g
		goto e
	}
	tL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	tM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	tN = m.G9
	tO = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[204])))
	if tM != tN {
		goto dh
	}
	tP = m.Env.PyDict_SetItem(m, g, jW, aJ)
	a = m.M
	jX = tP
di:
	if 0 <= jX {
		goto dj
	}
	C = 312
	D = g
	E = aJ
	goto g
dh:
	tQ = m.Env.PyObject_SetItem(m, g, jW, aJ)
	a = m.M
	jX = tQ
	goto di
dj:
	jY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jY {
		goto ba
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jZ
	if jZ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ba:
	bW = m.G1
	j0 = 0
	tR = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[205])))
	tS = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[114])))
	tT = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[66])))
	tU = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[206])))
	aK = Fn4464(m, bW+701040, j0, tR, j0, tS, tT, tU)
	a = m.M
	if aK == 0 {
		o = b
		p = 344
		q = g
		goto e
	}
	tV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	tW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	tX = m.G9
	tY = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[207])))
	if tW != tX {
		goto dk
	}
	tZ = m.Env.PyDict_SetItem(m, g, j1, aK)
	a = m.M
	j2 = tZ
dl:
	if 0 <= j2 {
		goto dm
	}
	C = 344
	D = g
	E = aK
	goto g
dk:
	t0 = m.Env.PyObject_SetItem(m, g, j1, aK)
	a = m.M
	j2 = t0
	goto dl
dm:
	j3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < j3 {
		goto bb
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = j4
	if j4 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bb:
	j5 = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[69])))
	t2 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[193])))
	t3 = m.G8
	a0 = Fn4466(m, t3, t2, t1, g)
	a = m.M
	if a0 == 0 {
		o = b
		p = 278
		q = g
		goto e
	}
	t4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	j6 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[66])))
	t6 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[193])))
	t7 = m.Env.PyDict_SetItem(m, t5, t6, a0)
	a = m.M
	if !(0 <= t7) {
		C = 278
		D = g
		E = a0
		goto g
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < j7 {
		goto bc
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = j8
	if j8 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bc:
	j9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < j9 {
		goto bd
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ka
	if ka != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bd:
	kb = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[66])))
	t9 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[208])))
	ua = m.G5
	ub = m.Env.PyDict_SetItem(m, t8, t9, ua)
	a = m.M
	if !(0 <= ub) {
		c = b
		d = W
		e = 367
		goto a
	}
	bX = m.G1
	kc = 0
	uc = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[207])))
	ud = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[114])))
	ue = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[66])))
	uf = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[209])))
	a1 = Fn4464(m, bX+701056, kc, uc, kc, ud, ue, uf)
	a = m.M
	if a1 == 0 {
		c = b
		d = W
		e = 370
		goto a
	}
	ug = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	kd = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[66])))
	ui = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[207])))
	uj = m.Env.PyDict_SetItem(m, uh, ui, a1)
	a = m.M
	if !(0 <= uj) {
		o = b
		p = 370
		q = a1
		goto e
	}
	ke = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ke {
		goto be
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kf
	if kf != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
be:
	bY = m.G1
	kg = 0
	uk = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[210])))
	ul = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[114])))
	um = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[66])))
	un = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[211])))
	a2 = Fn4464(m, bY+701072, kg, uk, kg, ul, um, un)
	a = m.M
	if a2 == 0 {
		c = b
		d = W
		e = 381
		goto a
	}
	uo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	kh = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[66])))
	uq = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[210])))
	ur = m.Env.PyDict_SetItem(m, up, uq, a2)
	a = m.M
	if !(0 <= ur) {
		o = b
		p = 381
		q = a2
		goto e
	}
	ki = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ki {
		goto bf
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kj
	if kj != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bf:
	kk = 394
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[141])))
	bZ = Fn4462(m, ut)
	a = m.M
	if bZ == 0 {
		c = b
		d = W
		e = kk
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ct = Fn4463(m, bZ, b+52, -2147483648, 0)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < kl {
		goto bg
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = km
	if km != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bg:
	if ct == 0 {
		c = b
		d = W
		e = kk
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kn {
		goto bh
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ko
	if ko != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bh:
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		goto c
	}
	kp = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[66])))
	uv = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[212])))
	uw = m.Env.PyDict_SetItem(m, uu, uv, bw)
	a = m.M
	if !(0 <= uw) {
		o = b
		p = 1
		q = bw
		goto e
	}
	kq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kq {
		ag = b
		goto k
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kr
	if kr != 0 {
		ag = b
		goto k
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	ag = b
	goto k
bm:
	uE = m.Env.PyErr_Occurred(m)
	a = m.M
	if uE != 0 {
		ag = c
		goto k
	}
	uF = m.G1
	uG = m.G3
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	m.Env.PyErr_SetString(m, uH, uF+7541)
	a = m.M
	ag = c
	goto k
bo:
	kW = 0
	goto bp
}
func Fn9159(m *base.Module, l0 int32) int32 {
	a := m.M
	var a2, md, c, bI, me, mf, mg, mh, a3, dD, eD, mi, dE, mj, bJ, eE int32
	var eF, mk, ml, mm, eG, Z, mn, eH, mo, eI, mp, mq, U, dF, aa, eJ int32
	var eK, eL, mr, dG, ms, bK, eM, eN, mt, mu, mv, eO, ab, mw, eP, mx int32
	var eQ, my, mz, aD, eR, eS, mA, mB, cc, cd, eT, eU, eV, eW, a4, bL int32
	var eX, eY, mC, mD, ac, eZ, e0, e1, e2, e3, e4, bM, mE, e5, e6, aE int32
	var mF, e7, e8, mG, mH, e9, at, fa, mI, fb, fc, aF, fd, fe, ff, ce int32
	var mJ, aG, fg, mK, cf, cg, fh, fi, fj, fk, bN, a5, fl, fm, fn, a6 int32
	var fo, fp, fq, fr, fs, ft, fu, ch, ci, mL, dH, aH, mM, fv, dI, fw int32
	var dJ, fx, mN, cj, ck, cl, D, fy, fz, mO, mP, fA, fB, fC, fD, dK int32
	var bO, mQ, fE, fF, dL, mR, dM, cm, cn, fG, co, cp, bP, E, b, s int32
	var ad, a7, d, ae, z, H, V, cq, cr, cs, ct, bQ, af, ag, cu, bR int32
	var e, i, au, mS, mT, fH, mU, dN, fI, dO, fJ, fK, dP, cv, dQ, fL int32
	var mV, mW, mX, fM, fN, fO, fP, fQ, fR, fS, fT, fU, mY, fV, mZ, fW int32
	var m0, m1, m2, fX, m3, m4, m5, m6, a8, fY, fZ, f0, f1, l, ah, f2 int32
	var f3, bS, m7, dR, aI, m8, f4, dS, f5, dT, f6, m9, aJ, A, F, f7 int32
	var f8, na, dU, nb, bT, f9, ga, nc, nd, ne, dV, aK, nf, gb, ng, gc int32
	var nh, ni, ai, gd, ge, gf, nj, nk, a9, bU, gg, gh, dW, dX, gi, gj int32
	var aL, cw, cx, cy, nl, cz, gk, gl, gm, gn, av, nm, gp, gq, aM, nn int32
	var gr, gs, gt, k, gu, no, gv, gw, aN, gx, gy, gz, cA, np, aO, gA int32
	var nq, cB, cC, gB, gC, gD, gE, bV, ba, gF, gG, gH, y, gI, gJ, gK int32
	var gL, gM, gN, gO, bW, nr, dY, aP, ns, gP, dZ, gQ, d0, gR, nt, aw int32
	var n, o, gS, gT, gU, gV, nu, nv, W, gW, gX, nw, nx, ny, nz, gY int32
	var gZ, nA, nB, g0, g1, nC, nD, g2, g3, g4, g5, g6, g7, nE, d1, nF int32
	var bX, g8, g9, nG, nH, nI, ha, aj, nJ, hb, nK, hc, nL, nM, X, ak int32
	var hd, he, nN, nO, cD, cE, hf, hg, hh, hi, bY, bb, hj, hk, nP, nQ int32
	var t, hl, hm, hn, ho, al, hp, nR, nS, hq, hr, cF, hs, nT, ht, d2 int32
	var hu, hv, bZ, nU, nV, nW, nX, d3, hw, hx, nY, nZ, n0, b0, hy, d4 int32
	var hz, d5, hA, hB, G, hC, hD, d6, n1, d7, bc, hE, hF, hG, hH, hI int32
	var n2, hJ, hK, n3, n4, n5, n6, n7, hL, hM, I, hN, hO, hP, h, hQ int32
	var hR, hS, hT, n8, d8, n9, b1, hU, hV, oa, ob, oc, hW, d9, aQ, od int32
	var hX, oe, hY, of, og, g, hZ, h0, b2, oh, h1, oi, oj, ea, h2, ok int32
	var eb, h3, ec, am, ol, om, on, oo, op, cG, h4, h5, oq, h6, or, cH int32
	var ed, h7, h8, h9, ia, ib, b3, ic, id, ee, ef, eg, os, ot, ie, ig int32
	var ou, eh, ih, ov, ei, ii, ej, an, ow, ox, oy, oz, oA, cI, ij, ik int32
	var oB, oC, oD, oE, oF, il, oG, oH, oI, oJ, oK, im, oL, oM, oN, oO int32
	var ao, oP, oQ, oR, oS, oT, cJ, in, io, ek, el, ax, ip, oU, oV, j int32
	var iq, ir, is, em, en, it, cK, iu, iv, iw, ix, iy, iz, oW, iA, oX int32
	var iB, oY, iC, oZ, o0, bd, be, iD, iE, eo, ep, iF, iG, ay, cL, cM int32
	var aR, b4, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int32
	var o1, iV, o2, iW, o3, o4, o5, iX, o6, o7, o8, o9, bf, iY, iZ, i0 int32
	var pa, pb, i1, pc, pd, pe, pf, bg, i2, i3, i4, i5, i6, bh, i7, i8 int32
	var u, v, w, x, cN, i9, ja, jb, jc, jd, B, C, bi, cO, je, jf int32
	var cP, jg, jh, ji, bj, bk, bl, bm, pg, jj, ph, pi, pj, jk, pk, pl int32
	var pm, pn, J, jl, jm, jn, jo, po, pp, pq, pr, ps, eq, jp, jq, pt int32
	var er, jr, js, jt, ju, jv, jw, jx, jy, jz, cQ, jA, jB, jC, jD, jE int32
	var jF, jG, jH, jI, jJ, ap, aq, jK, jL, jM, jN, jO, jP, jQ, cR, jR int32
	var jS, jT, jU, jV, jW, p, q, r, cS, jX, jY, bn, bo, bp, jZ, cT int32
	var j0, j1, j2, cU, j3, j4, j5, j6, pu, aS, az, pv, j7, pw, px, py int32
	var pz, pA, es, j8, et, j9, pB, ka, eu, kb, pC, pD, ev, kc, ew, kd int32
	var ke, ex, kf, kg, kh, cV, ki, kj, b5, b6, b7, kk, cW, kl, km, kn int32
	var ko, kp, kq, kr, cX, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, pE, pF, ey, kU, kV, bq, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, kW, kX, kY, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, kZ, k0, f, K, L, aT, N, b8 int32
	var ar, O, br, P, Q, ds, R, S, dt, k1, k2, du, k3, k4, k5, bs int32
	var bt, bu, aU, pG, k6, pH, pI, pJ, k7, pK, pL, pM, pN, T, k8, k9 int32
	var la, lb, lc, pO, pP, pQ, pR, pS, ez, ld, le, pT, eA, lf, dv, lg int32
	var lh, li, lj, b9, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, dw int32
	var lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, aV int32
	var aW, aX, aY, aZ, a0, a1, lK, lL, lM, dx, lN, lO, aA, aB, aC, dy int32
	var Y, as, bv, bw, bx, by, bz, bA, bB, dz, lP, lQ, dA, lR, lS, lT int32
	var lU, dB, lV, lW, dC, lX, lY, lZ, eB, eC, bC, bD, bE, bF, bG, bH int32
	var l1, l2, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc int32
	var pU, pV, ca, cb float64
	_, _, _ = nX, n0, n5
	a2 = 0
	md = m.G0
	c = md - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a2
	bI = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[213])))
	mf = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[214])))
	mg = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[215])))
	mh = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[216])))
	a3 = Fn9030(m, bI+773140, a2, me, a2, mf, mg, mh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a3
	if a3 != 0 {
		goto b0
	}
	aA = a2
	aB = 302
	aC = 0
d:
	dy = 0
	Y = c
	as = aA
	bv = dy
	bw = a3
	bx = aB
	by = aC
	bz = dy
	bA = dy
	bB = dy
l:
	dz = *(*int32)(unsafe.Add(a, uint32(Y)+76))
	if dz == 0 {
		goto t
	}
	lP = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < lP {
		goto t
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = lQ
	if lQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
t:
	dA = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if dA == 0 {
		goto u
	}
	lR = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < lR {
		goto u
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = lS
	if lS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
u:
	if as == 0 {
		goto v
	}
	lT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lT {
		goto v
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = lU
	if lU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	dB = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	if dB == 0 {
		goto w
	}
	lV = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < lV {
		goto w
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = lW
	if lW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
w:
	dC = *(*int32)(unsafe.Add(a, uint32(Y)+64))
	if dC == 0 {
		goto x
	}
	lX = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < lX {
		goto x
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = lY
	if lY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
x:
	lZ = m.G1
	Fn9023(m, lZ+148, bx, lZ+2340)
	a = m.M
	eB = Y
	eC = 0
	bC = bv
	bD = bw
	bE = by
	bF = bz
	bG = bA
	bH = bB
aM:
	if bD == 0 {
		goto y
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < l1 {
		goto y
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = l2
	if l2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
y:
	if bF == 0 {
		goto z
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < l3 {
		goto z
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = l4
	if l4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
z:
	if bC == 0 {
		goto A
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < l5 {
		goto A
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = l6
	if l6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
A:
	if bH == 0 {
		goto B
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < l7 {
		goto B
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = l8
	if l8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
B:
	if bG == 0 {
		goto C
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < l9 {
		goto C
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ma
	if ma != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
C:
	if bE == 0 {
		goto D
	}
	mb = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < mb {
		goto D
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = mc
	if mc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
D:
	m.G0 = eB + 80
	return eC
b0:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dD
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dD
	eD = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[215])))
	dE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[217])))
	mj = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, mi, dE, mj)
	a = m.M
	if bJ == dD {
		goto b1
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eE {
		Z = bJ
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eE + 1
	Z = bJ
aN:
	mn = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[218])))
	mo = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(mo)+72))
	if eI == 0 {
		goto b2
	}
	mp = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, Z, eH)
	a = m.M
	U = mp
b3:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = U
	dF = 0
	aa = 314
	if U == dF {
		aA = Z
		aB = aa
		aC = dF
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eJ {
		goto aO
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eK
	if eK != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aO:
	eL = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[215])))
	dG = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[217])))
	ms = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, mr, dG, ms)
	a = m.M
	if bK == 0 {
		goto b4
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eM {
		ab = bK
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = eM + 1
	ab = bK
aP:
	mw = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[219])))
	mx = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if eQ == 0 {
		goto b5
	}
	my = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, ab, eP)
	a = m.M
	aD = my
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aD
	if aD == 0 {
		aA = ab
		aB = aa
		aC = dF
		goto d
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eR {
		goto aQ
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eS
	if eS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aQ:
	mA = *(*int32)(unsafe.Add(a, uint32(U)+4))
	mB = m.G21
	if mA == mB {
		goto b7
	}
	a4 = 0
	bL = U
	eX = c + 56
	eY = -2147483646
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a4
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = mD
	ac = Fn9033(m, bL, eX, eY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ac
	if a4 == 0 {
		goto E
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eZ {
		goto E
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = e0
	if e0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e1 {
		goto aR
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e2
	if e2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < e3 {
		goto aS
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = e4
	if e4 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aS:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bM
	if ac == bM {
		dx = bM
		goto n
	}
	mE = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[221])))
	aE = m.Env.X_PyType_Lookup(m, e5, e6)
	a = m.M
	if aE == 0 {
		goto b9
	}
	mF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(mF)+136))
	if e7 != 0 {
		goto ca
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e8 {
		at = aE
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = e8 + 1
	at = aE
aT:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fa
	mI = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[222])))
	aF = m.Env.X_PyType_Lookup(m, fb, fc)
	a = m.M
	if aF == fa {
		goto cb
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+136))
	if fe != 0 {
		goto cc
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ff {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ff + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aF
	aG = aF
	fg = fd
ce:
	mK = m.G21
	if fg == mK {
		goto cf
	}
	bN = aG
	a5 = 0
	fl = c + 56
	fm = -2147483648
cg:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fn
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a5
	a6 = Fn9033(m, bN, fl, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a6
	if a5 == fn {
		goto F
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fo {
		goto F
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fp
	if fp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fq {
		goto aU
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fr
	if fr != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aU:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fs
	if a6 == fs {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	ft = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ft {
		goto aV
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fu
	if fu != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aV:
	ch = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	ci = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(ci)+92))
	dH = mL
ch:
	aH = *(*int32)(unsafe.Add(a, uint32(dH)))
	if aH == 0 {
		goto ci
	}
	mM = m.G5
	if aH != mM {
		goto cj
	}
ci:
	fv = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if fv != 0 {
		dH = fv
		goto ch
	}
	dI = 0
	cj = dI
	ck = dI
	cl = dI
ck:
	D = Fn9160(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = D
	fy = 315
	if D != 0 {
		goto cl
	}
	fF = 0
cm:
	dL = 0
	bq = c
	cY = fF
	cZ = dL
	c0 = a3
	c1 = aa
	c2 = 0
	c3 = cj
	c4 = at
	c5 = a6
	c6 = ci
	c7 = ck
	c8 = cl
	c9 = fy
	da = dL
	db = dL
aW:
	dc = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if dc == 0 {
		goto H
	}
	kW = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < kW {
		goto H
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = kX
	if kX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
H:
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+76)) = kY
	if cY == kY {
		f = bq
		K = cZ
		L = c0
		aT = c1
		N = c2
		b8 = c3
		ar = c4
		O = c5
		br = c6
		P = c7
		Q = c8
		ds = c9
		R = da
		S = db
		goto I
	}
	dd = bq
	de = cY
	df = cZ
	dg = c0
	dh = c1
	di = c2
	dj = c3
	dk = c4
	dl = c5
	dm = c6
	dn = c7
	do = c8
	dp = c9
	dq = da
	dr = db
cn:
	kZ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kZ {
		f = dd
		K = df
		L = dg
		aT = dh
		N = di
		b8 = dj
		ar = dk
		O = dl
		br = dm
		P = dn
		Q = do
		ds = dp
		R = dq
		S = dr
		goto I
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = k0
	if k0 != 0 {
		f = dd
		K = df
		L = dg
		aT = dh
		N = di
		b8 = dj
		ar = dk
		O = dl
		br = dm
		P = dn
		Q = do
		ds = dp
		R = dq
		S = dr
		goto I
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	f = dd
	K = df
	L = dg
	aT = dh
	N = di
	b8 = dj
	ar = dk
	O = dl
	br = dm
	P = dn
	Q = do
	ds = dp
	R = dq
	S = dr
I:
	dt = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if dt == 0 {
		goto J
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < k1 {
		goto J
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = k2
	if k2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
J:
	du = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if du == 0 {
		goto K
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < k3 {
		goto K
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = k4
	if k4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
K:
	k5 = m.G1
	Fn9023(m, k5+148, ds, k5+2340)
	a = m.M
	Fn9024(m, br, f+76, f+72, f+68)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(f)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(f)+72))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = bu
	aU = m.Env.PyTuple_FromArray(m, f+52, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = aU
	if aU == 0 {
		goto L
	}
	pG = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(pG)+64))
	if k6 != 0 {
		goto co
	}
	pH = m.Env.PyObject_Call(m, ar, aU, int32(0))
	a = m.M
	T = pH
aX:
	k8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < k8 {
		goto aY
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = k9
	if k9 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aY:
	la = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < la {
		goto aZ
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lb
	if lb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aZ:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = lc
	if T == lc {
		goto L
	}
	pO = m.G12
	if T == pO {
		goto a0
	}
	pP = m.G11
	if T == pP {
		goto a0
	}
	pQ = m.G5
	if T != pQ {
		goto cp
	}
a0:
	pR = m.G12
	ez = base.B2i32(T == pR)
cq:
	ld = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ld {
		goto a1
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = le
	if le != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a1:
	if ez < 0 {
		goto L
	}
	if ez != 0 {
		goto cr
	}
	pT = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9062(m, pT, bs, bt, bu)
	a = m.M
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = eA
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = eA
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = eA
L:
	lf = *(*int32)(unsafe.Add(a, uint32(br)+92))
	dv = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = b8
	if dv == 0 {
		goto M
	}
	lg = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < lg {
		goto M
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = lh
	if lh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
M:
	if Q == 0 {
		goto N
	}
	li = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < li {
		goto N
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lj
	if lj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	b9 = 0
	if P == b9 {
		Y = f
		as = b9
		bv = K
		bw = L
		bx = aT
		by = N
		bz = O
		bA = R
		bB = S
		goto l
	}
	lk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lk {
		Y = f
		as = b9
		bv = K
		bw = L
		bx = aT
		by = N
		bz = O
		bA = R
		bB = S
		goto l
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ll
	if ll != 0 {
		Y = f
		as = b9
		bv = K
		bw = L
		bx = aT
		by = N
		bz = O
		bA = R
		bB = S
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	Y = f
	as = b9
	bv = K
	bw = L
	bx = aT
	by = N
	bz = O
	bA = R
	bB = S
	goto l
a2:
	lO = 0
	aA = lO
	aB = 314
	aC = lO
	goto d
b1:
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto cs
	}
	mk = m.G15
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_GivenExceptionMatches(m, eF, ml)
	a = m.M
	if mm == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	eG = Fn9040(m, dE)
	a = m.M
	if eG == 0 {
		goto a2
	}
	Z = eG
	goto aN
b2:
	mq = m.Env.PyObject_GetAttr(m, Z, eH)
	a = m.M
	U = mq
	goto b3
a3:
	lN = 0
	aA = lN
	aB = aa
	aC = lN
	goto d
b4:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto ct
	}
	mt = m.G15
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.Env.PyErr_GivenExceptionMatches(m, eN, mu)
	a = m.M
	if mv == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	eO = Fn9040(m, dG)
	a = m.M
	if eO == 0 {
		goto a3
	}
	ab = eO
	goto aP
b5:
	mz = m.Env.PyObject_GetAttr(m, ab, eP)
	a = m.M
	aD = mz
	goto b6
b7:
	cc = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eT {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = eT + 1
cu:
	eU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eU {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = eU + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cd
	eV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eV {
		goto a4
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eW
	if eW != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a4:
	a4 = cc
	bL = cd
	eX = c + 52
	eY = 3
	goto b8
n:
	aA = dx
	aB = aa
	aC = 0
	goto d
ca:
	e9 = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, aE, ac, e5)
	a = m.M
	if e9 == 0 {
		dx = bM
		goto n
	}
	at = e9
	goto aT
b9:
	mG = m.G4
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	m.Env.PyErr_SetObject(m, mH, e6)
	a = m.M
	aA = bM
	aB = aa
	aC = 0
	goto d
h:
	lK = m.G5
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < lL {
		eB = aV
		eC = lK
		bC = aW
		bD = aX
		bE = aY
		bF = aZ
		bG = a0
		bH = a1
		goto aM
	}
	lM = m.G5
	*(*int32)(unsafe.Add(a, uint32(lM))) = lL + 1
	eB = aV
	eC = lM
	bC = aW
	bD = aX
	bE = aY
	bF = aZ
	bG = a0
	bH = a1
	goto aM
a5:
	m.Env.X_Py_Dealloc(m, lH)
	a = m.M
	aV = lC
	aW = lD
	aX = lE
	aY = lF
	aZ = lG
	a0 = lI
	a1 = lJ
	goto h
G:
	ey = 0
	kU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kU {
		dx = ey
		goto n
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kV
	if kV != 0 {
		dx = ey
		goto n
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	aA = ey
	aB = aa
	aC = 0
	goto d
cb:
	pE = m.G4
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	m.Env.PyErr_SetObject(m, pF, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	goto G
cc:
	ce = m.T0[fe].(func(*base.Module, int32, int32, int32) int32)(m, aF, ac, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ce
	if ce == 0 {
		goto G
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	aG = ce
	fg = mJ
	goto ce
cf:
	cf = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fh {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fh + 1
cw:
	fi = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fi {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fi + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cg
	fj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fj {
		goto a6
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fk
	if fk != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a6:
	bN = cg
	a5 = cf
	fl = c + 52
	fm = 1
	goto cg
cj:
	fw = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fw {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = fw + 1
cy:
	dJ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < fx {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = fx + 1
cz:
	mN = m.Env.PyException_GetTraceback(m, aH)
	a = m.M
	cj = aH
	ck = mN
	cl = dJ
	goto ck
o:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bP
	E = l0
	b = c
	s = bP
	ad = a3
	a7 = aa
	d = bP
	ae = cj
	z = co
	H = at
	V = a6
	cq = ch
	cr = ch
	cs = ch
	ct = ch
	bQ = ci
	af = ck
	ag = cl
	cu = fy
	bR = cp
	e = bP
	i = bP
e:
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bR != 0 {
		goto cA
	}
	mS = *(*int32)(unsafe.Add(a, uint32(au)+4))
	mT = m.G30
	fH = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if mS != mT {
		goto cB
	}
	if fH <= z {
		goto p
	}
	mU = *(*int32)(unsafe.Add(a, uint32(au)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(mU+z<<2)))
	fI = *(*int32)(unsafe.Add(a, uint32(dN)))
	if fI < 1073741824 {
		fK = fI
		dP = dN
		goto a7
	}
	cv = dN
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	l = cv
	ah = z + 1
cC:
	if s == 0 {
		goto O
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f2 {
		goto O
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f3
	if f3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bS = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	m7 = *(*int32)(unsafe.Add(a, uint32(bS)+92))
	dR = m7
cD:
	aI = *(*int32)(unsafe.Add(a, uint32(dR)))
	if aI == 0 {
		goto cE
	}
	m8 = m.G5
	if aI != m8 {
		goto cF
	}
cE:
	f4 = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	if f4 != 0 {
		dR = f4
		goto cD
	}
	dS = 0
	aJ = dS
	A = dS
	F = dS
cG:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f7
	f8 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[215])))
	dU = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[217])))
	nb = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, na, dU, nb)
	a = m.M
	if bT == f7 {
		goto cH
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < f9 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = f9 + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	aK = bT
cJ:
	nf = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[218])))
	ng = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(ng)+72))
	if gc == 0 {
		goto cK
	}
	nh = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, aK, gb)
	a = m.M
	ai = nh
cL:
	if ai == 0 {
		p = d
		q = e
		r = i
		goto b
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gd {
		goto a9
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ge
	if ge != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a9:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gf
	nj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	nk = m.G21
	if nj == nk {
		goto cM
	}
	aL = ai
	cw = gf
	cx = -2147483646
	cy = cq
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cw
	nl = Fn9033(m, aL, cy, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nl
	cz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cz == 0 {
		goto Q
	}
	gk = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < gk {
		goto Q
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = gl
	if gl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gm {
		goto ba
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gn
	if gn != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ba:
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == 0 {
		bn = d
		bo = e
		bp = i
		goto q
	}
	nm = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[221])))
	aM = m.Env.X_PyType_Lookup(m, gp, gq)
	a = m.M
	if aM == 0 {
		goto cN
	}
	nn = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(nn)+136))
	if gr != 0 {
		goto cO
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gs {
		k = aM
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gs + 1
	k = aM
bb:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gu
	no = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[222])))
	aN = m.Env.X_PyType_Lookup(m, gv, gw)
	a = m.M
	if aN == gu {
		goto cP
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+136))
	if gy != 0 {
		goto cQ
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gz {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gz + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = aN
	gA = gx
cS:
	nq = m.G21
	if gA == nq {
		goto cT
	}
	bV = aO
	ba = 0
	gF = -2147483648
	gG = cr
cU:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	y = Fn9033(m, bV, gG, gF)
	a = m.M
	if ba == gH {
		goto R
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gI {
		goto R
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gJ
	if gJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	gK = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gK {
		goto bc
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gL
	if gL != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bc:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gM
	if y == gM {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	gN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gN {
		goto bd
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gO
	if gO != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	nr = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	dY = nr
cV:
	aP = *(*int32)(unsafe.Add(a, uint32(dY)))
	if aP == 0 {
		goto cW
	}
	ns = m.G5
	if aP != ns {
		goto cX
	}
cW:
	gP = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if gP != 0 {
		dY = gP
		goto cV
	}
	dZ = 0
	aw = dZ
	n = dZ
	o = dZ
cY:
	if i == 0 {
		goto T
	}
	gS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gS {
		goto T
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gT
	if gT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	gU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gU {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gU + 1
cZ:
	gV = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nu
	nv = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	W = m.Env.PyObject_VectorcallMethod(m, nv, b+52, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	gW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gW {
		goto be
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gX
	if gX != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if W != 0 {
		goto c0
	}
	B = d
	C = e
	bi = 319
m:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cO == 0 {
		goto U
	}
	je = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < je {
		goto U
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = jf
	if jf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
U:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cP == 0 {
		goto V
	}
	jg = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jg {
		goto V
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = jh
	if jh != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
V:
	ji = m.G1
	Fn9023(m, ji+148, bi, ji+2340)
	a = m.M
	Fn9024(m, bW, b+72, b+68, b+64)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	bm = m.Env.PyTuple_FromArray(m, b+52, int32(3))
	a = m.M
	if bm == 0 {
		goto W
	}
	pg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(pg)+64))
	if jj != 0 {
		goto c1
	}
	ph = m.Env.PyObject_Call(m, k, bm, int32(0))
	a = m.M
	J = ph
bf:
	jl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jl {
		goto bg
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jm
	if jm != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bg:
	jn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jn {
		goto bh
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jo
	if jo != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bh:
	if J == 0 {
		goto W
	}
	po = m.G12
	if J == po {
		goto bi
	}
	pp = m.G11
	if J == pp {
		goto bi
	}
	pq = m.G5
	if J != pq {
		goto c2
	}
bi:
	pr = m.G12
	eq = base.B2i32(J == pr)
c3:
	jp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jp {
		goto bj
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jq
	if jq != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bj:
	if eq < 0 {
		goto W
	}
	if eq != 0 {
		goto c4
	}
	pt = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9062(m, pt, bj, bk, bl)
	a = m.M
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = er
W:
	jQ = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	cR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = aw
	if cR == 0 {
		goto X
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < jR {
		goto X
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = jS
	if jS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
X:
	if o == 0 {
		goto Y
	}
	jT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jT {
		goto Y
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jU
	if jU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	if n != 0 {
		goto c5
	}
	p = B
	q = C
	r = y
b:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cS == 0 {
		bn = p
		bo = q
		bp = r
		goto q
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < jX {
		bn = p
		bo = q
		bp = r
		goto q
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = jY
	if jY != 0 {
		bn = p
		bo = q
		bp = r
		goto q
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
	bn = p
	bo = q
	bp = r
q:
	jZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jZ
	cT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cT == jZ {
		goto Z
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < j0 {
		goto Z
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = j1
	if j1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
Z:
	j2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j2
	cU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cU == j2 {
		goto aa
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < j3 {
		goto aa
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = j4
	if j4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aa:
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(bS)+88))
	pu = m.G67
	if j6 == j5 {
		goto r
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	az = *(*int32)(unsafe.Add(a, uint32(pu)))
	if aS == az {
		goto ab
	}
	pv = *(*int32)(unsafe.Add(a, uint32(az)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(pv)+84))
	if j7&67108864 == 0 {
		goto c6
	}
	pw = Fn9038(m, aS, az)
	a = m.M
	ev = pw
bk:
	if ev == 0 {
		goto r
	}
ab:
	kc = m.G1
	Fn9023(m, kc+148, 317, kc+2340)
	a = m.M
	Fn9024(m, bS, b+64, b+68, b+72)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(b)+64))
	kd = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < kd {
		goto bl
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = ke
	if ke != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kf = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < kf {
		goto bm
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = kg
	if kg != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
bm:
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kh
	cV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cV == kh {
		goto ac
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ki {
		goto ac
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = kj
	if kj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	b5 = bn
	b6 = bo
	b7 = bp
c7:
	kk = *(*int32)(unsafe.Add(a, uint32(bS)+92))
	cW = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = aJ
	if cW == 0 {
		goto ad
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kl {
		goto ad
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = km
	if km != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ad:
	if A == 0 {
		goto ae
	}
	kn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kn {
		goto ae
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ko
	if ko != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	if F == 0 {
		s = l
		d = b5
		z = ah
		e = b6
		i = b7
		goto e
	}
	kp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kp {
		s = l
		d = b5
		z = ah
		e = b6
		i = b7
		goto e
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kq
	if kq != 0 {
		s = l
		d = b5
		z = ah
		e = b6
		i = b7
		goto e
	}
	kz = E
	kA = b
	kB = ad
	kC = a7
	kD = b5
	kE = ae
	kF = l
	kG = ah
	kH = H
	kI = V
	kJ = cq
	kK = cr
	kL = cs
	kM = ct
	kN = bQ
	kO = af
	kP = ag
	kQ = cu
	kR = bR
	kS = b6
	kT = b7
c8:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	E = kz
	b = kA
	s = kF
	ad = kB
	a7 = kC
	d = kD
	ae = kE
	z = kG
	H = kH
	V = kI
	cq = kJ
	cr = kK
	cs = kL
	ct = kM
	bQ = kN
	af = kO
	ag = kP
	cu = kQ
	bR = kR
	e = kS
	i = kT
	goto e
bn:
	if 1073741823 < dM {
		co = cm
		cp = cn
		goto o
	}
	fG = dM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fG
	if fG != 0 {
		co = cm
		cp = cn
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	co = cm
	cp = cn
	goto o
c9:
	mR = *(*int32)(unsafe.Add(a, uint32(D)))
	dM = mR
	cm = -1
	cn = fE
	goto bn
cl:
	fz = *(*int32)(unsafe.Add(a, uint32(D)+4))
	mO = m.G30
	if fz == mO {
		goto da
	}
	mP = m.G31
	if fz != mP {
		goto db
	}
da:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
	fA = 0
	fB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fB {
		co = fA
		cp = fA
		goto o
	}
	fC = fB + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = fC
	fD = 0
	dM = fC
	cm = fD
	cn = fD
	goto bn
db:
	dK = m.Env.PyObject_GetIter(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dK
	if dK == 0 {
		bO = 0
		*(*int32)(unsafe.Add(a, uint32(c)+76)) = bO
		dd = c
		de = D
		df = bO
		dg = a3
		dh = aa
		di = bO
		dj = cj
		dk = at
		dl = a6
		dm = ci
		dn = ck
		do = cl
		dp = 315
		dq = bO
		dr = bO
		goto cn
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(mQ)+112))
	if fE != 0 {
		goto c9
	}
	fF = D
	goto cm
p:
	fM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fM {
		goto bo
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fN
	if fN != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bo:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fO
	if ag == fO {
		goto af
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fP {
		goto af
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fQ
	if fQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
af:
	if ae == 0 {
		goto ag
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fR {
		goto ag
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fS
	if fS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ag:
	if af == 0 {
		goto ah
	}
	fT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fT {
		goto ah
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fU
	if fU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ah:
	mY = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[225])))
	mZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(mZ)+64))
	if fW != 0 {
		goto dc
	}
	m0 = m.Env.PyObject_Call(m, H, fV, int32(0))
	a = m.M
	a8 = m0
bp:
	fY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fY {
		goto bq
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fZ
	if fZ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bq:
	if a8 != 0 {
		goto dd
	}
	Y = b
	as = 0
	bv = s
	bw = ad
	bx = a7
	by = d
	bz = V
	bA = e
	bB = i
	goto l
cA:
	dQ = m.T0[bR].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dQ
	if dQ != 0 {
		l = dQ
		ah = z
		goto cC
	}
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL == 0 {
		goto p
	}
	mV = m.G25
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = Fn9061(m, fL, mW)
	a = m.M
	if mX != 0 {
		goto de
	}
	bq = b
	cY = 0
	cZ = s
	c0 = ad
	c1 = a7
	c2 = d
	c3 = ae
	c4 = H
	c5 = V
	c6 = bQ
	c7 = af
	c8 = ag
	c9 = cu
	da = e
	db = i
	goto aW
a7:
	*(*int32)(unsafe.Add(a, uint32(dP))) = fK + 1
	cv = dP
	goto a8
cB:
	if fH <= z {
		goto p
	}
	dO = *(*int32)(unsafe.Add(a, uint32(au+z<<2+16)))
	fJ = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < fJ {
		cv = dO
		goto a8
	}
	fK = fJ
	dP = dO
	goto a7
de:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
dc:
	m1 = m.G1
	m2 = m.Env.Py_EnterRecursiveCall(m, m1+12646)
	a = m.M
	if m2 != 0 {
		goto br
	}
	fX = m.T0[fW].(func(*base.Module, int32, int32, int32) int32)(m, H, fV, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fX != 0 {
		a8 = fX
		goto bp
	}
	m3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m3 != 0 {
		goto br
	}
	m4 = m.G1
	m5 = m.G14
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m.Env.PyErr_SetString(m, m6, m4+45831)
	a = m.M
br:
	a8 = 0
	goto bp
dd:
	f0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f0 {
		aV = b
		aW = s
		aX = ad
		aY = d
		aZ = V
		a0 = e
		a1 = i
		goto h
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f1
	if f1 != 0 {
		aV = b
		aW = s
		aX = ad
		aY = d
		aZ = V
		a0 = e
		a1 = i
		goto h
	}
	lC = b
	lD = s
	lE = ad
	lF = d
	lG = V
	lH = a8
	lI = e
	lJ = i
	goto a5
cF:
	f5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f5 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = f5 + 1
df:
	dT = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < f6 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = f6 + 1
dg:
	m9 = m.Env.PyException_GetTraceback(m, aI)
	a = m.M
	aJ = aI
	A = dT
	F = m9
	goto cG
r:
	kr = *(*int32)(unsafe.Add(a, uint32(bS)+92))
	cX = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = aJ
	if cX == 0 {
		goto ai
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ks {
		goto ai
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = kt
	if kt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ai:
	if A == 0 {
		goto aj
	}
	ku = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ku {
		goto aj
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kv
	if kv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	kw = 0
	if F == kw {
		goto ak
	}
	kx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kx {
		goto ak
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ky
	if ky != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	bq = b
	cY = kw
	cZ = l
	c0 = ad
	c1 = a7
	c2 = bn
	c3 = ae
	c4 = H
	c5 = V
	c6 = bQ
	c7 = af
	c8 = ag
	c9 = 317
	da = bo
	db = bp
	goto aW
cH:
	ga = m.Env.PyErr_Occurred(m)
	a = m.M
	if ga == 0 {
		goto bs
	}
	nc = m.G15
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_GivenExceptionMatches(m, ga, nd)
	a = m.M
	if ne != 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	p = d
	q = e
	r = i
	goto b
bs:
	dV = Fn9040(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dV
	if dV == 0 {
		p = d
		q = e
		r = i
		goto b
	}
	aK = dV
	goto cJ
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bs
cK:
	ni = m.Env.PyObject_GetAttr(m, aK, gb)
	a = m.M
	ai = ni
	goto cL
cM:
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	bU = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gg {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gg + 1
di:
	gh = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gh {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = gh + 1
dj:
	dW = 3
	dX = b + 52
	gi = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gi {
		aL = bU
		cw = a9
		cx = dW
		cy = dX
		goto P
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gj
	if gj != 0 {
		aL = bU
		cw = a9
		cx = dW
		cy = dX
		goto P
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aL = bU
	cw = a9
	cx = dW
	cy = dX
	goto P
i:
	if A == 0 {
		goto al
	}
	jK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jK {
		goto al
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jL
	if jL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	if aJ == 0 {
		goto am
	}
	jM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jM {
		goto am
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jN
	if jN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
am:
	if F == 0 {
		s = l
		d = ap
		z = ah
		e = aq
		i = y
		goto e
	}
	jO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jO {
		s = l
		d = ap
		z = ah
		e = aq
		i = y
		goto e
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jP
	if jP != 0 {
		s = l
		d = ap
		z = ah
		e = aq
		i = y
		goto e
	}
	kz = E
	kA = b
	kB = ad
	kC = a7
	kD = ap
	kE = ae
	kF = l
	kG = ah
	kH = H
	kI = V
	kJ = cq
	kK = cr
	kL = cs
	kM = ct
	kN = bQ
	kO = af
	kP = ag
	kQ = cu
	kR = bR
	kS = aq
	kT = y
	goto c8
bt:
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
	ap = jH
	aq = jI
	goto i
c:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cN == 0 {
		goto an
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < i9 {
		goto an
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = ja
	if ja != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
an:
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jb
	if w == jb {
		B = u
		C = v
		bi = x
		goto m
	}
	jc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jc {
		B = u
		C = v
		bi = x
		goto m
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jd
	if jd != 0 {
		B = u
		C = v
		bi = x
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	B = u
	C = v
	bi = x
	goto m
bu:
	g3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g3 {
		goto bv
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g4
	if g4 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bv:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g5
	if g2 == g5 {
		em = d
		en = e
		goto bw
	}
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g6
	g7 = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[215])))
	d1 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[217])))
	nF = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, nE, d1, nF)
	a = m.M
	if bX == g6 {
		goto dk
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < g8 {
		aj = bX
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = g8 + 1
	aj = bX
bx:
	nJ = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[226])))
	nK = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(nK)+72))
	if hc == 0 {
		goto dl
	}
	nL = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, aj, hb)
	a = m.M
	X = nL
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	ak = 322
	if X == 0 {
		u = d
		v = e
		w = aj
		x = ak
		goto c
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hd {
		goto by
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = he
	if he != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
by:
	nN = *(*int32)(unsafe.Add(a, uint32(X)+4))
	nO = m.G21
	if nN == nO {
		goto dn
	}
	bY = X
	bb = 0
	hj = -2147483646
	hk = cs
do:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nQ
	t = Fn9033(m, bY, hk, hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	if bb == 0 {
		goto ao
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hl {
		goto ao
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hm
	if hm != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hn {
		goto bz
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ho
	if ho != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bz:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	if t == al {
		u = d
		v = e
		w = al
		x = ak
		goto c
	}
	hp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	nR = m.G31
	if hp == nR {
		goto dp
	}
	nS = m.G30
	if hp != nS {
		goto dq
	}
	hq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if hq != 2 {
		bZ = hq
		goto bA
	}
	hr = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(hr)))
	hs = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < hs {
		ht = hr
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = hs + 1
	nT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ht = nT
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	d2 = *(*int32)(unsafe.Add(a, uint32(ht)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < hu {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = hu + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d2
	d5 = cF
bB:
	hA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hA {
		goto bC
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hB
	if hB != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	I = d5
ap:
	if e == 0 {
		goto aq
	}
	hN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hN {
		goto aq
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hO
	if hO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hP
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d == hP {
		goto ar
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hQ {
		goto ar
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hR
	if hR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hS
	hT = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[215])))
	d8 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[217])))
	n9 = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, n8, d8, n9)
	a = m.M
	if b1 == hS {
		goto dt
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hU {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = hU + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	aQ = b1
dv:
	od = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[228])))
	oe = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(oe)+72))
	if hY == 0 {
		goto dw
	}
	of = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, aQ, hX)
	a = m.M
	g = of
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	if g != 0 {
		goto dy
	}
	B = h
	C = I
	bi = 324
	goto m
cN:
	nC = m.G4
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	m.Env.PyErr_SetObject(m, nD, gq)
	a = m.M
	p = d
	q = e
	r = i
	goto b
cO:
	gt = m.T0[gr].(func(*base.Module, int32, int32, int32) int32)(m, aM, av, gp)
	a = m.M
	if gt == 0 {
		p = d
		q = e
		r = i
		goto b
	}
	k = gt
	goto bb
S:
	g0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g0 {
		p = d
		q = e
		r = i
		goto b
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g1
	if g1 != 0 {
		p = d
		q = e
		r = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = d
	q = e
	r = i
	goto b
cP:
	nA = m.G4
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	m.Env.PyErr_SetObject(m, nB, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	goto S
cQ:
	cA = m.T0[gy].(func(*base.Module, int32, int32, int32) int32)(m, aN, av, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cA
	if cA == 0 {
		goto S
	}
	np = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	aO = cA
	gA = np
	goto cS
cT:
	cB = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gB {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gB + 1
dz:
	gC = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gC {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gC + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cC
	gD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gD {
		goto bD
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gE
	if gE != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bD:
	bV = cC
	ba = cB
	gF = 1
	gG = b + 52
	goto cU
cX:
	gQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gQ {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = gQ + 1
dB:
	d0 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < gR {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = gR + 1
dC:
	nt = m.Env.PyException_GetTraceback(m, aP)
	a = m.M
	aw = aP
	n = nt
	o = d0
	goto cY
c0:
	nw = m.G12
	if W == nw {
		goto bE
	}
	nx = m.G11
	if W == nx {
		goto bE
	}
	ny = m.G5
	if W != ny {
		goto dD
	}
bE:
	nz = m.G12
	g2 = base.B2i32(W == nz)
	goto bu
dD:
	gY = 0
	gZ = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if gY <= gZ {
		g2 = gZ
		goto bu
	}
	u = d
	v = e
	w = gY
	x = 319
	goto c
bF:
	u = d
	v = e
	w = 0
	x = 322
	goto c
bG:
	u = h
	v = I
	w = i7
	x = i8
	goto c
j:
	i7 = bh
	i8 = 324
	goto bG
dE:
	i6 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = i6
	if i6 != 0 {
		ap = h
		aq = I
		goto i
	}
	jH = h
	jI = I
	jJ = bf
	goto bt
as:
	i2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < i2 {
		goto bH
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = i3
	if i3 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bH:
	if bg != 0 {
		goto dF
	}
	p = em
	q = en
	r = y
	goto b
dG:
	pa = m.G1
	pb = m.Env.Py_EnterRecursiveCall(m, pa+12646)
	a = m.M
	if pb != 0 {
		goto bI
	}
	i1 = m.T0[iB].(func(*base.Module, int32, int32, int32) int32)(m, k, iA, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if i1 != 0 {
		bg = i1
		goto as
	}
	pc = m.Env.PyErr_Occurred(m)
	a = m.M
	if pc != 0 {
		goto bI
	}
	pd = m.G1
	pe = m.G14
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	m.Env.PyErr_SetString(m, pf, pd+45831)
	a = m.M
bI:
	bg = 0
	goto as
dH:
	iC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iC {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = iC + 1
dI:
	oZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	o0 = m.G21
	if oZ == o0 {
		goto dJ
	}
	ay = 0
	cL = -2147483646
	cM = ct
	aR = E
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	b4 = Fn9033(m, aR, cM, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	if ay == 0 {
		goto au
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iH {
		goto au
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iI
	if iI != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iJ {
		goto bJ
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iK
	if iK != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bJ:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iL
	if b4 != 0 {
		goto dK
	}
	i7 = iL
	i8 = 326
	goto bG
bw:
	it = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	cK = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(it))) = aw
	if cK == 0 {
		goto av
	}
	iu = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < iu {
		goto av
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = iv
	if iv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
av:
	if o == 0 {
		goto aw
	}
	iw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iw {
		goto aw
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ix
	if ix != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	if n == 0 {
		goto ax
	}
	iy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iy {
		goto ax
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iz
	if iz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	oW = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[225])))
	oX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(oX)+64))
	if iB != 0 {
		goto dG
	}
	oY = m.Env.PyObject_Call(m, k, iA, int32(0))
	a = m.M
	bg = oY
	goto as
dk:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto dL
	}
	nG = m.G15
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = m.Env.PyErr_GivenExceptionMatches(m, g9, nH)
	a = m.M
	if nI == 0 {
		goto bF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	ha = Fn9040(m, d1)
	a = m.M
	if ha == 0 {
		goto bF
	}
	aj = ha
	goto bx
dl:
	nM = m.Env.PyObject_GetAttr(m, aj, hb)
	a = m.M
	X = nM
	goto dm
dn:
	cD = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(X)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < hf {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = hf + 1
dM:
	hg = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < hg {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = hg + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	hh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hh {
		goto bK
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hi
	if hi != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bK:
	bY = cE
	bb = cD
	hj = 3
	hk = b + 52
	goto do
dq:
	G = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if G == 0 {
		u = d
		v = e
		w = al
		x = ak
		goto c
	}
	hC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hC {
		goto bL
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hD
	if hD != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bL:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d6
	n1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(n1)+112))
	bc = m.T0[d7].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	if bc == d6 {
		hF = d6
		goto dO
	}
	hE = m.T0[d7].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hE
	if hE != 0 {
		goto dP
	}
	hF = 1
dO:
	hG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hG {
		goto bM
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hH
	if hH != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bM:
	hI = 0
	n2 = Fn9134(m)
	a = m.M
	if n2 != 0 {
		u = d
		v = e
		w = hI
		x = ak
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hF
	hJ = m.G1
	if bc != 0 {
		goto dQ
	}
	hK = 24961
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hJ + hK
	n3 = m.G24
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = m.Env.PyErr_Format(m, n4, hJ+48057, b+32)
	a = m.M
	u = d
	v = e
	w = hI
	x = ak
	goto c
dS:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	hy = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hy {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = hy + 1
dT:
	d4 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d4
	hz = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < hz {
		d5 = b0
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = hz + 1
	d5 = b0
	goto bB
bA:
	if bZ < 3 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	nU = m.G1
	nV = m.G24
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = m.Env.PyErr_Format(m, nW, nU+94881, b)
	a = m.M
	u = d
	v = e
	w = al
	x = ak
	goto c
dp:
	hv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if hv == 2 {
		goto dS
	}
	bZ = hv
	goto bA
dU:
	d3 = 0
	if bZ < d3 {
		u = d
		v = e
		w = d3
		x = ak
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bZ
	hw = m.G1
	if bZ == 1 {
		goto dV
	}
	hx = 24961
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hw + hx
	nY = m.G24
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = m.Env.PyErr_Format(m, nZ, hw+48057, b+16)
	a = m.M
	u = d
	v = e
	w = d3
	x = ak
	goto c
dV:
	hx = 95378
	goto dW
dP:
	n6 = m.T0[d7].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	n7 = Fn9137(m, n6)
	a = m.M
	if 0 <= n7 {
		goto dX
	}
	u = d
	v = e
	w = G
	x = ak
	goto c
dQ:
	hK = 95378
	goto dR
dX:
	hL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hL {
		I = bc
		goto ap
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hM
	if hM != 0 {
		I = bc
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	I = bc
	goto ap
dt:
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV == 0 {
		goto bN
	}
	oa = m.G15
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = m.Env.PyErr_GivenExceptionMatches(m, hV, ob)
	a = m.M
	if oc != 0 {
		goto dY
	}
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hW
	bh = hW
	goto j
bN:
	d9 = Fn9040(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d9
	if d9 == 0 {
		bh = al
		goto j
	}
	aQ = d9
	goto dv
dY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bN
dw:
	og = m.Env.PyObject_GetAttr(m, aQ, hX)
	a = m.M
	g = og
	goto dx
dy:
	hZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hZ {
		goto bO
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h0
	if h0 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	oh = m.G33
	if b2 != oh {
		goto dZ
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oi = m.G33
	if h1 != oi {
		goto d0
	}
	pU = *(*float64)(unsafe.Add(a, uint32(h)+8))
	pV = *(*float64)(unsafe.Add(a, uint32(g)+8))
	if base.F64_eq(pU, pV) != 0 {
		goto f
	}
	j = 1
a:
	iq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iq {
		goto bP
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ir
	if ir != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bP:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = is
	if j == is {
		goto dH
	}
	em = h
	en = I
	goto bw
f:
	j = 0
	goto a
d1:
	oU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	oV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = base.B2i32(oU-oV != 0)
	goto a
g:
	ip = 0
	if ax < ip {
		bh = ip
		goto j
	}
	j = ax
	goto a
ay:
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
	ax = el
	goto g
k:
	ao = m.Env.PyObject_RichCompare(m, h, g, int32(3))
	a = m.M
	if ao == 0 {
		bh = al
		goto j
	}
	oP = m.G12
	if ao == oP {
		goto bQ
	}
	oQ = m.G11
	if ao == oQ {
		goto bQ
	}
	oR = m.G5
	if ao != oR {
		goto d2
	}
bQ:
	oS = m.G12
	cJ = base.B2i32(ao == oS)
d3:
	in = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < in {
		ax = cJ
		goto g
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = io
	if io != 0 {
		ax = cJ
		goto g
	}
	ek = ao
	el = cJ
	goto ay
dZ:
	oq = m.G34
	if b2 != oq {
		goto d4
	}
	if h == g {
		goto f
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	or = m.G34
	if h6 != or {
		goto d5
	}
	cH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cH != ed {
		goto d6
	}
	b3 = int32(uint32(cH) >> 3)
d7:
	if b3 != 0 {
		goto d8
	}
	j = 0
	goto a
d0:
	oj = m.G34
	if h1 != oj {
		goto k
	}
	ca = *(*float64)(unsafe.Add(a, uint32(h)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(ea) {
		goto d9
	}
	h2 = 1
	ok = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_eq(ca, base.F64_convert_i32_s(ok*(h2-ea&3))) != 0 {
		goto f
	}
	j = h2
	goto a
d9:
	eb = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(ca)<<1) {
		j = eb
		goto a
	}
	h3 = ea & 3
	if base.F64_ge(ca, float64(0)) == 0 {
		goto ea
	}
	ec = 1
	if uint32(ec) < uint32(h3) {
		j = ec
		goto a
	}
	if base.F64_lt(ca, float64(1.073741824e+09)) != 0 {
		j = ec
		goto a
	}
eb:
	am = m.Env.PyObject_RichCompare(m, h, g, int32(3))
	a = m.M
	if am == 0 {
		bh = al
		goto j
	}
	ol = m.G12
	if am == ol {
		goto bR
	}
	om = m.G11
	if am == om {
		goto bR
	}
	on = m.G5
	if am != on {
		goto ec
	}
bR:
	oo = m.G12
	cG = base.B2i32(am == oo)
ed:
	h4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < h4 {
		ax = cG
		goto g
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = h5
	if h5 == 0 {
		ek = am
		el = cG
		goto ay
	}
	ax = cG
	goto g
ea:
	if h3 == 0 {
		j = eb
		goto a
	}
	if base.F64_gt(ca, float64(-1.073741824e+09)) != 0 {
		j = eb
		goto a
	}
	goto eb
ec:
	op = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	cG = op
	goto ed
d4:
	oB = m.G20
	if b2 != oB {
		goto ee
	}
	if h == g {
		goto f
	}
	oC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oD = m.G20
	if oC != oD {
		goto k
	}
	oE = m.Env.PyUnicode_Equal(m, h, g)
	a = m.M
	j = base.B2i32(oE == 0)
	goto a
d5:
	ou = m.G33
	if h6 != ou {
		goto k
	}
	cb = *(*float64)(unsafe.Add(a, uint32(g)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(eh) {
		goto ef
	}
	ih = 1
	ov = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.F64_ne(cb, base.F64_convert_i32_s(ov*(ih-eh&3))) != 0 {
		j = ih
		goto a
	}
	goto f
d6:
	h7 = 3
	h8 = cH & h7
	if h8 != ed&h7 {
		j = 1
		goto a
	}
	h9 = 1
	ia = 3
	ib = int32(uint32(cH) >> (uint(ia) % 32))
	if base.B2i32(ib-int32(uint32(ed)>>(uint(ia)%32)) != 0)&base.B2i32(h8 != h9) != 0 {
		j = h9
		goto a
	}
	b3 = ib
	goto d7
d8:
	if b3 == 1 {
		goto d1
	}
	ic = b3 << 2
	id = 8
	ee = b3
	ef = g + ic + id
	eg = h + ic + id
eg:
	os = *(*int32)(unsafe.Add(a, uint32(eg)))
	ot = *(*int32)(unsafe.Add(a, uint32(ef)))
	ie = os - ot
	if uint32(ee) < 2 {
		goto eh
	}
	ig = -4
	if ie == 0 {
		ee = ee + -1
		ef = ef + ig
		eg = eg + ig
		goto eg
	}
eh:
	j = base.B2i32(ie != 0)
	goto a
ef:
	ei = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(cb)<<1) {
		j = ei
		goto a
	}
	ii = eh & 3
	if base.F64_ge(cb, float64(0)) == 0 {
		goto ei
	}
	ej = 1
	if uint32(ej) < uint32(ii) {
		j = ej
		goto a
	}
	if base.F64_lt(cb, float64(1.073741824e+09)) != 0 {
		j = ej
		goto a
	}
ej:
	an = m.Env.PyObject_RichCompare(m, h, g, int32(3))
	a = m.M
	if an == 0 {
		bh = al
		goto j
	}
	ow = m.G12
	if an == ow {
		goto bS
	}
	ox = m.G11
	if an == ox {
		goto bS
	}
	oy = m.G5
	if an != oy {
		goto ek
	}
bS:
	oz = m.G12
	cI = base.B2i32(an == oz)
el:
	ij = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ij {
		ax = cI
		goto g
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ik
	if ik == 0 {
		ek = an
		el = cI
		goto ay
	}
	ax = cI
	goto g
ei:
	if ii == 0 {
		j = ei
		goto a
	}
	if base.F64_gt(cb, float64(-1.073741824e+09)) != 0 {
		j = ei
		goto a
	}
	goto ej
ek:
	oA = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	cI = oA
	goto el
ee:
	oF = m.G35
	if b2 != oF {
		goto em
	}
	if h == g {
		goto f
	}
	il = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oG = m.G35
	if il != oG {
		goto en
	}
	oH = Fn9161(m, h, g)
	a = m.M
	j = oH
	goto a
em:
	oK = m.G36
	if b2 != oK {
		goto k
	}
	if h == g {
		goto f
	}
	im = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oL = m.G36
	if im != oL {
		goto eo
	}
	oM = Fn9163(m, h, g)
	a = m.M
	j = oM
	goto a
en:
	oI = m.G36
	if il != oI {
		goto k
	}
	oJ = Fn9162(m, h, g)
	a = m.M
	j = oJ
	goto a
eo:
	oN = m.G35
	if im != oN {
		goto k
	}
	oO = Fn9164(m, h, g)
	a = m.M
	j = oO
	goto a
d2:
	oT = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	cJ = oT
	goto d3
dJ:
	bd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iD {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = iD + 1
ep:
	iE = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iE {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = iE + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	eo = 3
	ep = b + 52
	iF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iF {
		ay = bd
		cL = eo
		cM = ep
		aR = be
		goto at
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iG
	if iG != 0 {
		ay = bd
		cL = eo
		cM = ep
		aR = be
		goto at
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	ay = bd
	cL = eo
	cM = ep
	aR = be
	goto at
dK:
	iM = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iM {
		goto bT
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iN
	if iN != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bT:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iO
	if o == iO {
		goto az
	}
	iP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iP {
		goto az
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iQ
	if iQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	if aw == 0 {
		goto aA
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iR {
		goto aA
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iS
	if iS != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aA:
	if n == 0 {
		goto aB
	}
	iT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iT {
		goto aB
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iU
	if iU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aB:
	o1 = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[225])))
	o2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(o2)+64))
	if iW != 0 {
		goto er
	}
	o3 = m.Env.PyObject_Call(m, k, iV, int32(0))
	a = m.M
	bf = o3
bU:
	iY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iY {
		goto bV
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iZ
	if iZ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bV:
	if bf != 0 {
		goto es
	}
	p = h
	q = I
	r = y
	goto b
er:
	o4 = m.G1
	o5 = m.Env.Py_EnterRecursiveCall(m, o4+12646)
	a = m.M
	if o5 != 0 {
		goto bW
	}
	iX = m.T0[iW].(func(*base.Module, int32, int32, int32) int32)(m, k, iV, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iX != 0 {
		bf = iX
		goto bU
	}
	o6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o6 != 0 {
		goto bW
	}
	o7 = m.G1
	o8 = m.G14
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	m.Env.PyErr_SetString(m, o9, o7+45831)
	a = m.M
bW:
	bf = 0
	goto bU
es:
	i0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if i0 <= 1073741823 {
		goto dE
	}
	ap = h
	aq = I
	goto i
dF:
	i4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < i4 {
		goto bX
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = i5
	if i5 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bX:
	b5 = em
	b6 = en
	b7 = y
	goto c7
c1:
	pi = m.G1
	pj = m.Env.Py_EnterRecursiveCall(m, pi+12646)
	a = m.M
	if pj != 0 {
		goto bY
	}
	jk = m.T0[jj].(func(*base.Module, int32, int32, int32) int32)(m, k, bm, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jk != 0 {
		J = jk
		goto bf
	}
	pk = m.Env.PyErr_Occurred(m)
	a = m.M
	if pk != 0 {
		goto bY
	}
	pl = m.G1
	pm = m.G14
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	m.Env.PyErr_SetString(m, pn, pl+45831)
	a = m.M
bY:
	J = 0
	goto bf
c2:
	ps = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	eq = ps
	goto c3
c4:
	if bj == 0 {
		goto aC
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jr {
		goto aC
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = js
	if js != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aC:
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jt
	if bk == jt {
		goto aD
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ju {
		goto aD
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jv
	if jv != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aD:
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jw
	if bl == jw {
		goto aE
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jx {
		goto aE
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jy
	if jy != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aE:
	jz = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	cQ = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = aw
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jA
	if cQ == jA {
		goto aF
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < jB {
		goto aF
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = jC
	if jC != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
aF:
	if o == 0 {
		goto aG
	}
	jD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jD {
		goto aG
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jE
	if jE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aG:
	if n == 0 {
		ap = B
		aq = C
		goto i
	}
	jF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jF {
		ap = B
		aq = C
		goto i
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jG
	if jG != 0 {
		ap = B
		aq = C
		goto i
	}
	jH = B
	jI = C
	jJ = n
	goto bt
c5:
	jV = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(jV <= 1073741823) {
		p = B
		q = C
		r = y
		goto b
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jW
	if jW != 0 {
		p = B
		q = C
		r = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = B
	q = C
	r = y
	goto b
c6:
	px = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	py = *(*int32)(unsafe.Add(a, uint32(px)+84))
	if -1 < py {
		goto s
	}
	if -1 < j7 {
		goto s
	}
	pz = *(*int32)(unsafe.Add(a, uint32(aS)+84))
	if pz&1073741824 == 0 {
		goto s
	}
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if pA&64 == 0 {
		goto s
	}
	es = *(*int32)(unsafe.Add(a, uint32(aS)+172))
	if es == 0 {
		goto et
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(es)+8))
	if j8 < 1 {
		goto r
	}
	et = es + 16
	j9 = j8
eu:
	pB = *(*int32)(unsafe.Add(a, uint32(et)))
	if pB == az {
		goto ab
	}
	ka = j9 + -1
	if ka == 0 {
		goto r
	}
	et = et + 4
	j9 = ka
	goto eu
s:
	pD = m.Env.PyErr_GivenExceptionMatches(m, aS, az)
	a = m.M
	ev = pD
	goto bk
et:
	eu = aS
ev:
	if eu == 0 {
		goto ew
	}
	kb = *(*int32)(unsafe.Add(a, uint32(eu)+128))
	if kb != az {
		eu = kb
		goto ev
	}
	goto ab
ew:
	pC = m.G18
	ev = base.B2i32(az == pC)
	goto bk
cr:
	if bs == 0 {
		goto aH
	}
	lm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lm {
		goto aH
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ln
	if ln != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aH:
	lo = 0
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = lo
	if bt == lo {
		goto aI
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < lp {
		goto aI
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = lq
	if lq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aI:
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = lr
	if bu == lr {
		goto aJ
	}
	ls = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ls {
		goto aJ
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = lt
	if lt != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aJ:
	lu = *(*int32)(unsafe.Add(a, uint32(br)+92))
	dw = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = b8
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = lv
	if dw == lv {
		goto aK
	}
	lw = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lw {
		goto aK
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = lx
	if lx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
aK:
	if Q == 0 {
		goto aL
	}
	ly = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ly {
		goto aL
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lz
	if lz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aL:
	if P == 0 {
		aV = f
		aW = K
		aX = L
		aY = N
		aZ = O
		a0 = R
		a1 = S
		goto h
	}
	lA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lA {
		aV = f
		aW = K
		aX = L
		aY = N
		aZ = O
		a0 = R
		a1 = S
		goto h
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lB
	if lB != 0 {
		aV = f
		aW = K
		aX = L
		aY = N
		aZ = O
		a0 = R
		a1 = S
		goto h
	}
	lC = f
	lD = K
	lE = L
	lF = N
	lG = O
	lH = P
	lI = R
	lJ = S
	goto a5
co:
	pI = m.G1
	pJ = m.Env.Py_EnterRecursiveCall(m, pI+12646)
	a = m.M
	if pJ != 0 {
		goto bZ
	}
	k7 = m.T0[k6].(func(*base.Module, int32, int32, int32) int32)(m, ar, aU, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if k7 != 0 {
		T = k7
		goto aX
	}
	pK = m.Env.PyErr_Occurred(m)
	a = m.M
	if pK != 0 {
		goto bZ
	}
	pL = m.G1
	pM = m.G14
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	m.Env.PyErr_SetString(m, pN, pL+45831)
	a = m.M
bZ:
	T = 0
	goto aX
cp:
	pS = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	ez = pS
	goto cq
}
