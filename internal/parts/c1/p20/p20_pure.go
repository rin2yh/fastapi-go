//go:build !arm64 && !amd64

package p20

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p19"
	"unsafe"
)

func Fn286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l1 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return l0
a:
	return c
b:
	d = m.Env.PyMethod_New(m, l0, l1)
	a = m.M
	c = d
	goto a
}
func Fn2156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var uQ, b, ku, ev, kv, uR, kw, kx, cM, uS, hk, uT, ky, kz, kA, kB int32
	var kC, h, kD, kE, uU, hl, uV, cN, kF, kG, uW, uX, uY, kH, aJ, uZ int32
	var u0, hm, hn, kI, kJ, kK, kL, cO, kM, cs, kN, kO, n, kP, kQ, kR int32
	var kS, ew, u1, kT, u2, kU, u3, u4, bD, N, u5, u6, u7, u8, kV, u9 int32
	var va, kW, C, i, kX, kY, c, P, k, R, kZ, o, U, ho, t, as int32
	var k0, vb, vc, k1, k2, k3, ex, at, vd, k4, aK, u, ey, hp, k5, k6 int32
	var aR, d, e, r, f, g, j, p, s, aA, ve, vf, k7, vg, hq, k8 int32
	var hr, k9, la, hs, ht, lb, lc, vh, vi, vj, ld, le, lf, vk, hu, vl int32
	var cP, lg, lh, vm, vn, vo, li, aL, vp, vq, cQ, cR, lj, lk, hv, hw int32
	var ll, lm, bE, aS, ez, eA, vr, ln, ct, lo, lp, lq, lr, vs, eB, ls int32
	var lt, lu, lv, vt, lw, vu, lx, vv, vw, v, hx, vx, vy, vz, vA, aT int32
	var vB, ly, vC, lz, vD, vE, bF, lA, lB, lC, lD, lE, vF, vG, hy, vH int32
	var vI, vJ, lF, vK, lG, vL, vM, aM, vN, lH, vO, lI, vP, vQ, eC, lJ int32
	var lK, A, lL, lM, lN, vR, lO, vS, lP, vT, vU, cu, eD, lQ, lR, vV int32
	var vW, bG, lS, vX, lT, vY, vZ, v0, v1, v2, lU, lV, v3, lW, v4, lX int32
	var v5, v6, aB, lY, lZ, l3, v7, v8, l4, aC, l5, hz, l6, l7, l8, l9 int32
	var ma, v9, wa, mb, mc, wb, wc, md, me, mf, mg, mh, wd, we, wf, wg int32
	var mi, mj, mk, wh, wi, eE, ml, mm, z, mn, wj, hA, wk, cS, mo, mp int32
	var wl, wm, wn, mq, aF, cv, wo, wp, hB, hC, mr, ms, mt, mu, cw, bH int32
	var mv, mw, wq, bI, mx, S, my, mz, mA, mB, mC, mD, mE, mF, hD, mG int32
	var mH, mI, mJ, wr, ws, mK, mL, eF, mM, wt, mN, hE, mO, mP, cT, wu int32
	var wv, ww, wx, hF, mQ, mR, mS, wy, wz, wA, eG, mT, hG, mU, mV, hH int32
	var mW, cU, cV, mX, mY, aw, mZ, m0, wB, hI, bJ, cW, m1, wC, wD, cX int32
	var m2, m3, m4, m5, m6, y, B, wE, wF, m7, wG, m8, wH, wI, aN, m9 int32
	var wJ, na, wK, nb, wL, wM, bK, nc, nd, ne, wN, wO, aG, cY, nf, ng int32
	var wP, wQ, wR, wS, nh, ni, eH, nj, nk, nl, nm, wT, wU, nn, no, np int32
	var eI, nq, wV, nr, hJ, H, eJ, ns, au, av, aD, wW, wX, nt, wY, hK int32
	var nu, hL, nv, nw, hM, hN, nx, ny, wZ, w0, w1, nz, nA, cx, I, nB int32
	var nC, nD, w2, w3, nE, w4, w5, w6, D, nF, nG, nH, nI, nJ, nK, nL int32
	var nM, hO, cy, nN, nO, nP, nQ, hP, cZ, nR, hQ, cz, hR, nS, nT, aH int32
	var nU, nV, nW, nX, w7, w8, w9, xa, xb, nY, xc, xd, cA, nZ, xe, n0 int32
	var n1, cB, n2, n3, hS, n4, xf, xg, xh, n5, n6, n7, n8, n9, oa, ob int32
	var oc, od, oe, hT, hU, hV, of, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, hW, hX, og, oh, oi, da, db, eK, oj, ok, ol, om, on, xi, oo int32
	var op, xj, xk, xl, eL, hY, hZ, h0, h1, h2, h3, eM, eN, h4, h5, h6 int32
	var oq, or, os, ot, ou, ov, ow, ox, oy, dc, oz, oA, oB, eO, oC, oD int32
	var dd, oE, oF, q, cC, oG, oH, bL, oI, oJ, xm, h7, xn, de, oK, oL int32
	var xo, xp, xq, oM, bM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, xr, oW int32
	var xs, oX, xt, xu, bN, oY, oZ, o0, o1, o2, xv, xw, xx, o3, o4, aO int32
	var o5, o6, df, w, o7, o8, o9, xy, h8, xz, dg, pa, pb, xA, xB, xC int32
	var pc, aP, xD, xE, h9, ia, pd, pe, pf, pg, cD, ph, bO, pi, xF, bP int32
	var pj, l, pk, pl, pm, pn, po, pp, pq, pr, ps, aU, pt, pu, pv, eP int32
	var pw, xG, px, py, aV, xH, xI, pz, pA, pB, pC, aW, pD, pE, xJ, dh int32
	var xK, xL, xM, xN, xO, cE, pF, pG, xP, eQ, di, eR, pH, ib, pI, pJ int32
	var pK, pL, pM, pN, pO, eS, pP, xQ, pQ, pR, bQ, xR, xS, pS, pT, pU int32
	var pV, aX, pW, pX, xT, dj, xU, xV, xW, xX, xY, aY, pY, pZ, ic, cF int32
	var dk, eT, p0, id, p1, p2, p3, p4, p5, p6, T, p7, p8, p9, qa, qb int32
	var xZ, x0, qc, qd, eU, qe, x1, qf, ie, qg, qh, dl, x2, x3, x4, x5 int32
	var ig, qi, qj, qk, x6, x7, x8, eV, ql, ih, qm, qn, ii, qo, dm, dn int32
	var qp, qq, ax, qr, qs, x9, ij, bR, do, qt, ya, yb, dp, qu, qv, qw int32
	var qx, qy, x, E, qz, qA, qB, qC, qD, yc, ik, yd, dq, qE, qF, ye int32
	var yf, yg, qG, aQ, yh, yi, il, im, qH, qI, qJ, qK, bS, cG, qL, qM int32
	var yj, yk, bT, qN, O, qO, qP, qQ, qR, qS, qT, qU, qV, qW, in, qX int32
	var qY, qZ, yl, io, ym, dr, q0, q1, q2, yn, yo, yp, ip, yq, ds, iq int32
	var q3, q4, yr, ys, yt, yu, yv, yw, aZ, q5, q6, yx, ir, yy, dt, q7 int32
	var q8, yz, yA, yB, q9, bU, ra, rb, rc, rd, re, rf, rg, yC, yD, cH int32
	var rh, ri, eW, yE, rj, rk, rl, yF, yG, rm, rn, ro, eX, yH, rp, yI int32
	var J, is, eY, F, G, aI, yJ, yK, rq, yL, it, rr, iu, rs, rt, iv int32
	var iw, ru, rv, yM, yN, yO, rw, rx, ry, rz, yP, rA, yQ, rB, yR, yS int32
	var bV, rC, yT, rD, rE, rF, a0, K, du, rG, yU, yV, rH, rI, eZ, rJ int32
	var yW, rK, ix, rL, rM, dv, yX, yY, yZ, y0, iy, rN, rO, rP, y1, y2 int32
	var y3, e0, rQ, iz, rR, iA, rS, rT, dw, dx, rU, rV, iB, ay, rW, rX int32
	var y4, iC, bW, dy, rY, y5, y6, cI, rZ, r0, r1, r2, r3, aE, Q, r4 int32
	var r5, r6, r7, iD, r8, r9, sa, y7, y8, cJ, sb, sc, sd, se, y9, sf int32
	var sg, sh, si, sj, za, sk, sl, zb, zc, zd, dz, dA, dB, dC, dD, dE int32
	var dF, sm, sn, so, sp, sq, sr, ss, dG, st, su, sv, sw, sx, sy, sz int32
	var sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM, e1, e2, e3 int32
	var e4, e5, e6, sN, sO, sP, sQ, sR, ze, sS, sT, zf, zg, zh, iE, e7 int32
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, az, iF, iG, sU int32
	var sV, sW, sX, sY, sZ, bX, bY, fk, fl, s0, s1, s2, s3, s4, s5, s6 int32
	var s7, s8, s9, ta, tb, tc, td, te, tf, tg, dH, iH, iI, iJ, iK, iL int32
	var iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1 int32
	var i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh int32
	var ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, th, fm, fn, cK, fo, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF int32
	var fG, fH, fI, fJ, fK, ti, tj, js, jt, ju, jv, jw, jx, jy, jz, jA int32
	var jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ int32
	var tk, tl, tm, tn, to, dI, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, jR, jS, jT int32
	var jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, tB, tC, tD, tE, tF, tG int32
	var tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, tS, j4, tT, tU int32
	var tV, tW, cL, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, tX int32
	var tY, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, tZ, t0, cq, f2, f3, f4, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn int32
	var gp, gq, gr, t1, t2, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf int32
	var kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, gs, gt int32
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, gO, gP, gQ, t3, t4, gR, gS, gT, gU, gV, gW, gX int32
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, cr, hc int32
	var hd, t5, t6, he, hf, hg, L, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, t7, t8 int32
	var t9, eb, ec, hh, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo int32
	var ep, eq, er, es, et, eu, ua, ub, uc, ud, ue, uf, ug, uh, ui, uj int32
	var uk, ul, um, un, uo, up, uq, ur, us, ut, uu, uv, uw, ux, uy, uz int32
	var uA, uB, uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP int32
	var hi, hj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = uS, v1, wx, wA, xb, xl, xH, xR, x5, x8, yw, y0, y3, zd, zh
	uQ = m.G0
	b = uQ - 224
	m.G0 = b
	ku = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[0])))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[1])))
	if kv < 1 {
		goto aF
	}
	uR = *(*int32)(unsafe.Add(a, uint32(ev)+16))
	if uR != 12 {
		goto aF
	}
	kw = m.G1
	kx = kv + -1
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[1]))) = kx
	cM = *(*int32)(unsafe.Add(a, uint32(kw+826084+kx<<2)+3752))
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(cM))) = 0
	uS = m.Env.PyObject_Init(m, cM, ev)
	a = m.M
	m.Env.PyObject_GC_Track(m, cM)
	a = m.M
	h = cM
cG:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2
	kD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kD {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = kD + 1
cH:
	kE = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[2])))
	hl = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[3])))
	uV = *(*int32)(unsafe.Add(a, uint32(hl)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, uU, hl, uV)
	a = m.M
	if cN == 0 {
		goto cI
	}
	kF = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kF {
		aJ = cN
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = kF + 1
	aJ = cN
aG:
	uZ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	u0 = m.G21
	if uZ == u0 {
		goto cJ
	}
	cO = aJ
	kM = b + 196
	cs = 0
	kN = -2147483647
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cs
	kO = 0
	n = Fn1802(m, cO, kM, kN, kO)
	a = m.M
	if cs == kO {
		goto B
	}
	kP = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kP {
		goto B
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kQ
	if kQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
B:
	kR = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kR {
		goto aH
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kS
	if kS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aH:
	ew = 0
	if n != 0 {
		goto cL
	}
	he = ew
	hf = h
	hg = 1009
C:
	L = 0
	V = b
	W = L
	X = he
	Y = hf
	Z = hg
	aa = L
	ab = L
	ac = L
	ad = L
	ae = L
	af = L
	ag = L
	ah = L
	ai = L
	aj = L
	ak = L
	al = L
	am = L
	an = L
	ao = L
	ap = L
	aq = L
	ar = L
a:
	t7 = m.G1
	Fn1806(m, t7+20079, Z, t7+2056)
	a = m.M
	t8 = 0
	t9 = V
	eb = W
	ec = X
	hh = Y
	ed = aa
	ee = ab
	ef = ac
	eg = ad
	eh = ae
	ei = af
	ej = ag
	ek = ah
	el = ai
	em = aj
	en = ak
	eo = al
	ep = am
	eq = an
	er = ao
	es = ap
	et = aq
	eu = ar
cM:
	if ed == 0 {
		goto D
	}
	ua = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < ua {
		goto D
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = ub
	if ub != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
D:
	if eu == 0 {
		goto E
	}
	uc = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < uc {
		goto E
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = ud
	if ud != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
E:
	if et == 0 {
		goto F
	}
	ue = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < ue {
		goto F
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = uf
	if uf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
F:
	if es == 0 {
		goto G
	}
	ug = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < ug {
		goto G
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = uh
	if uh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
G:
	if er == 0 {
		goto H
	}
	ui = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ui {
		goto H
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = uj
	if uj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
H:
	if eq == 0 {
		goto I
	}
	uk = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < uk {
		goto I
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = ul
	if ul != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
I:
	if ep == 0 {
		goto J
	}
	um = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < um {
		goto J
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = un
	if un != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
J:
	if eo == 0 {
		goto K
	}
	uo = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < uo {
		goto K
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = up
	if up != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
K:
	if en == 0 {
		goto L
	}
	uq = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < uq {
		goto L
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = ur
	if ur != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
L:
	if em == 0 {
		goto M
	}
	us = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < us {
		goto M
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = ut
	if ut != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
M:
	if el == 0 {
		goto N
	}
	uu = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < uu {
		goto N
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = uv
	if uv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
N:
	if ek == 0 {
		goto O
	}
	uw = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < uw {
		goto O
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = ux
	if ux != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
O:
	if ej == 0 {
		goto P
	}
	uy = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < uy {
		goto P
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = uz
	if uz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
P:
	if ei == 0 {
		goto Q
	}
	uA = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < uA {
		goto Q
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = uB
	if uB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
Q:
	if eh == 0 {
		goto R
	}
	uC = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < uC {
		goto R
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = uD
	if uD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
R:
	if eg == 0 {
		goto S
	}
	uE = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < uE {
		goto S
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = uF
	if uF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
S:
	if ef == 0 {
		goto T
	}
	uG = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < uG {
		goto T
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = uH
	if uH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
T:
	if ee == 0 {
		goto U
	}
	uI = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < uI {
		goto U
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = uJ
	if uJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
U:
	if eb == 0 {
		goto V
	}
	uK = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < uK {
		goto V
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = uL
	if uL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
V:
	if ec == 0 {
		goto W
	}
	uM = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < uM {
		goto W
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = uN
	if uN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
W:
	uO = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < uO {
		goto aI
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = uP
	if uP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
aI:
	m.G0 = t9 + 224
	return t8
aF:
	hk = 0
	uT = *(*int32)(unsafe.Add(a, uint32(ev)+152))
	ky = m.T0[uT].(func(*base.Module, int32, int32) int32)(m, ev, hk)
	a = m.M
	if ky != 0 {
		h = ky
		goto cG
	}
	kz = 1004
	kA = m.G5
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < kB {
		he = hk
		hf = kA
		hg = kz
		goto C
	}
	kC = m.G5
	*(*int32)(unsafe.Add(a, uint32(kC))) = kB + 1
	he = hk
	hf = kC
	hg = kz
	goto C
aJ:
	he = 0
	hf = h
	hg = 1009
	goto C
cI:
	kG = m.Env.PyErr_Occurred(m)
	a = m.M
	if kG == 0 {
		goto cN
	}
	uW = m.G15
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = m.Env.PyErr_GivenExceptionMatches(m, kG, uX)
	a = m.M
	if uY == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	kH = Fn1813(m, hl)
	a = m.M
	if kH == 0 {
		goto aJ
	}
	aJ = kH
	goto aG
cJ:
	hm = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	kI = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < kI {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(hn))) = kI + 1
cO:
	kJ = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < kJ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(hm))) = kJ + 1
cP:
	kK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kK {
		goto aK
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kL
	if kL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aK:
	cO = hm
	kM = b + 192
	cs = hn
	kN = 2
	goto cK
cL:
	u1 = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[4])))
	u2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(u2)+72))
	if kU == 0 {
		goto cQ
	}
	u3 = m.T0[kU].(func(*base.Module, int32, int32) int32)(m, l0, kT)
	a = m.M
	bD = u3
cR:
	if bD != 0 {
		goto cS
	}
	N = 0
	V = b
	W = N
	X = ew
	Y = h
	Z = 1011
	aa = n
	ab = N
	ac = N
	ad = N
	ae = N
	af = N
	ag = N
	ah = N
	ai = N
	aj = N
	ak = N
	al = N
	am = N
	an = N
	ao = N
	ap = N
	aq = N
	ar = N
	goto a
cQ:
	u4 = m.Env.PyObject_GetAttr(m, l0, kT)
	a = m.M
	bD = u4
	goto cR
cS:
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[5])))
	u7 = m.Env.PyObject_GetOptionalAttr(m, bD, u6, b+192)
	a = m.M
	if u7 != 0 {
		goto cT
	}
	u8 = m.G12
	kV = *(*int32)(unsafe.Add(a, uint32(u8)))
	if 1073741823 < kV {
		goto cU
	}
	u9 = m.G12
	*(*int32)(unsafe.Add(a, uint32(u9))) = kV + 1
cU:
	va = m.G12
	i = va
cV:
	kX = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kX {
		goto aL
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = kY
	if kY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aL:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto cW
	}
	P = 0
	V = b
	W = P
	X = ew
	Y = h
	Z = 1013
	aa = n
	ab = P
	ac = P
	ad = P
	ae = P
	af = P
	ag = P
	ah = P
	ai = P
	aj = P
	ak = P
	al = P
	am = P
	an = P
	ao = P
	ap = P
	aq = P
	ar = i
	goto a
k:
	if cr == 0 {
		goto X
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < t5 {
		goto X
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = t6
	if t6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
X:
	V = gR
	W = hc
	X = hd
	Y = gS
	Z = gT
	aa = gU
	ab = gV
	ac = gW
	ad = gX
	ae = gY
	af = gZ
	ag = g0
	ah = g1
	ai = g2
	aj = g3
	ak = g4
	al = g5
	am = g6
	an = g7
	ao = g8
	ap = g9
	aq = ha
	ar = hb
	goto a
aM:
	t3 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < t3 {
		gR = gs
		gS = gu
		gT = gv
		gU = gw
		gV = gx
		gW = gy
		gX = gz
		gY = gA
		gZ = gB
		g0 = gC
		g1 = gD
		g2 = gE
		g3 = gF
		g4 = gG
		g5 = gH
		g6 = gI
		g7 = gJ
		g8 = gK
		g9 = gL
		ha = gM
		hb = gN
		cr = gO
		hc = gP
		hd = gQ
		goto k
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = t4
	if t4 != 0 {
		gR = gs
		gS = gu
		gT = gv
		gU = gw
		gV = gx
		gW = gy
		gX = gz
		gY = gA
		gZ = gB
		g0 = gC
		g1 = gD
		g2 = gE
		g3 = gF
		g4 = gG
		g5 = gH
		g6 = gI
		g7 = gJ
		g8 = gK
		g9 = gL
		ha = gM
		hb = gN
		cr = gO
		hc = gP
		hd = gQ
		goto k
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
	gR = gs
	gS = gu
	gT = gv
	gU = gw
	gV = gx
	gW = gy
	gX = gz
	gY = gA
	gZ = gB
	g0 = gC
	g1 = gD
	g2 = gE
	g3 = gF
	g4 = gG
	g5 = gH
	g6 = gI
	g7 = gJ
	g8 = gK
	g9 = gL
	ha = gM
	hb = gN
	cr = gO
	hc = gP
	hd = gQ
	goto k
aN:
	if j6 == 0 {
		gR = j5
		gS = j7
		gT = j8
		gU = j9
		gV = ka
		gW = kb
		gX = kc
		gY = kd
		gZ = ke
		g0 = kf
		g1 = kg
		g2 = kh
		g3 = ki
		g4 = kj
		g5 = kk
		g6 = kl
		g7 = km
		g8 = kn
		g9 = ko
		ha = kp
		hb = kq
		cr = kr
		hc = ks
		hd = kt
		goto k
	}
	gs = j5
	gt = j6
	gu = j7
	gv = j8
	gw = j9
	gx = ka
	gy = kb
	gz = kc
	gA = kd
	gB = ke
	gC = kf
	gD = kg
	gE = kh
	gF = ki
	gG = kj
	gH = kk
	gI = kl
	gJ = km
	gK = kn
	gL = ko
	gM = kp
	gN = kq
	gO = kr
	gP = ks
	gQ = kt
	goto aM
l:
	if cq == 0 {
		goto Y
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < t1 {
		goto Y
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = t2
	if t2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
Y:
	j5 = f2
	j6 = f3
	j7 = f4
	j8 = f5
	j9 = f7
	ka = f8
	kb = f9
	kc = ga
	kd = gb
	ke = gc
	kf = gd
	kg = ge
	kh = gf
	ki = gg
	kj = gh
	kk = gn
	kl = f6
	km = gi
	kn = gj
	ko = gk
	kp = gl
	kq = gm
	kr = gp
	ks = gq
	kt = gr
	goto aN
f:
	tZ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < tZ {
		cq = bZ
		f2 = b0
		f3 = b1
		f4 = b2
		f5 = b3
		f6 = b4
		f7 = b5
		f8 = b6
		f9 = b7
		ga = b8
		gb = b9
		gc = ca
		gd = cb
		ge = cc
		gf = cd
		gg = ce
		gh = cf
		gi = cg
		gj = ch
		gk = ci
		gl = cj
		gm = ck
		gn = cl
		gp = cm
		gq = co
		gr = cp
		goto l
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = t0
	if t0 != 0 {
		cq = bZ
		f2 = b0
		f3 = b1
		f4 = b2
		f5 = b3
		f6 = b4
		f7 = b5
		f8 = b6
		f9 = b7
		ga = b8
		gb = b9
		gc = ca
		gd = cb
		ge = cc
		gf = cd
		gg = ce
		gh = cf
		gi = cg
		gj = ch
		gk = ci
		gl = cj
		gm = ck
		gn = cl
		gp = cm
		gq = co
		gr = cp
		goto l
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	cq = bZ
	f2 = b0
	f3 = b1
	f4 = b2
	f5 = b3
	f6 = b4
	f7 = b5
	f8 = b6
	f9 = b7
	ga = b8
	gb = b9
	gc = ca
	gd = cb
	ge = cc
	gf = cd
	gg = ce
	gh = cf
	gi = cg
	gj = ch
	gk = ci
	gl = cj
	gm = ck
	gn = cl
	gp = cm
	gq = co
	gr = cp
	goto l
c:
	if bA == 0 {
		cq = bc
		f2 = bd
		f3 = be
		f4 = bf
		f5 = bg
		f6 = bh
		f7 = bi
		f8 = bj
		f9 = bk
		ga = bl
		gb = bm
		gc = bn
		gd = bo
		ge = bp
		gf = bq
		gg = br
		gh = bs
		gi = bt
		gj = bu
		gk = bv
		gl = bw
		gm = bx
		gn = by
		gp = bz
		gq = bB
		gr = bC
		goto l
	}
	bZ = bc
	b0 = bd
	b1 = be
	b2 = bf
	b3 = bg
	b4 = bh
	b5 = bi
	b6 = bj
	b7 = bk
	b8 = bl
	b9 = bm
	ca = bn
	cb = bo
	cc = bp
	cd = bq
	ce = br
	cf = bs
	cg = bt
	ch = bu
	ci = bv
	cj = bw
	ck = bx
	cl = by
	cm = bz
	cn = bA
	co = bB
	cp = bC
	goto f
Z:
	tX = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < tX {
		bc = dJ
		bd = dK
		be = dL
		bf = dN
		bg = dO
		bh = dP
		bi = dQ
		bj = dR
		bk = dS
		bl = dT
		bm = dU
		bn = dV
		bo = dW
		bp = dX
		bq = dY
		br = dZ
		bs = d0
		bt = d1
		bu = d2
		bv = d3
		bw = d4
		bx = d5
		by = d6
		bz = d7
		bA = d8
		bB = d9
		bC = ea
		goto c
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = tY
	if tY != 0 {
		bc = dJ
		bd = dK
		be = dL
		bf = dN
		bg = dO
		bh = dP
		bi = dQ
		bj = dR
		bk = dS
		bl = dT
		bm = dU
		bn = dV
		bo = dW
		bp = dX
		bq = dY
		br = dZ
		bs = d0
		bt = d1
		bu = d2
		bv = d3
		bw = d4
		bx = d5
		by = d6
		bz = d7
		bA = d8
		bB = d9
		bC = ea
		goto c
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
	bc = dJ
	bd = dK
	be = dL
	bf = dN
	bg = dO
	bh = dP
	bi = dQ
	bj = dR
	bk = dS
	bl = dT
	bm = dU
	bn = dV
	bo = dW
	bp = dX
	bq = dY
	br = dZ
	bs = d0
	bt = d1
	bu = d2
	bv = d3
	bw = d4
	bx = d5
	by = d6
	bz = d7
	bA = d8
	bB = d9
	bC = ea
	goto c
aO:
	cL = 0
	dJ = tT
	dK = b
	dL = tU
	dM = bL
	dN = h
	dO = tV
	dP = q
	dQ = n
	dR = cL
	dS = cL
	dT = cL
	dU = cL
	dV = d
	dW = e
	dX = r
	dY = f
	dZ = g
	d0 = j
	d1 = t
	d2 = o
	d3 = k
	d4 = c
	d5 = i
	d6 = p
	d7 = tW
	d8 = u
	d9 = cL
	ea = cL
	goto Z
aP:
	j4 = 0
	tT = j4
	tU = j4
	tV = 1020
	tW = j4
	goto aO
m:
	tS = 0
	bZ = fL
	b0 = b
	b1 = tS
	b2 = h
	b3 = fM
	b4 = fN
	b5 = n
	b6 = fO
	b7 = fP
	b8 = fQ
	b9 = fR
	ca = fS
	cb = fT
	cc = fU
	cd = fV
	ce = fW
	cf = fX
	cg = t
	ch = o
	ci = k
	cj = c
	ck = i
	cl = fY
	cm = tS
	cn = fZ
	co = f0
	cp = f1
	goto f
aQ:
	tR = 0
	fL = tR
	fM = tC
	fN = tD
	fO = tE
	fP = tF
	fQ = tG
	fR = tH
	fS = tI
	fT = tJ
	fU = tK
	fV = tL
	fW = tM
	fX = tN
	fY = tO
	fZ = tP
	f0 = tQ
	f1 = tR
	goto m
aa:
	tB = 0
	tC = jR
	tD = jS
	tE = tB
	tF = jT
	tG = jU
	tH = jV
	tI = jW
	tJ = jX
	tK = jY
	tL = jZ
	tM = j0
	tN = j1
	tO = j2
	tP = j3
	tQ = tB
	goto aQ
aR:
	jR = tp
	jS = tq
	jT = 0
	jU = tr
	jV = ts
	jW = tt
	jX = tu
	jY = tv
	jZ = tw
	j0 = tx
	j1 = ty
	j2 = tz
	j3 = tA
	goto aa
b:
	tp = a1
	tq = a2
	tr = 0
	ts = a3
	tt = a4
	tu = a5
	tv = a6
	tw = a7
	tx = a8
	ty = a9
	tz = ba
	tA = bb
	goto aR
aS:
	dI = 0
	fL = tk
	fM = tl
	fN = q
	fO = dI
	fP = dI
	fQ = dI
	fR = tm
	fS = d
	fT = e
	fU = r
	fV = f
	fW = g
	fX = tn
	fY = to
	fZ = u
	f0 = dI
	f1 = dI
	goto m
aT:
	a1 = 1023
	a2 = q
	a3 = 0
	a4 = d
	a5 = e
	a6 = r
	a7 = f
	a8 = g
	a9 = j
	ba = w
	bb = u
	goto b
aU:
	if ju == 0 {
		bc = js
		bd = b
		be = jt
		bf = h
		bg = jv
		bh = jw
		bi = n
		bj = jx
		bk = jy
		bl = jz
		bm = jA
		bn = jB
		bo = jC
		bp = jD
		bq = jE
		br = jF
		bs = jG
		bt = jH
		bu = jI
		bv = jJ
		bw = jK
		bx = jL
		by = jM
		bz = jN
		bA = jO
		bB = jP
		bC = jQ
		goto c
	}
	dJ = js
	dK = b
	dL = jt
	dM = ju
	dN = h
	dO = jv
	dP = jw
	dQ = n
	dR = jx
	dS = jy
	dT = jz
	dU = jA
	dV = jB
	dW = jC
	dX = jD
	dY = jE
	dZ = jF
	d0 = jG
	d1 = jH
	d2 = jI
	d3 = jJ
	d4 = jK
	d5 = jL
	d6 = jM
	d7 = jN
	d8 = jO
	d9 = jP
	ea = jQ
	goto Z
n:
	ti = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ti {
		goto aV
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = tj
	if tj != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aV:
	js = fm
	jt = fn
	ju = fo
	jv = fp
	jw = fr
	jx = fq
	jy = fI
	jz = fs
	jA = ft
	jB = fu
	jC = fv
	jD = fw
	jE = fx
	jF = fy
	jG = fz
	jH = fC
	jI = fD
	jJ = fE
	jK = fF
	jL = fG
	jM = fH
	jN = fB
	jO = fK
	jP = fJ
	jQ = fA
	goto aU
ab:
	th = 0
	fm = i4
	fn = th
	cK = i5
	fo = i6
	fp = i7
	fq = i8
	fr = i9
	fs = ja
	ft = jb
	fu = jc
	fv = jd
	fw = je
	fx = jf
	fy = jg
	fz = jh
	fA = ji
	fB = th
	fC = jj
	fD = jk
	fE = jl
	fF = jm
	fG = jn
	fH = jo
	fI = jp
	fJ = jq
	fK = jr
	goto n
ac:
	i4 = 0
	i5 = iH
	i6 = iI
	i7 = iJ
	i8 = iK
	i9 = iL
	ja = iM
	jb = iN
	jc = iO
	jd = iP
	je = iQ
	jf = iR
	jg = iS
	jh = iT
	ji = iU
	jj = iV
	jk = iW
	jl = iX
	jm = iY
	jn = iZ
	jo = i0
	jp = i1
	jq = i2
	jr = i3
	goto ab
cT:
	kW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if kW != 0 {
		i = kW
		goto cV
	}
	C = 0
	iH = bD
	iI = C
	iJ = 1010
	iK = C
	iL = C
	iM = C
	iN = C
	iO = C
	iP = C
	iQ = C
	iR = C
	iS = C
	iT = C
	iU = C
	iV = C
	iW = C
	iX = C
	iY = C
	iZ = C
	i0 = C
	i1 = C
	i2 = C
	i3 = C
	goto ac
cW:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		R = 0
		V = b
		W = R
		X = ew
		Y = h
		Z = 1014
		aa = n
		ab = R
		ac = R
		ad = R
		ae = R
		af = R
		ag = R
		ah = R
		ai = R
		aj = R
		ak = R
		al = R
		am = R
		an = R
		ao = R
		ap = R
		aq = c
		ar = i
		goto a
	}
	kZ = 0
	o = m.Env.PySet_New(m, kZ)
	a = m.M
	if o == 0 {
		U = 0
		V = b
		W = U
		X = kZ
		Y = h
		Z = 1016
		aa = n
		ab = U
		ac = U
		ad = U
		ae = U
		af = U
		ag = U
		ah = U
		ai = U
		aj = U
		ak = U
		al = U
		am = U
		an = U
		ao = U
		ap = k
		aq = c
		ar = i
		goto a
	}
	ho = 0
	t = m.Env.PySet_New(m, ho)
	a = m.M
	if t == 0 {
		as = 0
		V = b
		W = as
		X = ho
		Y = h
		Z = 1017
		aa = n
		ab = as
		ac = as
		ad = as
		ae = as
		af = as
		ag = as
		ah = as
		ai = as
		aj = as
		ak = as
		al = as
		am = as
		an = as
		ao = o
		ap = k
		aq = c
		ar = i
		goto a
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vb = m.G30
	if k0 == vb {
		goto cX
	}
	vc = m.G31
	if k0 != vc {
		goto cY
	}
cX:
	k1 = 0
	k2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < k2 {
		u = n
		ey = k1
		hp = k1
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = k2 + 1
	k3 = 0
	u = n
	ey = k3
	hp = k3
aW:
	k5 = b + 196
	k6 = b + 192 | 4
	aR = 0
	d = aR
	e = aR
	r = aR
	f = aR
	g = aR
	j = aR
	p = aR
	s = aR
	aA = hp
g:
	if ey != 0 {
		goto cZ
	}
	ve = *(*int32)(unsafe.Add(a, uint32(u)+4))
	vf = m.G30
	k7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ve != vf {
		goto c0
	}
	if k7 <= aA {
		goto o
	}
	vg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(vg+aA<<2)))
	k8 = *(*int32)(unsafe.Add(a, uint32(hq)))
	if k8 < 1073741824 {
		la = k8
		hs = hq
		goto aX
	}
	ht = hq
aY:
	q = ht
	cC = aA + 1
c1:
	if s == 0 {
		goto ad
	}
	oG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < oG {
		goto ad
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = oH
	if oH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	oI = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < oI {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = oI + 1
c2:
	oJ = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[2])))
	h7 = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[6])))
	xn = *(*int32)(unsafe.Add(a, uint32(h7)+12))
	de = m.Env.X_PyDict_GetItem_KnownHash(m, xm, h7, xn)
	a = m.M
	if de == 0 {
		goto c3
	}
	oK = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < oK {
		bM = de
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = oK + 1
	bM = de
aZ:
	oN = m.Env.PyObject_IsInstance(m, bL, bM)
	a = m.M
	if oN != -1 {
		goto c4
	}
	oO = 0
	tT = bM
	tU = oO
	tV = 1020
	tW = oO
	goto aO
cY:
	ex = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if ex == 0 {
		at = 0
		V = b
		W = at
		X = ho
		Y = h
		Z = 1019
		aa = n
		ab = at
		ac = at
		ad = at
		ae = at
		af = at
		ag = at
		ah = at
		ai = at
		aj = at
		ak = at
		al = at
		am = at
		an = t
		ao = o
		ap = k
		aq = c
		ar = i
		goto a
	}
	vd = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(vd)+112))
	if k4 != 0 {
		u = ex
		ey = k4
		hp = -1
		goto aW
	}
	aK = 0
	a1 = 1019
	a2 = aK
	a3 = aK
	a4 = aK
	a5 = aK
	a6 = aK
	a7 = aK
	a8 = aK
	a9 = aK
	ba = aK
	bb = ex
	goto b
a0:
	dH = 0
	iH = s8
	iI = dH
	iJ = s9
	iK = dH
	iL = q
	iM = ta
	iN = tb
	iO = tc
	iP = td
	iQ = te
	iR = tf
	iS = tg
	iT = l
	iU = dH
	iV = t
	iW = o
	iX = k
	iY = c
	iZ = i
	i0 = w
	i1 = dH
	i2 = dH
	i3 = u
	goto ac
a1:
	s8 = s0
	s9 = s1
	ta = 0
	tb = s2
	tc = s3
	td = s4
	te = s5
	tf = s6
	tg = s7
	goto a0
p:
	a1 = fk
	a2 = q
	a3 = fl
	a4 = d
	a5 = e
	a6 = r
	a7 = f
	a8 = g
	a9 = l
	ba = w
	bb = u
	goto b
a2:
	bY = 0
	i4 = aY
	i5 = cF
	i6 = bY
	i7 = 1028
	i8 = bY
	i9 = q
	ja = bY
	jb = bY
	jc = d
	jd = e
	je = r
	jf = f
	jg = g
	jh = l
	ji = bY
	jj = t
	jk = o
	jl = k
	jm = c
	jn = i
	jo = w
	jp = bY
	jq = bY
	jr = u
	goto ab
a3:
	bX = 0
	bZ = bX
	b0 = b
	b1 = sU
	b2 = h
	b3 = sV
	b4 = q
	b5 = n
	b6 = bX
	b7 = bX
	b8 = bX
	b9 = sW
	ca = d
	cb = e
	cc = sX
	cd = sY
	ce = sZ
	cf = l
	cg = t
	ch = o
	ci = k
	cj = c
	ck = i
	cl = w
	cm = bX
	cn = u
	co = bX
	cp = bX
	goto f
ae:
	sU = T
	sV = iF
	sW = iG
	sX = r
	sY = f
	sZ = g
	goto a3
af:
	az = 0
	if e9 == az {
		bc = e7
		bd = b
		be = e8
		bf = h
		bg = fa
		bh = fb
		bi = n
		bj = az
		bk = az
		bl = fc
		bm = fd
		bn = d
		bo = e
		bp = fe
		bq = ff
		br = fg
		bs = fh
		bt = t
		bu = o
		bv = k
		bw = c
		bx = i
		by = fi
		bz = az
		bA = fj
		bB = az
		bC = az
		goto c
	}
	fm = e7
	fn = e8
	cK = e9
	fo = az
	fp = fa
	fq = az
	fr = fb
	fs = fc
	ft = fd
	fu = d
	fv = e
	fw = fe
	fx = ff
	fy = fg
	fz = fh
	fA = az
	fB = az
	fC = t
	fD = o
	fE = k
	fF = c
	fG = i
	fH = fi
	fI = az
	fJ = az
	fK = fj
	goto n
a4:
	sQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < sQ {
		goto a5
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = sR
	if sR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a5:
	ze = Fn2077(m)
	a = m.M
	if ze != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = sP
	sS = m.G1
	if bR != 0 {
		goto c6
	}
	sT = 24961
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = sS + sT
	zf = m.G24
	zg = *(*int32)(unsafe.Add(a, uint32(zf)))
	zh = m.Env.PyErr_Format(m, zg, sS+48057, b+96)
	a = m.M
c5:
	iE = 0
	e7 = iE
	e8 = 0
	e9 = bR
	fa = 1028
	fb = q
	fc = iE
	fd = iE
	fe = r
	ff = f
	fg = g
	fh = l
	fi = w
	fj = u
	goto af
a6:
	a1 = 1033
	a2 = q
	a3 = 0
	a4 = d
	a5 = e
	a6 = r
	a7 = x
	a8 = E
	a9 = l
	ba = w
	bb = u
	goto b
a7:
	a1 = sN
	a2 = q
	a3 = sO
	a4 = d
	a5 = e
	a6 = O
	a7 = x
	a8 = E
	a9 = l
	ba = w
	bb = u
	goto b
q:
	sN = e6
	sO = 0
	goto a7
a8:
	sU = aZ
	sV = 1036
	sW = 0
	sX = O
	sY = x
	sZ = E
	goto a3
r:
	s0 = e1
	s1 = e2
	s2 = e3
	s3 = e4
	s4 = e5
	s5 = O
	s6 = x
	s7 = E
	goto a1
a9:
	sM = 0
	fm = sM
	fn = st
	cK = su
	fo = sv
	fp = sw
	fq = sx
	fr = sy
	fs = sz
	ft = sA
	fu = sB
	fv = sC
	fw = sD
	fx = sE
	fy = sF
	fz = sG
	fA = sH
	fB = sM
	fC = t
	fD = o
	fE = k
	fF = c
	fG = i
	fH = sI
	fI = sJ
	fJ = sK
	fK = sL
	goto n
ba:
	dG = 0
	st = sm
	su = sn
	sv = dG
	sw = so
	sx = dG
	sy = q
	sz = sp
	sA = sq
	sB = sr
	sC = ss
	sD = O
	sE = x
	sF = E
	sG = l
	sH = dG
	sI = w
	sJ = dG
	sK = dG
	sL = u
	goto a9
h:
	sm = dA
	sn = dB
	so = dC
	sp = 0
	sq = dD
	sr = dE
	ss = dF
	goto ba
c8:
	si = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < si {
		goto bb
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = sj
	if sj != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bb:
	za = Fn2077(m)
	a = m.M
	if za != 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sh
	sk = m.G1
	if bW != 0 {
		goto da
	}
	sl = 24961
db:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sk + sl
	zb = m.G24
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	zd = m.Env.PyErr_Format(m, zc, sk+48057, b+48)
	a = m.M
c9:
	dz = 0
	iH = J
	iI = bW
	iJ = iB
	iK = dz
	iL = q
	iM = dz
	iN = 0
	iO = F
	iP = G
	iQ = O
	iR = x
	iS = E
	iT = l
	iU = dz
	iV = t
	iW = o
	iX = k
	iY = c
	iZ = i
	i0 = w
	i1 = dz
	i2 = dz
	i3 = u
	goto ac
d:
	if p == 0 {
		goto ag
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < o7 {
		goto ag
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = o8
	if o8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	o9 = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[2])))
	h8 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[7])))
	xz = *(*int32)(unsafe.Add(a, uint32(h8)+12))
	dg = m.Env.X_PyDict_GetItem_KnownHash(m, xy, h8, xz)
	a = m.M
	if dg == 0 {
		goto dc
	}
	pa = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < pa {
		aP = dg
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = pa + 1
	aP = dg
bc:
	xD = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	xE = m.G21
	if xD == xE {
		goto dd
	}
	cD = aP
	ph = -2147483647
	bO = 0
	pi = k5
de:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bO
	xF = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[8])))
	if bP == 0 {
		pr = cD
		ps = bO
		goto df
	}
	pj = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < pj {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = pj + 1
dg:
	l = m.Env.PyObject_Vectorcall(m, cD, pi, ph, bP)
	a = m.M
	if bO == 0 {
		goto ah
	}
	pk = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < pk {
		goto ah
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = pl
	if pl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ah:
	pm = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < pm {
		goto bd
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = pn
	if pn != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bd:
	po = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < po {
		goto be
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = pp
	if pp != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
be:
	if l != 0 {
		goto dh
	}
	pq = 0
	pr = pq
	ps = pq
df:
	aU = 0
	js = pr
	jt = aU
	ju = ps
	jv = 1023
	jw = q
	jx = aU
	jy = aU
	jz = aU
	jA = aU
	jB = d
	jC = e
	jD = r
	jE = f
	jF = g
	jG = j
	jH = t
	jI = o
	jJ = k
	jK = c
	jL = i
	jM = w
	jN = aU
	jO = u
	jP = aU
	jQ = aU
	goto aU
di:
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[5])))
	xx = m.Env.PyObject_GetOptionalAttr(m, bN, xw, b+192)
	a = m.M
	if xx != 0 {
		goto dj
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < o3 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = o3 + 1
dk:
	aO = i
dl:
	o5 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < o5 {
		goto bf
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = o6
	if o6 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bf:
	df = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < df {
		w = aO
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = df + 1
	if df == 1073741823 {
		w = aO
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = df
	if df != 0 {
		w = aO
		goto d
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	w = aO
	goto d
bg:
	a1 = oZ
	a2 = o0
	a3 = o1
	a4 = d
	a5 = e
	a6 = r
	a7 = f
	a8 = g
	a9 = j
	ba = p
	bb = o2
	goto b
bh:
	oZ = oE
	o0 = s
	o1 = 0
	o2 = oF
	goto bg
o:
	ld = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ld {
		goto bi
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = le
	if le != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bi:
	lf = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[2])))
	hu = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[9])))
	vl = *(*int32)(unsafe.Add(a, uint32(hu)+12))
	cP = m.Env.X_PyDict_GetItem_KnownHash(m, vk, hu, vl)
	a = m.M
	if cP == 0 {
		goto dm
	}
	lg = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lg {
		aL = cP
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = lg + 1
	aL = cP
bj:
	vp = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	vq = m.G21
	if vp == vq {
		goto dn
	}
	bE = aL
	aS = 0
	ez = -2147483646
	eA = k5
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aS
	vr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = vr
	ln = 0
	ct = Fn1802(m, bE, eA, ez, ln)
	a = m.M
	if aS == ln {
		goto aj
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < lo {
		goto aj
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = lp
	if lp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aj:
	lq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < lq {
		goto bk
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = lr
	if lr != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bk:
	if ct == 0 {
		goto ak
	}
	vs = m.G1
	eB = Fn2146(m, vs+826432, c, ct)
	a = m.M
	if eB != 0 {
		goto do
	}
	oE = 1048
	oF = ct
	goto bh
cZ:
	lb = m.T0[ey].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if lb != 0 {
		q = lb
		cC = aA
		goto c1
	}
	lc = m.Env.PyErr_Occurred(m)
	a = m.M
	if lc == 0 {
		goto o
	}
	vh = m.G25
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	vj = Fn1841(m, lc, vi)
	a = m.M
	if vj != 0 {
		goto dp
	}
	oE = 1019
	oF = u
	goto bh
aX:
	*(*int32)(unsafe.Add(a, uint32(hs))) = la + 1
	ht = hs
	goto aY
c0:
	if k7 <= aA {
		goto o
	}
	hr = *(*int32)(unsafe.Add(a, uint32(u+16+aA<<2)))
	k9 = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < k9 {
		ht = hr
		goto aY
	}
	la = k9
	hs = hr
	goto aX
dp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bl:
	dd = 0
	V = b
	W = dd
	X = oC
	Y = h
	Z = oD
	aa = n
	ab = dd
	ac = dd
	ad = dd
	ae = dd
	af = d
	ag = e
	ah = r
	ai = f
	aj = g
	ak = j
	al = p
	am = s
	an = t
	ao = o
	ap = k
	aq = c
	ar = i
	goto a
ak:
	oC = 0
	oD = 1048
	goto bl
dm:
	lh = m.Env.PyErr_Occurred(m)
	a = m.M
	if lh == 0 {
		goto dq
	}
	vm = m.G15
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	vo = m.Env.PyErr_GivenExceptionMatches(m, lh, vn)
	a = m.M
	if vo == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	li = Fn1813(m, hu)
	a = m.M
	if li == 0 {
		goto ak
	}
	aL = li
	goto bj
dn:
	cQ = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	lj = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lj {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = lj + 1
dr:
	lk = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lk {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lk + 1
ds:
	hv = 3
	hw = b + 192
	ll = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ll {
		bE = cQ
		aS = cR
		ez = hv
		eA = hw
		goto ai
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = lm
	if lm != 0 {
		bE = cQ
		aS = cR
		ez = hv
		eA = hw
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	bE = cQ
	aS = cR
	ez = hv
	eA = hw
	goto ai
do:
	ls = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ls {
		goto bm
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = lt
	if lt != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bm:
	lu = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < lu {
		goto bn
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = lv
	if lv != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bn:
	vt = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[4])))
	vu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(vu)+72))
	if lx == 0 {
		goto dt
	}
	vv = m.T0[lx].(func(*base.Module, int32, int32) int32)(m, l0, lw)
	a = m.M
	v = vv
du:
	hx = 0
	if v != 0 {
		goto dv
	}
	oC = hx
	oD = 1050
	goto bl
dt:
	vw = m.Env.PyObject_GetAttr(m, l0, lw)
	a = m.M
	v = vw
	goto du
dv:
	vx = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[10])))
	if vy == 0 {
		goto bo
	}
	vz = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[11])))
	aT = Fn1801(m, vA)
	a = m.M
	if aT == 0 {
		oz = hx
		goto bp
	}
	vB = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[12])))
	vC = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(vC)+72))
	if lz == 0 {
		goto dw
	}
	vD = m.T0[lz].(func(*base.Module, int32, int32) int32)(m, aT, ly)
	a = m.M
	bF = vD
dx:
	if bF != 0 {
		goto dy
	}
	ot = aT
	ou = 1051
dz:
	ov = ot
	ow = ou
	ox = 0
	oy = r
dA:
	dc = 0
	gs = b
	gt = ov
	gu = h
	gv = ow
	gw = n
	gx = dc
	gy = dc
	gz = ox
	gA = v
	gB = d
	gC = e
	gD = oy
	gE = f
	gF = g
	gG = j
	gH = p
	gI = s
	gJ = t
	gK = o
	gL = k
	gM = c
	gN = i
	gO = dc
	gP = dc
	gQ = dc
	goto aM
bq:
	eO = 0
	V = b
	W = eO
	X = oA
	Y = h
	Z = oB
	aa = n
	ab = eO
	ac = eO
	ad = eO
	ae = v
	af = d
	ag = e
	ah = r
	ai = f
	aj = g
	ak = j
	al = p
	am = s
	an = t
	ao = o
	ap = k
	aq = c
	ar = i
	goto a
bp:
	oA = oz
	oB = 1051
	goto bq
br:
	tp = or
	tq = s
	tr = 0
	ts = v
	tt = d
	tu = e
	tv = r
	tw = f
	tx = g
	ty = j
	tz = p
	tA = os
	goto aR
bo:
	vJ = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[13])))
	vK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(vK)+72))
	if lG == 0 {
		goto dB
	}
	vL = m.T0[lG].(func(*base.Module, int32, int32) int32)(m, v, lF)
	a = m.M
	aM = vL
dC:
	if aM != 0 {
		goto dD
	}
	oA = hx
	oB = 1052
	goto bq
dw:
	vE = m.Env.PyObject_GetAttr(m, aT, ly)
	a = m.M
	bF = vE
	goto dx
dy:
	lA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lA {
		goto bs
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lB
	if lB != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bs:
	lC = m.Env.PyObject_IsInstance(m, v, bF)
	a = m.M
	if lC == -1 {
		or = 1051
		os = bF
		goto br
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < lD {
		goto bt
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = lE
	if lE != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bt:
	if lC != 0 {
		goto bo
	}
	vF = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[14])))
	hy = 0
	vH = m.G51
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	Fn1840(m, vI, vG, hy, hy)
	a = m.M
	oz = hy
	goto bp
dB:
	vM = m.Env.PyObject_GetAttr(m, v, lF)
	a = m.M
	aM = vM
	goto dC
dD:
	vN = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[15])))
	vO = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(vO)+72))
	if lI == 0 {
		goto dE
	}
	vP = m.T0[lI].(func(*base.Module, int32, int32) int32)(m, aM, lH)
	a = m.M
	eC = vP
dF:
	if eC != 0 {
		goto dG
	}
	or = 1052
	os = aM
	goto br
dE:
	vQ = m.Env.PyObject_GetAttr(m, aM, lH)
	a = m.M
	eC = vQ
	goto dF
dG:
	lJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lJ {
		goto bu
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = lK
	if lK != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bu:
	A = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if A == 0 {
		ot = eC
		ou = 1052
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = eC
	lL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lL {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lL + 1
dH:
	if r == 0 {
		goto al
	}
	lM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lM {
		goto al
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lN
	if lN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	vR = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[16])))
	vS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(vS)+72))
	if lP == 0 {
		goto dI
	}
	vT = m.T0[lP].(func(*base.Module, int32, int32) int32)(m, v, lO)
	a = m.M
	cu = vT
dJ:
	eD = 0
	if cu != 0 {
		goto dK
	}
	eM = eD
	eN = 1054
am:
	h4 = 0
	h5 = eM
	h6 = eN
bv:
	oq = 0
	V = b
	W = h4
	X = h5
	Y = h
	Z = h6
	aa = n
	ab = oq
	ac = oq
	ad = A
	ae = v
	af = d
	ag = e
	ah = c
	ai = f
	aj = g
	ak = j
	al = p
	am = s
	an = t
	ao = o
	ap = k
	aq = c
	ar = i
	goto a
dI:
	vU = m.Env.PyObject_GetAttr(m, v, lO)
	a = m.M
	cu = vU
	goto dJ
dK:
	lQ = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lQ {
		goto bw
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lR
	if lR != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bw:
	if cu == l1 {
		z = c
		goto e
	}
	vV = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bG = Fn2146(m, vV+826452, t, vW)
	a = m.M
	if bG != 0 {
		goto dL
	}
	eM = eD
	eN = 1055
	goto am
an:
	jR = h1
	jS = s
	jT = h2
	jU = A
	jV = v
	jW = d
	jX = e
	jY = c
	jZ = f
	j0 = g
	j1 = j
	j2 = p
	j3 = h3
	goto aa
e:
	mn = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[2])))
	hA = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[17])))
	wk = *(*int32)(unsafe.Add(a, uint32(hA)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, wj, hA, wk)
	a = m.M
	if cS == 0 {
		goto dM
	}
	mo = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < mo {
		aF = cS
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = mo + 1
	aF = cS
bx:
	cv = m.Env.PyDict_New(m)
	a = m.M
	if cv != 0 {
		goto dN
	}
	ov = aF
	ow = 1060
	ox = A
	oy = z
	goto dA
dL:
	lS = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	vX = m.G47
	if lS != vX {
		lT = m.G1
		vY = *(*int32)(unsafe.Add(a, uint32(lS)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = lT + 11569
		*(*int32)(unsafe.Add(a, uint32(b)+180)) = vY
		vZ = m.G10
		v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
		v1 = m.Env.PyErr_Format(m, v0, lT+24732, b+176)
		a = m.M
		h1 = 1055
		h2 = 0
		h3 = bG
		goto an
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	lU = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < lU {
		goto by
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = lV
	if lV != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
by:
	if v2 != 0 {
		z = c
		goto e
	}
	v3 = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[18])))
	v4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(v4)+72))
	if lX == 0 {
		goto dO
	}
	v5 = m.T0[lX].(func(*base.Module, int32, int32) int32)(m, l1, lW)
	a = m.M
	aB = v5
dP:
	lY = 1056
	if aB == 0 {
		eM = eD
		eN = lY
		goto am
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lZ {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = lZ + 1
dQ:
	l3 = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = v7
	v8 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aB
	l4 = 0
	aC = m.Env.PyObject_VectorcallMethod(m, v8, b+192, int32(-2147483646), l4)
	a = m.M
	l5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < l5 {
		goto ao
	}
	hz = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hz
	if hz != 0 {
		l7 = hz
		goto dR
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < l6 {
		goto ao
	}
	l7 = l6
dR:
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = l8
	if l8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ao:
	if aC != 0 {
		goto dS
	}
	h4 = l4
	h5 = 0
	h6 = lY
	goto bv
dO:
	v6 = m.Env.PyObject_GetAttr(m, l1, lW)
	a = m.M
	aB = v6
	goto dP
dS:
	l9 = 0
	ma = 1056
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[21])))
	mb = Fn2127(m, aC, wa)
	a = m.M
	if mb < l9 {
		h1 = ma
		h2 = l9
		h3 = aC
		goto an
	}
	if mb != 0 {
		goto dT
	}
	mc = 0
	wb = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[22])))
	md = Fn2127(m, aC, wc)
	a = m.M
	if md < mc {
		h1 = ma
		h2 = mc
		h3 = aC
		goto an
	}
	me = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < me {
		goto bz
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mf
	if mf != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bz:
	if md != 0 {
		goto s
	}
dU:
	wh = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[23])))
	eE = Fn1801(m, wi)
	a = m.M
	if eE != 0 {
		goto dV
	}
	eM = 0
	eN = 1058
	goto am
s:
	wd = m.G12
	if c == wd {
		goto bA
	}
	we = m.G11
	if c == we {
		goto bA
	}
	wf = m.G5
	if c != wf {
		goto dW
	}
bA:
	wg = m.G12
	mk = base.B2i32(c == wg)
dX:
	if mk != 0 {
		z = c
		goto e
	}
	goto dU
dT:
	mg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mg {
		goto s
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mh
	if mh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto s
dW:
	mi = 0
	mj = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if mi <= mj {
		mk = mj
		goto dX
	}
	h4 = mi
	h5 = 0
	h6 = 1056
	goto bv
dV:
	ml = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ml {
		z = eE
		goto e
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mm
	if mm != 0 {
		z = eE
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = eE
	goto e
bB:
	h0 = 0
	V = b
	W = h0
	X = eD
	Y = h
	Z = 1059
	aa = n
	ab = h0
	ac = h0
	ad = A
	ae = v
	af = d
	ag = e
	ah = z
	ai = f
	aj = g
	ak = j
	al = p
	am = s
	an = t
	ao = o
	ap = k
	aq = c
	ar = i
	goto a
dM:
	mp = m.Env.PyErr_Occurred(m)
	a = m.M
	if mp == 0 {
		goto dY
	}
	wl = m.G15
	wm = *(*int32)(unsafe.Add(a, uint32(wl)))
	wn = m.Env.PyErr_GivenExceptionMatches(m, mp, wm)
	a = m.M
	if wn == 0 {
		goto bB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dY:
	mq = Fn1813(m, hA)
	a = m.M
	if mq == 0 {
		goto bB
	}
	aF = mq
	goto bx
dN:
	wo = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	wp = m.G21
	if wo == wp {
		goto dZ
	}
	cw = aF
	bH = 0
	mv = -2147483648
	mw = k6
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bH
	wq = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[24])))
	if bI == 0 {
		mG = cv
		mH = cw
		mI = bH
		goto d1
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < mx {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = mx + 1
d2:
	S = m.Env.PyObject_Vectorcall(m, cw, mw, mv, bI)
	a = m.M
	if bH == 0 {
		goto ap
	}
	my = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < my {
		goto ap
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = mz
	if mz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ap:
	mA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < mA {
		goto bC
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = mB
	if mB != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bC:
	mC = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < mC {
		goto bD
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = mD
	if mD != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bD:
	mE = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < mE {
		goto bE
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = mF
	if mF != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bE:
	if S != 0 {
		goto d3
	}
	hD = 0
	mG = hD
	mH = hD
	mI = hD
d1:
	e7 = mG
	e8 = mH
	e9 = mI
	fa = 1059
	fb = s
	fc = A
	fd = v
	fe = z
	ff = f
	fg = g
	fh = j
	fi = p
	fj = 0
	goto af
dZ:
	hB = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	mr = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < mr {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = mr + 1
d4:
	ms = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < ms {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = ms + 1
d5:
	mt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < mt {
		goto bF
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = mu
	if mu != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bF:
	cw = hB
	bH = hC
	mv = 1
	mw = b + 192
	goto d0
d3:
	mJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	wr = m.G31
	if mJ == wr {
		goto d6
	}
	ws = m.G30
	if mJ != ws {
		goto d7
	}
	mK = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if mK != 2 {
		cT = mK
		goto bG
	}
	mL = *(*int32)(unsafe.Add(a, uint32(S)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(mL)))
	mM = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < mM {
		mN = mL
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = mM + 1
	wt = *(*int32)(unsafe.Add(a, uint32(S)+12))
	mN = wt
d8:
	hE = *(*int32)(unsafe.Add(a, uint32(mN)+4))
	mO = *(*int32)(unsafe.Add(a, uint32(hE)))
	if mO <= 1073741823 {
		mV = mO
		hH = hE
		mW = eF
		goto bH
	}
	cU = hE
	cV = eF
bI:
	mX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mX {
		y = cU
		B = cV
		goto t
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = mY
	if mY == 0 {
		m4 = cU
		m5 = cV
		m6 = S
		goto bJ
	}
	y = cU
	B = cV
t:
	wE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if wE == 0 {
		goto bK
	}
	wF = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[18])))
	wG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m8 = *(*int32)(unsafe.Add(a, uint32(wG)+72))
	if m8 == 0 {
		goto d9
	}
	wH = m.T0[m8].(func(*base.Module, int32, int32) int32)(m, l1, m7)
	a = m.M
	aN = wH
ea:
	if aN != 0 {
		goto eb
	}
	m9 = 0
	V = b
	W = m9
	X = m9
	Y = h
	Z = 1062
	aa = n
	ab = y
	ac = B
	ad = A
	ae = v
	af = d
	ag = e
	ah = z
	ai = f
	aj = g
	ak = j
	al = p
	am = s
	an = t
	ao = o
	ap = k
	aq = c
	ar = i
	goto a
aq:
	jR = hY
	jS = s
	jT = hZ
	jU = A
	jV = v
	jW = d
	jX = e
	jY = z
	jZ = f
	j0 = g
	j1 = j
	j2 = p
	j3 = S
	goto aa
bL:
	om = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < om {
		goto bM
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = on
	if on != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bM:
	xi = Fn2077(m)
	a = m.M
	if xi != 0 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ol
	oo = m.G1
	if bJ != 0 {
		goto ed
	}
	op = 24961
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = oo + op
	xj = m.G24
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	xl = m.Env.PyErr_Format(m, xk, oo+48057, b+160)
	a = m.M
ec:
	eL = 0
	j5 = b
	j6 = bJ
	j7 = h
	j8 = 1059
	j9 = n
	ka = eL
	kb = eL
	kc = A
	kd = v
	ke = d
	kf = e
	kg = z
	kh = f
	ki = g
	kj = j
	kk = p
	kl = s
	km = t
	kn = o
	ko = k
	kp = c
	kq = i
	kr = 0
	ks = eL
	kt = eL
	goto aN
u:
	eK = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if eK != 0 {
		goto ef
	}
	V = b
	W = da
	X = db
	Y = h
	Z = 1072
	aa = n
	ab = y
	ac = B
	ad = A
	ae = v
	af = d
	ag = e
	ah = z
	ai = f
	aj = g
	ak = j
	al = p
	am = s
	an = t
	ao = o
	ap = k
	aq = c
	ar = i
	goto a
bK:
	oi = 0
	da = oi
	db = oi
	goto u
bN:
	tC = og
	tD = s
	tE = y
	tF = B
	tG = A
	tH = v
	tI = d
	tJ = e
	tK = z
	tL = f
	tM = g
	tN = j
	tO = p
	tP = oh
	tQ = 0
	goto aQ
ar:
	fL = hW
	fM = hX
	fN = s
	fO = y
	fP = B
	fQ = A
	fR = v
	fS = d
	fT = e
	fU = z
	fV = f
	fW = g
	fX = j
	fY = p
	fZ = H
	f0 = I
	f1 = D
	goto m
i:
	dJ = c0
	dK = b
	dL = c1
	dM = c2
	dN = h
	dO = c3
	dP = s
	dQ = n
	dR = c4
	dS = c5
	dT = A
	dU = v
	dV = d
	dW = e
	dX = z
	dY = f
	dZ = g
	d0 = j
	d1 = t
	d2 = o
	d3 = k
	d4 = c
	d5 = i
	d6 = p
	d7 = c6
	d8 = c7
	d9 = c8
	ea = c9
	goto Z
bJ:
	m.Env.X_Py_Dealloc(m, m6)
	a = m.M
	y = m4
	B = m5
	goto t
eg:
	mZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mZ {
		goto bO
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = m0
	if m0 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bO:
	wB = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(wB)+112))
	bJ = m.T0[hI].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	if bJ != 0 {
		goto eh
	}
	ol = 0
	goto bL
bP:
	hY = 1059
	hZ = 0
	goto aq
d7:
	aw = m.Env.PyObject_GetIter(m, S)
	a = m.M
	if aw != 0 {
		goto eg
	}
	goto bP
bH:
	*(*int32)(unsafe.Add(a, uint32(hH))) = mV + 1
	cU = hH
	cV = mW
	goto bI
ei:
	eG = *(*int32)(unsafe.Add(a, uint32(S)+16))
	mT = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < mT {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = mT + 1
ej:
	hG = *(*int32)(unsafe.Add(a, uint32(S)+20))
	mU = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741824 <= mU {
		cU = hG
		cV = eG
		goto bI
	}
	mV = mU
	hH = hG
	mW = eG
	goto bH
bG:
	if cT < 3 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	wu = m.G1
	wv = m.G24
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	wx = m.Env.PyErr_Format(m, ww, wu+94881, b+128)
	a = m.M
	goto bP
d6:
	mP = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if mP == 2 {
		goto ei
	}
	cT = mP
	goto bG
ek:
	hF = 0
	mQ = 1059
	if cT < hF {
		hY = mQ
		hZ = hF
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cT
	mR = m.G1
	if cT == 1 {
		goto el
	}
	mS = 24961
em:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mR + mS
	wy = m.G24
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	wA = m.Env.PyErr_Format(m, wz, mR+48057, b+144)
	a = m.M
	hY = mQ
	hZ = hF
	goto aq
el:
	mS = 95378
	goto em
eh:
	cW = m.T0[hI].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	if cW == 0 {
		ol = 1
		goto bL
	}
	m1 = 0
	wC = m.T0[hI].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	wD = Fn2080(m, wC, 2)
	a = m.M
	if !(m1 <= wD) {
		cX = 0
		c0 = aw
		c1 = bJ
		c2 = cW
		c3 = 1059
		c4 = cX
		c5 = cX
		c6 = m1
		c7 = cX
		c8 = cX
		c9 = cX
		goto i
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < m2 {
		y = cW
		B = bJ
		goto t
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = m3
	if m3 != 0 {
		y = cW
		B = bJ
		goto t
	}
	m4 = cW
	m5 = bJ
	m6 = aw
	goto bJ
d9:
	wI = m.Env.PyObject_GetAttr(m, l1, m7)
	a = m.M
	aN = wI
	goto ea
eb:
	wJ = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[20])))
	wK = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(wK)+72))
	if nb == 0 {
		goto en
	}
	wL = m.T0[nb].(func(*base.Module, int32, int32) int32)(m, aN, na)
	a = m.M
	bK = wL
eo:
	if bK != 0 {
		goto ep
	}
	og = 1062
	oh = aN
	goto bN
en:
	wM = m.Env.PyObject_GetAttr(m, aN, na)
	a = m.M
	bK = wM
	goto eo
ep:
	nc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < nc {
		goto bQ
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = nd
	if nd != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bQ:
	ne = 0
	wN = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[25])))
	aG = Fn1844(m, bK, wO, ne)
	a = m.M
	if aG == 0 {
		cY = 0
		c0 = cY
		c1 = cY
		c2 = bK
		c3 = 1062
		c4 = y
		c5 = B
		c6 = ne
		c7 = cY
		c8 = cY
		c9 = cY
		goto i
	}
	nf = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < nf {
		goto bR
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ng
	if ng != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bR:
	wP = m.G12
	if aG == wP {
		goto bS
	}
	wQ = m.G11
	if aG == wQ {
		goto bS
	}
	wR = m.G5
	if aG != wR {
		goto eq
	}
bS:
	wS = m.G12
	nj = base.B2i32(aG == wS)
er:
	nk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < nk {
		goto bT
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = nl
	if nl != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bT:
	if nj == 0 {
		goto bK
	}
	nm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	wT = m.G30
	if nm == wT {
		goto es
	}
	wU = m.G31
	if nm != wU {
		goto et
	}
es:
	nn = 0
	no = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < no {
		hJ = nn
		H = y
		eJ = nn
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = no + 1
	np = 0
	hJ = np
	H = y
	eJ = np
bU:
	ns = 0
	au = ns
	av = ns
	aD = hJ
j:
	if eJ != 0 {
		goto eu
	}
	wW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	wX = m.G30
	nt = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if wW != wX {
		goto ev
	}
	if nt <= aD {
		goto v
	}
	wY = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(wY+aD<<2)))
	nu = *(*int32)(unsafe.Add(a, uint32(hK)))
	if nu < 1073741824 {
		nw = nu
		hM = hK
		goto bV
	}
	hN = hK
bW:
	cx = aD + 1
	I = hN
ew:
	if au == 0 {
		goto as
	}
	nB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < nB {
		goto as
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = nC
	if nC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
as:
	nD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	w2 = m.G9
	w3 = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[26])))
	if nD == w2 {
		goto ex
	}
	w4 = m.G32
	if nD != w4 {
		goto ey
	}
ex:
	w5 = Fn2139(m, I, nE)
	a = m.M
	D = w5
ez:
	nF = 0
	if D != 0 {
		goto eA
	}
	nG = nF
	nH = 1065
	nI = I
eB:
	fL = nG
	fM = nH
	fN = s
	fO = y
	fP = B
	fQ = A
	fR = v
	fS = d
	fT = e
	fU = z
	fV = f
	fW = g
	fX = j
	fY = p
	fZ = H
	f0 = nI
	f1 = av
	goto m
at:
	of = 0
	c0 = of
	c1 = of
	c2 = hT
	c3 = hU
	c4 = y
	c5 = B
	c6 = hV
	c7 = H
	c8 = I
	c9 = D
	goto i
bX:
	bc = n8
	bd = b
	be = n9
	bf = h
	bg = oa
	bh = s
	bi = n
	bj = y
	bk = B
	bl = A
	bm = v
	bn = d
	bo = e
	bp = z
	bq = f
	br = g
	bs = j
	bt = t
	bu = o
	bv = k
	bw = c
	bx = i
	by = p
	bz = ob
	bA = oc
	bB = od
	bC = oe
	goto c
eq:
	nh = 0
	ni = m.Env.PyObject_IsTrue(m, aG)
	a = m.M
	if nh <= ni {
		nj = ni
		goto er
	}
	eH = 0
	n8 = eH
	n9 = eH
	oa = 1062
	ob = nh
	oc = aG
	od = eH
	oe = eH
	goto bX
et:
	eI = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if eI == 0 {
		nq = 0
		V = b
		W = nq
		X = nq
		Y = h
		Z = 1064
		aa = n
		ab = y
		ac = B
		ad = A
		ae = v
		af = d
		ag = e
		ah = z
		ai = f
		aj = g
		ak = j
		al = p
		am = s
		an = t
		ao = o
		ap = k
		aq = c
		ar = i
		goto a
	}
	wV = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	nr = *(*int32)(unsafe.Add(a, uint32(wV)+112))
	if nr != 0 {
		hJ = -1
		H = eI
		eJ = nr
		goto bU
	}
	og = 1064
	oh = eI
	goto bN
eA:
	if av == 0 {
		goto au
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < nJ {
		goto au
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = nK
	if nK != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
au:
	nL = 1066
	nM = m.Env.PyObject_Size(m, D)
	a = m.M
	if nM == -1 {
		hW = nF
		hX = nL
		goto ar
	}
	if nM < 2 {
		au = I
		av = D
		aD = cx
		goto j
	}
	hO = 0
	cy = Fn2111(m, D, 1, hO)
	a = m.M
	if cy == hO {
		hW = hO
		hX = nL
		goto ar
	}
	nN = 0
	nO = m.Env.PyDict_Contains(m, k, cy)
	a = m.M
	if nN <= nO {
		goto eC
	}
	hT = cy
	hU = 1066
	hV = nN
	goto at
v:
	nz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nz {
		da = au
		db = av
		goto u
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nA
	if nA != 0 {
		da = au
		db = av
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	da = au
	db = av
	goto u
eu:
	nx = m.T0[eJ].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if nx != 0 {
		cx = aD
		I = nx
		goto ew
	}
	ny = m.Env.PyErr_Occurred(m)
	a = m.M
	if ny == 0 {
		goto v
	}
	wZ = m.G25
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	w1 = Fn1841(m, ny, w0)
	a = m.M
	if w1 != 0 {
		goto eD
	}
	nG = 0
	nH = 1064
	nI = au
	goto eB
bV:
	*(*int32)(unsafe.Add(a, uint32(hM))) = nw + 1
	hN = hM
	goto bW
ev:
	if nt <= aD {
		goto v
	}
	hL = *(*int32)(unsafe.Add(a, uint32(H+16+aD<<2)))
	nv = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < nv {
		hN = hL
		goto bW
	}
	nw = nv
	hM = hL
	goto bV
eD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
ey:
	w6 = m.Env.PyObject_GetItem(m, I, nE)
	a = m.M
	D = w6
	goto ez
eC:
	nP = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < nP {
		goto bY
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = nQ
	if nQ != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bY:
	if nO != 1 {
		au = I
		av = D
		aD = cx
		goto j
	}
	hP = 0
	cZ = Fn2111(m, D, hP, hP)
	a = m.M
	if cZ == 0 {
		hW = hP
		hX = 1068
		goto ar
	}
	nR = 1069
	hQ = 0
	cz = Fn2111(m, D, 1, hQ)
	a = m.M
	if cz == 0 {
		bZ = 0
		b0 = b
		b1 = cZ
		b2 = h
		b3 = nR
		b4 = s
		b5 = n
		b6 = y
		b7 = B
		b8 = A
		b9 = v
		ca = d
		cb = e
		cc = z
		cd = f
		ce = g
		cf = j
		cg = t
		ch = o
		ci = k
		cj = c
		ck = i
		cl = p
		cm = hQ
		cn = H
		co = I
		cp = D
		goto f
	}
	hR = Fn2139(m, k, cz)
	a = m.M
	if hR == 0 {
		bZ = cz
		b0 = b
		b1 = cZ
		b2 = h
		b3 = nR
		b4 = s
		b5 = n
		b6 = y
		b7 = B
		b8 = A
		b9 = v
		ca = d
		cb = e
		cc = z
		cd = f
		ce = g
		cf = j
		cg = t
		ch = o
		ci = k
		cj = c
		ck = i
		cl = p
		cm = hQ
		cn = H
		co = I
		cp = D
		goto f
	}
	nS = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < nS {
		goto bZ
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = nT
	if nT != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bZ:
	aH = m.Env.PyList_New(m, int32(2))
	a = m.M
	if aH == 0 {
		st = cZ
		su = hR
		sv = 0
		sw = 1068
		sx = y
		sy = s
		sz = A
		sA = v
		sB = d
		sC = e
		sD = z
		sE = f
		sF = g
		sG = j
		sH = D
		sI = p
		sJ = B
		sK = I
		sL = H
		goto a9
	}
	nU = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(nU)+4)) = hR
	*(*int32)(unsafe.Add(a, uint32(nU))) = cZ
	nV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+56))
	if nW == 0 {
		goto eE
	}
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+4))
	if nX != 0 {
		goto eF
	}
eE:
	w7 = *(*int32)(unsafe.Add(a, uint32(nV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w7
	w8 = m.G1
	w9 = m.G10
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	xb = m.Env.PyErr_Format(m, xa, w8+58379, b+112)
	a = m.M
	hT = aH
	hU = 1070
	hV = 0
	goto at
eF:
	nY = 1070
	xc = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[27])))
	cA = m.T0[nX].(func(*base.Module, int32, int32) int32)(m, D, xd)
	a = m.M
	if cA == 0 {
		hT = aH
		hU = nY
		hV = 0
		goto at
	}
	nZ = 0
	xe = m.Env.PyList_Extend(m, aH, cA)
	a = m.M
	if !(nZ <= xe) {
		c0 = cA
		c1 = 0
		c2 = aH
		c3 = nY
		c4 = y
		c5 = B
		c6 = nZ
		c7 = H
		c8 = I
		c9 = D
		goto i
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < n0 {
		goto b0
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = n1
	if n1 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
b0:
	cB = m.Env.PyList_AsTuple(m, aH)
	a = m.M
	n2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < n2 {
		goto b1
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = n3
	if n3 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
b1:
	if cB == 0 {
		hS = 0
		n8 = hS
		n9 = hS
		oa = 1068
		ob = hS
		oc = H
		od = I
		oe = D
		goto bX
	}
	n4 = 0
	xf = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[26])))
	xh = m.Env.PyObject_SetItem(m, I, xg, cB)
	a = m.M
	if !(n4 <= xh) {
		n5 = 0
		c0 = n5
		c1 = n5
		c2 = cB
		c3 = 1067
		c4 = y
		c5 = B
		c6 = n4
		c7 = H
		c8 = I
		c9 = D
		goto i
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < n6 {
		au = I
		av = D
		aD = cx
		goto j
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = n7
	if n7 != 0 {
		au = I
		av = D
		aD = cx
		goto j
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	au = I
	av = D
	aD = cx
	goto j
ef:
	oj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < oj {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = oj + 1
eG:
	*(*int32)(unsafe.Add(a, uint32(eK)+16)) = B
	ok = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ok {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ok + 1
eH:
	*(*int32)(unsafe.Add(a, uint32(eK)+20)) = y
	t8 = eK
	t9 = b
	eb = da
	ec = db
	hh = h
	ed = n
	ee = y
	ef = B
	eg = A
	eh = v
	ei = d
	ej = e
	ek = z
	el = f
	em = g
	en = j
	eo = p
	ep = s
	eq = t
	er = o
	es = k
	et = c
	eu = i
	goto cM
ed:
	op = 95378
	goto ee
c3:
	oL = m.Env.PyErr_Occurred(m)
	a = m.M
	if oL == 0 {
		goto eI
	}
	xo = m.G15
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	xq = m.Env.PyErr_GivenExceptionMatches(m, oL, xp)
	a = m.M
	if xq == 0 {
		goto aP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eI:
	oM = Fn1813(m, h7)
	a = m.M
	if oM == 0 {
		goto aP
	}
	bM = oM
	goto aZ
c4:
	oP = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < oP {
		goto b2
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = oQ
	if oQ != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
b2:
	oR = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < oR {
		goto b3
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = oS
	if oS != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
b3:
	if oN != 0 {
		goto eJ
	}
	oT = m.G11
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	if 1073741823 < oU {
		w = oT
		goto d
	}
	oV = m.G11
	*(*int32)(unsafe.Add(a, uint32(oV))) = oU + 1
	w = oV
	goto d
eJ:
	xr = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[4])))
	xs = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oX = *(*int32)(unsafe.Add(a, uint32(xs)+72))
	if oX == 0 {
		goto eK
	}
	xt = m.T0[oX].(func(*base.Module, int32, int32) int32)(m, q, oW)
	a = m.M
	bN = xt
eL:
	oY = 0
	if bN != 0 {
		goto di
	}
	oZ = 1021
	o0 = q
	o1 = oY
	o2 = u
	goto bg
eK:
	xu = m.Env.PyObject_GetAttr(m, q, oW)
	a = m.M
	bN = xu
	goto eL
dj:
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if o4 != 0 {
		aO = o4
		goto dl
	}
	tk = bN
	tl = 1020
	tm = oY
	tn = j
	to = p
	goto aS
dc:
	pb = m.Env.PyErr_Occurred(m)
	a = m.M
	if pb == 0 {
		goto eM
	}
	xA = m.G15
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	xC = m.Env.PyErr_GivenExceptionMatches(m, pb, xB)
	a = m.M
	if xC == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eM:
	pc = Fn1813(m, h8)
	a = m.M
	if pc == 0 {
		goto aT
	}
	aP = pc
	goto bc
dd:
	h9 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	pd = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < pd {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(ia))) = pd + 1
eN:
	pe = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < pe {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = pe + 1
eO:
	pf = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < pf {
		goto b4
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = pg
	if pg != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
b4:
	cD = h9
	ph = 2
	bO = ia
	pi = b + 192
	goto de
dh:
	if j == 0 {
		goto av
	}
	pt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < pt {
		goto av
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = pu
	if pu != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
av:
	pv = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[28])))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[29])))
	if pw < 1 {
		goto b5
	}
	xG = *(*int32)(unsafe.Add(a, uint32(eP)+16))
	if xG != 36 {
		goto b5
	}
	px = m.G1
	py = pw + -1
	*(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[29]))) = py
	aV = *(*int32)(unsafe.Add(a, uint32(px+826084+py<<2)+3788))
	*(*int32)(unsafe.Add(a, uint32(aV)+32)) = 0
	hi = 0
	*(*int64)(unsafe.Add(a, uint32(aV)+24)) = hi
	*(*int64)(unsafe.Add(a, uint32(aV)+16)) = hi
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = hi
	*(*int64)(unsafe.Add(a, uint32(aV))) = hi
	xH = m.Env.PyObject_Init(m, aV, eP)
	a = m.M
	m.Env.PyObject_GC_Track(m, aV)
	a = m.M
	aW = aV
eP:
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = h
	pD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < pD {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = pD + 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = l
	pE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < pE {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = pE + 1
eR:
	xJ = m.G2
	dh = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[30])))
	xL = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[31])))
	xM = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[32])))
	xN = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[33])))
	xO = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[34])))
	cE = Fn2089(m, xK, xJ+928, xL, aW, xM, xN, xO)
	a = m.M
	if cE == 0 {
		di = aW
		goto aw
	}
	pF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < pF {
		goto b6
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = pG
	if pG != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
b6:
	xP = m.G1
	eQ = Fn2146(m, xP+826472, t, cE)
	a = m.M
	if eQ == 0 {
		s0 = cE
		s1 = 1024
		s2 = 0
		s3 = d
		s4 = e
		s5 = r
		s6 = f
		s7 = g
		goto a1
	}
	pK = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < pK {
		goto b7
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = pL
	if pL != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
b7:
	pM = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < pM {
		goto b8
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = pN
	if pN != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
b8:
	pO = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[35])))
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[36])))
	if pP < 1 {
		goto b9
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(eS)+16))
	if xQ != 32 {
		goto b9
	}
	pQ = m.G1
	pR = pP + -1
	*(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[36]))) = pR
	bQ = *(*int32)(unsafe.Add(a, uint32(pQ+826084+pR<<2)+3824))
	hj = 0
	*(*int64)(unsafe.Add(a, uint32(bQ)+24)) = hj
	*(*int64)(unsafe.Add(a, uint32(bQ)+16)) = hj
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = hj
	*(*int64)(unsafe.Add(a, uint32(bQ))) = hj
	xR = m.Env.PyObject_Init(m, bQ, eS)
	a = m.M
	m.Env.PyObject_GC_Track(m, bQ)
	a = m.M
	aX = bQ
eS:
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = h
	pW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < pW {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = pW + 1
eT:
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = l
	pX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < pX {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = pX + 1
eU:
	xT = m.G2
	dj = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[30])))
	xV = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[37])))
	xW = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[32])))
	xX = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[33])))
	xY = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[34])))
	aY = Fn2089(m, xU, xT+929, xV, aX, xW, xX, xY)
	a = m.M
	if aY == 0 {
		dk = aX
		goto ax
	}
	pY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < pY {
		goto ca
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = pZ
	if pZ != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ca:
	ic = 0
	cF = Fn2111(m, l, ic, ic)
	a = m.M
	if cF != 0 {
		goto eV
	}
	tk = aY
	tl = 1029
	tm = ic
	tn = l
	to = w
	goto aS
aw:
	eR = 1025
	pH = m.G1
	Fn1806(m, pH+29693, eR, pH+2056)
	a = m.M
	ib = 0
	pI = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < pI {
		fk = eR
		fl = ib
		goto p
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = pJ
	if pJ != 0 {
		fk = eR
		fl = ib
		goto p
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	a1 = eR
	a2 = q
	a3 = ib
	a4 = d
	a5 = e
	a6 = r
	a7 = f
	a8 = g
	a9 = l
	ba = w
	bb = u
	goto b
b5:
	xI = *(*int32)(unsafe.Add(a, uint32(eP)+152))
	pz = m.T0[xI].(func(*base.Module, int32, int32) int32)(m, eP, 0)
	a = m.M
	if pz != 0 {
		aW = pz
		goto eP
	}
	pA = m.G5
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	if 1073741823 < pB {
		di = pA
		goto aw
	}
	pC = m.G5
	*(*int32)(unsafe.Add(a, uint32(pC))) = pB + 1
	di = pC
	goto aw
eV:
	p3 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+112))
	if p4 == 0 {
		goto eW
	}
	p5 = m.T0[p4].(func(*base.Module, int32) int32)(m, aY)
	a = m.M
	if p5 != 0 {
		T = p5
		goto eX
	}
	p6 = Fn2090(m, cF)
	a = m.M
	if p6 == 0 {
		goto a2
	}
	T = p6
eX:
	p7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < p7 {
		goto cb
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = p8
	if p8 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cb:
	p9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < p9 {
		goto cc
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = qa
	if qa != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cc:
	qb = *(*int32)(unsafe.Add(a, uint32(T)+4))
	xZ = m.G31
	if qb == xZ {
		goto eY
	}
	x0 = m.G30
	if qb != x0 {
		goto eZ
	}
	qc = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if qc != 2 {
		dl = qc
		goto cd
	}
	qd = *(*int32)(unsafe.Add(a, uint32(T)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(qd)))
	qe = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < qe {
		qf = qd
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = qe + 1
	x1 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	qf = x1
e0:
	ie = *(*int32)(unsafe.Add(a, uint32(qf)+4))
	qg = *(*int32)(unsafe.Add(a, uint32(ie)))
	if qg <= 1073741823 {
		qn = qg
		ii = ie
		qo = eU
		goto ce
	}
	dm = ie
	dn = eU
cf:
	qp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < qp {
		x = dm
		E = dn
		goto w
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = qq
	if qq == 0 {
		qw = T
		qx = dm
		qy = dn
		goto cg
	}
	x = dm
	E = dn
w:
	if g == 0 {
		goto ay
	}
	qz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < qz {
		goto ay
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = qA
	if qA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	if f == 0 {
		goto az
	}
	qB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < qB {
		goto az
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = qC
	if qC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
az:
	qD = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[2])))
	ik = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[38])))
	yd = *(*int32)(unsafe.Add(a, uint32(ik)+12))
	dq = m.Env.X_PyDict_GetItem_KnownHash(m, yc, ik, yd)
	a = m.M
	if dq == 0 {
		goto e1
	}
	qE = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < qE {
		aQ = dq
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = qE + 1
	aQ = dq
ch:
	yh = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	yi = m.G21
	if yh == yi {
		goto e2
	}
	bS = 0
	cG = aQ
	qL = -2147483646
	qM = k6
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bS
	yj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = yj
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = x
	yk = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[39])))
	if bT == 0 {
		qV = bS
		qW = cG
		goto e4
	}
	qN = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < qN {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = qN + 1
e5:
	O = m.Env.PyObject_Vectorcall(m, cG, qM, qL, bT)
	a = m.M
	if bS == 0 {
		goto aA
	}
	qO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < qO {
		goto aA
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = qP
	if qP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aA:
	qQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < qQ {
		goto ci
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = qR
	if qR != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ci:
	qS = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < qS {
		goto cj
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = qT
	if qT != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cj:
	if O != 0 {
		goto e6
	}
	qU = 0
	qV = qU
	qW = qU
e4:
	in = 0
	e7 = qV
	e8 = in
	e9 = qW
	fa = 1033
	fb = q
	fc = in
	fd = in
	fe = r
	ff = x
	fg = E
	fh = l
	fi = w
	fj = u
	goto af
ax:
	eT = 1029
	p0 = m.G1
	Fn1806(m, p0+29693, eT, p0+2056)
	a = m.M
	id = 0
	p1 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < p1 {
		fk = eT
		fl = id
		goto p
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = p2
	if p2 != 0 {
		fk = eT
		fl = id
		goto p
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	a1 = eT
	a2 = q
	a3 = id
	a4 = d
	a5 = e
	a6 = r
	a7 = f
	a8 = g
	a9 = l
	ba = w
	bb = u
	goto b
b9:
	xS = *(*int32)(unsafe.Add(a, uint32(eS)+152))
	pS = m.T0[xS].(func(*base.Module, int32, int32) int32)(m, eS, 0)
	a = m.M
	if pS != 0 {
		aX = pS
		goto eS
	}
	pT = m.G5
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	if 1073741823 < pU {
		dk = pT
		goto ax
	}
	pV = m.G5
	*(*int32)(unsafe.Add(a, uint32(pV))) = pU + 1
	dk = pV
	goto ax
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	q5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < q5 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = q5 + 1
e7:
	q6 = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[2])))
	ir = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[6])))
	yy = *(*int32)(unsafe.Add(a, uint32(ir)+12))
	dt = m.Env.X_PyDict_GetItem_KnownHash(m, yx, ir, yy)
	a = m.M
	if dt == 0 {
		goto e8
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < q7 {
		bU = dt
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = q7 + 1
	bU = dt
ck:
	ra = m.Env.PyObject_IsInstance(m, aZ, bU)
	a = m.M
	if ra != -1 {
		goto e9
	}
	dA = aZ
	dB = bU
	dC = 1036
	dD = 0
	dE = d
	dF = e
	goto h
cl:
	e6 = 1034
	goto q
eW:
	ys = *(*int32)(unsafe.Add(a, uint32(p3)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ys
	yt = m.G1
	yu = m.G10
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	yw = m.Env.PyErr_Format(m, yv, yt+32630, b)
	a = m.M
	goto a2
cg:
	m.Env.X_Py_Dealloc(m, qw)
	a = m.M
	x = qx
	E = qy
	goto w
fa:
	qr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < qr {
		goto cm
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = qs
	if qs != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cm:
	x9 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(x9)+112))
	bR = m.T0[ij].(func(*base.Module, int32) int32)(m, ax)
	a = m.M
	if bR != 0 {
		goto fb
	}
	sP = 0
	goto a4
cn:
	iF = 1028
	iG = 0
	goto ae
eZ:
	ax = m.Env.PyObject_GetIter(m, T)
	a = m.M
	if ax != 0 {
		goto fa
	}
	goto cn
ce:
	*(*int32)(unsafe.Add(a, uint32(ii))) = qn + 1
	dm = ii
	dn = qo
	goto cf
fc:
	eV = *(*int32)(unsafe.Add(a, uint32(T)+16))
	ql = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < ql {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = ql + 1
fd:
	ih = *(*int32)(unsafe.Add(a, uint32(T)+20))
	qm = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741824 <= qm {
		dm = ih
		dn = eV
		goto cf
	}
	qn = qm
	ii = ih
	qo = eV
	goto ce
cd:
	if dl < 3 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	x2 = m.G1
	x3 = m.G24
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	x5 = m.Env.PyErr_Format(m, x4, x2+94881, b+64)
	a = m.M
	goto cn
eY:
	qh = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if qh == 2 {
		goto fc
	}
	dl = qh
	goto cd
fe:
	ig = 0
	qi = 1028
	if dl < ig {
		iF = qi
		iG = ig
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dl
	qj = m.G1
	if dl == 1 {
		goto ff
	}
	qk = 24961
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qj + qk
	x6 = m.G24
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	x8 = m.Env.PyErr_Format(m, x7, qj+48057, b+80)
	a = m.M
	iF = qi
	iG = ig
	goto ae
ff:
	qk = 95378
	goto fg
fb:
	do = m.T0[ij].(func(*base.Module, int32) int32)(m, ax)
	a = m.M
	if do == 0 {
		sP = 1
		goto a4
	}
	qt = 0
	ya = m.T0[ij].(func(*base.Module, int32) int32)(m, ax)
	a = m.M
	yb = Fn2080(m, ya, 2)
	a = m.M
	if !(qt <= yb) {
		dp = 0
		i4 = do
		i5 = bR
		i6 = ax
		i7 = 1028
		i8 = dp
		i9 = q
		ja = dp
		jb = qt
		jc = d
		jd = e
		je = r
		jf = f
		jg = g
		jh = l
		ji = dp
		jj = t
		jk = o
		jl = k
		jm = c
		jn = i
		jo = w
		jp = dp
		jq = dp
		jr = u
		goto ab
	}
	qu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < qu {
		x = do
		E = bR
		goto w
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = qv
	if qv != 0 {
		x = do
		E = bR
		goto w
	}
	qw = ax
	qx = do
	qy = bR
	goto cg
e1:
	qF = m.Env.PyErr_Occurred(m)
	a = m.M
	if qF == 0 {
		goto fh
	}
	ye = m.G15
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	yg = m.Env.PyErr_GivenExceptionMatches(m, qF, yf)
	a = m.M
	if yg == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fh:
	qG = Fn1813(m, ik)
	a = m.M
	if qG == 0 {
		goto a6
	}
	aQ = qG
	goto ch
e2:
	il = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	im = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	qH = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < qH {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = qH + 1
fi:
	qI = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < qI {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(il))) = qI + 1
fj:
	qJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qJ {
		goto co
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = qK
	if qK != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
co:
	bS = im
	cG = il
	qL = 3
	qM = b + 192
	goto e3
e6:
	if r == 0 {
		goto aB
	}
	qX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < qX {
		goto aB
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = qY
	if qY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	qZ = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[2])))
	io = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[23])))
	ym = *(*int32)(unsafe.Add(a, uint32(io)+12))
	dr = m.Env.X_PyDict_GetItem_KnownHash(m, yl, io, ym)
	a = m.M
	if dr == 0 {
		goto fk
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if q0 < 1073741824 {
		goto fl
	}
	if O == dr {
		goto x
	}
cp:
	q4 = 0
	yr = m.Env.PyDict_SetItem(m, c, E, O)
	a = m.M
	if q4 <= yr {
		goto x
	}
	sN = 1035
	sO = q4
	goto a7
cq:
	if 1073741823 < iq {
		goto cr
	}
	q3 = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = q3
	if q3 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	if O == ds {
		goto x
	}
	goto cp
fk:
	q2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q2 == 0 {
		goto fm
	}
	yn = m.G15
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	yp = m.Env.PyErr_GivenExceptionMatches(m, q2, yo)
	a = m.M
	if yp == 0 {
		goto cl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fm:
	ip = Fn1813(m, io)
	a = m.M
	if ip == 0 {
		goto cl
	}
	yq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ds = ip
	iq = yq
	goto cq
fl:
	q1 = q0 + 1
	*(*int32)(unsafe.Add(a, uint32(dr))) = q1
	ds = dr
	iq = q1
	goto cq
cr:
	if O == ds {
		goto x
	}
	goto cp
e8:
	q8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q8 == 0 {
		goto fn
	}
	yz = m.G15
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	yB = m.Env.PyErr_GivenExceptionMatches(m, q8, yA)
	a = m.M
	if yB == 0 {
		goto a8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fn:
	q9 = Fn1813(m, ir)
	a = m.M
	if q9 == 0 {
		goto a8
	}
	bU = q9
	goto ck
e9:
	rb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < rb {
		goto cs
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = rc
	if rc != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cs:
	rd = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < rd {
		goto ct
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = re
	if re != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ct:
	if ra == 0 {
		goto fo
	}
	rf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < rf {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = rf + 1
fp:
	rg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = rg
	yC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = x
	cH = m.Env.PyObject_VectorcallMethod(m, yD, b+192, int32(-2147483647), rg)
	a = m.M
	rh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < rh {
		goto cu
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ri
	if ri != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
cu:
	if cH != 0 {
		goto fq
	}
	e6 = 1037
	goto q
aC:
	F = d
	G = e
	aI = is
y:
	if eY != 0 {
		goto fr
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	yK = m.G30
	rq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if yJ != yK {
		goto fs
	}
	if rq <= aI {
		goto z
	}
	yL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	it = *(*int32)(unsafe.Add(a, uint32(yL+aI<<2)))
	rr = *(*int32)(unsafe.Add(a, uint32(it)))
	if rr < 1073741824 {
		rt = rr
		iv = it
		goto cv
	}
	iw = it
cw:
	K = iw
	du = aI + 1
ft:
	rG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	yU = m.G31
	if rG == yU {
		goto fu
	}
	yV = m.G30
	if rG != yV {
		goto fv
	}
	rH = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if rH != 2 {
		dv = rH
		goto cx
	}
	rI = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rJ = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < rJ {
		rK = rI
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = rJ + 1
	yW = *(*int32)(unsafe.Add(a, uint32(K)+12))
	rK = yW
fw:
	ix = *(*int32)(unsafe.Add(a, uint32(rK)+4))
	rL = *(*int32)(unsafe.Add(a, uint32(ix)))
	if rL <= 1073741823 {
		iA = ix
		rS = eZ
		rT = rL
		goto cy
	}
	dw = ix
	dx = eZ
cz:
	rU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < rU {
		aE = dw
		Q = dx
		goto A
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = rV
	if rV == 0 {
		r1 = dw
		r2 = K
		r3 = dx
		goto cA
	}
	aE = dw
	Q = dx
A:
	if G == 0 {
		goto aD
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < r4 {
		goto aD
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = r5
	if r5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aD:
	if F == 0 {
		goto aE
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < r6 {
		goto aE
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = r7
	if r7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aE:
	iD = 0
	r8 = Fn2159(m, Q, aE)
	a = m.M
	if iD <= r8 {
		goto fx
	}
	se = 1039
fy:
	s8 = J
	s9 = se
	ta = iD
	tb = 0
	tc = aE
	td = Q
	te = O
	tf = x
	tg = E
	goto a0
fo:
	yI = m.Env.PySet_Add(m, o, x)
	a = m.M
	if yI != -1 {
		r = O
		f = x
		g = E
		j = l
		p = w
		s = q
		aA = cC
		goto g
	}
	e6 = 1045
	goto q
fq:
	eW = 0
	yE = m.Env.PySet_Add(m, o, cH)
	a = m.M
	if yE == -1 {
		e1 = cH
		e2 = 1037
		e3 = eW
		e4 = d
		e5 = e
		goto r
	}
	rj = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < rj {
		goto cB
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = rk
	if rk != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cB:
	rl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	yF = m.G30
	if rl == yF {
		goto fz
	}
	yG = m.G31
	if rl != yG {
		goto fA
	}
fz:
	rm = 0
	rn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < rn {
		J = l
		is = rm
		eY = rm
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = rn + 1
	ro = 0
	J = l
	is = ro
	eY = ro
	goto aC
fA:
	eX = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if eX == 0 {
		e6 = 1038
		goto q
	}
	yH = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	rp = *(*int32)(unsafe.Add(a, uint32(yH)+112))
	if rp != 0 {
		J = eX
		is = -1
		eY = rp
		goto aC
	}
	e1 = eX
	e2 = 1038
	e3 = 0
	e4 = d
	e5 = e
	goto r
z:
	rw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < rw {
		goto cC
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = rx
	if rx != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cC:
	ry = 0
	rz = Fn2159(m, E, x)
	a = m.M
	if ry <= rz {
		goto fB
	}
	rF = 1042
fC:
	a0 = 0
	bc = a0
	bd = b
	be = a0
	bf = h
	bg = rF
	bh = q
	bi = n
	bj = a0
	bk = a0
	bl = a0
	bm = a0
	bn = F
	bo = G
	bp = O
	bq = x
	br = E
	bs = l
	bt = t
	bu = o
	bv = k
	bw = c
	bx = i
	by = w
	bz = ry
	bA = u
	bB = a0
	bC = a0
	goto c
fr:
	ru = m.T0[eY].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if ru != 0 {
		K = ru
		du = aI
		goto ft
	}
	rv = m.Env.PyErr_Occurred(m)
	a = m.M
	if rv == 0 {
		goto z
	}
	yM = m.G25
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	yO = Fn1841(m, rv, yN)
	a = m.M
	if yO != 0 {
		goto fD
	}
	e1 = J
	e2 = 1038
	e3 = eW
	e4 = F
	e5 = G
	goto r
cv:
	*(*int32)(unsafe.Add(a, uint32(iv))) = rt + 1
	iw = iv
	goto cw
fs:
	if rq <= aI {
		goto z
	}
	iu = *(*int32)(unsafe.Add(a, uint32(J+16+aI<<2)))
	rs = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < rs {
		iw = iu
		goto cw
	}
	rt = rs
	iv = iu
	goto cv
fD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
fB:
	if rz == 0 {
		d = F
		e = G
		r = O
		f = x
		g = E
		j = l
		p = w
		s = q
		aA = cC
		goto g
	}
	yP = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[41])))
	yQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	rB = *(*int32)(unsafe.Add(a, uint32(yQ)+72))
	if rB == 0 {
		goto fE
	}
	yR = m.T0[rB].(func(*base.Module, int32, int32) int32)(m, q, rA)
	a = m.M
	bV = yR
fF:
	if bV != 0 {
		goto fG
	}
	rF = 1043
	goto fC
fE:
	yS = m.Env.PyObject_GetAttr(m, q, rA)
	a = m.M
	bV = yS
	goto fF
fG:
	rC = 0
	yT = m.Env.PyDict_SetItem(m, k, bV, x)
	a = m.M
	if !(rC <= yT) {
		e1 = bV
		e2 = 1043
		e3 = rC
		e4 = F
		e5 = G
		goto r
	}
	rD = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < rD {
		d = F
		e = G
		r = O
		f = x
		g = E
		j = l
		p = w
		s = q
		aA = cC
		goto g
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = rE
	if rE != 0 {
		d = F
		e = G
		r = O
		f = x
		g = E
		j = l
		p = w
		s = q
		aA = cC
		goto g
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	d = F
	e = G
	r = O
	f = x
	g = E
	j = l
	p = w
	s = q
	aA = cC
	goto g
cD:
	goto c8
cA:
	m.Env.X_Py_Dealloc(m, r2)
	a = m.M
	aE = r1
	Q = r3
	goto A
fv:
	iB = 1038
	ay = m.Env.PyObject_GetIter(m, K)
	a = m.M
	if ay == 0 {
		dA = K
		dB = J
		dC = iB
		dD = eW
		dE = F
		dF = G
		goto h
	}
	rW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < rW {
		goto cE
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = rX
	if rX != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cE:
	y4 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(y4)+112))
	bW = m.T0[iC].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	if bW != 0 {
		goto fH
	}
	sh = 0
	goto cD
cy:
	*(*int32)(unsafe.Add(a, uint32(iA))) = rT + 1
	dw = iA
	dx = rS
	goto cz
fI:
	e0 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	rQ = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < rQ {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = rQ + 1
fJ:
	iz = *(*int32)(unsafe.Add(a, uint32(K)+20))
	rR = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741824 <= rR {
		dw = iz
		dx = e0
		goto cz
	}
	iA = iz
	rS = e0
	rT = rR
	goto cy
cx:
	if dv < 3 {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	yX = m.G1
	yY = m.G24
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)))
	y0 = m.Env.PyErr_Format(m, yZ, yX+94881, b+16)
	a = m.M
	dA = K
	dB = J
	dC = 1038
	dD = eW
	dE = F
	dF = G
	goto h
fu:
	rM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if rM == 2 {
		goto fI
	}
	dv = rM
	goto cx
fK:
	iy = 0
	rN = 1038
	if dv < iy {
		dA = K
		dB = J
		dC = rN
		dD = iy
		dE = F
		dF = G
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dv
	rO = m.G1
	if dv == 1 {
		goto fL
	}
	rP = 24961
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = rO + rP
	y1 = m.G24
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)))
	y3 = m.Env.PyErr_Format(m, y2, rO+48057, b+32)
	a = m.M
	dA = K
	dB = J
	dC = rN
	dD = iy
	dE = F
	dF = G
	goto h
fL:
	rP = 95378
	goto fM
fH:
	dy = m.T0[iC].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	if dy == 0 {
		sh = 1
		goto cD
	}
	rY = 0
	y5 = m.T0[iC].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	y6 = Fn2080(m, y5, 2)
	a = m.M
	if !(rY <= y6) {
		cI = 0
		fm = dy
		fn = cI
		cK = J
		fo = bW
		fp = iB
		fq = cI
		fr = q
		fs = rY
		ft = cI
		fu = F
		fv = G
		fw = O
		fx = x
		fy = E
		fz = l
		fA = cI
		fB = ay
		fC = t
		fD = o
		fE = k
		fF = c
		fG = i
		fH = w
		fI = cI
		fJ = cI
		fK = u
		goto n
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < rZ {
		aE = dy
		Q = bW
		goto A
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = r0
	if r0 != 0 {
		aE = dy
		Q = bW
		goto A
	}
	r1 = dy
	r2 = ay
	r3 = bW
	goto cA
fN:
	y9 = m.Env.PySet_Add(m, o, cJ)
	a = m.M
	if y9 != -1 {
		goto fO
	}
	sm = cJ
	sn = J
	so = sd
	sp = iD
	sq = 0
	sr = aE
	ss = Q
	goto ba
fx:
	if r8 == 0 {
		F = aE
		G = Q
		aI = du
		goto y
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < r9 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = r9 + 1
fP:
	sa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = sa
	y7 = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Q
	cJ = m.Env.PyObject_VectorcallMethod(m, y8, b+192, int32(-2147483647), sa)
	a = m.M
	sb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < sb {
		goto cF
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = sc
	if sc != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cF:
	sd = 1041
	if cJ != 0 {
		goto fN
	}
	se = sd
	goto fy
fO:
	sf = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < sf {
		F = aE
		G = Q
		aI = du
		goto y
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = sg
	if sg != 0 {
		F = aE
		G = Q
		aI = du
		goto y
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	F = aE
	G = Q
	aI = du
	goto y
da:
	sl = 95378
	goto db
c6:
	sT = 95378
	goto c7
}
func Fn8462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, vP, b, vQ, vR, vS, vT, jP, jQ, jR, jS, cP, vU, vV, aM, jT int32
	var vW, vX, fO, fP, jU, jV, jW, jX, cQ, jY, jZ, vY, vZ, v0, cR, v1 int32
	var j0, j1, j2, fQ, bX, j3, j4, fR, j5, j6, j7, j8, j9, ka, v2, v3 int32
	var v4, v5, v6, fS, v7, v8, A, fT, v9, kb, kc, wa, wb, wc, wd, we int32
	var wf, wg, wh, wi, wj, wk, dQ, kd, wl, dR, fU, ke, p, fV, dS, cS int32
	var wm, kf, kg, kh, ki, dT, wn, kj, kk, wo, fW, kl, fX, wp, dU, ab int32
	var fY, dV, br, ap, dW, km, kn, wq, dX, ko, dY, dZ, d0, wr, kp, ws int32
	var kq, wt, kr, wu, fZ, f0, f1, f2, ks, wv, kt, ku, ww, kv, E, kw int32
	var kx, ky, wx, wy, wz, wA, wB, kz, wC, wD, aq, f3, f4, f5, wE, kA int32
	var wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO, wP, wQ, cT, f6, kB, kC int32
	var f7, f8, kD, wR, wS, kE, kF, wT, wU, wV, kG, kH, kI, kJ, kK, kL int32
	var kM, kN, kO, f9, kP, kQ, wW, kR, kS, bY, kT, kU, wX, ga, wY, cU int32
	var kV, kW, wZ, w0, w1, kX, ac, w2, kY, d1, w3, w4, w5, kZ, bZ, w6 int32
	var w7, k0, k1, k2, w8, w9, gb, gc, k3, k4, k5, k6, k7, k8, cV, xa int32
	var xb, xc, d2, k9, la, gd, lb, lc, ld, le, lf, lg, d3, ge, lh, li int32
	var lj, xd, lk, xe, ll, xf, xg, B, lm, ln, xh, xi, b0, gf, lo, xj int32
	var lp, lq, xk, xl, xm, xn, xo, xp, xq, xr, lr, ls, xs, b1, cW, d int32
	var lt, lu, lv, lw, xt, cX, lx, xu, ly, xv, xw, c, d4, lz, lA, gg int32
	var lB, lC, gh, lD, aN, xx, cY, lE, xy, xz, xA, gi, gj, lF, lG, xB int32
	var xC, lH, lI, gk, lJ, lK, d5, bs, xD, gl, aO, xE, lL, cZ, lM, d6 int32
	var lN, xF, ar, aP, aQ, lO, xG, gm, xH, d7, lP, lQ, xI, xJ, xK, lR int32
	var xL, xM, lS, xN, lT, xO, xP, xQ, xR, xS, d8, bt, xT, xU, gn, c0 int32
	var lU, lV, gp, gq, gr, lW, lX, d9, aR, ea, xV, xW, xX, lY, lZ, gs int32
	var l2, l3, gt, l4, l5, eb, xY, l6, xZ, l7, x0, x1, gu, gv, l8, l9 int32
	var gw, h, ma, mb, mc, md, me, mf, mg, mh, x2, x3, x4, mi, gx, mj int32
	var mk, ml, mm, ec, mn, mo, mp, ed, mq, mr, ee, ef, gy, ms, eg, mt int32
	var mu, x5, gz, x6, c1, mv, mw, x7, x8, x9, mx, my, mz, ya, mA, gA int32
	var yb, yc, yd, ye, yf, yg, aS, yh, yi, b2, mB, mC, mD, mE, yj, yk int32
	var yl, ym, gB, gC, mF, mG, yn, gD, yo, gE, mH, yp, yq, yr, ys, gF int32
	var gG, gH, mI, mJ, mK, yt, yu, c2, mL, eh, mM, yv, mN, yw, yx, yy int32
	var mO, ei, mP, mQ, gI, mR, mS, yz, yA, mT, mU, mV, mW, yB, yC, yD int32
	var yE, ej, ek, yF, gJ, yG, mX, yH, yI, yJ, yK, gK, gL, gM, mY, mZ int32
	var m0, yL, yM, c3, m1, el, m2, yN, m3, yO, yP, yQ, m4, em, m5, m6 int32
	var gN, m7, m8, e, gO, m9, C, yR, na, nb, yS, c4, gP, nc, gQ, nd int32
	var ne, nf, ng, c5, nh, gR, gS, gT, yT, yU, gU, ni, yV, yW, yX, yY int32
	var gV, nj, yZ, y0, y1, c6, nk, en, c7, bu, nl, nm, gW, y2, y3, nn int32
	var gX, c8, y4, y5, y6, no, gY, np, nq, nr, y7, c9, y8, y9, za, gZ int32
	var eo, g0, ns, zb, zc, nt, zd, ze, nu, nv, nw, nx, ny, nz, g1, nA int32
	var nB, nC, g2, nD, nE, g3, ep, zf, zg, da, g4, zh, zi, g5, g6, nF int32
	var nG, g7, g8, g9, nH, nI, eq, er, zj, zk, zl, zm, nJ, ha, nK, nL int32
	var nM, nN, es, hb, nO, nP, zn, nQ, zo, hc, nR, b3, zp, hd, zq, zr int32
	var nS, zs, nT, zt, zu, he, zv, zw, nU, zx, nV, zy, zz, zA, zB, nW int32
	var et, nX, nY, eu, hf, nZ, n0, n1, n2, zC, hg, zD, zE, hh, zF, hi int32
	var n3, n4, hj, zG, hk, zH, zI, db, hl, o, hm, aT, hn, n5, n6, n7 int32
	var n8, n9, oa, ob, zJ, zK, zL, zM, ad, oc, zN, zO, zP, zQ, od, oe int32
	var zR, ev, of, og, oh, oi, zS, zT, ho, zU, oj, zV, zW, zX, zY, bv int32
	var ew, hp, zZ, z0, aU, z1, z2, hq, dc, ok, ol, hr, hs, om, on, bw int32
	var ex, ey, z3, z4, z5, oo, op, oq, or, ez, ht, os, ot, ou, z6, ov int32
	var z7, ow, z8, dd, z9, hu, ox, oy, de, f, g, oz, Aa, Ab, Ac, oA int32
	var oB, oC, oD, hv, oE, oF, eA, Ad, oG, hw, oH, hx, oI, hy, oJ, oK int32
	var eB, Ae, Af, Ag, oL, hz, oM, oN, b4, q, aV, Ah, Ai, Aj, Ak, oO int32
	var oP, Al, eC, oQ, oR, oS, eD, Am, An, D, oT, oU, Ao, Ap, Aq, Ar int32
	var oV, oW, oX, eE, As, oY, At, Au, oZ, Av, o0, Aw, Ax, eF, Ay, o1 int32
	var Az, o2, AA, hA, o3, o4, hB, o5, o6, o7, AB, hC, o8, AC, AD, ae int32
	var df, AE, AF, as, hD, AG, AH, o9, AI, pa, AJ, AK, hE, AL, AM, aW int32
	var AN, pb, pc, pd, AO, eG, pe, pf, AP, AQ, hF, eH, pg, ph, pi, pj int32
	var pk, dg, pl, AR, AS, AT, AU, hG, pm, pn, po, pp, hH, pq, eI, AV int32
	var b5, hI, pr, ps, hJ, aX, pt, AW, AX, AY, AZ, A0, pu, pv, A1, A2 int32
	var eJ, pw, px, py, hK, A3, hL, pz, A4, A5, af, eK, A6, A7, pA, b6 int32
	var A8, A9, pB, Ba, Bb, Bc, Bd, hM, Be, hN, Bf, Bg, b7, hO, pC, pD int32
	var hP, hQ, hR, pE, pF, dh, eL, eM, Bh, Bi, Bj, hS, pG, pH, pI, hT int32
	var pJ, pK, pL, pM, Bk, b8, hU, pN, pO, aY, pP, Bl, Bm, Bn, Bo, Bp int32
	var pQ, pR, Bq, Br, eN, pS, pT, pU, eO, Bs, hV, pV, Bt, Bu, ag, eP int32
	var Bv, Bw, pW, b9, Bx, By, pX, Bz, BA, BB, BC, bx, BD, hW, BE, BF int32
	var hX, hY, pY, pZ, hZ, h0, h1, p0, p1, eQ, eR, BG, BH, BI, BJ, p2 int32
	var p3, h2, p4, p5, h3, p6, BK, ca, h4, p7, p8, p9, qa, BL, di, BM int32
	var BN, eS, qb, BO, dj, qc, BP, BQ, ah, at, au, BR, F, G, H, I int32
	var J, qd, BS, h5, qe, BT, BU, aZ, qf, BV, BW, av, BX, qg, BY, BZ int32
	var B0, B1, h6, h7, B2, B3, h8, h9, qh, qi, qj, qk, ql, qm, dk, B4 int32
	var B5, B6, B7, ia, qn, qo, qp, qq, qr, qs, eT, ib, qt, qu, i, a0 int32
	var qv, B8, B9, Ca, Cb, qw, qx, Cc, eU, qy, qz, qA, ic, Cd, Ce, Y int32
	var qB, qC, Cf, Cg, Ch, Ci, qD, qE, qF, K, Cj, qG, Ck, qH, Cl, Cm int32
	var id, qI, Cn, Co, cb, Cp, Cq, qJ, qK, ie, Cr, qL, Cs, Ct, Cu, Cv int32
	var ig, ih, Cw, Cx, ii, dl, qM, qN, ij, ik, il, qO, qP, eV, dm, eW int32
	var Cy, Cz, CA, im, qQ, qR, qS, in, qT, qU, qV, qW, eX, io, qX, qY int32
	var CB, ip, iq, qZ, eY, ir, CC, q0, is, q1, q2, q3, it, q4, q5, iu int32
	var a1, CD, CE, q6, q7, CF, iv, q8, CG, CH, by, iw, CI, CJ, q9, CK int32
	var ra, CL, rb, CM, CN, bz, ix, CO, CP, iy, rc, rd, a2, re, rf, cc int32
	var rg, rh, iz, CQ, CR, iA, iB, ri, rj, iC, iD, iE, rk, rl, eZ, e0 int32
	var CS, CT, CU, CV, rm, rn, iF, ro, rp, rq, rr, rs, e1, iG, rt, ru int32
	var rv, cd, ce, cf, dn, CW, iH, rw, CX, CY, cg, e2, CZ, C0, C1, e3 int32
	var rx, iI, C2, iJ, iK, ry, rz, rA, C3, iL, do, iM, a3, iN, ch, iO int32
	var rB, rC, C4, C5, bA, rD, rE, rF, rG, rH, rI, rJ, C6, C7, C8, C9 int32
	var dp, Da, Db, Dc, rK, rL, iP, rM, rN, rO, rP, rQ, iQ, rR, rS, rT int32
	var rU, rV, Dd, iR, ai, a4, rW, De, Df, Dg, iS, rX, rY, rZ, Dh, Di int32
	var iT, r0, r1, iU, r2, r3, ci, r4, r5, r6, iV, dq, Dj, Dk, Dl, Dm int32
	var Dn, Do, iW, r7, r8, r9, iX, Dp, iY, iZ, sa, sb, sc, Dq, i0, cj int32
	var i1, sd, i2, a5, i3, Dr, Ds, aw, se, sf, sg, ck, Dt, Du, Dv, sh int32
	var Dw, Dx, si, sj, sk, e4, i4, sl, sm, sn, so, Dy, i5, cl, i6, sp int32
	var Dz, DA, DB, i7, sq, sr, ss, st, DC, DD, DE, j, k, l, DF, cm int32
	var DG, DH, DI, DJ, DK, DL, su, cn, sv, e5, DM, DN, Z, DO, e6, DP int32
	var DQ, DR, sw, ax, DS, e7, DT, DU, DV, sx, a6, DW, DX, sy, DY, DZ int32
	var sz, sA, sB, sC, sD, dr, sE, sF, sG, sH, D0, D1, i8, i9, sI, sJ int32
	var sK, sL, sM, ja, sN, ds, D2, sO, sP, sQ, sR, sS, jb, D3, jc, sT int32
	var sU, jd, sV, e8, e9, fa, fb, a7, D4, sW, sX, D5, D6, D7, D8, D9 int32
	var Ea, co, sY, Eb, Ec, Ed, sZ, s0, s1, s2, je, s3, fc, fd, fe, ff int32
	var s4, fg, bB, bC, bD, s5, fh, fi, ay, az, aA, aB, aC, n, aa, Ee int32
	var Ef, Eg, Eh, s6, Ei, s7, jf, s8, jg, jh, s9, ta, ji, tb, Ej, dt int32
	var tc, jj, jk, td, Ek, te, jl, cp, El, Em, En, fj, jm, tf, jn, tg int32
	var Eo, th, jo, ti, Ep, tj, du, jp, Eq, fk, tk, tl, cq, fl, fm, Er int32
	var Es, fn, tm, tn, to, tp, tq, tr, jq, ts, jr, tt, Et, dv, tu, Eu int32
	var js, Ev, dw, tv, tw, Ew, Ex, Ey, tx, jt, fo, L, Ez, fp, fq, EA int32
	var EB, EC, ty, aj, ED, fr, EE, EF, EG, tz, a8, EH, EI, tA, EJ, EK int32
	var tB, tC, tD, tE, tF, dx, tG, tH, tI, tJ, EL, EM, fs, ju, tK, tL int32
	var tM, tN, cr, dy, tO, tP, dz, tQ, tR, tS, tT, tU, tV, dA, dB, EN int32
	var tW, tX, ft, tY, tZ, aD, aE, aF, dC, bE, t0, t1, t2, t3, t4, t5 int32
	var t6, t7, aG, EO, EP, t8, t9, ua, jv, ub, dD, uc, jw, ud, cs, ct int32
	var jx, ue, uf, ug, fu, uh, ui, uj, uk, ul, um, cu, fv, fw, EQ, ER int32
	var fx, un, uo, up, uq, ur, us, cv, ES, ET, EU, bF, bG, fy, bH, ut int32
	var fz, uu, uv, uw, ux, dE, uy, uz, fA, uA, EV, EW, uB, EX, EY, uC int32
	var uD, uE, jy, uF, uG, fB, fC, jz, EZ, E0, a9, E1, E2, aH, jA, jB int32
	var uH, uI, uJ, uK, dF, uL, uM, E3, E4, E5, uN, uO, uP, uQ, fD, jC int32
	var uR, uS, uT, bI, bJ, bK, jD, fE, fF, uU, uV, uW, ba, uX, uY, bb int32
	var cw, cx, uZ, ak, al, am, an, u0, cy, cz, cA, cB, cC, cD, u1, r int32
	var s, t, u, v, w, x, y, jE, jF, jG, jH, jI, jJ, jK, jL, jM int32
	var jN, N, O, P, Q, R, S, T, U, V, W, X, u2, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, fG, fH, fI, fJ, bp, u3 int32
	var u4, u5, u6, u7, u8, u9, bq, bL, bM, bN, bO, bP, bQ, bR, aI, bS int32
	var bT, bU, bV, bW, va, vb, aJ, ao, aK, aL, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, fK, vc, vd, ve, vf, fL, vg, vh, fM, vi, vj int32
	var fN, vk, vl, vm, vn, vo, vp, vq, dG, dH, dI, dJ, dK, vr, dL, dM int32
	var dN, dO, dP, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB, vC, vD, vE int32
	var vF, vG, vH, vI, vJ, vK, vL int32
	var E6, E7, vM, vN, E8, E9, vO, jO int64
	var Fa float64
	_, _, _, _, _ = v6, wo, wB, Es, ER
	z = 0
	vP = m.G0
	b = vP - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	vQ = m.G12
	if l1 == vQ {
		goto aT
	}
	vR = m.G11
	if l1 == vR {
		goto aT
	}
	vS = m.G5
	if l1 != vS {
		goto dI
	}
aT:
	vT = m.G12
	jR = base.B2i32(l1 == vT)
dJ:
	if jR != 0 {
		goto dK
	}
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jS
	cP = 1663
	vU = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[42])))
	aM = Fn8058(m, vV)
	a = m.M
	if aM != 0 {
		goto dL
	}
	jT = 0
	ak = jT
	al = cP
	am = jS
	an = jT
e:
	u0 = 0
	cy = ak
	cz = al
	cA = am
	cB = an
	cC = u0
	cD = u0
n:
	u1 = 0
	r = cy
	s = cz
	t = cA
	u = cB
	v = u1
	w = cC
	x = cD
	y = u1
b:
	jE = b
	jF = r
	jG = s
	jH = t
	jI = u
	jJ = v
	jK = w
	jL = x
	jM = y
	jN = 0
aU:
	N = jE
	O = jF
	P = jG
	Q = jH
	R = jI
	S = jJ
	T = jK
	U = jL
	V = jM
	W = jN
	X = 0
d:
	u2 = 0
	bc = N
	bd = O
	be = P
	bf = Q
	bg = R
	bh = S
	bi = T
	bj = U
	bk = u2
	bl = u2
	bm = V
	bn = W
	bo = X
h:
	ao = bc
	aK = 0
	aL = bd
	cE = be
	cF = bf
	cG = bg
	cH = bh
	cI = bi
	cJ = bj
	cK = bk
	cL = bl
	cM = bm
	cN = bn
	cO = bo
o:
	fK = *(*int32)(unsafe.Add(a, uint32(ao)+108))
	if fK == 0 {
		goto L
	}
	vc = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < vc {
		goto L
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = vd
	if vd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
L:
	if aK == 0 {
		goto M
	}
	ve = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ve {
		goto M
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = vf
	if vf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
M:
	fL = *(*int32)(unsafe.Add(a, uint32(ao)+104))
	if fL == 0 {
		goto N
	}
	vg = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < vg {
		goto N
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = vh
	if vh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
N:
	fM = *(*int32)(unsafe.Add(a, uint32(ao)+76))
	if fM == 0 {
		goto O
	}
	vi = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < vi {
		goto O
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = vj
	if vj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
O:
	fN = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	if fN == 0 {
		goto P
	}
	vk = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < vk {
		goto P
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = vl
	if vl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
P:
	vm = m.G1
	Fn8063(m, vm+50180, cE, vm+1558)
	a = m.M
	vn = 0
	if aL == vn {
		goto Q
	}
	vo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < vo {
		goto Q
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = vp
	if vp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
Q:
	vq = ao
	dG = cK
	dH = cF
	dI = cG
	dJ = cH
	dK = cI
	vr = vn
	dL = cJ
	dM = cL
	dN = cM
	dO = cN
	dP = cO
dM:
	if dH == 0 {
		goto R
	}
	vs = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < vs {
		goto R
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = vt
	if vt != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
R:
	if dI == 0 {
		goto S
	}
	vu = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < vu {
		goto S
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = vv
	if vv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
S:
	if dK == 0 {
		goto T
	}
	vw = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < vw {
		goto T
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = vx
	if vx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
T:
	if dL == 0 {
		goto U
	}
	vy = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < vy {
		goto U
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = vz
	if vz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
U:
	if dN == 0 {
		goto V
	}
	vA = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < vA {
		goto V
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = vB
	if vB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
V:
	if dJ == 0 {
		goto W
	}
	vC = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < vC {
		goto W
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = vD
	if vD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
W:
	if dO == 0 {
		goto X
	}
	vE = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < vE {
		goto X
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = vF
	if vF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
X:
	if dP == 0 {
		goto Y
	}
	vG = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < vG {
		goto Y
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = vH
	if vH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
Y:
	if dM == 0 {
		goto Z
	}
	vI = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < vI {
		goto Z
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = vJ
	if vJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
Z:
	if dG == 0 {
		goto aa
	}
	vK = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < vK {
		goto aa
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = vL
	if vL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
aa:
	m.G0 = vq + 112
	return vr
aV:
	aJ = 0
	ao = b
	aK = p
	aL = l1
	cE = fS
	cF = aJ
	cG = aJ
	cH = aJ
	cI = aJ
	cJ = aJ
	cK = fR
	cL = aJ
	cM = aJ
	cN = aJ
	cO = aJ
	goto o
i:
	va = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < va {
		goto aW
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = vb
	if vb != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aW:
	ao = b
	aK = bM
	aL = bL
	cE = bN
	cF = bO
	cG = bP
	cH = bQ
	cI = bR
	cJ = bS
	cK = fR
	cL = bT
	cM = bU
	cN = bV
	cO = bW
	goto o
aX:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(u8))) = bq
	bL = u3
	bM = u4
	bN = u5
	bO = u6
	bP = u7
	bQ = bq
	bR = bq
	aI = u9
	bS = bq
	bT = bq
	bU = bq
	bV = bq
	bW = bq
	goto i
u:
	bp = 0
	bL = l1
	bM = fG
	bN = fH
	bO = bp
	bP = bp
	bQ = bp
	bR = bp
	aI = fI
	bS = bp
	bT = fJ
	bU = bp
	bV = bp
	bW = bp
	goto i
m:
	uZ = 0
	ak = cw
	al = cx
	am = uZ
	an = uZ
	goto e
dI:
	jP = 0
	jQ = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if jP <= jQ {
		jR = jQ
		goto dJ
	}
	cw = jP
	cx = 1662
	goto m
aY:
	cw = bY
	cx = 1668
	goto m
aZ:
	bb = 0
	bL = bY
	bM = uX
	bN = uY
	bO = bb
	bP = bb
	bQ = bb
	bR = bb
	aI = ac
	bS = bb
	bT = kY
	bU = bb
	bV = bb
	bW = bb
	goto i
a0:
	uX = 0
	uY = 1669
	goto aZ
a1:
	ba = 0
	bc = b
	bd = uU
	be = uV
	bf = uW
	bg = ba
	bh = ba
	bi = ba
	bj = ba
	bk = fR
	bl = ba
	bm = ba
	bn = ba
	bo = ba
	goto h
v:
	uU = fE
	uV = fF
	uW = 0
	goto a1
ab:
	fE = 0
	fF = jD
	goto v
j:
	cy = 0
	cz = bI
	cA = d
	cB = c
	cC = bJ
	cD = bK
	goto n
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fC
	E3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E3
	E4 = Fn8056(m, dF, uL, uM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E4
	E5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn8022(m, E5)
	a = m.M
	uN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = uN
	uO = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < uO {
		goto a3
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = uP
	if uP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
a3:
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uQ == 0 {
		bI = jz
		bJ = fC
		bK = uN
		goto j
	}
	fD = 0
	Fn8097(m, uQ, fD, fD, fD)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	uR = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < uR {
		goto a4
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = uS
	if uS != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
a4:
	uT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = uT
	cy = fD
	cz = jz
	cA = d
	cB = c
	cC = fC
	cD = uT
	goto n
dN:
	jA = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	uH = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < uH {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(jA))) = uH + 1
dO:
	uI = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < uI {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(jB))) = uI + 1
dP:
	uJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < uJ {
		goto a5
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = uK
	if uK != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a5:
	dF = jB
	uL = b + 28
	uM = 2
	goto a2
a6:
	aH = 0
	bL = aH
	bM = aH
	bN = 1680
	bO = d
	bP = c
	bQ = aH
	bR = aH
	aI = aN
	bS = aH
	bT = aH
	bU = aH
	bV = aH
	bW = aH
	goto i
a7:
	uA = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = EV
	EW = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = EW
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fA
	uB = *(*int32)(unsafe.Add(a, uint32(fA)+16))
	EX = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	EY = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	uC = Fn8292(m, b+80, 4, EX+EY+28, uB<<25>>31+int32(uint32(uB)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = uC
	if uC == 0 {
		goto a6
	}
	uD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < uD {
		goto a8
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = uE
	if uE != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a8:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	uF = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < uF {
		goto a9
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = uG
	if uG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
a9:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fB
	jz = 1681
	EZ = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[42])))
	a9 = Fn8058(m, E0)
	a = m.M
	if a9 == fB {
		bI = jz
		bJ = fC
		bK = fB
		goto j
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	E2 = m.G21
	if E1 == E2 {
		goto dN
	}
	dF = a9
	uL = b + 32
	uM = -2147483647
	goto a2
w:
	ut = *(*int32)(unsafe.Add(a, uint32(bs)+92))
	fz = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(ut))) = fy
	if fz == 0 {
		goto ac
	}
	uu = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < uu {
		goto ac
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = uv
	if uv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
ac:
	if bH == 0 {
		goto ad
	}
	uw = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < uw {
		goto ad
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ux
	if ux != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ad:
	dE = 0
	if bF == dE {
		ak = dE
		al = bG
		am = d
		an = c
		goto e
	}
	uy = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < uy {
		ak = dE
		al = bG
		am = d
		an = c
		goto e
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = uz
	if uz != 0 {
		ak = dE
		al = bG
		am = d
		an = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	ak = dE
	al = bG
	am = d
	an = c
	goto e
ae:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == n {
		fk = 1
		goto af
	}
	Ee = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	Ef = *(*int32)(unsafe.Add(a, uint32(Ee)+84))
	if -1 < Ef {
		goto ag
	}
	Eg = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if Eg&64 == 0 {
		goto ag
	}
	Eh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	s6 = *(*int32)(unsafe.Add(a, uint32(Eh)+84))
	if -1 < s6 {
		goto ba
	}
	Ei = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if Ei&64 == 0 {
		goto ba
	}
	s7 = 1
	if aa == n {
		dt = s7
		goto p
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aa)+172))
	if jf == 0 {
		goto dQ
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(jf)+8))
	if 1 <= s8 {
		goto dR
	}
	tc = 0
dS:
	fk = tc
af:
	tk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < tk {
		goto bb
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = tl
	if tl != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bb:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fm == 0 {
		goto bc
	}
	Er = *(*int32)(unsafe.Add(a, uint32(fm)+20))
	if Er == cq {
		goto bc
	}
	Es = m.Env.PyException_SetTraceback(m, fm, cq)
	a = m.M
bc:
	fn = *(*int32)(unsafe.Add(a, uint32(bs)+88))
	*(*int32)(unsafe.Add(a, uint32(bs)+88)) = fm
	if fn == 0 {
		goto ah
	}
	tm = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < tm {
		goto ah
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = tn
	if tn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
ah:
	if fl == 0 {
		goto ai
	}
	to = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < to {
		goto ai
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = tp
	if tp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
ai:
	if cq == 0 {
		goto aj
	}
	tq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < tq {
		goto aj
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = tr
	if tr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aj:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jq
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jq
	if fk != 0 {
		goto dT
	}
	bF = ar
	bG = 1686
	fy = aP
	bH = aQ
	goto w
f:
	cy = ay
	cz = az
	cA = aA
	cB = aB
	cC = 0
	cD = aC
	goto n
dK:
	fR = 0
	j5 = m.Env.PyObject_Size(m, l1)
	a = m.M
	if j5 != -1 {
		goto dU
	}
	jD = 1664
	goto ab
dL:
	vW = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	vX = m.G21
	if vW == vX {
		goto dV
	}
	cQ = aM
	jY = b + 84
	jZ = -2147483647
dW:
	vY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vY
	vZ = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v0
	cR = Fn8056(m, cQ, jY, jZ)
	a = m.M
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn8022(m, v1)
	a = m.M
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < j1 {
		goto bd
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = j2
	if j2 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bd:
	if cR != 0 {
		goto dX
	}
	fQ = 0
	ay = fQ
	az = cP
	aA = fQ
	aB = fQ
	aC = j0
	goto f
dV:
	fO = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	jU = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < jU {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = jU + 1
dY:
	jV = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < jV {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = jV + 1
dZ:
	jW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jW {
		goto be
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jX
	if jX != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
be:
	cQ = fP
	jY = b + 80
	jZ = 2
	goto dW
dX:
	bX = 0
	Fn8097(m, cR, bX, bX, bX)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < j3 {
		cw = bX
		cx = cP
		goto m
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = j4
	if j4 != 0 {
		cw = bX
		cx = cP
		goto m
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	cw = bX
	cx = cP
	goto m
dU:
	if j5 < 46 {
		goto d0
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j6 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j6 + 1
d1:
	j7 = m.Env.PyObject_Size(m, l1)
	a = m.M
	if j7 != -1 {
		goto d2
	}
	fE = l1
	fF = 1666
	goto v
d0:
	xd = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[46])))
	xe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(xe)+72))
	if ll == 0 {
		goto d3
	}
	xf = m.T0[ll].(func(*base.Module, int32, int32) int32)(m, l0, lk)
	a = m.M
	B = xf
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	lm = 1674
	if B == 0 {
		jD = lm
		goto ab
	}
	ln = *(*int32)(unsafe.Add(a, uint32(B)+4))
	xh = m.G34
	xi = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[47])))
	if ln != xh {
		goto d5
	}
	gf = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if gf&1 == 0 {
		goto d6
	}
	lo = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < lo {
		cW = B
		d = b0
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = lo + 1
	xj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cW = xj
	d = b0
bf:
	lt = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < lt {
		goto bg
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = lu
	if lu != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l1
	lv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < lv {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = lv + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	lw = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xt
	cX = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cX
	if cX == 0 {
		goto d8
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lx {
		ly = cX
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = lx + 1
	xu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ly = xu
d9:
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[50])))
	c = m.Env.PyObject_VectorcallMethod(m, xw, b+80, int32(-2147483646), ly)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d4 == 0 {
		goto ak
	}
	lz = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < lz {
		goto ak
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = lA
	if lA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lB = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < lB {
		goto bh
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = lC
	if lC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if c != 0 {
		goto ea
	}
d8:
	uU = 0
	uV = 1675
	uW = d
	goto a1
d2:
	if 101 <= j7 {
		goto eb
	}
	bY = l1
ec:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kT
	kU = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[51])))
	ga = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[42])))
	wY = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	cU = m.Env.X_PyDict_GetItem_KnownHash(m, wX, ga, wY)
	a = m.M
	if cU == kT {
		goto ed
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < kV {
		ac = cU
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = kV + 1
	ac = cU
bi:
	w2 = m.G1
	kY = 0
	d1 = m.Env.PyObject_Repr(m, bY)
	a = m.M
	if d1 == kY {
		goto a0
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[52])))
	w4 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	w5 = m.G20
	if w4 == w5 {
		bZ = d1
		goto ee
	}
	kZ = Fn8249(m, d1, w3)
	a = m.M
	if kZ == 0 {
		goto a0
	}
	bZ = kZ
ee:
	w6 = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[53])))
	k0 = m.Env.PyUnicode_Concat(m, w7, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k0
	if k0 != 0 {
		goto ef
	}
	uX = bZ
	uY = 1668
	goto aZ
eb:
	j8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+56))
	if j9 == 0 {
		goto eg
	}
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	if ka != 0 {
		goto eh
	}
eg:
	v2 = *(*int32)(unsafe.Add(a, uint32(j8)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v2
	v3 = m.G1
	v4 = m.G10
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	v6 = m.Env.PyErr_Format(m, v5, v3+58379, b)
	a = m.M
	fE = l1
	fF = 1667
	goto v
eh:
	fS = 1667
	v7 = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[54])))
	A = m.T0[ka].(func(*base.Module, int32, int32) int32)(m, l1, v8)
	a = m.M
	if A == 0 {
		fE = l1
		fF = fS
		goto v
	}
	fT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	v9 = m.G20
	if fT != v9 {
		goto ei
	}
	kb = *(*int32)(unsafe.Add(a, uint32(A)))
	if kb <= 1073741823 {
		goto ej
	}
	p = A
al:
	fV = m.Env.PyObject_Size(m, l1)
	a = m.M
	if fV == -1 {
		goto aV
	}
	dS = fV + -90
	cS = b + 95
ek:
	wm = m.G1
	kf = 100
	kg = base.I32_div_s(dS, kf)
	kh = dS - kg*kf
	ki = kh >> 31
	dT = kh ^ ki - ki
	wn = int32(*(*uint16)(unsafe.Add(a, uint32(wm+451376+dT<<1))))
	*(*uint16)(unsafe.Add(a, uint32(cS+-3))) = uint16(wn)
	kj = cS + -2
	if 198 < uint32(dS+99) {
		dS = kg
		cS = kj
		goto ek
	}
	kk = cS + -3
	wo = base.B2i32(uint32(dT) < 10)
	if uint32(dT) < 10 {
		goto el
	}
	fW = kk
em:
	kl = b + 94 - fW
	if 89 < fV {
		dU = fW
		ab = kl
		goto en
	}
	if uint32(dT) < 10 {
		goto eo
	}
	fX = cS + -4
ep:
	wp = 45
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(wp)
	dU = fX
	ab = kl + 1
en:
	if ab == 1 {
		goto eq
	}
	fY = 0
	if fY < ab {
		goto er
	}
	dV = fY
es:
	br = m.Env.PyUnicode_New(m, dV, int32(127))
	a = m.M
	if br != 0 {
		goto et
	}
	ap = 0
	ao = b
	aK = p
	aL = l1
	cE = fS
	cF = fY
	cG = ap
	cH = ap
	cI = ap
	cJ = ap
	cK = ap
	cL = ap
	cM = ap
	cN = ap
	cO = ap
	goto o
bj:
	if 1073741823 < fU {
		p = dR
		goto al
	}
	ke = fU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ke
	if ke != 0 {
		p = dR
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = dR
	goto al
ei:
	wa = m.G34
	if fT != wa {
		goto eu
	}
	wb = m.G34
	wc = *(*int32)(unsafe.Add(a, uint32(wb)+44))
	wd = m.T0[wc].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	dQ = wd
bk:
	if dQ != 0 {
		goto ev
	}
	kd = 0
	fG = kd
	fH = 1667
	fI = A
	fJ = kd
	goto u
ej:
	kc = kb + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = kc
	dR = A
	fU = kc
	goto bj
eu:
	we = m.G33
	if fT == we {
		wf = m.G33
		wg = *(*int32)(unsafe.Add(a, uint32(wf)+44))
		wh = m.T0[wg].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		dQ = wh
		goto bk
	}
	wi = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[52])))
	wk = m.Env.PyObject_Format(m, A, wj)
	a = m.M
	dQ = wk
	goto bk
ev:
	wl = *(*int32)(unsafe.Add(a, uint32(A)))
	dR = dQ
	fU = wl
	goto bj
el:
	fW = kj
	goto em
eo:
	fX = kk
	goto ep
x:
	kw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+56))
	if kx == 0 {
		goto ew
	}
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+4))
	if ky != 0 {
		goto ex
	}
ew:
	wx = *(*int32)(unsafe.Add(a, uint32(kw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = wx
	wy = m.G1
	wz = m.G10
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	wB = m.Env.PyErr_Format(m, wA, wy+58379, b+16)
	a = m.M
	kz = 0
	u3 = l1
	u4 = p
	u5 = 1667
	u6 = kz
	u7 = kz
	u8 = b + 108
	u9 = E
	goto aX
eq:
	ww = int32(*(*int8)(unsafe.Add(a, uint32(dU))))
	kv = m.Env.PyUnicode_FromOrdinal(m, ww)
	a = m.M
	if kv == 0 {
		goto aV
	}
	E = kv
	goto x
et:
	dW = dV - ab
	km = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if km&32 == 0 {
		goto ey
	}
	if km&64 != 0 {
		goto ez
	}
	kn = 28
eA:
	dX = br + kn
eB:
	if dW < 1 {
		goto bl
	}
	if dW == 0 {
		goto bl
	}
	base.MemoryFill(m, dX, int32(32), dW)
bl:
	if ab < 1 {
		E = br
		goto x
	}
	ko = ab & 3
	if uint32(ab) < 4 {
		f0 = 0
		goto eC
	}
	dY = 0
eD:
	dZ = dX + dW + dY
	d0 = dU + dY
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	*(*uint8)(unsafe.Add(a, uint32(dZ))) = uint8(wr)
	kp = 1
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(d0+kp))))
	*(*uint8)(unsafe.Add(a, uint32(dZ+kp))) = uint8(ws)
	kq = 2
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(d0+kq))))
	*(*uint8)(unsafe.Add(a, uint32(dZ+kq))) = uint8(wt)
	kr = 3
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(d0+kr))))
	*(*uint8)(unsafe.Add(a, uint32(dZ+kr))) = uint8(wu)
	fZ = dY + 4
	if ab&2147483644 != fZ {
		dY = fZ
		goto eD
	}
	if ko == 0 {
		E = br
		goto x
	}
	f0 = fZ
eC:
	f1 = dU + f0
	f2 = dX + (f0 + dV - ab)
	ks = ko
eE:
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
	*(*uint8)(unsafe.Add(a, uint32(f2))) = uint8(wv)
	kt = 1
	ku = ks + -1
	if ku != 0 {
		f1 = f1 + kt
		f2 = f2 + kt
		ks = ku
		goto eE
	}
	E = br
	goto x
er:
	dV = ab
	goto es
ey:
	wq = *(*int32)(unsafe.Add(a, uint32(br)+28))
	dX = wq
	goto eB
ez:
	kn = 20
	goto eA
ex:
	wC = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[55])))
	aq = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, l1, wD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	f3 = 0
	f4 = 1667
	if aq == f3 {
		fG = p
		fH = f4
		fI = E
		fJ = f3
		goto u
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	wE = m.G20
	if f5 != wE {
		goto eF
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if kA < 1073741824 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
eH:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kB = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < kB {
		goto bm
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = kC
	if kC != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
bm:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f7
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f8
	kD = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = wR
	wS = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = wS
	kE = *(*int32)(unsafe.Add(a, uint32(f7)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	kF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	wT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	wU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	wV = *(*int32)(unsafe.Add(a, uint32(f7)+8))
	kG = 25
	kH = 31
	kI = 2
	kJ = 7
	kK = Fn8292(m, b+80, 5, wT+wU+wV+15, kE<<(uint(kG)%32)>>(uint(kH)%32)+int32(uint32(kE)>>(uint(kI)%32))&kJ|(kF<<(uint(kG)%32)>>(uint(kH)%32)+int32(uint32(kF)>>(uint(kI)%32))&kJ))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kK
	if kK == f8 {
		fG = p
		fH = f4
		fI = E
		fJ = f8
		goto u
	}
	kL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kL {
		goto bn
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kM
	if kM != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bn:
	kN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kN {
		goto bo
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kO
	if kO != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bo:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	kP = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < kP {
		goto bp
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = kQ
	if kQ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	wW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < kR {
		goto bq
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = kS
	if kS != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bY = wW
	goto ec
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cT
	if cT == 0 {
		fG = p
		fH = f4
		fI = E
		fJ = f3
		goto u
	}
	goto eH
eF:
	wG = m.G34
	if f5 != wG {
		goto eI
	}
	wH = m.G34
	wI = *(*int32)(unsafe.Add(a, uint32(wH)+44))
	wJ = m.T0[wI].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	cT = wJ
	goto y
eG:
	*(*int32)(unsafe.Add(a, uint32(aq))) = kA + 1
	wF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cT = wF
	goto y
eI:
	wK = m.G33
	if f5 == wK {
		wL = m.G33
		wM = *(*int32)(unsafe.Add(a, uint32(wL)+44))
		wN = m.T0[wM].(func(*base.Module, int32) int32)(m, aq)
		a = m.M
		cT = wN
		goto y
	}
	wO = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[52])))
	wQ = m.Env.PyObject_Format(m, aq, wP)
	a = m.M
	cT = wQ
	goto y
ed:
	kW = m.Env.PyErr_Occurred(m)
	a = m.M
	if kW == 0 {
		goto eJ
	}
	wZ = m.G15
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	w1 = m.Env.PyErr_GivenExceptionMatches(m, kW, w0)
	a = m.M
	if w1 == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eJ:
	kX = Fn8070(m, ga)
	a = m.M
	if kX == 0 {
		goto aY
	}
	ac = kX
	goto bi
ef:
	k1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < k1 {
		goto br
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = k2
	if k2 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
br:
	w8 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	w9 = m.G21
	if w8 == w9 {
		goto eK
	}
	k7 = b + 32
	k8 = -2147483647
	cV = ac
eL:
	xa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = xa
	xb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = xb
	xc = Fn8056(m, cV, k7, k8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = xc
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d2 == 0 {
		goto am
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < k9 {
		goto am
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = la
	if la != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lb = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < lb {
		goto bs
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = lc
	if lc != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ld = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ld {
		goto bt
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = le
	if le != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bt:
	lf = 1668
	lg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if lg == 0 {
		cw = bY
		cx = lf
		goto m
	}
	d3 = 0
	Fn8097(m, lg, d3, d3, d3)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(b)+108))
	lh = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < lh {
		goto bu
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = li
	if li != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
bu:
	lj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lj
	ak = bY
	al = lf
	am = d3
	an = lj
	goto e
eK:
	gb = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	k3 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < k3 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = k3 + 1
eM:
	k4 = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < k4 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = k4 + 1
eN:
	k5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < k5 {
		goto bv
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = k6
	if k6 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bv:
	k7 = b + 28
	k8 = 2
	cV = gc
	goto eL
d3:
	xg = m.Env.PyObject_GetAttr(m, l0, lk)
	a = m.M
	B = xg
	goto d4
q:
	if b1 == 0 {
		jD = lm
		goto ab
	}
	cW = B
	d = b1
	goto bf
eO:
	lr = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if lp != 0 {
		goto eP
	}
	ls = lr
eQ:
	xs = m.Env.PyLong_FromLong(m, ls+1)
	a = m.M
	b1 = xs
	goto q
d5:
	xp = m.G33
	if ln != xp {
		goto eR
	}
	Fa = *(*float64)(unsafe.Add(a, uint32(B)+8))
	xq = m.Env.PyFloat_FromDouble(m, base.F64_add(Fa, float64(1)))
	a = m.M
	b1 = xq
	goto q
d6:
	lp = gf & 2
	lq = int32(uint32(gf) >> 3)
	if lq == 1 {
		goto eO
	}
	if lq != 2 {
		goto eS
	}
	E6 = int64(*(*uint32)(unsafe.Add(a, uint32(B)+16)))
	E7 = int64(*(*uint32)(unsafe.Add(a, uint32(B)+12)))
	vM = E6<<30 | E7
	if lp != 0 {
		goto eT
	}
	vN = vM
eU:
	xk = m.Env.PyLong_FromLongLong(m, vN+1)
	a = m.M
	b1 = xk
	goto q
eS:
	xl = m.G34
	xm = *(*int32)(unsafe.Add(a, uint32(xl)+48))
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	xo = m.T0[xn].(func(*base.Module, int32, int32) int32)(m, B, b0)
	a = m.M
	b1 = xo
	goto q
eT:
	vN = 0 - vM
	goto eU
eR:
	xr = m.Env.PyNumber_Add(m, B, b0)
	a = m.M
	b1 = xr
	goto q
eP:
	ls = 0 - lr
	goto eQ
ea:
	gh = 0
	lD = m.Env.PyObject_Size(m, c)
	a = m.M
	if lD == -1 {
		ak = gh
		al = 1679
		am = d
		an = c
		goto e
	}
	if 2 < lD {
		goto eV
	}
	aN = m.Env.PyUnicode_FromOrdinal(m, int32(51))
	a = m.M
	if aN != 0 {
		goto eW
	}
	ak = gh
	al = 1680
	am = d
	an = c
	goto e
eV:
	gj = Fn8344(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gj
	lF = 1684
	if gj == 0 {
		ak = gh
		al = lF
		am = d
		an = c
		goto e
	}
	lG = 0
	xB = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[58])))
	lH = m.Env.PySequence_Contains(m, gj, xC)
	a = m.M
	if lG <= lH {
		goto eX
	}
	lI = 0
	cy = lI
	cz = lF
	cA = d
	cB = c
	cC = lG
	cD = lI
	goto n
eW:
	xx = m.G1
	cY = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if cY == 0 {
		lE = 0
		u3 = lE
		u4 = lE
		u5 = 1680
		u6 = d
		u7 = c
		u8 = b + 76
		u9 = aN
		goto aX
	}
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[52])))
	xz = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	xA = m.G20
	if xz == xA {
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = cY
		fA = cY
		goto a7
	}
	gi = Fn8249(m, cY, xy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gi
	if gi != 0 {
		fA = gi
		goto a7
	}
	goto a6
eX:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	lJ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < lJ {
		goto bw
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = lK
	if lK != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
bw:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d5
	if lH != 1 {
		e = d5
		goto bx
	}
	bs = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	xD = *(*int32)(unsafe.Add(a, uint32(bs)+92))
	gl = xD
eY:
	aO = *(*int32)(unsafe.Add(a, uint32(gl)))
	if aO == 0 {
		goto eZ
	}
	xE = m.G5
	if aO != xE {
		goto e0
	}
eZ:
	lL = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	if lL != 0 {
		gl = lL
		goto eY
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	ar = cZ
	aP = cZ
	aQ = cZ
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	lO = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[51])))
	gm = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[59])))
	xH = *(*int32)(unsafe.Add(a, uint32(gm)+12))
	d7 = m.Env.X_PyDict_GetItem_KnownHash(m, xG, gm, xH)
	a = m.M
	if d7 == 0 {
		goto e2
	}
	lP = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < lP {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = lP + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d7
e4:
	xL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xM = m.G30
	if xL != xM {
		goto e5
	}
	lS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	xN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if lS <= xN>>1 {
		goto e6
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = lT
	xO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	xP = *(*int32)(unsafe.Add(a, uint32(xO+lT<<2)))
	d8 = xP
by:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d8
	bt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d8 == 0 {
		goto e7
	}
	xT = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	xU = m.G21
	if xT == xU {
		goto e8
	}
	d9 = b + 84
	aR = 0
	ea = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	xV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xV
	xW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	xX = Fn8056(m, xW, d9, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = xX
	if aR == 0 {
		goto ao
	}
	lY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < lY {
		goto ao
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = lZ
	if lZ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ao:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l2 = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < l2 {
		goto bz
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = l3
	if l3 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l4 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < l4 {
		goto bA
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = l5
	if l5 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eb != 0 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
z:
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = mp
	ed = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ed == mp {
		goto ap
	}
	mq = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < mq {
		goto ap
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = mr
	if mr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
ap:
	ee = *(*int32)(unsafe.Add(a, uint32(bs)+88))
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+88)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ee
	if ee == ef {
		goto aq
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gy
	ms = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < ms {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = ms + 1
fa:
	eg = *(*int32)(unsafe.Add(a, uint32(ee)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eg
	if eg == 0 {
		goto aq
	}
	mt = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < mt {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = mt + 1
aq:
	mu = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[51])))
	gz = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[42])))
	x6 = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	c1 = m.Env.X_PyDict_GetItem_KnownHash(m, x5, gz, x6)
	a = m.M
	if c1 == 0 {
		goto fb
	}
	mv = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < mv {
		n = c1
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = mv + 1
	n = c1
	goto ae
bB:
	ay = 0
	az = 1689
	aA = d
	aB = c
	aC = h
	goto f
A:
	ay = 0
	az = fh
	aA = d
	aB = c
	aC = fi
	goto f
bx:
	gO = 1695
	m9 = m.Env.PyObject_Size(m, c)
	a = m.M
	if m9 == -1 {
		ay = d5
		az = gO
		aA = d
		aB = c
		aC = e
		goto f
	}
	C = m.Env.PyLong_FromSsize_t(m, m9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	if C == 0 {
		ay = d5
		az = gO
		aA = d
		aB = c
		aC = e
		goto f
	}
	yR = m.G5
	if C == yR {
		goto bC
	}
	na = 1
	if C == d {
		c7 = na
		bu = C
		goto B
	}
	nb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	yS = m.G34
	if nb != yS {
		goto fc
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c4 != gP {
		goto fd
	}
	c5 = int32(uint32(c4) >> 3)
fe:
	if c5 == 0 {
		c7 = na
		bu = C
		goto B
	}
	if c5 == 1 {
		goto ff
	}
	nh = c5<<2 + 8
	gR = c5
	gS = C + nh
	gT = d + nh
fg:
	yT = *(*int32)(unsafe.Add(a, uint32(gS)))
	yU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = yT - yU
	if uint32(gR) < 2 {
		c6 = gU
		goto bD
	}
	ni = -4
	if gU == 0 {
		gR = gR + -1
		gS = gS + ni
		gT = gT + ni
		goto fg
	}
	c6 = gU
bD:
	if c6 != 0 {
		goto fh
	}
	c7 = 1
	bu = C
B:
	nl = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < nl {
		goto bE
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = nm
	if nm != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bE:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gW
	if c7 != 0 {
		goto fi
	}
	y2 = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)+uint32(_consts[47])))
	nn = 0
	gX = Fn8061(m, d, y3, nn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gX
	c8 = 1696
	if gX == nn {
		ay = gW
		az = c8
		aA = d
		aB = c
		aC = e
		goto f
	}
	y4 = m.G1
	y5 = Fn8375(m, gX)
	a = m.M
	y6 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[60])))
	no = Fn8249(m, y5, y6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = no
	if no == 0 {
		ay = gW
		az = c8
		aA = d
		aB = c
		aC = e
		goto f
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	np = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < np {
		goto bF
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = nq
	if nq != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
bF:
	nr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nr
	y7 = m.G1
	c9 = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if c9 != 0 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ay = nr
	az = c8
	aA = d
	aB = c
	aC = e
	goto f
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	lM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lM {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = lM + 1
fk:
	d6 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d6
	lN = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < lN {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = lN + 1
fl:
	xF = m.Env.PyException_GetTraceback(m, aO)
	a = m.M
	ar = xF
	aP = aO
	aQ = d6
	goto e1
bG:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mF = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < mF {
		goto bH
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = mG
	if mG != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	yn = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[61])))
	yo = m.G5
	gE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if gD == yo {
		goto fm
	}
	mH = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	yp = *(*int32)(unsafe.Add(a, uint32(mH)+84))
	yq = m.G20
	if mH == yq {
		goto bI
	}
	if yp&268435456 == 0 {
		goto bI
	}
fm:
	yr = m.Env.PyNumber_Remainder(m, gD, gE)
	a = m.M
	gF = yr
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gF
	gG = 1689
	if gF == 0 {
		fh = gG
		fi = h
		goto A
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mI = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < mI {
		goto bJ
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = mJ
	if mJ != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
bJ:
	mK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = mK
	yt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yu = m.G30
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if yt != yu {
		goto fo
	}
	mL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mL <= eh {
		goto bK
	}
	if eh <= mL>>1 {
		goto bK
	}
	mM = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < mM {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = mM + 1
fp:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eh + 1
	yv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(yv+eh<<2))) = c2
C:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mR = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < mR {
		goto bL
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = mS
	if mS != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	yz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yA = m.G34
	if yz != yA {
		goto fq
	}
	mT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if mT&1 == 0 {
		goto fr
	}
	mU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mU {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = mU + 1
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	ek = h
ft:
	yF = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[61])))
	yG = m.G5
	if gJ == yG {
		goto fu
	}
	mX = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	yH = *(*int32)(unsafe.Add(a, uint32(mX)+84))
	yI = m.G20
	if mX == yI {
		goto bM
	}
	if yH&268435456 == 0 {
		goto bM
	}
fu:
	yJ = m.Env.PyNumber_Remainder(m, gJ, ek)
	a = m.M
	gK = yJ
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gK
	gL = 1690
	if gK == 0 {
		fh = gL
		fi = h
		goto A
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mY = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < mY {
		goto bN
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = mZ
	if mZ != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
bN:
	m0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = m0
	yL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yM = m.G30
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if yL != yM {
		goto fw
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	el = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if m1 <= el {
		goto bO
	}
	if el <= m1>>1 {
		goto bO
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < m2 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = m2 + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = el + 1
	yN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(yN+el<<2))) = c3
D:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m7 = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < m7 {
		goto bP
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = m8
	if m8 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	e = h
	goto bx
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gB
	if gB == 0 {
		goto bB
	}
	goto bG
fy:
	yk = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[62])))
	ym = m.Env.PyNumber_And(m, aS, yl)
	a = m.M
	gB = ym
	goto bQ
bR:
	mB = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if mB&1 == 0 {
		goto fz
	}
	mC = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < mC {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = mC + 1
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	goto bG
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	if aS == 0 {
		goto bB
	}
	yh = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	yi = m.G34
	if yh != yi {
		goto fy
	}
	b2 = aS
	goto bR
fB:
	yg = m.Env.PyLong_FromLong(m, int32(uint32(gA)>>16))
	a = m.M
	aS = yg
	goto E
fC:
	yc = m.G34
	yd = *(*int32)(unsafe.Add(a, uint32(yc)+48))
	ye = *(*int32)(unsafe.Add(a, uint32(yd)+48))
	yf = m.T0[ye].(func(*base.Module, int32, int32) int32)(m, h, mi)
	a = m.M
	aS = yf
	goto E
ar:
	yb = m.Env.PyNumber_Rshift(m, h, mi)
	a = m.M
	aS = yb
	goto E
fD:
	my = gx & 2
	mz = int32(uint32(gx) >> 3)
	if mz == 1 {
		goto fE
	}
	if mz != 2 {
		goto fC
	}
	E8 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	E9 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	vO = E8<<30 | E9
	if my != 0 {
		goto fF
	}
	jO = vO
fG:
	if jO < 0 {
		goto ar
	}
	ya = m.Env.PyLong_FromLongLong(m, int64(uint64(jO)>>16))
	a = m.M
	aS = ya
	goto E
k:
	mm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mm
	ec = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ec == mm {
		goto z
	}
	mn = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < mn {
		goto z
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = mo
	if mo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	goto z
e2:
	lQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lQ == 0 {
		goto fH
	}
	xI = m.G15
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	xK = m.Env.PyErr_GivenExceptionMatches(m, lQ, xJ)
	a = m.M
	if xK == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fH:
	lR = Fn8070(m, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lR
	if lR == 0 {
		goto k
	}
	goto e4
e5:
	xS = Fn8463(m, c)
	a = m.M
	d8 = xS
	goto by
e6:
	xQ = m.G1
	xR = Fn8316(m, xQ+897812, c)
	a = m.M
	d8 = xR
	goto by
e7:
	if bt == 0 {
		goto k
	}
	mk = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mk {
		goto k
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ml
	if ml != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	goto k
e8:
	gn = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	lU = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < lU {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = lU + 1
fI:
	lV = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < lV {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = lV + 1
fJ:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gn
	gq = 2
	gr = b + 80
	lW = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < lW {
		d9 = gr
		aR = c0
		ea = gq
		goto an
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = lX
	if lX != 0 {
		d9 = gr
		aR = c0
		ea = gq
		goto an
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
	d9 = gr
	aR = c0
	ea = gq
	goto an
e9:
	xY = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[63])))
	xZ = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(xZ)+72))
	if l7 == 0 {
		goto fK
	}
	x0 = m.T0[l7].(func(*base.Module, int32, int32) int32)(m, eb, l6)
	a = m.M
	gu = x0
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gu
	if gu == 0 {
		goto k
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	l8 = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < l8 {
		goto bS
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = l9
	if l9 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
bS:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gw
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gw
	if aQ == gw {
		goto as
	}
	ma = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ma {
		goto as
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mb
	if mb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
as:
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mc
	if aP == mc {
		goto at
	}
	md = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < md {
		goto at
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = me
	if me != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
at:
	mf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mf
	if ar == mf {
		goto au
	}
	mg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mg {
		goto au
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mh
	if mh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	x2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x3 = m.G34
	x4 = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[64])))
	if x2 != x3 {
		goto ar
	}
	gx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gx&1 == 0 {
		goto fD
	}
	mj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mj {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = mj + 1
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	b2 = h
	goto bR
fK:
	x1 = m.Env.PyObject_GetAttr(m, eb, l6)
	a = m.M
	gu = x1
	goto fL
fb:
	mw = m.Env.PyErr_Occurred(m)
	a = m.M
	if mw == 0 {
		goto bT
	}
	x7 = m.G15
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	x9 = m.Env.PyErr_GivenExceptionMatches(m, mw, x8)
	a = m.M
	if x9 != 0 {
		goto fN
	}
	bF = ar
	bG = 1687
	fy = aP
	bH = aQ
	goto w
bT:
	mx = Fn8070(m, gz)
	a = m.M
	if mx != 0 {
		n = mx
		goto ae
	}
	bF = ar
	bG = 1687
	fy = aP
	bH = aQ
	goto w
fN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bT
fE:
	mA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if my != 0 {
		goto fO
	}
	gA = mA
fP:
	if 0 <= gA {
		goto fB
	}
	goto ar
fF:
	jO = 0 - vO
	goto fG
fO:
	gA = 0 - mA
	goto fP
fz:
	mD = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if mB&2 == 0 {
		mE = mD
		goto fQ
	}
	mE = 1073741824 - mD
fQ:
	yj = m.Env.PyLong_FromLong(m, mE&65535)
	a = m.M
	gB = yj
	goto bQ
bI:
	ys = m.Env.PyUnicode_Format(m, gD, gE)
	a = m.M
	gF = ys
	goto fn
fo:
	yx = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	mO = 0
	ei = m.Env.PyObject_VectorcallMethod(m, yy, b+80, int32(-2147483646), mO)
	a = m.M
	if ei == mO {
		bI = gG
		bJ = mK
		bK = h
		goto j
	}
	mP = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < mP {
		goto C
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = mQ
	if mQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
	goto C
bK:
	mN = 0
	yw = m.Env.PyList_Append(m, c, c2)
	a = m.M
	if yw < mN {
		bI = gG
		bJ = mN
		bK = h
		goto j
	}
	goto C
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ej
	if ej != 0 {
		ek = ej
		goto ft
	}
	ay = 0
	az = 1690
	aA = d
	aB = c
	aC = h
	goto f
fq:
	yC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[62])))
	yE = m.Env.PyNumber_And(m, h, yD)
	a = m.M
	ej = yE
	goto bU
fr:
	mV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if mT&2 == 0 {
		mW = mV
		goto fR
	}
	mW = 1073741824 - mV
fR:
	yB = m.Env.PyLong_FromLong(m, mW&65535)
	a = m.M
	ej = yB
	goto bU
bM:
	yK = m.Env.PyUnicode_Format(m, gJ, ek)
	a = m.M
	gK = yK
	goto fv
fw:
	yP = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	m4 = 0
	em = m.Env.PyObject_VectorcallMethod(m, yQ, b+80, int32(-2147483646), m4)
	a = m.M
	if em == m4 {
		bI = gL
		bJ = m0
		bK = h
		goto j
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < m5 {
		goto D
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = m6
	if m6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
	goto D
bO:
	m3 = 0
	yO = m.Env.PyList_Append(m, c, c3)
	a = m.M
	if yO < m3 {
		bI = gL
		bJ = m3
		bK = h
		goto j
	}
	goto D
F:
	c7 = base.B2i32(en < 1)
	bu = C
	goto B
ff:
	y0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	y1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c6 = y0 - y1
	goto bD
bV:
	nj = 0
	if gV < nj {
		bI = gO
		bJ = nj
		bK = e
		goto j
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c7 = base.B2i32(gV == 0)
	bu = yZ
	goto B
bC:
	yX = m.Env.PyObject_RichCompare(m, C, d, int32(4))
	a = m.M
	yY = Fn8277(m, yX)
	a = m.M
	gV = yY
	goto bV
fc:
	yV = m.G33
	if nb != yV {
		goto bC
	}
	yW = Fn8297(m, C, d)
	a = m.M
	gV = yW
	goto bV
fd:
	nc = 3
	gQ = c4 & nc
	nd = gP & nc
	if !(uint32(gQ) <= uint32(nd)) {
		en = -1
		goto F
	}
	if !(uint32(nd) <= uint32(gQ)) {
		en = 1
		goto F
	}
	ne = 3
	nf = int32(uint32(c4) >> (uint(ne) % 32))
	ng = (nf - int32(uint32(gP)>>(uint(ne)%32))) * (1 - gQ)
	if ng != 0 {
		en = ng
		goto F
	}
	c5 = nf
	goto fe
fh:
	if c4&2 != 0 {
		goto fS
	}
	nk = c6
fT:
	en = nk
	goto F
fS:
	nk = 0 - c6
	goto fT
l:
	s5 = 0
	r = s5
	s = bB
	t = d
	u = c
	v = s5
	w = bC
	x = e
	y = bD
	goto b
fi:
	zn = m.G5
	nQ = *(*int32)(unsafe.Add(a, uint32(zn)))
	if 1073741823 < nQ {
		goto fU
	}
	zo = m.G5
	*(*int32)(unsafe.Add(a, uint32(zo))) = nQ + 1
fU:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hc
	nR = m.Env.PyObject_Size(m, c)
	a = m.M
	b3 = 1702
	zp = m.G5
	if nR == -1 {
		bB = b3
		bC = hc
		bD = zp
		goto l
	}
	hd = m.Env.PyLong_FromSsize_t(m, nR+-1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hd
	zq = m.G5
	if hd == 0 {
		bB = b3
		bC = hc
		bD = zq
		goto l
	}
	zr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = zr
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hd
	nS = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zs
	nT = b + 84
	zt = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[66])))
	zu = m.G62
	he = *(*int32)(unsafe.Add(a, uint32(zu)+4))
	if zt != he {
		goto fV
	}
	nU = 24
fW:
	zx = m.G62
	nV = *(*int32)(unsafe.Add(a, uint32(zx+nU)))
	if nV == 0 {
		goto bW
	}
	zy = m.G62
	zz = m.T0[nV].(func(*base.Module, int32, int32, int32, int32) int32)(m, zy, nT, -2147483646, 0)
	a = m.M
	nW = zz
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nW
	et = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if et == 0 {
		goto av
	}
	nX = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < nX {
		goto av
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = nY
	if nY != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
av:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eu
	hf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nZ = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < nZ {
		goto bX
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = n0
	if n0 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
bX:
	n1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n1
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	zC = m.G5
	if n2 == n1 {
		bB = b3
		bC = eu
		bD = zC
		goto l
	}
	hg = m.Env.PyObject_GetIter(m, n2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hg
	zD = m.G5
	if hg == 0 {
		bB = b3
		bC = eu
		bD = zD
		goto l
	}
	zE = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(zE)+112))
	zF = m.G5
	if hh == 0 {
		bB = b3
		bC = eu
		bD = zF
		goto l
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n3 = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < n3 {
		goto bY
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = n4
	if n4 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
bY:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hj
	zG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hk = m.T0[hh].(func(*base.Module, int32) int32)(m, zG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hk
	zH = m.G5
	if hk == hj {
		f = hj
		g = zH
		goto bZ
	}
	zI = m.G5
	hl = 0
	hm = hk
	hn = zI
	db = hl
	o = hm
	aT = hn
fY:
	if db == 0 {
		goto aw
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < n5 {
		goto aw
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = n6
	if n6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
aw:
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n7
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+52))
	oa = *(*int32)(unsafe.Add(a, uint32(n8)+56))
	if oa == n7 {
		goto b0
	}
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+4))
	if ob == 0 {
		goto b0
	}
	zJ = m.T0[ob].(func(*base.Module, int32, int32) int32)(m, c, o)
	a = m.M
	ad = zJ
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	oc = 0
	if ad != 0 {
		goto fZ
	}
	ox = oc
	oy = 0
f0:
	de = 0
	ao = b
	aK = de
	aL = ox
	cE = 1703
	cF = d
	cG = c
	cH = o
	cI = oy
	cJ = e
	cK = de
	cL = de
	cM = aT
	cN = de
	cO = de
	goto o
fj:
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[52])))
	y9 = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	za = m.G20
	if y9 != za {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c9
	eo = c9
f2:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g0
	ns = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = zb
	zc = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = zc
	nt = *(*int32)(unsafe.Add(a, uint32(g0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eo
	zd = *(*int32)(unsafe.Add(a, uint32(g0)+8))
	ze = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	nu = *(*int32)(unsafe.Add(a, uint32(eo)+16))
	nv = 25
	nw = 31
	nx = 2
	ny = 7
	nz = Fn8292(m, b+80, 4, zd+ze+29, nu<<(uint(nv)%32)>>(uint(nw)%32)+int32(uint32(nu)>>(uint(nx)%32))&ny|(nt<<(uint(nv)%32)>>(uint(nw)%32)+int32(uint32(nt)>>(uint(nx)%32))&ny))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nz
	if nz == 0 {
		fh = c8
		fi = e
		goto A
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nA = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < nA {
		goto b2
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = nB
	if nB != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
b2:
	nC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nC
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nD = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < nD {
		goto b3
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = nE
	if nE != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
b3:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g3
	ep = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g3
	zf = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[42])))
	da = Fn8058(m, zg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = da
	g4 = 1697
	if da == g3 {
		bB = g4
		bC = ep
		bD = nC
		goto l
	}
	zh = *(*int32)(unsafe.Add(a, uint32(da)+4))
	zi = m.G21
	if zh == zi {
		goto f3
	}
	eq = b + 32
	er = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ep
	zj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = zj
	zk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	zl = Fn8056(m, zk, eq, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = zl
	zm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn8022(m, zm)
	a = m.M
	nJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nJ
	ha = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nK = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < nK {
		goto b4
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = nL
	if nL != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
b4:
	nM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if nN == nM {
		bB = g4
		bC = ep
		bD = nJ
		goto l
	}
	es = 0
	Fn8097(m, nN, es, es, es)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nO = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < nO {
		goto b5
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = nP
	if nP != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cy = es
	cz = g4
	cA = d
	cB = c
	cC = ep
	cD = e
	goto n
f1:
	gZ = Fn8249(m, c9, y8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gZ
	if gZ == 0 {
		fh = c8
		fi = e
		goto A
	}
	eo = gZ
	goto f2
f3:
	g5 = *(*int32)(unsafe.Add(a, uint32(da)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(da)+8))
	nF = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < nF {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(g5))) = nF + 1
f4:
	nG = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < nG {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(g6))) = nG + 1
f5:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g6
	g8 = 2
	g9 = b + 28
	nH = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < nH {
		eq = g9
		er = g8
		goto ax
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = nI
	if nI != 0 {
		eq = g9
		er = g8
		goto ax
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
	eq = g9
	er = g8
	goto ax
bW:
	zA = m.G62
	zB = m.Env.PyObject_VectorcallDict(m, zA, nT, int32(-2147483646), int32(0))
	a = m.M
	nW = zB
	goto fX
fV:
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(he)+85)))
	if zv&8 == 0 {
		goto bW
	}
	zw = *(*int32)(unsafe.Add(a, uint32(he)+28))
	nU = zw
	goto fW
G:
	jE = b
	jF = 0
	jG = 1715
	jH = d
	jI = c
	jJ = f
	jK = fg
	jL = e
	jM = g
	jN = g
	goto aU
b6:
	N = b
	O = 0
	P = 1716
	Q = d
	R = c
	S = f
	T = s4
	U = e
	V = g
	W = g
	X = q
	goto d
H:
	N = b
	O = 0
	P = fc
	Q = d
	R = c
	S = f
	T = fd
	U = e
	V = g
	W = fe
	X = ff
	goto d
ay:
	s3 = 0
	bc = b
	bd = s3
	be = qK
	bf = d
	bg = c
	bh = f
	bi = cb
	bj = e
	bk = s3
	bl = je
	bm = g
	bn = i
	bo = Y
	goto h
b7:
	s2 = 0
	ao = b
	aK = iw
	aL = s2
	cE = 1729
	cF = d
	cG = c
	cH = f
	cI = by
	cJ = e
	cK = s2
	cL = a1
	cM = g
	cN = i
	cO = K
	goto o
b8:
	bL = 0
	bM = s0
	bN = 1729
	bO = d
	bP = c
	bQ = f
	bR = by
	aI = s1
	bS = e
	bT = a1
	bU = g
	bV = i
	bW = K
	goto i
I:
	dn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8255(m, dn, b+64, b+68, b+72)
	a = m.M
	CW = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[69])))
	rw = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < rw {
		cg = iH
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(iH))) = rw + 1
	CX = m.G1
	CY = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[69])))
	cg = CY
f6:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e2
	CZ = m.G62
	C0 = Fn8056(m, CZ, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C0
	C1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8022(m, C1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e2
	e3 = 1750
	rx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if rx == e2 {
		j = e3
		k = f
		l = cg
		goto a
	}
	iI = m.Env.PyObject_GetIter(m, rx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iI
	if iI == 0 {
		j = e3
		k = f
		l = cg
		goto a
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(iI)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(C2)+112))
	if iJ == 0 {
		j = e3
		k = f
		l = cg
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ry = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < ry {
		goto b9
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = rz
	if rz != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
b9:
	rA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = rA
	C3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iL = m.T0[iJ].(func(*base.Module, int32) int32)(m, C3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iL
	if iL == rA {
		ai = f
		a4 = cg
		goto ca
	}
	iM = f
	iN = iL
	iO = cg
	do = iM
	a3 = iN
	ch = iO
f7:
	if do == 0 {
		goto az
	}
	rB = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < rB {
		goto az
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = rC
	if rC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	C4 = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[64])))
	bA = Fn8464(m, ch, C5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	if bA != 0 {
		goto f8
	}
	j = 1751
	k = a3
	l = ch
a:
	DF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn8022(m, DF)
	a = m.M
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cm
	DG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn8022(m, DG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cm
	Fn8022(m, cm)
	a = m.M
	DH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn8022(m, DH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cm
	DI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8022(m, DI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	DJ = m.G24
	DK = *(*int32)(unsafe.Add(a, uint32(DJ)))
	DL = Fn8262(m, dn, DK)
	a = m.M
	if DL == cm {
		sY = j
		goto f9
	}
	su = m.G1
	Fn8063(m, su+50180, j, su+1558)
	a = m.M
	Fn8261(m, dn, b+108, b+60, b+76)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	sv = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < sv {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = sv + 1
ga:
	e5 = 0
	DM = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[42])))
	Z = Fn8058(m, DN)
	a = m.M
	if Z == e5 {
		e8 = e5
		e9 = e5
		fa = e5
		goto aA
	}
	DO = m.G1
	e6 = m.Env.PyObject_Str(m, cn)
	a = m.M
	if e6 == 0 {
		goto cb
	}
	DP = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[52])))
	DQ = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	DR = m.G20
	if DQ == DR {
		ax = e6
		goto gb
	}
	sw = Fn8249(m, e6, DP)
	a = m.M
	if sw == 0 {
		goto cb
	}
	ax = sw
gb:
	DS = m.G1
	e7 = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if e7 == 0 {
		goto cc
	}
	DT = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[52])))
	DU = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	DV = m.G20
	if DU == DV {
		a6 = e7
		goto gc
	}
	sx = Fn8249(m, e7, DT)
	a = m.M
	if sx == 0 {
		goto cc
	}
	a6 = sx
gc:
	DW = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = DX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	sy = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	DY = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	DZ = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	sz = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	sA = 25
	sB = 31
	sC = 2
	sD = 7
	dr = Fn8292(m, b+80, 3, DY+DZ+4, sz<<(uint(sA)%32)>>(uint(sB)%32)+int32(uint32(sz)>>(uint(sC)%32))&sD|(sy<<(uint(sA)%32)>>(uint(sB)%32)+int32(uint32(sy)>>(uint(sC)%32))&sD))
	a = m.M
	if dr != 0 {
		goto gd
	}
	e8 = Z
	e9 = ax
	fa = a6
aA:
	fb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	Fn8022(m, a7)
	a = m.M
	Fn8022(m, fa)
	a = m.M
	Fn8022(m, e8)
	a = m.M
	Fn8022(m, e9)
	a = m.M
	D4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8022(m, D4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	Fn8428(m, fb, b+48, b+52, b+56)
	a = m.M
	Fn8261(m, fb, b+36, b+40, b+44)
	a = m.M
	sW = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < sW {
		goto cd
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = sX
	if sX != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cd:
	D5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	D6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	D7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn8256(m, fb, D5, D6, D7)
	a = m.M
	D8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	D9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ea = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn8087(m, fb, D8, D9, Ea)
	a = m.M
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	sY = 1759
f9:
	Eb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Ec = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ed = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8256(m, dn, Eb, Ec, Ed)
	a = m.M
	sZ = 0
	bc = b
	bd = sZ
	be = sY
	bf = d
	bg = c
	bh = k
	bi = sZ
	bj = e
	bk = l
	bl = cd
	bm = g
	bn = ce
	bo = cf
	goto h
ce:
	a0 = Fn8344(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	qv = 1721
	if a0 != 0 {
		goto ge
	}
	N = b
	O = eD
	P = qv
	Q = d
	R = c
	S = f
	T = 0
	U = e
	V = g
	W = i
	X = q
	goto d
cf:
	if qd == 0 {
		i = D
		goto ce
	}
	BS = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[71])))
	qe = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < qe {
		aZ = h5
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(h5))) = qe + 1
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[71])))
	aZ = BU
gf:
	qf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = qf
	BV = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[42])))
	av = Fn8058(m, BW)
	a = m.M
	if av != 0 {
		goto gg
	}
	N = b
	O = qf
	P = 1720
	Q = d
	R = c
	S = f
	T = aZ
	U = e
	V = g
	W = D
	X = q
	goto d
c:
	jE = b
	jF = 0
	jG = F
	jH = d
	jI = c
	jJ = G
	jK = H
	jL = e
	jM = I
	jN = J
	goto aU
cg:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oE = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < oE {
		goto ch
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = oF
	if oF != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
ch:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eA
	Ad = m.G5
	if g == Ad {
		goto gh
	}
	oG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < oG {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = oG + 1
gi:
	hw = 0
	oH = m.Env.PyObject_Size(m, c)
	a = m.M
	if oH == -1 {
		fg = hw
		goto G
	}
	hx = m.Env.PyLong_FromSsize_t(m, oH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hx
	if hx == 0 {
		fg = hw
		goto G
	}
	oI = Fn8364(m, hx, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oI
	if oI == 0 {
		fg = hw
		goto G
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oJ = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < oJ {
		goto ci
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = oK
	if oK != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
ci:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eB
	Ae = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Ag = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[47])))
	oL = Fn8061(m, Af, Ag, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = oL
	if oL == eB {
		fg = eB
		goto G
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oM = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < oM {
		goto cj
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = oN
	if oN != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
cj:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	aV = Fn8344(m, c, b4, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	if aV == b4 {
		s4 = b4
		goto b6
	}
	Ah = m.G12
	if aV == Ah {
		goto ck
	}
	Ai = m.G11
	if aV == Ai {
		goto ck
	}
	Aj = m.G5
	if aV != Aj {
		goto gj
	}
ck:
	Ak = m.G12
	eC = aV
	oQ = base.B2i32(aV != Ak)
gk:
	oR = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < oR {
		goto cl
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = oS
	if oS != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
cl:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eD
	if oQ == eD {
		i = g
		goto ce
	}
	Am = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[47])))
	D = Fn8061(m, g, An, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	if D != 0 {
		goto gl
	}
	N = b
	O = eD
	P = 1717
	Q = d
	R = c
	S = f
	T = 0
	U = e
	V = g
	W = g
	X = q
	goto d
gm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cg
cm:
	r = oA
	s = oB
	t = d
	u = c
	v = oC
	w = 0
	x = e
	y = oD
	goto b
bZ:
	oz = m.Env.PyErr_Occurred(m)
	a = m.M
	if oz == 0 {
		goto cg
	}
	Aa = m.G25
	Ab = *(*int32)(unsafe.Add(a, uint32(Aa)))
	Ac = Fn8086(m, oz, Ab)
	a = m.M
	if Ac != 0 {
		goto gm
	}
	oA = 0
	oB = b3
	oC = f
	oD = g
	goto cm
b0:
	if n9 == 0 {
		goto gn
	}
	zK = *(*int32)(unsafe.Add(a, uint32(n9)+12))
	if zK != 0 {
		zL = Fn8423(m, c, o)
		a = m.M
		ad = zL
		goto b1
	}
gn:
	zM = Fn8424(m, c, o)
	a = m.M
	ad = zM
	goto b1
fZ:
	zN = m.G12
	if ad == zN {
		goto cn
	}
	zO = m.G11
	if ad == zO {
		goto cn
	}
	zP = m.G5
	if ad != zP {
		goto gp
	}
cn:
	zQ = m.G12
	ev = ad
	of = base.B2i32(ad != zQ)
gq:
	og = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < og {
		goto co
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = oh
	if oh != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
co:
	oi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oi
	if of == oi {
		dd = aT
		goto J
	}
	zS = m.G5
	if aT == zS {
		goto gr
	}
	zT = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[72])))
	zU = m.G5
	if ho == zU {
		goto gs
	}
	oj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	zV = *(*int32)(unsafe.Add(a, uint32(oj)+84))
	zW = m.G20
	if oj == zW {
		goto cp
	}
	if zV&268435456 == 0 {
		goto cp
	}
gs:
	zX = m.Env.PyNumber_Remainder(m, ho, l1)
	a = m.M
	bv = zX
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	if bv != 0 {
		goto gu
	}
	oA = oc
	oB = 1706
	oC = o
	oD = aT
	goto cm
gp:
	od = 0
	oe = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if !(od <= oe) {
		ox = 0
		oy = od
		goto f0
	}
	zR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ev = zR
	of = base.B2i32(oe == 0)
	goto gq
J:
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hu = m.T0[hh].(func(*base.Module, int32) int32)(m, z9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hu
	if hu != 0 {
		hl = o
		hm = hu
		hn = dd
		db = hl
		o = hm
		aT = hn
		goto fY
	}
	f = o
	g = dd
	goto bZ
gr:
	ou = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ou {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ou + 1
gv:
	z6 = m.G5
	ov = *(*int32)(unsafe.Add(a, uint32(z6)))
	if 1073741823 < ov {
		dd = o
		goto J
	}
	z7 = m.G5
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(z7))) = ow
	if ow != 0 {
		dd = o
		goto J
	}
	z8 = m.G5
	m.Env.X_Py_Dealloc(m, z8)
	a = m.M
	dd = o
	goto J
cp:
	zY = m.Env.PyUnicode_Format(m, ho, l1)
	a = m.M
	bv = zY
	goto gt
gu:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ew
	hp = 1707
	zZ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[42])))
	aU = Fn8058(m, z0)
	a = m.M
	if aU == ew {
		F = hp
		G = o
		H = bv
		I = aT
		J = ew
		goto c
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	z2 = m.G21
	if z1 == z2 {
		goto gw
	}
	bw = aU
	ex = -2147483647
	ey = b + 84
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bv
	z3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z3
	z4 = Fn8056(m, bw, ey, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z4
	z5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn8022(m, z5)
	a = m.M
	oo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < op {
		goto cq
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = oq
	if oq != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cq:
	or = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if or == 0 {
		F = hp
		G = o
		H = bv
		I = aT
		J = oo
		goto c
	}
	ez = 0
	Fn8097(m, or, ez, ez, ez)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(b)+104))
	os = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < os {
		goto cr
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = ot
	if ot != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	r = ez
	s = hp
	t = d
	u = c
	v = o
	w = bv
	x = e
	y = aT
	goto b
gw:
	hq = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hq
	dc = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ok = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < ok {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(hq))) = ok + 1
gx:
	ol = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ol {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = ol + 1
gy:
	hr = 2
	hs = b + 80
	om = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < om {
		bw = dc
		ex = hr
		ey = hs
		goto aB
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = on
	if on != 0 {
		bw = dc
		ex = hr
		ey = hs
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	bw = dc
	ex = hr
	ey = hs
	goto aB
gh:
	oX = m.Env.PyObject_Size(m, c)
	a = m.M
	eE = 1734
	As = m.G5
	if oX != -1 {
		goto gz
	}
	r = 0
	s = eE
	t = d
	u = c
	v = f
	w = eA
	x = e
	y = As
	goto b
gj:
	oO = 0
	oP = m.Env.PyObject_IsTrue(m, aV)
	a = m.M
	if oP < oO {
		s4 = oO
		goto b6
	}
	Al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eC = Al
	oQ = base.B2i32(oP == 0)
	goto gk
gl:
	oT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < oT {
		goto cs
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = oU
	if oU != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	Ao = m.G12
	if D == Ao {
		goto ct
	}
	Ap = m.G11
	if D == Ap {
		goto ct
	}
	Aq = m.G5
	if D != Aq {
		goto gA
	}
ct:
	Ar = m.G12
	qd = base.B2i32(D == Ar)
	goto cf
gA:
	oV = 0
	oW = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if oV <= oW {
		qd = oW
		goto cf
	}
	N = b
	O = 0
	P = 1718
	Q = d
	R = c
	S = f
	T = oV
	U = e
	V = g
	W = D
	X = q
	goto d
gz:
	oY = m.Env.PyLong_FromSsize_t(m, oX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oY
	At = m.G5
	if oY == 0 {
		r = 0
		s = eE
		t = d
		u = c
		v = f
		w = eA
		x = e
		y = At
		goto b
	}
	Au = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[46])))
	Av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(Av)+72))
	if o0 == 0 {
		goto gB
	}
	Aw = m.T0[o0].(func(*base.Module, int32, int32) int32)(m, l0, oZ)
	a = m.M
	eF = Aw
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eF
	Ay = m.G5
	if eF != 0 {
		goto gD
	}
	r = 0
	s = eE
	t = d
	u = c
	v = f
	w = eA
	x = e
	y = Ay
	goto b
gB:
	Ax = m.Env.PyObject_GetAttr(m, l0, oZ)
	a = m.M
	eF = Ax
	goto gC
gD:
	o1 = 0
	Az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o2 = Fn8334(m, Az, eF)
	a = m.M
	AA = m.G5
	if !(o1 <= o2) {
		r = 0
		s = eE
		t = d
		u = c
		v = f
		w = o1
		x = e
		y = AA
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o3 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < o3 {
		goto cu
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = o4
	if o4 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	o5 = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < o5 {
		goto cv
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = o6
	if o6 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
cv:
	o7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o7
	if o2 == o7 {
		goto gE
	}
	AB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[73])))
	o8 = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < o8 {
		ae = hC
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = o8 + 1
	AC = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[73])))
	ae = AD
gF:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	AE = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[42])))
	as = Fn8058(m, AF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	hD = 1736
	AG = m.G5
	if as == df {
		F = hD
		G = f
		H = ae
		I = AG
		J = df
		goto c
	}
	AH = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[46])))
	AI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pa = *(*int32)(unsafe.Add(a, uint32(AI)+72))
	if pa == 0 {
		goto gG
	}
	AJ = m.T0[pa].(func(*base.Module, int32, int32) int32)(m, l0, o9)
	a = m.M
	hE = AJ
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hE
	AL = m.G5
	if hE == 0 {
		F = hD
		G = f
		H = ae
		I = AL
		J = df
		goto c
	}
	AM = m.G5
	aW = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aW == 0 {
		F = hD
		G = f
		H = ae
		I = AM
		J = df
		goto c
	}
	AN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = AN
	pb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < pb {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = pb + 1
gI:
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = l1
	pc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pc
	pd = m.Env.PyUnicode_Format(m, ae, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pd
	AO = m.G5
	if pd != 0 {
		goto gJ
	}
	eG = 0
	bL = eG
	bM = pc
	bN = 1736
	bO = d
	bP = c
	bQ = f
	bR = ae
	aI = aW
	bS = e
	bT = eG
	bU = AO
	bV = eG
	bW = eG
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	BR = m.G5
	r = ah
	s = at
	t = d
	u = c
	v = f
	w = au
	x = e
	y = BR
	goto b
gE:
	hJ = 0
	aX = Fn8344(m, c, hJ, hJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	pt = 1737
	AW = m.G5
	if aX != 0 {
		goto gK
	}
	r = 0
	s = pt
	t = d
	u = c
	v = f
	w = hJ
	x = e
	y = AW
	goto b
gG:
	AK = m.Env.PyObject_GetAttr(m, l0, o9)
	a = m.M
	hE = AK
	goto gH
gJ:
	pe = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < pe {
		goto cw
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = pf
	if pf != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cw:
	AP = *(*int32)(unsafe.Add(a, uint32(as)+4))
	AQ = m.G21
	if AP == AQ {
		goto gL
	}
	pk = b + 84
	dg = as
	pl = -2147483647
gM:
	AR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = AR
	AS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = AS
	AT = Fn8056(m, dg, pk, pl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = AT
	AU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8022(m, AU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	hG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pm = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < pm {
		goto cx
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = pn
	if pn != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	po = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < po {
		goto cy
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = pp
	if pp != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
cy:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hH
	pq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eI = 1736
	AV = m.G5
	if pq == hH {
		F = eI
		G = f
		H = ae
		I = AV
		J = hH
		goto c
	}
	b5 = 0
	Fn8097(m, pq, b5, b5, b5)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	pr = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < pr {
		ah = b5
		at = eI
		au = ae
		goto g
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = ps
	if ps != 0 {
		ah = b5
		at = eI
		au = ae
		goto g
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
	ah = b5
	at = eI
	au = ae
	goto g
gL:
	hF = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hF
	eH = *(*int32)(unsafe.Add(a, uint32(as)+8))
	pg = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < pg {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(hF))) = pg + 1
gN:
	ph = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < ph {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = ph + 1
gO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eH
	pi = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < pi {
		goto cz
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = pj
	if pj != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cz:
	pk = b + 80
	dg = eH
	pl = 2
	goto gM
gK:
	AX = m.G12
	if aX == AX {
		goto cA
	}
	AY = m.G11
	if aX == AY {
		goto cA
	}
	AZ = m.G5
	if aX != AZ {
		goto gP
	}
cA:
	A0 = m.G12
	eJ = aX
	pw = base.B2i32(aX != A0)
gQ:
	px = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < px {
		goto cB
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = py
	if py != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
cB:
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hK
	if pw == hK {
		goto gR
	}
	A3 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[71])))
	pz = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < pz {
		af = hL
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = pz + 1
	A4 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[71])))
	af = A5
gS:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eK
	A6 = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[42])))
	pA = Fn8058(m, A7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pA
	b6 = 1739
	A8 = m.G5
	if pA == eK {
		F = b6
		G = f
		H = af
		I = A8
		J = eK
		goto c
	}
	A9 = m.G5
	if af == A9 {
		goto gT
	}
	pB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Ba = *(*int32)(unsafe.Add(a, uint32(pB)+84))
	Bb = m.G20
	if pB == Bb {
		goto cC
	}
	if Ba&268435456 == 0 {
		goto cC
	}
gT:
	Bc = m.Env.PyNumber_Remainder(m, af, l1)
	a = m.M
	hM = Bc
gU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hM
	Be = m.G5
	if hM == 0 {
		F = b6
		G = f
		H = af
		I = Be
		J = eK
		goto c
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Bf = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	Bg = m.G21
	if Bf == Bg {
		goto gV
	}
	dh = 0
	eL = b + 84
	eM = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dh
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Bh
	Bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Bj = Fn8056(m, Bi, eL, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Bj
	Fn8022(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	pG = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < pG {
		goto cD
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = pH
	if pH != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
cD:
	pI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pI
	hT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pJ = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < pJ {
		goto cE
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = pK
	if pK != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
cE:
	pL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Bk = m.G5
	if pM == pL {
		F = b6
		G = f
		H = af
		I = Bk
		J = pI
		goto c
	}
	b8 = 0
	Fn8097(m, pM, b8, b8, b8)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	pN = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < pN {
		ah = b8
		at = b6
		au = af
		goto g
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = pO
	if pO != 0 {
		ah = b8
		at = b6
		au = af
		goto g
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
	ah = b8
	at = b6
	au = af
	goto g
gP:
	pu = 0
	pv = m.Env.PyObject_IsTrue(m, aX)
	a = m.M
	A1 = m.G5
	if !(pu <= pv) {
		r = 0
		s = pt
		t = d
		u = c
		v = f
		w = pu
		x = e
		y = A1
		goto b
	}
	A2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eJ = A2
	pw = base.B2i32(pv == 0)
	goto gQ
gR:
	aY = Fn8344(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	pP = 1740
	Bl = m.G5
	if aY != 0 {
		goto gW
	}
	r = 0
	s = pP
	t = d
	u = c
	v = f
	w = hK
	x = e
	y = Bl
	goto b
cC:
	Bd = m.Env.PyUnicode_Format(m, af, l1)
	a = m.M
	hM = Bd
	goto gU
gV:
	b7 = *(*int32)(unsafe.Add(a, uint32(hN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b7
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+8))
	pC = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < pC {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = pC + 1
gX:
	pD = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < pD {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = pD + 1
gY:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hO
	hQ = 2
	hR = b + 80
	pE = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < pE {
		dh = b7
		eL = hR
		eM = hQ
		goto aC
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = pF
	if pF != 0 {
		dh = b7
		eL = hR
		eM = hQ
		goto aC
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
	dh = b7
	eL = hR
	eM = hQ
	goto aC
gW:
	Bm = m.G12
	if aY == Bm {
		goto cF
	}
	Bn = m.G11
	if aY == Bn {
		goto cF
	}
	Bo = m.G5
	if aY != Bo {
		goto gZ
	}
cF:
	Bp = m.G12
	eN = aY
	pS = base.B2i32(aY != Bp)
g0:
	pT = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < pT {
		goto cG
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = pU
	if pU != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
cG:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eO
	if pS == eO {
		goto g1
	}
	Bs = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[74])))
	pV = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < pV {
		ag = hV
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(hV))) = pV + 1
	Bt = m.G1
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[74])))
	ag = Bu
g2:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eP
	Bv = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[42])))
	pW = Fn8058(m, Bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pW
	b9 = 1742
	Bx = m.G5
	if pW == eP {
		F = b9
		G = f
		H = ag
		I = Bx
		J = eP
		goto c
	}
	By = m.G5
	if ag == By {
		goto g3
	}
	pX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Bz = *(*int32)(unsafe.Add(a, uint32(pX)+84))
	BA = m.G20
	if pX == BA {
		goto cH
	}
	if Bz&268435456 == 0 {
		goto cH
	}
g3:
	BB = m.Env.PyNumber_Remainder(m, ag, l1)
	a = m.M
	bx = BB
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	BD = m.G5
	if bx == 0 {
		F = b9
		G = f
		H = ag
		I = BD
		J = eP
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	BE = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	BF = m.G21
	if BE == BF {
		goto g5
	}
	eQ = b + 84
	eR = -2147483647
aD:
	BG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = BG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx
	BH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	BI = Fn8056(m, BH, eQ, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = BI
	BJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn8022(m, BJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	p2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < p2 {
		goto cI
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = p3
	if p3 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p4 = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < p4 {
		goto cJ
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = p5
	if p5 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
cJ:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h3
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	BK = m.G5
	if p6 == h3 {
		F = b9
		G = f
		H = ag
		I = BK
		J = h3
		goto c
	}
	ca = 0
	Fn8097(m, p6, ca, ca, ca)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	p7 = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < p7 {
		ah = ca
		at = b9
		au = ag
		goto g
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = p8
	if p8 != 0 {
		ah = ca
		at = b9
		au = ag
		goto g
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
	ah = ca
	at = b9
	au = ag
	goto g
gZ:
	pQ = 0
	pR = m.Env.PyObject_IsTrue(m, aY)
	a = m.M
	Bq = m.G5
	if !(pQ <= pR) {
		r = 0
		s = pP
		t = d
		u = c
		v = f
		w = pQ
		x = e
		y = Bq
		goto b
	}
	Br = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eN = Br
	pS = base.B2i32(pR == 0)
	goto g0
g1:
	p9 = m.Env.PyObject_Size(m, c)
	a = m.M
	qa = 1743
	BL = m.G5
	if p9 != -1 {
		goto g6
	}
	r = 0
	s = qa
	t = d
	u = c
	v = f
	w = eO
	x = e
	y = BL
	goto b
cH:
	BC = m.Env.PyUnicode_Format(m, ag, l1)
	a = m.M
	bx = BC
	goto g4
g5:
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(hW)+8))
	pY = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < pY {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(hX))) = pY + 1
g7:
	pZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < pZ {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = pZ + 1
g8:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hY
	h0 = 2
	h1 = b + 80
	p0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < p0 {
		eQ = h1
		eR = h0
		goto aD
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = p1
	if p1 != 0 {
		eQ = h1
		eR = h0
		goto aD
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
	eQ = h1
	eR = h0
	goto aD
g6:
	di = m.Env.PyLong_FromSsize_t(m, p9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	BM = m.G5
	if di == 0 {
		r = 0
		s = qa
		t = d
		u = c
		v = f
		w = eO
		x = e
		y = BM
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	BN = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[69])))
	qb = *(*int32)(unsafe.Add(a, uint32(eS)))
	if !(qb <= 1073741823) {
		cd = eS
		ce = di
		cf = eS
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = qb + 1
	BO = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[69])))
	qc = *(*int32)(unsafe.Add(a, uint32(dj)))
	if !(qc <= 1073741823) {
		cd = dj
		ce = di
		cf = dj
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = qc + 1
	BP = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[69])))
	cd = BQ
	ce = di
	cf = dj
	goto I
gg:
	BX = m.G5
	if aZ == BX {
		goto g9
	}
	qg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	BY = *(*int32)(unsafe.Add(a, uint32(qg)+84))
	BZ = m.G20
	if qg == BZ {
		goto cK
	}
	if BY&268435456 == 0 {
		goto cK
	}
g9:
	B0 = m.Env.PyNumber_Remainder(m, aZ, l1)
	a = m.M
	h6 = B0
ha:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h6
	if h6 != 0 {
		goto hb
	}
	h7 = 0
	bL = h7
	bM = h7
	bN = 1720
	bO = d
	bP = c
	bQ = f
	bR = aZ
	aI = av
	bS = e
	bT = h7
	bU = g
	bV = D
	bW = q
	goto i
cK:
	B1 = m.Env.PyUnicode_Format(m, aZ, l1)
	a = m.M
	h6 = B1
	goto ha
hb:
	B2 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	B3 = m.G21
	if B2 == B3 {
		goto hc
	}
	ql = b + 84
	qm = -2147483647
	dk = av
hd:
	B4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B4
	B5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B5
	B6 = Fn8056(m, dk, ql, qm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B6
	B7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8022(m, B7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ia = *(*int32)(unsafe.Add(a, uint32(b)+76))
	qn = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < qn {
		goto cL
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = qo
	if qo != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	qp = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < qp {
		goto cM
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = qq
	if qq != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
cM:
	qr = 1720
	qs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if qs == 0 {
		fc = qr
		fd = aZ
		fe = D
		ff = q
		goto H
	}
	eT = 0
	Fn8097(m, qs, eT, eT, eT)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(b)+108))
	qt = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < qt {
		goto cN
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = qu
	if qu != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	N = b
	O = eT
	P = qr
	Q = d
	R = c
	S = f
	T = aZ
	U = e
	V = g
	W = D
	X = q
	goto d
hc:
	h8 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	qh = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < qh {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(h8))) = qh + 1
he:
	qi = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < qi {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = qi + 1
hf:
	qj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < qj {
		goto cO
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = qk
	if qk != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cO:
	ql = b + 80
	qm = 2
	dk = h9
	goto hd
ge:
	B8 = m.G12
	if a0 == B8 {
		goto cP
	}
	B9 = m.G11
	if a0 == B9 {
		goto cP
	}
	Ca = m.G5
	if a0 != Ca {
		goto hg
	}
cP:
	Cb = m.G12
	eU = a0
	qy = base.B2i32(a0 != Cb)
hh:
	qz = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < qz {
		goto cQ
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = qA
	if qA != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
cQ:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ic
	if qy == ic {
		K = q
		goto cR
	}
	Cd = m.G1
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[47])))
	Y = Fn8061(m, q, Ce, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	if Y != 0 {
		goto hi
	}
	N = b
	O = ic
	P = 1722
	Q = d
	R = c
	S = f
	T = 0
	U = e
	V = g
	W = i
	X = q
	goto d
hg:
	qw = 0
	qx = m.Env.PyObject_IsTrue(m, a0)
	a = m.M
	if qx < qw {
		fc = qv
		fd = qw
		fe = i
		ff = q
		goto H
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eU = Cc
	qy = base.B2i32(qx == 0)
	goto hh
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ip
	iq = 1726
	if ip != 0 {
		goto hj
	}
	qZ = 0
	N = b
	O = qZ
	P = iq
	Q = d
	R = c
	S = f
	T = qZ
	U = e
	V = g
	W = i
	X = K
	goto d
hk:
	CB = m.Env.PyObject_GetAttr(m, l0, qG)
	a = m.M
	ip = CB
	goto cS
hl:
	Cm = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[74])))
	qI = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < qI {
		cb = id
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(id))) = qI + 1
	Cn = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[74])))
	cb = Co
hm:
	Cp = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[42])))
	qJ = Fn8058(m, Cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qJ
	qK = 1725
	ie = 0
	if qJ == ie {
		je = ie
		goto ay
	}
	Cr = m.G5
	if cb == Cr {
		goto hn
	}
	qL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Cs = *(*int32)(unsafe.Add(a, uint32(qL)+84))
	Ct = m.G20
	if qL == Ct {
		goto cT
	}
	if Cs&268435456 == 0 {
		goto cT
	}
hn:
	Cu = m.Env.PyNumber_Remainder(m, cb, l1)
	a = m.M
	ig = Cu
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ig
	if ig == 0 {
		je = ie
		goto ay
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Cw = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	Cx = m.G21
	if Cw == Cx {
		goto hp
	}
	eV = b + 84
	dm = 0
	eW = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dm
	Cy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Cy
	Cz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	CA = Fn8056(m, Cz, eV, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = CA
	Fn8022(m, dm)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(b)+104))
	qQ = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < qQ {
		goto cU
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = qR
	if qR != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
cU:
	qS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = qS
	in = *(*int32)(unsafe.Add(a, uint32(b)+76))
	qT = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < qT {
		goto cV
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = qU
	if qU != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
cV:
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qV
	qW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if qW == qV {
		je = qS
		goto ay
	}
	eX = 0
	Fn8097(m, qW, eX, eX, eX)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(b)+108))
	qX = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < qX {
		goto cW
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = qY
	if qY != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	N = b
	O = eX
	P = qK
	Q = d
	R = c
	S = f
	T = cb
	U = e
	V = g
	W = i
	X = Y
	goto d
cR:
	Cj = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[46])))
	Ck = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qH = *(*int32)(unsafe.Add(a, uint32(Ck)+72))
	if qH == 0 {
		goto hk
	}
	Cl = m.T0[qH].(func(*base.Module, int32, int32) int32)(m, l0, qG)
	a = m.M
	ip = Cl
	goto cS
hi:
	qB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < qB {
		goto cX
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = qC
	if qC != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	Cf = m.G12
	if Y == Cf {
		goto cY
	}
	Cg = m.G11
	if Y == Cg {
		goto cY
	}
	Ch = m.G5
	if Y != Ch {
		goto hq
	}
cY:
	Ci = m.G12
	qF = base.B2i32(Y == Ci)
hr:
	if qF != 0 {
		goto hl
	}
	K = Y
	goto cR
hq:
	qD = 0
	qE = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if qD <= qE {
		qF = qE
		goto hr
	}
	N = b
	O = qD
	P = 1723
	Q = d
	R = c
	S = f
	T = 0
	U = e
	V = g
	W = i
	X = Y
	goto d
cT:
	Cv = m.Env.PyUnicode_Format(m, cb, l1)
	a = m.M
	ig = Cv
	goto ho
hp:
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(ih)+12))
	qM = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < qM {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = qM + 1
hs:
	qN = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < qN {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(ii))) = qN + 1
ht:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ii
	ik = 2
	il = b + 80
	qO = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < qO {
		eV = il
		dm = dl
		eW = ik
		goto aE
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = qP
	if qP != 0 {
		eV = il
		dm = dl
		eW = ik
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
	eV = il
	dm = dl
	eW = ik
	goto aE
hj:
	eY = 0
	ir = Fn8290(m, i, K, eY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ir
	if ir == eY {
		fc = iq
		fd = eY
		fe = i
		ff = K
		goto H
	}
	CC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q0 = Fn8295(m, CC, ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q0
	if q0 == 0 {
		fc = iq
		fd = eY
		fe = i
		ff = K
		goto H
	}
	is = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q1 = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < q1 {
		goto cZ
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = q2
	if q2 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
cZ:
	q3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q3
	it = *(*int32)(unsafe.Add(a, uint32(b)+76))
	q4 = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < q4 {
		goto c0
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = q5
	if q5 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
c0:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iu
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iu
	CD = m.G1
	CE = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[47])))
	q6 = Fn8332(m, a1, CE)
	a = m.M
	if !(iu <= q6) {
		q7 = 0
		bc = b
		bd = q3
		be = 1727
		bf = d
		bg = c
		bh = f
		bi = q7
		bj = e
		bk = q7
		bl = a1
		bm = g
		bn = i
		bo = K
		goto h
	}
	if q6 == 0 {
		cd = a1
		ce = i
		cf = K
		goto I
	}
	CF = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[75])))
	q8 = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < q8 {
		by = iv
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(iv))) = q8 + 1
	CG = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[75])))
	by = CH
hu:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iw
	CI = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(CI)+uint32(_consts[42])))
	q9 = Fn8058(m, CJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q9
	if q9 == iw {
		goto b7
	}
	CK = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[46])))
	CL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rb = *(*int32)(unsafe.Add(a, uint32(CL)+72))
	if rb == 0 {
		goto hv
	}
	CM = m.T0[rb].(func(*base.Module, int32, int32) int32)(m, l0, ra)
	a = m.M
	bz = CM
hw:
	if bz == 0 {
		goto b7
	}
	ix = 0
	CO = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[47])))
	iy = Fn8061(m, bz, CP, ix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iy
	if iy == ix {
		s0 = ix
		s1 = bz
		goto b8
	}
	rc = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < rc {
		goto c1
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = rd
	if rd != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
c1:
	a2 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a2 != 0 {
		goto hx
	}
	re = 0
	bc = b
	bd = re
	be = 1729
	bf = d
	bg = c
	bh = f
	bi = by
	bj = e
	bk = re
	bl = a1
	bm = g
	bn = i
	bo = K
	goto h
hv:
	CN = m.Env.PyObject_GetAttr(m, l0, ra)
	a = m.M
	bz = CN
	goto hw
hx:
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = iy
	rf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < rf {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = rf + 1
hy:
	*(*int32)(unsafe.Add(a, uint32(a2)+20)) = l1
	cc = m.Env.PyUnicode_Format(m, by, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cc
	if cc == 0 {
		s0 = 0
		s1 = a2
		goto b8
	}
	rg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < rg {
		goto c2
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = rh
	if rh != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
c2:
	iz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	CQ = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	CR = m.G21
	if CQ == CR {
		goto hz
	}
	eZ = -2147483647
	e0 = b + 84
aF:
	CS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = CS
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	CT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	CU = Fn8056(m, CT, e0, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = CU
	CV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn8022(m, CV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	rm = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < rm {
		goto c3
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = rn
	if rn != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	iF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ro = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < ro {
		goto c4
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = rp
	if rp != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
c4:
	rq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = rq
	rr = 1729
	rs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if rs != 0 {
		goto hA
	}
	bc = b
	bd = 0
	be = rr
	bf = d
	bg = c
	bh = f
	bi = by
	bj = e
	bk = rq
	bl = a1
	bm = g
	bn = i
	bo = K
	goto h
hz:
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(iz)+8))
	ri = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < ri {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(iA))) = ri + 1
hB:
	rj = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < rj {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(iB))) = rj + 1
hC:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iB
	iD = 2
	iE = b + 80
	rk = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < rk {
		eZ = iD
		e0 = iE
		goto aF
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = rl
	if rl != 0 {
		eZ = iD
		e0 = iE
		goto aF
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
	eZ = iD
	e0 = iE
	goto aF
hA:
	e1 = 0
	Fn8097(m, rs, e1, e1, e1)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	rt = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < rt {
		goto c5
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = ru
	if ru != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
c5:
	rv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rv
	bc = b
	bd = e1
	be = rr
	bf = d
	bg = c
	bh = f
	bi = by
	bj = e
	bk = rv
	bl = a1
	bm = g
	bn = i
	bo = K
	goto h
ca:
	rW = m.Env.PyErr_Occurred(m)
	a = m.M
	if rW == 0 {
		goto hD
	}
	De = m.G25
	Df = *(*int32)(unsafe.Add(a, uint32(De)))
	Dg = Fn8086(m, rW, Df)
	a = m.M
	if Dg == 0 {
		j = e3
		k = ai
		l = a4
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hD:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	rX = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < rX {
		goto c6
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = rY
	if rY != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
c6:
	rZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rZ
	Dh = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[64])))
	iT = Fn8466(m, Di, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iT
	r0 = 1753
	if iT == rZ {
		j = r0
		k = ai
		l = a4
		goto a
	}
	r1 = m.Env.PyNumber_InPlaceLshift(m, a4, iT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r1
	if r1 == 0 {
		j = r0
		k = ai
		l = a4
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	r2 = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < r2 {
		goto c7
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = r3
	if r3 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(b)+76))
	r4 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < r4 {
		goto c8
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = r5
	if r5 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
c8:
	r6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r6
	iV = m.Env.PyNumber_Negative(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iV
	dq = 1754
	if iV != 0 {
		goto hE
	}
	j = dq
	k = ai
	l = ci
	goto a
hF:
	j = 1752
	k = a3
	l = bA
	goto a
f8:
	rD = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < rD {
		goto c9
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = rE
	if rE != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	rF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < rF {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = rF + 1
hG:
	rG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+52))
	rI = *(*int32)(unsafe.Add(a, uint32(rG)+56))
	if rI == 0 {
		goto da
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+4))
	if rJ == 0 {
		goto da
	}
	C6 = m.T0[rJ].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	dp = C6
db:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dp
	if dp == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dp
	Da = m.G1
	Db = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	Dc = m.Env.PyObject_VectorcallMethod(m, Db, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Dc
	rK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < rK {
		goto dc
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = rL
	if rL != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	iP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	rM = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < rM {
		goto dd
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = rN
	if rN != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
dd:
	rO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rO
	rP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if rP == rO {
		goto aG
	}
	rQ = Fn8465(m, bA, rP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rQ
	if rQ == 0 {
		goto aG
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < rR {
		goto de
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = rS
	if rS != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	rT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	rU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rU {
		goto df
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = rV
	if rV != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Dd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iR = m.T0[iJ].(func(*base.Module, int32) int32)(m, Dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iR
	if iR != 0 {
		iM = a3
		iN = iR
		iO = rT
		do = iM
		a3 = iN
		ch = iO
		goto f7
	}
	ai = a3
	a4 = rT
	goto ca
da:
	if rH == 0 {
		goto hH
	}
	C7 = *(*int32)(unsafe.Add(a, uint32(rH)+12))
	if C7 != 0 {
		C8 = Fn8423(m, c, a3)
		a = m.M
		dp = C8
		goto db
	}
hH:
	C9 = Fn8424(m, c, a3)
	a = m.M
	dp = C9
	goto db
aG:
	goto hF
hE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iV
	Dj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Dj
	Dk = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Dl
	Dm = m.G62
	Dn = Fn8056(m, Dm, b+84, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Dn
	Do = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8022(m, Do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	iW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	r7 = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < r7 {
		goto dg
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = r8
	if r8 != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r9 == 0 {
		j = dq
		k = ai
		l = ci
		goto a
	}
	iX = m.Env.PyObject_GetIter(m, r9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iX
	if iX == 0 {
		j = dq
		k = ai
		l = ci
		goto a
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(Dp)+112))
	if iY == 0 {
		j = dq
		k = ai
		l = ci
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	sa = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < sa {
		goto dh
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = sb
	if sb != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
dh:
	sc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sc
	Dq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i0 = m.T0[iY].(func(*base.Module, int32) int32)(m, Dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i0
	if i0 == sc {
		cl = ci
		i6 = ai
		goto di
	}
	i1 = ci
	i2 = ai
	i3 = i0
	cj = i1
	sd = i2
	a5 = i3
hI:
	Fn8022(m, sd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Dr = m.G1
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[64])))
	aw = Fn8464(m, cj, Ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	if aw != 0 {
		goto hJ
	}
	j = 1755
	k = a5
	l = cj
	goto a
di:
	sp = m.Env.PyErr_Occurred(m)
	a = m.M
	if sp == 0 {
		goto dj
	}
	Dz = m.G25
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)))
	DB = Fn8086(m, sp, DA)
	a = m.M
	if DB != 0 {
		goto hK
	}
	j = dq
	k = i6
	l = cl
	goto a
hL:
	cl = e4
	i6 = a5
	goto di
hJ:
	se = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < se {
		goto dk
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = sf
	if sf != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	sg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < sg {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = sg + 1
hM:
	ck = Fn8425(m, c, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ck
	if ck == 0 {
		j = 1756
		k = a5
		l = aw
		goto a
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Dt
	Du = m.G1
	Dv = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ck
	sh = 0
	Dw = m.Env.PyObject_VectorcallMethod(m, Dv, b+80, int32(-2147483646), sh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Dw
	Dx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8022(m, Dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = sh
	si = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < si {
		goto dl
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = sj
	if sj != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	sk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if sk == 0 {
		j = 1756
		k = a5
		l = aw
		goto a
	}
	e4 = Fn8465(m, aw, sk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e4
	if e4 == 0 {
		j = 1756
		k = a5
		l = aw
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	sl = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < sl {
		goto dm
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = sm
	if sm != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	sn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < sn {
		goto dn
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = so
	if so != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Dy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i5 = m.T0[iY].(func(*base.Module, int32) int32)(m, Dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i5
	if i5 != 0 {
		i1 = e4
		i2 = a5
		i3 = i5
		cj = i1
		sd = i2
		a5 = i3
		goto hI
	}
	goto hL
dj:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	sq = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < sq {
		goto do
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = sr
	if sr != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
do:
	ss = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ss
	st = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < st {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = st + 1
hN:
	DC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	DD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	DE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8256(m, dn, DC, DD, DE)
	a = m.M
	vq = b
	dG = cl
	dH = d
	dI = c
	dJ = i6
	dK = ss
	vr = cl
	dL = e
	dM = cd
	dN = g
	dO = ce
	dP = cf
	goto dM
hK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dj
aH:
	sV = 0
	e8 = jd
	e9 = sV
	fa = sV
	goto aA
cb:
	jd = Z
	goto aH
cc:
	e8 = Z
	e9 = ax
	fa = 0
	goto aA
gd:
	sE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < sE {
		goto dp
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = sF
	if sF != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
dp:
	sG = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < sG {
		goto dq
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = sH
	if sH != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
dq:
	D0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	D1 = m.G21
	if D0 == D1 {
		goto hO
	}
	sM = -2147483647
	ja = 0
	sN = b + 32
	ds = Z
hP:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ja
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dr
	D2 = Fn8056(m, ds, sN, sM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D2
	Fn8022(m, ja)
	a = m.M
	sO = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < sO {
		goto dr
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = sP
	if sP != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
dr:
	sQ = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < sQ {
		goto ds
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = sR
	if sR != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
ds:
	sS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if sS != 0 {
		goto hQ
	}
	jd = 0
	goto aH
hO:
	i8 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	sI = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < sI {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(i9))) = sI + 1
hR:
	sJ = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < sJ {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = sJ + 1
hS:
	sK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < sK {
		goto dt
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = sL
	if sL != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
dt:
	sM = 2
	ja = i9
	sN = b + 28
	ds = i8
	goto hP
hQ:
	jb = 0
	D3 = m.G5
	Fn8097(m, sS, jb, jb, D3)
	a = m.M
	jc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	sT = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < sT {
		goto du
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = sU
	if sU != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
du:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	jd = jb
	goto aH
ag:
	Eq = m.Env.PyErr_GivenExceptionMatches(m, aa, n)
	a = m.M
	fk = Eq
	goto af
ba:
	if s6&67108864 == 0 {
		goto ag
	}
	jj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= jj {
		goto hT
	}
	jp = 0
dv:
	fk = jp
	goto af
p:
	tc = dt
	goto dS
dQ:
	ji = aa
hU:
	if ji == 0 {
		goto hV
	}
	tb = *(*int32)(unsafe.Add(a, uint32(ji)+128))
	if tb != n {
		ji = tb
		goto hU
	}
	dt = s7
	goto p
dR:
	jg = jf + 16
	jh = s8 + -1
hW:
	s9 = *(*int32)(unsafe.Add(a, uint32(jg)))
	ta = base.B2i32(s9 == n)
	if s9 == n {
		dt = ta
		goto p
	}
	if jh != 0 {
		jg = jg + 4
		jh = jh + -1
		goto hW
	}
	dt = ta
	goto p
hV:
	Ej = m.G18
	dt = base.B2i32(n == Ej)
	goto p
hT:
	jk = n + 16
	td = jj
hX:
	Ek = *(*int32)(unsafe.Add(a, uint32(jk)))
	if aa == Ek {
		goto hY
	}
	te = td + -1
	if te != 0 {
		jk = jk + 4
		td = te
		goto hX
	}
	jl = 0
hZ:
	cp = *(*int32)(unsafe.Add(a, uint32(n+16+jl<<2)))
	El = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	Em = *(*int32)(unsafe.Add(a, uint32(El)+84))
	if -1 < Em {
		goto r
	}
	En = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+87)))
	if En&64 == 0 {
		goto r
	}
	fj = 1
	if aa == cp {
		du = fj
		goto s
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aa)+172))
	if jm == 0 {
		goto h0
	}
	tf = *(*int32)(unsafe.Add(a, uint32(jm)+8))
	if tf < 1 {
		goto r
	}
	jn = jm + 16
	tg = tf
h1:
	Eo = *(*int32)(unsafe.Add(a, uint32(jn)))
	if Eo == cp {
		du = fj
		goto s
	}
	th = tg + -1
	if th == 0 {
		goto r
	}
	jn = jn + 4
	tg = th
	goto h1
hY:
	jp = 1
	goto dv
s:
	jp = du
	goto dv
h2:
	du = 0
	goto s
r:
	tj = jl + 1
	if tj != jj {
		jl = tj
		goto hZ
	}
	goto h2
h0:
	jo = aa
h3:
	if jo == 0 {
		goto h4
	}
	ti = *(*int32)(unsafe.Add(a, uint32(jo)+128))
	if ti != cp {
		jo = ti
		goto h3
	}
	du = fj
	goto s
h4:
	Ep = m.G18
	if cp == Ep {
		du = fj
		goto s
	}
	goto r
dT:
	ts = m.G1
	Fn8063(m, ts+50180, 1686, ts+1558)
	a = m.M
	Fn8261(m, bs, b+104, b+108, b+76)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	tt = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < tt {
		dv = jr
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(jr))) = tt + 1
	Et = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dv = Et
h5:
	tu = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[51])))
	js = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[42])))
	Ev = *(*int32)(unsafe.Add(a, uint32(js)+12))
	dw = m.Env.X_PyDict_GetItem_KnownHash(m, Eu, js, Ev)
	a = m.M
	if dw == 0 {
		goto h6
	}
	tv = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < tv {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = tv + 1
h7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dw
	L = dw
h8:
	Ez = m.G1
	fp = 0
	fq = m.Env.PyObject_Str(m, dv)
	a = m.M
	if fq == fp {
		goto dw
	}
	EA = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[52])))
	EB = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	EC = m.G20
	if EB == EC {
		aj = fq
		goto h9
	}
	ty = Fn8249(m, fq, EA)
	a = m.M
	if ty == 0 {
		goto dw
	}
	aj = ty
h9:
	ED = m.G1
	fr = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if fr != 0 {
		goto ia
	}
	aD = aj
	aE = fp
	aF = L
t:
	dC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bE
	if aF == bE {
		goto aI
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < t0 {
		goto aI
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = t1
	if t1 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aI:
	t2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t2
	if aD == t2 {
		goto aJ
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < t3 {
		goto aJ
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = t4
	if t4 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aJ:
	if aE == 0 {
		goto aK
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < t5 {
		goto aK
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = t6
	if t6 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aK:
	t7 = *(*int32)(unsafe.Add(a, uint32(dC)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(t7)))
	EO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(t7))) = EO
	if aG == 0 {
		goto ib
	}
	EP = m.G5
	if aG != EP {
		goto ic
	}
ib:
	t8 = 0
	if aG == t8 {
		goto aL
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < t9 {
		goto aL
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ua
	if ua != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aL:
	ud = 0
	cs = ud
	ct = ud
	jx = t8
id:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jx
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ct
	Fn8261(m, dC, b+56, b+52, b+48)
	a = m.M
	ue = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < ue {
		goto dx
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = uf
	if uf != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
dx:
	ug = *(*int32)(unsafe.Add(a, uint32(dC)+92))
	fu = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = jx
	if fu == 0 {
		goto aM
	}
	uh = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < uh {
		goto aM
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = ui
	if ui != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
aM:
	if cs == 0 {
		goto aN
	}
	uj = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < uj {
		goto aN
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = uk
	if uk != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aN:
	if ct == 0 {
		goto aO
	}
	ul = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ul {
		goto aO
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = um
	if um != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aO:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fw == 0 {
		goto dy
	}
	EQ = *(*int32)(unsafe.Add(a, uint32(fw)+20))
	if EQ == cu {
		goto dy
	}
	ER = m.Env.PyException_SetTraceback(m, fw, cu)
	a = m.M
dy:
	fx = *(*int32)(unsafe.Add(a, uint32(dC)+88))
	*(*int32)(unsafe.Add(a, uint32(dC)+88)) = fw
	if fx == 0 {
		goto aP
	}
	un = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < un {
		goto aP
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = uo
	if uo != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
aP:
	if fv == 0 {
		goto aQ
	}
	up = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < up {
		goto aQ
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = uq
	if uq != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
aQ:
	if cu == 0 {
		goto aR
	}
	ur = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ur {
		goto aR
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = us
	if us != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aR:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cv
	ES = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ET = *(*int32)(unsafe.Add(a, uint32(b)+68))
	EU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bF = ES
	bG = 1688
	fy = ET
	bH = EU
	goto w
dz:
	aD = 0
	aE = tY
	aF = tZ
	goto t
dw:
	tY = fp
	tZ = L
	goto dz
K:
	tY = 0
	tZ = ft
	goto dz
h6:
	tw = m.Env.PyErr_Occurred(m)
	a = m.M
	if tw == 0 {
		goto dA
	}
	Ew = m.G15
	Ex = *(*int32)(unsafe.Add(a, uint32(Ew)))
	Ey = m.Env.PyErr_GivenExceptionMatches(m, tw, Ex)
	a = m.M
	if Ey != 0 {
		goto ie
	}
	tx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = tx
	ft = tx
	goto K
dA:
	jt = Fn8070(m, js)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jt
	fo = 0
	if jt == fo {
		aD = fo
		aE = fo
		aF = fo
		goto t
	}
	L = jt
	goto h8
ie:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dA
ia:
	EE = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[52])))
	EF = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	EG = m.G20
	if EF == EG {
		a8 = fr
		goto dB
	}
	tz = Fn8249(m, fr, EE)
	a = m.M
	if tz != 0 {
		a8 = tz
		goto dB
	}
	aD = aj
	aE = fp
	aF = L
	goto t
dB:
	EH = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = EI
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	tA = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a8
	EJ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	EK = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	tB = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	tC = 25
	tD = 31
	tE = 2
	tF = 7
	dx = Fn8292(m, b+80, 3, EJ+EK+4, tB<<(uint(tC)%32)>>(uint(tD)%32)+int32(uint32(tB)>>(uint(tE)%32))&tF|(tA<<(uint(tC)%32)>>(uint(tD)%32)+int32(uint32(tA)>>(uint(tE)%32))&tF))
	a = m.M
	if dx == 0 {
		aD = aj
		aE = a8
		aF = L
		goto t
	}
	tG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < tG {
		goto dC
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = tH
	if tH != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
dC:
	tI = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < tI {
		goto dD
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = tJ
	if tJ != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
dD:
	EL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	EM = m.G21
	if EL == EM {
		goto ig
	}
	cr = 0
	dy = L
	tO = -2147483647
	tP = b + 32
ih:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cr
	dz = Fn8056(m, dy, tP, tO)
	a = m.M
	if cr == 0 {
		goto aS
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < tQ {
		goto aS
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = tR
	if tR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aS:
	tS = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < tS {
		goto dE
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = tT
	if tT != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
dE:
	tU = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < tU {
		goto dF
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = tV
	if tV != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
dF:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dA
	if dz == dA {
		aD = dA
		aE = dA
		aF = dA
		goto t
	}
	dB = 0
	EN = m.G5
	Fn8097(m, dz, dB, dB, EN)
	a = m.M
	tW = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < tW {
		ft = dB
		goto K
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = tX
	if tX != 0 {
		ft = dB
		goto K
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	ft = dB
	goto K
ig:
	fs = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ju = *(*int32)(unsafe.Add(a, uint32(L)+12))
	tK = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < tK {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = tK + 1
ii:
	tL = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < tL {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = tL + 1
ij:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fs
	tM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < tM {
		goto dG
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = tN
	if tN != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
dG:
	cr = ju
	dy = fs
	tO = 2
	tP = b + 28
	goto ih
ic:
	jv = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ub = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < ub {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(jv))) = ub + 1
ik:
	dD = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if dD != 0 {
		goto il
	}
	jw = 0
dH:
	cs = jv
	ct = jw
	jx = aG
	goto id
il:
	uc = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < uc {
		jw = dD
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = uc + 1
	jw = dD
	goto dH
}
func Fn11754(m *base.Module, l0 int32) int32 {
	a := m.M
	var cI, ng, h, nh, dH, ni, nj, nk, dI, dJ, cJ, cY, dK, dL, dM, dN int32
	var dO, dP, cZ, nl, nm, nn, no, c0, dQ, c1, dR, np, dS, c2, nq, dT int32
	var nr, dU, dV, dW, dX, dY, dZ, d0, c3, n, bC, d1, d2, c4, ns, nt int32
	var aK, cK, C, nu, nv, d3, d4, nw, d5, d6, c5, bD, nx, ny, c6, cL int32
	var c7, c8, cM, cN, c9, da, cO, db, nz, nA, d7, d8, cP, nB, cQ, d9 int32
	var ea, nC, eb, ec, dc, cR, ed, ee, ef, dd, de, eg, eh, ei, ej, ek int32
	var df, el, nD, nE, nF, em, cS, nG, en, eo, nH, ep, nI, nJ, eq, bE int32
	var er, es, et, eu, nK, nL, ev, nM, nN, dg, nO, ew, nP, nQ, nR, dh int32
	var nS, nT, nU, nV, di, nW, nX, ex, nY, nZ, n0, n1, n2, n3, n4, n5 int32
	var n6, n7, n8, n9, g, oa, i, ob, oc, od, oe, of, og, oh, oi, oj int32
	var ok, ol, om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz int32
	var oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, aL, dj, ey, oK, oL, oM int32
	var ez, eA, eB, oN, oO, o, eC, oP, oQ, aM, eD, oR, oS, oT, eE, eF int32
	var eG, eH, eI, bF, oU, oV, oW, oX, D, oY, eJ, oZ, o0, o1, eK, eL int32
	var eM, bG, o2, o3, o4, o5, E, o6, eN, o7, o8, o9, eO, eP, eQ, bH int32
	var pa, pb, pc, pd, F, pe, eR, pf, pg, ph, eS, eT, eU, bI, pi, pj int32
	var pk, pl, G, pm, eV, pn, po, pp, eW, eX, eY, bJ, pq, pr, ps, pt int32
	var H, pu, eZ, pv, pw, px, e0, e1, e2, bK, py, pz, pA, pB, I, pC int32
	var e3, pD, pE, pF, e4, e5, e6, bL, pG, pH, pI, pJ, J, pK, e7, pL int32
	var pM, pN, e8, e9, fa, bM, pO, pP, pQ, pR, K, pS, fb, pT, pU, pV int32
	var fc, fd, fe, bN, pW, pX, pY, pZ, L, p0, ff, p1, p2, p3, fg, fh int32
	var fi, bO, p4, p5, p6, p7, N, p8, fj, p9, qa, qb, fk, fl, fm, bP int32
	var qc, qd, qe, qf, O, qg, fn, qh, qi, qj, fo, fp, fq, bQ, qk, ql int32
	var qm, qn, P, qo, fr, qp, qq, qr, fs, ft, fu, bR, qs, qt, qu, qv int32
	var Q, qw, fv, qx, qy, qz, fw, fx, fy, bS, qA, qB, qC, qD, R, qE int32
	var fz, qF, qG, qH, fA, fB, fC, bT, qI, qJ, qK, qL, S, qM, fD, qN int32
	var qO, qP, fE, fF, fG, bU, qQ, qR, qS, qT, T, qU, fH, qV, qW, qX int32
	var fI, fJ, fK, bV, qY, qZ, q0, q1, U, q2, fL, q3, q4, q5, fM, fN int32
	var fO, bW, q6, q7, q8, q9, V, ra, fP, rb, rc, rd, fQ, fR, re, rf int32
	var aN, fS, fT, rg, rh, ri, fU, fV, fW, bX, rj, rk, rl, rm, W, rn int32
	var fX, ro, rp, rq, fY, fZ, f0, bY, rr, rs, rt, ru, X, rv, f1, rw int32
	var rx, ry, f2, f3, f4, bZ, rz, rA, rB, rC, Y, rD, f5, rE, rF, rG int32
	var f6, f7, f8, b0, rH, rI, rJ, rK, Z, rL, f9, rM, rN, rO, ga, gb int32
	var gc, b1, rP, rQ, rR, rS, aa, rT, gd, rU, rV, rW, ge, gf, gg, b2 int32
	var rX, rY, rZ, r0, ab, r1, gh, r2, r3, r4, gi, gj, gk, b3, r5, r6 int32
	var r7, r8, ac, r9, gl, sa, sb, sc, gm, gn, gp, b4, sd, se, sf, sg int32
	var ad, sh, gq, si, sj, sk, gr, gs, gt, b5, sl, sm, sn, so, ae, sp int32
	var gu, sq, sr, ss, gv, gw, gx, b6, st, su, sv, sw, af, sx, gy, sy int32
	var sz, sA, gz, gA, gB, b7, sB, sC, sD, sE, ag, sF, gC, sG, sH, sI int32
	var gD, gE, gF, b8, sJ, sK, sL, sM, ah, sN, gG, sO, sP, sQ, gH, gI int32
	var gJ, b9, sR, sS, sT, sU, ai, sV, gK, sW, sX, sY, gL, gM, gN, ca int32
	var sZ, s0, s1, s2, aj, s3, gO, s4, s5, s6, gP, gQ, gR, cb, s7, s8 int32
	var s9, ta, ak, tb, gS, tc, td, te, gT, gU, gV, cc, tf, tg, th, ti int32
	var al, tj, gW, tk, tl, tm, gX, gY, gZ, cd, tn, to, tp, tq, am, tr int32
	var g0, ts, tt, tu, g1, g2, g3, ce, tv, tw, tx, ty, an, tz, g4, tA int32
	var tB, tC, g5, g6, g7, cf, tD, tE, tF, tG, ao, tH, g8, tI, tJ, tK int32
	var g9, ha, cg, tL, tM, tN, tO, p, tP, tQ, dk, hb, hc, hd, tR, tS int32
	var tT, he, hf, hg, ch, tU, tV, tW, tX, ap, tY, hh, tZ, t0, t1, hi int32
	var hj, dl, t2, t3, t4, j, t5, t6, hk, hl, hm, t7, t8, hn, ho, dm int32
	var hp, ci, t9, ua, ub, uc, q, ud, ue, uf, ug, hq, uh, ui, hr, hs int32
	var ht, dn, hu, cj, uj, uk, ul, um, r, un, uo, up, uq, hv, ur, us int32
	var hw, hx, hy, do, hz, ck, ut, uu, uv, uw, s, ux, uy, uz, uA, hA int32
	var uB, uC, hB, hC, hD, dp, hE, cl, uD, uE, uF, uG, t, uH, uI, uJ int32
	var uK, hF, uL, uM, hG, hH, hI, hJ, hK, uN, uO, aq, uP, hL, uQ, uR int32
	var uS, hM, hN, hO, hP, dq, uT, uU, uV, k, uW, uX, hQ, hR, hS, uY int32
	var uZ, hT, hU, dr, hV, cm, u0, u1, u2, u3, u, u4, u5, u6, u7, hW int32
	var u8, u9, hX, hY, hZ, ds, h0, cn, va, vb, vc, vd, v, ve, vf, vg int32
	var vh, h1, vi, vj, h2, h3, h4, dt, h5, co, vk, vl, vm, vn, w, vo int32
	var vp, vq, vr, h6, vs, vt, h7, h8, h9, du, ia, cp, vu, vv, vw, vx int32
	var x, vy, vz, vA, vB, ib, vC, vD, ic, id, ie, ig, ih, vE, vF, ar int32
	var vG, ii, vH, vI, vJ, ij, ik, il, im, dv, vK, vL, vM, l, vN, vO int32
	var in, io, ip, vP, vQ, iq, ir, dw, is, cq, vR, vS, vT, vU, y, vV int32
	var vW, vX, vY, it, vZ, v0, iu, iv, iw, dx, ix, cr, v1, v2, v3, v4 int32
	var z, v5, v6, v7, v8, iy, v9, wa, iz, iA, iB, dy, iC, cs, wb, wc int32
	var wd, we, A, wf, wg, wh, wi, iD, wj, wk, iE, iF, iG, dz, iH, ct int32
	var wl, wm, wn, wo, B, wp, wq, wr, ws, iI, wt, wu, iJ, iK, iL, iM int32
	var iN, wv, ww, as, wx, iO, wy, wz, wA, iP, iQ, iR, iS, iT, cu, wB int32
	var wC, wD, wE, at, wF, iU, wG, wH, wI, iV, iW, iX, cv, wJ, wK, wL int32
	var wM, au, wN, iY, wO, wP, wQ, iZ, i0, i1, cw, wR, wS, wT, wU, av int32
	var wV, i2, wW, wX, wY, i3, i4, i5, cx, wZ, w0, w1, w2, aw, w3, i6 int32
	var w4, w5, w6, i7, i8, i9, cy, w7, w8, w9, xa, ax, xb, ja, xc, xd int32
	var xe, jb, jc, jd, cz, xf, xg, xh, xi, ay, xj, je, xk, xl, xm, jf int32
	var jg, jh, cA, xn, xo, xp, xq, az, xr, ji, xs, xt, xu, jj, jk, jl int32
	var cB, xv, xw, xx, xy, aA, xz, jm, xA, xB, xC, jn, jo, jp, cC, xD int32
	var xE, xF, xG, aB, xH, jq, xI, xJ, xK, jr, js, jt, cD, xL, xM, xN int32
	var xO, aC, xP, ju, xQ, xR, xS, jv, jw, jx, cE, xT, xU, xV, xW, aD int32
	var xX, jy, xY, xZ, x0, jz, jA, jB, cF, x1, x2, x3, x4, aE, x5, jC int32
	var x6, x7, x8, jD, jE, jF, cG, x9, ya, yb, yc, aF, yd, jG, ye, yf int32
	var yg, jH, jI, jJ, cH, yh, yi, yj, yk, aG, yl, jK, ym, yn, yo, jL int32
	var jM, aO, jN, yp, yq, aP, yr, jO, jP, jQ, ys, dA, dB, yt, aH, yu int32
	var jR, aQ, yv, yw, yx, jS, jT, jU, jV, yy, dC, yz, yA, yB, yC, yD int32
	var jW, jX, cT, cU, cV, yE, yF, yG, cW, jY, jZ, j0, yH, yI, yJ, yK int32
	var yL, aR, j1, j2, yM, yN, yO, j3, j4, yP, yQ, aS, j5, j6, yR, yS int32
	var yT, j7, j8, yU, yV, aT, j9, ka, yW, yX, yY, kb, kc, yZ, y0, aU int32
	var kd, ke, y1, y2, y3, kf, kg, y4, y5, aV, kh, ki, y6, y7, y8, kj int32
	var kk, y9, za, aW, kl, km, zb, zc, zd, kn, ko, ze, zf, aX, kp, kq int32
	var zg, zh, zi, kr, ks, zj, zk, aY, kt, ku, zl, zm, zn, kv, kw, zo int32
	var zp, aZ, kx, ky, zq, zr, zs, kz, kA, zt, zu, a0, kB, kC, zv, zw int32
	var zx, kD, kE, zy, zz, a1, kF, kG, zA, zB, zC, kH, kI, zD, zE, a2 int32
	var kJ, kK, zF, zG, zH, kL, kM, zI, zJ, a3, kN, kO, zK, zL, zM, kP int32
	var kQ, zN, zO, a4, kR, kS, zP, zQ, zR, kT, kU, zS, zT, a5, kV, kW int32
	var zU, zV, zW, kX, kY, zX, zY, a6, kZ, k0, zZ, z0, z1, k1, k2, z2 int32
	var z3, a7, k3, k4, z4, z5, z6, k5, k6, z7, z8, a8, k7, k8, z9, Aa int32
	var Ab, k9, la, Ac, Ad, a9, lb, lc, Ae, Af, Ag, ld, le, Ah, Ai, ba int32
	var lf, lg, Aj, Ak, Al, lh, li, Am, An, bb, lj, lk, Ao, Ap, Aq, ll int32
	var lm, Ar, As, bc, ln, lo, At, Au, Av, lp, lq, Aw, Ax, bd, lr, ls int32
	var Ay, Az, AA, lt, lu, AB, AC, be, lv, lw, AD, AE, AF, lx, ly, AG int32
	var AH, bf, lz, lA, AI, AJ, AK, lB, lC, AL, AM, bg, lD, lE, AN, AO int32
	var AP, lF, lG, AQ, AR, bh, lH, lI, AS, AT, AU, lJ, lK, AV, AW, bi int32
	var lL, lM, AX, AY, AZ, lN, lO, A0, A1, bj, lP, lQ, A2, A3, A4, lR int32
	var lS, A5, A6, bk, lT, lU, A7, A8, A9, lV, lW, Ba, Bb, bl, lX, lY int32
	var Bc, Bd, Be, lZ, l1, Bf, Bg, bm, l2, l3, Bh, Bi, Bj, l4, l5, Bk int32
	var Bl, bn, l6, l7, Bm, Bn, Bo, l8, l9, Bp, Bq, bo, ma, mb, Br, Bs int32
	var Bt, mc, md, Bu, Bv, bp, me, mf, Bw, Bx, By, mg, mh, Bz, BA, bq int32
	var mi, mj, BB, BC, BD, mk, ml, BE, BF, br, mm, mn, BG, BH, BI, mo int32
	var mp, BJ, BK, bs, mq, mr, BL, BM, BN, ms, mt, BO, BP, bt, mu, mv int32
	var BQ, BR, BS, mw, mx, BT, BU, bu, my, mz, BV, BW, BX, mA, mB, BY int32
	var BZ, bv, mC, mD, B0, B1, B2, mE, mF, B3, B4, bw, mG, mH, B5, B6 int32
	var B7, mI, mJ, B8, B9, bx, mK, mL, Ca, Cb, Cc, mM, mN, Cd, Ce, by int32
	var mO, mP, Cf, Cg, Ch, mQ, mR, Ci, Cj, bz, mS, mT, Ck, Cl, Cm, mU int32
	var mV, Cn, Co, bA, mW, mX, Cp, Cq, Cr, mY, mZ, bB, m0, m1, Cs, Ct int32
	var Cu, m2, m3, b, c, d, m4, m5, aI, aJ, m6, m7, m8, Cv, Cw, Cx int32
	var dD, dE, m9, na, e, f, Cy, nb, Cz, CA, dF, nc, cX, CB, nd, ne int32
	var CC, CD, CE, CF, CG, CH, nf, dG int32
	var CI, CJ, CK, CL, CM, CN, CO, CP, CQ, CR, CS int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = np, oY, o6, pe, pm, pu, pC, pK, pS, p0, p8, qg, qo, qw, qE, qM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qU, q2, ra, rn, rv, rD, rL, rT, r1, r9, sh, sp, sx, sF, sN, sV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = s3, tb, tj, tr, tz, tH, tP, tY, ud, un, ux, uH, uP, u4, ve, vo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vy, vG, vV, v5, wf, wp, wx, wF, wN, wV, w3, xb, xj, xr, xz, xH
	_, _, _, _, _ = xP, xX, x5, yd, yl
	cI = 0
	ng = m.G0
	h = ng - 288
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+280)) = cI
	*(*int32)(unsafe.Add(a, uint32(h)+276)) = cI
	nh = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[77])))
	if dH == cI {
		goto bA
	}
	if dH == l0 {
		dG = cI
		goto g
	}
	ni = m.G1
	nj = m.G6
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	m.Env.PyErr_SetString(m, nk, ni+91125)
	a = m.M
	dG = -1
g:
	m.G0 = h + 288
	return dG
bA:
	*(*int32)(unsafe.Add(a, uint32(h)+284)) = l0
	dI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dI {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dI + 1
bB:
	dJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[77]))) = l0
	cJ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[78]))) = cJ
	cY = 0
	if cJ != 0 {
		goto bC
	}
	e = cY
	f = 1
b:
	Cy = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[77])))
	if nb == 0 {
		goto bD
	}
	Cz = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[78])))
	if e^1|base.B2i32(CA == 0) != 0 {
		cX = nb
		goto bE
	}
	dF = m.G1
	Fn11778(m, dF+32702, f, dF+2537)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[77])))
	if nc == 0 {
		goto d
	}
	cX = nc
bE:
	CB = m.G1
	*(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[77]))) = 0
	nd = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < nd {
		goto d
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ne
	if ne != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
d:
	CG = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[77])))
	if CH != 0 {
		goto bF
	}
	nf = -1
bG:
	dG = nf
	goto g
bC:
	dK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < dK {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = dK + 1
bH:
	dL = m.G1
	dM = m.Env.PyImport_AddModuleRef(m, dL+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[79]))) = dM
	if dM == 0 {
		e = cY
		f = 1
		goto b
	}
	dN = m.G1
	dO = m.Env.PyImport_AddModuleRef(m, dN+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[80]))) = dO
	if dO == 0 {
		e = cY
		f = 1
		goto b
	}
	dP = 0
	cZ = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[77])))
	nm = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[79])))
	nn = m.Env.PyObject_SetAttrString(m, nl, cZ+76223, nm)
	a = m.M
	if !(dP <= nn) {
		e = dP
		f = 1
		goto b
	}
	no = m.G7
	c0 = *(*int32)(unsafe.Add(a, uint32(no)))
	if c0&-65536 == 51314688 {
		goto bI
	}
	dQ = 16
	*(*int32)(unsafe.Add(a, uint32(h+32))) = int32(uint32(c0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(h+36))) = int32(uint32(c0)>>(uint(dQ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 64424509443
	c1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = c1 + 32707
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c1 + 49329
	dR = h + 48
	np = m.Env.PyOS_snprintf(m, dR, int32(200), c1+66380, h+dQ)
	a = m.M
	dS = 1
	c2 = 0
	nq = m.Env.PyErr_WarnEx(m, c2, dR, dS)
	a = m.M
	if nq < c2 {
		e = c2
		f = dS
		goto b
	}
bI:
	dT = 0
	nr = m.G1
	dU = m.Env.PyTuple_New(m, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[81]))) = dU
	if dU == 0 {
		e = dT
		f = 1
		goto b
	}
	dV = 0
	dW = m.G1
	dX = m.Env.PyBytes_FromStringAndSize(m, dW+95378, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[82]))) = dX
	if dX == 0 {
		e = dV
		f = 1
		goto b
	}
	dY = 0
	dZ = m.G1
	d0 = m.Env.PyUnicode_FromStringAndSize(m, dZ+95378, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[83]))) = d0
	if d0 == 0 {
		e = dY
		f = 1
		goto b
	}
	c3 = 0
	n = m.Env.PyBytes_FromStringAndSize(m, c3, int32(3746))
	a = m.M
	if n == c3 {
		e = c3
		f = 1
		goto b
	}
	bC = n + 16
	d1 = 0
	d2 = d1
	c4 = d1
bJ:
	ns = m.G1
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(ns+628512+c4))))
	aK = d2
	cK = nt | 65280
	C = c4 + 1
bK:
	if cK&1 == 0 {
		goto bL
	}
	nu = m.G1
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(nu+628512+C))))
	*(*uint8)(unsafe.Add(a, uint32(bC+aK))) = uint8(nv)
	d3 = 1
	cM = aK + d3
	cN = C + d3
bM:
	if 3746 <= uint32(cM) {
		goto bN
	}
	if cK&512 == 0 {
		d2 = cM
		c4 = cN
		goto bJ
	}
	aK = cM
	cK = int32(uint32(cK) >> 1)
	C = cN
	goto bK
bN:
	if cN != 2120 {
		goto bO
	}
	c9 = 0
	da = c9
	cO = c9
	db = c9
bP:
	nz = m.G1
	nA = int32(*(*uint16)(unsafe.Add(a, uint32(nz+627504+cO))))
	d7 = nA & 511
	d8 = 0
	cP = m.Env.PyUnicode_DecodeUTF8(m, bC+da, d7, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cP
	if cP == d8 {
		cQ = cP
		goto h
	}
	if uint32(db) < 21 {
		cQ = cP
		goto h
	}
	m.Env.PyUnicode_InternInPlace(m, h+48)
	a = m.M
	nB = *(*int32)(unsafe.Add(a, uint32(h)+48))
	cQ = nB
h:
	if cQ != 0 {
		goto bQ
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d9 {
		goto i
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ea
	if ea != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	e = 0
	f = 1
	goto b
bL:
	d4 = C + 2
	nw = m.G1
	d5 = nw + 628512 + C
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(d5))))
	c5 = d6 & 255
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d5+1))))
	if d6 <= -1 {
		goto bR
	}
	c6 = d4
	cL = bD
	c7 = c5
j:
	c8 = cL + 3
	if c8 == 0 {
		goto bS
	}
	base.MemoryCopy(m, bC+aK, bC+(aK-(c7+cL))+-3, c8)
bS:
	cM = c8 + aK
	cN = c6
	goto bM
bR:
	if !(base.I32_extend8_s(bD) < 0) {
		c6 = d4
		cL = bD & 31
		c7 = bD<<2&384 + c5
		goto j
	}
	nx = m.G1
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(nx+628512+C+2))))
	c6 = C + 3
	cL = ny
	c7 = bD<<7&16256 + c5
	goto j
bO:
	Cv = m.G1
	Cw = m.G6
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)))
	m.Env.PyErr_SetString(m, Cx, Cv+64509)
	a = m.M
	dD = 0
	dE = 1
	m9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < m9 {
		e = dD
		f = dE
		goto b
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = na
	if na != 0 {
		e = dD
		f = dE
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = dD
	f = dE
	goto b
bT:
	dc = eb
	cR = -140
bU:
	ed = m.G1
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed+628368+cR+140))))
	ef = m.Env.PyBytes_FromStringAndSize(m, bC+dc, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed+935412+cR+1444))) = ef
	if ef != 0 {
		goto bV
	}
	dd = 0
	de = 1
	eg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eg {
		e = dd
		f = de
		goto b
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eh
	if eh != 0 {
		e = dd
		f = de
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = dd
	f = de
	goto b
bQ:
	nC = m.G1
	*(*int32)(unsafe.Add(a, uint32(nC+935412+cO+444))) = cQ
	eb = da + d7
	ec = db + 1
	if ec != 215 {
		da = eb
		cO = cO + 4
		db = ec
		goto bP
	}
	goto bT
bW:
	ej = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ej {
		goto k
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ek
	if ek != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	df = 444
bX:
	el = 1
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD+935412+df)))
	nF = m.Env.PyObject_Hash(m, nE)
	a = m.M
	if nF == -1 {
		goto bY
	}
	em = df + 4
	if em != 1444 {
		df = em
		goto bX
	}
	cS = 0
	nG = m.G1
	en = m.Env.PyLong_FromLong(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[84]))) = en
	if en == cS {
		e = cS
		f = el
		goto b
	}
	eo = 1
	nH = m.G1
	ep = m.Env.PyLong_FromLong(m, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[85]))) = ep
	if ep == 0 {
		e = cS
		f = eo
		goto b
	}
	nI = m.Env.PyErr_Occurred(m)
	a = m.M
	if nI != 0 {
		goto c
	}
	nJ = m.G8
	*(*int32)(unsafe.Add(a, uint32(h))) = nJ
	eq = 1
	bE = m.Env.PyTuple_Pack(m, eq, h)
	a = m.M
	if bE == 0 {
		goto bZ
	}
	er = m.G1
	es = Fn11755(m, 0, er+811936, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[86]))) = es
	et = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < et {
		ev = es
		goto b0
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = eu
	if eu != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
b1:
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[86])))
	ev = nL
b0:
	if ev != 0 {
		goto l
	}
bZ:
	nM = m.Env.PyErr_Occurred(m)
	a = m.M
	if nM == 0 {
		goto l
	}
	e = 1
	f = eq
	goto b
bV:
	ei = cR + 4
	if ei != 0 {
		dc = dc + ee
		cR = ei
		goto bU
	}
	goto bW
c:
	m8 = 1
	e = m8
	f = m8
	goto b
e:
	if aJ == 0 {
		e = g
		f = aI
		goto b
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < m6 {
		e = g
		f = aI
		goto b
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = m7
	if m7 != 0 {
		e = g
		f = aI
		goto b
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	e = g
	f = aI
	goto b
a:
	m4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m4 {
		aI = b
		aJ = d
		goto e
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = m5
	if m5 != 0 {
		aI = b
		aJ = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aI = b
	aJ = d
	goto e
bY:
	e = 0
	f = el
	goto b
l:
	nN = m.Env.PyErr_Occurred(m)
	a = m.M
	if nN != 0 {
		goto c
	}
	dg = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[86])))
	ew = Fn11755(m, nO, dg+812024, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[87]))) = ew
	if ew != 0 {
		goto b2
	}
	nP = m.Env.PyErr_Occurred(m)
	a = m.M
	if nP != 0 {
		goto c
	}
b2:
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[88])))
	if nR == 0 {
		goto b3
	}
	dh = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[77])))
	nT = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[89])))
	nU = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[90])))
	nV = m.Env.PyObject_SetAttr(m, nS, nT, nU)
	a = m.M
	if nV < 0 {
		goto c
	}
b3:
	di = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if di == 0 {
		goto c
	}
	nW = m.G1
	nX = m.Env.PyDict_GetItemString(m, di, nW+32707)
	a = m.M
	if nX != 0 {
		goto b4
	}
	ex = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[77])))
	nZ = m.Env.PyDict_SetItemString(m, di, ex+32707, nY)
	a = m.M
	if nZ < 0 {
		goto c
	}
b4:
	n0 = Fn11756(m)
	a = m.M
	if n0 < 0 {
		goto c
	}
	n1 = Fn11757(m)
	a = m.M
	if n1 < 0 {
		goto c
	}
	n2 = Fn11758(m)
	a = m.M
	if n2 < 0 {
		goto c
	}
	n3 = Fn11759(m)
	a = m.M
	if n3 < 0 {
		goto c
	}
	n4 = Fn11760(m)
	a = m.M
	if n4 < 0 {
		goto c
	}
	n5 = Fn11761(m)
	a = m.M
	if n5 < 0 {
		goto c
	}
	n6 = Fn11762(m)
	a = m.M
	if n6 < 0 {
		goto c
	}
	n7 = Fn11763(m)
	a = m.M
	if n7 < 0 {
		goto c
	}
	n8 = Fn11764(m)
	a = m.M
	if n8 < 0 {
		goto c
	}
	n9 = Fn11765(m)
	a = m.M
	if n9 < 0 {
		goto c
	}
	g = 1
	oa = Fn11766(m)
	a = m.M
	if !(0 <= oa) {
		e = g
		f = 1
		goto b
	}
	i = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = ob
	CI = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(h)+52)) = CI
	oc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = od
	CJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(h)+68)) = CJ
	oe = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = oe
	of = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = of
	og = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = og
	oh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = oh
	oi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = oi
	oj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = oj
	ok = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(h)+100)) = ok
	CK = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(h)+104)) = CK
	CL = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(h)+112)) = CL
	CM = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(h)+120)) = CM
	CN = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(h)+128)) = CN
	CO = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(h)+136)) = CO
	ol = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = ol
	om = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(h)+148)) = om
	CP = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = CP
	CQ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(h)+160)) = CQ
	CR = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(h)+168)) = CR
	CS = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(h)+176)) = CS
	on = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = on
	oo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = op
	oq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(h)+200)) = or
	os = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(h)+204)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = ot
	ou = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(h)+212)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(h)+216)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(h)+220)) = ow
	ox = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(h)+224)) = ox
	oy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(h)+228)) = oy
	oz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(h)+232)) = oz
	oA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(h)+236)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(h)+240)) = oB
	oC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(h)+244)) = oC
	oD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(h)+248)) = oD
	oE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(h)+252)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(h)+256)) = oF
	oG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(h)+260)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(h)+264)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(h)+272)) = oJ
	aL = Fn11767(m, h+48, 57)
	a = m.M
	if aL == 0 {
		e = g
		f = 13
		goto b
	}
	dj = 0
	ey = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[78])))
	oL = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[137])))
	oM = m.Env.PyDict_SetItem(m, oK, oL, aL)
	a = m.M
	if !(dj <= oM) {
		b = 13
		c = aL
		d = dj
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ez {
		goto m
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eA
	if eA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
m:
	eB = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[138])))
	o = Fn11768(m, oO, h+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+284)) = o
	if o == 0 {
		e = g
		f = 22
		goto b
	}
	eC = 22
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[91])))
	aM = Fn11769(m, o, oQ)
	a = m.M
	if aM == 0 {
		b = eC
		c = o
		d = dj
		goto a
	}
	eD = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[78])))
	oS = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[139])))
	oT = m.Env.PyDict_SetItem(m, oR, oS, aM)
	a = m.M
	if !(0 <= oT) {
		b = eC
		c = o
		d = aM
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eE {
		goto n
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eF
	if eF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
n:
	eG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eG {
		goto o
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eH
	if eH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	eI = 0
	bF = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[120])))
	oV = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[140])))
	oW = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[78])))
	oX = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[141])))
	D = Fn11770(m, bF+810896, oU, eI, oV, oW, oX)
	a = m.M
	if D == 0 {
		e = g
		f = 27
		goto b
	}
	oY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	eJ = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[78])))
	o0 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[120])))
	o1 = m.Env.PyDict_SetItem(m, oZ, o0, D)
	a = m.M
	if !(0 <= o1) {
		b = 27
		c = D
		d = eI
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eK {
		goto p
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eL
	if eL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	eM = 0
	bG = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[117])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[140])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[78])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[142])))
	E = Fn11770(m, bG+810912, o2, eM, o3, o4, o5)
	a = m.M
	if E == 0 {
		e = g
		f = 31
		goto b
	}
	o6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	eN = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[78])))
	o8 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[117])))
	o9 = m.Env.PyDict_SetItem(m, o7, o8, E)
	a = m.M
	if !(0 <= o9) {
		b = 31
		c = E
		d = eM
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eO {
		goto q
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eP
	if eP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	eQ = 0
	bH = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[98])))
	pb = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[140])))
	pc = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[78])))
	pd = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[143])))
	F = Fn11770(m, bH+810928, pa, eQ, pb, pc, pd)
	a = m.M
	if F == 0 {
		e = g
		f = 35
		goto b
	}
	pe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	eR = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[78])))
	pg = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[98])))
	ph = m.Env.PyDict_SetItem(m, pf, pg, F)
	a = m.M
	if !(0 <= ph) {
		b = 35
		c = F
		d = eQ
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eS {
		goto r
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eT
	if eT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	eU = 0
	bI = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[125])))
	pj = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[140])))
	pk = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[78])))
	pl = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[144])))
	G = Fn11770(m, bI+810944, pi, eU, pj, pk, pl)
	a = m.M
	if G == 0 {
		e = g
		f = 39
		goto b
	}
	pm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	eV = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[78])))
	po = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[125])))
	pp = m.Env.PyDict_SetItem(m, pn, po, G)
	a = m.M
	if !(0 <= pp) {
		b = 39
		c = G
		d = eU
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eW {
		goto s
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eX
	if eX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	eY = 0
	bJ = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[100])))
	pr = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[140])))
	ps = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[78])))
	pt = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[145])))
	H = Fn11770(m, bJ+810960, pq, eY, pr, ps, pt)
	a = m.M
	if H == 0 {
		e = g
		f = 43
		goto b
	}
	pu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	eZ = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[78])))
	pw = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[100])))
	px = m.Env.PyDict_SetItem(m, pv, pw, H)
	a = m.M
	if !(0 <= px) {
		b = 43
		c = H
		d = eY
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e0 {
		goto t
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e1
	if e1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	e2 = 0
	bK = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[102])))
	pz = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[140])))
	pA = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[78])))
	pB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[146])))
	I = Fn11770(m, bK+810976, py, e2, pz, pA, pB)
	a = m.M
	if I == 0 {
		e = g
		f = 47
		goto b
	}
	pC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	e3 = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[78])))
	pE = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[102])))
	pF = m.Env.PyDict_SetItem(m, pD, pE, I)
	a = m.M
	if !(0 <= pF) {
		b = 47
		c = I
		d = e2
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e4 {
		goto u
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e5
	if e5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	e6 = 0
	bL = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[127])))
	pH = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[140])))
	pI = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[78])))
	pJ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[147])))
	J = Fn11770(m, bL+810992, pG, e6, pH, pI, pJ)
	a = m.M
	if J == 0 {
		e = g
		f = 53
		goto b
	}
	pK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	e7 = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[78])))
	pM = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[127])))
	pN = m.Env.PyDict_SetItem(m, pL, pM, J)
	a = m.M
	if !(0 <= pN) {
		b = 53
		c = J
		d = e6
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e8 {
		goto v
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e9
	if e9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	fa = 0
	bM = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[135])))
	pP = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[140])))
	pQ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[78])))
	pR = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[148])))
	K = Fn11770(m, bM+811008, pO, fa, pP, pQ, pR)
	a = m.M
	if K == 0 {
		e = g
		f = 57
		goto b
	}
	pS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	fb = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[78])))
	pU = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[135])))
	pV = m.Env.PyDict_SetItem(m, pT, pU, K)
	a = m.M
	if !(0 <= pV) {
		b = 57
		c = K
		d = fa
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fc {
		goto w
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fd
	if fd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	fe = 0
	bN = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[149])))
	pX = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[140])))
	pY = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[78])))
	pZ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[150])))
	L = Fn11770(m, bN+811024, pW, fe, pX, pY, pZ)
	a = m.M
	if L == 0 {
		e = g
		f = 61
		goto b
	}
	p0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	ff = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[78])))
	p2 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[149])))
	p3 = m.Env.PyDict_SetItem(m, p1, p2, L)
	a = m.M
	if !(0 <= p3) {
		b = 61
		c = L
		d = fe
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fg {
		goto x
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fh
	if fh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	fi = 0
	bO = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[151])))
	p5 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[140])))
	p6 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[78])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[152])))
	N = Fn11770(m, bO+811040, p4, fi, p5, p6, p7)
	a = m.M
	if N == 0 {
		e = g
		f = 65
		goto b
	}
	p8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	fj = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[78])))
	qa = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[151])))
	qb = m.Env.PyDict_SetItem(m, p9, qa, N)
	a = m.M
	if !(0 <= qb) {
		b = 65
		c = N
		d = fi
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fk {
		goto y
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fl
	if fl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	fm = 0
	bP = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[112])))
	qd = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[140])))
	qe = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[78])))
	qf = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[153])))
	O = Fn11770(m, bP+811056, qc, fm, qd, qe, qf)
	a = m.M
	if O == 0 {
		e = g
		f = 69
		goto b
	}
	qg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	fn = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[78])))
	qi = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[112])))
	qj = m.Env.PyDict_SetItem(m, qh, qi, O)
	a = m.M
	if !(0 <= qj) {
		b = 69
		c = O
		d = fm
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fo {
		goto z
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fp
	if fp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	fq = 0
	bQ = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[113])))
	ql = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[140])))
	qm = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[78])))
	qn = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[154])))
	P = Fn11770(m, bQ+811072, qk, fq, ql, qm, qn)
	a = m.M
	if P == 0 {
		e = g
		f = 73
		goto b
	}
	qo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	fr = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[78])))
	qq = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[113])))
	qr = m.Env.PyDict_SetItem(m, qp, qq, P)
	a = m.M
	if !(0 <= qr) {
		b = 73
		c = P
		d = fq
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fs {
		goto A
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ft
	if ft != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
A:
	fu = 0
	bR = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[91])))
	qt = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[140])))
	qu = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[78])))
	qv = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[155])))
	Q = Fn11770(m, bR+811088, qs, fu, qt, qu, qv)
	a = m.M
	if Q == 0 {
		e = g
		f = 79
		goto b
	}
	qw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	fv = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[78])))
	qy = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[91])))
	qz = m.Env.PyDict_SetItem(m, qx, qy, Q)
	a = m.M
	if !(0 <= qz) {
		b = 79
		c = Q
		d = fu
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fw {
		goto B
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fx
	if fx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
B:
	fy = 0
	bS = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[92])))
	qB = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[140])))
	qC = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[78])))
	qD = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[156])))
	R = Fn11770(m, bS+811104, qA, fy, qB, qC, qD)
	a = m.M
	if R == 0 {
		e = g
		f = 83
		goto b
	}
	qE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	fz = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[78])))
	qG = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[92])))
	qH = m.Env.PyDict_SetItem(m, qF, qG, R)
	a = m.M
	if !(0 <= qH) {
		b = 83
		c = R
		d = fy
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fA {
		goto C
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fB
	if fB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	fC = 0
	bT = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[157])))
	qJ = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[140])))
	qK = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[78])))
	qL = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[158])))
	S = Fn11770(m, bT+811120, qI, fC, qJ, qK, qL)
	a = m.M
	if S == 0 {
		e = g
		f = 87
		goto b
	}
	qM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	fD = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[78])))
	qO = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[157])))
	qP = m.Env.PyDict_SetItem(m, qN, qO, S)
	a = m.M
	if !(0 <= qP) {
		b = 87
		c = S
		d = fC
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fE {
		goto D
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fF
	if fF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
D:
	fG = 0
	bU = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[99])))
	qR = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[140])))
	qS = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[78])))
	qT = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[159])))
	T = Fn11770(m, bU+811136, qQ, fG, qR, qS, qT)
	a = m.M
	if T == 0 {
		e = g
		f = 91
		goto b
	}
	qU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	fH = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[78])))
	qW = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[99])))
	qX = m.Env.PyDict_SetItem(m, qV, qW, T)
	a = m.M
	if !(0 <= qX) {
		b = 91
		c = T
		d = fG
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fI {
		goto E
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fJ
	if fJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	fK = 0
	bV = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[107])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[140])))
	q0 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[78])))
	q1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[160])))
	U = Fn11770(m, bV+811152, qY, fK, qZ, q0, q1)
	a = m.M
	if U == 0 {
		e = g
		f = 95
		goto b
	}
	q2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	fL = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[78])))
	q4 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[107])))
	q5 = m.Env.PyDict_SetItem(m, q3, q4, U)
	a = m.M
	if !(0 <= q5) {
		b = 95
		c = U
		d = fK
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fM {
		goto F
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fN
	if fN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	fO = 0
	bW = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[108])))
	q7 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[140])))
	q8 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[78])))
	q9 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[161])))
	V = Fn11770(m, bW+811168, q6, fO, q7, q8, q9)
	a = m.M
	if V == 0 {
		e = g
		f = 99
		goto b
	}
	ra = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	fP = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[78])))
	rc = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[108])))
	rd = m.Env.PyDict_SetItem(m, rb, rc, V)
	a = m.M
	if !(0 <= rd) {
		b = 99
		c = V
		d = fO
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fQ {
		goto G
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fR
	if fR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[108])))
	aN = Fn11771(m, rf)
	a = m.M
	if aN == 0 {
		e = g
		f = 102
		goto b
	}
	fS = 0
	fT = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[78])))
	rh = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[109])))
	ri = m.Env.PyDict_SetItem(m, rg, rh, aN)
	a = m.M
	if !(fS <= ri) {
		b = 102
		c = aN
		d = fS
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fU {
		goto H
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fV
	if fV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	fW = 0
	bX = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[119])))
	rk = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[140])))
	rl = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[78])))
	rm = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[162])))
	W = Fn11770(m, bX+811184, rj, fW, rk, rl, rm)
	a = m.M
	if W == 0 {
		e = g
		f = 104
		goto b
	}
	rn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	fX = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[78])))
	rp = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[119])))
	rq = m.Env.PyDict_SetItem(m, ro, rp, W)
	a = m.M
	if !(0 <= rq) {
		b = 104
		c = W
		d = fW
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fY {
		goto I
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fZ
	if fZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	f0 = 0
	bY = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[123])))
	rs = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[140])))
	rt = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[78])))
	ru = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[163])))
	X = Fn11770(m, bY+811200, rr, f0, rs, rt, ru)
	a = m.M
	if X == 0 {
		e = g
		f = 108
		goto b
	}
	rv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	f1 = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[78])))
	rx = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[123])))
	ry = m.Env.PyDict_SetItem(m, rw, rx, X)
	a = m.M
	if !(0 <= ry) {
		b = 108
		c = X
		d = f0
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f2 {
		goto J
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f3
	if f3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
J:
	f4 = 0
	bZ = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[124])))
	rA = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[140])))
	rB = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[78])))
	rC = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[164])))
	Y = Fn11770(m, bZ+811216, rz, f4, rA, rB, rC)
	a = m.M
	if Y == 0 {
		e = g
		f = 112
		goto b
	}
	rD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	f5 = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[78])))
	rF = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[124])))
	rG = m.Env.PyDict_SetItem(m, rE, rF, Y)
	a = m.M
	if !(0 <= rG) {
		b = 112
		c = Y
		d = f4
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f6 {
		goto K
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f7
	if f7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	f8 = 0
	b0 = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[121])))
	rI = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[140])))
	rJ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[78])))
	rK = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[165])))
	Z = Fn11770(m, b0+811232, rH, f8, rI, rJ, rK)
	a = m.M
	if Z == 0 {
		e = g
		f = 116
		goto b
	}
	rL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	f9 = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[78])))
	rN = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[121])))
	rO = m.Env.PyDict_SetItem(m, rM, rN, Z)
	a = m.M
	if !(0 <= rO) {
		b = 116
		c = Z
		d = f8
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ga {
		goto L
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gb
	if gb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
L:
	gc = 0
	b1 = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[126])))
	rQ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[140])))
	rR = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[78])))
	rS = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[166])))
	aa = Fn11770(m, b1+811248, rP, gc, rQ, rR, rS)
	a = m.M
	if aa == 0 {
		e = g
		f = 120
		goto b
	}
	rT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	gd = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[78])))
	rV = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[126])))
	rW = m.Env.PyDict_SetItem(m, rU, rV, aa)
	a = m.M
	if !(0 <= rW) {
		b = 120
		c = aa
		d = gc
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ge {
		goto M
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gf
	if gf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
M:
	gg = 0
	b2 = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[128])))
	rY = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[140])))
	rZ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[78])))
	r0 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[167])))
	ab = Fn11770(m, b2+811264, rX, gg, rY, rZ, r0)
	a = m.M
	if ab == 0 {
		e = g
		f = 124
		goto b
	}
	r1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	gh = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[78])))
	r3 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[128])))
	r4 = m.Env.PyDict_SetItem(m, r2, r3, ab)
	a = m.M
	if !(0 <= r4) {
		b = 124
		c = ab
		d = gg
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gi {
		goto N
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gj
	if gj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	gk = 0
	b3 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[129])))
	r6 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[140])))
	r7 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[78])))
	r8 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[168])))
	ac = Fn11770(m, b3+811280, r5, gk, r6, r7, r8)
	a = m.M
	if ac == 0 {
		e = g
		f = 128
		goto b
	}
	r9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	gl = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[78])))
	sb = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[129])))
	sc = m.Env.PyDict_SetItem(m, sa, sb, ac)
	a = m.M
	if !(0 <= sc) {
		b = 128
		c = ac
		d = gk
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gm {
		goto O
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gn
	if gn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
O:
	gp = 0
	b4 = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[130])))
	se = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[140])))
	sf = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[78])))
	sg = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[169])))
	ad = Fn11770(m, b4+811296, sd, gp, se, sf, sg)
	a = m.M
	if ad == 0 {
		e = g
		f = 132
		goto b
	}
	sh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	gq = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[78])))
	sj = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[130])))
	sk = m.Env.PyDict_SetItem(m, si, sj, ad)
	a = m.M
	if !(0 <= sk) {
		b = 132
		c = ad
		d = gp
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gr {
		goto P
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gs
	if gs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
P:
	gt = 0
	b5 = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[131])))
	sm = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[140])))
	sn = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[78])))
	so = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[170])))
	ae = Fn11770(m, b5+811312, sl, gt, sm, sn, so)
	a = m.M
	if ae == 0 {
		e = g
		f = 136
		goto b
	}
	sp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	gu = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[78])))
	sr = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[131])))
	ss = m.Env.PyDict_SetItem(m, sq, sr, ae)
	a = m.M
	if !(0 <= ss) {
		b = 136
		c = ae
		d = gt
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gv {
		goto Q
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gw
	if gw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Q:
	gx = 0
	b6 = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[133])))
	su = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[140])))
	sv = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[78])))
	sw = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[171])))
	af = Fn11770(m, b6+811328, st, gx, su, sv, sw)
	a = m.M
	if af == 0 {
		e = g
		f = 140
		goto b
	}
	sx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	gy = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[78])))
	sz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[133])))
	sA = m.Env.PyDict_SetItem(m, sy, sz, af)
	a = m.M
	if !(0 <= sA) {
		b = 140
		c = af
		d = gx
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gz {
		goto R
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gA
	if gA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
R:
	gB = 0
	b7 = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[134])))
	sC = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[140])))
	sD = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[78])))
	sE = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[172])))
	ag = Fn11770(m, b7+811344, sB, gB, sC, sD, sE)
	a = m.M
	if ag == 0 {
		e = g
		f = 144
		goto b
	}
	sF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	gC = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[78])))
	sH = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[134])))
	sI = m.Env.PyDict_SetItem(m, sG, sH, ag)
	a = m.M
	if !(0 <= sI) {
		b = 144
		c = ag
		d = gB
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gD {
		goto S
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gE
	if gE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
S:
	gF = 0
	b8 = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[136])))
	sK = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[140])))
	sL = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[78])))
	sM = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[173])))
	ah = Fn11770(m, b8+811360, sJ, gF, sK, sL, sM)
	a = m.M
	if ah == 0 {
		e = g
		f = 148
		goto b
	}
	sN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	gG = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[78])))
	sP = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[136])))
	sQ = m.Env.PyDict_SetItem(m, sO, sP, ah)
	a = m.M
	if !(0 <= sQ) {
		b = 148
		c = ah
		d = gF
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gH {
		goto T
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gI
	if gI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
T:
	gJ = 0
	b9 = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[95])))
	sS = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[140])))
	sT = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[78])))
	sU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[174])))
	ai = Fn11770(m, b9+811376, sR, gJ, sS, sT, sU)
	a = m.M
	if ai == 0 {
		e = g
		f = 154
		goto b
	}
	sV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	gK = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[78])))
	sX = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[95])))
	sY = m.Env.PyDict_SetItem(m, sW, sX, ai)
	a = m.M
	if !(0 <= sY) {
		b = 154
		c = ai
		d = gJ
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gL {
		goto U
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gM
	if gM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
U:
	gN = 0
	ca = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[175])))
	s0 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[140])))
	s1 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[78])))
	s2 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[176])))
	aj = Fn11770(m, ca+811392, sZ, gN, s0, s1, s2)
	a = m.M
	if aj == 0 {
		e = g
		f = 161
		goto b
	}
	s3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	gO = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[78])))
	s5 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[175])))
	s6 = m.Env.PyDict_SetItem(m, s4, s5, aj)
	a = m.M
	if !(0 <= s6) {
		b = 161
		c = aj
		d = gN
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gP {
		goto V
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gQ
	if gQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	gR = 0
	cb = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[96])))
	s8 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[140])))
	s9 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[78])))
	ta = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[177])))
	ak = Fn11770(m, cb+811408, s7, gR, s8, s9, ta)
	a = m.M
	if ak == 0 {
		e = g
		f = 165
		goto b
	}
	tb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	gS = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[78])))
	td = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[96])))
	te = m.Env.PyDict_SetItem(m, tc, td, ak)
	a = m.M
	if !(0 <= te) {
		b = 165
		c = ak
		d = gR
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gT {
		goto W
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gU
	if gU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
W:
	gV = 0
	cc = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[97])))
	tg = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[140])))
	th = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[78])))
	ti = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[178])))
	al = Fn11770(m, cc+811424, tf, gV, tg, th, ti)
	a = m.M
	if al == 0 {
		e = g
		f = 173
		goto b
	}
	tj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	gW = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[78])))
	tl = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[97])))
	tm = m.Env.PyDict_SetItem(m, tk, tl, al)
	a = m.M
	if !(0 <= tm) {
		b = 173
		c = al
		d = gV
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gX {
		goto X
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gY
	if gY != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	gZ = 0
	cd = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[101])))
	to = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[140])))
	tp = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[78])))
	tq = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[179])))
	am = Fn11770(m, cd+811440, tn, gZ, to, tp, tq)
	a = m.M
	if am == 0 {
		e = g
		f = 177
		goto b
	}
	tr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	g0 = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[78])))
	tt = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[101])))
	tu = m.Env.PyDict_SetItem(m, ts, tt, am)
	a = m.M
	if !(0 <= tu) {
		b = 177
		c = am
		d = gZ
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g1 {
		goto Y
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g2
	if g2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Y:
	g3 = 0
	ce = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[180])))
	tw = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[140])))
	tx = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[78])))
	ty = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[181])))
	an = Fn11770(m, ce+811456, tv, g3, tw, tx, ty)
	a = m.M
	if an == 0 {
		e = g
		f = 181
		goto b
	}
	tz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	g4 = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[78])))
	tB = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[180])))
	tC = m.Env.PyDict_SetItem(m, tA, tB, an)
	a = m.M
	if !(0 <= tC) {
		b = 181
		c = an
		d = g3
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g5 {
		goto Z
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g6
	if g6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Z:
	g7 = 0
	cf = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[132])))
	tE = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[140])))
	tF = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[78])))
	tG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[182])))
	ao = Fn11770(m, cf+811472, tD, g7, tE, tF, tG)
	a = m.M
	if ao == 0 {
		e = g
		f = 189
		goto b
	}
	tH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	g8 = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[78])))
	tJ = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[132])))
	tK = m.Env.PyDict_SetItem(m, tI, tJ, ao)
	a = m.M
	if !(0 <= tK) {
		b = 189
		c = ao
		d = g7
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g9 {
		goto aa
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ha
	if ha != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	cg = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[118])))
	tM = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[140])))
	tN = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[78])))
	tO = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[183])))
	p = Fn11770(m, cg+811488, tL, 0, tM, tN, tO)
	a = m.M
	if p == 0 {
		e = g
		f = 193
		goto b
	}
	tP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	tQ = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = dk
	hb = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < hb {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = hb + 1
b5:
	hc = 0
	hd = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[78])))
	tS = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[118])))
	tT = m.Env.PyDict_SetItem(m, tR, tS, p)
	a = m.M
	if !(hc <= tT) {
		b = 193
		c = p
		d = hc
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < he {
		goto ab
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hf
	if hf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	hg = 0
	ch = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[94])))
	tV = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[140])))
	tW = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[78])))
	tX = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[185])))
	ap = Fn11770(m, ch+811504, tU, hg, tV, tW, tX)
	a = m.M
	if ap == 0 {
		e = g
		f = 234
		goto b
	}
	tY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	hh = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[78])))
	t0 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[94])))
	t1 = m.Env.PyDict_SetItem(m, tZ, t0, ap)
	a = m.M
	if !(0 <= t1) {
		b = 234
		c = ap
		d = hg
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hi {
		goto ac
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hj
	if hj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ac:
	dl = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[93])))
	t3 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[140])))
	t4 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[186])))
	j = Fn11772(m, t2, t3, t4)
	a = m.M
	if j == 0 {
		e = g
		f = 240
		goto b
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t6 = m.G9
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[187])))
	hm = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[188])))
	if t5 != t6 {
		goto b6
	}
	t7 = m.Env.PyDict_SetItem(m, j, hm, hl)
	a = m.M
	hn = t7
b7:
	ho = 0
	if ho <= hn {
		goto b8
	}
	b = 248
	c = j
	d = ho
	goto a
b6:
	t8 = m.Env.PyObject_SetItem(m, j, hm, hl)
	a = m.M
	hn = t8
	goto b7
b8:
	dm = 0
	hp = 250
	ci = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[189])))
	ua = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[140])))
	ub = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[78])))
	uc = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[190])))
	q = Fn11770(m, ci+811520, t9, dm, ua, ub, uc)
	a = m.M
	if q == dm {
		b = hp
		c = j
		d = dm
		goto a
	}
	ud = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	ue = *(*int32)(unsafe.Add(a, uint32(j)+4))
	uf = m.G9
	ug = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[191])))
	if ue != uf {
		goto b9
	}
	uh = m.Env.PyDict_SetItem(m, j, hq, q)
	a = m.M
	hr = uh
ca:
	if 0 <= hr {
		goto cb
	}
	b = hp
	c = j
	d = q
	goto a
b9:
	ui = m.Env.PyObject_SetItem(m, j, hq, q)
	a = m.M
	hr = ui
	goto ca
cb:
	hs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hs {
		goto ad
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ht
	if ht != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	dn = 0
	hu = 268
	cj = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[192])))
	uk = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[140])))
	ul = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[78])))
	um = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[193])))
	r = Fn11770(m, cj+811536, uj, dn, uk, ul, um)
	a = m.M
	if r == dn {
		b = hu
		c = j
		d = dn
		goto a
	}
	un = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	uo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	up = m.G9
	uq = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[194])))
	if uo != up {
		goto cc
	}
	ur = m.Env.PyDict_SetItem(m, j, hv, r)
	a = m.M
	hw = ur
cd:
	if 0 <= hw {
		goto ce
	}
	b = hu
	c = j
	d = r
	goto a
cc:
	us = m.Env.PyObject_SetItem(m, j, hv, r)
	a = m.M
	hw = us
	goto cd
ce:
	hx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hx {
		goto ae
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hy
	if hy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	do = 0
	hz = 271
	ck = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[195])))
	uu = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[140])))
	uv = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[78])))
	uw = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[196])))
	s = Fn11770(m, ck+811552, ut, do, uu, uv, uw)
	a = m.M
	if s == do {
		b = hz
		c = j
		d = do
		goto a
	}
	ux = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	uy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	uz = m.G9
	uA = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[197])))
	if uy != uz {
		goto cf
	}
	uB = m.Env.PyDict_SetItem(m, j, hA, s)
	a = m.M
	hB = uB
cg:
	if 0 <= hB {
		goto ch
	}
	b = hz
	c = j
	d = s
	goto a
cf:
	uC = m.Env.PyObject_SetItem(m, j, hA, s)
	a = m.M
	hB = uC
	goto cg
ch:
	hC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hC {
		goto af
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hD
	if hD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
af:
	dp = 0
	hE = 276
	cl = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[198])))
	uE = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[140])))
	uF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[78])))
	uG = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[199])))
	t = Fn11770(m, cl+811568, uD, dp, uE, uF, uG)
	a = m.M
	if t == dp {
		b = hE
		c = j
		d = dp
		goto a
	}
	uH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	uI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	uJ = m.G9
	uK = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[200])))
	if uI != uJ {
		goto ci
	}
	uL = m.Env.PyDict_SetItem(m, j, hF, t)
	a = m.M
	hG = uL
cj:
	if 0 <= hG {
		goto ck
	}
	b = hE
	c = j
	d = t
	goto a
ci:
	uM = m.Env.PyObject_SetItem(m, j, hF, t)
	a = m.M
	hG = uM
	goto cj
ck:
	hH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hH {
		goto ag
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hI
	if hI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ag:
	hJ = 240
	hK = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[93])))
	uO = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[81])))
	aq = Fn11773(m, uN, uO, j)
	a = m.M
	if aq == 0 {
		b = hJ
		c = j
		d = 0
		goto a
	}
	uP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	hL = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[78])))
	uR = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[93])))
	uS = m.Env.PyDict_SetItem(m, uQ, uR, aq)
	a = m.M
	if uS < 0 {
		b = hJ
		c = j
		d = aq
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hM {
		goto ah
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hN
	if hN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ah:
	hO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hO {
		goto ai
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hP
	if hP != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	dq = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[114])))
	uU = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[140])))
	uV = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[201])))
	k = Fn11772(m, uT, uU, uV)
	a = m.M
	if k == 0 {
		e = g
		f = 279
		goto b
	}
	uW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	uX = m.G9
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[202])))
	hS = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[188])))
	if uW != uX {
		goto cl
	}
	uY = m.Env.PyDict_SetItem(m, k, hS, hR)
	a = m.M
	hT = uY
cm:
	hU = 0
	if hU <= hT {
		goto cn
	}
	b = 285
	c = k
	d = hU
	goto a
cl:
	uZ = m.Env.PyObject_SetItem(m, k, hS, hR)
	a = m.M
	hT = uZ
	goto cm
cn:
	dr = 0
	hV = 287
	cm = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[203])))
	u1 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[140])))
	u2 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[78])))
	u3 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[204])))
	u = Fn11770(m, cm+811584, u0, dr, u1, u2, u3)
	a = m.M
	if u == dr {
		b = hV
		c = k
		d = dr
		goto a
	}
	u4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	u5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	u6 = m.G9
	u7 = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[191])))
	if u5 != u6 {
		goto co
	}
	u8 = m.Env.PyDict_SetItem(m, k, hW, u)
	a = m.M
	hX = u8
cp:
	if 0 <= hX {
		goto cq
	}
	b = hV
	c = k
	d = u
	goto a
co:
	u9 = m.Env.PyObject_SetItem(m, k, hW, u)
	a = m.M
	hX = u9
	goto cp
cq:
	hY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hY {
		goto aj
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hZ
	if hZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aj:
	ds = 0
	h0 = 299
	cn = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[205])))
	vb = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[140])))
	vc = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[78])))
	vd = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[206])))
	v = Fn11770(m, cn+811600, va, ds, vb, vc, vd)
	a = m.M
	if v == ds {
		b = h0
		c = k
		d = ds
		goto a
	}
	ve = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	vf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vg = m.G9
	vh = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[194])))
	if vf != vg {
		goto cr
	}
	vi = m.Env.PyDict_SetItem(m, k, h1, v)
	a = m.M
	h2 = vi
cs:
	if 0 <= h2 {
		goto ct
	}
	b = h0
	c = k
	d = v
	goto a
cr:
	vj = m.Env.PyObject_SetItem(m, k, h1, v)
	a = m.M
	h2 = vj
	goto cs
ct:
	h3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h3 {
		goto ak
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h4
	if h4 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	dt = 0
	h5 = 302
	co = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[207])))
	vl = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[140])))
	vm = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[78])))
	vn = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[208])))
	w = Fn11770(m, co+811616, vk, dt, vl, vm, vn)
	a = m.M
	if w == dt {
		b = h5
		c = k
		d = dt
		goto a
	}
	vo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	vp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vq = m.G9
	vr = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[197])))
	if vp != vq {
		goto cu
	}
	vs = m.Env.PyDict_SetItem(m, k, h6, w)
	a = m.M
	h7 = vs
cv:
	if 0 <= h7 {
		goto cw
	}
	b = h5
	c = k
	d = w
	goto a
cu:
	vt = m.Env.PyObject_SetItem(m, k, h6, w)
	a = m.M
	h7 = vt
	goto cv
cw:
	h8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < h8 {
		goto al
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = h9
	if h9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	du = 0
	ia = 307
	cp = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[209])))
	vv = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[140])))
	vw = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[78])))
	vx = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[210])))
	x = Fn11770(m, cp+811632, vu, du, vv, vw, vx)
	a = m.M
	if x == du {
		b = ia
		c = k
		d = du
		goto a
	}
	vy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	vz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vA = m.G9
	vB = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[200])))
	if vz != vA {
		goto cx
	}
	vC = m.Env.PyDict_SetItem(m, k, ib, x)
	a = m.M
	ic = vC
cy:
	if 0 <= ic {
		goto cz
	}
	b = ia
	c = k
	d = x
	goto a
cx:
	vD = m.Env.PyObject_SetItem(m, k, ib, x)
	a = m.M
	ic = vD
	goto cy
cz:
	id = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < id {
		goto am
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ie
	if ie != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	ig = 279
	ih = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[114])))
	vF = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[81])))
	ar = Fn11773(m, vE, vF, k)
	a = m.M
	if ar == 0 {
		b = ig
		c = k
		d = 0
		goto a
	}
	vG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	ii = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[78])))
	vI = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[114])))
	vJ = m.Env.PyDict_SetItem(m, vH, vI, ar)
	a = m.M
	if vJ < 0 {
		b = ig
		c = k
		d = ar
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ij {
		goto an
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ik
	if ik != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
an:
	il = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < il {
		goto ao
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = im
	if im != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ao:
	dv = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[122])))
	vL = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[140])))
	vM = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[211])))
	l = Fn11772(m, vK, vL, vM)
	a = m.M
	if l == 0 {
		e = g
		f = 310
		goto b
	}
	vN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vO = m.G9
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[212])))
	ip = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[188])))
	if vN != vO {
		goto cA
	}
	vP = m.Env.PyDict_SetItem(m, l, ip, io)
	a = m.M
	iq = vP
cB:
	ir = 0
	if ir <= iq {
		goto cC
	}
	b = 317
	c = l
	d = ir
	goto a
cA:
	vQ = m.Env.PyObject_SetItem(m, l, ip, io)
	a = m.M
	iq = vQ
	goto cB
cC:
	dw = 0
	is = 319
	cq = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[213])))
	vS = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[140])))
	vT = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[78])))
	vU = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[214])))
	y = Fn11770(m, cq+811648, vR, dw, vS, vT, vU)
	a = m.M
	if y == dw {
		b = is
		c = l
		d = dw
		goto a
	}
	vV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	vW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vX = m.G9
	vY = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[191])))
	if vW != vX {
		goto cD
	}
	vZ = m.Env.PyDict_SetItem(m, l, it, y)
	a = m.M
	iu = vZ
cE:
	if 0 <= iu {
		goto cF
	}
	b = is
	c = l
	d = y
	goto a
cD:
	v0 = m.Env.PyObject_SetItem(m, l, it, y)
	a = m.M
	iu = v0
	goto cE
cF:
	iv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iv {
		goto ap
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iw
	if iw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	dx = 0
	ix = 326
	cr = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[215])))
	v2 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[140])))
	v3 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[78])))
	v4 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[216])))
	z = Fn11770(m, cr+811664, v1, dx, v2, v3, v4)
	a = m.M
	if z == dx {
		b = ix
		c = l
		d = dx
		goto a
	}
	v5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	v6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	v7 = m.G9
	v8 = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[194])))
	if v6 != v7 {
		goto cG
	}
	v9 = m.Env.PyDict_SetItem(m, l, iy, z)
	a = m.M
	iz = v9
cH:
	if 0 <= iz {
		goto cI
	}
	b = ix
	c = l
	d = z
	goto a
cG:
	wa = m.Env.PyObject_SetItem(m, l, iy, z)
	a = m.M
	iz = wa
	goto cH
cI:
	iA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iA {
		goto aq
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iB
	if iB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	dy = 0
	iC = 329
	cs = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[217])))
	wc = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[140])))
	wd = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[78])))
	we = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[218])))
	A = Fn11770(m, cs+811680, wb, dy, wc, wd, we)
	a = m.M
	if A == dy {
		b = iC
		c = l
		d = dy
		goto a
	}
	wf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	wg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	wh = m.G9
	wi = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[197])))
	if wg != wh {
		goto cJ
	}
	wj = m.Env.PyDict_SetItem(m, l, iD, A)
	a = m.M
	iE = wj
cK:
	if 0 <= iE {
		goto cL
	}
	b = iC
	c = l
	d = A
	goto a
cJ:
	wk = m.Env.PyObject_SetItem(m, l, iD, A)
	a = m.M
	iE = wk
	goto cK
cL:
	iF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iF {
		goto ar
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iG
	if iG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	dz = 0
	iH = 337
	ct = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[219])))
	wm = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[140])))
	wn = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[78])))
	wo = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[220])))
	B = Fn11770(m, ct+811696, wl, dz, wm, wn, wo)
	a = m.M
	if B == dz {
		b = iH
		c = l
		d = dz
		goto a
	}
	wp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	wq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	wr = m.G9
	ws = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[200])))
	if wq != wr {
		goto cM
	}
	wt = m.Env.PyDict_SetItem(m, l, iI, B)
	a = m.M
	iJ = wt
cN:
	if 0 <= iJ {
		goto cO
	}
	b = iH
	c = l
	d = B
	goto a
cM:
	wu = m.Env.PyObject_SetItem(m, l, iI, B)
	a = m.M
	iJ = wu
	goto cN
cO:
	iK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iK {
		goto as
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iL
	if iL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
as:
	iM = 310
	iN = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[122])))
	ww = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[81])))
	as = Fn11773(m, wv, ww, l)
	a = m.M
	if as == 0 {
		b = iM
		c = l
		d = 0
		goto a
	}
	wx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	iO = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[78])))
	wz = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[122])))
	wA = m.Env.PyDict_SetItem(m, wy, wz, as)
	a = m.M
	if wA < 0 {
		b = iM
		c = l
		d = as
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iP {
		goto at
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iQ
	if iQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
at:
	iR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iR {
		goto au
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iS
	if iS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
au:
	iT = 0
	cu = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[103])))
	wC = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[140])))
	wD = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[78])))
	wE = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[221])))
	at = Fn11770(m, cu+811712, wB, iT, wC, wD, wE)
	a = m.M
	if at == 0 {
		e = g
		f = 347
		goto b
	}
	wF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	iU = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[78])))
	wH = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[103])))
	wI = m.Env.PyDict_SetItem(m, wG, wH, at)
	a = m.M
	if !(0 <= wI) {
		b = 347
		c = at
		d = iT
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iV {
		goto av
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iW
	if iW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
av:
	iX = 0
	cv = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[222])))
	wK = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[140])))
	wL = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[78])))
	wM = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[223])))
	au = Fn11770(m, cv+811728, wJ, iX, wK, wL, wM)
	a = m.M
	if au == 0 {
		e = g
		f = 352
		goto b
	}
	wN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	iY = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[78])))
	wP = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[222])))
	wQ = m.Env.PyDict_SetItem(m, wO, wP, au)
	a = m.M
	if !(0 <= wQ) {
		b = 352
		c = au
		d = iX
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iZ {
		goto aw
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i0
	if i0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aw:
	i1 = 0
	cw = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[104])))
	wS = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[140])))
	wT = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[78])))
	wU = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[224])))
	av = Fn11770(m, cw+811744, wR, i1, wS, wT, wU)
	a = m.M
	if av == 0 {
		e = g
		f = 357
		goto b
	}
	wV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	i2 = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[78])))
	wX = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[104])))
	wY = m.Env.PyDict_SetItem(m, wW, wX, av)
	a = m.M
	if !(0 <= wY) {
		b = 357
		c = av
		d = i1
		goto a
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < i3 {
		goto ax
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = i4
	if i4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ax:
	i5 = 0
	cx = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[225])))
	w0 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[140])))
	w1 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[78])))
	w2 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[226])))
	aw = Fn11770(m, cx+811760, wZ, i5, w0, w1, w2)
	a = m.M
	if aw == 0 {
		e = g
		f = 365
		goto b
	}
	w3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	i6 = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[78])))
	w5 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[225])))
	w6 = m.Env.PyDict_SetItem(m, w4, w5, aw)
	a = m.M
	if !(0 <= w6) {
		b = 365
		c = aw
		d = i5
		goto a
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < i7 {
		goto ay
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = i8
	if i8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ay:
	i9 = 0
	cy = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[105])))
	w8 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[140])))
	w9 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[78])))
	xa = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[227])))
	ax = Fn11770(m, cy+811776, w7, i9, w8, w9, xa)
	a = m.M
	if ax == 0 {
		e = g
		f = 370
		goto b
	}
	xb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	ja = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[78])))
	xd = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[105])))
	xe = m.Env.PyDict_SetItem(m, xc, xd, ax)
	a = m.M
	if !(0 <= xe) {
		b = 370
		c = ax
		d = i9
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jb {
		goto az
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jc
	if jc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
az:
	jd = 0
	cz = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[106])))
	xg = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[140])))
	xh = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[78])))
	xi = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[228])))
	ay = Fn11770(m, cz+811792, xf, jd, xg, xh, xi)
	a = m.M
	if ay == 0 {
		e = g
		f = 375
		goto b
	}
	xj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	je = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[78])))
	xl = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[106])))
	xm = m.Env.PyDict_SetItem(m, xk, xl, ay)
	a = m.M
	if !(0 <= xm) {
		b = 375
		c = ay
		d = jd
		goto a
	}
	jf = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jf {
		goto aA
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jg
	if jg != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aA:
	jh = 0
	cA = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[229])))
	xo = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[140])))
	xp = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[78])))
	xq = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[230])))
	az = Fn11770(m, cA+811808, xn, jh, xo, xp, xq)
	a = m.M
	if az == 0 {
		e = g
		f = 380
		goto b
	}
	xr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	ji = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[78])))
	xt = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[229])))
	xu = m.Env.PyDict_SetItem(m, xs, xt, az)
	a = m.M
	if !(0 <= xu) {
		b = 380
		c = az
		d = jh
		goto a
	}
	jj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jj {
		goto aB
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jk
	if jk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aB:
	jl = 0
	cB = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[231])))
	xw = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[140])))
	xx = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[78])))
	xy = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[232])))
	aA = Fn11770(m, cB+811824, xv, jl, xw, xx, xy)
	a = m.M
	if aA == 0 {
		e = g
		f = 385
		goto b
	}
	xz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	jm = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[78])))
	xB = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[231])))
	xC = m.Env.PyDict_SetItem(m, xA, xB, aA)
	a = m.M
	if !(0 <= xC) {
		b = 385
		c = aA
		d = jl
		goto a
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jn {
		goto aC
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jo
	if jo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aC:
	jp = 0
	cC = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[110])))
	xE = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[140])))
	xF = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[78])))
	xG = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[233])))
	aB = Fn11770(m, cC+811840, xD, jp, xE, xF, xG)
	a = m.M
	if aB == 0 {
		e = g
		f = 390
		goto b
	}
	xH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	jq = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[78])))
	xJ = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[110])))
	xK = m.Env.PyDict_SetItem(m, xI, xJ, aB)
	a = m.M
	if !(0 <= xK) {
		b = 390
		c = aB
		d = jp
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jr {
		goto aD
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = js
	if js != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aD:
	jt = 0
	cD = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[234])))
	xM = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[140])))
	xN = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[78])))
	xO = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[235])))
	aC = Fn11770(m, cD+811856, xL, jt, xM, xN, xO)
	a = m.M
	if aC == 0 {
		e = g
		f = 395
		goto b
	}
	xP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	ju = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[78])))
	xR = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[234])))
	xS = m.Env.PyDict_SetItem(m, xQ, xR, aC)
	a = m.M
	if !(0 <= xS) {
		b = 395
		c = aC
		d = jt
		goto a
	}
	jv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jv {
		goto aE
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jw
	if jw != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aE:
	jx = 0
	cE = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[111])))
	xU = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[140])))
	xV = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[78])))
	xW = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[236])))
	aD = Fn11770(m, cE+811872, xT, jx, xU, xV, xW)
	a = m.M
	if aD == 0 {
		e = g
		f = 400
		goto b
	}
	xX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	jy = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[78])))
	xZ = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[111])))
	x0 = m.Env.PyDict_SetItem(m, xY, xZ, aD)
	a = m.M
	if !(0 <= x0) {
		b = 400
		c = aD
		d = jx
		goto a
	}
	jz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jz {
		goto aF
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jA
	if jA != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aF:
	jB = 0
	cF = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[237])))
	x2 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[140])))
	x3 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[78])))
	x4 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[238])))
	aE = Fn11770(m, cF+811888, x1, jB, x2, x3, x4)
	a = m.M
	if aE == 0 {
		e = g
		f = 405
		goto b
	}
	x5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	jC = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[78])))
	x7 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[237])))
	x8 = m.Env.PyDict_SetItem(m, x6, x7, aE)
	a = m.M
	if !(0 <= x8) {
		b = 405
		c = aE
		d = jB
		goto a
	}
	jD = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jD {
		goto aG
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jE
	if jE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aG:
	jF = 0
	cG = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[115])))
	ya = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[140])))
	yb = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[78])))
	yc = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[239])))
	aF = Fn11770(m, cG+811904, x9, jF, ya, yb, yc)
	a = m.M
	if aF == 0 {
		e = g
		f = 410
		goto b
	}
	yd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	jG = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[78])))
	yf = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[115])))
	yg = m.Env.PyDict_SetItem(m, ye, yf, aF)
	a = m.M
	if !(0 <= yg) {
		b = 410
		c = aF
		d = jF
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jH {
		goto aH
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jI
	if jI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aH:
	jJ = 0
	cH = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[116])))
	yi = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[140])))
	yj = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[78])))
	yk = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[240])))
	aG = Fn11770(m, cH+811920, yh, jJ, yi, yj, yk)
	a = m.M
	if aG == 0 {
		e = g
		f = 415
		goto b
	}
	yl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	jK = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[78])))
	yn = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[116])))
	yo = m.Env.PyDict_SetItem(m, ym, yn, aG)
	a = m.M
	if !(0 <= yo) {
		b = 415
		c = aG
		d = jJ
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jL {
		goto aI
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jM
	if jM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aI:
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11774(m, aO, h+284, h+280, h+276)
	a = m.M
	jN = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = yp
	yq = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[242])))
	aP = Fn11768(m, yq, h+48)
	a = m.M
	if aP == 0 {
		goto aJ
	}
	yr = Fn11775(m, aP)
	a = m.M
	if yr < 0 {
		goto aJ
	}
	jO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jO {
		goto aK
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jP
	if jP != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aK:
	jQ = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = ys
	dA = 426
	dB = 0
	yt = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[242])))
	aH = Fn11768(m, yt, h+48)
	a = m.M
	if aH == dB {
		jW = dA
		jX = dB
		goto aL
	}
	yu = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[243])))
	aQ = Fn11769(m, aH, jR)
	a = m.M
	if aQ == 0 {
		cT = dA
		cU = aH
		cV = dB
		goto aM
	}
	yv = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[78])))
	yx = m.Env.PyDict_SetItem(m, yw, jR, aQ)
	a = m.M
	if 0 <= yx {
		goto cP
	}
	cT = dA
	cU = aH
	cV = aQ
aM:
	yE = *(*int32)(unsafe.Add(a, uint32(h)+284))
	yF = *(*int32)(unsafe.Add(a, uint32(h)+280))
	yG = *(*int32)(unsafe.Add(a, uint32(h)+276))
	Fn11777(m, aO, yE, yF, yG)
	a = m.M
	if cU == 0 {
		aI = cT
		aJ = cV
		goto e
	}
	b = cT
	c = cU
	d = cV
	goto a
aN:
	yK = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[120])))
	aR = Fn11771(m, yL)
	a = m.M
	if aR != 0 {
		goto cQ
	}
	e = g
	f = 430
	goto b
cR:
	cW = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+88)) = jY
	if cW == jY {
		goto f
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < jZ {
		goto f
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = j0
	if j0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
f:
	yH = *(*int32)(unsafe.Add(a, uint32(h)+284))
	yI = *(*int32)(unsafe.Add(a, uint32(h)+280))
	yJ = *(*int32)(unsafe.Add(a, uint32(h)+276))
	Fn11777(m, aO, yH, yI, yJ)
	a = m.M
	goto aN
aL:
	cT = jW
	cU = 0
	cV = jX
	goto aM
aJ:
	Fn11753(m, aP)
	a = m.M
	yB = m.G3
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	yD = Fn11776(m, aO, yC)
	a = m.M
	if yD != 0 {
		goto cR
	}
	jW = 422
	jX = 0
	goto aL
cP:
	jS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jS {
		goto aO
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jT
	if jT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aO:
	jU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jU {
		goto aP
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jV
	if jV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aP:
	yy = *(*int32)(unsafe.Add(a, uint32(h)+284))
	Fn11753(m, yy)
	a = m.M
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(h)+284)) = dC
	yz = *(*int32)(unsafe.Add(a, uint32(h)+280))
	Fn11753(m, yz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+280)) = dC
	yA = *(*int32)(unsafe.Add(a, uint32(h)+276))
	Fn11753(m, yA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+276)) = dC
	goto aN
cQ:
	j1 = 0
	j2 = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[78])))
	yN = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[244])))
	yO = m.Env.PyDict_SetItem(m, yM, yN, aR)
	a = m.M
	if !(j1 <= yO) {
		b = 430
		c = aR
		d = j1
		goto a
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < j3 {
		goto aQ
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = j4
	if j4 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aQ:
	yP = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[117])))
	aS = Fn11771(m, yQ)
	a = m.M
	if aS == 0 {
		e = g
		f = 431
		goto b
	}
	j5 = 0
	j6 = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[78])))
	yS = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[245])))
	yT = m.Env.PyDict_SetItem(m, yR, yS, aS)
	a = m.M
	if !(j5 <= yT) {
		b = 431
		c = aS
		d = j5
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < j7 {
		goto aR
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = j8
	if j8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aR:
	yU = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[98])))
	aT = Fn11771(m, yV)
	a = m.M
	if aT == 0 {
		e = g
		f = 432
		goto b
	}
	j9 = 0
	ka = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[78])))
	yX = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[246])))
	yY = m.Env.PyDict_SetItem(m, yW, yX, aT)
	a = m.M
	if !(j9 <= yY) {
		b = 432
		c = aT
		d = j9
		goto a
	}
	kb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kb {
		goto aS
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kc
	if kc != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aS:
	yZ = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[125])))
	aU = Fn11771(m, y0)
	a = m.M
	if aU == 0 {
		e = g
		f = 433
		goto b
	}
	kd = 0
	ke = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[78])))
	y2 = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[247])))
	y3 = m.Env.PyDict_SetItem(m, y1, y2, aU)
	a = m.M
	if !(kd <= y3) {
		b = 433
		c = aU
		d = kd
		goto a
	}
	kf = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kf {
		goto aT
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kg
	if kg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aT:
	y4 = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[100])))
	aV = Fn11771(m, y5)
	a = m.M
	if aV == 0 {
		e = g
		f = 434
		goto b
	}
	kh = 0
	ki = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[78])))
	y7 = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[248])))
	y8 = m.Env.PyDict_SetItem(m, y6, y7, aV)
	a = m.M
	if !(kh <= y8) {
		b = 434
		c = aV
		d = kh
		goto a
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kj {
		goto aU
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kk
	if kk != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aU:
	y9 = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[102])))
	aW = Fn11771(m, za)
	a = m.M
	if aW == 0 {
		e = g
		f = 435
		goto b
	}
	kl = 0
	km = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[78])))
	zc = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[249])))
	zd = m.Env.PyDict_SetItem(m, zb, zc, aW)
	a = m.M
	if !(kl <= zd) {
		b = 435
		c = aW
		d = kl
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kn {
		goto aV
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ko
	if ko != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aV:
	ze = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[127])))
	aX = Fn11771(m, zf)
	a = m.M
	if aX == 0 {
		e = g
		f = 436
		goto b
	}
	kp = 0
	kq = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[78])))
	zh = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[250])))
	zi = m.Env.PyDict_SetItem(m, zg, zh, aX)
	a = m.M
	if !(kp <= zi) {
		b = 436
		c = aX
		d = kp
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kr {
		goto aW
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ks
	if ks != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aW:
	zj = m.G1
	zk = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[91])))
	aY = Fn11771(m, zk)
	a = m.M
	if aY == 0 {
		e = g
		f = 437
		goto b
	}
	kt = 0
	ku = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[78])))
	zm = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[251])))
	zn = m.Env.PyDict_SetItem(m, zl, zm, aY)
	a = m.M
	if !(kt <= zn) {
		b = 437
		c = aY
		d = kt
		goto a
	}
	kv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < kv {
		goto aX
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = kw
	if kw != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aX:
	zo = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[92])))
	aZ = Fn11771(m, zp)
	a = m.M
	if aZ == 0 {
		e = g
		f = 438
		goto b
	}
	kx = 0
	ky = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[78])))
	zr = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[252])))
	zs = m.Env.PyDict_SetItem(m, zq, zr, aZ)
	a = m.M
	if !(kx <= zs) {
		b = 438
		c = aZ
		d = kx
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kz {
		goto aY
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kA
	if kA != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aY:
	zt = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[157])))
	a0 = Fn11771(m, zu)
	a = m.M
	if a0 == 0 {
		e = g
		f = 439
		goto b
	}
	kB = 0
	kC = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[78])))
	zw = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[253])))
	zx = m.Env.PyDict_SetItem(m, zv, zw, a0)
	a = m.M
	if !(kB <= zx) {
		b = 439
		c = a0
		d = kB
		goto a
	}
	kD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kD {
		goto aZ
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kE
	if kE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aZ:
	zy = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[94])))
	a1 = Fn11771(m, zz)
	a = m.M
	if a1 == 0 {
		e = g
		f = 440
		goto b
	}
	kF = 0
	kG = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[78])))
	zB = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[194])))
	zC = m.Env.PyDict_SetItem(m, zA, zB, a1)
	a = m.M
	if !(kF <= zC) {
		b = 440
		c = a1
		d = kF
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kH {
		goto a0
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kI
	if kI != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a0:
	zD = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[99])))
	a2 = Fn11771(m, zE)
	a = m.M
	if a2 == 0 {
		e = g
		f = 441
		goto b
	}
	kJ = 0
	kK = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[78])))
	zG = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[254])))
	zH = m.Env.PyDict_SetItem(m, zF, zG, a2)
	a = m.M
	if !(kJ <= zH) {
		b = 441
		c = a2
		d = kJ
		goto a
	}
	kL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kL {
		goto a1
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kM
	if kM != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a1:
	zI = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[107])))
	a3 = Fn11771(m, zJ)
	a = m.M
	if a3 == 0 {
		e = g
		f = 442
		goto b
	}
	kN = 0
	kO = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[78])))
	zL = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[255])))
	zM = m.Env.PyDict_SetItem(m, zK, zL, a3)
	a = m.M
	if !(kN <= zM) {
		b = 442
		c = a3
		d = kN
		goto a
	}
	kP = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kP {
		goto a2
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kQ
	if kQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a2:
	zN = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[108])))
	a4 = Fn11771(m, zO)
	a = m.M
	if a4 == 0 {
		e = g
		f = 443
		goto b
	}
	kR = 0
	kS = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[78])))
	zQ = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[256])))
	zR = m.Env.PyDict_SetItem(m, zP, zQ, a4)
	a = m.M
	if !(kR <= zR) {
		b = 443
		c = a4
		d = kR
		goto a
	}
	kT = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kT {
		goto a3
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kU
	if kU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a3:
	zS = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[109])))
	a5 = Fn11771(m, zT)
	a = m.M
	if a5 == 0 {
		e = g
		f = 444
		goto b
	}
	kV = 0
	kW = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[78])))
	zV = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[257])))
	zW = m.Env.PyDict_SetItem(m, zU, zV, a5)
	a = m.M
	if !(kV <= zW) {
		b = 444
		c = a5
		d = kV
		goto a
	}
	kX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kX {
		goto a4
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kY
	if kY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a4:
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[119])))
	a6 = Fn11771(m, zY)
	a = m.M
	if a6 == 0 {
		e = g
		f = 445
		goto b
	}
	kZ = 0
	k0 = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[78])))
	z0 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[258])))
	z1 = m.Env.PyDict_SetItem(m, zZ, z0, a6)
	a = m.M
	if !(kZ <= z1) {
		b = 445
		c = a6
		d = kZ
		goto a
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < k1 {
		goto a5
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = k2
	if k2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a5:
	z2 = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[123])))
	a7 = Fn11771(m, z3)
	a = m.M
	if a7 == 0 {
		e = g
		f = 446
		goto b
	}
	k3 = 0
	k4 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[78])))
	z5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[259])))
	z6 = m.Env.PyDict_SetItem(m, z4, z5, a7)
	a = m.M
	if !(k3 <= z6) {
		b = 446
		c = a7
		d = k3
		goto a
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < k5 {
		goto a6
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = k6
	if k6 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a6:
	z7 = m.G1
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[124])))
	a8 = Fn11771(m, z8)
	a = m.M
	if a8 == 0 {
		e = g
		f = 447
		goto b
	}
	k7 = 0
	k8 = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[78])))
	Aa = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[260])))
	Ab = m.Env.PyDict_SetItem(m, z9, Aa, a8)
	a = m.M
	if !(k7 <= Ab) {
		b = 447
		c = a8
		d = k7
		goto a
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < k9 {
		goto a7
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = la
	if la != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a7:
	Ac = m.G1
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[121])))
	a9 = Fn11771(m, Ad)
	a = m.M
	if a9 == 0 {
		e = g
		f = 448
		goto b
	}
	lb = 0
	lc = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[78])))
	Af = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[261])))
	Ag = m.Env.PyDict_SetItem(m, Ae, Af, a9)
	a = m.M
	if !(lb <= Ag) {
		b = 448
		c = a9
		d = lb
		goto a
	}
	ld = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ld {
		goto a8
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = le
	if le != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a8:
	Ah = m.G1
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[126])))
	ba = Fn11771(m, Ai)
	a = m.M
	if ba == 0 {
		e = g
		f = 449
		goto b
	}
	lf = 0
	lg = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[78])))
	Ak = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[262])))
	Al = m.Env.PyDict_SetItem(m, Aj, Ak, ba)
	a = m.M
	if !(lf <= Al) {
		b = 449
		c = ba
		d = lf
		goto a
	}
	lh = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lh {
		goto a9
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = li
	if li != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a9:
	Am = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[128])))
	bb = Fn11771(m, An)
	a = m.M
	if bb == 0 {
		e = g
		f = 450
		goto b
	}
	lj = 0
	lk = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[78])))
	Ap = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[263])))
	Aq = m.Env.PyDict_SetItem(m, Ao, Ap, bb)
	a = m.M
	if !(lj <= Aq) {
		b = 450
		c = bb
		d = lj
		goto a
	}
	ll = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ll {
		goto ba
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lm
	if lm != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ba:
	Ar = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[129])))
	bc = Fn11771(m, As)
	a = m.M
	if bc == 0 {
		e = g
		f = 451
		goto b
	}
	ln = 0
	lo = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[78])))
	Au = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[264])))
	Av = m.Env.PyDict_SetItem(m, At, Au, bc)
	a = m.M
	if !(ln <= Av) {
		b = 451
		c = bc
		d = ln
		goto a
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lp {
		goto bb
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lq
	if lq != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bb:
	Aw = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[130])))
	bd = Fn11771(m, Ax)
	a = m.M
	if bd == 0 {
		e = g
		f = 452
		goto b
	}
	lr = 0
	ls = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[78])))
	Az = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[265])))
	AA = m.Env.PyDict_SetItem(m, Ay, Az, bd)
	a = m.M
	if !(lr <= AA) {
		b = 452
		c = bd
		d = lr
		goto a
	}
	lt = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lt {
		goto bc
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lu
	if lu != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bc:
	AB = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[131])))
	be = Fn11771(m, AC)
	a = m.M
	if be == 0 {
		e = g
		f = 453
		goto b
	}
	lv = 0
	lw = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[78])))
	AE = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[266])))
	AF = m.Env.PyDict_SetItem(m, AD, AE, be)
	a = m.M
	if !(lv <= AF) {
		b = 453
		c = be
		d = lv
		goto a
	}
	lx = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lx {
		goto bd
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ly
	if ly != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bd:
	AG = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[133])))
	bf = Fn11771(m, AH)
	a = m.M
	if bf == 0 {
		e = g
		f = 454
		goto b
	}
	lz = 0
	lA = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[78])))
	AJ = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[267])))
	AK = m.Env.PyDict_SetItem(m, AI, AJ, bf)
	a = m.M
	if !(lz <= AK) {
		b = 454
		c = bf
		d = lz
		goto a
	}
	lB = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lB {
		goto be
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = lC
	if lC != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
be:
	AL = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[134])))
	bg = Fn11771(m, AM)
	a = m.M
	if bg == 0 {
		e = g
		f = 455
		goto b
	}
	lD = 0
	lE = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[78])))
	AO = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[268])))
	AP = m.Env.PyDict_SetItem(m, AN, AO, bg)
	a = m.M
	if !(lD <= AP) {
		b = 455
		c = bg
		d = lD
		goto a
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < lF {
		goto bf
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = lG
	if lG != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bf:
	AQ = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[136])))
	bh = Fn11771(m, AR)
	a = m.M
	if bh == 0 {
		e = g
		f = 456
		goto b
	}
	lH = 0
	lI = m.G1
	AS = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[78])))
	AT = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[269])))
	AU = m.Env.PyDict_SetItem(m, AS, AT, bh)
	a = m.M
	if !(lH <= AU) {
		b = 456
		c = bh
		d = lH
		goto a
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < lJ {
		goto bg
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = lK
	if lK != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bg:
	AV = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[95])))
	bi = Fn11771(m, AW)
	a = m.M
	if bi == 0 {
		e = g
		f = 457
		goto b
	}
	lL = 0
	lM = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[78])))
	AY = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[270])))
	AZ = m.Env.PyDict_SetItem(m, AX, AY, bi)
	a = m.M
	if !(lL <= AZ) {
		b = 457
		c = bi
		d = lL
		goto a
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < lN {
		goto bh
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = lO
	if lO != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bh:
	A0 = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[175])))
	bj = Fn11771(m, A1)
	a = m.M
	if bj == 0 {
		e = g
		f = 458
		goto b
	}
	lP = 0
	lQ = m.G1
	A2 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[78])))
	A3 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[271])))
	A4 = m.Env.PyDict_SetItem(m, A2, A3, bj)
	a = m.M
	if !(lP <= A4) {
		b = 458
		c = bj
		d = lP
		goto a
	}
	lR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lR {
		goto bi
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lS
	if lS != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bi:
	A5 = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[97])))
	bk = Fn11771(m, A6)
	a = m.M
	if bk == 0 {
		e = g
		f = 459
		goto b
	}
	lT = 0
	lU = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[78])))
	A8 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[272])))
	A9 = m.Env.PyDict_SetItem(m, A7, A8, bk)
	a = m.M
	if !(lT <= A9) {
		b = 459
		c = bk
		d = lT
		goto a
	}
	lV = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < lV {
		goto bj
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lW
	if lW != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bj:
	Ba = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[101])))
	bl = Fn11771(m, Bb)
	a = m.M
	if bl == 0 {
		e = g
		f = 460
		goto b
	}
	lX = 0
	lY = m.G1
	Bc = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[78])))
	Bd = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[273])))
	Be = m.Env.PyDict_SetItem(m, Bc, Bd, bl)
	a = m.M
	if !(lX <= Be) {
		b = 460
		c = bl
		d = lX
		goto a
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lZ {
		goto bk
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = l1
	if l1 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bk:
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[132])))
	bm = Fn11771(m, Bg)
	a = m.M
	if bm == 0 {
		e = g
		f = 461
		goto b
	}
	l2 = 0
	l3 = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[78])))
	Bi = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[274])))
	Bj = m.Env.PyDict_SetItem(m, Bh, Bi, bm)
	a = m.M
	if !(l2 <= Bj) {
		b = 461
		c = bm
		d = l2
		goto a
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < l4 {
		goto bl
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = l5
	if l5 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bl:
	Bk = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[103])))
	bn = Fn11771(m, Bl)
	a = m.M
	if bn == 0 {
		e = g
		f = 462
		goto b
	}
	l6 = 0
	l7 = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[78])))
	Bn = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[275])))
	Bo = m.Env.PyDict_SetItem(m, Bm, Bn, bn)
	a = m.M
	if !(l6 <= Bo) {
		b = 462
		c = bn
		d = l6
		goto a
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < l8 {
		goto bm
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = l9
	if l9 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bm:
	Bp = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[222])))
	bo = Fn11771(m, Bq)
	a = m.M
	if bo == 0 {
		e = g
		f = 463
		goto b
	}
	ma = 0
	mb = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[78])))
	Bs = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[276])))
	Bt = m.Env.PyDict_SetItem(m, Br, Bs, bo)
	a = m.M
	if !(ma <= Bt) {
		b = 463
		c = bo
		d = ma
		goto a
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mc {
		goto bn
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = md
	if md != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bn:
	Bu = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[104])))
	bp = Fn11771(m, Bv)
	a = m.M
	if bp == 0 {
		e = g
		f = 464
		goto b
	}
	me = 0
	mf = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[78])))
	Bx = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[277])))
	By = m.Env.PyDict_SetItem(m, Bw, Bx, bp)
	a = m.M
	if !(me <= By) {
		b = 464
		c = bp
		d = me
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mg {
		goto bo
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = mh
	if mh != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bo:
	Bz = m.G1
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[225])))
	bq = Fn11771(m, BA)
	a = m.M
	if bq == 0 {
		e = g
		f = 465
		goto b
	}
	mi = 0
	mj = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[78])))
	BC = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[278])))
	BD = m.Env.PyDict_SetItem(m, BB, BC, bq)
	a = m.M
	if !(mi <= BD) {
		b = 465
		c = bq
		d = mi
		goto a
	}
	mk = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mk {
		goto bp
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ml
	if ml != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bp:
	BE = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[105])))
	br = Fn11771(m, BF)
	a = m.M
	if br == 0 {
		e = g
		f = 466
		goto b
	}
	mm = 0
	mn = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[78])))
	BH = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[279])))
	BI = m.Env.PyDict_SetItem(m, BG, BH, br)
	a = m.M
	if !(mm <= BI) {
		b = 466
		c = br
		d = mm
		goto a
	}
	mo = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mo {
		goto bq
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mp
	if mp != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bq:
	BJ = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[106])))
	bs = Fn11771(m, BK)
	a = m.M
	if bs == 0 {
		e = g
		f = 467
		goto b
	}
	mq = 0
	mr = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[78])))
	BM = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[280])))
	BN = m.Env.PyDict_SetItem(m, BL, BM, bs)
	a = m.M
	if !(mq <= BN) {
		b = 467
		c = bs
		d = mq
		goto a
	}
	ms = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ms {
		goto br
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = mt
	if mt != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
br:
	BO = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[229])))
	bt = Fn11771(m, BP)
	a = m.M
	if bt == 0 {
		e = g
		f = 468
		goto b
	}
	mu = 0
	mv = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[78])))
	BR = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[281])))
	BS = m.Env.PyDict_SetItem(m, BQ, BR, bt)
	a = m.M
	if !(mu <= BS) {
		b = 468
		c = bt
		d = mu
		goto a
	}
	mw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mw {
		goto bs
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mx
	if mx != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bs:
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[231])))
	bu = Fn11771(m, BU)
	a = m.M
	if bu == 0 {
		e = g
		f = 469
		goto b
	}
	my = 0
	mz = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[78])))
	BW = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[282])))
	BX = m.Env.PyDict_SetItem(m, BV, BW, bu)
	a = m.M
	if !(my <= BX) {
		b = 469
		c = bu
		d = my
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < mA {
		goto bt
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = mB
	if mB != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bt:
	BY = m.G1
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[110])))
	bv = Fn11771(m, BZ)
	a = m.M
	if bv == 0 {
		e = g
		f = 470
		goto b
	}
	mC = 0
	mD = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[78])))
	B1 = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[283])))
	B2 = m.Env.PyDict_SetItem(m, B0, B1, bv)
	a = m.M
	if !(mC <= B2) {
		b = 470
		c = bv
		d = mC
		goto a
	}
	mE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mE {
		goto bu
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mF
	if mF != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bu:
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[234])))
	bw = Fn11771(m, B4)
	a = m.M
	if bw == 0 {
		e = g
		f = 471
		goto b
	}
	mG = 0
	mH = m.G1
	B5 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[78])))
	B6 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[284])))
	B7 = m.Env.PyDict_SetItem(m, B5, B6, bw)
	a = m.M
	if !(mG <= B7) {
		b = 471
		c = bw
		d = mG
		goto a
	}
	mI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mI {
		goto bv
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = mJ
	if mJ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bv:
	B8 = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[111])))
	bx = Fn11771(m, B9)
	a = m.M
	if bx == 0 {
		e = g
		f = 472
		goto b
	}
	mK = 0
	mL = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[78])))
	Cb = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[285])))
	Cc = m.Env.PyDict_SetItem(m, Ca, Cb, bx)
	a = m.M
	if !(mK <= Cc) {
		b = 472
		c = bx
		d = mK
		goto a
	}
	mM = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mM {
		goto bw
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = mN
	if mN != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bw:
	Cd = m.G1
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[237])))
	by = Fn11771(m, Ce)
	a = m.M
	if by == 0 {
		e = g
		f = 473
		goto b
	}
	mO = 0
	mP = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[78])))
	Cg = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[286])))
	Ch = m.Env.PyDict_SetItem(m, Cf, Cg, by)
	a = m.M
	if !(mO <= Ch) {
		b = 473
		c = by
		d = mO
		goto a
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < mQ {
		goto bx
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = mR
	if mR != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bx:
	Ci = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[115])))
	bz = Fn11771(m, Cj)
	a = m.M
	if bz == 0 {
		e = g
		f = 474
		goto b
	}
	mS = 0
	mT = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[78])))
	Cl = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[287])))
	Cm = m.Env.PyDict_SetItem(m, Ck, Cl, bz)
	a = m.M
	if !(mS <= Cm) {
		b = 474
		c = bz
		d = mS
		goto a
	}
	mU = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < mU {
		goto by
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = mV
	if mV != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
by:
	Cn = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[116])))
	bA = Fn11771(m, Co)
	a = m.M
	if bA == 0 {
		e = g
		f = 475
		goto b
	}
	mW = 0
	mX = m.G1
	Cp = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[78])))
	Cq = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[288])))
	Cr = m.Env.PyDict_SetItem(m, Cp, Cq, bA)
	a = m.M
	if !(mW <= Cr) {
		b = 475
		c = bA
		d = mW
		goto a
	}
	mY = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < mY {
		goto bz
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = mZ
	if mZ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bz:
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		goto c
	}
	m0 = 0
	m1 = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[78])))
	Ct = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[289])))
	Cu = m.Env.PyDict_SetItem(m, Cs, Ct, bB)
	a = m.M
	if !(m0 <= Cu) {
		b = 1
		c = bB
		d = m0
		goto a
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < m2 {
		goto d
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = m3
	if m3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto d
bD:
	CC = m.Env.PyErr_Occurred(m)
	a = m.M
	if CC != 0 {
		goto d
	}
	CD = m.G1
	CE = m.G3
	CF = *(*int32)(unsafe.Add(a, uint32(CE)))
	m.Env.PyErr_SetString(m, CF, CD+32702)
	a = m.M
	goto d
bF:
	nf = 0
	goto bG
}
